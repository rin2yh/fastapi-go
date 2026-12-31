//go:build !arm64 && !amd64

package p4

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p3"
	"math"
	"unsafe"
)

func Fn615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var yG, b, kt, c, yH, yI, yJ, yK, yL, yM, yN, yO, cM, ch, bw, ku int32
	var yP, kv, yQ, yR, yS, yT, yU, yV, yW, eD, ci, bx, kw, yX, kx, yY int32
	var yZ, y0, y1, y2, ky, kz, y3, y4, y5, y6, y7, cj, eE, y8, by, y9 int32
	var kA, za, zb, zc, zd, kB, kC, eF, ze, eG, zf, zg, av, zh, zi, zj int32
	var kD, kE, zk, kF, zl, zm, zn, zo, zp, zq, eH, kG, zr, eI, zs, eJ int32
	var eK, zt, zu, aw, zv, zw, zx, kH, kI, zy, kJ, zz, zA, zB, zC, eL int32
	var zD, eM, zE, zF, ax, zG, zH, zI, kK, kL, zJ, kM, zK, zL, zM, zN int32
	var eN, kN, zO, eO, zP, kO, kP, zQ, zR, zS, eP, kQ, zT, eQ, zU, kR int32
	var eR, eS, zV, zW, ay, zX, zY, zZ, kS, kT, z0, kU, z1, z2, kV, z3 int32
	var z4, z5, z6, eT, kW, z7, eU, z8, kX, eV, bz, kY, z9, Aa, kZ, k0 int32
	var k1, eW, Ab, Ac, az, Ad, Ae, Af, k2, k3, Ag, k4, Ah, Ai, k5, eX int32
	var bA, k6, Aj, Ak, k7, k8, k9, eY, Al, Am, aA, An, Ao, Ap, la, lb int32
	var Aq, lc, Ar, As, cN, At, Au, Av, ld, Aw, eZ, Ax, Ay, aB, Az, AA int32
	var AB, le, lf, AC, lg, AD, AE, lh, AF, li, AG, AH, AI, AJ, AK, lj int32
	var AL, lk, AM, ck, AN, AO, AP, ll, AQ, e0, AR, AS, aC, AT, AU, AV int32
	var lm, ln, AW, lo, AX, AY, lp, AZ, lq, A0, A1, A2, lr, A3, ls, A4 int32
	var e1, A5, A6, o, A7, e2, A8, aa, lt, e3, A9, Ba, aD, Bb, Bc, Bd int32
	var lu, lv, Be, lw, Bf, lx, ly, Bg, lz, lA, e4, Bh, e5, Bi, Bj, aE int32
	var Bk, Bl, Bm, lB, lC, Bn, lD, Bo, Bp, Bq, e6, Br, lE, Bs, aF, Bt int32
	var Bu, Bv, lF, lG, Bw, lH, Bx, By, Bz, BA, e7, BB, BC, p, BD, e8 int32
	var BE, ab, lI, e9, BF, BG, aG, BH, BI, BJ, lJ, lK, BK, lL, BL, lM int32
	var lN, BM, lO, lP, j, BN, BO, BP, lQ, BQ, fa, BR, BS, BT, aH, BU int32
	var BV, BW, lR, lS, BX, lT, BY, BZ, lU, B0, lV, B1, cO, B2, B3, fb int32
	var fc, B4, fd, lW, cP, lX, B5, B6, fe, B7, B8, ff, lY, B9, lZ, Ca int32
	var l5, Cb, cQ, Cc, cR, l6, Cd, Ce, l7, Cf, l8, Cg, Ch, Ci, Cj, cS int32
	var l9, Ck, fg, fh, Cl, fi, ma, cT, mb, Cm, Cn, fj, Co, Cp, fk, mc int32
	var Cq, md, Cr, me, fl, Cs, Ct, mf, Cu, aI, Cv, Cw, Cx, mg, mh, Cy int32
	var mi, Cz, CA, CB, cU, cV, mj, aJ, mk, CC, CD, CE, CF, ml, CG, fm int32
	var CH, CI, CJ, aK, CK, CL, CM, mm, mn, CN, mo, CO, CP, mp, CQ, mq int32
	var CR, cW, CS, CT, fn, fo, CU, fp, mr, cX, ms, CV, CW, fq, CX, CY int32
	var fr, mt, CZ, mu, C0, mv, D, C1, C2, mw, aL, cl, C3, fs, C4, N int32
	var mx, my, C5, aM, C6, C7, C8, C9, Da, mz, Db, ft, cY, Dc, aN, fu int32
	var mA, mB, Dd, mC, mD, fv, fw, De, Df, Dg, Dh, Di, fx, Dj, Dk, Dl int32
	var Dm, mE, mF, mG, mH, mI, mJ, fy, Dn, Do, bB, Dp, fz, fA, Dq, fB int32
	var Dr, Ds, mK, mL, mM, Dt, Du, mN, Dv, mO, Dw, cm, mP, Dx, Dy, Dz int32
	var DA, mQ, DB, fC, DC, DD, DE, aO, DF, DG, DH, mR, mS, DI, mT, DJ int32
	var DK, mU, DL, mV, DM, cZ, DN, DO, fD, fE, DP, fF, mW, c0, mX, DQ int32
	var DR, fG, DS, DT, fH, mY, DU, mZ, DV, m0, E, DW, DX, aP, cn, DY int32
	var fI, DZ, O, m1, m2, D0, aQ, D1, D2, D3, D4, D5, m3, D6, fJ, c1 int32
	var D7, aR, fK, m4, m5, D8, m6, m7, fL, fM, D9, Ea, Eb, Ec, Ed, fN int32
	var Ee, Ef, Eg, Eh, m8, m9, na, nb, nc, nd, fO, Ei, Ej, bC, Ek, fP int32
	var fQ, El, fR, Em, En, ne, nf, ng, Eo, Ep, nh, Eq, ni, Er, F, Es int32
	var fS, Et, Eu, Ev, Ew, Ex, nj, ac, nk, fT, Ey, nl, Ez, aS, EA, EB int32
	var EC, nm, nn, ED, no, EE, np, nq, nr, ns, EF, c2, EG, fU, fV, EH int32
	var fW, c3, c4, nt, EI, EJ, fX, EK, EL, fY, nu, EM, fZ, EN, nv, G int32
	var EO, EP, c5, c6, nw, EQ, nx, ny, P, ER, ES, ET, nz, EU, f0, EV int32
	var EW, EX, aT, EY, EZ, E0, nA, nB, E1, nC, E2, E3, nD, E4, nE, E5 int32
	var c7, E6, E7, f1, f2, E8, f3, nF, c8, nG, E9, Fa, f4, Fb, Fc, f5 int32
	var nH, Fd, nI, Fe, nJ, Ff, Fg, nK, f6, Fh, nL, c9, nM, Fi, f7, Fj int32
	var Fk, S, nN, f8, nO, Fl, Fm, Fn, Fo, f9, nP, nQ, ga, Fp, Fq, bD int32
	var Fr, gb, gc, Fs, gd, Ft, Fu, nR, Fv, Fw, Fx, Fy, Fz, nS, FA, FB int32
	var FC, FD, FE, FF, nT, ge, da, nU, aU, FG, FH, FI, q, FJ, FK, gf int32
	var gg, FL, gh, FM, FN, FO, FP, FQ, gi, gj, FR, gk, FS, FT, FU, FV int32
	var FW, FX, FY, nV, FZ, F0, F1, F2, F3, gl, nW, nX, nY, nZ, gm, n0 int32
	var n1, F4, F5, gn, n2, n3, n4, n5, F6, n6, F7, n7, F8, ad, F9, Ga int32
	var Gb, n8, Gc, n9, Gd, db, oa, Ge, Gf, Gg, Gh, co, Gi, Gj, Gk, gp int32
	var Gl, Gm, Gn, aV, Go, Gp, Gq, ob, oc, Gr, od, Gs, Gt, Gu, dc, d int32
	var Gv, Gw, gq, gr, Gx, gs, oe, dd, of, Gy, Gz, gt, GA, GB, gu, og int32
	var GC, oh, GD, oi, oj, ok, GE, GF, gv, ol, om, gw, on, ae, oo, gx int32
	var op, GG, T, oq, GH, GI, GJ, aW, GK, GL, GM, GN, GO, GP, GQ, GR int32
	var GS, or, GT, GU, GV, GW, GX, GY, os, gy, de, ot, aX, GZ, G3, G7 int32
	var r, G8, G9, gz, gA, Ha, gB, Hb, Hc, Hd, He, Hf, gC, gD, Hg, gE int32
	var Hh, Hi, Hj, Hk, Hl, Hm, Hn, ou, Ho, Hp, Hq, Hr, Hs, gF, ov, ow int32
	var ox, oy, Ht, Hu, gG, oz, oA, oB, oC, oD, oE, oF, oG, oH, Hv, Hw int32
	var s, Hx, Hy, oI, oJ, gH, Hz, HA, oK, HB, aY, HC, HD, HE, oL, oM int32
	var HF, oN, HG, HH, df, e, HI, HJ, gI, gJ, HK, gK, oO, dg, oP, HL int32
	var HM, gL, HN, HO, gM, oQ, HP, oR, HQ, oS, oT, oU, oV, oW, HR, HS int32
	var gN, oX, oY, gO, oZ, af, o0, gP, o1, HT, U, o2, HU, HV, HW, aZ int32
	var HX, HY, HZ, H0, H1, H2, H3, H4, H5, o3, H6, H7, H8, H9, Ia, Ib int32
	var o4, gQ, dh, o5, a0, Ic, Id, Ie, t, If, Ig, gR, gS, Ih, gT, Ii int32
	var Ij, Ik, Il, Im, gU, gV, In, gW, Io, Ip, Iq, Ir, Is, It, Iu, o6 int32
	var Iv, Iw, Ix, Iy, Iz, gX, o7, o8, o9, pa, IA, IB, gY, pb, pc, pd int32
	var pe, pf, pg, ph, pi, pj, IC, ID, di, dj, IE, IF, IG, gZ, g0, IH int32
	var g1, pk, dk, pl, II, IJ, g2, IK, IL, g3, pm, IM, pn, IN, po, g4 int32
	var IO, IP, pp, IQ, a1, IR, IS, IT, pq, pr, IU, ps, IV, IW, IX, IY int32
	var g5, pt, IZ, cp, g6, I0, pu, dl, pv, I1, g7, I2, I3, V, pw, g8 int32
	var px, I4, I5, I6, I7, g9, py, pz, ha, I8, I9, bE, Ja, hb, hc, Jb int32
	var hd, Jc, Jd, pA, Je, Jf, Jg, Jh, Ji, pB, Jj, Jk, Jl, Jm, Jn, Jo int32
	var pC, he, dm, pD, a2, Jp, Jq, Jr, u, Js, Jt, hf, hg, Ju, hh, Jv int32
	var Jw, Jx, Jy, Jz, hi, hj, JA, hk, JB, JC, JD, JE, JF, JG, JH, pE int32
	var JI, JJ, JK, JL, JM, hl, pF, pG, pH, pI, hm, pJ, pK, JN, JO, hn int32
	var pL, pM, pN, pO, JP, pP, JQ, pQ, JR, ag, JS, JT, pR, JU, ho, JV int32
	var JW, dn, pS, JX, JY, JZ, J0, J1, J2, pT, pU, J3, J4, J5, hp, J6 int32
	var J7, J8, do, dp, J9, cq, Ka, pV, Kb, Kc, pW, Kd, Ke, hq, Kf, Kg int32
	var Kh, pX, cr, Ki, pY, Kj, Kk, pZ, Kl, Km, Kn, p0, bF, p1, Ko, p2 int32
	var Kp, p3, p4, p5, Kq, Kr, hr, Ks, Kt, Ku, p6, p7, Kv, p8, ah, Kw int32
	var bG, p9, Kx, Ky, Kz, KA, qa, KB, bH, qb, qc, KC, qd, qe, qf, qg int32
	var cs, qh, KD, KE, KF, dq, qi, KG, KH, KI, KJ, dr, qj, qk, ql, qm int32
	var KK, KL, bI, hs, KM, KN, KO, KP, qn, qo, KQ, KR, KS, KT, W, KU int32
	var KV, KW, KX, KY, KZ, K0, K1, qp, qq, K2, K3, K4, qr, qs, l, K5 int32
	var qt, K6, K7, ht, ds, K8, a3, hu, qu, qv, K9, qw, qx, hv, hw, La int32
	var Lb, Lc, Ld, Le, hx, Lf, Lg, hy, Lh, Li, Lj, Lk, Ll, dt, Lm, Ln int32
	var qy, Lo, Lp, hz, qz, ai, qA, qB, X, hA, qC, a4, h, y, qD, Lq int32
	var Lr, Ls, ct, du, qE, Lt, qF, Lu, Lv, qG, Lw, Lx, Ly, Lz, qH, LA int32
	var LB, qI, LC, z, hB, hC, qJ, dv, qK, LD, n, qL, bJ, qM, qN, LE int32
	var LF, LG, LH, LI, LJ, LK, LL, LM, i, LN, LO, LP, hD, qO, LQ, LR int32
	var qP, LS, qQ, LT, qR, qS, qT, LU, LV, LW, dw, qU, qV, a5, a6, qW int32
	var LX, LY, qX, qY, qZ, LZ, L0, L7, q0, Ma, q1, q2, q3, q4, Mb, Mc int32
	var f, Md, Me, hE, dx, Mf, a7, hF, q5, q6, Mg, q7, q8, hG, hH, Mh int32
	var Mi, Mj, Mk, Ml, hI, Mm, Mn, Mo, q9, Mp, hJ, dy, Mq, a8, hK, ra int32
	var rb, Mr, rc, rd, hL, hM, Ms, Mt, Mu, Mv, Mw, hN, Mx, My, re, rf int32
	var Mz, MA, rg, rh, ri, rj, rk, rl, dz, dA, rm, rn, ro, rp, dB, rq int32
	var rr, MB, MC, rs, aj, MD, ME, rt, A, H, I, MF, MG, ru, rv, rw int32
	var rx, ry, rz, rA, rB, cu, bK, rC, rD, MH, ak, MI, rE, MJ, al, MK int32
	var hO, ML, Q, rF, rG, MM, rH, rI, MN, MO, MP, MQ, MR, MS, hP, rJ int32
	var MT, hQ, MU, rK, MV, bL, MW, rL, MX, MY, hR, MZ, M0, M1, am, dC int32
	var M2, M3, hS, hT, M4, hU, rM, dD, rN, M5, M6, hV, M7, M8, hW, rO int32
	var M9, rP, Na, rQ, Nb, Nc, hX, Nd, Ne, Nf, a9, Ng, Nh, Ni, rR, rS int32
	var Nj, rT, Nk, Nl, rU, hY, Nm, Nn, bM, No, hZ, h0, Np, h1, Nq, Nr int32
	var rV, rW, rX, h2, rY, rZ, h3, r0, Ns, Nt, Nu, dE, r1, r2, dF, r3 int32
	var Nv, Nw, Nx, Ny, r4, Nz, h4, NA, NB, ba, NC, ND, NE, r5, r6, NF int32
	var r7, NG, NH, r8, NI, r9, NJ, h5, NK, sa, NL, NM, NN, NO, sb, NP int32
	var sc, NQ, dG, NR, NS, NT, sd, NU, h6, NV, NW, NX, bb, NY, NZ, N0 int32
	var se, sf, N1, sg, N2, N3, sh, N4, si, N5, dH, N6, N7, h7, h8, N8 int32
	var h9, sj, dI, sk, N9, Oa, ia, Ob, Oc, ib, sl, Od, sm, Oe, sn, Of int32
	var Og, so, ic, Oh, Oi, bN, Oj, id, ie, Ok, ig, Ol, Om, sp, On, Oo int32
	var sq, Op, sr, Oq, ih, Y, Or, bO, dJ, ss, Os, st, su, sv, sw, Ot int32
	var Ou, sx, sy, ii, ij, Ov, ik, Ow, il, sz, sA, Ox, Oy, Oz, sB, OA int32
	var sC, OB, OC, OD, OE, OF, dK, cv, cw, im, OG, OH, bc, OI, OJ, OK int32
	var sD, sE, OL, sF, OM, ON, dL, OO, bP, OP, OQ, sG, OR, OS, dM, sH int32
	var sI, sJ, OT, bd, bQ, sK, OU, OV, OW, OX, in, OY, OZ, O0, O1, O2 int32
	var sL, sM, O3, O4, sN, O5, O6, O7, io, O8, O9, Pa, Pb, an, ip, sO int32
	var sP, Pc, sQ, sR, sS, sT, sU, sV, Pd, Pe, sW, iq, sX, Pf, sY, sZ int32
	var s0, s1, Pg, ir, dN, s2, Ph, Pi, s3, Pj, is, s4, Pk, dO, cx, Pl int32
	var dP, s5, Pm, dQ, Pn, it, dR, Po, s6, Pp, s7, s8, iu, Pq, Pr, Ps int32
	var be, Pt, Pu, Pv, s9, ta, Pw, tb, Px, Py, Pz, cy, J, PA, PB, PC int32
	var tc, td, te, iv, tf, PD, tg, th, ti, PE, cz, tj, tk, PF, tl, tm int32
	var tn, PG, dS, iw, to, tp, ix, tq, PH, ao, iy, tr, PI, PJ, ts, bR int32
	var tt, PK, tu, PL, tv, tw, tx, PM, dT, ty, PN, tz, PO, dU, PP, PQ int32
	var PR, tA, iz, tB, dV, PS, tC, PT, dW, PU, tD, PV, tE, PW, PX, iA int32
	var iB, PY, PZ, tF, P0, tG, P1, iC, tH, P2, P3, tI, bS, tJ, P4, tK int32
	var P5, tL, tM, tN, P6, P7, tO, P8, dX, P9, tP, Qa, tQ, Qb, tR, tS int32
	var Qc, Qd, tT, ap, Qe, Qf, tU, bT, tV, Qg, tW, Qh, tX, tY, tZ, Qi int32
	var Qj, Qk, iD, iE, Ql, Qm, iF, Qn, Qo, Qp, Qq, Qr, Qs, Qt, Qu, Qv int32
	var t0, t1, t2, Qw, B, Qx, Qy, iG, Qz, QA, t3, dY, QB, QC, QD, QE int32
	var t4, iH, QF, QG, QH, t5, bU, dZ, QI, QJ, QK, t6, t7, t8, QL, t9 int32
	var QM, QN, ua, bV, d0, QO, QP, QQ, ub, d1, cA, QR, QS, uc, ud, ue int32
	var QT, iI, QU, d2, QV, bf, iJ, uf, QW, ug, iK, QX, QY, QZ, Q0, Q1 int32
	var cB, Q2, bW, bX, uh, bg, Q3, iL, Q4, Q5, cC, Q6, iM, ui, uj, Q7 int32
	var Q8, iN, Q9, R, uk, ul, Ra, bh, Rb, bY, iO, um, Rc, Rd, Re, un int32
	var uo, iP, Rf, up, cD, uq, ur, iQ, iR, iS, iT, aq, iU, us, Rg, Rh int32
	var Ri, d3, ut, Rj, iV, Rk, d4, Rl, Rm, uu, iW, uv, d5, Rn, uw, iX int32
	var iY, Ro, Rp, ux, Rq, iZ, uy, Rr, Rs, Rt, uz, Ru, d6, Rv, uA, Rw int32
	var uB, Rx, d7, Ry, uC, Rz, uD, i0, uE, RA, C, RB, RC, i1, RD, RE int32
	var uF, uG, uH, RF, uI, uJ, RG, bZ, uK, RH, uL, RI, uM, uN, uO, RJ int32
	var RK, RL, i2, RM, RN, uP, cE, v, x, uQ, i3, w, d8, d9, ea, uR int32
	var RO, RP, i4, RQ, RR, i5, uS, uT, RS, eb, i6, uU, RT, i7, RU, i8 int32
	var RV, i9, cF, ec, RW, uV, cG, RX, uW, ed, RY, k, RZ, R0, uX, uY int32
	var R1, R2, uZ, R3, ja, R4, R5, R6, R7, u0, R8, b0, u1, R9, u2, Sa int32
	var u3, u4, u5, Sb, Sc, Sd, Se, Sf, Sg, Sh, jb, u6, u7, Si, bi, jc int32
	var u8, u9, Sj, va, vb, jd, je, Sk, Sl, Sm, Sn, So, jf, Sp, Sq, Sr int32
	var Ss, St, Su, Sv, Sw, Sx, Sy, Sz, SA, SB, SC, SD, jg, vc, vd, SE int32
	var bj, jh, ve, vf, SF, vg, vh, ji, jj, SG, SH, SI, SJ, SK, jk, SL int32
	var K, SM, SN, SO, vi, SP, SQ, SR, SS, ST, vj, vk, SU, SV, SW, SX int32
	var SY, SZ, S0, S1, S2, S3, S4, vl, vm, vn, S5, b1, vo, S6, vp, S7 int32
	var vq, vr, vs, vt, jl, b2, vu, S8, S9, vv, vw, vx, Ta, Tb, Tc, vy int32
	var Td, jm, Te, Tf, bk, Tg, Th, Ti, vz, vA, Tj, vB, Tk, Tl, vC, ee int32
	var Tm, Tn, vD, b3, ef, To, Tp, Tq, vE, vF, vG, Tr, vH, Ts, Tt, vI int32
	var b4, eg, Tu, Tv, Tw, vJ, ar, vK, jn, Tx, Ty, bl, Tz, TA, TB, vL int32
	var vM, TC, vN, TD, vO, vP, TE, vQ, TF, TG, vR, vS, TH, TI, vT, cH int32
	var TJ, TK, vU, b5, eh, TL, vV, TM, TN, vW, vX, vY, TO, vZ, TP, TQ int32
	var v0, b6, ei, TR, v1, TS, TT, v2, as, v3, jo, TU, TV, bm, TW, TX int32
	var TY, v4, v5, TZ, v6, T1, v7, v8, T2, v9, wa, T3, T4, b7, T5, cI int32
	var jp, jq, T6, T7, T8, T9, wb, wc, Ua, Ub, cJ, cK, Uc, Ud, Ue, Uf int32
	var Ug, Uh, Ui, ej, Uj, Uk, wd, we, ek, wf, wg, bn, Ul, Um, wh, wi int32
	var wj, wk, wl, wm, jr, Un, wn, wo, Uo, Up, Uq, Ur, Us, wp, Z, Ut int32
	var js, el, Uu, bo, jt, wq, wr, Uv, ws, wt, ju, jv, Uw, Ux, Uy, Uz int32
	var UA, jw, UB, UC, em, wu, wv, ww, wx, b8, wy, UD, wz, UE, wA, wB int32
	var wC, UF, UG, UH, UI, wD, b9, wE, UJ, wF, UK, wG, wH, wI, UL, UM int32
	var wJ, UN, UO, UP, wK, wL, jx, jy, wM, UQ, wN, UR, wO, US, UT, UU int32
	var UV, en, wP, wQ, eo, wR, wS, wT, wU, wV, ca, wW, UW, wX, UX, wY int32
	var wZ, w0, UY, UZ, U0, U1, U2, jz, w1, jA, U3, U4, cb, U5, jB, jC int32
	var U6, jD, U7, U8, w2, w3, w4, w5, w6, w7, w8, w9, jE, U9, jF, xa int32
	var xb, xc, Va, jG, xd, jH, Vb, Vc, cc, Vd, jI, jJ, Ve, jK, Vf, Vg int32
	var xe, xf, xg, xh, xi, xj, jL, Vh, jM, xk, Vi, xl, jN, xm, at, jO int32
	var cd, xn, bp, Vj, xo, xp, jP, Vk, Vl, ce, Vm, jQ, jR, Vn, jS, Vo int32
	var Vp, xq, Vq, Vr, Vs, Vt, Vu, Vv, Vw, Vx, Vy, Vz, VA, xr, VB, jT int32
	var ep, VC, bq, jU, xs, xt, VD, xu, xv, jV, jW, VE, VF, VG, VH, VI int32
	var jX, VJ, VK, VL, VM, xw, xx, xy, xz, eq, er, xA, xB, xC, xD, xE int32
	var xF, xG, xH, xI, xJ, VN, VO, VP, br, au, jY, xK, VQ, VR, xL, xM int32
	var jZ, VS, VT, cf, VU, j0, j1, VV, j2, VW, VX, xN, VY, VZ, V0, V1 int32
	var V2, V3, V4, V5, V6, V7, V8, xO, es, bs, V9, bt, Wa, Wb, j3, j4 int32
	var Wc, j5, Wd, We, Wf, Wg, Wh, Wi, Wj, Wk, xP, Wl, Wm, Wn, j6, xQ int32
	var xR, xS, xT, j7, xU, xV, xW, j8, xX, xY, j9, et, xZ, ka, kb, Wo int32
	var kc, x0, Wp, Wq, Wr, Ws, Wt, Wu, Wv, Ww, Wx, Wy, Wz, x1, eu, bu int32
	var WA, bv, WB, WC, kd, ke, WD, kf, WE, WF, WG, WH, WI, WJ, WK, WL int32
	var x2, WM, WN, WO, kg, x3, x4, x5, x6, kh, x7, x8, x9, ya, yb, WP int32
	var ki, yc, kj, WQ, WR, cg, WS, kk, kl, WT, km, WU, WV, yd, WW, WX int32
	var WY, WZ, W0, kn, W1, ye, ev, ew, ex, W2, yf, yg, ey, ez, eA, W3 int32
	var yh int32
	var W4, W5, W6, W7, W8, W9, Xa, Xb, Xc, Xd, Xe, Xf, Xg, Xh, Xi, Xj int64
	var Xk, Xl, Xm, Xn, Xo, Xp, Xq, Xr, Xs, Xt, Xu, Xv, Xw, Xx, Xy, Xz int64
	var XA, XB, XC, XD, XE, XF, XG, XH, XI, XJ, XK, XL, XM, XN, XO, XP int64
	var XQ, XR, XS, yi, XT, XU, XV, XW, XX, XY, yj, XZ, X0, X1, X2, X3 int64
	var X4, yk, X5, X6, X7, X8, X9, Ya, Yb, yl, Yc, Yd, Ye, Yf, ym, Yg int64
	var Yh, Yi, Yj, Yk, Yl, Ym, Yn, Yo, Yp, Yq, yn, Yr, Ys, Yt, Yu, yo int64
	var Yv, Yw, Yx, Yy, Yz, YA, YB, YC, YD, YE, YF, YG, YH, YI, YJ, yp int64
	var YK, YL, YM, YN, YO, YP, YQ, YR, YS, YT, YU, YV, YW, yq, YX, YY int64
	var YZ, Y0, Y1, Y2, Y3, Y4, Y5, Y6, Y7, Y8, Y9, Za, Zb, yr, Zc, Zd int64
	var Ze, Zf, Zg, Zh, Zi, ys, Zj, Zk, Zl, Zm, Zn, Zo, Zp, Zq, Zr, Zs int64
	var Zt, Zu, yt, Zv, Zw, Zx, Zy, Zz, ZA, ZB, ZC, ZD, ZE, ZF, ZG, ZH int64
	var ZI, ZJ, ZK, ZL, ZM, ZN, ZO, ZP, ZQ, ZR, ZS, ZT, ZU, ZV, ZW, ZX int64
	var ZY, ZZ, Z0, Z1, Z2, Z3, Z4, Z5, Z6, Z7, Z8, Z9, aaa, aab, aac, aad int64
	var aae, aaf, aag, aah, aai, aaj, aak, aal, aam, aan, aao, aap, aaq, yu, yv, yw int64
	var aar, aas, aat, aau, aav, aaw, aax, aay, aaz, aaA, aaB, aaC, aaD, yx, aaE, aaF int64
	var aaG, aaH, yy, aaI, aaJ, aaK, aaL, aaM, yz, aaN, aaO, aaP, aaQ, aaR, aaS, aaT int64
	var aaU, ko, aaV, aaW, aaX, yA, aaY, aaZ, aa0, aa1, aa2, aa3, aa4, aa5, kp, aa6 int64
	var aa7, aa8, aa9, aba, abb, abc, abd, abe, abf, abg, abh, abi, abj, abk, abl, abm int64
	var abn, abo, abp, abq, abr, abs, abt, abu, abv, kq, yB, kr, eB, yC, ks, eC int64
	var abw, abx, aby, abz, abA, abB, abC, abD, abE, abF, abG, abH, abI, yD, abJ, abK int64
	var abL, abM, abN, abO, abP, abQ, abR, abS, abT, abU, abV, abW, abX, abY, abZ, ab0 int64
	var ab1, ab2, ab3, ab4, ab5, yE, ab6, ab7, ab8, ab9, aca, acb, acc, acd, ace, acf int64
	var acg, ach, aci, acj, ack, acl, acm, L, g, acn, yF, aco, acp, acq, acr, acs int64
	var act, acu, acv, acw, acx, acy, acz, acA, acB, acC, acD, acE, acF, acG, acH, acI int64
	var acJ, acK, acL, acM, acN, acO, acP, acQ, acR, acS, acT, acU, acV, acW, acX, acY int64
	var acZ, ac0, ac1, ac2, ac3, ac4, ac5, ac6, ac7, ac8, ac9, ada, adb, adc, add, ade int64
	var adf, adg, adh, adi, adj, adk, adl, adm, adn, ado, adp, adq, adr, ads, adt, adu int64
	var adv, adw, adx, ady, adz, adA, adB, adC, adD, adE, adF, adG, adH, adI, adJ, adK int64
	var adL, adM, adN, adO, adP, adQ, adR, adS int64
	var cL float64
	_, _, _, _, _ = PU, P9, Rv, Ry, Ub
	yG = m.G0
	b = yG - 464
	m.G0 = b
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	c = l1
cR:
	yH = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch yH {
	default:
	case 1:
		goto cS
	case 2:
		goto cT
	case 3:
		goto cU
	case 4:
		goto cV
	case 5:
		goto cW
	case 6:
		goto cX
	case 7:
		goto cY
	case 8:
		goto cZ
	case 9:
		goto c0
	case 10:
		goto c1
	case 11:
		goto c2
	case 12:
		goto c3
	case 13:
		goto c4
	case 14:
		goto c5
	case 15:
		goto c6
	case 16:
		goto c7
	case 17:
		goto c8
	case 18:
		goto c9
	case 19:
		goto da
	case 20:
		goto db
	case 21:
		goto dc
	case 22:
		goto dd
	case 23:
		goto de
	case 24:
		goto df
	case 25:
		goto dg
	case 26:
		goto dh
	case 27:
		goto di
	case 28:
		goto dj
	case 29:
		goto dk
	case 30:
		goto dl
	case 31:
		goto dm
	case 32:
		goto dn
	case 33:
		goto do
	case 34:
		goto dp
	case 35:
		goto dq
	case 36:
		goto dr
	case 37:
		goto ds
	case 38:
		goto dt
	case 39:
		goto du
	case 40:
		goto dv
	case 41:
		goto dw
	case 42:
		goto dx
	case 43:
		goto dy
	case 44:
		goto dz
	case 45:
		goto dA
	case 46:
		goto dB
	case 47:
		goto dC
	case 48:
		goto dD
	}
	Fn526(m, b+416, c+4, l2, l4)
	a = m.M
	yI = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if yI != 1 {
		goto dE
	}
	W4 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W4
	W5 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W5
	W6 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W6
	W7 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W7
	yJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	yK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn527(m, b+232, b+64, yJ, yK, l4)
	a = m.M
	yL = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if yL == 0 {
		goto dF
	}
	W8 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = W8
	W9 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = W9
	Xa = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Xa
	Xb = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Xb
	Fn620(m, b+216, b+376)
	a = m.M
	yM = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = yM
	Xc = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Xc
a:
	m.G0 = b + 464
	return
l:
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = yN
	adS = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = ey
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = ez
	W3 = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = W3 + 43
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = adS
	yh = b + 376
	Fn626(m, l0, eA+8, yh, l3, l4)
	a = m.M
	Fn363(m, b+232)
	a = m.M
	Fn398(m, yh)
	a = m.M
	goto a
x:
	if ch != 0 {
		goto dG
	}
	ey = 0
	ez = bw
	eA = cM
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = yV
	adR = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = ev
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = ew
	W2 = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = W2 + 43
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = adR
	yf = b + 376
	Fn626(m, l0, ex+8, yf, l3, l4)
	a = m.M
	Fn363(m, b+232)
	a = m.M
	Fn398(m, yf)
	a = m.M
	goto a
y:
	if ci != 0 {
		goto dH
	}
	ev = 0
	ew = bx
	ex = eD
	goto m
z:
	W1 = *(*int32)(unsafe.Add(a, uint32(kn)))
	c = W1 + 8
	goto cR
g:
	WZ = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if WZ == -1 {
		goto dI
	}
	W0 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W0
	adQ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0))) = adQ
	goto a
n:
	WW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn615(m, b+232, WW+8, l2, l3, l4)
	a = m.M
	WX = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if WX == -1 {
		goto dJ
	}
	WY = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = WY
	adP = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = adP
	goto g
ac:
	Fn331(m, b+232)
	a = m.M
	goto a
ad:
	Fn630(m, b+232)
	a = m.M
	goto a
ae:
	Fn634(m, b+232)
	a = m.M
	goto a
A:
	if cQ == 0 {
		goto af
	}
	xW = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < xW {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = xW + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = Cc
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = 1
	j8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < j8 {
		xY = j8
		goto dK
	}
	xX = j8 + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = xX
	xY = xX
dK:
	j9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if j9 == 0 {
		ki = xY
		goto ag
	}
	et = b + 240
	xZ = 0
	ka = xZ
	kb = xZ
dL:
	Wo = *(*int32)(unsafe.Add(a, uint32(j)+12))
	kc = *(*int32)(unsafe.Add(a, uint32(Wo+ka)))
	x0 = *(*int32)(unsafe.Add(a, uint32(kc)))
	if 1073741823 < x0 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(kc))) = x0 + 1
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = kc
	Fn517(m, b+232, b+376, kb)
	a = m.M
	Wp = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if Wp == 0 {
		goto dN
	}
	adH = *(*int64)(unsafe.Add(a, uint32(et)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = adH
	adI = *(*int64)(unsafe.Add(a, uint32(et)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = adI
	adJ = *(*int64)(unsafe.Add(a, uint32(et)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = adJ
	adK = *(*int64)(unsafe.Add(a, uint32(et)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = adK
	Fn620(m, b+64, b+416)
	a = m.M
	adL = *(*int64)(unsafe.Add(a, uint32(b)+64))
	Wq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Wq
	*(*int64)(unsafe.Add(a, uint32(l0))) = adL
dO:
	kg = *(*int32)(unsafe.Add(a, uint32(b)+200))
	x3 = *(*int32)(unsafe.Add(a, uint32(kg)))
	if 1073741823 < x3 {
		goto ah
	}
	x4 = x3 + -1
	*(*int32)(unsafe.Add(a, uint32(kg))) = x4
	if x4 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, kg)
	a = m.M
ah:
	x5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x5 {
		goto ai
	}
	x6 = x5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = x6
	if x6 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ai:
	Fn407(m, b+376)
	a = m.M
	goto a
B:
	if cU == 0 {
		goto aj
	}
	xI = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < xI {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = xI + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l9
	xJ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = xJ
	VN = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn406(m, b+232, VN)
	a = m.M
	VO = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if VO != xJ {
		goto dP
	}
	adl = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = adl
	adm = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = adm
	adn = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = adn
	ado = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ado
	Fn620(m, b+376, b+416)
	a = m.M
	adp = *(*int64)(unsafe.Add(a, uint32(b)+376))
	VP = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = VP
	*(*int64)(unsafe.Add(a, uint32(l0))) = adp
	Fn407(m, b+64)
	a = m.M
	goto a
C:
	if c5 == 0 {
		goto ak
	}
	xl = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < xl {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = xl + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c + 8
	jN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jN
	xm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < xm {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = xm + 1
dQ:
	at = b + 240
	jO = jN
	cd = EO
dR:
	Fn297(m, b+232, F)
	a = m.M
	xn = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if xn == 2 {
		goto dS
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+236))
	ac4 = *(*int64)(unsafe.Add(a, uint32(at)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ac4
	ac5 = *(*int64)(unsafe.Add(a, uint32(at)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ac5
	ac6 = *(*int64)(unsafe.Add(a, uint32(at)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ac6
	ac7 = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ac7
	if xn&1 == 0 {
		goto dT
	}
	ac8 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ac8
	ac9 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac9
	ada = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ada
	adb = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = adb
	Fn620(m, b+416, b+232)
	a = m.M
	adc = *(*int64)(unsafe.Add(a, uint32(b)+416))
	Vj = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Vj
	*(*int64)(unsafe.Add(a, uint32(l0))) = adc
D:
	xy = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < xy {
		goto al
	}
	xz = xy + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = xz
	if xz != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
al:
	Fn407(m, b+64)
	a = m.M
	goto a
dU:
	acZ = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = acZ
	ac0 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ac0
	ac1 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ac1
	ac2 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ac2
	Fn620(m, b+376, b+416)
	a = m.M
	ac3 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	Vi = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Vi
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac3
	goto a
o:
	xh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < xh {
		goto am
	}
	xi = xh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = xi
	if xi != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
am:
	xj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= xj {
		goto a
	}
	jL = xj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jL
	if jL != 0 {
		jM = jL
		goto dV
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Vh = *(*int32)(unsafe.Add(a, uint32(d)))
	jM = Vh
dV:
	if 1073741823 < jM {
		goto a
	}
	xk = jM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = xk
	if xk != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
an:
	if 1073741823 < jG {
		goto ao
	}
	xd = jG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = xd
	if xd != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ao:
	acY = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = acY
	jH = b + 232
	Vb = int32(*(*uint8)(unsafe.Add(a, uint32(jH))))
	if Vb == 1 {
		goto dW
	}
	Vc = int32(*(*uint8)(unsafe.Add(a, uint32(jH)+1)))
	if Vc == 0 {
		goto dX
	}
	cc = *(*int32)(unsafe.Add(a, uint32(jH)+4))
	Vd = *(*int32)(unsafe.Add(a, uint32(cc)))
	jI = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	if Vd != jI {
		jK = jI
		goto dY
	}
	jJ = 1
	Fn255(m, cc, jI, jJ, jJ, jJ)
	a = m.M
	Ve = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	jK = Ve
dY:
	*(*int32)(unsafe.Add(a, uint32(cc)+8)) = jK + 1
	Vf = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	Vg = 125
	*(*uint8)(unsafe.Add(a, uint32(Vf+jK))) = uint8(Vg)
dX:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	xf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < xf {
		goto a
	}
	xg = xf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = xg
	if xg != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
dZ:
	Va = *(*int32)(unsafe.Add(a, uint32(d)))
	jG = Va
	goto an
p:
	w7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < w7 {
		goto ap
	}
	w8 = w7 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = w8
	if w8 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ap:
	w9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= w9 {
		goto E
	}
	jE = w9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = jE
	if jE != 0 {
		jF = jE
		goto d0
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	U9 = *(*int32)(unsafe.Add(a, uint32(e)))
	jF = U9
d0:
	if 1073741823 < jF {
		goto E
	}
	xa = jF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = xa
	if xa != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	xb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < xb {
		goto a
	}
	xc = xb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = xc
	if xc != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
aq:
	if 1073741823 < jz {
		goto ar
	}
	w1 = jz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w1
	if w1 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ar:
	acX = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = acX
	jA = b + 232
	U3 = int32(*(*uint8)(unsafe.Add(a, uint32(jA))))
	if U3 == 1 {
		goto d1
	}
	U4 = int32(*(*uint8)(unsafe.Add(a, uint32(jA)+1)))
	if U4 == 0 {
		goto d2
	}
	cb = *(*int32)(unsafe.Add(a, uint32(jA)+4))
	U5 = *(*int32)(unsafe.Add(a, uint32(cb)))
	jB = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	if U5 != jB {
		jD = jB
		goto d3
	}
	jC = 1
	Fn255(m, cb, jB, jC, jC, jC)
	a = m.M
	U6 = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	jD = U6
d3:
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = jD + 1
	U7 = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	U8 = 125
	*(*uint8)(unsafe.Add(a, uint32(U7+jD))) = uint8(U8)
d2:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	w3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w3 {
		goto as
	}
	w4 = w3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w4
	if w4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
as:
	w5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < w5 {
		goto a
	}
	w6 = w5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = w6
	if w6 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
d4:
	U2 = *(*int32)(unsafe.Add(a, uint32(e)))
	jz = U2
	goto aq
b:
	U0 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if U0 == -1 {
		goto d5
	}
	U1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U1
	acW = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = acW
	goto a
F:
	wV = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	ca = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	wW = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < wW {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = wW + 1
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = ca
	UW = Fn314(m, wV, l2, b+376)
	a = m.M
	wX = UW & 255
	if wX != 39 {
		wY = wX
		goto d7
	}
	UX = Fn315(m, wV, l2)
	a = m.M
	wY = UX & 255
d7:
	wZ = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < wZ {
		goto at
	}
	w0 = wZ + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = w0
	if w0 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
at:
	Fn632(m, b+232, wY, l2, l3, l4)
	a = m.M
	UY = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if UY == -1 {
		goto d8
	}
	UZ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = UZ
	acV = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = acV
	goto b
G:
	jy = *(*int32)(unsafe.Add(a, uint32(do)))
	wM = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < wM {
		wN = jy
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(jy))) = wM + 1
	UQ = *(*int32)(unsafe.Add(a, uint32(do)))
	wN = UQ
d9:
	UR = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	*(*int32)(unsafe.Add(a, uint32(l4)+212)) = wN
	wO = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < wO {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = wO + 1
ea:
	US = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = dp
	UT = *(*int32)(unsafe.Add(a, uint32(jx)))
	Fn615(m, b+232, UT+8, b+216, l3, l4)
	a = m.M
	UU = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if UU == -1 {
		goto eb
	}
	UV = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = UV
	acU = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = acU
ec:
	en = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = US
	if en == 0 {
		goto H
	}
	wP = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < wP {
		goto H
	}
	wQ = wP + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = wQ
	if wQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
H:
	eo = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	*(*int32)(unsafe.Add(a, uint32(l4)+212)) = UR
	if eo == 0 {
		goto I
	}
	wR = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < wR {
		goto I
	}
	wS = wR + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = wS
	if wS != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
I:
	wT = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < wT {
		goto b
	}
	wU = wT + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = wU
	if wU != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	goto b
au:
	jx = c + 20
	goto G
J:
	if KM == 0 {
		goto b
	}
	if hs == 0 {
		goto ed
	}
	wJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if wJ == 0 {
		goto ee
	}
	m.T0[wJ].(func(*base.Module, int32))(m, hs)
	a = m.M
ee:
	UN = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if UN == 0 {
		goto b
	}
	m.Env.Free(m, hs)
	a = m.M
	goto b
K:
	wD = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	b9 = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	wE = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < wE {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = wE + 1
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = b9
	UJ = Fn314(m, wD, l2, b+232)
	a = m.M
	wF = UJ & 255
	if wF != 39 {
		wG = wF
		goto eg
	}
	UK = Fn315(m, wD, l2)
	a = m.M
	wG = UK & 255
eg:
	wH = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < wH {
		goto av
	}
	wI = wH + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = wI
	if wI != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
av:
	Fn632(m, b+232, wG, l2, l3, l4)
	a = m.M
	UL = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if UL == -1 {
		goto eh
	}
	UM = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = UM
	acT = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = acT
	goto J
d:
	UH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if UH == -1 {
		goto ei
	}
	UI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = UI
	acS = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = acS
	goto a
L:
	wx = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	b8 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	wy = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < wy {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = wy + 1
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = b8
	UD = Fn314(m, wx, l2, b+376)
	a = m.M
	wz = UD & 255
	if wz != 39 {
		wA = wz
		goto ek
	}
	UE = Fn315(m, wx, l2)
	a = m.M
	wA = UE & 255
ek:
	wB = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < wB {
		goto aw
	}
	wC = wB + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = wC
	if wC != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aw:
	Fn632(m, b+232, wA, l2, l3, l4)
	a = m.M
	UF = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if UF == -1 {
		goto el
	}
	UG = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = UG
	acR = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = acR
	goto d
em:
	ww = m.G1
	Fn217(m, ww+211140, 81, ww+517260)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	em = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = qs
	if em == 0 {
		goto d
	}
	wu = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < wu {
		goto d
	}
	wv = wu + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = wv
	if wv != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
	goto d
ax:
	Un = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Un == 0 {
		goto ay
	}
	wn = *(*int32)(unsafe.Add(a, uint32(l)+92))
	if uint32(wn) <= uint32(jr) {
		goto ay
	}
	wo = b + 232
	Uo = *(*int32)(unsafe.Add(a, uint32(l2)))
	Up = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Fn578(m, wo, wn, jr, Uo, Up)
	a = m.M
	Fn623(m, b+48, wo)
	a = m.M
	goto e
j:
	wj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < wj {
		goto az
	}
	wk = wj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = wk
	if wk != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
az:
	wl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < wl {
		goto e
	}
	wm = wl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = wm
	if wm != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto e
q:
	Ul = m.G1
	Um = *(*int32)(unsafe.Add(a, uint32(Ul)+uint32(_consts[0])))
	if 0 < Um {
		goto en
	}
	Fn224(m, bn)
	a = m.M
	goto j
eo:
	acM = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = acM
	acN = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = acN
	acO = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = acO
	acP = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = acP
	Fn623(m, b+48, b+376)
	a = m.M
	goto e
ep:
	Ug = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Uh = *(*int32)(unsafe.Add(a, uint32(c+12)))
	Fn577(m, b+232, Ug, Uh, W)
	a = m.M
	Ui = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if Ui != 0 {
		goto eq
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ej
	Fn615(m, b+232, l+8, b+64, l3, l4)
	a = m.M
	Uj = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if Uj == -1 {
		goto er
	}
	Uk = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Uk
	acH = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = acH
es:
	wd = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < wd {
		goto e
	}
	we = wd + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = we
	if we != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
	goto e
dk:
	vT = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(l2)))
	TJ = int32(*(*uint8)(unsafe.Add(a, uint32(vT)+uint32(_consts[1]))))
	if TJ != 3 {
		goto et
	}
	vW = vT + 511584
eu:
	vX = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	vY = *(*int32)(unsafe.Add(a, uint32(vW)))
	if vX == vY {
		goto aA
	}
	TO = m.Env.PyType_IsSubtype(m, vX, vY)
	a = m.M
	if TO != 0 {
		goto aA
	}
	vZ = m.G1
	TP = int32(*(*uint8)(unsafe.Add(a, uint32(vZ)+uint32(_consts[1]))))
	if TP != 3 {
		goto ev
	}
	v2 = vZ + 511584
ew:
	as = *(*int32)(unsafe.Add(a, uint32(v2)))
	v3 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < v3 {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = v3 + 1
ex:
	jo = b + 232
	TU = m.G1
	TV = m.G0
	bm = TV - 16
	m.G0 = bm
	TW = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	TX = m.G15
	if cH == TX {
		goto ey
	}
	TY = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if TY&255 != 0 {
		goto ez
	}
	if TW != 0 {
		goto eA
	}
	v4 = 0
eB:
	Fn591(m, l4+144, v4, TU+42147, 3, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jo))) = -1
aB:
	m.G0 = bm + 16
	T1 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if T1 != -1 {
		goto eC
	}
	Fn621(m, l0, l2, l3, l4)
	a = m.M
	v7 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < v7 {
		goto a
	}
	v8 = v7 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = v8
	if v8 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto a
dl:
	vC = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(l2)))
	Tm = int32(*(*uint8)(unsafe.Add(a, uint32(vC)+uint32(_consts[2]))))
	if Tm != 3 {
		goto eD
	}
	vE = vC + 513064
eE:
	vF = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	vG = *(*int32)(unsafe.Add(a, uint32(vE)))
	if vF == vG {
		goto aC
	}
	Tr = m.Env.PyType_IsSubtype(m, vF, vG)
	a = m.M
	if Tr != 0 {
		goto aC
	}
	vH = m.G1
	Ts = int32(*(*uint8)(unsafe.Add(a, uint32(vH)+uint32(_consts[2]))))
	if Ts != 3 {
		goto eF
	}
	vJ = vH + 513064
eG:
	ar = *(*int32)(unsafe.Add(a, uint32(vJ)))
	vK = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < vK {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = vK + 1
eH:
	jn = b + 232
	Tx = m.G1
	Ty = m.G0
	bl = Ty - 16
	m.G0 = bl
	Tz = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	TA = m.G15
	if ee == TA {
		goto eI
	}
	TB = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if TB&255 != 0 {
		goto eJ
	}
	if Tz != 0 {
		goto eK
	}
	vL = 0
eL:
	Fn591(m, l4+144, vL, Tx+43041, 14, ee)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jn))) = -1
aD:
	m.G0 = bl + 16
	TD = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if TD != -1 {
		goto eM
	}
	Fn621(m, l0, l2, l3, l4)
	a = m.M
	vO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < vO {
		goto a
	}
	vP = vO + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = vP
	if vP != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto a
dm:
	vt = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	jl = *(*int32)(unsafe.Add(a, uint32(l2)))
	b2 = *(*int32)(unsafe.Add(a, uint32(jl)+4))
	vu = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < vu {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = vu + 1
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = b2
	S8 = Fn532(m, vt, l2, b+232, 33)
	a = m.M
	if S8&255 != 2 {
		vv = 0
		goto eO
	}
	S9 = Fn315(m, vt, l2)
	a = m.M
	vv = base.B2i32(S9&255 != 33)
eO:
	vw = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < vw {
		goto aE
	}
	vx = vw + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = vx
	if vx != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aE:
	if vv != 0 {
		goto eP
	}
	Fn388(m, b+232, l2)
	a = m.M
	Ta = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if Ta == 0 {
		goto eQ
	}
	acz = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = acz
	acA = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = acA
	acB = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = acB
	acC = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = acC
	Fn620(m, b+376, b+416)
	a = m.M
	acD = *(*int64)(unsafe.Add(a, uint32(b)+376))
	Tb = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Tb
	*(*int64)(unsafe.Add(a, uint32(l0))) = acD
	goto a
dn:
	vn = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	S5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	b1 = *(*int32)(unsafe.Add(a, uint32(S5)+4))
	vo = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < vo {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = vo + 1
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = b1
	S6 = Fn314(m, vn, l2, b+232)
	a = m.M
	vp = S6 & 255
	if vp != 39 {
		vq = vp
		goto eS
	}
	S7 = Fn315(m, vn, l2)
	a = m.M
	vq = S7 & 255
eS:
	vr = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < vr {
		goto aF
	}
	vs = vr + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = vs
	if vs != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aF:
	Fn632(m, l0, vq, l2, l3, l4)
	a = m.M
	goto a
do:
	Sq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	switch Sq {
	case 0, 2:
		goto eT
	default:
	}
	Sr = *(*int32)(unsafe.Add(a, uint32(l2)))
	Ss = m.G15
	if Sr == Ss {
		goto eU
	}
eT:
	St = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Su = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Sv = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn564(m, b+64, St, Su, Sv)
	a = m.M
	Sw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Sw == -1 {
		goto eV
	}
	Sx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = Sx
	acr = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = acr
	Sy = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = base.I64_extend_i32_u(Sy+33)<<32 | base.I64_extend_i32_u(b+416)
	Sz = m.G1
	Fn214(m, b+232, Sz+3861, b+376)
	a = m.M
	SA = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if SA == 0 {
		goto eW
	}
	SB = *(*int32)(unsafe.Add(a, uint32(b)+420))
	m.Env.Free(m, SB)
	a = m.M
eW:
	SC = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = SC
	acs = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = acs
	goto a
dp:
	Sb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch Sb {
	case 0, 2:
		goto eX
	default:
	}
	Sc = *(*int32)(unsafe.Add(a, uint32(l2)))
	Sd = m.G15
	if Sc == Sd {
		goto eY
	}
eX:
	Se = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn658(m, b+232, Se, l3)
	a = m.M
	Sf = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if Sf == -1 {
		goto eZ
	}
	Sg = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Sg
	acq = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = acq
	goto a
dq:
	if kt&1 != 0 {
		goto e0
	}
	kn = c + 12
	goto z
dr:
	RJ = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+196)))
	if RJ != 0 {
		goto e1
	}
	RK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn626(m, l0, RK+8, l2, l3, l4)
	a = m.M
	goto a
ds:
	if kt&1 != 0 {
		goto e2
	}
	kn = c + 16
	goto z
dt:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	uq = 1
	if uint32(uq) < uint32(cD) {
		goto e3
	}
	ur = uq
e4:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(ur)
	iQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = iQ
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iS = iR << 2
	iT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if iR == iQ {
		goto aG
	}
	aq = b + 152
	iU = iT
	us = iS
e5:
	Rg = *(*int32)(unsafe.Add(a, uint32(iU)))
	Fn519(m, b+144, Rg+8, l2, l4)
	a = m.M
	Rh = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if Rh != 0 {
		goto e6
	}
	Ri = *(*int32)(unsafe.Add(a, uint32(b)+148))
	uF = Ri
	uG = cD
e7:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(uG)
	uH = b + 232
	Fn557(m, uH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = uF
	ach = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	*(*int64)(unsafe.Add(a, uint32(l4)+160)) = 0
	RF = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = RF + 43
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ach
	uI = b + 416
	Fn621(m, l0, uI, l3, l4)
	a = m.M
	Fn363(m, uH)
	a = m.M
	Fn398(m, uI)
	a = m.M
	goto a
du:
	Pz = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cy = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = Fn551(m, Pz, cy)
	a = m.M
	if J == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = J
	PA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	PB = *(*int32)(unsafe.Add(a, uint32(c+24)))
	Fn552(m, b+232, PA, PB, b+416)
	a = m.M
	PC = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if PC == 0 {
		goto e8
	}
	abx = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = abx
	aby = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aby
	abz = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = abz
	abA = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = abA
	tc = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < tc {
		goto s
	}
	td = tc + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = td
	if td != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	abR = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = abR
	abS = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = abS
	abT = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = abT
	abU = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = abU
	t1 = b + 416
	t2 = 0
	Qw = m.G0
	B = Qw - 32
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = t2
	*(*int64)(unsafe.Add(a, uint32(B))) = 4294967296
	Qx = m.G1
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = Qx + 517956
	*(*int64)(unsafe.Add(a, uint32(B)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = B
	Qy = Fn435(m, b+232, B+12)
	a = m.M
	if Qy == t2 {
		goto e9
	}
	iG = m.G1
	Fn223(m, iG+461777, 55, B+31, iG+495332, iG+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	io = *(*int32)(unsafe.Add(a, uint32(l2)))
	O8 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	Fn550(m, b+232, c+4, io, O8)
	a = m.M
	abq = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if abq != 1 {
		goto fa
	}
	abr = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = abr
	abs = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = abs
	abt = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = abt
	abu = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = abu
	Fn620(m, b+376, b+416)
	a = m.M
	O9 = *(*int32)(unsafe.Add(a, uint32(b)+376))
	abv = *(*int64)(unsafe.Add(a, uint32(b)+380))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = abv
	*(*int32)(unsafe.Add(a, uint32(l0))) = O9
	goto a
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 13
	in = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = in + 55058
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = in + 55071
	OY = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = b + 376
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = b + 463
	if OY != 2 {
		goto fb
	}
	OZ = m.G1
	sL = OZ + 604408
fc:
	sM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if sM == 0 {
		goto fd
	}
	O3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	O4 = *(*int32)(unsafe.Add(a, uint32(sL)))
	if O3 != O4 {
		goto fe
	}
fd:
	sN = b + 232
	O5 = m.G1
	Fn652(m, sN, O5+42528, 37)
	a = m.M
	Fn653(m, b+416, sN)
	a = m.M
	O6 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = O6
	abk = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = abk
	goto a
dx:
	bd = m.Env.Malloc(m, int32(38))
	a = m.M
	if bd == 0 {
		goto ff
	}
	bQ = m.G1
	abe = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(bd)+30)) = abe
	abf = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(bd)+24)) = abf
	abg = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(bd)+16)) = abg
	abh = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(bd)+8)) = abh
	abi = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(bd))) = abi
	sK = 38
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = sK
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = sK
	OU = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = base.I64_extend_i32_u(OU+33)<<32 | base.I64_extend_i32_u(b+232)
	Fn214(m, b+416, bQ+3861, b+376)
	a = m.M
	OV = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if OV == 0 {
		goto fg
	}
	OW = *(*int32)(unsafe.Add(a, uint32(b)+236))
	m.Env.Free(m, OW)
	a = m.M
fg:
	OX = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = OX
	abj = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = abj
	goto a
dy:
	OF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(l2)))
	cv = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < cw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = cw + 1
	if cw == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = cw
	if cw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
M:
	if cv == OF {
		goto fh
	}
	im = b + 232
	OG = m.G1
	OH = m.G0
	bc = OH - 16
	m.G0 = bc
	OI = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	OJ = m.G15
	if dK == OJ {
		goto fi
	}
	OK = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if OK&255 != 0 {
		goto fj
	}
	if OI != 0 {
		goto fk
	}
	sD = 0
fl:
	Fn591(m, l4+144, sD, OG+43654, 4, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(im))) = -1
aH:
	m.G0 = bc + 16
	OM = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if OM == -1 {
		goto fm
	}
	ON = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ON
	aa7 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa7
	goto a
dz:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Y == -1 {
		goto N
	}
	Or = *(*int32)(unsafe.Add(a, uint32(Y)))
	bO = Or
fn:
	if bO == 0 {
		goto N
	}
	if bO <= -1 {
		goto fo
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if dJ == bO {
		goto fp
	}
	ss = dJ
fq:
	*(*int32)(unsafe.Add(a, uint32(Y))) = ss
	if dJ != bO {
		bO = dJ
		goto fn
	}
	Os = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+12)))
	if Os != 3 {
		goto N
	}
	st = *(*int32)(unsafe.Add(a, uint32(l2)))
	su = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if su == -1 {
		goto fr
	}
	sv = 8
fs:
	sw = su + sv
	Ot = Fn340(m, l4, st, sw)
	a = m.M
	if Ot == 0 {
		goto ft
	}
	Ou = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+136)))
	sx = Ou + 1
	sy = 255
	if uint32(sx) < uint32(sy) {
		goto fu
	}
	ii = sy
fv:
	*(*uint8)(unsafe.Add(a, uint32(l4)+136)) = uint8(ii)
	if uint32(ii) < 50 {
		goto fw
	}
	ij = m.Env.Malloc(m, int32(8))
	a = m.M
	if ij == 0 {
		goto fx
	}
	Ov = m.G1
	*(*int32)(unsafe.Add(a, uint32(ij))) = Ov + 54575
	il = ij
	sz = 36
fy:
	*(*int32)(unsafe.Add(a, uint32(il)+4)) = sz
	sA = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+260)) = uint8(sA)
	Ox = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = Ox + 493488
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = il
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = sA
	Fn620(m, b+416, b+232)
	a = m.M
	aa6 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	Oy = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Oy
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa6
fz:
	sC = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = sC + -1
	if sC != 1 {
		goto a
	}
	Fn548(m, Y)
	a = m.M
	goto a
dA:
	dG = *(*int32)(unsafe.Add(a, uint32(l2)))
	NR = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	NS = int32(*(*uint8)(unsafe.Add(a, uint32(NR)+87)))
	if NS&4 != 0 {
		goto fA
	}
	NT = m.G16
	sd = *(*int32)(unsafe.Add(a, uint32(NT)))
	if 1073741823 < sd {
		goto fB
	}
	NU = m.G16
	*(*int32)(unsafe.Add(a, uint32(NU))) = sd + 1
fB:
	h6 = b + 232
	NV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	NW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	NX = m.G0
	bb = NX - 16
	m.G0 = bb
	NY = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	NZ = m.G15
	if dG == NZ {
		goto fC
	}
	N0 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if N0&255 != 0 {
		goto fD
	}
	if NY != 0 {
		goto fE
	}
	se = 0
fF:
	Fn591(m, l4+144, se, NV, NW, dG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h6))) = -1
aI:
	m.G0 = bb + 16
	N2 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if N2 != -1 {
		goto fG
	}
	Fn621(m, l0, l2, l3, l4)
	a = m.M
	N3 = m.G16
	sh = *(*int32)(unsafe.Add(a, uint32(N3)))
	if 1073741823 < sh {
		goto a
	}
	N4 = m.G16
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(N4))) = si
	if si != 0 {
		goto a
	}
	N5 = m.G16
	m.Env.X_Py_Dealloc(m, N5)
	a = m.M
	goto a
dB:
	dF = *(*int32)(unsafe.Add(a, uint32(l2)))
	r3 = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	Nv = m.G24
	if r3 == Nv {
		goto aJ
	}
	Nw = m.G24
	Nx = m.Env.PyType_IsSubtype(m, r3, Nw)
	a = m.M
	if Nx != 0 {
		goto aJ
	}
	Ny = m.G24
	r4 = *(*int32)(unsafe.Add(a, uint32(Ny)))
	if 1073741823 < r4 {
		goto fH
	}
	Nz = m.G24
	*(*int32)(unsafe.Add(a, uint32(Nz))) = r4 + 1
fH:
	h4 = b + 232
	NA = m.G1
	NB = m.G0
	ba = NB - 16
	m.G0 = ba
	NC = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	ND = m.G15
	if dF == ND {
		goto fI
	}
	NE = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if NE&255 != 0 {
		goto fJ
	}
	if NC != 0 {
		goto fK
	}
	r5 = 0
fL:
	Fn591(m, l4+144, r5, NA+52814, 7, dF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h4))) = -1
aK:
	m.G0 = ba + 16
	NG = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if NG != -1 {
		goto fM
	}
	Fn621(m, l0, l2, l3, l4)
	a = m.M
	NH = m.G24
	r8 = *(*int32)(unsafe.Add(a, uint32(NH)))
	if 1073741823 < r8 {
		goto a
	}
	NI = m.G24
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(NI))) = r9
	if r9 != 0 {
		goto a
	}
	NJ = m.G24
	m.Env.X_Py_Dealloc(m, NJ)
	a = m.M
	goto a
dC:
	h3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	r0 = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < r0 {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(h3))) = r0 + 1
fN:
	Ns = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = h3
	Fn622(m, b+232, c+8, l2, l4, l3)
	a = m.M
	Nt = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if Nt == -1 {
		goto fO
	}
	Nu = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Nu
	aaV = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aaV
fP:
	dE = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = Ns
	if dE == 0 {
		goto a
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < r1 {
		goto a
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = r2
	if r2 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
	goto a
dD:
	MY = *(*int32)(unsafe.Add(a, uint32(c+28)))
	hR = *(*int32)(unsafe.Add(a, uint32(l2)))
	MZ = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	Fn546(m, b+232, MY, hR, MZ)
	a = m.M
	M0 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if M0 != 1 {
		goto fQ
	}
	aaI = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aaI
	aaJ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aaJ
	aaK = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aaK
	aaL = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aaL
	Fn620(m, b+376, b+416)
	a = m.M
	aaM = *(*int64)(unsafe.Add(a, uint32(b)+376))
	M1 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = M1
	*(*int64)(unsafe.Add(a, uint32(l0))) = aaM
	goto a
fR:
	rK = m.G1
	MV = m.G0
	bL = MV - 16
	m.G0 = bL
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = 37
	*(*int32)(unsafe.Add(a, uint32(bL))) = rK + 51005
	MW = m.G2
	rL = 8
	*(*int64)(unsafe.Add(a, uint32(bL)+8)) = base.I64_extend_i32_u(MW+rL)<<32 | base.I64_extend_i32_u(bL)
	MX = m.G1
	Fn217(m, MX+3861, bL+rL, rK+495556)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fS:
	MS = *(*int32)(unsafe.Add(a, uint32(l3)))
	hP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(MS-hP) {
		hQ = hP
		goto fT
	}
	rJ = 1
	Fn255(m, l3, hP, 4, rJ, rJ)
	a = m.M
	MT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	hQ = MT
fT:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = hQ + 4
	MU = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(MU+hQ))) = 1819047278
	goto a
fU:
	MQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	MR = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	Fn648(m, l0, MQ, ck+16, MR, l3)
	a = m.M
	goto a
fV:
	MP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	Fn647(m, l0, MP, l2, l3)
	a = m.M
	goto a
fW:
	MO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	Fn646(m, l0, MO, b+8|4, l3)
	a = m.M
	goto a
fX:
	MN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	Fn645(m, l0, MN, l2, l3)
	a = m.M
	goto a
fY:
	*(*int32)(unsafe.Add(a, uint32(cR))) = l6 + 1
	goto A
fZ:
	*(*int32)(unsafe.Add(a, uint32(cV))) = mj + 1
	goto B
f0:
	rI = m.G1
	Fn217(m, rI+211140, 81, rI+494080)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f1:
	rH = m.G1
	Fn217(m, rH+211140, 81, rH+494080)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f2:
	aaE = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aaE
	aaF = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aaF
	aaG = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aaG
	aaH = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aaH
	hO = m.G1
	ML = m.G0
	Q = ML - 32
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(Q))) = hO + 475794
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = hO + 492608
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = b + 416
	rF = m.G2
	yy = 32
	rG = 8
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = base.I64_extend_i32_u(rF+28)<<(uint(yy)%64) | base.I64_extend_i32_u(Q+rG)
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = base.I64_extend_i32_u(rF+rG)<<(uint(yy)%64) | base.I64_extend_i32_u(Q)
	MM = m.G1
	Fn217(m, MM+3518, Q+16, hO+494656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f3:
	*(*int32)(unsafe.Add(a, uint32(c6))) = nw + 1
	goto C
f4:
	rE = m.G1
	MJ = m.G0
	al = MJ - 32
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = rE + 50028
	MK = 1
	*(*uint16)(unsafe.Add(a, uint32(al)+28)) = uint16(MK)
	*(*int32)(unsafe.Add(a, uint32(al)+24)) = rE + 495412
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = al + 12
	Fn2771(m, al+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f5:
	rD = m.G1
	MH = m.G0
	ak = MH - 32
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = rD + 50028
	MI = 1
	*(*uint16)(unsafe.Add(a, uint32(ak)+28)) = uint16(MI)
	*(*int32)(unsafe.Add(a, uint32(ak)+24)) = rD + 495412
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = ak + 12
	Fn2771(m, ak+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	KT = *(*int32)(unsafe.Add(a, uint32(c+28)))
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	KU = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	Fn568(m, b+416, KT, W, KU)
	a = m.M
	KV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+416)))
	if KV != 1 {
		goto f6
	}
	aae = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aae
	aaf = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aaf
	aag = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aag
	aah = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aah
	Fn623(m, b+48, b+232)
	a = m.M
	goto d
di:
	JT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if JT != 0 {
		goto f7
	}
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if pR == 0 {
		goto f8
	}
	JU = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ho = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn580(m, b+416, JU, ho, pR)
	a = m.M
	JV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+416)))
	if JV == 0 {
		goto f9
	}
	Zx = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Zx
	Zy = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Zy
	Zz = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Zz
	ZA = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ZA
	Fn623(m, b+64, b+232)
	a = m.M
	goto b
dh:
	Fn584(m, b+232, l2)
	a = m.M
	IC = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if IC != 1 {
		goto ga
	}
	Ze = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Ze
	Zf = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Zf
	Zg = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Zg
	Zh = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Zh
	Fn620(m, b+376, b+416)
	a = m.M
	Zi = *(*int64)(unsafe.Add(a, uint32(b)+376))
	ID = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ID
	*(*int64)(unsafe.Add(a, uint32(l0))) = Zi
	goto a
dg:
	Fn585(m, b+232, l2)
	a = m.M
	Hv = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if Hv != 1 {
		goto gb
	}
	YM = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = YM
	YN = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = YN
	YO = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = YO
	YP = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = YP
	Fn620(m, b+376, b+416)
	a = m.M
	YQ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	Hw = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Hw
	*(*int64)(unsafe.Add(a, uint32(l0))) = YQ
	goto a
df:
	db = *(*int32)(unsafe.Add(a, uint32(l2)))
	oa = *(*int32)(unsafe.Add(a, uint32(db)+4))
	Ge = m.G27
	if oa == Ge {
		goto aL
	}
	Gf = m.G27
	Gg = m.Env.PyType_IsSubtype(m, oa, Gf)
	a = m.M
	if Gg != 0 {
		goto aL
	}
	Gh = m.G27
	co = *(*int32)(unsafe.Add(a, uint32(Gh)))
	if 1073741823 < co {
		goto O
	}
	Gi = m.G27
	*(*int32)(unsafe.Add(a, uint32(Gi))) = co + 1
	if co == 1073741823 {
		goto O
	}
	Gj = m.G27
	*(*int32)(unsafe.Add(a, uint32(Gj))) = co
	if co != 0 {
		goto O
	}
	Gk = m.G27
	m.Env.X_Py_Dealloc(m, Gk)
	a = m.M
O:
	gp = b + 232
	Gl = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Gm = *(*int32)(unsafe.Add(a, uint32(c+12)))
	Gn = m.G0
	aV = Gn - 16
	m.G0 = aV
	Go = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Gp = m.G15
	if db == Gp {
		goto gc
	}
	Gq = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Gq&255 != 0 {
		goto gd
	}
	if Go != 0 {
		goto ge
	}
	ob = 0
gf:
	Fn591(m, l4+144, ob, Gl, Gm, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gp))) = -1
aM:
	m.G0 = aV + 16
	Gs = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if Gs == -1 {
		goto gg
	}
	Gt = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Gt
	Yu = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Yu
	goto a
de:
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	ER = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ES = int32(*(*uint8)(unsafe.Add(a, uint32(ER)+87)))
	if ES&32 != 0 {
		goto gh
	}
	ET = m.G14
	nz = *(*int32)(unsafe.Add(a, uint32(ET)))
	if 1073741823 < nz {
		goto gi
	}
	EU = m.G14
	*(*int32)(unsafe.Add(a, uint32(EU))) = nz + 1
gi:
	f0 = b + 232
	EV = *(*int32)(unsafe.Add(a, uint32(c+8)))
	EW = *(*int32)(unsafe.Add(a, uint32(c+12)))
	EX = m.G0
	aT = EX - 16
	m.G0 = aT
	EY = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	EZ = m.G15
	if P == EZ {
		goto gj
	}
	E0 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if E0&255 != 0 {
		goto gk
	}
	if EY != 0 {
		goto gl
	}
	nA = 0
gm:
	Fn591(m, l4+144, nA, EV, EW, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f0))) = -1
aN:
	m.G0 = aT + 16
	E2 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if E2 != -1 {
		goto gn
	}
	Fn621(m, l0, l2, l3, l4)
	a = m.M
	E3 = m.G14
	nD = *(*int32)(unsafe.Add(a, uint32(E3)))
	if 1073741823 < nD {
		goto a
	}
	E4 = m.G14
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(E4))) = nE
	if nE != 0 {
		goto a
	}
	E5 = m.G14
	m.Env.X_Py_Dealloc(m, E5)
	a = m.M
	goto a
dd:
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	Es = m.Env.PyIter_Check(m, F)
	a = m.M
	if 0 < Es {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 15
	fS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fS + 202308
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = fS + 43254
	Et = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = b + 376
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = b + 463
	if Et != 2 {
		goto gq
	}
	Eu = m.G1
	nj = Eu + 604692
gr:
	ac = *(*int32)(unsafe.Add(a, uint32(nj)))
	nk = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < nk {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = nk + 1
gs:
	fT = b + 232
	Ey = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(l2)))
	Ez = m.G0
	aS = Ez - 16
	m.G0 = aS
	EA = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	EB = m.G15
	if nl == EB {
		goto gt
	}
	EC = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if EC&255 != 0 {
		goto gu
	}
	if EA != 0 {
		goto gv
	}
	nm = 0
gw:
	Fn591(m, l4+144, nm, Ey+52696, 9, nl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fT))) = -1
aO:
	m.G0 = aS + 16
	EE = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if EE != -1 {
		goto gx
	}
	Fn621(m, l0, l2, l3, l4)
	a = m.M
	np = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < np {
		goto a
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = nq
	if nq != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto a
dc:
	cm = *(*int32)(unsafe.Add(a, uint32(l2)))
	mP = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	Dx = m.G23
	if mP == Dx {
		goto aP
	}
	Dy = m.G23
	Dz = m.Env.PyType_IsSubtype(m, mP, Dy)
	a = m.M
	if Dz != 0 {
		goto aP
	}
	DA = m.G23
	mQ = *(*int32)(unsafe.Add(a, uint32(DA)))
	if 1073741823 < mQ {
		goto gy
	}
	DB = m.G23
	*(*int32)(unsafe.Add(a, uint32(DB))) = mQ + 1
gy:
	fC = b + 232
	DC = *(*int32)(unsafe.Add(a, uint32(c+8)))
	DD = *(*int32)(unsafe.Add(a, uint32(c+12)))
	DE = m.G0
	aO = DE - 16
	m.G0 = aO
	DF = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	DG = m.G15
	if cm == DG {
		goto gz
	}
	DH = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if DH&255 != 0 {
		goto gA
	}
	if DF != 0 {
		goto gB
	}
	mR = 0
gC:
	Fn591(m, l4+144, mR, DC, DD, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fC))) = -1
aQ:
	m.G0 = aO + 16
	DJ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if DJ != -1 {
		goto gD
	}
	Fn621(m, l0, l2, l3, l4)
	a = m.M
	DK = m.G23
	mU = *(*int32)(unsafe.Add(a, uint32(DK)))
	if 1073741823 < mU {
		goto a
	}
	DL = m.G23
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(DL))) = mV
	if mV != 0 {
		goto a
	}
	DM = m.G23
	m.Env.X_Py_Dealloc(m, DM)
	a = m.M
	goto a
db:
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	mk = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	CC = m.G22
	if mk == CC {
		goto aR
	}
	CD = m.G22
	CE = m.Env.PyType_IsSubtype(m, mk, CD)
	a = m.M
	if CE != 0 {
		goto aR
	}
	CF = m.G22
	ml = *(*int32)(unsafe.Add(a, uint32(CF)))
	if 1073741823 < ml {
		goto gE
	}
	CG = m.G22
	*(*int32)(unsafe.Add(a, uint32(CG))) = ml + 1
gE:
	fm = b + 232
	CH = *(*int32)(unsafe.Add(a, uint32(c+8)))
	CI = *(*int32)(unsafe.Add(a, uint32(c+12)))
	CJ = m.G0
	aK = CJ - 16
	m.G0 = aK
	CK = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	CL = m.G15
	if aJ == CL {
		goto gF
	}
	CM = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if CM&255 != 0 {
		goto gG
	}
	if CK != 0 {
		goto gH
	}
	mm = 0
gI:
	Fn591(m, l4+144, mm, CH, CI, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fm))) = -1
aS:
	m.G0 = aK + 16
	CO = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if CO != -1 {
		goto gJ
	}
	Fn621(m, l0, l2, l3, l4)
	a = m.M
	CP = m.G22
	mp = *(*int32)(unsafe.Add(a, uint32(CP)))
	if 1073741823 < mp {
		goto a
	}
	CQ = m.G22
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(CQ))) = mq
	if mq != 0 {
		goto a
	}
	CR = m.G22
	m.Env.X_Py_Dealloc(m, CR)
	a = m.M
	goto a
da:
	Fn537(m, b+232, l2)
	a = m.M
	Ch = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if Ch != 1 {
		goto gK
	}
	XU = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = XU
	XV = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = XV
	XW = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = XW
	XX = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = XX
	Fn620(m, b+376, b+416)
	a = m.M
	XY = *(*int64)(unsafe.Add(a, uint32(b)+376))
	Ci = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Ci
	*(*int64)(unsafe.Add(a, uint32(l0))) = XY
	goto a
c9:
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	BN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	BO = int32(*(*uint8)(unsafe.Add(a, uint32(BN)+87)))
	if BO&2 != 0 {
		goto gL
	}
	BP = m.G5
	lQ = *(*int32)(unsafe.Add(a, uint32(BP)))
	if 1073741823 < lQ {
		goto gM
	}
	BQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(BQ))) = lQ + 1
gM:
	fa = b + 232
	BR = *(*int32)(unsafe.Add(a, uint32(c+8)))
	BS = *(*int32)(unsafe.Add(a, uint32(c+12)))
	BT = m.G0
	aH = BT - 16
	m.G0 = aH
	BU = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	BV = m.G15
	if j == BV {
		goto gN
	}
	BW = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if BW&255 != 0 {
		goto gO
	}
	if BU != 0 {
		goto gP
	}
	lR = 0
gQ:
	Fn591(m, l4+144, lR, BR, BS, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fa))) = -1
aT:
	m.G0 = aH + 16
	BY = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if BY != -1 {
		goto gR
	}
	Fn621(m, l0, l2, l3, l4)
	a = m.M
	BZ = m.G5
	lU = *(*int32)(unsafe.Add(a, uint32(BZ)))
	if 1073741823 < lU {
		goto a
	}
	B0 = m.G5
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(B0))) = lV
	if lV != 0 {
		goto a
	}
	B1 = m.G5
	m.Env.X_Py_Dealloc(m, B1)
	a = m.M
	goto a
c8:
	e7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	BB = Fn336(m, e7)
	a = m.M
	if BB != 0 {
		goto fX
	}
	BC = m.G0
	p = BC - 80
	m.G0 = p
	Fn447(m, p+8)
	a = m.M
	BD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if BD != 1 {
		goto gS
	}
	XO = *(*int64)(unsafe.Add(a, uint32(p)+40))
	*(*int64)(unsafe.Add(a, uint32(p)+72)) = XO
	XP = *(*int64)(unsafe.Add(a, uint32(p)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+64)) = XP
	XQ = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+56)) = XQ
	XR = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+48)) = XR
	e8 = m.G1
	Fn223(m, e8+205864, 33, p+48, e8+525444, e8+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c7:
	Fn536(m, b+232, l2)
	a = m.M
	Bq = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if Bq != 1 {
		goto gT
	}
	e6 = b + 416
	Br = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(l2)))
	Bs = m.G0
	aF = Bs - 16
	m.G0 = aF
	Bt = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Bu = m.G15
	if lE == Bu {
		goto gU
	}
	Bv = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Bv&255 != 0 {
		goto gV
	}
	if Bt != 0 {
		goto gW
	}
	lF = 0
gX:
	Fn591(m, l4+144, lF, Br+52679, 4, lE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e6))) = -1
aU:
	m.G0 = aF + 16
	Bx = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if Bx == -1 {
		goto gY
	}
	By = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = By
	XN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = XN
	Fn634(m, b+232)
	a = m.M
	goto a
c6:
	e4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn381(m, b+8, e4)
	a = m.M
	Bh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Bh != 1 {
		goto fW
	}
	e5 = b + 232
	Bi = m.G1
	Bj = m.G0
	aE = Bj - 16
	m.G0 = aE
	Bk = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Bl = m.G15
	if e4 == Bl {
		goto gZ
	}
	Bm = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Bm&255 != 0 {
		goto g0
	}
	if Bk != 0 {
		goto g1
	}
	lB = 0
g2:
	Fn591(m, l4+144, lB, Bi+52670, 9, e4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e5))) = -1
aV:
	m.G0 = aE + 16
	Bo = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if Bo != -1 {
		goto g3
	}
	Fn621(m, l0, l2, l3, l4)
	a = m.M
	Fn535(m, b+8)
	a = m.M
	goto a
c5:
	e1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	A5 = Fn334(m, e1)
	a = m.M
	if A5 != 0 {
		goto fV
	}
	A6 = m.G0
	o = A6 - 80
	m.G0 = o
	Fn447(m, o+8)
	a = m.M
	A7 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if A7 != 1 {
		goto g4
	}
	XH = *(*int64)(unsafe.Add(a, uint32(o)+40))
	*(*int64)(unsafe.Add(a, uint32(o)+72)) = XH
	XI = *(*int64)(unsafe.Add(a, uint32(o)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+64)) = XI
	XJ = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+56)) = XJ
	XK = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+48)) = XK
	e2 = m.G1
	Fn223(m, e2+205864, 33, o+48, e2+525444, e2+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	ck = *(*int32)(unsafe.Add(a, uint32(l2)))
	AN = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	AO = int32(*(*uint8)(unsafe.Add(a, uint32(AN)+87)))
	if AO&8 != 0 {
		goto fU
	}
	AP = m.G25
	ll = *(*int32)(unsafe.Add(a, uint32(AP)))
	if 1073741823 < ll {
		goto g5
	}
	AQ = m.G25
	*(*int32)(unsafe.Add(a, uint32(AQ))) = ll + 1
g5:
	e0 = b + 232
	AR = m.G1
	AS = m.G0
	aC = AS - 16
	m.G0 = aC
	AT = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	AU = m.G15
	if ck == AU {
		goto g6
	}
	AV = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if AV&255 != 0 {
		goto g7
	}
	if AT != 0 {
		goto g8
	}
	lm = 0
g9:
	Fn591(m, l4+144, lm, AR+461477, 5, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e0))) = -1
aW:
	m.G0 = aC + 16
	AX = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if AX != -1 {
		goto ha
	}
	Fn621(m, l0, l2, l3, l4)
	a = m.M
	AY = m.G25
	lp = *(*int32)(unsafe.Add(a, uint32(AY)))
	if 1073741823 < lp {
		goto a
	}
	AZ = m.G25
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(AZ))) = lq
	if lq != 0 {
		goto a
	}
	A0 = m.G25
	m.Env.X_Py_Dealloc(m, A0)
	a = m.M
	goto a
c3:
	cN = *(*int32)(unsafe.Add(a, uint32(l2)))
	At = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	Au = int32(*(*uint8)(unsafe.Add(a, uint32(At)+87)))
	if Au&16 != 0 {
		goto hb
	}
	Av = m.G6
	ld = *(*int32)(unsafe.Add(a, uint32(Av)))
	if 1073741823 < ld {
		goto hc
	}
	Aw = m.G6
	*(*int32)(unsafe.Add(a, uint32(Aw))) = ld + 1
hc:
	eZ = b + 232
	Ax = m.G1
	Ay = m.G0
	aB = Ay - 16
	m.G0 = aB
	Az = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	AA = m.G15
	if cN == AA {
		goto hd
	}
	AB = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if AB&255 != 0 {
		goto he
	}
	if Az != 0 {
		goto hf
	}
	le = 0
hg:
	Fn591(m, l4+144, le, Ax+52659, 3, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eZ))) = -1
aX:
	m.G0 = aB + 16
	AD = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if AD != -1 {
		goto hh
	}
	Fn621(m, l0, l2, l3, l4)
	a = m.M
	AE = m.G6
	lh = *(*int32)(unsafe.Add(a, uint32(AE)))
	if 1073741823 < lh {
		goto a
	}
	AF = m.G6
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(AF))) = li
	if li != 0 {
		goto a
	}
	AG = m.G6
	m.Env.X_Py_Dealloc(m, AG)
	a = m.M
	goto a
c2:
	k5 = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	eX = *(*int32)(unsafe.Add(a, uint32(l2)))
	bA = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	k6 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < k6 {
		goto hi
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = k6 + 1
hi:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bA
	Aj = Fn532(m, k5, l2, b+232, 7)
	a = m.M
	if Aj&255 != 2 {
		k7 = 0
		goto hj
	}
	Ak = Fn315(m, k5, l2)
	a = m.M
	k7 = base.B2i32(Ak&255 != 7)
hj:
	k8 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < k8 {
		goto aY
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = k9
	if k9 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aY:
	if k7 != 0 {
		goto hk
	}
	Fn632(m, l0, 7, l2, l3, l4)
	a = m.M
	goto a
c1:
	kX = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	eV = *(*int32)(unsafe.Add(a, uint32(l2)))
	bz = *(*int32)(unsafe.Add(a, uint32(eV)+4))
	kY = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < kY {
		goto hl
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = kY + 1
hl:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bz
	z9 = Fn532(m, kX, l2, b+232, 6)
	a = m.M
	if z9&255 != 2 {
		kZ = 0
		goto hm
	}
	Aa = Fn315(m, kX, l2)
	a = m.M
	kZ = base.B2i32(Aa&255 != 6)
hm:
	k0 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < k0 {
		goto aZ
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = k1
	if k1 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aZ:
	if kZ != 0 {
		goto hn
	}
	Fn632(m, l0, 6, l2, l3, l4)
	a = m.M
	goto a
c0:
	eR = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn349(m, b+232, eR)
	a = m.M
	XA = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if XA != 1 {
		goto ho
	}
	eS = b + 416
	zV = m.G1
	zW = m.G0
	ay = zW - 16
	m.G0 = ay
	zX = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	zY = m.G15
	if eR == zY {
		goto hp
	}
	zZ = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if zZ&255 != 0 {
		goto hq
	}
	if zX != 0 {
		goto hr
	}
	kS = 0
hs:
	Fn591(m, l4+144, kS, zV+203092, 5, eR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eS))) = -1
a0:
	m.G0 = ay + 16
	z1 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if z1 == -1 {
		goto ht
	}
	z2 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z2
	XB = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = XB
	Fn630(m, b+232)
	a = m.M
	goto a
cZ:
	eL = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn310(m, b+232, eL)
	a = m.M
	zD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+232)))
	if zD != 1 {
		goto hu
	}
	eM = b + 416
	zE = m.G1
	zF = m.G0
	ax = zF - 16
	m.G0 = ax
	zG = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	zH = m.G15
	if eL == zH {
		goto hv
	}
	zI = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if zI&255 != 0 {
		goto hw
	}
	if zG != 0 {
		goto hx
	}
	kK = 0
hy:
	Fn591(m, l4+144, kK, zE+204862, 4, eL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eM))) = -1
a1:
	m.G0 = ax + 16
	zK = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if zK == -1 {
		goto hz
	}
	zL = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = zL
	Xz = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Xz
	Fn331(m, b+232)
	a = m.M
	goto a
cY:
	eJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn342(m, b+232, eJ)
	a = m.M
	Xx = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if Xx != 1 {
		goto hA
	}
	eK = b + 416
	zt = m.G1
	zu = m.G0
	aw = zu - 16
	m.G0 = aw
	zv = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	zw = m.G15
	if eJ == zw {
		goto hB
	}
	zx = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if zx&255 != 0 {
		goto hC
	}
	if zv != 0 {
		goto hD
	}
	kH = 0
hE:
	Fn591(m, l4+144, kH, zt+203257, 3, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eK))) = -1
a2:
	m.G0 = aw + 16
	zz = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if zz != -1 {
		goto hF
	}
	Fn621(m, l0, l2, l3, l4)
	a = m.M
	Fn344(m, b+232)
	a = m.M
	goto a
cX:
	zn = *(*int32)(unsafe.Add(a, uint32(l2)))
	zo = m.G15
	if zn == zo {
		goto hG
	}
	zp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn626(m, l0, zp+8, l2, l3, l4)
	a = m.M
	goto a
cW:
	eF = *(*int32)(unsafe.Add(a, uint32(l2)))
	ze = m.G15
	if eF == ze {
		goto fS
	}
	eG = b + 232
	zf = m.G1
	zg = m.G0
	av = zg - 16
	m.G0 = av
	zh = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	zi = m.G15
	if eF == zi {
		goto hH
	}
	zj = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if zj&255 != 0 {
		goto hI
	}
	if zh != 0 {
		goto hJ
	}
	kD = 0
hK:
	Fn591(m, l4+144, kD, zf+203012, 4, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eG))) = -1
a3:
	m.G0 = av + 16
	zl = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if zl == -1 {
		goto hL
	}
	zm = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = zm
	Xw = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Xw
	goto a
cV:
	y1 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if y1 == 1 {
		goto n
	}
	y2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+200)))
	if ky == 2 {
		goto hM
	}
	kz = ky
hN:
	if kz&1 == 0 {
		goto n
	}
	y3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn530(m, b+104, y3, y4)
	a = m.M
	y5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if y5 != 1 {
		goto hO
	}
	Xn = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Xn
	Xo = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Xo
	Xp = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Xp
	Xq = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Xq
	Fn623(m, b+376, b+232)
	a = m.M
	goto g
cU:
	y0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kn = y0 + 64
	goto z
cT:
	Fn622(m, b+232, c+8, l2, l4, l3)
	a = m.M
	yY = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if yY == -1 {
		goto hP
	}
	yZ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = yZ
	Xm = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Xm
	goto a
cS:
	Fn528(m, b+416, c+4, l2, l4)
	a = m.M
	yQ = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if yQ != 1 {
		goto hQ
	}
	Xd = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Xd
	Xe = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Xe
	Xf = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Xf
	Xg = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Xg
	yR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	yS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn527(m, b+232, b+64, yR, yS, l4)
	a = m.M
	yT = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if yT == 0 {
		goto hR
	}
	Xh = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Xh
	Xi = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Xi
	Xj = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Xj
	Xk = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Xk
	Fn620(m, b+216, b+376)
	a = m.M
	yU = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = yU
	Xl = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Xl
	goto a
dF:
	Fn621(m, l0, l2, l3, l4)
	a = m.M
	goto a
dE:
	yN = *(*int32)(unsafe.Add(a, uint32(b)+424))
	yO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+420)))
	if yO != 0 {
		goto hS
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if cM == 0 {
		goto fR
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	bw = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if bw == 0 {
		goto x
	}
	ku = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741824 <= ku {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ku + 1
	goto x
hS:
	yP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	kv = 0
	ey = kv
	ez = kv
	eA = yP
	goto l
hR:
	Fn621(m, l0, l2, l3, l4)
	a = m.M
	goto a
hQ:
	yV = *(*int32)(unsafe.Add(a, uint32(b)+424))
	yW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+420)))
	if yW != 0 {
		goto hT
	}
	eD = *(*int32)(unsafe.Add(a, uint32(c+28)))
	ci = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	bx = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if bx == 0 {
		goto y
	}
	kw = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741824 <= kw {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = kw + 1
	goto y
hT:
	yX = *(*int32)(unsafe.Add(a, uint32(c)+36))
	kx = 0
	ev = kx
	ew = kx
	ex = yX
	goto m
hP:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
hM:
	kz = y2
	goto hN
hO:
	y6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	if y6 != 1 {
		goto n
	}
	Fn448(m, b+232, l2)
	a = m.M
	y7 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if y7 == 1 {
		Xr = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(b)+440)) = Xr
		Xs = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(b)+432)) = Xs
		Xt = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(b)+424)) = Xt
		Xu = *(*int64)(unsafe.Add(a, uint32(b)+240))
		*(*int64)(unsafe.Add(a, uint32(b)+416)) = Xu
		Fn623(m, b+376, b+416)
		a = m.M
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cj == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cj
	eE = b + 376
	y8 = m.G0
	by = y8 - 16
	m.G0 = by
	y9 = *(*int32)(unsafe.Add(a, uint32(l4)+204))
	kA = *(*int32)(unsafe.Add(a, uint32(b+232)))
	za = *(*int32)(unsafe.Add(a, uint32(kA)+72))
	*(*int32)(unsafe.Add(a, uint32(l4)+204)) = za
	zb = *(*int32)(unsafe.Add(a, uint32(kA)+64))
	Fn615(m, by+4, zb+8, l2, l3, l4)
	a = m.M
	zc = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if zc == -1 {
		goto hU
	}
	zd = *(*int32)(unsafe.Add(a, uint32(by)+12))
	*(*int32)(unsafe.Add(a, uint32(eE)+8)) = zd
	Xv = *(*int64)(unsafe.Add(a, uint32(by)+4))
	*(*int64)(unsafe.Add(a, uint32(eE))) = Xv
hV:
	*(*int32)(unsafe.Add(a, uint32(l4)+204)) = y9
	m.G0 = by + 16
	kB = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < kB {
		goto g
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = kC
	if kC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	goto g
hU:
	*(*int32)(unsafe.Add(a, uint32(eE))) = -1
	goto hV
hH:
	*(*int32)(unsafe.Add(a, uint32(eG))) = -1
	goto a3
hI:
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = 40
	kE = m.G1
	*(*int32)(unsafe.Add(a, uint32(av))) = kE + 54681
	zk = m.G2
	kF = 8
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = base.I64_extend_i32_u(zk+kF)<<32 | base.I64_extend_i32_u(av)
	Fn214(m, eG, kE+3861, av+kF)
	a = m.M
	goto a3
hJ:
	kD = l4 + 212
	goto hK
hL:
	Fn621(m, l0, l2, l3, l4)
	a = m.M
	goto a
hG:
	zq = *(*int32)(unsafe.Add(a, uint32(l3)))
	eH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(zq-eH) {
		eI = eH
		goto hW
	}
	kG = 1
	Fn255(m, l3, eH, 4, kG, kG)
	a = m.M
	zr = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	eI = zr
hW:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = eI + 4
	zs = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(zs+eI))) = 1819047278
	goto a
hF:
	zC = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = zC
	Xy = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Xy
	Fn344(m, b+232)
	a = m.M
	goto a
hA:
	zA = *(*int32)(unsafe.Add(a, uint32(b)+244))
	zB = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn628(m, l0, b+240, l3)
	a = m.M
	if zB < 1 {
		goto a
	}
	m.Env.Free(m, zA)
	a = m.M
	goto a
hB:
	*(*int32)(unsafe.Add(a, uint32(eK))) = -1
	goto a2
hC:
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = 40
	kI = m.G1
	*(*int32)(unsafe.Add(a, uint32(aw))) = kI + 54681
	zy = m.G2
	kJ = 8
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = base.I64_extend_i32_u(zy+kJ)<<32 | base.I64_extend_i32_u(aw)
	Fn214(m, eK, kI+3861, aw+kJ)
	a = m.M
	goto a2
hD:
	kH = l4 + 212
	goto hE
hz:
	Fn621(m, l0, l2, l3, l4)
	a = m.M
	goto ac
hu:
	zM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+233)))
	if zM != 0 {
		goto hX
	}
	zN = *(*int32)(unsafe.Add(a, uint32(l3)))
	eN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 4 < uint32(zN-eN) {
		eO = eN
		goto hY
	}
	kN = 1
	Fn255(m, l3, eN, 5, kN, kN)
	a = m.M
	zO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	eO = zO
hY:
	zP = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	kO = zP + eO
	kP = m.G1
	zQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(kO))) = zQ
	zR = int32(*(*uint8)(unsafe.Add(a, uint32(kP)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(kO)+4)) = uint8(zR)
	kR = eO + 5
hZ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = kR
	goto ac
hv:
	*(*int32)(unsafe.Add(a, uint32(eM))) = -1
	goto a1
hw:
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = 40
	kL = m.G1
	*(*int32)(unsafe.Add(a, uint32(ax))) = kL + 54681
	zJ = m.G2
	kM = 8
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = base.I64_extend_i32_u(zJ+kM)<<32 | base.I64_extend_i32_u(ax)
	Fn214(m, eM, kL+3861, ax+kM)
	a = m.M
	goto a1
hx:
	kK = l4 + 212
	goto hy
hX:
	zS = *(*int32)(unsafe.Add(a, uint32(l3)))
	eP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(zS-eP) {
		eQ = eP
		goto h0
	}
	kQ = 1
	Fn255(m, l3, eP, 4, kQ, kQ)
	a = m.M
	zT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	eQ = zT
h0:
	zU = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(zU+eQ))) = 1702195828
	kR = eQ + 4
	goto hZ
ht:
	Fn621(m, l0, l2, l3, l4)
	a = m.M
	goto ad
ho:
	cL = *(*float64)(unsafe.Add(a, uint32(b)+240))
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if base.F64_ne(cL, cL) != 0 {
		goto h1
	}
	if base.F64_eq(base.F64_abs(cL), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto h2
	}
a4:
	Fn1227(m, l0, l3, cL)
	a = m.M
t:
	goto ad
hp:
	*(*int32)(unsafe.Add(a, uint32(eS))) = -1
	goto a0
hq:
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = 40
	kT = m.G1
	*(*int32)(unsafe.Add(a, uint32(ay))) = kT + 54681
	z0 = m.G2
	kU = 8
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = base.I64_extend_i32_u(z0+kU)<<32 | base.I64_extend_i32_u(ay)
	Fn214(m, eS, kT+3861, ay+kU)
	a = m.M
	goto a0
hr:
	kS = l4 + 212
	goto hs
a5:
	z6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	eT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(z6-eT) {
		eU = eT
		goto h3
	}
	kW = 1
	Fn255(m, l3, eT, 4, kW, kW)
	a = m.M
	z7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	eU = z7
h3:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = eU + 4
	z8 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(z8+eU))) = 1819047278
	goto t
h4:
	if -1 < base.I64_reinterpret_f64(cL) {
		goto h5
	}
	z4 = m.G1
	Fn644(m, l0, l3, z4+41899, 9)
	a = m.M
	goto t
h6:
	z3 = m.G1
	Fn644(m, l0, l3, z3+75025, 3)
	a = m.M
	goto t
h2:
	switch kV & 255 {
	default:
		goto a5
	case 1:
		goto a4
	case 2:
		goto h4
	}
h1:
	switch kV & 255 {
	default:
		goto a5
	case 1:
		goto a4
	case 2:
		goto h6
	}
h5:
	z5 = m.G1
	Fn644(m, l0, l3, z5+41908, 8)
	a = m.M
	goto t
hn:
	eW = b + 232
	Ab = m.G1
	Ac = m.G0
	az = Ac - 16
	m.G0 = az
	Ad = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Ae = m.G15
	if eV == Ae {
		goto h7
	}
	Af = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Af&255 != 0 {
		goto h8
	}
	if Ad != 0 {
		goto h9
	}
	k2 = 0
ia:
	Fn591(m, l4+144, k2, Ab+202844, 7, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eW))) = -1
a6:
	m.G0 = az + 16
	Ah = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if Ah == -1 {
		goto ib
	}
	Ai = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Ai
	XC = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = XC
	goto a
h7:
	*(*int32)(unsafe.Add(a, uint32(eW))) = -1
	goto a6
h8:
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = 40
	k3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(az))) = k3 + 54681
	Ag = m.G2
	k4 = 8
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = base.I64_extend_i32_u(Ag+k4)<<32 | base.I64_extend_i32_u(az)
	Fn214(m, eW, k3+3861, az+k4)
	a = m.M
	goto a6
h9:
	k2 = l4 + 212
	goto ia
ib:
	Fn621(m, l0, l2, l3, l4)
	a = m.M
	goto a
hk:
	eY = b + 232
	Al = m.G1
	Am = m.G0
	aA = Am - 16
	m.G0 = aA
	An = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Ao = m.G15
	if eX == Ao {
		goto ic
	}
	Ap = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Ap&255 != 0 {
		goto id
	}
	if An != 0 {
		goto ie
	}
	la = 0
ig:
	Fn591(m, l4+144, la, Al+52651, 8, eX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eY))) = -1
a7:
	m.G0 = aA + 16
	Ar = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if Ar == -1 {
		goto ih
	}
	As = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = As
	XD = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = XD
	goto a
ic:
	*(*int32)(unsafe.Add(a, uint32(eY))) = -1
	goto a7
id:
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = 40
	lb = m.G1
	*(*int32)(unsafe.Add(a, uint32(aA))) = lb + 54681
	Aq = m.G2
	lc = 8
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = base.I64_extend_i32_u(Aq+lc)<<32 | base.I64_extend_i32_u(aA)
	Fn214(m, eY, lb+3861, aA+lc)
	a = m.M
	goto a7
ie:
	la = l4 + 212
	goto ig
ih:
	Fn621(m, l0, l2, l3, l4)
	a = m.M
	goto a
hh:
	AJ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = AJ
	XF = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = XF
	AK = m.G6
	lj = *(*int32)(unsafe.Add(a, uint32(AK)))
	if 1073741823 < lj {
		goto a
	}
	AL = m.G6
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(AL))) = lk
	if lk != 0 {
		goto a
	}
	AM = m.G6
	m.Env.X_Py_Dealloc(m, AM)
	a = m.M
	goto a
hb:
	Fn633(m, b+232, l3, cN)
	a = m.M
	AH = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if AH == -1 {
		goto ii
	}
	AI = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = AI
	XE = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = XE
	goto a
hd:
	*(*int32)(unsafe.Add(a, uint32(eZ))) = -1
	goto aX
he:
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = 40
	lf = m.G1
	*(*int32)(unsafe.Add(a, uint32(aB))) = lf + 54681
	AC = m.G2
	lg = 8
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = base.I64_extend_i32_u(AC+lg)<<32 | base.I64_extend_i32_u(aB)
	Fn214(m, eZ, lf+3861, aB+lg)
	a = m.M
	goto aX
hf:
	le = l4 + 212
	goto hg
ii:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
g6:
	*(*int32)(unsafe.Add(a, uint32(e0))) = -1
	goto aW
g7:
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = 40
	ln = m.G1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ln + 54681
	AW = m.G2
	lo = 8
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = base.I64_extend_i32_u(AW+lo)<<32 | base.I64_extend_i32_u(aC)
	Fn214(m, e0, ln+3861, aC+lo)
	a = m.M
	goto aW
g8:
	lm = l4 + 212
	goto g9
ha:
	A1 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A1
	XG = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = XG
	A2 = m.G25
	lr = *(*int32)(unsafe.Add(a, uint32(A2)))
	if 1073741823 < lr {
		goto a
	}
	A3 = m.G25
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(A3))) = ls
	if ls != 0 {
		goto a
	}
	A4 = m.G25
	m.Env.X_Py_Dealloc(m, A4)
	a = m.M
	goto a
a8:
	e3 = b + 232
	A9 = m.G1
	Ba = m.G0
	aD = Ba - 16
	m.G0 = aD
	Bb = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Bc = m.G15
	if e1 == Bc {
		goto ij
	}
	Bd = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Bd&255 != 0 {
		goto ik
	}
	if Bb != 0 {
		goto il
	}
	lu = 0
im:
	Fn591(m, l4+144, lu, A9+52662, 8, e1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e3))) = -1
a9:
	m.G0 = aD + 16
	Bf = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if Bf != -1 {
		goto in
	}
	Fn621(m, l0, l2, l3, l4)
	a = m.M
	lx = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < lx {
		goto a
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ly
	if ly != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto a
io:
	aa = *(*int32)(unsafe.Add(a, uint32(A8)+4))
	lt = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < lt {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = lt + 1
	goto a8
g4:
	A8 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.G0 = o + 80
	goto io
ij:
	*(*int32)(unsafe.Add(a, uint32(e3))) = -1
	goto a9
ik:
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = 40
	lv = m.G1
	*(*int32)(unsafe.Add(a, uint32(aD))) = lv + 54681
	Be = m.G2
	lw = 8
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = base.I64_extend_i32_u(Be+lw)<<32 | base.I64_extend_i32_u(aD)
	Fn214(m, e3, lv+3861, aD+lw)
	a = m.M
	goto a9
il:
	lu = l4 + 212
	goto im
in:
	Bg = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Bg
	XL = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = XL
	lz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < lz {
		goto a
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = lA
	if lA != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto a
gZ:
	*(*int32)(unsafe.Add(a, uint32(e5))) = -1
	goto aV
g0:
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = 40
	lC = m.G1
	*(*int32)(unsafe.Add(a, uint32(aE))) = lC + 54681
	Bn = m.G2
	lD = 8
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = base.I64_extend_i32_u(Bn+lD)<<32 | base.I64_extend_i32_u(aE)
	Fn214(m, e5, lC+3861, aE+lD)
	a = m.M
	goto aV
g1:
	lB = l4 + 212
	goto g2
g3:
	Bp = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Bp
	XM = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = XM
	Fn535(m, b+8)
	a = m.M
	goto a
gY:
	Fn621(m, l0, l2, l3, l4)
	a = m.M
	goto ae
gT:
	Bz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	BA = *(*int32)(unsafe.Add(a, uint32(b)+236))
	Fn635(m, l0, Bz, BA, l3)
	a = m.M
	goto ae
gU:
	*(*int32)(unsafe.Add(a, uint32(e6))) = -1
	goto aU
gV:
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = 40
	lG = m.G1
	*(*int32)(unsafe.Add(a, uint32(aF))) = lG + 54681
	Bw = m.G2
	lH = 8
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = base.I64_extend_i32_u(Bw+lH)<<32 | base.I64_extend_i32_u(aF)
	Fn214(m, e6, lG+3861, aF+lH)
	a = m.M
	goto aU
gW:
	lF = l4 + 212
	goto gX
ba:
	e9 = b + 232
	BF = m.G1
	BG = m.G0
	aG = BG - 16
	m.G0 = aG
	BH = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	BI = m.G15
	if e7 == BI {
		goto ip
	}
	BJ = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if BJ&255 != 0 {
		goto iq
	}
	if BH != 0 {
		goto ir
	}
	lJ = 0
is:
	Fn591(m, l4+144, lJ, BF+50978, 4, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e9))) = -1
bb:
	m.G0 = aG + 16
	BL = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if BL != -1 {
		goto it
	}
	Fn621(m, l0, l2, l3, l4)
	a = m.M
	lM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < lM {
		goto a
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = lN
	if lN != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto a
iu:
	ab = *(*int32)(unsafe.Add(a, uint32(BE)+8))
	lI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < lI {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = lI + 1
	goto ba
gS:
	BE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.G0 = p + 80
	goto iu
ip:
	*(*int32)(unsafe.Add(a, uint32(e9))) = -1
	goto bb
iq:
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = 40
	lK = m.G1
	*(*int32)(unsafe.Add(a, uint32(aG))) = lK + 54681
	BK = m.G2
	lL = 8
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = base.I64_extend_i32_u(BK+lL)<<32 | base.I64_extend_i32_u(aG)
	Fn214(m, e9, lK+3861, aG+lL)
	a = m.M
	goto bb
ir:
	lJ = l4 + 212
	goto is
it:
	BM = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = BM
	XS = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = XS
	lO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < lO {
		goto a
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = lP
	if lP != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto a
gR:
	Cd = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Cd
	XT = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = XT
	Ce = m.G5
	l7 = *(*int32)(unsafe.Add(a, uint32(Ce)))
	if 1073741823 < l7 {
		goto a
	}
	Cf = m.G5
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(Cf))) = l8
	if l8 != 0 {
		goto a
	}
	Cg = m.G5
	m.Env.X_Py_Dealloc(m, Cg)
	a = m.M
	goto a
gL:
	cO = b + 232
	B2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	B3 = *(*int32)(unsafe.Add(a, uint32(l3)))
	fb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B3 != fb {
		fd = fb
		goto iv
	}
	fc = 1
	Fn255(m, l3, fb, fc, fc, fc)
	a = m.M
	B4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	fd = B4
iv:
	lW = 1
	cP = fd + lW
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cP
	lX = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	B5 = 91
	*(*uint8)(unsafe.Add(a, uint32(lX+fd))) = uint8(B5)
	if B2 != 0 {
		lZ = lW
		goto iw
	}
	B6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if B6 != cP {
		ff = cP
		lY = lX
		goto ix
	}
	fe = 1
	Fn255(m, l3, cP, fe, fe, fe)
	a = m.M
	B7 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	B8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ff = B8
	lY = B7
ix:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = ff + 1
	B9 = 93
	*(*uint8)(unsafe.Add(a, uint32(lY+ff))) = uint8(B9)
	lZ = 0
iw:
	*(*int32)(unsafe.Add(a, uint32(cO)+8)) = l3
	*(*uint8)(unsafe.Add(a, uint32(cO)+5)) = uint8(lZ)
	Ca = 0
	*(*uint8)(unsafe.Add(a, uint32(cO)+4)) = uint8(Ca)
	*(*int32)(unsafe.Add(a, uint32(cO))) = -1
	yi = *(*int64)(unsafe.Add(a, uint32(b)+236))
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if l5 == -1 {
		goto iy
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = yi
	*(*int32)(unsafe.Add(a, uint32(l0))) = l5
	goto a
gN:
	*(*int32)(unsafe.Add(a, uint32(fa))) = -1
	goto aT
gO:
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = 40
	lS = m.G1
	*(*int32)(unsafe.Add(a, uint32(aH))) = lS + 54681
	BX = m.G2
	lT = 8
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = base.I64_extend_i32_u(BX+lT)<<32 | base.I64_extend_i32_u(aH)
	Fn214(m, fa, lS+3861, aH+lT)
	a = m.M
	goto aT
gP:
	lR = l4 + 212
	goto gQ
iy:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = yi
	Cb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	Cc = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if cR == 0 {
		goto A
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if l6 < 1073741824 {
		goto fY
	}
	goto A
gK:
	Cj = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if Cj == 2 {
		goto iz
	}
	cS = b + 232
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	Ck = *(*int32)(unsafe.Add(a, uint32(l3)))
	fg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Ck != fg {
		fi = fg
		goto iA
	}
	fh = 1
	Fn255(m, l3, fg, fh, fh, fh)
	a = m.M
	Cl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	fi = Cl
iA:
	ma = 1
	cT = fi + ma
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cT
	mb = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Cm = 91
	*(*uint8)(unsafe.Add(a, uint32(mb+fi))) = uint8(Cm)
	if l9 != 0 {
		md = ma
		goto iB
	}
	Cn = *(*int32)(unsafe.Add(a, uint32(l3)))
	if Cn != cT {
		fk = cT
		mc = mb
		goto iC
	}
	fj = 1
	Fn255(m, l3, cT, fj, fj, fj)
	a = m.M
	Co = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Cp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	fk = Cp
	mc = Co
iC:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = fk + 1
	Cq = 93
	*(*uint8)(unsafe.Add(a, uint32(mc+fk))) = uint8(Cq)
	md = 0
iB:
	*(*int32)(unsafe.Add(a, uint32(cS)+8)) = l3
	*(*uint8)(unsafe.Add(a, uint32(cS)+5)) = uint8(md)
	Cr = 0
	*(*uint8)(unsafe.Add(a, uint32(cS)+4)) = uint8(Cr)
	*(*int32)(unsafe.Add(a, uint32(cS))) = -1
	yj = *(*int64)(unsafe.Add(a, uint32(b)+236))
	me = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if me != -1 {
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = yj
		*(*int32)(unsafe.Add(a, uint32(l0))) = me
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = yj
	CB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	cV = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if cV == 0 {
		goto B
	}
	mj = *(*int32)(unsafe.Add(a, uint32(cV)))
	if mj < 1073741824 {
		goto fZ
	}
	goto B
iz:
	fl = b + 232
	Cs = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Ct = *(*int32)(unsafe.Add(a, uint32(c+12)))
	mf = *(*int32)(unsafe.Add(a, uint32(l2)))
	Cu = m.G0
	aI = Cu - 16
	m.G0 = aI
	Cv = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Cw = m.G15
	if mf == Cw {
		goto iD
	}
	Cx = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Cx&255 != 0 {
		goto iE
	}
	if Cv != 0 {
		goto iF
	}
	mg = 0
iG:
	Fn591(m, l4+144, mg, Cs, Ct, mf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fl))) = -1
bc:
	m.G0 = aI + 16
	Cz = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if Cz == -1 {
		goto iH
	}
	CA = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = CA
	XZ = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = XZ
	goto a
iD:
	*(*int32)(unsafe.Add(a, uint32(fl))) = -1
	goto bc
iE:
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = 40
	mh = m.G1
	*(*int32)(unsafe.Add(a, uint32(aI))) = mh + 54681
	Cy = m.G2
	mi = 8
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = base.I64_extend_i32_u(Cy+mi)<<32 | base.I64_extend_i32_u(aI)
	Fn214(m, fl, mh+3861, aI+mi)
	a = m.M
	goto bc
iF:
	mg = l4 + 212
	goto iG
iH:
	Fn621(m, l0, l2, l3, l4)
	a = m.M
	goto a
gJ:
	Dt = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Dt
	X6 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X6
	Du = m.G22
	mN = *(*int32)(unsafe.Add(a, uint32(Du)))
	if 1073741823 < mN {
		goto a
	}
	Dv = m.G22
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(Dv))) = mO
	if mO != 0 {
		goto a
	}
	Dw = m.G22
	m.Env.X_Py_Dealloc(m, Dw)
	a = m.M
	goto a
aR:
	cW = b + 232
	CS = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	CT = *(*int32)(unsafe.Add(a, uint32(l3)))
	fn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if CT != fn {
		fp = fn
		goto iI
	}
	fo = 1
	Fn255(m, l3, fn, fo, fo, fo)
	a = m.M
	CU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	fp = CU
iI:
	mr = 1
	cX = fp + mr
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cX
	ms = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	CV = 91
	*(*uint8)(unsafe.Add(a, uint32(ms+fp))) = uint8(CV)
	if CS != 0 {
		mu = mr
		goto iJ
	}
	CW = *(*int32)(unsafe.Add(a, uint32(l3)))
	if CW != cX {
		fr = cX
		mt = ms
		goto iK
	}
	fq = 1
	Fn255(m, l3, cX, fq, fq, fq)
	a = m.M
	CX = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	CY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	fr = CY
	mt = CX
iK:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = fr + 1
	CZ = 93
	*(*uint8)(unsafe.Add(a, uint32(mt+fr))) = uint8(CZ)
	mu = 0
iJ:
	*(*int32)(unsafe.Add(a, uint32(cW)+8)) = l3
	*(*uint8)(unsafe.Add(a, uint32(cW)+5)) = uint8(mu)
	C0 = 0
	*(*uint8)(unsafe.Add(a, uint32(cW)+4)) = uint8(C0)
	*(*int32)(unsafe.Add(a, uint32(cW))) = -1
	mv = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if mv == -1 {
		goto iL
	}
	X0 = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = X0
	*(*int32)(unsafe.Add(a, uint32(l0))) = mv
	goto a
gF:
	*(*int32)(unsafe.Add(a, uint32(fm))) = -1
	goto aS
gG:
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = 40
	mn = m.G1
	*(*int32)(unsafe.Add(a, uint32(aK))) = mn + 54681
	CN = m.G2
	mo = 8
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = base.I64_extend_i32_u(CN+mo)<<32 | base.I64_extend_i32_u(aK)
	Fn214(m, fm, mn+3861, aK+mo)
	a = m.M
	goto aS
gH:
	mm = l4 + 212
	goto gI
iL:
	D = *(*int32)(unsafe.Add(a, uint32(b)+240))
	C1 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	C2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mw = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < mw {
		goto iM
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = mw + 1
iM:
	aL = Fn361(m, aJ)
	a = m.M
	cl = C1
iN:
	Fn297(m, b+232, aL)
	a = m.M
	C3 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	switch C3 {
	case 0:
		goto iO
	default:
	case 2:
		goto iP
	}
	X1 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = X1
	X2 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = X2
	X3 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = X3
	X4 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = X4
	fs = m.G1
	C4 = m.G0
	N = C4 - 32
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(N))) = fs + 206143
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = fs + 525444
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = b + 416
	mx = m.G2
	yk = 32
	my = 8
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = base.I64_extend_i32_u(mx+28)<<(uint(yk)%64) | base.I64_extend_i32_u(N+my)
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = base.I64_extend_i32_u(mx+my)<<(uint(yk)%64) | base.I64_extend_i32_u(N)
	C5 = m.G1
	Fn217(m, C5+3518, N+16, fs+526388)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iQ:
	mL = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < mL {
		goto bd
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = mM
	if mM != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bd:
	cl = cl&-65282 | 512
	goto iN
iP:
	mI = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < mI {
		goto be
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = mJ
	if mJ != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cl
	fy = b + 232
	Dn = int32(*(*uint8)(unsafe.Add(a, uint32(fy))))
	if Dn == 1 {
		goto iR
	}
	Do = int32(*(*uint8)(unsafe.Add(a, uint32(fy)+1)))
	if Do == 0 {
		goto iS
	}
	bB = *(*int32)(unsafe.Add(a, uint32(fy)+4))
	Dp = *(*int32)(unsafe.Add(a, uint32(bB)))
	fz = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if Dp != fz {
		fB = fz
		goto iT
	}
	fA = 1
	Fn255(m, bB, fz, fA, fA, fA)
	a = m.M
	Dq = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	fB = Dq
iT:
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = fB + 1
	Dr = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	Ds = 93
	*(*uint8)(unsafe.Add(a, uint32(Dr+fB))) = uint8(Ds)
iS:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
iO:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = aM
	C6 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if C6 != 1 {
		mz = C2
		goto iU
	}
	C7 = m.G1
	C8 = int32(*(*uint8)(unsafe.Add(a, uint32(C7)+uint32(_consts[12]))))
	if C8 == 3 {
		goto iV
	}
	Fn402(m)
	a = m.M
iV:
	C9 = m.G1
	Da = *(*int32)(unsafe.Add(a, uint32(C9)+uint32(_consts[13])))
	mz = Da
iU:
	if cl&1 != 0 {
		goto f0
	}
	if cl&65280 == 256 {
		goto bf
	}
	Db = *(*int32)(unsafe.Add(a, uint32(D)))
	ft = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if Db != ft {
		fx = ft
		goto bg
	}
	cY = 1
	Dc = m.G0
	aN = Dc - 16
	m.G0 = aN
	fu = cY + ft
	if uint32(cY) <= uint32(fu) {
		goto iW
	}
	mA = 0
	Fn257(m, mA, mA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	Fn615(m, b+232, mz+8, b+416, D, l4)
	a = m.M
	Dl = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if Dl == -1 {
		goto iQ
	}
	Dm = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Dm
	X5 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X5
	mE = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < mE {
		goto bh
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = mF
	if mF != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bh:
	mG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < mG {
		goto a
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = mH
	if mH != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto a
bg:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = fx + 1
	Dj = *(*int32)(unsafe.Add(a, uint32(D)+4))
	Dk = 44
	*(*uint8)(unsafe.Add(a, uint32(Dj+fx))) = uint8(Dk)
	goto bf
iX:
	Di = *(*int32)(unsafe.Add(a, uint32(D)+8))
	fx = Di
	goto bg
iW:
	mB = *(*int32)(unsafe.Add(a, uint32(D)))
	Dd = *(*int32)(unsafe.Add(a, uint32(D)+4))
	mC = 8
	mD = mB << 1
	if uint32(fu) < uint32(mD) {
		goto iY
	}
	fv = fu
iZ:
	if uint32(fv) < uint32(mC) {
		goto i0
	}
	fw = fv
i1:
	Fn259(m, aN+4, mB, Dd, fw, cY, cY)
	a = m.M
	De = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if De != 1 {
		goto i2
	}
	Df = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	Dg = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	Fn257(m, Df, Dg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iY:
	fv = mD
	goto iZ
i0:
	fw = mC
	goto i1
i2:
	Dh = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	*(*int32)(unsafe.Add(a, uint32(D))) = fw
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = Dh
	m.G0 = aN + 16
	goto iX
iR:
	mK = m.G1
	Fn296(m, mK+211140, 40, mK+515860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gD:
	Eo = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Eo
	Yd = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Yd
	Ep = m.G23
	nh = *(*int32)(unsafe.Add(a, uint32(Ep)))
	if 1073741823 < nh {
		goto a
	}
	Eq = m.G23
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(Eq))) = ni
	if ni != 0 {
		goto a
	}
	Er = m.G23
	m.Env.X_Py_Dealloc(m, Er)
	a = m.M
	goto a
aP:
	cZ = b + 232
	DN = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	DO = *(*int32)(unsafe.Add(a, uint32(l3)))
	fD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if DO != fD {
		fF = fD
		goto i3
	}
	fE = 1
	Fn255(m, l3, fD, fE, fE, fE)
	a = m.M
	DP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	fF = DP
i3:
	mW = 1
	c0 = fF + mW
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = c0
	mX = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	DQ = 91
	*(*uint8)(unsafe.Add(a, uint32(mX+fF))) = uint8(DQ)
	if DN != 0 {
		mZ = mW
		goto i4
	}
	DR = *(*int32)(unsafe.Add(a, uint32(l3)))
	if DR != c0 {
		fH = c0
		mY = mX
		goto i5
	}
	fG = 1
	Fn255(m, l3, c0, fG, fG, fG)
	a = m.M
	DS = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	DT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	fH = DT
	mY = DS
i5:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = fH + 1
	DU = 93
	*(*uint8)(unsafe.Add(a, uint32(mY+fH))) = uint8(DU)
	mZ = 0
i4:
	*(*int32)(unsafe.Add(a, uint32(cZ)+8)) = l3
	*(*uint8)(unsafe.Add(a, uint32(cZ)+5)) = uint8(mZ)
	DV = 0
	*(*uint8)(unsafe.Add(a, uint32(cZ)+4)) = uint8(DV)
	*(*int32)(unsafe.Add(a, uint32(cZ))) = -1
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if m0 == -1 {
		goto i6
	}
	X7 = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = X7
	*(*int32)(unsafe.Add(a, uint32(l0))) = m0
	goto a
gz:
	*(*int32)(unsafe.Add(a, uint32(fC))) = -1
	goto aQ
gA:
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = 40
	mS = m.G1
	*(*int32)(unsafe.Add(a, uint32(aO))) = mS + 54681
	DI = m.G2
	mT = 8
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = base.I64_extend_i32_u(DI+mT)<<32 | base.I64_extend_i32_u(aO)
	Fn214(m, fC, mS+3861, aO+mT)
	a = m.M
	goto aQ
gB:
	mR = l4 + 212
	goto gC
i6:
	E = *(*int32)(unsafe.Add(a, uint32(b)+240))
	DW = *(*int32)(unsafe.Add(a, uint32(b)+236))
	DX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aP = Fn366(m, cm)
	a = m.M
	cn = DW
i7:
	Fn297(m, b+232, aP)
	a = m.M
	DY = *(*int32)(unsafe.Add(a, uint32(b)+232))
	switch DY {
	case 0:
		goto i8
	default:
	case 2:
		goto i9
	}
	X8 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = X8
	X9 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = X9
	Ya = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Ya
	Yb = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Yb
	fI = m.G1
	DZ = m.G0
	O = DZ - 32
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(O))) = fI + 206177
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = fI + 525444
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = b + 416
	m1 = m.G2
	yl = 32
	m2 = 8
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = base.I64_extend_i32_u(m1+28)<<(uint(yl)%64) | base.I64_extend_i32_u(O+m2)
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = base.I64_extend_i32_u(m1+m2)<<(uint(yl)%64) | base.I64_extend_i32_u(O)
	D0 = m.G1
	Fn217(m, D0+3518, O+16, fI+526404)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ja:
	nf = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < nf {
		goto bi
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ng
	if ng != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bi:
	cn = cn&-65282 | 512
	goto i7
i9:
	nc = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < nc {
		goto bj
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = nd
	if nd != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cn
	fO = b + 232
	Ei = int32(*(*uint8)(unsafe.Add(a, uint32(fO))))
	if Ei == 1 {
		goto jb
	}
	Ej = int32(*(*uint8)(unsafe.Add(a, uint32(fO)+1)))
	if Ej == 0 {
		goto jc
	}
	bC = *(*int32)(unsafe.Add(a, uint32(fO)+4))
	Ek = *(*int32)(unsafe.Add(a, uint32(bC)))
	fP = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	if Ek != fP {
		fR = fP
		goto jd
	}
	fQ = 1
	Fn255(m, bC, fP, fQ, fQ, fQ)
	a = m.M
	El = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	fR = El
jd:
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = fR + 1
	Em = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	En = 93
	*(*uint8)(unsafe.Add(a, uint32(Em+fR))) = uint8(En)
jc:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
i8:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = aQ
	D1 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if D1 != 1 {
		m3 = DX
		goto je
	}
	D2 = m.G1
	D3 = int32(*(*uint8)(unsafe.Add(a, uint32(D2)+uint32(_consts[12]))))
	if D3 == 3 {
		goto jf
	}
	Fn402(m)
	a = m.M
jf:
	D4 = m.G1
	D5 = *(*int32)(unsafe.Add(a, uint32(D4)+uint32(_consts[13])))
	m3 = D5
je:
	if cn&1 != 0 {
		goto f1
	}
	if cn&65280 == 256 {
		goto bk
	}
	D6 = *(*int32)(unsafe.Add(a, uint32(E)))
	fJ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if D6 != fJ {
		fN = fJ
		goto bl
	}
	c1 = 1
	D7 = m.G0
	aR = D7 - 16
	m.G0 = aR
	fK = c1 + fJ
	if uint32(c1) <= uint32(fK) {
		goto jg
	}
	m4 = 0
	Fn257(m, m4, m4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	Fn615(m, b+232, m3+8, b+416, E, l4)
	a = m.M
	Eg = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if Eg == -1 {
		goto ja
	}
	Eh = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Eh
	Yc = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Yc
	m8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < m8 {
		goto bm
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = m9
	if m9 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bm:
	na = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < na {
		goto a
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = nb
	if nb != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	goto a
bl:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = fN + 1
	Ee = *(*int32)(unsafe.Add(a, uint32(E)+4))
	Ef = 44
	*(*uint8)(unsafe.Add(a, uint32(Ee+fN))) = uint8(Ef)
	goto bk
jh:
	Ed = *(*int32)(unsafe.Add(a, uint32(E)+8))
	fN = Ed
	goto bl
jg:
	m5 = *(*int32)(unsafe.Add(a, uint32(E)))
	D8 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m6 = 8
	m7 = m5 << 1
	if uint32(fK) < uint32(m7) {
		goto ji
	}
	fL = fK
jj:
	if uint32(fL) < uint32(m6) {
		goto jk
	}
	fM = fL
jl:
	Fn259(m, aR+4, m5, D8, fM, c1, c1)
	a = m.M
	D9 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if D9 != 1 {
		goto jm
	}
	Ea = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	Eb = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	Fn257(m, Ea, Eb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ji:
	fL = m7
	goto jj
jk:
	fM = m6
	goto jl
jm:
	Ec = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	*(*int32)(unsafe.Add(a, uint32(E))) = fM
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = Ec
	m.G0 = aR + 16
	goto jh
jb:
	ne = m.G1
	Fn296(m, ne+211140, 40, ne+515860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gx:
	EQ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = EQ
	Yf = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Yf
	nx = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < nx {
		goto a
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ny
	if ny != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto a
gp:
	Fn368(m, b+232, F)
	a = m.M
	nr = *(*int32)(unsafe.Add(a, uint32(b)+232))
	ns = 1
	EF = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if nr != ns {
		goto jn
	}
	Fn634(m, b+232)
	a = m.M
jn:
	c2 = b + 232
	EG = *(*int32)(unsafe.Add(a, uint32(l3)))
	fU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if EG != fU {
		fW = fU
		goto jo
	}
	fV = 1
	Fn255(m, l3, fU, fV, fV, fV)
	a = m.M
	EH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	fW = EH
jo:
	c3 = 1
	c4 = fW + c3
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = c4
	nt = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	EI = 91
	*(*uint8)(unsafe.Add(a, uint32(nt+fW))) = uint8(EI)
	if nr^ns != c3 {
		fZ = c3
		goto bn
	}
	if EF != 0 {
		fZ = c3
		goto bn
	}
	EJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if EJ != c4 {
		fY = c4
		nu = nt
		goto jp
	}
	fX = 1
	Fn255(m, l3, c4, fX, fX, fX)
	a = m.M
	EK = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	EL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	fY = EL
	nu = EK
jp:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = fY + 1
	EM = 93
	*(*uint8)(unsafe.Add(a, uint32(nu+fY))) = uint8(EM)
	fZ = 0
bn:
	*(*int32)(unsafe.Add(a, uint32(c2)+8)) = l3
	*(*uint8)(unsafe.Add(a, uint32(c2)+5)) = uint8(fZ)
	EN = 0
	*(*uint8)(unsafe.Add(a, uint32(c2)+4)) = uint8(EN)
	*(*int32)(unsafe.Add(a, uint32(c2))) = -1
	nv = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if nv == -1 {
		goto jq
	}
	Ye = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = Ye
	*(*int32)(unsafe.Add(a, uint32(l0))) = nv
	goto a
gq:
	Ev = m.G1
	Fn446(m, b+232, Ev+604688, b+416)
	a = m.M
	Ew = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if Ew != 0 {
		goto f2
	}
	Ex = *(*int32)(unsafe.Add(a, uint32(b)+236))
	nj = Ex
	goto gr
gt:
	*(*int32)(unsafe.Add(a, uint32(fT))) = -1
	goto aO
gu:
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = 40
	nn = m.G1
	*(*int32)(unsafe.Add(a, uint32(aS))) = nn + 54681
	ED = m.G2
	no = 8
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = base.I64_extend_i32_u(ED+no)<<32 | base.I64_extend_i32_u(aS)
	Fn214(m, fT, nn+3861, aS+no)
	a = m.M
	goto aO
gv:
	nm = l4 + 212
	goto gw
jq:
	G = *(*int32)(unsafe.Add(a, uint32(b)+240))
	EO = *(*int32)(unsafe.Add(a, uint32(b)+236))
	EP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	c6 = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if c6 == 0 {
		goto C
	}
	nw = *(*int32)(unsafe.Add(a, uint32(c6)))
	if nw < 1073741824 {
		goto f3
	}
	goto C
gn:
	Ga = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Ga
	Yt = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Yt
	Gb = m.G14
	n8 = *(*int32)(unsafe.Add(a, uint32(Gb)))
	if 1073741823 < n8 {
		goto a
	}
	Gc = m.G14
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(Gc))) = n9
	if n9 != 0 {
		goto a
	}
	Gd = m.G14
	m.Env.X_Py_Dealloc(m, Gd)
	a = m.M
	goto a
gh:
	c7 = b + 232
	E6 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	E7 = *(*int32)(unsafe.Add(a, uint32(l3)))
	f1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E7 != f1 {
		f3 = f1
		goto jr
	}
	f2 = 1
	Fn255(m, l3, f1, f2, f2, f2)
	a = m.M
	E8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	f3 = E8
jr:
	nF = 1
	c8 = f3 + nF
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = c8
	nG = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	E9 = 123
	*(*uint8)(unsafe.Add(a, uint32(nG+f3))) = uint8(E9)
	if E6 != 0 {
		nI = nF
		goto js
	}
	Fa = *(*int32)(unsafe.Add(a, uint32(l3)))
	if Fa != c8 {
		f5 = c8
		nH = nG
		goto jt
	}
	f4 = 1
	Fn255(m, l3, c8, f4, f4, f4)
	a = m.M
	Fb = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Fc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	f5 = Fc
	nH = Fb
jt:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = f5 + 1
	Fd = 125
	*(*uint8)(unsafe.Add(a, uint32(nH+f5))) = uint8(Fd)
	nI = 0
js:
	*(*int32)(unsafe.Add(a, uint32(c7)+8)) = l3
	*(*uint8)(unsafe.Add(a, uint32(c7)+5)) = uint8(nI)
	Fe = 0
	*(*uint8)(unsafe.Add(a, uint32(c7)+4)) = uint8(Fe)
	*(*int32)(unsafe.Add(a, uint32(c7))) = -1
	ym = *(*int64)(unsafe.Add(a, uint32(b)+236))
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if nJ == -1 {
		goto ju
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ym
	*(*int32)(unsafe.Add(a, uint32(l0))) = nJ
	goto a
gj:
	*(*int32)(unsafe.Add(a, uint32(f0))) = -1
	goto aN
gk:
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = 40
	nB = m.G1
	*(*int32)(unsafe.Add(a, uint32(aT))) = nB + 54681
	E1 = m.G2
	nC = 8
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = base.I64_extend_i32_u(E1+nC)<<32 | base.I64_extend_i32_u(aT)
	Fn214(m, f0, nB+3861, aT+nC)
	a = m.M
	goto aN
gl:
	nA = l4 + 212
	goto gm
ju:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ym
	Ff = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	nK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < nK {
		goto jv
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = nK + 1
jv:
	f6 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	Fh = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if f6 != Fh {
		goto bo
	}
	nL = b + 232 | 4
	c9 = b + 240
	nM = P
jw:
	Fi = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Fi == -1 {
		goto f4
	}
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = f7
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f7
	Fj = m.Env.PyDict_Next(m, nM, b+68, b+416, b+232)
	a = m.M
	if Fj == f7 {
		goto jx
	}
	Fk = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Fk + -1
	S = *(*int32)(unsafe.Add(a, uint32(b)+416))
	nN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < nN {
		goto jy
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = nN + 1
jy:
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	nO = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < nO {
		goto jz
	}
	*(*int32)(unsafe.Add(a, uint32(f8))) = nO + 1
jz:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f8
	Fl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fm = *(*int32)(unsafe.Add(a, uint32(c+28)))
	Fn542(m, b+232, Fl, Fm, b+192, l4)
	a = m.M
	Fn = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if Fn == 0 {
		goto jA
	}
	Yg = *(*int64)(unsafe.Add(a, uint32(c9)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Yg
	Yh = *(*int64)(unsafe.Add(a, uint32(c9)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Yh
	Yi = *(*int64)(unsafe.Add(a, uint32(c9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Yi
	Yj = *(*int64)(unsafe.Add(a, uint32(c9)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Yj
	Fn620(m, b+376, b+416)
	a = m.M
	Yk = *(*int64)(unsafe.Add(a, uint32(b)+376))
	Fo = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Fo
	*(*int64)(unsafe.Add(a, uint32(l0))) = Yk
jB:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+196))
	nW = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < nW {
		goto bp
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = nX
	if nX != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
bp:
	nY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < nY {
		goto bq
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = nZ
	if nZ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bq:
	gm = *(*int32)(unsafe.Add(a, uint32(b)+64))
	n0 = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < n0 {
		goto a
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = n1
	if n1 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
	goto a
bo:
	n7 = m.G1
	F8 = m.G0
	ad = F8 - 32
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = n7 + 50068
	F9 = 1
	*(*uint16)(unsafe.Add(a, uint32(ad)+28)) = uint16(F9)
	*(*int32)(unsafe.Add(a, uint32(ad)+24)) = n7 + 495428
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = ad + 12
	Fn2771(m, ad+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jC:
	goto bo
br:
	gn = *(*int32)(unsafe.Add(a, uint32(b)+196))
	n2 = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < n2 {
		goto bs
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = n3
	if n3 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
bs:
	n4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < n4 {
		goto bt
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = n5
	if n5 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bt:
	F6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	F7 = *(*int32)(unsafe.Add(a, uint32(n6)+8))
	if F6 == F7 {
		nM = n6
		goto jw
	}
	goto jC
jD:
	F4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if F4 < 1 {
		goto jE
	}
	F5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	m.Env.Free(m, F5)
	a = m.M
jE:
	Fn363(m, b+376)
	a = m.M
	goto br
jA:
	Fv = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if Fv != 1 {
		goto br
	}
	Fw = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Ym = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	Fx = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = Fx
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = Fw
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Ym
	Fy = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = Fy + 43
	Fn543(m, b+232, Ff+8, b+192, l4)
	a = m.M
	Fz = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if Fz != 1 {
		goto jF
	}
	Yn = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Yn
	Yo = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Yo
	Yp = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Yp
	Yq = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Yq
	Fn620(m, b+216, b+416)
	a = m.M
	nS = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = nS
	yn = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = yn
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = nS
	*(*int64)(unsafe.Add(a, uint32(l0))) = yn
bu:
	Fn363(m, b+376)
	a = m.M
	goto jB
jx:
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	nP = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < nP {
		goto bv
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = nQ
	if nQ != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
bv:
	Yl = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Yl
	ga = b + 232
	Fp = int32(*(*uint8)(unsafe.Add(a, uint32(ga))))
	if Fp == 1 {
		goto jG
	}
	Fq = int32(*(*uint8)(unsafe.Add(a, uint32(ga)+1)))
	if Fq == 0 {
		goto jH
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ga)+4))
	Fr = *(*int32)(unsafe.Add(a, uint32(bD)))
	gb = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	if Fr != gb {
		gd = gb
		goto jI
	}
	gc = 1
	Fn255(m, bD, gb, gc, gc, gc)
	a = m.M
	Fs = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	gd = Fs
jI:
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = gd + 1
	Ft = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	Fu = 125
	*(*uint8)(unsafe.Add(a, uint32(Ft+gd))) = uint8(Fu)
jH:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
jG:
	nR = m.G1
	Fn296(m, nR+211140, 40, nR+517260)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jF:
	Yr = *(*int64)(unsafe.Add(a, uint32(nL)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Yr
	FA = *(*int32)(unsafe.Add(a, uint32(nL)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = FA
	FB = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if FB != 1 {
		nT = Fg
		goto jJ
	}
	FC = m.G1
	FD = int32(*(*uint8)(unsafe.Add(a, uint32(FC)+uint32(_consts[12]))))
	if FD == 3 {
		goto jK
	}
	Fn402(m)
	a = m.M
jK:
	FE = m.G1
	FF = *(*int32)(unsafe.Add(a, uint32(FE)+uint32(_consts[13])))
	nT = FF
jJ:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = nT + 8
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = b + 196
	ge = b + 416
	da = b + 184
	nU = b + 48
	aU = b + 232
	FG = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	if FG == 1 {
		goto jL
	}
	FH = *(*int32)(unsafe.Add(a, uint32(nU)+8))
	FI = *(*int32)(unsafe.Add(a, uint32(nU)+4))
	q = *(*int32)(unsafe.Add(a, uint32(da)+4))
	FJ = int32(*(*uint8)(unsafe.Add(a, uint32(da)+1)))
	if FJ == 1 {
		goto jM
	}
	FK = *(*int32)(unsafe.Add(a, uint32(q)))
	gf = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if FK != gf {
		gh = gf
		goto jN
	}
	gg = 1
	Fn255(m, q, gf, gg, gg, gg)
	a = m.M
	FL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	gh = FL
jN:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = gh + 1
	FM = *(*int32)(unsafe.Add(a, uint32(q)+4))
	FN = 44
	*(*uint8)(unsafe.Add(a, uint32(FM+gh))) = uint8(FN)
jM:
	FO = 2
	*(*uint8)(unsafe.Add(a, uint32(da)+1)) = uint8(FO)
	Fn644(m, ge, q, FI, FH)
	a = m.M
	FP = *(*int32)(unsafe.Add(a, uint32(ge)))
	if FP != -1 {
		goto jO
	}
	FQ = *(*int32)(unsafe.Add(a, uint32(q)))
	gi = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if FQ != gi {
		gk = gi
		goto jP
	}
	gj = 1
	Fn255(m, q, gi, gj, gj, gj)
	a = m.M
	FR = *(*int32)(unsafe.Add(a, uint32(q)+8))
	gk = FR
jP:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = gk + 1
	FS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	FT = 58
	*(*uint8)(unsafe.Add(a, uint32(FS+gk))) = uint8(FT)
	FU = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if FU != 0 {
		goto jQ
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = -1
	FV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	FW = *(*int32)(unsafe.Add(a, uint32(aU)))
	FX = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	Fn615(m, ge, FV, FW, q, FX)
	a = m.M
	FY = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = FY + 1
jO:
	F0 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if F0 == -1 {
		goto jD
	}
	F1 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F1
	Ys = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Ys
	F2 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if F2 < 1 {
		goto bu
	}
	F3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	m.Env.Free(m, F3)
	a = m.M
	goto bu
jQ:
	FZ = m.G1
	Fn765(m, FZ+494096)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jL:
	nV = m.G1
	Fn296(m, nV+211140, 40, nV+494208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	Fn641(m, b+232, db)
	a = m.M
	Gu = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if Gu != 0 {
		goto dU
	}
	dc = b + 232
	d = *(*int32)(unsafe.Add(a, uint32(b)+236))
	Gv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Gw = *(*int32)(unsafe.Add(a, uint32(l3)))
	gq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Gw != gq {
		gs = gq
		goto jR
	}
	gr = 1
	Fn255(m, l3, gq, gr, gr, gr)
	a = m.M
	Gx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	gs = Gx
jR:
	oe = 1
	dd = gs + oe
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = dd
	of = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Gy = 123
	*(*uint8)(unsafe.Add(a, uint32(of+gs))) = uint8(Gy)
	if Gv != 0 {
		oh = oe
		goto jS
	}
	Gz = *(*int32)(unsafe.Add(a, uint32(l3)))
	if Gz != dd {
		gu = dd
		og = of
		goto jT
	}
	gt = 1
	Fn255(m, l3, dd, gt, gt, gt)
	a = m.M
	GA = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	GB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	gu = GB
	og = GA
jT:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = gu + 1
	GC = 125
	*(*uint8)(unsafe.Add(a, uint32(og+gu))) = uint8(GC)
	oh = 0
jS:
	*(*int32)(unsafe.Add(a, uint32(dc)+8)) = l3
	*(*uint8)(unsafe.Add(a, uint32(dc)+5)) = uint8(oh)
	GD = 0
	*(*uint8)(unsafe.Add(a, uint32(dc)+4)) = uint8(GD)
	*(*int32)(unsafe.Add(a, uint32(dc))) = -1
	yo = *(*int64)(unsafe.Add(a, uint32(b)+236))
	oi = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if oi == -1 {
		goto jU
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = yo
	*(*int32)(unsafe.Add(a, uint32(l0))) = oi
	oj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < oj {
		goto a
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ok
	if ok != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
gc:
	*(*int32)(unsafe.Add(a, uint32(gp))) = -1
	goto aM
gd:
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = 40
	oc = m.G1
	*(*int32)(unsafe.Add(a, uint32(aV))) = oc + 54681
	Gr = m.G2
	od = 8
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = base.I64_extend_i32_u(Gr+od)<<32 | base.I64_extend_i32_u(aV)
	Fn214(m, gp, oc+3861, aV+od)
	a = m.M
	goto aM
ge:
	ob = l4 + 212
	goto gf
gg:
	Fn621(m, l0, l2, l3, l4)
	a = m.M
	goto a
jU:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = yo
	GE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	GF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gv {
		om = gv
		goto jV
	}
	ol = gv + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ol
	om = ol
jV:
	gw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gw == 0 {
		jG = om
		goto an
	}
	on = b + 232 | 4
	ae = b + 240
	oo = 0
	gx = oo
	op = oo
jW:
	GG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = *(*int32)(unsafe.Add(a, uint32(GG+gx)))
	oq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < oq {
		goto jX
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = oq + 1
jX:
	Fn642(m, b+232, T)
	a = m.M
	GH = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if GH == 1 {
		Yv = *(*int64)(unsafe.Add(a, uint32(ae)+24))
		*(*int64)(unsafe.Add(a, uint32(b)+440)) = Yv
		Yw = *(*int64)(unsafe.Add(a, uint32(ae)+16))
		*(*int64)(unsafe.Add(a, uint32(b)+432)) = Yw
		Yx = *(*int64)(unsafe.Add(a, uint32(ae)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+424)) = Yx
		Yy = *(*int64)(unsafe.Add(a, uint32(ae)))
		*(*int64)(unsafe.Add(a, uint32(b)+416)) = Yy
		Fn620(m, b+376, b+416)
		a = m.M
		Yz = *(*int64)(unsafe.Add(a, uint32(b)+376))
		GI = *(*int32)(unsafe.Add(a, uint32(b)+384))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = GI
		*(*int64)(unsafe.Add(a, uint32(l0))) = Yz
		goto o
	}
	GJ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = GJ
	GK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	GL = *(*int32)(unsafe.Add(a, uint32(c+28)))
	Fn542(m, b+232, GK, GL, b+196, l4)
	a = m.M
	GM = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if GM != 1 {
		goto jY
	}
	YA = *(*int64)(unsafe.Add(a, uint32(ae)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = YA
	YB = *(*int64)(unsafe.Add(a, uint32(ae)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = YB
	YC = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = YC
	YD = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = YD
	Fn620(m, b+376, b+416)
	a = m.M
	YE = *(*int64)(unsafe.Add(a, uint32(b)+376))
	GN = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = GN
	*(*int64)(unsafe.Add(a, uint32(l0))) = YE
jZ:
	gF = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ov = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < ov {
		goto bw
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = ow
	if ow != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
bw:
	ox = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ox {
		goto o
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = oy
	if oy != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	goto o
bx:
	gG = *(*int32)(unsafe.Add(a, uint32(b)+184))
	oz = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < oz {
		goto by
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(gG))) = oA
	if oA != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
by:
	oB = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < oB {
		goto bz
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = oC
	if oC != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bz:
	oD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < oD {
		goto bA
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = oE
	if oE != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bA:
	oF = op + 1
	oG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(gw) < uint32(oG) {
		goto j0
	}
	oH = oG
j1:
	if uint32(oH) <= uint32(oF) {
		goto dZ
	}
	gx = gx + 4
	op = oF
	goto jW
j2:
	Ht = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if Ht < 1 {
		goto j3
	}
	Hu = *(*int32)(unsafe.Add(a, uint32(b)+204))
	m.Env.Free(m, Hu)
	a = m.M
j3:
	Fn363(m, b+376)
	a = m.M
	goto bx
jY:
	GO = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if GO != 1 {
		goto bx
	}
	GP = *(*int32)(unsafe.Add(a, uint32(b)+240))
	YF = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	GQ = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = GQ
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = GP
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = YF
	GR = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = GR + 43
	Fn543(m, b+232, GE+8, b+196, l4)
	a = m.M
	GS = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if GS != 1 {
		goto j4
	}
	YG = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = YG
	YH = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = YH
	YI = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = YI
	YJ = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = YJ
	Fn620(m, b+64, b+416)
	a = m.M
	or = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = or
	yp = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = yp
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = or
	*(*int64)(unsafe.Add(a, uint32(l0))) = yp
bB:
	Fn363(m, b+376)
	a = m.M
	goto jZ
j4:
	YK = *(*int64)(unsafe.Add(a, uint32(on)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = YK
	GT = *(*int32)(unsafe.Add(a, uint32(on)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = GT
	GU = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if GU != 1 {
		os = GF
		goto j5
	}
	GV = m.G1
	GW = int32(*(*uint8)(unsafe.Add(a, uint32(GV)+uint32(_consts[12]))))
	if GW == 3 {
		goto j6
	}
	Fn402(m)
	a = m.M
j6:
	GX = m.G1
	GY = *(*int32)(unsafe.Add(a, uint32(GX)+uint32(_consts[13])))
	os = GY
j5:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = os + 8
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = b + 184
	gy = b + 416
	de = b + 48
	ot = b + 200
	aX = b + 232
	GZ = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	if GZ == 1 {
		goto j7
	}
	G3 = *(*int32)(unsafe.Add(a, uint32(ot)+8))
	G7 = *(*int32)(unsafe.Add(a, uint32(ot)+4))
	r = *(*int32)(unsafe.Add(a, uint32(de)+4))
	G8 = int32(*(*uint8)(unsafe.Add(a, uint32(de)+1)))
	if G8 == 1 {
		goto j8
	}
	G9 = *(*int32)(unsafe.Add(a, uint32(r)))
	gz = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if G9 != gz {
		gB = gz
		goto j9
	}
	gA = 1
	Fn255(m, r, gz, gA, gA, gA)
	a = m.M
	Ha = *(*int32)(unsafe.Add(a, uint32(r)+8))
	gB = Ha
j9:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = gB + 1
	Hb = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Hc = 44
	*(*uint8)(unsafe.Add(a, uint32(Hb+gB))) = uint8(Hc)
j8:
	Hd = 2
	*(*uint8)(unsafe.Add(a, uint32(de)+1)) = uint8(Hd)
	Fn644(m, gy, r, G7, G3)
	a = m.M
	He = *(*int32)(unsafe.Add(a, uint32(gy)))
	if He != -1 {
		goto ka
	}
	Hf = *(*int32)(unsafe.Add(a, uint32(r)))
	gC = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if Hf != gC {
		gE = gC
		goto kb
	}
	gD = 1
	Fn255(m, r, gC, gD, gD, gD)
	a = m.M
	Hg = *(*int32)(unsafe.Add(a, uint32(r)+8))
	gE = Hg
kb:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = gE + 1
	Hh = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Hi = 58
	*(*uint8)(unsafe.Add(a, uint32(Hh+gE))) = uint8(Hi)
	Hj = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if Hj != 0 {
		goto kc
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = -1
	Hk = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	Hl = *(*int32)(unsafe.Add(a, uint32(aX)))
	Hm = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	Fn615(m, gy, Hk, Hl, r, Hm)
	a = m.M
	Hn = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = Hn + 1
ka:
	Hp = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if Hp == -1 {
		goto j2
	}
	Hq = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Hq
	YL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = YL
	Hr = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if Hr < 1 {
		goto bB
	}
	Hs = *(*int32)(unsafe.Add(a, uint32(b)+204))
	m.Env.Free(m, Hs)
	a = m.M
	goto bB
kc:
	Ho = m.G1
	Fn765(m, Ho+494096)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j7:
	ou = m.G1
	Fn296(m, ou+211140, 40, ou+494208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j0:
	oH = gw
	goto j1
gb:
	s = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if s == 0 {
		goto kd
	}
	Fn641(m, b+232, s)
	a = m.M
	Hx = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if Hx == 0 {
		goto ke
	}
	YR = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = YR
	YS = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = YS
	YT = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = YT
	YU = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = YU
	Fn620(m, b+376, b+416)
	a = m.M
	YV = *(*int64)(unsafe.Add(a, uint32(b)+376))
	Hy = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Hy
	*(*int64)(unsafe.Add(a, uint32(l0))) = YV
	oI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < oI {
		goto a
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = oJ
	if oJ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
ke:
	df = b + 232
	e = *(*int32)(unsafe.Add(a, uint32(b)+236))
	HI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	HJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	gI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if HJ != gI {
		gK = gI
		goto kf
	}
	gJ = 1
	Fn255(m, l3, gI, gJ, gJ, gJ)
	a = m.M
	HK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	gK = HK
kf:
	oO = 1
	dg = gK + oO
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = dg
	oP = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	HL = 123
	*(*uint8)(unsafe.Add(a, uint32(oP+gK))) = uint8(HL)
	if HI != 0 {
		oR = oO
		goto kg
	}
	HM = *(*int32)(unsafe.Add(a, uint32(l3)))
	if HM != dg {
		gM = dg
		oQ = oP
		goto kh
	}
	gL = 1
	Fn255(m, l3, dg, gL, gL, gL)
	a = m.M
	HN = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	HO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	gM = HO
	oQ = HN
kh:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = gM + 1
	HP = 125
	*(*uint8)(unsafe.Add(a, uint32(oQ+gM))) = uint8(HP)
	oR = 0
kg:
	*(*int32)(unsafe.Add(a, uint32(df)+8)) = l3
	*(*uint8)(unsafe.Add(a, uint32(df)+5)) = uint8(oR)
	HQ = 0
	*(*uint8)(unsafe.Add(a, uint32(df)+4)) = uint8(HQ)
	*(*int32)(unsafe.Add(a, uint32(df))) = -1
	yq = *(*int64)(unsafe.Add(a, uint32(b)+236))
	oS = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if oS == -1 {
		goto ki
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = yq
	*(*int32)(unsafe.Add(a, uint32(l0))) = oS
	oT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < oT {
		goto bC
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = oU
	if oU != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bC:
	oV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < oV {
		goto a
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = oW
	if oW != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
kd:
	gH = b + 232
	Hz = *(*int32)(unsafe.Add(a, uint32(c+8)))
	HA = *(*int32)(unsafe.Add(a, uint32(c+12)))
	oK = *(*int32)(unsafe.Add(a, uint32(l2)))
	HB = m.G0
	aY = HB - 16
	m.G0 = aY
	HC = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	HD = m.G15
	if oK == HD {
		goto kj
	}
	HE = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if HE&255 != 0 {
		goto kk
	}
	if HC != 0 {
		goto kl
	}
	oL = 0
km:
	Fn591(m, l4+144, oL, Hz, HA, oK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gH))) = -1
bD:
	m.G0 = aY + 16
	HG = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if HG == -1 {
		goto kn
	}
	HH = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = HH
	YW = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = YW
	goto a
kj:
	*(*int32)(unsafe.Add(a, uint32(gH))) = -1
	goto bD
kk:
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = 40
	oM = m.G1
	*(*int32)(unsafe.Add(a, uint32(aY))) = oM + 54681
	HF = m.G2
	oN = 8
	*(*int64)(unsafe.Add(a, uint32(aY)+8)) = base.I64_extend_i32_u(HF+oN)<<32 | base.I64_extend_i32_u(aY)
	Fn214(m, gH, oM+3861, aY+oN)
	a = m.M
	goto bD
kl:
	oL = l4 + 212
	goto km
kn:
	Fn621(m, l0, l2, l3, l4)
	a = m.M
	goto a
ki:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = yq
	HR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	HS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gN {
		oY = gN
		goto ko
	}
	oX = gN + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = oX
	oY = oX
ko:
	gO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gO == 0 {
		jz = oY
		goto aq
	}
	oZ = b + 232 | 4
	af = b + 240
	o0 = 0
	gP = o0
	o1 = o0
kp:
	HT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = *(*int32)(unsafe.Add(a, uint32(HT+gP)))
	o2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < o2 {
		goto kq
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = o2 + 1
kq:
	Fn642(m, b+232, U)
	a = m.M
	HU = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if HU == 1 {
		YX = *(*int64)(unsafe.Add(a, uint32(af)+24))
		*(*int64)(unsafe.Add(a, uint32(b)+440)) = YX
		YY = *(*int64)(unsafe.Add(a, uint32(af)+16))
		*(*int64)(unsafe.Add(a, uint32(b)+432)) = YY
		YZ = *(*int64)(unsafe.Add(a, uint32(af)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+424)) = YZ
		Y0 = *(*int64)(unsafe.Add(a, uint32(af)))
		*(*int64)(unsafe.Add(a, uint32(b)+416)) = Y0
		Fn620(m, b+376, b+416)
		a = m.M
		Y1 = *(*int64)(unsafe.Add(a, uint32(b)+376))
		HV = *(*int32)(unsafe.Add(a, uint32(b)+384))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = HV
		*(*int64)(unsafe.Add(a, uint32(l0))) = Y1
		goto p
	}
	HW = *(*int32)(unsafe.Add(a, uint32(b)+240))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = HW
	HX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	HY = *(*int32)(unsafe.Add(a, uint32(c+28)))
	Fn542(m, b+232, HX, HY, b+196, l4)
	a = m.M
	HZ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if HZ != 1 {
		goto kr
	}
	Y2 = *(*int64)(unsafe.Add(a, uint32(af)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Y2
	Y3 = *(*int64)(unsafe.Add(a, uint32(af)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Y3
	Y4 = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Y4
	Y5 = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Y5
	Fn620(m, b+376, b+416)
	a = m.M
	Y6 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	H0 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H0
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y6
ks:
	gX = *(*int32)(unsafe.Add(a, uint32(b)+184))
	o7 = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < o7 {
		goto bE
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = o8
	if o8 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
bE:
	o9 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < o9 {
		goto p
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = pa
	if pa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	goto p
bF:
	gY = *(*int32)(unsafe.Add(a, uint32(b)+184))
	pb = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < pb {
		goto bG
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = pc
	if pc != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
bG:
	pd = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < pd {
		goto bH
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = pe
	if pe != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bH:
	pf = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < pf {
		goto bI
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = pg
	if pg != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bI:
	ph = o1 + 1
	pi = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(gO) < uint32(pi) {
		goto kt
	}
	pj = pi
ku:
	if uint32(pj) <= uint32(ph) {
		goto d4
	}
	gP = gP + 4
	o1 = ph
	goto kp
kv:
	IA = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if IA < 1 {
		goto kw
	}
	IB = *(*int32)(unsafe.Add(a, uint32(b)+204))
	m.Env.Free(m, IB)
	a = m.M
kw:
	Fn363(m, b+376)
	a = m.M
	goto bF
kr:
	H1 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if H1 != 1 {
		goto bF
	}
	H2 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Y7 = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	H3 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = H3
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = H2
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Y7
	H4 = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = H4 + 43
	Fn543(m, b+232, HR+8, b+196, l4)
	a = m.M
	H5 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if H5 != 1 {
		goto kx
	}
	Y8 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Y8
	Y9 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Y9
	Za = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Za
	Zb = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Zb
	Fn620(m, b+64, b+416)
	a = m.M
	o3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = o3
	yr = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = yr
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o3
	*(*int64)(unsafe.Add(a, uint32(l0))) = yr
bJ:
	Fn363(m, b+376)
	a = m.M
	goto ks
kx:
	Zc = *(*int64)(unsafe.Add(a, uint32(oZ)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Zc
	H6 = *(*int32)(unsafe.Add(a, uint32(oZ)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = H6
	H7 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if H7 != 1 {
		o4 = HS
		goto ky
	}
	H8 = m.G1
	H9 = int32(*(*uint8)(unsafe.Add(a, uint32(H8)+uint32(_consts[12]))))
	if H9 == 3 {
		goto kz
	}
	Fn402(m)
	a = m.M
kz:
	Ia = m.G1
	Ib = *(*int32)(unsafe.Add(a, uint32(Ia)+uint32(_consts[13])))
	o4 = Ib
ky:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = o4 + 8
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = b + 184
	gQ = b + 416
	dh = b + 48
	o5 = b + 200
	a0 = b + 232
	Ic = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	if Ic == 1 {
		goto kA
	}
	Id = *(*int32)(unsafe.Add(a, uint32(o5)+8))
	Ie = *(*int32)(unsafe.Add(a, uint32(o5)+4))
	t = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	If = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+1)))
	if If == 1 {
		goto kB
	}
	Ig = *(*int32)(unsafe.Add(a, uint32(t)))
	gR = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if Ig != gR {
		gT = gR
		goto kC
	}
	gS = 1
	Fn255(m, t, gR, gS, gS, gS)
	a = m.M
	Ih = *(*int32)(unsafe.Add(a, uint32(t)+8))
	gT = Ih
kC:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = gT + 1
	Ii = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Ij = 44
	*(*uint8)(unsafe.Add(a, uint32(Ii+gT))) = uint8(Ij)
kB:
	Ik = 2
	*(*uint8)(unsafe.Add(a, uint32(dh)+1)) = uint8(Ik)
	Fn644(m, gQ, t, Ie, Id)
	a = m.M
	Il = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if Il != -1 {
		goto kD
	}
	Im = *(*int32)(unsafe.Add(a, uint32(t)))
	gU = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if Im != gU {
		gW = gU
		goto kE
	}
	gV = 1
	Fn255(m, t, gU, gV, gV, gV)
	a = m.M
	In = *(*int32)(unsafe.Add(a, uint32(t)+8))
	gW = In
kE:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = gW + 1
	Io = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Ip = 58
	*(*uint8)(unsafe.Add(a, uint32(Io+gW))) = uint8(Ip)
	Iq = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if Iq != 0 {
		goto kF
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = -1
	Ir = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	Is = *(*int32)(unsafe.Add(a, uint32(a0)))
	It = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	Fn615(m, gQ, Ir, Is, t, It)
	a = m.M
	Iu = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = Iu + 1
kD:
	Iw = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if Iw == -1 {
		goto kv
	}
	Ix = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Ix
	Zd = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Zd
	Iy = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if Iy < 1 {
		goto bJ
	}
	Iz = *(*int32)(unsafe.Add(a, uint32(b)+204))
	m.Env.Free(m, Iz)
	a = m.M
	goto bJ
kF:
	Iv = m.G1
	Fn765(m, Iv+494096)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kA:
	o6 = m.G1
	Fn296(m, o6+211140, 40, o6+494208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kt:
	pj = gO
	goto ku
ga:
	di = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if di == 0 {
		goto kG
	}
	dj = b + 232
	IE = *(*int32)(unsafe.Add(a, uint32(di)))
	IF = *(*int32)(unsafe.Add(a, uint32(IE)+8))
	IG = *(*int32)(unsafe.Add(a, uint32(l3)))
	gZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if IG != gZ {
		g1 = gZ
		goto kH
	}
	g0 = 1
	Fn255(m, l3, gZ, g0, g0, g0)
	a = m.M
	IH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	g1 = IH
kH:
	pk = 1
	dk = g1 + pk
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = dk
	pl = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	II = 123
	*(*uint8)(unsafe.Add(a, uint32(pl+g1))) = uint8(II)
	if IF != 0 {
		pn = pk
		goto kI
	}
	IJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if IJ != dk {
		g3 = dk
		pm = pl
		goto kJ
	}
	g2 = 1
	Fn255(m, l3, dk, g2, g2, g2)
	a = m.M
	IK = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	IL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	g3 = IL
	pm = IK
kJ:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = g3 + 1
	IM = 125
	*(*uint8)(unsafe.Add(a, uint32(pm+g3))) = uint8(IM)
	pn = 0
kI:
	*(*int32)(unsafe.Add(a, uint32(dj)+8)) = l3
	*(*uint8)(unsafe.Add(a, uint32(dj)+5)) = uint8(pn)
	IN = 0
	*(*uint8)(unsafe.Add(a, uint32(dj)+4)) = uint8(IN)
	*(*int32)(unsafe.Add(a, uint32(dj))) = -1
	ys = *(*int64)(unsafe.Add(a, uint32(b)+236))
	po = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if po != -1 {
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ys
		*(*int32)(unsafe.Add(a, uint32(l0))) = po
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ys
	IX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	IY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g5 = *(*int32)(unsafe.Add(a, uint32(di)))
	pt = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < pt {
		cp = g5
		goto kK
	}
	*(*int32)(unsafe.Add(a, uint32(g5))) = pt + 1
	IZ = *(*int32)(unsafe.Add(a, uint32(di)))
	cp = IZ
kK:
	g6 = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cp
	I0 = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	if g6 != I0 {
		goto bK
	}
	pu = b + 232 | 4
	dl = b + 240
	pv = cp
kL:
	I1 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I1 == -1 {
		goto f5
	}
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = g7
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = g7
	I2 = m.Env.PyDict_Next(m, pv, b+68, b+416, b+232)
	a = m.M
	if I2 == g7 {
		goto kM
	}
	I3 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I3 + -1
	V = *(*int32)(unsafe.Add(a, uint32(b)+416))
	pw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < pw {
		goto kN
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = pw + 1
kN:
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	px = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < px {
		goto kO
	}
	*(*int32)(unsafe.Add(a, uint32(g8))) = px + 1
kO:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = g8
	I4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	I5 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	Fn542(m, b+232, I4, I5, b+192, l4)
	a = m.M
	I6 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if I6 == 0 {
		goto kP
	}
	Zk = *(*int64)(unsafe.Add(a, uint32(dl)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Zk
	Zl = *(*int64)(unsafe.Add(a, uint32(dl)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Zl
	Zm = *(*int64)(unsafe.Add(a, uint32(dl)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Zm
	Zn = *(*int64)(unsafe.Add(a, uint32(dl)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Zn
	Fn620(m, b+376, b+416)
	a = m.M
	Zo = *(*int64)(unsafe.Add(a, uint32(b)+376))
	I7 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I7
	*(*int64)(unsafe.Add(a, uint32(l0))) = Zo
kQ:
	hl = *(*int32)(unsafe.Add(a, uint32(b)+196))
	pF = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < pF {
		goto bL
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(hl))) = pG
	if pG != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
bL:
	pH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < pH {
		goto bM
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = pI
	if pI != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bM:
	hm = *(*int32)(unsafe.Add(a, uint32(b)+64))
	pJ = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < pJ {
		goto a
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = pK
	if pK != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
	goto a
kG:
	g4 = b + 232
	IO = *(*int32)(unsafe.Add(a, uint32(c+8)))
	IP = *(*int32)(unsafe.Add(a, uint32(c+12)))
	pp = *(*int32)(unsafe.Add(a, uint32(l2)))
	IQ = m.G0
	a1 = IQ - 16
	m.G0 = a1
	IR = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	IS = m.G15
	if pp == IS {
		goto kR
	}
	IT = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if IT&255 != 0 {
		goto kS
	}
	if IR != 0 {
		goto kT
	}
	pq = 0
kU:
	Fn591(m, l4+144, pq, IO, IP, pp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g4))) = -1
bN:
	m.G0 = a1 + 16
	IV = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if IV == -1 {
		goto kV
	}
	IW = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = IW
	Zj = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Zj
	goto a
kR:
	*(*int32)(unsafe.Add(a, uint32(g4))) = -1
	goto bN
kS:
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = 40
	pr = m.G1
	*(*int32)(unsafe.Add(a, uint32(a1))) = pr + 54681
	IU = m.G2
	ps = 8
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = base.I64_extend_i32_u(IU+ps)<<32 | base.I64_extend_i32_u(a1)
	Fn214(m, g4, pr+3861, a1+ps)
	a = m.M
	goto bN
kT:
	pq = l4 + 212
	goto kU
kV:
	Fn621(m, l0, l2, l3, l4)
	a = m.M
	goto a
bK:
	pQ = m.G1
	JR = m.G0
	ag = JR - 32
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = pQ + 50068
	JS = 1
	*(*uint16)(unsafe.Add(a, uint32(ag)+28)) = uint16(JS)
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = pQ + 495428
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = ag + 12
	Fn2771(m, ag+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kW:
	goto bK
bO:
	hn = *(*int32)(unsafe.Add(a, uint32(b)+196))
	pL = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < pL {
		goto bP
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = pM
	if pM != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
bP:
	pN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < pN {
		goto bQ
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = pO
	if pO != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bQ:
	JP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	pP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	JQ = *(*int32)(unsafe.Add(a, uint32(pP)+8))
	if JP == JQ {
		pv = pP
		goto kL
	}
	goto kW
kX:
	JN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if JN < 1 {
		goto kY
	}
	JO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	m.Env.Free(m, JO)
	a = m.M
kY:
	Fn363(m, b+376)
	a = m.M
	goto bO
kP:
	Je = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if Je != 1 {
		goto bO
	}
	Jf = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Zq = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	Jg = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = Jg
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = Jf
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Zq
	Jh = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = Jh + 43
	Fn543(m, b+232, IX+8, b+192, l4)
	a = m.M
	Ji = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if Ji != 1 {
		goto kZ
	}
	Zr = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Zr
	Zs = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Zs
	Zt = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Zt
	Zu = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Zu
	Fn620(m, b+216, b+416)
	a = m.M
	pB = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = pB
	yt = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = yt
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = pB
	*(*int64)(unsafe.Add(a, uint32(l0))) = yt
bR:
	Fn363(m, b+376)
	a = m.M
	goto kQ
kM:
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	py = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < py {
		goto bS
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = pz
	if pz != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
bS:
	Zp = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Zp
	ha = b + 232
	I8 = int32(*(*uint8)(unsafe.Add(a, uint32(ha))))
	if I8 == 1 {
		goto k0
	}
	I9 = int32(*(*uint8)(unsafe.Add(a, uint32(ha)+1)))
	if I9 == 0 {
		goto k1
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ha)+4))
	Ja = *(*int32)(unsafe.Add(a, uint32(bE)))
	hb = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	if Ja != hb {
		hd = hb
		goto k2
	}
	hc = 1
	Fn255(m, bE, hb, hc, hc, hc)
	a = m.M
	Jb = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	hd = Jb
k2:
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = hd + 1
	Jc = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	Jd = 125
	*(*uint8)(unsafe.Add(a, uint32(Jc+hd))) = uint8(Jd)
k1:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
k0:
	pA = m.G1
	Fn296(m, pA+211140, 40, pA+517260)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kZ:
	Zv = *(*int64)(unsafe.Add(a, uint32(pu)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Zv
	Jj = *(*int32)(unsafe.Add(a, uint32(pu)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Jj
	Jk = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if Jk != 1 {
		pC = IY
		goto k3
	}
	Jl = m.G1
	Jm = int32(*(*uint8)(unsafe.Add(a, uint32(Jl)+uint32(_consts[12]))))
	if Jm == 3 {
		goto k4
	}
	Fn402(m)
	a = m.M
k4:
	Jn = m.G1
	Jo = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[13])))
	pC = Jo
k3:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = pC + 8
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = b + 196
	he = b + 416
	dm = b + 184
	pD = b + 48
	a2 = b + 232
	Jp = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	if Jp == 1 {
		goto k5
	}
	Jq = *(*int32)(unsafe.Add(a, uint32(pD)+8))
	Jr = *(*int32)(unsafe.Add(a, uint32(pD)+4))
	u = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	Js = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+1)))
	if Js == 1 {
		goto k6
	}
	Jt = *(*int32)(unsafe.Add(a, uint32(u)))
	hf = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if Jt != hf {
		hh = hf
		goto k7
	}
	hg = 1
	Fn255(m, u, hf, hg, hg, hg)
	a = m.M
	Ju = *(*int32)(unsafe.Add(a, uint32(u)+8))
	hh = Ju
k7:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = hh + 1
	Jv = *(*int32)(unsafe.Add(a, uint32(u)+4))
	Jw = 44
	*(*uint8)(unsafe.Add(a, uint32(Jv+hh))) = uint8(Jw)
k6:
	Jx = 2
	*(*uint8)(unsafe.Add(a, uint32(dm)+1)) = uint8(Jx)
	Fn644(m, he, u, Jr, Jq)
	a = m.M
	Jy = *(*int32)(unsafe.Add(a, uint32(he)))
	if Jy != -1 {
		goto k8
	}
	Jz = *(*int32)(unsafe.Add(a, uint32(u)))
	hi = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if Jz != hi {
		hk = hi
		goto k9
	}
	hj = 1
	Fn255(m, u, hi, hj, hj, hj)
	a = m.M
	JA = *(*int32)(unsafe.Add(a, uint32(u)+8))
	hk = JA
k9:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = hk + 1
	JB = *(*int32)(unsafe.Add(a, uint32(u)+4))
	JC = 58
	*(*uint8)(unsafe.Add(a, uint32(JB+hk))) = uint8(JC)
	JD = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if JD != 0 {
		goto la
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = -1
	JE = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	JF = *(*int32)(unsafe.Add(a, uint32(a2)))
	JG = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	Fn615(m, he, JE, JF, u, JG)
	a = m.M
	JH = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = JH + 1
k8:
	JJ = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if JJ == -1 {
		goto kX
	}
	JK = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = JK
	Zw = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Zw
	JL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if JL < 1 {
		goto bR
	}
	JM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	m.Env.Free(m, JM)
	a = m.M
	goto bR
la:
	JI = m.G1
	Fn765(m, JI+494096)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k5:
	pE = m.G1
	Fn296(m, pE+211140, 40, pE+494208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lb:
	KK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	KL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+448))
	hs = *(*int32)(unsafe.Add(a, uint32(b)+444))
	KM = *(*int32)(unsafe.Add(a, uint32(b)+440))
	KN = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	KO = m.G15
	if cr == KO {
		goto K
	}
	KP = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if KP != 0 {
		goto lc
	}
	if KN != 0 {
		goto ld
	}
	qn = 0
le:
	Fn591(m, l4+144, qn, KL, KK, cr)
	a = m.M
	goto K
bT:
	KD = int32(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	KE = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+192)))
	Fn583(m, b+232, KD, cs, qh, KE)
	a = m.M
	KF = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if KF == 0 {
		goto lf
	}
	Z8 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Z8
	Z9 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Z9
	aaa = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aaa
	aab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aab
	Fn623(m, b+64, b+376)
	a = m.M
	goto b
bU:
	Z0 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Z0
	Z1 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Z1
	Z2 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Z2
	Z3 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Z3
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = 1
	ah = b + 424
	Kw = m.G4
	bG = *(*int32)(unsafe.Add(a, uint32(Kw)))
	p9 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < p9 {
		goto lg
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = p9 + 1
lg:
	Kx = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+28)))
	if Kx == 3 {
		goto lh
	}
	Ky = Fn612(m, ah)
	a = m.M
	qa = Ky
li:
	KB = *(*int32)(unsafe.Add(a, uint32(qa)))
	bH = *(*int32)(unsafe.Add(a, uint32(KB)+4))
	qb = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < qb {
		goto lj
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = qb + 1
lj:
	KC = m.Env.PyErr_GivenExceptionMatches(m, bH, bG)
	a = m.M
	qd = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < qd {
		goto bV
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = qe
	if qe != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bV:
	qf = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < qf {
		goto bW
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = qg
	if qg != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bW:
	if KC != 0 {
		goto lb
	}
	Z4 = *(*int64)(unsafe.Add(a, uint32(ah)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Z4
	Z5 = *(*int64)(unsafe.Add(a, uint32(ah)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Z5
	Z6 = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Z6
	Z7 = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Z7
	Fn623(m, b+64, b+232)
	a = m.M
	goto b
lk:
	Fn189(m, b+376)
	a = m.M
	goto bU
f9:
	Kj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+417)))
	if Kj != 0 {
		goto ll
	}
	Kk = m.G15
	if ho == Kk {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 40
	pZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = pZ + 54681
	Kl = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = base.I64_extend_i32_u(Kl+8)<<32 | base.I64_extend_i32_u(b+216)
	Fn214(m, b+232, pZ+3861, b+376)
	a = m.M
	Km = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if Km == -1 {
		goto bX
	}
	Kn = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Kn
	ZS = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ZS
	goto b
f8:
	hq = m.G1
	ZM = *(*int64)(unsafe.Add(a, uint32(hq)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = ZM
	Kf = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = b + 463
	if Kf != 2 {
		goto lm
	}
	pX = hq + 501404
ln:
	cr = *(*int32)(unsafe.Add(a, uint32(l2)))
	Ki = *(*int32)(unsafe.Add(a, uint32(pX)))
	pY = m.Env.PyObject_GetAttr(m, cr, Ki)
	a = m.M
	if pY != 0 {
		cs = cr
		qh = pY
		goto bT
	}
	Fn286(m, b+232)
	a = m.M
	ZN = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if ZN != 1 {
		goto lk
	}
	ZO = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ZO
	ZP = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ZP
	ZQ = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ZQ
	ZR = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ZR
	goto bU
f7:
	JW = *(*int32)(unsafe.Add(a, uint32(c+16)))
	dn = *(*int32)(unsafe.Add(a, uint32(l2)))
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	Fn581(m, b+416, JW, dn, pS)
	a = m.M
	JX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+416)))
	if JX == 1 {
		ZB = *(*int64)(unsafe.Add(a, uint32(b)+448))
		*(*int64)(unsafe.Add(a, uint32(b)+256)) = ZB
		ZC = *(*int64)(unsafe.Add(a, uint32(b)+440))
		*(*int64)(unsafe.Add(a, uint32(b)+248)) = ZC
		ZD = *(*int64)(unsafe.Add(a, uint32(b)+432))
		*(*int64)(unsafe.Add(a, uint32(b)+240)) = ZD
		ZE = *(*int64)(unsafe.Add(a, uint32(b)+424))
		*(*int64)(unsafe.Add(a, uint32(b)+232)) = ZE
		Fn623(m, b+64, b+232)
		a = m.M
		goto b
	}
	JY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+417)))
	if JY != 0 {
		goto lo
	}
	JZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J1 = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	J2 = m.G15
	if dn == J2 {
		goto F
	}
	if pS&255 != 0 {
		goto lp
	}
	if J1 != 0 {
		goto lq
	}
	pT = 0
lr:
	Fn591(m, l4+144, pT, J0, JZ, dn)
	a = m.M
	goto F
lo:
	hp = m.G1
	ZG = *(*int64)(unsafe.Add(a, uint32(hp)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = ZG
	J6 = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = b + 463
	if J6 != 2 {
		goto ls
	}
	do = hp + 503068
lt:
	dp = *(*int32)(unsafe.Add(a, uint32(l2)))
	J9 = *(*int32)(unsafe.Add(a, uint32(do)))
	cq = m.Env.PyObject_GetAttr(m, dp, J9)
	a = m.M
	if cq != 0 {
		goto lu
	}
	Fn286(m, b+232)
	a = m.M
	ZH = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if ZH != 1 {
		goto lv
	}
	ZI = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ZI
	ZJ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ZJ
	ZK = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ZK
	ZL = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ZL
lw:
	Fn623(m, b+64, b+376)
	a = m.M
	goto b
lp:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 40
	pU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = pU + 54681
	J3 = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = base.I64_extend_i32_u(J3+8)<<32 | base.I64_extend_i32_u(b+216)
	Fn214(m, b+232, pU+3861, b+376)
	a = m.M
	J4 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if J4 == -1 {
		goto F
	}
	J5 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J5
	ZF = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ZF
	goto b
lq:
	pT = l4 + 212
	goto lr
ls:
	J7 = m.G1
	J8 = Fn272(m, J7+503064, b+232)
	a = m.M
	do = J8
	goto lt
lu:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cq
	Ka = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if Ka == 0 {
		goto au
	}
	pV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Kb = int32(*(*uint8)(unsafe.Add(a, uint32(pV)+8)))
	if 1 < uint32(Kb) {
		goto lx
	}
	Kc = int32(*(*uint8)(unsafe.Add(a, uint32(pV)+48)))
	if Kc != 0 {
		goto au
	}
lx:
	pW = m.G1
	Kd = int32(*(*uint8)(unsafe.Add(a, uint32(pW)+uint32(_consts[12]))))
	if Kd == 3 {
		jx = pW + 604512
		goto G
	}
	Ke = m.G1
	Fn402(m)
	a = m.M
	jx = Ke + 604512
	goto G
lv:
	Fn189(m, b+376)
	a = m.M
	goto lw
lm:
	Kg = m.G1
	Kh = Fn272(m, Kg+501400, b+232)
	a = m.M
	pX = Kh
	goto ln
ll:
	hr = m.G1
	ZU = *(*int64)(unsafe.Add(a, uint32(hr)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = ZU
	Ks = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = b + 463
	if Ks != 2 {
		goto ly
	}
	p6 = hr + 501420
lz:
	p7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Kv = *(*int32)(unsafe.Add(a, uint32(p6)))
	p8 = m.Env.PyObject_GetAttr(m, p7, Kv)
	a = m.M
	if p8 != 0 {
		cs = p7
		qh = p8
		goto bT
	}
	Fn286(m, b+232)
	a = m.M
	ZV = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if ZV != 1 {
		goto lA
	}
	ZW = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ZW
	ZX = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ZX
	ZY = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ZY
	ZZ = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ZZ
lB:
	Fn623(m, b+64, b+376)
	a = m.M
	goto b
bX:
	p0 = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	bF = *(*int32)(unsafe.Add(a, uint32(ho)+4))
	p1 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < p1 {
		goto lC
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = p1 + 1
lC:
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = bF
	Ko = Fn314(m, p0, l2, b+376)
	a = m.M
	p2 = Ko & 255
	if p2 != 39 {
		p3 = p2
		goto lD
	}
	Kp = Fn315(m, p0, l2)
	a = m.M
	p3 = Kp & 255
lD:
	p4 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < p4 {
		goto bY
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = p5
	if p5 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bY:
	Fn632(m, b+232, p3, l2, l3, l4)
	a = m.M
	Kq = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if Kq != -1 {
		Kr = *(*int32)(unsafe.Add(a, uint32(b)+240))
		*(*int32)(unsafe.Add(a, uint32(b)+72)) = Kr
		ZT = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = ZT
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	goto b
ly:
	Kt = m.G1
	Ku = Fn272(m, Kt+501416, b+232)
	a = m.M
	p6 = Ku
	goto lz
lA:
	Fn189(m, b+376)
	a = m.M
	goto lB
bZ:
	qc = m.G1
	Fn296(m, qc+211140, 40, qc+525740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lh:
	Kz = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	if Kz != 1 {
		goto bZ
	}
	KA = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	if KA != 0 {
		goto bZ
	}
	qa = b + 448
	goto li
lf:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dq
	qi = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < qi {
		goto lE
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = qi + 1
lE:
	KG = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = cs
	KH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn615(m, b+232, KH+8, b+216, l3, l4)
	a = m.M
	KI = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if KI == -1 {
		goto lF
	}
	KJ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = KJ
	aac = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aac
lG:
	dr = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = KG
	if dr == 0 {
		goto P
	}
	qj = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < qj {
		goto P
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = qk
	if qk != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
P:
	ql = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < ql {
		goto b
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = qm
	if qm != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
	goto b
lF:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	goto lG
lc:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 40
	qo = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = qo + 54681
	KQ = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = base.I64_extend_i32_u(KQ+8)<<32 | base.I64_extend_i32_u(b+216)
	Fn214(m, b+232, qo+3861, b+376)
	a = m.M
	KR = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if KR == -1 {
		goto K
	}
	KS = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = KS
	aad = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aad
	goto J
ld:
	qn = l4 + 212
	goto le
f6:
	KW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+417)))
	if KW != 0 {
		goto lH
	}
	KX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	KY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	KZ = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	K0 = m.G15
	if W == K0 {
		goto L
	}
	K1 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if K1 != 0 {
		goto lI
	}
	if KZ != 0 {
		goto lJ
	}
	qp = 0
lK:
	Fn591(m, l4+144, qp, KY, KX, W)
	a = m.M
	goto L
lH:
	qr = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < qr {
		goto lL
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = qr + 1
lL:
	qs = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = W
	l = *(*int32)(unsafe.Add(a, uint32(c)+32))
	K5 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if K5 != 2 {
		goto ep
	}
	qt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K7 = *(*int32)(unsafe.Add(a, uint32(l3)))
	ht = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K7 != ht {
		hx = ht
		goto b0
	}
	ds = 1
	K8 = m.G0
	a3 = K8 - 16
	m.G0 = a3
	hu = ds + ht
	if uint32(ds) <= uint32(hu) {
		goto lM
	}
	qu = 0
	Fn257(m, qu, qu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 40
	qq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qq + 54681
	K2 = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = base.I64_extend_i32_u(K2+8)<<32 | base.I64_extend_i32_u(b+64)
	Fn214(m, b+232, qq+3861, b+376)
	a = m.M
	K3 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if K3 == -1 {
		goto L
	}
	K4 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K4
	aai = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aai
	goto d
lJ:
	qp = l4 + 212
	goto lK
b0:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = hx + 1
	Lf = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Lg = 123
	*(*uint8)(unsafe.Add(a, uint32(Lf+hx))) = uint8(Lg)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = base.I64_extend_i32_u(l3)<<32 | 256
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 7
	hy = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hy + 55071
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = hy + 55058
	Lh = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = b + 216
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = b + 463
	if Lh != 2 {
		goto lN
	}
	Li = m.G1
	dt = Li + 604408
lO:
	Lm = *(*int32)(unsafe.Add(a, uint32(l)+88))
	if Lm == 0 {
		goto b1
	}
	Ln = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if Ln&1 != 0 {
		goto b1
	}
	hz = l + 88
b2:
	qz = l + 16
	if qt != 0 {
		goto lP
	}
	jr = 0
	goto ax
lQ:
	Le = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	hx = Le
	goto b0
lM:
	qv = *(*int32)(unsafe.Add(a, uint32(l3)))
	K9 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	qw = 8
	qx = qv << 1
	if uint32(hu) < uint32(qx) {
		goto lR
	}
	hv = hu
lS:
	if uint32(hv) < uint32(qw) {
		goto lT
	}
	hw = hv
lU:
	Fn259(m, a3+4, qv, K9, hw, ds, ds)
	a = m.M
	La = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if La != 1 {
		goto lV
	}
	Lb = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	Lc = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	Fn257(m, Lb, Lc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lR:
	hv = qx
	goto lS
lT:
	hw = qw
	goto lU
lV:
	Ld = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = hw
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = Ld
	m.G0 = a3 + 16
	goto lQ
lN:
	Lj = m.G1
	Fn450(m, b+232, Lj+604404, b+376)
	a = m.M
	Lk = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if Lk != 0 {
		goto eo
	}
	Ll = *(*int32)(unsafe.Add(a, uint32(b)+236))
	dt = Ll
	goto lO
b1:
	qy = m.G1
	Lo = int32(*(*uint8)(unsafe.Add(a, uint32(qy)+uint32(_consts[12]))))
	if Lo == 3 {
		hz = qy + 604512
		goto b2
	}
	Lp = m.G1
	Fn402(m)
	a = m.M
	hz = Lp + 604512
	goto b2
lP:
	ai = b + 376 | 4
	qA = l + 76
	qB = 0
	X = qB
	hA = K6
	qC = qt << 2
	a4 = qB
lW:
	h = *(*int32)(unsafe.Add(a, uint32(hA)))
	y = m.Env.PyObject_GetAttr(m, W, h)
	a = m.M
	if y != 0 {
		goto lX
	}
	Fn286(m, b+232)
	a = m.M
	aaj = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if aaj != 1 {
		goto lY
	}
	aak = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aak
	aal = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aal
	aam = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aam
	aan = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aan
lZ:
	yu = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = yu
	yv = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = yv
	yw = *(*int64)(unsafe.Add(a, uint32(ai)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = yw
	qG = *(*int32)(unsafe.Add(a, uint32(ai)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = qG
	Lw = *(*int32)(unsafe.Add(a, uint32(b)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = qG
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = yw
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = yv
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = yu
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = Lw
	Fn623(m, b+48, b+232)
	a = m.M
	goto e
k:
	rC = qC + -4
	if rC == 0 {
		jr = bK
		goto ax
	}
	X = cu
	hA = hA + 4
	qC = rC
	a4 = bK
	goto lW
b3:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	cu = rA
	bK = rB
	goto k
f:
	MF = m.G1
	MG = *(*int32)(unsafe.Add(a, uint32(MF)+uint32(_consts[0])))
	if 0 < MG {
		goto l0
	}
	Fn224(m, A)
	a = m.M
Q:
	rw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < rw {
		goto b4
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = rx
	if rx != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
b4:
	ry = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ry {
		cu = H
		bK = I
		goto k
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = rz
	if rz != 0 {
		cu = H
		bK = I
		goto k
	}
	rA = H
	rB = I
	goto b3
l1:
	rt = m.G1
	Fn217(m, rt+211140, 81, rt+494208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l2:
	MB = m.G1
	MC = m.G0
	rs = 32
	aj = MC - rs
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = qK
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = dv
	MD = m.G2
	yx = base.I64_extend_i32_u(MD+rs) << 32
	*(*int64)(unsafe.Add(a, uint32(aj)+24)) = yx | base.I64_extend_i32_u(aj+8)
	*(*int64)(unsafe.Add(a, uint32(aj)+16)) = yx | base.I64_extend_i32_u(aj+12)
	ME = m.G1
	Fn217(m, ME+1375, aj+16, MB+494352)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l3:
	a5 = qL + 1
	a6 = a4 + LE
	qW = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if qW == 0 {
		goto l4
	}
	LX = *(*int32)(unsafe.Add(a, uint32(b)+244))
	LY = *(*int32)(unsafe.Add(a, uint32(b)+240))
	qX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741824 <= qX {
		goto l5
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = qX + 1
l5:
	qY = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	*(*int32)(unsafe.Add(a, uint32(l4)+212)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = qY
	qZ = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = qZ + 53
	aaB = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = LX
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = LY
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = qZ + 43
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aaB
	LZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+184)))
	if LZ == 1 {
		goto l1
	}
	L0 = *(*int32)(unsafe.Add(a, uint32(qW)))
	L7 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if L7 != 0 {
		goto l6
	}
	q0 = 20
l7:
	Ma = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+32)))
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+199)))
	if q1 == 2 {
		goto l8
	}
	q2 = q1
l9:
	if q2&1 != 0 {
		goto ma
	}
	q3 = 20
mb:
	q4 = bJ + q3
	Mb = *(*int32)(unsafe.Add(a, uint32(q4)+8))
	Mc = *(*int32)(unsafe.Add(a, uint32(q4)+4))
	f = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Md = int32(*(*uint8)(unsafe.Add(a, uint32(b)+185)))
	if Md == 1 {
		goto b5
	}
	Me = *(*int32)(unsafe.Add(a, uint32(f)))
	hE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if Me != hE {
		hI = hE
		goto b6
	}
	dx = 1
	Mf = m.G0
	a7 = Mf - 16
	m.G0 = a7
	hF = dx + hE
	if uint32(dx) <= uint32(hF) {
		goto mc
	}
	q5 = 0
	Fn257(m, q5, q5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
md:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = hC
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = hB
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = z
	LJ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+108)))
	if LJ == 2 {
		goto me
	}
	LK = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if LK != 1 {
		A = z
		H = X
		I = a4
		goto f
	}
	LL = *(*int32)(unsafe.Add(a, uint32(l2)))
	LM = m.G0
	i = LM - 64
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b + 200
	LN = m.G2
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(LN+45)<<32 | base.I64_extend_i32_u(i+12)
	LO = m.G1
	Fn214(m, i+52, LO+29878, i+16)
	a = m.M
	LP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(LP)))
	qO = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < qO {
		qP = hD
		goto mf
	}
	*(*int32)(unsafe.Add(a, uint32(hD))) = qO + 1
	LQ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	LR = *(*int32)(unsafe.Add(a, uint32(LQ)))
	qP = LR
mf:
	LS = *(*int32)(unsafe.Add(a, uint32(LL+4)))
	Fn772(m, i+32, LS)
	a = m.M
	qQ = 0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = qQ
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = qQ
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = qP
	aaz = *(*int64)(unsafe.Add(a, uint32(i)+52))
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = aaz
	LT = *(*int32)(unsafe.Add(a, uint32(i)+60))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = LT
	qR = i + 16
	Fn545(m, b+232, qR)
	a = m.M
	Fn418(m, qR)
	a = m.M
	m.G0 = i + 64
	Fn623(m, b+48, b+232)
	a = m.M
	bn = z
	goto q
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = qM
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = qN
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = n
	LE = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+33)))
	LF = *(*int32)(unsafe.Add(a, uint32(l)+16))
	LG = *(*int32)(unsafe.Add(a, uint32(l+20)))
	LH = *(*int32)(unsafe.Add(a, uint32(dt)))
	Fn571(m, b+232, LF, LG, b+192, y, bJ, l4, LH)
	a = m.M
	LI = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if LI == 0 {
		goto l3
	}
	aav = *(*int64)(unsafe.Add(a, uint32(b)+240))
	aaw = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aaw
	aax = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aax
	aay = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aay
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aav
	Fn623(m, b+48, b+376)
	a = m.M
	bn = n
	goto q
b8:
	Lx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Ly = int32(*(*uint8)(unsafe.Add(a, uint32(Lx)+87)))
	if Ly&16 != 0 {
		goto mg
	}
	Lz = m.G6
	qH = *(*int32)(unsafe.Add(a, uint32(Lz)))
	if 1073741823 < qH {
		goto mh
	}
	LA = m.G6
	*(*int32)(unsafe.Add(a, uint32(LA))) = qH + 1
mh:
	LB = m.G6
	Fn274(m, b+240, h, LB)
	a = m.M
mi:
	aar = *(*int64)(unsafe.Add(a, uint32(b)+240))
	aas = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aas
	aat = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aat
	aau = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aau
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aar
	Fn623(m, b+48, b+376)
	a = m.M
	goto j
lY:
	Fn189(m, b+376)
	a = m.M
	goto lZ
lX:
	qD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < qD {
		goto mj
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = qD + 1
mj:
	Lq = *(*int32)(unsafe.Add(a, uint32(ai)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Lq
	aao = *(*int64)(unsafe.Add(a, uint32(ai)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aao
	aap = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aap
	aaq = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aaq
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = y
	Lr = *(*int32)(unsafe.Add(a, uint32(l)+80))
	if uint32(Lr) <= uint32(X) {
		goto b8
	}
	Ls = *(*int32)(unsafe.Add(a, uint32(qA)))
	ct = Ls + X*36
	du = *(*int32)(unsafe.Add(a, uint32(ct)+20))
	if du != h {
		goto b8
	}
	qE = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741824 <= qE {
		qF = du
		goto mk
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = qE + 1
	Lt = *(*int32)(unsafe.Add(a, uint32(ct)+20))
	qF = Lt
mk:
	Lu = *(*int32)(unsafe.Add(a, uint32(ct)+28))
	Lv = *(*int32)(unsafe.Add(a, uint32(ct)+24))
	n = qF
	qL = X
	bJ = ct
	qM = Lu
	qN = Lv
	goto b7
ml:
	z = *(*int32)(unsafe.Add(a, uint32(b)+236))
	hB = *(*int32)(unsafe.Add(a, uint32(b)+240))
	hC = *(*int32)(unsafe.Add(a, uint32(b)+244))
	qJ = Fn570(m, l+24, hB, hC)
	a = m.M
	if qJ == 0 {
		goto md
	}
	dv = *(*int32)(unsafe.Add(a, uint32(qJ)))
	qK = *(*int32)(unsafe.Add(a, uint32(l)+80))
	if uint32(qK) <= uint32(dv) {
		goto l2
	}
	LD = *(*int32)(unsafe.Add(a, uint32(qA)))
	n = z
	qL = dv
	bJ = LD + dv*36
	qM = hC
	qN = hB
	goto b7
mg:
	qI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < qI {
		goto mm
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = qI + 1
mm:
	Fn569(m, b+232, h)
	a = m.M
	LC = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if LC == 0 {
		goto ml
	}
	goto mi
me:
	qS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741824 <= qS {
		goto mn
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = qS + 1
mn:
	qT = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	*(*int32)(unsafe.Add(a, uint32(l4)+212)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = qT
	LU = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = LU + 53
	Fn643(m, b+232, qz, b+200, b+196, l4, dt, hz, b+184)
	a = m.M
	LV = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if LV != -1 {
		LW = *(*int32)(unsafe.Add(a, uint32(b)+240))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = LW
		aaA = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = aaA
		Fn575(m, b+376)
		a = m.M
		bn = z
		goto q
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	*(*int32)(unsafe.Add(a, uint32(l4)+212)) = qT
	if dw == 0 {
		A = z
		H = X
		I = a4
		goto f
	}
	qU = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < qU {
		A = z
		H = X
		I = a4
		goto f
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = qV
	if qV != 0 {
		A = z
		H = X
		I = a4
		goto f
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
	A = z
	H = X
	I = a4
	goto f
mo:
	dz = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	dA = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	aaD = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l4)+160)) = aaD
	if dA == 0 {
		goto R
	}
	rm = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < rm {
		goto R
	}
	rn = rm + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = rn
	if rn != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
R:
	if dz == 0 {
		goto S
	}
	ro = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < ro {
		goto S
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = rp
	if rp != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
S:
	dB = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	*(*int32)(unsafe.Add(a, uint32(l4)+212)) = qY
	if dB == 0 {
		A = n
		H = a5
		I = a6
		goto f
	}
	rq = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < rq {
		A = n
		H = a5
		I = a6
		goto f
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = rr
	if rr != 0 {
		A = n
		H = a5
		I = a6
		goto f
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
	A = n
	H = a5
	I = a6
	goto f
l4:
	Mz = m.G1
	MA = *(*int32)(unsafe.Add(a, uint32(Mz)+uint32(_consts[0])))
	if 0 < MA {
		goto mp
	}
	Fn224(m, n)
	a = m.M
T:
	ri = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ri {
		goto b9
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = rj
	if rj != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
b9:
	rk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < rk {
		cu = a5
		bK = a6
		goto k
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = rl
	if rl == 0 {
		rA = a5
		rB = a6
		goto b3
	}
	cu = a5
	bK = a6
	goto k
l6:
	q0 = 0
	goto l7
l8:
	q2 = Ma
	goto l9
ma:
	q3 = q0
	goto mb
b5:
	Mo = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+185)) = uint8(Mo)
	Fn644(m, b+376, f, Mc, Mb)
	a = m.M
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if q9 != -1 {
		rf = q9
		goto ca
	}
	Mp = *(*int32)(unsafe.Add(a, uint32(f)))
	hJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if Mp != hJ {
		hN = hJ
		goto cb
	}
	dy = 1
	Mq = m.G0
	a8 = Mq - 16
	m.G0 = a8
	hK = dy + hJ
	if uint32(dy) <= uint32(hK) {
		goto mq
	}
	ra = 0
	Fn257(m, ra, ra)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = hI + 1
	Mm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Mn = 44
	*(*uint8)(unsafe.Add(a, uint32(Mm+hI))) = uint8(Mn)
	goto b5
mr:
	Ml = *(*int32)(unsafe.Add(a, uint32(f)+8))
	hI = Ml
	goto b6
mc:
	q6 = *(*int32)(unsafe.Add(a, uint32(f)))
	Mg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	q7 = 8
	q8 = q6 << 1
	if uint32(hF) < uint32(q8) {
		goto ms
	}
	hG = hF
mt:
	if uint32(hG) < uint32(q7) {
		goto mu
	}
	hH = hG
mv:
	Fn259(m, a7+4, q6, Mg, hH, dx, dx)
	a = m.M
	Mh = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if Mh != 1 {
		goto mw
	}
	Mi = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	Mj = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	Fn257(m, Mi, Mj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ms:
	hG = q8
	goto mt
mu:
	hH = q7
	goto mv
mw:
	Mk = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = hH
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Mk
	m.G0 = a7 + 16
	goto mr
ca:
	aaC = *(*int64)(unsafe.Add(a, uint32(b)+380))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aaC
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rf
	Fn363(m, b+232)
	a = m.M
	Fn575(m, b+216)
	a = m.M
	bn = n
	goto q
cb:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = hN + 1
	Mx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	My = 58
	*(*uint8)(unsafe.Add(a, uint32(Mx+hN))) = uint8(My)
	Fn615(m, b+376, L0+8, b+196, f, l4)
	a = m.M
	re = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if re == -1 {
		goto mo
	}
	rf = re
	goto ca
mx:
	Mw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	hN = Mw
	goto cb
mq:
	rb = *(*int32)(unsafe.Add(a, uint32(f)))
	Mr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	rc = 8
	rd = rb << 1
	if uint32(hK) < uint32(rd) {
		goto my
	}
	hL = hK
mz:
	if uint32(hL) < uint32(rc) {
		goto mA
	}
	hM = hL
mB:
	Fn259(m, a8+4, rb, Mr, hM, dy, dy)
	a = m.M
	Ms = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if Ms != 1 {
		goto mC
	}
	Mt = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	Mu = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	Fn257(m, Mt, Mu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
my:
	hL = rd
	goto mz
mA:
	hM = rc
	goto mB
mC:
	Mv = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = hM
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Mv
	m.G0 = a8 + 16
	goto mx
mp:
	rg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < rg {
		goto T
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = rh
	if rh != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto T
l0:
	ru = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ru {
		goto Q
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = rv
	if rv != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto Q
fQ:
	am = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if am == 0 {
		goto mD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = am
	dC = b + 232
	M2 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	M3 = *(*int32)(unsafe.Add(a, uint32(l3)))
	hS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if M3 != hS {
		hU = hS
		goto mE
	}
	hT = 1
	Fn255(m, l3, hS, hT, hT, hT)
	a = m.M
	M4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	hU = M4
mE:
	rM = 1
	dD = hU + rM
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = dD
	rN = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	M5 = 91
	*(*uint8)(unsafe.Add(a, uint32(rN+hU))) = uint8(M5)
	if M2 != 0 {
		rP = rM
		goto mF
	}
	M6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if M6 != dD {
		hW = dD
		rO = rN
		goto mG
	}
	hV = 1
	Fn255(m, l3, dD, hV, hV, hV)
	a = m.M
	M7 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	M8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	hW = M8
	rO = M7
mG:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = hW + 1
	M9 = 93
	*(*uint8)(unsafe.Add(a, uint32(rO+hW))) = uint8(M9)
	rP = 0
mF:
	*(*int32)(unsafe.Add(a, uint32(dC)+8)) = l3
	*(*uint8)(unsafe.Add(a, uint32(dC)+5)) = uint8(rP)
	Na = 0
	*(*uint8)(unsafe.Add(a, uint32(dC)+4)) = uint8(Na)
	*(*int32)(unsafe.Add(a, uint32(dC))) = -1
	yz = *(*int64)(unsafe.Add(a, uint32(b)+236))
	rQ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if rQ != -1 {
		h2 = rQ
		ko = yz
		goto cc
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = yz
	Fn649(m, b+232, c+4, b+216, l4, b+64)
	a = m.M
	Nb = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if Nb != 1 {
		goto mH
	}
	aaN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aaN
	aaO = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aaO
	aaP = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aaP
	aaQ = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aaQ
	Fn620(m, b+376, b+416)
	a = m.M
	aaR = *(*int64)(unsafe.Add(a, uint32(b)+380))
	Nc = *(*int32)(unsafe.Add(a, uint32(b)+376))
	h2 = Nc
	ko = aaR
cc:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ko
	*(*int32)(unsafe.Add(a, uint32(l0))) = h2
	rY = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < rY {
		goto a
	}
	rZ = rY + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = rZ
	if rZ != 0 {
		goto a
	}
mI:
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto a
mH:
	rU = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if rU == -1 {
		goto mJ
	}
	aaT = *(*int64)(unsafe.Add(a, uint32(b)+240))
	h2 = rU
	ko = aaT
	goto cc
mD:
	hX = b + 232
	Nd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Ne = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Nf = m.G0
	a9 = Nf - 16
	m.G0 = a9
	Ng = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Nh = m.G15
	if hR == Nh {
		goto mK
	}
	Ni = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Ni&255 != 0 {
		goto mL
	}
	if Ng != 0 {
		goto mM
	}
	rR = 0
mN:
	Fn591(m, l4+144, rR, Nd, Ne, hR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hX))) = -1
cd:
	m.G0 = a9 + 16
	Nk = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if Nk == -1 {
		goto mO
	}
	Nl = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Nl
	aaS = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aaS
	goto a
mK:
	*(*int32)(unsafe.Add(a, uint32(hX))) = -1
	goto cd
mL:
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = 40
	rS = m.G1
	*(*int32)(unsafe.Add(a, uint32(a9))) = rS + 54681
	Nj = m.G2
	rT = 8
	*(*int64)(unsafe.Add(a, uint32(a9)+8)) = base.I64_extend_i32_u(Nj+rT)<<32 | base.I64_extend_i32_u(a9)
	Fn214(m, hX, rS+3861, a9+rT)
	a = m.M
	goto cd
mM:
	rR = l4 + 212
	goto mN
mO:
	Fn621(m, l0, l2, l3, l4)
	a = m.M
	goto a
mJ:
	aaU = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aaU
	hY = b + 232
	Nm = int32(*(*uint8)(unsafe.Add(a, uint32(hY))))
	if Nm == 1 {
		goto mP
	}
	Nn = int32(*(*uint8)(unsafe.Add(a, uint32(hY)+1)))
	if Nn == 0 {
		goto mQ
	}
	bM = *(*int32)(unsafe.Add(a, uint32(hY)+4))
	No = *(*int32)(unsafe.Add(a, uint32(bM)))
	hZ = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	if No != hZ {
		h1 = hZ
		goto mR
	}
	h0 = 1
	Fn255(m, bM, hZ, h0, h0, h0)
	a = m.M
	Np = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	h1 = Np
mR:
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = h1 + 1
	Nq = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	Nr = 93
	*(*uint8)(unsafe.Add(a, uint32(Nq+h1))) = uint8(Nr)
mQ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	rW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < rW {
		goto a
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = rX
	if rX != 0 {
		goto a
	}
	goto mI
mP:
	rV = m.G1
	Fn296(m, rV+211140, 40, rV+515860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fO:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto fP
fM:
	NN = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = NN
	aaX = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aaX
	NO = m.G24
	sb = *(*int32)(unsafe.Add(a, uint32(NO)))
	if 1073741823 < sb {
		goto a
	}
	NP = m.G24
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(NP))) = sc
	if sc != 0 {
		goto a
	}
	NQ = m.G24
	m.Env.X_Py_Dealloc(m, NQ)
	a = m.M
	goto a
aJ:
	Fn390(m, b+416, dF)
	a = m.M
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+420))
	NK = *(*int32)(unsafe.Add(a, uint32(b)+424))
	Fn650(m, b+232, l3, h5, NK)
	a = m.M
	sa = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if sa == -1 {
		goto mS
	}
	aaW = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aaW
	*(*int32)(unsafe.Add(a, uint32(l0))) = sa
	NL = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if NL == 0 {
		goto a
	}
	m.Env.Free(m, h5)
	a = m.M
	goto a
fI:
	*(*int32)(unsafe.Add(a, uint32(h4))) = -1
	goto aK
fJ:
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = 40
	r6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(ba))) = r6 + 54681
	NF = m.G2
	r7 = 8
	*(*int64)(unsafe.Add(a, uint32(ba)+8)) = base.I64_extend_i32_u(NF+r7)<<32 | base.I64_extend_i32_u(ba)
	Fn214(m, h4, r6+3861, ba+r7)
	a = m.M
	goto aK
fK:
	r5 = l4 + 212
	goto fL
mS:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	NM = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if NM == 0 {
		goto a
	}
	m.Env.Free(m, h5)
	a = m.M
	goto a
U:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = kp
	*(*int32)(unsafe.Add(a, uint32(l0))) = ih
	goto a
fG:
	On = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = On
	aa5 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa5
	Oo = m.G16
	sq = *(*int32)(unsafe.Add(a, uint32(Oo)))
	if 1073741823 < sq {
		goto a
	}
	Op = m.G16
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(Op))) = sr
	if sr != 0 {
		goto a
	}
	Oq = m.G16
	m.Env.X_Py_Dealloc(m, Oq)
	a = m.M
	goto a
fA:
	dH = b + 232
	N6 = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	N7 = *(*int32)(unsafe.Add(a, uint32(l3)))
	h7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N7 != h7 {
		h9 = h7
		goto mT
	}
	h8 = 1
	Fn255(m, l3, h7, h8, h8, h8)
	a = m.M
	N8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	h9 = N8
mT:
	sj = 1
	dI = h9 + sj
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = dI
	sk = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	N9 = 91
	*(*uint8)(unsafe.Add(a, uint32(sk+h9))) = uint8(N9)
	if N6 != 0 {
		sm = sj
		goto mU
	}
	Oa = *(*int32)(unsafe.Add(a, uint32(l3)))
	if Oa != dI {
		ib = dI
		sl = sk
		goto mV
	}
	ia = 1
	Fn255(m, l3, dI, ia, ia, ia)
	a = m.M
	Ob = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Oc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ib = Oc
	sl = Ob
mV:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = ib + 1
	Od = 93
	*(*uint8)(unsafe.Add(a, uint32(sl+ib))) = uint8(Od)
	sm = 0
mU:
	*(*int32)(unsafe.Add(a, uint32(dH)+8)) = l3
	*(*uint8)(unsafe.Add(a, uint32(dH)+5)) = uint8(sm)
	Oe = 0
	*(*uint8)(unsafe.Add(a, uint32(dH)+4)) = uint8(Oe)
	*(*int32)(unsafe.Add(a, uint32(dH))) = -1
	yA = *(*int64)(unsafe.Add(a, uint32(b)+236))
	sn = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if sn != -1 {
		ih = sn
		kp = yA
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = yA
	Fn651(m, b+232, c+4, l2, l4, b+64)
	a = m.M
	Of = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if Of != 1 {
		goto mW
	}
	aaY = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aaY
	aaZ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aaZ
	aa0 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aa0
	aa1 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aa1
	Fn620(m, b+376, b+416)
	a = m.M
	aa2 = *(*int64)(unsafe.Add(a, uint32(b)+380))
	Og = *(*int32)(unsafe.Add(a, uint32(b)+376))
	ih = Og
	kp = aa2
	goto U
fC:
	*(*int32)(unsafe.Add(a, uint32(h6))) = -1
	goto aI
fD:
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = 40
	sf = m.G1
	*(*int32)(unsafe.Add(a, uint32(bb))) = sf + 54681
	N1 = m.G2
	sg = 8
	*(*int64)(unsafe.Add(a, uint32(bb)+8)) = base.I64_extend_i32_u(N1+sg)<<32 | base.I64_extend_i32_u(bb)
	Fn214(m, h6, sf+3861, bb+sg)
	a = m.M
	goto aI
fE:
	se = l4 + 212
	goto fF
mW:
	so = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if so != -1 {
		aa3 = *(*int64)(unsafe.Add(a, uint32(b)+240))
		ih = so
		kp = aa3
		goto U
	}
	aa4 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aa4
	ic = b + 232
	Oh = int32(*(*uint8)(unsafe.Add(a, uint32(ic))))
	if Oh == 1 {
		goto mX
	}
	Oi = int32(*(*uint8)(unsafe.Add(a, uint32(ic)+1)))
	if Oi == 0 {
		goto mY
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ic)+4))
	Oj = *(*int32)(unsafe.Add(a, uint32(bN)))
	id = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	if Oj != id {
		ig = id
		goto mZ
	}
	ie = 1
	Fn255(m, bN, id, ie, ie, ie)
	a = m.M
	Ok = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	ig = Ok
mZ:
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = ig + 1
	Ol = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	Om = 93
	*(*uint8)(unsafe.Add(a, uint32(Ol+ig))) = uint8(Om)
mY:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
mX:
	sp = m.G1
	Fn296(m, sp+211140, 40, sp+515860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	OD = m.G1
	OE = m.G1
	Fn296(m, OE+76155, 43, OD+494480)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m0:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fx:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fo:
	OB = m.G1
	OC = m.G1
	Fn217(m, OC+69174, 41, OB+501984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fp:
	ss = bO + 1
	goto fq
fw:
	Oz = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	Fn615(m, l0, Oz+8, l2, l3, l4)
	a = m.M
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+136)))
	OA = sB - base.B2i32(sB != 0)
	*(*uint8)(unsafe.Add(a, uint32(l4)+136)) = uint8(OA)
	Fn413(m, l4, st, sw)
	a = m.M
	goto fz
ft:
	ik = m.Env.Malloc(m, int32(8))
	a = m.M
	if ik == 0 {
		goto m0
	}
	Ow = m.G1
	*(*int32)(unsafe.Add(a, uint32(ik))) = Ow + 42918
	il = ik
	sz = 41
	goto fy
fr:
	sv = 0
	goto fs
fu:
	ii = sx
	goto fv
fh:
	dL = m.G1
	OO = m.G0
	bP = OO - 16
	m.G0 = bP
	aa8 = *(*int64)(unsafe.Add(a, uint32(dL)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(bP)+4)) = aa8
	OP = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bP + 15
	if OP != 2 {
		goto m1
	}
	sG = dL + 510988
m2:
	m.G0 = bP + 16
	OR = *(*int32)(unsafe.Add(a, uint32(sG)))
	Fn385(m, b+232, dK, OR)
	a = m.M
	OS = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if OS != 0 {
		goto m3
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dM
	sH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if sH == 0 {
		goto m4
	}
	Fn626(m, l0, sH+8, b+64, l3, l4)
	a = m.M
m5:
	sI = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < sI {
		goto a
	}
	sJ = sI + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = sJ
	if sJ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
	goto a
fi:
	*(*int32)(unsafe.Add(a, uint32(im))) = -1
	goto aH
fj:
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = 40
	sE = m.G1
	*(*int32)(unsafe.Add(a, uint32(bc))) = sE + 54681
	OL = m.G2
	sF = 8
	*(*int64)(unsafe.Add(a, uint32(bc)+8)) = base.I64_extend_i32_u(OL+sF)<<32 | base.I64_extend_i32_u(bc)
	Fn214(m, im, sE+3861, bc+sF)
	a = m.M
	goto aH
fk:
	sD = l4 + 212
	goto fl
fm:
	Fn621(m, l0, l2, l3, l4)
	a = m.M
	goto a
m1:
	OQ = Fn272(m, dL+510984, bP)
	a = m.M
	sG = OQ
	goto m2
m3:
	aa9 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aa9
	aba = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aba
	abb = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = abb
	abc = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = abc
	Fn620(m, b+376, b+416)
	a = m.M
	abd = *(*int64)(unsafe.Add(a, uint32(b)+376))
	OT = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = OT
	*(*int64)(unsafe.Add(a, uint32(l0))) = abd
	goto a
m4:
	Fn621(m, l0, b+64, l3, l4)
	a = m.M
	goto m5
ff:
	Fn194(m, 1, 38)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m6:
	abl = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = abl
	abm = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = abm
	abn = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = abn
	abo = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = abo
	Fn620(m, b+232, b+416)
	a = m.M
	abp = *(*int64)(unsafe.Add(a, uint32(b)+232))
	O7 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = O7
	*(*int64)(unsafe.Add(a, uint32(l0))) = abp
	goto a
fb:
	O0 = m.G1
	Fn450(m, b+232, O0+604404, b+416)
	a = m.M
	O1 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if O1 != 0 {
		goto m6
	}
	O2 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	sL = O2
	goto fc
fe:
	Fn626(m, l0, sM+8, l2, l3, l4)
	a = m.M
	goto a
fa:
	Pa = *(*int32)(unsafe.Add(a, uint32(b)+240))
	switch Pa {
	default:
	case 1:
		goto m7
	case 2:
		goto m8
	case 3:
		goto m9
	}
	kq = *(*int64)(unsafe.Add(a, uint32(b)+248))
	Pb = m.G0
	an = Pb - 48
	m.G0 = an
	yB = kq >> 63
	kr = kq ^ yB - yB
	if uint64(kr) < 10000 {
		iq = 20
		eC = kr
		goto na
	}
	ip = 20
	eB = kr
nb:
	sO = an + 8 + ip
	sP = -4
	Pc = m.G1
	sQ = Pc + 489720
	yC = 10000
	ks = base.I64_div_u_s(eB, yC)
	sR = base.I32_wrap_i64(eB - ks*yC)
	sS = 65535
	sT = 100
	sU = base.I32_div_u_s(sR&sS, sT)
	sV = 1
	Pd = int32(*(*uint16)(unsafe.Add(a, uint32(sQ+sU<<(uint(sV)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(sO+sP))) = uint16(Pd)
	Pe = int32(*(*uint16)(unsafe.Add(a, uint32(sQ+(sR-sU*sT)&sS<<(uint(sV)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(sO+-2))) = uint16(Pe)
	sW = ip + sP
	if 99999999 < uint64(eB) {
		ip = sW
		eB = ks
		goto nb
	}
	iq = sW
	eC = ks
na:
	if 99 < uint64(eC) {
		goto nc
	}
	ir = iq
	dN = base.I32_wrap_i64(eC)
nd:
	if uint32(dN) < 10 {
		goto ne
	}
	s2 = ir + -2
	Ph = m.G1
	Pi = int32(*(*uint16)(unsafe.Add(a, uint32(Ph+489720+dN<<1))))
	*(*uint16)(unsafe.Add(a, uint32(an+8+s2))) = uint16(Pi)
	is = s2
nf:
	if -1 < kq {
		dO = is
		goto ng
	}
	s4 = is + -1
	Pk = 45
	*(*uint8)(unsafe.Add(a, uint32(an+8+s4))) = uint8(Pk)
	dO = s4
ng:
	cx = 20 - dO
	Pl = *(*int32)(unsafe.Add(a, uint32(l3)))
	dP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(cx) <= uint32(Pl-dP) {
		goto nh
	}
	s5 = 1
	Fn255(m, l3, dP, cx, s5, s5)
	a = m.M
	Pm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	dQ = Pm
ni:
	if cx == 0 {
		it = dQ
		goto ce
	}
	Pn = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, Pn+dQ, an+8+dO, cx)
	it = dQ
ce:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = it + cx
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = an + 48
	goto a
m9:
	iu = b + 232
	Pq = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Pr = *(*int32)(unsafe.Add(a, uint32(c+12)))
	Ps = m.G0
	be = Ps - 16
	m.G0 = be
	Pt = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Pu = m.G15
	if io == Pu {
		goto nj
	}
	Pv = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Pv&255 != 0 {
		goto nk
	}
	if Pt != 0 {
		goto nl
	}
	s9 = 0
nm:
	Fn591(m, l4+144, s9, Pq, Pr, io)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iu))) = -1
cf:
	m.G0 = be + 16
	Px = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if Px == -1 {
		goto nn
	}
	Py = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Py
	abw = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = abw
	goto a
m8:
	Fn621(m, l0, l2, l3, l4)
	a = m.M
	goto a
m7:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn423(m, b+232, dR)
	a = m.M
	Po = *(*int32)(unsafe.Add(a, uint32(b)+232))
	s6 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	Pp = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn644(m, l0, l3, s6, Pp)
	a = m.M
	if Po < 1 {
		goto no
	}
	m.Env.Free(m, s6)
	a = m.M
no:
	s7 = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < s7 {
		goto a
	}
	s8 = s7 + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = s8
	if s8 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
	goto a
nc:
	sX = iq + -2
	Pf = m.G1
	sY = base.I32_wrap_i64(eC)
	sZ = 65535
	s0 = 100
	s1 = base.I32_div_u_s(sY&sZ, s0)
	Pg = int32(*(*uint16)(unsafe.Add(a, uint32(Pf+489720+(sY-s1*s0)&sZ<<1))))
	*(*uint16)(unsafe.Add(a, uint32(an+8+sX))) = uint16(Pg)
	ir = sX
	dN = s1
	goto nd
ne:
	s3 = ir + -1
	Pj = dN | 48
	*(*uint8)(unsafe.Add(a, uint32(an+8+s3))) = uint8(Pj)
	is = s3
	goto nf
nh:
	if dO == 20 {
		it = dP
		goto ce
	}
	dQ = dP
	goto ni
nj:
	*(*int32)(unsafe.Add(a, uint32(iu))) = -1
	goto cf
nk:
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = 40
	ta = m.G1
	*(*int32)(unsafe.Add(a, uint32(be))) = ta + 54681
	Pw = m.G2
	tb = 8
	*(*int64)(unsafe.Add(a, uint32(be)+8)) = base.I64_extend_i32_u(Pw+tb)<<32 | base.I64_extend_i32_u(be)
	Fn214(m, iu, ta+3861, be+tb)
	a = m.M
	goto cf
nl:
	s9 = l4 + 212
	goto nm
nn:
	Fn621(m, l0, l2, l3, l4)
	a = m.M
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = iP
	ab6 = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	*(*int64)(unsafe.Add(a, uint32(l4)+160)) = 0
	Rf = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = Rf + 43
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ab6
	up = b + 416
	Fn621(m, l0, up, l3, l4)
	a = m.M
	Fn363(m, b+232)
	a = m.M
	Fn398(m, up)
	a = m.M
	goto a
h:
	Rb = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if Rb == 0 {
		goto i
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+440))
	iO = *(*int32)(unsafe.Add(a, uint32(b)+436))
	if iO == 0 {
		goto np
	}
	um = *(*int32)(unsafe.Add(a, uint32(bY)))
	if um == 0 {
		goto nq
	}
	m.T0[um].(func(*base.Module, int32))(m, iO)
	a = m.M
nq:
	Rc = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if Rc == 0 {
		goto i
	}
	m.Env.Free(m, iO)
	a = m.M
i:
	if bh != 0 {
		iP = bh
		goto V
	}
	Fn621(m, l0, l2, l3, l4)
	a = m.M
	goto a
nr:
	t3 = m.G1
	dY = b + 416
	QB = int32(*(*uint8)(unsafe.Add(a, uint32(dY)+28)))
	if QB == 3 {
		goto ns
	}
	QC = Fn612(m, dY)
	a = m.M
	iH = QC
nt:
	QF = *(*int32)(unsafe.Add(a, uint32(iH)))
	QG = int32(*(*uint8)(unsafe.Add(a, uint32(t3)+uint32(_consts[22]))))
	if QG != 3 {
		goto nu
	}
	t6 = t3 + 514092
nv:
	t7 = *(*int32)(unsafe.Add(a, uint32(QF)+4))
	t8 = *(*int32)(unsafe.Add(a, uint32(t6)))
	if t7 == t8 {
		goto cg
	}
	QL = m.Env.PyType_IsSubtype(m, t7, t8)
	a = m.M
	if QL != 0 {
		goto cg
	}
	t9 = m.G1
	QM = int32(*(*uint8)(unsafe.Add(a, uint32(t9)+uint32(_consts[22]))))
	if QM != 3 {
		goto nw
	}
	ub = t9 + 514092
nx:
	d1 = *(*int32)(unsafe.Add(a, uint32(ub)))
	cA = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < cA {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = cA + 1
	if cA == 1073741823 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = cA
	if cA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 4294967296
	QR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = QR + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = b + 200
	QS = Fn435(m, b+416, b+216)
	a = m.M
	if QS != 0 {
		goto ny
	}
	abX = *(*int64)(unsafe.Add(a, uint32(b)+204))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = abX
	uc = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = uc
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = 0
	ud = -1
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ud
	if uc == ud {
		goto nz
	}
	ue = 0
nA:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ue
	QT = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+156)))
	if QT != 0 {
		goto nB
	}
	Fn418(m, b+232)
	a = m.M
	bh = 0
	goto h
ch:
	Qi = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if Qi == 0 {
		goto nC
	}
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(cz)
	abJ = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = abJ
	abK = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = abK
	abL = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = abL
	abM = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = abM
	if cz != 0 {
		goto ci
	}
	Qj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Qk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iD = Qk
	iE = Qj << 2
nD:
	if iE == 0 {
		goto nE
	}
	Ql = *(*int32)(unsafe.Add(a, uint32(iD)))
	Qm = Fn553(m, Ql+8)
	a = m.M
	if Qm == 0 {
		iD = iD + 4
		iE = iE + -4
		goto nD
	}
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	Qn = *(*int32)(unsafe.Add(a, uint32(tg)))
	Qo = 2
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(Qo)
	Qp = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if Qp != 0 {
		goto nF
	}
	Fn449(m, b+232, Qn+8, l2, l4)
	a = m.M
nG:
	Qt = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if Qt != 0 {
		goto nH
	}
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(iF)
	Qu = *(*int32)(unsafe.Add(a, uint32(b)+236))
	bh = Qu
	goto h
nI:
	tU = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	bT = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	tV = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < tV {
		goto nJ
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = tV + 1
nJ:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bT
	Qg = Fn314(m, tU, l2, b+216)
	a = m.M
	tW = Qg & 255
	if tW != 39 {
		tX = tW
		goto nK
	}
	Qh = Fn315(m, tU, l2)
	a = m.M
	tX = Qh & 255
nK:
	tY = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < tY {
		goto cj
	}
	tZ = tY + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = tZ
	if tZ != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
cj:
	Fn316(m, b+232, tX, l2, l4)
	a = m.M
	goto ch
nL:
	Qc = m.G1
	Qd = m.G0
	tT = 32
	ap = Qd - tT
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = tf
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = iv
	Qe = m.G2
	yD = base.I64_extend_i32_u(Qe+tT) << 32
	*(*int64)(unsafe.Add(a, uint32(ap)+24)) = yD | base.I64_extend_i32_u(ap+8)
	*(*int64)(unsafe.Add(a, uint32(ap)+16)) = yD | base.I64_extend_i32_u(ap+12)
	Qf = m.G1
	Fn217(m, Qf+1375, ap+16, Qc+493200)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if tn != 0 {
		dS = tn
		goto nM
	}
	Fn554(m, cy, l4)
	a = m.M
	PG = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	dS = PG
nM:
	iw = dS & 255
	to = 1
	if uint32(to) < uint32(iw) {
		goto nN
	}
	tp = to
nO:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(tp)
	ix = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ix
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = ix
	tq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if tq == ix {
		goto nP
	}
	PH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = b + 384
	iy = PH
	tr = tq << 2
nQ:
	PI = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if PI != 0 {
		goto nR
	}
	PJ = *(*int32)(unsafe.Add(a, uint32(iy)))
	Fn449(m, b+376, PJ+8, l2, l4)
	a = m.M
nS:
	PM = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if PM == 0 {
		goto nT
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if uint32(dT) < 5 {
		goto nU
	}
	ty = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if ty != dT {
		tz = ty
		goto nV
	}
	Fn555(m, b+232)
	a = m.M
	PN = *(*int32)(unsafe.Add(a, uint32(b)+236))
	tz = PN
nV:
	PO = *(*int32)(unsafe.Add(a, uint32(b)+240))
	dU = PO + tz<<5
	abB = *(*int64)(unsafe.Add(a, uint32(ao)+24))
	*(*int64)(unsafe.Add(a, uint32(dU)+24)) = abB
	abC = *(*int64)(unsafe.Add(a, uint32(ao)+16))
	*(*int64)(unsafe.Add(a, uint32(dU)+16)) = abC
	abD = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(dU)+8)) = abD
	abE = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(dU))) = abE
	PP = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = PP + 1
nW:
	tC = tr + -4
	if tC != 0 {
		iy = iy + 4
		tr = tC
		goto nQ
	}
nP:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(dS)
	if iw == 0 {
		goto nX
	}
	PT = *(*int32)(unsafe.Add(a, uint32(b)+240))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+368))
	PU = base.B2i32(4 < uint32(dW))
	if 4 < uint32(dW) {
		goto nY
	}
	tD = b + 240
nZ:
	PV = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if 4 < uint32(dW) {
		goto n0
	}
	tE = dW
n1:
	Fn556(m, b+72, tD, tE)
	a = m.M
	Fn557(m, b+232)
	a = m.M
	goto s
e8:
	te = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if te == 0 {
		goto n2
	}
	iv = *(*int32)(unsafe.Add(a, uint32(te)))
	tf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(tf) <= uint32(iv) {
		goto nL
	}
	PD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	tg = PD + iv<<2
	th = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < th {
		goto ck
	}
	ti = th + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ti
	if ti != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ck:
	PE = *(*int32)(unsafe.Add(a, uint32(tg)))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	tj = 1
	if uint32(tj) < uint32(cz) {
		goto n3
	}
	tk = tj
n4:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(tk)
	PF = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if PF != 0 {
		goto nI
	}
	Fn449(m, b+232, PE+8, l2, l4)
	a = m.M
	goto ch
n2:
	tl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < tl {
		goto r
	}
	tm = tl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = tm
	if tm != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto r
n3:
	tk = cz
	goto n4
nN:
	tp = iw
	goto nO
cl:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(tS)
	Fn557(m, b+232)
	a = m.M
	iP = tR
	goto V
nT:
	Qb = *(*int32)(unsafe.Add(a, uint32(b)+380))
	tR = Qb
	tS = dS
	goto cl
nR:
	ts = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	bR = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	tt = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < tt {
		goto n5
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = tt + 1
n5:
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = bR
	PK = Fn314(m, ts, l2, b+416)
	a = m.M
	tu = PK & 255
	if tu != 39 {
		tv = tu
		goto n6
	}
	PL = Fn315(m, ts, l2)
	a = m.M
	tv = PL & 255
n6:
	tw = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < tw {
		goto cm
	}
	tx = tw + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = tx
	if tx != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
cm:
	Fn316(m, b+376, tv, l2, l4)
	a = m.M
	goto nS
nU:
	if dT != 4 {
		tA = dT
		iz = b + 368
		tB = b + 240
		goto n7
	}
	Fn555(m, b+232)
	a = m.M
	PQ = *(*int32)(unsafe.Add(a, uint32(b)+236))
	PR = *(*int32)(unsafe.Add(a, uint32(b)+240))
	tA = PQ
	iz = b + 232 | 4
	tB = PR
n7:
	dV = tB + tA<<5
	abF = *(*int64)(unsafe.Add(a, uint32(ao)+24))
	*(*int64)(unsafe.Add(a, uint32(dV)+24)) = abF
	abG = *(*int64)(unsafe.Add(a, uint32(ao)+16))
	*(*int64)(unsafe.Add(a, uint32(dV)+16)) = abG
	abH = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(dV)+8)) = abH
	abI = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(dV))) = abI
	PS = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = PS + 1
	goto nW
nX:
	PW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	PX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iA = PW << 2
	iB = PX
n8:
	if iA == 0 {
		goto cn
	}
	PY = *(*int32)(unsafe.Add(a, uint32(iB)))
	PZ = Fn553(m, PY+8)
	a = m.M
	if PZ == 0 {
		iA = iA + -4
		iB = iB + 4
		goto n8
	}
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	P0 = 2
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(P0)
	tG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if tG == 0 {
		goto co
	}
	P1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iC = P1
	tH = tG << 2
n9:
	P2 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if P2 != 0 {
		goto oa
	}
	P3 = *(*int32)(unsafe.Add(a, uint32(iC)))
	Fn449(m, b+416, P3+8, l2, l4)
	a = m.M
ob:
	P6 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if P6 != 0 {
		goto oc
	}
	P7 = *(*int32)(unsafe.Add(a, uint32(b)+420))
	tR = P7
	tS = tF
	goto cl
nY:
	tD = PT
	goto nZ
n0:
	tE = PV
	goto n1
cn:
	P8 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+368))
	P9 = base.B2i32(4 < uint32(dX))
	if 4 < uint32(dX) {
		goto od
	}
	tP = b + 240
oe:
	Qa = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if 4 < uint32(dX) {
		goto of
	}
	tQ = dX
og:
	Fn559(m, l4, tP, tQ)
	a = m.M
	Fn557(m, b+232)
	a = m.M
	Fn621(m, l0, l2, l3, l4)
	a = m.M
	goto a
co:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(tF)
	goto cn
oa:
	tI = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	bS = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	tJ = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < tJ {
		goto oh
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = tJ + 1
oh:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bS
	P4 = Fn314(m, tI, l2, b+216)
	a = m.M
	tK = P4 & 255
	if tK != 39 {
		tL = tK
		goto oi
	}
	P5 = Fn315(m, tI, l2)
	a = m.M
	tL = P5 & 255
oi:
	tM = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < tM {
		goto cp
	}
	tN = tM + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = tN
	if tN != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
cp:
	Fn316(m, b+416, tL, l2, l4)
	a = m.M
	goto ob
oc:
	Fn558(m, b+416)
	a = m.M
	tO = tH + -4
	if tO != 0 {
		iC = iC + 4
		tH = tO
		goto n9
	}
	goto co
od:
	tP = P8
	goto oe
of:
	tQ = Qa
	goto og
ci:
	abN = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = abN
	abO = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = abO
	abP = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = abP
	abQ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = abQ
	goto s
cq:
	if t0&255 == 0 {
		goto nr
	}
	goto ci
nC:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(cz)
	Qv = *(*int32)(unsafe.Add(a, uint32(b)+236))
	iP = Qv
	goto V
nF:
	Qr = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	Qs = Fn330(m, Qr, l2)
	a = m.M
	Fn316(m, b+232, Qs&255, l2, l4)
	a = m.M
	goto nG
nE:
	Qq = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	t0 = Qq
	goto cq
nH:
	Fn558(m, b+232)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(iF)
	t0 = iF
	goto cq
oj:
	Fn653(m, b+376, b+416)
	a = m.M
	QA = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = QA
	abW = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0))) = abW
	Fn656(m, b+232)
	a = m.M
	goto a
e9:
	Qz = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(t1)+8)) = Qz
	abV = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(t1))) = abV
	m.G0 = B + 32
	goto oj
ns:
	QD = *(*int32)(unsafe.Add(a, uint32(dY)+16))
	if QD != 1 {
		goto ok
	}
	QE = *(*int32)(unsafe.Add(a, uint32(dY)+20))
	if QE == 0 {
		iH = b + 440
		goto nt
	}
ok:
	t4 = m.G1
	Fn296(m, t4+211140, 40, t4+525740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ny:
	iN = m.G1
	Q9 = m.G0
	R = Q9 - 32
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(R))) = iN + 461777
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = iN + 495332
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = b + 463
	uk = m.G2
	yE = 32
	ul = 8
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = base.I64_extend_i32_u(uk+28)<<(uint(yE)%64) | base.I64_extend_i32_u(R+ul)
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = base.I64_extend_i32_u(uk+ul)<<(uint(yE)%64) | base.I64_extend_i32_u(R)
	Ra = m.G1
	Fn217(m, Ra+3518, R+16, iN+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ol:
	Q8 = m.G1
	Fn225(m, b+240, Q8+40750, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
om:
	Q7 = m.G1
	Fn225(m, b+240, Q7+40750, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nu:
	QH = m.G0
	t5 = 16
	bU = QH - t5
	m.G0 = bU
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = 0
	dZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = dZ + 514796
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = dZ + 67804
	QI = m.G2
	Fn196(m, b+232, dZ+514052, QI+20, dZ+40750, 36, bU+4)
	a = m.M
	m.G0 = bU + t5
	QJ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if QJ != 0 {
		goto om
	}
	QK = *(*int32)(unsafe.Add(a, uint32(b)+236))
	t6 = QK
	goto nv
cg:
	bW = l4 + 144
	bX = *(*int32)(unsafe.Add(a, uint32(iH)))
	uh = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < uh {
		goto on
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = uh + 1
on:
	bg = b + 232
	Fn523(m, bg, bX+36)
	a = m.M
	Q3 = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+12)))
	if Q3 != 0 {
		goto oo
	}
	Fn418(m, bg)
	a = m.M
op:
	iM = 0
	ui = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ui {
		bh = iM
		goto h
	}
	uj = ui + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = uj
	if uj != 0 {
		bh = iM
		goto h
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	bh = iM
	goto h
nw:
	QN = m.G0
	ua = 16
	bV = QN - ua
	m.G0 = bV
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = 0
	d0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = d0 + 514796
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = d0 + 67804
	QO = m.G2
	Fn196(m, b+232, d0+514052, QO+20, d0+40750, 36, bV+4)
	a = m.M
	m.G0 = bV + ua
	QP = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if QP != 0 {
		goto ol
	}
	QQ = *(*int32)(unsafe.Add(a, uint32(b)+236))
	ub = QQ
	goto nx
nz:
	ue = 2
	goto nA
nB:
	iI = *(*int32)(unsafe.Add(a, uint32(l4)+152))
	QU = *(*int32)(unsafe.Add(a, uint32(l4)+144))
	if iI != QU {
		goto cr
	}
	d2 = l4 + 144
	QV = m.G0
	bf = QV - 16
	m.G0 = bf
	iJ = 4
	uf = *(*int32)(unsafe.Add(a, uint32(d2)))
	QW = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	ug = uf << 1
	if uint32(iJ) < uint32(ug) {
		goto oq
	}
	iK = iJ
or:
	Fn259(m, bf+iJ, uf, QW, iK, 4, 36)
	a = m.M
	QX = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if QX != 1 {
		goto os
	}
	QY = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	QZ = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	Fn257(m, QY, QZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	*(*int32)(unsafe.Add(a, uint32(l4)+152)) = iI + 1
	Q1 = *(*int32)(unsafe.Add(a, uint32(l4)+148))
	cB = Q1 + iI*36
	abY = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(cB))) = abY
	abZ = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(cB)+8)) = abZ
	ab0 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(cB)+16)) = ab0
	ab1 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(cB)+24)) = ab1
	Q2 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(cB)+32)) = Q2
	bh = 0
	goto h
oq:
	iK = ug
	goto or
os:
	Q0 = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	*(*int32)(unsafe.Add(a, uint32(d2))) = iK
	*(*int32)(unsafe.Add(a, uint32(d2)+4)) = Q0
	m.G0 = bf + 16
	goto cr
oo:
	iL = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	Q4 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if iL != Q4 {
		goto ot
	}
	Fn547(m, bW)
	a = m.M
ot:
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = iL + 1
	Q5 = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	cC = Q5 + iL*36
	ab2 = *(*int64)(unsafe.Add(a, uint32(bg)))
	*(*int64)(unsafe.Add(a, uint32(cC))) = ab2
	ab3 = *(*int64)(unsafe.Add(a, uint32(bg)+8))
	*(*int64)(unsafe.Add(a, uint32(cC)+8)) = ab3
	ab4 = *(*int64)(unsafe.Add(a, uint32(bg)+16))
	*(*int64)(unsafe.Add(a, uint32(cC)+16)) = ab4
	ab5 = *(*int64)(unsafe.Add(a, uint32(bg)+24))
	*(*int64)(unsafe.Add(a, uint32(cC)+24)) = ab5
	Q6 = *(*int32)(unsafe.Add(a, uint32(bg)+32))
	*(*int32)(unsafe.Add(a, uint32(cC)+32)) = Q6
	goto op
np:
	Rd = m.G1
	Re = *(*int32)(unsafe.Add(a, uint32(Rd)+uint32(_consts[0])))
	if !(0 < Re) {
		Fn224(m, bY)
		a = m.M
		goto i
	}
	un = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < un {
		goto i
	}
	uo = un + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = uo
	if uo != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	goto i
e3:
	ur = cD
	goto e4
aG:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(cD)
	if cD != 0 {
		goto ou
	}
	iX = iS
	iY = iT
ov:
	if iX == 0 {
		goto cs
	}
	Ro = *(*int32)(unsafe.Add(a, uint32(iY)))
	Rp = Fn553(m, Ro+8)
	a = m.M
	if Rp == 0 {
		iX = iX + -4
		iY = iY + 4
		goto ov
	}
	ux = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	Rq = 2
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(Rq)
	if iR == 0 {
		goto ct
	}
	iZ = iT
	uy = iS
ow:
	Rr = *(*int32)(unsafe.Add(a, uint32(iZ)))
	Fn519(m, b+416, Rr+8, l2, l4)
	a = m.M
	Rs = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if Rs != 0 {
		goto ox
	}
	Rt = *(*int32)(unsafe.Add(a, uint32(b)+420))
	uF = Rt
	uG = ux
	goto e7
e6:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if uint32(d3) < 5 {
		goto oy
	}
	ut = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if ut != d3 {
		iV = ut
		goto oz
	}
	Fn555(m, b+232)
	a = m.M
	Rj = *(*int32)(unsafe.Add(a, uint32(b)+236))
	iV = Rj
oz:
	Rk = *(*int32)(unsafe.Add(a, uint32(b)+240))
	d4 = Rk + iV<<5
	ab7 = *(*int64)(unsafe.Add(a, uint32(aq)+24))
	*(*int64)(unsafe.Add(a, uint32(d4)+24)) = ab7
	ab8 = *(*int64)(unsafe.Add(a, uint32(aq)+16))
	*(*int64)(unsafe.Add(a, uint32(d4)+16)) = ab8
	ab9 = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	*(*int64)(unsafe.Add(a, uint32(d4)+8)) = ab9
	aca = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(d4))) = aca
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = iV + 1
oA:
	uw = us + -4
	if uw != 0 {
		iU = iU + 4
		us = uw
		goto e5
	}
	goto aG
oy:
	if d3 != 4 {
		uu = d3
		iW = b + 368
		uv = b + 240
		goto oB
	}
	Fn555(m, b+232)
	a = m.M
	Rl = *(*int32)(unsafe.Add(a, uint32(b)+236))
	Rm = *(*int32)(unsafe.Add(a, uint32(b)+240))
	uu = Rl
	iW = b + 232 | 4
	uv = Rm
oB:
	d5 = uv + uu<<5
	acb = *(*int64)(unsafe.Add(a, uint32(aq)+24))
	*(*int64)(unsafe.Add(a, uint32(d5)+24)) = acb
	acc = *(*int64)(unsafe.Add(a, uint32(aq)+16))
	*(*int64)(unsafe.Add(a, uint32(d5)+16)) = acc
	acd = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	*(*int64)(unsafe.Add(a, uint32(d5)+8)) = acd
	ace = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(d5))) = ace
	Rn = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = Rn + 1
	goto oA
ou:
	Rx = *(*int32)(unsafe.Add(a, uint32(b)+240))
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	Ry = base.B2i32(4 < uint32(d7))
	if 4 < uint32(d7) {
		goto oC
	}
	uC = b + 240
oD:
	Rz = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if 4 < uint32(d7) {
		goto oE
	}
	uD = d7
oF:
	Fn556(m, b+416, uC, uD)
	a = m.M
	i0 = b + 232
	Fn557(m, i0)
	a = m.M
	uE = 0
	RA = m.G0
	C = RA - 32
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = uE
	*(*int64)(unsafe.Add(a, uint32(C))) = 4294967296
	RB = m.G1
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = RB + 517956
	*(*int64)(unsafe.Add(a, uint32(C)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = C
	RC = Fn435(m, b+416, C+12)
	a = m.M
	if RC == uE {
		goto oG
	}
	i1 = m.G1
	Fn223(m, i1+461777, 55, C+31, i1+495332, i1+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	Ru = *(*int32)(unsafe.Add(a, uint32(b)+240))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	Rv = base.B2i32(4 < uint32(d6))
	if 4 < uint32(d6) {
		goto oH
	}
	uA = b + 240
oI:
	Rw = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if 4 < uint32(d6) {
		goto oJ
	}
	uB = d6
oK:
	Fn559(m, l4, uA, uB)
	a = m.M
	Fn557(m, b+232)
	a = m.M
	Fn621(m, l0, l2, l3, l4)
	a = m.M
	goto a
ct:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(ux)
	goto cs
ox:
	Fn558(m, b+416)
	a = m.M
	uz = uy + -4
	if uz != 0 {
		iZ = iZ + 4
		uy = uz
		goto ow
	}
	goto ct
oH:
	uA = Ru
	goto oI
oJ:
	uB = Rw
	goto oK
oC:
	uC = Rx
	goto oD
oE:
	uD = Rz
	goto oF
oL:
	Fn653(m, b+376, b+232)
	a = m.M
	RE = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = RE
	acg = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0))) = acg
	Fn656(m, b+416)
	a = m.M
	goto a
oG:
	RD = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(i0)+8)) = RD
	acf = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(i0))) = acf
	m.G0 = C + 32
	goto oL
e2:
	uJ = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	RG = *(*int32)(unsafe.Add(a, uint32(l2)))
	bZ = *(*int32)(unsafe.Add(a, uint32(RG)+4))
	uK = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < uK {
		goto oM
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = uK + 1
oM:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bZ
	RH = Fn314(m, uJ, l2, b+232)
	a = m.M
	uL = RH & 255
	if uL != 39 {
		uM = uL
		goto oN
	}
	RI = Fn315(m, uJ, l2)
	a = m.M
	uM = RI & 255
oN:
	uN = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < uN {
		goto cu
	}
	uO = uN + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = uO
	if uO != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
cu:
	Fn632(m, l0, uM, l2, l3, l4)
	a = m.M
	goto a
e1:
	RL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i2 = 0
	Fn563(m, b+232, l2, RL+8, l4, i2, b, i2, i2)
	a = m.M
	RM = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if RM == 1 {
		aci = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(b)+440)) = aci
		acj = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(b)+432)) = acj
		ack = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(b)+424)) = ack
		acl = *(*int64)(unsafe.Add(a, uint32(b)+240))
		*(*int64)(unsafe.Add(a, uint32(b)+416)) = acl
		Fn620(m, b+376, b+416)
		a = m.M
		acm = *(*int64)(unsafe.Add(a, uint32(b)+376))
		RN = *(*int32)(unsafe.Add(a, uint32(b)+384))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = RN
		*(*int64)(unsafe.Add(a, uint32(l0))) = acm
		goto a
	}
	uP = *(*int32)(unsafe.Add(a, uint32(b)+236))
	cE = b + 376
	v = *(*int32)(unsafe.Add(a, uint32(b)+240))
	x = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if x == 0 {
		goto cv
	}
	uQ = x + -7
	if uint32(x) < uint32(uQ) {
		goto oO
	}
	i3 = uQ
oP:
	w = 0
oQ:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(v+w))))
	d9 = base.I32_extend8_s(d8)
	if d9 < 0 {
		goto oR
	}
	if ((v+3)&-4-v-w)&3 != 0 {
		goto oS
	}
	if uint32(i3) <= uint32(w) {
		cF = w
		goto cw
	}
	ea = w
oT:
	uR = v + ea
	RO = *(*int32)(unsafe.Add(a, uint32(uR+4)))
	RP = *(*int32)(unsafe.Add(a, uint32(uR)))
	if (RO|RP)&-2139062144 != 0 {
		cF = ea
		goto cw
	}
	i4 = ea + 8
	if uint32(i4) < uint32(i3) {
		ea = i4
		goto oT
	}
	cF = i4
cw:
	if uint32(x) <= uint32(cF) {
		cG = cF
		goto u
	}
	ec = cF
oU:
	RW = int32(*(*int8)(unsafe.Add(a, uint32(v+ec))))
	if RW < 0 {
		cG = ec
		goto u
	}
	uV = ec + 1
	if x != uV {
		ec = uV
		goto oU
	}
cv:
	*(*int32)(unsafe.Add(a, uint32(cE)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
oV:
	RX = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if RX != 1 {
		goto oW
	}
	acn = *(*int64)(unsafe.Add(a, uint32(b)+380))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = acn
	uW = b + 232
	ed = b + 64
	RY = m.G0
	k = RY - 48
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 4294967296
	RZ = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+4)))
	if RZ != 1 {
		goto oX
	}
	R0 = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+5)))
	*(*uint8)(unsafe.Add(a, uint32(k)+23)) = uint8(R0)
	uX = m.G2
	yF = 32
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = base.I64_extend_i32_u(uX+32)<<(uint(yF)%64) | base.I64_extend_i32_u(ed)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(uX+63)<<(uint(yF)%64) | base.I64_extend_i32_u(k+23)
	uY = m.G1
	R1 = Fn421(m, k+8, uY+517956, uY+594, k+24)
	a = m.M
	if R1 != 0 {
		goto cx
	}
oY:
	R4 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(uW)+8)) = R4
	aco = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(uW))) = aco
	m.G0 = k + 48
	Fn653(m, b+416, b+232)
	a = m.M
	R5 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = R5
	acp = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = acp
	if uP == 0 {
		goto a
	}
	m.Env.Free(m, v)
	a = m.M
	goto a
oO:
	i3 = 0
	goto oP
u:
	if uint32(cG) < uint32(x) {
		w = cG
		goto oQ
	}
	goto cv
oS:
	cG = w + 1
	goto u
oR:
	L = 1103806595072
	RQ = m.G1
	RR = int32(*(*uint8)(unsafe.Add(a, uint32(RQ+76202+d8))))
	switch RR + -2 {
	case 0:
		goto oZ
	case 1:
		goto o0
	case 2:
		goto o1
	default:
		g = L
	}
c:
	*(*int64)(unsafe.Add(a, uint32(cE)+4)) = g | base.I64_extend_i32_u(w)
	*(*int32)(unsafe.Add(a, uint32(cE))) = 1
	goto oV
X:
	cG = i9 + 1
	goto u
v:
	i8 = w + 2
	if uint32(x) <= uint32(i8) {
		g = 0
		goto c
	}
	RV = int32(*(*int8)(unsafe.Add(a, uint32(v+i8))))
	if RV <= -65 {
		i9 = i8
		goto X
	}
	g = 2203318222848
	goto c
o2:
	i6 = int32(*(*int8)(unsafe.Add(a, uint32(v+uT))))
	switch d8 + -240 {
	case 0:
		goto o3
	default:
	case 4:
		goto o4
	}
	if 2 < uint32((d9+15)&255) {
		g = L
		goto c
	}
	if i6 < -64 {
		goto Y
	}
	g = L
	goto c
o5:
	eb = int32(*(*int8)(unsafe.Add(a, uint32(v+uS))))
	switch d8 + -224 {
	case 0:
		goto o6
	default:
	case 13:
		goto o7
	}
	if uint32((d9+31)&255) < 12 {
		goto o8
	}
	if d9&-2 != -18 {
		g = L
		goto c
	}
	if eb < -64 {
		goto v
	}
	g = L
	goto c
o9:
	RS = int32(*(*int8)(unsafe.Add(a, uint32(v+i5))))
	if -65 < RS {
		g = L
		goto c
	}
	i9 = i5
	goto X
o1:
	uT = w + 1
	if uint32(uT) < uint32(x) {
		goto o2
	}
	g = 0
	goto c
o0:
	uS = w + 1
	if uint32(uS) < uint32(x) {
		goto o5
	}
	g = 0
	goto c
oZ:
	i5 = w + 1
	if uint32(i5) < uint32(x) {
		goto o9
	}
	g = 0
	goto c
o7:
	if -97 < eb {
		g = L
		goto c
	}
	goto v
o6:
	if eb&-32 == -96 {
		goto v
	}
	g = L
	goto c
o8:
	if eb < -64 {
		goto v
	}
	g = L
	goto c
Y:
	uU = w + 2
	if uint32(uU) < uint32(x) {
		goto pa
	}
	g = 0
	goto c
o4:
	if -113 < i6 {
		g = L
		goto c
	}
	goto Y
o3:
	if uint32((i6+112)&255) < 48 {
		goto Y
	}
	g = L
	goto c
pa:
	RT = int32(*(*int8)(unsafe.Add(a, uint32(v+uU))))
	if !(RT <= -65) {
		g = 2203318222848
		goto c
	}
	i7 = w + 3
	if uint32(x) <= uint32(i7) {
		g = 0
		goto c
	}
	RU = int32(*(*int8)(unsafe.Add(a, uint32(v+i7))))
	if RU < -64 {
		i9 = i7
		goto X
	}
	g = 3302829850624
	goto c
oW:
	R6 = *(*int32)(unsafe.Add(a, uint32(b)+380))
	R7 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	Fn644(m, l0, l3, R6, R7)
	a = m.M
	if uP == 0 {
		goto a
	}
	m.Env.Free(m, v)
	a = m.M
	goto a
cx:
	ja = m.G1
	Fn223(m, ja+461777, 55, k+47, ja+495332, ja+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
oX:
	R2 = m.G2
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(R2+32)<<32 | base.I64_extend_i32_u(ed)
	uZ = m.G1
	R3 = Fn421(m, k+8, uZ+517956, uZ+643, k+24)
	a = m.M
	if R3 == 0 {
		goto oY
	}
	goto cx
e0:
	u0 = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	R8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	b0 = *(*int32)(unsafe.Add(a, uint32(R8)+4))
	u1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < u1 {
		goto pb
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = u1 + 1
pb:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = b0
	R9 = Fn314(m, u0, l2, b+232)
	a = m.M
	u2 = R9 & 255
	if u2 != 39 {
		u3 = u2
		goto pc
	}
	Sa = Fn315(m, u0, l2)
	a = m.M
	u3 = Sa & 255
pc:
	u4 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < u4 {
		goto cy
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = u5
	if u5 != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
cy:
	Fn632(m, l0, u3, l2, l3, l4)
	a = m.M
	goto a
eZ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
eY:
	Sh = *(*int32)(unsafe.Add(a, uint32(l3)))
	jb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(Sh-jb) {
		jf = jb
		goto cz
	}
	u6 = 4
	u7 = 1
	Si = m.G0
	bi = Si - 16
	m.G0 = bi
	jc = u6 + jb
	if uint32(u6) <= uint32(jc) {
		goto pd
	}
	u8 = 0
	Fn257(m, u8, u8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = jf + 4
	Sp = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(Sp+jf))) = 1819047278
	goto a
pe:
	So = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	jf = So
	goto cz
pd:
	u9 = *(*int32)(unsafe.Add(a, uint32(l3)))
	Sj = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	va = 8
	vb = u9 << 1
	if uint32(jc) < uint32(vb) {
		goto pf
	}
	jd = jc
pg:
	if uint32(jd) < uint32(va) {
		goto ph
	}
	je = jd
pi:
	Fn259(m, bi+4, u9, Sj, je, u7, u7)
	a = m.M
	Sk = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if Sk != 1 {
		goto pj
	}
	Sl = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	Sm = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	Fn257(m, Sl, Sm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
pf:
	jd = vb
	goto pg
ph:
	je = va
	goto pi
pj:
	Sn = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = je
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = Sn
	m.G0 = bi + 16
	goto pe
eV:
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	SM = *(*int32)(unsafe.Add(a, uint32(K)+4))
	SN = int32(*(*uint8)(unsafe.Add(a, uint32(SM)+87)))
	if SN&16 != 0 {
		goto pk
	}
	SO = m.G6
	vi = *(*int32)(unsafe.Add(a, uint32(SO)))
	if 1073741823 < vi {
		goto pl
	}
	SP = m.G6
	*(*int32)(unsafe.Add(a, uint32(SP))) = vi + 1
pl:
	SQ = m.G6
	Fn659(m, b+232, K, SQ)
	a = m.M
	act = *(*int64)(unsafe.Add(a, uint32(b)+232))
	SR = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = SR
	*(*int64)(unsafe.Add(a, uint32(l0))) = act
	SS = m.G1
	ST = *(*int32)(unsafe.Add(a, uint32(SS)+uint32(_consts[0])))
	if 0 < ST {
		goto pm
	}
	Fn224(m, K)
	a = m.M
	goto a
eU:
	SD = *(*int32)(unsafe.Add(a, uint32(l3)))
	jg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(SD-jg) {
		jk = jg
		goto cA
	}
	vc = 4
	vd = 1
	SE = m.G0
	bj = SE - 16
	m.G0 = bj
	jh = vc + jg
	if uint32(vc) <= uint32(jh) {
		goto pn
	}
	ve = 0
	Fn257(m, ve, ve)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = jk + 4
	SL = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(SL+jk))) = 1819047278
	goto a
po:
	SK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	jk = SK
	goto cA
pn:
	vf = *(*int32)(unsafe.Add(a, uint32(l3)))
	SF = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	vg = 8
	vh = vf << 1
	if uint32(jh) < uint32(vh) {
		goto pp
	}
	ji = jh
pq:
	if uint32(ji) < uint32(vg) {
		goto pr
	}
	jj = ji
ps:
	Fn259(m, bj+4, vf, SF, jj, vd, vd)
	a = m.M
	SG = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if SG != 1 {
		goto pt
	}
	SH = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	SI = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	Fn257(m, SH, SI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
pp:
	ji = vh
	goto pq
pr:
	jj = vg
	goto ps
pt:
	SJ = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = jj
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = SJ
	m.G0 = bj + 16
	goto po
pk:
	Fn352(m, b+232, K)
	a = m.M
	SU = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if SU != 1 {
		goto pu
	}
	SV = *(*int32)(unsafe.Add(a, uint32(b)+240))
	SW = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = SW
	acu = *(*int64)(unsafe.Add(a, uint32(b)+260))
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = acu
	acv = *(*int64)(unsafe.Add(a, uint32(b)+252))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = acv
	acw = *(*int64)(unsafe.Add(a, uint32(b)+244))
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = acw
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = SV
	Fn623(m, b+376, b+416)
	a = m.M
cB:
	S1 = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if S1 == -1 {
		goto pv
	}
	S2 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = S2
	acy = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0))) = acy
pw:
	S3 = m.G1
	S4 = *(*int32)(unsafe.Add(a, uint32(S3)+uint32(_consts[0])))
	if 0 < S4 {
		goto px
	}
	Fn224(m, K)
	a = m.M
	goto a
pm:
	vj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < vj {
		goto a
	}
	vk = vj + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = vk
	if vk != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto a
pu:
	SX = *(*int32)(unsafe.Add(a, uint32(b)+236))
	SY = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn644(m, b+232, l3, SX, SY)
	a = m.M
	SZ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if SZ != -1 {
		S0 = *(*int32)(unsafe.Add(a, uint32(b)+240))
		*(*int32)(unsafe.Add(a, uint32(b)+384)) = S0
		acx = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(b)+376)) = acx
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = -1
	goto cB
pv:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto pw
px:
	vl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < vl {
		goto a
	}
	vm = vl + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = vm
	if vm != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto a
eP:
	jm = b + 232
	Te = m.G1
	Tf = m.G0
	bk = Tf - 16
	m.G0 = bk
	Tg = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Th = m.G15
	if jl == Th {
		goto py
	}
	Ti = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Ti&255 != 0 {
		goto pz
	}
	if Tg != 0 {
		goto pA
	}
	vz = 0
pB:
	Fn591(m, l4+144, vz, Te+42969, 4, jl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jm))) = -1
cC:
	m.G0 = bk + 16
	Tk = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if Tk == -1 {
		goto pC
	}
	Tl = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Tl
	acE = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = acE
	goto a
eQ:
	Tc = *(*int32)(unsafe.Add(a, uint32(b)+236))
	vy = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Td = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn644(m, l0, l3, vy, Td)
	a = m.M
	if Tc == 0 {
		goto a
	}
	m.Env.Free(m, vy)
	a = m.M
	goto a
py:
	*(*int32)(unsafe.Add(a, uint32(jm))) = -1
	goto cC
pz:
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = 40
	vA = m.G1
	*(*int32)(unsafe.Add(a, uint32(bk))) = vA + 54681
	Tj = m.G2
	vB = 8
	*(*int64)(unsafe.Add(a, uint32(bk)+8)) = base.I64_extend_i32_u(Tj+vB)<<32 | base.I64_extend_i32_u(bk)
	Fn214(m, jm, vA+3861, bk+vB)
	a = m.M
	goto cC
pA:
	vz = l4 + 212
	goto pB
pC:
	Fn621(m, l0, l2, l3, l4)
	a = m.M
	goto a
pD:
	TI = m.G1
	Fn225(m, b+240, TI+40634, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
pE:
	TH = m.G1
	Fn225(m, b+240, TH+40634, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eD:
	Tn = m.G0
	vD = 16
	b3 = Tn - vD
	m.G0 = b3
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = 0
	ef = m.G1
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = ef + 514036
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = ef + 67804
	To = m.G2
	Fn196(m, b+232, ef+513024, To+2, ef+40634, 12, b3+4)
	a = m.M
	m.G0 = b3 + vD
	Tp = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if Tp != 0 {
		goto pE
	}
	Tq = *(*int32)(unsafe.Add(a, uint32(b)+236))
	vE = Tq
	goto eE
eM:
	TG = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = TG
	acF = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = acF
	vR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < vR {
		goto a
	}
	vS = vR + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = vS
	if vS != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto a
aC:
	Fn565(m, b+232, ee+8)
	a = m.M
	TE = *(*int32)(unsafe.Add(a, uint32(b)+232))
	vQ = *(*int32)(unsafe.Add(a, uint32(b)+236))
	TF = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn644(m, l0, l3, vQ, TF)
	a = m.M
	if TE < 1 {
		goto a
	}
	m.Env.Free(m, vQ)
	a = m.M
	goto a
eF:
	Tt = m.G0
	vI = 16
	b4 = Tt - vI
	m.G0 = b4
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = 0
	eg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = eg + 514036
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = eg + 67804
	Tu = m.G2
	Fn196(m, b+232, eg+513024, Tu+2, eg+40634, 12, b4+4)
	a = m.M
	m.G0 = b4 + vI
	Tv = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if Tv != 0 {
		goto pD
	}
	Tw = *(*int32)(unsafe.Add(a, uint32(b)+236))
	vJ = Tw
	goto eG
eI:
	*(*int32)(unsafe.Add(a, uint32(jn))) = -1
	goto aD
eJ:
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = 40
	vM = m.G1
	*(*int32)(unsafe.Add(a, uint32(bl))) = vM + 54681
	TC = m.G2
	vN = 8
	*(*int64)(unsafe.Add(a, uint32(bl)+8)) = base.I64_extend_i32_u(TC+vN)<<32 | base.I64_extend_i32_u(bl)
	Fn214(m, jn, vM+3861, bl+vN)
	a = m.M
	goto aD
eK:
	vL = l4 + 212
	goto eL
aA:
	b7 = cH + 8
	T5 = m.G0
	cI = T5 - 16
	m.G0 = cI
	jp = 24
	jq = 20
	T6 = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+88)))
	if T6 != 1 {
		cJ = jp
		cK = jq
		goto w
	}
	Fn566(m, cI+8, b7)
	a = m.M
	T7 = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	if T7 != 1 {
		cJ = jp
		cK = jq
		goto w
	}
	T8 = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	T9 = int32(*(*uint8)(unsafe.Add(a, uint32(T8))))
	if T9 != 47 {
		cJ = jp
		cK = jq
		goto w
	}
	wb = 80
	wc = 76
	Ua = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+84)))
	if Ua == 3 {
		cJ = wb
		cK = wc
		goto w
	}
	Ub = Fn567(m, cH+80, b7)
	a = m.M
	cJ = wb
	cK = wc
w:
	Uc = *(*int32)(unsafe.Add(a, uint32(b7+cJ)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Uc
	Ud = *(*int32)(unsafe.Add(a, uint32(b7+cK)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Ud
	m.G0 = cI + 16
	Ue = *(*int32)(unsafe.Add(a, uint32(b)))
	Uf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn644(m, l0, l3, Ue, Uf)
	a = m.M
	goto a
pF:
	T4 = m.G1
	Fn225(m, b+240, T4+40646, 3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
pG:
	T3 = m.G1
	Fn225(m, b+240, T3+40646, 3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
et:
	TK = m.G0
	vU = 16
	b5 = TK - vU
	m.G0 = b5
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = 0
	eh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = eh + 512436
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = eh + 67804
	TL = m.G2
	vV = 4
	Fn196(m, b+232, eh+511544, TL+vV, eh+40646, 3, b5+vV)
	a = m.M
	m.G0 = b5 + vU
	TM = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if TM != 0 {
		goto pG
	}
	TN = *(*int32)(unsafe.Add(a, uint32(b)+236))
	vW = TN
	goto eu
ev:
	TQ = m.G0
	v0 = 16
	b6 = TQ - v0
	m.G0 = b6
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = 0
	ei = m.G1
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = ei + 512436
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = ei + 67804
	TR = m.G2
	v1 = 4
	Fn196(m, b+232, ei+511544, TR+v1, ei+40646, 3, b6+v1)
	a = m.M
	m.G0 = b6 + v0
	TS = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if TS != 0 {
		goto pF
	}
	TT = *(*int32)(unsafe.Add(a, uint32(b)+236))
	v2 = TT
	goto ew
ey:
	*(*int32)(unsafe.Add(a, uint32(jo))) = -1
	goto aB
ez:
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = 40
	v5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(bm))) = v5 + 54681
	TZ = m.G2
	v6 = 8
	*(*int64)(unsafe.Add(a, uint32(bm)+8)) = base.I64_extend_i32_u(TZ+v6)<<32 | base.I64_extend_i32_u(bm)
	Fn214(m, jo, v5+3861, bm+v6)
	a = m.M
	goto aB
eA:
	v4 = l4 + 212
	goto eB
eC:
	T2 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T2
	acG = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = acG
	v9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < v9 {
		goto a
	}
	wa = v9 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = wa
	if wa != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto a
eq:
	acI = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = acI
	acJ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = acJ
	acK = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = acK
	acL = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = acL
	Fn623(m, b+48, b+376)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = qs
	if ek == 0 {
		goto d
	}
	wf = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < wf {
		goto d
	}
	wg = wf + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = wg
	if wg != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
	goto d
er:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	goto es
en:
	wh = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < wh {
		goto j
	}
	wi = wh + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = wi
	if wi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	goto j
ay:
	Uq = *(*int32)(unsafe.Add(a, uint32(l)+96))
	if Uq == -1 {
		goto pH
	}
	Fn661(m, b+232, l+96, l2, b+184, qz, l4, dt)
	a = m.M
	Ur = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if Ur != -1 {
		Us = *(*int32)(unsafe.Add(a, uint32(b)+240))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = Us
		acQ = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = acQ
		goto e
	}
pH:
	wp = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if wp&1 != 0 {
		goto em
	}
	if wp&65280 == 0 {
		goto cD
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Ut = *(*int32)(unsafe.Add(a, uint32(Z)))
	js = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if Ut != js {
		jw = js
		goto cE
	}
	el = 1
	Uu = m.G0
	bo = Uu - 16
	m.G0 = bo
	jt = el + js
	if uint32(el) <= uint32(jt) {
		goto pI
	}
	wq = 0
	Fn257(m, wq, wq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	goto e
cE:
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = jw + 1
	UB = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	UC = 125
	*(*uint8)(unsafe.Add(a, uint32(UB+jw))) = uint8(UC)
	goto cD
pJ:
	UA = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	jw = UA
	goto cE
pI:
	wr = *(*int32)(unsafe.Add(a, uint32(Z)))
	Uv = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ws = 8
	wt = wr << 1
	if uint32(jt) < uint32(wt) {
		goto pK
	}
	ju = jt
pL:
	if uint32(ju) < uint32(ws) {
		goto pM
	}
	jv = ju
pN:
	Fn259(m, bo+4, wr, Uv, jv, el, el)
	a = m.M
	Uw = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if Uw != 1 {
		goto pO
	}
	Ux = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	Uy = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	Fn257(m, Ux, Uy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
pK:
	ju = wt
	goto pL
pM:
	jv = ws
	goto pN
pO:
	Uz = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	*(*int32)(unsafe.Add(a, uint32(Z))) = jv
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = Uz
	m.G0 = bo + 16
	goto pJ
el:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	goto d
ei:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	goto J
ed:
	UO = m.G1
	UP = *(*int32)(unsafe.Add(a, uint32(UO)+uint32(_consts[0])))
	if !(0 < UP) {
		Fn224(m, bI)
		a = m.M
		goto b
	}
	wK = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < wK {
		goto b
	}
	wL = wK + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = wL
	if wL != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	goto b
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	goto ec
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	goto b
d5:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
d1:
	w2 = m.G1
	Fn296(m, w2+211140, 40, w2+517260)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dW:
	xe = m.G1
	Fn296(m, xe+211140, 40, xe+517260)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	xG = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < xG {
		goto cG
	}
	xH = xG + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = xH
	if xH != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
cG:
	jO = jO + 1
	cd = xF
	goto dR
pP:
	xE = m.G1
	Fn217(m, xE+211140, 81, xE+494080)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
pQ:
	eq = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	er = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	adk = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l4)+160)) = adk
	if er == 0 {
		goto Z
	}
	xA = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < xA {
		goto Z
	}
	xB = xA + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = xB
	if xB != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
Z:
	if eq == 0 {
		goto aa
	}
	xC = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < xC {
		goto aa
	}
	xD = xC + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = xD
	if xD != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
aa:
	xF = cd&-65282 | 512
	goto cF
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bp
	Fn517(m, b+232, b+64, jO)
	a = m.M
	Vq = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if Vq != 1 {
		goto pR
	}
	add = *(*int64)(unsafe.Add(a, uint32(at)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = add
	ade = *(*int64)(unsafe.Add(a, uint32(at)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ade
	adf = *(*int64)(unsafe.Add(a, uint32(at)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = adf
	adg = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = adg
	Fn620(m, b+216, b+416)
	a = m.M
	adh = *(*int64)(unsafe.Add(a, uint32(b)+216))
	Vr = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Vr
	*(*int64)(unsafe.Add(a, uint32(l0))) = adh
pS:
	xw = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < xw {
		goto D
	}
	xx = xw + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = xx
	if xx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	goto D
dS:
	xo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < xo {
		goto cH
	}
	xp = xo + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = xp
	if xp != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cd
	jP = b + 232
	Vk = int32(*(*uint8)(unsafe.Add(a, uint32(jP))))
	if Vk == 1 {
		goto pT
	}
	Vl = int32(*(*uint8)(unsafe.Add(a, uint32(jP)+1)))
	if Vl == 0 {
		goto pU
	}
	ce = *(*int32)(unsafe.Add(a, uint32(jP)+4))
	Vm = *(*int32)(unsafe.Add(a, uint32(ce)))
	jQ = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	if Vm != jQ {
		jS = jQ
		goto pV
	}
	jR = 1
	Fn255(m, ce, jQ, jR, jR, jR)
	a = m.M
	Vn = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	jS = Vn
pV:
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = jS + 1
	Vo = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	Vp = 93
	*(*uint8)(unsafe.Add(a, uint32(Vo+jS))) = uint8(Vp)
pU:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	Fn407(m, b+64)
	a = m.M
	goto a
pT:
	xq = m.G1
	Fn296(m, xq+211140, 40, xq+515860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
pR:
	Vs = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if Vs != 1 {
		xF = cd
		goto cF
	}
	Vt = *(*int32)(unsafe.Add(a, uint32(b)+240))
	adi = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	Vu = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = Vu
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = Vt
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = adi
	Vv = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = Vv + 43
	Vw = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if Vw != 1 {
		xr = EP
		goto pW
	}
	Vx = m.G1
	Vy = int32(*(*uint8)(unsafe.Add(a, uint32(Vx)+uint32(_consts[12]))))
	if Vy == 3 {
		goto pX
	}
	Fn402(m)
	a = m.M
pX:
	Vz = m.G1
	VA = *(*int32)(unsafe.Add(a, uint32(Vz)+uint32(_consts[13])))
	xr = VA
pW:
	if cd&1 != 0 {
		goto pP
	}
	if cd&65280 == 256 {
		goto cI
	}
	VB = *(*int32)(unsafe.Add(a, uint32(G)))
	jT = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if VB != jT {
		jX = jT
		goto cJ
	}
	ep = 1
	VC = m.G0
	bq = VC - 16
	m.G0 = bq
	jU = ep + jT
	if uint32(ep) <= uint32(jU) {
		goto pY
	}
	xs = 0
	Fn257(m, xs, xs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	Fn615(m, b+416, xr+8, b+200, G, l4)
	a = m.M
	VL = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if VL == -1 {
		goto pQ
	}
	VM = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = VM
	adj = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = adj
	Fn363(m, b+232)
	a = m.M
	goto pS
cJ:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = jX + 1
	VJ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	VK = 44
	*(*uint8)(unsafe.Add(a, uint32(VJ+jX))) = uint8(VK)
	goto cI
pZ:
	VI = *(*int32)(unsafe.Add(a, uint32(G)+8))
	jX = VI
	goto cJ
pY:
	xt = *(*int32)(unsafe.Add(a, uint32(G)))
	VD = *(*int32)(unsafe.Add(a, uint32(G)+4))
	xu = 8
	xv = xt << 1
	if uint32(jU) < uint32(xv) {
		goto p0
	}
	jV = jU
p1:
	if uint32(jV) < uint32(xu) {
		goto p2
	}
	jW = jV
p3:
	Fn259(m, bq+4, xt, VD, jW, ep, ep)
	a = m.M
	VE = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if VE != 1 {
		goto p4
	}
	VF = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	VG = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	Fn257(m, VF, VG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p0:
	jV = xv
	goto p1
p2:
	jW = xu
	goto p3
p4:
	VH = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	*(*int32)(unsafe.Add(a, uint32(G))) = jW
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = VH
	m.G0 = bq + 16
	goto pZ
dP:
	br = *(*int32)(unsafe.Add(a, uint32(b)+236))
	au = b + 240
	jY = 0
p5:
	Fn297(m, b+232, br)
	a = m.M
	xK = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if xK == 2 {
		goto p6
	}
	VQ = *(*int32)(unsafe.Add(a, uint32(b)+236))
	adq = *(*int64)(unsafe.Add(a, uint32(au)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = adq
	adr = *(*int64)(unsafe.Add(a, uint32(au)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = adr
	ads = *(*int64)(unsafe.Add(a, uint32(au)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ads
	adt = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = adt
	if xK&1 == 0 {
		goto p7
	}
	adu = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = adu
	adv = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = adv
	adw = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = adw
	adx = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = adx
	Fn620(m, b+416, b+232)
	a = m.M
	ady = *(*int64)(unsafe.Add(a, uint32(b)+416))
	VR = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = VR
	*(*int64)(unsafe.Add(a, uint32(l0))) = ady
ab:
	xS = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < xS {
		goto cK
	}
	xT = xS + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = xT
	if xT != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
cK:
	Fn407(m, b+64)
	a = m.M
	goto a
cL:
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	xU = *(*int32)(unsafe.Add(a, uint32(j7)))
	if 1073741823 < xU {
		goto cM
	}
	xV = xU + -1
	*(*int32)(unsafe.Add(a, uint32(j7))) = xV
	if xV != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, j7)
	a = m.M
cM:
	jY = jY + 1
	goto p5
p8:
	Fn363(m, b+416)
	a = m.M
	goto cL
p7:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = VQ
	Fn517(m, b+232, b+64, jY)
	a = m.M
	VY = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if VY != 1 {
		goto p9
	}
	adA = *(*int64)(unsafe.Add(a, uint32(au)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = adA
	adB = *(*int64)(unsafe.Add(a, uint32(au)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = adB
	adC = *(*int64)(unsafe.Add(a, uint32(au)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = adC
	adD = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = adD
	Fn620(m, b+216, b+416)
	a = m.M
	adE = *(*int64)(unsafe.Add(a, uint32(b)+216))
	VZ = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = VZ
	*(*int64)(unsafe.Add(a, uint32(l0))) = adE
qa:
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	xQ = *(*int32)(unsafe.Add(a, uint32(j6)))
	if 1073741823 < xQ {
		goto ab
	}
	xR = xQ + -1
	*(*int32)(unsafe.Add(a, uint32(j6))) = xR
	if xR != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, j6)
	a = m.M
	goto ab
p6:
	xL = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < xL {
		goto cN
	}
	xM = xL + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = xM
	if xM != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
cN:
	adz = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = adz
	jZ = b + 232
	VS = int32(*(*uint8)(unsafe.Add(a, uint32(jZ))))
	if VS == 1 {
		goto qb
	}
	VT = int32(*(*uint8)(unsafe.Add(a, uint32(jZ)+1)))
	if VT == 0 {
		goto qc
	}
	cf = *(*int32)(unsafe.Add(a, uint32(jZ)+4))
	VU = *(*int32)(unsafe.Add(a, uint32(cf)))
	j0 = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	if VU != j0 {
		j2 = j0
		goto qd
	}
	j1 = 1
	Fn255(m, cf, j0, j1, j1, j1)
	a = m.M
	VV = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	j2 = VV
qd:
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = j2 + 1
	VW = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	VX = 93
	*(*uint8)(unsafe.Add(a, uint32(VW+j2))) = uint8(VX)
qc:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	Fn407(m, b+64)
	a = m.M
	goto a
qb:
	xN = m.G1
	Fn296(m, xN+211140, 40, xN+515860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p9:
	V0 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if V0 != 1 {
		goto cL
	}
	V1 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	adF = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	V2 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = V2
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = V1
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = adF
	V3 = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = V3 + 43
	V4 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if V4 != 1 {
		xO = CB
		goto qe
	}
	V5 = m.G1
	V6 = int32(*(*uint8)(unsafe.Add(a, uint32(V5)+uint32(_consts[12]))))
	if V6 == 3 {
		goto qf
	}
	Fn402(m)
	a = m.M
qf:
	V7 = m.G1
	V8 = *(*int32)(unsafe.Add(a, uint32(V7)+uint32(_consts[13])))
	xO = V8
qe:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = xO + 8
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = b + 48
	es = b + 200
	bs = b + 232
	V9 = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	if V9 == 1 {
		goto qg
	}
	bt = *(*int32)(unsafe.Add(a, uint32(es)+4))
	Wa = int32(*(*uint8)(unsafe.Add(a, uint32(es)+1)))
	if Wa == 1 {
		goto qh
	}
	Wb = *(*int32)(unsafe.Add(a, uint32(bt)))
	j3 = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if Wb != j3 {
		j5 = j3
		goto qi
	}
	j4 = 1
	Fn255(m, bt, j3, j4, j4, j4)
	a = m.M
	Wc = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	j5 = Wc
qi:
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = j5 + 1
	Wd = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	We = 44
	*(*uint8)(unsafe.Add(a, uint32(Wd+j5))) = uint8(We)
qh:
	Wf = 2
	*(*uint8)(unsafe.Add(a, uint32(es)+1)) = uint8(Wf)
	Wg = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	if Wg != 0 {
		goto qj
	}
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = -1
	Wh = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	Wi = *(*int32)(unsafe.Add(a, uint32(bs)))
	Wj = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	Fn615(m, b+216, Wh, Wi, bt, Wj)
	a = m.M
	Wk = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = Wk + 1
	Wm = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if Wm == -1 {
		goto p8
	}
	Wn = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Wn
	adG = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0))) = adG
	Fn363(m, b+416)
	a = m.M
	goto qa
qj:
	Wl = m.G1
	Fn765(m, Wl+494096)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
qg:
	xP = m.G1
	Fn296(m, xP+211140, 40, xP+494080)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	if 1073741823 < ki {
		goto cO
	}
	yc = ki + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = yc
	if yc != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
cO:
	adO = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = adO
	kj = b + 232
	WQ = int32(*(*uint8)(unsafe.Add(a, uint32(kj))))
	if WQ == 1 {
		goto qk
	}
	WR = int32(*(*uint8)(unsafe.Add(a, uint32(kj)+1)))
	if WR == 0 {
		goto ql
	}
	cg = *(*int32)(unsafe.Add(a, uint32(kj)+4))
	WS = *(*int32)(unsafe.Add(a, uint32(cg)))
	kk = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	if WS != kk {
		km = kk
		goto qm
	}
	kl = 1
	Fn255(m, cg, kk, kl, kl, kl)
	a = m.M
	WT = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	km = WT
qm:
	*(*int32)(unsafe.Add(a, uint32(cg)+8)) = km + 1
	WU = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	WV = 93
	*(*uint8)(unsafe.Add(a, uint32(WU+km))) = uint8(WV)
ql:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	Fn407(m, b+376)
	a = m.M
	goto a
qn:
	WP = *(*int32)(unsafe.Add(a, uint32(j)))
	ki = WP
	goto ag
cP:
	kh = *(*int32)(unsafe.Add(a, uint32(b)+200))
	x7 = *(*int32)(unsafe.Add(a, uint32(kh)))
	if 1073741823 < x7 {
		goto cQ
	}
	x8 = x7 + -1
	*(*int32)(unsafe.Add(a, uint32(kh))) = x8
	if x8 != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, kh)
	a = m.M
cQ:
	x9 = kb + 1
	ya = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(j9) < uint32(ya) {
		goto qo
	}
	yb = ya
qp:
	if uint32(x9) < uint32(yb) {
		ka = ka + 4
		kb = x9
		goto dL
	}
	goto qn
qq:
	Fn363(m, b+416)
	a = m.M
	goto cP
dN:
	Wr = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if Wr != 1 {
		goto cP
	}
	Ws = *(*int32)(unsafe.Add(a, uint32(b)+240))
	adM = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	Wt = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = Wt
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = Ws
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = adM
	Wu = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = Wu + 43
	Wv = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if Wv != 1 {
		x1 = Cb
		goto qr
	}
	Ww = m.G1
	Wx = int32(*(*uint8)(unsafe.Add(a, uint32(Ww)+uint32(_consts[12]))))
	if Wx == 3 {
		goto qs
	}
	Fn402(m)
	a = m.M
qs:
	Wy = m.G1
	Wz = *(*int32)(unsafe.Add(a, uint32(Wy)+uint32(_consts[13])))
	x1 = Wz
qr:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = x1 + 8
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = b + 200
	eu = b + 216
	bu = b + 232
	WA = int32(*(*uint8)(unsafe.Add(a, uint32(eu))))
	if WA == 1 {
		goto qt
	}
	bv = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	WB = int32(*(*uint8)(unsafe.Add(a, uint32(eu)+1)))
	if WB == 1 {
		goto qu
	}
	WC = *(*int32)(unsafe.Add(a, uint32(bv)))
	kd = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	if WC != kd {
		kf = kd
		goto qv
	}
	ke = 1
	Fn255(m, bv, kd, ke, ke, ke)
	a = m.M
	WD = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	kf = WD
qv:
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = kf + 1
	WE = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	WF = 44
	*(*uint8)(unsafe.Add(a, uint32(WE+kf))) = uint8(WF)
qu:
	WG = 2
	*(*uint8)(unsafe.Add(a, uint32(eu)+1)) = uint8(WG)
	WH = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	if WH != 0 {
		goto qw
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = -1
	WI = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	WJ = *(*int32)(unsafe.Add(a, uint32(bu)))
	WK = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	Fn615(m, b+64, WI, WJ, bv, WK)
	a = m.M
	WL = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = WL + 1
	WN = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if WN == -1 {
		goto qq
	}
	WO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = WO
	adN = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = adN
	Fn363(m, b+416)
	a = m.M
	goto dO
qw:
	WM = m.G1
	Fn765(m, WM+494096)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
qt:
	x2 = m.G1
	Fn296(m, x2+211140, 40, x2+494080)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
qo:
	yb = j9
	goto qp
qk:
	yd = m.G1
	Fn296(m, yd+211140, 40, yd+515860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = -1
	goto g
dI:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
dH:
	ye = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ye {
		ev = ci
		ew = bx
		ex = eD
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = ye + 1
	ev = ci
	ew = bx
	ex = eD
	goto m
dG:
	yg = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < yg {
		ey = ch
		ez = bw
		eA = cM
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = yg + 1
	ey = ch
	ez = bw
	eA = cM
	goto l
}
func Fn1176(m *base.Module, l0 int32) {
	a := m.M
	var k, c, e, f, g, d, h, i, l, b, n, j, o, p int32
	k = m.G0
	c = k - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if uint32(e) < 17 {
		g = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f < 0 {
		goto b
	}
	g = f
a:
	Fn1175(m, c+8, l0, int32(1)<<(uint(32-base.I32_clz(g))%32))
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == -1 {
		goto c
	}
	if d != 0 {
		goto d
	}
	h = m.G1
	Fn217(m, h+201954, 35, h+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn2746(m, p, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = m.G1
	l = m.G0
	b = l - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 201954
	n = m.G2
	j = 8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(n+j)<<32 | base.I64_extend_i32_u(b)
	o = m.G1
	Fn217(m, o+3861, b+j, i+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c + 16
	return
}
func Fn1372(m *base.Module, l0 int32) {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	Fn1374(m, a+8)
	b = m.M
	if a == -1 {
	} else {
		c = *(*int32)(unsafe.Add(b, uint32(a)+4))
		*(*int32)(unsafe.Add(b, uint32(a)+4)) = c + -1
		if c != 1 {
		} else {
			m.Env.Free(m, a)
			b = m.M
		}
	}
	return
}
func Fn1374(m *base.Module, l0 int32) {
	a := m.M
	var g, h, w, i, j, x, y, z, b, k, c, l, n, o, A, B int32
	var C, D, d, p, E, F, q, r, G, H, I, J, e, s, K, L int32
	var f, t, N, O, u, v int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 2 < g {
		goto g
	}
	h = 44
h:
	switch h {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	case 7:
		goto p
	case 8:
		goto q
	case 9, 11, 13, 14, 15, 26, 34, 39, 40, 41, 42, 43, 44, 46, 49, 60, 63:
		goto a
	case 10:
		goto r
	case 12:
		goto s
	case 16:
		goto t
	case 17:
		goto u
	case 18:
		goto v
	case 19:
		goto w
	case 20:
		goto x
	case 21:
		goto y
	case 22:
		goto z
	case 23:
		goto A
	case 24:
		goto B
	case 25:
		goto C
	case 27:
		goto D
	case 28:
		goto E
	case 29:
		goto F
	case 30:
		goto G
	case 31:
		goto H
	case 32:
		goto I
	case 33:
		goto J
	case 35:
		goto K
	case 36:
		goto L
	case 37:
		goto M
	case 38:
		goto N
	case 45:
		goto O
	case 47:
		goto P
	case 48:
		goto Q
	case 50:
		goto R
	case 51:
		goto S
	case 52:
		goto T
	case 53:
		goto U
	case 54:
		goto V
	case 55:
		goto W
	case 56:
		goto X
	case 57:
		goto Y
	case 58:
		goto Z
	case 59:
		goto aa
	case 61:
		goto ab
	case 62:
		goto ac
	default:
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn1303(m, w)
	a = m.M
	return
a:
	return
ac:
	Fn1405(m, l0+4)
	a = m.M
	return
ab:
	Fn1404(m, l0+4)
	a = m.M
	return
aa:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn1403(m, v)
	a = m.M
	m.Env.Free(m, v)
	a = m.M
	return
Z:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn1403(m, u)
	a = m.M
	m.Env.Free(m, u)
	a = m.M
	return
Y:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = t + -1
	if t != 1 {
		goto b
	}
	Fn1372(m, l0+16)
	a = m.M
b:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if N == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, O)
	a = m.M
	return
X:
	Fn1402(m, l0+8)
	a = m.M
	return
W:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = s + -1
	if s != 1 {
		goto c
	}
	Fn1372(m, l0+32)
	a = m.M
c:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if K == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.Env.Free(m, L)
	a = m.M
	return
V:
	Fn1401(m, l0+4)
	a = m.M
	return
U:
	Fn1390(m, l0+4)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if I == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.Env.Free(m, J)
	a = m.M
	return
T:
	Fn1400(m, l0+4)
	a = m.M
	return
S:
	Fn1399(m, l0+4)
	a = m.M
	return
R:
	Fn1398(m, l0+4)
	a = m.M
	return
Q:
	Fn1397(m, l0+4)
	a = m.M
	return
P:
	Fn1397(m, l0+4)
	a = m.M
	return
O:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = r + -1
	if r != 1 {
		goto ad
	}
	Fn1372(m, l0+32)
	a = m.M
ad:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if G == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.Env.Free(m, H)
	a = m.M
	return
N:
	Fn1396(m, l0+4)
	a = m.M
	return
M:
	Fn1396(m, l0+4)
	a = m.M
	return
L:
	Fn1396(m, l0+4)
	a = m.M
	return
K:
	Fn1396(m, l0+4)
	a = m.M
	return
J:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p + -1
	if p != 1 {
		goto d
	}
	Fn1372(m, l0+16)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if E == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, F)
	a = m.M
	return
I:
	Fn1395(m, l0+4)
	a = m.M
	return
H:
	Fn1394(m, l0+4)
	a = m.M
	return
G:
	Fn1392(m, l0+4)
	a = m.M
	return
F:
	Fn1393(m, l0+4)
	a = m.M
	return
E:
	Fn1392(m, l0+4)
	a = m.M
	return
D:
	Fn1392(m, l0+4)
	a = m.M
	return
C:
	Fn1391(m, l0+4)
	a = m.M
	return
B:
	Fn1391(m, l0+4)
	a = m.M
	return
A:
	Fn1391(m, l0+4)
	a = m.M
	return
z:
	Fn1391(m, l0+4)
	a = m.M
	return
y:
	Fn1390(m, l0+28)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if C == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.Env.Free(m, D)
	a = m.M
	return
x:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = o + -1
	if o != 1 {
		goto ae
	}
	Fn1372(m, l0+32)
	a = m.M
ae:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if A == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.Env.Free(m, B)
	a = m.M
	return
w:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l + -1
	if l != 1 {
		goto e
	}
	Fn1372(m, l0+20)
	a = m.M
e:
	Fn1389(m, l0+24)
	a = m.M
	return
v:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = k + -1
	if k != 1 {
		goto f
	}
	Fn1372(m, l0+20)
	a = m.M
f:
	Fn1389(m, l0+24)
	a = m.M
	return
u:
	Fn1388(m, l0+4)
	a = m.M
	return
t:
	Fn1387(m, l0+8)
	a = m.M
	return
s:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn1386(m, z)
	a = m.M
	return
r:
	Fn1385(m, l0+4)
	a = m.M
	return
q:
	Fn1384(m, l0+4)
	a = m.M
	goto a
p:
	Fn1383(m, l0+4)
	a = m.M
	return
o:
	Fn1382(m, l0+4)
	a = m.M
	return
n:
	Fn1381(m, l0+8)
	a = m.M
	return
m:
	Fn1380(m, l0+4)
	a = m.M
	return
l:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j + -1
	if j != 1 {
		goto af
	}
	Fn1372(m, l0+16)
	a = m.M
af:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if x == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, y)
	a = m.M
	return
k:
	Fn1379(m, l0+4)
	a = m.M
	return
j:
	Fn1378(m, l0+8)
	a = m.M
	return
i:
	Fn1377(m, l0+4)
	a = m.M
	return
g:
	h = g + -3
	goto h
}
func Fn1377(m *base.Module, l0 int32) {
	a := m.M
	var k, l, h, F, b, c, G, n, o, p, q, r, i, H, d, e int32
	var I, s, t, u, v, w, f, J, g, K, L, x, y, z, N, A int32
	var B, C, D, O, j, E, P, Q int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l == 0 {
	} else {
		h = 0
		for {
			F = m.G1
			b = k + h*76
			c = *(*int32)(unsafe.Add(a, uint32(b)+56))
			G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[0])))
			if 0 < G {
				n = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < n {
				} else {
					o = n + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = o
					if o != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			} else {
				Fn224(m, c)
				a = m.M
			}
			Fn507(m, b+32)
			a = m.M
			p = *(*int32)(unsafe.Add(a, uint32(b)+28))
			if 1 < uint32(p) {
				q = *(*int32)(unsafe.Add(a, uint32(b)+8))
				r = *(*int32)(unsafe.Add(a, uint32(b)+4))
				if r == 0 {
				} else {
					i = 0
					for {
						H = m.G1
						d = q + i*24
						e = *(*int32)(unsafe.Add(a, uint32(d)+12))
						I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[0])))
						if 0 < I {
							s = *(*int32)(unsafe.Add(a, uint32(e)))
							if 1073741823 < s {
							} else {
								t = s + -1
								*(*int32)(unsafe.Add(a, uint32(e))) = t
								if t != 0 {
								} else {
									m.Env.X_Py_Dealloc(m, e)
									a = m.M
								}
							}
						} else {
							Fn224(m, e)
							a = m.M
						}
						u = *(*int32)(unsafe.Add(a, uint32(d)+4))
						v = *(*int32)(unsafe.Add(a, uint32(d)+8))
						if v == 0 {
						} else {
							w = v
							f = u
							for {
								J = *(*int32)(unsafe.Add(a, uint32(f)))
								if J != 0 {
								} else {
									g = *(*int32)(unsafe.Add(a, uint32(f+4)))
									K = m.G1
									L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[0])))
									if 0 < L {
										x = *(*int32)(unsafe.Add(a, uint32(g)))
										if 1073741823 < x {
										} else {
											y = x + -1
											*(*int32)(unsafe.Add(a, uint32(g))) = y
											if y != 0 {
											} else {
												m.Env.X_Py_Dealloc(m, g)
												a = m.M
											}
										}
									} else {
										Fn224(m, g)
										a = m.M
									}
								}
								z = w + -1
								if z != 0 {
									w = z
									f = f + 16
									continue
								}
								break
								break
							}
						}
						N = *(*int32)(unsafe.Add(a, uint32(d)))
						if N == 0 {
						} else {
							m.Env.Free(m, u)
							a = m.M
						}
						A = i + 1
						if A != r {
							i = A
							continue
						}
						break
						break
					}
				}
				m.Env.Free(m, q)
				a = m.M
			} else {
				if p == 0 {
				} else {
					Fn507(m, b+4)
					a = m.M
				}
			}
			B = *(*int32)(unsafe.Add(a, uint32(b)+68))
			C = *(*int32)(unsafe.Add(a, uint32(B)))
			*(*int32)(unsafe.Add(a, uint32(B))) = C + -1
			if C != 1 {
			} else {
				Fn1372(m, b+68)
				a = m.M
			}
			D = h + 1
			if D != l {
				h = D
				continue
			}
			break
			break
		}
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if O == 0 {
	} else {
		m.Env.Free(m, k)
		a = m.M
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j == 0 {
	} else {
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = E + -1
		if E != 1 {
		} else {
			Fn1372(m, l0+24)
			a = m.M
		}
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if P < 1 {
	} else {
		Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		m.Env.Free(m, Q)
		a = m.M
	}
	return
}
func Fn1378(m *base.Module, l0 int32) {
	a := m.M
	var c, h, d, b, e, f, i, j, g, k, l, n, o, p int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if c == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		d = c
		b = h
		for {
			e = *(*int32)(unsafe.Add(a, uint32(b)))
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			*(*int32)(unsafe.Add(a, uint32(e))) = f + -1
			if f != 1 {
			} else {
				Fn1372(m, b)
				a = m.M
			}
			i = *(*int32)(unsafe.Add(a, uint32(b+4)))
			if i < 1 {
			} else {
				j = *(*int32)(unsafe.Add(a, uint32(b+8)))
				m.Env.Free(m, j)
				a = m.M
			}
			g = d + -1
			if g != 0 {
				d = g
				b = b + 16
				continue
			}
			break
			break
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if k == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		m.Env.Free(m, l)
		a = m.M
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == -2 {
	} else {
		Fn1406(m, l0)
		a = m.M
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if o == 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		m.Env.Free(m, p)
		a = m.M
	}
	return
}
func Fn1379(m *base.Module, l0 int32) {
	a := m.M
	var c, s, b, t, j, u, f, k, v, l, n, w, x, o, y, z int32
	var p, A, B, X, Y, C, D, Z, d, aa, ab, E, F, G, H, I int32
	var q, J, ac, g, ad, K, L, N, e, ae, af, O, P, Q, ag, h int32
	var R, S, T, U, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, r, as, V, W, i int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+40))
	Fn496(m, s)
	a = m.M
	m.Env.Free(m, s)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(c)+44))
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if t == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(b)+20))
		if j == 0 {
		} else {
			u = j << 4
			if u+j == -25 {
			} else {
				m.Env.Free(m, t-u+-16)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if f == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(b)+68))
		if k == 0 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(b)+76))
			if v == 0 {
			} else {
				ar = *(*int64)(unsafe.Add(a, uint32(f)))
				l = f
				n = f + 8
				w = v
				r = (ar ^ -1) & -9187201950435737472
				for {
					if r != 0 {
						p = l
						A = n
						i = r
					} else {
						x = l
						o = n
						for {
							y = o + 8
							z = x + -128
							as = *(*int64)(unsafe.Add(a, uint32(o)))
							V = -9187201950435737472
							W = as & V
							if W == V {
								x = z
								o = y
								continue
							}
							break
							break
						}
						p = z
						A = y
						i = W ^ -9187201950435737472
					}
					B = p - base.I32_wrap_i64(base.I64_ctz(i))<<1&240
					X = *(*int32)(unsafe.Add(a, uint32(B+-16)))
					if X == 0 {
					} else {
						Y = *(*int32)(unsafe.Add(a, uint32(B+-12)))
						m.Env.Free(m, Y)
						a = m.M
					}
					C = w + -1
					if C != 0 {
						l = p
						n = A
						w = C
						r = (i + -1) & i
						continue
					}
					break
					break
				}
			}
			D = k << 4
			if D+k == -25 {
			} else {
				Z = *(*int32)(unsafe.Add(a, uint32(b)+64))
				m.Env.Free(m, Z-D+-16)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if d == 0 {
	} else {
		aa = m.G1
		ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[0])))
		if 0 < ab {
			E = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < E {
			} else {
				F = E + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = F
				if F != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		} else {
			Fn224(m, d)
			a = m.M
		}
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if G == -1 {
	} else {
		H = *(*int32)(unsafe.Add(a, uint32(b)+128))
		I = *(*int32)(unsafe.Add(a, uint32(b)+132))
		if I == 0 {
		} else {
			q = H
			J = I
			for {
				ac = m.G1
				g = *(*int32)(unsafe.Add(a, uint32(q)))
				ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[0])))
				if 0 < ad {
					K = *(*int32)(unsafe.Add(a, uint32(g)))
					if 1073741823 < K {
					} else {
						L = K + -1
						*(*int32)(unsafe.Add(a, uint32(g))) = L
						if L != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, g)
							a = m.M
						}
					}
				} else {
					Fn224(m, g)
					a = m.M
				}
				N = J + -1
				if N != 0 {
					q = q + 8
					J = N
					continue
				}
				break
				break
			}
		}
		if G == 0 {
		} else {
			m.Env.Free(m, H)
			a = m.M
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if e == 0 {
	} else {
		ae = m.G1
		af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[0])))
		if 0 < af {
			O = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < O {
			} else {
				P = O + -1
				*(*int32)(unsafe.Add(a, uint32(e))) = P
				if P != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, e)
					a = m.M
				}
			}
		} else {
			Fn224(m, e)
			a = m.M
		}
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if Q == 0 {
	} else {
		ag = *(*int32)(unsafe.Add(a, uint32(b)+116))
		h = ag
		R = Q
		for {
			S = *(*int32)(unsafe.Add(a, uint32(h)))
			T = *(*int32)(unsafe.Add(a, uint32(S)))
			*(*int32)(unsafe.Add(a, uint32(S))) = T + -1
			if T != 1 {
			} else {
				Fn1372(m, h)
				a = m.M
			}
			U = R + -1
			if U != 0 {
				h = h + 4
				R = U
				continue
			}
			break
			break
		}
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ah == 0 {
	} else {
		ai = *(*int32)(unsafe.Add(a, uint32(b)+116))
		m.Env.Free(m, ai)
		a = m.M
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.Env.Free(m, aj)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == -2 {
	} else {
		Fn1406(m, c)
		a = m.M
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if al == 0 {
	} else {
		am = *(*int32)(unsafe.Add(a, uint32(c)+52))
		m.Env.Free(m, am)
		a = m.M
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if an == 0 {
	} else {
		ao = *(*int32)(unsafe.Add(a, uint32(c)+64))
		m.Env.Free(m, ao)
		a = m.M
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if ap == 0 {
	} else {
		aq = *(*int32)(unsafe.Add(a, uint32(c)+76))
		m.Env.Free(m, aq)
		a = m.M
	}
	m.Env.Free(m, c)
	a = m.M
	return
}
func Fn1380(m *base.Module, l0 int32) {
	a := m.M
	var f, g, r, d, s, h, i, b, t, u, j, k, c, v, w, l int32
	var x, n, y, o, z, e, p, q, A, B int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g + -1
	if g != 1 {
		goto f
	}
	Fn1372(m, l0+12)
	a = m.M
f:
	r = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[0])))
	if 0 < s {
		goto g
	}
	Fn224(m, d)
	a = m.M
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if b == 0 {
		goto a
	}
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[0])))
	if 0 < u {
		goto h
	}
	Fn224(m, b)
	a = m.M
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto c
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[0])))
	if 0 < w {
		goto i
	}
	Fn224(m, c)
	a = m.M
c:
	y = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[0])))
	if 0 < z {
		e = o
		goto e
	}
	Fn224(m, o)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.Env.Free(m, B)
	a = m.M
j:
	return
g:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
e:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto d
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto d
i:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(l < 1073741824) {
		x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		e = x
		goto e
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
}
func Fn1381(m *base.Module, l0 int32) {
	a := m.M
	var l, n, h, H, b, c, I, o, p, q, r, s, i, J, d, e int32
	var K, t, u, v, w, x, f, L, g, N, O, y, z, A, P, B int32
	var C, D, E, Q, R, S, j, F, k, G int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if n == 0 {
	} else {
		h = 0
		for {
			H = m.G1
			b = l + h*76
			c = *(*int32)(unsafe.Add(a, uint32(b)+56))
			I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[0])))
			if 0 < I {
				o = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < o {
				} else {
					p = o + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = p
					if p != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			} else {
				Fn224(m, c)
				a = m.M
			}
			Fn507(m, b+32)
			a = m.M
			q = *(*int32)(unsafe.Add(a, uint32(b)+28))
			if 1 < uint32(q) {
				r = *(*int32)(unsafe.Add(a, uint32(b)+8))
				s = *(*int32)(unsafe.Add(a, uint32(b)+4))
				if s == 0 {
				} else {
					i = 0
					for {
						J = m.G1
						d = r + i*24
						e = *(*int32)(unsafe.Add(a, uint32(d)+12))
						K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[0])))
						if 0 < K {
							t = *(*int32)(unsafe.Add(a, uint32(e)))
							if 1073741823 < t {
							} else {
								u = t + -1
								*(*int32)(unsafe.Add(a, uint32(e))) = u
								if u != 0 {
								} else {
									m.Env.X_Py_Dealloc(m, e)
									a = m.M
								}
							}
						} else {
							Fn224(m, e)
							a = m.M
						}
						v = *(*int32)(unsafe.Add(a, uint32(d)+4))
						w = *(*int32)(unsafe.Add(a, uint32(d)+8))
						if w == 0 {
						} else {
							x = w
							f = v
							for {
								L = *(*int32)(unsafe.Add(a, uint32(f)))
								if L != 0 {
								} else {
									g = *(*int32)(unsafe.Add(a, uint32(f+4)))
									N = m.G1
									O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[0])))
									if 0 < O {
										y = *(*int32)(unsafe.Add(a, uint32(g)))
										if 1073741823 < y {
										} else {
											z = y + -1
											*(*int32)(unsafe.Add(a, uint32(g))) = z
											if z != 0 {
											} else {
												m.Env.X_Py_Dealloc(m, g)
												a = m.M
											}
										}
									} else {
										Fn224(m, g)
										a = m.M
									}
								}
								A = x + -1
								if A != 0 {
									x = A
									f = f + 16
									continue
								}
								break
								break
							}
						}
						P = *(*int32)(unsafe.Add(a, uint32(d)))
						if P == 0 {
						} else {
							m.Env.Free(m, v)
							a = m.M
						}
						B = i + 1
						if B != s {
							i = B
							continue
						}
						break
						break
					}
				}
				m.Env.Free(m, r)
				a = m.M
			} else {
				if q == 0 {
				} else {
					Fn507(m, b+4)
					a = m.M
				}
			}
			C = *(*int32)(unsafe.Add(a, uint32(b)+68))
			D = *(*int32)(unsafe.Add(a, uint32(C)))
			*(*int32)(unsafe.Add(a, uint32(C))) = D + -1
			if D != 1 {
			} else {
				Fn1372(m, b+68)
				a = m.M
			}
			E = h + 1
			if E != n {
				h = E
				continue
			}
			break
			break
		}
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if Q == 0 {
	} else {
		m.Env.Free(m, l)
		a = m.M
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if R == 0 {
	} else {
		S = *(*int32)(unsafe.Add(a, uint32(l0)+72))
		m.Env.Free(m, S)
		a = m.M
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if j == 0 {
	} else {
		F = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = F + -1
		if F != 1 {
		} else {
			Fn1372(m, l0+80)
			a = m.M
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if k == 0 {
	} else {
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = G + -1
		if G != 1 {
		} else {
			Fn1372(m, l0+84)
			a = m.M
		}
	}
	Fn1407(m, l0)
	a = m.M
	return
}
func Fn1382(m *base.Module, l0 int32) {
	a := m.M
	var k, l, h, F, b, c, G, n, o, p, q, r, i, H, d, e int32
	var I, s, t, u, v, w, f, J, g, K, L, x, y, z, N, A int32
	var B, C, D, O, P, Q, R, S, j, E int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
	} else {
		h = 0
		for {
			F = m.G1
			b = k + h*76
			c = *(*int32)(unsafe.Add(a, uint32(b)+56))
			G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[0])))
			if 0 < G {
				n = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < n {
				} else {
					o = n + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = o
					if o != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			} else {
				Fn224(m, c)
				a = m.M
			}
			Fn507(m, b+32)
			a = m.M
			p = *(*int32)(unsafe.Add(a, uint32(b)+28))
			if 1 < uint32(p) {
				q = *(*int32)(unsafe.Add(a, uint32(b)+8))
				r = *(*int32)(unsafe.Add(a, uint32(b)+4))
				if r == 0 {
				} else {
					i = 0
					for {
						H = m.G1
						d = q + i*24
						e = *(*int32)(unsafe.Add(a, uint32(d)+12))
						I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[0])))
						if 0 < I {
							s = *(*int32)(unsafe.Add(a, uint32(e)))
							if 1073741823 < s {
							} else {
								t = s + -1
								*(*int32)(unsafe.Add(a, uint32(e))) = t
								if t != 0 {
								} else {
									m.Env.X_Py_Dealloc(m, e)
									a = m.M
								}
							}
						} else {
							Fn224(m, e)
							a = m.M
						}
						u = *(*int32)(unsafe.Add(a, uint32(d)+4))
						v = *(*int32)(unsafe.Add(a, uint32(d)+8))
						if v == 0 {
						} else {
							w = v
							f = u
							for {
								J = *(*int32)(unsafe.Add(a, uint32(f)))
								if J != 0 {
								} else {
									g = *(*int32)(unsafe.Add(a, uint32(f+4)))
									K = m.G1
									L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[0])))
									if 0 < L {
										x = *(*int32)(unsafe.Add(a, uint32(g)))
										if 1073741823 < x {
										} else {
											y = x + -1
											*(*int32)(unsafe.Add(a, uint32(g))) = y
											if y != 0 {
											} else {
												m.Env.X_Py_Dealloc(m, g)
												a = m.M
											}
										}
									} else {
										Fn224(m, g)
										a = m.M
									}
								}
								z = w + -1
								if z != 0 {
									w = z
									f = f + 16
									continue
								}
								break
								break
							}
						}
						N = *(*int32)(unsafe.Add(a, uint32(d)))
						if N == 0 {
						} else {
							m.Env.Free(m, u)
							a = m.M
						}
						A = i + 1
						if A != r {
							i = A
							continue
						}
						break
						break
					}
				}
				m.Env.Free(m, q)
				a = m.M
			} else {
				if p == 0 {
				} else {
					Fn507(m, b+4)
					a = m.M
				}
			}
			B = *(*int32)(unsafe.Add(a, uint32(b)+68))
			C = *(*int32)(unsafe.Add(a, uint32(B)))
			*(*int32)(unsafe.Add(a, uint32(B))) = C + -1
			if C != 1 {
			} else {
				Fn1372(m, b+68)
				a = m.M
			}
			D = h + 1
			if D != l {
				h = D
				continue
			}
			break
			break
		}
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if O == 0 {
	} else {
		m.Env.Free(m, k)
		a = m.M
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if P == 0 {
	} else {
		Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		m.Env.Free(m, Q)
		a = m.M
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if R == 0 {
	} else {
		S = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		m.Env.Free(m, S)
		a = m.M
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if j == 0 {
	} else {
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = E + -1
		if E != 1 {
		} else {
			Fn1372(m, l0+48)
			a = m.M
		}
	}
	return
}
func Fn1383(m *base.Module, l0 int32) {
	a := m.M
	var g, h, v, d, w, i, j, b, x, y, k, l, n, o, f, p int32
	var z, e, A, q, r, s, B, c, C, D, t, u, E, F int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h + -1
	if h != 1 {
	} else {
		Fn1372(m, l0+24)
		a = m.M
	}
	v = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[0])))
	if 0 < w {
		i = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = j
			if j != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	} else {
		Fn224(m, d)
		a = m.M
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if b == 0 {
	} else {
		x = m.G1
		y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[0])))
		if 0 < y {
			k = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < k {
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = l
				if l != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, b)
					a = m.M
				}
			}
		} else {
			Fn224(m, b)
			a = m.M
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o == 0 {
	} else {
		f = n
		p = o
		for {
			z = m.G1
			e = *(*int32)(unsafe.Add(a, uint32(f)))
			A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[0])))
			if 0 < A {
				q = *(*int32)(unsafe.Add(a, uint32(e)))
				if 1073741823 < q {
				} else {
					r = q + -1
					*(*int32)(unsafe.Add(a, uint32(e))) = r
					if r != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, e)
						a = m.M
					}
				}
			} else {
				Fn224(m, e)
				a = m.M
			}
			s = p + -1
			if s != 0 {
				f = f + 4
				p = s
				continue
			}
			break
			break
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B == 0 {
	} else {
		m.Env.Free(m, n)
		a = m.M
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if c == 0 {
	} else {
		C = m.G1
		D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[0])))
		if 0 < D {
			t = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < t {
			} else {
				u = t + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = u
				if u != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
				}
			}
		} else {
			Fn224(m, c)
			a = m.M
		}
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if E == 0 {
	} else {
		F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		m.Env.Free(m, F)
		a = m.M
	}
	return
}
func Fn1384(m *base.Module, l0 int32) {
	a := m.M
	var G, c, H, k, l, n, o, i, I, b, d, J, p, q, r, s int32
	var t, j, K, e, f, L, u, v, w, x, y, g, N, h, O, P int32
	var z, A, B, Q, C, D, E, F, R, S, T int32
	G = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[0])))
	if 0 < H {
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	} else {
		Fn224(m, c)
		a = m.M
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o == 0 {
	} else {
		i = 0
		for {
			I = m.G1
			b = n + i*72
			d = *(*int32)(unsafe.Add(a, uint32(b)+56))
			J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[0])))
			if 0 < J {
				p = *(*int32)(unsafe.Add(a, uint32(d)))
				if 1073741823 < p {
				} else {
					q = p + -1
					*(*int32)(unsafe.Add(a, uint32(d))) = q
					if q != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, d)
						a = m.M
					}
				}
			} else {
				Fn224(m, d)
				a = m.M
			}
			Fn507(m, b+32)
			a = m.M
			r = *(*int32)(unsafe.Add(a, uint32(b)+28))
			if 1 < uint32(r) {
				s = *(*int32)(unsafe.Add(a, uint32(b)+8))
				t = *(*int32)(unsafe.Add(a, uint32(b)+4))
				if t == 0 {
				} else {
					j = 0
					for {
						K = m.G1
						e = s + j*24
						f = *(*int32)(unsafe.Add(a, uint32(e)+12))
						L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[0])))
						if 0 < L {
							u = *(*int32)(unsafe.Add(a, uint32(f)))
							if 1073741823 < u {
							} else {
								v = u + -1
								*(*int32)(unsafe.Add(a, uint32(f))) = v
								if v != 0 {
								} else {
									m.Env.X_Py_Dealloc(m, f)
									a = m.M
								}
							}
						} else {
							Fn224(m, f)
							a = m.M
						}
						w = *(*int32)(unsafe.Add(a, uint32(e)+4))
						x = *(*int32)(unsafe.Add(a, uint32(e)+8))
						if x == 0 {
						} else {
							y = x
							g = w
							for {
								N = *(*int32)(unsafe.Add(a, uint32(g)))
								if N != 0 {
								} else {
									h = *(*int32)(unsafe.Add(a, uint32(g+4)))
									O = m.G1
									P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[0])))
									if 0 < P {
										z = *(*int32)(unsafe.Add(a, uint32(h)))
										if 1073741823 < z {
										} else {
											A = z + -1
											*(*int32)(unsafe.Add(a, uint32(h))) = A
											if A != 0 {
											} else {
												m.Env.X_Py_Dealloc(m, h)
												a = m.M
											}
										}
									} else {
										Fn224(m, h)
										a = m.M
									}
								}
								B = y + -1
								if B != 0 {
									y = B
									g = g + 16
									continue
								}
								break
								break
							}
						}
						Q = *(*int32)(unsafe.Add(a, uint32(e)))
						if Q == 0 {
						} else {
							m.Env.Free(m, w)
							a = m.M
						}
						C = j + 1
						if C != t {
							j = C
							continue
						}
						break
						break
					}
				}
				m.Env.Free(m, s)
				a = m.M
			} else {
				if r == 0 {
				} else {
					Fn507(m, b+4)
					a = m.M
				}
			}
			D = *(*int32)(unsafe.Add(a, uint32(b)+68))
			E = *(*int32)(unsafe.Add(a, uint32(D)))
			*(*int32)(unsafe.Add(a, uint32(D))) = E + -1
			if E != 1 {
			} else {
				Fn1372(m, b+68)
				a = m.M
			}
			F = i + 1
			if F != o {
				i = F
				continue
			}
			break
			break
		}
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if R == 0 {
	} else {
		m.Env.Free(m, n)
		a = m.M
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if S == 0 {
	} else {
		T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		m.Env.Free(m, T)
		a = m.M
	}
	return
}
func Fn1390(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, f, g, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
	} else {
		e = d
		b = c
		for {
			f = *(*int32)(unsafe.Add(a, uint32(b)))
			g = *(*int32)(unsafe.Add(a, uint32(f)))
			*(*int32)(unsafe.Add(a, uint32(f))) = g + -1
			if g != 1 {
			} else {
				Fn1372(m, b)
				a = m.M
			}
			h = e + -1
			if h != 0 {
				e = h
				b = b + 4
				continue
			}
			break
			break
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
	} else {
		m.Env.Free(m, c)
		a = m.M
	}
	return
}
func Fn1391(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -1
	if c != 1 {
	} else {
		Fn1372(m, l0+28)
		a = m.M
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e + -1
	if e != 1 {
	} else {
		Fn1372(m, l0+32)
		a = m.M
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		m.Env.Free(m, g)
		a = m.M
	}
	return
}
func Fn1392(m *base.Module, l0 int32) {
	a := m.M
	var e, f, o, c, p, g, q, h, r, i, s, d, j, k, t, u int32
	var b, v, w, l, n int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f + -1
	if f != 1 {
		goto e
	}
	Fn1372(m, l0+12)
	a = m.M
e:
	o = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[0])))
	if 0 < p {
		goto f
	}
	Fn224(m, c)
	a = m.M
c:
	r = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[0])))
	if 0 < s {
		d = i
		goto d
	}
	Fn224(m, i)
	a = m.M
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.Env.Free(m, u)
	a = m.M
g:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if b == 0 {
		goto a
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[0])))
	if 0 < w {
		goto h
	}
	Fn224(m, b)
	a = m.M
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
f:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(g < 1073741824) {
		q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		d = q
		goto d
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
a:
	return
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn1394(m *base.Module, l0 int32) {
	a := m.M
	var i, b, j, d, e, f, g, c, h, k, l int32
	i = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
	if 0 < j {
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	} else {
		Fn224(m, b)
		a = m.M
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g + -1
	if g != 1 {
	} else {
		Fn1372(m, l0+16)
		a = m.M
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = h + -1
		if h != 1 {
		} else {
			Fn1372(m, l0+20)
			a = m.M
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.Env.Free(m, l)
		a = m.M
	}
	return
}
func Fn1398(m *base.Module, l0 int32) {
	a := m.M
	var n, o, i, K, b, d, L, p, q, c, N, O, r, s, t, u int32
	var P, v, w, x, j, Q, e, f, R, y, z, A, B, g, C, S int32
	var h, T, U, D, E, F, V, G, H, W, k, I, l, J int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o == 0 {
	} else {
		i = 0
		for {
			K = m.G1
			b = n + i*80
			d = *(*int32)(unsafe.Add(a, uint32(b)+56))
			L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[0])))
			if 0 < L {
				p = *(*int32)(unsafe.Add(a, uint32(d)))
				if 1073741823 < p {
				} else {
					q = p + -1
					*(*int32)(unsafe.Add(a, uint32(d))) = q
					if q != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, d)
						a = m.M
					}
				}
			} else {
				Fn224(m, d)
				a = m.M
			}
			c = *(*int32)(unsafe.Add(a, uint32(b)+72))
			if c == 0 {
			} else {
				N = m.G1
				O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[0])))
				if 0 < O {
					r = *(*int32)(unsafe.Add(a, uint32(c)))
					if 1073741823 < r {
					} else {
						s = r + -1
						*(*int32)(unsafe.Add(a, uint32(c))) = s
						if s != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, c)
							a = m.M
						}
					}
				} else {
					Fn224(m, c)
					a = m.M
				}
			}
			t = *(*int32)(unsafe.Add(a, uint32(b)+68))
			u = *(*int32)(unsafe.Add(a, uint32(t)))
			*(*int32)(unsafe.Add(a, uint32(t))) = u + -1
			if u != 1 {
			} else {
				Fn1372(m, b+68)
				a = m.M
			}
			P = *(*int32)(unsafe.Add(a, uint32(b)))
			if P == 2 {
			} else {
				Fn507(m, b+32)
				a = m.M
				v = *(*int32)(unsafe.Add(a, uint32(b)+28))
				if 1 < uint32(v) {
					w = *(*int32)(unsafe.Add(a, uint32(b)+8))
					x = *(*int32)(unsafe.Add(a, uint32(b)+4))
					if x == 0 {
					} else {
						j = 0
						for {
							Q = m.G1
							e = w + j*24
							f = *(*int32)(unsafe.Add(a, uint32(e)+12))
							R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[0])))
							if 0 < R {
								y = *(*int32)(unsafe.Add(a, uint32(f)))
								if 1073741823 < y {
								} else {
									z = y + -1
									*(*int32)(unsafe.Add(a, uint32(f))) = z
									if z != 0 {
									} else {
										m.Env.X_Py_Dealloc(m, f)
										a = m.M
									}
								}
							} else {
								Fn224(m, f)
								a = m.M
							}
							A = *(*int32)(unsafe.Add(a, uint32(e)+4))
							B = *(*int32)(unsafe.Add(a, uint32(e)+8))
							if B == 0 {
							} else {
								g = A
								C = B
								for {
									S = *(*int32)(unsafe.Add(a, uint32(g)))
									if S != 0 {
									} else {
										h = *(*int32)(unsafe.Add(a, uint32(g+4)))
										T = m.G1
										U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[0])))
										if 0 < U {
											D = *(*int32)(unsafe.Add(a, uint32(h)))
											if 1073741823 < D {
											} else {
												E = D + -1
												*(*int32)(unsafe.Add(a, uint32(h))) = E
												if E != 0 {
												} else {
													m.Env.X_Py_Dealloc(m, h)
													a = m.M
												}
											}
										} else {
											Fn224(m, h)
											a = m.M
										}
									}
									F = C + -1
									if F != 0 {
										g = g + 16
										C = F
										continue
									}
									break
									break
								}
							}
							V = *(*int32)(unsafe.Add(a, uint32(e)))
							if V == 0 {
							} else {
								m.Env.Free(m, A)
								a = m.M
							}
							G = j + 1
							if G != x {
								j = G
								continue
							}
							break
							break
						}
					}
					m.Env.Free(m, w)
					a = m.M
				} else {
					if v == 0 {
					} else {
						Fn507(m, b+4)
						a = m.M
					}
				}
			}
			H = i + 1
			if H != o {
				i = H
				continue
			}
			break
			break
		}
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if W == 0 {
	} else {
		m.Env.Free(m, n)
		a = m.M
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 0 {
	} else {
		I = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = I + -1
		if I != 1 {
		} else {
			Fn1372(m, l0+16)
			a = m.M
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l == 0 {
	} else {
		J = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l))) = J + -1
		if J != 1 {
		} else {
			Fn1372(m, l0+20)
			a = m.M
		}
	}
	return
}
func Fn1399(m *base.Module, l0 int32) {
	a := m.M
	var j, k, h, D, b, c, E, l, n, o, p, q, i, F, d, e int32
	var G, r, s, t, u, v, f, H, g, I, J, w, x, y, K, z int32
	var A, B, C, L int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k == 0 {
	} else {
		h = 0
		for {
			D = m.G1
			b = j + h*76
			c = *(*int32)(unsafe.Add(a, uint32(b)+56))
			E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[0])))
			if 0 < E {
				l = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < l {
				} else {
					n = l + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = n
					if n != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			} else {
				Fn224(m, c)
				a = m.M
			}
			Fn507(m, b+32)
			a = m.M
			o = *(*int32)(unsafe.Add(a, uint32(b)+28))
			if 1 < uint32(o) {
				p = *(*int32)(unsafe.Add(a, uint32(b)+8))
				q = *(*int32)(unsafe.Add(a, uint32(b)+4))
				if q == 0 {
				} else {
					i = 0
					for {
						F = m.G1
						d = p + i*24
						e = *(*int32)(unsafe.Add(a, uint32(d)+12))
						G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[0])))
						if 0 < G {
							r = *(*int32)(unsafe.Add(a, uint32(e)))
							if 1073741823 < r {
							} else {
								s = r + -1
								*(*int32)(unsafe.Add(a, uint32(e))) = s
								if s != 0 {
								} else {
									m.Env.X_Py_Dealloc(m, e)
									a = m.M
								}
							}
						} else {
							Fn224(m, e)
							a = m.M
						}
						t = *(*int32)(unsafe.Add(a, uint32(d)+4))
						u = *(*int32)(unsafe.Add(a, uint32(d)+8))
						if u == 0 {
						} else {
							v = u
							f = t
							for {
								H = *(*int32)(unsafe.Add(a, uint32(f)))
								if H != 0 {
								} else {
									g = *(*int32)(unsafe.Add(a, uint32(f+4)))
									I = m.G1
									J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[0])))
									if 0 < J {
										w = *(*int32)(unsafe.Add(a, uint32(g)))
										if 1073741823 < w {
										} else {
											x = w + -1
											*(*int32)(unsafe.Add(a, uint32(g))) = x
											if x != 0 {
											} else {
												m.Env.X_Py_Dealloc(m, g)
												a = m.M
											}
										}
									} else {
										Fn224(m, g)
										a = m.M
									}
								}
								y = v + -1
								if y != 0 {
									v = y
									f = f + 16
									continue
								}
								break
								break
							}
						}
						K = *(*int32)(unsafe.Add(a, uint32(d)))
						if K == 0 {
						} else {
							m.Env.Free(m, t)
							a = m.M
						}
						z = i + 1
						if z != q {
							i = z
							continue
						}
						break
						break
					}
				}
				m.Env.Free(m, p)
				a = m.M
			} else {
				if o == 0 {
				} else {
					Fn507(m, b+4)
					a = m.M
				}
			}
			A = *(*int32)(unsafe.Add(a, uint32(b)+68))
			B = *(*int32)(unsafe.Add(a, uint32(A)))
			*(*int32)(unsafe.Add(a, uint32(A))) = B + -1
			if B != 1 {
			} else {
				Fn1372(m, b+68)
				a = m.M
			}
			C = h + 1
			if C != k {
				h = C
				continue
			}
			break
			break
		}
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L == 0 {
	} else {
		m.Env.Free(m, j)
		a = m.M
	}
	return
}
func Fn1400(m *base.Module, l0 int32) {
	a := m.M
	var c, d, g, h, i, b, j, e, f int32
	Fn495(m, l0+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d + -1
	if d != 1 {
	} else {
		Fn1372(m, l0+20)
		a = m.M
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.Env.Free(m, h)
		a = m.M
	}
	i = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
	if 0 < j {
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		return
	}
	Fn224(m, b)
	a = m.M
	return
}
func Fn1401(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -1
	if c != 1 {
	} else {
		Fn1372(m, l0+12)
		a = m.M
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e + -1
	if e != 1 {
	} else {
		Fn1372(m, l0+16)
		a = m.M
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.Env.Free(m, g)
		a = m.M
	}
	return
}
func Fn1402(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -1
	if c != 1 {
	} else {
		Fn1372(m, l0+40)
		a = m.M
	}
	Fn1406(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if d == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
		m.Env.Free(m, e)
		a = m.M
	}
	return
}
func Fn1405(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -1
	if c != 1 {
	} else {
		Fn1372(m, l0+12)
		a = m.M
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e + -1
	if e != 1 {
	} else {
		Fn1372(m, l0+16)
		a = m.M
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.Env.Free(m, g)
		a = m.M
	}
	return
}
func Fn1952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var fP, ou, b, fQ, h1, ov, h2, h3, ow, h4, ox, oy, h5, I, h6, h7 int32
	var h8, h9, oz, ia, oA, oB, ae, fR, ib, fS, ic, fT, oC, oD, oE, id int32
	var oF, de, ie, ig, aq, eh, oG, oH, oI, oJ, oK, ei, ih, oL, ii, N int32
	var oM, oN, ej, ij, oO, df, ek, fU, oP, fV, ik, oQ, oR, il, im, dv int32
	var el, oS, oT, oU, oV, oW, em, in, oX, io, O, oY, ip, dw, dx, dy int32
	var dg, iq, oZ, o0, ir, is, o1, it, en, iu, iv, af, eo, iw, ix, o2 int32
	var o3, o4, o5, iy, iz, J, aP, cz, F, o6, iA, fW, ep, o7, iB, fX int32
	var iC, eq, iD, er, dz, o8, o9, iE, pa, fY, pb, pc, pd, iF, pe, cA int32
	var pf, pg, iG, iH, iI, iJ, fZ, iK, ph, iL, iM, iN, f0, dA, es, f1 int32
	var f2, iO, iP, et, bz, f3, ag, iQ, iR, aQ, f4, bA, eu, bB, A, ah int32
	var ev, pi, iS, ew, iT, f5, iU, iV, pj, pk, iW, f6, iX, pl, iY, iZ int32
	var pm, i0, pn, dB, i1, f7, po, pp, pq, i2, pr, i3, ps, i4, f8, f9 int32
	var pt, pu, pv, dC, dD, dh, ga, ar, pw, px, py, i5, di, pz, dE, i6 int32
	var i7, pA, i8, dF, dG, gb, i9, pB, ja, jb, pC, pD, jc, pE, pF, pG int32
	var pH, pI, jd, ex, pJ, pK, pL, pM, R, gc, je, gd, pN, jf, ey, ge int32
	var pO, pP, pQ, jg, jh, ji, S, jj, ez, pR, pS, pT, jk, gf, eA, pU int32
	var cB, gg, jl, pV, jm, gh, pW, pX, pY, pZ, p0, eB, jn, dj, jo, jp int32
	var gi, p1, eC, p2, cC, gj, jq, p3, jr, gk, p4, p5, p6, p7, gl, p8 int32
	var js, gm, p9, qa, jt, ju, qb, qc, qd, qe, jv, jw, T, jx, jy, qf int32
	var qg, qh, gn, qi, eD, qj, cD, gp, jz, qk, jA, gq, ql, qm, qn, qo int32
	var gr, qp, jB, gs, dk, eE, jC, jD, jE, jF, aR, qq, jG, jH, qr, qs int32
	var qt, qu, jI, qv, qw, qx, qy, jJ, qz, jK, qA, qB, jL, jM, qC, qD int32
	var eF, jN, jO, jP, U, jQ, jR, qE, gt, qF, eG, qG, cE, gu, jS, qH int32
	var jT, gv, qI, qJ, qK, qL, jU, qM, as, qN, jV, eH, jW, jX, jY, gw int32
	var jZ, gx, j0, j1, dH, gy, qO, eI, qP, cF, gz, j2, qQ, j3, gA, qR int32
	var qS, qT, qU, qV, at, qW, qX, qY, j4, j5, eJ, dI, gB, qZ, q0, j6 int32
	var eK, j7, j8, q1, eL, dJ, j9, eM, q2, ka, gC, kb, q3, dK, gD, kc int32
	var q4, kd, au, dL, ke, dM, dl, kf, q5, kg, q6, bC, q7, gE, q8, q9 int32
	var y, kh, E, ki, B, ab, gF, dm, ra, dn, do, kj, rb, gG, kk, kl int32
	var km, kn, gH, ko, kp, rc, rd, kq, kr, re, ks, kt, gI, V, ku, eN int32
	var rf, kv, kw, kx, gJ, eO, rg, cG, gK, ky, rh, kz, gL, ri, rj, rk int32
	var rl, rm, kA, eP, kB, kC, kD, dN, gM, rn, eQ, ro, cH, gN, kE, rp int32
	var kF, gO, rq, rr, rs, rt, gP, ru, kG, gQ, bD, bE, kH, kI, kJ, kK int32
	var P, ac, kL, kM, kN, kO, eR, dO, eS, rv, eT, rw, cI, gR, kP, rx int32
	var kQ, gS, ry, rz, rA, rB, rC, ai, kR, rD, rE, kS, rF, gT, rG, rH int32
	var rI, kT, rJ, eU, rK, rL, eV, kU, rM, kV, kW, rN, kX, eW, rO, rP int32
	var kY, rQ, kZ, rR, rS, rT, aj, eX, k0, k1, gU, k2, k3, rU, rV, rW int32
	var k4, k5, eY, rX, rY, rZ, r0, eZ, r1, r2, r3, r4, bF, dp, r5, r6 int32
	var k6, e0, r7, gV, e1, aS, k7, k8, k9, r8, r9, sa, sb, e2, sc, la int32
	var lb, bG, sd, lc, dP, se, e3, e4, ld, le, lf, e5, sf, gW, gX, gY int32
	var W, lg, sg, lh, gZ, sh, e6, si, cJ, g0, li, sj, lj, g1, sk, sl int32
	var sm, sn, g2, so, g3, g4, g5, e7, e8, lk, ll, lm, sp, sq, sr, ss int32
	var ln, lo, cK, cL, cM, lp, lq, dQ, dR, dS, aT, aU, aV, lr, ls, lt int32
	var lu, g6, lv, lw, lx, g7, ly, lz, lA, lB, lC, lD, av, aw, lE, lF int32
	var lG, lH, lI, lJ, lK, lL, dT, dU, st, lM, su, lN, sv, bH, sw, sx int32
	var lO, sy, sz, sA, lP, lQ, sB, sC, sD, lR, lS, sE, lT, lU, lV, sF int32
	var sG, sH, sI, sJ, cN, cO, cP, sK, sL, g8, e9, sM, sN, sO, sP, sQ int32
	var fa, lW, sR, lX, Q, sS, g9, sT, sU, sV, lY, lZ, l4, l5, sW, sX int32
	var l6, fb, ha, l7, l8, ax, dV, l9, aW, aX, ay, hb, G, z, sY, hc int32
	var hd, fc, dq, ma, mb, he, mc, md, C, D, X, hf, sZ, me, hg, mf int32
	var Y, mg, fd, s0, mh, hh, fe, hi, ff, fg, s1, cQ, hj, mi, s2, mj int32
	var hk, s3, s4, s5, s6, s7, mk, fh, hl, ml, mm, mn, dW, hm, s8, fi int32
	var s9, cR, hn, mo, ta, mp, ho, tb, tc, td, te, hp, tf, mq, hq, hr int32
	var tg, th, ti, dr, ds, mr, tj, tk, tl, tm, tn, ms, mt, bI, bJ, bK int32
	var mu, mv, mw, mx, K, ad, my, mz, mA, mB, dX, dY, fj, to, fk, tp int32
	var cS, hs, mC, tq, mD, ht, tr, ts, tt, tu, tv, ak, mE, tw, tx, mF int32
	var ty, hu, tz, tA, tB, mG, tC, fl, tD, tE, fm, mH, tF, mI, mJ, tG int32
	var fn, mK, tH, tI, mL, tJ, mM, tK, tL, tM, al, fo, mN, mO, hv, dZ int32
	var mP, tN, tO, tP, mQ, mR, mS, mT, tQ, tR, tS, tT, tU, tV, dt, tW int32
	var tX, mU, bL, tY, hw, fp, aY, aZ, mV, mW, mX, tZ, t0, t1, mY, fq int32
	var t2, hx, fr, bM, bN, t3, mZ, d0, t4, fs, ft, m0, m1, m2, m3, hy int32
	var fu, t5, hz, hA, hB, Z, hC, t6, m4, fv, t7, fw, t8, cT, hD, m5 int32
	var t9, m6, hE, ua, ub, uc, ud, hF, ue, hG, hH, hI, hJ, fx, fy, fz int32
	var m7, m8, m9, na, nb, nc, uf, ug, uh, ui, nd, ne, nf, ng, cU, cV int32
	var cW, cX, cY, nh, ni, d1, d2, d3, d4, d5, bO, bP, bQ, bR, bS, nj int32
	var nk, nl, nm, az, aA, aB, nn, no, np, nq, nr, ns, nt, nu, nv, cZ int32
	var c0, c1, c2, c3, hK, nw, nx, ny, hL, nz, nA, nB, nC, nD, nE, nF int32
	var nG, c4, c5, c6, c7, c8, uj, c9, L, hM, hN, fA, uk, ul, nH, um int32
	var am, hO, nI, nJ, un, a0, an, uo, hP, nK, nL, fB, nM, nN, bT, d6 int32
	var nO, nP, nQ, up, H, hQ, nR, nS, uq, hR, nT, nU, fC, nV, nW, ao int32
	var aC, ur, us, ut, uu, uv, uw, ux, uy, uz, uA, uB, uC, uD, uE, uF int64
	var uG, uH, uI, uJ, uK, uL, uM, uN, uO, uP, uQ, uR, uS, uT, uU, uV int64
	var uW, uX, uY, uZ, u0, u1, u2, u3, d7, bU, u4, u5, u6, u7, da, nX int64
	var d8, d9, c, d, e, f, g, h, i, a1, bV, a2, fD, nY, a3, bW int64
	var nZ, a4, bX, aD, a5, fE, bY, fF, n0, a6, bZ, n1, a7, b0, aE, b1 int64
	var a8, b2, a9, b3, aF, b4, ba, b5, bb, b6, ap, b7, u8, u9, va, vb int64
	var vc, vd, hS, du, ve, vf, vg, vh, vi, vj, vk, vl, n2, vm, vn, vo int64
	var vp, vq, vr, vs, vt, vu, vv, vw, vx, vy, vz, vA, vB, vC, vD, vE int64
	var vF, vG, vH, vI, vJ, hT, vK, vL, vM, ea, vN, vO, vP, vQ, hU, vR int64
	var vS, vT, vU, vV, n3, n4, n5, n6, vW, vX, vY, vZ, v0, v1, v2, v3 int64
	var v4, v5, v6, v7, v8, v9, wa, wb, wc, wd, we, wf, wg, wh, wi, wj int64
	var wk, wl, wm, wn, wo, wp, n7, n8, n9, oa, wq, wr, ws, wt, wu, wv int64
	var ww, wx, wy, wz, wA, wB, wC, wD, wE, wF, wG, wH, wI, wJ, wK, wL int64
	var wM, wN, wO, wP, wQ, wR, wS, wT, wU, wV, wW, wX, wY, wZ, w0, hV int64
	var w1, w2, w3, w4, w5, w6, aa, w7, w8, w9, hW, xa, xb, xc, xd, xe int64
	var xf, xg, xh, xi, xj, xk, xl, xm, xn, xo, xp, xq, xr, xs, b8, xt int64
	var xu, xv, xw, xx, xy, xz, xA, xB, xC, xD, xE, xF, bc, eb, ec, j int64
	var k, l, n, o, p, q, bd, b9, be, fG, ob, bf, ca, oc, bg, cb int64
	var aG, fH, cc, fI, od, bh, cd, oe, bi, ce, aH, cf, bj, cg, bk, ch int64
	var aI, ci, bl, cj, bm, ck, aJ, cl, fJ, of, xG, xH, xI, xJ, xK, xL int64
	var xM, xN, xO, xP, db, xQ, xR, og, xS, xT, xU, xV, fK, xW, xX, xY int64
	var xZ, x0, x1, x2, x3, x4, x5, oh, dc, ed, bn, oi, aK, oj, ee, x6 int64
	var hX, x7, x8, x9, ya, yb, dd, yc, yd, ye, yf, yg, yh, yi, yj, yk int64
	var ok, yl, ym, hY, yn, yo, ol, yp, yq, yr, ys, yt, yu, yv, yw, yx int64
	var yy, yz, yA, yB, yC, yD, yE, yF, yG, yH, yI, yJ, yK, yL, yM, yN int64
	var yO, yP, yQ, yR, yS, yT, yU, yV, yW, yX, yY, bo, ef, eg, r, s int64
	var t, u, v, w, x, bp, cm, bq, fL, om, br, cn, on, bs, co, aL int64
	var fM, cp, fN, oo, bt, cq, op, bu, cr, aM, cs, bv, ct, bw, cu, aN int64
	var cv, bx, cw, by, cx, aO, cy, hZ, oq, yZ, y0, y1, y2, y3, y4, y5 int64
	var y6, y7, y8, y9, za, or, zb, zc, zd, fO, ze, zf, zg, zh, zi, zj int64
	var zk, zl, zm, zn, os, zo, zp, h0, zq, zr, zs, ot, zt, zu int64
	_, _, _ = rN, ti, tG
	fP = 0
	aC = 0
	ou = m.G0
	b = ou - 864
	m.G0 = b
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+12)))
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if h2 == 2 {
		goto bl
	}
	h3 = h2
bm:
	if h3&1 != 0 {
		goto bn
	}
	Fn1953(m, b+736, l2)
	a = m.M
bo:
	ur = *(*int64)(unsafe.Add(a, uint32(b)+740))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ur
	ow = *(*int32)(unsafe.Add(a, uint32(b)+748))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ow
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+736))
	if h4 == -1 {
		goto bp
	}
	us = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = us
	ut = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ut
	uu = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = uu
	ox = *(*int32)(unsafe.Add(a, uint32(b)+672))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ox
	uv = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = uv
	*(*int32)(unsafe.Add(a, uint32(l0))) = h4
	ao = b
a:
	m.G0 = ao + 864
	return
bn:
	Fn1954(m, b+736, l2)
	a = m.M
	goto bo
bl:
	h3 = ov
	goto bm
bp:
	uw = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = uw
	oy = *(*int32)(unsafe.Add(a, uint32(b)+672))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = oy
	h5 = m.Env.PyDict_New(m)
	a = m.M
	if h5 == 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h5
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if I != 0 {
		goto br
	}
	h8 = 8
bs:
	h9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h9
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h8
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	if oz == h9 {
		da = aC
		goto l
	}
	ia = *(*int32)(unsafe.Add(a, uint32(b)+12))
	oA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch oA {
	default:
	case 1:
		goto bt
	case 2:
		da = aC
		goto l
	}
	oB = *(*int32)(unsafe.Add(a, uint32(ia)))
	ae = m.Env.PyDict_Keys(m, oB)
	a = m.M
	if ae == 0 {
		goto bu
	}
	fR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741824 <= fR {
		fS = fR
		goto bv
	}
	ib = fR + 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ib
	fS = ib
bv:
	ic = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if ic != 0 {
		goto bw
	}
	df = 0
	ek = fS
ab:
	if 1073741823 < ek {
		af = df
		bU = aC
		goto m
	}
	fU = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fU
	if fU != 0 {
		fV = fU
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	oP = *(*int32)(unsafe.Add(a, uint32(ae)))
	fV = oP
bx:
	if 1073741823 < fV {
		af = df
		bU = aC
		goto m
	}
	ik = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ik
	if ik != 0 {
		af = df
		bU = aC
		goto m
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	af = df
	bU = aC
m:
	if af != 0 {
		goto by
	}
	da = bU
l:
	J = -1
	nX = da
	aP = fP
	cz = fP
	F = fP
bz:
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+18)))
	if iA == 2 {
		goto bA
	}
	fW = iA
bB:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+31)))
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+17)))
	if iB == 2 {
		goto bC
	}
	fX = iB
bD:
	if fX&3 == 2 {
		goto ac
	}
	iC = 1
	if fX&iC != 0 {
		goto ac
	}
	if fW&1 != 0 {
		er = iC
		goto ad
	}
	eq = m.Env.Malloc(m, int32(8))
	a = m.M
	if eq != 0 {
		goto bE
	}
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	iy = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < iy {
		da = aC
		goto l
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = iz
	if iz != 0 {
		da = aC
		goto l
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	da = aC
	goto l
bF:
	Fn193(m, el)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	Fn1312(m, b+736, af)
	a = m.M
	iw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iw {
		goto af
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ix
	if ix != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
af:
	o2 = *(*int32)(unsafe.Add(a, uint32(b)+748))
	o3 = *(*int32)(unsafe.Add(a, uint32(b)+744))
	o4 = *(*int32)(unsafe.Add(a, uint32(b)+740))
	o5 = *(*int32)(unsafe.Add(a, uint32(b)+736))
	J = o5
	nX = bU
	aP = o2
	cz = o3
	F = o4
	goto bz
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = 1
	eo = b + 744
	u4 = *(*int64)(unsafe.Add(a, uint32(eo)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = u4
	u5 = *(*int64)(unsafe.Add(a, uint32(eo)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = u5
	u6 = *(*int64)(unsafe.Add(a, uint32(eo)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = u6
	u7 = *(*int64)(unsafe.Add(a, uint32(eo)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = u7
	Fn437(m, b+592)
	a = m.M
	goto ae
bG:
	Fn189(m, b+744)
	a = m.M
	goto ag
ah:
	il = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < il {
		goto ai
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = im
	if im != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
ai:
	if aq != 0 {
		goto bH
	}
	Fn437(m, b+664)
	a = m.M
	da = aC
	goto l
bI:
	Fn193(m, eh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	oR = m.G1
	Fn167(m, oR+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	Fn194(m, 8, h6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	oQ = m.G1
	Fn167(m, oQ+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	h6 = I * 72
	h7 = m.Env.Malloc(m, h6)
	a = m.M
	if h7 == 0 {
		goto bJ
	}
	h8 = h7
	goto bs
bw:
	oN = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(oN+ic<<2+-4)))
	ij = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < ij {
		df = ej
		ek = fS
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = ij + 1
	oO = *(*int32)(unsafe.Add(a, uint32(ae)))
	df = ej
	ek = oO
	goto ab
bt:
	fT = m.G1
	ux = *(*int64)(unsafe.Add(a, uint32(fT)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+740)) = ux
	oC = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = b + 863
	if oC != 2 {
		goto bK
	}
	id = fT + 509580
bL:
	oF = *(*int32)(unsafe.Add(a, uint32(ia)))
	de = *(*int32)(unsafe.Add(a, uint32(id)))
	ie = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < ie {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = ie + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = oF
	ig = 0
	aq = m.Env.PyObject_VectorcallMethod(m, de, b+736, int32(-2147483647), ig)
	a = m.M
	if aq == ig {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = aq
	goto ah
bK:
	oD = m.G1
	oE = Fn272(m, oD+509576, b+736)
	a = m.M
	id = oE
	goto bL
bN:
	eh = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if eh == 0 {
		goto bO
	}
	oG = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	oI = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[25])))
	if oI == 2 {
		goto bP
	}
	Fn187(m, b+863)
	a = m.M
bP:
	oJ = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[26])))
	if oH == oK {
		goto bI
	}
	ei = b + 744
	ih = 0
	oL = m.G0
	ii = 48
	N = oL - ii
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = eh
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(N)+8)) = uint8(ih)
	*(*uint8)(unsafe.Add(a, uint32(N)+36)) = uint8(ih)
	oM = 1
	*(*uint8)(unsafe.Add(a, uint32(N)+47)) = uint8(oM)
	Fn3039(m, N+36, N+47)
	a = m.M
	uy = *(*int64)(unsafe.Add(a, uint32(N)+32))
	*(*int64)(unsafe.Add(a, uint32(ei)+24)) = uy
	uz = *(*int64)(unsafe.Add(a, uint32(N)+24))
	*(*int64)(unsafe.Add(a, uint32(ei)+16)) = uz
	uA = *(*int64)(unsafe.Add(a, uint32(N)+16))
	*(*int64)(unsafe.Add(a, uint32(ei)+8)) = uA
	uB = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(ei))) = uB
	m.G0 = N + ii
	uC = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = uC
	uD = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = uD
	uE = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = uE
	uF = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = uF
bQ:
	uG = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = uG
	uH = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = uH
	uI = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = uI
	uJ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = uJ
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = 1
	goto ah
bO:
	Fn189(m, b+544)
	a = m.M
	goto bQ
bH:
	dv = m.Env.PyObject_GetIter(m, aq)
	a = m.M
	if dv != 0 {
		goto bR
	}
	el = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if el == 0 {
		goto bG
	}
	oS = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(el)+4))
	oU = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[25])))
	if oU == 2 {
		goto bS
	}
	Fn187(m, b+863)
	a = m.M
bS:
	oV = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[26])))
	if oT == oW {
		goto bF
	}
	em = b + 744
	in = 0
	oX = m.G0
	io = 48
	O = oX - io
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+32)) = el
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(O)+8)) = uint8(in)
	*(*uint8)(unsafe.Add(a, uint32(O)+36)) = uint8(in)
	oY = 1
	*(*uint8)(unsafe.Add(a, uint32(O)+47)) = uint8(oY)
	Fn3039(m, O+36, O+47)
	a = m.M
	uK = *(*int64)(unsafe.Add(a, uint32(O)+32))
	*(*int64)(unsafe.Add(a, uint32(em)+24)) = uK
	uL = *(*int64)(unsafe.Add(a, uint32(O)+24))
	*(*int64)(unsafe.Add(a, uint32(em)+16)) = uL
	uM = *(*int64)(unsafe.Add(a, uint32(O)+16))
	*(*int64)(unsafe.Add(a, uint32(em)+8)) = uM
	uN = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(em))) = uN
	m.G0 = O + io
	goto ag
bR:
	ip = 4
	dw = b + 664 | ip
	dx = b + 736 | ip
	dy = b + 776
	dg = 2
bT:
	Fn297(m, b+664, dv)
	a = m.M
	iq = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if iq == 2 {
		goto bU
	}
	uO = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(dx))) = uO
	uP = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(dx)+8)) = uP
	uQ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(dx)+16)) = uQ
	uR = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(dx)+24)) = uR
	oZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(dx)+32)) = oZ
	uS = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(dy))) = uS
	uT = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(dy)+8)) = uT
	uU = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(dy)+16)) = uU
	uV = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(dy)+24)) = uV
	uW = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(dy)+32)) = uW
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = dg
	o0 = *(*int32)(unsafe.Add(a, uint32(dw)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o0
	uX = *(*int64)(unsafe.Add(a, uint32(dw)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = uX
	uY = *(*int64)(unsafe.Add(a, uint32(dw)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = uY
	uZ = *(*int64)(unsafe.Add(a, uint32(dw)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = uZ
	u0 = *(*int64)(unsafe.Add(a, uint32(dw)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u0
	if dg == 2 {
		goto bV
	}
	Fn437(m, b+736)
	a = m.M
bV:
	dg = iq
	goto bT
bU:
	ir = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < ir {
		goto aj
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = is
	if is != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
aj:
	if dg == 2 {
		goto ae
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = o1
	u1 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+508)) = u1
	u2 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+500)) = u2
	u3 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+492)) = u3
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = dg
	it = dg & 1
	if it == 0 {
		goto bW
	}
	Fn437(m, b+480)
	a = m.M
bW:
	if it != 0 {
		goto bX
	}
	en = base.I32_wrap_i64(d7)
bY:
	iu = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < iu {
		af = en
		bU = d7
		goto m
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = iv
	if iv != 0 {
		af = en
		bU = d7
		goto m
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	af = en
	bU = d7
	goto m
bX:
	en = 0
	goto bY
bA:
	fW = o6
	goto bB
b:
	Fn1266(m, H+28)
	a = m.M
	hQ = *(*int32)(unsafe.Add(a, uint32(H)+24))
	nR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < nR {
		goto ak
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = nS
	if nS != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
ak:
	uq = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(uq) < 2 {
		ao = H
		goto a
	}
	hR = *(*int32)(unsafe.Add(a, uint32(H)+16))
	nT = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < nT {
		goto al
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(hR))) = nU
	if nU != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, hR)
	a = m.M
al:
	fC = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if fC == 0 {
		ao = H
		goto a
	}
	nV = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < nV {
		ao = H
		goto a
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = nW
	if nW != 0 {
		ao = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
	ao = H
	goto a
M:
	qZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if qZ != 1 {
		goto bZ
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	j6 = q0
b0:
	*(*uint8)(unsafe.Add(a, uint32(l3)+36)) = uint8(iN)
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = j6 + gB
	eK = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = iM
	if eK == 0 {
		goto N
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < j7 {
		goto N
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = j8
	if j8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
N:
	q1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if q1 == 0 {
		goto b1
	}
	w1 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = w1
	w2 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w2
	w3 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = w3
	w4 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = w4
	w5 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = w5
	w6 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = w6
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = J
	eL = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	dJ = eL + 8
	if eL != 0 {
		goto b2
	}
	j9 = 0
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = j9
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = b + 28
	*(*uint8)(unsafe.Add(a, uint32(b)+433)) = uint8(ep)
	*(*uint8)(unsafe.Add(a, uint32(b)+432)) = uint8(dz)
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = dA
	eM = b + 360
	q2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch q2 {
	default:
	case 1:
		goto b4
	case 2:
		goto b5
	}
	ka = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gC = *(*int32)(unsafe.Add(a, uint32(ka)))
	kb = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741824 <= kb {
		dK = gC
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(gC))) = kb + 1
	q3 = *(*int32)(unsafe.Add(a, uint32(ka)))
	dK = q3
b6:
	gD = *(*int32)(unsafe.Add(a, uint32(dK)+8))
	kc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = kc
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = gD
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = gD
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = kc
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dK
	q4 = *(*int32)(unsafe.Add(a, uint32(dK)+8))
	if gD != q4 {
		goto am
	}
	kd = b + 724
	au = b + 752
	dL = b + 744
	ke = b + 652
	dM = eJ
	dl = dI
	kf = dK
	aa = hV
b7:
	q5 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if q5 != -1 {
		goto b8
	}
	kg = m.G1
	q6 = m.G0
	bC = q6 - 32
	m.G0 = bC
	*(*int32)(unsafe.Add(a, uint32(bC)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = kg + 50028
	q7 = 1
	*(*uint16)(unsafe.Add(a, uint32(bC)+28)) = uint16(q7)
	*(*int32)(unsafe.Add(a, uint32(bC)+24)) = kg + 495412
	*(*int32)(unsafe.Add(a, uint32(bC)+20)) = bC + 12
	Fn2771(m, bC+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	switch J {
	case 0:
		goto b9
	case 1:
		goto ca
	default:
		H = b
		goto b
	}
an:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	iK = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741824 <= iK {
		iL = fZ
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = iK + 1
	ph = *(*int32)(unsafe.Add(a, uint32(b)+24))
	iL = ph
cb:
	iM = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = iL
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+36)))
	f0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+36)) = uint8(f0)
	dA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if I == f0 {
		eJ = fQ
		dI = h1
		hV = hS
		gB = f0
		goto M
	}
	es = dA + I*76
	f1 = 1
	f2 = base.B2i32(uint32(f1) < uint32(er))
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	iP = 0
	et = b + 488
	bz = b + 752
	f3 = 4
	ag = b + 592 | f3
	iQ = b + 724
	iR = b + 180
	aQ = b + 744
	f4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	bA = b + 484
	eu = b + 672
	bB = b + 600
	A = dA
	du = hS
	ah = iP
ao:
	ev = *(*int32)(unsafe.Add(a, uint32(A)+28))
	if uint32(ev) < 2 {
		iS = ev
		goto cc
	}
	pi = *(*int32)(unsafe.Add(a, uint32(A)+4))
	iS = pi
cc:
	ew = A + 76
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 1
	iT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iT
	f5 = A + 32
	if iS != 0 {
		goto cd
	}
	iU = f5
ce:
	if er&f1 != 0 {
		goto cf
	}
	iV = iU
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = iV
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	if uint32(f1) < uint32(er) {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	i0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i0
	pn = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if pn == i0 {
		goto n
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	i1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i1
	if dB == i1 {
		goto n
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	po = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch po {
	default:
	case 1:
		goto ci
	case 2:
		goto cj
	}
	pp = *(*int32)(unsafe.Add(a, uint32(f7)))
	Fn610(m, b+664, dB, pp)
	a = m.M
	pq = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if pq != 0 {
		goto ck
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+668))
	if i2 == 0 {
		goto n
	}
	dC = -1
	dD = i2
	ea = du
C:
	vN = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = vN
	vO = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = vO
	vP = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = vP
	vQ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = vQ
	dh = dB
	ga = dC
	ar = dD
	hU = ea
cl:
	vR = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(et)+24)) = vR
	vS = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(et)+16)) = vS
	vT = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(et)+8)) = vT
	vU = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(et))) = vU
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = ga
	switch ga + 1 {
	case 0:
		goto cm
	case 1:
		goto cn
	default:
	}
	wd = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = wd
	we = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = we
	wf = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = wf
	wg = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = wg
	wh = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = wh
u:
	*(*uint8)(unsafe.Add(a, uint32(l3)+36)) = uint8(iN)
	eH = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = iM
	if eH == 0 {
		goto O
	}
	jW = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < jW {
		goto O
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = jX
	if jX != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
O:
	jY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if jY == 0 {
		goto t
	}
	gw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if gw == 0 {
		goto t
	}
	jZ = gw << 3
	if jZ+gw == -17 {
		goto t
	}
	m.Env.Free(m, jY-jZ+-8)
	a = m.M
	goto t
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	hS = nX
	goto an
bE:
	*(*int32)(unsafe.Add(a, uint32(eq)+4)) = 73
	iH = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(iH)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = eq
	iI = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = iI
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(iH)
	*(*int32)(unsafe.Add(a, uint32(l0))) = iI
	iJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(eq))) = iJ + 52914
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = iJ + 493488
	goto t
ad:
	if fQ == 255 {
		goto co
	}
	dz = fQ
cp:
	if dz&255 == 2 {
		goto aq
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if o8 == 2 {
		goto aq
	}
	o9 = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[27])))
	if iE != 0 {
		fY = iE
		goto cq
	}
	pa = Fn267(m)
	a = m.M
	fY = pa
cq:
	pb = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(fY)+4))
	pd = *(*int32)(unsafe.Add(a, uint32(fY)))
	iF = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[28])))
	if iF != 0 {
		cA = iF
		goto cr
	}
	pe = Fn268(m)
	a = m.M
	cA = pe
cr:
	pf = *(*int32)(unsafe.Add(a, uint32(pc)+12))
	pg = m.T0[pf].(func(*base.Module, int32) int32)(m, pd)
	a = m.M
	iG = 8
	d8 = *(*int64)(unsafe.Add(a, uint32(cA+iG)))
	d9 = d8 ^ base.I64_extend_i32_u(pg)
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	a1 = -6364136223846793006
	bV = (d9<<(uint(c)%64) | d9&d<<(uint(e)%64) | (d9&f<<(uint(g)%64) | d9&h<<(uint(i)%64)) | (int64(uint64(d8)>>(uint(i)%64))&h | int64(uint64(d8)>>(uint(g)%64))&f | (int64(uint64(d8)>>(uint(e)%64))&d | int64(uint64(d8)>>(uint(c)%64))))) * a1
	a2 = 3278503208170049880
	fD = bV<<(uint(c)%64) | bV&d<<(uint(e)%64) | (bV&f<<(uint(g)%64) | bV&h<<(uint(i)%64)) | (int64(uint64(bV)>>(uint(i)%64))&h | int64(uint64(bV)>>(uint(g)%64))&f | (int64(uint64(bV)>>(uint(e)%64))&d | int64(uint64(bV)>>(uint(c)%64)))) ^ d9*a2
	nY = *(*int64)(unsafe.Add(a, uint32(cA)+56))
	a3 = fD ^ nY
	bW = (a3<<(uint(c)%64) | a3&d<<(uint(e)%64) | (a3&f<<(uint(g)%64) | a3&h<<(uint(i)%64)) | (int64(uint64(a3)>>(uint(i)%64))&h | int64(uint64(a3)>>(uint(g)%64))&f | (int64(uint64(a3)>>(uint(e)%64))&d | int64(uint64(a3)>>(uint(c)%64))))) * a1
	nZ = *(*int64)(unsafe.Add(a, uint32(cA)+32))
	a4 = a3*a2 ^ (bW<<(uint(c)%64) | bW&d<<(uint(e)%64) | (bW&f<<(uint(g)%64) | bW&h<<(uint(i)%64)) | (int64(uint64(bW)>>(uint(i)%64))&h | int64(uint64(bW)>>(uint(g)%64))&f | (int64(uint64(bW)>>(uint(e)%64))&d | int64(uint64(bW)>>(uint(c)%64))))) ^ nZ
	bX = (a4<<(uint(c)%64) | a4&d<<(uint(e)%64) | (a4&f<<(uint(g)%64) | a4&h<<(uint(i)%64)) | (int64(uint64(a4)>>(uint(i)%64))&h | int64(uint64(a4)>>(uint(g)%64))&f | (int64(uint64(a4)>>(uint(e)%64))&d | int64(uint64(a4)>>(uint(c)%64))))) * a1
	aD = bX<<(uint(c)%64) | bX&d<<(uint(e)%64) | (bX&f<<(uint(g)%64) | bX&h<<(uint(i)%64)) | (int64(uint64(bX)>>(uint(i)%64))&h | int64(uint64(bX)>>(uint(g)%64))&f | (int64(uint64(bX)>>(uint(e)%64))&d | int64(uint64(bX)>>(uint(c)%64)))) ^ a4*a2
	a5 = *(*int64)(unsafe.Add(a, uint32(cA)))
	fE = a5 ^ -1
	bY = (aD<<(uint(c)%64) | aD&d<<(uint(e)%64) | (aD&f<<(uint(g)%64) | aD&h<<(uint(i)%64)) | (int64(uint64(aD)>>(uint(i)%64))&h | int64(uint64(aD)>>(uint(g)%64))&f | (int64(uint64(aD)>>(uint(e)%64))&d | int64(uint64(aD)>>(uint(c)%64))))) * fE
	fF = a5<<(uint(c)%64) | a5&d<<(uint(e)%64) | (a5&f<<(uint(g)%64) | a5&h<<(uint(i)%64)) | (int64(uint64(a5)>>(uint(i)%64))&h | int64(uint64(a5)>>(uint(g)%64))&f | (int64(uint64(a5)>>(uint(e)%64))&d | int64(uint64(a5)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = base.I64_rotl(bY<<(uint(c)%64)|bY&d<<(uint(e)%64)|(bY&f<<(uint(g)%64)|bY&h<<(uint(i)%64))|(int64(uint64(bY)>>(uint(i)%64))&h|int64(uint64(bY)>>(uint(g)%64))&f|(int64(uint64(bY)>>(uint(e)%64))&d|int64(uint64(bY)>>(uint(c)%64))))^aD*fF, aD)
	n0 = *(*int64)(unsafe.Add(a, uint32(cA)+48))
	a6 = fD ^ n0
	bZ = (a6<<(uint(c)%64) | a6&d<<(uint(e)%64) | (a6&f<<(uint(g)%64) | a6&h<<(uint(i)%64)) | (int64(uint64(a6)>>(uint(i)%64))&h | int64(uint64(a6)>>(uint(g)%64))&f | (int64(uint64(a6)>>(uint(e)%64))&d | int64(uint64(a6)>>(uint(c)%64))))) * a1
	n1 = *(*int64)(unsafe.Add(a, uint32(cA)+40))
	a7 = a6*a2 ^ (bZ<<(uint(c)%64) | bZ&d<<(uint(e)%64) | (bZ&f<<(uint(g)%64) | bZ&h<<(uint(i)%64)) | (int64(uint64(bZ)>>(uint(i)%64))&h | int64(uint64(bZ)>>(uint(g)%64))&f | (int64(uint64(bZ)>>(uint(e)%64))&d | int64(uint64(bZ)>>(uint(c)%64))))) ^ n1
	b0 = (a7<<(uint(c)%64) | a7&d<<(uint(e)%64) | (a7&f<<(uint(g)%64) | a7&h<<(uint(i)%64)) | (int64(uint64(a7)>>(uint(i)%64))&h | int64(uint64(a7)>>(uint(g)%64))&f | (int64(uint64(a7)>>(uint(e)%64))&d | int64(uint64(a7)>>(uint(c)%64))))) * a1
	aE = b0<<(uint(c)%64) | b0&d<<(uint(e)%64) | (b0&f<<(uint(g)%64) | b0&h<<(uint(i)%64)) | (int64(uint64(b0)>>(uint(i)%64))&h | int64(uint64(b0)>>(uint(g)%64))&f | (int64(uint64(b0)>>(uint(e)%64))&d | int64(uint64(b0)>>(uint(c)%64)))) ^ a7*a2
	b1 = (aE<<(uint(c)%64) | aE&d<<(uint(e)%64) | (aE&f<<(uint(g)%64) | aE&h<<(uint(i)%64)) | (int64(uint64(aE)>>(uint(i)%64))&h | int64(uint64(aE)>>(uint(g)%64))&f | (int64(uint64(aE)>>(uint(e)%64))&d | int64(uint64(aE)>>(uint(c)%64))))) * fE
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = base.I64_rotl(b1<<(uint(c)%64)|b1&d<<(uint(e)%64)|(b1&f<<(uint(g)%64)|b1&h<<(uint(i)%64))|(int64(uint64(b1)>>(uint(i)%64))&h|int64(uint64(b1)>>(uint(g)%64))&f|(int64(uint64(b1)>>(uint(e)%64))&d|int64(uint64(b1)>>(uint(c)%64))))^aE*fF, aE)
	a8 = fD ^ n1
	b2 = (a8<<(uint(c)%64) | a8&d<<(uint(e)%64) | (a8&f<<(uint(g)%64) | a8&h<<(uint(i)%64)) | (int64(uint64(a8)>>(uint(i)%64))&h | int64(uint64(a8)>>(uint(g)%64))&f | (int64(uint64(a8)>>(uint(e)%64))&d | int64(uint64(a8)>>(uint(c)%64))))) * a1
	a9 = nY ^ (a8*a2 ^ (b2<<(uint(c)%64) | b2&d<<(uint(e)%64) | (b2&f<<(uint(g)%64) | b2&h<<(uint(i)%64)) | (int64(uint64(b2)>>(uint(i)%64))&h | int64(uint64(b2)>>(uint(g)%64))&f | (int64(uint64(b2)>>(uint(e)%64))&d | int64(uint64(b2)>>(uint(c)%64))))))
	b3 = (a9<<(uint(c)%64) | a9&d<<(uint(e)%64) | (a9&f<<(uint(g)%64) | a9&h<<(uint(i)%64)) | (int64(uint64(a9)>>(uint(i)%64))&h | int64(uint64(a9)>>(uint(g)%64))&f | (int64(uint64(a9)>>(uint(e)%64))&d | int64(uint64(a9)>>(uint(c)%64))))) * a1
	aF = b3<<(uint(c)%64) | b3&d<<(uint(e)%64) | (b3&f<<(uint(g)%64) | b3&h<<(uint(i)%64)) | (int64(uint64(b3)>>(uint(i)%64))&h | int64(uint64(b3)>>(uint(g)%64))&f | (int64(uint64(b3)>>(uint(e)%64))&d | int64(uint64(b3)>>(uint(c)%64)))) ^ a9*a2
	b4 = (aF<<(uint(c)%64) | aF&d<<(uint(e)%64) | (aF&f<<(uint(g)%64) | aF&h<<(uint(i)%64)) | (int64(uint64(aF)>>(uint(i)%64))&h | int64(uint64(aF)>>(uint(g)%64))&f | (int64(uint64(aF)>>(uint(e)%64))&d | int64(uint64(aF)>>(uint(c)%64))))) * fE
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = base.I64_rotl(b4<<(uint(c)%64)|b4&d<<(uint(e)%64)|(b4&f<<(uint(g)%64)|b4&h<<(uint(i)%64))|(int64(uint64(b4)>>(uint(i)%64))&h|int64(uint64(b4)>>(uint(g)%64))&f|(int64(uint64(b4)>>(uint(e)%64))&d|int64(uint64(b4)>>(uint(c)%64))))^aF*fF, aF)
	ba = fD ^ nZ
	b5 = (ba<<(uint(c)%64) | ba&d<<(uint(e)%64) | (ba&f<<(uint(g)%64) | ba&h<<(uint(i)%64)) | (int64(uint64(ba)>>(uint(i)%64))&h | int64(uint64(ba)>>(uint(g)%64))&f | (int64(uint64(ba)>>(uint(e)%64))&d | int64(uint64(ba)>>(uint(c)%64))))) * a1
	bb = n0 ^ (ba*a2 ^ (b5<<(uint(c)%64) | b5&d<<(uint(e)%64) | (b5&f<<(uint(g)%64) | b5&h<<(uint(i)%64)) | (int64(uint64(b5)>>(uint(i)%64))&h | int64(uint64(b5)>>(uint(g)%64))&f | (int64(uint64(b5)>>(uint(e)%64))&d | int64(uint64(b5)>>(uint(c)%64))))))
	b6 = (bb<<(uint(c)%64) | bb&d<<(uint(e)%64) | (bb&f<<(uint(g)%64) | bb&h<<(uint(i)%64)) | (int64(uint64(bb)>>(uint(i)%64))&h | int64(uint64(bb)>>(uint(g)%64))&f | (int64(uint64(bb)>>(uint(e)%64))&d | int64(uint64(bb)>>(uint(c)%64))))) * a1
	ap = b6<<(uint(c)%64) | b6&d<<(uint(e)%64) | (b6&f<<(uint(g)%64) | b6&h<<(uint(i)%64)) | (int64(uint64(b6)>>(uint(i)%64))&h | int64(uint64(b6)>>(uint(g)%64))&f | (int64(uint64(b6)>>(uint(e)%64))&d | int64(uint64(b6)>>(uint(c)%64)))) ^ bb*a2
	b7 = (ap<<(uint(c)%64) | ap&d<<(uint(e)%64) | (ap&f<<(uint(g)%64) | ap&h<<(uint(i)%64)) | (int64(uint64(ap)>>(uint(i)%64))&h | int64(uint64(ap)>>(uint(g)%64))&f | (int64(uint64(ap)>>(uint(e)%64))&d | int64(uint64(ap)>>(uint(c)%64))))) * fE
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = base.I64_rotl(b7<<(uint(c)%64)|b7&d<<(uint(e)%64)|(b7&f<<(uint(g)%64)|b7&h<<(uint(i)%64))|(int64(uint64(b7)>>(uint(i)%64))&h|int64(uint64(b7)>>(uint(g)%64))&f|(int64(uint64(b7)>>(uint(e)%64))&d|int64(uint64(b7)>>(uint(c)%64))))^ap*fF, ap)
	Fn293(m, b+736, iG, I)
	a = m.M
	u8 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u8
	u9 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u9
	va = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = va
	vb = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = vb
	vc = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = vc
	vd = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = vd
	hS = ap
	goto an
ac:
	if fW&1 != 0 {
		goto cs
	}
	iD = 2
ct:
	er = iD
	goto ad
bC:
	fX = o7
	goto bD
cs:
	iD = 3
	goto ct
co:
	dz = h1
	goto cp
cd:
	iU = iT
	goto ce
cf:
	iV = f5
	goto cg
v:
	if ew != es {
		A = ew
		goto ao
	}
	eJ = f2
	dI = es
	hV = du
	gB = ah
	goto M
ar:
	Fn1964(m, b+192, j0)
	a = m.M
	j1 = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < j1 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(f4))) = j1 + 1
cu:
	dH = m.G1
	wP = *(*int64)(unsafe.Add(a, uint32(dH)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(aQ)+32)) = wP
	wQ = *(*int64)(unsafe.Add(a, uint32(dH)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(aQ)+24)) = wQ
	wR = *(*int64)(unsafe.Add(a, uint32(dH)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(aQ)+16)) = wR
	wS = *(*int64)(unsafe.Add(a, uint32(dH)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = wS
	wT = *(*int64)(unsafe.Add(a, uint32(dH)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(aQ))) = wT
	gy = *(*int32)(unsafe.Add(a, uint32(b)+36))
	qO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if gy != qO {
		goto as
	}
	eI = b + 28
	qP = m.G0
	cF = qP - 16
	m.G0 = cF
	gz = 4
	j2 = *(*int32)(unsafe.Add(a, uint32(eI)))
	qQ = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	j3 = j2 << 1
	if uint32(gz) < uint32(j3) {
		goto cv
	}
	gA = gz
cw:
	Fn259(m, cF+gz, j2, qQ, gA, 8, 72)
	a = m.M
	qR = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	if qR != 1 {
		goto cx
	}
	qS = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	qT = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	Fn257(m, qS, qT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	j0 = f5
	goto ar
P:
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = gx
	Fn1885(m, b+592)
	a = m.M
	goto v
cy:
	gx = U + 72
	goto P
n:
	qr = *(*int32)(unsafe.Add(a, uint32(A)+68))
	qs = *(*int32)(unsafe.Add(a, uint32(A)+60))
	qt = *(*int32)(unsafe.Add(a, uint32(A)+64))
	Fn1963(m, b+664, qr+8, qs, qt, l3)
	a = m.M
	qu = *(*int32)(unsafe.Add(a, uint32(b)+664))
	switch qu + 1 {
	case 0:
		goto cz
	case 1:
		goto cA
	default:
	case 3:
		goto cB
	}
	wK = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = wK
	wL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = wL
	wM = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = wM
	wN = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = wN
	wO = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(l0))) = wO
	goto u
ch:
	if 1 < uint32(ev) {
		goto cC
	}
	iW = ev
	f6 = A + 4
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f6
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f6 + iW*24
	Fn1955(m, b+736, b+8, b+104)
	a = m.M
	iX = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if iX == -2 {
		goto cE
	}
	ve = *(*int64)(unsafe.Add(a, uint32(bz)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ve
	vf = *(*int64)(unsafe.Add(a, uint32(bz)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = vf
	vg = *(*int64)(unsafe.Add(a, uint32(bz)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = vg
	vh = *(*int64)(unsafe.Add(a, uint32(bz)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = vh
	iZ = iX
cF:
	pm = *(*int32)(unsafe.Add(a, uint32(b)+748))
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	vm = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = vm
	vn = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = vn
	vo = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = vo
	vp = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = vp
	dh = base.I32_wrap_i64(n2)
	ga = iZ
	ar = pm
	hU = n2
	goto cl
cC:
	pj = *(*int32)(unsafe.Add(a, uint32(A)+4))
	pk = *(*int32)(unsafe.Add(a, uint32(A)+8))
	iW = pj
	f6 = pk
	goto cD
cE:
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = 0
	pl = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if pl == 0 {
		goto ap
	}
	Fn1955(m, b+736, b+8, b+112)
	a = m.M
	iY = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if iY == -2 {
		goto ap
	}
	vi = *(*int64)(unsafe.Add(a, uint32(bz)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = vi
	vj = *(*int64)(unsafe.Add(a, uint32(bz)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = vj
	vk = *(*int64)(unsafe.Add(a, uint32(bz)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = vk
	vl = *(*int64)(unsafe.Add(a, uint32(bz)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = vl
	iZ = iY
	goto cF
au:
	hT = *(*int64)(unsafe.Add(a, uint32(bB)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hT
	vK = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = vK
	vL = *(*int64)(unsafe.Add(a, uint32(bB)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = vL
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hT
	vM = *(*int64)(unsafe.Add(a, uint32(bB)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = vM
	pv = *(*int32)(unsafe.Add(a, uint32(b)+596))
	dC = 1
	dD = pv
	ea = hT
	goto C
cG:
	vC = *(*int64)(unsafe.Add(a, uint32(aQ)+24))
	*(*int64)(unsafe.Add(a, uint32(bA)+24)) = vC
	vD = *(*int64)(unsafe.Add(a, uint32(aQ)+16))
	*(*int64)(unsafe.Add(a, uint32(bA)+16)) = vD
	vE = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = vE
	vF = *(*int64)(unsafe.Add(a, uint32(aQ)))
	*(*int64)(unsafe.Add(a, uint32(bA))) = vF
	vG = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(ag))) = vG
	vH = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = vH
	vI = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = vI
	vJ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(ag)+24)) = vJ
	pu = *(*int32)(unsafe.Add(a, uint32(b)+512))
	*(*int32)(unsafe.Add(a, uint32(ag)+32)) = pu
	goto au
ck:
	vu = *(*int64)(unsafe.Add(a, uint32(eu)+24))
	*(*int64)(unsafe.Add(a, uint32(bA)+24)) = vu
	vv = *(*int64)(unsafe.Add(a, uint32(eu)+16))
	*(*int64)(unsafe.Add(a, uint32(bA)+16)) = vv
	vw = *(*int64)(unsafe.Add(a, uint32(eu)+8))
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = vw
	vx = *(*int64)(unsafe.Add(a, uint32(eu)))
	*(*int64)(unsafe.Add(a, uint32(bA))) = vx
	vy = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(ag))) = vy
	vz = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = vz
	vA = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = vA
	vB = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(ag)+24)) = vB
	pt = *(*int32)(unsafe.Add(a, uint32(b)+512))
	*(*int32)(unsafe.Add(a, uint32(ag)+32)) = pt
	goto au
cj:
	ps = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f7 != 0 {
		goto cH
	}
	i4 = 0
cI:
	Fn1957(m, b+592, dB, ps, i4)
	a = m.M
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+596))
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+592))
	if f9 == -1 {
		goto cJ
	}
	vq = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = vq
	vr = *(*int64)(unsafe.Add(a, uint32(bB)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = vr
	vs = *(*int64)(unsafe.Add(a, uint32(bB)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = vs
	vt = *(*int64)(unsafe.Add(a, uint32(bB)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = vt
	if f9 != -2 {
		dC = f9
		dD = f8
		ea = du
		goto C
	}
	goto n
ci:
	Fn1956(m, b+736, dB, f7)
	a = m.M
	pr = *(*int32)(unsafe.Add(a, uint32(b)+736))
	if pr != 0 {
		goto cG
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+740))
	if i3 == 0 {
		goto n
	}
	dC = -1
	dD = i3
	ea = du
	goto C
cH:
	i4 = b + 8 | f3
	goto cI
cJ:
	if f8 == 0 {
		goto n
	}
	dC = -1
	dD = f8
	ea = du
	goto C
av:
	Fn1962(m, b+296)
	a = m.M
	jG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jG {
		goto u
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jH
	if jH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto u
c:
	qq = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if qq < 1 {
		goto cK
	}
	Fn1259(m, b+480)
	a = m.M
cK:
	if ew != es {
		A = ew
		du = hU
		ah = aR
		goto ao
	}
	eJ = f2
	dI = es
	hV = hU
	gB = aR
	goto M
D:
	eE = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = jb
	if eE == 0 {
		goto Q
	}
	jC = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < jC {
		goto Q
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = jD
	if jD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
Q:
	jE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jE {
		aR = dk
		goto c
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jF
	if jF != 0 {
		aR = dk
		goto c
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	aR = dk
	goto c
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = pJ
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ex
	jv = jd * 72
	jw = ex + jv
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = jw
	if jd == 0 {
		gs = ex
		goto R
	}
	T = ex
	jx = jv
cL:
	jy = *(*int32)(unsafe.Add(a, uint32(T+56)))
	if jy == -2 {
		goto cM
	}
	wi = *(*int64)(unsafe.Add(a, uint32(T+60)))
	*(*int64)(unsafe.Add(a, uint32(iQ))) = wi
	qf = *(*int32)(unsafe.Add(a, uint32(T+68)))
	*(*int32)(unsafe.Add(a, uint32(iQ)+8)) = qf
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = jy
	wj = *(*int64)(unsafe.Add(a, uint32(T)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = wj
	wk = *(*int64)(unsafe.Add(a, uint32(T)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = wk
	wl = *(*int64)(unsafe.Add(a, uint32(T)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = wl
	wm = *(*int64)(unsafe.Add(a, uint32(T)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = wm
	wn = *(*int64)(unsafe.Add(a, uint32(T)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = wn
	wo = *(*int64)(unsafe.Add(a, uint32(T)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = wo
	wp = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = wp
	qg = *(*int32)(unsafe.Add(a, uint32(A)+60))
	qh = *(*int32)(unsafe.Add(a, uint32(A)+64))
	Fn1961(m, b+736, dh, b+664, iO&1, qg, qh)
	a = m.M
	gn = *(*int32)(unsafe.Add(a, uint32(b)+36))
	qi = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if gn != qi {
		goto ax
	}
	eD = b + 28
	qj = m.G0
	cD = qj - 16
	m.G0 = cD
	gp = 4
	jz = *(*int32)(unsafe.Add(a, uint32(eD)))
	qk = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	jA = jz << 1
	if uint32(gp) < uint32(jA) {
		goto cN
	}
	gq = gp
cO:
	Fn259(m, cD+gp, jz, qk, gq, 8, 72)
	a = m.M
	ql = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	if ql != 1 {
		goto cP
	}
	qm = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	qn = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	Fn257(m, qm, qn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cR:
	qd = m.G1
	qe = m.G1
	Fn217(m, qe+206009, 145, qd+518420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	pL = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[0])))
	if pM <= 0 {
		goto cS
	}
	R = *(*int32)(unsafe.Add(a, uint32(A)+56))
	gc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gc {
		gd = gc
		goto cT
	}
	je = gc + 1
	*(*int32)(unsafe.Add(a, uint32(R))) = je
	gd = je
cT:
	if J != 1 {
		goto ay
	}
	pN = *(*int32)(unsafe.Add(a, uint32(A)+64))
	if aP != pN {
		goto ay
	}
	jf = *(*int32)(unsafe.Add(a, uint32(b)+492))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+488))
	ge = *(*int32)(unsafe.Add(a, uint32(A)+60))
	pO = m.Env.Memcmp(m, cz, ge, aP)
	a = m.M
	if pO == 0 {
		goto cU
	}
ay:
	pP = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[0])))
	if 0 < pQ {
		goto cV
	}
	Fn224(m, R)
	a = m.M
S:
	Fn1266(m, b+480|f3)
	a = m.M
	aR = ah
	goto c
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ar
	pw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if pw == 0 {
		goto cW
	}
	px = *(*int32)(unsafe.Add(a, uint32(dh+16)))
	py = *(*int32)(unsafe.Add(a, uint32(dh+20)))
	Fn1958(m, b+40, px, py)
	a = m.M
cW:
	if J != -1 {
		goto cX
	}
	i5 = 0
	dF = i5
	dG = i5
E:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(dF)
	gb = *(*int32)(unsafe.Add(a, uint32(A)+56))
	i9 = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < i9 {
		ja = gb
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(gb))) = i9 + 1
	pB = *(*int32)(unsafe.Add(a, uint32(A)+56))
	ja = pB
cY:
	jb = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = ja
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = jb
	pC = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = pC + 296
	pD = *(*int32)(unsafe.Add(a, uint32(A)+68))
	Fn1889(m, b+592, pD+8, b+264, l3)
	a = m.M
	jc = *(*int32)(unsafe.Add(a, uint32(b)+592))
	if jc == -1 {
		goto cZ
	}
	pE = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+36)) = uint8(pE)
	switch jc {
	case 0:
		goto c0
	default:
	case 2:
		goto c1
	}
	v0 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = v0
	v1 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = v1
	v2 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = v2
	v3 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v3
	v4 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v4
	goto av
cX:
	di = *(*int32)(unsafe.Add(a, uint32(dh+20)))
	if di == 0 {
		goto c2
	}
	pz = *(*int32)(unsafe.Add(a, uint32(dh+16)))
	dE = m.Env.Malloc(m, di)
	a = m.M
	if dE != 0 {
		goto c3
	}
	Fn194(m, 1, di)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	dF = ep
	dG = 1
	goto E
c3:
	if di == 0 {
		goto c4
	}
	base.MemoryCopy(m, dE, pz, di)
c4:
	if J != 0 {
		goto c5
	}
	if di == aP {
		goto c6
	}
c5:
	m.Env.Free(m, dE)
	a = m.M
	i7 = 0
	dF = i7
	dG = i7
	goto E
c2:
	i6 = 0
	if J|aP == iP {
		goto az
	}
	dF = i6
	dG = i6
	goto E
c6:
	pA = m.Env.Memcmp(m, dE, cz, aP)
	a = m.M
	m.Env.Free(m, dE)
	a = m.M
	i8 = 0
	if pA != 0 {
		dF = i8
		dG = i8
		goto E
	}
	goto az
c1:
	Fn1259(m, b+592)
	a = m.M
	dk = ah
	goto D
c0:
	jd = *(*int32)(unsafe.Add(a, uint32(b)+604))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+600))
	pJ = *(*int32)(unsafe.Add(a, uint32(b)+596))
	if dG == 0 {
		goto aw
	}
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(A)+72)))
	if pK != 0 {
		goto aw
	}
	Fn1266(m, ag)
	a = m.M
	dk = ah
	goto D
cZ:
	pF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	pG = *(*int32)(unsafe.Add(a, uint32(A)+56))
	pH = *(*int32)(unsafe.Add(a, uint32(b)+596))
	Fn576(m, b+736, pF, pG, pH)
	a = m.M
	vV = *(*int64)(unsafe.Add(a, uint32(b)+736))
	if vV == 1 {
		n3 = *(*int64)(unsafe.Add(a, uint32(b)+768))
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = n3
		n4 = *(*int64)(unsafe.Add(a, uint32(b)+760))
		*(*int64)(unsafe.Add(a, uint32(b)+680)) = n4
		n5 = *(*int64)(unsafe.Add(a, uint32(b)+752))
		*(*int64)(unsafe.Add(a, uint32(b)+672)) = n5
		n6 = *(*int64)(unsafe.Add(a, uint32(b)+744))
		*(*int64)(unsafe.Add(a, uint32(b)+664)) = n6
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+740)) = n6
		vW = *(*int64)(unsafe.Add(a, uint32(b)+736))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = vW
		*(*int64)(unsafe.Add(a, uint32(b)+748)) = n5
		vX = *(*int64)(unsafe.Add(a, uint32(b)+744))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = vX
		*(*int64)(unsafe.Add(a, uint32(b)+756)) = n4
		vY = *(*int64)(unsafe.Add(a, uint32(b)+752))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = vY
		*(*int64)(unsafe.Add(a, uint32(b)+764)) = n3
		vZ = *(*int64)(unsafe.Add(a, uint32(b)+760))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = vZ
		pI = *(*int32)(unsafe.Add(a, uint32(b)+768))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = pI
		goto av
	}
	dk = ah + 1
	goto D
cS:
	qb = m.G1
	qc = m.G1
	Fn217(m, qc+206009, 145, qb+518420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = ey
	jh = jf * 72
	ji = ey + jh
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = ji
	if jf == 0 {
		gm = ey
		goto T
	}
	S = ey
	jj = jh
c7:
	ez = *(*int32)(unsafe.Add(a, uint32(S+56)))
	if ez == -2 {
		goto c8
	}
	v5 = *(*int64)(unsafe.Add(a, uint32(S+60)))
	*(*int64)(unsafe.Add(a, uint32(iR))) = v5
	pR = *(*int32)(unsafe.Add(a, uint32(S+68)))
	*(*int32)(unsafe.Add(a, uint32(iR)+8)) = pR
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ez
	v6 = *(*int64)(unsafe.Add(a, uint32(S)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v6
	v7 = *(*int64)(unsafe.Add(a, uint32(S)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = v7
	v8 = *(*int64)(unsafe.Add(a, uint32(S)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v8
	v9 = *(*int64)(unsafe.Add(a, uint32(S)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v9
	wa = *(*int64)(unsafe.Add(a, uint32(S)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = wa
	wb = *(*int64)(unsafe.Add(a, uint32(S)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = wb
	wc = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = wc
	pS = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[0])))
	if pT <= 0 {
		goto cR
	}
	jk = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < jk {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = jk + 1
c9:
	if ez == -1 {
		goto da
	}
	gf = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if gf != ez {
		goto aA
	}
	eA = b + 176
	pU = m.G0
	cB = pU - 16
	m.G0 = cB
	gg = 4
	jl = *(*int32)(unsafe.Add(a, uint32(eA)))
	pV = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	jm = jl << 1
	if uint32(gg) < uint32(jm) {
		goto db
	}
	gh = gg
dc:
	Fn259(m, cB+gg, jl, pV, gh, 8, 16)
	a = m.M
	pW = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	if pW != 1 {
		goto dd
	}
	pX = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	pY = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	Fn257(m, pX, pY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	if 1073741823 < gd {
		goto S
	}
	jg = gd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = jg
	if jg != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = gm
	p9 = m.G1
	Fn1885(m, b+736)
	a = m.M
	qa = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[0])))
	if 0 < qa {
		goto de
	}
	Fn224(m, R)
	a = m.M
	aR = ah
	goto c
c8:
	gm = S + 72
	goto T
df:
	gm = ji
	goto T
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = jp
	gi = *(*int32)(unsafe.Add(a, uint32(b)+36))
	p1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if gi != p1 {
		goto aC
	}
	eC = b + 28
	p2 = m.G0
	cC = p2 - 16
	m.G0 = cC
	gj = 4
	jq = *(*int32)(unsafe.Add(a, uint32(eC)))
	p3 = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	jr = jq << 1
	if uint32(gj) < uint32(jr) {
		goto dg
	}
	gk = gj
dh:
	Fn259(m, cC+gj, jq, p3, gk, 8, 72)
	a = m.M
	p4 = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	if p4 != 1 {
		goto di
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	p6 = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	Fn257(m, p5, p6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
da:
	dj = m.Env.Malloc(m, int32(48))
	a = m.M
	if dj == 0 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(dj)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(dj)+8)) = ge
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = R
	jo = 1
	*(*int32)(unsafe.Add(a, uint32(dj))) = jo
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 3
	jp = jo
	goto aB
aA:
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	eB = p0 + gf<<4
	*(*int32)(unsafe.Add(a, uint32(eB)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(eB)+8)) = ge
	*(*int32)(unsafe.Add(a, uint32(eB)+4)) = R
	jn = 1
	*(*int32)(unsafe.Add(a, uint32(eB))) = jn
	jp = gf + jn
	goto aB
db:
	gh = jm
	goto dc
dd:
	pZ = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	*(*int32)(unsafe.Add(a, uint32(eA))) = gh
	*(*int32)(unsafe.Add(a, uint32(eA)+4)) = pZ
	m.G0 = cB + 16
	goto aA
aC:
	gl = 72
	p8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	base.MemoryCopy(m, p8+gi*gl, b+120, gl)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gi + 1
	js = jj + -72
	if js != 0 {
		S = S + gl
		jj = js
		goto c7
	}
	goto df
dg:
	gk = jr
	goto dh
di:
	p7 = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	*(*int32)(unsafe.Add(a, uint32(eC))) = gk
	*(*int32)(unsafe.Add(a, uint32(eC)+4)) = p7
	m.G0 = cC + 16
	goto aC
de:
	jt = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < jt {
		aR = ah
		goto c
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ju
	if ju != 0 {
		aR = ah
		goto c
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	aR = ah
	goto c
R:
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gs
	Fn1885(m, b+544)
	a = m.M
	dk = ah
	goto D
cM:
	gs = T + 72
	goto R
dj:
	gs = jw
	goto R
ax:
	gr = 72
	qp = *(*int32)(unsafe.Add(a, uint32(b)+32))
	base.MemoryCopy(m, qp+gn*gr, b+736, gr)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gn + 1
	jB = jx + -72
	if jB != 0 {
		T = T + gr
		jx = jB
		goto cL
	}
	goto dj
cN:
	gq = jA
	goto cO
cP:
	qo = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	*(*int32)(unsafe.Add(a, uint32(eD))) = gq
	*(*int32)(unsafe.Add(a, uint32(eD)+4)) = qo
	m.G0 = cD + 16
	goto ax
cB:
	Fn1259(m, b+664)
	a = m.M
	goto v
cA:
	qC = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+36)) = uint8(qC)
	qD = *(*int32)(unsafe.Add(a, uint32(b)+668))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+672))
	jN = *(*int32)(unsafe.Add(a, uint32(b)+676))
	jO = jN * 72
	jP = eF + jO
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = jP
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = qD
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = eF
	if jN == 0 {
		gx = eF
		goto P
	}
	U = eF
	jQ = jO
dk:
	jR = *(*int32)(unsafe.Add(a, uint32(U+56)))
	if jR == -2 {
		goto cy
	}
	wu = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = wu
	wv = *(*int64)(unsafe.Add(a, uint32(U)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = wv
	ww = *(*int64)(unsafe.Add(a, uint32(U)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ww
	wx = *(*int64)(unsafe.Add(a, uint32(U)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = wx
	wy = *(*int64)(unsafe.Add(a, uint32(U)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = wy
	wz = *(*int64)(unsafe.Add(a, uint32(U)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = wz
	wA = *(*int64)(unsafe.Add(a, uint32(U)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = wA
	wB = *(*int64)(unsafe.Add(a, uint32(U+60)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = wB
	qE = *(*int32)(unsafe.Add(a, uint32(U+68)))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = qE
	gt = *(*int32)(unsafe.Add(a, uint32(b)+36))
	qF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if gt != qF {
		goto aD
	}
	eG = b + 28
	qG = m.G0
	cE = qG - 16
	m.G0 = cE
	gu = 4
	jS = *(*int32)(unsafe.Add(a, uint32(eG)))
	qH = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	jT = jS << 1
	if uint32(gu) < uint32(jT) {
		goto dl
	}
	gv = gu
dm:
	Fn259(m, cE+gu, jS, qH, gv, 8, 72)
	a = m.M
	qI = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	if qI != 1 {
		goto dn
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	qK = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	Fn257(m, qJ, qK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	jI = *(*int32)(unsafe.Add(a, uint32(b)+668))
	if jI == 0 {
		goto do
	}
	qv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	qw = *(*int32)(unsafe.Add(a, uint32(A)+56))
	Fn576(m, b+736, qv, qw, jI)
	a = m.M
	qx = *(*int32)(unsafe.Add(a, uint32(b)+736))
	if qx == 0 {
		goto v
	}
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = oa
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+740)) = oa
	wq = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = wq
	*(*int64)(unsafe.Add(a, uint32(b)+748)) = n9
	wr = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = wr
	*(*int64)(unsafe.Add(a, uint32(b)+756)) = n8
	ws = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ws
	*(*int64)(unsafe.Add(a, uint32(b)+764)) = n7
	wt = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = wt
	qy = *(*int32)(unsafe.Add(a, uint32(b)+768))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = qy
	goto u
do:
	jJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+36)) = uint8(jJ)
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(A)+72)))
	if qz != jJ {
		goto v
	}
	if f2&iO == 0 {
		goto at
	}
	jK = *(*int32)(unsafe.Add(a, uint32(A)+28))
	if uint32(jK) < 2 {
		goto dp
	}
	qA = *(*int32)(unsafe.Add(a, uint32(A)+4))
	qB = *(*int32)(unsafe.Add(a, uint32(A)+8))
	jL = qB
	jM = qA
dq:
	if jM == 0 {
		goto at
	}
	j0 = jL
	goto ar
dp:
	jL = A + 4
	jM = jK
	goto dq
dr:
	gx = jP
	goto P
aD:
	jU = 72
	qM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	as = qM + gt*jU
	wC = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = wC
	wD = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(as)+16)) = wD
	wE = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(as)+24)) = wE
	wF = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(as)+32)) = wF
	wG = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(as)+40)) = wG
	wH = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(as)+48)) = wH
	wI = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(as))) = wI
	*(*int32)(unsafe.Add(a, uint32(as)+56)) = jR
	wJ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(as)+60)) = wJ
	qN = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(as)+68)) = qN
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gt + 1
	jV = jQ + -72
	if jV != 0 {
		U = U + jU
		jQ = jV
		goto dk
	}
	goto dr
dl:
	gv = jT
	goto dm
dn:
	qL = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	*(*int32)(unsafe.Add(a, uint32(eG))) = gv
	*(*int32)(unsafe.Add(a, uint32(eG)+4)) = qL
	m.G0 = cE + 16
	goto aD
as:
	qV = *(*int32)(unsafe.Add(a, uint32(b)+32))
	at = qV + gy*72
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = f4
	*(*int32)(unsafe.Add(a, uint32(at))) = -1
	wU = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = wU
	wV = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(at)+56)) = wV
	qW = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(at)+64)) = qW
	wW = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(at)+16)) = wW
	wX = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(at)+24)) = wX
	wY = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(at)+32)) = wY
	wZ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(at)+40)) = wZ
	w0 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(at)+48)) = w0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gy + 1
	goto v
cv:
	gA = j3
	goto cw
cx:
	qU = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	*(*int32)(unsafe.Add(a, uint32(eI))) = gA
	*(*int32)(unsafe.Add(a, uint32(eI)+4)) = qU
	m.G0 = cF + 16
	goto as
ca:
	qX = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[0])))
	if 0 < qY {
		goto ds
	}
	Fn224(m, F)
	a = m.M
	H = b
	goto b
b9:
	if F == 0 {
		H = b
		goto b
	}
	m.Env.Free(m, cz)
	a = m.M
	H = b
	goto b
ds:
	j4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < j4 {
		H = b
		goto b
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = j5
	if j5 != 0 {
		H = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	H = b
	goto b
bZ:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	j6 = 0
	goto b0
aE:
	up = *(*int32)(unsafe.Add(a, uint32(d6)+224))
	*(*int32)(unsafe.Add(a, uint32(bT)+36)) = up
	zt = *(*int64)(unsafe.Add(a, uint32(d6)+216))
	*(*int64)(unsafe.Add(a, uint32(bT)+28)) = zt
	zu = *(*int64)(unsafe.Add(a, uint32(d6)+208))
	*(*int64)(unsafe.Add(a, uint32(bT)+20)) = zu
	*(*int64)(unsafe.Add(a, uint32(bT)+12)) = ot
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = nO
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = nP
	*(*int32)(unsafe.Add(a, uint32(bT))) = nQ
	H = d6
	goto b
F:
	uo = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if uint32(uo) < 2 {
		ao = an
		goto a
	}
	hP = *(*int32)(unsafe.Add(a, uint32(an)+16))
	nK = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < nK {
		goto aF
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = nL
	if nL != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
aF:
	fB = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if fB == 0 {
		ao = an
		goto a
	}
	nM = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < nM {
		ao = an
		goto a
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = nN
	if nN != 0 {
		ao = an
		goto a
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
	ao = an
	goto a
d:
	Fn1266(m, a0+28)
	a = m.M
	an = a0
	goto F
dt:
	un = *(*int32)(unsafe.Add(a, uint32(L)+24))
	*(*int32)(unsafe.Add(a, uint32(c9)+4)) = un
	*(*int32)(unsafe.Add(a, uint32(c9))) = -1
	a0 = L
	goto d
e:
	hO = *(*int32)(unsafe.Add(a, uint32(am)+24))
	nI = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < nI {
		an = am
		goto F
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = nJ
	if nJ != 0 {
		an = am
		goto F
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
	an = am
	goto F
U:
	zq = *(*int64)(unsafe.Add(a, uint32(L)+232))
	*(*int64)(unsafe.Add(a, uint32(L)+208)) = zq
	zr = *(*int64)(unsafe.Add(a, uint32(L)+240))
	*(*int64)(unsafe.Add(a, uint32(L)+216)) = zr
	uk = *(*int32)(unsafe.Add(a, uint32(L)+248))
	*(*int32)(unsafe.Add(a, uint32(L)+224)) = uk
	if fA != -1 {
		bT = c9
		d6 = L
		nO = hM
		nP = hN
		nQ = fA
		ot = h0
		goto aE
	}
	ul = *(*int32)(unsafe.Add(a, uint32(L)+36))
	if ul == 0 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	nH = c9 + 4
	zs = *(*int64)(unsafe.Add(a, uint32(L)+28))
	*(*int64)(unsafe.Add(a, uint32(nH))) = zs
	um = *(*int32)(unsafe.Add(a, uint32(L)+36))
	*(*int32)(unsafe.Add(a, uint32(nH)+8)) = um
	am = L
	goto e
j:
	Fn1971(m, b+344)
	a = m.M
	zo = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = zo
	zp = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = zp
	uj = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = uj
	c9 = l0
	L = b
	hM = c5
	hN = c6
	fA = c8
	h0 = base.I64_extend_i32_u(c7)<<32 | base.I64_extend_i32_u(c4)
	goto U
aG:
	m.Env.Free(m, nD-nG+-8)
	a = m.M
	c4 = nA
	c5 = nB
	c6 = nC
	c7 = nE
	c8 = nF
	goto j
G:
	hK = *(*int32)(unsafe.Add(a, uint32(b)+528))
	nw = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < nw {
		goto aH
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(hK))) = nx
	if nx != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, hK)
	a = m.M
aH:
	ny = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if ny == 0 {
		c4 = cZ
		c5 = c0
		c6 = c1
		c7 = c2
		c8 = c3
		goto j
	}
	hL = *(*int32)(unsafe.Add(a, uint32(b)+484))
	if hL == 0 {
		c4 = cZ
		c5 = c0
		c6 = c1
		c7 = c2
		c8 = c3
		goto j
	}
	nz = hL << 3
	if nz+hL == -17 {
		c4 = cZ
		c5 = c0
		c6 = c1
		c7 = c2
		c8 = c3
		goto j
	}
	nA = cZ
	nB = c0
	nC = c1
	nD = ny
	nE = c2
	nF = c3
	nG = nz
	goto aG
du:
	Fn193(m, e9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	sX = *(*int32)(unsafe.Add(a, uint32(g8)+8))
	l6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = sX
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = g8
	hY = *(*int64)(unsafe.Add(a, uint32(b)+352))
	fb = base.I32_wrap_i64(int64(uint64(hY) >> 32))
	ha = b + 756
	l7 = b + 724
	l8 = base.I32_wrap_i64(hY)
	ax = b + 752
	dV = b + 744
	l9 = b + 652
	aW = l1
	aX = eJ
	ay = dI
w:
	Fn1973(m, b+544, b+528)
	a = m.M
	hb = *(*int32)(unsafe.Add(a, uint32(b)+544))
	if hb == -2 {
		goto dw
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+552))
	z = *(*int32)(unsafe.Add(a, uint32(b)+548))
	if hb == -1 {
		goto dx
	}
	yn = *(*int64)(unsafe.Add(a, uint32(b)+564))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = yn
	yo = *(*int64)(unsafe.Add(a, uint32(b)+572))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = yo
	sY = *(*int32)(unsafe.Add(a, uint32(b)+580))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = sY
	ol = *(*int64)(unsafe.Add(a, uint32(b)+556))
	cZ = base.I32_wrap_i64(ol)
	c0 = G
	c1 = z
	c2 = base.I32_wrap_i64(int64(uint64(ol) >> 32))
	c3 = hb
	goto G
aI:
	yl = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = yl
	ym = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ym
	sW = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = sW
	bT = l0
	d6 = b
	nO = lY
	nP = lZ
	nQ = l5
	ot = ok<<32 | base.I64_extend_i32_u(l4)
	goto aE
b5:
	sL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g8 = m.Env.PyObject_Dir(m, sL)
	a = m.M
	if g8 != 0 {
		goto dv
	}
	e9 = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e9 == 0 {
		goto dy
	}
	sM = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	sO = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[25])))
	if sO == 2 {
		goto dz
	}
	Fn187(m, b+863)
	a = m.M
dz:
	sP = m.G1
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[26])))
	if sN == sQ {
		goto du
	}
	fa = b + 824
	lW = 0
	sR = m.G0
	lX = 48
	Q = sR - lX
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = e9
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(Q)+8)) = uint8(lW)
	*(*uint8)(unsafe.Add(a, uint32(Q)+36)) = uint8(lW)
	sS = 1
	*(*uint8)(unsafe.Add(a, uint32(Q)+47)) = uint8(sS)
	Fn3039(m, Q+36, Q+47)
	a = m.M
	ye = *(*int64)(unsafe.Add(a, uint32(Q)+32))
	*(*int64)(unsafe.Add(a, uint32(fa)+24)) = ye
	yf = *(*int64)(unsafe.Add(a, uint32(Q)+24))
	*(*int64)(unsafe.Add(a, uint32(fa)+16)) = yf
	yg = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(fa)+8)) = yg
	yh = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(fa))) = yh
	m.G0 = Q + lX
dA:
	g9 = b + 836
	yi = *(*int64)(unsafe.Add(a, uint32(g9)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = yi
	yj = *(*int64)(unsafe.Add(a, uint32(g9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = yj
	sT = *(*int32)(unsafe.Add(a, uint32(g9)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = sT
	yk = int64(*(*uint32)(unsafe.Add(a, uint32(b)+832)))
	sU = *(*int32)(unsafe.Add(a, uint32(b)+828))
	sV = *(*int32)(unsafe.Add(a, uint32(b)+824))
	Fn1971(m, b+344)
	a = m.M
	lY = sV
	lZ = dI
	l4 = sU
	l5 = 1
	ok = yk
	goto aI
k:
	Fn1971(m, b+344)
	a = m.M
	sK = *(*int32)(unsafe.Add(a, uint32(b)+680))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = sK
	yc = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = yc
	yd = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = yd
	c9 = l0
	L = b
	hM = cN
	hN = cO
	fA = cP
	h0 = dd
	goto U
b4:
	sE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn1970(m, b+736, sE)
	a = m.M
	hX = *(*int64)(unsafe.Add(a, uint32(b)+748))
	lT = *(*int32)(unsafe.Add(a, uint32(b)+744))
	lU = *(*int32)(unsafe.Add(a, uint32(b)+740))
	lV = *(*int32)(unsafe.Add(a, uint32(b)+736))
	if lV == -1 {
		goto dB
	}
	sF = *(*int32)(unsafe.Add(a, uint32(b)+772))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = sF
	x7 = *(*int64)(unsafe.Add(a, uint32(b)+764))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = x7
	x8 = *(*int64)(unsafe.Add(a, uint32(b)+756))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x8
	Fn1971(m, b+344)
	a = m.M
	lY = lT
	lZ = lU
	l4 = base.I32_wrap_i64(hX)
	l5 = lV
	ok = int64(uint64(hX) >> 32)
	goto aI
b1:
	sx = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if sx == 0 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	lO = l0 + 4
	x6 = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(lO))) = x6
	sy = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(lO)+8)) = sy
	switch J {
	case 0:
		goto dD
	case 1:
		goto dE
	default:
		am = b
		goto e
	}
b2:
	j9 = dJ
	goto b3
am:
	lN = m.G1
	sv = m.G0
	bH = sv - 32
	m.G0 = bH
	*(*int32)(unsafe.Add(a, uint32(bH)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = lN + 50068
	sw = 1
	*(*uint16)(unsafe.Add(a, uint32(bH)+28)) = uint16(sw)
	*(*int32)(unsafe.Add(a, uint32(bH)+24)) = lN + 495428
	*(*int32)(unsafe.Add(a, uint32(bH)+20)) = bH + 12
	Fn2771(m, bH+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dF:
	goto am
b8:
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = gE
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = gE
	q8 = m.Env.PyDict_Next(m, kf, b+300, b+664, b+736)
	a = m.M
	if q8 == gE {
		goto dG
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = q9 + -1
	y = *(*int32)(unsafe.Add(a, uint32(b)+664))
	kh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kh {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = kh + 1
dH:
	E = *(*int32)(unsafe.Add(a, uint32(b)+736))
	ki = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ki {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ki + 1
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = E
	Fn1965(m, b+440, b+88, 1, 0)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+448))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+444))
	gF = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if gF != -1 {
		goto dJ
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+452))
	ra = base.B2i32(ab == -2)
	if ra == 0 {
		goto dK
	}
	Fn1263(m, b+736, B)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(b)+744))
	do = *(*int32)(unsafe.Add(a, uint32(b)+740))
	kj = *(*int32)(unsafe.Add(a, uint32(b)+736))
	if kj == -1 {
		goto dL
	}
	w7 = *(*int64)(unsafe.Add(a, uint32(b)+756))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = w7
	w8 = *(*int64)(unsafe.Add(a, uint32(b)+764))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = w8
	rb = *(*int32)(unsafe.Add(a, uint32(b)+772))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = rb
	w9 = *(*int64)(unsafe.Add(a, uint32(b)+748))
	cK = dn
	cL = do
	cM = kj
	dc = w9
H:
	lp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < lp {
		aT = cK
		aU = cL
		aV = cM
		bn = dc
		goto x
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = lq
	if lq != 0 {
		aT = cK
		aU = cL
		aV = cM
		bn = dc
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	aT = cK
	aU = cL
	aV = cM
	bn = dc
x:
	lr = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < lr {
		goto aJ
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ls
	if ls != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aJ:
	lt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < lt {
		goto aK
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = lu
	if lu != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aK:
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	lv = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < lv {
		goto aL
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(g6))) = lw
	if lw != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, g6)
	a = m.M
aL:
	lx = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if lx == 0 {
		cN = aT
		cO = aU
		cP = aV
		dd = bn
		goto k
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+484))
	if g7 == 0 {
		cN = aT
		cO = aU
		cP = aV
		dd = bn
		goto k
	}
	ly = g7 << 3
	if ly+g7 == -17 {
		cN = aT
		cO = aU
		cP = aV
		dd = bn
		goto k
	}
	lz = aT
	lA = aU
	lB = lx
	lC = aV
	lD = ly
	oi = bn
dM:
	m.Env.Free(m, lB-lD+-8)
	a = m.M
	cN = lz
	cO = lA
	cP = lC
	dd = oi
	goto k
y:
	st = *(*int32)(unsafe.Add(a, uint32(b)+304))
	lM = *(*int32)(unsafe.Add(a, uint32(b)+296))
	su = *(*int32)(unsafe.Add(a, uint32(lM)+8))
	if st == su {
		dM = dT
		dl = dU
		kf = lM
		aa = ee
		goto b7
	}
	goto dF
aM:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	dT = lK
	dU = lL
	ee = oj
	goto y
f:
	if ab == -2 {
		goto dN
	}
	if ab < 1 {
		goto I
	}
	m.Env.Free(m, B)
	a = m.M
I:
	lG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < lG {
		goto aN
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = lH
	if lH != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aN:
	lI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < lI {
		dT = av
		dU = aw
		ee = aK
		goto y
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = lJ
	if lJ != 0 {
		dT = av
		dU = aw
		ee = aK
		goto y
	}
	lK = av
	lL = aw
	oj = aK
	goto aM
J:
	if ab < 1 {
		aT = dQ
		aU = dR
		aV = dS
		bn = ed
		goto x
	}
	m.Env.Free(m, B)
	a = m.M
	aT = dQ
	aU = dR
	aV = dS
	bn = ed
	goto x
dO:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	switch dz & 255 {
	default:
	case 1:
		goto dP
	case 2:
		av = P
		aw = ac
		aK = aa
		goto f
	}
	rD = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if rD != 0 {
		db = aa
		goto dQ
	}
	rE = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[27])))
	if kS != 0 {
		gT = kS
		goto dR
	}
	rF = Fn267(m)
	a = m.M
	gT = rF
dR:
	rG = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(gT)+4))
	rI = *(*int32)(unsafe.Add(a, uint32(gT)))
	kT = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[28])))
	if kT != 0 {
		eU = kT
		goto dS
	}
	rJ = Fn268(m)
	a = m.M
	eU = rJ
dS:
	rK = *(*int32)(unsafe.Add(a, uint32(rH)+12))
	rL = m.T0[rK].(func(*base.Module, int32) int32)(m, rI)
	a = m.M
	bc = *(*int64)(unsafe.Add(a, uint32(eU)))
	eb = *(*int64)(unsafe.Add(a, uint32(eU+8)))
	eV = eU + 32
	ec = eb ^ base.I64_extend_i32_u(rL)
	j = 56
	k = 65280
	l = 40
	n = 16711680
	o = 24
	p = 4278190080
	q = 8
	bd = -6364136223846793006
	b9 = (ec<<(uint(j)%64) | ec&k<<(uint(l)%64) | (ec&n<<(uint(o)%64) | ec&p<<(uint(q)%64)) | (int64(uint64(eb)>>(uint(q)%64))&p | int64(uint64(eb)>>(uint(o)%64))&n | (int64(uint64(eb)>>(uint(l)%64))&k | int64(uint64(eb)>>(uint(j)%64))))) * bd
	be = 3278503208170049880
	fG = b9<<(uint(j)%64) | b9&k<<(uint(l)%64) | (b9&n<<(uint(o)%64) | b9&p<<(uint(q)%64)) | (int64(uint64(b9)>>(uint(q)%64))&p | int64(uint64(b9)>>(uint(o)%64))&n | (int64(uint64(b9)>>(uint(l)%64))&k | int64(uint64(b9)>>(uint(j)%64)))) ^ ec*be
	ob = *(*int64)(unsafe.Add(a, uint32(eV)+24))
	bf = fG ^ ob
	ca = (bf<<(uint(j)%64) | bf&k<<(uint(l)%64) | (bf&n<<(uint(o)%64) | bf&p<<(uint(q)%64)) | (int64(uint64(bf)>>(uint(q)%64))&p | int64(uint64(bf)>>(uint(o)%64))&n | (int64(uint64(bf)>>(uint(l)%64))&k | int64(uint64(bf)>>(uint(j)%64))))) * bd
	oc = *(*int64)(unsafe.Add(a, uint32(eV)))
	bg = bf*be ^ (ca<<(uint(j)%64) | ca&k<<(uint(l)%64) | (ca&n<<(uint(o)%64) | ca&p<<(uint(q)%64)) | (int64(uint64(ca)>>(uint(q)%64))&p | int64(uint64(ca)>>(uint(o)%64))&n | (int64(uint64(ca)>>(uint(l)%64))&k | int64(uint64(ca)>>(uint(j)%64))))) ^ oc
	cb = (bg<<(uint(j)%64) | bg&k<<(uint(l)%64) | (bg&n<<(uint(o)%64) | bg&p<<(uint(q)%64)) | (int64(uint64(bg)>>(uint(q)%64))&p | int64(uint64(bg)>>(uint(o)%64))&n | (int64(uint64(bg)>>(uint(l)%64))&k | int64(uint64(bg)>>(uint(j)%64))))) * bd
	aG = cb<<(uint(j)%64) | cb&k<<(uint(l)%64) | (cb&n<<(uint(o)%64) | cb&p<<(uint(q)%64)) | (int64(uint64(cb)>>(uint(q)%64))&p | int64(uint64(cb)>>(uint(o)%64))&n | (int64(uint64(cb)>>(uint(l)%64))&k | int64(uint64(cb)>>(uint(j)%64)))) ^ bg*be
	fH = bc ^ -1
	cc = (aG<<(uint(j)%64) | aG&k<<(uint(l)%64) | (aG&n<<(uint(o)%64) | aG&p<<(uint(q)%64)) | (int64(uint64(aG)>>(uint(q)%64))&p | int64(uint64(aG)>>(uint(o)%64))&n | (int64(uint64(aG)>>(uint(l)%64))&k | int64(uint64(aG)>>(uint(j)%64))))) * fH
	fI = bc<<(uint(j)%64) | bc&k<<(uint(l)%64) | (bc&n<<(uint(o)%64) | bc&p<<(uint(q)%64)) | (int64(uint64(bc)>>(uint(q)%64))&p | int64(uint64(bc)>>(uint(o)%64))&n | (int64(uint64(bc)>>(uint(l)%64))&k | int64(uint64(bc)>>(uint(j)%64))))
	*(*int64)(unsafe.Add(a, uint32(au)+24)) = base.I64_rotl(cc<<(uint(j)%64)|cc&k<<(uint(l)%64)|(cc&n<<(uint(o)%64)|cc&p<<(uint(q)%64))|(int64(uint64(cc)>>(uint(q)%64))&p|int64(uint64(cc)>>(uint(o)%64))&n|(int64(uint64(cc)>>(uint(l)%64))&k|int64(uint64(cc)>>(uint(j)%64))))^aG*fI, aG)
	od = *(*int64)(unsafe.Add(a, uint32(eV)+16))
	bh = fG ^ od
	cd = (bh<<(uint(j)%64) | bh&k<<(uint(l)%64) | (bh&n<<(uint(o)%64) | bh&p<<(uint(q)%64)) | (int64(uint64(bh)>>(uint(q)%64))&p | int64(uint64(bh)>>(uint(o)%64))&n | (int64(uint64(bh)>>(uint(l)%64))&k | int64(uint64(bh)>>(uint(j)%64))))) * bd
	oe = *(*int64)(unsafe.Add(a, uint32(eV)+8))
	bi = bh*be ^ (cd<<(uint(j)%64) | cd&k<<(uint(l)%64) | (cd&n<<(uint(o)%64) | cd&p<<(uint(q)%64)) | (int64(uint64(cd)>>(uint(q)%64))&p | int64(uint64(cd)>>(uint(o)%64))&n | (int64(uint64(cd)>>(uint(l)%64))&k | int64(uint64(cd)>>(uint(j)%64))))) ^ oe
	ce = (bi<<(uint(j)%64) | bi&k<<(uint(l)%64) | (bi&n<<(uint(o)%64) | bi&p<<(uint(q)%64)) | (int64(uint64(bi)>>(uint(q)%64))&p | int64(uint64(bi)>>(uint(o)%64))&n | (int64(uint64(bi)>>(uint(l)%64))&k | int64(uint64(bi)>>(uint(j)%64))))) * bd
	aH = ce<<(uint(j)%64) | ce&k<<(uint(l)%64) | (ce&n<<(uint(o)%64) | ce&p<<(uint(q)%64)) | (int64(uint64(ce)>>(uint(q)%64))&p | int64(uint64(ce)>>(uint(o)%64))&n | (int64(uint64(ce)>>(uint(l)%64))&k | int64(uint64(ce)>>(uint(j)%64)))) ^ bi*be
	cf = (aH<<(uint(j)%64) | aH&k<<(uint(l)%64) | (aH&n<<(uint(o)%64) | aH&p<<(uint(q)%64)) | (int64(uint64(aH)>>(uint(q)%64))&p | int64(uint64(aH)>>(uint(o)%64))&n | (int64(uint64(aH)>>(uint(l)%64))&k | int64(uint64(aH)>>(uint(j)%64))))) * fH
	*(*int64)(unsafe.Add(a, uint32(au)+16)) = base.I64_rotl(cf<<(uint(j)%64)|cf&k<<(uint(l)%64)|(cf&n<<(uint(o)%64)|cf&p<<(uint(q)%64))|(int64(uint64(cf)>>(uint(q)%64))&p|int64(uint64(cf)>>(uint(o)%64))&n|(int64(uint64(cf)>>(uint(l)%64))&k|int64(uint64(cf)>>(uint(j)%64))))^aH*fI, aH)
	bj = fG ^ oe
	cg = (bj<<(uint(j)%64) | bj&k<<(uint(l)%64) | (bj&n<<(uint(o)%64) | bj&p<<(uint(q)%64)) | (int64(uint64(bj)>>(uint(q)%64))&p | int64(uint64(bj)>>(uint(o)%64))&n | (int64(uint64(bj)>>(uint(l)%64))&k | int64(uint64(bj)>>(uint(j)%64))))) * bd
	bk = ob ^ (bj*be ^ (cg<<(uint(j)%64) | cg&k<<(uint(l)%64) | (cg&n<<(uint(o)%64) | cg&p<<(uint(q)%64)) | (int64(uint64(cg)>>(uint(q)%64))&p | int64(uint64(cg)>>(uint(o)%64))&n | (int64(uint64(cg)>>(uint(l)%64))&k | int64(uint64(cg)>>(uint(j)%64))))))
	ch = (bk<<(uint(j)%64) | bk&k<<(uint(l)%64) | (bk&n<<(uint(o)%64) | bk&p<<(uint(q)%64)) | (int64(uint64(bk)>>(uint(q)%64))&p | int64(uint64(bk)>>(uint(o)%64))&n | (int64(uint64(bk)>>(uint(l)%64))&k | int64(uint64(bk)>>(uint(j)%64))))) * bd
	aI = ch<<(uint(j)%64) | ch&k<<(uint(l)%64) | (ch&n<<(uint(o)%64) | ch&p<<(uint(q)%64)) | (int64(uint64(ch)>>(uint(q)%64))&p | int64(uint64(ch)>>(uint(o)%64))&n | (int64(uint64(ch)>>(uint(l)%64))&k | int64(uint64(ch)>>(uint(j)%64)))) ^ bk*be
	ci = (aI<<(uint(j)%64) | aI&k<<(uint(l)%64) | (aI&n<<(uint(o)%64) | aI&p<<(uint(q)%64)) | (int64(uint64(aI)>>(uint(q)%64))&p | int64(uint64(aI)>>(uint(o)%64))&n | (int64(uint64(aI)>>(uint(l)%64))&k | int64(uint64(aI)>>(uint(j)%64))))) * fH
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = base.I64_rotl(ci<<(uint(j)%64)|ci&k<<(uint(l)%64)|(ci&n<<(uint(o)%64)|ci&p<<(uint(q)%64))|(int64(uint64(ci)>>(uint(q)%64))&p|int64(uint64(ci)>>(uint(o)%64))&n|(int64(uint64(ci)>>(uint(l)%64))&k|int64(uint64(ci)>>(uint(j)%64))))^aI*fI, aI)
	bl = fG ^ oc
	cj = (bl<<(uint(j)%64) | bl&k<<(uint(l)%64) | (bl&n<<(uint(o)%64) | bl&p<<(uint(q)%64)) | (int64(uint64(bl)>>(uint(q)%64))&p | int64(uint64(bl)>>(uint(o)%64))&n | (int64(uint64(bl)>>(uint(l)%64))&k | int64(uint64(bl)>>(uint(j)%64))))) * bd
	bm = od ^ (bl*be ^ (cj<<(uint(j)%64) | cj&k<<(uint(l)%64) | (cj&n<<(uint(o)%64) | cj&p<<(uint(q)%64)) | (int64(uint64(cj)>>(uint(q)%64))&p | int64(uint64(cj)>>(uint(o)%64))&n | (int64(uint64(cj)>>(uint(l)%64))&k | int64(uint64(cj)>>(uint(j)%64))))))
	ck = (bm<<(uint(j)%64) | bm&k<<(uint(l)%64) | (bm&n<<(uint(o)%64) | bm&p<<(uint(q)%64)) | (int64(uint64(bm)>>(uint(q)%64))&p | int64(uint64(bm)>>(uint(o)%64))&n | (int64(uint64(bm)>>(uint(l)%64))&k | int64(uint64(bm)>>(uint(j)%64))))) * bd
	aJ = ck<<(uint(j)%64) | ck&k<<(uint(l)%64) | (ck&n<<(uint(o)%64) | ck&p<<(uint(q)%64)) | (int64(uint64(ck)>>(uint(q)%64))&p | int64(uint64(ck)>>(uint(o)%64))&n | (int64(uint64(ck)>>(uint(l)%64))&k | int64(uint64(ck)>>(uint(j)%64)))) ^ bm*be
	cl = (aJ<<(uint(j)%64) | aJ&k<<(uint(l)%64) | (aJ&n<<(uint(o)%64) | aJ&p<<(uint(q)%64)) | (int64(uint64(aJ)>>(uint(q)%64))&p | int64(uint64(aJ)>>(uint(o)%64))&n | (int64(uint64(aJ)>>(uint(l)%64))&k | int64(uint64(aJ)>>(uint(j)%64))))) * fH
	*(*int64)(unsafe.Add(a, uint32(au))) = base.I64_rotl(cl<<(uint(j)%64)|cl&k<<(uint(l)%64)|(cl&n<<(uint(o)%64)|cl&p<<(uint(q)%64))|(int64(uint64(cl)>>(uint(q)%64))&p|int64(uint64(cl)>>(uint(o)%64))&n|(int64(uint64(cl)>>(uint(l)%64))&k|int64(uint64(cl)>>(uint(j)%64))))^aJ*fI, aJ)
	kU = m.G1
	fJ = *(*int64)(unsafe.Add(a, uint32(kU)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fJ
	of = *(*int64)(unsafe.Add(a, uint32(kU)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = of
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = of
	xG = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = xG
	xH = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = xH
	xI = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = xI
	xJ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = xJ
	rM = *(*int32)(unsafe.Add(a, uint32(b)+676))
	if rM != 0 {
		goto dT
	}
	kV = 0
dU:
	kW = I - kV
	if uint32(kW) <= uint32(base.I32_wrap_i64(fJ)) {
		goto dV
	}
	rN = Fn1967(m, b+664, kW, b+680)
	a = m.M
dV:
	if I == 0 {
		goto dW
	}
	kX = I
	eW = dA + 64
dX:
	rO = *(*int32)(unsafe.Add(a, uint32(eW+-4)))
	rP = *(*int32)(unsafe.Add(a, uint32(eW)))
	Fn1958(m, b+664, rO, rP)
	a = m.M
	kY = kX + -1
	if kY != 0 {
		kX = kY
		eW = eW + 76
		goto dX
	}
dW:
	xK = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = xK
	xL = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = xL
	xM = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = xM
	xN = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = xN
	xO = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = xO
	xP = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = xP
	db = fJ
dQ:
	rQ = Fn1966(m, b+480, ac, P)
	a = m.M
	if rQ != 0 {
		av = P
		aw = ac
		aK = db
		goto f
	}
	if ab != -2 {
		goto dY
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741824 <= kZ {
		aj = B
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = kZ + 1
	aj = B
V:
	if eL == 0 {
		goto dZ
	}
	eX = *(*int32)(unsafe.Add(a, uint32(y)))
	if J == -1 {
		goto d0
	}
	if 1073741823 < eX {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = eX + 1
d1:
	Fn1312(m, b+736, y)
	a = m.M
	k0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < k0 {
		goto aP
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = k1
	if k1 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aP:
	gU = 0
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+736))
	if J != k2 {
		bF = P
		dp = gU
		goto z
	}
	switch J {
	default:
	case 1:
		goto d2
	case 2:
		goto d3
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b)+356))
	rX = *(*int32)(unsafe.Add(a, uint32(b)+748))
	if eY != rX {
		bF = eY
		dp = gU
		goto z
	}
	rY = *(*int32)(unsafe.Add(a, uint32(b)+352))
	rZ = *(*int32)(unsafe.Add(a, uint32(b)+744))
	r0 = m.Env.Memcmp(m, rY, rZ, eY)
	a = m.M
	bF = eY
	dp = base.B2i32(r0 == 0)
z:
	switch k2 {
	case 0:
		goto d4
	case 1:
		goto d5
	default:
		aS = bF
	}
o:
	if dp == 0 {
		bG = aS
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(ep)
	Fn1889(m, b+592, dJ, b+264, l3)
	a = m.M
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+592))
	switch k7 + 1 {
	case 0:
		lm = aS
		goto aQ
	case 1:
		goto d6
	default:
		dP = k7
	}
d7:
	xU = *(*int64)(unsafe.Add(a, uint32(b)+612))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = xU
	xV = *(*int64)(unsafe.Add(a, uint32(b)+620))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = xV
	se = *(*int32)(unsafe.Add(a, uint32(b)+628))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = se
	fK = *(*int64)(unsafe.Add(a, uint32(b)+604))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+600))
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+596))
	ld = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ld {
		goto aR
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = le
	if le != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	if ab != -2 {
		dQ = e3
		dR = e4
		dS = dP
		ed = fK
		goto J
	}
	cK = e3
	cL = e4
	cM = dP
	dc = fK
	goto H
p:
	kH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < kH {
		goto aS
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = kI
	if kI != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aS:
	kJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kJ {
		dT = bD
		dU = bE
		ee = b8
		goto y
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kK
	if kK == 0 {
		lK = bD
		lL = bE
		oj = b8
		goto aM
	}
	dT = bD
	dU = bE
	ee = b8
	goto y
dJ:
	hW = *(*int64)(unsafe.Add(a, uint32(b)+452))
	if gF == 0 {
		goto d8
	}
	re = *(*int32)(unsafe.Add(a, uint32(b)+476))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = re
	xa = *(*int64)(unsafe.Add(a, uint32(b)+468))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = xa
	xb = *(*int64)(unsafe.Add(a, uint32(b)+460))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = xb
	aT = B
	aU = ab
	aV = gF
	bn = hW
	goto x
dL:
	rd = Fn1966(m, eM, do, dn)
	a = m.M
	if rd == 0 {
		P = dn
		ac = do
		goto aO
	}
	kq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kq {
		bD = dn
		bE = do
		b8 = aa
		goto p
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kr
	if kr != 0 {
		bD = dn
		bE = do
		b8 = aa
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	bD = dn
	bE = do
	b8 = aa
	goto p
dK:
	rc = Fn1966(m, eM, B, dm)
	a = m.M
	if rc == 0 {
		P = dm
		ac = B
		goto aO
	}
	if ab < 1 {
		bD = dm
		bE = B
		b8 = aa
		goto p
	}
	m.Env.Free(m, B)
	a = m.M
	bD = dm
	bE = B
	b8 = aa
	goto p
dG:
	gG = *(*int32)(unsafe.Add(a, uint32(b)+296))
	kk = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < kk {
		goto aT
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(gG))) = kl
	if kl != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
aT:
	km = -1
	kn = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if kn == 0 {
		cN = dM
		cO = dl
		cP = km
		dd = aa
		goto k
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b)+484))
	if gH == 0 {
		cN = dM
		cO = dl
		cP = km
		dd = aa
		goto k
	}
	ko = -1
	kp = gH << 3
	if kp+gH != -17 {
		lz = dM
		lA = dl
		lB = kn
		lC = ko
		lD = kp
		oi = aa
		goto dM
	}
	cN = dM
	cO = dl
	cP = ko
	dd = aa
	goto k
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = B
	ks = base.I32_wrap_i64(hW)
	kt = ks * 72
	gI = B + kt
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = gI
	if ks == 0 {
		gQ = B
		goto W
	}
	V = B
	ku = kt
d9:
	eN = *(*int32)(unsafe.Add(a, uint32(V+56)))
	if eN == -2 {
		goto ea
	}
	xc = *(*int64)(unsafe.Add(a, uint32(V+60)))
	*(*int64)(unsafe.Add(a, uint32(ke))) = xc
	rf = *(*int32)(unsafe.Add(a, uint32(V+68)))
	*(*int32)(unsafe.Add(a, uint32(ke)+8)) = rf
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = eN
	xd = *(*int64)(unsafe.Add(a, uint32(V)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = xd
	xe = *(*int64)(unsafe.Add(a, uint32(V)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = xe
	xf = *(*int64)(unsafe.Add(a, uint32(V)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = xf
	xg = *(*int64)(unsafe.Add(a, uint32(V)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = xg
	xh = *(*int64)(unsafe.Add(a, uint32(V)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = xh
	xi = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = xi
	xj = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = xj
	kv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kv {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = kv + 1
eb:
	Fn1312(m, b+664, y)
	a = m.M
	kw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kw {
		goto aU
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kx
	if kx != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aU:
	if eN == -1 {
		goto ec
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+656))
	if gJ != eN {
		goto aV
	}
	eO = b + 648
	rg = m.G0
	cG = rg - 16
	m.G0 = cG
	gK = 4
	ky = *(*int32)(unsafe.Add(a, uint32(eO)))
	rh = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	kz = ky << 1
	if uint32(gK) < uint32(kz) {
		goto ed
	}
	gL = gK
ee:
	Fn259(m, cG+gK, ky, rh, gL, 8, 16)
	a = m.M
	ri = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	if ri != 1 {
		goto ef
	}
	rj = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	rk = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	Fn257(m, rj, rk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eg:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gQ
	Fn1885(m, b+544)
	a = m.M
	bD = gI
	bE = dl
	b8 = hW
	goto p
ea:
	gQ = V + 72
	goto W
eh:
	gQ = gI
	goto W
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = kB
	kC = b + 736
	kD = 72
	base.MemoryCopy(m, kC, b+592, kD)
	Fn979(m, au)
	a = m.M
	dN = m.G1
	xo = *(*int64)(unsafe.Add(a, uint32(dN)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(au)+32)) = xo
	xp = *(*int64)(unsafe.Add(a, uint32(dN)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(au)+24)) = xp
	xq = *(*int64)(unsafe.Add(a, uint32(dN)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(au)+16)) = xq
	xr = *(*int64)(unsafe.Add(a, uint32(dN)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = xr
	xs = *(*int64)(unsafe.Add(a, uint32(dN)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(au))) = xs
	base.MemoryCopy(m, b+664, kC, kD)
	gM = *(*int32)(unsafe.Add(a, uint32(b)+36))
	rn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if gM != rn {
		goto aX
	}
	eQ = b + 28
	ro = m.G0
	cH = ro - 16
	m.G0 = cH
	gN = 4
	kE = *(*int32)(unsafe.Add(a, uint32(eQ)))
	rp = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	kF = kE << 1
	if uint32(gN) < uint32(kF) {
		goto ei
	}
	gO = gN
ej:
	Fn259(m, cH+gN, kE, rp, gO, 8, 72)
	a = m.M
	rq = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	if rq != 1 {
		goto ek
	}
	rr = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	rs = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	Fn257(m, rr, rs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ec:
	eP = m.Env.Malloc(m, int32(48))
	a = m.M
	if eP == 0 {
		goto eg
	}
	xm = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(eP)+8)) = xm
	xn = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(eP))) = xn
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = 3
	kB = 1
	goto aW
aV:
	rm = *(*int32)(unsafe.Add(a, uint32(b)+652))
	kA = rm + gJ<<4
	xk = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(kA))) = xk
	xl = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(kA)+8)) = xl
	kB = gJ + 1
	goto aW
ed:
	gL = kz
	goto ee
ef:
	rl = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	*(*int32)(unsafe.Add(a, uint32(eO))) = gL
	*(*int32)(unsafe.Add(a, uint32(eO)+4)) = rl
	m.G0 = cG + 16
	goto aV
aX:
	gP = 72
	ru = *(*int32)(unsafe.Add(a, uint32(b)+32))
	base.MemoryCopy(m, ru+gM*gP, b+664, gP)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gM + 1
	kG = ku + -72
	if kG != 0 {
		V = V + gP
		ku = kG
		goto d9
	}
	goto eh
ei:
	gO = kF
	goto ej
ek:
	rt = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = gO
	*(*int32)(unsafe.Add(a, uint32(eQ)+4)) = rt
	m.G0 = cH + 16
	goto aX
dP:
	kL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kL {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = kL + 1
el:
	kM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < kM {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = kM + 1
em:
	Fn1312(m, b+664, y)
	a = m.M
	kN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kN {
		goto aY
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kO
	if kO != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aY:
	eR = m.Env.Malloc(m, int32(48))
	a = m.M
	if eR == 0 {
		goto dO
	}
	xt = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(eR)+8)) = xt
	xu = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(eR))) = xu
	dO = m.G1
	xv = *(*int64)(unsafe.Add(a, uint32(dO)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(dL)+32)) = xv
	xw = *(*int64)(unsafe.Add(a, uint32(dO)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(dL)+24)) = xw
	xx = *(*int64)(unsafe.Add(a, uint32(dO)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(dL)+16)) = xx
	xy = *(*int64)(unsafe.Add(a, uint32(dO)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(dL)+8)) = xy
	xz = *(*int64)(unsafe.Add(a, uint32(dO)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(dL))) = xz
	eS = *(*int32)(unsafe.Add(a, uint32(b)+36))
	rv = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if eS != rv {
		goto aZ
	}
	eT = b + 28
	rw = m.G0
	cI = rw - 16
	m.G0 = cI
	gR = 4
	kP = *(*int32)(unsafe.Add(a, uint32(eT)))
	rx = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	kQ = kP << 1
	if uint32(gR) < uint32(kQ) {
		goto en
	}
	gS = gR
eo:
	Fn259(m, cI+gR, kP, rx, gS, 8, 72)
	a = m.M
	ry = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	if ry != 1 {
		goto ep
	}
	rz = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	rA = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	Fn257(m, rz, rA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	rC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ai = rC + eS*72
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(ai))) = -1
	xA = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = xA
	kR = 1
	*(*int32)(unsafe.Add(a, uint32(ai)+64)) = kR
	*(*int32)(unsafe.Add(a, uint32(ai)+60)) = eR
	*(*int32)(unsafe.Add(a, uint32(ai)+56)) = 3
	xB = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = xB
	xC = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = xC
	xD = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(ai)+32)) = xD
	xE = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(ai)+40)) = xE
	xF = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(ai)+48)) = xF
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eS + kR
	av = eS
	aw = ac
	aK = aa
	goto f
en:
	gS = kQ
	goto eo
ep:
	rB = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	*(*int32)(unsafe.Add(a, uint32(eT))) = gS
	*(*int32)(unsafe.Add(a, uint32(eT)+4)) = rB
	m.G0 = cI + 16
	goto aZ
dT:
	kV = int32(uint32(I) >> 1)
	goto dU
dY:
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if rR != 0 {
		rS = Fn353(m, B, dm)
		a = m.M
		aj = rS
		goto V
	}
	rT = Fn1968(m, B, dm)
	a = m.M
	aj = rT
	goto V
aQ:
	sp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	sq = *(*int32)(unsafe.Add(a, uint32(b)+596))
	Fn544(m, b+736, sp, aj, sq)
	a = m.M
	sr = *(*int32)(unsafe.Add(a, uint32(b)+736))
	if sr == 0 {
		av = lm
		aw = ac
		aK = db
		goto f
	}
	x4 = *(*int64)(unsafe.Add(a, uint32(b)+756))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = x4
	x5 = *(*int64)(unsafe.Add(a, uint32(b)+764))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = x5
	ss = *(*int32)(unsafe.Add(a, uint32(b)+772))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = ss
	oh = *(*int64)(unsafe.Add(a, uint32(b)+748))
	ln = *(*int32)(unsafe.Add(a, uint32(b)+744))
	lo = 1
	if ab != -2 {
		dQ = ln
		dR = ac
		dS = lo
		ed = oh
		goto J
	}
	cK = ln
	cL = ac
	cM = lo
	dc = oh
	goto H
aR:
	if ab == -2 {
		cK = e3
		cL = e4
		cM = dP
		dc = fK
		goto H
	}
	dQ = e3
	dR = e4
	dS = dP
	ed = fK
	goto J
a0:
	lk = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < lk {
		av = e7
		aw = e8
		aK = db
		goto f
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ll
	if ll != 0 {
		av = e7
		aw = e8
		aK = db
		goto f
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	av = e7
	aw = e8
	aK = db
	goto f
d6:
	Fn1266(m, b+592|4)
	a = m.M
	e7 = aS
	e8 = ac
	goto a0
eq:
	lf = *(*int32)(unsafe.Add(a, uint32(b)+604))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+600))
	sf = *(*int32)(unsafe.Add(a, uint32(b)+596))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = sf
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = e5
	gW = lf * 72
	gX = e5 + gW
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = gX
	if lf == 0 {
		g4 = gW
		g5 = e5
		goto X
	}
	gY = gW
	W = e5
er:
	lg = *(*int32)(unsafe.Add(a, uint32(W+56)))
	if lg == -2 {
		goto es
	}
	xW = *(*int64)(unsafe.Add(a, uint32(W+60)))
	*(*int64)(unsafe.Add(a, uint32(kd))) = xW
	sg = *(*int32)(unsafe.Add(a, uint32(W+68)))
	*(*int32)(unsafe.Add(a, uint32(kd)+8)) = sg
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = lg
	xX = *(*int64)(unsafe.Add(a, uint32(W)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = xX
	xY = *(*int64)(unsafe.Add(a, uint32(W)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = xY
	xZ = *(*int64)(unsafe.Add(a, uint32(W)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = xZ
	x0 = *(*int64)(unsafe.Add(a, uint32(W)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = x0
	x1 = *(*int64)(unsafe.Add(a, uint32(W)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = x1
	x2 = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = x2
	x3 = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = x3
	lh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < lh {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = lh + 1
et:
	Fn1969(m, b+736, b+664, y)
	a = m.M
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	sh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if gZ != sh {
		goto a1
	}
	e6 = b + 28
	si = m.G0
	cJ = si - 16
	m.G0 = cJ
	g0 = 4
	li = *(*int32)(unsafe.Add(a, uint32(e6)))
	sj = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	lj = li << 1
	if uint32(g0) < uint32(lj) {
		goto eu
	}
	g1 = g0
ev:
	Fn259(m, cJ+g0, li, sj, g1, 8, 72)
	a = m.M
	sk = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	if sk != 1 {
		goto ew
	}
	sl = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	sm = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	Fn257(m, sl, sm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	sd = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(sd)
	Fn1889(m, b+592, dJ, b+264, l3)
	a = m.M
	lc = *(*int32)(unsafe.Add(a, uint32(b)+592))
	switch lc + 1 {
	case 0:
		lm = bG
		goto aQ
	case 1:
		goto eq
	default:
		dP = lc
		goto d7
	}
d0:
	if 1073741823 < eX {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = eX + 1
ex:
	Fn1312(m, b+736, y)
	a = m.M
	k8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < k8 {
		goto a2
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = k9
	if k9 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a2:
	r8 = *(*int32)(unsafe.Add(a, uint32(b)+736))
	switch r8 {
	case 0:
		goto ey
	case 1:
		goto ez
	default:
		bG = P
		goto g
	}
d2:
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+356))
	r1 = *(*int32)(unsafe.Add(a, uint32(b)+748))
	if eZ != r1 {
		bF = eZ
		dp = gU
		goto z
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	r3 = *(*int32)(unsafe.Add(a, uint32(b)+744))
	r4 = m.Env.Memcmp(m, r2, r3, eZ)
	a = m.M
	bF = eZ
	dp = base.B2i32(r4 == 0)
	goto z
d3:
	xS = *(*int64)(unsafe.Add(a, uint32(b)+352))
	xT = *(*int64)(unsafe.Add(a, uint32(b)+744))
	bF = P
	dp = base.B2i32(xS == xT)
	goto z
dZ:
	k3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < k3 {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = k3 + 1
eA:
	rU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn544(m, b+736, rU, aj, E)
	a = m.M
	rV = *(*int32)(unsafe.Add(a, uint32(b)+736))
	if rV == 0 {
		av = P
		aw = ac
		aK = db
		goto f
	}
	xQ = *(*int64)(unsafe.Add(a, uint32(b)+756))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = xQ
	xR = *(*int64)(unsafe.Add(a, uint32(b)+764))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = xR
	rW = *(*int32)(unsafe.Add(a, uint32(b)+772))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = rW
	og = *(*int64)(unsafe.Add(a, uint32(b)+748))
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+744))
	k5 = 1
	if ab != -2 {
		dQ = k4
		dR = ac
		dS = k5
		ed = og
		goto J
	}
	cK = k4
	cL = ac
	cM = k5
	dc = og
	goto H
d5:
	k6 = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+740))
	r7 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[0])))
	if 0 < r7 {
		goto eB
	}
	Fn224(m, e0)
	a = m.M
	aS = k6
	goto o
d4:
	r5 = *(*int32)(unsafe.Add(a, uint32(b)+740))
	if r5 == 0 {
		aS = bF
		goto o
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(b)+744))
	m.Env.Free(m, r6)
	a = m.M
	aS = bF
	goto o
eB:
	gV = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < gV {
		aS = gV
		goto o
	}
	e1 = gV + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = e1
	if e1 != 0 {
		aS = e1
		goto o
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
	aS = e1
	goto o
ez:
	sb = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+740))
	sc = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[0])))
	if 0 < sc {
		goto eC
	}
	Fn224(m, e2)
	a = m.M
	bG = P
	goto g
ey:
	r9 = *(*int32)(unsafe.Add(a, uint32(b)+740))
	if r9 == 0 {
		bG = P
		goto g
	}
	sa = *(*int32)(unsafe.Add(a, uint32(b)+744))
	m.Env.Free(m, sa)
	a = m.M
	bG = P
	goto g
eC:
	la = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < la {
		bG = P
		goto g
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = lb
	if lb != 0 {
		bG = P
		goto g
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
	bG = P
	goto g
X:
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = g5
	Fn1885(m, b+544)
	a = m.M
	e7 = g4
	e8 = gX
	goto a0
es:
	g4 = gY
	g5 = W + 72
	goto X
eD:
	g4 = g3
	g5 = gX
	goto X
a1:
	g2 = 72
	so = *(*int32)(unsafe.Add(a, uint32(b)+32))
	base.MemoryCopy(m, so+gZ*g2, b+736, g2)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gZ + 1
	g3 = gY + -72
	if g3 != 0 {
		gY = g3
		W = W + g2
		goto er
	}
	goto eD
eu:
	g1 = lj
	goto ev
ew:
	sn = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	*(*int32)(unsafe.Add(a, uint32(e6))) = g1
	*(*int32)(unsafe.Add(a, uint32(e6)+4)) = sn
	m.G0 = cJ + 16
	goto a1
dN:
	lE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < lE {
		goto I
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = lF
	if lF != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto I
dC:
	sB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = sB
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	switch J {
	case 0:
		goto eE
	case 1:
		goto eF
	default:
		a0 = b
		goto d
	}
dE:
	sz = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(sz)+uint32(_consts[0])))
	if 0 < sA {
		goto eG
	}
	Fn224(m, F)
	a = m.M
	am = b
	goto e
dD:
	if F == 0 {
		am = b
		goto e
	}
	m.Env.Free(m, cz)
	a = m.M
	am = b
	goto e
eG:
	lP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < lP {
		am = b
		goto e
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = lQ
	if lQ != 0 {
		am = b
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	am = b
	goto e
eF:
	sC = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[0])))
	if 0 < sD {
		goto eH
	}
	Fn224(m, F)
	a = m.M
	a0 = b
	goto d
eE:
	if F == 0 {
		a0 = b
		goto d
	}
	m.Env.Free(m, cz)
	a = m.M
	a0 = b
	goto d
eH:
	lR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < lR {
		a0 = b
		goto d
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = lS
	if lS != 0 {
		a0 = b
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	a0 = b
	goto d
dB:
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hX
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = lT
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = lU
	Fn1972(m, b+664, b+344, b+328)
	a = m.M
	x9 = *(*int64)(unsafe.Add(a, uint32(b)+684))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x9
	ya = *(*int64)(unsafe.Add(a, uint32(b)+692))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ya
	sG = *(*int32)(unsafe.Add(a, uint32(b)+700))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = sG
	yb = *(*int64)(unsafe.Add(a, uint32(b)+676))
	sH = *(*int32)(unsafe.Add(a, uint32(b)+672))
	sI = *(*int32)(unsafe.Add(a, uint32(b)+668))
	sJ = *(*int32)(unsafe.Add(a, uint32(b)+664))
	c9 = l0
	L = b
	hM = sH
	hN = sI
	fA = sJ
	h0 = yb
	goto U
dy:
	Fn189(m, b+824)
	a = m.M
	goto dA
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = G
	Fn1965(m, b+736, b+584, 1, 0)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+744))
	D = *(*int32)(unsafe.Add(a, uint32(b)+748))
	X = *(*int32)(unsafe.Add(a, uint32(b)+740))
	hf = *(*int32)(unsafe.Add(a, uint32(b)+736))
	if hf == -1 {
		goto eI
	}
	yp = *(*int64)(unsafe.Add(a, uint32(ha)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = yp
	yq = *(*int64)(unsafe.Add(a, uint32(ha)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = yq
	sZ = *(*int32)(unsafe.Add(a, uint32(ha)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = sZ
	if hf != 0 {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	me = D * 72
	hg = C + me
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hg
	if D == 0 {
		hq = D
		hr = C
		goto Y
	}
	mf = D
	Y = C
	mg = me
eK:
	fd = *(*int32)(unsafe.Add(a, uint32(Y+56)))
	if fd == -2 {
		goto eL
	}
	yr = *(*int64)(unsafe.Add(a, uint32(Y+60)))
	*(*int64)(unsafe.Add(a, uint32(l9))) = yr
	s0 = *(*int32)(unsafe.Add(a, uint32(Y+68)))
	*(*int32)(unsafe.Add(a, uint32(l9)+8)) = s0
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = fd
	ys = *(*int64)(unsafe.Add(a, uint32(Y)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ys
	yt = *(*int64)(unsafe.Add(a, uint32(Y)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = yt
	yu = *(*int64)(unsafe.Add(a, uint32(Y)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = yu
	yv = *(*int64)(unsafe.Add(a, uint32(Y)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = yv
	yw = *(*int64)(unsafe.Add(a, uint32(Y)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = yw
	yx = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = yx
	yy = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = yy
	mh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < mh {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = mh + 1
eM:
	Fn1312(m, b+664, z)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hh {
		hi = hh
		goto a3
	}
	fe = hh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fe
	if fe != 0 {
		hi = fe
		goto a3
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	hi = fe
a3:
	if fd == -1 {
		goto eN
	}
	ff = *(*int32)(unsafe.Add(a, uint32(b)+656))
	if ff != fd {
		goto a4
	}
	fg = b + 648
	s1 = m.G0
	cQ = s1 - 16
	m.G0 = cQ
	hj = 4
	mi = *(*int32)(unsafe.Add(a, uint32(fg)))
	s2 = *(*int32)(unsafe.Add(a, uint32(fg)+4))
	mj = mi << 1
	if uint32(hj) < uint32(mj) {
		goto eO
	}
	hk = hj
eP:
	Fn259(m, cQ+hj, mi, s2, hk, 8, 16)
	a = m.M
	s3 = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	if s3 != 1 {
		goto eQ
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	s5 = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	Fn257(m, s4, s5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dw:
	hc = *(*int32)(unsafe.Add(a, uint32(b)+528))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < hd {
		dq = hd
		goto a5
	}
	fc = hd + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = fc
	if fc != 0 {
		dq = fc
		goto a5
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
	dq = fc
a5:
	ma = -1
	mb = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if mb == 0 {
		c4 = aW
		c5 = aX
		c6 = ay
		c7 = dq
		c8 = ma
		goto j
	}
	he = *(*int32)(unsafe.Add(a, uint32(b)+484))
	if he == 0 {
		c4 = aW
		c5 = aX
		c6 = ay
		c7 = dq
		c8 = ma
		goto j
	}
	mc = -1
	md = he << 3
	if md+he == -17 {
		c4 = aW
		c5 = aX
		c6 = ay
		c7 = dq
		c8 = mc
		goto j
	}
	nA = aW
	nB = aX
	nC = ay
	nD = mb
	nE = dq
	nF = mc
	nG = md
	goto aG
a6:
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	aW = nt
	aX = nu
	ay = nv
	goto w
h:
	if X == -2 {
		goto eR
	}
	if 4294967293 < uint32(X+-1) {
		goto K
	}
	m.Env.Free(m, C)
	a = m.M
K:
	np = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < np {
		goto a7
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = nq
	if nq != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a7:
	nr = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < nr {
		aW = az
		aX = aA
		ay = aB
		goto w
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ns
	if ns != 0 {
		aW = az
		aX = aA
		ay = aB
		goto w
	}
	nt = az
	nu = aA
	nv = aB
	goto a6
q:
	nj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < nj {
		goto a8
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = nk
	if nk != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a8:
	nl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < nl {
		cZ = bO
		c0 = bP
		c1 = bQ
		c2 = bR
		c3 = bS
		goto G
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = nm
	if nm != 0 {
		cZ = bO
		c0 = bP
		c1 = bQ
		c2 = bR
		c3 = bS
		goto G
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	cZ = bO
	c0 = bP
	c1 = bQ
	c2 = bR
	c3 = bS
	goto G
L:
	if 4294967293 < uint32(X+-1) {
		bO = d1
		bP = d2
		bQ = d3
		bR = d4
		bS = d5
		goto q
	}
	m.Env.Free(m, C)
	a = m.M
	bO = d1
	bP = d2
	bQ = d3
	bR = d4
	bS = d5
	goto q
eS:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	nh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < nh {
		bO = cU
		bP = cV
		bQ = cW
		bR = cX
		bS = cY
		goto q
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ni
	if ni != 0 {
		bO = cU
		bP = cV
		bQ = cW
		bR = cX
		bS = cY
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	bO = cU
	bP = cV
	bQ = cW
	bR = cX
	bS = cY
	goto q
a9:
	switch dz & 255 {
	default:
	case 1:
		goto eT
	case 2:
		az = D
		aA = K
		aB = ad
		goto h
	}
	tw = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if tw != 0 {
		goto eU
	}
	tx = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[27])))
	if mF != 0 {
		hu = mF
		goto eV
	}
	ty = Fn267(m)
	a = m.M
	hu = ty
eV:
	tz = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(hu)+4))
	tB = *(*int32)(unsafe.Add(a, uint32(hu)))
	mG = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[28])))
	if mG != 0 {
		fl = mG
		goto eW
	}
	tC = Fn268(m)
	a = m.M
	fl = tC
eW:
	tD = *(*int32)(unsafe.Add(a, uint32(tA)+12))
	tE = m.T0[tD].(func(*base.Module, int32) int32)(m, tB)
	a = m.M
	bo = *(*int64)(unsafe.Add(a, uint32(fl)))
	ef = *(*int64)(unsafe.Add(a, uint32(fl+8)))
	fm = fl + 32
	eg = ef ^ base.I64_extend_i32_u(tE)
	r = 56
	s = 65280
	t = 40
	u = 16711680
	v = 24
	w = 4278190080
	x = 8
	bp = -6364136223846793006
	cm = (eg<<(uint(r)%64) | eg&s<<(uint(t)%64) | (eg&u<<(uint(v)%64) | eg&w<<(uint(x)%64)) | (int64(uint64(ef)>>(uint(x)%64))&w | int64(uint64(ef)>>(uint(v)%64))&u | (int64(uint64(ef)>>(uint(t)%64))&s | int64(uint64(ef)>>(uint(r)%64))))) * bp
	bq = 3278503208170049880
	fL = cm<<(uint(r)%64) | cm&s<<(uint(t)%64) | (cm&u<<(uint(v)%64) | cm&w<<(uint(x)%64)) | (int64(uint64(cm)>>(uint(x)%64))&w | int64(uint64(cm)>>(uint(v)%64))&u | (int64(uint64(cm)>>(uint(t)%64))&s | int64(uint64(cm)>>(uint(r)%64)))) ^ eg*bq
	om = *(*int64)(unsafe.Add(a, uint32(fm)+24))
	br = fL ^ om
	cn = (br<<(uint(r)%64) | br&s<<(uint(t)%64) | (br&u<<(uint(v)%64) | br&w<<(uint(x)%64)) | (int64(uint64(br)>>(uint(x)%64))&w | int64(uint64(br)>>(uint(v)%64))&u | (int64(uint64(br)>>(uint(t)%64))&s | int64(uint64(br)>>(uint(r)%64))))) * bp
	on = *(*int64)(unsafe.Add(a, uint32(fm)))
	bs = br*bq ^ (cn<<(uint(r)%64) | cn&s<<(uint(t)%64) | (cn&u<<(uint(v)%64) | cn&w<<(uint(x)%64)) | (int64(uint64(cn)>>(uint(x)%64))&w | int64(uint64(cn)>>(uint(v)%64))&u | (int64(uint64(cn)>>(uint(t)%64))&s | int64(uint64(cn)>>(uint(r)%64))))) ^ on
	co = (bs<<(uint(r)%64) | bs&s<<(uint(t)%64) | (bs&u<<(uint(v)%64) | bs&w<<(uint(x)%64)) | (int64(uint64(bs)>>(uint(x)%64))&w | int64(uint64(bs)>>(uint(v)%64))&u | (int64(uint64(bs)>>(uint(t)%64))&s | int64(uint64(bs)>>(uint(r)%64))))) * bp
	aL = co<<(uint(r)%64) | co&s<<(uint(t)%64) | (co&u<<(uint(v)%64) | co&w<<(uint(x)%64)) | (int64(uint64(co)>>(uint(x)%64))&w | int64(uint64(co)>>(uint(v)%64))&u | (int64(uint64(co)>>(uint(t)%64))&s | int64(uint64(co)>>(uint(r)%64)))) ^ bs*bq
	fM = bo ^ -1
	cp = (aL<<(uint(r)%64) | aL&s<<(uint(t)%64) | (aL&u<<(uint(v)%64) | aL&w<<(uint(x)%64)) | (int64(uint64(aL)>>(uint(x)%64))&w | int64(uint64(aL)>>(uint(v)%64))&u | (int64(uint64(aL)>>(uint(t)%64))&s | int64(uint64(aL)>>(uint(r)%64))))) * fM
	fN = bo<<(uint(r)%64) | bo&s<<(uint(t)%64) | (bo&u<<(uint(v)%64) | bo&w<<(uint(x)%64)) | (int64(uint64(bo)>>(uint(x)%64))&w | int64(uint64(bo)>>(uint(v)%64))&u | (int64(uint64(bo)>>(uint(t)%64))&s | int64(uint64(bo)>>(uint(r)%64))))
	*(*int64)(unsafe.Add(a, uint32(ax)+24)) = base.I64_rotl(cp<<(uint(r)%64)|cp&s<<(uint(t)%64)|(cp&u<<(uint(v)%64)|cp&w<<(uint(x)%64))|(int64(uint64(cp)>>(uint(x)%64))&w|int64(uint64(cp)>>(uint(v)%64))&u|(int64(uint64(cp)>>(uint(t)%64))&s|int64(uint64(cp)>>(uint(r)%64))))^aL*fN, aL)
	oo = *(*int64)(unsafe.Add(a, uint32(fm)+16))
	bt = fL ^ oo
	cq = (bt<<(uint(r)%64) | bt&s<<(uint(t)%64) | (bt&u<<(uint(v)%64) | bt&w<<(uint(x)%64)) | (int64(uint64(bt)>>(uint(x)%64))&w | int64(uint64(bt)>>(uint(v)%64))&u | (int64(uint64(bt)>>(uint(t)%64))&s | int64(uint64(bt)>>(uint(r)%64))))) * bp
	op = *(*int64)(unsafe.Add(a, uint32(fm)+8))
	bu = bt*bq ^ (cq<<(uint(r)%64) | cq&s<<(uint(t)%64) | (cq&u<<(uint(v)%64) | cq&w<<(uint(x)%64)) | (int64(uint64(cq)>>(uint(x)%64))&w | int64(uint64(cq)>>(uint(v)%64))&u | (int64(uint64(cq)>>(uint(t)%64))&s | int64(uint64(cq)>>(uint(r)%64))))) ^ op
	cr = (bu<<(uint(r)%64) | bu&s<<(uint(t)%64) | (bu&u<<(uint(v)%64) | bu&w<<(uint(x)%64)) | (int64(uint64(bu)>>(uint(x)%64))&w | int64(uint64(bu)>>(uint(v)%64))&u | (int64(uint64(bu)>>(uint(t)%64))&s | int64(uint64(bu)>>(uint(r)%64))))) * bp
	aM = cr<<(uint(r)%64) | cr&s<<(uint(t)%64) | (cr&u<<(uint(v)%64) | cr&w<<(uint(x)%64)) | (int64(uint64(cr)>>(uint(x)%64))&w | int64(uint64(cr)>>(uint(v)%64))&u | (int64(uint64(cr)>>(uint(t)%64))&s | int64(uint64(cr)>>(uint(r)%64)))) ^ bu*bq
	cs = (aM<<(uint(r)%64) | aM&s<<(uint(t)%64) | (aM&u<<(uint(v)%64) | aM&w<<(uint(x)%64)) | (int64(uint64(aM)>>(uint(x)%64))&w | int64(uint64(aM)>>(uint(v)%64))&u | (int64(uint64(aM)>>(uint(t)%64))&s | int64(uint64(aM)>>(uint(r)%64))))) * fM
	*(*int64)(unsafe.Add(a, uint32(ax)+16)) = base.I64_rotl(cs<<(uint(r)%64)|cs&s<<(uint(t)%64)|(cs&u<<(uint(v)%64)|cs&w<<(uint(x)%64))|(int64(uint64(cs)>>(uint(x)%64))&w|int64(uint64(cs)>>(uint(v)%64))&u|(int64(uint64(cs)>>(uint(t)%64))&s|int64(uint64(cs)>>(uint(r)%64))))^aM*fN, aM)
	bv = fL ^ op
	ct = (bv<<(uint(r)%64) | bv&s<<(uint(t)%64) | (bv&u<<(uint(v)%64) | bv&w<<(uint(x)%64)) | (int64(uint64(bv)>>(uint(x)%64))&w | int64(uint64(bv)>>(uint(v)%64))&u | (int64(uint64(bv)>>(uint(t)%64))&s | int64(uint64(bv)>>(uint(r)%64))))) * bp
	bw = om ^ (bv*bq ^ (ct<<(uint(r)%64) | ct&s<<(uint(t)%64) | (ct&u<<(uint(v)%64) | ct&w<<(uint(x)%64)) | (int64(uint64(ct)>>(uint(x)%64))&w | int64(uint64(ct)>>(uint(v)%64))&u | (int64(uint64(ct)>>(uint(t)%64))&s | int64(uint64(ct)>>(uint(r)%64))))))
	cu = (bw<<(uint(r)%64) | bw&s<<(uint(t)%64) | (bw&u<<(uint(v)%64) | bw&w<<(uint(x)%64)) | (int64(uint64(bw)>>(uint(x)%64))&w | int64(uint64(bw)>>(uint(v)%64))&u | (int64(uint64(bw)>>(uint(t)%64))&s | int64(uint64(bw)>>(uint(r)%64))))) * bp
	aN = cu<<(uint(r)%64) | cu&s<<(uint(t)%64) | (cu&u<<(uint(v)%64) | cu&w<<(uint(x)%64)) | (int64(uint64(cu)>>(uint(x)%64))&w | int64(uint64(cu)>>(uint(v)%64))&u | (int64(uint64(cu)>>(uint(t)%64))&s | int64(uint64(cu)>>(uint(r)%64)))) ^ bw*bq
	cv = (aN<<(uint(r)%64) | aN&s<<(uint(t)%64) | (aN&u<<(uint(v)%64) | aN&w<<(uint(x)%64)) | (int64(uint64(aN)>>(uint(x)%64))&w | int64(uint64(aN)>>(uint(v)%64))&u | (int64(uint64(aN)>>(uint(t)%64))&s | int64(uint64(aN)>>(uint(r)%64))))) * fM
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = base.I64_rotl(cv<<(uint(r)%64)|cv&s<<(uint(t)%64)|(cv&u<<(uint(v)%64)|cv&w<<(uint(x)%64))|(int64(uint64(cv)>>(uint(x)%64))&w|int64(uint64(cv)>>(uint(v)%64))&u|(int64(uint64(cv)>>(uint(t)%64))&s|int64(uint64(cv)>>(uint(r)%64))))^aN*fN, aN)
	bx = fL ^ on
	cw = (bx<<(uint(r)%64) | bx&s<<(uint(t)%64) | (bx&u<<(uint(v)%64) | bx&w<<(uint(x)%64)) | (int64(uint64(bx)>>(uint(x)%64))&w | int64(uint64(bx)>>(uint(v)%64))&u | (int64(uint64(bx)>>(uint(t)%64))&s | int64(uint64(bx)>>(uint(r)%64))))) * bp
	by = oo ^ (bx*bq ^ (cw<<(uint(r)%64) | cw&s<<(uint(t)%64) | (cw&u<<(uint(v)%64) | cw&w<<(uint(x)%64)) | (int64(uint64(cw)>>(uint(x)%64))&w | int64(uint64(cw)>>(uint(v)%64))&u | (int64(uint64(cw)>>(uint(t)%64))&s | int64(uint64(cw)>>(uint(r)%64))))))
	cx = (by<<(uint(r)%64) | by&s<<(uint(t)%64) | (by&u<<(uint(v)%64) | by&w<<(uint(x)%64)) | (int64(uint64(by)>>(uint(x)%64))&w | int64(uint64(by)>>(uint(v)%64))&u | (int64(uint64(by)>>(uint(t)%64))&s | int64(uint64(by)>>(uint(r)%64))))) * bp
	aO = cx<<(uint(r)%64) | cx&s<<(uint(t)%64) | (cx&u<<(uint(v)%64) | cx&w<<(uint(x)%64)) | (int64(uint64(cx)>>(uint(x)%64))&w | int64(uint64(cx)>>(uint(v)%64))&u | (int64(uint64(cx)>>(uint(t)%64))&s | int64(uint64(cx)>>(uint(r)%64)))) ^ by*bq
	cy = (aO<<(uint(r)%64) | aO&s<<(uint(t)%64) | (aO&u<<(uint(v)%64) | aO&w<<(uint(x)%64)) | (int64(uint64(aO)>>(uint(x)%64))&w | int64(uint64(aO)>>(uint(v)%64))&u | (int64(uint64(aO)>>(uint(t)%64))&s | int64(uint64(aO)>>(uint(r)%64))))) * fM
	*(*int64)(unsafe.Add(a, uint32(ax))) = base.I64_rotl(cy<<(uint(r)%64)|cy&s<<(uint(t)%64)|(cy&u<<(uint(v)%64)|cy&w<<(uint(x)%64))|(int64(uint64(cy)>>(uint(x)%64))&w|int64(uint64(cy)>>(uint(v)%64))&u|(int64(uint64(cy)>>(uint(t)%64))&s|int64(uint64(cy)>>(uint(r)%64))))^aO*fN, aO)
	mH = m.G1
	hZ = *(*int64)(unsafe.Add(a, uint32(mH)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hZ
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hZ
	oq = *(*int64)(unsafe.Add(a, uint32(mH)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = oq
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = oq
	yZ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = yZ
	y0 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = y0
	y1 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = y1
	y2 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = y2
	tF = *(*int32)(unsafe.Add(a, uint32(b)+676))
	if tF != 0 {
		goto eX
	}
	mI = 0
eY:
	mJ = I - mI
	if uint32(mJ) <= uint32(base.I32_wrap_i64(hZ)) {
		goto eZ
	}
	tG = Fn1967(m, b+664, mJ, b+680)
	a = m.M
eZ:
	if I == 0 {
		goto e0
	}
	fn = dA + 64
	mK = I
e1:
	tH = *(*int32)(unsafe.Add(a, uint32(fn+-4)))
	tI = *(*int32)(unsafe.Add(a, uint32(fn)))
	Fn1958(m, b+664, tH, tI)
	a = m.M
	mL = mK + -1
	if mL != 0 {
		fn = fn + 76
		mK = mL
		goto e1
	}
e0:
	y3 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = y3
	y4 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = y4
	y5 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = y5
	y6 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = y6
	y7 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = y7
	y8 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = y8
eU:
	tJ = Fn1966(m, b+480, ad, K)
	a = m.M
	if tJ != 0 {
		az = D
		aA = K
		aB = ad
		goto h
	}
	if X != -2 {
		goto e2
	}
	mM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741824 <= mM {
		al = C
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = mM + 1
	al = C
Z:
	if eL == 0 {
		goto e3
	}
	fo = *(*int32)(unsafe.Add(a, uint32(z)))
	if J == -1 {
		goto e4
	}
	if 1073741823 < fo {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = fo + 1
e5:
	Fn1312(m, b+736, z)
	a = m.M
	mN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < mN {
		goto ba
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = mO
	if mO != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ba:
	hv = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+736))
	if J != dZ {
		dt = hv
		goto B
	}
	switch J {
	default:
	case 1:
		goto e6
	case 2:
		goto e7
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(b)+748))
	if tQ != fb {
		dt = hv
		goto B
	}
	tR = *(*int32)(unsafe.Add(a, uint32(b)+744))
	tS = m.Env.Memcmp(m, l8, tR, fb)
	a = m.M
	dt = base.B2i32(tS == 0)
B:
	switch dZ {
	case 0:
		goto e8
	case 1:
		goto e9
	default:
		aY = dZ
		aZ = K
	}
r:
	if dt == 0 {
		bM = aY
		bN = aZ
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(ep)
	Fn1889(m, b+592, dJ, b+588, l3)
	a = m.M
	mV = *(*int32)(unsafe.Add(a, uint32(b)+592))
	switch mV + 1 {
	case 0:
		nb = aY
		nc = aZ
		goto bb
	case 1:
		goto fa
	default:
		d0 = mV
	}
fb:
	zc = *(*int64)(unsafe.Add(a, uint32(b)+612))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = zc
	zd = *(*int64)(unsafe.Add(a, uint32(b)+620))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = zd
	t4 = *(*int32)(unsafe.Add(a, uint32(b)+628))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = t4
	fO = *(*int64)(unsafe.Add(a, uint32(b)+604))
	fs = *(*int32)(unsafe.Add(a, uint32(b)+600))
	ft = *(*int32)(unsafe.Add(a, uint32(b)+596))
	m0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < m0 {
		goto bc
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = m1
	if m1 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	m2 = base.I32_wrap_i64(int64(uint64(fO) >> 32))
	m3 = base.I32_wrap_i64(fO)
	if X != -2 {
		d1 = m3
		d2 = fs
		d3 = ft
		d4 = m2
		d5 = d0
		goto L
	}
	cU = m3
	cV = fs
	cW = ft
	cX = m2
	cY = d0
	goto A
s:
	mu = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < mu {
		goto bd
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = mv
	if mv != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bd:
	mw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < mw {
		aW = bI
		aX = bJ
		ay = bK
		goto w
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = mx
	if mx != 0 {
		aW = bI
		aX = bJ
		ay = bK
		goto w
	}
	nt = bI
	nu = bJ
	nv = bK
	goto a6
eI:
	ti = base.B2i32(X != -2)
	if X != -2 {
		goto fc
	}
	Fn1263(m, b+736, C)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(b)+744))
	ds = *(*int32)(unsafe.Add(a, uint32(b)+740))
	mr = *(*int32)(unsafe.Add(a, uint32(b)+736))
	if mr == -1 {
		goto fd
	}
	yK = *(*int64)(unsafe.Add(a, uint32(b)+756))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = yK
	yL = *(*int64)(unsafe.Add(a, uint32(b)+764))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = yL
	tj = *(*int32)(unsafe.Add(a, uint32(b)+772))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = tj
	tk = *(*int32)(unsafe.Add(a, uint32(b)+752))
	tl = *(*int32)(unsafe.Add(a, uint32(b)+748))
	cU = tl
	cV = dr
	cW = ds
	cX = tk
	cY = mr
	goto A
eJ:
	tg = *(*int32)(unsafe.Add(a, uint32(b)+752))
	th = *(*int32)(unsafe.Add(a, uint32(b)+312))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = th
	yI = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = yI
	yJ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = yJ
	bO = D
	bP = C
	bQ = X
	bR = tg
	bS = hf
	goto q
fe:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hr
	Fn1885(m, b+88)
	a = m.M
	bI = hq
	bJ = hg
	bK = ay
	goto s
eL:
	hq = mf
	hr = Y + 72
	goto Y
ff:
	hq = hl
	hr = hg
	goto Y
be:
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = ml
	mm = b + 736
	mn = 72
	base.MemoryCopy(m, mm, b+592, mn)
	Fn979(m, ax)
	a = m.M
	dW = m.G1
	yD = *(*int64)(unsafe.Add(a, uint32(dW)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(ax)+32)) = yD
	yE = *(*int64)(unsafe.Add(a, uint32(dW)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(ax)+24)) = yE
	yF = *(*int64)(unsafe.Add(a, uint32(dW)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(ax)+16)) = yF
	yG = *(*int64)(unsafe.Add(a, uint32(dW)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = yG
	yH = *(*int64)(unsafe.Add(a, uint32(dW)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(ax))) = yH
	base.MemoryCopy(m, b+664, mm, mn)
	hm = *(*int32)(unsafe.Add(a, uint32(b)+36))
	s8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if hm != s8 {
		goto bf
	}
	fi = b + 28
	s9 = m.G0
	cR = s9 - 16
	m.G0 = cR
	hn = 4
	mo = *(*int32)(unsafe.Add(a, uint32(fi)))
	ta = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	mp = mo << 1
	if uint32(hn) < uint32(mp) {
		goto fg
	}
	ho = hn
fh:
	Fn259(m, cR+hn, mo, ta, ho, 8, 72)
	a = m.M
	tb = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	if tb != 1 {
		goto fi
	}
	tc = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	td = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	Fn257(m, tc, td)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eN:
	fh = m.Env.Malloc(m, int32(48))
	a = m.M
	if fh == 0 {
		goto fe
	}
	yB = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(fh)+8)) = yB
	yC = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(fh))) = yC
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = fh
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = 3
	hl = hi
	ml = 1
	goto be
a4:
	s7 = *(*int32)(unsafe.Add(a, uint32(b)+652))
	mk = s7 + ff<<4
	yz = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(mk))) = yz
	yA = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(mk)+8)) = yA
	hl = ff
	ml = ff + 1
	goto be
eO:
	hk = mj
	goto eP
eQ:
	s6 = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	*(*int32)(unsafe.Add(a, uint32(fg))) = hk
	*(*int32)(unsafe.Add(a, uint32(fg)+4)) = s6
	m.G0 = cQ + 16
	goto a4
bf:
	hp = 72
	tf = *(*int32)(unsafe.Add(a, uint32(b)+32))
	base.MemoryCopy(m, tf+hm*hp, b+664, hp)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hm + 1
	mq = mg + -72
	if mq != 0 {
		mf = hl
		Y = Y + hp
		mg = mq
		goto eK
	}
	goto ff
fg:
	ho = mp
	goto fh
fi:
	te = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	*(*int32)(unsafe.Add(a, uint32(fi))) = ho
	*(*int32)(unsafe.Add(a, uint32(fi)+4)) = te
	m.G0 = cR + 16
	goto bf
fd:
	tn = Fn1966(m, eM, ds, dr)
	a = m.M
	if tn == 0 {
		K = dr
		ad = ds
		goto a9
	}
	ms = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ms {
		bI = D
		bJ = dr
		bK = ds
		goto s
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = mt
	if mt != 0 {
		bI = D
		bJ = dr
		bK = ds
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	bI = D
	bJ = dr
	bK = ds
	goto s
fc:
	tm = Fn1966(m, eM, C, D)
	a = m.M
	if tm == 0 {
		K = D
		ad = C
		goto a9
	}
	if 4294967293 < uint32(X+-1) {
		bI = D
		bJ = D
		bK = C
		goto s
	}
	m.Env.Free(m, C)
	a = m.M
	bI = D
	bJ = D
	bK = C
	goto s
eT:
	my = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < my {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = my + 1
fj:
	mz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < mz {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = mz + 1
fk:
	Fn1312(m, b+664, z)
	a = m.M
	mA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < mA {
		goto bg
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = mB
	if mB != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bg:
	dX = m.Env.Malloc(m, int32(48))
	a = m.M
	if dX == 0 {
		goto eS
	}
	yM = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(dX)+8)) = yM
	yN = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(dX))) = yN
	dY = m.G1
	yO = *(*int64)(unsafe.Add(a, uint32(dY)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(dV)+32)) = yO
	yP = *(*int64)(unsafe.Add(a, uint32(dY)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(dV)+24)) = yP
	yQ = *(*int64)(unsafe.Add(a, uint32(dY)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(dV)+16)) = yQ
	yR = *(*int64)(unsafe.Add(a, uint32(dY)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(dV)+8)) = yR
	yS = *(*int64)(unsafe.Add(a, uint32(dY)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(dV))) = yS
	fj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	to = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if fj != to {
		goto bh
	}
	fk = b + 28
	tp = m.G0
	cS = tp - 16
	m.G0 = cS
	hs = 4
	mC = *(*int32)(unsafe.Add(a, uint32(fk)))
	tq = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	mD = mC << 1
	if uint32(hs) < uint32(mD) {
		goto fl
	}
	ht = hs
fm:
	Fn259(m, cS+hs, mC, tq, ht, 8, 72)
	a = m.M
	tr = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	if tr != 1 {
		goto fn
	}
	ts = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	tt = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	Fn257(m, ts, tt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	tv = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ak = tv + fj*72
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(ak))) = -1
	yT = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = yT
	mE = 1
	*(*int32)(unsafe.Add(a, uint32(ak)+64)) = mE
	*(*int32)(unsafe.Add(a, uint32(ak)+60)) = dX
	*(*int32)(unsafe.Add(a, uint32(ak)+56)) = 3
	yU = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = yU
	yV = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(ak)+24)) = yV
	yW = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(ak)+32)) = yW
	yX = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(ak)+40)) = yX
	yY = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(ak)+48)) = yY
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fj + mE
	az = dX
	aA = fj
	aB = ad
	goto h
fl:
	ht = mD
	goto fm
fn:
	tu = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	*(*int32)(unsafe.Add(a, uint32(fk))) = ht
	*(*int32)(unsafe.Add(a, uint32(fk)+4)) = tu
	m.G0 = cS + 16
	goto bh
eX:
	mI = int32(uint32(I) >> 1)
	goto eY
e2:
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if tK != 0 {
		tL = Fn353(m, C, D)
		a = m.M
		al = tL
		goto Z
	}
	tM = Fn1968(m, C, D)
	a = m.M
	al = tM
	goto Z
bb:
	uf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ug = *(*int32)(unsafe.Add(a, uint32(b)+596))
	Fn544(m, b+736, uf, al, ug)
	a = m.M
	uh = *(*int32)(unsafe.Add(a, uint32(b)+736))
	if uh == 0 {
		az = nb
		aA = nc
		aB = ad
		goto h
	}
	zm = *(*int64)(unsafe.Add(a, uint32(b)+756))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = zm
	zn = *(*int64)(unsafe.Add(a, uint32(b)+764))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = zn
	ui = *(*int32)(unsafe.Add(a, uint32(b)+772))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ui
	os = *(*int64)(unsafe.Add(a, uint32(b)+748))
	nd = base.I32_wrap_i64(int64(uint64(os) >> 32))
	ne = *(*int32)(unsafe.Add(a, uint32(b)+744))
	nf = base.I32_wrap_i64(os)
	ng = 1
	if X != -2 {
		d1 = nf
		d2 = ne
		d3 = ad
		d4 = nd
		d5 = ng
		goto L
	}
	cU = nf
	cV = ne
	cW = ad
	cX = nd
	cY = ng
	goto A
bc:
	m9 = base.I32_wrap_i64(int64(uint64(fO) >> 32))
	na = base.I32_wrap_i64(fO)
	if X == -2 {
		cU = na
		cV = fs
		cW = ft
		cX = m9
		cY = d0
		goto A
	}
	d1 = na
	d2 = fs
	d3 = ft
	d4 = m9
	d5 = d0
	goto L
bi:
	m7 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < m7 {
		az = fx
		aA = fy
		aB = fz
		goto h
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = m8
	if m8 != 0 {
		az = fx
		aA = fy
		aB = fz
		goto h
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	az = fx
	aA = fy
	aB = fz
	goto h
fa:
	Fn1266(m, b+592|4)
	a = m.M
	fx = aY
	fy = aZ
	fz = ad
	goto bi
fo:
	hy = *(*int32)(unsafe.Add(a, uint32(b)+604))
	fu = *(*int32)(unsafe.Add(a, uint32(b)+600))
	t5 = *(*int32)(unsafe.Add(a, uint32(b)+596))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = t5
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fu
	hz = hy * 72
	hA = fu + hz
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = hA
	if hy == 0 {
		hH = hy
		hI = hz
		hJ = fu
		goto aa
	}
	hB = hz
	Z = fu
fp:
	hC = *(*int32)(unsafe.Add(a, uint32(Z+56)))
	if hC == -2 {
		goto fq
	}
	ze = *(*int64)(unsafe.Add(a, uint32(Z+60)))
	*(*int64)(unsafe.Add(a, uint32(l7))) = ze
	t6 = *(*int32)(unsafe.Add(a, uint32(Z+68)))
	*(*int32)(unsafe.Add(a, uint32(l7)+8)) = t6
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = hC
	zf = *(*int64)(unsafe.Add(a, uint32(Z)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = zf
	zg = *(*int64)(unsafe.Add(a, uint32(Z)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = zg
	zh = *(*int64)(unsafe.Add(a, uint32(Z)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = zh
	zi = *(*int64)(unsafe.Add(a, uint32(Z)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = zi
	zj = *(*int64)(unsafe.Add(a, uint32(Z)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = zj
	zk = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = zk
	zl = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = zl
	m4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < m4 {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = m4 + 1
fr:
	Fn1969(m, b+736, b+664, z)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(b)+36))
	t7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if fv != t7 {
		goto bj
	}
	fw = b + 28
	t8 = m.G0
	cT = t8 - 16
	m.G0 = cT
	hD = 4
	m5 = *(*int32)(unsafe.Add(a, uint32(fw)))
	t9 = *(*int32)(unsafe.Add(a, uint32(fw)+4))
	m6 = m5 << 1
	if uint32(hD) < uint32(m6) {
		goto fs
	}
	hE = hD
ft:
	Fn259(m, cT+hD, m5, t9, hE, 8, 72)
	a = m.M
	ua = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	if ua != 1 {
		goto fu
	}
	ub = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	uc = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	Fn257(m, ub, uc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	t3 = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(t3)
	Fn1889(m, b+592, dJ, b+588, l3)
	a = m.M
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+592))
	switch mZ + 1 {
	case 0:
		nb = bM
		nc = bN
		goto bb
	case 1:
		goto fo
	default:
		d0 = mZ
		goto fb
	}
e4:
	if 1073741823 < fo {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = fo + 1
fv:
	Fn1312(m, b+736, z)
	a = m.M
	mW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < mW {
		goto bk
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = mX
	if mX != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bk:
	tZ = *(*int32)(unsafe.Add(a, uint32(b)+736))
	switch tZ {
	case 0:
		goto fw
	case 1:
		goto fx
	default:
		bM = D
		bN = K
		goto i
	}
e6:
	tT = *(*int32)(unsafe.Add(a, uint32(b)+748))
	if tT != fb {
		dt = hv
		goto B
	}
	tU = *(*int32)(unsafe.Add(a, uint32(b)+744))
	tV = m.Env.Memcmp(m, l8, tU, fb)
	a = m.M
	dt = base.B2i32(tV == 0)
	goto B
e7:
	zb = *(*int64)(unsafe.Add(a, uint32(b)+744))
	dt = base.B2i32(hY == zb)
	goto B
e3:
	mP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < mP {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = mP + 1
fy:
	tN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn544(m, b+736, tN, al, G)
	a = m.M
	tO = *(*int32)(unsafe.Add(a, uint32(b)+736))
	if tO == 0 {
		az = D
		aA = K
		aB = ad
		goto h
	}
	y9 = *(*int64)(unsafe.Add(a, uint32(b)+756))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y9
	za = *(*int64)(unsafe.Add(a, uint32(b)+764))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = za
	tP = *(*int32)(unsafe.Add(a, uint32(b)+772))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = tP
	or = *(*int64)(unsafe.Add(a, uint32(b)+748))
	mQ = base.I32_wrap_i64(int64(uint64(or) >> 32))
	mR = *(*int32)(unsafe.Add(a, uint32(b)+744))
	mS = base.I32_wrap_i64(or)
	mT = 1
	if X != -2 {
		d1 = mS
		d2 = mR
		d3 = ad
		d4 = mQ
		d5 = mT
		goto L
	}
	cU = mS
	cV = mR
	cW = ad
	cX = mQ
	cY = mT
	goto A
e9:
	mU = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(b)+740))
	tY = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[0])))
	if 0 < tY {
		goto fz
	}
	Fn224(m, bL)
	a = m.M
	aY = bL
	aZ = mU
	goto r
e8:
	tW = *(*int32)(unsafe.Add(a, uint32(b)+740))
	if tW == 0 {
		aY = dZ
		aZ = K
		goto r
	}
	tX = *(*int32)(unsafe.Add(a, uint32(b)+744))
	m.Env.Free(m, tX)
	a = m.M
	aY = dZ
	aZ = K
	goto r
fz:
	hw = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hw {
		aY = bL
		aZ = hw
		goto r
	}
	fp = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = fp
	if fp != 0 {
		aY = bL
		aZ = fp
		goto r
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	aY = bL
	aZ = fp
	goto r
fx:
	mY = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(b)+740))
	t2 = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[0])))
	if 0 < t2 {
		goto fA
	}
	Fn224(m, fq)
	a = m.M
	bM = mY
	bN = K
	goto i
fw:
	t0 = *(*int32)(unsafe.Add(a, uint32(b)+740))
	if t0 == 0 {
		bM = D
		bN = K
		goto i
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(b)+744))
	m.Env.Free(m, t1)
	a = m.M
	bM = D
	bN = K
	goto i
fA:
	hx = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < hx {
		bM = hx
		bN = K
		goto i
	}
	fr = hx + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = fr
	if fr != 0 {
		bM = fr
		bN = K
		goto i
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
	bM = fr
	bN = K
	goto i
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hJ
	Fn1885(m, b+296)
	a = m.M
	fx = hH
	fy = hI
	fz = hA
	goto bi
fq:
	hH = hC
	hI = hB
	hJ = Z + 72
	goto aa
fB:
	hH = fv
	hI = hG
	hJ = hA
	goto aa
bj:
	hF = 72
	ue = *(*int32)(unsafe.Add(a, uint32(b)+32))
	base.MemoryCopy(m, ue+fv*hF, b+736, hF)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fv + 1
	hG = hB + -72
	if hG != 0 {
		hB = hG
		Z = Z + hF
		goto fp
	}
	goto fB
fs:
	hE = m6
	goto ft
fu:
	ud = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	*(*int32)(unsafe.Add(a, uint32(fw))) = hE
	*(*int32)(unsafe.Add(a, uint32(fw)+4)) = ud
	m.G0 = cT + 16
	goto bj
eR:
	nn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < nn {
		goto K
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = no
	if no != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto K
}
