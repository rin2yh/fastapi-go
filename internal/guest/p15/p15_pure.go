//go:build !arm64 && !amd64

package p15

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p14"
	"unsafe"
)

func Fn8696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var uc, b, iv, iw, c, ud, ue, ix, iy, gl, gm, gn, iz, ct, iA, uf int32
	var ug, uh, iB, ax, iC, cu, iD, ui, uj, iE, ay, iF, cv, iG, uk, ul int32
	var iH, az, iI, cw, iJ, um, un, iK, aA, iL, cx, iM, uo, up, iN, aB int32
	var iO, cy, iP, aC, uq, Y, iQ, iR, ur, V, bT, us, aD, cz, ut, K int32
	var iS, uu, uv, uw, iT, iU, iV, ux, iW, aE, iX, gp, uy, bU, cA, cB int32
	var uz, iY, iZ, i0, i1, uA, cC, i2, i3, Z, uB, cD, uC, bV, cE, uD int32
	var uE, uF, bW, uG, uH, i4, i5, i6, i7, i8, uI, j, i9, ja, uJ, uK int32
	var gq, jb, uL, jc, uM, jd, gr, gs, uN, bX, je, uO, jf, uP, uQ, uR int32
	var uS, uT, jg, uU, uV, uW, uX, jh, gt, ji, uY, jj, uZ, u0, cF, jk int32
	var jl, u1, jm, jn, cG, aF, jo, cH, jp, aG, jq, u2, z, u3, u4, u5 int32
	var jr, u6, u7, js, u8, jt, ju, u9, aa, gu, va, bY, aH, vb, vc, vd int32
	var gv, gw, gx, ve, jv, jw, cI, cJ, jx, ab, gy, vf, bZ, aI, vg, vh int32
	var vi, gz, gA, gB, vj, jy, jz, cK, cL, jA, cM, jB, jC, vk, jD, jE int32
	var cN, aJ, jF, cO, jG, aK, jH, vl, A, jI, cP, vm, vn, vo, cQ, jJ int32
	var jK, vp, vq, cR, jL, jM, vr, jN, jO, cS, aL, jP, cT, jQ, aM, vs int32
	var B, jR, jS, cU, vt, vu, vv, cV, jT, jU, vw, vx, aN, vy, aO, jV int32
	var cW, vz, vA, vB, cX, jW, vC, ac, gC, vD, b0, aP, vE, vF, vG, gD int32
	var gE, gF, vH, jX, jY, cY, cZ, jZ, C, j0, vI, j1, j2, c0, j3, j4 int32
	var j5, vJ, j6, vK, vL, vM, c1, vN, f, j7, vO, vP, vQ, vR, j8, gG int32
	var j9, ka, c2, aQ, kb, c3, kc, W, vS, vT, aR, gH, c4, vU, vV, vW int32
	var c5, kd, vX, ke, vY, vZ, v0, kf, kg, v1, v2, c6, v3, s, kh, v4 int32
	var v5, v6, gI, ki, kj, c7, aS, kk, c8, kl, v7, v8, c9, v9, t, km int32
	var wa, wb, wc, gJ, kn, ko, da, aT, kp, db, kq, wd, we, dc, wf, u int32
	var kr, wg, wh, wi, gK, ks, kt, dd, aU, ku, de, kv, wj, wk, wl, wm int32
	var ad, wn, L, wo, aV, wp, wq, wr, kw, kx, ws, wt, wu, wv, aW, ww int32
	var wx, aX, wy, wz, ky, wA, wB, aY, kz, df, wC, wD, wE, dg, kA, wF int32
	var ae, dh, wG, di, kB, wH, aZ, kC, wI, kD, wJ, kE, kF, kG, wK, kH int32
	var kI, gL, kJ, kK, dj, wL, g, kL, wM, wN, wO, wP, kM, gM, kN, kO int32
	var dk, a0, kP, dl, kQ, kR, dm, dn, kS, wQ, wR, gN, kT, wS, kU, wT int32
	var do, kV, kW, wU, kX, kY, dp, a1, kZ, dq, k0, k1, k2, wV, e, wW int32
	var wX, wY, wZ, gO, k3, w0, k4, w1, k5, a2, w2, a3, k6, dr, w3, w4 int32
	var w5, ds, k7, w6, dt, du, w7, dv, k8, w8, a4, k9, w9, la, xa, lb int32
	var lc, ld, le, lf, xb, a5, a6, xc, G, lg, lh, dw, xd, li, lj, lk int32
	var ll, dx, xe, lm, dy, ln, lo, xf, lp, xg, xh, xi, xj, lq, a7, lr int32
	var dz, ls, xk, xl, lt, a8, lu, dA, lv, xm, xn, lw, a9, lx, dB, ly int32
	var xo, xp, lz, ba, lA, dC, lB, lC, lD, lE, xq, k, lF, lG, xr, xs int32
	var gP, lH, xt, lI, xu, af, gQ, xv, b1, bb, xw, xx, xy, gR, gS, gT int32
	var xz, lJ, lK, dD, dE, lL, ag, gU, xA, b2, bc, xB, xC, xD, gV, gW int32
	var gX, xE, lM, lN, dF, dG, lO, dH, lP, lQ, xF, lR, lS, dI, bd, lT int32
	var dJ, lU, be, lV, xG, D, lW, dK, xH, xI, xJ, dL, lX, lY, xK, lZ int32
	var xL, x, xM, H, bf, dM, xN, xO, xP, dN, dO, gY, l4, xQ, xR, dP int32
	var xS, xT, xU, l5, l6, l7, bg, xV, l8, l9, ma, gZ, dQ, xW, xX, mb int32
	var mc, md, xY, xZ, me, mf, mg, g0, dR, x0, x1, mh, mi, mj, x2, dS int32
	var mk, ml, x3, mm, mn, dT, bh, mo, dU, mp, bi, x4, E, mq, mr, dV int32
	var x5, x6, x7, dW, ms, mt, x8, mu, x9, y, ya, I, bj, dX, yb, yc int32
	var yd, dY, dZ, g1, mv, ye, yf, d0, yg, yh, yi, mw, mx, my, bk, yj int32
	var mz, mA, mB, g2, d1, yk, yl, mC, mD, mE, ym, yn, mF, mG, mH, g3 int32
	var d2, yo, yp, mI, mJ, mK, yq, bl, yr, bm, mL, d3, ys, yt, yu, d4 int32
	var mM, yv, ah, g4, yw, b3, bn, yx, yy, yz, g5, g6, g7, yA, mN, mO int32
	var d5, d6, mP, mQ, mR, yB, F, mS, yC, mT, mU, d7, mV, mW, mX, yD int32
	var mY, yE, yF, yG, mZ, bo, yH, bp, m0, d8, yI, yJ, yK, d9, m1, yL int32
	var yM, ea, yN, m2, m3, yO, yP, eb, yQ, m4, m5, ec, yR, h, m6, yS int32
	var yT, yU, yV, m7, g8, m8, m9, ed, bq, na, ee, nb, X, yW, yX, br int32
	var g9, ef, yY, yZ, y0, eg, nc, y1, nd, y2, y3, y4, b4, bs, y5, l int32
	var ne, y6, y7, y8, nf, ng, y9, za, eh, zb, nh, ni, bt, zc, zd, ze int32
	var bu, nj, ei, zf, zg, zh, ej, nk, nl, nm, zi, zj, nn, no, zk, b5 int32
	var bv, zl, n, zm, zn, zo, np, nq, zp, zq, ek, zr, nr, ns, bw, zs int32
	var zt, zu, bx, nt, el, zv, zw, zx, em, nu, nv, nw, zy, zz, ai, zA int32
	var N, zB, by, zC, zD, zE, nx, ny, zF, zG, zH, zI, en, zJ, i, nz int32
	var zK, zL, zM, zN, nA, ha, nB, nC, eo, bz, nD, ep, nE, zO, zP, zQ int32
	var zR, eq, zS, zT, zU, aj, hb, hc, nF, nG, nH, bA, nI, zV, v, zW int32
	var zX, zY, nJ, zZ, nK, z0, hd, nL, nM, z1, z2, er, nN, nO, z3, nP int32
	var nQ, es, bB, nR, et, nS, eu, nT, nU, bC, z4, bD, nV, ev, z5, z6 int32
	var z7, ew, nW, z8, ex, ey, z9, ez, nX, Aa, bE, nY, Ab, nZ, Ac, n0 int32
	var n1, n2, n3, n4, n5, n6, n7, Ad, eA, n8, n9, oa, Ae, Af, Ag, Ah int32
	var Ai, Aj, he, ob, oc, hf, bF, Ak, bG, od, eB, Al, Am, An, eC, oe int32
	var Ao, ak, eD, hg, hh, b6, O, of, Ap, o, og, eE, Aq, Ar, As, At int32
	var eF, Au, oh, al, oi, oj, Av, b7, eG, ok, ol, eH, om, on, Aw, eI int32
	var eJ, oo, op, oq, or, Ax, eK, w, Ay, Az, r, AA, AB, os, AC, AD int32
	var bH, eL, AE, AF, AG, eM, AH, AI, ot, ou, ov, AJ, AK, AL, ow, ox int32
	var AM, AN, AO, AP, AQ, AR, AS, AT, eN, AU, eO, oy, AV, bI, oz, AW int32
	var oA, AX, oB, oC, oD, AY, oE, oF, oG, oH, AZ, A0, eP, A1, am, hi int32
	var oI, A2, oJ, hj, oK, A3, A4, A5, A6, A7, hk, oL, oM, oN, oO, oP int32
	var b8, eQ, oQ, oR, eR, oS, oT, A8, eS, eT, oU, oV, oW, oX, hl, oY int32
	var oZ, o0, hm, eU, A9, Ba, o1, o2, o3, Bb, o4, hn, o5, o6, o7, o8 int32
	var ho, hp, b9, hq, P, o9, Bc, Bd, Be, Bf, eV, Bg, eW, pa, Bh, bJ int32
	var pb, Bi, pc, Bj, pd, pe, pf, Bk, pg, ph, pi, pj, ca, eX, pk, pl int32
	var eY, pm, pn, Bl, eZ, e0, po, pp, pq, pr, hr, ps, pt, pu, hs, e1 int32
	var Bm, Bn, pv, pw, px, Bo, Bp, Bq, e2, Br, an, ht, py, Bs, pz, hu int32
	var pA, Bt, Bu, Bv, Bw, Bx, hv, pB, pC, pD, pE, pF, pG, By, hw, pH int32
	var Bz, cb, e3, pI, pJ, e4, pK, pL, BA, e5, e6, pM, pN, pO, pP, pQ int32
	var hx, pR, BB, J, BC, hy, cc, hz, pS, hA, hB, e7, hC, BD, pT, hD int32
	var hE, pU, BE, pV, pW, BF, pX, hF, pY, pZ, hG, hH, hI, hJ, hK, cd int32
	var BG, Q, p0, BH, BI, BJ, BK, e8, BL, e9, p1, BM, bK, p2, BN, p3 int32
	var BO, p4, p5, p6, BP, p7, p8, p9, qa, ce, fa, qb, qc, fb, qd, qe int32
	var BQ, fc, fd, qf, qg, qh, qi, hL, qj, qk, ql, hM, fe, BR, BS, qm int32
	var qn, qo, BT, BU, BV, ff, BW, ao, hN, qp, BX, qq, hO, qr, BY, BZ int32
	var B0, B1, B2, hP, qs, qt, qu, qv, qw, qx, qy, qz, B3, hQ, qA, B4 int32
	var cf, fg, qB, qC, fh, qD, qE, B5, fi, fj, qF, qG, qH, qI, B6, qJ int32
	var fk, bL, B7, B8, bM, qK, fl, B9, Ca, Cb, fm, qL, Cc, ap, fn, hR int32
	var cg, hS, R, qM, Cd, p, qN, fo, Ce, Cf, Cg, Ch, fp, Ci, qO, aq int32
	var qP, qQ, Cj, ch, fq, qR, qS, fr, qT, qU, Ck, fs, ft, qV, qW, qX int32
	var qY, Cl, ci, fu, qZ, q0, fv, q1, q2, Cm, fw, fx, q3, q4, q5, q6 int32
	var Cn, Co, Cp, Cq, fy, Cr, fz, q7, Cs, bN, q8, Ct, q9, Cu, ra, rb int32
	var rc, Cv, rd, re, rf, rg, Cw, Cx, fA, Cy, ar, hT, rh, Cz, ri, hU int32
	var rj, CA, CB, CC, CD, CE, hV, rk, rl, rm, rn, ro, cj, fB, rp, rq int32
	var fC, rr, rs, CF, fD, fE, rt, ru, rv, rw, hW, rx, ry, rz, hX, fF int32
	var CG, CH, rA, rB, rC, CI, rD, hY, bO, CJ, bP, rE, fG, CK, CL, CM int32
	var fH, rF, CN, as, fI, hZ, ck, h0, S, rG, CO, q, rH, fJ, CP, CQ int32
	var CR, CS, fK, CT, rI, at, rJ, rK, CU, cl, fL, rL, rM, fM, rN, rO int32
	var CV, fN, fO, rP, rQ, rR, rS, CW, CX, CY, CZ, C0, fP, C1, fQ, rT int32
	var C2, bQ, rU, C3, rV, C4, rW, rX, rY, C5, rZ, r0, r1, r2, C6, C7 int32
	var fR, C8, au, h1, r3, C9, r4, h2, r5, Da, Db, Dc, Dd, De, h3, r6 int32
	var r7, r8, r9, sa, cm, fS, sb, sc, fT, sd, se, Df, fU, fV, sf, sg int32
	var sh, si, h4, sj, sk, sl, h5, fW, Dg, Dh, sm, sn, so, Di, sp, h6 int32
	var sq, sr, ss, st, h7, h8, cn, h9, T, su, Dj, Dk, Dl, Dm, fX, Dn int32
	var fY, sv, Do, bR, sw, Dp, sx, Dq, sy, sz, sA, Dr, sB, sC, sD, sE int32
	var co, fZ, sF, sG, f0, sH, sI, Ds, f1, f2, sJ, sK, sL, sM, ia, sN int32
	var sO, sP, ib, f3, Dt, Du, sQ, sR, sS, Dv, Dw, Dx, f4, Dy, av, ic int32
	var sT, Dz, sU, id, sV, DA, DB, DC, DD, DE, ie, sW, sX, sY, sZ, s0 int32
	var s1, DF, ig, s2, DG, cp, f5, s3, s4, f6, s5, s6, DH, f7, f8, s7 int32
	var s8, s9, ta, DI, tb, ih, tc, td, ii, ij, ik, il, im, cq, DJ, U int32
	var te, DK, DL, DM, DN, f9, DO, ga, tf, DP, bS, tg, DQ, th, DR, ti int32
	var tj, tk, DS, tl, tm, tn, to, cr, gb, tp, tq, gc, tr, ts, DT, gd int32
	var ge, tt, tu, tv, tw, in, tx, ty, tz, io, gf, DU, DV, tA, tB, tC int32
	var DW, DX, DY, gg, DZ, aw, ip, tD, D0, tE, iq, tF, D1, D2, D3, D4 int32
	var D5, ir, tG, tH, tI, tJ, tK, tL, tM, tN, D6, is, tO, D7, cs, gh int32
	var tP, tQ, gi, tR, tS, D8, gj, gk, tT, tU, tV, tW, D9, tX, Ea, Eb int32
	var d, tY, tZ, Ec int32
	var Ed, Ee, Ef, Eg, Eh, Ei, Ej, Ek, El, Em, En, Eo, Ep, Eq, Er, Es int64
	var Et, Eu, Ev, Ew, Ex, Ey, Ez, EA, EB, EC, ED, EE, EF, EG, EH, EI int64
	var EJ, EK, EL, EM, EN, EO, EP, EQ, ER, ES, t0, ET, EU, EV, EW, EX int64
	var EY, EZ, E0, E1, E2, E3, E4, E5, E6, E7, E8, E9, Fa, Fb, Fc, Fd int64
	var Fe, Ff, Fg, Fh, Fi, Fj, Fk, Fl, t1, t2, Fm, Fn, Fo, Fp, Fq, Fr int64
	var Fs, Ft, Fu, Fv, Fw, Fx, Fy, Fz, FA, FB, FC, FD, FE, FF, FG, FH int64
	var FI, FJ, FK, FL, FM, FN, FO, FP, FQ, FR, FS, FT, FU, FV, FW, FX int64
	var t3, FY, FZ, F0, F1, F2, F3, F4, F5, F6, F7, F8, F9, Ga, Gb, Gc int64
	var Gd, Ge, Gf, Gg, Gh, Gi, Gj, Gk, Gl, Gm, Gn, Go, Gp, Gq, Gr, Gs int64
	var Gt, Gu, Gv, Gw, Gx, Gy, Gz, GA, GB, GC, GD, GE, GF, GG, GH, GI int64
	var GJ, GK, GL, GM, GN, GO, GP, GQ, GR, GS, GT, GU, GV, GW, GX, GY int64
	var GZ, G1, G2, G3, G4, G5, G6, G7, G8, G9, Ha, Hb, Hc, Hd, He, Hf int64
	var Hg, Hh, Hi, Hj, Hk, Hl, Hm, Hn, Ho, Hp, Hq, Hr, Hs, Ht, Hu, Hv int64
	var Hw, Hx, Hy, Hz, HA, HB, HC, HD, HE, HF, HG, HH, HI, HJ, HK, HL int64
	var t4, t5, HM, HN, HO, HP, HQ, HR, HS, HT, HU, HV, HW, HX, HY, HZ int64
	var H0, H1, H2, H3, H4, H5, H6, H7, H8, H9, Ia, Ib, Ic, Id, Ie, If int64
	var Ig, Ih, Ii, Ij, Ik, Il, Im, In, Io, Ip, Iq, Ir, Is, It, t6, t7 int64
	var Iu, Iv, Iw, Ix, Iy, Iz, IA, IB, IC, ID, IE, IF, IG, IH, II, IJ int64
	var IK, IL, IM, IN, IO, IP, IQ, IR, IS, IT, IU, IV, IW, IX, IY, IZ int64
	var I0, I1, I2, I3, I4, I5, I6, I7, I8, I9, Ja, Jb, Jc, Jd, Je, Jf int64
	var Jg, Jh, Ji, Jj, Jk, Jl, t8, Jm, Jn, Jo, Jp, Jq, Jr, Js, Jt, Ju int64
	var Jv, Jw, Jx, Jy, Jz, JA, JB, JC, JD, JE, JF, JG, JH, JI, JJ, JK int64
	var JL, JM, JN, JO, JP, JQ, JR, JS, JT, JU, JV, JW, JX, JY, JZ, J0 int64
	var J1, J2, J3, J4, J5, J6, J7, J8, J9, Ka, Kb, Kc, Kd, Ke, Kf, Kg int64
	var Kh, Ki, Kj, Kk, Kl, Km, Kn, Ko, Kp, Kq, Kr, Ks, Kt, Ku, Kv, Kw int64
	var Kx, Ky, Kz, KA, KB, KC, KD, KE, KF, KG, KH, KI, KJ, KK, KL, KM int64
	var KN, KO, KP, KQ, KR, t9, KS, KT, KU, KV, KW, KX, KY, KZ, K0, K1 int64
	var K2, K3, K4, K5, K6, K7, K8, K9, La, Lb, Lc, Ld, Le, Lf, Lg, Lh int64
	var Li, Lj, Lk, Ll, Lm, Ln, Lo, Lp, Lq, Lr, Ls, Lt, Lu, Lv, Lw, Lx int64
	var Ly, Lz, LA, LB, LC, LD, LE, LF, LG, LH, LI, LJ, LK, LL, LM, LN int64
	var LO, LP, LQ, LR, LS, LT, LU, LV, LW, LX, LY, LZ, L0, Ma, Mb, Mc int64
	var Md, Me, Mf, Mg, Mh, Mi, Mj, Mk, Ml, Mm, Mn, Mo, Mp, Mq, Mr, Ms int64
	var Mt, Mu, Mv, Mw, Mx, My, Mz, MA, MB, MC, MD, ME, MF, MG, MH, MI int64
	var MJ, MK, ML, MM, MN, MO, MP, MQ, MR, MS, MT, MU, MV, MW, MX, MY int64
	var MZ, M0, M1, M2, M3, M4, M5, M6, M7, M8, M9, Na, Nb, Nc, Nd, Ne int64
	var Nf, Ng, Nh, Ni, Nj, Nk, Nl, Nm, Nn, No, Np, Nq, Nr, Ns, Nt, Nu int64
	var Nv, Nw, Nx, Ny, Nz, NA, NB, NC, ND, NE, NF, NG, NH, NI, NJ, NK int64
	var NL, NM, NN, NO, NP, NQ, NR, NS, NT, NU, NV, NW, NX, NY, NZ, N0 int64
	var N1, N2, N3, N4, N5, N6, N7, N8, N9, Oa, Ob, Oc, Od, Oe, Of, Og int64
	var Oh, Oi, Oj, Ok, Ol, Om, On, Oo, Op, Oq, Or, Os, Ot, Ou, Ov, Ow int64
	var Ox, Oy, Oz, OA, OB, OC, OD, OE, OF, OG, OH, OI, OJ, OK int64
	var ua, OL, it, ub, OM, iu float64
	_, _, _ = ww, zT, Ay
	uc = m.G0
	b = uc - 880
	m.G0 = b
	iv = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	iw = l1 & 255
	if 8 < uint32(iw) {
		goto cy
	}
	if int32(1)<<(uint(iw)%32)&267 != 0 {
		goto cz
	}
cy:
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	ud = Fn8720(m, l3, c, -1)
	a = m.M
	if ud == 0 {
		goto cA
	}
	ue = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+136)))
	ix = ue + 1
	iy = 255
	if uint32(ix) < uint32(iy) {
		goto cB
	}
	gl = iy
cC:
	*(*uint8)(unsafe.Add(a, uint32(l3)+136)) = uint8(gl)
	if uint32(gl) < 50 {
		goto cD
	}
	gm = Fn12723(m, 8)
	a = m.M
	if gm == 0 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(gm))) = 19598721
	iz = 36
	ct = gm
cF:
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = iz
	if iv == -2147483647 {
		goto cG
	}
	iA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= iA {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iA + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	Fn12726(m, ct)
	a = m.M
d:
	m.G0 = b + 880
	return
b:
	tY = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = tY
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	tZ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+136)))
	Ec = tZ - base.B2i32(tZ != tY)
	*(*uint8)(unsafe.Add(a, uint32(l3)+136)) = uint8(Ec)
	Fn8793(m, l3, c, -1)
	a = m.M
	goto d
c:
	Eb = *(*int32)(unsafe.Add(a, uint32(b)+116))
	d = Eb
	goto b
a:
	tX = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+136)))
	Ea = tX - base.B2i32(tX != 0)
	*(*uint8)(unsafe.Add(a, uint32(l3)+136)) = uint8(Ea)
	Fn8793(m, l3, c, -1)
	a = m.M
	goto d
cI:
	OI = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = OI
	OJ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = OJ
	OK = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = OK
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = it
	goto a
z:
	if cI == 0 {
		goto aS
	}
	tb = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < tb {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = tb + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = gu
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = b + 879
	ih = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ih {
		td = ih
		goto cJ
	}
	tc = ih + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = tc
	td = tc
cJ:
	ii = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ii == 0 {
		is = td
		goto aT
	}
	ij = 0
	ik = ij
	il = ij
	im = jw
	cq = ij
cK:
	DJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(DJ+il)))
	te = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < te {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = te + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	Fn8790(m, b+112, b+360, ik)
	a = m.M
	DK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if DK != 1 {
		goto cM
	}
	Ou = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Ou
	Ov = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Ov
	Ow = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Ow
	Ox = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Ox
cN:
	tl = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < tl {
		goto aU
	}
	tm = tl + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = tm
	if tm != 0 {
		goto aU
	}
	Fn2144(m, U)
	a = m.M
aU:
	tn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < tn {
		goto aV
	}
	to = tn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = to
	if to != 0 {
		goto aV
	}
	Fn2144(m, c)
	a = m.M
aV:
	cr = b + 360
	gb = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	if gb == 0 {
		goto A
	}
	tp = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < tp {
		goto A
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = tq
	if tq != 0 {
		goto A
	}
	Fn2144(m, gb)
	a = m.M
A:
	gc = *(*int32)(unsafe.Add(a, uint32(cr)+16))
	if gc == 0 {
		goto B
	}
	tr = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < tr {
		goto B
	}
	ts = tr + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = ts
	if ts != 0 {
		goto B
	}
	Fn2144(m, gc)
	a = m.M
B:
	DT = *(*int32)(unsafe.Add(a, uint32(cr)+20))
	if DT == 0 {
		goto e
	}
	gd = *(*int32)(unsafe.Add(a, uint32(cr)+28))
	ge = *(*int32)(unsafe.Add(a, uint32(cr)+24))
	if ge == 0 {
		goto C
	}
	tt = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < tt {
		goto C
	}
	tu = tt + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = tu
	if tu != 0 {
		goto C
	}
	Fn2144(m, ge)
	a = m.M
C:
	if gd == 0 {
		goto e
	}
	tv = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < tv {
		goto e
	}
	tw = tv + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = tw
	if tw != 0 {
		goto e
	}
	Fn2144(m, gd)
	a = m.M
e:
	in = b + 96
	tx = *(*int32)(unsafe.Add(a, uint32(in)+4))
	ty = *(*int32)(unsafe.Add(a, uint32(in)+8))
	if ty == 0 {
		goto cO
	}
	tz = ty
	io = tx
cP:
	gf = *(*int32)(unsafe.Add(a, uint32(io)))
	DU = 0
	DV = *(*int32)(unsafe.Add(a, _consts[0]))
	if DU < DV {
		goto cQ
	}
	Fn8601(m, gf)
	a = m.M
D:
	tC = tz + -1
	if tC != 0 {
		tz = tC
		io = io + 4
		goto cP
	}
cO:
	DW = *(*int32)(unsafe.Add(a, uint32(in)))
	if DW == 0 {
		goto cR
	}
	Fn12725(m, tx)
	a = m.M
cR:
	goto a
E:
	if cK == 0 {
		goto aW
	}
	sp = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < sp {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = sp + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = gy
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = b + 879
	h6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h6 {
		sr = h6
		goto cS
	}
	sq = h6 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = sq
	sr = sq
cS:
	ss = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ss == 0 {
		ig = sr
		goto aX
	}
	st = 0
	h7 = st
	h8 = c + 16
	cn = st
	h9 = jz
cT:
	T = *(*int32)(unsafe.Add(a, uint32(h8)))
	su = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < su {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = su + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	Fn8790(m, b+112, b+360, h7)
	a = m.M
	Dj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Dj != 1 {
		goto cV
	}
	Og = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Og
	Oh = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Oh
	Oi = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Oi
	Oj = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Oj
cW:
	sB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < sB {
		goto aY
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = sC
	if sC != 0 {
		goto aY
	}
	Fn2144(m, T)
	a = m.M
aY:
	sD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < sD {
		goto aZ
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = sE
	if sE != 0 {
		goto aZ
	}
	Fn2144(m, c)
	a = m.M
aZ:
	co = b + 360
	fZ = *(*int32)(unsafe.Add(a, uint32(co)+12))
	if fZ == 0 {
		goto F
	}
	sF = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < sF {
		goto F
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = sG
	if sG != 0 {
		goto F
	}
	Fn2144(m, fZ)
	a = m.M
F:
	f0 = *(*int32)(unsafe.Add(a, uint32(co)+16))
	if f0 == 0 {
		goto G
	}
	sH = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < sH {
		goto G
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = sI
	if sI != 0 {
		goto G
	}
	Fn2144(m, f0)
	a = m.M
G:
	Ds = *(*int32)(unsafe.Add(a, uint32(co)+20))
	if Ds == 0 {
		goto f
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(co)+28))
	f2 = *(*int32)(unsafe.Add(a, uint32(co)+24))
	if f2 == 0 {
		goto H
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < sJ {
		goto H
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = sK
	if sK != 0 {
		goto H
	}
	Fn2144(m, f2)
	a = m.M
H:
	if f1 == 0 {
		goto f
	}
	sL = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < sL {
		goto f
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = sM
	if sM != 0 {
		goto f
	}
	Fn2144(m, f1)
	a = m.M
f:
	ia = b + 96
	sN = *(*int32)(unsafe.Add(a, uint32(ia)+4))
	sO = *(*int32)(unsafe.Add(a, uint32(ia)+8))
	if sO == 0 {
		goto cX
	}
	sP = sO
	ib = sN
cY:
	f3 = *(*int32)(unsafe.Add(a, uint32(ib)))
	Dt = 0
	Du = *(*int32)(unsafe.Add(a, _consts[0]))
	if Dt < Du {
		goto cZ
	}
	Fn8601(m, f3)
	a = m.M
I:
	sS = sP + -1
	if sS != 0 {
		sP = sS
		ib = ib + 4
		goto cY
	}
cX:
	Dv = *(*int32)(unsafe.Add(a, uint32(ia)))
	if Dv == 0 {
		goto c0
	}
	Fn12725(m, sN)
	a = m.M
c0:
	goto a
a0:
	Fn8743(m, b+360)
	a = m.M
	goto a
a1:
	Fn8743(m, b+360)
	a = m.M
	goto a
c1:
	Oc = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Oc
	Od = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Od
	Oe = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Oe
	Of = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Of
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
J:
	if cY == 0 {
		goto a2
	}
	rD = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < rD {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = rD + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = cZ
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = hY
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = gC
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = b + 879
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = 1
	bO = b + 112
	CJ = m.G0
	bP = CJ - 48
	m.G0 = bP
	rE = Fn571(m, c)
	a = m.M
	if rE == hY {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = rE
	rF = 0
c3:
	*(*int32)(unsafe.Add(a, uint32(bO))) = rF
	m.G0 = bP + 48
	CN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if CN != 1 {
		goto c4
	}
	NE = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = NE
	NF = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = NF
	NG = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = NG
	NH = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = NH
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
K:
	cm = b + 400
	fS = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	if fS == 0 {
		goto L
	}
	sb = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < sb {
		goto L
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = sc
	if sc != 0 {
		goto L
	}
	Fn2144(m, fS)
	a = m.M
L:
	fT = *(*int32)(unsafe.Add(a, uint32(cm)+16))
	if fT == 0 {
		goto M
	}
	sd = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < sd {
		goto M
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = se
	if se != 0 {
		goto M
	}
	Fn2144(m, fT)
	a = m.M
M:
	Df = *(*int32)(unsafe.Add(a, uint32(cm)+20))
	if Df == 0 {
		goto g
	}
	fU = *(*int32)(unsafe.Add(a, uint32(cm)+28))
	fV = *(*int32)(unsafe.Add(a, uint32(cm)+24))
	if fV == 0 {
		goto N
	}
	sf = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < sf {
		goto N
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = sg
	if sg != 0 {
		goto N
	}
	Fn2144(m, fV)
	a = m.M
N:
	if fU == 0 {
		goto g
	}
	sh = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < sh {
		goto g
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = si
	if si != 0 {
		goto g
	}
	Fn2144(m, fU)
	a = m.M
g:
	h4 = b + 80
	sj = *(*int32)(unsafe.Add(a, uint32(h4)+4))
	sk = *(*int32)(unsafe.Add(a, uint32(h4)+8))
	if sk == 0 {
		goto c5
	}
	sl = sk
	h5 = sj
c6:
	fW = *(*int32)(unsafe.Add(a, uint32(h5)))
	Dg = 0
	Dh = *(*int32)(unsafe.Add(a, _consts[0]))
	if Dg < Dh {
		goto c7
	}
	Fn8601(m, fW)
	a = m.M
O:
	so = sl + -1
	if so != 0 {
		sl = so
		h5 = h5 + 4
		goto c6
	}
c5:
	Di = *(*int32)(unsafe.Add(a, uint32(h4)))
	if Di == 0 {
		goto c8
	}
	Fn12725(m, sj)
	a = m.M
c8:
	goto a
c9:
	Nw = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Nw
	Nx = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Nx
	Ny = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Ny
	Nz = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Nz
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
da:
	Ns = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Ns
	Nt = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Nt
	Nu = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Nu
	Nv = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Nv
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
P:
	if dm == 0 {
		goto a3
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < qJ {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = qJ + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = dn
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = b + 879
	bL = b + 112
	B7 = *(*int32)(unsafe.Add(a, uint32(kO)))
	B8 = m.G0
	bM = B8 - 48
	m.G0 = bM
	qK = Fn571(m, B7)
	a = m.M
	if qK == fk {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = qK
	qL = 0
dc:
	*(*int32)(unsafe.Add(a, uint32(bL))) = qL
	m.G0 = bM + 48
	Cc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Cc != 1 {
		goto dd
	}
	MV = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = MV
	MW = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = MW
	MX = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = MX
	MY = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = MY
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
Q:
	cj = b + 400
	fB = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	if fB == 0 {
		goto R
	}
	rp = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < rp {
		goto R
	}
	rq = rp + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = rq
	if rq != 0 {
		goto R
	}
	Fn2144(m, fB)
	a = m.M
R:
	fC = *(*int32)(unsafe.Add(a, uint32(cj)+16))
	if fC == 0 {
		goto S
	}
	rr = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < rr {
		goto S
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = rs
	if rs != 0 {
		goto S
	}
	Fn2144(m, fC)
	a = m.M
S:
	CF = *(*int32)(unsafe.Add(a, uint32(cj)+20))
	if CF == 0 {
		goto h
	}
	fD = *(*int32)(unsafe.Add(a, uint32(cj)+28))
	fE = *(*int32)(unsafe.Add(a, uint32(cj)+24))
	if fE == 0 {
		goto T
	}
	rt = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < rt {
		goto T
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = ru
	if ru != 0 {
		goto T
	}
	Fn2144(m, fE)
	a = m.M
T:
	if fD == 0 {
		goto h
	}
	rv = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < rv {
		goto h
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = rw
	if rw != 0 {
		goto h
	}
	Fn2144(m, fD)
	a = m.M
h:
	hW = b + 52
	rx = *(*int32)(unsafe.Add(a, uint32(hW)+4))
	ry = *(*int32)(unsafe.Add(a, uint32(hW)+8))
	if ry == 0 {
		goto de
	}
	rz = ry
	hX = rx
df:
	fF = *(*int32)(unsafe.Add(a, uint32(hX)))
	CG = 0
	CH = *(*int32)(unsafe.Add(a, _consts[0]))
	if CG < CH {
		goto dg
	}
	Fn8601(m, fF)
	a = m.M
U:
	rC = rz + -1
	if rC != 0 {
		rz = rC
		hX = hX + 4
		goto df
	}
de:
	CI = *(*int32)(unsafe.Add(a, uint32(hW)))
	if CI == 0 {
		goto dh
	}
	Fn12725(m, rx)
	a = m.M
dh:
	goto a
di:
	MN = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = MN
	MO = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = MO
	MP = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = MP
	MQ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = MQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
V:
	if dD == 0 {
		goto a4
	}
	pX = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < pX {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = pX + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = gQ
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = b + 879
	hF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hF {
		pZ = hF
		goto dj
	}
	pY = hF + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = pY
	pZ = pY
dj:
	hG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hG == 0 {
		hQ = pZ
		goto a5
	}
	hH = 0
	hI = hH
	hJ = hH
	hK = lK
	cd = hH
dk:
	BG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(BG+hJ)))
	p0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < p0 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = p0 + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	Fn8790(m, b+112, b+360, hI)
	a = m.M
	BH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if BH != 1 {
		goto dm
	}
	Mz = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Mz
	MA = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = MA
	MB = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = MB
	MC = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = MC
dn:
	p7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < p7 {
		goto a6
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = p8
	if p8 != 0 {
		goto a6
	}
	Fn2144(m, Q)
	a = m.M
a6:
	p9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p9 {
		goto a7
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = qa
	if qa != 0 {
		goto a7
	}
	Fn2144(m, c)
	a = m.M
a7:
	ce = b + 360
	fa = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	if fa == 0 {
		goto W
	}
	qb = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < qb {
		goto W
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = qc
	if qc != 0 {
		goto W
	}
	Fn2144(m, fa)
	a = m.M
W:
	fb = *(*int32)(unsafe.Add(a, uint32(ce)+16))
	if fb == 0 {
		goto X
	}
	qd = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < qd {
		goto X
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = qe
	if qe != 0 {
		goto X
	}
	Fn2144(m, fb)
	a = m.M
X:
	BQ = *(*int32)(unsafe.Add(a, uint32(ce)+20))
	if BQ == 0 {
		goto i
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ce)+28))
	fd = *(*int32)(unsafe.Add(a, uint32(ce)+24))
	if fd == 0 {
		goto Y
	}
	qf = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < qf {
		goto Y
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = qg
	if qg != 0 {
		goto Y
	}
	Fn2144(m, fd)
	a = m.M
Y:
	if fc == 0 {
		goto i
	}
	qh = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < qh {
		goto i
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = qi
	if qi != 0 {
		goto i
	}
	Fn2144(m, fc)
	a = m.M
i:
	hL = b + 96
	qj = *(*int32)(unsafe.Add(a, uint32(hL)+4))
	qk = *(*int32)(unsafe.Add(a, uint32(hL)+8))
	if qk == 0 {
		goto do
	}
	ql = qk
	hM = qj
dp:
	fe = *(*int32)(unsafe.Add(a, uint32(hM)))
	BR = 0
	BS = *(*int32)(unsafe.Add(a, _consts[0]))
	if BR < BS {
		goto dq
	}
	Fn8601(m, fe)
	a = m.M
Z:
	qo = ql + -1
	if qo != 0 {
		ql = qo
		hM = hM + 4
		goto dp
	}
do:
	BT = *(*int32)(unsafe.Add(a, uint32(hL)))
	if BT == 0 {
		goto dr
	}
	Fn12725(m, qj)
	a = m.M
dr:
	goto a
aa:
	if dF == 0 {
		goto a8
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < o4 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = o4 + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = gU
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = b + 879
	hn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hn {
		o6 = hn
		goto ds
	}
	o5 = hn + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o5
	o6 = o5
ds:
	o7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o7 == 0 {
		hw = o6
		goto a9
	}
	o8 = 0
	ho = o8
	hp = c + 16
	b9 = o8
	hq = lN
dt:
	P = *(*int32)(unsafe.Add(a, uint32(hp)))
	o9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < o9 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = o9 + 1
du:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	Fn8790(m, b+112, b+360, ho)
	a = m.M
	Bc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Bc != 1 {
		goto dv
	}
	Ml = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Ml
	Mm = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Mm
	Mn = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Mn
	Mo = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Mo
dw:
	pg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < pg {
		goto ba
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ph
	if ph != 0 {
		goto ba
	}
	Fn2144(m, P)
	a = m.M
ba:
	pi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < pi {
		goto bb
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = pj
	if pj != 0 {
		goto bb
	}
	Fn2144(m, c)
	a = m.M
bb:
	ca = b + 360
	eX = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	if eX == 0 {
		goto ab
	}
	pk = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < pk {
		goto ab
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = pl
	if pl != 0 {
		goto ab
	}
	Fn2144(m, eX)
	a = m.M
ab:
	eY = *(*int32)(unsafe.Add(a, uint32(ca)+16))
	if eY == 0 {
		goto ac
	}
	pm = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < pm {
		goto ac
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = pn
	if pn != 0 {
		goto ac
	}
	Fn2144(m, eY)
	a = m.M
ac:
	Bl = *(*int32)(unsafe.Add(a, uint32(ca)+20))
	if Bl == 0 {
		goto j
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ca)+28))
	e0 = *(*int32)(unsafe.Add(a, uint32(ca)+24))
	if e0 == 0 {
		goto ad
	}
	po = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < po {
		goto ad
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = pp
	if pp != 0 {
		goto ad
	}
	Fn2144(m, e0)
	a = m.M
ad:
	if eZ == 0 {
		goto j
	}
	pq = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < pq {
		goto j
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = pr
	if pr != 0 {
		goto j
	}
	Fn2144(m, eZ)
	a = m.M
j:
	hr = b + 96
	ps = *(*int32)(unsafe.Add(a, uint32(hr)+4))
	pt = *(*int32)(unsafe.Add(a, uint32(hr)+8))
	if pt == 0 {
		goto dx
	}
	pu = pt
	hs = ps
dy:
	e1 = *(*int32)(unsafe.Add(a, uint32(hs)))
	Bm = 0
	Bn = *(*int32)(unsafe.Add(a, _consts[0]))
	if Bm < Bn {
		goto dz
	}
	Fn8601(m, e1)
	a = m.M
ae:
	px = pu + -1
	if px != 0 {
		pu = px
		hs = hs + 4
		goto dy
	}
dx:
	Bo = *(*int32)(unsafe.Add(a, uint32(hr)))
	if Bo == 0 {
		goto dA
	}
	Fn12725(m, ps)
	a = m.M
dA:
	goto a
bc:
	Fn8743(m, b+360)
	a = m.M
	goto a
bd:
	Fn8743(m, b+360)
	a = m.M
	goto a
dB:
	Mh = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Mh
	Mi = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Mi
	Mj = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Mj
	Mk = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Mk
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
af:
	if d5 == 0 {
		goto be
	}
	oc = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < oc {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = oc + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = d5
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = d6
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = hf
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = g4
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = b + 879
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = 1
	bF = b + 112
	Ak = m.G0
	bG = Ak - 48
	m.G0 = bG
	od = Fn571(m, c)
	a = m.M
	if od == hf {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = od
	oe = 0
dD:
	*(*int32)(unsafe.Add(a, uint32(bF))) = oe
	m.G0 = bG + 48
	Ao = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Ao != 1 {
		goto dE
	}
	Lk = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Lk
	Ll = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Ll
	Lm = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Lm
	Ln = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Ln
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
ag:
	b8 = b + 400
	eQ = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	if eQ == 0 {
		goto ah
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < oQ {
		goto ah
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = oR
	if oR != 0 {
		goto ah
	}
	Fn2144(m, eQ)
	a = m.M
ah:
	eR = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	if eR == 0 {
		goto ai
	}
	oS = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < oS {
		goto ai
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = oT
	if oT != 0 {
		goto ai
	}
	Fn2144(m, eR)
	a = m.M
ai:
	A8 = *(*int32)(unsafe.Add(a, uint32(b8)+20))
	if A8 == 0 {
		goto k
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b8)+28))
	eT = *(*int32)(unsafe.Add(a, uint32(b8)+24))
	if eT == 0 {
		goto aj
	}
	oU = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < oU {
		goto aj
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = oV
	if oV != 0 {
		goto aj
	}
	Fn2144(m, eT)
	a = m.M
aj:
	if eS == 0 {
		goto k
	}
	oW = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < oW {
		goto k
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = oX
	if oX != 0 {
		goto k
	}
	Fn2144(m, eS)
	a = m.M
k:
	hl = b + 80
	oY = *(*int32)(unsafe.Add(a, uint32(hl)+4))
	oZ = *(*int32)(unsafe.Add(a, uint32(hl)+8))
	if oZ == 0 {
		goto dF
	}
	o0 = oZ
	hm = oY
dG:
	eU = *(*int32)(unsafe.Add(a, uint32(hm)))
	A9 = 0
	Ba = *(*int32)(unsafe.Add(a, _consts[0]))
	if A9 < Ba {
		goto dH
	}
	Fn8601(m, eU)
	a = m.M
ak:
	o3 = o0 + -1
	if o3 != 0 {
		o0 = o3
		hm = hm + 4
		goto dG
	}
dF:
	Bb = *(*int32)(unsafe.Add(a, uint32(hl)))
	if Bb == 0 {
		goto dI
	}
	Fn12725(m, oY)
	a = m.M
dI:
	goto a
dJ:
	Lc = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Lc
	Ld = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Ld
	Le = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Le
	Lf = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Lf
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
bf:
	he = *(*int32)(unsafe.Add(a, uint32(l2)))
	ob = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741824 <= ob {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(he))) = ob + 1
dK:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = he
	goto d
dL:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dM:
	*(*int32)(unsafe.Add(a, uint32(d6))) = mP + 1
	goto af
dN:
	Aj = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if g7 == 0 {
		goto dO
	}
	Fn8571(m, g7, Aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dP:
	*(*int32)(unsafe.Add(a, uint32(dG))) = lO + 1
	goto aa
dQ:
	Ai = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if gX == 0 {
		goto dR
	}
	Fn8571(m, gX, Ai)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	*(*int32)(unsafe.Add(a, uint32(dE))) = lL + 1
	goto V
dT:
	Ah = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if gT == 0 {
		goto dU
	}
	Fn8571(m, gT, Ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dV:
	*(*int32)(unsafe.Add(a, uint32(dn))) = kS + 1
	goto P
dW:
	*(*int32)(unsafe.Add(a, uint32(cZ))) = jZ + 1
	goto J
dX:
	Ag = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if gF == 0 {
		goto dY
	}
	Fn8571(m, gF, Ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dZ:
	*(*int32)(unsafe.Add(a, uint32(cL))) = jA + 1
	goto E
d0:
	Af = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if gB == 0 {
		goto d1
	}
	Fn8571(m, gB, Af)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d2:
	*(*int32)(unsafe.Add(a, uint32(cJ))) = jx + 1
	goto z
d3:
	Ae = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if gx == 0 {
		goto d4
	}
	Fn8571(m, gx, Ae)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d5:
	oa = Fn1336(m, it)
	a = m.M
	if oa == 0 {
		goto d6
	}
	d = oa
	goto b
d7:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	if iv != -2147483647 {
		goto bf
	}
	Ad = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+136)))
	if uint32(Ad) < 49 {
		goto bf
	}
	eA = Fn12723(m, 8)
	a = m.M
	if eA == 0 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(eA)+4)) = 36
	*(*int32)(unsafe.Add(a, uint32(eA))) = 19598721
	n8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(n8)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578088
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = eA
	n9 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n9
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(n8)
	*(*int32)(unsafe.Add(a, uint32(l0))) = n9
	goto d
cG:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578088
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ct
	n7 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n7
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(l0))) = n7
	goto d
cD:
	uf = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	if uf != -2147483647 {
		goto d8
	}
	switch l1&255 + -2 {
	default:
	case 1, 6:
		goto d9
	case 2, 3:
		goto ea
	case 4, 5:
		goto eb
	case 7:
		goto ec
	case 8:
		goto ed
	case 9:
		goto ee
	case 10:
		goto ef
	case 11:
		goto eg
	case 12:
		goto eh
	case 13:
		goto ei
	case 14:
		goto ej
	case 15, 18:
		goto ek
	case 16:
		goto el
	case 17:
		goto em
	case 19:
		goto en
	case 20:
		goto eo
	case 21:
		goto ep
	case 22:
		goto eq
	case 23, 24, 29, 33, 34, 35, 36:
		goto er
	case 25:
		goto es
	case 26:
		goto et
	case 27:
		goto eu
	case 28:
		goto ev
	case 30:
		goto ew
	case 31:
		goto ex
	case 32:
		goto ey
	case 37:
		goto ez
	}
	Fn8722(m, b+8, c)
	a = m.M
	us = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if us != 0 {
		goto eA
	}
	aD = b + 112
	cz = b + 16
	ut = m.G0
	K = ut - 48
	m.G0 = K
	iS = *(*int32)(unsafe.Add(a, uint32(cz)))
	if iS == -1 {
		goto eB
	}
	Fn8835(m, K+8, cz)
	a = m.M
	if iS == 0 {
		goto eC
	}
	uu = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	Fn12725(m, uu)
	a = m.M
eC:
	uv = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uv != 0 {
		goto eD
	}
	uw = *(*int32)(unsafe.Add(a, uint32(K)+12))
	iU = uw
eE:
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = iU
	iV = 0
eF:
	*(*int32)(unsafe.Add(a, uint32(aD))) = iV
	m.G0 = K + 48
	ux = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ux == 0 {
		goto c
	}
	EG = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = EG
	EH = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = EH
	EI = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = EI
	EJ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = EJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
cA:
	gn = Fn12723(m, 8)
	a = m.M
	if gn == 0 {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(gn))) = 19581864
	iz = 41
	ct = gn
	goto cF
cB:
	gl = ix
	goto cC
eG:
	n6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= n6 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n6 + 1
	d = c
	goto b
eH:
	nU = *(*int32)(unsafe.Add(a, uint32(l3)+184))
	if nU == 0 {
		goto eI
	}
	bC = b + 112
	z4 = m.G0
	bD = z4 - 48
	m.G0 = bD
	nV = Fn862(m, nU, c)
	a = m.M
	if nV == 0 {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = nV
	nW = 0
eK:
	*(*int32)(unsafe.Add(a, uint32(bC))) = nW
	m.G0 = bD + 48
	z8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if z8 == 0 {
		goto eL
	}
	K8 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = K8
	K9 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = K9
	La = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = La
	Lb = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Lb
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
eM:
	er = b + 112
	nN = *(*int32)(unsafe.Add(a, uint32(l2)))
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+4))
	if nO == 20158236 {
		goto bg
	}
	z3 = Fn2627(m, nO, 20158236)
	a = m.M
	if z3 != 0 {
		goto bg
	}
	nP = *(*int32)(unsafe.Add(a, _consts[1]))
	if 1073741823 < nP {
		goto eN
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = nP + 1
eN:
	*(*int32)(unsafe.Add(a, uint32(er)+4)) = 20158236
	*(*int32)(unsafe.Add(a, uint32(er))) = nN
eO:
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	es = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if es == 0 {
		goto eP
	}
	bB = b + 112
	nR = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < nR {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = nR + 1
eQ:
	et = Fn12722(m, 8)
	a = m.M
	if et != 0 {
		goto eR
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eS:
	en = b + 360
	zJ = m.G0
	i = zJ - 96
	m.G0 = i
	nz = *(*int32)(unsafe.Add(a, uint32(l2)))
	zK = Fn595(m, nz)
	a = m.M
	if 0 < zK {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = 8
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = 19582288
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = 15
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 19759534
	zL = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i + 40
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i + 32
	*(*int32)(unsafe.Add(a, uint32(i))) = i + 95
	if zL != 2 {
		goto eU
	}
	nA = 20539684
eV:
	ha = *(*int32)(unsafe.Add(a, uint32(nA)))
	nB = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < nB {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(ha))) = nB + 1
eW:
	*(*int32)(unsafe.Add(a, uint32(en)+4)) = ha
	*(*int32)(unsafe.Add(a, uint32(en))) = nz
eX:
	m.G0 = i + 96
	nC = *(*int32)(unsafe.Add(a, uint32(b)+364))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if eo == 0 {
		goto eY
	}
	bz = b + 360
	nD = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < nD {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = nD + 1
eZ:
	ep = Fn12722(m, 8)
	a = m.M
	if ep != 0 {
		goto e0
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e1:
	Fn8764(m, b+112, l2, l3)
	a = m.M
	zI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if zI == 0 {
		goto c
	}
	KG = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = KG
	KH = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = KH
	KI = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = KI
	KJ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = KJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
e2:
	ai = b + 112
	zA = m.G0
	N = zA - 48
	m.G0 = N
	Fn8827(m, N+8, l2)
	a = m.M
	zB = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if zB != 1 {
		goto e3
	}
	Ky = *(*int64)(unsafe.Add(a, uint32(N)+40))
	*(*int64)(unsafe.Add(a, uint32(ai)+32)) = Ky
	Kz = *(*int64)(unsafe.Add(a, uint32(N)+32))
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = Kz
	KA = *(*int64)(unsafe.Add(a, uint32(N)+24))
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = KA
	KB = *(*int64)(unsafe.Add(a, uint32(N)+16))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = KB
	*(*int32)(unsafe.Add(a, uint32(ai))) = 1
l:
	m.G0 = N + 48
	zH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if zH == 0 {
		goto c
	}
	KC = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = KC
	KD = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = KD
	KE = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = KE
	KF = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = KF
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
e4:
	nn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < nn {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = nn + 1
e5:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = c
	no = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = no
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = no
	Fn8754(m, b+112, b+360, l3)
	a = m.M
	zk = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if zk != 1 {
		goto e6
	}
	Ke = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Ke
	Kf = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Kf
	Kg = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Kg
	Kh = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Kh
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
e7:
	ec = b + 112
	yR = m.G0
	h = yR - 96
	m.G0 = h
	m6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	yS = Fn8824(m, m6)
	a = m.M
	if yS != 0 {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = 7
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = 19608888
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = 15
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 19759534
	yT = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h + 40
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + 32
	*(*int32)(unsafe.Add(a, uint32(h))) = h + 95
	if yT != 2 {
		goto e9
	}
	m7 = 20539704
fa:
	g8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m8 = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < m8 {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(g8))) = m8 + 1
fb:
	*(*int32)(unsafe.Add(a, uint32(ec)+4)) = g8
	*(*int32)(unsafe.Add(a, uint32(ec))) = m6
fc:
	m.G0 = h + 96
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ed == 0 {
		goto fd
	}
	bq = b + 112
	na = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < na {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = na + 1
fe:
	ee = Fn12722(m, 8)
	a = m.M
	if ee != 0 {
		goto ff
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fg:
	F = b + 792
	mS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if mS == 20193232 {
		goto bh
	}
	yC = Fn2627(m, mS, 20193232)
	a = m.M
	if yC != 0 {
		goto bh
	}
	mT = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < mT {
		goto fh
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = mT + 1
fh:
	mU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mU {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = mU + 1
fi:
	d7 = Fn12722(m, 8)
	a = m.M
	if d7 == 0 {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(d7)+4)) = 20193232
	*(*int32)(unsafe.Add(a, uint32(d7))) = c
	mV = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+36)) = uint8(mV)
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = d7
	mW = 1
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = mW
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+8)) = uint8(mV)
	*(*int32)(unsafe.Add(a, uint32(F))) = mW
fk:
	yE = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if yE != 0 {
		goto dJ
	}
	yF = *(*int32)(unsafe.Add(a, uint32(b)+804))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = yF
	Jq = *(*int64)(unsafe.Add(a, uint32(b)+796))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Jq
	Fn8750(m, b+112, b+360, l3)
	a = m.M
	yG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if yG != 1 {
		goto fl
	}
	Jr = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Jr
	Js = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Js
	Jt = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Jt
	Ju = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Ju
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
fm:
	mQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mQ {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = mQ + 1
fn:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = c
	mR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = mR
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = mR
	Fn8754(m, b+112, b+360, l3)
	a = m.M
	yB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if yB != 1 {
		goto c
	}
	Jm = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Jm
	Jn = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Jn
	Jo = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Jo
	Jp = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Jp
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
fo:
	bl = b + 112
	yr = m.G0
	bm = yr - 48
	m.G0 = bm
	mL = Fn501(m, c)
	a = m.M
	if -1 < mL {
		goto fp
	}
	d3 = Fn4125(m)
	a = m.M
	if d3 == 0 {
		goto fq
	}
	ys = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	yt = *(*int32)(unsafe.Add(a, _consts[5]))
	if yt == 2 {
		goto fr
	}
	Fn8564(m, bm+47)
	a = m.M
fr:
	yu = *(*int32)(unsafe.Add(a, _consts[6]))
	if ys == yu {
		goto fs
	}
	Fn8565(m, bm+8, d3)
	a = m.M
ft:
	d4 = bm + 8
	Ji = *(*int64)(unsafe.Add(a, uint32(d4)+24))
	*(*int64)(unsafe.Add(a, uint32(bl)+32)) = Ji
	Jj = *(*int64)(unsafe.Add(a, uint32(d4)+16))
	*(*int64)(unsafe.Add(a, uint32(bl)+24)) = Jj
	Jk = *(*int64)(unsafe.Add(a, uint32(d4)+8))
	*(*int64)(unsafe.Add(a, uint32(bl)+16)) = Jk
	Jl = *(*int64)(unsafe.Add(a, uint32(d4)))
	*(*int64)(unsafe.Add(a, uint32(bl)+8)) = Jl
	mM = 1
fu:
	*(*int32)(unsafe.Add(a, uint32(bl))) = mM
	m.G0 = bm + 48
	yv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if yv != 0 {
		goto dB
	}
	ah = b + 112
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	yw = m.G0
	b3 = yw - 16
	m.G0 = b3
	t8 = base.I64_extend_i32_u(int32(4)) * base.I64_extend_i32_u(g4)
	if base.I32_wrap_i64(int64(uint64(t8)>>32)) != 0 {
		goto bi
	}
	bn = base.I32_wrap_i64(t8)
	if 2147483644 < uint32(bn) {
		goto bi
	}
	if bn != 0 {
		goto fv
	}
	*(*int64)(unsafe.Add(a, uint32(ah)+4)) = 17179869184
fw:
	g6 = 0
bj:
	*(*int32)(unsafe.Add(a, uint32(ah))) = g6
	m.G0 = b3 + 16
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	yA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if yA == 1 {
		goto dN
	}
	mN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mN
	mO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mO
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g7
	d5 = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	d6 = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	if d6 == mN {
		goto af
	}
	mP = *(*int32)(unsafe.Add(a, uint32(d6)))
	if mP < 1073741824 {
		goto dM
	}
	goto af
fx:
	IT = *(*int64)(unsafe.Add(a, uint32(l3)+160))
	*(*int64)(unsafe.Add(a, uint32(l3)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 4642
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = IT
	dS = b + 112
	mk = *(*int32)(unsafe.Add(a, uint32(l2)))
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+4))
	if ml == 20214160 {
		goto bk
	}
	x3 = Fn2627(m, ml, 20214160)
	a = m.M
	if x3 != 0 {
		goto bk
	}
	mm = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < mm {
		goto fy
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = mm + 1
fy:
	*(*int32)(unsafe.Add(a, uint32(dS)+4)) = 20214160
	*(*int32)(unsafe.Add(a, uint32(dS))) = mk
fz:
	mn = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dT == 0 {
		goto fA
	}
	bh = b + 112
	mo = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < mo {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = mo + 1
fB:
	dU = Fn12722(m, 8)
	a = m.M
	if dU != 0 {
		goto fC
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fD:
	Iu = *(*int64)(unsafe.Add(a, uint32(l3)+160))
	*(*int64)(unsafe.Add(a, uint32(l3)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 4642
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Iu
	dH = b + 112
	lP = *(*int32)(unsafe.Add(a, uint32(l2)))
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+4))
	if lQ == 20213584 {
		goto bl
	}
	xF = Fn2627(m, lQ, 20213584)
	a = m.M
	if xF != 0 {
		goto bl
	}
	lR = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < lR {
		goto fE
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = lR + 1
fE:
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = 20213584
	*(*int32)(unsafe.Add(a, uint32(dH))) = lP
fF:
	lS = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dI == 0 {
		goto fG
	}
	bd = b + 112
	lT = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < lT {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = lT + 1
fH:
	dJ = Fn12722(m, 8)
	a = m.M
	if dJ != 0 {
		goto fI
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fJ:
	ag = b + 112
	gU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	xA = m.G0
	b2 = xA - 16
	m.G0 = b2
	t7 = base.I64_extend_i32_u(int32(4)) * base.I64_extend_i32_u(gU)
	if base.I32_wrap_i64(int64(uint64(t7)>>32)) != 0 {
		goto bm
	}
	bc = base.I32_wrap_i64(t7)
	if 2147483644 < uint32(bc) {
		goto bm
	}
	if bc != 0 {
		goto fK
	}
	*(*int64)(unsafe.Add(a, uint32(ag)+4)) = 17179869184
fL:
	gW = 0
bn:
	*(*int32)(unsafe.Add(a, uint32(ag))) = gW
	m.G0 = b2 + 16
	gX = *(*int32)(unsafe.Add(a, uint32(b)+116))
	xE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if xE == 1 {
		goto dQ
	}
	lM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = lM
	lN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lN
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gX
	dF = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	dG = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	if dG == lM {
		goto aa
	}
	lO = *(*int32)(unsafe.Add(a, uint32(dG)))
	if lO < 1073741824 {
		goto dP
	}
	goto aa
fM:
	af = b + 112
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	xv = m.G0
	b1 = xv - 16
	m.G0 = b1
	t6 = base.I64_extend_i32_u(int32(4)) * base.I64_extend_i32_u(gQ)
	if base.I32_wrap_i64(int64(uint64(t6)>>32)) != 0 {
		goto bo
	}
	bb = base.I32_wrap_i64(t6)
	if 2147483644 < uint32(bb) {
		goto bo
	}
	if bb != 0 {
		goto fN
	}
	*(*int64)(unsafe.Add(a, uint32(af)+4)) = 17179869184
fO:
	gS = 0
bp:
	*(*int32)(unsafe.Add(a, uint32(af))) = gS
	m.G0 = b1 + 16
	gT = *(*int32)(unsafe.Add(a, uint32(b)+116))
	xz = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if xz == 1 {
		goto dT
	}
	lJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = lJ
	lK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lK
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gT
	dD = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	dE = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	if dE == lJ {
		goto V
	}
	lL = *(*int32)(unsafe.Add(a, uint32(dE)))
	if lL < 1073741824 {
		goto dS
	}
	goto V
fP:
	lC = 112
	lD = b + lC
	lE = 0
	xq = m.G0
	k = xq - lC
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = lE
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = 4294967296
	lF = Fn2152(m, c)
	a = m.M
	if lF != 0 {
		goto fQ
	}
	Fn8616(m, k+72)
	a = m.M
	Ip = *(*int64)(unsafe.Add(a, uint32(k)+96))
	*(*int64)(unsafe.Add(a, uint32(k)+56)) = Ip
	Iq = *(*int64)(unsafe.Add(a, uint32(k)+88))
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = Iq
	Ir = *(*int64)(unsafe.Add(a, uint32(k)+80))
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = Ir
	Is = *(*int64)(unsafe.Add(a, uint32(k)+72))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = Is
	lG = 1
fR:
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = lG
	xr = Fn8801(m, c, k+24, k+12, 19618064)
	a = m.M
	if xr == 0 {
		goto fS
	}
	Fn8600(m, 20089860, 55, k+111, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fT:
	xo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xp = int32(*(*uint8)(unsafe.Add(a, uint32(xo)+87)))
	if xp&32 != 0 {
		goto e4
	}
	lz = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < lz {
		goto fU
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = lz + 1
fU:
	ba = b + 112
	lA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lA {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = lA + 1
fV:
	dC = Fn12722(m, 8)
	a = m.M
	if dC != 0 {
		goto fW
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fX:
	xm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xn = int32(*(*uint8)(unsafe.Add(a, uint32(xm)+87)))
	if xn&32 != 0 {
		goto fm
	}
	lw = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < lw {
		goto fY
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = lw + 1
fY:
	a9 = b + 112
	lx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lx {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = lx + 1
fZ:
	dB = Fn12722(m, 8)
	a = m.M
	if dB != 0 {
		goto f0
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f1:
	xk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xl = int32(*(*uint8)(unsafe.Add(a, uint32(xk)+87)))
	if xl&4 != 0 {
		goto fJ
	}
	lt = *(*int32)(unsafe.Add(a, _consts[10]))
	if 1073741823 < lt {
		goto f2
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = lt + 1
f2:
	a8 = b + 112
	lu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lu {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = lu + 1
f3:
	dA = Fn12722(m, 8)
	a = m.M
	if dA != 0 {
		goto f4
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f5:
	xi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xj = int32(*(*uint8)(unsafe.Add(a, uint32(xi)+87)))
	if xj&2 != 0 {
		goto fM
	}
	lq = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < lq {
		goto f6
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = lq + 1
f6:
	a7 = b + 112
	lr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lr {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = lr + 1
f7:
	dz = Fn12722(m, 8)
	a = m.M
	if dz != 0 {
		goto f8
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ez:
	k5 = *(*int32)(unsafe.Add(a, uint32(l3)+184))
	if k5 == 0 {
		goto f9
	}
	a2 = b + 112
	w2 = m.G0
	a3 = w2 - 48
	m.G0 = a3
	k6 = Fn862(m, k5, c)
	a = m.M
	if k6 == 0 {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = k6
	k7 = 0
gb:
	*(*int32)(unsafe.Add(a, uint32(a2))) = k7
	m.G0 = a3 + 48
	w6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if w6 == 0 {
		goto gc
	}
	HW = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = HW
	HX = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = HX
	HY = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = HY
	HZ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = HZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
gd:
	HO = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = HO
	HP = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = HP
	HQ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = HQ
	HR = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = HR
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
ey:
	do = b + 112
	kV = *(*int32)(unsafe.Add(a, uint32(l2)))
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+4))
	if kW == 20158236 {
		goto bq
	}
	wU = Fn2627(m, kW, 20158236)
	a = m.M
	if wU != 0 {
		goto bq
	}
	kX = *(*int32)(unsafe.Add(a, _consts[1]))
	if 1073741823 < kX {
		goto ge
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = kX + 1
ge:
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = 20158236
	*(*int32)(unsafe.Add(a, uint32(do))) = kV
gf:
	kY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dp == 0 {
		goto gg
	}
	a1 = b + 112
	kZ = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < kZ {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = kZ + 1
gh:
	dq = Fn12722(m, 8)
	a = m.M
	if dq != 0 {
		goto gi
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ex:
	Fn8768(m, b+672, l2)
	a = m.M
	wR = *(*int32)(unsafe.Add(a, uint32(b)+672))
	if wR != 0 {
		goto di
	}
	gN = b + 672 | 4
	kT = *(*int32)(unsafe.Add(a, uint32(gN)+4))
	wS = *(*int32)(unsafe.Add(a, uint32(gN)+8))
	kU = Fn3049(m, kT, wS)
	a = m.M
	if kU == 0 {
		goto gj
	}
	wT = *(*int32)(unsafe.Add(a, uint32(gN)))
	if wT == 0 {
		goto gk
	}
	Fn12725(m, kT)
	a = m.M
gk:
	d = kU
	goto b
ew:
	Fn8767(m, b+112, l2)
	a = m.M
	wQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if wQ == 0 {
		goto c
	}
	HE = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = HE
	HF = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = HF
	HG = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = HG
	HH = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = HH
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
ev:
	dj = b + 112
	wL = m.G0
	g = wL - 96
	m.G0 = g
	kL = *(*int32)(unsafe.Add(a, uint32(l2)))
	wM = Fn595(m, kL)
	a = m.M
	if 0 < wM {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = 8
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = 19582288
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = 15
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 19759534
	wN = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 40
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + 32
	*(*int32)(unsafe.Add(a, uint32(g))) = g + 95
	if wN != 2 {
		goto gm
	}
	kM = 20539684
gn:
	gM = *(*int32)(unsafe.Add(a, uint32(kM)))
	kN = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < kN {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(gM))) = kN + 1
gp:
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = gM
	*(*int32)(unsafe.Add(a, uint32(dj))) = kL
gq:
	m.G0 = g + 96
	kO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dk == 0 {
		goto gr
	}
	a0 = b + 112
	kP = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < kP {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = kP + 1
gs:
	dl = Fn12722(m, 8)
	a = m.M
	if dl != 0 {
		goto gt
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eu:
	aW = b + 112
	ww = 20507288
	wx = m.G0
	aX = wx - 16
	m.G0 = aX
	Hj = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(aX)+4)) = Hj
	wy = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aX + 15
	if wy != 2 {
		goto gu
	}
	ky = 20507300
gv:
	m.G0 = aX + 16
	wA = *(*int32)(unsafe.Add(a, uint32(ky)))
	wB = m.G0
	aY = wB - 48
	m.G0 = aY
	kz = Fn2167(m, c, wA)
	a = m.M
	if kz == 0 {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = kz
	kA = 0
gx:
	*(*int32)(unsafe.Add(a, uint32(aW))) = kA
	m.G0 = aY + 48
	wF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if wF != 0 {
		goto gy
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ae
	dh = b + 360
	wG = m.G0
	di = wG - 16
	m.G0 = di
	kB = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	wH = *(*int32)(unsafe.Add(a, uint32(dh)))
	aZ = *(*int32)(unsafe.Add(a, uint32(wH)+4))
	kC = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < kC {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = kC + 1
gz:
	*(*int32)(unsafe.Add(a, uint32(di)+12)) = aZ
	wI = Fn8694(m, kB, dh, di+12)
	a = m.M
	kD = wI & 255
	if kD != 39 {
		kE = kD
		goto gA
	}
	wJ = Fn8695(m, kB, dh)
	a = m.M
	kE = wJ & 255
gA:
	kF = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < kF {
		goto br
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = kG
	if kG != 0 {
		goto br
	}
	Fn2144(m, aZ)
	a = m.M
br:
	Fn8696(m, b+112, kE, dh, l3)
	a = m.M
	m.G0 = di + 16
	wK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if wK != 1 {
		goto gB
	}
	Ho = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Ho
	Hp = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Hp
	Hq = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Hq
	Hr = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Hr
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	kH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < kH {
		goto a
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = kI
	if kI != 0 {
		goto a
	}
	Fn2144(m, ae)
	a = m.M
	goto a
et:
	Fn8764(m, b+112, l2, l3)
	a = m.M
	wv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if wv == 0 {
		goto c
	}
	Hf = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Hf
	Hg = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Hg
	Hh = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Hh
	Hi = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Hi
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
es:
	ad = b + 112
	wn = m.G0
	L = wn - 48
	m.G0 = L
	Fn8827(m, L+8, l2)
	a = m.M
	wo = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if wo != 1 {
		goto gC
	}
	G7 = *(*int64)(unsafe.Add(a, uint32(L)+40))
	*(*int64)(unsafe.Add(a, uint32(ad)+32)) = G7
	G8 = *(*int64)(unsafe.Add(a, uint32(L)+32))
	*(*int64)(unsafe.Add(a, uint32(ad)+24)) = G8
	G9 = *(*int64)(unsafe.Add(a, uint32(L)+24))
	*(*int64)(unsafe.Add(a, uint32(ad)+16)) = G9
	Ha = *(*int64)(unsafe.Add(a, uint32(L)+16))
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = Ha
	*(*int32)(unsafe.Add(a, uint32(ad))) = 1
m:
	m.G0 = L + 48
	wu = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if wu == 0 {
		goto c
	}
	Hb = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Hb
	Hc = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Hc
	Hd = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Hd
	He = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = He
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
eq:
	Fn8761(m, b+632, c)
	a = m.M
	wk = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if wk != 0 {
		goto da
	}
	wl = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+205)))
	Fn8762(m, b+112, wl, b+632|4)
	a = m.M
	wm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if wm != 1 {
		goto c
	}
	G3 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = G3
	G4 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = G4
	G5 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = G5
	G6 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
ep:
	we = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+204)))
	dc = b + 360
	wf = m.G0
	u = wf - 80
	m.G0 = u
	kr = *(*int32)(unsafe.Add(a, uint32(l2)))
	wg = Fn8716(m, kr)
	a = m.M
	if wg != 0 {
		goto gD
	}
	Fn8826(m, u+8)
	a = m.M
	wh = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if wh == 1 {
		goto gE
	}
	wi = *(*int32)(unsafe.Add(a, uint32(u)+12))
	gK = *(*int32)(unsafe.Add(a, uint32(wi)+8))
	ks = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < ks {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(gK))) = ks + 1
gF:
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = gK
	*(*int32)(unsafe.Add(a, uint32(dc))) = kr
gG:
	m.G0 = u + 80
	kt = *(*int32)(unsafe.Add(a, uint32(b)+364))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if dd == 0 {
		goto gH
	}
	aU = b + 360
	ku = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < ku {
		goto gI
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = ku + 1
gI:
	de = Fn12722(m, 8)
	a = m.M
	if de != 0 {
		goto gJ
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eo:
	v8 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+204)))
	c9 = b + 360
	v9 = m.G0
	t = v9 - 80
	m.G0 = t
	km = *(*int32)(unsafe.Add(a, uint32(l2)))
	wa = Fn8715(m, km)
	a = m.M
	if wa != 0 {
		goto gK
	}
	Fn8826(m, t+8)
	a = m.M
	wb = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if wb == 1 {
		goto gL
	}
	wc = *(*int32)(unsafe.Add(a, uint32(t)+12))
	gJ = *(*int32)(unsafe.Add(a, uint32(wc)))
	kn = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < kn {
		goto gM
	}
	*(*int32)(unsafe.Add(a, uint32(gJ))) = kn + 1
gM:
	*(*int32)(unsafe.Add(a, uint32(c9)+4)) = gJ
	*(*int32)(unsafe.Add(a, uint32(c9))) = km
gN:
	m.G0 = t + 80
	ko = *(*int32)(unsafe.Add(a, uint32(b)+364))
	da = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if da == 0 {
		goto gO
	}
	aT = b + 360
	kp = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < kp {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = kp + 1
gP:
	db = Fn12722(m, 8)
	a = m.M
	if db != 0 {
		goto gQ
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
en:
	v2 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+204)))
	c6 = b + 360
	v3 = m.G0
	s = v3 - 80
	m.G0 = s
	kh = *(*int32)(unsafe.Add(a, uint32(l2)))
	v4 = Fn8714(m, kh)
	a = m.M
	if v4 != 0 {
		goto gR
	}
	Fn8826(m, s+8)
	a = m.M
	v5 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if v5 == 1 {
		goto gS
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(v6)+4))
	ki = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < ki {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(gI))) = ki + 1
gT:
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = gI
	*(*int32)(unsafe.Add(a, uint32(c6))) = kh
gU:
	m.G0 = s + 80
	kj = *(*int32)(unsafe.Add(a, uint32(b)+364))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if c7 == 0 {
		goto gV
	}
	aS = b + 360
	kk = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < kk {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = kk + 1
gW:
	c8 = Fn12722(m, 8)
	a = m.M
	if c8 != 0 {
		goto gX
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gY:
	kf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kf {
		goto gZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = kf + 1
gZ:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = c
	kg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = kg
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = kg
	Fn8754(m, b+112, b+360, l3)
	a = m.M
	v1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v1 != 1 {
		goto c
	}
	Go = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Go
	Gp = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Gp
	Gq = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Gq
	Gr = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Gr
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
em:
	c1 = b + 112
	vN = m.G0
	f = vN - 96
	m.G0 = f
	j7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	vO = Fn8824(m, j7)
	a = m.M
	if vO != 0 {
		goto g0
	}
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 7
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 19608888
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 15
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 19759534
	vP = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 40
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + 32
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 95
	if vP != 2 {
		goto g1
	}
	j8 = 20539704
g2:
	gG = *(*int32)(unsafe.Add(a, uint32(j8)))
	j9 = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < j9 {
		goto g3
	}
	*(*int32)(unsafe.Add(a, uint32(gG))) = j9 + 1
g3:
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = gG
	*(*int32)(unsafe.Add(a, uint32(c1))) = j7
g4:
	m.G0 = f + 96
	ka = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c2 == 0 {
		goto g5
	}
	aQ = b + 112
	kb = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < kb {
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = kb + 1
g6:
	c3 = Fn12722(m, 8)
	a = m.M
	if c3 != 0 {
		goto g7
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
el:
	C = b + 552
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j0 == 20193232 {
		goto bs
	}
	vI = Fn2627(m, j0, 20193232)
	a = m.M
	if vI != 0 {
		goto bs
	}
	j1 = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < j1 {
		goto g8
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = j1 + 1
g8:
	j2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j2 {
		goto g9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j2 + 1
g9:
	c0 = Fn12722(m, 8)
	a = m.M
	if c0 == 0 {
		goto ha
	}
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = 20193232
	*(*int32)(unsafe.Add(a, uint32(c0))) = c
	j3 = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+36)) = uint8(j3)
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = c0
	j4 = 1
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = j4
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+8)) = uint8(j3)
	*(*int32)(unsafe.Add(a, uint32(C))) = j4
hb:
	vK = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if vK != 0 {
		goto c9
	}
	vL = *(*int32)(unsafe.Add(a, uint32(b)+564))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = vL
	FY = *(*int64)(unsafe.Add(a, uint32(b)+556))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = FY
	Fn8750(m, b+112, b+360, l3)
	a = m.M
	vM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if vM != 1 {
		goto c
	}
	FZ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = FZ
	F0 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = F0
	F1 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = F1
	F2 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
ej:
	aN = b + 112
	vy = m.G0
	aO = vy - 48
	m.G0 = aO
	jV = Fn501(m, c)
	a = m.M
	if -1 < jV {
		goto hc
	}
	cW = Fn4125(m)
	a = m.M
	if cW == 0 {
		goto hd
	}
	vz = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	vA = *(*int32)(unsafe.Add(a, _consts[5]))
	if vA == 2 {
		goto he
	}
	Fn8564(m, aO+47)
	a = m.M
he:
	vB = *(*int32)(unsafe.Add(a, _consts[6]))
	if vz == vB {
		goto hf
	}
	Fn8565(m, aO+8, cW)
	a = m.M
hg:
	cX = aO + 8
	FU = *(*int64)(unsafe.Add(a, uint32(cX)+24))
	*(*int64)(unsafe.Add(a, uint32(aN)+32)) = FU
	FV = *(*int64)(unsafe.Add(a, uint32(cX)+16))
	*(*int64)(unsafe.Add(a, uint32(aN)+24)) = FV
	FW = *(*int64)(unsafe.Add(a, uint32(cX)+8))
	*(*int64)(unsafe.Add(a, uint32(aN)+16)) = FW
	FX = *(*int64)(unsafe.Add(a, uint32(cX)))
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = FX
	jW = 1
hh:
	*(*int32)(unsafe.Add(a, uint32(aN))) = jW
	m.G0 = aO + 48
	vC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if vC != 0 {
		goto c1
	}
	ac = b + 112
	gC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	vD = m.G0
	b0 = vD - 16
	m.G0 = b0
	t3 = base.I64_extend_i32_u(int32(4)) * base.I64_extend_i32_u(gC)
	if base.I32_wrap_i64(int64(uint64(t3)>>32)) != 0 {
		goto bt
	}
	aP = base.I32_wrap_i64(t3)
	if 2147483644 < uint32(aP) {
		goto bt
	}
	if aP != 0 {
		goto hi
	}
	*(*int64)(unsafe.Add(a, uint32(ac)+4)) = 17179869184
hj:
	gE = 0
bu:
	*(*int32)(unsafe.Add(a, uint32(ac))) = gE
	m.G0 = b0 + 16
	gF = *(*int32)(unsafe.Add(a, uint32(b)+116))
	vH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if vH == 1 {
		goto dX
	}
	jX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jY
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gF
	cY = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	cZ = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	if cZ == jX {
		goto J
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if jZ < 1073741824 {
		goto dW
	}
	goto J
ei:
	FD = *(*int64)(unsafe.Add(a, uint32(l3)+160))
	*(*int64)(unsafe.Add(a, uint32(l3)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 4642
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = FD
	cR = b + 112
	jL = *(*int32)(unsafe.Add(a, uint32(l2)))
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+4))
	if jM == 20214160 {
		goto bv
	}
	vr = Fn2627(m, jM, 20214160)
	a = m.M
	if vr != 0 {
		goto bv
	}
	jN = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < jN {
		goto hk
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = jN + 1
hk:
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = 20214160
	*(*int32)(unsafe.Add(a, uint32(cR))) = jL
hl:
	jO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cS == 0 {
		goto hm
	}
	aL = b + 112
	jP = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < jP {
		goto hn
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = jP + 1
hn:
	cT = Fn12722(m, 8)
	a = m.M
	if cT != 0 {
		goto ho
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eh:
	Fm = *(*int64)(unsafe.Add(a, uint32(l3)+160))
	*(*int64)(unsafe.Add(a, uint32(l3)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 4642
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Fm
	cM = b + 112
	jB = *(*int32)(unsafe.Add(a, uint32(l2)))
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+4))
	if jC == 20213584 {
		goto bw
	}
	vk = Fn2627(m, jC, 20213584)
	a = m.M
	if vk != 0 {
		goto bw
	}
	jD = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < jD {
		goto hp
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = jD + 1
hp:
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = 20213584
	*(*int32)(unsafe.Add(a, uint32(cM))) = jB
hq:
	jE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cN == 0 {
		goto hr
	}
	aJ = b + 112
	jF = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < jF {
		goto hs
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = jF + 1
hs:
	cO = Fn12722(m, 8)
	a = m.M
	if cO != 0 {
		goto ht
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hu:
	ab = b + 112
	gy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	vf = m.G0
	bZ = vf - 16
	m.G0 = bZ
	t2 = base.I64_extend_i32_u(int32(4)) * base.I64_extend_i32_u(gy)
	if base.I32_wrap_i64(int64(uint64(t2)>>32)) != 0 {
		goto bx
	}
	aI = base.I32_wrap_i64(t2)
	if 2147483644 < uint32(aI) {
		goto bx
	}
	if aI != 0 {
		goto hv
	}
	*(*int64)(unsafe.Add(a, uint32(ab)+4)) = 17179869184
hw:
	gA = 0
by:
	*(*int32)(unsafe.Add(a, uint32(ab))) = gA
	m.G0 = bZ + 16
	gB = *(*int32)(unsafe.Add(a, uint32(b)+116))
	vj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if vj == 1 {
		goto d0
	}
	jy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jz
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gB
	cK = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	cL = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	if cL == jy {
		goto E
	}
	jA = *(*int32)(unsafe.Add(a, uint32(cL)))
	if jA < 1073741824 {
		goto dZ
	}
	goto E
hx:
	aa = b + 112
	gu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	va = m.G0
	bY = va - 16
	m.G0 = bY
	t1 = base.I64_extend_i32_u(int32(4)) * base.I64_extend_i32_u(gu)
	if base.I32_wrap_i64(int64(uint64(t1)>>32)) != 0 {
		goto bz
	}
	aH = base.I32_wrap_i64(t1)
	if 2147483644 < uint32(aH) {
		goto bz
	}
	if aH != 0 {
		goto hy
	}
	*(*int64)(unsafe.Add(a, uint32(aa)+4)) = 17179869184
hz:
	gw = 0
bA:
	*(*int32)(unsafe.Add(a, uint32(aa))) = gw
	m.G0 = bY + 16
	gx = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ve = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ve == 1 {
		goto d3
	}
	jv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jw
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gx
	cI = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	cJ = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	if cJ == jv {
		goto z
	}
	jx = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if jx < 1073741824 {
		goto d2
	}
	goto z
ee:
	cF = b + 112
	jk = *(*int32)(unsafe.Add(a, uint32(l2)))
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+4))
	if jl == 20152128 {
		goto bB
	}
	u1 = Fn2627(m, jl, 20152128)
	a = m.M
	if u1 != 0 {
		goto bB
	}
	jm = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < jm {
		goto hA
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = jm + 1
hA:
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = 20152128
	*(*int32)(unsafe.Add(a, uint32(cF))) = jk
hB:
	jn = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cG == 0 {
		goto hC
	}
	aF = b + 112
	jo = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < jo {
		goto hD
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = jo + 1
hD:
	cH = Fn12722(m, 8)
	a = m.M
	if cH != 0 {
		goto hE
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hF:
	uU = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+206)))
	uV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn8734(m, b+432, uU, c+16, uV)
	a = m.M
	uW = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if uW != 1 {
		goto hG
	}
	E1 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = E1
	E2 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = E2
	E3 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = E3
	E4 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
hH:
	gr = b + 112
	gs = 0
	uN = m.G0
	bX = uN - 16
	m.G0 = bX
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = gs
	je = Fn3114(m, c, bX+12)
	a = m.M
	if je == gs {
		goto hI
	}
	uO = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	*(*int32)(unsafe.Add(a, uint32(gr)+8)) = uO
	*(*int32)(unsafe.Add(a, uint32(gr)+4)) = je
	jf = gs
hJ:
	*(*int32)(unsafe.Add(a, uint32(gr))) = jf
	m.G0 = bX + 16
	uP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if uP != 1 {
		goto hK
	}
	EY = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = EY
	EZ = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = EZ
	E0 = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = E0
	uQ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = uQ
	uR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = uR
	goto a
d9:
	jd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= jd {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jd + 1
	d = c
	goto b
eb:
	i6 = 112
	i7 = b + i6
	i8 = 0
	uI = m.G0
	j = uI - i6
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = i8
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = 4294967296
	i9 = Fn2152(m, c)
	a = m.M
	if i9 != 0 {
		goto hL
	}
	Fn8616(m, j+72)
	a = m.M
	ET = *(*int64)(unsafe.Add(a, uint32(j)+96))
	*(*int64)(unsafe.Add(a, uint32(j)+56)) = ET
	EU = *(*int64)(unsafe.Add(a, uint32(j)+88))
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = EU
	EV = *(*int64)(unsafe.Add(a, uint32(j)+80))
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = EV
	EW = *(*int64)(unsafe.Add(a, uint32(j)+72))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = EW
	ja = 1
hM:
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = ja
	uJ = Fn8801(m, c, j+24, j+12, 19618064)
	a = m.M
	if uJ == 0 {
		goto hN
	}
	Fn8600(m, 20089860, 55, j+111, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ea:
	Z = b + 112
	uB = m.G0
	cD = uB - 48
	m.G0 = cD
	uC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uC == 20182860 {
		goto hO
	}
	bV = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < bV {
		goto al
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = bV + 1
	if bV == 1073741823 {
		goto al
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = bV
	if bV != 0 {
		goto al
	}
	Fn2144(m, 20182860)
	a = m.M
al:
	ua = Fn1341(m, c)
	a = m.M
	if base.F64_eq(ua, float64(-1)) != 0 {
		goto hP
	}
hQ:
	*(*float64)(unsafe.Add(a, uint32(Z)+8)) = ua
hR:
	t0 = 0
hS:
	*(*int64)(unsafe.Add(a, uint32(Z))) = t0
	m.G0 = cD + 48
	it = *(*float64)(unsafe.Add(a, uint32(b)+120))
	uG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if uG != 0 {
		goto cI
	}
	if uint64(base.I64_reinterpret_f64(it)<<1) < 18437736874454810624 {
		goto hT
	}
	uH = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+207)))
	if uH&255 == 0 {
		goto hU
	}
hT:
	if l1&255 != 4 {
		goto d5
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= i4 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i4 + 1
	d = c
	goto b
er:
	aC = b + 112
	uq = m.G0
	Y = uq - 48
	m.G0 = Y
	iQ = Fn2152(m, c)
	a = m.M
	if iQ != 0 {
		goto hV
	}
	Fn8616(m, Y+16)
	a = m.M
	Ex = *(*int64)(unsafe.Add(a, uint32(Y)+40))
	*(*int64)(unsafe.Add(a, uint32(aC)+32)) = Ex
	Ey = *(*int64)(unsafe.Add(a, uint32(Y)+32))
	*(*int64)(unsafe.Add(a, uint32(aC)+24)) = Ey
	Ez = *(*int64)(unsafe.Add(a, uint32(Y)+24))
	*(*int64)(unsafe.Add(a, uint32(aC)+16)) = Ez
	EA = *(*int64)(unsafe.Add(a, uint32(Y)+16))
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = EA
	iR = 1
hW:
	*(*int32)(unsafe.Add(a, uint32(aC))) = iR
	m.G0 = Y + 48
	ur = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ur != 0 {
		goto gd
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bT {
		d = V
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bT + 1
	if bT == 1073741823 {
		d = V
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bT
	if bT != 0 {
		d = V
		goto b
	}
	Fn2144(m, V)
	a = m.M
	d = V
	goto b
ek:
	uo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	up = int32(*(*uint8)(unsafe.Add(a, uint32(uo)+87)))
	if up&32 != 0 {
		goto gY
	}
	iN = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < iN {
		goto hX
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = iN + 1
hX:
	aB = b + 112
	iO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iO {
		goto hY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iO + 1
hY:
	cy = Fn12722(m, 8)
	a = m.M
	if cy != 0 {
		goto hZ
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eg:
	um = *(*int32)(unsafe.Add(a, uint32(c)+4))
	un = int32(*(*uint8)(unsafe.Add(a, uint32(um)+87)))
	if un&4 != 0 {
		goto hu
	}
	iK = *(*int32)(unsafe.Add(a, _consts[10]))
	if 1073741823 < iK {
		goto h0
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = iK + 1
h0:
	aA = b + 112
	iL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iL {
		goto h1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iL + 1
h1:
	cx = Fn12722(m, 8)
	a = m.M
	if cx != 0 {
		goto h2
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ef:
	uk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ul = int32(*(*uint8)(unsafe.Add(a, uint32(uk)+87)))
	if ul&2 != 0 {
		goto hx
	}
	iH = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < iH {
		goto h3
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = iH + 1
h3:
	az = b + 112
	iI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iI {
		goto h4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iI + 1
h4:
	cw = Fn12722(m, 8)
	a = m.M
	if cw != 0 {
		goto h5
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ed:
	ui = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uj = int32(*(*uint8)(unsafe.Add(a, uint32(ui)+87)))
	if uj&8 != 0 {
		goto hF
	}
	iE = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < iE {
		goto h6
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = iE + 1
h6:
	ay = b + 400
	iF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iF {
		goto h7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iF + 1
h7:
	cv = Fn12722(m, 8)
	a = m.M
	if cv != 0 {
		goto h8
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ec:
	ug = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uh = int32(*(*uint8)(unsafe.Add(a, uint32(ug)+87)))
	if uh&16 != 0 {
		goto hH
	}
	iB = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < iB {
		goto h9
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = iB + 1
h9:
	ax = b + 360
	iC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iC {
		goto ia
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iC + 1
ia:
	cu = Fn12722(m, 8)
	a = m.M
	if cu != 0 {
		goto ib
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d8:
	switch l1&255 + -7 {
	case 0:
		goto fP
	default:
		goto eG
	case 5:
		goto f5
	case 6:
		goto f1
	case 7:
		goto fD
	case 8:
		goto fx
	case 9:
		goto fo
	case 10:
		goto fX
	case 11:
		goto fg
	case 12:
		goto e7
	case 13:
		goto fT
	case 20:
		goto e2
	case 21:
		goto e1
	case 23:
		goto eS
	case 27:
		goto eM
	case 32:
		goto eH
	}
ic:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Ed = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Ed
	Ee = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Ee
	Ef = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Ef
	Eg = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Eg
	goto a
ib:
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(cu))) = c
	iD = 0
	*(*uint8)(unsafe.Add(a, uint32(ax)+28)) = uint8(iD)
	*(*int32)(unsafe.Add(a, uint32(ax)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = cu
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(iD)
	goto ic
id:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Eh = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Eh
	Ei = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Ei
	Ej = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Ej
	Ek = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Ek
	goto a
h8:
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = 20154224
	*(*int32)(unsafe.Add(a, uint32(cv))) = c
	iG = 0
	*(*uint8)(unsafe.Add(a, uint32(ay)+28)) = uint8(iG)
	*(*int32)(unsafe.Add(a, uint32(ay)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(ay)+20)) = cv
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(iG)
	goto id
ie:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	El = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = El
	Em = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Em
	En = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = En
	Eo = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Eo
	goto a
h5:
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = 20187664
	*(*int32)(unsafe.Add(a, uint32(cw))) = c
	iJ = 0
	*(*uint8)(unsafe.Add(a, uint32(az)+28)) = uint8(iJ)
	*(*int32)(unsafe.Add(a, uint32(az)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(az)+20)) = cw
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(iJ)
	goto ie
ig:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Ep = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Ep
	Eq = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Eq
	Er = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Er
	Es = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Es
	goto a
h2:
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = 20216096
	*(*int32)(unsafe.Add(a, uint32(cx))) = c
	iM = 0
	*(*uint8)(unsafe.Add(a, uint32(aA)+28)) = uint8(iM)
	*(*int32)(unsafe.Add(a, uint32(aA)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = cx
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(iM)
	goto ig
ih:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Et = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Et
	Eu = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Eu
	Ev = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Ev
	Ew = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Ew
	goto a
hZ:
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(cy))) = c
	iP = 0
	*(*uint8)(unsafe.Add(a, uint32(aB)+28)) = uint8(iP)
	*(*int32)(unsafe.Add(a, uint32(aB)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(aB)+20)) = cy
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(iP)
	goto ih
hV:
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = iQ
	iR = 0
	goto hW
eA:
	Fn8724(m, b+8)
	a = m.M
	iW = b + 360
	Fn8725(m, iW, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = base.I64_extend_i32_u(int32(4641))<<32 | base.I64_extend_i32_u(iW)
	aE = b + 112
	iX = 16777665
	gp = b + 400
	uy = m.G0
	bU = uy - 16
	m.G0 = bU
	if gp&1 == 0 {
		goto ii
	}
	cA = Fn12722(m, 8)
	a = m.M
	if cA == 0 {
		goto ij
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = iX
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = int32(uint32(gp) >> 1)
	iY = 19578072
	iZ = cA
ik:
	i0 = 0
	*(*uint8)(unsafe.Add(a, uint32(aE)+28)) = uint8(i0)
	*(*int32)(unsafe.Add(a, uint32(aE)+24)) = iY
	*(*int32)(unsafe.Add(a, uint32(aE)+20)) = iZ
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(i0)
	m.G0 = bU + 16
	i1 = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = i1
	EL = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = EL
	EM = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = EM
	EN = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = EN
	EO = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = EO
	uA = *(*int32)(unsafe.Add(a, uint32(b)+360))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+364))
	switch uA + i1 {
	case 0:
		goto il
	case 1:
		goto n
	default:
	}
	Fn12725(m, cC)
	a = m.M
n:
	goto a
eD:
	EC = *(*int64)(unsafe.Add(a, uint32(K)+40))
	*(*int64)(unsafe.Add(a, uint32(aD)+32)) = EC
	ED = *(*int64)(unsafe.Add(a, uint32(K)+32))
	*(*int64)(unsafe.Add(a, uint32(aD)+24)) = ED
	EE = *(*int64)(unsafe.Add(a, uint32(K)+24))
	*(*int64)(unsafe.Add(a, uint32(aD)+16)) = EE
	EF = *(*int64)(unsafe.Add(a, uint32(K)+16))
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = EF
	iV = 1
	goto eF
eB:
	EB = *(*int64)(unsafe.Add(a, uint32(cz)+8))
	iT = Fn1669(m, EB)
	a = m.M
	if iT != 0 {
		iU = iT
		goto eE
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
im:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ij:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ii:
	Fn8591(m, bU+4, iX, gp)
	a = m.M
	cB = Fn12722(m, 12)
	a = m.M
	if cB == 0 {
		goto im
	}
	uz = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	*(*int32)(unsafe.Add(a, uint32(cB)+8)) = uz
	EK = *(*int64)(unsafe.Add(a, uint32(bU)+4))
	*(*int64)(unsafe.Add(a, uint32(cB))) = EK
	iY = 19577000
	iZ = cB
	goto ik
il:
	i2 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < i2 {
		goto n
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = i3
	if i3 != 0 {
		goto n
	}
	Fn2144(m, cC)
	a = m.M
	goto n
hP:
	cE = Fn4125(m)
	a = m.M
	if cE == 0 {
		goto hQ
	}
	uD = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	uE = *(*int32)(unsafe.Add(a, _consts[5]))
	if uE == 2 {
		goto in
	}
	Fn8564(m, cD+47)
	a = m.M
in:
	uF = *(*int32)(unsafe.Add(a, _consts[6]))
	if uD != uF {
		goto io
	}
	Fn8570(m, cE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hO:
	OL = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(Z)+8)) = OL
	goto hR
io:
	bW = cD + 8
	Fn8565(m, bW, cE)
	a = m.M
	EP = *(*int64)(unsafe.Add(a, uint32(bW)+24))
	*(*int64)(unsafe.Add(a, uint32(Z)+32)) = EP
	EQ = *(*int64)(unsafe.Add(a, uint32(bW)+16))
	*(*int64)(unsafe.Add(a, uint32(Z)+24)) = EQ
	ER = *(*int64)(unsafe.Add(a, uint32(bW)+8))
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = ER
	ES = *(*int64)(unsafe.Add(a, uint32(bW)))
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = ES
	t0 = 1
	goto hS
hU:
	i5 = *(*int32)(unsafe.Add(a, _consts[18]))
	if 1073741824 <= i5 {
		goto ip
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = i5 + 1
ip:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20198636
	goto a
iq:
	gq = b + 112
	jb = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	uL = *(*int32)(unsafe.Add(a, uint32(gq)+8))
	jc = Fn3049(m, jb, uL)
	a = m.M
	if jc == 0 {
		goto ir
	}
	uM = *(*int32)(unsafe.Add(a, uint32(gq)))
	if uM == 0 {
		goto is
	}
	Fn12725(m, jb)
	a = m.M
is:
	d = jc
	goto b
hL:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = i9
	ja = i8
	goto hM
hN:
	uK = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(i7)+8)) = uK
	EX = *(*int64)(unsafe.Add(a, uint32(j)+12))
	*(*int64)(unsafe.Add(a, uint32(i7))) = EX
	m.G0 = j + 112
	goto iq
ir:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hI:
	Fn8616(m, b+120)
	a = m.M
	jf = 1
	goto hJ
hK:
	uS = *(*int32)(unsafe.Add(a, uint32(b)+116))
	uT = *(*int32)(unsafe.Add(a, uint32(b)+120))
	jg = Fn3049(m, uS, uT)
	a = m.M
	if jg != 0 {
		d = jg
		goto b
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hG:
	uX = *(*int32)(unsafe.Add(a, uint32(b)+444))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = uX
	E5 = *(*int64)(unsafe.Add(a, uint32(b)+436))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = E5
	jh = b + 112
	gt = b + 360
	ji = *(*int32)(unsafe.Add(a, uint32(gt)+4))
	uY = *(*int32)(unsafe.Add(a, uint32(gt)+8))
	jj = Fn3049(m, ji, uY)
	a = m.M
	if jj == 0 {
		goto it
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(gt)))
	if uZ < 1 {
		goto iu
	}
	Fn12725(m, ji)
	a = m.M
iu:
	*(*int32)(unsafe.Add(a, uint32(jh))) = 0
	*(*int32)(unsafe.Add(a, uint32(jh)+4)) = jj
	u0 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u0 != 1 {
		goto c
	}
	E6 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = E6
	E7 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = E7
	E8 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = E8
	E9 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E9
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
it:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(cF))) = 0
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = l2
	goto hB
hC:
	aG = b + 112
	jq = *(*int32)(unsafe.Add(a, uint32(jn)))
	u2 = m.G0
	z = u2 - 48
	m.G0 = z
	u3 = Fn642(m, jq)
	a = m.M
	u4 = Fn641(m, jq)
	a = m.M
	u5 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+206))))
	Fn8734(m, z+8, u5, u3, u4)
	a = m.M
	jr = 1
	u6 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if u6 != jr {
		goto iv
	}
	Fe = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(aG)+16)) = Fe
	Ff = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(aG)+24)) = Ff
	Fg = *(*int64)(unsafe.Add(a, uint32(z)+40))
	*(*int64)(unsafe.Add(a, uint32(aG)+32)) = Fg
	Fh = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = Fh
	ju = jr
iw:
	*(*int32)(unsafe.Add(a, uint32(aG))) = ju
	m.G0 = z + 48
	u9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u9 != 1 {
		goto c
	}
	Fi = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Fi
	Fj = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Fj
	Fk = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Fk
	Fl = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Fl
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
ix:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fa = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Fa
	Fb = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Fb
	Fc = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Fc
	Fd = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Fd
	goto a
hE:
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = jn
	*(*int32)(unsafe.Add(a, uint32(cH))) = cG
	jp = 0
	*(*uint8)(unsafe.Add(a, uint32(aF)+28)) = uint8(jp)
	*(*int32)(unsafe.Add(a, uint32(aF)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(aF)+20)) = cH
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(jp)
	goto ix
iy:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iv:
	u7 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	js = *(*int32)(unsafe.Add(a, uint32(z)+16))
	u8 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	jt = Fn3049(m, js, u8)
	a = m.M
	if jt == 0 {
		goto iy
	}
	if u7 < 1 {
		goto iz
	}
	Fn12725(m, js)
	a = m.M
iz:
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = jt
	ju = 0
	goto iw
bz:
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = 0
	gw = 1
	goto bA
hy:
	if 3 < uint32(aH) {
		goto iA
	}
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = 0
	vb = Fn12730(m, bY+12, 4, aH)
	a = m.M
	if vb != 0 {
		goto iB
	}
	vc = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	gv = vc
iC:
	if gv != 0 {
		goto iD
	}
iB:
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = 4
	gw = 1
	goto bA
iD:
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = gv
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = gu
	goto hz
iA:
	vd = Fn12722(m, aH)
	a = m.M
	gv = vd
	goto iC
bx:
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = 0
	gA = 1
	goto by
hv:
	if 3 < uint32(aI) {
		goto iE
	}
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = 0
	vg = Fn12730(m, bZ+12, 4, aI)
	a = m.M
	if vg != 0 {
		goto iF
	}
	vh = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	gz = vh
iG:
	if gz != 0 {
		goto iH
	}
iF:
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = 4
	gA = 1
	goto by
iH:
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = gz
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = gy
	goto hw
iE:
	vi = Fn12722(m, aI)
	a = m.M
	gz = vi
	goto iG
bw:
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = l2
	goto hq
hr:
	aK = *(*int32)(unsafe.Add(a, uint32(jE)))
	jH = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < jH {
		goto iI
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = jH + 1
iI:
	vl = m.G0
	A = vl - 80
	m.G0 = A
	jI = Fn571(m, aK)
	a = m.M
	if jI != 0 {
		goto iJ
	}
	cP = Fn4125(m)
	a = m.M
	if cP == 0 {
		goto iK
	}
	vm = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	vn = *(*int32)(unsafe.Add(a, _consts[5]))
	if vn == 2 {
		goto iL
	}
	Fn8564(m, A+79)
	a = m.M
iL:
	vo = *(*int32)(unsafe.Add(a, _consts[6]))
	if vm == vo {
		goto iM
	}
	Fn8565(m, A+40, cP)
	a = m.M
iN:
	cQ = A + 40
	Fr = *(*int64)(unsafe.Add(a, uint32(cQ)+24))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = Fr
	Fs = *(*int64)(unsafe.Add(a, uint32(cQ)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = Fs
	Ft = *(*int64)(unsafe.Add(a, uint32(cQ)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = Ft
	Fu = *(*int64)(unsafe.Add(a, uint32(cQ)))
	*(*int64)(unsafe.Add(a, uint32(A))) = Fu
	Fn8600(m, 19764688, 29, A, 19763416, 19764720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iO:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Fn
	Fo = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Fo
	Fp = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Fp
	Fq = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Fq
	goto a0
ht:
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = jE
	*(*int32)(unsafe.Add(a, uint32(cO))) = cN
	jG = 0
	*(*uint8)(unsafe.Add(a, uint32(aJ)+28)) = uint8(jG)
	*(*int32)(unsafe.Add(a, uint32(aJ)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(aJ)+20)) = cO
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(jG)
	goto iO
iP:
	Fn8742(m, b+472, jI, b+360)
	a = m.M
	vp = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if vp != 1 {
		goto iQ
	}
	Fv = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Fv
	Fw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Fw
	Fx = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Fx
	Fy = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Fy
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a0
iM:
	Fn8570(m, cP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iJ:
	jJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < jJ {
		goto bC
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = jK
	if jK != 0 {
		goto bC
	}
	Fn2144(m, aK)
	a = m.M
bC:
	m.G0 = A + 80
	goto iP
iK:
	Fn8566(m, A+40)
	a = m.M
	goto iN
iQ:
	Fn8743(m, b+360)
	a = m.M
	Fn8744(m, b+112, b+472|4, 19598832)
	a = m.M
	vq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if vq != 1 {
		goto c
	}
	Fz = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Fz
	FA = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = FA
	FB = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = FB
	FC = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = FC
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
bv:
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = l2
	goto hl
hm:
	aM = *(*int32)(unsafe.Add(a, uint32(jO)))
	vs = m.G0
	B = vs - 80
	m.G0 = B
	jR = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jR {
		goto iR
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = jR + 1
iR:
	jS = Fn571(m, aM)
	a = m.M
	if jS != 0 {
		goto iS
	}
	cU = Fn4125(m)
	a = m.M
	if cU == 0 {
		goto iT
	}
	vt = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	vu = *(*int32)(unsafe.Add(a, _consts[5]))
	if vu == 2 {
		goto iU
	}
	Fn8564(m, B+79)
	a = m.M
iU:
	vv = *(*int32)(unsafe.Add(a, _consts[6]))
	if vt == vv {
		goto iV
	}
	Fn8565(m, B+40, cU)
	a = m.M
iW:
	cV = B + 40
	FI = *(*int64)(unsafe.Add(a, uint32(cV)+24))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = FI
	FJ = *(*int64)(unsafe.Add(a, uint32(cV)+16))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = FJ
	FK = *(*int64)(unsafe.Add(a, uint32(cV)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = FK
	FL = *(*int64)(unsafe.Add(a, uint32(cV)))
	*(*int64)(unsafe.Add(a, uint32(B))) = FL
	Fn8600(m, 19764736, 35, B, 19763416, 19764772)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iX:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	FE = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = FE
	FF = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = FF
	FG = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = FG
	FH = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = FH
	goto a1
ho:
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = jO
	*(*int32)(unsafe.Add(a, uint32(cT))) = cS
	jQ = 0
	*(*uint8)(unsafe.Add(a, uint32(aL)+28)) = uint8(jQ)
	*(*int32)(unsafe.Add(a, uint32(aL)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(aL)+20)) = cT
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(jQ)
	goto iX
iY:
	Fn8747(m, b+512, jS, b+360)
	a = m.M
	vw = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if vw != 1 {
		goto iZ
	}
	FM = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = FM
	FN = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = FN
	FO = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = FO
	FP = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = FP
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a1
iV:
	Fn8570(m, cU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iS:
	jT = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jT {
		goto bD
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jU
	if jU != 0 {
		goto bD
	}
	Fn2144(m, aM)
	a = m.M
bD:
	m.G0 = B + 80
	goto iY
iT:
	Fn8566(m, B+40)
	a = m.M
	goto iW
iZ:
	Fn8743(m, b+360)
	a = m.M
	Fn8744(m, b+112, b+512|4, 19598848)
	a = m.M
	vx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if vx != 1 {
		goto c
	}
	FQ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = FQ
	FR = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = FR
	FS = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = FS
	FT = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = FT
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
hf:
	Fn8570(m, cW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hc:
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = jV
	jW = 0
	goto hh
hd:
	Fn8566(m, aO+8)
	a = m.M
	goto hg
bt:
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = 0
	gE = 1
	goto bu
hi:
	if 3 < uint32(aP) {
		goto i0
	}
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = 0
	vE = Fn12730(m, b0+12, 4, aP)
	a = m.M
	if vE != 0 {
		goto i1
	}
	vF = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	gD = vF
i2:
	if gD != 0 {
		goto i3
	}
i1:
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = 4
	gE = 1
	goto bu
i3:
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = gD
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = gC
	goto hj
i0:
	vG = Fn12722(m, aP)
	a = m.M
	gD = vG
	goto i2
ha:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	j5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j5 {
		goto i4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j5 + 1
i4:
	vJ = Fn1848(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = vJ
	j6 = 0
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = j6
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(C))) = j6
	goto hb
i5:
	F3 = *(*int64)(unsafe.Add(a, uint32(f)+80))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = F3
	F4 = *(*int64)(unsafe.Add(a, uint32(f)+72))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = F4
	F5 = *(*int64)(unsafe.Add(a, uint32(f)+64))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = F5
	F6 = *(*int64)(unsafe.Add(a, uint32(f)+56))
	*(*int64)(unsafe.Add(a, uint32(f))) = F6
	Fn8600(m, 20105300, 43, f, 19575860, 19608896)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g0:
	*(*int32)(unsafe.Add(a, uint32(c1))) = 0
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = l2
	goto g4
g1:
	Fn8825(m, f+48, 20539700, f)
	a = m.M
	vQ = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if vQ != 0 {
		goto i5
	}
	vR = *(*int32)(unsafe.Add(a, uint32(f)+52))
	j8 = vR
	goto g2
g5:
	W = b + 592
	vS = *(*int32)(unsafe.Add(a, uint32(ka)))
	vT = m.G0
	aR = vT - 48
	m.G0 = aR
	gH = Fn584(m, vS)
	a = m.M
	if gH != 0 {
		goto i6
	}
	c4 = Fn4125(m)
	a = m.M
	if c4 == 0 {
		goto i7
	}
	vU = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	vV = *(*int32)(unsafe.Add(a, _consts[5]))
	if vV == 2 {
		goto i8
	}
	Fn8564(m, aR+47)
	a = m.M
i8:
	vW = *(*int32)(unsafe.Add(a, _consts[6]))
	if vU == vW {
		goto i9
	}
	Fn8565(m, aR+8, c4)
	a = m.M
ja:
	c5 = aR + 8
	Gb = *(*int64)(unsafe.Add(a, uint32(c5)+24))
	*(*int64)(unsafe.Add(a, uint32(W)+32)) = Gb
	Gc = *(*int64)(unsafe.Add(a, uint32(c5)+16))
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = Gc
	Gd = *(*int64)(unsafe.Add(a, uint32(c5)+8))
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = Gd
	Ge = *(*int64)(unsafe.Add(a, uint32(c5)))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = Ge
	ke = 1
jb:
	*(*int32)(unsafe.Add(a, uint32(W))) = ke
	m.G0 = aR + 48
	vY = *(*int32)(unsafe.Add(a, uint32(b)+592))
	if vY != 1 {
		goto jc
	}
	Gf = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Gf
	Gg = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Gg
	Gh = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Gh
	Gi = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Gi
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
jd:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	F7 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = F7
	F8 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = F8
	F9 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = F9
	Ga = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Ga
	goto a
g7:
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = ka
	*(*int32)(unsafe.Add(a, uint32(c3))) = c2
	kc = 0
	*(*uint8)(unsafe.Add(a, uint32(aQ)+28)) = uint8(kc)
	*(*int32)(unsafe.Add(a, uint32(aQ)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(aQ)+20)) = c3
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(kc)
	goto jd
i9:
	Fn8570(m, c4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i6:
	kd = 0
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = kd
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = gH
	vX = *(*int32)(unsafe.Add(a, uint32(gH)+8))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = vX
	ke = kd
	goto jb
i7:
	Fn8566(m, aR+8)
	a = m.M
	goto ja
jc:
	vZ = *(*int32)(unsafe.Add(a, uint32(b)+604))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = vZ
	Gj = *(*int64)(unsafe.Add(a, uint32(b)+596))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Gj
	Fn8753(m, b+112, b+360, l3)
	a = m.M
	v0 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v0 != 1 {
		goto c
	}
	Gk = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Gk
	Gl = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Gl
	Gm = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Gm
	Gn = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Gn
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
gS:
	Gs = *(*int64)(unsafe.Add(a, uint32(s)+40))
	*(*int64)(unsafe.Add(a, uint32(s)+72)) = Gs
	Gt = *(*int64)(unsafe.Add(a, uint32(s)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+64)) = Gt
	Gu = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+56)) = Gu
	Gv = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+48)) = Gv
	Fn8600(m, 19765580, 33, s+48, 19763416, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gR:
	*(*int32)(unsafe.Add(a, uint32(c6))) = 0
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = l2
	goto gU
gV:
	Fn8756(m, b+112, v2, kj)
	a = m.M
	v7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v7 != 1 {
		goto c
	}
	GA = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = GA
	GB = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = GB
	GC = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = GC
	GD = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = GD
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
je:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Gw = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Gw
	Gx = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Gx
	Gy = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Gy
	Gz = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Gz
	goto a
gX:
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = kj
	*(*int32)(unsafe.Add(a, uint32(c8))) = c7
	kl = 0
	*(*uint8)(unsafe.Add(a, uint32(aS)+28)) = uint8(kl)
	*(*int32)(unsafe.Add(a, uint32(aS)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(aS)+20)) = c8
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(kl)
	goto je
gL:
	GE = *(*int64)(unsafe.Add(a, uint32(t)+40))
	*(*int64)(unsafe.Add(a, uint32(t)+72)) = GE
	GF = *(*int64)(unsafe.Add(a, uint32(t)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+64)) = GF
	GG = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+56)) = GG
	GH = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+48)) = GH
	Fn8600(m, 19765580, 33, t+48, 19763416, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gK:
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	*(*int32)(unsafe.Add(a, uint32(c9)+4)) = l2
	goto gN
gO:
	Fn8758(m, b+112, v8, ko)
	a = m.M
	wd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if wd != 1 {
		goto c
	}
	GM = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = GM
	GN = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = GN
	GO = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = GO
	GP = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = GP
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
jf:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	GI = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = GI
	GJ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = GJ
	GK = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = GK
	GL = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = GL
	goto a
gQ:
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = ko
	*(*int32)(unsafe.Add(a, uint32(db))) = da
	kq = 0
	*(*uint8)(unsafe.Add(a, uint32(aT)+28)) = uint8(kq)
	*(*int32)(unsafe.Add(a, uint32(aT)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(aT)+20)) = db
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(kq)
	goto jf
gE:
	GQ = *(*int64)(unsafe.Add(a, uint32(u)+40))
	*(*int64)(unsafe.Add(a, uint32(u)+72)) = GQ
	GR = *(*int64)(unsafe.Add(a, uint32(u)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+64)) = GR
	GS = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+56)) = GS
	GT = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = GT
	Fn8600(m, 19765580, 33, u+48, 19763416, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gD:
	*(*int32)(unsafe.Add(a, uint32(dc))) = 0
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = l2
	goto gG
gH:
	Fn8760(m, b+112, we, kt)
	a = m.M
	wj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if wj != 1 {
		goto c
	}
	GY = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = GY
	GZ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = GZ
	G1 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = G1
	G2 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
jg:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	GU = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = GU
	GV = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = GV
	GW = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = GW
	GX = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = GX
	goto a
gJ:
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = kt
	*(*int32)(unsafe.Add(a, uint32(de))) = dd
	kv = 0
	*(*uint8)(unsafe.Add(a, uint32(aU)+28)) = uint8(kv)
	*(*int32)(unsafe.Add(a, uint32(aU)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(aU)+20)) = de
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(kv)
	goto jg
gC:
	aV = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if aV == 0 {
		goto jh
	}
	wp = *(*int32)(unsafe.Add(a, uint32(l3)+204))
	wq = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	*(*int32)(unsafe.Add(a, uint32(l3)+204)) = wq
	wr = *(*int32)(unsafe.Add(a, uint32(aV)+64))
	Fn8828(m, ad, wr+8, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3)+204)) = wp
	kw = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < kw {
		goto m
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = kx
	if kx != 0 {
		goto m
	}
	Fn2144(m, aV)
	a = m.M
	goto m
jh:
	ws = *(*int32)(unsafe.Add(a, uint32(l2)))
	wt = *(*int32)(unsafe.Add(a, uint32(ws+4)))
	Fn8772(m, b+120, wt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad))) = 1
	goto m
gu:
	wz = Fn8648(m, 20507296, aX)
	a = m.M
	ky = wz
	goto gv
gw:
	df = Fn4125(m)
	a = m.M
	if df == 0 {
		goto ji
	}
	wC = *(*int32)(unsafe.Add(a, uint32(df)+4))
	wD = *(*int32)(unsafe.Add(a, _consts[5]))
	if wD == 2 {
		goto jj
	}
	Fn8564(m, aY+47)
	a = m.M
jj:
	wE = *(*int32)(unsafe.Add(a, _consts[6]))
	if wC == wE {
		goto jk
	}
	Fn8565(m, aY+8, df)
	a = m.M
jl:
	dg = aY + 8
	Hk = *(*int64)(unsafe.Add(a, uint32(dg)+24))
	*(*int64)(unsafe.Add(a, uint32(aW)+32)) = Hk
	Hl = *(*int64)(unsafe.Add(a, uint32(dg)+16))
	*(*int64)(unsafe.Add(a, uint32(aW)+24)) = Hl
	Hm = *(*int64)(unsafe.Add(a, uint32(dg)+8))
	*(*int64)(unsafe.Add(a, uint32(aW)+16)) = Hm
	Hn = *(*int64)(unsafe.Add(a, uint32(dg)))
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = Hn
	kA = 1
	goto gx
jk:
	Fn8570(m, df)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ji:
	Fn8566(m, aY+8)
	a = m.M
	goto jl
gy:
	Hs = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Hs
	Ht = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Ht
	Hu = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Hu
	Hv = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Hv
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
gB:
	gL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	kJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < kJ {
		d = gL
		goto b
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = kK
	if kK != 0 {
		d = gL
		goto b
	}
	Fn2144(m, ae)
	a = m.M
	d = gL
	goto b
jm:
	Hw = *(*int64)(unsafe.Add(a, uint32(g)+80))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = Hw
	Hx = *(*int64)(unsafe.Add(a, uint32(g)+72))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = Hx
	Hy = *(*int64)(unsafe.Add(a, uint32(g)+64))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Hy
	Hz = *(*int64)(unsafe.Add(a, uint32(g)+56))
	*(*int64)(unsafe.Add(a, uint32(g))) = Hz
	Fn8600(m, 20105300, 43, g, 19575860, 19582296)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gl:
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = l2
	goto gq
gm:
	Fn8825(m, g+48, 20539680, g)
	a = m.M
	wO = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if wO != 0 {
		goto jm
	}
	wP = *(*int32)(unsafe.Add(a, uint32(g)+52))
	kM = wP
	goto gn
gr:
	kR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = kR
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 17179869184
	dm = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	dn = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	if dn == kR {
		goto P
	}
	kS = *(*int32)(unsafe.Add(a, uint32(dn)))
	if kS < 1073741824 {
		goto dV
	}
	goto P
jn:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	HA = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = HA
	HB = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = HB
	HC = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = HC
	HD = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = HD
	goto a
gt:
	*(*int32)(unsafe.Add(a, uint32(dl)+4)) = kO
	*(*int32)(unsafe.Add(a, uint32(dl))) = dk
	kQ = 0
	*(*uint8)(unsafe.Add(a, uint32(a0)+28)) = uint8(kQ)
	*(*int32)(unsafe.Add(a, uint32(a0)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(a0)+20)) = dl
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(a0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(kQ)
	goto jn
gj:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(do))) = 0
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = l2
	goto gf
gg:
	k1 = b + 112
	k2 = *(*int32)(unsafe.Add(a, uint32(kY)))
	wV = m.G0
	e = wV - 80
	m.G0 = e
	ub = Fn973(m, k2)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = ub
	OM = Fn975(m, k2)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = OM
	t4 = base.I64_extend_i32_u(int32(4649)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = t4 | base.I64_extend_i32_u(e+16)
	Fn8591(m, e+24, 16897629, e+56)
	a = m.M
	if base.F64_eq(ub, float64(0)) != 0 {
		goto jo
	}
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = 1
	iu = *(*float64)(unsafe.Add(a, uint32(e)+16))
	if base.F64_ne(iu, iu) != 0 {
		goto jp
	}
	if base.I64_reinterpret_f64(iu) < 0 {
		goto jq
	}
jp:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 19630216
jq:
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = t4 | base.I64_extend_i32_u(e+8)
	t5 = 32
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = base.I64_extend_i32_u(int32(4631))<<(uint(t5)%64) | base.I64_extend_i32_u(e+24)
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = base.I64_extend_i32_u(int32(4606))<<(uint(t5)%64) | base.I64_extend_i32_u(e+36)
	Fn8591(m, e+44, 16777216, e+56)
	a = m.M
	wW = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if wW == 0 {
		goto jr
	}
	wX = *(*int32)(unsafe.Add(a, uint32(e)+28))
	Fn12725(m, wX)
	a = m.M
jr:
	wY = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = wY
	HM = *(*int64)(unsafe.Add(a, uint32(e)+44))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = HM
jo:
	wZ = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(k1)+8)) = wZ
	HN = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(k1))) = HN
	m.G0 = e + 80
	gO = b + 112
	k3 = *(*int32)(unsafe.Add(a, uint32(gO)+4))
	w0 = *(*int32)(unsafe.Add(a, uint32(gO)+8))
	k4 = Fn3049(m, k3, w0)
	a = m.M
	if k4 == 0 {
		goto js
	}
	w1 = *(*int32)(unsafe.Add(a, uint32(gO)))
	if w1 == 0 {
		goto jt
	}
	Fn12725(m, k3)
	a = m.M
jt:
	d = k4
	goto b
ju:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	HI = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = HI
	HJ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = HJ
	HK = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = HK
	HL = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = HL
	goto a
gi:
	*(*int32)(unsafe.Add(a, uint32(dq)+4)) = kY
	*(*int32)(unsafe.Add(a, uint32(dq))) = dp
	k0 = 0
	*(*uint8)(unsafe.Add(a, uint32(a1)+28)) = uint8(k0)
	*(*int32)(unsafe.Add(a, uint32(a1)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(a1)+20)) = dq
	*(*int32)(unsafe.Add(a, uint32(a1)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(k0)
	goto ju
js:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f9:
	xb = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+197)))
	if xb != 0 {
		goto jv
	}
	a5 = b + 112
	a6 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	xc = m.G0
	G = xc - 32
	m.G0 = G
	lg = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < lg {
		goto jw
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = lg + 1
jw:
	lh = G + 12
	Fn8725(m, lh, a6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = base.I64_extend_i32_u(int32(4641))<<32 | base.I64_extend_i32_u(lh)
	Fn8591(m, G, 16779855, G+24)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(G)+16))
	xd = *(*int32)(unsafe.Add(a, uint32(G)+12))
	switch xd + 1 {
	case 0:
		goto jx
	case 1:
		goto o
	default:
	}
	Fn12725(m, dw)
	a = m.M
o:
	lk = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < lk {
		goto bE
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ll
	if ll != 0 {
		goto bE
	}
	Fn2144(m, a6)
	a = m.M
bE:
	dx = Fn12722(m, 12)
	a = m.M
	if dx != 0 {
		goto jy
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jz:
	Fn8570(m, dr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ga:
	dr = Fn4125(m)
	a = m.M
	if dr == 0 {
		goto jA
	}
	w3 = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	w4 = *(*int32)(unsafe.Add(a, _consts[5]))
	if w4 == 2 {
		goto jB
	}
	Fn8564(m, a3+47)
	a = m.M
jB:
	w5 = *(*int32)(unsafe.Add(a, _consts[6]))
	if w3 == w5 {
		goto jz
	}
	Fn8565(m, a3+8, dr)
	a = m.M
jC:
	ds = a3 + 8
	HS = *(*int64)(unsafe.Add(a, uint32(ds)+24))
	*(*int64)(unsafe.Add(a, uint32(a2)+32)) = HS
	HT = *(*int64)(unsafe.Add(a, uint32(ds)+16))
	*(*int64)(unsafe.Add(a, uint32(a2)+24)) = HT
	HU = *(*int64)(unsafe.Add(a, uint32(ds)+8))
	*(*int64)(unsafe.Add(a, uint32(a2)+16)) = HU
	HV = *(*int64)(unsafe.Add(a, uint32(ds)))
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = HV
	k7 = 1
	goto gb
jA:
	Fn8566(m, a3+8)
	a = m.M
	goto jC
gc:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = dt
	du = b + 360
	w7 = m.G0
	dv = w7 - 16
	m.G0 = dv
	k8 = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	w8 = *(*int32)(unsafe.Add(a, uint32(du)))
	a4 = *(*int32)(unsafe.Add(a, uint32(w8)+4))
	k9 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < k9 {
		goto jD
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = k9 + 1
jD:
	*(*int32)(unsafe.Add(a, uint32(dv)+12)) = a4
	w9 = Fn8694(m, k8, du, dv+12)
	a = m.M
	la = w9 & 255
	if la != 39 {
		lb = la
		goto jE
	}
	xa = Fn8695(m, k8, du)
	a = m.M
	lb = xa & 255
jE:
	lc = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < lc {
		goto bF
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ld
	if ld != 0 {
		goto bF
	}
	Fn2144(m, a4)
	a = m.M
bF:
	Fn8696(m, l0, lb, du, l3)
	a = m.M
	m.G0 = dv + 16
	le = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < le {
		goto a
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = lf
	if lf != 0 {
		goto a
	}
	Fn2144(m, dt)
	a = m.M
	goto a
jv:
	dy = b + 360
	Fn8773(m, dy, c)
	a = m.M
	ln = b + 112
	lo = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	xf = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	lp = Fn3049(m, lo, xf)
	a = m.M
	if lp == 0 {
		goto jF
	}
	xg = *(*int32)(unsafe.Add(a, uint32(dy)))
	if xg < 1 {
		goto jG
	}
	Fn12725(m, lo)
	a = m.M
jG:
	*(*int32)(unsafe.Add(a, uint32(ln))) = 0
	*(*int32)(unsafe.Add(a, uint32(ln)+4)) = lp
	xh = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if xh != 1 {
		goto c
	}
	H5 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = H5
	H6 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = H6
	H7 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = H7
	H8 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H8
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
jH:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	H1 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = H1
	H2 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = H2
	H3 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = H3
	H4 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H4
	goto a
jx:
	li = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < li {
		goto o
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = lj
	if lj != 0 {
		goto o
	}
	Fn2144(m, dw)
	a = m.M
	goto o
jy:
	xe = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(dx)+8)) = xe
	H0 = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(dx))) = H0
	lm = 0
	*(*uint8)(unsafe.Add(a, uint32(a5)+28)) = uint8(lm)
	*(*int32)(unsafe.Add(a, uint32(a5)+24)) = 19577732
	*(*int32)(unsafe.Add(a, uint32(a5)+20)) = dx
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(a5)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(lm)
	m.G0 = G + 32
	goto jH
jF:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jI:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	H9 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = H9
	Ia = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Ia
	Ib = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Ib
	Ic = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Ic
	goto a
f8:
	*(*int32)(unsafe.Add(a, uint32(dz)+4)) = 20187664
	*(*int32)(unsafe.Add(a, uint32(dz))) = c
	ls = 0
	*(*uint8)(unsafe.Add(a, uint32(a7)+28)) = uint8(ls)
	*(*int32)(unsafe.Add(a, uint32(a7)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(a7)+20)) = dz
	*(*int32)(unsafe.Add(a, uint32(a7)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(a7)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(ls)
	goto jI
jJ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Id = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Id
	Ie = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Ie
	If = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = If
	Ig = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Ig
	goto a
f4:
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = 20216096
	*(*int32)(unsafe.Add(a, uint32(dA))) = c
	lv = 0
	*(*uint8)(unsafe.Add(a, uint32(a8)+28)) = uint8(lv)
	*(*int32)(unsafe.Add(a, uint32(a8)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(a8)+20)) = dA
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(lv)
	goto jJ
jK:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Ih = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Ih
	Ii = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Ii
	Ij = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Ij
	Ik = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Ik
	goto a
f0:
	*(*int32)(unsafe.Add(a, uint32(dB)+4)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(dB))) = c
	ly = 0
	*(*uint8)(unsafe.Add(a, uint32(a9)+28)) = uint8(ly)
	*(*int32)(unsafe.Add(a, uint32(a9)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(a9)+20)) = dB
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(a9)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(ly)
	goto jK
jL:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Il = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Il
	Im = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Im
	In = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = In
	Io = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Io
	goto a
fW:
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(dC))) = c
	lB = 0
	*(*uint8)(unsafe.Add(a, uint32(ba)+28)) = uint8(lB)
	*(*int32)(unsafe.Add(a, uint32(ba)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(ba)+20)) = dC
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(ba)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(lB)
	goto jL
jM:
	gP = b + 112
	lH = *(*int32)(unsafe.Add(a, uint32(gP)+4))
	xt = *(*int32)(unsafe.Add(a, uint32(gP)+8))
	lI = Fn3049(m, lH, xt)
	a = m.M
	if lI == 0 {
		goto jN
	}
	xu = *(*int32)(unsafe.Add(a, uint32(gP)))
	if xu == 0 {
		goto jO
	}
	Fn12725(m, lH)
	a = m.M
jO:
	d = lI
	goto b
fQ:
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = lF
	lG = lE
	goto fR
fS:
	xs = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(lD)+8)) = xs
	It = *(*int64)(unsafe.Add(a, uint32(k)+12))
	*(*int64)(unsafe.Add(a, uint32(lD))) = It
	m.G0 = k + 112
	goto jM
jN:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = 0
	gS = 1
	goto bp
fN:
	if 3 < uint32(bb) {
		goto jP
	}
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = 0
	xw = Fn12730(m, b1+12, 4, bb)
	a = m.M
	if xw != 0 {
		goto jQ
	}
	xx = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	gR = xx
jR:
	if gR != 0 {
		goto jS
	}
jQ:
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = 4
	gS = 1
	goto bp
jS:
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = gR
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = gQ
	goto fO
jP:
	xy = Fn12722(m, bb)
	a = m.M
	gR = xy
	goto jR
bm:
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = 0
	gW = 1
	goto bn
fK:
	if 3 < uint32(bc) {
		goto jT
	}
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = 0
	xB = Fn12730(m, b2+12, 4, bc)
	a = m.M
	if xB != 0 {
		goto jU
	}
	xC = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	gV = xC
jV:
	if gV != 0 {
		goto jW
	}
jU:
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = 4
	gW = 1
	goto bn
jW:
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = gV
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = gU
	goto fL
jT:
	xD = Fn12722(m, bc)
	a = m.M
	gV = xD
	goto jV
bl:
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = l2
	goto fF
fG:
	be = *(*int32)(unsafe.Add(a, uint32(lS)))
	lV = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < lV {
		goto jX
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = lV + 1
jX:
	xG = m.G0
	D = xG - 80
	m.G0 = D
	lW = Fn571(m, be)
	a = m.M
	if lW != 0 {
		goto jY
	}
	dK = Fn4125(m)
	a = m.M
	if dK == 0 {
		goto jZ
	}
	xH = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	xI = *(*int32)(unsafe.Add(a, _consts[5]))
	if xI == 2 {
		goto j0
	}
	Fn8564(m, D+79)
	a = m.M
j0:
	xJ = *(*int32)(unsafe.Add(a, _consts[6]))
	if xH == xJ {
		goto j1
	}
	Fn8565(m, D+40, dK)
	a = m.M
j2:
	dL = D + 40
	Iz = *(*int64)(unsafe.Add(a, uint32(dL)+24))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = Iz
	IA = *(*int64)(unsafe.Add(a, uint32(dL)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = IA
	IB = *(*int64)(unsafe.Add(a, uint32(dL)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = IB
	IC = *(*int64)(unsafe.Add(a, uint32(dL)))
	*(*int64)(unsafe.Add(a, uint32(D))) = IC
	Fn8600(m, 19764688, 29, D, 19763416, 19764720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j3:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Iv = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Iv
	Iw = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Iw
	Ix = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Ix
	Iy = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Iy
	goto bc
fI:
	*(*int32)(unsafe.Add(a, uint32(dJ)+4)) = lS
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dI
	lU = 0
	*(*uint8)(unsafe.Add(a, uint32(bd)+28)) = uint8(lU)
	*(*int32)(unsafe.Add(a, uint32(bd)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(bd)+20)) = dJ
	*(*int32)(unsafe.Add(a, uint32(bd)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(bd)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(lU)
	goto j3
j4:
	Fn8742(m, b+712, lW, b+360)
	a = m.M
	xK = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if xK != 1 {
		goto j5
	}
	ID = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ID
	IE = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = IE
	IF = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = IF
	IG = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = IG
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto bc
j1:
	Fn8570(m, dK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jY:
	lX = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < lX {
		goto bG
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = lY
	if lY != 0 {
		goto bG
	}
	Fn2144(m, be)
	a = m.M
bG:
	m.G0 = D + 80
	goto j4
jZ:
	Fn8566(m, D+40)
	a = m.M
	goto j2
j5:
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+724))
	xL = *(*int32)(unsafe.Add(a, uint32(b)+720))
	Fn8743(m, b+360)
	a = m.M
	x = b + 112
	xM = m.G0
	H = xM - 96
	m.G0 = H
	bf = Fn2460(m, 0)
	a = m.M
	if bf != 0 {
		goto j6
	}
	dM = Fn4125(m)
	a = m.M
	if dM == 0 {
		goto j7
	}
	xN = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	xO = *(*int32)(unsafe.Add(a, _consts[5]))
	if xO == 2 {
		goto j8
	}
	Fn8564(m, H+95)
	a = m.M
j8:
	xP = *(*int32)(unsafe.Add(a, _consts[6]))
	if xN == xP {
		goto j9
	}
	Fn8565(m, H+56, dM)
	a = m.M
ka:
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	dN = H + 56
	IH = *(*int64)(unsafe.Add(a, uint32(dN)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = IH
	II = *(*int64)(unsafe.Add(a, uint32(dN)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = II
	IJ = *(*int64)(unsafe.Add(a, uint32(dN)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = IJ
	IK = *(*int64)(unsafe.Add(a, uint32(dN)))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = IK
p:
	m.G0 = H + 96
	bg = b + 712 | 4
	xV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if xV != 1 {
		goto kb
	}
	IP = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = IP
	IQ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = IQ
	IR = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = IR
	IS = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = IS
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	l8 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	l9 = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if l9 == 0 {
		goto kc
	}
	ma = l9
	gZ = l8
kd:
	dQ = *(*int32)(unsafe.Add(a, uint32(gZ)))
	xW = 0
	xX = *(*int32)(unsafe.Add(a, _consts[0]))
	if xW < xX {
		goto ke
	}
	Fn8601(m, dQ)
	a = m.M
am:
	md = ma + -1
	if md != 0 {
		ma = md
		gZ = gZ + 4
		goto kd
	}
kc:
	xY = *(*int32)(unsafe.Add(a, uint32(bg)))
	if xY == 0 {
		goto kf
	}
	Fn12725(m, l8)
	a = m.M
kf:
	goto a
kg:
	Fn8570(m, dP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j9:
	Fn8570(m, dM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j6:
	if lZ == 0 {
		goto bH
	}
	dO = H + 16
	gY = xL
	l4 = lZ << 2
kh:
	xQ = *(*int32)(unsafe.Add(a, uint32(gY)))
	xR = Fn2469(m, bf, xQ)
	a = m.M
	if -1 < xR {
		goto ki
	}
	dP = Fn4125(m)
	a = m.M
	if dP == 0 {
		goto kj
	}
	xS = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	xT = *(*int32)(unsafe.Add(a, _consts[5]))
	if xT == 2 {
		goto kk
	}
	Fn8564(m, H+95)
	a = m.M
kk:
	xU = *(*int32)(unsafe.Add(a, _consts[6]))
	if xS == xU {
		goto kg
	}
	Fn8565(m, H+16, dP)
	a = m.M
kl:
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	IL = *(*int64)(unsafe.Add(a, uint32(dO)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = IL
	IM = *(*int64)(unsafe.Add(a, uint32(dO)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = IM
	IN = *(*int64)(unsafe.Add(a, uint32(dO)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = IN
	IO = *(*int64)(unsafe.Add(a, uint32(dO)))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = IO
	l6 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < l6 {
		goto p
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = l7
	if l7 != 0 {
		goto p
	}
	Fn2144(m, bf)
	a = m.M
	goto p
j7:
	Fn8566(m, H+56)
	a = m.M
	goto ka
kj:
	Fn8566(m, H+16)
	a = m.M
	goto kl
bH:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = bf
	goto p
ki:
	l5 = l4 + -4
	if l5 != 0 {
		gY = gY + 4
		l4 = l5
		goto kh
	}
	goto bH
kb:
	xZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	me = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	mf = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if mf == 0 {
		goto km
	}
	mg = mf
	g0 = me
kn:
	dR = *(*int32)(unsafe.Add(a, uint32(g0)))
	x0 = 0
	x1 = *(*int32)(unsafe.Add(a, _consts[0]))
	if x0 < x1 {
		goto ko
	}
	Fn8601(m, dR)
	a = m.M
an:
	mj = mg + -1
	if mj != 0 {
		mg = mj
		g0 = g0 + 4
		goto kn
	}
km:
	x2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if x2 == 0 {
		goto kp
	}
	Fn12725(m, me)
	a = m.M
kp:
	d = xZ
	goto b
ke:
	mb = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < mb {
		goto am
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = mc
	if mc != 0 {
		goto am
	}
	Fn2144(m, dQ)
	a = m.M
	goto am
ko:
	mh = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < mh {
		goto an
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = mi
	if mi != 0 {
		goto an
	}
	Fn2144(m, dR)
	a = m.M
	goto an
bk:
	*(*int32)(unsafe.Add(a, uint32(dS))) = 0
	*(*int32)(unsafe.Add(a, uint32(dS)+4)) = l2
	goto fz
fA:
	bi = *(*int32)(unsafe.Add(a, uint32(mn)))
	x4 = m.G0
	E = x4 - 80
	m.G0 = E
	mq = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < mq {
		goto kq
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = mq + 1
kq:
	mr = Fn571(m, bi)
	a = m.M
	if mr != 0 {
		goto kr
	}
	dV = Fn4125(m)
	a = m.M
	if dV == 0 {
		goto ks
	}
	x5 = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	x6 = *(*int32)(unsafe.Add(a, _consts[5]))
	if x6 == 2 {
		goto kt
	}
	Fn8564(m, E+79)
	a = m.M
kt:
	x7 = *(*int32)(unsafe.Add(a, _consts[6]))
	if x5 == x7 {
		goto ku
	}
	Fn8565(m, E+40, dV)
	a = m.M
kv:
	dW = E + 40
	IY = *(*int64)(unsafe.Add(a, uint32(dW)+24))
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = IY
	IZ = *(*int64)(unsafe.Add(a, uint32(dW)+16))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = IZ
	I0 = *(*int64)(unsafe.Add(a, uint32(dW)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = I0
	I1 = *(*int64)(unsafe.Add(a, uint32(dW)))
	*(*int64)(unsafe.Add(a, uint32(E))) = I1
	Fn8600(m, 19764736, 35, E, 19763416, 19764772)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kw:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	IU = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = IU
	IV = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = IV
	IW = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = IW
	IX = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = IX
	goto bd
fC:
	*(*int32)(unsafe.Add(a, uint32(dU)+4)) = mn
	*(*int32)(unsafe.Add(a, uint32(dU))) = dT
	mp = 0
	*(*uint8)(unsafe.Add(a, uint32(bh)+28)) = uint8(mp)
	*(*int32)(unsafe.Add(a, uint32(bh)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(bh)+20)) = dU
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(bh)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(mp)
	goto kw
kx:
	Fn8747(m, b+752, mr, b+360)
	a = m.M
	x8 = *(*int32)(unsafe.Add(a, uint32(b)+752))
	if x8 != 1 {
		goto ky
	}
	I2 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = I2
	I3 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = I3
	I4 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = I4
	I5 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I5
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto bd
ku:
	Fn8570(m, dV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kr:
	ms = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ms {
		goto bI
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = mt
	if mt != 0 {
		goto bI
	}
	Fn2144(m, bi)
	a = m.M
bI:
	m.G0 = E + 80
	goto kx
ks:
	Fn8566(m, E+40)
	a = m.M
	goto kv
ky:
	mu = *(*int32)(unsafe.Add(a, uint32(b)+764))
	x9 = *(*int32)(unsafe.Add(a, uint32(b)+760))
	Fn8743(m, b+360)
	a = m.M
	y = b + 112
	ya = m.G0
	I = ya - 96
	m.G0 = I
	bj = Fn2461(m, 0)
	a = m.M
	if bj != 0 {
		goto kz
	}
	dX = Fn4125(m)
	a = m.M
	if dX == 0 {
		goto kA
	}
	yb = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	yc = *(*int32)(unsafe.Add(a, _consts[5]))
	if yc == 2 {
		goto kB
	}
	Fn8564(m, I+95)
	a = m.M
kB:
	yd = *(*int32)(unsafe.Add(a, _consts[6]))
	if yb == yd {
		goto kC
	}
	Fn8565(m, I+56, dX)
	a = m.M
kD:
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	dY = I + 56
	I6 = *(*int64)(unsafe.Add(a, uint32(dY)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = I6
	I7 = *(*int64)(unsafe.Add(a, uint32(dY)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = I7
	I8 = *(*int64)(unsafe.Add(a, uint32(dY)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = I8
	I9 = *(*int64)(unsafe.Add(a, uint32(dY)))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = I9
q:
	m.G0 = I + 96
	bk = b + 752 | 4
	yj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if yj != 1 {
		goto kE
	}
	Je = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Je
	Jf = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Jf
	Jg = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Jg
	Jh = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Jh
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	mz = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	mA = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if mA == 0 {
		goto kF
	}
	mB = mA
	g2 = mz
kG:
	d1 = *(*int32)(unsafe.Add(a, uint32(g2)))
	yk = 0
	yl = *(*int32)(unsafe.Add(a, _consts[0]))
	if yk < yl {
		goto kH
	}
	Fn8601(m, d1)
	a = m.M
ao:
	mE = mB + -1
	if mE != 0 {
		mB = mE
		g2 = g2 + 4
		goto kG
	}
kF:
	ym = *(*int32)(unsafe.Add(a, uint32(bk)))
	if ym == 0 {
		goto kI
	}
	Fn12725(m, mz)
	a = m.M
kI:
	goto a
kJ:
	Fn8570(m, d0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kC:
	Fn8570(m, dX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kz:
	if mu == 0 {
		goto bJ
	}
	dZ = I + 16
	g1 = x9
	mv = mu << 2
kK:
	ye = *(*int32)(unsafe.Add(a, uint32(g1)))
	yf = Fn2469(m, bj, ye)
	a = m.M
	if -1 < yf {
		goto kL
	}
	d0 = Fn4125(m)
	a = m.M
	if d0 == 0 {
		goto kM
	}
	yg = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	yh = *(*int32)(unsafe.Add(a, _consts[5]))
	if yh == 2 {
		goto kN
	}
	Fn8564(m, I+95)
	a = m.M
kN:
	yi = *(*int32)(unsafe.Add(a, _consts[6]))
	if yg == yi {
		goto kJ
	}
	Fn8565(m, I+16, d0)
	a = m.M
kO:
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	Ja = *(*int64)(unsafe.Add(a, uint32(dZ)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = Ja
	Jb = *(*int64)(unsafe.Add(a, uint32(dZ)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = Jb
	Jc = *(*int64)(unsafe.Add(a, uint32(dZ)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = Jc
	Jd = *(*int64)(unsafe.Add(a, uint32(dZ)))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = Jd
	mx = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < mx {
		goto q
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = my
	if my != 0 {
		goto q
	}
	Fn2144(m, bj)
	a = m.M
	goto q
kA:
	Fn8566(m, I+56)
	a = m.M
	goto kD
kM:
	Fn8566(m, I+16)
	a = m.M
	goto kO
bJ:
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bj
	goto q
kL:
	mw = mv + -4
	if mw != 0 {
		g1 = g1 + 4
		mv = mw
		goto kK
	}
	goto bJ
kE:
	yn = *(*int32)(unsafe.Add(a, uint32(b)+116))
	mF = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	mG = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if mG == 0 {
		goto kP
	}
	mH = mG
	g3 = mF
kQ:
	d2 = *(*int32)(unsafe.Add(a, uint32(g3)))
	yo = 0
	yp = *(*int32)(unsafe.Add(a, _consts[0]))
	if yo < yp {
		goto kR
	}
	Fn8601(m, d2)
	a = m.M
ap:
	mK = mH + -1
	if mK != 0 {
		mH = mK
		g3 = g3 + 4
		goto kQ
	}
kP:
	yq = *(*int32)(unsafe.Add(a, uint32(bk)))
	if yq == 0 {
		goto kS
	}
	Fn12725(m, mF)
	a = m.M
kS:
	d = yn
	goto b
kH:
	mC = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < mC {
		goto ao
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = mD
	if mD != 0 {
		goto ao
	}
	Fn2144(m, d1)
	a = m.M
	goto ao
kR:
	mI = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < mI {
		goto ap
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = mJ
	if mJ != 0 {
		goto ap
	}
	Fn2144(m, d2)
	a = m.M
	goto ap
fs:
	Fn8570(m, d3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fp:
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = mL
	mM = 0
	goto fu
fq:
	Fn8566(m, bm+8)
	a = m.M
	goto ft
bi:
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = 0
	g6 = 1
	goto bj
fv:
	if 3 < uint32(bn) {
		goto kT
	}
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = 0
	yx = Fn12730(m, b3+12, 4, bn)
	a = m.M
	if yx != 0 {
		goto kU
	}
	yy = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	g5 = yy
kV:
	if g5 != 0 {
		goto kW
	}
kU:
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = 4
	g6 = 1
	goto bj
kW:
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = g5
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = g4
	goto fw
kT:
	yz = Fn12722(m, bn)
	a = m.M
	g5 = yz
	goto kV
fj:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	mX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mX {
		goto kX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = mX + 1
kX:
	yD = Fn1848(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = yD
	mY = 0
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = mY
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(F))) = mY
	goto fk
fl:
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = mZ
	bo = b + 112
	yH = m.G0
	bp = yH - 48
	m.G0 = bp
	m0 = Fn1913(m, mZ)
	a = m.M
	if m0 == 0 {
		goto kY
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = m0
	m1 = 0
kZ:
	*(*int32)(unsafe.Add(a, uint32(bo))) = m1
	m.G0 = bp + 48
	yL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if yL != 1 {
		goto k0
	}
	Jz = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Jz
	JA = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = JA
	JB = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = JB
	JC = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = JC
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	yM = 0
	ea = *(*int32)(unsafe.Add(a, uint32(b+400)))
	yN = *(*int32)(unsafe.Add(a, _consts[0]))
	if yM < yN {
		goto k1
	}
	Fn8601(m, ea)
	a = m.M
k2:
	goto a
kY:
	d8 = Fn4125(m)
	a = m.M
	if d8 == 0 {
		goto k3
	}
	yI = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	yJ = *(*int32)(unsafe.Add(a, _consts[5]))
	if yJ == 2 {
		goto k4
	}
	Fn8564(m, bp+47)
	a = m.M
k4:
	yK = *(*int32)(unsafe.Add(a, _consts[6]))
	if yI == yK {
		goto k5
	}
	Fn8565(m, bp+8, d8)
	a = m.M
k6:
	d9 = bp + 8
	Jv = *(*int64)(unsafe.Add(a, uint32(d9)+24))
	*(*int64)(unsafe.Add(a, uint32(bo)+32)) = Jv
	Jw = *(*int64)(unsafe.Add(a, uint32(d9)+16))
	*(*int64)(unsafe.Add(a, uint32(bo)+24)) = Jw
	Jx = *(*int64)(unsafe.Add(a, uint32(d9)+8))
	*(*int64)(unsafe.Add(a, uint32(bo)+16)) = Jx
	Jy = *(*int64)(unsafe.Add(a, uint32(d9)))
	*(*int64)(unsafe.Add(a, uint32(bo)+8)) = Jy
	m1 = 1
	goto kZ
k5:
	Fn8570(m, d8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k3:
	Fn8566(m, bp+8)
	a = m.M
	goto k6
k0:
	yO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	yP = 0
	eb = *(*int32)(unsafe.Add(a, uint32(b+400)))
	yQ = *(*int32)(unsafe.Add(a, _consts[0]))
	if yP < yQ {
		goto k7
	}
	Fn8601(m, eb)
	a = m.M
k8:
	d = yO
	goto b
k1:
	m2 = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < m2 {
		goto bK
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = m3
	if m3 != 0 {
		goto bK
	}
	Fn2144(m, ea)
	a = m.M
bK:
	goto k2
k7:
	m4 = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < m4 {
		goto bL
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = m5
	if m5 != 0 {
		goto bL
	}
	Fn2144(m, eb)
	a = m.M
bL:
	goto k8
k9:
	JD = *(*int64)(unsafe.Add(a, uint32(h)+80))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = JD
	JE = *(*int64)(unsafe.Add(a, uint32(h)+72))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = JE
	JF = *(*int64)(unsafe.Add(a, uint32(h)+64))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = JF
	JG = *(*int64)(unsafe.Add(a, uint32(h)+56))
	*(*int64)(unsafe.Add(a, uint32(h))) = JG
	Fn8600(m, 20105300, 43, h, 19575860, 19608896)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e8:
	*(*int32)(unsafe.Add(a, uint32(ec))) = 0
	*(*int32)(unsafe.Add(a, uint32(ec)+4)) = l2
	goto fc
e9:
	Fn8825(m, h+48, 20539700, h)
	a = m.M
	yU = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if yU != 0 {
		goto k9
	}
	yV = *(*int32)(unsafe.Add(a, uint32(h)+52))
	m7 = yV
	goto fa
fd:
	X = b + 832
	yW = *(*int32)(unsafe.Add(a, uint32(m9)))
	yX = m.G0
	br = yX - 48
	m.G0 = br
	g9 = Fn584(m, yW)
	a = m.M
	if g9 != 0 {
		goto la
	}
	ef = Fn4125(m)
	a = m.M
	if ef == 0 {
		goto lb
	}
	yY = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	yZ = *(*int32)(unsafe.Add(a, _consts[5]))
	if yZ == 2 {
		goto lc
	}
	Fn8564(m, br+47)
	a = m.M
lc:
	y0 = *(*int32)(unsafe.Add(a, _consts[6]))
	if yY == y0 {
		goto ld
	}
	Fn8565(m, br+8, ef)
	a = m.M
le:
	eg = br + 8
	JL = *(*int64)(unsafe.Add(a, uint32(eg)+24))
	*(*int64)(unsafe.Add(a, uint32(X)+32)) = JL
	JM = *(*int64)(unsafe.Add(a, uint32(eg)+16))
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = JM
	JN = *(*int64)(unsafe.Add(a, uint32(eg)+8))
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = JN
	JO = *(*int64)(unsafe.Add(a, uint32(eg)))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = JO
	nd = 1
lf:
	*(*int32)(unsafe.Add(a, uint32(X))) = nd
	m.G0 = br + 48
	y2 = *(*int32)(unsafe.Add(a, uint32(b)+832))
	if y2 != 1 {
		goto lg
	}
	JP = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = JP
	JQ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = JQ
	JR = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = JR
	JS = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = JS
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
lh:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	JH = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = JH
	JI = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = JI
	JJ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = JJ
	JK = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = JK
	goto a
ff:
	*(*int32)(unsafe.Add(a, uint32(ee)+4)) = m9
	*(*int32)(unsafe.Add(a, uint32(ee))) = ed
	nb = 0
	*(*uint8)(unsafe.Add(a, uint32(bq)+28)) = uint8(nb)
	*(*int32)(unsafe.Add(a, uint32(bq)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(bq)+20)) = ee
	*(*int32)(unsafe.Add(a, uint32(bq)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(bq)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(nb)
	goto lh
ld:
	Fn8570(m, ef)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
la:
	nc = 0
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = nc
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = g9
	y1 = *(*int32)(unsafe.Add(a, uint32(g9)+8))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = y1
	nd = nc
	goto lf
lb:
	Fn8566(m, br+8)
	a = m.M
	goto le
lg:
	y3 = *(*int32)(unsafe.Add(a, uint32(b)+844))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = y3
	JT = *(*int64)(unsafe.Add(a, uint32(b)+836))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = JT
	Fn8753(m, b+112, b+360, l3)
	a = m.M
	y4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if y4 == 1 {
		JU = *(*int64)(unsafe.Add(a, uint32(b)+144))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = JU
		JV = *(*int64)(unsafe.Add(a, uint32(b)+136))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = JV
		JW = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = JW
		JX = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = JX
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = b4
	bs = b + 112
	y5 = m.G0
	l = y5 - 80
	m.G0 = l
	ne = 11
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ne
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 19580347
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ne
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 19582823
	y6 = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(l)+72)) = l + 16
	*(*int32)(unsafe.Add(a, uint32(l)+68)) = l + 8
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = l + 79
	if y6 != 2 {
		goto li
	}
	nf = 20539392
lj:
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = nf
	ng = 0
lk:
	*(*int32)(unsafe.Add(a, uint32(bs))) = ng
	m.G0 = l + 80
	y9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if y9 != 1 {
		goto ll
	}
	J2 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = J2
	J3 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = J3
	J4 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = J4
	J5 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J5
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	za = 0
	eh = *(*int32)(unsafe.Add(a, uint32(b+400)))
	zb = *(*int32)(unsafe.Add(a, _consts[0]))
	if za < zb {
		goto lm
	}
	Fn8601(m, eh)
	a = m.M
ln:
	goto a
lo:
	JY = *(*int64)(unsafe.Add(a, uint32(l)+56))
	*(*int64)(unsafe.Add(a, uint32(bs)+32)) = JY
	JZ = *(*int64)(unsafe.Add(a, uint32(l)+48))
	*(*int64)(unsafe.Add(a, uint32(bs)+24)) = JZ
	J0 = *(*int64)(unsafe.Add(a, uint32(l)+40))
	*(*int64)(unsafe.Add(a, uint32(bs)+16)) = J0
	J1 = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(bs)+8)) = J1
	ng = 1
	goto lk
li:
	Fn8825(m, l+24, 20539388, l+64)
	a = m.M
	y7 = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if y7 != 0 {
		goto lo
	}
	y8 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	nf = y8
	goto lj
ll:
	bt = b + 360
	zc = *(*int32)(unsafe.Add(a, uint32(b)+116))
	zd = *(*int32)(unsafe.Add(a, uint32(zc)))
	ze = m.G0
	bu = ze - 48
	m.G0 = bu
	nj = Fn862(m, zd, b4)
	a = m.M
	if nj == 0 {
		goto lp
	}
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = nj
	nk = 0
lq:
	*(*int32)(unsafe.Add(a, uint32(bt))) = nk
	nl = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < nl {
		goto bM
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = nm
	if nm != 0 {
		goto bM
	}
	Fn2144(m, b4)
	a = m.M
bM:
	m.G0 = bu + 48
	zi = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if zi != 1 {
		goto lr
	}
	Ka = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Ka
	Kb = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Kb
	Kc = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Kc
	Kd = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Kd
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
lm:
	nh = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < nh {
		goto bN
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = ni
	if ni != 0 {
		goto bN
	}
	Fn2144(m, eh)
	a = m.M
bN:
	goto ln
lp:
	ei = Fn4125(m)
	a = m.M
	if ei == 0 {
		goto ls
	}
	zf = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	zg = *(*int32)(unsafe.Add(a, _consts[5]))
	if zg == 2 {
		goto lt
	}
	Fn8564(m, bu+47)
	a = m.M
lt:
	zh = *(*int32)(unsafe.Add(a, _consts[6]))
	if zf == zh {
		goto lu
	}
	Fn8565(m, bu+8, ei)
	a = m.M
lv:
	ej = bu + 8
	J6 = *(*int64)(unsafe.Add(a, uint32(ej)+24))
	*(*int64)(unsafe.Add(a, uint32(bt)+32)) = J6
	J7 = *(*int64)(unsafe.Add(a, uint32(ej)+16))
	*(*int64)(unsafe.Add(a, uint32(bt)+24)) = J7
	J8 = *(*int64)(unsafe.Add(a, uint32(ej)+8))
	*(*int64)(unsafe.Add(a, uint32(bt)+16)) = J8
	J9 = *(*int64)(unsafe.Add(a, uint32(ej)))
	*(*int64)(unsafe.Add(a, uint32(bt)+8)) = J9
	nk = 1
	goto lq
lu:
	Fn8570(m, ei)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ls:
	Fn8566(m, bu+8)
	a = m.M
	goto lv
lr:
	zj = *(*int32)(unsafe.Add(a, uint32(b)+364))
	d = zj
	goto b
e6:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = b5
	bv = b + 112
	zl = m.G0
	n = zl - 80
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = 7
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 19580388
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 11
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 19582823
	zm = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(n)+72)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = n + 8
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = n + 79
	if zm != 2 {
		goto lw
	}
	np = 20539416
lx:
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = np
	nq = 0
ly:
	*(*int32)(unsafe.Add(a, uint32(bv))) = nq
	m.G0 = n + 80
	zp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if zp != 1 {
		goto lz
	}
	Km = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Km
	Kn = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Kn
	Ko = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Ko
	Kp = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Kp
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	zq = 0
	ek = *(*int32)(unsafe.Add(a, uint32(b+400)))
	zr = *(*int32)(unsafe.Add(a, _consts[0]))
	if zq < zr {
		goto lA
	}
	Fn8601(m, ek)
	a = m.M
lB:
	goto a
lC:
	Ki = *(*int64)(unsafe.Add(a, uint32(n)+56))
	*(*int64)(unsafe.Add(a, uint32(bv)+32)) = Ki
	Kj = *(*int64)(unsafe.Add(a, uint32(n)+48))
	*(*int64)(unsafe.Add(a, uint32(bv)+24)) = Kj
	Kk = *(*int64)(unsafe.Add(a, uint32(n)+40))
	*(*int64)(unsafe.Add(a, uint32(bv)+16)) = Kk
	Kl = *(*int64)(unsafe.Add(a, uint32(n)+32))
	*(*int64)(unsafe.Add(a, uint32(bv)+8)) = Kl
	nq = 1
	goto ly
lw:
	Fn8825(m, n+24, 20539412, n+64)
	a = m.M
	zn = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if zn != 0 {
		goto lC
	}
	zo = *(*int32)(unsafe.Add(a, uint32(n)+28))
	np = zo
	goto lx
lz:
	bw = b + 360
	zs = *(*int32)(unsafe.Add(a, uint32(b)+116))
	zt = *(*int32)(unsafe.Add(a, uint32(zs)))
	zu = m.G0
	bx = zu - 48
	m.G0 = bx
	nt = Fn862(m, zt, b5)
	a = m.M
	if nt == 0 {
		goto lD
	}
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = nt
	nu = 0
lE:
	*(*int32)(unsafe.Add(a, uint32(bw))) = nu
	nv = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < nv {
		goto bO
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = nw
	if nw != 0 {
		goto bO
	}
	Fn2144(m, b5)
	a = m.M
bO:
	m.G0 = bx + 48
	zy = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if zy != 1 {
		goto lF
	}
	Ku = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Ku
	Kv = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Kv
	Kw = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Kw
	Kx = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Kx
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
lA:
	nr = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < nr {
		goto bP
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = ns
	if ns != 0 {
		goto bP
	}
	Fn2144(m, ek)
	a = m.M
bP:
	goto lB
lD:
	el = Fn4125(m)
	a = m.M
	if el == 0 {
		goto lG
	}
	zv = *(*int32)(unsafe.Add(a, uint32(el)+4))
	zw = *(*int32)(unsafe.Add(a, _consts[5]))
	if zw == 2 {
		goto lH
	}
	Fn8564(m, bx+47)
	a = m.M
lH:
	zx = *(*int32)(unsafe.Add(a, _consts[6]))
	if zv == zx {
		goto lI
	}
	Fn8565(m, bx+8, el)
	a = m.M
lJ:
	em = bx + 8
	Kq = *(*int64)(unsafe.Add(a, uint32(em)+24))
	*(*int64)(unsafe.Add(a, uint32(bw)+32)) = Kq
	Kr = *(*int64)(unsafe.Add(a, uint32(em)+16))
	*(*int64)(unsafe.Add(a, uint32(bw)+24)) = Kr
	Ks = *(*int64)(unsafe.Add(a, uint32(em)+8))
	*(*int64)(unsafe.Add(a, uint32(bw)+16)) = Ks
	Kt = *(*int64)(unsafe.Add(a, uint32(em)))
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = Kt
	nu = 1
	goto lE
lI:
	Fn8570(m, el)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lG:
	Fn8566(m, bx+8)
	a = m.M
	goto lJ
lF:
	zz = *(*int32)(unsafe.Add(a, uint32(b)+364))
	d = zz
	goto b
e3:
	by = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if by == 0 {
		goto lK
	}
	zC = *(*int32)(unsafe.Add(a, uint32(l3)+204))
	zD = *(*int32)(unsafe.Add(a, uint32(by)+72))
	*(*int32)(unsafe.Add(a, uint32(l3)+204)) = zD
	zE = *(*int32)(unsafe.Add(a, uint32(by)+64))
	Fn8828(m, ai, zE+8, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3)+204)) = zC
	nx = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < nx {
		goto l
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = ny
	if ny != 0 {
		goto l
	}
	Fn2144(m, by)
	a = m.M
	goto l
lK:
	zF = *(*int32)(unsafe.Add(a, uint32(l2)))
	zG = *(*int32)(unsafe.Add(a, uint32(zF+4)))
	Fn8772(m, b+120, zG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai))) = 1
	goto l
lL:
	KK = *(*int64)(unsafe.Add(a, uint32(i)+80))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = KK
	KL = *(*int64)(unsafe.Add(a, uint32(i)+72))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = KL
	KM = *(*int64)(unsafe.Add(a, uint32(i)+64))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = KM
	KN = *(*int64)(unsafe.Add(a, uint32(i)+56))
	*(*int64)(unsafe.Add(a, uint32(i))) = KN
	Fn8600(m, 20105300, 43, i, 19575860, 19582296)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eT:
	*(*int32)(unsafe.Add(a, uint32(en))) = 0
	*(*int32)(unsafe.Add(a, uint32(en)+4)) = l2
	goto eX
eU:
	Fn8825(m, i+48, 20539680, i)
	a = m.M
	zM = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if zM != 0 {
		goto lL
	}
	zN = *(*int32)(unsafe.Add(a, uint32(i)+52))
	nA = zN
	goto eV
eY:
	zO = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if zO == 3 {
		goto bQ
	}
	zP = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	switch zP {
	default:
	case 2:
		goto lM
	case 3:
		goto bQ
	}
	zQ = 0
	zR = 2
	*(*uint8)(unsafe.Add(a, _consts[21])) = uint8(zR)
	eq = Fn12722(m, 112)
	a = m.M
	if eq == zQ {
		goto lN
	}
	zS = 32
	*(*uint8)(unsafe.Add(a, uint32(eq)+8)) = uint8(zS)
	*(*int64)(unsafe.Add(a, uint32(eq))) = 4294967297
	zT = 0
	zU = 3
	*(*uint8)(unsafe.Add(a, _consts[21])) = uint8(zU)
	*(*int32)(unsafe.Add(a, _consts[22])) = eq
bQ:
	aj = b + 112
	hb = *(*int32)(unsafe.Add(a, uint32(nC)))
	hc = *(*int32)(unsafe.Add(a, _consts[22]))
	nF = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < nF {
		goto lO
	}
	*(*int32)(unsafe.Add(a, uint32(hb))) = nF + 1
lO:
	nG = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = nG + 1
	if nG < 0 {
		goto lP
	}
	Fn8861(m, aj, l3)
	a = m.M
	nH = 0
	*(*int32)(unsafe.Add(a, uint32(aj)+232)) = nH
	*(*int32)(unsafe.Add(a, uint32(aj)+224)) = hb
	*(*int32)(unsafe.Add(a, uint32(aj)+228)) = hc
	t9 = 0
	*(*int64)(unsafe.Add(a, uint32(aj)+236)) = t9
	*(*int64)(unsafe.Add(a, uint32(aj)+216)) = t9
	*(*uint8)(unsafe.Add(a, uint32(aj)+244)) = uint8(nH)
	bA = b + 360
	nI = b + 112
	zV = m.G0
	v = zV - 48
	m.G0 = v
	zW = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if zW == 3 {
		nJ = 20513344
		goto lQ
	}
	Fn8862(m, v+8)
	a = m.M
	zX = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if zX != 0 {
		goto lR
	}
	zY = *(*int32)(unsafe.Add(a, uint32(v)+12))
	nJ = zY
lQ:
	zZ = *(*int32)(unsafe.Add(a, uint32(nJ)))
	Fn8599(m, v+8, 20217688, zZ)
	a = m.M
	nK = 1
	z0 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if z0 != nK {
		goto lS
	}
	KS = *(*int64)(unsafe.Add(a, uint32(v)+40))
	*(*int64)(unsafe.Add(a, uint32(bA)+32)) = KS
	KT = *(*int64)(unsafe.Add(a, uint32(v)+32))
	*(*int64)(unsafe.Add(a, uint32(bA)+24)) = KT
	KU = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(bA)+16)) = KU
	KV = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = KV
	Fn8863(m, nI)
	a = m.M
	nM = nK
lT:
	*(*int32)(unsafe.Add(a, uint32(bA))) = nM
	m.G0 = v + 48
	z1 = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if z1 != 1 {
		goto lU
	}
	KW = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = KW
	KX = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = KX
	KY = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = KY
	KZ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = KZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
lV:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	KO = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = KO
	KP = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = KP
	KQ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = KQ
	KR = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = KR
	goto a
e0:
	*(*int32)(unsafe.Add(a, uint32(ep)+4)) = nC
	*(*int32)(unsafe.Add(a, uint32(ep))) = eo
	nE = 0
	*(*uint8)(unsafe.Add(a, uint32(bz)+28)) = uint8(nE)
	*(*int32)(unsafe.Add(a, uint32(bz)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(bz)+20)) = ep
	*(*int32)(unsafe.Add(a, uint32(bz)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(bz)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(nE)
	goto lV
lM:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lN:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lP:
	base.Wasm_trap_unreachable()
	for {
	}
lR:
	Fn8602(m, v+16, 19580120, 21)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lS:
	hd = *(*int32)(unsafe.Add(a, uint32(v)+12))
	base.MemoryCopy(m, hd+8, nI, int32(248))
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = hd
	nL = 0
	*(*int32)(unsafe.Add(a, uint32(hd)+256)) = nL
	nM = nL
	goto lT
lU:
	z2 = *(*int32)(unsafe.Add(a, uint32(b)+364))
	d = z2
	goto b
bg:
	*(*int32)(unsafe.Add(a, uint32(er))) = 0
	*(*int32)(unsafe.Add(a, uint32(er)+4)) = l2
	goto eO
eP:
	eu = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nT = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < nT {
		d = eu
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = nT + 1
	d = eu
	goto b
lW:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	K0 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = K0
	K1 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = K1
	K2 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = K2
	K3 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K3
	goto a
eR:
	*(*int32)(unsafe.Add(a, uint32(et)+4)) = nQ
	*(*int32)(unsafe.Add(a, uint32(et))) = es
	nS = 0
	*(*uint8)(unsafe.Add(a, uint32(bB)+28)) = uint8(nS)
	*(*int32)(unsafe.Add(a, uint32(bB)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(bB)+20)) = et
	*(*int32)(unsafe.Add(a, uint32(bB)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bB))) = uint8(nS)
	goto lW
eI:
	n5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= n5 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n5 + 1
	d = c
	goto b
lX:
	Fn8570(m, ev)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eJ:
	ev = Fn4125(m)
	a = m.M
	if ev == 0 {
		goto lY
	}
	z5 = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	z6 = *(*int32)(unsafe.Add(a, _consts[5]))
	if z6 == 2 {
		goto lZ
	}
	Fn8564(m, bD+47)
	a = m.M
lZ:
	z7 = *(*int32)(unsafe.Add(a, _consts[6]))
	if z5 == z7 {
		goto lX
	}
	Fn8565(m, bD+8, ev)
	a = m.M
l0:
	ew = bD + 8
	K4 = *(*int64)(unsafe.Add(a, uint32(ew)+24))
	*(*int64)(unsafe.Add(a, uint32(bC)+32)) = K4
	K5 = *(*int64)(unsafe.Add(a, uint32(ew)+16))
	*(*int64)(unsafe.Add(a, uint32(bC)+24)) = K5
	K6 = *(*int64)(unsafe.Add(a, uint32(ew)+8))
	*(*int64)(unsafe.Add(a, uint32(bC)+16)) = K6
	K7 = *(*int64)(unsafe.Add(a, uint32(ew)))
	*(*int64)(unsafe.Add(a, uint32(bC)+8)) = K7
	nW = 1
	goto eK
lY:
	Fn8566(m, bD+8)
	a = m.M
	goto l0
eL:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ex
	ey = b + 360
	z9 = m.G0
	ez = z9 - 16
	m.G0 = ez
	nX = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	Aa = *(*int32)(unsafe.Add(a, uint32(ey)))
	bE = *(*int32)(unsafe.Add(a, uint32(Aa)+4))
	nY = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < nY {
		goto l1
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = nY + 1
l1:
	*(*int32)(unsafe.Add(a, uint32(ez)+12)) = bE
	Ab = Fn8694(m, nX, ey, ez+12)
	a = m.M
	nZ = Ab & 255
	if nZ != 39 {
		n0 = nZ
		goto l2
	}
	Ac = Fn8695(m, nX, ey)
	a = m.M
	n0 = Ac & 255
l2:
	n1 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < n1 {
		goto bR
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = n2
	if n2 != 0 {
		goto bR
	}
	Fn2144(m, bE)
	a = m.M
bR:
	Fn8696(m, l0, n0, ey, l3)
	a = m.M
	m.G0 = ez + 16
	n3 = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < n3 {
		goto a
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = n4
	if n4 != 0 {
		goto a
	}
	Fn2144(m, ex)
	a = m.M
	goto a
d6:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d4:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d1:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dY:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dU:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dR:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dO:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l3:
	Fn8570(m, eB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dC:
	eB = Fn4125(m)
	a = m.M
	if eB == 0 {
		goto l4
	}
	Al = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	Am = *(*int32)(unsafe.Add(a, _consts[5]))
	if Am == 2 {
		goto l5
	}
	Fn8564(m, bG+47)
	a = m.M
l5:
	An = *(*int32)(unsafe.Add(a, _consts[6]))
	if Al == An {
		goto l3
	}
	Fn8565(m, bG+8, eB)
	a = m.M
l6:
	eC = bG + 8
	Lg = *(*int64)(unsafe.Add(a, uint32(eC)+24))
	*(*int64)(unsafe.Add(a, uint32(bF)+32)) = Lg
	Lh = *(*int64)(unsafe.Add(a, uint32(eC)+16))
	*(*int64)(unsafe.Add(a, uint32(bF)+24)) = Lh
	Li = *(*int64)(unsafe.Add(a, uint32(eC)+8))
	*(*int64)(unsafe.Add(a, uint32(bF)+16)) = Li
	Lj = *(*int64)(unsafe.Add(a, uint32(eC)))
	*(*int64)(unsafe.Add(a, uint32(bF)+8)) = Lj
	oe = 1
	goto dD
l4:
	Fn8566(m, bG+8)
	a = m.M
	goto l6
dE:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eD = b + 120
	hg = 0
	hh = mO
	b6 = hf
l7:
	O = b + 112
	of = 0
	Ap = m.G0
	o = Ap - 96
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = of
	og = Fn597(m, ak, o+8)
	a = m.M
	if og < of {
		goto l8
	}
	if og != 0 {
		goto l9
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 2
bS:
	m.G0 = o + 96
	oh = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if oh == 2 {
		goto ma
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Lw = *(*int64)(unsafe.Add(a, uint32(eD)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Lw
	Lx = *(*int64)(unsafe.Add(a, uint32(eD)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Lx
	Ly = *(*int64)(unsafe.Add(a, uint32(eD)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Ly
	Lz = *(*int64)(unsafe.Add(a, uint32(eD)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Lz
	if oh&1 == 0 {
		goto mb
	}
	LA = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = LA
	LB = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = LB
	LC = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = LC
	LD = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = LD
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
aq:
	oG = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < oG {
		goto ag
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = oH
	if oH != 0 {
		goto ag
	}
	Fn2144(m, ak)
	a = m.M
	goto ag
bT:
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	eF = o + 56
	Lo = *(*int64)(unsafe.Add(a, uint32(eF)))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = Lo
	Lp = *(*int64)(unsafe.Add(a, uint32(o)+12))
	*(*int64)(unsafe.Add(a, uint32(O)+4)) = Lp
	Lq = *(*int64)(unsafe.Add(a, uint32(eF)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = Lq
	Lr = *(*int64)(unsafe.Add(a, uint32(o)+20))
	*(*int64)(unsafe.Add(a, uint32(O)+12)) = Lr
	Ls = *(*int64)(unsafe.Add(a, uint32(eF)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = Ls
	Lt = *(*int64)(unsafe.Add(a, uint32(o)+28))
	*(*int64)(unsafe.Add(a, uint32(O)+20)) = Lt
	Lu = *(*int64)(unsafe.Add(a, uint32(eF)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = Lu
	Lv = *(*int64)(unsafe.Add(a, uint32(o)+36))
	*(*int64)(unsafe.Add(a, uint32(O)+28)) = Lv
	Au = *(*int32)(unsafe.Add(a, uint32(o)+44))
	*(*int32)(unsafe.Add(a, uint32(O)+36)) = Au
	goto bS
mc:
	Fn8566(m, o+56)
	a = m.M
	goto bT
md:
	Fn8565(m, o+56, eE)
	a = m.M
	goto bT
l9:
	At = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = At
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	goto bS
l8:
	eE = Fn4125(m)
	a = m.M
	if eE == 0 {
		goto mc
	}
	Aq = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	Ar = *(*int32)(unsafe.Add(a, _consts[5]))
	if Ar == 2 {
		goto me
	}
	Fn8564(m, o+95)
	a = m.M
me:
	As = *(*int32)(unsafe.Add(a, _consts[6]))
	if Aq != As {
		goto md
	}
	Fn8570(m, eE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	oO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < oO {
		goto bV
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = oP
	if oP != 0 {
		goto bV
	}
	Fn2144(m, al)
	a = m.M
bV:
	hg = hg + 1
	hh = oM
	b6 = oN
	goto l7
mf:
	AZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	A0 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b6 != A0 {
		hk = hh
		goto bW
	}
	eP = b + 80
	A1 = m.G0
	am = A1 - 16
	m.G0 = am
	hi = 4
	oI = *(*int32)(unsafe.Add(a, uint32(eP)))
	A2 = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	oJ = oI << 1
	if uint32(hi) < uint32(oJ) {
		goto mg
	}
	hj = hi
mh:
	oK = 4
	Fn11412(m, am+hi, oI, A2, hj, oK, oK)
	a = m.M
	A3 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if A3 != 1 {
		goto mi
	}
	A4 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	A5 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	Fn8633(m, A4, A5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
mb:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	Fn8790(m, b+112, b+400, hg)
	a = m.M
	AQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if AQ != 1 {
		goto mj
	}
	LZ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = LZ
	L0 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = L0
	Ma = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Ma
	Mb = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Mb
mk:
	oE = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < oE {
		goto aq
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = oF
	if oF != 0 {
		goto aq
	}
	Fn2144(m, al)
	a = m.M
	goto aq
ma:
	oi = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < oi {
		goto bX
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = oj
	if oj != 0 {
		goto bX
	}
	Fn2144(m, ak)
	a = m.M
bX:
	Av = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Av
	LE = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = LE
	b7 = b + 400
	eG = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	if eG == 0 {
		goto ar
	}
	ok = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < ok {
		goto ar
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = ol
	if ol != 0 {
		goto ar
	}
	Fn2144(m, eG)
	a = m.M
ar:
	eH = *(*int32)(unsafe.Add(a, uint32(b7)+16))
	if eH == 0 {
		goto as
	}
	om = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < om {
		goto as
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = on
	if on != 0 {
		goto as
	}
	Fn2144(m, eH)
	a = m.M
as:
	Aw = *(*int32)(unsafe.Add(a, uint32(b7)+20))
	if Aw == 0 {
		goto r
	}
	eI = *(*int32)(unsafe.Add(a, uint32(b7)+28))
	eJ = *(*int32)(unsafe.Add(a, uint32(b7)+24))
	if eJ == 0 {
		goto at
	}
	oo = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < oo {
		goto at
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = op
	if op != 0 {
		goto at
	}
	Fn2144(m, eJ)
	a = m.M
at:
	if eI == 0 {
		goto r
	}
	oq = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < oq {
		goto r
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = or
	if or != 0 {
		goto r
	}
	Fn2144(m, eI)
	a = m.M
r:
	Fn8744(m, b+112, b+64, 19598928)
	a = m.M
	Ax = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Ax == 1 {
		LF = *(*int64)(unsafe.Add(a, uint32(b)+144))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = LF
		LG = *(*int64)(unsafe.Add(a, uint32(b)+136))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = LG
		LH = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = LH
		LI = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = LI
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b)+116))
	w = b + 112
	Ay = 0
	Az = m.G0
	r = Az - 96
	m.G0 = r
	LJ = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(r)+52)) = LJ
	AA = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = r + 95
	if AA == 2 {
		os = 20507956
		goto ml
	}
	AB = Fn8648(m, 20507952, r+48)
	a = m.M
	os = AB
ml:
	AC = *(*int32)(unsafe.Add(a, uint32(l2)))
	AD = *(*int32)(unsafe.Add(a, uint32(os)))
	bH = Fn2167(m, AC, AD)
	a = m.M
	if bH != 0 {
		goto mm
	}
	eL = Fn4125(m)
	a = m.M
	if eL == 0 {
		goto mn
	}
	AE = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	AF = *(*int32)(unsafe.Add(a, _consts[5]))
	if AF == 2 {
		goto mo
	}
	Fn8564(m, r+95)
	a = m.M
mo:
	AG = *(*int32)(unsafe.Add(a, _consts[6]))
	if AE == AG {
		goto mp
	}
	Fn8565(m, r+16, eL)
	a = m.M
mq:
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	eM = r + 16
	LK = *(*int64)(unsafe.Add(a, uint32(eM)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = LK
	LL = *(*int64)(unsafe.Add(a, uint32(eM)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = LL
	LM = *(*int64)(unsafe.Add(a, uint32(eM)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = LM
	LN = *(*int64)(unsafe.Add(a, uint32(eM)))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = LN
au:
	m.G0 = r + 96
	AJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if AJ != 1 {
		goto mr
	}
	LS = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = LS
	LT = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = LT
	LU = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = LU
	AK = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = AK
	AL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = AL
	ow = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < ow {
		goto a
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = ox
	if ox != 0 {
		goto a
	}
	Fn2144(m, eK)
	a = m.M
	goto a
bY:
	ou = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ou {
		goto au
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ov
	if ov != 0 {
		goto au
	}
	Fn2144(m, bH)
	a = m.M
	goto au
ms:
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
	goto bY
mp:
	Fn8570(m, eL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
mm:
	if bH == 20198636 {
		goto ms
	}
	Fn8860(m, r+48, bH)
	a = m.M
	AH = *(*int32)(unsafe.Add(a, uint32(r)+48))
	if AH == 0 {
		goto mt
	}
	LO = *(*int64)(unsafe.Add(a, uint32(r)+80))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = LO
	LP = *(*int64)(unsafe.Add(a, uint32(r)+72))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = LP
	LQ = *(*int64)(unsafe.Add(a, uint32(r)+64))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = LQ
	LR = *(*int64)(unsafe.Add(a, uint32(r)+56))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = LR
	ot = 1
mu:
	*(*int32)(unsafe.Add(a, uint32(w))) = ot
	goto bY
mn:
	Fn8566(m, r+16)
	a = m.M
	goto mq
mt:
	AI = *(*int32)(unsafe.Add(a, uint32(r)+52))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = AI
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 1
	ot = 0
	goto mu
mr:
	AM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	AN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn8789(m, b+360, eK, AM, AN)
	a = m.M
	AO = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if AO == 1 {
		LV = *(*int64)(unsafe.Add(a, uint32(b)+392))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = LV
		LW = *(*int64)(unsafe.Add(a, uint32(b)+384))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = LW
		LX = *(*int64)(unsafe.Add(a, uint32(b)+376))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = LX
		LY = *(*int64)(unsafe.Add(a, uint32(b)+368))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = LY
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto a
	}
	AP = *(*int32)(unsafe.Add(a, uint32(b)+364))
	d = AP
	goto b
mj:
	AR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if AR != 1 {
		oM = hh
		oN = b6
		goto bU
	}
	AS = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Mc = *(*int64)(unsafe.Add(a, uint32(l3)+160))
	AT = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = AT
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = AS
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 4642
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Mc
	eN = b + 92
	AU = m.G0
	eO = AU - 16
	m.G0 = eO
	oy = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	AV = *(*int32)(unsafe.Add(a, uint32(eN)))
	bI = *(*int32)(unsafe.Add(a, uint32(AV)+4))
	oz = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < oz {
		goto mv
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = oz + 1
mv:
	*(*int32)(unsafe.Add(a, uint32(eO)+12)) = bI
	AW = Fn8694(m, oy, eN, eO+12)
	a = m.M
	oA = AW & 255
	if oA != 39 {
		oB = oA
		goto mw
	}
	AX = Fn8695(m, oy, eN)
	a = m.M
	oB = AX & 255
mw:
	oC = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < oC {
		goto bZ
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = oD
	if oD != 0 {
		goto bZ
	}
	Fn2144(m, bI)
	a = m.M
bZ:
	Fn8696(m, b+112, oB, eN, l3)
	a = m.M
	m.G0 = eO + 16
	AY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if AY != 1 {
		goto mf
	}
	Md = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Md
	Me = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Me
	Mf = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Mf
	Mg = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Mg
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn8743(m, b+96)
	a = m.M
	goto mk
bW:
	*(*int32)(unsafe.Add(a, uint32(hk+b6<<2))) = AZ
	oL = b6 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = oL
	Fn8743(m, b+96)
	a = m.M
	oM = hk
	oN = oL
	goto bU
mx:
	A7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	hk = A7
	goto bW
mg:
	hj = oJ
	goto mh
mi:
	A6 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	*(*int32)(unsafe.Add(a, uint32(eP))) = hj
	*(*int32)(unsafe.Add(a, uint32(eP)+4)) = A6
	m.G0 = am + 16
	goto mx
dH:
	o1 = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < o1 {
		goto ak
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = o2
	if o2 != 0 {
		goto ak
	}
	Fn2144(m, eU)
	a = m.M
	goto ak
a9:
	if 1073741823 < hw {
		goto b0
	}
	pH = hw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = pH
	if pH != 0 {
		goto b0
	}
	Fn2144(m, c)
	a = m.M
b0:
	Bz = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Bz
	Mu = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Mu
	cb = b + 360
	e3 = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	if e3 == 0 {
		goto av
	}
	pI = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < pI {
		goto av
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = pJ
	if pJ != 0 {
		goto av
	}
	Fn2144(m, e3)
	a = m.M
av:
	e4 = *(*int32)(unsafe.Add(a, uint32(cb)+16))
	if e4 == 0 {
		goto aw
	}
	pK = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < pK {
		goto aw
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = pL
	if pL != 0 {
		goto aw
	}
	Fn2144(m, e4)
	a = m.M
aw:
	BA = *(*int32)(unsafe.Add(a, uint32(cb)+20))
	if BA == 0 {
		goto s
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(cb)+28))
	e6 = *(*int32)(unsafe.Add(a, uint32(cb)+24))
	if e6 == 0 {
		goto ax
	}
	pM = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < pM {
		goto ax
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = pN
	if pN != 0 {
		goto ax
	}
	Fn2144(m, e6)
	a = m.M
ax:
	if e5 == 0 {
		goto s
	}
	pO = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < pO {
		goto s
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = pP
	if pP != 0 {
		goto s
	}
	Fn2144(m, e5)
	a = m.M
s:
	pQ = b + 112
	hx = b + 80
	pR = 19598912
	BB = m.G0
	J = BB - 48
	m.G0 = J
	BC = *(*int32)(unsafe.Add(a, uint32(hx)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(hx)+8))
	*(*int32)(unsafe.Add(a, uint32(J))) = cc
	hz = Fn2567(m, cc)
	a = m.M
	if hz == 0 {
		goto my
	}
	if cc == 0 {
		goto mz
	}
	pS = cc << 2
	hA = pS
	hB = hz + 16
	e7 = 0
	hC = hy
mA:
	if hA != 0 {
		goto mB
	}
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = e7
	pV = e7
mC:
	if cc != pV {
		goto mD
	}
mz:
	pW = 0
	*(*int32)(unsafe.Add(a, uint32(pQ))) = pW
	*(*int32)(unsafe.Add(a, uint32(pQ)+4)) = hz
	if BC == pW {
		goto mE
	}
	Fn12725(m, hy)
	a = m.M
mE:
	m.G0 = J + 48
	BF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if BF == 0 {
		goto c
	}
	Mv = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Mv
	Mw = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Mw
	Mx = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Mx
	My = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = My
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
mF:
	By = *(*int32)(unsafe.Add(a, uint32(c)))
	hw = By
	goto a9
b1:
	pE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < pE {
		goto b2
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = pF
	if pF != 0 {
		goto b2
	}
	Fn2144(m, P)
	a = m.M
b2:
	pG = ho + 1
	if o7 != pG {
		ho = pG
		hp = hp + 4
		b9 = pC
		hq = pD
		goto dt
	}
	goto mF
mG:
	Bp = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Bq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if b9 != Bq {
		hv = hq
		goto b3
	}
	e2 = b + 96
	Br = m.G0
	an = Br - 16
	m.G0 = an
	ht = 4
	py = *(*int32)(unsafe.Add(a, uint32(e2)))
	Bs = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	pz = py << 1
	if uint32(ht) < uint32(pz) {
		goto mH
	}
	hu = ht
mI:
	pA = 4
	Fn11412(m, an+ht, py, Bs, hu, pA, pA)
	a = m.M
	Bt = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if Bt != 1 {
		goto mJ
	}
	Bu = *(*int32)(unsafe.Add(a, uint32(an)+8))
	Bv = *(*int32)(unsafe.Add(a, uint32(an)+12))
	Fn8633(m, Bu, Bv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	Bd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Bd != 1 {
		pC = b9
		pD = hq
		goto b1
	}
	Be = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Mp = *(*int64)(unsafe.Add(a, uint32(l3)+160))
	Bf = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = Bf
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = Be
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = 4642
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Mp
	eV = b + 64
	Bg = m.G0
	eW = Bg - 16
	m.G0 = eW
	pa = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	Bh = *(*int32)(unsafe.Add(a, uint32(eV)))
	bJ = *(*int32)(unsafe.Add(a, uint32(Bh)+4))
	pb = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < pb {
		goto mK
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = pb + 1
mK:
	*(*int32)(unsafe.Add(a, uint32(eW)+12)) = bJ
	Bi = Fn8694(m, pa, eV, eW+12)
	a = m.M
	pc = Bi & 255
	if pc != 39 {
		pd = pc
		goto mL
	}
	Bj = Fn8695(m, pa, eV)
	a = m.M
	pd = Bj & 255
mL:
	pe = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < pe {
		goto b4
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = pf
	if pf != 0 {
		goto b4
	}
	Fn2144(m, bJ)
	a = m.M
b4:
	Fn8696(m, b+112, pd, eV, l3)
	a = m.M
	m.G0 = eW + 16
	Bk = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Bk != 1 {
		goto mG
	}
	Mq = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Mq
	Mr = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Mr
	Ms = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Ms
	Mt = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Mt
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn8743(m, b+400)
	a = m.M
	goto dw
dz:
	pv = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < pv {
		goto ae
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = pw
	if pw != 0 {
		goto ae
	}
	Fn2144(m, e1)
	a = m.M
	goto ae
b3:
	*(*int32)(unsafe.Add(a, uint32(hv+b9<<2))) = Bp
	pB = b9 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = pB
	Fn8743(m, b+400)
	a = m.M
	pC = pB
	pD = hv
	goto b1
mM:
	Bx = *(*int32)(unsafe.Add(a, uint32(b)+100))
	hv = Bx
	goto b3
mH:
	hu = pz
	goto mI
mJ:
	Bw = *(*int32)(unsafe.Add(a, uint32(an)+8))
	*(*int32)(unsafe.Add(a, uint32(e2))) = hu
	*(*int32)(unsafe.Add(a, uint32(e2)+4)) = Bw
	m.G0 = an + 16
	goto mM
mD:
	Fn8840(m, J, J+4, 19579554, 223, pR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
my:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
mN:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = hD
	if hE == hy+pS {
		pV = hD
		goto mC
	}
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
	BE = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = BE
	Fn8859(m, J+8)
	a = m.M
	Fn8594(m, 19579444, 221, pR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
mB:
	BD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = BD
	pT = 4
	hD = e7 + 1
	hE = hC + pT
	pU = hA + -4
	if pU != 0 {
		hA = pU
		hB = hB + pT
		e7 = hD
		hC = hE
		goto mA
	}
	goto mN
a5:
	if 1073741823 < hQ {
		goto b5
	}
	qA = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = qA
	if qA != 0 {
		goto b5
	}
	Fn2144(m, c)
	a = m.M
b5:
	B4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B4
	MI = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = MI
	cf = b + 360
	fg = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	if fg == 0 {
		goto ay
	}
	qB = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < qB {
		goto ay
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = qC
	if qC != 0 {
		goto ay
	}
	Fn2144(m, fg)
	a = m.M
ay:
	fh = *(*int32)(unsafe.Add(a, uint32(cf)+16))
	if fh == 0 {
		goto az
	}
	qD = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < qD {
		goto az
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = qE
	if qE != 0 {
		goto az
	}
	Fn2144(m, fh)
	a = m.M
az:
	B5 = *(*int32)(unsafe.Add(a, uint32(cf)+20))
	if B5 == 0 {
		goto t
	}
	fi = *(*int32)(unsafe.Add(a, uint32(cf)+28))
	fj = *(*int32)(unsafe.Add(a, uint32(cf)+24))
	if fj == 0 {
		goto aA
	}
	qF = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < qF {
		goto aA
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = qG
	if qG != 0 {
		goto aA
	}
	Fn2144(m, fj)
	a = m.M
aA:
	if fi == 0 {
		goto t
	}
	qH = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < qH {
		goto t
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = qI
	if qI != 0 {
		goto t
	}
	Fn2144(m, fi)
	a = m.M
t:
	Fn8744(m, b+112, b+80, 19598896)
	a = m.M
	B6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if B6 == 0 {
		goto c
	}
	MJ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = MJ
	MK = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = MK
	ML = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ML
	MM = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = MM
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
mO:
	B3 = *(*int32)(unsafe.Add(a, uint32(c)))
	hQ = B3
	goto a5
b6:
	qv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < qv {
		goto b7
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = qw
	if qw != 0 {
		goto b7
	}
	Fn2144(m, Q)
	a = m.M
b7:
	qx = hI + 1
	qy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(hG) < uint32(qy) {
		goto mP
	}
	qz = qy
mQ:
	if uint32(qx) < uint32(qz) {
		hI = qx
		hJ = hJ + 4
		hK = qt
		cd = qu
		goto dk
	}
	goto mO
mR:
	BU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	BV = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cd != BV {
		hP = hK
		goto b8
	}
	ff = b + 96
	BW = m.G0
	ao = BW - 16
	m.G0 = ao
	hN = 4
	qp = *(*int32)(unsafe.Add(a, uint32(ff)))
	BX = *(*int32)(unsafe.Add(a, uint32(ff)+4))
	qq = qp << 1
	if uint32(hN) < uint32(qq) {
		goto mS
	}
	hO = hN
mT:
	qr = 4
	Fn11412(m, ao+hN, qp, BX, hO, qr, qr)
	a = m.M
	BY = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if BY != 1 {
		goto mU
	}
	BZ = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	B0 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	Fn8633(m, BZ, B0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dm:
	BI = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if BI != 1 {
		qt = hK
		qu = cd
		goto b6
	}
	BJ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	MD = *(*int64)(unsafe.Add(a, uint32(l3)+160))
	BK = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = BK
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = BJ
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = 4642
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = MD
	e8 = b + 64
	BL = m.G0
	e9 = BL - 16
	m.G0 = e9
	p1 = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	BM = *(*int32)(unsafe.Add(a, uint32(e8)))
	bK = *(*int32)(unsafe.Add(a, uint32(BM)+4))
	p2 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < p2 {
		goto mV
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = p2 + 1
mV:
	*(*int32)(unsafe.Add(a, uint32(e9)+12)) = bK
	BN = Fn8694(m, p1, e8, e9+12)
	a = m.M
	p3 = BN & 255
	if p3 != 39 {
		p4 = p3
		goto mW
	}
	BO = Fn8695(m, p1, e8)
	a = m.M
	p4 = BO & 255
mW:
	p5 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < p5 {
		goto b9
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = p6
	if p6 != 0 {
		goto b9
	}
	Fn2144(m, bK)
	a = m.M
b9:
	Fn8696(m, b+112, p4, e8, l3)
	a = m.M
	m.G0 = e9 + 16
	BP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if BP != 1 {
		goto mR
	}
	ME = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ME
	MF = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = MF
	MG = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = MG
	MH = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = MH
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn8743(m, b+400)
	a = m.M
	goto dn
dq:
	qm = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < qm {
		goto Z
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = qn
	if qn != 0 {
		goto Z
	}
	Fn2144(m, fe)
	a = m.M
	goto Z
b8:
	*(*int32)(unsafe.Add(a, uint32(hP+cd<<2))) = BU
	qs = cd + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = qs
	Fn8743(m, b+400)
	a = m.M
	qt = hP
	qu = qs
	goto b6
mX:
	B2 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	hP = B2
	goto b8
mS:
	hO = qq
	goto mT
mU:
	B1 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	*(*int32)(unsafe.Add(a, uint32(ff))) = hO
	*(*int32)(unsafe.Add(a, uint32(ff)+4)) = B1
	m.G0 = ao + 16
	goto mX
mP:
	qz = hG
	goto mQ
mY:
	Fn8570(m, fl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
db:
	fl = Fn4125(m)
	a = m.M
	if fl == 0 {
		goto mZ
	}
	B9 = *(*int32)(unsafe.Add(a, uint32(fl)+4))
	Ca = *(*int32)(unsafe.Add(a, _consts[5]))
	if Ca == 2 {
		goto m0
	}
	Fn8564(m, bM+47)
	a = m.M
m0:
	Cb = *(*int32)(unsafe.Add(a, _consts[6]))
	if B9 == Cb {
		goto mY
	}
	Fn8565(m, bM+8, fl)
	a = m.M
m1:
	fm = bM + 8
	MR = *(*int64)(unsafe.Add(a, uint32(fm)+24))
	*(*int64)(unsafe.Add(a, uint32(bL)+32)) = MR
	MS = *(*int64)(unsafe.Add(a, uint32(fm)+16))
	*(*int64)(unsafe.Add(a, uint32(bL)+24)) = MS
	MT = *(*int64)(unsafe.Add(a, uint32(fm)+8))
	*(*int64)(unsafe.Add(a, uint32(bL)+16)) = MT
	MU = *(*int64)(unsafe.Add(a, uint32(fm)))
	*(*int64)(unsafe.Add(a, uint32(bL)+8)) = MU
	qL = 1
	goto dc
mZ:
	Fn8566(m, bM+8)
	a = m.M
	goto m1
dd:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+116))
	fn = b + 120
	hR = 0
	cg = fk
	hS = 4
m2:
	R = b + 112
	qM = 0
	Cd = m.G0
	p = Cd - 96
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = qM
	qN = Fn597(m, ap, p+8)
	a = m.M
	if qN < qM {
		goto m3
	}
	if qN != 0 {
		goto m4
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 2
ca:
	m.G0 = p + 96
	qO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if qO == 2 {
		goto m5
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	M7 = *(*int64)(unsafe.Add(a, uint32(fn)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = M7
	M8 = *(*int64)(unsafe.Add(a, uint32(fn)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = M8
	M9 = *(*int64)(unsafe.Add(a, uint32(fn)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = M9
	Na = *(*int64)(unsafe.Add(a, uint32(fn)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Na
	if qO&1 == 0 {
		goto m6
	}
	Nb = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Nb
	Nc = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Nc
	Nd = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Nd
	Ne = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Ne
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
aB:
	rf = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < rf {
		goto Q
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = rg
	if rg != 0 {
		goto Q
	}
	Fn2144(m, ap)
	a = m.M
	goto Q
cb:
	*(*int32)(unsafe.Add(a, uint32(R))) = 1
	fp = p + 56
	MZ = *(*int64)(unsafe.Add(a, uint32(fp)))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = MZ
	M0 = *(*int64)(unsafe.Add(a, uint32(p)+12))
	*(*int64)(unsafe.Add(a, uint32(R)+4)) = M0
	M1 = *(*int64)(unsafe.Add(a, uint32(fp)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = M1
	M2 = *(*int64)(unsafe.Add(a, uint32(p)+20))
	*(*int64)(unsafe.Add(a, uint32(R)+12)) = M2
	M3 = *(*int64)(unsafe.Add(a, uint32(fp)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = M3
	M4 = *(*int64)(unsafe.Add(a, uint32(p)+28))
	*(*int64)(unsafe.Add(a, uint32(R)+20)) = M4
	M5 = *(*int64)(unsafe.Add(a, uint32(fp)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = M5
	M6 = *(*int64)(unsafe.Add(a, uint32(p)+36))
	*(*int64)(unsafe.Add(a, uint32(R)+28)) = M6
	Ci = *(*int32)(unsafe.Add(a, uint32(p)+44))
	*(*int32)(unsafe.Add(a, uint32(R)+36)) = Ci
	goto ca
m7:
	Fn8566(m, p+56)
	a = m.M
	goto cb
m8:
	Fn8565(m, p+56, fo)
	a = m.M
	goto cb
m4:
	Ch = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = Ch
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	goto ca
m3:
	fo = Fn4125(m)
	a = m.M
	if fo == 0 {
		goto m7
	}
	Ce = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	Cf = *(*int32)(unsafe.Add(a, _consts[5]))
	if Cf == 2 {
		goto m9
	}
	Fn8564(m, p+95)
	a = m.M
m9:
	Cg = *(*int32)(unsafe.Add(a, _consts[6]))
	if Ce != Cg {
		goto m8
	}
	Fn8570(m, fo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	rn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < rn {
		goto cd
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ro
	if ro != 0 {
		goto cd
	}
	Fn2144(m, aq)
	a = m.M
cd:
	hR = hR + 1
	cg = rl
	hS = rm
	goto m2
na:
	Cw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Cx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cg != Cx {
		hV = hS
		goto ce
	}
	fA = b + 52
	Cy = m.G0
	ar = Cy - 16
	m.G0 = ar
	hT = 4
	rh = *(*int32)(unsafe.Add(a, uint32(fA)))
	Cz = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	ri = rh << 1
	if uint32(hT) < uint32(ri) {
		goto nb
	}
	hU = hT
nc:
	rj = 4
	Fn11412(m, ar+hT, rh, Cz, hU, rj, rj)
	a = m.M
	CA = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if CA != 1 {
		goto nd
	}
	CB = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	CC = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	Fn8633(m, CB, CC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m6:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	Fn8790(m, b+112, b+400, hR)
	a = m.M
	Cn = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Cn != 1 {
		goto ne
	}
	Nj = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Nj
	Nk = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Nk
	Nl = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Nl
	Nm = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Nm
nf:
	rd = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < rd {
		goto aB
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = re
	if re != 0 {
		goto aB
	}
	Fn2144(m, aq)
	a = m.M
	goto aB
m5:
	qP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < qP {
		goto cf
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = qQ
	if qQ != 0 {
		goto cf
	}
	Fn2144(m, ap)
	a = m.M
cf:
	Fn8744(m, b+112, b+52, 19598880)
	a = m.M
	Cj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Cj != 1 {
		goto ng
	}
	Nf = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Nf
	Ng = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Ng
	Nh = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Nh
	Ni = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Ni
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ch = b + 400
	fq = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	if fq == 0 {
		goto aC
	}
	qR = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < qR {
		goto aC
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = qS
	if qS != 0 {
		goto aC
	}
	Fn2144(m, fq)
	a = m.M
aC:
	fr = *(*int32)(unsafe.Add(a, uint32(ch)+16))
	if fr == 0 {
		goto aD
	}
	qT = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < qT {
		goto aD
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = qU
	if qU != 0 {
		goto aD
	}
	Fn2144(m, fr)
	a = m.M
aD:
	Ck = *(*int32)(unsafe.Add(a, uint32(ch)+20))
	if Ck == 0 {
		goto u
	}
	fs = *(*int32)(unsafe.Add(a, uint32(ch)+28))
	ft = *(*int32)(unsafe.Add(a, uint32(ch)+24))
	if ft == 0 {
		goto aE
	}
	qV = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < qV {
		goto aE
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = qW
	if qW != 0 {
		goto aE
	}
	Fn2144(m, ft)
	a = m.M
aE:
	if fs == 0 {
		goto u
	}
	qX = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < qX {
		goto u
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = qY
	if qY != 0 {
		goto u
	}
	Fn2144(m, fs)
	a = m.M
u:
	goto a
ng:
	Cl = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ci = b + 400
	fu = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	if fu == 0 {
		goto aF
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < qZ {
		goto aF
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = q0
	if q0 != 0 {
		goto aF
	}
	Fn2144(m, fu)
	a = m.M
aF:
	fv = *(*int32)(unsafe.Add(a, uint32(ci)+16))
	if fv == 0 {
		goto aG
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < q1 {
		goto aG
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = q2
	if q2 != 0 {
		goto aG
	}
	Fn2144(m, fv)
	a = m.M
aG:
	Cm = *(*int32)(unsafe.Add(a, uint32(ci)+20))
	if Cm == 0 {
		goto v
	}
	fw = *(*int32)(unsafe.Add(a, uint32(ci)+28))
	fx = *(*int32)(unsafe.Add(a, uint32(ci)+24))
	if fx == 0 {
		goto aH
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < q3 {
		goto aH
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = q4
	if q4 != 0 {
		goto aH
	}
	Fn2144(m, fx)
	a = m.M
aH:
	if fw == 0 {
		goto v
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < q5 {
		goto v
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = q6
	if q6 != 0 {
		goto v
	}
	Fn2144(m, fw)
	a = m.M
v:
	d = Cl
	goto b
ne:
	Co = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Co != 1 {
		rl = cg
		rm = hS
		goto cc
	}
	Cp = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Nn = *(*int64)(unsafe.Add(a, uint32(l3)+160))
	Cq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = Cq
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = Cp
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 4642
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Nn
	fy = b + 80
	Cr = m.G0
	fz = Cr - 16
	m.G0 = fz
	q7 = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	Cs = *(*int32)(unsafe.Add(a, uint32(fy)))
	bN = *(*int32)(unsafe.Add(a, uint32(Cs)+4))
	q8 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < q8 {
		goto nh
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = q8 + 1
nh:
	*(*int32)(unsafe.Add(a, uint32(fz)+12)) = bN
	Ct = Fn8694(m, q7, fy, fz+12)
	a = m.M
	q9 = Ct & 255
	if q9 != 39 {
		ra = q9
		goto ni
	}
	Cu = Fn8695(m, q7, fy)
	a = m.M
	ra = Cu & 255
ni:
	rb = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < rb {
		goto cg
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = rc
	if rc != 0 {
		goto cg
	}
	Fn2144(m, bN)
	a = m.M
cg:
	Fn8696(m, b+112, ra, fy, l3)
	a = m.M
	m.G0 = fz + 16
	Cv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Cv != 1 {
		goto na
	}
	No = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = No
	Np = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Np
	Nq = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Nq
	Nr = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Nr
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn8743(m, b+96)
	a = m.M
	goto nf
ce:
	*(*int32)(unsafe.Add(a, uint32(hV+cg<<2))) = Cw
	rk = cg + 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = rk
	Fn8743(m, b+96)
	a = m.M
	rl = rk
	rm = hV
	goto cc
nj:
	CE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hV = CE
	goto ce
nb:
	hU = ri
	goto nc
nd:
	CD = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	*(*int32)(unsafe.Add(a, uint32(fA))) = hU
	*(*int32)(unsafe.Add(a, uint32(fA)+4)) = CD
	m.G0 = ar + 16
	goto nj
dg:
	rA = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < rA {
		goto U
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = rB
	if rB != 0 {
		goto U
	}
	Fn2144(m, fF)
	a = m.M
	goto U
nk:
	Fn8570(m, fG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	fG = Fn4125(m)
	a = m.M
	if fG == 0 {
		goto nl
	}
	CK = *(*int32)(unsafe.Add(a, uint32(fG)+4))
	CL = *(*int32)(unsafe.Add(a, _consts[5]))
	if CL == 2 {
		goto nm
	}
	Fn8564(m, bP+47)
	a = m.M
nm:
	CM = *(*int32)(unsafe.Add(a, _consts[6]))
	if CK == CM {
		goto nk
	}
	Fn8565(m, bP+8, fG)
	a = m.M
nn:
	fH = bP + 8
	NA = *(*int64)(unsafe.Add(a, uint32(fH)+24))
	*(*int64)(unsafe.Add(a, uint32(bO)+32)) = NA
	NB = *(*int64)(unsafe.Add(a, uint32(fH)+16))
	*(*int64)(unsafe.Add(a, uint32(bO)+24)) = NB
	NC = *(*int64)(unsafe.Add(a, uint32(fH)+8))
	*(*int64)(unsafe.Add(a, uint32(bO)+16)) = NC
	ND = *(*int64)(unsafe.Add(a, uint32(fH)))
	*(*int64)(unsafe.Add(a, uint32(bO)+8)) = ND
	rF = 1
	goto c3
nl:
	Fn8566(m, bP+8)
	a = m.M
	goto nn
c4:
	as = *(*int32)(unsafe.Add(a, uint32(b)+116))
	fI = b + 120
	hZ = 0
	ck = hY
	h0 = jY
no:
	S = b + 112
	rG = 0
	CO = m.G0
	q = CO - 96
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = rG
	rH = Fn597(m, as, q+8)
	a = m.M
	if rH < rG {
		goto np
	}
	if rH != 0 {
		goto nq
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = 2
ch:
	m.G0 = q + 96
	rI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if rI == 2 {
		goto nr
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+116))
	NQ = *(*int64)(unsafe.Add(a, uint32(fI)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = NQ
	NR = *(*int64)(unsafe.Add(a, uint32(fI)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = NR
	NS = *(*int64)(unsafe.Add(a, uint32(fI)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = NS
	NT = *(*int64)(unsafe.Add(a, uint32(fI)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = NT
	if rI&1 == 0 {
		goto ns
	}
	NU = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = NU
	NV = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = NV
	NW = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = NW
	NX = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = NX
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
aI:
	r1 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < r1 {
		goto K
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = r2
	if r2 != 0 {
		goto K
	}
	Fn2144(m, as)
	a = m.M
	goto K
ci:
	*(*int32)(unsafe.Add(a, uint32(S))) = 1
	fK = q + 56
	NI = *(*int64)(unsafe.Add(a, uint32(fK)))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = NI
	NJ = *(*int64)(unsafe.Add(a, uint32(q)+12))
	*(*int64)(unsafe.Add(a, uint32(S)+4)) = NJ
	NK = *(*int64)(unsafe.Add(a, uint32(fK)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = NK
	NL = *(*int64)(unsafe.Add(a, uint32(q)+20))
	*(*int64)(unsafe.Add(a, uint32(S)+12)) = NL
	NM = *(*int64)(unsafe.Add(a, uint32(fK)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = NM
	NN = *(*int64)(unsafe.Add(a, uint32(q)+28))
	*(*int64)(unsafe.Add(a, uint32(S)+20)) = NN
	NO = *(*int64)(unsafe.Add(a, uint32(fK)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = NO
	NP = *(*int64)(unsafe.Add(a, uint32(q)+36))
	*(*int64)(unsafe.Add(a, uint32(S)+28)) = NP
	CT = *(*int32)(unsafe.Add(a, uint32(q)+44))
	*(*int32)(unsafe.Add(a, uint32(S)+36)) = CT
	goto ch
nt:
	Fn8566(m, q+56)
	a = m.M
	goto ci
nu:
	Fn8565(m, q+56, fJ)
	a = m.M
	goto ci
nq:
	CS = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = CS
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	goto ch
np:
	fJ = Fn4125(m)
	a = m.M
	if fJ == 0 {
		goto nt
	}
	CP = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	CQ = *(*int32)(unsafe.Add(a, _consts[5]))
	if CQ == 2 {
		goto nv
	}
	Fn8564(m, q+95)
	a = m.M
nv:
	CR = *(*int32)(unsafe.Add(a, _consts[6]))
	if CP != CR {
		goto nu
	}
	Fn8570(m, fJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	r9 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < r9 {
		goto ck
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = sa
	if sa != 0 {
		goto ck
	}
	Fn2144(m, at)
	a = m.M
ck:
	hZ = hZ + 1
	ck = r7
	h0 = r8
	goto no
nw:
	C6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	C7 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ck != C7 {
		h3 = h0
		goto cl
	}
	fR = b + 80
	C8 = m.G0
	au = C8 - 16
	m.G0 = au
	h1 = 4
	r3 = *(*int32)(unsafe.Add(a, uint32(fR)))
	C9 = *(*int32)(unsafe.Add(a, uint32(fR)+4))
	r4 = r3 << 1
	if uint32(h1) < uint32(r4) {
		goto nx
	}
	h2 = h1
ny:
	r5 = 4
	Fn11412(m, au+h1, r3, C9, h2, r5, r5)
	a = m.M
	Da = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if Da != 1 {
		goto nz
	}
	Db = *(*int32)(unsafe.Add(a, uint32(au)+8))
	Dc = *(*int32)(unsafe.Add(a, uint32(au)+12))
	Fn8633(m, Db, Dc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ns:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	Fn8790(m, b+112, b+400, hZ)
	a = m.M
	CX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if CX != 1 {
		goto nA
	}
	N3 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = N3
	N4 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = N4
	N5 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = N5
	N6 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N6
nB:
	rZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < rZ {
		goto aI
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = r0
	if r0 != 0 {
		goto aI
	}
	Fn2144(m, at)
	a = m.M
	goto aI
nr:
	rJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < rJ {
		goto cm
	}
	rK = rJ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = rK
	if rK != 0 {
		goto cm
	}
	Fn2144(m, as)
	a = m.M
cm:
	CU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = CU
	NY = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = NY
	cl = b + 400
	fL = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	if fL == 0 {
		goto aJ
	}
	rL = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < rL {
		goto aJ
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = rM
	if rM != 0 {
		goto aJ
	}
	Fn2144(m, fL)
	a = m.M
aJ:
	fM = *(*int32)(unsafe.Add(a, uint32(cl)+16))
	if fM == 0 {
		goto aK
	}
	rN = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < rN {
		goto aK
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = rO
	if rO != 0 {
		goto aK
	}
	Fn2144(m, fM)
	a = m.M
aK:
	CV = *(*int32)(unsafe.Add(a, uint32(cl)+20))
	if CV == 0 {
		goto w
	}
	fN = *(*int32)(unsafe.Add(a, uint32(cl)+28))
	fO = *(*int32)(unsafe.Add(a, uint32(cl)+24))
	if fO == 0 {
		goto aL
	}
	rP = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < rP {
		goto aL
	}
	rQ = rP + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = rQ
	if rQ != 0 {
		goto aL
	}
	Fn2144(m, fO)
	a = m.M
aL:
	if fN == 0 {
		goto w
	}
	rR = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < rR {
		goto w
	}
	rS = rR + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = rS
	if rS != 0 {
		goto w
	}
	Fn2144(m, fN)
	a = m.M
w:
	Fn8744(m, b+112, b+64, 19598864)
	a = m.M
	CW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if CW != 1 {
		goto c
	}
	NZ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = NZ
	N0 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = N0
	N1 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = N1
	N2 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
nA:
	CY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if CY != 1 {
		r7 = ck
		r8 = h0
		goto cj
	}
	CZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	N7 = *(*int64)(unsafe.Add(a, uint32(l3)+160))
	C0 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = C0
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = CZ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 4642
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N7
	fP = b + 92
	C1 = m.G0
	fQ = C1 - 16
	m.G0 = fQ
	rT = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	C2 = *(*int32)(unsafe.Add(a, uint32(fP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(C2)+4))
	rU = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < rU {
		goto nC
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = rU + 1
nC:
	*(*int32)(unsafe.Add(a, uint32(fQ)+12)) = bQ
	C3 = Fn8694(m, rT, fP, fQ+12)
	a = m.M
	rV = C3 & 255
	if rV != 39 {
		rW = rV
		goto nD
	}
	C4 = Fn8695(m, rT, fP)
	a = m.M
	rW = C4 & 255
nD:
	rX = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < rX {
		goto cn
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = rY
	if rY != 0 {
		goto cn
	}
	Fn2144(m, bQ)
	a = m.M
cn:
	Fn8696(m, b+112, rW, fP, l3)
	a = m.M
	m.G0 = fQ + 16
	C5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C5 != 1 {
		goto nw
	}
	N8 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = N8
	N9 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = N9
	Oa = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Oa
	Ob = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Ob
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn8743(m, b+96)
	a = m.M
	goto nB
cl:
	*(*int32)(unsafe.Add(a, uint32(h3+ck<<2))) = C6
	r6 = ck + 1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r6
	Fn8743(m, b+96)
	a = m.M
	r7 = r6
	r8 = h3
	goto cj
nE:
	De = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h3 = De
	goto cl
nx:
	h2 = r4
	goto ny
nz:
	Dd = *(*int32)(unsafe.Add(a, uint32(au)+8))
	*(*int32)(unsafe.Add(a, uint32(fR))) = h2
	*(*int32)(unsafe.Add(a, uint32(fR)+4)) = Dd
	m.G0 = au + 16
	goto nE
c7:
	sm = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < sm {
		goto O
	}
	sn = sm + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = sn
	if sn != 0 {
		goto O
	}
	Fn2144(m, fW)
	a = m.M
	goto O
aX:
	if 1073741823 < ig {
		goto co
	}
	s2 = ig + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s2
	if s2 != 0 {
		goto co
	}
	Fn2144(m, c)
	a = m.M
co:
	DG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = DG
	Op = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Op
	cp = b + 360
	f5 = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	if f5 == 0 {
		goto aM
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < s3 {
		goto aM
	}
	s4 = s3 + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = s4
	if s4 != 0 {
		goto aM
	}
	Fn2144(m, f5)
	a = m.M
aM:
	f6 = *(*int32)(unsafe.Add(a, uint32(cp)+16))
	if f6 == 0 {
		goto aN
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < s5 {
		goto aN
	}
	s6 = s5 + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = s6
	if s6 != 0 {
		goto aN
	}
	Fn2144(m, f6)
	a = m.M
aN:
	DH = *(*int32)(unsafe.Add(a, uint32(cp)+20))
	if DH == 0 {
		goto x
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(cp)+28))
	f8 = *(*int32)(unsafe.Add(a, uint32(cp)+24))
	if f8 == 0 {
		goto aO
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < s7 {
		goto aO
	}
	s8 = s7 + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = s8
	if s8 != 0 {
		goto aO
	}
	Fn2144(m, f8)
	a = m.M
aO:
	if f7 == 0 {
		goto x
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < s9 {
		goto x
	}
	ta = s9 + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = ta
	if ta != 0 {
		goto x
	}
	Fn2144(m, f7)
	a = m.M
x:
	Fn8744(m, b+112, b+80, 19598816)
	a = m.M
	DI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if DI == 0 {
		goto c
	}
	Oq = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Oq
	Or = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Or
	Os = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Os
	Ot = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Ot
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
nF:
	DF = *(*int32)(unsafe.Add(a, uint32(c)))
	ig = DF
	goto aX
cp:
	sZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < sZ {
		goto cq
	}
	s0 = sZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = s0
	if s0 != 0 {
		goto cq
	}
	Fn2144(m, T)
	a = m.M
cq:
	s1 = h7 + 1
	if ss != s1 {
		h7 = s1
		h8 = h8 + 4
		cn = sX
		h9 = sY
		goto cT
	}
	goto nF
nG:
	Dw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Dx = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cn != Dx {
		ie = h9
		goto cr
	}
	f4 = b + 96
	Dy = m.G0
	av = Dy - 16
	m.G0 = av
	ic = 4
	sT = *(*int32)(unsafe.Add(a, uint32(f4)))
	Dz = *(*int32)(unsafe.Add(a, uint32(f4)+4))
	sU = sT << 1
	if uint32(ic) < uint32(sU) {
		goto nH
	}
	id = ic
nI:
	sV = 4
	Fn11412(m, av+ic, sT, Dz, id, sV, sV)
	a = m.M
	DA = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if DA != 1 {
		goto nJ
	}
	DB = *(*int32)(unsafe.Add(a, uint32(av)+8))
	DC = *(*int32)(unsafe.Add(a, uint32(av)+12))
	Fn8633(m, DB, DC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	Dk = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Dk != 1 {
		sX = cn
		sY = h9
		goto cp
	}
	Dl = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Ok = *(*int64)(unsafe.Add(a, uint32(l3)+160))
	Dm = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = Dm
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = Dl
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = 4642
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Ok
	fX = b + 64
	Dn = m.G0
	fY = Dn - 16
	m.G0 = fY
	sv = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	Do = *(*int32)(unsafe.Add(a, uint32(fX)))
	bR = *(*int32)(unsafe.Add(a, uint32(Do)+4))
	sw = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < sw {
		goto nK
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = sw + 1
nK:
	*(*int32)(unsafe.Add(a, uint32(fY)+12)) = bR
	Dp = Fn8694(m, sv, fX, fY+12)
	a = m.M
	sx = Dp & 255
	if sx != 39 {
		sy = sx
		goto nL
	}
	Dq = Fn8695(m, sv, fX)
	a = m.M
	sy = Dq & 255
nL:
	sz = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < sz {
		goto cs
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = sA
	if sA != 0 {
		goto cs
	}
	Fn2144(m, bR)
	a = m.M
cs:
	Fn8696(m, b+112, sy, fX, l3)
	a = m.M
	m.G0 = fY + 16
	Dr = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Dr != 1 {
		goto nG
	}
	Ol = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Ol
	Om = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Om
	On = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = On
	Oo = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Oo
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn8743(m, b+400)
	a = m.M
	goto cW
cZ:
	sQ = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < sQ {
		goto I
	}
	sR = sQ + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = sR
	if sR != 0 {
		goto I
	}
	Fn2144(m, f3)
	a = m.M
	goto I
cr:
	*(*int32)(unsafe.Add(a, uint32(ie+cn<<2))) = Dw
	sW = cn + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = sW
	Fn8743(m, b+400)
	a = m.M
	sX = sW
	sY = ie
	goto cp
nM:
	DE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ie = DE
	goto cr
nH:
	id = sU
	goto nI
nJ:
	DD = *(*int32)(unsafe.Add(a, uint32(av)+8))
	*(*int32)(unsafe.Add(a, uint32(f4))) = id
	*(*int32)(unsafe.Add(a, uint32(f4)+4)) = DD
	m.G0 = av + 16
	goto nM
aT:
	if 1073741823 < is {
		goto ct
	}
	tO = is + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = tO
	if tO != 0 {
		goto ct
	}
	Fn2144(m, c)
	a = m.M
ct:
	D7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D7
	OD = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = OD
	cs = b + 360
	gh = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	if gh == 0 {
		goto aP
	}
	tP = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < tP {
		goto aP
	}
	tQ = tP + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = tQ
	if tQ != 0 {
		goto aP
	}
	Fn2144(m, gh)
	a = m.M
aP:
	gi = *(*int32)(unsafe.Add(a, uint32(cs)+16))
	if gi == 0 {
		goto aQ
	}
	tR = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < tR {
		goto aQ
	}
	tS = tR + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = tS
	if tS != 0 {
		goto aQ
	}
	Fn2144(m, gi)
	a = m.M
aQ:
	D8 = *(*int32)(unsafe.Add(a, uint32(cs)+20))
	if D8 == 0 {
		goto y
	}
	gj = *(*int32)(unsafe.Add(a, uint32(cs)+28))
	gk = *(*int32)(unsafe.Add(a, uint32(cs)+24))
	if gk == 0 {
		goto aR
	}
	tT = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < tT {
		goto aR
	}
	tU = tT + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = tU
	if tU != 0 {
		goto aR
	}
	Fn2144(m, gk)
	a = m.M
aR:
	if gj == 0 {
		goto y
	}
	tV = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < tV {
		goto y
	}
	tW = tV + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = tW
	if tW != 0 {
		goto y
	}
	Fn2144(m, gj)
	a = m.M
y:
	Fn8744(m, b+112, b+80, 19598800)
	a = m.M
	D9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if D9 == 0 {
		goto c
	}
	OE = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = OE
	OF = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = OF
	OG = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = OG
	OH = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = OH
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
nN:
	D6 = *(*int32)(unsafe.Add(a, uint32(c)))
	is = D6
	goto aT
cu:
	tJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < tJ {
		goto cv
	}
	tK = tJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = tK
	if tK != 0 {
		goto cv
	}
	Fn2144(m, U)
	a = m.M
cv:
	tL = ik + 1
	tM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(ii) < uint32(tM) {
		goto nO
	}
	tN = tM
nP:
	if uint32(tL) < uint32(tN) {
		ik = tL
		il = il + 4
		im = tH
		cq = tI
		goto cK
	}
	goto nN
nQ:
	DX = *(*int32)(unsafe.Add(a, uint32(b)+116))
	DY = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cq != DY {
		ir = im
		goto cw
	}
	gg = b + 96
	DZ = m.G0
	aw = DZ - 16
	m.G0 = aw
	ip = 4
	tD = *(*int32)(unsafe.Add(a, uint32(gg)))
	D0 = *(*int32)(unsafe.Add(a, uint32(gg)+4))
	tE = tD << 1
	if uint32(ip) < uint32(tE) {
		goto nR
	}
	iq = ip
nS:
	tF = 4
	Fn11412(m, aw+ip, tD, D0, iq, tF, tF)
	a = m.M
	D1 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if D1 != 1 {
		goto nT
	}
	D2 = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	D3 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	Fn8633(m, D2, D3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	DL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if DL != 1 {
		tH = im
		tI = cq
		goto cu
	}
	DM = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Oy = *(*int64)(unsafe.Add(a, uint32(l3)+160))
	DN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = DN
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = DM
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = 4642
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Oy
	f9 = b + 64
	DO = m.G0
	ga = DO - 16
	m.G0 = ga
	tf = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	DP = *(*int32)(unsafe.Add(a, uint32(f9)))
	bS = *(*int32)(unsafe.Add(a, uint32(DP)+4))
	tg = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < tg {
		goto nU
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = tg + 1
nU:
	*(*int32)(unsafe.Add(a, uint32(ga)+12)) = bS
	DQ = Fn8694(m, tf, f9, ga+12)
	a = m.M
	th = DQ & 255
	if th != 39 {
		ti = th
		goto nV
	}
	DR = Fn8695(m, tf, f9)
	a = m.M
	ti = DR & 255
nV:
	tj = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < tj {
		goto cx
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = tk
	if tk != 0 {
		goto cx
	}
	Fn2144(m, bS)
	a = m.M
cx:
	Fn8696(m, b+112, ti, f9, l3)
	a = m.M
	m.G0 = ga + 16
	DS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if DS != 1 {
		goto nQ
	}
	Oz = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Oz
	OA = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = OA
	OB = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = OB
	OC = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = OC
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn8743(m, b+400)
	a = m.M
	goto cN
cQ:
	tA = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < tA {
		goto D
	}
	tB = tA + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = tB
	if tB != 0 {
		goto D
	}
	Fn2144(m, gf)
	a = m.M
	goto D
cw:
	*(*int32)(unsafe.Add(a, uint32(ir+cq<<2))) = DX
	tG = cq + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = tG
	Fn8743(m, b+400)
	a = m.M
	tH = ir
	tI = tG
	goto cu
nW:
	D5 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ir = D5
	goto cw
nR:
	iq = tE
	goto nS
nT:
	D4 = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	*(*int32)(unsafe.Add(a, uint32(gg))) = iq
	*(*int32)(unsafe.Add(a, uint32(gg)+4)) = D4
	m.G0 = aw + 16
	goto nW
nO:
	tN = ii
	goto nP
}
func Fn10545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bL, oc, l, gN, gO, dV, q, gP, gQ, od, oe, ca, of, cb, cc, dW int32
	var gR, aN, gS, og, dX, dY, dZ, d0, gT, d1, gU, gV, oh, gW, oi, oj int32
	var d2, d3, cd, bM, ce, gX, gY, gZ, g0, cf, cg, ok, ol, g1, aq, g2 int32
	var g3, g4, g5, g6, d4, g7, om, g8, on, aO, oo, ar, g9, op, d5, oq int32
	var or, ha, os, aP, ot, ou, hb, bq, ov, bN, ow, ox, hc, hd, he, br int32
	var hf, ch, hg, aQ, oy, oz, oA, d6, hh, hi, hj, hk, oB, hl, d7, oC int32
	var hm, d8, hn, ci, d9, ho, ea, hp, oD, eb, hq, hr, hs, aR, ht, oE int32
	var oF, cj, oG, oH, hu, hv, hw, oI, hx, hy, hz, ck, hA, hB, hC, n int32
	var oJ, p, N, c, ec, cl, oK, oL, O, hD, o, oM, hE, oN, oO, B int32
	var bs, y, bO, hF, hG, oP, hH, cm, bP, oQ, ed, hI, hJ, hK, hL, oR int32
	var hM, hN, hO, ee, cn, co, ef, hP, hQ, oS, aS, hR, hS, cp, eg, eh int32
	var oT, oU, ei, ej, ek, hT, hU, hV, hW, hX, el, hY, hZ, h0, h1, em int32
	var as, bt, h2, h3, oV, oW, h4, oX, oY, en, eo, ep, oZ, o0, eq, er int32
	var es, h5, h6, h7, h8, h9, et, ia, ib, ic, o1, id, o2, o3, cq, ie int32
	var I, bQ, ig, ih, o4, ii, eu, o5, ij, ev, ew, o6, o7, o8, ik, il int32
	var im, in, at, ex, au, bu, io, ip, o9, pa, iq, pb, pc, ir, ey, ez int32
	var pd, pe, pf, is, it, pg, ph, iu, iv, pi, cr, iw, J, eA, ix, pj int32
	var pk, pl, pm, iy, iz, iA, iB, iC, aT, x, eB, iD, pn, iE, iF, po int32
	var pp, pq, pr, ps, pt, pu, ae, iG, cs, eC, pv, pw, px, iH, iI, py int32
	var ct, pz, pA, iJ, cu, pB, pC, pD, pE, bv, iK, iL, pF, pG, pH, pI int32
	var iM, pJ, iN, C, pK, bw, cv, iO, iP, iQ, pL, eD, pM, cw, pN, aU int32
	var eE, iR, pO, iS, eF, iT, pP, pQ, pR, pS, pT, pU, pV, pW, r, iU int32
	var iV, pX, pY, cx, pZ, cy, cz, eG, iW, aV, iX, p0, eH, eI, eJ, eK int32
	var iY, eL, iZ, cA, p1, eM, p2, cB, p3, aW, eN, i0, p4, i1, eO, p5 int32
	var p6, p7, p8, p9, P, i2, qa, i3, qb, qc, i4, i5, cC, bx, eP, qd int32
	var qe, qf, i6, i7, qg, cD, qh, qi, i8, cE, qj, qk, ql, qm, by, i9 int32
	var ja, qn, qo, qp, qq, jb, qr, jc, D, qs, bz, cF, jd, je, jf, qt int32
	var qu, jg, bR, qv, cG, cH, qw, aX, eQ, jh, eR, ji, qx, jj, eS, eT int32
	var qy, qz, qA, qB, qC, qD, qE, jk, eU, jl, eV, eW, jm, jn, jo, cI int32
	var jp, jq, qF, qG, jr, js, jt, qH, qI, eX, ju, qJ, qK, s, jv, jw int32
	var qL, qM, cJ, qN, cK, cL, eY, jx, aY, jy, qO, eZ, e0, e1, e2, jz int32
	var e3, jA, bA, qP, e4, qQ, cM, qR, aZ, e5, jB, qS, jC, e6, qT, qU int32
	var qV, qW, qX, Q, jD, qY, e7, qZ, cN, q0, a0, e8, jE, q1, jF, e9 int32
	var jG, q2, q3, q4, q5, q6, q7, jH, bS, q8, cO, cP, q9, a1, fa, jI int32
	var fb, jJ, ra, jK, fc, fd, rb, rc, rd, re, rf, rg, rh, jL, fe, jM int32
	var ff, fg, jN, jO, jP, fh, ri, a2, fi, jQ, rj, jR, fj, rk, rl, rm int32
	var rn, ro, jS, cQ, jT, cR, jU, jV, jW, jX, jY, t, jZ, j0, rp, rq int32
	var cS, rr, cT, cU, fk, j1, a3, j2, rs, fl, fm, fn, fo, j3, fp, j4 int32
	var rt, fq, ru, cV, rv, a4, fr, j5, rw, j6, fs, rx, ry, rz, rA, rB int32
	var j7, cW, j8, j9, ka, cX, kb, kc, d, a5, bB, b, a6, ft, cY, a7 int32
	var z, kd, ke, cZ, bT, fu, bU, fv, fw, kf, rC, rD, fx, rE, c0, rF int32
	var a8, fy, kg, rG, kh, fz, ki, rH, rI, rJ, rK, rL, rM, kj, bV, rN int32
	var c1, c2, rO, a9, fA, kk, fB, kl, rP, km, fC, fD, rQ, rR, rS, rT int32
	var rU, rV, rW, fE, kn, ko, fF, fG, kp, kq, kr, fH, rX, ba, fI, ks int32
	var rY, kt, fJ, rZ, r0, r1, r2, r3, ku, c3, kv, c4, kw, kx, ky, kz int32
	var K, av, fK, kA, r4, fL, kB, kC, kD, bb, kE, r5, r6, c5, r7, r8 int32
	var kF, kG, kH, r9, kI, kJ, E, u, kK, kL, sa, sb, c6, sc, c7, c8 int32
	var fM, kM, bc, kN, sd, fN, fO, fP, fQ, kO, fR, kP, c9, kQ, R, se int32
	var da, sf, db, sg, bd, fS, kR, sh, kS, fT, si, sj, sk, sl, kT, kU int32
	var S, kV, kW, dc, fU, fV, kX, F, v, kY, kZ, sm, sn, dd, so, de int32
	var df, fW, k0, be, k1, sp, fX, fY, fZ, f0, k2, f1, k3, dg, sq, sr int32
	var dh, ss, bf, f2, k4, st, k5, f3, su, sv, sw, sx, sy, f4, T, k6 int32
	var f5, k7, sz, di, dj, sA, sB, k8, aw, k9, la, lb, lc, ld, f6, le int32
	var sC, lf, sD, w, lg, lh, sE, dk, bW, sF, bX, li, bY, bg, sG, sH int32
	var sI, sJ, lj, sK, sL, sM, bZ, lk, sN, ll, sO, lm, sP, ln, sQ, lo int32
	var sR, lp, sS, lq, sT, lr, sU, ls, f7, U, sV, lt, ax, sW, b0, dl int32
	var sX, bC, sY, dm, sZ, s0, s1, dn, lu, lv, lw, lx, s2, ly, lz, lA int32
	var b1, bD, A, s3, s4, do, s5, s6, s7, lB, s8, s9, ta, b2, lC, tb int32
	var lD, tc, lE, td, lF, te, lG, tf, lH, tg, lI, th, lJ, ti, lK, f8 int32
	var V, tj, lL, b3, b4, tk, bE, tl, dp, tm, tn, to, dq, lM, lN, lO int32
	var lP, tp, lQ, dr, tq, lR, lS, H, lT, lU, tr, ay, ds, dt, lV, f9 int32
	var ts, du, bF, ga, tt, dv, tu, bh, gb, lW, tv, lX, gc, tw, tx, ty int32
	var tz, gd, tA, lY, ge, dw, lZ, gf, tB, bi, l4, l5, tC, tD, dx, tE int32
	var tF, l6, l7, l8, tG, tH, l9, tI, tJ, ma, mb, tK, dy, mc, tL, tM int32
	var tN, md, b5, me, mf, az, tO, W, tP, tQ, bG, mg, dz, gg, bH, gh int32
	var tR, dA, tS, bj, gi, mh, tT, mi, gj, tU, tV, tW, tX, tY, mj, mk int32
	var tZ, ml, t0, b6, t1, t2, mm, t3, X, gk, t4, t5, t6, t7, gl, t8 int32
	var t9, mn, dB, ua, ub, uc, ud, bI, mo, mp, ue, uf, ug, uh, dC, mq int32
	var ui, mr, G, uj, bJ, dD, ms, dE, uk, ul, dF, um, mt, mu, un, mv int32
	var bK, uo, dG, dH, up, bk, gm, mw, gn, mx, uq, my, gp, gq, ur, us int32
	var ut, uu, uv, dI, mz, uw, gr, ux, dJ, uy, mA, mB, uz, uA, mC, mD int32
	var gs, mE, uB, mF, mG, mH, mI, gt, mJ, dK, uC, uD, mK, mL, mM, uE int32
	var mN, gu, mO, uF, Y, uG, gv, b7, gw, mP, gx, gy, dL, gz, uH, mQ int32
	var gA, gB, mR, uI, mS, mT, uJ, uK, mU, mV, uL, gC, mW, gD, mX, mY int32
	var mZ, bl, m0, uM, uN, dM, uO, uP, m1, m2, m3, uQ, m4, m5, m6, uR int32
	var dN, uS, uT, m7, m8, uU, gE, m9, gF, na, nb, nc, bm, nd, uV, uW int32
	var dO, uX, uY, ne, nf, ng, uZ, u0, nh, ni, u1, gG, nj, gH, nk, nl int32
	var nm, bn, nn, u2, u3, dP, u4, u5, no, np, nq, u6, nr, ns, gI, nt int32
	var u7, gJ, nu, nv, nw, bo, nx, u8, u9, dQ, va, vb, ny, nz, nA, vc int32
	var nB, nC, gK, gL, L, nD, nE, gM, nF, dR, vd, ve, nG, nH, nI, vf int32
	var Z int32
	var vg, vh, vi, vj, vk, vl, b8, b9, e, f, g, h, i, j, k, af int64
	var aA, ag, dS, nJ, ah, aB, nK, ai, aC, aa, aj, dT, aD, dU, nL, ak int64
	var aE, nM, al, aF, ab, aG, am, aH, an, aI, ac, aJ, ao, aK, ap, aL int64
	var ad, aM, vm, vn, nN, vo, vp, vq, vr, vs, vt, bp, vu, vv, vw, vx int64
	var vy, vz, vA, vB, vC, vD, vE, vF, vG, vH, vI, vJ, vK, vL, vM, vN int64
	var vO, vP, vQ, vR, vS, vT, vU, vV, vW, vX, vY, vZ, v0, v1, v2, v3 int64
	var v4, v5, v6, v7, v8, v9, wa, wb, wc, wd, we, wf, wg, wh, wi, wj int64
	var wk, wl, wm, wn, wo, wp, wq, wr, ws, wt, wu, wv, ww, wx, wy, wz int64
	var wA, wB, wC, wD, wE, wF, wG, wH, wI, wJ, wK, wL, wM, wN, wO, wP int64
	var wQ, wR, wS, wT, wU, wV, wW, wX, wY, wZ, w0, w1, w2, nO, w3, w4 int64
	var w5, w6, w7, w8, w9, xa, xb, xc, xd, xe, xf, xg, xh, xi, xj, xk int64
	var xl, xm, xn, xo, xp, xq, xr, xs, xt, xu, xv, xw, xx, xy, xz, xA int64
	var xB, xC, xD, xE, xF, nP, xG, xH, xI, xJ, nQ, xK, nR, nS, nT, nU int64
	var xL, xM, xN, xO, xP, xQ, xR, xS, xT, xU, xV, xW, xX, xY, xZ, x0 int64
	var x1, nV, nW, nX, nY, x2, x3, x4, x5, nZ, n0, n1, n2, x6, x7, x8 int64
	var x9, ya, yb, yc, yd, ye, yf, yg, n3, yh, yi, yj, yk, yl, ym, yn int64
	var yo, yp, yq, yr, ys, yt, yu, yv, yw, yx, yy, n4, n5, n6, n7, yz int64
	var yA, yB, yC, n8, n9, oa, ob, yD, yE, yF, yG int64
	var yH, yI, yJ, yK, yL, yM float64
	_, _, _, _, _, _, _, _, _, _ = oh, ow, pW, p1, qa, qP, se, sq, tN, tP
	bL = 0
	oc = m.G0
	l = oc - 448
	m.G0 = l
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(bL)
	gN = *(*int32)(unsafe.Add(a, uint32(l2)))
	if gN < bL {
		goto bn
	}
	gO = 3
bo:
	switch gO + -6 {
	case 0:
		goto bp
	case 1:
		goto bq
	default:
	}
	dV = Fn12723(m, 72)
	a = m.M
	if dV != 0 {
		goto br
	}
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = Z + 448
	return
O:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 1073741823 < uint32(bM) {
		goto P
	}
	ce = bM << 2
	if 2147483645 <= uint32(ce) {
		goto P
	}
	if ce != 0 {
		goto bs
	}
	gY = 0
	gZ = 4
bt:
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(l)+188)) = g0
	*(*int32)(unsafe.Add(a, uint32(l)+184)) = gZ
	*(*int32)(unsafe.Add(a, uint32(l)+180)) = gY
	cf = *(*int32)(unsafe.Add(a, _consts[26]))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[27])))
	if cg == g0 {
		goto bu
	}
	ok = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[27]))) = ok
	ol = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[28]))) = ol + -1
	Fn2197(m, cg)
	a = m.M
	aq = cg
bv:
	g2 = 0
	g3 = *(*int32)(unsafe.Add(a, _consts[26]))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3+3836)))
	g5 = g4 + 4
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	d4 = aq + -8
	*(*int32)(unsafe.Add(a, uint32(g6))) = d4
	g7 = aq + -4
	om = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g6 | om&3
	*(*int32)(unsafe.Add(a, uint32(aq+28))) = g2
	*(*int32)(unsafe.Add(a, uint32(aq+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(aq+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(aq+8))) = g2
	g8 = g3 + 3824
	on = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = on + 1
	*(*int32)(unsafe.Add(a, uint32(d4))) = g4
	*(*int32)(unsafe.Add(a, uint32(g5))) = d4
	aO = aq
bw:
	if aO == 0 {
		goto bx
	}
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = 34359738368
	oo = 0
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = oo
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g9 = *(*int32)(unsafe.Add(a, _consts[29]))
	if g9 != 0 {
		d5 = g9
		goto by
	}
	op = Fn8643(m)
	a = m.M
	d5 = op
by:
	oq = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	or = *(*int32)(unsafe.Add(a, uint32(d5)))
	ha = *(*int32)(unsafe.Add(a, _consts[30]))
	if ha != 0 {
		aP = ha
		goto bz
	}
	os = Fn8644(m)
	a = m.M
	aP = os
bz:
	ot = *(*int32)(unsafe.Add(a, uint32(oq)+12))
	ou = m.T0[ot].(func(*base.Module, int32) int32)(m, or)
	a = m.M
	hb = 8
	b8 = *(*int64)(unsafe.Add(a, uint32(aP+hb)))
	b9 = b8 ^ base.I64_extend_i32_u(ou)
	e = 56
	f = 65280
	g = 40
	h = 16711680
	i = 24
	j = 4278190080
	k = 8
	af = -6364136223846793006
	aA = (b9<<(uint(e)%64) | b9&f<<(uint(g)%64) | (b9&h<<(uint(i)%64) | b9&j<<(uint(k)%64)) | (int64(uint64(b8)>>(uint(k)%64))&j | int64(uint64(b8)>>(uint(i)%64))&h | (int64(uint64(b8)>>(uint(g)%64))&f | int64(uint64(b8)>>(uint(e)%64))))) * af
	ag = 3278503208170049880
	dS = aA<<(uint(e)%64) | aA&f<<(uint(g)%64) | (aA&h<<(uint(i)%64) | aA&j<<(uint(k)%64)) | (int64(uint64(aA)>>(uint(k)%64))&j | int64(uint64(aA)>>(uint(i)%64))&h | (int64(uint64(aA)>>(uint(g)%64))&f | int64(uint64(aA)>>(uint(e)%64)))) ^ b9*ag
	nJ = *(*int64)(unsafe.Add(a, uint32(aP)+56))
	ah = dS ^ nJ
	aB = (ah<<(uint(e)%64) | ah&f<<(uint(g)%64) | (ah&h<<(uint(i)%64) | ah&j<<(uint(k)%64)) | (int64(uint64(ah)>>(uint(k)%64))&j | int64(uint64(ah)>>(uint(i)%64))&h | (int64(uint64(ah)>>(uint(g)%64))&f | int64(uint64(ah)>>(uint(e)%64))))) * af
	nK = *(*int64)(unsafe.Add(a, uint32(aP)+32))
	ai = ah*ag ^ (aB<<(uint(e)%64) | aB&f<<(uint(g)%64) | (aB&h<<(uint(i)%64) | aB&j<<(uint(k)%64)) | (int64(uint64(aB)>>(uint(k)%64))&j | int64(uint64(aB)>>(uint(i)%64))&h | (int64(uint64(aB)>>(uint(g)%64))&f | int64(uint64(aB)>>(uint(e)%64))))) ^ nK
	aC = (ai<<(uint(e)%64) | ai&f<<(uint(g)%64) | (ai&h<<(uint(i)%64) | ai&j<<(uint(k)%64)) | (int64(uint64(ai)>>(uint(k)%64))&j | int64(uint64(ai)>>(uint(i)%64))&h | (int64(uint64(ai)>>(uint(g)%64))&f | int64(uint64(ai)>>(uint(e)%64))))) * af
	aa = aC<<(uint(e)%64) | aC&f<<(uint(g)%64) | (aC&h<<(uint(i)%64) | aC&j<<(uint(k)%64)) | (int64(uint64(aC)>>(uint(k)%64))&j | int64(uint64(aC)>>(uint(i)%64))&h | (int64(uint64(aC)>>(uint(g)%64))&f | int64(uint64(aC)>>(uint(e)%64)))) ^ ai*ag
	aj = *(*int64)(unsafe.Add(a, uint32(aP)))
	dT = aj ^ -1
	aD = (aa<<(uint(e)%64) | aa&f<<(uint(g)%64) | (aa&h<<(uint(i)%64) | aa&j<<(uint(k)%64)) | (int64(uint64(aa)>>(uint(k)%64))&j | int64(uint64(aa)>>(uint(i)%64))&h | (int64(uint64(aa)>>(uint(g)%64))&f | int64(uint64(aa)>>(uint(e)%64))))) * dT
	dU = aj<<(uint(e)%64) | aj&f<<(uint(g)%64) | (aj&h<<(uint(i)%64) | aj&j<<(uint(k)%64)) | (int64(uint64(aj)>>(uint(k)%64))&j | int64(uint64(aj)>>(uint(i)%64))&h | (int64(uint64(aj)>>(uint(g)%64))&f | int64(uint64(aj)>>(uint(e)%64))))
	*(*int64)(unsafe.Add(a, uint32(l)+368)) = base.I64_rotl(aD<<(uint(e)%64)|aD&f<<(uint(g)%64)|(aD&h<<(uint(i)%64)|aD&j<<(uint(k)%64))|(int64(uint64(aD)>>(uint(k)%64))&j|int64(uint64(aD)>>(uint(i)%64))&h|(int64(uint64(aD)>>(uint(g)%64))&f|int64(uint64(aD)>>(uint(e)%64))))^aa*dU, aa)
	nL = *(*int64)(unsafe.Add(a, uint32(aP)+48))
	ak = dS ^ nL
	aE = (ak<<(uint(e)%64) | ak&f<<(uint(g)%64) | (ak&h<<(uint(i)%64) | ak&j<<(uint(k)%64)) | (int64(uint64(ak)>>(uint(k)%64))&j | int64(uint64(ak)>>(uint(i)%64))&h | (int64(uint64(ak)>>(uint(g)%64))&f | int64(uint64(ak)>>(uint(e)%64))))) * af
	nM = *(*int64)(unsafe.Add(a, uint32(aP)+40))
	al = ak*ag ^ (aE<<(uint(e)%64) | aE&f<<(uint(g)%64) | (aE&h<<(uint(i)%64) | aE&j<<(uint(k)%64)) | (int64(uint64(aE)>>(uint(k)%64))&j | int64(uint64(aE)>>(uint(i)%64))&h | (int64(uint64(aE)>>(uint(g)%64))&f | int64(uint64(aE)>>(uint(e)%64))))) ^ nM
	aF = (al<<(uint(e)%64) | al&f<<(uint(g)%64) | (al&h<<(uint(i)%64) | al&j<<(uint(k)%64)) | (int64(uint64(al)>>(uint(k)%64))&j | int64(uint64(al)>>(uint(i)%64))&h | (int64(uint64(al)>>(uint(g)%64))&f | int64(uint64(al)>>(uint(e)%64))))) * af
	ab = aF<<(uint(e)%64) | aF&f<<(uint(g)%64) | (aF&h<<(uint(i)%64) | aF&j<<(uint(k)%64)) | (int64(uint64(aF)>>(uint(k)%64))&j | int64(uint64(aF)>>(uint(i)%64))&h | (int64(uint64(aF)>>(uint(g)%64))&f | int64(uint64(aF)>>(uint(e)%64)))) ^ al*ag
	aG = (ab<<(uint(e)%64) | ab&f<<(uint(g)%64) | (ab&h<<(uint(i)%64) | ab&j<<(uint(k)%64)) | (int64(uint64(ab)>>(uint(k)%64))&j | int64(uint64(ab)>>(uint(i)%64))&h | (int64(uint64(ab)>>(uint(g)%64))&f | int64(uint64(ab)>>(uint(e)%64))))) * dT
	*(*int64)(unsafe.Add(a, uint32(l)+360)) = base.I64_rotl(aG<<(uint(e)%64)|aG&f<<(uint(g)%64)|(aG&h<<(uint(i)%64)|aG&j<<(uint(k)%64))|(int64(uint64(aG)>>(uint(k)%64))&j|int64(uint64(aG)>>(uint(i)%64))&h|(int64(uint64(aG)>>(uint(g)%64))&f|int64(uint64(aG)>>(uint(e)%64))))^ab*dU, ab)
	am = dS ^ nM
	aH = (am<<(uint(e)%64) | am&f<<(uint(g)%64) | (am&h<<(uint(i)%64) | am&j<<(uint(k)%64)) | (int64(uint64(am)>>(uint(k)%64))&j | int64(uint64(am)>>(uint(i)%64))&h | (int64(uint64(am)>>(uint(g)%64))&f | int64(uint64(am)>>(uint(e)%64))))) * af
	an = nJ ^ (am*ag ^ (aH<<(uint(e)%64) | aH&f<<(uint(g)%64) | (aH&h<<(uint(i)%64) | aH&j<<(uint(k)%64)) | (int64(uint64(aH)>>(uint(k)%64))&j | int64(uint64(aH)>>(uint(i)%64))&h | (int64(uint64(aH)>>(uint(g)%64))&f | int64(uint64(aH)>>(uint(e)%64))))))
	aI = (an<<(uint(e)%64) | an&f<<(uint(g)%64) | (an&h<<(uint(i)%64) | an&j<<(uint(k)%64)) | (int64(uint64(an)>>(uint(k)%64))&j | int64(uint64(an)>>(uint(i)%64))&h | (int64(uint64(an)>>(uint(g)%64))&f | int64(uint64(an)>>(uint(e)%64))))) * af
	ac = aI<<(uint(e)%64) | aI&f<<(uint(g)%64) | (aI&h<<(uint(i)%64) | aI&j<<(uint(k)%64)) | (int64(uint64(aI)>>(uint(k)%64))&j | int64(uint64(aI)>>(uint(i)%64))&h | (int64(uint64(aI)>>(uint(g)%64))&f | int64(uint64(aI)>>(uint(e)%64)))) ^ an*ag
	aJ = (ac<<(uint(e)%64) | ac&f<<(uint(g)%64) | (ac&h<<(uint(i)%64) | ac&j<<(uint(k)%64)) | (int64(uint64(ac)>>(uint(k)%64))&j | int64(uint64(ac)>>(uint(i)%64))&h | (int64(uint64(ac)>>(uint(g)%64))&f | int64(uint64(ac)>>(uint(e)%64))))) * dT
	*(*int64)(unsafe.Add(a, uint32(l)+352)) = base.I64_rotl(aJ<<(uint(e)%64)|aJ&f<<(uint(g)%64)|(aJ&h<<(uint(i)%64)|aJ&j<<(uint(k)%64))|(int64(uint64(aJ)>>(uint(k)%64))&j|int64(uint64(aJ)>>(uint(i)%64))&h|(int64(uint64(aJ)>>(uint(g)%64))&f|int64(uint64(aJ)>>(uint(e)%64))))^ac*dU, ac)
	ao = dS ^ nK
	aK = (ao<<(uint(e)%64) | ao&f<<(uint(g)%64) | (ao&h<<(uint(i)%64) | ao&j<<(uint(k)%64)) | (int64(uint64(ao)>>(uint(k)%64))&j | int64(uint64(ao)>>(uint(i)%64))&h | (int64(uint64(ao)>>(uint(g)%64))&f | int64(uint64(ao)>>(uint(e)%64))))) * af
	ap = nL ^ (ao*ag ^ (aK<<(uint(e)%64) | aK&f<<(uint(g)%64) | (aK&h<<(uint(i)%64) | aK&j<<(uint(k)%64)) | (int64(uint64(aK)>>(uint(k)%64))&j | int64(uint64(aK)>>(uint(i)%64))&h | (int64(uint64(aK)>>(uint(g)%64))&f | int64(uint64(aK)>>(uint(e)%64))))))
	aL = (ap<<(uint(e)%64) | ap&f<<(uint(g)%64) | (ap&h<<(uint(i)%64) | ap&j<<(uint(k)%64)) | (int64(uint64(ap)>>(uint(k)%64))&j | int64(uint64(ap)>>(uint(i)%64))&h | (int64(uint64(ap)>>(uint(g)%64))&f | int64(uint64(ap)>>(uint(e)%64))))) * af
	ad = aL<<(uint(e)%64) | aL&f<<(uint(g)%64) | (aL&h<<(uint(i)%64) | aL&j<<(uint(k)%64)) | (int64(uint64(aL)>>(uint(k)%64))&j | int64(uint64(aL)>>(uint(i)%64))&h | (int64(uint64(aL)>>(uint(g)%64))&f | int64(uint64(aL)>>(uint(e)%64)))) ^ ap*ag
	aM = (ad<<(uint(e)%64) | ad&f<<(uint(g)%64) | (ad&h<<(uint(i)%64) | ad&j<<(uint(k)%64)) | (int64(uint64(ad)>>(uint(k)%64))&j | int64(uint64(ad)>>(uint(i)%64))&h | (int64(uint64(ad)>>(uint(g)%64))&f | int64(uint64(ad)>>(uint(e)%64))))) * dT
	*(*int64)(unsafe.Add(a, uint32(l)+344)) = base.I64_rotl(aM<<(uint(e)%64)|aM&f<<(uint(g)%64)|(aM&h<<(uint(i)%64)|aM&j<<(uint(k)%64))|(int64(uint64(aM)>>(uint(k)%64))&j|int64(uint64(aM)>>(uint(i)%64))&h|(int64(uint64(aM)>>(uint(g)%64))&f|int64(uint64(aM)>>(uint(e)%64))))^ad*dU, ad)
	bq = l + 328
	ov = m.G0
	bN = ov - 16
	m.G0 = bN
	if ar != 0 {
		goto bA
	}
	ow = 0
	vm = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(bq)+8)) = vm
	vn = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(bq))) = vn
bB:
	m.G0 = bN + 16
	vo = *(*int64)(unsafe.Add(a, uint32(l)+368))
	*(*int64)(unsafe.Add(a, uint32(l)+64)) = vo
	vp = *(*int64)(unsafe.Add(a, uint32(l)+360))
	*(*int64)(unsafe.Add(a, uint32(l)+56)) = vp
	vq = *(*int64)(unsafe.Add(a, uint32(l)+352))
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = vq
	vr = *(*int64)(unsafe.Add(a, uint32(l)+344))
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = vr
	vs = *(*int64)(unsafe.Add(a, uint32(l)+336))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = vs
	vt = *(*int64)(unsafe.Add(a, uint32(l)+328))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = vt
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+18)))
	if hl == 2 {
		goto bC
	}
	d7 = hl
bD:
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+17)))
	if hm == 2 {
		goto bE
	}
	d8 = hm
bF:
	if d8&3 == 2 {
		goto Q
	}
	hn = 1
	if d8&hn != 0 {
		goto Q
	}
	if d7&1 != 0 {
		ck = hn
		goto R
	}
	ci = Fn12723(m, 8)
	a = m.M
	if ci == 0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = 73
	*(*int32)(unsafe.Add(a, uint32(ci))) = 19593827
	d9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(d9)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578088
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ci
	ho = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ho
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(d9)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ho
	ea = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if ea == d9 {
		goto bH
	}
	hp = ea << 3
	if hp+ea != -17 {
		oD = *(*int32)(unsafe.Add(a, uint32(l)+24))
		Fn12726(m, oD-hp+-8)
		a = m.M
	}
bH:
	eb = l + 12
	hq = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(eb)+8))
	if hr == 0 {
		goto bI
	}
	hs = hr
	aR = hq
bJ:
	Fn9357(m, aR+16)
	a = m.M
	ht = aR + 56
	oE = *(*int32)(unsafe.Add(a, uint32(ht)))
	if oE == -1 {
		goto bK
	}
	Fn9358(m, ht)
	a = m.M
bK:
	oF = *(*int32)(unsafe.Add(a, uint32(aR)))
	if oF != -1 {
		goto bL
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	oG = 0
	oH = *(*int32)(unsafe.Add(a, _consts[0]))
	if oG < oH {
		goto bM
	}
	Fn8601(m, cj)
	a = m.M
s:
	hw = hs + -1
	if hw != 0 {
		hs = hw
		aR = aR + 72
		goto bJ
	}
bI:
	oI = *(*int32)(unsafe.Add(a, uint32(eb)))
	if oI == 0 {
		goto bN
	}
	Fn12725(m, hq)
	a = m.M
bN:
	hx = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hx {
		L = l
		goto n
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hy
	if hy == 0 {
		gK = l
		gL = aO
		goto D
	}
	L = l
n:
	nD = *(*int32)(unsafe.Add(a, uint32(L)+184))
	nE = *(*int32)(unsafe.Add(a, uint32(L)+188))
	if nE == 0 {
		goto bO
	}
	gM = nD
	nF = nE
bP:
	dR = *(*int32)(unsafe.Add(a, uint32(gM)))
	vd = 0
	ve = *(*int32)(unsafe.Add(a, _consts[0]))
	if vd < ve {
		goto bQ
	}
	Fn8601(m, dR)
	a = m.M
E:
	nI = nF + -1
	if nI != 0 {
		gM = gM + 4
		nF = nI
		goto bP
	}
bO:
	vf = *(*int32)(unsafe.Add(a, uint32(L)+180))
	if vf == 0 {
		Z = L
		goto a
	}
	Fn12726(m, nD)
	a = m.M
	Z = L
	goto a
bp:
	gW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	oi = *(*int32)(unsafe.Add(a, uint32(gW)+16))
	oj = *(*int32)(unsafe.Add(a, uint32(gW)+12))
	d2 = oj
	d3 = 0
	cd = oi
	goto O
br:
	q = l + 256
	gP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if gP < 0 {
		goto bR
	}
	gQ = 3
bS:
	switch gQ {
	default:
	case 1:
		goto bT
	case 2:
		goto bU
	case 3:
		goto bV
	case 4:
		goto bW
	case 5:
		goto bX
	case 6:
		goto bY
	case 7:
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = -2147483648
g:
	gV = l + 328
	Fn10560(m, gV, l+256)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+384)) = -1
	oh = 0
	vh = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(l)+344)) = vh
	vi = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(l)+352)) = vi
	vj = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(l)+360)) = vj
	vk = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(l)+368)) = vk
	vl = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(l)+376)) = vl
	base.MemoryCopy(m, dV, gV, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dV
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	Z = l
	goto a
bq:
	d2 = bL
	d3 = l2 + 4
	cd = bL
	goto O
bn:
	gO = gN ^ -2147483648
	goto bo
b0:
	*(*int32)(unsafe.Add(a, uint32(q))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = d0
	goto g
S:
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	Fn8633(m, 1, aN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	Fn8633(m, 4, cb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	d1 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = gU + 1
	if gU < 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = d1
	goto g
bY:
	d0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = gT + 1
	if 0 <= gT {
		goto b0
	}
	goto S
bX:
	gR = -1
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	gS = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	og = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if og != gR {
		goto b3
	}
	dY = gS
	dZ = gR
T:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = dY
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = dZ
	*(*int32)(unsafe.Add(a, uint32(q))) = -2147483643
	goto g
bW:
	*(*int32)(unsafe.Add(a, uint32(q))) = -2147483644
	yH = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(q)+8)) = yH
	goto g
bV:
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	ca = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ca != 0 {
		goto b4
	}
	dW = 4
U:
	*(*uint8)(unsafe.Add(a, uint32(q)+12)) = uint8(oe)
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ca
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = dW
	*(*int32)(unsafe.Add(a, uint32(q))) = ca
	goto g
bU:
	*(*int32)(unsafe.Add(a, uint32(q))) = -2147483646
	vg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = vg
	goto g
bT:
	*(*int32)(unsafe.Add(a, uint32(q))) = -2147483647
	od = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(od)
	goto g
bR:
	gQ = gP ^ -2147483648
	goto bS
b4:
	of = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cb = ca << 2
	cc = Fn12722(m, cb)
	a = m.M
	if cc == 0 {
		goto b2
	}
	if cb == 0 {
		dW = cc
		goto U
	}
	base.MemoryCopy(m, cc, of, cb)
	dW = cc
	goto U
b3:
	if aN == 0 {
		dY = 1
		dZ = 0
		goto T
	}
	dX = Fn12722(m, aN)
	a = m.M
	if dX == 0 {
		goto b1
	}
	if aN == 0 {
		goto b5
	}
	base.MemoryCopy(m, dX, gS, aN)
b5:
	dY = dX
	dZ = aN
	goto T
b6:
	Fn8570(m, dB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn2144(m, gL)
	a = m.M
	L = gK
	goto n
o:
	sz = 0
	di = *(*int32)(unsafe.Add(a, _consts[26]))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[27])))
	if dj == sz {
		goto b7
	}
	sA = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[27]))) = sA
	sB = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[28]))) = sB + -1
	Fn2197(m, dj)
	a = m.M
	aw = dj
b8:
	k9 = 0
	la = *(*int32)(unsafe.Add(a, _consts[26]))
	lb = *(*int32)(unsafe.Add(a, uint32(la+3836)))
	lc = lb + 4
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	f6 = aw + -8
	*(*int32)(unsafe.Add(a, uint32(ld))) = f6
	le = aw + -4
	sC = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(le))) = ld | sC&3
	*(*int32)(unsafe.Add(a, uint32(aw+28))) = k9
	*(*int32)(unsafe.Add(a, uint32(aw+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(aw+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(aw+8))) = k9
	lf = la + 3824
	sD = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = sD + 1
	*(*int32)(unsafe.Add(a, uint32(f6))) = lb
	*(*int32)(unsafe.Add(a, uint32(lc))) = f6
	w = aw
b9:
	if w == 0 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	if ft == 0 {
		goto p
	}
	lg = *(*int32)(unsafe.Add(a, uint32(ft)))
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+16))
	sE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(lh) <= uint32(sE) {
		goto p
	}
	dk = lh << 5
	bW = *(*int32)(unsafe.Add(a, uint32(lg)+12))
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+24)))
	if sF&1 == 0 {
		goto cb
	}
	bX = bW + 16
	li = dk
cc:
	bY = *(*int32)(unsafe.Add(a, uint32(bX+-12)))
	bg = *(*int32)(unsafe.Add(a, uint32(bX+-8)))
	sG = Fn10344(m, b+24, bY, bg)
	a = m.M
	if sG != 0 {
		goto V
	}
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+16)))
	if sH == 0 {
		goto cd
	}
	if -1 < bg {
		goto ce
	}
	sI = 0
	sJ = *(*int32)(unsafe.Add(a, _consts[38]))
	Fn4116(m, sJ, 16907809)
	a = m.M
	bZ = sI
F:
	if bZ != 0 {
		ax = bZ
		goto W
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	if a7 == 0 {
		E = a6
		goto cg
	}
	E = a6 + a7<<4
cg:
	u = b + 256
	kK = *(*int32)(unsafe.Add(a, uint32(E)))
	if kK < 0 {
		goto ch
	}
	kL = 3
ci:
	switch kL {
	default:
	case 1:
		goto cj
	case 2:
		goto ck
	case 3:
		goto cl
	case 4:
		goto cm
	case 5:
		goto cn
	case 6:
		goto co
	case 7:
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = -2147483648
h:
	Fn10560(m, b+120, b+256)
	a = m.M
	c9 = Fn12723(m, 48)
	a = m.M
	if c9 == 0 {
		goto X
	}
	kQ = a6 + cY<<4
	*(*int32)(unsafe.Add(a, uint32(c9))) = 2
	*(*int64)(unsafe.Add(a, uint32(c9)+8)) = base.I64_extend_i32_u(a7)
	R = b + 344
	se = 0
	w9 = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(R))) = w9
	xa = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = xa
	xb = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = xb
	xc = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = xc
	xd = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(R)+32)) = xd
	xe = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = xe
	xf = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = xf
	da = *(*int32)(unsafe.Add(a, uint32(b)+20))
	sf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if da != sf {
		goto Y
	}
	db = b + 12
	sg = m.G0
	bd = sg - 16
	m.G0 = bd
	fS = 4
	kR = *(*int32)(unsafe.Add(a, uint32(db)))
	sh = *(*int32)(unsafe.Add(a, uint32(db)+4))
	kS = kR << 1
	if uint32(fS) < uint32(kS) {
		goto cq
	}
	fT = fS
cr:
	Fn8635(m, bd+fS, kR, sh, fT, 8, 72)
	a = m.M
	si = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if si != 1 {
		goto cs
	}
	sj = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	sk = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	Fn8633(m, sj, sk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fK = *(*int32)(unsafe.Add(a, uint32(K)+28))
	if fK == 0 {
		goto ct
	}
	kA = fK << 3
	if kA+fK != -17 {
		r4 = *(*int32)(unsafe.Add(a, uint32(K)+24))
		Fn12726(m, r4-kA+-8)
		a = m.M
	}
ct:
	fL = K + 12
	kB = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	kC = *(*int32)(unsafe.Add(a, uint32(fL)+8))
	if kC == 0 {
		goto cu
	}
	kD = kC
	bb = kB
cv:
	Fn9357(m, bb+16)
	a = m.M
	kE = bb + 56
	r5 = *(*int32)(unsafe.Add(a, uint32(kE)))
	if r5 == -1 {
		goto cw
	}
	Fn9358(m, kE)
	a = m.M
cw:
	r6 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if r6 != -1 {
		goto cx
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(bb+4)))
	r7 = 0
	r8 = *(*int32)(unsafe.Add(a, _consts[0]))
	if r7 < r8 {
		goto cy
	}
	Fn8601(m, c5)
	a = m.M
t:
	kH = kD + -1
	if kH != 0 {
		kD = kH
		bb = bb + 72
		goto cv
	}
cu:
	r9 = *(*int32)(unsafe.Add(a, uint32(fL)))
	if r9 == 0 {
		goto cz
	}
	Fn12725(m, kB)
	a = m.M
cz:
	kI = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < kI {
		L = K
		goto n
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = kJ
	if kJ == 0 {
		gK = K
		gL = av
		goto D
	}
	L = K
	goto n
Z:
	if a6 == 0 {
		goto o
	}
	if uint32(cY) <= uint32(a7) {
		goto o
	}
	kd = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	if kd == 0 {
		goto cf
	}
	ke = a6 + cY<<4
	cZ = b + 384
	bT = a6
	fu = 0
	bU = a7
cA:
	if bU != 0 {
		goto cB
	}
	if bT == ke {
		goto o
	}
	fv = bT
	fw = fu
cC:
	Fn10249(m, b+120, kd+8, fv, bB)
	a = m.M
	kf = 1
	rC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	switch rC + kf {
	case 0:
		goto cD
	case 1:
		goto cE
	default:
	}
	w3 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = w3
	w4 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = w4
	w5 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = w5
	w6 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = w6
	w7 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(d))) = w7
	K = b
	av = z
	goto q
r:
	cX = *(*int32)(unsafe.Add(a, uint32(N)+24))
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = iF
	if cX == 0 {
		K = c
		av = O
		goto q
	}
	kb = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < kb {
		K = c
		av = O
		goto q
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = kc
	if kc != 0 {
		K = c
		av = O
		goto q
	}
	Fn2144(m, cX)
	a = m.M
	K = c
	av = O
	goto q
P:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	Fn8571(m, 4, ce)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	gX = Fn12723(m, ce)
	a = m.M
	if gX == 0 {
		goto cF
	}
	gY = bM
	gZ = gX
	goto bt
bx:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	g1 = Fn4220(m, 20190240)
	a = m.M
	if g1 != 0 {
		aq = g1
		goto bv
	}
	Fn1777(m, 20193444)
	a = m.M
	aO = 0
	goto bw
bA:
	if uint32(ar) < 15 {
		goto cG
	}
	if 536870911 < uint32(ar) {
		goto cH
	}
	ox = base.I32_div_u_s(ar<<3, int32(7))
	br = int32(1) << (uint(32-base.I32_clz(ox+-1)) % 32)
cI:
	nN = base.I64_extend_i32_u(hb) * base.I64_extend_i32_u(br)
	if base.I32_wrap_i64(int64(uint64(nN)>>32)) != 0 {
		goto u
	}
	hf = base.I32_wrap_i64(nN)
	if 4294967288 < uint32(hf) {
		goto u
	}
	ch = br + 8
	hg = (hf + 7) & -8
	aQ = ch + hg
	if uint32(aQ) < uint32(ch) {
		goto u
	}
	if 2147483640 < uint32(aQ) {
		goto u
	}
	if aQ != 0 {
		goto cJ
	}
	hh = 8
cK:
	hi = hh + hg
	if ch == 0 {
		goto cL
	}
	base.MemoryFill(m, hi, int32(255), ch)
cL:
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = 0
	hj = br + -1
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = hj
	*(*int32)(unsafe.Add(a, uint32(bq))) = hi
	if uint32(br) < 9 {
		goto cM
	}
	hk = int32(uint32(br)>>3) * 7
cN:
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = hk
	goto bB
u:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	hc = 4
	hd = 8
	if uint32(ar) < uint32(hc) {
		goto cO
	}
	he = ar&hd + hd
cP:
	br = he
	goto cI
cO:
	he = hc
	goto cP
cJ:
	if 7 < uint32(aQ) {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = 0
	oy = Fn12730(m, bN+12, 8, aQ)
	a = m.M
	if oy != 0 {
		goto cR
	}
	oz = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	d6 = oz
cS:
	if d6 != 0 {
		hh = d6
		goto cK
	}
cR:
	Fn8571(m, 8, aQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	oA = Fn12722(m, aQ)
	a = m.M
	d6 = oA
	goto cS
cM:
	hk = hj
	goto cN
bC:
	d7 = oB
	goto bD
bG:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if ar == 0 {
		d = l0
		a5 = l1
		bB = l3
		b = l
		a6 = d2
		ft = d3
		cY = cd
		a7 = bM
		z = aO
		goto Z
	}
	hA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hB = 1
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	n = l0
	oJ = l1
	p = l2
	N = l3
	c = l
	ec = d2
	cl = d3
	oK = cd
	oL = bM
	O = aO
	bp = 0
	vu = base.I64_extend_i32_u(cd)
	hD = ck
	o = hA
	oM = hA + ar*80
	hE = ck & hB
	oN = hC
	oO = base.B2i32(uint32(hB) < uint32(ck)) & hC
	B = l + 344
	bs = l + 384
	y = l + 336
	bO = bL
cT:
	hF = 0
	if ec == hF {
		cm = hF
		goto aa
	}
	hG = 0
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(o)+76)))
	if oP == hG {
		cm = hG
		goto aa
	}
	if uint64(bp) < uint64(vu) {
		goto cU
	}
	hH = 0
cV:
	cm = hH
aa:
	bP = 0
	if cl == bP {
		aT = bP
		x = bO
		goto v
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if oQ == 2 {
		aT = bP
		x = bO
		goto v
	}
	ed = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if uint32(ed) < 2 {
		goto cW
	}
	hI = o + 32
	hJ = 0
	hK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hL = base.B2i32(hE == hJ) & base.B2i32(hK != hJ)
	if uint32(hD) < 2 {
		I = hI
		bQ = hL
		goto w
	}
	oR = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ee = hK
	cn = hI
	co = hL
	ef = oR
cX:
	if ee == 0 {
		I = cn
		bQ = co
		goto w
	}
	hP = *(*int32)(unsafe.Add(a, uint32(cl)))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+16))
	if hQ == 0 {
		I = cn
		bQ = co
		goto w
	}
	oS = *(*int32)(unsafe.Add(a, uint32(hP)+12))
	aS = ef
cY:
	hR = aS + 24
	hS = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	eg = hQ << 5
cZ:
	eh = oS + eg
	oT = *(*int32)(unsafe.Add(a, uint32(eh+-24)))
	if oT != cp {
		goto c0
	}
	oU = *(*int32)(unsafe.Add(a, uint32(eh+-28)))
	ei = 0
	if cp == ei {
		el = ei
		goto ab
	}
	ej = oU
	ek = hS
	hT = cp
c1:
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	if hU != hV {
		goto c2
	}
	hW = 1
	hX = hT + -1
	if hX != 0 {
		ej = ej + hW
		ek = ek + hW
		hT = hX
		goto c1
	}
	el = ei
ab:
	if el == 0 {
		goto c3
	}
c0:
	hY = eg + -32
	if hY != 0 {
		eg = hY
		goto cZ
	}
i:
	if hR != ef+ee*24 {
		aS = hR
		goto cY
	}
	I = cn
	bQ = co
w:
	if bQ != 0 {
		aT = bP
		x = bO
		goto v
	}
	ig = c + 328
	ih = *(*int32)(unsafe.Add(a, uint32(cl)))
	o4 = *(*int32)(unsafe.Add(a, uint32(ih+12)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih+16)))
	eu = 0
	if ii == eu {
		J = eu
		goto b
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ij = *(*int32)(unsafe.Add(a, uint32(I)+20))
	ev = ii << 5
c4:
	ew = o4 + ev
	o6 = *(*int32)(unsafe.Add(a, uint32(ew+-24)))
	if o6 != ij {
		goto c5
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(ew+-28)))
	o8 = Fn12675(m, o7, o5, ij)
	a = m.M
	if o8 == 0 {
		goto c6
	}
c5:
	ik = ev + -32
	if ik != 0 {
		ev = ik
		goto c4
	}
	J = eu
b:
	*(*int32)(unsafe.Add(a, uint32(ig))) = -1
	*(*int32)(unsafe.Add(a, uint32(ig)+4)) = J
	eA = *(*int32)(unsafe.Add(a, uint32(c)+332))
	ix = *(*int32)(unsafe.Add(a, uint32(c)+328))
	if ix != -1 {
		goto c7
	}
	if eA == 0 {
		aT = bP
		x = bO
		goto v
	}
	pj = *(*int32)(unsafe.Add(a, uint32(I+20)))
	pk = *(*int32)(unsafe.Add(a, uint32(I+16)))
	iz = pj
	iA = I
	iB = pk
	iC = eA
c8:
	Fn10336(m, c+24, iB, iz)
	a = m.M
	aT = iA
	x = iC
v:
	eB = *(*int32)(unsafe.Add(a, uint32(o)+56))
	iD = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741824 <= iD {
		iE = eB
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = iD + 1
	pn = *(*int32)(unsafe.Add(a, uint32(o)+56))
	iE = pn
c9:
	iF = *(*int32)(unsafe.Add(a, uint32(N)+24))
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = iE
	if cm == 0 {
		goto da
	}
	if aT != 0 {
		goto db
	}
	po = *(*int32)(unsafe.Add(a, uint32(o)+68))
	Fn10249(m, c+120, po+8, cm, N)
	a = m.M
	pp = *(*int32)(unsafe.Add(a, uint32(c)+120))
	switch pp + 1 {
	case 0:
		goto dc
	case 1:
		goto dd
	default:
	}
	wR = *(*int64)(unsafe.Add(a, uint32(c)+152))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = wR
	wS = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = wS
	wT = *(*int64)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = wT
	wU = *(*int64)(unsafe.Add(a, uint32(c)+128))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = wU
	wV = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(n))) = wV
	goto r
Q:
	if d7&1 != 0 {
		goto de
	}
	hz = 2
df:
	ck = hz
	goto R
bE:
	d8 = oC
	goto bF
bL:
	Fn9645(m, aR)
	a = m.M
	goto s
bM:
	hu = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < hu {
		goto s
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = hv
	if hv != 0 {
		goto s
	}
	Fn2144(m, cj)
	a = m.M
	goto s
de:
	hz = 3
	goto df
cU:
	hH = ec + base.I32_wrap_i64(bp)<<4
	goto cV
ac:
	iz = cp
	iA = aS
	iB = hS
	iC = iy
	goto c8
cW:
	hM = o + 32
	hN = 0
	hO = base.B2i32(hE == hN) & base.B2i32(ed != hN)
	if uint32(hD) < 2 {
		I = hM
		bQ = hO
		goto w
	}
	ee = ed
	cn = hM
	co = hO
	ef = o + 4
	goto cX
c3:
	hZ = eh + -16
	h0 = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if h0 == 0 {
		iy = hZ
		goto ac
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	em = hZ
	as = h1
dg:
	bt = *(*int32)(unsafe.Add(a, uint32(em+4)))
	h2 = *(*int32)(unsafe.Add(a, uint32(em)))
	if h2 < 0 {
		goto dh
	}
	h3 = 3
di:
	switch h3 + -6 {
	case 0:
		goto dj
	case 1:
		goto dk
	default:
		goto i
	}
c2:
	el = hU - hV
	goto ab
G:
	ie = as + 16
	if ie == h1+h0<<4 {
		iy = cq
		goto ac
	}
	em = cq
	as = ie
	goto dg
dl:
	id = *(*int32)(unsafe.Add(a, uint32(as)+4))
	o2 = *(*int32)(unsafe.Add(a, uint32(bt)+16))
	if uint32(o2) <= uint32(id) {
		goto i
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	cq = o3 + id<<4
	goto G
dm:
	ib = *(*int32)(unsafe.Add(a, uint32(as)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(bt)+16))
	if uint32(ic) <= uint32(ib+-1) {
		goto i
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	cq = o1 + (ic-ib)<<4
	goto G
dk:
	oW = *(*int32)(unsafe.Add(a, uint32(as)))
	if oW != 0 {
		goto i
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bt)+16))
	if h4 == 0 {
		goto i
	}
	oX = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	oY = *(*int32)(unsafe.Add(a, uint32(as)+8))
	en = *(*int32)(unsafe.Add(a, uint32(as)+12))
	eo = h4 << 5
dn:
	ep = oX + eo
	oZ = *(*int32)(unsafe.Add(a, uint32(ep+-24)))
	if oZ != en {
		goto do
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(ep+-28)))
	eq = 0
	if en == eq {
		et = eq
		goto ad
	}
	er = o0
	es = oY
	h5 = en
dp:
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	if h6 != h7 {
		goto dq
	}
	h8 = 1
	h9 = h5 + -1
	if h9 != 0 {
		er = er + h8
		es = es + h8
		h5 = h9
		goto dp
	}
	et = eq
ad:
	if et == 0 {
		goto dr
	}
do:
	ia = eo + -32
	if ia != 0 {
		eo = ia
		goto dn
	}
	goto i
dj:
	oV = *(*int32)(unsafe.Add(a, uint32(as)))
	switch oV {
	default:
		goto i
	case 1:
		goto dl
	case 2:
		goto dm
	}
dh:
	h3 = h2 ^ -2147483648
	goto di
dr:
	cq = ep + -16
	goto G
dq:
	et = h6 - h7
	goto ad
c6:
	il = ew + -16
	im = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if im == 0 {
		J = il
		goto b
	}
	in = *(*int32)(unsafe.Add(a, uint32(I)+4))
	at = in
	ex = il
ds:
	au = 0
	bu = *(*int32)(unsafe.Add(a, uint32(ex+4)))
	io = *(*int32)(unsafe.Add(a, uint32(ex)))
	if io < au {
		goto dt
	}
	ip = 3
du:
	switch ip + -6 {
	case 0:
		goto dv
	case 1:
		goto dw
	default:
		J = au
		goto b
	}
dx:
	J = cr
	goto b
H:
	iw = at + 16
	if iw != in+im<<4 {
		at = iw
		ex = cr
		goto ds
	}
	goto dx
dy:
	iu = *(*int32)(unsafe.Add(a, uint32(at)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(bu)+16))
	if uint32(iv) <= uint32(iu+-1) {
		J = au
		goto b
	}
	pi = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	cr = pi + (iv-iu)<<4
	goto H
dz:
	it = *(*int32)(unsafe.Add(a, uint32(at)+4))
	pg = *(*int32)(unsafe.Add(a, uint32(bu)+16))
	if uint32(pg) <= uint32(it) {
		J = au
		goto b
	}
	ph = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	cr = ph + it<<4
	goto H
dw:
	pa = *(*int32)(unsafe.Add(a, uint32(at)))
	if pa != 0 {
		J = au
		goto b
	}
	iq = *(*int32)(unsafe.Add(a, uint32(bu)+16))
	if iq == 0 {
		J = au
		goto b
	}
	pb = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	pc = *(*int32)(unsafe.Add(a, uint32(at)+8))
	ir = *(*int32)(unsafe.Add(a, uint32(at)+12))
	ey = iq << 5
dA:
	ez = pb + ey
	pd = *(*int32)(unsafe.Add(a, uint32(ez+-24)))
	if pd != ir {
		goto dB
	}
	pe = *(*int32)(unsafe.Add(a, uint32(ez+-28)))
	pf = Fn12675(m, pe, pc, ir)
	a = m.M
	if pf == 0 {
		goto dC
	}
dB:
	is = ey + -32
	if is != 0 {
		ey = is
		goto dA
	}
	J = au
	goto b
dv:
	o9 = *(*int32)(unsafe.Add(a, uint32(at)))
	switch o9 {
	default:
		J = au
		goto b
	case 1:
		goto dz
	case 2:
		goto dy
	}
dt:
	ip = io ^ -2147483648
	goto du
dC:
	cr = ez + -16
	goto H
c7:
	vv = *(*int64)(unsafe.Add(a, uint32(c)+340))
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = vv
	vw = *(*int64)(unsafe.Add(a, uint32(c)+348))
	*(*int64)(unsafe.Add(a, uint32(n)+20)) = vw
	vx = *(*int64)(unsafe.Add(a, uint32(c)+356))
	*(*int64)(unsafe.Add(a, uint32(n)+28)) = vx
	pl = *(*int32)(unsafe.Add(a, uint32(c)+364))
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = pl
	pm = *(*int32)(unsafe.Add(a, uint32(c)+336))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = pm
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = eA
	*(*int32)(unsafe.Add(a, uint32(n))) = ix
	K = c
	av = O
	goto q
c:
	cW = *(*int32)(unsafe.Add(a, uint32(N)+24))
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = iF
	if cW == 0 {
		goto I
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < j8 {
		goto I
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = j9
	if j9 != 0 {
		goto I
	}
	Fn2144(m, cW)
	a = m.M
I:
	ka = o + 80
	if ka != oM {
		bp = bp + 1
		o = ka
		bO = x
		goto cT
	}
	d = n
	a5 = oJ
	bB = N
	b = c
	a6 = ec
	ft = cl
	cY = oK
	a7 = oL
	z = O
	goto Z
ae:
	Fn10342(m, c+120, jY)
	a = m.M
	t = c + 256
	jZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if jZ < 0 {
		goto dD
	}
	j0 = 3
dE:
	switch j0 {
	default:
	case 1:
		goto dF
	case 2:
		goto dG
	case 3:
		goto dH
	case 4:
		goto dI
	case 5:
		goto dJ
	case 6:
		goto dK
	case 7:
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = -2147483648
j:
	Fn10560(m, c+328, c+256)
	a = m.M
	wX = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = wX
	wY = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = wY
	wZ = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = wZ
	w0 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = w0
	w1 = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(B))) = w1
	w2 = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(bs))) = w2
	rt = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = rt
	fq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ru = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fq != ru {
		goto af
	}
	cV = c + 12
	rv = m.G0
	a4 = rv - 16
	m.G0 = a4
	fr = 4
	j5 = *(*int32)(unsafe.Add(a, uint32(cV)))
	rw = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	j6 = j5 << 1
	if uint32(fr) < uint32(j6) {
		goto dM
	}
	fs = fr
dN:
	Fn8635(m, a4+fr, j5, rw, fs, 8, 72)
	a = m.M
	rx = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if rx != 1 {
		goto dO
	}
	ry = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	rz = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	Fn8633(m, ry, rz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	jY = o + 32
	goto ae
dP:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dQ:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dR:
	Fn8594(m, 19765812, 145, 19619776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	wM = *(*int64)(unsafe.Add(a, uint32(c)+152))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = wM
	wN = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = wN
	wO = *(*int64)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = wO
	wP = *(*int64)(unsafe.Add(a, uint32(c)+128))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = wP
	wQ = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(n))) = wQ
	goto r
dT:
	Fn8672(m, 19631636, 43, 19580396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dU:
	Fn8570(m, cE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dV:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dW:
	Fn8570(m, cu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	q7 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	jH = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+132))
	q8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(bS) <= uint32(q8-cO) {
		goto dX
	}
	cP = c + 12
	q9 = m.G0
	a1 = q9 - 16
	m.G0 = a1
	fa = bS + cO
	if uint32(bS) <= uint32(fa) {
		goto dY
	}
	jI = 0
	Fn8633(m, jI, jI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dc:
	qY = *(*int32)(unsafe.Add(a, uint32(c)+124))
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+188))
	qZ = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if e7 != qZ {
		goto ah
	}
	cN = c + 180
	q0 = m.G0
	a0 = q0 - 16
	m.G0 = a0
	e8 = 4
	jE = *(*int32)(unsafe.Add(a, uint32(cN)))
	q1 = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	jF = jE << 1
	if uint32(e8) < uint32(jF) {
		goto dZ
	}
	e9 = e8
d0:
	jG = 4
	Fn11412(m, a0+e8, jE, q1, e9, jG, jG)
	a = m.M
	q2 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if q2 != 1 {
		goto d1
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	q4 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	Fn8633(m, q3, q4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
db:
	qH = 0
	qI = *(*int32)(unsafe.Add(a, _consts[0]))
	if qI <= qH {
		goto dR
	}
	eX = *(*int32)(unsafe.Add(a, uint32(o)+56))
	ju = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < ju {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(eX))) = ju + 1
d2:
	qJ = *(*int32)(unsafe.Add(a, uint32(o)+64))
	qK = *(*int32)(unsafe.Add(a, uint32(o)+60))
	s = c + 256
	jv = *(*int32)(unsafe.Add(a, uint32(x)))
	if jv < 0 {
		goto d3
	}
	jw = 3
d4:
	switch jw {
	default:
	case 1:
		goto d5
	case 2:
		goto d6
	case 3:
		goto d7
	case 4:
		goto d8
	case 5:
		goto d9
	case 6:
		goto ea
	case 7:
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = -2147483648
k:
	Fn10560(m, c+120, c+256)
	a = m.M
	bA = Fn12723(m, 48)
	a = m.M
	if bA == 0 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = qJ
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = qK
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = eX
	*(*int32)(unsafe.Add(a, uint32(bA))) = 1
	qP = 0
	wy = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(B))) = wy
	wz = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = wz
	wA = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = wA
	wB = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = wB
	wC = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = wC
	wD = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = wD
	wE = *(*int64)(unsafe.Add(a, uint32(c)+128))
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = wE
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	qQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e4 != qQ {
		goto ai
	}
	cM = c + 12
	qR = m.G0
	aZ = qR - 16
	m.G0 = aZ
	e5 = 4
	jB = *(*int32)(unsafe.Add(a, uint32(cM)))
	qS = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	jC = jB << 1
	if uint32(e5) < uint32(jC) {
		goto ec
	}
	e6 = e5
ed:
	Fn8635(m, aZ+e5, jB, qS, e6, 8, 72)
	a = m.M
	qT = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if qT != 1 {
		goto ee
	}
	qU = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	qV = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	Fn8633(m, qU, qV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
da:
	if aT == 0 {
		goto ef
	}
	pq = *(*int32)(unsafe.Add(a, uint32(o)+68))
	Fn10249(m, c+120, pq+8, x, N)
	a = m.M
	pr = *(*int32)(unsafe.Add(a, uint32(c)+120))
	switch pr + 1 {
	case 0:
		goto eg
	case 1:
	default:
		goto dS
	}
	qu = *(*int32)(unsafe.Add(a, uint32(c)+124))
	jg = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+132))
	qv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(bR) <= uint32(qv-cG) {
		goto eh
	}
	cH = c + 12
	qw = m.G0
	aX = qw - 16
	m.G0 = aX
	eQ = bR + cG
	if uint32(bR) <= uint32(eQ) {
		goto ei
	}
	jh = 0
	Fn8633(m, jh, jh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eg:
	cC = *(*int32)(unsafe.Add(a, uint32(o)+72))
	if cC == 0 {
		goto dT
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+124))
	eP = *(*int32)(unsafe.Add(a, uint32(O+4)))
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(eP+87))))
	if qd&32 != 0 {
		goto ej
	}
	if eP == 20193232 {
		goto ek
	}
	qe = Fn2627(m, eP, 20193232)
	a = m.M
	if qe == 0 {
		goto el
	}
ek:
	qf = *(*int32)(unsafe.Add(a, _consts[49]))
	Fn4116(m, qf, 16792923)
	a = m.M
	cD = -1
aj:
	if -1 < cD {
		goto ak
	}
	qh = 0
	qi = *(*int32)(unsafe.Add(a, _consts[50]))
	i8 = qi + 88
	cE = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = qh
	if cE == 0 {
		goto em
	}
	qj = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	qk = *(*int32)(unsafe.Add(a, _consts[5]))
	if qk == 2 {
		goto en
	}
	ql = 0
	qm = m.G0
	by = qm - 16
	m.G0 = by
	i9 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = ql
	ja = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = ja
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = i9
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = c + 447
	qn = *(*int32)(unsafe.Add(a, _consts[5]))
	if qn != 2 {
		goto eo
	}
	Fn4273(m, ja)
	a = m.M
	qo = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = i9
	qp = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if qp == qo {
		goto al
	}
	Fn8563(m)
	a = m.M
al:
	m.G0 = by + 16
en:
	qq = *(*int32)(unsafe.Add(a, _consts[6]))
	if qj == qq {
		goto dU
	}
	jb = 0
	qr = m.G0
	jc = 48
	D = qr - jc
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = cE
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+8)) = uint8(jb)
	*(*uint8)(unsafe.Add(a, uint32(D)+36)) = uint8(jb)
	qs = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+47)) = uint8(qs)
	Fn11411(m, D+36, D+47)
	a = m.M
	wh = *(*int64)(unsafe.Add(a, uint32(D)+32))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = wh
	wi = *(*int64)(unsafe.Add(a, uint32(D)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = wi
	wj = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = wj
	wk = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(y))) = wk
	m.G0 = D + jc
	wl = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = wl
	wm = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = wm
	wn = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = wn
	wo = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = wo
ak:
	je = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < je {
		goto am
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = jf
	if jf != 0 {
		goto am
	}
	Fn2144(m, bx)
	a = m.M
am:
	if 0 <= cD {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	wp = *(*int64)(unsafe.Add(a, uint32(c)+224))
	*(*int64)(unsafe.Add(a, uint32(c)+332)) = wp
	wq = *(*int64)(unsafe.Add(a, uint32(c)+328))
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = wq
	wr = *(*int64)(unsafe.Add(a, uint32(c)+232))
	*(*int64)(unsafe.Add(a, uint32(c)+340)) = wr
	ws = *(*int64)(unsafe.Add(a, uint32(c)+336))
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = ws
	wt = *(*int64)(unsafe.Add(a, uint32(c)+240))
	*(*int64)(unsafe.Add(a, uint32(c)+348)) = wt
	wu = *(*int64)(unsafe.Add(a, uint32(c)+344))
	*(*int64)(unsafe.Add(a, uint32(n)+20)) = wu
	wv = *(*int64)(unsafe.Add(a, uint32(c)+248))
	*(*int64)(unsafe.Add(a, uint32(c)+356)) = wv
	ww = *(*int64)(unsafe.Add(a, uint32(c)+352))
	*(*int64)(unsafe.Add(a, uint32(n)+28)) = ww
	qt = *(*int32)(unsafe.Add(a, uint32(c)+360))
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = qt
	goto r
ef:
	ps = *(*int32)(unsafe.Add(a, uint32(o)+68))
	pt = *(*int32)(unsafe.Add(a, uint32(o)+60))
	pu = *(*int32)(unsafe.Add(a, uint32(o)+64))
	Fn10341(m, c+328, ps+8, pt, pu, N)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)+332))
	iG = *(*int32)(unsafe.Add(a, uint32(c)+328))
	if iG != -1 {
		vy = *(*int64)(unsafe.Add(a, uint32(c)+360))
		*(*int64)(unsafe.Add(a, uint32(n)+32)) = vy
		vz = *(*int64)(unsafe.Add(a, uint32(c)+352))
		*(*int64)(unsafe.Add(a, uint32(n)+24)) = vz
		vA = *(*int64)(unsafe.Add(a, uint32(c)+344))
		*(*int64)(unsafe.Add(a, uint32(n)+16)) = vA
		vB = *(*int64)(unsafe.Add(a, uint32(c)+336))
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = vB
		*(*int32)(unsafe.Add(a, uint32(n)+4)) = ae
		*(*int32)(unsafe.Add(a, uint32(n))) = iG
		goto r
	}
	if ae == 0 {
		goto ep
	}
	cs = *(*int32)(unsafe.Add(a, uint32(o)+72))
	if cs == 0 {
		goto eq
	}
	eC = *(*int32)(unsafe.Add(a, uint32(O+4)))
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(eC+87))))
	if pv&32 != 0 {
		goto er
	}
	if eC == 20193232 {
		goto es
	}
	pw = Fn2627(m, eC, 20193232)
	a = m.M
	if pw == 0 {
		goto et
	}
es:
	px = *(*int32)(unsafe.Add(a, _consts[49]))
	Fn4116(m, px, 16792923)
	a = m.M
	ct = -1
an:
	if -1 < ct {
		goto ao
	}
	pz = 0
	pA = *(*int32)(unsafe.Add(a, _consts[50]))
	iJ = pA + 88
	cu = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = pz
	if cu == 0 {
		goto eu
	}
	pB = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	pC = *(*int32)(unsafe.Add(a, _consts[5]))
	if pC == 2 {
		goto ev
	}
	pD = 0
	pE = m.G0
	bv = pE - 16
	m.G0 = bv
	iK = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = pD
	iL = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = iL
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = iK
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = c + 447
	pF = *(*int32)(unsafe.Add(a, _consts[5]))
	if pF != 2 {
		goto ew
	}
	Fn4273(m, iL)
	a = m.M
	pG = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = iK
	pH = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if pH == pG {
		goto ap
	}
	Fn8563(m)
	a = m.M
ap:
	m.G0 = bv + 16
ev:
	pI = *(*int32)(unsafe.Add(a, _consts[6]))
	if pB == pI {
		goto dW
	}
	iM = 0
	pJ = m.G0
	iN = 48
	C = pJ - iN
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = cu
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+8)) = uint8(iM)
	*(*uint8)(unsafe.Add(a, uint32(C)+36)) = uint8(iM)
	pK = 1
	*(*uint8)(unsafe.Add(a, uint32(C)+47)) = uint8(pK)
	Fn11411(m, C+36, C+47)
	a = m.M
	vC = *(*int64)(unsafe.Add(a, uint32(C)+32))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = vC
	vD = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = vD
	vE = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = vE
	vF = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(y))) = vF
	m.G0 = C + iN
	vG = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = vG
	vH = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = vH
	vI = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = vI
	vJ = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = vJ
ao:
	iP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iP {
		goto aq
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iQ
	if iQ != 0 {
		goto aq
	}
	Fn2144(m, ae)
	a = m.M
aq:
	if 0 <= ct {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	vK = *(*int64)(unsafe.Add(a, uint32(c)+192))
	*(*int64)(unsafe.Add(a, uint32(c)+332)) = vK
	vL = *(*int64)(unsafe.Add(a, uint32(c)+328))
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = vL
	vM = *(*int64)(unsafe.Add(a, uint32(c)+200))
	*(*int64)(unsafe.Add(a, uint32(c)+340)) = vM
	vN = *(*int64)(unsafe.Add(a, uint32(c)+336))
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = vN
	vO = *(*int64)(unsafe.Add(a, uint32(c)+208))
	*(*int64)(unsafe.Add(a, uint32(c)+348)) = vO
	vP = *(*int64)(unsafe.Add(a, uint32(c)+344))
	*(*int64)(unsafe.Add(a, uint32(n)+20)) = vP
	vQ = *(*int64)(unsafe.Add(a, uint32(c)+216))
	*(*int64)(unsafe.Add(a, uint32(c)+356)) = vQ
	vR = *(*int64)(unsafe.Add(a, uint32(c)+352))
	*(*int64)(unsafe.Add(a, uint32(n)+28)) = vR
	pL = *(*int32)(unsafe.Add(a, uint32(c)+360))
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = pL
	goto r
ep:
	pU = *(*int32)(unsafe.Add(a, uint32(o)))
	if pU == 2 {
		goto ex
	}
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(o)+76)))
	if pV != 0 {
		goto ey
	}
	pW = 0
	vS = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = vS
	vT = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = vT
	vU = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = vU
	vV = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = vV
	vW = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = vW
ez:
	if oO == 0 {
		goto ag
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if uint32(i3) < 2 {
		goto eA
	}
	qb = *(*int32)(unsafe.Add(a, uint32(o)+4))
	qc = *(*int32)(unsafe.Add(a, uint32(o)+8))
	i4 = qc
	i5 = qb
eB:
	if i5 == 0 {
		goto ag
	}
	jY = i4
	goto ae
eq:
	eD = *(*int32)(unsafe.Add(a, uint32(c)+188))
	pM = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if eD != pM {
		goto ar
	}
	cw = c + 180
	pN = m.G0
	aU = pN - 16
	m.G0 = aU
	eE = 4
	iR = *(*int32)(unsafe.Add(a, uint32(cw)))
	pO = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	iS = iR << 1
	if uint32(eE) < uint32(iS) {
		goto eC
	}
	eF = eE
eD:
	iT = 4
	Fn11412(m, aU+eE, iR, pO, eF, iT, iT)
	a = m.M
	pP = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if pP != 1 {
		goto eE
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	pR = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	Fn8633(m, pQ, pR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
er:
	iH = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < iH {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = iH + 1
eF:
	iI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iI {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = iI + 1
eG:
	py = Fn1792(m, O, cs, ae)
	a = m.M
	ct = py
	goto an
et:
	Fn4147(m, 16960634, 2799)
	a = m.M
	ct = -1
	goto an
eu:
	bw = c + 192
	cv = Fn12722(m, 8)
	a = m.M
	if cv != 0 {
		goto eH
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ew:
	Fn11406(m, bv+4)
	a = m.M
	goto ap
eH:
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(cv))) = 19765396
	iO = 0
	*(*uint8)(unsafe.Add(a, uint32(bw)+28)) = uint8(iO)
	*(*int32)(unsafe.Add(a, uint32(bw)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(bw)+20)) = cv
	*(*int32)(unsafe.Add(a, uint32(bw)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(iO)
	goto ao
ar:
	pT = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*int32)(unsafe.Add(a, uint32(pT+eD<<2))) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = eD + 1
	goto c
eC:
	eF = iS
	goto eD
eE:
	pS = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	*(*int32)(unsafe.Add(a, uint32(cw))) = eF
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = pS
	m.G0 = aU + 16
	goto ar
ey:
	qa = 0
	wc = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = wc
	wd = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = wd
	we = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = we
	wf = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = wf
	wg = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = wg
	goto ez
ex:
	r = c + 256
	iU = *(*int32)(unsafe.Add(a, uint32(p)))
	if iU < 0 {
		goto eI
	}
	iV = 3
eJ:
	switch iV {
	default:
	case 1:
		goto eK
	case 2:
		goto eL
	case 3:
		goto eM
	case 4:
		goto eN
	case 5:
		goto eO
	case 6:
		goto eP
	case 7:
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = -2147483648
l:
	Fn10560(m, c+120, c+256)
	a = m.M
	cA = Fn12723(m, 48)
	a = m.M
	if cA == 0 {
		goto dV
	}
	*(*int64)(unsafe.Add(a, uint32(cA)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(cA))) = 2
	p1 = 0
	vY = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(B))) = vY
	vZ = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = vZ
	v0 = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = v0
	v1 = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = v1
	v2 = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = v2
	v3 = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = v3
	v4 = *(*int64)(unsafe.Add(a, uint32(c)+128))
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = v4
	eM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if eM != p2 {
		goto as
	}
	cB = c + 12
	p3 = m.G0
	aW = p3 - 16
	m.G0 = aW
	eN = 4
	i0 = *(*int32)(unsafe.Add(a, uint32(cB)))
	p4 = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	i1 = i0 << 1
	if uint32(eN) < uint32(i1) {
		goto eR
	}
	eO = eN
eS:
	Fn8635(m, aW+eN, i0, p4, eO, 8, 72)
	a = m.M
	p5 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if p5 != 1 {
		goto eT
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	p7 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	Fn8633(m, p6, p7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eU:
	*(*int32)(unsafe.Add(a, uint32(r))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = eK
	goto l
at:
	base.Wasm_trap_unreachable()
	for {
	}
eV:
	Fn8633(m, 1, aV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eW:
	Fn8633(m, 4, cy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eQ:
	eL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = iZ + 1
	if iZ < 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = eL
	goto l
eP:
	eK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = iY + 1
	if 0 <= iY {
		goto eU
	}
	goto at
eO:
	iW = -1
	aV = *(*int32)(unsafe.Add(a, uint32(p)+12))
	iX = *(*int32)(unsafe.Add(a, uint32(p)+8))
	p0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if p0 != iW {
		goto eX
	}
	eI = iX
	eJ = iW
au:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = eI
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = eJ
	*(*int32)(unsafe.Add(a, uint32(r))) = -2147483643
	goto l
eN:
	*(*int32)(unsafe.Add(a, uint32(r))) = -2147483644
	yI = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*float64)(unsafe.Add(a, uint32(r)+8)) = yI
	goto l
eM:
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(p)+12)))
	cx = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if cx != 0 {
		goto eY
	}
	eG = 4
av:
	*(*uint8)(unsafe.Add(a, uint32(r)+12)) = uint8(pY)
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = cx
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = eG
	*(*int32)(unsafe.Add(a, uint32(r))) = cx
	goto l
eL:
	*(*int32)(unsafe.Add(a, uint32(r))) = -2147483646
	vX = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = vX
	goto l
eK:
	*(*int32)(unsafe.Add(a, uint32(r))) = -2147483647
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(pX)
	goto l
eI:
	iV = iU ^ -2147483648
	goto eJ
eY:
	pZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cy = cx << 2
	cz = Fn12722(m, cy)
	a = m.M
	if cz == 0 {
		goto eW
	}
	if cy == 0 {
		eG = cz
		goto av
	}
	base.MemoryCopy(m, cz, pZ, cy)
	eG = cz
	goto av
eX:
	if aV == 0 {
		eI = 1
		eJ = 0
		goto au
	}
	eH = Fn12722(m, aV)
	a = m.M
	if eH == 0 {
		goto eV
	}
	if aV == 0 {
		goto eZ
	}
	base.MemoryCopy(m, eH, iX, aV)
eZ:
	eI = eH
	eJ = aV
	goto au
as:
	p9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = p9 + eM*72
	v5 = *(*int64)(unsafe.Add(a, uint32(c)+336))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = v5
	v6 = *(*int64)(unsafe.Add(a, uint32(c)+344))
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = v6
	v7 = *(*int64)(unsafe.Add(a, uint32(c)+352))
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = v7
	v8 = *(*int64)(unsafe.Add(a, uint32(c)+360))
	*(*int64)(unsafe.Add(a, uint32(P)+32)) = v8
	v9 = *(*int64)(unsafe.Add(a, uint32(c)+368))
	*(*int64)(unsafe.Add(a, uint32(P)+40)) = v9
	wa = *(*int64)(unsafe.Add(a, uint32(c)+376))
	*(*int64)(unsafe.Add(a, uint32(P)+48)) = wa
	wb = *(*int64)(unsafe.Add(a, uint32(c)+328))
	*(*int64)(unsafe.Add(a, uint32(P))) = wb
	i2 = 1
	*(*int32)(unsafe.Add(a, uint32(P)+64)) = i2
	*(*int32)(unsafe.Add(a, uint32(P)+60)) = cA
	*(*int32)(unsafe.Add(a, uint32(P)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eM + i2
	goto c
eR:
	eO = i1
	goto eS
eT:
	p8 = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	*(*int32)(unsafe.Add(a, uint32(cB))) = eO
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = p8
	m.G0 = aW + 16
	goto as
eA:
	i4 = o + 4
	i5 = i3
	goto eB
ej:
	i6 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < i6 {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = i6 + 1
e0:
	i7 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < i7 {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = i7 + 1
e1:
	qg = Fn1792(m, O, cC, bx)
	a = m.M
	cD = qg
	goto aj
el:
	Fn4147(m, 16960634, 2799)
	a = m.M
	cD = -1
	goto aj
em:
	bz = c + 224
	cF = Fn12722(m, 8)
	a = m.M
	if cF != 0 {
		goto e2
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eo:
	Fn11406(m, by+4)
	a = m.M
	goto al
e2:
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(cF))) = 19765396
	jd = 0
	*(*uint8)(unsafe.Add(a, uint32(bz)+28)) = uint8(jd)
	*(*int32)(unsafe.Add(a, uint32(bz)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(bz)+20)) = cF
	*(*int32)(unsafe.Add(a, uint32(bz)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(bz)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(jd)
	goto ak
aw:
	if qu != 0 {
		Fn12726(m, jg)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = jt
	goto c
ax:
	jl = 72
	eV = jk + eU*jl
	eW = jg
	jm = eU
	jn = bR * jl
e3:
	jo = c + 328
	cI = 72
	base.MemoryCopy(m, jo, eW, cI)
	jp = c + 256
	jq = 1
	qF = *(*int32)(unsafe.Add(a, uint32(o)+60))
	qG = *(*int32)(unsafe.Add(a, uint32(o)+64))
	Fn10339(m, jp, aT, jo, oN&jq, qF, qG)
	a = m.M
	base.MemoryCopy(m, eV, jp, cI)
	jr = jm + jq
	js = jn + -72
	if js != 0 {
		eV = eV + cI
		eW = eW + cI
		jm = jr
		jn = js
		goto e3
	}
	jt = jr
	goto aw
eh:
	if bR == 0 {
		jt = cG
		goto aw
	}
	qE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jk = qE
	eU = cG
	goto ax
e4:
	qC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	qD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	jk = qC
	eU = qD
	goto ax
ei:
	eR = 4
	ji = *(*int32)(unsafe.Add(a, uint32(cH)))
	qx = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	jj = ji << 1
	if uint32(eQ) < uint32(jj) {
		goto e5
	}
	eS = eQ
e6:
	if uint32(eS) < uint32(eR) {
		goto e7
	}
	eT = eS
e8:
	Fn8635(m, aX+eR, ji, qx, eT, 8, 72)
	a = m.M
	qy = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if qy != 1 {
		goto e9
	}
	qz = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	qA = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	Fn8633(m, qz, qA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e5:
	eS = jj
	goto e6
e7:
	eT = eR
	goto e8
e9:
	qB = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	*(*int32)(unsafe.Add(a, uint32(cH))) = eT
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = qB
	m.G0 = aX + 16
	goto e4
fa:
	*(*int32)(unsafe.Add(a, uint32(s))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = e2
	goto k
ay:
	base.Wasm_trap_unreachable()
	for {
	}
fb:
	Fn8633(m, 1, aY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fc:
	Fn8633(m, 4, cK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	e3 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jA = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = jA + 1
	if jA < 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = e3
	goto k
ea:
	e2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jz = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = jz + 1
	if 0 <= jz {
		goto fa
	}
	goto ay
d9:
	jx = -1
	aY = *(*int32)(unsafe.Add(a, uint32(x)+12))
	jy = *(*int32)(unsafe.Add(a, uint32(x)+8))
	qO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if qO != jx {
		goto fd
	}
	e0 = jy
	e1 = jx
az:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = e0
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = e1
	*(*int32)(unsafe.Add(a, uint32(s))) = -2147483643
	goto k
d8:
	*(*int32)(unsafe.Add(a, uint32(s))) = -2147483644
	yJ = *(*float64)(unsafe.Add(a, uint32(x)+8))
	*(*float64)(unsafe.Add(a, uint32(s)+8)) = yJ
	goto k
d7:
	qM = int32(*(*uint8)(unsafe.Add(a, uint32(x)+12)))
	cJ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if cJ != 0 {
		goto fe
	}
	eY = 4
aA:
	*(*uint8)(unsafe.Add(a, uint32(s)+12)) = uint8(qM)
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = cJ
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = eY
	*(*int32)(unsafe.Add(a, uint32(s))) = cJ
	goto k
d6:
	*(*int32)(unsafe.Add(a, uint32(s))) = -2147483646
	wx = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = wx
	goto k
d5:
	*(*int32)(unsafe.Add(a, uint32(s))) = -2147483647
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	*(*uint8)(unsafe.Add(a, uint32(s)+4)) = uint8(qL)
	goto k
d3:
	jw = jv ^ -2147483648
	goto d4
fe:
	qN = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cK = cJ << 2
	cL = Fn12722(m, cK)
	a = m.M
	if cL == 0 {
		goto fc
	}
	if cK == 0 {
		eY = cL
		goto aA
	}
	base.MemoryCopy(m, cL, qN, cK)
	eY = cL
	goto aA
fd:
	if aY == 0 {
		e0 = 1
		e1 = 0
		goto az
	}
	eZ = Fn12722(m, aY)
	a = m.M
	if eZ == 0 {
		goto fb
	}
	if aY == 0 {
		goto ff
	}
	base.MemoryCopy(m, eZ, jy, aY)
ff:
	e0 = eZ
	e1 = aY
	goto az
ai:
	qX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Q = qX + e4*72
	wF = *(*int64)(unsafe.Add(a, uint32(c)+336))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = wF
	wG = *(*int64)(unsafe.Add(a, uint32(c)+344))
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = wG
	wH = *(*int64)(unsafe.Add(a, uint32(c)+352))
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = wH
	wI = *(*int64)(unsafe.Add(a, uint32(c)+360))
	*(*int64)(unsafe.Add(a, uint32(Q)+32)) = wI
	wJ = *(*int64)(unsafe.Add(a, uint32(c)+368))
	*(*int64)(unsafe.Add(a, uint32(Q)+40)) = wJ
	wK = *(*int64)(unsafe.Add(a, uint32(c)+376))
	*(*int64)(unsafe.Add(a, uint32(Q)+48)) = wK
	wL = *(*int64)(unsafe.Add(a, uint32(c)+328))
	*(*int64)(unsafe.Add(a, uint32(Q))) = wL
	jD = 1
	*(*int32)(unsafe.Add(a, uint32(Q)+64)) = jD
	*(*int32)(unsafe.Add(a, uint32(Q)+60)) = bA
	*(*int32)(unsafe.Add(a, uint32(Q)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e4 + jD
	goto c
ec:
	e6 = jC
	goto ed
ee:
	qW = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	*(*int32)(unsafe.Add(a, uint32(cM))) = e6
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = qW
	m.G0 = aZ + 16
	goto ai
ah:
	q6 = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*int32)(unsafe.Add(a, uint32(q6+e7<<2))) = qY
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = e7 + 1
	goto c
dZ:
	e9 = jF
	goto d0
d1:
	q5 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	*(*int32)(unsafe.Add(a, uint32(cN))) = e9
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = q5
	m.G0 = a0 + 16
	goto ah
aB:
	if q7 != 0 {
		Fn12726(m, jH)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = jX
	goto c
aC:
	jM = 72
	ff = jH
	fg = jL + fe*jM
	jN = fe
	jO = bS * jM
fg:
	base.MemoryCopy(m, c+328, ff, int32(72))
	jP = *(*int32)(unsafe.Add(a, uint32(c)+384))
	if jP == -1 {
		goto fh
	}
	fh = *(*int32)(unsafe.Add(a, uint32(c)+392))
	if fh != jP {
		goto aD
	}
	ri = m.G0
	a2 = ri - 16
	m.G0 = a2
	fi = 4
	jQ = *(*int32)(unsafe.Add(a, uint32(bs)))
	rj = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	jR = jQ << 1
	if uint32(fi) < uint32(jR) {
		goto fi
	}
	fj = fi
fj:
	Fn8635(m, a2+fi, jQ, rj, fj, 8, 16)
	a = m.M
	rk = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if rk != 1 {
		goto fk
	}
	rl = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	rm = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	Fn8633(m, rl, rm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dX:
	if bS == 0 {
		jX = cO
		goto aB
	}
	rh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jL = rh
	fe = cO
	goto aC
fl:
	rf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	rg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	jL = rf
	fe = rg
	goto aC
dY:
	fb = 4
	jJ = *(*int32)(unsafe.Add(a, uint32(cP)))
	ra = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	jK = jJ << 1
	if uint32(fa) < uint32(jK) {
		goto fm
	}
	fc = fa
fn:
	if uint32(fc) < uint32(fb) {
		goto fo
	}
	fd = fc
fp:
	Fn8635(m, a1+fb, jJ, ra, fd, 8, 72)
	a = m.M
	rb = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if rb != 1 {
		goto fq
	}
	rc = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	rd = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	Fn8633(m, rc, rd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fm:
	fc = jK
	goto fn
fo:
	fd = fb
	goto fp
fq:
	re = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	*(*int32)(unsafe.Add(a, uint32(cP))) = fd
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = re
	m.G0 = a1 + 16
	goto fl
fr:
	jX = jV
	goto aB
aE:
	cR = 72
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = jT
	jU = c + 256
	base.MemoryCopy(m, jU, c+328, cR)
	base.MemoryCopy(m, fg, jU, cR)
	jV = jN + 1
	jW = jO + -72
	if jW != 0 {
		ff = ff + cR
		fg = fg + cR
		jN = jV
		jO = jW
		goto fg
	}
	goto fr
fh:
	cQ = Fn12723(m, 48)
	a = m.M
	if cQ == 0 {
		goto dP
	}
	*(*int64)(unsafe.Add(a, uint32(cQ)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = cQ
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 3
	jT = 1
	goto aE
aD:
	ro = *(*int32)(unsafe.Add(a, uint32(c)+388))
	jS = ro + fh<<4
	*(*int64)(unsafe.Add(a, uint32(jS)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(jS))) = 2
	jT = fh + 1
	goto aE
fi:
	fj = jR
	goto fj
fk:
	rn = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	*(*int32)(unsafe.Add(a, uint32(bs))) = fj
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = rn
	m.G0 = a2 + 16
	goto aD
fs:
	*(*int32)(unsafe.Add(a, uint32(t))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = fo
	goto j
aF:
	base.Wasm_trap_unreachable()
	for {
	}
ft:
	Fn8633(m, 1, a3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fu:
	Fn8633(m, 4, cT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	fp = *(*int32)(unsafe.Add(a, uint32(p)+4))
	j4 = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = j4 + 1
	if j4 < 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = fp
	goto j
dK:
	fo = *(*int32)(unsafe.Add(a, uint32(p)+4))
	j3 = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = j3 + 1
	if 0 <= j3 {
		goto fs
	}
	goto aF
dJ:
	j1 = -1
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	j2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	rs = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if rs != j1 {
		goto fv
	}
	fm = j2
	fn = j1
aG:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = fm
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = fn
	*(*int32)(unsafe.Add(a, uint32(t))) = -2147483643
	goto j
dI:
	*(*int32)(unsafe.Add(a, uint32(t))) = -2147483644
	yK = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*float64)(unsafe.Add(a, uint32(t)+8)) = yK
	goto j
dH:
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(p)+12)))
	cS = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if cS != 0 {
		goto fw
	}
	fk = 4
aH:
	*(*uint8)(unsafe.Add(a, uint32(t)+12)) = uint8(rq)
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = cS
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = fk
	*(*int32)(unsafe.Add(a, uint32(t))) = cS
	goto j
dG:
	*(*int32)(unsafe.Add(a, uint32(t))) = -2147483646
	wW = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = wW
	goto j
dF:
	*(*int32)(unsafe.Add(a, uint32(t))) = -2147483647
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(rp)
	goto j
dD:
	j0 = jZ ^ -2147483648
	goto dE
fw:
	rr = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cT = cS << 2
	cU = Fn12722(m, cT)
	a = m.M
	if cU == 0 {
		goto fu
	}
	if cT == 0 {
		fk = cU
		goto aH
	}
	base.MemoryCopy(m, cU, rr, cT)
	fk = cU
	goto aH
fv:
	if a3 == 0 {
		fm = 1
		fn = 0
		goto aG
	}
	fl = Fn12722(m, a3)
	a = m.M
	if fl == 0 {
		goto ft
	}
	if a3 == 0 {
		goto fx
	}
	base.MemoryCopy(m, fl, j2, a3)
fx:
	fm = fl
	fn = a3
	goto aG
af:
	rB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j7 = 72
	base.MemoryCopy(m, rB+fq*j7, c+328, j7)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fq + 1
	goto c
dM:
	fs = j6
	goto dN
dO:
	rA = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	*(*int32)(unsafe.Add(a, uint32(cV))) = fs
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = rA
	m.G0 = a4 + 16
	goto af
cB:
	if uint32(int32(uint32(ke-bT)>>4)) <= uint32(bU) {
		goto o
	}
	fv = bT + bU<<4
	fw = bU + fu
	goto cC
aI:
	bT = fv + 16
	fu = fw + kf
	bU = 0
	goto cA
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kz
	goto aI
fy:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	rM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	kj = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+132))
	rN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(bV) <= uint32(rN-c1) {
		goto fz
	}
	c2 = b + 12
	rO = m.G0
	a9 = rO - 16
	m.G0 = a9
	fA = bV + c1
	if uint32(bV) <= uint32(fA) {
		goto fA
	}
	kk = 0
	Fn8633(m, kk, kk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	rD = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fx = *(*int32)(unsafe.Add(a, uint32(b)+188))
	rE = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if fx != rE {
		goto aK
	}
	c0 = b + 180
	rF = m.G0
	a8 = rF - 16
	m.G0 = a8
	fy = 4
	kg = *(*int32)(unsafe.Add(a, uint32(c0)))
	rG = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	kh = kg << 1
	if uint32(fy) < uint32(kh) {
		goto fB
	}
	fz = fy
fC:
	ki = 4
	Fn11412(m, a8+fy, kg, rG, fz, ki, ki)
	a = m.M
	rH = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if rH != 1 {
		goto fD
	}
	rI = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	rJ = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	Fn8633(m, rI, rJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	rL = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(rL+fx<<2))) = rD
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fx + 1
	goto aI
fB:
	fz = kh
	goto fC
fD:
	rK = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	*(*int32)(unsafe.Add(a, uint32(c0))) = fz
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = rK
	m.G0 = a8 + 16
	goto aK
aL:
	if rM == 0 {
		goto aJ
	}
	Fn12726(m, kj)
	a = m.M
	goto aJ
aM:
	ko = 72
	nO = base.I64_extend_i32_u(fw)
	fF = kj
	fG = kn + fE*ko
	kp = fE
	kq = bV * ko
fE:
	base.MemoryCopy(m, b+328, fF, int32(72))
	kr = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if kr == -1 {
		goto fF
	}
	fH = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if fH != kr {
		goto aN
	}
	rX = m.G0
	ba = rX - 16
	m.G0 = ba
	fI = 4
	ks = *(*int32)(unsafe.Add(a, uint32(cZ)))
	rY = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	kt = ks << 1
	if uint32(fI) < uint32(kt) {
		goto fG
	}
	fJ = fI
fH:
	Fn8635(m, ba+fI, ks, rY, fJ, 8, 16)
	a = m.M
	rZ = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if rZ != 1 {
		goto fI
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	r1 = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	Fn8633(m, r0, r1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fz:
	if bV == 0 {
		kz = c1
		goto aL
	}
	rW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fE = c1
	kn = rW
	goto aM
fJ:
	rU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	rV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fE = rV
	kn = rU
	goto aM
fA:
	fB = 4
	kl = *(*int32)(unsafe.Add(a, uint32(c2)))
	rP = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	km = kl << 1
	if uint32(fA) < uint32(km) {
		goto fK
	}
	fC = fA
fL:
	if uint32(fC) < uint32(fB) {
		goto fM
	}
	fD = fC
fN:
	Fn8635(m, a9+fB, kl, rP, fD, 8, 72)
	a = m.M
	rQ = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if rQ != 1 {
		goto fO
	}
	rR = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	rS = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	Fn8633(m, rR, rS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fK:
	fC = km
	goto fL
fM:
	fD = fB
	goto fN
fO:
	rT = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	*(*int32)(unsafe.Add(a, uint32(c2))) = fD
	*(*int32)(unsafe.Add(a, uint32(c2)+4)) = rT
	m.G0 = a9 + 16
	goto fJ
fP:
	kz = kx
	goto aL
aO:
	c4 = 72
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = kv
	kw = b + 256
	base.MemoryCopy(m, kw, b+328, c4)
	base.MemoryCopy(m, fG, kw, c4)
	kx = kp + 1
	ky = kq + -72
	if ky != 0 {
		fF = fF + c4
		fG = fG + c4
		kp = kx
		kq = ky
		goto fE
	}
	goto fP
fF:
	c3 = Fn12723(m, 48)
	a = m.M
	if c3 == 0 {
		goto fy
	}
	*(*int64)(unsafe.Add(a, uint32(c3)+8)) = nO
	*(*int32)(unsafe.Add(a, uint32(c3))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 3
	kv = 1
	goto aO
aN:
	r3 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	ku = r3 + fH<<4
	*(*int64)(unsafe.Add(a, uint32(ku)+8)) = nO
	*(*int32)(unsafe.Add(a, uint32(ku))) = 2
	kv = fH + 1
	goto aO
fG:
	fJ = kt
	goto fH
fI:
	r2 = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = fJ
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = r2
	m.G0 = ba + 16
	goto aN
cx:
	Fn9645(m, bb)
	a = m.M
	goto t
cy:
	kF = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < kF {
		goto t
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = kG
	if kG != 0 {
		goto t
	}
	Fn2144(m, c5)
	a = m.M
	goto t
fQ:
	*(*int32)(unsafe.Add(a, uint32(u))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = fQ
	goto h
aP:
	base.Wasm_trap_unreachable()
	for {
	}
fR:
	Fn8633(m, 1, bc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fS:
	Fn8633(m, 4, c7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	fR = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kP = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = kP + 1
	if kP < 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = fR
	goto h
co:
	fQ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kO = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = kO + 1
	if 0 <= kO {
		goto fQ
	}
	goto aP
cn:
	kM = -1
	bc = *(*int32)(unsafe.Add(a, uint32(E)+12))
	kN = *(*int32)(unsafe.Add(a, uint32(E)+8))
	sd = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if sd != kM {
		goto fT
	}
	fO = kN
	fP = kM
aQ:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = fO
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = fP
	*(*int32)(unsafe.Add(a, uint32(u))) = -2147483643
	goto h
cm:
	*(*int32)(unsafe.Add(a, uint32(u))) = -2147483644
	yL = *(*float64)(unsafe.Add(a, uint32(E)+8))
	*(*float64)(unsafe.Add(a, uint32(u)+8)) = yL
	goto h
cl:
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(E)+12)))
	c6 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if c6 != 0 {
		goto fU
	}
	fM = 4
aR:
	*(*uint8)(unsafe.Add(a, uint32(u)+12)) = uint8(sb)
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = c6
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = fM
	*(*int32)(unsafe.Add(a, uint32(u))) = c6
	goto h
ck:
	*(*int32)(unsafe.Add(a, uint32(u))) = -2147483646
	w8 = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = w8
	goto h
cj:
	*(*int32)(unsafe.Add(a, uint32(u))) = -2147483647
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	*(*uint8)(unsafe.Add(a, uint32(u)+4)) = uint8(sa)
	goto h
ch:
	kL = kK ^ -2147483648
	goto ci
fU:
	sc = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c7 = c6 << 2
	c8 = Fn12722(m, c7)
	a = m.M
	if c8 == 0 {
		goto fS
	}
	if c7 == 0 {
		fM = c8
		goto aR
	}
	base.MemoryCopy(m, c8, sc, c7)
	fM = c8
	goto aR
fT:
	if bc == 0 {
		fO = 1
		fP = 0
		goto aQ
	}
	fN = Fn12722(m, bc)
	a = m.M
	if fN == 0 {
		goto fR
	}
	if bc == 0 {
		goto fV
	}
	base.MemoryCopy(m, fN, kN, bc)
fV:
	fO = fN
	fP = bc
	goto aQ
X:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	kT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	kU = da * 72
	S = kT + kU
	xg = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = xg
	xh = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = xh
	xi = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = xi
	xj = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(S)+32)) = xj
	xk = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(S)+40)) = xk
	xl = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(S)+48)) = xl
	xm = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(S))) = xm
	kV = 1
	*(*int32)(unsafe.Add(a, uint32(S)+64)) = kV
	*(*int32)(unsafe.Add(a, uint32(S)+60)) = c9
	*(*int32)(unsafe.Add(a, uint32(S)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = da + kV
	kW = E + 16
	if kW == kQ {
		goto o
	}
	dc = da + 2
	fU = a7 + 1
	fV = kU
	kX = kT
	F = kW
fW:
	v = b + 256
	kY = *(*int32)(unsafe.Add(a, uint32(F)))
	if kY < 0 {
		goto fX
	}
	kZ = 3
fY:
	switch kZ {
	default:
	case 1:
		goto fZ
	case 2:
		goto f0
	case 3:
		goto f1
	case 4:
		goto f2
	case 5:
		goto f3
	case 6:
		goto f4
	case 7:
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = -2147483648
m:
	Fn10560(m, b+120, b+256)
	a = m.M
	dg = Fn12723(m, 48)
	a = m.M
	if dg == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = 2
	*(*int64)(unsafe.Add(a, uint32(dg)+8)) = base.I64_extend_i32_u(fU)
	sq = 0
	xo = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(R))) = xo
	xp = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = xp
	xq = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = xq
	xr = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = xr
	xs = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(R)+32)) = xs
	xt = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = xt
	xu = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = xu
	sr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if dc+-1 != sr {
		f4 = kX
		goto aS
	}
	dh = b + 12
	ss = m.G0
	bf = ss - 16
	m.G0 = bf
	f2 = 4
	k4 = *(*int32)(unsafe.Add(a, uint32(dh)))
	st = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	k5 = k4 << 1
	if uint32(f2) < uint32(k5) {
		goto f6
	}
	f3 = f2
f7:
	Fn8635(m, bf+f2, k4, st, f3, 8, 72)
	a = m.M
	su = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if su != 1 {
		goto f8
	}
	sv = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	sw = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	Fn8633(m, sv, sw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f9:
	goto Y
cq:
	fT = kS
	goto cr
cs:
	sl = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	*(*int32)(unsafe.Add(a, uint32(db))) = fT
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = sl
	m.G0 = bd + 16
	goto f9
ga:
	*(*int32)(unsafe.Add(a, uint32(v))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = f0
	goto m
aT:
	base.Wasm_trap_unreachable()
	for {
	}
gb:
	Fn8633(m, 1, be)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gc:
	Fn8633(m, 4, de)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f5:
	f1 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	k3 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = k3 + 1
	if k3 < 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = f1
	goto m
f4:
	f0 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	k2 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = k2 + 1
	if 0 <= k2 {
		goto ga
	}
	goto aT
f3:
	k0 = -1
	be = *(*int32)(unsafe.Add(a, uint32(F)+12))
	k1 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	sp = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if sp != k0 {
		goto gd
	}
	fY = k1
	fZ = k0
aU:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = fY
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = fZ
	*(*int32)(unsafe.Add(a, uint32(v))) = -2147483643
	goto m
f2:
	*(*int32)(unsafe.Add(a, uint32(v))) = -2147483644
	yM = *(*float64)(unsafe.Add(a, uint32(F)+8))
	*(*float64)(unsafe.Add(a, uint32(v)+8)) = yM
	goto m
f1:
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(F)+12)))
	dd = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if dd != 0 {
		goto ge
	}
	fW = 4
aV:
	*(*uint8)(unsafe.Add(a, uint32(v)+12)) = uint8(sn)
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = dd
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = fW
	*(*int32)(unsafe.Add(a, uint32(v))) = dd
	goto m
f0:
	*(*int32)(unsafe.Add(a, uint32(v))) = -2147483646
	xn = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = xn
	goto m
fZ:
	*(*int32)(unsafe.Add(a, uint32(v))) = -2147483647
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	*(*uint8)(unsafe.Add(a, uint32(v)+4)) = uint8(sm)
	goto m
fX:
	kZ = kY ^ -2147483648
	goto fY
ge:
	so = *(*int32)(unsafe.Add(a, uint32(F)+4))
	de = dd << 2
	df = Fn12722(m, de)
	a = m.M
	if df == 0 {
		goto gc
	}
	if de == 0 {
		fW = df
		goto aV
	}
	base.MemoryCopy(m, df, so, de)
	fW = df
	goto aV
gd:
	if be == 0 {
		fY = 1
		fZ = 0
		goto aU
	}
	fX = Fn12722(m, be)
	a = m.M
	if fX == 0 {
		goto gb
	}
	if be == 0 {
		goto gf
	}
	base.MemoryCopy(m, fX, k1, be)
gf:
	fY = fX
	fZ = be
	goto aU
aS:
	T = f4 + fV
	k6 = 72
	xv = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(T+k6))) = xv
	xw = *(*int64)(unsafe.Add(a, uint32(b)+336))
	xx = *(*int64)(unsafe.Add(a, uint32(b)+344))
	xy = *(*int64)(unsafe.Add(a, uint32(b)+352))
	xz = *(*int64)(unsafe.Add(a, uint32(b)+360))
	xA = *(*int64)(unsafe.Add(a, uint32(b)+368))
	xB = *(*int64)(unsafe.Add(a, uint32(b)+376))
	f5 = 1
	*(*int32)(unsafe.Add(a, uint32(T+136))) = f5
	*(*int32)(unsafe.Add(a, uint32(T+132))) = dg
	*(*int32)(unsafe.Add(a, uint32(T+128))) = 3
	*(*int64)(unsafe.Add(a, uint32(T+120))) = xB
	*(*int64)(unsafe.Add(a, uint32(T+112))) = xA
	*(*int64)(unsafe.Add(a, uint32(T+104))) = xz
	*(*int64)(unsafe.Add(a, uint32(T+96))) = xy
	*(*int64)(unsafe.Add(a, uint32(T+88))) = xx
	*(*int64)(unsafe.Add(a, uint32(T+80))) = xw
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dc
	k7 = F + 16
	if k7 == kQ {
		goto o
	}
	dc = dc + f5
	fU = fU + f5
	fV = fV + k6
	kX = f4
	F = k7
	goto fW
gg:
	sy = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f4 = sy
	goto aS
f6:
	f3 = k5
	goto f7
f8:
	sx = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	*(*int32)(unsafe.Add(a, uint32(dh))) = f3
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = sx
	m.G0 = bf + 16
	goto gg
d:
	nr = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < nr {
		goto aW
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ns
	if ns != 0 {
		goto aW
	}
	Fn2144(m, w)
	a = m.M
aW:
	gI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if gI == 0 {
		goto gh
	}
	nt = gI << 3
	if nt+gI != -17 {
		u7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
		Fn12726(m, u7-nt+-8)
		a = m.M
	}
gh:
	gJ = b + 12
	nu = *(*int32)(unsafe.Add(a, uint32(gJ)+4))
	nv = *(*int32)(unsafe.Add(a, uint32(gJ)+8))
	if nv == 0 {
		goto gi
	}
	nw = nv
	bo = nu
gj:
	Fn9357(m, bo+16)
	a = m.M
	nx = bo + 56
	u8 = *(*int32)(unsafe.Add(a, uint32(nx)))
	if u8 == -1 {
		goto gk
	}
	Fn9358(m, nx)
	a = m.M
gk:
	u9 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if u9 != -1 {
		goto gl
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bo+4)))
	va = 0
	vb = *(*int32)(unsafe.Add(a, _consts[0]))
	if va < vb {
		goto gm
	}
	Fn8601(m, dQ)
	a = m.M
x:
	nA = nw + -1
	if nA != 0 {
		nw = nA
		bo = bo + 72
		goto gj
	}
gi:
	vc = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if vc == 0 {
		goto gn
	}
	Fn12725(m, nu)
	a = m.M
gn:
	nB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < nB {
		L = b
		goto n
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = nC
	if nC != 0 {
		L = b
		goto n
	}
	gK = b
	gL = z
	goto D
p:
	tZ = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+24)))
	if tZ == 0 {
		goto y
	}
	ml = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	if ml == 0 {
		goto gp
	}
	Fn10267(m, b+328, ml+8, b+116, bB)
	a = m.M
	t0 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	switch t0 + 1 {
	case 0:
		goto gq
	case 1:
		goto gr
	default:
	}
	yt = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = yt
	yu = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = yu
	yv = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = yv
	yw = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = yw
	yx = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(d))) = yx
	goto d
gs:
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+26)))
	if tK&255 == 1 {
		goto gt
	}
	dy = bW + 4
	mc = dk
gu:
	tL = *(*int32)(unsafe.Add(a, uint32(dy)))
	tM = *(*int32)(unsafe.Add(a, uint32(dy+4)))
	tN = Fn10344(m, b+24, tL, tM)
	a = m.M
	md = mc + -32
	if md != 0 {
		dy = dy + 32
		mc = md
		goto gu
	}
	goto p
gv:
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n2
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+332)) = n2
	x6 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = x6
	*(*int64)(unsafe.Add(a, uint32(b)+340)) = n1
	x7 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = x7
	*(*int64)(unsafe.Add(a, uint32(b)+348)) = n0
	x8 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = x8
	*(*int64)(unsafe.Add(a, uint32(b)+356)) = nZ
	x9 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = x9
	tJ = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = tJ
	ma = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ma {
		goto d
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = mb
	if mb != 0 {
		goto d
	}
	Fn2144(m, ax)
	a = m.M
	goto d
gw:
	nV = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = nY
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+332)) = nY
	x2 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = x2
	*(*int64)(unsafe.Add(a, uint32(b)+340)) = nX
	x3 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = x3
	*(*int64)(unsafe.Add(a, uint32(b)+348)) = nW
	x4 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = x4
	*(*int64)(unsafe.Add(a, uint32(b)+356)) = nV
	x5 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = x5
	tI = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = tI
	goto d
ca:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	k8 = Fn4220(m, 20190240)
	a = m.M
	if k8 != 0 {
		aw = k8
		goto b8
	}
	Fn1777(m, 20193444)
	a = m.M
	w = 0
	goto b9
cb:
	lz = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	if lz == 0 {
		goto gs
	}
	lA = b + 316
	b1 = bW
gx:
	bD = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	s3 = Fn10344(m, b+24, bD, A)
	a = m.M
	if s3 != 0 {
		goto J
	}
	Fn10249(m, b+120, lz+8, b1+16, bB)
	a = m.M
	s4 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	switch s4 + 1 {
	case 0:
		goto gy
	case 1:
		goto gz
	default:
	}
	xX = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = xX
	xY = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = xY
	xZ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = xZ
	x0 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = x0
	x1 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(d))) = x1
	goto d
V:
	ly = li + -32
	if ly == 0 {
		goto p
	}
	bX = bX + 32
	li = ly
	goto cc
W:
	Fn10563(m, b+328, bX)
	a = m.M
	sW = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if sW != 0 {
		goto gv
	}
	b0 = b + 256
	dl = *(*int32)(unsafe.Add(a, uint32(b)+332))
	sX = m.G0
	bC = sX - 48
	m.G0 = bC
	sY = Fn1807(m, w, ax, dl)
	a = m.M
	if -1 < sY {
		nP = 0
		goto gA
	}
	dm = Fn4125(m)
	a = m.M
	if dm == 0 {
		goto gB
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	s0 = *(*int32)(unsafe.Add(a, _consts[5]))
	if s0 == 2 {
		goto gC
	}
	Fn8564(m, bC+47)
	a = m.M
gC:
	s1 = *(*int32)(unsafe.Add(a, _consts[6]))
	if sZ == s1 {
		goto gD
	}
	Fn8565(m, bC+8, dm)
	a = m.M
gE:
	dn = bC + 8
	xC = *(*int64)(unsafe.Add(a, uint32(dn)+24))
	*(*int64)(unsafe.Add(a, uint32(b0)+32)) = xC
	xD = *(*int64)(unsafe.Add(a, uint32(dn)+16))
	*(*int64)(unsafe.Add(a, uint32(b0)+24)) = xD
	xE = *(*int64)(unsafe.Add(a, uint32(dn)+8))
	*(*int64)(unsafe.Add(a, uint32(b0)+16)) = xE
	xF = *(*int64)(unsafe.Add(a, uint32(dn)))
	*(*int64)(unsafe.Add(a, uint32(b0)+8)) = xF
	nP = 1
gA:
	*(*int64)(unsafe.Add(a, uint32(b0))) = nP
	lu = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < lu {
		goto aX
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = lv
	if lv != 0 {
		goto aX
	}
	Fn2144(m, dl)
	a = m.M
aX:
	lw = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < lw {
		goto aY
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = lx
	if lx != 0 {
		goto aY
	}
	Fn2144(m, ax)
	a = m.M
aY:
	m.G0 = bC + 48
	s2 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if s2 != 0 {
		goto gw
	}
	goto V
cd:
	if uint32(bg+-2) < 62 {
		goto gF
	}
	lk = Fn3049(m, bY, bg)
	a = m.M
	if lk != 0 {
		lt = lk
		goto aZ
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	if bY != 0 {
		lj = 0
		sK = Fn3050(m, bY, bg, 1, lj, lj)
		a = m.M
		bZ = sK
		goto F
	}
	if bg == 0 {
		bZ = 20275416
		goto F
	}
	sL = 0
	sM = *(*int32)(unsafe.Add(a, _consts[38]))
	Fn4116(m, sM, 16907861)
	a = m.M
	bZ = sL
	goto F
gG:
	ax = lt
	goto W
gH:
	Fn8571(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	goto gG
gF:
	sN = 0
	ll = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = sN
	if ll != 0 {
		U = ll
		goto e
	}
	sO = 0
	lm = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = sO
	if lm != 0 {
		U = lm
		goto e
	}
	sP = 0
	ln = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[69])) = sP
	if ln != 0 {
		U = ln
		goto e
	}
	sQ = 0
	lo = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[70])) = sQ
	if lo != 0 {
		U = lo
		goto e
	}
	sR = 0
	lp = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, _consts[71])) = sR
	if lp != 0 {
		U = lp
		goto e
	}
	sS = 0
	lq = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, _consts[72])) = sS
	if lq != 0 {
		U = lq
		goto e
	}
	sT = 0
	lr = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, _consts[73])) = sT
	if lr != 0 {
		U = lr
		goto e
	}
	sU = 0
	ls = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = sU
	if ls != 0 {
		U = ls
		goto e
	}
	f7 = Fn12722(m, 40)
	a = m.M
	if f7 == 0 {
		goto gH
	}
	Fn11346(m, f7)
	a = m.M
	U = f7
e:
	sV = Fn11347(m, U, bY, bg, 0)
	a = m.M
	Fn11297(m, U)
	a = m.M
	lt = sV
	goto aZ
gD:
	Fn8570(m, dm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gB:
	Fn8566(m, bC+8)
	a = m.M
	goto gE
J:
	l9 = b1 + 32
	if l9 == bW+dk {
		goto p
	}
	b1 = l9
	goto gx
K:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ge
	dw = b + 164
	lZ = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	gf = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	tB = base.I32_div_u_s(lZ-gf, int32(72))
	if lZ == gf {
		goto gI
	}
	bi = gf
	l4 = tB
gJ:
	Fn9357(m, bi+16)
	a = m.M
	l5 = bi + 56
	tC = *(*int32)(unsafe.Add(a, uint32(l5)))
	if tC == -1 {
		goto gK
	}
	Fn9358(m, l5)
	a = m.M
gK:
	tD = *(*int32)(unsafe.Add(a, uint32(bi)))
	if tD != -1 {
		goto gL
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bi+4)))
	tE = 0
	tF = *(*int32)(unsafe.Add(a, _consts[0]))
	if tE < tF {
		goto gM
	}
	Fn8601(m, dx)
	a = m.M
z:
	l8 = l4 + -1
	if l8 != 0 {
		bi = bi + 72
		l4 = l8
		goto gJ
	}
gI:
	tG = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	if tG == 0 {
		goto gN
	}
	tH = *(*int32)(unsafe.Add(a, uint32(dw)))
	Fn12725(m, tH)
	a = m.M
gN:
	goto J
gO:
	ge = H + 72
	goto K
gz:
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+128))
	tq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = tq
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dr
	lR = lQ * 72
	lS = dr + lR
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = lS
	if lQ == 0 {
		ge = dr
		goto K
	}
	H = dr
	lT = lR
gP:
	lU = *(*int32)(unsafe.Add(a, uint32(H+56)))
	if lU == -2 {
		goto gO
	}
	xP = *(*int64)(unsafe.Add(a, uint32(H+60)))
	*(*int64)(unsafe.Add(a, uint32(lA))) = xP
	tr = *(*int32)(unsafe.Add(a, uint32(H+68)))
	*(*int32)(unsafe.Add(a, uint32(lA)+8)) = tr
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = lU
	xQ = *(*int64)(unsafe.Add(a, uint32(H)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = xQ
	xR = *(*int64)(unsafe.Add(a, uint32(H)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = xR
	xS = *(*int64)(unsafe.Add(a, uint32(H)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = xS
	xT = *(*int64)(unsafe.Add(a, uint32(H)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = xT
	xU = *(*int64)(unsafe.Add(a, uint32(H)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = xU
	xV = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = xV
	xW = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = xW
	ay = b + 256
	if A != 0 {
		goto gQ
	}
	dt = 1
a0:
	lV = *(*int32)(unsafe.Add(a, uint32(ay)+56))
	if lV == -1 {
		goto gR
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(ay)+64))
	if f9 != lV {
		goto gS
	}
	Fn10260(m, b+312)
	a = m.M
gS:
	*(*int32)(unsafe.Add(a, uint32(ay)+64)) = f9 + 1
	ts = *(*int32)(unsafe.Add(a, uint32(ay)+60))
	du = ts + f9<<4
	*(*int32)(unsafe.Add(a, uint32(du)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(du)+8)) = dt
	*(*int32)(unsafe.Add(a, uint32(du)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(du))) = 0
gT:
	base.MemoryCopy(m, b+328, ay, int32(72))
	ga = *(*int32)(unsafe.Add(a, uint32(b)+20))
	tt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ga != tt {
		goto a1
	}
	dv = b + 12
	tu = m.G0
	bh = tu - 16
	m.G0 = bh
	gb = 4
	lW = *(*int32)(unsafe.Add(a, uint32(dv)))
	tv = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	lX = lW << 1
	if uint32(gb) < uint32(lX) {
		goto gU
	}
	gc = gb
gV:
	Fn8635(m, bh+gb, lW, tv, gc, 8, 72)
	a = m.M
	tw = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if tw != 1 {
		goto gW
	}
	tx = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	ty = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	Fn8633(m, tx, ty)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gy:
	do = *(*int32)(unsafe.Add(a, uint32(b)+124))
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+16)))
	if s5 == 0 {
		goto gX
	}
	if -1 < A {
		goto gY
	}
	s6 = 0
	s7 = *(*int32)(unsafe.Add(a, _consts[38]))
	Fn4116(m, s7, 16907809)
	a = m.M
	b2 = s6
L:
	if b2 != 0 {
		b3 = b2
		goto a2
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	b4 = b + 328
	tk = m.G0
	bE = tk - 48
	m.G0 = bE
	tl = Fn1807(m, z, b3, do)
	a = m.M
	if -1 < tl {
		nQ = 0
		goto gZ
	}
	dp = Fn4125(m)
	a = m.M
	if dp == 0 {
		goto g0
	}
	tm = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	tn = *(*int32)(unsafe.Add(a, _consts[5]))
	if tn == 2 {
		goto g1
	}
	Fn8564(m, bE+47)
	a = m.M
g1:
	to = *(*int32)(unsafe.Add(a, _consts[6]))
	if tm == to {
		goto g2
	}
	Fn8565(m, bE+8, dp)
	a = m.M
g3:
	dq = bE + 8
	xG = *(*int64)(unsafe.Add(a, uint32(dq)+24))
	*(*int64)(unsafe.Add(a, uint32(b4)+32)) = xG
	xH = *(*int64)(unsafe.Add(a, uint32(dq)+16))
	*(*int64)(unsafe.Add(a, uint32(b4)+24)) = xH
	xI = *(*int64)(unsafe.Add(a, uint32(dq)+8))
	*(*int64)(unsafe.Add(a, uint32(b4)+16)) = xI
	xJ = *(*int64)(unsafe.Add(a, uint32(dq)))
	*(*int64)(unsafe.Add(a, uint32(b4)+8)) = xJ
	nQ = 1
gZ:
	*(*int64)(unsafe.Add(a, uint32(b4))) = nQ
	lM = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < lM {
		goto a3
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = lN
	if lN != 0 {
		goto a3
	}
	Fn2144(m, do)
	a = m.M
a3:
	lO = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < lO {
		goto a4
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = lP
	if lP != 0 {
		goto a4
	}
	Fn2144(m, b3)
	a = m.M
a4:
	m.G0 = bE + 48
	xK = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if xK != 1 {
		goto J
	}
	nR = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = nU
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+332)) = nU
	xL = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = xL
	*(*int64)(unsafe.Add(a, uint32(b)+340)) = nT
	xM = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = xM
	*(*int64)(unsafe.Add(a, uint32(b)+348)) = nS
	xN = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = xN
	*(*int64)(unsafe.Add(a, uint32(b)+356)) = nR
	xO = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = xO
	tp = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = tp
	goto d
gX:
	if uint32(A+-2) < 62 {
		goto g4
	}
	lC = Fn3049(m, bD, A)
	a = m.M
	if lC != 0 {
		lL = lC
		goto a5
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gY:
	if bD != 0 {
		lB = 0
		s8 = Fn3050(m, bD, A, 1, lB, lB)
		a = m.M
		b2 = s8
		goto L
	}
	if A == 0 {
		b2 = 20275416
		goto L
	}
	s9 = 0
	ta = *(*int32)(unsafe.Add(a, _consts[38]))
	Fn4116(m, ta, 16907861)
	a = m.M
	b2 = s9
	goto L
g5:
	b3 = lL
	goto a2
g6:
	Fn8571(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	goto g5
g4:
	tb = 0
	lD = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = tb
	if lD != 0 {
		V = lD
		goto f
	}
	tc = 0
	lE = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = tc
	if lE != 0 {
		V = lE
		goto f
	}
	td = 0
	lF = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[69])) = td
	if lF != 0 {
		V = lF
		goto f
	}
	te = 0
	lG = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[70])) = te
	if lG != 0 {
		V = lG
		goto f
	}
	tf = 0
	lH = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, _consts[71])) = tf
	if lH != 0 {
		V = lH
		goto f
	}
	tg = 0
	lI = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, _consts[72])) = tg
	if lI != 0 {
		V = lI
		goto f
	}
	th = 0
	lJ = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, _consts[73])) = th
	if lJ != 0 {
		V = lJ
		goto f
	}
	ti = 0
	lK = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = ti
	if lK != 0 {
		V = lK
		goto f
	}
	f8 = Fn12722(m, 40)
	a = m.M
	if f8 == 0 {
		goto g6
	}
	Fn11346(m, f8)
	a = m.M
	V = f8
f:
	tj = Fn11347(m, V, bD, A, 0)
	a = m.M
	Fn11297(m, V)
	a = m.M
	lL = tj
	goto a5
g2:
	Fn8570(m, dp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g0:
	Fn8566(m, bE+8)
	a = m.M
	goto g3
g7:
	ge = lS
	goto K
g8:
	Fn8633(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g9:
	Fn8633(m, 1, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gQ:
	ds = Fn12722(m, A)
	a = m.M
	if ds == 0 {
		goto g9
	}
	if A == 0 {
		dt = ds
		goto a0
	}
	base.MemoryCopy(m, ds, bD, A)
	dt = ds
	goto a0
gR:
	bF = Fn12722(m, 48)
	a = m.M
	if bF == 0 {
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = dt
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	*(*int32)(unsafe.Add(a, uint32(ay)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(ay)+60)) = bF
	*(*int32)(unsafe.Add(a, uint32(ay)+56)) = 3
	goto gT
a1:
	gd = 72
	tA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, tA+ga*gd, b+328, gd)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ga + 1
	lY = lT + -72
	if lY != 0 {
		H = H + gd
		lT = lY
		goto gP
	}
	goto g7
gU:
	gc = lX
	goto gV
gW:
	tz = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	*(*int32)(unsafe.Add(a, uint32(dv))) = gc
	*(*int32)(unsafe.Add(a, uint32(dv)+4)) = tz
	m.G0 = bh + 16
	goto a1
gL:
	Fn9645(m, bi)
	a = m.M
	goto z
gM:
	l6 = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < l6 {
		goto z
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = l7
	if l7 != 0 {
		goto z
	}
	Fn2144(m, dx)
	a = m.M
	goto z
gt:
	b5 = bW + 16
	me = dk
ha:
	mf = *(*int32)(unsafe.Add(a, uint32(b5+-12)))
	az = *(*int32)(unsafe.Add(a, uint32(b5+-8)))
	tO = Fn10344(m, b+24, mf, az)
	a = m.M
	if tO != 0 {
		goto a6
	}
	W = b + 328
	tP = 19576832
	tQ = m.G0
	bG = tQ - 32
	m.G0 = bG
	mg = bG + 16
	Fn10559(m, mg, b5)
	a = m.M
	Fn10560(m, bG, mg)
	a = m.M
	if az != 0 {
		goto hb
	}
	gg = 1
a7:
	bH = Fn12722(m, 48)
	a = m.M
	if bH == 0 {
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = gg
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	*(*int32)(unsafe.Add(a, uint32(W)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(W)+60)) = bH
	*(*int32)(unsafe.Add(a, uint32(W)+56)) = 3
	ya = *(*int64)(unsafe.Add(a, uint32(bG)))
	*(*int64)(unsafe.Add(a, uint32(W))) = ya
	yb = *(*int64)(unsafe.Add(a, uint32(bG)+8))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = yb
	yc = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = yc
	yd = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = yd
	ye = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(W)+32)) = ye
	yf = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(W)+40)) = yf
	yg = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(W)+48)) = yg
	m.G0 = bG + 32
	gh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	tR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if gh != tR {
		goto a8
	}
	dA = b + 12
	tS = m.G0
	bj = tS - 16
	m.G0 = bj
	gi = 4
	mh = *(*int32)(unsafe.Add(a, uint32(dA)))
	tT = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	mi = mh << 1
	if uint32(gi) < uint32(mi) {
		goto hd
	}
	gj = gi
he:
	Fn8635(m, bj+gi, mh, tT, gj, 8, 72)
	a = m.M
	tU = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if tU != 1 {
		goto hf
	}
	tV = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	tW = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	Fn8633(m, tV, tW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hg:
	goto p
a6:
	mk = me + -32
	if mk != 0 {
		b5 = b5 + 32
		me = mk
		goto ha
	}
	goto hg
hc:
	Fn8633(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hh:
	Fn8633(m, 1, az)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hb:
	dz = Fn12722(m, az)
	a = m.M
	if dz == 0 {
		goto hh
	}
	if az == 0 {
		gg = dz
		goto a7
	}
	base.MemoryCopy(m, dz, mf, az)
	gg = dz
	goto a7
a8:
	tY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	mj = 72
	base.MemoryCopy(m, tY+gh*mj, b+328, mj)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gh + 1
	goto a6
hd:
	gj = mi
	goto he
hf:
	tX = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	*(*int32)(unsafe.Add(a, uint32(dA))) = gj
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = tX
	m.G0 = bj + 16
	goto a8
y:
	uz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uz == 0 {
		goto hi
	}
	uA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = uA
	yy = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = yy
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	mC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < mC {
		goto a9
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = mD
	if mD != 0 {
		goto a9
	}
	Fn2144(m, w)
	a = m.M
a9:
	gs = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if gs == 0 {
		goto hj
	}
	mE = gs << 3
	if mE+gs != -17 {
		uB = *(*int32)(unsafe.Add(a, uint32(b)+24))
		Fn12726(m, uB-mE+-8)
		a = m.M
	}
hj:
	mF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < mF {
		goto ba
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = mG
	if mG != 0 {
		goto ba
	}
	Fn2144(m, z)
	a = m.M
ba:
	mH = *(*int32)(unsafe.Add(a, uint32(b)+184))
	mI = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if mI == 0 {
		goto hk
	}
	gt = mH
	mJ = mI
hl:
	dK = *(*int32)(unsafe.Add(a, uint32(gt)))
	uC = 0
	uD = *(*int32)(unsafe.Add(a, _consts[0]))
	if uC < uD {
		goto hm
	}
	Fn8601(m, dK)
	a = m.M
M:
	mM = mJ + -1
	if mM != 0 {
		gt = gt + 4
		mJ = mM
		goto hl
	}
hk:
	uE = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if uE == 0 {
		Z = b
		goto a
	}
	Fn12726(m, mH)
	a = m.M
	Z = b
	goto a
hn:
	ux = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(b+120)))
	uy = *(*int32)(unsafe.Add(a, _consts[0]))
	if ux < uy {
		goto ho
	}
	Fn8601(m, dJ)
	a = m.M
hp:
	goto y
gr:
	un = *(*int32)(unsafe.Add(a, uint32(b)+332))
	mv = *(*int32)(unsafe.Add(a, uint32(b)+336))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+340))
	uo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(bK) <= uint32(uo-dG) {
		goto hq
	}
	dH = b + 12
	up = m.G0
	bk = up - 16
	m.G0 = bk
	gm = bK + dG
	if uint32(bK) <= uint32(gm) {
		goto hr
	}
	mw = 0
	Fn8633(m, mw, mw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gq:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b6
	t1 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	t2 = int32(*(*uint8)(unsafe.Add(a, uint32(t1)+87)))
	if t2&32 != 0 {
		goto hs
	}
	mm = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < mm {
		goto ht
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = mm + 1
ht:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b6
	t3 = m.G0
	X = t3 - 32
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(X))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = 19576592
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = b + 256
	n3 = 32
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(n3)%64) | base.I64_extend_i32_u(X+8)
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(n3)%64) | base.I64_extend_i32_u(X)
	Fn8594(m, 16780435, X+16, 19580428)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gp:
	Fn8672(m, 19631636, 43, 19580412)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hs:
	if z == 0 {
		goto bb
	}
	gk = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if b6 == 0 {
		goto hu
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(gk+84)))
	if t4&536870912 != 0 {
		goto hv
	}
hu:
	if gk == 20193232 {
		goto hw
	}
	t5 = Fn2627(m, gk, 20193232)
	a = m.M
	if t5 == 0 {
		goto bb
	}
hw:
	t6 = *(*int32)(unsafe.Add(a, _consts[49]))
	Fn4116(m, t6, 16792923)
	a = m.M
	gl = -1
bc:
	if -1 < gl {
		goto hn
	}
	t8 = 0
	t9 = *(*int32)(unsafe.Add(a, _consts[50]))
	mn = t9 + 88
	dB = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = t8
	if dB == 0 {
		goto hx
	}
	ua = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	ub = *(*int32)(unsafe.Add(a, _consts[5]))
	if ub == 2 {
		goto hy
	}
	uc = 0
	ud = m.G0
	bI = ud - 16
	m.G0 = bI
	mo = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = uc
	mp = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = mp
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = mo
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = b + 447
	ue = *(*int32)(unsafe.Add(a, _consts[5]))
	if ue != 2 {
		goto hz
	}
	Fn4273(m, mp)
	a = m.M
	uf = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = mo
	ug = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if ug == uf {
		goto bd
	}
	Fn8563(m)
	a = m.M
bd:
	m.G0 = bI + 16
hy:
	uh = *(*int32)(unsafe.Add(a, _consts[6]))
	if ua == uh {
		goto b6
	}
	dC = b + 408
	mq = 0
	ui = m.G0
	mr = 48
	G = ui - mr
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = dB
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(G)+8)) = uint8(mq)
	*(*uint8)(unsafe.Add(a, uint32(G)+36)) = uint8(mq)
	uj = 1
	*(*uint8)(unsafe.Add(a, uint32(G)+47)) = uint8(uj)
	Fn11411(m, G+36, G+47)
	a = m.M
	yh = *(*int64)(unsafe.Add(a, uint32(G)+32))
	*(*int64)(unsafe.Add(a, uint32(dC)+24)) = yh
	yi = *(*int64)(unsafe.Add(a, uint32(G)+24))
	*(*int64)(unsafe.Add(a, uint32(dC)+16)) = yi
	yj = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(dC)+8)) = yj
	yk = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(dC))) = yk
	m.G0 = G + mr
hA:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	dE = b + 408
	yl = *(*int64)(unsafe.Add(a, uint32(dE)))
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = yl
	ym = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = ym
	yn = *(*int64)(unsafe.Add(a, uint32(dE)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = yn
	yo = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = yo
	yp = *(*int64)(unsafe.Add(a, uint32(dE)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = yp
	yq = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = yq
	yr = *(*int64)(unsafe.Add(a, uint32(dE)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = yr
	ys = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = ys
	uk = *(*int32)(unsafe.Add(a, uint32(b)+288))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = uk
	ul = 0
	dF = *(*int32)(unsafe.Add(a, uint32(b+120)))
	um = *(*int32)(unsafe.Add(a, _consts[0]))
	if ul < um {
		goto hB
	}
	Fn8601(m, dF)
	a = m.M
hC:
	goto d
hv:
	t7 = Fn1825(m, z, b6, 1, 0)
	a = m.M
	gl = t7
	goto bc
bb:
	Fn4147(m, 16960634, 4369)
	a = m.M
	gl = -1
	goto bc
hx:
	bJ = b + 408
	dD = Fn12722(m, 8)
	a = m.M
	if dD != 0 {
		goto hD
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hz:
	Fn11406(m, bI+4)
	a = m.M
	goto bd
hD:
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(dD))) = 19765396
	ms = 0
	*(*uint8)(unsafe.Add(a, uint32(bJ)+28)) = uint8(ms)
	*(*int32)(unsafe.Add(a, uint32(bJ)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(bJ)+20)) = dD
	*(*int32)(unsafe.Add(a, uint32(bJ)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(bJ)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(ms)
	goto hA
hB:
	mt = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < mt {
		goto be
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = mu
	if mu != 0 {
		goto be
	}
	Fn2144(m, dF)
	a = m.M
be:
	goto hC
N:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gr + bK
	if un == 0 {
		goto y
	}
	Fn12726(m, mv)
	a = m.M
	goto y
bf:
	mz = bK * 72
	if mz == 0 {
		gr = dI
		goto N
	}
	uw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, uw+dI*72, mv, mz)
	gr = dI
	goto N
hq:
	if bK == 0 {
		gr = dG
		goto N
	}
	dI = dG
	goto bf
hE:
	uv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dI = uv
	goto bf
hr:
	gn = 4
	mx = *(*int32)(unsafe.Add(a, uint32(dH)))
	uq = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	my = mx << 1
	if uint32(gm) < uint32(my) {
		goto hF
	}
	gp = gm
hG:
	if uint32(gp) < uint32(gn) {
		goto hH
	}
	gq = gp
hI:
	Fn8635(m, bk+gn, mx, uq, gq, 8, 72)
	a = m.M
	ur = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if ur != 1 {
		goto hJ
	}
	us = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	ut = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	Fn8633(m, us, ut)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hF:
	gp = my
	goto hG
hH:
	gq = gn
	goto hI
hJ:
	uu = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	*(*int32)(unsafe.Add(a, uint32(dH))) = gq
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = uu
	m.G0 = bk + 16
	goto hE
ho:
	mA = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < mA {
		goto bg
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = mB
	if mB != 0 {
		goto bg
	}
	Fn2144(m, dJ)
	a = m.M
bg:
	goto hp
hi:
	mN = b + 328
	gu = b + 180
	mO = 19580444
	uF = m.G0
	Y = uF - 48
	m.G0 = Y
	uG = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(gu)+8))
	*(*int32)(unsafe.Add(a, uint32(Y))) = b7
	gw = Fn2567(m, b7)
	a = m.M
	if gw == 0 {
		goto hK
	}
	if b7 == 0 {
		goto hL
	}
	mP = b7 << 2
	gx = mP
	gy = gw + 16
	dL = 0
	gz = gv
hM:
	if gx != 0 {
		goto hN
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = dL
	mS = dL
hO:
	if b7 != mS {
		goto hP
	}
hL:
	mT = 0
	*(*int32)(unsafe.Add(a, uint32(mN))) = mT
	*(*int32)(unsafe.Add(a, uint32(mN)+4)) = gw
	if uG == mT {
		goto hQ
	}
	Fn12725(m, gv)
	a = m.M
hQ:
	m.G0 = Y + 48
	uJ = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if uJ != 1 {
		goto hR
	}
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n7
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+332)) = n7
	yz = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = yz
	*(*int64)(unsafe.Add(a, uint32(b)+340)) = n6
	yA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = yA
	*(*int64)(unsafe.Add(a, uint32(b)+348)) = n5
	yB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = yB
	*(*int64)(unsafe.Add(a, uint32(b)+356)) = n4
	yC = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = yC
	uK = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = uK
	mU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < mU {
		goto bh
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = mV
	if mV != 0 {
		goto bh
	}
	Fn2144(m, w)
	a = m.M
bh:
	uL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	gC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if gC == 0 {
		goto bi
	}
	mW = gC << 3
	if mW+gC == -17 {
		goto bi
	}
	Fn12725(m, uL-mW+-8)
	a = m.M
bi:
	gD = b + 12
	mX = *(*int32)(unsafe.Add(a, uint32(gD)+4))
	mY = *(*int32)(unsafe.Add(a, uint32(gD)+8))
	if mY == 0 {
		goto hS
	}
	mZ = mY
	bl = mX
hT:
	Fn9357(m, bl+16)
	a = m.M
	m0 = bl + 56
	uM = *(*int32)(unsafe.Add(a, uint32(m0)))
	if uM == -1 {
		goto hU
	}
	Fn9358(m, m0)
	a = m.M
hU:
	uN = *(*int32)(unsafe.Add(a, uint32(bl)))
	if uN != -1 {
		goto hV
	}
	dM = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	uO = 0
	uP = *(*int32)(unsafe.Add(a, _consts[0]))
	if uO < uP {
		goto hW
	}
	Fn8601(m, dM)
	a = m.M
A:
	m3 = mZ + -1
	if m3 != 0 {
		mZ = m3
		bl = bl + 72
		goto hT
	}
hS:
	uQ = *(*int32)(unsafe.Add(a, uint32(gD)))
	if uQ == 0 {
		goto hX
	}
	Fn12725(m, mX)
	a = m.M
hX:
	m4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < m4 {
		Z = b
		goto a
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = m5
	if m5 != 0 {
		Z = b
		goto a
	}
	Fn2144(m, z)
	a = m.M
	Z = b
	goto a
hm:
	mK = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < mK {
		goto M
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = mL
	if mL != 0 {
		goto M
	}
	Fn2144(m, dK)
	a = m.M
	goto M
hP:
	Fn8840(m, Y, Y+4, 19579554, 223, mO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hK:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hY:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = gA
	if gB == gv+mP {
		mS = gA
		goto hO
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = 0
	uI = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = uI
	Fn8859(m, Y+8)
	a = m.M
	Fn8594(m, 19579444, 221, mO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hN:
	uH = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = uH
	mQ = 4
	gA = dL + 1
	gB = gz + mQ
	mR = gx + -4
	if mR != 0 {
		gx = mR
		gy = gy + mQ
		dL = gA
		gz = gB
		goto hM
	}
	goto hY
hR:
	m6 = b + 256
	uR = *(*int32)(unsafe.Add(a, uint32(b)+332))
	dN = Fn2567(m, 2)
	a = m.M
	if dN != 0 {
		goto hZ
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hV:
	Fn9645(m, bl)
	a = m.M
	goto A
hW:
	m1 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < m1 {
		goto A
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = m2
	if m2 != 0 {
		goto A
	}
	Fn2144(m, dM)
	a = m.M
	goto A
h0:
	uS = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if uS != 1 {
		goto h1
	}
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ob
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+332)) = ob
	yD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = yD
	*(*int64)(unsafe.Add(a, uint32(b)+340)) = oa
	yE = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = yE
	*(*int64)(unsafe.Add(a, uint32(b)+348)) = n9
	yF = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = yF
	*(*int64)(unsafe.Add(a, uint32(b)+356)) = n8
	yG = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = yG
	uT = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = uT
	m7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < m7 {
		goto bj
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = m8
	if m8 != 0 {
		goto bj
	}
	Fn2144(m, w)
	a = m.M
bj:
	uU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	gE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if gE == 0 {
		goto bk
	}
	m9 = gE << 3
	if m9+gE == -17 {
		goto bk
	}
	Fn12725(m, uU-m9+-8)
	a = m.M
bk:
	gF = b + 12
	na = *(*int32)(unsafe.Add(a, uint32(gF)+4))
	nb = *(*int32)(unsafe.Add(a, uint32(gF)+8))
	if nb == 0 {
		goto h2
	}
	nc = nb
	bm = na
h3:
	Fn9357(m, bm+16)
	a = m.M
	nd = bm + 56
	uV = *(*int32)(unsafe.Add(a, uint32(nd)))
	if uV == -1 {
		goto h4
	}
	Fn9358(m, nd)
	a = m.M
h4:
	uW = *(*int32)(unsafe.Add(a, uint32(bm)))
	if uW != -1 {
		goto h5
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bm+4)))
	uX = 0
	uY = *(*int32)(unsafe.Add(a, _consts[0]))
	if uX < uY {
		goto h6
	}
	Fn8601(m, dO)
	a = m.M
B:
	ng = nc + -1
	if ng != 0 {
		nc = ng
		bm = bm + 72
		goto h3
	}
h2:
	uZ = *(*int32)(unsafe.Add(a, uint32(gF)))
	if uZ == 0 {
		goto h7
	}
	Fn12725(m, na)
	a = m.M
h7:
	Z = b
	goto a
hZ:
	*(*int32)(unsafe.Add(a, uint32(dN)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(dN)+16)) = uR
	*(*int32)(unsafe.Add(a, uint32(m6)+4)) = dN
	*(*int32)(unsafe.Add(a, uint32(m6))) = 0
	goto h0
h1:
	u0 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = u0
	nh = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < nh {
		goto bl
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ni
	if ni != 0 {
		goto bl
	}
	Fn2144(m, w)
	a = m.M
bl:
	u1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	gG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if gG == 0 {
		goto bm
	}
	nj = gG << 3
	if nj+gG == -17 {
		goto bm
	}
	Fn12725(m, u1-nj+-8)
	a = m.M
bm:
	gH = b + 12
	nk = *(*int32)(unsafe.Add(a, uint32(gH)+4))
	nl = *(*int32)(unsafe.Add(a, uint32(gH)+8))
	if nl == 0 {
		goto h8
	}
	nm = nl
	bn = nk
h9:
	Fn9357(m, bn+16)
	a = m.M
	nn = bn + 56
	u2 = *(*int32)(unsafe.Add(a, uint32(nn)))
	if u2 == -1 {
		goto ia
	}
	Fn9358(m, nn)
	a = m.M
ia:
	u3 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if u3 != -1 {
		goto ib
	}
	dP = *(*int32)(unsafe.Add(a, uint32(bn+4)))
	u4 = 0
	u5 = *(*int32)(unsafe.Add(a, _consts[0]))
	if u4 < u5 {
		goto ic
	}
	Fn8601(m, dP)
	a = m.M
C:
	nq = nm + -1
	if nq != 0 {
		nm = nq
		bn = bn + 72
		goto h9
	}
h8:
	u6 = *(*int32)(unsafe.Add(a, uint32(gH)))
	if u6 == 0 {
		goto id
	}
	Fn12725(m, nk)
	a = m.M
id:
	Z = b
	goto a
h5:
	Fn9645(m, bm)
	a = m.M
	goto B
h6:
	ne = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < ne {
		goto B
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = nf
	if nf != 0 {
		goto B
	}
	Fn2144(m, dO)
	a = m.M
	goto B
ib:
	Fn9645(m, bn)
	a = m.M
	goto C
ic:
	no = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < no {
		goto C
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = np
	if np != 0 {
		goto C
	}
	Fn2144(m, dP)
	a = m.M
	goto C
gl:
	Fn9645(m, bo)
	a = m.M
	goto x
gm:
	ny = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < ny {
		goto x
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = nz
	if nz != 0 {
		goto x
	}
	Fn2144(m, dQ)
	a = m.M
	goto x
bQ:
	nG = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < nG {
		goto E
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = nH
	if nH != 0 {
		goto E
	}
	Fn2144(m, dR)
	a = m.M
	goto E
}
func Fn10883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b4, qR, e, F, qS, ie, ft, do, ac, ig, ih, qT, ad, ii, ij, qU int32
	var ik, il, im, in, dp, dq, qV, qW, io, aU, ip, iq, ir, is, it, fu int32
	var iu, qX, iv, qY, bk, qZ, iw, fv, q0, ix, fw, iy, dr, fx, iz, fy int32
	var iA, iB, iC, bl, iD, q1, q2, ds, q3, q4, iE, iF, iG, q5, iH, iI int32
	var iJ, dt, q6, iK, du, b5, iL, q7, fz, q8, q9, iM, ra, bm, rb, rc int32
	var iN, b6, rd, cI, re, rf, iO, iP, iQ, b7, iR, dv, iS, bn, rg, rh int32
	var ri, fA, iT, iU, iV, iW, iX, iY, iZ, i0, d, b8, b, w, n, t int32
	var i1, rj, dw, rk, i2, b9, rl, r, u, i3, rm, W, cJ, cK, cL, cM int32
	var fB, i4, i5, i6, i7, rn, i8, i9, ja, fC, fD, fE, fF, bo, fG, fH int32
	var fI, fJ, am, jb, fK, ro, bp, fL, rp, rq, rr, jc, jd, ca, rs, je int32
	var jf, rt, jg, ru, jh, ji, rv, jj, jk, jl, rw, cN, jm, jn, jo, dx int32
	var dy, cb, rx, ry, jp, rz, rA, jq, cc, rB, rC, rD, rE, cd, jr, js int32
	var rF, rG, rH, rI, jt, rJ, ju, G, rK, ce, dz, jv, dA, jw, jx, rL int32
	var rM, E, fM, cf, fN, cO, cP, cQ, fO, rN, rO, cR, rP, dB, jy, rQ int32
	var dC, dD, rR, rS, cS, rT, jz, dE, jA, jB, fP, fQ, cg, rU, dF, dG int32
	var rV, rW, cT, rX, jC, dH, fR, jD, jE, fS, dI, fT, ch, bq, dJ, rY int32
	var rZ, jF, dK, r0, r1, r2, r3, ci, jG, jH, r4, r5, r6, r7, jI, r8 int32
	var jJ, H, r9, cj, dL, jK, sa, sb, sc, sd, dM, cU, se, sf, dN, cV int32
	var ae, cW, sg, sh, jL, jM, aV, br, X, jN, jO, jP, si, sj, sk, fU int32
	var jQ, jR, dO, bs, bt, bu, bv, fV, dP, dQ, fW, fX, fY, fZ, jS, aW int32
	var dR, Y, I, Z, aX, bw, sl, af, ck, jT, jU, f0, sm, jV, cl, sn int32
	var so, sp, dS, jW, jX, dT, sq, sr, f1, cm, f2, jY, jZ, j0, j1, f3 int32
	var ss, j2, f4, j3, st, su, sv, sw, sx, sy, sz, j4, dU, dV, dW, dX int32
	var p, cn, an, J, K, L, N, sA, sB, sC, sD, sE, sF, ag, j5, sG int32
	var j6, j7, j8, sH, sI, f5, sJ, dY, sK, bx, f6, j9, sL, ka, f7, sM int32
	var sN, sO, sP, sQ, kb, sR, sS, kc, f8, sT, sU, sV, sW, f9, sX, dZ int32
	var sY, by, ga, kd, sZ, ke, gb, kf, s0, s1, s2, s3, s4, s5, kg, cX int32
	var s6, d0, d1, s7, bz, gc, kh, gd, ki, s8, kj, ge, gf, s9, ta, tb int32
	var tc, td, te, tf, kk, gg, kl, gh, gi, km, kn, ko, d2, kp, kq, tg int32
	var th, kr, gj, ks, kt, cY, co, d3, ti, cp, ku, tj, d4, tk, tl, tm int32
	var d5, kv, kw, kx, ky, tn, to, kz, cZ, tp, d6, d7, tq, bA, gk, kA int32
	var gl, kB, tr, kC, gm, gn, ts, tt, tu, tv, tw, tx, ty, kD, gp, kE int32
	var gq, gr, kF, kG, kH, d8, kI, kJ, tz, tA, kK, gs, kL, kM, c0, tB int32
	var kN, tC, kO, tD, tE, gt, tF, d9, tG, bB, gu, kP, tH, kQ, gv, tI int32
	var tJ, tK, tL, tM, kR, kS, bC, aY, ea, bD, tN, gw, tO, tP, q, kT int32
	var D, kU, kV, tQ, gx, kW, kX, eb, kY, kZ, k0, tR, tS, c1, ec, tT int32
	var cq, tU, ed, tV, tW, tX, ee, k1, k2, k3, k4, tY, k5, k6, tZ, gy int32
	var c2, t0, ef, eg, t1, bE, gz, k7, gA, k8, t2, k9, gB, gC, t3, t4 int32
	var t5, t6, t7, t8, t9, la, gD, lb, gE, gF, lc, ld, le, lf, lg, gG int32
	var gH, ua, bF, gI, lh, ub, li, gJ, uc, ud, ue, uf, ug, gK, eh, lj int32
	var lk, ei, ll, gL, lm, uh, ui, ln, lo, gM, lp, lq, c3, c4, c5, lr int32
	var ls, lt, lu, uj, aZ, uk, lv, ej, ul, lw, lx, R, ly, lz, lA, gN int32
	var lB, um, lC, a0, un, bG, lD, lE, lF, gO, uo, lG, ek, up, uq, el int32
	var lH, lI, em, lJ, en, ur, bH, gP, lK, us, lL, gQ, ut, uu, uv, uw int32
	var ux, eo, lM, cr, lN, ep, gR, lO, lP, lQ, uy, gS, uz, eq, uA, bI int32
	var gT, lR, uB, lS, gU, uC, uD, uE, uF, gV, uG, lT, gW, c6, c7, c8 int32
	var er, lU, gX, uH, bJ, lV, lW, uI, uJ, es, uK, uL, lX, lY, lZ, uM int32
	var uN, l4, l5, l6, l7, l8, l9, ma, cs, ct, cu, uO, mb, uP, uQ, mc int32
	var c9, uR, et, eu, uS, bK, gY, md, gZ, me, uT, mf, g0, g1, uU, uV int32
	var uW, uX, uY, uZ, u0, mg, g2, mh, g3, g4, mi, mj, mk, ev, ml, mm int32
	var u1, u2, mn, g5, mo, mp, aF, u3, u4, mq, u5, ao, g6, u6, u7, u8 int32
	var u9, g7, ap, va, vb, mr, ew, vc, vd, ve, vf, cv, ms, mt, vg, vh int32
	var vi, vj, ex, mu, vk, mv, O, vl, ey, mw, vm, vn, ez, vo, mx, my int32
	var vp, vq, mz, mA, mB, mC, mD, mE, g8, mF, mG, mH, eA, mI, mJ, mK int32
	var z, A, B, C, eB, mL, mM, vr, a1, vs, vt, vu, vv, eC, eD, vw int32
	var vx, mN, a2, mO, mP, mQ, mR, mS, g9, mT, vy, mU, vz, aa, vA, vB int32
	var vC, vD, bL, mV, mW, da, cw, vE, cx, mX, vF, eE, vG, vH, vI, eF int32
	var mY, mZ, m0, m1, vJ, m2, vK, ha, vL, eG, vM, bM, hb, m3, vN, m4 int32
	var hc, m5, vO, vP, vQ, vR, vS, aG, vT, vU, m6, vV, aq, hd, vW, vX int32
	var vY, vZ, he, v0, v1, m7, eH, v2, v3, v4, v5, cy, m8, m9, v6, v7 int32
	var v8, v9, eI, na, wa, nb, P, wb, cz, eJ, nc, wc, wd, eK, we, nd int32
	var ne, wf, wg, nf, ng, wh, hf, db, wi, eL, eM, wj, bN, hg, nh, hh int32
	var ni, wk, nj, hi, hj, wl, wm, wn, wo, wp, wq, wr, nk, hk, nl, hl int32
	var hm, nm, nn, no, ws, wt, eN, np, nq, nr, ns, eO, wu, bO, hn, nt int32
	var wv, nu, ho, ww, wx, wy, wz, wA, eP, nv, cA, nw, nx, hp, eQ, ny int32
	var nz, nA, hq, nB, bP, bQ, bR, nC, nD, nE, nF, wB, wC, wD, nG, wE int32
	var wF, nH, nI, nJ, nK, hr, wG, eR, wH, bS, hs, nL, wI, nM, ht, wJ int32
	var wK, wL, wM, wN, ar, wO, Q, S, T, U, nN, s, c, ab, a3, hu int32
	var nO, nP, nQ, nR, as, bT, nS, nT, nU, wP, wQ, a4, wR, hv, wS, wT int32
	var aH, nV, bU, nW, dc, wU, y, wV, wW, dd, ah, de, wX, wY, nX, o int32
	var V, eS, wZ, hw, hx, nY, nZ, x, a5, cB, w0, df, dg, eT, n0, hy int32
	var hz, eU, hA, hB, n1, v, n2, w1, n3, w2, n4, n5, n6, w3, w4, n7 int32
	var eV, eW, eX, w5, hC, hD, n8, n9, eY, oa, w6, ob, oc, od, oe, dh int32
	var w7, hE, w8, eZ, w9, bV, hF, of, xa, og, hG, xb, xc, xd, xe, xf int32
	var ai, oh, oi, oj, ok, xg, xh, xi, xj, xk, e0, xl, ol, om, on, oo int32
	var di, xm, xn, hH, xo, e1, xp, bW, hI, op, xq, oq, hJ, xr, xs, xt int32
	var xu, or, e2, e3, e4, e5, e6, e7, at, au, av, aw, ax, hK, os, ot int32
	var hL, ou, ov, hM, ow, ox, oy, oz, xv, hN, hO, hP, hQ, hR, xw, hS int32
	var oA, oB, oC, bX, oD, xx, xy, e8, xz, xA, oE, oF, oG, xB, xC, hT int32
	var e9, oH, hU, xD, bY, oI, oJ, xE, xF, fa, xG, xH, oK, oL, oM, xI int32
	var xJ, fb, oN, oO, fc, oP, oQ, fd, oR, oS, fe, oT, oU, oV, oW, hV int32
	var bZ, xK, oX, xL, xM, a6, xN, xO, xP, oY, oZ, o0, o1, hW, o2, ff int32
	var xQ, xR, o3, o4, o5, xS, o6, o7, o8, hX, o9, xT, ay, xU, hY, dj int32
	var hZ, pa, h0, h1, fg, h2, xV, pb, h3, h4, pc, xW, pd, pe, pf, xX int32
	var xY, pg, xZ, fh, x0, x1, ph, x2, h5, pi, pj, pk, b0, pl, x3, x4 int32
	var fi, x5, x6, pm, pn, po, x7, pp, pq, x8, az, aj, ak, al, pr, ps int32
	var pt, pu, pv, fj, dk, aA, cC, h6, fk, pw, h7, px, py, pz, b1, pA int32
	var x9, ya, fl, yb, yc, pB, pC, pD, yd, h8, pE, h9, pF, pG, pH, b2 int32
	var pI, ye, yf, fm, yg, yh, pJ, pK, pL, yi, ia, fn, fo, dl, pM, pN int32
	var aI, cD, pO, pP, ib, pQ, fp, yj, yk, pR, pS, pT, yl, cE, cF, pU int32
	var pV, pW, pX, cG int32
	var ym, pY, pZ, p0, p1, p2, yn, p3, p4, p5, p6, p7, dm, dn, f, g int64
	var h, i, j, k, l, aJ, a7, aK, fq, p8, aL, a8, p9, aM, a9, aB int64
	var aN, fr, ba, fs, qa, aO, bb, qb, aP, bc, aC, bd, aQ, be, aR, bf int64
	var aD, bg, aS, bh, aT, bi, aE, bj, yo, yp, qc, yq, yr, ys, yt, yu int64
	var yv, yw, yx, yy, yz, yA, yB, yC, yD, cH, ic, qd, yE, b3, qe, qf int64
	var id, qg, yF, yG, yH, yI, yJ, yK, yL, yM, yN, yO, yP, yQ, yR, yS int64
	var yT, yU, yV, yW, yX, yY, yZ, y0, y1, y2, y3, y4, y5, y6, y7, y8 int64
	var y9, za, zb, zc, zd, ze, zf, zg, zh, zi, qh, qi, qj, qk, ql, zj int64
	var zk, zl, zm, zn, zo, zp, zq, zr, zs, zt, zu, zv, zw, zx, qm, zy int64
	var qn, qo, qp, qq, zz, zA, zB, zC, zD, zE, zF, zG, zH, zI, zJ, zK int64
	var zL, zM, zN, zO, zP, zQ, zR, zS, zT, zU, zV, qr, zW, qs, qt, qu int64
	var qv, zX, zY, zZ, z0, z1, z2, z3, z4, z5, z6, z7, z8, z9, Aa, Ab int64
	var Ac, Ad, Ae, Af, Ag, Ah, Ai, Aj, Ak, Al, Am, An, Ao, Ap, Aq, Ar int64
	var As, At, Au, Av, Aw, Ax, Ay, Az, AA, qw, AB, AC, AD, AE, qx, qy int64
	var qz, qA, AF, AG, AH, AI, AJ, AK, AL, AM, AN, AO, AP, AQ, qB, qC int64
	var qD, qE, qF, AR, AS, AT, AU, qG, AV, AW, AX, AY, AZ, A0, A1, A2 int64
	var A3, A4, A5, A6, A7, A8, A9, Ba, Bb, Bc, Bd, Be, Bf, Bg, Bh, Bi int64
	var Bj, Bk, Bl, Bm, Bn, Bo, Bp, Bq, Br, Bs, Bt, Bu, Bv, Bw, Bx, By int64
	var Bz, BA, BB, BC, BD, BE, BF, BG, BH, BI, qH, BJ, BK, BL, BM, BN int64
	var BO, BP, BQ, BR, BS, BT, BU, BV, BW, BX, BY, BZ, B0, B1, B2, B3 int64
	var B4, B5, B6, B7, B8, B9, Ca, Cb, Cc, Cd, Ce, Cf, Cg, Ch, Ci, Cj int64
	var Ck, Cl, Cm, Cn, Co, Cp, Cq, Cr, Cs, Ct, Cu, Cv, Cw, Cx, Cy, Cz int64
	var CA, CB, CC, CD, CE, CF, CG, CH, CI, CJ, CK, CL, CM, CN, CO, CP int64
	var CQ, qI, qJ, qK, qL, CR, CS, CT, CU, qM, qN, qO, qP, CV, CW, CX int64
	var CY, qQ int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = qT, qU, re, rv, rx, rT, rX, sg, sh, sG, tB, tC, uy, wB, wC, wD
	_, _, _, _ = wX, wY, w2, w7
	b4 = 0
	qR = m.G0
	e = qR - 608
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(b4)
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	qS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if qS != 1 {
		goto bC
	}
	ie = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741824 <= ie {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ie + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	ft = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 1073741823 < uint32(ft) {
		goto bE
	}
	do = ft << 2
	if uint32(do) < 2147483645 {
		goto bF
	}
bE:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = cG + 608
	return
ac:
	Fn2144(m, pX)
	a = m.M
	cG = pW
	goto f
l:
	pU = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < pU {
		cG = cE
		goto f
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = pV
	if pV != 0 {
		cG = cE
		goto f
	}
	pW = cE
	pX = cF
	goto ac
j:
	pO = *(*int32)(unsafe.Add(a, uint32(aI)+240))
	pP = *(*int32)(unsafe.Add(a, uint32(aI)+244))
	if pP == 0 {
		goto bG
	}
	ib = pO
	pQ = pP
bH:
	fp = *(*int32)(unsafe.Add(a, uint32(ib)))
	yj = 0
	yk = *(*int32)(unsafe.Add(a, _consts[0]))
	if yj < yk {
		goto bI
	}
	Fn8601(m, fp)
	a = m.M
G:
	pT = pQ + -1
	if pT != 0 {
		ib = ib + 4
		pQ = pT
		goto bH
	}
bG:
	yl = *(*int32)(unsafe.Add(a, uint32(aI)+236))
	if yl == 0 {
		cE = aI
		cF = cD
		goto l
	}
	Fn12726(m, pO)
	a = m.M
	cE = aI
	cF = cD
	goto l
ad:
	iX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if iX == 0 {
		s = l0
		c = e
		ab = F
		a3 = bk
		hu = du
		nO = b4
		goto ae
	}
	iY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	iZ = 1
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	d = l0
	b8 = l3
	b = e
	w = F
	n = iY
	t = bk
	i1 = dt
	rj = du
	dw = e + 568
	rk = iY + iX*76
	i2 = dt & iZ
	b9 = i0
	rl = base.B2i32(uint32(iZ) < uint32(dt)) & i0
	r = e + 472
	u = e + 408
	i3 = e + 172
	rm = e + 292
	W = e + 520
	cJ = b4
	cK = b4
	cL = b4
	cM = b4
bJ:
	fB = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if uint32(fB) < 2 {
		goto bK
	}
	i4 = n + 32
	i5 = 0
	i6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	i7 = base.B2i32(i2 == i5) & base.B2i32(i6 != i5)
	if uint32(i1) < 2 {
		aW = i4
		dR = i7
		Y = cJ
		I = cK
		Z = cL
		aX = cM
		goto m
	}
	rn = *(*int32)(unsafe.Add(a, uint32(n)+8))
	fC = i6
	fD = i4
	fE = i7
	fF = rn
bL:
	if fC == 0 {
		aW = fD
		dR = fE
		Y = cJ
		I = cK
		Z = cL
		aX = cM
		goto m
	}
	bo = fF
	fG = cJ
	fH = cK
	fI = cL
	fJ = cM
bM:
	am = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	jb = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jb {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = jb + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 0
	fK = b + 392
	ro = m.G0
	bp = ro - 16
	m.G0 = bp
	fL = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if fL == 20193232 {
		goto H
	}
	rp = *(*int32)(unsafe.Add(a, uint32(fL+84)))
	if rp&536870912 != 0 {
		goto H
	}
	rq = Fn2627(m, fL, 20193232)
	a = m.M
	if rq != 0 {
		goto H
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fK))) = 0
	cb = -1
af:
	m.G0 = bp + 16
	rx = base.B2i32(cb < 0)
	if cb < 0 {
		goto bO
	}
	ry = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if cb != 0 {
		goto bP
	}
	jp = 0
bQ:
	dA = jp
ag:
	jw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jw {
		goto ah
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jx
	if jx != 0 {
		goto ah
	}
	Fn2144(m, am)
	a = m.M
ah:
	if cb < 0 {
		goto bR
	}
	if dA == 0 {
		fW = fG
		fX = fH
		fY = fI
		fZ = fJ
		goto ai
	}
	rL = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	rM = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	E = dA
	fM = rL << 4
	cf = rM
	fN = fG
	cO = fH
	cP = fI
	cQ = fJ
bS:
	if fM == 0 {
		goto bT
	}
	fO = 0
	rN = *(*int32)(unsafe.Add(a, uint32(E)+4))
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(rN)+87)))
	if rO&16 != 0 {
		bs = fO
		bt = cO
		bu = cP
		bv = cQ
		goto g
	}
	cR = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < cR {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = cR + 1
	if cR == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = cR
	if cR != 0 {
		goto I
	}
	Fn2144(m, 20225472)
	a = m.M
I:
	rP = *(*int32)(unsafe.Add(a, uint32(cf)))
	switch rP {
	default:
	case 1:
		goto bU
	case 2:
		goto bV
	}
	dB = *(*int32)(unsafe.Add(a, uint32(cf+4)))
	jy = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < jy {
		bq = dB
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = jy + 1
	bq = dB
J:
	dJ = Fn504(m, E, bq)
	a = m.M
	if dJ != 0 {
		aV = cO
		br = cP
		X = cQ
		goto aj
	}
	rY = 0
	rZ = *(*int32)(unsafe.Add(a, _consts[50]))
	jF = rZ + 88
	dK = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = rY
	if dK == 0 {
		goto bW
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	r1 = *(*int32)(unsafe.Add(a, _consts[5]))
	if r1 == 2 {
		goto bX
	}
	r2 = 0
	r3 = m.G0
	ci = r3 - 16
	m.G0 = ci
	jG = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = r2
	jH = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = jH
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = jG
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = b + 607
	r4 = *(*int32)(unsafe.Add(a, _consts[5]))
	if r4 != 2 {
		goto bY
	}
	Fn4273(m, jH)
	a = m.M
	r5 = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = jG
	r6 = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if r6 == r5 {
		goto ak
	}
	Fn8563(m)
	a = m.M
ak:
	m.G0 = ci + 16
bX:
	r7 = *(*int32)(unsafe.Add(a, _consts[6]))
	if r0 != r7 {
		goto bZ
	}
	Fn8570(m, dK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 0
	goto ad
b1:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	Fn8571(m, 4, do)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	if do != 0 {
		goto b6
	}
	il = 0
	im = 4
b7:
	in = 0
	*(*int32)(unsafe.Add(a, uint32(e)+244)) = in
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = im
	*(*int32)(unsafe.Add(a, uint32(e)+236)) = il
	dp = *(*int32)(unsafe.Add(a, _consts[26]))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[27])))
	if dq == in {
		goto b8
	}
	qV = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[27]))) = qV
	qW = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[28]))) = qW + -1
	Fn2197(m, dq)
	a = m.M
	aU = dq
b9:
	ip = 0
	iq = *(*int32)(unsafe.Add(a, _consts[26]))
	ir = *(*int32)(unsafe.Add(a, uint32(iq+3836)))
	is = ir + 4
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	fu = aU + -8
	*(*int32)(unsafe.Add(a, uint32(it))) = fu
	iu = aU + -4
	qX = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = it | qX&3
	*(*int32)(unsafe.Add(a, uint32(aU+28))) = ip
	*(*int32)(unsafe.Add(a, uint32(aU+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(aU+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(aU+8))) = ip
	iv = iq + 3824
	qY = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = qY + 1
	*(*int32)(unsafe.Add(a, uint32(fu))) = ir
	*(*int32)(unsafe.Add(a, uint32(is))) = fu
	bk = aU
ca:
	if bk == 0 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+52)) = 34359738368
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+18)))
	if iw == 2 {
		goto cb
	}
	fv = iw
cc:
	q0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+17)))
	if ix == 2 {
		goto cd
	}
	fw = ix
ce:
	if fw&3 == 2 {
		goto al
	}
	iy = 1
	if fw&iy != 0 {
		goto al
	}
	if fv&1 != 0 {
		dt = iy
		goto am
	}
	dr = Fn12723(m, 8)
	a = m.M
	if dr == 0 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = 73
	*(*int32)(unsafe.Add(a, uint32(dr))) = 19593827
	fx = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(fx)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578088
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = dr
	iz = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = iz
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(fx)
	*(*int32)(unsafe.Add(a, uint32(l0))) = iz
	fy = e + 52
	iA = *(*int32)(unsafe.Add(a, uint32(fy)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(fy)+8))
	if iB == fx {
		goto cf
	}
	iC = iB
	bl = iA
cg:
	Fn9357(m, bl+16)
	a = m.M
	iD = bl + 56
	q1 = *(*int32)(unsafe.Add(a, uint32(iD)))
	if q1 == -1 {
		goto ch
	}
	Fn9358(m, iD)
	a = m.M
ch:
	q2 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if q2 != -1 {
		goto ci
	}
	ds = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	q3 = 0
	q4 = *(*int32)(unsafe.Add(a, _consts[0]))
	if q3 < q4 {
		goto cj
	}
	Fn8601(m, ds)
	a = m.M
n:
	iG = iC + -1
	if iG != 0 {
		iC = iG
		bl = bl + 72
		goto cg
	}
cf:
	q5 = *(*int32)(unsafe.Add(a, uint32(fy)))
	if q5 == 0 {
		goto ck
	}
	Fn12725(m, iA)
	a = m.M
ck:
	iH = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < iH {
		aI = e
		cD = F
		goto j
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = iI
	if iI != 0 {
		aI = e
		cD = F
		goto j
	}
	Fn2144(m, bk)
	a = m.M
	aI = e
	cD = F
	goto j
bC:
	ac = Fn12723(m, 72)
	a = m.M
	if ac == 0 {
		goto b5
	}
	ig = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ig {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ig + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = F
	ih = -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ih
	ym = *(*int64)(unsafe.Add(a, uint32(e)+464))
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = ym
	qT = 0
	pY = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(ac)+16)) = pY
	pZ = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(ac)+24)) = pZ
	p0 = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(ac)+32)) = p0
	p1 = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(ac)+40)) = p1
	p2 = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(ac)+48)) = p2
	*(*int64)(unsafe.Add(a, uint32(e)+504)) = p2
	*(*int64)(unsafe.Add(a, uint32(e)+496)) = p1
	*(*int64)(unsafe.Add(a, uint32(e)+488)) = p0
	*(*int64)(unsafe.Add(a, uint32(e)+480)) = pZ
	*(*int64)(unsafe.Add(a, uint32(e)+472)) = pY
	*(*int32)(unsafe.Add(a, uint32(ac)+56)) = ih
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 4294967296
	ad = Fn12723(m, 72)
	a = m.M
	if ad == 0 {
		goto b4
	}
	ii = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ii {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ii + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = F
	ij = -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ij
	yn = *(*int64)(unsafe.Add(a, uint32(e)+464))
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = yn
	qU = 0
	p3 = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(ad)+16)) = p3
	p4 = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(ad)+24)) = p4
	p5 = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(ad)+32)) = p5
	p6 = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(ad)+40)) = p6
	p7 = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(ad)+48)) = p7
	*(*int64)(unsafe.Add(a, uint32(e)+504)) = p7
	*(*int64)(unsafe.Add(a, uint32(e)+496)) = p6
	*(*int64)(unsafe.Add(a, uint32(e)+488)) = p5
	*(*int64)(unsafe.Add(a, uint32(e)+480)) = p4
	*(*int64)(unsafe.Add(a, uint32(e)+472)) = p3
	*(*int32)(unsafe.Add(a, uint32(ad)+56)) = ij
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	Fn9637(m, e+8)
	a = m.M
	cG = e
	goto f
b6:
	ik = Fn12723(m, do)
	a = m.M
	if ik == 0 {
		goto b3
	}
	il = ft
	im = ik
	goto b7
b8:
	io = Fn4220(m, 20190240)
	a = m.M
	if io != 0 {
		aU = io
		goto b9
	}
	Fn1777(m, 20193444)
	a = m.M
	bk = 0
	goto ca
cb:
	fv = qZ
	goto cc
am:
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+12)))
	if iK == 255 {
		goto cn
	}
	du = iK
co:
	if du&255 == 2 {
		goto b0
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	iL = *(*int32)(unsafe.Add(a, _consts[29]))
	if iL != 0 {
		fz = iL
		goto cp
	}
	q7 = Fn8643(m)
	a = m.M
	fz = q7
cp:
	q8 = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	q9 = *(*int32)(unsafe.Add(a, uint32(fz)))
	iM = *(*int32)(unsafe.Add(a, _consts[30]))
	if iM != 0 {
		bm = iM
		goto cq
	}
	ra = Fn8644(m)
	a = m.M
	bm = ra
cq:
	rb = *(*int32)(unsafe.Add(a, uint32(q8)+12))
	rc = m.T0[rb].(func(*base.Module, int32) int32)(m, q9)
	a = m.M
	iN = 8
	dm = *(*int64)(unsafe.Add(a, uint32(bm+iN)))
	dn = dm ^ base.I64_extend_i32_u(rc)
	f = 56
	g = 65280
	h = 40
	i = 16711680
	j = 24
	k = 4278190080
	l = 8
	aJ = -6364136223846793006
	a7 = (dn<<(uint(f)%64) | dn&g<<(uint(h)%64) | (dn&i<<(uint(j)%64) | dn&k<<(uint(l)%64)) | (int64(uint64(dm)>>(uint(l)%64))&k | int64(uint64(dm)>>(uint(j)%64))&i | (int64(uint64(dm)>>(uint(h)%64))&g | int64(uint64(dm)>>(uint(f)%64))))) * aJ
	aK = 3278503208170049880
	fq = a7<<(uint(f)%64) | a7&g<<(uint(h)%64) | (a7&i<<(uint(j)%64) | a7&k<<(uint(l)%64)) | (int64(uint64(a7)>>(uint(l)%64))&k | int64(uint64(a7)>>(uint(j)%64))&i | (int64(uint64(a7)>>(uint(h)%64))&g | int64(uint64(a7)>>(uint(f)%64)))) ^ dn*aK
	p8 = *(*int64)(unsafe.Add(a, uint32(bm)+56))
	aL = fq ^ p8
	a8 = (aL<<(uint(f)%64) | aL&g<<(uint(h)%64) | (aL&i<<(uint(j)%64) | aL&k<<(uint(l)%64)) | (int64(uint64(aL)>>(uint(l)%64))&k | int64(uint64(aL)>>(uint(j)%64))&i | (int64(uint64(aL)>>(uint(h)%64))&g | int64(uint64(aL)>>(uint(f)%64))))) * aJ
	p9 = *(*int64)(unsafe.Add(a, uint32(bm)+32))
	aM = aL*aK ^ (a8<<(uint(f)%64) | a8&g<<(uint(h)%64) | (a8&i<<(uint(j)%64) | a8&k<<(uint(l)%64)) | (int64(uint64(a8)>>(uint(l)%64))&k | int64(uint64(a8)>>(uint(j)%64))&i | (int64(uint64(a8)>>(uint(h)%64))&g | int64(uint64(a8)>>(uint(f)%64))))) ^ p9
	a9 = (aM<<(uint(f)%64) | aM&g<<(uint(h)%64) | (aM&i<<(uint(j)%64) | aM&k<<(uint(l)%64)) | (int64(uint64(aM)>>(uint(l)%64))&k | int64(uint64(aM)>>(uint(j)%64))&i | (int64(uint64(aM)>>(uint(h)%64))&g | int64(uint64(aM)>>(uint(f)%64))))) * aJ
	aB = a9<<(uint(f)%64) | a9&g<<(uint(h)%64) | (a9&i<<(uint(j)%64) | a9&k<<(uint(l)%64)) | (int64(uint64(a9)>>(uint(l)%64))&k | int64(uint64(a9)>>(uint(j)%64))&i | (int64(uint64(a9)>>(uint(h)%64))&g | int64(uint64(a9)>>(uint(f)%64)))) ^ aM*aK
	aN = *(*int64)(unsafe.Add(a, uint32(bm)))
	fr = aN ^ -1
	ba = (aB<<(uint(f)%64) | aB&g<<(uint(h)%64) | (aB&i<<(uint(j)%64) | aB&k<<(uint(l)%64)) | (int64(uint64(aB)>>(uint(l)%64))&k | int64(uint64(aB)>>(uint(j)%64))&i | (int64(uint64(aB)>>(uint(h)%64))&g | int64(uint64(aB)>>(uint(f)%64))))) * fr
	fs = aN<<(uint(f)%64) | aN&g<<(uint(h)%64) | (aN&i<<(uint(j)%64) | aN&k<<(uint(l)%64)) | (int64(uint64(aN)>>(uint(l)%64))&k | int64(uint64(aN)>>(uint(j)%64))&i | (int64(uint64(aN)>>(uint(h)%64))&g | int64(uint64(aN)>>(uint(f)%64))))
	*(*int64)(unsafe.Add(a, uint32(e)+504)) = base.I64_rotl(ba<<(uint(f)%64)|ba&g<<(uint(h)%64)|(ba&i<<(uint(j)%64)|ba&k<<(uint(l)%64))|(int64(uint64(ba)>>(uint(l)%64))&k|int64(uint64(ba)>>(uint(j)%64))&i|(int64(uint64(ba)>>(uint(h)%64))&g|int64(uint64(ba)>>(uint(f)%64))))^aB*fs, aB)
	qa = *(*int64)(unsafe.Add(a, uint32(bm)+48))
	aO = fq ^ qa
	bb = (aO<<(uint(f)%64) | aO&g<<(uint(h)%64) | (aO&i<<(uint(j)%64) | aO&k<<(uint(l)%64)) | (int64(uint64(aO)>>(uint(l)%64))&k | int64(uint64(aO)>>(uint(j)%64))&i | (int64(uint64(aO)>>(uint(h)%64))&g | int64(uint64(aO)>>(uint(f)%64))))) * aJ
	qb = *(*int64)(unsafe.Add(a, uint32(bm)+40))
	aP = aO*aK ^ (bb<<(uint(f)%64) | bb&g<<(uint(h)%64) | (bb&i<<(uint(j)%64) | bb&k<<(uint(l)%64)) | (int64(uint64(bb)>>(uint(l)%64))&k | int64(uint64(bb)>>(uint(j)%64))&i | (int64(uint64(bb)>>(uint(h)%64))&g | int64(uint64(bb)>>(uint(f)%64))))) ^ qb
	bc = (aP<<(uint(f)%64) | aP&g<<(uint(h)%64) | (aP&i<<(uint(j)%64) | aP&k<<(uint(l)%64)) | (int64(uint64(aP)>>(uint(l)%64))&k | int64(uint64(aP)>>(uint(j)%64))&i | (int64(uint64(aP)>>(uint(h)%64))&g | int64(uint64(aP)>>(uint(f)%64))))) * aJ
	aC = bc<<(uint(f)%64) | bc&g<<(uint(h)%64) | (bc&i<<(uint(j)%64) | bc&k<<(uint(l)%64)) | (int64(uint64(bc)>>(uint(l)%64))&k | int64(uint64(bc)>>(uint(j)%64))&i | (int64(uint64(bc)>>(uint(h)%64))&g | int64(uint64(bc)>>(uint(f)%64)))) ^ aP*aK
	bd = (aC<<(uint(f)%64) | aC&g<<(uint(h)%64) | (aC&i<<(uint(j)%64) | aC&k<<(uint(l)%64)) | (int64(uint64(aC)>>(uint(l)%64))&k | int64(uint64(aC)>>(uint(j)%64))&i | (int64(uint64(aC)>>(uint(h)%64))&g | int64(uint64(aC)>>(uint(f)%64))))) * fr
	*(*int64)(unsafe.Add(a, uint32(e)+496)) = base.I64_rotl(bd<<(uint(f)%64)|bd&g<<(uint(h)%64)|(bd&i<<(uint(j)%64)|bd&k<<(uint(l)%64))|(int64(uint64(bd)>>(uint(l)%64))&k|int64(uint64(bd)>>(uint(j)%64))&i|(int64(uint64(bd)>>(uint(h)%64))&g|int64(uint64(bd)>>(uint(f)%64))))^aC*fs, aC)
	aQ = fq ^ qb
	be = (aQ<<(uint(f)%64) | aQ&g<<(uint(h)%64) | (aQ&i<<(uint(j)%64) | aQ&k<<(uint(l)%64)) | (int64(uint64(aQ)>>(uint(l)%64))&k | int64(uint64(aQ)>>(uint(j)%64))&i | (int64(uint64(aQ)>>(uint(h)%64))&g | int64(uint64(aQ)>>(uint(f)%64))))) * aJ
	aR = p8 ^ (aQ*aK ^ (be<<(uint(f)%64) | be&g<<(uint(h)%64) | (be&i<<(uint(j)%64) | be&k<<(uint(l)%64)) | (int64(uint64(be)>>(uint(l)%64))&k | int64(uint64(be)>>(uint(j)%64))&i | (int64(uint64(be)>>(uint(h)%64))&g | int64(uint64(be)>>(uint(f)%64))))))
	bf = (aR<<(uint(f)%64) | aR&g<<(uint(h)%64) | (aR&i<<(uint(j)%64) | aR&k<<(uint(l)%64)) | (int64(uint64(aR)>>(uint(l)%64))&k | int64(uint64(aR)>>(uint(j)%64))&i | (int64(uint64(aR)>>(uint(h)%64))&g | int64(uint64(aR)>>(uint(f)%64))))) * aJ
	aD = bf<<(uint(f)%64) | bf&g<<(uint(h)%64) | (bf&i<<(uint(j)%64) | bf&k<<(uint(l)%64)) | (int64(uint64(bf)>>(uint(l)%64))&k | int64(uint64(bf)>>(uint(j)%64))&i | (int64(uint64(bf)>>(uint(h)%64))&g | int64(uint64(bf)>>(uint(f)%64)))) ^ aR*aK
	bg = (aD<<(uint(f)%64) | aD&g<<(uint(h)%64) | (aD&i<<(uint(j)%64) | aD&k<<(uint(l)%64)) | (int64(uint64(aD)>>(uint(l)%64))&k | int64(uint64(aD)>>(uint(j)%64))&i | (int64(uint64(aD)>>(uint(h)%64))&g | int64(uint64(aD)>>(uint(f)%64))))) * fr
	*(*int64)(unsafe.Add(a, uint32(e)+488)) = base.I64_rotl(bg<<(uint(f)%64)|bg&g<<(uint(h)%64)|(bg&i<<(uint(j)%64)|bg&k<<(uint(l)%64))|(int64(uint64(bg)>>(uint(l)%64))&k|int64(uint64(bg)>>(uint(j)%64))&i|(int64(uint64(bg)>>(uint(h)%64))&g|int64(uint64(bg)>>(uint(f)%64))))^aD*fs, aD)
	aS = fq ^ p9
	bh = (aS<<(uint(f)%64) | aS&g<<(uint(h)%64) | (aS&i<<(uint(j)%64) | aS&k<<(uint(l)%64)) | (int64(uint64(aS)>>(uint(l)%64))&k | int64(uint64(aS)>>(uint(j)%64))&i | (int64(uint64(aS)>>(uint(h)%64))&g | int64(uint64(aS)>>(uint(f)%64))))) * aJ
	aT = qa ^ (aS*aK ^ (bh<<(uint(f)%64) | bh&g<<(uint(h)%64) | (bh&i<<(uint(j)%64) | bh&k<<(uint(l)%64)) | (int64(uint64(bh)>>(uint(l)%64))&k | int64(uint64(bh)>>(uint(j)%64))&i | (int64(uint64(bh)>>(uint(h)%64))&g | int64(uint64(bh)>>(uint(f)%64))))))
	bi = (aT<<(uint(f)%64) | aT&g<<(uint(h)%64) | (aT&i<<(uint(j)%64) | aT&k<<(uint(l)%64)) | (int64(uint64(aT)>>(uint(l)%64))&k | int64(uint64(aT)>>(uint(j)%64))&i | (int64(uint64(aT)>>(uint(h)%64))&g | int64(uint64(aT)>>(uint(f)%64))))) * aJ
	aE = bi<<(uint(f)%64) | bi&g<<(uint(h)%64) | (bi&i<<(uint(j)%64) | bi&k<<(uint(l)%64)) | (int64(uint64(bi)>>(uint(l)%64))&k | int64(uint64(bi)>>(uint(j)%64))&i | (int64(uint64(bi)>>(uint(h)%64))&g | int64(uint64(bi)>>(uint(f)%64)))) ^ aT*aK
	bj = (aE<<(uint(f)%64) | aE&g<<(uint(h)%64) | (aE&i<<(uint(j)%64) | aE&k<<(uint(l)%64)) | (int64(uint64(aE)>>(uint(l)%64))&k | int64(uint64(aE)>>(uint(j)%64))&i | (int64(uint64(aE)>>(uint(h)%64))&g | int64(uint64(aE)>>(uint(f)%64))))) * fr
	*(*int64)(unsafe.Add(a, uint32(e)+480)) = base.I64_rotl(bj<<(uint(f)%64)|bj&g<<(uint(h)%64)|(bj&i<<(uint(j)%64)|bj&k<<(uint(l)%64))|(int64(uint64(bj)>>(uint(l)%64))&k|int64(uint64(bj)>>(uint(j)%64))&i|(int64(uint64(bj)>>(uint(h)%64))&g|int64(uint64(bj)>>(uint(f)%64))))^aE*fs, aE)
	b6 = e + 464
	rd = m.G0
	cI = rd - 16
	m.G0 = cI
	if b5 != 0 {
		goto cr
	}
	re = 0
	yo = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b6)+8)) = yo
	yp = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(b6))) = yp
cs:
	m.G0 = cI + 16
	yq = *(*int64)(unsafe.Add(a, uint32(e)+504))
	*(*int64)(unsafe.Add(a, uint32(e)+104)) = yq
	yr = *(*int64)(unsafe.Add(a, uint32(e)+496))
	*(*int64)(unsafe.Add(a, uint32(e)+96)) = yr
	ys = *(*int64)(unsafe.Add(a, uint32(e)+488))
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = ys
	yt = *(*int64)(unsafe.Add(a, uint32(e)+480))
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = yt
	yu = *(*int64)(unsafe.Add(a, uint32(e)+472))
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = yu
	yv = *(*int64)(unsafe.Add(a, uint32(e)+464))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = yv
	goto ad
al:
	if fv&1 != 0 {
		goto ct
	}
	iJ = 2
cu:
	dt = iJ
	goto am
cd:
	fw = q0
	goto ce
ci:
	Fn9645(m, bl)
	a = m.M
	goto n
cj:
	iE = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < iE {
		goto n
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = iF
	if iF != 0 {
		goto n
	}
	Fn2144(m, ds)
	a = m.M
	goto n
ct:
	iJ = 3
	goto cu
cn:
	du = q6
	goto co
cr:
	if uint32(b5) < 15 {
		goto cv
	}
	if 536870911 < uint32(b5) {
		goto cw
	}
	rf = base.I32_div_u_s(b5<<3, int32(7))
	b7 = int32(1) << (uint(32-base.I32_clz(rf+-1)) % 32)
cx:
	qc = base.I64_extend_i32_u(iN) * base.I64_extend_i32_u(b7)
	if base.I32_wrap_i64(int64(uint64(qc)>>32)) != 0 {
		goto o
	}
	iR = base.I32_wrap_i64(qc)
	if 4294967288 < uint32(iR) {
		goto o
	}
	dv = b7 + 8
	iS = (iR + 7) & -8
	bn = dv + iS
	if uint32(bn) < uint32(dv) {
		goto o
	}
	if 2147483640 < uint32(bn) {
		goto o
	}
	if bn != 0 {
		goto cy
	}
	iT = 8
cz:
	iU = iT + iS
	if dv == 0 {
		goto cA
	}
	base.MemoryFill(m, iU, int32(255), dv)
cA:
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = 0
	iV = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = iV
	*(*int32)(unsafe.Add(a, uint32(b6))) = iU
	if uint32(b7) < 9 {
		goto cB
	}
	iW = int32(uint32(b7)>>3) * 7
cC:
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = iW
	goto cs
o:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	iO = 4
	iP = 8
	if uint32(b5) < uint32(iO) {
		goto cD
	}
	iQ = b5&iP + iP
cE:
	b7 = iQ
	goto cx
cD:
	iQ = iO
	goto cE
cy:
	if 7 < uint32(bn) {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(cI)+12)) = 0
	rg = Fn12730(m, cI+12, 8, bn)
	a = m.M
	if rg != 0 {
		goto cG
	}
	rh = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	fA = rh
cH:
	if fA != 0 {
		iT = fA
		goto cz
	}
cG:
	Fn8571(m, 8, bn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	ri = Fn12722(m, bn)
	a = m.M
	fA = ri
	goto cH
cB:
	iW = iV
	goto cC
K:
	pM = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < pM {
		goto an
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = pN
	if pN != 0 {
		goto an
	}
	Fn2144(m, dl)
	a = m.M
an:
	if ia == 0 {
		cE = fn
		cF = fo
		goto l
	}
	aI = fn
	cD = fo
	goto j
L:
	if h6 == 0 {
		goto cI
	}
	pw = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	if pw != 0 {
		goto cJ
	}
cI:
	h7 = aA + 52
	px = *(*int32)(unsafe.Add(a, uint32(h7)+4))
	py = *(*int32)(unsafe.Add(a, uint32(h7)+8))
	if py == 0 {
		goto cK
	}
	pz = py
	b1 = px
cL:
	Fn9357(m, b1+16)
	a = m.M
	pA = b1 + 56
	x9 = *(*int32)(unsafe.Add(a, uint32(pA)))
	if x9 == -1 {
		goto cM
	}
	Fn9358(m, pA)
	a = m.M
cM:
	ya = *(*int32)(unsafe.Add(a, uint32(b1)))
	if ya != -1 {
		goto cN
	}
	fl = *(*int32)(unsafe.Add(a, uint32(b1+4)))
	yb = 0
	yc = *(*int32)(unsafe.Add(a, _consts[0]))
	if yb < yc {
		goto cO
	}
	Fn8601(m, fl)
	a = m.M
p:
	pD = pz + -1
	if pD != 0 {
		pz = pD
		b1 = b1 + 72
		goto cL
	}
cK:
	yd = *(*int32)(unsafe.Add(a, uint32(h7)))
	if yd == 0 {
		goto cP
	}
	Fn12725(m, px)
	a = m.M
cP:
	if fj != 0 {
		ia = dk
		fn = aA
		fo = cC
		dl = fk
		goto K
	}
cQ:
	if dk != 0 {
		aI = aA
		cD = cC
		goto j
	}
	cE = aA
	cF = cC
	goto l
ao:
	pv = 1
	fj = pv
	dk = pr
	aA = ps
	cC = pt
	h6 = pv
	fk = pu
	goto L
c:
	pr = 1
	ps = aj
	pt = ak
	pu = al
	goto ao
ae:
	nP = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if nP == 0 {
		goto q
	}
	BD = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = BD
	BE = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = BE
	BF = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = BF
	BG = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = BG
	BH = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = BH
	BI = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = BI
	*(*uint8)(unsafe.Add(a, uint32(c)+164)) = uint8(hu)
	nQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = c + 52
	if 1073741823 < nQ {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = nQ + 1
cR:
	nR = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = nR
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = nR
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = ab
	qH = 32
	as = c + 472
	bT = c + 480
	nS = c + 292
	nT = ab
	nU = nO
cS:
	wP = *(*int32)(unsafe.Add(a, uint32(c)+300))
	if wP != -1 {
		goto cT
	}
	wQ = m.G0
	a4 = wQ - 32
	m.G0 = a4
	*(*int32)(unsafe.Add(a, uint32(a4)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = 19590479
	wR = 1
	*(*uint16)(unsafe.Add(a, uint32(a4)+28)) = uint16(wR)
	*(*int32)(unsafe.Add(a, uint32(a4)+24)) = 19590520
	*(*int32)(unsafe.Add(a, uint32(a4)+20)) = a4 + 12
	Fn11145(m, a4+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	s = d
	c = b
	ab = w
	a3 = t
	hu = rj
	nO = Q
	goto ae
a:
	nN = n + 76
	if nN != rk {
		n = nN
		cJ = Q
		cK = S
		cL = T
		cM = U
		goto bJ
	}
	goto cU
M:
	vt = int32(*(*uint8)(unsafe.Add(a, uint32(n)+72)))
	switch vt {
	case 0, 1, 3:
		goto cV
	default:
		Q = Y
		S = I
		T = Z
		U = aX
		goto a
	case 5:
		goto cW
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = cn
	sA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if sA == 0 {
		goto cX
	}
	sB = *(*int32)(unsafe.Add(a, uint32(an+16)))
	sC = *(*int32)(unsafe.Add(a, uint32(an+20)))
	Fn10336(m, b+64, sB, sC)
	a = m.M
cX:
	sD = int32(*(*uint8)(unsafe.Add(a, uint32(n)+72)))
	switch sD {
	default:
	case 2:
		goto cY
	case 3:
		goto cZ
	case 4:
		goto c0
	case 5:
		goto c1
	}
	sE = *(*int32)(unsafe.Add(a, uint32(n)+68))
	Fn10252(m, b+112, sE+8, b+368, b8)
	a = m.M
	sF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	switch sF + 1 {
	case 0:
		goto c2
	case 1:
		goto c3
	default:
	}
	zp = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = zp
	zq = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = zq
	zr = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = zr
	zs = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = zs
	zt = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(d))) = zt
r:
	eA = *(*int32)(unsafe.Add(a, uint32(p)))
	if cn != 0 {
		goto c4
	}
	if 1073741823 < eA {
		aj = b
		ak = w
		al = t
		goto c
	}
	mI = eA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = mI
	if mI == 0 {
		goto ap
	}
	aj = b
	ak = w
	al = t
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dW
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dU
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dX
	*(*int32)(unsafe.Add(a, uint32(d))) = dV
	zg = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = zg
	zh = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = zh
	zi = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = zi
	aj = b
	ak = w
	al = t
	goto c
bR:
	zd = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = zd
	ze = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ze
	zf = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = zf
	sy = *(*int32)(unsafe.Add(a, uint32(b)+116))
	sz = *(*int32)(unsafe.Add(a, uint32(b)+112))
	j4 = 1
	dU = sz
	dV = j4
	dW = sy
	dX = j4
	goto s
m:
	if dR != 0 {
		goto M
	}
	bw = b + 464
	sl = m.G0
	af = sl - 64
	m.G0 = af
	ck = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	jT = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jT {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = jT + 1
c5:
	jU = 0
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = jU
	f0 = Fn1799(m, w, ck, af+12)
	a = m.M
	if f0 < jU {
		goto c6
	}
	sm = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if f0 != 0 {
		goto c7
	}
	jV = 0
c8:
	dS = jV
aq:
	jW = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jW {
		goto ar
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = jX
	if jX != 0 {
		goto ar
	}
	Fn2144(m, ck)
	a = m.M
ar:
	if -1 < f0 {
		goto c9
	}
	dT = af + 24
	y3 = *(*int64)(unsafe.Add(a, uint32(dT)+24))
	*(*int64)(unsafe.Add(a, uint32(bw)+32)) = y3
	y4 = *(*int64)(unsafe.Add(a, uint32(dT)+16))
	*(*int64)(unsafe.Add(a, uint32(bw)+24)) = y4
	y5 = *(*int64)(unsafe.Add(a, uint32(dT)+8))
	*(*int64)(unsafe.Add(a, uint32(bw)+16)) = y5
	y6 = *(*int64)(unsafe.Add(a, uint32(dT)))
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = y6
	f3 = 1
as:
	*(*int32)(unsafe.Add(a, uint32(bw))) = f3
	m.G0 = af + 64
	ss = *(*int32)(unsafe.Add(a, uint32(b)+464))
	if ss != 0 {
		goto da
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+468))
	if j2 == 0 {
		goto M
	}
	Fn10251(m, b+464, j2)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+468))
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+464))
	if j3 != -1 {
		goto db
	}
	if f4 == 2 {
		goto M
	}
	st = *(*int32)(unsafe.Add(a, uint32(b)+472))
	p = st
	cn = f4
	an = aW
	J = Y
	K = I
	L = Z
	N = aX
	goto N
bK:
	i8 = n + 32
	i9 = 0
	ja = base.B2i32(i2 == i9) & base.B2i32(fB != i9)
	if uint32(i1) < 2 {
		aW = i8
		dR = ja
		Y = cJ
		I = cK
		Z = cL
		aX = cM
		goto m
	}
	fC = fB
	fD = i8
	fE = ja
	fF = n + 4
	goto bL
dc:
	aW = fD
	dR = fE
	Y = fW
	I = fX
	Z = fY
	aX = fZ
	goto m
bO:
	rz = 0
	rA = *(*int32)(unsafe.Add(a, _consts[50]))
	jq = rA + 88
	cc = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = rz
	if cc == 0 {
		goto dd
	}
	rB = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	rC = *(*int32)(unsafe.Add(a, _consts[5]))
	if rC == 2 {
		goto de
	}
	rD = 0
	rE = m.G0
	cd = rE - 16
	m.G0 = cd
	jr = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = rD
	js = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = js
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = jr
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = b + 607
	rF = *(*int32)(unsafe.Add(a, _consts[5]))
	if rF != 2 {
		goto df
	}
	Fn4273(m, js)
	a = m.M
	rG = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = jr
	rH = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if rH == rG {
		goto at
	}
	Fn8563(m)
	a = m.M
at:
	m.G0 = cd + 16
de:
	rI = *(*int32)(unsafe.Add(a, _consts[6]))
	if rB == rI {
		goto dg
	}
	jt = 0
	rJ = m.G0
	ju = 48
	G = rJ - ju
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = cc
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(G)+8)) = uint8(jt)
	*(*uint8)(unsafe.Add(a, uint32(G)+36)) = uint8(jt)
	rK = 1
	*(*uint8)(unsafe.Add(a, uint32(G)+47)) = uint8(rK)
	Fn11411(m, G+36, G+47)
	a = m.M
	yw = *(*int64)(unsafe.Add(a, uint32(G)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = yw
	yx = *(*int64)(unsafe.Add(a, uint32(G)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = yx
	yy = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = yy
	yz = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = yz
	m.G0 = G + ju
	yA = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = yA
	yB = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = yB
	yC = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = yC
	yD = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = yD
	dA = cc
	goto ag
H:
	rr = *(*int32)(unsafe.Add(a, uint32(am+4)))
	if rr != 20225472 {
		goto dh
	}
	jc = *(*int32)(unsafe.Add(a, uint32(am+12)))
	if jc != -1 {
		jl = jc
		goto au
	}
dh:
	jd = Fn2165(m, am)
	a = m.M
	if jd != -1 {
		jl = jd
		goto au
	}
	ca = Fn4125(m)
	a = m.M
	rs = *(*int32)(unsafe.Add(a, uint32(ca+4)))
	je = *(*int32)(unsafe.Add(a, _consts[49]))
	if rs == je {
		goto di
	}
	Fn4105(m, ca)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(fK))) = 0
	cb = -1
	goto af
au:
	rw = Fn1781(m, w, am, jl, bp+12)
	a = m.M
	if rw != -3 {
		goto dj
	}
	dx = 0
	dy = -1
P:
	*(*int32)(unsafe.Add(a, uint32(fK))) = dx
	cb = dy
	goto af
di:
	jf = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if jf != 20193232 {
		goto dk
	}
	jh = 17036955
	ji = je
dl:
	*(*int32)(unsafe.Add(a, uint32(bp))) = am
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = ca
	rv = Fn4103(m, ji, jh, bp)
	a = m.M
	jj = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < jj {
		goto O
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jk
	if jk != 0 {
		goto O
	}
	Fn2144(m, ca)
	a = m.M
	goto O
dk:
	rt = Fn2627(m, jf, 20193232)
	a = m.M
	if rt != 0 {
		goto dm
	}
	jg = 17036996
dn:
	ru = *(*int32)(unsafe.Add(a, _consts[49]))
	jh = jg
	ji = ru
	goto dl
dm:
	jg = 17036955
	goto dn
dj:
	cN = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	if cN == 0 {
		jm = 0
		dx = jm
		dy = jm
		goto P
	}
	jn = 1
	jo = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < jo {
		dx = cN
		dy = jn
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = jo + 1
	dx = cN
	dy = jn
	goto P
bP:
	jp = ry
	goto bQ
dg:
	Fn8570(m, cc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	ce = b + 112
	dz = Fn12722(m, 8)
	a = m.M
	if dz != 0 {
		goto do
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
df:
	Fn11406(m, cd+4)
	a = m.M
	goto at
dp:
	dA = cc
	goto ag
do:
	*(*int32)(unsafe.Add(a, uint32(dz)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(dz))) = 19765396
	jv = 0
	*(*uint8)(unsafe.Add(a, uint32(ce)+28)) = uint8(jv)
	*(*int32)(unsafe.Add(a, uint32(ce)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(ce)+20)) = dz
	*(*int32)(unsafe.Add(a, uint32(ce)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(ce)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ce))) = uint8(jv)
	goto dp
ai:
	jS = bo + 24
	if jS != fF+fC*24 {
		bo = jS
		fG = fW
		fH = fX
		fI = fY
		fJ = fZ
		goto bM
	}
	goto dc
dq:
	fW = dQ
	fX = bt
	fY = bu
	fZ = bv
	goto ai
g:
	fV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fV {
		dQ = fV
		goto av
	}
	dP = fV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dP
	if dP != 0 {
		dQ = dP
		goto av
	}
	Fn2144(m, E)
	a = m.M
	dQ = dP
av:
	if bs != 0 {
		E = bs
		fM = fM + -16
		cf = cf + 16
		fN = dQ
		cO = bt
		cP = bu
		cQ = bv
		goto bS
	}
	goto dq
aj:
	jN = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < jN {
		goto aw
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = jO
	if jO != 0 {
		goto aw
	}
	Fn2144(m, bq)
	a = m.M
aw:
	if dJ == 0 {
		goto dr
	}
	bs = dJ
	bt = aV
	bu = br
	bv = X
	goto g
ds:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dt:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	sd = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(sd)+84))
	if dM&268435456 == 0 {
		goto du
	}
	p = E
	cn = 0
	an = bo
	J = fN
	K = cO
	L = cP
	N = cQ
	goto N
bV:
	yE = int64(*(*uint32)(unsafe.Add(a, uint32(cf+4))))
	b3 = 0 - yE
	if 1029 < uint64(b3+5) {
		goto dv
	}
	ch = base.I32_wrap_i64(b3)<<4 + 20252432
t:
	if ch == 0 {
		goto dt
	}
	bq = ch
	goto J
bU:
	cH = int64(*(*uint32)(unsafe.Add(a, uint32(cf+4))))
	if 1024 < uint64(cH) {
		goto dw
	}
	cg = base.I32_wrap_i64(cH)<<4 + 20252432
u:
	if cg != 0 {
		bq = cg
		goto J
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dw:
	if 1073741823 < uint64(cH) {
		goto dx
	}
	rQ = 0
	dC = *(*int32)(unsafe.Add(a, _consts[26]))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[85])))
	if dD == rQ {
		goto dy
	}
	rR = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[85]))) = rR
	rS = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[86]))) = rS + -1
	Fn2197(m, dD)
	a = m.M
	dE = dD
dz:
	*(*int32)(unsafe.Add(a, uint32(dE+12))) = base.I32_wrap_i64(cH)
	jA = 8
	*(*int32)(unsafe.Add(a, uint32(dE+jA))) = jA
	cg = dE
	goto u
dx:
	if uint64(cH) < 1152921504606846976 {
		goto dA
	}
	jB = 3
dB:
	fP = Fn1646(m, jB)
	a = m.M
	if fP != 0 {
		goto dC
	}
	cg = 0
	goto u
dy:
	cS = Fn2372(m, 16)
	a = m.M
	if cS == 0 {
		rT = Fn4137(m)
		a = m.M
		cg = 0
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(cS+4))) = 20189268
	jz = *(*int32)(unsafe.Add(a, _consts[87]))
	if 1073741823 < jz {
		goto dD
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = jz + 1
dD:
	Fn2197(m, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cS+8))) = 1
	dE = cS
	goto dz
dC:
	ic = cH
	fQ = fP + 12
dE:
	*(*int32)(unsafe.Add(a, uint32(fQ))) = base.I32_wrap_i64(ic) & 1073741823
	qd = int64(uint64(ic) >> 30)
	if qd != 0 {
		ic = qd
		fQ = fQ + 4
		goto dE
	}
	cg = fP
	goto u
dA:
	jB = 2
	goto dB
dv:
	if 2147483646 < uint64(b3+1073741823) {
		goto dF
	}
	rU = 0
	dF = *(*int32)(unsafe.Add(a, _consts[26]))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[85])))
	if dG == rU {
		goto dG
	}
	rV = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[85]))) = rV
	rW = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[86]))) = rW + -1
	Fn2197(m, dG)
	a = m.M
	dH = dG
dH:
	fR = base.I32_wrap_i64(b3)
	jD = fR >> 31
	*(*int32)(unsafe.Add(a, uint32(dH+12))) = fR ^ jD - jD
	jE = 8
	*(*int32)(unsafe.Add(a, uint32(dH+jE))) = int32(uint32(fR)>>30)&2 | jE
	ch = dH
	goto t
dF:
	qe = b3 >> 63
	qf = b3 ^ qe - qe
	if uint64(qf) < 1152921504606846976 {
		goto dI
	}
	fS = 3
dJ:
	dI = Fn1646(m, fS)
	a = m.M
	if dI != 0 {
		goto dK
	}
	ch = 0
	goto t
dG:
	cT = Fn2372(m, 16)
	a = m.M
	if cT == 0 {
		rX = Fn4137(m)
		a = m.M
		ch = 0
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(cT+4))) = 20189268
	jC = *(*int32)(unsafe.Add(a, _consts[87]))
	if 1073741823 < jC {
		goto dL
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = jC + 1
dL:
	Fn2197(m, cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cT+8))) = 1
	dH = cT
	goto dH
dK:
	*(*int32)(unsafe.Add(a, uint32(dI+8))) = fS<<3 | base.I32_wrap_i64(int64(uint64(b3)>>62))&2
	fT = dI + 12
	id = qf
dM:
	*(*int32)(unsafe.Add(a, uint32(fT))) = base.I32_wrap_i64(id) & 1073741823
	qg = int64(uint64(id) >> 30)
	if qg != 0 {
		fT = fT + 4
		id = qg
		goto dM
	}
	ch = dI
	goto t
dI:
	fS = 2
	goto dJ
ax:
	sa = *(*int32)(unsafe.Add(a, uint32(b)+408))
	sb = *(*int32)(unsafe.Add(a, uint32(b)+412))
	sc = *(*int32)(unsafe.Add(a, uint32(b)+416))
	aV = sb
	br = sa
	X = sc
	goto aj
bW:
	cj = b + 392
	dL = Fn12722(m, 8)
	a = m.M
	if dL != 0 {
		goto dN
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	Fn11406(m, ci+4)
	a = m.M
	goto ak
bZ:
	jI = 0
	r8 = m.G0
	jJ = 48
	H = r8 - jJ
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = dK
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+8)) = uint8(jI)
	*(*uint8)(unsafe.Add(a, uint32(H)+36)) = uint8(jI)
	r9 = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+47)) = uint8(r9)
	Fn11411(m, H+36, H+47)
	a = m.M
	yF = *(*int64)(unsafe.Add(a, uint32(H)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = yF
	yG = *(*int64)(unsafe.Add(a, uint32(H)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = yG
	yH = *(*int64)(unsafe.Add(a, uint32(H)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = yH
	yI = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = yI
	m.G0 = H + jJ
	yJ = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = yJ
	yK = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = yK
	yL = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = yL
	yM = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = yM
	goto ax
dN:
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(dL))) = 19765396
	jK = 0
	*(*uint8)(unsafe.Add(a, uint32(cj)+28)) = uint8(jK)
	*(*int32)(unsafe.Add(a, uint32(cj)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(cj)+20)) = dL
	*(*int32)(unsafe.Add(a, uint32(cj)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(cj)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(cj))) = uint8(jK)
	goto ax
du:
	cU = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < cU {
		dN = dM
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = cU + 1
	if cU == 1073741823 {
		dN = dM
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = cU
	if cU != 0 {
		dN = dM
		goto Q
	}
	Fn2144(m, 20225472)
	a = m.M
	se = *(*int32)(unsafe.Add(a, uint32(E)+4))
	sf = *(*int32)(unsafe.Add(a, uint32(se)+84))
	dN = sf
Q:
	if dN&536870912 != 0 {
		p = E
		cn = 1
		an = bo
		J = fN
		K = cO
		L = cP
		N = cQ
		goto N
	}
	cV = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < cV {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = cV + 1
	if cV == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = cV
	if cV != 0 {
		goto R
	}
	Fn2144(m, 20190240)
	a = m.M
R:
	ae = Fn12723(m, 72)
	a = m.M
	if ae == 0 {
		goto ds
	}
	cW = *(*int32)(unsafe.Add(a, uint32(E)))
	if cW < 1073741824 {
		goto dO
	}
	sg = 0
	yN = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = yN
	yO = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = yO
	yP = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = yP
	yQ = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = yQ
	yR = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = yR
S:
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = E
	jL = -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jL
	yX = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = yX
	yY = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = yY
	yZ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(ae)+24)) = yZ
	y0 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(ae)+32)) = y0
	y1 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(ae)+40)) = y1
	y2 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(ae)+48)) = y2
	*(*int32)(unsafe.Add(a, uint32(ae)+56)) = jL
	jM = 1
	dU = ae
	dV = 0
	dW = jM
	dX = jM
	goto s
dO:
	*(*int32)(unsafe.Add(a, uint32(E))) = cW + 1
	sh = 0
	yS = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = yS
	yT = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = yT
	yU = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = yU
	yV = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = yV
	yW = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = yW
	if cW == 1073741823 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cW
	if cW != 0 {
		goto S
	}
	Fn2144(m, E)
	a = m.M
	goto S
dr:
	if br == 0 {
		bs = dJ
		bt = aV
		bu = br
		bv = X
		goto g
	}
	if aV == 0 {
		goto dP
	}
	jP = *(*int32)(unsafe.Add(a, uint32(X)))
	if jP == 0 {
		goto dQ
	}
	m.T0[jP].(func(*base.Module, int32))(m, aV)
	a = m.M
dQ:
	si = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if si == 0 {
		bs = fO
		bt = aV
		bu = br
		bv = X
		goto g
	}
	Fn12726(m, aV)
	a = m.M
	bs = fO
	bt = aV
	bu = br
	bv = X
	goto g
dP:
	sj = 0
	sk = *(*int32)(unsafe.Add(a, _consts[0]))
	if sj < sk {
		goto dR
	}
	Fn8601(m, X)
	a = m.M
	dO = 0
T:
	bs = 0
	bt = dO
	bu = br
	bv = X
	goto g
dR:
	fU = 0
	jQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jQ {
		dO = fU
		goto T
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = jR
	if jR != 0 {
		dO = fU
		goto T
	}
	Fn2144(m, X)
	a = m.M
	dO = fU
	goto T
c6:
	cl = Fn4125(m)
	a = m.M
	if cl == 0 {
		goto dS
	}
	sn = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	so = *(*int32)(unsafe.Add(a, _consts[5]))
	if so == 2 {
		goto dT
	}
	Fn8564(m, af+63)
	a = m.M
dT:
	sp = *(*int32)(unsafe.Add(a, _consts[6]))
	if sn == sp {
		goto dU
	}
	Fn8565(m, af+24, cl)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = 1
	dS = cl
	goto aq
c7:
	jV = sm
	goto c8
dU:
	Fn8570(m, cl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = 0
	Fn8566(m, af+24)
	a = m.M
	dS = cl
	goto aq
c9:
	if dS == 0 {
		goto dV
	}
	sq = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	sr = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	f1 = sr
	cm = dS
	f2 = sq << 4
dW:
	if f2 == 0 {
		goto dX
	}
	jY = Fn8993(m, f1, cm)
	a = m.M
	jZ = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < jZ {
		goto ay
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = j0
	if j0 != 0 {
		goto ay
	}
	Fn2144(m, cm)
	a = m.M
ay:
	if jY != 0 {
		f1 = f1 + 16
		cm = jY
		f2 = f2 + -16
		goto dW
	}
dV:
	j1 = 0
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = j1
	f3 = j1
	goto as
dX:
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = cm
	f3 = 0
	goto as
db:
	za = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = za
	zb = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = zb
	zc = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = zc
	sw = *(*int32)(unsafe.Add(a, uint32(b)+472))
	sx = *(*int32)(unsafe.Add(a, uint32(b)+476))
	dU = sw
	dV = j3
	dW = sx
	dX = f4
	goto s
da:
	y7 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = y7
	y8 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = y8
	y9 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = y9
	su = *(*int32)(unsafe.Add(a, uint32(b)+472))
	sv = *(*int32)(unsafe.Add(a, uint32(b)+476))
	dU = su
	dV = 1
	dW = sv
	dX = aW
	goto s
az:
	vr = m.G0
	a1 = vr - 32
	m.G0 = a1
	*(*int32)(unsafe.Add(a, uint32(a1)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = 19590536
	vs = 1
	*(*uint16)(unsafe.Add(a, uint32(a1)+28)) = uint16(vs)
	*(*int32)(unsafe.Add(a, uint32(a1)+24)) = 19590576
	*(*int32)(unsafe.Add(a, uint32(a1)+20)) = a1 + 12
	Fn11145(m, a1+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	eB = *(*int32)(unsafe.Add(a, uint32(p)))
	if cn != 0 {
		goto dY
	}
	if 1073741823 < eB {
		Q = z
		S = A
		T = B
		U = C
		goto a
	}
	mL = eB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = mL
	if mL == 0 {
		goto aA
	}
	Q = z
	S = A
	T = B
	U = C
	goto a
ap:
	Fn2144(m, p)
	a = m.M
	aj = b
	ak = w
	al = t
	goto c
aB:
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = mK
	if mK != 0 {
		aj = b
		ak = w
		al = t
		goto c
	}
	goto ap
h:
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	mF = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < mF {
		goto aC
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(g8))) = mG
	if mG != 0 {
		goto aC
	}
	Fn2144(m, g8)
	a = m.M
aC:
	mH = *(*int32)(unsafe.Add(a, uint32(p)))
	if mH < 1073741824 {
		mJ = mH
		goto aB
	}
	aj = b
	ak = w
	al = t
	goto c
aD:
	mB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < mB {
		goto aE
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = mC
	if mC != 0 {
		goto aE
	}
	Fn2144(m, D)
	a = m.M
aE:
	mD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < mD {
		goto h
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = mE
	if mE != 0 {
		goto h
	}
	Fn2144(m, q)
	a = m.M
	goto h
dZ:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aF
	u3 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	u4 = int32(*(*uint8)(unsafe.Add(a, uint32(u3)+87)))
	if u4&32 != 0 {
		goto d0
	}
	mq = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < mq {
		goto d1
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = mq + 1
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = aF
	u5 = m.G0
	ao = u5 - 32
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(ao))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = 19576592
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = b + 464
	qw = 32
	*(*int64)(unsafe.Add(a, uint32(ao)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(qw)%64) | base.I64_extend_i32_u(ao+8)
	*(*int64)(unsafe.Add(a, uint32(ao)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(qw)%64) | base.I64_extend_i32_u(ao)
	Fn8594(m, 16780435, ao+16, 19576608)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d2:
	uQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	mc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	uR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	et = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(c9) <= uint32(uR-et) {
		goto d3
	}
	eu = b + 52
	uS = m.G0
	bK = uS - 16
	m.G0 = bK
	gY = c9 + et
	if uint32(c9) <= uint32(gY) {
		goto d4
	}
	md = 0
	Fn8633(m, md, md)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d5:
	Aw = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = Aw
	Ax = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = Ax
	Ay = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = Ay
	Az = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Az
	AA = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(d))) = AA
	goto r
d6:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d7:
	kS = p
	bC = J
	aY = K
	ea = L
	bD = N
d8:
	tN = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if tN == -1 {
		goto d9
	}
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = gw
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gw
	tO = Fn1785(m, kS, rm, b+392, b+464, gw)
	a = m.M
	if tO == 0 {
		goto ea
	}
	tP = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = tP + -1
	q = *(*int32)(unsafe.Add(a, uint32(b)+392))
	kT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kT {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = kT + 1
eb:
	D = *(*int32)(unsafe.Add(a, uint32(b)+464))
	kU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kU {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = kU + 1
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = D
	kV = 1
	Fn10343(m, b+248, b+344, kV, 0)
	a = m.M
	tQ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	switch tQ + kV {
	case 0:
		goto ed
	case 1:
		goto ee
	default:
	}
	Ar = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = Ar
	As = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = As
	At = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = At
	Au = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Au
	Av = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(d))) = Av
	goto aD
ef:
	c0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if c0 < 1073741824 {
		goto eg
	}
	tB = 0
	zI = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = zI
	zJ = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = zJ
	zK = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = zK
	zL = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = zL
	zM = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(u))) = zM
	kN = -1
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = kN
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = kN
U:
	tD = *(*int32)(unsafe.Add(a, uint32(n)+60))
	tE = *(*int32)(unsafe.Add(a, uint32(n)+64))
	Fn10339(m, b+464, an, b+392, b9&1, tD, tE)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(b)+60))
	tF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if gt != tF {
		goto aF
	}
	d9 = b + 52
	tG = m.G0
	bB = tG - 16
	m.G0 = bB
	gu = 4
	kP = *(*int32)(unsafe.Add(a, uint32(d9)))
	tH = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	kQ = kP << 1
	if uint32(gu) < uint32(kQ) {
		goto eh
	}
	gv = gu
ei:
	Fn8635(m, bB+gu, kP, tH, gv, 8, 72)
	a = m.M
	tI = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if tI != 1 {
		goto ej
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	tK = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	Fn8633(m, tJ, tK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ek:
	zD = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = zD
	zE = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = zE
	zF = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = zF
	zG = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = zG
	zH = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(d))) = zH
	goto r
el:
	to = *(*int32)(unsafe.Add(a, uint32(b)+116))
	kz = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	tp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(cZ) <= uint32(tp-d6) {
		goto em
	}
	d7 = b + 52
	tq = m.G0
	bA = tq - 16
	m.G0 = bA
	gk = cZ + d6
	if uint32(cZ) <= uint32(gk) {
		goto en
	}
	kA = 0
	Fn8633(m, kA, kA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eo:
	cY = b + 464
	co = *(*int32)(unsafe.Add(a, uint32(n)+56))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ti = m.G0
	cp = ti - 48
	m.G0 = cp
	ku = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ku {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = ku + 1
ep:
	tj = Fn1807(m, t, co, d3)
	a = m.M
	if -1 < tj {
		qm = 0
		goto eq
	}
	d4 = Fn4125(m)
	a = m.M
	if d4 == 0 {
		goto er
	}
	tk = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	tl = *(*int32)(unsafe.Add(a, _consts[5]))
	if tl == 2 {
		goto es
	}
	Fn8564(m, cp+47)
	a = m.M
es:
	tm = *(*int32)(unsafe.Add(a, _consts[6]))
	if tk == tm {
		goto et
	}
	Fn8565(m, cp+8, d4)
	a = m.M
eu:
	d5 = cp + 8
	zu = *(*int64)(unsafe.Add(a, uint32(d5)+24))
	*(*int64)(unsafe.Add(a, uint32(cY)+32)) = zu
	zv = *(*int64)(unsafe.Add(a, uint32(d5)+16))
	*(*int64)(unsafe.Add(a, uint32(cY)+24)) = zv
	zw = *(*int64)(unsafe.Add(a, uint32(d5)+8))
	*(*int64)(unsafe.Add(a, uint32(cY)+16)) = zw
	zx = *(*int64)(unsafe.Add(a, uint32(d5)))
	*(*int64)(unsafe.Add(a, uint32(cY)+8)) = zx
	qm = 1
eq:
	*(*int64)(unsafe.Add(a, uint32(cY))) = qm
	kv = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < kv {
		goto aG
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = kw
	if kw != 0 {
		goto aG
	}
	Fn2144(m, d3)
	a = m.M
aG:
	kx = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < kx {
		goto aH
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = ky
	if ky != 0 {
		goto aH
	}
	Fn2144(m, co)
	a = m.M
aH:
	m.G0 = cp + 48
	zy = *(*int64)(unsafe.Add(a, uint32(b)+464))
	if zy != 1 {
		z = J
		A = K
		B = L
		C = N
		goto b
	}
	qn = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = qq
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = qq
	zz = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = zz
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = qp
	zA = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = zA
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = qo
	zB = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = zB
	*(*int64)(unsafe.Add(a, uint32(b)+492)) = qn
	zC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = zC
	tn = *(*int32)(unsafe.Add(a, uint32(b)+496))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = tn
	goto r
c3:
	s5 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	kg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+124))
	s6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(cX) <= uint32(s6-d0) {
		goto ev
	}
	d1 = b + 52
	s7 = m.G0
	bz = s7 - 16
	m.G0 = bz
	gc = cX + d0
	if uint32(cX) <= uint32(gc) {
		goto ew
	}
	kh = 0
	Fn8633(m, kh, kh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	sW = *(*int32)(unsafe.Add(a, uint32(b)+116))
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	sX = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if f9 != sX {
		goto aI
	}
	dZ = b + 236
	sY = m.G0
	by = sY - 16
	m.G0 = by
	ga = 4
	kd = *(*int32)(unsafe.Add(a, uint32(dZ)))
	sZ = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	ke = kd << 1
	if uint32(ga) < uint32(ke) {
		goto ex
	}
	gb = ga
ey:
	kf = 4
	Fn11412(m, by+ga, kd, sZ, gb, kf, kf)
	a = m.M
	s0 = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if s0 != 1 {
		goto ez
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(by)+8))
	s2 = *(*int32)(unsafe.Add(a, uint32(by)+12))
	Fn8633(m, s1, s2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	sU = *(*int32)(unsafe.Add(a, uint32(n)+68))
	Fn10252(m, b+112, sU+8, b+368, b8)
	a = m.M
	sV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	switch sV + 1 {
	case 0:
		goto dZ
	case 1:
		goto d2
	default:
		goto d5
	}
c0:
	if cn != 1 {
		goto ef
	}
	kc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kc {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = kc + 1
eA:
	f8 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f8
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = f8
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = p
	sT = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if f8 == sT {
		goto d7
	}
	goto az
cZ:
	sR = *(*int32)(unsafe.Add(a, uint32(n)+68))
	Fn10252(m, b+112, sR+8, b+368, b8)
	a = m.M
	sS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	switch sS + 1 {
	case 0:
		goto eo
	case 1:
		goto el
	default:
		goto ek
	}
cY:
	ag = Fn12723(m, 72)
	a = m.M
	if ag == 0 {
		goto d6
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < j5 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = j5 + 1
eB:
	sG = 0
	qh = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(r))) = qh
	qi = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = qi
	qj = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = qj
	qk = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = qk
	ql = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = ql
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = p
	j6 = -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = j6
	zj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = zj
	zk = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = zk
	zl = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(ag)+24)) = zl
	zm = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(ag)+32)) = zm
	zn = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(ag)+40)) = zn
	zo = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(ag)+48)) = zo
	*(*int32)(unsafe.Add(a, uint32(ag)+56)) = j6
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 4294967296
	j7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < j7 {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = j7 + 1
eC:
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = ql
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = qk
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = qj
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = qi
	*(*int64)(unsafe.Add(a, uint32(u))) = qh
	j8 = -1
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = j8
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = j8
	sH = *(*int32)(unsafe.Add(a, uint32(n)+60))
	sI = *(*int32)(unsafe.Add(a, uint32(n)+64))
	Fn10339(m, b+464, an, b+392, b9&1, sH, sI)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	sJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if f5 != sJ {
		goto aJ
	}
	dY = b + 52
	sK = m.G0
	bx = sK - 16
	m.G0 = bx
	f6 = 4
	j9 = *(*int32)(unsafe.Add(a, uint32(dY)))
	sL = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	ka = j9 << 1
	if uint32(f6) < uint32(ka) {
		goto eD
	}
	f7 = f6
eE:
	Fn8635(m, bx+f6, j9, sL, f7, 8, 72)
	a = m.M
	sM = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if sM != 1 {
		goto eF
	}
	sN = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	sO = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	Fn8633(m, sN, sO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	sQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kb = 72
	base.MemoryCopy(m, sQ+f5*kb, b+464, kb)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f5 + 1
	Fn9637(m, b+112)
	a = m.M
	z = J
	A = K
	B = L
	C = N
	goto b
eD:
	f7 = ka
	goto eE
eF:
	sP = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	*(*int32)(unsafe.Add(a, uint32(dY))) = f7
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = sP
	m.G0 = bx + 16
	goto aJ
aI:
	s4 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(s4+f9<<2))) = sW
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = f9 + 1
	z = J
	A = K
	B = L
	C = N
	goto b
ex:
	gb = ke
	goto ey
ez:
	s3 = *(*int32)(unsafe.Add(a, uint32(by)+8))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = gb
	*(*int32)(unsafe.Add(a, uint32(dZ)+4)) = s3
	m.G0 = by + 16
	goto aI
aK:
	if s5 != 0 {
		Fn12726(m, kg)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ks
	z = kt
	A = K
	B = L
	C = N
	goto b
aL:
	kl = 72
	gh = kk + gg*kl
	gi = kg
	km = gg
	kn = cX * kl
eG:
	ko = b + 464
	d2 = 72
	base.MemoryCopy(m, ko, gi, d2)
	kp = b + 392
	kq = 1
	tg = *(*int32)(unsafe.Add(a, uint32(n)+60))
	th = *(*int32)(unsafe.Add(a, uint32(n)+64))
	Fn10339(m, kp, an, ko, b9&kq, tg, th)
	a = m.M
	base.MemoryCopy(m, gh, kp, d2)
	kr = km + kq
	gj = kn + -72
	if gj != 0 {
		gh = gh + d2
		gi = gi + d2
		km = kr
		kn = gj
		goto eG
	}
	ks = kr
	kt = gj
	goto aK
ev:
	if cX == 0 {
		ks = d0
		kt = J
		goto aK
	}
	tf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kk = tf
	gg = d0
	goto aL
eH:
	td = *(*int32)(unsafe.Add(a, uint32(b)+56))
	te = *(*int32)(unsafe.Add(a, uint32(b)+60))
	kk = td
	gg = te
	goto aL
ew:
	gd = 4
	ki = *(*int32)(unsafe.Add(a, uint32(d1)))
	s8 = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	kj = ki << 1
	if uint32(gc) < uint32(kj) {
		goto eI
	}
	ge = gc
eJ:
	if uint32(ge) < uint32(gd) {
		goto eK
	}
	gf = ge
eL:
	Fn8635(m, bz+gd, ki, s8, gf, 8, 72)
	a = m.M
	s9 = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if s9 != 1 {
		goto eM
	}
	ta = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	tb = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	Fn8633(m, ta, tb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eI:
	ge = kj
	goto eJ
eK:
	gf = gd
	goto eL
eM:
	tc = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	*(*int32)(unsafe.Add(a, uint32(d1))) = gf
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = tc
	m.G0 = bz + 16
	goto eH
et:
	Fn8570(m, d4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
er:
	Fn8566(m, cp+8)
	a = m.M
	goto eu
aM:
	if to != 0 {
		Fn12726(m, kz)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = kL
	z = kM
	A = K
	B = L
	C = N
	goto b
aN:
	kE = 72
	gq = kD + gp*kE
	gr = kz
	kF = gp
	kG = cZ * kE
eN:
	kH = b + 464
	d8 = 72
	base.MemoryCopy(m, kH, gr, d8)
	kI = b + 392
	kJ = 1
	tz = *(*int32)(unsafe.Add(a, uint32(n)+60))
	tA = *(*int32)(unsafe.Add(a, uint32(n)+64))
	Fn10339(m, kI, an, kH, b9&kJ, tz, tA)
	a = m.M
	base.MemoryCopy(m, gq, kI, d8)
	kK = kF + kJ
	gs = kG + -72
	if gs != 0 {
		gq = gq + d8
		gr = gr + d8
		kF = kK
		kG = gs
		goto eN
	}
	kL = kK
	kM = gs
	goto aM
em:
	if cZ == 0 {
		kL = d6
		kM = J
		goto aM
	}
	ty = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kD = ty
	gp = d6
	goto aN
eO:
	tw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	kD = tw
	gp = tx
	goto aN
en:
	gl = 4
	kB = *(*int32)(unsafe.Add(a, uint32(d7)))
	tr = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	kC = kB << 1
	if uint32(gk) < uint32(kC) {
		goto eP
	}
	gm = gk
eQ:
	if uint32(gm) < uint32(gl) {
		goto eR
	}
	gn = gm
eS:
	Fn8635(m, bA+gl, kB, tr, gn, 8, 72)
	a = m.M
	ts = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if ts != 1 {
		goto eT
	}
	tt = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	tu = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	Fn8633(m, tt, tu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eP:
	gm = kC
	goto eQ
eR:
	gn = gl
	goto eS
eT:
	tv = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	*(*int32)(unsafe.Add(a, uint32(d7))) = gn
	*(*int32)(unsafe.Add(a, uint32(d7)+4)) = tv
	m.G0 = bA + 16
	goto eO
eg:
	*(*int32)(unsafe.Add(a, uint32(p))) = c0 + 1
	tC = 0
	zN = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(u))) = zN
	zO = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = zO
	zP = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = zP
	zQ = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = zQ
	zR = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = zR
	kO = -1
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = kO
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = kO
	if c0 == 1073741823 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = c0
	if c0 != 0 {
		goto U
	}
	Fn2144(m, p)
	a = m.M
	goto U
aF:
	tM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kR = 72
	base.MemoryCopy(m, tM+gt*kR, b+464, kR)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gt + 1
	Q = J
	S = K
	T = L
	U = N
	goto a
eh:
	gv = kQ
	goto ei
ej:
	tL = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	*(*int32)(unsafe.Add(a, uint32(d9))) = gv
	*(*int32)(unsafe.Add(a, uint32(d9)+4)) = tL
	m.G0 = bB + 16
	goto aF
i:
	uO = *(*int32)(unsafe.Add(a, uint32(b)+296))
	mb = *(*int32)(unsafe.Add(a, uint32(b)+288))
	uP = *(*int32)(unsafe.Add(a, uint32(mb)+8))
	if uO != uP {
		goto az
	}
	kS = mb
	bC = cs
	aY = ct
	ea = D
	bD = cu
	goto d8
aO:
	Fn2144(m, q)
	a = m.M
	cs = l8
	ct = l9
	cu = ma
	goto i
V:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = gW
	er = b + 304
	lU = *(*int32)(unsafe.Add(a, uint32(er)+12))
	gX = *(*int32)(unsafe.Add(a, uint32(er)+4))
	uH = base.I32_div_u_s(lU-gX, int32(72))
	if lU == gX {
		goto eU
	}
	bJ = gX
	lV = uH
eV:
	Fn9357(m, bJ+16)
	a = m.M
	lW = bJ + 56
	uI = *(*int32)(unsafe.Add(a, uint32(lW)))
	if uI == -1 {
		goto eW
	}
	Fn9358(m, lW)
	a = m.M
eW:
	uJ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if uJ != -1 {
		goto eX
	}
	es = *(*int32)(unsafe.Add(a, uint32(bJ+4)))
	uK = 0
	uL = *(*int32)(unsafe.Add(a, _consts[0]))
	if uK < uL {
		goto eY
	}
	Fn8601(m, es)
	a = m.M
v:
	lZ = lV + -1
	if lZ != 0 {
		bJ = bJ + 72
		lV = lZ
		goto eV
	}
eU:
	uM = *(*int32)(unsafe.Add(a, uint32(er)+8))
	if uM == 0 {
		goto eZ
	}
	uN = *(*int32)(unsafe.Add(a, uint32(er)))
	Fn12725(m, uN)
	a = m.M
eZ:
	l4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < l4 {
		goto aP
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = l5
	if l5 != 0 {
		goto aP
	}
	Fn2144(m, D)
	a = m.M
aP:
	l6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < l6 {
		cs = c6
		ct = c7
		cu = c8
		goto i
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = l7
	if l7 != 0 {
		cs = c6
		ct = c7
		cu = c8
		goto i
	}
	l8 = c6
	l9 = c7
	ma = c8
	goto aO
e0:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e1:
	Fn8594(m, 19765812, 145, 19619776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e2:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ee:
	lv = *(*int32)(unsafe.Add(a, uint32(b)+260))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+256))
	ul = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ul
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ej
	lw = lv * 72
	lx = ej + lw
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = lx
	if lv == 0 {
		gW = ej
		c6 = bC
		c7 = aY
		c8 = bD
		goto V
	}
	R = ej
	ly = bC
	lz = lw
	lA = aY
	gN = bD
e3:
	lB = *(*int32)(unsafe.Add(a, uint32(R+56)))
	if lB == -2 {
		goto e4
	}
	Aa = *(*int64)(unsafe.Add(a, uint32(R+60)))
	*(*int64)(unsafe.Add(a, uint32(i3))) = Aa
	um = *(*int32)(unsafe.Add(a, uint32(R+68)))
	*(*int32)(unsafe.Add(a, uint32(i3)+8)) = um
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = lB
	Ab = *(*int64)(unsafe.Add(a, uint32(R)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Ab
	Ac = *(*int64)(unsafe.Add(a, uint32(R)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Ac
	Ad = *(*int64)(unsafe.Add(a, uint32(R)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Ad
	Ae = *(*int64)(unsafe.Add(a, uint32(R)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Ae
	Af = *(*int64)(unsafe.Add(a, uint32(R)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Af
	Ag = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Ag
	Ah = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Ah
	lC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741824 <= lC {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = lC + 1
e5:
	a0 = b + 112
	un = m.G0
	bG = un - 16
	m.G0 = bG
	Fn9690(m, bG, q)
	a = m.M
	lD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < lD {
		goto aQ
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = lE
	if lE != 0 {
		goto aQ
	}
	Fn2144(m, q)
	a = m.M
aQ:
	lF = *(*int32)(unsafe.Add(a, uint32(a0)+56))
	if lF == -1 {
		goto e6
	}
	gO = *(*int32)(unsafe.Add(a, uint32(a0)+64))
	if gO != lF {
		goto e7
	}
	Fn10260(m, b+168)
	a = m.M
e7:
	*(*int32)(unsafe.Add(a, uint32(a0)+64)) = gO + 1
	uo = *(*int32)(unsafe.Add(a, uint32(a0)+60))
	lG = uo + gO<<4
	Ai = *(*int64)(unsafe.Add(a, uint32(bG)))
	*(*int64)(unsafe.Add(a, uint32(lG))) = Ai
	Aj = *(*int64)(unsafe.Add(a, uint32(bG)+8))
	*(*int64)(unsafe.Add(a, uint32(lG)+8)) = Aj
e8:
	base.MemoryCopy(m, b+464, a0, int32(72))
	m.G0 = bG + 16
	up = 0
	uq = *(*int32)(unsafe.Add(a, _consts[0]))
	if uq <= up {
		goto e1
	}
	el = *(*int32)(unsafe.Add(a, uint32(n)+56))
	lH = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < lH {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = lH + 1
e9:
	lI = *(*int32)(unsafe.Add(a, uint32(n)+64))
	em = *(*int32)(unsafe.Add(a, uint32(n)+60))
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if lJ == -1 {
		goto fa
	}
	en = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if en != lJ {
		goto aR
	}
	ur = m.G0
	bH = ur - 16
	m.G0 = bH
	gP = 4
	lK = *(*int32)(unsafe.Add(a, uint32(W)))
	us = *(*int32)(unsafe.Add(a, uint32(W)+4))
	lL = lK << 1
	if uint32(gP) < uint32(lL) {
		goto fb
	}
	gQ = gP
fc:
	Fn8635(m, bH+gP, lK, us, gQ, 8, 16)
	a = m.M
	ut = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	if ut != 1 {
		goto fd
	}
	uu = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	uv = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	Fn8633(m, uu, uv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fe:
	z5 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = z5
	z6 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = z6
	z7 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = z7
	z8 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = z8
	z9 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(d))) = z9
	goto aD
d9:
	uj = m.G0
	aZ = uj - 32
	m.G0 = aZ
	*(*int32)(unsafe.Add(a, uint32(aZ)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = 19590479
	uk = 1
	*(*uint16)(unsafe.Add(a, uint32(aZ)+28)) = uint16(uk)
	*(*int32)(unsafe.Add(a, uint32(aZ)+24)) = 19590520
	*(*int32)(unsafe.Add(a, uint32(aZ)+20)) = aZ + 12
	Fn11145(m, aZ+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ed:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+256))
	kY = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if kY == -2 {
		goto ff
	}
	if !(kY < 1) {
		Fn12726(m, eb)
		a = m.M
	}
W:
	tR = *(*int32)(unsafe.Add(a, uint32(n)+68))
	Fn10267(m, b+112, tR+8, b+356, b8)
	a = m.M
	tS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	switch tS + 1 {
	case 0:
		goto fg
	case 1:
		goto fh
	default:
		goto fe
	}
ea:
	gx = *(*int32)(unsafe.Add(a, uint32(b)+288))
	kW = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < kW {
		z = bC
		A = aY
		B = ea
		C = bD
		goto b
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = kX
	if kX != 0 {
		z = bC
		A = aY
		B = ea
		C = bD
		goto b
	}
	Fn2144(m, gx)
	a = m.M
	z = bC
	A = aY
	B = ea
	C = bD
	goto b
ff:
	kZ = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < kZ {
		goto W
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = k0
	if k0 != 0 {
		goto W
	}
	Fn2144(m, eb)
	a = m.M
	goto W
aS:
	lr = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < lr {
		goto aT
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ls
	if ls != 0 {
		goto aT
	}
	Fn2144(m, D)
	a = m.M
aT:
	if lq == 0 {
		cs = c3
		ct = c4
		cu = c5
		goto i
	}
	lt = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < lt {
		cs = c3
		ct = c4
		cu = c5
		goto i
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = lu
	if lu != 0 {
		cs = c3
		ct = c4
		cu = c5
		goto i
	}
	l8 = c3
	l9 = c4
	ma = c5
	goto aO
fi:
	lq = 0
	c3 = bC
	c4 = aY
	c5 = bD
	goto aS
fh:
	tZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	gy = *(*int32)(unsafe.Add(a, uint32(b)+120))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	t0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(c2) <= uint32(t0-ef) {
		goto fj
	}
	eg = b + 52
	t1 = m.G0
	bE = t1 - 16
	m.G0 = bE
	gz = c2 + ef
	if uint32(c2) <= uint32(gz) {
		goto fk
	}
	k7 = 0
	Fn8633(m, k7, k7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fg:
	c1 = b + 464
	ec = *(*int32)(unsafe.Add(a, uint32(b)+116))
	tT = m.G0
	cq = tT - 48
	m.G0 = cq
	tU = Fn1807(m, t, q, ec)
	a = m.M
	if -1 < tU {
		qr = 0
		goto fl
	}
	ed = Fn4125(m)
	a = m.M
	if ed == 0 {
		goto fm
	}
	tV = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	tW = *(*int32)(unsafe.Add(a, _consts[5]))
	if tW == 2 {
		goto fn
	}
	Fn8564(m, cq+47)
	a = m.M
fn:
	tX = *(*int32)(unsafe.Add(a, _consts[6]))
	if tV == tX {
		goto fo
	}
	Fn8565(m, cq+8, ed)
	a = m.M
fp:
	ee = cq + 8
	zS = *(*int64)(unsafe.Add(a, uint32(ee)+24))
	*(*int64)(unsafe.Add(a, uint32(c1)+32)) = zS
	zT = *(*int64)(unsafe.Add(a, uint32(ee)+16))
	*(*int64)(unsafe.Add(a, uint32(c1)+24)) = zT
	zU = *(*int64)(unsafe.Add(a, uint32(ee)+8))
	*(*int64)(unsafe.Add(a, uint32(c1)+16)) = zU
	zV = *(*int64)(unsafe.Add(a, uint32(ee)))
	*(*int64)(unsafe.Add(a, uint32(c1)+8)) = zV
	qr = 1
fl:
	*(*int64)(unsafe.Add(a, uint32(c1))) = qr
	k1 = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < k1 {
		goto aU
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = k2
	if k2 != 0 {
		goto aU
	}
	Fn2144(m, ec)
	a = m.M
aU:
	k3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < k3 {
		goto aV
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = k4
	if k4 != 0 {
		goto aV
	}
	Fn2144(m, q)
	a = m.M
aV:
	m.G0 = cq + 48
	zW = *(*int64)(unsafe.Add(a, uint32(b)+464))
	if zW != 1 {
		goto fi
	}
	qs = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = qv
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = qv
	zX = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = zX
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = qu
	zY = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = zY
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = qt
	zZ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = zZ
	*(*int64)(unsafe.Add(a, uint32(b)+492)) = qs
	z0 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = z0
	tY = *(*int32)(unsafe.Add(a, uint32(b)+496))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = tY
	k5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < k5 {
		goto h
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = k6
	if k6 != 0 {
		goto h
	}
	Fn2144(m, D)
	a = m.M
	goto h
fo:
	Fn8570(m, ed)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fm:
	Fn8566(m, cq+8)
	a = m.M
	goto fp
aW:
	if tZ != 0 {
		Fn12726(m, gy)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gM
	lq = 1
	c3 = gM
	c4 = lp
	c5 = gy
	goto aS
aX:
	lb = 72
	gE = gy
	gF = la + gD*lb
	lc = gD
	ld = c2 * lb
fq:
	base.MemoryCopy(m, b+464, gE, int32(72))
	le = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < le {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = le + 1
fr:
	Fn9690(m, b+392, q)
	a = m.M
	lf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < lf {
		goto aY
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = lg
	if lg != 0 {
		goto aY
	}
	Fn2144(m, q)
	a = m.M
aY:
	gG = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if gG == -1 {
		goto fs
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if gH != gG {
		goto aZ
	}
	ua = m.G0
	bF = ua - 16
	m.G0 = bF
	gI = 4
	lh = *(*int32)(unsafe.Add(a, uint32(W)))
	ub = *(*int32)(unsafe.Add(a, uint32(W)+4))
	li = lh << 1
	if uint32(gI) < uint32(li) {
		goto ft
	}
	gJ = gI
fu:
	Fn8635(m, bF+gI, lh, ub, gJ, 8, 16)
	a = m.M
	uc = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	if uc != 1 {
		goto fv
	}
	ud = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	ue = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	Fn8633(m, ud, ue)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fj:
	if c2 == 0 {
		gM = ef
		lp = aY
		goto aW
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	la = t9
	gD = ef
	goto aX
fw:
	t7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	t8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	la = t7
	gD = t8
	goto aX
fk:
	gA = 4
	k8 = *(*int32)(unsafe.Add(a, uint32(eg)))
	t2 = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	k9 = k8 << 1
	if uint32(gz) < uint32(k9) {
		goto fx
	}
	gB = gz
fy:
	if uint32(gB) < uint32(gA) {
		goto fz
	}
	gC = gB
fA:
	Fn8635(m, bE+gA, k8, t2, gC, 8, 72)
	a = m.M
	t3 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	if t3 != 1 {
		goto fB
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	t5 = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	Fn8633(m, t4, t5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fx:
	gB = k9
	goto fy
fz:
	gC = gA
	goto fA
fB:
	t6 = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	*(*int32)(unsafe.Add(a, uint32(eg))) = gC
	*(*int32)(unsafe.Add(a, uint32(eg)+4)) = t6
	m.G0 = bE + 16
	goto fw
fC:
	gM = ln
	lp = lk
	goto aW
a0:
	ei = 72
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = lj
	ll = b + 392
	gL = b + 464
	base.MemoryCopy(m, ll, gL, ei)
	lm = 1
	uh = *(*int32)(unsafe.Add(a, uint32(n)+60))
	ui = *(*int32)(unsafe.Add(a, uint32(n)+64))
	Fn10339(m, gL, an, ll, b9&lm, uh, ui)
	a = m.M
	base.MemoryCopy(m, gF, gL, ei)
	ln = lc + lm
	lo = ld + -72
	if lo != 0 {
		gE = gE + ei
		gF = gF + ei
		lc = ln
		ld = lo
		goto fq
	}
	goto fC
fs:
	eh = Fn12723(m, 48)
	a = m.M
	if eh == 0 {
		goto e2
	}
	z3 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(eh)+8)) = z3
	z4 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(eh))) = z4
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 3
	lj = 1
	lk = gG
	goto a0
aZ:
	ug = *(*int32)(unsafe.Add(a, uint32(b)+524))
	gK = ug + gH<<4
	z1 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(gK))) = z1
	z2 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(gK)+8)) = z2
	lj = gH + 1
	lk = gK
	goto a0
ft:
	gJ = li
	goto fu
fv:
	uf = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	*(*int32)(unsafe.Add(a, uint32(W))) = gJ
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = uf
	m.G0 = bF + 16
	goto aZ
fD:
	gW = lx
	c6 = ep
	c7 = em
	c8 = gR
	goto V
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ep
	lO = b + 392
	lP = b + 464
	lQ = 72
	base.MemoryCopy(m, lO, lP, lQ)
	Fn9357(m, u)
	a = m.M
	uy = 0
	Am = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = Am
	An = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = An
	Ao = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = Ao
	Ap = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = Ap
	Aq = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(u))) = Aq
	base.MemoryCopy(m, lP, lO, lQ)
	gS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	uz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if gS != uz {
		goto a2
	}
	eq = b + 52
	uA = m.G0
	bI = uA - 16
	m.G0 = bI
	gT = 4
	lR = *(*int32)(unsafe.Add(a, uint32(eq)))
	uB = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	lS = lR << 1
	if uint32(gT) < uint32(lS) {
		goto fE
	}
	gU = gT
fF:
	Fn8635(m, bI+gT, lR, uB, gU, 8, 72)
	a = m.M
	uC = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if uC != 1 {
		goto fG
	}
	uD = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	uE = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	Fn8633(m, uD, uE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fa:
	cr = Fn12723(m, 48)
	a = m.M
	if cr == 0 {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(cr)+12)) = lI
	*(*int32)(unsafe.Add(a, uint32(cr)+8)) = em
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = el
	lN = 1
	*(*int32)(unsafe.Add(a, uint32(cr))) = lN
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 3
	ep = lN
	gR = gN
	goto a1
e4:
	gW = R + 72
	c6 = ly
	c7 = lA
	c8 = gN
	goto V
fH:
	Fn8633(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e6:
	ek = Fn12722(m, 48)
	a = m.M
	if ek == 0 {
		goto fH
	}
	Ak = *(*int64)(unsafe.Add(a, uint32(bG)+8))
	*(*int64)(unsafe.Add(a, uint32(ek)+8)) = Ak
	Al = *(*int64)(unsafe.Add(a, uint32(bG)))
	*(*int64)(unsafe.Add(a, uint32(ek))) = Al
	*(*int32)(unsafe.Add(a, uint32(a0)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(a0)+60)) = ek
	*(*int32)(unsafe.Add(a, uint32(a0)+56)) = 3
	goto e8
aR:
	ux = *(*int32)(unsafe.Add(a, uint32(b)+524))
	eo = ux + en<<4
	*(*int32)(unsafe.Add(a, uint32(eo)+12)) = lI
	*(*int32)(unsafe.Add(a, uint32(eo)+8)) = em
	*(*int32)(unsafe.Add(a, uint32(eo)+4)) = el
	lM = 1
	*(*int32)(unsafe.Add(a, uint32(eo))) = lM
	ep = en + lM
	gR = en
	goto a1
fb:
	gQ = lL
	goto fc
fd:
	uw = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	*(*int32)(unsafe.Add(a, uint32(W))) = gQ
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = uw
	m.G0 = bH + 16
	goto aR
a2:
	gV = 72
	uG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	base.MemoryCopy(m, uG+gS*gV, b+464, gV)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gS + 1
	lT = lz + -72
	if lT != 0 {
		R = R + gV
		ly = ep
		lz = lT
		lA = em
		gN = gR
		goto e3
	}
	goto fD
fE:
	gU = lS
	goto fF
fG:
	uF = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	*(*int32)(unsafe.Add(a, uint32(eq))) = gU
	*(*int32)(unsafe.Add(a, uint32(eq)+4)) = uF
	m.G0 = bI + 16
	goto a2
eX:
	Fn9645(m, bJ)
	a = m.M
	goto v
eY:
	lX = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < lX {
		goto v
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = lY
	if lY != 0 {
		goto v
	}
	Fn2144(m, es)
	a = m.M
	goto v
a3:
	if uQ != 0 {
		Fn12726(m, mc)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = mo
	z = mp
	A = K
	B = L
	C = N
	goto b
a4:
	mh = 72
	g3 = mg + g2*mh
	g4 = mc
	mi = g2
	mj = c9 * mh
fI:
	mk = b + 464
	ev = 72
	base.MemoryCopy(m, mk, g4, ev)
	ml = b + 392
	mm = 1
	u1 = *(*int32)(unsafe.Add(a, uint32(n)+60))
	u2 = *(*int32)(unsafe.Add(a, uint32(n)+64))
	Fn10339(m, ml, an, mk, b9&mm, u1, u2)
	a = m.M
	base.MemoryCopy(m, g3, ml, ev)
	mn = mi + mm
	g5 = mj + -72
	if g5 != 0 {
		g3 = g3 + ev
		g4 = g4 + ev
		mi = mn
		mj = g5
		goto fI
	}
	mo = mn
	mp = g5
	goto a3
d3:
	if c9 == 0 {
		mo = et
		mp = J
		goto a3
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mg = u0
	g2 = et
	goto a4
fJ:
	uY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	mg = uY
	g2 = uZ
	goto a4
d4:
	gZ = 4
	me = *(*int32)(unsafe.Add(a, uint32(eu)))
	uT = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	mf = me << 1
	if uint32(gY) < uint32(mf) {
		goto fK
	}
	g0 = gY
fL:
	if uint32(g0) < uint32(gZ) {
		goto fM
	}
	g1 = g0
fN:
	Fn8635(m, bK+gZ, me, uT, g1, 8, 72)
	a = m.M
	uU = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if uU != 1 {
		goto fO
	}
	uV = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	uW = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	Fn8633(m, uV, uW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fK:
	g0 = mf
	goto fL
fM:
	g1 = gZ
	goto fN
fO:
	uX = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	*(*int32)(unsafe.Add(a, uint32(eu))) = g1
	*(*int32)(unsafe.Add(a, uint32(eu)+4)) = uX
	m.G0 = bK + 16
	goto fJ
d0:
	if t == 0 {
		goto a5
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if aF == 0 {
		goto fP
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(g6+84)))
	if u6&536870912 != 0 {
		goto fQ
	}
fP:
	if g6 == 20193232 {
		goto fR
	}
	u7 = Fn2627(m, g6, 20193232)
	a = m.M
	if u7 == 0 {
		goto a5
	}
fR:
	u8 = *(*int32)(unsafe.Add(a, _consts[49]))
	Fn4116(m, u8, 16792923)
	a = m.M
	g7 = -1
a6:
	if -1 < g7 {
		goto fS
	}
	ap = b + 472
	va = 0
	vb = *(*int32)(unsafe.Add(a, _consts[50]))
	mr = vb + 88
	ew = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = va
	if ew == 0 {
		goto fT
	}
	vc = *(*int32)(unsafe.Add(a, uint32(ew)+4))
	vd = *(*int32)(unsafe.Add(a, _consts[5]))
	if vd == 2 {
		goto fU
	}
	ve = 0
	vf = m.G0
	cv = vf - 16
	m.G0 = cv
	ms = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = ve
	mt = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = mt
	*(*int32)(unsafe.Add(a, uint32(cv)+8)) = ms
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = b + 607
	vg = *(*int32)(unsafe.Add(a, _consts[5]))
	if vg != 2 {
		goto fV
	}
	Fn4273(m, mt)
	a = m.M
	vh = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = ms
	vi = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if vi == vh {
		goto a7
	}
	Fn8563(m)
	a = m.M
a7:
	m.G0 = cv + 16
fU:
	vj = *(*int32)(unsafe.Add(a, _consts[6]))
	if vc == vj {
		goto fW
	}
	ex = b + 472
	mu = 0
	vk = m.G0
	mv = 48
	O = vk - mv
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+32)) = ew
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(O)+8)) = uint8(mu)
	*(*uint8)(unsafe.Add(a, uint32(O)+36)) = uint8(mu)
	vl = 1
	*(*uint8)(unsafe.Add(a, uint32(O)+47)) = uint8(vl)
	Fn11411(m, O+36, O+47)
	a = m.M
	AB = *(*int64)(unsafe.Add(a, uint32(O)+32))
	*(*int64)(unsafe.Add(a, uint32(ex)+24)) = AB
	AC = *(*int64)(unsafe.Add(a, uint32(O)+24))
	*(*int64)(unsafe.Add(a, uint32(ex)+16)) = AC
	AD = *(*int64)(unsafe.Add(a, uint32(O)+16))
	*(*int64)(unsafe.Add(a, uint32(ex)+8)) = AD
	AE = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(ex))) = AE
	m.G0 = O + mv
fX:
	qx = *(*int64)(unsafe.Add(a, uint32(ap)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(ap)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = qy
	qz = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = qA
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = qA
	AF = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = AF
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = qz
	AG = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = AG
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = qy
	AH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = AH
	*(*int64)(unsafe.Add(a, uint32(b)+492)) = qx
	AI = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = AI
	vm = *(*int32)(unsafe.Add(a, uint32(b)+496))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = vm
	vn = 0
	ez = *(*int32)(unsafe.Add(a, uint32(b+304)))
	vo = *(*int32)(unsafe.Add(a, _consts[0]))
	if vn < vo {
		goto fY
	}
	Fn8601(m, ez)
	a = m.M
fZ:
	goto r
fW:
	Fn8570(m, ew)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fS:
	vp = 0
	vq = *(*int32)(unsafe.Add(a, _consts[0]))
	if vp < vq {
		goto f0
	}
	Fn8601(m, aF)
	a = m.M
	z = J
	A = K
	B = L
	C = N
	goto b
fQ:
	u9 = Fn1825(m, t, aF, 1, 0)
	a = m.M
	g7 = u9
	goto a6
a5:
	Fn4147(m, 16960634, 4369)
	a = m.M
	g7 = -1
	goto a6
fT:
	ey = Fn12722(m, 8)
	a = m.M
	if ey != 0 {
		goto f1
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fV:
	Fn11406(m, cv+4)
	a = m.M
	goto a7
f1:
	*(*int32)(unsafe.Add(a, uint32(ey)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ey))) = 19765396
	mw = 0
	*(*uint8)(unsafe.Add(a, uint32(ap)+28)) = uint8(mw)
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = ey
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(mw)
	goto fX
fY:
	mx = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < mx {
		goto a8
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = my
	if my != 0 {
		goto a8
	}
	Fn2144(m, ez)
	a = m.M
a8:
	goto fZ
f0:
	mz = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < mz {
		z = J
		A = K
		B = L
		C = N
		goto b
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = mA
	if mA != 0 {
		z = J
		A = K
		B = L
		C = N
		goto b
	}
	Fn2144(m, aF)
	a = m.M
	z = J
	A = K
	B = L
	C = N
	goto b
c4:
	if 1073741823 < eA {
		aj = b
		ak = w
		al = t
		goto c
	}
	mJ = eA
	goto aB
aA:
	Fn2144(m, p)
	a = m.M
	Q = z
	S = A
	T = B
	U = C
	goto a
dY:
	if 1073741823 < eB {
		Q = z
		S = A
		T = B
		U = C
		goto a
	}
	mM = eB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = mM
	if mM != 0 {
		Q = z
		S = A
		T = B
		U = C
		goto a
	}
	goto aA
f2:
	Fn8594(m, 19779544, 81, 19576744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	if rl == 0 {
		goto f3
	}
	nG = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if uint32(nG) < 2 {
		goto f4
	}
	wE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	wF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	nH = wE
	nI = wF
f5:
	if nH != 0 {
		nJ = nI
		goto f6
	}
f3:
	nJ = n + 32
f6:
	Fn10342(m, b+224, nJ)
	a = m.M
	nK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < nK {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = nK + 1
f7:
	Br = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = Br
	Bs = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = Bs
	Bt = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = Bt
	Bu = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = Bu
	Bv = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(r))) = Bv
	hr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	wG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if hr != wG {
		goto a9
	}
	eR = b + 52
	wH = m.G0
	bS = wH - 16
	m.G0 = bS
	hs = 4
	nL = *(*int32)(unsafe.Add(a, uint32(eR)))
	wI = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	nM = nL << 1
	if uint32(hs) < uint32(nM) {
		goto f8
	}
	ht = hs
f9:
	Fn8635(m, bS+hs, nL, wI, ht, 8, 72)
	a = m.M
	wJ = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if wJ != 1 {
		goto ga
	}
	wK = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	wL = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	Fn8633(m, wK, wL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gb:
	wD = 0
	Bm = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Bm
	Bn = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Bn
	Bo = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Bo
	Bp = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Bp
	Bq = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Bq
	goto X
gc:
	wC = 0
	Bh = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Bh
	Bi = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Bi
	Bj = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Bj
	Bk = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Bk
	Bl = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Bl
	goto X
gd:
	wB = 0
	Bc = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Bc
	Bd = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Bd
	Be = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Be
	Bf = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Bf
	Bg = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Bg
	goto X
ba:
	nE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < nE {
		aj = b
		ak = w
		al = t
		goto c
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = nF
	if nF != 0 {
		aj = b
		ak = w
		al = t
		goto c
	}
	Fn2144(m, aa)
	a = m.M
	aj = b
	ak = w
	al = t
	goto c
ge:
	A7 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = A7
	A8 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = A8
	A9 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = A9
	Ba = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Ba
	Bb = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(d))) = Bb
	goto ba
gf:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gg:
	Fn8594(m, 19765812, 145, 19619776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gh:
	Fn8570(m, eH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gi:
	switch mW {
	case 0:
		goto gb
	case 1:
		goto gc
	default:
		goto f2
	case 3:
		goto gd
	}
gj:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	nC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < nC {
		Q = bP
		S = bQ
		T = bR
		U = aa
		goto a
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = nD
	if nD != 0 {
		Q = bP
		S = bQ
		T = bR
		U = aa
		goto a
	}
	Fn2144(m, aa)
	a = m.M
	Q = bP
	S = bQ
	T = bR
	U = aa
	goto a
gk:
	wh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	hf = *(*int32)(unsafe.Add(a, uint32(b)+120))
	db = *(*int32)(unsafe.Add(a, uint32(b)+124))
	wi = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(db) <= uint32(wi-eL) {
		goto gl
	}
	eM = b + 52
	wj = m.G0
	bN = wj - 16
	m.G0 = bN
	hg = db + eL
	if uint32(db) <= uint32(hg) {
		goto gm
	}
	nh = 0
	Fn8633(m, nh, nh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gn:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = aG
	vT = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	vU = int32(*(*uint8)(unsafe.Add(a, uint32(vT)+87)))
	if vU&32 != 0 {
		goto gp
	}
	m6 = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < m6 {
		goto gq
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = m6 + 1
gq:
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = aG
	vV = m.G0
	aq = vV - 32
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(aq))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = 19576592
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = b + 464
	qG = 32
	*(*int64)(unsafe.Add(a, uint32(aq)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(qG)%64) | base.I64_extend_i32_u(aq+8)
	*(*int64)(unsafe.Add(a, uint32(aq)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(qG)%64) | base.I64_extend_i32_u(aq)
	Fn8594(m, 16780435, aq+16, 19576760)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	vB = *(*int32)(unsafe.Add(a, uint32(n)+68))
	vC = *(*int32)(unsafe.Add(a, uint32(n)+60))
	vD = *(*int32)(unsafe.Add(a, uint32(n)+64))
	Fn10341(m, b+464, vB+8, vC, vD, b8)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(b)+468))
	mV = *(*int32)(unsafe.Add(a, uint32(b)+464))
	if mV == -1 {
		goto gr
	}
	AJ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = AJ
	AK = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = AK
	AL = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = AL
	AM = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = AM
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(d))) = mV
	aj = b
	ak = w
	al = t
	goto c
cW:
	vu = *(*int32)(unsafe.Add(a, uint32(n)+68))
	vv = 0
	eC = *(*int32)(unsafe.Add(a, _consts[26]))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[27])))
	if eD == vv {
		goto gs
	}
	vw = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[27]))) = vw
	vx = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[28]))) = vx + -1
	Fn2197(m, eD)
	a = m.M
	a2 = eD
gt:
	mO = 0
	mP = *(*int32)(unsafe.Add(a, _consts[26]))
	mQ = *(*int32)(unsafe.Add(a, uint32(mP+3836)))
	mR = mQ + 4
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	g9 = a2 + -8
	*(*int32)(unsafe.Add(a, uint32(mS))) = g9
	mT = a2 + -4
	vy = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mS | vy&3
	*(*int32)(unsafe.Add(a, uint32(a2+28))) = mO
	*(*int32)(unsafe.Add(a, uint32(a2+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(a2+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(a2+8))) = mO
	mU = mP + 3824
	vz = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = vz + 1
	*(*int32)(unsafe.Add(a, uint32(g9))) = mQ
	*(*int32)(unsafe.Add(a, uint32(mR))) = g9
	aa = a2
gu:
	if aa == 0 {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aa
	Fn10267(m, b+112, vu+8, b+304, b8)
	a = m.M
	vA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	switch vA + 1 {
	case 0:
		goto gn
	case 1:
		goto gk
	default:
		goto ge
	}
gs:
	mN = Fn4220(m, 20190240)
	a = m.M
	if mN != 0 {
		a2 = mN
		goto gt
	}
	Fn1777(m, 20193444)
	a = m.M
	aa = 0
	goto gu
gr:
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(n)+72)))
	if bL == 0 {
		goto gi
	}
	if uint32(mW) < 2 {
		goto gv
	}
	da = b + 464
	cw = *(*int32)(unsafe.Add(a, uint32(n)+56))
	vE = m.G0
	cx = vE - 48
	m.G0 = cx
	mX = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < mX {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = mX + 1
gw:
	vF = Fn1807(m, t, cw, bL)
	a = m.M
	if -1 < vF {
		qB = 0
		goto gx
	}
	eE = Fn4125(m)
	a = m.M
	if eE == 0 {
		goto gy
	}
	vG = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	vH = *(*int32)(unsafe.Add(a, _consts[5]))
	if vH == 2 {
		goto gz
	}
	Fn8564(m, cx+47)
	a = m.M
gz:
	vI = *(*int32)(unsafe.Add(a, _consts[6]))
	if vG == vI {
		goto gA
	}
	Fn8565(m, cx+8, eE)
	a = m.M
gB:
	eF = cx + 8
	AN = *(*int64)(unsafe.Add(a, uint32(eF)+24))
	*(*int64)(unsafe.Add(a, uint32(da)+32)) = AN
	AO = *(*int64)(unsafe.Add(a, uint32(eF)+16))
	*(*int64)(unsafe.Add(a, uint32(da)+24)) = AO
	AP = *(*int64)(unsafe.Add(a, uint32(eF)+8))
	*(*int64)(unsafe.Add(a, uint32(da)+16)) = AP
	AQ = *(*int64)(unsafe.Add(a, uint32(eF)))
	*(*int64)(unsafe.Add(a, uint32(da)+8)) = AQ
	qB = 1
gx:
	*(*int64)(unsafe.Add(a, uint32(da))) = qB
	mY = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < mY {
		goto bb
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = mZ
	if mZ != 0 {
		goto bb
	}
	Fn2144(m, bL)
	a = m.M
bb:
	m0 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < m0 {
		goto bc
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = m1
	if m1 != 0 {
		goto bc
	}
	Fn2144(m, cw)
	a = m.M
bc:
	m.G0 = cx + 48
	vJ = *(*int32)(unsafe.Add(a, uint32(b)+464))
	if vJ == 0 {
		Q = Y
		S = I
		T = Z
		U = aX
		goto a
	}
	qC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = qF
	m2 = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = m2
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = qF
	AR = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = AR
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = qE
	AS = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = AS
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = qD
	AT = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = AT
	*(*int64)(unsafe.Add(a, uint32(b)+492)) = qC
	AU = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = AU
	vK = *(*int32)(unsafe.Add(a, uint32(b)+496))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = vK
	pr = m2
	ps = b
	pt = w
	pu = t
	goto ao
gv:
	ha = *(*int32)(unsafe.Add(a, uint32(b)+244))
	vL = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if ha != vL {
		goto bd
	}
	eG = b + 236
	vM = m.G0
	bM = vM - 16
	m.G0 = bM
	hb = 4
	m3 = *(*int32)(unsafe.Add(a, uint32(eG)))
	vN = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	m4 = m3 << 1
	if uint32(hb) < uint32(m4) {
		goto gC
	}
	hc = hb
gD:
	m5 = 4
	Fn11412(m, bM+hb, m3, vN, hc, m5, m5)
	a = m.M
	vO = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if vO != 1 {
		goto gE
	}
	vP = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	vQ = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	Fn8633(m, vP, vQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gA:
	Fn8570(m, eE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gy:
	Fn8566(m, cx+8)
	a = m.M
	goto gB
bd:
	vS = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(vS+ha<<2))) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ha + 1
	Q = Y
	S = I
	T = Z
	U = aX
	goto a
gC:
	hc = m4
	goto gD
gE:
	vR = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	*(*int32)(unsafe.Add(a, uint32(eG))) = hc
	*(*int32)(unsafe.Add(a, uint32(eG)+4)) = vR
	m.G0 = bM + 16
	goto bd
gp:
	if t == 0 {
		goto be
	}
	hd = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if aG == 0 {
		goto gF
	}
	vW = *(*int32)(unsafe.Add(a, uint32(hd+84)))
	if vW&536870912 != 0 {
		goto gG
	}
gF:
	if hd == 20193232 {
		goto gH
	}
	vX = Fn2627(m, hd, 20193232)
	a = m.M
	if vX == 0 {
		goto be
	}
gH:
	vY = *(*int32)(unsafe.Add(a, _consts[49]))
	Fn4116(m, vY, 16792923)
	a = m.M
	he = -1
bf:
	if -1 < he {
		goto gI
	}
	v0 = 0
	v1 = *(*int32)(unsafe.Add(a, _consts[50]))
	m7 = v1 + 88
	eH = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = v0
	if eH == 0 {
		goto gJ
	}
	v2 = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	v3 = *(*int32)(unsafe.Add(a, _consts[5]))
	if v3 == 2 {
		goto gK
	}
	v4 = 0
	v5 = m.G0
	cy = v5 - 16
	m.G0 = cy
	m8 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = v4
	m9 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cy)+12)) = m9
	*(*int32)(unsafe.Add(a, uint32(cy)+8)) = m8
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = b + 607
	v6 = *(*int32)(unsafe.Add(a, _consts[5]))
	if v6 != 2 {
		goto gL
	}
	Fn4273(m, m9)
	a = m.M
	v7 = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = m8
	v8 = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if v8 == v7 {
		goto bg
	}
	Fn8563(m)
	a = m.M
bg:
	m.G0 = cy + 16
gK:
	v9 = *(*int32)(unsafe.Add(a, _consts[6]))
	if v2 == v9 {
		goto gh
	}
	eI = b + 568
	na = 0
	wa = m.G0
	nb = 48
	P = wa - nb
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+32)) = eH
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(P)+8)) = uint8(na)
	*(*uint8)(unsafe.Add(a, uint32(P)+36)) = uint8(na)
	wb = 1
	*(*uint8)(unsafe.Add(a, uint32(P)+47)) = uint8(wb)
	Fn11411(m, P+36, P+47)
	a = m.M
	AV = *(*int64)(unsafe.Add(a, uint32(P)+32))
	*(*int64)(unsafe.Add(a, uint32(eI)+24)) = AV
	AW = *(*int64)(unsafe.Add(a, uint32(P)+24))
	*(*int64)(unsafe.Add(a, uint32(eI)+16)) = AW
	AX = *(*int64)(unsafe.Add(a, uint32(P)+16))
	*(*int64)(unsafe.Add(a, uint32(eI)+8)) = AX
	AY = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(eI))) = AY
	m.G0 = P + nb
gM:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	AZ = *(*int64)(unsafe.Add(a, uint32(dw)))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = AZ
	A0 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = A0
	A1 = *(*int64)(unsafe.Add(a, uint32(dw)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = A1
	A2 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = A2
	A3 = *(*int64)(unsafe.Add(a, uint32(dw)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = A3
	A4 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = A4
	A5 = *(*int64)(unsafe.Add(a, uint32(dw)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+492)) = A5
	A6 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = A6
	wc = *(*int32)(unsafe.Add(a, uint32(b)+496))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = wc
	wd = 0
	eK = *(*int32)(unsafe.Add(a, uint32(b+392)))
	we = *(*int32)(unsafe.Add(a, _consts[0]))
	if wd < we {
		goto gN
	}
	Fn8601(m, eK)
	a = m.M
gO:
	goto ba
gI:
	wf = 0
	wg = *(*int32)(unsafe.Add(a, _consts[0]))
	if wf < wg {
		goto gP
	}
	Fn8601(m, aG)
	a = m.M
	bP = Y
	bQ = I
	bR = Z
	goto k
gG:
	vZ = Fn1825(m, t, aG, 1, 0)
	a = m.M
	he = vZ
	goto bf
be:
	Fn4147(m, 16960634, 4369)
	a = m.M
	he = -1
	goto bf
gJ:
	cz = b + 568
	eJ = Fn12722(m, 8)
	a = m.M
	if eJ != 0 {
		goto gQ
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gL:
	Fn11406(m, cy+4)
	a = m.M
	goto bg
gQ:
	*(*int32)(unsafe.Add(a, uint32(eJ)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(eJ))) = 19765396
	nc = 0
	*(*uint8)(unsafe.Add(a, uint32(cz)+28)) = uint8(nc)
	*(*int32)(unsafe.Add(a, uint32(cz)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(cz)+20)) = eJ
	*(*int32)(unsafe.Add(a, uint32(cz)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(cz)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(cz))) = uint8(nc)
	goto gM
gN:
	nd = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < nd {
		goto bh
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = ne
	if ne != 0 {
		goto bh
	}
	Fn2144(m, eK)
	a = m.M
bh:
	goto gO
gP:
	nf = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < nf {
		bP = Y
		bQ = I
		bR = Z
		goto k
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ng
	if ng != 0 {
		bP = Y
		bQ = I
		bR = Z
		goto k
	}
	Fn2144(m, aG)
	a = m.M
	bP = Y
	bQ = I
	bR = Z
	goto k
bi:
	if wh != 0 {
		Fn12726(m, hf)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hq
	bP = hq
	bQ = nB
	bR = hf
	goto k
bj:
	nl = 72
	hl = nk + hk*nl
	hm = hf
	nm = hk
	nn = db * nl
	no = I
gR:
	base.MemoryCopy(m, b+464, hm, int32(72))
	ws = 0
	wt = *(*int32)(unsafe.Add(a, _consts[0]))
	if wt <= ws {
		goto gg
	}
	eN = *(*int32)(unsafe.Add(a, uint32(n)+56))
	np = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < np {
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(eN))) = np + 1
gS:
	nq = *(*int32)(unsafe.Add(a, uint32(n)+64))
	nr = *(*int32)(unsafe.Add(a, uint32(n)+60))
	ns = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if ns == -1 {
		goto gT
	}
	eO = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if eO != ns {
		goto bk
	}
	wu = m.G0
	bO = wu - 16
	m.G0 = bO
	hn = 4
	nt = *(*int32)(unsafe.Add(a, uint32(W)))
	wv = *(*int32)(unsafe.Add(a, uint32(W)+4))
	nu = nt << 1
	if uint32(hn) < uint32(nu) {
		goto gU
	}
	ho = hn
gV:
	Fn8635(m, bO+hn, nt, wv, ho, 8, 16)
	a = m.M
	ww = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	if ww != 1 {
		goto gW
	}
	wx = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	wy = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	Fn8633(m, wx, wy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gl:
	if db == 0 {
		hq = eL
		nB = I
		goto bi
	}
	wr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nk = wr
	hk = eL
	goto bj
gX:
	wp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	nk = wp
	hk = wq
	goto bj
gm:
	hh = 4
	ni = *(*int32)(unsafe.Add(a, uint32(eM)))
	wk = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	nj = ni << 1
	if uint32(hg) < uint32(nj) {
		goto gY
	}
	hi = hg
gZ:
	if uint32(hi) < uint32(hh) {
		goto g0
	}
	hj = hi
g1:
	Fn8635(m, bN+hh, ni, wk, hj, 8, 72)
	a = m.M
	wl = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if wl != 1 {
		goto g2
	}
	wm = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	wn = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	Fn8633(m, wm, wn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gY:
	hi = nj
	goto gZ
g0:
	hj = hh
	goto g1
g2:
	wo = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	*(*int32)(unsafe.Add(a, uint32(eM))) = hj
	*(*int32)(unsafe.Add(a, uint32(eM)+4)) = wo
	m.G0 = bN + 16
	goto gX
g3:
	hq = nz
	nB = hp
	goto bi
bl:
	eQ = 72
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = nx
	ny = b + 392
	base.MemoryCopy(m, ny, b+464, eQ)
	base.MemoryCopy(m, hl, ny, eQ)
	nz = nm + 1
	nA = nn + -72
	if nA != 0 {
		hl = hl + eQ
		hm = hm + eQ
		nm = nz
		nn = nA
		no = hp
		goto gR
	}
	goto g3
gT:
	cA = Fn12723(m, 48)
	a = m.M
	if cA == 0 {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = nq
	*(*int32)(unsafe.Add(a, uint32(cA)+8)) = nr
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = eN
	nw = 1
	*(*int32)(unsafe.Add(a, uint32(cA))) = nw
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 3
	nx = nw
	hp = no
	goto bl
bk:
	wA = *(*int32)(unsafe.Add(a, uint32(b)+524))
	eP = wA + eO<<4
	*(*int32)(unsafe.Add(a, uint32(eP)+12)) = nq
	*(*int32)(unsafe.Add(a, uint32(eP)+8)) = nr
	*(*int32)(unsafe.Add(a, uint32(eP)+4)) = eN
	nv = 1
	*(*int32)(unsafe.Add(a, uint32(eP))) = nv
	nx = eO + nv
	hp = eO
	goto bl
gU:
	ho = nu
	goto gV
gW:
	wz = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	*(*int32)(unsafe.Add(a, uint32(W))) = ho
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = wz
	m.G0 = bO + 16
	goto bk
f4:
	nH = nG
	nI = n + 4
	goto f5
a9:
	wN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ar = wN + hr*72
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(ar))) = -1
	Bw = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = Bw
	Bx = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(ar)+56)) = Bx
	wO = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(ar)+64)) = wO
	By = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(ar)+16)) = By
	Bz = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(ar)+24)) = Bz
	BA = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(ar)+32)) = BA
	BB = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(ar)+40)) = BB
	BC = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(ar)+48)) = BC
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hr + 1
	Q = Y
	S = I
	T = Z
	U = aX
	goto a
f8:
	ht = nM
	goto f9
ga:
	wM = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	*(*int32)(unsafe.Add(a, uint32(eR))) = ht
	*(*int32)(unsafe.Add(a, uint32(eR)+4)) = wM
	m.G0 = bS + 16
	goto a9
bm:
	x8 = m.G0
	az = x8 - 32
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(az))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = c + 607
	qQ = 32
	*(*int64)(unsafe.Add(a, uint32(az)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(qQ)%64) | base.I64_extend_i32_u(az+8)
	*(*int64)(unsafe.Add(a, uint32(az)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(qQ)%64) | base.I64_extend_i32_u(az)
	Fn8594(m, 16780435, az+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	xO = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if xO == 0 {
		goto g4
	}
	xP = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = xP
	CQ = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = CQ
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	oY = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < oY {
		goto bn
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = oZ
	if oZ != 0 {
		goto bn
	}
	Fn2144(m, a3)
	a = m.M
bn:
	o0 = *(*int32)(unsafe.Add(a, uint32(c)+240))
	o1 = *(*int32)(unsafe.Add(a, uint32(c)+244))
	if o1 == 0 {
		goto g5
	}
	hW = o0
	o2 = o1
g6:
	ff = *(*int32)(unsafe.Add(a, uint32(hW)))
	xQ = 0
	xR = *(*int32)(unsafe.Add(a, _consts[0]))
	if xQ < xR {
		goto g7
	}
	Fn8601(m, ff)
	a = m.M
Y:
	o5 = o2 + -1
	if o5 != 0 {
		hW = hW + 4
		o2 = o5
		goto g6
	}
g5:
	xS = *(*int32)(unsafe.Add(a, uint32(c)+236))
	if xS != 0 {
		Fn12726(m, o0)
		a = m.M
	}
g8:
	pp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < pp {
		cG = c
		goto f
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = pq
	if pq != 0 {
		cG = c
		goto f
	}
	pW = c
	pX = ab
	goto ac
g9:
	xM = m.G0
	a6 = xM - 32
	m.G0 = a6
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = 19590536
	xN = 1
	*(*uint16)(unsafe.Add(a, uint32(a6)+28)) = uint16(xN)
	*(*int32)(unsafe.Add(a, uint32(a6)+24)) = 19590576
	*(*int32)(unsafe.Add(a, uint32(a6)+20)) = a6 + 12
	Fn11145(m, a6+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	hv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = hv
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = hv
	wS = Fn1785(m, nT, nS, c+392, c+464, hv)
	a = m.M
	if wS == 0 {
		goto ha
	}
	wT = *(*int32)(unsafe.Add(a, uint32(c)+300))
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = wT + -1
	aH = *(*int32)(unsafe.Add(a, uint32(c)+392))
	nV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < nV {
		goto hb
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = nV + 1
hb:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+464))
	nW = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < nW {
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = nW + 1
hc:
	dc = c + 464
	wU = m.G0
	y = wU - 48
	m.G0 = y
	wV = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	wW = int32(*(*uint8)(unsafe.Add(a, uint32(wV)+87)))
	if wW&16 != 0 {
		goto hd
	}
	dd = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741824 <= dd {
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = dd + 1
	if dd == 1073741823 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = dd
	if dd != 0 {
		goto Z
	}
	Fn2144(m, 20225472)
	a = m.M
Z:
	ah = Fn12722(m, 72)
	a = m.M
	if ah == 0 {
		goto he
	}
	de = *(*int32)(unsafe.Add(a, uint32(aH)))
	if de < 1073741824 {
		goto hf
	}
	wX = 0
	BJ = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = BJ
	BK = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = BK
	BL = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = BL
	BM = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = BM
	BN = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = BN
aa:
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aH
	nX = -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = nX
	BT = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = BT
	BU = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = BU
	BV = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = BV
	BW = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(ah)+32)) = BW
	BX = *(*int64)(unsafe.Add(a, uint32(y)+32))
	*(*int64)(unsafe.Add(a, uint32(ah)+40)) = BX
	BY = *(*int64)(unsafe.Add(a, uint32(y)+40))
	*(*int64)(unsafe.Add(a, uint32(ah)+48)) = BY
	*(*int32)(unsafe.Add(a, uint32(ah)+56)) = nX
	*(*int32)(unsafe.Add(a, uint32(dc)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(dc)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(dc))) = 4294967296
hg:
	m.G0 = y + 48
	o = *(*int32)(unsafe.Add(a, uint32(c)+472))
	V = *(*int32)(unsafe.Add(a, uint32(c)+468))
	eS = *(*int32)(unsafe.Add(a, uint32(c)+464))
	if eS == -1 {
		goto hh
	}
	BZ = *(*int64)(unsafe.Add(a, uint32(c)+484))
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = BZ
	B0 = *(*int64)(unsafe.Add(a, uint32(c)+492))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = B0
	wZ = *(*int32)(unsafe.Add(a, uint32(c)+500))
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = wZ
	hw = *(*int32)(unsafe.Add(a, uint32(c)+480))
	hx = *(*int32)(unsafe.Add(a, uint32(c)+476))
	nY = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < nY {
		at = o
		au = eS
		av = hw
		aw = hx
		ax = V
		goto d
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = nZ
	if nZ == 0 {
		e2 = o
		e3 = eS
		e4 = hw
		e5 = bU
		e6 = hx
		e7 = V
		goto w
	}
	at = o
	au = eS
	av = hw
	aw = hx
	ax = V
d:
	hK = *(*int32)(unsafe.Add(a, uint32(c)+288))
	os = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < os {
		goto bo
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(hK))) = ot
	if ot != 0 {
		goto bo
	}
	Fn2144(m, hK)
	a = m.M
bo:
	hL = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if hL == 0 {
		hN = at
		hO = au
		hP = av
		hQ = aw
		hR = ax
		goto bp
	}
	ou = hL << 3
	if ou+hL == -17 {
		hN = at
		hO = au
		hP = av
		hQ = aw
		hR = ax
		goto bp
	}
	ov = at
	hM = au
	ow = av
	ox = ou
	oy = aw
	oz = ax
hi:
	xv = *(*int32)(unsafe.Add(a, uint32(c)+112))
	Fn12726(m, xv-ox+-8)
	a = m.M
	if hM == -1 {
		goto q
	}
	hN = ov
	hO = hM
	hP = ow
	hQ = oy
	hR = oz
bp:
	xw = *(*int32)(unsafe.Add(a, uint32(c)+336))
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = xw
	CO = *(*int64)(unsafe.Add(a, uint32(c)+328))
	*(*int64)(unsafe.Add(a, uint32(s)+28)) = CO
	CP = *(*int64)(unsafe.Add(a, uint32(c)+320))
	*(*int64)(unsafe.Add(a, uint32(s)+20)) = CP
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = hP
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = hQ
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = hN
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = hR
	*(*int32)(unsafe.Add(a, uint32(s))) = hO
	hS = c + 52
	oA = *(*int32)(unsafe.Add(a, uint32(hS)+4))
	oB = *(*int32)(unsafe.Add(a, uint32(hS)+8))
	if oB == 0 {
		goto hj
	}
	oC = oB
	bX = oA
hk:
	Fn9357(m, bX+16)
	a = m.M
	oD = bX + 56
	xx = *(*int32)(unsafe.Add(a, uint32(oD)))
	if xx == -1 {
		goto hl
	}
	Fn9358(m, oD)
	a = m.M
hl:
	xy = *(*int32)(unsafe.Add(a, uint32(bX)))
	if xy != -1 {
		goto hm
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bX+4)))
	xz = 0
	xA = *(*int32)(unsafe.Add(a, _consts[0]))
	if xz < xA {
		goto hn
	}
	Fn8601(m, e8)
	a = m.M
x:
	oG = oC + -1
	if oG != 0 {
		oC = oG
		bX = bX + 72
		goto hk
	}
hj:
	xB = *(*int32)(unsafe.Add(a, uint32(hS)))
	if xB == 0 {
		goto ho
	}
	Fn12725(m, oA)
	a = m.M
ho:
	ia = 1
	fn = c
	fo = ab
	dl = a3
	goto K
e:
	xK = *(*int32)(unsafe.Add(a, uint32(c)+296))
	oX = *(*int32)(unsafe.Add(a, uint32(c)+288))
	xL = *(*int32)(unsafe.Add(a, uint32(oX)+8))
	if xK == xL {
		nT = oX
		nU = bZ
		goto cS
	}
	goto g9
ab:
	Fn2144(m, o)
	a = m.M
	bZ = hV
	goto e
bq:
	oR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < oR {
		goto br
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = oS
	if oS != 0 {
		goto br
	}
	Fn2144(m, o)
	a = m.M
br:
	fe = *(*int32)(unsafe.Add(a, uint32(x)))
	if a5 != 0 {
		goto hp
	}
	if 1073741823 < fe {
		goto y
	}
	oT = fe + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = oT
	if oT == 0 {
		goto bs
	}
y:
	oV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < oV {
		bZ = fd
		goto e
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = oW
	if oW != 0 {
		bZ = fd
		goto e
	}
	hV = fd
	goto ab
z:
	fb = *(*int32)(unsafe.Add(a, uint32(x)))
	if a5 != 0 {
		goto hq
	}
	if 1073741823 < fb {
		goto A
	}
	oN = fb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = oN
	if oN == 0 {
		goto bt
	}
A:
	fc = *(*int32)(unsafe.Add(a, uint32(o)))
	if V != 0 {
		goto hr
	}
	if 1073741823 < fc {
		bZ = V
		goto e
	}
	oP = fc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = oP
	if oP == 0 {
		hV = V
		goto ab
	}
	bZ = V
	goto e
bu:
	xC = *(*int32)(unsafe.Add(a, uint32(c)+56))
	hT = 72
	base.MemoryCopy(m, xC+hH*hT, c+392, hT)
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hH + 1
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = n5
	e9 = c + 304
	oH = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	hU = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	xD = base.I32_div_u_s(oH-hU, hT)
	if oH == hU {
		goto hs
	}
	bY = hU
	oI = xD
ht:
	Fn9357(m, bY+16)
	a = m.M
	oJ = bY + 56
	xE = *(*int32)(unsafe.Add(a, uint32(oJ)))
	if xE == -1 {
		goto hu
	}
	Fn9358(m, oJ)
	a = m.M
hu:
	xF = *(*int32)(unsafe.Add(a, uint32(bY)))
	if xF != -1 {
		goto hv
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bY+4)))
	xG = 0
	xH = *(*int32)(unsafe.Add(a, _consts[0]))
	if xG < xH {
		goto hw
	}
	Fn8601(m, fa)
	a = m.M
B:
	oM = oI + -1
	if oM != 0 {
		bY = bY + 72
		oI = oM
		goto ht
	}
hs:
	xI = *(*int32)(unsafe.Add(a, uint32(e9)+8))
	if xI == 0 {
		goto hx
	}
	xJ = *(*int32)(unsafe.Add(a, uint32(e9)))
	Fn12725(m, xJ)
	a = m.M
hx:
	goto z
hy:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hz:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hA:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn2144(m, e5)
	a = m.M
	at = e2
	au = e3
	av = e4
	aw = e6
	ax = e7
	goto d
hB:
	or = eT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = or
	if or != 0 {
		at = x
		au = cB
		av = df
		aw = dg
		ax = a5
		goto d
	}
	e2 = x
	e3 = cB
	e4 = df
	e5 = o
	e6 = dg
	e7 = a5
	goto w
hC:
	if V != 1 {
		goto hD
	}
	v = Fn12723(m, 72)
	a = m.M
	if v == 0 {
		goto hA
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < n2 {
		n3 = bU
		goto hE
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = n2 + 1
	w1 = *(*int32)(unsafe.Add(a, uint32(v)+68))
	n3 = w1
hE:
	w2 = 0
	B3 = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(as))) = B3
	B4 = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = B4
	B5 = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(as)+16)) = B5
	B6 = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(as)+24)) = B6
	B7 = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(as)+32)) = B7
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = o
	n4 = -1
	*(*int32)(unsafe.Add(a, uint32(v))) = n4
	B8 = *(*int64)(unsafe.Add(a, uint32(c)+464))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = B8
	B9 = *(*int64)(unsafe.Add(a, uint32(c)+472))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = B9
	Ca = *(*int64)(unsafe.Add(a, uint32(c)+480))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = Ca
	Cb = *(*int64)(unsafe.Add(a, uint32(c)+488))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = Cb
	Cc = *(*int64)(unsafe.Add(a, uint32(c)+496))
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = Cc
	Cd = *(*int64)(unsafe.Add(a, uint32(c)+504))
	*(*int64)(unsafe.Add(a, uint32(v)+48)) = Cd
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = n4
	n5 = v + 72
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = n5
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = v
	Ce = *(*int64)(unsafe.Add(a, uint32(v)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+440)) = Ce
	Cf = *(*int64)(unsafe.Add(a, uint32(v)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+432)) = Cf
	Cg = *(*int64)(unsafe.Add(a, uint32(v)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = Cg
	Ch = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = Ch
	Ci = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = Ci
	Cj = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+400)) = Cj
	Ck = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = Ck
	n6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < n6 {
		goto hF
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = n6 + 1
hF:
	Fn8725(m, c+344, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+356)) = 4294967296
	w3 = *(*int32)(unsafe.Add(a, uint32(c)+344))
	if w3 == -1 {
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = c + 344
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = base.I64_extend_i32_u(int32(4644))<<(uint(qH)%64) | base.I64_extend_i32_u(c+384)
	w4 = Fn8682(m, c+356, 19618064, 16780778, c+368)
	a = m.M
	if w4 == 0 {
		goto bv
	}
	goto bm
ha:
	hy = *(*int32)(unsafe.Add(a, uint32(c)+288))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < hz {
		hA = hz
		goto bw
	}
	eU = hz + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = eU
	if eU != 0 {
		hA = eU
		goto bw
	}
	Fn2144(m, hy)
	a = m.M
	hA = eU
bw:
	hB = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if hB == 0 {
		goto q
	}
	n1 = hB << 3
	if n1+hB == -17 {
		goto q
	}
	ov = hA
	hM = -1
	ow = bT
	ox = n1
	oy = nS
	oz = nU
	goto hi
he:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hd:
	*(*int32)(unsafe.Add(a, uint32(dc)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(dc))) = 4294967295
	goto hg
hf:
	*(*int32)(unsafe.Add(a, uint32(aH))) = de + 1
	wY = 0
	BO = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = BO
	BP = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = BP
	BQ = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = BQ
	BR = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = BR
	BS = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = BS
	if de == 1073741823 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = de
	if de != 0 {
		goto aa
	}
	Fn2144(m, aH)
	a = m.M
	goto aa
hh:
	Fn10251(m, c+464, bU)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)+472))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+468))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+464))
	if cB == -1 {
		goto hC
	}
	B1 = *(*int64)(unsafe.Add(a, uint32(c)+484))
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = B1
	B2 = *(*int64)(unsafe.Add(a, uint32(c)+492))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = B2
	w0 = *(*int32)(unsafe.Add(a, uint32(c)+500))
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = w0
	df = *(*int32)(unsafe.Add(a, uint32(c)+480))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+476))
	eT = *(*int32)(unsafe.Add(a, uint32(o)))
	if V != 0 {
		goto hH
	}
	if 1073741823 < eT {
		goto bx
	}
	n0 = eT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = n0
	if n0 == 0 {
		e2 = x
		e3 = cB
		e4 = df
		e5 = o
		e6 = dg
		e7 = a5
		goto w
	}
	at = x
	au = cB
	av = df
	aw = dg
	ax = a5
	goto d
bx:
	at = x
	au = cB
	av = df
	aw = dg
	ax = a5
	goto d
hH:
	if eT <= 1073741823 {
		goto hB
	}
	goto bx
bv:
	xk = *(*int32)(unsafe.Add(a, uint32(c)+364))
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = xk
	CA = *(*int64)(unsafe.Add(a, uint32(c)+356))
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = CA
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+348))
	xl = *(*int32)(unsafe.Add(a, uint32(c)+344))
	switch xl + 1 {
	case 0:
		goto hI
	case 1:
		goto C
	default:
	}
	Fn12726(m, e0)
	a = m.M
C:
	on = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < on {
		goto by
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = oo
	if oo != 0 {
		goto by
	}
	Fn2144(m, o)
	a = m.M
by:
	di = Fn12723(m, 48)
	a = m.M
	if di == 0 {
		goto hy
	}
	xm = 0
	*(*int32)(unsafe.Add(a, uint32(di))) = xm
	CB = *(*int64)(unsafe.Add(a, uint32(c)+368))
	*(*int64)(unsafe.Add(a, uint32(di)+4)) = CB
	xn = *(*int32)(unsafe.Add(a, uint32(c)+376))
	*(*int32)(unsafe.Add(a, uint32(di)+12)) = xn
	CC = *(*int64)(unsafe.Add(a, uint32(c)+392))
	*(*int64)(unsafe.Add(a, uint32(c)+464)) = CC
	CD = *(*int64)(unsafe.Add(a, uint32(c)+400))
	*(*int64)(unsafe.Add(a, uint32(c)+472)) = CD
	CE = *(*int64)(unsafe.Add(a, uint32(c)+408))
	*(*int64)(unsafe.Add(a, uint32(c)+480)) = CE
	CF = *(*int64)(unsafe.Add(a, uint32(c)+416))
	*(*int64)(unsafe.Add(a, uint32(c)+488)) = CF
	CG = *(*int64)(unsafe.Add(a, uint32(c)+424))
	*(*int64)(unsafe.Add(a, uint32(c)+496)) = CG
	CH = *(*int64)(unsafe.Add(a, uint32(c)+432))
	*(*int64)(unsafe.Add(a, uint32(c)+504)) = CH
	CI = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = CI
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = n3
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+524)) = di
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = 3
	Fn9357(m, bT)
	a = m.M
	CJ = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(bT)+32)) = CJ
	CK = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(bT)+24)) = CK
	CL = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(bT)+16)) = CL
	CM = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(bT)+8)) = CM
	CN = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(bT))) = CN
	base.MemoryCopy(m, c+392, c+464, int32(72))
	hH = *(*int32)(unsafe.Add(a, uint32(c)+60))
	xo = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if hH != xo {
		goto bu
	}
	e1 = c + 52
	xp = m.G0
	bW = xp - 16
	m.G0 = bW
	hI = 4
	op = *(*int32)(unsafe.Add(a, uint32(e1)))
	xq = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	oq = op << 1
	if uint32(hI) < uint32(oq) {
		goto hJ
	}
	hJ = hI
hK:
	Fn8635(m, bW+hI, op, xq, hJ, 8, 72)
	a = m.M
	xr = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	if xr != 1 {
		goto hL
	}
	xs = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	xt = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	Fn8633(m, xs, xt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hG:
	xg = *(*int32)(unsafe.Add(a, uint32(c)+348))
	Fn8802(m, c+368, xg)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = base.I64_extend_i32_u(int32(4645))<<(uint(qH)%64) | base.I64_extend_i32_u(c+368)
	xh = Fn8682(m, c+356, 19618064, 16780778, c+384)
	a = m.M
	xi = *(*int32)(unsafe.Add(a, uint32(c)+368))
	if !(xi < 1) {
		xj = *(*int32)(unsafe.Add(a, uint32(c)+372))
		Fn12726(m, xj)
		a = m.M
	}
	if xh != 0 {
		goto bm
	}
	goto bv
hD:
	n7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < n7 {
		goto hM
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = n7 + 1
hM:
	Fn9641(m, c+464, o)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(c)+472))
	eW = *(*int32)(unsafe.Add(a, uint32(c)+468))
	eX = *(*int32)(unsafe.Add(a, uint32(c)+464))
	if eX == -1 {
		goto hN
	}
	Cl = *(*int64)(unsafe.Add(a, uint32(c)+484))
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = Cl
	Cm = *(*int64)(unsafe.Add(a, uint32(c)+492))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = Cm
	w5 = *(*int32)(unsafe.Add(a, uint32(c)+500))
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = w5
	hC = *(*int32)(unsafe.Add(a, uint32(c)+480))
	hD = *(*int32)(unsafe.Add(a, uint32(c)+476))
	n8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < n8 {
		goto bz
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = n9
	if n9 != 0 {
		goto bz
	}
	Fn2144(m, o)
	a = m.M
bz:
	eY = *(*int32)(unsafe.Add(a, uint32(x)))
	if a5 != 0 {
		goto hO
	}
	if 1073741823 < eY {
		goto D
	}
	oa = eY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = oa
	if oa == 0 {
		goto bA
	}
D:
	oj = *(*int32)(unsafe.Add(a, uint32(o)))
	if oj <= 1073741823 {
		goto hP
	}
	at = eV
	au = eX
	av = hC
	aw = hD
	ax = eW
	goto d
bA:
	Fn2144(m, x)
	a = m.M
	goto D
hO:
	if 1073741823 < eY {
		goto D
	}
	oi = eY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = oi
	if oi != 0 {
		goto D
	}
	goto bA
hN:
	w6 = Fn10344(m, c+112, eW, eV)
	a = m.M
	if w6 != 0 {
		goto hQ
	}
	if hu&255 != 1 {
		fd = V
		goto bq
	}
	od = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < od {
		goto hR
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = od + 1
hR:
	oe = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < oe {
		goto hS
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = oe + 1
hS:
	Fn10898(m, c+392, 0, o)
	a = m.M
	dh = Fn12723(m, 48)
	a = m.M
	if dh == 0 {
		goto hz
	}
	Cn = *(*int64)(unsafe.Add(a, uint32(c)+400))
	*(*int64)(unsafe.Add(a, uint32(dh)+8)) = Cn
	Co = *(*int64)(unsafe.Add(a, uint32(c)+392))
	*(*int64)(unsafe.Add(a, uint32(dh))) = Co
	w7 = 0
	Cp = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(as)+32)) = Cp
	Cq = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(as)+24)) = Cq
	Cr = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(as)+16)) = Cr
	Cs = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = Cs
	Ct = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(as))) = Ct
	hE = *(*int32)(unsafe.Add(a, uint32(c)+60))
	w8 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if hE != w8 {
		goto bB
	}
	eZ = c + 52
	w9 = m.G0
	bV = w9 - 16
	m.G0 = bV
	hF = 4
	of = *(*int32)(unsafe.Add(a, uint32(eZ)))
	xa = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	og = of << 1
	if uint32(hF) < uint32(og) {
		goto hT
	}
	hG = hF
hU:
	Fn8635(m, bV+hF, of, xa, hG, 8, 72)
	a = m.M
	xb = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	if xb != 1 {
		goto hV
	}
	xc = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	xd = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	Fn8633(m, xc, xd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hQ:
	ob = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ob {
		goto z
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = oc
	if oc != 0 {
		goto z
	}
	Fn2144(m, o)
	a = m.M
	goto z
bB:
	xf = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ai = xf + hE*72
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(ai))) = -1
	Cu = *(*int64)(unsafe.Add(a, uint32(c)+464))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = Cu
	oh = 1
	*(*int32)(unsafe.Add(a, uint32(ai)+64)) = oh
	*(*int32)(unsafe.Add(a, uint32(ai)+60)) = dh
	*(*int32)(unsafe.Add(a, uint32(ai)+56)) = 3
	Cv = *(*int64)(unsafe.Add(a, uint32(c)+472))
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = Cv
	Cw = *(*int64)(unsafe.Add(a, uint32(c)+480))
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = Cw
	Cx = *(*int64)(unsafe.Add(a, uint32(c)+488))
	*(*int64)(unsafe.Add(a, uint32(ai)+32)) = Cx
	Cy = *(*int64)(unsafe.Add(a, uint32(c)+496))
	*(*int64)(unsafe.Add(a, uint32(ai)+40)) = Cy
	Cz = *(*int64)(unsafe.Add(a, uint32(c)+504))
	*(*int64)(unsafe.Add(a, uint32(ai)+48)) = Cz
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hE + oh
	fd = dh
	goto bq
hT:
	hG = og
	goto hU
hV:
	xe = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = hG
	*(*int32)(unsafe.Add(a, uint32(eZ)+4)) = xe
	m.G0 = bV + 16
	goto bB
hP:
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ok
	if ok == 0 {
		e2 = eV
		e3 = eX
		e4 = hC
		e5 = o
		e6 = hD
		e7 = eW
		goto w
	}
	at = eV
	au = eX
	av = hC
	aw = hD
	ax = eW
	goto d
hI:
	ol = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < ol {
		goto C
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = om
	if om != 0 {
		goto C
	}
	Fn2144(m, e0)
	a = m.M
	goto C
hJ:
	hJ = oq
	goto hK
hL:
	xu = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	*(*int32)(unsafe.Add(a, uint32(e1))) = hJ
	*(*int32)(unsafe.Add(a, uint32(e1)+4)) = xu
	m.G0 = bW + 16
	goto bu
hm:
	Fn9645(m, bX)
	a = m.M
	goto x
hn:
	oE = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < oE {
		goto x
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = oF
	if oF != 0 {
		goto x
	}
	Fn2144(m, e8)
	a = m.M
	goto x
hv:
	Fn9645(m, bY)
	a = m.M
	goto B
hw:
	oK = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < oK {
		goto B
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = oL
	if oL != 0 {
		goto B
	}
	Fn2144(m, fa)
	a = m.M
	goto B
bt:
	Fn2144(m, x)
	a = m.M
	goto A
hq:
	if 1073741823 < fb {
		goto A
	}
	oO = fb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = oO
	if oO != 0 {
		goto A
	}
	goto bt
hr:
	if 1073741823 < fc {
		bZ = V
		goto e
	}
	oQ = fc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = oQ
	if oQ == 0 {
		hV = V
		goto ab
	}
	bZ = V
	goto e
bs:
	Fn2144(m, x)
	a = m.M
	goto y
hp:
	if 1073741823 < fe {
		goto y
	}
	oU = fe + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = oU
	if oU != 0 {
		goto y
	}
	goto bs
g4:
	o6 = 0
	o7 = base.B2i32(nP == o6)
	o8 = c + 464
	hX = c + 236
	o9 = 19576776
	xT = m.G0
	ay = xT - 48
	m.G0 = ay
	xU = *(*int32)(unsafe.Add(a, uint32(hX)))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(hX)+8))
	*(*int32)(unsafe.Add(a, uint32(ay))) = dj
	hZ = Fn2567(m, dj)
	a = m.M
	if hZ == o6 {
		goto hW
	}
	if dj == 0 {
		goto hX
	}
	pa = dj << 2
	h0 = pa
	h1 = hZ + 16
	fg = 0
	h2 = hY
hY:
	if h0 != 0 {
		goto hZ
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = fg
	pd = fg
h0:
	if dj != pd {
		goto h1
	}
hX:
	pe = 0
	*(*int32)(unsafe.Add(a, uint32(o8))) = pe
	*(*int32)(unsafe.Add(a, uint32(o8)+4)) = hZ
	if xU == pe {
		goto h2
	}
	Fn12725(m, hY)
	a = m.M
h2:
	m.G0 = ay + 48
	pf = 1
	xX = *(*int32)(unsafe.Add(a, uint32(c)+464))
	if xX != pf {
		goto h3
	}
	qI = *(*int64)(unsafe.Add(a, uint32(c)+496))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(c)+488))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(c)+480))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(c)+472))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = qL
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+468)) = qL
	CR = *(*int64)(unsafe.Add(a, uint32(c)+464))
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = CR
	*(*int64)(unsafe.Add(a, uint32(c)+476)) = qK
	CS = *(*int64)(unsafe.Add(a, uint32(c)+472))
	*(*int64)(unsafe.Add(a, uint32(s)+12)) = CS
	*(*int64)(unsafe.Add(a, uint32(c)+484)) = qJ
	CT = *(*int64)(unsafe.Add(a, uint32(c)+480))
	*(*int64)(unsafe.Add(a, uint32(s)+20)) = CT
	*(*int64)(unsafe.Add(a, uint32(c)+492)) = qI
	CU = *(*int64)(unsafe.Add(a, uint32(c)+488))
	*(*int64)(unsafe.Add(a, uint32(s)+28)) = CU
	xY = *(*int32)(unsafe.Add(a, uint32(c)+496))
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = xY
	fj = pf
	dk = 0
	aA = c
	cC = ab
	h6 = o7
	fk = a3
	goto L
g7:
	o3 = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < o3 {
		goto Y
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = o4
	if o4 != 0 {
		goto Y
	}
	Fn2144(m, ff)
	a = m.M
	goto Y
h1:
	Fn8840(m, ay, ay+4, 19579554, 223, o9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hW:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h4:
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = h3
	if h4 == hY+pa {
		pd = h3
		goto h0
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = 0
	xW = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = xW
	Fn8859(m, ay+8)
	a = m.M
	Fn8594(m, 19579444, 221, o9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hZ:
	xV = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = xV
	pb = 4
	h3 = fg + 1
	h4 = h2 + pb
	pc = h0 + -4
	if pc != 0 {
		h0 = pc
		h1 = h1 + pb
		fg = h3
		h2 = h4
		goto hY
	}
	goto h4
h3:
	pg = c + 392
	xZ = *(*int32)(unsafe.Add(a, uint32(c)+468))
	fh = Fn2567(m, 2)
	a = m.M
	if fh != 0 {
		goto h5
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h6:
	x0 = *(*int32)(unsafe.Add(a, uint32(c)+392))
	if x0 != 1 {
		goto h7
	}
	qM = *(*int64)(unsafe.Add(a, uint32(c)+424))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(c)+416))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(c)+408))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(c)+400))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = qP
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+468)) = qP
	CV = *(*int64)(unsafe.Add(a, uint32(c)+464))
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = CV
	*(*int64)(unsafe.Add(a, uint32(c)+476)) = qO
	CW = *(*int64)(unsafe.Add(a, uint32(c)+472))
	*(*int64)(unsafe.Add(a, uint32(s)+12)) = CW
	*(*int64)(unsafe.Add(a, uint32(c)+484)) = qN
	CX = *(*int64)(unsafe.Add(a, uint32(c)+480))
	*(*int64)(unsafe.Add(a, uint32(s)+20)) = CX
	*(*int64)(unsafe.Add(a, uint32(c)+492)) = qM
	CY = *(*int64)(unsafe.Add(a, uint32(c)+488))
	*(*int64)(unsafe.Add(a, uint32(s)+28)) = CY
	x1 = *(*int32)(unsafe.Add(a, uint32(c)+496))
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = x1
	ph = 0
	fj = ph
	dk = ph
	aA = c
	cC = ab
	h6 = o7
	fk = a3
	goto L
h5:
	*(*int32)(unsafe.Add(a, uint32(fh)+20)) = a3
	*(*int32)(unsafe.Add(a, uint32(fh)+16)) = xZ
	*(*int32)(unsafe.Add(a, uint32(pg)+4)) = fh
	*(*int32)(unsafe.Add(a, uint32(pg))) = 0
	goto h6
h7:
	x2 = *(*int32)(unsafe.Add(a, uint32(c)+396))
	*(*int32)(unsafe.Add(a, uint32(s))) = -1
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = x2
	h5 = c + 52
	pi = *(*int32)(unsafe.Add(a, uint32(h5)+4))
	pj = *(*int32)(unsafe.Add(a, uint32(h5)+8))
	if pj == 0 {
		goto h8
	}
	pk = pj
	b0 = pi
h9:
	Fn9357(m, b0+16)
	a = m.M
	pl = b0 + 56
	x3 = *(*int32)(unsafe.Add(a, uint32(pl)))
	if x3 == -1 {
		goto ia
	}
	Fn9358(m, pl)
	a = m.M
ia:
	x4 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if x4 != -1 {
		goto ib
	}
	fi = *(*int32)(unsafe.Add(a, uint32(b0+4)))
	x5 = 0
	x6 = *(*int32)(unsafe.Add(a, _consts[0]))
	if x5 < x6 {
		goto ic
	}
	Fn8601(m, fi)
	a = m.M
E:
	po = pk + -1
	if po != 0 {
		pk = po
		b0 = b0 + 72
		goto h9
	}
h8:
	x7 = *(*int32)(unsafe.Add(a, uint32(h5)))
	if x7 == 0 {
		goto id
	}
	Fn12725(m, pi)
	a = m.M
id:
	goto g8
ib:
	Fn9645(m, b0)
	a = m.M
	goto E
ic:
	pm = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < pm {
		goto E
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = pn
	if pn != 0 {
		goto E
	}
	Fn2144(m, fi)
	a = m.M
	goto E
cJ:
	h8 = *(*int32)(unsafe.Add(a, uint32(aA)+68))
	if h8 == 0 {
		goto ie
	}
	pE = h8 << 3
	if pE+h8 != -17 {
		Fn12726(m, pw-pE+-8)
		a = m.M
	}
ie:
	h9 = aA + 52
	pF = *(*int32)(unsafe.Add(a, uint32(h9)+4))
	pG = *(*int32)(unsafe.Add(a, uint32(h9)+8))
	if pG == 0 {
		goto ig
	}
	pH = pG
	b2 = pF
ih:
	Fn9357(m, b2+16)
	a = m.M
	pI = b2 + 56
	ye = *(*int32)(unsafe.Add(a, uint32(pI)))
	if ye == -1 {
		goto ii
	}
	Fn9358(m, pI)
	a = m.M
ii:
	yf = *(*int32)(unsafe.Add(a, uint32(b2)))
	if yf != -1 {
		goto ij
	}
	fm = *(*int32)(unsafe.Add(a, uint32(b2+4)))
	yg = 0
	yh = *(*int32)(unsafe.Add(a, _consts[0]))
	if yg < yh {
		goto ik
	}
	Fn8601(m, fm)
	a = m.M
F:
	pL = pH + -1
	if pL != 0 {
		pH = pL
		b2 = b2 + 72
		goto ih
	}
ig:
	yi = *(*int32)(unsafe.Add(a, uint32(h9)))
	if yi == 0 {
		goto il
	}
	Fn12725(m, pF)
	a = m.M
il:
	if fj != 0 {
		ia = dk
		fn = aA
		fo = cC
		dl = fk
		goto K
	}
	goto cQ
cN:
	Fn9645(m, b1)
	a = m.M
	goto p
cO:
	pB = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < pB {
		goto p
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = pC
	if pC != 0 {
		goto p
	}
	Fn2144(m, fl)
	a = m.M
	goto p
ij:
	Fn9645(m, b2)
	a = m.M
	goto F
ik:
	pJ = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < pJ {
		goto F
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = pK
	if pK != 0 {
		goto F
	}
	Fn2144(m, fm)
	a = m.M
	goto F
bI:
	pR = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < pR {
		goto G
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = pS
	if pS != 0 {
		goto G
	}
	Fn2144(m, fp)
	a = m.M
	goto G
}
func Fn10895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c6, p0, b, p1, iu, p2, dM, p3, iv, iw, t, ix, p4, dN, dO, p5 int32
	var p6, iy, aV, iz, iA, iB, iC, iD, fI, iE, p7, iF, p8, fJ, B, iG int32
	var iH, iI, p9, qa, aW, fK, qb, qc, fL, fM, iJ, iK, cg, iL, qd, iM int32
	var iN, iO, iP, dP, qe, fN, fO, iQ, qf, iR, qg, C, fP, iS, fQ, iT int32
	var qh, dQ, iU, qi, dR, U, iV, c7, qj, y, qk, ql, c8, V, c9, qm int32
	var qn, iW, qo, qp, fR, qq, iX, fS, iY, iZ, i0, qr, i1, fT, fU, qs int32
	var i2, fV, i3, dS, i4, da, dT, i5, qt, fW, qu, qv, i6, qw, bz, qx int32
	var qy, i7, ch, qz, db, qA, qB, i8, i9, ja, ci, jb, dU, jc, bA, qC int32
	var qD, qE, fX, jd, je, jf, jg, jh, ji, fY, jj, qF, jk, jl, jm, fZ int32
	var dV, jn, jo, jp, jq, N, cj, jr, f0, js, jt, ck, v, f1, O, u int32
	var cl, cm, cn, aX, dW, f2, ju, jv, jw, jx, qG, jy, jz, jA, f3, f4 int32
	var f5, f6, bB, f7, f8, f9, ah, jB, ga, qH, bC, gb, qI, qJ, qK, jC int32
	var jD, co, qL, jE, jF, qM, jG, qN, jH, jI, qO, jJ, jK, jL, qP, dc int32
	var jM, jN, jO, dX, dY, cp, qQ, qR, jP, qS, qT, jQ, cq, qU, qV, qW int32
	var qX, cr, jR, jS, qY, qZ, q0, q1, jT, q2, jU, D, q3, cs, dZ, jV int32
	var d0, jW, jX, q4, q5, gc, A, ct, cu, cv, cw, gd, q6, q7, dd, q8 int32
	var d1, jY, q9, d2, d3, ra, rb, de, rc, jZ, d4, j0, j1, ge, gf, cx int32
	var rd, d5, d6, re, rf, df, rg, j2, d7, gg, j3, j4, gh, d8, gi, cy int32
	var bD, d9, rh, ri, j5, ea, rj, rk, rl, rm, cz, j6, j7, rn, ro, rp int32
	var rq, j8, rr, j9, E, rs, cA, eb, ka, rt, ru, rv, kb, rw, ec, dg int32
	var rx, ry, ed, dh, P, di, rz, rA, kc, gj, aY, bE, Q, kd, ke, kf int32
	var rB, rC, rD, gk, kg, kh, ee, bF, bG, bH, bI, ki, kj, gl, gm, gn int32
	var kk, aZ, ef, cB, cC, cD, bJ, rE, W, cE, kl, km, gp, rF, kn, cF int32
	var rG, rH, rI, eg, ko, kp, eh, rJ, rK, gq, cG, gr, kq, kr, ks, kt int32
	var gs, rL, ku, gt, ei, gu, rM, rN, gv, rO, rP, ej, kv, kw, dj, kx int32
	var gw, gx, bK, bL, bM, rQ, rR, G, gy, ky, gz, kz, rS, dk, rT, a0 int32
	var gA, gB, gC, kA, kB, kC, kD, kE, gD, kF, cH, H, kG, ek, rU, rV int32
	var rW, kH, gE, el, rX, bN, gF, kI, rY, kJ, gG, rZ, r0, r1, r2, r3 int32
	var em, kK, cI, kL, kM, gH, r4, en, r5, bO, gI, kN, r6, kO, gJ, r7 int32
	var r8, r9, sa, gK, sb, kP, gL, eo, kQ, gM, sc, bP, kR, kS, sd, se int32
	var ep, sf, sg, kT, kU, kV, sh, si, sj, sk, kW, kX, dl, sl, sm, kY int32
	var kZ, k0, bQ, k1, sn, so, eq, sp, sq, k2, k3, k4, sr, k5, k6, k7 int32
	var k8, bR, k9, ss, st, er, su, sv, la, lb, lc, sw, R, dm, cJ, bS int32
	var bT, bU, bV, sx, sy, sz, gN, ld, a1, sA, dn, gO, sB, sC, le, sD int32
	var gP, gQ, gR, lf, lg, lh, li, lj, gS, lk, do, dp, gT, ll, sE, lm int32
	var ln, sF, lo, sG, dq, sH, cK, es, sI, cL, lp, sJ, et, sK, sL, sM int32
	var eu, lq, lr, ls, lt, sN, ev, lu, lv, lw, dr, sO, sP, lx, ly, lz int32
	var bW, lA, sQ, sR, ew, sS, sT, lB, lC, lD, sU, lE, lF, I, lG, lH int32
	var sV, sW, sX, gU, sY, ex, sZ, bX, gV, lI, s0, lJ, gW, s1, s2, s3 int32
	var s4, gX, s5, lK, gY, ey, lL, gZ, s6, bY, lM, lN, s7, s8, ez, s9 int32
	var ta, lO, lP, lQ, tb, tc, a2, eA, lR, lS, eB, lT, lU, S, X, Y int32
	var Z, aa, ab, td, te, tf, tg, th, ds, dt, ti, cM, tj, cN, lV, tk int32
	var eC, tl, tm, tn, eD, lW, lX, lY, lZ, to, tp, l4, tq, l5, tr, ts int32
	var l6, l7, tt, tu, eE, l8, l9, ma, J, mb, mc, tv, g0, tw, eF, tx int32
	var bZ, g1, md, ty, me, g2, tz, tA, tB, tC, mf, tD, ai, tE, mg, eG int32
	var mh, mi, mj, g3, mk, g4, eH, ml, g5, tF, b0, mm, mn, tG, tH, eI int32
	var tI, tJ, mo, mp, mq, tK, tL, mr, ms, tM, g6, tN, eJ, tO, b1, g7 int32
	var mt, tP, mu, g8, tQ, tR, tS, tT, tU, aj, tV, mv, tW, tX, eK, tY int32
	var tZ, mw, mx, g9, ha, t0, t1, my, eL, mz, mA, t2, hb, mB, mC, mD int32
	var mE, mF, ak, t3, mG, eM, c, eN, hc, a3, ac, t4, t5, hd, mH, mI int32
	var mJ, t6, t7, t8, t9, ua, ub, a4, uc, he, ud, ue, au, mK, b2, mL int32
	var du, uf, z, ug, uh, dv, ad, dw, ui, uj, mM, d, F, eO, uk, hf int32
	var hg, mN, mO, w, av, cO, ul, dx, dy, eP, mP, hh, hi, eQ, hj, mQ int32
	var hk, mR, mS, hl, hm, hn, ho, hp, hq, cP, cQ, cR, cS, cT, um, x int32
	var mT, un, mU, uo, mV, mW, mX, eR, up, hr, uq, mY, hs, eS, mZ, ur int32
	var us, ut, uu, m0, m1, m2, m3, dz, uv, ht, uw, eT, ux, b3, hu, m4 int32
	var uy, m5, hv, uz, uA, uB, uC, uD, ae, m6, uE, m7, uF, hw, uG, uH int32
	var m8, uI, b4, uJ, m9, uK, uL, na, nb, uM, eU, nc, uN, uO, hx, nd int32
	var hy, uP, hz, ne, dA, aw, eV, nf, ng, dB, uQ, uR, cU, uS, eW, uT int32
	var uU, uV, eX, nh, ni, nj, nk, uW, uX, dC, uY, uZ, u0, hA, hB, hC int32
	var nl, nm, nn, no, np, hD, dD, u1, u2, u3, hE, hF, hG, nq, nr, ns int32
	var nt, nu, hH, cV, a5, u4, u5, a6, u6, u7, nv, nw, ax, nx, u8, u9 int32
	var va, eY, vb, vc, hI, eZ, a7, vd, ny, e0, ve, hJ, hK, hL, hM, nz int32
	var hN, hO, e1, vf, nA, nB, K, nC, dE, vg, nD, hP, e2, vh, b5, hQ int32
	var nE, vi, nF, hR, vj, vk, vl, vm, vn, nG, e3, nH, e4, vo, e5, vp int32
	var b6, hS, nI, vq, nJ, hT, vr, vs, vt, vu, hU, vv, nK, hV, hW, e6 int32
	var nL, hX, vw, b7, nM, nN, vx, vy, e7, vz, vA, nO, nP, nQ, vB, vC int32
	var nR, dF, vD, e8, vE, cW, vF, e9, vG, vH, vI, fa, nS, nT, nU, nV int32
	var vJ, vK, nW, nX, nY, b8, nZ, vL, vM, fb, vN, vO, n0, n1, n2, vP int32
	var fc, n3, hY, fd, vQ, b9, hZ, n4, vR, n5, h0, vS, vT, vU, vV, cX int32
	var h1, n6, vW, n7, vX, vY, fe, vZ, v0, n8, n9, v1, v2, v3, cY, v4 int32
	var h2, ff, oa, cZ, fg, ob, oc, od, oe, h3, h4, h5, h6, h7, v5, fh int32
	var fi, fj, h8, fk, fl, of, fm, fn, fo, fp, fq, fr, og, oh, oi, oj int32
	var v6, h9, fs, ok, ia, v7, ca, ol, om, v8, v9, ft, wa, wb, on, oo int32
	var op, wc, wd, fu, oq, or, fv, os, ot, ib, cb, we, ou, wf, wg, a8 int32
	var wh, wi, ov, wj, ow, wk, wl, fw, wm, wn, ox, oy, wo, oz, oA, wp int32
	var wq, fx, wr, ws, oB, oC, ic, id, ie, ig, ih, ii, oD, oE, oF, ij int32
	var oG, c0, ik, oH, wt, oI, wu, wv, fy, ww, wx, oJ, oK, il, oL, oM int32
	var oN, oO, oP, oQ, c1, im, oR, wy, oS, wz, wA, fz, wB, wC, oT, oU int32
	var oV, dG, oW, oX, oY, oZ, o0, wD, dH, cc, in, wE, o1, wF, T, af int32
	var io, o2, o3, wG, al, ay, ip, o4, o5, o6, cd, o7, wH, wI, fA, wJ int32
	var wK, o8, o9, pa, wL, c2, c3, pb, pc, L, ag, iq, pd, pe, pf, ce int32
	var pg, wM, wN, fB, wO, wP, ph, pi, pj, wQ, ir, pk, pl, pm, pn, po int32
	var pp, c4 int32
	var wR, wS, wT, wU, wV, wW, wX, wY, wZ, w0, w1, w2, w3, w4, w5, w6 int64
	var w7, w8, w9, xa, dI, dJ, e, f, g, h, i, j, k, az, a9, aA int64
	var fC, pq, aB, ba, pr, aC, bb, am, aD, fD, bc, fE, ps, aE, bd, pt int64
	var aF, be, an, bf, aG, bg, aH, bh, ao, bi, aI, bj, aJ, bk, ap, bl int64
	var xb, xc, pu, xd, xe, xf, xg, xh, xi, xj, xk, xl, xm, xn, xo, xp int64
	var xq, c5, is, pv, xr, cf, pw, px, it, py, xs, xt, xu, xv, xw, xx int64
	var xy, xz, xA, xB, xC, xD, xE, xF, xG, xH, xI, xJ, xK, xL, xM, xN int64
	var xO, xP, xQ, xR, pz, xS, xT, xU, xV, xW, xX, xY, xZ, x0, pA, pB int64
	var pC, x1, x2, x3, pD, pE, pF, x4, x5, x6, x7, x8, x9, ya, yb, yc int64
	var yd, ye, yf, yg, pG, pH, pI, yh, yi, yj, yk, pJ, yl, pK, pL, pM int64
	var pN, ym, yn, yo, yp, yq, yr, ys, yt, yu, yv, yw, yx, yy, yz, yA int64
	var yB, yC, yD, yE, yF, yG, pO, pP, pQ, pR, pS, yH, yI, yJ, yK, yL int64
	var yM, yN, yO, yP, yQ, yR, yS, yT, yU, yV, yW, yX, yY, yZ, y0, y1 int64
	var y2, y3, y4, y5, y6, y7, y8, y9, za, zb, zc, zd, ze, zf, zg, zh int64
	var zi, zj, zk, zl, zm, zn, zo, zp, zq, zr, zs, zt, zu, zv, zw, zx int64
	var zy, zz, zA, zB, zC, zD, zE, zF, zG, zH, zI, zJ, zK, zL, zM, zN int64
	var zO, zP, zQ, zR, zS, zT, zU, zV, zW, zX, zY, zZ, z0, z1, z2, z3 int64
	var z4, z5, z6, z7, z8, z9, Aa, Ab, Ac, Ad, Ae, Af, Ag, Ah, Ai, Aj int64
	var Ak, Al, Am, An, Ao, Ap, Aq, Ar, As, At, Au, Av, Aw, pT, Ax, dK int64
	var dL, l, n, o, p, q, r, s, aK, bm, aL, fF, pU, aM, bn, pV int64
	var aN, bo, aq, aO, fG, bp, fH, pW, aP, bq, pX, aQ, br, ar, bs, aR int64
	var bt, aS, bu, as, bv, aT, bw, aU, bx, at, by, Ay, Az, AA, AB, AC int64
	var AD, AE, AF, AG, AH, pY, AI, AJ, AK, AL, AM, AN, AO, AP, AQ, AR int64
	var AS, AT, AU, AV, AW, AX, AY, AZ, A0, A1, A2, A3, pZ, A4, A5, A6 int64
	var A7, A8, A9 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = qm, qn, qq, qA, qO, qQ, rc, rg, rz, rA, tM, ui, uj, uo, up, uv
	_ = uM
	c6 = 0
	p0 = m.G0
	b = p0 - 688
	m.G0 = b
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+12)))
	p2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	dM = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if iv == 2 {
		goto bN
	}
	iw = iv
bO:
	Fn10896(m, b+176, p2, dM, iw&3)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+180))
	ix = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ix == -1 {
		goto bP
	}
	wR = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = wR
	wS = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = wS
	wT = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = wT
	wU = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = wU
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = ix
	c4 = b
m:
	m.G0 = c4 + 688
	return
bN:
	iw = p3
	goto bO
bP:
	p4 = 0
	dN = *(*int32)(unsafe.Add(a, _consts[26]))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[27])))
	if dO == p4 {
		goto bQ
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[27]))) = p5
	p6 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[28]))) = p6 + -1
	Fn2197(m, dO)
	a = m.M
	aV = dO
bR:
	iz = 0
	iA = *(*int32)(unsafe.Add(a, _consts[26]))
	iB = *(*int32)(unsafe.Add(a, uint32(iA+3836)))
	iC = iB + 4
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	fI = aV + -8
	*(*int32)(unsafe.Add(a, uint32(iD))) = fI
	iE = aV + -4
	p7 = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iD | p7&3
	*(*int32)(unsafe.Add(a, uint32(aV+28))) = iz
	*(*int32)(unsafe.Add(a, uint32(aV+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(aV+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(aV+8))) = iz
	iF = iA + 3824
	p8 = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = p8 + 1
	*(*int32)(unsafe.Add(a, uint32(fI))) = iB
	*(*int32)(unsafe.Add(a, uint32(iC))) = fI
	fJ = aV
bS:
	if fJ == 0 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fJ
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if B != 0 {
		goto bU
	}
	iI = 8
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = iI
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	if p9 != 0 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
av:
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+18)))
	if i1 == 2 {
		goto bX
	}
	fT = i1
bY:
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+31)))
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+17)))
	if i2 == 2 {
		goto bZ
	}
	fV = i2
b0:
	if fV&3 == 2 {
		goto aw
	}
	i3 = 1
	if fV&i3 != 0 {
		goto aw
	}
	if fT&1 != 0 {
		da = i3
		goto ax
	}
	dS = Fn12723(m, 8)
	a = m.M
	if dS != 0 {
		goto b1
	}
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	iZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iZ {
		goto az
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = i0
	if i0 != 0 {
		goto az
	}
	Fn2144(m, C)
	a = m.M
az:
	if fS == 2 {
		goto b2
	}
	Fn10898(m, b+24, fS, iY)
	a = m.M
	goto av
b3:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	Fn8571(m, 8, iG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	iy = Fn4220(m, 20190240)
	a = m.M
	if iy != 0 {
		aV = iy
		goto bR
	}
	Fn1777(m, 20193444)
	a = m.M
	fJ = 0
	goto bS
bU:
	iG = B * 72
	iH = Fn12723(m, iG)
	a = m.M
	if iH == 0 {
		goto b4
	}
	iI = iH
	goto bV
bW:
	qa = m.G0
	aW = qa - 16
	m.G0 = aW
	if t == 0 {
		goto b5
	}
	fK = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if fK == 20193232 {
		goto S
	}
	qb = *(*int32)(unsafe.Add(a, uint32(fK+84)))
	if qb&536870912 != 0 {
		goto S
	}
	qc = Fn2627(m, fK, 20193232)
	a = m.M
	if qc != 0 {
		goto S
	}
b5:
	Fn4147(m, 16960634, 3817)
	a = m.M
	C = 0
T:
	m.G0 = aW + 16
	if C == 0 {
		goto b3
	}
	fP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fP {
		fQ = fP
		goto b6
	}
	iS = fP + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = iS
	fQ = iS
b6:
	iT = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if iT != 0 {
		goto b7
	}
	dR = fQ
	U = 0
aA:
	if 1073741823 < dR {
		goto aB
	}
	iV = dR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iV
	if iV != 0 {
		goto aB
	}
	Fn2144(m, C)
	a = m.M
aB:
	if U != 0 {
		goto b8
	}
	fS = 2
	iY = U
	goto ay
S:
	fL = 0
	fM = t + 8
	iJ = *(*int32)(unsafe.Add(a, uint32(fM)))
	iK = Fn1558(m, iJ)
	a = m.M
	if iK == fL {
		C = fL
		goto T
	}
	cg = iK
	iL = iJ
b9:
	qd = *(*int32)(unsafe.Add(a, uint32(fM)))
	if iL == qd {
		goto ca
	}
	iM = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < iM {
		goto aC
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = iN
	if iN != 0 {
		goto aC
	}
	Fn2144(m, cg)
	a = m.M
aC:
	iO = *(*int32)(unsafe.Add(a, uint32(fM)))
	iP = Fn1558(m, iO)
	a = m.M
	if iP != 0 {
		cg = iP
		iL = iO
		goto b9
	}
	C = fL
	goto T
ca:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = dP
	qe = Fn1785(m, t, aW+12, aW+8, dP, dP)
	a = m.M
	if qe == dP {
		goto cb
	}
	fN = 0
cc:
	fO = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	iQ = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < iQ {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(fO))) = iQ + 1
cd:
	qf = *(*int32)(unsafe.Add(a, uint32(cg+12)))
	*(*int32)(unsafe.Add(a, uint32(qf+fN))) = fO
	iR = 0
	qg = Fn1785(m, t, aW+12, aW+8, iR, iR)
	a = m.M
	if qg != 0 {
		fN = fN + 4
		goto cc
	}
cb:
	C = cg
	goto T
b7:
	qh = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(qh+iT<<2+-4)))
	iU = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < iU {
		dR = fQ
		U = dQ
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = iU + 1
	qi = *(*int32)(unsafe.Add(a, uint32(C)))
	dR = qi
	U = dQ
	goto aA
b8:
	c7 = b + 176
	qj = m.G0
	y = qj - 48
	m.G0 = y
	qk = *(*int32)(unsafe.Add(a, uint32(U)+4))
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(qk)+87)))
	if ql&16 != 0 {
		goto ce
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741824 <= c8 {
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = c8 + 1
	if c8 == 1073741823 {
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = c8
	if c8 != 0 {
		goto U
	}
	Fn2144(m, 20225472)
	a = m.M
U:
	V = Fn12722(m, 72)
	a = m.M
	if V == 0 {
		goto cf
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if c9 < 1073741824 {
		goto cg
	}
	qm = 0
	wV = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = wV
	wW = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = wW
	wX = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = wX
	wY = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = wY
	wZ = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = wZ
V:
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = U
	iW = -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iW
	w5 = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = w5
	w6 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = w6
	w7 = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = w7
	w8 = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(V)+32)) = w8
	w9 = *(*int64)(unsafe.Add(a, uint32(y)+32))
	*(*int64)(unsafe.Add(a, uint32(V)+40)) = w9
	xa = *(*int64)(unsafe.Add(a, uint32(y)+40))
	*(*int64)(unsafe.Add(a, uint32(V)+48)) = xa
	*(*int32)(unsafe.Add(a, uint32(V)+56)) = iW
	*(*int32)(unsafe.Add(a, uint32(c7)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c7)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(c7))) = 4294967296
ch:
	m.G0 = y + 48
	qo = *(*int32)(unsafe.Add(a, uint32(b)+180))
	qp = *(*int32)(unsafe.Add(a, uint32(b)+184))
	fR = *(*int32)(unsafe.Add(a, uint32(b)+176))
	qq = base.B2i32(fR == -1)
	if fR == -1 {
		goto ci
	}
	Fn9637(m, b+176)
	a = m.M
ci:
	if fR == -1 {
		goto cj
	}
	iX = 2
ck:
	fS = iX
	iY = qp
	goto ay
cf:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	*(*int32)(unsafe.Add(a, uint32(c7)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(c7))) = 4294967295
	goto ch
cg:
	*(*int32)(unsafe.Add(a, uint32(U))) = c9 + 1
	qn = 0
	w0 = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = w0
	w1 = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = w1
	w2 = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = w2
	w3 = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = w3
	w4 = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = w4
	if c9 == 1073741823 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = c9
	if c9 != 0 {
		goto V
	}
	Fn2144(m, U)
	a = m.M
	goto V
cj:
	iX = qo
	goto ck
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	goto av
bX:
	fT = qr
	goto bY
aD:
	Fn2144(m, pp)
	a = m.M
	c4 = po
	goto m
b:
	iq = L + 12
	pd = *(*int32)(unsafe.Add(a, uint32(iq)+4))
	pe = *(*int32)(unsafe.Add(a, uint32(iq)+8))
	if pe == 0 {
		goto cl
	}
	pf = pe
	ce = pd
cm:
	Fn9357(m, ce+16)
	a = m.M
	pg = ce + 56
	wM = *(*int32)(unsafe.Add(a, uint32(pg)))
	if wM == -1 {
		goto cn
	}
	Fn9358(m, pg)
	a = m.M
cn:
	wN = *(*int32)(unsafe.Add(a, uint32(ce)))
	if wN != -1 {
		goto co
	}
	fB = *(*int32)(unsafe.Add(a, uint32(ce+4)))
	wO = 0
	wP = *(*int32)(unsafe.Add(a, _consts[0]))
	if wO < wP {
		goto cp
	}
	Fn8601(m, fB)
	a = m.M
r:
	pj = pf + -1
	if pj != 0 {
		pf = pj
		ce = ce + 72
		goto cm
	}
cl:
	wQ = *(*int32)(unsafe.Add(a, uint32(iq)))
	if wQ == 0 {
		goto cq
	}
	Fn12725(m, pd)
	a = m.M
cq:
	ir = *(*int32)(unsafe.Add(a, uint32(L)+8))
	pk = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < pk {
		goto aE
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(ir))) = pl
	if pl != 0 {
		goto aE
	}
	Fn2144(m, ir)
	a = m.M
aE:
	pm = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < pm {
		c4 = L
		goto m
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = pn
	if pn != 0 {
		c4 = L
		goto m
	}
	po = L
	pp = ag
	goto aD
W:
	t0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if t0 != 1 {
		goto cr
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	my = t1
cs:
	*(*uint8)(unsafe.Add(a, uint32(l3)+36)) = uint8(jm)
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = my + g9
	eL = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = jl
	if eL == 0 {
		goto X
	}
	mz = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < mz {
		goto X
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = mA
	if mA != 0 {
		goto X
	}
	Fn2144(m, eL)
	a = m.M
X:
	t2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if t2 == 0 {
		goto ct
	}
	zi = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = zi
	zj = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = zj
	zk = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = zk
	zl = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = zl
	zm = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = zm
	zn = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = zn
	zo = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = zo
	zp = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = zp
	hb = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	mB = hb + 8
	if hb != 0 {
		goto cu
	}
	mC = 0
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = mC
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 12
	*(*uint8)(unsafe.Add(a, uint32(b)+265)) = uint8(fU)
	*(*uint8)(unsafe.Add(a, uint32(b)+264)) = uint8(dT)
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = B
	mD = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b + 8
	if 1073741823 < mD {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = mD + 1
cw:
	mE = *(*int32)(unsafe.Add(a, uint32(t)+8))
	mF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = mF
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = mE
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = mE
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = mF
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = t
	ak = l0
	t3 = hb
	mG = t
	eM = l3
	c = b
	eN = t
	hc = B
	a3 = b + 536
	ac = b + 528
	t4 = fU
	t5 = dV + 64
	hd = b + 448 | 4
	mH = b + 652
	mI = ha
	mJ = mB
	t6 = int32(uint32(B) >> 1)
	t7 = b + 372
	t8 = dT & 255
	t9 = b + 192
cx:
	ua = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if ua != -1 {
		goto cy
	}
	ub = m.G0
	a4 = ub - 32
	m.G0 = a4
	*(*int32)(unsafe.Add(a, uint32(a4)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = 19590479
	uc = 1
	*(*uint16)(unsafe.Add(a, uint32(a4)+28)) = uint16(uc)
	*(*int32)(unsafe.Add(a, uint32(a4)+24)) = 19590520
	*(*int32)(unsafe.Add(a, uint32(a4)+20)) = a4 + 12
	Fn11145(m, a4+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	mv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if mv == -1 {
		L = b
		ag = t
		goto b
	}
	switch mv {
	case 0:
		goto cz
	case 1:
		goto cA
	default:
		L = b
		ag = t
		goto b
	}
aF:
	fY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	jj = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741824 <= jj {
		jk = fY
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(fY))) = jj + 1
	qF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	jk = qF
cB:
	jl = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = jk
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+36)))
	fZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+36)) = uint8(fZ)
	dV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if B == fZ {
		g9 = fZ
		ha = c6
		goto W
	}
	jn = dV + B*76
	jo = 1
	jp = da & jo
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	N = b + 408
	cj = b + 192
	jr = 4
	f0 = b + 448 | jr
	js = b + 580
	jt = b + 148
	ck = b + 392 | jr
	v = b + 184
	f1 = b + 456
	O = 0
	u = dV
	cl = c6
	cm = c6
	cn = c6
	aX = c6
aG:
	dW = u + 76
	f2 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	if uint32(f2) < 2 {
		goto cC
	}
	ju = u + 32
	jv = 0
	jw = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jx = base.B2i32(jp == jv) & base.B2i32(jw != jv)
	if uint32(da) < 2 {
		aZ = ju
		ef = jx
		cB = cl
		cC = cm
		cD = cn
		goto s
	}
	qG = *(*int32)(unsafe.Add(a, uint32(u)+8))
	f3 = jw
	f4 = ju
	f5 = jx
	f6 = qG
cD:
	if f3 == 0 {
		aZ = f4
		ef = f5
		cB = cl
		cC = cm
		cD = cn
		goto s
	}
	bB = f6
	f7 = cl
	f8 = cm
	f9 = cn
cE:
	ah = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	jB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jB {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = jB + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 0
	ga = b + 520
	qH = m.G0
	bC = qH - 16
	m.G0 = bC
	gb = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if gb == 20193232 {
		goto Y
	}
	qI = *(*int32)(unsafe.Add(a, uint32(gb+84)))
	if qI&536870912 != 0 {
		goto Y
	}
	qJ = Fn2627(m, gb, 20193232)
	a = m.M
	if qJ != 0 {
		goto Y
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ga))) = 0
	cp = -1
aH:
	m.G0 = bC + 16
	qQ = base.B2i32(cp < 0)
	if cp < 0 {
		goto cG
	}
	qR = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if cp != 0 {
		goto cH
	}
	jP = 0
cI:
	d0 = jP
aI:
	jW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jW {
		goto aJ
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jX
	if jX != 0 {
		goto aJ
	}
	Fn2144(m, ah)
	a = m.M
aJ:
	if cp < 0 {
		goto cJ
	}
	if d0 == 0 {
		gl = f7
		gm = f8
		gn = f9
		goto aK
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	q5 = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	gc = q4 << 4
	A = d0
	ct = q5
	cu = f7
	cv = f8
	cw = f9
cK:
	if gc == 0 {
		goto cL
	}
	gd = 0
	q6 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(q6)+87)))
	if q7&16 != 0 {
		bF = gd
		bG = cu
		bH = cv
		bI = cw
		goto j
	}
	dd = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < dd {
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = dd + 1
	if dd == 1073741823 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = dd
	if dd != 0 {
		goto Z
	}
	Fn2144(m, 20225472)
	a = m.M
Z:
	q8 = *(*int32)(unsafe.Add(a, uint32(ct)))
	switch q8 {
	default:
	case 1:
		goto cM
	case 2:
		goto cN
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ct+4)))
	jY = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < jY {
		bD = d1
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = jY + 1
	bD = d1
aa:
	d9 = Fn504(m, A, bD)
	a = m.M
	if d9 != 0 {
		aY = cu
		bE = cv
		Q = cw
		goto aL
	}
	rh = 0
	ri = *(*int32)(unsafe.Add(a, _consts[50]))
	j5 = ri + 88
	ea = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = rh
	if ea == 0 {
		goto cO
	}
	rj = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	rk = *(*int32)(unsafe.Add(a, _consts[5]))
	if rk == 2 {
		goto cP
	}
	rl = 0
	rm = m.G0
	cz = rm - 16
	m.G0 = cz
	j6 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = rl
	j7 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cz)+12)) = j7
	*(*int32)(unsafe.Add(a, uint32(cz)+8)) = j6
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = b + 687
	rn = *(*int32)(unsafe.Add(a, _consts[5]))
	if rn != 2 {
		goto cQ
	}
	Fn4273(m, j7)
	a = m.M
	ro = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = j6
	rp = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if rp == ro {
		goto aM
	}
	Fn8563(m)
	a = m.M
aM:
	m.G0 = cz + 16
cP:
	rq = *(*int32)(unsafe.Add(a, _consts[6]))
	if rj != rq {
		goto cR
	}
	Fn8570(m, ea)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto aF
b1:
	*(*int32)(unsafe.Add(a, uint32(dS)+4)) = 73
	*(*int32)(unsafe.Add(a, uint32(dS))) = 19593827
	jh = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(jh)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578088
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = dS
	ji = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ji
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(jh)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ji
	goto n
ax:
	if iu == 255 {
		goto cT
	}
	dT = iu
cU:
	if dT&255 == 2 {
		goto cS
	}
	i5 = *(*int32)(unsafe.Add(a, _consts[29]))
	if i5 != 0 {
		fW = i5
		goto cV
	}
	qt = Fn8643(m)
	a = m.M
	fW = qt
cV:
	qu = *(*int32)(unsafe.Add(a, uint32(fW)+4))
	qv = *(*int32)(unsafe.Add(a, uint32(fW)))
	i6 = *(*int32)(unsafe.Add(a, _consts[30]))
	if i6 != 0 {
		bz = i6
		goto cW
	}
	qw = Fn8644(m)
	a = m.M
	bz = qw
cW:
	qx = *(*int32)(unsafe.Add(a, uint32(qu)+12))
	qy = m.T0[qx].(func(*base.Module, int32) int32)(m, qv)
	a = m.M
	i7 = 8
	dI = *(*int64)(unsafe.Add(a, uint32(bz+i7)))
	dJ = dI ^ base.I64_extend_i32_u(qy)
	e = 56
	f = 65280
	g = 40
	h = 16711680
	i = 24
	j = 4278190080
	k = 8
	az = -6364136223846793006
	a9 = (dJ<<(uint(e)%64) | dJ&f<<(uint(g)%64) | (dJ&h<<(uint(i)%64) | dJ&j<<(uint(k)%64)) | (int64(uint64(dI)>>(uint(k)%64))&j | int64(uint64(dI)>>(uint(i)%64))&h | (int64(uint64(dI)>>(uint(g)%64))&f | int64(uint64(dI)>>(uint(e)%64))))) * az
	aA = 3278503208170049880
	fC = a9<<(uint(e)%64) | a9&f<<(uint(g)%64) | (a9&h<<(uint(i)%64) | a9&j<<(uint(k)%64)) | (int64(uint64(a9)>>(uint(k)%64))&j | int64(uint64(a9)>>(uint(i)%64))&h | (int64(uint64(a9)>>(uint(g)%64))&f | int64(uint64(a9)>>(uint(e)%64)))) ^ dJ*aA
	pq = *(*int64)(unsafe.Add(a, uint32(bz)+56))
	aB = fC ^ pq
	ba = (aB<<(uint(e)%64) | aB&f<<(uint(g)%64) | (aB&h<<(uint(i)%64) | aB&j<<(uint(k)%64)) | (int64(uint64(aB)>>(uint(k)%64))&j | int64(uint64(aB)>>(uint(i)%64))&h | (int64(uint64(aB)>>(uint(g)%64))&f | int64(uint64(aB)>>(uint(e)%64))))) * az
	pr = *(*int64)(unsafe.Add(a, uint32(bz)+32))
	aC = aB*aA ^ (ba<<(uint(e)%64) | ba&f<<(uint(g)%64) | (ba&h<<(uint(i)%64) | ba&j<<(uint(k)%64)) | (int64(uint64(ba)>>(uint(k)%64))&j | int64(uint64(ba)>>(uint(i)%64))&h | (int64(uint64(ba)>>(uint(g)%64))&f | int64(uint64(ba)>>(uint(e)%64))))) ^ pr
	bb = (aC<<(uint(e)%64) | aC&f<<(uint(g)%64) | (aC&h<<(uint(i)%64) | aC&j<<(uint(k)%64)) | (int64(uint64(aC)>>(uint(k)%64))&j | int64(uint64(aC)>>(uint(i)%64))&h | (int64(uint64(aC)>>(uint(g)%64))&f | int64(uint64(aC)>>(uint(e)%64))))) * az
	am = bb<<(uint(e)%64) | bb&f<<(uint(g)%64) | (bb&h<<(uint(i)%64) | bb&j<<(uint(k)%64)) | (int64(uint64(bb)>>(uint(k)%64))&j | int64(uint64(bb)>>(uint(i)%64))&h | (int64(uint64(bb)>>(uint(g)%64))&f | int64(uint64(bb)>>(uint(e)%64)))) ^ aC*aA
	aD = *(*int64)(unsafe.Add(a, uint32(bz)))
	fD = aD ^ -1
	bc = (am<<(uint(e)%64) | am&f<<(uint(g)%64) | (am&h<<(uint(i)%64) | am&j<<(uint(k)%64)) | (int64(uint64(am)>>(uint(k)%64))&j | int64(uint64(am)>>(uint(i)%64))&h | (int64(uint64(am)>>(uint(g)%64))&f | int64(uint64(am)>>(uint(e)%64))))) * fD
	fE = aD<<(uint(e)%64) | aD&f<<(uint(g)%64) | (aD&h<<(uint(i)%64) | aD&j<<(uint(k)%64)) | (int64(uint64(aD)>>(uint(k)%64))&j | int64(uint64(aD)>>(uint(i)%64))&h | (int64(uint64(aD)>>(uint(g)%64))&f | int64(uint64(aD)>>(uint(e)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = base.I64_rotl(bc<<(uint(e)%64)|bc&f<<(uint(g)%64)|(bc&h<<(uint(i)%64)|bc&j<<(uint(k)%64))|(int64(uint64(bc)>>(uint(k)%64))&j|int64(uint64(bc)>>(uint(i)%64))&h|(int64(uint64(bc)>>(uint(g)%64))&f|int64(uint64(bc)>>(uint(e)%64))))^am*fE, am)
	ps = *(*int64)(unsafe.Add(a, uint32(bz)+48))
	aE = fC ^ ps
	bd = (aE<<(uint(e)%64) | aE&f<<(uint(g)%64) | (aE&h<<(uint(i)%64) | aE&j<<(uint(k)%64)) | (int64(uint64(aE)>>(uint(k)%64))&j | int64(uint64(aE)>>(uint(i)%64))&h | (int64(uint64(aE)>>(uint(g)%64))&f | int64(uint64(aE)>>(uint(e)%64))))) * az
	pt = *(*int64)(unsafe.Add(a, uint32(bz)+40))
	aF = aE*aA ^ (bd<<(uint(e)%64) | bd&f<<(uint(g)%64) | (bd&h<<(uint(i)%64) | bd&j<<(uint(k)%64)) | (int64(uint64(bd)>>(uint(k)%64))&j | int64(uint64(bd)>>(uint(i)%64))&h | (int64(uint64(bd)>>(uint(g)%64))&f | int64(uint64(bd)>>(uint(e)%64))))) ^ pt
	be = (aF<<(uint(e)%64) | aF&f<<(uint(g)%64) | (aF&h<<(uint(i)%64) | aF&j<<(uint(k)%64)) | (int64(uint64(aF)>>(uint(k)%64))&j | int64(uint64(aF)>>(uint(i)%64))&h | (int64(uint64(aF)>>(uint(g)%64))&f | int64(uint64(aF)>>(uint(e)%64))))) * az
	an = be<<(uint(e)%64) | be&f<<(uint(g)%64) | (be&h<<(uint(i)%64) | be&j<<(uint(k)%64)) | (int64(uint64(be)>>(uint(k)%64))&j | int64(uint64(be)>>(uint(i)%64))&h | (int64(uint64(be)>>(uint(g)%64))&f | int64(uint64(be)>>(uint(e)%64)))) ^ aF*aA
	bf = (an<<(uint(e)%64) | an&f<<(uint(g)%64) | (an&h<<(uint(i)%64) | an&j<<(uint(k)%64)) | (int64(uint64(an)>>(uint(k)%64))&j | int64(uint64(an)>>(uint(i)%64))&h | (int64(uint64(an)>>(uint(g)%64))&f | int64(uint64(an)>>(uint(e)%64))))) * fD
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = base.I64_rotl(bf<<(uint(e)%64)|bf&f<<(uint(g)%64)|(bf&h<<(uint(i)%64)|bf&j<<(uint(k)%64))|(int64(uint64(bf)>>(uint(k)%64))&j|int64(uint64(bf)>>(uint(i)%64))&h|(int64(uint64(bf)>>(uint(g)%64))&f|int64(uint64(bf)>>(uint(e)%64))))^an*fE, an)
	aG = fC ^ pt
	bg = (aG<<(uint(e)%64) | aG&f<<(uint(g)%64) | (aG&h<<(uint(i)%64) | aG&j<<(uint(k)%64)) | (int64(uint64(aG)>>(uint(k)%64))&j | int64(uint64(aG)>>(uint(i)%64))&h | (int64(uint64(aG)>>(uint(g)%64))&f | int64(uint64(aG)>>(uint(e)%64))))) * az
	aH = pq ^ (aG*aA ^ (bg<<(uint(e)%64) | bg&f<<(uint(g)%64) | (bg&h<<(uint(i)%64) | bg&j<<(uint(k)%64)) | (int64(uint64(bg)>>(uint(k)%64))&j | int64(uint64(bg)>>(uint(i)%64))&h | (int64(uint64(bg)>>(uint(g)%64))&f | int64(uint64(bg)>>(uint(e)%64))))))
	bh = (aH<<(uint(e)%64) | aH&f<<(uint(g)%64) | (aH&h<<(uint(i)%64) | aH&j<<(uint(k)%64)) | (int64(uint64(aH)>>(uint(k)%64))&j | int64(uint64(aH)>>(uint(i)%64))&h | (int64(uint64(aH)>>(uint(g)%64))&f | int64(uint64(aH)>>(uint(e)%64))))) * az
	ao = bh<<(uint(e)%64) | bh&f<<(uint(g)%64) | (bh&h<<(uint(i)%64) | bh&j<<(uint(k)%64)) | (int64(uint64(bh)>>(uint(k)%64))&j | int64(uint64(bh)>>(uint(i)%64))&h | (int64(uint64(bh)>>(uint(g)%64))&f | int64(uint64(bh)>>(uint(e)%64)))) ^ aH*aA
	bi = (ao<<(uint(e)%64) | ao&f<<(uint(g)%64) | (ao&h<<(uint(i)%64) | ao&j<<(uint(k)%64)) | (int64(uint64(ao)>>(uint(k)%64))&j | int64(uint64(ao)>>(uint(i)%64))&h | (int64(uint64(ao)>>(uint(g)%64))&f | int64(uint64(ao)>>(uint(e)%64))))) * fD
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = base.I64_rotl(bi<<(uint(e)%64)|bi&f<<(uint(g)%64)|(bi&h<<(uint(i)%64)|bi&j<<(uint(k)%64))|(int64(uint64(bi)>>(uint(k)%64))&j|int64(uint64(bi)>>(uint(i)%64))&h|(int64(uint64(bi)>>(uint(g)%64))&f|int64(uint64(bi)>>(uint(e)%64))))^ao*fE, ao)
	aI = fC ^ pr
	bj = (aI<<(uint(e)%64) | aI&f<<(uint(g)%64) | (aI&h<<(uint(i)%64) | aI&j<<(uint(k)%64)) | (int64(uint64(aI)>>(uint(k)%64))&j | int64(uint64(aI)>>(uint(i)%64))&h | (int64(uint64(aI)>>(uint(g)%64))&f | int64(uint64(aI)>>(uint(e)%64))))) * az
	aJ = ps ^ (aI*aA ^ (bj<<(uint(e)%64) | bj&f<<(uint(g)%64) | (bj&h<<(uint(i)%64) | bj&j<<(uint(k)%64)) | (int64(uint64(bj)>>(uint(k)%64))&j | int64(uint64(bj)>>(uint(i)%64))&h | (int64(uint64(bj)>>(uint(g)%64))&f | int64(uint64(bj)>>(uint(e)%64))))))
	bk = (aJ<<(uint(e)%64) | aJ&f<<(uint(g)%64) | (aJ&h<<(uint(i)%64) | aJ&j<<(uint(k)%64)) | (int64(uint64(aJ)>>(uint(k)%64))&j | int64(uint64(aJ)>>(uint(i)%64))&h | (int64(uint64(aJ)>>(uint(g)%64))&f | int64(uint64(aJ)>>(uint(e)%64))))) * az
	ap = bk<<(uint(e)%64) | bk&f<<(uint(g)%64) | (bk&h<<(uint(i)%64) | bk&j<<(uint(k)%64)) | (int64(uint64(bk)>>(uint(k)%64))&j | int64(uint64(bk)>>(uint(i)%64))&h | (int64(uint64(bk)>>(uint(g)%64))&f | int64(uint64(bk)>>(uint(e)%64)))) ^ aJ*aA
	bl = (ap<<(uint(e)%64) | ap&f<<(uint(g)%64) | (ap&h<<(uint(i)%64) | ap&j<<(uint(k)%64)) | (int64(uint64(ap)>>(uint(k)%64))&j | int64(uint64(ap)>>(uint(i)%64))&h | (int64(uint64(ap)>>(uint(g)%64))&f | int64(uint64(ap)>>(uint(e)%64))))) * fD
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = base.I64_rotl(bl<<(uint(e)%64)|bl&f<<(uint(g)%64)|(bl&h<<(uint(i)%64)|bl&j<<(uint(k)%64))|(int64(uint64(bl)>>(uint(k)%64))&j|int64(uint64(bl)>>(uint(i)%64))&h|(int64(uint64(bl)>>(uint(g)%64))&f|int64(uint64(bl)>>(uint(e)%64))))^ap*fE, ap)
	ch = b + 176
	qz = m.G0
	db = qz - 16
	m.G0 = db
	if B != 0 {
		goto cX
	}
	qA = 0
	xb = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(ch)+8)) = xb
	xc = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(ch))) = xc
cY:
	m.G0 = db + 16
	xd = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = xd
	xe = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = xe
	xf = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = xf
	xg = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = xg
	xh = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = xh
	xi = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = xi
	goto aF
aw:
	if fT&1 != 0 {
		goto cZ
	}
	i4 = 2
c0:
	da = i4
	goto ax
bZ:
	fV = qs
	goto b0
cZ:
	i4 = 3
	goto c0
cT:
	dT = p1
	goto cU
cX:
	if uint32(B) < 15 {
		goto c1
	}
	if 536870911 < uint32(B) {
		goto c2
	}
	qB = base.I32_div_u_s(B<<3, int32(7))
	ci = int32(1) << (uint(32-base.I32_clz(qB+-1)) % 32)
c3:
	pu = base.I64_extend_i32_u(i7) * base.I64_extend_i32_u(ci)
	if base.I32_wrap_i64(int64(uint64(pu)>>32)) != 0 {
		goto t
	}
	jb = base.I32_wrap_i64(pu)
	if 4294967288 < uint32(jb) {
		goto t
	}
	dU = ci + 8
	jc = (jb + 7) & -8
	bA = dU + jc
	if uint32(bA) < uint32(dU) {
		goto t
	}
	if 2147483640 < uint32(bA) {
		goto t
	}
	if bA != 0 {
		goto c4
	}
	jd = 8
c5:
	je = jd + jc
	if dU == 0 {
		goto c6
	}
	base.MemoryFill(m, je, int32(255), dU)
c6:
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = 0
	jf = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = jf
	*(*int32)(unsafe.Add(a, uint32(ch))) = je
	if uint32(ci) < 9 {
		goto c7
	}
	jg = int32(uint32(ci)>>3) * 7
c8:
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = jg
	goto cY
t:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	i8 = 4
	i9 = 8
	if uint32(B) < uint32(i8) {
		goto c9
	}
	ja = B&i9 + i9
da:
	ci = ja
	goto c3
c9:
	ja = i8
	goto da
c4:
	if 7 < uint32(bA) {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(db)+12)) = 0
	qC = Fn12730(m, db+12, 8, bA)
	a = m.M
	if qC != 0 {
		goto dc
	}
	qD = *(*int32)(unsafe.Add(a, uint32(db)+12))
	fX = qD
dd:
	if fX != 0 {
		jd = fX
		goto c5
	}
dc:
	Fn8571(m, 8, bA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
db:
	qE = Fn12722(m, bA)
	a = m.M
	fX = qE
	goto dd
c7:
	jg = jf
	goto c8
o:
	if dW != jn {
		u = dW
		cl = cB
		cm = cC
		cn = cD
		goto aG
	}
	g9 = O
	ha = u
	goto W
aN:
	Fn10342(m, b+160, mr)
	a = m.M
	ms = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < ms {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = ms + 1
de:
	tM = 0
	y6 = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = y6
	y7 = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = y7
	y8 = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = y8
	y9 = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = y9
	za = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(v))) = za
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	tN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g6 != tN {
		goto aO
	}
	eJ = b + 12
	tO = m.G0
	b1 = tO - 16
	m.G0 = b1
	g7 = 4
	mt = *(*int32)(unsafe.Add(a, uint32(eJ)))
	tP = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	mu = mt << 1
	if uint32(g7) < uint32(mu) {
		goto df
	}
	g8 = g7
dg:
	Fn8635(m, b1+g7, mt, tP, g8, 8, 72)
	a = m.M
	tQ = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if tQ != 1 {
		goto dh
	}
	tR = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	tS = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	Fn8633(m, tR, tS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	mr = aZ
	goto aN
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g4
	eH = b + 448
	ml = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	g5 = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	tF = base.I32_div_u_s(ml-g5, int32(72))
	if ml == g5 {
		goto di
	}
	b0 = g5
	mm = tF
dj:
	Fn9357(m, b0+16)
	a = m.M
	mn = b0 + 56
	tG = *(*int32)(unsafe.Add(a, uint32(mn)))
	if tG == -1 {
		goto dk
	}
	Fn9358(m, mn)
	a = m.M
dk:
	tH = *(*int32)(unsafe.Add(a, uint32(b0)))
	if tH != -1 {
		goto dl
	}
	eI = *(*int32)(unsafe.Add(a, uint32(b0+4)))
	tI = 0
	tJ = *(*int32)(unsafe.Add(a, _consts[0]))
	if tI < tJ {
		goto dm
	}
	Fn8601(m, eI)
	a = m.M
u:
	mq = mm + -1
	if mq != 0 {
		b0 = b0 + 72
		mm = mq
		goto dj
	}
di:
	tK = *(*int32)(unsafe.Add(a, uint32(eH)+8))
	if tK == 0 {
		goto dn
	}
	tL = *(*int32)(unsafe.Add(a, uint32(eH)))
	Fn12725(m, tL)
	a = m.M
dn:
	goto o
do:
	g4 = J + 72
	goto ab
v:
	*(*uint8)(unsafe.Add(a, uint32(l3)+36)) = uint8(jm)
	eG = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = jl
	if eG == 0 {
		goto ac
	}
	mh = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < mh {
		goto ac
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = mi
	if mi != 0 {
		goto ac
	}
	Fn2144(m, eG)
	a = m.M
ac:
	mj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if mj == 0 {
		goto n
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if g3 == 0 {
		goto n
	}
	mk = g3 << 3
	if mk+g3 == -17 {
		goto n
	}
	Fn12726(m, mj-mk+-8)
	a = m.M
	goto n
ad:
	te = *(*int32)(unsafe.Add(a, uint32(u)+68))
	tf = *(*int32)(unsafe.Add(a, uint32(u)+60))
	tg = *(*int32)(unsafe.Add(a, uint32(u)+64))
	Fn10341(m, b+520, te+8, tf, tg, l3)
	a = m.M
	th = *(*int32)(unsafe.Add(a, uint32(b)+520))
	switch th + 1 {
	case 0:
		goto dp
	case 1:
		goto dq
	default:
	case 3:
		goto dr
	}
	y1 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = y1
	y2 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = y2
	y3 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = y3
	y4 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y4
	y5 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y5
	goto v
a:
	td = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if td < 1 {
		goto ds
	}
	Fn9637(m, b+392)
	a = m.M
ds:
	if dW != jn {
		O = S
		u = dW
		cl = Y
		cm = Z
		cn = aa
		aX = ab
		goto aG
	}
	g9 = S
	ha = X
	goto W
ae:
	pG = *(*int64)(unsafe.Add(a, uint32(dm)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(dm)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(dm)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = pI
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = pG
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = pH
	*(*int64)(unsafe.Add(a, uint32(N))) = pI
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = cJ
	sx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if sx == 0 {
		goto dt
	}
	sy = *(*int32)(unsafe.Add(a, uint32(bS+16)))
	sz = *(*int32)(unsafe.Add(a, uint32(bS+20)))
	Fn10336(m, b+40, sy, sz)
	a = m.M
dt:
	gN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if gN != -1 {
		goto du
	}
	ld = 0
	do = ld
	dp = ld
w:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(do)
	gT = *(*int32)(unsafe.Add(a, uint32(u)+56))
	ll = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < ll {
		lm = gT
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(gT))) = ll + 1
	sE = *(*int32)(unsafe.Add(a, uint32(u)+56))
	lm = sE
dv:
	ln = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = lm
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 4895
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ln
	sF = *(*int32)(unsafe.Add(a, uint32(u)+68))
	Fn10252(m, b+448, sF+8, b+368, l3)
	a = m.M
	lo = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if lo == -1 {
		goto dw
	}
	sG = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+36)) = uint8(sG)
	switch lo {
	case 0:
		goto dx
	default:
	case 2:
		goto dy
	}
	yq = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = yq
	yr = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = yr
	ys = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ys
	yt = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = yt
	yu = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = yu
dz:
	Fn10340(m, b+272)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(R)))
	if cJ != 0 {
		goto dA
	}
	if 1073741823 < ev {
		goto x
	}
	lu = ev + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = lu
	if lu == 0 {
		goto aQ
	}
x:
	goto v
aR:
	rQ = 0
	rR = *(*int32)(unsafe.Add(a, _consts[0]))
	if rR <= rQ {
		goto dB
	}
	G = *(*int32)(unsafe.Add(a, uint32(u)+56))
	gy = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gy {
		gz = gy
		goto dC
	}
	ky = gy + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = ky
	gz = ky
dC:
	kz = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if kz == -1 {
		dl = u
		goto y
	}
	if kz != 1 {
		dl = u
		goto y
	}
	rS = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dk = *(*int32)(unsafe.Add(a, uint32(u)+64))
	if rS != dk {
		dl = u
		goto y
	}
	rT = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+60))
	gA = 0
	if dk == gA {
		gD = gA
		goto aS
	}
	gB = rT
	gC = a0
	kA = dk
dD:
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(gB))))
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(gC))))
	if kB != kC {
		goto dE
	}
	kD = 1
	kE = kA + -1
	if kE != 0 {
		gB = gB + kD
		gC = gC + kD
		kA = kE
		goto dD
	}
	gD = gA
aS:
	if gD != 0 {
		dl = a0
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = kx
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dj
	kF = gw * 72
	cH = dj + kF
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cH
	if gw == 0 {
		gL = dj
		goto af
	}
	H = dj
	kG = kF
dF:
	ek = *(*int32)(unsafe.Add(a, uint32(H+56)))
	if ek == -2 {
		goto dG
	}
	x9 = *(*int64)(unsafe.Add(a, uint32(H+60)))
	*(*int64)(unsafe.Add(a, uint32(jt))) = x9
	rU = *(*int32)(unsafe.Add(a, uint32(H+68)))
	*(*int32)(unsafe.Add(a, uint32(jt)+8)) = rU
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ek
	ya = *(*int64)(unsafe.Add(a, uint32(H)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ya
	yb = *(*int64)(unsafe.Add(a, uint32(H)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = yb
	yc = *(*int64)(unsafe.Add(a, uint32(H)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = yc
	yd = *(*int64)(unsafe.Add(a, uint32(H)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = yd
	ye = *(*int64)(unsafe.Add(a, uint32(H)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ye
	yf = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = yf
	yg = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = yg
	rV = 0
	rW = *(*int32)(unsafe.Add(a, _consts[0]))
	if rW <= rV {
		goto dH
	}
	kH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < kH {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = kH + 1
dI:
	if ek == -1 {
		goto dJ
	}
	gE = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if gE != ek {
		goto aT
	}
	el = b + 144
	rX = m.G0
	bN = rX - 16
	m.G0 = bN
	gF = 4
	kI = *(*int32)(unsafe.Add(a, uint32(el)))
	rY = *(*int32)(unsafe.Add(a, uint32(el)+4))
	kJ = kI << 1
	if uint32(gF) < uint32(kJ) {
		goto dK
	}
	gG = gF
dL:
	Fn8635(m, bN+gF, kI, rY, gG, 8, 16)
	a = m.M
	rZ = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if rZ != 1 {
		goto dM
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	r1 = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	Fn8633(m, r0, r1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	x4 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = x4
	x5 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = x5
	x6 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = x6
	x7 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x7
	x8 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x8
	goto v
aV:
	pD = *(*int64)(unsafe.Add(a, uint32(ej)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(ej)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(ej)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = pF
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = pD
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = pE
	*(*int64)(unsafe.Add(a, uint32(N))) = pF
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = kw
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = kv
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 1
	goto aU
cJ:
	x1 = *(*int64)(unsafe.Add(a, uint32(f1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = x1
	x2 = *(*int64)(unsafe.Add(a, uint32(f1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x2
	x3 = *(*int64)(unsafe.Add(a, uint32(f1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = x3
	rO = *(*int32)(unsafe.Add(a, uint32(b)+452))
	rP = *(*int32)(unsafe.Add(a, uint32(b)+448))
	ej = b + 320
	kv = rP
	kw = rO
	goto aV
s:
	if ef != 0 {
		goto ad
	}
	bJ = b + 176
	rE = m.G0
	W = rE - 64
	m.G0 = W
	cE = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	kl = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < kl {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = kl + 1
dN:
	km = 0
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = km
	gp = Fn1799(m, t, cE, W+12)
	a = m.M
	if gp < km {
		goto dO
	}
	rF = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if gp != 0 {
		goto dP
	}
	kn = 0
dQ:
	eg = kn
aW:
	ko = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ko {
		goto aX
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = kp
	if kp != 0 {
		goto aX
	}
	Fn2144(m, cE)
	a = m.M
aX:
	if -1 < gp {
		goto dR
	}
	eh = W + 24
	xU = *(*int64)(unsafe.Add(a, uint32(eh)+24))
	*(*int64)(unsafe.Add(a, uint32(bJ)+32)) = xU
	xV = *(*int64)(unsafe.Add(a, uint32(eh)+16))
	*(*int64)(unsafe.Add(a, uint32(bJ)+24)) = xV
	xW = *(*int64)(unsafe.Add(a, uint32(eh)+8))
	*(*int64)(unsafe.Add(a, uint32(bJ)+16)) = xW
	xX = *(*int64)(unsafe.Add(a, uint32(eh)))
	*(*int64)(unsafe.Add(a, uint32(bJ)+8)) = xX
	gs = 1
aY:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gs
	m.G0 = W + 64
	rL = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if rL != 0 {
		goto dS
	}
	ku = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if ku == 0 {
		goto ad
	}
	Fn10251(m, b+176, ku)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+180))
	gu = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if gu != -1 {
		goto dT
	}
	if ei == 2 {
		goto ad
	}
	R = gt
	dm = b + 392
	cJ = ei
	bS = aZ
	bT = cB
	bU = cC
	bV = cD
	goto ae
cC:
	jy = u + 32
	jz = 0
	jA = base.B2i32(jp == jz) & base.B2i32(f2 != jz)
	if uint32(da) < 2 {
		aZ = jy
		ef = jA
		cB = cl
		cC = cm
		cD = cn
		goto s
	}
	f3 = f2
	f4 = jy
	f5 = jA
	f6 = u + 4
	goto cD
dU:
	aZ = f4
	ef = f5
	cB = gl
	cC = gm
	cD = gn
	goto s
cG:
	qS = 0
	qT = *(*int32)(unsafe.Add(a, _consts[50]))
	jQ = qT + 88
	cq = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = qS
	if cq == 0 {
		goto dV
	}
	qU = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	qV = *(*int32)(unsafe.Add(a, _consts[5]))
	if qV == 2 {
		goto dW
	}
	qW = 0
	qX = m.G0
	cr = qX - 16
	m.G0 = cr
	jR = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = qW
	jS = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cr)+12)) = jS
	*(*int32)(unsafe.Add(a, uint32(cr)+8)) = jR
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = b + 687
	qY = *(*int32)(unsafe.Add(a, _consts[5]))
	if qY != 2 {
		goto dX
	}
	Fn4273(m, jS)
	a = m.M
	qZ = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = jR
	q0 = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if q0 == qZ {
		goto aZ
	}
	Fn8563(m)
	a = m.M
aZ:
	m.G0 = cr + 16
dW:
	q1 = *(*int32)(unsafe.Add(a, _consts[6]))
	if qU == q1 {
		goto dY
	}
	jT = 0
	q2 = m.G0
	jU = 48
	D = q2 - jU
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = cq
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+8)) = uint8(jT)
	*(*uint8)(unsafe.Add(a, uint32(D)+36)) = uint8(jT)
	q3 = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+47)) = uint8(q3)
	Fn11411(m, D+36, D+47)
	a = m.M
	xj = *(*int64)(unsafe.Add(a, uint32(D)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = xj
	xk = *(*int64)(unsafe.Add(a, uint32(D)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = xk
	xl = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = xl
	xm = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(v))) = xm
	m.G0 = D + jU
	xn = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = xn
	xo = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = xo
	xp = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = xp
	xq = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = xq
	d0 = cq
	goto aI
Y:
	qK = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if qK != 20225472 {
		goto dZ
	}
	jC = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	if jC != -1 {
		jL = jC
		goto a0
	}
dZ:
	jD = Fn2165(m, ah)
	a = m.M
	if jD != -1 {
		jL = jD
		goto a0
	}
	co = Fn4125(m)
	a = m.M
	qL = *(*int32)(unsafe.Add(a, uint32(co+4)))
	jE = *(*int32)(unsafe.Add(a, _consts[49]))
	if qL == jE {
		goto d0
	}
	Fn4105(m, co)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(ga))) = 0
	cp = -1
	goto aH
a0:
	qP = Fn1781(m, t, ah, jL, bC+12)
	a = m.M
	if qP != -3 {
		goto d1
	}
	dX = 0
	dY = -1
ah:
	*(*int32)(unsafe.Add(a, uint32(ga))) = dX
	cp = dY
	goto aH
d0:
	jF = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if jF != 20193232 {
		goto d2
	}
	jH = 17036955
	jI = jE
d3:
	*(*int32)(unsafe.Add(a, uint32(bC))) = ah
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = co
	qO = Fn4103(m, jI, jH, bC)
	a = m.M
	jJ = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < jJ {
		goto ag
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = jK
	if jK != 0 {
		goto ag
	}
	Fn2144(m, co)
	a = m.M
	goto ag
d2:
	qM = Fn2627(m, jF, 20193232)
	a = m.M
	if qM != 0 {
		goto d4
	}
	jG = 17036996
d5:
	qN = *(*int32)(unsafe.Add(a, _consts[49]))
	jH = jG
	jI = qN
	goto d3
d4:
	jG = 17036955
	goto d5
d1:
	dc = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	if dc == 0 {
		jM = 0
		dX = jM
		dY = jM
		goto ah
	}
	jN = 1
	jO = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < jO {
		dX = dc
		dY = jN
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = jO + 1
	dX = dc
	dY = jN
	goto ah
cH:
	jP = qR
	goto cI
dY:
	Fn8570(m, cq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dV:
	cs = b + 448
	dZ = Fn12722(m, 8)
	a = m.M
	if dZ != 0 {
		goto d6
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dX:
	Fn11406(m, cr+4)
	a = m.M
	goto aZ
d7:
	d0 = cq
	goto aI
d6:
	*(*int32)(unsafe.Add(a, uint32(dZ)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(dZ))) = 19765396
	jV = 0
	*(*uint8)(unsafe.Add(a, uint32(cs)+28)) = uint8(jV)
	*(*int32)(unsafe.Add(a, uint32(cs)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(cs)+20)) = dZ
	*(*int32)(unsafe.Add(a, uint32(cs)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(cs)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(cs))) = uint8(jV)
	goto d7
aK:
	kk = bB + 24
	if kk != f6+f3*24 {
		bB = kk
		f7 = gl
		f8 = gm
		f9 = gn
		goto cE
	}
	goto dU
d8:
	gl = bG
	gm = bH
	gn = bI
	goto aK
j:
	ki = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ki {
		goto a1
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = kj
	if kj != 0 {
		goto a1
	}
	Fn2144(m, A)
	a = m.M
a1:
	if bF != 0 {
		gc = gc + -16
		A = bF
		ct = ct + 16
		cu = bG
		cv = bH
		cw = bI
		goto cK
	}
	goto d8
aL:
	kd = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < kd {
		goto a2
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ke
	if ke != 0 {
		goto a2
	}
	Fn2144(m, bD)
	a = m.M
a2:
	if d9 == 0 {
		goto d9
	}
	bF = d9
	bG = aY
	bH = bE
	bI = Q
	goto j
ea:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	kb = b + 320
	rw = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(rw)+84))
	if ec&268435456 == 0 {
		goto ec
	}
	R = A
	dm = kb
	cJ = 0
	bS = bB
	bT = cu
	bU = cv
	bV = cw
	goto ae
cN:
	xr = int64(*(*uint32)(unsafe.Add(a, uint32(ct+4))))
	cf = 0 - xr
	if 1029 < uint64(cf+5) {
		goto ed
	}
	cy = base.I32_wrap_i64(cf)<<4 + 20252432
z:
	if cy == 0 {
		goto eb
	}
	bD = cy
	goto aa
cM:
	c5 = int64(*(*uint32)(unsafe.Add(a, uint32(ct+4))))
	if 1024 < uint64(c5) {
		goto ee
	}
	cx = base.I32_wrap_i64(c5)<<4 + 20252432
A:
	if cx != 0 {
		bD = cx
		goto aa
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ee:
	if 1073741823 < uint64(c5) {
		goto ef
	}
	q9 = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[26]))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[85])))
	if d3 == q9 {
		goto eg
	}
	ra = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[85]))) = ra
	rb = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[86]))) = rb + -1
	Fn2197(m, d3)
	a = m.M
	d4 = d3
eh:
	*(*int32)(unsafe.Add(a, uint32(d4+12))) = base.I32_wrap_i64(c5)
	j0 = 8
	*(*int32)(unsafe.Add(a, uint32(d4+j0))) = j0
	cx = d4
	goto A
ef:
	if uint64(c5) < 1152921504606846976 {
		goto ei
	}
	j1 = 3
ej:
	ge = Fn1646(m, j1)
	a = m.M
	if ge != 0 {
		goto ek
	}
	cx = 0
	goto A
eg:
	de = Fn2372(m, 16)
	a = m.M
	if de == 0 {
		rc = Fn4137(m)
		a = m.M
		cx = 0
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(de+4))) = 20189268
	jZ = *(*int32)(unsafe.Add(a, _consts[87]))
	if 1073741823 < jZ {
		goto el
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = jZ + 1
el:
	Fn2197(m, de)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(de+8))) = 1
	d4 = de
	goto eh
ek:
	is = c5
	gf = ge + 12
em:
	*(*int32)(unsafe.Add(a, uint32(gf))) = base.I32_wrap_i64(is) & 1073741823
	pv = int64(uint64(is) >> 30)
	if pv != 0 {
		is = pv
		gf = gf + 4
		goto em
	}
	cx = ge
	goto A
ei:
	j1 = 2
	goto ej
ed:
	if 2147483646 < uint64(cf+1073741823) {
		goto en
	}
	rd = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[26]))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[85])))
	if d6 == rd {
		goto eo
	}
	re = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[85]))) = re
	rf = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[86]))) = rf + -1
	Fn2197(m, d6)
	a = m.M
	d7 = d6
ep:
	gg = base.I32_wrap_i64(cf)
	j3 = gg >> 31
	*(*int32)(unsafe.Add(a, uint32(d7+12))) = gg ^ j3 - j3
	j4 = 8
	*(*int32)(unsafe.Add(a, uint32(d7+j4))) = int32(uint32(gg)>>30)&2 | j4
	cy = d7
	goto z
en:
	pw = cf >> 63
	px = cf ^ pw - pw
	if uint64(px) < 1152921504606846976 {
		goto eq
	}
	gh = 3
er:
	d8 = Fn1646(m, gh)
	a = m.M
	if d8 != 0 {
		goto es
	}
	cy = 0
	goto z
eo:
	df = Fn2372(m, 16)
	a = m.M
	if df == 0 {
		rg = Fn4137(m)
		a = m.M
		cy = 0
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(df+4))) = 20189268
	j2 = *(*int32)(unsafe.Add(a, _consts[87]))
	if 1073741823 < j2 {
		goto et
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = j2 + 1
et:
	Fn2197(m, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(df+8))) = 1
	d7 = df
	goto ep
es:
	*(*int32)(unsafe.Add(a, uint32(d8+8))) = gh<<3 | base.I32_wrap_i64(int64(uint64(cf)>>62))&2
	gi = d8 + 12
	it = px
eu:
	*(*int32)(unsafe.Add(a, uint32(gi))) = base.I32_wrap_i64(it) & 1073741823
	py = int64(uint64(it) >> 30)
	if py != 0 {
		gi = gi + 4
		it = py
		goto eu
	}
	cy = d8
	goto z
eq:
	gh = 2
	goto er
a3:
	rt = *(*int32)(unsafe.Add(a, uint32(b)+536))
	ru = *(*int32)(unsafe.Add(a, uint32(b)+540))
	rv = *(*int32)(unsafe.Add(a, uint32(b)+544))
	aY = ru
	bE = rt
	Q = rv
	goto aL
cO:
	cA = b + 520
	eb = Fn12722(m, 8)
	a = m.M
	if eb != 0 {
		goto ev
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	Fn11406(m, cz+4)
	a = m.M
	goto aM
cR:
	j8 = 0
	rr = m.G0
	j9 = 48
	E = rr - j9
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = ea
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(E)+8)) = uint8(j8)
	*(*uint8)(unsafe.Add(a, uint32(E)+36)) = uint8(j8)
	rs = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+47)) = uint8(rs)
	Fn11411(m, E+36, E+47)
	a = m.M
	xs = *(*int64)(unsafe.Add(a, uint32(E)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = xs
	xt = *(*int64)(unsafe.Add(a, uint32(E)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = xt
	xu = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = xu
	xv = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(v))) = xv
	m.G0 = E + j9
	xw = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = xw
	xx = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = xx
	xy = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = xy
	xz = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = xz
	goto a3
ev:
	*(*int32)(unsafe.Add(a, uint32(eb)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(eb))) = 19765396
	ka = 0
	*(*uint8)(unsafe.Add(a, uint32(cA)+28)) = uint8(ka)
	*(*int32)(unsafe.Add(a, uint32(cA)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(cA)+20)) = eb
	*(*int32)(unsafe.Add(a, uint32(cA)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(cA)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(cA))) = uint8(ka)
	goto a3
ec:
	dg = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < dg {
		ed = ec
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = dg + 1
	if dg == 1073741823 {
		ed = ec
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = dg
	if dg != 0 {
		ed = ec
		goto ai
	}
	Fn2144(m, 20225472)
	a = m.M
	rx = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ry = *(*int32)(unsafe.Add(a, uint32(rx)+84))
	ed = ry
ai:
	if ed&536870912 != 0 {
		R = A
		dm = kb
		cJ = 1
		bS = bB
		bT = cu
		bU = cv
		bV = cw
		goto ae
	}
	dh = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < dh {
		goto aj
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = dh + 1
	if dh == 1073741823 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = dh
	if dh != 0 {
		goto aj
	}
	Fn2144(m, 20190240)
	a = m.M
aj:
	P = Fn12723(m, 72)
	a = m.M
	if P == 0 {
		goto ea
	}
	di = *(*int32)(unsafe.Add(a, uint32(A)))
	if di < 1073741824 {
		goto ew
	}
	rz = 0
	xA = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = xA
	xB = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = xB
	xC = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = xC
	xD = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = xD
	xE = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(v))) = xE
ak:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = A
	kc = -1
	*(*int32)(unsafe.Add(a, uint32(P))) = kc
	xK = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = xK
	xL = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = xL
	xM = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = xM
	xN = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(P)+32)) = xN
	xO = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(P)+40)) = xO
	xP = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(P)+48)) = xP
	*(*int32)(unsafe.Add(a, uint32(P)+56)) = kc
	xQ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = xQ
	xR = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = xR
	pz = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = pz
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = pz
	xS = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = xS
	xT = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(N))) = xT
	gj = 1
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = gj
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 4294967296
	dj = P
	kx = gj
	gw = gj
	gx = cu
	bK = cv
	bL = cw
	bM = aX
	goto aR
ew:
	*(*int32)(unsafe.Add(a, uint32(A))) = di + 1
	rA = 0
	xF = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(v))) = xF
	xG = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = xG
	xH = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = xH
	xI = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = xI
	xJ = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = xJ
	if di == 1073741823 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = di
	if di != 0 {
		goto ak
	}
	Fn2144(m, A)
	a = m.M
	goto ak
d9:
	if bE == 0 {
		bF = d9
		bG = aY
		bH = bE
		bI = Q
		goto j
	}
	if aY == 0 {
		goto ex
	}
	kf = *(*int32)(unsafe.Add(a, uint32(Q)))
	if kf == 0 {
		goto ey
	}
	m.T0[kf].(func(*base.Module, int32))(m, aY)
	a = m.M
ey:
	rB = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if rB == 0 {
		bF = gd
		bG = aY
		bH = bE
		bI = Q
		goto j
	}
	Fn12726(m, aY)
	a = m.M
	bF = gd
	bG = aY
	bH = bE
	bI = Q
	goto j
ex:
	rC = 0
	rD = *(*int32)(unsafe.Add(a, _consts[0]))
	if rC < rD {
		goto ez
	}
	Fn8601(m, Q)
	a = m.M
	ee = 0
al:
	bF = 0
	bG = ee
	bH = bE
	bI = Q
	goto j
ez:
	gk = 0
	kg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < kg {
		ee = gk
		goto al
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = kh
	if kh != 0 {
		ee = gk
		goto al
	}
	Fn2144(m, Q)
	a = m.M
	ee = gk
	goto al
dO:
	cF = Fn4125(m)
	a = m.M
	if cF == 0 {
		goto eA
	}
	rG = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	rH = *(*int32)(unsafe.Add(a, _consts[5]))
	if rH == 2 {
		goto eB
	}
	Fn8564(m, W+63)
	a = m.M
eB:
	rI = *(*int32)(unsafe.Add(a, _consts[6]))
	if rG == rI {
		goto eC
	}
	Fn8565(m, W+24, cF)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = 1
	eg = cF
	goto aW
dP:
	kn = rF
	goto dQ
eC:
	Fn8570(m, cF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eA:
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = 0
	Fn8566(m, W+24)
	a = m.M
	eg = cF
	goto aW
dR:
	if eg == 0 {
		goto eD
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	rK = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	gq = rK
	cG = eg
	gr = rJ << 4
eE:
	if gr == 0 {
		goto eF
	}
	kq = Fn8993(m, gq, cG)
	a = m.M
	kr = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < kr {
		goto a4
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = ks
	if ks != 0 {
		goto a4
	}
	Fn2144(m, cG)
	a = m.M
a4:
	if kq != 0 {
		gq = gq + 16
		cG = kq
		gr = gr + -16
		goto eE
	}
eD:
	kt = 0
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = kt
	gs = kt
	goto aY
eF:
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = cG
	gs = 0
	goto aY
dT:
	pA = *(*int64)(unsafe.Add(a, uint32(cj)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(cj)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(cj)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = pC
	gv = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = pC
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = pB
	*(*int64)(unsafe.Add(a, uint32(N))) = pA
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = gv
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = gt
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = gu
	if gu == 0 {
		dj = gt
		kx = ei
		gw = gv
		gx = cB
		bK = cC
		bL = cD
		bM = gv
		goto aR
	}
	goto aU
dS:
	xY = *(*int64)(unsafe.Add(a, uint32(cj)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = xY
	xZ = *(*int64)(unsafe.Add(a, uint32(cj)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = xZ
	x0 = *(*int64)(unsafe.Add(a, uint32(cj)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = x0
	rM = *(*int32)(unsafe.Add(a, uint32(b)+188))
	rN = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ej = b + 392
	kv = rN
	kw = rM
	goto aV
y:
	sl = 0
	sm = *(*int32)(unsafe.Add(a, _consts[0]))
	if sl < sm {
		goto eG
	}
	Fn8601(m, G)
	a = m.M
	kY = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	kZ = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	if kZ == 0 {
		goto eH
	}
	k0 = kZ
	bQ = kY
eI:
	Fn9357(m, bQ+16)
	a = m.M
	k1 = bQ + 56
	sn = *(*int32)(unsafe.Add(a, uint32(k1)))
	if sn == -1 {
		goto eJ
	}
	Fn9358(m, k1)
	a = m.M
eJ:
	so = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if so != -1 {
		goto eK
	}
	eq = *(*int32)(unsafe.Add(a, uint32(bQ+4)))
	sp = 0
	sq = *(*int32)(unsafe.Add(a, _consts[0]))
	if sp < sq {
		goto eL
	}
	Fn8601(m, eq)
	a = m.M
B:
	k4 = k0 + -1
	if k4 != 0 {
		k0 = k4
		bQ = bQ + 72
		goto eI
	}
eH:
	sr = *(*int32)(unsafe.Add(a, uint32(ck)))
	if sr == 0 {
		goto eM
	}
	Fn12725(m, kY)
	a = m.M
eM:
	S = O
	X = dl
	Y = gx
	Z = bK
	aa = bL
	ab = bM
	goto a
eN:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dH:
	Fn8594(m, 19765812, 145, 19619776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dB:
	Fn8594(m, 19765812, 145, 19619776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	gD = kB - kC
	goto aS
af:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gL
	eo = b + 176
	kQ = *(*int32)(unsafe.Add(a, uint32(eo)+12))
	gM = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	sc = base.I32_div_u_s(kQ-gM, int32(72))
	if kQ == gM {
		goto eO
	}
	bP = gM
	kR = sc
eP:
	Fn9357(m, bP+16)
	a = m.M
	kS = bP + 56
	sd = *(*int32)(unsafe.Add(a, uint32(kS)))
	if sd == -1 {
		goto eQ
	}
	Fn9358(m, kS)
	a = m.M
eQ:
	se = *(*int32)(unsafe.Add(a, uint32(bP)))
	if se != -1 {
		goto eR
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bP+4)))
	sf = 0
	sg = *(*int32)(unsafe.Add(a, _consts[0]))
	if sf < sg {
		goto eS
	}
	Fn8601(m, ep)
	a = m.M
C:
	kV = kR + -1
	if kV != 0 {
		bP = bP + 72
		kR = kV
		goto eP
	}
eO:
	sh = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	if sh == 0 {
		goto eT
	}
	si = *(*int32)(unsafe.Add(a, uint32(eo)))
	Fn12725(m, si)
	a = m.M
eT:
	sj = 0
	sk = *(*int32)(unsafe.Add(a, _consts[0]))
	if sj < sk {
		goto eU
	}
	Fn8601(m, G)
	a = m.M
	S = O
	X = a0
	Y = cH
	Z = bK
	aa = bL
	ab = bM
	goto a
dG:
	gL = H + 72
	goto af
eV:
	gL = cH
	goto af
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kM
	gH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	r4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if gH != r4 {
		goto a6
	}
	en = b + 12
	r5 = m.G0
	bO = r5 - 16
	m.G0 = bO
	gI = 4
	kN = *(*int32)(unsafe.Add(a, uint32(en)))
	r6 = *(*int32)(unsafe.Add(a, uint32(en)+4))
	kO = kN << 1
	if uint32(gI) < uint32(kO) {
		goto eW
	}
	gJ = gI
eX:
	Fn8635(m, bO+gI, kN, r6, gJ, 8, 72)
	a = m.M
	r7 = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	if r7 != 1 {
		goto eY
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	r9 = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	Fn8633(m, r8, r9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dJ:
	cI = Fn12723(m, 48)
	a = m.M
	if cI == 0 {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(cI)+12)) = dk
	*(*int32)(unsafe.Add(a, uint32(cI)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = G
	kL = 1
	*(*int32)(unsafe.Add(a, uint32(cI))) = kL
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 3
	kM = kL
	goto a5
aT:
	r3 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	em = r3 + gE<<4
	*(*int32)(unsafe.Add(a, uint32(em)+12)) = dk
	*(*int32)(unsafe.Add(a, uint32(em)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(em)+4)) = G
	kK = 1
	*(*int32)(unsafe.Add(a, uint32(em))) = kK
	kM = gE + kK
	goto a5
dK:
	gG = kJ
	goto dL
dM:
	r2 = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	*(*int32)(unsafe.Add(a, uint32(el))) = gG
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = r2
	m.G0 = bN + 16
	goto aT
a6:
	gK = 72
	sb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, sb+gH*gK, b+88, gK)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gH + 1
	kP = kG + -72
	if kP != 0 {
		H = H + gK
		kG = kP
		goto dF
	}
	goto eV
eW:
	gJ = kO
	goto eX
eY:
	sa = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	*(*int32)(unsafe.Add(a, uint32(en))) = gJ
	*(*int32)(unsafe.Add(a, uint32(en)+4)) = sa
	m.G0 = bO + 16
	goto a6
eR:
	Fn9645(m, bP)
	a = m.M
	goto C
eS:
	kT = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < kT {
		goto C
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = kU
	if kU != 0 {
		goto C
	}
	Fn2144(m, ep)
	a = m.M
	goto C
eU:
	kW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < kW {
		S = O
		X = a0
		Y = cH
		Z = bK
		aa = bL
		ab = bM
		goto a
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = kX
	if kX != 0 {
		S = O
		X = a0
		Y = cH
		Z = bK
		aa = bL
		ab = bM
		goto a
	}
	Fn2144(m, G)
	a = m.M
	S = O
	X = a0
	Y = cH
	Z = bK
	aa = bL
	ab = bM
	goto a
eG:
	if 1073741823 < gz {
		goto a7
	}
	k5 = gz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = k5
	if k5 != 0 {
		goto a7
	}
	Fn2144(m, G)
	a = m.M
a7:
	k6 = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	k7 = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	if k7 == 0 {
		goto eZ
	}
	k8 = k7
	bR = k6
e0:
	Fn9357(m, bR+16)
	a = m.M
	k9 = bR + 56
	ss = *(*int32)(unsafe.Add(a, uint32(k9)))
	if ss == -1 {
		goto e1
	}
	Fn9358(m, k9)
	a = m.M
e1:
	st = *(*int32)(unsafe.Add(a, uint32(bR)))
	if st != -1 {
		goto e2
	}
	er = *(*int32)(unsafe.Add(a, uint32(bR+4)))
	su = 0
	sv = *(*int32)(unsafe.Add(a, _consts[0]))
	if su < sv {
		goto e3
	}
	Fn8601(m, er)
	a = m.M
D:
	lc = k8 + -1
	if lc != 0 {
		k8 = lc
		bR = bR + 72
		goto e0
	}
eZ:
	sw = *(*int32)(unsafe.Add(a, uint32(ck)))
	if sw == 0 {
		goto e4
	}
	Fn12725(m, k6)
	a = m.M
e4:
	S = O
	X = dl
	Y = gx
	Z = bK
	aa = bL
	ab = bM
	goto a
eK:
	Fn9645(m, bQ)
	a = m.M
	goto B
eL:
	k2 = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < k2 {
		goto B
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = k3
	if k3 != 0 {
		goto B
	}
	Fn2144(m, eq)
	a = m.M
	goto B
e2:
	Fn9645(m, bR)
	a = m.M
	goto D
e3:
	la = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < la {
		goto D
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = lb
	if lb != 0 {
		goto D
	}
	Fn2144(m, er)
	a = m.M
	goto D
du:
	a1 = *(*int32)(unsafe.Add(a, uint32(bS+20)))
	if a1 == 0 {
		goto e5
	}
	sA = *(*int32)(unsafe.Add(a, uint32(bS+16)))
	dn = Fn12723(m, a1)
	a = m.M
	if dn != 0 {
		goto e6
	}
	Fn8571(m, 1, a1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	do = fU
	dp = 1
	goto w
e6:
	if a1 == 0 {
		goto e7
	}
	base.MemoryCopy(m, dn, sA, a1)
e7:
	if gN != 0 {
		goto e8
	}
	sC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if a1 == sC {
		goto e9
	}
e8:
	Fn12726(m, dn)
	a = m.M
	le = 0
	do = le
	dp = le
	goto w
e5:
	gO = 0
	sB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if gN|sB == gO {
		goto a8
	}
	do = gO
	dp = gO
	goto w
e9:
	sD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	gP = 0
	if a1 == gP {
		gS = gP
		goto a9
	}
	gQ = dn
	gR = sD
	lf = a1
fa:
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(gQ))))
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(gR))))
	if lg != lh {
		goto fb
	}
	li = 1
	lj = lf + -1
	if lj != 0 {
		gQ = gQ + li
		gR = gR + li
		lf = lj
		goto fa
	}
	gS = gP
a9:
	Fn12726(m, dn)
	a = m.M
	lk = 0
	if gS != 0 {
		do = lk
		dp = lk
		goto w
	}
	goto a8
fb:
	gS = lg - lh
	goto a9
E:
	eA = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = ln
	if eA == 0 {
		goto am
	}
	lR = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < lR {
		goto am
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = lS
	if lS != 0 {
		goto am
	}
	Fn2144(m, eA)
	a = m.M
am:
	eB = *(*int32)(unsafe.Add(a, uint32(R)))
	if cJ != 0 {
		goto fc
	}
	if 1073741823 < eB {
		S = a2
		X = u
		Y = bT
		Z = bU
		aa = bV
		ab = aX
		goto a
	}
	lT = eB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = lT
	if lT == 0 {
		goto ba
	}
	S = a2
	X = u
	Y = bT
	Z = bU
	aa = bV
	ab = aX
	goto a
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = sO
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = dr
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dr
	lE = lw * 72
	lF = dr + lE
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = lF
	if lw == 0 {
		gY = dr
		goto an
	}
	I = dr
	lG = lE
fd:
	lH = *(*int32)(unsafe.Add(a, uint32(I+56)))
	if lH == -2 {
		goto fe
	}
	yv = *(*int64)(unsafe.Add(a, uint32(I+60)))
	*(*int64)(unsafe.Add(a, uint32(js))) = yv
	sV = *(*int32)(unsafe.Add(a, uint32(I+68)))
	*(*int32)(unsafe.Add(a, uint32(js)+8)) = sV
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = lH
	yw = *(*int64)(unsafe.Add(a, uint32(I)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = yw
	yx = *(*int64)(unsafe.Add(a, uint32(I)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = yx
	yy = *(*int64)(unsafe.Add(a, uint32(I)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = yy
	yz = *(*int64)(unsafe.Add(a, uint32(I)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = yz
	yA = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = yA
	yB = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = yB
	yC = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = yC
	sW = *(*int32)(unsafe.Add(a, uint32(u)+60))
	sX = *(*int32)(unsafe.Add(a, uint32(u)+64))
	Fn10339(m, b+176, bS, b+520, jq&1, sW, sX)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	sY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if gU != sY {
		goto bc
	}
	ex = b + 12
	sZ = m.G0
	bX = sZ - 16
	m.G0 = bX
	gV = 4
	lI = *(*int32)(unsafe.Add(a, uint32(ex)))
	s0 = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	lJ = lI << 1
	if uint32(gV) < uint32(lJ) {
		goto ff
	}
	gW = gV
fg:
	Fn8635(m, bX+gV, lI, s0, gW, 8, 72)
	a = m.M
	s1 = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if s1 != 1 {
		goto fh
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	s3 = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	Fn8633(m, s2, s3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dy:
	Fn9637(m, b+448)
	a = m.M
	a2 = O
	goto E
dx:
	lw = *(*int32)(unsafe.Add(a, uint32(b)+460))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+456))
	sO = *(*int32)(unsafe.Add(a, uint32(b)+452))
	if dp == 0 {
		goto bb
	}
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(u)+72)))
	if sP != 0 {
		goto bb
	}
	lx = *(*int32)(unsafe.Add(a, uint32(f0)+4))
	ly = *(*int32)(unsafe.Add(a, uint32(f0)+8))
	if ly == 0 {
		goto fi
	}
	lz = ly
	bW = lx
fj:
	Fn9357(m, bW+16)
	a = m.M
	lA = bW + 56
	sQ = *(*int32)(unsafe.Add(a, uint32(lA)))
	if sQ == -1 {
		goto fk
	}
	Fn9358(m, lA)
	a = m.M
fk:
	sR = *(*int32)(unsafe.Add(a, uint32(bW)))
	if sR != -1 {
		goto fl
	}
	ew = *(*int32)(unsafe.Add(a, uint32(bW+4)))
	sS = 0
	sT = *(*int32)(unsafe.Add(a, _consts[0]))
	if sS < sT {
		goto fm
	}
	Fn8601(m, ew)
	a = m.M
F:
	lD = lz + -1
	if lD != 0 {
		lz = lD
		bW = bW + 72
		goto fj
	}
fi:
	sU = *(*int32)(unsafe.Add(a, uint32(f0)))
	if sU == 0 {
		goto fn
	}
	Fn12725(m, lx)
	a = m.M
fn:
	a2 = O
	goto E
dw:
	dq = b + 176
	sH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(u)+56))
	es = *(*int32)(unsafe.Add(a, uint32(b)+452))
	sI = m.G0
	cL = sI - 48
	m.G0 = cL
	lp = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < lp {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = lp + 1
fo:
	sJ = Fn1807(m, sH, cK, es)
	a = m.M
	if -1 < sJ {
		pJ = 0
		goto fp
	}
	et = Fn4125(m)
	a = m.M
	if et == 0 {
		goto fq
	}
	sK = *(*int32)(unsafe.Add(a, uint32(et)+4))
	sL = *(*int32)(unsafe.Add(a, _consts[5]))
	if sL == 2 {
		goto fr
	}
	Fn8564(m, cL+47)
	a = m.M
fr:
	sM = *(*int32)(unsafe.Add(a, _consts[6]))
	if sK == sM {
		goto fs
	}
	Fn8565(m, cL+8, et)
	a = m.M
ft:
	eu = cL + 8
	yh = *(*int64)(unsafe.Add(a, uint32(eu)+24))
	*(*int64)(unsafe.Add(a, uint32(dq)+32)) = yh
	yi = *(*int64)(unsafe.Add(a, uint32(eu)+16))
	*(*int64)(unsafe.Add(a, uint32(dq)+24)) = yi
	yj = *(*int64)(unsafe.Add(a, uint32(eu)+8))
	*(*int64)(unsafe.Add(a, uint32(dq)+16)) = yj
	yk = *(*int64)(unsafe.Add(a, uint32(eu)))
	*(*int64)(unsafe.Add(a, uint32(dq)+8)) = yk
	pJ = 1
fp:
	*(*int64)(unsafe.Add(a, uint32(dq))) = pJ
	lq = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < lq {
		goto bd
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = lr
	if lr != 0 {
		goto bd
	}
	Fn2144(m, es)
	a = m.M
bd:
	ls = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < ls {
		goto be
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = lt
	if lt != 0 {
		goto be
	}
	Fn2144(m, cK)
	a = m.M
be:
	m.G0 = cL + 48
	yl = *(*int64)(unsafe.Add(a, uint32(b)+176))
	if yl != 1 {
		goto fu
	}
	pK = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = pN
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = pN
	ym = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ym
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = pM
	yn = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = yn
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = pL
	yo = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = yo
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = pK
	yp = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = yp
	sN = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = sN
	goto dz
fs:
	Fn8570(m, et)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fq:
	Fn8566(m, cL+8)
	a = m.M
	goto ft
fu:
	a2 = O + 1
	goto E
aQ:
	Fn2144(m, R)
	a = m.M
	goto x
dA:
	if 1073741823 < ev {
		goto x
	}
	lv = ev + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = lv
	if lv != 0 {
		goto x
	}
	goto aQ
fl:
	Fn9645(m, bW)
	a = m.M
	goto F
fm:
	lB = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < lB {
		goto F
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = lC
	if lC != 0 {
		goto F
	}
	Fn2144(m, ew)
	a = m.M
	goto F
an:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = gY
	ey = b + 320
	lL = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	gZ = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	s6 = base.I32_div_u_s(lL-gZ, int32(72))
	if lL == gZ {
		goto fv
	}
	bY = gZ
	lM = s6
fw:
	Fn9357(m, bY+16)
	a = m.M
	lN = bY + 56
	s7 = *(*int32)(unsafe.Add(a, uint32(lN)))
	if s7 == -1 {
		goto fx
	}
	Fn9358(m, lN)
	a = m.M
fx:
	s8 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if s8 != -1 {
		goto fy
	}
	ez = *(*int32)(unsafe.Add(a, uint32(bY+4)))
	s9 = 0
	ta = *(*int32)(unsafe.Add(a, _consts[0]))
	if s9 < ta {
		goto fz
	}
	Fn8601(m, ez)
	a = m.M
G:
	lQ = lM + -1
	if lQ != 0 {
		bY = bY + 72
		lM = lQ
		goto fw
	}
fv:
	tb = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	if tb == 0 {
		goto fA
	}
	tc = *(*int32)(unsafe.Add(a, uint32(ey)))
	Fn12725(m, tc)
	a = m.M
fA:
	a2 = O
	goto E
fe:
	gY = I + 72
	goto an
fB:
	gY = lF
	goto an
bc:
	gX = 72
	s5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, s5+gU*gX, b+176, gX)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gU + 1
	lK = lG + -72
	if lK != 0 {
		I = I + gX
		lG = lK
		goto fd
	}
	goto fB
ff:
	gW = lJ
	goto fg
fh:
	s4 = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	*(*int32)(unsafe.Add(a, uint32(ex))) = gW
	*(*int32)(unsafe.Add(a, uint32(ex)+4)) = s4
	m.G0 = bX + 16
	goto bc
fy:
	Fn9645(m, bY)
	a = m.M
	goto G
fz:
	lO = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < lO {
		goto G
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = lP
	if lP != 0 {
		goto G
	}
	Fn2144(m, ez)
	a = m.M
	goto G
ba:
	Fn2144(m, R)
	a = m.M
	S = a2
	X = u
	Y = bT
	Z = bU
	aa = bV
	ab = aX
	goto a
fc:
	if 1073741823 < eB {
		S = a2
		X = u
		Y = bT
		Z = bU
		aa = bV
		ab = aX
		goto a
	}
	lU = eB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = lU
	if lU != 0 {
		S = a2
		X = u
		Y = bT
		Z = bU
		aa = bV
		ab = aX
		goto a
	}
	goto ba
dr:
	Fn9637(m, b+520)
	a = m.M
	goto o
dq:
	tt = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+36)) = uint8(tt)
	tu = *(*int32)(unsafe.Add(a, uint32(b)+524))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+528))
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+532))
	l9 = l8 * 72
	ma = eE + l9
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = ma
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = tu
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = eE
	if l8 == 0 {
		g4 = eE
		goto ab
	}
	J = eE
	mb = l9
fC:
	mc = *(*int32)(unsafe.Add(a, uint32(J+56)))
	if mc == -2 {
		goto do
	}
	yL = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = yL
	yM = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = yM
	yN = *(*int64)(unsafe.Add(a, uint32(J)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = yN
	yO = *(*int64)(unsafe.Add(a, uint32(J)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = yO
	yP = *(*int64)(unsafe.Add(a, uint32(J)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = yP
	yQ = *(*int64)(unsafe.Add(a, uint32(J)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = yQ
	yR = *(*int64)(unsafe.Add(a, uint32(J)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = yR
	yS = *(*int64)(unsafe.Add(a, uint32(J+60)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = yS
	tv = *(*int32)(unsafe.Add(a, uint32(J+68)))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = tv
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	tw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g0 != tw {
		goto bf
	}
	eF = b + 12
	tx = m.G0
	bZ = tx - 16
	m.G0 = bZ
	g1 = 4
	md = *(*int32)(unsafe.Add(a, uint32(eF)))
	ty = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	me = md << 1
	if uint32(g1) < uint32(me) {
		goto fD
	}
	g2 = g1
fE:
	Fn8635(m, bZ+g1, md, ty, g2, 8, 72)
	a = m.M
	tz = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	if tz != 1 {
		goto fF
	}
	tA = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	tB = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	Fn8633(m, tA, tB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dp:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+524))
	if ds == 0 {
		goto fG
	}
	dt = b + 176
	ti = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(u)+56))
	tj = m.G0
	cN = tj - 48
	m.G0 = cN
	lV = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < lV {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = lV + 1
fH:
	tk = Fn1807(m, ti, cM, ds)
	a = m.M
	if -1 < tk {
		pO = 0
		goto fI
	}
	eC = Fn4125(m)
	a = m.M
	if eC == 0 {
		goto fJ
	}
	tl = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	tm = *(*int32)(unsafe.Add(a, _consts[5]))
	if tm == 2 {
		goto fK
	}
	Fn8564(m, cN+47)
	a = m.M
fK:
	tn = *(*int32)(unsafe.Add(a, _consts[6]))
	if tl == tn {
		goto fL
	}
	Fn8565(m, cN+8, eC)
	a = m.M
fM:
	eD = cN + 8
	yD = *(*int64)(unsafe.Add(a, uint32(eD)+24))
	*(*int64)(unsafe.Add(a, uint32(dt)+32)) = yD
	yE = *(*int64)(unsafe.Add(a, uint32(eD)+16))
	*(*int64)(unsafe.Add(a, uint32(dt)+24)) = yE
	yF = *(*int64)(unsafe.Add(a, uint32(eD)+8))
	*(*int64)(unsafe.Add(a, uint32(dt)+16)) = yF
	yG = *(*int64)(unsafe.Add(a, uint32(eD)))
	*(*int64)(unsafe.Add(a, uint32(dt)+8)) = yG
	pO = 1
fI:
	*(*int64)(unsafe.Add(a, uint32(dt))) = pO
	lW = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < lW {
		goto bg
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = lX
	if lX != 0 {
		goto bg
	}
	Fn2144(m, ds)
	a = m.M
bg:
	lY = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < lY {
		goto bh
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = lZ
	if lZ != 0 {
		goto bh
	}
	Fn2144(m, cM)
	a = m.M
bh:
	m.G0 = cN + 48
	to = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if to == 0 {
		goto o
	}
	pP = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = pS
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = pS
	yH = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = yH
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = pR
	yI = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = yI
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = pQ
	yJ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = yJ
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = pP
	yK = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = yK
	tp = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = tp
	goto v
fG:
	l4 = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+36)) = uint8(l4)
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(u)+72)))
	if tq != l4 {
		goto o
	}
	if base.B2i32(uint32(jo) < uint32(da))&jq == 0 {
		goto aP
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	if uint32(l5) < 2 {
		goto fN
	}
	tr = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ts = *(*int32)(unsafe.Add(a, uint32(u)+8))
	l6 = ts
	l7 = tr
fO:
	if l7 == 0 {
		goto aP
	}
	mr = l6
	goto aN
fL:
	Fn8570(m, eC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fJ:
	Fn8566(m, cN+8)
	a = m.M
	goto fM
fN:
	l6 = u + 4
	l7 = l5
	goto fO
fP:
	g4 = ma
	goto ab
bf:
	mf = 72
	tD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ai = tD + g0*mf
	yT = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = yT
	yU = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = yU
	yV = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = yV
	yW = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(ai)+32)) = yW
	yX = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(ai)+40)) = yX
	yY = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(ai)+48)) = yY
	yZ = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(ai))) = yZ
	*(*int32)(unsafe.Add(a, uint32(ai)+56)) = mc
	y0 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(ai)+60)) = y0
	tE = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(ai)+68)) = tE
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g0 + 1
	mg = mb + -72
	if mg != 0 {
		J = J + mf
		mb = mg
		goto fC
	}
	goto fP
fD:
	g2 = me
	goto fE
fF:
	tC = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	*(*int32)(unsafe.Add(a, uint32(eF))) = g2
	*(*int32)(unsafe.Add(a, uint32(eF)+4)) = tC
	m.G0 = bZ + 16
	goto bf
dl:
	Fn9645(m, b0)
	a = m.M
	goto u
dm:
	mo = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < mo {
		goto u
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = mp
	if mp != 0 {
		goto u
	}
	Fn2144(m, eI)
	a = m.M
	goto u
aO:
	tU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aj = tU + g6*72
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = dM
	*(*int32)(unsafe.Add(a, uint32(aj))) = -1
	zb = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = zb
	zc = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(aj)+56)) = zc
	tV = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(aj)+64)) = tV
	zd = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(aj)+16)) = zd
	ze = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(aj)+24)) = ze
	zf = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(aj)+32)) = zf
	zg = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(aj)+40)) = zg
	zh = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(aj)+48)) = zh
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g6 + 1
	goto o
df:
	g8 = mu
	goto dg
dh:
	tT = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = g8
	*(*int32)(unsafe.Add(a, uint32(eJ)+4)) = tT
	m.G0 = b1 + 16
	goto aO
cA:
	eK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	tY = 0
	tZ = *(*int32)(unsafe.Add(a, _consts[0]))
	if tY < tZ {
		goto fQ
	}
	Fn8601(m, eK)
	a = m.M
	L = b
	ag = t
	goto b
cz:
	tW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if tW == 0 {
		L = b
		ag = t
		goto b
	}
	tX = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn12726(m, tX)
	a = m.M
	L = b
	ag = t
	goto b
fQ:
	mw = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < mw {
		L = b
		ag = t
		goto b
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = mx
	if mx != 0 {
		L = b
		ag = t
		goto b
	}
	Fn2144(m, eK)
	a = m.M
	L = b
	ag = t
	goto b
cr:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	my = 0
	goto cs
H:
	pb = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < pb {
		c4 = c2
		goto m
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = pc
	if pc != 0 {
		c4 = c2
		goto m
	}
	po = c2
	pp = c3
	goto aD
c:
	ip = al + 12
	o4 = *(*int32)(unsafe.Add(a, uint32(ip)+4))
	o5 = *(*int32)(unsafe.Add(a, uint32(ip)+8))
	if o5 == 0 {
		goto fR
	}
	o6 = o5
	cd = o4
fS:
	Fn9357(m, cd+16)
	a = m.M
	o7 = cd + 56
	wH = *(*int32)(unsafe.Add(a, uint32(o7)))
	if wH == -1 {
		goto fT
	}
	Fn9358(m, o7)
	a = m.M
fT:
	wI = *(*int32)(unsafe.Add(a, uint32(cd)))
	if wI != -1 {
		goto fU
	}
	fA = *(*int32)(unsafe.Add(a, uint32(cd+4)))
	wJ = 0
	wK = *(*int32)(unsafe.Add(a, _consts[0]))
	if wJ < wK {
		goto fV
	}
	Fn8601(m, fA)
	a = m.M
I:
	pa = o6 + -1
	if pa != 0 {
		o6 = pa
		cd = cd + 72
		goto fS
	}
fR:
	wL = *(*int32)(unsafe.Add(a, uint32(ip)))
	if wL == 0 {
		goto fW
	}
	Fn12725(m, o4)
	a = m.M
fW:
	c2 = al
	c3 = ay
	goto H
fX:
	wG = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = wG
	*(*int32)(unsafe.Add(a, uint32(dH))) = -1
	al = cc
	ay = in
	goto c
d:
	io = *(*int32)(unsafe.Add(a, uint32(T)+8))
	o2 = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < o2 {
		c2 = T
		c3 = af
		goto H
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(io))) = o3
	if o3 != 0 {
		c2 = T
		c3 = af
		goto H
	}
	Fn2144(m, io)
	a = m.M
	c2 = T
	c3 = af
	goto H
bi:
	wE = *(*int32)(unsafe.Add(a, uint32(cc)+20))
	if wE == 0 {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	o1 = dH + 4
	A9 = *(*int64)(unsafe.Add(a, uint32(cc)+12))
	*(*int64)(unsafe.Add(a, uint32(o1))) = A9
	wF = *(*int32)(unsafe.Add(a, uint32(cc)+20))
	*(*int32)(unsafe.Add(a, uint32(o1)+8)) = wF
	T = cc
	af = in
	goto d
bj:
	wD = *(*int32)(unsafe.Add(a, uint32(dG)+312))
	*(*int32)(unsafe.Add(a, uint32(ak)+36)) = wD
	A7 = *(*int64)(unsafe.Add(a, uint32(dG)+304))
	*(*int64)(unsafe.Add(a, uint32(ak)+28)) = A7
	A8 = *(*int64)(unsafe.Add(a, uint32(dG)+296))
	*(*int64)(unsafe.Add(a, uint32(ak)+20)) = A8
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = oY
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = oZ
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = oW
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = o0
	*(*int32)(unsafe.Add(a, uint32(ak))) = oV
	L = dG
	ag = oX
	goto b
bk:
	Fn12726(m, oL-oQ+-8)
	a = m.M
	c1 = c + 176
	im = *(*int32)(unsafe.Add(a, uint32(c1)+20))
	if im == 0 {
		goto bl
	}
	oR = im << 3
	if oR+im == -17 {
		goto bl
	}
	wy = *(*int32)(unsafe.Add(a, uint32(c1)+16))
	Fn12725(m, wy-oR+-8)
	a = m.M
bl:
	oS = *(*int32)(unsafe.Add(a, uint32(c1)))
	if oS == -1 {
		goto f
	}
	switch oS {
	case 0:
		goto fY
	case 1:
		goto fZ
	default:
	}
f:
	if il == -1 {
		dH = ak
		cc = c
		in = eN
		goto bi
	}
	oV = il
	dG = c
	oW = oM
	oX = eN
	oY = oN
	oZ = oO
	o0 = oP
	goto bj
bm:
	ii = *(*int32)(unsafe.Add(a, uint32(c)+368))
	oD = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < oD {
		goto bn
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = oE
	if oE != 0 {
		goto bn
	}
	Fn2144(m, ii)
	a = m.M
bn:
	oF = *(*int32)(unsafe.Add(a, uint32(c)+320))
	if oF == 0 {
		goto bo
	}
	ij = *(*int32)(unsafe.Add(a, uint32(c)+324))
	if ij == 0 {
		goto bo
	}
	oG = ij << 3
	if oG+ij != -17 {
		il = ic
		oL = oF
		oM = id
		oN = ie
		oO = ig
		oP = ih
		oQ = oG
		goto bk
	}
bo:
	c0 = c + 176
	ik = *(*int32)(unsafe.Add(a, uint32(c0)+20))
	if ik == 0 {
		goto bp
	}
	oH = ik << 3
	if oH+ik == -17 {
		goto bp
	}
	wt = *(*int32)(unsafe.Add(a, uint32(c0)+16))
	Fn12725(m, wt-oH+-8)
	a = m.M
bp:
	oI = *(*int32)(unsafe.Add(a, uint32(c0)))
	if oI == -1 {
		goto g
	}
	switch oI {
	case 0:
		goto f0
	case 1:
		goto f1
	default:
	}
g:
	oV = ic
	dG = c
	oW = id
	oX = eN
	oY = ie
	oZ = ig
	o0 = ih
	goto bj
ct:
	wi = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if wi == 0 {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	ov = l0 + 4
	A6 = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(ov))) = A6
	wj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(ov)+8)) = wj
	ow = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ow == -1 {
		T = b
		af = t
		goto d
	}
	switch ow {
	case 0:
		goto f3
	case 1:
		goto f4
	default:
		T = b
		af = t
		goto d
	}
cu:
	mC = mB
	goto cv
f5:
	wg = m.G0
	a8 = wg - 32
	m.G0 = a8
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = 19590536
	wh = 1
	*(*uint16)(unsafe.Add(a, uint32(a8)+28)) = uint16(wh)
	*(*int32)(unsafe.Add(a, uint32(a8)+24)) = 19590576
	*(*int32)(unsafe.Add(a, uint32(a8)+20)) = a8 + 12
	Fn11145(m, a8+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	he = 0
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = he
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = he
	ud = Fn1785(m, mG, t7, c+448, c+520, he)
	a = m.M
	if ud == 0 {
		goto f6
	}
	ue = *(*int32)(unsafe.Add(a, uint32(c)+380))
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = ue + -1
	au = *(*int32)(unsafe.Add(a, uint32(c)+448))
	mK = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < mK {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = mK + 1
f7:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+520))
	mL = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < mL {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = mL + 1
f8:
	du = c + 520
	uf = m.G0
	z = uf - 48
	m.G0 = z
	ug = *(*int32)(unsafe.Add(a, uint32(au)+4))
	uh = int32(*(*uint8)(unsafe.Add(a, uint32(ug)+87)))
	if uh&16 != 0 {
		goto f9
	}
	dv = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741824 <= dv {
		goto ao
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = dv + 1
	if dv == 1073741823 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = dv
	if dv != 0 {
		goto ao
	}
	Fn2144(m, 20225472)
	a = m.M
ao:
	ad = Fn12722(m, 72)
	a = m.M
	if ad == 0 {
		goto ga
	}
	dw = *(*int32)(unsafe.Add(a, uint32(au)))
	if dw < 1073741824 {
		goto gb
	}
	ui = 0
	zq = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = zq
	zr = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = zr
	zs = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = zs
	zt = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = zt
	zu = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = zu
ap:
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = au
	mM = -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = mM
	zA = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = zA
	zB = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(ad)+16)) = zB
	zC = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(ad)+24)) = zC
	zD = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(ad)+32)) = zD
	zE = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(ad)+40)) = zE
	zF = *(*int64)(unsafe.Add(a, uint32(z)+40))
	*(*int64)(unsafe.Add(a, uint32(ad)+48)) = zF
	*(*int32)(unsafe.Add(a, uint32(ad)+56)) = mM
	*(*int32)(unsafe.Add(a, uint32(du)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(du)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(du))) = 4294967296
gc:
	m.G0 = z + 48
	d = *(*int32)(unsafe.Add(a, uint32(c)+528))
	F = *(*int32)(unsafe.Add(a, uint32(c)+524))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+520))
	if eO == -1 {
		goto gd
	}
	zG = *(*int64)(unsafe.Add(a, uint32(c)+540))
	*(*int64)(unsafe.Add(a, uint32(c)+664)) = zG
	zH = *(*int64)(unsafe.Add(a, uint32(c)+548))
	*(*int64)(unsafe.Add(a, uint32(c)+672)) = zH
	uk = *(*int32)(unsafe.Add(a, uint32(c)+556))
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = uk
	hf = *(*int32)(unsafe.Add(a, uint32(c)+536))
	hg = *(*int32)(unsafe.Add(a, uint32(c)+532))
	mN = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < mN {
		cP = eO
		cQ = d
		cR = hf
		cS = hg
		cT = F
		goto p
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = mO
	if mO == 0 {
		hl = eO
		hm = d
		hn = hf
		ho = hg
		hp = F
		hq = b2
		goto aq
	}
	cP = eO
	cQ = d
	cR = hf
	cS = hg
	cT = F
p:
	um = *(*int32)(unsafe.Add(a, uint32(c)+680))
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = um
	zK = *(*int64)(unsafe.Add(a, uint32(c)+672))
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = zK
	zL = *(*int64)(unsafe.Add(a, uint32(c)+664))
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = zL
	ic = cP
	id = cQ
	ie = cR
	ig = cS
	ih = cT
	goto bm
h:
	we = *(*int32)(unsafe.Add(a, uint32(c)+376))
	ou = *(*int32)(unsafe.Add(a, uint32(c)+368))
	wf = *(*int32)(unsafe.Add(a, uint32(ou)+8))
	if we == wf {
		mG = ou
		mI = cb
		goto cx
	}
	goto f5
ar:
	Fn2144(m, d)
	a = m.M
	cb = ib
	goto h
J:
	fu = *(*int32)(unsafe.Add(a, uint32(w)))
	if av != 0 {
		goto ge
	}
	if 1073741823 < fu {
		goto K
	}
	oq = fu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = oq
	if oq == 0 {
		goto bq
	}
K:
	fv = *(*int32)(unsafe.Add(a, uint32(d)))
	if F != 0 {
		goto gf
	}
	if 1073741823 < fv {
		cb = F
		goto h
	}
	os = fv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = os
	if os == 0 {
		ib = F
		goto ar
	}
	cb = F
	goto h
br:
	v6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h9 = 72
	base.MemoryCopy(m, v6+hr*h9, c+448, h9)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hr + 1
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = mW
	fs = c + 272
	ok = *(*int32)(unsafe.Add(a, uint32(fs)+12))
	ia = *(*int32)(unsafe.Add(a, uint32(fs)+4))
	v7 = base.I32_div_u_s(ok-ia, h9)
	if ok == ia {
		goto gg
	}
	ca = ia
	ol = v7
gh:
	Fn9357(m, ca+16)
	a = m.M
	om = ca + 56
	v8 = *(*int32)(unsafe.Add(a, uint32(om)))
	if v8 == -1 {
		goto gi
	}
	Fn9358(m, om)
	a = m.M
gi:
	v9 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if v9 != -1 {
		goto gj
	}
	ft = *(*int32)(unsafe.Add(a, uint32(ca+4)))
	wa = 0
	wb = *(*int32)(unsafe.Add(a, _consts[0]))
	if wa < wb {
		goto gk
	}
	Fn8601(m, ft)
	a = m.M
L:
	op = ol + -1
	if op != 0 {
		ca = ca + 72
		ol = op
		goto gh
	}
gg:
	wc = *(*int32)(unsafe.Add(a, uint32(fs)+8))
	if wc == 0 {
		goto gl
	}
	wd = *(*int32)(unsafe.Add(a, uint32(fs)))
	Fn12725(m, wd)
	a = m.M
gl:
	goto J
M:
	fr = *(*int32)(unsafe.Add(a, uint32(w)))
	if av != 0 {
		goto gm
	}
	if 1073741823 < fr {
		goto N
	}
	og = fr + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = og
	if og == 0 {
		goto bs
	}
N:
	oi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < oi {
		goto bt
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = oj
	if oj != 0 {
		goto bt
	}
	Fn2144(m, d)
	a = m.M
bt:
	ic = fm
	id = fq
	ie = fn
	ig = fo
	ih = fp
	goto bm
bu:
	if 1073741823 < h8 {
		fm = fh
		fn = fi
		fo = fj
		fp = fk
		fq = fl
		goto M
	}
	of = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = of
	if of != 0 {
		fm = fh
		fn = fi
		fo = fj
		fp = fk
		fq = fl
		goto M
	}
	Fn2144(m, d)
	a = m.M
	fm = fh
	fn = fi
	fo = fj
	fp = fk
	fq = fl
	goto M
as:
	v5 = *(*int32)(unsafe.Add(a, uint32(d)))
	fh = h3
	fi = h4
	fj = h5
	h8 = v5
	fk = h6
	fl = h7
	goto bu
O:
	fg = *(*int32)(unsafe.Add(a, uint32(w)))
	if av != 0 {
		goto gn
	}
	if 1073741823 < fg {
		goto P
	}
	ob = fg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ob
	if ob == 0 {
		goto bv
	}
P:
	od = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < od {
		cb = cZ
		goto h
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = oe
	if oe != 0 {
		cb = cZ
		goto h
	}
	ib = cZ
	goto ar
bw:
	if 1073741823 < h2 {
		cZ = ff
		goto O
	}
	oa = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = oa
	if oa != 0 {
		cZ = ff
		goto O
	}
	Fn2144(m, d)
	a = m.M
	cZ = ff
	goto O
k:
	v4 = *(*int32)(unsafe.Add(a, uint32(d)))
	h2 = v4
	ff = cY
	goto bw
bx:
	v1 = *(*int32)(unsafe.Add(a, uint32(c)+536))
	v2 = *(*int32)(unsafe.Add(a, uint32(c)+532))
	v3 = *(*int32)(unsafe.Add(a, uint32(c)+528))
	h3 = 1
	h4 = v1
	h5 = v2
	h6 = eS
	h7 = v3
	goto as
gp:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gq:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gr:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gs:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	cX = c + 176
	h1 = *(*int32)(unsafe.Add(a, uint32(cX)+20))
	if h1 == 0 {
		goto by
	}
	n6 = h1 << 3
	if n6+h1 == -17 {
		goto by
	}
	vW = *(*int32)(unsafe.Add(a, uint32(cX)+16))
	Fn12725(m, vW-n6+-8)
	a = m.M
by:
	n7 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if n7 == -1 {
		goto i
	}
	switch n7 {
	case 0:
		goto gt
	case 1:
		goto gu
	default:
	}
i:
	dH = ak
	cc = c
	in = eN
	goto bi
gv:
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = av
	if F != 1 {
		goto gw
	}
	x = Fn12723(m, 72)
	a = m.M
	if x == 0 {
		goto gs
	}
	mT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < mT {
		mU = b2
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = mT + 1
	un = *(*int32)(unsafe.Add(a, uint32(x)+68))
	mU = un
gx:
	uo = 0
	zM = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(ac))) = zM
	zN = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = zN
	zO = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(ac)+16)) = zO
	zP = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(ac)+24)) = zP
	zQ = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(ac)+32)) = zQ
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = d
	mV = -1
	*(*int32)(unsafe.Add(a, uint32(x))) = mV
	zR = *(*int64)(unsafe.Add(a, uint32(c)+520))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = zR
	zS = *(*int64)(unsafe.Add(a, uint32(c)+528))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = zS
	zT = *(*int64)(unsafe.Add(a, uint32(c)+536))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = zT
	zU = *(*int64)(unsafe.Add(a, uint32(c)+544))
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = zU
	zV = *(*int64)(unsafe.Add(a, uint32(c)+552))
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = zV
	zW = *(*int64)(unsafe.Add(a, uint32(c)+560))
	*(*int64)(unsafe.Add(a, uint32(x)+48)) = zW
	*(*int32)(unsafe.Add(a, uint32(x)+56)) = mV
	mW = x + 72
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = mW
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = x
	zX = *(*int64)(unsafe.Add(a, uint32(x)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+440)) = zX
	zY = *(*int64)(unsafe.Add(a, uint32(x)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+432)) = zY
	zZ = *(*int64)(unsafe.Add(a, uint32(x)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = zZ
	z0 = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = z0
	z1 = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = z1
	z2 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+400)) = z2
	z3 = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = z3
	mX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < mX {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = mX + 1
gy:
	Fn10898(m, c+448, 1, d)
	a = m.M
	eR = Fn12723(m, 48)
	a = m.M
	if eR == 0 {
		goto gp
	}
	z4 = *(*int64)(unsafe.Add(a, uint32(c)+456))
	*(*int64)(unsafe.Add(a, uint32(eR)+8)) = z4
	z5 = *(*int64)(unsafe.Add(a, uint32(c)+448))
	*(*int64)(unsafe.Add(a, uint32(eR))) = z5
	z6 = *(*int64)(unsafe.Add(a, uint32(c)+392))
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = z6
	z7 = *(*int64)(unsafe.Add(a, uint32(c)+400))
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = z7
	z8 = *(*int64)(unsafe.Add(a, uint32(c)+408))
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = z8
	z9 = *(*int64)(unsafe.Add(a, uint32(c)+416))
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = z9
	Aa = *(*int64)(unsafe.Add(a, uint32(c)+424))
	*(*int64)(unsafe.Add(a, uint32(c)+552)) = Aa
	Ab = *(*int64)(unsafe.Add(a, uint32(c)+432))
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = Ab
	Ac = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(c)+568)) = Ac
	*(*int32)(unsafe.Add(a, uint32(c)+588)) = mU
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = eR
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = 3
	Fn9357(m, a3)
	a = m.M
	up = 0
	Ad = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(a3)+32)) = Ad
	Ae = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(a3)+24)) = Ae
	Af = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(a3)+16)) = Af
	Ag = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = Ag
	Ah = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(a3))) = Ah
	base.MemoryCopy(m, c+448, c+520, int32(72))
	hr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	uq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if hr == uq {
		goto gz
	}
	goto br
aq:
	Fn2144(m, hq)
	a = m.M
	cP = hl
	cQ = hm
	cR = hn
	cS = ho
	cT = hp
	goto p
gA:
	mS = eP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = mS
	if mS != 0 {
		cP = cO
		cQ = w
		cR = dx
		cS = dy
		cT = av
		goto p
	}
	hl = cO
	hm = w
	hn = dx
	ho = dy
	hp = av
	hq = d
	goto aq
f6:
	hh = *(*int32)(unsafe.Add(a, uint32(c)+368))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < hi {
		hj = hi
		goto bz
	}
	eQ = hi + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = eQ
	if eQ != 0 {
		hj = eQ
		goto bz
	}
	Fn2144(m, hh)
	a = m.M
	hj = eQ
bz:
	mQ = *(*int32)(unsafe.Add(a, uint32(c)+320))
	if mQ == 0 {
		goto at
	}
	hk = *(*int32)(unsafe.Add(a, uint32(c)+324))
	if hk == 0 {
		goto at
	}
	mR = hk << 3
	if mR+hk == -17 {
		goto at
	}
	il = -1
	oL = mQ
	oM = hj
	oN = a3
	oO = ac
	oP = mI
	oQ = mR
	goto bk
ga:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f9:
	*(*int32)(unsafe.Add(a, uint32(du)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(du))) = 4294967295
	goto gc
gb:
	*(*int32)(unsafe.Add(a, uint32(au))) = dw + 1
	uj = 0
	zv = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = zv
	zw = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = zw
	zx = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = zx
	zy = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = zy
	zz = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = zz
	if dw == 1073741823 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dw
	if dw != 0 {
		goto ap
	}
	Fn2144(m, au)
	a = m.M
	goto ap
gd:
	Fn10251(m, c+520, b2)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)+528))
	av = *(*int32)(unsafe.Add(a, uint32(c)+524))
	cO = *(*int32)(unsafe.Add(a, uint32(c)+520))
	if cO == -1 {
		goto gv
	}
	zI = *(*int64)(unsafe.Add(a, uint32(c)+540))
	*(*int64)(unsafe.Add(a, uint32(c)+664)) = zI
	zJ = *(*int64)(unsafe.Add(a, uint32(c)+548))
	*(*int64)(unsafe.Add(a, uint32(c)+672)) = zJ
	ul = *(*int32)(unsafe.Add(a, uint32(c)+556))
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = ul
	dx = *(*int32)(unsafe.Add(a, uint32(c)+536))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+532))
	eP = *(*int32)(unsafe.Add(a, uint32(d)))
	if F != 0 {
		goto gB
	}
	if 1073741823 < eP {
		goto bA
	}
	mP = eP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = mP
	if mP == 0 {
		hl = cO
		hm = w
		hn = dx
		ho = dy
		hp = av
		hq = d
		goto aq
	}
	cP = cO
	cQ = w
	cR = dx
	cS = dy
	cT = av
	goto p
bA:
	cP = cO
	cQ = w
	cR = dx
	cS = dy
	cT = av
	goto p
gB:
	if eP <= 1073741823 {
		goto gA
	}
	goto bA
gz:
	fd = c + 12
	vQ = m.G0
	b9 = vQ - 16
	m.G0 = b9
	hZ = 4
	n4 = *(*int32)(unsafe.Add(a, uint32(fd)))
	vR = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	n5 = n4 << 1
	if uint32(hZ) < uint32(n5) {
		goto gC
	}
	h0 = hZ
gD:
	Fn8635(m, b9+hZ, n4, vR, h0, 8, 72)
	a = m.M
	vS = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	if vS != 1 {
		goto gE
	}
	vT = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	vU = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	Fn8633(m, vT, vU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gw:
	mY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < mY {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = mY + 1
gF:
	Fn9641(m, c+520, d)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(c)+528))
	eS = *(*int32)(unsafe.Add(a, uint32(c)+524))
	mZ = *(*int32)(unsafe.Add(a, uint32(c)+520))
	if mZ != -1 {
		Ai = *(*int64)(unsafe.Add(a, uint32(c)+540))
		*(*int64)(unsafe.Add(a, uint32(c)+296)) = Ai
		Aj = *(*int64)(unsafe.Add(a, uint32(c)+548))
		*(*int64)(unsafe.Add(a, uint32(c)+304)) = Aj
		ur = *(*int32)(unsafe.Add(a, uint32(c)+556))
		*(*int32)(unsafe.Add(a, uint32(c)+312)) = ur
		us = *(*int32)(unsafe.Add(a, uint32(c)+536))
		ut = *(*int32)(unsafe.Add(a, uint32(c)+532))
		h3 = mZ
		h4 = us
		h5 = ut
		h6 = eS
		h7 = hs
		goto as
	}
	uu = Fn10344(m, t9, eS, hs)
	a = m.M
	if uu != 0 {
		goto gG
	}
	switch t8 {
	default:
	case 1:
		goto gH
	case 2:
		cY = F
		goto k
	}
	uE = *(*int32)(unsafe.Add(a, uint32(c)+320))
	if uE != 0 {
		hy = F
		goto gI
	}
	m7 = *(*int32)(unsafe.Add(a, _consts[29]))
	if m7 != 0 {
		hw = m7
		goto gJ
	}
	uF = Fn8643(m)
	a = m.M
	hw = uF
gJ:
	uG = *(*int32)(unsafe.Add(a, uint32(hw)+4))
	uH = *(*int32)(unsafe.Add(a, uint32(hw)))
	m8 = *(*int32)(unsafe.Add(a, _consts[30]))
	if m8 != 0 {
		b4 = m8
		goto gK
	}
	uI = Fn8644(m)
	a = m.M
	b4 = uI
gK:
	uJ = *(*int32)(unsafe.Add(a, uint32(uG)+12))
	m9 = m.T0[uJ].(func(*base.Module, int32) int32)(m, uH)
	a = m.M
	uK = 0
	pT = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = pT
	Ax = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = Ax
	dK = *(*int64)(unsafe.Add(a, uint32(b4+8)))
	dL = dK ^ base.I64_extend_i32_u(m9)
	l = 56
	n = 65280
	o = 40
	p = 16711680
	q = 24
	r = 4278190080
	s = 8
	aK = -6364136223846793006
	bm = (dL<<(uint(l)%64) | dL&n<<(uint(o)%64) | (dL&p<<(uint(q)%64) | dL&r<<(uint(s)%64)) | (int64(uint64(dK)>>(uint(s)%64))&r | int64(uint64(dK)>>(uint(q)%64))&p | (int64(uint64(dK)>>(uint(o)%64))&n | int64(uint64(dK)>>(uint(l)%64))))) * aK
	aL = 3278503208170049880
	fF = bm<<(uint(l)%64) | bm&n<<(uint(o)%64) | (bm&p<<(uint(q)%64) | bm&r<<(uint(s)%64)) | (int64(uint64(bm)>>(uint(s)%64))&r | int64(uint64(bm)>>(uint(q)%64))&p | (int64(uint64(bm)>>(uint(o)%64))&n | int64(uint64(bm)>>(uint(l)%64)))) ^ dL*aL
	pU = *(*int64)(unsafe.Add(a, uint32(b4)+56))
	aM = fF ^ pU
	bn = (aM<<(uint(l)%64) | aM&n<<(uint(o)%64) | (aM&p<<(uint(q)%64) | aM&r<<(uint(s)%64)) | (int64(uint64(aM)>>(uint(s)%64))&r | int64(uint64(aM)>>(uint(q)%64))&p | (int64(uint64(aM)>>(uint(o)%64))&n | int64(uint64(aM)>>(uint(l)%64))))) * aK
	pV = *(*int64)(unsafe.Add(a, uint32(b4)+32))
	aN = aM*aL ^ (bn<<(uint(l)%64) | bn&n<<(uint(o)%64) | (bn&p<<(uint(q)%64) | bn&r<<(uint(s)%64)) | (int64(uint64(bn)>>(uint(s)%64))&r | int64(uint64(bn)>>(uint(q)%64))&p | (int64(uint64(bn)>>(uint(o)%64))&n | int64(uint64(bn)>>(uint(l)%64))))) ^ pV
	bo = (aN<<(uint(l)%64) | aN&n<<(uint(o)%64) | (aN&p<<(uint(q)%64) | aN&r<<(uint(s)%64)) | (int64(uint64(aN)>>(uint(s)%64))&r | int64(uint64(aN)>>(uint(q)%64))&p | (int64(uint64(aN)>>(uint(o)%64))&n | int64(uint64(aN)>>(uint(l)%64))))) * aK
	aq = bo<<(uint(l)%64) | bo&n<<(uint(o)%64) | (bo&p<<(uint(q)%64) | bo&r<<(uint(s)%64)) | (int64(uint64(bo)>>(uint(s)%64))&r | int64(uint64(bo)>>(uint(q)%64))&p | (int64(uint64(bo)>>(uint(o)%64))&n | int64(uint64(bo)>>(uint(l)%64)))) ^ aN*aL
	aO = *(*int64)(unsafe.Add(a, uint32(b4)))
	fG = aO ^ -1
	bp = (aq<<(uint(l)%64) | aq&n<<(uint(o)%64) | (aq&p<<(uint(q)%64) | aq&r<<(uint(s)%64)) | (int64(uint64(aq)>>(uint(s)%64))&r | int64(uint64(aq)>>(uint(q)%64))&p | (int64(uint64(aq)>>(uint(o)%64))&n | int64(uint64(aq)>>(uint(l)%64))))) * fG
	fH = aO<<(uint(l)%64) | aO&n<<(uint(o)%64) | (aO&p<<(uint(q)%64) | aO&r<<(uint(s)%64)) | (int64(uint64(aO)>>(uint(s)%64))&r | int64(uint64(aO)>>(uint(q)%64))&p | (int64(uint64(aO)>>(uint(o)%64))&n | int64(uint64(aO)>>(uint(l)%64))))
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = base.I64_rotl(bp<<(uint(l)%64)|bp&n<<(uint(o)%64)|(bp&p<<(uint(q)%64)|bp&r<<(uint(s)%64))|(int64(uint64(bp)>>(uint(s)%64))&r|int64(uint64(bp)>>(uint(q)%64))&p|(int64(uint64(bp)>>(uint(o)%64))&n|int64(uint64(bp)>>(uint(l)%64))))^aq*fH, aq)
	pW = *(*int64)(unsafe.Add(a, uint32(b4)+48))
	aP = fF ^ pW
	bq = (aP<<(uint(l)%64) | aP&n<<(uint(o)%64) | (aP&p<<(uint(q)%64) | aP&r<<(uint(s)%64)) | (int64(uint64(aP)>>(uint(s)%64))&r | int64(uint64(aP)>>(uint(q)%64))&p | (int64(uint64(aP)>>(uint(o)%64))&n | int64(uint64(aP)>>(uint(l)%64))))) * aK
	pX = *(*int64)(unsafe.Add(a, uint32(b4)+40))
	aQ = aP*aL ^ (bq<<(uint(l)%64) | bq&n<<(uint(o)%64) | (bq&p<<(uint(q)%64) | bq&r<<(uint(s)%64)) | (int64(uint64(bq)>>(uint(s)%64))&r | int64(uint64(bq)>>(uint(q)%64))&p | (int64(uint64(bq)>>(uint(o)%64))&n | int64(uint64(bq)>>(uint(l)%64))))) ^ pX
	br = (aQ<<(uint(l)%64) | aQ&n<<(uint(o)%64) | (aQ&p<<(uint(q)%64) | aQ&r<<(uint(s)%64)) | (int64(uint64(aQ)>>(uint(s)%64))&r | int64(uint64(aQ)>>(uint(q)%64))&p | (int64(uint64(aQ)>>(uint(o)%64))&n | int64(uint64(aQ)>>(uint(l)%64))))) * aK
	ar = br<<(uint(l)%64) | br&n<<(uint(o)%64) | (br&p<<(uint(q)%64) | br&r<<(uint(s)%64)) | (int64(uint64(br)>>(uint(s)%64))&r | int64(uint64(br)>>(uint(q)%64))&p | (int64(uint64(br)>>(uint(o)%64))&n | int64(uint64(br)>>(uint(l)%64)))) ^ aQ*aL
	bs = (ar<<(uint(l)%64) | ar&n<<(uint(o)%64) | (ar&p<<(uint(q)%64) | ar&r<<(uint(s)%64)) | (int64(uint64(ar)>>(uint(s)%64))&r | int64(uint64(ar)>>(uint(q)%64))&p | (int64(uint64(ar)>>(uint(o)%64))&n | int64(uint64(ar)>>(uint(l)%64))))) * fG
	*(*int64)(unsafe.Add(a, uint32(c)+552)) = base.I64_rotl(bs<<(uint(l)%64)|bs&n<<(uint(o)%64)|(bs&p<<(uint(q)%64)|bs&r<<(uint(s)%64))|(int64(uint64(bs)>>(uint(s)%64))&r|int64(uint64(bs)>>(uint(q)%64))&p|(int64(uint64(bs)>>(uint(o)%64))&n|int64(uint64(bs)>>(uint(l)%64))))^ar*fH, ar)
	aR = fF ^ pX
	bt = (aR<<(uint(l)%64) | aR&n<<(uint(o)%64) | (aR&p<<(uint(q)%64) | aR&r<<(uint(s)%64)) | (int64(uint64(aR)>>(uint(s)%64))&r | int64(uint64(aR)>>(uint(q)%64))&p | (int64(uint64(aR)>>(uint(o)%64))&n | int64(uint64(aR)>>(uint(l)%64))))) * aK
	aS = pU ^ (aR*aL ^ (bt<<(uint(l)%64) | bt&n<<(uint(o)%64) | (bt&p<<(uint(q)%64) | bt&r<<(uint(s)%64)) | (int64(uint64(bt)>>(uint(s)%64))&r | int64(uint64(bt)>>(uint(q)%64))&p | (int64(uint64(bt)>>(uint(o)%64))&n | int64(uint64(bt)>>(uint(l)%64))))))
	bu = (aS<<(uint(l)%64) | aS&n<<(uint(o)%64) | (aS&p<<(uint(q)%64) | aS&r<<(uint(s)%64)) | (int64(uint64(aS)>>(uint(s)%64))&r | int64(uint64(aS)>>(uint(q)%64))&p | (int64(uint64(aS)>>(uint(o)%64))&n | int64(uint64(aS)>>(uint(l)%64))))) * aK
	as = bu<<(uint(l)%64) | bu&n<<(uint(o)%64) | (bu&p<<(uint(q)%64) | bu&r<<(uint(s)%64)) | (int64(uint64(bu)>>(uint(s)%64))&r | int64(uint64(bu)>>(uint(q)%64))&p | (int64(uint64(bu)>>(uint(o)%64))&n | int64(uint64(bu)>>(uint(l)%64)))) ^ aS*aL
	bv = (as<<(uint(l)%64) | as&n<<(uint(o)%64) | (as&p<<(uint(q)%64) | as&r<<(uint(s)%64)) | (int64(uint64(as)>>(uint(s)%64))&r | int64(uint64(as)>>(uint(q)%64))&p | (int64(uint64(as)>>(uint(o)%64))&n | int64(uint64(as)>>(uint(l)%64))))) * fG
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = base.I64_rotl(bv<<(uint(l)%64)|bv&n<<(uint(o)%64)|(bv&p<<(uint(q)%64)|bv&r<<(uint(s)%64))|(int64(uint64(bv)>>(uint(s)%64))&r|int64(uint64(bv)>>(uint(q)%64))&p|(int64(uint64(bv)>>(uint(o)%64))&n|int64(uint64(bv)>>(uint(l)%64))))^as*fH, as)
	aT = fF ^ pV
	bw = (aT<<(uint(l)%64) | aT&n<<(uint(o)%64) | (aT&p<<(uint(q)%64) | aT&r<<(uint(s)%64)) | (int64(uint64(aT)>>(uint(s)%64))&r | int64(uint64(aT)>>(uint(q)%64))&p | (int64(uint64(aT)>>(uint(o)%64))&n | int64(uint64(aT)>>(uint(l)%64))))) * aK
	aU = pW ^ (aT*aL ^ (bw<<(uint(l)%64) | bw&n<<(uint(o)%64) | (bw&p<<(uint(q)%64) | bw&r<<(uint(s)%64)) | (int64(uint64(bw)>>(uint(s)%64))&r | int64(uint64(bw)>>(uint(q)%64))&p | (int64(uint64(bw)>>(uint(o)%64))&n | int64(uint64(bw)>>(uint(l)%64))))))
	bx = (aU<<(uint(l)%64) | aU&n<<(uint(o)%64) | (aU&p<<(uint(q)%64) | aU&r<<(uint(s)%64)) | (int64(uint64(aU)>>(uint(s)%64))&r | int64(uint64(aU)>>(uint(q)%64))&p | (int64(uint64(aU)>>(uint(o)%64))&n | int64(uint64(aU)>>(uint(l)%64))))) * aK
	at = bx<<(uint(l)%64) | bx&n<<(uint(o)%64) | (bx&p<<(uint(q)%64) | bx&r<<(uint(s)%64)) | (int64(uint64(bx)>>(uint(s)%64))&r | int64(uint64(bx)>>(uint(q)%64))&p | (int64(uint64(bx)>>(uint(o)%64))&n | int64(uint64(bx)>>(uint(l)%64)))) ^ aU*aL
	by = (at<<(uint(l)%64) | at&n<<(uint(o)%64) | (at&p<<(uint(q)%64) | at&r<<(uint(s)%64)) | (int64(uint64(at)>>(uint(s)%64))&r | int64(uint64(at)>>(uint(q)%64))&p | (int64(uint64(at)>>(uint(o)%64))&n | int64(uint64(at)>>(uint(l)%64))))) * fG
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = base.I64_rotl(by<<(uint(l)%64)|by&n<<(uint(o)%64)|(by&p<<(uint(q)%64)|by&r<<(uint(s)%64))|(int64(uint64(by)>>(uint(s)%64))&r|int64(uint64(by)>>(uint(q)%64))&p|(int64(uint64(by)>>(uint(o)%64))&n|int64(uint64(by)>>(uint(l)%64))))^at*fH, at)
	uL = *(*int32)(unsafe.Add(a, uint32(c)+532))
	if uL != 0 {
		goto gL
	}
	na = uK
gM:
	nb = hc - na
	if uint32(nb) <= uint32(base.I32_wrap_i64(pT)) {
		goto gN
	}
	uM = Fn10345(m, c+520, nb, a3)
	a = m.M
gN:
	if hc == 0 {
		nd = m9
		goto gO
	}
	eU = t5
	nc = hc
gP:
	uN = *(*int32)(unsafe.Add(a, uint32(eU+-4)))
	uO = *(*int32)(unsafe.Add(a, uint32(eU)))
	Fn10336(m, c+520, uN, uO)
	a = m.M
	hx = nc + -1
	if hx != 0 {
		eU = eU + 76
		nc = hx
		goto gP
	}
	nd = hx
gO:
	Ay = *(*int64)(unsafe.Add(a, uint32(c)+560))
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = Ay
	Az = *(*int64)(unsafe.Add(a, uint32(c)+552))
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = Az
	AA = *(*int64)(unsafe.Add(a, uint32(c)+544))
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = AA
	AB = *(*int64)(unsafe.Add(a, uint32(c)+536))
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = AB
	AC = *(*int64)(unsafe.Add(a, uint32(c)+528))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = AC
	AD = *(*int64)(unsafe.Add(a, uint32(c)+520))
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = AD
	hy = nd
gI:
	uP = Fn10344(m, c+320, eS, hs)
	a = m.M
	if uP != 0 {
		cY = hy
		goto k
	}
	hz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hz {
		dA = hz
		goto gQ
	}
	ne = hz + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ne
	dA = ne
gQ:
	if t3 == 0 {
		goto gR
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if aw == -1 {
		goto gS
	}
	if 1073741823 < dA {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dA + 1
gT:
	eV = 0
	Fn10898(m, c+520, eV, d)
	a = m.M
	nf = *(*int32)(unsafe.Add(a, uint32(c)+520))
	if aw != nf {
		cV = eV
		a5 = aw
		goto q
	}
	switch aw {
	default:
	case 1:
		goto gU
	case 2:
		goto gV
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)+188))
	uY = *(*int32)(unsafe.Add(a, uint32(c)+532))
	if dC != uY {
		cV = eV
		a5 = dC
		goto q
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(c)+184))
	u0 = *(*int32)(unsafe.Add(a, uint32(c)+528))
	hA = 0
	if dC == hA {
		hD = hA
		goto bB
	}
	hB = uZ
	hC = u0
	nl = dC
gW:
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(hB))))
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(hC))))
	if nm != nn {
		goto gX
	}
	no = 1
	np = nl + -1
	if np != 0 {
		hB = hB + no
		hC = hC + no
		nl = np
		goto gW
	}
	hD = hA
bB:
	cV = base.B2i32(hD == 0)
	a5 = dC
q:
	switch nf {
	case 0:
		goto gY
	case 1:
		goto gZ
	default:
		ax = a5
	}
l:
	if cV == 0 {
		a7 = ax
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(eM)+37)) = uint8(t4)
	Fn10252(m, c+448, mJ, c+384, eM)
	a = m.M
	nx = *(*int32)(unsafe.Add(a, uint32(c)+448))
	switch nx + 1 {
	case 0:
		nR = ax
		goto bC
	case 1:
		goto g0
	default:
		e0 = nx
	}
g1:
	AM = *(*int64)(unsafe.Add(a, uint32(c)+468))
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = AM
	AN = *(*int64)(unsafe.Add(a, uint32(c)+476))
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = AN
	ve = *(*int32)(unsafe.Add(a, uint32(c)+484))
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = ve
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+464))
	hK = *(*int32)(unsafe.Add(a, uint32(c)+460))
	hL = *(*int32)(unsafe.Add(a, uint32(c)+456))
	hM = *(*int32)(unsafe.Add(a, uint32(c)+452))
	nz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < nz {
		fm = e0
		fn = hJ
		fo = hK
		fp = hM
		fq = hL
		goto M
	}
	hN = nz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hN
	if hN != 0 {
		fh = e0
		fi = hJ
		fj = hK
		h8 = hN
		fk = hM
		fl = hL
		goto bu
	}
	Fn2144(m, d)
	a = m.M
	h3 = e0
	h4 = hJ
	h5 = hK
	h6 = hM
	h7 = hL
	goto as
gH:
	m2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < m2 {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = m2 + 1
g2:
	m3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < m3 {
		goto g3
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = m3 + 1
g3:
	Fn10898(m, c+448, 0, d)
	a = m.M
	dz = Fn12723(m, 48)
	a = m.M
	if dz == 0 {
		goto gr
	}
	Ak = *(*int64)(unsafe.Add(a, uint32(c)+456))
	*(*int64)(unsafe.Add(a, uint32(dz)+8)) = Ak
	Al = *(*int64)(unsafe.Add(a, uint32(c)+448))
	*(*int64)(unsafe.Add(a, uint32(dz))) = Al
	uv = 0
	Am = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(ac)+32)) = Am
	An = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(ac)+24)) = An
	Ao = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(ac)+16)) = Ao
	Ap = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = Ap
	Aq = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(ac))) = Aq
	ht = *(*int32)(unsafe.Add(a, uint32(c)+20))
	uw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ht != uw {
		goto bD
	}
	eT = c + 12
	ux = m.G0
	b3 = ux - 16
	m.G0 = b3
	hu = 4
	m4 = *(*int32)(unsafe.Add(a, uint32(eT)))
	uy = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	m5 = m4 << 1
	if uint32(hu) < uint32(m5) {
		goto g4
	}
	hv = hu
g5:
	Fn8635(m, b3+hu, m4, uy, hv, 8, 72)
	a = m.M
	uz = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if uz != 1 {
		goto g6
	}
	uA = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	uB = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	Fn8633(m, uA, uB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gG:
	m0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < m0 {
		goto J
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = m1
	if m1 != 0 {
		goto J
	}
	Fn2144(m, d)
	a = m.M
	goto J
bD:
	uD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ae = uD + ht*72
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(ae))) = -1
	Ar = *(*int64)(unsafe.Add(a, uint32(c)+520))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = Ar
	m6 = 1
	*(*int32)(unsafe.Add(a, uint32(ae)+64)) = m6
	*(*int32)(unsafe.Add(a, uint32(ae)+60)) = dz
	*(*int32)(unsafe.Add(a, uint32(ae)+56)) = 3
	As = *(*int64)(unsafe.Add(a, uint32(c)+528))
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = As
	At = *(*int64)(unsafe.Add(a, uint32(c)+536))
	*(*int64)(unsafe.Add(a, uint32(ae)+24)) = At
	Au = *(*int64)(unsafe.Add(a, uint32(c)+544))
	*(*int64)(unsafe.Add(a, uint32(ae)+32)) = Au
	Av = *(*int64)(unsafe.Add(a, uint32(c)+552))
	*(*int64)(unsafe.Add(a, uint32(ae)+40)) = Av
	Aw = *(*int64)(unsafe.Add(a, uint32(c)+560))
	*(*int64)(unsafe.Add(a, uint32(ae)+48)) = Aw
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ht + m6
	cY = dz
	goto k
g4:
	hv = m5
	goto g5
g6:
	uC = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	*(*int32)(unsafe.Add(a, uint32(eT))) = hv
	*(*int32)(unsafe.Add(a, uint32(eT)+4)) = uC
	m.G0 = b3 + 16
	goto bD
gL:
	na = t6
	goto gM
bE:
	n3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n3 {
		cZ = fc
		goto O
	}
	hY = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hY
	if hY != 0 {
		h2 = hY
		ff = fc
		goto bw
	}
	Fn2144(m, d)
	a = m.M
	cY = fc
	goto k
g0:
	nW = *(*int32)(unsafe.Add(a, uint32(hd)+4))
	nX = *(*int32)(unsafe.Add(a, uint32(hd)+8))
	if nX == 0 {
		goto g7
	}
	nY = nX
	b8 = nW
g8:
	Fn9357(m, b8+16)
	a = m.M
	nZ = b8 + 56
	vL = *(*int32)(unsafe.Add(a, uint32(nZ)))
	if vL == -1 {
		goto g9
	}
	Fn9358(m, nZ)
	a = m.M
g9:
	vM = *(*int32)(unsafe.Add(a, uint32(b8)))
	if vM != -1 {
		goto ha
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b8+4)))
	vN = 0
	vO = *(*int32)(unsafe.Add(a, _consts[0]))
	if vN < vO {
		goto hb
	}
	Fn8601(m, fb)
	a = m.M
Q:
	n2 = nY + -1
	if n2 != 0 {
		nY = n2
		b8 = b8 + 72
		goto g8
	}
g7:
	vP = *(*int32)(unsafe.Add(a, uint32(hd)))
	if vP == 0 {
		goto hc
	}
	Fn12725(m, nW)
	a = m.M
hc:
	fc = ax
	goto bE
bC:
	dF = c + 520
	vD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+452))
	vE = m.G0
	cW = vE - 48
	m.G0 = cW
	vF = Fn1807(m, vD, d, e8)
	a = m.M
	if -1 < vF {
		pZ = 0
		goto hd
	}
	e9 = Fn4125(m)
	a = m.M
	if e9 == 0 {
		goto he
	}
	vG = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	vH = *(*int32)(unsafe.Add(a, _consts[5]))
	if vH == 2 {
		goto hf
	}
	Fn8564(m, cW+47)
	a = m.M
hf:
	vI = *(*int32)(unsafe.Add(a, _consts[6]))
	if vG == vI {
		goto hg
	}
	Fn8565(m, cW+8, e9)
	a = m.M
hh:
	fa = cW + 8
	A0 = *(*int64)(unsafe.Add(a, uint32(fa)+24))
	*(*int64)(unsafe.Add(a, uint32(dF)+32)) = A0
	A1 = *(*int64)(unsafe.Add(a, uint32(fa)+16))
	*(*int64)(unsafe.Add(a, uint32(dF)+24)) = A1
	A2 = *(*int64)(unsafe.Add(a, uint32(fa)+8))
	*(*int64)(unsafe.Add(a, uint32(dF)+16)) = A2
	A3 = *(*int64)(unsafe.Add(a, uint32(fa)))
	*(*int64)(unsafe.Add(a, uint32(dF)+8)) = A3
	pZ = 1
hd:
	*(*int64)(unsafe.Add(a, uint32(dF))) = pZ
	nS = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < nS {
		goto bF
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = nT
	if nT != 0 {
		goto bF
	}
	Fn2144(m, e8)
	a = m.M
bF:
	nU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < nU {
		goto bG
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = nV
	if nV != 0 {
		goto bG
	}
	Fn2144(m, d)
	a = m.M
bG:
	m.G0 = cW + 48
	vJ = *(*int32)(unsafe.Add(a, uint32(c)+520))
	if vJ == 0 {
		cY = nR
		goto k
	}
	A4 = *(*int64)(unsafe.Add(a, uint32(c)+540))
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = A4
	A5 = *(*int64)(unsafe.Add(a, uint32(c)+548))
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = A5
	vK = *(*int32)(unsafe.Add(a, uint32(c)+556))
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = vK
	goto bx
hi:
	hO = *(*int32)(unsafe.Add(a, uint32(c)+460))
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+456))
	vf = *(*int32)(unsafe.Add(a, uint32(c)+452))
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = vf
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = e1
	nA = hO * 72
	nB = e1 + nA
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = nB
	if hO == 0 {
		hV = e1
		hW = hO
		goto au
	}
	K = e1
	nC = nA
hj:
	dE = *(*int32)(unsafe.Add(a, uint32(K+56)))
	if dE == -2 {
		goto hk
	}
	AO = *(*int64)(unsafe.Add(a, uint32(K+60)))
	*(*int64)(unsafe.Add(a, uint32(mH))) = AO
	vg = *(*int32)(unsafe.Add(a, uint32(K+68)))
	*(*int32)(unsafe.Add(a, uint32(mH)+8)) = vg
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = dE
	AP = *(*int64)(unsafe.Add(a, uint32(K)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+640)) = AP
	AQ = *(*int64)(unsafe.Add(a, uint32(K)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+632)) = AQ
	AR = *(*int64)(unsafe.Add(a, uint32(K)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+624)) = AR
	AS = *(*int64)(unsafe.Add(a, uint32(K)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = AS
	AT = *(*int64)(unsafe.Add(a, uint32(K)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+608)) = AT
	AU = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+600)) = AU
	AV = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(c)+592)) = AV
	nD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < nD {
		goto hl
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = nD + 1
hl:
	Fn10898(m, c+520, 0, d)
	a = m.M
	if dE == -1 {
		goto hm
	}
	hP = *(*int32)(unsafe.Add(a, uint32(c)+656))
	if hP != dE {
		goto bH
	}
	e2 = c + 648
	vh = m.G0
	b5 = vh - 16
	m.G0 = b5
	hQ = 4
	nE = *(*int32)(unsafe.Add(a, uint32(e2)))
	vi = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	nF = nE << 1
	if uint32(hQ) < uint32(nF) {
		goto hn
	}
	hR = hQ
ho:
	Fn8635(m, b5+hQ, nE, vi, hR, 8, 16)
	a = m.M
	vj = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	if vj != 1 {
		goto hp
	}
	vk = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	vl = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	Fn8633(m, vk, vl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	vd = 0
	*(*uint8)(unsafe.Add(a, uint32(eM)+37)) = uint8(vd)
	Fn10252(m, c+448, mJ, c+384, eM)
	a = m.M
	ny = *(*int32)(unsafe.Add(a, uint32(c)+448))
	switch ny + 1 {
	case 0:
		nR = a7
		goto bC
	case 1:
		goto hi
	default:
		e0 = ny
		goto g1
	}
gS:
	if 1073741823 < dA {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dA + 1
hq:
	Fn10898(m, c+520, 0, d)
	a = m.M
	u8 = *(*int32)(unsafe.Add(a, uint32(c)+520))
	switch u8 {
	case 0:
		goto hr
	case 1:
		goto hs
	default:
		a7 = aw
		goto e
	}
gU:
	dD = *(*int32)(unsafe.Add(a, uint32(c)+188))
	u1 = *(*int32)(unsafe.Add(a, uint32(c)+532))
	if dD != u1 {
		cV = eV
		a5 = dD
		goto q
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(c)+184))
	u3 = *(*int32)(unsafe.Add(a, uint32(c)+528))
	hE = 0
	if dD == hE {
		hH = hE
		goto bI
	}
	hF = u2
	hG = u3
	nq = dD
ht:
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(hF))))
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(hG))))
	if nr != ns {
		goto hu
	}
	nt = 1
	nu = nq + -1
	if nu != 0 {
		hF = hF + nt
		hG = hG + nt
		nq = nu
		goto ht
	}
	hH = hE
bI:
	cV = base.B2i32(hH == 0)
	a5 = dD
	goto q
gV:
	AK = *(*int64)(unsafe.Add(a, uint32(c)+184))
	AL = *(*int64)(unsafe.Add(a, uint32(c)+528))
	cV = base.B2i32(AK == AL)
	a5 = aw
	goto q
gR:
	ng = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ng {
		goto hv
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ng + 1
hv:
	dB = c + 520
	uQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	uR = m.G0
	cU = uR - 48
	m.G0 = cU
	uS = Fn1807(m, uQ, d, w)
	a = m.M
	if -1 < uS {
		pY = 0
		goto hw
	}
	eW = Fn4125(m)
	a = m.M
	if eW == 0 {
		goto hx
	}
	uT = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	uU = *(*int32)(unsafe.Add(a, _consts[5]))
	if uU == 2 {
		goto hy
	}
	Fn8564(m, cU+47)
	a = m.M
hy:
	uV = *(*int32)(unsafe.Add(a, _consts[6]))
	if uT == uV {
		goto hz
	}
	Fn8565(m, cU+8, eW)
	a = m.M
hA:
	eX = cU + 8
	AE = *(*int64)(unsafe.Add(a, uint32(eX)+24))
	*(*int64)(unsafe.Add(a, uint32(dB)+32)) = AE
	AF = *(*int64)(unsafe.Add(a, uint32(eX)+16))
	*(*int64)(unsafe.Add(a, uint32(dB)+24)) = AF
	AG = *(*int64)(unsafe.Add(a, uint32(eX)+8))
	*(*int64)(unsafe.Add(a, uint32(dB)+16)) = AG
	AH = *(*int64)(unsafe.Add(a, uint32(eX)))
	*(*int64)(unsafe.Add(a, uint32(dB)+8)) = AH
	pY = 1
hw:
	*(*int64)(unsafe.Add(a, uint32(dB))) = pY
	nh = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < nh {
		goto bJ
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ni
	if ni != 0 {
		goto bJ
	}
	Fn2144(m, w)
	a = m.M
bJ:
	nj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < nj {
		goto bK
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = nk
	if nk != 0 {
		goto bK
	}
	Fn2144(m, d)
	a = m.M
bK:
	m.G0 = cU + 48
	uW = *(*int32)(unsafe.Add(a, uint32(c)+520))
	if uW == 0 {
		cY = hy
		goto k
	}
	AI = *(*int64)(unsafe.Add(a, uint32(c)+540))
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = AI
	AJ = *(*int64)(unsafe.Add(a, uint32(c)+548))
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = AJ
	uX = *(*int32)(unsafe.Add(a, uint32(c)+556))
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = uX
	goto bx
hz:
	Fn8570(m, eW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hx:
	Fn8566(m, cU+8)
	a = m.M
	goto hA
gX:
	hD = nm - nn
	goto bB
hu:
	hH = nr - ns
	goto bI
gZ:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+524))
	u6 = 0
	u7 = *(*int32)(unsafe.Add(a, _consts[0]))
	if u6 < u7 {
		goto hB
	}
	Fn8601(m, a6)
	a = m.M
	ax = a6
	goto l
gY:
	u4 = *(*int32)(unsafe.Add(a, uint32(c)+524))
	if u4 == 0 {
		ax = a5
		goto l
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(c)+528))
	Fn12726(m, u5)
	a = m.M
	ax = a5
	goto l
hB:
	nv = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < nv {
		ax = a6
		goto l
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = nw
	if nw != 0 {
		ax = a6
		goto l
	}
	Fn2144(m, a6)
	a = m.M
	ax = a6
	goto l
hs:
	eY = *(*int32)(unsafe.Add(a, uint32(c)+524))
	vb = 0
	vc = *(*int32)(unsafe.Add(a, _consts[0]))
	if vb < vc {
		goto hC
	}
	Fn8601(m, eY)
	a = m.M
	a7 = aw
	goto e
hr:
	u9 = *(*int32)(unsafe.Add(a, uint32(c)+524))
	if u9 == 0 {
		a7 = aw
		goto e
	}
	va = *(*int32)(unsafe.Add(a, uint32(c)+528))
	Fn12726(m, va)
	a = m.M
	a7 = aw
	goto e
hC:
	hI = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < hI {
		a7 = hI
		goto e
	}
	eZ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = eZ
	if eZ != 0 {
		a7 = eZ
		goto e
	}
	Fn2144(m, eY)
	a = m.M
	a7 = eZ
	goto e
au:
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = hV
	e6 = c + 392
	nL = *(*int32)(unsafe.Add(a, uint32(e6)+12))
	hX = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	vw = base.I32_div_u_s(nL-hX, int32(72))
	if nL == hX {
		goto hD
	}
	b7 = hX
	nM = vw
hE:
	Fn9357(m, b7+16)
	a = m.M
	nN = b7 + 56
	vx = *(*int32)(unsafe.Add(a, uint32(nN)))
	if vx == -1 {
		goto hF
	}
	Fn9358(m, nN)
	a = m.M
hF:
	vy = *(*int32)(unsafe.Add(a, uint32(b7)))
	if vy != -1 {
		goto hG
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(b7+4)))
	vz = 0
	vA = *(*int32)(unsafe.Add(a, _consts[0]))
	if vz < vA {
		goto hH
	}
	Fn8601(m, e7)
	a = m.M
R:
	nQ = nM + -1
	if nQ != 0 {
		b7 = b7 + 72
		nM = nQ
		goto hE
	}
hD:
	vB = *(*int32)(unsafe.Add(a, uint32(e6)+8))
	if vB == 0 {
		goto hI
	}
	vC = *(*int32)(unsafe.Add(a, uint32(e6)))
	Fn12725(m, vC)
	a = m.M
hI:
	fc = hW
	goto bE
hk:
	hV = K + 72
	hW = dE
	goto au
hJ:
	hV = nB
	hW = e4
	goto au
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = nH
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	vo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e4 != vo {
		goto bM
	}
	e5 = c + 12
	vp = m.G0
	b6 = vp - 16
	m.G0 = b6
	hS = 4
	nI = *(*int32)(unsafe.Add(a, uint32(e5)))
	vq = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	nJ = nI << 1
	if uint32(hS) < uint32(nJ) {
		goto hK
	}
	hT = hS
hL:
	Fn8635(m, b6+hS, nI, vq, hT, 8, 72)
	a = m.M
	vr = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	if vr != 1 {
		goto hM
	}
	vs = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	vt = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	Fn8633(m, vs, vt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hm:
	e3 = Fn12723(m, 48)
	a = m.M
	if e3 == 0 {
		goto gq
	}
	AY = *(*int64)(unsafe.Add(a, uint32(c)+528))
	*(*int64)(unsafe.Add(a, uint32(e3)+8)) = AY
	AZ = *(*int64)(unsafe.Add(a, uint32(c)+520))
	*(*int64)(unsafe.Add(a, uint32(e3))) = AZ
	*(*int32)(unsafe.Add(a, uint32(c)+652)) = e3
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = 3
	nH = 1
	goto bL
bH:
	vn = *(*int32)(unsafe.Add(a, uint32(c)+652))
	nG = vn + hP<<4
	AW = *(*int64)(unsafe.Add(a, uint32(c)+520))
	*(*int64)(unsafe.Add(a, uint32(nG))) = AW
	AX = *(*int64)(unsafe.Add(a, uint32(c)+528))
	*(*int64)(unsafe.Add(a, uint32(nG)+8)) = AX
	nH = hP + 1
	goto bL
hn:
	hR = nF
	goto ho
hp:
	vm = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	*(*int32)(unsafe.Add(a, uint32(e2))) = hR
	*(*int32)(unsafe.Add(a, uint32(e2)+4)) = vm
	m.G0 = b5 + 16
	goto bH
bM:
	hU = 72
	vv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, vv+e4*hU, c+592, hU)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e4 + 1
	nK = nC + -72
	if nK != 0 {
		K = K + hU
		nC = nK
		goto hj
	}
	goto hJ
hK:
	hT = nJ
	goto hL
hM:
	vu = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	*(*int32)(unsafe.Add(a, uint32(e5))) = hT
	*(*int32)(unsafe.Add(a, uint32(e5)+4)) = vu
	m.G0 = b6 + 16
	goto bM
hG:
	Fn9645(m, b7)
	a = m.M
	goto R
hH:
	nO = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < nO {
		goto R
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = nP
	if nP != 0 {
		goto R
	}
	Fn2144(m, e7)
	a = m.M
	goto R
hg:
	Fn8570(m, e9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
he:
	Fn8566(m, cW+8)
	a = m.M
	goto hh
ha:
	Fn9645(m, b8)
	a = m.M
	goto Q
hb:
	n0 = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < n0 {
		goto Q
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = n1
	if n1 != 0 {
		goto Q
	}
	Fn2144(m, fb)
	a = m.M
	goto Q
gC:
	h0 = n5
	goto gD
gE:
	vV = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	*(*int32)(unsafe.Add(a, uint32(fd))) = h0
	*(*int32)(unsafe.Add(a, uint32(fd)+4)) = vV
	m.G0 = b9 + 16
	goto br
gu:
	fe = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	vZ = 0
	v0 = *(*int32)(unsafe.Add(a, _consts[0]))
	if vZ < v0 {
		goto hN
	}
	Fn8601(m, fe)
	a = m.M
	goto i
gt:
	vX = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	if vX == 0 {
		goto i
	}
	vY = *(*int32)(unsafe.Add(a, uint32(cX)+8))
	Fn12725(m, vY)
	a = m.M
	goto i
hN:
	n8 = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < n8 {
		goto i
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = n9
	if n9 != 0 {
		goto i
	}
	Fn2144(m, fe)
	a = m.M
	goto i
bv:
	Fn2144(m, w)
	a = m.M
	goto P
gn:
	if 1073741823 < fg {
		goto P
	}
	oc = fg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = oc
	if oc != 0 {
		goto P
	}
	goto bv
bs:
	Fn2144(m, w)
	a = m.M
	goto N
gm:
	if 1073741823 < fr {
		goto N
	}
	oh = fr + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = oh
	if oh != 0 {
		goto N
	}
	goto bs
gj:
	Fn9645(m, ca)
	a = m.M
	goto L
gk:
	on = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < on {
		goto L
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = oo
	if oo != 0 {
		goto L
	}
	Fn2144(m, ft)
	a = m.M
	goto L
bq:
	Fn2144(m, w)
	a = m.M
	goto K
ge:
	if 1073741823 < fu {
		goto K
	}
	or = fu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = or
	if or != 0 {
		goto K
	}
	goto bq
gf:
	if 1073741823 < fv {
		cb = F
		goto h
	}
	ot = fv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ot
	if ot != 0 {
		cb = F
		goto h
	}
	ib = F
	goto ar
f2:
	wo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = wo
	oz = -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = oz
	oA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if oA == oz {
		al = b
		ay = t
		goto c
	}
	switch oA {
	case 0:
		goto hO
	case 1:
		goto hP
	default:
		al = b
		ay = t
		goto c
	}
f4:
	fw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	wm = 0
	wn = *(*int32)(unsafe.Add(a, _consts[0]))
	if wm < wn {
		goto hQ
	}
	Fn8601(m, fw)
	a = m.M
	T = b
	af = t
	goto d
f3:
	wk = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if wk == 0 {
		T = b
		af = t
		goto d
	}
	wl = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn12726(m, wl)
	a = m.M
	T = b
	af = t
	goto d
hQ:
	ox = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < ox {
		T = b
		af = t
		goto d
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = oy
	if oy != 0 {
		T = b
		af = t
		goto d
	}
	Fn2144(m, fw)
	a = m.M
	T = b
	af = t
	goto d
hP:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	wr = 0
	ws = *(*int32)(unsafe.Add(a, _consts[0]))
	if wr < ws {
		goto hR
	}
	Fn8601(m, fx)
	a = m.M
	al = b
	ay = t
	goto c
hO:
	wp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if wp == 0 {
		al = b
		ay = t
		goto c
	}
	wq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn12726(m, wq)
	a = m.M
	al = b
	ay = t
	goto c
hR:
	oB = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < oB {
		al = b
		ay = t
		goto c
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = oC
	if oC != 0 {
		al = b
		ay = t
		goto c
	}
	Fn2144(m, fx)
	a = m.M
	al = b
	ay = t
	goto c
f1:
	fy = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	ww = 0
	wx = *(*int32)(unsafe.Add(a, _consts[0]))
	if ww < wx {
		goto hS
	}
	Fn8601(m, fy)
	a = m.M
	goto g
f0:
	wu = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	if wu == 0 {
		goto g
	}
	wv = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	Fn12725(m, wv)
	a = m.M
	goto g
hS:
	oJ = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < oJ {
		goto g
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = oK
	if oK != 0 {
		goto g
	}
	Fn2144(m, fy)
	a = m.M
	goto g
fZ:
	fz = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	wB = 0
	wC = *(*int32)(unsafe.Add(a, _consts[0]))
	if wB < wC {
		goto hT
	}
	Fn8601(m, fz)
	a = m.M
	goto f
fY:
	wz = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	if wz == 0 {
		goto f
	}
	wA = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	Fn12725(m, wA)
	a = m.M
	goto f
hT:
	oT = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < oT {
		goto f
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = oU
	if oU != 0 {
		goto f
	}
	Fn2144(m, fz)
	a = m.M
	goto f
fU:
	Fn9645(m, cd)
	a = m.M
	goto I
fV:
	o8 = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < o8 {
		goto I
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = o9
	if o9 != 0 {
		goto I
	}
	Fn2144(m, fA)
	a = m.M
	goto I
co:
	Fn9645(m, ce)
	a = m.M
	goto r
cp:
	ph = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < ph {
		goto r
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = pi
	if pi != 0 {
		goto r
	}
	Fn2144(m, fB)
	a = m.M
	goto r
}
func Fn12474(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = c
		*(*int32)(unsafe.Add(a, uint32(l1))) = b - c
		return 0
	}
	return 28
}
