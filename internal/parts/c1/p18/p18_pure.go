//go:build !arm64 && !amd64

package p18

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p17"
	"unsafe"
)

func Fn4933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Iy, b, og, cV, oh, Iz, IA, t, oi, IB, ie, IC, ID, oj, IE, ka int32
	var IF, fq, ok, ol, IG, IH, II, IJ, IK, om, ak, on, IL, kb, IM, fr int32
	var oo, op, IN, IO, IP, IQ, IR, oq, bd, IS, IT, kc, kd, or, os, ot int32
	var ou, ov, fs, ow, eD, ox, al, oy, oz, oA, oB, IU, ig, IV, IW, IX int32
	var IY, oC, oD, oE, W, oF, oG, oH, IZ, oI, I0, oJ, I1, I2, ke, I3 int32
	var oK, oL, i, oM, I4, kf, I5, ft, oN, oO, I6, I7, I8, I9, Ja, oP int32
	var be, Jb, oQ, Jc, oR, Jd, Je, bf, oS, oT, oU, Jf, oV, Jg, oW, Jh int32
	var Ji, eE, oX, am, oY, oZ, o0, o1, o2, o3, o4, c, o5, Jj, kg, Jk int32
	var fu, o6, o7, Jl, Jm, Jn, Jo, Jp, o8, bg, Jq, Jr, kh, ki, o9, pa int32
	var pb, pc, pd, fv, pe, eF, pf, C, pg, ph, pi, pj, Js, kj, pk, Jt int32
	var Ju, pl, pm, ih, pn, Jv, po, kk, pp, pq, fw, Jw, Jx, Jy, Jz, JA int32
	var kl, pr, JB, ps, pt, JC, JD, JE, JF, ii, pu, km, pv, pw, kn, px int32
	var fx, fy, py, pz, JG, Q, pA, pB, JH, ko, cW, fz, pC, JI, JJ, pD int32
	var an, pE, pF, pG, pH, pI, e, d, pJ, JK, kp, JL, fA, pK, pL, JM int32
	var JN, JO, JP, JQ, pM, cX, pN, pO, pP, pQ, JR, pR, JS, kq, JT, fB int32
	var pS, pT, JU, JV, JW, JX, JY, pU, bh, JZ, J0, kr, ks, pV, pW, pX int32
	var pY, eG, pZ, p0, cY, J1, cZ, p1, l, p2, p3, p4, p5, p6, p7, p8 int32
	var p9, qa, ij, qb, J2, qc, J3, qd, J4, J5, J6, J7, qe, J8, qf, J9 int32
	var Ka, bL, Kb, Kc, Kd, qg, Ke, eH, qh, qi, Kf, qj, qk, ql, qm, Kg int32
	var qn, Kh, qo, Ki, Kj, bM, Kk, Kl, Km, Kn, eI, qp, qq, Ko, qr, qs int32
	var qt, qu, Kp, qv, Kq, qw, Kr, Ks, bi, Kt, Ku, qx, Kv, qy, Kw, Kx int32
	var I, qz, kt, Ky, ku, kv, kw, kx, ky, qA, qB, kz, Kz, qC, qD, KA int32
	var KB, KC, KD, KE, KF, KG, KH, KI, KJ, KK, ik, KL, KM, il, kA, qE int32
	var X, KN, im, KO, KP, KQ, KR, KS, qF, bN, kB, KT, KU, KV, qG, qH int32
	var KW, KX, KY, qI, qJ, qK, qL, fC, qM, qN, qO, qP, fD, KZ, K0, qQ int32
	var K1, kC, qR, K2, K3, qS, K4, kD, K5, fE, qT, qU, K6, K7, K8, K9 int32
	var La, qV, bj, Lb, qW, Lc, qX, Ld, Le, bk, Lf, qY, qZ, Lg, q0, Lh int32
	var q1, Li, Lj, eJ, Lk, q2, q3, q4, q5, Ll, Lm, Ln, Lo, kE, Lp, Lq int32
	var Lr, Ls, q6, Lt, q7, Lu, Lv, q8, q9, ra, Lw, Lx, Ly, c0, Lz, rb int32
	var LA, rc, LB, LC, rd, re, LD, rf, LE, rg, rh, LF, kF, LG, fF, ri int32
	var rj, LH, LI, LJ, LK, LL, rk, bl, LM, rl, LN, rm, LO, LP, c1, LQ int32
	var K, rn, ro, rp, LR, rq, rr, rs, rt, ru, rv, rw, in, rx, ry, rz int32
	var rA, q, o, rB, LS, kG, LT, fG, rC, rD, LU, LV, LW, rE, bm, LX int32
	var rF, LY, rG, LZ, L0, c2, rH, rI, kH, rJ, rK, rL, L2, L5, L8, Ma int32
	var kI, rM, io, Mb, Mc, Md, rN, eK, Me, Mf, fH, rO, rP, fI, Mg, Mh int32
	var kJ, rQ, rR, Mi, Mj, ip, Mk, Ml, kK, rS, Mm, Mn, Mo, rT, eL, Mp int32
	var Mq, Mr, fJ, rU, rV, fK, Ms, Mt, rW, Mu, kL, rX, Mv, Mw, rY, rZ int32
	var r0, r1, Mx, kM, My, fL, r2, r3, Mz, MA, MB, r4, c3, r5, r6, r7 int32
	var MC, MD, ME, MF, kN, r8, iq, MG, MH, MI, r9, eM, MJ, MK, fM, sa int32
	var sb, fN, ML, MM, kO, sc, sd, se, sf, sg, MN, MO, eN, sh, Y, si int32
	var sj, MP, sk, MQ, sl, MR, MS, sm, sn, so, sp, eO, sq, kP, bO, F int32
	var MT, sr, MU, kQ, MV, fO, ss, st, MW, MX, MY, su, bn, MZ, M0, kR int32
	var kS, sv, sw, sx, sy, fP, sz, eP, sA, sB, kT, sC, sD, sE, sF, sG int32
	var sH, M1, sI, M2, kU, M3, fQ, sJ, sK, M4, M5, M6, M7, M8, sL, D int32
	var sM, M9, kV, Na, fR, sN, sO, Nb, Nc, Nd, Ne, Nf, sP, bo, sQ, Ng int32
	var kW, Nh, fS, sR, sS, Ni, Nj, Nk, Nl, Nm, sT, bP, sU, Nn, kX, No int32
	var fT, sV, sW, Np, Nq, Nr, Ns, Nt, sX, c4, sY, Nu, kY, Nv, fU, sZ int32
	var s0, Nw, Nx, Ny, Nz, NA, s1, eQ, s2, NB, kZ, NC, fV, s3, s4, ND int32
	var NE, NF, NG, NH, s5, fW, s6, NI, k0, NJ, fX, s7, s8, NK, NL, NM int32
	var NN, NO, s9, ir, NP, Z, bQ, NQ, NR, k1, k2, ta, tb, tc, td, fY int32
	var te, tf, eR, tg, ao, th, ti, tj, tk, tl, tm, NS, NT, NU, NV, NW int32
	var tn, to, NX, eS, tp, tq, tr, NY, NZ, k3, N0, k4, N1, is, N2, N3 int32
	var ts, N4, N5, N6, tt, eT, N7, N8, N9, fZ, aa, tu, tv, f0, Oa, Ob int32
	var tw, Oc, k5, tx, Od, Oe, ty, Of, Og, Oh, bR, Oi, tz, Oj, tA, Ok int32
	var Ol, bp, Om, tB, tC, tD, On, tE, Oo, tF, Op, Oq, eU, Or, c5, tG int32
	var tH, tI, tJ, tK, Os, Ot, Ou, tL, B, Ov, Ow, Ox, bS, Oy, tM, Oz int32
	var tN, OA, OB, bq, OC, tO, tP, OD, OE, k6, k7, tQ, tR, tS, tT, eV int32
	var tU, it, tV, OF, c6, tW, iu, tX, tY, tZ, t0, t1, t2, t3, OG, OH int32
	var t4, OI, t5, OJ, OK, OL, t6, bT, OM, ON, k8, k9, t7, t8, t9, ua int32
	var f1, ub, uc, la, ap, ud, ue, OO, iv, OP, OQ, OR, OS, uf, ug, OT int32
	var uh, ui, uj, OU, OV, OW, uk, bU, OX, OY, lb, lc, ul, um, un, uo int32
	var f2, up, uq, ld, aq, ur, us, OZ, ut, O0, O1, O2, O3, uu, uv, O4 int32
	var uw, ux, uy, O5, O6, O7, bV, O8, uz, O9, uA, Pa, Pb, br, Pc, uB int32
	var uC, Pd, Pe, le, lf, uD, uE, uF, uG, iw, uH, eW, uI, Pf, c7, uJ int32
	var ix, uK, uL, uM, uN, uO, uP, uQ, Pg, Ph, uR, Pi, uS, Pj, Pk, Pl int32
	var bW, Pm, Pn, lg, lh, uT, uU, uV, uW, uX, iy, eX, uY, Po, c8, uZ int32
	var ar, u0, u1, u2, u3, u4, u5, u6, Pp, Pq, Pr, Ps, u7, u8, Pt, ab int32
	var u9, va, vb, vc, vd, li, ve, vf, vg, vh, vi, vj, vk, vl, vm, vn int32
	var vo, vp, vq, Pu, Pv, G, Pw, Px, vr, Py, vs, Pz, PA, bs, PB, vt int32
	var vu, PC, PD, lj, lk, vv, vw, vx, vy, vz, eY, vA, iz, PE, c9, vB int32
	var iA, vC, vD, vE, vF, vG, PF, vH, PG, vI, PH, PI, vJ, PJ, vK, PK int32
	var PL, bt, PM, vL, vM, PN, PO, ll, lm, vN, vO, vP, vQ, vR, iB, vS int32
	var eZ, PP, da, vT, iC, vU, vV, vW, vX, vY, PQ, vZ, PR, v0, iD, PS int32
	var u, PT, PU, PV, bX, PW, PX, ln, lo, v1, v2, v3, v4, f3, v5, v6 int32
	var lp, e0, v7, v8, PY, PZ, P0, P1, f4, R, v9, wa, wb, wc, P2, P3 int32
	var wd, P4, we, P5, P6, bY, P7, wf, P8, P9, Qa, bZ, iE, Qb, Qc, lq int32
	var lr, wg, wh, wi, wj, wk, iF, e1, wl, Qd, db, wm, bu, wn, wo, wp int32
	var wq, wr, ws, wt, as, Qe, wu, wv, Qf, ww, Qg, wx, Qh, Qi, wy, wz int32
	var Qj, Qk, Ql, wA, Qm, wB, Qn, Qo, Qp, Qq, wC, wD, wE, wF, wG, wH int32
	var wI, iG, wJ, wK, wL, wM, f5, ls, wN, f6, f7, f8, bv, wO, wP, wQ int32
	var wR, wS, lt, wT, wU, e2, dc, dd, de, wV, wW, wX, wY, wZ, w0, lu int32
	var w1, w2, lv, w3, w4, df, w5, w6, w7, w8, f9, lw, w9, xa, xb, xc int32
	var xd, xe, xf, xg, xh, xi, xj, xk, xl, lx, ly, g, p, r, s, Qr int32
	var xm, Qs, lz, iH, Qt, Qu, Qv, Qw, Qx, b0, lA, Qy, xn, Qz, xo, QA int32
	var QB, dg, QC, xp, xq, xr, QD, xs, xt, QE, xu, QF, xv, QG, QH, bw int32
	var QI, QJ, xw, QK, xx, QL, QM, J, QN, xy, xz, xA, lB, QO, xB, xC int32
	var QP, QQ, QR, QS, QT, QU, QV, QW, QX, QY, QZ, iI, Q0, Q1, lC, iJ int32
	var xD, ac, Q2, iK, Q3, Q4, Q5, Q6, Q7, xE, b1, xF, Q8, Q9, xG, xH int32
	var Ra, Rb, Rc, xI, xJ, xK, xL, ga, dh, xM, xN, xO, xP, gb, Rd, Re int32
	var xQ, Rf, lD, xR, Rg, Rh, Ri, Rj, Rk, b2, Rl, xS, Rm, xT, Rn, Ro int32
	var di, Rp, xU, xV, xW, Rq, xX, xY, xZ, Rr, Rs, x0, gc, x1, x2, Rt int32
	var Ru, Rv, Rw, b3, Rx, x3, Ry, x4, Rz, RA, bx, RB, x5, x6, RC, x7 int32
	var RD, x8, RE, RF, b4, RG, x9, ya, RH, yb, RI, yc, RJ, RK, yd, ye int32
	var RL, yf, yg, yh, yi, RM, lE, RN, gd, yj, yk, RO, RP, RQ, RR, RS int32
	var yl, by, RT, ym, RU, yn, RV, RW, dj, RX, yo, yp, yq, RY, yr, ys int32
	var RZ, R0, R1, yt, b5, R2, R3, lF, lG, yu, yv, yw, yx, ge, lH, yy int32
	var yz, yA, iL, yB, yC, R4, lI, yD, yE, R5, R6, R7, bz, R8, yF, R9 int32
	var yG, Sa, Sb, e3, Sc, Sd, Se, lJ, lK, yH, yI, yJ, yK, gf, yL, lL int32
	var yM, at, yN, yO, yP, yQ, Sf, lM, Sg, Sh, Si, Sj, yR, yS, Sk, yT int32
	var yU, yV, yW, yX, yY, yZ, y0, y1, lN, y2, y3, y4, Sl, Sm, Sn, y5 int32
	var bA, So, y6, Sp, y7, Sq, Sr, e4, Ss, bB, St, Su, lO, lP, y8, y9 int32
	var za, zb, gg, zc, lQ, zd, dk, ze, zf, zg, zh, Sv, Sw, zi, Sx, zj int32
	var Sy, Sz, zk, zl, SA, zm, zn, zo, zp, e5, zq, zr, SB, zs, SC, zt int32
	var SD, SE, h, SF, lR, SG, SH, SI, b6, SJ, zu, SK, zv, SL, SM, dl int32
	var SN, zw, zx, zy, SO, zz, zA, SP, SQ, SR, e6, zB, SS, zC, zD, ST int32
	var zE, SU, zF, SV, SW, dm, SX, SY, au, zG, zH, SZ, lS, S0, gh, S1 int32
	var S2, S3, zI, S4, S5, ad, zJ, zK, S6, S7, S8, S9, zL, zM, Ta, zN int32
	var zO, zP, zQ, zR, zS, zT, zU, zV, zW, zX, zY, zZ, gi, z0, z1, z2 int32
	var Tb, Tc, Td, av, Te, Tf, Tg, e7, z3, Th, z4, Ti, z5, Tj, Tk, e8 int32
	var Tl, gj, Tm, Tn, lT, lU, z6, z7, z8, z9, Aa, gk, lV, Ab, S, Ac int32
	var Ad, Ae, Af, Ag, Ah, To, Ai, Tp, Tq, Aj, Ak, Al, Tr, Am, An, iM int32
	var iN, iO, iP, iQ, Ts, Ao, Tt, Tu, iR, lW, iS, iT, Ap, iU, E, gl int32
	var dn, bC, Tv, Tw, Aq, Tx, lX, Ar, lY, As, At, lZ, l4, Au, Av, Ty int32
	var Tz, TA, TB, Aw, Ax, Ay, aw, Az, AA, AB, TC, TD, TE, TF, AC, b7 int32
	var TG, TH, gm, gn, AD, AE, l5, l6, AF, AG, do, gp, iV, iW, b8, AH int32
	var AI, TI, l7, l8, AJ, AK, TJ, AL, TK, AM, TL, TM, AN, TN, AO, AP int32
	var AQ, AR, f, j, TO, AS, TP, AT, TQ, TR, ae, TS, TT, TU, TV, TW int32
	var AU, TX, AV, AW, AX, TY, TZ, AY, ax, T1, T2, T3, T4, AZ, T5, A0 int32
	var A1, A2, T6, A3, T7, A4, T8, T9, dp, Ua, Ub, Uc, Ud, iX, A5, A6 int32
	var Ue, A7, Uf, A8, Ug, Uh, H, Ui, Uj, Uk, Ul, Um, A9, Un, Ba, dq int32
	var Bb, Bc, k, Uo, Bd, Up, Be, Uq, Ur, Bf, Us, Ut, Uu, Uv, bD, Uw int32
	var Bg, Ux, Bh, Uy, Uz, dr, UA, UB, UC, l9, ma, Bi, Bj, Bk, Bl, e9 int32
	var iY, Bm, Bn, UD, ds, Bo, n, Bp, Bq, Br, Bs, Bt, Bu, mb, Bv, Bw int32
	var Bx, UE, UF, By, UG, Bz, UH, UI, UJ, BA, UK, UL, b9, UM, UN, mc int32
	var md, BB, BC, BD, BE, iZ, BF, BG, fa, UO, dt, BH, ay, BI, BJ, BK int32
	var BL, BM, BN, BO, BP, UP, UQ, UR, US, BQ, BR, UT, UU, ca, UV, BS int32
	var UW, BT, UX, UY, du, BU, BV, BW, BX, BY, UZ, U0, BZ, U1, U2, cb int32
	var U3, U4, me, mf, B0, B1, B2, B3, gq, mg, B4, B5, az, B6, B7, U5 int32
	var U6, U7, U8, B8, B9, Ca, Cb, Cc, U9, Va, aA, Vb, Cd, Vc, Ce, Vd int32
	var Ve, bE, Vf, Cf, Vg, Cg, Vh, Vi, fb, Ch, Ci, Vj, Vk, mh, mi, Cj int32
	var Ck, Cl, Cm, mj, gr, Cn, Co, aB, Cp, Cq, Cr, Cs, Vl, Vm, Vn, Vo int32
	var Ct, Cu, Cv, Cw, Cx, Vp, Vq, aC, Vr, Cy, Vs, Cz, Vt, Vu, bF, Vv int32
	var CA, Vw, CB, Vx, Vy, fc, CC, CD, Vz, VA, mk, ml, CE, CF, CG, CH int32
	var gs, CI, mm, CJ, fd, CK, CL, CM, CN, CO, CP, VB, VC, VD, CQ, i0 int32
	var VE, VF, VG, CR, cc, CS, VH, VI, VJ, CT, gt, CU, CV, VK, VL, CW int32
	var mn, CX, CY, CZ, C0, C1, C2, C3, C4, mo, mp, mq, mr, gu, C5, C6 int32
	var C7, VM, VN, VO, VP, C8, C9, Da, Db, Dc, Dd, De, i1, i2, i3, i4 int32
	var i5, i6, Df, Dg, Dh, Di, Dj, fe, ms, mt, mu, mv, mw, mx, my, mz int32
	var mA, mB, mC, mD, mE, Dk, Dl, Dm, Dn, Do, gv, mF, mG, mH, mI, mJ int32
	var mK, mL, mM, mN, mO, mP, Dp, Dq, Dr, Ds, Dt, Du, Dv, Dw, bG, bH int32
	var bI, Dx, v, w, x, y, z, A, Dy, Dz, DA, DB, dv, dw, dx, dy int32
	var DC, DD, DE, DF, DG, DH, DI, mQ, mR, mS, mT, mU, i7, i8, i9, DJ int32
	var DK, DL, DM, af, T, ag, ah, ai, aj, VQ, VR, cd, VS, VT, mV, mW int32
	var DN, DO, DP, DQ, ff, DR, DS, ja, VU, dz, DT, DU, DV, DW, DX, DY int32
	var DZ, D0, D1, D2, mX, mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, jb int32
	var jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr int32
	var js, jt, D3, dA, D4, dB, D5, dC, D6, dD, D7, dE, D8, D9, Ea, Eb int32
	var Ec, Ed, Ee, Ef, Eg, Eh, Ei, Ej, Ek, El, Em, En, Eo, Ep, Eq, Er int32
	var Es, Et, Eu, Ev, Ew, Ex, Ey, Ez, EA, EB, EC, ED, EE, EF, EG, EH int32
	var EI, EJ, EK, EL, EM, EN, EO, EP, EQ, ER, ES, ET, EU, EV, EW, EX int32
	var EY, EZ, E0, E1, E2, E3, E4, E5, E6, E7, E8, E9, Fa, Fb, Fc, Fd int32
	var Fe, Ff, Fg, Fh, Fi, Fj, Fk, Fl, Fm, Fn, Fo, Fp, Fq, Fr, Fs, Ft int32
	var Fu, Fv, Fw, U, m8, gw, gx, gy, Fx, Fy, Fz, FA, FB, FC, ju, jv int32
	var jw, jx, fg, fh, fi, FD, FE, m9, FF, FG, FH, bJ, FI, fj, fk, fl int32
	var fm, fn, V, FJ, FK, aD, gz, gA, gB, gC, gD, aE, na, nb, nc, nd int32
	var ne, fo, FL, L, N, O, P, gE, gF, gG, gH, gI, FM, FN, FO, FP int32
	var FQ, FR, jy, FS, FT, nf, ng, nh, FU, FV, FW, FX, gJ, FY, FZ, F0 int32
	var VV, VW, F1, F2, VX, VY, VZ, V0, ni, ce, F3, F4, F5, F6, F7, F8 int32
	var F9, Ga, Gb, Gc, Gd, Ge, Gf, nj, nk, nl, nm, nn, no, np, nq, nr int32
	var ns, nt, nu, nv, nw, nx, jz, gK, jA, Gg, Gh, Gi, Gj, Gk, Gl, Gm int32
	var Gn, Go, Gp, Gq, Gr, Gs, Gt, Gu, Gv, Gw, Gx, Gy, Gz, GA, GB, GC int32
	var GD, GE, GF, GG, GH, GI, GJ, GK, GL, GM, GN, GO, GP, GQ, GR, GS int32
	var GT, GU, GV, GW, GX, GY, GZ, G2, G3, ny, nz, nA, nB, nC, nD, nE int32
	var nF, nG, nH, nI, nJ, nK, nL, nM, nN, G4, G6, G7, G9, Ha, Hb, Hc int32
	var Hd, He, Hf, Hg, Hh, Hi, Hj, Hk, Hl, Hm, dF, dG, dH, dI, dJ, dK int32
	var dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, nO, Hn, Ho int32
	var dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed int32
	var ee, ef, eg, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, Hp, Hq, gL, gM, gN, gO, gP, gQ, gR, gS int32
	var gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, bK, nP, nQ, nR int32
	var nS, nT, nU, nV, nW, g5, nX, nY, nZ, n0, n1, n2, n3, n4, n5, n6 int32
	var n7, n8, n9, oa, ob, Hr, Hs, g6, g7, g8, g9, ha, hb, hc, hd, he int32
	var hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, cf, cg int32
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw int32
	var cx, cy, cz, cA, cB, Ht, Hu, ht, eh, ei, hu, ej, hv, hw, ek, hx int32
	var hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, Hv, Hw, Hx int32
	var Hy, Hz, HA, HB, HC, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL int32
	var jM, jN, jO, jP, jQ, jR, jS, HD, HE, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, el, em, en, eo, ep, eq int32
	var er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, HF, HG, jT, jU, jV int32
	var jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, HH, HI, HJ int32
	var HK, cT, HL, HM, HN, HO, oc, od, oe, of, cU, HP, aY, hL, hM, fp int32
	var hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, bc, HQ, HR, HS, HT, HU, HV, HW, HX int32
	var HY, HZ, H0, H1, H2, H3, H4, H5, hX, hY, hZ, h0, j9, h1, h2, h3 int32
	var h4, h5, h6, h7, h8, h9, ia, ib, H6, H7, H8, H9, Ia, Ib, Ic, Id int32
	var Ie, If, Ig, Ih, Ii, Ij, Ik, Il, Im, In, Io, Ip, Iq, Ir, Is, It int32
	var Iu, Iv, eC, ic, id, Iw, Ix int32
	_, _, _, _ = Jz, JE, S4, VZ
	Iy = m.G0
	b = Iy - 80
	m.G0 = b
	og = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < og {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = og + 1
fb:
	cV = m.Env.PySequence_Contains(m, l3, l0)
	a = m.M
	if -1 < cV {
		goto fc
	}
	oh = m.G1
	Fn4607(m, oh+46443, 519, oh+1913)
	a = m.M
	eC = l1
	ic = b
	id = 0
z:
	Iw = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < Iw {
		goto aG
	}
	Ix = Iw + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = Ix
	if Ix != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
aG:
	m.G0 = ic + 80
	return id
fc:
	Iz = m.G34
	IA = m.G33
	if cV == 1 {
		goto fd
	}
	t = Iz
fe:
	oi = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < oi {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = oi + 1
ff:
	IB = m.G5
	ie = *(*int32)(unsafe.Add(a, uint32(IB)))
	if 1073741823 < ie {
		goto aH
	}
	IC = m.G5
	*(*int32)(unsafe.Add(a, uint32(IC))) = ie + 1
	if ie == 1073741823 {
		goto aH
	}
	ID = m.G5
	*(*int32)(unsafe.Add(a, uint32(ID))) = ie + 2
aH:
	oj = m.G1
	IE = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[0])))
	ka = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[1])))
	IF = *(*int32)(unsafe.Add(a, uint32(ka)+12))
	fq = m.Env.X_PyDict_GetItem_KnownHash(m, IE, ka, IF)
	a = m.M
	if fq == 0 {
		goto fg
	}
	ok = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < ok {
		ak = fq
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = ok + 1
	ak = fq
aI:
	on = m.G1
	IL = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[0])))
	kb = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[2])))
	IM = *(*int32)(unsafe.Add(a, uint32(kb)+12))
	fr = m.Env.X_PyDict_GetItem_KnownHash(m, IL, kb, IM)
	a = m.M
	if fr == 0 {
		goto fh
	}
	oo = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < oo {
		bd = fr
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(fr))) = oo + 1
	bd = fr
aJ:
	IS = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	IT = m.G32
	if IS == IT {
		goto fi
	}
	ov = b + 52
	fs = bd
	ow = -2147483647
	eD = 0
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eD
	ox = 0
	al = Fn4603(m, fs, ov, ow, ox)
	a = m.M
	if eD == ox {
		goto P
	}
	oy = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < oy {
		goto P
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = oz
	if oz != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
P:
	oA = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < oA {
		goto aK
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = oB
	if oB != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
aK:
	IU = m.G5
	ig = 0
	if al == ig {
		HN = IU
		HO = ig
		goto aL
	}
	IV = m.G33
	if al == IV {
		goto aM
	}
	IW = m.G34
	if al == IW {
		goto aM
	}
	IX = m.G5
	if al != IX {
		goto fk
	}
aM:
	IY = m.G33
	oF = base.B2i32(al == IY)
fl:
	oG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < oG {
		goto aN
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = oH
	if oH != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aN:
	if oF == 0 {
		i = l1
		goto aO
	}
	IZ = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(IZ)+uint32(_consts[3])))
	I0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	oJ = *(*int32)(unsafe.Add(a, uint32(I0)+72))
	if oJ == 0 {
		goto fm
	}
	I1 = m.T0[oJ].(func(*base.Module, int32, int32) int32)(m, l1, oI)
	a = m.M
	ke = I1
fn:
	I3 = m.G5
	if ke != 0 {
		goto fo
	}
	oc = l1
	od = I3
	oe = 525
	of = ig
aP:
	cU = 0
	hL = oc
	hM = cU
	fp = od
	hN = oe
	hO = cU
	hP = of
	hQ = cU
	hR = cU
	hS = cU
	hT = cU
	hU = cU
	hV = cU
	hW = ak
A:
	aZ = hL
	a0 = hM
	a1 = fp
	a2 = fp
	a3 = hN
	a4 = hO
	a5 = hP
	a6 = hQ
	a7 = hR
	a8 = hS
	a9 = hT
	ba = hU
	bb = hV
	bc = hW
c:
	HQ = m.G1
	Fn4607(m, HQ+46443, a3, HQ+1913)
	a = m.M
	HR = aZ
	HS = b
	HT = a0
	HU = t
	HV = a1
	HW = a2
	HX = a4
	HY = a5
	HZ = a6
	H0 = a7
	H1 = a8
	H2 = a9
	H3 = ba
	H4 = bb
	H5 = bc
fp:
	hX = HR
	hY = HS
	hZ = HT
	h0 = 0
	j9 = HU
	h1 = HV
	h2 = HW
	h3 = HX
	h4 = HY
	h5 = HZ
	h6 = H0
	h7 = H1
	h8 = H2
	h9 = H3
	ia = H4
	ib = H5
fq:
	H6 = *(*int32)(unsafe.Add(a, uint32(j9)))
	if 1073741823 < H6 {
		goto aQ
	}
	H7 = H6 + -1
	*(*int32)(unsafe.Add(a, uint32(j9))) = H7
	if H7 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, j9)
	a = m.M
aQ:
	if h1 == 0 {
		goto Q
	}
	H8 = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < H8 {
		goto Q
	}
	H9 = H8 + -1
	*(*int32)(unsafe.Add(a, uint32(h1))) = H9
	if H9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
Q:
	if h2 == 0 {
		goto R
	}
	Ia = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < Ia {
		goto R
	}
	Ib = Ia + -1
	*(*int32)(unsafe.Add(a, uint32(h2))) = Ib
	if Ib != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h2)
	a = m.M
R:
	if ib == 0 {
		goto S
	}
	Ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < Ic {
		goto S
	}
	Id = Ic + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = Id
	if Id != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
S:
	if hZ == 0 {
		goto T
	}
	Ie = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < Ie {
		goto T
	}
	If = Ie + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = If
	if If != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, hZ)
	a = m.M
T:
	if ia == 0 {
		goto U
	}
	Ig = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < Ig {
		goto U
	}
	Ih = Ig + -1
	*(*int32)(unsafe.Add(a, uint32(ia))) = Ih
	if Ih != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
U:
	if h9 == 0 {
		goto V
	}
	Ii = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < Ii {
		goto V
	}
	Ij = Ii + -1
	*(*int32)(unsafe.Add(a, uint32(h9))) = Ij
	if Ij != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h9)
	a = m.M
V:
	if h8 == 0 {
		goto W
	}
	Ik = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < Ik {
		goto W
	}
	Il = Ik + -1
	*(*int32)(unsafe.Add(a, uint32(h8))) = Il
	if Il != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, h8)
	a = m.M
W:
	if h3 == 0 {
		goto X
	}
	Im = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < Im {
		goto X
	}
	In = Im + -1
	*(*int32)(unsafe.Add(a, uint32(h3))) = In
	if In != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, h3)
	a = m.M
X:
	if h7 == 0 {
		goto Y
	}
	Io = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < Io {
		goto Y
	}
	Ip = Io + -1
	*(*int32)(unsafe.Add(a, uint32(h7))) = Ip
	if Ip != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h7)
	a = m.M
Y:
	if h6 == 0 {
		goto Z
	}
	Iq = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < Iq {
		goto Z
	}
	Ir = Iq + -1
	*(*int32)(unsafe.Add(a, uint32(h6))) = Ir
	if Ir != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h6)
	a = m.M
Z:
	if h5 == 0 {
		goto aa
	}
	Is = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < Is {
		goto aa
	}
	It = Is + -1
	*(*int32)(unsafe.Add(a, uint32(h5))) = It
	if It != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, h5)
	a = m.M
aa:
	if h4 == 0 {
		eC = hX
		ic = hY
		id = h0
		goto z
	}
	Iu = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < Iu {
		eC = hX
		ic = hY
		id = h0
		goto z
	}
	Iv = Iu + -1
	*(*int32)(unsafe.Add(a, uint32(h4))) = Iv
	if Iv != 0 {
		eC = hX
		ic = hY
		id = h0
		goto z
	}
	m.Env.X_Py_Dealloc(m, h4)
	a = m.M
	eC = hX
	ic = hY
	id = h0
	goto z
fd:
	t = IA
	goto fe
aR:
	aY = 0
	hL = l1
	hM = aY
	fp = HP
	hN = 522
	hO = aY
	hP = aY
	hQ = aY
	hR = aY
	hS = aY
	hT = aY
	hU = aY
	hV = aY
	hW = aY
	goto A
fg:
	ol = m.Env.PyErr_Occurred(m)
	a = m.M
	if ol == 0 {
		goto fr
	}
	IG = m.G8
	IH = *(*int32)(unsafe.Add(a, uint32(IG)))
	II = m.G5
	IJ = m.Env.PyErr_GivenExceptionMatches(m, ol, IH)
	a = m.M
	if IJ == 0 {
		HP = II
		goto aR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fr:
	IK = m.G5
	om = Fn4614(m, ka)
	a = m.M
	if om == 0 {
		HP = IK
		goto aR
	}
	ak = om
	goto aI
aL:
	oc = l1
	od = HN
	oe = 523
	of = HO
	goto aP
aS:
	HN = HM
	HO = 0
	goto aL
fh:
	op = m.Env.PyErr_Occurred(m)
	a = m.M
	if op == 0 {
		goto fs
	}
	IN = m.G8
	IO = *(*int32)(unsafe.Add(a, uint32(IN)))
	IP = m.G5
	IQ = m.Env.PyErr_GivenExceptionMatches(m, op, IO)
	a = m.M
	if IQ == 0 {
		HM = IP
		goto aS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fs:
	IR = m.G5
	oq = Fn4614(m, kb)
	a = m.M
	if oq == 0 {
		HM = IR
		goto aS
	}
	bd = oq
	goto aJ
fi:
	kc = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	kd = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	or = *(*int32)(unsafe.Add(a, uint32(kd)))
	if 1073741823 < or {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(kd))) = or + 1
ft:
	os = *(*int32)(unsafe.Add(a, uint32(kc)))
	if 1073741823 < os {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(kc))) = os + 1
fu:
	ot = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ot {
		goto aT
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ou
	if ou != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aT:
	ov = b + 48
	fs = kc
	ow = 2
	eD = kd
	goto fj
aU:
	oc = i
	od = HL
	oe = 526
	of = ig
	goto aP
aV:
	cT = 0
	hL = i
	hM = cT
	fp = HJ
	hN = 528
	hO = cT
	hP = HK
	hQ = cT
	hR = cT
	hS = cT
	hT = cT
	hU = cT
	hV = cT
	hW = c
	goto A
aW:
	HJ = HI
	HK = 0
	goto aV
B:
	HH = m.G1
	Fn4607(m, HH+46443, j1, HH+1913)
	a = m.M
	HR = jT
	HS = jU
	HT = jV
	HU = jW
	HV = jX
	HW = jY
	HX = jZ
	HY = j0
	HZ = j2
	H0 = j3
	H1 = j4
	H2 = j5
	H3 = j6
	H4 = j7
	H5 = j8
	goto fp
s:
	HF = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < HF {
		jT = el
		jU = em
		jV = en
		jW = eo
		jX = ep
		jY = eq
		jZ = er
		j0 = es
		j1 = eu
		j2 = ev
		j3 = ew
		j4 = ex
		j5 = ey
		j6 = ez
		j7 = eA
		j8 = eB
		goto B
	}
	HG = HF + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = HG
	if HG != 0 {
		jT = el
		jU = em
		jV = en
		jW = eo
		jX = ep
		jY = eq
		jZ = er
		j0 = es
		j1 = eu
		j2 = ev
		j3 = ew
		j4 = ex
		j5 = ey
		j6 = ez
		j7 = eA
		j8 = eB
		goto B
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
	jT = el
	jU = em
	jV = en
	jW = eo
	jX = ep
	jY = eq
	jZ = er
	j0 = es
	j1 = eu
	j2 = ev
	j3 = ew
	j4 = ex
	j5 = ey
	j6 = ez
	j7 = eA
	j8 = eB
	goto B
i:
	if cK == 0 {
		jT = cC
		jU = cD
		jV = cE
		jW = cF
		jX = cG
		jY = cH
		jZ = cI
		j0 = cJ
		j1 = cL
		j2 = cM
		j3 = cN
		j4 = cO
		j5 = cP
		j6 = cQ
		j7 = cR
		j8 = cS
		goto B
	}
	el = cC
	em = cD
	en = cE
	eo = cF
	ep = cG
	eq = cH
	er = cI
	es = cJ
	et = cK
	eu = cL
	ev = cM
	ew = cN
	ex = cO
	ey = cP
	ez = cQ
	eA = cR
	eB = cS
	goto s
aX:
	HD = *(*int32)(unsafe.Add(a, uint32(jL)))
	if 1073741823 < HD {
		cC = jB
		cD = jC
		cE = jD
		cF = jE
		cG = jF
		cH = jG
		cI = jH
		cJ = jI
		cK = jJ
		cL = jK
		cM = jM
		cN = jN
		cO = jO
		cP = jP
		cQ = jQ
		cR = jR
		cS = jS
		goto i
	}
	HE = HD + -1
	*(*int32)(unsafe.Add(a, uint32(jL))) = HE
	if HE != 0 {
		cC = jB
		cD = jC
		cE = jD
		cF = jE
		cG = jF
		cH = jG
		cI = jH
		cJ = jI
		cK = jJ
		cL = jK
		cM = jM
		cN = jN
		cO = jO
		cP = jP
		cQ = jQ
		cR = jR
		cS = jS
		goto i
	}
	m.Env.X_Py_Dealloc(m, jL)
	a = m.M
	cC = jB
	cD = jC
	cE = jD
	cF = jE
	cG = jF
	cH = jG
	cI = jH
	cJ = jI
	cK = jJ
	cL = jK
	cM = jM
	cN = jN
	cO = jO
	cP = jP
	cQ = jQ
	cR = jR
	cS = jS
	goto i
C:
	if ek == 0 {
		goto ab
	}
	Hv = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < Hv {
		goto ab
	}
	Hw = Hv + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = Hw
	if Hw != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
ab:
	if ei == 0 {
		goto ac
	}
	Hx = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < Hx {
		goto ac
	}
	Hy = Hx + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = Hy
	if Hy != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
ac:
	if eh == 0 {
		goto ad
	}
	Hz = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < Hz {
		goto ad
	}
	HA = Hz + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = HA
	if HA != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
ad:
	if ej == 0 {
		goto ae
	}
	HB = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < HB {
		goto ae
	}
	HC = HB + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = HC
	if HC != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
ae:
	if hD == 0 {
		cC = ht
		cD = hu
		cE = hv
		cF = hw
		cG = hx
		cH = hy
		cI = hz
		cJ = hA
		cK = hB
		cL = hC
		cM = hE
		cN = hF
		cO = hG
		cP = hH
		cQ = hI
		cR = hJ
		cS = hK
		goto i
	}
	jB = ht
	jC = hu
	jD = hv
	jE = hw
	jF = hx
	jG = hy
	jH = hz
	jI = hA
	jJ = hB
	jK = hC
	jL = hD
	jM = hE
	jN = hF
	jO = hG
	jP = hH
	jQ = hI
	jR = hJ
	jS = hK
	goto aX
n:
	Ht = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < Ht {
		ht = cf
		eh = cg
		ei = ch
		hu = ci
		ej = cj
		hv = ck
		hw = cm
		ek = cn
		hx = co
		hy = cp
		hz = cq
		hA = cr
		hB = cs
		hC = ct
		hD = cu
		hE = cv
		hF = cw
		hG = cx
		hH = cy
		hI = cz
		hJ = cA
		hK = cB
		goto C
	}
	Hu = Ht + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = Hu
	if Hu != 0 {
		ht = cf
		eh = cg
		ei = ch
		hu = ci
		ej = cj
		hv = ck
		hw = cm
		ek = cn
		hx = co
		hy = cp
		hz = cq
		hA = cr
		hB = cs
		hC = ct
		hD = cu
		hE = cv
		hF = cw
		hG = cx
		hH = cy
		hI = cz
		hJ = cA
		hK = cB
		goto C
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	ht = cf
	eh = cg
	ei = ch
	hu = ci
	ej = cj
	hv = ck
	hw = cm
	ek = cn
	hx = co
	hy = cp
	hz = cq
	hA = cr
	hB = cs
	hC = ct
	hD = cu
	hE = cv
	hF = cw
	hG = cx
	hH = cy
	hI = cz
	hJ = cA
	hK = cB
	goto C
D:
	if hc == 0 {
		ht = g6
		eh = g7
		ei = g8
		hu = g9
		ej = ha
		hv = hb
		hw = hd
		ek = he
		hx = hf
		hy = hg
		hz = hh
		hA = hi
		hB = hj
		hC = hk
		hD = hl
		hE = hm
		hF = hn
		hG = ho
		hH = hp
		hI = hq
		hJ = hr
		hK = hs
		goto C
	}
	cf = g6
	cg = g7
	ch = g8
	ci = g9
	cj = ha
	ck = hb
	cl = hc
	cm = hd
	cn = he
	co = hf
	cp = hg
	cq = hh
	cr = hi
	cs = hj
	ct = hk
	cu = hl
	cv = hm
	cw = hn
	cx = ho
	cy = hp
	cz = hq
	cA = hr
	cB = hs
	goto n
af:
	Hr = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < Hr {
		goto aY
	}
	Hs = Hr + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = Hs
	if Hs != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
aY:
	g6 = nP
	g7 = oa
	g8 = n9
	g9 = nQ
	ha = ob
	hb = nR
	hc = nS
	hd = nT
	he = nU
	hf = nV
	hg = nW
	hh = nX
	hi = nY
	hj = nZ
	hk = n0
	hl = n1
	hm = n2
	hn = n3
	ho = n4
	hp = n5
	hq = n6
	hr = n7
	hs = n8
	goto D
E:
	bK = 0
	if gS == bK {
		g6 = gL
		g7 = bK
		g8 = bK
		g9 = gM
		ha = bK
		hb = gN
		hc = gO
		hd = gP
		he = bK
		hf = gQ
		hg = gR
		hh = gT
		hi = gU
		hj = gV
		hk = gW
		hl = gX
		hm = gY
		hn = gZ
		ho = g0
		hp = g1
		hq = g2
		hr = g3
		hs = g4
		goto D
	}
	nP = gL
	nQ = gM
	nR = gN
	nS = gO
	nT = gP
	nU = bK
	nV = gQ
	nW = gR
	g5 = gS
	nX = gT
	nY = gU
	nZ = gV
	n0 = gW
	n1 = gX
	n2 = gY
	n3 = gZ
	n4 = g0
	n5 = g1
	n6 = g2
	n7 = g3
	n8 = g4
	n9 = bK
	oa = bK
	ob = bK
	goto af
g:
	Hp = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < Hp {
		gL = aF
		gM = b
		gN = aG
		gO = aH
		gP = t
		gQ = aJ
		gR = aK
		gS = aL
		gT = aM
		gU = aN
		gV = aO
		gW = aP
		gX = aQ
		gY = aR
		gZ = aS
		g0 = aT
		g1 = aU
		g2 = aV
		g3 = aW
		g4 = aX
		goto E
	}
	Hq = Hp + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = Hq
	if Hq != 0 {
		gL = aF
		gM = b
		gN = aG
		gO = aH
		gP = t
		gQ = aJ
		gR = aK
		gS = aL
		gT = aM
		gU = aN
		gV = aO
		gW = aP
		gX = aQ
		gY = aR
		gZ = aS
		g0 = aT
		g1 = aU
		g2 = aV
		g3 = aW
		g4 = aX
		goto E
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	gL = aF
	gM = b
	gN = aG
	gO = aH
	gP = t
	gQ = aJ
	gR = aK
	gS = aL
	gT = aM
	gU = aN
	gV = aO
	gW = aP
	gX = aQ
	gY = aR
	gZ = aS
	g0 = aT
	g1 = aU
	g2 = aV
	g3 = aW
	g4 = aX
	goto E
o:
	if d1 == 0 {
		gL = dY
		gM = b
		gN = dZ
		gO = d0
		gP = t
		gQ = d2
		gR = d3
		gS = d4
		gT = d5
		gU = d6
		gV = d7
		gW = d8
		gX = d9
		gY = ea
		gZ = eb
		g0 = ec
		g1 = ed
		g2 = ee
		g3 = ef
		g4 = eg
		goto E
	}
	aF = dY
	aG = dZ
	aH = d0
	aI = d1
	aJ = d2
	aK = d3
	aL = d4
	aM = d5
	aN = d6
	aO = d7
	aP = d8
	aQ = d9
	aR = ea
	aS = eb
	aT = ec
	aU = ed
	aV = ee
	aW = ef
	aX = eg
	goto g
t:
	nO = 0
	Hn = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < Hn {
		dY = dF
		dZ = dH
		d0 = dI
		d1 = dJ
		d2 = dK
		d3 = dL
		d4 = nO
		d5 = dM
		d6 = dN
		d7 = dO
		d8 = dP
		d9 = dQ
		ea = dR
		eb = dS
		ec = dT
		ed = dU
		ee = dV
		ef = dW
		eg = dX
		goto o
	}
	Ho = Hn + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = Ho
	if Ho != 0 {
		dY = dF
		dZ = dH
		d0 = dI
		d1 = dJ
		d2 = dK
		d3 = dL
		d4 = nO
		d5 = dM
		d6 = dN
		d7 = dO
		d8 = dP
		d9 = dQ
		ea = dR
		eb = dS
		ec = dT
		ed = dU
		ee = dV
		ef = dW
		eg = dX
		goto o
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
	dY = dF
	dZ = dH
	d0 = dI
	d1 = dJ
	d2 = dK
	d3 = dL
	d4 = nO
	d5 = dM
	d6 = dN
	d7 = dO
	d8 = dP
	d9 = dQ
	ea = dR
	eb = dS
	ec = dT
	ed = dU
	ee = dV
	ef = dW
	eg = dX
	goto o
aZ:
	Hm = 0
	dF = i
	dG = G4
	dH = G6
	dI = G7
	dJ = G9
	dK = Ha
	dL = Hb
	dM = Hc
	dN = Hd
	dO = Hm
	dP = He
	dQ = Hm
	dR = Hf
	dS = Hg
	dT = Hh
	dU = Hi
	dV = Hj
	dW = Hk
	dX = Hl
	goto t
ag:
	G4 = nz
	G6 = nA
	G7 = 0
	G9 = nB
	Ha = nC
	Hb = nD
	Hc = nE
	Hd = nF
	He = nG
	Hf = nH
	Hg = nI
	Hh = nJ
	Hi = nK
	Hj = nL
	Hk = nM
	Hl = nN
	goto aZ
a0:
	ny = 0
	nz = GQ
	nA = GR
	nB = ny
	nC = GS
	nD = GT
	nE = GU
	nF = ny
	nG = GV
	nH = ny
	nI = GW
	nJ = GX
	nK = GY
	nL = GZ
	nM = G2
	nN = G3
	goto ag
a1:
	GQ = GF
	GR = GG
	GS = GH
	GT = GI
	GU = GJ
	GV = GK
	GW = 0
	GX = GL
	GY = GM
	GZ = GN
	G2 = GO
	G3 = GP
	goto a0
a2:
	GE = 0
	GF = Gv
	GG = Gw
	GH = Gx
	GI = Gy
	GJ = GE
	GK = Gz
	GL = GE
	GM = GA
	GN = GB
	GO = GC
	GP = GD
	goto a1
a3:
	Gv = Gn
	Gw = Go
	Gx = Gp
	Gy = Gq
	Gz = Gr
	GA = 0
	GB = Gs
	GC = Gt
	GD = Gu
	goto a2
a4:
	Gm = 0
	Gn = Gg
	Go = Gh
	Gp = Gi
	Gq = Gj
	Gr = Gk
	Gs = Gm
	Gt = Gm
	Gu = Gl
	goto a3
F:
	Gg = C
	Gh = jz
	Gi = gK
	Gj = gK
	Gk = jA
	Gl = c
	goto a4
ah:
	nx = 0
	dY = i
	dZ = nj
	d0 = nx
	d1 = nk
	d2 = nl
	d3 = nm
	d4 = nn
	d5 = no
	d6 = np
	d7 = nx
	d8 = nq
	d9 = nx
	ea = nr
	eb = ns
	ec = nt
	ed = nu
	ee = nv
	ef = nw
	eg = c
	goto o
a5:
	nj = F3
	nk = F4
	nl = F5
	nm = F6
	nn = 0
	no = F7
	np = F8
	nq = F9
	nr = Ga
	ns = Gb
	nt = Gc
	nu = Gd
	nv = Ge
	nw = Gf
	goto ah
a6:
	FZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < FZ {
		goto a7
	}
	F0 = FZ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = F0
	if F0 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a7:
	VV = m.G5
	VW = Fn4878(m)
	a = m.M
	if VW != 0 {
		ni = VV
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = FY
	F1 = m.G1
	if cW != 0 {
		goto fw
	}
	F2 = 26280
fx:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F1 + F2
	VX = m.G39
	VY = *(*int32)(unsafe.Add(a, uint32(VX)))
	VZ = m.Env.PyErr_Format(m, VY, F1+49410, b+32)
	a = m.M
	V0 = m.G5
	ni = V0
fv:
	ce = 0
	F3 = 0
	F4 = cW
	F5 = ni
	F6 = ni
	F7 = ce
	F8 = ce
	F9 = 528
	Ga = ce
	Gb = ce
	Gc = ce
	Gd = ce
	Ge = ce
	Gf = ce
	goto a5
a8:
	gJ = 0
	hL = i
	hM = d
	fp = FU
	hN = FV
	hO = gJ
	hP = FW
	hQ = FX
	hR = gJ
	hS = gJ
	hT = gJ
	hU = gJ
	hV = e
	hW = c
	goto A
ai:
	FU = nf
	FV = ng
	FW = nh
	FX = 0
	goto a8
a9:
	nf = FT
	ng = 530
	nh = kj
	goto ai
ba:
	nf = FS
	ng = 532
	nh = 0
	goto ai
bb:
	jy = 0
	aZ = i
	a0 = d
	a1 = FM
	a2 = FN
	a3 = FO
	a4 = jy
	a5 = FP
	a6 = FQ
	a7 = FR
	a8 = jy
	a9 = jy
	ba = jy
	bb = e
	bc = c
	goto c
u:
	FM = gE
	FN = gF
	FO = gG
	FP = gH
	FQ = gI
	FR = 0
	goto bb
b:
	gE = L
	gF = N
	gG = O
	gH = P
	gI = 0
	goto u
bc:
	L = l
	N = FL
	O = 536
	P = 0
	goto b
aj:
	fo = 0
	nz = na
	nA = d
	nB = nb
	nC = l
	nD = nc
	nE = fo
	nF = fo
	nG = nd
	nH = fo
	nI = fo
	nJ = fo
	nK = fo
	nL = ne
	nM = e
	nN = c
	goto ag
v:
	aE = 0
	aF = i
	aG = d
	aH = aE
	aI = gz
	aJ = gA
	aK = gB
	aL = aE
	aM = aE
	aN = aE
	aO = gC
	aP = gD
	aQ = aE
	aR = aE
	aS = aE
	aT = aE
	aU = aE
	aV = aE
	aW = e
	aX = c
	goto g
bd:
	aD = 0
	dF = i
	dG = X
	dH = d
	dI = aD
	dJ = aD
	dK = l
	dL = FK
	dM = aD
	dN = aD
	dO = aD
	dP = 538
	dQ = aD
	dR = aD
	dS = aD
	dT = aD
	dU = aD
	dV = kt
	dW = e
	dX = c
	goto t
be:
	L = l
	N = FJ
	O = 540
	P = 0
	goto b
p:
	V = 0
	cf = i
	cg = V
	ch = V
	ci = b
	cj = V
	ck = d
	cl = fj
	cm = t
	cn = V
	co = fk
	cp = fl
	cq = V
	cr = V
	cs = fm
	ct = fn
	cu = V
	cv = V
	cw = V
	cx = V
	cy = V
	cz = V
	cA = e
	cB = c
	goto n
bf:
	nf = FI
	ng = 545
	nh = 0
	goto ai
bg:
	bJ = 0
	aF = i
	aG = d
	aH = bJ
	aI = FE
	aJ = m9
	aK = m9
	aL = bJ
	aM = bJ
	aN = bJ
	aO = FF
	aP = FG
	aQ = FH
	aR = bJ
	aS = bJ
	aT = bJ
	aU = bJ
	aV = bJ
	aW = e
	aX = c
	goto g
bh:
	L = q
	N = o
	O = 548
	P = 0
	goto b
q:
	FD = 0
	FM = q
	FN = fg
	FO = fh
	FP = FD
	FQ = FD
	FR = fi
	goto bb
G:
	gE = q
	gF = jv
	gG = jw
	gH = 0
	gI = jx
	goto u
bi:
	ju = 0
	aZ = i
	a0 = d
	a1 = F
	a2 = Fy
	a3 = Fz
	a4 = ju
	a5 = FA
	a6 = FB
	a7 = FC
	a8 = ju
	a9 = ju
	ba = ju
	bb = e
	bc = c
	goto c
w:
	Fx = 0
	Fy = gw
	Fz = gx
	FA = Fx
	FB = gy
	FC = Fx
	goto bi
ak:
	gw = bO
	gx = 570
	gy = 0
	goto w
al:
	gw = m8
	gx = 575
	gy = 0
	goto w
bj:
	U = 0
	cf = i
	cg = U
	ch = U
	ci = b
	cj = U
	ck = d
	cl = D
	cm = t
	cn = U
	co = F
	cp = Fw
	cq = U
	cr = U
	cs = kH
	ct = 578
	cu = U
	cv = U
	cw = U
	cx = U
	cy = U
	cz = U
	cA = e
	cB = c
	goto n
bk:
	Fv = 0
	nP = i
	nQ = b
	nR = Fc
	nS = Fd
	nT = t
	nU = Fe
	nV = Ff
	nW = Fg
	g5 = Fh
	nX = Fi
	nY = Fj
	nZ = Fv
	n0 = Fk
	n1 = Fv
	n2 = Fl
	n3 = Fm
	n4 = Fn
	n5 = Fo
	n6 = Fp
	n7 = Fq
	n8 = Fr
	n9 = Fs
	oa = Ft
	ob = Fu
	goto af
bl:
	Fc = EU
	Fd = EV
	Fe = EW
	Ff = EX
	Fg = EY
	Fh = EZ
	Fi = E0
	Fj = E1
	Fk = E2
	Fl = E3
	Fm = E4
	Fn = E5
	Fo = E6
	Fp = E7
	Fq = E8
	Fr = E9
	Fs = Fa
	Ft = Fb
	Fu = 0
	goto bk
bm:
	EU = ED
	EV = EE
	EW = EF
	EX = EG
	EY = EH
	EZ = EI
	E0 = EJ
	E1 = EK
	E2 = EL
	E3 = EM
	E4 = EN
	E5 = EO
	E6 = EP
	E7 = EQ
	E8 = ER
	E9 = ES
	Fa = ET
	Fb = 0
	goto bl
bn:
	ED = En
	EE = Eo
	EF = Ep
	EG = Eq
	EH = Er
	EI = Es
	EJ = Et
	EK = Eu
	EL = Ev
	EM = Ew
	EN = Ex
	EO = Ey
	EP = Ez
	EQ = EA
	ER = EB
	ES = EC
	ET = 0
	goto bm
bo:
	En = D8
	Eo = D9
	Ep = 0
	Eq = Ea
	Er = Eb
	Es = Ec
	Et = Ed
	Eu = Ee
	Ev = Ef
	Ew = Eg
	Ex = Eh
	Ey = Ei
	Ez = Ej
	EA = Ek
	EB = El
	EC = Em
	goto bn
bp:
	dE = 0
	D8 = d
	D9 = D
	Ea = F
	Eb = D7
	Ec = bo
	Ed = dE
	Ee = dE
	Ef = 579
	Eg = dE
	Eh = dE
	Ei = dE
	Ej = dE
	Ek = dE
	El = e
	Em = c
	goto bo
bq:
	dD = 0
	En = d
	Eo = D
	Ep = bP
	Eq = F
	Er = D6
	Es = bo
	Et = dD
	Eu = dD
	Ev = 580
	Ew = dD
	Ex = dD
	Ey = dD
	Ez = dD
	EA = dD
	EB = e
	EC = c
	goto bn
br:
	dC = 0
	ED = d
	EE = D
	EF = bP
	EG = F
	EH = D5
	EI = bo
	EJ = dC
	EK = dC
	EL = 581
	EM = dC
	EN = dC
	EO = dC
	EP = dC
	EQ = dC
	ER = e
	ES = c
	ET = c4
	goto bm
bs:
	dB = 0
	EU = d
	EV = D
	EW = bP
	EX = F
	EY = D4
	EZ = bo
	E0 = dB
	E1 = dB
	E2 = 582
	E3 = dB
	E4 = dB
	E5 = dB
	E6 = dB
	E7 = dB
	E8 = e
	E9 = c
	Fa = c4
	Fb = eQ
	goto bl
bt:
	dA = 0
	Fc = d
	Fd = D
	Fe = bP
	Ff = F
	Fg = D3
	Fh = bo
	Fi = dA
	Fj = dA
	Fk = 583
	Fl = dA
	Fm = dA
	Fn = dA
	Fo = dA
	Fp = dA
	Fq = e
	Fr = c
	Fs = c4
	Ft = eQ
	Fu = fW
	goto bk
fy:
	hX = i
	hY = b
	hZ = d
	h0 = DU
	j9 = t
	h1 = af
	h2 = p
	h3 = T
	h4 = ag
	h5 = ah
	h6 = ai
	h7 = aj
	h8 = r
	h9 = s
	ia = e
	ib = c
	goto fq
am:
	jt = 0
	if jc == jt {
		dY = jb
		dZ = jd
		d0 = jt
		d1 = je
		d2 = jf
		d3 = jg
		d4 = jt
		d5 = jh
		d6 = ji
		d7 = jj
		d8 = jk
		d9 = jl
		ea = jm
		eb = jn
		ec = jo
		ed = jp
		ee = jq
		ef = jr
		eg = js
		goto o
	}
	dF = jb
	dG = jc
	dH = jd
	dI = jt
	dJ = je
	dK = jf
	dL = jg
	dM = jh
	dN = ji
	dO = jj
	dP = jk
	dQ = jl
	dR = jm
	dS = jn
	dT = jo
	dU = jp
	dV = jq
	dW = jr
	dX = js
	goto t
fk:
	oC = 0
	oD = m.Env.PyObject_IsTrue(m, al)
	a = m.M
	oE = m.G5
	if oC <= oD {
		oF = oD
		goto fl
	}
	W = 0
	jb = l1
	jc = al
	jd = W
	je = W
	jf = oE
	jg = oE
	jh = W
	ji = W
	jj = oC
	jk = 523
	jl = W
	jm = W
	jn = W
	jo = W
	jp = W
	jq = W
	jr = W
	js = ak
	goto am
aO:
	oM = m.G1
	I4 = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[0])))
	kf = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[4])))
	I5 = *(*int32)(unsafe.Add(a, uint32(kf)+12))
	ft = m.Env.X_PyDict_GetItem_KnownHash(m, I4, kf, I5)
	a = m.M
	if ft == 0 {
		goto fz
	}
	oN = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < oN {
		be = ft
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = oN + 1
	be = ft
bu:
	Jb = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(Jb)+uint32(_consts[5])))
	Jc = *(*int32)(unsafe.Add(a, uint32(be)+4))
	oR = *(*int32)(unsafe.Add(a, uint32(Jc)+72))
	if oR == 0 {
		goto fA
	}
	Jd = m.T0[oR].(func(*base.Module, int32, int32) int32)(m, be, oQ)
	a = m.M
	bf = Jd
fB:
	oS = m.G5
	if bf != 0 {
		goto fC
	}
	Gg = be
	Gh = 0
	Gi = oS
	Gj = oS
	Gk = 526
	Gl = ak
	goto a4
fm:
	I2 = m.Env.PyObject_GetAttr(m, l1, oI)
	a = m.M
	ke = I2
	goto fn
fo:
	oK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < oK {
		goto bv
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = oL
	if oL != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
bv:
	i = ke
	goto aO
fz:
	oO = m.Env.PyErr_Occurred(m)
	a = m.M
	if oO == 0 {
		goto fD
	}
	I6 = m.G8
	I7 = *(*int32)(unsafe.Add(a, uint32(I6)))
	I8 = m.G5
	I9 = m.Env.PyErr_GivenExceptionMatches(m, oO, I7)
	a = m.M
	if I9 == 0 {
		HL = I8
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fD:
	Ja = m.G5
	oP = Fn4614(m, kf)
	a = m.M
	if oP == 0 {
		HL = Ja
		goto aU
	}
	be = oP
	goto bu
fA:
	Je = m.Env.PyObject_GetAttr(m, be, oQ)
	a = m.M
	bf = Je
	goto fB
fC:
	oT = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < oT {
		goto bw
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = oU
	if oU != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bw:
	Jf = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[6])))
	Jg = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	oW = *(*int32)(unsafe.Add(a, uint32(Jg)+72))
	if oW == 0 {
		goto fE
	}
	Jh = m.T0[oW].(func(*base.Module, int32, int32) int32)(m, bf, oV)
	a = m.M
	eE = Jh
fF:
	oX = m.G5
	if eE != 0 {
		goto fG
	}
	am = 0
	D8 = am
	D9 = am
	Ea = oX
	Eb = oX
	Ec = bf
	Ed = am
	Ee = am
	Ef = 526
	Eg = am
	Eh = am
	Ei = am
	Ej = am
	Ek = am
	El = am
	Em = ak
	goto bo
fE:
	Ji = m.Env.PyObject_GetAttr(m, bf, oV)
	a = m.M
	eE = Ji
	goto fF
fG:
	oY = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < oY {
		goto bx
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = oZ
	if oZ != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bx:
	o0 = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < o0 {
		goto by
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = o1
	if o1 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
by:
	if i != eE {
		goto fH
	}
	c = ak
an:
	o5 = m.G1
	Jj = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[0])))
	kg = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[7])))
	Jk = *(*int32)(unsafe.Add(a, uint32(kg)+12))
	fu = m.Env.X_PyDict_GetItem_KnownHash(m, Jj, kg, Jk)
	a = m.M
	if fu == 0 {
		goto fI
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < o6 {
		bg = fu
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = o6 + 1
	bg = fu
bz:
	Jq = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	Jr = m.G32
	if Jq == Jr {
		goto fJ
	}
	pd = b + 52
	fv = bg
	pe = -2147483647
	eF = 0
fK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eF
	pf = 0
	C = Fn4603(m, fv, pd, pe, pf)
	a = m.M
	if eF == pf {
		goto ao
	}
	pg = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < pg {
		goto ao
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = ph
	if ph != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
ao:
	pi = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < pi {
		goto bA
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = pj
	if pj != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
bA:
	Js = m.G5
	kj = 0
	if C == kj {
		HJ = Js
		HK = kj
		goto aV
	}
	pk = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Jt = m.G16
	if pk == Jt {
		goto fL
	}
	Ju = m.G22
	if pk != Ju {
		goto fM
	}
	pl = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if pl != 2 {
		fw = pl
		goto bB
	}
	pm = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ih = *(*int32)(unsafe.Add(a, uint32(pm)))
	pn = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < pn {
		po = pm
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(ih))) = pn + 1
	Jv = *(*int32)(unsafe.Add(a, uint32(C)+12))
	po = Jv
fN:
	kk = *(*int32)(unsafe.Add(a, uint32(po)+4))
	pp = *(*int32)(unsafe.Add(a, uint32(kk)))
	if pp <= 1073741823 {
		pw = pp
		kn = kk
		px = ih
		goto bC
	}
	fx = kk
	fy = ih
bD:
	py = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < py {
		e = fx
		d = fy
		goto H
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = pz
	if pz == 0 {
		pG = C
		pH = fx
		pI = fy
		goto bE
	}
	e = fx
	d = fy
H:
	pJ = m.G1
	JK = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[0])))
	kp = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[8])))
	JL = *(*int32)(unsafe.Add(a, uint32(kp)+12))
	fA = m.Env.X_PyDict_GetItem_KnownHash(m, JK, kp, JL)
	a = m.M
	if fA == 0 {
		goto fO
	}
	pK = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < pK {
		cX = fA
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(fA))) = pK + 1
	cX = fA
bF:
	pN = m.Env.PyObject_IsInstance(m, e, cX)
	a = m.M
	pO = m.G5
	if pN != -1 {
		goto fP
	}
	ku = cX
	kv = pO
	kw = pO
	kx = 530
	ky = 0
bG:
	Gn = ku
	Go = d
	Gp = kv
	Gq = kw
	Gr = kx
	Gs = ky
	Gt = e
	Gu = c
	goto a3
fH:
	o2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < o2 {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = o2 + 1
fQ:
	o3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < o3 {
		c = i
		goto an
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = o4
	if o4 != 0 {
		c = i
		goto an
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	c = i
	goto an
fI:
	o7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if o7 == 0 {
		goto fR
	}
	Jl = m.G8
	Jm = *(*int32)(unsafe.Add(a, uint32(Jl)))
	Jn = m.G5
	Jo = m.Env.PyErr_GivenExceptionMatches(m, o7, Jm)
	a = m.M
	if Jo == 0 {
		HI = Jn
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fR:
	Jp = m.G5
	o8 = Fn4614(m, kg)
	a = m.M
	if o8 == 0 {
		HI = Jp
		goto aW
	}
	bg = o8
	goto bz
fJ:
	kh = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	ki = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	o9 = *(*int32)(unsafe.Add(a, uint32(ki)))
	if 1073741823 < o9 {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(ki))) = o9 + 1
fS:
	pa = *(*int32)(unsafe.Add(a, uint32(kh)))
	if 1073741823 < pa {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(kh))) = pa + 1
fT:
	pb = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < pb {
		goto bH
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = pc
	if pc != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bH:
	pd = b + 48
	fv = kh
	pe = 2
	eF = ki
	goto fK
bE:
	m.Env.X_Py_Dealloc(m, pG)
	a = m.M
	e = pH
	d = pI
	goto H
fM:
	JG = m.G5
	Q = m.Env.PyObject_GetIter(m, C)
	a = m.M
	if Q != 0 {
		goto fU
	}
	jz = 0
	gK = JG
	jA = 528
	goto F
bC:
	*(*int32)(unsafe.Add(a, uint32(kn))) = pw + 1
	fx = kn
	fy = px
	goto bD
fV:
	ii = *(*int32)(unsafe.Add(a, uint32(C)+16))
	pu = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < pu {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(ii))) = pu + 1
fW:
	km = *(*int32)(unsafe.Add(a, uint32(C)+20))
	pv = *(*int32)(unsafe.Add(a, uint32(km)))
	if 1073741824 <= pv {
		fx = km
		fy = ii
		goto bD
	}
	pw = pv
	kn = km
	px = ii
	goto bC
bB:
	if fw < 3 {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	Jw = m.G1
	Jx = m.G39
	Jy = *(*int32)(unsafe.Add(a, uint32(Jx)))
	Jz = m.Env.PyErr_Format(m, Jy, Jw+98481, b)
	a = m.M
	JA = m.G5
	jz = 0
	gK = JA
	jA = 528
	goto F
fL:
	pq = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if pq == 2 {
		goto fV
	}
	fw = pq
	goto bB
fX:
	kl = 0
	pr = 528
	JB = m.G5
	if fw < kl {
		jz = kl
		gK = JB
		jA = pr
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fw
	ps = m.G1
	if fw == 1 {
		goto fY
	}
	pt = 26280
fZ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ps + pt
	JC = m.G39
	JD = *(*int32)(unsafe.Add(a, uint32(JC)))
	JE = m.Env.PyErr_Format(m, JD, ps+49410, b+16)
	a = m.M
	JF = m.G5
	jz = kl
	gK = JF
	jA = pr
	goto F
fY:
	pt = 99017
	goto fZ
fU:
	pA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < pA {
		goto bI
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = pB
	if pB != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bI:
	JH = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ko = *(*int32)(unsafe.Add(a, uint32(JH)+112))
	cW = m.T0[ko].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	if cW == 0 {
		FY = 0
		goto a6
	}
	fz = m.T0[ko].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	if fz == 0 {
		FY = 1
		goto a6
	}
	pC = 0
	JI = m.T0[ko].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	JJ = Fn4881(m, JI, 2)
	a = m.M
	pD = m.G5
	if !(pC <= JJ) {
		an = 0
		aF = i
		aG = an
		aH = Q
		aI = cW
		aJ = pD
		aK = pD
		aL = fz
		aM = an
		aN = an
		aO = pC
		aP = 528
		aQ = an
		aR = an
		aS = an
		aT = an
		aU = an
		aV = an
		aW = an
		aX = c
		goto g
	}
	pE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < pE {
		e = fz
		d = cW
		goto H
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = pF
	if pF != 0 {
		e = fz
		d = cW
		goto H
	}
	pG = Q
	pH = fz
	pI = cW
	goto bE
fO:
	pL = m.Env.PyErr_Occurred(m)
	a = m.M
	if pL == 0 {
		goto f0
	}
	JM = m.G8
	JN = *(*int32)(unsafe.Add(a, uint32(JM)))
	JO = m.G5
	JP = m.Env.PyErr_GivenExceptionMatches(m, pL, JN)
	a = m.M
	if JP == 0 {
		FT = JO
		goto a9
	}
	m.Env.PyErr_Clear(m)
	a = m.M
f0:
	JQ = m.G5
	pM = Fn4614(m, kp)
	a = m.M
	if pM == 0 {
		FT = JQ
		goto a9
	}
	cX = pM
	goto bF
ap:
	jb = i
	jc = mX
	jd = d
	je = mY
	jf = mZ
	jg = p
	jh = m0
	ji = m1
	jj = m2
	jk = m3
	jl = m4
	jm = m5
	jn = m6
	jo = m7
	jp = r
	jq = s
	jr = e
	js = c
	goto am
d:
	VQ = m.G1
	VR = *(*int32)(unsafe.Add(a, uint32(VQ)+uint32(_consts[9])))
	cd = Fn4602(m, VR)
	a = m.M
	if cd != 0 {
		goto f1
	}
	aZ = i
	a0 = d
	a1 = af
	a2 = p
	a3 = 674
	a4 = T
	a5 = ag
	a6 = ah
	a7 = ai
	a8 = aj
	a9 = r
	ba = s
	bb = e
	bc = c
	goto c
bJ:
	GF = DJ
	GG = d
	GH = g
	GI = p
	GJ = DK
	GK = DL
	GL = DM
	GM = r
	GN = s
	GO = e
	GP = c
	goto a1
I:
	DJ = i7
	DK = i8
	DL = i9
	DM = 0
	goto bJ
aq:
	mU = 0
	el = i
	em = b
	en = d
	eo = t
	ep = g
	eq = p
	er = mQ
	es = mU
	et = mR
	eu = mS
	ev = mU
	ew = mT
	ex = mU
	ey = r
	ez = s
	eA = e
	eB = c
	goto s
bK:
	mQ = DI
	mR = ac
	mS = 624
	mT = xy
	goto aq
bL:
	aZ = i
	a0 = d
	a1 = g
	a2 = p
	a3 = DD
	a4 = DE
	a5 = DF
	a6 = DG
	a7 = DH
	a8 = 0
	a9 = r
	ba = s
	bb = e
	bc = c
	goto c
j:
	DC = 0
	DD = dw
	DE = dx
	DF = DC
	DG = DC
	DH = dy
	goto bL
bM:
	dv = 0
	aF = i
	aG = d
	aH = dv
	aI = Dy
	aJ = g
	aK = p
	aL = dv
	aM = Dz
	aN = dv
	aO = dv
	aP = DA
	aQ = DB
	aR = dv
	aS = dv
	aT = dv
	aU = r
	aV = s
	aW = e
	aX = c
	goto g
a:
	aZ = i
	a0 = d
	a1 = v
	a2 = p
	a3 = w
	a4 = x
	a5 = y
	a6 = z
	a7 = A
	a8 = c
	a9 = r
	ba = s
	bb = e
	bc = c
	goto c
e:
	Dx = 0
	v = g
	w = bG
	x = bH
	y = Dx
	z = Dx
	A = bI
	goto a
bN:
	bG = 632
	bH = Dw
	bI = 0
	goto e
bO:
	GQ = Dt
	GR = d
	GS = g
	GT = p
	GU = Du
	GV = Dv
	GW = 0
	GX = c
	GY = r
	GZ = s
	G2 = e
	G3 = c
	goto a0
bP:
	bG = Dr
	bH = Ds
	bI = 0
	goto e
bQ:
	bG = 634
	bH = Dp
	bI = Dq
	goto e
ar:
	aF = i
	aG = d
	aH = mF
	aI = mG
	aJ = mH
	aK = p
	aL = mI
	aM = mJ
	aN = mK
	aO = mL
	aP = mM
	aQ = mN
	aR = mO
	aS = mP
	aT = c
	aU = r
	aV = s
	aW = e
	aX = c
	goto g
bR:
	gv = 0
	mF = gv
	mG = Dl
	mH = g
	mI = gv
	mJ = Dm
	mK = gv
	mL = gv
	mM = Dn
	mN = Do
	mO = gv
	mP = h
	goto ar
bS:
	bG = 644
	bH = Dk
	bI = h
	goto e
as:
	cf = i
	cg = ms
	ch = mt
	ci = b
	cj = mu
	ck = d
	cl = mv
	cm = t
	cn = mw
	co = mx
	cp = p
	cq = my
	cr = mz
	cs = mA
	ct = mB
	cu = mC
	cv = mD
	cw = mE
	cx = c
	cy = r
	cz = s
	cA = e
	cB = c
	goto n
bT:
	fe = 0
	ms = fe
	mt = fe
	mu = fe
	mv = Df
	mw = fe
	mx = g
	my = Dg
	mz = fe
	mA = Dh
	mB = Di
	mC = Dj
	mD = fe
	mE = h
	goto as
J:
	el = i
	em = b
	en = d
	eo = t
	ep = i1
	eq = p
	er = i2
	es = i3
	et = i4
	eu = i5
	ev = i6
	ew = h
	ex = c
	ey = r
	ez = s
	eA = e
	eB = c
	goto s
bU:
	i1 = Da
	i2 = Db
	i3 = 0
	i4 = Dc
	i5 = Dd
	i6 = De
	goto J
h:
	TO = m.G1
	AS = *(*int32)(unsafe.Add(a, uint32(TO)+uint32(_consts[10])))
	TP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	AT = *(*int32)(unsafe.Add(a, uint32(TP)+72))
	if AT == 0 {
		goto f2
	}
	TQ = m.T0[AT].(func(*base.Module, int32, int32) int32)(m, f, AS)
	a = m.M
	ae = TQ
f3:
	TS = m.G5
	if ae == 0 {
		C9 = TS
		goto bV
	}
	TT = m.G33
	if ae == TT {
		goto bW
	}
	TU = m.G34
	if ae == TU {
		goto bW
	}
	TV = m.G5
	if ae != TV {
		goto f4
	}
bW:
	TW = m.G33
	AV = base.B2i32(ae == TW)
f5:
	AW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < AW {
		goto bX
	}
	AX = AW + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = AX
	if AX != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bX:
	if AV != 0 {
		goto bY
	}
	TY = m.G1
	TZ = *(*int32)(unsafe.Add(a, uint32(TY)+uint32(_consts[11])))
	AY = m.G5
	ax = Fn4905(m, f, TZ, AY)
	a = m.M
	if ax == 0 {
		C9 = AY
		goto bV
	}
	T1 = m.G33
	if ax == T1 {
		goto bZ
	}
	T2 = m.G34
	if ax == T2 {
		goto bZ
	}
	T3 = m.G5
	if ax != T3 {
		goto f6
	}
bZ:
	T4 = m.G33
	A0 = base.B2i32(ax == T4)
f7:
	A1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < A1 {
		goto b0
	}
	A2 = A1 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = A2
	if A2 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
b0:
	if A0 == 0 {
		goto bY
	}
	T6 = m.G1
	A3 = *(*int32)(unsafe.Add(a, uint32(T6)+uint32(_consts[12])))
	T7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A4 = *(*int32)(unsafe.Add(a, uint32(T7)+72))
	if A4 == 0 {
		goto f8
	}
	T8 = m.T0[A4].(func(*base.Module, int32, int32) int32)(m, l0, A3)
	a = m.M
	dp = T8
f9:
	Ua = m.G5
	if dp != 0 {
		goto ga
	}
	v = f
	w = 652
	x = Ua
	y = 0
	z = j
	A = h
	goto a
K:
	dn = iU
	bC = 0
gb:
	if gl != 0 {
		goto gc
	}
	Tv = *(*int32)(unsafe.Add(a, uint32(E)+4))
	Tw = m.G22
	Aq = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if Tv != Tw {
		goto gd
	}
	if Aq <= dn {
		goto L
	}
	Tx = *(*int32)(unsafe.Add(a, uint32(E)+12))
	lX = *(*int32)(unsafe.Add(a, uint32(Tx+dn<<2)))
	Ar = *(*int32)(unsafe.Add(a, uint32(lX)))
	if Ar < 1073741824 {
		At = Ar
		lZ = lX
		goto b1
	}
	l4 = lX
b2:
	Ay = dn + 1
	aw = l4
ge:
	if bC == 0 {
		goto at
	}
	Az = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < Az {
		goto at
	}
	AA = Az + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = AA
	if AA != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
at:
	AB = m.Env.PySequence_Contains(m, l3, aw)
	a = m.M
	TC = m.G5
	if 0 <= AB {
		goto gf
	}
	l7 = TC
	l8 = 645
b3:
	i1 = g
	i2 = l7
	i3 = 0
	i4 = E
	i5 = l8
	i6 = aw
	goto J
b4:
	if 1073741823 < lW {
		iU = iR
		E = iS
		gl = iT
		goto K
	}
	Ap = lW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = Ap
	if Ap != 0 {
		iU = iR
		E = iS
		gl = iT
		goto K
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	iU = iR
	E = iS
	gl = iT
	goto K
gg:
	Ts = *(*int32)(unsafe.Add(a, uint32(iM)+4))
	Ao = *(*int32)(unsafe.Add(a, uint32(Ts)+112))
	Tt = m.G5
	if Ao != 0 {
		goto gh
	}
	Df = S
	Dg = Tt
	Dh = iM
	Di = An
	Dj = Am
	goto bT
M:
	Df = iN
	Dg = iO
	Dh = 0
	Di = iP
	Dj = iQ
	goto bT
b5:
	z1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < z1 {
		goto b6
	}
	z2 = z1 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = z2
	if z2 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
b6:
	if z0 != 0 {
		goto gi
	}
	f = g
	j = 0
	goto h
b7:
	gi = 0
	g6 = i
	g7 = gi
	g8 = gi
	g9 = b
	ha = gi
	hb = d
	hc = zO
	hd = t
	he = zP
	hf = zQ
	hg = zR
	hh = zS
	hi = zT
	hj = gi
	hk = zU
	hl = gi
	hm = zV
	hn = zW
	ho = zX
	hp = zY
	hq = zZ
	hr = e
	hs = c
	goto D
x:
	SB = m.G1
	zs = *(*int32)(unsafe.Add(a, uint32(SB)+uint32(_consts[13])))
	SC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	zt = *(*int32)(unsafe.Add(a, uint32(SC)+72))
	if zt == 0 {
		goto gj
	}
	SD = m.T0[zt].(func(*base.Module, int32, int32) int32)(m, g, zs)
	a = m.M
	h = SD
gk:
	SF = m.G5
	if h != 0 {
		goto gl
	}
	lR = 0
	v = g
	w = 638
	x = SF
	y = lR
	z = lR
	A = lR
	goto a
gm:
	zq = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < zq {
		goto x
	}
	zr = zq + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = zr
	if zr != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
	goto x
b8:
	e5 = 0
	mF = e5
	mG = zm
	mH = g
	mI = e5
	mJ = zn
	mK = e5
	mL = e5
	mM = zo
	mN = zp
	mO = e5
	mP = e5
	goto ar
b9:
	y3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < y3 {
		goto ca
	}
	y4 = y3 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = y4
	if y4 != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ca:
	if y2 == 0 {
		goto x
	}
	Sl = m.G1
	Sm = *(*int32)(unsafe.Add(a, uint32(Sl)+uint32(_consts[14])))
	Sn = m.G5
	y5 = 635
	bA = Fn4602(m, Sm)
	a = m.M
	if bA == 0 {
		bG = y5
		bH = Sn
		bI = lM
		goto e
	}
	So = m.G1
	y6 = *(*int32)(unsafe.Add(a, uint32(So)+uint32(_consts[15])))
	Sp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	y7 = *(*int32)(unsafe.Add(a, uint32(Sp)+72))
	if y7 == 0 {
		goto gn
	}
	Sq = m.T0[y7].(func(*base.Module, int32, int32) int32)(m, g, y6)
	a = m.M
	e4 = Sq
gp:
	Ss = m.G5
	if e4 != 0 {
		goto gq
	}
	bB = 0
	ms = bB
	mt = bB
	mu = bB
	mv = bA
	mw = bB
	mx = g
	my = Ss
	mz = bB
	mA = bB
	mB = 636
	mC = bB
	mD = bB
	mE = bB
	goto as
cb:
	lN = 0
	nj = d
	nk = yT
	nl = yU
	nm = yV
	nn = yW
	no = yX
	np = lN
	nq = yY
	nr = lN
	ns = lN
	nt = yZ
	nu = y0
	nv = y1
	nw = e
	goto ah
N:
	Qr = m.G5
	xm = *(*int32)(unsafe.Add(a, uint32(Qr)))
	if 1073741823 < xm {
		goto gr
	}
	Qs = m.G5
	*(*int32)(unsafe.Add(a, uint32(Qs))) = xm + 1
gr:
	lz = m.G5
	if g != lz {
		goto gs
	}
	iH = 0
	af = lz
	T = lz
	ag = iH
	ah = iH
	ai = iH
	aj = iH
	goto d
au:
	g = F
	p = lx
	r = ly
	s = 0
	goto N
cc:
	xl = 0
	Fy = xk
	Fz = 587
	FA = xl
	FB = xl
	FC = ts
	goto bi
cd:
	xj = 0
	FU = xi
	FV = 591
	FW = xj
	FX = xj
	goto a8
ce:
	el = i
	em = b
	en = d
	eo = t
	ep = lw
	eq = lw
	er = w9
	es = xa
	et = xb
	eu = xc
	ev = xd
	ew = xe
	ex = xf
	ey = xg
	ez = xh
	eA = e
	eB = c
	goto s
cf:
	f9 = 0
	lw = w5
	w9 = f9
	xa = f9
	xb = w6
	xc = w7
	xd = w8
	xe = f9
	xf = f9
	xg = f9
	xh = B
	goto ce
cg:
	df = 0
	jb = i
	jc = w1
	jd = d
	je = w2
	jf = lv
	jg = lv
	jh = df
	ji = df
	jj = w3
	jk = w4
	jl = df
	jm = df
	jn = df
	jo = df
	jp = df
	jq = B
	jr = e
	js = c
	goto am
ch:
	lu = 0
	hL = i
	hM = d
	fp = wW
	hN = wX
	hO = lu
	hP = wY
	hQ = wZ
	hR = w0
	hS = lu
	hT = lu
	hU = B
	hV = e
	hW = c
	goto A
k:
	wV = 0
	wW = dc
	wX = dd
	wY = wV
	wZ = de
	w0 = wV
	goto ch
ci:
	e2 = 0
	zO = wS
	zP = e2
	zQ = lt
	zR = lt
	zS = e2
	zT = e2
	zU = wT
	zV = e2
	zW = e2
	zX = e2
	zY = wU
	zZ = B
	goto b7
cj:
	wR = 0
	wW = wP
	wX = wQ
	wY = wR
	wZ = wR
	w0 = ut
	goto ch
y:
	bv = 0
	wO = m.G5
	dY = i
	dZ = d
	d0 = bv
	d1 = f6
	d2 = wO
	d3 = wO
	d4 = bv
	d5 = bv
	d6 = bv
	d7 = f7
	d8 = f8
	d9 = bv
	ea = bv
	eb = bv
	ec = bv
	ed = bv
	ee = B
	ef = e
	eg = c
	goto o
ck:
	Gv = G
	Gw = d
	Gx = ls
	Gy = ls
	Gz = wN
	GA = 0
	GB = B
	GC = e
	GD = c
	goto a2
f:
	PT = m.G1
	PU = *(*int32)(unsafe.Add(a, uint32(PT)+uint32(_consts[16])))
	PV = m.G5
	bX = Fn4602(m, PU)
	a = m.M
	if bX == 0 {
		wJ = PV
		goto cl
	}
	PW = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	PX = m.G32
	if PW == PX {
		goto gt
	}
	f3 = bX
	v5 = -2147483647
	v6 = b + 52
	lp = 0
gu:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lp
	e0 = Fn4603(m, f3, v6, v5, 0)
	a = m.M
	Fn4564(m, lp)
	a = m.M
	v7 = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < v7 {
		goto cm
	}
	v8 = v7 + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = v8
	if v8 != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
cm:
	PY = m.G5
	if e0 == 0 {
		wJ = PY
		goto cl
	}
	PZ = m.G1
	P0 = *(*int32)(unsafe.Add(a, uint32(PZ)+uint32(_consts[17])))
	P1 = m.G5
	f4 = Fn4602(m, P0)
	a = m.M
	if f4 != 0 {
		goto gv
	}
	R = 0
	cf = i
	cg = R
	ch = R
	ci = b
	cj = R
	ck = d
	cl = e0
	cm = t
	cn = R
	co = u
	cp = P1
	cq = R
	cr = R
	cs = R
	ct = 605
	cu = R
	cv = R
	cw = R
	cx = R
	cy = R
	cz = B
	cA = e
	cB = c
	goto n
O:
	PS = m.G5
	m.Env.X_Py_Dealloc(m, PS)
	a = m.M
	u = iD
	goto f
cn:
	vp = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < vp {
		goto co
	}
	vq = vp + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = vq
	if vq != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
co:
	Pu = m.G1
	Pv = *(*int32)(unsafe.Add(a, uint32(Pu)+uint32(_consts[18])))
	G = Fn4602(m, Pv)
	a = m.M
	if vo != 0 {
		goto gw
	}
	Pw = m.G5
	if G != 0 {
		goto gx
	}
	dc = Pw
	dd = 602
	de = 0
	goto k
cp:
	cf = i
	cg = u9
	ch = va
	ci = b
	cj = vb
	ck = d
	cl = vc
	cm = t
	cn = vd
	co = li
	cp = li
	cq = ve
	cr = vf
	cs = vg
	ct = vh
	cu = vi
	cv = vj
	cw = vk
	cx = vl
	cy = vm
	cz = vn
	cA = e
	cB = c
	goto n
l:
	rB = m.G1
	LS = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[0])))
	kG = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[18])))
	LT = *(*int32)(unsafe.Add(a, uint32(kG)+12))
	fG = m.Env.X_PyDict_GetItem_KnownHash(m, LS, kG, LT)
	a = m.M
	if fG == 0 {
		goto gy
	}
	rC = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < rC {
		bm = fG
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(fG))) = rC + 1
	bm = fG
cq:
	LX = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(LX)+uint32(_consts[19])))
	LY = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	rG = *(*int32)(unsafe.Add(a, uint32(LY)+72))
	if rG == 0 {
		goto gz
	}
	LZ = m.T0[rG].(func(*base.Module, int32, int32) int32)(m, bm, rF)
	a = m.M
	c2 = LZ
gA:
	if c2 != 0 {
		goto gB
	}
	gz = bm
	gA = q
	gB = o
	gC = 0
	gD = 548
	goto v
cr:
	m.Env.X_Py_Dealloc(m, ry)
	a = m.M
	q = rz
	o = rA
	goto l
gC:
	LF = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(LF)+uint32(_consts[18])))
	LG = *(*int32)(unsafe.Add(a, uint32(kF)+12))
	fF = m.Env.X_PyDict_GetItem_KnownHash(m, pR, kF, LG)
	a = m.M
	if fF == 0 {
		goto gD
	}
	ri = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < ri {
		bl = fF
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(fF))) = ri + 1
	bl = fF
cs:
	LM = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(LM)+uint32(_consts[19])))
	LN = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	rm = *(*int32)(unsafe.Add(a, uint32(LN)+72))
	if rm == 0 {
		goto gE
	}
	LO = m.T0[rm].(func(*base.Module, int32, int32) int32)(m, bl, rl)
	a = m.M
	c1 = LO
gF:
	LQ = m.G5
	if c1 != 0 {
		goto gG
	}
	K = 0
	u9 = K
	va = K
	vb = K
	vc = bl
	vd = K
	li = LQ
	ve = K
	vf = K
	vg = K
	vh = 545
	vi = K
	vj = K
	vk = K
	vl = K
	vm = K
	vn = K
	goto cp
av:
	qS = m.G1
	K4 = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[0])))
	kD = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[4])))
	K5 = *(*int32)(unsafe.Add(a, uint32(kD)+12))
	fE = m.Env.X_PyDict_GetItem_KnownHash(m, K4, kD, K5)
	a = m.M
	if fE == 0 {
		goto gH
	}
	qT = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < qT {
		bj = fE
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = qT + 1
	bj = fE
ct:
	Lb = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(Lb)+uint32(_consts[5])))
	Lc = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	qX = *(*int32)(unsafe.Add(a, uint32(Lc)+72))
	if qX == 0 {
		goto gI
	}
	Ld = m.T0[qX].(func(*base.Module, int32, int32) int32)(m, bj, qW)
	a = m.M
	bk = Ld
gJ:
	Lf = m.G5
	if bk != 0 {
		goto gK
	}
	fj = bj
	fk = l
	fl = Lf
	fm = 0
	fn = 540
	goto p
gL:
	qA = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < qA {
		goto cu
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = qB
	if qB != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
cu:
	kz = *(*int32)(unsafe.Add(a, uint32(I)+4))
	Kz = m.G15
	if kz != Kz {
		goto gM
	}
	qC = *(*int32)(unsafe.Add(a, uint32(I)))
	if qC <= 1073741823 {
		goto gN
	}
	X = I
aw:
	KN = m.G1
	im = m.Env.PyObject_Repr(m, l0)
	a = m.M
	KO = *(*int32)(unsafe.Add(a, uint32(KN)+uint32(_consts[20])))
	KP = m.G5
	if im == 0 {
		FK = KP
		goto bd
	}
	KQ = *(*int32)(unsafe.Add(a, uint32(im)+4))
	KR = m.G15
	if KQ == KR {
		bN = im
		goto gO
	}
	KS = m.G5
	qF = Fn4926(m, im, KO)
	a = m.M
	if qF == 0 {
		FK = KS
		goto bd
	}
	bN = qF
gO:
	kB = m.G1
	KT = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = KT
	KU = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = KU
	KV = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = KV
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bN
	qG = *(*int32)(unsafe.Add(a, uint32(bN)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	qH = *(*int32)(unsafe.Add(a, uint32(X)+16))
	KW = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	KX = *(*int32)(unsafe.Add(a, uint32(X)+8))
	KY = m.G5
	qI = 25
	qJ = 31
	qK = 2
	qL = 7
	fC = Fn4927(m, b+48, 5, KX+KW+91, qG<<(uint(qI)%32)>>(uint(qJ)%32)+int32(uint32(qG)>>(uint(qK)%32))&qL|(qH<<(uint(qI)%32)>>(uint(qJ)%32)+int32(uint32(qH)>>(uint(qK)%32))&qL))
	a = m.M
	if fC == 0 {
		na = X
		nb = bN
		nc = KY
		nd = qz
		ne = kt
		goto aj
	}
	qM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < qM {
		goto cv
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = qN
	if qN != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
cv:
	qO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < qO {
		goto cw
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = qP
	if qP != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
cw:
	fD = 0
	KZ = m.G42
	K0 = *(*int32)(unsafe.Add(a, uint32(KZ)))
	Fn4641(m, K0, fC, fD, fD)
	a = m.M
	qQ = *(*int32)(unsafe.Add(a, uint32(fC)))
	K1 = m.G5
	kC = 536
	if 1073741823 < qQ {
		L = l
		N = K1
		O = kC
		P = fD
		goto b
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = qR
	K2 = m.G5
	if qR != 0 {
		L = l
		N = K2
		O = kC
		P = fD
		goto b
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
	K3 = m.G5
	L = l
	N = K3
	O = kC
	P = fD
	goto b
fP:
	pP = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < pP {
		goto cx
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = pQ
	if pQ != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
cx:
	JR = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(JR)+uint32(_consts[0])))
	if pN == 0 {
		goto gC
	}
	JS = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(JS)+uint32(_consts[24])))
	JT = *(*int32)(unsafe.Add(a, uint32(kq)+12))
	fB = m.Env.X_PyDict_GetItem_KnownHash(m, pR, kq, JT)
	a = m.M
	if fB == 0 {
		goto gP
	}
	pS = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < pS {
		bh = fB
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = pS + 1
	bh = fB
cy:
	JZ = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	J0 = m.G32
	if JZ == J0 {
		goto gQ
	}
	eG = bh
	pZ = -2147483648
	p0 = b + 52
	cY = 0
gR:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cY
	J1 = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(J1)+uint32(_consts[25])))
	if cZ == 0 {
		p9 = eG
		qa = cY
		goto gS
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < p1 {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = p1 + 1
gT:
	l = m.Env.PyObject_Vectorcall(m, eG, p0, pZ, cZ)
	a = m.M
	if cY == 0 {
		goto ax
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < p2 {
		goto ax
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = p3
	if p3 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
ax:
	p4 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < p4 {
		goto cz
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = p5
	if p5 != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
cz:
	p6 = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < p6 {
		goto cA
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = p7
	if p7 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
cA:
	if l != 0 {
		goto gU
	}
	p8 = 0
	p9 = p8
	qa = p8
gS:
	ij = 0
	qb = m.G5
	yT = p9
	yU = qb
	yV = qb
	yW = qa
	yX = ij
	yY = 532
	yZ = ij
	y0 = ij
	y1 = ij
	goto cb
gP:
	pT = m.Env.PyErr_Occurred(m)
	a = m.M
	if pT == 0 {
		goto gV
	}
	JU = m.G8
	JV = *(*int32)(unsafe.Add(a, uint32(JU)))
	JW = m.G5
	JX = m.Env.PyErr_GivenExceptionMatches(m, pT, JV)
	a = m.M
	if JX == 0 {
		FS = JW
		goto ba
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gV:
	JY = m.G5
	pU = Fn4614(m, kq)
	a = m.M
	if pU == 0 {
		FS = JY
		goto ba
	}
	bh = pU
	goto cy
gQ:
	kr = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	ks = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	pV = *(*int32)(unsafe.Add(a, uint32(ks)))
	if 1073741823 < pV {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(ks))) = pV + 1
gW:
	pW = *(*int32)(unsafe.Add(a, uint32(kr)))
	if 1073741823 < pW {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(kr))) = pW + 1
gX:
	pX = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < pX {
		goto cB
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = pY
	if pY != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
cB:
	eG = kr
	pZ = 1
	p0 = b + 48
	cY = ks
	goto gR
gU:
	J2 = m.G5
	qc = *(*int32)(unsafe.Add(a, uint32(J2)))
	if 1073741823 < qc {
		goto cC
	}
	J3 = m.G5
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(J3))) = qd
	if qd != 0 {
		goto cC
	}
	J4 = m.G5
	m.Env.X_Py_Dealloc(m, J4)
	a = m.M
cC:
	J5 = m.G1
	J6 = *(*int32)(unsafe.Add(a, uint32(J5)+uint32(_consts[26])))
	if J6 == 0 {
		goto av
	}
	J7 = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(J7)+uint32(_consts[27])))
	J8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	qf = *(*int32)(unsafe.Add(a, uint32(J8)+72))
	if qf == 0 {
		goto gY
	}
	J9 = m.T0[qf].(func(*base.Module, int32, int32) int32)(m, l, qe)
	a = m.M
	bL = J9
gZ:
	Kb = m.G5
	if bL == 0 {
		FL = Kb
		goto bc
	}
	Kc = m.G1
	Kd = *(*int32)(unsafe.Add(a, uint32(Kc)+uint32(_consts[28])))
	qg = 536
	Ke = m.G5
	eH = Fn4602(m, Kd)
	a = m.M
	if eH != 0 {
		goto g0
	}
	ku = bL
	kv = l
	kw = Ke
	kx = qg
	ky = 0
	goto bG
gY:
	Ka = m.Env.PyObject_GetAttr(m, l, qe)
	a = m.M
	bL = Ka
	goto gZ
g0:
	qh = 0
	qi = Fn4888(m, bL, eH)
	a = m.M
	Kf = m.G5
	if qi < qh {
		na = bL
		nb = eH
		nc = Kf
		nd = qg
		ne = qh
		goto aj
	}
	qj = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < qj {
		goto cD
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = qk
	if qk != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
cD:
	ql = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < ql {
		goto cE
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = qm
	if qm != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
cE:
	if qi != 0 {
		goto av
	}
	Kg = m.G1
	qn = *(*int32)(unsafe.Add(a, uint32(Kg)+uint32(_consts[27])))
	Kh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	qo = *(*int32)(unsafe.Add(a, uint32(Kh)+72))
	if qo == 0 {
		goto g1
	}
	Ki = m.T0[qo].(func(*base.Module, int32, int32) int32)(m, l, qn)
	a = m.M
	bM = Ki
g2:
	Kk = m.G5
	if bM == 0 {
		FL = Kk
		goto bc
	}
	Kl = m.G1
	Km = *(*int32)(unsafe.Add(a, uint32(Kl)+uint32(_consts[29])))
	Kn = m.G5
	eI = Fn4602(m, Km)
	a = m.M
	if eI != 0 {
		goto g3
	}
	gz = bM
	gA = l
	gB = Kn
	gC = 0
	gD = 536
	goto v
g1:
	Kj = m.Env.PyObject_GetAttr(m, l, qn)
	a = m.M
	bM = Kj
	goto g2
g3:
	qp = 0
	qq = Fn4888(m, bM, eI)
	a = m.M
	Ko = m.G5
	if !(qp <= qq) {
		na = eI
		nb = bM
		nc = Ko
		nd = 536
		ne = qp
		goto aj
	}
	qr = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < qr {
		goto cF
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = qs
	if qs != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
cF:
	qt = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < qt {
		goto cG
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = qu
	if qu != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
cG:
	if qq != 0 {
		goto av
	}
	Kp = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(Kp)+uint32(_consts[30])))
	Kq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	qw = *(*int32)(unsafe.Add(a, uint32(Kq)+72))
	if qw == 0 {
		goto g4
	}
	Kr = m.T0[qw].(func(*base.Module, int32, int32) int32)(m, l, qv)
	a = m.M
	bi = Kr
g5:
	Kt = m.G5
	if bi != 0 {
		goto g6
	}
	L = l
	N = Kt
	O = 537
	P = 0
	goto b
g4:
	Ks = m.Env.PyObject_GetAttr(m, l, qv)
	a = m.M
	bi = Ks
	goto g5
g6:
	Ku = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(Ku)+uint32(_consts[31])))
	Kv = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	qy = *(*int32)(unsafe.Add(a, uint32(Kv)+72))
	if qy == 0 {
		goto g7
	}
	Kw = m.T0[qy].(func(*base.Module, int32, int32) int32)(m, bi, qx)
	a = m.M
	I = Kw
g8:
	qz = 537
	kt = 0
	Ky = m.G5
	if I != 0 {
		goto gL
	}
	ku = bi
	kv = l
	kw = Ky
	kx = qz
	ky = kt
	goto bG
g7:
	Kx = m.Env.PyObject_GetAttr(m, bi, qx)
	a = m.M
	I = Kx
	goto g8
cH:
	if 1073741823 < kA {
		X = il
		goto aw
	}
	qE = kA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = qE
	if qE != 0 {
		X = il
		goto aw
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	X = il
	goto aw
gM:
	KA = m.G11
	if kz != KA {
		goto g9
	}
	KB = m.G11
	KC = *(*int32)(unsafe.Add(a, uint32(KB)+44))
	KD = m.T0[KC].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	ik = KD
cI:
	KL = m.G5
	if ik != 0 {
		goto ha
	}
	gz = I
	gA = l
	gB = KL
	gC = 0
	gD = 537
	goto v
gN:
	qD = qC + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = qD
	il = I
	kA = qD
	goto cH
g9:
	KE = m.G12
	if kz == KE {
		KF = m.G12
		KG = *(*int32)(unsafe.Add(a, uint32(KF)+44))
		KH = m.T0[KG].(func(*base.Module, int32) int32)(m, I)
		a = m.M
		ik = KH
		goto cI
	}
	KI = m.G1
	KJ = *(*int32)(unsafe.Add(a, uint32(KI)+uint32(_consts[20])))
	KK = m.Env.PyObject_Format(m, I, KJ)
	a = m.M
	ik = KK
	goto cI
ha:
	KM = *(*int32)(unsafe.Add(a, uint32(I)))
	il = ik
	kA = KM
	goto cH
gH:
	qU = m.Env.PyErr_Occurred(m)
	a = m.M
	if qU == 0 {
		goto hb
	}
	K6 = m.G8
	K7 = *(*int32)(unsafe.Add(a, uint32(K6)))
	K8 = m.G5
	K9 = m.Env.PyErr_GivenExceptionMatches(m, qU, K7)
	a = m.M
	if K9 == 0 {
		FJ = K8
		goto be
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hb:
	La = m.G5
	qV = Fn4614(m, kD)
	a = m.M
	if qV == 0 {
		FJ = La
		goto be
	}
	bj = qV
	goto ct
gI:
	Le = m.Env.PyObject_GetAttr(m, bj, qW)
	a = m.M
	bk = Le
	goto gJ
gK:
	qY = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < qY {
		goto cJ
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = qZ
	if qZ != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
cJ:
	Lg = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(Lg)+uint32(_consts[6])))
	Lh = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	q1 = *(*int32)(unsafe.Add(a, uint32(Lh)+72))
	if q1 == 0 {
		goto hc
	}
	Li = m.T0[q1].(func(*base.Module, int32, int32) int32)(m, bk, q0)
	a = m.M
	eJ = Li
hd:
	Lk = m.G5
	if eJ != 0 {
		goto he
	}
	gz = bk
	gA = l
	gB = Lk
	gC = 0
	gD = 540
	goto v
hc:
	Lj = m.Env.PyObject_GetAttr(m, bk, q0)
	a = m.M
	eJ = Lj
	goto hd
he:
	q2 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < q2 {
		goto cK
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = q3
	if q3 != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
cK:
	q4 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < q4 {
		goto cL
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = q5
	if q5 != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
cL:
	if l2 == eJ {
		goto hf
	}
	Ll = m.G1
	Lm = *(*int32)(unsafe.Add(a, uint32(Ll)+uint32(_consts[26])))
	if Lm == 0 {
		goto cM
	}
	if cV != 1 {
		goto cM
	}
	Ln = m.G1
	Lo = *(*int32)(unsafe.Add(a, uint32(Ln)+uint32(_consts[32])))
	kE = 0
	Lp = m.G42
	Lq = *(*int32)(unsafe.Add(a, uint32(Lp)))
	Fn4641(m, Lq, Lo, kE, kE)
	a = m.M
	Lr = m.G5
	L = l
	N = Lr
	O = 541
	P = kE
	goto b
hf:
	Lw = m.G1
	Lx = *(*int32)(unsafe.Add(a, uint32(Lw)+uint32(_consts[29])))
	Ly = m.G5
	c0 = Fn4602(m, Lx)
	a = m.M
	if c0 != 0 {
		goto hg
	}
	L = l
	N = Ly
	O = 544
	P = 0
	goto b
cM:
	Ls = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(Ls)+uint32(_consts[27])))
	Lt = *(*int32)(unsafe.Add(a, uint32(l)+4))
	q7 = *(*int32)(unsafe.Add(a, uint32(Lt)+76))
	if q7 == 0 {
		goto hh
	}
	Lu = m.T0[q7].(func(*base.Module, int32, int32, int32) int32)(m, l, q6, l2)
	a = m.M
	q8 = Lu
hi:
	q9 = 0
	ra = m.G5
	if q9 <= q8 {
		q = l
		o = ra
		goto l
	}
	L = l
	N = ra
	O = 542
	P = q9
	goto b
hh:
	Lv = m.Env.PyObject_SetAttr(m, l, q6, l2)
	a = m.M
	q8 = Lv
	goto hi
hg:
	Lz = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(Lz)+uint32(_consts[27])))
	LA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	rc = *(*int32)(unsafe.Add(a, uint32(LA)+76))
	if rc == 0 {
		goto hj
	}
	LB = m.T0[rc].(func(*base.Module, int32, int32, int32) int32)(m, l, rb, c0)
	a = m.M
	rd = LB
hk:
	re = 0
	LD = m.G5
	if re <= rd {
		goto hl
	}
	fj = c0
	fk = l
	fl = LD
	fm = re
	fn = 544
	goto p
hj:
	LC = m.Env.PyObject_SetAttr(m, l, rb, c0)
	a = m.M
	rd = LC
	goto hk
hl:
	rf = *(*int32)(unsafe.Add(a, uint32(c0)))
	LE = m.G5
	if 1073741823 < rf {
		q = l
		o = LE
		goto l
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = rg
	rh = m.G5
	if rg == 0 {
		ry = c0
		rz = l
		rA = rh
		goto cr
	}
	q = l
	o = rh
	goto l
gD:
	rj = m.Env.PyErr_Occurred(m)
	a = m.M
	if rj == 0 {
		goto hm
	}
	LH = m.G8
	LI = *(*int32)(unsafe.Add(a, uint32(LH)))
	LJ = m.G5
	LK = m.Env.PyErr_GivenExceptionMatches(m, rj, LI)
	a = m.M
	if LK == 0 {
		FI = LJ
		goto bf
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hm:
	LL = m.G5
	rk = Fn4614(m, kF)
	a = m.M
	if rk == 0 {
		FI = LL
		goto bf
	}
	bl = rk
	goto cs
gE:
	LP = m.Env.PyObject_GetAttr(m, bl, rl)
	a = m.M
	c1 = LP
	goto gF
gG:
	rn = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < rn {
		goto cN
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ro
	if ro != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
cN:
	rp = m.Env.PyObject_IsInstance(m, e, c1)
	a = m.M
	LR = m.G5
	if rp == -1 {
		rq = 0
		FE = c1
		m9 = LR
		FF = rq
		FG = 545
		FH = rq
		goto bg
	}
	rr = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < rr {
		goto cO
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = rs
	if rs != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
cO:
	rt = m.G5
	if rp == 0 {
		q = rt
		o = rt
		goto l
	}
	ru = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ru {
		goto hn
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ru + 1
hn:
	rv = m.G5
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	if 1073741823 < rw {
		q = rv
		o = e
		goto l
	}
	in = m.G5
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = rx
	if rx != 0 {
		q = in
		o = e
		goto l
	}
	ry = in
	rz = in
	rA = e
	goto cr
gy:
	rD = m.Env.PyErr_Occurred(m)
	a = m.M
	if rD == 0 {
		goto ho
	}
	LU = m.G8
	LV = *(*int32)(unsafe.Add(a, uint32(LU)))
	LW = m.Env.PyErr_GivenExceptionMatches(m, rD, LV)
	a = m.M
	if LW == 0 {
		goto bh
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ho:
	rE = Fn4614(m, kG)
	a = m.M
	if rE == 0 {
		goto bh
	}
	bm = rE
	goto cq
gz:
	L0 = m.Env.PyObject_GetAttr(m, bm, rF)
	a = m.M
	c2 = L0
	goto gA
gB:
	rH = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < rH {
		goto cP
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = rI
	if rI != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
cP:
	kH = 0
	rJ = m.Env.PyObject_IsInstance(m, l2, c2)
	a = m.M
	if rJ == -1 {
		fj = c2
		fk = q
		fl = o
		fm = kH
		fn = 548
		goto p
	}
	rK = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < rK {
		goto cQ
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = rL
	if rL != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
cQ:
	if rJ == 0 {
		goto hp
	}
	L2 = m.G1
	L5 = *(*int32)(unsafe.Add(a, uint32(L2)+uint32(_consts[26])))
	if L5 == 0 {
		goto cR
	}
	L8 = m.G5
	if o == L8 {
		goto hq
	}
	Ma = m.G1
	kI = 0
	rM = 551
	io = m.Env.PyObject_Repr(m, l0)
	a = m.M
	if io == kI {
		fg = o
		fh = rM
		fi = kI
		goto q
	}
	Mb = *(*int32)(unsafe.Add(a, uint32(Ma)+uint32(_consts[20])))
	Mc = *(*int32)(unsafe.Add(a, uint32(io)+4))
	Md = m.G15
	if Mc == Md {
		eK = io
		goto hr
	}
	rN = Fn4926(m, io, Mb)
	a = m.M
	if rN == 0 {
		fg = o
		fh = rM
		fi = kI
		goto q
	}
	eK = rN
hr:
	Me = m.G1
	Mf = *(*int32)(unsafe.Add(a, uint32(Me)+uint32(_consts[33])))
	fH = m.Env.PyUnicode_Concat(m, Mf, eK)
	a = m.M
	if fH != 0 {
		goto hs
	}
	fj = eK
	fk = q
	fl = o
	fm = 0
	fn = 550
	goto p
ay:
	MT = m.G5
	if bO == MT {
		goto cS
	}
	sr = m.G1
	MU = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[0])))
	kQ = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[34])))
	MV = *(*int32)(unsafe.Add(a, uint32(kQ)+12))
	fO = m.Env.X_PyDict_GetItem_KnownHash(m, MU, kQ, MV)
	a = m.M
	if fO == 0 {
		goto ht
	}
	ss = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < ss {
		bn = fO
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(fO))) = ss + 1
	bn = fO
cT:
	MZ = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	M0 = m.G32
	if MZ == M0 {
		goto hu
	}
	fP = bn
	sz = -2147483646
	eP = 0
	sA = b + 52
hv:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eP
	sB = 0
	kT = Fn4603(m, fP, sA, sz, sB)
	a = m.M
	if eP == sB {
		goto az
	}
	sC = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < sC {
		goto az
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = sD
	if sD != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
az:
	sE = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < sE {
		goto cU
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = sF
	if sF != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
cU:
	if kT == 0 {
		goto ak
	}
	sG = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < sG {
		goto cV
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = sH
	if sH != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
cV:
	M1 = m.G5
	if kT == M1 {
		goto cS
	}
	lx = kT
	ly = 0
	goto au
aA:
	bO = kP
	F = q
	goto ay
cW:
	kP = l2
	goto aA
hp:
	r1 = m.G1
	Mx = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[0])))
	kM = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[8])))
	My = *(*int32)(unsafe.Add(a, uint32(kM)+12))
	fL = m.Env.X_PyDict_GetItem_KnownHash(m, Mx, kM, My)
	a = m.M
	if fL == 0 {
		goto hw
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < r2 {
		c3 = fL
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = r2 + 1
	c3 = fL
cX:
	r5 = m.Env.PyObject_IsInstance(m, l2, c3)
	a = m.M
	if r5 != -1 {
		goto hx
	}
	fj = c3
	fk = q
	fl = o
	fm = kH
	fn = 559
	goto p
cR:
	rY = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < rY {
		goto hy
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = rY + 1
hy:
	rZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < rZ {
		goto cW
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = r0
	if r0 != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	kP = l2
	goto aA
hq:
	Mi = m.G5
	if q == Mi {
		goto cR
	}
	Mj = m.G1
	ip = m.Env.PyObject_Repr(m, l0)
	a = m.M
	Mk = *(*int32)(unsafe.Add(a, uint32(Mj)+uint32(_consts[20])))
	Ml = m.G5
	kK = 0
	rS = 555
	if ip == kK {
		fg = Ml
		fh = rS
		fi = kK
		goto q
	}
	Mm = *(*int32)(unsafe.Add(a, uint32(ip)+4))
	Mn = m.G15
	if Mm == Mn {
		eL = ip
		goto hz
	}
	Mo = m.G5
	rT = Fn4926(m, ip, Mk)
	a = m.M
	if rT == 0 {
		fg = Mo
		fh = rS
		fi = kK
		goto q
	}
	eL = rT
hz:
	Mp = m.G1
	Mq = *(*int32)(unsafe.Add(a, uint32(Mp)+uint32(_consts[35])))
	Mr = m.G5
	fJ = m.Env.PyUnicode_Concat(m, Mq, eL)
	a = m.M
	if fJ != 0 {
		goto hA
	}
	gz = eL
	gA = q
	gB = Mr
	gC = 0
	gD = 554
	goto v
hs:
	rO = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < rO {
		goto cY
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = rP
	if rP != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
cY:
	fI = 0
	Mg = m.G42
	Mh = *(*int32)(unsafe.Add(a, uint32(Mg)))
	Fn4641(m, Mh, fH, fI, fI)
	a = m.M
	kJ = 549
	rQ = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < rQ {
		L = q
		N = o
		O = kJ
		P = fI
		goto b
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = rR
	if rR != 0 {
		L = q
		N = o
		O = kJ
		P = fI
		goto b
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
	L = q
	N = o
	O = kJ
	P = fI
	goto b
hA:
	rU = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < rU {
		goto cZ
	}
	rV = rU + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = rV
	if rV != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
cZ:
	fK = 0
	Ms = m.G42
	Mt = *(*int32)(unsafe.Add(a, uint32(Ms)))
	Fn4641(m, Mt, fJ, fK, fK)
	a = m.M
	rW = *(*int32)(unsafe.Add(a, uint32(fJ)))
	Mu = m.G5
	kL = 553
	if 1073741823 < rW {
		jv = Mu
		jw = kL
		jx = fK
		goto G
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = rX
	Mv = m.G5
	if rX != 0 {
		jv = Mv
		jw = kL
		jx = fK
		goto G
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
	Mw = m.G5
	gE = q
	gF = Mw
	gG = kL
	gH = 0
	gI = fK
	goto u
c0:
	sq = 0
	gE = q
	gF = o
	gG = 559
	gH = sq
	gI = sq
	goto u
hw:
	r3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if r3 == 0 {
		goto hB
	}
	Mz = m.G8
	MA = *(*int32)(unsafe.Add(a, uint32(Mz)))
	MB = m.Env.PyErr_GivenExceptionMatches(m, r3, MA)
	a = m.M
	if MB == 0 {
		goto c0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hB:
	r4 = Fn4614(m, kM)
	a = m.M
	if r4 == 0 {
		goto c0
	}
	c3 = r4
	goto cX
hx:
	r6 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < r6 {
		goto c1
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = r7
	if r7 != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
c1:
	if r5 == 0 {
		kP = o
		goto aA
	}
	MC = m.G1
	MD = *(*int32)(unsafe.Add(a, uint32(MC)+uint32(_consts[26])))
	if MD == 0 {
		goto c2
	}
	ME = m.G5
	if q == ME {
		goto c2
	}
	MF = m.G1
	kN = 0
	r8 = 562
	iq = m.Env.PyObject_Repr(m, l0)
	a = m.M
	if iq == kN {
		fg = o
		fh = r8
		fi = kN
		goto q
	}
	MG = *(*int32)(unsafe.Add(a, uint32(MF)+uint32(_consts[20])))
	MH = *(*int32)(unsafe.Add(a, uint32(iq)+4))
	MI = m.G15
	if MH == MI {
		eM = iq
		goto hC
	}
	r9 = Fn4926(m, iq, MG)
	a = m.M
	if r9 == 0 {
		fg = o
		fh = r8
		fi = kN
		goto q
	}
	eM = r9
hC:
	MJ = m.G1
	MK = *(*int32)(unsafe.Add(a, uint32(MJ)+uint32(_consts[36])))
	fM = m.Env.PyUnicode_Concat(m, MK, eM)
	a = m.M
	if fM != 0 {
		goto hD
	}
	fj = eM
	fk = q
	fl = o
	fm = 0
	fn = 561
	goto p
c2:
	se = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < se {
		goto hE
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = se + 1
hE:
	sf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < sf {
		goto c3
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = sg
	if sg != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
c3:
	MN = m.G1
	MO = *(*int32)(unsafe.Add(a, uint32(MN)+uint32(_consts[8])))
	eN = Fn4602(m, MO)
	a = m.M
	if eN != 0 {
		goto hF
	}
	so = 565
	sp = 0
hG:
	eO = 0
	aZ = i
	a0 = d
	a1 = l2
	a2 = o
	a3 = so
	a4 = eO
	a5 = eO
	a6 = sp
	a7 = eO
	a8 = eO
	a9 = eO
	ba = eO
	bb = e
	bc = c
	goto c
hD:
	sa = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < sa {
		goto c4
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = sb
	if sb != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
c4:
	fN = 0
	ML = m.G42
	MM = *(*int32)(unsafe.Add(a, uint32(ML)))
	Fn4641(m, MM, fM, fN, fN)
	a = m.M
	kO = 560
	sc = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < sc {
		jv = o
		jw = kO
		jx = fN
		goto G
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = sd
	if sd != 0 {
		jv = o
		jw = kO
		jx = fN
		goto G
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
	gE = q
	gF = o
	gG = kO
	gH = 0
	gI = fN
	goto u
hF:
	sh = m.Env.PyObject_IsInstance(m, l2, eN)
	a = m.M
	if sh == -1 {
		Y = 0
		aF = i
		aG = d
		aH = Y
		aI = eN
		aJ = l2
		aK = o
		aL = Y
		aM = Y
		aN = Y
		aO = Y
		aP = 565
		aQ = Y
		aR = Y
		aS = Y
		aT = Y
		aU = Y
		aV = Y
		aW = e
		aX = c
		goto g
	}
	si = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < si {
		goto c5
	}
	sj = si + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = sj
	if sj != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
c5:
	if sh == 0 {
		bO = o
		F = l2
		goto ay
	}
	MP = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(MP)+uint32(_consts[15])))
	MQ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	sl = *(*int32)(unsafe.Add(a, uint32(MQ)+76))
	if sl == 0 {
		goto hH
	}
	MR = m.T0[sl].(func(*base.Module, int32, int32, int32) int32)(m, l2, sk, d)
	a = m.M
	sm = MR
hI:
	sn = 0
	if sm < sn {
		goto hJ
	}
	bO = o
	F = l2
	goto ay
hH:
	MS = m.Env.PyObject_SetAttr(m, l2, sk, d)
	a = m.M
	sm = MS
	goto hI
hJ:
	so = 566
	sp = sn
	goto hG
cS:
	sI = m.G1
	M2 = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[0])))
	kU = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[37])))
	M3 = *(*int32)(unsafe.Add(a, uint32(kU)+12))
	fQ = m.Env.X_PyDict_GetItem_KnownHash(m, M2, kU, M3)
	a = m.M
	if fQ == 0 {
		goto hK
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < sJ {
		D = fQ
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(fQ))) = sJ + 1
	D = fQ
c6:
	sM = m.G1
	M9 = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[0])))
	kV = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[38])))
	Na = *(*int32)(unsafe.Add(a, uint32(kV)+12))
	fR = m.Env.X_PyDict_GetItem_KnownHash(m, M9, kV, Na)
	a = m.M
	if fR == 0 {
		goto hL
	}
	sN = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < sN {
		bo = fR
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(fR))) = sN + 1
	bo = fR
c7:
	sQ = m.G1
	Ng = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[0])))
	kW = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[39])))
	Nh = *(*int32)(unsafe.Add(a, uint32(kW)+12))
	fS = m.Env.X_PyDict_GetItem_KnownHash(m, Ng, kW, Nh)
	a = m.M
	if fS == 0 {
		goto hM
	}
	sR = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < sR {
		bP = fS
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = sR + 1
	bP = fS
c8:
	sU = m.G1
	Nn = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[0])))
	kX = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[40])))
	No = *(*int32)(unsafe.Add(a, uint32(kX)+12))
	fT = m.Env.X_PyDict_GetItem_KnownHash(m, Nn, kX, No)
	a = m.M
	if fT == 0 {
		goto hN
	}
	sV = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < sV {
		c4 = fT
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(fT))) = sV + 1
	c4 = fT
c9:
	sY = m.G1
	Nu = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[0])))
	kY = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[41])))
	Nv = *(*int32)(unsafe.Add(a, uint32(kY)+12))
	fU = m.Env.X_PyDict_GetItem_KnownHash(m, Nu, kY, Nv)
	a = m.M
	if fU == 0 {
		goto hO
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < sZ {
		eQ = fU
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(fU))) = sZ + 1
	eQ = fU
da:
	s2 = m.G1
	NB = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[0])))
	kZ = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[42])))
	NC = *(*int32)(unsafe.Add(a, uint32(kZ)+12))
	fV = m.Env.X_PyDict_GetItem_KnownHash(m, NB, kZ, NC)
	a = m.M
	if fV == 0 {
		goto hP
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < s3 {
		fW = fV
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(fV))) = s3 + 1
	fW = fV
db:
	s6 = m.G1
	NI = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[0])))
	k0 = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[43])))
	NJ = *(*int32)(unsafe.Add(a, uint32(k0)+12))
	fX = m.Env.X_PyDict_GetItem_KnownHash(m, NI, k0, NJ)
	a = m.M
	if fX == 0 {
		goto hQ
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < s7 {
		ir = fX
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(fX))) = s7 + 1
	ir = fX
dc:
	NP = m.G5
	Z = m.Env.PyTuple_New(m, int32(6))
	a = m.M
	if Z != 0 {
		goto hR
	}
	bQ = 0
	nP = i
	nQ = b
	nR = d
	nS = D
	nT = t
	nU = bP
	nV = F
	nW = NP
	g5 = bo
	nX = bQ
	nY = bQ
	nZ = bQ
	n0 = 578
	n1 = ir
	n2 = bQ
	n3 = bQ
	n4 = bQ
	n5 = bQ
	n6 = bQ
	n7 = e
	n8 = c
	n9 = c4
	oa = eQ
	ob = fW
	goto af
ht:
	st = m.Env.PyErr_Occurred(m)
	a = m.M
	if st == 0 {
		goto hS
	}
	MW = m.G8
	MX = *(*int32)(unsafe.Add(a, uint32(MW)))
	MY = m.Env.PyErr_GivenExceptionMatches(m, st, MX)
	a = m.M
	if MY == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hS:
	su = Fn4614(m, kQ)
	a = m.M
	if su == 0 {
		goto ak
	}
	bn = su
	goto cT
hu:
	kR = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	kS = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	sv = *(*int32)(unsafe.Add(a, uint32(kS)))
	if 1073741823 < sv {
		goto hT
	}
	*(*int32)(unsafe.Add(a, uint32(kS))) = sv + 1
hT:
	sw = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < sw {
		goto hU
	}
	*(*int32)(unsafe.Add(a, uint32(kR))) = sw + 1
hU:
	sx = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < sx {
		goto dd
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = sy
	if sy != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
dd:
	fP = kR
	sz = 3
	eP = kS
	sA = b + 48
	goto hv
hK:
	sK = m.Env.PyErr_Occurred(m)
	a = m.M
	if sK == 0 {
		goto hV
	}
	M4 = m.G8
	M5 = *(*int32)(unsafe.Add(a, uint32(M4)))
	M6 = m.G5
	M7 = m.Env.PyErr_GivenExceptionMatches(m, sK, M5)
	a = m.M
	if M7 == 0 {
		m8 = M6
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hV:
	M8 = m.G5
	sL = Fn4614(m, kU)
	a = m.M
	if sL == 0 {
		m8 = M8
		goto al
	}
	D = sL
	goto c6
hL:
	sO = m.Env.PyErr_Occurred(m)
	a = m.M
	if sO == 0 {
		goto hW
	}
	Nb = m.G8
	Nc = *(*int32)(unsafe.Add(a, uint32(Nb)))
	Nd = m.G5
	Ne = m.Env.PyErr_GivenExceptionMatches(m, sO, Nc)
	a = m.M
	if Ne == 0 {
		Fw = Nd
		goto bj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hW:
	Nf = m.G5
	sP = Fn4614(m, kV)
	a = m.M
	if sP == 0 {
		Fw = Nf
		goto bj
	}
	bo = sP
	goto c7
hM:
	sS = m.Env.PyErr_Occurred(m)
	a = m.M
	if sS == 0 {
		goto hX
	}
	Ni = m.G8
	Nj = *(*int32)(unsafe.Add(a, uint32(Ni)))
	Nk = m.G5
	Nl = m.Env.PyErr_GivenExceptionMatches(m, sS, Nj)
	a = m.M
	if Nl == 0 {
		D7 = Nk
		goto bp
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hX:
	Nm = m.G5
	sT = Fn4614(m, kW)
	a = m.M
	if sT == 0 {
		D7 = Nm
		goto bp
	}
	bP = sT
	goto c8
hN:
	sW = m.Env.PyErr_Occurred(m)
	a = m.M
	if sW == 0 {
		goto hY
	}
	Np = m.G8
	Nq = *(*int32)(unsafe.Add(a, uint32(Np)))
	Nr = m.G5
	Ns = m.Env.PyErr_GivenExceptionMatches(m, sW, Nq)
	a = m.M
	if Ns == 0 {
		D6 = Nr
		goto bq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hY:
	Nt = m.G5
	sX = Fn4614(m, kX)
	a = m.M
	if sX == 0 {
		D6 = Nt
		goto bq
	}
	c4 = sX
	goto c9
hO:
	s0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if s0 == 0 {
		goto hZ
	}
	Nw = m.G8
	Nx = *(*int32)(unsafe.Add(a, uint32(Nw)))
	Ny = m.G5
	Nz = m.Env.PyErr_GivenExceptionMatches(m, s0, Nx)
	a = m.M
	if Nz == 0 {
		D5 = Ny
		goto br
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hZ:
	NA = m.G5
	s1 = Fn4614(m, kY)
	a = m.M
	if s1 == 0 {
		D5 = NA
		goto br
	}
	eQ = s1
	goto da
hP:
	s4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if s4 == 0 {
		goto h0
	}
	ND = m.G8
	NE = *(*int32)(unsafe.Add(a, uint32(ND)))
	NF = m.G5
	NG = m.Env.PyErr_GivenExceptionMatches(m, s4, NE)
	a = m.M
	if NG == 0 {
		D4 = NF
		goto bs
	}
	m.Env.PyErr_Clear(m)
	a = m.M
h0:
	NH = m.G5
	s5 = Fn4614(m, kZ)
	a = m.M
	if s5 == 0 {
		D4 = NH
		goto bs
	}
	fW = s5
	goto db
hQ:
	s8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if s8 == 0 {
		goto h1
	}
	NK = m.G8
	NL = *(*int32)(unsafe.Add(a, uint32(NK)))
	NM = m.G5
	NN = m.Env.PyErr_GivenExceptionMatches(m, s8, NL)
	a = m.M
	if NN == 0 {
		D3 = NM
		goto bt
	}
	m.Env.PyErr_Clear(m)
	a = m.M
h1:
	NO = m.G5
	s9 = Fn4614(m, k0)
	a = m.M
	if s9 == 0 {
		D3 = NO
		goto bt
	}
	ir = s9
	goto dc
hR:
	*(*int32)(unsafe.Add(a, uint32(Z)+36)) = ir
	*(*int32)(unsafe.Add(a, uint32(Z)+32)) = fW
	*(*int32)(unsafe.Add(a, uint32(Z)+28)) = eQ
	*(*int32)(unsafe.Add(a, uint32(Z)+24)) = c4
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = bP
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = bo
	NQ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	NR = m.G32
	if NQ == NR {
		goto h2
	}
	fY = D
	te = b + 52
	tf = -2147483646
	eR = 0
h3:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eR
	tg = 0
	ao = Fn4603(m, fY, te, tf, tg)
	a = m.M
	if eR == tg {
		goto aB
	}
	th = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < th {
		goto aB
	}
	ti = th + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = ti
	if ti != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
aB:
	tj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < tj {
		goto de
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = tk
	if tk != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
de:
	tl = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < tl {
		goto df
	}
	tm = tl + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = tm
	if tm != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
df:
	NS = m.G5
	if ao == 0 {
		m8 = NS
		goto al
	}
	NT = m.G33
	if ao == NT {
		goto dg
	}
	NU = m.G34
	if ao == NU {
		goto dg
	}
	NV = m.G5
	if ao != NV {
		goto h4
	}
dg:
	NW = m.G33
	tp = base.B2i32(ao == NW)
h5:
	tq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < tq {
		goto dh
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = tr
	if tr != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
dh:
	if tp == 0 {
		goto h6
	}
	NY = m.G1
	NZ = *(*int32)(unsafe.Add(a, uint32(NY)+uint32(_consts[26])))
	k3 = 0
	N0 = m.G5
	if NZ == k3 {
		lx = N0
		ly = k3
		goto au
	}
	k4 = m.G5
	if F == k4 {
		g = k4
		p = k4
		r = k3
		s = 0
		goto N
	}
	N1 = m.G1
	is = m.Env.PyObject_Repr(m, d)
	a = m.M
	N2 = *(*int32)(unsafe.Add(a, uint32(N1)+uint32(_consts[20])))
	N3 = m.G5
	ts = 0
	if is == ts {
		xk = N3
		goto cc
	}
	N4 = *(*int32)(unsafe.Add(a, uint32(is)+4))
	N5 = m.G15
	if N4 == N5 {
		eT = is
		goto h7
	}
	N6 = m.G5
	tt = Fn4926(m, is, N2)
	a = m.M
	if tt == 0 {
		xk = N6
		goto cc
	}
	eT = tt
h7:
	N7 = m.G1
	N8 = *(*int32)(unsafe.Add(a, uint32(N7)+uint32(_consts[44])))
	N9 = m.G5
	fZ = m.Env.PyUnicode_Concat(m, N8, eT)
	a = m.M
	if fZ != 0 {
		goto h8
	}
	aa = 0
	aF = i
	aG = d
	aH = aa
	aI = eT
	aJ = F
	aK = N9
	aL = aa
	aM = aa
	aN = aa
	aO = aa
	aP = 587
	aQ = aa
	aR = aa
	aS = aa
	aT = aa
	aU = aa
	aV = aa
	aW = e
	aX = c
	goto g
h2:
	k1 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	k2 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ta = *(*int32)(unsafe.Add(a, uint32(k2)))
	if 1073741823 < ta {
		goto h9
	}
	*(*int32)(unsafe.Add(a, uint32(k2))) = ta + 1
h9:
	tb = *(*int32)(unsafe.Add(a, uint32(k1)))
	if 1073741823 < tb {
		goto ia
	}
	*(*int32)(unsafe.Add(a, uint32(k1))) = tb + 1
ia:
	tc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < tc {
		goto di
	}
	td = tc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = td
	if td != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
di:
	fY = k1
	te = b + 48
	tf = 3
	eR = k2
	goto h3
h4:
	tn = 0
	to = m.Env.PyObject_IsTrue(m, ao)
	a = m.M
	NX = m.G5
	if tn <= to {
		tp = to
		goto h5
	}
	eS = 0
	F3 = d
	F4 = ao
	F5 = F
	F6 = NX
	F7 = eS
	F8 = eS
	F9 = 575
	Ga = eS
	Gb = eS
	Gc = eS
	Gd = eS
	Ge = tn
	Gf = e
	goto a5
h6:
	ty = m.G5
	if F == ty {
		goto ib
	}
	lx = ty
	ly = 0
	goto au
h8:
	tu = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < tu {
		goto dj
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = tv
	if tv != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
dj:
	f0 = 0
	Oa = m.G42
	Ob = *(*int32)(unsafe.Add(a, uint32(Oa)))
	Fn4641(m, Ob, fZ, f0, f0)
	a = m.M
	tw = *(*int32)(unsafe.Add(a, uint32(fZ)))
	Oc = m.G5
	k5 = 586
	if 1073741823 < tw {
		gw = Oc
		gx = k5
		gy = f0
		goto w
	}
	tx = tw + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = tx
	Od = m.G5
	if tx != 0 {
		gw = Od
		gx = k5
		gy = f0
		goto w
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
	Oe = m.G5
	gw = Oe
	gx = k5
	gy = f0
	goto w
ib:
	Of = m.G1
	Og = *(*int32)(unsafe.Add(a, uint32(Of)+uint32(_consts[4])))
	Oh = m.G5
	bR = Fn4602(m, Og)
	a = m.M
	if bR == 0 {
		xi = Oh
		goto cd
	}
	Oi = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(Oi)+uint32(_consts[5])))
	Oj = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	tA = *(*int32)(unsafe.Add(a, uint32(Oj)+72))
	if tA == 0 {
		goto ic
	}
	Ok = m.T0[tA].(func(*base.Module, int32, int32) int32)(m, bR, tz)
	a = m.M
	bp = Ok
id:
	Om = m.G5
	if bp != 0 {
		goto ie
	}
	tB = 0
	FE = bR
	m9 = Om
	FF = tB
	FG = 591
	FH = tB
	goto bg
ic:
	Ol = m.Env.PyObject_GetAttr(m, bR, tz)
	a = m.M
	bp = Ol
	goto id
ie:
	tC = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < tC {
		goto dk
	}
	tD = tC + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = tD
	if tD != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
dk:
	On = m.G1
	tE = *(*int32)(unsafe.Add(a, uint32(On)+uint32(_consts[6])))
	Oo = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	tF = *(*int32)(unsafe.Add(a, uint32(Oo)+72))
	if tF == 0 {
		goto ig
	}
	Op = m.T0[tF].(func(*base.Module, int32, int32) int32)(m, bp, tE)
	a = m.M
	eU = Op
ih:
	Or = m.G5
	if eU != 0 {
		goto ii
	}
	c5 = 0
	lw = Or
	w9 = c5
	xa = c5
	xb = bp
	xc = 591
	xd = c5
	xe = c5
	xf = c5
	xg = c5
	xh = c5
	goto ce
ig:
	Oq = m.Env.PyObject_GetAttr(m, bp, tE)
	a = m.M
	eU = Oq
	goto ih
ii:
	tG = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < tG {
		goto dl
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = tH
	if tH != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
dl:
	tI = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < tI {
		goto dm
	}
	tJ = tI + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = tJ
	if tJ != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
dm:
	if l2 == eU {
		goto ij
	}
	tK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < tK {
		goto ik
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = tK + 1
ik:
	B = l2
il:
	if cV != 1 {
		goto im
	}
	Ov = m.G1
	Ow = *(*int32)(unsafe.Add(a, uint32(Ov)+uint32(_consts[18])))
	Ox = m.G5
	bS = Fn4602(m, Ow)
	a = m.M
	if bS != 0 {
		goto in
	}
	dc = Ox
	dd = 596
	de = 0
	goto k
ij:
	Os = m.G1
	Ot = *(*int32)(unsafe.Add(a, uint32(Os)+uint32(_consts[29])))
	Ou = m.G5
	tL = Fn4602(m, Ot)
	a = m.M
	if tL == 0 {
		xi = Ou
		goto cd
	}
	B = tL
	goto il
im:
	OJ = m.G1
	OK = *(*int32)(unsafe.Add(a, uint32(OJ)+uint32(_consts[45])))
	OL = m.G5
	t6 = 597
	bT = Fn4602(m, OK)
	a = m.M
	if bT != 0 {
		goto io
	}
	dc = OL
	dd = t6
	de = 0
	goto k
in:
	Oy = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(Oy)+uint32(_consts[46])))
	Oz = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	tN = *(*int32)(unsafe.Add(a, uint32(Oz)+72))
	if tN == 0 {
		goto ip
	}
	OA = m.T0[tN].(func(*base.Module, int32, int32) int32)(m, bS, tM)
	a = m.M
	bq = OA
iq:
	OC = m.G5
	if bq != 0 {
		goto ir
	}
	w5 = OC
	w6 = bS
	w7 = 596
	w8 = 0
	goto cf
ip:
	OB = m.Env.PyObject_GetAttr(m, bS, tM)
	a = m.M
	bq = OB
	goto iq
ir:
	tO = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < tO {
		goto dn
	}
	tP = tO + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = tP
	if tP != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
dn:
	OD = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	OE = m.G32
	if OD == OE {
		goto is
	}
	eV = bq
	tU = -2147483648
	it = 0
	tV = b + 52
it:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = it
	OF = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(OF)+uint32(_consts[47])))
	if c6 == 0 {
		t2 = eV
		t3 = it
		goto iu
	}
	tW = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < tW {
		goto iv
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = tW + 1
iv:
	iu = m.Env.PyObject_Vectorcall(m, eV, tV, tU, c6)
	a = m.M
	Fn4564(m, it)
	a = m.M
	tX = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < tX {
		goto do
	}
	tY = tX + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = tY
	if tY != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
do:
	tZ = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < tZ {
		goto dp
	}
	t0 = tZ + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = t0
	if t0 != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
dp:
	if iu != 0 {
		goto iw
	}
	t1 = 0
	t2 = t1
	t3 = t1
iu:
	OG = m.G5
	w1 = t2
	w2 = t3
	lv = OG
	w3 = 0
	w4 = 596
	goto cg
is:
	k6 = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	k7 = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	tQ = *(*int32)(unsafe.Add(a, uint32(k7)))
	if 1073741823 < tQ {
		goto ix
	}
	*(*int32)(unsafe.Add(a, uint32(k7))) = tQ + 1
ix:
	tR = *(*int32)(unsafe.Add(a, uint32(k6)))
	if 1073741823 < tR {
		goto iy
	}
	*(*int32)(unsafe.Add(a, uint32(k6))) = tR + 1
iy:
	tS = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < tS {
		goto dq
	}
	tT = tS + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = tT
	if tT != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
dq:
	eV = k6
	tU = 1
	it = k7
	tV = b + 48
	goto it
iw:
	OH = m.G5
	t4 = *(*int32)(unsafe.Add(a, uint32(OH)))
	if 1073741823 < t4 {
		u = iu
		goto f
	}
	OI = m.G5
	t5 = t4 + -1
	*(*int32)(unsafe.Add(a, uint32(OI))) = t5
	if t5 == 0 {
		iD = iu
		goto O
	}
	u = iu
	goto f
io:
	OM = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	ON = m.G32
	if OM == ON {
		goto iz
	}
	f1 = bT
	ub = b + 52
	uc = -2147483647
	la = 0
iA:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = la
	ap = Fn4603(m, f1, ub, uc, 0)
	a = m.M
	Fn4564(m, la)
	a = m.M
	ud = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < ud {
		goto dr
	}
	ue = ud + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = ue
	if ue != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
dr:
	OO = m.G5
	iv = 0
	if ap == iv {
		dc = OO
		dd = t6
		de = iv
		goto k
	}
	OP = m.G33
	if ap == OP {
		goto ds
	}
	OQ = m.G34
	if ap == OQ {
		goto ds
	}
	OR = m.G5
	if ap != OR {
		goto iB
	}
ds:
	OS = m.G33
	uh = base.B2i32(ap == OS)
iC:
	ui = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ui {
		goto dt
	}
	uj = ui + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = uj
	if uj != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
dt:
	if uh != 0 {
		goto iD
	}
	OU = m.G1
	OV = *(*int32)(unsafe.Add(a, uint32(OU)+uint32(_consts[48])))
	OW = m.G5
	uk = 599
	bU = Fn4602(m, OV)
	a = m.M
	if bU == 0 {
		dc = OW
		dd = uk
		de = iv
		goto k
	}
	OX = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	OY = m.G32
	if OX == OY {
		goto iE
	}
	f2 = bU
	up = b + 52
	uq = -2147483647
	ld = 0
iF:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ld
	aq = Fn4603(m, f2, up, uq, 0)
	a = m.M
	Fn4564(m, ld)
	a = m.M
	ur = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < ur {
		goto du
	}
	us = ur + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = us
	if us != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
du:
	OZ = m.G5
	ut = 0
	if aq == ut {
		wP = OZ
		wQ = uk
		goto cj
	}
	O0 = m.G33
	if aq == O0 {
		goto dv
	}
	O1 = m.G34
	if aq == O1 {
		goto dv
	}
	O2 = m.G5
	if aq != O2 {
		goto iG
	}
dv:
	O3 = m.G33
	uw = base.B2i32(aq == O3)
iH:
	ux = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ux {
		goto dw
	}
	uy = ux + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = uy
	if uy != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
dw:
	if uw == 0 {
		goto iI
	}
iD:
	O5 = m.G1
	O6 = *(*int32)(unsafe.Add(a, uint32(O5)+uint32(_consts[18])))
	O7 = m.G5
	bV = Fn4602(m, O6)
	a = m.M
	if bV != 0 {
		goto iJ
	}
	dc = O7
	dd = 600
	de = iv
	goto k
iz:
	k8 = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	k9 = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	t7 = *(*int32)(unsafe.Add(a, uint32(k9)))
	if 1073741823 < t7 {
		goto iK
	}
	*(*int32)(unsafe.Add(a, uint32(k9))) = t7 + 1
iK:
	t8 = *(*int32)(unsafe.Add(a, uint32(k8)))
	if 1073741823 < t8 {
		goto iL
	}
	*(*int32)(unsafe.Add(a, uint32(k8))) = t8 + 1
iL:
	t9 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < t9 {
		goto dx
	}
	ua = t9 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = ua
	if ua != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
dx:
	f1 = k8
	ub = b + 48
	uc = 2
	la = k9
	goto iA
iB:
	uf = 0
	ug = m.Env.PyObject_IsTrue(m, ap)
	a = m.M
	OT = m.G5
	if uf <= ug {
		uh = ug
		goto iC
	}
	wS = ap
	lt = OT
	wT = 597
	wU = uf
	goto ci
iI:
	Pj = m.G1
	Pk = *(*int32)(unsafe.Add(a, uint32(Pj)+uint32(_consts[49])))
	Pl = m.G5
	bW = Fn4602(m, Pk)
	a = m.M
	if bW != 0 {
		goto iM
	}
	wP = Pl
	wQ = 601
	goto cj
iE:
	lb = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	lc = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	ul = *(*int32)(unsafe.Add(a, uint32(lc)))
	if 1073741823 < ul {
		goto iN
	}
	*(*int32)(unsafe.Add(a, uint32(lc))) = ul + 1
iN:
	um = *(*int32)(unsafe.Add(a, uint32(lb)))
	if 1073741823 < um {
		goto iO
	}
	*(*int32)(unsafe.Add(a, uint32(lb))) = um + 1
iO:
	un = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < un {
		goto dy
	}
	uo = un + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = uo
	if uo != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
dy:
	f2 = lb
	up = b + 48
	uq = 2
	ld = lc
	goto iF
iG:
	uu = 0
	uv = m.Env.PyObject_IsTrue(m, aq)
	a = m.M
	O4 = m.G5
	if uu <= uv {
		uw = uv
		goto iH
	}
	wS = aq
	lt = O4
	wT = 599
	wU = uu
	goto ci
iJ:
	O8 = m.G1
	uz = *(*int32)(unsafe.Add(a, uint32(O8)+uint32(_consts[50])))
	O9 = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	uA = *(*int32)(unsafe.Add(a, uint32(O9)+72))
	if uA == 0 {
		goto iP
	}
	Pa = m.T0[uA].(func(*base.Module, int32, int32) int32)(m, bV, uz)
	a = m.M
	br = Pa
iQ:
	Pc = m.G5
	if br != 0 {
		goto iR
	}
	w5 = Pc
	w6 = bV
	w7 = 600
	w8 = 0
	goto cf
iP:
	Pb = m.Env.PyObject_GetAttr(m, bV, uz)
	a = m.M
	br = Pb
	goto iQ
iR:
	uB = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < uB {
		goto dz
	}
	uC = uB + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = uC
	if uC != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
dz:
	Pd = *(*int32)(unsafe.Add(a, uint32(br)+4))
	Pe = m.G32
	if Pd == Pe {
		goto iS
	}
	iw = 0
	uH = -2147483648
	eW = br
	uI = b + 52
iT:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iw
	Pf = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(Pf)+uint32(_consts[51])))
	if c7 == 0 {
		uP = iw
		uQ = eW
		goto iU
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < uJ {
		goto iV
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = uJ + 1
iV:
	ix = m.Env.PyObject_Vectorcall(m, eW, uI, uH, c7)
	a = m.M
	Fn4564(m, iw)
	a = m.M
	uK = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < uK {
		goto dA
	}
	uL = uK + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = uL
	if uL != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
dA:
	uM = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < uM {
		goto dB
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = uN
	if uN != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
dB:
	if ix != 0 {
		goto iW
	}
	uO = 0
	uP = uO
	uQ = uO
iU:
	Pg = m.G5
	w1 = uP
	w2 = uQ
	lv = Pg
	w3 = 0
	w4 = 600
	goto cg
iS:
	le = *(*int32)(unsafe.Add(a, uint32(br)+8))
	lf = *(*int32)(unsafe.Add(a, uint32(br)+12))
	uD = *(*int32)(unsafe.Add(a, uint32(lf)))
	if 1073741823 < uD {
		goto iX
	}
	*(*int32)(unsafe.Add(a, uint32(lf))) = uD + 1
iX:
	uE = *(*int32)(unsafe.Add(a, uint32(le)))
	if 1073741823 < uE {
		goto iY
	}
	*(*int32)(unsafe.Add(a, uint32(le))) = uE + 1
iY:
	uF = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < uF {
		goto dC
	}
	uG = uF + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = uG
	if uG != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
dC:
	iw = lf
	uH = 1
	eW = le
	uI = b + 48
	goto iT
iW:
	Ph = m.G5
	uR = *(*int32)(unsafe.Add(a, uint32(Ph)))
	if 1073741823 < uR {
		u = ix
		goto f
	}
	Pi = m.G5
	uS = uR + -1
	*(*int32)(unsafe.Add(a, uint32(Pi))) = uS
	if uS == 0 {
		iD = ix
		goto O
	}
	u = ix
	goto f
iM:
	Pm = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	Pn = m.G32
	if Pm == Pn {
		goto iZ
	}
	uX = -2147483648
	iy = 0
	eX = bW
	uY = b + 52
i0:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iy
	Po = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(Po)+uint32(_consts[47])))
	if c8 != 0 {
		goto i1
	}
	u5 = iy
	u6 = eX
i2:
	f6 = u5
	f7 = u6
	f8 = 601
	goto y
iZ:
	lg = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	lh = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	uT = *(*int32)(unsafe.Add(a, uint32(lh)))
	if 1073741823 < uT {
		goto i3
	}
	*(*int32)(unsafe.Add(a, uint32(lh))) = uT + 1
i3:
	uU = *(*int32)(unsafe.Add(a, uint32(lg)))
	if 1073741823 < uU {
		goto i4
	}
	*(*int32)(unsafe.Add(a, uint32(lg))) = uU + 1
i4:
	uV = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < uV {
		goto dD
	}
	uW = uV + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = uW
	if uW != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
dD:
	uX = 1
	iy = lh
	eX = lg
	uY = b + 48
	goto i0
i5:
	Pp = m.G33
	if ar == Pp {
		goto dE
	}
	Pq = m.G34
	if ar == Pq {
		goto dE
	}
	Pr = m.G5
	if ar != Pr {
		goto i6
	}
dE:
	Ps = m.G33
	vo = base.B2i32(ar == Ps)
	goto cn
i1:
	uZ = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < uZ {
		goto i7
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = uZ + 1
i7:
	ar = m.Env.PyObject_Vectorcall(m, eX, uY, uX, c8)
	a = m.M
	Fn4564(m, iy)
	a = m.M
	u0 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < u0 {
		goto dF
	}
	u1 = u0 + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = u1
	if u1 != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
dF:
	u2 = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < u2 {
		goto dG
	}
	u3 = u2 + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = u3
	if u3 != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
dG:
	if ar != 0 {
		goto i5
	}
	u4 = 0
	u5 = u4
	u6 = u4
	goto i2
i6:
	u7 = 0
	u8 = m.Env.PyObject_IsTrue(m, ar)
	a = m.M
	Pt = m.G5
	if u7 <= u8 {
		vo = u8
		goto cn
	}
	ab = 0
	u9 = ab
	va = ab
	vb = ab
	vc = ar
	vd = ab
	li = Pt
	ve = ab
	vf = ab
	vg = ab
	vh = 601
	vi = u7
	vj = ab
	vk = ab
	vl = ab
	vm = ab
	vn = B
	goto cp
gw:
	PH = m.G5
	if G != 0 {
		goto i8
	}
	dc = PH
	dd = 604
	de = 0
	goto k
gx:
	Px = m.G1
	vr = *(*int32)(unsafe.Add(a, uint32(Px)+uint32(_consts[52])))
	Py = *(*int32)(unsafe.Add(a, uint32(G)+4))
	vs = *(*int32)(unsafe.Add(a, uint32(Py)+72))
	if vs == 0 {
		goto i9
	}
	Pz = m.T0[vs].(func(*base.Module, int32, int32) int32)(m, G, vr)
	a = m.M
	bs = Pz
ja:
	PB = m.G5
	if bs != 0 {
		goto jb
	}
	ls = PB
	wN = 602
	goto ck
i9:
	PA = m.Env.PyObject_GetAttr(m, G, vr)
	a = m.M
	bs = PA
	goto ja
jb:
	vt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < vt {
		goto dH
	}
	vu = vt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = vu
	if vu != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
dH:
	PC = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	PD = m.G32
	if PC == PD {
		goto jc
	}
	vz = -2147483648
	eY = bs
	vA = b + 52
	iz = 0
jd:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iz
	PE = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(PE)+uint32(_consts[51])))
	if c9 != 0 {
		goto je
	}
	f6 = eY
	f7 = iz
	f8 = 602
	goto y
jc:
	lj = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	lk = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	vv = *(*int32)(unsafe.Add(a, uint32(lk)))
	if 1073741823 < vv {
		goto jf
	}
	*(*int32)(unsafe.Add(a, uint32(lk))) = vv + 1
jf:
	vw = *(*int32)(unsafe.Add(a, uint32(lj)))
	if 1073741823 < vw {
		goto jg
	}
	*(*int32)(unsafe.Add(a, uint32(lj))) = vw + 1
jg:
	vx = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < vx {
		goto dI
	}
	vy = vx + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = vy
	if vy != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
dI:
	vz = 1
	eY = lj
	vA = b + 48
	iz = lk
	goto jd
je:
	vB = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < vB {
		goto jh
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = vB + 1
jh:
	iA = m.Env.PyObject_Vectorcall(m, eY, vA, vz, c9)
	a = m.M
	Fn4564(m, iz)
	a = m.M
	vC = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < vC {
		goto dJ
	}
	vD = vC + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = vD
	if vD != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
dJ:
	vE = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < vE {
		goto dK
	}
	vF = vE + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = vF
	if vF != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
dK:
	if iA == 0 {
		vG = 0
		f6 = vG
		f7 = vG
		f8 = 602
		goto y
	}
	PF = m.G5
	vH = *(*int32)(unsafe.Add(a, uint32(PF)))
	if 1073741823 < vH {
		u = iA
		goto f
	}
	PG = m.G5
	vI = vH + -1
	*(*int32)(unsafe.Add(a, uint32(PG))) = vI
	if vI == 0 {
		iD = iA
		goto O
	}
	u = iA
	goto f
i8:
	PI = m.G1
	vJ = *(*int32)(unsafe.Add(a, uint32(PI)+uint32(_consts[53])))
	PJ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	vK = *(*int32)(unsafe.Add(a, uint32(PJ)+72))
	if vK == 0 {
		goto ji
	}
	PK = m.T0[vK].(func(*base.Module, int32, int32) int32)(m, G, vJ)
	a = m.M
	bt = PK
jj:
	PM = m.G5
	if bt != 0 {
		goto jk
	}
	ls = PM
	wN = 604
	goto ck
ji:
	PL = m.Env.PyObject_GetAttr(m, G, vJ)
	a = m.M
	bt = PL
	goto jj
jk:
	vL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < vL {
		goto dL
	}
	vM = vL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = vM
	if vM != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
dL:
	PN = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	PO = m.G32
	if PN == PO {
		goto jl
	}
	vR = -2147483648
	iB = 0
	vS = b + 52
	eZ = bt
jm:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iB
	PP = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(PP)+uint32(_consts[51])))
	if da != 0 {
		goto jn
	}
	f6 = iB
	f7 = eZ
	f8 = 604
	goto y
jl:
	ll = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	lm = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	vN = *(*int32)(unsafe.Add(a, uint32(lm)))
	if 1073741823 < vN {
		goto jo
	}
	*(*int32)(unsafe.Add(a, uint32(lm))) = vN + 1
jo:
	vO = *(*int32)(unsafe.Add(a, uint32(ll)))
	if 1073741823 < vO {
		goto jp
	}
	*(*int32)(unsafe.Add(a, uint32(ll))) = vO + 1
jp:
	vP = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < vP {
		goto dM
	}
	vQ = vP + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = vQ
	if vQ != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
dM:
	vR = 1
	iB = lm
	vS = b + 48
	eZ = ll
	goto jm
jn:
	vT = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < vT {
		goto jq
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = vT + 1
jq:
	iC = m.Env.PyObject_Vectorcall(m, eZ, vS, vR, da)
	a = m.M
	Fn4564(m, iB)
	a = m.M
	vU = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < vU {
		goto dN
	}
	vV = vU + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = vV
	if vV != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
dN:
	vW = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < vW {
		goto dO
	}
	vX = vW + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = vX
	if vX != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
dO:
	if iC == 0 {
		vY = 0
		f6 = vY
		f7 = vY
		f8 = 604
		goto y
	}
	PQ = m.G5
	vZ = *(*int32)(unsafe.Add(a, uint32(PQ)))
	if 1073741823 < vZ {
		u = iC
		goto f
	}
	PR = m.G5
	v0 = vZ + -1
	*(*int32)(unsafe.Add(a, uint32(PR))) = v0
	if v0 != 0 {
		u = iC
		goto f
	}
	iD = iC
	goto O
dP:
	f5 = 0
	aZ = i
	a0 = d
	a1 = u
	a2 = wK
	a3 = wL
	a4 = f5
	a5 = f5
	a6 = wM
	a7 = f5
	a8 = f5
	a9 = f5
	ba = B
	bb = e
	bc = c
	goto c
cl:
	wK = wJ
	wL = 605
	wM = 0
	goto dP
gt:
	ln = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	lo = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	v1 = *(*int32)(unsafe.Add(a, uint32(lo)))
	if 1073741823 < v1 {
		goto jr
	}
	*(*int32)(unsafe.Add(a, uint32(lo))) = v1 + 1
jr:
	v2 = *(*int32)(unsafe.Add(a, uint32(ln)))
	if 1073741823 < v2 {
		goto js
	}
	*(*int32)(unsafe.Add(a, uint32(ln))) = v2 + 1
js:
	v3 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < v3 {
		goto dQ
	}
	v4 = v3 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = v4
	if v4 != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
dQ:
	f3 = ln
	v5 = 2
	v6 = b + 48
	lp = lo
	goto gu
gv:
	v9 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < v9 {
		goto dR
	}
	wa = v9 + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = wa
	if wa != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
dR:
	wb = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < wb {
		goto dS
	}
	wc = wb + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = wc
	if wc != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
dS:
	P2 = m.G5
	if e0 != f4 {
		g = u
		p = P2
		r = 0
		s = B
		goto N
	}
	P3 = m.G1
	wd = *(*int32)(unsafe.Add(a, uint32(P3)+uint32(_consts[27])))
	P4 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	we = *(*int32)(unsafe.Add(a, uint32(P4)+72))
	if we == 0 {
		goto jt
	}
	P5 = m.T0[we].(func(*base.Module, int32, int32) int32)(m, u, wd)
	a = m.M
	bY = P5
ju:
	P7 = m.G5
	wf = 0
	if bY != 0 {
		goto jv
	}
	wK = P7
	wL = 606
	wM = wf
	goto dP
jt:
	P6 = m.Env.PyObject_GetAttr(m, u, wd)
	a = m.M
	bY = P6
	goto ju
jv:
	P8 = m.G1
	P9 = *(*int32)(unsafe.Add(a, uint32(P8)+uint32(_consts[24])))
	Qa = m.G5
	bZ = Fn4602(m, P9)
	a = m.M
	if bZ == 0 {
		iE = 0
		aZ = i
		a0 = d
		a1 = u
		a2 = Qa
		a3 = 607
		a4 = iE
		a5 = iE
		a6 = wf
		a7 = iE
		a8 = iE
		a9 = bY
		ba = B
		bb = e
		bc = c
		goto c
	}
	Qb = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	Qc = m.G32
	if Qb == Qc {
		goto jw
	}
	wk = b + 52
	iF = 0
	e1 = bZ
	wl = -2147483648
jx:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iF
	Qd = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(Qd)+uint32(_consts[25])))
	if db != 0 {
		goto jy
	}
	ws = iF
	wt = e1
jz:
	as = 0
	Qe = m.G5
	g6 = i
	g7 = as
	g8 = as
	g9 = b
	ha = as
	hb = d
	hc = ws
	hd = t
	he = as
	hf = u
	hg = Qe
	hh = as
	hi = as
	hj = wt
	hk = 607
	hl = as
	hm = as
	hn = as
	ho = as
	hp = bY
	hq = B
	hr = e
	hs = c
	goto D
jw:
	lq = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	lr = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	wg = *(*int32)(unsafe.Add(a, uint32(lr)))
	if 1073741823 < wg {
		goto jA
	}
	*(*int32)(unsafe.Add(a, uint32(lr))) = wg + 1
jA:
	wh = *(*int32)(unsafe.Add(a, uint32(lq)))
	if 1073741823 < wh {
		goto jB
	}
	*(*int32)(unsafe.Add(a, uint32(lq))) = wh + 1
jB:
	wi = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < wi {
		goto dT
	}
	wj = wi + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = wj
	if wj != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
dT:
	wk = b + 48
	iF = lr
	e1 = lq
	wl = 1
	goto jx
jC:
	wu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < wu {
		goto dU
	}
	wv = wu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = wv
	if wv != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
dU:
	Qf = m.G1
	ww = *(*int32)(unsafe.Add(a, uint32(Qf)+uint32(_consts[27])))
	Qg = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	wx = *(*int32)(unsafe.Add(a, uint32(Qg)+76))
	if wx == 0 {
		goto jD
	}
	Qh = m.T0[wx].(func(*base.Module, int32, int32, int32) int32)(m, bu, ww, bY)
	a = m.M
	wy = Qh
jE:
	wz = 0
	Qj = m.G5
	if wz <= wy {
		goto jF
	}
	wG = Qj
	wH = 611
	wI = wz
jG:
	iG = 0
	aZ = i
	a0 = d
	a1 = bu
	a2 = wG
	a3 = wH
	a4 = iG
	a5 = iG
	a6 = wI
	a7 = iG
	a8 = iG
	a9 = bY
	ba = B
	bb = e
	bc = c
	goto c
jy:
	wm = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < wm {
		goto jH
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = wm + 1
jH:
	bu = m.Env.PyObject_Vectorcall(m, e1, wk, wl, db)
	a = m.M
	Fn4564(m, iF)
	a = m.M
	wn = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < wn {
		goto dV
	}
	wo = wn + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = wo
	if wo != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
dV:
	wp = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < wp {
		goto dW
	}
	wq = wp + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = wq
	if wq != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
dW:
	if bu != 0 {
		goto jC
	}
	wr = 0
	ws = wr
	wt = wr
	goto jz
jD:
	Qi = m.Env.PyObject_SetAttr(m, bu, ww, bY)
	a = m.M
	wy = Qi
	goto jE
jF:
	Qk = m.G5
	if cV != 1 {
		wF = Qk
		goto jI
	}
	Ql = m.G1
	wA = *(*int32)(unsafe.Add(a, uint32(Ql)+uint32(_consts[54])))
	Qm = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	wB = *(*int32)(unsafe.Add(a, uint32(Qm)+76))
	if wB == 0 {
		goto jJ
	}
	Qn = m.G5
	Qo = m.T0[wB].(func(*base.Module, int32, int32, int32) int32)(m, bu, wA, Qn)
	a = m.M
	wC = Qo
jK:
	wD = 0
	wE = m.G5
	if wC < wD {
		goto jL
	}
	wF = wE
jI:
	g = bu
	p = wF
	r = bY
	s = B
	goto N
jL:
	wG = wE
	wH = 615
	wI = wD
	goto jG
jJ:
	Qp = m.G5
	Qq = m.Env.PyObject_SetAttr(m, bu, wA, Qp)
	a = m.M
	wC = Qq
	goto jK
gs:
	if cV != 1 {
		goto jM
	}
	Qt = m.G1
	Qu = *(*int32)(unsafe.Add(a, uint32(Qt)+uint32(_consts[26])))
	if Qu == 0 {
		goto m
	}
	Qv = m.G1
	Qw = *(*int32)(unsafe.Add(a, uint32(Qv)+uint32(_consts[18])))
	Qx = m.G5
	b0 = Fn4602(m, Qw)
	a = m.M
	if b0 != 0 {
		goto jN
	}
	lA = 0
	DD = 622
	DE = Qx
	DF = lA
	DG = lA
	DH = lA
	goto bL
m:
	yh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < yh {
		goto jO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = yh + 1
jO:
	yi = m.G1
	RM = *(*int32)(unsafe.Add(a, uint32(yi)+uint32(_consts[0])))
	lE = *(*int32)(unsafe.Add(a, uint32(yi)+uint32(_consts[18])))
	RN = *(*int32)(unsafe.Add(a, uint32(lE)+12))
	gd = m.Env.X_PyDict_GetItem_KnownHash(m, RM, lE, RN)
	a = m.M
	if gd == 0 {
		goto jP
	}
	yj = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < yj {
		by = gd
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(gd))) = yj + 1
	by = gd
dX:
	RT = m.G1
	ym = *(*int32)(unsafe.Add(a, uint32(RT)+uint32(_consts[55])))
	RU = *(*int32)(unsafe.Add(a, uint32(by)+4))
	yn = *(*int32)(unsafe.Add(a, uint32(RU)+72))
	if yn == 0 {
		goto jQ
	}
	RV = m.T0[yn].(func(*base.Module, int32, int32) int32)(m, by, ym)
	a = m.M
	dj = RV
jR:
	RX = m.G5
	if dj != 0 {
		goto jS
	}
	Dt = by
	Du = RX
	Dv = 632
	goto bO
jM:
	Ri = m.G1
	Rj = *(*int32)(unsafe.Add(a, uint32(Ri)+uint32(_consts[18])))
	Rk = m.G5
	b2 = Fn4602(m, Rj)
	a = m.M
	if b2 != 0 {
		goto jT
	}
	dw = 627
	dx = Rk
	dy = 0
	goto j
jN:
	Qy = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(Qy)+uint32(_consts[46])))
	Qz = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	xo = *(*int32)(unsafe.Add(a, uint32(Qz)+72))
	if xo == 0 {
		goto jU
	}
	QA = m.T0[xo].(func(*base.Module, int32, int32) int32)(m, b0, xn)
	a = m.M
	dg = QA
jV:
	QC = m.G5
	if dg != 0 {
		goto jW
	}
	i7 = b0
	i8 = QC
	i9 = 622
	goto I
jU:
	QB = m.Env.PyObject_GetAttr(m, b0, xn)
	a = m.M
	dg = QB
	goto jV
jW:
	xp = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < xp {
		goto dY
	}
	xq = xp + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = xq
	if xq != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
dY:
	xr = m.Env.PyObject_IsInstance(m, g, dg)
	a = m.M
	QD = m.G5
	if xr == -1 {
		mQ = QD
		mR = dg
		mS = 622
		mT = 0
		goto aq
	}
	xs = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < xs {
		goto dZ
	}
	xt = xs + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = xt
	if xt != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
dZ:
	if xr != 0 {
		goto m
	}
	QE = m.G1
	xu = *(*int32)(unsafe.Add(a, uint32(QE)+uint32(_consts[30])))
	QF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	xv = *(*int32)(unsafe.Add(a, uint32(QF)+72))
	if xv == 0 {
		goto jX
	}
	QG = m.T0[xv].(func(*base.Module, int32, int32) int32)(m, g, xu)
	a = m.M
	bw = QG
jY:
	QI = m.G5
	if bw != 0 {
		goto jZ
	}
	dw = 623
	dx = QI
	dy = 0
	goto j
jX:
	QH = m.Env.PyObject_GetAttr(m, g, xu)
	a = m.M
	bw = QH
	goto jY
jZ:
	QJ = m.G1
	xw = *(*int32)(unsafe.Add(a, uint32(QJ)+uint32(_consts[31])))
	QK = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	xx = *(*int32)(unsafe.Add(a, uint32(QK)+72))
	if xx == 0 {
		goto j0
	}
	QL = m.T0[xx].(func(*base.Module, int32, int32) int32)(m, bw, xw)
	a = m.M
	J = QL
j1:
	QN = m.G5
	xy = 0
	if J != 0 {
		goto j2
	}
	mQ = QN
	mR = bw
	mS = 623
	mT = xy
	goto aq
j0:
	QM = m.Env.PyObject_GetAttr(m, bw, xw)
	a = m.M
	J = QM
	goto j1
j2:
	xz = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < xz {
		goto d0
	}
	xA = xz + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = xA
	if xA != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
d0:
	lB = *(*int32)(unsafe.Add(a, uint32(J)+4))
	QO = m.G15
	if lB != QO {
		goto j3
	}
	xB = *(*int32)(unsafe.Add(a, uint32(J)))
	if xB <= 1073741823 {
		goto j4
	}
	ac = J
aC:
	Q2 = m.G1
	iK = m.Env.PyObject_Repr(m, l0)
	a = m.M
	Q3 = *(*int32)(unsafe.Add(a, uint32(Q2)+uint32(_consts[20])))
	Q4 = m.G5
	if iK == 0 {
		DI = Q4
		goto bK
	}
	Q5 = *(*int32)(unsafe.Add(a, uint32(iK)+4))
	Q6 = m.G15
	if Q5 == Q6 {
		b1 = iK
		goto j5
	}
	Q7 = m.G5
	xE = Fn4926(m, iK, Q3)
	a = m.M
	if xE == 0 {
		DI = Q7
		goto bK
	}
	b1 = xE
j5:
	xF = m.G1
	Q8 = *(*int32)(unsafe.Add(a, uint32(xF)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q8
	Q9 = *(*int32)(unsafe.Add(a, uint32(xF)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q9
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	xG = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b1
	xH = *(*int32)(unsafe.Add(a, uint32(b1)+16))
	Ra = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	Rb = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	Rc = m.G5
	xI = 25
	xJ = 31
	xK = 2
	xL = 7
	ga = Fn4927(m, b+48, 4, Rb+Ra+29, xH<<(uint(xI)%32)>>(uint(xJ)%32)+int32(uint32(xH)>>(uint(xK)%32))&xL|(xG<<(uint(xI)%32)>>(uint(xJ)%32)+int32(uint32(xG)>>(uint(xK)%32))&xL))
	a = m.M
	if ga != 0 {
		goto j6
	}
	dh = 0
	dF = i
	dG = b1
	dH = d
	dI = dh
	dJ = dh
	dK = g
	dL = p
	dM = Rc
	dN = dh
	dO = ac
	dP = 623
	dQ = dh
	dR = dh
	dS = dh
	dT = dh
	dU = r
	dV = s
	dW = e
	dX = c
	goto t
d1:
	if 1073741823 < lC {
		ac = iJ
		goto aC
	}
	xD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = xD
	if xD != 0 {
		ac = iJ
		goto aC
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	ac = iJ
	goto aC
j3:
	QP = m.G11
	if lB != QP {
		goto j7
	}
	QQ = m.G11
	QR = *(*int32)(unsafe.Add(a, uint32(QQ)+44))
	QS = m.T0[QR].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	iI = QS
d2:
	Q0 = m.G5
	if iI != 0 {
		goto j8
	}
	i7 = J
	i8 = Q0
	i9 = 623
	goto I
j4:
	xC = xB + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = xC
	lC = xC
	iJ = J
	goto d1
j7:
	QT = m.G12
	if lB == QT {
		QU = m.G12
		QV = *(*int32)(unsafe.Add(a, uint32(QU)+44))
		QW = m.T0[QV].(func(*base.Module, int32) int32)(m, J)
		a = m.M
		iI = QW
		goto d2
	}
	QX = m.G1
	QY = *(*int32)(unsafe.Add(a, uint32(QX)+uint32(_consts[20])))
	QZ = m.Env.PyObject_Format(m, J, QY)
	a = m.M
	iI = QZ
	goto d2
j8:
	Q1 = *(*int32)(unsafe.Add(a, uint32(J)))
	lC = Q1
	iJ = iI
	goto d1
j6:
	xM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < xM {
		goto d3
	}
	xN = xM + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = xN
	if xN != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
d3:
	xO = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < xO {
		goto d4
	}
	xP = xO + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = xP
	if xP != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
d4:
	gb = 0
	Rd = m.G42
	Re = *(*int32)(unsafe.Add(a, uint32(Rd)))
	Fn4641(m, Re, ga, gb, gb)
	a = m.M
	xQ = *(*int32)(unsafe.Add(a, uint32(ga)))
	Rf = m.G5
	lD = 622
	if 1073741823 < xQ {
		dw = lD
		dx = Rf
		dy = gb
		goto j
	}
	xR = xQ + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = xR
	Rg = m.G5
	if xR != 0 {
		dw = lD
		dx = Rg
		dy = gb
		goto j
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
	Rh = m.G5
	dw = lD
	dx = Rh
	dy = gb
	goto j
jT:
	Rl = m.G1
	xS = *(*int32)(unsafe.Add(a, uint32(Rl)+uint32(_consts[58])))
	Rm = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	xT = *(*int32)(unsafe.Add(a, uint32(Rm)+72))
	if xT == 0 {
		goto j9
	}
	Rn = m.T0[xT].(func(*base.Module, int32, int32) int32)(m, b2, xS)
	a = m.M
	di = Rn
ka:
	Rp = m.G5
	if di != 0 {
		goto kb
	}
	Dy = b2
	Dz = Rp
	DA = 627
	DB = 0
	goto bM
j9:
	Ro = m.Env.PyObject_GetAttr(m, b2, xS)
	a = m.M
	di = Ro
	goto ka
kb:
	xU = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < xU {
		goto d5
	}
	xV = xU + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = xV
	if xV != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
d5:
	xW = m.Env.PyObject_IsInstance(m, g, di)
	a = m.M
	Rq = m.G5
	if xW == -1 {
		i7 = di
		i8 = Rq
		i9 = 627
		goto I
	}
	xX = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < xX {
		goto d6
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = xY
	if xY != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
d6:
	if xW == 0 {
		goto m
	}
	xZ = 0
	Rr = m.G1
	Rs = *(*int32)(unsafe.Add(a, uint32(Rr)+uint32(_consts[59])))
	x0 = m.G5
	gc = Fn4905(m, g, Rs, x0)
	a = m.M
	if gc == 0 {
		dw = 628
		dx = x0
		dy = xZ
		goto j
	}
	x1 = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < x1 {
		goto d7
	}
	x2 = x1 + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = x2
	if x2 != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
d7:
	Rt = m.G5
	if gc != Rt {
		goto m
	}
	Ru = m.G1
	Rv = *(*int32)(unsafe.Add(a, uint32(Ru)+uint32(_consts[18])))
	Rw = m.G5
	b3 = Fn4602(m, Rv)
	a = m.M
	if b3 == 0 {
		dw = 630
		dx = Rw
		dy = xZ
		goto j
	}
	Rx = m.G1
	x3 = *(*int32)(unsafe.Add(a, uint32(Rx)+uint32(_consts[60])))
	Ry = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	x4 = *(*int32)(unsafe.Add(a, uint32(Ry)+72))
	if x4 == 0 {
		goto kc
	}
	Rz = m.T0[x4].(func(*base.Module, int32, int32) int32)(m, b3, x3)
	a = m.M
	bx = Rz
kd:
	RB = m.G5
	if bx != 0 {
		goto ke
	}
	i7 = b3
	i8 = RB
	i9 = 630
	goto I
kc:
	RA = m.Env.PyObject_GetAttr(m, b3, x3)
	a = m.M
	bx = RA
	goto kd
ke:
	x5 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < x5 {
		goto d8
	}
	x6 = x5 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = x6
	if x6 != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
d8:
	RC = m.G1
	x7 = *(*int32)(unsafe.Add(a, uint32(RC)+uint32(_consts[61])))
	RD = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	x8 = *(*int32)(unsafe.Add(a, uint32(RD)+72))
	if x8 == 0 {
		goto kf
	}
	RE = m.T0[x8].(func(*base.Module, int32, int32) int32)(m, bx, x7)
	a = m.M
	b4 = RE
kg:
	RG = m.G5
	if b4 != 0 {
		goto kh
	}
	Dy = bx
	Dz = RG
	DA = 630
	DB = 0
	goto bM
kf:
	RF = m.Env.PyObject_GetAttr(m, bx, x7)
	a = m.M
	b4 = RF
	goto kg
kh:
	x9 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < x9 {
		goto d9
	}
	ya = x9 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = ya
	if ya != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
d9:
	RH = m.G1
	yb = *(*int32)(unsafe.Add(a, uint32(RH)+uint32(_consts[59])))
	RI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	yc = *(*int32)(unsafe.Add(a, uint32(RI)+76))
	if yc == 0 {
		goto ki
	}
	RJ = m.T0[yc].(func(*base.Module, int32, int32, int32) int32)(m, g, yb, b4)
	a = m.M
	yd = RJ
kj:
	ye = 0
	RL = m.G5
	if ye <= yd {
		goto kk
	}
	DJ = b4
	DK = RL
	DL = 630
	DM = ye
	goto bJ
ki:
	RK = m.Env.PyObject_SetAttr(m, g, yb, b4)
	a = m.M
	yd = RK
	goto kj
kk:
	yf = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < yf {
		goto m
	}
	yg = yf + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = yg
	if yg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	goto m
jP:
	yk = m.Env.PyErr_Occurred(m)
	a = m.M
	if yk == 0 {
		goto kl
	}
	RO = m.G8
	RP = *(*int32)(unsafe.Add(a, uint32(RO)))
	RQ = m.G5
	RR = m.Env.PyErr_GivenExceptionMatches(m, yk, RP)
	a = m.M
	if RR == 0 {
		Dw = RQ
		goto bN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
kl:
	RS = m.G5
	yl = Fn4614(m, lE)
	a = m.M
	if yl == 0 {
		Dw = RS
		goto bN
	}
	by = yl
	goto dX
jQ:
	RW = m.Env.PyObject_GetAttr(m, by, ym)
	a = m.M
	dj = RW
	goto jR
jS:
	yo = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < yo {
		goto ea
	}
	yp = yo + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = yp
	if yp != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
ea:
	yq = m.Env.PyObject_IsInstance(m, g, dj)
	a = m.M
	RY = m.G5
	if yq == -1 {
		zm = dj
		zn = RY
		zo = 632
		zp = 0
		goto b8
	}
	yr = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < yr {
		goto eb
	}
	ys = yr + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = ys
	if ys != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
eb:
	if yq == 0 {
		goto x
	}
	RZ = m.G1
	R0 = *(*int32)(unsafe.Add(a, uint32(RZ)+uint32(_consts[62])))
	R1 = m.G5
	yt = 633
	b5 = Fn4602(m, R0)
	a = m.M
	if b5 == 0 {
		Dr = yt
		Ds = R1
		goto bP
	}
	R2 = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	R3 = m.G32
	if R2 == R3 {
		goto km
	}
	ge = b5
	lH = 0
	yy = b + 52
	yz = -2147483648
kn:
	yA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = yA
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lH
	iL = Fn4603(m, ge, yy, yz, yA)
	a = m.M
	Fn4564(m, lH)
	a = m.M
	yB = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < yB {
		goto ec
	}
	yC = yB + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = yC
	if yC != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
ec:
	R4 = m.G5
	lI = 0
	if iL == lI {
		bG = yt
		bH = R4
		bI = lI
		goto e
	}
	yD = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < yD {
		goto ed
	}
	yE = yD + -1
	*(*int32)(unsafe.Add(a, uint32(iL))) = yE
	if yE != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, iL)
	a = m.M
ed:
	R5 = m.G1
	R6 = *(*int32)(unsafe.Add(a, uint32(R5)+uint32(_consts[63])))
	R7 = m.G5
	bz = Fn4602(m, R6)
	a = m.M
	if bz == 0 {
		Dp = R7
		Dq = lI
		goto bQ
	}
	R8 = m.G1
	yF = *(*int32)(unsafe.Add(a, uint32(R8)+uint32(_consts[15])))
	R9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	yG = *(*int32)(unsafe.Add(a, uint32(R9)+72))
	if yG == 0 {
		goto ko
	}
	Sa = m.T0[yG].(func(*base.Module, int32, int32) int32)(m, g, yF)
	a = m.M
	e3 = Sa
kp:
	Sc = m.G5
	if e3 != 0 {
		goto kq
	}
	Dt = bz
	Du = Sc
	Dv = 634
	goto bO
km:
	lF = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	lG = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	yu = *(*int32)(unsafe.Add(a, uint32(lG)))
	if 1073741823 < yu {
		goto kr
	}
	*(*int32)(unsafe.Add(a, uint32(lG))) = yu + 1
kr:
	yv = *(*int32)(unsafe.Add(a, uint32(lF)))
	if 1073741823 < yv {
		goto ks
	}
	*(*int32)(unsafe.Add(a, uint32(lF))) = yv + 1
ks:
	yw = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < yw {
		goto ee
	}
	yx = yw + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = yx
	if yx != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
ee:
	ge = lF
	lH = lG
	yy = b + 48
	yz = 1
	goto kn
ko:
	Sb = m.Env.PyObject_GetAttr(m, g, yF)
	a = m.M
	e3 = Sb
	goto kp
kq:
	Sd = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	Se = m.G32
	if Sd == Se {
		goto kt
	}
	gf = bz
	yL = b + 52
	lL = 0
	yM = -2147483647
ku:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lL
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e3
	at = Fn4603(m, gf, yL, yM, 0)
	a = m.M
	Fn4564(m, lL)
	a = m.M
	yN = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < yN {
		goto ef
	}
	yO = yN + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = yO
	if yO != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
ef:
	yP = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < yP {
		goto eg
	}
	yQ = yP + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = yQ
	if yQ != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
eg:
	Sf = m.G5
	lM = 0
	if at == lM {
		Dp = Sf
		Dq = lM
		goto bQ
	}
	Sg = m.G33
	if at == Sg {
		goto eh
	}
	Sh = m.G34
	if at == Sh {
		goto eh
	}
	Si = m.G5
	if at != Si {
		goto kv
	}
eh:
	Sj = m.G33
	y2 = base.B2i32(at == Sj)
	goto b9
kt:
	lJ = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	lK = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	yH = *(*int32)(unsafe.Add(a, uint32(lK)))
	if 1073741823 < yH {
		goto kw
	}
	*(*int32)(unsafe.Add(a, uint32(lK))) = yH + 1
kw:
	yI = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if 1073741823 < yI {
		goto kx
	}
	*(*int32)(unsafe.Add(a, uint32(lJ))) = yI + 1
kx:
	yJ = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < yJ {
		goto ei
	}
	yK = yJ + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = yK
	if yK != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
ei:
	gf = lJ
	yL = b + 48
	lL = lK
	yM = 2
	goto ku
kv:
	yR = 0
	yS = m.Env.PyObject_IsTrue(m, at)
	a = m.M
	Sk = m.G5
	if yR <= yS {
		y2 = yS
		goto b9
	}
	yT = at
	yU = g
	yV = p
	yW = yR
	yX = Sk
	yY = 634
	yZ = c
	y0 = r
	y1 = s
	goto cb
gn:
	Sr = m.Env.PyObject_GetAttr(m, g, y6)
	a = m.M
	e4 = Sr
	goto gp
gq:
	St = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	Su = m.G32
	if St == Su {
		goto ky
	}
	gg = bA
	zc = b + 52
	lQ = 0
	zd = -2147483647
kz:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lQ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e4
	dk = Fn4603(m, gg, zc, zd, 0)
	a = m.M
	Fn4564(m, lQ)
	a = m.M
	ze = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < ze {
		goto ej
	}
	zf = ze + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = zf
	if zf != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
ej:
	zg = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < zg {
		goto ek
	}
	zh = zg + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = zh
	if zh != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
ek:
	Sv = m.G5
	if dk == 0 {
		Dr = y5
		Ds = Sv
		goto bP
	}
	Sw = m.G1
	zi = *(*int32)(unsafe.Add(a, uint32(Sw)+uint32(_consts[15])))
	Sx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	zj = *(*int32)(unsafe.Add(a, uint32(Sx)+76))
	if zj == 0 {
		goto kA
	}
	Sy = m.T0[zj].(func(*base.Module, int32, int32, int32) int32)(m, g, zi, dk)
	a = m.M
	zk = Sy
kB:
	zl = 0
	SA = m.G5
	if zl <= zk {
		goto gm
	}
	zm = dk
	zn = SA
	zo = 635
	zp = zl
	goto b8
ky:
	lO = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	lP = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	y8 = *(*int32)(unsafe.Add(a, uint32(lP)))
	if 1073741823 < y8 {
		goto kC
	}
	*(*int32)(unsafe.Add(a, uint32(lP))) = y8 + 1
kC:
	y9 = *(*int32)(unsafe.Add(a, uint32(lO)))
	if 1073741823 < y9 {
		goto kD
	}
	*(*int32)(unsafe.Add(a, uint32(lO))) = y9 + 1
kD:
	za = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < za {
		goto el
	}
	zb = za + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = zb
	if zb != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
el:
	gg = lO
	zc = b + 48
	lQ = lP
	zd = 2
	goto kz
kA:
	Sz = m.Env.PyObject_SetAttr(m, g, zi, dk)
	a = m.M
	zk = Sz
	goto kB
gj:
	SE = m.Env.PyObject_GetAttr(m, g, zs)
	a = m.M
	h = SE
	goto gk
gl:
	SG = m.G1
	SH = *(*int32)(unsafe.Add(a, uint32(SG)+uint32(_consts[18])))
	SI = m.G5
	b6 = Fn4602(m, SH)
	a = m.M
	if b6 == 0 {
		bG = 640
		bH = SI
		bI = h
		goto e
	}
	SJ = m.G1
	zu = *(*int32)(unsafe.Add(a, uint32(SJ)+uint32(_consts[46])))
	SK = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	zv = *(*int32)(unsafe.Add(a, uint32(SK)+72))
	if zv == 0 {
		goto kE
	}
	SL = m.T0[zv].(func(*base.Module, int32, int32) int32)(m, b6, zu)
	a = m.M
	dl = SL
kF:
	SN = m.G5
	if dl != 0 {
		goto kG
	}
	Dl = b6
	Dm = SN
	Dn = 640
	Do = 0
	goto bR
kE:
	SM = m.Env.PyObject_GetAttr(m, b6, zu)
	a = m.M
	dl = SM
	goto kF
kG:
	zw = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < zw {
		goto em
	}
	zx = zw + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = zx
	if zx != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
em:
	zy = m.Env.PyObject_IsInstance(m, g, dl)
	a = m.M
	SO = m.G5
	if zy == -1 {
		iN = dl
		iO = SO
		iP = 640
		iQ = 0
		goto M
	}
	zz = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < zz {
		goto en
	}
	zA = zz + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = zA
	if zA != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
en:
	if zy == 0 {
		f = g
		j = 0
		goto h
	}
	SP = m.G1
	SQ = *(*int32)(unsafe.Add(a, uint32(SP)+uint32(_consts[64])))
	SR = m.G5
	e6 = Fn4602(m, SQ)
	a = m.M
	if e6 == 0 {
		bG = 641
		bH = SR
		bI = h
		goto e
	}
	zB = m.Env.PyObject_IsInstance(m, h, e6)
	a = m.M
	SS = m.G5
	if zB == -1 {
		iN = e6
		iO = SS
		iP = 641
		iQ = 0
		goto M
	}
	zC = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < zC {
		goto eo
	}
	zD = zC + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = zD
	if zD != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
eo:
	if zB == 0 {
		f = g
		j = 0
		goto h
	}
	ST = m.G1
	zE = *(*int32)(unsafe.Add(a, uint32(ST)+uint32(_consts[65])))
	SU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	zF = *(*int32)(unsafe.Add(a, uint32(SU)+72))
	if zF == 0 {
		goto kH
	}
	SV = m.T0[zF].(func(*base.Module, int32, int32) int32)(m, h, zE)
	a = m.M
	dm = SV
kI:
	SX = m.G5
	if dm != 0 {
		goto kJ
	}
	bG = 642
	bH = SX
	bI = h
	goto e
kH:
	SW = m.Env.PyObject_GetAttr(m, h, zE)
	a = m.M
	dm = SW
	goto kI
kJ:
	SY = m.G5
	au = Fn4934(m, dm)
	a = m.M
	if au == 0 {
		iN = dm
		iO = SY
		iP = 642
		iQ = 0
		goto M
	}
	zG = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < zG {
		goto ep
	}
	zH = zG + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = zH
	if zH != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
ep:
	SZ = m.G5
	lS = 0
	S0 = m.G0
	gh = S0 - 16
	m.G0 = gh
	S1 = int32(*(*uint8)(unsafe.Add(a, uint32(au)+60)))
	S2 = 1
	*(*uint8)(unsafe.Add(a, uint32(au)+60)) = uint8(S2)
	*(*int32)(unsafe.Add(a, uint32(gh)+12)) = lS
	if S1 == lS {
		goto kK
	}
	Fn4624(m, au)
	a = m.M
	ad = lS
kL:
	m.G0 = gh + 16
	if ad == 0 {
		Dl = au
		Dm = SZ
		Dn = 642
		Do = 0
		goto bR
	}
	zJ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < zJ {
		goto eq
	}
	zK = zJ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = zK
	if zK != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
eq:
	S6 = m.G33
	if ad == S6 {
		goto er
	}
	S7 = m.G34
	if ad == S7 {
		goto er
	}
	S8 = m.G5
	if ad != S8 {
		goto kM
	}
er:
	S9 = m.G33
	z0 = base.B2i32(ad == S9)
	goto b5
kK:
	S3 = m.G5
	zI = 0
	S4 = Fn4627(m, au, S3, gh+12, zI)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(au)+60)) = uint8(zI)
	S5 = *(*int32)(unsafe.Add(a, uint32(gh)+12))
	ad = S5
	goto kL
kM:
	zL = 0
	zM = m.Env.PyObject_IsTrue(m, ad)
	a = m.M
	Ta = m.G5
	if zL <= zM {
		z0 = zM
		goto b5
	}
	zN = 0
	zO = ad
	zP = zL
	zQ = g
	zR = p
	zS = Ta
	zT = zN
	zU = 642
	zV = zN
	zW = h
	zX = c
	zY = r
	zZ = s
	goto b7
gi:
	Tb = m.G1
	Tc = *(*int32)(unsafe.Add(a, uint32(Tb)+uint32(_consts[66])))
	Td = m.G5
	av = Fn4602(m, Tc)
	a = m.M
	if av == 0 {
		Dk = Td
		goto bS
	}
	Te = m.G5
	Tf = m.G15
	Tg = m.G22
	e7 = Fn4922(m, Tg, Tf)
	a = m.M
	if e7 == 0 {
		z3 = 0
		i1 = g
		i2 = Te
		i3 = z3
		i4 = av
		i5 = 644
		i6 = z3
		goto J
	}
	Th = m.G1
	z4 = *(*int32)(unsafe.Add(a, uint32(Th)+uint32(_consts[65])))
	Ti = *(*int32)(unsafe.Add(a, uint32(h)+4))
	z5 = *(*int32)(unsafe.Add(a, uint32(Ti)+72))
	if z5 == 0 {
		goto kN
	}
	Tj = m.T0[z5].(func(*base.Module, int32, int32) int32)(m, h, z4)
	a = m.M
	e8 = Tj
kO:
	Tl = m.G5
	if e8 != 0 {
		goto kP
	}
	gj = 0
	dF = i
	dG = e7
	dH = d
	dI = gj
	dJ = gj
	dK = g
	dL = p
	dM = Tl
	dN = gj
	dO = av
	dP = 644
	dQ = gj
	dR = gj
	dS = h
	dT = c
	dU = r
	dV = s
	dW = e
	dX = c
	goto t
kN:
	Tk = m.Env.PyObject_GetAttr(m, h, z4)
	a = m.M
	e8 = Tk
	goto kO
kP:
	Tm = *(*int32)(unsafe.Add(a, uint32(av)+4))
	Tn = m.G32
	if Tm == Tn {
		goto kQ
	}
	Aa = b + 52
	gk = av
	lV = 0
	Ab = -2147483646
kR:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e8
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lV
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e7
	S = Fn4603(m, gk, Aa, Ab, 0)
	a = m.M
	Fn4564(m, lV)
	a = m.M
	Ac = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < Ac {
		goto es
	}
	Ad = Ac + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = Ad
	if Ad != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
es:
	Ae = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < Ae {
		goto et
	}
	Af = Ae + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = Af
	if Af != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
et:
	Ag = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < Ag {
		goto eu
	}
	Ah = Ag + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = Ah
	if Ah != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
eu:
	To = m.G5
	if S == 0 {
		Dk = To
		goto bS
	}
	Ai = *(*int32)(unsafe.Add(a, uint32(S)+4))
	Tp = m.G22
	if Ai == Tp {
		goto kS
	}
	Tq = m.G16
	if Ai != Tq {
		goto kT
	}
kS:
	Aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if Aj <= 1073741823 {
		goto kU
	}
	iU = 0
	E = S
	gl = 0
	goto K
kQ:
	lT = *(*int32)(unsafe.Add(a, uint32(av)+8))
	lU = *(*int32)(unsafe.Add(a, uint32(av)+12))
	z6 = *(*int32)(unsafe.Add(a, uint32(lU)))
	if 1073741823 < z6 {
		goto kV
	}
	*(*int32)(unsafe.Add(a, uint32(lU))) = z6 + 1
kV:
	z7 = *(*int32)(unsafe.Add(a, uint32(lT)))
	if 1073741823 < z7 {
		goto kW
	}
	*(*int32)(unsafe.Add(a, uint32(lT))) = z7 + 1
kW:
	z8 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < z8 {
		goto ev
	}
	z9 = z8 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = z9
	if z9 != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ev:
	Aa = b + 48
	gk = lT
	lV = lU
	Ab = 3
	goto kR
kT:
	Tr = m.G5
	Am = 0
	An = 644
	iM = m.Env.PyObject_GetIter(m, S)
	a = m.M
	if iM != 0 {
		goto gg
	}
	iN = S
	iO = Tr
	iP = An
	iQ = Am
	goto M
kU:
	Ak = Aj + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = Ak
	Al = 0
	iR = Al
	lW = Ak
	iS = S
	iT = Al
	goto b4
gh:
	Tu = *(*int32)(unsafe.Add(a, uint32(S)))
	iR = -1
	lW = Tu
	iS = iM
	iT = Ao
	goto b4
ew:
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	f = AQ
	j = AR
	goto h
kX:
	AJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < AJ {
		goto ex
	}
	AK = AJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = AK
	if AK != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ex:
	TJ = m.G1
	AL = *(*int32)(unsafe.Add(a, uint32(TJ)+uint32(_consts[13])))
	TK = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	AM = *(*int32)(unsafe.Add(a, uint32(TK)+76))
	if AM == 0 {
		goto kY
	}
	TL = m.T0[AM].(func(*base.Module, int32, int32, int32) int32)(m, b8, AL, aw)
	a = m.M
	AN = TL
kZ:
	TN = m.G5
	if 0 <= AN {
		goto k0
	}
	el = i
	em = b
	en = d
	eo = t
	ep = b8
	eq = p
	er = TN
	es = 0
	et = E
	eu = 649
	ev = aw
	ew = h
	ex = c
	ey = r
	ez = s
	eA = e
	eB = c
	goto s
k1:
	TD = m.G1
	TE = *(*int32)(unsafe.Add(a, uint32(TD)+uint32(_consts[67])))
	TF = m.G5
	AC = 648
	b7 = Fn4602(m, TE)
	a = m.M
	if b7 == 0 {
		l7 = TF
		l8 = AC
		goto b3
	}
	TG = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	TH = m.G32
	if TG == TH {
		goto k2
	}
	do = b7
	gp = 0
	iV = -2147483647
	iW = b + 52
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gp
	b8 = Fn4603(m, do, iW, iV, 0)
	a = m.M
	Fn4564(m, gp)
	a = m.M
	AH = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < AH {
		goto ey
	}
	AI = AH + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = AI
	if AI != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
ey:
	TI = m.G5
	if b8 != 0 {
		goto kX
	}
	l7 = TI
	l8 = AC
	goto b3
L:
	Aw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Aw {
		f = g
		j = bC
		goto h
	}
	Ax = Aw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = Ax
	if Ax == 0 {
		AQ = g
		AR = bC
		goto ew
	}
	f = g
	j = bC
	goto h
gc:
	Au = m.T0[gl].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if Au != 0 {
		Ay = dn
		aw = Au
		goto ge
	}
	Av = m.Env.PyErr_Occurred(m)
	a = m.M
	if Av == 0 {
		goto L
	}
	Ty = m.G37
	Tz = *(*int32)(unsafe.Add(a, uint32(Ty)))
	TA = m.G5
	TB = Fn4642(m, Av, Tz)
	a = m.M
	if TB != 0 {
		goto k3
	}
	Da = g
	Db = TA
	Dc = E
	Dd = 644
	De = bC
	goto bU
b1:
	*(*int32)(unsafe.Add(a, uint32(lZ))) = At + 1
	l4 = lZ
	goto b2
gd:
	if Aq <= dn {
		goto L
	}
	lY = *(*int32)(unsafe.Add(a, uint32(E+16+dn<<2)))
	As = *(*int32)(unsafe.Add(a, uint32(lY)))
	if 1073741823 < As {
		l4 = lY
		goto b2
	}
	At = As
	lZ = lY
	goto b1
k3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
gf:
	if AB != 1 {
		dn = Ay
		bC = aw
		goto gb
	}
	goto k1
k2:
	gm = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	gn = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	AD = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < AD {
		goto k4
	}
	*(*int32)(unsafe.Add(a, uint32(gn))) = AD + 1
k4:
	AE = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < AE {
		goto k5
	}
	*(*int32)(unsafe.Add(a, uint32(gm))) = AE + 1
k5:
	l5 = 2
	l6 = b + 48
	AF = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < AF {
		do = gm
		gp = gn
		iV = l5
		iW = l6
		goto aD
	}
	AG = AF + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = AG
	if AG != 0 {
		do = gm
		gp = gn
		iV = l5
		iW = l6
		goto aD
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	do = gm
	gp = gn
	iV = l5
	iW = l6
	goto aD
kY:
	TM = m.Env.PyObject_SetAttr(m, b8, AL, aw)
	a = m.M
	AN = TM
	goto kZ
k0:
	AO = *(*int32)(unsafe.Add(a, uint32(E)))
	if !(AO <= 1073741823) {
		f = b8
		j = aw
		goto h
	}
	AP = AO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = AP
	if AP != 0 {
		f = b8
		j = aw
		goto h
	}
	AQ = b8
	AR = aw
	goto ew
f2:
	TR = m.Env.PyObject_GetAttr(m, f, AS)
	a = m.M
	ae = TR
	goto f3
bV:
	v = f
	w = 651
	x = C9
	y = 0
	z = j
	A = h
	goto a
f4:
	AU = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	TX = m.G5
	if 0 <= AU {
		AV = AU
		goto f5
	}
	cC = i
	cD = b
	cE = d
	cF = t
	cG = f
	cH = p
	cI = TX
	cJ = 0
	cK = ae
	cL = 651
	cM = j
	cN = h
	cO = c
	cP = r
	cQ = s
	cR = e
	cS = c
	goto i
r:
	Uo = m.G1
	Bd = *(*int32)(unsafe.Add(a, uint32(Uo)+uint32(_consts[10])))
	Up = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Be = *(*int32)(unsafe.Add(a, uint32(Up)+76))
	if Be == 0 {
		goto k6
	}
	Uq = m.T0[Be].(func(*base.Module, int32, int32, int32) int32)(m, f, Bd, k)
	a = m.M
	Bf = Uq
k7:
	Us = m.G5
	if 0 <= Bf {
		goto k8
	}
	v = f
	w = 655
	x = Us
	y = k
	z = j
	A = h
	goto a
bY:
	Ue = m.G1
	A7 = *(*int32)(unsafe.Add(a, uint32(Ue)+uint32(_consts[10])))
	Uf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	A8 = *(*int32)(unsafe.Add(a, uint32(Uf)+72))
	if A8 == 0 {
		goto k9
	}
	Ug = m.T0[A8].(func(*base.Module, int32, int32) int32)(m, f, A7)
	a = m.M
	H = Ug
la:
	Ui = m.G5
	if H != 0 {
		goto lb
	}
	v = f
	w = 654
	x = Ui
	y = 0
	z = j
	A = h
	goto a
f6:
	AZ = m.Env.PyObject_IsTrue(m, ax)
	a = m.M
	T5 = m.G5
	if 0 <= AZ {
		A0 = AZ
		goto f7
	}
	cC = i
	cD = b
	cE = d
	cF = t
	cG = f
	cH = p
	cI = T5
	cJ = 0
	cK = ax
	cL = 651
	cM = j
	cN = h
	cO = c
	cP = r
	cQ = s
	cR = e
	cS = c
	goto i
f8:
	T9 = m.Env.PyObject_GetAttr(m, l0, A3)
	a = m.M
	dp = T9
	goto f9
ga:
	Ub = m.G1
	Uc = *(*int32)(unsafe.Add(a, uint32(Ub)+uint32(_consts[68])))
	Ud = m.G5
	iX = Fn4645(m, dp, Uc, 0)
	a = m.M
	if iX == 0 {
		Da = f
		Db = Ud
		Dc = dp
		Dd = 652
		De = j
		goto bU
	}
	A5 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if !(A5 <= 1073741823) {
		k = iX
		goto r
	}
	A6 = A5 + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = A6
	if A6 != 0 {
		k = iX
		goto r
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
	k = iX
	goto r
k9:
	Uh = m.Env.PyObject_GetAttr(m, f, A7)
	a = m.M
	H = Uh
	goto la
lb:
	Uj = m.G33
	if H == Uj {
		goto ez
	}
	Uk = m.G34
	if H == Uk {
		goto ez
	}
	Ul = m.G5
	if H != Ul {
		goto lc
	}
ez:
	Um = m.G33
	Ba = base.B2i32(H == Um)
ld:
	dq = *(*int32)(unsafe.Add(a, uint32(H)))
	if Ba != 0 {
		goto le
	}
	if 1073741823 < dq {
		goto eA
	}
	Bb = dq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = Bb
	if Bb != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
eA:
	Bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Bc {
		k = l0
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Bc + 1
	k = l0
	goto r
lc:
	A9 = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	Un = m.G5
	if 0 <= A9 {
		Ba = A9
		goto ld
	}
	cC = i
	cD = b
	cE = d
	cF = t
	cG = f
	cH = p
	cI = Un
	cJ = 0
	cK = H
	cL = 654
	cM = j
	cN = h
	cO = c
	cP = r
	cQ = s
	cR = e
	cS = c
	goto i
le:
	if 1073741823 < dq {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dq + 1
	if dq == 1073741823 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dq
	if dq != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aE:
	k = H
	goto r
k6:
	Ur = m.Env.PyObject_SetAttr(m, f, Bd, k)
	a = m.M
	Bf = Ur
	goto k7
k8:
	Ut = m.G1
	Uu = *(*int32)(unsafe.Add(a, uint32(Ut)+uint32(_consts[69])))
	Uv = m.G5
	bD = Fn4602(m, Uu)
	a = m.M
	if bD == 0 {
		v = f
		w = 656
		x = Uv
		y = k
		z = j
		A = h
		goto a
	}
	Uw = m.G1
	Bg = *(*int32)(unsafe.Add(a, uint32(Uw)+uint32(_consts[27])))
	Ux = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Bh = *(*int32)(unsafe.Add(a, uint32(Ux)+72))
	if Bh == 0 {
		goto lf
	}
	Uy = m.T0[Bh].(func(*base.Module, int32, int32) int32)(m, f, Bg)
	a = m.M
	dr = Uy
lg:
	UA = m.G5
	if dr != 0 {
		goto lh
	}
	nz = bD
	nA = d
	nB = 0
	nC = f
	nD = p
	nE = UA
	nF = k
	nG = 659
	nH = j
	nI = h
	nJ = c
	nK = r
	nL = s
	nM = e
	nN = c
	goto ag
lf:
	Uz = m.Env.PyObject_GetAttr(m, f, Bg)
	a = m.M
	dr = Uz
	goto lg
lh:
	UB = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	UC = m.G32
	if UB == UC {
		goto li
	}
	e9 = bD
	iY = 0
	Bm = b + 48 | 4
	Bn = -2147483648
lj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dr
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iY
	UD = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(UD)+uint32(_consts[70])))
	if ds != 0 {
		goto lk
	}
	Bv = e9
	Bw = iY
	Bx = dr
ll:
	UE = m.G5
	mX = Bv
	mY = 0
	mZ = f
	m0 = UE
	m1 = k
	m2 = Bw
	m3 = 656
	m4 = Bx
	m5 = j
	m6 = h
	m7 = c
	goto ap
li:
	l9 = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	ma = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	Bi = *(*int32)(unsafe.Add(a, uint32(ma)))
	if 1073741823 < Bi {
		goto lm
	}
	*(*int32)(unsafe.Add(a, uint32(ma))) = Bi + 1
lm:
	Bj = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 1073741823 < Bj {
		goto ln
	}
	*(*int32)(unsafe.Add(a, uint32(l9))) = Bj + 1
ln:
	Bk = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < Bk {
		goto eB
	}
	Bl = Bk + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = Bl
	if Bl != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
eB:
	e9 = l9
	iY = ma
	Bm = b + 48
	Bn = 1
	goto lj
lo:
	UF = m.G5
	By = *(*int32)(unsafe.Add(a, uint32(UF)))
	if 1073741823 < By {
		goto eC
	}
	UG = m.G5
	Bz = By + -1
	*(*int32)(unsafe.Add(a, uint32(UG))) = Bz
	if Bz != 0 {
		goto eC
	}
	UH = m.G5
	m.Env.X_Py_Dealloc(m, UH)
	a = m.M
eC:
	if cV != 1 {
		goto lp
	}
	UI = m.G1
	UJ = *(*int32)(unsafe.Add(a, uint32(UI)+uint32(_consts[26])))
	if UJ != 0 {
		goto lq
	}
	af = f
	T = n
	ag = k
	ah = j
	ai = h
	aj = c
	goto d
lk:
	Bo = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < Bo {
		goto lr
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = Bo + 1
lr:
	n = m.Env.PyObject_Vectorcall(m, e9, Bm, Bn, ds)
	a = m.M
	Fn4564(m, iY)
	a = m.M
	Bp = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < Bp {
		goto eD
	}
	Bq = Bp + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = Bq
	if Bq != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
eD:
	Br = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < Br {
		goto eE
	}
	Bs = Br + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = Bs
	if Bs != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
eE:
	Bt = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < Bt {
		goto eF
	}
	Bu = Bt + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = Bu
	if Bu != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
eF:
	if n != 0 {
		goto lo
	}
	mb = 0
	Bv = mb
	Bw = mb
	Bx = mb
	goto ll
eG:
	C6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < C6 {
		goto eH
	}
	C7 = C6 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = C7
	if C7 != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
eH:
	if C5 == 0 {
		goto ls
	}
	af = f
	T = n
	ag = k
	ah = j
	ai = h
	aj = c
	goto d
aF:
	gu = 0
	ms = gu
	mt = gu
	mu = gu
	mv = mp
	mw = gu
	mx = f
	my = n
	mz = k
	mA = gu
	mB = mq
	mC = mr
	mD = j
	mE = h
	goto as
lp:
	UT = m.G1
	UU = *(*int32)(unsafe.Add(a, uint32(UT)+uint32(_consts[18])))
	ca = Fn4602(m, UU)
	a = m.M
	if ca != 0 {
		goto lt
	}
	v = f
	w = 667
	x = n
	y = k
	z = j
	A = h
	goto a
lq:
	BA = 664
	UK = m.G1
	UL = *(*int32)(unsafe.Add(a, uint32(UK)+uint32(_consts[71])))
	b9 = Fn4602(m, UL)
	a = m.M
	if b9 == 0 {
		v = f
		w = BA
		x = n
		y = k
		z = j
		A = h
		goto a
	}
	UM = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	UN = m.G32
	if UM == UN {
		goto lu
	}
	iZ = 0
	BF = -2147483648
	BG = b + 52
	fa = b9
lv:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iZ
	UO = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(UO)+uint32(_consts[72])))
	if dt == 0 {
		BN = iZ
		BO = fa
		goto lw
	}
	BH = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < BH {
		goto lx
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = BH + 1
lx:
	ay = m.Env.PyObject_Vectorcall(m, fa, BG, BF, dt)
	a = m.M
	Fn4564(m, iZ)
	a = m.M
	BI = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < BI {
		goto eI
	}
	BJ = BI + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = BJ
	if BJ != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
eI:
	BK = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < BK {
		goto eJ
	}
	BL = BK + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = BL
	if BL != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
eJ:
	if ay != 0 {
		goto ly
	}
	BM = 0
	BN = BM
	BO = BM
lw:
	BP = 0
	mX = BN
	mY = BO
	mZ = f
	m0 = n
	m1 = k
	m2 = BP
	m3 = 664
	m4 = BP
	m5 = j
	m6 = h
	m7 = c
	goto ap
lu:
	mc = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	md = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	BB = *(*int32)(unsafe.Add(a, uint32(md)))
	if 1073741823 < BB {
		goto lz
	}
	*(*int32)(unsafe.Add(a, uint32(md))) = BB + 1
lz:
	BC = *(*int32)(unsafe.Add(a, uint32(mc)))
	if 1073741823 < BC {
		goto lA
	}
	*(*int32)(unsafe.Add(a, uint32(mc))) = BC + 1
lA:
	BD = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < BD {
		goto eK
	}
	BE = BD + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = BE
	if BE != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
eK:
	iZ = md
	BF = 1
	BG = b + 48
	fa = mc
	goto lv
ly:
	UP = m.G33
	if ay == UP {
		goto eL
	}
	UQ = m.G34
	if ay == UQ {
		goto eL
	}
	UR = m.G5
	if ay != UR {
		goto lB
	}
eL:
	US = m.G33
	C5 = base.B2i32(ay == US)
	goto eG
lB:
	BQ = 0
	BR = m.Env.PyObject_IsTrue(m, ay)
	a = m.M
	if BQ <= BR {
		C5 = BR
		goto eG
	}
	mp = ay
	mq = 664
	mr = BQ
	goto aF
lt:
	UV = m.G1
	BS = *(*int32)(unsafe.Add(a, uint32(UV)+uint32(_consts[53])))
	UW = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	BT = *(*int32)(unsafe.Add(a, uint32(UW)+72))
	if BT == 0 {
		goto lC
	}
	UX = m.T0[BT].(func(*base.Module, int32, int32) int32)(m, ca, BS)
	a = m.M
	du = UX
lD:
	if du != 0 {
		goto lE
	}
	mp = ca
	mq = 667
	mr = 0
	goto aF
lC:
	UY = m.Env.PyObject_GetAttr(m, ca, BS)
	a = m.M
	du = UY
	goto lD
lE:
	BU = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < BU {
		goto eM
	}
	BV = BU + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = BV
	if BV != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
eM:
	BW = m.Env.PyObject_IsInstance(m, f, du)
	a = m.M
	if BW != -1 {
		goto lF
	}
	C2 = du
	C3 = 667
	C4 = 0
lG:
	mo = 0
	mF = mo
	mG = C2
	mH = f
	mI = mo
	mJ = n
	mK = k
	mL = mo
	mM = C3
	mN = C4
	mO = j
	mP = h
	goto ar
lF:
	BX = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < BX {
		goto eN
	}
	BY = BX + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = BY
	if BY != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
eN:
	UZ = m.G1
	if BW == 0 {
		af = f
		T = n
		ag = k
		ah = j
		ai = h
		aj = c
		goto d
	}
	U0 = *(*int32)(unsafe.Add(a, uint32(UZ)+uint32(_consts[26])))
	if U0 == 0 {
		af = f
		T = n
		ag = k
		ah = j
		ai = h
		aj = c
		goto d
	}
	BZ = 669
	U1 = m.G1
	U2 = *(*int32)(unsafe.Add(a, uint32(U1)+uint32(_consts[71])))
	cb = Fn4602(m, U2)
	a = m.M
	if cb == 0 {
		v = f
		w = BZ
		x = n
		y = k
		z = j
		A = h
		goto a
	}
	U3 = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	U4 = m.G32
	if U3 == U4 {
		goto lH
	}
	gq = cb
	mg = 0
	B4 = b + 52
	B5 = -2147483647
lI:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mg
	az = Fn4603(m, gq, B4, B5, 0)
	a = m.M
	Fn4564(m, mg)
	a = m.M
	B6 = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < B6 {
		goto eO
	}
	B7 = B6 + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = B7
	if B7 != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
eO:
	if az == 0 {
		v = f
		w = BZ
		x = n
		y = k
		z = j
		A = h
		goto a
	}
	U5 = m.G33
	if az == U5 {
		goto eP
	}
	U6 = m.G34
	if az == U6 {
		goto eP
	}
	U7 = m.G5
	if az != U7 {
		goto lJ
	}
eP:
	U8 = m.G33
	Ca = base.B2i32(az == U8)
lK:
	Cb = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < Cb {
		goto eQ
	}
	Cc = Cb + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = Cc
	if Cc != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
eQ:
	if Ca == 0 {
		goto lL
	}
	af = f
	T = n
	ag = k
	ah = j
	ai = h
	aj = c
	goto d
lH:
	me = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	mf = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	B0 = *(*int32)(unsafe.Add(a, uint32(mf)))
	if 1073741823 < B0 {
		goto lM
	}
	*(*int32)(unsafe.Add(a, uint32(mf))) = B0 + 1
lM:
	B1 = *(*int32)(unsafe.Add(a, uint32(me)))
	if 1073741823 < B1 {
		goto lN
	}
	*(*int32)(unsafe.Add(a, uint32(me))) = B1 + 1
lN:
	B2 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < B2 {
		goto eR
	}
	B3 = B2 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = B3
	if B3 != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
eR:
	gq = me
	mg = mf
	B4 = b + 48
	B5 = 2
	goto lI
eS:
	nj = d
	nk = CZ
	nl = f
	nm = p
	nn = C0
	no = n
	np = k
	nq = C1
	nr = j
	ns = h
	nt = c
	nu = r
	nv = s
	nw = e
	goto ah
lJ:
	B8 = 0
	B9 = m.Env.PyObject_IsTrue(m, az)
	a = m.M
	if B8 <= B9 {
		Ca = B9
		goto lK
	}
	CZ = az
	C0 = B8
	C1 = 669
	goto eS
lL:
	U9 = m.G1
	Va = *(*int32)(unsafe.Add(a, uint32(U9)+uint32(_consts[73])))
	aA = Fn4602(m, Va)
	a = m.M
	if aA == 0 {
		goto eT
	}
	Vb = m.G1
	Cd = *(*int32)(unsafe.Add(a, uint32(Vb)+uint32(_consts[74])))
	Vc = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Ce = *(*int32)(unsafe.Add(a, uint32(Vc)+72))
	if Ce == 0 {
		goto lO
	}
	Vd = m.T0[Ce].(func(*base.Module, int32, int32) int32)(m, n, Cd)
	a = m.M
	bE = Vd
lP:
	if bE != 0 {
		goto lQ
	}
	mp = aA
	mq = 670
	mr = 0
	goto aF
eT:
	v = f
	w = 670
	x = n
	y = k
	z = j
	A = h
	goto a
lO:
	Ve = m.Env.PyObject_GetAttr(m, n, Cd)
	a = m.M
	bE = Ve
	goto lP
lQ:
	Vf = m.G1
	Cf = *(*int32)(unsafe.Add(a, uint32(Vf)+uint32(_consts[15])))
	Vg = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	Cg = *(*int32)(unsafe.Add(a, uint32(Vg)+72))
	if Cg == 0 {
		goto lR
	}
	Vh = m.T0[Cg].(func(*base.Module, int32, int32) int32)(m, bE, Cf)
	a = m.M
	fb = Vh
lS:
	if fb != 0 {
		goto lT
	}
	G4 = bE
	G6 = d
	G7 = aA
	G9 = 0
	Ha = f
	Hb = p
	Hc = n
	Hd = k
	He = 670
	Hf = j
	Hg = h
	Hh = c
	Hi = r
	Hj = s
	Hk = e
	Hl = c
	goto aZ
lR:
	Vi = m.Env.PyObject_GetAttr(m, bE, Cf)
	a = m.M
	fb = Vi
	goto lS
lT:
	Ch = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < Ch {
		goto eU
	}
	Ci = Ch + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = Ci
	if Ci != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
eU:
	Vj = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	Vk = m.G32
	if Vj == Vk {
		goto lU
	}
	mj = 0
	gr = aA
	Cn = b + 52
	Co = -2147483647
lV:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mj
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fb
	aB = Fn4603(m, gr, Cn, Co, 0)
	a = m.M
	Fn4564(m, mj)
	a = m.M
	Cp = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < Cp {
		goto eV
	}
	Cq = Cp + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = Cq
	if Cq != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
eV:
	Cr = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < Cr {
		goto eW
	}
	Cs = Cr + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = Cs
	if Cs != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
eW:
	if aB == 0 {
		goto eT
	}
	Vl = m.G33
	if aB == Vl {
		goto eX
	}
	Vm = m.G34
	if aB == Vm {
		goto eX
	}
	Vn = m.G5
	if aB != Vn {
		goto lW
	}
eX:
	Vo = m.G33
	Cv = base.B2i32(aB == Vo)
lX:
	Cw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < Cw {
		goto eY
	}
	Cx = Cw + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = Cx
	if Cx != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
eY:
	if Cv == 0 {
		goto lY
	}
	af = f
	T = n
	ag = k
	ah = j
	ai = h
	aj = c
	goto d
lU:
	mh = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	mi = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	Cj = *(*int32)(unsafe.Add(a, uint32(mi)))
	if 1073741823 < Cj {
		goto lZ
	}
	*(*int32)(unsafe.Add(a, uint32(mi))) = Cj + 1
lZ:
	Ck = *(*int32)(unsafe.Add(a, uint32(mh)))
	if 1073741823 < Ck {
		goto l0
	}
	*(*int32)(unsafe.Add(a, uint32(mh))) = Ck + 1
l0:
	Cl = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < Cl {
		goto eZ
	}
	Cm = Cl + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = Cm
	if Cm != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
eZ:
	mj = mi
	gr = mh
	Cn = b + 48
	Co = 2
	goto lV
lW:
	Ct = 0
	Cu = m.Env.PyObject_IsTrue(m, aB)
	a = m.M
	if Ct <= Cu {
		Cv = Cu
		goto lX
	}
	CZ = aB
	C0 = Ct
	C1 = 670
	goto eS
lY:
	Vp = m.G1
	Vq = *(*int32)(unsafe.Add(a, uint32(Vp)+uint32(_consts[75])))
	aC = Fn4602(m, Vq)
	a = m.M
	if aC == 0 {
		goto e0
	}
	Vr = m.G1
	Cy = *(*int32)(unsafe.Add(a, uint32(Vr)+uint32(_consts[74])))
	Vs = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Cz = *(*int32)(unsafe.Add(a, uint32(Vs)+72))
	if Cz == 0 {
		goto l1
	}
	Vt = m.T0[Cz].(func(*base.Module, int32, int32) int32)(m, n, Cy)
	a = m.M
	bF = Vt
l2:
	if bF != 0 {
		goto l3
	}
	i1 = f
	i2 = n
	i3 = k
	i4 = aC
	i5 = 671
	i6 = j
	goto J
e0:
	v = f
	w = 671
	x = n
	y = k
	z = j
	A = h
	goto a
l1:
	Vu = m.Env.PyObject_GetAttr(m, n, Cy)
	a = m.M
	bF = Vu
	goto l2
l3:
	Vv = m.G1
	CA = *(*int32)(unsafe.Add(a, uint32(Vv)+uint32(_consts[15])))
	Vw = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	CB = *(*int32)(unsafe.Add(a, uint32(Vw)+72))
	if CB == 0 {
		goto l4
	}
	Vx = m.T0[CB].(func(*base.Module, int32, int32) int32)(m, bF, CA)
	a = m.M
	fc = Vx
l5:
	if fc != 0 {
		goto l6
	}
	jB = i
	jC = b
	jD = d
	jE = t
	jF = f
	jG = p
	jH = n
	jI = k
	jJ = aC
	jK = 671
	jL = bF
	jM = j
	jN = h
	jO = c
	jP = r
	jQ = s
	jR = e
	jS = c
	goto aX
l4:
	Vy = m.Env.PyObject_GetAttr(m, bF, CA)
	a = m.M
	fc = Vy
	goto l5
l6:
	CC = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < CC {
		goto e1
	}
	CD = CC + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = CD
	if CD != 0 {
		goto e1
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
e1:
	Vz = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	VA = m.G32
	if Vz == VA {
		goto l7
	}
	gs = aC
	CI = b + 52
	mm = 0
	CJ = -2147483647
l8:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mm
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fc
	fd = Fn4603(m, gs, CI, CJ, 0)
	a = m.M
	Fn4564(m, mm)
	a = m.M
	CK = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < CK {
		goto e2
	}
	CL = CK + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = CL
	if CL != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
e2:
	CM = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < CM {
		goto e3
	}
	CN = CM + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = CN
	if CN != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
e3:
	if fd == 0 {
		goto e0
	}
	CO = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < CO {
		goto e4
	}
	CP = CO + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = CP
	if CP != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
	VB = m.G5
	if fd == VB {
		goto e5
	}
	af = f
	T = n
	ag = k
	ah = j
	ai = h
	aj = c
	goto d
l7:
	mk = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	ml = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	CE = *(*int32)(unsafe.Add(a, uint32(ml)))
	if 1073741823 < CE {
		goto l9
	}
	*(*int32)(unsafe.Add(a, uint32(ml))) = CE + 1
l9:
	CF = *(*int32)(unsafe.Add(a, uint32(mk)))
	if 1073741823 < CF {
		goto ma
	}
	*(*int32)(unsafe.Add(a, uint32(mk))) = CF + 1
ma:
	CG = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < CG {
		goto e6
	}
	CH = CG + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = CH
	if CH != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
e6:
	gs = mk
	CI = b + 48
	mm = ml
	CJ = 2
	goto l8
e5:
	VD = m.G1
	CQ = 672
	i0 = m.Env.PyObject_Repr(m, l0)
	a = m.M
	if i0 == 0 {
		v = f
		w = CQ
		x = n
		y = k
		z = j
		A = h
		goto a
	}
	VE = *(*int32)(unsafe.Add(a, uint32(VD)+uint32(_consts[20])))
	VF = *(*int32)(unsafe.Add(a, uint32(i0)+4))
	VG = m.G15
	if VF == VG {
		cc = i0
		goto mb
	}
	CR = Fn4926(m, i0, VE)
	a = m.M
	if CR == 0 {
		v = f
		w = CQ
		x = n
		y = k
		z = j
		A = h
		goto a
	}
	cc = CR
mb:
	CS = m.G1
	VH = *(*int32)(unsafe.Add(a, uint32(CS)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = VH
	VI = *(*int32)(unsafe.Add(a, uint32(CS)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = VI
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cc
	VJ = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	CT = *(*int32)(unsafe.Add(a, uint32(cc)+16))
	gt = Fn4927(m, b+48, 3, VJ+51, CT<<25>>31+int32(uint32(CT)>>2)&7)
	a = m.M
	if gt != 0 {
		goto mc
	}
	C2 = cc
	C3 = 672
	C4 = 0
	goto lG
e4:
	VC = m.G5
	if fd == VC {
		goto e5
	}
	af = f
	T = n
	ag = k
	ah = j
	ai = h
	aj = c
	goto d
mc:
	CU = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < CU {
		goto e7
	}
	CV = CU + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = CV
	if CV != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
e7:
	VK = m.G42
	VL = *(*int32)(unsafe.Add(a, uint32(VK)))
	CW = 0
	Fn4641(m, VL, gt, CW, CW)
	a = m.M
	mn = 668
	CX = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < CX {
		v = f
		w = mn
		x = n
		y = k
		z = j
		A = h
		goto a
	}
	CY = CX + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = CY
	if CY != 0 {
		v = f
		w = mn
		x = n
		y = k
		z = j
		A = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
	v = f
	w = mn
	x = n
	y = k
	z = j
	A = h
	goto a
ls:
	VM = m.G1
	VN = *(*int32)(unsafe.Add(a, uint32(VM)+uint32(_consts[78])))
	VO = m.G42
	VP = *(*int32)(unsafe.Add(a, uint32(VO)))
	C8 = 0
	Fn4641(m, VP, VN, C8, C8)
	a = m.M
	v = f
	w = BA
	x = n
	y = k
	z = j
	A = h
	goto a
f1:
	VS = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	VT = m.G32
	if VS == VT {
		goto md
	}
	ff = cd
	DR = -2147483648
	DS = b + 48 | 4
	ja = 0
me:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ja
	VU = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(VU)+uint32(_consts[79])))
	if dz == 0 {
		D0 = ff
		D1 = ja
		goto mf
	}
	DT = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < DT {
		goto mg
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = DT + 1
mg:
	DU = m.Env.PyObject_Vectorcall(m, ff, DS, DR, dz)
	a = m.M
	Fn4564(m, ja)
	a = m.M
	DV = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < DV {
		goto e8
	}
	DW = DV + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = DW
	if DW != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
e8:
	DX = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < DX {
		goto e9
	}
	DY = DX + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = DY
	if DY != 0 {
		goto e9
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
e9:
	if DU != 0 {
		goto fy
	}
	DZ = 0
	D0 = DZ
	D1 = DZ
mf:
	D2 = 0
	mX = D0
	mY = D1
	mZ = af
	m0 = T
	m1 = ag
	m2 = D2
	m3 = 674
	m4 = D2
	m5 = ah
	m6 = ai
	m7 = aj
	goto ap
md:
	mV = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	mW = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	DN = *(*int32)(unsafe.Add(a, uint32(mW)))
	if 1073741823 < DN {
		goto mh
	}
	*(*int32)(unsafe.Add(a, uint32(mW))) = DN + 1
mh:
	DO = *(*int32)(unsafe.Add(a, uint32(mV)))
	if 1073741823 < DO {
		goto mi
	}
	*(*int32)(unsafe.Add(a, uint32(mV))) = DO + 1
mi:
	DP = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < DP {
		goto fa
	}
	DQ = DP + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = DQ
	if DQ != 0 {
		goto fa
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
fa:
	ff = mV
	DR = 1
	DS = b + 48
	ja = mW
	goto me
fw:
	F2 = 99017
	goto fx
}
func Fn6788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aa, b, ab, s, t, y, ac, ad, d, n, ae, af, ag, o, z int32
	var g, ah, ai, aj, A, p, ak, al, am, B, C, D, an, ao, q, ap int32
	var aq, h, E, F, G, ar, u, as, i, H, I, at, au, av, J, c int32
	var aw, ax, v, w, K, L, N, O, e, j, P, Q, ay, az, R, S int32
	var T, U, V, f, W, k, r, X, Y, Z, l int32
	var aA int64
	_, _ = ag, am
	x = 0
	aa = m.G0
	b = aa - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	ab = m.G1
	aA = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	if l3 == x {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 67643
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 99017
	ak = m.G26
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, p+98397, b)
	a = m.M
a:
	Z = m.G1
	Fn6741(m, Z+67631, 46, Z+2879)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if r == 0 {
		l = k
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < X {
		l = k
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Y
	if Y != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = k
	goto c
b:
	W = m.G1
	Fn6741(m, W+67631, f, W+2879)
	a = m.M
	k = 0
	goto h
i:
	G = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[81])))
	u = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[82])))
	as = *(*int32)(unsafe.Add(a, uint32(u)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ar, u, as)
	a = m.M
	if i == 0 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		c = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = H + 1
	c = i
j:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = m.G32
	if aw == ax {
		goto q
	}
	e = 0
	j = c
	P = b + 68
	Q = -2147483646
r:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	R = Fn6740(m, j, P, Q)
	a = m.M
	if e == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if R != 0 {
		k = R
		goto h
	}
l:
	f = 49
	goto b
s:
	if A != 1 {
		goto i
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	q = 48
	ap = m.G39
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	h = Fn6740(m, aq, b+68, -2147483647)
	a = m.M
	if h == D {
		f = q
		goto b
	}
	Fn6782(m, h)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		f = q
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		f = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = q
	goto b
t:
	if d == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	ah = m.G5
	if g == ah {
		goto i
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[85])))
	A = m.Env.PySequence_Contains(m, g, aj)
	a = m.M
	if 0 <= A {
		goto s
	}
	f = 47
	goto b
f:
	if l2 != 1 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	g = o
	goto e
g:
	ac = m.G1
	ad = Fn6781(m, l3, l1+l2<<2, b+64, b+60, l2, s, ac+67643)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ad < 0 {
		goto t
	}
	if l2 != 0 {
		g = d
		goto e
	}
	if d != 0 {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 67643
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 99017
	ae = m.G26
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, n+98397, b+32)
	a = m.M
	goto a
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto g
p:
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		goto w
	}
	at = m.G8
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_GivenExceptionMatches(m, I, au)
	a = m.M
	if av == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	J = Fn6743(m, u)
	a = m.M
	if J == 0 {
		goto l
	}
	c = J
	goto j
q:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
x:
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < L {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = L + 1
y:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto m
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	e = w
	j = v
	P = b + 64
	Q = 3
	goto r
}
func Fn12107(m *base.Module, l0 int32) int32 {
	a := m.M
	var bk, Bo, b, Bp, jV, Bq, Br, Bs, jW, jX, eI, jY, jZ, j0, j1, j2 int32
	var j3, f1, Bt, Bu, Bv, Bw, f2, f3, j4, Bx, f4, By, f5, Bz, j5, f6 int32
	var j6, j7, f7, j8, j9, f8, au, bl, eJ, ka, kb, f9, BA, BB, cN, eK int32
	var bM, BC, BD, kc, kd, BE, ke, kf, ga, dF, BF, BG, gb, eL, gc, gd int32
	var eM, eN, ge, eO, gf, gg, BH, BI, kg, kh, eP, BJ, eQ, ki, kj, kk int32
	var BK, kl, km, kn, gh, gi, BL, BM, BN, ko, BO, kp, BP, kq, a8, BQ int32
	var kr, BR, ks, ap, kt, BS, BT, BU, ku, gj, BV, BW, BX, BY, gk, BZ int32
	var B0, kv, kw, B1, B2, kx, B3, gl, B4, N, B5, ky, h, B6, B7, B8 int32
	var kz, B9, Ca, Cb, kA, Cc, Cd, Ce, kB, Cf, Cg, Ch, kC, Ci, Cj, Ck int32
	var kD, Cl, Cm, Cn, kE, Co, Cp, Cq, kF, Cr, Cs, Ct, kG, Cu, Cv, Cw int32
	var kH, Cx, Cy, Cz, CA, CB, CC, CD, CE, CF, CG, CH, CI, CJ, CK, CL int32
	var CM, CN, gm, kI, kJ, kK, CO, CP, CQ, gn, kL, kM, dG, kN, CR, CS int32
	var gp, kO, kP, CT, CU, CV, gq, kQ, kR, dH, kS, CW, CX, gr, i, kT int32
	var CY, CZ, C0, gs, kU, kV, gt, kW, C1, dI, gu, C2, gv, gw, C3, kX int32
	var gx, kY, C4, C5, C6, gy, kZ, k0, k1, gz, k2, k3, k4, dJ, C7, C8 int32
	var C9, k5, Da, k6, k7, eR, Db, Dc, Dd, k8, De, Df, gA, Dg, Dh, Di int32
	var Dj, Dk, gB, k9, la, lb, lc, gC, ld, le, eS, Dl, Dm, dK, av, gD int32
	var lf, Dn, Do, lg, Dp, Dq, Dr, gE, gF, lh, li, gG, lj, Ds, Dt, Du int32
	var Dv, gH, gI, lk, ll, bN, lm, eT, Dw, Dx, bm, Dy, ln, Dz, lo, DA int32
	var DB, a9, lp, lq, DC, DD, dL, dM, lr, ls, gJ, gK, lt, lu, bO, dN int32
	var eU, eV, dO, lv, lw, lx, DE, DF, cO, gL, ly, lz, gM, DG, DH, dP int32
	var lA, lB, dQ, DI, lC, lD, lE, DJ, gN, aS, DK, lF, gO, lG, lH, DL int32
	var eW, dR, lI, DM, DN, DO, lJ, gP, lK, lL, DP, DQ, gQ, DR, dS, gR int32
	var DS, DT, DU, gS, lM, lN, lO, gT, DV, lP, lQ, lR, lS, DW, DX, DY int32
	var DZ, gU, lT, lU, dT, D0, D1, lV, gV, D2, D3, cP, D4, aq, J, gW int32
	var lW, lX, lY, lZ, l1, l2, l3, l4, l5, l6, gX, bP, l7, D5, l8, l9 int32
	var D6, D7, D8, ma, mb, eX, D9, Ea, eY, mc, Eb, md, me, Ec, Ed, Ee int32
	var Ef, Eg, mf, gY, mg, mh, mi, dU, Eh, gZ, mj, Ei, Ej, mk, ml, Ek int32
	var El, Em, En, g0, mm, mn, g1, mo, Eo, Ep, Eq, Er, g2, mp, mq, dV int32
	var Es, Et, mr, eZ, Eu, Ev, ms, Ew, Ex, cQ, Ey, Ez, EA, bQ, bR, g3 int32
	var mt, mu, mv, mw, g4, mx, my, mz, mA, mB, mC, mD, mE, g5, EB, EC int32
	var ED, EE, cR, aT, dW, EF, EG, e0, EH, mF, EI, EJ, EK, EL, EM, bS int32
	var g6, mG, mH, mI, EN, EO, EP, mJ, g7, EQ, mK, mL, g8, ER, ES, dX int32
	var ET, mM, EU, mN, EV, EW, ba, g9, mO, mP, EX, EY, ha, dY, mQ, mR int32
	var hb, hc, mS, mT, bT, e1, e2, EZ, E0, E1, aU, E2, mU, mV, E3, E4 int32
	var E5, E6, mW, mX, mY, mZ, m0, E7, E8, E9, bU, m1, hd, Fa, he, m2 int32
	var m3, m4, m5, m6, hf, Fb, m7, m8, m9, e3, na, Fc, Fd, Fe, nb, nc int32
	var cS, aV, dZ, Ff, Fg, bV, Fh, nd, Fi, Fj, Fk, Fl, Fm, bW, ne, nf int32
	var Fn, Fo, Fp, ng, hg, Fq, nh, ni, nj, Fr, Fs, d0, Ft, nk, Fu, nl int32
	var Fv, Fw, hh, hi, nm, nn, no, hj, Fx, Fy, hk, d1, np, nq, hl, hm int32
	var hn, nr, ns, e4, d2, e5, Fz, FA, FB, aW, ho, nt, nu, nv, FC, FD int32
	var FE, FF, nw, nx, ny, nz, nA, FG, FH, FI, bX, nB, hp, FJ, hq, nC int32
	var nD, nE, nF, hr, FK, nG, nH, nI, e6, nJ, FL, FM, FN, nK, nL, nM int32
	var cT, aX, d3, FO, FP, bY, FQ, nN, FR, FS, FT, FU, FV, nO, nP, nQ int32
	var d4, FW, nR, FX, FY, nS, hs, FZ, nT, nU, ht, F0, F1, bn, F2, nV int32
	var F3, nW, F4, F5, hu, nX, nY, hv, F6, F7, hw, d5, nZ, n0, hx, hy int32
	var hz, n1, n2, d6, e7, e8, F8, F9, Ga, Gb, hA, n3, n4, hB, bZ, Gc int32
	var Gd, Ge, Gf, n5, n6, Gg, e9, n7, n8, n9, oa, Gh, Gi, Gj, cU, b0 int32
	var ob, hC, Gk, hD, oc, od, oe, of, og, oh, hE, Gl, oi, oj, ok, fa int32
	var ol, Gm, Gn, Go, om, on, cV, aY, d7, Gp, Gq, fb, Gr, oo, Gs, Gt int32
	var Gu, Gv, Gw, op, hF, oq, or, os, d8, Gx, ot, Gy, Gz, ou, hG, GA int32
	var ov, ow, d9, GB, GC, bo, GD, ox, GE, oy, GF, GG, bb, oz, oA, GH int32
	var GI, hH, ea, oB, oC, hI, hJ, oD, oE, b1, fc, fd, GJ, GK, GL, GM int32
	var GN, oF, oG, b2, GO, GP, GQ, GR, oH, oI, GS, fe, oJ, oK, oL, oM int32
	var GT, GU, GV, cW, b3, oN, hK, GW, hL, oO, oP, oQ, oR, oS, oT, hM int32
	var GX, oU, oV, oW, bp, oX, GY, GZ, G2, oY, oZ, o0, G8, G9, cX, o1 int32
	var o2, Ha, Hb, Hc, o3, o4, hN, o5, cY, o6, o7, Hd, He, Hf, o8, o9 int32
	var cZ, aZ, eb, Hg, Hh, ff, Hi, pa, Hj, Hk, Hl, Hm, Hn, b4, hO, pb int32
	var pc, pd, Ho, Hp, Hq, pe, hP, Hr, pf, pg, hQ, Hs, Ht, ec, Hu, ph int32
	var Hv, pi, Hw, Hx, bc, hR, pj, pk, Hy, Hz, hS, ed, pl, pm, hT, hU int32
	var pn, po, b5, fg, fh, HA, HB, HC, a0, HD, pp, pq, HE, HF, HG, HH int32
	var pr, ps, pt, pu, pv, HI, HJ, HK, b6, pw, hV, HL, hW, px, py, pz int32
	var pA, pB, hX, HM, pC, pD, pE, fi, pF, HN, HO, HP, pG, pH, c0, a1 int32
	var ee, HQ, HR, b7, HS, pI, HT, HU, HV, HW, HX, b8, pJ, pK, HY, HZ int32
	var H0, pL, hY, H1, pM, pN, pO, H2, H3, ef, H4, pP, H5, pQ, H6, H7 int32
	var hZ, h0, pR, pS, pT, h1, H8, H9, h2, eg, pU, pV, h3, h4, h5, pW int32
	var pX, fj, eh, fk, Ia, Ib, Ic, a2, h6, pY, pZ, p0, Id, Ie, If, Ig int32
	var p1, p2, p3, p4, p5, Ih, Ii, Ij, b9, p6, h7, Ik, h8, p7, p8, p9 int32
	var qa, qb, h9, Il, qc, qd, qe, fl, qf, Im, In, Io, qg, qh, c1, a3 int32
	var ei, Ip, Iq, ca, Ir, qi, Is, It, Iu, Iv, Iw, qj, qk, ql, ej, Ix int32
	var qm, Iy, Iz, qn, ia, IA, qo, qp, ib, IB, IC, bq, ID, qq, IE, qr int32
	var IF, IG, ic, qs, qt, id, IH, II, ie, ek, qu, qv, ig, ih, ii, qw int32
	var qx, el, fm, fn, IJ, IK, IL, IM, ij, qy, qz, ik, cb, IN, IO, IP int32
	var IQ, qA, qB, IR, fo, qC, qD, qE, qF, IS, IT, IU, c2, cc, qG, il int32
	var IV, im, qH, qI, qJ, qK, qL, in, IW, qM, qN, qO, c, qP, IX, IY int32
	var IZ, qQ, qR, qS, I0, I1, em, io, fp, I2, qT, I3, qU, I4, I5, ip int32
	var iq, qV, qW, qX, I6, c3, ir, qY, qZ, q0, q1, q2, I7, I8, I9, q3 int32
	var q4, fq, fr, Ja, Jb, br, Jc, q5, Jd, q6, Je, Jf, is, q7, q8, it int32
	var Jg, Jh, c4, Ji, iu, q9, ra, rb, rc, rd, Jj, Jk, Jl, re, rf, fs int32
	var Jm, Jn, en, ft, Jo, rg, Jp, rh, Jq, Jr, c5, iv, ri, rj, fu, Js int32
	var c6, Jt, rk, rl, rm, rn, Ju, Jv, Jw, ro, rp, bd, c7, Jx, Jy, bs int32
	var Jz, rq, JA, rr, JB, JC, ar, eo, rs, rt, JD, JE, bt, JF, ru, JG int32
	var rv, JH, JI, iw, rw, rx, JJ, JK, bu, JL, ry, JM, rz, JN, JO, ix int32
	var rA, rB, JP, JQ, bv, JR, rC, JS, rD, JT, JU, cd, rE, rF, JV, JW int32
	var bw, JX, rG, JY, rH, JZ, J0, ce, rI, rJ, J1, J2, bx, J3, rK, J4 int32
	var rL, J5, J6, be, rM, rN, J7, J8, by, ae, J9, rO, Ka, rP, Kb, Kc int32
	var cf, af, rQ, rR, Kd, Ke, Kf, Kg, Kh, rS, Ki, Kj, c8, Z, rT, rU int32
	var iy, rV, rW, iz, rX, rY, rZ, r0, r1, r2, r3, r4, r5, r6, r7, r8 int32
	var Kk, Kl, Km, r9, sa, iA, fv, Kn, Ko, bz, Kp, sb, Kq, sc, Kr, Ks int32
	var cg, ag, sd, se, c9, sf, sg, iB, sh, si, Kt, Ku, Kv, sj, sk, fw int32
	var fx, Kw, Kx, bA, sl, Ky, Kz, sm, KA, KB, KC, ch, da, db, dc, dd int32
	var de, sn, so, d, df, sp, sq, iC, sr, KD, KE, KF, ss, st, fy, su int32
	var fz, bB, sv, KG, e, sw, sx, sy, iD, KH, KI, ep, sz, KJ, sA, KK int32
	var dg, iE, sB, sC, sD, sE, KL, eq, sF, KM, sG, KN, sH, iF, sI, sJ int32
	var KO, sK, sL, sM, KP, ci, sN, KQ, sO, sP, sQ, KR, sR, iG, sS, KS int32
	var cj, sT, KT, g, sU, sV, fA, fB, P, iH, sW, KU, ck, sX, KV, j int32
	var sY, sZ, Q, iI, s0, KW, cl, s1, KX, l, s2, s3, aa, iJ, s4, KY int32
	var cm, s5, KZ, o, s6, s7, ah, iK, fC, K0, s8, K1, cn, s9, K2, K int32
	var ta, tb, as, iL, iM, tc, K3, co, td, K4, O, te, tf, aw, iN, tg int32
	var cp, th, K5, R, ti, tj, a4, iO, tk, cq, tl, K6, ab, tm, tn, bf int32
	var iP, to, K7, cr, tp, K8, ai, tq, tr, bC, iQ, ts, K9, cs, tt, La int32
	var at, tu, tv, ct, iR, tw, Lb, cu, tx, Lc, ax, ty, tz, dh, iS, tA int32
	var Ld, cv, tB, Le, a5, tC, tD, er, iT, tE, cw, tF, Lf, bg, tG, tH int32
	var fD, iU, tI, Lg, bD, tJ, Lh, bE, tK, tL, iV, tM, tN, Li, bF, tO int32
	var Lj, di, tP, tQ, tR, tS, Lk, cx, tT, Ll, dj, tU, tV, iW, tW, Lm int32
	var cy, tX, Ln, cz, tY, tZ, iX, iY, t0, iZ, t1, Lo, cA, t2, Lp, dk int32
	var t3, t4, t5, Lq, Lr, Ls, cB, t6, Lt, dl, t7, t8, t9, ua, ub, i0 int32
	var uc, ud, i1, ue, uf, ug, uh, ui, uj, uk, ul, um, un, uo, up, uq int32
	var ur, us, ut, uu, uv, uw, ux, uy, uz, uA, uB, uC, uD, uE, uF, uG int32
	var uH, uI, uJ, uK, uL, uM, uN, uO, uP, uQ, uR, L, uS, uT, uU, uV int32
	var uW, uX, uY, uZ, u0, u1, u2, u3, u4, u5, u6, u7, u8, u9, va, Lu int32
	var Lv, Lw, vb, vc, cC, vd, Lx, Ly, cD, es, Lz, ve, LA, LB, LC, LD int32
	var LE, a6, vf, vg, i2, LF, LG, LH, vh, i3, LI, vi, vj, vk, i4, i5 int32
	var vl, vm, LJ, LK, dm, vn, vo, i6, LL, LM, et, i7, LN, LO, dn, vp int32
	var vq, LP, LQ, LR, vr, vs, vt, vu, vv, i8, LS, vw, vx, vy, i9, LT int32
	var vz, vA, vB, LU, do, vC, vD, fE, vE, vF, vG, LV, LW, LX, vH, vI int32
	var vJ, dp, vK, vL, LY, LZ, L0, vM, vN, dq, dr, vO, ja, L3, vP, vQ int32
	var vR, jb, L4, vS, vT, eu, ev, ew, ds, ex, ey, ez, eA, cE, fF, vU int32
	var vV, eB, jc, jd, je, ac, vW, vX, vY, vZ, v0, v1, v2, v3, v4, v5 int32
	var v6, v7, v8, v9, wa, wb, wc, wd, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, S, T, U, V int32
	var W, jf, we, wf, fG, dt, du, dv, dw, jg, dx, dy, dz, dA, dB, wg int32
	var jh, ji, jj, jk, wh, jl, jm, wi, wj, wk, wl, wm, wn, wo, wp, wq int32
	var wr, ws, wt, wu, wv, ww, wx, wy, wz, wA, wB, wC, wD, wE, wF, wG int32
	var wH, wI, wJ, wK, wL, wM, bh, wN, wO, wP, wQ, wR, wS, wT, wU, wV int32
	var wW, wX, wY, wZ, w0, w1, w2, w3, w4, w5, w6, w7, w8, w9, fH, xa int32
	var L6, Ma, Mb, xb, xc, xd, fI, jn, jo, xe, xf, xg, Mc, Md, jp, jq int32
	var xh, xi, xj, xk, xl, xm, xn, xo, xp, xq, xr, xs, xt, xu, xv, xw int32
	var xx, xy, xz, xA, xB, xC, xD, xE, xF, xG, xH, xI, xJ, xK, xL, xM int32
	var xN, xO, xP, xQ, xR, xS, xT, xU, xV, xW, xX, xY, xZ, x0, x1, x2 int32
	var x3, a7, x4, x5, x6, x7, x8, jr, js, jt, ju, jv, jw, x9, ya, fJ int32
	var yb, bG, bH, bI, yc, jx, Me, yd, ye, X, jy, jz, jA, cF, aj, ak int32
	var al, eC, am, an, ao, fK, yf, yg, yh, yi, yj, yk, yl, ym, yn, yo int32
	var yp, yq, yr, ys, yt, yu, yv, yw, yx, yy, yz, yA, yB, yC, yD, yE int32
	var yF, yG, yH, yI, yJ, yK, yL, yM, yN, yO, cG, yP, yQ, yR, yS, yT int32
	var yU, yV, yW, yX, yY, yZ, y0, y1, y2, y3, y4, y5, y6, y7, y8, y9 int32
	var za, zb, zc, zd, ze, zf, zg, zh, zi, zj, zk, zl, zm, zn, zo, zp int32
	var zq, zr, zs, Mf, Mg, Mh, zt, zu, zv, dC, jB, zw, fL, cH, zx, zy int32
	var zz, zA, zB, zC, zD, zE, zF, zG, zH, zI, zJ, zK, Y, ay, n, f int32
	var az, aA, aB, aC, aD, aE, aF, aG, bJ, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, fM, zL, zM, fN, zN, zO, zP, zQ, fO, zR, zS, fP, zT int32
	var zU, zV, zW, zX, zY, zZ, z0, z1, z2, z3, z4, z5, z6, z7, z8, z9 int32
	var Aa, Ab, Ac, Ad, Ae, Af, Ag, Ah, Ai, Aj, Ak, Al, Am, An, Ao, Ap int32
	var Aq, fQ, Ar, As, fR, At, Au, Av, Aw, Ax, Ay, Mi, Mj, Mk, Ml, Mm int32
	var eD, eE, Mn, fS, Az, Mo, fT, jC, eF, jD, jE, jF, Mp, Mq, Mr, Ms int32
	var Mt, AA, AB, jG, AC, Mu, fU, AD, bi, jH, cI, AE, aR, AF, AG, jI int32
	var AH, AI, AJ, AK, AL, AM, Mv, Mw, AN, AO, AP, dD, dE, k, fV, AQ int32
	var AR, AS, AT, AU, AV, Mx, cJ, fW, AW, AX, My, bK, AY, Mz, fX, jJ int32
	var eG, jK, jL, jM, MA, AZ, A0, eH, jN, MB, jO, A1, A2, A3, cK, MC int32
	var MD, A4, jP, jQ, ME, bL, fY, jR, fZ, A5, A6, jS, cL, A7, A8, A9 int32
	var Ba, Bb, MF, MG, Bc, MH, Bd, Be, ad, MI, MJ, Bf, cM, MK, Bg, Bh int32
	var Bi, Bj, Bk, ML, f0, MM, Bl, Bm, bj, MN, MO, Bn, jT, jU int32
	var MP, MQ, MR, MS, MT, MU, MV, MW, MX, MY int64
	_, _, _, _, _, _, _, _, _, _, _, _ = Bx, Ee, EK, Fk, FT, Gu, Hl, HV, Iu, LC, Mw, MK
	bk = 0
	Bo = m.G0
	b = Bo - 432
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bk
	Bp = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[86])))
	if jV == bk {
		goto ee
	}
	if jV == l0 {
		jT = b
		jU = bk
		goto aD
	}
	Bq = m.G1
	Br = m.G6
	Bs = *(*int32)(unsafe.Add(a, uint32(Br)))
	m.Env.PyErr_SetString(m, Bs, Bq+97206)
	a = m.M
	jT = b
	jU = -1
aD:
	m.G0 = jT + 432
	return jU
ee:
	jW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jW {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jW + 1
ef:
	jX = m.G1
	*(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[86]))) = l0
	eI = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[87]))) = eI
	if eI == 0 {
		goto K
	}
	jY = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < jY {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = jY + 1
eg:
	jZ = m.G1
	j0 = m.Env.PyImport_AddModuleRef(m, jZ+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[88]))) = j0
	if j0 == 0 {
		goto K
	}
	j1 = m.G1
	j2 = m.Env.PyImport_AddModuleRef(m, j1+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[89]))) = j2
	if j2 == 0 {
		goto K
	}
	j3 = 0
	f1 = m.G1
	Bt = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[86])))
	Bu = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[88])))
	Bv = m.Env.PyObject_SetAttrString(m, Bt, f1+79331, Bu)
	a = m.M
	if Bv < j3 {
		cH = j3
		goto j
	}
	Bw = m.G7
	f2 = *(*int32)(unsafe.Add(a, uint32(Bw)))
	if f2&-65536 == 51314688 {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = int32(uint32(f2) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+164))) = int32(uint32(f2)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 64424509443
	f3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f3 + 64464
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = f3 + 50919
	j4 = b + 224
	Bx = m.Env.PyOS_snprintf(m, j4, int32(200), f3+70480, b+144)
	a = m.M
	f4 = 0
	By = m.Env.PyErr_WarnEx(m, f4, j4, int32(1))
	a = m.M
	if By < f4 {
		cH = f4
		goto j
	}
eh:
	f5 = 0
	Bz = m.G1
	j5 = m.Env.PyTuple_New(m, f5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Bz)+uint32(_consts[90]))) = j5
	if j5 == f5 {
		cH = f5
		goto j
	}
	f6 = 0
	j6 = m.G1
	j7 = m.Env.PyBytes_FromStringAndSize(m, j6+99017, f6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[91]))) = j7
	if j7 == f6 {
		cH = f6
		goto j
	}
	f7 = 0
	j8 = m.G1
	j9 = m.Env.PyUnicode_FromStringAndSize(m, j8+99017, f7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[92]))) = j9
	if j9 == f7 {
		cH = f7
		goto j
	}
	f8 = 0
	au = m.Env.PyBytes_FromStringAndSize(m, f8, int32(956))
	a = m.M
	if au == f8 {
		cH = f8
		goto j
	}
	bl = b + 228
	eJ = au + 16
	ka = 0
	kb = ka
	f9 = ka
ei:
	BA = m.G1
	BB = int32(*(*uint8)(unsafe.Add(a, uint32(BA+684064+f9))))
	cN = kb
	eK = BB | 65280
	bM = f9 + 1
ej:
	if eK&1 == 0 {
		goto ek
	}
	BC = m.G1
	BD = int32(*(*uint8)(unsafe.Add(a, uint32(BC+684064+bM))))
	*(*uint8)(unsafe.Add(a, uint32(eJ+cN))) = uint8(BD)
	kc = 1
	eM = cN + kc
	eN = bM + kc
el:
	if 956 <= uint32(eM) {
		goto em
	}
	if eK&512 == 0 {
		kb = eM
		f9 = eN
		goto ei
	}
	cN = eM
	eK = int32(uint32(eK) >> 1)
	bM = eN
	goto ej
f:
	MN = m.G1
	MO = *(*int32)(unsafe.Add(a, uint32(MN)+uint32(_consts[86])))
	if MO != 0 {
		goto en
	}
	Bn = -1
eo:
	jT = bj
	jU = Bn
	goto aD
g:
	fM = *(*int32)(unsafe.Add(a, uint32(n)+220))
	if fM == 0 {
		goto L
	}
	zL = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < zL {
		goto L
	}
	zM = zL + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = zM
	if zM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
L:
	fN = *(*int32)(unsafe.Add(a, uint32(n)+212))
	if fN == 0 {
		goto M
	}
	zN = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < zN {
		goto M
	}
	zO = zN + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = zO
	if zO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
M:
	if aD == 0 {
		goto N
	}
	zP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < zP {
		goto N
	}
	zQ = zP + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = zQ
	if zQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
N:
	fO = *(*int32)(unsafe.Add(a, uint32(n)+208))
	if fO == 0 {
		goto O
	}
	zR = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < zR {
		goto O
	}
	zS = zR + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = zS
	if zS != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
O:
	fP = *(*int32)(unsafe.Add(a, uint32(n)+204))
	if fP == 0 {
		goto P
	}
	zT = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < zT {
		goto P
	}
	zU = zT + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = zU
	if zU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
P:
	if aB == 0 {
		goto Q
	}
	zV = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < zV {
		goto Q
	}
	zW = zV + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = zW
	if zW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
Q:
	if aQ == 0 {
		goto R
	}
	zX = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < zX {
		goto R
	}
	zY = zX + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = zY
	if zY != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
R:
	if aC == 0 {
		goto S
	}
	zZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < zZ {
		goto S
	}
	z0 = zZ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = z0
	if z0 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
S:
	if aP == 0 {
		goto T
	}
	z1 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < z1 {
		goto T
	}
	z2 = z1 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = z2
	if z2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
T:
	if aO == 0 {
		goto U
	}
	z3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < z3 {
		goto U
	}
	z4 = z3 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = z4
	if z4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
U:
	if aN == 0 {
		goto V
	}
	z5 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < z5 {
		goto V
	}
	z6 = z5 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = z6
	if z6 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
V:
	if aM == 0 {
		goto W
	}
	z7 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < z7 {
		goto W
	}
	z8 = z7 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = z8
	if z8 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
W:
	if aL == 0 {
		goto X
	}
	z9 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < z9 {
		goto X
	}
	Aa = z9 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = Aa
	if Aa != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
X:
	if aK == 0 {
		goto Y
	}
	Ab = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < Ab {
		goto Y
	}
	Ac = Ab + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = Ac
	if Ac != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
Y:
	if aJ == 0 {
		goto Z
	}
	Ad = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < Ad {
		goto Z
	}
	Ae = Ad + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = Ae
	if Ae != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
Z:
	if aF == 0 {
		goto aa
	}
	Af = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < Af {
		goto aa
	}
	Ag = Af + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = Ag
	if Ag != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aa:
	if aI == 0 {
		goto ab
	}
	Ah = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < Ah {
		goto ab
	}
	Ai = Ah + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = Ai
	if Ai != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ab:
	if aE == 0 {
		goto ac
	}
	Aj = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < Aj {
		goto ac
	}
	Ak = Aj + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = Ak
	if Ak != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ac:
	if az == 0 {
		goto ad
	}
	Al = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < Al {
		goto ad
	}
	Am = Al + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = Am
	if Am != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ad:
	if aH == 0 {
		goto ae
	}
	An = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < An {
		goto ae
	}
	Ao = An + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = Ao
	if Ao != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ae:
	if aA == 0 {
		goto af
	}
	Ap = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < Ap {
		goto af
	}
	Aq = Ap + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = Aq
	if Aq != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
af:
	fQ = *(*int32)(unsafe.Add(a, uint32(n)+176))
	if fQ == 0 {
		goto ag
	}
	Ar = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < Ar {
		goto ag
	}
	As = Ar + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = As
	if As != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
ag:
	fR = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if fR == 0 {
		goto ah
	}
	At = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < At {
		goto ah
	}
	Au = At + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = Au
	if Au != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
ah:
	if ay == 0 {
		goto ai
	}
	Av = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < Av {
		goto ai
	}
	Aw = Av + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = Aw
	if Aw != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ai:
	if aG == 0 {
		goto aj
	}
	Ax = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < Ax {
		goto aj
	}
	Ay = Ax + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = Ay
	if Ay != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aj:
	Mi = m.G1
	Mj = *(*int32)(unsafe.Add(a, uint32(Mi)+uint32(_consts[86])))
	if Mj == 0 {
		goto ep
	}
	Mk = m.G1
	Ml = *(*int32)(unsafe.Add(a, uint32(Mk)+uint32(_consts[87])))
	if bJ^1|base.B2i32(Ml == 0) != 0 {
		goto h
	}
	Mm = m.G1
	eD = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(Mm)+uint32(_consts[93])))
	if eE == 0 {
		goto z
	}
	Mn = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(Mn)+uint32(_consts[94])))
	if fS < 1 {
		goto aE
	}
	Az = fS + -1
	Mo = *(*int32)(unsafe.Add(a, uint32(eE+Az<<3)+4))
	if Mo < f {
		goto z
	}
	if fS == 1 {
		goto aE
	}
	fT = 0
	jC = Az
eq:
	eF = int32(uint32(jC-fT)>>1) + fT
	jD = *(*int32)(unsafe.Add(a, uint32(eE+eF<<3)+4))
	if f < jD {
		jE = fT
		jF = eF
		goto er
	}
	if f <= jD {
		jG = eF
		goto es
	}
	jE = eF + 1
	jF = jC
er:
	if jE < jF {
		fT = jE
		jC = jF
		goto eq
	}
	AA = eF
	AB = jD
et:
	jG = AA + base.B2i32(AB < f)
es:
	if fS <= jG {
		goto z
	}
	AC = eE + jG<<3
	Mu = *(*int32)(unsafe.Add(a, uint32(AC)+4))
	if Mu != f {
		goto z
	}
	fU = *(*int32)(unsafe.Add(a, uint32(AC)))
	AD = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < AD {
		ad = fU
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(fU))) = AD + 1
	ad = fU
e:
	MI = m.G1
	MJ = *(*int32)(unsafe.Add(a, uint32(MI)+uint32(_consts[87])))
	Bf = 0
	cM = m.Env.PyFrame_New(m, eD, ad, MJ, Bf)
	a = m.M
	if cM == Bf {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(cM)+20)) = f
	MK = m.Env.PyTraceBack_Here(m, cM)
	a = m.M
eu:
	Bg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < Bg {
		goto aF
	}
	Bh = Bg + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = Bh
	if Bh != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aF:
	if cM == 0 {
		goto h
	}
	Bi = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < Bi {
		goto h
	}
	Bj = Bi + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = Bj
	if Bj != 0 {
		goto h
	}
	Bk = cM
ev:
	m.Env.X_Py_Dealloc(m, Bk)
	a = m.M
h:
	ML = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(ML)+uint32(_consts[86])))
	if f0 == 0 {
		bj = n
		goto f
	}
	MM = m.G1
	*(*int32)(unsafe.Add(a, uint32(MM)+uint32(_consts[86]))) = 0
	Bl = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < Bl {
		bj = n
		goto f
	}
	Bm = Bl + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = Bm
	if Bm != 0 {
		bj = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
	bj = n
	goto f
aG:
	Y = 0
	ay = zF
	n = b
	f = zG
	az = zH
	aA = zI
	aB = Y
	aC = Y
	aD = Y
	aE = Y
	aF = Y
	aG = zJ
	bJ = Y
	aH = zK
	aI = Y
	aJ = Y
	aK = Y
	aL = Y
	aM = Y
	aN = Y
	aO = Y
	aP = Y
	aQ = Y
	goto g
aH:
	zE = 0
	zF = zA
	zG = zB
	zH = zE
	zI = zC
	zJ = zD
	zK = zE
	goto aG
aI:
	zA = zx
	zB = zy
	zC = 0
	zD = zz
	goto aH
j:
	zx = cH
	zy = 2
	zz = 0
	goto aI
K:
	cH = 0
	goto j
em:
	if eN != 713 {
		goto ew
	}
	ge = 0
	eO = ge
	gf = ge
	gg = ge
ex:
	BH = m.G1
	BI = int32(*(*uint8)(unsafe.Add(a, uint32(BH+683648+eO))))
	kg = BI & 31
	kh = 0
	eP = m.Env.PyUnicode_DecodeUTF8(m, eJ+gf, kg, kh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eP
	if eP == kh {
		eQ = eP
		goto aJ
	}
	if uint32(gg) < 9 {
		eQ = eP
		goto aJ
	}
	m.Env.PyUnicode_InternInPlace(m, b+224)
	a = m.M
	BJ = *(*int32)(unsafe.Add(a, uint32(b)+224))
	eQ = BJ
aJ:
	if eQ != 0 {
		goto ey
	}
	ki = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ki {
		goto aK
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = kj
	if kj != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aK:
	kk = 0
	zx = kk
	zy = 2
	zz = kk
	goto aI
ek:
	kd = bM + 2
	BE = m.G1
	ke = BE + 684064 + bM
	kf = int32(*(*int8)(unsafe.Add(a, uint32(ke))))
	ga = kf & 255
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(ke+1))))
	if kf <= -1 {
		goto ez
	}
	gb = kd
	eL = dF
	gc = ga
aL:
	gd = eL + 3
	if gd == 0 {
		goto eA
	}
	base.MemoryCopy(m, eJ+cN, eJ+(cN-(gc+eL))+-3, gd)
eA:
	eM = gd + cN
	eN = gb
	goto el
ez:
	if !(base.I32_extend8_s(dF) < 0) {
		gb = kd
		eL = dF & 31
		gc = dF<<2&384 + ga
		goto aL
	}
	BF = m.G1
	BG = int32(*(*uint8)(unsafe.Add(a, uint32(BF+684064+bM+2))))
	gb = bM + 3
	eL = BG
	gc = dF<<7&16256 + ga
	goto aL
aM:
	fL = 0
	zF = fL
	zG = zt
	zH = zw
	zI = fL
	zJ = fL
	zK = fL
	goto aG
k:
	jB = 0
	zA = jB
	zB = dC
	zC = jB
	zD = jB
	goto aH
ew:
	Mf = m.G1
	Mg = m.G6
	Mh = *(*int32)(unsafe.Add(a, uint32(Mg)))
	m.Env.PyErr_SetString(m, Mh, Mf+69012)
	a = m.M
	zt = 2
	zu = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < zu {
		zw = 0
		goto aM
	}
	zv = zu + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = zv
	if zv != 0 {
		zw = 0
		goto aM
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	dC = zt
	goto k
eB:
	km = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < km {
		goto aN
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = kn
	if kn != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aN:
	gh = 60
eC:
	gi = 2
	BL = m.G1
	BM = *(*int32)(unsafe.Add(a, uint32(BL+1005460+gh)))
	BN = m.Env.PyObject_Hash(m, BM)
	a = m.M
	if BN == -1 {
		dC = gi
		goto k
	}
	ko = gh + 4
	if ko != 464 {
		gh = ko
		goto eC
	}
	BO = m.G1
	kp = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[95]))) = kp
	if kp == 0 {
		dC = gi
		goto k
	}
	BP = m.G1
	kq = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[96]))) = kq
	if kq == 0 {
		dC = gi
		goto k
	}
	a8 = 2
	BQ = m.G1
	kr = m.Env.PyLong_FromLong(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[97]))) = kr
	if kr == 0 {
		dC = a8
		goto k
	}
	BR = m.G1
	ks = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(BR)+uint32(_consts[98]))) = ks
	if ks == 0 {
		dC = a8
		goto k
	}
	ap = 1
	kt = 0
	BS = m.Env.PyErr_Occurred(m)
	a = m.M
	if BS != 0 {
		am = a8
		an = kt
		ao = ap
		goto c
	}
	BT = m.G1
	BU = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[99])))
	if BU == 0 {
		goto eD
	}
	ku = 0
	gj = m.G1
	BV = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[86])))
	BW = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[100])))
	BX = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[101])))
	BY = m.Env.PyObject_SetAttr(m, BV, BW, BX)
	a = m.M
	if BY < ku {
		aj = a8
		ak = ku
		al = ap
		goto d
	}
eD:
	gk = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if gk == 0 {
		am = a8
		an = kt
		ao = ap
		goto c
	}
	BZ = m.G1
	B0 = m.Env.PyDict_GetItemString(m, gk, BZ+64464)
	a = m.M
	if B0 != 0 {
		goto eE
	}
	kv = 0
	kw = m.G1
	B1 = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[86])))
	B2 = m.Env.PyDict_SetItemString(m, gk, kw+64464, B1)
	a = m.M
	if B2 < kv {
		am = a8
		an = kv
		ao = ap
		goto c
	}
eE:
	kx = 0
	B3 = Fn12108(m)
	a = m.M
	if B3 < kx {
		am = a8
		an = kx
		ao = ap
		goto c
	}
	gl = 0
	B4 = Fn12109(m)
	a = m.M
	if B4 < gl {
		am = a8
		an = gl
		ao = ap
		goto c
	}
	N = m.G1
	B5 = m.G1
	ky = m.G5
	*(*int32)(unsafe.Add(a, uint32(B5)+uint32(_consts[102]))) = ky
	h = *(*int32)(unsafe.Add(a, uint32(ky)))
	if h < 1073741824 {
		goto eF
	}
	B6 = m.G1
	B7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(B6)+uint32(_consts[103]))) = B7
eG:
	B9 = m.G1
	Ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(B9)+uint32(_consts[104]))) = Ca
eH:
	Cc = m.G1
	Cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(Cc)+uint32(_consts[105]))) = Cd
eI:
	Cf = m.G1
	Cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(Cf)+uint32(_consts[106]))) = Cg
eJ:
	Ci = m.G1
	Cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[107]))) = Cj
eK:
	Cl = m.G1
	Cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(Cl)+uint32(_consts[108]))) = Cm
eL:
	Co = m.G1
	Cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(Co)+uint32(_consts[109]))) = Cp
eM:
	Cr = m.G1
	Cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[110]))) = Cs
eN:
	Cu = m.G1
	Cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(Cu)+uint32(_consts[111]))) = Cv
eO:
	Cy = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = Cy
	Cz = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Cz
	CA = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = CA
	CB = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = CB
	CC = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = CC
	CD = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = CD
	CE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = CE
	CF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = CF
	CG = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = CG
	CH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = CH
	CI = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = CI
	CJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = CJ
	CK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = CK
	CL = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = CL
	CM = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = CM
	CN = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = CN
	gm = Fn12111(m, b+224, 16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gm
	kI = 8
	if gm == 0 {
		am = kI
		an = gl
		ao = ap
		goto c
	}
	kJ = 0
	kK = m.G1
	CO = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[87])))
	CP = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[128])))
	CQ = m.Env.PyDict_SetItem(m, CO, CP, gm)
	a = m.M
	if CQ < kJ {
		jy = kI
		jz = kJ
		jA = ap
		goto ak
	}
	gn = *(*int32)(unsafe.Add(a, uint32(b)+220))
	kL = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < kL {
		goto aO
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = kM
	if kM != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
aO:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dG
	kN = 12
	CR = m.G1
	CS = *(*int32)(unsafe.Add(a, uint32(CR)+uint32(_consts[129])))
	gp = Fn12112(m, CS, dG, dG)
	a = m.M
	if gp == dG {
		am = kN
		an = dG
		ao = ap
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gp
	kO = 0
	kP = m.G1
	CT = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[87])))
	CU = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[129])))
	CV = m.Env.PyDict_SetItem(m, CT, CU, gp)
	a = m.M
	if CV < kO {
		jy = kN
		jz = kO
		jA = ap
		goto ak
	}
	gq = *(*int32)(unsafe.Add(a, uint32(b)+220))
	kQ = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < kQ {
		goto aP
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = kR
	if kR != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
aP:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dH
	kS = 13
	CW = m.G1
	CX = *(*int32)(unsafe.Add(a, uint32(CW)+uint32(_consts[130])))
	gr = Fn12112(m, CX, dH, dH)
	a = m.M
	if gr == dH {
		am = kS
		an = dH
		ao = ap
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gr
	i = 0
	kT = m.G1
	CY = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[87])))
	CZ = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[130])))
	C0 = m.Env.PyDict_SetItem(m, CY, CZ, gr)
	a = m.M
	if C0 < i {
		ay = i
		n = b
		f = kS
		az = i
		aA = i
		aB = i
		aC = i
		aD = i
		aE = i
		aF = i
		aG = i
		bJ = ap
		aH = i
		aI = i
		aJ = i
		aK = i
		aL = i
		aM = i
		aN = i
		aO = i
		aP = i
		aQ = i
		goto g
	}
	gs = *(*int32)(unsafe.Add(a, uint32(b)+220))
	kU = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < kU {
		goto aQ
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = kV
	if kV != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
aQ:
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gt
	kW = m.G1
	C1 = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = C1
	dI = 1
	gu = 14
	C2 = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[130])))
	gv = Fn12112(m, C2, b+224, dI)
	a = m.M
	if gv == gt {
		am = gu
		an = gt
		ao = dI
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gv
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gw
	C3 = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[113])))
	gx = Fn12113(m, gv, kX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gx
	if gx == gw {
		am = gu
		an = gw
		ao = dI
		goto c
	}
	kY = 0
	C4 = m.G1
	C5 = *(*int32)(unsafe.Add(a, uint32(C4)+uint32(_consts[87])))
	C6 = m.Env.PyDict_SetItem(m, C5, kX, gx)
	a = m.M
	if C6 < kY {
		jy = gu
		jz = kY
		jA = dI
		goto ak
	}
	gy = *(*int32)(unsafe.Add(a, uint32(b)+212))
	kZ = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < kZ {
		goto aR
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = k0
	if k0 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
aR:
	k1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = k1
	gz = *(*int32)(unsafe.Add(a, uint32(b)+220))
	k2 = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < k2 {
		goto aS
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(gz))) = k3
	if k3 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, gz)
	a = m.M
aS:
	k4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = k4
	dJ = m.G1
	MP = *(*int64)(unsafe.Add(a, uint32(dJ)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = MP
	C7 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = C7
	C8 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = C8
	C9 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = C9
	k5 = 16
	Da = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[133])))
	k6 = Fn12112(m, Da, b+224, 5)
	a = m.M
	if k6 == k4 {
		am = k5
		an = k1
		ao = dI
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = k6
	k7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = k7
	eR = m.G1
	MQ = *(*int64)(unsafe.Add(a, uint32(eR)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = MQ
	Db = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = Db
	Dc = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = Dc
	Dd = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = Dd
	k8 = k7
eP:
	De = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Df = *(*int32)(unsafe.Add(a, uint32(b+224+k8<<2)))
	gA = Fn12113(m, De, Df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gA
	if gA == 0 {
		goto aT
	}
	Dg = m.G1
	Dh = *(*int32)(unsafe.Add(a, uint32(Dg)+uint32(_consts[87])))
	Di = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Dj = *(*int32)(unsafe.Add(a, uint32(b+224+Di<<2)))
	Dk = m.Env.PyDict_SetItem(m, Dh, Dj, gA)
	a = m.M
	if Dk < 0 {
		goto aT
	}
	gB = *(*int32)(unsafe.Add(a, uint32(b)+212))
	k9 = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < k9 {
		goto aU
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = la
	if la != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	lb = *(*int32)(unsafe.Add(a, uint32(b)+216))
	lc = lb + 1
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = lc
	if lb < 4 {
		k8 = lc
		goto eP
	}
	gC = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ld = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < ld {
		goto aV
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = le
	if le != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
aV:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eS
	Dl = m.G1
	Dm = *(*int32)(unsafe.Add(a, uint32(Dl)+uint32(_consts[116])))
	dK = Fn12114(m, Dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dK
	av = 1
	gD = 18
	if dK == eS {
		am = gD
		an = eS
		ao = av
		goto c
	}
	lf = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	Dn = m.G23
	Do = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(Do)+uint32(_consts[118])))
	if lf == Dn {
		goto eQ
	}
	Dp = m.G18
	if lf != Dp {
		goto eR
	}
eQ:
	Dq = Fn12115(m, dK, lg)
	a = m.M
	gE = Dq
eS:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gE
	if gE == 0 {
		am = gD
		an = eS
		ao = av
		goto c
	}
	gF = *(*int32)(unsafe.Add(a, uint32(b)+220))
	lh = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < lh {
		goto aW
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = li
	if li != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
aW:
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gG
	lj = m.G1
	Ds = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[87])))
	Dt = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[118])))
	Du = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Dv = m.Env.PyDict_SetItem(m, Ds, Dt, Du)
	a = m.M
	if gG <= Dv {
		goto eT
	}
	gH = 0
	xl = gH
	xm = gD
	xn = gH
	xo = gG
	xp = gH
	xq = av
eU:
	xr = xl
	xs = xm
	xt = xn
	xu = xo
	xv = xp
	xw = xq
	xx = 0
eV:
	xy = 0
	xz = xr
	xA = xs
	xB = xy
	xC = xt
	xD = xu
	xE = xy
	xF = xv
	xG = xw
	xH = xx
eW:
	xI = xz
	xJ = xA
	xK = xB
	xL = xC
	xM = xD
	xN = xE
	xO = xF
	xP = xG
	xQ = xH
	xR = 0
eX:
	xS = xI
	xT = b
	xU = xJ
	xV = xK
	xW = xL
	xX = xM
	xY = xN
	xZ = 0
	x0 = xO
	x1 = xP
	x2 = xQ
	x3 = xR
eY:
	a7 = 0
	ay = xS
	n = xT
	f = xU
	az = xV
	aA = xW
	aB = xX
	aC = a7
	aD = a7
	aE = xY
	aF = xZ
	aG = x0
	bJ = x1
	aH = x2
	aI = x3
	aJ = a7
	aK = a7
	aL = a7
	aM = a7
	aN = a7
	aO = a7
	aP = a7
	aQ = a7
	goto g
ey:
	BK = m.G1
	*(*int32)(unsafe.Add(a, uint32(BK+1005460+eO+60))) = eQ
	kl = gg + 1
	if kl != 101 {
		eO = eO + 4
		gf = gf + kg
		gg = kl
		goto ex
	}
	goto eB
aX:
	zs = 0
	ay = y8
	n = y9
	f = za
	az = zb
	aA = zc
	aB = zs
	aC = zd
	aD = zs
	aE = ze
	aF = zf
	aG = zg
	bJ = zh
	aH = zi
	aI = zj
	aJ = zk
	aK = zl
	aL = zm
	aM = zn
	aN = zo
	aO = zp
	aP = zq
	aQ = zr
	goto g
aY:
	y7 = 0
	y8 = yP
	y9 = yQ
	za = yR
	zb = yS
	zc = yT
	zd = y7
	ze = yU
	zf = yV
	zg = yW
	zh = yX
	zi = yY
	zj = yZ
	zk = y0
	zl = y1
	zm = y2
	zn = y3
	zo = y4
	zp = y5
	zq = y6
	zr = y7
	goto aX
aZ:
	cG = 0
	yP = yE
	yQ = yF
	yR = yG
	yS = yH
	yT = yI
	yU = yJ
	yV = yK
	yW = yL
	yX = yM
	yY = yN
	yZ = yO
	y0 = cG
	y1 = cG
	y2 = cG
	y3 = cG
	y4 = cG
	y5 = cG
	y6 = cG
	goto aY
a0:
	yE = yu
	yF = yv
	yG = yw
	yH = yx
	yI = yy
	yJ = yz
	yK = 0
	yL = yA
	yM = yB
	yN = yC
	yO = yD
	goto aZ
a1:
	yu = ym
	yv = b
	yw = yn
	yx = yo
	yy = yp
	yz = yq
	yA = yr
	yB = ys
	yC = yt
	yD = 0
	goto a0
a2:
	ym = yf
	yn = yg
	yo = yh
	yp = yi
	yq = 0
	yr = yj
	ys = yk
	yt = yl
	goto a1
c:
	fK = 0
	yf = fK
	yg = am
	yh = an
	yi = fK
	yj = fK
	yk = ao
	yl = fK
	goto a2
d:
	eC = 0
	ym = eC
	yn = aj
	yo = eC
	yp = eC
	yq = ak
	yr = eC
	ys = al
	yt = eC
	goto a1
eZ:
	Cw = m.G1
	kH = m.G5
	*(*int32)(unsafe.Add(a, uint32(Cw)+uint32(_consts[111]))) = kH
	*(*int32)(unsafe.Add(a, uint32(kH))) = h + 9
	if h == 1073741815 {
		goto e0
	}
	Cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(Cx))) = h + 10
e0:
	goto eO
e1:
	Ct = m.G1
	kG = m.G5
	*(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[110]))) = kG
	*(*int32)(unsafe.Add(a, uint32(kG))) = h + 8
	if h < 1073741816 {
		goto eZ
	}
	goto eN
e2:
	Cq = m.G1
	kF = m.G5
	*(*int32)(unsafe.Add(a, uint32(Cq)+uint32(_consts[109]))) = kF
	*(*int32)(unsafe.Add(a, uint32(kF))) = h + 7
	if h != 1073741817 {
		goto e1
	}
	goto eM
e3:
	Cn = m.G1
	kE = m.G5
	*(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[108]))) = kE
	*(*int32)(unsafe.Add(a, uint32(kE))) = h + 6
	if h < 1073741818 {
		goto e2
	}
	goto eL
e4:
	Ck = m.G1
	kD = m.G5
	*(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[107]))) = kD
	*(*int32)(unsafe.Add(a, uint32(kD))) = h + 5
	if h != 1073741819 {
		goto e3
	}
	goto eK
e5:
	Ch = m.G1
	kC = m.G5
	*(*int32)(unsafe.Add(a, uint32(Ch)+uint32(_consts[106]))) = kC
	*(*int32)(unsafe.Add(a, uint32(kC))) = h + 4
	if h < 1073741820 {
		goto e4
	}
	goto eJ
e6:
	Ce = m.G1
	kB = m.G5
	*(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[105]))) = kB
	*(*int32)(unsafe.Add(a, uint32(kB))) = h + 3
	if h != 1073741821 {
		goto e5
	}
	goto eI
e7:
	Cb = m.G1
	kA = m.G5
	*(*int32)(unsafe.Add(a, uint32(Cb)+uint32(_consts[104]))) = kA
	*(*int32)(unsafe.Add(a, uint32(kA))) = h + 2
	if h < 1073741822 {
		goto e6
	}
	goto eH
eF:
	B8 = m.G1
	kz = m.G5
	*(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[103]))) = kz
	*(*int32)(unsafe.Add(a, uint32(kz))) = h + 1
	if h != 1073741823 {
		goto e7
	}
	goto eG
ak:
	cF = 0
	yE = cF
	yF = b
	yG = jy
	yH = cF
	yI = cF
	yJ = cF
	yK = jz
	yL = cF
	yM = jA
	yN = cF
	yO = cF
	goto aZ
i:
	yc = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[102])))
	Me = m.G5
	*(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[102]))) = Me
	yd = *(*int32)(unsafe.Add(a, uint32(jx)))
	if 1073741823 < yd {
		goto a3
	}
	ye = yd + -1
	*(*int32)(unsafe.Add(a, uint32(jx))) = ye
	if ye != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, jx)
	a = m.M
a3:
	X = 0
	ay = X
	n = b
	f = 20
	az = X
	aA = bN
	aB = bG
	aC = bH
	aD = bI
	aE = X
	aF = X
	aG = X
	bJ = av
	aH = X
	aI = X
	aJ = X
	aK = X
	aL = X
	aM = X
	aN = X
	aO = X
	aP = X
	aQ = X
	goto g
A:
	yb = 0
	bG = yb
	bH = fJ
	bI = yb
	goto i
a4:
	ya = 0
	bG = x9
	bH = ya
	bI = ya
	goto i
al:
	yf = jr
	yg = js
	yh = 0
	yi = jt
	yj = ju
	yk = jv
	yl = jw
	goto a2
a5:
	jr = x4
	js = x5
	jt = x6
	ju = x7
	jv = x8
	jw = 0
	goto al
a6:
	xk = 0
	x4 = xk
	x5 = xh
	x6 = xk
	x7 = xi
	x8 = xj
	goto a5
aT:
	xh = k5
	xi = 0
	xj = 1
	goto a6
eR:
	Dr = m.Env.PyObject_GetItem(m, dK, lg)
	a = m.M
	gE = Dr
	goto eS
eT:
	gI = *(*int32)(unsafe.Add(a, uint32(b)+212))
	lk = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < lk {
		goto a7
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = ll
	if ll != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
a7:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bN
	lm = m.Env.PyList_New(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = lm
	if lm == bN {
		bG = bN
		bH = bN
		bI = bN
		goto i
	}
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eT
	Dw = m.G1
	Dx = *(*int32)(unsafe.Add(a, uint32(Dw)+uint32(_consts[116])))
	bm = Fn12114(m, Dx)
	a = m.M
	if bm == eT {
		x9 = eT
		goto a4
	}
	Dy = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(Dy)+uint32(_consts[134])))
	Dz = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	lo = *(*int32)(unsafe.Add(a, uint32(Dz)+72))
	if lo == 0 {
		goto e8
	}
	DA = m.T0[lo].(func(*base.Module, int32, int32) int32)(m, bm, ln)
	a = m.M
	a9 = DA
e9:
	if a9 != 0 {
		goto fa
	}
	bG = eT
	bH = bm
	bI = 0
	goto i
e8:
	DB = m.Env.PyObject_GetAttr(m, bm, ln)
	a = m.M
	a9 = DB
	goto e9
fa:
	lp = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < lp {
		goto a8
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = lq
	if lq != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
a8:
	DC = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	DD = m.G32
	if DC == DD {
		goto fb
	}
	bO = a9
	dN = 0
	eU = bl
	eV = -2147483648
am:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dN
	dO = Fn12116(m, bO, eU, eV)
	a = m.M
	Fn12106(m, dN)
	a = m.M
	lv = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < lv {
		goto a9
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = lw
	if lw != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
a9:
	if dO != 0 {
		goto fc
	}
	fJ = 0
	goto A
fb:
	dL = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	lr = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < lr {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = lr + 1
fd:
	ls = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < ls {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = ls + 1
fe:
	gJ = 1
	gK = b + 224
	lt = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < lt {
		bO = dL
		dN = dM
		eU = gK
		eV = gJ
		goto am
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = lu
	if lu != 0 {
		bO = dL
		dN = dM
		eU = gK
		eV = gJ
		goto am
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	bO = dL
	dN = dM
	eU = gK
	eV = gJ
	goto am
fc:
	lx = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = lx
	DE = m.G1
	DF = *(*int32)(unsafe.Add(a, uint32(DE)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dO
	cO = Fn12116(m, DF, b+228, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cO
	Fn12106(m, lx)
	a = m.M
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gL
	ly = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < ly {
		goto ba
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = lz
	if lz != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
ba:
	if cO == 0 {
		fJ = gL
		goto A
	}
	gM = 0
	DG = m.G1
	DH = *(*int32)(unsafe.Add(a, uint32(DG)+uint32(_consts[96])))
	dP = Fn12117(m, cO, DH)
	a = m.M
	if dP == gM {
		bG = gM
		bH = gL
		bI = gM
		goto i
	}
	lA = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < lA {
		goto bb
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = lB
	if lB != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
bb:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dP
	DI = m.G20
	lC = Fn12116(m, DI, b+228, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = lC
	lD = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < lD {
		gN = lC
		goto ff
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = lE
	if lE != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
fg:
	DJ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	gN = DJ
ff:
	if gN == 0 {
		fJ = dQ
		goto A
	}
	aS = m.Env.PyObject_GetIter(m, gN)
	a = m.M
	if aS == 0 {
		fJ = dQ
		goto A
	}
	DK = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	lF = *(*int32)(unsafe.Add(a, uint32(DK)+112))
	if lF == 0 {
		bG = aS
		bH = dQ
		bI = 0
		goto i
	}
	gO = *(*int32)(unsafe.Add(a, uint32(b)+220))
	lG = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < lG {
		goto bc
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = lH
	if lH != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	DL = *(*int32)(unsafe.Add(a, uint32(b)+188))
	eW = DL
fh:
	dR = m.T0[lF].(func(*base.Module, int32) int32)(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dR
	if dR != 0 {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eW
	lI = m.Env.PyErr_Occurred(m)
	a = m.M
	if lI == 0 {
		goto bd
	}
	DM = m.G37
	DN = *(*int32)(unsafe.Add(a, uint32(DM)))
	DO = Fn12118(m, lI, DN)
	a = m.M
	if DO != 0 {
		goto fj
	}
	x9 = aS
	goto a4
an:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = jq
	bG = aS
	bH = 0
	bI = jp
	goto i
fk:
	jp = jn
	jq = fI
	goto an
be:
	xa = m.G1
	L6 = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = L6
	Ma = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Ma
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fH
	Mb = *(*int32)(unsafe.Add(a, uint32(fH)+8))
	xb = 2
	xc = Mb + xb
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = xc
	xd = *(*int32)(unsafe.Add(a, uint32(fH)+16))
	fI = xd<<25>>31 + int32(uint32(xd)>>(uint(xb)%32))&7
	jn = Fn12123(m, b+192, xc, fI)
	a = m.M
	if jn != 0 {
		goto fl
	}
	jp = 0
	jq = fI
	goto an
bd:
	lM = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < lM {
		goto bf
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = lN
	if lN != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bf:
	lO = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[102])))
	DV = m.G5
	*(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[102]))) = DV
	lP = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < lP {
		goto bg
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = lQ
	if lQ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
bg:
	lR = 0
	lS = m.G1
	DW = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[87])))
	DX = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[115])))
	DY = *(*int32)(unsafe.Add(a, uint32(b)+212))
	DZ = m.Env.PyDict_SetItem(m, DW, DX, DY)
	a = m.M
	if lR <= DZ {
		goto fm
	}
	w7 = 20
	w8 = lR
fn:
	w9 = 0
	x4 = w9
	x5 = w7
	x6 = w8
	x7 = w9
	x8 = av
	goto a5
fj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bd
fi:
	lJ = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[102]))) = dR
	lK = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < lK {
		gQ = dR
		goto bh
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(gP))) = lL
	if lL != 0 {
		gQ = dR
		goto bh
	}
	m.Env.X_Py_Dealloc(m, gP)
	a = m.M
	DP = m.G1
	DQ = *(*int32)(unsafe.Add(a, uint32(DP)+uint32(_consts[102])))
	gQ = DQ
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	DR = m.G1
	dS = m.Env.PyObject_Repr(m, gQ)
	a = m.M
	if dS == 0 {
		gR = 0
		*(*int32)(unsafe.Add(a, uint32(b)+220)) = gR
		*(*int32)(unsafe.Add(a, uint32(b)+188)) = eW
		bG = aS
		bH = gR
		bI = gR
		goto i
	}
	DS = *(*int32)(unsafe.Add(a, uint32(DR)+uint32(_consts[92])))
	DT = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	DU = m.G15
	if DT == DU {
		*(*int32)(unsafe.Add(a, uint32(b)+220)) = dS
		fH = dS
		goto be
	}
	gS = Fn12119(m, dS, DS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gS
	if gS != 0 {
		fH = gS
		goto be
	}
	jp = 0
	jq = eW
	goto an
fm:
	gU = *(*int32)(unsafe.Add(a, uint32(b)+212))
	lT = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < lT {
		goto bi
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = lU
	if lU != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
bi:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dT
	D0 = m.G1
	D1 = *(*int32)(unsafe.Add(a, uint32(D0)+uint32(_consts[116])))
	lV = Fn12114(m, D1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = lV
	gV = 21
	if lV == dT {
		aj = gV
		ak = dT
		al = av
		goto d
	}
	D2 = m.G1
	D3 = *(*int32)(unsafe.Add(a, uint32(D2)+uint32(_consts[138])))
	cP = Fn12114(m, D3)
	a = m.M
	if cP == 0 {
		aj = gV
		ak = dT
		al = av
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cP
	D4 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = D4
	aq = m.Env.PyTuple_FromArray(m, b+224, int32(2))
	a = m.M
	if aq == 0 {
		J = 0
		ay = J
		n = b
		f = gV
		az = J
		aA = J
		aB = cP
		aC = J
		aD = J
		aE = dT
		aF = J
		aG = J
		bJ = av
		aH = J
		aI = J
		aJ = J
		aK = J
		aL = J
		aM = J
		aN = J
		aO = J
		aP = J
		aQ = J
		goto g
	}
	gW = *(*int32)(unsafe.Add(a, uint32(b)+212))
	lW = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < lW {
		goto bj
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = lX
	if lX != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	lY = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < lY {
		goto bk
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = lZ
	if lZ != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
bk:
	l1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < l1 {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = l1 + 1
fo:
	l2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = l2
	l3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < l3 {
		l6 = l2
		goto fp
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = l4
	if l4 != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
fq:
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if 1 < l5 {
		goto bl
	}
	l6 = l5
fp:
	gX = l6
fr:
	bP = *(*int32)(unsafe.Add(a, uint32(aq+16+gX<<2)))
	l7 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < l7 {
		l8 = gX
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = l7 + 1
	D5 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	l8 = D5
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = l8 + 1
	l9 = m.G1
	D6 = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[87])))
	D7 = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[139])))
	D8 = m.Env.PyDict_SetItem(m, D6, D7, bP)
	a = m.M
	if 0 <= D8 {
		goto ft
	}
	jl = 21
	jm = bP
bm:
	wi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = wi
	wj = jl
	wk = jm
	wl = wi
fu:
	wm = 0
	wn = wm
	wo = wj
	wp = wm
	wq = aq
	wr = wk
	ws = wl
	wt = 1
fv:
	wu = wn
	wv = wo
	ww = wp
	wx = wq
	wy = wr
	wz = ws
	wA = wt
	wB = 0
fw:
	wC = 0
	wD = wu
	wE = wv
	wF = wC
	wG = ww
	wH = wx
	wI = wy
	wJ = wC
	wK = wz
	wL = wA
	wM = wB
fx:
	bh = 0
	wN = wD
	wO = wE
	wP = wF
	wQ = wG
	wR = wH
	wS = wI
	wT = wJ
	wU = bh
	wV = wK
	wW = wL
	wX = wM
	wY = bh
	wZ = bh
	w0 = bh
	w1 = bh
	w2 = bh
	w3 = bh
	w4 = bh
	w5 = bh
fy:
	w6 = 0
	ay = wN
	n = b
	f = wO
	az = wP
	aA = wQ
	aB = wR
	aC = w6
	aD = wS
	aE = wT
	aF = wU
	aG = wV
	bJ = wW
	aH = wX
	aI = wY
	aJ = wZ
	aK = w0
	aL = w1
	aM = w2
	aN = w3
	aO = w4
	aP = w5
	aQ = w6
	goto g
ao:
	wh = 0
	xl = wh
	xm = jh
	xn = ji
	xo = jj
	xp = wh
	xq = jk
	goto eU
bl:
	mC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = mC
	mD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < mD {
		goto bn
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = mE
	if mE != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bn:
	g5 = m.G1
	EB = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[87])))
	EC = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[112])))
	ED = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[140])))
	EE = m.Env.PyDict_SetItem(m, EB, EC, ED)
	a = m.M
	if 0 <= EE {
		goto fz
	}
	w7 = 25
	w8 = mC
	goto fn
ft:
	ma = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ma {
		goto bo
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = mb
	if mb != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bo:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eX
	D9 = m.G1
	Ea = *(*int32)(unsafe.Add(a, uint32(D9)+uint32(_consts[139])))
	eY = Fn12114(m, Ea)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eY
	mc = 22
	if eY == eX {
		jl = mc
		jm = eX
		goto bm
	}
	Eb = m.G5
	if eY == Eb {
		md = 0
		*(*int32)(unsafe.Add(a, uint32(b)+208)) = md
		me = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = me + 19215
		Ec = m.G4
		Ed = *(*int32)(unsafe.Add(a, uint32(Ec)))
		Ee = m.Env.PyErr_Format(m, Ed, me+98657, b+128)
		a = m.M
		jh = 22
		ji = md
		jj = aq
		jk = 1
		goto ao
	}
	Ef = m.G1
	Eg = *(*int32)(unsafe.Add(a, uint32(Ef)+uint32(_consts[141])))
	mf = Fn12120(m, eY, Eg, b+180, b+188)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = mf
	if mf == 0 {
		jl = mc
		jm = eX
		goto bm
	}
	gY = *(*int32)(unsafe.Add(a, uint32(b)+212))
	mg = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < mg {
		goto bp
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = mh
	if mh != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
bp:
	mi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = mi
	dU = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = mi
	Eh = *(*int32)(unsafe.Add(a, uint32(b)+188))
fA:
	gZ = 22
	mj = 0
	Ei = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Ej = Fn12121(m, dU, Ei, b+184, b+220, b+212, Eh)
	a = m.M
	switch Ej + 1 {
	case 0:
		bQ = mj
		bR = gZ
		goto l
	case 1:
		goto fB
	default:
	}
	mk = 0
	ml = m.G1
	Ek = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[87])))
	El = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[142])))
	Em = *(*int32)(unsafe.Add(a, uint32(b)+220))
	En = m.Env.PyDict_SetItem(m, Ek, El, Em)
	a = m.M
	if En < mk {
		bQ = mk
		bR = gZ
		goto l
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	mm = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < mm {
		goto bq
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = mn
	if mn != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
bq:
	g1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g1
	mo = m.G1
	Eo = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[87])))
	Ep = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[143])))
	Eq = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Er = m.Env.PyDict_SetItem(m, Eo, Ep, Eq)
	a = m.M
	if Er < g1 {
		bQ = g1
		bR = gZ
		goto l
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	mp = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < mp {
		goto br
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = mq
	if mq != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
br:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dV
	Es = m.G1
	Et = *(*int32)(unsafe.Add(a, uint32(Es)+uint32(_consts[142])))
	mr = Fn12114(m, Et)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = mr
	eZ = 23
	if mr == dV {
		bQ = dV
		bR = eZ
		goto l
	}
	Eu = m.G1
	Ev = *(*int32)(unsafe.Add(a, uint32(Eu)+uint32(_consts[115])))
	ms = Fn12114(m, Ev)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ms
	if ms == 0 {
		bQ = dV
		bR = eZ
		goto l
	}
	Ew = m.G1
	Ex = *(*int32)(unsafe.Add(a, uint32(Ew)+uint32(_consts[143])))
	cQ = Fn12114(m, Ex)
	a = m.M
	if cQ == 0 {
		bQ = dV
		bR = eZ
		goto l
	}
	Ey = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Ez = *(*int32)(unsafe.Add(a, uint32(b)+212))
	EA = m.Env.PyObject_SetItem(m, Ey, cQ, Ez)
	a = m.M
	if 0 <= EA {
		goto fC
	}
	bQ = cQ
	bR = eZ
l:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bQ
	wj = bR
	wk = dU
	wl = mj
	goto fu
fB:
	mz = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < mz {
		goto bs
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = mA
	if mA != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
bs:
	mB = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if mB < 2 {
		gX = mB
		goto fr
	}
	goto bl
fC:
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	mt = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < mt {
		goto bt
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = mu
	if mu != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	mv = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < mv {
		goto bu
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = mw
	if mw != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
bu:
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	mx = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < mx {
		goto bv
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = my
	if my != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	goto fA
fz:
	cR = 0
	aT = m.Env.PyList_New(m, cR)
	a = m.M
	if aT == cR {
		bU = cR
		goto B
	}
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dW
	EF = m.G1
	EG = *(*int32)(unsafe.Add(a, uint32(EF)+uint32(_consts[116])))
	e0 = Fn12114(m, EG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = e0
	if e0 == dW {
		bU = dW
		goto B
	}
	EH = m.G5
	if e0 != EH {
		goto fD
	}
	mF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = mF + 22052
	EI = m.G4
	EJ = *(*int32)(unsafe.Add(a, uint32(EI)))
	EK = m.Env.PyErr_Format(m, EJ, mF+98657, b)
	a = m.M
	bU = dW
B:
	m1 = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[103])))
	Fa = m.G5
	*(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[103]))) = Fa
	he = 28
	m2 = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < m2 {
		dx = he
		dy = cR
		dz = aT
		dA = bU
		dB = av
		goto o
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = m3
	if m3 != 0 {
		dx = he
		dy = cR
		dz = aT
		dA = bU
		dB = av
		goto o
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
	dx = he
	dy = cR
	dz = aT
	dA = bU
	dB = av
o:
	wg = 0
	wn = wg
	wo = dx
	wp = dy
	wq = dz
	wr = dA
	ws = wg
	wt = dB
	goto fv
fE:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	m4 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < m4 {
		goto bw
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = m5
	if m5 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
bw:
	m6 = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[103])))
	Fb = m.G5
	*(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[103]))) = Fb
	m7 = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < m7 {
		goto bx
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = m8
	if m8 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
bx:
	m9 = 0
	e3 = 1
	na = m.G1
	Fc = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[87])))
	Fd = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[119])))
	Fe = m.Env.PyDict_SetItem(m, Fc, Fd, aT)
	a = m.M
	if m9 <= Fe {
		goto fF
	}
	jh = 28
	ji = m9
	jj = aT
	jk = e3
	goto ao
fD:
	EL = m.G1
	EM = *(*int32)(unsafe.Add(a, uint32(EL)+uint32(_consts[134])))
	bS = Fn12120(m, e0, EM, b+180, b+188)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bS
	if bS == 0 {
		bU = dW
		goto B
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	mG = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < mG {
		goto by
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(g6))) = mH
	if mH != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, g6)
	a = m.M
by:
	mI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = mI
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = mI
	EN = *(*int32)(unsafe.Add(a, uint32(b)+188))
bz:
	EO = *(*int32)(unsafe.Add(a, uint32(b)+180))
	EP = Fn12121(m, bS, EO, b+216, 0, b+208, EN)
	a = m.M
	switch EP + 1 {
	case 0:
		goto p
	case 1:
		goto fE
	default:
	}
	mJ = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[103])))
	EQ = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[103]))) = EQ
	mK = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < mK {
		goto bA
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = mL
	if mL != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
bA:
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = g8
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g8
	ER = m.G1
	ES = *(*int32)(unsafe.Add(a, uint32(ER)+uint32(_consts[130])))
	dX = Fn12114(m, ES)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dX
	if dX == g8 {
		goto p
	}
	ET = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(ET)+uint32(_consts[144])))
	EU = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	mN = *(*int32)(unsafe.Add(a, uint32(EU)+72))
	if mN == 0 {
		goto fG
	}
	EV = m.T0[mN].(func(*base.Module, int32, int32) int32)(m, dX, mM)
	a = m.M
	ba = EV
fH:
	if ba == 0 {
		goto p
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	mO = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < mO {
		goto bB
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = mP
	if mP != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	EX = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	EY = m.G32
	if EX == EY {
		goto fI
	}
	bT = ba
	e1 = -2147483647
	e2 = bl
ap:
	EZ = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = EZ
	E0 = m.G1
	E1 = *(*int32)(unsafe.Add(a, uint32(E0)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = E1
	aU = Fn12116(m, bT, e2, e1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aU
	E2 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn12106(m, E2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	mU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < mU {
		goto bC
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = mV
	if mV != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bC:
	if aU == 0 {
		goto p
	}
	E3 = m.G33
	if aU == E3 {
		goto bD
	}
	E4 = m.G34
	if aU == E4 {
		goto bD
	}
	E5 = m.G5
	if aU != E5 {
		goto fJ
	}
bD:
	E6 = m.G33
	mX = base.B2i32(aU == E6)
fK:
	mY = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < mY {
		goto bE
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = mZ
	if mZ != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bE:
	m0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = m0
	if mX == m0 {
		goto bz
	}
	E7 = m.G1
	E8 = *(*int32)(unsafe.Add(a, uint32(E7)+uint32(_consts[103])))
	E9 = Fn12122(m, aT, E8)
	a = m.M
	if E9 == 0 {
		goto bz
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	bU = bS
	goto B
fG:
	EW = m.Env.PyObject_GetAttr(m, dX, mM)
	a = m.M
	ba = EW
	goto fH
fI:
	ha = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ha
	dY = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	mQ = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < mQ {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(ha))) = mQ + 1
fL:
	mR = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < mR {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = mR + 1
fM:
	hb = 2
	hc = b + 224
	mS = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < mS {
		bT = dY
		e1 = hb
		e2 = hc
		goto ap
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = mT
	if mT != 0 {
		bT = dY
		e1 = hb
		e2 = hc
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	bT = dY
	e1 = hb
	e2 = hc
	goto ap
fJ:
	mW = m.Env.PyObject_IsTrue(m, aU)
	a = m.M
	if mW < 0 {
		goto p
	}
	mX = mW
	goto fK
fF:
	nb = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < nb {
		goto bF
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = nc
	if nc != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bF:
	cS = 0
	aV = m.Env.PyList_New(m, cS)
	a = m.M
	if aV == cS {
		bX = cS
		goto C
	}
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dZ
	Ff = m.G1
	Fg = *(*int32)(unsafe.Add(a, uint32(Ff)+uint32(_consts[116])))
	bV = Fn12114(m, Fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bV
	if bV == dZ {
		bX = dZ
		goto C
	}
	Fh = m.G5
	if bV != Fh {
		goto fN
	}
	nd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = nd + 22052
	Fi = m.G4
	Fj = *(*int32)(unsafe.Add(a, uint32(Fi)))
	Fk = m.Env.PyErr_Format(m, Fj, nd+98657, b+16)
	a = m.M
	bX = dZ
C:
	nB = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[104])))
	FJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[104]))) = FJ
	hq = 29
	nC = *(*int32)(unsafe.Add(a, uint32(hp)))
	if nC <= 1073741823 {
		goto fO
	}
	dx = hq
	dy = cS
	dz = aV
	dA = bX
	dB = e3
	goto o
fP:
	nL = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < nL {
		goto bG
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = nM
	if nM != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bG:
	cT = 0
	aX = m.Env.PyList_New(m, cT)
	a = m.M
	if aX == cT {
		b0 = cT
		goto D
	}
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d3
	FO = m.G1
	FP = *(*int32)(unsafe.Add(a, uint32(FO)+uint32(_consts[116])))
	bY = Fn12114(m, FP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bY
	if bY == d3 {
		b0 = d3
		goto D
	}
	FQ = m.G5
	if bY != FQ {
		goto fQ
	}
	nN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = nN + 22052
	FR = m.G4
	FS = *(*int32)(unsafe.Add(a, uint32(FR)))
	FT = m.Env.PyErr_Format(m, FS, nN+98657, b+32)
	a = m.M
	b0 = d3
D:
	ob = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[105])))
	Gk = m.G5
	*(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[105]))) = Gk
	hD = 30
	oc = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < oc {
		S = hD
		T = aX
		U = b0
		V = e6
		W = cT
		goto b
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = od
	if od != 0 {
		S = hD
		T = aX
		U = b0
		V = e6
		W = cT
		goto b
	}
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
	S = hD
	T = aX
	U = b0
	V = e6
	W = cT
b:
	jf = 0
	wu = jf
	wv = S
	ww = jf
	wx = T
	wy = U
	wz = jf
	wA = V
	wB = W
	goto fw
fO:
	nK = nC + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = nK
	if nK != 0 {
		dx = hq
		dy = cS
		dz = aV
		dA = bX
		dB = e3
		goto o
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
	dx = hq
	dy = cS
	dz = aV
	dA = bX
	dB = e3
	goto o
fR:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	nD = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < nD {
		goto bH
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = nE
	if nE != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bH:
	nF = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[104])))
	FK = m.G5
	*(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[104]))) = FK
	nG = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < nG {
		goto bI
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = nH
	if nH != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
bI:
	nI = 0
	e6 = 1
	nJ = m.G1
	FL = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[87])))
	FM = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[120])))
	FN = m.Env.PyDict_SetItem(m, FL, FM, aV)
	a = m.M
	if nI <= FN {
		goto fP
	}
	jh = 29
	ji = nI
	jj = aV
	jk = e6
	goto ao
fN:
	Fl = m.G1
	Fm = *(*int32)(unsafe.Add(a, uint32(Fl)+uint32(_consts[134])))
	bW = Fn12120(m, bV, Fm, b+216, b+188)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bW
	if bW == 0 {
		bX = dZ
		goto C
	}
	ne = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ne {
		goto bJ
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = nf
	if nf != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	Fn = *(*int32)(unsafe.Add(a, uint32(b)+188))
bK:
	Fo = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fp = Fn12121(m, bW, Fo, b+180, 0, b+204, Fn)
	a = m.M
	switch Fp + 1 {
	case 0:
		goto q
	case 1:
		goto fR
	default:
	}
	ng = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[104])))
	Fq = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[104]))) = Fq
	nh = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < nh {
		goto bL
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = ni
	if ni != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
bL:
	nj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = nj
	Fr = m.G1
	Fs = *(*int32)(unsafe.Add(a, uint32(Fr)+uint32(_consts[130])))
	d0 = Fn12114(m, Fs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d0
	if d0 == nj {
		goto q
	}
	Ft = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(Ft)+uint32(_consts[145])))
	Fu = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	nl = *(*int32)(unsafe.Add(a, uint32(Fu)+72))
	if nl == 0 {
		goto fS
	}
	Fv = m.T0[nl].(func(*base.Module, int32, int32) int32)(m, d0, nk)
	a = m.M
	hh = Fv
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = hh
	if hh == 0 {
		goto q
	}
	hi = *(*int32)(unsafe.Add(a, uint32(b)+212))
	nm = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < nm {
		goto bM
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = nn
	if nn != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
bM:
	no = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = no
	hj = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fx = *(*int32)(unsafe.Add(a, uint32(hj)+4))
	Fy = m.G32
	if Fx != Fy {
		e4 = -2147483647
		d2 = no
		e5 = bl
		goto aq
	}
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(hj)+12))
	np = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < np {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = np + 1
fU:
	nq = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < nq {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(hk))) = nq + 1
fV:
	hl = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = hk
	hm = 2
	hn = b + 224
	nr = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < nr {
		e4 = hm
		d2 = d1
		e5 = hn
		goto aq
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(hl))) = ns
	if ns != 0 {
		e4 = hm
		d2 = d1
		e5 = hn
		goto aq
	}
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
	e4 = hm
	d2 = d1
	e5 = hn
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d2
	Fz = m.G1
	FA = *(*int32)(unsafe.Add(a, uint32(Fz)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = FA
	FB = *(*int32)(unsafe.Add(a, uint32(b)+220))
	aW = Fn12116(m, FB, e5, e4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aW
	Fn12106(m, d2)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(b)+220))
	nt = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < nt {
		goto bN
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = nu
	if nu != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
bN:
	nv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = nv
	if aW == nv {
		goto q
	}
	FC = m.G33
	if aW == FC {
		goto bO
	}
	FD = m.G34
	if aW == FD {
		goto bO
	}
	FE = m.G5
	if aW != FE {
		goto fW
	}
bO:
	FF = m.G33
	nx = base.B2i32(aW == FF)
fX:
	ny = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ny {
		goto bP
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = nz
	if nz != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bP:
	nA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = nA
	if nx == nA {
		goto bK
	}
	FG = m.G1
	FH = *(*int32)(unsafe.Add(a, uint32(FG)+uint32(_consts[104])))
	FI = Fn12122(m, aV, FH)
	a = m.M
	if FI == 0 {
		goto bK
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	bX = bW
	goto C
fS:
	Fw = m.Env.PyObject_GetAttr(m, d0, nk)
	a = m.M
	hh = Fw
	goto fT
fW:
	nw = m.Env.PyObject_IsTrue(m, aW)
	a = m.M
	if nw < 0 {
		goto q
	}
	nx = nw
	goto fX
m:
	jg = 0
	xr = jg
	xs = dt
	xt = jg
	xu = du
	xv = jg
	xw = dv
	xx = dw
	goto eV
bQ:
	fG = 0
	jr = fG
	js = we
	jt = fG
	ju = fG
	jv = wf
	jw = fG
	goto al
fY:
	oe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = oe
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = oe
	of = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < of {
		goto bR
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = og
	if og != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
bR:
	oh = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[105])))
	Gl = m.G5
	*(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[105]))) = Gl
	oi = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < oi {
		goto bS
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(hE))) = oj
	if oj != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
bS:
	ok = 0
	fa = 1
	ol = m.G1
	Gm = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[87])))
	Gn = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[121])))
	Go = m.Env.PyDict_SetItem(m, Gm, Gn, aX)
	a = m.M
	if ok <= Go {
		goto fZ
	}
	dt = 30
	du = aX
	dv = fa
	dw = ok
	goto m
fQ:
	FU = m.G1
	FV = *(*int32)(unsafe.Add(a, uint32(FU)+uint32(_consts[134])))
	nO = Fn12120(m, bY, FV, b+180, b+188)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = nO
	if nO == 0 {
		b0 = d3
		goto D
	}
	nP = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < nP {
		goto bT
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = nQ
	if nQ != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bT:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	FW = *(*int32)(unsafe.Add(a, uint32(b)+188))
bU:
	nR = 0
	FX = *(*int32)(unsafe.Add(a, uint32(b)+180))
	FY = Fn12121(m, d4, FX, b+216, nR, b+220, FW)
	a = m.M
	switch FY + 1 {
	case 0:
		cU = nR
		goto r
	case 1:
		goto fY
	default:
	}
	nS = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[105])))
	FZ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[105]))) = FZ
	nT = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < nT {
		goto bV
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(hs))) = nU
	if nU != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
bV:
	ht = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ht
	F0 = m.G1
	F1 = *(*int32)(unsafe.Add(a, uint32(F0)+uint32(_consts[130])))
	bn = Fn12114(m, F1)
	a = m.M
	if bn == ht {
		cU = ht
		goto r
	}
	F2 = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(F2)+uint32(_consts[146])))
	F3 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	nW = *(*int32)(unsafe.Add(a, uint32(F3)+72))
	if nW == 0 {
		goto f0
	}
	F4 = m.T0[nW].(func(*base.Module, int32, int32) int32)(m, bn, nV)
	a = m.M
	hu = F4
f1:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = hu
	if hu != 0 {
		goto f2
	}
	cU = bn
r:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	b0 = d4
	goto D
f3:
	cU = oa
	goto r
f0:
	F5 = m.Env.PyObject_GetAttr(m, bn, nV)
	a = m.M
	hu = F5
	goto f1
f2:
	nX = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < nX {
		goto bW
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = nY
	if nY != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bW:
	hv = *(*int32)(unsafe.Add(a, uint32(b)+212))
	F6 = *(*int32)(unsafe.Add(a, uint32(hv)+4))
	F7 = m.G32
	if F6 == F7 {
		goto f4
	}
	d6 = 0
	e7 = -2147483647
	e8 = bl
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d6
	F8 = m.G1
	F9 = *(*int32)(unsafe.Add(a, uint32(F8)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = F9
	Ga = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Gb = Fn12116(m, Ga, e8, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Gb
	Fn12106(m, d6)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(b)+212))
	n3 = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < n3 {
		goto bX
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = n4
	if n4 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
bX:
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = hB
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if bZ == hB {
		cU = hB
		goto r
	}
	Gc = m.G33
	if bZ == Gc {
		goto bY
	}
	Gd = m.G34
	if bZ == Gd {
		goto bY
	}
	Ge = m.G5
	if bZ != Ge {
		goto f5
	}
bY:
	Gf = m.G33
	e9 = bZ
	n7 = base.B2i32(bZ != Gf)
f6:
	n8 = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < n8 {
		goto bZ
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = n9
	if n9 != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	if n7 != 0 {
		goto bU
	}
	oa = 0
	Gh = m.G1
	Gi = *(*int32)(unsafe.Add(a, uint32(Gh)+uint32(_consts[105])))
	Gj = Fn12122(m, aX, Gi)
	a = m.M
	if Gj == oa {
		goto bU
	}
	goto f3
f4:
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(hv)+12))
	nZ = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < nZ {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = nZ + 1
f7:
	n0 = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < n0 {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(hw))) = n0 + 1
f8:
	hx = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = hw
	hy = 2
	hz = b + 224
	n1 = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < n1 {
		d6 = d5
		e7 = hy
		e8 = hz
		goto ar
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = n2
	if n2 != 0 {
		d6 = d5
		e7 = hy
		e8 = hz
		goto ar
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
	d6 = d5
	e7 = hy
	e8 = hz
	goto ar
f5:
	n5 = 0
	n6 = m.Env.PyObject_IsTrue(m, bZ)
	a = m.M
	if n6 < n5 {
		cU = n5
		goto r
	}
	Gg = *(*int32)(unsafe.Add(a, uint32(b)+220))
	e9 = Gg
	n7 = base.B2i32(n6 == 0)
	goto f6
fZ:
	om = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < om {
		goto b0
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = on
	if on != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
b0:
	cV = 0
	aY = m.Env.PyList_New(m, cV)
	a = m.M
	if aY == cV {
		b3 = cV
		goto E
	}
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d7
	Gp = m.G1
	Gq = *(*int32)(unsafe.Add(a, uint32(Gp)+uint32(_consts[116])))
	fb = Fn12114(m, Gq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fb
	if fb == d7 {
		b3 = d7
		goto E
	}
	Gr = m.G5
	if fb != Gr {
		goto f9
	}
	oo = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oo + 22052
	Gs = m.G4
	Gt = *(*int32)(unsafe.Add(a, uint32(Gs)))
	Gu = m.Env.PyErr_Format(m, Gt, oo+98657, b+48)
	a = m.M
	b3 = d7
E:
	oN = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[106])))
	GW = m.G5
	*(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[106]))) = GW
	hL = 31
	oO = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < oO {
		S = hL
		T = aY
		U = b3
		V = fa
		W = cV
		goto b
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(hK))) = oP
	if oP != 0 {
		S = hL
		T = aY
		U = b3
		V = fa
		W = cV
		goto b
	}
	m.Env.X_Py_Dealloc(m, hK)
	a = m.M
	S = hL
	T = aY
	U = b3
	V = fa
	W = cV
	goto b
ga:
	oQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = oQ
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = oQ
	oR = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < oR {
		goto b1
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = oS
	if oS != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
b1:
	oT = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[106])))
	GX = m.G5
	*(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[106]))) = GX
	oU = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < oU {
		goto b2
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(hM))) = oV
	if oV != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
b2:
	oW = 0
	bp = 1
	oX = m.G1
	GY = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[87])))
	GZ = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[122])))
	G2 = m.Env.PyDict_SetItem(m, GY, GZ, aY)
	a = m.M
	if oW <= G2 {
		goto gb
	}
	dt = 31
	du = aY
	dv = bp
	dw = oW
	goto m
f9:
	Gv = m.G1
	Gw = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[134])))
	op = Fn12120(m, fb, Gw, b+216, b+188)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = op
	if op == 0 {
		b3 = d7
		goto E
	}
	hF = *(*int32)(unsafe.Add(a, uint32(b)+220))
	oq = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < oq {
		goto b3
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = or
	if or != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
b3:
	os = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = os
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = os
	Gx = *(*int32)(unsafe.Add(a, uint32(b)+188))
b4:
	ot = 0
	Gy = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Gz = Fn12121(m, d8, Gy, b+180, ot, b+212, Gx)
	a = m.M
	switch Gz + 1 {
	case 0:
		cW = ot
		goto s
	case 1:
		goto ga
	default:
	}
	ou = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[106])))
	GA = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[106]))) = GA
	ov = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < ov {
		goto b5
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = ow
	if ow != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, hG)
	a = m.M
b5:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d9
	GB = m.G1
	GC = *(*int32)(unsafe.Add(a, uint32(GB)+uint32(_consts[130])))
	bo = Fn12114(m, GC)
	a = m.M
	if bo == d9 {
		cW = d9
		goto s
	}
	GD = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(GD)+uint32(_consts[147])))
	GE = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	oy = *(*int32)(unsafe.Add(a, uint32(GE)+72))
	if oy == 0 {
		goto gc
	}
	GF = m.T0[oy].(func(*base.Module, int32, int32) int32)(m, bo, ox)
	a = m.M
	bb = GF
gd:
	if bb != 0 {
		goto ge
	}
	cW = bo
s:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cW
	b3 = d8
	goto E
gf:
	cW = oM
	goto s
gc:
	GG = m.Env.PyObject_GetAttr(m, bo, ox)
	a = m.M
	bb = GG
	goto gd
ge:
	oz = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < oz {
		goto b6
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = oA
	if oA != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
b6:
	GH = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	GI = m.G32
	if GH == GI {
		goto gg
	}
	b1 = bb
	fc = bl
	fd = -2147483647
as:
	GJ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = GJ
	GK = m.G1
	GL = *(*int32)(unsafe.Add(a, uint32(GK)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = GL
	GM = Fn12116(m, b1, fc, fd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = GM
	GN = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn12106(m, GN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	oF = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < oF {
		goto b7
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = oG
	if oG != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
b7:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if b2 == 0 {
		cW = d9
		goto s
	}
	GO = m.G33
	if b2 == GO {
		goto b8
	}
	GP = m.G34
	if b2 == GP {
		goto b8
	}
	GQ = m.G5
	if b2 != GQ {
		goto gh
	}
b8:
	GR = m.G33
	fe = b2
	oJ = base.B2i32(b2 != GR)
gi:
	oK = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < oK {
		goto b9
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = oL
	if oL != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	if oJ != 0 {
		goto b4
	}
	oM = 0
	GT = m.G1
	GU = *(*int32)(unsafe.Add(a, uint32(GT)+uint32(_consts[106])))
	GV = Fn12122(m, aY, GU)
	a = m.M
	if GV == oM {
		goto b4
	}
	goto gf
gg:
	hH = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = hH
	ea = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	oB = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < oB {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(hH))) = oB + 1
gj:
	oC = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < oC {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = oC + 1
gk:
	hI = 2
	hJ = b + 224
	oD = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < oD {
		b1 = ea
		fc = hJ
		fd = hI
		goto as
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = oE
	if oE != 0 {
		b1 = ea
		fc = hJ
		fd = hI
		goto as
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	b1 = ea
	fc = hJ
	fd = hI
	goto as
gh:
	oH = 0
	oI = m.Env.PyObject_IsTrue(m, b2)
	a = m.M
	if oI < oH {
		cW = oH
		goto s
	}
	GS = *(*int32)(unsafe.Add(a, uint32(b)+212))
	fe = GS
	oJ = base.B2i32(oI == 0)
	goto gi
gb:
	oY = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < oY {
		goto ca
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = oZ
	if oZ != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ca:
	o0 = 32
	G8 = m.G1
	G9 = *(*int32)(unsafe.Add(a, uint32(G8)+uint32(_consts[122])))
	cX = Fn12114(m, G9)
	a = m.M
	if cX == 0 {
		we = o0
		wf = bp
		goto bQ
	}
	o1 = 0
	o2 = m.G1
	Ha = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[87])))
	Hb = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[123])))
	Hc = m.Env.PyDict_SetItem(m, Ha, Hb, cX)
	a = m.M
	if Hc < o1 {
		da = o0
		db = cX
		dc = bp
		dd = o1
		goto n
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < o3 {
		goto cb
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = o4
	if o4 != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
cb:
	hN = 0
	o5 = 33
	cY = m.Env.PyList_New(m, hN)
	a = m.M
	if cY == hN {
		aj = o5
		ak = hN
		al = bp
		goto d
	}
	o6 = 0
	o7 = m.G1
	Hd = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[87])))
	He = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[124])))
	Hf = m.Env.PyDict_SetItem(m, Hd, He, cY)
	a = m.M
	if Hf < o6 {
		da = o5
		db = cY
		dc = bp
		dd = o6
		goto n
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < o8 {
		goto cc
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = o9
	if o9 != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
cc:
	cZ = 0
	aZ = m.Env.PyList_New(m, cZ)
	a = m.M
	if aZ == cZ {
		b6 = cZ
		goto F
	}
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eb
	Hg = m.G1
	Hh = *(*int32)(unsafe.Add(a, uint32(Hg)+uint32(_consts[116])))
	ff = Fn12114(m, Hh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ff
	if ff == eb {
		b6 = eb
		goto F
	}
	Hi = m.G5
	if ff != Hi {
		goto gl
	}
	pa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pa + 22052
	Hj = m.G4
	Hk = *(*int32)(unsafe.Add(a, uint32(Hj)))
	Hl = m.Env.PyErr_Format(m, Hk, pa+98657, b+64)
	a = m.M
	b6 = eb
F:
	pw = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[107])))
	HL = m.G5
	*(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[107]))) = HL
	hW = 34
	px = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < px {
		S = hW
		T = aZ
		U = b6
		V = bp
		W = cZ
		goto b
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(hV))) = py
	if py != 0 {
		S = hW
		T = aZ
		U = b6
		V = bp
		W = cZ
		goto b
	}
	m.Env.X_Py_Dealloc(m, hV)
	a = m.M
	S = hW
	T = aZ
	U = b6
	V = bp
	W = cZ
	goto b
a:
	ay = p
	n = b
	f = q
	az = r
	aA = s
	aB = 0
	aC = t
	aD = u
	aE = v
	aF = w
	aG = x
	bJ = y
	aH = z
	aI = A
	aJ = B
	aK = C
	aL = D
	aM = E
	aN = F
	aO = G
	aP = H
	aQ = I
	goto g
cd:
	wd = 0
	p = vW
	q = vX
	r = vY
	s = vZ
	t = wd
	u = v0
	v = v1
	w = v2
	x = v3
	y = c
	z = v4
	A = v5
	B = v6
	C = v7
	D = v8
	E = v9
	F = wa
	G = wb
	H = wc
	I = wd
	goto a
at:
	ac = 0
	vW = ac
	vX = jc
	vY = ac
	vZ = ac
	v0 = jd
	v1 = je
	v2 = ac
	v3 = ac
	v4 = ac
	v5 = ac
	v6 = ac
	v7 = ac
	v8 = ac
	v9 = ac
	wa = ac
	wb = ac
	wc = ac
	goto cd
ce:
	eB = 0
	wD = eB
	wE = vU
	wF = eB
	wG = eB
	wH = vV
	wI = ar
	wJ = bd
	wK = eB
	wL = c
	wM = eB
	goto fx
G:
	jc = 43
	jd = ar
	je = bd
	goto at
H:
	vU = 43
	vV = fF
	goto ce
t:
	cE = 0
	xS = cE
	xT = b
	xU = ex
	xV = cE
	xW = cE
	xX = ey
	xY = cE
	xZ = ez
	x0 = cE
	x1 = eA
	x2 = cE
	x3 = cE
	goto eY
u:
	ds = 0
	yu = ds
	yv = b
	yw = eu
	yx = ds
	yy = ds
	yz = ds
	yA = ds
	yB = ev
	yC = ds
	yD = ew
	goto a0
gm:
	sn = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < sn {
		goto cf
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = so
	if so != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ch
	d = 1
	df = Fn12111(m, b+224, d)
	a = m.M
	if df == 0 {
		eu = fx
		ev = d
		ew = fw
		goto u
	}
	sp = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < sp {
		goto cg
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = sq
	if sq != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
cg:
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = iC
	sr = m.G1
	KD = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[87])))
	KE = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[114])))
	KF = m.Env.PyDict_SetItem(m, KD, KE, df)
	a = m.M
	if KF < iC {
		ex = fx
		ey = df
		ez = iC
		eA = d
		goto t
	}
	ss = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < ss {
		goto ch
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = st
	if st != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
ch:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fy
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fy
	su = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fz
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fz
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fz
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fz
	bB = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bB
	if bB == fy {
		goto gn
	}
	sv = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < sv {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = sv + 1
gp:
	KG = m.G18
	e = m.Env.PyObject_Vectorcall(m, KG, b+224|4, int32(-2147483648), bB)
	a = m.M
	sw = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < sw {
		goto ci
	}
	sx = sw + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = sx
	if sx != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	if e != 0 {
		goto gq
	}
gn:
	xh = 53
	xi = fy
	xj = d
	goto a6
n:
	de = 0
	xI = de
	xJ = da
	xK = de
	xL = de
	xM = db
	xN = de
	xO = de
	xP = dc
	xQ = de
	xR = dd
	goto eX
gr:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	pz = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < pz {
		goto cj
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = pA
	if pA != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
cj:
	pB = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[107])))
	HM = m.G5
	*(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[107]))) = HM
	pC = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < pC {
		goto ck
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = pD
	if pD != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, hX)
	a = m.M
ck:
	pE = 0
	fi = 1
	pF = m.G1
	HN = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[87])))
	HO = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[125])))
	HP = m.Env.PyDict_SetItem(m, HN, HO, aZ)
	a = m.M
	if pE <= HP {
		goto gs
	}
	dt = 34
	du = aZ
	dv = fi
	dw = pE
	goto m
gl:
	Hm = m.G1
	Hn = *(*int32)(unsafe.Add(a, uint32(Hm)+uint32(_consts[134])))
	b4 = Fn12120(m, ff, Hn, b+180, b+188)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b4
	if b4 == 0 {
		b6 = eb
		goto F
	}
	hO = *(*int32)(unsafe.Add(a, uint32(b)+212))
	pb = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < pb {
		goto cl
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = pc
	if pc != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
cl:
	pd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = pd
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = pd
	Ho = *(*int32)(unsafe.Add(a, uint32(b)+188))
cm:
	Hp = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Hq = Fn12121(m, b4, Hp, b+216, 0, b+208, Ho)
	a = m.M
	switch Hq + 1 {
	case 0:
		goto v
	case 1:
		goto gr
	default:
	}
	pe = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[107])))
	Hr = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[107]))) = Hr
	pf = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < pf {
		goto cn
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = pg
	if pg != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
cn:
	hQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = hQ
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = hQ
	Hs = m.G1
	Ht = *(*int32)(unsafe.Add(a, uint32(Hs)+uint32(_consts[130])))
	ec = Fn12114(m, Ht)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ec
	if ec == hQ {
		goto v
	}
	Hu = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(Hu)+uint32(_consts[149])))
	Hv = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	pi = *(*int32)(unsafe.Add(a, uint32(Hv)+72))
	if pi == 0 {
		goto gt
	}
	Hw = m.T0[pi].(func(*base.Module, int32, int32) int32)(m, ec, ph)
	a = m.M
	bc = Hw
gu:
	if bc == 0 {
		goto v
	}
	hR = *(*int32)(unsafe.Add(a, uint32(b)+220))
	pj = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < pj {
		goto co
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(hR))) = pk
	if pk != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, hR)
	a = m.M
co:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	Hy = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	Hz = m.G32
	if Hy == Hz {
		goto gv
	}
	b5 = bc
	fg = -2147483647
	fh = bl
au:
	HA = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = HA
	HB = m.G1
	HC = *(*int32)(unsafe.Add(a, uint32(HB)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = HC
	a0 = Fn12116(m, b5, fh, fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = a0
	HD = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn12106(m, HD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	pp = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < pp {
		goto cp
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = pq
	if pq != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
cp:
	if a0 == 0 {
		goto v
	}
	HE = m.G33
	if a0 == HE {
		goto cq
	}
	HF = m.G34
	if a0 == HF {
		goto cq
	}
	HG = m.G5
	if a0 != HG {
		goto gw
	}
cq:
	HH = m.G33
	ps = base.B2i32(a0 == HH)
gx:
	pt = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < pt {
		goto cr
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = pu
	if pu != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
cr:
	pv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = pv
	if ps == pv {
		goto cm
	}
	HI = m.G1
	HJ = *(*int32)(unsafe.Add(a, uint32(HI)+uint32(_consts[107])))
	HK = Fn12122(m, aZ, HJ)
	a = m.M
	if HK == 0 {
		goto cm
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	b6 = b4
	goto F
gt:
	Hx = m.Env.PyObject_GetAttr(m, ec, ph)
	a = m.M
	bc = Hx
	goto gu
gv:
	hS = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = hS
	ed = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	pl = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < pl {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(hS))) = pl + 1
gy:
	pm = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < pm {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = pm + 1
gz:
	hT = 2
	hU = b + 224
	pn = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < pn {
		b5 = ed
		fg = hT
		fh = hU
		goto au
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = po
	if po != 0 {
		b5 = ed
		fg = hT
		fh = hU
		goto au
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	b5 = ed
	fg = hT
	fh = hU
	goto au
gw:
	pr = m.Env.PyObject_IsTrue(m, a0)
	a = m.M
	if pr < 0 {
		goto v
	}
	ps = pr
	goto gx
gs:
	pG = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < pG {
		goto cs
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = pH
	if pH != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
cs:
	c0 = 0
	a1 = m.Env.PyList_New(m, c0)
	a = m.M
	if a1 == c0 {
		b9 = c0
		goto I
	}
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ee
	HQ = m.G1
	HR = *(*int32)(unsafe.Add(a, uint32(HQ)+uint32(_consts[116])))
	b7 = Fn12114(m, HR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b7
	if b7 == ee {
		b9 = ee
		goto I
	}
	HS = m.G5
	if b7 != HS {
		goto gA
	}
	pI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = pI + 22052
	HT = m.G4
	HU = *(*int32)(unsafe.Add(a, uint32(HT)))
	HV = m.Env.PyErr_Format(m, HU, pI+98657, b+80)
	a = m.M
	b9 = ee
I:
	p6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[108])))
	Ik = m.G5
	*(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[108]))) = Ik
	h8 = 35
	p7 = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < p7 {
		S = h8
		T = a1
		U = b9
		V = fi
		W = c0
		goto b
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(h7))) = p8
	if p8 != 0 {
		S = h8
		T = a1
		U = b9
		V = fi
		W = c0
		goto b
	}
	m.Env.X_Py_Dealloc(m, h7)
	a = m.M
	S = h8
	T = a1
	U = b9
	V = fi
	W = c0
	goto b
gB:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	p9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < p9 {
		goto ct
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = qa
	if qa != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
ct:
	qb = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[108])))
	Il = m.G5
	*(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[108]))) = Il
	qc = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < qc {
		goto cu
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(h9))) = qd
	if qd != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, h9)
	a = m.M
cu:
	qe = 0
	fl = 1
	qf = m.G1
	Im = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[87])))
	In = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[126])))
	Io = m.Env.PyDict_SetItem(m, Im, In, a1)
	a = m.M
	if qe <= Io {
		goto gC
	}
	dt = 35
	du = a1
	dv = fl
	dw = qe
	goto m
gA:
	HW = m.G1
	HX = *(*int32)(unsafe.Add(a, uint32(HW)+uint32(_consts[134])))
	b8 = Fn12120(m, b7, HX, b+216, b+188)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b8
	if b8 == 0 {
		b9 = ee
		goto I
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < pJ {
		goto cv
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = pK
	if pK != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	HY = *(*int32)(unsafe.Add(a, uint32(b)+188))
cw:
	HZ = *(*int32)(unsafe.Add(a, uint32(b)+216))
	H0 = Fn12121(m, b8, HZ, b+180, 0, b+204, HY)
	a = m.M
	switch H0 + 1 {
	case 0:
		goto w
	case 1:
		goto gB
	default:
	}
	pL = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[108])))
	H1 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[108]))) = H1
	pM = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < pM {
		goto cx
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(hY))) = pN
	if pN != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, hY)
	a = m.M
cx:
	pO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = pO
	H2 = m.G1
	H3 = *(*int32)(unsafe.Add(a, uint32(H2)+uint32(_consts[130])))
	ef = Fn12114(m, H3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ef
	if ef == pO {
		goto w
	}
	H4 = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(H4)+uint32(_consts[150])))
	H5 = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	pQ = *(*int32)(unsafe.Add(a, uint32(H5)+72))
	if pQ == 0 {
		goto gD
	}
	H6 = m.T0[pQ].(func(*base.Module, int32, int32) int32)(m, ef, pP)
	a = m.M
	hZ = H6
gE:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = hZ
	if hZ == 0 {
		goto w
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	pR = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < pR {
		goto cy
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = pS
	if pS != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
cy:
	pT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = pT
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	H8 = *(*int32)(unsafe.Add(a, uint32(h1)+4))
	H9 = m.G32
	if H8 != H9 {
		fj = -2147483647
		eh = pT
		fk = bl
		goto av
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(h1)+12))
	pU = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < pU {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = pU + 1
gF:
	pV = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < pV {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(h2))) = pV + 1
gG:
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = h2
	h4 = 2
	h5 = b + 224
	pW = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < pW {
		fj = h4
		eh = eg
		fk = h5
		goto av
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(h3))) = pX
	if pX != 0 {
		fj = h4
		eh = eg
		fk = h5
		goto av
	}
	m.Env.X_Py_Dealloc(m, h3)
	a = m.M
	fj = h4
	eh = eg
	fk = h5
av:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eh
	Ia = m.G1
	Ib = *(*int32)(unsafe.Add(a, uint32(Ia)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Ib
	Ic = *(*int32)(unsafe.Add(a, uint32(b)+220))
	a2 = Fn12116(m, Ic, fk, fj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a2
	Fn12106(m, eh)
	a = m.M
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	pY = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < pY {
		goto cz
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(h6))) = pZ
	if pZ != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, h6)
	a = m.M
cz:
	p0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = p0
	if a2 == p0 {
		goto w
	}
	Id = m.G33
	if a2 == Id {
		goto cA
	}
	Ie = m.G34
	if a2 == Ie {
		goto cA
	}
	If = m.G5
	if a2 != If {
		goto gH
	}
cA:
	Ig = m.G33
	p2 = base.B2i32(a2 == Ig)
gI:
	p3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < p3 {
		goto cB
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = p4
	if p4 != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
cB:
	p5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = p5
	if p2 == p5 {
		goto cw
	}
	Ih = m.G1
	Ii = *(*int32)(unsafe.Add(a, uint32(Ih)+uint32(_consts[108])))
	Ij = Fn12122(m, a1, Ii)
	a = m.M
	if Ij == 0 {
		goto cw
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	b9 = b8
	goto I
gD:
	H7 = m.Env.PyObject_GetAttr(m, ef, pP)
	a = m.M
	hZ = H7
	goto gE
gH:
	p1 = m.Env.PyObject_IsTrue(m, a2)
	a = m.M
	if p1 < 0 {
		goto w
	}
	p2 = p1
	goto gI
gC:
	qg = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < qg {
		goto cC
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = qh
	if qh != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
cC:
	c1 = 0
	a3 = m.Env.PyList_New(m, c1)
	a = m.M
	if a3 == c1 {
		cc = c1
		goto J
	}
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ei
	Ip = m.G1
	Iq = *(*int32)(unsafe.Add(a, uint32(Ip)+uint32(_consts[116])))
	ca = Fn12114(m, Iq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ca
	if ca == ei {
		cc = ei
		goto J
	}
	Ir = m.G5
	if ca != Ir {
		goto gJ
	}
	qi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = qi + 22052
	Is = m.G4
	It = *(*int32)(unsafe.Add(a, uint32(Is)))
	Iu = m.Env.PyErr_Format(m, It, qi+98657, b+96)
	a = m.M
	cc = ei
J:
	qG = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[109])))
	IV = m.G5
	*(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[109]))) = IV
	im = 36
	qH = *(*int32)(unsafe.Add(a, uint32(il)))
	if qH <= 1073741823 {
		goto gK
	}
	S = im
	T = a3
	U = cc
	V = fl
	W = c1
	goto b
gL:
	qR = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < qR {
		goto cD
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = qS
	if qS != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
cD:
	I0 = m.G1
	I1 = *(*int32)(unsafe.Add(a, uint32(I0)+uint32(_consts[130])))
	em = Fn12114(m, I1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = em
	io = 0
	fp = 39
	if em == io {
		aj = fp
		ak = io
		al = c
		goto d
	}
	I2 = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(I2)+uint32(_consts[151])))
	I3 = *(*int32)(unsafe.Add(a, uint32(em)+4))
	qU = *(*int32)(unsafe.Add(a, uint32(I3)+72))
	if qU == 0 {
		goto gM
	}
	I4 = m.T0[qU].(func(*base.Module, int32, int32) int32)(m, em, qT)
	a = m.M
	ip = I4
gN:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ip
	if ip == 0 {
		aj = fp
		ak = io
		al = c
		goto d
	}
	iq = *(*int32)(unsafe.Add(a, uint32(b)+220))
	qV = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < qV {
		goto cE
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(iq))) = qW
	if qW != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, iq)
	a = m.M
cE:
	qX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = qX
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 0
	I6 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	c3 = Fn12116(m, I6, b+228, -2147483648)
	a = m.M
	ir = *(*int32)(unsafe.Add(a, uint32(b)+212))
	qY = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < qY {
		goto cF
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(ir))) = qZ
	if qZ != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, ir)
	a = m.M
cF:
	q0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = q0
	if c3 == q0 {
		aj = fp
		ak = qX
		al = c
		goto d
	}
	q1 = 0
	q2 = m.G1
	I7 = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[87])))
	I8 = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[152])))
	I9 = m.Env.PyDict_SetItem(m, I7, I8, c3)
	a = m.M
	if I9 < q1 {
		da = fp
		db = c3
		dc = c
		dd = q1
		goto n
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < q3 {
		goto cG
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = q4
	if q4 != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
cG:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fq
	fr = 40
	Ja = m.G1
	Jb = *(*int32)(unsafe.Add(a, uint32(Ja)+uint32(_consts[130])))
	br = Fn12114(m, Jb)
	a = m.M
	if br == fq {
		aj = fr
		ak = fq
		al = c
		goto d
	}
	Jc = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(Jc)+uint32(_consts[153])))
	Jd = *(*int32)(unsafe.Add(a, uint32(br)+4))
	q6 = *(*int32)(unsafe.Add(a, uint32(Jd)+72))
	if q6 == 0 {
		goto gO
	}
	Je = m.T0[q6].(func(*base.Module, int32, int32) int32)(m, br, q5)
	a = m.M
	is = Je
gP:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = is
	if is == 0 {
		jc = fr
		jd = br
		je = fq
		goto at
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < q7 {
		goto cH
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = q8
	if q8 != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
cH:
	it = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = it
	Jg = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = Jg
	Jh = *(*int32)(unsafe.Add(a, uint32(b)+220))
	c4 = Fn12116(m, Jh, b+228, -2147483648)
	a = m.M
	Ji = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn12106(m, Ji)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(b)+220))
	q9 = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < q9 {
		goto cI
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(iu))) = ra
	if ra != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, iu)
	a = m.M
cI:
	rb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = rb
	if c4 == rb {
		aj = fr
		ak = it
		al = c
		goto d
	}
	rc = 0
	rd = m.G1
	Jj = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[87])))
	Jk = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[154])))
	Jl = m.Env.PyDict_SetItem(m, Jj, Jk, c4)
	a = m.M
	if Jl < rc {
		da = fr
		db = c4
		dc = c
		dd = rc
		goto n
	}
	re = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < re {
		goto cJ
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = rf
	if rf != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
cJ:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fs
	Jm = m.G1
	Jn = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[130])))
	en = Fn12114(m, Jn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = en
	ft = 41
	if en == fs {
		aj = ft
		ak = fs
		al = c
		goto d
	}
	Jo = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(Jo)+uint32(_consts[155])))
	Jp = *(*int32)(unsafe.Add(a, uint32(en)+4))
	rh = *(*int32)(unsafe.Add(a, uint32(Jp)+72))
	if rh == 0 {
		goto gQ
	}
	Jq = m.T0[rh].(func(*base.Module, int32, int32) int32)(m, en, rg)
	a = m.M
	c5 = Jq
gR:
	if c5 == 0 {
		aj = ft
		ak = fs
		al = c
		goto d
	}
	iv = *(*int32)(unsafe.Add(a, uint32(b)+212))
	ri = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < ri {
		goto cK
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(iv))) = rj
	if rj != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, iv)
	a = m.M
cK:
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fu
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fu
	Js = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = Js
	c6 = Fn12116(m, c5, b+228, -2147483648)
	a = m.M
	Jt = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn12106(m, Jt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fu
	rk = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < rk {
		goto cL
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = rl
	if rl != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
cL:
	if c6 == 0 {
		aj = ft
		ak = fu
		al = c
		goto d
	}
	rm = 0
	rn = m.G1
	Ju = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[87])))
	Jv = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[156])))
	Jw = m.Env.PyDict_SetItem(m, Ju, Jv, c6)
	a = m.M
	if Jw < rm {
		da = ft
		db = c6
		dc = c
		dd = rm
		goto n
	}
	ro = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < ro {
		goto cM
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = rp
	if rp != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
cM:
	bd = 0
	c7 = 42
	Jx = m.G1
	Jy = *(*int32)(unsafe.Add(a, uint32(Jx)+uint32(_consts[129])))
	bs = Fn12114(m, Jy)
	a = m.M
	if bs == bd {
		aj = c7
		ak = bd
		al = c
		goto d
	}
	Jz = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(Jz)+uint32(_consts[157])))
	JA = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	rr = *(*int32)(unsafe.Add(a, uint32(JA)+72))
	if rr == 0 {
		goto gS
	}
	JB = m.T0[rr].(func(*base.Module, int32, int32) int32)(m, bs, rq)
	a = m.M
	ar = JB
gT:
	if ar != 0 {
		goto gU
	}
	eo = 0
	xz = eo
	xA = c7
	xB = eo
	xC = eo
	xD = bs
	xE = bd
	xF = eo
	xG = c
	xH = eo
	goto eW
gK:
	qQ = qH + -1
	*(*int32)(unsafe.Add(a, uint32(il))) = qQ
	if qQ != 0 {
		S = im
		T = a3
		U = cc
		V = fl
		W = c1
		goto b
	}
	m.Env.X_Py_Dealloc(m, il)
	a = m.M
	S = im
	T = a3
	U = cc
	V = fl
	W = c1
	goto b
gV:
	qI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = qI
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = qI
	qJ = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < qJ {
		goto cN
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = qK
	if qK != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
cN:
	qL = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[109])))
	IW = m.G5
	*(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[109]))) = IW
	qM = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < qM {
		goto cO
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = qN
	if qN != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, in)
	a = m.M
cO:
	qO = 0
	c = 1
	qP = m.G1
	IX = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[87])))
	IY = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[127])))
	IZ = m.Env.PyDict_SetItem(m, IX, IY, a3)
	a = m.M
	if qO <= IZ {
		goto gL
	}
	dt = 36
	du = a3
	dv = c
	dw = qO
	goto m
gJ:
	Iv = m.G1
	Iw = *(*int32)(unsafe.Add(a, uint32(Iv)+uint32(_consts[134])))
	qj = Fn12120(m, ca, Iw, b+180, b+188)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = qj
	if qj == 0 {
		cc = ei
		goto J
	}
	qk = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < qk {
		goto cP
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = ql
	if ql != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
cP:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	Ix = *(*int32)(unsafe.Add(a, uint32(b)+188))
cQ:
	qm = 0
	Iy = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Iz = Fn12121(m, ej, Iy, b+216, qm, b+220, Ix)
	a = m.M
	switch Iz + 1 {
	case 0:
		c2 = qm
		goto x
	case 1:
		goto gV
	default:
	}
	qn = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[109])))
	IA = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[109]))) = IA
	qo = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < qo {
		goto cR
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(ia))) = qp
	if qp != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
cR:
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ib
	IB = m.G1
	IC = *(*int32)(unsafe.Add(a, uint32(IB)+uint32(_consts[130])))
	bq = Fn12114(m, IC)
	a = m.M
	if bq == ib {
		c2 = ib
		goto x
	}
	ID = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(ID)+uint32(_consts[158])))
	IE = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	qr = *(*int32)(unsafe.Add(a, uint32(IE)+72))
	if qr == 0 {
		goto gW
	}
	IF = m.T0[qr].(func(*base.Module, int32, int32) int32)(m, bq, qq)
	a = m.M
	ic = IF
gX:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ic
	if ic != 0 {
		goto gY
	}
	c2 = bq
x:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	cc = ej
	goto J
gZ:
	c2 = qF
	goto x
gW:
	IG = m.Env.PyObject_GetAttr(m, bq, qq)
	a = m.M
	ic = IG
	goto gX
gY:
	qs = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < qs {
		goto cS
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = qt
	if qt != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
cS:
	id = *(*int32)(unsafe.Add(a, uint32(b)+212))
	IH = *(*int32)(unsafe.Add(a, uint32(id)+4))
	II = m.G32
	if IH == II {
		goto g0
	}
	el = 0
	fm = -2147483647
	fn = bl
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = el
	IJ = m.G1
	IK = *(*int32)(unsafe.Add(a, uint32(IJ)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = IK
	IL = *(*int32)(unsafe.Add(a, uint32(b)+212))
	IM = Fn12116(m, IL, fn, fm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = IM
	Fn12106(m, el)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(b)+212))
	qy = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < qy {
		goto cT
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = qz
	if qz != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
cT:
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ik
	cb = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cb == ik {
		c2 = ik
		goto x
	}
	IN = m.G33
	if cb == IN {
		goto cU
	}
	IO = m.G34
	if cb == IO {
		goto cU
	}
	IP = m.G5
	if cb != IP {
		goto g1
	}
cU:
	IQ = m.G33
	fo = cb
	qC = base.B2i32(cb != IQ)
g2:
	qD = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < qD {
		goto cV
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = qE
	if qE != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	if qC != 0 {
		goto cQ
	}
	qF = 0
	IS = m.G1
	IT = *(*int32)(unsafe.Add(a, uint32(IS)+uint32(_consts[109])))
	IU = Fn12122(m, a3, IT)
	a = m.M
	if IU == qF {
		goto cQ
	}
	goto gZ
g0:
	ie = *(*int32)(unsafe.Add(a, uint32(id)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(id)+12))
	qu = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < qu {
		goto g3
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = qu + 1
g3:
	qv = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < qv {
		goto g4
	}
	*(*int32)(unsafe.Add(a, uint32(ie))) = qv + 1
g4:
	ig = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ie
	ih = 2
	ii = b + 224
	qw = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < qw {
		el = ek
		fm = ih
		fn = ii
		goto aw
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(ig))) = qx
	if qx != 0 {
		el = ek
		fm = ih
		fn = ii
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ig)
	a = m.M
	el = ek
	fm = ih
	fn = ii
	goto aw
g1:
	qA = 0
	qB = m.Env.PyObject_IsTrue(m, cb)
	a = m.M
	if qB < qA {
		c2 = qA
		goto x
	}
	IR = *(*int32)(unsafe.Add(a, uint32(b)+220))
	fo = IR
	qC = base.B2i32(qB == 0)
	goto g2
gM:
	I5 = m.Env.PyObject_GetAttr(m, em, qT)
	a = m.M
	ip = I5
	goto gN
gO:
	Jf = m.Env.PyObject_GetAttr(m, br, q5)
	a = m.M
	is = Jf
	goto gP
gQ:
	Jr = m.Env.PyObject_GetAttr(m, en, rg)
	a = m.M
	c5 = Jr
	goto gR
gS:
	JC = m.Env.PyObject_GetAttr(m, bs, rq)
	a = m.M
	ar = JC
	goto gT
gU:
	rs = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < rs {
		goto cW
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = rt
	if rt != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
cW:
	JD = m.G1
	JE = *(*int32)(unsafe.Add(a, uint32(JD)+uint32(_consts[129])))
	bt = Fn12114(m, JE)
	a = m.M
	if bt == 0 {
		jc = c7
		jd = ar
		je = bd
		goto at
	}
	JF = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(JF)+uint32(_consts[159])))
	JG = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	rv = *(*int32)(unsafe.Add(a, uint32(JG)+72))
	if rv == 0 {
		goto g5
	}
	JH = m.T0[rv].(func(*base.Module, int32, int32) int32)(m, bt, ru)
	a = m.M
	iw = JH
g6:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = iw
	if iw == 0 {
		vU = c7
		vV = bt
		goto ce
	}
	rw = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < rw {
		goto cX
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = rx
	if rx != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
cX:
	JJ = m.G1
	JK = *(*int32)(unsafe.Add(a, uint32(JJ)+uint32(_consts[129])))
	bu = Fn12114(m, JK)
	a = m.M
	if bu == 0 {
		goto G
	}
	JL = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(JL)+uint32(_consts[160])))
	JM = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	rz = *(*int32)(unsafe.Add(a, uint32(JM)+72))
	if rz == 0 {
		goto g7
	}
	JN = m.T0[rz].(func(*base.Module, int32, int32) int32)(m, bu, ry)
	a = m.M
	ix = JN
g8:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ix
	if ix == 0 {
		fF = bu
		goto H
	}
	rA = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < rA {
		goto cY
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = rB
	if rB != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
cY:
	JP = m.G1
	JQ = *(*int32)(unsafe.Add(a, uint32(JP)+uint32(_consts[129])))
	bv = Fn12114(m, JQ)
	a = m.M
	if bv == 0 {
		goto G
	}
	JR = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(JR)+uint32(_consts[161])))
	JS = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	rD = *(*int32)(unsafe.Add(a, uint32(JS)+72))
	if rD == 0 {
		goto g9
	}
	JT = m.T0[rD].(func(*base.Module, int32, int32) int32)(m, bv, rC)
	a = m.M
	cd = JT
ha:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cd
	if cd == 0 {
		fF = bv
		goto H
	}
	rE = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < rE {
		goto cZ
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = rF
	if rF != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cZ:
	JV = m.G1
	JW = *(*int32)(unsafe.Add(a, uint32(JV)+uint32(_consts[129])))
	bw = Fn12114(m, JW)
	a = m.M
	if bw == 0 {
		goto G
	}
	JX = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(JX)+uint32(_consts[162])))
	JY = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	rH = *(*int32)(unsafe.Add(a, uint32(JY)+72))
	if rH == 0 {
		goto hb
	}
	JZ = m.T0[rH].(func(*base.Module, int32, int32) int32)(m, bw, rG)
	a = m.M
	ce = JZ
hc:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ce
	if ce == 0 {
		fF = bw
		goto H
	}
	rI = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < rI {
		goto c0
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = rJ
	if rJ != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
c0:
	J1 = m.G1
	J2 = *(*int32)(unsafe.Add(a, uint32(J1)+uint32(_consts[129])))
	bx = Fn12114(m, J2)
	a = m.M
	if bx == 0 {
		goto G
	}
	J3 = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(J3)+uint32(_consts[163])))
	J4 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	rL = *(*int32)(unsafe.Add(a, uint32(J4)+72))
	if rL == 0 {
		goto hd
	}
	J5 = m.T0[rL].(func(*base.Module, int32, int32) int32)(m, bx, rK)
	a = m.M
	be = J5
he:
	if be == 0 {
		fF = bx
		goto H
	}
	rM = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < rM {
		goto c1
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = rN
	if rN != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
c1:
	J7 = m.G1
	J8 = *(*int32)(unsafe.Add(a, uint32(J7)+uint32(_consts[129])))
	by = Fn12114(m, J8)
	a = m.M
	if by != 0 {
		goto hf
	}
	ae = 0
	vW = ae
	vX = 44
	vY = ae
	vZ = ae
	v0 = ar
	v1 = bd
	v2 = ae
	v3 = ae
	v4 = ae
	v5 = ae
	v6 = ae
	v7 = ae
	v8 = ae
	v9 = ae
	wa = ae
	wb = ae
	wc = be
	goto cd
g5:
	JI = m.Env.PyObject_GetAttr(m, bt, ru)
	a = m.M
	iw = JI
	goto g6
g7:
	JO = m.Env.PyObject_GetAttr(m, bu, ry)
	a = m.M
	ix = JO
	goto g8
g9:
	JU = m.Env.PyObject_GetAttr(m, bv, rC)
	a = m.M
	cd = JU
	goto ha
hb:
	J0 = m.Env.PyObject_GetAttr(m, bw, rG)
	a = m.M
	ce = J0
	goto hc
hd:
	J6 = m.Env.PyObject_GetAttr(m, bx, rK)
	a = m.M
	be = J6
	goto he
hf:
	J9 = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(J9)+uint32(_consts[164])))
	Ka = *(*int32)(unsafe.Add(a, uint32(by)+4))
	rP = *(*int32)(unsafe.Add(a, uint32(Ka)+72))
	if rP == 0 {
		goto hg
	}
	Kb = m.T0[rP].(func(*base.Module, int32, int32) int32)(m, by, rO)
	a = m.M
	cf = Kb
hh:
	if cf != 0 {
		goto hi
	}
	af = 0
	wN = af
	wO = 44
	wP = af
	wQ = af
	wR = by
	wS = ar
	wT = bd
	wU = af
	wV = af
	wW = c
	wX = af
	wY = af
	wZ = af
	w0 = af
	w1 = af
	w2 = af
	w3 = af
	w4 = af
	w5 = be
	goto fy
hg:
	Kc = m.Env.PyObject_GetAttr(m, by, rO)
	a = m.M
	cf = Kc
	goto hh
hi:
	rQ = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < rQ {
		goto c2
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = rR
	if rR != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ar
	Kd = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Kd
	Ke = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = Ke
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cd
	Kf = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = Kf
	Kg = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = Kg
	Kh = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = Kh
	rS = m.G1
	Ki = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = Ki
	Kj = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = Kj
	c8 = Fn12111(m, b+224, 12)
	a = m.M
	if c8 == 0 {
		Z = 0
		p = Z
		q = c7
		r = Z
		s = Z
		t = Z
		u = ar
		v = bd
		w = Z
		x = Z
		y = c
		z = Z
		A = Z
		B = Z
		C = Z
		D = Z
		E = Z
		F = Z
		G = Z
		H = be
		I = cf
		goto a
	}
	rT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < rT {
		goto c3
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = rU
	if rU != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
c3:
	iy = *(*int32)(unsafe.Add(a, uint32(b)+220))
	rV = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < rV {
		goto c4
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = rW
	if rW != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, iy)
	a = m.M
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	iz = *(*int32)(unsafe.Add(a, uint32(b)+212))
	rX = *(*int32)(unsafe.Add(a, uint32(iz)))
	if 1073741823 < rX {
		goto c5
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(iz))) = rY
	if rY != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, iz)
	a = m.M
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	rZ = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < rZ {
		goto c6
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = r0
	if r0 != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	r1 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < r1 {
		goto c7
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = r2
	if r2 != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	r3 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < r3 {
		goto c8
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = r4
	if r4 != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
c8:
	r5 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < r5 {
		goto c9
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = r6
	if r6 != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
c9:
	r7 = 0
	r8 = m.G1
	Kk = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[87])))
	Kl = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[166])))
	Km = m.Env.PyDict_SetItem(m, Kk, Kl, c8)
	a = m.M
	if Km < r7 {
		ex = c7
		ey = c8
		ez = r7
		eA = c
		goto t
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < r9 {
		goto da
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = sa
	if sa != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
da:
	iA = 0
	fv = 48
	Kn = m.G1
	Ko = *(*int32)(unsafe.Add(a, uint32(Kn)+uint32(_consts[130])))
	bz = Fn12114(m, Ko)
	a = m.M
	if bz == iA {
		eu = fv
		ev = c
		ew = iA
		goto u
	}
	Kp = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(Kp)+uint32(_consts[167])))
	Kq = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	sc = *(*int32)(unsafe.Add(a, uint32(Kq)+72))
	if sc == 0 {
		goto hj
	}
	Kr = m.T0[sc].(func(*base.Module, int32, int32) int32)(m, bz, sb)
	a = m.M
	cg = Kr
hk:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cg
	if cg != 0 {
		goto hl
	}
	ag = 0
	yP = ag
	yQ = b
	yR = fv
	yS = ag
	yT = ag
	yU = ag
	yV = ag
	yW = ag
	yX = c
	yY = ag
	yZ = iA
	y0 = ag
	y1 = ag
	y2 = ag
	y3 = ag
	y4 = ag
	y5 = ag
	y6 = bz
	goto aY
hj:
	Ks = m.Env.PyObject_GetAttr(m, bz, sb)
	a = m.M
	cg = Ks
	goto hk
hl:
	sd = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < sd {
		goto db
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = se
	if se != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
db:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 0
	c9 = Fn12116(m, cg, b+228, -2147483648)
	a = m.M
	sf = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < sf {
		goto dc
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = sg
	if sg != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
dc:
	iB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = iB
	if c9 == iB {
		eu = fv
		ev = c
		ew = iB
		goto u
	}
	sh = 0
	si = m.G1
	Kt = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[87])))
	Ku = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[168])))
	Kv = m.Env.PyDict_SetItem(m, Kt, Ku, c9)
	a = m.M
	if Kv < sh {
		ex = fv
		ey = c9
		ez = sh
		eA = c
		goto t
	}
	sj = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < sj {
		goto dd
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = sk
	if sk != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
dd:
	fw = 0
	fx = 50
	Kw = m.G1
	Kx = *(*int32)(unsafe.Add(a, uint32(Kw)+uint32(_consts[116])))
	bA = Fn12114(m, Kx)
	a = m.M
	if bA == fw {
		eu = fx
		ev = c
		ew = fw
		goto u
	}
	sl = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	Ky = m.G23
	Kz = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(Kz)+uint32(_consts[169])))
	if sl == Ky {
		goto hm
	}
	KA = m.G18
	if sl != KA {
		goto hn
	}
hm:
	KB = Fn12115(m, bA, sm)
	a = m.M
	ch = KB
ho:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ch
	if ch != 0 {
		goto gm
	}
	da = fx
	db = bA
	dc = c
	dd = fw
	goto n
hn:
	KC = m.Env.PyObject_GetItem(m, bA, sm)
	a = m.M
	ch = KC
	goto ho
gq:
	sy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = sy
	iD = m.G1
	KH = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = KH
	KI = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = KI
	ep = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ep
	if ep == sy {
		goto hp
	}
	sz = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < sz {
		sA = ep
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = sz + 1
	KJ = *(*int32)(unsafe.Add(a, uint32(b)+212))
	sA = KJ
hq:
	KK = m.G18
	dg = m.Env.PyObject_Vectorcall(m, KK, b+228, int32(-2147483648), sA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dg
	iE = *(*int32)(unsafe.Add(a, uint32(b)+212))
	sB = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < sB {
		goto de
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(iE))) = sC
	if sC != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, iE)
	a = m.M
de:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	if dg != 0 {
		goto hr
	}
hp:
	fA = 59
	fB = 0
ax:
	P = 0
	y8 = P
	y9 = b
	za = fA
	zb = P
	zc = P
	zd = P
	ze = P
	zf = P
	zg = fB
	zh = d
	zi = P
	zj = P
	zk = P
	zl = P
	zm = P
	zn = P
	zo = P
	zp = P
	zq = P
	zr = e
	goto aX
hs:
	iH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = iH
	sW = m.G1
	KU = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = KU
	ck = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[171])))
	if ck == iH {
		goto ht
	}
	sX = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < sX {
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = sX + 1
hu:
	KV = m.G18
	j = m.Env.PyObject_Vectorcall(m, KV, b+228, int32(-2147483648), ck)
	a = m.M
	sY = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < sY {
		goto df
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = sZ
	if sZ != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
df:
	if j != 0 {
		goto hv
	}
ht:
	Q = 0
	p = Q
	q = 72
	r = Q
	s = Q
	t = Q
	u = g
	v = Q
	w = Q
	x = iH
	y = d
	z = Q
	A = Q
	B = Q
	C = Q
	D = Q
	E = Q
	F = Q
	G = Q
	H = Q
	I = e
	goto a
hr:
	sD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = sD
	sE = m.G1
	KL = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = KL
	eq = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eq
	if eq == sD {
		goto hw
	}
	sF = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < sF {
		sG = eq
		goto hx
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = sF + 1
	KM = *(*int32)(unsafe.Add(a, uint32(b)+220))
	sG = KM
hx:
	KN = m.G18
	sH = m.Env.PyObject_Vectorcall(m, KN, b+228, int32(-2147483648), sG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = sH
	iF = *(*int32)(unsafe.Add(a, uint32(b)+220))
	sI = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < sI {
		sK = sH
		goto hy
	}
	sJ = sI + -1
	*(*int32)(unsafe.Add(a, uint32(iF))) = sJ
	if sJ != 0 {
		goto hz
	}
	m.Env.X_Py_Dealloc(m, iF)
	a = m.M
hz:
	KO = *(*int32)(unsafe.Add(a, uint32(b)+212))
	sK = KO
hy:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	if sK != 0 {
		goto hA
	}
hw:
	fA = 63
	fB = 0
	goto ax
hA:
	sL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = sL
	sM = m.G1
	KP = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = KP
	ci = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[171])))
	if ci == sL {
		goto hB
	}
	sN = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < sN {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = sN + 1
hC:
	KQ = m.G18
	sO = m.Env.PyObject_Vectorcall(m, KQ, b+228, int32(-2147483648), ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = sO
	sP = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < sP {
		sR = sO
		goto hD
	}
	sQ = sP + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = sQ
	if sQ != 0 {
		goto hE
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
hE:
	KR = *(*int32)(unsafe.Add(a, uint32(b)+220))
	sR = KR
hD:
	if sR != 0 {
		goto hF
	}
hB:
	fA = 66
	fB = 0
	goto ax
hF:
	iG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = iG
	sS = m.G1
	KS = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = KS
	cj = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[171])))
	if cj == iG {
		goto hG
	}
	sT = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < sT {
		goto hH
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = sT + 1
hH:
	KT = m.G18
	g = m.Env.PyObject_Vectorcall(m, KT, b+228, int32(-2147483648), cj)
	a = m.M
	sU = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < sU {
		goto dg
	}
	sV = sU + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = sV
	if sV != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
dg:
	if g != 0 {
		goto hs
	}
hG:
	fA = 69
	fB = iG
	goto ax
hv:
	iI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = iI
	s0 = m.G1
	KW = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = KW
	cl = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[171])))
	if cl == iI {
		goto hI
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < s1 {
		goto hJ
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = s1 + 1
hJ:
	KX = m.G18
	l = m.Env.PyObject_Vectorcall(m, KX, b+228, int32(-2147483648), cl)
	a = m.M
	s2 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < s2 {
		goto dh
	}
	s3 = s2 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = s3
	if s3 != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
dh:
	if l != 0 {
		goto hK
	}
hI:
	aa = 0
	p = aa
	q = 75
	r = aa
	s = aa
	t = j
	u = g
	v = aa
	w = aa
	x = iI
	y = d
	z = aa
	A = aa
	B = aa
	C = aa
	D = aa
	E = aa
	F = aa
	G = aa
	H = aa
	I = e
	goto a
hK:
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = iJ
	s4 = m.G1
	KY = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = KY
	cm = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[171])))
	if cm == iJ {
		goto hL
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < s5 {
		goto hM
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = s5 + 1
hM:
	KZ = m.G18
	o = m.Env.PyObject_Vectorcall(m, KZ, b+228, int32(-2147483648), cm)
	a = m.M
	s6 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < s6 {
		goto di
	}
	s7 = s6 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = s7
	if s7 != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
di:
	if o != 0 {
		goto hN
	}
hL:
	ah = 0
	p = ah
	q = 78
	r = ah
	s = ah
	t = j
	u = g
	v = ah
	w = ah
	x = iJ
	y = d
	z = ah
	A = ah
	B = ah
	C = ah
	D = ah
	E = ah
	F = ah
	G = l
	H = ah
	I = e
	goto a
hN:
	iK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = iK
	fC = m.G1
	K0 = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = K0
	s8 = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = s8
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = s8
	K1 = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = K1
	cn = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[172])))
	if cn == iK {
		goto hO
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < s9 {
		goto hP
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = s9 + 1
hP:
	K2 = m.G18
	K = m.Env.PyObject_Vectorcall(m, K2, b+224|4, int32(-2147483648), cn)
	a = m.M
	ta = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ta {
		goto dj
	}
	tb = ta + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = tb
	if tb != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
dj:
	if K != 0 {
		goto hQ
	}
hO:
	as = 0
	p = as
	q = 81
	r = as
	s = as
	t = j
	u = g
	v = as
	w = as
	x = iK
	y = d
	z = as
	A = as
	B = as
	C = as
	D = as
	E = as
	F = o
	G = l
	H = as
	I = e
	goto a
hQ:
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = iL
	iM = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = tc
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = tc
	K3 = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = K3
	co = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[173])))
	if co == iL {
		goto hR
	}
	td = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < td {
		goto hS
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = td + 1
hS:
	K4 = m.G18
	O = m.Env.PyObject_Vectorcall(m, K4, b+224|4, int32(-2147483648), co)
	a = m.M
	te = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < te {
		goto dk
	}
	tf = te + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = tf
	if tf != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
dk:
	if O != 0 {
		goto hT
	}
hR:
	aw = 0
	p = aw
	q = 87
	r = aw
	s = aw
	t = j
	u = g
	v = aw
	w = aw
	x = iL
	y = d
	z = aw
	A = aw
	B = aw
	C = aw
	D = aw
	E = K
	F = o
	G = l
	H = aw
	I = e
	goto a
hT:
	iN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = iN
	tg = m.G1
	MR = *(*int64)(unsafe.Add(a, uint32(tg)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = MR
	cp = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[174])))
	if cp == iN {
		goto hU
	}
	th = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < th {
		goto hV
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = th + 1
hV:
	K5 = m.G18
	R = m.Env.PyObject_Vectorcall(m, K5, b+228, int32(-2147483648), cp)
	a = m.M
	ti = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ti {
		goto dl
	}
	tj = ti + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = tj
	if tj != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
dl:
	if R != 0 {
		goto hW
	}
hU:
	a4 = 0
	p = iN
	q = 92
	r = a4
	s = a4
	t = j
	u = g
	v = a4
	w = a4
	x = a4
	y = d
	z = a4
	A = a4
	B = a4
	C = a4
	D = O
	E = K
	F = o
	G = l
	H = a4
	I = e
	goto a
hW:
	iO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = iO
	tk = m.G1
	MS = *(*int64)(unsafe.Add(a, uint32(tk)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = MS
	cq = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[174])))
	if cq == iO {
		goto hX
	}
	tl = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < tl {
		goto hY
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = tl + 1
hY:
	K6 = m.G18
	ab = m.Env.PyObject_Vectorcall(m, K6, b+228, int32(-2147483648), cq)
	a = m.M
	tm = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < tm {
		goto dm
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = tn
	if tn != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
dm:
	if ab != 0 {
		goto hZ
	}
hX:
	bf = 0
	p = iO
	q = 96
	r = bf
	s = bf
	t = j
	u = g
	v = bf
	w = bf
	x = bf
	y = d
	z = bf
	A = bf
	B = bf
	C = R
	D = O
	E = K
	F = o
	G = l
	H = bf
	I = e
	goto a
hZ:
	iP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = iP
	to = m.G1
	K7 = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = K7
	cr = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[171])))
	if cr == iP {
		goto h0
	}
	tp = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < tp {
		goto h1
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = tp + 1
h1:
	K8 = m.G18
	ai = m.Env.PyObject_Vectorcall(m, K8, b+228, int32(-2147483648), cr)
	a = m.M
	tq = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < tq {
		goto dn
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = tr
	if tr != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
dn:
	if ai != 0 {
		goto h2
	}
h0:
	bC = 0
	p = iP
	q = 100
	r = bC
	s = bC
	t = j
	u = g
	v = bC
	w = bC
	x = bC
	y = d
	z = bC
	A = bC
	B = ab
	C = R
	D = O
	E = K
	F = o
	G = l
	H = bC
	I = e
	goto a
h2:
	iQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = iQ
	ts = m.G1
	K9 = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = K9
	cs = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[171])))
	if cs == iQ {
		goto h3
	}
	tt = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < tt {
		goto h4
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = tt + 1
h4:
	La = m.G18
	at = m.Env.PyObject_Vectorcall(m, La, b+228, int32(-2147483648), cs)
	a = m.M
	tu = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < tu {
		goto do
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = tv
	if tv != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
do:
	if at != 0 {
		goto h5
	}
h3:
	ct = 0
	p = iQ
	q = 103
	r = ct
	s = ct
	t = j
	u = g
	v = ct
	w = ai
	x = ct
	y = d
	z = ct
	A = ct
	B = ab
	C = R
	D = O
	E = K
	F = o
	G = l
	H = ct
	I = e
	goto a
h5:
	iR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = iR
	tw = m.G1
	Lb = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Lb
	cu = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[171])))
	if cu == iR {
		goto h6
	}
	tx = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < tx {
		goto h7
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = tx + 1
h7:
	Lc = m.G18
	ax = m.Env.PyObject_Vectorcall(m, Lc, b+228, int32(-2147483648), cu)
	a = m.M
	ty = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ty {
		goto dp
	}
	tz = ty + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = tz
	if tz != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
dp:
	if ax != 0 {
		goto h8
	}
h6:
	dh = 0
	p = iR
	q = 106
	r = dh
	s = dh
	t = j
	u = g
	v = dh
	w = ai
	x = dh
	y = d
	z = dh
	A = at
	B = ab
	C = R
	D = O
	E = K
	F = o
	G = l
	H = dh
	I = e
	goto a
h8:
	iS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = iS
	tA = m.G1
	Ld = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Ld
	cv = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[171])))
	if cv == iS {
		goto h9
	}
	tB = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < tB {
		goto ia
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = tB + 1
ia:
	Le = m.G18
	a5 = m.Env.PyObject_Vectorcall(m, Le, b+228, int32(-2147483648), cv)
	a = m.M
	tC = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < tC {
		goto dq
	}
	tD = tC + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = tD
	if tD != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
dq:
	if a5 != 0 {
		goto ib
	}
h9:
	er = 0
	p = iS
	q = 109
	r = er
	s = er
	t = j
	u = g
	v = ax
	w = ai
	x = er
	y = d
	z = er
	A = at
	B = ab
	C = R
	D = O
	E = K
	F = o
	G = l
	H = er
	I = e
	goto a
ib:
	iT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = iT
	tE = m.G1
	MT = *(*int64)(unsafe.Add(a, uint32(tE)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = MT
	cw = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[175])))
	if cw == iT {
		goto ic
	}
	tF = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < tF {
		goto id
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = tF + 1
id:
	Lf = m.G18
	bg = m.Env.PyObject_Vectorcall(m, Lf, b+228, int32(-2147483648), cw)
	a = m.M
	tG = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < tG {
		goto dr
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = tH
	if tH != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
dr:
	if bg != 0 {
		goto ie
	}
ic:
	fD = 0
	p = iT
	q = 112
	r = a5
	s = fD
	t = j
	u = g
	v = ax
	w = ai
	x = fD
	y = d
	z = fD
	A = at
	B = ab
	C = R
	D = O
	E = K
	F = o
	G = l
	H = fD
	I = e
	goto a
ie:
	iU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = iU
	tI = m.G1
	Lg = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Lg
	bD = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bD
	if bD == iU {
		goto ig
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < tJ {
		goto ih
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = tJ + 1
ih:
	Lh = m.G18
	bE = m.Env.PyObject_Vectorcall(m, Lh, b+228, int32(-2147483648), bD)
	a = m.M
	tK = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < tK {
		goto ds
	}
	tL = tK + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = tL
	if tL != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	if bE != 0 {
		goto ii
	}
ig:
	iV = 0
	p = iU
	q = 116
	r = a5
	s = iV
	t = j
	u = g
	v = ax
	w = ai
	x = iV
	y = d
	z = bg
	A = at
	B = ab
	C = R
	D = O
	E = K
	F = o
	G = l
	H = iV
	I = e
	goto a
ii:
	tM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = tM
	tN = m.G1
	Li = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Li
	bF = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bF
	if bF == tM {
		goto ij
	}
	tO = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < tO {
		goto ik
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = tO + 1
ik:
	Lj = m.G18
	di = m.Env.PyObject_Vectorcall(m, Lj, b+228, int32(-2147483648), bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = di
	tP = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < tP {
		goto dt
	}
	tQ = tP + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = tQ
	if tQ != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if di != 0 {
		goto il
	}
ij:
	iX = 0
	iY = 119
du:
	t0 = 0
	p = iX
	q = iY
	r = a5
	s = bE
	t = j
	u = g
	v = ax
	w = ai
	x = t0
	y = d
	z = bg
	A = at
	B = ab
	C = R
	D = O
	E = K
	F = o
	G = l
	H = t0
	I = e
	goto a
im:
	iZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = iZ
	t1 = m.G1
	Lo = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Lo
	cA = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[171])))
	if cA == iZ {
		goto in
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < t2 {
		goto io
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = t2 + 1
io:
	Lp = m.G18
	dk = m.Env.PyObject_Vectorcall(m, Lp, b+228, int32(-2147483648), cA)
	a = m.M
	t3 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < t3 {
		goto dv
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = t4
	if t4 != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
dv:
	if dk != 0 {
		goto ip
	}
in:
	p = cz
	q = 128
	r = a5
	s = bE
	t = j
	u = g
	v = ax
	w = ai
	x = 0
	y = d
	z = bg
	A = at
	B = ab
	C = R
	D = O
	E = K
	F = o
	G = l
	H = iZ
	I = e
	goto a
il:
	tR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = tR
	tS = m.G1
	Lk = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Lk
	cx = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[171])))
	if cx == tR {
		goto iq
	}
	tT = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < tT {
		goto ir
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = tT + 1
ir:
	Ll = m.G18
	dj = m.Env.PyObject_Vectorcall(m, Ll, b+228, int32(-2147483648), cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dj
	tU = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < tU {
		goto dw
	}
	tV = tU + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = tV
	if tV != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
dw:
	if dj != 0 {
		goto is
	}
iq:
	iX = 0
	iY = 122
	goto du
is:
	iW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = iW
	tW = m.G1
	Lm = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Lm
	cy = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[171])))
	if cy == iW {
		goto it
	}
	tX = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < tX {
		goto iu
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = tX + 1
iu:
	Ln = m.G18
	cz = m.Env.PyObject_Vectorcall(m, Ln, b+228, int32(-2147483648), cy)
	a = m.M
	tY = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < tY {
		goto dx
	}
	tZ = tY + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = tZ
	if tZ != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
dx:
	if cz != 0 {
		goto im
	}
it:
	iX = iW
	iY = 125
	goto du
ip:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = e
	t5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = t5
	Lq = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = Lq
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = g
	Lr = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = Lr
	Ls = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(Ls)+uint32(_consts[176])))
	if cB != 0 {
		goto iv
	}
	uS = cz
	uT = a5
	uU = bE
	uV = dk
	uW = j
	uX = g
	uY = ax
	uZ = ai
	u0 = bg
	u1 = at
	u2 = ab
	u3 = R
	u4 = O
	u5 = K
	u6 = o
	u7 = l
	u8 = e
iw:
	p = uS
	q = 52
	r = uT
	s = uU
	t = uW
	u = uX
	v = uY
	w = uZ
	x = uV
	y = d
	z = u0
	A = u1
	B = u2
	C = u3
	D = u4
	E = u5
	F = u6
	G = u7
	H = t5
	I = u8
	goto a
ix:
	u9 = 0
	va = m.G1
	Lu = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[87])))
	Lv = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[177])))
	Lw = m.Env.PyDict_SetItem(m, Lu, Lv, dl)
	a = m.M
	if u9 <= Lw {
		goto iy
	}
	dt = 52
	du = dl
	dv = d
	dw = u9
	goto m
iv:
	t6 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < t6 {
		goto iz
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = t6 + 1
iz:
	Lt = m.G18
	dl = m.Env.PyObject_Vectorcall(m, Lt, b+224|4, int32(-2147483648), cB)
	a = m.M
	t7 = 0
	Fn12106(m, t7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = t7
	t8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t8 {
		goto dy
	}
	t9 = t8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t9
	if t9 != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
dy:
	ua = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < ua {
		goto dz
	}
	ub = ua + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = ub
	if ub != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	uc = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < uc {
		goto dA
	}
	ud = uc + -1
	*(*int32)(unsafe.Add(a, uint32(i0))) = ud
	if ud != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, i0)
	a = m.M
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ue = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < ue {
		goto dB
	}
	uf = ue + -1
	*(*int32)(unsafe.Add(a, uint32(i1))) = uf
	if uf != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, i1)
	a = m.M
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	ug = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ug {
		goto dC
	}
	uh = ug + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = uh
	if uh != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
dC:
	ui = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ui {
		goto dD
	}
	uj = ui + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = uj
	if uj != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
dD:
	uk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < uk {
		goto dE
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ul
	if ul != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
dE:
	um = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < um {
		goto dF
	}
	un = um + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = un
	if un != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
dF:
	uo = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < uo {
		goto dG
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = up
	if up != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
dG:
	uq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < uq {
		goto dH
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ur
	if ur != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
dH:
	us = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < us {
		goto dI
	}
	ut = us + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ut
	if ut != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
dI:
	uu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < uu {
		goto dJ
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = uv
	if uv != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
dJ:
	uw = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < uw {
		goto dK
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ux
	if ux != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
dK:
	uy = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < uy {
		goto dL
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = uz
	if uz != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
dL:
	uA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < uA {
		goto dM
	}
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = uB
	if uB != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
dM:
	uC = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < uC {
		goto dN
	}
	uD = uC + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = uD
	if uD != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
dN:
	uE = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < uE {
		goto dO
	}
	uF = uE + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = uF
	if uF != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
dO:
	uG = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < uG {
		goto dP
	}
	uH = uG + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = uH
	if uH != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
dP:
	uI = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < uI {
		goto dQ
	}
	uJ = uI + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = uJ
	if uJ != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	uK = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < uK {
		goto dR
	}
	uL = uK + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = uL
	if uL != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	uM = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < uM {
		goto dS
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = uN
	if uN != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
dS:
	uO = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < uO {
		goto dT
	}
	uP = uO + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = uP
	if uP != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
dT:
	uQ = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < uQ {
		goto dU
	}
	uR = uQ + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = uR
	if uR != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
dU:
	if dl != 0 {
		goto ix
	}
	L = 0
	uS = L
	uT = L
	uU = L
	uV = L
	uW = L
	uX = L
	uY = L
	uZ = L
	u0 = L
	u1 = L
	u2 = L
	u3 = L
	u4 = L
	u5 = L
	u6 = L
	u7 = L
	u8 = L
	goto iw
iy:
	vb = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < vb {
		goto dV
	}
	vc = vb + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = vc
	if vc != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
dV:
	cC = m.Env.PyDict_New(m)
	a = m.M
	if cC != 0 {
		goto iA
	}
	dq = 133
	dr = 0
y:
	vO = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[110])))
	L3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[110]))) = L3
	vP = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < vP {
		goto dW
	}
	vQ = vP + -1
	*(*int32)(unsafe.Add(a, uint32(ja))) = vQ
	if vQ != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, ja)
	a = m.M
dW:
	vR = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[111])))
	L4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[111]))) = L4
	vS = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < vS {
		goto dX
	}
	vT = vS + -1
	*(*int32)(unsafe.Add(a, uint32(jb))) = vT
	if vT != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, jb)
	a = m.M
dX:
	jr = dr
	js = dq
	jt = 0
	ju = cC
	jv = d
	jw = 0
	goto al
iA:
	vd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = vd
	Lx = m.G1
	Ly = *(*int32)(unsafe.Add(a, uint32(Lx)+uint32(_consts[177])))
	cD = Fn12114(m, Ly)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cD
	es = 134
	if cD == vd {
		goto dY
	}
	Lz = m.G5
	if cD != Lz {
		goto iB
	}
	ve = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ve + 19215
	LA = m.G4
	LB = *(*int32)(unsafe.Add(a, uint32(LA)))
	LC = m.Env.PyErr_Format(m, LB, ve+98657, b+112)
	a = m.M
dY:
	dq = es
	dr = 0
	goto y
iB:
	LD = m.G1
	LE = *(*int32)(unsafe.Add(a, uint32(LD)+uint32(_consts[141])))
	a6 = Fn12120(m, cD, LE, b+216, b+188)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a6
	if a6 == 0 {
		goto dY
	}
	vf = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < vf {
		goto dZ
	}
	vg = vf + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = vg
	if vg != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
dZ:
	i2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = i2
	Fn12106(m, i2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = i2
	LF = *(*int32)(unsafe.Add(a, uint32(b)+188))
iC:
	LG = *(*int32)(unsafe.Add(a, uint32(b)+216))
	LH = Fn12121(m, a6, LG, b+180, b+176, b+172, LF)
	a = m.M
	switch LH + 1 {
	case 0:
		dq = es
		dr = a6
		goto y
	case 1:
		goto iD
	default:
	}
	vh = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[110])))
	LI = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[110]))) = LI
	vi = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < vi {
		goto d0
	}
	vj = vi + -1
	*(*int32)(unsafe.Add(a, uint32(i3))) = vj
	if vj != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, i3)
	a = m.M
d0:
	vk = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[111])))
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[111]))) = i5
	vl = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < vl {
		dm = i5
		goto d1
	}
	vm = vl + -1
	*(*int32)(unsafe.Add(a, uint32(i4))) = vm
	if vm != 0 {
		dm = i5
		goto d1
	}
	m.Env.X_Py_Dealloc(m, i4)
	a = m.M
	LJ = m.G1
	LK = *(*int32)(unsafe.Add(a, uint32(LJ)+uint32(_consts[111])))
	dm = LK
d1:
	vn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = vn
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = vn
	vo = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < vo {
		goto iE
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = vo + 1
iE:
	i6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = i6
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dm
	LL = m.G1
	LM = *(*int32)(unsafe.Add(a, uint32(LL)+uint32(_consts[134])))
	et = m.Env.PyObject_VectorcallMethod(m, LM, b+224, int32(-2147483647), i6)
	a = m.M
	Fn12106(m, dm)
	a = m.M
	if et == i6 {
		dq = es
		dr = a6
		goto y
	}
	i7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = i7
	LN = m.G1
	LO = *(*int32)(unsafe.Add(a, uint32(LN)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = et
	dn = Fn12116(m, LO, b+228, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dn
	Fn12106(m, i7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = i7
	vp = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < vp {
		goto d2
	}
	vq = vp + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = vq
	if vq != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
d2:
	if dn == 0 {
		dq = es
		dr = a6
		goto y
	}
	LP = m.G1
	LQ = *(*int32)(unsafe.Add(a, uint32(LP)+uint32(_consts[110])))
	LR = m.Env.PyDict_SetItem(m, cC, LQ, dn)
	a = m.M
	if LR != 0 {
		dq = es
		dr = a6
		goto y
	}
	vr = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < vr {
		goto d3
	}
	vs = vr + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = vs
	if vs != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	goto iC
iD:
	vt = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < vt {
		goto d4
	}
	vu = vt + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = vu
	if vu != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
d4:
	vv = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[110])))
	LS = m.G5
	*(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[110]))) = LS
	vw = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < vw {
		goto d5
	}
	vx = vw + -1
	*(*int32)(unsafe.Add(a, uint32(i8))) = vx
	if vx != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, i8)
	a = m.M
d5:
	vy = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[111])))
	LT = m.G5
	*(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[111]))) = LT
	vz = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < vz {
		goto d6
	}
	vA = vz + -1
	*(*int32)(unsafe.Add(a, uint32(i9))) = vA
	if vA != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, i9)
	a = m.M
d6:
	vB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = vB
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cC
	LU = m.G18
	do = Fn12116(m, LU, b+228, -2147483647)
	a = m.M
	vC = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < vC {
		goto d7
	}
	vD = vC + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = vD
	if vD != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
d7:
	fE = 1
	vE = 133
	if do == 0 {
		eu = vE
		ev = fE
		ew = vB
		goto u
	}
	vF = 0
	vG = m.G1
	LV = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[87])))
	LW = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[179])))
	LX = m.Env.PyDict_SetItem(m, LV, LW, do)
	a = m.M
	if LX < vF {
		ex = vE
		ey = do
		ez = vF
		eA = fE
		goto t
	}
	vH = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < vH {
		goto d8
	}
	vI = vH + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = vI
	if vI != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
d8:
	vJ = 2
	dp = m.Env.PyDict_New(m)
	a = m.M
	if dp == 0 {
		we = vJ
		wf = fE
		goto bQ
	}
	vK = 0
	vL = m.G1
	LY = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[87])))
	LZ = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[180])))
	L0 = m.Env.PyDict_SetItem(m, LY, LZ, dp)
	a = m.M
	if L0 < vK {
		ex = vJ
		ey = dp
		ez = vK
		eA = fE
		goto t
	}
	vM = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < vM {
		bj = b
		goto f
	}
	vN = vM + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = vN
	if vN != 0 {
		bj = b
		goto f
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
	bj = b
	goto f
fl:
	jo = *(*int32)(unsafe.Add(a, uint32(b)+220))
	xe = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < xe {
		goto d9
	}
	xf = xe + -1
	*(*int32)(unsafe.Add(a, uint32(jo))) = xf
	if xf != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, jo)
	a = m.M
d9:
	xg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = xg
	Mc = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Md = Fn12124(m, Mc, jn)
	a = m.M
	if Md == xg {
		eW = fI
		goto fh
	}
	goto fk
z:
	bi = *(*int32)(unsafe.Add(a, uint32(eD)+88))
	jH = 0
	*(*int32)(unsafe.Add(a, uint32(eD)+88)) = jH
	if bi == jH {
		goto iF
	}
	cI = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	AE = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < AE {
		goto iG
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = AE + 1
iG:
	aR = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	if aR == 0 {
		goto ea
	}
	AF = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < AF {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = AF + 1
ea:
	AG = m.G1
	jI = m.Env.PyCode_NewEmpty(m, AG+3048, AG+64459, f)
	a = m.M
	if jI != 0 {
		goto iH
	}
	AH = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < AH {
		goto eb
	}
	AI = AH + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = AI
	if AI != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
eb:
	AJ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < AJ {
		goto ec
	}
	AK = AJ + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = AK
	if AK != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ec:
	if aR == 0 {
		goto h
	}
	AL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < AL {
		goto h
	}
	AM = AL + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = AM
	if AM == 0 {
		Bk = aR
		goto ev
	}
	goto h
aE:
	Mt = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	AA = 0
	AB = Mt
	goto et
ep:
	Mp = m.Env.PyErr_Occurred(m)
	a = m.M
	if Mp != 0 {
		bj = n
		goto f
	}
	Mq = m.G1
	Mr = m.G3
	Ms = *(*int32)(unsafe.Add(a, uint32(Mr)))
	m.Env.PyErr_SetString(m, Ms, Mq+64459)
	a = m.M
	bj = n
	goto f
ay:
	fV = *(*int32)(unsafe.Add(a, uint32(eD)+88))
	*(*int32)(unsafe.Add(a, uint32(eD)+88)) = bi
	if fV == 0 {
		goto az
	}
	AQ = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < AQ {
		goto az
	}
	AR = AQ + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = AR
	if AR != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
az:
	if dE == 0 {
		goto aA
	}
	AS = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < AS {
		goto aA
	}
	AT = AS + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = AT
	if AT != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
aA:
	if dD == 0 {
		goto aB
	}
	AU = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < AU {
		goto aB
	}
	AV = AU + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = AV
	if AV != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
aB:
	Mx = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(Mx)+uint32(_consts[93])))
	if cJ != 0 {
		goto iI
	}
	fW = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if fW == 0 {
		ad = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(fW)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(fW))) = k
	AW = m.G1
	*(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[93]))) = fW
	*(*int64)(unsafe.Add(a, uint32(AW)+uint32(_consts[94]))) = 274877906945
	AX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < AX {
		ad = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = AX + 1
	ad = k
	goto e
iF:
	AN = 0
	AO = m.G1
	AP = m.Env.PyCode_NewEmpty(m, AO+3048, AO+64459, f)
	a = m.M
	if AP == AN {
		goto h
	}
	dD = AN
	dE = jH
	k = AP
	goto ay
iH:
	Mv = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	if Mv == aR {
		dD = aR
		dE = cI
		k = jI
		goto ay
	}
	Mw = m.Env.PyException_SetTraceback(m, bi, aR)
	a = m.M
	dD = aR
	dE = cI
	k = jI
	goto ay
iI:
	My = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(My)+uint32(_consts[94])))
	if bK < 1 {
		goto ed
	}
	AY = bK + -1
	Mz = *(*int32)(unsafe.Add(a, uint32(cJ+AY<<3)+4))
	if Mz < f {
		cK = bK
		goto aC
	}
	if bK == 1 {
		goto ed
	}
	fX = 0
	jJ = AY
iJ:
	eG = int32(uint32(jJ-fX)>>1) + fX
	jK = *(*int32)(unsafe.Add(a, uint32(cJ+eG<<3)+4))
	if f < jK {
		jL = fX
		jM = eG
		goto iK
	}
	if f <= jK {
		eH = eG
		goto iL
	}
	jL = eG + 1
	jM = jJ
iK:
	if jL < jM {
		fX = jL
		jJ = jM
		goto iJ
	}
	AZ = eG
	A0 = jK
iM:
	eH = AZ + base.B2i32(A0 < f)
iL:
	if bK <= eH {
		cK = eH
		goto aC
	}
	jN = cJ + eH<<3
	MB = *(*int32)(unsafe.Add(a, uint32(jN)+4))
	if MB != f {
		cK = eH
		goto aC
	}
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = k
	A1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < A1 {
		goto iN
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = A1 + 1
iN:
	A2 = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < A2 {
		ad = k
		goto e
	}
	A3 = A2 + -1
	*(*int32)(unsafe.Add(a, uint32(jO))) = A3
	if A3 != 0 {
		ad = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, jO)
	a = m.M
	ad = k
	goto e
aC:
	MC = m.G1
	MD = *(*int32)(unsafe.Add(a, uint32(MC)+uint32(_consts[181])))
	if bK != MD {
		bL = bK
		fY = cJ
		goto iO
	}
	A4 = bK + 64
	jP = m.Env.PyMem_Realloc(m, cJ, A4<<3)
	a = m.M
	if jP == 0 {
		ad = k
		goto e
	}
	jQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[181]))) = A4
	*(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[93]))) = jP
	ME = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[94])))
	bL = ME
	fY = jP
iO:
	if bL <= cK {
		Bc = bL
		goto iP
	}
	jR = (bL - cK) & 3
	if jR == 0 {
		jS = bL
		goto iQ
	}
	fZ = bL<<3 + fY + -8
	A5 = jR
iR:
	MU = *(*int64)(unsafe.Add(a, uint32(fZ)))
	*(*int64)(unsafe.Add(a, uint32(fZ+8))) = MU
	A6 = A5 + -1
	if A6 != 0 {
		fZ = fZ + -8
		A5 = A6
		goto iR
	}
	jS = bL - jR
iQ:
	if 4294967292 < uint32(cK-bL) {
		goto iS
	}
	cL = jS<<3 + fY + -32
	A7 = jS
iT:
	A8 = cL + 24
	MV = *(*int64)(unsafe.Add(a, uint32(A8)))
	*(*int64)(unsafe.Add(a, uint32(cL+32))) = MV
	A9 = cL + 16
	MW = *(*int64)(unsafe.Add(a, uint32(A9)))
	Ba = cL + 8
	MX = *(*int64)(unsafe.Add(a, uint32(Ba)))
	*(*int64)(unsafe.Add(a, uint32(A9))) = MX
	*(*int64)(unsafe.Add(a, uint32(A8))) = MW
	MY = *(*int64)(unsafe.Add(a, uint32(cL)))
	*(*int64)(unsafe.Add(a, uint32(Ba))) = MY
	Bb = A7 + -4
	if cK < Bb {
		cL = cL + -32
		A7 = Bb
		goto iT
	}
iS:
	MF = m.G1
	MG = *(*int32)(unsafe.Add(a, uint32(MF)+uint32(_consts[94])))
	Bc = MG
iP:
	MH = m.G1
	*(*int32)(unsafe.Add(a, uint32(MH)+uint32(_consts[94]))) = Bc + 1
	Bd = fY + cK<<3
	*(*int32)(unsafe.Add(a, uint32(Bd))) = k
	*(*int32)(unsafe.Add(a, uint32(Bd)+4)) = f
	Be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Be {
		ad = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Be + 1
	ad = k
	goto e
ed:
	MA = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	AZ = 0
	A0 = MA
	goto iM
en:
	Bn = 0
	goto eo
}
