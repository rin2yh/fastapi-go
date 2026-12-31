//go:build !arm64 && !amd64

package p17

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p16"
	"unsafe"
)

func Fn2244(m *base.Module, l0 int32) int32 {
	a := m.M
	var Al, b, Am, jh, An, Ao, Ap, ji, jj, f1, gJ, jk, jl, jm, jn, jo int32
	var jp, gK, Aq, Ar, As, At, gL, jq, gM, jr, Au, js, gN, Av, jt, Aw int32
	var ju, jv, jw, jx, jy, jz, jA, gO, aL, eB, jB, jC, gP, Ax, Ay, do int32
	var f2, bV, Az, AA, jD, jE, AB, jF, jG, gQ, eC, AC, AD, gR, f3, gS int32
	var gT, f4, f5, gU, gV, f6, gW, AE, AF, jH, jI, f7, AG, f8, jJ, jK int32
	var AH, jL, jM, gX, f9, jN, jO, jP, gY, gZ, jQ, jR, jS, jT, jU, g0 int32
	var jV, AI, AJ, AK, jW, jX, AL, jY, AM, jZ, AN, eD, eE, j0, j1, j2 int32
	var j3, j4, AO, j5, AP, AQ, AR, j6, eF, j7, j8, j9, ka, AS, AT, kb int32
	var AU, AV, g1, AW, kc, AX, AY, AZ, g2, A0, A1, A2, A3, g3, A4, A5 int32
	var kd, A6, A7, A8, A9, Ba, Bb, Bc, Bd, a9, Be, ke, Bf, Bg, bW, kf int32
	var Bh, kg, dp, kh, Bi, Bj, Bk, ki, kj, kk, kl, km, Bl, Bm, bX, kn int32
	var Bn, ko, dq, kp, Bo, Bp, Bq, kq, kr, ks, kt, ku, Br, Bs, bY, kv int32
	var Bt, Bu, dr, kw, kx, Bv, Bw, Bx, ky, kz, kA, kB, g4, g5, By, kC int32
	var Bz, d, kD, eG, kE, BA, BB, BC, BD, bi, BE, BF, g6, kF, BG, BH int32
	var BI, kG, BJ, BK, kH, kI, kJ, kK, g7, g8, eH, BL, BM, BN, BO, ds int32
	var BP, g9, BQ, BR, bZ, kL, kM, BS, BT, BU, kN, BV, BW, kO, kP, kQ int32
	var kR, ha, hb, eI, BX, BY, BZ, B0, dt, B1, hc, B2, B3, b0, kS, kT int32
	var B4, B5, B6, kU, B7, B8, kV, kW, kX, kY, hd, he, eJ, B9, Ca, Cb int32
	var Cc, du, Cd, hf, Ce, Cf, b1, kZ, k0, Cg, Ch, Ci, k1, Cj, Ck, k2 int32
	var k3, k4, k5, hg, hh, eK, Cl, Cm, Cn, Co, dv, Cp, hi, Cq, Cr, b2 int32
	var k6, k7, Cs, Ct, Cu, k8, Cv, Cw, k9, la, lb, lc, ld, hj, eL, Cx int32
	var Cy, Cz, CA, br, CB, CC, CD, CE, le, CF, CG, lf, lg, lh, li, lj int32
	var hk, eM, CH, CI, CJ, CK, bs, CL, CM, CN, CO, lk, CP, CQ, ll, lm int32
	var ln, lo, lp, hl, eN, CR, CS, CT, CU, bt, CV, CW, CX, CY, lq, CZ int32
	var C0, lr, ls, lt, lu, lv, C1, C2, lw, C3, b3, C4, lx, ly, C5, C6 int32
	var C7, lz, lA, lB, lC, hm, hn, C8, lD, C9, k, lE, eO, lF, Da, Db int32
	var Dc, Dd, bj, De, Df, ho, lG, Dg, Dh, Di, lH, Dj, Dk, lI, lJ, lK int32
	var lL, hp, hq, eP, Dl, Dm, Dn, Do, dw, Dp, hr, Dq, Dr, b4, lM, lN int32
	var Ds, Dt, Du, lO, Dv, Dw, lP, lQ, lR, lS, hs, ht, eQ, Dx, Dy, Dz int32
	var DA, dx, DB, hu, DC, DD, b5, lT, lU, DE, DF, DG, lV, DH, DI, lW int32
	var lX, lY, lZ, l1, hv, eR, DJ, DK, DL, DM, bu, DN, DO, DP, DQ, l2 int32
	var DR, DS, l3, l4, l5, l6, l7, hw, eS, DT, DU, DV, DW, bv, DX, DY int32
	var DZ, D0, l8, D1, D2, l9, ma, mb, mc, md, hx, eT, D3, D4, D5, D6 int32
	var bw, D7, D8, D9, Ea, me, Eb, Ec, mf, mg, mh, mi, mj, Ed, Ee, mk int32
	var Ef, b6, Eg, hy, ml, Eh, Ei, Ej, mm, mn, mo, mp, Ek, aj, mq, ga int32
	var v, mr, ms, mt, G, hz, hA, mu, El, Em, g, mv, En, Eo, mw, mx int32
	var eU, Ep, Eq, Er, Es, b7, Et, my, Eu, Ev, Ew, mz, mA, mB, eV, Ex int32
	var Ey, Ez, EA, bx, EB, EC, ED, EE, mC, EF, EG, mD, mE, mF, mG, mH int32
	var hB, eW, EH, EI, EJ, EK, dy, EL, hC, EM, EN, b8, mI, mJ, EO, EP int32
	var EQ, mK, ER, ES, mL, mM, mN, mO, mP, hD, eX, ET, EU, EV, EW, dz int32
	var EX, hE, EY, EZ, b9, mQ, mR, E0, E1, E2, mS, E3, E4, mT, mU, mV int32
	var mW, mX, eY, E5, E6, E7, E8, by, E9, Fa, Fb, Fc, mY, Fd, Fe, mZ int32
	var m0, m1, m2, eZ, Ff, Fg, Fh, Fi, ca, Fj, cb, m3, m4, Fk, Fl, Fm int32
	var m5, Fn, Fo, m6, m7, m8, m9, na, hF, e0, Fp, Fq, Fr, Fs, bz, Ft int32
	var Fu, Fv, Fw, nb, Fx, Fy, nc, nd, ne, nf, ng, Fz, FA, cc, FB, nh int32
	var ni, FC, FD, FE, nj, nk, nl, nm, nn, no, np, nq, nr, e1, FF, FG int32
	var FH, FI, cd, FJ, ns, FK, FL, FM, nt, nu, nv, hG, FN, nw, FO, J int32
	var FP, FQ, FR, nx, FS, FT, FU, FV, ny, gb, hH, FW, FX, bA, FY, nz int32
	var FZ, nA, F0, F1, dA, hI, nB, nC, hJ, F2, F3, ce, nD, nE, F4, F5 int32
	var F6, nF, F7, F8, nG, nH, nI, nJ, e2, F9, Ga, Gb, Gc, cf, Gd, cg int32
	var nK, nL, Ge, Gf, Gg, nM, Gh, Gi, nN, nO, nP, nQ, nR, Gj, Gk, Gl int32
	var ch, Gm, nS, nT, Gn, Go, Gp, nU, nV, nW, nX, Gq, Gr, dB, ak, nY int32
	var nZ, n0, gc, aG, n1, n2, n3, aX, hK, n4, n5, Gs, aM, n6, Gt, Gu int32
	var n7, n8, Gv, Gw, n9, oa, ob, Gx, Gy, oc, hL, Gz, GA, ci, GB, od int32
	var oe, GC, GD, GE, of, og, oh, oi, oj, ok, ol, om, on, gd, GF, oo int32
	var GG, GH, E, hM, op, aV, GI, GJ, GK, oq, GL, GM, GN, GO, or, ge int32
	var GP, GQ, bB, GR, os, GS, ot, GT, GU, dC, ou, ov, hN, GV, GW, cj int32
	var ow, ox, GX, GY, GZ, oy, G4, Ha, oz, oA, oB, oC, e3, Hb, Hc, Hd int32
	var He, ck, Hf, cl, oD, oE, oF, Hg, Hh, Hi, oG, Hj, Hk, oH, oI, oJ int32
	var oK, oL, e4, Hl, Hm, Hn, Ho, bk, oM, Hp, Hq, Hr, Hs, Ht, oN, Hu int32
	var Hv, oO, oP, oQ, oR, oS, oT, oU, oV, hO, e5, Hw, Hx, Hy, Hz, dD int32
	var HA, hP, HB, HC, cm, oW, oX, HD, HE, HF, oY, HG, HH, oZ, o0, o1 int32
	var o2, o3, HI, HJ, HK, bC, HL, o4, o5, o6, o7, HM, HN, HO, o8, o9 int32
	var pa, pb, HP, HQ, dE, pc, pd, al, pe, pf, pg, aH, ph, pi, pj, aY int32
	var pk, pl, pm, HR, aN, pn, HS, HT, po, pp, HU, HV, pq, pr, ps, HW int32
	var HX, pt, hQ, pu, HY, HZ, cn, H0, pv, pw, H1, H2, H3, px, py, pz int32
	var pA, pB, pC, pD, pE, hR, hS, H4, pF, H5, h, O, H6, H7, H8, pG int32
	var H9, Ia, Ib, Ic, pH, hT, pI, e6, Id, Ie, If, Ig, dF, Ih, hU, Ii int32
	var Ij, co, pJ, pK, Ik, Il, Im, pL, In, Io, pM, pN, pO, pP, e7, Ip int32
	var Iq, Ir, Is, cp, It, cq, pQ, pR, Iu, Iv, Iw, pS, Ix, Iy, pT, pU int32
	var pV, pW, pX, hV, e8, Iz, IA, IB, IC, bl, ID, IE, IF, IG, IH, pY int32
	var II, IJ, pZ, p0, p1, p2, hW, hX, e9, IK, IL, IM, IN, dG, IO, hY int32
	var IP, IQ, cr, p3, p4, IR, IS, IT, p5, IU, IV, p6, p7, p8, p9, hZ int32
	var h0, fa, IW, IX, IY, IZ, dH, I0, h1, I1, I2, cs, qa, qb, I3, I4 int32
	var I5, qc, I6, I7, qd, qe, qf, qg, qh, I8, I9, Ja, bD, Jb, qi, qj int32
	var qk, ql, Jc, Jd, Je, qm, qn, qo, qp, Jf, Jg, dI, h2, qq, am, qr int32
	var qs, qt, aI, h3, qu, qv, qw, aZ, h4, qx, qy, Jh, aO, qz, Ji, Jj int32
	var qA, qB, Jk, Jl, qC, qD, qE, Jm, Jn, qF, h5, qG, Jo, Jp, ct, Jq int32
	var qH, qI, Jr, Js, Jt, qJ, qK, qL, qM, qN, qO, qP, qQ, Ju, Jv, dJ int32
	var qR, qS, an, qT, qU, qV, aJ, qW, qX, fb, a0, h6, qY, qZ, Jw, aP int32
	var q0, Jx, Jy, q1, q2, h7, fc, Jz, JA, JB, JC, dK, JD, h8, JE, JF int32
	var cu, q3, q4, JG, JH, JI, q5, JJ, JK, q6, q7, q8, q9, JL, JM, cv int32
	var JN, ra, rb, JO, JP, JQ, rc, rd, re, rf, rg, rh, ri, rj, JR, JS int32
	var dL, rk, h9, ao, rl, rm, rn, aK, ro, rp, a1, gf, ia, rq, rr, JT int32
	var aQ, rs, JU, JV, rt, ru, JW, JX, rv, rw, rx, JY, JZ, ry, ib, J0 int32
	var J1, cw, J2, rz, rA, J3, J4, J5, rB, rC, rD, rE, rF, rG, rH, rI int32
	var ic, id, J6, rJ, J7, i, ad, J8, J9, rK, rL, rM, Ka, Kb, rN, gg int32
	var gh, Kc, Kd, bE, Ke, rO, Kf, rP, Kg, Kh, dM, rQ, rR, rS, ie, Ki int32
	var Kj, cx, rT, rU, Kk, Kl, Km, rV, Kn, Ko, rW, rX, rY, rZ, r0, ig int32
	var r1, fd, Kp, Kq, Kr, Ks, cy, Kt, cz, r2, r3, Ku, Kv, Kw, r4, Kx int32
	var Ky, r5, r6, r7, r8, r9, sa, ih, fe, Kz, KA, KB, KC, bm, KD, KE int32
	var KF, KG, KH, sb, KI, KJ, sc, sd, se, sf, ii, ij, ff, KK, KL, KM int32
	var KN, dN, KO, ik, KP, KQ, cA, sg, sh, KR, KS, KT, si, KU, KV, sj int32
	var sk, sl, sm, il, im, fg, KW, KX, KY, KZ, dO, K0, in, K1, K2, cB int32
	var sn, so, K3, K4, K5, sp, K6, K7, sq, sr, ss, st, io, ip, fh, K8 int32
	var K9, La, Lb, dP, Lc, iq, Ld, Le, cC, su, sv, Lf, Lg, Lh, sw, Li int32
	var Lj, sx, sy, sz, sA, sB, Lk, Ll, Lm, bF, sC, Ln, sD, sE, sF, sG int32
	var Lo, Lp, Lq, sH, sI, sJ, sK, ir, is, Lr, sL, Ls, F, sM, ay, it int32
	var Lt, Lu, sN, sO, sP, Lv, Lw, sQ, iu, fi, Lx, Ly, Lz, LA, cD, LB int32
	var cE, sR, sS, LC, LD, LE, sT, LF, LG, sU, sV, sW, sX, sY, fj, LH int32
	var LI, LJ, LK, bn, LL, LM, LN, LO, LP, sZ, LQ, LR, s0, s1, s2, s3 int32
	var iv, fk, LS, LT, LU, LV, dQ, LW, iw, LX, LY, cF, s4, s5, LZ, L0 int32
	var L3, s6, L5, L7, s7, s8, s9, ta, tb, Ma, Mb, Mc, bG, Md, tc, td int32
	var te, tf, Me, Mf, Mg, tg, th, ti, tj, Mh, Mi, dR, ap, tk, tl, tm int32
	var gi, w, tn, to, tp, I, tq, tr, ts, Mj, j, tt, Mk, Ml, tu, tv int32
	var tw, P, tx, ix, Mm, Mn, bH, Mo, ty, Mp, tz, Mq, Mr, dS, tA, tB int32
	var iy, Ms, Mt, cG, tC, tD, Mu, Mv, Mw, tE, Mx, My, tF, tG, tH, tI int32
	var tJ, fl, Mz, MA, MB, MC, bo, MD, ME, MF, MG, MH, tK, MI, MJ, tL int32
	var tM, tN, tO, tP, iz, fm, MK, ML, MM, MN, dT, MO, iA, MP, MQ, cH int32
	var tQ, tR, MR, MS, MT, tS, MU, MV, tT, tU, tV, tW, tX, iB, fn, MW int32
	var MX, MY, MZ, dU, M0, iC, M1, M2, cI, tY, tZ, M3, M4, M5, t0, M6 int32
	var M7, t1, t2, t3, t4, t5, iD, fo, M8, M9, Na, Nb, dV, Nc, iE, Nd int32
	var Ne, cJ, t6, t7, Nf, Ng, Nh, t8, Ni, Nj, t9, ua, ub, uc, Nk, Nl int32
	var bI, Nm, ud, ue, uf, ug, Nn, No, Np, uh, ui, uj, uk, ul, um, un int32
	var uo, Nq, Nr, dW, aq, up, uq, ur, us, af, ut, uu, uv, az, uw, ux int32
	var uy, Ns, N, uz, uA, Nt, Nu, uB, uC, iF, a2, Nv, Nw, bJ, Nx, uD int32
	var Ny, uE, Nz, NA, dX, uF, uG, uH, uI, NB, NC, cK, uJ, uK, ND, NE int32
	var NF, uL, NG, NH, uM, uN, uO, fp, NI, NJ, NK, NL, bp, NM, NN, NO int32
	var NP, NQ, uP, NR, NS, uQ, uR, uS, fq, uT, NT, NU, NV, NW, dY, NX int32
	var uU, NY, NZ, cL, uV, uW, N0, N1, N2, uX, N3, N4, uY, uZ, u0, N5 int32
	var N6, bK, dZ, d0, d1, d2, d3, u1, N7, u2, u3, u4, u5, N8, N9, Oa int32
	var u6, u7, u8, u9, va, vb, vc, vd, iG, iH, Ob, ve, Oc, r, iI, vf int32
	var ae, Od, Oe, vg, vh, vi, Of, Og, vj, gj, Oh, Oi, bL, Oj, vk, Ok int32
	var vl, Ol, Om, d4, vm, vn, vo, iJ, On, Oo, cM, vp, vq, Op, Oq, Or int32
	var vr, Os, Ot, vs, vt, vu, vv, fr, Ou, Ov, Ow, Ox, cN, Oy, cO, vw int32
	var vx, Oz, OA, OB, vy, OC, OD, vz, vA, vB, vC, vD, vE, fs, OE, OF int32
	var OG, OH, bq, OI, OJ, OK, OL, OM, vF, ON, OO, vG, vH, vI, vJ, vK int32
	var iK, ft, OP, OQ, OR, OS, d5, OT, iL, OU, OV, cP, vL, vM, OW, OX int32
	var OY, vN, OZ, O0, vO, vP, vQ, vR, vS, vT, O1, O2, O3, bM, O4, vU int32
	var vV, vW, vX, O5, O6, O7, iM, vY, vZ, v0, v1, v2, iN, O8, v3, O9 int32
	var K, Pa, Pb, v4, v5, v6, Pc, Pd, v7, iO, Pe, Pf, bN, Pg, v8, Ph int32
	var v9, Pi, Pj, d6, wa, wb, iP, Pk, Pl, cQ, wc, wd, we, Pm, Pn, Po int32
	var wf, Pp, Pq, wg, wh, iQ, wi, wj, iR, wk, fu, Pr, Ps, Pt, Pu, cR int32
	var Pv, cS, iS, wl, wm, Pw, Px, Py, wn, Pz, PA, wo, wp, wq, wr, ws int32
	var PB, PC, PD, cT, PE, wt, wu, PF, PG, PH, wv, ww, wx, wy, wz, iT int32
	var PI, wA, PJ, L, PK, PL, wB, wC, wD, PM, PN, wE, gk, iU, PO, PP int32
	var bO, PQ, wF, PR, wG, PS, PT, d7, wH, wI, iV, PU, PV, cU, wJ, wK int32
	var PW, PX, PY, wL, PZ, P0, wM, wN, wO, wP, fv, P1, P2, P3, P4, cV int32
	var P5, cW, wQ, wR, P6, P7, P8, wS, P9, Qa, wT, wU, wV, wW, wX, Qb int32
	var Qc, Qd, cX, Qe, wY, wZ, Qf, Qg, Qh, w0, w1, w2, w3, c, Qi, Qj int32
	var d8, w4, Q, Qk, Ql, Qm, w5, w6, Qn, Qo, d9, w7, Qp, Qq, Qr, w8 int32
	var w9, Qs, Qt, ea, xa, Qu, Qv, Qw, xb, xc, Qx, Qy, eb, xd, Qz, QA int32
	var QB, xe, xf, QC, QD, ec, xg, QE, QF, QG, xh, xi, QH, QI, ed, xj int32
	var QJ, QK, QL, xk, xl, QM, QN, ee, xm, QO, QP, QQ, xn, xo, QR, QS int32
	var ef, xp, QT, QU, QV, xq, xr, QW, QX, eg, xs, QY, QZ, Q0, xt, xu int32
	var Q1, Q2, eh, xv, Q3, Q4, Q5, xw, xx, Q6, Q7, ei, xy, Q8, Q9, Ra int32
	var xz, xA, Rb, Rc, ej, xB, Rd, Re, Rf, xC, xD, Rg, Rh, ek, xE, Ri int32
	var Rj, Rk, xF, xG, Rl, Rm, el, xH, Rn, Ro, Rp, xI, xJ, Rq, Rr, em int32
	var xK, Rs, Rt, Ru, xL, xM, Rv, Rw, en, xN, Rx, Ry, Rz, xO, xP, RA int32
	var RB, eo, xQ, RC, RD, RE, xR, xS, RF, RG, ep, xT, RH, RI, RJ, xU int32
	var xV, RK, RL, eq, xW, RM, RN, RO, xX, xY, RP, RQ, er, xZ, RR, RS int32
	var RT, x0, x1, RU, RV, es, x2, RW, RX, RY, x3, x4, RZ, R0, et, x5 int32
	var R1, R2, R3, x6, x7, x8, x9, R4, R5, R6, ya, yb, yc, gl, R7, yd int32
	var R8, R9, H, fw, Sa, Sb, Sc, Sd, aW, Se, fx, Sf, Sg, ye, Sh, Si int32
	var yf, Sj, Sk, Sl, yg, Sm, Sn, So, Sp, Sq, yh, Sr, Ss, yi, yj, yk int32
	var yl, ym, fy, St, Su, Sv, Sw, bP, Sx, Sy, Sz, SA, yn, SB, SC, yo int32
	var yp, yq, yr, ys, fz, SD, SE, SF, SG, bQ, SH, SI, SJ, SK, yt, SL int32
	var SM, yu, yv, yw, yx, yy, fA, SN, SO, SP, SQ, bR, SR, SS, ST, SU int32
	var yz, SV, SW, yA, yB, yC, yD, yE, SX, SY, SZ, cY, S0, yF, yG, S1 int32
	var S2, S3, yH, yI, yJ, yK, eu, yL, yM, S4, S5, S6, yN, yO, gm, U int32
	var V, W, X, gn, yP, fB, fC, fD, fE, yQ, yR, yS, yT, yU, yV, a3 int32
	var a4, a5, a6, a7, a8, yW, yX, yY, bS, bT, yZ, y0, y1, cZ, c0, c1 int32
	var c2, y2, iW, iX, iY, iZ, i0, y3, i1, i2, i3, i4, y4, y5, y6, y7 int32
	var y8, gp, gq, gr, gs, gt, y9, i5, i6, i7, za, i8, i9, ja, zb, ag int32
	var ah, ai, zc, zd, ze, zf, zg, jb, gu, gv, gw, gx, gy, gz, aR, aS int32
	var aT, aU, zh, fF, fG, fH, zi, zj, zk, zl, zm, zn, zo, zp, zq, zr int32
	var zs, zt, zu, zv, zw, zx, zy, zz, s, t, u, zA, c3, c4, c5, c6 int32
	var c7, zB, zC, zD, zE, zF, c8, c9, da, db, dc, Y, Z, aa, ab, ac int32
	var aA, aB, aC, aD, aE, aF, zG, zH, zI, zJ, zK, zL, zM, zN, zO, zP int32
	var zQ, zR, zS, gA, gB, gC, gD, fI, fJ, R, S, T, zT, l, n, o int32
	var p, q, zU, x, y, z, A, B, C, D, dd, bU, de, df, dg, dh int32
	var di, dj, zV, zW, jc, ba, bb, bc, bd, be, bf, bg, bh, zX, zY, fK int32
	var fL, fM, fN, fO, fP, fQ, ar, as, at, au, av, aw, ax, zZ, z0, fR int32
	var fS, fT, fU, fV, fW, ev, ew, ex, ey, ez, eA, z1, z2, fX, fY, fZ int32
	var dk, f0, z3, z4, gE, gF, gG, gH, z5, z6, dl, dm, dn, z7, z8, z9 int32
	var Aa, Ab, S7, S8, S9, jd, je, Ac, Ad, Ae, Af, e, f, Ta, Ag, Tb int32
	var Tc, jf, Ah, gI, Td, Ai, Aj, Te, Tf, Tg, Th, Ti, Tj, Ak, jg int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Au, BE, BP, B1, Cd, Cp, CB, CL, CV, C4, De, Dp, DB, DN, DX, D7
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Eg, Et, EB, EL, EX, E9, Fj, Ft, FB, FJ, Gd, Gm, GB, Hf, Hp, Hq
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = HA, HL, H0, Ih, It, ID, IE, IO, I0, Jb, Jq, JD, JN, J2, Kt, KD
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = KE, KO, K0, Lc, Ln, LB, LL, LM, LW, Md, MD, ME, MO, M0, Nc, Nm
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = NM, NN, NX, N7, Oy, OI, OJ, OT, O4, Pv, PE, P5, Qe, Se, Sx, SH
	_, _ = SR, S0
	Al = m.G0
	b = Al - 256
	m.G0 = b
	Am = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[0])))
	if jh == 0 {
		goto d4
	}
	if jh != l0 {
		goto d5
	}
	jg = 0
O:
	m.G0 = b + 256
	return jg
d4:
	ji = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ji {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ji + 1
d6:
	jj = m.G1
	*(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[0]))) = l0
	f1 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[1]))) = f1
	gJ = 0
	if f1 != 0 {
		goto d7
	}
	e = 1
	f = gJ
a:
	Ta = m.G1
	Ag = *(*int32)(unsafe.Add(a, uint32(Ta)+uint32(_consts[0])))
	if Ag == 0 {
		goto d8
	}
	Tb = m.G1
	Tc = *(*int32)(unsafe.Add(a, uint32(Tb)+uint32(_consts[1])))
	if f^1|base.B2i32(Tc == 0) != 0 {
		gI = Ag
		goto d9
	}
	jf = m.G1
	Fn2266(m, jf+276, e, jf+777)
	a = m.M
	Ah = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[0])))
	if Ah == 0 {
		goto n
	}
	gI = Ah
d9:
	Td = m.G1
	*(*int32)(unsafe.Add(a, uint32(Td)+uint32(_consts[0]))) = 0
	Ai = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < Ai {
		goto n
	}
	Aj = Ai + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = Aj
	if Aj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
n:
	Ti = m.G1
	Tj = *(*int32)(unsafe.Add(a, uint32(Ti)+uint32(_consts[0])))
	if Tj != 0 {
		goto ea
	}
	Ak = -1
eb:
	jg = Ak
	goto O
d5:
	An = m.G1
	Ao = m.G6
	Ap = *(*int32)(unsafe.Add(a, uint32(Ao)))
	m.Env.PyErr_SetString(m, Ap, An+100141)
	a = m.M
	jg = -1
	goto O
d7:
	jk = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < jk {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(f1))) = jk + 1
ec:
	jl = m.G1
	jm = m.Env.PyImport_AddModuleRef(m, jl+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[2]))) = jm
	if jm == 0 {
		e = 1
		f = gJ
		goto a
	}
	jn = m.G1
	jo = m.Env.PyImport_AddModuleRef(m, jn+69227)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[3]))) = jo
	if jo == 0 {
		e = 1
		f = gJ
		goto a
	}
	jp = 0
	gK = m.G1
	Aq = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[0])))
	Ar = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[2])))
	As = m.Env.PyObject_SetAttrString(m, Aq, gK+88977, Ar)
	a = m.M
	if !(jp <= As) {
		e = 1
		f = jp
		goto a
	}
	At = m.G7
	gL = *(*int32)(unsafe.Add(a, uint32(At)))
	if gL&-65536 == 51314688 {
		goto ed
	}
	jq = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(gL) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(gL)>>(uint(jq)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	gM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gM + 281
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gM + 58431
	jr = b + 48
	Au = m.Env.PyOS_snprintf(m, jr, int32(200), gM+79963, b+jq)
	a = m.M
	js = 1
	gN = 0
	Av = m.Env.PyErr_WarnEx(m, gN, jr, js)
	a = m.M
	if Av < gN {
		e = js
		f = gN
		goto a
	}
ed:
	jt = 0
	Aw = m.G1
	ju = m.Env.PyTuple_New(m, jt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[4]))) = ju
	if ju == 0 {
		e = 1
		f = jt
		goto a
	}
	jv = 0
	jw = m.G1
	jx = m.Env.PyBytes_FromStringAndSize(m, jw+107829, jv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[5]))) = jx
	if jx == 0 {
		e = 1
		f = jv
		goto a
	}
	jy = 0
	jz = m.G1
	jA = m.Env.PyUnicode_FromStringAndSize(m, jz+107829, jy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[6]))) = jA
	if jA == 0 {
		e = 1
		f = jy
		goto a
	}
	gO = 0
	aL = m.Env.PyBytes_FromStringAndSize(m, gO, int32(8114))
	a = m.M
	if aL == gO {
		e = 1
		f = gO
		goto a
	}
	eB = aL + 16
	jB = 0
	jC = jB
	gP = jB
ee:
	Ax = m.G1
	Ay = int32(*(*uint8)(unsafe.Add(a, uint32(Ax+219616+gP))))
	do = jC
	f2 = Ay | 65280
	bV = gP + 1
ef:
	if f2&1 == 0 {
		goto eg
	}
	Az = m.G1
	AA = int32(*(*uint8)(unsafe.Add(a, uint32(Az+219616+bV))))
	*(*uint8)(unsafe.Add(a, uint32(eB+do))) = uint8(AA)
	jD = 1
	f4 = do + jD
	f5 = bV + jD
eh:
	if 8114 <= uint32(f4) {
		goto ei
	}
	if f2&512 == 0 {
		jC = f4
		gP = f5
		goto ee
	}
	do = f4
	f2 = int32(uint32(f2) >> 1)
	bV = f5
	goto ef
ei:
	if f5 != 5054 {
		goto ej
	}
	gU = 0
	gV = gU
	f6 = gU
	gW = gU
ek:
	AE = m.G1
	AF = int32(*(*uint16)(unsafe.Add(a, uint32(AE+218288+f6))))
	jH = AF & 2047
	jI = 0
	f7 = m.Env.PyUnicode_DecodeUTF8(m, eB+gV, jH, jI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f7
	if f7 == jI {
		f8 = f7
		goto P
	}
	if uint32(gW) < 44 {
		f8 = f7
		goto P
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	AG = *(*int32)(unsafe.Add(a, uint32(b)+48))
	f8 = AG
P:
	if f8 != 0 {
		goto el
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jJ {
		goto Q
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jK
	if jK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
Q:
	e = 1
	f = 0
	goto a
eg:
	jE = bV + 2
	AB = m.G1
	jF = AB + 219616 + bV
	jG = int32(*(*int8)(unsafe.Add(a, uint32(jF))))
	gQ = jG & 255
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(jF+1))))
	if jG <= -1 {
		goto em
	}
	gR = jE
	f3 = eC
	gS = gQ
R:
	gT = f3 + 3
	if gT == 0 {
		goto en
	}
	base.MemoryCopy(m, eB+do, eB+(do-(gS+f3))+-3, gT)
en:
	f4 = gT + do
	f5 = gR
	goto eh
em:
	if !(base.I32_extend8_s(eC) < 0) {
		gR = jE
		f3 = eC & 31
		gS = eC<<2&384 + gQ
		goto R
	}
	AC = m.G1
	AD = int32(*(*uint8)(unsafe.Add(a, uint32(AC+219616+bV+2))))
	gR = bV + 3
	f3 = AD
	gS = eC<<7&16256 + gQ
	goto R
S:
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	e = Ae
	f = Af
	goto a
ej:
	S7 = m.G1
	S8 = m.G6
	S9 = *(*int32)(unsafe.Add(a, uint32(S8)))
	m.Env.PyErr_SetString(m, S9, S7+78467)
	a = m.M
	jd = 0
	je = 1
	Ac = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < Ac {
		e = je
		f = jd
		goto a
	}
	Ad = Ac + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = Ad
	if Ad != 0 {
		e = je
		f = jd
		goto a
	}
	Ae = je
	Af = jd
	goto S
eo:
	gX = jL
	f9 = -164
ep:
	jN = m.G1
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(jN+219440+f9+164))))
	jP = m.Env.PyBytes_FromStringAndSize(m, eB+gX, jO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jN+928852+f9+1664))) = jP
	if jP != 0 {
		goto eq
	}
	gY = 0
	gZ = 1
	jQ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jQ {
		e = gZ
		f = gY
		goto a
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jR
	if jR == 0 {
		Ae = gZ
		Af = gY
		goto S
	}
	e = gZ
	f = gY
	goto a
el:
	AH = m.G1
	*(*int32)(unsafe.Add(a, uint32(AH+928852+f6+356))) = f8
	jL = gV + jH
	jM = gW + 1
	if jM != 286 {
		gV = jL
		f6 = f6 + 4
		gW = jM
		goto ek
	}
	goto eo
er:
	jT = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jT {
		goto T
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jU
	if jU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
T:
	g0 = 356
es:
	jV = 0
	AI = m.G1
	AJ = *(*int32)(unsafe.Add(a, uint32(AI+928852+g0)))
	AK = m.Env.PyObject_Hash(m, AJ)
	a = m.M
	if AK == -1 {
		goto et
	}
	jW = g0 + 4
	if jW == 1664 {
		goto eu
	}
	g0 = jW
	goto es
eq:
	jS = f9 + 4
	if jS != 0 {
		gX = gX + jO
		f9 = jS
		goto ep
	}
	goto er
eu:
	jX = 1
	AL = m.G1
	jY = m.Env.PyLong_FromLong(m, jX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[7]))) = jY
	if jY == 0 {
		e = jX
		f = jV
		goto a
	}
	AM = m.Env.PyErr_Occurred(m)
	a = m.M
	if AM != 0 {
		goto k
	}
	jZ = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if jZ == 0 {
		goto y
	}
	AN = m.G1
	eD = m.Env.PyUnicode_FromStringAndSize(m, AN+95778, int32(9))
	a = m.M
	if eD == 0 {
		goto y
	}
	eE = m.Env.PyObject_GetItem(m, jZ, eD)
	a = m.M
	j0 = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < j0 {
		goto U
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = j1
	if j1 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
U:
	if eE == 0 {
		goto y
	}
	j2 = m.Env.PyObject_IsTrue(m, eE)
	a = m.M
	j3 = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < j3 {
		goto V
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = j4
	if j4 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
V:
	if j2 == -1 {
		goto y
	}
	AO = m.G1
	*(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[8]))) = j2
ev:
	AR = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = AR
	j6 = 1
	eF = m.Env.PyTuple_Pack(m, j6, b)
	a = m.M
	if eF == 0 {
		goto ew
	}
	j7 = m.G1
	j8 = Fn2245(m, 0, j7+737440, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[9]))) = j8
	j9 = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < j9 {
		kb = j8
		goto ex
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = ka
	if ka != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
ey:
	AS = m.G1
	AT = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[9])))
	kb = AT
ex:
	if kb != 0 {
		goto W
	}
ew:
	AU = m.Env.PyErr_Occurred(m)
	a = m.M
	if AU == 0 {
		goto W
	}
	e = j6
	f = 1
	goto a
et:
	e = 1
	f = jV
	goto a
k:
	Ab = 1
	e = Ab
	f = Ab
	goto a
y:
	j5 = 1
	AP = m.G1
	*(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[8]))) = j5
	AQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if AQ == 0 {
		goto ev
	}
	e = j5
	f = 1
	goto a
W:
	AV = m.Env.PyErr_Occurred(m)
	a = m.M
	if AV != 0 {
		goto k
	}
	g1 = m.G1
	AW = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[9])))
	kc = Fn2245(m, AW, g1+737528, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[10]))) = kc
	if kc != 0 {
		goto ez
	}
	AX = m.Env.PyErr_Occurred(m)
	a = m.M
	if AX != 0 {
		goto k
	}
ez:
	AY = m.G1
	AZ = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[11])))
	if AZ == 0 {
		goto eA
	}
	g2 = m.G1
	A0 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[0])))
	A1 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[12])))
	A2 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[13])))
	A3 = m.Env.PyObject_SetAttr(m, A0, A1, A2)
	a = m.M
	if A3 < 0 {
		goto k
	}
eA:
	g3 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if g3 == 0 {
		goto k
	}
	A4 = m.G1
	A5 = m.Env.PyDict_GetItemString(m, g3, A4+281)
	a = m.M
	if A5 != 0 {
		goto eB
	}
	kd = m.G1
	A6 = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[0])))
	A7 = m.Env.PyDict_SetItemString(m, g3, kd+281, A6)
	a = m.M
	if A7 < 0 {
		goto k
	}
eB:
	A8 = Fn2246(m)
	a = m.M
	if A8 < 0 {
		goto k
	}
	A9 = Fn2247(m)
	a = m.M
	if A9 < 0 {
		goto k
	}
	Ba = Fn2248(m)
	a = m.M
	if Ba < 0 {
		goto k
	}
	Bb = Fn2249(m)
	a = m.M
	if Bb < 0 {
		goto k
	}
	Bc = Fn2250(m)
	a = m.M
	if Bc < 0 {
		goto k
	}
	Bd = Fn2251(m)
	a = m.M
	if Bd < 0 {
		goto k
	}
	a9 = 1
	Be = Fn2252(m)
	a = m.M
	if !(0 <= Be) {
		e = 1
		f = a9
		goto a
	}
	ke = m.G1
	Bf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Bf
	Bg = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[15])))
	bW = Fn2253(m, Bg, b+48)
	a = m.M
	if bW == 0 {
		e = 6
		f = a9
		goto a
	}
	kf = 6
	Bh = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[14])))
	dp = Fn2254(m, bW, kg)
	a = m.M
	if dp == 0 {
		fI = kf
		fJ = bW
		goto v
	}
	kh = 0
	Bi = m.G1
	Bj = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[1])))
	Bk = m.Env.PyDict_SetItem(m, Bj, kg, dp)
	a = m.M
	if Bk < kh {
		gA = kf
		gB = bW
		gC = dp
		gD = kh
		goto z
	}
	ki = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < ki {
		goto X
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = kj
	if kj != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
X:
	kk = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < kk {
		goto Y
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = kl
	if kl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
Y:
	km = m.G1
	Bl = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Bl
	Bm = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[15])))
	bX = Fn2253(m, Bm, b+48)
	a = m.M
	if bX != 0 {
		goto eC
	}
	e = 7
	f = a9
	goto a
A:
	if dm == 0 {
		goto I
	}
	z7 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < z7 {
		goto I
	}
	z8 = z7 + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = z8
	if z8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
I:
	if dn == 0 {
		e = dl
		f = a9
		goto a
	}
	z9 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < z9 {
		e = dl
		f = a9
		goto a
	}
	Aa = z9 + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = Aa
	if Aa != 0 {
		e = dl
		f = a9
		goto a
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
	e = dl
	f = a9
	goto a
Z:
	z5 = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < z5 {
		dl = gE
		dm = gF
		dn = gH
		goto A
	}
	z6 = z5 + -1
	*(*int32)(unsafe.Add(a, uint32(gG))) = z6
	if z6 != 0 {
		dl = gE
		dm = gF
		dn = gH
		goto A
	}
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
	dl = gE
	dm = gF
	dn = gH
	goto A
B:
	if dk == 0 {
		goto J
	}
	z3 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < z3 {
		goto J
	}
	z4 = z3 + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = z4
	if z4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
J:
	if fZ == 0 {
		dl = fX
		dm = fY
		dn = f0
		goto A
	}
	gE = fX
	gF = fY
	gG = fZ
	gH = f0
	goto Z
C:
	z1 = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < z1 {
		fX = ev
		fY = ew
		fZ = ex
		dk = ez
		f0 = eA
		goto B
	}
	z2 = z1 + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = z2
	if z2 != 0 {
		fX = ev
		fY = ew
		fZ = ex
		dk = ez
		f0 = eA
		goto B
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
	fX = ev
	fY = ew
	fZ = ex
	dk = ez
	f0 = eA
	goto B
D:
	if fU == 0 {
		fX = fR
		fY = fS
		fZ = fT
		dk = fV
		f0 = fW
		goto B
	}
	ev = fR
	ew = fS
	ex = fT
	ey = fU
	ez = fV
	eA = fW
	goto C
j:
	zZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < zZ {
		fR = ar
		fS = as
		fT = at
		fU = av
		fV = aw
		fW = ax
		goto D
	}
	z0 = zZ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = z0
	if z0 != 0 {
		fR = ar
		fS = as
		fT = at
		fU = av
		fV = aw
		fW = ax
		goto D
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	fR = ar
	fS = as
	fT = at
	fU = av
	fV = aw
	fW = ax
	goto D
E:
	if fN == 0 {
		fR = fK
		fS = fL
		fT = fM
		fU = fO
		fV = fP
		fW = fQ
		goto D
	}
	ar = fK
	as = fL
	at = fM
	au = fN
	av = fO
	aw = fP
	ax = fQ
	goto j
o:
	zX = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < zX {
		fK = ba
		fL = bb
		fM = bd
		fN = be
		fO = bf
		fP = bg
		fQ = bh
		goto E
	}
	zY = zX + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = zY
	if zY != 0 {
		fK = ba
		fL = bb
		fM = bd
		fN = be
		fO = bf
		fP = bg
		fQ = bh
		goto E
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	fK = ba
	fL = bb
	fM = bd
	fN = be
	fO = bf
	fP = bg
	fQ = bh
	goto E
t:
	zV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < zV {
		goto aa
	}
	zW = zV + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = zW
	if zW != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aa:
	jc = 0
	if de == jc {
		fK = dd
		fL = jc
		fM = df
		fN = dg
		fO = dh
		fP = di
		fQ = dj
		goto E
	}
	ba = dd
	bb = jc
	bc = de
	bd = df
	be = dg
	bf = dh
	bg = di
	bh = dj
	goto o
d:
	dd = x
	bU = y
	de = z
	df = A
	dg = B
	dh = C
	di = D
	dj = 0
	goto t
b:
	zU = 0
	x = l
	y = n
	z = o
	A = zU
	B = p
	C = q
	D = zU
	goto d
e:
	zT = 0
	l = R
	n = S
	o = T
	p = zT
	q = zT
	goto b
v:
	R = fI
	S = fJ
	T = 0
	goto e
z:
	l = gA
	n = gB
	o = gC
	p = gD
	q = 0
	goto b
eC:
	kn = 7
	Bn = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(Bn)+uint32(_consts[16])))
	dq = Fn2254(m, bX, ko)
	a = m.M
	if dq == 0 {
		fI = kn
		fJ = bX
		goto v
	}
	kp = 0
	Bo = m.G1
	Bp = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[1])))
	Bq = m.Env.PyDict_SetItem(m, Bp, ko, dq)
	a = m.M
	if Bq < kp {
		gA = kn
		gB = bX
		gC = dq
		gD = kp
		goto z
	}
	kq = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < kq {
		goto ab
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = kr
	if kr != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
ab:
	ks = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ks {
		goto ac
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = kt
	if kt != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
ac:
	ku = m.G1
	Br = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Br
	Bs = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[15])))
	bY = Fn2253(m, Bs, b+48)
	a = m.M
	if bY == 0 {
		e = 8
		f = a9
		goto a
	}
	kv = 8
	Bt = m.G1
	Bu = *(*int32)(unsafe.Add(a, uint32(Bt)+uint32(_consts[17])))
	dr = Fn2254(m, bY, Bu)
	a = m.M
	if dr == 0 {
		fI = kv
		fJ = bY
		goto v
	}
	kw = 0
	kx = m.G1
	Bv = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[1])))
	Bw = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[18])))
	Bx = m.Env.PyDict_SetItem(m, Bv, Bw, dr)
	a = m.M
	if Bx < kw {
		gA = kv
		gB = bY
		gC = dr
		gD = kw
		goto z
	}
	ky = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < ky {
		goto ad
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = kz
	if kz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
ad:
	kA = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < kA {
		goto ae
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = kB
	if kB != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
ae:
	g4 = 0
	g5 = m.G1
	By = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[4])))
	kC = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[19])))
	Bz = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[20])))
	d = Fn2255(m, g4, By, kC, kC, Bz, g4)
	a = m.M
	if d == 0 {
		e = 10
		f = a9
		goto a
	}
	kD = 12
	eG = m.G1
	kE = 0
	BA = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[21])))
	BB = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[20])))
	BC = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[1])))
	BD = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[22])))
	bi = Fn2256(m, eG+736560, kE, BA, BB, BC, BD)
	a = m.M
	if bi == kE {
		R = kD
		S = d
		T = g4
		goto e
	}
	BE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	BF = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(bi)+64)) = g6
	kF = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < kF {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(g6))) = kF + 1
eD:
	BG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	BH = m.G9
	BI = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[24])))
	if BG != BH {
		goto eE
	}
	BJ = m.Env.PyDict_SetItem(m, d, kG, bi)
	a = m.M
	kH = BJ
eF:
	kI = 0
	if kI <= kH {
		goto eG
	}
	l = kD
	n = d
	o = bi
	p = kI
	q = 0
	goto b
eE:
	BK = m.Env.PyObject_SetItem(m, d, kG, bi)
	a = m.M
	kH = BK
	goto eF
eG:
	kJ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < kJ {
		goto af
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = kK
	if kK != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
af:
	g7 = 54
	g8 = 0
	eH = m.G1
	BL = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[25])))
	BM = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[20])))
	BN = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[1])))
	BO = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[26])))
	ds = Fn2256(m, eH+736576, g8, BL, BM, BN, BO)
	a = m.M
	if ds == g8 {
		R = g7
		S = d
		T = g8
		goto e
	}
	BP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ds
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g9
	BQ = m.G1
	BR = *(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[27])))
	bZ = Fn2257(m, BR, b+52, -2147483647, g9)
	a = m.M
	kL = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < kL {
		goto ag
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = kM
	if kM != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
ag:
	if bZ == 0 {
		R = g7
		S = d
		T = g9
		goto e
	}
	BS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	BT = m.G9
	BU = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[28])))
	if BS != BT {
		goto eH
	}
	BV = m.Env.PyDict_SetItem(m, d, kN, bZ)
	a = m.M
	kO = BV
eI:
	kP = 0
	if kP <= kO {
		goto eJ
	}
	l = g7
	n = d
	o = bZ
	p = kP
	q = 0
	goto b
eH:
	BW = m.Env.PyObject_SetItem(m, d, kN, bZ)
	a = m.M
	kO = BW
	goto eI
eJ:
	kQ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < kQ {
		goto ah
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = kR
	if kR != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
ah:
	ha = 58
	hb = 0
	eI = m.G1
	BX = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[29])))
	BY = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[20])))
	BZ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[1])))
	B0 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[30])))
	dt = Fn2256(m, eI+736592, hb, BX, BY, BZ, B0)
	a = m.M
	if dt == hb {
		R = ha
		S = d
		T = hb
		goto e
	}
	B1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dt
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hc
	B2 = m.G1
	B3 = *(*int32)(unsafe.Add(a, uint32(B2)+uint32(_consts[27])))
	b0 = Fn2257(m, B3, b+52, -2147483647, hc)
	a = m.M
	kS = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < kS {
		goto ai
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = kT
	if kT != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
ai:
	if b0 == 0 {
		R = ha
		S = d
		T = hc
		goto e
	}
	B4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B5 = m.G9
	B6 = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(B6)+uint32(_consts[31])))
	if B4 != B5 {
		goto eK
	}
	B7 = m.Env.PyDict_SetItem(m, d, kU, b0)
	a = m.M
	kV = B7
eL:
	kW = 0
	if kW <= kV {
		goto eM
	}
	l = ha
	n = d
	o = b0
	p = kW
	q = 0
	goto b
eK:
	B8 = m.Env.PyObject_SetItem(m, d, kU, b0)
	a = m.M
	kV = B8
	goto eL
eM:
	kX = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < kX {
		goto aj
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = kY
	if kY != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
aj:
	hd = 62
	he = 0
	eJ = m.G1
	B9 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[32])))
	Ca = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[20])))
	Cb = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[1])))
	Cc = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[33])))
	du = Fn2256(m, eJ+736608, he, B9, Ca, Cb, Cc)
	a = m.M
	if du == he {
		R = hd
		S = d
		T = he
		goto e
	}
	Cd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = du
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hf
	Ce = m.G1
	Cf = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[27])))
	b1 = Fn2257(m, Cf, b+52, -2147483647, hf)
	a = m.M
	kZ = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < kZ {
		goto ak
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = k0
	if k0 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
ak:
	if b1 == 0 {
		R = hd
		S = d
		T = hf
		goto e
	}
	Cg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Ch = m.G9
	Ci = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[34])))
	if Cg != Ch {
		goto eN
	}
	Cj = m.Env.PyDict_SetItem(m, d, k1, b1)
	a = m.M
	k2 = Cj
eO:
	k3 = 0
	if k3 <= k2 {
		goto eP
	}
	l = hd
	n = d
	o = b1
	p = k3
	q = 0
	goto b
eN:
	Ck = m.Env.PyObject_SetItem(m, d, k1, b1)
	a = m.M
	k2 = Ck
	goto eO
eP:
	k4 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < k4 {
		goto al
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = k5
	if k5 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
al:
	hg = 66
	hh = 0
	eK = m.G1
	Cl = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[35])))
	Cm = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[20])))
	Cn = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[1])))
	Co = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[36])))
	dv = Fn2256(m, eK+736624, hh, Cl, Cm, Cn, Co)
	a = m.M
	if dv == hh {
		R = hg
		S = d
		T = hh
		goto e
	}
	Cp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dv
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hi
	Cq = m.G1
	Cr = *(*int32)(unsafe.Add(a, uint32(Cq)+uint32(_consts[27])))
	b2 = Fn2257(m, Cr, b+52, -2147483647, hi)
	a = m.M
	k6 = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < k6 {
		goto am
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = k7
	if k7 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
am:
	if b2 == 0 {
		R = hg
		S = d
		T = hi
		goto e
	}
	Cs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Ct = m.G9
	Cu = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(Cu)+uint32(_consts[37])))
	if Cs != Ct {
		goto eQ
	}
	Cv = m.Env.PyDict_SetItem(m, d, k8, b2)
	a = m.M
	k9 = Cv
eR:
	la = 0
	if la <= k9 {
		goto eS
	}
	l = hg
	n = d
	o = b2
	p = la
	q = 0
	goto b
eQ:
	Cw = m.Env.PyObject_SetItem(m, d, k8, b2)
	a = m.M
	k9 = Cw
	goto eR
eS:
	lb = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < lb {
		goto an
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = lc
	if lc != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
an:
	ld = 80
	hj = 0
	eL = m.G1
	Cx = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[38])))
	Cy = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[20])))
	Cz = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[1])))
	CA = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[39])))
	br = Fn2256(m, eL+736640, hj, Cx, Cy, Cz, CA)
	a = m.M
	if br == hj {
		R = ld
		S = d
		T = hj
		goto e
	}
	CB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, br)
	a = m.M
	CC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	CD = m.G9
	CE = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(CE)+uint32(_consts[40])))
	if CC != CD {
		goto eT
	}
	CF = m.Env.PyDict_SetItem(m, d, le, br)
	a = m.M
	lf = CF
eU:
	lg = 0
	if lg <= lf {
		goto eV
	}
	l = ld
	n = d
	o = br
	p = lg
	q = 0
	goto b
eT:
	CG = m.Env.PyObject_SetItem(m, d, le, br)
	a = m.M
	lf = CG
	goto eU
eV:
	lh = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < lh {
		goto ao
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = li
	if li != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ao:
	lj = 85
	hk = 0
	eM = m.G1
	CH = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[41])))
	CI = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[20])))
	CJ = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[1])))
	CK = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[42])))
	bs = Fn2256(m, eM+736656, hk, CH, CI, CJ, CK)
	a = m.M
	if bs == hk {
		R = lj
		S = d
		T = hk
		goto e
	}
	CL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	CM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	CN = m.G9
	CO = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(CO)+uint32(_consts[43])))
	if CM != CN {
		goto eW
	}
	CP = m.Env.PyDict_SetItem(m, d, lk, bs)
	a = m.M
	ll = CP
eX:
	lm = 0
	if lm <= ll {
		goto eY
	}
	l = lj
	n = d
	o = bs
	p = lm
	q = 0
	goto b
eW:
	CQ = m.Env.PyObject_SetItem(m, d, lk, bs)
	a = m.M
	ll = CQ
	goto eX
eY:
	ln = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ln {
		goto ap
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = lo
	if lo != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
ap:
	lp = 94
	hl = 0
	eN = m.G1
	CR = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[44])))
	CS = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[20])))
	CT = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[1])))
	CU = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[45])))
	bt = Fn2256(m, eN+736672, hl, CR, CS, CT, CU)
	a = m.M
	if bt == hl {
		R = lp
		S = d
		T = hl
		goto e
	}
	CV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bt)
	a = m.M
	CW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	CX = m.G9
	CY = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(CY)+uint32(_consts[46])))
	if CW != CX {
		goto eZ
	}
	CZ = m.Env.PyDict_SetItem(m, d, lq, bt)
	a = m.M
	lr = CZ
e0:
	ls = 0
	if ls <= lr {
		goto e1
	}
	l = lp
	n = d
	o = bt
	p = ls
	q = 0
	goto b
eZ:
	C0 = m.Env.PyObject_SetItem(m, d, lq, bt)
	a = m.M
	lr = C0
	goto e0
e1:
	lt = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < lt {
		goto aq
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = lu
	if lu != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aq:
	lv = m.G1
	C1 = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[4])))
	C2 = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[19])))
	lw = 10
	C3 = m.G8
	b3 = Fn2258(m, C3, C2, C1, d)
	a = m.M
	if b3 == 0 {
		fI = lw
		fJ = d
		goto v
	}
	C4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b3)
	a = m.M
	lx = 0
	ly = m.G1
	C5 = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[1])))
	C6 = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[19])))
	C7 = m.Env.PyDict_SetItem(m, C5, C6, b3)
	a = m.M
	if C7 < lx {
		gA = lw
		gB = d
		gC = b3
		gD = lx
		goto z
	}
	lz = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < lz {
		goto ar
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = lA
	if lA != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
ar:
	lB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lB {
		goto as
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = lC
	if lC != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	hm = 0
	hn = m.G1
	C8 = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[4])))
	lD = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[47])))
	C9 = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[20])))
	k = Fn2255(m, hm, C8, lD, lD, C9, hm)
	a = m.M
	if k == 0 {
		e = 102
		f = a9
		goto a
	}
	lE = 104
	eO = m.G1
	lF = 0
	Da = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[48])))
	Db = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[20])))
	Dc = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[1])))
	Dd = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[49])))
	bj = Fn2256(m, eO+736688, lF, Da, Db, Dc, Dd)
	a = m.M
	if bj == lF {
		R = lE
		S = k
		T = hm
		goto e
	}
	De = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bj)
	a = m.M
	Df = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(Df)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(bj)+64)) = ho
	lG = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < lG {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(ho))) = lG + 1
e2:
	Dg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Dh = m.G9
	Di = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(Di)+uint32(_consts[24])))
	if Dg != Dh {
		goto e3
	}
	Dj = m.Env.PyDict_SetItem(m, k, lH, bj)
	a = m.M
	lI = Dj
e4:
	lJ = 0
	if lJ <= lI {
		goto e5
	}
	l = lE
	n = k
	o = bj
	p = lJ
	q = 0
	goto b
e3:
	Dk = m.Env.PyObject_SetItem(m, k, lH, bj)
	a = m.M
	lI = Dk
	goto e4
e5:
	lK = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < lK {
		goto at
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = lL
	if lL != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
at:
	hp = 122
	hq = 0
	eP = m.G1
	Dl = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[51])))
	Dm = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[20])))
	Dn = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[1])))
	Do = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[52])))
	dw = Fn2256(m, eP+736704, hq, Dl, Dm, Dn, Do)
	a = m.M
	if dw == hq {
		R = hp
		S = k
		T = hq
		goto e
	}
	Dp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dw
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hr
	Dq = m.G1
	Dr = *(*int32)(unsafe.Add(a, uint32(Dq)+uint32(_consts[27])))
	b4 = Fn2257(m, Dr, b+52, -2147483647, hr)
	a = m.M
	lM = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < lM {
		goto au
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = lN
	if lN != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
au:
	if b4 == 0 {
		R = hp
		S = k
		T = hr
		goto e
	}
	Ds = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Dt = m.G9
	Du = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(Du)+uint32(_consts[28])))
	if Ds != Dt {
		goto e6
	}
	Dv = m.Env.PyDict_SetItem(m, k, lO, b4)
	a = m.M
	lP = Dv
e7:
	lQ = 0
	if lQ <= lP {
		goto e8
	}
	l = hp
	n = k
	o = b4
	p = lQ
	q = 0
	goto b
e6:
	Dw = m.Env.PyObject_SetItem(m, k, lO, b4)
	a = m.M
	lP = Dw
	goto e7
e8:
	lR = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < lR {
		goto av
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = lS
	if lS != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
av:
	hs = 126
	ht = 0
	eQ = m.G1
	Dx = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[53])))
	Dy = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[20])))
	Dz = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[1])))
	DA = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[54])))
	dx = Fn2256(m, eQ+736720, ht, Dx, Dy, Dz, DA)
	a = m.M
	if dx == ht {
		R = hs
		S = k
		T = ht
		goto e
	}
	DB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dx
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hu
	DC = m.G1
	DD = *(*int32)(unsafe.Add(a, uint32(DC)+uint32(_consts[27])))
	b5 = Fn2257(m, DD, b+52, -2147483647, hu)
	a = m.M
	lT = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < lT {
		goto aw
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = lU
	if lU != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
aw:
	if b5 == 0 {
		R = hs
		S = k
		T = hu
		goto e
	}
	DE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	DF = m.G9
	DG = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(DG)+uint32(_consts[55])))
	if DE != DF {
		goto e9
	}
	DH = m.Env.PyDict_SetItem(m, k, lV, b5)
	a = m.M
	lW = DH
fa:
	lX = 0
	if lX <= lW {
		goto fb
	}
	l = hs
	n = k
	o = b5
	p = lX
	q = 0
	goto b
e9:
	DI = m.Env.PyObject_SetItem(m, k, lV, b5)
	a = m.M
	lW = DI
	goto fa
fb:
	lY = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < lY {
		goto ax
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = lZ
	if lZ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
ax:
	l1 = 130
	hv = 0
	eR = m.G1
	DJ = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[56])))
	DK = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[20])))
	DL = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[1])))
	DM = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[57])))
	bu = Fn2256(m, eR+736736, hv, DJ, DK, DL, DM)
	a = m.M
	if bu == hv {
		R = l1
		S = k
		T = hv
		goto e
	}
	DN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bu)
	a = m.M
	DO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	DP = m.G9
	DQ = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(DQ)+uint32(_consts[40])))
	if DO != DP {
		goto fc
	}
	DR = m.Env.PyDict_SetItem(m, k, l2, bu)
	a = m.M
	l3 = DR
fd:
	l4 = 0
	if l4 <= l3 {
		goto fe
	}
	l = l1
	n = k
	o = bu
	p = l4
	q = 0
	goto b
fc:
	DS = m.Env.PyObject_SetItem(m, k, l2, bu)
	a = m.M
	l3 = DS
	goto fd
fe:
	l5 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < l5 {
		goto ay
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = l6
	if l6 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
ay:
	l7 = 135
	hw = 0
	eS = m.G1
	DT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[58])))
	DU = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[20])))
	DV = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[1])))
	DW = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[59])))
	bv = Fn2256(m, eS+736752, hw, DT, DU, DV, DW)
	a = m.M
	if bv == hw {
		R = l7
		S = k
		T = hw
		goto e
	}
	DX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bv)
	a = m.M
	DY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	DZ = m.G9
	D0 = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(D0)+uint32(_consts[43])))
	if DY != DZ {
		goto ff
	}
	D1 = m.Env.PyDict_SetItem(m, k, l8, bv)
	a = m.M
	l9 = D1
fg:
	ma = 0
	if ma <= l9 {
		goto fh
	}
	l = l7
	n = k
	o = bv
	p = ma
	q = 0
	goto b
ff:
	D2 = m.Env.PyObject_SetItem(m, k, l8, bv)
	a = m.M
	l9 = D2
	goto fg
fh:
	mb = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < mb {
		goto az
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = mc
	if mc != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
az:
	md = 145
	hx = 0
	eT = m.G1
	D3 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[60])))
	D4 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[20])))
	D5 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[1])))
	D6 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[61])))
	bw = Fn2256(m, eT+736768, hx, D3, D4, D5, D6)
	a = m.M
	if bw == hx {
		R = md
		S = k
		T = hx
		goto e
	}
	D7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bw)
	a = m.M
	D8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	D9 = m.G9
	Ea = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(Ea)+uint32(_consts[46])))
	if D8 != D9 {
		goto fi
	}
	Eb = m.Env.PyDict_SetItem(m, k, me, bw)
	a = m.M
	mf = Eb
fj:
	mg = 0
	if mg <= mf {
		goto fk
	}
	l = md
	n = k
	o = bw
	p = mg
	q = 0
	goto b
fi:
	Ec = m.Env.PyObject_SetItem(m, k, me, bw)
	a = m.M
	mf = Ec
	goto fj
fk:
	mh = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < mh {
		goto aA
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = mi
	if mi != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aA:
	mj = m.G1
	Ed = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[4])))
	Ee = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[47])))
	mk = 102
	Ef = m.G8
	b6 = Fn2258(m, Ef, Ee, Ed, k)
	a = m.M
	if b6 == 0 {
		fI = mk
		fJ = k
		goto v
	}
	Eg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b6)
	a = m.M
	hy = 0
	ml = m.G1
	Eh = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[1])))
	Ei = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[47])))
	Ej = m.Env.PyDict_SetItem(m, Eh, Ei, b6)
	a = m.M
	if Ej < hy {
		i1 = mk
		i2 = k
		i3 = b6
		i4 = hy
		goto K
	}
	mm = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < mm {
		goto aB
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = mn
	if mn != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aB:
	mo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < mo {
		goto aC
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = mp
	if mp != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aC:
	Ek = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ek
	aj = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aj != 0 {
		goto fl
	}
	e = 154
	f = 1
	goto a
aD:
	zS = 0
	x = zN
	y = zO
	z = zP
	A = zS
	B = zQ
	C = zS
	D = zR
	goto d
aE:
	x = zH
	y = zI
	z = zJ
	A = 0
	B = zK
	C = zL
	D = zM
	goto d
i:
	zG = 0
	ba = aA
	bb = zG
	bc = aB
	bd = aC
	be = aD
	bf = aE
	bg = aF
	bh = zG
	goto o
f:
	aA = Y
	aB = Z
	aC = 0
	aD = aa
	aE = ab
	aF = ac
	goto i
q:
	aA = c8
	aB = c9
	aC = da
	aD = db
	aE = dc
	aF = 0
	goto i
aF:
	Y = zC
	Z = zD
	aa = zE
	ab = zF
	ac = 0
	goto f
r:
	zB = 0
	ar = c3
	as = c4
	at = c5
	au = c6
	av = zB
	aw = zB
	ax = c7
	goto j
c:
	zA = 0
	c3 = s
	c4 = zA
	c5 = zA
	c6 = t
	c7 = u
	goto r
aG:
	zz = 0
	ba = 288
	bb = zz
	bc = E
	bd = zw
	be = aV
	bf = zx
	bg = zy
	bh = zz
	goto o
aH:
	zw = 0
	zx = zu
	zy = zv
	goto aG
aI:
	zu = zt
	zv = 0
	goto aH
aJ:
	zs = 0
	ba = 290
	bb = zs
	bc = E
	bd = zp
	be = aV
	bf = zq
	bg = zr
	bh = zs
	goto o
aK:
	zo = 0
	ba = 315
	bb = zo
	bc = E
	bd = zl
	be = aV
	bf = zm
	bg = zn
	bh = zo
	goto o
aL:
	zk = 0
	zl = zk
	zm = zj
	zn = zk
	goto aK
w:
	zi = 0
	Y = fF
	Z = fG
	aa = fH
	ab = zi
	ac = zi
	goto f
l:
	zh = 0
	aA = aR
	aB = aS
	aC = aT
	aD = aU
	aE = zh
	aF = zh
	goto i
F:
	x = gu
	y = gv
	z = gw
	A = gx
	B = gy
	C = gz
	D = 0
	goto d
aM:
	jb = 0
	ar = zd
	as = jb
	at = jb
	au = ze
	av = zf
	aw = jb
	ax = zg
	goto j
h:
	zc = 0
	c3 = ag
	c4 = ah
	c5 = zc
	c6 = ai
	c7 = zc
	goto r
L:
	zb = 0
	Y = i8
	Z = i9
	aa = zb
	ab = ja
	ac = zb
	goto f
M:
	za = 0
	l = i5
	n = i6
	o = za
	p = i7
	q = za
	goto b
G:
	y9 = 0
	x = gp
	y = gq
	z = gr
	A = gs
	B = gt
	C = y9
	D = y9
	goto d
aN:
	dd = 387
	bU = aJ
	de = a0
	df = y6
	dg = y7
	dh = aP
	di = y8
	dj = 0
	goto t
aO:
	y5 = 0
	y6 = y5
	y7 = y4
	y8 = y5
	goto aN
K:
	l = i1
	n = i2
	o = i3
	p = 0
	q = i4
	goto b
fl:
	mq = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < mq {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = mq + 1
fm:
	ga = 154
	v = Fn2259(m, aj)
	a = m.M
	if v == 0 {
		l = ga
		n = aj
		o = aj
		p = 0
		q = hy
		goto b
	}
	mr = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < mr {
		goto aP
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ms
	if ms != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aP:
	mt = 0
	G = Fn2260(m, v)
	a = m.M
	if G == 0 {
		hz = 0
		x = ga
		y = aj
		z = hz
		A = hz
		B = v
		C = hz
		D = mt
		goto d
	}
	hA = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[62])))
	El = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[20])))
	Em = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[63])))
	g = Fn2255(m, G, v, mu, mu, El, Em)
	a = m.M
	if g == 0 {
		zN = ga
		zO = aj
		zP = G
		zQ = v
		zR = mt
		goto aD
	}
	if v == aj {
		goto fn
	}
	mv = 0
	En = m.G1
	Eo = m.Env.PyDict_SetItemString(m, g, En+89309, aj)
	a = m.M
	if Eo < mv {
		zH = ga
		zI = aj
		zJ = G
		zK = v
		zL = g
		zM = mv
		goto aE
	}
fn:
	mw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < mw {
		goto aQ
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = mx
	if mx != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aQ:
	eU = m.G1
	Ep = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[64])))
	Eq = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[20])))
	Er = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[1])))
	Es = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[65])))
	b7 = Fn2256(m, eU+736784, 1, Ep, Eq, Er, Es)
	a = m.M
	if b7 == 0 {
		Y = 188
		Z = G
		aa = v
		ab = g
		ac = 0
		goto f
	}
	Et = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b7)
	a = m.M
	my = 0
	Eu = m.G1
	Ev = *(*int32)(unsafe.Add(a, uint32(Eu)+uint32(_consts[66])))
	Ew = Fn2261(m, g, Ev, b7)
	a = m.M
	if !(my <= Ew) {
		x = 188
		y = b7
		z = G
		A = 0
		B = v
		C = g
		D = my
		goto d
	}
	mz = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < mz {
		goto aR
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = mA
	if mA != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aR:
	mB = 0
	eV = m.G1
	Ex = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[67])))
	Ey = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[20])))
	Ez = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[1])))
	EA = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[68])))
	bx = Fn2256(m, eV+736800, mB, Ex, Ey, Ez, EA)
	a = m.M
	if bx == 0 {
		Y = 198
		Z = G
		aa = v
		ab = g
		ac = mB
		goto f
	}
	EB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bx)
	a = m.M
	EC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ED = m.G9
	EE = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(EE)+uint32(_consts[69])))
	if EC != ED {
		goto fo
	}
	EF = m.Env.PyDict_SetItem(m, g, mC, bx)
	a = m.M
	mD = EF
fp:
	mE = 0
	if mE <= mD {
		goto fq
	}
	x = 198
	y = bx
	z = G
	A = 0
	B = v
	C = g
	D = mE
	goto d
fo:
	EG = m.Env.PyObject_SetItem(m, g, mC, bx)
	a = m.M
	mD = EG
	goto fp
fq:
	mF = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < mF {
		goto aS
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = mG
	if mG != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aS:
	mH = 203
	hB = 0
	eW = m.G1
	EH = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[70])))
	EI = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[20])))
	EJ = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[1])))
	EK = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[71])))
	dy = Fn2256(m, eW+736816, hB, EH, EI, EJ, EK)
	a = m.M
	if dy == hB {
		c8 = mH
		c9 = G
		da = hB
		db = v
		dc = g
		goto q
	}
	EL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dy
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hC
	EM = m.G1
	EN = *(*int32)(unsafe.Add(a, uint32(EM)+uint32(_consts[27])))
	b8 = Fn2257(m, EN, b+52, -2147483647, hC)
	a = m.M
	mI = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < mI {
		goto aT
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = mJ
	if mJ != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
aT:
	if b8 == 0 {
		c8 = mH
		c9 = G
		da = hC
		db = v
		dc = g
		goto q
	}
	EO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	EP = m.G9
	EQ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(EQ)+uint32(_consts[72])))
	if EO != EP {
		goto fr
	}
	ER = m.Env.PyDict_SetItem(m, g, mK, b8)
	a = m.M
	mL = ER
fs:
	mM = 0
	if mM <= mL {
		goto ft
	}
	x = 203
	y = b8
	z = G
	A = 0
	B = v
	C = g
	D = mM
	goto d
fr:
	ES = m.Env.PyObject_SetItem(m, g, mK, b8)
	a = m.M
	mL = ES
	goto fs
ft:
	mN = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < mN {
		goto aU
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = mO
	if mO != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aU:
	mP = 207
	hD = 0
	eX = m.G1
	ET = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[73])))
	EU = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[20])))
	EV = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[1])))
	EW = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[74])))
	dz = Fn2256(m, eX+736832, hD, ET, EU, EV, EW)
	a = m.M
	if dz == hD {
		c8 = mP
		c9 = G
		da = hD
		db = v
		dc = g
		goto q
	}
	EX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dz
	hE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hE
	EY = m.G1
	EZ = *(*int32)(unsafe.Add(a, uint32(EY)+uint32(_consts[27])))
	b9 = Fn2257(m, EZ, b+52, -2147483647, hE)
	a = m.M
	mQ = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < mQ {
		goto aV
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = mR
	if mR != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
aV:
	if b9 == 0 {
		c8 = mP
		c9 = G
		da = hE
		db = v
		dc = g
		goto q
	}
	E0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	E1 = m.G9
	E2 = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(E2)+uint32(_consts[75])))
	if E0 != E1 {
		goto fu
	}
	E3 = m.Env.PyDict_SetItem(m, g, mS, b9)
	a = m.M
	mT = E3
fv:
	mU = 0
	if mU <= mT {
		goto fw
	}
	x = 207
	y = b9
	z = G
	A = 0
	B = v
	C = g
	D = mU
	goto d
fu:
	E4 = m.Env.PyObject_SetItem(m, g, mS, b9)
	a = m.M
	mT = E4
	goto fv
fw:
	mV = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < mV {
		goto aW
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = mW
	if mW != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aW:
	mX = 0
	eY = m.G1
	E5 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[76])))
	E6 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[20])))
	E7 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[1])))
	E8 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[77])))
	by = Fn2256(m, eY+736848, mX, E5, E6, E7, E8)
	a = m.M
	if by == 0 {
		Y = 211
		Z = G
		aa = v
		ab = g
		ac = mX
		goto f
	}
	E9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, by)
	a = m.M
	Fa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Fb = m.G9
	Fc = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(Fc)+uint32(_consts[78])))
	if Fa != Fb {
		goto fx
	}
	Fd = m.Env.PyDict_SetItem(m, g, mY, by)
	a = m.M
	mZ = Fd
fy:
	m0 = 0
	if m0 <= mZ {
		goto fz
	}
	x = 211
	y = by
	z = G
	A = 0
	B = v
	C = g
	D = m0
	goto d
fx:
	Fe = m.Env.PyObject_SetItem(m, g, mY, by)
	a = m.M
	mZ = Fe
	goto fy
fz:
	m1 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < m1 {
		goto aX
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = m2
	if m2 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aX:
	eZ = m.G1
	Ff = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[79])))
	Fg = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[20])))
	Fh = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[1])))
	Fi = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[80])))
	ca = Fn2256(m, eZ+736864, 2, Ff, Fg, Fh, Fi)
	a = m.M
	if ca == 0 {
		Y = 221
		Z = G
		aa = v
		ab = g
		ac = 0
		goto f
	}
	Fj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ca)
	a = m.M
	cb = Fn2262(m, ca)
	a = m.M
	if cb == 0 {
		l = 221
		n = ca
		o = G
		p = v
		q = g
		goto b
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < m3 {
		goto aY
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = m4
	if m4 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
aY:
	Fk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Fl = m.G9
	Fm = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[81])))
	if Fk != Fl {
		goto fA
	}
	Fn = m.Env.PyDict_SetItem(m, g, m5, cb)
	a = m.M
	m6 = Fn
fB:
	m7 = 0
	if m7 <= m6 {
		goto fC
	}
	aA = 221
	aB = G
	aC = m7
	aD = v
	aE = g
	aF = cb
	goto i
fA:
	Fo = m.Env.PyObject_SetItem(m, g, m5, cb)
	a = m.M
	m6 = Fo
	goto fB
fC:
	m8 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < m8 {
		goto aZ
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = m9
	if m9 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
aZ:
	na = 225
	hF = 0
	e0 = m.G1
	Fp = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[82])))
	Fq = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[20])))
	Fr = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[1])))
	Fs = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[83])))
	bz = Fn2256(m, e0+736880, hF, Fp, Fq, Fr, Fs)
	a = m.M
	if bz == hF {
		c8 = na
		c9 = G
		da = hF
		db = v
		dc = g
		goto q
	}
	Ft = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bz)
	a = m.M
	Fu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Fv = m.G9
	Fw = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(Fw)+uint32(_consts[84])))
	if Fu != Fv {
		goto fD
	}
	Fx = m.Env.PyDict_SetItem(m, g, nb, bz)
	a = m.M
	nc = Fx
fE:
	nd = 0
	if nd <= nc {
		goto fF
	}
	aA = na
	aB = G
	aC = nd
	aD = v
	aE = g
	aF = bz
	goto i
fD:
	Fy = m.Env.PyObject_SetItem(m, g, nb, bz)
	a = m.M
	nc = Fy
	goto fE
fF:
	ne = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ne {
		goto a0
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = nf
	if nf != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
a0:
	ng = 154
	Fz = m.G1
	FA = *(*int32)(unsafe.Add(a, uint32(Fz)+uint32(_consts[62])))
	cc = Fn2258(m, G, FA, v, g)
	a = m.M
	if cc == 0 {
		zC = ng
		zD = G
		zE = v
		zF = g
		goto aF
	}
	FB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cc)
	a = m.M
	nh = 0
	ni = m.G1
	FC = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[1])))
	FD = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[62])))
	FE = m.Env.PyDict_SetItem(m, FC, FD, cc)
	a = m.M
	if !(nh <= FE) {
		aA = ng
		aB = G
		aC = nh
		aD = v
		aE = g
		aF = cc
		goto i
	}
	nj = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < nj {
		goto a1
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = nk
	if nk != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
a1:
	nl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < nl {
		goto a2
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = nm
	if nm != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a2:
	nn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < nn {
		goto a3
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = no
	if no != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a3:
	np = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < np {
		goto a4
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = nq
	if nq != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a4:
	nr = 0
	e1 = m.G1
	FF = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[85])))
	FG = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[20])))
	FH = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[1])))
	FI = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[86])))
	cd = Fn2256(m, e1+736896, nr, FF, FG, FH, FI)
	a = m.M
	if cd == 0 {
		e = 254
		f = 1
		goto a
	}
	FJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cd)
	a = m.M
	ns = m.G1
	FK = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[1])))
	FL = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[85])))
	FM = m.Env.PyDict_SetItem(m, FK, FL, cd)
	a = m.M
	if !(0 <= FM) {
		s = 254
		t = cd
		u = nr
		goto c
	}
	nt = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < nt {
		goto a5
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = nu
	if nu != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
a5:
	nv = 0
	hG = m.G1
	FN = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[4])))
	nw = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[87])))
	FO = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[20])))
	J = Fn2255(m, nv, FN, nw, nw, FO, nv)
	a = m.M
	if J == 0 {
		e = 258
		f = 1
		goto a
	}
	FP = *(*int32)(unsafe.Add(a, uint32(J)+4))
	FQ = m.G9
	FR = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(FR)+uint32(_consts[88])))
	if FP != FQ {
		goto fG
	}
	FS = m.G5
	FT = m.Env.PyDict_SetItem(m, J, nx, FS)
	a = m.M
	ny = FT
fH:
	gb = 0
	if gb <= ny {
		goto fI
	}
	s = 260
	t = J
	u = gb
	goto c
fG:
	FU = m.G5
	FV = m.Env.PyObject_SetItem(m, J, nx, FU)
	a = m.M
	ny = FV
	goto fH
fI:
	hH = 261
	FW = m.G1
	FX = *(*int32)(unsafe.Add(a, uint32(FW)+uint32(_consts[18])))
	bA = Fn2263(m, FX)
	a = m.M
	if bA == 0 {
		s = hH
		t = J
		u = gb
		goto c
	}
	FY = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(FY)+uint32(_consts[89])))
	FZ = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	nA = *(*int32)(unsafe.Add(a, uint32(FZ)+72))
	if nA == 0 {
		goto fJ
	}
	F0 = m.T0[nA].(func(*base.Module, int32, int32) int32)(m, bA, nz)
	a = m.M
	dA = F0
fK:
	if dA != 0 {
		goto fL
	}
	hI = 0
	ar = hH
	as = hI
	at = hI
	au = J
	av = hI
	aw = bA
	ax = gb
	goto j
fJ:
	F1 = m.Env.PyObject_GetAttr(m, bA, nz)
	a = m.M
	dA = F1
	goto fK
fL:
	nB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < nB {
		goto a6
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = nC
	if nC != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
a6:
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hJ
	F2 = m.G1
	F3 = *(*int32)(unsafe.Add(a, uint32(F2)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dA
	ce = Fn2257(m, F3, b+52, -2147483647, hJ)
	a = m.M
	nD = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < nD {
		goto a7
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = nE
	if nE != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
a7:
	if ce == 0 {
		ag = hH
		ah = hJ
		ai = J
		goto h
	}
	F4 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	F5 = m.G9
	F6 = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(F6)+uint32(_consts[91])))
	if F4 != F5 {
		goto fM
	}
	F7 = m.Env.PyDict_SetItem(m, J, nF, ce)
	a = m.M
	nG = F7
fN:
	nH = 0
	if nH <= nG {
		goto fO
	}
	Y = 261
	Z = ce
	aa = J
	ab = nH
	ac = 0
	goto f
fM:
	F8 = m.Env.PyObject_SetItem(m, J, nF, ce)
	a = m.M
	nG = F8
	goto fN
fO:
	nI = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < nI {
		goto a8
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = nJ
	if nJ != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
a8:
	e2 = m.G1
	F9 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[92])))
	Ga = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[20])))
	Gb = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[1])))
	Gc = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[93])))
	cf = Fn2256(m, e2+736912, 2, F9, Ga, Gb, Gc)
	a = m.M
	if cf == 0 {
		s = 263
		t = J
		u = 0
		goto c
	}
	Gd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cf)
	a = m.M
	cg = Fn2262(m, cf)
	a = m.M
	if cg == 0 {
		fF = 263
		fG = cf
		fH = J
		goto w
	}
	nK = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < nK {
		goto a9
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = nL
	if nL != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
a9:
	Ge = *(*int32)(unsafe.Add(a, uint32(J)+4))
	Gf = m.G9
	Gg = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(Gg)+uint32(_consts[94])))
	if Ge != Gf {
		goto fP
	}
	Gh = m.Env.PyDict_SetItem(m, J, nM, cg)
	a = m.M
	nN = Gh
fQ:
	nO = 0
	if nO <= nN {
		goto fR
	}
	l = 263
	n = cg
	o = nO
	p = J
	q = 0
	goto b
fP:
	Gi = m.Env.PyObject_SetItem(m, J, nM, cg)
	a = m.M
	nN = Gi
	goto fQ
fR:
	nP = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < nP {
		goto ba
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = nQ
	if nQ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
ba:
	nR = m.G1
	Gj = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[4])))
	Gk = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[87])))
	Gl = m.G8
	ch = Fn2258(m, Gl, Gk, Gj, J)
	a = m.M
	if ch == 0 {
		s = 258
		t = J
		u = 0
		goto c
	}
	Gm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ch)
	a = m.M
	nS = 0
	nT = m.G1
	Gn = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[1])))
	Go = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[87])))
	Gp = m.Env.PyDict_SetItem(m, Gn, Go, ch)
	a = m.M
	if !(nS <= Gp) {
		l = 258
		n = ch
		o = nS
		p = J
		q = 0
		goto b
	}
	nU = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < nU {
		goto bb
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = nV
	if nV != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
bb:
	nW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < nW {
		goto bc
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = nX
	if nX != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bc:
	Gq = m.G1
	Gr = *(*int32)(unsafe.Add(a, uint32(Gq)+uint32(_consts[87])))
	dB = Fn2263(m, Gr)
	a = m.M
	if dB == 0 {
		e = 269
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dB
	ak = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ak == 0 {
		s = 269
		t = dB
		u = 0
		goto c
	}
	nY = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < nY {
		goto bd
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = nZ
	if nZ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
bd:
	n0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < n0 {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = n0 + 1
fS:
	gc = 269
	aG = Fn2259(m, ak)
	a = m.M
	if aG == 0 {
		n1 = 0
		l = gc
		n = ak
		o = n1
		p = ak
		q = n1
		goto b
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < n2 {
		goto be
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = n3
	if n3 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
be:
	aX = Fn2260(m, aG)
	a = m.M
	if aX == 0 {
		R = gc
		S = ak
		T = aG
		goto e
	}
	hK = 0
	n4 = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[95])))
	Gs = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[20])))
	aM = Fn2255(m, aX, aG, n5, n5, Gs, hK)
	a = m.M
	if aM == hK {
		zN = gc
		zO = ak
		zP = aG
		zQ = aX
		zR = hK
		goto aD
	}
	if aG == ak {
		goto fT
	}
	n6 = 0
	Gt = m.G1
	Gu = m.Env.PyDict_SetItemString(m, aM, Gt+89309, ak)
	a = m.M
	if Gu < n6 {
		zH = gc
		zI = ak
		zJ = aG
		zK = aX
		zL = aM
		zM = n6
		goto aE
	}
fT:
	n7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < n7 {
		goto bf
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = n8
	if n8 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bf:
	Gv = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	Gw = m.G9
	n9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[7])))
	ob = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[88])))
	if Gv != Gw {
		goto fU
	}
	Gx = m.Env.PyDict_SetItem(m, aM, ob, oa)
	a = m.M
	oc = Gx
fV:
	hL = 0
	if hL <= oc {
		goto fW
	}
	Y = 271
	Z = aG
	aa = aX
	ab = aM
	ac = hL
	goto f
fU:
	Gy = m.Env.PyObject_SetItem(m, aM, ob, oa)
	a = m.M
	oc = Gy
	goto fV
fW:
	Gz = m.G1
	GA = *(*int32)(unsafe.Add(a, uint32(Gz)+uint32(_consts[95])))
	ci = Fn2258(m, aX, GA, aG, aM)
	a = m.M
	if ci == 0 {
		Y = 269
		Z = aG
		aa = aX
		ab = aM
		ac = hL
		goto f
	}
	GB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ci)
	a = m.M
	od = 0
	oe = m.G1
	GC = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[1])))
	GD = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[95])))
	GE = m.Env.PyDict_SetItem(m, GC, GD, ci)
	a = m.M
	if !(od <= GE) {
		x = 269
		y = ci
		z = aG
		A = 0
		B = aX
		C = aM
		D = od
		goto d
	}
	of = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < of {
		goto bg
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = og
	if og != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
bg:
	oh = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < oh {
		goto bh
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = oi
	if oi != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bh:
	oj = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < oj {
		goto bi
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ok
	if ok != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bi:
	ol = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ol {
		goto bj
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = om
	if om != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bj:
	on = 0
	gd = m.G1
	GF = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[4])))
	oo = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[96])))
	GG = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[20])))
	GH = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[97])))
	E = Fn2255(m, on, GF, oo, oo, GG, GH)
	a = m.M
	if E == 0 {
		e = 274
		f = 1
		goto a
	}
	hM = 274
	op = 0
	aV = m.Env.PyList_New(m, op)
	a = m.M
	if aV == op {
		i8 = hM
		i9 = E
		ja = on
		goto L
	}
	GI = *(*int32)(unsafe.Add(a, uint32(E)+4))
	GJ = m.G9
	GK = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(GK)+uint32(_consts[88])))
	if GI != GJ {
		goto fX
	}
	GL = m.G5
	GM = m.Env.PyDict_SetItem(m, E, oq, GL)
	a = m.M
	or = GM
fY:
	ge = 0
	if ge <= or {
		goto fZ
	}
	Y = 285
	Z = E
	aa = aV
	ab = ge
	ac = 0
	goto f
fX:
	GN = m.G5
	GO = m.Env.PyObject_SetItem(m, E, oq, GN)
	a = m.M
	or = GO
	goto fY
fZ:
	GP = m.G1
	GQ = *(*int32)(unsafe.Add(a, uint32(GP)+uint32(_consts[18])))
	bB = Fn2263(m, GQ)
	a = m.M
	if bB == 0 {
		zt = ge
		goto aI
	}
	GR = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(GR)+uint32(_consts[89])))
	GS = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	ot = *(*int32)(unsafe.Add(a, uint32(GS)+72))
	if ot == 0 {
		goto f0
	}
	GT = m.T0[ot].(func(*base.Module, int32, int32) int32)(m, bB, os)
	a = m.M
	dC = GT
f1:
	if dC != 0 {
		goto f2
	}
	zu = ge
	zv = bB
	goto aH
f0:
	GU = m.Env.PyObject_GetAttr(m, bB, os)
	a = m.M
	dC = GU
	goto f1
f2:
	ou = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ou {
		goto bk
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ov
	if ov != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bk:
	hN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hN
	GV = m.G1
	GW = *(*int32)(unsafe.Add(a, uint32(GV)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dC
	cj = Fn2257(m, GW, b+52, -2147483647, hN)
	a = m.M
	ow = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < ow {
		goto bl
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = ox
	if ox != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
bl:
	if cj == 0 {
		zt = hN
		goto aI
	}
	GX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	GY = m.G9
	GZ = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(GZ)+uint32(_consts[91])))
	if GX != GY {
		goto f3
	}
	G4 = m.Env.PyDict_SetItem(m, E, oy, cj)
	a = m.M
	oz = G4
f4:
	oA = 0
	if oA <= oz {
		goto f5
	}
	zw = oA
	zx = cj
	zy = 0
	goto aG
f3:
	Ha = m.Env.PyObject_SetItem(m, E, oy, cj)
	a = m.M
	oz = Ha
	goto f4
f5:
	oB = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < oB {
		goto bm
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = oC
	if oC != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
bm:
	e3 = m.G1
	Hb = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[98])))
	Hc = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[20])))
	Hd = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[1])))
	He = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[99])))
	ck = Fn2256(m, e3+736928, 2, Hb, Hc, Hd, He)
	a = m.M
	if ck != 0 {
		goto f6
	}
	oD = 0
f7:
	zp = 0
	zq = oD
	zr = 0
	goto aJ
f8:
	oE = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < oE {
		goto bn
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = oF
	if oF != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
bn:
	Hg = *(*int32)(unsafe.Add(a, uint32(E)+4))
	Hh = m.G9
	Hi = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(Hi)+uint32(_consts[94])))
	if Hg != Hh {
		goto f9
	}
	Hj = m.Env.PyDict_SetItem(m, E, oG, cl)
	a = m.M
	oH = Hj
ga:
	oI = 0
	if oI <= oH {
		goto gb
	}
	zp = cl
	zq = oI
	zr = 0
	goto aJ
f6:
	Hf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ck)
	a = m.M
	cl = Fn2262(m, ck)
	a = m.M
	if cl != 0 {
		goto f8
	}
	oD = ck
	goto f7
f9:
	Hk = m.Env.PyObject_SetItem(m, E, oG, cl)
	a = m.M
	oH = Hk
	goto ga
gb:
	oJ = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < oJ {
		goto bo
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = oK
	if oK != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
bo:
	oL = 0
	e4 = m.G1
	Hl = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[100])))
	Hm = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[20])))
	Hn = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[1])))
	Ho = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[101])))
	bk = Fn2256(m, e4+736944, oL, Hl, Hm, Hn, Ho)
	a = m.M
	if bk != 0 {
		goto gc
	}
	oM = 0
	oQ = oM
	oR = oL
	oS = oM
gd:
	oT = 0
	ba = 311
	bb = oT
	bc = E
	bd = oQ
	be = aV
	bf = oR
	bg = oS
	bh = oT
	goto o
ge:
	oU = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < oU {
		goto bp
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = oV
	if oV != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bp:
	hO = 0
	e5 = m.G1
	Hw = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[102])))
	Hx = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[20])))
	Hy = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[1])))
	Hz = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[103])))
	dD = Fn2256(m, e5+736960, hO, Hw, Hx, Hy, Hz)
	a = m.M
	if dD == hO {
		zj = hO
		goto aL
	}
	HA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dD
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hP
	HB = m.G1
	HC = *(*int32)(unsafe.Add(a, uint32(HB)+uint32(_consts[27])))
	cm = Fn2257(m, HC, b+52, -2147483647, hP)
	a = m.M
	oW = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < oW {
		goto bq
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = oX
	if oX != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
bq:
	if cm == 0 {
		zj = hP
		goto aL
	}
	HD = *(*int32)(unsafe.Add(a, uint32(E)+4))
	HE = m.G9
	HF = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(HF)+uint32(_consts[104])))
	if HD != HE {
		goto gf
	}
	HG = m.Env.PyDict_SetItem(m, E, oY, cm)
	a = m.M
	oZ = HG
gg:
	o0 = 0
	if o0 <= oZ {
		goto gh
	}
	zl = cm
	zm = o0
	zn = 0
	goto aK
gc:
	Hp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bk)
	a = m.M
	Hq = m.Env.PyList_Append(m, aV, bk)
	a = m.M
	Hr = *(*int32)(unsafe.Add(a, uint32(E)+4))
	Hs = m.G9
	Ht = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(Ht)+uint32(_consts[69])))
	if Hr != Hs {
		goto gi
	}
	Hu = m.Env.PyDict_SetItem(m, E, oN, bk)
	a = m.M
	oO = Hu
gj:
	oP = 0
	if oP <= oO {
		goto ge
	}
	oQ = bk
	oR = oP
	oS = 0
	goto gd
gi:
	Hv = m.Env.PyObject_SetItem(m, E, oN, bk)
	a = m.M
	oO = Hv
	goto gj
gf:
	HH = m.Env.PyObject_SetItem(m, E, oY, cm)
	a = m.M
	oZ = HH
	goto gg
gh:
	o1 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < o1 {
		goto br
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = o2
	if o2 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
br:
	o3 = m.G1
	HI = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[4])))
	HJ = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[96])))
	HK = m.G8
	bC = Fn2258(m, HK, HJ, HI, E)
	a = m.M
	if bC == 0 {
		fF = hM
		fG = E
		fH = aV
		goto w
	}
	HL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
	a = m.M
	Fn2264(m, aV, bC)
	a = m.M
	o4 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < o4 {
		goto bs
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = o5
	if o5 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bs:
	o6 = 0
	o7 = m.G1
	HM = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[1])))
	HN = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[96])))
	HO = m.Env.PyDict_SetItem(m, HM, HN, bC)
	a = m.M
	if HO < o6 {
		aR = hM
		aS = E
		aT = bC
		aU = o6
		goto l
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < o8 {
		goto bt
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = o9
	if o9 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bt:
	pa = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < pa {
		goto bu
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = pb
	if pb != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bu:
	HP = m.G1
	HQ = *(*int32)(unsafe.Add(a, uint32(HP)+uint32(_consts[96])))
	dE = Fn2263(m, HQ)
	a = m.M
	if dE == 0 {
		e = 320
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dE
	pc = 320
	pd = 0
	al = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if al != 0 {
		goto gk
	}
	U = pc
	V = pd
	W = dE
	X = 0
g:
	gn = 0
	ba = U
	bb = V
	bc = W
	bd = gn
	be = X
	bf = gn
	bg = gn
	bh = gn
	goto o
N:
	y3 = 0
	x = iW
	y = iX
	z = iY
	A = iZ
	B = y3
	C = i0
	D = y3
	goto d
s:
	y2 = 0
	ev = cZ
	ew = y2
	ex = c0
	ey = c1
	ez = c2
	eA = y2
	goto C
bv:
	cZ = yZ
	c0 = 0
	c1 = y0
	c2 = y1
	goto s
p:
	l = bS
	n = ad
	o = 0
	p = bT
	q = i
	goto b
bw:
	yY = 0
	ev = 461
	ew = yX
	ex = ay
	ey = F
	ez = yY
	eA = yY
	goto C
m:
	yW = 0
	ba = a3
	bb = a4
	bc = a5
	bd = a6
	be = a7
	bf = a8
	bg = yW
	bh = yW
	goto o
bx:
	yV = 0
	dd = 490
	bU = N
	de = yU
	df = az
	dg = af
	dh = a2
	di = yV
	dj = yV
	goto t
by:
	yU = 0
	goto bx
bz:
	yT = 0
	dd = 492
	bU = N
	de = yS
	df = az
	dg = af
	dh = a2
	di = yT
	dj = yT
	goto t
bA:
	yR = 0
	dd = 497
	bU = N
	de = yQ
	df = az
	dg = af
	dh = a2
	di = yR
	dj = yR
	goto t
bB:
	yQ = 0
	goto bA
x:
	c3 = fB
	c4 = 0
	c5 = fC
	c6 = fD
	c7 = fE
	goto r
bC:
	c3 = 518
	c4 = yP
	c5 = ae
	c6 = r
	c7 = 0
	goto r
gk:
	pe = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < pe {
		goto bD
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = pf
	if pf != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
bD:
	pg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < pg {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = pg + 1
gl:
	aH = Fn2259(m, al)
	a = m.M
	if aH == 0 {
		ph = 0
		a3 = pc
		a4 = pd
		a5 = al
		a6 = al
		a7 = ph
		a8 = ph
		goto m
	}
	pi = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < pi {
		goto bE
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = pj
	if pj != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bE:
	aY = Fn2260(m, aH)
	a = m.M
	if aY == 0 {
		fB = 320
		fC = al
		fD = aH
		fE = 0
		goto x
	}
	pk = 0
	pl = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[105])))
	HR = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[20])))
	aN = Fn2255(m, aY, aH, pm, pm, HR, pk)
	a = m.M
	if aN == 0 {
		aA = 320
		aB = aY
		aC = al
		aD = aH
		aE = pk
		aF = 0
		goto i
	}
	if aH == al {
		goto gm
	}
	pn = 0
	HS = m.G1
	HT = m.Env.PyDict_SetItemString(m, aN, HS+89309, al)
	a = m.M
	if !(pn <= HT) {
		x = 320
		y = aN
		z = aY
		A = al
		B = aH
		C = pn
		D = 0
		goto d
	}
gm:
	po = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < po {
		goto bF
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = pp
	if pp != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bF:
	HU = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	HV = m.G9
	pq = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[7])))
	ps = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[88])))
	if HU != HV {
		goto gn
	}
	HW = m.Env.PyDict_SetItem(m, aN, ps, pr)
	a = m.M
	pt = HW
gp:
	hQ = 0
	if hQ <= pt {
		goto gq
	}
	l = 322
	n = aN
	o = aY
	p = aH
	q = hQ
	goto b
gn:
	HX = m.Env.PyObject_SetItem(m, aN, ps, pr)
	a = m.M
	pt = HX
	goto gp
gq:
	pu = 320
	HY = m.G1
	HZ = *(*int32)(unsafe.Add(a, uint32(HY)+uint32(_consts[105])))
	cn = Fn2258(m, aY, HZ, aH, aN)
	a = m.M
	if cn == 0 {
		l = pu
		n = aN
		o = aY
		p = aH
		q = hQ
		goto b
	}
	H0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cn)
	a = m.M
	pv = 0
	pw = m.G1
	H1 = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[1])))
	H2 = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[105])))
	H3 = m.Env.PyDict_SetItem(m, H1, H2, cn)
	a = m.M
	if H3 < pv {
		gu = pu
		gv = aN
		gw = aY
		gx = cn
		gy = aH
		gz = pv
		goto F
	}
	px = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < px {
		goto bG
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = py
	if py != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
bG:
	pz = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < pz {
		goto bH
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = pA
	if pA != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bH:
	pB = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < pB {
		goto bI
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = pC
	if pC != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bI:
	pD = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < pD {
		goto bJ
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = pE
	if pE != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bJ:
	hR = 0
	hS = m.G1
	H4 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[4])))
	pF = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[106])))
	H5 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[20])))
	h = Fn2255(m, hR, H4, pF, pF, H5, hR)
	a = m.M
	if h == 0 {
		e = 325
		f = 1
		goto a
	}
	O = m.Env.PyList_New(m, int32(0))
	a = m.M
	if O == 0 {
		s = 325
		t = h
		u = hR
		goto c
	}
	H6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	H7 = m.G9
	H8 = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(H8)+uint32(_consts[88])))
	if H6 != H7 {
		goto gr
	}
	H9 = m.G5
	Ia = m.Env.PyDict_SetItem(m, h, pG, H9)
	a = m.M
	pH = Ia
gs:
	hT = 0
	if hT <= pH {
		goto gt
	}
	Y = 327
	Z = O
	aa = h
	ab = hT
	ac = 0
	goto f
gr:
	Ib = m.G5
	Ic = m.Env.PyObject_SetItem(m, h, pG, Ib)
	a = m.M
	pH = Ic
	goto gs
gt:
	pI = 329
	e6 = m.G1
	Id = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[107])))
	Ie = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[20])))
	If = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[1])))
	Ig = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[108])))
	dF = Fn2256(m, e6+736976, 1, Id, Ie, If, Ig)
	a = m.M
	if dF == 0 {
		zC = pI
		zD = O
		zE = h
		zF = hT
		goto aF
	}
	Ih = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dF
	hU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hU
	Ii = m.G1
	Ij = *(*int32)(unsafe.Add(a, uint32(Ii)+uint32(_consts[90])))
	co = Fn2257(m, Ij, b+52, -2147483647, hU)
	a = m.M
	pJ = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < pJ {
		goto bK
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = pK
	if pK != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
bK:
	if co == 0 {
		aR = pI
		aS = O
		aT = hU
		aU = h
		goto l
	}
	Ik = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Il = m.G9
	Im = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(Im)+uint32(_consts[91])))
	if Ik != Il {
		goto gu
	}
	In = m.Env.PyDict_SetItem(m, h, pL, co)
	a = m.M
	pM = In
gv:
	pN = 0
	if pN <= pM {
		goto gw
	}
	l = 329
	n = co
	o = O
	p = h
	q = pN
	goto b
gu:
	Io = m.Env.PyObject_SetItem(m, h, pL, co)
	a = m.M
	pM = Io
	goto gv
gw:
	pO = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < pO {
		goto bL
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = pP
	if pP != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
bL:
	e7 = m.G1
	Ip = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[109])))
	Iq = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[20])))
	Ir = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[1])))
	Is = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[110])))
	cp = Fn2256(m, e7+736992, 2, Ip, Iq, Ir, Is)
	a = m.M
	if cp == 0 {
		fF = 335
		fG = O
		fH = h
		goto w
	}
	It = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cp)
	a = m.M
	cq = Fn2262(m, cp)
	a = m.M
	if cq == 0 {
		l = 335
		n = cp
		o = O
		p = h
		q = 0
		goto b
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < pQ {
		goto bM
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = pR
	if pR != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
bM:
	Iu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Iv = m.G9
	Iw = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(Iw)+uint32(_consts[94])))
	if Iu != Iv {
		goto gx
	}
	Ix = m.Env.PyDict_SetItem(m, h, pS, cq)
	a = m.M
	pT = Ix
gy:
	pU = 0
	if pU <= pT {
		goto gz
	}
	Y = 335
	Z = O
	aa = h
	ab = cq
	ac = pU
	goto f
gx:
	Iy = m.Env.PyObject_SetItem(m, h, pS, cq)
	a = m.M
	pT = Iy
	goto gy
gz:
	pV = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < pV {
		goto bN
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = pW
	if pW != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
bN:
	pX = 363
	hV = 0
	e8 = m.G1
	Iz = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[111])))
	IA = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[20])))
	IB = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[1])))
	IC = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[112])))
	bl = Fn2256(m, e8+737008, hV, Iz, IA, IB, IC)
	a = m.M
	if bl == hV {
		aR = pX
		aS = O
		aT = hV
		aU = h
		goto l
	}
	ID = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bl)
	a = m.M
	IE = m.Env.PyList_Append(m, O, bl)
	a = m.M
	IF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	IG = m.G9
	IH = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(IH)+uint32(_consts[69])))
	if IF != IG {
		goto gA
	}
	II = m.Env.PyDict_SetItem(m, h, pY, bl)
	a = m.M
	pZ = II
gB:
	p0 = 0
	if p0 <= pZ {
		goto gC
	}
	aA = pX
	aB = O
	aC = p0
	aD = h
	aE = bl
	aF = 0
	goto i
gA:
	IJ = m.Env.PyObject_SetItem(m, h, pY, bl)
	a = m.M
	pZ = IJ
	goto gB
gC:
	p1 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < p1 {
		goto bO
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = p2
	if p2 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bO:
	hW = 368
	hX = 0
	e9 = m.G1
	IK = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[113])))
	IL = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[20])))
	IM = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[1])))
	IN = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[114])))
	dG = Fn2256(m, e9+737024, hX, IK, IL, IM, IN)
	a = m.M
	if dG == hX {
		aR = hW
		aS = O
		aT = hX
		aU = h
		goto l
	}
	IO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dG
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hY
	IP = m.G1
	IQ = *(*int32)(unsafe.Add(a, uint32(IP)+uint32(_consts[27])))
	cr = Fn2257(m, IQ, b+52, -2147483647, hY)
	a = m.M
	p3 = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < p3 {
		goto bP
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = p4
	if p4 != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
bP:
	if cr == 0 {
		aR = hW
		aS = O
		aT = hY
		aU = h
		goto l
	}
	IR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	IS = m.G9
	IT = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(IT)+uint32(_consts[115])))
	if IR != IS {
		goto gD
	}
	IU = m.Env.PyDict_SetItem(m, h, p5, cr)
	a = m.M
	p6 = IU
gE:
	p7 = 0
	if p7 <= p6 {
		goto gF
	}
	aA = hW
	aB = O
	aC = p7
	aD = h
	aE = cr
	aF = 0
	goto i
gD:
	IV = m.Env.PyObject_SetItem(m, h, p5, cr)
	a = m.M
	p6 = IV
	goto gE
gF:
	p8 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < p8 {
		goto bQ
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = p9
	if p9 != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
bQ:
	hZ = 372
	h0 = 0
	fa = m.G1
	IW = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[116])))
	IX = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[20])))
	IY = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[1])))
	IZ = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[117])))
	dH = Fn2256(m, fa+737040, h0, IW, IX, IY, IZ)
	a = m.M
	if dH == h0 {
		aR = hZ
		aS = O
		aT = h0
		aU = h
		goto l
	}
	I0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dH
	h1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h1
	I1 = m.G1
	I2 = *(*int32)(unsafe.Add(a, uint32(I1)+uint32(_consts[27])))
	cs = Fn2257(m, I2, b+52, -2147483647, h1)
	a = m.M
	qa = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < qa {
		goto bR
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = qb
	if qb != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
bR:
	if cs == 0 {
		aR = hZ
		aS = O
		aT = h1
		aU = h
		goto l
	}
	I3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	I4 = m.G9
	I5 = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(I5)+uint32(_consts[55])))
	if I3 != I4 {
		goto gG
	}
	I6 = m.Env.PyDict_SetItem(m, h, qc, cs)
	a = m.M
	qd = I6
gH:
	qe = 0
	if qe <= qd {
		goto gI
	}
	aA = hZ
	aB = O
	aC = qe
	aD = h
	aE = cs
	aF = 0
	goto i
gG:
	I7 = m.Env.PyObject_SetItem(m, h, qc, cs)
	a = m.M
	qd = I7
	goto gH
gI:
	qf = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < qf {
		goto bS
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = qg
	if qg != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
bS:
	qh = m.G1
	I8 = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[4])))
	I9 = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[106])))
	Ja = m.G8
	bD = Fn2258(m, Ja, I9, I8, h)
	a = m.M
	if bD == 0 {
		fF = 325
		fG = O
		fH = h
		goto w
	}
	Jb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	Fn2264(m, O, bD)
	a = m.M
	qi = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < qi {
		goto bT
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = qj
	if qj != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bT:
	qk = 0
	ql = m.G1
	Jc = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[1])))
	Jd = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[106])))
	Je = m.Env.PyDict_SetItem(m, Jc, Jd, bD)
	a = m.M
	if !(qk <= Je) {
		zd = 325
		ze = h
		zf = bD
		zg = qk
		goto aM
	}
	qm = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < qm {
		goto bU
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = qn
	if qn != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bU:
	qo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < qo {
		goto bV
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = qp
	if qp != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bV:
	Jf = m.G1
	Jg = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[106])))
	dI = Fn2263(m, Jg)
	a = m.M
	if dI == 0 {
		e = 380
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dI
	h2 = 0
	qq = 380
	am = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if am == h2 {
		ag = qq
		ah = h2
		ai = dI
		goto h
	}
	qr = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < qr {
		goto bW
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = qs
	if qs != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
bW:
	qt = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < qt {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = qt + 1
gJ:
	aI = Fn2259(m, am)
	a = m.M
	if aI == 0 {
		h3 = 0
		ar = qq
		as = h2
		at = h3
		au = am
		av = am
		aw = h3
		ax = h3
		goto j
	}
	qu = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < qu {
		goto bX
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = qv
	if qv != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bX:
	qw = 380
	aZ = Fn2260(m, aI)
	a = m.M
	if aZ == 0 {
		i8 = qw
		i9 = aI
		ja = am
		goto L
	}
	h4 = 0
	qx = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[118])))
	Jh = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[20])))
	aO = Fn2255(m, aZ, aI, qy, qy, Jh, h4)
	a = m.M
	if aO == h4 {
		c8 = qw
		c9 = aI
		da = h4
		db = aZ
		dc = am
		goto q
	}
	if aI == am {
		goto gK
	}
	qz = 0
	Ji = m.G1
	Jj = m.Env.PyDict_SetItemString(m, aO, Ji+89309, am)
	a = m.M
	if !(qz <= Jj) {
		x = 380
		y = aO
		z = aI
		A = 0
		B = aZ
		C = am
		D = qz
		goto d
	}
gK:
	qA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < qA {
		goto bY
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = qB
	if qB != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bY:
	Jk = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	Jl = m.G9
	qC = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[7])))
	qE = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[88])))
	if Jk != Jl {
		goto gL
	}
	Jm = m.Env.PyDict_SetItem(m, aO, qE, qD)
	a = m.M
	qF = Jm
gM:
	h5 = 0
	if h5 <= qF {
		goto gN
	}
	l = 382
	n = aO
	o = aI
	p = aZ
	q = h5
	goto b
gL:
	Jn = m.Env.PyObject_SetItem(m, aO, qE, qD)
	a = m.M
	qF = Jn
	goto gM
gN:
	qG = 380
	Jo = m.G1
	Jp = *(*int32)(unsafe.Add(a, uint32(Jo)+uint32(_consts[118])))
	ct = Fn2258(m, aZ, Jp, aI, aO)
	a = m.M
	if ct == 0 {
		l = qG
		n = aO
		o = aI
		p = aZ
		q = h5
		goto b
	}
	Jq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ct)
	a = m.M
	qH = 0
	qI = m.G1
	Jr = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[1])))
	Js = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[118])))
	Jt = m.Env.PyDict_SetItem(m, Jr, Js, ct)
	a = m.M
	if !(qH <= Jt) {
		x = qG
		y = aO
		z = aI
		A = 0
		B = aZ
		C = ct
		D = qH
		goto d
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < qJ {
		goto bZ
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = qK
	if qK != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
bZ:
	qL = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < qL {
		goto b0
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = qM
	if qM != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
b0:
	qN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < qN {
		goto b1
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = qO
	if qO != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
b1:
	qP = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < qP {
		goto b2
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = qQ
	if qQ != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
b2:
	Ju = m.G1
	Jv = *(*int32)(unsafe.Add(a, uint32(Ju)+uint32(_consts[106])))
	dJ = Fn2263(m, Jv)
	a = m.M
	if dJ == 0 {
		e = 385
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dJ
	qR = 385
	qS = 0
	an = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if an == 0 {
		aR = qR
		aS = dJ
		aT = qS
		aU = 0
		goto l
	}
	qT = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < qT {
		goto b3
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = qU
	if qU != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
b3:
	qV = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < qV {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = qV + 1
gO:
	aJ = Fn2259(m, an)
	a = m.M
	if aJ == 0 {
		aR = qR
		aS = an
		aT = qS
		aU = an
		goto l
	}
	qW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < qW {
		goto b4
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = qX
	if qX != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
b4:
	fb = 385
	a0 = Fn2260(m, aJ)
	a = m.M
	if a0 == 0 {
		i5 = fb
		i6 = aJ
		i7 = an
		goto M
	}
	h6 = 0
	qY = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[119])))
	Jw = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[20])))
	aP = Fn2255(m, a0, aJ, qZ, qZ, Jw, h6)
	a = m.M
	if aP == h6 {
		gp = fb
		gq = aJ
		gr = a0
		gs = h6
		gt = an
		goto G
	}
	if aJ == an {
		goto gP
	}
	q0 = 0
	Jx = m.G1
	Jy = m.Env.PyDict_SetItemString(m, aP, Jx+89309, an)
	a = m.M
	if Jy < q0 {
		gu = fb
		gv = aJ
		gw = a0
		gx = q0
		gy = an
		gz = aP
		goto F
	}
gP:
	q1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < q1 {
		goto b5
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = q2
	if q2 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
b5:
	h7 = 0
	fc = m.G1
	Jz = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[120])))
	JA = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[20])))
	JB = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[1])))
	JC = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[121])))
	dK = Fn2256(m, fc+737056, h7, Jz, JA, JB, JC)
	a = m.M
	if dK == h7 {
		y4 = h7
		goto aO
	}
	JD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dK
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h8
	JE = m.G1
	JF = *(*int32)(unsafe.Add(a, uint32(JE)+uint32(_consts[27])))
	cu = Fn2257(m, JF, b+52, -2147483647, h8)
	a = m.M
	q3 = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < q3 {
		goto b6
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = q4
	if q4 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
b6:
	if cu == 0 {
		y4 = h8
		goto aO
	}
	JG = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	JH = m.G9
	JI = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(JI)+uint32(_consts[122])))
	if JG != JH {
		goto gQ
	}
	JJ = m.Env.PyDict_SetItem(m, aP, q5, cu)
	a = m.M
	q6 = JJ
gR:
	q7 = 0
	if q7 <= q6 {
		goto gS
	}
	y6 = q7
	y7 = cu
	y8 = 0
	goto aN
gQ:
	JK = m.Env.PyObject_SetItem(m, aP, q5, cu)
	a = m.M
	q6 = JK
	goto gR
gS:
	q8 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < q8 {
		goto b7
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = q9
	if q9 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
b7:
	JL = m.G1
	JM = *(*int32)(unsafe.Add(a, uint32(JL)+uint32(_consts[119])))
	cv = Fn2258(m, a0, JM, aJ, aP)
	a = m.M
	if cv == 0 {
		i1 = fb
		i2 = aJ
		i3 = a0
		i4 = aP
		goto K
	}
	JN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cv)
	a = m.M
	ra = 0
	rb = m.G1
	JO = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[1])))
	JP = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[119])))
	JQ = m.Env.PyDict_SetItem(m, JO, JP, cv)
	a = m.M
	if JQ < ra {
		gu = fb
		gv = aJ
		gw = a0
		gx = ra
		gy = cv
		gz = aP
		goto F
	}
	rc = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < rc {
		goto b8
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = rd
	if rd != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
b8:
	re = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < re {
		goto b9
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = rf
	if rf != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
b9:
	rg = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < rg {
		goto ca
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = rh
	if rh != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ca:
	ri = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ri {
		goto cb
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = rj
	if rj != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
cb:
	JR = m.G1
	JS = *(*int32)(unsafe.Add(a, uint32(JR)+uint32(_consts[119])))
	dL = Fn2263(m, JS)
	a = m.M
	if dL == 0 {
		e = 395
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dL
	rk = 395
	h9 = 0
	ao = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ao == h9 {
		i5 = rk
		i6 = dL
		i7 = h9
		goto M
	}
	rl = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < rl {
		goto cc
	}
	rm = rl + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = rm
	if rm != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
cc:
	rn = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < rn {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = rn + 1
gT:
	aK = Fn2259(m, ao)
	a = m.M
	if aK == 0 {
		l = rk
		n = ao
		o = ao
		p = h9
		q = 0
		goto b
	}
	ro = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ro {
		goto cd
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = rp
	if rp != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cd:
	a1 = Fn2260(m, aK)
	a = m.M
	if a1 == 0 {
		i8 = 395
		i9 = ao
		ja = aK
		goto L
	}
	gf = 395
	ia = 0
	rq = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[123])))
	JT = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[20])))
	aQ = Fn2255(m, a1, aK, rr, rr, JT, ia)
	a = m.M
	if aQ == ia {
		iW = gf
		iX = a1
		iY = ao
		iZ = ia
		i0 = aK
		goto N
	}
	if aK == ao {
		goto gU
	}
	rs = 0
	JU = m.G1
	JV = m.Env.PyDict_SetItemString(m, aQ, JU+89309, ao)
	a = m.M
	if JV < rs {
		gu = gf
		gv = a1
		gw = ao
		gx = rs
		gy = aQ
		gz = aK
		goto F
	}
gU:
	rt = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < rt {
		goto ce
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ru
	if ru != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ce:
	JW = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	JX = m.G9
	rv = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[7])))
	rx = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[88])))
	if JW != JX {
		goto gV
	}
	JY = m.Env.PyDict_SetItem(m, aQ, rx, rw)
	a = m.M
	ry = JY
gW:
	ib = 0
	if ib <= ry {
		goto gX
	}
	l = 397
	n = a1
	o = ib
	p = aQ
	q = aK
	goto b
gV:
	JZ = m.Env.PyObject_SetItem(m, aQ, rx, rw)
	a = m.M
	ry = JZ
	goto gW
gX:
	J0 = m.G1
	J1 = *(*int32)(unsafe.Add(a, uint32(J0)+uint32(_consts[123])))
	cw = Fn2258(m, a1, J1, aK, aQ)
	a = m.M
	if cw == 0 {
		l = gf
		n = a1
		o = ib
		p = aQ
		q = aK
		goto b
	}
	J2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cw)
	a = m.M
	rz = 0
	rA = m.G1
	J3 = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[1])))
	J4 = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[123])))
	J5 = m.Env.PyDict_SetItem(m, J3, J4, cw)
	a = m.M
	if !(rz <= J5) {
		x = gf
		y = a1
		z = cw
		A = rz
		B = aQ
		C = aK
		D = 0
		goto d
	}
	rB = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < rB {
		goto cf
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = rC
	if rC != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
cf:
	rD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < rD {
		goto cg
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = rE
	if rE != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
cg:
	rF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < rF {
		goto ch
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = rG
	if rG != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ch:
	rH = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < rH {
		goto ci
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = rI
	if rI != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ci:
	ic = 0
	id = m.G1
	J6 = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[4])))
	rJ = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[124])))
	J7 = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[20])))
	i = Fn2255(m, ic, J6, rJ, rJ, J7, ic)
	a = m.M
	if i == 0 {
		e = 400
		f = 1
		goto a
	}
	ad = m.Env.PyList_New(m, int32(0))
	a = m.M
	if ad == 0 {
		yZ = 400
		y0 = i
		y1 = ic
		goto bv
	}
	J8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	J9 = m.G9
	rK = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[7])))
	rM = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[88])))
	if J8 != J9 {
		goto gY
	}
	Ka = m.Env.PyDict_SetItem(m, i, rM, rL)
	a = m.M
	rN = Ka
gZ:
	gg = 0
	if gg <= rN {
		goto g0
	}
	l = 402
	n = ad
	o = gg
	p = 0
	q = i
	goto b
gY:
	Kb = m.Env.PyObject_SetItem(m, i, rM, rL)
	a = m.M
	rN = Kb
	goto gZ
g0:
	gh = 404
	Kc = m.G1
	Kd = *(*int32)(unsafe.Add(a, uint32(Kc)+uint32(_consts[18])))
	bE = Fn2263(m, Kd)
	a = m.M
	if bE == 0 {
		i1 = gh
		i2 = ad
		i3 = gg
		i4 = i
		goto K
	}
	Ke = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(Ke)+uint32(_consts[125])))
	Kf = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	rP = *(*int32)(unsafe.Add(a, uint32(Kf)+72))
	if rP == 0 {
		goto g1
	}
	Kg = m.T0[rP].(func(*base.Module, int32, int32) int32)(m, bE, rO)
	a = m.M
	dM = Kg
g2:
	if dM != 0 {
		goto g3
	}
	rQ = 0
	x = gh
	y = ad
	z = gg
	A = rQ
	B = rQ
	C = i
	D = bE
	goto d
g1:
	Kh = m.Env.PyObject_GetAttr(m, bE, rO)
	a = m.M
	dM = Kh
	goto g2
g3:
	rR = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < rR {
		goto cj
	}
	rS = rR + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = rS
	if rS != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
cj:
	ie = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ie
	Ki = m.G1
	Kj = *(*int32)(unsafe.Add(a, uint32(Ki)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dM
	cx = Fn2257(m, Kj, b+52, -2147483647, ie)
	a = m.M
	rT = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < rT {
		goto ck
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = rU
	if rU != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
ck:
	if cx == 0 {
		bS = gh
		bT = ie
		goto p
	}
	Kk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Kl = m.G9
	Km = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(Km)+uint32(_consts[91])))
	if Kk != Kl {
		goto g4
	}
	Kn = m.Env.PyDict_SetItem(m, i, rV, cx)
	a = m.M
	rW = Kn
g5:
	rX = 0
	if rX <= rW {
		goto g6
	}
	rY = 0
	x = gh
	y = ad
	z = rY
	A = rX
	B = cx
	C = i
	D = rY
	goto d
g4:
	Ko = m.Env.PyObject_SetItem(m, i, rV, cx)
	a = m.M
	rW = Ko
	goto g5
g6:
	rZ = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < rZ {
		goto cl
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = r0
	if r0 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
cl:
	ig = 406
	r1 = 0
	fd = m.G1
	Kp = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[126])))
	Kq = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[20])))
	Kr = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[1])))
	Ks = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[127])))
	cy = Fn2256(m, fd+737072, 2, Kp, Kq, Kr, Ks)
	a = m.M
	if cy == 0 {
		iW = ig
		iX = ad
		iY = 0
		iZ = r1
		i0 = i
		goto N
	}
	Kt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cy)
	a = m.M
	cz = Fn2262(m, cy)
	a = m.M
	if cz == 0 {
		dZ = ig
		d0 = ad
		d1 = r1
		d2 = cy
		d3 = i
		goto u
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < r2 {
		goto cm
	}
	r3 = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = r3
	if r3 != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
cm:
	Ku = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Kv = m.G9
	Kw = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(Kw)+uint32(_consts[94])))
	if Ku != Kv {
		goto g7
	}
	Kx = m.Env.PyDict_SetItem(m, i, r4, cz)
	a = m.M
	r5 = Kx
g8:
	r6 = 0
	if r6 <= r5 {
		goto g9
	}
	r7 = 0
	x = ig
	y = ad
	z = r7
	A = cz
	B = r6
	C = i
	D = r7
	goto d
ha:
	N7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bK)
	a = m.M
	Fn2264(m, a2, bK)
	a = m.M
	u2 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < u2 {
		goto cn
	}
	u3 = u2 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = u3
	if u3 != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
cn:
	u4 = 0
	u5 = m.G1
	N8 = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[1])))
	N9 = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[128])))
	Oa = m.Env.PyDict_SetItem(m, N8, N9, bK)
	a = m.M
	if u4 <= Oa {
		goto hb
	}
	x = iF
	y = N
	z = bK
	A = az
	B = af
	C = u4
	D = 0
	goto d
u:
	u1 = 0
	x = dZ
	y = d0
	z = u1
	A = d1
	B = d2
	C = d3
	D = u1
	goto d
g7:
	Ky = m.Env.PyObject_SetItem(m, i, r4, cz)
	a = m.M
	r5 = Ky
	goto g8
g9:
	r8 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < r8 {
		goto co
	}
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = r9
	if r9 != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
co:
	sa = 418
	ih = 0
	fe = m.G1
	Kz = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[129])))
	KA = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[20])))
	KB = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[1])))
	KC = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[130])))
	bm = Fn2256(m, fe+737088, ih, Kz, KA, KB, KC)
	a = m.M
	if bm == ih {
		bS = sa
		bT = ih
		goto p
	}
	KD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bm)
	a = m.M
	KE = m.Env.PyList_Append(m, ad, bm)
	a = m.M
	KF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	KG = m.G9
	KH = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(KH)+uint32(_consts[69])))
	if KF != KG {
		goto hc
	}
	KI = m.Env.PyDict_SetItem(m, i, sb, bm)
	a = m.M
	sc = KI
hd:
	sd = 0
	if sc < sd {
		dZ = sa
		d0 = ad
		d1 = bm
		d2 = sd
		d3 = i
		goto u
	}
	se = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < se {
		goto cp
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = sf
	if sf != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
cp:
	ii = 424
	ij = 0
	ff = m.G1
	KK = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[131])))
	KL = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[20])))
	KM = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[1])))
	KN = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[132])))
	dN = Fn2256(m, ff+737104, ij, KK, KL, KM, KN)
	a = m.M
	if dN == ij {
		bS = ii
		bT = ij
		goto p
	}
	KO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dN
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ik
	KP = m.G1
	KQ = *(*int32)(unsafe.Add(a, uint32(KP)+uint32(_consts[27])))
	cA = Fn2257(m, KQ, b+52, -2147483647, ik)
	a = m.M
	sg = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < sg {
		goto cq
	}
	sh = sg + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = sh
	if sh != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
cq:
	if cA == 0 {
		bS = ii
		bT = ik
		goto p
	}
	KR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	KS = m.G9
	KT = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(KT)+uint32(_consts[133])))
	if KR != KS {
		goto he
	}
	KU = m.Env.PyDict_SetItem(m, i, si, cA)
	a = m.M
	sj = KU
hf:
	sk = 0
	if sj < sk {
		dZ = ii
		d0 = ad
		d1 = cA
		d2 = sk
		d3 = i
		goto u
	}
	sl = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < sl {
		goto cr
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = sm
	if sm != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
cr:
	il = 428
	im = 0
	fg = m.G1
	KW = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[134])))
	KX = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[20])))
	KY = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[1])))
	KZ = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[135])))
	dO = Fn2256(m, fg+737120, im, KW, KX, KY, KZ)
	a = m.M
	if dO == im {
		bS = il
		bT = im
		goto p
	}
	K0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dO
	in = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = in
	K1 = m.G1
	K2 = *(*int32)(unsafe.Add(a, uint32(K1)+uint32(_consts[27])))
	cB = Fn2257(m, K2, b+52, -2147483647, in)
	a = m.M
	sn = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < sn {
		goto cs
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = so
	if so != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
cs:
	if cB == 0 {
		bS = il
		bT = in
		goto p
	}
	K3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	K4 = m.G9
	K5 = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(K5)+uint32(_consts[136])))
	if K3 != K4 {
		goto hg
	}
	K6 = m.Env.PyDict_SetItem(m, i, sp, cB)
	a = m.M
	sq = K6
hh:
	sr = 0
	if sq < sr {
		dZ = il
		d0 = ad
		d1 = cB
		d2 = sr
		d3 = i
		goto u
	}
	ss = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < ss {
		goto ct
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = st
	if st != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
ct:
	io = 432
	ip = 0
	fh = m.G1
	K8 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[137])))
	K9 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[20])))
	La = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[1])))
	Lb = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[138])))
	dP = Fn2256(m, fh+737136, ip, K8, K9, La, Lb)
	a = m.M
	if dP == ip {
		bS = io
		bT = ip
		goto p
	}
	Lc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dP
	iq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iq
	Ld = m.G1
	Le = *(*int32)(unsafe.Add(a, uint32(Ld)+uint32(_consts[27])))
	cC = Fn2257(m, Le, b+52, -2147483647, iq)
	a = m.M
	su = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < su {
		goto cu
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = sv
	if sv != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
cu:
	if cC == 0 {
		bS = io
		bT = iq
		goto p
	}
	Lf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Lg = m.G9
	Lh = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(Lh)+uint32(_consts[139])))
	if Lf != Lg {
		goto hi
	}
	Li = m.Env.PyDict_SetItem(m, i, sw, cC)
	a = m.M
	sx = Li
hj:
	sy = 0
	if sx < sy {
		dZ = io
		d0 = ad
		d1 = cC
		d2 = sy
		d3 = i
		goto u
	}
	sz = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < sz {
		goto cv
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = sA
	if sA != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
cv:
	sB = m.G1
	Lk = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[4])))
	Ll = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[124])))
	Lm = m.G8
	bF = Fn2258(m, Lm, Ll, Lk, i)
	a = m.M
	if bF != 0 {
		goto hk
	}
	sC = 0
	l = 400
	n = ad
	o = sC
	p = sC
	q = i
	goto b
hc:
	KJ = m.Env.PyObject_SetItem(m, i, sb, bm)
	a = m.M
	sc = KJ
	goto hd
he:
	KV = m.Env.PyObject_SetItem(m, i, si, cA)
	a = m.M
	sj = KV
	goto hf
hg:
	K7 = m.Env.PyObject_SetItem(m, i, sp, cB)
	a = m.M
	sq = K7
	goto hh
hi:
	Lj = m.Env.PyObject_SetItem(m, i, sw, cC)
	a = m.M
	sx = Lj
	goto hj
hk:
	Ln = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bF)
	a = m.M
	Fn2264(m, ad, bF)
	a = m.M
	sD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < sD {
		goto cw
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = sE
	if sE != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cw:
	sF = 0
	sG = m.G1
	Lo = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[1])))
	Lp = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[124])))
	Lq = m.Env.PyDict_SetItem(m, Lo, Lp, bF)
	a = m.M
	if !(sF <= Lq) {
		cZ = 400
		c0 = bF
		c1 = i
		c2 = sF
		goto s
	}
	sH = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < sH {
		goto cx
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = sI
	if sI != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
cx:
	sJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < sJ {
		goto cy
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = sK
	if sK != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
cy:
	ir = 0
	is = m.G1
	Lr = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[4])))
	sL = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[140])))
	Ls = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[20])))
	F = Fn2255(m, ir, Lr, sL, sL, Ls, ir)
	a = m.M
	if F == 0 {
		e = 437
		f = 1
		goto a
	}
	sM = 437
	ay = m.Env.PyList_New(m, int32(0))
	a = m.M
	if ay == 0 {
		it = 0
		ev = sM
		ew = ir
		ex = it
		ey = F
		ez = it
		eA = it
		goto C
	}
	Lt = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Lu = m.G9
	sN = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[7])))
	sP = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[88])))
	if Lt != Lu {
		goto hl
	}
	Lv = m.Env.PyDict_SetItem(m, F, sP, sO)
	a = m.M
	sQ = Lv
hm:
	iu = 0
	if iu <= sQ {
		goto hn
	}
	cZ = 442
	c0 = ay
	c1 = F
	c2 = iu
	goto s
hl:
	Lw = m.Env.PyObject_SetItem(m, F, sP, sO)
	a = m.M
	sQ = Lw
	goto hm
hn:
	fi = m.G1
	Lx = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[141])))
	Ly = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[20])))
	Lz = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[1])))
	LA = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[142])))
	cD = Fn2256(m, fi+737152, 2, Lx, Ly, Lz, LA)
	a = m.M
	if cD == 0 {
		cZ = 444
		c0 = ay
		c1 = F
		c2 = iu
		goto s
	}
	LB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cD)
	a = m.M
	cE = Fn2262(m, cD)
	a = m.M
	if cE == 0 {
		iW = 444
		iX = cD
		iY = 0
		iZ = ay
		i0 = F
		goto N
	}
	sR = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < sR {
		goto cz
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = sS
	if sS != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
cz:
	LC = *(*int32)(unsafe.Add(a, uint32(F)+4))
	LD = m.G9
	LE = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(LE)+uint32(_consts[94])))
	if LC != LD {
		goto ho
	}
	LF = m.Env.PyDict_SetItem(m, F, sT, cE)
	a = m.M
	sU = LF
hp:
	sV = 0
	if sV <= sU {
		goto hq
	}
	aA = 444
	aB = cE
	aC = ay
	aD = sV
	aE = F
	aF = 0
	goto i
ho:
	LG = m.Env.PyObject_SetItem(m, F, sT, cE)
	a = m.M
	sU = LG
	goto hp
hq:
	sW = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < sW {
		goto cA
	}
	sX = sW + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = sX
	if sX != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
cA:
	sY = 0
	fj = m.G1
	LH = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[143])))
	LI = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[20])))
	LJ = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[1])))
	LK = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[144])))
	bn = Fn2256(m, fj+737168, sY, LH, LI, LJ, LK)
	a = m.M
	if bn == 0 {
		cZ = 457
		c0 = ay
		c1 = F
		c2 = sY
		goto s
	}
	LL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bn)
	a = m.M
	LM = m.Env.PyList_Append(m, ay, bn)
	a = m.M
	LN = *(*int32)(unsafe.Add(a, uint32(F)+4))
	LO = m.G9
	LP = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(LP)+uint32(_consts[69])))
	if LN != LO {
		goto hr
	}
	LQ = m.Env.PyDict_SetItem(m, F, sZ, bn)
	a = m.M
	s0 = LQ
hs:
	s1 = 0
	if s1 <= s0 {
		goto ht
	}
	aA = 457
	aB = bn
	aC = ay
	aD = s1
	aE = F
	aF = 0
	goto i
hr:
	LR = m.Env.PyObject_SetItem(m, F, sZ, bn)
	a = m.M
	s0 = LR
	goto hs
ht:
	s2 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < s2 {
		goto cB
	}
	s3 = s2 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = s3
	if s3 != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
cB:
	iv = 0
	fk = m.G1
	LS = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[145])))
	LT = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[20])))
	LU = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[1])))
	LV = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[146])))
	dQ = Fn2256(m, fk+737184, iv, LS, LT, LU, LV)
	a = m.M
	if dQ == iv {
		yX = iv
		goto bw
	}
	LW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dQ
	iw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iw
	LX = m.G1
	LY = *(*int32)(unsafe.Add(a, uint32(LX)+uint32(_consts[27])))
	cF = Fn2257(m, LY, b+52, -2147483647, iw)
	a = m.M
	s4 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < s4 {
		goto cC
	}
	s5 = s4 + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = s5
	if s5 != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
cC:
	if cF == 0 {
		yX = iw
		goto bw
	}
	LZ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	L0 = m.G9
	L3 = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(L3)+uint32(_consts[147])))
	if LZ != L0 {
		goto hu
	}
	L5 = m.Env.PyDict_SetItem(m, F, s6, cF)
	a = m.M
	s7 = L5
hv:
	s8 = 0
	if s8 <= s7 {
		goto hw
	}
	aA = 461
	aB = cF
	aC = ay
	aD = s8
	aE = F
	aF = 0
	goto i
hu:
	L7 = m.Env.PyObject_SetItem(m, F, s6, cF)
	a = m.M
	s7 = L7
	goto hv
hw:
	s9 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < s9 {
		goto cD
	}
	ta = s9 + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = ta
	if ta != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
cD:
	tb = m.G1
	Ma = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[4])))
	Mb = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[140])))
	Mc = m.G8
	bG = Fn2258(m, Mc, Mb, Ma, F)
	a = m.M
	if bG == 0 {
		cZ = sM
		c0 = ay
		c1 = F
		c2 = 0
		goto s
	}
	Md = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	Fn2264(m, ay, bG)
	a = m.M
	tc = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < tc {
		goto cE
	}
	td = tc + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = td
	if td != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
cE:
	te = 0
	tf = m.G1
	Me = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[1])))
	Mf = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[140])))
	Mg = m.Env.PyDict_SetItem(m, Me, Mf, bG)
	a = m.M
	if !(te <= Mg) {
		Y = 437
		Z = bG
		aa = te
		ab = F
		ac = 0
		goto f
	}
	tg = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < tg {
		goto cF
	}
	th = tg + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = th
	if th != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
cF:
	ti = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ti {
		goto cG
	}
	tj = ti + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = tj
	if tj != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
cG:
	Mh = m.G1
	Mi = *(*int32)(unsafe.Add(a, uint32(Mh)+uint32(_consts[140])))
	dR = Fn2263(m, Mi)
	a = m.M
	if dR == 0 {
		e = 466
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dR
	ap = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ap == 0 {
		yZ = 466
		y0 = dR
		y1 = 0
		goto bv
	}
	tk = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < tk {
		goto cH
	}
	tl = tk + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = tl
	if tl != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
cH:
	tm = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < tm {
		goto hx
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = tm + 1
hx:
	gi = 466
	w = Fn2259(m, ap)
	a = m.M
	if w == 0 {
		tn = 0
		Y = gi
		Z = ap
		aa = tn
		ab = ap
		ac = tn
		goto f
	}
	to = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < to {
		goto cI
	}
	tp = to + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = tp
	if tp != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
cI:
	I = Fn2260(m, w)
	a = m.M
	if I == 0 {
		aR = gi
		aS = ap
		aT = w
		aU = 0
		goto l
	}
	tq = 0
	tr = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[148])))
	Mj = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[20])))
	j = Fn2255(m, I, w, ts, ts, Mj, tq)
	a = m.M
	if j == 0 {
		a3 = gi
		a4 = tq
		a5 = ap
		a6 = w
		a7 = 0
		a8 = I
		goto m
	}
	if w == ap {
		goto hy
	}
	tt = 0
	Mk = m.G1
	Ml = m.Env.PyDict_SetItemString(m, j, Mk+89309, ap)
	a = m.M
	if Ml < tt {
		a3 = gi
		a4 = tt
		a5 = ap
		a6 = w
		a7 = j
		a8 = I
		goto m
	}
hy:
	tu = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < tu {
		goto cJ
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = tv
	if tv != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
cJ:
	tw = 0
	P = m.Env.PyList_New(m, tw)
	a = m.M
	if P == 0 {
		tx = 0
		ar = 466
		as = tx
		at = w
		au = j
		av = I
		aw = tx
		ax = tw
		goto j
	}
	ix = 468
	Mm = m.G1
	Mn = *(*int32)(unsafe.Add(a, uint32(Mm)+uint32(_consts[18])))
	bH = Fn2263(m, Mn)
	a = m.M
	if bH == 0 {
		c8 = ix
		c9 = P
		da = w
		db = j
		dc = I
		goto q
	}
	Mo = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(Mo)+uint32(_consts[149])))
	Mp = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	tz = *(*int32)(unsafe.Add(a, uint32(Mp)+72))
	if tz == 0 {
		goto hz
	}
	Mq = m.T0[tz].(func(*base.Module, int32, int32) int32)(m, bH, ty)
	a = m.M
	dS = Mq
hA:
	if dS == 0 {
		a3 = ix
		a4 = bH
		a5 = P
		a6 = w
		a7 = j
		a8 = I
		goto m
	}
	tA = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < tA {
		goto cK
	}
	tB = tA + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = tB
	if tB != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
cK:
	iy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iy
	Ms = m.G1
	Mt = *(*int32)(unsafe.Add(a, uint32(Ms)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dS
	cG = Fn2257(m, Mt, b+52, -2147483647, iy)
	a = m.M
	tC = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < tC {
		goto cL
	}
	tD = tC + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = tD
	if tD != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
cL:
	if cG == 0 {
		a3 = ix
		a4 = iy
		a5 = P
		a6 = w
		a7 = j
		a8 = I
		goto m
	}
	Mu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Mv = m.G9
	Mw = m.G1
	tE = *(*int32)(unsafe.Add(a, uint32(Mw)+uint32(_consts[91])))
	if Mu != Mv {
		goto hB
	}
	Mx = m.Env.PyDict_SetItem(m, j, tE, cG)
	a = m.M
	tF = Mx
hC:
	tG = 0
	if tG <= tF {
		goto hD
	}
	x = 468
	y = cG
	z = P
	A = w
	B = j
	C = I
	D = tG
	goto d
hz:
	Mr = m.Env.PyObject_GetAttr(m, bH, ty)
	a = m.M
	dS = Mr
	goto hA
hB:
	My = m.Env.PyObject_SetItem(m, j, tE, cG)
	a = m.M
	tF = My
	goto hC
hD:
	tH = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < tH {
		goto cM
	}
	tI = tH + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = tI
	if tI != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
cM:
	tJ = 0
	fl = m.G1
	Mz = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[150])))
	MA = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[20])))
	MB = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[1])))
	MC = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[151])))
	bo = Fn2256(m, fl+737200, tJ, Mz, MA, MB, MC)
	a = m.M
	if bo == 0 {
		aA = 470
		aB = P
		aC = w
		aD = j
		aE = I
		aF = tJ
		goto i
	}
	MD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bo)
	a = m.M
	ME = m.Env.PyList_Append(m, P, bo)
	a = m.M
	MF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	MG = m.G9
	MH = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(MH)+uint32(_consts[69])))
	if MF != MG {
		goto hE
	}
	MI = m.Env.PyDict_SetItem(m, j, tK, bo)
	a = m.M
	tL = MI
hF:
	tM = 0
	if tM <= tL {
		goto hG
	}
	x = 470
	y = bo
	z = P
	A = w
	B = j
	C = I
	D = tM
	goto d
hE:
	MJ = m.Env.PyObject_SetItem(m, j, tK, bo)
	a = m.M
	tL = MJ
	goto hF
hG:
	tN = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < tN {
		goto cN
	}
	tO = tN + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = tO
	if tO != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
cN:
	tP = 475
	iz = 0
	fm = m.G1
	MK = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[152])))
	ML = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[20])))
	MM = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[1])))
	MN = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[153])))
	dT = Fn2256(m, fm+737216, iz, MK, ML, MM, MN)
	a = m.M
	if dT == iz {
		a3 = tP
		a4 = iz
		a5 = P
		a6 = w
		a7 = j
		a8 = I
		goto m
	}
	MO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dT
	iA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iA
	MP = m.G1
	MQ = *(*int32)(unsafe.Add(a, uint32(MP)+uint32(_consts[27])))
	cH = Fn2257(m, MQ, b+52, -2147483647, iA)
	a = m.M
	tQ = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < tQ {
		goto cO
	}
	tR = tQ + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = tR
	if tR != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
cO:
	if cH == 0 {
		a3 = tP
		a4 = iA
		a5 = P
		a6 = w
		a7 = j
		a8 = I
		goto m
	}
	MR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	MS = m.G9
	MT = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(MT)+uint32(_consts[154])))
	if MR != MS {
		goto hH
	}
	MU = m.Env.PyDict_SetItem(m, j, tS, cH)
	a = m.M
	tT = MU
hI:
	tU = 0
	if tU <= tT {
		goto hJ
	}
	x = 475
	y = cH
	z = P
	A = w
	B = j
	C = I
	D = tU
	goto d
hH:
	MV = m.Env.PyObject_SetItem(m, j, tS, cH)
	a = m.M
	tT = MV
	goto hI
hJ:
	tV = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < tV {
		goto cP
	}
	tW = tV + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = tW
	if tW != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
cP:
	tX = 479
	iB = 0
	fn = m.G1
	MW = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[155])))
	MX = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[20])))
	MY = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[1])))
	MZ = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[156])))
	dU = Fn2256(m, fn+737232, iB, MW, MX, MY, MZ)
	a = m.M
	if dU == iB {
		a3 = tX
		a4 = iB
		a5 = P
		a6 = w
		a7 = j
		a8 = I
		goto m
	}
	M0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dU
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iC
	M1 = m.G1
	M2 = *(*int32)(unsafe.Add(a, uint32(M1)+uint32(_consts[27])))
	cI = Fn2257(m, M2, b+52, -2147483647, iC)
	a = m.M
	tY = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < tY {
		goto cQ
	}
	tZ = tY + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = tZ
	if tZ != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
cQ:
	if cI == 0 {
		a3 = tX
		a4 = iC
		a5 = P
		a6 = w
		a7 = j
		a8 = I
		goto m
	}
	M3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	M4 = m.G9
	M5 = m.G1
	t0 = *(*int32)(unsafe.Add(a, uint32(M5)+uint32(_consts[157])))
	if M3 != M4 {
		goto hK
	}
	M6 = m.Env.PyDict_SetItem(m, j, t0, cI)
	a = m.M
	t1 = M6
hL:
	t2 = 0
	if t2 <= t1 {
		goto hM
	}
	x = 479
	y = cI
	z = P
	A = w
	B = j
	C = I
	D = t2
	goto d
hK:
	M7 = m.Env.PyObject_SetItem(m, j, t0, cI)
	a = m.M
	t1 = M7
	goto hL
hM:
	t3 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < t3 {
		goto cR
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = t4
	if t4 != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
cR:
	t5 = 483
	iD = 0
	fo = m.G1
	M8 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[158])))
	M9 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[20])))
	Na = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[1])))
	Nb = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[159])))
	dV = Fn2256(m, fo+737248, iD, M8, M9, Na, Nb)
	a = m.M
	if dV == iD {
		a3 = t5
		a4 = iD
		a5 = P
		a6 = w
		a7 = j
		a8 = I
		goto m
	}
	Nc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dV
	iE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iE
	Nd = m.G1
	Ne = *(*int32)(unsafe.Add(a, uint32(Nd)+uint32(_consts[27])))
	cJ = Fn2257(m, Ne, b+52, -2147483647, iE)
	a = m.M
	t6 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < t6 {
		goto cS
	}
	t7 = t6 + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = t7
	if t7 != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
cS:
	if cJ == 0 {
		a3 = t5
		a4 = iE
		a5 = P
		a6 = w
		a7 = j
		a8 = I
		goto m
	}
	Nf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Ng = m.G9
	Nh = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(Nh)+uint32(_consts[160])))
	if Nf != Ng {
		goto hN
	}
	Ni = m.Env.PyDict_SetItem(m, j, t8, cJ)
	a = m.M
	t9 = Ni
hO:
	ua = 0
	if ua <= t9 {
		goto hP
	}
	x = 483
	y = cJ
	z = P
	A = w
	B = j
	C = I
	D = ua
	goto d
hN:
	Nj = m.Env.PyObject_SetItem(m, j, t8, cJ)
	a = m.M
	t9 = Nj
	goto hO
hP:
	ub = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < ub {
		goto cT
	}
	uc = ub + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = uc
	if uc != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
cT:
	Nk = m.G1
	Nl = *(*int32)(unsafe.Add(a, uint32(Nk)+uint32(_consts[148])))
	bI = Fn2258(m, I, Nl, w, j)
	a = m.M
	if bI == 0 {
		aA = 466
		aB = P
		aC = w
		aD = j
		aE = I
		aF = 0
		goto i
	}
	Nm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bI)
	a = m.M
	Fn2264(m, P, bI)
	a = m.M
	ud = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ud {
		goto cU
	}
	ue = ud + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ue
	if ue != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
cU:
	uf = 0
	ug = m.G1
	Nn = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[1])))
	No = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[148])))
	Np = m.Env.PyDict_SetItem(m, Nn, No, bI)
	a = m.M
	if !(uf <= Np) {
		x = 466
		y = bI
		z = uf
		A = w
		B = j
		C = I
		D = 0
		goto d
	}
	uh = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < uh {
		goto cV
	}
	ui = uh + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = ui
	if ui != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
cV:
	uj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < uj {
		goto cW
	}
	uk = uj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = uk
	if uk != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
cW:
	ul = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ul {
		goto cX
	}
	um = ul + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = um
	if um != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
cX:
	un = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < un {
		goto cY
	}
	uo = un + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = uo
	if uo != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
cY:
	Nq = m.G1
	Nr = *(*int32)(unsafe.Add(a, uint32(Nq)+uint32(_consts[140])))
	dW = Fn2263(m, Nr)
	a = m.M
	if dW == 0 {
		e = 488
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dW
	aq = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aq == 0 {
		up = 0
		gE = 488
		gF = up
		gG = dW
		gH = up
		goto Z
	}
	uq = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < uq {
		goto cZ
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = ur
	if ur != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
cZ:
	us = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < us {
		goto hQ
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = us + 1
hQ:
	af = Fn2259(m, aq)
	a = m.M
	if af == 0 {
		cZ = 488
		c0 = aq
		c1 = aq
		c2 = 0
		goto s
	}
	ut = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ut {
		goto c0
	}
	uu = ut + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = uu
	if uu != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
c0:
	uv = 488
	az = Fn2260(m, af)
	a = m.M
	if az == 0 {
		zd = uv
		ze = af
		zf = aq
		zg = 0
		goto aM
	}
	uw = 0
	ux = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[128])))
	Ns = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[20])))
	N = Fn2255(m, az, af, uy, uy, Ns, uw)
	a = m.M
	if N == 0 {
		uz = 0
		ar = uv
		as = uw
		at = az
		au = af
		av = aq
		aw = uz
		ax = uz
		goto j
	}
	if af == aq {
		goto hR
	}
	uA = 0
	Nt = m.G1
	Nu = m.Env.PyDict_SetItemString(m, N, Nt+89309, aq)
	a = m.M
	if !(uA <= Nu) {
		x = 488
		y = N
		z = uA
		A = az
		B = af
		C = aq
		D = 0
		goto d
	}
hR:
	uB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < uB {
		goto c1
	}
	uC = uB + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = uC
	if uC != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
c1:
	iF = 488
	a2 = m.Env.PyList_New(m, int32(0))
	a = m.M
	if a2 == 0 {
		gp = iF
		gq = N
		gr = 0
		gs = az
		gt = af
		goto G
	}
	Nv = m.G1
	Nw = *(*int32)(unsafe.Add(a, uint32(Nv)+uint32(_consts[18])))
	bJ = Fn2263(m, Nw)
	a = m.M
	if bJ == 0 {
		goto by
	}
	Nx = m.G1
	uD = *(*int32)(unsafe.Add(a, uint32(Nx)+uint32(_consts[161])))
	Ny = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	uE = *(*int32)(unsafe.Add(a, uint32(Ny)+72))
	if uE == 0 {
		goto hS
	}
	Nz = m.T0[uE].(func(*base.Module, int32, int32) int32)(m, bJ, uD)
	a = m.M
	dX = Nz
hT:
	if dX != 0 {
		goto hU
	}
	uF = 0
	dd = 490
	bU = N
	de = uF
	df = az
	dg = af
	dh = a2
	di = uF
	dj = bJ
	goto t
hS:
	NA = m.Env.PyObject_GetAttr(m, bJ, uD)
	a = m.M
	dX = NA
	goto hT
hU:
	uG = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < uG {
		goto c2
	}
	uH = uG + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = uH
	if uH != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
c2:
	uI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uI
	NB = m.G1
	NC = *(*int32)(unsafe.Add(a, uint32(NB)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dX
	cK = Fn2257(m, NC, b+52, -2147483647, uI)
	a = m.M
	uJ = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < uJ {
		goto c3
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = uK
	if uK != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
c3:
	if cK == 0 {
		goto by
	}
	ND = *(*int32)(unsafe.Add(a, uint32(N)+4))
	NE = m.G9
	NF = m.G1
	uL = *(*int32)(unsafe.Add(a, uint32(NF)+uint32(_consts[91])))
	if ND != NE {
		goto hV
	}
	NG = m.Env.PyDict_SetItem(m, N, uL, cK)
	a = m.M
	uM = NG
hW:
	if 0 <= uM {
		goto hX
	}
	yU = cK
	goto bx
hV:
	NH = m.Env.PyObject_SetItem(m, N, uL, cK)
	a = m.M
	uM = NH
	goto hW
hX:
	uN = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < uN {
		goto c4
	}
	uO = uN + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = uO
	if uO != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
c4:
	fp = m.G1
	NI = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[162])))
	NJ = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[20])))
	NK = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[1])))
	NL = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[163])))
	bp = Fn2256(m, fp+737264, 0, NI, NJ, NK, NL)
	a = m.M
	if bp == 0 {
		yS = 0
		goto bz
	}
	NM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bp)
	a = m.M
	NN = m.Env.PyList_Append(m, a2, bp)
	a = m.M
	NO = *(*int32)(unsafe.Add(a, uint32(N)+4))
	NP = m.G9
	NQ = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(NQ)+uint32(_consts[69])))
	if NO != NP {
		goto hY
	}
	NR = m.Env.PyDict_SetItem(m, N, uP, bp)
	a = m.M
	uQ = NR
hZ:
	if 0 <= uQ {
		goto h0
	}
	yS = bp
	goto bz
hY:
	NS = m.Env.PyObject_SetItem(m, N, uP, bp)
	a = m.M
	uQ = NS
	goto hZ
h0:
	uR = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < uR {
		goto c5
	}
	uS = uR + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = uS
	if uS != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
c5:
	fq = m.G1
	uT = 0
	NT = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[164])))
	NU = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[20])))
	NV = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[1])))
	NW = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[165])))
	dY = Fn2256(m, fq+737280, uT, NT, NU, NV, NW)
	a = m.M
	if dY == uT {
		goto bB
	}
	NX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dY
	uU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uU
	NY = m.G1
	NZ = *(*int32)(unsafe.Add(a, uint32(NY)+uint32(_consts[27])))
	cL = Fn2257(m, NZ, b+52, -2147483647, uU)
	a = m.M
	uV = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < uV {
		goto c6
	}
	uW = uV + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = uW
	if uW != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
c6:
	if cL == 0 {
		goto bB
	}
	N0 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	N1 = m.G9
	N2 = m.G1
	uX = *(*int32)(unsafe.Add(a, uint32(N2)+uint32(_consts[166])))
	if N0 != N1 {
		goto h1
	}
	N3 = m.Env.PyDict_SetItem(m, N, uX, cL)
	a = m.M
	uY = N3
h2:
	if 0 <= uY {
		goto h3
	}
	yQ = cL
	goto bA
h1:
	N4 = m.Env.PyObject_SetItem(m, N, uX, cL)
	a = m.M
	uY = N4
	goto h2
h3:
	uZ = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < uZ {
		goto c7
	}
	u0 = uZ + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = u0
	if u0 != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
c7:
	N5 = m.G1
	N6 = *(*int32)(unsafe.Add(a, uint32(N5)+uint32(_consts[128])))
	bK = Fn2258(m, az, N6, af, N)
	a = m.M
	if bK != 0 {
		goto ha
	}
	dZ = iF
	d0 = N
	d1 = az
	d2 = af
	d3 = a2
	goto u
hb:
	u6 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < u6 {
		goto c8
	}
	u7 = u6 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = u7
	if u7 != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
c8:
	u8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < u8 {
		goto c9
	}
	u9 = u8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = u9
	if u9 != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
c9:
	va = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < va {
		goto da
	}
	vb = va + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = vb
	if vb != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
da:
	vc = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < vc {
		goto db
	}
	vd = vc + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = vd
	if vd != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
db:
	iG = 0
	iH = m.G1
	Ob = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[4])))
	ve = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[167])))
	Oc = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[20])))
	r = Fn2255(m, iG, Ob, ve, ve, Oc, iG)
	a = m.M
	if r == 0 {
		e = 502
		f = 1
		goto a
	}
	iI = 502
	vf = 0
	ae = m.Env.PyList_New(m, vf)
	a = m.M
	if ae == vf {
		ag = iI
		ah = iG
		ai = r
		goto h
	}
	Od = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Oe = m.G9
	vg = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[7])))
	vi = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[88])))
	if Od != Oe {
		goto h4
	}
	Of = m.Env.PyDict_SetItem(m, r, vi, vh)
	a = m.M
	vj = Of
h5:
	gj = 0
	if gj <= vj {
		goto h6
	}
	fB = 504
	fC = ae
	fD = r
	fE = gj
	goto x
h4:
	Og = m.Env.PyObject_SetItem(m, r, vi, vh)
	a = m.M
	vj = Og
	goto h5
h6:
	Oh = m.G1
	Oi = *(*int32)(unsafe.Add(a, uint32(Oh)+uint32(_consts[18])))
	bL = Fn2263(m, Oi)
	a = m.M
	if bL == 0 {
		fB = 506
		fC = ae
		fD = r
		fE = gj
		goto x
	}
	Oj = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(Oj)+uint32(_consts[168])))
	Ok = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	vl = *(*int32)(unsafe.Add(a, uint32(Ok)+72))
	if vl == 0 {
		goto h7
	}
	Ol = m.T0[vl].(func(*base.Module, int32, int32) int32)(m, bL, vk)
	a = m.M
	d4 = Ol
h8:
	if d4 != 0 {
		goto h9
	}
	vm = 0
	ar = 506
	as = vm
	at = ae
	au = r
	av = bL
	aw = vm
	ax = gj
	goto j
h7:
	Om = m.Env.PyObject_GetAttr(m, bL, vk)
	a = m.M
	d4 = Om
	goto h8
h9:
	vn = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < vn {
		goto dc
	}
	vo = vn + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = vo
	if vo != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
dc:
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iJ
	On = m.G1
	Oo = *(*int32)(unsafe.Add(a, uint32(On)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d4
	cM = Fn2257(m, Oo, b+52, -2147483647, iJ)
	a = m.M
	vp = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < vp {
		goto dd
	}
	vq = vp + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = vq
	if vq != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
dd:
	if cM == 0 {
		c3 = 506
		c4 = iJ
		c5 = ae
		c6 = r
		c7 = 0
		goto r
	}
	Op = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Oq = m.G9
	Or = m.G1
	vr = *(*int32)(unsafe.Add(a, uint32(Or)+uint32(_consts[91])))
	if Op != Oq {
		goto ia
	}
	Os = m.Env.PyDict_SetItem(m, r, vr, cM)
	a = m.M
	vs = Os
ib:
	vt = 0
	if vt <= vs {
		goto ic
	}
	gp = 506
	gq = cM
	gr = vt
	gs = ae
	gt = r
	goto G
ia:
	Ot = m.Env.PyObject_SetItem(m, r, vr, cM)
	a = m.M
	vs = Ot
	goto ib
ic:
	vu = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < vu {
		goto de
	}
	vv = vu + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = vv
	if vv != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
de:
	fr = m.G1
	Ou = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[169])))
	Ov = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[20])))
	Ow = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[1])))
	Ox = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[170])))
	cN = Fn2256(m, fr+737296, 2, Ou, Ov, Ow, Ox)
	a = m.M
	if cN == 0 {
		fB = 508
		fC = ae
		fD = r
		fE = 0
		goto x
	}
	Oy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cN)
	a = m.M
	cO = Fn2262(m, cN)
	a = m.M
	if cO == 0 {
		gp = 508
		gq = cN
		gr = 0
		gs = ae
		gt = r
		goto G
	}
	vw = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < vw {
		goto df
	}
	vx = vw + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = vx
	if vx != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
df:
	Oz = *(*int32)(unsafe.Add(a, uint32(r)+4))
	OA = m.G9
	OB = m.G1
	vy = *(*int32)(unsafe.Add(a, uint32(OB)+uint32(_consts[94])))
	if Oz != OA {
		goto id
	}
	OC = m.Env.PyDict_SetItem(m, r, vy, cO)
	a = m.M
	vz = OC
ie:
	vA = 0
	if vA <= vz {
		goto ig
	}
	vB = 0
	ar = 508
	as = vB
	at = ae
	au = r
	av = vB
	aw = cO
	ax = vA
	goto j
id:
	OD = m.Env.PyObject_SetItem(m, r, vy, cO)
	a = m.M
	vz = OD
	goto ie
ig:
	vC = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < vC {
		goto dg
	}
	vD = vC + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = vD
	if vD != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
dg:
	vE = 0
	fs = m.G1
	OE = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[171])))
	OF = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[20])))
	OG = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[1])))
	OH = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[172])))
	bq = Fn2256(m, fs+737312, vE, OE, OF, OG, OH)
	a = m.M
	if bq == 0 {
		c3 = 514
		c4 = vE
		c5 = ae
		c6 = r
		c7 = 0
		goto r
	}
	OI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bq)
	a = m.M
	OJ = m.Env.PyList_Append(m, ae, bq)
	a = m.M
	OK = *(*int32)(unsafe.Add(a, uint32(r)+4))
	OL = m.G9
	OM = m.G1
	vF = *(*int32)(unsafe.Add(a, uint32(OM)+uint32(_consts[69])))
	if OK != OL {
		goto ih
	}
	ON = m.Env.PyDict_SetItem(m, r, vF, bq)
	a = m.M
	vG = ON
ii:
	vH = 0
	if vH <= vG {
		goto ij
	}
	vI = 0
	ar = 514
	as = vH
	at = ae
	au = r
	av = vI
	aw = bq
	ax = vI
	goto j
ih:
	OO = m.Env.PyObject_SetItem(m, r, vF, bq)
	a = m.M
	vG = OO
	goto ii
ij:
	vJ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < vJ {
		goto dh
	}
	vK = vJ + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = vK
	if vK != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
dh:
	iK = 0
	ft = m.G1
	OP = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[173])))
	OQ = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[20])))
	OR = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[1])))
	OS = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[174])))
	d5 = Fn2256(m, ft+737328, iK, OP, OQ, OR, OS)
	a = m.M
	if d5 == iK {
		yP = iK
		goto bC
	}
	OT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d5
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iL
	OU = m.G1
	OV = *(*int32)(unsafe.Add(a, uint32(OU)+uint32(_consts[27])))
	cP = Fn2257(m, OV, b+52, -2147483647, iL)
	a = m.M
	vL = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < vL {
		goto di
	}
	vM = vL + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = vM
	if vM != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
di:
	if cP == 0 {
		yP = iL
		goto bC
	}
	OW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	OX = m.G9
	OY = m.G1
	vN = *(*int32)(unsafe.Add(a, uint32(OY)+uint32(_consts[175])))
	if OW != OX {
		goto ik
	}
	OZ = m.Env.PyDict_SetItem(m, r, vN, cP)
	a = m.M
	vO = OZ
il:
	vP = 0
	if vP <= vO {
		goto im
	}
	vQ = 0
	ar = 518
	as = vP
	at = ae
	au = r
	av = vQ
	aw = cP
	ax = vQ
	goto j
ik:
	O0 = m.Env.PyObject_SetItem(m, r, vN, cP)
	a = m.M
	vO = O0
	goto il
im:
	vR = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < vR {
		goto dj
	}
	vS = vR + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = vS
	if vS != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
dj:
	vT = m.G1
	O1 = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[4])))
	O2 = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[167])))
	O3 = m.G8
	bM = Fn2258(m, O3, O2, O1, r)
	a = m.M
	if bM == 0 {
		fB = iI
		fC = ae
		fD = r
		fE = 0
		goto x
	}
	O4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bM)
	a = m.M
	Fn2264(m, ae, bM)
	a = m.M
	vU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < vU {
		goto dk
	}
	vV = vU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = vV
	if vV != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
dk:
	vW = 0
	vX = m.G1
	O5 = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[1])))
	O6 = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[167])))
	O7 = m.Env.PyDict_SetItem(m, O5, O6, bM)
	a = m.M
	if !(vW <= O7) {
		iM = 0
		ar = iI
		as = vW
		at = iM
		au = r
		av = iM
		aw = bM
		ax = iM
		goto j
	}
	vY = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < vY {
		goto dl
	}
	vZ = vY + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = vZ
	if vZ != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
dl:
	v0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < v0 {
		goto dm
	}
	v1 = v0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = v1
	if v1 != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
dm:
	v2 = 0
	iN = m.G1
	O8 = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[4])))
	v3 = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[176])))
	O9 = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[20])))
	K = Fn2255(m, v2, O8, v3, v3, O9, v2)
	a = m.M
	if K == 0 {
		e = 523
		f = 1
		goto a
	}
	Pa = *(*int32)(unsafe.Add(a, uint32(K)+4))
	Pb = m.G9
	v4 = m.G1
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[7])))
	v6 = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[88])))
	if Pa != Pb {
		goto in
	}
	Pc = m.Env.PyDict_SetItem(m, K, v6, v5)
	a = m.M
	v7 = Pc
io:
	iO = 0
	if iO <= v7 {
		goto ip
	}
	s = 525
	t = K
	u = iO
	goto c
in:
	Pd = m.Env.PyObject_SetItem(m, K, v6, v5)
	a = m.M
	v7 = Pd
	goto io
ip:
	Pe = m.G1
	Pf = *(*int32)(unsafe.Add(a, uint32(Pe)+uint32(_consts[18])))
	bN = Fn2263(m, Pf)
	a = m.M
	if bN == 0 {
		s = 526
		t = K
		u = iO
		goto c
	}
	Pg = m.G1
	v8 = *(*int32)(unsafe.Add(a, uint32(Pg)+uint32(_consts[177])))
	Ph = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	v9 = *(*int32)(unsafe.Add(a, uint32(Ph)+72))
	if v9 == 0 {
		goto iq
	}
	Pi = m.T0[v9].(func(*base.Module, int32, int32) int32)(m, bN, v8)
	a = m.M
	d6 = Pi
ir:
	if d6 != 0 {
		goto is
	}
	fF = 526
	fG = bN
	fH = K
	goto w
iq:
	Pj = m.Env.PyObject_GetAttr(m, bN, v8)
	a = m.M
	d6 = Pj
	goto ir
is:
	wa = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < wa {
		goto dn
	}
	wb = wa + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = wb
	if wb != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
dn:
	iP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iP
	Pk = m.G1
	Pl = *(*int32)(unsafe.Add(a, uint32(Pk)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d6
	cQ = Fn2257(m, Pl, b+52, -2147483647, iP)
	a = m.M
	wc = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < wc {
		goto do
	}
	wd = wc + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = wd
	if wd != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
do:
	we = 526
	if cQ == 0 {
		ag = we
		ah = iP
		ai = K
		goto h
	}
	Pm = *(*int32)(unsafe.Add(a, uint32(K)+4))
	Pn = m.G9
	Po = m.G1
	wf = *(*int32)(unsafe.Add(a, uint32(Po)+uint32(_consts[91])))
	if Pm != Pn {
		goto it
	}
	Pp = m.Env.PyDict_SetItem(m, K, wf, cQ)
	a = m.M
	wg = Pp
iu:
	wh = 0
	if wh <= wg {
		goto iv
	}
	iQ = 0
	ar = we
	as = wh
	at = iQ
	au = K
	av = iQ
	aw = cQ
	ax = iQ
	goto j
it:
	Pq = m.Env.PyObject_SetItem(m, K, wf, cQ)
	a = m.M
	wg = Pq
	goto iu
iv:
	wi = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < wi {
		goto dp
	}
	wj = wi + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = wj
	if wj != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
dp:
	iR = 0
	wk = 528
	fu = m.G1
	Pr = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[178])))
	Ps = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[20])))
	Pt = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[1])))
	Pu = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[179])))
	cR = Fn2256(m, fu+737344, 2, Pr, Ps, Pt, Pu)
	a = m.M
	if cR == iR {
		ag = wk
		ah = iR
		ai = K
		goto h
	}
	Pv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cR)
	a = m.M
	cS = Fn2262(m, cR)
	a = m.M
	if cS == 0 {
		iS = 0
		ar = wk
		as = iR
		at = iS
		au = K
		av = iS
		aw = cR
		ax = iS
		goto j
	}
	wl = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < wl {
		goto dq
	}
	wm = wl + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = wm
	if wm != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
dq:
	Pw = *(*int32)(unsafe.Add(a, uint32(K)+4))
	Px = m.G9
	Py = m.G1
	wn = *(*int32)(unsafe.Add(a, uint32(Py)+uint32(_consts[94])))
	if Pw != Px {
		goto iw
	}
	Pz = m.Env.PyDict_SetItem(m, K, wn, cS)
	a = m.M
	wo = Pz
ix:
	wp = 0
	if wp <= wo {
		goto iy
	}
	l = 528
	n = cS
	o = wp
	p = K
	q = 0
	goto b
iw:
	PA = m.Env.PyObject_SetItem(m, K, wn, cS)
	a = m.M
	wo = PA
	goto ix
iy:
	wq = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < wq {
		goto dr
	}
	wr = wq + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = wr
	if wr != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
dr:
	ws = m.G1
	PB = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[4])))
	PC = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[176])))
	PD = m.G8
	cT = Fn2258(m, PD, PC, PB, K)
	a = m.M
	if cT == 0 {
		s = 523
		t = K
		u = 0
		goto c
	}
	PE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cT)
	a = m.M
	wt = 0
	wu = m.G1
	PF = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[1])))
	PG = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[176])))
	PH = m.Env.PyDict_SetItem(m, PF, PG, cT)
	a = m.M
	if !(wt <= PH) {
		l = 523
		n = cT
		o = wt
		p = K
		q = 0
		goto b
	}
	wv = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < wv {
		goto ds
	}
	ww = wv + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = ww
	if ww != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
ds:
	wx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < wx {
		goto dt
	}
	wy = wx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = wy
	if wy != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
dt:
	wz = 0
	iT = m.G1
	PI = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[4])))
	wA = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[180])))
	PJ = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[20])))
	L = Fn2255(m, wz, PI, wA, wA, PJ, wz)
	a = m.M
	if L == 0 {
		e = 535
		f = 1
		goto a
	}
	PK = *(*int32)(unsafe.Add(a, uint32(L)+4))
	PL = m.G9
	wB = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[7])))
	wD = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[88])))
	if PK != PL {
		goto iz
	}
	PM = m.Env.PyDict_SetItem(m, L, wD, wC)
	a = m.M
	wE = PM
iA:
	gk = 0
	if gk <= wE {
		goto iB
	}
	s = 537
	t = L
	u = gk
	goto c
iz:
	PN = m.Env.PyObject_SetItem(m, L, wD, wC)
	a = m.M
	wE = PN
	goto iA
iB:
	iU = 538
	PO = m.G1
	PP = *(*int32)(unsafe.Add(a, uint32(PO)+uint32(_consts[18])))
	bO = Fn2263(m, PP)
	a = m.M
	if bO == 0 {
		s = iU
		t = L
		u = gk
		goto c
	}
	PQ = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(PQ)+uint32(_consts[181])))
	PR = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	wG = *(*int32)(unsafe.Add(a, uint32(PR)+72))
	if wG == 0 {
		goto iC
	}
	PS = m.T0[wG].(func(*base.Module, int32, int32) int32)(m, bO, wF)
	a = m.M
	d7 = PS
iD:
	if d7 != 0 {
		goto iE
	}
	c3 = iU
	c4 = 0
	c5 = bO
	c6 = L
	c7 = gk
	goto r
iC:
	PT = m.Env.PyObject_GetAttr(m, bO, wF)
	a = m.M
	d7 = PT
	goto iD
iE:
	wH = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < wH {
		goto du
	}
	wI = wH + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = wI
	if wI != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
du:
	iV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iV
	PU = m.G1
	PV = *(*int32)(unsafe.Add(a, uint32(PU)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d7
	cU = Fn2257(m, PV, b+52, -2147483647, iV)
	a = m.M
	wJ = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < wJ {
		goto dv
	}
	wK = wJ + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = wK
	if wK != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
dv:
	if cU == 0 {
		ag = iU
		ah = iV
		ai = L
		goto h
	}
	PW = *(*int32)(unsafe.Add(a, uint32(L)+4))
	PX = m.G9
	PY = m.G1
	wL = *(*int32)(unsafe.Add(a, uint32(PY)+uint32(_consts[91])))
	if PW != PX {
		goto iF
	}
	PZ = m.Env.PyDict_SetItem(m, L, wL, cU)
	a = m.M
	wM = PZ
iG:
	wN = 0
	if wN <= wM {
		goto iH
	}
	l = 538
	n = cU
	o = wN
	p = L
	q = 0
	goto b
iF:
	P0 = m.Env.PyObject_SetItem(m, L, wL, cU)
	a = m.M
	wM = P0
	goto iG
iH:
	wO = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < wO {
		goto dw
	}
	wP = wO + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = wP
	if wP != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
dw:
	fv = m.G1
	P1 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[182])))
	P2 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[20])))
	P3 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[1])))
	P4 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[183])))
	cV = Fn2256(m, fv+737360, 2, P1, P2, P3, P4)
	a = m.M
	if cV == 0 {
		s = 540
		t = L
		u = 0
		goto c
	}
	P5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cV)
	a = m.M
	cW = Fn2262(m, cV)
	a = m.M
	if cW == 0 {
		i5 = 540
		i6 = cV
		i7 = L
		goto M
	}
	wQ = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < wQ {
		goto dx
	}
	wR = wQ + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = wR
	if wR != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
dx:
	P6 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	P7 = m.G9
	P8 = m.G1
	wS = *(*int32)(unsafe.Add(a, uint32(P8)+uint32(_consts[94])))
	if P6 != P7 {
		goto iI
	}
	P9 = m.Env.PyDict_SetItem(m, L, wS, cW)
	a = m.M
	wT = P9
iJ:
	wU = 0
	if wU <= wT {
		goto iK
	}
	Y = 540
	Z = cW
	aa = L
	ab = wU
	ac = 0
	goto f
iI:
	Qa = m.Env.PyObject_SetItem(m, L, wS, cW)
	a = m.M
	wT = Qa
	goto iJ
iK:
	wV = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < wV {
		goto dy
	}
	wW = wV + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = wW
	if wW != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
dy:
	wX = m.G1
	Qb = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[4])))
	Qc = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[180])))
	Qd = m.G8
	cX = Fn2258(m, Qd, Qc, Qb, L)
	a = m.M
	if cX == 0 {
		s = 535
		t = L
		u = 0
		goto c
	}
	Qe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cX)
	a = m.M
	wY = 0
	wZ = m.G1
	Qf = *(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[1])))
	Qg = *(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[180])))
	Qh = m.Env.PyDict_SetItem(m, Qf, Qg, cX)
	a = m.M
	if !(wY <= Qh) {
		Y = 535
		Z = cX
		aa = L
		ab = wY
		ac = 0
		goto f
	}
	w0 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < w0 {
		goto dz
	}
	w1 = w0 + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = w1
	if w1 != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
dz:
	w2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < w2 {
		goto dA
	}
	w3 = w2 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = w3
	if w3 != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
dA:
	c = m.Env.X_PyDict_NewPresized(m, int32(22))
	a = m.M
	if c == 0 {
		e = 550
		f = 1
		goto a
	}
	Qi = m.G1
	Qj = *(*int32)(unsafe.Add(a, uint32(Qi)+uint32(_consts[95])))
	d8 = Fn2263(m, Qj)
	a = m.M
	if d8 == 0 {
		s = 550
		t = c
		u = 0
		goto c
	}
	w4 = 0
	Q = 550
	Qk = m.G1
	Ql = *(*int32)(unsafe.Add(a, uint32(Qk)+uint32(_consts[184])))
	Qm = m.Env.PyDict_SetItem(m, c, Ql, d8)
	a = m.M
	if !(w4 <= Qm) {
		aR = Q
		aS = d8
		aT = w4
		aU = c
		goto l
	}
	w5 = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < w5 {
		goto dB
	}
	w6 = w5 + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = w6
	if w6 != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
dB:
	Qn = m.G1
	Qo = *(*int32)(unsafe.Add(a, uint32(Qn)+uint32(_consts[105])))
	d9 = Fn2263(m, Qo)
	a = m.M
	if d9 == 0 {
		s = 551
		t = c
		u = 0
		goto c
	}
	w7 = 0
	Qp = m.G1
	Qq = *(*int32)(unsafe.Add(a, uint32(Qp)+uint32(_consts[185])))
	Qr = m.Env.PyDict_SetItem(m, c, Qq, d9)
	a = m.M
	if !(w7 <= Qr) {
		aR = Q
		aS = d9
		aT = w7
		aU = c
		goto l
	}
	w8 = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < w8 {
		goto dC
	}
	w9 = w8 + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = w9
	if w9 != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
dC:
	Qs = m.G1
	Qt = *(*int32)(unsafe.Add(a, uint32(Qs)+uint32(_consts[96])))
	ea = Fn2263(m, Qt)
	a = m.M
	if ea == 0 {
		s = 552
		t = c
		u = 0
		goto c
	}
	xa = 0
	Qu = m.G1
	Qv = *(*int32)(unsafe.Add(a, uint32(Qu)+uint32(_consts[186])))
	Qw = m.Env.PyDict_SetItem(m, c, Qv, ea)
	a = m.M
	if !(xa <= Qw) {
		aR = Q
		aS = ea
		aT = xa
		aU = c
		goto l
	}
	xb = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < xb {
		goto dD
	}
	xc = xb + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = xc
	if xc != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
dD:
	Qx = m.G1
	Qy = *(*int32)(unsafe.Add(a, uint32(Qx)+uint32(_consts[105])))
	eb = Fn2263(m, Qy)
	a = m.M
	if eb == 0 {
		s = 553
		t = c
		u = 0
		goto c
	}
	xd = 0
	Qz = m.G1
	QA = *(*int32)(unsafe.Add(a, uint32(Qz)+uint32(_consts[187])))
	QB = m.Env.PyDict_SetItem(m, c, QA, eb)
	a = m.M
	if !(xd <= QB) {
		U = Q
		V = xd
		W = eb
		X = c
		goto g
	}
	xe = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < xe {
		goto dE
	}
	xf = xe + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = xf
	if xf != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
dE:
	QC = m.G1
	QD = *(*int32)(unsafe.Add(a, uint32(QC)+uint32(_consts[123])))
	ec = Fn2263(m, QD)
	a = m.M
	if ec == 0 {
		s = 554
		t = c
		u = 0
		goto c
	}
	xg = 0
	QE = m.G1
	QF = *(*int32)(unsafe.Add(a, uint32(QE)+uint32(_consts[188])))
	QG = m.Env.PyDict_SetItem(m, c, QF, ec)
	a = m.M
	if !(xg <= QG) {
		U = Q
		V = xg
		W = ec
		X = c
		goto g
	}
	xh = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < xh {
		goto dF
	}
	xi = xh + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = xi
	if xi != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
dF:
	QH = m.G1
	QI = *(*int32)(unsafe.Add(a, uint32(QH)+uint32(_consts[119])))
	ed = Fn2263(m, QI)
	a = m.M
	if ed == 0 {
		s = 555
		t = c
		u = 0
		goto c
	}
	xj = 0
	QJ = m.G1
	QK = *(*int32)(unsafe.Add(a, uint32(QJ)+uint32(_consts[189])))
	QL = m.Env.PyDict_SetItem(m, c, QK, ed)
	a = m.M
	if !(xj <= QL) {
		U = Q
		V = xj
		W = ed
		X = c
		goto g
	}
	xk = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < xk {
		goto dG
	}
	xl = xk + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = xl
	if xl != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
dG:
	QM = m.G1
	QN = *(*int32)(unsafe.Add(a, uint32(QM)+uint32(_consts[118])))
	ee = Fn2263(m, QN)
	a = m.M
	if ee == 0 {
		s = 556
		t = c
		u = 0
		goto c
	}
	xm = 0
	QO = m.G1
	QP = *(*int32)(unsafe.Add(a, uint32(QO)+uint32(_consts[190])))
	QQ = m.Env.PyDict_SetItem(m, c, QP, ee)
	a = m.M
	if !(xm <= QQ) {
		U = Q
		V = xm
		W = ee
		X = c
		goto g
	}
	xn = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < xn {
		goto dH
	}
	xo = xn + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = xo
	if xo != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
dH:
	QR = m.G1
	QS = *(*int32)(unsafe.Add(a, uint32(QR)+uint32(_consts[106])))
	ef = Fn2263(m, QS)
	a = m.M
	if ef == 0 {
		s = 557
		t = c
		u = 0
		goto c
	}
	xp = 0
	QT = m.G1
	QU = *(*int32)(unsafe.Add(a, uint32(QT)+uint32(_consts[191])))
	QV = m.Env.PyDict_SetItem(m, c, QU, ef)
	a = m.M
	if !(xp <= QV) {
		U = Q
		V = xp
		W = ef
		X = c
		goto g
	}
	xq = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < xq {
		goto dI
	}
	xr = xq + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = xr
	if xr != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
dI:
	QW = m.G1
	QX = *(*int32)(unsafe.Add(a, uint32(QW)+uint32(_consts[118])))
	eg = Fn2263(m, QX)
	a = m.M
	if eg == 0 {
		s = 558
		t = c
		u = 0
		goto c
	}
	xs = 0
	QY = m.G1
	QZ = *(*int32)(unsafe.Add(a, uint32(QY)+uint32(_consts[192])))
	Q0 = m.Env.PyDict_SetItem(m, c, QZ, eg)
	a = m.M
	if !(xs <= Q0) {
		U = Q
		V = xs
		W = eg
		X = c
		goto g
	}
	xt = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < xt {
		goto dJ
	}
	xu = xt + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = xu
	if xu != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
dJ:
	Q1 = m.G1
	Q2 = *(*int32)(unsafe.Add(a, uint32(Q1)+uint32(_consts[106])))
	eh = Fn2263(m, Q2)
	a = m.M
	if eh == 0 {
		s = 559
		t = c
		u = 0
		goto c
	}
	xv = 0
	Q3 = m.G1
	Q4 = *(*int32)(unsafe.Add(a, uint32(Q3)+uint32(_consts[193])))
	Q5 = m.Env.PyDict_SetItem(m, c, Q4, eh)
	a = m.M
	if !(xv <= Q5) {
		U = Q
		V = xv
		W = eh
		X = c
		goto g
	}
	xw = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < xw {
		goto dK
	}
	xx = xw + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = xx
	if xx != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
dK:
	Q6 = m.G1
	Q7 = *(*int32)(unsafe.Add(a, uint32(Q6)+uint32(_consts[118])))
	ei = Fn2263(m, Q7)
	a = m.M
	if ei == 0 {
		s = 560
		t = c
		u = 0
		goto c
	}
	xy = 0
	Q8 = m.G1
	Q9 = *(*int32)(unsafe.Add(a, uint32(Q8)+uint32(_consts[194])))
	Ra = m.Env.PyDict_SetItem(m, c, Q9, ei)
	a = m.M
	if !(xy <= Ra) {
		U = Q
		V = xy
		W = ei
		X = c
		goto g
	}
	xz = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < xz {
		goto dL
	}
	xA = xz + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = xA
	if xA != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
dL:
	Rb = m.G1
	Rc = *(*int32)(unsafe.Add(a, uint32(Rb)+uint32(_consts[106])))
	ej = Fn2263(m, Rc)
	a = m.M
	if ej == 0 {
		s = 561
		t = c
		u = 0
		goto c
	}
	xB = 0
	Rd = m.G1
	Re = *(*int32)(unsafe.Add(a, uint32(Rd)+uint32(_consts[195])))
	Rf = m.Env.PyDict_SetItem(m, c, Re, ej)
	a = m.M
	if !(xB <= Rf) {
		U = Q
		V = xB
		W = ej
		X = c
		goto g
	}
	xC = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < xC {
		goto dM
	}
	xD = xC + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = xD
	if xD != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
dM:
	Rg = m.G1
	Rh = *(*int32)(unsafe.Add(a, uint32(Rg)+uint32(_consts[118])))
	ek = Fn2263(m, Rh)
	a = m.M
	if ek == 0 {
		s = 562
		t = c
		u = 0
		goto c
	}
	xE = 0
	Ri = m.G1
	Rj = *(*int32)(unsafe.Add(a, uint32(Ri)+uint32(_consts[196])))
	Rk = m.Env.PyDict_SetItem(m, c, Rj, ek)
	a = m.M
	if !(xE <= Rk) {
		U = Q
		V = xE
		W = ek
		X = c
		goto g
	}
	xF = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < xF {
		goto dN
	}
	xG = xF + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = xG
	if xG != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
dN:
	Rl = m.G1
	Rm = *(*int32)(unsafe.Add(a, uint32(Rl)+uint32(_consts[106])))
	el = Fn2263(m, Rm)
	a = m.M
	if el == 0 {
		s = 563
		t = c
		u = 0
		goto c
	}
	xH = 0
	Rn = m.G1
	Ro = *(*int32)(unsafe.Add(a, uint32(Rn)+uint32(_consts[197])))
	Rp = m.Env.PyDict_SetItem(m, c, Ro, el)
	a = m.M
	if !(xH <= Rp) {
		U = Q
		V = xH
		W = el
		X = c
		goto g
	}
	xI = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < xI {
		goto dO
	}
	xJ = xI + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = xJ
	if xJ != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
dO:
	Rq = m.G1
	Rr = *(*int32)(unsafe.Add(a, uint32(Rq)+uint32(_consts[118])))
	em = Fn2263(m, Rr)
	a = m.M
	if em == 0 {
		s = 564
		t = c
		u = 0
		goto c
	}
	xK = 0
	Rs = m.G1
	Rt = *(*int32)(unsafe.Add(a, uint32(Rs)+uint32(_consts[198])))
	Ru = m.Env.PyDict_SetItem(m, c, Rt, em)
	a = m.M
	if !(xK <= Ru) {
		U = Q
		V = xK
		W = em
		X = c
		goto g
	}
	xL = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < xL {
		goto dP
	}
	xM = xL + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = xM
	if xM != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
dP:
	Rv = m.G1
	Rw = *(*int32)(unsafe.Add(a, uint32(Rv)+uint32(_consts[124])))
	en = Fn2263(m, Rw)
	a = m.M
	if en == 0 {
		s = 565
		t = c
		u = 0
		goto c
	}
	xN = 0
	Rx = m.G1
	Ry = *(*int32)(unsafe.Add(a, uint32(Rx)+uint32(_consts[199])))
	Rz = m.Env.PyDict_SetItem(m, c, Ry, en)
	a = m.M
	if !(xN <= Rz) {
		U = Q
		V = xN
		W = en
		X = c
		goto g
	}
	xO = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < xO {
		goto dQ
	}
	xP = xO + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = xP
	if xP != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
dQ:
	RA = m.G1
	RB = *(*int32)(unsafe.Add(a, uint32(RA)+uint32(_consts[148])))
	eo = Fn2263(m, RB)
	a = m.M
	if eo == 0 {
		s = 566
		t = c
		u = 0
		goto c
	}
	xQ = 0
	RC = m.G1
	RD = *(*int32)(unsafe.Add(a, uint32(RC)+uint32(_consts[200])))
	RE = m.Env.PyDict_SetItem(m, c, RD, eo)
	a = m.M
	if !(xQ <= RE) {
		U = Q
		V = xQ
		W = eo
		X = c
		goto g
	}
	xR = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < xR {
		goto dR
	}
	xS = xR + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = xS
	if xS != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
dR:
	RF = m.G1
	RG = *(*int32)(unsafe.Add(a, uint32(RF)+uint32(_consts[128])))
	ep = Fn2263(m, RG)
	a = m.M
	if ep == 0 {
		ag = 567
		ah = 0
		ai = c
		goto h
	}
	xT = 0
	RH = m.G1
	RI = *(*int32)(unsafe.Add(a, uint32(RH)+uint32(_consts[201])))
	RJ = m.Env.PyDict_SetItem(m, c, RI, ep)
	a = m.M
	if !(xT <= RJ) {
		U = Q
		V = xT
		W = ep
		X = c
		goto g
	}
	xU = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < xU {
		goto dS
	}
	xV = xU + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = xV
	if xV != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
dS:
	RK = m.G1
	RL = *(*int32)(unsafe.Add(a, uint32(RK)+uint32(_consts[167])))
	eq = Fn2263(m, RL)
	a = m.M
	if eq == 0 {
		ag = 568
		ah = 0
		ai = c
		goto h
	}
	xW = 0
	RM = m.G1
	RN = *(*int32)(unsafe.Add(a, uint32(RM)+uint32(_consts[202])))
	RO = m.Env.PyDict_SetItem(m, c, RN, eq)
	a = m.M
	if !(xW <= RO) {
		U = Q
		V = xW
		W = eq
		X = c
		goto g
	}
	xX = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < xX {
		goto dT
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = xY
	if xY != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
dT:
	RP = m.G1
	RQ = *(*int32)(unsafe.Add(a, uint32(RP)+uint32(_consts[176])))
	er = Fn2263(m, RQ)
	a = m.M
	if er == 0 {
		ag = 569
		ah = 0
		ai = c
		goto h
	}
	xZ = 0
	RR = m.G1
	RS = *(*int32)(unsafe.Add(a, uint32(RR)+uint32(_consts[203])))
	RT = m.Env.PyDict_SetItem(m, c, RS, er)
	a = m.M
	if !(xZ <= RT) {
		U = Q
		V = xZ
		W = er
		X = c
		goto g
	}
	x0 = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < x0 {
		goto dU
	}
	x1 = x0 + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = x1
	if x1 != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
dU:
	RU = m.G1
	RV = *(*int32)(unsafe.Add(a, uint32(RU)+uint32(_consts[180])))
	es = Fn2263(m, RV)
	a = m.M
	if es == 0 {
		ag = 570
		ah = 0
		ai = c
		goto h
	}
	x2 = 0
	RW = m.G1
	RX = *(*int32)(unsafe.Add(a, uint32(RW)+uint32(_consts[204])))
	RY = m.Env.PyDict_SetItem(m, c, RX, es)
	a = m.M
	if !(x2 <= RY) {
		U = Q
		V = x2
		W = es
		X = c
		goto g
	}
	x3 = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < x3 {
		goto dV
	}
	x4 = x3 + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = x4
	if x4 != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
dV:
	RZ = m.G1
	R0 = *(*int32)(unsafe.Add(a, uint32(RZ)+uint32(_consts[180])))
	et = Fn2263(m, R0)
	a = m.M
	if et == 0 {
		ag = 571
		ah = 0
		ai = c
		goto h
	}
	x5 = 0
	R1 = m.G1
	R2 = *(*int32)(unsafe.Add(a, uint32(R1)+uint32(_consts[205])))
	R3 = m.Env.PyDict_SetItem(m, c, R2, et)
	a = m.M
	if !(x5 <= R3) {
		U = Q
		V = x5
		W = et
		X = c
		goto g
	}
	x6 = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < x6 {
		goto dW
	}
	x7 = x6 + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = x7
	if x7 != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
dW:
	x8 = 0
	x9 = m.G1
	R4 = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[1])))
	R5 = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[206])))
	R6 = m.Env.PyDict_SetItem(m, R4, R5, c)
	a = m.M
	if !(x8 <= R6) {
		ag = 549
		ah = x8
		ai = c
		goto h
	}
	ya = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ya {
		goto dX
	}
	yb = ya + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = yb
	if yb != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
dX:
	yc = 0
	gl = m.G1
	R7 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[4])))
	yd = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[207])))
	R8 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[20])))
	R9 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[208])))
	H = Fn2255(m, yc, R7, yd, yd, R8, R9)
	a = m.M
	if H == 0 {
		e = 574
		f = 1
		goto a
	}
	fw = m.G1
	Sa = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[209])))
	Sb = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[20])))
	Sc = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[1])))
	Sd = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[210])))
	aW = Fn2256(m, fw+737376, 0, Sa, Sb, Sc, Sd)
	a = m.M
	if aW == 0 {
		ag = 578
		ah = yc
		ai = H
		goto h
	}
	Se = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	fx = 0
	Sf = m.G1
	Sg = *(*int32)(unsafe.Add(a, uint32(Sf)+uint32(_consts[211])))
	ye = m.Env.PyObject_CallObject(m, Sg, fx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+56)) = ye
	if ye == fx {
		gm = fx
		goto H
	}
	Sh = m.G1
	Si = *(*int32)(unsafe.Add(a, uint32(Sh)+uint32(_consts[62])))
	yf = Fn2263(m, Si)
	a = m.M
	if yf == 0 {
		gm = fx
		goto H
	}
	Sj = *(*int32)(unsafe.Add(a, uint32(aW)+56))
	*(*int32)(unsafe.Add(a, uint32(Sj)+8)) = yf
	Sk = m.G1
	Sl = *(*int32)(unsafe.Add(a, uint32(Sk)+uint32(_consts[87])))
	yg = Fn2263(m, Sl)
	a = m.M
	if yg == 0 {
		gm = fx
		goto H
	}
	Sm = *(*int32)(unsafe.Add(a, uint32(aW)+56))
	*(*int32)(unsafe.Add(a, uint32(Sm)+12)) = yg
	Sn = m.G2
	*(*int32)(unsafe.Add(a, uint32(aW)+72)) = Sn + 1096
	So = *(*int32)(unsafe.Add(a, uint32(H)+4))
	Sp = m.G9
	Sq = m.G1
	yh = *(*int32)(unsafe.Add(a, uint32(Sq)+uint32(_consts[24])))
	if So != Sp {
		goto iL
	}
	Sr = m.Env.PyDict_SetItem(m, H, yh, aW)
	a = m.M
	yi = Sr
iM:
	yj = 0
	if yi < yj {
		gm = yj
		goto H
	}
	yk = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < yk {
		goto dY
	}
	yl = yk + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = yl
	if yl != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
dY:
	ym = 0
	fy = m.G1
	St = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[212])))
	Su = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[20])))
	Sv = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[1])))
	Sw = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[213])))
	bP = Fn2256(m, fy+737392, ym, St, Su, Sv, Sw)
	a = m.M
	if bP != 0 {
		goto iN
	}
	ag = 596
	ah = ym
	ai = H
	goto h
H:
	U = 578
	V = gm
	W = aW
	X = H
	goto g
iL:
	Ss = m.Env.PyObject_SetItem(m, H, yh, aW)
	a = m.M
	yi = Ss
	goto iM
iN:
	Sx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bP)
	a = m.M
	Sy = *(*int32)(unsafe.Add(a, uint32(H)+4))
	Sz = m.G9
	SA = m.G1
	yn = *(*int32)(unsafe.Add(a, uint32(SA)+uint32(_consts[214])))
	if Sy != Sz {
		goto iO
	}
	SB = m.Env.PyDict_SetItem(m, H, yn, bP)
	a = m.M
	yo = SB
iP:
	yp = 0
	if yp <= yo {
		goto iQ
	}
	Y = 596
	Z = bP
	aa = H
	ab = yp
	ac = 0
	goto f
iO:
	SC = m.Env.PyObject_SetItem(m, H, yn, bP)
	a = m.M
	yo = SC
	goto iP
iQ:
	yq = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < yq {
		goto dZ
	}
	yr = yq + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = yr
	if yr != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
dZ:
	ys = 0
	fz = m.G1
	SD = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[215])))
	SE = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[20])))
	SF = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[1])))
	SG = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[216])))
	bQ = Fn2256(m, fz+737408, ys, SD, SE, SF, SG)
	a = m.M
	if bQ == 0 {
		ag = 602
		ah = ys
		ai = H
		goto h
	}
	SH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bQ)
	a = m.M
	SI = *(*int32)(unsafe.Add(a, uint32(H)+4))
	SJ = m.G9
	SK = m.G1
	yt = *(*int32)(unsafe.Add(a, uint32(SK)+uint32(_consts[217])))
	if SI != SJ {
		goto iR
	}
	SL = m.Env.PyDict_SetItem(m, H, yt, bQ)
	a = m.M
	yu = SL
iS:
	yv = 0
	if yv <= yu {
		goto iT
	}
	Y = 602
	Z = bQ
	aa = H
	ab = yv
	ac = 0
	goto f
iR:
	SM = m.Env.PyObject_SetItem(m, H, yt, bQ)
	a = m.M
	yu = SM
	goto iS
iT:
	yw = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < yw {
		goto d0
	}
	yx = yw + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = yx
	if yx != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
d0:
	yy = 0
	fA = m.G1
	SN = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[218])))
	SO = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[20])))
	SP = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[1])))
	SQ = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[219])))
	bR = Fn2256(m, fA+737424, yy, SN, SO, SP, SQ)
	a = m.M
	if bR == 0 {
		ag = 606
		ah = yy
		ai = H
		goto h
	}
	SR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bR)
	a = m.M
	SS = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ST = m.G9
	SU = m.G1
	yz = *(*int32)(unsafe.Add(a, uint32(SU)+uint32(_consts[220])))
	if SS != ST {
		goto iU
	}
	SV = m.Env.PyDict_SetItem(m, H, yz, bR)
	a = m.M
	yA = SV
iV:
	yB = 0
	if yB <= yA {
		goto iW
	}
	Y = 606
	Z = bR
	aa = H
	ab = yB
	ac = 0
	goto f
iU:
	SW = m.Env.PyObject_SetItem(m, H, yz, bR)
	a = m.M
	yA = SW
	goto iV
iW:
	yC = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < yC {
		goto d1
	}
	yD = yC + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = yD
	if yD != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
d1:
	yE = m.G1
	SX = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[4])))
	SY = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[207])))
	SZ = m.G8
	cY = Fn2258(m, SZ, SY, SX, H)
	a = m.M
	if cY == 0 {
		ag = 574
		ah = 0
		ai = H
		goto h
	}
	S0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cY)
	a = m.M
	yF = 0
	yG = m.G1
	S1 = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[1])))
	S2 = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[207])))
	S3 = m.Env.PyDict_SetItem(m, S1, S2, cY)
	a = m.M
	if !(yF <= S3) {
		Y = 574
		Z = cY
		aa = H
		ab = yF
		ac = 0
		goto f
	}
	yH = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < yH {
		goto d2
	}
	yI = yH + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = yI
	if yI != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
d2:
	yJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < yJ {
		goto d3
	}
	yK = yJ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = yK
	if yK != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
d3:
	eu = m.Env.PyDict_New(m)
	a = m.M
	if eu == 0 {
		goto k
	}
	yL = 0
	yM = m.G1
	S4 = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[1])))
	S5 = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[221])))
	S6 = m.Env.PyDict_SetItem(m, S4, S5, eu)
	a = m.M
	if !(yL <= S6) {
		ag = 1
		ah = yL
		ai = eu
		goto h
	}
	yN = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < yN {
		goto n
	}
	yO = yN + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = yO
	if yO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
	goto n
d8:
	Te = m.Env.PyErr_Occurred(m)
	a = m.M
	if Te != 0 {
		goto n
	}
	Tf = m.G1
	Tg = m.G3
	Th = *(*int32)(unsafe.Add(a, uint32(Tg)))
	m.Env.PyErr_SetString(m, Th, Tf+276)
	a = m.M
	goto n
ea:
	Ak = 0
	goto eb
}
func Fn9771(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, q, r, s, t, u, g, b, h, c, i, j, k, l, n, d int32
	var v, o, e, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch q {
	case 0:
		goto e
	case 1:
		goto f
	default:
		p = 0
	}
g:
	return p
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9779(m, l0)
	a = m.M
	p = e
	goto g
b:
	d = 0
	Fn9740(m, d)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if v == d {
		e = d
		goto a
	}
	o = m.G1
	Fn9854(m)
	a = m.M
	Fn9754(m, o+37302, 22, o+3039)
	a = m.M
	e = d
	goto a
h:
	k = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < l {
		e = k
		goto a
	}
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(n))) = l + 1
	e = n
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b
	h = m.Env.PyLong_FromLong(m, b^54)
	a = m.M
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	return h
f:
	if l2 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 254 < g {
		goto h
	}
	b = g + 1
	goto d
e:
	r = m.G5
	if l2 == r {
		b = 0
		goto d
	}
	if l2 == 0 {
		goto b
	}
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	m.Env.PyErr_SetString(m, u, s+38944)
	a = m.M
	goto b
}
func Fn12504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var bK, xs, b, jg, jh, xt, xu, ji, jj, fx, jk, xv, jl, fy, jm, jn int32
	var cj, xw, xx, xy, xz, fz, jo, jp, jq, xA, xB, xC, fA, jr, fB, js int32
	var ag, d3, xD, fC, fD, jt, ju, xE, xF, jv, jw, c, ck, G, d, aF int32
	var xG, jx, xH, jy, xI, xJ, h, bb, xK, fE, xL, xM, jz, xN, jA, xO int32
	var j, xP, jB, xQ, jC, xR, xS, f, jD, xT, xU, bL, fF, jE, jF, jG int32
	var xV, xW, xX, xY, xZ, x0, x1, x2, jH, jI, x3, bc, jJ, jK, fG, x4 int32
	var x5, cl, x6, jL, jM, jN, fH, jO, jP, jQ, I, x7, jR, x8, x9, ya int32
	var yb, yc, jS, yd, ye, yf, yg, cm, fI, jT, jU, yh, jV, yi, yj, yk int32
	var yl, ym, jW, yn, jX, yo, cn, jY, yp, jZ, fJ, j0, j1, yq, yr, co int32
	var cp, j2, j3, fK, fL, j4, j5, aG, d4, d5, bd, ys, j6, j7, j8, j9 int32
	var ka, cq, kb, yt, kc, fM, yu, yv, yw, d6, kd, ke, fN, kf, kg, kh int32
	var U, ki, kj, kk, yx, yy, bM, fO, kl, km, kn, yz, yA, yB, yC, yD int32
	var yE, yF, yG, ko, kp, yH, be, kq, kr, fP, yI, yJ, cr, yK, ks, kt int32
	var ku, fQ, kv, kw, yL, kx, ky, o, g, yM, kz, yN, yO, yP, yQ, cs int32
	var fR, kA, kB, yR, yS, yT, yU, yV, yW, kC, kD, yX, yY, yZ, y0, y1 int32
	var kE, y2, kF, y3, ct, kG, y4, kH, y5, kI, y6, y7, fS, fT, kJ, kK int32
	var fU, fV, fW, kL, kM, d7, d8, y8, y9, za, d9, kN, kO, kP, fX, kQ int32
	var kR, bf, kS, zb, zc, cu, fY, kT, kU, kV, zd, ze, zf, zg, zh, zi int32
	var zj, zk, kW, kX, zl, bN, aH, kY, kZ, zm, k0, zn, zo, fZ, f0, k1 int32
	var k2, f1, f2, f3, k3, k4, ea, eb, zp, zq, zr, ec, k5, k6, k7, f4 int32
	var k8, k9, la, ed, lb, lc, bg, ld, zs, zt, cv, f5, le, lf, lg, zu int32
	var zv, zw, zx, zy, zz, zA, zB, lh, li, zC, bO, zD, zE, lj, f6, lk int32
	var ll, lm, ln, f7, lo, lp, lq, lr, ls, f8, lt, f9, lu, zF, ee, ef int32
	var ga, cw, gb, gc, gd, zG, cx, zH, lv, zI, zJ, zK, cy, ge, lw, lx int32
	var zL, ly, zM, zN, zO, zP, zQ, lz, zR, lA, zS, cz, lB, zT, lC, gf int32
	var zU, zV, cA, gg, zW, zX, gh, gi, lD, lE, gj, gk, gl, lF, lG, eg int32
	var eh, zY, zZ, z0, z1, z2, z3, lH, gm, lI, lJ, lK, lL, lM, gn, lN int32
	var lO, gp, gq, gr, gs, gt, lP, lQ, lR, lS, gu, lT, cB, P, bP, lU int32
	var z4, z5, bQ, gv, lV, lW, lX, z6, z7, z8, z9, Aa, Ab, Ac, Ad, lY int32
	var lZ, Ae, bh, aI, aJ, aK, aL, aM, l8, l9, ma, mb, mc, md, gw, me int32
	var mf, mg, bR, av, ei, ao, e, C, ap, D, mh, mi, Af, gx, Ag, cC int32
	var mj, mk, Ah, Ai, Aj, ml, gy, mm, ej, Ak, Al, gz, gA, mn, mo, gB int32
	var gC, gD, mp, mq, ek, el, Am, An, Ao, em, mr, ms, gE, mt, mu, cD int32
	var aN, aw, mv, Ap, Aq, mw, mx, gF, my, Ar, mz, gG, mA, mB, cE, As int32
	var At, Au, Av, gH, mC, mD, Aw, Ax, Ay, gI, mE, gJ, mF, gK, mG, mH int32
	var ah, gL, mI, mJ, gM, Az, gN, gO, mK, mL, mM, mN, mO, AA, mP, mQ int32
	var AB, AC, AD, mR, AE, AF, mS, mT, bS, mU, mV, J, mW, mX, mY, AG int32
	var AH, gP, gQ, mZ, m0, gR, gS, gT, m1, m2, en, eo, AI, AJ, AK, ep int32
	var m3, m4, gU, m5, m6, cF, E, m7, m8, m9, AL, AM, bT, gV, na, nb int32
	var nc, AN, AO, AP, AQ, AR, AS, AT, AU, nd, ne, AV, bi, nf, ng, gW int32
	var AW, AX, cG, AY, nh, ni, nj, nk, AZ, A0, A1, A2, A3, nl, gX, nm int32
	var nn, A4, Q, no, gY, np, A5, A6, A7, cH, gZ, nq, nr, A8, ns, A9 int32
	var Ba, Bb, Bc, Bd, nt, Be, nu, Bf, cI, nv, Bg, nw, Bh, aO, bU, nx int32
	var ny, nz, Bi, Bj, cJ, cK, nA, nB, g0, g1, nC, nD, aP, bj, eq, er int32
	var Bk, nE, nF, nG, nH, nI, cL, nJ, nK, Bl, nL, g2, Bm, Bn, Bo, es int32
	var nM, nN, g3, nO, nP, cM, K, nQ, nR, nS, Bp, Bq, bV, g4, nT, nU int32
	var nV, Br, Bs, Bt, Bu, Bv, Bw, Bx, By, nW, nX, Bz, bk, nY, nZ, g5 int32
	var BA, BB, cN, BC, n0, n1, n2, n3, BD, BE, BF, BG, BH, g6, g7, n4 int32
	var n5, BI, R, n6, g8, n7, BJ, BK, BL, cO, g9, n8, n9, BM, oa, BN int32
	var BO, BP, BQ, BR, ob, BS, oc, BT, cP, od, BU, oe, BV, aQ, bW, of int32
	var og, oh, V, oi, BW, BX, bX, ha, oj, hb, BY, BZ, cQ, hc, B0, B1 int32
	var hd, he, ok, ol, hf, hg, hh, om, on, et, eu, B2, B3, B4, B5, B6 int32
	var B7, oo, hi, op, oq, or, os, ot, hj, ou, ov, ow, ox, oy, B8, B9 int32
	var Ca, Cb, Cc, Cd, Ce, Cf, oz, oA, Cg, bl, L, oB, oC, bm, Ch, hk int32
	var bn, Ci, oD, hl, oE, hm, oF, Cj, bo, ai, W, oG, oH, oI, oJ, Ck int32
	var Cl, Cm, Cn, cR, oK, cS, oL, hn, oM, oN, oO, Co, Cp, bY, ho, oP int32
	var oQ, oR, Cq, Cr, Cs, Ct, Cu, Cv, Cw, Cx, oS, oT, Cy, bp, H, oU int32
	var oV, oW, oX, oY, oZ, o0, Cz, CA, CB, CC, cT, o1, o2, o3, hp, o4 int32
	var o5, o6, o7, CD, CE, bZ, hq, o8, o9, pa, CF, CG, CH, CI, CJ, CK int32
	var CL, CM, pb, pc, CN, b0, b1, CO, CP, cU, cV, pd, pe, hr, hs, pf int32
	var pg, aR, bq, ev, ew, CQ, ph, pi, pj, pk, pl, pm, pn, cW, po, CR int32
	var pp, ht, CS, CT, CU, ex, pq, pr, hu, ps, pt, pu, pv, pw, px, b2 int32
	var py, pz, pA, pB, pC, pD, S, al, am, ey, pE, pF, pG, ez, pH, pI int32
	var pJ, eA, pK, pL, pM, pN, pO, cX, CV, br, aS, CW, pP, CX, CY, CZ int32
	var C0, C1, hv, pQ, hw, pR, C2, pS, hx, pT, C3, C4, hy, C5, eB, pU int32
	var eC, pV, pW, pX, eD, pY, pZ, p0, p1, p2, p3, p4, T, eE, C6, hz int32
	var bs, C7, p5, hA, p6, hB, p7, C8, b3, ax, ay, p8, C9, Da, hC, hD int32
	var p9, qa, hE, hF, hG, qb, qc, eF, eG, Db, Dc, Dd, eH, qd, qe, hH int32
	var qf, qg, az, qh, De, Df, qi, qj, hI, qk, Dg, ql, hJ, qm, qn, cY int32
	var Dh, Di, Dj, Dk, hK, qo, qp, Dl, Dm, Dn, hL, qq, hM, qr, hN, qs int32
	var qt, aj, hO, qu, qv, hP, Do, hQ, hR, qw, qx, qy, qz, qA, Dp, qB int32
	var qC, Dq, Dr, Ds, Dt, Du, qD, qE, aq, qF, qG, N, qH, qI, qJ, qK int32
	var qL, qM, qN, qO, qP, qQ, bt, qR, qS, hS, Dv, Dw, hT, hU, qT, qU int32
	var hV, hW, hX, qV, qW, eI, eJ, Dx, Dy, Dz, eK, qX, qY, qZ, q0, hY int32
	var q1, q2, q3, eL, q4, q5, q6, bu, DA, hZ, bv, DB, q7, h0, q8, h1 int32
	var q9, DC, bw, X, ak, ra, rb, rc, rd, DD, DE, DF, DG, an, re, rf int32
	var eM, rg, rh, ri, DH, DI, b4, h2, rj, rk, rl, DJ, DK, DL, DM, DN int32
	var DO, DP, DQ, rm, rn, DR, b5, b6, DS, DT, h3, cZ, ro, rp, h4, h5 int32
	var rq, rr, bx, eN, eO, DU, aT, eP, rs, rt, ru, rv, rw, rx, ry, DV int32
	var rz, h6, DW, DX, DY, eQ, rA, rB, rC, rD, rE, b7, rF, rG, rH, rI int32
	var rJ, rK, rL, DZ, D0, D1, D2, c0, rM, rN, c1, c2, rO, rP, rQ, rR int32
	var rS, rT, b8, b9, eR, rU, rV, c3, c4, eS, aU, by, ca, rW, eT, rX int32
	var rY, rZ, eU, r0, r1, r2, r3, r4, c5, D3, bz, aV, D4, r5, D5, D6 int32
	var D7, D8, D9, h7, r6, h8, r7, Ea, r8, h9, r9, Eb, Ec, ia, Ed, eV int32
	var sa, eW, sb, sc, Ee, ib, sd, Ef, Eg, c6, se, sf, sg, eX, sh, si int32
	var sj, sk, sl, sm, sn, so, i, O, sp, Eh, Ei, cb, ic, sq, sr, ss int32
	var Ej, Ek, El, Em, En, Eo, Ep, Eq, st, su, Er, bA, k, sv, sw, Es int32
	var sx, Et, Eu, Ev, Ew, c7, id, sy, sz, Ex, sA, Ey, Ez, EA, EB, EC int32
	var sB, ED, sC, EE, c8, sD, EF, sE, EG, sF, EH, EI, EJ, c9, ie, sG int32
	var sH, EK, sI, EL, EM, EN, EO, EP, sJ, EQ, sK, ER, da, sL, ES, sM int32
	var ET, EU, EV, sN, EW, EX, sO, ig, EY, sP, sQ, EZ, E0, E1, E2, E3 int32
	var E4, E5, E6, sR, sS, E7, Y, sT, sU, sV, E8, E9, db, dc, sW, sX int32
	var ih, ii, sY, sZ, aW, bB, eY, eZ, aX, s0, s1, s2, s3, e0, s4, Fa int32
	var s5, ij, Fb, Fc, Fd, e1, s6, s7, s8, s9, F, ta, tb, tc, Fe, Ff int32
	var cc, ik, td, te, tf, Fg, Fh, Fi, Fj, Fk, Fl, Fm, Fn, tg, th, Fo int32
	var bC, ti, tj, il, Fp, tk, Fq, dd, Fr, B, tl, tm, im, tn, to, tp int32
	var tq, tr, Fs, Ft, cd, in, ts, Fu, Fv, Fw, Fx, Fy, tt, tu, Fz, FA int32
	var FB, FC, FD, FE, FF, FG, tv, tw, FH, ce, io, de, tx, ty, tz, FI int32
	var tA, FJ, FK, FL, FM, df, ip, tB, tC, FN, tD, FO, FP, FQ, FR, FS int32
	var tE, FT, tF, FU, dg, tG, FV, tH, FW, FX, FY, iq, FZ, tI, F0, F1 int32
	var F2, F3, dh, ir, tJ, tK, F4, tL, F5, F6, F7, F8, F9, tM, Ga, tN int32
	var Gb, di, tO, tP, Gc, tQ, tR, is, Gd, Ge, dj, dk, Gf, Gg, it, iu int32
	var tS, tT, iv, iw, ix, tU, tV, e2, e3, Gh, Gi, Gj, Gk, dl, Gl, tW int32
	var iy, tX, tY, tZ, e4, t0, t1, e5, Gm, Gn, t2, dm, Go, Gp, dn, iz int32
	var Gq, Gr, iA, iB, t3, t4, iC, iD, iE, t5, t6, e6, e7, Gs, Gt, Gu int32
	var Gv, do, Gw, t7, t8, iF, t9, ua, iG, e8, ub, uc, Z, aa, Gx, Gy int32
	var ud, iH, e9, Gz, GA, dp, iI, GB, GC, iJ, dq, ue, uf, iK, iL, iM int32
	var ug, uh, fa, dr, fb, GD, GE, GF, GG, ui, uj, iN, uk, ul, iO, um int32
	var un, iP, uo, up, GH, uq, GI, GJ, iQ, ds, ur, us, iR, iS, ut, uu int32
	var fc, bD, fd, GK, bE, GL, iT, uv, uw, dt, ux, uy, iU, GM, bF, uz int32
	var uA, GN, uB, GO, GP, iV, du, uC, uD, iW, iX, iY, uE, uF, fe, dv int32
	var ff, GQ, fg, iZ, uG, uH, uI, uJ, uK, aA, dw, uL, uM, i0, uN, uO int32
	var uP, uQ, uR, uS, ab, ac, ad, ae, af, uT, fh, uU, uV, uW, uX, i1 int32
	var uY, uZ, dx, dy, dz, dA, dB, ar, fi, u0, u1, aY, u2, fj, u3, u4 int32
	var u5, fk, u6, u7, u8, u9, va, vb, GR, fl, bG, aZ, GS, vc, GT, GU int32
	var GV, GW, GX, i2, vd, i3, ve, GY, vf, i4, vg, GZ, G2, i5, vh, i6 int32
	var vi, G3, a0, vj, G4, i7, G6, dC, vk, vl, G7, G8, Ha, vm, as, vn int32
	var Hb, fm, vo, Hc, vp, vq, Hd, He, i8, cf, Hf, Hg, i9, ja, vr, vs int32
	var vt, vu, dD, vv, vw, cg, Hh, Hi, dE, vx, vy, vz, vA, vB, vC, dF int32
	var Hj, vD, vE, at, dG, fn, vF, vG, vH, aB, vI, Hk, vJ, vK, vL, jb int32
	var vM, dH, vN, jc, vO, dI, vP, dJ, vQ, vR, vS, fo, vT, vU, vV, vW int32
	var vX, vY, ch, fp, fq, Hl, Hm, fr, vZ, v0, v1, v2, v3, v4, jd, a1 int32
	var v5, fs, v6, v7, v8, v9, dK, wa, wb, wc, ft, wd, we, wf, wg, dL int32
	var wh, wi, aC, aD, aE, wj, wk, wl, dM, dN, wm, wn, ci, wo, wp, wq int32
	var je, Hn, wr, ws, Ho, Hp, Hq, bH, bI, au, p, l, q, n, r, A int32
	var s, t, u, v, w, x, y, z, fu, wt, wu, fv, wv, ww, fw, wx int32
	var wy, wz, wA, wB, jf, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY int32
	var dZ, d0, wC, wD, bJ, d1, a2, d2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var wE, wF, wG, wH, wI, wJ, wK, wL, wM, wN, wO, wP, wQ, wR, wS, wT int32
	var wU, wV, wW, wX int32
	var Hr, Hs, wY, wZ, Ht, Hu, w0, w1, Hv, Hw, w2, w3, Hx, Hy, w4, w5 int64
	var Hz, HA, w6, w7, HB, HC, w8, w9, HD, HE, xa, xb, HF, HG, xc, xd int64
	var HH, HI, xe, xf, HJ, HK, xg, xh, HL, HM, xi, xj, HN, HO, xk, xl int64
	var HP, HQ, xm, xn, HR, HS, xo, xp, HT, HU, xq, xr int64
	var HV, HW, HX, HY, HZ, H0, H1, H2, H3, H4, H5, H6, H7, H8, H9 float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = xz, xC, yc, yW, Av, Ay, AD, A3, BH, Dk, Dn, Ds, Fy, Hm, Hq
	bK = 0
	xs = m.G0
	b = xs - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bK
	jg = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < jg {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = jg + 1
ea:
	jh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	xt = m.G13
	if jh == xt {
		goto eb
	}
	xu = m.G11
	if jh != xu {
		goto ec
	}
	ji = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ji != 2 {
		cj = ji
		goto bP
	}
	jj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fx = *(*int32)(unsafe.Add(a, uint32(jj)))
	jk = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < jk {
		jl = jj
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(fx))) = jk + 1
	xv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	jl = xv
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(jl)+4))
	jm = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < jm {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(fy))) = jm + 1
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fy
Z:
	c = *(*int32)(unsafe.Add(a, uint32(b)+268))
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ck
	G = *(*int32)(unsafe.Add(a, uint32(b)+264))
	d = m.Env.PyList_New(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d
	if d != 0 {
		goto ef
	}
	aF = 0
	p = l5
	l = b
	q = G
	n = ck
	r = c
	A = 140
	s = aF
	t = aF
	u = aF
	v = aF
	w = aF
	x = aF
	y = aF
	z = aF
a:
	fu = *(*int32)(unsafe.Add(a, uint32(l)+268))
	if fu == 0 {
		goto aa
	}
	wt = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < wt {
		goto aa
	}
	wu = wt + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = wu
	if wu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
aa:
	fv = *(*int32)(unsafe.Add(a, uint32(l)+264))
	if fv == 0 {
		goto ab
	}
	wv = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < wv {
		goto ab
	}
	ww = wv + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = ww
	if ww != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
ab:
	fw = *(*int32)(unsafe.Add(a, uint32(l)+260))
	if fw == 0 {
		goto ac
	}
	wx = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < wx {
		goto ac
	}
	wy = wx + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = wy
	if wy != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
ac:
	if n == 0 {
		goto ad
	}
	wz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < wz {
		goto ad
	}
	wA = wz + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = wA
	if wA != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ad:
	wB = m.G1
	Fn12399(m, wB+14465, A, wB+2383)
	a = m.M
	jf = 0
	if r == jf {
		bJ = p
		d1 = l
		a2 = q
		d2 = jf
		a3 = s
		a4 = t
		a5 = u
		a6 = v
		a7 = w
		a8 = x
		a9 = y
		ba = z
		goto F
	}
	dO = p
	dP = l
	dQ = q
	dR = r
	dS = jf
	dT = s
	dU = t
	dV = u
	dW = v
	dX = w
	dY = x
	dZ = y
	d0 = z
bQ:
	wC = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < wC {
		bJ = dO
		d1 = dP
		a2 = dQ
		d2 = dS
		a3 = dT
		a4 = dU
		a5 = dV
		a6 = dW
		a7 = dX
		a8 = dY
		a9 = dZ
		ba = d0
		goto F
	}
	wD = wC + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = wD
	if wD != 0 {
		bJ = dO
		d1 = dP
		a2 = dQ
		d2 = dS
		a3 = dT
		a4 = dU
		a5 = dV
		a6 = dW
		a7 = dX
		a8 = dY
		a9 = dZ
		ba = d0
		goto F
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
	bJ = dO
	d1 = dP
	a2 = dQ
	d2 = dS
	a3 = dT
	a4 = dU
	a5 = dV
	a6 = dW
	a7 = dX
	a8 = dY
	a9 = dZ
	ba = d0
F:
	if a2 == 0 {
		goto ae
	}
	wE = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < wE {
		goto ae
	}
	wF = wE + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = wF
	if wF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ae:
	if a3 == 0 {
		goto af
	}
	wG = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < wG {
		goto af
	}
	wH = wG + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = wH
	if wH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
af:
	if ba == 0 {
		goto ag
	}
	wI = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < wI {
		goto ag
	}
	wJ = wI + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = wJ
	if wJ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ag:
	if a9 == 0 {
		goto ah
	}
	wK = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < wK {
		goto ah
	}
	wL = wK + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = wL
	if wL != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ah:
	if a8 == 0 {
		goto ai
	}
	wM = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < wM {
		goto ai
	}
	wN = wM + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = wN
	if wN != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
ai:
	if a7 == 0 {
		goto aj
	}
	wO = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < wO {
		goto aj
	}
	wP = wO + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = wP
	if wP != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aj:
	if a6 == 0 {
		goto ak
	}
	wQ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < wQ {
		goto ak
	}
	wR = wQ + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = wR
	if wR != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ak:
	if a5 == 0 {
		goto al
	}
	wS = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < wS {
		goto al
	}
	wT = wS + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = wT
	if wT != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
al:
	if a4 == 0 {
		goto am
	}
	wU = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < wU {
		goto am
	}
	wV = wU + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = wV
	if wV != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
am:
	wW = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < wW {
		goto bR
	}
	wX = wW + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = wX
	if wX != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bR:
	m.G0 = d1 + 272
	return d2
f:
	au = 0
	p = l5
	l = b
	q = bH
	n = au
	r = au
	A = bI
	s = au
	t = au
	u = au
	v = au
	w = au
	x = au
	y = au
	z = au
	goto a
bS:
	wp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < wp {
		goto bT
	}
	wq = wp + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = wq
	if wq != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bT:
	je = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = je
	Hn = Fn12489(m)
	a = m.M
	if Hn != 0 {
		bH = je
		bI = d3
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = wo
	wr = m.G1
	if fD != 0 {
		goto eg
	}
	ws = 29282
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = wr + ws
	Ho = m.G34
	Hp = *(*int32)(unsafe.Add(a, uint32(Ho)))
	Hq = m.Env.PyErr_Format(m, Hp, wr+56032, b+208)
	a = m.M
	bH = je
	bI = d3
	goto f
ec:
	ag = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ag
	d3 = 139
	if ag != 0 {
		goto ei
	}
	bH = 0
	bI = d3
	goto f
ej:
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fA
	jr = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < jr {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(fA))) = jr + 1
ek:
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fB
	js = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < js {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = js + 1
	goto Z
bP:
	if cj < 3 {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 2
	xw = m.G1
	xx = m.G34
	xy = *(*int32)(unsafe.Add(a, uint32(xx)))
	xz = m.Env.PyErr_Format(m, xy, xw+107293, b+176)
	a = m.M
	bH = 0
	bI = 139
	goto f
eb:
	jn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if jn == 2 {
		goto ej
	}
	cj = jn
	goto bP
el:
	fz = 0
	jo = 139
	if cj < fz {
		bH = fz
		bI = jo
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cj
	jp = m.G1
	if cj != 0 {
		goto em
	}
	jq = 29282
en:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = jp + jq
	xA = m.G34
	xB = *(*int32)(unsafe.Add(a, uint32(xA)))
	xC = m.Env.PyErr_Format(m, xB, jp+56032, b+192)
	a = m.M
	bH = fz
	bI = jo
	goto f
em:
	jq = 107829
	goto en
ei:
	xD = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(xD)+112))
	fD = m.T0[fC].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fD
	if fD == 0 {
		wo = 0
		goto bS
	}
	jt = m.T0[fC].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = jt
	if jt == 0 {
		wo = 1
		goto bS
	}
	ju = 0
	xE = m.T0[fC].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	xF = Fn12490(m, xE)
	a = m.M
	if xF < ju {
		bH = ju
		bI = d3
		goto f
	}
	jv = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jv {
		goto bU
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jw
	if jw != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	goto Z
ef:
	xG = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(xG)+uint32(_consts[222])))
	xH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(xH)+72))
	if jy == 0 {
		goto eo
	}
	xI = m.T0[jy].(func(*base.Module, int32, int32) int32)(m, d, jx)
	a = m.M
	h = xI
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = h
	if h != 0 {
		goto eq
	}
	bb = 0
	p = l5
	l = b
	q = G
	n = ck
	r = c
	A = 141
	s = d
	t = bb
	u = bb
	v = bb
	w = bb
	x = bb
	y = bb
	z = bb
	goto a
eo:
	xJ = m.Env.PyObject_GetAttr(m, d, jx)
	a = m.M
	h = xJ
	goto ep
eq:
	xK = m.G5
	if l5 != xK {
		j = l5
		goto bV
	}
	fE = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fE
	xL = m.G5
	if fE != 0 {
		goto er
	}
	wm = xL
	wn = 144
es:
	ci = 0
	p = wm
	l = b
	q = G
	n = ck
	r = c
	A = wn
	s = d
	t = ci
	u = ci
	v = ci
	w = ci
	x = ci
	y = ci
	z = h
	goto a
bV:
	xP = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[223])))
	xQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jC = *(*int32)(unsafe.Add(a, uint32(xQ)+72))
	if jC == 0 {
		goto et
	}
	xR = m.T0[jC].(func(*base.Module, int32, int32) int32)(m, j, jB)
	a = m.M
	f = xR
eu:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = f
	if f != 0 {
		goto ev
	}
	wm = j
	wn = 145
	goto es
er:
	xM = m.G5
	jz = *(*int32)(unsafe.Add(a, uint32(xM)))
	if 1073741823 < jz {
		goto bW
	}
	xN = m.G5
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(xN))) = jA
	if jA != 0 {
		goto bW
	}
	xO = m.G5
	m.Env.X_Py_Dealloc(m, xO)
	a = m.M
bW:
	j = fE
	goto bV
et:
	xS = m.Env.PyObject_GetAttr(m, j, jB)
	a = m.M
	f = xS
	goto eu
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	jD = *(*int32)(unsafe.Add(a, uint32(G)+4))
	xT = m.G27
	xU = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[224])))
	if jD != xT {
		goto ew
	}
	fF = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if fF&1 == 0 {
		goto ex
	}
	jE = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < jE {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = jE + 1
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bL
	jJ = bL
ez:
	jK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(jK)+56))
	if fG == 0 {
		goto bX
	}
	x4 = *(*int32)(unsafe.Add(a, uint32(fG)+4))
	if x4 == 0 {
		goto bX
	}
	x5 = m.G5
	cl = m.Env.PySlice_New(m, G, jJ, x5)
	a = m.M
	if cl == 0 {
		goto bY
	}
	x6 = *(*int32)(unsafe.Add(a, uint32(fG)+4))
	jL = m.T0[x6].(func(*base.Module, int32, int32) int32)(m, c, cl)
	a = m.M
	jM = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < jM {
		goto bZ
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = jN
	if jN != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = jL
	if jL == 0 {
		goto b0
	}
	fH = *(*int32)(unsafe.Add(a, uint32(b)+264))
	jO = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < jO {
		goto b1
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = jP
	if jP != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
b1:
	jQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = jQ
	I = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = jQ
	x7 = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[225])))
	if I != jR {
		goto eA
	}
b2:
	P = G
	bP = I
G:
	lU = *(*int32)(unsafe.Add(a, uint32(P)+4))
	z4 = m.G27
	z5 = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(z5)+uint32(_consts[224])))
	if lU != z4 {
		goto eB
	}
	gv = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if gv&1 == 0 {
		goto eC
	}
	lV = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < lV {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = lV + 1
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bQ
	me = bQ
eE:
	mf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < mf {
		goto b3
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = mg
	if mg != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
b3:
	bR = b + 224 | 4
	av = b + 228
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ei
	ao = ei
	e = ei
	C = bP
	ap = me
	D = ei
eF:
	mh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = mh
	mi = m.G1
	Af = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[226])))
	gx = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[227])))
	Ag = *(*int32)(unsafe.Add(a, uint32(gx)+12))
	cC = m.Env.X_PyDict_GetItem_KnownHash(m, Af, gx, Ag)
	a = m.M
	if cC == mh {
		goto eG
	}
	mj = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < mj {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = mj + 1
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cC
	ej = cC
eI:
	Ak = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	Al = m.G32
	if Ak != Al {
		ek = -2147483645
		el = bR
		goto an
	}
	gz = *(*int32)(unsafe.Add(a, uint32(ej)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(ej)+8))
	mn = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < mn {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(gz))) = mn + 1
eJ:
	mo = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < mo {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(gA))) = mo + 1
eK:
	gB = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gA
	gC = 4
	gD = b + 224
	mp = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < mp {
		ek = gC
		el = gD
		goto an
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = mq
	if mq != 0 {
		ek = gC
		el = gD
		goto an
	}
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
	ek = gC
	el = gD
an:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	Am = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = Am
	An = *(*int32)(unsafe.Add(a, uint32(b)+264))
	Ao = Fn12411(m, An, el, ek)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = Ao
	em = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if em == 0 {
		goto ao
	}
	mr = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < mr {
		goto ao
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = ms
	if ms != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	gE = *(*int32)(unsafe.Add(a, uint32(b)+264))
	mt = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < mt {
		goto b4
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = mu
	if mu != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
b4:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cD
	aN = 168
	aw = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if aw == cD {
		dM = cD
		dN = aN
		goto l
	}
	mv = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	Ap = m.G13
	if mv == Ap {
		goto eL
	}
	Aq = m.G11
	if mv != Aq {
		goto eM
	}
	mw = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if mw != 2 {
		cE = mw
		goto b5
	}
	mx = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	gF = *(*int32)(unsafe.Add(a, uint32(mx)))
	my = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < my {
		mz = mx
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(gF))) = my + 1
	Ar = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	mz = Ar
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(mz)+4))
	mA = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < mA {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(gG))) = mA + 1
eO:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gG
b6:
	gK = *(*int32)(unsafe.Add(a, uint32(b)+268))
	mG = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < mG {
		goto b7
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = mH
	if mH != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
ap:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if ao == 0 {
		goto aq
	}
	mU = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < mU {
		goto aq
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = mV
	if mV != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)+260))
	mW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < mW {
		goto b8
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = mX
	if mX != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	mY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < mY {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = mY + 1
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = f
	AG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	AH = m.G32
	if AG == AH {
		goto eQ
	}
	en = -2147483646
	eo = av
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bS
	AI = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = AI
	AJ = *(*int32)(unsafe.Add(a, uint32(b)+264))
	AK = Fn12411(m, AJ, eo, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = AK
	ep = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if ep == 0 {
		goto as
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < m3 {
		goto as
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = m4
	if m4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	gU = *(*int32)(unsafe.Add(a, uint32(b)+264))
	m5 = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < m5 {
		goto b9
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = m6
	if m6 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
b9:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cF
	E = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if E != 0 {
		goto eR
	}
	p = j
	l = b
	q = J
	n = cF
	r = c
	A = 169
	s = d
	t = e
	u = D
	v = bS
	w = 0
	x = C
	y = f
	z = h
	goto a
ca:
	gw = 0
	p = j
	l = b
	q = l8
	n = l9
	r = c
	A = ma
	s = mb
	t = mc
	u = gw
	v = gw
	w = gw
	x = md
	y = f
	z = h
	goto a
e:
	l8 = aI
	l9 = aJ
	ma = aK
	mb = aL
	mc = 0
	md = aM
	goto ca
cb:
	cB = 0
	p = j
	l = b
	q = G
	n = lT
	r = c
	A = 148
	s = d
	t = cB
	u = cB
	v = cB
	w = cB
	x = cB
	y = f
	z = h
	goto a
eA:
	yd = m.G5
	if I == yd {
		goto at
	}
	ye = *(*int32)(unsafe.Add(a, uint32(I)+4))
	yf = m.G33
	if ye != yf {
		goto eS
	}
	yg = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if yg != 1 {
		goto at
	}
	cm = *(*int32)(unsafe.Add(a, uint32(I)+16))
	fI = cm & 32
	jT = int32(uint32(cm)>>2) & 7
	if jT == 1 {
		goto eT
	}
	if jT != 2 {
		goto eU
	}
	if fI == 0 {
		goto eV
	}
	if cm&64 != 0 {
		goto eW
	}
	jU = 28
eX:
	yh = int32(*(*uint16)(unsafe.Add(a, uint32(I+jU))))
	cn = yh
H:
	if cn == 34 {
		goto b2
	}
at:
	fJ = 0
	j0 = m.Env.PySequence_Contains(m, l7, I)
	a = m.M
	if fJ <= j0 {
		goto eY
	}
	gp = fJ
	gq = 151
cc:
	gr = G
	gs = gp
	gt = gq
cd:
	lP = gr
	lQ = gs
	lR = gt
	lS = 0
eZ:
	gu = 0
	p = j
	l = b
	q = lP
	n = lQ
	r = c
	A = lR
	s = d
	t = lS
	u = gu
	v = gu
	w = gu
	x = I
	y = f
	z = h
	goto a
bY:
	jS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = jS
	lT = jS
	goto cb
bX:
	x8 = *(*int32)(unsafe.Add(a, uint32(jK)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = x8
	x9 = m.G1
	ya = m.G16
	yb = *(*int32)(unsafe.Add(a, uint32(ya)))
	yc = m.Env.PyErr_Format(m, yb, x9+72129, b)
	a = m.M
	goto bY
b0:
	lT = 0
	goto cb
m:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bc
	if bc == 0 {
		goto b0
	}
	jJ = bc
	goto ez
e0:
	jH = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if jF != 0 {
		goto e1
	}
	jI = jH
e2:
	x3 = m.Env.PyLong_FromLong(m, jI+1)
	a = m.M
	bc = x3
	goto m
ew:
	x0 = m.G25
	if jD != x0 {
		goto e3
	}
	HV = *(*float64)(unsafe.Add(a, uint32(G)+8))
	x1 = m.Env.PyFloat_FromDouble(m, base.F64_add(HV, float64(1)))
	a = m.M
	bc = x1
	goto m
ex:
	jF = fF & 2
	jG = int32(uint32(fF) >> 3)
	if jG == 1 {
		goto e0
	}
	if jG != 2 {
		goto e4
	}
	Hr = int64(*(*uint32)(unsafe.Add(a, uint32(G)+16)))
	Hs = int64(*(*uint32)(unsafe.Add(a, uint32(G)+12)))
	wY = Hr<<30 | Hs
	if jF != 0 {
		goto e5
	}
	wZ = wY
e6:
	xV = m.Env.PyLong_FromLongLong(m, wZ+1)
	a = m.M
	bc = xV
	goto m
e4:
	xW = m.G27
	xX = *(*int32)(unsafe.Add(a, uint32(xW)+48))
	xY = *(*int32)(unsafe.Add(a, uint32(xX)))
	xZ = m.T0[xY].(func(*base.Module, int32, int32) int32)(m, G, bL)
	a = m.M
	bc = xZ
	goto m
e5:
	wZ = 0 - wY
	goto e6
e3:
	x2 = m.Env.PyNumber_Add(m, G, bL)
	a = m.M
	bc = x2
	goto m
e1:
	jI = 0 - jH
	goto e2
eS:
	jY = 0
	yp = m.Env.PyObject_RichCompare(m, I, jR, int32(3))
	a = m.M
	jZ = Fn12491(m, yp)
	a = m.M
	if jY <= jZ {
		goto e7
	}
	gp = jY
	gq = 150
	goto cc
eU:
	if fI == 0 {
		goto e8
	}
	if cm&64 != 0 {
		goto e9
	}
	jW = 28
fa:
	jX = I + jW
fb:
	yo = *(*int32)(unsafe.Add(a, uint32(jX)))
	cn = yo
	goto H
eV:
	yl = *(*int32)(unsafe.Add(a, uint32(I)+28))
	ym = int32(*(*uint16)(unsafe.Add(a, uint32(yl))))
	cn = ym
	goto H
eT:
	if fI == 0 {
		goto fc
	}
	if cm&64 != 0 {
		goto fd
	}
	jV = 28
fe:
	yi = int32(*(*uint8)(unsafe.Add(a, uint32(I+jV))))
	cn = yi
	goto H
eW:
	jU = 20
	goto eX
fc:
	yj = *(*int32)(unsafe.Add(a, uint32(I)+28))
	yk = int32(*(*uint8)(unsafe.Add(a, uint32(yj))))
	cn = yk
	goto H
fd:
	jV = 20
	goto fe
e8:
	yn = *(*int32)(unsafe.Add(a, uint32(I)+28))
	jX = yn
	goto fb
e9:
	jW = 20
	goto fa
e7:
	if jZ == 0 {
		goto b2
	}
	goto at
eY:
	if j0 == 1 {
		goto ff
	}
	o = G
	g = I
fg:
	yM = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[228])))
	if g == kz {
		goto au
	}
	yN = m.G5
	if g == yN {
		goto fh
	}
	yO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	yP = m.G33
	if yO != yP {
		goto fi
	}
	yQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if yQ != 1 {
		goto ce
	}
	cs = *(*int32)(unsafe.Add(a, uint32(g)+16))
	fR = cs & 32
	kA = int32(uint32(cs)>>2) & 7
	if kA == 1 {
		goto fj
	}
	if kA != 2 {
		goto fk
	}
	if fR == 0 {
		goto fl
	}
	if cs&64 != 0 {
		goto fm
	}
	kB = 28
fn:
	yR = int32(*(*uint16)(unsafe.Add(a, uint32(g+kB))))
	ct = yR
I:
	if ct == 125 {
		goto au
	}
ce:
	zH = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(zH)+uint32(_consts[225])))
	if g == lv {
		P = o
		bP = g
		goto G
	}
	zI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	zJ = m.G33
	if zI != zJ {
		goto fo
	}
	zK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if zK != 1 {
		goto av
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ge = cy & 32
	lw = int32(uint32(cy)>>2) & 7
	if lw == 1 {
		goto fp
	}
	if lw != 2 {
		goto fq
	}
	if ge == 0 {
		goto fr
	}
	if cy&64 != 0 {
		goto fs
	}
	lx = 28
ft:
	zL = int32(*(*uint16)(unsafe.Add(a, uint32(g+lx))))
	cz = zL
J:
	if cz == 34 {
		P = o
		bP = g
		goto G
	}
av:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gf
	zU = m.G1
	zV = *(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[229])))
	cA = Fn12403(m, zV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cA
	gg = 164
	if cA == gf {
		aI = o
		aJ = gf
		aK = gg
		aL = d
		aM = g
		goto e
	}
	zW = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	zX = m.G32
	if zW == zX {
		goto fu
	}
	eg = b + 224 | 4
	eh = -2147483645
aw:
	zY = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = zY
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = c
	zZ = m.G1
	z0 = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = z0
	z1 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	z2 = Fn12411(m, z1, eg, eh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = z2
	z3 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	Fn12386(m, z3)
	a = m.M
	lH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = lH
	gm = *(*int32)(unsafe.Add(a, uint32(b)+260))
	lI = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < lI {
		goto cf
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = lJ
	if lJ != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
cf:
	lK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = lK
	lL = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if lL == lK {
		aI = o
		aJ = lH
		aK = gg
		aL = d
		aM = g
		goto e
	}
	lM = 0
	Fn12486(m, lL, lM)
	a = m.M
	gn = *(*int32)(unsafe.Add(a, uint32(b)+268))
	lN = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < lN {
		goto cg
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = lO
	if lO != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	aI = o
	aJ = lM
	aK = gg
	aL = d
	aM = g
	goto e
ax:
	*(*int32)(unsafe.Add(a, uint32(cw)+16)) = gc
	zG = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(cw)+20)) = zG
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(ga))) = cx
	*(*int32)(unsafe.Add(a, uint32(ef))) = cx
	dO = j
	dP = b
	dQ = o
	dR = c
	dS = cw
	dT = gb
	dU = cx
	dV = cx
	dW = cx
	dX = gd
	dY = g
	dZ = f
	d0 = h
	goto bQ
fv:
	ef = lp
	ga = lo
	cw = f7
	gb = d
	gc = bf
	gd = bf
	goto ax
ch:
	ee = 0
	p = j
	l = b
	q = o
	n = ee
	r = c
	A = 158
	s = d
	t = ee
	u = ee
	v = ee
	w = bf
	x = g
	y = f
	z = h
	goto a
ci:
	*(*int32)(unsafe.Add(a, uint32(f9))) = ls + 1
	zF = *(*int32)(unsafe.Add(a, uint32(f8)))
	ef = lr
	ga = f8
	cw = zF
	gb = lt
	gc = f9
	gd = lu
	goto ax
cj:
	f7 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = f7
	if f7 == 0 {
		goto ch
	}
	lo = b + 264
	lp = b + 260
	lq = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741824 <= lq {
		goto fv
	}
	lr = lp
	ls = lq
	f8 = lo
	lt = d
	f9 = bf
	lu = bf
	goto ci
fw:
	ef = ll
	ga = lk
	cw = f6
	gb = bg
	gc = bg
	gd = lm
	goto ax
ck:
	aI = o
	aJ = 0
	aK = 162
	aL = bg
	aM = g
	goto e
cl:
	f6 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = f6
	if f6 == 0 {
		goto ck
	}
	lk = b + 268
	ll = b + 264
	lm = 0
	ln = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741824 <= ln {
		goto fw
	}
	lr = ll
	ls = ln
	f8 = lk
	lt = bg
	f9 = bg
	lu = lm
	goto ci
fh:
	zD = m.G1
	zE = *(*int32)(unsafe.Add(a, uint32(zD)+uint32(_consts[225])))
	lj = m.G5
	if zE != lj {
		goto av
	}
	P = o
	bP = lj
	goto G
au:
	y5 = m.G5
	if l4 == y5 {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	kI = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < kI {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = kI + 1
fy:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = l4
	y6 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	y7 = m.G32
	if y6 == y7 {
		goto fz
	}
	d7 = b + 228
	d8 = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	y8 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = y8
	y9 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	za = Fn12411(m, y9, d7, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = za
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if d9 == 0 {
		goto az
	}
	kN = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < kN {
		goto az
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = kO
	if kO != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
az:
	kP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = kP
	fX = *(*int32)(unsafe.Add(a, uint32(b)+264))
	kQ = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < kQ {
		goto cm
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = kR
	if kR != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if bf != 0 {
		goto fA
	}
	aI = o
	aJ = kP
	aK = 157
	aL = d
	aM = g
	goto e
fi:
	kG = 0
	y4 = m.Env.PyObject_RichCompare(m, g, kz, int32(2))
	a = m.M
	kH = Fn12491(m, y4)
	a = m.M
	if kG <= kH {
		goto fB
	}
	l8 = o
	l9 = 0
	ma = 155
	mb = d
	mc = kG
	md = g
	goto ca
fk:
	if fR == 0 {
		goto fC
	}
	if cs&64 != 0 {
		goto fD
	}
	kE = 28
fE:
	kF = g + kE
fF:
	y3 = *(*int32)(unsafe.Add(a, uint32(kF)))
	ct = y3
	goto I
fl:
	y0 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	y1 = int32(*(*uint16)(unsafe.Add(a, uint32(y0))))
	ct = y1
	goto I
fj:
	if fR == 0 {
		goto fG
	}
	if cs&64 != 0 {
		goto fH
	}
	kD = 28
fI:
	yX = int32(*(*uint8)(unsafe.Add(a, uint32(g+kD))))
	ct = yX
	goto I
cn:
	kC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = kC
	gr = U
	gs = kC
	gt = 153
	goto cd
co:
	yS = *(*int32)(unsafe.Add(a, uint32(kr)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = yS
	yT = m.G1
	yU = m.G16
	yV = *(*int32)(unsafe.Add(a, uint32(yU)))
	yW = m.Env.PyErr_Format(m, yV, yT+72129, b+160)
	a = m.M
	goto cn
cp:
	gr = U
	gs = 0
	gt = 153
	goto cd
ff:
	j1 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < j1 {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = j1 + 1
fJ:
	yq = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	yr = m.G32
	if yq == yr {
		goto fK
	}
	aG = 0
	d4 = -2147483646
	d5 = b + 228
	bd = l6
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aG
	ys = Fn12411(m, bd, d5, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ys
	if aG == 0 {
		goto aB
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < j6 {
		goto aB
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = j7
	if j7 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aB:
	j8 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < j8 {
		goto cq
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = j9
	if j9 != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
cq:
	ka = 152
	cq = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cq != 0 {
		goto fL
	}
	gp = 0
	gq = ka
	goto cc
fK:
	co = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	j2 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < j2 {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = j2 + 1
fM:
	j3 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < j3 {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = j3 + 1
fN:
	fK = 3
	fL = b + 224
	j4 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < j4 {
		aG = cp
		d4 = fK
		d5 = fL
		bd = co
		goto aA
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(l6))) = j5
	if j5 != 0 {
		aG = cp
		d4 = fK
		d5 = fL
		bd = co
		goto aA
	}
	m.Env.X_Py_Dealloc(m, l6)
	a = m.M
	aG = cp
	d4 = fK
	d5 = fL
	bd = co
	goto aA
fL:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cq
	kb = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < kb {
		kc = cq
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = kb + 1
	yt = *(*int32)(unsafe.Add(a, uint32(b)+264))
	kc = yt
fO:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = kc
	yu = m.G1
	yv = *(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[231])))
	yw = m.Env.PyObject_VectorcallMethod(m, yv, b+224, int32(-2147483647), fM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = yw
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if d6 == fM {
		goto aC
	}
	kd = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < kd {
		goto aC
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = ke
	if ke != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	fN = *(*int32)(unsafe.Add(a, uint32(b)+260))
	kf = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < kf {
		goto cr
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = kg
	if kg != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
cr:
	kh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = kh
	U = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if U == 0 {
		lP = G
		lQ = 0
		lR = ka
		lS = kh
		goto eZ
	}
	ki = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ki {
		goto cs
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = kj
	if kj != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	kk = *(*int32)(unsafe.Add(a, uint32(U)+4))
	yx = m.G27
	yy = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(yy)+uint32(_consts[224])))
	if kk != yx {
		goto fP
	}
	fO = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if fO&1 == 0 {
		goto fQ
	}
	kl = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < kl {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = kl + 1
fR:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bM
	kq = bM
fS:
	kr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(kr)+56))
	if fP == 0 {
		goto co
	}
	yI = *(*int32)(unsafe.Add(a, uint32(fP)+4))
	if yI == 0 {
		goto co
	}
	yJ = m.G5
	cr = m.Env.PySlice_New(m, U, kq, yJ)
	a = m.M
	if cr == 0 {
		goto cn
	}
	yK = *(*int32)(unsafe.Add(a, uint32(fP)+4))
	ks = m.T0[yK].(func(*base.Module, int32, int32) int32)(m, c, cr)
	a = m.M
	kt = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < kt {
		goto ct
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = ku
	if ku != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ks
	if ks == 0 {
		goto cp
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+268))
	kv = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < kv {
		goto cu
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = kw
	if kw != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	yL = *(*int32)(unsafe.Add(a, uint32(b)+260))
	kx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kx {
		goto cv
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ky
	if ky != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	o = U
	g = yL
	goto fg
n:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = be
	if be == 0 {
		goto cp
	}
	kq = be
	goto fS
fT:
	ko = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if km != 0 {
		goto fU
	}
	kp = ko
fV:
	yH = m.Env.PyLong_FromLong(m, kp+1)
	a = m.M
	be = yH
	goto n
fP:
	yE = m.G25
	if kk != yE {
		goto fW
	}
	HW = *(*float64)(unsafe.Add(a, uint32(U)+8))
	yF = m.Env.PyFloat_FromDouble(m, base.F64_add(HW, float64(1)))
	a = m.M
	be = yF
	goto n
fQ:
	km = fO & 2
	kn = int32(uint32(fO) >> 3)
	if kn == 1 {
		goto fT
	}
	if kn != 2 {
		goto fX
	}
	Ht = int64(*(*uint32)(unsafe.Add(a, uint32(U)+16)))
	Hu = int64(*(*uint32)(unsafe.Add(a, uint32(U)+12)))
	w0 = Ht<<30 | Hu
	if km != 0 {
		goto fY
	}
	w1 = w0
fZ:
	yz = m.Env.PyLong_FromLongLong(m, w1+1)
	a = m.M
	be = yz
	goto n
fX:
	yA = m.G27
	yB = *(*int32)(unsafe.Add(a, uint32(yA)+48))
	yC = *(*int32)(unsafe.Add(a, uint32(yB)))
	yD = m.T0[yC].(func(*base.Module, int32, int32) int32)(m, U, bM)
	a = m.M
	be = yD
	goto n
fY:
	w1 = 0 - w0
	goto fZ
fW:
	yG = m.Env.PyNumber_Add(m, U, bM)
	a = m.M
	be = yG
	goto n
fU:
	kp = 0 - ko
	goto fV
fm:
	kB = 20
	goto fn
fG:
	yY = *(*int32)(unsafe.Add(a, uint32(g)+28))
	yZ = int32(*(*uint8)(unsafe.Add(a, uint32(yY))))
	ct = yZ
	goto I
fH:
	kD = 20
	goto fI
fC:
	y2 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	kF = y2
	goto fF
fD:
	kE = 20
	goto fE
fB:
	if kH == 0 {
		goto ce
	}
	goto au
fx:
	aH = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aH
	if aH != 0 {
		goto f0
	}
	aI = o
	aJ = fJ
	aK = 159
	aL = d
	aM = g
	goto e
fz:
	fS = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	kJ = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < kJ {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = kJ + 1
f1:
	kK = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < kK {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(fT))) = kK + 1
f2:
	fU = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fT
	fV = 2
	fW = b + 224
	kL = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < kL {
		d7 = fW
		d8 = fV
		goto ay
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = kM
	if kM != 0 {
		d7 = fW
		d8 = fV
		goto ay
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
	d7 = fW
	d8 = fV
	goto ay
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	kS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	zb = m.G27
	zc = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(zc)+uint32(_consts[224])))
	if kS != zb {
		goto f3
	}
	fY = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if fY&1 == 0 {
		goto f4
	}
	kT = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < kT {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = kT + 1
f5:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cu
	goto cj
o:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bN
	if bN != 0 {
		goto cj
	}
	goto ch
f6:
	kW = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if kU != 0 {
		goto f7
	}
	kX = kW
f8:
	zl = m.Env.PyLong_FromLong(m, kX+1)
	a = m.M
	bN = zl
	goto o
f3:
	zi = m.G25
	if kS != zi {
		goto f9
	}
	HX = *(*float64)(unsafe.Add(a, uint32(o)+8))
	zj = m.Env.PyFloat_FromDouble(m, base.F64_add(HX, float64(1)))
	a = m.M
	bN = zj
	goto o
f4:
	kU = fY & 2
	kV = int32(uint32(fY) >> 3)
	if kV == 1 {
		goto f6
	}
	if kV != 2 {
		goto ga
	}
	Hv = int64(*(*uint32)(unsafe.Add(a, uint32(o)+16)))
	Hw = int64(*(*uint32)(unsafe.Add(a, uint32(o)+12)))
	w2 = Hv<<30 | Hw
	if kU != 0 {
		goto gb
	}
	w3 = w2
gc:
	zd = m.Env.PyLong_FromLongLong(m, w3+1)
	a = m.M
	bN = zd
	goto o
ga:
	ze = m.G27
	zf = *(*int32)(unsafe.Add(a, uint32(ze)+48))
	zg = *(*int32)(unsafe.Add(a, uint32(zf)))
	zh = m.T0[zg].(func(*base.Module, int32, int32) int32)(m, o, cu)
	a = m.M
	bN = zh
	goto o
gb:
	w3 = 0 - w2
	goto gc
f9:
	zk = m.Env.PyNumber_Add(m, o, cu)
	a = m.M
	bN = zk
	goto o
f7:
	kX = 0 - kW
	goto f8
f0:
	kY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kY {
		goto cw
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = kZ
	if kZ != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	zm = m.G5
	if l3 != zm {
		goto gd
	}
	bg = aH
ge:
	ld = *(*int32)(unsafe.Add(a, uint32(o)+4))
	zs = m.G27
	zt = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(zt)+uint32(_consts[224])))
	if ld != zs {
		goto gf
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if f5&1 == 0 {
		goto gg
	}
	le = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < le {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = le + 1
gh:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cv
	goto cl
gd:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	k0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < k0 {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = k0 + 1
gi:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = l3
	zn = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	zo = m.G32
	if zn == zo {
		goto gj
	}
	ea = b + 228
	eb = -2147483647
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aH
	zp = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = zp
	zq = *(*int32)(unsafe.Add(a, uint32(b)+268))
	zr = Fn12411(m, zq, ea, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = zr
	ec = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if ec == 0 {
		goto aE
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < k5 {
		goto aE
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = k6
	if k6 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
aE:
	k7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = k7
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	k8 = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < k8 {
		goto cx
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = k9
	if k9 != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	la = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if la != 0 {
		goto gk
	}
	ed = 0
	p = j
	l = b
	q = o
	n = k7
	r = c
	A = 161
	s = aH
	t = ed
	u = ed
	v = ed
	w = ed
	x = g
	y = f
	z = h
	goto a
gj:
	fZ = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	k1 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < k1 {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = k1 + 1
gl:
	k2 = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < k2 {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(f0))) = k2 + 1
gm:
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = f0
	f2 = 2
	f3 = b + 224
	k3 = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < k3 {
		ea = f3
		eb = f2
		goto aD
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = k4
	if k4 != 0 {
		ea = f3
		eb = f2
		goto aD
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
	ea = f3
	eb = f2
	goto aD
gk:
	lb = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < lb {
		goto cy
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = lc
	if lc != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	bg = la
	goto ge
p:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bO
	if bO != 0 {
		goto cl
	}
	goto ck
gn:
	lh = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if lf != 0 {
		goto gp
	}
	li = lh
gq:
	zC = m.Env.PyLong_FromLong(m, li+1)
	a = m.M
	bO = zC
	goto p
gf:
	zz = m.G25
	if ld != zz {
		goto gr
	}
	HY = *(*float64)(unsafe.Add(a, uint32(o)+8))
	zA = m.Env.PyFloat_FromDouble(m, base.F64_add(HY, float64(1)))
	a = m.M
	bO = zA
	goto p
gg:
	lf = f5 & 2
	lg = int32(uint32(f5) >> 3)
	if lg == 1 {
		goto gn
	}
	if lg != 2 {
		goto gs
	}
	Hx = int64(*(*uint32)(unsafe.Add(a, uint32(o)+16)))
	Hy = int64(*(*uint32)(unsafe.Add(a, uint32(o)+12)))
	w4 = Hx<<30 | Hy
	if lf != 0 {
		goto gt
	}
	w5 = w4
gu:
	zu = m.Env.PyLong_FromLongLong(m, w5+1)
	a = m.M
	bO = zu
	goto p
gs:
	zv = m.G27
	zw = *(*int32)(unsafe.Add(a, uint32(zv)+48))
	zx = *(*int32)(unsafe.Add(a, uint32(zw)))
	zy = m.T0[zx].(func(*base.Module, int32, int32) int32)(m, o, cv)
	a = m.M
	bO = zy
	goto p
gt:
	w5 = 0 - w4
	goto gu
gr:
	zB = m.Env.PyNumber_Add(m, o, cv)
	a = m.M
	bO = zB
	goto p
gp:
	li = 0 - lh
	goto gq
fo:
	lB = 0
	zT = m.Env.PyObject_RichCompare(m, g, lv, int32(3))
	a = m.M
	lC = Fn12491(m, zT)
	a = m.M
	if lB <= lC {
		goto gv
	}
	aI = o
	aJ = lB
	aK = 163
	aL = d
	aM = g
	goto e
fq:
	if ge == 0 {
		goto gw
	}
	if cy&64 != 0 {
		goto gx
	}
	lz = 28
gy:
	lA = g + lz
gz:
	zS = *(*int32)(unsafe.Add(a, uint32(lA)))
	cz = zS
	goto J
fr:
	zP = *(*int32)(unsafe.Add(a, uint32(g)+28))
	zQ = int32(*(*uint16)(unsafe.Add(a, uint32(zP))))
	cz = zQ
	goto J
fp:
	if ge == 0 {
		goto gA
	}
	if cy&64 != 0 {
		goto gB
	}
	ly = 28
gC:
	zM = int32(*(*uint8)(unsafe.Add(a, uint32(g+ly))))
	cz = zM
	goto J
fs:
	lx = 20
	goto ft
gA:
	zN = *(*int32)(unsafe.Add(a, uint32(g)+28))
	zO = int32(*(*uint8)(unsafe.Add(a, uint32(zN))))
	cz = zO
	goto J
gB:
	ly = 20
	goto gC
gw:
	zR = *(*int32)(unsafe.Add(a, uint32(g)+28))
	lA = zR
	goto gz
gx:
	lz = 20
	goto gy
gv:
	if lC == 0 {
		P = o
		bP = g
		goto G
	}
	goto av
fu:
	gh = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	lD = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < lD {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(gh))) = lD + 1
gD:
	lE = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < lE {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(gi))) = lE + 1
gE:
	gj = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gi
	gk = 4
	gl = b + 224
	lF = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < lF {
		eg = gl
		eh = gk
		goto aw
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = lG
	if lG != 0 {
		eg = gl
		eh = gk
		goto aw
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
	eg = gl
	eh = gk
	goto aw
q:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bh
	if bh != 0 {
		me = bh
		goto eE
	}
	aI = P
	aJ = 0
	aK = 166
	aL = d
	aM = bP
	goto e
gF:
	lY = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if lW != 0 {
		goto gG
	}
	lZ = lY
gH:
	Ae = m.Env.PyLong_FromLong(m, lZ+1)
	a = m.M
	bh = Ae
	goto q
eB:
	Ab = m.G25
	if lU != Ab {
		goto gI
	}
	HZ = *(*float64)(unsafe.Add(a, uint32(P)+8))
	Ac = m.Env.PyFloat_FromDouble(m, base.F64_add(HZ, float64(1)))
	a = m.M
	bh = Ac
	goto q
eC:
	lW = gv & 2
	lX = int32(uint32(gv) >> 3)
	if lX == 1 {
		goto gF
	}
	if lX != 2 {
		goto gJ
	}
	Hz = int64(*(*uint32)(unsafe.Add(a, uint32(P)+16)))
	HA = int64(*(*uint32)(unsafe.Add(a, uint32(P)+12)))
	w6 = Hz<<30 | HA
	if lW != 0 {
		goto gK
	}
	w7 = w6
gL:
	z6 = m.Env.PyLong_FromLongLong(m, w7+1)
	a = m.M
	bh = z6
	goto q
gJ:
	z7 = m.G27
	z8 = *(*int32)(unsafe.Add(a, uint32(z7)+48))
	z9 = *(*int32)(unsafe.Add(a, uint32(z8)))
	Aa = m.T0[z9].(func(*base.Module, int32, int32) int32)(m, P, bQ)
	a = m.M
	bh = Aa
	goto q
gK:
	w7 = 0 - w6
	goto gL
gI:
	Ad = m.Env.PyNumber_InPlaceAdd(m, P, bQ)
	a = m.M
	bh = Ad
	goto q
gG:
	lZ = 0 - lY
	goto gH
l:
	p = j
	l = b
	q = ap
	n = dM
	r = c
	A = dN
	s = d
	t = e
	u = D
	v = ao
	w = 0
	x = C
	y = f
	z = h
	goto a
cz:
	p = j
	l = b
	q = J
	n = wl
	r = c
	A = 172
	s = d
	t = e
	u = D
	v = E
	w = 0
	x = C
	y = f
	z = h
	goto a
cA:
	p = j
	l = b
	q = J
	n = 0
	r = c
	A = wj
	s = d
	t = e
	u = D
	v = E
	w = wk
	x = C
	y = f
	z = h
	goto a
d:
	p = j
	l = b
	q = aC
	n = aD
	r = c
	A = aE
	s = d
	t = e
	u = D
	v = E
	w = 0
	x = C
	y = f
	z = h
	goto a
K:
	wc = *(*int32)(unsafe.Add(a, uint32(bm)+92))
	ft = *(*int32)(unsafe.Add(a, uint32(wc)))
	*(*int32)(unsafe.Add(a, uint32(wc))) = bo
	if ft == 0 {
		goto aF
	}
	wd = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < wd {
		goto aF
	}
	we = wd + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = we
	if we != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
aF:
	if W == 0 {
		goto aG
	}
	wf = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < wf {
		goto aG
	}
	wg = wf + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = wg
	if wg != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aG:
	dL = 0
	if ai == dL {
		aC = S
		aD = dL
		aE = al
		goto d
	}
	wh = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < wh {
		aC = S
		aD = dL
		aE = al
		goto d
	}
	wi = wh + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = wi
	if wi != 0 {
		aC = S
		aD = dL
		aE = al
		goto d
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	aC = S
	aD = dL
	aE = al
	goto d
r:
	u2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = u2
	fj = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if fj == u2 {
		goto aH
	}
	u3 = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < u3 {
		goto aH
	}
	u4 = u3 + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = u4
	if u4 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
aH:
	u5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = u5
	fk = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if fk == u5 {
		goto aI
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < u6 {
		goto aI
	}
	u7 = u6 + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = u7
	if u7 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
aI:
	u8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = u8
	if aY == u8 {
		goto aJ
	}
	u9 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < u9 {
		goto aJ
	}
	va = u9 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = va
	if va != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aJ:
	vb = *(*int32)(unsafe.Add(a, uint32(eE)+88))
	GR = m.G15
	fl = 187
	if vb == 0 {
		a1 = fl
		goto L
	}
	bG = *(*int32)(unsafe.Add(a, uint32(vb)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(GR)))
	if bG == aZ {
		goto aK
	}
	GS = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	vc = *(*int32)(unsafe.Add(a, uint32(GS)+84))
	if vc&67108864 == 0 {
		goto gM
	}
	GT = Fn12419(m, bG, aZ)
	a = m.M
	i5 = GT
cB:
	if i5 == 0 {
		a1 = fl
		goto L
	}
aK:
	vh = m.G1
	Fn12399(m, vh+14465, 187, vh+2383)
	a = m.M
	Fn12400(m, eE, b+260, b+264, b+268)
	a = m.M
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	vi = *(*int32)(unsafe.Add(a, uint32(i6)))
	if 1073741823 < vi {
		a0 = i6
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(i6))) = vi + 1
	G3 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	a0 = G3
gN:
	vj = m.G1
	G4 = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[226])))
	i7 = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[229])))
	G6 = *(*int32)(unsafe.Add(a, uint32(i7)+12))
	dC = m.Env.X_PyDict_GetItem_KnownHash(m, G4, i7, G6)
	a = m.M
	if dC == 0 {
		goto gO
	}
	vk = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < vk {
		as = dC
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = vk + 1
	as = dC
cC:
	vn = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	Hb = m.G15
	if vn != Hb {
		goto gP
	}
	fm = *(*int32)(unsafe.Add(a, uint32(a0)+36))
	vo = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < vo {
		cf = fm
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = vo + 1
	cf = fm
cD:
	Hf = *(*int32)(unsafe.Add(a, uint32(as)+4))
	Hg = m.G32
	if Hf == Hg {
		goto gQ
	}
	dD = as
	vv = -2147483645
	vw = bR
	cg = 0
gR:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = c
	Hh = m.G1
	Hi = *(*int32)(unsafe.Add(a, uint32(Hh)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Hi
	dE = Fn12411(m, dD, vw, vv)
	a = m.M
	if cg == 0 {
		goto aL
	}
	vx = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < vx {
		goto aL
	}
	vy = vx + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = vy
	if vy != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
aL:
	vz = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < vz {
		goto cE
	}
	vA = vz + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = vA
	if vA != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
cE:
	vB = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < vB {
		goto cF
	}
	vC = vB + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = vC
	if vC != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
cF:
	dF = 0
	if dE == dF {
		at = dF
		goto i
	}
	Hj = m.G5
	Fn12486(m, dE, Hj)
	a = m.M
	vD = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < vD {
		at = dF
		goto i
	}
	vE = vD + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = vE
	if vE != 0 {
		at = dF
		goto i
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
	at = dF
i:
	dG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fn
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fn
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fn
	if at == fn {
		goto aM
	}
	vF = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < vF {
		goto aM
	}
	vG = vF + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = vG
	if vG != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aM:
	vH = *(*int32)(unsafe.Add(a, uint32(dG)+92))
	aB = *(*int32)(unsafe.Add(a, uint32(vH)))
	vI = 0
	*(*int32)(unsafe.Add(a, uint32(vH))) = vI
	if aB == vI {
		goto gS
	}
	Hk = m.G5
	if aB != Hk {
		goto gT
	}
gS:
	vJ = 0
	if aB == vJ {
		goto aN
	}
	vK = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < vK {
		goto aN
	}
	vL = vK + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = vL
	if vL != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aN:
	vO = 0
	dI = vO
	vP = vJ
	dJ = vO
gU:
	Fn12400(m, dG, b+256, b+252, b+248)
	a = m.M
	vQ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < vQ {
		goto cG
	}
	vR = vQ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = vR
	if vR != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
cG:
	vS = *(*int32)(unsafe.Add(a, uint32(dG)+92))
	fo = *(*int32)(unsafe.Add(a, uint32(vS)))
	*(*int32)(unsafe.Add(a, uint32(vS))) = vP
	if fo == 0 {
		goto aO
	}
	vT = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < vT {
		goto aO
	}
	vU = vT + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = vU
	if vU != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
aO:
	if dI == 0 {
		goto aP
	}
	vV = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < vV {
		goto aP
	}
	vW = vV + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = vW
	if vW != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
aP:
	if dJ == 0 {
		goto aQ
	}
	vX = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < vX {
		goto aQ
	}
	vY = vX + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = vY
	if vY != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
aQ:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+248))
	fp = *(*int32)(unsafe.Add(a, uint32(b)+256))
	fq = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if fq == 0 {
		goto cH
	}
	Hl = *(*int32)(unsafe.Add(a, uint32(fq)+20))
	if Hl == ch {
		goto cH
	}
	Hm = m.Env.PyException_SetTraceback(m, fq, ch)
	a = m.M
cH:
	fr = *(*int32)(unsafe.Add(a, uint32(dG)+88))
	*(*int32)(unsafe.Add(a, uint32(dG)+88)) = fq
	if fr == 0 {
		goto aR
	}
	vZ = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < vZ {
		goto aR
	}
	v0 = vZ + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = v0
	if v0 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
aR:
	if fp == 0 {
		goto aS
	}
	v1 = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < v1 {
		goto aS
	}
	v2 = v1 + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = v2
	if v2 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
aS:
	if ch == 0 {
		goto aT
	}
	v3 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < v3 {
		goto aT
	}
	v4 = v3 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = v4
	if v4 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aT:
	jd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = jd
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = jd
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = jd
	a1 = 189
L:
	v5 = *(*int32)(unsafe.Add(a, uint32(eE)+92))
	fs = *(*int32)(unsafe.Add(a, uint32(v5)))
	*(*int32)(unsafe.Add(a, uint32(v5))) = b3
	if fs == 0 {
		goto aU
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < v6 {
		goto aU
	}
	v7 = v6 + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = v7
	if v7 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
aU:
	if ax == 0 {
		goto aV
	}
	v8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < v8 {
		goto aV
	}
	v9 = v8 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = v9
	if v9 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aV:
	dK = 0
	if ay == dK {
		aC = T
		aD = dK
		aE = a1
		goto d
	}
	wa = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < wa {
		aC = T
		aD = dK
		aE = a1
		goto d
	}
	wb = wa + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = wb
	if wb != 0 {
		aC = T
		aD = dK
		aE = a1
		goto d
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	p = j
	l = b
	q = T
	n = dK
	r = c
	A = a1
	s = d
	t = e
	u = D
	v = E
	w = 0
	x = C
	y = f
	z = h
	goto a
g:
	fi = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if fi == 0 {
		aY = ar
		goto r
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < u0 {
		aY = ar
		goto r
	}
	u1 = u0 + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = u1
	if u1 != 0 {
		aY = ar
		goto r
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
	aY = ar
	goto r
s:
	p = j
	l = b
	q = dx
	n = dy
	r = c
	A = dz
	s = d
	t = dA
	u = aq
	v = E
	w = 0
	x = dB
	y = f
	z = h
	goto a
M:
	uT = *(*int32)(unsafe.Add(a, uint32(bu)+92))
	fh = *(*int32)(unsafe.Add(a, uint32(uT)))
	*(*int32)(unsafe.Add(a, uint32(uT))) = bw
	if fh == 0 {
		goto aW
	}
	uU = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < uU {
		goto aW
	}
	uV = uU + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = uV
	if uV != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
aW:
	if X == 0 {
		goto aX
	}
	uW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < uW {
		goto aX
	}
	uX = uW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = uX
	if uX != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aX:
	i1 = 0
	if ak == i1 {
		goto aY
	}
	uY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < uY {
		goto aY
	}
	uZ = uY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = uZ
	if uZ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	dx = aU
	dy = i1
	dz = eS
	dA = e
	dB = by
	goto s
b:
	p = j
	l = b
	q = ab
	n = ac
	r = c
	A = ad
	s = ae
	t = af
	u = aq
	v = E
	w = 0
	x = i
	y = f
	z = h
	goto a
aZ:
	GH = m.G5
	if l4 == GH {
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	uq = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < uq {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = uq + 1
gW:
	GI = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	GJ = m.G32
	if GI == GJ {
		goto gX
	}
	fc = -2147483647
	bD = l4
	fd = av
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	GK = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = GK
	bE = Fn12411(m, bD, fd, fc)
	a = m.M
	GL = *(*int32)(unsafe.Add(a, uint32(b)+268))
	Fn12386(m, GL)
	a = m.M
	iT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = iT
	uv = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < uv {
		goto cI
	}
	uw = uv + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = uw
	if uw != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
cI:
	if bE != 0 {
		goto gY
	}
	ab = k
	ac = iT
	ad = 214
	ae = d
	af = e
	goto b
N:
	Gx = m.G1
	Gy = *(*int32)(unsafe.Add(a, uint32(Gx)+uint32(_consts[229])))
	ud = Fn12403(m, Gy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ud
	iH = 0
	e9 = 203
	if ud == iH {
		ab = k
		ac = iH
		ad = e9
		ae = d
		af = e
		goto b
	}
	Gz = m.G1
	GA = *(*int32)(unsafe.Add(a, uint32(Gz)+uint32(_consts[224])))
	dp = Fn12497(m, k, GA, 1)
	a = m.M
	if dp == 0 {
		ab = k
		ac = iH
		ad = e9
		ae = d
		af = e
		goto b
	}
	iI = *(*int32)(unsafe.Add(a, uint32(b)+260))
	GB = *(*int32)(unsafe.Add(a, uint32(iI)+4))
	GC = m.G32
	if GB == GC {
		goto gZ
	}
	fa = -2147483645
	dr = 0
	fb = bR
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dr
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = c
	GD = m.G1
	GE = *(*int32)(unsafe.Add(a, uint32(GD)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = GE
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dp
	GF = *(*int32)(unsafe.Add(a, uint32(b)+260))
	GG = Fn12411(m, GF, fb, fa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = GG
	Fn12386(m, dr)
	a = m.M
	ui = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < ui {
		goto cJ
	}
	uj = ui + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = uj
	if uj != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
cJ:
	iN = *(*int32)(unsafe.Add(a, uint32(b)+260))
	uk = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < uk {
		goto cK
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(iN))) = ul
	if ul != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, iN)
	a = m.M
cK:
	iO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = iO
	um = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if um == iO {
		ab = k
		ac = iO
		ad = e9
		ae = d
		af = e
		goto b
	}
	un = 0
	Fn12486(m, um, un)
	a = m.M
	iP = *(*int32)(unsafe.Add(a, uint32(b)+268))
	uo = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < uo {
		goto cL
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(iP))) = up
	if up != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, iP)
	a = m.M
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	ab = k
	ac = un
	ad = e9
	ae = d
	af = e
	goto b
cM:
	ab = k
	ac = e0
	ad = 205
	ae = d
	af = Y
	goto b
c:
	dx = de
	dy = Z
	dz = aa
	dA = Y
	dB = B
	goto s
a2:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = e5
	Gm = m.G1
	Gn = *(*int32)(unsafe.Add(a, uint32(Gm)+uint32(_consts[229])))
	t2 = Fn12403(m, Gn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = t2
	dm = 211
	if t2 == e5 {
		Z = e5
		aa = dm
		goto c
	}
	Go = m.G1
	Gp = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[224])))
	dn = Fn12497(m, de, Gp, 1)
	a = m.M
	if dn != 0 {
		goto g0
	}
	Z = e5
	aa = 212
	goto c
a3:
	is = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = is
	Gd = m.G1
	Ge = *(*int32)(unsafe.Add(a, uint32(Gd)+uint32(_consts[229])))
	dj = Fn12403(m, Ge)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dj
	dk = 210
	if dj == is {
		Z = is
		aa = dk
		goto c
	}
	Gf = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	Gg = m.G32
	if Gf != Gg {
		e2 = -2147483645
		e3 = bR
		goto a4
	}
	it = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	tS = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < tS {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(it))) = tS + 1
g1:
	tT = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < tT {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(iu))) = tT + 1
g2:
	iv = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = iu
	iw = 4
	ix = b + 224
	tU = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < tU {
		e2 = iw
		e3 = ix
		goto a4
	}
	tV = tU + -1
	*(*int32)(unsafe.Add(a, uint32(iv))) = tV
	if tV != 0 {
		e2 = iw
		e3 = ix
		goto a4
	}
	m.Env.X_Py_Dealloc(m, iv)
	a = m.M
	e2 = iw
	e3 = ix
a4:
	Gh = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = Gh
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = c
	Gi = m.G1
	Gj = *(*int32)(unsafe.Add(a, uint32(Gi)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Gj
	Gk = *(*int32)(unsafe.Add(a, uint32(b)+260))
	dl = Fn12411(m, Gk, e3, e2)
	a = m.M
	Gl = *(*int32)(unsafe.Add(a, uint32(b)+268))
	Fn12386(m, Gl)
	a = m.M
	tW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = tW
	iy = *(*int32)(unsafe.Add(a, uint32(b)+260))
	tX = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < tX {
		goto cN
	}
	tY = tX + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = tY
	if tY != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, iy)
	a = m.M
cN:
	tZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = tZ
	if dl == tZ {
		Z = tW
		aa = dk
		goto c
	}
	e4 = 0
	Fn12486(m, dl, e4)
	a = m.M
	t0 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < t0 {
		Z = e4
		aa = dk
		goto c
	}
	t1 = t0 + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = t1
	if t1 != 0 {
		Z = e4
		aa = dk
		goto c
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
	Z = e4
	aa = dk
	goto c
g3:
	FZ = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(FZ)+uint32(_consts[228])))
	if B == tI {
		goto a3
	}
	F0 = m.G5
	if B == F0 {
		goto a2
	}
	F1 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	F2 = m.G33
	if F1 != F2 {
		goto g4
	}
	F3 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if F3 != 1 {
		goto g5
	}
	dh = *(*int32)(unsafe.Add(a, uint32(B)+16))
	ir = dh & 32
	tJ = int32(uint32(dh)>>2) & 7
	if tJ == 1 {
		goto g6
	}
	if tJ != 2 {
		goto g7
	}
	if ir == 0 {
		goto g8
	}
	if dh&64 != 0 {
		goto g9
	}
	tK = 28
ha:
	F4 = int32(*(*uint16)(unsafe.Add(a, uint32(B+tK))))
	di = F4
O:
	if di == 125 {
		tO = 2
		goto hb
	}
g5:
	tO = 3
hb:
	tR = base.B2i32(2 == tO)
hc:
	if tR == 0 {
		goto a2
	}
	goto a3
eG:
	mk = m.Env.PyErr_Occurred(m)
	a = m.M
	if mk == 0 {
		goto cO
	}
	Ah = m.G20
	Ai = *(*int32)(unsafe.Add(a, uint32(Ah)))
	Aj = m.Env.PyErr_GivenExceptionMatches(m, mk, Ai)
	a = m.M
	if Aj != 0 {
		goto hd
	}
	ml = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ml
	mm = ml
he:
	dM = mm
	dN = 168
	goto l
cO:
	gy = Fn12421(m, gx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gy
	if gy != 0 {
		ej = gy
		goto eI
	}
	mm = 0
	goto he
hd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cO
eM:
	ah = m.Env.PyObject_GetIter(m, aw)
	a = m.M
	if ah == 0 {
		dM = cD
		dN = aN
		goto l
	}
	gL = *(*int32)(unsafe.Add(a, uint32(b)+268))
	mI = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < mI {
		goto cP
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(gL))) = mJ
	if mJ != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
cP:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gM
	Az = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(Az)+112))
	gO = m.T0[gN].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gO
	if gO == gM {
		mL = gM
		goto hf
	}
	mK = m.T0[gN].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = mK
	if mK != 0 {
		goto hg
	}
	mL = 1
hf:
	mM = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < mM {
		goto cQ
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = mN
	if mN != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
cQ:
	mO = 0
	AA = Fn12489(m)
	a = m.M
	if AA != 0 {
		dM = mO
		dN = aN
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = mL
	mP = m.G1
	if gO != 0 {
		goto hh
	}
	mQ = 29282
hi:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mP + mQ
	AB = m.G34
	AC = *(*int32)(unsafe.Add(a, uint32(AB)))
	AD = m.Env.PyErr_Format(m, AC, mP+56032, b+144)
	a = m.M
	p = j
	l = b
	q = ap
	n = mO
	r = c
	A = aN
	s = d
	t = e
	u = D
	v = ao
	w = 0
	x = C
	y = f
	z = h
	goto a
hj:
	gI = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gI
	mE = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < mE {
		goto hk
	}
	*(*int32)(unsafe.Add(a, uint32(gI))) = mE + 1
hk:
	gJ = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gJ
	mF = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < mF {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(gJ))) = mF + 1
	goto b6
b5:
	if cE < 3 {
		goto hl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	As = m.G1
	At = m.G34
	Au = *(*int32)(unsafe.Add(a, uint32(At)))
	Av = m.Env.PyErr_Format(m, Au, As+107293, b+112)
	a = m.M
	p = j
	l = b
	q = ap
	n = cD
	r = c
	A = aN
	s = d
	t = e
	u = D
	v = ao
	w = 0
	x = C
	y = f
	z = h
	goto a
eL:
	mB = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if mB == 2 {
		goto hj
	}
	cE = mB
	goto b5
hl:
	gH = 0
	if cE < gH {
		dM = gH
		dN = aN
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cE
	mC = m.G1
	if cE != 0 {
		goto hm
	}
	mD = 29282
hn:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = mC + mD
	Aw = m.G34
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)))
	Ay = m.Env.PyErr_Format(m, Ax, mC+56032, b+128)
	a = m.M
	p = j
	l = b
	q = ap
	n = gH
	r = c
	A = aN
	s = d
	t = e
	u = D
	v = ao
	w = 0
	x = C
	y = f
	z = h
	goto a
hm:
	mD = 107829
	goto hn
hg:
	mR = 0
	AE = m.T0[gN].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	AF = Fn12490(m, AE)
	a = m.M
	if mR <= AF {
		goto ho
	}
	p = j
	l = b
	q = ap
	n = ah
	r = c
	A = aN
	s = d
	t = e
	u = D
	v = ao
	w = mR
	x = C
	y = f
	z = h
	goto a
hh:
	mQ = 107829
	goto hi
ho:
	mS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < mS {
		goto ap
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = mT
	if mT != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto ap
eQ:
	gP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	mZ = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < mZ {
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(gP))) = mZ + 1
hp:
	m0 = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < m0 {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(gQ))) = m0 + 1
hq:
	gR = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gQ
	gS = 3
	gT = b + 224
	m1 = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < m1 {
		en = gS
		eo = gT
		goto ar
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = m2
	if m2 != 0 {
		en = gS
		eo = gT
		goto ar
	}
	m.Env.X_Py_Dealloc(m, gR)
	a = m.M
	en = gS
	eo = gT
	goto ar
eR:
	m7 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < m7 {
		goto cR
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = m8
	if m8 != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	m9 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	AL = m.G27
	AM = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[224])))
	if m9 != AL {
		goto hr
	}
	gV = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if gV&1 == 0 {
		goto hs
	}
	na = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < na {
		goto ht
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = na + 1
ht:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bT
	nf = bT
hu:
	ng = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(ng)+56))
	if gW == 0 {
		goto cS
	}
	AW = *(*int32)(unsafe.Add(a, uint32(gW)+4))
	if AW == 0 {
		goto cS
	}
	AX = m.G5
	cG = m.Env.PySlice_New(m, J, nf, AX)
	a = m.M
	if cG == 0 {
		goto cT
	}
	AY = *(*int32)(unsafe.Add(a, uint32(gW)+4))
	nh = m.T0[AY].(func(*base.Module, int32, int32) int32)(m, c, cG)
	a = m.M
	ni = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ni {
		goto cU
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = nj
	if nj != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = nh
	nk = 172
	if nh != 0 {
		goto hv
	}
	p = j
	l = b
	q = J
	n = cF
	r = c
	A = nk
	s = d
	t = e
	u = D
	v = E
	w = 0
	x = C
	y = f
	z = h
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bi
	if bi == 0 {
		wl = cF
		goto cz
	}
	nf = bi
	goto hu
hw:
	nd = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if nb != 0 {
		goto hx
	}
	ne = nd
hy:
	AV = m.Env.PyLong_FromLong(m, ne+1)
	a = m.M
	bi = AV
	goto t
hr:
	AS = m.G25
	if m9 != AS {
		goto hz
	}
	H0 = *(*float64)(unsafe.Add(a, uint32(J)+8))
	AT = m.Env.PyFloat_FromDouble(m, base.F64_add(H0, float64(1)))
	a = m.M
	bi = AT
	goto t
hs:
	nb = gV & 2
	nc = int32(uint32(gV) >> 3)
	if nc == 1 {
		goto hw
	}
	if nc != 2 {
		goto hA
	}
	HB = int64(*(*uint32)(unsafe.Add(a, uint32(J)+16)))
	HC = int64(*(*uint32)(unsafe.Add(a, uint32(J)+12)))
	w8 = HB<<30 | HC
	if nb != 0 {
		goto hB
	}
	w9 = w8
hC:
	AN = m.Env.PyLong_FromLongLong(m, w9+1)
	a = m.M
	bi = AN
	goto t
hA:
	AO = m.G27
	AP = *(*int32)(unsafe.Add(a, uint32(AO)+48))
	AQ = *(*int32)(unsafe.Add(a, uint32(AP)))
	AR = m.T0[AQ].(func(*base.Module, int32, int32) int32)(m, J, bT)
	a = m.M
	bi = AR
	goto t
hB:
	w9 = 0 - w8
	goto hC
hz:
	AU = m.Env.PyNumber_Add(m, J, bT)
	a = m.M
	bi = AU
	goto t
hx:
	ne = 0 - nd
	goto hy
hv:
	gX = *(*int32)(unsafe.Add(a, uint32(b)+268))
	nm = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < nm {
		goto cV
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = nn
	if nn != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	A4 = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(b)+264))
	no = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[235])))
	if Q != no {
		goto hD
	}
	aO = Q
	bU = 1
u:
	nx = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < nx {
		goto cW
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ny
	if ny != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	if bU != 0 {
		V = J
		goto cX
	}
	nz = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < nz {
		goto hE
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = nz + 1
hE:
	Bi = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	Bj = m.G32
	if Bi == Bj {
		goto hF
	}
	aP = 0
	bj = l6
	eq = av
	er = -2147483646
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aP
	Bk = Fn12411(m, bj, eq, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = Bk
	if aP == 0 {
		goto a6
	}
	nE = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < nE {
		goto a6
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = nF
	if nF != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
a6:
	nG = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < nG {
		goto cY
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = nH
	if nH != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
cY:
	nI = 173
	cL = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cL != 0 {
		goto hG
	}
	nJ = 0
	p = j
	l = b
	q = J
	n = nJ
	r = c
	A = nI
	s = d
	t = e
	u = D
	v = E
	w = nJ
	x = C
	y = f
	z = h
	goto a
cT:
	nl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = nl
	wl = nl
	goto cz
cS:
	AZ = *(*int32)(unsafe.Add(a, uint32(ng)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = AZ
	A0 = m.G1
	A1 = m.G16
	A2 = *(*int32)(unsafe.Add(a, uint32(A1)))
	A3 = m.Env.PyErr_Format(m, A2, A0+72129, b+16)
	a = m.M
	goto cT
hD:
	gY = 0
	np = m.G5
	if Q == np {
		aO = np
		bU = gY
		goto u
	}
	A5 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	A6 = m.G33
	if A5 != A6 {
		goto hH
	}
	A7 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if A7 != 1 {
		aO = Q
		bU = gY
		goto u
	}
	cH = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	gZ = cH & 32
	nq = int32(uint32(cH)>>2) & 7
	if nq == 1 {
		goto hI
	}
	if nq != 2 {
		goto hJ
	}
	if gZ == 0 {
		goto hK
	}
	if cH&64 != 0 {
		goto hL
	}
	nr = 28
hM:
	A8 = int32(*(*uint16)(unsafe.Add(a, uint32(Q+nr))))
	cI = A8
P:
	if cI != 58 {
		aO = Q
		bU = gY
		goto u
	}
	aO = Q
	bU = 1
	goto u
hH:
	nv = 0
	Bg = m.Env.PyObject_RichCompare(m, Q, no, int32(3))
	a = m.M
	nw = Fn12491(m, Bg)
	a = m.M
	if nw < nv {
		wj = nk
		wk = nv
		goto cA
	}
	Bh = *(*int32)(unsafe.Add(a, uint32(b)+264))
	aO = Bh
	bU = base.B2i32(nw == 0)
	goto u
hJ:
	if gZ == 0 {
		goto hN
	}
	if cH&64 != 0 {
		goto hO
	}
	nt = 28
hP:
	nu = Q + nt
hQ:
	Bf = *(*int32)(unsafe.Add(a, uint32(nu)))
	cI = Bf
	goto P
hK:
	Bc = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	Bd = int32(*(*uint16)(unsafe.Add(a, uint32(Bc))))
	cI = Bd
	goto P
hI:
	if gZ == 0 {
		goto hR
	}
	if cH&64 != 0 {
		goto hS
	}
	ns = 28
hT:
	A9 = int32(*(*uint8)(unsafe.Add(a, uint32(Q+ns))))
	cI = A9
	goto P
hL:
	nr = 20
	goto hM
hR:
	Ba = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	Bb = int32(*(*uint8)(unsafe.Add(a, uint32(Ba))))
	cI = Bb
	goto P
hS:
	ns = 20
	goto hT
hN:
	Be = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	nu = Be
	goto hQ
hO:
	nt = 20
	goto hP
cZ:
	oB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < oB {
		goto c0
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = oC
	if oC != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	bm = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Ch = *(*int32)(unsafe.Add(a, uint32(bm)+92))
	hk = Ch
hU:
	bn = *(*int32)(unsafe.Add(a, uint32(hk)))
	if bn == 0 {
		goto hV
	}
	Ci = m.G5
	if bn != Ci {
		goto hW
	}
hV:
	oD = *(*int32)(unsafe.Add(a, uint32(hk)+4))
	if oD != 0 {
		hk = oD
		goto hU
	}
	hl = 0
	bo = hl
	ai = hl
	W = hl
hX:
	oG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oH = *(*int32)(unsafe.Add(a, uint32(oG)+52))
	oI = *(*int32)(unsafe.Add(a, uint32(oG)+56))
	if oI == 0 {
		goto c1
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+4))
	if oJ == 0 {
		goto c1
	}
	Ck = m.T0[oJ].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	cR = Ck
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cR
	oK = 179
	cS = 0
	if cR == cS {
		S = L
		al = oK
		am = cS
		goto h
	}
	oL = m.Env.PySequence_Contains(m, l7, cR)
	a = m.M
	if oL < 0 {
		S = L
		al = oK
		am = cS
		goto h
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b)+260))
	oM = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < oM {
		goto c3
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = oN
	if oN != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	if oL != 1 {
		b2 = L
		goto a7
	}
	oO = *(*int32)(unsafe.Add(a, uint32(L)+4))
	Co = m.G27
	Cp = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(Cp)+uint32(_consts[224])))
	if oO != Co {
		goto hY
	}
	ho = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if ho&1 == 0 {
		goto hZ
	}
	oP = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < oP {
		goto h0
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = oP + 1
h0:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bY
	H = bY
h1:
	oU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < oU {
		goto c4
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = oV
	if oV != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
c4:
	oW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = oW
	oX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+52))
	oZ = *(*int32)(unsafe.Add(a, uint32(oX)+56))
	if oZ == oW {
		goto c5
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+4))
	if o0 == 0 {
		goto c5
	}
	Cz = m.T0[o0].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	cT = Cz
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cT
	o1 = 181
	if cT != 0 {
		goto h2
	}
	S = H
	al = o1
	am = cS
h:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if ey == 0 {
		goto a8
	}
	pE = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < pE {
		goto a8
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = pF
	if pF != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
a8:
	pG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = pG
	ez = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if ez == pG {
		goto a9
	}
	pH = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < pH {
		goto a9
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = pI
	if pI != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
a9:
	pJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = pJ
	eA = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if eA == pJ {
		goto ba
	}
	pK = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < pK {
		goto ba
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = pL
	if pL != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
ba:
	pM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = pM
	if am == pM {
		goto bb
	}
	pN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < pN {
		goto bb
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = pO
	if pO != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bb:
	cX = *(*int32)(unsafe.Add(a, uint32(bm)+88))
	CV = m.G19
	if cX == 0 {
		goto K
	}
	br = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(CV)))
	if br != aS {
		goto h3
	}
	*(*int32)(unsafe.Add(a, uint32(bm)+88)) = 0
	eC = cX
h4:
	pV = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < pV {
		goto bc
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = pW
	if pW != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
bc:
	pX = *(*int32)(unsafe.Add(a, uint32(bm)+92))
	eD = *(*int32)(unsafe.Add(a, uint32(pX)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = bo
	if eD == 0 {
		goto bd
	}
	pY = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < pY {
		goto bd
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = pZ
	if pZ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
bd:
	if W == 0 {
		goto be
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < p0 {
		goto be
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = p1
	if p1 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
be:
	if ai == 0 {
		T = S
		goto j
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < p2 {
		T = S
		goto j
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = p3
	if p3 != 0 {
		T = S
		goto j
	}
	p4 = S
h5:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	T = p4
j:
	eE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	C6 = *(*int32)(unsafe.Add(a, uint32(eE)+92))
	hz = C6
h6:
	bs = *(*int32)(unsafe.Add(a, uint32(hz)))
	if bs == 0 {
		goto h7
	}
	C7 = m.G5
	if bs != C7 {
		goto h8
	}
h7:
	p5 = *(*int32)(unsafe.Add(a, uint32(hz)+4))
	if p5 != 0 {
		hz = p5
		goto h6
	}
	hA = 0
	b3 = hA
	ax = hA
	ay = hA
h9:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	p8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < p8 {
		goto ia
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = p8 + 1
ia:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = l2
	C9 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Da = m.G32
	if C9 != Da {
		eF = -2147483646
		eG = av
		goto bf
	}
	hC = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	p9 = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < p9 {
		goto ib
	}
	*(*int32)(unsafe.Add(a, uint32(hC))) = p9 + 1
ib:
	qa = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < qa {
		goto ic
	}
	*(*int32)(unsafe.Add(a, uint32(hD))) = qa + 1
ic:
	hE = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hD
	hF = 3
	hG = b + 224
	qb = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < qb {
		eF = hF
		eG = hG
		goto bf
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(hE))) = qc
	if qc != 0 {
		eF = hF
		eG = hG
		goto bf
	}
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
	eF = hF
	eG = hG
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	Db = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = Db
	Dc = *(*int32)(unsafe.Add(a, uint32(b)+268))
	Dd = Fn12411(m, Dc, eG, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = Dd
	eH = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if eH == 0 {
		goto bg
	}
	qd = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < qd {
		goto bg
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = qe
	if qe != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	hH = *(*int32)(unsafe.Add(a, uint32(b)+268))
	qf = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < qf {
		goto c7
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = qg
	if qg != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if az != 0 {
		goto id
	}
	aY = 0
	goto r
v:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bl
	if bl != 0 {
		L = bl
		goto cZ
	}
	p = j
	l = b
	q = V
	n = cF
	r = c
	A = 176
	s = d
	t = e
	u = D
	v = E
	w = 0
	x = C
	y = f
	z = h
	goto a
ie:
	oz = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if ox != 0 {
		goto ig
	}
	oA = oz
ih:
	Cg = m.Env.PyLong_FromLong(m, oA+1)
	a = m.M
	bl = Cg
	goto v
ii:
	Cd = m.G25
	if oi != Cd {
		goto ij
	}
	H2 = *(*float64)(unsafe.Add(a, uint32(V)+8))
	Ce = m.Env.PyFloat_FromDouble(m, base.F64_add(H2, float64(1)))
	a = m.M
	bl = Ce
	goto v
ik:
	ox = ha & 2
	oy = int32(uint32(ha) >> 3)
	if oy == 1 {
		goto ie
	}
	if oy != 2 {
		goto il
	}
	HF = int64(*(*uint32)(unsafe.Add(a, uint32(V)+16)))
	HG = int64(*(*uint32)(unsafe.Add(a, uint32(V)+12)))
	xc = HF<<30 | HG
	if ox != 0 {
		goto im
	}
	xd = xc
in:
	B8 = m.Env.PyLong_FromLongLong(m, xd+1)
	a = m.M
	bl = B8
	goto v
io:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hb
	BY = m.G1
	BZ = *(*int32)(unsafe.Add(a, uint32(BY)+uint32(_consts[229])))
	cQ = Fn12403(m, BZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cQ
	hc = 175
	if cQ == hb {
		aC = K
		aD = hb
		aE = hc
		goto d
	}
	B0 = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	B1 = m.G32
	if B0 != B1 {
		et = -2147483645
		eu = bR
		goto bh
	}
	hd = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	ok = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < ok {
		goto ip
	}
	*(*int32)(unsafe.Add(a, uint32(hd))) = ok + 1
ip:
	ol = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < ol {
		goto iq
	}
	*(*int32)(unsafe.Add(a, uint32(he))) = ol + 1
iq:
	hf = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = he
	hg = 4
	hh = b + 224
	om = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < om {
		et = hg
		eu = hh
		goto bh
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = on
	if on != 0 {
		et = hg
		eu = hh
		goto bh
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
	et = hg
	eu = hh
bh:
	B2 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = B2
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = c
	B3 = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = B4
	B5 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	B6 = Fn12411(m, B5, eu, et)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = B6
	B7 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	Fn12386(m, B7)
	a = m.M
	oo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = oo
	hi = *(*int32)(unsafe.Add(a, uint32(b)+268))
	op = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < op {
		goto c8
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = oq
	if oq != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
c8:
	or = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = or
	os = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if os == or {
		aC = K
		aD = oo
		aE = hc
		goto d
	}
	ot = 0
	Fn12486(m, os, ot)
	a = m.M
	hj = *(*int32)(unsafe.Add(a, uint32(b)+260))
	ou = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < ou {
		goto c9
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = ov
	if ov != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
c9:
	ow = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ow
	p = j
	l = b
	q = K
	n = ot
	r = c
	A = hc
	s = d
	t = e
	u = D
	v = E
	w = ow
	x = C
	y = f
	z = h
	goto a
cX:
	oi = *(*int32)(unsafe.Add(a, uint32(V)+4))
	BW = m.G27
	BX = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(BX)+uint32(_consts[224])))
	if oi != BW {
		goto ii
	}
	ha = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if ha&1 == 0 {
		goto ik
	}
	oj = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < oj {
		goto ir
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = oj + 1
ir:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bX
	L = bX
	goto cZ
hF:
	cJ = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	nA = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < nA {
		goto is
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = nA + 1
is:
	nB = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < nB {
		goto it
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = nB + 1
it:
	g0 = 3
	g1 = b + 224
	nC = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < nC {
		aP = cK
		bj = cJ
		eq = g1
		er = g0
		goto a5
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(l6))) = nD
	if nD != 0 {
		aP = cK
		bj = cJ
		eq = g1
		er = g0
		goto a5
	}
	m.Env.X_Py_Dealloc(m, l6)
	a = m.M
	aP = cK
	bj = cJ
	eq = g1
	er = g0
	goto a5
hG:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cL
	nK = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < nK {
		nL = cL
		goto iu
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = nK + 1
	Bl = *(*int32)(unsafe.Add(a, uint32(b)+268))
	nL = Bl
iu:
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = g2
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = nL
	Bm = m.G1
	Bn = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[231])))
	Bo = m.Env.PyObject_VectorcallMethod(m, Bn, b+224, int32(-2147483647), g2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = Bo
	es = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if es == g2 {
		goto bi
	}
	nM = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < nM {
		goto bi
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = nN
	if nN != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	nO = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < nO {
		goto da
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = nP
	if nP != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
da:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cM
	K = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if K == cM {
		wj = nI
		wk = cM
		goto cA
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < nQ {
		goto db
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = nR
	if nR != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
db:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	nS = *(*int32)(unsafe.Add(a, uint32(K)+4))
	Bp = m.G27
	Bq = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[224])))
	if nS != Bp {
		goto iv
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if g4&1 == 0 {
		goto iw
	}
	nT = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < nT {
		goto ix
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = nT + 1
ix:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bV
	nY = bV
iy:
	nZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(nZ)+56))
	if g5 == 0 {
		goto dc
	}
	BA = *(*int32)(unsafe.Add(a, uint32(g5)+4))
	if BA == 0 {
		goto dc
	}
	BB = m.G5
	cN = m.Env.PySlice_New(m, K, nY, BB)
	a = m.M
	if cN == 0 {
		goto dd
	}
	BC = *(*int32)(unsafe.Add(a, uint32(g5)+4))
	n0 = m.T0[BC].(func(*base.Module, int32, int32) int32)(m, c, cN)
	a = m.M
	n1 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < n1 {
		goto de
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = n2
	if n2 != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
de:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = n0
	n3 = 174
	if n0 != 0 {
		goto iz
	}
	p = j
	l = b
	q = K
	n = 0
	r = c
	A = n3
	s = d
	t = e
	u = D
	v = E
	w = cM
	x = C
	y = f
	z = h
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bk
	if bk != 0 {
		nY = bk
		goto iy
	}
	p = j
	l = b
	q = K
	n = 0
	r = c
	A = 174
	s = d
	t = e
	u = D
	v = E
	w = cM
	x = C
	y = f
	z = h
	goto a
iA:
	nW = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if nU != 0 {
		goto iB
	}
	nX = nW
iC:
	Bz = m.Env.PyLong_FromLong(m, nX+1)
	a = m.M
	bk = Bz
	goto w
iv:
	Bw = m.G25
	if nS != Bw {
		goto iD
	}
	H1 = *(*float64)(unsafe.Add(a, uint32(K)+8))
	Bx = m.Env.PyFloat_FromDouble(m, base.F64_add(H1, float64(1)))
	a = m.M
	bk = Bx
	goto w
iw:
	nU = g4 & 2
	nV = int32(uint32(g4) >> 3)
	if nV == 1 {
		goto iA
	}
	if nV != 2 {
		goto iE
	}
	HD = int64(*(*uint32)(unsafe.Add(a, uint32(K)+16)))
	HE = int64(*(*uint32)(unsafe.Add(a, uint32(K)+12)))
	xa = HD<<30 | HE
	if nU != 0 {
		goto iF
	}
	xb = xa
iG:
	Br = m.Env.PyLong_FromLongLong(m, xb+1)
	a = m.M
	bk = Br
	goto w
iE:
	Bs = m.G27
	Bt = *(*int32)(unsafe.Add(a, uint32(Bs)+48))
	Bu = *(*int32)(unsafe.Add(a, uint32(Bt)))
	Bv = m.T0[Bu].(func(*base.Module, int32, int32) int32)(m, K, bV)
	a = m.M
	bk = Bv
	goto w
iF:
	xb = 0 - xa
	goto iG
iD:
	By = m.Env.PyNumber_Add(m, K, bV)
	a = m.M
	bk = By
	goto w
iB:
	nX = 0 - nW
	goto iC
iz:
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	n4 = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < n4 {
		goto df
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = n5
	if n5 != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
df:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	BI = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(b)+260))
	n6 = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[235])))
	if R != n6 {
		goto iH
	}
	aQ = R
	bW = 1
x:
	of = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < of {
		goto dg
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = og
	if og != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
dg:
	oh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = oh
	if bW == oh {
		goto io
	}
	V = K
	goto cX
dd:
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = g6
	p = j
	l = b
	q = K
	n = g6
	r = c
	A = 174
	s = d
	t = e
	u = D
	v = E
	w = g6
	x = C
	y = f
	z = h
	goto a
dc:
	BD = *(*int32)(unsafe.Add(a, uint32(nZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = BD
	BE = m.G1
	BF = m.G16
	BG = *(*int32)(unsafe.Add(a, uint32(BF)))
	BH = m.Env.PyErr_Format(m, BG, BE+72129, b+96)
	a = m.M
	goto dd
iH:
	g8 = 0
	n7 = m.G5
	if R == n7 {
		aQ = n7
		bW = g8
		goto x
	}
	BJ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	BK = m.G33
	if BJ != BK {
		goto iI
	}
	BL = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if BL != 1 {
		aQ = R
		bW = g8
		goto x
	}
	cO = *(*int32)(unsafe.Add(a, uint32(R)+16))
	g9 = cO & 32
	n8 = int32(uint32(cO)>>2) & 7
	if n8 == 1 {
		goto iJ
	}
	if n8 != 2 {
		goto iK
	}
	if g9 == 0 {
		goto iL
	}
	if cO&64 != 0 {
		goto iM
	}
	n9 = 28
iN:
	BM = int32(*(*uint16)(unsafe.Add(a, uint32(R+n9))))
	cP = BM
Q:
	if cP != 58 {
		aQ = R
		bW = g8
		goto x
	}
	aQ = R
	bW = 1
	goto x
iI:
	od = 0
	BU = m.Env.PyObject_RichCompare(m, R, n6, int32(3))
	a = m.M
	oe = Fn12491(m, BU)
	a = m.M
	if od <= oe {
		goto iO
	}
	p = j
	l = b
	q = K
	n = 0
	r = c
	A = n3
	s = d
	t = e
	u = D
	v = E
	w = od
	x = C
	y = f
	z = h
	goto a
iK:
	if g9 == 0 {
		goto iP
	}
	if cO&64 != 0 {
		goto iQ
	}
	ob = 28
iR:
	oc = R + ob
iS:
	BT = *(*int32)(unsafe.Add(a, uint32(oc)))
	cP = BT
	goto Q
iL:
	BQ = *(*int32)(unsafe.Add(a, uint32(R)+28))
	BR = int32(*(*uint16)(unsafe.Add(a, uint32(BQ))))
	cP = BR
	goto Q
iJ:
	if g9 == 0 {
		goto iT
	}
	if cO&64 != 0 {
		goto iU
	}
	oa = 28
iV:
	BN = int32(*(*uint8)(unsafe.Add(a, uint32(R+oa))))
	cP = BN
	goto Q
iM:
	n9 = 20
	goto iN
iT:
	BO = *(*int32)(unsafe.Add(a, uint32(R)+28))
	BP = int32(*(*uint8)(unsafe.Add(a, uint32(BO))))
	cP = BP
	goto Q
iU:
	oa = 20
	goto iV
iP:
	BS = *(*int32)(unsafe.Add(a, uint32(R)+28))
	oc = BS
	goto iS
iQ:
	ob = 20
	goto iR
iO:
	BV = *(*int32)(unsafe.Add(a, uint32(b)+260))
	aQ = BV
	bW = base.B2i32(oe == 0)
	goto x
il:
	B9 = m.G27
	Ca = *(*int32)(unsafe.Add(a, uint32(B9)+48))
	Cb = *(*int32)(unsafe.Add(a, uint32(Ca)))
	Cc = m.T0[Cb].(func(*base.Module, int32, int32) int32)(m, V, bX)
	a = m.M
	bl = Cc
	goto v
im:
	xd = 0 - xc
	goto in
ij:
	Cf = m.Env.PyNumber_InPlaceAdd(m, V, bX)
	a = m.M
	bl = Cf
	goto v
ig:
	oA = 0 - oz
	goto ih
hW:
	oE = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < oE {
		goto iW
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = oE + 1
iW:
	hm = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	oF = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < oF {
		goto iX
	}
	*(*int32)(unsafe.Add(a, uint32(hm))) = oF + 1
iX:
	Cj = m.Env.PyException_GetTraceback(m, bn)
	a = m.M
	bo = bn
	ai = Cj
	W = hm
	goto hX
c1:
	if oH == 0 {
		goto iY
	}
	Cl = *(*int32)(unsafe.Add(a, uint32(oH)+12))
	if Cl != 0 {
		Cm = Fn12492(m, c, L)
		a = m.M
		cR = Cm
		goto c2
	}
iY:
	Cn = Fn12493(m, c, L)
	a = m.M
	cR = Cn
	goto c2
a7:
	if W == 0 {
		goto bj
	}
	py = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < py {
		goto bj
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = pz
	if pz != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bj:
	if bo == 0 {
		goto bk
	}
	pA = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < pA {
		goto bk
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = pB
	if pB != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bk:
	if ai == 0 {
		T = b2
		goto j
	}
	pC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < pC {
		T = b2
		goto j
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = pD
	if pD != 0 {
		T = b2
		goto j
	}
	p4 = b2
	goto h5
y:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bp
	if bp != 0 {
		H = bp
		goto h1
	}
	S = L
	al = 180
	am = cS
	goto h
iZ:
	oS = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if oQ != 0 {
		goto i0
	}
	oT = oS
i1:
	Cy = m.Env.PyLong_FromLong(m, oT+1)
	a = m.M
	bp = Cy
	goto y
hY:
	Cv = m.G25
	if oO != Cv {
		goto i2
	}
	H3 = *(*float64)(unsafe.Add(a, uint32(L)+8))
	Cw = m.Env.PyFloat_FromDouble(m, base.F64_add(H3, float64(1)))
	a = m.M
	bp = Cw
	goto y
hZ:
	oQ = ho & 2
	oR = int32(uint32(ho) >> 3)
	if oR == 1 {
		goto iZ
	}
	if oR != 2 {
		goto i3
	}
	HH = int64(*(*uint32)(unsafe.Add(a, uint32(L)+16)))
	HI = int64(*(*uint32)(unsafe.Add(a, uint32(L)+12)))
	xe = HH<<30 | HI
	if oQ != 0 {
		goto i4
	}
	xf = xe
i5:
	Cq = m.Env.PyLong_FromLongLong(m, xf+1)
	a = m.M
	bp = Cq
	goto y
i3:
	Cr = m.G27
	Cs = *(*int32)(unsafe.Add(a, uint32(Cr)+48))
	Ct = *(*int32)(unsafe.Add(a, uint32(Cs)))
	Cu = m.T0[Ct].(func(*base.Module, int32, int32) int32)(m, L, bY)
	a = m.M
	bp = Cu
	goto y
i4:
	xf = 0 - xe
	goto i5
i2:
	Cx = m.Env.PyNumber_InPlaceAdd(m, L, bY)
	a = m.M
	bp = Cx
	goto y
i0:
	oT = 0 - oS
	goto i1
c5:
	if oY == 0 {
		goto i6
	}
	CA = *(*int32)(unsafe.Add(a, uint32(oY)+12))
	if CA != 0 {
		CB = Fn12492(m, c, H)
		a = m.M
		cT = CB
		goto c6
	}
i6:
	CC = Fn12493(m, c, H)
	a = m.M
	cT = CC
	goto c6
h2:
	o2 = 0
	o3 = m.Env.PySequence_Contains(m, l7, cT)
	a = m.M
	if !(o2 <= o3) {
		S = H
		al = o1
		am = o2
		goto h
	}
	hp = *(*int32)(unsafe.Add(a, uint32(b)+260))
	o4 = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < o4 {
		goto dh
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = o5
	if o5 != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	if o3 != 1 {
		b2 = H
		goto a7
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < o6 {
		goto i7
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = o6 + 1
i7:
	o7 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	CD = m.G27
	CE = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(CE)+uint32(_consts[224])))
	if o7 != CD {
		goto i8
	}
	hq = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if hq&1 == 0 {
		goto i9
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < o8 {
		b1 = bZ
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = o8 + 1
	b1 = bZ
di:
	CO = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	CP = m.G32
	if CO == CP {
		goto ja
	}
	aR = 0
	bq = l6
	ev = -2147483646
	ew = av
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aR
	CQ = Fn12411(m, bq, ew, ev)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = CQ
	if aR == 0 {
		goto bm
	}
	ph = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ph {
		goto bm
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = pi
	if pi != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bm:
	pj = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < pj {
		goto dj
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = pk
	if pk != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
dj:
	pl = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < pl {
		goto dk
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = pm
	if pm != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
dk:
	pn = 182
	cW = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cW != 0 {
		goto jb
	}
	S = H
	al = pn
	am = 0
	goto h
z:
	if b0 != 0 {
		b1 = b0
		goto di
	}
	S = H
	al = 182
	am = l6
	goto h
jc:
	pb = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if o9 != 0 {
		goto jd
	}
	pc = pb
je:
	CN = m.Env.PyLong_FromLong(m, pc+1)
	a = m.M
	b0 = CN
	goto z
i8:
	CK = m.G25
	if o7 != CK {
		goto jf
	}
	H4 = *(*float64)(unsafe.Add(a, uint32(H)+8))
	CL = m.Env.PyFloat_FromDouble(m, base.F64_add(H4, float64(1)))
	a = m.M
	b0 = CL
	goto z
i9:
	o9 = hq & 2
	pa = int32(uint32(hq) >> 3)
	if pa == 1 {
		goto jc
	}
	if pa != 2 {
		goto jg
	}
	HJ = int64(*(*uint32)(unsafe.Add(a, uint32(H)+16)))
	HK = int64(*(*uint32)(unsafe.Add(a, uint32(H)+12)))
	xg = HJ<<30 | HK
	if o9 != 0 {
		goto jh
	}
	xh = xg
ji:
	CF = m.Env.PyLong_FromLongLong(m, xh+1)
	a = m.M
	b0 = CF
	goto z
jg:
	CG = m.G27
	CH = *(*int32)(unsafe.Add(a, uint32(CG)+48))
	CI = *(*int32)(unsafe.Add(a, uint32(CH)))
	CJ = m.T0[CI].(func(*base.Module, int32, int32) int32)(m, H, bZ)
	a = m.M
	b0 = CJ
	goto z
jh:
	xh = 0 - xg
	goto ji
jf:
	CM = m.Env.PyNumber_Add(m, H, bZ)
	a = m.M
	b0 = CM
	goto z
jd:
	pc = 0 - pb
	goto je
ja:
	cU = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	pd = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < pd {
		goto jj
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = pd + 1
jj:
	pe = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < pe {
		goto jk
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = pe + 1
jk:
	hr = 3
	hs = b + 224
	pf = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < pf {
		aR = cV
		bq = cU
		ev = hr
		ew = hs
		goto bl
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(l6))) = pg
	if pg != 0 {
		aR = cV
		bq = cU
		ev = hr
		ew = hs
		goto bl
	}
	m.Env.X_Py_Dealloc(m, l6)
	a = m.M
	aR = cV
	bq = cU
	ev = hr
	ew = hs
	goto bl
jb:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cW
	po = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < po {
		pp = cW
		goto jl
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = po + 1
	CR = *(*int32)(unsafe.Add(a, uint32(b)+268))
	pp = CR
jl:
	ht = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ht
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = pp
	CS = m.G1
	CT = *(*int32)(unsafe.Add(a, uint32(CS)+uint32(_consts[231])))
	CU = m.Env.PyObject_VectorcallMethod(m, CT, b+224, int32(-2147483647), ht)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = CU
	ex = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if ex == ht {
		goto bn
	}
	pq = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < pq {
		goto bn
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = pr
	if pr != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	hu = *(*int32)(unsafe.Add(a, uint32(b)+264))
	ps = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < ps {
		goto dl
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = pt
	if pt != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
dl:
	pu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = pu
	pv = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if pv == 0 {
		S = H
		al = pn
		am = pu
		goto h
	}
	pw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < pw {
		goto dm
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = px
	if px != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	b2 = pv
	goto a7
h3:
	CW = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	pP = *(*int32)(unsafe.Add(a, uint32(CW)+84))
	if pP&67108864 == 0 {
		goto jm
	}
	CX = Fn12419(m, br, aS)
	a = m.M
	hy = CX
dn:
	if hy == 0 {
		goto K
	}
	C5 = *(*int32)(unsafe.Add(a, uint32(bm)+88))
	eB = C5
do:
	pU = 0
	*(*int32)(unsafe.Add(a, uint32(bm)+88)) = pU
	if eB == pU {
		goto bc
	}
	eC = eB
	goto h4
jm:
	CY = *(*int32)(unsafe.Add(a, uint32(br)+4))
	CZ = *(*int32)(unsafe.Add(a, uint32(CY)+84))
	if -1 < CZ {
		goto R
	}
	if -1 < pP {
		goto R
	}
	C0 = *(*int32)(unsafe.Add(a, uint32(br)+84))
	if C0&1073741824 == 0 {
		goto R
	}
	C1 = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+87)))
	if C1&64 == 0 {
		goto R
	}
	hv = *(*int32)(unsafe.Add(a, uint32(br)+172))
	if hv == 0 {
		goto jn
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(hv)+8))
	if pQ < 1 {
		goto K
	}
	hw = hv + 16
	pR = pQ
jo:
	C2 = *(*int32)(unsafe.Add(a, uint32(hw)))
	if C2 == aS {
		eB = cX
		goto do
	}
	pS = pR + -1
	if pS == 0 {
		goto K
	}
	hw = hw + 4
	pR = pS
	goto jo
R:
	C4 = m.Env.PyErr_GivenExceptionMatches(m, br, aS)
	a = m.M
	hy = C4
	goto dn
jn:
	hx = br
jp:
	if hx == 0 {
		goto jq
	}
	pT = *(*int32)(unsafe.Add(a, uint32(hx)+128))
	if pT != aS {
		hx = pT
		goto jp
	}
	eB = cX
	goto do
jq:
	C3 = m.G23
	hy = base.B2i32(aS == C3)
	goto dn
h8:
	p6 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < p6 {
		goto jr
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = p6 + 1
jr:
	hB = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	p7 = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < p7 {
		goto js
	}
	*(*int32)(unsafe.Add(a, uint32(hB))) = p7 + 1
js:
	C8 = m.Env.PyException_GetTraceback(m, bs)
	a = m.M
	b3 = bs
	ax = hB
	ay = C8
	goto h9
id:
	qh = *(*int32)(unsafe.Add(a, uint32(az)+4))
	De = m.G13
	if qh == De {
		goto jt
	}
	Df = m.G11
	if qh != Df {
		goto ju
	}
	qi = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if qi != 2 {
		cY = qi
		goto dp
	}
	qj = *(*int32)(unsafe.Add(a, uint32(az)+12))
	hI = *(*int32)(unsafe.Add(a, uint32(qj)))
	qk = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < qk {
		ql = qj
		goto jv
	}
	*(*int32)(unsafe.Add(a, uint32(hI))) = qk + 1
	Dg = *(*int32)(unsafe.Add(a, uint32(az)+12))
	ql = Dg
jv:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(ql)+4))
	qm = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < qm {
		goto jw
	}
	*(*int32)(unsafe.Add(a, uint32(hJ))) = qm + 1
jw:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hJ
dq:
	hN = *(*int32)(unsafe.Add(a, uint32(b)+260))
	qs = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < qs {
		goto dr
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = qt
	if qt != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
bo:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if D == 0 {
		goto bp
	}
	qF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < qF {
		goto bp
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = qG
	if qG != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(b)+264))
	qH = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < qH {
		goto ds
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = qI
	if qI != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ds:
	qJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = qJ
	if ax == qJ {
		goto bq
	}
	qK = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < qK {
		goto bq
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = qL
	if qL != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bq:
	if b3 == 0 {
		goto br
	}
	qM = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < qM {
		goto br
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = qN
	if qN != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
br:
	if ay == 0 {
		goto bs
	}
	qO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < qO {
		goto bs
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = qP
	if qP != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	qQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < qQ {
		goto jx
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = qQ + 1
jx:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = h
	bt = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bt != 0 {
		goto jy
	}
	q4 = 0
jz:
	dx = N
	dy = q4
	dz = 190
	dA = e
	dB = C
	goto s
ju:
	aj = m.Env.PyObject_GetIter(m, az)
	a = m.M
	if aj != 0 {
		goto jA
	}
	ar = 0
	goto g
jB:
	hL = *(*int32)(unsafe.Add(a, uint32(az)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hL
	qq = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < qq {
		goto jC
	}
	*(*int32)(unsafe.Add(a, uint32(hL))) = qq + 1
jC:
	hM = *(*int32)(unsafe.Add(a, uint32(az)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hM
	qr = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < qr {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(hM))) = qr + 1
	goto dq
dp:
	if cY < 3 {
		goto jD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	Dh = m.G1
	Di = m.G34
	Dj = *(*int32)(unsafe.Add(a, uint32(Di)))
	Dk = m.Env.PyErr_Format(m, Dj, Dh+107293, b+48)
	a = m.M
	ar = 0
	goto g
jt:
	qn = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if qn == 2 {
		goto jB
	}
	cY = qn
	goto dp
jD:
	hK = 0
	if cY < hK {
		ar = hK
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cY
	qo = m.G1
	if cY != 0 {
		goto jE
	}
	qp = 29282
jF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qo + qp
	Dl = m.G34
	Dm = *(*int32)(unsafe.Add(a, uint32(Dl)))
	Dn = m.Env.PyErr_Format(m, Dm, qo+56032, b+64)
	a = m.M
	ar = hK
	goto g
jE:
	qp = 107829
	goto jF
jA:
	hO = *(*int32)(unsafe.Add(a, uint32(b)+260))
	qu = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < qu {
		goto dt
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = qv
	if qv != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
dt:
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hP
	Do = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(Do)+112))
	hR = m.T0[hQ].(func(*base.Module, int32) int32)(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hR
	if hR == hP {
		qx = hP
		goto jG
	}
	qw = m.T0[hQ].(func(*base.Module, int32) int32)(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = qw
	if qw != 0 {
		goto jH
	}
	qx = 1
jG:
	qy = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < qy {
		goto du
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = qz
	if qz != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
du:
	qA = 0
	Dp = Fn12489(m)
	a = m.M
	if Dp != 0 {
		ar = qA
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = qx
	qB = m.G1
	if hR != 0 {
		goto jI
	}
	qC = 29282
jJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = qB + qC
	Dq = m.G34
	Dr = *(*int32)(unsafe.Add(a, uint32(Dq)))
	Ds = m.Env.PyErr_Format(m, Dr, qB+56032, b+80)
	a = m.M
	ar = qA
	goto g
jH:
	Dt = m.T0[hQ].(func(*base.Module, int32) int32)(m, aj)
	a = m.M
	Du = Fn12490(m, Dt)
	a = m.M
	if Du < 0 {
		ar = aj
		goto g
	}
	qD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < qD {
		goto bo
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = qE
	if qE != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto bo
jI:
	qC = 107829
	goto jJ
jK:
	q5 = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < q5 {
		goto dv
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = q6
	if q6 != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	bu = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	DA = *(*int32)(unsafe.Add(a, uint32(bu)+92))
	hZ = DA
jL:
	bv = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if bv == 0 {
		goto jM
	}
	DB = m.G5
	if bv != DB {
		goto jN
	}
jM:
	q7 = *(*int32)(unsafe.Add(a, uint32(hZ)+4))
	if q7 != 0 {
		hZ = q7
		goto jL
	}
	h0 = 0
	bw = h0
	X = h0
	ak = h0
jO:
	ra = *(*int32)(unsafe.Add(a, uint32(c)+4))
	rb = *(*int32)(unsafe.Add(a, uint32(ra)+52))
	rc = *(*int32)(unsafe.Add(a, uint32(ra)+56))
	if rc == 0 {
		goto dw
	}
	rd = *(*int32)(unsafe.Add(a, uint32(rc)+4))
	if rd == 0 {
		goto dw
	}
	DD = m.T0[rd].(func(*base.Module, int32, int32) int32)(m, c, N)
	a = m.M
	an = DD
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = an
	if an != 0 {
		goto jP
	}
	eS = 192
	aU = N
	by = C
	ca = 0
dy:
	rW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = rW
	eT = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if eT == rW {
		goto bt
	}
	rX = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < rX {
		goto bt
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = rY
	if rY != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
bt:
	rZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = rZ
	eU = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if eU == rZ {
		goto bu
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < r0 {
		goto bu
	}
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = r1
	if r1 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
bu:
	r2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = r2
	if ca == r2 {
		goto bv
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < r3 {
		goto bv
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = r4
	if r4 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
bv:
	c5 = *(*int32)(unsafe.Add(a, uint32(bu)+88))
	D3 = m.G19
	if c5 == 0 {
		goto M
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(D3)))
	if bz != aV {
		goto jQ
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+88)) = 0
	eW = c5
jR:
	sb = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < sb {
		goto bw
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = sc
	if sc != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
bw:
	Ee = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(Ee)+uint32(_consts[237])))
	sd = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < sd {
		c6 = ib
		goto jS
	}
	*(*int32)(unsafe.Add(a, uint32(ib))) = sd + 1
	Ef = m.G1
	Eg = *(*int32)(unsafe.Add(a, uint32(Ef)+uint32(_consts[237])))
	c6 = Eg
jS:
	se = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < se {
		goto dz
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = sf
	if sf != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
dz:
	sg = *(*int32)(unsafe.Add(a, uint32(bu)+92))
	eX = *(*int32)(unsafe.Add(a, uint32(sg)))
	*(*int32)(unsafe.Add(a, uint32(sg))) = bw
	if eX == 0 {
		goto bx
	}
	sh = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < sh {
		goto bx
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = si
	if si != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
bx:
	if X == 0 {
		goto by
	}
	sj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < sj {
		goto by
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = sk
	if sk != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
by:
	if ak == 0 {
		i = c6
		O = aU
		goto k
	}
	sl = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < sl {
		i = c6
		O = aU
		goto k
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = sm
	if sm != 0 {
		i = c6
		O = aU
		goto k
	}
	sn = c6
	so = aU
jT:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	i = sn
	O = so
k:
	sp = *(*int32)(unsafe.Add(a, uint32(O)+4))
	Eh = m.G27
	Ei = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(Ei)+uint32(_consts[224])))
	if sp != Eh {
		goto jU
	}
	ic = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if ic&1 == 0 {
		goto jV
	}
	sq = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < sq {
		goto jW
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = sq + 1
jW:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cb
	k = cb
jX:
	sv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < sv {
		goto dA
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = sw
	if sw != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	Es = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(Es)+uint32(_consts[228])))
	if i == sx {
		goto aZ
	}
	Et = m.G5
	if i == Et {
		goto jY
	}
	Eu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Ev = m.G33
	if Eu != Ev {
		goto jZ
	}
	Ew = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if Ew != 1 {
		goto bz
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	id = c7 & 32
	sy = int32(uint32(c7)>>2) & 7
	if sy == 1 {
		goto j0
	}
	if sy != 2 {
		goto j1
	}
	if id == 0 {
		goto j2
	}
	if c7&64 != 0 {
		goto j3
	}
	sz = 28
j4:
	Ex = int32(*(*uint16)(unsafe.Add(a, uint32(i+sz))))
	c8 = Ex
S:
	if c8 != 125 {
		goto bz
	}
	goto aZ
jy:
	qR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < qR {
		goto j5
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = qR + 1
j5:
	*(*int32)(unsafe.Add(a, uint32(bt)+16)) = E
	qS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < qS {
		goto j6
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = qS + 1
j6:
	*(*int32)(unsafe.Add(a, uint32(bt)+20)) = aq
	hS = *(*int32)(unsafe.Add(a, uint32(b)+260))
	Dv = *(*int32)(unsafe.Add(a, uint32(hS)+4))
	Dw = m.G32
	if Dv == Dw {
		goto j7
	}
	eI = -2147483647
	eJ = av
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bt
	Dx = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = Dx
	Dy = *(*int32)(unsafe.Add(a, uint32(b)+260))
	Dz = Fn12411(m, Dy, eJ, eI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = Dz
	eK = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if eK == 0 {
		goto bB
	}
	qX = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < qX {
		goto bB
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = qY
	if qY != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	qZ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < qZ {
		goto dB
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = q0
	if q0 != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
dB:
	hY = *(*int32)(unsafe.Add(a, uint32(b)+260))
	q1 = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < q1 {
		goto dC
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(hY))) = q2
	if q2 != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, hY)
	a = m.M
dC:
	q3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = q3
	eL = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if eL != 0 {
		goto jK
	}
	q4 = q3
	goto jz
j7:
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(hS)+8))
	qT = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < qT {
		goto j8
	}
	*(*int32)(unsafe.Add(a, uint32(hT))) = qT + 1
j8:
	qU = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < qU {
		goto j9
	}
	*(*int32)(unsafe.Add(a, uint32(hU))) = qU + 1
j9:
	hV = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hU
	hW = 2
	hX = b + 224
	qV = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < qV {
		eI = hW
		eJ = hX
		goto bA
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(hV))) = qW
	if qW != 0 {
		eI = hW
		eJ = hX
		goto bA
	}
	m.Env.X_Py_Dealloc(m, hV)
	a = m.M
	eI = hW
	eJ = hX
	goto bA
jN:
	q8 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < q8 {
		goto ka
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = q8 + 1
ka:
	h1 = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	q9 = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < q9 {
		goto kb
	}
	*(*int32)(unsafe.Add(a, uint32(h1))) = q9 + 1
kb:
	DC = m.Env.PyException_GetTraceback(m, bv)
	a = m.M
	bw = bv
	X = h1
	ak = DC
	goto jO
dw:
	if rb == 0 {
		goto kc
	}
	DE = *(*int32)(unsafe.Add(a, uint32(rb)+12))
	if DE != 0 {
		DF = Fn12492(m, c, N)
		a = m.M
		an = DF
		goto dx
	}
kc:
	DG = Fn12493(m, c, N)
	a = m.M
	an = DG
	goto dx
jP:
	re = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < re {
		goto dD
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = rf
	if rf != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
dD:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = eM
	rg = m.Env.PySequence_Contains(m, l7, an)
	a = m.M
	if eM <= rg {
		goto kd
	}
	b8 = 193
	b9 = eM
dE:
	eR = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if eR == 0 {
		c3 = b8
		c4 = b9
		goto T
	}
	rU = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < rU {
		c3 = b8
		c4 = b9
		goto T
	}
	rV = rU + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = rV
	if rV != 0 {
		c3 = b8
		c4 = b9
		goto T
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
	c3 = b8
	c4 = b9
T:
	eS = c3
	aU = N
	by = an
	ca = c4
	goto dy
kd:
	if rg == 1 {
		goto ke
	}
	c1 = an
	c2 = N
kf:
	if X == 0 {
		goto bC
	}
	rO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < rO {
		goto bC
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = rP
	if rP != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bC:
	if bw == 0 {
		goto bD
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < rQ {
		goto bD
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = rR
	if rR != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bD:
	if ak == 0 {
		i = c1
		O = c2
		goto k
	}
	rS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < rS {
		i = c1
		O = c2
		goto k
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = rT
	if rT != 0 {
		i = c1
		O = c2
		goto k
	}
	sn = c1
	so = c2
	goto jT
ke:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	rh = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < rh {
		goto kg
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = rh + 1
kg:
	ri = *(*int32)(unsafe.Add(a, uint32(N)+4))
	DH = m.G27
	DI = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(DI)+uint32(_consts[224])))
	if ri != DH {
		goto kh
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if h2&1 == 0 {
		goto ki
	}
	rj = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < rj {
		b6 = b4
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = rj + 1
	b6 = b4
dF:
	DS = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	DT = m.G32
	if DS != DT {
		bx = l6
		eN = av
		eO = -2147483646
		goto bE
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = h3
	cZ = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	ro = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < ro {
		goto kj
	}
	*(*int32)(unsafe.Add(a, uint32(h3))) = ro + 1
kj:
	rp = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < rp {
		goto kk
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = rp + 1
kk:
	h4 = 3
	h5 = b + 224
	rq = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < rq {
		bx = cZ
		eN = h5
		eO = h4
		goto bE
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(l6))) = rr
	if rr != 0 {
		bx = cZ
		eN = h5
		eO = h4
		goto bE
	}
	m.Env.X_Py_Dealloc(m, l6)
	a = m.M
	bx = cZ
	eN = h5
	eO = h4
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	DU = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = DU
	aT = Fn12411(m, bx, eN, eO)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if eP == 0 {
		goto bF
	}
	rs = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < rs {
		goto bF
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = rt
	if rt != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	ru = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ru {
		goto dG
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = rv
	if rv != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
dG:
	rw = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < rw {
		goto dH
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = rx
	if rx != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
dH:
	if aT != 0 {
		goto kl
	}
	b8 = 194
	b9 = eM
	goto dE
A:
	if b5 != 0 {
		b6 = b5
		goto dF
	}
	b8 = 194
	b9 = l6
	goto dE
km:
	rm = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if rk != 0 {
		goto kn
	}
	rn = rm
ko:
	DR = m.Env.PyLong_FromLong(m, rn+1)
	a = m.M
	b5 = DR
	goto A
kh:
	DO = m.G25
	if ri != DO {
		goto kp
	}
	H5 = *(*float64)(unsafe.Add(a, uint32(N)+8))
	DP = m.Env.PyFloat_FromDouble(m, base.F64_add(H5, float64(1)))
	a = m.M
	b5 = DP
	goto A
ki:
	rk = h2 & 2
	rl = int32(uint32(h2) >> 3)
	if rl == 1 {
		goto km
	}
	if rl != 2 {
		goto kq
	}
	HL = int64(*(*uint32)(unsafe.Add(a, uint32(N)+16)))
	HM = int64(*(*uint32)(unsafe.Add(a, uint32(N)+12)))
	xi = HL<<30 | HM
	if rk != 0 {
		goto kr
	}
	xj = xi
ks:
	DJ = m.Env.PyLong_FromLongLong(m, xj+1)
	a = m.M
	b5 = DJ
	goto A
kq:
	DK = m.G27
	DL = *(*int32)(unsafe.Add(a, uint32(DK)+48))
	DM = *(*int32)(unsafe.Add(a, uint32(DL)))
	DN = m.T0[DM].(func(*base.Module, int32, int32) int32)(m, N, b4)
	a = m.M
	b5 = DN
	goto A
kr:
	xj = 0 - xi
	goto ks
kp:
	DQ = m.Env.PyNumber_Add(m, N, b4)
	a = m.M
	b5 = DQ
	goto A
kn:
	rn = 0 - rm
	goto ko
kl:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aT
	ry = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ry {
		rz = aT
		goto kt
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ry + 1
	DV = *(*int32)(unsafe.Add(a, uint32(b)+260))
	rz = DV
kt:
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = h6
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = rz
	DW = m.G1
	DX = *(*int32)(unsafe.Add(a, uint32(DW)+uint32(_consts[231])))
	DY = m.Env.PyObject_VectorcallMethod(m, DX, b+224, int32(-2147483647), h6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = DY
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if eQ == h6 {
		goto bG
	}
	rA = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < rA {
		goto bG
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = rB
	if rB != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	rC = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < rC {
		goto dI
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = rD
	if rD != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
dI:
	rE = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if b7 == 0 {
		c3 = 194
		c4 = rE
		goto T
	}
	rF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < rF {
		goto dJ
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = rG
	if rG != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
dJ:
	rH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = rH
	rI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+52))
	rK = *(*int32)(unsafe.Add(a, uint32(rI)+56))
	if rK == rH {
		goto dK
	}
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+4))
	if rL == 0 {
		goto dK
	}
	DZ = m.T0[rL].(func(*base.Module, int32, int32) int32)(m, c, b7)
	a = m.M
	c0 = DZ
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = c0
	if c0 != 0 {
		goto ku
	}
	eS = 195
	aU = b7
	by = an
	ca = rE
	goto dy
dK:
	if rJ == 0 {
		goto kv
	}
	D0 = *(*int32)(unsafe.Add(a, uint32(rJ)+12))
	if D0 != 0 {
		D1 = Fn12492(m, c, b7)
		a = m.M
		c0 = D1
		goto dL
	}
kv:
	D2 = Fn12493(m, c, b7)
	a = m.M
	c0 = D2
	goto dL
ku:
	rM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < rM {
		goto dM
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = rN
	if rN != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	c1 = c0
	c2 = b7
	goto kf
jQ:
	D4 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	r5 = *(*int32)(unsafe.Add(a, uint32(D4)+84))
	if r5&67108864 == 0 {
		goto kw
	}
	D5 = Fn12419(m, bz, aV)
	a = m.M
	ia = D5
dN:
	if ia == 0 {
		goto M
	}
	Ed = *(*int32)(unsafe.Add(a, uint32(bu)+88))
	eV = Ed
dO:
	sa = 0
	*(*int32)(unsafe.Add(a, uint32(bu)+88)) = sa
	if eV == sa {
		goto bw
	}
	eW = eV
	goto jR
kw:
	D6 = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	D7 = *(*int32)(unsafe.Add(a, uint32(D6)+84))
	if -1 < D7 {
		goto U
	}
	if -1 < r5 {
		goto U
	}
	D8 = *(*int32)(unsafe.Add(a, uint32(bz)+84))
	if D8&1073741824 == 0 {
		goto U
	}
	D9 = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+87)))
	if D9&64 == 0 {
		goto U
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bz)+172))
	if h7 == 0 {
		goto kx
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(h7)+8))
	if r6 < 1 {
		goto M
	}
	h8 = h7 + 16
	r7 = r6
ky:
	Ea = *(*int32)(unsafe.Add(a, uint32(h8)))
	if Ea == aV {
		eV = c5
		goto dO
	}
	r8 = r7 + -1
	if r8 == 0 {
		goto M
	}
	h8 = h8 + 4
	r7 = r8
	goto ky
U:
	Ec = m.Env.PyErr_GivenExceptionMatches(m, bz, aV)
	a = m.M
	ia = Ec
	goto dN
kx:
	h9 = bz
kz:
	if h9 == 0 {
		goto kA
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(h9)+128))
	if r9 != aV {
		h9 = r9
		goto kz
	}
	eV = c5
	goto dO
kA:
	Eb = m.G23
	ia = base.B2i32(aV == Eb)
	goto dN
B:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bA
	if bA != 0 {
		k = bA
		goto jX
	}
	ab = O
	ac = 0
	ad = 198
	ae = d
	af = e
	goto b
kB:
	st = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if sr != 0 {
		goto kC
	}
	su = st
kD:
	Er = m.Env.PyLong_FromLong(m, su+1)
	a = m.M
	bA = Er
	goto B
jU:
	Eo = m.G25
	if sp != Eo {
		goto kE
	}
	H6 = *(*float64)(unsafe.Add(a, uint32(O)+8))
	Ep = m.Env.PyFloat_FromDouble(m, base.F64_add(H6, float64(1)))
	a = m.M
	bA = Ep
	goto B
jV:
	sr = ic & 2
	ss = int32(uint32(ic) >> 3)
	if ss == 1 {
		goto kB
	}
	if ss != 2 {
		goto kF
	}
	HN = int64(*(*uint32)(unsafe.Add(a, uint32(O)+16)))
	HO = int64(*(*uint32)(unsafe.Add(a, uint32(O)+12)))
	xk = HN<<30 | HO
	if sr != 0 {
		goto kG
	}
	xl = xk
kH:
	Ej = m.Env.PyLong_FromLongLong(m, xl+1)
	a = m.M
	bA = Ej
	goto B
kF:
	Ek = m.G27
	El = *(*int32)(unsafe.Add(a, uint32(Ek)+48))
	Em = *(*int32)(unsafe.Add(a, uint32(El)))
	En = m.T0[Em].(func(*base.Module, int32, int32) int32)(m, O, cb)
	a = m.M
	bA = En
	goto B
kG:
	xl = 0 - xk
	goto kH
kE:
	Eq = m.Env.PyNumber_InPlaceAdd(m, O, cb)
	a = m.M
	bA = Eq
	goto B
kC:
	su = 0 - st
	goto kD
V:
	sN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	EW = m.G27
	EX = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(EX)+uint32(_consts[224])))
	if sN != EW {
		goto kI
	}
	ig = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ig&1 == 0 {
		goto kJ
	}
	EY = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	Y = EY
C:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = Y
	if Y != 0 {
		goto kK
	}
	ab = k
	ac = 0
	ad = 204
	ae = d
	af = e
	goto b
jY:
	ET = m.G1
	EU = *(*int32)(unsafe.Add(a, uint32(ET)+uint32(_consts[238])))
	EV = m.G5
	if EU != EV {
		goto N
	}
	goto V
bz:
	EG = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(EG)+uint32(_consts[238])))
	if i == sF {
		goto V
	}
	EH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	EI = m.G33
	if EH != EI {
		goto kL
	}
	EJ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if EJ != 1 {
		goto N
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ie = c9 & 32
	sG = int32(uint32(c9)>>2) & 7
	if sG == 1 {
		goto kM
	}
	if sG != 2 {
		goto kN
	}
	if ie == 0 {
		goto kO
	}
	if c9&64 != 0 {
		goto kP
	}
	sH = 28
kQ:
	EK = int32(*(*uint16)(unsafe.Add(a, uint32(i+sH))))
	da = EK
W:
	if da != 44 {
		goto N
	}
	goto V
jZ:
	sD = 0
	EF = m.Env.PyObject_RichCompare(m, i, sx, int32(2))
	a = m.M
	sE = Fn12491(m, EF)
	a = m.M
	if sD <= sE {
		goto kR
	}
	ab = k
	ac = sD
	ad = 200
	ae = d
	af = e
	goto b
j1:
	if id == 0 {
		goto kS
	}
	if c7&64 != 0 {
		goto kT
	}
	sB = 28
kU:
	sC = i + sB
kV:
	EE = *(*int32)(unsafe.Add(a, uint32(sC)))
	c8 = EE
	goto S
j2:
	EB = *(*int32)(unsafe.Add(a, uint32(i)+28))
	EC = int32(*(*uint16)(unsafe.Add(a, uint32(EB))))
	c8 = EC
	goto S
j0:
	if id == 0 {
		goto kW
	}
	if c7&64 != 0 {
		goto kX
	}
	sA = 28
kY:
	Ey = int32(*(*uint8)(unsafe.Add(a, uint32(i+sA))))
	c8 = Ey
	goto S
j3:
	sz = 20
	goto j4
kW:
	Ez = *(*int32)(unsafe.Add(a, uint32(i)+28))
	EA = int32(*(*uint8)(unsafe.Add(a, uint32(Ez))))
	c8 = EA
	goto S
kX:
	sA = 20
	goto kY
kS:
	ED = *(*int32)(unsafe.Add(a, uint32(i)+28))
	sC = ED
	goto kV
kT:
	sB = 20
	goto kU
kR:
	if sE != 0 {
		goto aZ
	}
	goto bz
kL:
	sL = 0
	ES = m.Env.PyObject_RichCompare(m, i, sF, int32(3))
	a = m.M
	sM = Fn12491(m, ES)
	a = m.M
	if sL <= sM {
		goto kZ
	}
	ab = k
	ac = sL
	ad = 202
	ae = d
	af = e
	goto b
kN:
	if ie == 0 {
		goto k0
	}
	if c9&64 != 0 {
		goto k1
	}
	sJ = 28
k2:
	sK = i + sJ
k3:
	ER = *(*int32)(unsafe.Add(a, uint32(sK)))
	da = ER
	goto W
kO:
	EO = *(*int32)(unsafe.Add(a, uint32(i)+28))
	EP = int32(*(*uint16)(unsafe.Add(a, uint32(EO))))
	da = EP
	goto W
kM:
	if ie == 0 {
		goto k4
	}
	if c9&64 != 0 {
		goto k5
	}
	sI = 28
k6:
	EL = int32(*(*uint8)(unsafe.Add(a, uint32(i+sI))))
	da = EL
	goto W
kP:
	sH = 20
	goto kQ
k4:
	EM = *(*int32)(unsafe.Add(a, uint32(i)+28))
	EN = int32(*(*uint8)(unsafe.Add(a, uint32(EM))))
	da = EN
	goto W
k5:
	sI = 20
	goto k6
k0:
	EQ = *(*int32)(unsafe.Add(a, uint32(i)+28))
	sK = EQ
	goto k3
k1:
	sJ = 20
	goto k2
kZ:
	if sM == 0 {
		goto V
	}
	goto N
k7:
	sR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if sP != 0 {
		goto k8
	}
	sS = sR
k9:
	E7 = m.Env.PyLong_FromLong(m, sS+-1)
	a = m.M
	Y = E7
	goto C
kI:
	E4 = m.G25
	if sN != E4 {
		goto la
	}
	H7 = *(*float64)(unsafe.Add(a, uint32(k)+8))
	E5 = m.Env.PyFloat_FromDouble(m, base.F64_add(H7, float64(-1)))
	a = m.M
	Y = E5
	goto C
kJ:
	sP = ig & 2
	sQ = int32(uint32(ig) >> 3)
	if sQ == 1 {
		goto k7
	}
	if sQ != 2 {
		goto lb
	}
	HP = int64(*(*uint32)(unsafe.Add(a, uint32(k)+16)))
	HQ = int64(*(*uint32)(unsafe.Add(a, uint32(k)+12)))
	xm = HP<<30 | HQ
	if sP != 0 {
		goto lc
	}
	xn = xm
ld:
	EZ = m.Env.PyLong_FromLongLong(m, xn+-1)
	a = m.M
	Y = EZ
	goto C
lb:
	E0 = m.G27
	E1 = *(*int32)(unsafe.Add(a, uint32(E0)+48))
	E2 = *(*int32)(unsafe.Add(a, uint32(E1)+4))
	E3 = m.T0[E2].(func(*base.Module, int32, int32) int32)(m, k, sO)
	a = m.M
	Y = E3
	goto C
lc:
	xn = 0 - xm
	goto ld
la:
	E6 = m.Env.PyNumber_Subtract(m, k, sO)
	a = m.M
	Y = E6
	goto C
k8:
	sS = 0 - sR
	goto k9
kK:
	if e == 0 {
		goto bH
	}
	sT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < sT {
		goto bH
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = sU
	if sU != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	sV = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < sV {
		goto le
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = sV + 1
le:
	E8 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	E9 = m.G32
	if E8 == E9 {
		goto lf
	}
	aW = 0
	bB = l6
	eY = av
	eZ = -2147483646
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aW
	aX = Fn12411(m, bB, eY, eZ)
	a = m.M
	if aW == 0 {
		goto bJ
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < s0 {
		goto bJ
	}
	s1 = s0 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = s1
	if s1 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bJ:
	s2 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < s2 {
		goto dP
	}
	s3 = s2 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = s3
	if s3 != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
dP:
	e0 = 0
	if aX == e0 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aX
	s4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < s4 {
		s5 = aX
		goto lg
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = s4 + 1
	Fa = *(*int32)(unsafe.Add(a, uint32(b)+260))
	s5 = Fa
lg:
	ij = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ij
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = s5
	Fb = m.G1
	Fc = *(*int32)(unsafe.Add(a, uint32(Fb)+uint32(_consts[231])))
	Fd = m.Env.PyObject_VectorcallMethod(m, Fc, b+224, int32(-2147483647), ij)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = Fd
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if e1 == ij {
		goto bK
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < s6 {
		goto bK
	}
	s7 = s6 + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = s7
	if s7 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	s8 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < s8 {
		goto dQ
	}
	s9 = s8 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = s9
	if s9 != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
dQ:
	F = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if F == 0 {
		goto cM
	}
	ta = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ta {
		goto dR
	}
	tb = ta + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = tb
	if tb != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	tc = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Fe = m.G27
	Ff = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(Ff)+uint32(_consts[224])))
	if tc != Fe {
		goto lh
	}
	ik = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if ik&1 == 0 {
		goto li
	}
	td = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < td {
		goto lj
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = td + 1
lj:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cc
	ti = cc
lk:
	tj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	il = *(*int32)(unsafe.Add(a, uint32(tj)+56))
	if il == 0 {
		goto dS
	}
	Fp = *(*int32)(unsafe.Add(a, uint32(il)+4))
	if Fp == 0 {
		goto dS
	}
	tk = 206
	Fq = m.G5
	dd = m.Env.PySlice_New(m, F, ti, Fq)
	a = m.M
	if dd == 0 {
		io = tk
		goto bL
	}
	Fr = *(*int32)(unsafe.Add(a, uint32(il)+4))
	B = m.T0[Fr].(func(*base.Module, int32, int32) int32)(m, c, dd)
	a = m.M
	tl = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < tl {
		goto dT
	}
	tm = tl + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = tm
	if tm != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
dT:
	if B == 0 {
		io = tk
		goto bL
	}
	im = *(*int32)(unsafe.Add(a, uint32(b)+268))
	tn = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < tn {
		goto dU
	}
	to = tn + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = to
	if to != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	tp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < tp {
		goto dV
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = tq
	if tq != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
dV:
	tr = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Fs = m.G27
	Ft = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(Ft)+uint32(_consts[224])))
	if tr != Fs {
		goto ll
	}
	in = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if in&1 == 0 {
		goto lm
	}
	ts = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ts {
		de = cd
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = ts + 1
	de = cd
dW:
	tx = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < tx {
		goto dX
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ty
	if ty != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
dX:
	tz = 0
	FI = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(FI)+uint32(_consts[225])))
	if B == tA {
		iq = tz
		goto dY
	}
	FJ = m.G5
	if B == FJ {
		goto ln
	}
	FK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	FL = m.G33
	if FK != FL {
		goto lo
	}
	FM = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if FM != 1 {
		goto dZ
	}
	df = *(*int32)(unsafe.Add(a, uint32(B)+16))
	ip = df & 32
	tB = int32(uint32(df)>>2) & 7
	if tB == 1 {
		goto lp
	}
	if tB != 2 {
		goto lq
	}
	if ip == 0 {
		goto lr
	}
	if df&64 != 0 {
		goto ls
	}
	tC = 28
lt:
	FN = int32(*(*uint16)(unsafe.Add(a, uint32(B+tC))))
	dg = FN
X:
	if dg != 34 {
		goto dZ
	}
	iq = tz
dY:
	if iq == 0 {
		ao = E
		e = Y
		C = B
		ap = de
		D = aq
		goto eF
	}
dZ:
	goto g3
lf:
	db = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	sW = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < sW {
		goto lu
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = sW + 1
lu:
	sX = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < sX {
		goto lv
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = sX + 1
lv:
	ih = 3
	ii = b + 224
	sY = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < sY {
		aW = dc
		bB = db
		eY = ii
		eZ = ih
		goto bI
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(l6))) = sZ
	if sZ != 0 {
		aW = dc
		bB = db
		eY = ii
		eZ = ih
		goto bI
	}
	m.Env.X_Py_Dealloc(m, l6)
	a = m.M
	aW = dc
	bB = db
	eY = ii
	eZ = ih
	goto bI
bL:
	ab = F
	ac = e0
	ad = io
	ae = d
	af = Y
	goto b
d0:
	io = 206
	goto bL
D:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bC
	if bC == 0 {
		goto d0
	}
	ti = bC
	goto lk
lw:
	tg = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if te != 0 {
		goto lx
	}
	th = tg
ly:
	Fo = m.Env.PyLong_FromLong(m, th+1)
	a = m.M
	bC = Fo
	goto D
lh:
	Fl = m.G25
	if tc != Fl {
		goto lz
	}
	H8 = *(*float64)(unsafe.Add(a, uint32(F)+8))
	Fm = m.Env.PyFloat_FromDouble(m, base.F64_add(H8, float64(1)))
	a = m.M
	bC = Fm
	goto D
li:
	te = ik & 2
	tf = int32(uint32(ik) >> 3)
	if tf == 1 {
		goto lw
	}
	if tf != 2 {
		goto lA
	}
	HR = int64(*(*uint32)(unsafe.Add(a, uint32(F)+16)))
	HS = int64(*(*uint32)(unsafe.Add(a, uint32(F)+12)))
	xo = HR<<30 | HS
	if te != 0 {
		goto lB
	}
	xp = xo
lC:
	Fg = m.Env.PyLong_FromLongLong(m, xp+1)
	a = m.M
	bC = Fg
	goto D
lA:
	Fh = m.G27
	Fi = *(*int32)(unsafe.Add(a, uint32(Fh)+48))
	Fj = *(*int32)(unsafe.Add(a, uint32(Fi)))
	Fk = m.T0[Fj].(func(*base.Module, int32, int32) int32)(m, F, cc)
	a = m.M
	bC = Fk
	goto D
lB:
	xp = 0 - xo
	goto lC
lz:
	Fn = m.Env.PyNumber_Add(m, F, cc)
	a = m.M
	bC = Fn
	goto D
lx:
	th = 0 - tg
	goto ly
E:
	if ce != 0 {
		de = ce
		goto dW
	}
	dx = F
	dy = e0
	dz = 207
	dA = Y
	dB = B
	goto s
lD:
	tv = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if tt != 0 {
		goto lE
	}
	tw = tv
lF:
	FH = m.Env.PyLong_FromLong(m, tw+1)
	a = m.M
	ce = FH
	goto E
ll:
	FE = m.G25
	if tr != FE {
		goto lG
	}
	H9 = *(*float64)(unsafe.Add(a, uint32(F)+8))
	FF = m.Env.PyFloat_FromDouble(m, base.F64_add(H9, float64(1)))
	a = m.M
	ce = FF
	goto E
lm:
	tt = in & 2
	tu = int32(uint32(in) >> 3)
	if tu == 1 {
		goto lD
	}
	if tu != 2 {
		goto lH
	}
	HT = int64(*(*uint32)(unsafe.Add(a, uint32(F)+16)))
	HU = int64(*(*uint32)(unsafe.Add(a, uint32(F)+12)))
	xq = HT<<30 | HU
	if tt != 0 {
		goto lI
	}
	xr = xq
lJ:
	Fz = m.Env.PyLong_FromLongLong(m, xr+1)
	a = m.M
	ce = Fz
	goto E
dS:
	Fu = *(*int32)(unsafe.Add(a, uint32(tj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Fu
	Fv = m.G1
	Fw = m.G16
	Fx = *(*int32)(unsafe.Add(a, uint32(Fw)))
	Fy = m.Env.PyErr_Format(m, Fx, Fv+72129, b+32)
	a = m.M
	goto d0
lH:
	FA = m.G27
	FB = *(*int32)(unsafe.Add(a, uint32(FA)+48))
	FC = *(*int32)(unsafe.Add(a, uint32(FB)))
	FD = m.T0[FC].(func(*base.Module, int32, int32) int32)(m, F, cd)
	a = m.M
	ce = FD
	goto E
lI:
	xr = 0 - xq
	goto lJ
lG:
	FG = m.Env.PyNumber_InPlaceAdd(m, F, cd)
	a = m.M
	ce = FG
	goto E
lE:
	tw = 0 - tv
	goto lF
ln:
	FW = m.G1
	FX = *(*int32)(unsafe.Add(a, uint32(FW)+uint32(_consts[228])))
	FY = m.G5
	if FX == FY {
		goto a3
	}
	goto a2
lo:
	tG = 0
	FV = m.Env.PyObject_RichCompare(m, B, tA, int32(3))
	a = m.M
	tH = Fn12491(m, FV)
	a = m.M
	if tG <= tH {
		iq = tH
		goto dY
	}
	Z = tG
	aa = 208
	goto c
lq:
	if ip == 0 {
		goto lK
	}
	if df&64 != 0 {
		goto lL
	}
	tE = 28
lM:
	tF = B + tE
lN:
	FU = *(*int32)(unsafe.Add(a, uint32(tF)))
	dg = FU
	goto X
lr:
	FR = *(*int32)(unsafe.Add(a, uint32(B)+28))
	FS = int32(*(*uint16)(unsafe.Add(a, uint32(FR))))
	dg = FS
	goto X
lp:
	if ip == 0 {
		goto lO
	}
	if df&64 != 0 {
		goto lP
	}
	tD = 28
lQ:
	FO = int32(*(*uint8)(unsafe.Add(a, uint32(B+tD))))
	dg = FO
	goto X
ls:
	tC = 20
	goto lt
lO:
	FP = *(*int32)(unsafe.Add(a, uint32(B)+28))
	FQ = int32(*(*uint8)(unsafe.Add(a, uint32(FP))))
	dg = FQ
	goto X
lP:
	tD = 20
	goto lQ
lK:
	FT = *(*int32)(unsafe.Add(a, uint32(B)+28))
	tF = FT
	goto lN
lL:
	tE = 20
	goto lM
g4:
	tP = 0
	Gc = m.Env.PyObject_RichCompare(m, B, tI, int32(2))
	a = m.M
	tQ = Fn12491(m, Gc)
	a = m.M
	if tP <= tQ {
		tR = tQ
		goto hc
	}
	Z = tP
	aa = 209
	goto c
g7:
	if ir == 0 {
		goto lR
	}
	if dh&64 != 0 {
		goto lS
	}
	tM = 28
lT:
	tN = B + tM
lU:
	Gb = *(*int32)(unsafe.Add(a, uint32(tN)))
	di = Gb
	goto O
g8:
	F8 = *(*int32)(unsafe.Add(a, uint32(B)+28))
	F9 = int32(*(*uint16)(unsafe.Add(a, uint32(F8))))
	di = F9
	goto O
g6:
	if ir == 0 {
		goto lV
	}
	if dh&64 != 0 {
		goto lW
	}
	tL = 28
lX:
	F5 = int32(*(*uint8)(unsafe.Add(a, uint32(B+tL))))
	di = F5
	goto O
g9:
	tK = 20
	goto ha
lV:
	F6 = *(*int32)(unsafe.Add(a, uint32(B)+28))
	F7 = int32(*(*uint8)(unsafe.Add(a, uint32(F6))))
	di = F7
	goto O
lW:
	tL = 20
	goto lX
lR:
	Ga = *(*int32)(unsafe.Add(a, uint32(B)+28))
	tN = Ga
	goto lU
lS:
	tM = 20
	goto lT
g0:
	iz = *(*int32)(unsafe.Add(a, uint32(b)+268))
	Gq = *(*int32)(unsafe.Add(a, uint32(iz)+4))
	Gr = m.G32
	if Gq != Gr {
		e6 = -2147483645
		e7 = bR
		goto bM
	}
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(iz)+8))
	t3 = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < t3 {
		goto lY
	}
	*(*int32)(unsafe.Add(a, uint32(iA))) = t3 + 1
lY:
	t4 = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < t4 {
		goto lZ
	}
	*(*int32)(unsafe.Add(a, uint32(iB))) = t4 + 1
lZ:
	iC = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = iB
	iD = 4
	iE = b + 224
	t5 = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < t5 {
		e6 = iD
		e7 = iE
		goto bM
	}
	t6 = t5 + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = t6
	if t6 != 0 {
		e6 = iD
		e7 = iE
		goto bM
	}
	m.Env.X_Py_Dealloc(m, iC)
	a = m.M
	e6 = iD
	e7 = iE
bM:
	Gs = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = Gs
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = c
	Gt = m.G1
	Gu = *(*int32)(unsafe.Add(a, uint32(Gt)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Gu
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dn
	Gv = *(*int32)(unsafe.Add(a, uint32(b)+268))
	do = Fn12411(m, Gv, e7, e6)
	a = m.M
	Gw = *(*int32)(unsafe.Add(a, uint32(b)+260))
	Fn12386(m, Gw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	t7 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < t7 {
		goto d1
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = t8
	if t8 != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
d1:
	iF = *(*int32)(unsafe.Add(a, uint32(b)+268))
	t9 = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < t9 {
		goto d2
	}
	ua = t9 + -1
	*(*int32)(unsafe.Add(a, uint32(iF))) = ua
	if ua != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, iF)
	a = m.M
d2:
	iG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = iG
	if do == iG {
		Z = iG
		aa = dm
		goto c
	}
	e8 = 0
	Fn12486(m, do, e8)
	a = m.M
	ub = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < ub {
		Z = e8
		aa = dm
		goto c
	}
	uc = ub + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = uc
	if uc != 0 {
		Z = e8
		aa = dm
		goto c
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	Z = e8
	aa = dm
	goto c
gZ:
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(iI)+12))
	ue = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < ue {
		goto l0
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = ue + 1
l0:
	uf = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < uf {
		goto l1
	}
	*(*int32)(unsafe.Add(a, uint32(iJ))) = uf + 1
l1:
	iK = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = iJ
	iL = 4
	iM = b + 224
	ug = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < ug {
		fa = iL
		dr = dq
		fb = iM
		goto a1
	}
	uh = ug + -1
	*(*int32)(unsafe.Add(a, uint32(iK))) = uh
	if uh != 0 {
		fa = iL
		dr = dq
		fb = iM
		goto a1
	}
	m.Env.X_Py_Dealloc(m, iK)
	a = m.M
	fa = iL
	dr = dq
	fb = iM
	goto a1
d3:
	bJ = j
	d1 = b
	a2 = k
	d2 = uQ
	a3 = uR
	a4 = e
	a5 = aq
	a6 = E
	a7 = uS
	a8 = i
	a9 = f
	ba = h
	goto F
d4:
	dO = j
	dP = b
	dQ = k
	dR = c
	dS = uN
	dT = uO
	dU = e
	dV = aq
	dW = E
	dX = uP
	dY = i
	dZ = f
	d0 = h
	goto bQ
gV:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	iU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = iU
	GM = m.G9
	bF = Fn12411(m, GM, b+228, -2147483647)
	a = m.M
	if bF != 0 {
		goto l2
	}
	ab = k
	ac = iU
	ad = 216
	ae = d
	af = e
	goto b
gX:
	iQ = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = iQ
	ds = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	ur = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < ur {
		goto l3
	}
	*(*int32)(unsafe.Add(a, uint32(iQ))) = ur + 1
l3:
	us = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < us {
		goto l4
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = us + 1
l4:
	iR = 2
	iS = b + 224
	ut = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < ut {
		fc = iR
		bD = ds
		fd = iS
		goto a0
	}
	uu = ut + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = uu
	if uu != 0 {
		fc = iR
		bD = ds
		fd = iS
		goto a0
	}
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
	fc = iR
	bD = ds
	fd = iS
	goto a0
gY:
	dt = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if dt == 0 {
		p = j
		l = b
		q = k
		n = iT
		r = c
		A = 215
		s = d
		t = e
		u = aq
		v = E
		w = bE
		x = i
		y = f
		z = h
		goto a
	}
	ux = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ux {
		goto l5
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = ux + 1
l5:
	*(*int32)(unsafe.Add(a, uint32(dt)+16)) = bE
	uy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < uy {
		goto l6
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = uy + 1
l6:
	*(*int32)(unsafe.Add(a, uint32(dt)+20)) = k
	if c != 0 {
		uN = dt
		uO = d
		uP = bE
		goto d4
	}
	uQ = dt
	uR = d
	uS = bE
	goto d3
l2:
	uz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < uz {
		goto d5
	}
	uA = uz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = uA
	if uA != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d5:
	GN = m.G5
	if l3 != GN {
		goto l7
	}
	aA = bF
bN:
	dw = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if dw != 0 {
		goto l8
	}
	ab = k
	ac = iU
	ad = 219
	ae = aA
	af = e
	goto b
l7:
	uB = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < uB {
		goto l9
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = uB + 1
l9:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = l3
	GO = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	GP = m.G32
	if GO == GP {
		goto ma
	}
	fe = -2147483647
	dv = 0
	ff = av
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dv
	GQ = *(*int32)(unsafe.Add(a, uint32(b)+268))
	fg = Fn12411(m, GQ, ff, fe)
	a = m.M
	Fn12386(m, dv)
	a = m.M
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+268))
	uG = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < uG {
		goto d6
	}
	uH = uG + -1
	*(*int32)(unsafe.Add(a, uint32(iZ))) = uH
	if uH != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
d6:
	uI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = uI
	if fg != 0 {
		goto mb
	}
	p = j
	l = b
	q = k
	n = 0
	r = c
	A = 218
	s = bF
	t = e
	u = aq
	v = E
	w = uI
	x = i
	y = f
	z = h
	goto a
ma:
	iV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	du = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	uC = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < uC {
		goto mc
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = uC + 1
mc:
	uD = *(*int32)(unsafe.Add(a, uint32(iV)))
	if 1073741823 < uD {
		goto md
	}
	*(*int32)(unsafe.Add(a, uint32(iV))) = uD + 1
md:
	iW = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = iV
	iX = 2
	iY = b + 224
	uE = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < uE {
		fe = iX
		dv = du
		ff = iY
		goto bO
	}
	uF = uE + -1
	*(*int32)(unsafe.Add(a, uint32(iW))) = uF
	if uF != 0 {
		fe = iX
		dv = du
		ff = iY
		goto bO
	}
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
	fe = iX
	dv = du
	ff = iY
	goto bO
mb:
	uJ = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < uJ {
		aA = fg
		goto bN
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = uK
	if uK != 0 {
		aA = fg
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	aA = fg
	goto bN
l8:
	uL = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < uL {
		goto me
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = uL + 1
me:
	*(*int32)(unsafe.Add(a, uint32(dw)+16)) = aA
	uM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < uM {
		goto mf
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = uM + 1
mf:
	*(*int32)(unsafe.Add(a, uint32(dw)+20)) = k
	i0 = 0
	if c == i0 {
		uQ = dw
		uR = aA
		uS = i0
		goto d3
	}
	uN = dw
	uO = aA
	uP = i0
	goto d4
aY:
	dx = aU
	dy = i1
	dz = eS
	dA = e
	dB = by
	goto s
gM:
	GU = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	GV = *(*int32)(unsafe.Add(a, uint32(GU)+84))
	if -1 < GV {
		goto Y
	}
	if -1 < vc {
		goto Y
	}
	GW = *(*int32)(unsafe.Add(a, uint32(bG)+84))
	if GW&1073741824 == 0 {
		goto Y
	}
	GX = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+87)))
	if GX&64 == 0 {
		goto Y
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(bG)+172))
	if i2 == 0 {
		goto mg
	}
	vd = *(*int32)(unsafe.Add(a, uint32(i2)+8))
	if vd < 1 {
		a1 = fl
		goto L
	}
	i3 = i2 + 16
	ve = vd
mh:
	GY = *(*int32)(unsafe.Add(a, uint32(i3)))
	if GY == aZ {
		goto aK
	}
	vf = ve + -1
	if vf == 0 {
		a1 = fl
		goto L
	}
	i3 = i3 + 4
	ve = vf
	goto mh
Y:
	G2 = m.Env.PyErr_GivenExceptionMatches(m, bG, aZ)
	a = m.M
	i5 = G2
	goto cB
mg:
	i4 = bG
mi:
	if i4 == 0 {
		goto mj
	}
	vg = *(*int32)(unsafe.Add(a, uint32(i4)+128))
	if vg != aZ {
		i4 = vg
		goto mi
	}
	goto aK
mj:
	GZ = m.G23
	i5 = base.B2i32(aZ == GZ)
	goto cB
gO:
	vl = m.Env.PyErr_Occurred(m)
	a = m.M
	if vl == 0 {
		goto d7
	}
	G7 = m.G20
	G8 = *(*int32)(unsafe.Add(a, uint32(G7)))
	Ha = m.Env.PyErr_GivenExceptionMatches(m, vl, G8)
	a = m.M
	if Ha != 0 {
		goto mk
	}
	at = 0
	goto i
d7:
	vm = Fn12421(m, i7)
	a = m.M
	if vm != 0 {
		as = vm
		goto cC
	}
	at = 0
	goto i
mk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d7
gP:
	Hc = m.G1
	vp = *(*int32)(unsafe.Add(a, uint32(Hc)+uint32(_consts[239])))
	vq = *(*int32)(unsafe.Add(a, uint32(vn)+72))
	if vq == 0 {
		goto ml
	}
	Hd = m.T0[vq].(func(*base.Module, int32, int32) int32)(m, a0, vp)
	a = m.M
	i8 = Hd
mm:
	if i8 == 0 {
		at = as
		goto i
	}
	cf = i8
	goto cD
ml:
	He = m.Env.PyObject_GetAttr(m, a0, vp)
	a = m.M
	i8 = He
	goto mm
gQ:
	i9 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	ja = *(*int32)(unsafe.Add(a, uint32(as)+12))
	vr = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < vr {
		goto mn
	}
	*(*int32)(unsafe.Add(a, uint32(ja))) = vr + 1
mn:
	vs = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < vs {
		goto mo
	}
	*(*int32)(unsafe.Add(a, uint32(i9))) = vs + 1
mo:
	vt = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < vt {
		goto d8
	}
	vu = vt + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = vu
	if vu != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
d8:
	dD = i9
	vv = 4
	vw = b + 224
	cg = ja
	goto gR
gT:
	jb = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	vM = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < vM {
		goto mp
	}
	*(*int32)(unsafe.Add(a, uint32(jb))) = vM + 1
mp:
	dH = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	if dH != 0 {
		goto mq
	}
	jc = 0
d9:
	dI = jb
	vP = aB
	dJ = jc
	goto gU
mq:
	vN = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < vN {
		jc = dH
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = vN + 1
	jc = dH
	goto d9
eg:
	ws = 107829
	goto eh
}
