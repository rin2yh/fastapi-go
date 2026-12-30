//go:build !arm64 && !amd64

package p1

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p0"
	"unsafe"
)

func Fn6137(m *base.Module, l0 int32) int32 {
	a := m.M
	var aRi, b, aRj, J3, aRk, aRl, aRm, J4, J5, AG, gA, J6, J7, J8, J9, Ka int32
	var Kb, DW, aRn, aRo, aRp, aRq, DX, Kc, DY, Kd, aRr, DZ, aRs, D0, aRt, Ke int32
	var D1, Kf, Kg, D2, Kh, Ki, D3, b6, ti, Kj, Kk, D4, aRu, aRv, op, AH int32
	var jY, aRw, aRx, Kl, Km, aRy, Kn, Ko, D5, tj, aRz, aRA, D6, AI, D7, D8 int32
	var AJ, AK, D9, Ea, AL, Eb, aRB, aRC, Kp, Kq, AM, aRD, AN, Kr, Ks, aRE int32
	var Kt, Ku, Ec, AO, Kv, aRF, Kw, Kx, Ed, Ky, Kz, KA, KB, KC, Ee, Ef int32
	var aRG, aRH, aRI, KD, Eg, aRJ, KE, aRK, KF, ev, aRL, KG, aRM, KH, aRN, KI int32
	var aRO, KJ, aRP, KK, aRQ, KL, aRR, KM, aRS, KN, KO, aRT, KP, tk, KQ, KR int32
	var KS, KT, aRU, aRV, Eh, aRW, aRX, aRY, KU, Ei, KV, KW, KX, KY, KZ, aRZ int32
	var AP, aR0, aR1, aR2, K0, aR3, tl, tm, K1, K2, K3, K4, K5, aR4, K6, aR5 int32
	var aR6, Ej, K7, aR7, K8, aR8, Ek, aR9, K9, La, Lb, El, Lc, Ld, Em, Le int32
	var Lf, Lg, Lh, aSa, aSb, aSc, Li, En, aSd, aSe, aSf, aSg, Eo, aSh, aSi, Lj int32
	var Lk, aSj, aSk, Ll, aSl, Lm, aSm, Ln, aSn, Lo, aSo, Lp, aSp, Lq, aSq, Lr int32
	var aSr, Ls, aSs, Lt, aSt, Lu, aSu, Lv, aSv, Lw, aSw, Lx, aSx, Ly, aSy, Lz int32
	var aSz, LA, aSA, LB, aSB, LC, aSC, LD, aSD, LE, aSE, LF, aSF, LG, aSG, LH int32
	var aSH, LI, aSI, LJ, aSJ, LK, aSK, LL, aSL, LM, aSM, LN, aSN, LO, aSO, LP int32
	var aSP, LQ, aSQ, LR, aSR, LS, aSS, LT, aST, LU, aSU, LV, aSV, LW, aSW, LX int32
	var aSX, LY, aSY, LZ, aSZ, L0, aS0, L3, aS1, L5, aS2, L7, aS3, Ma, aS4, Mb int32
	var aS5, Mc, aS6, Md, aS7, Me, aS8, Mf, aS9, Mg, aTa, Mh, aTb, Mi, aTc, Mj int32
	var aTd, Mk, aTe, Ml, aTf, Mm, aTg, Mn, aTh, Mo, aTi, Mp, aTj, Mq, aTk, Mr int32
	var aTl, AQ, aTm, aTn, oq, Ms, aTo, aTp, aTq, Mt, Mu, Ep, aTr, aTs, or, Mv int32
	var Mw, aTt, aTu, aTv, Mx, My, Eq, aTw, aTx, os, Mz, MA, aTy, aTz, aTA, MB int32
	var MC, Er, aTB, aTC, ot, MD, ME, aTD, aTE, aTF, MF, MG, Es, aTG, aTH, ou int32
	var MH, MI, aTI, aTJ, aTK, MJ, MK, Et, aTL, aTM, ov, ML, MM, aTN, aTO, aTP int32
	var MN, MO, Eu, aTQ, aTR, ow, MP, MQ, aTS, aTT, aTU, MR, MS, Ev, aTV, aTW int32
	var ox, MT, MU, aTX, aTY, aTZ, MV, MW, Ew, aT0, aT1, oy, MX, MY, aT2, aT3 int32
	var aT4, MZ, M0, Ex, aT5, aT6, oz, M1, M2, aT7, aT8, aT9, M3, M4, Ey, aUa int32
	var aUb, oA, M5, M6, aUc, aUd, aUe, M7, M8, Ez, aUf, aUg, oB, M9, Na, aUh int32
	var aUi, aUj, Nb, Nc, EA, aUk, aUl, oC, Nd, Ne, aUm, aUn, aUo, Nf, Ng, EB int32
	var aUp, aUq, oD, Nh, Ni, aUr, aUs, aUt, Nj, Nk, ew, aUu, aUv, aUw, aUx, aUy int32
	var aUz, oE, gB, aUA, aUB, aUC, aUD, aUE, EC, Nl, oF, aUF, aUG, aUH, Nm, Nn int32
	var No, Np, Nq, AR, aUI, aUJ, aUK, bs, AS, Nr, Ns, Nt, gC, Nu, oG, Nv int32
	var aUL, aUM, aUN, jZ, Nw, Nx, oH, Ny, aUO, aUP, aUQ, j0, Nz, NA, oI, NB int32
	var aUR, aUS, aUT, j1, NC, ND, oJ, aUU, aUV, aUW, gD, NE, NF, NG, NH, NI int32
	var aUX, aUY, j2, NJ, aUZ, NK, oK, aU0, aU1, aU2, gE, NL, NM, NN, NO, ED int32
	var aU3, aU4, aU5, dq, NP, NQ, AT, NR, oL, NS, aU6, aU7, aU8, j3, NT, NU int32
	var oM, aU9, aVa, aVb, gF, NV, NW, NX, NY, EE, aVc, aVd, aVe, dr, NZ, N0 int32
	var AU, N1, oN, N2, aVf, aVg, aVh, j4, N3, N4, oO, aVi, aVj, aVk, gG, N5 int32
	var N6, N7, N8, N9, aVl, aVm, j5, Oa, aVn, Ob, oP, aVo, aVp, aVq, gH, Oc int32
	var Od, Oe, Of, oQ, aVr, aVs, aVt, aVu, aVv, oR, tn, aVw, aVx, aVy, aVz, EF int32
	var Og, oS, aVA, aVB, aVC, Oh, Oi, Oj, Ok, Ol, EG, aVD, aVE, oT, Om, On int32
	var aVF, aVG, aVH, Oo, Op, Oq, aVI, aVJ, j6, Or, aVK, Os, oU, aVL, aVM, aVN int32
	var gI, Ot, Ou, Ov, Ow, Ox, aVO, aVP, j7, Oy, aVQ, Oz, oV, aVR, aVS, aVT int32
	var gJ, OA, OB, OC, OD, OE, aVU, aVV, j8, OF, aVW, OG, oW, aVX, aVY, aVZ int32
	var gK, OH, OI, OJ, OK, AV, aV0, aV1, aV2, bt, AW, OL, OM, ON, gL, OO int32
	var oX, OP, aV3, aV4, aV5, j9, OQ, OR, oY, OS, aV6, aV7, aV8, ka, OT, OU int32
	var oZ, OV, aV9, aWa, aWb, kb, OW, OX, o0, aWc, aWd, aWe, gM, OY, OZ, O0 int32
	var O1, AX, aWf, aWg, aWh, aWi, b7, EH, O2, O3, o1, O4, o2, O5, aWj, aWk int32
	var aWl, kc, O6, O7, o3, O8, aWm, aWn, aWo, kd, O9, Pa, o4, aWp, aWq, aWr int32
	var gN, Pb, Pc, Pd, Pe, EI, aWs, aWt, aWu, ds, Pf, Pg, AY, Ph, o5, Pi int32
	var aWv, aWw, aWx, ke, Pj, Pk, o6, aWy, aWz, aWA, gO, Pl, Pm, Pn, Po, Pp int32
	var aWB, dt, Pq, Pr, AZ, Ps, o7, Pt, aWC, aWD, aWE, kf, Pu, Pv, o8, aWF int32
	var aWG, aWH, gP, Pw, Px, Py, Pz, to, aWI, aWJ, aWK, aWL, aWM, bu, A0, PA int32
	var PB, PC, gQ, PD, o9, PE, aWN, aWO, aWP, kg, PF, PG, pa, PH, aWQ, aWR int32
	var aWS, kh, PI, PJ, pb, PK, aWT, aWU, aWV, ki, PL, PM, pc, aWW, aWX, aWY int32
	var gR, PN, PO, PP, PQ, co, aWZ, aW0, aW1, aW2, aW3, aW4, aW5, aW6, aW7, aW8 int32
	var aW9, aXa, pd, cH, aXb, aXc, aXd, aXe, aXf, aXg, aXh, aXi, aXj, aXk, aXl, EJ int32
	var PR, pe, aXm, aXn, aXo, PS, PT, PU, PV, PW, PX, aXp, aXq, kj, PY, aXr int32
	var PZ, pf, aXs, aXt, aXu, gS, P0, P1, P2, P3, pg, aXv, aXw, aXx, aXy, aXz int32
	var aXA, aT, tp, P4, P5, P6, P7, du, P8, ph, P9, aXB, aXC, aXD, kk, Qa int32
	var Qb, pi, Qc, aXE, aXF, aXG, kl, Qd, Qe, pj, Qf, aXH, aXI, aXJ, km, Qg int32
	var Qh, pk, Qi, aXK, aXL, aXM, kn, Qj, Qk, pl, aXN, aXO, aXP, gT, Ql, Qm int32
	var Qn, Qo, pm, aXQ, aXR, aXS, aXT, aXU, aXV, aU, tq, Qp, Qq, Qr, Qs, dv int32
	var Qt, pn, Qu, aXW, aXX, aXY, ko, Qv, Qw, po, Qx, aXZ, aX0, aX1, kp, Qy int32
	var Qz, pp, QA, aX2, aX3, aX4, kq, QB, QC, pq, QD, aX5, aX6, aX7, kr, QE int32
	var QF, pr, aX8, aX9, aYa, gU, QG, QH, QI, QJ, ps, aYb, aYc, aYd, aYe, aYf int32
	var aYg, aV, tr, QK, QL, QM, QN, dw, QO, pt, QP, aYh, aYi, aYj, ks, QQ int32
	var QR, pu, QS, aYk, aYl, aYm, kt, QT, QU, pv, QV, aYn, aYo, aYp, ku, QW int32
	var QX, pw, QY, aYq, aYr, aYs, kv, QZ, Q0, px, aYt, aYu, aYv, gV, Q1, Q2 int32
	var Q3, Q4, A1, aYw, aYx, aYy, aYz, b8, EK, Q5, Q6, py, Q7, pz, Q8, aYA int32
	var aYB, aYC, kw, Q9, Ra, pA, Rb, aYD, aYE, aYF, kx, Rc, Rd, pB, aYG, aYH int32
	var aYI, gW, Re, Rf, Rg, Rh, ts, aYJ, aYK, aYL, aYM, aYN, bv, A2, Ri, Rj int32
	var Rk, gX, Rl, pC, Rm, aYO, aYP, aYQ, ky, Rn, Ro, pD, Rp, aYR, aYS, aYT int32
	var kz, Rq, Rr, pE, Rs, aYU, aYV, aYW, kA, Rt, Ru, pF, aYX, aYY, aYZ, gY int32
	var Rv, Rw, Rx, Ry, Rz, aY0, aY1, kB, RA, aY2, RB, pG, aY3, aY4, aY5, gZ int32
	var RC, RD, RE, RF, RG, aY6, aY7, kC, RH, aY8, RI, pH, aY9, aZa, aZb, g0 int32
	var RJ, RK, RL, RM, EL, aZc, aZd, aZe, dx, RN, RO, A3, RP, pI, RQ, aZf int32
	var aZg, aZh, kD, RR, RS, pJ, aZi, aZj, aZk, g1, RT, RU, RV, RW, EM, aZl int32
	var aZm, aZn, dy, RX, RY, A4, RZ, pK, R0, aZo, aZp, aZq, kE, R1, R2, pL int32
	var aZr, aZs, aZt, g2, R3, R4, R5, R6, R7, aZu, dz, R8, R9, A5, Sa, pM int32
	var Sb, aZv, aZw, aZx, kF, Sc, Sd, pN, aZy, aZz, aZA, g3, Se, Sf, Sg, Sh int32
	var Si, aZB, aZC, kG, Sj, aZD, Sk, pO, aZE, aZF, aZG, g4, Sl, Sm, Sn, So int32
	var Sp, aZH, aZI, kH, Sq, aZJ, Sr, pP, aZK, aZL, aZM, g5, Ss, St, Su, Sv int32
	var Sw, aZN, aZO, kI, Sx, aZP, Sy, pQ, aZQ, aZR, aZS, g6, Sz, SA, SB, SC int32
	var SD, aZT, aZU, kJ, SE, aZV, SF, pR, aZW, aZX, aZY, g7, SG, SH, SI, SJ int32
	var pS, aZZ, aZ0, aZ1, aZ2, aZ3, aZ4, aW, tt, SK, SL, SM, SN, dA, SO, pT int32
	var SP, aZ5, aZ6, aZ7, kK, SQ, SR, pU, SS, aZ8, aZ9, a0a, kL, ST, SU, pV int32
	var SV, a0b, a0c, a0d, kM, SW, SX, pW, SY, a0e, a0f, a0g, kN, SZ, S0, pX int32
	var a0h, a0i, a0j, g8, S1, S2, S3, S4, pY, a0k, a0l, a0m, a0n, a0o, a0p, aX int32
	var tu, S5, S6, S7, S8, dB, S9, pZ, Ta, a0q, a0r, a0s, kO, Tb, Tc, p0 int32
	var Td, a0t, a0u, a0v, kP, Te, Tf, p1, Tg, a0w, a0x, a0y, kQ, Th, Ti, p2 int32
	var Tj, a0z, a0A, a0B, kR, Tk, Tl, p3, a0C, a0D, a0E, g9, Tm, Tn, To, Tp int32
	var Tq, a0F, a0G, kS, Tr, a0H, Ts, p4, a0I, a0J, a0K, ha, Tt, Tu, Tv, Tw int32
	var Tx, a0L, a0M, kT, Ty, a0N, Tz, p5, a0O, a0P, a0Q, hb, TA, TB, TC, TD int32
	var p6, a0R, a0S, a0T, a0U, a0V, p7, tv, a0W, a0X, a0Y, a0Z, EN, TE, p8, a00 int32
	var a01, a02, TF, TG, TH, TI, TJ, TK, a03, a04, kU, TL, a05, TM, p9, a06 int32
	var a07, a08, hc, TN, TO, TP, TQ, TR, a09, a1a, kV, TS, a1b, TT, qa, a1c int32
	var a1d, a1e, hd, TU, TV, TW, TX, a1f, a1g, qb, a1h, qc, TY, TZ, bw, T1 int32
	var T2, T3, A6, bx, T4, T5, b9, he, T6, T7, T8, a1i, a7, qd, a1j, a1k int32
	var T9, Ua, dC, Ub, a1l, a1m, a1n, Uc, a1o, a1p, a1q, tw, Ud, a1r, a1s, a1t int32
	var a1u, ex, a1v, tx, a1w, a1x, a1y, Ue, a1z, a1A, Uf, ty, Ug, Uh, Ui, hf int32
	var Uj, a1B, a1C, a1D, tz, a1E, Uk, a1F, a1G, a1H, ey, a1I, tA, a1J, a1K, a1L int32
	var Ul, a1M, a1N, Um, Un, Uo, Up, a1O, a1P, kW, a1Q, Uq, Ur, a1R, a1S, a1T int32
	var Us, Ut, Uu, Uv, Uw, Ux, Uy, Uz, EO, ez, UA, a1U, a1V, a1W, UB, a1X int32
	var a1Y, a1Z, tB, EP, a10, a11, a12, a13, hg, a14, tC, UC, a15, a16, a17, hh int32
	var UD, UE, EQ, eA, UF, a18, a19, a2a, UG, a2b, a2c, a2d, tD, ER, a2e, a2f int32
	var a2g, a2h, hi, a2i, tE, UH, a2j, a2k, a2l, hj, UI, UJ, ES, a2m, a2n, tF int32
	var UK, a2o, a2p, qe, UL, UM, UN, a2q, a2r, a2s, hk, UO, UP, a2t, a2u, kX int32
	var a2v, a2w, qf, hl, qg, kY, UQ, UR, US, UT, bc, hm, UU, UV, UW, cI int32
	var kZ, UX, UY, hn, k0, ET, UZ, a2x, a2y, by, qh, U0, a2z, a2A, tG, U1 int32
	var U2, tH, cJ, U3, a2B, a2C, a2D, U4, a2E, a2F, a2G, tI, EU, a2H, a2I, a2J int32
	var a2K, eB, a2L, tJ, a2M, a2N, a2O, U5, a2P, a2Q, U6, qi, U7, U8, EV, ho int32
	var U9, Va, a2R, a2S, a2T, EW, tK, a2U, a2V, a2W, a2X, eC, a2Y, tL, a2Z, a20 int32
	var a21, Vb, a22, a23, Vc, qj, Vd, Ve, k1, bO, Vf, a24, a25, a26, Vg, a27 int32
	var a28, a29, Vh, a3a, a3b, a3c, Vi, a3d, a3e, a3f, tM, a3g, Vj, a3h, a3i, a3j int32
	var eD, a3k, tN, a3l, a3m, a3n, Vk, a3o, a3p, Vl, qk, Vm, Vn, Vo, a3q, a3r int32
	var k2, a3s, Vp, a3t, a3u, a3v, ql, Vq, Vr, Vs, Vt, Vu, Vv, Vw, Vx, EX int32
	var eE, Vy, a3w, a3x, a3y, Vz, a3z, a3A, a3B, tO, EY, a3C, a3D, a3E, a3F, hp int32
	var a3G, tP, VA, a3H, a3I, a3J, hq, VB, VC, EZ, dD, VD, a3K, a3L, a3M, VE int32
	var a3N, a3O, a3P, VF, a3Q, a3R, a3S, tQ, E0, a3T, a3U, a3V, a3W, hr, a3X, tR int32
	var VG, a3Y, a3Z, a30, hs, VH, VI, A7, a31, VJ, a32, a33, av, eF, ht, VK int32
	var a34, a35, a36, VL, a37, a38, a39, tS, E1, a4a, a4b, a4c, a4d, eG, a4e, tT int32
	var a4f, a4g, a4h, VM, a4i, a4j, VN, VO, VP, VQ, eH, VR, VS, a4k, a4l, a4m int32
	var tU, a4n, a4o, a4p, a4q, eI, a4r, tV, a4s, a4t, a4u, VT, a4v, a4w, VU, VV int32
	var qm, VW, VX, VY, eJ, VZ, a4x, a4y, a4z, V0, a4A, a4B, a4C, tW, a4D, V1 int32
	var a4E, a4F, a4G, eK, a4H, tX, a4I, a4J, a4K, V2, a4L, a4M, V3, V4, V5, V6 int32
	var cK, V7, V8, a4N, a4O, a4P, V9, Wa, a4Q, a4R, a4S, Wb, Wc, a4T, a4U, a4V int32
	var tY, Wd, a4W, a4X, a4Y, a4Z, eL, a40, tZ, a41, a42, a43, We, a44, a45, Wf int32
	var Wg, qn, Wh, Wi, Wj, a46, a47, a48, k3, a49, Wk, a5a, a5b, a5c, k4, Wl int32
	var Wm, Wn, Wo, Wp, qo, Wq, a5d, a5e, a5f, hu, Wr, Ws, E2, eM, Wt, a5g int32
	var a5h, a5i, Wu, a5j, a5k, a5l, t0, E3, a5m, a5n, a5o, a5p, hv, a5q, t1, Wv int32
	var a5r, a5s, a5t, hw, Ww, Wx, E4, eN, Wy, a5u, a5v, a5w, Wz, a5x, a5y, a5z int32
	var t2, E5, a5A, a5B, a5C, a5D, hx, a5E, t3, WA, a5F, a5G, a5H, hy, WB, WC int32
	var A8, aI, a5I, a5J, a5K, a5L, a5M, a5N, a5O, a5P, a5Q, a5R, a5S, a5T, a5U, a5V int32
	var a5W, a5X, a5Y, a5Z, a50, a51, a52, a53, a54, a55, a56, a57, a58, a59, a6a, a6b int32
	var a6c, a6d, a6e, a6f, a6g, a6h, a6i, a6j, a6k, a6l, aJ, WD, a6m, a6n, a6o, WE int32
	var a6p, a6q, a6r, WF, a6s, a6t, a6u, WG, a6v, a6w, a6x, WH, a6y, a6z, a6A, WI int32
	var a6B, a6C, a6D, WJ, a6E, a6F, a6G, WK, a6H, a6I, a6J, WL, a6K, a6L, a6M, WM int32
	var a6N, a6O, a6P, WN, a6Q, a6R, a6S, WO, a6T, a6U, a6V, t4, a6W, WP, a6X, a6Y int32
	var a6Z, eO, a60, WQ, WR, WS, WT, WU, WV, WW, WX, a61, a62, a63, WY, WZ int32
	var cp, W0, W1, a64, a65, a66, W2, W3, a67, a68, a69, W4, W5, a7a, a7b, a7c int32
	var W6, W7, a7d, a7e, a7f, t5, a7g, a7h, a7i, a7j, hz, a7k, t6, W8, W9, a7l int32
	var a7m, a7n, k5, Xa, Xb, Xc, dE, Xd, a7o, a7p, a7q, Xe, a7r, a7s, a7t, Xf int32
	var a7u, a7v, a7w, t7, E6, a7x, a7y, a7z, a7A, hA, a7B, t8, Xg, Xh, a7C, a7D int32
	var a7E, Xi, Xj, au, Xk, Xl, a7F, a7G, a7H, Xm, Xn, a7I, a7J, a7K, Xo, Xp int32
	var a7L, a7M, a7N, Xq, Xr, a7O, a7P, a7Q, Xs, Xt, a7R, a7S, a7T, Xu, Xv, a7U int32
	var a7V, a7W, Xw, Xx, a7X, a7Y, a7Z, Xy, Xz, a70, a71, a72, XA, XB, a73, a74 int32
	var a75, XC, XD, a76, a77, a78, XE, XF, a79, a8a, a8b, XG, XH, a8c, a8d, a8e int32
	var XI, XJ, a8f, a8g, a8h, XK, XL, a8i, a8j, a8k, XM, XN, a8l, a8m, a8n, XO int32
	var XP, a8o, a8p, a8q, XQ, XR, a8r, a8s, a8t, XS, XT, a8u, a8v, a8w, A9, t9 int32
	var a8x, a8y, a8z, a8A, ca, a8B, a8C, a8D, XU, k6, a8E, a8F, qp, k7, a8G, a8H int32
	var ua, XV, XW, XX, XY, XZ, X0, X1, qq, a8I, a8J, a8K, ub, a8L, X2, X3 int32
	var X4, X5, k8, a8M, a8N, uc, X6, X7, a8O, a8P, a8Q, k9, X8, X9, cL, Ya int32
	var a8R, a8S, a8T, Yb, a8U, a8V, a8W, Yc, a8X, a8Y, a8Z, Yd, a80, a81, a82, ud int32
	var E7, a83, a84, a85, a86, eP, a87, a88, E8, Ye, ue, Yf, Yg, a89, a9a, a9b int32
	var Yh, Yi, a9c, a9d, hB, a9e, Yj, a9f, Yk, a9g, a9h, la, Yl, Ym, az, bz int32
	var hC, Yn, Yo, Yp, cq, Yq, Yr, eQ, hD, Ys, Yt, Yu, a9i, aY, uf, a9j int32
	var a9k, Ba, Yv, Yw, Yx, cr, ug, cs, a9l, a9m, a9n, a9o, a9p, a9q, a9r, a9s int32
	var a9t, a9u, a9v, a9w, b1, Yy, a9x, a9y, a9z, Yz, a9A, a9B, a9C, YA, a9D, a9E int32
	var a9F, YB, a9G, a9H, a9I, YC, a9J, a9K, a9L, YD, a9M, a9N, a9O, uh, E9, a9P int32
	var a9Q, a9R, a9S, dF, a9T, YE, YF, YG, YH, YI, YJ, a9U, a9V, a9W, YK, a9X int32
	var a9Y, YL, Fa, YM, YN, eR, YO, YP, a9Z, a90, a91, YQ, YR, a92, a93, a94 int32
	var Bb, ui, a95, a96, a97, a98, dG, a99, baa, uj, bab, bac, bad, YS, bae, baf int32
	var YT, uk, YU, YV, bag, bah, hE, bai, YW, YX, YY, YZ, baj, bak, bal, Bc int32
	var Y0, Y1, Y2, Y3, Y4, Y5, Y6, Y7, Y8, Fb, bam, ban, bao, bap, Y9, Fc int32
	var baq, bar, bas, bat, Za, Fd, bau, bav, baw, bax, Zb, Fe, bay, baz, baA, baB int32
	var Zc, Ff, baC, baD, baE, baF, Zd, Fg, baG, baH, baI, baJ, Fh, Fi, baK, baL int32
	var baM, baN, Bd, baO, baP, qr, qs, Fj, baQ, Ze, baR, lb, Zf, qt, Zg, Zh int32
	var Zi, Zj, Zk, baS, baT, baU, hF, Zl, Zm, baV, baW, qu, Zn, baX, baY, baZ int32
	var hG, Zo, Zp, hH, Zq, ba0, ba1, ba2, ul, Fk, ba3, ba4, ba5, ba6, hI, ba7 int32
	var um, Zr, ba8, ba9, bba, un, Zs, Zt, cM, Zu, bbb, bbc, bbd, Zv, bbe, bbf int32
	var bbg, Zw, bbh, bbi, bbj, Zx, bbk, bbl, bbm, uo, Fl, bbn, bbo, bbp, bbq, hJ int32
	var bbr, up, Zy, bbs, bbt, bbu, hK, Zz, ZA, bbv, bbw, qv, bd, hL, ZB, ZC int32
	var ZD, ct, lc, ZE, ZF, eS, Be, ZG, ZH, bbx, cN, qw, bby, bbz, Bf, ZI int32
	var ZJ, hM, ZK, bbA, bbB, bbC, bbD, bbE, bbF, ZL, bbG, bbH, ZM, ZN, ZO, bbI int32
	var bbJ, ld, bbK, ZP, bbL, bbM, bbN, Bg, ZQ, ZR, ZS, ZT, ZU, ZV, ZW, ZX int32
	var eT, ZY, bbO, bbP, bbQ, ZZ, bbR, bbS, bbT, uq, Fm, bbU, bbV, bbW, bbX, hN int32
	var bbY, ur, Z0, bbZ, bb0, bb1, hO, Z1, Z2, dH, Z3, bb2, bb3, bb4, Z4, bb5 int32
	var bb6, bb7, Z5, bb8, bb9, bca, us, Fn, bcb, bcc, bcd, bce, hP, bcf, ut, Z6 int32
	var bcg, bch, bci, uu, Z7, Z8, dI, Z9, bcj, bck, bcl, aaa, bcm, bcn, bco, aab int32
	var bcp, bcq, bcr, uv, Fo, bcs, bct, bcu, bcv, hQ, bcw, uw, aac, bcx, bcy, bcz int32
	var hR, aad, aae, dJ, aaf, bcA, bcB, bcC, aag, bcD, bcE, bcF, aah, bcG, bcH, bcI int32
	var ux, Fp, bcJ, bcK, bcL, bcM, hS, bcN, uy, aai, bcO, bcP, bcQ, uz, aaj, aak int32
	var eU, aal, bcR, bcS, bcT, aam, bcU, bcV, bcW, uA, Fq, bcX, bcY, bcZ, bc0, hT int32
	var bc1, uB, aan, bc2, bc3, bc4, hU, aao, aap, eV, aaq, bc5, bc6, bc7, aar, bc8 int32
	var bc9, bda, uC, Fr, bdb, bdc, bdd, bde, hV, bdf, uD, aas, bdg, bdh, bdi, uE int32
	var aat, aau, eW, aav, bdj, bdk, bdl, aaw, bdm, bdn, bdo, uF, Fs, bdp, bdq, bdr int32
	var bds, hW, bdt, uG, aax, bdu, bdv, bdw, hX, aay, aaz, eX, aaA, bdx, bdy, bdz int32
	var aaB, bdA, bdB, bdC, uH, Ft, bdD, bdE, bdF, bdG, hY, bdH, uI, aaC, bdI, bdJ int32
	var bdK, uJ, aaD, aaE, cO, aaF, bdL, bdM, bdN, aaG, bdO, bdP, bdQ, aaH, bdR, bdS int32
	var bdT, aaI, bdU, bdV, bdW, uK, Fu, bdX, bdY, bdZ, bd0, hZ, bd1, uL, aaJ, bd2 int32
	var bd3, bd4, h0, aaK, aaL, bd5, bd6, qx, bA, h1, aaM, aaN, aaO, cP, le, aaP int32
	var aaQ, h2, lf, aaR, aaS, bd7, cb, uM, bd8, bd9, Bh, aaT, aaU, J, aaV, bea int32
	var beb, bec, aaW, bed, bee, bef, aaX, beg, beh, bei, aaY, bej, bek, bel, aaZ, bem int32
	var ben, beo, aa0, bep, beq, ber, aa1, bes, bet, beu, aa2, bev, bew, bex, aa3, bey int32
	var bez, beA, aa4, beB, beC, beD, aa5, beE, beF, beG, aa6, beH, beI, beJ, aa7, beK int32
	var beL, beM, aa8, beN, beO, beP, aa9, beQ, beR, beS, aba, beT, beU, beV, abb, beW int32
	var beX, beY, abc, beZ, be0, be1, abd, be2, be3, be4, abe, be5, be6, be7, abf, be8 int32
	var be9, bfa, abg, bfb, bfc, bfd, abh, bfe, bff, bfg, abi, bfh, bfi, bfj, abj, bfk int32
	var bfl, bfm, abk, bfn, bfo, bfp, abl, bfq, bfr, bfs, abm, bft, bfu, bfv, abn, bfw int32
	var bfx, bfy, abo, bfz, bfA, bfB, abp, bfC, bfD, bfE, abq, bfF, bfG, bfH, abr, bfI int32
	var bfJ, bfK, abs, bfL, bfM, bfN, abt, bfO, bfP, bfQ, abu, bfR, bfS, bfT, abv, bfU int32
	var bfV, bfW, abw, bfX, bfY, bfZ, abx, bf0, bf1, bf2, aby, bf3, bf4, bf5, abz, bf6 int32
	var bf7, bf8, bf9, bga, bgb, abA, bgc, bgd, abB, abC, abD, bge, bgf, lg, bgg, abE int32
	var bgh, bgi, bgj, Bi, abF, abG, abH, abI, abJ, abK, abL, abM, bgk, bgl, h3, bgm int32
	var abN, bgn, abO, bgo, bgp, lh, h4, abP, abQ, bgq, h5, h6, abR, abS, bgr, bgs int32
	var qy, uN, bgt, qz, li, abT, abU, bgu, qA, Bj, abV, abW, bgv, qB, lj, abX int32
	var abY, abZ, ab0, bgw, qC, uO, ab1, ab2, ab3, bgx, bgy, bgz, h7, ab4, ab5, P int32
	var ab6, bgA, bgB, bgC, ab7, bgD, bgE, bgF, ab8, bgG, bgH, bgI, ab9, bgJ, bgK, bgL int32
	var aca, bgM, bgN, bgO, acb, bgP, bgQ, bgR, acc, bgS, bgT, bgU, acd, bgV, bgW, bgX int32
	var ace, bgY, bgZ, bg0, acf, bg1, bg2, bg3, acg, bg4, bg5, bg6, ach, bg7, bg8, bg9 int32
	var aci, bha, bhb, bhc, acj, bhd, bhe, bhf, ack, bhg, bhh, bhi, acl, bhj, bhk, bhl int32
	var acm, bhm, bhn, bho, acn, bhp, bhq, bhr, aco, bhs, bht, bhu, acp, bhv, bhw, bhx int32
	var acq, bhy, bhz, bhA, acr, bhB, bhC, bhD, acs, bhE, bhF, bhG, act, bhH, bhI, bhJ int32
	var acu, bhK, bhL, bhM, acv, bhN, bhO, bhP, acw, bhQ, bhR, bhS, acx, bhT, bhU, bhV int32
	var acy, bhW, bhX, bhY, acz, bhZ, bh0, bh1, acA, bh2, bh3, bh4, acB, bh5, bh6, bh7 int32
	var uP, Fv, bh8, bh9, bia, bib, a8, bic, bid, bie, acC, bif, big, uQ, bih, acD int32
	var acE, acF, acG, bii, bij, bik, qD, bil, bim, uR, Bk, acH, acI, acJ, acK, acL int32
	var acM, acN, bin, bio, bip, qE, biq, bir, uS, uT, acO, acP, acQ, acR, acS, acT int32
	var bis, bit, biu, uU, biv, acU, acV, acW, acX, biw, bix, uV, acY, biy, biz, biA int32
	var Bl, acZ, ac0, biB, biC, h8, biD, ac1, biE, ac2, biF, biG, lk, Bm, ac3, ac4 int32
	var E, be, h9, ac5, ac6, ac7, cQ, ll, ac8, ac9, ia, lm, ada, adb, biH, aD int32
	var qF, adc, biI, biJ, add, ade, aA, uW, Q, Bn, adf, biK, biL, biM, adg, biN int32
	var biO, biP, adh, biQ, biR, biS, adi, biT, biU, biV, adj, biW, biX, biY, adk, biZ int32
	var bi0, bi1, adl, bi2, bi3, bi4, adm, bi5, bi6, bi7, adn, bi8, bi9, bja, ado, bjb int32
	var bjc, bjd, adp, bje, bjf, bjg, adq, bjh, bji, bjj, adr, bjk, bjl, bjm, ads, bjn int32
	var bjo, bjp, adt, bjq, bjr, bjs, adu, bjt, bju, bjv, adv, bjw, bjx, bjy, adw, bjz int32
	var bjA, bjB, adx, bjC, bjD, bjE, ady, bjF, bjG, bjH, adz, bjI, bjJ, bjK, adA, bjL int32
	var bjM, bjN, adB, bjO, bjP, bjQ, adC, bjR, bjS, bjT, adD, bjU, bjV, bjW, adE, bjX int32
	var bjY, bjZ, adF, bj0, bj1, bj2, adG, bj3, bj4, bj5, adH, bj6, bj7, bj8, adI, bj9 int32
	var bka, bkb, adJ, bkc, bkd, bke, adK, bkf, bkg, bkh, adL, bki, bkj, bkk, adM, bkl int32
	var bkm, bkn, bko, bkp, bkq, adN, bkr, bks, adO, adP, adQ, U, adR, bkt, bku, bkv int32
	var adS, bkw, bkx, bky, adT, bkz, bkA, bkB, adU, bkC, bkD, bkE, adV, bkF, bkG, bkH int32
	var adW, bkI, bkJ, bkK, adX, bkL, bkM, bkN, adY, bkO, bkP, bkQ, adZ, bkR, bkS, bkT int32
	var ad0, bkU, bkV, bkW, ad1, bkX, bkY, bkZ, ad2, bk0, bk1, bk2, ad3, bk3, bk4, bk5 int32
	var ad4, bk6, bk7, bk8, ad5, bk9, bla, blb, ad6, blc, bld, ble, ad7, blf, blg, blh int32
	var ad8, bli, blj, blk, ad9, bll, blm, bln, aea, blo, blp, blq, aeb, blr, bls, blt int32
	var aec, blu, blv, blw, aed, blx, bly, blz, aee, blA, blB, blC, aef, blD, blE, blF int32
	var aeg, blG, blH, blI, aeh, blJ, blK, blL, aei, blM, blN, blO, aej, blP, blQ, blR int32
	var aek, blS, blT, blU, uX, Fw, blV, blW, blX, blY, bf, blZ, bl0, bl1, ael, bl2 int32
	var bl3, uY, bl4, aem, aen, aeo, aep, bl5, bl6, bl7, qG, bl8, bl9, uZ, aeq, aer int32
	var aes, aet, aeu, aev, aew, bma, bmb, bmc, qH, bmd, bme, u0, aex, aey, aez, aeA int32
	var aeB, aeC, bmf, bmg, bmh, u1, bmi, aeD, aeE, aeF, aeG, bmj, bmk, u2, bml, bmm int32
	var bmn, aeH, bmo, bmp, aeI, Bo, aeJ, aeK, ib, aeL, bmq, bmr, bms, u3, Fx, bmt int32
	var bmu, bmv, bmw, eY, bmx, u4, bmy, bmz, bmA, aeM, bmB, bmC, aeN, Fy, aeO, aeP int32
	var eZ, aeQ, bmD, bmE, bmF, aeR, bmG, bmH, bmI, u5, Fz, bmJ, bmK, bmL, bmM, dK int32
	var bmN, bmO, u6, bmP, bmQ, bmR, aeS, bmS, bmT, aeT, Bp, aeU, aeV, cR, aeW, bmU int32
	var bmV, bmW, aeX, bmX, bmY, bmZ, aeY, bm0, bm1, bm2, aeZ, bm3, bm4, bm5, u7, bm6 int32
	var ae0, bm7, bm8, bm9, e0, bna, u8, bnb, bnc, bnd, ae1, bne, bnf, ae2, FA, ae3 int32
	var ae4, bng, bnh, ic, bni, ae5, ae6, ae7, bnj, bnk, bnl, Bq, ae8, ae9, afa, afb int32
	var afc, afd, afe, aff, afg, FB, bnm, afh, bnn, C, aG, afi, bno, bnp, bnq, afj int32
	var bnr, bns, bnt, afk, bnu, bnv, bnw, afl, bnx, bny, bnz, afm, bnA, bnB, bnC, afn int32
	var bnD, bnE, bnF, afo, bnG, bnH, bnI, afp, bnJ, bnK, bnL, afq, bnM, bnN, bnO, afr int32
	var bnP, bnQ, bnR, afs, bnS, bnT, bnU, aft, bnV, bnW, bnX, afu, bnY, bnZ, bn0, afv int32
	var bn1, bn2, bn3, bn4, bn5, bn6, afw, bn7, bn8, afx, afy, afz, bn9, boa, afA, afB int32
	var afC, bob, boc, afD, FC, Br, bod, boe, qI, bof, FD, bog, ln, afE, lo, afF int32
	var afG, afH, afI, boh, boi, boj, afJ, bok, bol, afK, lp, afL, afM, FE, bom, bon int32
	var qJ, boo, afN, bop, lq, afO, lr, afP, afQ, afR, afS, afT, FF, boq, bor, bos int32
	var afU, bot, bou, afV, ls, afW, afX, bov, bow, lt, FG, u9, box, boy, boz, boA int32
	var lu, boB, afY, boC, lv, afZ, lw, af0, af1, af2, af3, af4, af5, af6, af7, af8 int32
	var boD, boE, boF, af9, boG, boH, aga, lx, agb, agc, FH, boI, boJ, qK, boK, agd int32
	var boL, ly, age, lz, agf, agg, agh, agi, agj, Bs, boM, boN, boO, agk, boP, boQ int32
	var agl, lA, agm, agn, Bt, boR, boS, qL, boT, FI, boU, lB, ago, lC, agp, agq int32
	var agr, ags, boV, boW, boX, agt, boY, boZ, agu, lD, agv, agw, bo0, bo1, bo2, agx int32
	var bo3, bo4, bo5, bo6, agy, agz, bo7, bo8, bo9, agA, bpa, bpb, bpc, bpd, agB, FJ int32
	var bpe, bpf, lE, FK, va, bpg, bph, bpi, bpj, lF, bpk, FL, bpl, lG, agC, lH int32
	var agD, agE, agF, agG, agH, agI, agJ, bpm, bpn, bpo, agK, bpp, bpq, agL, lI, agM int32
	var agN, FM, bpr, bps, lJ, FN, vb, bpt, bpu, bpv, bpw, lK, Bu, bpx, agO, bpy int32
	var lL, agP, lM, agQ, agR, agS, agT, agU, agV, agW, agX, agY, FO, bpz, bpA, bpB int32
	var agZ, bpC, bpD, ag0, lN, ag1, ag2, bpE, bpF, bpG, ag3, bpH, bpI, bpJ, bpK, ag4 int32
	var ag5, bpL, bpM, bpN, ag6, bpO, bpP, bpQ, bpR, ag7, Bv, Bw, bpS, bpT, lO, bpU int32
	var bpV, qM, Bx, ag8, bpW, lP, ag9, lQ, aha, ahb, ahc, ahd, ahe, ahf, ahg, ahh int32
	var ahi, FP, bpX, bpY, bpZ, ahj, bp0, bp1, ahk, lR, ahl, ahm, aB, ahn, bp2, bp3 int32
	var bp4, aho, bp5, bp6, bp7, ahp, bp8, bp9, bqa, ahq, bqb, bqc, bqd, ahr, bqe, bqf int32
	var bqg, ahs, bqh, bqi, bqj, aht, bqk, bql, bqm, ahu, bqn, bqo, bqp, ahv, bqq, bqr int32
	var bqs, ahw, bqt, bqu, bqv, ahx, bqw, bqx, bqy, ahy, bqz, bqA, bqB, ahz, bqC, bqD int32
	var bqE, ahA, bqF, bqG, bqH, vc, bqI, ahB, bqJ, bqK, bqL, bP, bqM, FQ, bqN, bqO int32
	var ahC, bqP, bqQ, qN, bqR, bqS, vd, FR, ahD, ahE, ahF, ahG, ahH, ahI, bqT, bqU int32
	var bqV, qO, bqW, bqX, ve, vf, ahJ, ahK, ahL, ahM, ahN, ahO, vg, bqY, bqZ, vh int32
	var lS, By, ahP, ahQ, bq0, bq1, bq2, ahR, bq3, bq4, ahS, lT, ahT, ahU, e1, ahV int32
	var bq5, bq6, bq7, ahW, bq8, bq9, bra, vi, FS, brb, brc, brd, bre, e2, brf, vj int32
	var brg, brh, bri, ahX, brj, brk, ahY, FT, ahZ, ah0, e3, ah1, brl, brm, brn, ah2 int32
	var bro, brp, brq, vk, FU, brr, brs, brt, bru, e4, brv, vl, brw, brx, bry, ah3 int32
	var brz, brA, ah4, lU, ah5, ah6, e5, ah7, brB, brC, brD, ah8, brE, brF, brG, vm int32
	var FV, brH, brI, brJ, brK, e6, brL, vn, brM, brN, brO, ah9, brP, brQ, aia, FW int32
	var aib, aic, aid, brR, brS, brT, id, brU, brV, brW, vo, aie, qP, aif, aig, aih int32
	var brX, brY, brZ, qQ, aii, aij, aik, ail, aim, ain, aio, FX, br0, aip, br1, c int32
	var G, aiq, br2, br3, br4, air, br5, br6, br7, ais, br8, br9, bsa, ait, bsb, bsc int32
	var bsd, aiu, bse, bsf, bsg, aiv, bsh, bsi, bsj, aiw, bsk, bsl, bsm, aix, bsn, bso int32
	var bsp, aiy, bsq, bsr, bss, aiz, bst, bsu, bsv, aiA, bsw, bsx, bsy, aiB, bsz, bsA int32
	var bsB, aiC, bsC, bsD, bsE, aiD, bsF, bsG, bsH, aiE, bsI, bsJ, bsK, aiF, bsL, bsM int32
	var bsN, aiG, bsO, bsP, bsQ, aiH, bsR, bsS, bsT, aiI, bsU, bsV, bsW, aiJ, bsX, bsY int32
	var bsZ, aiK, bs0, bs1, bs2, aiL, bs3, bs4, bs5, aiM, bs6, bs7, bs8, aiN, bs9, bta int32
	var btb, aiO, btc, btd, bte, aiP, btf, btg, bth, aiQ, bti, btj, btk, aiR, btl, btm int32
	var btn, aiS, bto, btp, btq, aiT, btr, bts, btt, aiU, btu, btv, btw, aiV, btx, bty int32
	var btz, aiW, btA, btB, btC, aiX, btD, btE, btF, aiY, btG, btH, btI, aiZ, btJ, btK int32
	var btL, ai0, btM, btN, btO, ai1, btP, btQ, btR, ai2, btS, btT, btU, ai3, btV, btW int32
	var btX, ai4, btY, btZ, bt0, ai5, bt1, bt2, bt3, ai6, bt4, bt5, bt6, ai7, bt7, bt8 int32
	var bt9, ai8, bua, bub, buc, bud, bue, buf, ai9, bug, buh, aja, ajb, ajc, bui, buj int32
	var buk, ajd, bul, bum, bun, buo, aje, FY, Bz, bup, buq, qR, lV, ajf, bur, FZ int32
	var bus, lW, ajg, lX, ajh, aji, ajj, ajk, but, buu, buv, ajl, buw, bux, ajm, F0 int32
	var ajn, ajo, buy, buz, ajp, ajq, ajr, buA, buB, ajs, ajt, buC, buD, aju, ajv, ajw int32
	var buE, buF, ajx, ajy, buG, buH, buI, ajz, buJ, buK, buL, buM, ajA, buN, buO, buP int32
	var ajB, buQ, buR, buS, buT, ajC, buU, buV, buW, ajD, buX, buY, buZ, bu0, ajE, bu1 int32
	var bu2, bu3, ajF, bu4, bu5, bu6, bu7, ajG, bu8, bu9, ajH, ajI, ajJ, bva, bvb, ajK int32
	var bvc, bvd, bve, ajL, bvf, bvg, bvh, bvi, ajM, bvj, bvk, bvl, ajN, bvm, bvn, bvo int32
	var bvp, ajO, bvq, bvr, bvs, ajP, bvt, bvu, bvv, bvw, ajQ, bvx, bvy, bvz, ajR, bvA int32
	var bvB, bvC, bvD, ajS, bvE, bvF, bvG, ajT, bvH, bvI, bvJ, bvK, ajU, bvL, bvM, bvN int32
	var ajV, bvO, bvP, bvQ, bvR, ajW, bvS, bvT, bvU, ajX, bvV, bvW, bvX, bvY, ajY, bvZ int32
	var bv0, bv1, ajZ, bv2, bv3, bv4, bv5, aj0, bv6, bv7, bv8, aj1, bv9, bwa, bwb, bwc int32
	var aj2, bwd, bwe, lY, F1, vp, bwf, bwg, bwh, bwi, lZ, bwj, aj3, bwk, l1, aj4 int32
	var l2, aj5, aj6, aj7, aj8, aj9, aka, akb, akc, akd, bwl, bwm, bwn, ake, bwo, bwp int32
	var akf, F2, akg, akh, bwq, bwr, bws, aki, bwt, bwu, bwv, bww, akj, bwx, bwy, bwz int32
	var akk, bwA, bwB, bwC, bwD, akl, bwE, bwF, bwG, akm, bwH, bwI, bwJ, bwK, akn, F3 int32
	var bwL, bwM, l3, vq, ako, bwN, bwO, bwP, bwQ, l4, vr, bwR, akp, bwS, l5, akq int32
	var l6, akr, aks, akt, aku, akv, akw, akx, aky, akz, vs, bwT, bwU, bwV, akA, bwW int32
	var bwX, akB, F4, akC, akD, F5, bwY, bwZ, l7, vt, akE, bw0, bw1, bw2, bw3, l8 int32
	var l9, bw4, akF, bw5, ma, akG, mb, akH, akI, akJ, akK, akL, akM, akN, akO, akP int32
	var vu, bw6, bw7, bw8, akQ, bw9, bxa, akR, F6, akS, akT, bxb, bxc, bxd, akU, bxe int32
	var bxf, bxg, bxh, akV, bxi, bxj, qS, bxk, F7, bxl, mc, akW, md, akX, akY, akZ int32
	var ak0, ak1, bxm, bxn, bxo, ak2, bxp, bxq, ak3, F8, ak4, ak5, BA, bxr, bxs, qT int32
	var bxt, F9, bxu, me, ak6, mf, ak7, ak8, ak9, ala, bxv, bxw, bxx, alb, bxy, bxz int32
	var alc, Ga, ald, ale, bxA, bxB, alf, alg, alh, bxC, bxD, ali, bxE, bxF, bxG, alj int32
	var bxH, bxI, bxJ, bxK, alk, bxL, bxM, all, alm, aln, bxN, bxO, alo, BB, bxP, bxQ int32
	var qU, bxR, Gb, bxS, mg, alp, mh, alq, alr, als, alt, bxT, bxU, bxV, alu, bxW int32
	var bxX, alv, Gc, alw, alx, bxY, bxZ, qV, bx0, Gd, bx1, mi, aly, mj, alz, alA int32
	var alB, alC, alD, bx2, bx3, bx4, alE, bx5, bx6, alF, Ge, alG, alH, bx7, bx8, alI int32
	var alJ, alK, bx9, bya, alL, byb, byc, byd, alM, bye, byf, byg, byh, alN, byi, byj int32
	var byk, alO, byl, bym, byn, byo, alP, byp, byq, byr, alQ, bys, byt, byu, byv, alR int32
	var BC, byw, byx, qW, byy, Gf, byz, mk, alS, ml, alT, alU, alV, alW, byA, byB int32
	var byC, alX, byD, byE, alY, Gg, alZ, al0, byF, byG, al1, al2, al3, byH, byI, al4 int32
	var BD, byJ, byK, qX, byL, Gh, byM, mm, al5, mn, al6, al7, al8, al9, byN, byO int32
	var byP, ama, byQ, byR, amb, Gi, amc, amd, byS, byT, byU, ame, byV, byW, byX, byY int32
	var amf, byZ, by0, by1, amg, by2, by3, by4, by5, amh, by6, by7, by8, ami, by9, bza int32
	var bzb, bzc, amj, bzd, bze, bzf, amk, bzg, bzh, bzi, bzj, aml, bzk, bzl, bzm, amm int32
	var bzn, bzo, bzp, bzq, amn, dL, bzr, bzs, bzt, bzu, cu, amo, bzv, bzw, bzx, amp int32
	var bzy, bzz, bzA, amq, bzB, bzC, bzD, amr, bzE, bzF, bzG, vv, bzH, ams, bzI, bzJ int32
	var bzK, e7, bzL, amt, amu, amv, amw, amx, amy, mo, amz, amA, bzM, bzN, bzO, amB int32
	var bzP, bzQ, amC, mp, amD, amE, dM, amF, bzR, bzS, bzT, amG, bzU, bzV, bzW, amH int32
	var bzX, bzY, bzZ, vw, bz0, amI, bz1, bz2, bz3, ie, bz4, vx, mq, amJ, amK, bz5 int32
	var bz6, bz7, amL, bz8, bz9, amM, mr, amN, amO, e8, amP, bAa, bAb, bAc, amQ, bAd int32
	var bAe, bAf, vy, Gj, bAg, bAh, bAi, bAj, e9, bAk, vz, bAl, bAm, bAn, amR, bAo int32
	var bAp, amS, amT, amU, amV, cS, amW, bAq, bAr, bAs, amX, bAt, bAu, bAv, amY, bAw int32
	var bAx, bAy, vA, amZ, bAz, bAA, bAB, bAC, fa, bAD, vB, bAE, bAF, bAG, am0, bAH int32
	var bAI, am1, ms, am2, am3, am4, bAJ, bAK, bAL, ig, bAM, bAN, bAO, vC, am5, qY int32
	var am6, am7, am8, am9, bAP, bAQ, bAR, BE, ana, anb, anc, and, ane, anf, cT, ang int32
	var bAS, bAT, bAU, anh, bAV, bAW, bAX, ani, bAY, bAZ, bA0, anj, bA1, bA2, bA3, vD int32
	var Gk, bA4, bA5, bA6, bA7, ih, bA8, vE, ank, bA9, bBa, bBb, qZ, anl, anm, fb int32
	var ann, bBc, bBd, bBe, ano, bBf, bBg, bBh, vF, Gl, bBi, bBj, bBk, bBl, ii, bBm int32
	var vG, anp, bBn, bBo, bBp, ij, anq, anr, cU, ans, bBq, bBr, bBs, ant, bBt, bBu int32
	var bBv, anu, bBw, bBx, bBy, anv, bBz, bBA, bBB, vH, Gm, bBC, bBD, bBE, bBF, ik int32
	var bBG, vI, anw, bBH, bBI, bBJ, q0, anx, anz, anA, Gn, bBK, anB, bBL, F, fc int32
	var anC, bBM, bBN, bBO, anD, bBP, bBQ, bBR, bBS, bBT, bBU, anE, bBV, bBW, anF, anG int32
	var anH, Go, bBX, bBY, q1, bBZ, bB0, anI, bB1, mt, anJ, mu, anK, anL, anM, anN int32
	var anO, q2, bB2, bB3, bB4, anP, bB5, bB6, anQ, mv, anR, anS, il, anT, bB7, bB8 int32
	var bB9, vJ, Gp, bCa, bCb, bCc, bCd, mw, bCe, vK, anU, bCf, bCg, mx, anV, anW int32
	var bCh, bCi, bCj, anX, bCk, bCl, anY, my, anZ, an0, im, an1, bCm, bCn, bCo, vL int32
	var Gq, bCp, bCq, bCr, bCs, mz, bCt, vM, an2, bCu, bCv, mA, an3, an4, bCw, bCx int32
	var bCy, an5, bCz, bCA, an6, mB, an7, an8, fd, an9, bCB, bCC, bCD, vN, aoa, bCE int32
	var bCF, bCG, bCH, mC, bCI, vO, aob, bCJ, bCK, mD, aoc, aod, bCL, bCM, bCN, aoe int32
	var bCO, bCP, aof, mE, aog, aoh, in, aoi, bCQ, bCR, bCS, vP, Gr, bCT, bCU, bCV int32
	var bCW, mF, bCX, vQ, aoj, bCY, bCZ, mG, aok, aol, bC0, bC1, bC2, aom, bC3, bC4 int32
	var aon, mH, aoo, aop, io, aoq, bC5, bC6, bC7, vR, Gs, bC8, bC9, bDa, bDb, mI int32
	var bDc, vS, aor, bDd, bDe, mJ, aos, aot, bDf, bDg, bDh, aou, bDi, bDj, aov, mK int32
	var aow, aox, fe, aoy, bDk, bDl, bDm, vT, aoz, bDn, bDo, bDp, bDq, mL, bDr, vU int32
	var aoA, bDs, bDt, mM, aoB, aoC, bDu, bDv, bDw, aoD, bDx, bDy, aoE, mN, aoF, aoG int32
	var ip, aoH, bDz, bDA, bDB, vV, Gt, bDC, bDD, bDE, bDF, mO, bDG, vW, aoI, bDH int32
	var bDI, mP, aoJ, aoK, bDJ, bDK, bDL, aoL, bDM, bDN, aoM, mQ, aoN, aoO, ff, aoP int32
	var bDO, bDP, bDQ, aoQ, bDR, bDS, bDT, vX, Gu, bDU, bDV, bDW, bDX, fg, bDY, vY int32
	var bDZ, bD0, bD1, aoR, bD2, bD3, aoS, aoT, aoU, aoV, aoW, bD4, bD5, bD6, cV, bD7 int32
	var BF, bD8, bD9, q3, aoX, bEa, Gv, bEb, mR, aoY, vZ, aoZ, ao0, ao1, ao2, BG int32
	var BH, BI, BJ, BK, ao3, q4, ao4, ao5, Gw, Gx, iq, ao6, ao7, bEc, bEd, bEe int32
	var q5, ao8, ao9, apa, apb, apc, apd, bEf, bEg, dN, bEh, bEi, fh, q6, bEj, bEk int32
	var q7, BL, bEl, ir, mS, ape, apf, bEm, bEn, q8, Gy, bEo, q9, ra, apg, aph int32
	var rb, rc, api, apj, apk, apl, apm, apn, apo, app, bEp, rd, is, apq, apr, aps int32
	var bEq, bEr, bEs, it, apt, apu, fi, apv, bEt, bEu, bEv, apw, bEw, bEx, bEy, v0 int32
	var Gz, bEz, bEA, bEB, bEC, iu, bED, v1, apx, bEE, bEF, bEG, iv, apy, apz, apA int32
	var GA, bEH, apB, bEI, aK, dO, apC, bEJ, bEK, bEL, apD, bEM, bEN, bEO, apE, bEP int32
	var bEQ, bER, bES, bET, bEU, apF, bEV, bEW, apG, apH, apI, bEX, bEY, re, iw, apJ int32
	var bEZ, GB, bE0, mT, apK, mU, apL, apM, apN, apO, apP, bE1, bE2, bE3, apQ, bE4 int32
	var bE5, apR, mV, apS, apT, apU, bE6, bE7, bE8, dP, bE9, GC, bFa, bFb, rf, bFc int32
	var GD, bFd, mW, apV, v2, apW, apX, apY, apZ, ap0, rg, ap1, ap2, ap3, ap4, bFe int32
	var bFf, bFg, rh, ap5, ap6, ap7, ap8, ap9, aqa, bFh, bFi, ri, bB, ix, aqb, aqc int32
	var aqd, H, mX, aqe, aqf, K, iy, aqg, aqh, bFj, D, BM, bFk, bFl, GE, aqi int32
	var aqj, aqk, aql, aqm, GF, aqn, aqo, bQ, aqp, aqq, bFm, bFn, bFo, aqr, bFp, bFq int32
	var bFr, aqs, bFs, bFt, bFu, aqt, bFv, bFw, bFx, aqu, bFy, bFz, bFA, aqv, bFB, bFC int32
	var bFD, aqw, bFE, bFF, bFG, aqx, bFH, bFI, bFJ, bFK, bFL, bFM, aqy, bFN, bFO, aqz int32
	var aqA, aqB, GG, bFP, bFQ, rj, aqC, bFR, aqD, bFS, mY, aqE, mZ, aqF, aqG, aqH int32
	var aqI, aqJ, bFT, bFU, bFV, aqK, bFW, bFX, aqL, rk, aqM, aqN, GH, bFY, bFZ, iz int32
	var bF0, bF1, iA, BN, bF2, aqO, bF3, aqP, bF4, bF5, m0, v3, aqQ, aqR, aqS, aqT int32
	var bF6, m1, aqU, m2, aqV, aqW, aqX, aqY, aqZ, aq0, aq1, aq2, aq3, aq4, bF7, bF8 int32
	var bF9, aq5, bGa, bGb, aq6, rl, aq7, aq8, BO, bGc, bGd, rm, aq9, bGe, BP, bGf int32
	var m3, ara, m4, arb, arc, ard, are, bGg, bGh, bGi, arf, bGj, bGk, arg, rn, arh int32
	var ari, BQ, bGl, bGm, ro, arj, bGn, GI, bGo, m5, ark, m6, arl, arm, arn, aro int32
	var bGp, bGq, bGr, arp, bGs, bGt, arq, rp, arr, ars, GJ, bGu, bGv, rq, art, bGw int32
	var aru, bGx, m7, arv, m8, arw, arx, ary, arz, arA, GK, bGy, bGz, bGA, arB, bGB int32
	var bGC, arC, rr, arD, arE, BR, bGD, bGE, rs, arF, bGF, BS, bGG, m9, arG, na int32
	var arH, arI, arJ, arK, bGH, bGI, bGJ, arL, bGK, bGL, arM, rt, arN, arO, iB, arP int32
	var arQ, bGM, bGN, bGO, v4, GL, bGP, bGQ, bGR, bGS, fj, bGT, v5, bGU, bGV, bGW int32
	var arR, bGX, bGY, arS, ru, arT, arU, fk, arV, arW, bGZ, bG0, bG1, arX, bG2, bG3 int32
	var bG4, v6, GM, bG5, bG6, bG7, bG8, fl, bG9, v7, bHa, bHb, bHc, arY, bHd, bHe int32
	var arZ, rv, ar0, ar1, iC, ar2, bHf, bHg, bHh, v8, GN, bHi, bHj, bHk, bHl, fm int32
	var bHm, v9, bHn, bHo, bHp, ar3, bHq, bHr, ar4, rw, ar5, ar6, fn, ar7, bHs, bHt int32
	var bHu, ar8, bHv, bHw, bHx, wa, GO, bHy, bHz, bHA, bHB, fo, bHC, wb, bHD, bHE int32
	var bHF, ar9, bHG, bHH, asa, rx, asb, asc, fp, asd, bHI, bHJ, bHK, ase, bHL, bHM int32
	var bHN, wc, GP, bHO, bHP, bHQ, bHR, fq, bHS, wd, bHT, bHU, bHV, asf, bHW, bHX int32
	var asg, ry, ash, asi, fr, asj, bHY, bHZ, bH0, ask, bH1, bH2, bH3, we, GQ, bH4 int32
	var bH5, bH6, bH7, fs, bH8, wf, bH9, bIa, bIb, asl, bIc, bId, asm, rz, asn, aso int32
	var ft, asp, bIe, bIf, bIg, asq, bIh, bIi, bIj, wg, GR, bIk, bIl, bIm, bIn, fu int32
	var bIo, wh, bIp, bIq, bIr, asr, bIs, bIt, ass, rA, ast, asu, cW, asv, bIu, bIv int32
	var bIw, asw, bIx, bIy, bIz, asx, bIA, bIB, bIC, asy, bID, bIE, bIF, wi, bIG, asz int32
	var bIH, bII, bIJ, fv, bIK, wj, bIL, bIM, bIN, asA, bIO, bIP, asB, rB, asC, asD int32
	var cX, asE, bIQ, bIR, bIS, asF, bIT, bIU, bIV, asG, bIW, bIX, bIY, asH, bIZ, bI0 int32
	var bI1, wk, bI2, asI, bI3, bI4, bI5, fw, bI6, wl, bI7, bI8, bI9, asJ, bJa, bJb int32
	var asK, rC, asL, asM, iD, asN, bJc, bJd, bJe, wm, GS, bJf, bJg, bJh, bJi, fx int32
	var bJj, wn, bJk, bJl, bJm, asO, bJn, bJo, asP, rD, asQ, asR, dQ, asS, bJp, bJq int32
	var bJr, asT, bJs, bJt, bJu, asU, bJv, bJw, bJx, wo, GT, bJy, bJz, bJA, bJB, fy int32
	var bJC, wp, bJD, bJE, bJF, asV, bJG, bJH, asW, rE, asX, asY, bJI, bJJ, fz, bJK int32
	var bJL, bJM, wq, rF, asZ, rG, as0, as1, rH, as2, bJN, bJO, bJP, wr, as3, as4 int32
	var as5, as6, as7, as8, as9, ata, atb, atc, bJQ, bJR, nb, bJS, bJT, rI, nc, iE int32
	var atd, ate, atf, atg, bJU, bJV, rJ, GU, rK, nd, ath, ati, atj, atk, atl, atm int32
	var bJW, bJX, bJY, atn, ato, dR, atp, bJZ, bJ0, bJ1, atq, bJ2, bJ3, bJ4, ws, atr int32
	var bJ5, bJ6, bJ7, bJ8, iF, bJ9, wt, ats, bKa, bKb, bKc, iG, att, atu, fA, atv int32
	var bKd, bKe, bKf, atw, bKg, bKh, bKi, wu, GV, bKj, bKk, bKl, bKm, iH, bKn, wv int32
	var atx, aty, bKo, bKp, bKq, atz, atA, dS, atB, bKr, bKs, bKt, atC, bKu, bKv, bKw int32
	var ww, atD, bKx, bKy, bKz, bKA, iI, bKB, wx, atE, bKC, bKD, bKE, iJ, atF, atG int32
	var fB, atH, bKF, bKG, bKH, atI, bKI, bKJ, bKK, wy, GW, bKL, bKM, bKN, bKO, iK int32
	var bKP, wz, atJ, atK, bKQ, bKR, bKS, atL, atM, dT, atN, bKT, bKU, bKV, atO, bKW int32
	var bKX, bKY, wA, atP, bKZ, bK0, bK1, bK2, iL, bK3, wB, atQ, bK4, bK5, bK6, iM int32
	var atR, atS, fC, atT, bK7, bK8, bK9, atU, bLa, bLb, bLc, wC, GX, bLd, bLe, bLf int32
	var bLg, iN, bLh, wD, atV, atW, bLi, bLj, bLk, atX, atY, cY, atZ, bLl, bLm, bLn int32
	var at0, bLo, bLp, bLq, at1, bLr, bLs, bLt, wE, at2, bLu, bLv, bLw, bLx, iO, bLy int32
	var wF, at3, bLz, bLA, bLB, iP, at4, at5, fD, at6, bLC, bLD, bLE, at7, bLF, bLG int32
	var bLH, wG, GY, bLI, bLJ, bLK, bLL, iQ, bLM, wH, at8, at9, bLN, bLO, bLP, aua int32
	var aub, dU, auc, bLQ, bLR, bLS, aud, bLT, bLU, bLV, wI, aue, bLW, bLX, bLY, bLZ int32
	var iR, bL0, wJ, auf, bL1, bL2, bL3, iS, aug, auh, dV, aui, bL4, bL5, bL6, auj int32
	var bL7, bL8, bL9, auk, bMa, bMb, bMc, wK, GZ, bMd, bMe, bMf, bMg, iT, bMh, wL int32
	var aul, aum, bMi, bMj, bMk, aun, auo, bMl, bMm, rL, bC, aup, auq, aur, aC, iU int32
	var aus, aut, aL, ne, auu, auv, bMn, I, rM, bMo, bMp, wM, auw, aux, auy, auz int32
	var auA, auB, auC, auD, auE, bg, G4, cZ, wN, auF, bMq, bMr, bMs, auG, bMt, bMu int32
	var bMv, auH, bMw, bMx, bMy, auI, bMz, bMA, bMB, wO, Ha, bMC, bMD, bME, bMF, dW int32
	var bMG, bMH, wP, bMI, bMJ, bMK, auJ, bML, bMM, auK, BT, auL, auM, fE, auN, bMN int32
	var bMO, bMP, auO, bMQ, bMR, bMS, wQ, Hb, bMT, bMU, bMV, bMW, fF, bMX, wR, bMY int32
	var bMZ, bM0, auP, bM1, bM2, auQ, wS, auR, auS, iV, auT, bM3, bM4, bM5, wT, Hc int32
	var bM6, bM7, bM8, bM9, fG, bNa, wU, bNb, bNc, bNd, auU, bNe, bNf, auV, BU, auW int32
	var auX, fH, auY, bNg, bNh, bNi, auZ, bNj, bNk, bNl, wV, Hd, bNm, bNn, bNo, bNp int32
	var fI, bNq, wW, bNr, bNs, bNt, au0, bNu, bNv, au1, wX, au2, au3, fJ, au4, bNw int32
	var bNx, bNy, au5, bNz, bNA, bNB, wY, bNC, au6, bND, bNE, bNF, fK, bNG, wZ, bNH int32
	var bNI, bNJ, au7, bNK, bNL, au8, BV, au9, ava, dX, avb, bNM, bNN, bNO, avc, bNP int32
	var bNQ, bNR, avd, bNS, bNT, bNU, w0, bNV, ave, bNW, bNX, bNY, fL, bNZ, w1, bN0 int32
	var bN1, bN2, avf, bN3, bN4, avg, w2, avh, avi, fM, avj, bN5, bN6, bN7, avk, bN8 int32
	var bN9, bOa, w3, bOb, avl, bOc, bOd, bOe, fN, bOf, w4, bOg, bOh, bOi, avm, bOj int32
	var bOk, avn, BW, avo, avp, fO, avq, bOl, bOm, bOn, avr, bOo, bOp, bOq, w5, bOr int32
	var avs, bOs, bOt, bOu, fP, bOv, w6, bOw, bOx, bOy, avt, bOz, bOA, avu, w7, avv int32
	var avw, fQ, avx, bOB, bOC, bOD, avy, bOE, bOF, bOG, w8, bOH, avz, bOI, bOJ, bOK int32
	var fR, bOL, w9, bOM, bON, bOO, avA, bOP, bOQ, avB, BX, avC, avD, c0, avE, bOR int32
	var bOS, bOT, avF, bOU, bOV, bOW, avG, bOX, bOY, bOZ, avH, bO0, bO1, bO2, xa, bO3 int32
	var avI, bO4, bO5, bO6, fS, bO7, xb, bO8, bO9, bPa, avJ, bPb, bPc, avK, xc, avL int32
	var avM, bPd, bPe, iW, bPf, avN, avO, avP, bPg, bPh, bPi, rN, avQ, avR, avS, avT int32
	var avU, avV, avW, avX, fT, avY, bPj, bPk, bPl, avZ, bPm, bPn, bPo, xd, He, bPp int32
	var bPq, bPr, bPs, iX, bPt, xe, av0, av1, bPu, bPv, bPw, av2, av3, dY, av4, bPx int32
	var bPy, bPz, av5, bPA, bPB, bPC, xf, av6, bPD, bPE, bPF, bPG, iY, bPH, xg, av7 int32
	var bPI, bPJ, bPK, BY, av8, av9, bPL, bPM, rO, bh, Hf, awa, awb, awc, aH, BZ int32
	var awd, awe, a9, awf, awg, bPN, af, Hg, bPO, bPP, rP, awh, awi, c1, awj, bPQ int32
	var bPR, bPS, b2, awk, bPT, bPU, bPV, awl, bPW, bPX, bPY, awm, bPZ, bP0, bP1, awn int32
	var bP2, bP3, bP4, awo, bP5, bP6, bP7, xh, awp, bP8, bP9, bQa, bQb, dZ, xi, bQc int32
	var awq, awr, aws, awt, awu, awv, bQd, bQe, bQf, aww, bQg, bQh, awx, B0, awy, awz int32
	var fU, awA, bQi, bQj, bQk, awB, bQl, bQm, bQn, xj, Hh, bQo, bQp, bQq, bQr, fV int32
	var bQs, xk, bQt, bQu, bQv, awC, bQw, bQx, awD, xl, awE, awF, d0, awG, bQy, bQz int32
	var bQA, awH, bQB, bQC, bQD, awI, bQE, bQF, bQG, xm, Hi, bQH, bQI, bQJ, bQK, fW int32
	var bQL, xn, bQM, bQN, bQO, awJ, bQP, bQQ, awK, B1, awL, awM, d1, awN, bQR, bQS int32
	var bQT, awO, bQU, bQV, bQW, awP, bQX, bQY, bQZ, xo, Hj, bQ0, bQ1, bQ2, bQ3, fX int32
	var bQ4, xp, bQ5, bQ6, bQ7, awQ, bQ8, bQ9, awR, xq, awS, awT, c2, awU, bRa, bRb int32
	var bRc, awV, bRd, bRe, bRf, awW, bRg, bRh, bRi, awX, bRj, bRk, bRl, xr, bRm, awY int32
	var bRn, bRo, bRp, fY, bRq, xs, bRr, bRs, bRt, awZ, bRu, bRv, aw0, B2, aw1, aw2 int32
	var d2, aw3, bRw, bRx, bRy, aw4, bRz, bRA, bRB, aw5, bRC, bRD, bRE, xt, Hk, bRF int32
	var bRG, bRH, bRI, fZ, bRJ, xu, bRK, bRL, bRM, aw6, bRN, bRO, aw7, xv, aw8, aw9 int32
	var bRP, bRQ, nf, bRR, axa, bRS, bRT, bRU, xw, axb, axc, axd, axe, axf, axg, axh int32
	var axi, bRV, bRW, rQ, bD, rR, axj, axk, axl, c3, xx, axm, axn, f0, rS, axo int32
	var axp, bRX, ak, xy, bRY, bRZ, Hl, axq, axr, c4, bR0, bR1, bR2, bR3, bR4, bR5 int32
	var bR6, bR7, c5, axs, bR8, bR9, bSa, axt, bSb, bSc, bSd, axu, bSe, bSf, bSg, xz int32
	var Hm, bSh, bSi, bSj, bSk, d3, bSl, axv, axw, axx, axy, axz, axA, bSm, bSn, bSo int32
	var axB, bSp, bSq, axC, axD, axE, c6, axF, bSr, bSs, bSt, b3, axG, bSu, bSv, bSw int32
	var axH, bSx, bSy, bSz, axI, bSA, bSB, bSC, axJ, bSD, bSE, bSF, axK, bSG, bSH, bSI int32
	var xA, axL, bSJ, bSK, bSL, bSM, d4, xB, bSN, axM, axN, axO, axP, axQ, axR, bSO int32
	var bSP, bSQ, axS, bSR, bSS, axT, Hn, axU, axV, f1, axW, bST, bSU, bSV, axX, bSW int32
	var bSX, bSY, xC, Ho, bSZ, bS0, bS1, bS2, f2, bS3, xD, bS4, bS5, bS6, axY, bS7 int32
	var bS8, axZ, xE, ax0, ax1, d5, ax2, bS9, bTa, bTb, ax3, bTc, bTd, bTe, ax4, bTf int32
	var bTg, bTh, xF, Hp, bTi, bTj, bTk, bTl, f3, bTm, xG, bTn, bTo, bTp, ax5, bTq int32
	var bTr, ax6, Hq, ax7, ax8, d6, ax9, bTs, bTt, bTu, aya, bTv, bTw, bTx, ayb, bTy int32
	var bTz, bTA, xH, Hr, bTB, bTC, bTD, bTE, f4, bTF, xI, bTG, bTH, bTI, ayc, bTJ int32
	var bTK, ayd, xJ, aye, ayf, c7, ayg, bTL, bTM, bTN, ayh, bTO, bTP, bTQ, ayi, bTR int32
	var bTS, bTT, ayj, bTU, bTV, bTW, xK, bTX, ayk, bTY, bTZ, bT0, f5, bT1, xL, bT2 int32
	var bT3, bT4, ayl, bT5, bT6, aym, Hs, ayn, ayo, d7, ayp, bT7, bT8, bT9, ayq, bUa int32
	var bUb, bUc, ayr, bUd, bUe, bUf, xM, Ht, bUg, bUh, bUi, bUj, f6, bUk, xN, bUl int32
	var bUm, bUn, ays, bUo, bUp, ayt, xO, ayu, ayv, bUq, bUr, iZ, bR, ayw, bUs, bUt int32
	var bUu, ayx, bUv, bUw, bUx, ayy, bUy, bUz, bUA, ayz, bUB, bUC, bUD, ayA, bUE, bUF int32
	var bUG, ayB, bUH, bUI, bUJ, ayC, bUK, bUL, bUM, xP, bUN, bUO, bUP, bUQ, ng, xQ int32
	var bUR, xR, ayD, nh, ayE, ayF, ayG, ayH, bUS, bUT, bUU, ayI, bUV, bUW, ayJ, xS int32
	var ayK, ayL, bUX, bUY, ni, bUZ, ayM, bU0, bU1, bU2, xT, ayN, ayO, ayP, ayQ, ayR int32
	var ayS, ayT, ayU, bU3, bU4, i0, nj, bU5, ayV, bU6, ayW, bU7, bU8, nk, i1, ayX int32
	var ayY, bS, rT, ayZ, ay0, ay1, cc, nl, ay2, ay3, c8, nm, Hu, ay4, bU9, bVa int32
	var B, rU, bVb, bVc, xU, ay5, ay6, d8, rV, al, ay7, bVd, bVe, bVf, ay8, bVg int32
	var bVh, bVi, ay9, bVj, bVk, bVl, aza, bVm, bVn, bVo, azb, bVp, bVq, bVr, azc, bVs int32
	var bVt, bVu, azd, bVv, bVw, bVx, aze, bVy, bVz, bVA, azf, bVB, bVC, bVD, azg, bVE int32
	var bVF, bVG, azh, bVH, bVI, bVJ, azi, bVK, bVL, bVM, azj, bVN, bVO, bVP, azk, bVQ int32
	var bVR, bVS, azl, bVT, bVU, bVV, azm, bVW, bVX, bVY, azn, bVZ, bV0, bV1, azo, bV2 int32
	var bV3, bV4, azp, bV5, bV6, bV7, azq, bV8, bV9, bWa, azr, bWb, bWc, bWd, xV, Hv int32
	var bWe, bWf, bWg, bWh, aZ, bWi, bWj, bWk, bWl, azs, bWm, bWn, rW, bWo, bWp, xW int32
	var azt, azu, azv, azw, azx, azy, bWq, bWr, bWs, azz, bWt, bWu, bWv, rX, bWw, bWx int32
	var xX, azA, azB, azC, azD, azE, azF, bWy, bWz, bWA, xY, bWB, azG, azH, azI, azJ int32
	var bWC, bWD, xZ, bWE, bWF, bWG, azK, bWH, bWI, azL, azM, azN, i2, azO, bWJ, bWK int32
	var bWL, x0, Hw, bWM, bWN, bWO, bWP, f7, bWQ, x1, bWR, bWS, bWT, azP, bWU, bWV int32
	var azQ, azR, azS, bWW, bWX, nn, azT, f8, Hx, azU, bWY, bWZ, bW0, azV, bW1, bW2 int32
	var bW3, x2, bW4, azW, bW5, bW6, bW7, no, bW8, x3, azX, np, azY, azZ, az0, az1 int32
	var bW9, bXa, bXb, az2, bXc, bXd, az3, az4, az5, f9, az6, bXe, bXf, bXg, x4, az7 int32
	var bXh, bXi, bXj, bXk, ga, bXl, x5, bXm, bXn, bXo, az8, bXp, bXq, az9, B3, aAa int32
	var aAb, gb, aAc, bXr, bXs, bXt, aAd, bXu, bXv, bXw, x6, Hy, bXx, bXy, bXz, bXA int32
	var d9, bXB, bXC, Hz, aAe, x7, bXD, bXE, bXF, aAf, bXG, bXH, aAg, aAh, aAi, c9 int32
	var aAj, bXI, bXJ, bXK, aAk, bXL, bXM, bXN, aAl, bXO, bXP, bXQ, x8, aAm, bXR, bXS int32
	var bXT, bXU, ea, bXV, bXW, HA, aAn, x9, bXX, bXY, bXZ, aAo, bX0, bX1, aAp, B4 int32
	var aAq, aAr, cd, aAs, bX2, bX3, bX4, aAt, bX5, bX6, bX7, aAu, bX8, bX9, bYa, aAv int32
	var bYb, bYc, bYd, aAw, bYe, bYf, bYg, aAx, bYh, bYi, bYj, ya, HB, bYk, bYl, bYm int32
	var bYn, da, bYo, bYp, bYq, HC, aAy, yb, bYr, bYs, bYt, aAz, bYu, bYv, aAA, aAB int32
	var aAC, cv, aAD, bYw, bYx, bYy, aAE, bYz, bYA, bYB, aAF, bYC, bYD, bYE, aAG, bYF int32
	var bYG, bYH, yc, aAH, bYI, bYJ, bYK, bYL, db, bYM, bYN, bYO, HD, aAI, yd, bYP int32
	var bYQ, bYR, aAJ, bYS, bYT, aAK, B5, aAL, aAM, cw, aAN, bYU, bYV, bYW, aAO, bYX int32
	var bYY, bYZ, b4, aAP, bY0, bY1, bY2, aAQ, bY3, bY4, bY5, aAR, bY6, bY7, bY8, aAS int32
	var bY9, bZa, bZb, aAT, bZc, bZd, bZe, ye, aAU, bZf, bZg, bZh, bZi, eb, HE, bZj int32
	var aAV, aAW, aAX, aAY, aAZ, aA0, bZk, bZl, bZm, aA1, bZn, bZo, aA2, aA3, aA4, aA5 int32
	var dc, aA6, bZp, bZq, bZr, aA7, bZs, bZt, bZu, aA8, bZv, bZw, bZx, aA9, bZy, bZz int32
	var bZA, yf, bZB, aBa, bZC, bZD, bZE, gc, bZF, yg, bZG, bZH, bZI, aBb, bZJ, bZK int32
	var aBc, aBd, aBe, cx, aBf, bZL, bZM, bZN, aBg, bZO, bZP, bZQ, aBh, bZR, bZS, bZT int32
	var aBi, bZU, bZV, bZW, yh, bZX, bZY, bZZ, bZ0, gd, bZ1, yi, bZ2, bZ3, bZ4, aBj int32
	var bZ5, bZ6, aBk, aBl, aBm, aBn, ge, aBo, bZ7, bZ8, bZ9, aBp, b0a, b0b, b0c, yj int32
	var HF, b0d, b0e, b0f, b0g, gf, b0h, yk, b0i, b0j, b0k, aBq, b0l, b0m, aBr, aBs int32
	var aBt, gg, aBu, b0n, b0o, b0p, yl, aBv, b0q, b0r, b0s, b0t, gh, b0u, ym, b0v int32
	var b0w, b0x, aBw, b0y, b0z, aBx, aBy, aBz, aBA, gi, aBB, b0A, b0B, b0C, aBC, b0D int32
	var b0E, b0F, yn, HG, b0G, b0H, b0I, b0J, gj, b0K, yo, b0L, b0M, b0N, aBD, b0O int32
	var b0P, aBE, aBF, aBG, dd, aBH, b0Q, b0R, b0S, aBI, b0T, b0U, b0V, aBJ, b0W, b0X int32
	var b0Y, yp, aBK, b0Z, b00, b01, b02, gk, b03, yq, b04, b05, b06, aBL, b07, b08 int32
	var aBM, aBN, aBO, aBP, cy, aBQ, b09, b1a, b1b, aBR, b1c, b1d, b1e, aBS, b1f, b1g int32
	var b1h, aBT, b1i, b1j, b1k, aBU, b1l, b1m, b1n, yr, HH, b1o, b1p, b1q, b1r, ec int32
	var b1s, b1t, HI, aBV, ys, b1u, b1v, b1w, aBW, b1x, b1y, aBX, aBY, aBZ, R, aB0 int32
	var b1z, b1A, b1B, aB1, b1C, b1D, b1E, aB2, b1F, b1G, b1H, aB3, b1I, b1J, b1K, aB4 int32
	var b1L, b1M, b1N, aB5, b1O, b1P, b1Q, aB6, b1R, b1S, b1T, aB7, b1U, b1V, b1W, aB8 int32
	var b1X, b1Y, b1Z, aB9, b10, b11, b12, aCa, b13, b14, b15, aCb, b16, b17, b18, aCc int32
	var b19, b2a, b2b, aCd, b2c, b2d, b2e, aCe, b2f, b2g, b2h, aCf, b2i, b2j, b2k, aCg int32
	var b2l, b2m, b2n, aCh, b2o, b2p, b2q, aCi, b2r, b2s, b2t, aCj, b2u, b2v, b2w, aCk int32
	var b2x, b2y, b2z, aCl, b2A, b2B, b2C, aCm, b2D, b2E, b2F, aCn, b2G, b2H, b2I, aCo int32
	var b2J, b2K, b2L, aCp, b2M, b2N, b2O, aCq, b2P, b2Q, b2R, aCr, b2S, b2T, b2U, aCs int32
	var b2V, b2W, b2X, aCt, b2Y, b2Z, b20, yt, aCu, b21, b22, b23, b24, ba, b25, b26 int32
	var b27, aCv, b28, b29, yu, b3a, aCw, aCx, aCy, aCz, b3b, b3c, b3d, rY, b3e, b3f int32
	var yv, aCA, aCB, aCC, aCD, aCE, aCF, b3g, b3h, b3i, rZ, b3j, b3k, yw, aCG, aCH int32
	var aCI, aCJ, aCK, aCL, b3l, b3m, b3n, yx, b3o, aCM, aCN, aCO, aCP, b3p, b3q, yy int32
	var b3r, b3s, b3t, aCQ, b3u, b3v, aCR, aCS, aCT, aCU, V, aCV, b3w, b3x, b3y, aCW int32
	var b3z, b3A, b3B, aCX, b3C, b3D, b3E, aCY, b3F, b3G, b3H, aCZ, b3I, b3J, b3K, aC0 int32
	var b3L, b3M, b3N, aC1, b3O, b3P, b3Q, aC2, b3R, b3S, b3T, aC3, b3U, b3V, b3W, aC4 int32
	var b3X, b3Y, b3Z, aC5, b30, b31, b32, aC6, b33, b34, b35, aC7, b36, b37, b38, aC8 int32
	var b39, b4a, b4b, aC9, b4c, b4d, b4e, aDa, b4f, b4g, b4h, aDb, b4i, b4j, b4k, aDc int32
	var b4l, b4m, b4n, aDd, b4o, b4p, b4q, aDe, b4r, b4s, b4t, aDf, b4u, b4v, b4w, aDg int32
	var b4x, b4y, b4z, aDh, b4A, b4B, b4C, aDi, b4D, b4E, b4F, aDj, b4G, b4H, b4I, aDk int32
	var b4J, b4K, b4L, aDl, b4M, b4N, b4O, yz, HJ, b4P, b4Q, b4R, b4S, bb, b4T, b4U int32
	var b4V, aDm, b4W, b4X, yA, b4Y, aDn, aDo, aDp, aDq, b4Z, b40, b41, r0, b42, b43 int32
	var yB, HK, aDr, aDs, aDt, aDu, aDv, aDw, b44, b45, b46, r1, b47, b48, yC, aDx int32
	var aDy, aDz, aDA, aDB, aDC, aDD, b49, b5a, yD, b5b, b5c, b5d, aDE, b5e, b5f, aDF int32
	var aDG, aDH, de, b5g, b5h, b5i, b5j, b5, aDI, b5k, b5l, b5m, aDJ, b5n, b5o, b5p int32
	var aDK, b5q, b5r, b5s, aDL, b5t, b5u, b5v, aDM, b5w, b5x, b5y, yE, aDN, b5z, b5A int32
	var b5B, b5C, df, aDO, b5D, b5E, HL, aDP, aDQ, aDR, aDS, aDT, aDU, aDV, b5F, b5G int32
	var b5H, aDW, b5I, b5J, aDX, B6, aDY, aDZ, ed, b5K, b5L, b5M, b5N, cz, aD0, b5O int32
	var b5P, b5Q, aD1, b5R, b5S, b5T, aD2, b5U, b5V, b5W, aD3, b5X, b5Y, b5Z, yF, HM int32
	var b50, b51, b52, b53, dg, b54, b55, HN, aD4, aD5, aD6, aD7, aD8, aD9, aEa, b56 int32
	var b57, b58, aEb, b59, b6a, aEc, aEd, aEe, dh, aEf, b6b, b6c, b6d, aEg, b6e, b6f int32
	var b6g, aEh, b6h, b6i, b6j, yG, aEi, b6k, b6l, b6m, b6n, ee, b6o, b6p, HO, aEj int32
	var yH, b6q, b6r, b6s, aEk, b6t, b6u, aEl, aEm, aEn, aEo, aw, aEp, b6v, b6w, b6x int32
	var aEq, b6y, b6z, b6A, aEr, b6B, b6C, b6D, aEs, b6E, b6F, b6G, aEt, b6H, b6I, b6J int32
	var aEu, b6K, b6L, b6M, aEv, b6N, b6O, b6P, aEw, b6Q, b6R, b6S, aEx, b6T, b6U, b6V int32
	var aEy, b6W, b6X, b6Y, aEz, b6Z, b60, b61, aEA, b62, b63, b64, aEB, b65, b66, b67 int32
	var yI, HP, b68, b69, b7a, b7b, bi, b7c, b7d, b7e, aEC, b7f, b7g, r2, b7h, b7i int32
	var yJ, aED, aEE, aEF, aEG, aEH, aEI, aEJ, b7j, b7k, b7l, r3, b7m, b7n, yK, HQ int32
	var aEK, aEL, aEM, aEN, aEO, aEP, aEQ, b7o, b7p, yL, b7q, b7r, b7s, aER, b7t, b7u int32
	var aES, aET, aEU, Z, aEV, b7v, b7w, b7x, aEW, b7y, b7z, b7A, aEX, b7B, b7C, b7D int32
	var aEY, b7E, b7F, b7G, aEZ, b7H, b7I, b7J, aE0, b7K, b7L, b7M, aE1, b7N, b7O, b7P int32
	var aE2, b7Q, b7R, b7S, aE3, b7T, b7U, b7V, aE4, b7W, b7X, b7Y, aE5, b7Z, b70, b71 int32
	var aE6, b72, b73, b74, aE7, b75, b76, b77, aE8, b78, b79, b8a, aE9, b8b, b8c, b8d int32
	var aFa, b8e, b8f, b8g, aFb, b8h, b8i, b8j, aFc, b8k, b8l, b8m, aFd, b8n, b8o, b8p int32
	var aFe, b8q, b8r, b8s, aFf, b8t, b8u, b8v, aFg, b8w, b8x, b8y, aFh, b8z, b8A, b8B int32
	var aFi, b8C, b8D, b8E, aFj, b8F, b8G, b8H, aFk, b8I, b8J, b8K, yM, HR, b8L, b8M int32
	var b8N, b8O, bj, b8P, b8Q, b8R, aFl, b8S, b8T, yN, b8U, aFm, aFn, aFo, aFp, b8V int32
	var b8W, b8X, r4, b8Y, b8Z, yO, HS, aFq, aFr, aFs, aFt, aFu, aFv, b80, b81, b82 int32
	var r5, b83, b84, yP, aFw, aFx, aFy, aFz, aFA, aFB, aFC, b85, b86, yQ, b87, b88 int32
	var b89, aFD, b9a, b9b, aFE, aFF, aFG, aFH, W, aFI, b9c, b9d, b9e, aFJ, b9f, b9g int32
	var b9h, aFK, b9i, b9j, b9k, aFL, b9l, b9m, b9n, aFM, b9o, b9p, b9q, aFN, b9r, b9s int32
	var b9t, aFO, b9u, b9v, b9w, aFP, b9x, b9y, b9z, aFQ, b9A, b9B, b9C, aFR, b9D, b9E int32
	var b9F, aFS, b9G, b9H, b9I, aFT, b9J, b9K, b9L, aFU, b9M, b9N, b9O, aFV, b9P, b9Q int32
	var b9R, aFW, b9S, b9T, b9U, aFX, b9V, b9W, b9X, aFY, b9Y, b9Z, b90, aFZ, b91, b92 int32
	var b93, aF0, b94, b95, b96, aF1, b97, b98, b99, aF2, caa, cab, cac, aF3, cad, cae int32
	var caf, aF4, cag, cah, cai, aF5, caj, cak, cal, aF6, cam, can, cao, aF7, caq, car int32
	var cas, yR, HT, cat, cau, cav, caw, bk, cax, cay, caz, aF8, caA, caB, yS, caC int32
	var aF9, aGa, aGb, aGc, caD, caE, caF, r6, caG, caH, yT, aGd, aGe, aGf, aGg, aGh int32
	var aGi, caI, caJ, caK, r7, caL, caM, yU, HU, aGj, aGk, aGl, aGm, aGn, aGo, aGp int32
	var caN, caO, yV, caP, caQ, caR, aGq, caS, caT, aGr, aGs, aGt, aa, aGu, caU, caV int32
	var caW, aGv, caX, caY, caZ, aGw, ca0, ca1, ca2, aGx, ca3, ca4, ca5, aGy, ca6, ca7 int32
	var ca8, aGz, ca9, cba, cbb, aGA, cbc, cbd, cbe, aGB, cbf, cbg, cbh, aGC, cbi, cbj int32
	var cbk, aGD, cbl, cbm, cbn, aGE, cbo, cbp, cbq, aGF, cbr, cbs, cbt, aGG, cbu, cbv int32
	var cbw, aGH, cbx, cby, cbz, aGI, cbA, cbB, cbC, aGJ, cbD, cbE, cbF, aGK, cbG, cbH int32
	var cbI, aGL, cbJ, cbK, cbL, aGM, cbM, cbN, cbO, aGN, cbP, cbQ, cbR, aGO, cbS, cbT int32
	var cbU, aGP, cbV, cbW, cbX, aGQ, cbY, cbZ, cb0, aGR, cb1, cb2, cb3, aGS, cb4, cb5 int32
	var cb6, aGT, cb7, cb8, cb9, yW, HV, cca, ccb, ccc, ccd, bl, cce, ccf, ccg, aGU int32
	var cch, cci, yX, ccj, aGV, aGW, aGX, aGY, cck, ccl, ccm, r8, ccn, cco, yY, HW int32
	var aGZ, aG0, aG1, aG2, aG3, aG4, ccp, ccq, ccr, r9, ccs, cct, yZ, aG5, aG6, aG7 int32
	var aG8, aG9, aHa, aHb, ccu, ccv, y0, ccw, ccx, ccy, aHc, ccz, ccA, aHd, aHe, aHf int32
	var aHg, ab, aHh, ccB, ccC, ccD, aHi, ccE, ccF, ccG, aHj, ccH, ccI, ccJ, aHk, ccK int32
	var ccL, ccM, aHl, ccN, ccO, ccP, aHm, ccQ, ccR, ccS, aHn, ccT, ccU, ccV, aHo, ccW int32
	var ccX, ccY, aHp, ccZ, cc0, cc1, aHq, cc2, cc3, cc4, aHr, cc5, cc6, cc7, aHs, cc8 int32
	var cc9, cda, aHt, cdb, cdc, cdd, aHu, cde, cdf, cdg, aHv, cdh, cdi, cdj, aHw, cdk int32
	var cdl, cdm, aHx, cdn, cdo, cdp, aHy, cdq, cdr, cds, aHz, cdt, cdu, cdv, aHA, cdw int32
	var cdx, cdy, aHB, cdz, cdA, cdB, aHC, cdC, cdD, cdE, aHD, cdF, cdG, cdH, aHE, cdI int32
	var cdJ, cdK, aHF, cdL, cdM, cdN, aHG, cdO, cdP, cdQ, y1, HX, cdR, cdS, cdT, cdU int32
	var bm, cdV, cdW, cdX, aHH, cdY, cdZ, y2, cd0, aHI, aHJ, aHK, aHL, cd1, cd2, cd3 int32
	var sa, cd4, cd5, y3, aHM, aHN, aHO, aHP, aHQ, aHR, cd6, cd7, cd8, sb, cd9, cea int32
	var y4, HY, aHS, aHT, aHU, aHV, aHW, aHX, aHY, ceb, cec, y5, ced, cee, cef, aHZ int32
	var ceg, ceh, aH0, aH1, aH2, ac, aH3, cei, cej, cek, aH4, cel, cem, cen, aH5, ceo int32
	var cep, ceq, aH6, cer, ces, cet, aH7, ceu, cev, cew, aH8, cex, cey, cez, aH9, ceA int32
	var ceB, ceC, aIa, ceD, ceE, ceF, aIb, ceG, ceH, ceI, aIc, ceJ, ceK, ceL, aId, ceM int32
	var ceN, ceO, aIe, ceP, ceQ, ceR, aIf, ceS, ceT, ceU, aIg, ceV, ceW, ceX, aIh, ceY int32
	var ceZ, ce0, aIi, ce1, ce2, ce3, aIj, ce4, ce5, ce6, aIk, ce7, ce8, ce9, aIl, cfa int32
	var cfb, cfc, aIm, cfd, cfe, cff, aIn, cfg, cfh, cfi, aIo, cfj, cfk, cfl, aIp, cfm int32
	var cfn, cfo, aIq, cfp, cfq, cfr, aIr, cfs, cft, cfu, aIs, cfv, cfw, cfx, y6, HZ int32
	var cfy, cfz, cfA, cfB, bn, cfC, cfD, cfE, aIt, cfF, cfG, y7, cfH, aIu, aIv, aIw int32
	var aIx, cfI, cfJ, cfK, sc, cfL, cfM, y8, H0, aIy, aIz, aIA, aIB, aIC, aID, cfN int32
	var cfO, cfP, sd, cfQ, cfR, y9, aIE, aIF, aIG, aIH, aII, aIJ, aIK, cfS, cfT, za int32
	var cfU, cfV, cfW, aIL, cfX, cfY, aIM, aIN, aIO, aIP, ad, aIQ, cfZ, cf0, cf1, aIR int32
	var cf2, cf3, cf4, aIS, cf5, cf6, cf7, aIT, cf8, cf9, cga, aIU, cgb, cgc, cgd, aIV int32
	var cge, cgf, cgg, aIW, cgh, cgi, cgj, aIX, cgk, cgl, cgm, aIY, cgn, cgo, cgp, aIZ int32
	var cgq, cgr, cgs, aI0, cgt, cgu, cgv, aI1, cgw, cgx, cgy, aI2, cgz, cgA, cgB, aI3 int32
	var cgC, cgD, cgE, aI4, cgF, cgG, cgH, aI5, cgI, cgJ, cgK, aI6, cgL, cgM, cgN, aI7 int32
	var cgO, cgP, cgQ, aI8, cgR, cgS, cgT, aI9, cgU, cgV, cgW, aJa, cgX, cgY, cgZ, aJb int32
	var cg0, cg1, cg2, aJc, cg3, cg4, cg5, aJd, cg6, cg7, cg8, aJe, cg9, cha, chb, aJf int32
	var chc, chd, che, zb, H1, chf, chg, chh, chi, bo, chj, chk, chl, aJg, chm, chn int32
	var zc, cho, aJh, aJi, aJj, aJk, chp, chq, chr, se, chs, cht, zd, aJl, aJm, aJn int32
	var aJo, aJp, aJq, chu, chv, chw, sf, chx, chy, ze, H2, aJr, aJs, aJt, aJu, aJv int32
	var aJw, aJx, chz, chA, zf, chB, chC, chD, aJy, chE, chF, aJz, aJA, aJB, X, aJC int32
	var chG, chH, chI, aJD, chJ, chK, chL, aJE, chM, chN, chO, aJF, chP, chQ, chR, aJG int32
	var chS, chT, chU, aJH, chV, chW, chX, aJI, chY, chZ, ch0, aJJ, ch1, ch2, ch3, aJK int32
	var ch4, ch5, ch6, aJL, ch7, ch8, ch9, aJM, cia, cib, cic, aJN, cid, cie, cif, aJO int32
	var cig, cih, cii, aJP, cij, cik, cil, aJQ, cim, cin, cio, aJR, cip, ciq, cir, aJS int32
	var cis, cit, ciu, aJT, civ, ciw, cix, aJU, ciy, ciz, ciA, aJV, ciB, ciC, ciD, aJW int32
	var ciE, ciF, ciG, aJX, ciH, ciI, ciJ, aJY, ciK, ciL, ciM, aJZ, ciN, ciO, ciP, aJ0 int32
	var ciQ, ciR, ciS, aJ1, ciT, ciU, ciV, zg, H3, ciW, ciX, ciY, ciZ, bp, ci0, ci1 int32
	var ci2, aJ2, ci3, ci4, zh, ci5, aJ3, aJ4, aJ5, aJ6, ci6, ci7, ci8, sg, ci9, cja int32
	var zi, H4, aJ7, aJ8, aJ9, aKa, aKb, aKc, cjb, cjc, cjd, sh, cje, cjf, zj, aKd int32
	var aKe, aKf, aKg, aKh, aKi, aKj, cjg, cjh, zk, cji, cjj, cjk, aKk, cjl, cjm, aKl int32
	var aKm, aKn, aKo, ae, aKp, cjn, cjo, cjp, aKq, cjq, cjr, cjs, aKr, cjt, cju, cjv int32
	var aKs, cjw, cjx, cjy, aKt, cjz, cjA, cjB, aKu, cjC, cjD, cjE, aKv, cjF, cjG, cjH int32
	var aKw, cjI, cjJ, cjK, aKx, cjL, cjM, cjN, aKy, cjO, cjP, cjQ, aKz, cjR, cjS, cjT int32
	var aKA, cjU, cjV, cjW, aKB, cjX, cjY, cjZ, aKC, cj0, cj1, cj2, aKD, cj3, cj4, cj5 int32
	var aKE, cj6, cj7, cj8, aKF, cj9, cka, ckb, aKG, ckc, ckd, cke, aKH, ckf, ckg, ckh int32
	var aKI, cki, ckj, ckk, aKJ, ckl, ckm, ckn, aKK, cko, ckp, ckq, aKL, ckr, cks, ckt int32
	var aKM, cku, ckv, ckw, aKN, ckx, cky, ckz, aKO, ckA, ckB, ckC, zl, H5, ckD, ckE int32
	var ckF, ckG, bq, ckH, ckI, ckJ, aKP, ckK, ckL, zm, ckM, aKQ, aKR, aKS, aKT, ckN int32
	var ckO, ckP, si, ckQ, ckR, zn, aKU, aKV, aKW, aKX, aKY, aKZ, ckS, ckT, ckU, sj int32
	var ckV, ckW, zo, H6, aK0, aK1, aK2, aK3, aK4, aK5, aK6, ckX, ckY, zp, ckZ, ck0 int32
	var ck1, aK7, ck2, ck3, aK8, aK9, aLa, i3, aLb, ck4, ck5, ck6, zq, ck7, aLc, ck8 int32
	var ck9, cla, gl, clb, zr, clc, cld, cle, aLd, clf, clg, aLe, aLf, aLg, aLh, i4 int32
	var aLi, clh, cli, clj, zs, clk, aLj, cll, clm, cln, gm, clo, zt, clp, clq, clr int32
	var aLk, cls, clt, aLl, aLm, aLn, ef, aLo, clu, clv, clw, aLp, clx, cly, clz, aLq int32
	var clA, clB, clC, zu, H7, clD, clE, clF, clG, gn, clH, zv, clI, clJ, clK, aLr int32
	var clL, clM, aLs, aLt, aLu, aLv, clN, clO, zw, aLw, clP, clQ, sk, aLx, aLy, H8 int32
	var gp, aLz, aLA, clR, clS, clT, aLB, clU, clV, clW, zx, H9, clX, clY, clZ, cl0 int32
	var nq, cl1, zy, aLC, nr, aLD, aLE, aLF, aLG, cl2, cl3, cl4, aLH, cl5, cl6, aLI int32
	var aLJ, aLK, aLL, cl7, cl8, i5, cl9, aLM, aLN, aLO, cma, cmb, cmc, zz, aLP, aLQ int32
	var aLR, aLS, aLT, aLU, aLV, aLW, sl, aLX, aLY, cmd, cme, cmf, aLZ, i6, aL0, aL1 int32
	var aL2, aL3, aL4, aL5, aL6, aL7, B7, aL8, aL9, aMa, B8, aMb, aMc, sm, aMd, aMe int32
	var aMf, sn, aMg, aMh, so, aMi, aMj, aMk, sp, aMl, aMm, sq, aMn, aMo, aMp, aMq int32
	var sr, aMr, aMs, Ia, aMt, aMu, aMv, aMw, Ib, aMx, ss, aMy, aMz, B9, aMA, aMB int32
	var zA, aMC, aMD, aME, aMF, aMG, Ic, Id, Ie, If, Ig, aMH, aMI, aMJ, aMK, i7 int32
	var i8, i9, ja, jb, ns, nt, nu, nv, nw, nx, ny, aML, aMM, S, T, aMN int32
	var Ih, Ii, Ij, Ik, am, an, ao, ap, aq, Il, Im, In, Io, Ip, Iq, di int32
	var dj, dk, dl, dm, dn, do, ag, ah, aMO, aMP, aMQ, aMR, aMS, aM, aN, aO int32
	var aP, aQ, aMT, jc, jd, je, jf, jg, jh, ji, aMU, aMV, aMW, aMX, aMY, aMZ int32
	var aM0, aM1, aM2, aM3, aM4, aM5, aM6, aM7, aM8, aM9, aNa, Ca, Ir, zB, Is, zC int32
	var It, zD, zE, aNb, aNc, zF, Iu, Iv, Iw, Ix, Iy, Iz, IA, Cb, Cc, Cd int32
	var Ce, Cf, Cg, Ch, Ci, Cj, IB, gq, gr, Ck, aNd, aNe, aNf, aNg, aNh, aNi int32
	var aNj, nz, nA, nB, nC, nD, nE, aNk, eg, eh, ei, ej, ek, el, em, en int32
	var aNl, aNm, aNn, aNo, aNp, aNq, aNr, aNs, Cl, zG, Cm, zH, Cn, zI, st, nF int32
	var nG, zJ, nH, nI, nJ, nK, nL, nM, nN, IC, Co, zK, Cp, zL, Cq, zM int32
	var Cr, zN, Cs, eo, zO, zP, cA, cB, cC, cD, cE, cF, jj, jk, jl, jm int32
	var jn, su, sv, sw, sx, sy, sz, sA, sB, sC, gs, gt, ID, sD, sE, aNt int32
	var aNu, IE, IF, IG, IH, aNv, aNw, aNx, aNy, aNz, aNA, aNB, aNC, aND, aNE, aNF int32
	var II, zQ, aNG, sF, sG, sH, aNH, sI, nO, nP, jo, aNI, aNJ, aNK, aNL, aNM int32
	var aNN, nQ, IJ, nR, IK, aNO, aNP, sJ, nS, IL, nT, jp, Ct, Cu, Cv, Cw int32
	var Cx, Cy, aNQ, nU, Cz, CA, CB, CC, CD, CE, CF, aNR, jq, sK, jr, nV int32
	var CG, nW, nX, sL, IM, aNS, aNT, aNU, zR, zS, zT, zU, zV, zW, Y, sM int32
	var gu, gv, CH, sN, sO, sP, sQ, sR, IN, IO, IP, IQ, IR, IS, dp, IT int32
	var IU, CI, CJ, CK, sS, IV, IW, IX, nY, IY, nZ, aNV, IZ, aNW, CL, I0 int32
	var I1, I2, I3, I4, I5, CM, aNX, aNY, aNZ, aN0, aN1, I6, sT, sU, sV, sW int32
	var CN, CO, aN2, aN3, I7, I8, I9, Ja, aN4, aN5, aN6, aN7, aN8, aN9, Jb, Jc int32
	var zX, bT, bU, bV, bW, CP, aOa, aOb, aOc, aOd, aOe, aOf, aOg, aOh, CQ, CR int32
	var CS, CT, CU, CV, CW, CX, CY, aOi, n0, aOj, aOk, CZ, a0, a1, a2, a3 int32
	var a4, a5, aOl, n1, n2, n3, n4, n5, n6, n7, n8, aOm, C0, Jd, C1, C2 int32
	var Je, zY, aOn, aOo, aOp, aOq, aOr, aOs, aOt, Jf, Jg, js, jt, ju, jv, jw int32
	var jx, n9, oa, ob, oc, od, oe, of, aOu, aOv, zZ, z0, z1, z2, aOw, aOx int32
	var aOy, aOz, aOA, aOB, aOC, aOD, aOE, aOF, z3, z4, z5, C3, z6, aOG, aOH, aOI int32
	var aOJ, aOK, aOL, aOM, aON, aOO, aOP, aOQ, aOR, aOS, aOT, aOU, aOV, aOW, aOX, aOY int32
	var aOZ, aO0, aO1, aO2, aO3, jy, aO4, aO5, aO6, aO7, aO8, aO9, aPa, Jh, C4, sX int32
	var aPb, aPc, aPd, aPe, aPf, aPg, aPh, Ji, Jj, Jk, Jl, Jm, Jn, Jo, Jp, z7 int32
	var jz, z8, jA, z9, jB, Aa, jC, Ab, C5, sY, Jq, Jr, Js, Jt, Ju, Jv int32
	var Jw, Ac, jD, aPi, aPj, sZ, Jx, C6, C7, C8, Jy, Jz, C9, JA, JB, JC int32
	var JD, JE, JF, JG, JH, aPk, aPl, aPm, aPn, aPo, aPp, aPq, aPr, aPs, aPt, aPu int32
	var aPv, aPw, aPx, Da, Db, Dc, Dd, De, Df, Dg, Dh, Di, jE, aPy, aPz, s0 int32
	var Ad, Ae, Af, Ag, Ah, Ai, Aj, Ak, a6, jF, Dj, s1, s2, s3, Dk, Dl int32
	var Dm, Dn, Do, Dp, Dq, Dr, aPA, og, jG, jH, jI, jJ, JI, oh, JJ, JK int32
	var aPB, aPC, aPD, oi, aPE, aPF, Al, aPG, aPH, aPI, s4, aPJ, aPK, aPL, Ds, aPM int32
	var aPN, aPO, aPP, aPQ, aPR, aPS, aPT, aPU, aPV, aPW, aPX, aPY, aPZ, aP0, aP1, aP2 int32
	var oj, jK, jL, aP3, Am, jM, jN, s5, Dt, ok, jO, jP, jQ, jR, jS, jT int32
	var jU, jV, jW, jX, ep, L, N, O, s6, aP4, aP5, aP6, An, Ao, JL, s7 int32
	var s8, aP7, aP8, s9, aP9, JM, aQa, ol, aE, aF, eq, er, es, Du, Ap, Aq int32
	var Ar, bE, bF, bG, bH, bI, bJ, bK, bL, ai, aj, JN, aR, aS, As, At int32
	var Au, Av, JO, Dv, Dw, Dx, Dy, Dz, DA, DB, DC, DD, DE, DF, DG, DH int32
	var DI, DJ, DK, DL, DM, DN, DO, DP, DQ, DR, DS, aQb, ar, as, JP, JQ int32
	var JR, JS, JT, bX, bY, bZ, bM, bN, aQc, aQd, aQe, aQf, aQg, aQh, aQi, aQj int32
	var aQk, aQl, aQm, aQn, aQo, aQp, aQq, aQr, aQs, aQt, aQu, Aw, Ax, Ay, Az, AA int32
	var AB, AC, AD, AE, aQv, r, s, t, u, v, q, w, x, y, z, A int32
	var aQw, aQx, b0, gw, gx, JU, at, aQy, aQz, br, aQA, gy, aQB, DT, aQC, aQD int32
	var aQE, cmg, cmh, cmi, JV, aQF, aQG, aQH, DU, ax, ay, AF, cG, et, eu, om int32
	var on, oo, JW, JX, JY, JZ, aQI, aQJ, aQK, aQL, aQM, aQN, aQO, aQP, aQQ, aQR int32
	var aQS, ta, tb, tc, td, te, tf, tg, th, aQT, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, aQU, e, d, o, p, f, g, h, i, j, k, l int32
	var n, aQV, aQW, aQX, aQY, aQZ, aQ0, aQ1, aQ2, aQ3, aQ4, aQ5, aQ6, aQ7, aQ8, aQ9 int32
	var aRa, aRb, aRc, cmj, aRd, cmk, cml, J0, aRe, DV, cmm, aRf, aRg, cmn, cmo, cmp int32
	var cmq, gz, cmr, cms, aRh, J1, J2 int32
	var cmt, cmu, cmv, cmw, cmx, cmy, cmz, cmA, cmB, cmC, cmD, cmE, cmF, cmG int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aRr, a1v, a1I, a1Q, a14, a2i, a2L, a2Y, a3k, a3s, a3G, a3X, a4e, a4r, a4H, a40
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a49, a5q, a5E, a60, a7k, a7B, a8B, a87, a9T, a99, baa, bai, ba7, bbr, bbK, bbY
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bcf, bcw, bcN, bc1, bdf, bdt, bdH, bd1, bgg, bic, blZ, bmx, bmN, bmO, bna, bni
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = boB, bpk, bpx, bqM, brf, brv, brL, brU, bwj, bwR, bw4, bzL, bz4, bAk, bAD, bAM
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bA8, bBm, bBG, bCe, bCt, bCI, bCX, bDc, bDr, bDG, bDY, bD7, bED, bE9, bGT, bG9
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bHm, bHC, bHS, bH8, bIo, bIK, bI6, bJj, bJC, bJK, bJ9, bKn, bKB, bKP, bK3, bLh
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bLy, bLM, bL0, bMh, bMG, bMH, bMX, bNa, bNq, bNG, bNZ, bOf, bOv, bOL, bO7, bPf
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bPt, bPH, bQc, bQs, bQL, bQ4, bRq, bRJ, bRR, bSl, bSN, bS3, bTm, bTF, bT1, bUk
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bUR, bUZ, bWi, bWj, bWQ, bW8, bXl, bXB, bXV, bYo, bYp, bYM, bYN, bZj, bZF, bZ1
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b0h, b0u, b0K, b03, b1s, b25, b4T, b5D, b54, b6o, b7c, b8P, cax, cce, cdV, cfC
	_, _, _, _, _, _, _, _ = chj, ci0, ckH, clb, clo, clH, cl1, cl9
	aRi = m.G0
	b = aRi - 256
	m.G0 = b
	aRj = m.G1
	J3 = *(*int32)(unsafe.Add(a, uint32(aRj)+uint32(_consts[0])))
	if J3 == 0 {
		goto rl
	}
	if J3 != l0 {
		goto rm
	}
	J1 = 0
	J2 = b
fl:
	m.G0 = J2 + 256
	return J1
rl:
	J4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < J4 {
		goto rn
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = J4 + 1
rn:
	J5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(J5)+uint32(_consts[0]))) = l0
	AG = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J5)+uint32(_consts[1]))) = AG
	gA = 1
	if AG == 0 {
		cG = gA
		goto Q
	}
	J6 = *(*int32)(unsafe.Add(a, uint32(AG)))
	if 1073741823 < J6 {
		goto ro
	}
	*(*int32)(unsafe.Add(a, uint32(AG))) = J6 + 1
ro:
	J7 = m.G1
	J8 = m.Env.PyImport_AddModuleRef(m, J7+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J7)+uint32(_consts[2]))) = J8
	if J8 == 0 {
		cG = gA
		goto Q
	}
	J9 = m.G1
	Ka = m.Env.PyImport_AddModuleRef(m, J9+68172)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J9)+uint32(_consts[3]))) = Ka
	if Ka == 0 {
		cG = gA
		goto Q
	}
	Kb = 0
	DW = m.G1
	aRn = *(*int32)(unsafe.Add(a, uint32(DW)+uint32(_consts[0])))
	aRo = *(*int32)(unsafe.Add(a, uint32(DW)+uint32(_consts[2])))
	aRp = m.Env.PyObject_SetAttrString(m, aRn, DW+87779, aRo)
	a = m.M
	if aRp < Kb {
		et = gA
		eu = Kb
		goto Z
	}
	aRq = m.G7
	DX = *(*int32)(unsafe.Add(a, uint32(aRq)))
	if DX&-65536 == 51314688 {
		goto fm
	}
	Kc = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(DX) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(DX)>>(uint(Kc)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	DY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = DY + 57622
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = DY + 57446
	Kd = b + 48
	aRr = m.Env.PyOS_snprintf(m, Kd, int32(200), DY+78798, b+Kc)
	a = m.M
	DZ = 0
	aRs = m.Env.PyErr_WarnEx(m, DZ, Kd, int32(1))
	a = m.M
	if DZ <= aRs {
		goto fm
	}
	et = 1
	eu = DZ
Z:
	om = et
	on = eu
	oo = 0
aB:
	JW = 0
	JX = om
	JY = on
	JZ = oo
fn:
	aQI = JW
	aQJ = JX
	aQK = JY
	aQL = 0
	aQM = JZ
rp:
	aQN = aQI
	aQO = aQJ
	aQP = aQK
	aQQ = aQL
	aQR = aQM
	aQS = 0
rq:
	ta = aQN
	tb = b
	tc = aQO
	td = aQP
	te = aQQ
	tf = 0
	tg = aQR
	th = aQS
aP:
	aQT = 0
	ce = ta
	cf = tb
	cg = tc
	ch = td
	ci = aQT
	cj = te
	ck = tf
	cl = tg
	cm = th
	cn = aQT
R:
	aQU = 0
	e = ce
	d = cf
	o = cg
	p = ch
	f = ci
	g = cj
	h = ck
	i = cl
	j = cm
	k = aQU
	l = aQU
	n = cn
a:
	if k == 0 {
		goto bY
	}
	aQV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aQV {
		goto bY
	}
	aQW = aQV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aQW
	if aQW != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bY:
	if l == 0 {
		goto bZ
	}
	aQX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aQX {
		goto bZ
	}
	aQY = aQX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aQY
	if aQY != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bZ:
	if n == 0 {
		goto b0
	}
	aQZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aQZ {
		goto b0
	}
	aQ0 = aQZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ0
	if aQ0 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
b0:
	if f == 0 {
		goto b1
	}
	aQ1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ1 {
		goto b1
	}
	aQ2 = aQ1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ2
	if aQ2 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
b1:
	if h == 0 {
		goto b2
	}
	aQ3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ3 {
		goto b2
	}
	aQ4 = aQ3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ4
	if aQ4 != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
b2:
	if j == 0 {
		goto b3
	}
	aQ5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ5 {
		goto b3
	}
	aQ6 = aQ5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ6
	if aQ6 != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
b3:
	if g == 0 {
		goto b4
	}
	aQ7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ7 {
		goto b4
	}
	aQ8 = aQ7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ8
	if aQ8 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
b4:
	if e == 0 {
		goto b5
	}
	aQ9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ9 {
		goto b5
	}
	aRa = aQ9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aRa
	if aRa != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b5:
	if i == 0 {
		goto b6
	}
	aRb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aRb {
		goto b6
	}
	aRc = aRb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aRc
	if aRc != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
b6:
	cmj = m.G1
	aRd = *(*int32)(unsafe.Add(a, uint32(cmj)+uint32(_consts[0])))
	if aRd == 0 {
		goto rr
	}
	cmk = m.G1
	cml = *(*int32)(unsafe.Add(a, uint32(cmk)+uint32(_consts[1])))
	if p^1|base.B2i32(cml == 0) != 0 {
		DV = aRd
		goto rs
	}
	J0 = m.G1
	Fn6231(m, J0+57617, o, J0+2714)
	a = m.M
	aRe = *(*int32)(unsafe.Add(a, uint32(J0)+uint32(_consts[0])))
	if aRe == 0 {
		gz = d
		goto ai
	}
	DV = aRe
rs:
	cmm = m.G1
	*(*int32)(unsafe.Add(a, uint32(cmm)+uint32(_consts[0]))) = 0
	aRf = *(*int32)(unsafe.Add(a, uint32(DV)))
	if 1073741823 < aRf {
		gz = d
		goto ai
	}
	aRg = aRf + -1
	*(*int32)(unsafe.Add(a, uint32(DV))) = aRg
	if aRg != 0 {
		gz = d
		goto ai
	}
	m.Env.X_Py_Dealloc(m, DV)
	a = m.M
	gz = d
ai:
	cmr = m.G1
	cms = *(*int32)(unsafe.Add(a, uint32(cmr)+uint32(_consts[0])))
	if cms != 0 {
		goto rt
	}
	aRh = -1
ru:
	J1 = aRh
	J2 = gz
	goto fl
rm:
	aRk = m.G1
	aRl = m.G6
	aRm = *(*int32)(unsafe.Add(a, uint32(aRl)))
	m.Env.PyErr_SetString(m, aRm, aRk+104213)
	a = m.M
	J1 = -1
	J2 = b
	goto fl
Q:
	et = cG
	eu = 0
	goto Z
fm:
	D0 = 0
	aRt = m.G1
	Ke = m.Env.PyTuple_New(m, D0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aRt)+uint32(_consts[4]))) = Ke
	if Ke == D0 {
		et = gA
		eu = D0
		goto Z
	}
	D1 = 0
	Kf = m.G1
	Kg = m.Env.PyBytes_FromStringAndSize(m, Kf+106588, D1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Kf)+uint32(_consts[5]))) = Kg
	if Kg == D1 {
		et = gA
		eu = D1
		goto Z
	}
	D2 = 0
	Kh = m.G1
	Ki = m.Env.PyUnicode_FromStringAndSize(m, Kh+106588, D2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Kh)+uint32(_consts[6]))) = Ki
	if Ki == D2 {
		et = gA
		eu = D2
		goto Z
	}
	D3 = 0
	b6 = m.Env.PyBytes_FromStringAndSize(m, D3, int32(53204))
	a = m.M
	if b6 == D3 {
		et = gA
		eu = D3
		goto Z
	}
	ti = b6 + 16
	Kj = 0
	Kk = Kj
	D4 = Kj
rv:
	aRu = m.G1
	aRv = int32(*(*uint8)(unsafe.Add(a, uint32(aRu+383744+D4))))
	op = Kk
	AH = aRv | 65280
	jY = D4 + 1
rw:
	if AH&1 == 0 {
		goto rx
	}
	aRw = m.G1
	aRx = int32(*(*uint8)(unsafe.Add(a, uint32(aRw+383744+jY))))
	*(*uint8)(unsafe.Add(a, uint32(ti+op))) = uint8(aRx)
	Kl = 1
	AJ = op + Kl
	AK = jY + Kl
ry:
	if 53204 <= uint32(AJ) {
		goto rz
	}
	if AH&512 == 0 {
		Kk = AJ
		D4 = AK
		goto rv
	}
	op = AJ
	AH = int32(uint32(AH) >> 1)
	jY = AK
	goto rw
rz:
	if AK != 23383 {
		goto rA
	}
	D9 = 0
	Ea = D9
	AL = D9
	Eb = D9
rB:
	aRB = m.G1
	aRC = int32(*(*uint16)(unsafe.Add(a, uint32(aRB+378688+AL))))
	Kp = aRC & 2047
	Kq = 0
	AM = m.Env.PyUnicode_DecodeUTF8(m, ti+Ea, Kp, Kq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = AM
	if AM == Kq {
		AN = AM
		goto fo
	}
	if uint32(Eb) < 214 {
		AN = AM
		goto fo
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	aRD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	AN = aRD
fo:
	if AN != 0 {
		goto rC
	}
	Kr = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < Kr {
		goto fp
	}
	Ks = Kr + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = Ks
	if Ks != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
fp:
	et = 1
	eu = 0
	goto Z
rx:
	Km = jY + 2
	aRy = m.G1
	Kn = aRy + 383744 + jY
	Ko = int32(*(*int8)(unsafe.Add(a, uint32(Kn))))
	D5 = Ko & 255
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(Kn+1))))
	if Ko <= -1 {
		goto rD
	}
	D6 = Km
	AI = tj
	D7 = D5
fq:
	D8 = AI + 3
	if D8 == 0 {
		goto rE
	}
	base.MemoryCopy(m, ti+op, ti+(op-(D7+AI))+-3, D8)
rE:
	AJ = D8 + op
	AK = D6
	goto ry
rD:
	if !(base.I32_extend8_s(tj) < 0) {
		D6 = Km
		AI = tj & 31
		D7 = tj<<2&384 + D5
		goto fq
	}
	aRz = m.G1
	aRA = int32(*(*uint8)(unsafe.Add(a, uint32(aRz+383744+jY+2))))
	D6 = jY + 3
	AI = aRA
	D7 = tj<<7&16256 + D5
	goto fq
x:
	AF = 0
	ta = AF
	tb = b
	tc = ax
	td = ay
	te = AF
	tf = AF
	tg = AF
	th = AF
	goto aP
bi:
	ax = DU
	ay = 0
	goto x
fr:
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	et = aQH
	eu = 0
	goto Z
rA:
	cmg = m.G1
	cmh = m.G6
	cmi = *(*int32)(unsafe.Add(a, uint32(cmh)))
	m.Env.PyErr_SetString(m, cmi, cmg+77302)
	a = m.M
	JV = 1
	aQF = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < aQF {
		DU = JV
		goto bi
	}
	aQG = aQF + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = aQG
	if aQG != 0 {
		DU = JV
		goto bi
	}
	aQH = JV
	goto fr
rF:
	Ec = Kt
	AO = -588
rG:
	Kv = m.G1
	aRF = int32(*(*uint16)(unsafe.Add(a, uint32(Kv+383152+AO+588))))
	Kw = aRF & 2047
	Kx = m.Env.PyBytes_FromStringAndSize(m, ti+Ec, Kw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Kv+956260+AO)+uint32(_consts[7]))) = Kx
	if Kx != 0 {
		goto rH
	}
	Ed = 1
	Ky = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < Ky {
		DU = Ed
		goto bi
	}
	Kz = Ky + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = Kz
	if Kz != 0 {
		DU = Ed
		goto bi
	}
	aQH = Ed
	goto fr
rC:
	aRE = m.G1
	*(*int32)(unsafe.Add(a, uint32(aRE+956260+AL+1592))) = AN
	Kt = Ea + Kp
	Ku = Eb + 1
	if Ku != 1116 {
		Ea = Kt
		AL = AL + 4
		Eb = Ku
		goto rB
	}
	goto rF
rI:
	KB = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < KB {
		goto fs
	}
	KC = KB + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = KC
	if KC != 0 {
		goto fs
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
fs:
	Ee = 1592
rJ:
	Ef = 1
	aRG = m.G1
	aRH = *(*int32)(unsafe.Add(a, uint32(aRG+956260+Ee)))
	aRI = m.Env.PyObject_Hash(m, aRH)
	a = m.M
	if aRI == -1 {
		cG = Ef
		goto Q
	}
	KD = Ee + 4
	if KD != 6644 {
		Ee = KD
		goto rJ
	}
	Eg = 0
	aRJ = m.G1
	KE = m.Env.PyLong_FromLong(m, Eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aRJ)+uint32(_consts[8]))) = KE
	if KE == Eg {
		et = Ef
		eu = Eg
		goto Z
	}
	aRK = m.G1
	KF = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aRK)+uint32(_consts[9]))) = KF
	if KF == 0 {
		cG = Ef
		goto Q
	}
	ev = 1
	aRL = m.G1
	KG = m.Env.PyLong_FromLong(m, ev)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aRL)+uint32(_consts[10]))) = KG
	if KG == 0 {
		cG = ev
		goto Q
	}
	aRM = m.G1
	KH = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aRM)+uint32(_consts[11]))) = KH
	if KH == 0 {
		cG = ev
		goto Q
	}
	aRN = m.G1
	KI = m.Env.PyLong_FromLong(m, int32(200))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aRN)+uint32(_consts[12]))) = KI
	if KI == 0 {
		cG = ev
		goto Q
	}
	aRO = m.G1
	KJ = m.Env.PyLong_FromLong(m, int32(205))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aRO)+uint32(_consts[13]))) = KJ
	if KJ == 0 {
		cG = ev
		goto Q
	}
	aRP = m.G1
	KK = m.Env.PyLong_FromLong(m, int32(400))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aRP)+uint32(_consts[14]))) = KK
	if KK == 0 {
		cG = ev
		goto Q
	}
	aRQ = m.G1
	KL = m.Env.PyLong_FromLong(m, int32(401))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aRQ)+uint32(_consts[15]))) = KL
	if KL == 0 {
		cG = ev
		goto Q
	}
	aRR = m.G1
	KM = m.Env.PyLong_FromLong(m, int32(404))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aRR)+uint32(_consts[16]))) = KM
	if KM == 0 {
		cG = ev
		goto Q
	}
	aRS = m.G1
	KN = m.Env.PyLong_FromLong(m, int32(405))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aRS)+uint32(_consts[17]))) = KN
	KO = 0
	if KN != 0 {
		goto rK
	}
	om = ev
	on = 0
	oo = KO
	goto aB
rH:
	KA = AO + 4
	if KA != 0 {
		Ec = Ec + Kw
		AO = KA
		goto rG
	}
	goto rI
rK:
	aRT = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = aRT
	KP = 1
	tk = m.Env.PyTuple_Pack(m, KP, b)
	a = m.M
	if tk == 0 {
		goto rL
	}
	KQ = m.G1
	KR = Fn6138(m, 0, KQ+799456, tk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(KQ)+uint32(_consts[18]))) = KR
	KS = *(*int32)(unsafe.Add(a, uint32(tk)))
	if 1073741823 < KS {
		Eh = KR
		goto rM
	}
	KT = KS + -1
	*(*int32)(unsafe.Add(a, uint32(tk))) = KT
	if KT != 0 {
		goto rN
	}
	m.Env.X_Py_Dealloc(m, tk)
	a = m.M
rN:
	aRU = m.G1
	aRV = *(*int32)(unsafe.Add(a, uint32(aRU)+uint32(_consts[18])))
	Eh = aRV
rM:
	if Eh != 0 {
		KU = Eh
		goto rO
	}
rL:
	aRW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aRW != 0 {
		aQD = KP
		aQE = KO
		goto ft
	}
	aRX = m.G1
	aRY = *(*int32)(unsafe.Add(a, uint32(aRX)+uint32(_consts[18])))
	KU = aRY
rO:
	Ei = 0
	KV = m.G1
	KW = Fn6138(m, KU, KV+799544, Ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(KV)+uint32(_consts[19]))) = KW
	if KW == Ei {
		goto rP
	}
	KX = m.G1
	KY = 0
	KZ = Fn6138(m, KY, KX+799564, KY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(KX)+uint32(_consts[20]))) = KZ
	if KZ != 0 {
		goto rQ
	}
rP:
	aRZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aRZ != 0 {
		DT = Ei
		goto bj
	}
rQ:
	AP = 0
	aR0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR0 != 0 {
		DT = AP
		goto bj
	}
	aR1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR1 != 0 {
		DT = AP
		goto bj
	}
	aR2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR2 != 0 {
		DT = AP
		goto bj
	}
	K0 = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if K0 == 0 {
		goto bk
	}
	aR3 = m.G1
	tl = m.Env.PyUnicode_FromStringAndSize(m, aR3+94580, int32(9))
	a = m.M
	if tl == 0 {
		goto bk
	}
	tm = m.Env.PyObject_GetItem(m, K0, tl)
	a = m.M
	K1 = *(*int32)(unsafe.Add(a, uint32(tl)))
	if 1073741823 < K1 {
		goto fu
	}
	K2 = K1 + -1
	*(*int32)(unsafe.Add(a, uint32(tl))) = K2
	if K2 != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, tl)
	a = m.M
fu:
	if tm == 0 {
		goto bk
	}
	K3 = m.Env.PyObject_IsTrue(m, tm)
	a = m.M
	K4 = *(*int32)(unsafe.Add(a, uint32(tm)))
	if 1073741823 < K4 {
		goto fv
	}
	K5 = K4 + -1
	*(*int32)(unsafe.Add(a, uint32(tm))) = K5
	if K5 != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, tm)
	a = m.M
fv:
	if K3 == -1 {
		goto bk
	}
	aR4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(aR4)+uint32(_consts[21]))) = K3
rR:
	Ej = m.G1
	K7 = 0
	aR7 = *(*int32)(unsafe.Add(a, uint32(Ej)+uint32(_consts[18])))
	K8 = Fn6138(m, aR7, Ej+800128, K7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Ej)+uint32(_consts[22]))) = K8
	if K8 != 0 {
		goto rS
	}
	aR8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR8 != 0 {
		gy = K7
		goto aa
	}
rS:
	Ek = m.G1
	aR9 = *(*int32)(unsafe.Add(a, uint32(Ek)+uint32(_consts[18])))
	K9 = 0
	La = Fn6138(m, aR9, Ek+800532, K9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Ek)+uint32(_consts[23]))) = La
	if La == K9 {
		goto b7
	}
	Lb = m.G1
	El = 0
	Lc = Fn6138(m, El, Lb+800552, El)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Lb)+uint32(_consts[24]))) = Lc
	if Lc == El {
		goto b7
	}
	Ld = m.G1
	Em = 0
	Le = Fn6138(m, Em, Ld+800572, Em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Ld)+uint32(_consts[25]))) = Le
	if Le == Em {
		goto b7
	}
	Lf = m.G1
	Lg = 0
	Lh = Fn6138(m, Lg, Lf+800592, Lg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Lf)+uint32(_consts[26]))) = Lh
	if Lh != 0 {
		goto rT
	}
b7:
	aSa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aSa != 0 {
		goto fw
	}
rT:
	aSb = m.G1
	aSc = *(*int32)(unsafe.Add(a, uint32(aSb)+uint32(_consts[27])))
	if aSc == 0 {
		goto rU
	}
	Li = 0
	En = m.G1
	aSd = *(*int32)(unsafe.Add(a, uint32(En)+uint32(_consts[0])))
	aSe = *(*int32)(unsafe.Add(a, uint32(En)+uint32(_consts[28])))
	aSf = *(*int32)(unsafe.Add(a, uint32(En)+uint32(_consts[29])))
	aSg = m.Env.PyObject_SetAttr(m, aSd, aSe, aSf)
	a = m.M
	if aSg < Li {
		gy = Li
		goto aa
	}
rU:
	Eo = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if Eo == 0 {
		goto fw
	}
	aSh = m.G1
	aSi = m.Env.PyDict_GetItemString(m, Eo, aSh+57622)
	a = m.M
	if aSi != 0 {
		goto rV
	}
	Lj = 0
	Lk = m.G1
	aSj = *(*int32)(unsafe.Add(a, uint32(Lk)+uint32(_consts[0])))
	aSk = m.Env.PyDict_SetItemString(m, Eo, Lk+57622, aSj)
	a = m.M
	if aSk < Lj {
		gy = Lj
		goto aa
	}
rV:
	Ll = 0
	aSl = Fn6139(m)
	a = m.M
	if aSl < Ll {
		gy = Ll
		goto aa
	}
	Lm = 0
	aSm = Fn6140(m)
	a = m.M
	if aSm < Lm {
		gy = Lm
		goto aa
	}
	Ln = 0
	aSn = Fn6141(m)
	a = m.M
	if aSn < Ln {
		gy = Ln
		goto aa
	}
	Lo = 0
	aSo = Fn6142(m)
	a = m.M
	if aSo < Lo {
		gy = Lo
		goto aa
	}
	Lp = 0
	aSp = Fn6143(m)
	a = m.M
	if aSp < Lp {
		gy = Lp
		goto aa
	}
	Lq = 0
	aSq = Fn6144(m)
	a = m.M
	if aSq < Lq {
		br = Lq
		goto F
	}
	Lr = 0
	aSr = Fn6145(m)
	a = m.M
	if aSr < Lr {
		br = Lr
		goto F
	}
	Ls = 0
	aSs = Fn6146(m)
	a = m.M
	if aSs < Ls {
		br = Ls
		goto F
	}
	Lt = 0
	aSt = Fn6147(m)
	a = m.M
	if aSt < Lt {
		br = Lt
		goto F
	}
	Lu = 0
	aSu = Fn6148(m)
	a = m.M
	if aSu < Lu {
		br = Lu
		goto F
	}
	Lv = 0
	aSv = Fn6149(m)
	a = m.M
	if aSv < Lv {
		br = Lv
		goto F
	}
	Lw = 0
	aSw = Fn6150(m)
	a = m.M
	if aSw < Lw {
		br = Lw
		goto F
	}
	Lx = 0
	aSx = Fn6151(m)
	a = m.M
	if aSx < Lx {
		br = Lx
		goto F
	}
	Ly = 0
	aSy = Fn6152(m)
	a = m.M
	if aSy < Ly {
		br = Ly
		goto F
	}
	Lz = 0
	aSz = Fn6153(m)
	a = m.M
	if aSz < Lz {
		br = Lz
		goto F
	}
	LA = 0
	aSA = Fn6154(m)
	a = m.M
	if aSA < LA {
		br = LA
		goto F
	}
	LB = 0
	aSB = Fn6155(m)
	a = m.M
	if aSB < LB {
		br = LB
		goto F
	}
	LC = 0
	aSC = Fn6156(m)
	a = m.M
	if aSC < LC {
		br = LC
		goto F
	}
	LD = 0
	aSD = Fn6157(m)
	a = m.M
	if aSD < LD {
		br = LD
		goto F
	}
	LE = 0
	aSE = Fn6158(m)
	a = m.M
	if aSE < LE {
		br = LE
		goto F
	}
	LF = 0
	aSF = Fn6159(m)
	a = m.M
	if aSF < LF {
		br = LF
		goto F
	}
	LG = 0
	aSG = Fn6160(m)
	a = m.M
	if aSG < LG {
		br = LG
		goto F
	}
	LH = 0
	aSH = Fn6161(m)
	a = m.M
	if aSH < LH {
		at = LH
		goto o
	}
	LI = 0
	aSI = Fn6162(m)
	a = m.M
	if aSI < LI {
		at = LI
		goto o
	}
	LJ = 0
	aSJ = Fn6163(m)
	a = m.M
	if aSJ < LJ {
		at = LJ
		goto o
	}
	LK = 0
	aSK = Fn6164(m)
	a = m.M
	if aSK < LK {
		at = LK
		goto o
	}
	LL = 0
	aSL = Fn6165(m)
	a = m.M
	if aSL < LL {
		at = LL
		goto o
	}
	LM = 0
	aSM = Fn6166(m)
	a = m.M
	if aSM < LM {
		at = LM
		goto o
	}
	LN = 0
	aSN = Fn6167(m)
	a = m.M
	if aSN < LN {
		at = LN
		goto o
	}
	LO = 0
	aSO = Fn6168(m)
	a = m.M
	if aSO < LO {
		at = LO
		goto o
	}
	LP = 0
	aSP = Fn6169(m)
	a = m.M
	if aSP < LP {
		at = LP
		goto o
	}
	LQ = 0
	aSQ = Fn6170(m)
	a = m.M
	if aSQ < LQ {
		at = LQ
		goto o
	}
	LR = 0
	aSR = Fn6171(m)
	a = m.M
	if aSR < LR {
		at = LR
		goto o
	}
	LS = 0
	aSS = Fn6172(m)
	a = m.M
	if aSS < LS {
		at = LS
		goto o
	}
	LT = 0
	aST = Fn6173(m)
	a = m.M
	if aST < LT {
		at = LT
		goto o
	}
	LU = 0
	aSU = Fn6174(m)
	a = m.M
	if aSU < LU {
		at = LU
		goto o
	}
	LV = 0
	aSV = Fn6175(m)
	a = m.M
	if aSV < LV {
		at = LV
		goto o
	}
	LW = 0
	aSW = Fn6176(m)
	a = m.M
	if aSW < LW {
		at = LW
		goto o
	}
	LX = 0
	aSX = Fn6177(m)
	a = m.M
	if aSX < LX {
		at = LX
		goto o
	}
	LY = 0
	aSY = Fn6178(m)
	a = m.M
	if aSY < LY {
		at = LY
		goto o
	}
	LZ = 0
	aSZ = Fn6179(m)
	a = m.M
	if aSZ < LZ {
		at = LZ
		goto o
	}
	L0 = 0
	aS0 = Fn6180(m)
	a = m.M
	if aS0 < L0 {
		at = L0
		goto o
	}
	L3 = 0
	aS1 = Fn6181(m)
	a = m.M
	if aS1 < L3 {
		at = L3
		goto o
	}
	L5 = 0
	aS2 = Fn6182(m)
	a = m.M
	if aS2 < L5 {
		at = L5
		goto o
	}
	L7 = 0
	aS3 = Fn6183(m)
	a = m.M
	if aS3 < L7 {
		at = L7
		goto o
	}
	Ma = 0
	aS4 = Fn6184(m)
	a = m.M
	if aS4 < Ma {
		at = Ma
		goto o
	}
	Mb = 0
	aS5 = Fn6185(m)
	a = m.M
	if aS5 < Mb {
		at = Mb
		goto o
	}
	Mc = 0
	aS6 = Fn6186(m)
	a = m.M
	if aS6 < Mc {
		at = Mc
		goto o
	}
	Md = 0
	aS7 = Fn6187(m)
	a = m.M
	if aS7 < Md {
		at = Md
		goto o
	}
	Me = 0
	aS8 = Fn6188(m)
	a = m.M
	if aS8 < Me {
		b0 = Me
		goto I
	}
	Mf = 0
	aS9 = Fn6189(m)
	a = m.M
	if aS9 < Mf {
		b0 = Mf
		goto I
	}
	Mg = 0
	aTa = Fn6190(m)
	a = m.M
	if aTa < Mg {
		b0 = Mg
		goto I
	}
	Mh = 0
	aTb = Fn6191(m)
	a = m.M
	if aTb < Mh {
		b0 = Mh
		goto I
	}
	Mi = 0
	aTc = Fn6192(m)
	a = m.M
	if aTc < Mi {
		b0 = Mi
		goto I
	}
	Mj = 0
	aTd = Fn6193(m)
	a = m.M
	if aTd < Mj {
		b0 = Mj
		goto I
	}
	Mk = 0
	aTe = Fn6194(m)
	a = m.M
	if aTe < Mk {
		b0 = Mk
		goto I
	}
	Ml = 0
	aTf = Fn6195(m)
	a = m.M
	if aTf < Ml {
		b0 = Ml
		goto I
	}
	Mm = 0
	aTg = Fn6196(m)
	a = m.M
	if aTg < Mm {
		b0 = Mm
		goto I
	}
	Mn = 0
	aTh = Fn6197(m)
	a = m.M
	if aTh < Mn {
		b0 = Mn
		goto I
	}
	Mo = 0
	aTi = Fn6198(m)
	a = m.M
	if aTi < Mo {
		b0 = Mo
		goto I
	}
	Mp = 0
	aTj = Fn6199(m)
	a = m.M
	if aTj < Mp {
		b0 = Mp
		goto I
	}
	Mq = 0
	aTk = Fn6200(m)
	a = m.M
	if aTk < Mq {
		b0 = Mq
		goto I
	}
	Mr = 0
	aTl = Fn6201(m)
	a = m.M
	if aTl < Mr {
		b0 = Mr
		goto I
	}
	AQ = 0
	aTm = m.G1
	aTn = *(*int32)(unsafe.Add(a, uint32(aTm)+uint32(_consts[30])))
	oq = Fn6202(m, aTn, AQ, AQ)
	a = m.M
	if oq == AQ {
		b0 = AQ
		goto I
	}
	Ms = m.G1
	aTo = *(*int32)(unsafe.Add(a, uint32(Ms)+uint32(_consts[1])))
	aTp = *(*int32)(unsafe.Add(a, uint32(Ms)+uint32(_consts[30])))
	aTq = m.Env.PyDict_SetItem(m, aTo, aTp, oq)
	a = m.M
	if 0 <= aTq {
		goto rW
	}
	bM = 1
	bN = oq
J:
	aQc = 0
	aQd = bM
	aQe = aQc
	aQf = bN
	aQg = aQc
rX:
	aQh = aQd
	aQi = aQe
	aQj = aQf
	aQk = aQg
	aQl = 0
rY:
	aQm = 0
	aQn = aQh
	aQo = aQi
	aQp = aQm
	aQq = aQj
	aQr = aQk
	aQs = aQl
	aQt = aQm
rZ:
	aQu = 0
	Aw = aQn
	Ax = aQu
	Ay = aQo
	Az = aQp
	AA = aQq
	AB = aQr
	AC = aQu
	AD = aQs
	AE = aQt
bl:
	aQv = 0
	r = Aw
	s = Ax
	t = Ay
	u = Az
	v = aQv
	q = AA
	w = AB
	x = AC
	y = AD
	z = AE
	A = aQv
b:
	aQw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aQw {
		goto fx
	}
	aQx = aQw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aQx
	if aQx != 0 {
		goto fx
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = w
	d = b
	o = r
	p = 1
	f = s
	g = y
	h = z
	i = t
	j = u
	k = v
	l = A
	n = x
	goto a
ft:
	om = 1
	on = aQD
	oo = aQE
	goto aB
bj:
	aQC = 1
	om = aQC
	on = aQC
	oo = DT
	goto aB
bk:
	K6 = 1
	aR5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(aR5)+uint32(_consts[21]))) = K6
	aR6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR6 != 0 {
		aQD = K6
		aQE = AP
		goto ft
	}
	goto rR
aa:
	aQB = 1
	JW = gy
	JX = aQB
	JY = aQB
	JZ = 0
	goto fn
fw:
	gy = 0
	goto aa
F:
	aQA = 1
	JW = br
	JX = aQA
	JY = aQA
	JZ = 0
	goto fn
o:
	aQy = 1
	aQz = 0
	aQI = aQz
	aQJ = aQy
	aQK = aQy
	aQL = at
	aQM = aQz
	goto rp
ab:
	JU = 0
	aQN = JU
	aQO = gw
	aQP = 1
	aQQ = JU
	aQR = JU
	aQS = gx
	goto rq
I:
	gw = 1
	gx = b0
	goto ab
rW:
	Mt = *(*int32)(unsafe.Add(a, uint32(oq)))
	if 1073741823 < Mt {
		goto fy
	}
	Mu = Mt + -1
	*(*int32)(unsafe.Add(a, uint32(oq))) = Mu
	if Mu != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, oq)
	a = m.M
fy:
	Ep = 0
	aTr = m.G1
	aTs = *(*int32)(unsafe.Add(a, uint32(aTr)+uint32(_consts[31])))
	or = Fn6202(m, aTs, Ep, Ep)
	a = m.M
	if or == 0 {
		gw = 2
		gx = Ep
		goto ab
	}
	Mv = 0
	Mw = m.G1
	aTt = *(*int32)(unsafe.Add(a, uint32(Mw)+uint32(_consts[1])))
	aTu = *(*int32)(unsafe.Add(a, uint32(Mw)+uint32(_consts[31])))
	aTv = m.Env.PyDict_SetItem(m, aTt, aTu, or)
	a = m.M
	if Mv <= aTv {
		goto r0
	}
	bX = 2
	bY = or
	bZ = Mv
N:
	aQd = bX
	aQe = 0
	aQf = bY
	aQg = bZ
	goto rX
r0:
	Mx = *(*int32)(unsafe.Add(a, uint32(or)))
	if 1073741823 < Mx {
		goto fz
	}
	My = Mx + -1
	*(*int32)(unsafe.Add(a, uint32(or))) = My
	if My != 0 {
		goto fz
	}
	m.Env.X_Py_Dealloc(m, or)
	a = m.M
fz:
	Eq = 0
	aTw = m.G1
	aTx = *(*int32)(unsafe.Add(a, uint32(aTw)+uint32(_consts[32])))
	os = Fn6202(m, aTx, Eq, Eq)
	a = m.M
	if os == 0 {
		gw = 3
		gx = Eq
		goto ab
	}
	Mz = 0
	MA = m.G1
	aTy = *(*int32)(unsafe.Add(a, uint32(MA)+uint32(_consts[1])))
	aTz = *(*int32)(unsafe.Add(a, uint32(MA)+uint32(_consts[33])))
	aTA = m.Env.PyDict_SetItem(m, aTy, aTz, os)
	a = m.M
	if !(Mz <= aTA) {
		bX = 3
		bY = os
		bZ = Mz
		goto N
	}
	MB = *(*int32)(unsafe.Add(a, uint32(os)))
	if 1073741823 < MB {
		goto fA
	}
	MC = MB + -1
	*(*int32)(unsafe.Add(a, uint32(os))) = MC
	if MC != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, os)
	a = m.M
fA:
	Er = 0
	aTB = m.G1
	aTC = *(*int32)(unsafe.Add(a, uint32(aTB)+uint32(_consts[34])))
	ot = Fn6202(m, aTC, Er, Er)
	a = m.M
	if ot == 0 {
		gw = 4
		gx = Er
		goto ab
	}
	MD = 0
	ME = m.G1
	aTD = *(*int32)(unsafe.Add(a, uint32(ME)+uint32(_consts[1])))
	aTE = *(*int32)(unsafe.Add(a, uint32(ME)+uint32(_consts[34])))
	aTF = m.Env.PyDict_SetItem(m, aTD, aTE, ot)
	a = m.M
	if !(MD <= aTF) {
		bX = 4
		bY = ot
		bZ = MD
		goto N
	}
	MF = *(*int32)(unsafe.Add(a, uint32(ot)))
	if 1073741823 < MF {
		goto fB
	}
	MG = MF + -1
	*(*int32)(unsafe.Add(a, uint32(ot))) = MG
	if MG != 0 {
		goto fB
	}
	m.Env.X_Py_Dealloc(m, ot)
	a = m.M
fB:
	Es = 0
	aTG = m.G1
	aTH = *(*int32)(unsafe.Add(a, uint32(aTG)+uint32(_consts[35])))
	ou = Fn6202(m, aTH, Es, Es)
	a = m.M
	if ou == 0 {
		gw = 5
		gx = Es
		goto ab
	}
	MH = 0
	MI = m.G1
	aTI = *(*int32)(unsafe.Add(a, uint32(MI)+uint32(_consts[1])))
	aTJ = *(*int32)(unsafe.Add(a, uint32(MI)+uint32(_consts[35])))
	aTK = m.Env.PyDict_SetItem(m, aTI, aTJ, ou)
	a = m.M
	if !(MH <= aTK) {
		bX = 5
		bY = ou
		bZ = MH
		goto N
	}
	MJ = *(*int32)(unsafe.Add(a, uint32(ou)))
	if 1073741823 < MJ {
		goto fC
	}
	MK = MJ + -1
	*(*int32)(unsafe.Add(a, uint32(ou))) = MK
	if MK != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, ou)
	a = m.M
fC:
	Et = 0
	aTL = m.G1
	aTM = *(*int32)(unsafe.Add(a, uint32(aTL)+uint32(_consts[36])))
	ov = Fn6202(m, aTM, Et, Et)
	a = m.M
	if ov == 0 {
		gw = 6
		gx = Et
		goto ab
	}
	ML = 0
	MM = m.G1
	aTN = *(*int32)(unsafe.Add(a, uint32(MM)+uint32(_consts[1])))
	aTO = *(*int32)(unsafe.Add(a, uint32(MM)+uint32(_consts[36])))
	aTP = m.Env.PyDict_SetItem(m, aTN, aTO, ov)
	a = m.M
	if !(ML <= aTP) {
		bX = 6
		bY = ov
		bZ = ML
		goto N
	}
	MN = *(*int32)(unsafe.Add(a, uint32(ov)))
	if 1073741823 < MN {
		goto fD
	}
	MO = MN + -1
	*(*int32)(unsafe.Add(a, uint32(ov))) = MO
	if MO != 0 {
		goto fD
	}
	m.Env.X_Py_Dealloc(m, ov)
	a = m.M
fD:
	Eu = 0
	aTQ = m.G1
	aTR = *(*int32)(unsafe.Add(a, uint32(aTQ)+uint32(_consts[37])))
	ow = Fn6202(m, aTR, Eu, Eu)
	a = m.M
	if ow == 0 {
		gw = 7
		gx = Eu
		goto ab
	}
	MP = 0
	MQ = m.G1
	aTS = *(*int32)(unsafe.Add(a, uint32(MQ)+uint32(_consts[1])))
	aTT = *(*int32)(unsafe.Add(a, uint32(MQ)+uint32(_consts[37])))
	aTU = m.Env.PyDict_SetItem(m, aTS, aTT, ow)
	a = m.M
	if !(MP <= aTU) {
		bX = 7
		bY = ow
		bZ = MP
		goto N
	}
	MR = *(*int32)(unsafe.Add(a, uint32(ow)))
	if 1073741823 < MR {
		goto fE
	}
	MS = MR + -1
	*(*int32)(unsafe.Add(a, uint32(ow))) = MS
	if MS != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, ow)
	a = m.M
fE:
	Ev = 0
	aTV = m.G1
	aTW = *(*int32)(unsafe.Add(a, uint32(aTV)+uint32(_consts[38])))
	ox = Fn6202(m, aTW, Ev, Ev)
	a = m.M
	if ox == 0 {
		gw = 8
		gx = Ev
		goto ab
	}
	MT = 0
	MU = m.G1
	aTX = *(*int32)(unsafe.Add(a, uint32(MU)+uint32(_consts[1])))
	aTY = *(*int32)(unsafe.Add(a, uint32(MU)+uint32(_consts[38])))
	aTZ = m.Env.PyDict_SetItem(m, aTX, aTY, ox)
	a = m.M
	if !(MT <= aTZ) {
		bX = 8
		bY = ox
		bZ = MT
		goto N
	}
	MV = *(*int32)(unsafe.Add(a, uint32(ox)))
	if 1073741823 < MV {
		goto fF
	}
	MW = MV + -1
	*(*int32)(unsafe.Add(a, uint32(ox))) = MW
	if MW != 0 {
		goto fF
	}
	m.Env.X_Py_Dealloc(m, ox)
	a = m.M
fF:
	Ew = 0
	aT0 = m.G1
	aT1 = *(*int32)(unsafe.Add(a, uint32(aT0)+uint32(_consts[39])))
	oy = Fn6202(m, aT1, Ew, Ew)
	a = m.M
	if oy == 0 {
		gw = 9
		gx = Ew
		goto ab
	}
	MX = 0
	MY = m.G1
	aT2 = *(*int32)(unsafe.Add(a, uint32(MY)+uint32(_consts[1])))
	aT3 = *(*int32)(unsafe.Add(a, uint32(MY)+uint32(_consts[39])))
	aT4 = m.Env.PyDict_SetItem(m, aT2, aT3, oy)
	a = m.M
	if !(MX <= aT4) {
		bX = 9
		bY = oy
		bZ = MX
		goto N
	}
	MZ = *(*int32)(unsafe.Add(a, uint32(oy)))
	if 1073741823 < MZ {
		goto fG
	}
	M0 = MZ + -1
	*(*int32)(unsafe.Add(a, uint32(oy))) = M0
	if M0 != 0 {
		goto fG
	}
	m.Env.X_Py_Dealloc(m, oy)
	a = m.M
fG:
	Ex = 0
	aT5 = m.G1
	aT6 = *(*int32)(unsafe.Add(a, uint32(aT5)+uint32(_consts[40])))
	oz = Fn6202(m, aT6, Ex, Ex)
	a = m.M
	if oz != 0 {
		goto r1
	}
	ar = 10
	as = Ex
v:
	JP = ar
	JQ = 1
	JR = as
	JS = 0
fH:
	JT = 0
	ta = JT
	tb = b
	tc = JP
	td = JQ
	te = JT
	tf = JR
	tg = JS
	th = JT
	goto aP
r1:
	M1 = 0
	M2 = m.G1
	aT7 = *(*int32)(unsafe.Add(a, uint32(M2)+uint32(_consts[1])))
	aT8 = *(*int32)(unsafe.Add(a, uint32(M2)+uint32(_consts[40])))
	aT9 = m.Env.PyDict_SetItem(m, aT7, aT8, oz)
	a = m.M
	if !(M1 <= aT9) {
		bX = 10
		bY = oz
		bZ = M1
		goto N
	}
	M3 = *(*int32)(unsafe.Add(a, uint32(oz)))
	if 1073741823 < M3 {
		goto fI
	}
	M4 = M3 + -1
	*(*int32)(unsafe.Add(a, uint32(oz))) = M4
	if M4 != 0 {
		goto fI
	}
	m.Env.X_Py_Dealloc(m, oz)
	a = m.M
fI:
	Ey = 0
	aUa = m.G1
	aUb = *(*int32)(unsafe.Add(a, uint32(aUa)+uint32(_consts[41])))
	oA = Fn6202(m, aUb, Ey, Ey)
	a = m.M
	if oA == 0 {
		ar = 11
		as = Ey
		goto v
	}
	M5 = 0
	M6 = m.G1
	aUc = *(*int32)(unsafe.Add(a, uint32(M6)+uint32(_consts[1])))
	aUd = *(*int32)(unsafe.Add(a, uint32(M6)+uint32(_consts[41])))
	aUe = m.Env.PyDict_SetItem(m, aUc, aUd, oA)
	a = m.M
	if !(M5 <= aUe) {
		bX = 11
		bY = oA
		bZ = M5
		goto N
	}
	M7 = *(*int32)(unsafe.Add(a, uint32(oA)))
	if 1073741823 < M7 {
		goto fJ
	}
	M8 = M7 + -1
	*(*int32)(unsafe.Add(a, uint32(oA))) = M8
	if M8 != 0 {
		goto fJ
	}
	m.Env.X_Py_Dealloc(m, oA)
	a = m.M
fJ:
	Ez = 0
	aUf = m.G1
	aUg = *(*int32)(unsafe.Add(a, uint32(aUf)+uint32(_consts[42])))
	oB = Fn6202(m, aUg, Ez, Ez)
	a = m.M
	if oB == 0 {
		ar = 12
		as = Ez
		goto v
	}
	M9 = 0
	Na = m.G1
	aUh = *(*int32)(unsafe.Add(a, uint32(Na)+uint32(_consts[1])))
	aUi = *(*int32)(unsafe.Add(a, uint32(Na)+uint32(_consts[42])))
	aUj = m.Env.PyDict_SetItem(m, aUh, aUi, oB)
	a = m.M
	if !(M9 <= aUj) {
		bX = 12
		bY = oB
		bZ = M9
		goto N
	}
	Nb = *(*int32)(unsafe.Add(a, uint32(oB)))
	if 1073741823 < Nb {
		goto fK
	}
	Nc = Nb + -1
	*(*int32)(unsafe.Add(a, uint32(oB))) = Nc
	if Nc != 0 {
		goto fK
	}
	m.Env.X_Py_Dealloc(m, oB)
	a = m.M
fK:
	EA = 0
	aUk = m.G1
	aUl = *(*int32)(unsafe.Add(a, uint32(aUk)+uint32(_consts[43])))
	oC = Fn6202(m, aUl, EA, EA)
	a = m.M
	if oC == 0 {
		ar = 13
		as = EA
		goto v
	}
	Nd = 0
	Ne = m.G1
	aUm = *(*int32)(unsafe.Add(a, uint32(Ne)+uint32(_consts[1])))
	aUn = *(*int32)(unsafe.Add(a, uint32(Ne)+uint32(_consts[43])))
	aUo = m.Env.PyDict_SetItem(m, aUm, aUn, oC)
	a = m.M
	if !(Nd <= aUo) {
		bX = 13
		bY = oC
		bZ = Nd
		goto N
	}
	Nf = *(*int32)(unsafe.Add(a, uint32(oC)))
	if 1073741823 < Nf {
		goto fL
	}
	Ng = Nf + -1
	*(*int32)(unsafe.Add(a, uint32(oC))) = Ng
	if Ng != 0 {
		goto fL
	}
	m.Env.X_Py_Dealloc(m, oC)
	a = m.M
fL:
	EB = 0
	aUp = m.G1
	aUq = *(*int32)(unsafe.Add(a, uint32(aUp)+uint32(_consts[44])))
	oD = Fn6202(m, aUq, EB, EB)
	a = m.M
	if oD == 0 {
		ar = 14
		as = EB
		goto v
	}
	Nh = 0
	Ni = m.G1
	aUr = *(*int32)(unsafe.Add(a, uint32(Ni)+uint32(_consts[1])))
	aUs = *(*int32)(unsafe.Add(a, uint32(Ni)+uint32(_consts[44])))
	aUt = m.Env.PyDict_SetItem(m, aUr, aUs, oD)
	a = m.M
	if !(Nh <= aUt) {
		bX = 14
		bY = oD
		bZ = Nh
		goto N
	}
	Nj = *(*int32)(unsafe.Add(a, uint32(oD)))
	if 1073741823 < Nj {
		goto fM
	}
	Nk = Nj + -1
	*(*int32)(unsafe.Add(a, uint32(oD))) = Nk
	if Nk != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, oD)
	a = m.M
fM:
	ew = m.G1
	cmt = *(*int64)(unsafe.Add(a, uint32(ew)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cmt
	cmu = *(*int64)(unsafe.Add(a, uint32(ew)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cmu
	cmv = *(*int64)(unsafe.Add(a, uint32(ew)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cmv
	aUu = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aUu
	aUv = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aUv
	aUw = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aUw
	aUx = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aUx
	aUy = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aUy
	aUz = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[53])))
	oE = Fn6202(m, aUz, b+48, 11)
	a = m.M
	if oE == 0 {
		ar = 15
		as = 0
		goto v
	}
	gB = m.G1
	cmw = *(*int64)(unsafe.Add(a, uint32(gB)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cmw
	cmx = *(*int64)(unsafe.Add(a, uint32(gB)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cmx
	cmy = *(*int64)(unsafe.Add(a, uint32(gB)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cmy
	aUA = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aUA
	aUB = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aUB
	aUC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aUC
	aUD = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aUD
	aUE = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aUE
	EC = 0
r2:
	Nl = *(*int32)(unsafe.Add(a, uint32(b+48+EC)))
	oF = Fn6203(m, oE, Nl)
	a = m.M
	if oF == 0 {
		goto fN
	}
	aUF = m.G1
	aUG = *(*int32)(unsafe.Add(a, uint32(aUF)+uint32(_consts[1])))
	aUH = m.Env.PyDict_SetItem(m, aUG, Nl, oF)
	a = m.M
	if aUH < 0 {
		goto fN
	}
	Nm = *(*int32)(unsafe.Add(a, uint32(oF)))
	if 1073741823 < Nm {
		goto fO
	}
	Nn = Nm + -1
	*(*int32)(unsafe.Add(a, uint32(oF))) = Nn
	if Nn != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, oF)
	a = m.M
fO:
	No = EC + 4
	if No != 44 {
		EC = No
		goto r2
	}
	Np = *(*int32)(unsafe.Add(a, uint32(oE)))
	if 1073741823 < Np {
		goto fP
	}
	Nq = Np + -1
	*(*int32)(unsafe.Add(a, uint32(oE))) = Nq
	if Nq != 0 {
		goto fP
	}
	m.Env.X_Py_Dealloc(m, oE)
	a = m.M
fP:
	AR = m.G1
	cmz = *(*int64)(unsafe.Add(a, uint32(AR)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cmz
	aUI = *(*int32)(unsafe.Add(a, uint32(AR)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aUI
	aUJ = *(*int32)(unsafe.Add(a, uint32(AR)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aUJ
	aUK = *(*int32)(unsafe.Add(a, uint32(AR)+uint32(_consts[30])))
	bs = Fn6202(m, aUK, b+48, 4)
	a = m.M
	if bs != 0 {
		goto r3
	}
	ar = 28
	as = 0
	goto v
bm:
	aQb = 0
	r = DK
	s = DL
	t = DM
	u = DN
	v = DO
	q = DP
	w = DQ
	x = aQb
	y = DR
	z = DS
	A = aQb
	goto b
bn:
	DK = DC
	DL = 0
	DM = DD
	DN = DE
	DO = DF
	DP = DG
	DQ = DH
	DR = DI
	DS = DJ
	goto bm
bo:
	DC = Dv
	DD = Dw
	DE = Dx
	DF = Dy
	DG = Dz
	DH = DA
	DI = DB
	DJ = 0
	goto bn
aQ:
	JO = 0
	Dv = As
	Dw = At
	Dx = JO
	Dy = Au
	Dz = Av
	DA = JO
	DB = JO
	goto bo
r3:
	AS = m.G1
	Nr = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[56])))
	Ns = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[55])))
	Nt = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[57])))
	gC = 28
	Nu = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[54])))
	oG = Fn6203(m, bs, Nu)
	a = m.M
	if oG == 0 {
		aR = gC
		aS = bs
		goto A
	}
	Nv = 0
	aUL = m.G1
	aUM = *(*int32)(unsafe.Add(a, uint32(aUL)+uint32(_consts[1])))
	aUN = m.Env.PyDict_SetItem(m, aUM, Nu, oG)
	a = m.M
	if Nv <= aUN {
		goto r4
	}
	jZ = 0
	r = gC
	s = jZ
	t = jZ
	u = jZ
	v = oG
	q = bs
	w = jZ
	x = Nv
	y = jZ
	z = jZ
	A = jZ
	goto b
fN:
	As = 15
	At = 0
	Au = oF
	Av = oE
	goto aQ
A:
	bX = aR
	bY = aS
	bZ = 0
	goto N
r4:
	Nw = *(*int32)(unsafe.Add(a, uint32(oG)))
	if 1073741823 < Nw {
		goto fQ
	}
	Nx = Nw + -1
	*(*int32)(unsafe.Add(a, uint32(oG))) = Nx
	if Nx != 0 {
		goto fQ
	}
	m.Env.X_Py_Dealloc(m, oG)
	a = m.M
fQ:
	oH = Fn6203(m, bs, Nt)
	a = m.M
	if oH == 0 {
		aR = gC
		aS = bs
		goto A
	}
	Ny = 0
	aUO = m.G1
	aUP = *(*int32)(unsafe.Add(a, uint32(aUO)+uint32(_consts[1])))
	aUQ = m.Env.PyDict_SetItem(m, aUP, Nt, oH)
	a = m.M
	if !(Ny <= aUQ) {
		j0 = 0
		r = gC
		s = j0
		t = j0
		u = j0
		v = oH
		q = bs
		w = j0
		x = Ny
		y = j0
		z = j0
		A = j0
		goto b
	}
	Nz = *(*int32)(unsafe.Add(a, uint32(oH)))
	if 1073741823 < Nz {
		goto fR
	}
	NA = Nz + -1
	*(*int32)(unsafe.Add(a, uint32(oH))) = NA
	if NA != 0 {
		goto fR
	}
	m.Env.X_Py_Dealloc(m, oH)
	a = m.M
fR:
	oI = Fn6203(m, bs, Ns)
	a = m.M
	if oI == 0 {
		aR = gC
		aS = bs
		goto A
	}
	NB = 0
	aUR = m.G1
	aUS = *(*int32)(unsafe.Add(a, uint32(aUR)+uint32(_consts[1])))
	aUT = m.Env.PyDict_SetItem(m, aUS, Ns, oI)
	a = m.M
	if !(NB <= aUT) {
		j1 = 0
		r = gC
		s = j1
		t = j1
		u = j1
		v = oI
		q = bs
		w = j1
		x = NB
		y = j1
		z = j1
		A = j1
		goto b
	}
	NC = *(*int32)(unsafe.Add(a, uint32(oI)))
	if 1073741823 < NC {
		goto fS
	}
	ND = NC + -1
	*(*int32)(unsafe.Add(a, uint32(oI))) = ND
	if ND != 0 {
		goto fS
	}
	m.Env.X_Py_Dealloc(m, oI)
	a = m.M
fS:
	oJ = Fn6203(m, bs, Nr)
	a = m.M
	if oJ == 0 {
		aR = gC
		aS = bs
		goto A
	}
	aUU = m.G1
	aUV = *(*int32)(unsafe.Add(a, uint32(aUU)+uint32(_consts[1])))
	aUW = m.Env.PyDict_SetItem(m, aUV, Nr, oJ)
	a = m.M
	if !(0 <= aUW) {
		gD = 0
		r = gC
		s = gD
		t = gD
		u = gD
		v = oJ
		q = bs
		w = gD
		x = gD
		y = gD
		z = gD
		A = gD
		goto b
	}
	NE = *(*int32)(unsafe.Add(a, uint32(oJ)))
	if 1073741823 < NE {
		goto fT
	}
	NF = NE + -1
	*(*int32)(unsafe.Add(a, uint32(oJ))) = NF
	if NF != 0 {
		goto fT
	}
	m.Env.X_Py_Dealloc(m, oJ)
	a = m.M
fT:
	NG = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < NG {
		goto fU
	}
	NH = NG + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = NH
	if NH != 0 {
		goto fU
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
fU:
	NI = m.G1
	aUX = *(*int32)(unsafe.Add(a, uint32(NI)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aUX
	aUY = *(*int32)(unsafe.Add(a, uint32(NI)+uint32(_consts[59])))
	j2 = Fn6202(m, aUY, b+48, 1)
	a = m.M
	if j2 == 0 {
		ar = 34
		as = 0
		goto v
	}
	NJ = 34
	aUZ = m.G1
	NK = *(*int32)(unsafe.Add(a, uint32(aUZ)+uint32(_consts[58])))
	oK = Fn6203(m, j2, NK)
	a = m.M
	if oK == 0 {
		aR = NJ
		aS = j2
		goto A
	}
	aU0 = m.G1
	aU1 = *(*int32)(unsafe.Add(a, uint32(aU0)+uint32(_consts[1])))
	aU2 = m.Env.PyDict_SetItem(m, aU1, NK, oK)
	a = m.M
	if !(0 <= aU2) {
		gE = 0
		r = NJ
		s = gE
		t = gE
		u = gE
		v = oK
		q = j2
		w = gE
		x = gE
		y = gE
		z = gE
		A = gE
		goto b
	}
	NL = *(*int32)(unsafe.Add(a, uint32(oK)))
	if 1073741823 < NL {
		goto fV
	}
	NM = NL + -1
	*(*int32)(unsafe.Add(a, uint32(oK))) = NM
	if NM != 0 {
		goto fV
	}
	m.Env.X_Py_Dealloc(m, oK)
	a = m.M
fV:
	NN = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < NN {
		goto fW
	}
	NO = NN + -1
	*(*int32)(unsafe.Add(a, uint32(j2))) = NO
	if NO != 0 {
		goto fW
	}
	m.Env.X_Py_Dealloc(m, j2)
	a = m.M
fW:
	ED = m.G1
	aU3 = *(*int32)(unsafe.Add(a, uint32(ED)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU3
	aU4 = *(*int32)(unsafe.Add(a, uint32(ED)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU4
	aU5 = *(*int32)(unsafe.Add(a, uint32(ED)+uint32(_consts[62])))
	dq = Fn6202(m, aU5, b+48, 2)
	a = m.M
	if dq == 0 {
		ar = 35
		as = 0
		goto v
	}
	NP = m.G1
	NQ = *(*int32)(unsafe.Add(a, uint32(NP)+uint32(_consts[61])))
	AT = 35
	NR = *(*int32)(unsafe.Add(a, uint32(NP)+uint32(_consts[60])))
	oL = Fn6203(m, dq, NR)
	a = m.M
	if oL == 0 {
		aR = AT
		aS = dq
		goto A
	}
	NS = 0
	aU6 = m.G1
	aU7 = *(*int32)(unsafe.Add(a, uint32(aU6)+uint32(_consts[1])))
	aU8 = m.Env.PyDict_SetItem(m, aU7, NR, oL)
	a = m.M
	if !(NS <= aU8) {
		j3 = 0
		r = AT
		s = j3
		t = j3
		u = j3
		v = oL
		q = dq
		w = j3
		x = NS
		y = j3
		z = j3
		A = j3
		goto b
	}
	NT = *(*int32)(unsafe.Add(a, uint32(oL)))
	if 1073741823 < NT {
		goto fX
	}
	NU = NT + -1
	*(*int32)(unsafe.Add(a, uint32(oL))) = NU
	if NU != 0 {
		goto fX
	}
	m.Env.X_Py_Dealloc(m, oL)
	a = m.M
fX:
	oM = Fn6203(m, dq, NQ)
	a = m.M
	if oM == 0 {
		aR = AT
		aS = dq
		goto A
	}
	aU9 = m.G1
	aVa = *(*int32)(unsafe.Add(a, uint32(aU9)+uint32(_consts[1])))
	aVb = m.Env.PyDict_SetItem(m, aVa, NQ, oM)
	a = m.M
	if !(0 <= aVb) {
		gF = 0
		r = AT
		s = gF
		t = gF
		u = gF
		v = oM
		q = dq
		w = gF
		x = gF
		y = gF
		z = gF
		A = gF
		goto b
	}
	NV = *(*int32)(unsafe.Add(a, uint32(oM)))
	if 1073741823 < NV {
		goto fY
	}
	NW = NV + -1
	*(*int32)(unsafe.Add(a, uint32(oM))) = NW
	if NW != 0 {
		goto fY
	}
	m.Env.X_Py_Dealloc(m, oM)
	a = m.M
fY:
	NX = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < NX {
		goto fZ
	}
	NY = NX + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = NY
	if NY != 0 {
		goto fZ
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
fZ:
	EE = m.G1
	aVc = *(*int32)(unsafe.Add(a, uint32(EE)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aVc
	aVd = *(*int32)(unsafe.Add(a, uint32(EE)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aVd
	aVe = *(*int32)(unsafe.Add(a, uint32(EE)+uint32(_consts[65])))
	dr = Fn6202(m, aVe, b+48, 2)
	a = m.M
	if dr == 0 {
		ar = 36
		as = 0
		goto v
	}
	NZ = m.G1
	N0 = *(*int32)(unsafe.Add(a, uint32(NZ)+uint32(_consts[64])))
	AU = 36
	N1 = *(*int32)(unsafe.Add(a, uint32(NZ)+uint32(_consts[63])))
	oN = Fn6203(m, dr, N1)
	a = m.M
	if oN == 0 {
		aR = AU
		aS = dr
		goto A
	}
	N2 = 0
	aVf = m.G1
	aVg = *(*int32)(unsafe.Add(a, uint32(aVf)+uint32(_consts[1])))
	aVh = m.Env.PyDict_SetItem(m, aVg, N1, oN)
	a = m.M
	if !(N2 <= aVh) {
		j4 = 0
		r = AU
		s = j4
		t = j4
		u = j4
		v = oN
		q = dr
		w = j4
		x = N2
		y = j4
		z = j4
		A = j4
		goto b
	}
	N3 = *(*int32)(unsafe.Add(a, uint32(oN)))
	if 1073741823 < N3 {
		goto f0
	}
	N4 = N3 + -1
	*(*int32)(unsafe.Add(a, uint32(oN))) = N4
	if N4 != 0 {
		goto f0
	}
	m.Env.X_Py_Dealloc(m, oN)
	a = m.M
f0:
	oO = Fn6203(m, dr, N0)
	a = m.M
	if oO == 0 {
		aR = AU
		aS = dr
		goto A
	}
	aVi = m.G1
	aVj = *(*int32)(unsafe.Add(a, uint32(aVi)+uint32(_consts[1])))
	aVk = m.Env.PyDict_SetItem(m, aVj, N0, oO)
	a = m.M
	if !(0 <= aVk) {
		gG = 0
		r = AU
		s = gG
		t = gG
		u = gG
		v = oO
		q = dr
		w = gG
		x = gG
		y = gG
		z = gG
		A = gG
		goto b
	}
	N5 = *(*int32)(unsafe.Add(a, uint32(oO)))
	if 1073741823 < N5 {
		goto f1
	}
	N6 = N5 + -1
	*(*int32)(unsafe.Add(a, uint32(oO))) = N6
	if N6 != 0 {
		goto f1
	}
	m.Env.X_Py_Dealloc(m, oO)
	a = m.M
f1:
	N7 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < N7 {
		goto f2
	}
	N8 = N7 + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = N8
	if N8 != 0 {
		goto f2
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
f2:
	N9 = m.G1
	aVl = *(*int32)(unsafe.Add(a, uint32(N9)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aVl
	aVm = *(*int32)(unsafe.Add(a, uint32(N9)+uint32(_consts[67])))
	j5 = Fn6202(m, aVm, b+48, 1)
	a = m.M
	if j5 == 0 {
		ar = 37
		as = 0
		goto v
	}
	Oa = 37
	aVn = m.G1
	Ob = *(*int32)(unsafe.Add(a, uint32(aVn)+uint32(_consts[66])))
	oP = Fn6203(m, j5, Ob)
	a = m.M
	if oP == 0 {
		aR = Oa
		aS = j5
		goto A
	}
	aVo = m.G1
	aVp = *(*int32)(unsafe.Add(a, uint32(aVo)+uint32(_consts[1])))
	aVq = m.Env.PyDict_SetItem(m, aVp, Ob, oP)
	a = m.M
	if !(0 <= aVq) {
		gH = 0
		r = Oa
		s = gH
		t = gH
		u = gH
		v = oP
		q = j5
		w = gH
		x = gH
		y = gH
		z = gH
		A = gH
		goto b
	}
	Oc = *(*int32)(unsafe.Add(a, uint32(oP)))
	if 1073741823 < Oc {
		goto f3
	}
	Od = Oc + -1
	*(*int32)(unsafe.Add(a, uint32(oP))) = Od
	if Od != 0 {
		goto f3
	}
	m.Env.X_Py_Dealloc(m, oP)
	a = m.M
f3:
	Oe = *(*int32)(unsafe.Add(a, uint32(j5)))
	if 1073741823 < Oe {
		goto f4
	}
	Of = Oe + -1
	*(*int32)(unsafe.Add(a, uint32(j5))) = Of
	if Of != 0 {
		goto f4
	}
	m.Env.X_Py_Dealloc(m, j5)
	a = m.M
f4:
	oQ = m.G1
	cmA = *(*int64)(unsafe.Add(a, uint32(oQ)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cmA
	aVr = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aVr
	aVs = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aVs
	aVt = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aVt
	aVu = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aVu
	aVv = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[73])))
	oR = Fn6202(m, aVv, b+48, 6)
	a = m.M
	if oR == 0 {
		ar = 38
		as = 0
		goto v
	}
	tn = m.G1
	cmB = *(*int64)(unsafe.Add(a, uint32(tn)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cmB
	aVw = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aVw
	aVx = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aVx
	aVy = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aVy
	aVz = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aVz
	EF = 0
r5:
	Og = *(*int32)(unsafe.Add(a, uint32(b+48+EF)))
	oS = Fn6203(m, oR, Og)
	a = m.M
	if oS == 0 {
		goto f5
	}
	aVA = m.G1
	aVB = *(*int32)(unsafe.Add(a, uint32(aVA)+uint32(_consts[1])))
	aVC = m.Env.PyDict_SetItem(m, aVB, Og, oS)
	a = m.M
	if aVC < 0 {
		goto f5
	}
	Oh = *(*int32)(unsafe.Add(a, uint32(oS)))
	if 1073741823 < Oh {
		goto f6
	}
	Oi = Oh + -1
	*(*int32)(unsafe.Add(a, uint32(oS))) = Oi
	if Oi != 0 {
		goto f6
	}
	m.Env.X_Py_Dealloc(m, oS)
	a = m.M
f6:
	Oj = EF + 4
	if Oj != 24 {
		EF = Oj
		goto r5
	}
	Ok = *(*int32)(unsafe.Add(a, uint32(oR)))
	if 1073741823 < Ok {
		goto f7
	}
	Ol = Ok + -1
	*(*int32)(unsafe.Add(a, uint32(oR))) = Ol
	if Ol != 0 {
		goto f7
	}
	m.Env.X_Py_Dealloc(m, oR)
	a = m.M
f7:
	EG = 0
	aVD = m.G1
	aVE = *(*int32)(unsafe.Add(a, uint32(aVD)+uint32(_consts[74])))
	oT = Fn6202(m, aVE, EG, EG)
	a = m.M
	if oT != 0 {
		goto r6
	}
	ar = 47
	as = EG
	goto v
h:
	JN = 0
	aQh = ai
	aQi = JN
	aQj = aj
	aQk = JN
	aQl = JN
	goto rY
G:
	ce = bE
	cf = b
	cg = bF
	ch = bG
	ci = bH
	cj = bI
	ck = bJ
	cl = bK
	cm = bL
	cn = 0
	goto R
aR:
	Ar = 0
	bE = Ar
	bF = Ap
	bG = 1
	bH = Aq
	bI = Ar
	bJ = Ar
	bK = Ar
	bL = Ar
	goto G
V:
	Du = 0
	aQn = eq
	aQo = Du
	aQp = Du
	aQq = er
	aQr = Du
	aQs = Du
	aQt = es
	goto rZ
y:
	eq = aE
	er = aF
	es = 0
	goto V
f8:
	ol = 0
	r = aP9
	s = ol
	t = ol
	u = ol
	v = JM
	q = JM
	w = ol
	x = ol
	y = ol
	z = aQa
	A = ol
	goto b
f9:
	s9 = 0
	r = aP7
	s = s9
	t = s9
	u = s9
	v = b9
	q = aP8
	w = s9
	x = a7
	y = s9
	z = s9
	A = bx
	goto b
ga:
	s8 = 0
	r = 143
	s = s8
	t = s8
	u = s8
	v = b9
	q = dC
	w = s8
	x = a7
	y = s8
	z = s8
	A = bx
	goto b
b8:
	s7 = 0
	e = s7
	d = b
	o = JL
	p = 1
	f = s7
	g = s7
	h = s7
	i = s7
	j = s7
	k = b9
	l = bx
	n = a7
	goto a
gb:
	Ao = 0
	e = Ao
	d = b
	o = Ui
	p = 1
	f = hf
	g = Ao
	h = Ao
	i = Ao
	j = Ao
	k = b9
	l = bx
	n = a7
	goto a
gc:
	An = 0
	r = aP4
	s = An
	t = An
	u = An
	v = b9
	q = aP5
	w = An
	x = a7
	y = An
	z = aP6
	A = bx
	goto b
c:
	s6 = 0
	ce = s6
	cf = b
	cg = L
	ch = N
	ci = s6
	cj = s6
	ck = s6
	cl = s6
	cm = s6
	cn = O
	goto R
W:
	L = ep
	N = 1
	O = 0
	goto c
b9:
	jX = 0
	e = jX
	d = b
	o = EO
	p = 1
	f = jX
	g = jX
	h = jX
	i = jX
	j = jX
	k = jX
	l = ez
	n = jX
	goto a
ca:
	jW = 0
	e = jW
	d = b
	o = EQ
	p = 1
	f = jW
	g = jW
	h = jW
	i = jW
	j = jW
	k = eA
	l = jW
	n = jW
	goto a
aj:
	r = jO
	s = jP
	t = jQ
	u = jR
	v = hn
	q = by
	w = jS
	x = jT
	y = jU
	z = jV
	A = cI
	goto b
bp:
	ok = 0
	jO = Dt
	jP = ok
	jQ = ok
	jR = ok
	jS = ok
	jT = ok
	jU = ok
	jV = ok
	goto aj
ak:
	s5 = 0
	jO = jM
	jP = s5
	jQ = s5
	jR = s5
	jS = s5
	jT = jN
	jU = s5
	jV = s5
	goto aj
gd:
	Am = 0
	jO = EV
	jP = ho
	jQ = Am
	jR = Am
	jS = Am
	jT = aP3
	jU = Am
	jV = Am
	goto aj
cb:
	jL = 0
	e = jL
	d = b
	o = EX
	p = 1
	f = jL
	g = jL
	h = jL
	i = jL
	j = jL
	k = jL
	l = eE
	n = jL
	goto a
bq:
	jK = 0
	e = jK
	d = b
	o = EZ
	p = 1
	f = jK
	g = jK
	h = jK
	i = jK
	j = jK
	k = dD
	l = jK
	n = jK
	goto a
cc:
	oj = 0
	e = oj
	d = b
	o = 307
	p = 1
	f = oj
	g = oj
	h = oj
	i = oj
	j = oj
	k = eF
	l = av
	n = oj
	goto a
ge:
	r = aPU
	s = aPV
	t = aPW
	u = aPX
	v = 0
	q = aPY
	w = aPZ
	x = aP0
	y = aP1
	z = aP2
	A = av
	goto b
gf:
	aPT = 0
	aPU = aPM
	aPV = aPT
	aPW = aPN
	aPX = aPO
	aPY = aPP
	aPZ = aPQ
	aP0 = aPT
	aP1 = aPR
	aP2 = aPS
	goto ge
gg:
	Ds = 0
	aPM = aPJ
	aPN = Ds
	aPO = Ds
	aPP = aPK
	aPQ = Ds
	aPR = Ds
	aPS = aPL
	goto gf
gh:
	s4 = 0
	aPU = aPG
	aPV = s4
	aPW = s4
	aPX = s4
	aPY = aPH
	aPZ = s4
	aP0 = aPI
	aP1 = s4
	aP2 = s4
	goto ge
gi:
	Al = 0
	aPM = aPE
	aPN = Al
	aPO = Al
	aPP = aPF
	aPQ = Al
	aPR = Al
	aPS = Al
	goto gf
gj:
	oi = 0
	e = oi
	d = b
	o = aPB
	p = aPC
	f = oi
	g = oi
	h = oi
	i = oi
	j = oi
	k = oi
	l = av
	n = aPD
	goto a
cd:
	aPB = JJ
	aPC = 1
	aPD = JK
	goto gj
ce:
	oh = 0
	e = oh
	d = b
	o = VY
	p = 1
	f = oh
	g = oh
	h = oh
	i = oh
	j = oh
	k = eJ
	l = av
	n = oh
	goto a
cf:
	aPG = 316
	aPH = cK
	aPI = JI
	goto gh
cg:
	jJ = 0
	e = jJ
	d = b
	o = E2
	p = 1
	f = jJ
	g = jJ
	h = jJ
	i = jJ
	j = jJ
	k = jJ
	l = eM
	n = jJ
	goto a
ch:
	jI = 0
	e = jI
	d = b
	o = E4
	p = 1
	f = jI
	g = jI
	h = jI
	i = jI
	j = jI
	k = eN
	l = jI
	n = jI
	goto a
ac:
	jH = 0
	e = jH
	d = b
	o = A8
	p = 1
	f = jH
	g = jH
	h = jH
	i = jH
	j = jH
	k = jH
	l = aI
	n = jH
	goto a
gk:
	jG = 0
	e = jG
	d = b
	o = A8
	p = 1
	f = jG
	g = jG
	h = jG
	i = jG
	j = jG
	k = jG
	l = aI
	n = jG
	goto a
P:
	og = 0
	e = og
	d = b
	o = A8
	p = 1
	f = og
	g = og
	h = og
	i = og
	j = og
	k = aJ
	l = aI
	n = og
	goto a
br:
	aPA = 0
	Aw = Dl
	Ax = aPA
	Ay = Dm
	Az = Dn
	AA = Do
	AB = Dp
	AC = Dq
	AD = Dr
	AE = aPA
	goto bl
aC:
	Dk = 0
	Dl = s1
	Dm = Dk
	Dn = Dk
	Do = s2
	Dp = Dk
	Dq = s3
	Dr = Dk
	goto br
bs:
	s1 = 401
	s2 = cp
	s3 = Dj
	goto aC
bt:
	jF = 0
	e = jF
	d = b
	o = Xc
	p = 1
	f = jF
	g = jF
	h = jF
	i = jF
	j = jF
	k = dE
	l = jF
	n = jF
	goto a
C:
	s1 = 435
	s2 = au
	s3 = a6
	goto aC
aS:
	r = Ad
	s = Ae
	t = Af
	u = Ag
	v = ca
	q = au
	w = Ah
	x = Ai
	y = Aj
	z = Ak
	A = 0
	goto b
gl:
	s0 = 0
	Ad = aPy
	Ae = s0
	Af = s0
	Ag = s0
	Ah = s0
	Ai = aPz
	Aj = s0
	Ak = s0
	goto aS
aT:
	jE = 0
	e = jE
	d = b
	o = 853
	p = 1
	f = jE
	g = jE
	h = jE
	i = jE
	j = jE
	k = cL
	l = jE
	n = jE
	goto a
bu:
	r = Da
	s = Db
	t = Dc
	u = Dd
	v = eQ
	q = De
	w = Df
	x = Dg
	y = Dh
	z = Di
	A = cq
	goto b
gm:
	aPx = 0
	Da = aPr
	Db = aPx
	Dc = aPs
	Dd = aPt
	De = aPu
	Df = aPv
	Dg = aPx
	Dh = aPw
	Di = aY
	goto bu
gn:
	e = aPk
	d = b
	o = aPl
	p = az
	f = aPm
	g = aPn
	h = aY
	i = aPo
	j = aPp
	k = eQ
	l = cq
	n = aPq
	goto a
ci:
	Da = JA
	Db = 0
	Dc = JB
	Dd = JC
	De = JD
	Df = JE
	Dg = JF
	Dh = JG
	Di = JH
	goto bu
cj:
	C9 = 0
	JA = Jy
	JB = C9
	JC = C9
	JD = cr
	JE = C9
	JF = Jz
	JG = C9
	JH = aY
	goto ci
bv:
	C8 = 0
	JA = 901
	JB = C8
	JC = C8
	JD = cr
	JE = C8
	JF = cs
	JG = C8
	JH = aY
	goto ci
ap:
	C7 = 0
	Da = 901
	Db = b1
	Dc = C7
	Dd = C7
	De = cr
	Df = C7
	Dg = cs
	Dh = C7
	Di = aY
	goto bu
ck:
	C6 = 0
	r = 932
	s = C6
	t = C6
	u = eR
	v = eQ
	q = cr
	w = C6
	x = Jx
	y = C6
	z = aY
	A = cq
	goto b
gp:
	sZ = 0
	bE = sZ
	bF = aPi
	bG = aPj
	bH = sZ
	bI = sZ
	bJ = sZ
	bK = sZ
	bL = sZ
	goto G
gq:
	jD = 0
	e = jD
	d = b
	o = 952
	p = az
	f = jD
	g = jD
	h = jD
	i = jD
	j = jD
	k = jD
	l = hH
	n = jD
	goto a
aU:
	Ac = 0
	bE = Ac
	bF = 956
	bG = az
	bH = Ac
	bI = Ac
	bJ = cM
	bK = Ac
	bL = Ac
	goto G
cl:
	e = Jq
	d = b
	o = Jr
	p = Js
	f = ct
	g = Jt
	h = Ju
	i = Jv
	j = Jw
	k = cN
	l = eS
	n = 0
	goto a
gr:
	sY = 0
	e = sY
	d = b
	o = 973
	p = 1
	f = ct
	g = sY
	h = sY
	i = sY
	j = sY
	k = cN
	l = eS
	n = sY
	goto a
gs:
	C5 = 0
	Jq = C5
	Jr = 973
	Js = 1
	Jt = C5
	Ju = hM
	Jv = C5
	Jw = C5
	goto cl
cm:
	Ab = 0
	bE = Ab
	bF = 977
	bG = 1
	bH = eT
	bI = Ab
	bJ = Ab
	bK = Ab
	bL = Ab
	goto G
bw:
	jC = 0
	e = jC
	d = b
	o = 983
	p = 1
	f = jC
	g = jC
	h = jC
	i = jC
	j = jC
	k = jC
	l = dH
	n = jC
	goto a
bx:
	Aa = 0
	bE = Aa
	bF = 990
	bG = 1
	bH = dI
	bI = Aa
	bJ = Aa
	bK = Aa
	bL = Aa
	goto G
by:
	jB = 0
	e = jB
	d = b
	o = 998
	p = 1
	f = jB
	g = jB
	h = jB
	i = jB
	j = jB
	k = jB
	l = dJ
	n = jB
	goto a
cn:
	z9 = 0
	bE = z9
	bF = 1007
	bG = 1
	bH = eU
	bI = z9
	bJ = z9
	bK = z9
	bL = z9
	goto G
co:
	jA = 0
	e = jA
	d = b
	o = 1011
	p = 1
	f = jA
	g = jA
	h = jA
	i = jA
	j = jA
	k = jA
	l = eV
	n = jA
	goto a
cp:
	z8 = 0
	bE = z8
	bF = 1015
	bG = 1
	bH = eW
	bI = z8
	bJ = z8
	bK = z8
	bL = z8
	goto G
cq:
	jz = 0
	e = jz
	d = b
	o = 1019
	p = 1
	f = jz
	g = jz
	h = jz
	i = jz
	j = jz
	k = jz
	l = eX
	n = jz
	goto a
aV:
	z7 = 0
	bE = z7
	bF = 1028
	bG = 1
	bH = cO
	bI = z7
	bJ = z7
	bK = z7
	bL = z7
	goto G
cr:
	e = Ji
	d = b
	o = Jj
	p = Jk
	f = Jl
	g = Jm
	h = Jn
	i = Jo
	j = Jp
	k = cP
	l = h2
	n = 0
	goto a
gt:
	Ji = aPb
	Jj = aPc
	Jk = aPd
	Jl = bA
	Jm = aPe
	Jn = aPf
	Jo = aPg
	Jp = aPh
	goto cr
gu:
	sX = 0
	e = sX
	d = b
	o = 1038
	p = 1
	f = sX
	g = sX
	h = cb
	i = sX
	j = sX
	k = cP
	l = h2
	n = sX
	goto a
d:
	C4 = 0
	Ji = C4
	Jj = 1038
	Jk = 1
	Jl = J
	Jm = C4
	Jn = cb
	Jo = C4
	Jp = C4
	goto cr
gv:
	Jh = 0
	e = aO4
	d = b
	o = aO5
	p = aO6
	f = Jh
	g = aO7
	h = aO8
	i = aO9
	j = aPa
	k = h5
	l = Jh
	n = Jh
	goto a
aq:
	jy = 0
	e = jy
	d = b
	o = 1085
	p = 1
	f = jy
	g = jy
	h = jy
	i = jy
	j = jy
	k = jy
	l = P
	n = jy
	goto a
gw:
	e = aOV
	d = b
	o = aOW
	p = aOX
	f = aOY
	g = aOZ
	h = aO0
	i = aO1
	j = aO2
	k = 0
	l = P
	n = aO3
	goto a
gx:
	aOV = aON
	aOW = aOO
	aOX = aOP
	aOY = aOQ
	aOZ = aOR
	aO0 = aOS
	aO1 = aOT
	aO2 = aOU
	aO3 = 0
	goto gw
gy:
	aON = aOG
	aOO = aOH
	aOP = aOI
	aOQ = 0
	aOR = aOJ
	aOS = aOK
	aOT = aOL
	aOU = aOM
	goto gx
w:
	z6 = 0
	aOG = z6
	aOH = 1085
	aOI = 1
	aOJ = z6
	aOK = z6
	aOL = z6
	aOM = z6
	goto gy
aW:
	C3 = 0
	aOG = C3
	aOH = z4
	aOI = z5
	aOJ = C3
	aOK = a8
	aOL = C3
	aOM = C3
	goto gy
gz:
	z4 = 1091
	z5 = 1
	goto aW
gA:
	z3 = 0
	aOV = z3
	aOW = aOE
	aOX = aOF
	aOY = z3
	aOZ = z3
	aO0 = a8
	aO1 = z3
	aO2 = z3
	aO3 = acN
	goto gw
gB:
	z4 = 1117
	z5 = 1
	goto aW
gC:
	r = aOw
	s = aOx
	t = aOy
	u = aOz
	v = cQ
	q = aD
	w = aOA
	x = aOB
	y = aOC
	z = aOD
	A = ia
	goto b
aX:
	z2 = 0
	aOw = zZ
	aOx = z2
	aOy = z2
	aOz = z2
	aOA = z2
	aOB = z0
	aOC = z2
	aOD = z1
	goto gC
gD:
	zZ = 1256
	z0 = aOu
	z1 = aOv
	goto aX
ar:
	aOw = n9
	aOx = oa
	aOy = ob
	aOz = oc
	aOA = od
	aOB = 0
	aOC = oe
	aOD = of
	goto gC
al:
	n9 = js
	oa = 0
	ob = jt
	oc = ju
	od = jv
	oe = jw
	of = jx
	goto ar
i:
	Jg = 0
	js = 1256
	jt = Jg
	ju = Q
	jv = Jg
	jw = Jg
	jx = aA
	goto al
k:
	Jf = 0
	js = 1292
	jt = Jf
	ju = U
	jv = Jf
	jw = Jf
	jx = aA
	goto al
gE:
	n9 = aOq
	oa = bf
	ob = aOr
	oc = U
	od = aOs
	oe = aOt
	of = aA
	goto ar
gF:
	aOp = 0
	aOq = aOn
	aOr = aOo
	aOs = aOp
	aOt = aOp
	goto gE
aY:
	aOn = zY
	aOo = 0
	goto gF
bz:
	Je = 0
	n9 = C2
	oa = bf
	ob = Je
	oc = U
	od = Je
	oe = Je
	of = aA
	goto ar
gG:
	C1 = 0
	n9 = 1362
	oa = ib
	ob = C1
	oc = C1
	od = C1
	oe = C1
	of = aA
	goto ar
cs:
	Jd = 0
	js = 1389
	jt = Jd
	ju = eZ
	jv = Jd
	jw = Jd
	jx = aA
	goto al
aZ:
	C0 = 0
	n9 = 1399
	oa = cR
	ob = C0
	oc = C0
	od = C0
	oe = C0
	of = aA
	goto ar
as:
	aOm = 0
	e = n1
	d = b
	o = n2
	p = E
	f = n3
	g = n4
	h = n5
	i = n6
	j = n7
	k = n8
	l = aOm
	n = aOm
	goto a
D:
	aOl = 0
	n1 = a0
	n2 = a1
	n3 = aOl
	n4 = a2
	n5 = aOl
	n6 = a3
	n7 = a4
	n8 = a5
	goto as
gH:
	CZ = 0
	a0 = CZ
	a1 = aOj
	a2 = CZ
	a3 = CZ
	a4 = CZ
	a5 = aOk
	goto D
gI:
	aOj = 1427
	aOk = C
	goto gH
K:
	n0 = 0
	e = n0
	d = b
	o = 1427
	p = E
	f = n0
	g = n0
	h = n0
	i = n0
	j = n0
	k = C
	l = aG
	n = n0
	goto a
bA:
	aOi = 0
	e = CQ
	d = b
	o = CR
	p = CS
	f = aOi
	g = CT
	h = CU
	i = CV
	j = CW
	k = CX
	l = aOi
	n = CY
	goto a
gJ:
	CQ = aOa
	CR = aOb
	CS = aOc
	CT = aOd
	CU = 0
	CV = aOe
	CW = aOf
	CX = aOg
	CY = aOh
	goto bA
L:
	CP = 0
	aOa = CP
	aOb = bT
	aOc = bU
	aOd = CP
	aOe = CP
	aOf = CP
	aOg = bV
	aOh = bW
	goto gJ
ct:
	zX = 0
	CQ = zX
	CR = Jb
	CS = E
	CT = zX
	CU = zX
	CV = zX
	CW = zX
	CX = C
	CY = Jc
	goto bA
gK:
	n1 = aN4
	n2 = aN5
	n3 = 0
	n4 = aN6
	n5 = aN7
	n6 = aN8
	n7 = aN9
	n8 = C
	goto as
cu:
	Ja = 0
	aN4 = Ja
	aN5 = I7
	aN6 = Ja
	aN7 = Ja
	aN8 = I8
	aN9 = I9
	goto gK
gL:
	I7 = aN2
	I8 = aN3
	I9 = 0
	goto cu
bB:
	bT = CO
	bU = E
	bV = C
	bW = 0
	goto L
aD:
	CN = 0
	DC = sT
	DD = CN
	DE = CN
	DF = sU
	DG = sV
	DH = CN
	DI = CN
	DJ = sW
	goto bn
gM:
	I6 = 0
	e = aNX
	d = b
	o = aNY
	p = E
	f = I6
	g = aNZ
	h = I6
	i = aN0
	j = aN1
	k = C
	l = aB
	n = I6
	goto a
M:
	CM = 0
	aNX = CM
	aNY = 1449
	aNZ = CM
	aN0 = CM
	aN1 = CM
	goto gM
cv:
	e = I0
	d = b
	o = I1
	p = E
	f = 0
	g = I2
	h = I3
	i = I4
	j = bP
	k = C
	l = aB
	n = I5
	goto a
gN:
	CL = 0
	I0 = CL
	I1 = aNW
	I2 = CL
	I3 = CL
	I4 = CL
	I5 = FQ
	goto cv
gO:
	IZ = 0
	aNX = IZ
	aNY = aNV
	aNZ = IZ
	aN0 = IZ
	aN1 = bP
	goto gM
cw:
	nZ = 0
	e = nZ
	d = b
	o = 1499
	p = E
	f = nZ
	g = nZ
	h = nZ
	i = nZ
	j = nZ
	k = C
	l = e1
	n = nZ
	goto a
cx:
	IY = 0
	a0 = IY
	a1 = 1530
	a2 = IY
	a3 = IY
	a4 = e3
	a5 = C
	goto D
cy:
	nY = 0
	e = nY
	d = b
	o = 1533
	p = E
	f = nY
	g = nY
	h = nY
	i = nY
	j = nY
	k = C
	l = e5
	n = nY
	goto a
gP:
	IX = 0
	a0 = IX
	a1 = 1426
	a2 = IX
	a3 = IX
	a4 = id
	a5 = C
	goto D
f:
	IW = 0
	a0 = IW
	a1 = 1540
	a2 = IW
	a3 = IW
	a4 = G
	a5 = c
	goto D
aE:
	IV = 0
	a0 = IV
	a1 = 1540
	a2 = IV
	a3 = IV
	a4 = G
	a5 = c
	goto D
bC:
	sS = 0
	e = sS
	d = b
	o = CI
	p = E
	f = sS
	g = sS
	h = sS
	i = CJ
	j = sS
	k = c
	l = sS
	n = CK
	goto a
cz:
	CI = IT
	CJ = IU
	CK = 0
	goto bC
gQ:
	dp = 0
	if IR == dp {
		e = dp
		d = b
		o = IN
		p = E
		f = IO
		g = dp
		h = dp
		i = dp
		j = IP
		k = IQ
		l = IS
		n = dp
		goto a
	}
	r = IN
	s = IO
	t = dp
	u = IP
	v = IQ
	q = IR
	w = dp
	x = dp
	y = dp
	z = dp
	A = IS
	goto b
aF:
	IN = sN
	IO = sO
	IP = 0
	IQ = sP
	IR = sQ
	IS = sR
	goto gQ
ad:
	CH = 0
	a0 = CH
	a1 = gu
	a2 = CH
	a3 = CH
	a4 = CH
	a5 = gv
	goto D
g:
	sM = 0
	n1 = sM
	n2 = Y
	n3 = sM
	n4 = sM
	n5 = sM
	n6 = sM
	n7 = sM
	n8 = c
	goto as
a0:
	zW = 0
	e = zR
	d = b
	o = zS
	p = E
	f = zW
	g = zW
	h = zW
	i = zT
	j = zW
	k = zU
	l = zV
	n = zW
	goto a
gR:
	aNU = 0
	zR = aNU
	zS = aNS
	zT = aNT
	zU = c
	zV = aNU
	goto a0
gS:
	IM = 0
	a0 = IM
	a1 = 1593
	a2 = IM
	a3 = IM
	a4 = dL
	a5 = c
	goto D
a1:
	sL = 0
	e = sL
	d = b
	o = 1593
	p = E
	f = sL
	g = sL
	h = sL
	i = sL
	j = dL
	k = c
	l = sL
	n = cu
	goto a
bD:
	nX = 0
	e = nX
	d = b
	o = 1663
	p = E
	f = nX
	g = nX
	h = nX
	i = nX
	j = nX
	k = c
	l = nX
	n = dM
	goto a
cA:
	nW = 0
	e = nW
	d = b
	o = 1688
	p = E
	f = nW
	g = nW
	h = nW
	i = nW
	j = nW
	k = c
	l = nW
	n = e8
	goto a
cB:
	CG = 0
	Dv = 1702
	Dw = CG
	Dx = CG
	Dy = c
	Dz = cS
	DA = CG
	DB = CG
	goto bo
gT:
	nV = 0
	e = nV
	d = b
	o = 1539
	p = E
	f = nV
	g = nV
	h = nV
	i = nV
	j = nV
	k = c
	l = nV
	n = ig
	goto a
a2:
	jr = 0
	e = jr
	d = b
	o = 1718
	p = E
	f = jr
	g = jr
	h = jr
	i = jr
	j = jr
	k = cT
	l = jr
	n = jr
	goto a
cC:
	sK = 0
	ce = sK
	cf = b
	cg = 1733
	ch = E
	ci = sK
	cj = sK
	ck = sK
	cl = sK
	cm = sK
	cn = fb
	goto R
a3:
	jq = 0
	e = jq
	d = b
	o = 1738
	p = E
	f = jq
	g = jq
	h = jq
	i = jq
	j = jq
	k = cU
	l = jq
	n = jq
	goto a
bE:
	aNR = 0
	bE = CA
	bF = CB
	bG = CC
	bH = aNR
	bI = CD
	bJ = aNR
	bK = CE
	bL = CF
	goto G
at:
	Cz = 0
	CA = Cz
	CB = nU
	CC = E
	CD = Cz
	CE = Cz
	CF = Cz
	goto bE
bF:
	aNQ = 0
	ce = Cu
	cf = b
	cg = Cv
	ch = E
	ci = aNQ
	cj = Cw
	ck = aNQ
	cl = Cx
	cm = Cy
	cn = F
	goto R
am:
	Ct = 0
	Cu = Ct
	Cv = jp
	Cw = Ct
	Cx = Ct
	Cy = Ct
	goto bF
cD:
	nT = 0
	e = nT
	d = b
	o = 1748
	p = E
	f = nT
	g = nT
	h = nT
	i = nT
	j = nT
	k = fc
	l = nT
	n = F
	goto a
gU:
	IL = 0
	Cu = IL
	Cv = 1752
	Cw = IL
	Cx = IL
	Cy = il
	goto bF
gV:
	nS = 0
	e = nS
	d = b
	o = 1758
	p = E
	f = nS
	g = nS
	h = nS
	i = nS
	j = nS
	k = nS
	l = im
	n = F
	goto a
gW:
	sJ = 0
	Aw = aNO
	Ax = sJ
	Ay = sJ
	Az = sJ
	AA = aNP
	AB = sJ
	AC = F
	AD = sJ
	AE = sJ
	goto bl
gX:
	IK = 0
	Cu = IK
	Cv = 1770
	Cw = IK
	Cx = IK
	Cy = in
	goto bF
gY:
	nR = 0
	e = nR
	d = b
	o = 1774
	p = E
	f = nR
	g = nR
	h = nR
	i = nR
	j = nR
	k = nR
	l = io
	n = F
	goto a
gZ:
	IJ = 0
	Cu = IJ
	Cv = 1782
	Cw = IJ
	Cx = IJ
	Cy = ip
	goto bF
cE:
	nQ = 0
	e = nQ
	d = b
	o = 1786
	p = E
	f = nQ
	g = nQ
	h = nQ
	i = nQ
	j = nQ
	k = ff
	l = nQ
	n = F
	goto a
g0:
	aNN = 0
	Aw = aNI
	Ax = aNN
	Ay = aNJ
	Az = aNK
	AA = fh
	AB = aNL
	AC = dN
	AD = aNM
	AE = aNN
	goto bl
cF:
	jo = 0
	e = jo
	d = b
	o = 1793
	p = E
	f = jo
	g = jo
	h = jo
	i = jo
	j = jo
	k = jo
	l = fi
	n = jo
	goto a
g1:
	gu = 1801
	gv = aK
	goto ad
bG:
	nP = 0
	e = nP
	d = b
	o = 1801
	p = E
	f = nP
	g = nP
	h = nP
	i = nP
	j = nP
	k = aK
	l = dO
	n = nP
	goto a
g2:
	nO = 0
	e = nO
	d = b
	o = GC
	p = E
	f = nO
	g = nO
	h = nO
	i = nO
	j = nO
	k = aK
	l = dP
	n = nO
	goto a
ae:
	sI = 0
	r = 1810
	s = sI
	t = sI
	u = D
	v = K
	q = H
	w = sI
	x = sI
	y = sI
	z = sI
	A = bQ
	goto b
aG:
	aNH = 0
	DC = sF
	DD = sG
	DE = D
	DF = K
	DG = H
	DH = aNH
	DI = aNH
	DJ = sH
	goto bn
a4:
	aNG = 0
	sF = zQ
	sG = aNG
	sH = aNG
	goto aG
g3:
	II = 0
	Dv = aNF
	Dw = II
	Dx = D
	Dy = K
	Dz = H
	DA = II
	DB = II
	goto bo
g4:
	aNE = 0
	r = aNv
	s = aNE
	t = aNw
	u = aNx
	v = aNy
	q = aNz
	w = aNA
	x = aNB
	y = aNC
	z = aND
	A = aNE
	goto b
cG:
	IH = 0
	aNv = IE
	aNw = IF
	aNx = D
	aNy = K
	aNz = H
	aNA = IH
	aNB = IG
	aNC = IH
	aND = IH
	goto g4
g5:
	IE = aNt
	IF = aNu
	IG = 0
	goto cG
g6:
	sE = 0
	r = 1832
	s = sE
	t = sE
	u = D
	v = K
	q = H
	w = sE
	x = sE
	y = sE
	z = sE
	A = iB
	goto b
cH:
	sD = 0
	r = 1865
	s = sD
	t = sD
	u = D
	v = K
	q = H
	w = sD
	x = fk
	y = sD
	z = sD
	A = sD
	goto b
af:
	ID = 0
	DC = gs
	DD = ID
	DE = D
	DF = K
	DG = H
	DH = ID
	DI = ID
	DJ = gt
	goto bn
g7:
	sC = 0
	r = 1878
	s = sC
	t = sC
	u = D
	v = K
	q = H
	w = sC
	x = sC
	y = sC
	z = sC
	A = iC
	goto b
cI:
	sB = 0
	r = 1910
	s = sB
	t = sB
	u = D
	v = K
	q = H
	w = sB
	x = fn
	y = sB
	z = sB
	A = sB
	goto b
cJ:
	sA = 0
	r = 1985
	s = sA
	t = sA
	u = D
	v = K
	q = H
	w = sA
	x = sA
	y = sA
	z = sA
	A = fp
	goto b
cK:
	sz = 0
	r = 2006
	s = sz
	t = sz
	u = D
	v = K
	q = H
	w = sz
	x = fr
	y = sz
	z = sz
	A = sz
	goto b
cL:
	sy = 0
	r = 2058
	s = sy
	t = sy
	u = D
	v = K
	q = H
	w = sy
	x = sy
	y = sy
	z = sy
	A = ft
	goto b
a5:
	sx = 0
	r = 2091
	s = sx
	t = sx
	u = D
	v = K
	q = H
	w = sx
	x = cW
	y = sx
	z = sx
	A = sx
	goto b
a6:
	sw = 0
	r = 2096
	s = sw
	t = sw
	u = D
	v = K
	q = H
	w = sw
	x = sw
	y = sw
	z = sw
	A = cX
	goto b
g8:
	sv = 0
	r = 2134
	s = sv
	t = sv
	u = D
	v = K
	q = H
	w = sv
	x = iD
	y = sv
	z = sv
	A = sv
	goto b
bH:
	su = 0
	r = 2143
	s = su
	t = su
	u = D
	v = K
	q = H
	w = su
	x = su
	y = su
	z = su
	A = dQ
	goto b
g9:
	bM = 2155
	bN = dR
	goto J
cM:
	jn = 0
	e = jn
	d = b
	o = 2163
	p = 1
	f = jn
	g = jn
	h = jn
	i = jn
	j = jn
	k = fA
	l = jn
	n = jn
	goto a
ha:
	bM = 2193
	bN = dS
	goto J
cN:
	jm = 0
	e = jm
	d = b
	o = 2201
	p = 1
	f = jm
	g = jm
	h = jm
	i = jm
	j = jm
	k = fB
	l = jm
	n = jm
	goto a
hb:
	bM = 2215
	bN = dT
	goto J
cO:
	jl = 0
	e = jl
	d = b
	o = 2226
	p = 1
	f = jl
	g = jl
	h = jl
	i = jl
	j = jl
	k = fC
	l = jl
	n = jl
	goto a
cP:
	bM = 2236
	bN = cY
	goto J
cQ:
	jk = 0
	e = jk
	d = b
	o = 2244
	p = 1
	f = jk
	g = jk
	h = jk
	i = jk
	j = jk
	k = fD
	l = jk
	n = jk
	goto a
hc:
	bM = 2250
	bN = dU
	goto J
bI:
	jj = 0
	e = jj
	d = b
	o = 2254
	p = 1
	f = jj
	g = jj
	h = jj
	i = jj
	j = jj
	k = dV
	l = jj
	n = jj
	goto a
S:
	r = cA
	s = cB
	t = cC
	u = aC
	v = bg
	q = aL
	w = cD
	x = I
	y = cE
	z = cF
	A = 0
	goto b
a7:
	zP = 0
	r = 2273
	s = zP
	t = zP
	u = aC
	v = bg
	q = aL
	w = zP
	x = I
	y = zP
	z = zP
	A = cZ
	goto b
X:
	zO = 0
	cA = eo
	cB = zO
	cC = zO
	cD = zO
	cE = zO
	cF = zO
	goto S
cR:
	Cs = 0
	cA = 2295
	cB = fE
	cC = Cs
	cD = Cs
	cE = Cs
	cF = Cs
	goto S
hd:
	zN = 0
	r = 2304
	s = zN
	t = zN
	u = aC
	v = bg
	q = aL
	w = zN
	x = I
	y = zN
	z = zN
	A = iV
	goto b
cS:
	Cr = 0
	cA = 2308
	cB = fH
	cC = Cr
	cD = Cr
	cE = Cr
	cF = Cr
	goto S
cT:
	zM = 0
	r = 2313
	s = zM
	t = zM
	u = aC
	v = bg
	q = aL
	w = zM
	x = I
	y = zM
	z = zM
	A = fJ
	goto b
bJ:
	Cq = 0
	cA = 2319
	cB = dX
	cC = Cq
	cD = Cq
	cE = Cq
	cF = Cq
	goto S
cU:
	zL = 0
	r = 2350
	s = zL
	t = zL
	u = aC
	v = bg
	q = aL
	w = zL
	x = I
	y = zL
	z = zL
	A = fM
	goto b
cV:
	Cp = 0
	cA = 2362
	cB = fO
	cC = Cp
	cD = Cp
	cE = Cp
	cF = Cp
	goto S
cW:
	zK = 0
	r = 2377
	s = zK
	t = zK
	u = aC
	v = bg
	q = aL
	w = zK
	x = I
	y = zK
	z = zK
	A = fQ
	goto b
a8:
	Co = 0
	cA = 2381
	cB = c0
	cC = Co
	cD = Co
	cE = Co
	cF = Co
	goto S
cX:
	IC = 0
	CA = IC
	CB = 2396
	CC = 1
	CD = IC
	CE = IC
	CF = fT
	goto bE
he:
	bM = 2413
	bN = dY
	goto J
au:
	e = nH
	d = b
	o = nI
	p = nJ
	f = nK
	g = nL
	h = nM
	i = nN
	j = a9
	k = 0
	l = af
	n = aH
	goto a
av:
	zJ = 0
	nH = zJ
	nI = nF
	nJ = nG
	nK = zJ
	nL = zJ
	nM = zJ
	nN = zJ
	goto au
hf:
	st = 0
	r = 2424
	s = st
	t = st
	u = a9
	v = st
	q = c1
	w = st
	x = aH
	y = st
	z = st
	A = af
	goto b
a9:
	zI = 0
	r = 2424
	s = zI
	t = zI
	u = a9
	v = b2
	q = c1
	w = zI
	x = aH
	y = zI
	z = zI
	A = af
	goto b
cY:
	Cn = 0
	nH = Cn
	nI = 2442
	nJ = 1
	nK = fU
	nL = Cn
	nM = Cn
	nN = Cn
	goto au
bK:
	zH = 0
	e = zH
	d = b
	o = 2445
	p = 1
	f = zH
	g = zH
	h = zH
	i = zH
	j = a9
	k = d0
	l = af
	n = aH
	goto a
bL:
	Cm = 0
	nH = Cm
	nI = 2461
	nJ = 1
	nK = d1
	nL = Cm
	nM = Cm
	nN = Cm
	goto au
ba:
	zG = 0
	e = zG
	d = b
	o = 2471
	p = 1
	f = zG
	g = zG
	h = zG
	i = zG
	j = a9
	k = c2
	l = af
	n = aH
	goto a
bM:
	Cl = 0
	nH = Cl
	nI = 2475
	nJ = 1
	nK = d2
	nL = Cl
	nM = Cl
	nN = Cl
	goto au
hg:
	e = aNl
	d = b
	o = aNm
	p = aNn
	f = aNo
	g = aNp
	h = aNq
	i = aNr
	j = bD
	k = 0
	l = c3
	n = aNs
	goto a
Y:
	e = eg
	d = b
	o = eh
	p = ei
	f = ej
	g = ek
	h = el
	i = em
	j = en
	k = ak
	l = c3
	n = f0
	goto a
aw:
	aNk = 0
	eg = nz
	eh = nA
	ei = nB
	ej = aNk
	ek = nC
	el = aNk
	em = nD
	en = nE
	goto Y
hh:
	aNj = 0
	eg = aNd
	eh = aNe
	ei = aNf
	ej = aNj
	ek = aNg
	el = aNj
	em = aNh
	en = aNi
	goto Y
ag:
	Ck = 0
	aNd = Ck
	aNe = gq
	aNf = gr
	aNg = Ck
	aNh = Ck
	aNi = Ck
	goto hh
cZ:
	IB = 0
	nz = IB
	nA = 2480
	nB = 1
	nC = IB
	nD = IB
	nE = c4
	goto aw
bN:
	Cj = 0
	eg = Cj
	eh = 2480
	ei = 1
	ej = c5
	ek = Cj
	el = Cj
	em = Cj
	en = c4
	goto Y
bO:
	r = Cb
	s = Cc
	t = Cd
	u = Ce
	v = ak
	q = Cf
	w = Cg
	x = f0
	y = Ch
	z = Ci
	A = c3
	goto b
c0:
	Cb = Iu
	Cc = 0
	Cd = Iv
	Ce = Iw
	Cf = Ix
	Cg = Iy
	Ch = Iz
	Ci = IA
	goto bO
hi:
	zF = 0
	Iu = aNb
	Iv = zF
	Iw = zF
	Ix = aNc
	Iy = zF
	Iz = zF
	IA = zF
	goto c0
hj:
	zE = 0
	Iu = 2499
	Iv = zE
	Iw = zE
	Ix = c6
	Iy = zE
	Iz = zE
	IA = zE
	goto c0
bb:
	zD = 0
	Cb = 2499
	Cc = b3
	Cd = zD
	Ce = zD
	Cf = c6
	Cg = zD
	Ch = zD
	Ci = zD
	goto bO
c1:
	It = 0
	nz = It
	nA = 2516
	nB = 1
	nC = It
	nD = It
	nE = f1
	goto aw
bP:
	zC = 0
	eg = zC
	eh = 2520
	ei = 1
	ej = d5
	ek = zC
	el = zC
	em = zC
	en = zC
	goto Y
bQ:
	Is = 0
	nz = Is
	nA = 2524
	nB = 1
	nC = Is
	nD = Is
	nE = d6
	goto aw
bc:
	zB = 0
	eg = zB
	eh = 2547
	ei = 1
	ej = c7
	ek = zB
	el = zB
	em = zB
	en = zB
	goto Y
bR:
	Ir = 0
	nz = Ir
	nA = 2589
	nB = 1
	nC = Ir
	nD = Ir
	nE = d7
	goto aw
hk:
	gq = 2595
	gr = 1
	goto ag
ax:
	Ca = 0
	Iu = 2595
	Iv = Ca
	Iw = Ca
	Ix = iZ
	Iy = Ca
	Iz = Ca
	IA = bR
	goto c0
hl:
	e = aM2
	d = b
	o = aM3
	p = aM4
	f = aM5
	g = aM6
	h = aM7
	i = aM8
	j = aM9
	k = cc
	l = bS
	n = aNa
	goto a
hm:
	aM2 = aMU
	aM3 = aMV
	aM4 = aMW
	aM5 = aMX
	aM6 = aMY
	aM7 = aMZ
	aM8 = aM0
	aM9 = aM1
	aNa = c8
	goto hl
an:
	e = jc
	d = b
	o = jd
	p = je
	f = B
	g = jf
	h = jg
	i = jh
	j = ji
	k = cc
	l = d8
	n = c8
	goto a
B:
	aMT = 0
	jc = aM
	jd = aN
	je = aO
	jf = aP
	jg = aMT
	jh = aQ
	ji = aMT
	goto an
hn:
	aM = aMP
	aN = aMQ
	aO = aMR
	aP = 0
	aQ = aMS
	goto B
j:
	aMO = 0
	aMP = aMO
	aMQ = ag
	aMR = ah
	aMS = aMO
	goto hn
T:
	r = di
	s = B
	t = dj
	u = dk
	v = cc
	q = dl
	w = dm
	x = c8
	y = dn
	z = do
	A = d8
	goto b
c2:
	di = Il
	dj = Im
	dk = In
	dl = Io
	dm = Ip
	dn = Iq
	do = 0
	goto T
m:
	Il = am
	Im = an
	In = 0
	Io = ao
	Ip = ap
	Iq = aq
	goto c2
c3:
	am = Ih
	an = Ii
	ao = Ij
	ap = Ik
	aq = 0
	goto m
e:
	aMN = 0
	Ih = S
	Ii = aMN
	Ij = T
	Ik = aMN
	goto c3
z:
	S = 2662
	T = al
	goto e
ho:
	Ih = aML
	Ii = aMM
	Ij = al
	Ik = aZ
	goto c3
ay:
	aML = ny
	aMM = 0
	goto ho
az:
	jc = ns
	jd = nt
	je = nu
	jf = nv
	jg = 0
	jh = nw
	ji = nx
	goto an
ao:
	ns = i7
	nt = i8
	nu = i9
	nv = ja
	nw = jb
	nx = 0
	goto az
hp:
	i7 = aMH
	i8 = aMI
	i9 = aMJ
	ja = 0
	jb = aMK
	goto ao
hq:
	aMH = i2
	aMI = 2977
	aMJ = 1
	aMK = 0
	goto hp
c4:
	Ig = 0
	jc = Ig
	jd = 2990
	je = 1
	jf = Ig
	jg = f8
	jh = Ig
	ji = nn
	goto an
c5:
	If = 0
	ns = If
	nt = 3016
	nu = 1
	nv = If
	nw = If
	nx = gb
	goto az
c6:
	S = 3045
	T = c9
	goto e
aA:
	Ie = 0
	ns = Ie
	nt = 3063
	nu = 1
	nv = Ie
	nw = Ie
	nx = cd
	goto az
bS:
	S = 3080
	T = cv
	goto e
c7:
	Id = 0
	ns = Id
	nt = 3089
	nu = 1
	nv = Id
	nw = Id
	nx = cw
	goto az
bd:
	Ic = 0
	Il = 3089
	Im = Ic
	In = cw
	Io = b4
	Ip = Ic
	Iq = Ic
	goto c2
be:
	aMG = 0
	i7 = aMG
	i8 = 3178
	i9 = 1
	ja = dc
	jb = aMG
	goto ao
bT:
	S = 3295
	T = cx
	goto e
c8:
	aMF = 0
	i7 = aMF
	i8 = 3305
	i9 = 1
	ja = ge
	jb = aMF
	goto ao
c9:
	aME = 0
	i7 = aME
	i8 = 3323
	i9 = 1
	ja = gi
	jb = aME
	goto ao
da:
	S = 3373
	T = dd
	goto e
aH:
	aMD = 0
	i7 = aMD
	i8 = 3382
	i9 = 1
	ja = cy
	jb = aMD
	goto ao
l:
	S = 3401
	T = R
	goto e
bf:
	aMC = 0
	am = zA
	an = aMC
	ao = R
	ap = aMC
	aq = ba
	goto m
hr:
	am = aMA
	an = aMB
	ao = R
	ap = 0
	aq = ba
	goto m
bU:
	aMA = B9
	aMB = 0
	goto hr
n:
	aMz = 0
	i7 = aMz
	i8 = 3515
	i9 = 1
	ja = V
	jb = aMz
	goto ao
aI:
	aMy = 0
	am = ss
	an = aMy
	ao = bb
	ap = aMy
	aq = V
	goto m
hs:
	S = 3603
	T = de
	goto e
bg:
	aMx = 0
	am = 3603
	an = aMx
	ao = de
	ap = aMx
	aq = b5
	goto m
ht:
	Ib = 0
	ns = Ib
	nt = 3625
	nu = 1
	nv = Ib
	nw = Ib
	nx = ed
	goto az
bh:
	aMw = 0
	ns = aMw
	nt = 3625
	nu = 1
	nv = cz
	nw = aMw
	nx = ed
	goto az
db:
	S = 3692
	T = dh
	goto e
O:
	aMv = 0
	i7 = aMv
	i8 = 3701
	i9 = 1
	ja = aw
	jb = aMv
	goto ao
hu:
	am = aMt
	an = aMu
	ao = bi
	ap = 0
	aq = aw
	goto m
dc:
	aMt = Ia
	aMu = 0
	goto hu
p:
	S = 3916
	T = Z
	goto e
hv:
	am = aMr
	an = aMs
	ao = Z
	ap = 0
	aq = bj
	goto m
aJ:
	aMr = sr
	aMs = 0
	goto hv
U:
	aMq = 0
	i7 = aMq
	i8 = 4319
	i9 = 1
	ja = W
	jb = aMq
	goto ao
H:
	aMp = 0
	aM = aMp
	aN = 4319
	aO = 1
	aP = W
	aQ = aMp
	goto B
hw:
	am = aMn
	an = aMo
	ao = bk
	ap = 0
	aq = W
	goto m
aK:
	aMn = sq
	aMo = 0
	goto hw
q:
	S = 4727
	T = aa
	goto e
hx:
	am = aMl
	an = aMm
	ao = aa
	ap = 0
	aq = bl
	goto m
aL:
	aMl = sp
	aMm = 0
	goto hx
r:
	aMk = 0
	aM = aMk
	aN = 5135
	aO = 1
	aP = ab
	aQ = aMk
	goto B
hy:
	am = aMi
	an = aMj
	ao = bm
	ap = 0
	aq = ab
	goto m
aM:
	aMi = so
	aMj = 0
	goto hy
s:
	S = 5538
	T = ac
	goto e
hz:
	am = aMg
	an = aMh
	ao = ac
	ap = 0
	aq = bn
	goto m
aN:
	aMg = sn
	aMh = 0
	goto hz
t:
	aMf = 0
	aM = aMf
	aN = 5941
	aO = 1
	aP = ad
	aQ = aMf
	goto B
hA:
	am = aMd
	an = aMe
	ao = bo
	ap = 0
	aq = ad
	goto m
aO:
	aMd = sm
	aMe = 0
	goto hA
ah:
	S = 6349
	T = X
	goto e
E:
	S = 6349
	T = X
	goto e
hB:
	am = aMb
	an = aMc
	ao = X
	ap = 0
	aq = bp
	goto m
bV:
	aMb = B8
	aMc = 0
	goto hB
hC:
	B8 = 6395
	goto bV
hD:
	B8 = 6628
	goto bV
u:
	aMa = 0
	aM = aMa
	aN = 6757
	aO = 1
	aP = ae
	aQ = aMa
	goto B
hE:
	am = aL8
	an = aL9
	ao = bq
	ap = 0
	aq = ae
	goto m
bW:
	aL8 = B7
	aL9 = 0
	goto hE
hF:
	B7 = 6803
	goto bW
hG:
	B7 = 7036
	goto bW
hH:
	S = 7166
	T = i3
	goto e
hI:
	aL7 = 0
	aM = aL7
	aN = 7182
	aO = 1
	aP = i4
	aQ = aL7
	goto B
bX:
	S = 7198
	T = ef
	goto e
hJ:
	ag = 7217
	ah = 1
	goto j
hK:
	aL6 = 0
	jc = aL2
	jd = aL3
	je = aL4
	jf = aL6
	jg = aL6
	jh = aL5
	ji = sk
	goto an
dd:
	aL2 = gp
	aL3 = 7217
	aL4 = 1
	aL5 = 0
	goto hK
hL:
	As = 137
	At = 0
	Au = p8
	Av = p7
	goto aQ
hM:
	As = 70
	At = 0
	Au = pe
	Av = pd
	goto aQ
f5:
	As = 38
	At = 0
	Au = oS
	Av = oR
	goto aQ
r6:
	Om = 0
	On = m.G1
	aVF = *(*int32)(unsafe.Add(a, uint32(On)+uint32(_consts[1])))
	aVG = *(*int32)(unsafe.Add(a, uint32(On)+uint32(_consts[74])))
	aVH = m.Env.PyDict_SetItem(m, aVF, aVG, oT)
	a = m.M
	if !(Om <= aVH) {
		bX = 47
		bY = oT
		bZ = Om
		goto N
	}
	Oo = *(*int32)(unsafe.Add(a, uint32(oT)))
	if 1073741823 < Oo {
		goto hN
	}
	Op = Oo + -1
	*(*int32)(unsafe.Add(a, uint32(oT))) = Op
	if Op != 0 {
		goto hN
	}
	m.Env.X_Py_Dealloc(m, oT)
	a = m.M
hN:
	Oq = m.G1
	aVI = *(*int32)(unsafe.Add(a, uint32(Oq)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aVI
	aVJ = *(*int32)(unsafe.Add(a, uint32(Oq)+uint32(_consts[76])))
	j6 = Fn6202(m, aVJ, b+48, 1)
	a = m.M
	if j6 == 0 {
		ar = 48
		as = 0
		goto v
	}
	Or = 48
	aVK = m.G1
	Os = *(*int32)(unsafe.Add(a, uint32(aVK)+uint32(_consts[75])))
	oU = Fn6203(m, j6, Os)
	a = m.M
	if oU == 0 {
		aR = Or
		aS = j6
		goto A
	}
	aVL = m.G1
	aVM = *(*int32)(unsafe.Add(a, uint32(aVL)+uint32(_consts[1])))
	aVN = m.Env.PyDict_SetItem(m, aVM, Os, oU)
	a = m.M
	if !(0 <= aVN) {
		gI = 0
		r = Or
		s = gI
		t = gI
		u = gI
		v = oU
		q = j6
		w = gI
		x = gI
		y = gI
		z = gI
		A = gI
		goto b
	}
	Ot = *(*int32)(unsafe.Add(a, uint32(oU)))
	if 1073741823 < Ot {
		goto hO
	}
	Ou = Ot + -1
	*(*int32)(unsafe.Add(a, uint32(oU))) = Ou
	if Ou != 0 {
		goto hO
	}
	m.Env.X_Py_Dealloc(m, oU)
	a = m.M
hO:
	Ov = *(*int32)(unsafe.Add(a, uint32(j6)))
	if 1073741823 < Ov {
		goto hP
	}
	Ow = Ov + -1
	*(*int32)(unsafe.Add(a, uint32(j6))) = Ow
	if Ow != 0 {
		goto hP
	}
	m.Env.X_Py_Dealloc(m, j6)
	a = m.M
hP:
	Ox = m.G1
	aVO = *(*int32)(unsafe.Add(a, uint32(Ox)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aVO
	aVP = *(*int32)(unsafe.Add(a, uint32(Ox)+uint32(_consts[78])))
	j7 = Fn6202(m, aVP, b+48, 1)
	a = m.M
	if j7 == 0 {
		ar = 49
		as = 0
		goto v
	}
	Oy = 49
	aVQ = m.G1
	Oz = *(*int32)(unsafe.Add(a, uint32(aVQ)+uint32(_consts[77])))
	oV = Fn6203(m, j7, Oz)
	a = m.M
	if oV == 0 {
		aR = Oy
		aS = j7
		goto A
	}
	aVR = m.G1
	aVS = *(*int32)(unsafe.Add(a, uint32(aVR)+uint32(_consts[1])))
	aVT = m.Env.PyDict_SetItem(m, aVS, Oz, oV)
	a = m.M
	if !(0 <= aVT) {
		gJ = 0
		r = Oy
		s = gJ
		t = gJ
		u = gJ
		v = oV
		q = j7
		w = gJ
		x = gJ
		y = gJ
		z = gJ
		A = gJ
		goto b
	}
	OA = *(*int32)(unsafe.Add(a, uint32(oV)))
	if 1073741823 < OA {
		goto hQ
	}
	OB = OA + -1
	*(*int32)(unsafe.Add(a, uint32(oV))) = OB
	if OB != 0 {
		goto hQ
	}
	m.Env.X_Py_Dealloc(m, oV)
	a = m.M
hQ:
	OC = *(*int32)(unsafe.Add(a, uint32(j7)))
	if 1073741823 < OC {
		goto hR
	}
	OD = OC + -1
	*(*int32)(unsafe.Add(a, uint32(j7))) = OD
	if OD != 0 {
		goto hR
	}
	m.Env.X_Py_Dealloc(m, j7)
	a = m.M
hR:
	OE = m.G1
	aVU = *(*int32)(unsafe.Add(a, uint32(OE)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aVU
	aVV = *(*int32)(unsafe.Add(a, uint32(OE)+uint32(_consts[80])))
	j8 = Fn6202(m, aVV, b+48, 1)
	a = m.M
	if j8 == 0 {
		ar = 50
		as = 0
		goto v
	}
	OF = 50
	aVW = m.G1
	OG = *(*int32)(unsafe.Add(a, uint32(aVW)+uint32(_consts[79])))
	oW = Fn6203(m, j8, OG)
	a = m.M
	if oW == 0 {
		aR = OF
		aS = j8
		goto A
	}
	aVX = m.G1
	aVY = *(*int32)(unsafe.Add(a, uint32(aVX)+uint32(_consts[1])))
	aVZ = m.Env.PyDict_SetItem(m, aVY, OG, oW)
	a = m.M
	if !(0 <= aVZ) {
		gK = 0
		r = OF
		s = gK
		t = gK
		u = gK
		v = oW
		q = j8
		w = gK
		x = gK
		y = gK
		z = gK
		A = gK
		goto b
	}
	OH = *(*int32)(unsafe.Add(a, uint32(oW)))
	if 1073741823 < OH {
		goto hS
	}
	OI = OH + -1
	*(*int32)(unsafe.Add(a, uint32(oW))) = OI
	if OI != 0 {
		goto hS
	}
	m.Env.X_Py_Dealloc(m, oW)
	a = m.M
hS:
	OJ = *(*int32)(unsafe.Add(a, uint32(j8)))
	if 1073741823 < OJ {
		goto hT
	}
	OK = OJ + -1
	*(*int32)(unsafe.Add(a, uint32(j8))) = OK
	if OK != 0 {
		goto hT
	}
	m.Env.X_Py_Dealloc(m, j8)
	a = m.M
hT:
	AV = m.G1
	cmC = *(*int64)(unsafe.Add(a, uint32(AV)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cmC
	aV0 = *(*int32)(unsafe.Add(a, uint32(AV)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aV0
	aV1 = *(*int32)(unsafe.Add(a, uint32(AV)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV1
	aV2 = *(*int32)(unsafe.Add(a, uint32(AV)+uint32(_consts[84])))
	bt = Fn6202(m, aV2, b+48, 4)
	a = m.M
	if bt == 0 {
		ar = 51
		as = 0
		goto v
	}
	AW = m.G1
	OL = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[83])))
	OM = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[82])))
	ON = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[85])))
	gL = 51
	OO = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[81])))
	oX = Fn6203(m, bt, OO)
	a = m.M
	if oX == 0 {
		aR = gL
		aS = bt
		goto A
	}
	OP = 0
	aV3 = m.G1
	aV4 = *(*int32)(unsafe.Add(a, uint32(aV3)+uint32(_consts[1])))
	aV5 = m.Env.PyDict_SetItem(m, aV4, OO, oX)
	a = m.M
	if !(OP <= aV5) {
		j9 = 0
		r = gL
		s = j9
		t = j9
		u = j9
		v = oX
		q = bt
		w = j9
		x = OP
		y = j9
		z = j9
		A = j9
		goto b
	}
	OQ = *(*int32)(unsafe.Add(a, uint32(oX)))
	if 1073741823 < OQ {
		goto hU
	}
	OR = OQ + -1
	*(*int32)(unsafe.Add(a, uint32(oX))) = OR
	if OR != 0 {
		goto hU
	}
	m.Env.X_Py_Dealloc(m, oX)
	a = m.M
hU:
	oY = Fn6203(m, bt, ON)
	a = m.M
	if oY == 0 {
		aR = gL
		aS = bt
		goto A
	}
	OS = 0
	aV6 = m.G1
	aV7 = *(*int32)(unsafe.Add(a, uint32(aV6)+uint32(_consts[1])))
	aV8 = m.Env.PyDict_SetItem(m, aV7, ON, oY)
	a = m.M
	if !(OS <= aV8) {
		ka = 0
		r = gL
		s = ka
		t = ka
		u = ka
		v = oY
		q = bt
		w = ka
		x = OS
		y = ka
		z = ka
		A = ka
		goto b
	}
	OT = *(*int32)(unsafe.Add(a, uint32(oY)))
	if 1073741823 < OT {
		goto hV
	}
	OU = OT + -1
	*(*int32)(unsafe.Add(a, uint32(oY))) = OU
	if OU != 0 {
		goto hV
	}
	m.Env.X_Py_Dealloc(m, oY)
	a = m.M
hV:
	oZ = Fn6203(m, bt, OM)
	a = m.M
	if oZ == 0 {
		aR = gL
		aS = bt
		goto A
	}
	OV = 0
	aV9 = m.G1
	aWa = *(*int32)(unsafe.Add(a, uint32(aV9)+uint32(_consts[1])))
	aWb = m.Env.PyDict_SetItem(m, aWa, OM, oZ)
	a = m.M
	if !(OV <= aWb) {
		kb = 0
		r = gL
		s = kb
		t = kb
		u = kb
		v = oZ
		q = bt
		w = kb
		x = OV
		y = kb
		z = kb
		A = kb
		goto b
	}
	OW = *(*int32)(unsafe.Add(a, uint32(oZ)))
	if 1073741823 < OW {
		goto hW
	}
	OX = OW + -1
	*(*int32)(unsafe.Add(a, uint32(oZ))) = OX
	if OX != 0 {
		goto hW
	}
	m.Env.X_Py_Dealloc(m, oZ)
	a = m.M
hW:
	o0 = Fn6203(m, bt, OL)
	a = m.M
	if o0 == 0 {
		aR = gL
		aS = bt
		goto A
	}
	aWc = m.G1
	aWd = *(*int32)(unsafe.Add(a, uint32(aWc)+uint32(_consts[1])))
	aWe = m.Env.PyDict_SetItem(m, aWd, OL, o0)
	a = m.M
	if !(0 <= aWe) {
		gM = 0
		r = gL
		s = gM
		t = gM
		u = gM
		v = o0
		q = bt
		w = gM
		x = gM
		y = gM
		z = gM
		A = gM
		goto b
	}
	OY = *(*int32)(unsafe.Add(a, uint32(o0)))
	if 1073741823 < OY {
		goto hX
	}
	OZ = OY + -1
	*(*int32)(unsafe.Add(a, uint32(o0))) = OZ
	if OZ != 0 {
		goto hX
	}
	m.Env.X_Py_Dealloc(m, o0)
	a = m.M
hX:
	O0 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < O0 {
		goto hY
	}
	O1 = O0 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = O1
	if O1 != 0 {
		goto hY
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
hY:
	AX = m.G1
	aWf = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aWf
	aWg = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aWg
	aWh = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aWh
	aWi = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[89])))
	b7 = Fn6202(m, aWi, b+48, 3)
	a = m.M
	if b7 == 0 {
		ar = 57
		as = 0
		goto v
	}
	EH = m.G1
	O2 = *(*int32)(unsafe.Add(a, uint32(EH)+uint32(_consts[88])))
	O3 = *(*int32)(unsafe.Add(a, uint32(EH)+uint32(_consts[87])))
	o1 = 57
	O4 = *(*int32)(unsafe.Add(a, uint32(EH)+uint32(_consts[86])))
	o2 = Fn6203(m, b7, O4)
	a = m.M
	if o2 == 0 {
		aR = o1
		aS = b7
		goto A
	}
	O5 = 0
	aWj = m.G1
	aWk = *(*int32)(unsafe.Add(a, uint32(aWj)+uint32(_consts[1])))
	aWl = m.Env.PyDict_SetItem(m, aWk, O4, o2)
	a = m.M
	if !(O5 <= aWl) {
		kc = 0
		r = o1
		s = kc
		t = kc
		u = kc
		v = o2
		q = b7
		w = kc
		x = O5
		y = kc
		z = kc
		A = kc
		goto b
	}
	O6 = *(*int32)(unsafe.Add(a, uint32(o2)))
	if 1073741823 < O6 {
		goto hZ
	}
	O7 = O6 + -1
	*(*int32)(unsafe.Add(a, uint32(o2))) = O7
	if O7 != 0 {
		goto hZ
	}
	m.Env.X_Py_Dealloc(m, o2)
	a = m.M
hZ:
	o3 = Fn6203(m, b7, O3)
	a = m.M
	if o3 == 0 {
		aR = o1
		aS = b7
		goto A
	}
	O8 = 0
	aWm = m.G1
	aWn = *(*int32)(unsafe.Add(a, uint32(aWm)+uint32(_consts[1])))
	aWo = m.Env.PyDict_SetItem(m, aWn, O3, o3)
	a = m.M
	if !(O8 <= aWo) {
		kd = 0
		r = o1
		s = kd
		t = kd
		u = kd
		v = o3
		q = b7
		w = kd
		x = O8
		y = kd
		z = kd
		A = kd
		goto b
	}
	O9 = *(*int32)(unsafe.Add(a, uint32(o3)))
	if 1073741823 < O9 {
		goto h0
	}
	Pa = O9 + -1
	*(*int32)(unsafe.Add(a, uint32(o3))) = Pa
	if Pa != 0 {
		goto h0
	}
	m.Env.X_Py_Dealloc(m, o3)
	a = m.M
h0:
	o4 = Fn6203(m, b7, O2)
	a = m.M
	if o4 == 0 {
		aR = o1
		aS = b7
		goto A
	}
	aWp = m.G1
	aWq = *(*int32)(unsafe.Add(a, uint32(aWp)+uint32(_consts[1])))
	aWr = m.Env.PyDict_SetItem(m, aWq, O2, o4)
	a = m.M
	if !(0 <= aWr) {
		gN = 0
		r = o1
		s = gN
		t = gN
		u = gN
		v = o4
		q = b7
		w = gN
		x = gN
		y = gN
		z = gN
		A = gN
		goto b
	}
	Pb = *(*int32)(unsafe.Add(a, uint32(o4)))
	if 1073741823 < Pb {
		goto h1
	}
	Pc = Pb + -1
	*(*int32)(unsafe.Add(a, uint32(o4))) = Pc
	if Pc != 0 {
		goto h1
	}
	m.Env.X_Py_Dealloc(m, o4)
	a = m.M
h1:
	Pd = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < Pd {
		goto h2
	}
	Pe = Pd + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = Pe
	if Pe != 0 {
		goto h2
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
h2:
	EI = m.G1
	aWs = *(*int32)(unsafe.Add(a, uint32(EI)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aWs
	aWt = *(*int32)(unsafe.Add(a, uint32(EI)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aWt
	aWu = *(*int32)(unsafe.Add(a, uint32(EI)+uint32(_consts[92])))
	ds = Fn6202(m, aWu, b+48, 2)
	a = m.M
	if ds == 0 {
		ar = 62
		as = 0
		goto v
	}
	Pf = m.G1
	Pg = *(*int32)(unsafe.Add(a, uint32(Pf)+uint32(_consts[91])))
	AY = 62
	Ph = *(*int32)(unsafe.Add(a, uint32(Pf)+uint32(_consts[90])))
	o5 = Fn6203(m, ds, Ph)
	a = m.M
	if o5 == 0 {
		ai = AY
		aj = ds
		goto h
	}
	Pi = 0
	aWv = m.G1
	aWw = *(*int32)(unsafe.Add(a, uint32(aWv)+uint32(_consts[1])))
	aWx = m.Env.PyDict_SetItem(m, aWw, Ph, o5)
	a = m.M
	if !(Pi <= aWx) {
		ke = 0
		r = AY
		s = ke
		t = ke
		u = ke
		v = o5
		q = ds
		w = ke
		x = Pi
		y = ke
		z = ke
		A = ke
		goto b
	}
	Pj = *(*int32)(unsafe.Add(a, uint32(o5)))
	if 1073741823 < Pj {
		goto h3
	}
	Pk = Pj + -1
	*(*int32)(unsafe.Add(a, uint32(o5))) = Pk
	if Pk != 0 {
		goto h3
	}
	m.Env.X_Py_Dealloc(m, o5)
	a = m.M
h3:
	o6 = Fn6203(m, ds, Pg)
	a = m.M
	if o6 == 0 {
		ai = AY
		aj = ds
		goto h
	}
	aWy = m.G1
	aWz = *(*int32)(unsafe.Add(a, uint32(aWy)+uint32(_consts[1])))
	aWA = m.Env.PyDict_SetItem(m, aWz, Pg, o6)
	a = m.M
	if !(0 <= aWA) {
		gO = 0
		r = AY
		s = gO
		t = gO
		u = gO
		v = o6
		q = ds
		w = gO
		x = gO
		y = gO
		z = gO
		A = gO
		goto b
	}
	Pl = *(*int32)(unsafe.Add(a, uint32(o6)))
	if 1073741823 < Pl {
		goto h4
	}
	Pm = Pl + -1
	*(*int32)(unsafe.Add(a, uint32(o6))) = Pm
	if Pm != 0 {
		goto h4
	}
	m.Env.X_Py_Dealloc(m, o6)
	a = m.M
h4:
	Pn = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < Pn {
		goto h5
	}
	Po = Pn + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = Po
	if Po != 0 {
		goto h5
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
h5:
	Pp = m.G1
	cmD = *(*int64)(unsafe.Add(a, uint32(Pp)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cmD
	aWB = *(*int32)(unsafe.Add(a, uint32(Pp)+uint32(_consts[94])))
	dt = Fn6202(m, aWB, b+48, 2)
	a = m.M
	if dt == 0 {
		ar = 63
		as = 0
		goto v
	}
	Pq = m.G1
	Pr = *(*int32)(unsafe.Add(a, uint32(Pq)+uint32(_consts[95])))
	AZ = 63
	Ps = *(*int32)(unsafe.Add(a, uint32(Pq)+uint32(_consts[93])))
	o7 = Fn6203(m, dt, Ps)
	a = m.M
	if o7 == 0 {
		ai = AZ
		aj = dt
		goto h
	}
	Pt = 0
	aWC = m.G1
	aWD = *(*int32)(unsafe.Add(a, uint32(aWC)+uint32(_consts[1])))
	aWE = m.Env.PyDict_SetItem(m, aWD, Ps, o7)
	a = m.M
	if !(Pt <= aWE) {
		kf = 0
		r = AZ
		s = kf
		t = kf
		u = kf
		v = o7
		q = dt
		w = kf
		x = Pt
		y = kf
		z = kf
		A = kf
		goto b
	}
	Pu = *(*int32)(unsafe.Add(a, uint32(o7)))
	if 1073741823 < Pu {
		goto h6
	}
	Pv = Pu + -1
	*(*int32)(unsafe.Add(a, uint32(o7))) = Pv
	if Pv != 0 {
		goto h6
	}
	m.Env.X_Py_Dealloc(m, o7)
	a = m.M
h6:
	o8 = Fn6203(m, dt, Pr)
	a = m.M
	if o8 == 0 {
		ai = AZ
		aj = dt
		goto h
	}
	aWF = m.G1
	aWG = *(*int32)(unsafe.Add(a, uint32(aWF)+uint32(_consts[1])))
	aWH = m.Env.PyDict_SetItem(m, aWG, Pr, o8)
	a = m.M
	if !(0 <= aWH) {
		gP = 0
		r = AZ
		s = gP
		t = gP
		u = gP
		v = o8
		q = dt
		w = gP
		x = gP
		y = gP
		z = gP
		A = gP
		goto b
	}
	Pw = *(*int32)(unsafe.Add(a, uint32(o8)))
	if 1073741823 < Pw {
		goto h7
	}
	Px = Pw + -1
	*(*int32)(unsafe.Add(a, uint32(o8))) = Px
	if Px != 0 {
		goto h7
	}
	m.Env.X_Py_Dealloc(m, o8)
	a = m.M
h7:
	Py = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < Py {
		goto h8
	}
	Pz = Py + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = Pz
	if Pz != 0 {
		goto h8
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
h8:
	to = m.G1
	aWI = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aWI
	aWJ = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aWJ
	aWK = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aWK
	aWL = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aWL
	aWM = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[100])))
	bu = Fn6202(m, aWM, b+48, 4)
	a = m.M
	if bu == 0 {
		ar = 64
		as = 0
		goto v
	}
	A0 = m.G1
	PA = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[99])))
	PB = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[98])))
	PC = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[97])))
	gQ = 64
	PD = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[96])))
	o9 = Fn6203(m, bu, PD)
	a = m.M
	if o9 == 0 {
		ai = gQ
		aj = bu
		goto h
	}
	PE = 0
	aWN = m.G1
	aWO = *(*int32)(unsafe.Add(a, uint32(aWN)+uint32(_consts[1])))
	aWP = m.Env.PyDict_SetItem(m, aWO, PD, o9)
	a = m.M
	if !(PE <= aWP) {
		kg = 0
		r = gQ
		s = kg
		t = kg
		u = kg
		v = o9
		q = bu
		w = kg
		x = PE
		y = kg
		z = kg
		A = kg
		goto b
	}
	PF = *(*int32)(unsafe.Add(a, uint32(o9)))
	if 1073741823 < PF {
		goto h9
	}
	PG = PF + -1
	*(*int32)(unsafe.Add(a, uint32(o9))) = PG
	if PG != 0 {
		goto h9
	}
	m.Env.X_Py_Dealloc(m, o9)
	a = m.M
h9:
	pa = Fn6203(m, bu, PC)
	a = m.M
	if pa == 0 {
		ai = gQ
		aj = bu
		goto h
	}
	PH = 0
	aWQ = m.G1
	aWR = *(*int32)(unsafe.Add(a, uint32(aWQ)+uint32(_consts[1])))
	aWS = m.Env.PyDict_SetItem(m, aWR, PC, pa)
	a = m.M
	if !(PH <= aWS) {
		kh = 0
		r = gQ
		s = kh
		t = kh
		u = kh
		v = pa
		q = bu
		w = kh
		x = PH
		y = kh
		z = kh
		A = kh
		goto b
	}
	PI = *(*int32)(unsafe.Add(a, uint32(pa)))
	if 1073741823 < PI {
		goto ia
	}
	PJ = PI + -1
	*(*int32)(unsafe.Add(a, uint32(pa))) = PJ
	if PJ != 0 {
		goto ia
	}
	m.Env.X_Py_Dealloc(m, pa)
	a = m.M
ia:
	pb = Fn6203(m, bu, PB)
	a = m.M
	if pb == 0 {
		ai = gQ
		aj = bu
		goto h
	}
	PK = 0
	aWT = m.G1
	aWU = *(*int32)(unsafe.Add(a, uint32(aWT)+uint32(_consts[1])))
	aWV = m.Env.PyDict_SetItem(m, aWU, PB, pb)
	a = m.M
	if !(PK <= aWV) {
		ki = 0
		r = gQ
		s = ki
		t = ki
		u = ki
		v = pb
		q = bu
		w = ki
		x = PK
		y = ki
		z = ki
		A = ki
		goto b
	}
	PL = *(*int32)(unsafe.Add(a, uint32(pb)))
	if 1073741823 < PL {
		goto ib
	}
	PM = PL + -1
	*(*int32)(unsafe.Add(a, uint32(pb))) = PM
	if PM != 0 {
		goto ib
	}
	m.Env.X_Py_Dealloc(m, pb)
	a = m.M
ib:
	pc = Fn6203(m, bu, PA)
	a = m.M
	if pc == 0 {
		ai = gQ
		aj = bu
		goto h
	}
	aWW = m.G1
	aWX = *(*int32)(unsafe.Add(a, uint32(aWW)+uint32(_consts[1])))
	aWY = m.Env.PyDict_SetItem(m, aWX, PA, pc)
	a = m.M
	if !(0 <= aWY) {
		gR = 0
		r = gQ
		s = gR
		t = gR
		u = gR
		v = pc
		q = bu
		w = gR
		x = gR
		y = gR
		z = gR
		A = gR
		goto b
	}
	PN = *(*int32)(unsafe.Add(a, uint32(pc)))
	if 1073741823 < PN {
		goto ic
	}
	PO = PN + -1
	*(*int32)(unsafe.Add(a, uint32(pc))) = PO
	if PO != 0 {
		goto ic
	}
	m.Env.X_Py_Dealloc(m, pc)
	a = m.M
ic:
	PP = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < PP {
		goto id
	}
	PQ = PP + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = PQ
	if PQ != 0 {
		goto id
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
id:
	co = m.G1
	aWZ = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aWZ
	aW0 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW0
	aW1 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aW1
	aW2 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW2
	aW3 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW3
	aW4 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW4
	aW5 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW5
	aW6 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aW6
	aW7 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW7
	aW8 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aW8
	aW9 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aW9
	aXa = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[112])))
	pd = Fn6202(m, aXa, b+48, 11)
	a = m.M
	if pd == 0 {
		ar = 70
		as = 0
		goto v
	}
	cH = m.G1
	aXb = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aXb
	aXc = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aXc
	aXd = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aXd
	aXe = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aXe
	aXf = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aXf
	aXg = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aXg
	aXh = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aXh
	aXi = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aXi
	aXj = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aXj
	aXk = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aXk
	aXl = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aXl
	EJ = 0
r7:
	PR = *(*int32)(unsafe.Add(a, uint32(b+48+EJ)))
	pe = Fn6203(m, pd, PR)
	a = m.M
	if pe == 0 {
		goto hM
	}
	aXm = m.G1
	aXn = *(*int32)(unsafe.Add(a, uint32(aXm)+uint32(_consts[1])))
	aXo = m.Env.PyDict_SetItem(m, aXn, PR, pe)
	a = m.M
	if aXo < 0 {
		goto hM
	}
	PS = *(*int32)(unsafe.Add(a, uint32(pe)))
	if 1073741823 < PS {
		goto ie
	}
	PT = PS + -1
	*(*int32)(unsafe.Add(a, uint32(pe))) = PT
	if PT != 0 {
		goto ie
	}
	m.Env.X_Py_Dealloc(m, pe)
	a = m.M
ie:
	PU = EJ + 4
	if PU != 44 {
		EJ = PU
		goto r7
	}
	PV = *(*int32)(unsafe.Add(a, uint32(pd)))
	if 1073741823 < PV {
		goto ig
	}
	PW = PV + -1
	*(*int32)(unsafe.Add(a, uint32(pd))) = PW
	if PW != 0 {
		goto ig
	}
	m.Env.X_Py_Dealloc(m, pd)
	a = m.M
ig:
	PX = m.G1
	aXp = *(*int32)(unsafe.Add(a, uint32(PX)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aXp
	aXq = *(*int32)(unsafe.Add(a, uint32(PX)+uint32(_consts[114])))
	kj = Fn6202(m, aXq, b+48, 1)
	a = m.M
	if kj == 0 {
		ar = 83
		as = 0
		goto v
	}
	PY = 83
	aXr = m.G1
	PZ = *(*int32)(unsafe.Add(a, uint32(aXr)+uint32(_consts[113])))
	pf = Fn6203(m, kj, PZ)
	a = m.M
	if pf == 0 {
		ai = PY
		aj = kj
		goto h
	}
	aXs = m.G1
	aXt = *(*int32)(unsafe.Add(a, uint32(aXs)+uint32(_consts[1])))
	aXu = m.Env.PyDict_SetItem(m, aXt, PZ, pf)
	a = m.M
	if !(0 <= aXu) {
		gS = 0
		r = PY
		s = gS
		t = gS
		u = gS
		v = pf
		q = kj
		w = gS
		x = gS
		y = gS
		z = gS
		A = gS
		goto b
	}
	P0 = *(*int32)(unsafe.Add(a, uint32(pf)))
	if 1073741823 < P0 {
		goto ih
	}
	P1 = P0 + -1
	*(*int32)(unsafe.Add(a, uint32(pf))) = P1
	if P1 != 0 {
		goto ih
	}
	m.Env.X_Py_Dealloc(m, pf)
	a = m.M
ih:
	P2 = *(*int32)(unsafe.Add(a, uint32(kj)))
	if 1073741823 < P2 {
		goto ii
	}
	P3 = P2 + -1
	*(*int32)(unsafe.Add(a, uint32(kj))) = P3
	if P3 != 0 {
		goto ii
	}
	m.Env.X_Py_Dealloc(m, kj)
	a = m.M
ii:
	pg = m.G1
	aXv = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aXv
	aXw = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aXw
	aXx = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aXx
	aXy = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aXy
	aXz = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aXz
	aXA = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[120])))
	aT = Fn6202(m, aXA, b+48, 5)
	a = m.M
	if aT == 0 {
		ar = 84
		as = 0
		goto v
	}
	tp = m.G1
	P4 = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[119])))
	P5 = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[118])))
	P6 = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[117])))
	P7 = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[116])))
	du = 84
	P8 = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[115])))
	ph = Fn6203(m, aT, P8)
	a = m.M
	if ph == 0 {
		ai = du
		aj = aT
		goto h
	}
	P9 = 0
	aXB = m.G1
	aXC = *(*int32)(unsafe.Add(a, uint32(aXB)+uint32(_consts[1])))
	aXD = m.Env.PyDict_SetItem(m, aXC, P8, ph)
	a = m.M
	if !(P9 <= aXD) {
		kk = 0
		r = du
		s = kk
		t = kk
		u = kk
		v = ph
		q = aT
		w = kk
		x = P9
		y = kk
		z = kk
		A = kk
		goto b
	}
	Qa = *(*int32)(unsafe.Add(a, uint32(ph)))
	if 1073741823 < Qa {
		goto ij
	}
	Qb = Qa + -1
	*(*int32)(unsafe.Add(a, uint32(ph))) = Qb
	if Qb != 0 {
		goto ij
	}
	m.Env.X_Py_Dealloc(m, ph)
	a = m.M
ij:
	pi = Fn6203(m, aT, P7)
	a = m.M
	if pi == 0 {
		ai = du
		aj = aT
		goto h
	}
	Qc = 0
	aXE = m.G1
	aXF = *(*int32)(unsafe.Add(a, uint32(aXE)+uint32(_consts[1])))
	aXG = m.Env.PyDict_SetItem(m, aXF, P7, pi)
	a = m.M
	if !(Qc <= aXG) {
		kl = 0
		r = du
		s = kl
		t = kl
		u = kl
		v = pi
		q = aT
		w = kl
		x = Qc
		y = kl
		z = kl
		A = kl
		goto b
	}
	Qd = *(*int32)(unsafe.Add(a, uint32(pi)))
	if 1073741823 < Qd {
		goto ik
	}
	Qe = Qd + -1
	*(*int32)(unsafe.Add(a, uint32(pi))) = Qe
	if Qe != 0 {
		goto ik
	}
	m.Env.X_Py_Dealloc(m, pi)
	a = m.M
ik:
	pj = Fn6203(m, aT, P6)
	a = m.M
	if pj == 0 {
		ai = du
		aj = aT
		goto h
	}
	Qf = 0
	aXH = m.G1
	aXI = *(*int32)(unsafe.Add(a, uint32(aXH)+uint32(_consts[1])))
	aXJ = m.Env.PyDict_SetItem(m, aXI, P6, pj)
	a = m.M
	if !(Qf <= aXJ) {
		km = 0
		r = du
		s = km
		t = km
		u = km
		v = pj
		q = aT
		w = km
		x = Qf
		y = km
		z = km
		A = km
		goto b
	}
	Qg = *(*int32)(unsafe.Add(a, uint32(pj)))
	if 1073741823 < Qg {
		goto il
	}
	Qh = Qg + -1
	*(*int32)(unsafe.Add(a, uint32(pj))) = Qh
	if Qh != 0 {
		goto il
	}
	m.Env.X_Py_Dealloc(m, pj)
	a = m.M
il:
	pk = Fn6203(m, aT, P5)
	a = m.M
	if pk == 0 {
		ai = du
		aj = aT
		goto h
	}
	Qi = 0
	aXK = m.G1
	aXL = *(*int32)(unsafe.Add(a, uint32(aXK)+uint32(_consts[1])))
	aXM = m.Env.PyDict_SetItem(m, aXL, P5, pk)
	a = m.M
	if !(Qi <= aXM) {
		kn = 0
		r = du
		s = kn
		t = kn
		u = kn
		v = pk
		q = aT
		w = kn
		x = Qi
		y = kn
		z = kn
		A = kn
		goto b
	}
	Qj = *(*int32)(unsafe.Add(a, uint32(pk)))
	if 1073741823 < Qj {
		goto im
	}
	Qk = Qj + -1
	*(*int32)(unsafe.Add(a, uint32(pk))) = Qk
	if Qk != 0 {
		goto im
	}
	m.Env.X_Py_Dealloc(m, pk)
	a = m.M
im:
	pl = Fn6203(m, aT, P4)
	a = m.M
	if pl == 0 {
		ai = du
		aj = aT
		goto h
	}
	aXN = m.G1
	aXO = *(*int32)(unsafe.Add(a, uint32(aXN)+uint32(_consts[1])))
	aXP = m.Env.PyDict_SetItem(m, aXO, P4, pl)
	a = m.M
	if !(0 <= aXP) {
		gT = 0
		r = du
		s = gT
		t = gT
		u = gT
		v = pl
		q = aT
		w = gT
		x = gT
		y = gT
		z = gT
		A = gT
		goto b
	}
	Ql = *(*int32)(unsafe.Add(a, uint32(pl)))
	if 1073741823 < Ql {
		goto in
	}
	Qm = Ql + -1
	*(*int32)(unsafe.Add(a, uint32(pl))) = Qm
	if Qm != 0 {
		goto in
	}
	m.Env.X_Py_Dealloc(m, pl)
	a = m.M
in:
	Qn = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < Qn {
		goto io
	}
	Qo = Qn + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = Qo
	if Qo != 0 {
		goto io
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
io:
	pm = m.G1
	aXQ = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aXQ
	aXR = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aXR
	aXS = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aXS
	aXT = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aXT
	aXU = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aXU
	aXV = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[126])))
	aU = Fn6202(m, aXV, b+48, 5)
	a = m.M
	if aU == 0 {
		ar = 91
		as = 0
		goto v
	}
	tq = m.G1
	Qp = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[125])))
	Qq = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[124])))
	Qr = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[123])))
	Qs = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[122])))
	dv = 91
	Qt = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[121])))
	pn = Fn6203(m, aU, Qt)
	a = m.M
	if pn == 0 {
		ai = dv
		aj = aU
		goto h
	}
	Qu = 0
	aXW = m.G1
	aXX = *(*int32)(unsafe.Add(a, uint32(aXW)+uint32(_consts[1])))
	aXY = m.Env.PyDict_SetItem(m, aXX, Qt, pn)
	a = m.M
	if !(Qu <= aXY) {
		ko = 0
		r = dv
		s = ko
		t = ko
		u = ko
		v = pn
		q = aU
		w = ko
		x = Qu
		y = ko
		z = ko
		A = ko
		goto b
	}
	Qv = *(*int32)(unsafe.Add(a, uint32(pn)))
	if 1073741823 < Qv {
		goto ip
	}
	Qw = Qv + -1
	*(*int32)(unsafe.Add(a, uint32(pn))) = Qw
	if Qw != 0 {
		goto ip
	}
	m.Env.X_Py_Dealloc(m, pn)
	a = m.M
ip:
	po = Fn6203(m, aU, Qs)
	a = m.M
	if po == 0 {
		ai = dv
		aj = aU
		goto h
	}
	Qx = 0
	aXZ = m.G1
	aX0 = *(*int32)(unsafe.Add(a, uint32(aXZ)+uint32(_consts[1])))
	aX1 = m.Env.PyDict_SetItem(m, aX0, Qs, po)
	a = m.M
	if !(Qx <= aX1) {
		kp = 0
		r = dv
		s = kp
		t = kp
		u = kp
		v = po
		q = aU
		w = kp
		x = Qx
		y = kp
		z = kp
		A = kp
		goto b
	}
	Qy = *(*int32)(unsafe.Add(a, uint32(po)))
	if 1073741823 < Qy {
		goto iq
	}
	Qz = Qy + -1
	*(*int32)(unsafe.Add(a, uint32(po))) = Qz
	if Qz != 0 {
		goto iq
	}
	m.Env.X_Py_Dealloc(m, po)
	a = m.M
iq:
	pp = Fn6203(m, aU, Qr)
	a = m.M
	if pp == 0 {
		ai = dv
		aj = aU
		goto h
	}
	QA = 0
	aX2 = m.G1
	aX3 = *(*int32)(unsafe.Add(a, uint32(aX2)+uint32(_consts[1])))
	aX4 = m.Env.PyDict_SetItem(m, aX3, Qr, pp)
	a = m.M
	if !(QA <= aX4) {
		kq = 0
		r = dv
		s = kq
		t = kq
		u = kq
		v = pp
		q = aU
		w = kq
		x = QA
		y = kq
		z = kq
		A = kq
		goto b
	}
	QB = *(*int32)(unsafe.Add(a, uint32(pp)))
	if 1073741823 < QB {
		goto ir
	}
	QC = QB + -1
	*(*int32)(unsafe.Add(a, uint32(pp))) = QC
	if QC != 0 {
		goto ir
	}
	m.Env.X_Py_Dealloc(m, pp)
	a = m.M
ir:
	pq = Fn6203(m, aU, Qq)
	a = m.M
	if pq == 0 {
		ai = dv
		aj = aU
		goto h
	}
	QD = 0
	aX5 = m.G1
	aX6 = *(*int32)(unsafe.Add(a, uint32(aX5)+uint32(_consts[1])))
	aX7 = m.Env.PyDict_SetItem(m, aX6, Qq, pq)
	a = m.M
	if !(QD <= aX7) {
		kr = 0
		r = dv
		s = kr
		t = kr
		u = kr
		v = pq
		q = aU
		w = kr
		x = QD
		y = kr
		z = kr
		A = kr
		goto b
	}
	QE = *(*int32)(unsafe.Add(a, uint32(pq)))
	if 1073741823 < QE {
		goto is
	}
	QF = QE + -1
	*(*int32)(unsafe.Add(a, uint32(pq))) = QF
	if QF != 0 {
		goto is
	}
	m.Env.X_Py_Dealloc(m, pq)
	a = m.M
is:
	pr = Fn6203(m, aU, Qp)
	a = m.M
	if pr == 0 {
		ai = dv
		aj = aU
		goto h
	}
	aX8 = m.G1
	aX9 = *(*int32)(unsafe.Add(a, uint32(aX8)+uint32(_consts[1])))
	aYa = m.Env.PyDict_SetItem(m, aX9, Qp, pr)
	a = m.M
	if !(0 <= aYa) {
		gU = 0
		r = dv
		s = gU
		t = gU
		u = gU
		v = pr
		q = aU
		w = gU
		x = gU
		y = gU
		z = gU
		A = gU
		goto b
	}
	QG = *(*int32)(unsafe.Add(a, uint32(pr)))
	if 1073741823 < QG {
		goto it
	}
	QH = QG + -1
	*(*int32)(unsafe.Add(a, uint32(pr))) = QH
	if QH != 0 {
		goto it
	}
	m.Env.X_Py_Dealloc(m, pr)
	a = m.M
it:
	QI = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < QI {
		goto iu
	}
	QJ = QI + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = QJ
	if QJ != 0 {
		goto iu
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
iu:
	ps = m.G1
	aYb = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aYb
	aYc = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aYc
	aYd = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aYd
	aYe = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aYe
	aYf = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aYf
	aYg = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[132])))
	aV = Fn6202(m, aYg, b+48, 5)
	a = m.M
	if aV == 0 {
		ar = 98
		as = 0
		goto v
	}
	tr = m.G1
	QK = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[131])))
	QL = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[130])))
	QM = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[129])))
	QN = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[128])))
	dw = 98
	QO = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[127])))
	pt = Fn6203(m, aV, QO)
	a = m.M
	if pt == 0 {
		ai = dw
		aj = aV
		goto h
	}
	QP = 0
	aYh = m.G1
	aYi = *(*int32)(unsafe.Add(a, uint32(aYh)+uint32(_consts[1])))
	aYj = m.Env.PyDict_SetItem(m, aYi, QO, pt)
	a = m.M
	if !(QP <= aYj) {
		ks = 0
		r = dw
		s = ks
		t = ks
		u = ks
		v = pt
		q = aV
		w = ks
		x = QP
		y = ks
		z = ks
		A = ks
		goto b
	}
	QQ = *(*int32)(unsafe.Add(a, uint32(pt)))
	if 1073741823 < QQ {
		goto iv
	}
	QR = QQ + -1
	*(*int32)(unsafe.Add(a, uint32(pt))) = QR
	if QR != 0 {
		goto iv
	}
	m.Env.X_Py_Dealloc(m, pt)
	a = m.M
iv:
	pu = Fn6203(m, aV, QN)
	a = m.M
	if pu == 0 {
		ai = dw
		aj = aV
		goto h
	}
	QS = 0
	aYk = m.G1
	aYl = *(*int32)(unsafe.Add(a, uint32(aYk)+uint32(_consts[1])))
	aYm = m.Env.PyDict_SetItem(m, aYl, QN, pu)
	a = m.M
	if !(QS <= aYm) {
		kt = 0
		r = dw
		s = kt
		t = kt
		u = kt
		v = pu
		q = aV
		w = kt
		x = QS
		y = kt
		z = kt
		A = kt
		goto b
	}
	QT = *(*int32)(unsafe.Add(a, uint32(pu)))
	if 1073741823 < QT {
		goto iw
	}
	QU = QT + -1
	*(*int32)(unsafe.Add(a, uint32(pu))) = QU
	if QU != 0 {
		goto iw
	}
	m.Env.X_Py_Dealloc(m, pu)
	a = m.M
iw:
	pv = Fn6203(m, aV, QM)
	a = m.M
	if pv == 0 {
		ai = dw
		aj = aV
		goto h
	}
	QV = 0
	aYn = m.G1
	aYo = *(*int32)(unsafe.Add(a, uint32(aYn)+uint32(_consts[1])))
	aYp = m.Env.PyDict_SetItem(m, aYo, QM, pv)
	a = m.M
	if !(QV <= aYp) {
		ku = 0
		r = dw
		s = ku
		t = ku
		u = ku
		v = pv
		q = aV
		w = ku
		x = QV
		y = ku
		z = ku
		A = ku
		goto b
	}
	QW = *(*int32)(unsafe.Add(a, uint32(pv)))
	if 1073741823 < QW {
		goto ix
	}
	QX = QW + -1
	*(*int32)(unsafe.Add(a, uint32(pv))) = QX
	if QX != 0 {
		goto ix
	}
	m.Env.X_Py_Dealloc(m, pv)
	a = m.M
ix:
	pw = Fn6203(m, aV, QL)
	a = m.M
	if pw == 0 {
		ai = dw
		aj = aV
		goto h
	}
	QY = 0
	aYq = m.G1
	aYr = *(*int32)(unsafe.Add(a, uint32(aYq)+uint32(_consts[1])))
	aYs = m.Env.PyDict_SetItem(m, aYr, QL, pw)
	a = m.M
	if !(QY <= aYs) {
		kv = 0
		r = dw
		s = kv
		t = kv
		u = kv
		v = pw
		q = aV
		w = kv
		x = QY
		y = kv
		z = kv
		A = kv
		goto b
	}
	QZ = *(*int32)(unsafe.Add(a, uint32(pw)))
	if 1073741823 < QZ {
		goto iy
	}
	Q0 = QZ + -1
	*(*int32)(unsafe.Add(a, uint32(pw))) = Q0
	if Q0 != 0 {
		goto iy
	}
	m.Env.X_Py_Dealloc(m, pw)
	a = m.M
iy:
	px = Fn6203(m, aV, QK)
	a = m.M
	if px == 0 {
		ai = dw
		aj = aV
		goto h
	}
	aYt = m.G1
	aYu = *(*int32)(unsafe.Add(a, uint32(aYt)+uint32(_consts[1])))
	aYv = m.Env.PyDict_SetItem(m, aYu, QK, px)
	a = m.M
	if !(0 <= aYv) {
		gV = 0
		r = dw
		s = gV
		t = gV
		u = gV
		v = px
		q = aV
		w = gV
		x = gV
		y = gV
		z = gV
		A = gV
		goto b
	}
	Q1 = *(*int32)(unsafe.Add(a, uint32(px)))
	if 1073741823 < Q1 {
		goto iz
	}
	Q2 = Q1 + -1
	*(*int32)(unsafe.Add(a, uint32(px))) = Q2
	if Q2 != 0 {
		goto iz
	}
	m.Env.X_Py_Dealloc(m, px)
	a = m.M
iz:
	Q3 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < Q3 {
		goto iA
	}
	Q4 = Q3 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = Q4
	if Q4 != 0 {
		goto iA
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
iA:
	A1 = m.G1
	aYw = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aYw
	aYx = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aYx
	aYy = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aYy
	aYz = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[136])))
	b8 = Fn6202(m, aYz, b+48, 3)
	a = m.M
	if b8 == 0 {
		ar = 105
		as = 0
		goto v
	}
	EK = m.G1
	Q5 = *(*int32)(unsafe.Add(a, uint32(EK)+uint32(_consts[135])))
	Q6 = *(*int32)(unsafe.Add(a, uint32(EK)+uint32(_consts[134])))
	py = 105
	Q7 = *(*int32)(unsafe.Add(a, uint32(EK)+uint32(_consts[133])))
	pz = Fn6203(m, b8, Q7)
	a = m.M
	if pz == 0 {
		ai = py
		aj = b8
		goto h
	}
	Q8 = 0
	aYA = m.G1
	aYB = *(*int32)(unsafe.Add(a, uint32(aYA)+uint32(_consts[1])))
	aYC = m.Env.PyDict_SetItem(m, aYB, Q7, pz)
	a = m.M
	if !(Q8 <= aYC) {
		kw = 0
		r = py
		s = kw
		t = kw
		u = kw
		v = pz
		q = b8
		w = kw
		x = Q8
		y = kw
		z = kw
		A = kw
		goto b
	}
	Q9 = *(*int32)(unsafe.Add(a, uint32(pz)))
	if 1073741823 < Q9 {
		goto iB
	}
	Ra = Q9 + -1
	*(*int32)(unsafe.Add(a, uint32(pz))) = Ra
	if Ra != 0 {
		goto iB
	}
	m.Env.X_Py_Dealloc(m, pz)
	a = m.M
iB:
	pA = Fn6203(m, b8, Q6)
	a = m.M
	if pA == 0 {
		ai = py
		aj = b8
		goto h
	}
	Rb = 0
	aYD = m.G1
	aYE = *(*int32)(unsafe.Add(a, uint32(aYD)+uint32(_consts[1])))
	aYF = m.Env.PyDict_SetItem(m, aYE, Q6, pA)
	a = m.M
	if !(Rb <= aYF) {
		kx = 0
		r = py
		s = kx
		t = kx
		u = kx
		v = pA
		q = b8
		w = kx
		x = Rb
		y = kx
		z = kx
		A = kx
		goto b
	}
	Rc = *(*int32)(unsafe.Add(a, uint32(pA)))
	if 1073741823 < Rc {
		goto iC
	}
	Rd = Rc + -1
	*(*int32)(unsafe.Add(a, uint32(pA))) = Rd
	if Rd != 0 {
		goto iC
	}
	m.Env.X_Py_Dealloc(m, pA)
	a = m.M
iC:
	pB = Fn6203(m, b8, Q5)
	a = m.M
	if pB == 0 {
		ai = py
		aj = b8
		goto h
	}
	aYG = m.G1
	aYH = *(*int32)(unsafe.Add(a, uint32(aYG)+uint32(_consts[1])))
	aYI = m.Env.PyDict_SetItem(m, aYH, Q5, pB)
	a = m.M
	if !(0 <= aYI) {
		gW = 0
		r = py
		s = gW
		t = gW
		u = gW
		v = pB
		q = b8
		w = gW
		x = gW
		y = gW
		z = gW
		A = gW
		goto b
	}
	Re = *(*int32)(unsafe.Add(a, uint32(pB)))
	if 1073741823 < Re {
		goto iD
	}
	Rf = Re + -1
	*(*int32)(unsafe.Add(a, uint32(pB))) = Rf
	if Rf != 0 {
		goto iD
	}
	m.Env.X_Py_Dealloc(m, pB)
	a = m.M
iD:
	Rg = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < Rg {
		goto iE
	}
	Rh = Rg + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = Rh
	if Rh != 0 {
		goto iE
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
iE:
	ts = m.G1
	aYJ = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aYJ
	aYK = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aYK
	aYL = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aYL
	aYM = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aYM
	aYN = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[141])))
	bv = Fn6202(m, aYN, b+48, 4)
	a = m.M
	if bv == 0 {
		Ap = 106
		Aq = 0
		goto aR
	}
	A2 = m.G1
	Ri = *(*int32)(unsafe.Add(a, uint32(A2)+uint32(_consts[140])))
	Rj = *(*int32)(unsafe.Add(a, uint32(A2)+uint32(_consts[139])))
	Rk = *(*int32)(unsafe.Add(a, uint32(A2)+uint32(_consts[138])))
	gX = 106
	Rl = *(*int32)(unsafe.Add(a, uint32(A2)+uint32(_consts[137])))
	pC = Fn6203(m, bv, Rl)
	a = m.M
	if pC == 0 {
		ai = gX
		aj = bv
		goto h
	}
	Rm = 0
	aYO = m.G1
	aYP = *(*int32)(unsafe.Add(a, uint32(aYO)+uint32(_consts[1])))
	aYQ = m.Env.PyDict_SetItem(m, aYP, Rl, pC)
	a = m.M
	if !(Rm <= aYQ) {
		ky = 0
		r = gX
		s = ky
		t = ky
		u = ky
		v = pC
		q = bv
		w = ky
		x = Rm
		y = ky
		z = ky
		A = ky
		goto b
	}
	Rn = *(*int32)(unsafe.Add(a, uint32(pC)))
	if 1073741823 < Rn {
		goto iF
	}
	Ro = Rn + -1
	*(*int32)(unsafe.Add(a, uint32(pC))) = Ro
	if Ro != 0 {
		goto iF
	}
	m.Env.X_Py_Dealloc(m, pC)
	a = m.M
iF:
	pD = Fn6203(m, bv, Rk)
	a = m.M
	if pD == 0 {
		ai = gX
		aj = bv
		goto h
	}
	Rp = 0
	aYR = m.G1
	aYS = *(*int32)(unsafe.Add(a, uint32(aYR)+uint32(_consts[1])))
	aYT = m.Env.PyDict_SetItem(m, aYS, Rk, pD)
	a = m.M
	if !(Rp <= aYT) {
		kz = 0
		r = gX
		s = kz
		t = kz
		u = kz
		v = pD
		q = bv
		w = kz
		x = Rp
		y = kz
		z = kz
		A = kz
		goto b
	}
	Rq = *(*int32)(unsafe.Add(a, uint32(pD)))
	if 1073741823 < Rq {
		goto iG
	}
	Rr = Rq + -1
	*(*int32)(unsafe.Add(a, uint32(pD))) = Rr
	if Rr != 0 {
		goto iG
	}
	m.Env.X_Py_Dealloc(m, pD)
	a = m.M
iG:
	pE = Fn6203(m, bv, Rj)
	a = m.M
	if pE == 0 {
		ai = gX
		aj = bv
		goto h
	}
	Rs = 0
	aYU = m.G1
	aYV = *(*int32)(unsafe.Add(a, uint32(aYU)+uint32(_consts[1])))
	aYW = m.Env.PyDict_SetItem(m, aYV, Rj, pE)
	a = m.M
	if !(Rs <= aYW) {
		kA = 0
		r = gX
		s = kA
		t = kA
		u = kA
		v = pE
		q = bv
		w = kA
		x = Rs
		y = kA
		z = kA
		A = kA
		goto b
	}
	Rt = *(*int32)(unsafe.Add(a, uint32(pE)))
	if 1073741823 < Rt {
		goto iH
	}
	Ru = Rt + -1
	*(*int32)(unsafe.Add(a, uint32(pE))) = Ru
	if Ru != 0 {
		goto iH
	}
	m.Env.X_Py_Dealloc(m, pE)
	a = m.M
iH:
	pF = Fn6203(m, bv, Ri)
	a = m.M
	if pF == 0 {
		ai = gX
		aj = bv
		goto h
	}
	aYX = m.G1
	aYY = *(*int32)(unsafe.Add(a, uint32(aYX)+uint32(_consts[1])))
	aYZ = m.Env.PyDict_SetItem(m, aYY, Ri, pF)
	a = m.M
	if !(0 <= aYZ) {
		gY = 0
		r = gX
		s = gY
		t = gY
		u = gY
		v = pF
		q = bv
		w = gY
		x = gY
		y = gY
		z = gY
		A = gY
		goto b
	}
	Rv = *(*int32)(unsafe.Add(a, uint32(pF)))
	if 1073741823 < Rv {
		goto iI
	}
	Rw = Rv + -1
	*(*int32)(unsafe.Add(a, uint32(pF))) = Rw
	if Rw != 0 {
		goto iI
	}
	m.Env.X_Py_Dealloc(m, pF)
	a = m.M
iI:
	Rx = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < Rx {
		goto iJ
	}
	Ry = Rx + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = Ry
	if Ry != 0 {
		goto iJ
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
iJ:
	Rz = m.G1
	aY0 = *(*int32)(unsafe.Add(a, uint32(Rz)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aY0
	aY1 = *(*int32)(unsafe.Add(a, uint32(Rz)+uint32(_consts[143])))
	kB = Fn6202(m, aY1, b+48, 1)
	a = m.M
	if kB == 0 {
		Ap = 112
		Aq = 0
		goto aR
	}
	RA = 112
	aY2 = m.G1
	RB = *(*int32)(unsafe.Add(a, uint32(aY2)+uint32(_consts[142])))
	pG = Fn6203(m, kB, RB)
	a = m.M
	if pG == 0 {
		ai = RA
		aj = kB
		goto h
	}
	aY3 = m.G1
	aY4 = *(*int32)(unsafe.Add(a, uint32(aY3)+uint32(_consts[1])))
	aY5 = m.Env.PyDict_SetItem(m, aY4, RB, pG)
	a = m.M
	if !(0 <= aY5) {
		gZ = 0
		r = RA
		s = gZ
		t = gZ
		u = gZ
		v = pG
		q = kB
		w = gZ
		x = gZ
		y = gZ
		z = gZ
		A = gZ
		goto b
	}
	RC = *(*int32)(unsafe.Add(a, uint32(pG)))
	if 1073741823 < RC {
		goto iK
	}
	RD = RC + -1
	*(*int32)(unsafe.Add(a, uint32(pG))) = RD
	if RD != 0 {
		goto iK
	}
	m.Env.X_Py_Dealloc(m, pG)
	a = m.M
iK:
	RE = *(*int32)(unsafe.Add(a, uint32(kB)))
	if 1073741823 < RE {
		goto iL
	}
	RF = RE + -1
	*(*int32)(unsafe.Add(a, uint32(kB))) = RF
	if RF != 0 {
		goto iL
	}
	m.Env.X_Py_Dealloc(m, kB)
	a = m.M
iL:
	RG = m.G1
	aY6 = *(*int32)(unsafe.Add(a, uint32(RG)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aY6
	aY7 = *(*int32)(unsafe.Add(a, uint32(RG)+uint32(_consts[145])))
	kC = Fn6202(m, aY7, b+48, 1)
	a = m.M
	if kC == 0 {
		Ap = 113
		Aq = 0
		goto aR
	}
	RH = 113
	aY8 = m.G1
	RI = *(*int32)(unsafe.Add(a, uint32(aY8)+uint32(_consts[144])))
	pH = Fn6203(m, kC, RI)
	a = m.M
	if pH == 0 {
		ai = RH
		aj = kC
		goto h
	}
	aY9 = m.G1
	aZa = *(*int32)(unsafe.Add(a, uint32(aY9)+uint32(_consts[1])))
	aZb = m.Env.PyDict_SetItem(m, aZa, RI, pH)
	a = m.M
	if !(0 <= aZb) {
		g0 = 0
		r = RH
		s = g0
		t = g0
		u = g0
		v = pH
		q = kC
		w = g0
		x = g0
		y = g0
		z = g0
		A = g0
		goto b
	}
	RJ = *(*int32)(unsafe.Add(a, uint32(pH)))
	if 1073741823 < RJ {
		goto iM
	}
	RK = RJ + -1
	*(*int32)(unsafe.Add(a, uint32(pH))) = RK
	if RK != 0 {
		goto iM
	}
	m.Env.X_Py_Dealloc(m, pH)
	a = m.M
iM:
	RL = *(*int32)(unsafe.Add(a, uint32(kC)))
	if 1073741823 < RL {
		goto iN
	}
	RM = RL + -1
	*(*int32)(unsafe.Add(a, uint32(kC))) = RM
	if RM != 0 {
		goto iN
	}
	m.Env.X_Py_Dealloc(m, kC)
	a = m.M
iN:
	EL = m.G1
	aZc = *(*int32)(unsafe.Add(a, uint32(EL)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aZc
	aZd = *(*int32)(unsafe.Add(a, uint32(EL)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZd
	aZe = *(*int32)(unsafe.Add(a, uint32(EL)+uint32(_consts[148])))
	dx = Fn6202(m, aZe, b+48, 2)
	a = m.M
	if dx == 0 {
		Ap = 114
		Aq = 0
		goto aR
	}
	RN = m.G1
	RO = *(*int32)(unsafe.Add(a, uint32(RN)+uint32(_consts[147])))
	A3 = 114
	RP = *(*int32)(unsafe.Add(a, uint32(RN)+uint32(_consts[146])))
	pI = Fn6203(m, dx, RP)
	a = m.M
	if pI == 0 {
		ai = A3
		aj = dx
		goto h
	}
	RQ = 0
	aZf = m.G1
	aZg = *(*int32)(unsafe.Add(a, uint32(aZf)+uint32(_consts[1])))
	aZh = m.Env.PyDict_SetItem(m, aZg, RP, pI)
	a = m.M
	if !(RQ <= aZh) {
		kD = 0
		r = A3
		s = kD
		t = kD
		u = kD
		v = pI
		q = dx
		w = kD
		x = RQ
		y = kD
		z = kD
		A = kD
		goto b
	}
	RR = *(*int32)(unsafe.Add(a, uint32(pI)))
	if 1073741823 < RR {
		goto iO
	}
	RS = RR + -1
	*(*int32)(unsafe.Add(a, uint32(pI))) = RS
	if RS != 0 {
		goto iO
	}
	m.Env.X_Py_Dealloc(m, pI)
	a = m.M
iO:
	pJ = Fn6203(m, dx, RO)
	a = m.M
	if pJ == 0 {
		ai = A3
		aj = dx
		goto h
	}
	aZi = m.G1
	aZj = *(*int32)(unsafe.Add(a, uint32(aZi)+uint32(_consts[1])))
	aZk = m.Env.PyDict_SetItem(m, aZj, RO, pJ)
	a = m.M
	if !(0 <= aZk) {
		g1 = 0
		r = A3
		s = g1
		t = g1
		u = g1
		v = pJ
		q = dx
		w = g1
		x = g1
		y = g1
		z = g1
		A = g1
		goto b
	}
	RT = *(*int32)(unsafe.Add(a, uint32(pJ)))
	if 1073741823 < RT {
		goto iP
	}
	RU = RT + -1
	*(*int32)(unsafe.Add(a, uint32(pJ))) = RU
	if RU != 0 {
		goto iP
	}
	m.Env.X_Py_Dealloc(m, pJ)
	a = m.M
iP:
	RV = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < RV {
		goto iQ
	}
	RW = RV + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = RW
	if RW != 0 {
		goto iQ
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
iQ:
	EM = m.G1
	aZl = *(*int32)(unsafe.Add(a, uint32(EM)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aZl
	aZm = *(*int32)(unsafe.Add(a, uint32(EM)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZm
	aZn = *(*int32)(unsafe.Add(a, uint32(EM)+uint32(_consts[151])))
	dy = Fn6202(m, aZn, b+48, 2)
	a = m.M
	if dy == 0 {
		Ap = 115
		Aq = 0
		goto aR
	}
	RX = m.G1
	RY = *(*int32)(unsafe.Add(a, uint32(RX)+uint32(_consts[150])))
	A4 = 115
	RZ = *(*int32)(unsafe.Add(a, uint32(RX)+uint32(_consts[149])))
	pK = Fn6203(m, dy, RZ)
	a = m.M
	if pK == 0 {
		aE = A4
		aF = dy
		goto y
	}
	R0 = 0
	aZo = m.G1
	aZp = *(*int32)(unsafe.Add(a, uint32(aZo)+uint32(_consts[1])))
	aZq = m.Env.PyDict_SetItem(m, aZp, RZ, pK)
	a = m.M
	if !(R0 <= aZq) {
		kE = 0
		r = A4
		s = kE
		t = kE
		u = kE
		v = pK
		q = dy
		w = kE
		x = R0
		y = kE
		z = kE
		A = kE
		goto b
	}
	R1 = *(*int32)(unsafe.Add(a, uint32(pK)))
	if 1073741823 < R1 {
		goto iR
	}
	R2 = R1 + -1
	*(*int32)(unsafe.Add(a, uint32(pK))) = R2
	if R2 != 0 {
		goto iR
	}
	m.Env.X_Py_Dealloc(m, pK)
	a = m.M
iR:
	pL = Fn6203(m, dy, RY)
	a = m.M
	if pL == 0 {
		aE = A4
		aF = dy
		goto y
	}
	aZr = m.G1
	aZs = *(*int32)(unsafe.Add(a, uint32(aZr)+uint32(_consts[1])))
	aZt = m.Env.PyDict_SetItem(m, aZs, RY, pL)
	a = m.M
	if !(0 <= aZt) {
		g2 = 0
		r = A4
		s = g2
		t = g2
		u = g2
		v = pL
		q = dy
		w = g2
		x = g2
		y = g2
		z = g2
		A = g2
		goto b
	}
	R3 = *(*int32)(unsafe.Add(a, uint32(pL)))
	if 1073741823 < R3 {
		goto iS
	}
	R4 = R3 + -1
	*(*int32)(unsafe.Add(a, uint32(pL))) = R4
	if R4 != 0 {
		goto iS
	}
	m.Env.X_Py_Dealloc(m, pL)
	a = m.M
iS:
	R5 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < R5 {
		goto iT
	}
	R6 = R5 + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = R6
	if R6 != 0 {
		goto iT
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
iT:
	R7 = m.G1
	cmE = *(*int64)(unsafe.Add(a, uint32(R7)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cmE
	aZu = *(*int32)(unsafe.Add(a, uint32(R7)+uint32(_consts[153])))
	dz = Fn6202(m, aZu, b+48, 2)
	a = m.M
	if dz == 0 {
		L = 116
		N = 1
		O = 0
		goto c
	}
	R8 = m.G1
	R9 = *(*int32)(unsafe.Add(a, uint32(R8)+uint32(_consts[154])))
	A5 = 116
	Sa = *(*int32)(unsafe.Add(a, uint32(R8)+uint32(_consts[152])))
	pM = Fn6203(m, dz, Sa)
	a = m.M
	if pM == 0 {
		aE = A5
		aF = dz
		goto y
	}
	Sb = 0
	aZv = m.G1
	aZw = *(*int32)(unsafe.Add(a, uint32(aZv)+uint32(_consts[1])))
	aZx = m.Env.PyDict_SetItem(m, aZw, Sa, pM)
	a = m.M
	if !(Sb <= aZx) {
		kF = 0
		r = A5
		s = kF
		t = kF
		u = kF
		v = pM
		q = dz
		w = kF
		x = Sb
		y = kF
		z = kF
		A = kF
		goto b
	}
	Sc = *(*int32)(unsafe.Add(a, uint32(pM)))
	if 1073741823 < Sc {
		goto iU
	}
	Sd = Sc + -1
	*(*int32)(unsafe.Add(a, uint32(pM))) = Sd
	if Sd != 0 {
		goto iU
	}
	m.Env.X_Py_Dealloc(m, pM)
	a = m.M
iU:
	pN = Fn6203(m, dz, R9)
	a = m.M
	if pN == 0 {
		aE = A5
		aF = dz
		goto y
	}
	aZy = m.G1
	aZz = *(*int32)(unsafe.Add(a, uint32(aZy)+uint32(_consts[1])))
	aZA = m.Env.PyDict_SetItem(m, aZz, R9, pN)
	a = m.M
	if !(0 <= aZA) {
		g3 = 0
		r = A5
		s = g3
		t = g3
		u = g3
		v = pN
		q = dz
		w = g3
		x = g3
		y = g3
		z = g3
		A = g3
		goto b
	}
	Se = *(*int32)(unsafe.Add(a, uint32(pN)))
	if 1073741823 < Se {
		goto iV
	}
	Sf = Se + -1
	*(*int32)(unsafe.Add(a, uint32(pN))) = Sf
	if Sf != 0 {
		goto iV
	}
	m.Env.X_Py_Dealloc(m, pN)
	a = m.M
iV:
	Sg = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < Sg {
		goto iW
	}
	Sh = Sg + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = Sh
	if Sh != 0 {
		goto iW
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
iW:
	Si = m.G1
	aZB = *(*int32)(unsafe.Add(a, uint32(Si)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aZB
	aZC = *(*int32)(unsafe.Add(a, uint32(Si)+uint32(_consts[156])))
	kG = Fn6202(m, aZC, b+48, 1)
	a = m.M
	if kG == 0 {
		L = 117
		N = 1
		O = 0
		goto c
	}
	Sj = 117
	aZD = m.G1
	Sk = *(*int32)(unsafe.Add(a, uint32(aZD)+uint32(_consts[155])))
	pO = Fn6203(m, kG, Sk)
	a = m.M
	if pO == 0 {
		aE = Sj
		aF = kG
		goto y
	}
	aZE = m.G1
	aZF = *(*int32)(unsafe.Add(a, uint32(aZE)+uint32(_consts[1])))
	aZG = m.Env.PyDict_SetItem(m, aZF, Sk, pO)
	a = m.M
	if !(0 <= aZG) {
		g4 = 0
		r = Sj
		s = g4
		t = g4
		u = g4
		v = pO
		q = kG
		w = g4
		x = g4
		y = g4
		z = g4
		A = g4
		goto b
	}
	Sl = *(*int32)(unsafe.Add(a, uint32(pO)))
	if 1073741823 < Sl {
		goto iX
	}
	Sm = Sl + -1
	*(*int32)(unsafe.Add(a, uint32(pO))) = Sm
	if Sm != 0 {
		goto iX
	}
	m.Env.X_Py_Dealloc(m, pO)
	a = m.M
iX:
	Sn = *(*int32)(unsafe.Add(a, uint32(kG)))
	if 1073741823 < Sn {
		goto iY
	}
	So = Sn + -1
	*(*int32)(unsafe.Add(a, uint32(kG))) = So
	if So != 0 {
		goto iY
	}
	m.Env.X_Py_Dealloc(m, kG)
	a = m.M
iY:
	Sp = m.G1
	aZH = *(*int32)(unsafe.Add(a, uint32(Sp)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aZH
	aZI = *(*int32)(unsafe.Add(a, uint32(Sp)+uint32(_consts[158])))
	kH = Fn6202(m, aZI, b+48, 1)
	a = m.M
	if kH == 0 {
		L = 118
		N = 1
		O = 0
		goto c
	}
	Sq = 118
	aZJ = m.G1
	Sr = *(*int32)(unsafe.Add(a, uint32(aZJ)+uint32(_consts[157])))
	pP = Fn6203(m, kH, Sr)
	a = m.M
	if pP == 0 {
		aE = Sq
		aF = kH
		goto y
	}
	aZK = m.G1
	aZL = *(*int32)(unsafe.Add(a, uint32(aZK)+uint32(_consts[1])))
	aZM = m.Env.PyDict_SetItem(m, aZL, Sr, pP)
	a = m.M
	if !(0 <= aZM) {
		g5 = 0
		r = Sq
		s = g5
		t = g5
		u = g5
		v = pP
		q = kH
		w = g5
		x = g5
		y = g5
		z = g5
		A = g5
		goto b
	}
	Ss = *(*int32)(unsafe.Add(a, uint32(pP)))
	if 1073741823 < Ss {
		goto iZ
	}
	St = Ss + -1
	*(*int32)(unsafe.Add(a, uint32(pP))) = St
	if St != 0 {
		goto iZ
	}
	m.Env.X_Py_Dealloc(m, pP)
	a = m.M
iZ:
	Su = *(*int32)(unsafe.Add(a, uint32(kH)))
	if 1073741823 < Su {
		goto i0
	}
	Sv = Su + -1
	*(*int32)(unsafe.Add(a, uint32(kH))) = Sv
	if Sv != 0 {
		goto i0
	}
	m.Env.X_Py_Dealloc(m, kH)
	a = m.M
i0:
	Sw = m.G1
	aZN = *(*int32)(unsafe.Add(a, uint32(Sw)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aZN
	aZO = *(*int32)(unsafe.Add(a, uint32(Sw)+uint32(_consts[160])))
	kI = Fn6202(m, aZO, b+48, 1)
	a = m.M
	if kI == 0 {
		L = 119
		N = 1
		O = 0
		goto c
	}
	Sx = 119
	aZP = m.G1
	Sy = *(*int32)(unsafe.Add(a, uint32(aZP)+uint32(_consts[159])))
	pQ = Fn6203(m, kI, Sy)
	a = m.M
	if pQ == 0 {
		aE = Sx
		aF = kI
		goto y
	}
	aZQ = m.G1
	aZR = *(*int32)(unsafe.Add(a, uint32(aZQ)+uint32(_consts[1])))
	aZS = m.Env.PyDict_SetItem(m, aZR, Sy, pQ)
	a = m.M
	if !(0 <= aZS) {
		g6 = 0
		r = Sx
		s = g6
		t = g6
		u = g6
		v = pQ
		q = kI
		w = g6
		x = g6
		y = g6
		z = g6
		A = g6
		goto b
	}
	Sz = *(*int32)(unsafe.Add(a, uint32(pQ)))
	if 1073741823 < Sz {
		goto i1
	}
	SA = Sz + -1
	*(*int32)(unsafe.Add(a, uint32(pQ))) = SA
	if SA != 0 {
		goto i1
	}
	m.Env.X_Py_Dealloc(m, pQ)
	a = m.M
i1:
	SB = *(*int32)(unsafe.Add(a, uint32(kI)))
	if 1073741823 < SB {
		goto i2
	}
	SC = SB + -1
	*(*int32)(unsafe.Add(a, uint32(kI))) = SC
	if SC != 0 {
		goto i2
	}
	m.Env.X_Py_Dealloc(m, kI)
	a = m.M
i2:
	SD = m.G1
	aZT = *(*int32)(unsafe.Add(a, uint32(SD)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aZT
	aZU = *(*int32)(unsafe.Add(a, uint32(SD)+uint32(_consts[162])))
	kJ = Fn6202(m, aZU, b+48, 1)
	a = m.M
	if kJ == 0 {
		L = 120
		N = 1
		O = 0
		goto c
	}
	SE = 120
	aZV = m.G1
	SF = *(*int32)(unsafe.Add(a, uint32(aZV)+uint32(_consts[161])))
	pR = Fn6203(m, kJ, SF)
	a = m.M
	if pR == 0 {
		aE = SE
		aF = kJ
		goto y
	}
	aZW = m.G1
	aZX = *(*int32)(unsafe.Add(a, uint32(aZW)+uint32(_consts[1])))
	aZY = m.Env.PyDict_SetItem(m, aZX, SF, pR)
	a = m.M
	if !(0 <= aZY) {
		g7 = 0
		r = SE
		s = g7
		t = g7
		u = g7
		v = pR
		q = kJ
		w = g7
		x = g7
		y = g7
		z = g7
		A = g7
		goto b
	}
	SG = *(*int32)(unsafe.Add(a, uint32(pR)))
	if 1073741823 < SG {
		goto i3
	}
	SH = SG + -1
	*(*int32)(unsafe.Add(a, uint32(pR))) = SH
	if SH != 0 {
		goto i3
	}
	m.Env.X_Py_Dealloc(m, pR)
	a = m.M
i3:
	SI = *(*int32)(unsafe.Add(a, uint32(kJ)))
	if 1073741823 < SI {
		goto i4
	}
	SJ = SI + -1
	*(*int32)(unsafe.Add(a, uint32(kJ))) = SJ
	if SJ != 0 {
		goto i4
	}
	m.Env.X_Py_Dealloc(m, kJ)
	a = m.M
i4:
	pS = m.G1
	aZZ = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aZZ
	aZ0 = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ0
	aZ1 = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aZ1
	aZ2 = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aZ2
	aZ3 = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aZ3
	aZ4 = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[168])))
	aW = Fn6202(m, aZ4, b+48, 5)
	a = m.M
	if aW == 0 {
		L = 121
		N = 1
		O = 0
		goto c
	}
	tt = m.G1
	SK = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[167])))
	SL = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[166])))
	SM = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[165])))
	SN = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[164])))
	dA = 121
	SO = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[163])))
	pT = Fn6203(m, aW, SO)
	a = m.M
	if pT == 0 {
		aE = dA
		aF = aW
		goto y
	}
	SP = 0
	aZ5 = m.G1
	aZ6 = *(*int32)(unsafe.Add(a, uint32(aZ5)+uint32(_consts[1])))
	aZ7 = m.Env.PyDict_SetItem(m, aZ6, SO, pT)
	a = m.M
	if !(SP <= aZ7) {
		kK = 0
		r = dA
		s = kK
		t = kK
		u = kK
		v = pT
		q = aW
		w = kK
		x = SP
		y = kK
		z = kK
		A = kK
		goto b
	}
	SQ = *(*int32)(unsafe.Add(a, uint32(pT)))
	if 1073741823 < SQ {
		goto i5
	}
	SR = SQ + -1
	*(*int32)(unsafe.Add(a, uint32(pT))) = SR
	if SR != 0 {
		goto i5
	}
	m.Env.X_Py_Dealloc(m, pT)
	a = m.M
i5:
	pU = Fn6203(m, aW, SN)
	a = m.M
	if pU == 0 {
		aE = dA
		aF = aW
		goto y
	}
	SS = 0
	aZ8 = m.G1
	aZ9 = *(*int32)(unsafe.Add(a, uint32(aZ8)+uint32(_consts[1])))
	a0a = m.Env.PyDict_SetItem(m, aZ9, SN, pU)
	a = m.M
	if !(SS <= a0a) {
		kL = 0
		r = dA
		s = kL
		t = kL
		u = kL
		v = pU
		q = aW
		w = kL
		x = SS
		y = kL
		z = kL
		A = kL
		goto b
	}
	ST = *(*int32)(unsafe.Add(a, uint32(pU)))
	if 1073741823 < ST {
		goto i6
	}
	SU = ST + -1
	*(*int32)(unsafe.Add(a, uint32(pU))) = SU
	if SU != 0 {
		goto i6
	}
	m.Env.X_Py_Dealloc(m, pU)
	a = m.M
i6:
	pV = Fn6203(m, aW, SM)
	a = m.M
	if pV == 0 {
		aE = dA
		aF = aW
		goto y
	}
	SV = 0
	a0b = m.G1
	a0c = *(*int32)(unsafe.Add(a, uint32(a0b)+uint32(_consts[1])))
	a0d = m.Env.PyDict_SetItem(m, a0c, SM, pV)
	a = m.M
	if !(SV <= a0d) {
		kM = 0
		r = dA
		s = kM
		t = kM
		u = kM
		v = pV
		q = aW
		w = kM
		x = SV
		y = kM
		z = kM
		A = kM
		goto b
	}
	SW = *(*int32)(unsafe.Add(a, uint32(pV)))
	if 1073741823 < SW {
		goto i7
	}
	SX = SW + -1
	*(*int32)(unsafe.Add(a, uint32(pV))) = SX
	if SX != 0 {
		goto i7
	}
	m.Env.X_Py_Dealloc(m, pV)
	a = m.M
i7:
	pW = Fn6203(m, aW, SL)
	a = m.M
	if pW == 0 {
		aE = dA
		aF = aW
		goto y
	}
	SY = 0
	a0e = m.G1
	a0f = *(*int32)(unsafe.Add(a, uint32(a0e)+uint32(_consts[1])))
	a0g = m.Env.PyDict_SetItem(m, a0f, SL, pW)
	a = m.M
	if !(SY <= a0g) {
		kN = 0
		r = dA
		s = kN
		t = kN
		u = kN
		v = pW
		q = aW
		w = kN
		x = SY
		y = kN
		z = kN
		A = kN
		goto b
	}
	SZ = *(*int32)(unsafe.Add(a, uint32(pW)))
	if 1073741823 < SZ {
		goto i8
	}
	S0 = SZ + -1
	*(*int32)(unsafe.Add(a, uint32(pW))) = S0
	if S0 != 0 {
		goto i8
	}
	m.Env.X_Py_Dealloc(m, pW)
	a = m.M
i8:
	pX = Fn6203(m, aW, SK)
	a = m.M
	if pX == 0 {
		aE = dA
		aF = aW
		goto y
	}
	a0h = m.G1
	a0i = *(*int32)(unsafe.Add(a, uint32(a0h)+uint32(_consts[1])))
	a0j = m.Env.PyDict_SetItem(m, a0i, SK, pX)
	a = m.M
	if !(0 <= a0j) {
		g8 = 0
		r = dA
		s = g8
		t = g8
		u = g8
		v = pX
		q = aW
		w = g8
		x = g8
		y = g8
		z = g8
		A = g8
		goto b
	}
	S1 = *(*int32)(unsafe.Add(a, uint32(pX)))
	if 1073741823 < S1 {
		goto i9
	}
	S2 = S1 + -1
	*(*int32)(unsafe.Add(a, uint32(pX))) = S2
	if S2 != 0 {
		goto i9
	}
	m.Env.X_Py_Dealloc(m, pX)
	a = m.M
i9:
	S3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < S3 {
		goto ja
	}
	S4 = S3 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = S4
	if S4 != 0 {
		goto ja
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ja:
	pY = m.G1
	a0k = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0k
	a0l = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a0l
	a0m = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a0m
	a0n = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0n
	a0o = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0o
	a0p = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[174])))
	aX = Fn6202(m, a0p, b+48, 5)
	a = m.M
	if aX == 0 {
		L = 128
		N = 1
		O = 0
		goto c
	}
	tu = m.G1
	S5 = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[173])))
	S6 = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[172])))
	S7 = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[171])))
	S8 = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[170])))
	dB = 128
	S9 = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[169])))
	pZ = Fn6203(m, aX, S9)
	a = m.M
	if pZ == 0 {
		aE = dB
		aF = aX
		goto y
	}
	Ta = 0
	a0q = m.G1
	a0r = *(*int32)(unsafe.Add(a, uint32(a0q)+uint32(_consts[1])))
	a0s = m.Env.PyDict_SetItem(m, a0r, S9, pZ)
	a = m.M
	if !(Ta <= a0s) {
		kO = 0
		r = dB
		s = kO
		t = kO
		u = kO
		v = pZ
		q = aX
		w = kO
		x = Ta
		y = kO
		z = kO
		A = kO
		goto b
	}
	Tb = *(*int32)(unsafe.Add(a, uint32(pZ)))
	if 1073741823 < Tb {
		goto jb
	}
	Tc = Tb + -1
	*(*int32)(unsafe.Add(a, uint32(pZ))) = Tc
	if Tc != 0 {
		goto jb
	}
	m.Env.X_Py_Dealloc(m, pZ)
	a = m.M
jb:
	p0 = Fn6203(m, aX, S8)
	a = m.M
	if p0 == 0 {
		aE = dB
		aF = aX
		goto y
	}
	Td = 0
	a0t = m.G1
	a0u = *(*int32)(unsafe.Add(a, uint32(a0t)+uint32(_consts[1])))
	a0v = m.Env.PyDict_SetItem(m, a0u, S8, p0)
	a = m.M
	if !(Td <= a0v) {
		kP = 0
		r = dB
		s = kP
		t = kP
		u = kP
		v = p0
		q = aX
		w = kP
		x = Td
		y = kP
		z = kP
		A = kP
		goto b
	}
	Te = *(*int32)(unsafe.Add(a, uint32(p0)))
	if 1073741823 < Te {
		goto jc
	}
	Tf = Te + -1
	*(*int32)(unsafe.Add(a, uint32(p0))) = Tf
	if Tf != 0 {
		goto jc
	}
	m.Env.X_Py_Dealloc(m, p0)
	a = m.M
jc:
	p1 = Fn6203(m, aX, S7)
	a = m.M
	if p1 == 0 {
		aE = dB
		aF = aX
		goto y
	}
	Tg = 0
	a0w = m.G1
	a0x = *(*int32)(unsafe.Add(a, uint32(a0w)+uint32(_consts[1])))
	a0y = m.Env.PyDict_SetItem(m, a0x, S7, p1)
	a = m.M
	if !(Tg <= a0y) {
		kQ = 0
		r = dB
		s = kQ
		t = kQ
		u = kQ
		v = p1
		q = aX
		w = kQ
		x = Tg
		y = kQ
		z = kQ
		A = kQ
		goto b
	}
	Th = *(*int32)(unsafe.Add(a, uint32(p1)))
	if 1073741823 < Th {
		goto jd
	}
	Ti = Th + -1
	*(*int32)(unsafe.Add(a, uint32(p1))) = Ti
	if Ti != 0 {
		goto jd
	}
	m.Env.X_Py_Dealloc(m, p1)
	a = m.M
jd:
	p2 = Fn6203(m, aX, S6)
	a = m.M
	if p2 == 0 {
		aE = dB
		aF = aX
		goto y
	}
	Tj = 0
	a0z = m.G1
	a0A = *(*int32)(unsafe.Add(a, uint32(a0z)+uint32(_consts[1])))
	a0B = m.Env.PyDict_SetItem(m, a0A, S6, p2)
	a = m.M
	if !(Tj <= a0B) {
		kR = 0
		r = dB
		s = kR
		t = kR
		u = kR
		v = p2
		q = aX
		w = kR
		x = Tj
		y = kR
		z = kR
		A = kR
		goto b
	}
	Tk = *(*int32)(unsafe.Add(a, uint32(p2)))
	if 1073741823 < Tk {
		goto je
	}
	Tl = Tk + -1
	*(*int32)(unsafe.Add(a, uint32(p2))) = Tl
	if Tl != 0 {
		goto je
	}
	m.Env.X_Py_Dealloc(m, p2)
	a = m.M
je:
	p3 = Fn6203(m, aX, S5)
	a = m.M
	if p3 == 0 {
		aE = dB
		aF = aX
		goto y
	}
	a0C = m.G1
	a0D = *(*int32)(unsafe.Add(a, uint32(a0C)+uint32(_consts[1])))
	a0E = m.Env.PyDict_SetItem(m, a0D, S5, p3)
	a = m.M
	if !(0 <= a0E) {
		g9 = 0
		r = dB
		s = g9
		t = g9
		u = g9
		v = p3
		q = aX
		w = g9
		x = g9
		y = g9
		z = g9
		A = g9
		goto b
	}
	Tm = *(*int32)(unsafe.Add(a, uint32(p3)))
	if 1073741823 < Tm {
		goto jf
	}
	Tn = Tm + -1
	*(*int32)(unsafe.Add(a, uint32(p3))) = Tn
	if Tn != 0 {
		goto jf
	}
	m.Env.X_Py_Dealloc(m, p3)
	a = m.M
jf:
	To = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < To {
		goto jg
	}
	Tp = To + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = Tp
	if Tp != 0 {
		goto jg
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
jg:
	Tq = m.G1
	a0F = *(*int32)(unsafe.Add(a, uint32(Tq)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0F
	a0G = *(*int32)(unsafe.Add(a, uint32(Tq)+uint32(_consts[174])))
	kS = Fn6202(m, a0G, b+48, 1)
	a = m.M
	if kS == 0 {
		L = 135
		N = 1
		O = 0
		goto c
	}
	Tr = 135
	a0H = m.G1
	Ts = *(*int32)(unsafe.Add(a, uint32(a0H)+uint32(_consts[175])))
	p4 = Fn6203(m, kS, Ts)
	a = m.M
	if p4 == 0 {
		aE = Tr
		aF = kS
		goto y
	}
	a0I = m.G1
	a0J = *(*int32)(unsafe.Add(a, uint32(a0I)+uint32(_consts[1])))
	a0K = m.Env.PyDict_SetItem(m, a0J, Ts, p4)
	a = m.M
	if !(0 <= a0K) {
		ha = 0
		r = Tr
		s = ha
		t = ha
		u = ha
		v = p4
		q = kS
		w = ha
		x = ha
		y = ha
		z = ha
		A = ha
		goto b
	}
	Tt = *(*int32)(unsafe.Add(a, uint32(p4)))
	if 1073741823 < Tt {
		goto jh
	}
	Tu = Tt + -1
	*(*int32)(unsafe.Add(a, uint32(p4))) = Tu
	if Tu != 0 {
		goto jh
	}
	m.Env.X_Py_Dealloc(m, p4)
	a = m.M
jh:
	Tv = *(*int32)(unsafe.Add(a, uint32(kS)))
	if 1073741823 < Tv {
		goto ji
	}
	Tw = Tv + -1
	*(*int32)(unsafe.Add(a, uint32(kS))) = Tw
	if Tw != 0 {
		goto ji
	}
	m.Env.X_Py_Dealloc(m, kS)
	a = m.M
ji:
	Tx = m.G1
	a0L = *(*int32)(unsafe.Add(a, uint32(Tx)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0L
	a0M = *(*int32)(unsafe.Add(a, uint32(Tx)+uint32(_consts[177])))
	kT = Fn6202(m, a0M, b+48, 1)
	a = m.M
	if kT == 0 {
		L = 136
		N = 1
		O = 0
		goto c
	}
	Ty = 136
	a0N = m.G1
	Tz = *(*int32)(unsafe.Add(a, uint32(a0N)+uint32(_consts[176])))
	p5 = Fn6203(m, kT, Tz)
	a = m.M
	if p5 == 0 {
		aE = Ty
		aF = kT
		goto y
	}
	a0O = m.G1
	a0P = *(*int32)(unsafe.Add(a, uint32(a0O)+uint32(_consts[1])))
	a0Q = m.Env.PyDict_SetItem(m, a0P, Tz, p5)
	a = m.M
	if !(0 <= a0Q) {
		hb = 0
		r = Ty
		s = hb
		t = hb
		u = hb
		v = p5
		q = kT
		w = hb
		x = hb
		y = hb
		z = hb
		A = hb
		goto b
	}
	TA = *(*int32)(unsafe.Add(a, uint32(p5)))
	if 1073741823 < TA {
		goto jj
	}
	TB = TA + -1
	*(*int32)(unsafe.Add(a, uint32(p5))) = TB
	if TB != 0 {
		goto jj
	}
	m.Env.X_Py_Dealloc(m, p5)
	a = m.M
jj:
	TC = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < TC {
		goto jk
	}
	TD = TC + -1
	*(*int32)(unsafe.Add(a, uint32(kT))) = TD
	if TD != 0 {
		goto jk
	}
	m.Env.X_Py_Dealloc(m, kT)
	a = m.M
jk:
	p6 = m.G1
	a0R = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0R
	a0S = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a0S
	a0T = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a0T
	a0U = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0U
	cmF = *(*int64)(unsafe.Add(a, uint32(p6)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cmF
	a0V = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[183])))
	p7 = Fn6202(m, a0V, b+48, 6)
	a = m.M
	if p7 == 0 {
		L = 137
		N = 1
		O = 0
		goto c
	}
	tv = m.G1
	a0W = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0W
	a0X = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a0X
	a0Y = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a0Y
	a0Z = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0Z
	cmG = *(*int64)(unsafe.Add(a, uint32(tv)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cmG
	EN = 0
r8:
	TE = *(*int32)(unsafe.Add(a, uint32(b+48+EN)))
	p8 = Fn6203(m, p7, TE)
	a = m.M
	if p8 == 0 {
		goto hL
	}
	a00 = m.G1
	a01 = *(*int32)(unsafe.Add(a, uint32(a00)+uint32(_consts[1])))
	a02 = m.Env.PyDict_SetItem(m, a01, TE, p8)
	a = m.M
	if a02 < 0 {
		goto hL
	}
	TF = *(*int32)(unsafe.Add(a, uint32(p8)))
	if 1073741823 < TF {
		goto jl
	}
	TG = TF + -1
	*(*int32)(unsafe.Add(a, uint32(p8))) = TG
	if TG != 0 {
		goto jl
	}
	m.Env.X_Py_Dealloc(m, p8)
	a = m.M
jl:
	TH = EN + 4
	if TH != 24 {
		EN = TH
		goto r8
	}
	TI = *(*int32)(unsafe.Add(a, uint32(p7)))
	if 1073741823 < TI {
		goto jm
	}
	TJ = TI + -1
	*(*int32)(unsafe.Add(a, uint32(p7))) = TJ
	if TJ != 0 {
		goto jm
	}
	m.Env.X_Py_Dealloc(m, p7)
	a = m.M
jm:
	TK = m.G1
	a03 = *(*int32)(unsafe.Add(a, uint32(TK)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a03
	a04 = *(*int32)(unsafe.Add(a, uint32(TK)+uint32(_consts[185])))
	kU = Fn6202(m, a04, b+48, 1)
	a = m.M
	if kU == 0 {
		L = 138
		N = 1
		O = 0
		goto c
	}
	TL = 138
	a05 = m.G1
	TM = *(*int32)(unsafe.Add(a, uint32(a05)+uint32(_consts[184])))
	p9 = Fn6203(m, kU, TM)
	a = m.M
	if p9 == 0 {
		aE = TL
		aF = kU
		goto y
	}
	a06 = m.G1
	a07 = *(*int32)(unsafe.Add(a, uint32(a06)+uint32(_consts[1])))
	a08 = m.Env.PyDict_SetItem(m, a07, TM, p9)
	a = m.M
	if !(0 <= a08) {
		hc = 0
		r = TL
		s = hc
		t = hc
		u = hc
		v = p9
		q = kU
		w = hc
		x = hc
		y = hc
		z = hc
		A = hc
		goto b
	}
	TN = *(*int32)(unsafe.Add(a, uint32(p9)))
	if 1073741823 < TN {
		goto jn
	}
	TO = TN + -1
	*(*int32)(unsafe.Add(a, uint32(p9))) = TO
	if TO != 0 {
		goto jn
	}
	m.Env.X_Py_Dealloc(m, p9)
	a = m.M
jn:
	TP = *(*int32)(unsafe.Add(a, uint32(kU)))
	if 1073741823 < TP {
		goto jo
	}
	TQ = TP + -1
	*(*int32)(unsafe.Add(a, uint32(kU))) = TQ
	if TQ != 0 {
		goto jo
	}
	m.Env.X_Py_Dealloc(m, kU)
	a = m.M
jo:
	TR = m.G1
	a09 = *(*int32)(unsafe.Add(a, uint32(TR)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a09
	a1a = *(*int32)(unsafe.Add(a, uint32(TR)+uint32(_consts[187])))
	kV = Fn6202(m, a1a, b+48, 1)
	a = m.M
	if kV == 0 {
		L = 139
		N = 1
		O = 0
		goto c
	}
	TS = 139
	a1b = m.G1
	TT = *(*int32)(unsafe.Add(a, uint32(a1b)+uint32(_consts[186])))
	qa = Fn6203(m, kV, TT)
	a = m.M
	if qa == 0 {
		aE = TS
		aF = kV
		goto y
	}
	a1c = m.G1
	a1d = *(*int32)(unsafe.Add(a, uint32(a1c)+uint32(_consts[1])))
	a1e = m.Env.PyDict_SetItem(m, a1d, TT, qa)
	a = m.M
	if !(0 <= a1e) {
		hd = 0
		r = TS
		s = hd
		t = hd
		u = hd
		v = qa
		q = kV
		w = hd
		x = hd
		y = hd
		z = hd
		A = hd
		goto b
	}
	TU = *(*int32)(unsafe.Add(a, uint32(qa)))
	if 1073741823 < TU {
		goto jp
	}
	TV = TU + -1
	*(*int32)(unsafe.Add(a, uint32(qa))) = TV
	if TV != 0 {
		goto jp
	}
	m.Env.X_Py_Dealloc(m, qa)
	a = m.M
jp:
	TW = *(*int32)(unsafe.Add(a, uint32(kV)))
	if 1073741823 < TW {
		goto jq
	}
	TX = TW + -1
	*(*int32)(unsafe.Add(a, uint32(kV))) = TX
	if TX != 0 {
		goto jq
	}
	m.Env.X_Py_Dealloc(m, kV)
	a = m.M
jq:
	a1f = m.G1
	a1g = *(*int32)(unsafe.Add(a, uint32(a1f)+uint32(_consts[46])))
	qb = Fn6204(m, a1g)
	a = m.M
	if qb == 0 {
		L = 142
		N = 1
		O = 0
		goto c
	}
	a1h = m.G42
	qc = Fn6205(m, qb, a1h)
	a = m.M
	if qc == 0 {
		eq = 142
		er = qb
		es = 0
		goto V
	}
	TY = *(*int32)(unsafe.Add(a, uint32(qb)))
	if 1073741823 < TY {
		goto jr
	}
	TZ = TY + -1
	*(*int32)(unsafe.Add(a, uint32(qb))) = TZ
	if TZ != 0 {
		goto jr
	}
	m.Env.X_Py_Dealloc(m, qb)
	a = m.M
jr:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qc
	bw = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bw == 0 {
		bT = 142
		bU = 1
		bV = qc
		bW = 0
		goto L
	}
	T1 = *(*int32)(unsafe.Add(a, uint32(qc)))
	if 1073741823 < T1 {
		goto js
	}
	T2 = T1 + -1
	*(*int32)(unsafe.Add(a, uint32(qc))) = T2
	if T2 != 0 {
		goto js
	}
	m.Env.X_Py_Dealloc(m, qc)
	a = m.M
js:
	T3 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < T3 {
		goto r9
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = T3 + 1
r9:
	A6 = 142
	bx = Fn6206(m, bw)
	a = m.M
	if bx == 0 {
		aP9 = A6
		JM = bw
		aQa = 0
		goto f8
	}
	T4 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < T4 {
		goto jt
	}
	T5 = T4 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = T5
	if T5 != 0 {
		goto jt
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
jt:
	b9 = Fn6207(m, bx)
	a = m.M
	if b9 == 0 {
		he = 0
		r = A6
		s = he
		t = he
		u = he
		v = he
		q = bw
		w = he
		x = he
		y = he
		z = he
		A = bx
		goto b
	}
	T6 = 0
	T7 = m.G1
	T8 = *(*int32)(unsafe.Add(a, uint32(T7)+uint32(_consts[188])))
	a1i = *(*int32)(unsafe.Add(a, uint32(T7)+uint32(_consts[189])))
	a7 = Fn6208(m, b9, bx, T8, T8, a1i, T6)
	a = m.M
	if a7 == 0 {
		qd = 0
		r = A6
		s = qd
		t = qd
		u = qd
		v = b9
		q = bw
		w = qd
		x = T6
		y = qd
		z = qd
		A = bx
		goto b
	}
	if bx == bw {
		goto sa
	}
	a1j = m.G1
	a1k = m.Env.PyDict_SetItemString(m, a7, a1j+88111, bw)
	a = m.M
	if a1k < 0 {
		aP7 = A6
		aP8 = bw
		goto f9
	}
sa:
	T9 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < T9 {
		goto ju
	}
	Ua = T9 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = Ua
	if Ua != 0 {
		goto ju
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ju:
	dC = m.Env.PyDict_New(m)
	a = m.M
	if dC == 0 {
		JL = 143
		goto b8
	}
	Ub = m.G1
	a1l = *(*int32)(unsafe.Add(a, uint32(Ub)+uint32(_consts[190])))
	a1m = *(*int32)(unsafe.Add(a, uint32(Ub)+uint32(_consts[191])))
	a1n = m.Env.PyDict_SetItem(m, dC, a1l, a1m)
	a = m.M
	if a1n < 0 {
		goto ga
	}
	Uc = m.G1
	a1o = *(*int32)(unsafe.Add(a, uint32(Uc)+uint32(_consts[192])))
	a1p = *(*int32)(unsafe.Add(a, uint32(Uc)+uint32(_consts[193])))
	a1q = m.Env.PyDict_SetItem(m, dC, a1o, a1p)
	a = m.M
	if a1q < 0 {
		goto ga
	}
	tw = m.G1
	Ud = 0
	a1r = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[194])))
	a1s = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[189])))
	a1t = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[1])))
	a1u = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[195])))
	ex = Fn6209(m, tw+797136, Ud, a1r, Ud, a1s, a1t, a1u)
	a = m.M
	if ex == 0 {
		aP7 = 143
		aP8 = dC
		goto f9
	}
	a1v = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ex)+76)) = dC
	tx = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < tx {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = tx + 1
	if tx == 1073741823 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = tx
	if tx != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
de:
	a1w = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	a1x = m.G9
	a1y = m.G1
	Ue = *(*int32)(unsafe.Add(a, uint32(a1y)+uint32(_consts[196])))
	if a1w != a1x {
		goto sb
	}
	a1z = m.Env.PyDict_SetItem(m, a7, Ue, ex)
	a = m.M
	Uf = a1z
sc:
	if 0 <= Uf {
		goto sd
	}
	ty = 0
	e = ty
	d = b
	o = 143
	p = 1
	f = ex
	g = ty
	h = ty
	i = ty
	j = ty
	k = b9
	l = bx
	n = a7
	goto a
sb:
	a1A = m.Env.PyObject_SetItem(m, a7, Ue, ex)
	a = m.M
	Uf = a1A
	goto sc
sd:
	Ug = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < Ug {
		goto jv
	}
	Uh = Ug + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = Uh
	if Uh != 0 {
		goto jv
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
jv:
	Ui = 151
	hf = m.Env.PyDict_New(m)
	a = m.M
	if hf == 0 {
		JL = Ui
		goto b8
	}
	Uj = m.G1
	a1B = *(*int32)(unsafe.Add(a, uint32(Uj)+uint32(_consts[192])))
	a1C = *(*int32)(unsafe.Add(a, uint32(Uj)+uint32(_consts[197])))
	a1D = m.Env.PyDict_SetItem(m, hf, a1B, a1C)
	a = m.M
	if a1D < 0 {
		goto gb
	}
	tz = m.G1
	a1E = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[198])))
	Uk = 0
	a1F = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[189])))
	a1G = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[1])))
	a1H = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[199])))
	ey = Fn6209(m, tz+797152, 8, a1E, Uk, a1F, a1G, a1H)
	a = m.M
	if ey == Uk {
		goto gb
	}
	a1I = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ey)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ey)+76)) = hf
	tA = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < tA {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(hf))) = tA + 1
	if tA == 1073741823 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(hf))) = tA
	if tA != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
df:
	a1J = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	a1K = m.G9
	a1L = m.G1
	Ul = *(*int32)(unsafe.Add(a, uint32(a1L)+uint32(_consts[200])))
	if a1J != a1K {
		goto se
	}
	a1M = m.Env.PyDict_SetItem(m, a7, Ul, ey)
	a = m.M
	Um = a1M
sf:
	Un = 0
	if Un <= Um {
		goto sg
	}
	aP4 = 151
	aP5 = ey
	aP6 = Un
	goto gc
se:
	a1N = m.Env.PyObject_SetItem(m, a7, Ul, ey)
	a = m.M
	Um = a1N
	goto sf
sg:
	Uo = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < Uo {
		goto jw
	}
	Up = Uo + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = Up
	if Up != 0 {
		goto jw
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
jw:
	a1O = m.G1
	a1P = *(*int32)(unsafe.Add(a, uint32(a1O)+uint32(_consts[188])))
	kW = Fn6210(m, b9, a1P, bx, a7)
	a = m.M
	if kW == 0 {
		JL = 142
		goto b8
	}
	a1Q = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kW)
	a = m.M
	Uq = 0
	Ur = m.G1
	a1R = *(*int32)(unsafe.Add(a, uint32(Ur)+uint32(_consts[1])))
	a1S = *(*int32)(unsafe.Add(a, uint32(Ur)+uint32(_consts[188])))
	a1T = m.Env.PyDict_SetItem(m, a1R, a1S, kW)
	a = m.M
	if !(Uq <= a1T) {
		aP4 = 142
		aP5 = kW
		aP6 = Uq
		goto gc
	}
	Us = *(*int32)(unsafe.Add(a, uint32(kW)))
	if 1073741823 < Us {
		goto jx
	}
	Ut = Us + -1
	*(*int32)(unsafe.Add(a, uint32(kW))) = Ut
	if Ut != 0 {
		goto jx
	}
	m.Env.X_Py_Dealloc(m, kW)
	a = m.M
jx:
	Uu = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < Uu {
		goto jy
	}
	Uv = Uu + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = Uv
	if Uv != 0 {
		goto jy
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
jy:
	Uw = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < Uw {
		goto jz
	}
	Ux = Uw + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = Ux
	if Ux != 0 {
		goto jz
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
jz:
	Uy = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < Uy {
		goto jA
	}
	Uz = Uy + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = Uz
	if Uz != 0 {
		goto jA
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
jA:
	EO = 161
	ez = m.Env.PyDict_New(m)
	a = m.M
	if ez == 0 {
		ep = EO
		goto W
	}
	UA = m.G1
	a1U = *(*int32)(unsafe.Add(a, uint32(UA)+uint32(_consts[201])))
	a1V = *(*int32)(unsafe.Add(a, uint32(UA)+uint32(_consts[202])))
	a1W = m.Env.PyDict_SetItem(m, ez, a1U, a1V)
	a = m.M
	if a1W < 0 {
		goto b9
	}
	UB = m.G1
	a1X = *(*int32)(unsafe.Add(a, uint32(UB)+uint32(_consts[192])))
	a1Y = *(*int32)(unsafe.Add(a, uint32(UB)+uint32(_consts[179])))
	a1Z = m.Env.PyDict_SetItem(m, ez, a1X, a1Y)
	a = m.M
	if a1Z < 0 {
		goto b9
	}
	tB = m.G1
	EP = 0
	a10 = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[203])))
	a11 = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[189])))
	a12 = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[1])))
	a13 = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[204])))
	hg = Fn6209(m, tB+797168, EP, a10, EP, a11, a12, a13)
	a = m.M
	if hg == EP {
		goto b9
	}
	a14 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hg)+76)) = ez
	tC = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < tC {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = tC + 1
	if tC == 1073741823 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = tC
	if tC != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
dg:
	UC = m.G1
	a15 = *(*int32)(unsafe.Add(a, uint32(UC)+uint32(_consts[1])))
	a16 = *(*int32)(unsafe.Add(a, uint32(UC)+uint32(_consts[203])))
	a17 = m.Env.PyDict_SetItem(m, a15, a16, hg)
	a = m.M
	if !(0 <= a17) {
		hh = 0
		e = hh
		d = b
		o = EO
		p = 1
		f = hh
		g = hh
		h = hh
		i = hh
		j = hh
		k = hg
		l = hh
		n = hh
		goto a
	}
	UD = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < UD {
		goto jB
	}
	UE = UD + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = UE
	if UE != 0 {
		goto jB
	}
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
jB:
	EQ = 208
	eA = m.Env.PyDict_New(m)
	a = m.M
	if eA == 0 {
		ep = EQ
		goto W
	}
	UF = m.G1
	a18 = *(*int32)(unsafe.Add(a, uint32(UF)+uint32(_consts[201])))
	a19 = *(*int32)(unsafe.Add(a, uint32(UF)+uint32(_consts[205])))
	a2a = m.Env.PyDict_SetItem(m, eA, a18, a19)
	a = m.M
	if a2a < 0 {
		goto ca
	}
	UG = m.G1
	a2b = *(*int32)(unsafe.Add(a, uint32(UG)+uint32(_consts[192])))
	a2c = *(*int32)(unsafe.Add(a, uint32(UG)+uint32(_consts[179])))
	a2d = m.Env.PyDict_SetItem(m, eA, a2b, a2c)
	a = m.M
	if a2d < 0 {
		goto ca
	}
	tD = m.G1
	ER = 0
	a2e = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[206])))
	a2f = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[189])))
	a2g = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[1])))
	a2h = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[207])))
	hi = Fn6209(m, tD+797184, ER, a2e, ER, a2f, a2g, a2h)
	a = m.M
	if hi == ER {
		goto ca
	}
	a2i = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hi)+76)) = eA
	tE = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < tE {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = tE + 1
	if tE == 1073741823 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = tE
	if tE != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
dh:
	UH = m.G1
	a2j = *(*int32)(unsafe.Add(a, uint32(UH)+uint32(_consts[1])))
	a2k = *(*int32)(unsafe.Add(a, uint32(UH)+uint32(_consts[206])))
	a2l = m.Env.PyDict_SetItem(m, a2j, a2k, hi)
	a = m.M
	if !(0 <= a2l) {
		hj = 0
		e = hj
		d = b
		o = EQ
		p = 1
		f = hj
		g = hj
		h = hj
		i = hj
		j = hj
		k = hj
		l = hi
		n = hj
		goto a
	}
	UI = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < UI {
		goto jC
	}
	UJ = UI + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = UJ
	if UJ != 0 {
		goto jC
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
jC:
	ES = 232
	a2m = m.G1
	a2n = *(*int32)(unsafe.Add(a, uint32(a2m)+uint32(_consts[71])))
	tF = Fn6204(m, a2n)
	a = m.M
	if tF == 0 {
		ep = ES
		goto W
	}
	UK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = UK
	a2o = m.G1
	a2p = *(*int32)(unsafe.Add(a, uint32(a2o)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a2p
	qe = Fn6211(m, tF, b+52, -2147483647, UK)
	a = m.M
	UL = *(*int32)(unsafe.Add(a, uint32(tF)))
	if 1073741823 < UL {
		goto jD
	}
	UM = UL + -1
	*(*int32)(unsafe.Add(a, uint32(tF))) = UM
	if UM != 0 {
		goto jD
	}
	m.Env.X_Py_Dealloc(m, tF)
	a = m.M
jD:
	if qe == 0 {
		ax = ES
		ay = 1
		goto x
	}
	UN = m.G1
	a2q = *(*int32)(unsafe.Add(a, uint32(UN)+uint32(_consts[1])))
	a2r = *(*int32)(unsafe.Add(a, uint32(UN)+uint32(_consts[208])))
	a2s = m.Env.PyDict_SetItem(m, a2q, a2r, qe)
	a = m.M
	if !(0 <= a2s) {
		hk = 0
		e = hk
		d = b
		o = ES
		p = 1
		f = hk
		g = hk
		h = hk
		i = hk
		j = hk
		k = hk
		l = qe
		n = hk
		goto a
	}
	UO = *(*int32)(unsafe.Add(a, uint32(qe)))
	if 1073741823 < UO {
		goto jE
	}
	UP = UO + -1
	*(*int32)(unsafe.Add(a, uint32(qe))) = UP
	if UP != 0 {
		goto jE
	}
	m.Env.X_Py_Dealloc(m, qe)
	a = m.M
jE:
	a2t = m.G1
	a2u = *(*int32)(unsafe.Add(a, uint32(a2t)+uint32(_consts[54])))
	kX = Fn6204(m, a2u)
	a = m.M
	if kX == 0 {
		ax = 236
		ay = 1
		goto x
	}
	a2v = m.G1
	a2w = *(*int32)(unsafe.Add(a, uint32(a2v)+uint32(_consts[208])))
	qf = Fn6204(m, a2w)
	a = m.M
	if qf == 0 {
		hl = 0
		e = hl
		d = b
		o = 236
		p = 1
		f = hl
		g = hl
		h = hl
		i = hl
		j = hl
		k = hl
		l = kX
		n = hl
		goto a
	}
	qg = Fn6205(m, kX, qf)
	a = m.M
	if qg == 0 {
		kY = 0
		e = kY
		d = b
		o = 236
		p = 1
		f = kY
		g = kY
		h = kY
		i = kY
		j = kY
		k = kY
		l = kX
		n = qf
		goto a
	}
	UQ = *(*int32)(unsafe.Add(a, uint32(kX)))
	if 1073741823 < UQ {
		goto jF
	}
	UR = UQ + -1
	*(*int32)(unsafe.Add(a, uint32(kX))) = UR
	if UR != 0 {
		goto jF
	}
	m.Env.X_Py_Dealloc(m, kX)
	a = m.M
jF:
	US = *(*int32)(unsafe.Add(a, uint32(qf)))
	if 1073741823 < US {
		goto jG
	}
	UT = US + -1
	*(*int32)(unsafe.Add(a, uint32(qf))) = UT
	if UT != 0 {
		goto jG
	}
	m.Env.X_Py_Dealloc(m, qf)
	a = m.M
jG:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qg
	bc = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bc == 0 {
		hm = 0
		e = hm
		d = b
		o = 236
		p = 1
		f = hm
		g = hm
		h = hm
		i = hm
		j = hm
		k = qg
		l = hm
		n = hm
		goto a
	}
	UU = *(*int32)(unsafe.Add(a, uint32(qg)))
	if 1073741823 < UU {
		goto jH
	}
	UV = UU + -1
	*(*int32)(unsafe.Add(a, uint32(qg))) = UV
	if UV != 0 {
		goto jH
	}
	m.Env.X_Py_Dealloc(m, qg)
	a = m.M
jH:
	UW = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < UW {
		goto sh
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = UW + 1
sh:
	cI = Fn6206(m, bc)
	a = m.M
	if cI == 0 {
		kZ = 0
		e = kZ
		d = b
		o = 236
		p = 1
		f = kZ
		g = kZ
		h = kZ
		i = kZ
		j = kZ
		k = bc
		l = kZ
		n = bc
		goto a
	}
	UX = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < UX {
		goto jI
	}
	UY = UX + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = UY
	if UY != 0 {
		goto jI
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
jI:
	hn = Fn6207(m, cI)
	a = m.M
	if hn == 0 {
		k0 = 0
		e = k0
		d = b
		o = 236
		p = 1
		f = k0
		g = k0
		h = k0
		i = k0
		j = k0
		k = k0
		l = cI
		n = bc
		goto a
	}
	ET = m.G1
	UZ = *(*int32)(unsafe.Add(a, uint32(ET)+uint32(_consts[209])))
	a2x = *(*int32)(unsafe.Add(a, uint32(ET)+uint32(_consts[189])))
	a2y = *(*int32)(unsafe.Add(a, uint32(ET)+uint32(_consts[210])))
	by = Fn6208(m, hn, cI, UZ, UZ, a2x, a2y)
	a = m.M
	if by == 0 {
		qh = 0
		e = qh
		d = b
		o = 236
		p = 1
		f = qh
		g = qh
		h = qh
		i = qh
		j = qh
		k = hn
		l = cI
		n = bc
		goto a
	}
	if cI == bc {
		goto si
	}
	U0 = 0
	a2z = m.G1
	a2A = m.Env.PyDict_SetItemString(m, by, a2z+88111, bc)
	a = m.M
	if !(U0 <= a2A) {
		tG = 0
		jO = 236
		jP = tG
		jQ = tG
		jR = tG
		jS = tG
		jT = bc
		jU = tG
		jV = U0
		goto aj
	}
si:
	U1 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < U1 {
		goto jJ
	}
	U2 = U1 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = U2
	if U2 != 0 {
		goto jJ
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
jJ:
	tH = 243
	cJ = m.Env.PyDict_New(m)
	a = m.M
	if cJ == 0 {
		Dt = tH
		goto bp
	}
	U3 = m.G1
	a2B = *(*int32)(unsafe.Add(a, uint32(U3)+uint32(_consts[211])))
	a2C = *(*int32)(unsafe.Add(a, uint32(U3)+uint32(_consts[212])))
	a2D = m.Env.PyDict_SetItem(m, cJ, a2B, a2C)
	a = m.M
	if a2D < 0 {
		jM = tH
		jN = cJ
		goto ak
	}
	U4 = m.G1
	a2E = *(*int32)(unsafe.Add(a, uint32(U4)+uint32(_consts[192])))
	a2F = *(*int32)(unsafe.Add(a, uint32(U4)+uint32(_consts[193])))
	a2G = m.Env.PyDict_SetItem(m, cJ, a2E, a2F)
	a = m.M
	if a2G < 0 {
		jM = tH
		jN = cJ
		goto ak
	}
	tI = m.G1
	EU = 0
	a2H = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[213])))
	a2I = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[189])))
	a2J = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[1])))
	a2K = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[214])))
	eB = Fn6209(m, tI+797200, EU, a2H, EU, a2I, a2J, a2K)
	a = m.M
	if eB == EU {
		jM = tH
		jN = cJ
		goto ak
	}
	a2L = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eB)+76)) = cJ
	tJ = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < tJ {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = tJ + 1
	if tJ == 1073741823 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = tJ
	if tJ != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
di:
	a2M = *(*int32)(unsafe.Add(a, uint32(by)+4))
	a2N = m.G9
	a2O = m.G1
	U5 = *(*int32)(unsafe.Add(a, uint32(a2O)+uint32(_consts[196])))
	if a2M != a2N {
		goto sj
	}
	a2P = m.Env.PyDict_SetItem(m, by, U5, eB)
	a = m.M
	U6 = a2P
sk:
	if 0 <= U6 {
		goto sl
	}
	qi = 0
	jO = tH
	jP = eB
	jQ = qi
	jR = qi
	jS = qi
	jT = qi
	jU = qi
	jV = qi
	goto aj
sj:
	a2Q = m.Env.PyObject_SetItem(m, by, U5, eB)
	a = m.M
	U6 = a2Q
	goto sk
sl:
	U7 = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < U7 {
		goto jK
	}
	U8 = U7 + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = U8
	if U8 != 0 {
		goto jK
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
jK:
	EV = 246
	ho = m.Env.PyDict_New(m)
	a = m.M
	if ho == 0 {
		Dt = EV
		goto bp
	}
	U9 = 0
	Va = m.G1
	a2R = *(*int32)(unsafe.Add(a, uint32(Va)+uint32(_consts[192])))
	a2S = *(*int32)(unsafe.Add(a, uint32(Va)+uint32(_consts[208])))
	a2T = m.Env.PyDict_SetItem(m, ho, a2R, a2S)
	a = m.M
	if a2T < U9 {
		aP3 = U9
		goto gd
	}
	EW = 0
	tK = m.G1
	a2U = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[215])))
	a2V = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[189])))
	a2W = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[1])))
	a2X = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[216])))
	eC = Fn6209(m, tK+797216, 8, a2U, EW, a2V, a2W, a2X)
	a = m.M
	if eC == EW {
		aP3 = EW
		goto gd
	}
	a2Y = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eC)+76)) = ho
	tL = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < tL {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(ho))) = tL + 1
	if tL == 1073741823 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(ho))) = tL
	if tL != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
dj:
	a2Z = *(*int32)(unsafe.Add(a, uint32(by)+4))
	a20 = m.G9
	a21 = m.G1
	Vb = *(*int32)(unsafe.Add(a, uint32(a21)+uint32(_consts[217])))
	if a2Z != a20 {
		goto sm
	}
	a22 = m.Env.PyDict_SetItem(m, by, Vb, eC)
	a = m.M
	Vc = a22
sn:
	if 0 <= Vc {
		goto so
	}
	qj = 0
	jO = EV
	jP = qj
	jQ = qj
	jR = qj
	jS = qj
	jT = eC
	jU = qj
	jV = qj
	goto aj
sm:
	a23 = m.Env.PyObject_SetItem(m, by, Vb, eC)
	a = m.M
	Vc = a23
	goto sn
so:
	Vd = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < Vd {
		goto jL
	}
	Ve = Vd + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = Ve
	if Ve != 0 {
		goto jL
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
jL:
	k1 = 249
	bO = m.Env.PyDict_New(m)
	a = m.M
	if bO == 0 {
		Dt = k1
		goto bp
	}
	Vf = m.G1
	a24 = *(*int32)(unsafe.Add(a, uint32(Vf)+uint32(_consts[218])))
	a25 = *(*int32)(unsafe.Add(a, uint32(Vf)+uint32(_consts[219])))
	a26 = m.Env.PyDict_SetItem(m, bO, a24, a25)
	a = m.M
	if a26 < 0 {
		jM = k1
		jN = bO
		goto ak
	}
	Vg = m.G1
	a27 = *(*int32)(unsafe.Add(a, uint32(Vg)+uint32(_consts[220])))
	a28 = *(*int32)(unsafe.Add(a, uint32(Vg)+uint32(_consts[221])))
	a29 = m.Env.PyDict_SetItem(m, bO, a27, a28)
	a = m.M
	if a29 < 0 {
		jM = k1
		jN = bO
		goto ak
	}
	Vh = m.G1
	a3a = *(*int32)(unsafe.Add(a, uint32(Vh)+uint32(_consts[222])))
	a3b = *(*int32)(unsafe.Add(a, uint32(Vh)+uint32(_consts[223])))
	a3c = m.Env.PyDict_SetItem(m, bO, a3a, a3b)
	a = m.M
	if a3c < 0 {
		jM = k1
		jN = bO
		goto ak
	}
	Vi = m.G1
	a3d = *(*int32)(unsafe.Add(a, uint32(Vi)+uint32(_consts[192])))
	a3e = *(*int32)(unsafe.Add(a, uint32(Vi)+uint32(_consts[224])))
	a3f = m.Env.PyDict_SetItem(m, bO, a3d, a3e)
	a = m.M
	if a3f < 0 {
		jM = k1
		jN = bO
		goto ak
	}
	tM = m.G1
	a3g = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[225])))
	Vj = 0
	a3h = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[189])))
	a3i = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[1])))
	a3j = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[226])))
	eD = Fn6209(m, tM+797232, 8, a3g, Vj, a3h, a3i, a3j)
	a = m.M
	if eD == Vj {
		jM = k1
		jN = bO
		goto ak
	}
	a3k = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eD)+76)) = bO
	tN = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < tN {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = tN + 1
	if tN == 1073741823 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = tN
	if tN != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
dk:
	a3l = *(*int32)(unsafe.Add(a, uint32(by)+4))
	a3m = m.G9
	a3n = m.G1
	Vk = *(*int32)(unsafe.Add(a, uint32(a3n)+uint32(_consts[227])))
	if a3l != a3m {
		goto sp
	}
	a3o = m.Env.PyDict_SetItem(m, by, Vk, eD)
	a = m.M
	Vl = a3o
sq:
	if 0 <= Vl {
		goto sr
	}
	qk = 0
	jO = k1
	jP = eD
	jQ = qk
	jR = qk
	jS = qk
	jT = qk
	jU = qk
	jV = qk
	goto aj
sp:
	a3p = m.Env.PyObject_SetItem(m, by, Vk, eD)
	a = m.M
	Vl = a3p
	goto sq
sr:
	Vm = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < Vm {
		goto jM
	}
	Vn = Vm + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = Vn
	if Vn != 0 {
		goto jM
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
jM:
	Vo = 236
	a3q = m.G1
	a3r = *(*int32)(unsafe.Add(a, uint32(a3q)+uint32(_consts[209])))
	k2 = Fn6210(m, hn, a3r, cI, by)
	a = m.M
	if k2 == 0 {
		Dt = Vo
		goto bp
	}
	a3s = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k2)
	a = m.M
	Vp = m.G1
	a3t = *(*int32)(unsafe.Add(a, uint32(Vp)+uint32(_consts[1])))
	a3u = *(*int32)(unsafe.Add(a, uint32(Vp)+uint32(_consts[209])))
	a3v = m.Env.PyDict_SetItem(m, a3t, a3u, k2)
	a = m.M
	if !(0 <= a3v) {
		ql = 0
		jO = Vo
		jP = k2
		jQ = ql
		jR = ql
		jS = ql
		jT = ql
		jU = ql
		jV = ql
		goto aj
	}
	Vq = *(*int32)(unsafe.Add(a, uint32(k2)))
	if 1073741823 < Vq {
		goto jN
	}
	Vr = Vq + -1
	*(*int32)(unsafe.Add(a, uint32(k2))) = Vr
	if Vr != 0 {
		goto jN
	}
	m.Env.X_Py_Dealloc(m, k2)
	a = m.M
jN:
	Vs = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < Vs {
		goto jO
	}
	Vt = Vs + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = Vt
	if Vt != 0 {
		goto jO
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
jO:
	Vu = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < Vu {
		goto jP
	}
	Vv = Vu + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = Vv
	if Vv != 0 {
		goto jP
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
jP:
	Vw = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < Vw {
		goto jQ
	}
	Vx = Vw + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = Vx
	if Vx != 0 {
		goto jQ
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
jQ:
	EX = 259
	eE = m.Env.PyDict_New(m)
	a = m.M
	if eE == 0 {
		ep = EX
		goto W
	}
	Vy = m.G1
	a3w = *(*int32)(unsafe.Add(a, uint32(Vy)+uint32(_consts[228])))
	a3x = *(*int32)(unsafe.Add(a, uint32(Vy)+uint32(_consts[229])))
	a3y = m.Env.PyDict_SetItem(m, eE, a3w, a3x)
	a = m.M
	if a3y < 0 {
		goto cb
	}
	Vz = m.G1
	a3z = *(*int32)(unsafe.Add(a, uint32(Vz)+uint32(_consts[192])))
	a3A = *(*int32)(unsafe.Add(a, uint32(Vz)+uint32(_consts[230])))
	a3B = m.Env.PyDict_SetItem(m, eE, a3z, a3A)
	a = m.M
	if a3B < 0 {
		goto cb
	}
	tO = m.G1
	EY = 0
	a3C = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[231])))
	a3D = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[189])))
	a3E = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[1])))
	a3F = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[232])))
	hp = Fn6209(m, tO+797248, EY, a3C, EY, a3D, a3E, a3F)
	a = m.M
	if hp == EY {
		goto cb
	}
	a3G = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hp)+76)) = eE
	tP = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < tP {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = tP + 1
	if tP == 1073741823 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = tP
	if tP != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
dl:
	VA = m.G1
	a3H = *(*int32)(unsafe.Add(a, uint32(VA)+uint32(_consts[1])))
	a3I = *(*int32)(unsafe.Add(a, uint32(VA)+uint32(_consts[231])))
	a3J = m.Env.PyDict_SetItem(m, a3H, a3I, hp)
	a = m.M
	if !(0 <= a3J) {
		hq = 0
		e = hq
		d = b
		o = EX
		p = 1
		f = hq
		g = hq
		h = hq
		i = hq
		j = hq
		k = hp
		l = hq
		n = hq
		goto a
	}
	VB = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < VB {
		goto jR
	}
	VC = VB + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = VC
	if VC != 0 {
		goto jR
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
jR:
	EZ = 276
	dD = m.Env.PyDict_New(m)
	a = m.M
	if dD == 0 {
		ep = EZ
		goto W
	}
	VD = m.G1
	a3K = *(*int32)(unsafe.Add(a, uint32(VD)+uint32(_consts[233])))
	a3L = *(*int32)(unsafe.Add(a, uint32(VD)+uint32(_consts[234])))
	a3M = m.Env.PyDict_SetItem(m, dD, a3K, a3L)
	a = m.M
	if a3M < 0 {
		goto bq
	}
	VE = m.G1
	a3N = *(*int32)(unsafe.Add(a, uint32(VE)+uint32(_consts[235])))
	a3O = *(*int32)(unsafe.Add(a, uint32(VE)+uint32(_consts[236])))
	a3P = m.Env.PyDict_SetItem(m, dD, a3N, a3O)
	a = m.M
	if a3P < 0 {
		goto bq
	}
	VF = m.G1
	a3Q = *(*int32)(unsafe.Add(a, uint32(VF)+uint32(_consts[192])))
	a3R = *(*int32)(unsafe.Add(a, uint32(VF)+uint32(_consts[236])))
	a3S = m.Env.PyDict_SetItem(m, dD, a3Q, a3R)
	a = m.M
	if a3S < 0 {
		goto bq
	}
	tQ = m.G1
	E0 = 0
	a3T = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[237])))
	a3U = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[189])))
	a3V = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[1])))
	a3W = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[238])))
	hr = Fn6209(m, tQ+797264, E0, a3T, E0, a3U, a3V, a3W)
	a = m.M
	if hr == E0 {
		goto bq
	}
	a3X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hr)+76)) = dD
	tR = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < tR {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = tR + 1
	if tR == 1073741823 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = tR
	if tR != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
dm:
	VG = m.G1
	a3Y = *(*int32)(unsafe.Add(a, uint32(VG)+uint32(_consts[1])))
	a3Z = *(*int32)(unsafe.Add(a, uint32(VG)+uint32(_consts[237])))
	a30 = m.Env.PyDict_SetItem(m, a3Y, a3Z, hr)
	a = m.M
	if !(0 <= a30) {
		hs = 0
		e = hs
		d = b
		o = EZ
		p = 1
		f = hs
		g = hs
		h = hs
		i = hs
		j = hs
		k = hs
		l = hr
		n = hs
		goto a
	}
	VH = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < VH {
		goto jS
	}
	VI = VH + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = VI
	if VI != 0 {
		goto jS
	}
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
jS:
	A7 = m.G1
	a31 = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[4])))
	VJ = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[239])))
	a32 = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[189])))
	a33 = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[240])))
	av = Fn6208(m, 0, a31, VJ, VJ, a32, a33)
	a = m.M
	if av == 0 {
		ax = 296
		ay = 1
		goto x
	}
	eF = m.Env.PyDict_New(m)
	a = m.M
	if eF == 0 {
		ht = 0
		e = ht
		d = b
		o = 307
		p = 1
		f = ht
		g = ht
		h = ht
		i = ht
		j = ht
		k = ht
		l = av
		n = ht
		goto a
	}
	VK = m.G1
	a34 = *(*int32)(unsafe.Add(a, uint32(VK)+uint32(_consts[241])))
	a35 = *(*int32)(unsafe.Add(a, uint32(VK)+uint32(_consts[242])))
	a36 = m.Env.PyDict_SetItem(m, eF, a34, a35)
	a = m.M
	if a36 < 0 {
		goto cc
	}
	VL = m.G1
	a37 = *(*int32)(unsafe.Add(a, uint32(VL)+uint32(_consts[192])))
	a38 = *(*int32)(unsafe.Add(a, uint32(VL)+uint32(_consts[193])))
	a39 = m.Env.PyDict_SetItem(m, eF, a37, a38)
	a = m.M
	if a39 < 0 {
		goto cc
	}
	tS = m.G1
	E1 = 0
	a4a = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[243])))
	a4b = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[189])))
	a4c = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[1])))
	a4d = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[244])))
	eG = Fn6209(m, tS+797280, E1, a4a, E1, a4b, a4c, a4d)
	a = m.M
	if eG == E1 {
		goto cc
	}
	a4e = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eG)+76)) = eF
	tT = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < tT {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = tT + 1
	if tT == 1073741823 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = tT
	if tT != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
dn:
	a4f = *(*int32)(unsafe.Add(a, uint32(av)+4))
	a4g = m.G9
	a4h = m.G1
	VM = *(*int32)(unsafe.Add(a, uint32(a4h)+uint32(_consts[196])))
	if a4f != a4g {
		goto ss
	}
	a4i = m.Env.PyDict_SetItem(m, av, VM, eG)
	a = m.M
	VN = a4i
st:
	VO = 0
	if VO <= VN {
		goto su
	}
	aPJ = 307
	aPK = eG
	aPL = VO
	goto gg
ss:
	a4j = m.Env.PyObject_SetItem(m, av, VM, eG)
	a = m.M
	VN = a4j
	goto st
su:
	VP = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < VP {
		goto jT
	}
	VQ = VP + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = VQ
	if VQ != 0 {
		goto jT
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
jT:
	eH = m.Env.PyDict_New(m)
	a = m.M
	if eH == 0 {
		JJ = 310
		JK = 0
		goto cd
	}
	VR = 0
	VS = m.G1
	a4k = *(*int32)(unsafe.Add(a, uint32(VS)+uint32(_consts[192])))
	a4l = *(*int32)(unsafe.Add(a, uint32(VS)+uint32(_consts[193])))
	a4m = m.Env.PyDict_SetItem(m, eH, a4k, a4l)
	a = m.M
	if !(VR <= a4m) {
		aPG = 310
		aPH = eH
		aPI = VR
		goto gh
	}
	tU = m.G1
	a4n = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[245])))
	a4o = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[189])))
	a4p = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[1])))
	a4q = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[246])))
	eI = Fn6209(m, tU+797296, 8, a4n, 0, a4o, a4p, a4q)
	a = m.M
	if eI == 0 {
		aPE = 310
		aPF = eH
		goto gi
	}
	a4r = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eI)+76)) = eH
	tV = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < tV {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = tV + 1
	if tV == 1073741823 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = tV
	if tV != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
do:
	a4s = *(*int32)(unsafe.Add(a, uint32(av)+4))
	a4t = m.G9
	a4u = m.G1
	VT = *(*int32)(unsafe.Add(a, uint32(a4u)+uint32(_consts[217])))
	if a4s != a4t {
		goto sv
	}
	a4v = m.Env.PyDict_SetItem(m, av, VT, eI)
	a = m.M
	VU = a4v
sw:
	VV = 0
	if VV <= VU {
		goto sx
	}
	qm = 0
	e = qm
	d = b
	o = 310
	p = 1
	f = qm
	g = qm
	h = qm
	i = qm
	j = qm
	k = eI
	l = av
	n = VV
	goto a
sv:
	a4w = m.Env.PyObject_SetItem(m, av, VT, eI)
	a = m.M
	VU = a4w
	goto sw
sx:
	VW = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < VW {
		goto jU
	}
	VX = VW + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = VX
	if VX != 0 {
		goto jU
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
jU:
	VY = 313
	eJ = m.Env.PyDict_New(m)
	a = m.M
	if eJ == 0 {
		JJ = VY
		JK = 0
		goto cd
	}
	VZ = m.G1
	a4x = *(*int32)(unsafe.Add(a, uint32(VZ)+uint32(_consts[247])))
	a4y = *(*int32)(unsafe.Add(a, uint32(VZ)+uint32(_consts[248])))
	a4z = m.Env.PyDict_SetItem(m, eJ, a4x, a4y)
	a = m.M
	if a4z < 0 {
		goto ce
	}
	V0 = m.G1
	a4A = *(*int32)(unsafe.Add(a, uint32(V0)+uint32(_consts[192])))
	a4B = *(*int32)(unsafe.Add(a, uint32(V0)+uint32(_consts[193])))
	a4C = m.Env.PyDict_SetItem(m, eJ, a4A, a4B)
	a = m.M
	if a4C < 0 {
		goto ce
	}
	tW = m.G1
	a4D = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[249])))
	V1 = 0
	a4E = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[189])))
	a4F = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[1])))
	a4G = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[250])))
	eK = Fn6209(m, tW+797312, 8, a4D, V1, a4E, a4F, a4G)
	a = m.M
	if eK == V1 {
		goto ce
	}
	a4H = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eK)+76)) = eJ
	tX = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < tX {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(eJ))) = tX + 1
	if tX == 1073741823 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(eJ))) = tX
	if tX != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
dp:
	a4I = *(*int32)(unsafe.Add(a, uint32(av)+4))
	a4J = m.G9
	a4K = m.G1
	V2 = *(*int32)(unsafe.Add(a, uint32(a4K)+uint32(_consts[227])))
	if a4I != a4J {
		goto sy
	}
	a4L = m.Env.PyDict_SetItem(m, av, V2, eK)
	a = m.M
	V3 = a4L
sz:
	V4 = 0
	if V4 <= V3 {
		goto sA
	}
	aPJ = 313
	aPK = eK
	aPL = V4
	goto gg
sy:
	a4M = m.Env.PyObject_SetItem(m, av, V2, eK)
	a = m.M
	V3 = a4M
	goto sz
sA:
	V5 = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < V5 {
		goto jV
	}
	V6 = V5 + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = V6
	if V6 != 0 {
		goto jV
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
jV:
	cK = m.Env.PyDict_New(m)
	a = m.M
	if cK == 0 {
		JJ = 316
		JK = 0
		goto cd
	}
	V7 = 0
	V8 = m.G1
	a4N = *(*int32)(unsafe.Add(a, uint32(V8)+uint32(_consts[251])))
	a4O = *(*int32)(unsafe.Add(a, uint32(V8)+uint32(_consts[208])))
	a4P = m.Env.PyDict_SetItem(m, cK, a4N, a4O)
	a = m.M
	if a4P < V7 {
		JI = V7
		goto cf
	}
	V9 = 0
	Wa = m.G1
	a4Q = *(*int32)(unsafe.Add(a, uint32(Wa)+uint32(_consts[252])))
	a4R = *(*int32)(unsafe.Add(a, uint32(Wa)+uint32(_consts[248])))
	a4S = m.Env.PyDict_SetItem(m, cK, a4Q, a4R)
	a = m.M
	if a4S < V9 {
		JI = V9
		goto cf
	}
	Wb = 0
	Wc = m.G1
	a4T = *(*int32)(unsafe.Add(a, uint32(Wc)+uint32(_consts[192])))
	a4U = *(*int32)(unsafe.Add(a, uint32(Wc)+uint32(_consts[208])))
	a4V = m.Env.PyDict_SetItem(m, cK, a4T, a4U)
	a = m.M
	if a4V < Wb {
		JI = Wb
		goto cf
	}
	tY = m.G1
	Wd = 0
	a4W = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[253])))
	a4X = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[189])))
	a4Y = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[1])))
	a4Z = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[254])))
	eL = Fn6209(m, tY+797328, Wd, a4W, Wd, a4X, a4Y, a4Z)
	a = m.M
	if eL == 0 {
		aPE = 316
		aPF = cK
		goto gi
	}
	a40 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eL)+76)) = cK
	tZ = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < tZ {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = tZ + 1
	if tZ == 1073741823 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = tZ
	if tZ != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
dq:
	a41 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	a42 = m.G9
	a43 = m.G1
	We = *(*int32)(unsafe.Add(a, uint32(a43)+uint32(_consts[255])))
	if a41 != a42 {
		goto sB
	}
	a44 = m.Env.PyDict_SetItem(m, av, We, eL)
	a = m.M
	Wf = a44
sC:
	Wg = 0
	if Wg <= Wf {
		goto sD
	}
	qn = 0
	e = qn
	d = b
	o = 316
	p = 1
	f = qn
	g = qn
	h = qn
	i = qn
	j = qn
	k = eL
	l = av
	n = Wg
	goto a
sB:
	a45 = m.Env.PyObject_SetItem(m, av, We, eL)
	a = m.M
	Wf = a45
	goto sC
sD:
	Wh = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < Wh {
		goto jW
	}
	Wi = Wh + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = Wi
	if Wi != 0 {
		goto jW
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
jW:
	Wj = m.G1
	a46 = *(*int32)(unsafe.Add(a, uint32(Wj)+uint32(_consts[4])))
	a47 = *(*int32)(unsafe.Add(a, uint32(Wj)+uint32(_consts[239])))
	a48 = m.G8
	k3 = Fn6210(m, a48, a47, a46, av)
	a = m.M
	if k3 == 0 {
		aPB = 296
		aPC = 1
		aPD = 0
		goto gj
	}
	a49 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k3)
	a = m.M
	Wk = m.G1
	a5a = *(*int32)(unsafe.Add(a, uint32(Wk)+uint32(_consts[1])))
	a5b = *(*int32)(unsafe.Add(a, uint32(Wk)+uint32(_consts[239])))
	a5c = m.Env.PyDict_SetItem(m, a5a, a5b, k3)
	a = m.M
	if !(0 <= a5c) {
		k4 = 0
		e = k4
		d = b
		o = 296
		p = 1
		f = k4
		g = k4
		h = k4
		i = k4
		j = k4
		k = k3
		l = av
		n = k4
		goto a
	}
	Wl = *(*int32)(unsafe.Add(a, uint32(k3)))
	if 1073741823 < Wl {
		goto jX
	}
	Wm = Wl + -1
	*(*int32)(unsafe.Add(a, uint32(k3))) = Wm
	if Wm != 0 {
		goto jX
	}
	m.Env.X_Py_Dealloc(m, k3)
	a = m.M
jX:
	Wn = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < Wn {
		goto jY
	}
	Wo = Wn + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = Wo
	if Wo != 0 {
		goto jY
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
jY:
	Wp = 321
	qo = m.Env.PyDict_New(m)
	a = m.M
	if qo == 0 {
		ep = Wp
		goto W
	}
	Wq = m.G1
	a5d = *(*int32)(unsafe.Add(a, uint32(Wq)+uint32(_consts[1])))
	a5e = *(*int32)(unsafe.Add(a, uint32(Wq)+uint32(_consts[256])))
	a5f = m.Env.PyDict_SetItem(m, a5d, a5e, qo)
	a = m.M
	if !(0 <= a5f) {
		hu = 0
		e = hu
		d = b
		o = Wp
		p = 1
		f = hu
		g = hu
		h = hu
		i = hu
		j = hu
		k = hu
		l = qo
		n = hu
		goto a
	}
	Wr = *(*int32)(unsafe.Add(a, uint32(qo)))
	if 1073741823 < Wr {
		goto jZ
	}
	Ws = Wr + -1
	*(*int32)(unsafe.Add(a, uint32(qo))) = Ws
	if Ws != 0 {
		goto jZ
	}
	m.Env.X_Py_Dealloc(m, qo)
	a = m.M
jZ:
	E2 = 324
	eM = m.Env.PyDict_New(m)
	a = m.M
	if eM == 0 {
		ep = E2
		goto W
	}
	Wt = m.G1
	a5g = *(*int32)(unsafe.Add(a, uint32(Wt)+uint32(_consts[201])))
	a5h = *(*int32)(unsafe.Add(a, uint32(Wt)+uint32(_consts[257])))
	a5i = m.Env.PyDict_SetItem(m, eM, a5g, a5h)
	a = m.M
	if a5i < 0 {
		goto cg
	}
	Wu = m.G1
	a5j = *(*int32)(unsafe.Add(a, uint32(Wu)+uint32(_consts[192])))
	a5k = *(*int32)(unsafe.Add(a, uint32(Wu)+uint32(_consts[115])))
	a5l = m.Env.PyDict_SetItem(m, eM, a5j, a5k)
	a = m.M
	if a5l < 0 {
		goto cg
	}
	t0 = m.G1
	E3 = 0
	a5m = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[258])))
	a5n = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[189])))
	a5o = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[1])))
	a5p = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[259])))
	hv = Fn6209(m, t0+797344, E3, a5m, E3, a5n, a5o, a5p)
	a = m.M
	if hv == E3 {
		goto cg
	}
	a5q = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hv)+76)) = eM
	t1 = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < t1 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(eM))) = t1 + 1
	if t1 == 1073741823 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(eM))) = t1
	if t1 != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
dr:
	Wv = m.G1
	a5r = *(*int32)(unsafe.Add(a, uint32(Wv)+uint32(_consts[1])))
	a5s = *(*int32)(unsafe.Add(a, uint32(Wv)+uint32(_consts[258])))
	a5t = m.Env.PyDict_SetItem(m, a5r, a5s, hv)
	a = m.M
	if !(0 <= a5t) {
		hw = 0
		e = hw
		d = b
		o = E2
		p = 1
		f = hw
		g = hw
		h = hw
		i = hw
		j = hw
		k = hv
		l = hw
		n = hw
		goto a
	}
	Ww = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < Ww {
		goto j0
	}
	Wx = Ww + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = Wx
	if Wx != 0 {
		goto j0
	}
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
j0:
	E4 = 347
	eN = m.Env.PyDict_New(m)
	a = m.M
	if eN == 0 {
		ep = E4
		goto W
	}
	Wy = m.G1
	a5u = *(*int32)(unsafe.Add(a, uint32(Wy)+uint32(_consts[260])))
	a5v = *(*int32)(unsafe.Add(a, uint32(Wy)+uint32(_consts[257])))
	a5w = m.Env.PyDict_SetItem(m, eN, a5u, a5v)
	a = m.M
	if a5w < 0 {
		goto ch
	}
	Wz = m.G1
	a5x = *(*int32)(unsafe.Add(a, uint32(Wz)+uint32(_consts[192])))
	a5y = *(*int32)(unsafe.Add(a, uint32(Wz)+uint32(_consts[257])))
	a5z = m.Env.PyDict_SetItem(m, eN, a5x, a5y)
	a = m.M
	if a5z < 0 {
		goto ch
	}
	t2 = m.G1
	E5 = 0
	a5A = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[261])))
	a5B = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[189])))
	a5C = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[1])))
	a5D = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[262])))
	hx = Fn6209(m, t2+797360, E5, a5A, E5, a5B, a5C, a5D)
	a = m.M
	if hx == E5 {
		goto ch
	}
	a5E = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hx)+76)) = eN
	t3 = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < t3 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(eN))) = t3 + 1
	if t3 == 1073741823 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(eN))) = t3
	if t3 != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
ds:
	WA = m.G1
	a5F = *(*int32)(unsafe.Add(a, uint32(WA)+uint32(_consts[1])))
	a5G = *(*int32)(unsafe.Add(a, uint32(WA)+uint32(_consts[261])))
	a5H = m.Env.PyDict_SetItem(m, a5F, a5G, hx)
	a = m.M
	if !(0 <= a5H) {
		hy = 0
		e = hy
		d = b
		o = E4
		p = 1
		f = hy
		g = hy
		h = hy
		i = hy
		j = hy
		k = hy
		l = hx
		n = hy
		goto a
	}
	WB = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < WB {
		goto j1
	}
	WC = WB + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = WC
	if WC != 0 {
		goto j1
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
j1:
	A8 = 358
	aI = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if aI == 0 {
		ep = A8
		goto W
	}
	a5I = m.G1
	a5J = *(*int32)(unsafe.Add(a, uint32(a5I)+uint32(_consts[61])))
	a5K = m.G5
	a5L = m.Env.PyDict_SetItem(m, aI, a5J, a5K)
	a = m.M
	if a5L < 0 {
		goto ac
	}
	a5M = m.G1
	a5N = *(*int32)(unsafe.Add(a, uint32(a5M)+uint32(_consts[263])))
	a5O = m.G5
	a5P = m.Env.PyDict_SetItem(m, aI, a5N, a5O)
	a = m.M
	if a5P < 0 {
		goto ac
	}
	a5Q = m.G1
	a5R = *(*int32)(unsafe.Add(a, uint32(a5Q)+uint32(_consts[264])))
	a5S = m.G5
	a5T = m.Env.PyDict_SetItem(m, aI, a5R, a5S)
	a = m.M
	if a5T < 0 {
		goto ac
	}
	a5U = m.G1
	a5V = *(*int32)(unsafe.Add(a, uint32(a5U)+uint32(_consts[265])))
	a5W = m.G26
	a5X = m.Env.PyDict_SetItem(m, aI, a5V, a5W)
	a = m.M
	if a5X < 0 {
		goto ac
	}
	a5Y = m.G1
	a5Z = *(*int32)(unsafe.Add(a, uint32(a5Y)+uint32(_consts[266])))
	a50 = m.G14
	a51 = m.Env.PyDict_SetItem(m, aI, a5Z, a50)
	a = m.M
	if a51 < 0 {
		goto ac
	}
	a52 = m.G1
	a53 = *(*int32)(unsafe.Add(a, uint32(a52)+uint32(_consts[267])))
	a54 = m.G14
	a55 = m.Env.PyDict_SetItem(m, aI, a53, a54)
	a = m.M
	if a55 < 0 {
		goto ac
	}
	a56 = m.G1
	a57 = *(*int32)(unsafe.Add(a, uint32(a56)+uint32(_consts[268])))
	a58 = m.G14
	a59 = m.Env.PyDict_SetItem(m, aI, a57, a58)
	a = m.M
	if a59 < 0 {
		goto ac
	}
	a6a = m.G1
	a6b = *(*int32)(unsafe.Add(a, uint32(a6a)+uint32(_consts[269])))
	a6c = m.G26
	a6d = m.Env.PyDict_SetItem(m, aI, a6b, a6c)
	a = m.M
	if a6d < 0 {
		goto ac
	}
	a6e = m.G1
	a6f = *(*int32)(unsafe.Add(a, uint32(a6e)+uint32(_consts[270])))
	a6g = m.G5
	a6h = m.Env.PyDict_SetItem(m, aI, a6f, a6g)
	a = m.M
	if a6h < 0 {
		goto ac
	}
	a6i = m.G1
	a6j = *(*int32)(unsafe.Add(a, uint32(a6i)+uint32(_consts[271])))
	a6k = m.G14
	a6l = m.Env.PyDict_SetItem(m, aI, a6j, a6k)
	a = m.M
	if a6l < 0 {
		goto gk
	}
	aJ = m.Env.X_PyDict_NewPresized(m, int32(12))
	a = m.M
	if aJ == 0 {
		goto gk
	}
	WD = m.G1
	a6m = *(*int32)(unsafe.Add(a, uint32(WD)+uint32(_consts[61])))
	a6n = *(*int32)(unsafe.Add(a, uint32(WD)+uint32(_consts[272])))
	a6o = m.Env.PyDict_SetItem(m, aJ, a6m, a6n)
	a = m.M
	if a6o < 0 {
		goto P
	}
	WE = m.G1
	a6p = *(*int32)(unsafe.Add(a, uint32(WE)+uint32(_consts[273])))
	a6q = *(*int32)(unsafe.Add(a, uint32(WE)+uint32(_consts[257])))
	a6r = m.Env.PyDict_SetItem(m, aJ, a6p, a6q)
	a = m.M
	if a6r < 0 {
		goto P
	}
	WF = m.G1
	a6s = *(*int32)(unsafe.Add(a, uint32(WF)+uint32(_consts[263])))
	a6t = *(*int32)(unsafe.Add(a, uint32(WF)+uint32(_consts[274])))
	a6u = m.Env.PyDict_SetItem(m, aJ, a6s, a6t)
	a = m.M
	if a6u < 0 {
		goto P
	}
	WG = m.G1
	a6v = *(*int32)(unsafe.Add(a, uint32(WG)+uint32(_consts[264])))
	a6w = *(*int32)(unsafe.Add(a, uint32(WG)+uint32(_consts[274])))
	a6x = m.Env.PyDict_SetItem(m, aJ, a6v, a6w)
	a = m.M
	if a6x < 0 {
		goto P
	}
	WH = m.G1
	a6y = *(*int32)(unsafe.Add(a, uint32(WH)+uint32(_consts[265])))
	a6z = *(*int32)(unsafe.Add(a, uint32(WH)+uint32(_consts[275])))
	a6A = m.Env.PyDict_SetItem(m, aJ, a6y, a6z)
	a = m.M
	if a6A < 0 {
		goto P
	}
	WI = m.G1
	a6B = *(*int32)(unsafe.Add(a, uint32(WI)+uint32(_consts[266])))
	a6C = *(*int32)(unsafe.Add(a, uint32(WI)+uint32(_consts[275])))
	a6D = m.Env.PyDict_SetItem(m, aJ, a6B, a6C)
	a = m.M
	if a6D < 0 {
		goto P
	}
	WJ = m.G1
	a6E = *(*int32)(unsafe.Add(a, uint32(WJ)+uint32(_consts[267])))
	a6F = *(*int32)(unsafe.Add(a, uint32(WJ)+uint32(_consts[275])))
	a6G = m.Env.PyDict_SetItem(m, aJ, a6E, a6F)
	a = m.M
	if a6G < 0 {
		goto P
	}
	WK = m.G1
	a6H = *(*int32)(unsafe.Add(a, uint32(WK)+uint32(_consts[268])))
	a6I = *(*int32)(unsafe.Add(a, uint32(WK)+uint32(_consts[275])))
	a6J = m.Env.PyDict_SetItem(m, aJ, a6H, a6I)
	a = m.M
	if a6J < 0 {
		goto P
	}
	WL = m.G1
	a6K = *(*int32)(unsafe.Add(a, uint32(WL)+uint32(_consts[269])))
	a6L = *(*int32)(unsafe.Add(a, uint32(WL)+uint32(_consts[275])))
	a6M = m.Env.PyDict_SetItem(m, aJ, a6K, a6L)
	a = m.M
	if a6M < 0 {
		goto P
	}
	WM = m.G1
	a6N = *(*int32)(unsafe.Add(a, uint32(WM)+uint32(_consts[270])))
	a6O = *(*int32)(unsafe.Add(a, uint32(WM)+uint32(_consts[276])))
	a6P = m.Env.PyDict_SetItem(m, aJ, a6N, a6O)
	a = m.M
	if a6P < 0 {
		goto P
	}
	WN = m.G1
	a6Q = *(*int32)(unsafe.Add(a, uint32(WN)+uint32(_consts[271])))
	a6R = *(*int32)(unsafe.Add(a, uint32(WN)+uint32(_consts[275])))
	a6S = m.Env.PyDict_SetItem(m, aJ, a6Q, a6R)
	a = m.M
	if a6S < 0 {
		goto P
	}
	WO = m.G1
	a6T = *(*int32)(unsafe.Add(a, uint32(WO)+uint32(_consts[192])))
	a6U = *(*int32)(unsafe.Add(a, uint32(WO)+uint32(_consts[257])))
	a6V = m.Env.PyDict_SetItem(m, aJ, a6T, a6U)
	a = m.M
	if a6V < 0 {
		goto P
	}
	t4 = m.G1
	a6W = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[277])))
	WP = 0
	a6X = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[189])))
	a6Y = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[1])))
	a6Z = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[278])))
	eO = Fn6209(m, t4+797376, 8, a6W, WP, a6X, a6Y, a6Z)
	a = m.M
	if eO == WP {
		goto P
	}
	a60 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eO)+68)) = aI
	WQ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < WQ {
		goto sE
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = WQ + 1
sE:
	*(*int32)(unsafe.Add(a, uint32(eO)+76)) = aJ
	WR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < WR {
		goto sF
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = WR + 1
sF:
	WS = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < WS {
		goto j2
	}
	WT = WS + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = WT
	if WT != 0 {
		goto j2
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
j2:
	WU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < WU {
		goto j3
	}
	WV = WU + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = WV
	if WV != 0 {
		goto j3
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
j3:
	WW = 0
	WX = m.G1
	a61 = *(*int32)(unsafe.Add(a, uint32(WX)+uint32(_consts[1])))
	a62 = *(*int32)(unsafe.Add(a, uint32(WX)+uint32(_consts[277])))
	a63 = m.Env.PyDict_SetItem(m, a61, a62, eO)
	a = m.M
	if !(WW <= a63) {
		eq = 358
		er = eO
		es = WW
		goto V
	}
	WY = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < WY {
		goto j4
	}
	WZ = WY + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = WZ
	if WZ != 0 {
		goto j4
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
j4:
	cp = m.Env.PyDict_New(m)
	a = m.M
	if cp == 0 {
		L = 401
		N = 1
		O = 0
		goto c
	}
	W0 = 0
	W1 = m.G1
	a64 = *(*int32)(unsafe.Add(a, uint32(W1)+uint32(_consts[279])))
	a65 = *(*int32)(unsafe.Add(a, uint32(W1)+uint32(_consts[96])))
	a66 = m.Env.PyDict_SetItem(m, cp, a64, a65)
	a = m.M
	if a66 < W0 {
		Dj = W0
		goto bs
	}
	W2 = 0
	W3 = m.G1
	a67 = *(*int32)(unsafe.Add(a, uint32(W3)+uint32(_consts[280])))
	a68 = *(*int32)(unsafe.Add(a, uint32(W3)+uint32(_consts[281])))
	a69 = m.Env.PyDict_SetItem(m, cp, a67, a68)
	a = m.M
	if a69 < W2 {
		Dj = W2
		goto bs
	}
	W4 = 0
	W5 = m.G1
	a7a = *(*int32)(unsafe.Add(a, uint32(W5)+uint32(_consts[269])))
	a7b = *(*int32)(unsafe.Add(a, uint32(W5)+uint32(_consts[275])))
	a7c = m.Env.PyDict_SetItem(m, cp, a7a, a7b)
	a = m.M
	if a7c < W4 {
		Dj = W4
		goto bs
	}
	W6 = 0
	W7 = m.G1
	a7d = *(*int32)(unsafe.Add(a, uint32(W7)+uint32(_consts[192])))
	a7e = *(*int32)(unsafe.Add(a, uint32(W7)+uint32(_consts[257])))
	a7f = m.Env.PyDict_SetItem(m, cp, a7d, a7e)
	a = m.M
	if a7f < W6 {
		Dj = W6
		goto bs
	}
	t5 = m.G1
	a7g = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[282])))
	a7h = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[189])))
	a7i = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[1])))
	a7j = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[283])))
	hz = Fn6209(m, t5+797392, 8, a7g, 0, a7h, a7i, a7j)
	a = m.M
	if hz == 0 {
		bM = 401
		bN = cp
		goto J
	}
	a7k = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hz)+76)) = cp
	t6 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < t6 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = t6 + 1
	if t6 == 1073741823 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = t6
	if t6 != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
dt:
	W8 = 0
	W9 = m.G1
	a7l = *(*int32)(unsafe.Add(a, uint32(W9)+uint32(_consts[1])))
	a7m = *(*int32)(unsafe.Add(a, uint32(W9)+uint32(_consts[282])))
	a7n = m.Env.PyDict_SetItem(m, a7l, a7m, hz)
	a = m.M
	if !(W8 <= a7n) {
		k5 = 0
		e = k5
		d = b
		o = 401
		p = 1
		f = k5
		g = k5
		h = k5
		i = k5
		j = k5
		k = hz
		l = k5
		n = W8
		goto a
	}
	Xa = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < Xa {
		goto j5
	}
	Xb = Xa + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = Xb
	if Xb != 0 {
		goto j5
	}
	m.Env.X_Py_Dealloc(m, hz)
	a = m.M
j5:
	Xc = 417
	dE = m.Env.PyDict_New(m)
	a = m.M
	if dE == 0 {
		ep = Xc
		goto W
	}
	Xd = m.G1
	a7o = *(*int32)(unsafe.Add(a, uint32(Xd)+uint32(_consts[284])))
	a7p = *(*int32)(unsafe.Add(a, uint32(Xd)+uint32(_consts[285])))
	a7q = m.Env.PyDict_SetItem(m, dE, a7o, a7p)
	a = m.M
	if a7q < 0 {
		goto bt
	}
	Xe = m.G1
	a7r = *(*int32)(unsafe.Add(a, uint32(Xe)+uint32(_consts[286])))
	a7s = *(*int32)(unsafe.Add(a, uint32(Xe)+uint32(_consts[257])))
	a7t = m.Env.PyDict_SetItem(m, dE, a7r, a7s)
	a = m.M
	if a7t < 0 {
		goto bt
	}
	Xf = m.G1
	a7u = *(*int32)(unsafe.Add(a, uint32(Xf)+uint32(_consts[192])))
	a7v = *(*int32)(unsafe.Add(a, uint32(Xf)+uint32(_consts[281])))
	a7w = m.Env.PyDict_SetItem(m, dE, a7u, a7v)
	a = m.M
	if a7w < 0 {
		goto bt
	}
	t7 = m.G1
	E6 = 0
	a7x = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[287])))
	a7y = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[189])))
	a7z = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[1])))
	a7A = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[288])))
	hA = Fn6209(m, t7+797408, E6, a7x, E6, a7y, a7z, a7A)
	a = m.M
	if hA == E6 {
		goto bt
	}
	a7B = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hA)+76)) = dE
	t8 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < t8 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = t8 + 1
	if t8 == 1073741823 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = t8
	if t8 != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
du:
	Xg = 0
	Xh = m.G1
	a7C = *(*int32)(unsafe.Add(a, uint32(Xh)+uint32(_consts[1])))
	a7D = *(*int32)(unsafe.Add(a, uint32(Xh)+uint32(_consts[287])))
	a7E = m.Env.PyDict_SetItem(m, a7C, a7D, hA)
	a = m.M
	if !(Xg <= a7E) {
		eq = 417
		er = hA
		es = Xg
		goto V
	}
	Xi = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < Xi {
		goto j6
	}
	Xj = Xi + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = Xj
	if Xj != 0 {
		goto j6
	}
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
j6:
	au = m.Env.X_PyDict_NewPresized(m, int32(18))
	a = m.M
	if au == 0 {
		L = 435
		N = 1
		O = 0
		goto c
	}
	Xk = 0
	Xl = m.G1
	a7F = *(*int32)(unsafe.Add(a, uint32(Xl)+uint32(_consts[279])))
	a7G = *(*int32)(unsafe.Add(a, uint32(Xl)+uint32(_consts[96])))
	a7H = m.Env.PyDict_SetItem(m, au, a7F, a7G)
	a = m.M
	if a7H < Xk {
		a6 = Xk
		goto C
	}
	Xm = 0
	Xn = m.G1
	a7I = *(*int32)(unsafe.Add(a, uint32(Xn)+uint32(_consts[289])))
	a7J = *(*int32)(unsafe.Add(a, uint32(Xn)+uint32(_consts[272])))
	a7K = m.Env.PyDict_SetItem(m, au, a7I, a7J)
	a = m.M
	if a7K < Xm {
		a6 = Xm
		goto C
	}
	Xo = 0
	Xp = m.G1
	a7L = *(*int32)(unsafe.Add(a, uint32(Xp)+uint32(_consts[284])))
	a7M = *(*int32)(unsafe.Add(a, uint32(Xp)+uint32(_consts[285])))
	a7N = m.Env.PyDict_SetItem(m, au, a7L, a7M)
	a = m.M
	if a7N < Xo {
		a6 = Xo
		goto C
	}
	Xq = 0
	Xr = m.G1
	a7O = *(*int32)(unsafe.Add(a, uint32(Xr)+uint32(_consts[290])))
	a7P = *(*int32)(unsafe.Add(a, uint32(Xr)+uint32(_consts[291])))
	a7Q = m.Env.PyDict_SetItem(m, au, a7O, a7P)
	a = m.M
	if a7Q < Xq {
		a6 = Xq
		goto C
	}
	Xs = 0
	Xt = m.G1
	a7R = *(*int32)(unsafe.Add(a, uint32(Xt)+uint32(_consts[292])))
	a7S = *(*int32)(unsafe.Add(a, uint32(Xt)+uint32(_consts[272])))
	a7T = m.Env.PyDict_SetItem(m, au, a7R, a7S)
	a = m.M
	if a7T < Xs {
		a6 = Xs
		goto C
	}
	Xu = 0
	Xv = m.G1
	a7U = *(*int32)(unsafe.Add(a, uint32(Xv)+uint32(_consts[293])))
	a7V = *(*int32)(unsafe.Add(a, uint32(Xv)+uint32(_consts[274])))
	a7W = m.Env.PyDict_SetItem(m, au, a7U, a7V)
	a = m.M
	if a7W < Xu {
		a6 = Xu
		goto C
	}
	Xw = 0
	Xx = m.G1
	a7X = *(*int32)(unsafe.Add(a, uint32(Xx)+uint32(_consts[294])))
	a7Y = *(*int32)(unsafe.Add(a, uint32(Xx)+uint32(_consts[274])))
	a7Z = m.Env.PyDict_SetItem(m, au, a7X, a7Y)
	a = m.M
	if a7Z < Xw {
		a6 = Xw
		goto C
	}
	Xy = 0
	Xz = m.G1
	a70 = *(*int32)(unsafe.Add(a, uint32(Xz)+uint32(_consts[295])))
	a71 = *(*int32)(unsafe.Add(a, uint32(Xz)+uint32(_consts[275])))
	a72 = m.Env.PyDict_SetItem(m, au, a70, a71)
	a = m.M
	if a72 < Xy {
		a6 = Xy
		goto C
	}
	XA = 0
	XB = m.G1
	a73 = *(*int32)(unsafe.Add(a, uint32(XB)+uint32(_consts[296])))
	a74 = *(*int32)(unsafe.Add(a, uint32(XB)+uint32(_consts[275])))
	a75 = m.Env.PyDict_SetItem(m, au, a73, a74)
	a = m.M
	if a75 < XA {
		a6 = XA
		goto C
	}
	XC = 0
	XD = m.G1
	a76 = *(*int32)(unsafe.Add(a, uint32(XD)+uint32(_consts[297])))
	a77 = *(*int32)(unsafe.Add(a, uint32(XD)+uint32(_consts[275])))
	a78 = m.Env.PyDict_SetItem(m, au, a76, a77)
	a = m.M
	if a78 < XC {
		a6 = XC
		goto C
	}
	XE = 0
	XF = m.G1
	a79 = *(*int32)(unsafe.Add(a, uint32(XF)+uint32(_consts[298])))
	a8a = *(*int32)(unsafe.Add(a, uint32(XF)+uint32(_consts[275])))
	a8b = m.Env.PyDict_SetItem(m, au, a79, a8a)
	a = m.M
	if a8b < XE {
		a6 = XE
		goto C
	}
	XG = 0
	XH = m.G1
	a8c = *(*int32)(unsafe.Add(a, uint32(XH)+uint32(_consts[299])))
	a8d = *(*int32)(unsafe.Add(a, uint32(XH)+uint32(_consts[300])))
	a8e = m.Env.PyDict_SetItem(m, au, a8c, a8d)
	a = m.M
	if a8e < XG {
		a6 = XG
		goto C
	}
	XI = 0
	XJ = m.G1
	a8f = *(*int32)(unsafe.Add(a, uint32(XJ)+uint32(_consts[301])))
	a8g = *(*int32)(unsafe.Add(a, uint32(XJ)+uint32(_consts[275])))
	a8h = m.Env.PyDict_SetItem(m, au, a8f, a8g)
	a = m.M
	if a8h < XI {
		a6 = XI
		goto C
	}
	XK = 0
	XL = m.G1
	a8i = *(*int32)(unsafe.Add(a, uint32(XL)+uint32(_consts[302])))
	a8j = *(*int32)(unsafe.Add(a, uint32(XL)+uint32(_consts[303])))
	a8k = m.Env.PyDict_SetItem(m, au, a8i, a8j)
	a = m.M
	if a8k < XK {
		a6 = XK
		goto C
	}
	XM = 0
	XN = m.G1
	a8l = *(*int32)(unsafe.Add(a, uint32(XN)+uint32(_consts[304])))
	a8m = *(*int32)(unsafe.Add(a, uint32(XN)+uint32(_consts[272])))
	a8n = m.Env.PyDict_SetItem(m, au, a8l, a8m)
	a = m.M
	if a8n < XM {
		a6 = XM
		goto C
	}
	XO = 0
	XP = m.G1
	a8o = *(*int32)(unsafe.Add(a, uint32(XP)+uint32(_consts[305])))
	a8p = *(*int32)(unsafe.Add(a, uint32(XP)+uint32(_consts[275])))
	a8q = m.Env.PyDict_SetItem(m, au, a8o, a8p)
	a = m.M
	if a8q < XO {
		a6 = XO
		goto C
	}
	XQ = 0
	XR = m.G1
	a8r = *(*int32)(unsafe.Add(a, uint32(XR)+uint32(_consts[306])))
	a8s = *(*int32)(unsafe.Add(a, uint32(XR)+uint32(_consts[307])))
	a8t = m.Env.PyDict_SetItem(m, au, a8r, a8s)
	a = m.M
	if a8t < XQ {
		a6 = XQ
		goto C
	}
	XS = 0
	XT = m.G1
	a8u = *(*int32)(unsafe.Add(a, uint32(XT)+uint32(_consts[192])))
	a8v = *(*int32)(unsafe.Add(a, uint32(XT)+uint32(_consts[308])))
	a8w = m.Env.PyDict_SetItem(m, au, a8u, a8v)
	a = m.M
	if a8w < XS {
		a6 = XS
		goto C
	}
	A9 = 0
	t9 = m.G1
	a8x = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[309])))
	a8y = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[189])))
	a8z = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[1])))
	a8A = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[310])))
	ca = Fn6209(m, t9+797424, A9, a8x, A9, a8y, a8z, a8A)
	a = m.M
	if ca == A9 {
		a6 = A9
		goto C
	}
	a8B = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ca)
	a = m.M
	a8C = m.G1
	a8D = *(*int32)(unsafe.Add(a, uint32(a8C)+uint32(_consts[311])))
	XU = m.Env.PyObject_CallObject(m, a8D, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ca)+56)) = XU
	if XU == 0 {
		k6 = 0
		Ad = 435
		Ae = k6
		Af = k6
		Ag = k6
		Ah = k6
		Ai = k6
		Aj = k6
		Ak = k6
		goto aS
	}
	a8E = m.G1
	a8F = *(*int32)(unsafe.Add(a, uint32(a8E)+uint32(_consts[93])))
	qp = Fn6204(m, a8F)
	a = m.M
	if qp == 0 {
		k7 = 0
		Ad = 439
		Ae = k7
		Af = k7
		Ag = k7
		Ah = k7
		Ai = k7
		Aj = k7
		Ak = k7
		goto aS
	}
	a8G = m.G1
	a8H = *(*int32)(unsafe.Add(a, uint32(a8G)+uint32(_consts[163])))
	ua = Fn6204(m, a8H)
	a = m.M
	if ua == 0 {
		aPy = 439
		aPz = qp
		goto gl
	}
	XV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = XV
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ua
	XW = Fn6211(m, qp, b+52, -2147483647, XV)
	a = m.M
	XX = *(*int32)(unsafe.Add(a, uint32(ua)))
	if 1073741823 < XX {
		goto j7
	}
	XY = XX + -1
	*(*int32)(unsafe.Add(a, uint32(ua))) = XY
	if XY != 0 {
		goto j7
	}
	m.Env.X_Py_Dealloc(m, ua)
	a = m.M
j7:
	XZ = *(*int32)(unsafe.Add(a, uint32(qp)))
	if 1073741823 < XZ {
		goto j8
	}
	X0 = XZ + -1
	*(*int32)(unsafe.Add(a, uint32(qp))) = X0
	if X0 != 0 {
		goto j8
	}
	m.Env.X_Py_Dealloc(m, qp)
	a = m.M
j8:
	X1 = 0
	if XW == 0 {
		qq = 0
		Ad = 439
		Ae = qq
		Af = qq
		Ag = qq
		Ah = qq
		Ai = X1
		Aj = qq
		Ak = qq
		goto aS
	}
	a8I = *(*int32)(unsafe.Add(a, uint32(ca)+56))
	*(*int32)(unsafe.Add(a, uint32(a8I)+8)) = XW
	a8J = m.G1
	a8K = *(*int32)(unsafe.Add(a, uint32(a8J)+uint32(_consts[93])))
	ub = Fn6204(m, a8K)
	a = m.M
	if ub == 0 {
		aPy = 449
		aPz = X1
		goto gl
	}
	a8L = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a8L
	X2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X2
	X3 = Fn6211(m, ub, b+52, -2147483647, X2)
	a = m.M
	X4 = *(*int32)(unsafe.Add(a, uint32(ub)))
	if 1073741823 < X4 {
		goto j9
	}
	X5 = X4 + -1
	*(*int32)(unsafe.Add(a, uint32(ub))) = X5
	if X5 != 0 {
		goto j9
	}
	m.Env.X_Py_Dealloc(m, ub)
	a = m.M
j9:
	if X3 == 0 {
		k8 = 0
		Ad = 449
		Ae = k8
		Af = k8
		Ag = k8
		Ah = k8
		Ai = k8
		Aj = k8
		Ak = k8
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ca)+76)) = au
	a8M = *(*int32)(unsafe.Add(a, uint32(ca)+56))
	*(*int32)(unsafe.Add(a, uint32(a8M)+12)) = X3
	a8N = m.G2
	*(*int32)(unsafe.Add(a, uint32(ca)+72)) = a8N + 3344
	uc = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < uc {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = uc + 1
	if uc == 1073741823 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = uc
	if uc != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
dv:
	X6 = 0
	X7 = m.G1
	a8O = *(*int32)(unsafe.Add(a, uint32(X7)+uint32(_consts[1])))
	a8P = *(*int32)(unsafe.Add(a, uint32(X7)+uint32(_consts[309])))
	a8Q = m.Env.PyDict_SetItem(m, a8O, a8P, ca)
	a = m.M
	if !(X6 <= a8Q) {
		k9 = 0
		e = k9
		d = b
		o = 435
		p = 1
		f = k9
		g = k9
		h = k9
		i = k9
		j = k9
		k = ca
		l = k9
		n = X6
		goto a
	}
	X8 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < X8 {
		goto ka
	}
	X9 = X8 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = X9
	if X9 != 0 {
		goto ka
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
ka:
	cL = m.Env.PyDict_New(m)
	a = m.M
	if cL == 0 {
		L = 853
		N = 1
		O = 0
		goto c
	}
	Ya = m.G1
	a8R = *(*int32)(unsafe.Add(a, uint32(Ya)+uint32(_consts[279])))
	a8S = *(*int32)(unsafe.Add(a, uint32(Ya)+uint32(_consts[96])))
	a8T = m.Env.PyDict_SetItem(m, cL, a8R, a8S)
	a = m.M
	if a8T < 0 {
		goto aT
	}
	Yb = m.G1
	a8U = *(*int32)(unsafe.Add(a, uint32(Yb)+uint32(_consts[299])))
	a8V = *(*int32)(unsafe.Add(a, uint32(Yb)+uint32(_consts[300])))
	a8W = m.Env.PyDict_SetItem(m, cL, a8U, a8V)
	a = m.M
	if a8W < 0 {
		goto aT
	}
	Yc = m.G1
	a8X = *(*int32)(unsafe.Add(a, uint32(Yc)+uint32(_consts[301])))
	a8Y = *(*int32)(unsafe.Add(a, uint32(Yc)+uint32(_consts[275])))
	a8Z = m.Env.PyDict_SetItem(m, cL, a8X, a8Y)
	a = m.M
	if a8Z < 0 {
		goto aT
	}
	Yd = m.G1
	a80 = *(*int32)(unsafe.Add(a, uint32(Yd)+uint32(_consts[192])))
	a81 = *(*int32)(unsafe.Add(a, uint32(Yd)+uint32(_consts[312])))
	a82 = m.Env.PyDict_SetItem(m, cL, a80, a81)
	a = m.M
	if a82 < 0 {
		goto aT
	}
	ud = m.G1
	E7 = 0
	a83 = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[313])))
	a84 = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[189])))
	a85 = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[1])))
	a86 = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[314])))
	eP = Fn6209(m, ud+797440, E7, a83, E7, a84, a85, a86)
	a = m.M
	if eP == E7 {
		goto aT
	}
	a87 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eP)
	a = m.M
	a88 = m.G1
	E8 = *(*int32)(unsafe.Add(a, uint32(a88)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(eP)+64)) = E8
	Ye = *(*int32)(unsafe.Add(a, uint32(E8)))
	if 1073741823 < Ye {
		goto sG
	}
	*(*int32)(unsafe.Add(a, uint32(E8))) = Ye + 1
sG:
	*(*int32)(unsafe.Add(a, uint32(eP)+76)) = cL
	ue = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < ue {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = ue + 1
	if ue == 1073741823 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = ue
	if ue != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
dw:
	Yf = 0
	Yg = m.G1
	a89 = *(*int32)(unsafe.Add(a, uint32(Yg)+uint32(_consts[1])))
	a9a = *(*int32)(unsafe.Add(a, uint32(Yg)+uint32(_consts[313])))
	a9b = m.Env.PyDict_SetItem(m, a89, a9a, eP)
	a = m.M
	if !(Yf <= a9b) {
		eq = 853
		er = eP
		es = Yf
		goto V
	}
	Yh = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < Yh {
		goto kb
	}
	Yi = Yh + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = Yi
	if Yi != 0 {
		goto kb
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
kb:
	a9c = m.G1
	a9d = *(*int32)(unsafe.Add(a, uint32(a9c)+uint32(_consts[142])))
	hB = Fn6204(m, a9d)
	a = m.M
	if hB == 0 {
		L = 900
		N = 1
		O = 0
		goto c
	}
	a9e = m.G1
	Yj = *(*int32)(unsafe.Add(a, uint32(a9e)+uint32(_consts[316])))
	a9f = *(*int32)(unsafe.Add(a, uint32(hB)+4))
	Yk = *(*int32)(unsafe.Add(a, uint32(a9f)+72))
	if Yk == 0 {
		goto sH
	}
	a9g = m.T0[Yk].(func(*base.Module, int32, int32) int32)(m, hB, Yj)
	a = m.M
	la = a9g
sI:
	if la != 0 {
		goto sJ
	}
	eq = 900
	er = hB
	es = 0
	goto V
sH:
	a9h = m.Env.PyObject_GetAttr(m, hB, Yj)
	a = m.M
	la = a9h
	goto sI
sJ:
	Yl = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < Yl {
		goto kc
	}
	Ym = Yl + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = Ym
	if Ym != 0 {
		goto kc
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
kc:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = la
	az = 1
	bz = m.Env.PyTuple_FromArray(m, b+48, az)
	a = m.M
	if bz == 0 {
		hC = 0
		e = hC
		d = b
		o = 900
		p = az
		f = hC
		g = hC
		h = hC
		i = hC
		j = hC
		k = la
		l = hC
		n = hC
		goto a
	}
	Yn = *(*int32)(unsafe.Add(a, uint32(la)))
	if 1073741823 < Yn {
		goto kd
	}
	Yo = Yn + -1
	*(*int32)(unsafe.Add(a, uint32(la))) = Yo
	if Yo != 0 {
		goto kd
	}
	m.Env.X_Py_Dealloc(m, la)
	a = m.M
kd:
	Yp = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < Yp {
		goto sK
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = Yp + 1
sK:
	cq = Fn6206(m, bz)
	a = m.M
	if cq == 0 {
		aP9 = 900
		JM = bz
		aQa = 0
		goto f8
	}
	Yq = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < Yq {
		goto ke
	}
	Yr = Yq + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = Yr
	if Yr != 0 {
		goto ke
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
ke:
	eQ = Fn6207(m, cq)
	a = m.M
	if eQ == 0 {
		hD = 0
		r = 900
		s = hD
		t = hD
		u = hD
		v = hD
		q = bz
		w = hD
		x = hD
		y = hD
		z = hD
		A = cq
		goto b
	}
	Ys = 0
	Yt = m.G1
	Yu = *(*int32)(unsafe.Add(a, uint32(Yt)+uint32(_consts[317])))
	a9i = *(*int32)(unsafe.Add(a, uint32(Yt)+uint32(_consts[189])))
	aY = Fn6208(m, eQ, cq, Yu, Yu, a9i, Ys)
	a = m.M
	if aY == 0 {
		uf = 0
		JA = 900
		JB = uf
		JC = uf
		JD = bz
		JE = uf
		JF = Ys
		JG = uf
		JH = uf
		goto ci
	}
	if cq == bz {
		goto sL
	}
	a9j = m.G1
	a9k = m.Env.PyDict_SetItemString(m, aY, a9j+88111, bz)
	a = m.M
	if !(0 <= a9k) {
		Ba = 0
		aPr = 900
		aPs = Ba
		aPt = Ba
		aPu = bz
		aPv = Ba
		aPw = Ba
		goto gm
	}
sL:
	Yv = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < Yv {
		goto kf
	}
	Yw = Yv + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = Yw
	if Yw != 0 {
		goto kf
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
kf:
	Yx = 0
	cr = m.Env.PyList_New(m, Yx)
	a = m.M
	if cr == 0 {
		ug = 0
		aPk = ug
		aPl = 900
		aPm = ug
		aPn = ug
		aPo = ug
		aPp = ug
		aPq = Yx
		goto gn
	}
	cs = m.Env.PyDict_New(m)
	a = m.M
	if cs == 0 {
		Jy = 901
		Jz = 0
		goto cj
	}
	a9l = m.G1
	a9m = *(*int32)(unsafe.Add(a, uint32(a9l)+uint32(_consts[318])))
	a9n = m.G5
	a9o = m.Env.PyDict_SetItem(m, cs, a9m, a9n)
	a = m.M
	if a9o < 0 {
		goto bv
	}
	a9p = m.G1
	a9q = *(*int32)(unsafe.Add(a, uint32(a9p)+uint32(_consts[319])))
	a9r = m.G5
	a9s = m.Env.PyDict_SetItem(m, cs, a9q, a9r)
	a = m.M
	if a9s < 0 {
		goto bv
	}
	a9t = m.G1
	a9u = *(*int32)(unsafe.Add(a, uint32(a9t)+uint32(_consts[299])))
	a9v = m.G5
	a9w = m.Env.PyDict_SetItem(m, cs, a9u, a9v)
	a = m.M
	if a9w < 0 {
		goto bv
	}
	b1 = m.Env.PyDict_New(m)
	a = m.M
	if b1 == 0 {
		goto bv
	}
	Yy = m.G1
	a9x = *(*int32)(unsafe.Add(a, uint32(Yy)+uint32(_consts[320])))
	a9y = *(*int32)(unsafe.Add(a, uint32(Yy)+uint32(_consts[321])))
	a9z = m.Env.PyDict_SetItem(m, b1, a9x, a9y)
	a = m.M
	if a9z < 0 {
		goto ap
	}
	Yz = m.G1
	a9A = *(*int32)(unsafe.Add(a, uint32(Yz)+uint32(_consts[322])))
	a9B = *(*int32)(unsafe.Add(a, uint32(Yz)+uint32(_consts[323])))
	a9C = m.Env.PyDict_SetItem(m, b1, a9A, a9B)
	a = m.M
	if a9C < 0 {
		goto ap
	}
	YA = m.G1
	a9D = *(*int32)(unsafe.Add(a, uint32(YA)+uint32(_consts[318])))
	a9E = *(*int32)(unsafe.Add(a, uint32(YA)+uint32(_consts[324])))
	a9F = m.Env.PyDict_SetItem(m, b1, a9D, a9E)
	a = m.M
	if a9F < 0 {
		goto ap
	}
	YB = m.G1
	a9G = *(*int32)(unsafe.Add(a, uint32(YB)+uint32(_consts[319])))
	a9H = *(*int32)(unsafe.Add(a, uint32(YB)+uint32(_consts[325])))
	a9I = m.Env.PyDict_SetItem(m, b1, a9G, a9H)
	a = m.M
	if a9I < 0 {
		goto ap
	}
	YC = m.G1
	a9J = *(*int32)(unsafe.Add(a, uint32(YC)+uint32(_consts[299])))
	a9K = *(*int32)(unsafe.Add(a, uint32(YC)+uint32(_consts[300])))
	a9L = m.Env.PyDict_SetItem(m, b1, a9J, a9K)
	a = m.M
	if a9L < 0 {
		goto ap
	}
	YD = m.G1
	a9M = *(*int32)(unsafe.Add(a, uint32(YD)+uint32(_consts[192])))
	a9N = *(*int32)(unsafe.Add(a, uint32(YD)+uint32(_consts[193])))
	a9O = m.Env.PyDict_SetItem(m, b1, a9M, a9N)
	a = m.M
	if a9O < 0 {
		goto ap
	}
	uh = m.G1
	E9 = 0
	a9P = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[326])))
	a9Q = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[189])))
	a9R = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[1])))
	a9S = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[327])))
	dF = Fn6209(m, uh+797456, E9, a9P, E9, a9Q, a9R, a9S)
	a = m.M
	if dF == E9 {
		goto ap
	}
	a9T = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dF)+68)) = cs
	YE = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < YE {
		goto sM
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = YE + 1
sM:
	*(*int32)(unsafe.Add(a, uint32(dF)+76)) = b1
	YF = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < YF {
		goto sN
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = YF + 1
sN:
	YG = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < YG {
		goto kg
	}
	YH = YG + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = YH
	if YH != 0 {
		goto kg
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
kg:
	YI = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < YI {
		goto kh
	}
	YJ = YI + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = YJ
	if YJ != 0 {
		goto kh
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
kh:
	a9U = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	a9V = m.G9
	a9W = m.G1
	YK = *(*int32)(unsafe.Add(a, uint32(a9W)+uint32(_consts[196])))
	if a9U != a9V {
		goto sO
	}
	a9X = m.Env.PyDict_SetItem(m, aY, YK, dF)
	a = m.M
	YL = a9X
sP:
	if 0 <= YL {
		goto sQ
	}
	Fa = 0
	aPr = 901
	aPs = Fa
	aPt = dF
	aPu = cr
	aPv = Fa
	aPw = Fa
	goto gm
sO:
	a9Y = m.Env.PyObject_SetItem(m, aY, YK, dF)
	a = m.M
	YL = a9Y
	goto sP
sQ:
	YM = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < YM {
		goto ki
	}
	YN = YM + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = YN
	if YN != 0 {
		goto ki
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
ki:
	eR = m.Env.PyDict_New(m)
	a = m.M
	if eR == 0 {
		Jy = 932
		Jz = 0
		goto cj
	}
	YO = 0
	YP = m.G1
	a9Z = *(*int32)(unsafe.Add(a, uint32(YP)+uint32(_consts[328])))
	a90 = *(*int32)(unsafe.Add(a, uint32(YP)+uint32(_consts[182])))
	a91 = m.Env.PyDict_SetItem(m, eR, a9Z, a90)
	a = m.M
	if a91 < YO {
		Jx = YO
		goto ck
	}
	YQ = 0
	YR = m.G1
	a92 = *(*int32)(unsafe.Add(a, uint32(YR)+uint32(_consts[192])))
	a93 = *(*int32)(unsafe.Add(a, uint32(YR)+uint32(_consts[329])))
	a94 = m.Env.PyDict_SetItem(m, eR, a92, a93)
	a = m.M
	if a94 < YQ {
		Jx = YQ
		goto ck
	}
	Bb = 0
	ui = m.G1
	a95 = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[330])))
	a96 = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[189])))
	a97 = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[1])))
	a98 = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[331])))
	dG = Fn6209(m, ui+797472, Bb, a95, Bb, a96, a97, a98)
	a = m.M
	if dG == Bb {
		Jx = Bb
		goto ck
	}
	a99 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dG)
	a = m.M
	baa = m.Env.PyList_Append(m, cr, dG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dG)+76)) = eR
	uj = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < uj {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = uj + 1
	if uj == 1073741823 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = uj
	if uj != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
dx:
	bab = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	bac = m.G9
	bad = m.G1
	YS = *(*int32)(unsafe.Add(a, uint32(bad)+uint32(_consts[332])))
	if bab != bac {
		goto sR
	}
	bae = m.Env.PyDict_SetItem(m, aY, YS, dG)
	a = m.M
	YT = bae
sS:
	if 0 <= YT {
		goto sT
	}
	uk = 0
	Da = 932
	Db = dG
	Dc = uk
	Dd = uk
	De = cr
	Df = uk
	Dg = uk
	Dh = uk
	Di = aY
	goto bu
sR:
	baf = m.Env.PyObject_SetItem(m, aY, YS, dG)
	a = m.M
	YT = baf
	goto sS
sT:
	YU = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < YU {
		goto kj
	}
	YV = YU + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = YV
	if YV != 0 {
		goto kj
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
kj:
	bag = m.G1
	bah = *(*int32)(unsafe.Add(a, uint32(bag)+uint32(_consts[317])))
	hE = Fn6210(m, eQ, bah, cq, aY)
	a = m.M
	if hE == 0 {
		Jy = 900
		Jz = 0
		goto cj
	}
	bai = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hE)
	a = m.M
	Fn6213(m, cr, hE)
	a = m.M
	YW = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < YW {
		goto kk
	}
	YX = YW + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = YX
	if YX != 0 {
		goto kk
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
kk:
	YY = 0
	YZ = m.G1
	baj = *(*int32)(unsafe.Add(a, uint32(YZ)+uint32(_consts[1])))
	bak = *(*int32)(unsafe.Add(a, uint32(YZ)+uint32(_consts[317])))
	bal = m.Env.PyDict_SetItem(m, baj, bak, hE)
	a = m.M
	if !(YY <= bal) {
		Bc = 0
		aPk = Bc
		aPl = 900
		aPm = hE
		aPn = Bc
		aPo = Bc
		aPp = Bc
		aPq = YY
		goto gn
	}
	Y0 = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < Y0 {
		goto kl
	}
	Y1 = Y0 + -1
	*(*int32)(unsafe.Add(a, uint32(hE))) = Y1
	if Y1 != 0 {
		goto kl
	}
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
kl:
	Y2 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < Y2 {
		goto km
	}
	Y3 = Y2 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = Y3
	if Y3 != 0 {
		goto km
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
km:
	Y4 = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < Y4 {
		goto kn
	}
	Y5 = Y4 + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = Y5
	if Y5 != 0 {
		goto kn
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
kn:
	Y6 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < Y6 {
		goto ko
	}
	Y7 = Y6 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = Y7
	if Y7 != 0 {
		goto ko
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
ko:
	Y8 = 0
	Fb = m.G1
	bam = *(*int32)(unsafe.Add(a, uint32(Fb)+uint32(_consts[1])))
	ban = *(*int32)(unsafe.Add(a, uint32(Fb)+uint32(_consts[333])))
	bao = *(*int32)(unsafe.Add(a, uint32(Fb)+uint32(_consts[334])))
	bap = m.Env.PyDict_SetItem(m, bam, ban, bao)
	a = m.M
	if !(Y8 <= bap) {
		L = 939
		N = az
		O = Y8
		goto c
	}
	Y9 = 0
	Fc = m.G1
	baq = *(*int32)(unsafe.Add(a, uint32(Fc)+uint32(_consts[1])))
	bar = *(*int32)(unsafe.Add(a, uint32(Fc)+uint32(_consts[335])))
	bas = *(*int32)(unsafe.Add(a, uint32(Fc)+uint32(_consts[306])))
	bat = m.Env.PyDict_SetItem(m, baq, bar, bas)
	a = m.M
	if !(Y9 <= bat) {
		L = 940
		N = az
		O = Y9
		goto c
	}
	Za = 0
	Fd = m.G1
	bau = *(*int32)(unsafe.Add(a, uint32(Fd)+uint32(_consts[1])))
	bav = *(*int32)(unsafe.Add(a, uint32(Fd)+uint32(_consts[336])))
	baw = *(*int32)(unsafe.Add(a, uint32(Fd)+uint32(_consts[337])))
	bax = m.Env.PyDict_SetItem(m, bau, bav, baw)
	a = m.M
	if !(Za <= bax) {
		L = 941
		N = az
		O = Za
		goto c
	}
	Zb = 0
	Fe = m.G1
	bay = *(*int32)(unsafe.Add(a, uint32(Fe)+uint32(_consts[1])))
	baz = *(*int32)(unsafe.Add(a, uint32(Fe)+uint32(_consts[338])))
	baA = *(*int32)(unsafe.Add(a, uint32(Fe)+uint32(_consts[339])))
	baB = m.Env.PyDict_SetItem(m, bay, baz, baA)
	a = m.M
	if !(Zb <= baB) {
		L = 942
		N = az
		O = Zb
		goto c
	}
	Zc = 0
	Ff = m.G1
	baC = *(*int32)(unsafe.Add(a, uint32(Ff)+uint32(_consts[1])))
	baD = *(*int32)(unsafe.Add(a, uint32(Ff)+uint32(_consts[340])))
	baE = *(*int32)(unsafe.Add(a, uint32(Ff)+uint32(_consts[341])))
	baF = m.Env.PyDict_SetItem(m, baC, baD, baE)
	a = m.M
	if !(Zc <= baF) {
		L = 943
		N = az
		O = Zc
		goto c
	}
	Zd = 0
	Fg = m.G1
	baG = *(*int32)(unsafe.Add(a, uint32(Fg)+uint32(_consts[1])))
	baH = *(*int32)(unsafe.Add(a, uint32(Fg)+uint32(_consts[342])))
	baI = *(*int32)(unsafe.Add(a, uint32(Fg)+uint32(_consts[343])))
	baJ = m.Env.PyDict_SetItem(m, baG, baH, baI)
	a = m.M
	if !(Zd <= baJ) {
		L = 944
		N = az
		O = Zd
		goto c
	}
	Fh = 0
	Fi = m.G1
	baK = *(*int32)(unsafe.Add(a, uint32(Fi)+uint32(_consts[1])))
	baL = *(*int32)(unsafe.Add(a, uint32(Fi)+uint32(_consts[344])))
	baM = *(*int32)(unsafe.Add(a, uint32(Fi)+uint32(_consts[345])))
	baN = m.Env.PyDict_SetItem(m, baK, baL, baM)
	a = m.M
	if !(Fh <= baN) {
		L = 945
		N = az
		O = Fh
		goto c
	}
	Bd = 946
	baO = m.G1
	baP = *(*int32)(unsafe.Add(a, uint32(baO)+uint32(_consts[58])))
	qr = Fn6204(m, baP)
	a = m.M
	if qr == 0 {
		qs = 0
		ce = qs
		cf = b
		cg = Bd
		ch = az
		ci = qs
		cj = qs
		ck = qs
		cl = qs
		cm = qs
		cn = Fh
		goto R
	}
	Fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Fj
	baQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = baQ
	Ze = m.G1
	baR = *(*int32)(unsafe.Add(a, uint32(Ze)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = baR
	lb = *(*int32)(unsafe.Add(a, uint32(Ze)+uint32(_consts[347])))
	if lb == 0 {
		JP = Bd
		JQ = az
		JR = qr
		JS = Fj
		goto fH
	}
	Zf = *(*int32)(unsafe.Add(a, uint32(lb)))
	if 1073741823 < Zf {
		goto sU
	}
	*(*int32)(unsafe.Add(a, uint32(lb))) = Zf + 1
sU:
	qt = m.Env.PyObject_Vectorcall(m, qr, b+52, int32(-2147483647), lb)
	a = m.M
	Zg = *(*int32)(unsafe.Add(a, uint32(lb)))
	if 1073741823 < Zg {
		goto kp
	}
	Zh = Zg + -1
	*(*int32)(unsafe.Add(a, uint32(lb))) = Zh
	if Zh != 0 {
		goto kp
	}
	m.Env.X_Py_Dealloc(m, lb)
	a = m.M
kp:
	Zi = *(*int32)(unsafe.Add(a, uint32(qr)))
	if 1073741823 < Zi {
		goto kq
	}
	Zj = Zi + -1
	*(*int32)(unsafe.Add(a, uint32(qr))) = Zj
	if Zj != 0 {
		goto kq
	}
	m.Env.X_Py_Dealloc(m, qr)
	a = m.M
kq:
	if qt == 0 {
		JP = Bd
		JQ = az
		JR = 0
		JS = Fj
		goto fH
	}
	Zk = m.G1
	baS = *(*int32)(unsafe.Add(a, uint32(Zk)+uint32(_consts[1])))
	baT = *(*int32)(unsafe.Add(a, uint32(Zk)+uint32(_consts[348])))
	baU = m.Env.PyDict_SetItem(m, baS, baT, qt)
	a = m.M
	if !(0 <= baU) {
		hF = 0
		e = hF
		d = b
		o = Bd
		p = az
		f = hF
		g = hF
		h = hF
		i = hF
		j = hF
		k = hF
		l = qt
		n = hF
		goto a
	}
	Zl = *(*int32)(unsafe.Add(a, uint32(qt)))
	if 1073741823 < Zl {
		goto kr
	}
	Zm = Zl + -1
	*(*int32)(unsafe.Add(a, uint32(qt))) = Zm
	if Zm != 0 {
		goto kr
	}
	m.Env.X_Py_Dealloc(m, qt)
	a = m.M
kr:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	baV = m.G1
	baW = *(*int32)(unsafe.Add(a, uint32(baV)+uint32(_consts[349])))
	qu = Fn6211(m, baW, b+52, -2147483648, 0)
	a = m.M
	if qu == 0 {
		aPi = 949
		aPj = az
		goto gp
	}
	Zn = m.G1
	baX = *(*int32)(unsafe.Add(a, uint32(Zn)+uint32(_consts[1])))
	baY = *(*int32)(unsafe.Add(a, uint32(Zn)+uint32(_consts[350])))
	baZ = m.Env.PyDict_SetItem(m, baX, baY, qu)
	a = m.M
	if !(0 <= baZ) {
		hG = 0
		e = hG
		d = b
		o = 949
		p = az
		f = hG
		g = hG
		h = hG
		i = hG
		j = hG
		k = hG
		l = qu
		n = hG
		goto a
	}
	Zo = *(*int32)(unsafe.Add(a, uint32(qu)))
	if 1073741823 < Zo {
		goto ks
	}
	Zp = Zo + -1
	*(*int32)(unsafe.Add(a, uint32(qu))) = Zp
	if Zp != 0 {
		goto ks
	}
	m.Env.X_Py_Dealloc(m, qu)
	a = m.M
ks:
	hH = m.Env.PyDict_New(m)
	a = m.M
	if hH == 0 {
		L = 952
		N = az
		O = 0
		goto c
	}
	Zq = m.G1
	ba0 = *(*int32)(unsafe.Add(a, uint32(Zq)+uint32(_consts[192])))
	ba1 = *(*int32)(unsafe.Add(a, uint32(Zq)+uint32(_consts[193])))
	ba2 = m.Env.PyDict_SetItem(m, hH, ba0, ba1)
	a = m.M
	if ba2 < 0 {
		goto gq
	}
	ul = m.G1
	Fk = 0
	ba3 = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[351])))
	ba4 = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[189])))
	ba5 = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[1])))
	ba6 = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[352])))
	hI = Fn6209(m, ul+797488, Fk, ba3, Fk, ba4, ba5, ba6)
	a = m.M
	if hI == Fk {
		goto gq
	}
	ba7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hI)+76)) = hH
	um = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < um {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(hH))) = um + 1
	if um == 1073741823 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(hH))) = um
	if um != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
dy:
	Zr = m.G1
	ba8 = *(*int32)(unsafe.Add(a, uint32(Zr)+uint32(_consts[1])))
	ba9 = *(*int32)(unsafe.Add(a, uint32(Zr)+uint32(_consts[351])))
	bba = m.Env.PyDict_SetItem(m, ba8, ba9, hI)
	a = m.M
	if !(0 <= bba) {
		un = 0
		bE = un
		bF = 952
		bG = az
		bH = un
		bI = un
		bJ = hI
		bK = un
		bL = un
		goto G
	}
	Zs = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < Zs {
		goto kt
	}
	Zt = Zs + -1
	*(*int32)(unsafe.Add(a, uint32(hI))) = Zt
	if Zt != 0 {
		goto kt
	}
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
kt:
	cM = m.Env.PyDict_New(m)
	a = m.M
	if cM == 0 {
		L = 956
		N = az
		O = 0
		goto c
	}
	Zu = m.G1
	bbb = *(*int32)(unsafe.Add(a, uint32(Zu)+uint32(_consts[320])))
	bbc = *(*int32)(unsafe.Add(a, uint32(Zu)+uint32(_consts[321])))
	bbd = m.Env.PyDict_SetItem(m, cM, bbb, bbc)
	a = m.M
	if bbd < 0 {
		goto aU
	}
	Zv = m.G1
	bbe = *(*int32)(unsafe.Add(a, uint32(Zv)+uint32(_consts[353])))
	bbf = *(*int32)(unsafe.Add(a, uint32(Zv)+uint32(_consts[323])))
	bbg = m.Env.PyDict_SetItem(m, cM, bbe, bbf)
	a = m.M
	if bbg < 0 {
		goto aU
	}
	Zw = m.G1
	bbh = *(*int32)(unsafe.Add(a, uint32(Zw)+uint32(_consts[319])))
	bbi = *(*int32)(unsafe.Add(a, uint32(Zw)+uint32(_consts[354])))
	bbj = m.Env.PyDict_SetItem(m, cM, bbh, bbi)
	a = m.M
	if bbj < 0 {
		goto aU
	}
	Zx = m.G1
	bbk = *(*int32)(unsafe.Add(a, uint32(Zx)+uint32(_consts[192])))
	bbl = *(*int32)(unsafe.Add(a, uint32(Zx)+uint32(_consts[355])))
	bbm = m.Env.PyDict_SetItem(m, cM, bbk, bbl)
	a = m.M
	if bbm < 0 {
		goto aU
	}
	uo = m.G1
	Fl = 0
	bbn = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[356])))
	bbo = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[189])))
	bbp = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[1])))
	bbq = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[357])))
	hJ = Fn6209(m, uo+797504, Fl, bbn, Fl, bbo, bbp, bbq)
	a = m.M
	if hJ == Fl {
		goto aU
	}
	bbr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hJ)+76)) = cM
	up = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < up {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = up + 1
	if up == 1073741823 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = up
	if up != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
dz:
	Zy = m.G1
	bbs = *(*int32)(unsafe.Add(a, uint32(Zy)+uint32(_consts[1])))
	bbt = *(*int32)(unsafe.Add(a, uint32(Zy)+uint32(_consts[356])))
	bbu = m.Env.PyDict_SetItem(m, bbs, bbt, hJ)
	a = m.M
	if !(0 <= bbu) {
		hK = 0
		e = hK
		d = b
		o = 956
		p = az
		f = hK
		g = hK
		h = hK
		i = hK
		j = hK
		k = hK
		l = hJ
		n = hK
		goto a
	}
	Zz = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < Zz {
		goto ku
	}
	ZA = Zz + -1
	*(*int32)(unsafe.Add(a, uint32(hJ))) = ZA
	if ZA != 0 {
		goto ku
	}
	m.Env.X_Py_Dealloc(m, hJ)
	a = m.M
ku:
	bbv = m.G1
	bbw = *(*int32)(unsafe.Add(a, uint32(bbv)+uint32(_consts[70])))
	qv = Fn6204(m, bbw)
	a = m.M
	if qv == 0 {
		ax = 973
		ay = az
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qv
	bd = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bd == 0 {
		hL = 0
		e = hL
		d = b
		o = 973
		p = 1
		f = hL
		g = hL
		h = hL
		i = hL
		j = hL
		k = hL
		l = qv
		n = hL
		goto a
	}
	ZB = *(*int32)(unsafe.Add(a, uint32(qv)))
	if 1073741823 < ZB {
		goto kv
	}
	ZC = ZB + -1
	*(*int32)(unsafe.Add(a, uint32(qv))) = ZC
	if ZC != 0 {
		goto kv
	}
	m.Env.X_Py_Dealloc(m, qv)
	a = m.M
kv:
	ZD = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ZD {
		goto sV
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = ZD + 1
sV:
	ct = Fn6206(m, bd)
	a = m.M
	if ct == 0 {
		lc = 0
		e = lc
		d = b
		o = 973
		p = 1
		f = lc
		g = lc
		h = bd
		i = lc
		j = lc
		k = lc
		l = bd
		n = lc
		goto a
	}
	ZE = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ZE {
		goto kw
	}
	ZF = ZE + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ZF
	if ZF != 0 {
		goto kw
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
kw:
	eS = Fn6207(m, ct)
	a = m.M
	if eS == 0 {
		Be = 0
		bE = Be
		bF = 973
		bG = 1
		bH = ct
		bI = Be
		bJ = bd
		bK = Be
		bL = Be
		goto G
	}
	ZG = m.G1
	ZH = *(*int32)(unsafe.Add(a, uint32(ZG)+uint32(_consts[358])))
	bbx = *(*int32)(unsafe.Add(a, uint32(ZG)+uint32(_consts[189])))
	cN = Fn6208(m, eS, ct, ZH, ZH, bbx, 0)
	a = m.M
	if cN == 0 {
		qw = 0
		e = qw
		d = b
		o = 973
		p = 1
		f = ct
		g = qw
		h = bd
		i = qw
		j = qw
		k = qw
		l = eS
		n = qw
		goto a
	}
	if ct == bd {
		goto sW
	}
	bby = m.G1
	bbz = m.Env.PyDict_SetItemString(m, cN, bby+88111, bd)
	a = m.M
	if !(0 <= bbz) {
		Bf = 0
		Jq = Bf
		Jr = 973
		Js = 1
		Jt = Bf
		Ju = bd
		Jv = Bf
		Jw = Bf
		goto cl
	}
sW:
	ZI = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ZI {
		goto kx
	}
	ZJ = ZI + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ZJ
	if ZJ != 0 {
		goto kx
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
kx:
	hM = m.Env.PyDict_New(m)
	a = m.M
	if hM == 0 {
		goto gr
	}
	ZK = m.G1
	bbA = *(*int32)(unsafe.Add(a, uint32(ZK)+uint32(_consts[320])))
	bbB = *(*int32)(unsafe.Add(a, uint32(ZK)+uint32(_consts[321])))
	bbC = m.Env.PyDict_SetItem(m, hM, bbA, bbB)
	a = m.M
	if bbC < 0 {
		goto gs
	}
	bbD = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	bbE = m.G9
	bbF = m.G1
	ZL = *(*int32)(unsafe.Add(a, uint32(bbF)+uint32(_consts[359])))
	if bbD != bbE {
		goto sX
	}
	bbG = m.Env.PyDict_SetItem(m, cN, ZL, hM)
	a = m.M
	ZM = bbG
sY:
	if ZM < 0 {
		goto gs
	}
	ZN = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < ZN {
		goto ky
	}
	ZO = ZN + -1
	*(*int32)(unsafe.Add(a, uint32(hM))) = ZO
	if ZO != 0 {
		goto ky
	}
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
ky:
	bbI = m.G1
	bbJ = *(*int32)(unsafe.Add(a, uint32(bbI)+uint32(_consts[358])))
	ld = Fn6210(m, eS, bbJ, ct, cN)
	a = m.M
	if ld == 0 {
		goto gr
	}
	bbK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ld)
	a = m.M
	ZP = m.G1
	bbL = *(*int32)(unsafe.Add(a, uint32(ZP)+uint32(_consts[1])))
	bbM = *(*int32)(unsafe.Add(a, uint32(ZP)+uint32(_consts[358])))
	bbN = m.Env.PyDict_SetItem(m, bbL, bbM, ld)
	a = m.M
	if 0 <= bbN {
		goto sZ
	}
	Bg = 0
	Jq = Bg
	Jr = 973
	Js = 1
	Jt = Bg
	Ju = ld
	Jv = Bg
	Jw = Bg
	goto cl
sX:
	bbH = m.Env.PyObject_SetItem(m, cN, ZL, hM)
	a = m.M
	ZM = bbH
	goto sY
sZ:
	ZQ = *(*int32)(unsafe.Add(a, uint32(ld)))
	if 1073741823 < ZQ {
		goto kz
	}
	ZR = ZQ + -1
	*(*int32)(unsafe.Add(a, uint32(ld))) = ZR
	if ZR != 0 {
		goto kz
	}
	m.Env.X_Py_Dealloc(m, ld)
	a = m.M
kz:
	ZS = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < ZS {
		goto kA
	}
	ZT = ZS + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = ZT
	if ZT != 0 {
		goto kA
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
kA:
	ZU = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < ZU {
		goto kB
	}
	ZV = ZU + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = ZV
	if ZV != 0 {
		goto kB
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
kB:
	ZW = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ZW {
		goto kC
	}
	ZX = ZW + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = ZX
	if ZX != 0 {
		goto kC
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
kC:
	eT = m.Env.PyDict_New(m)
	a = m.M
	if eT == 0 {
		L = 977
		N = 1
		O = 0
		goto c
	}
	ZY = m.G1
	bbO = *(*int32)(unsafe.Add(a, uint32(ZY)+uint32(_consts[328])))
	bbP = *(*int32)(unsafe.Add(a, uint32(ZY)+uint32(_consts[182])))
	bbQ = m.Env.PyDict_SetItem(m, eT, bbO, bbP)
	a = m.M
	if bbQ < 0 {
		goto cm
	}
	ZZ = m.G1
	bbR = *(*int32)(unsafe.Add(a, uint32(ZZ)+uint32(_consts[192])))
	bbS = *(*int32)(unsafe.Add(a, uint32(ZZ)+uint32(_consts[281])))
	bbT = m.Env.PyDict_SetItem(m, eT, bbR, bbS)
	a = m.M
	if bbT < 0 {
		goto cm
	}
	uq = m.G1
	Fm = 0
	bbU = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[360])))
	bbV = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[189])))
	bbW = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[1])))
	bbX = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[361])))
	hN = Fn6209(m, uq+797520, Fm, bbU, Fm, bbV, bbW, bbX)
	a = m.M
	if hN == Fm {
		goto cm
	}
	bbY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hN)+76)) = eT
	ur = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < ur {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(eT))) = ur + 1
	if ur == 1073741823 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(eT))) = ur
	if ur != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
dA:
	Z0 = m.G1
	bbZ = *(*int32)(unsafe.Add(a, uint32(Z0)+uint32(_consts[1])))
	bb0 = *(*int32)(unsafe.Add(a, uint32(Z0)+uint32(_consts[360])))
	bb1 = m.Env.PyDict_SetItem(m, bbZ, bb0, hN)
	a = m.M
	if !(0 <= bb1) {
		hO = 0
		e = hO
		d = b
		o = 977
		p = 1
		f = hO
		g = hO
		h = hO
		i = hO
		j = hO
		k = hO
		l = hN
		n = hO
		goto a
	}
	Z1 = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < Z1 {
		goto kD
	}
	Z2 = Z1 + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = Z2
	if Z2 != 0 {
		goto kD
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
kD:
	dH = m.Env.PyDict_New(m)
	a = m.M
	if dH == 0 {
		L = 983
		N = 1
		O = 0
		goto c
	}
	Z3 = m.G1
	bb2 = *(*int32)(unsafe.Add(a, uint32(Z3)+uint32(_consts[362])))
	bb3 = *(*int32)(unsafe.Add(a, uint32(Z3)+uint32(_consts[281])))
	bb4 = m.Env.PyDict_SetItem(m, dH, bb2, bb3)
	a = m.M
	if bb4 < 0 {
		goto bw
	}
	Z4 = m.G1
	bb5 = *(*int32)(unsafe.Add(a, uint32(Z4)+uint32(_consts[363])))
	bb6 = *(*int32)(unsafe.Add(a, uint32(Z4)+uint32(_consts[307])))
	bb7 = m.Env.PyDict_SetItem(m, dH, bb5, bb6)
	a = m.M
	if bb7 < 0 {
		goto bw
	}
	Z5 = m.G1
	bb8 = *(*int32)(unsafe.Add(a, uint32(Z5)+uint32(_consts[192])))
	bb9 = *(*int32)(unsafe.Add(a, uint32(Z5)+uint32(_consts[90])))
	bca = m.Env.PyDict_SetItem(m, dH, bb8, bb9)
	a = m.M
	if bca < 0 {
		goto bw
	}
	us = m.G1
	Fn = 0
	bcb = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[364])))
	bcc = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[189])))
	bcd = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[1])))
	bce = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[365])))
	hP = Fn6209(m, us+797536, Fn, bcb, Fn, bcc, bcd, bce)
	a = m.M
	if hP == Fn {
		goto bw
	}
	bcf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hP)+76)) = dH
	ut = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < ut {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = ut + 1
	if ut == 1073741823 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = ut
	if ut != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
dB:
	Z6 = m.G1
	bcg = *(*int32)(unsafe.Add(a, uint32(Z6)+uint32(_consts[1])))
	bch = *(*int32)(unsafe.Add(a, uint32(Z6)+uint32(_consts[364])))
	bci = m.Env.PyDict_SetItem(m, bcg, bch, hP)
	a = m.M
	if !(0 <= bci) {
		uu = 0
		bE = uu
		bF = 983
		bG = 1
		bH = hP
		bI = uu
		bJ = uu
		bK = uu
		bL = uu
		goto G
	}
	Z7 = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < Z7 {
		goto kE
	}
	Z8 = Z7 + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = Z8
	if Z8 != 0 {
		goto kE
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
kE:
	dI = m.Env.PyDict_New(m)
	a = m.M
	if dI == 0 {
		L = 990
		N = 1
		O = 0
		goto c
	}
	Z9 = m.G1
	bcj = *(*int32)(unsafe.Add(a, uint32(Z9)+uint32(_consts[328])))
	bck = *(*int32)(unsafe.Add(a, uint32(Z9)+uint32(_consts[182])))
	bcl = m.Env.PyDict_SetItem(m, dI, bcj, bck)
	a = m.M
	if bcl < 0 {
		goto bx
	}
	aaa = m.G1
	bcm = *(*int32)(unsafe.Add(a, uint32(aaa)+uint32(_consts[366])))
	bcn = *(*int32)(unsafe.Add(a, uint32(aaa)+uint32(_consts[90])))
	bco = m.Env.PyDict_SetItem(m, dI, bcm, bcn)
	a = m.M
	if bco < 0 {
		goto bx
	}
	aab = m.G1
	bcp = *(*int32)(unsafe.Add(a, uint32(aab)+uint32(_consts[192])))
	bcq = *(*int32)(unsafe.Add(a, uint32(aab)+uint32(_consts[193])))
	bcr = m.Env.PyDict_SetItem(m, dI, bcp, bcq)
	a = m.M
	if bcr < 0 {
		goto bx
	}
	uv = m.G1
	Fo = 0
	bcs = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[367])))
	bct = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[189])))
	bcu = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[1])))
	bcv = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[368])))
	hQ = Fn6209(m, uv+797552, Fo, bcs, Fo, bct, bcu, bcv)
	a = m.M
	if hQ == Fo {
		goto bx
	}
	bcw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hQ)+76)) = dI
	uw = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < uw {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = uw + 1
	if uw == 1073741823 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = uw
	if uw != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
dC:
	aac = m.G1
	bcx = *(*int32)(unsafe.Add(a, uint32(aac)+uint32(_consts[1])))
	bcy = *(*int32)(unsafe.Add(a, uint32(aac)+uint32(_consts[367])))
	bcz = m.Env.PyDict_SetItem(m, bcx, bcy, hQ)
	a = m.M
	if !(0 <= bcz) {
		hR = 0
		e = hR
		d = b
		o = 990
		p = 1
		f = hR
		g = hR
		h = hR
		i = hR
		j = hR
		k = hR
		l = hQ
		n = hR
		goto a
	}
	aad = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < aad {
		goto kF
	}
	aae = aad + -1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = aae
	if aae != 0 {
		goto kF
	}
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
kF:
	dJ = m.Env.PyDict_New(m)
	a = m.M
	if dJ == 0 {
		L = 998
		N = 1
		O = 0
		goto c
	}
	aaf = m.G1
	bcA = *(*int32)(unsafe.Add(a, uint32(aaf)+uint32(_consts[328])))
	bcB = *(*int32)(unsafe.Add(a, uint32(aaf)+uint32(_consts[182])))
	bcC = m.Env.PyDict_SetItem(m, dJ, bcA, bcB)
	a = m.M
	if bcC < 0 {
		goto by
	}
	aag = m.G1
	bcD = *(*int32)(unsafe.Add(a, uint32(aag)+uint32(_consts[369])))
	bcE = *(*int32)(unsafe.Add(a, uint32(aag)+uint32(_consts[182])))
	bcF = m.Env.PyDict_SetItem(m, dJ, bcD, bcE)
	a = m.M
	if bcF < 0 {
		goto by
	}
	aah = m.G1
	bcG = *(*int32)(unsafe.Add(a, uint32(aah)+uint32(_consts[192])))
	bcH = *(*int32)(unsafe.Add(a, uint32(aah)+uint32(_consts[193])))
	bcI = m.Env.PyDict_SetItem(m, dJ, bcG, bcH)
	a = m.M
	if bcI < 0 {
		goto by
	}
	ux = m.G1
	Fp = 0
	bcJ = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[370])))
	bcK = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[189])))
	bcL = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[1])))
	bcM = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[371])))
	hS = Fn6209(m, ux+797568, Fp, bcJ, Fp, bcK, bcL, bcM)
	a = m.M
	if hS == Fp {
		goto by
	}
	bcN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hS)+76)) = dJ
	uy = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < uy {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = uy + 1
	if uy == 1073741823 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = uy
	if uy != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
dD:
	aai = m.G1
	bcO = *(*int32)(unsafe.Add(a, uint32(aai)+uint32(_consts[1])))
	bcP = *(*int32)(unsafe.Add(a, uint32(aai)+uint32(_consts[370])))
	bcQ = m.Env.PyDict_SetItem(m, bcO, bcP, hS)
	a = m.M
	if !(0 <= bcQ) {
		uz = 0
		bE = uz
		bF = 998
		bG = 1
		bH = hS
		bI = uz
		bJ = uz
		bK = uz
		bL = uz
		goto G
	}
	aaj = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < aaj {
		goto kG
	}
	aak = aaj + -1
	*(*int32)(unsafe.Add(a, uint32(hS))) = aak
	if aak != 0 {
		goto kG
	}
	m.Env.X_Py_Dealloc(m, hS)
	a = m.M
kG:
	eU = m.Env.PyDict_New(m)
	a = m.M
	if eU == 0 {
		L = 1007
		N = 1
		O = 0
		goto c
	}
	aal = m.G1
	bcR = *(*int32)(unsafe.Add(a, uint32(aal)+uint32(_consts[328])))
	bcS = *(*int32)(unsafe.Add(a, uint32(aal)+uint32(_consts[182])))
	bcT = m.Env.PyDict_SetItem(m, eU, bcR, bcS)
	a = m.M
	if bcT < 0 {
		goto cn
	}
	aam = m.G1
	bcU = *(*int32)(unsafe.Add(a, uint32(aam)+uint32(_consts[192])))
	bcV = *(*int32)(unsafe.Add(a, uint32(aam)+uint32(_consts[300])))
	bcW = m.Env.PyDict_SetItem(m, eU, bcU, bcV)
	a = m.M
	if bcW < 0 {
		goto cn
	}
	uA = m.G1
	Fq = 0
	bcX = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[372])))
	bcY = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[189])))
	bcZ = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[1])))
	bc0 = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[373])))
	hT = Fn6209(m, uA+797584, Fq, bcX, Fq, bcY, bcZ, bc0)
	a = m.M
	if hT == Fq {
		goto cn
	}
	bc1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hT)+76)) = eU
	uB = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < uB {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = uB + 1
	if uB == 1073741823 {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = uB
	if uB != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
dE:
	aan = m.G1
	bc2 = *(*int32)(unsafe.Add(a, uint32(aan)+uint32(_consts[1])))
	bc3 = *(*int32)(unsafe.Add(a, uint32(aan)+uint32(_consts[372])))
	bc4 = m.Env.PyDict_SetItem(m, bc2, bc3, hT)
	a = m.M
	if !(0 <= bc4) {
		hU = 0
		e = hU
		d = b
		o = 1007
		p = 1
		f = hU
		g = hU
		h = hU
		i = hU
		j = hU
		k = hU
		l = hT
		n = hU
		goto a
	}
	aao = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < aao {
		goto kH
	}
	aap = aao + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = aap
	if aap != 0 {
		goto kH
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
kH:
	eV = m.Env.PyDict_New(m)
	a = m.M
	if eV == 0 {
		L = 1011
		N = 1
		O = 0
		goto c
	}
	aaq = m.G1
	bc5 = *(*int32)(unsafe.Add(a, uint32(aaq)+uint32(_consts[328])))
	bc6 = *(*int32)(unsafe.Add(a, uint32(aaq)+uint32(_consts[182])))
	bc7 = m.Env.PyDict_SetItem(m, eV, bc5, bc6)
	a = m.M
	if bc7 < 0 {
		goto co
	}
	aar = m.G1
	bc8 = *(*int32)(unsafe.Add(a, uint32(aar)+uint32(_consts[192])))
	bc9 = *(*int32)(unsafe.Add(a, uint32(aar)+uint32(_consts[300])))
	bda = m.Env.PyDict_SetItem(m, eV, bc8, bc9)
	a = m.M
	if bda < 0 {
		goto co
	}
	uC = m.G1
	Fr = 0
	bdb = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[374])))
	bdc = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[189])))
	bdd = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[1])))
	bde = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[375])))
	hV = Fn6209(m, uC+797600, Fr, bdb, Fr, bdc, bdd, bde)
	a = m.M
	if hV == Fr {
		goto co
	}
	bdf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hV)+76)) = eV
	uD = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < uD {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(eV))) = uD + 1
	if uD == 1073741823 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(eV))) = uD
	if uD != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
dF:
	aas = m.G1
	bdg = *(*int32)(unsafe.Add(a, uint32(aas)+uint32(_consts[1])))
	bdh = *(*int32)(unsafe.Add(a, uint32(aas)+uint32(_consts[374])))
	bdi = m.Env.PyDict_SetItem(m, bdg, bdh, hV)
	a = m.M
	if !(0 <= bdi) {
		uE = 0
		bE = uE
		bF = 1011
		bG = 1
		bH = hV
		bI = uE
		bJ = uE
		bK = uE
		bL = uE
		goto G
	}
	aat = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < aat {
		goto kI
	}
	aau = aat + -1
	*(*int32)(unsafe.Add(a, uint32(hV))) = aau
	if aau != 0 {
		goto kI
	}
	m.Env.X_Py_Dealloc(m, hV)
	a = m.M
kI:
	eW = m.Env.PyDict_New(m)
	a = m.M
	if eW == 0 {
		L = 1015
		N = 1
		O = 0
		goto c
	}
	aav = m.G1
	bdj = *(*int32)(unsafe.Add(a, uint32(aav)+uint32(_consts[328])))
	bdk = *(*int32)(unsafe.Add(a, uint32(aav)+uint32(_consts[182])))
	bdl = m.Env.PyDict_SetItem(m, eW, bdj, bdk)
	a = m.M
	if bdl < 0 {
		goto cp
	}
	aaw = m.G1
	bdm = *(*int32)(unsafe.Add(a, uint32(aaw)+uint32(_consts[192])))
	bdn = *(*int32)(unsafe.Add(a, uint32(aaw)+uint32(_consts[275])))
	bdo = m.Env.PyDict_SetItem(m, eW, bdm, bdn)
	a = m.M
	if bdo < 0 {
		goto cp
	}
	uF = m.G1
	Fs = 0
	bdp = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[376])))
	bdq = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[189])))
	bdr = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[1])))
	bds = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[377])))
	hW = Fn6209(m, uF+797616, Fs, bdp, Fs, bdq, bdr, bds)
	a = m.M
	if hW == Fs {
		goto cp
	}
	bdt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hW)+76)) = eW
	uG = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < uG {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(eW))) = uG + 1
	if uG == 1073741823 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(eW))) = uG
	if uG != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
dG:
	aax = m.G1
	bdu = *(*int32)(unsafe.Add(a, uint32(aax)+uint32(_consts[1])))
	bdv = *(*int32)(unsafe.Add(a, uint32(aax)+uint32(_consts[376])))
	bdw = m.Env.PyDict_SetItem(m, bdu, bdv, hW)
	a = m.M
	if !(0 <= bdw) {
		hX = 0
		e = hX
		d = b
		o = 1015
		p = 1
		f = hX
		g = hX
		h = hX
		i = hX
		j = hX
		k = hX
		l = hW
		n = hX
		goto a
	}
	aay = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < aay {
		goto kJ
	}
	aaz = aay + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = aaz
	if aaz != 0 {
		goto kJ
	}
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
kJ:
	eX = m.Env.PyDict_New(m)
	a = m.M
	if eX == 0 {
		L = 1019
		N = 1
		O = 0
		goto c
	}
	aaA = m.G1
	bdx = *(*int32)(unsafe.Add(a, uint32(aaA)+uint32(_consts[328])))
	bdy = *(*int32)(unsafe.Add(a, uint32(aaA)+uint32(_consts[182])))
	bdz = m.Env.PyDict_SetItem(m, eX, bdx, bdy)
	a = m.M
	if bdz < 0 {
		goto cq
	}
	aaB = m.G1
	bdA = *(*int32)(unsafe.Add(a, uint32(aaB)+uint32(_consts[192])))
	bdB = *(*int32)(unsafe.Add(a, uint32(aaB)+uint32(_consts[285])))
	bdC = m.Env.PyDict_SetItem(m, eX, bdA, bdB)
	a = m.M
	if bdC < 0 {
		goto cq
	}
	uH = m.G1
	Ft = 0
	bdD = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[378])))
	bdE = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[189])))
	bdF = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[1])))
	bdG = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[379])))
	hY = Fn6209(m, uH+797632, Ft, bdD, Ft, bdE, bdF, bdG)
	a = m.M
	if hY == Ft {
		goto cq
	}
	bdH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hY)+76)) = eX
	uI = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < uI {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(eX))) = uI + 1
	if uI == 1073741823 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(eX))) = uI
	if uI != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
dH:
	aaC = m.G1
	bdI = *(*int32)(unsafe.Add(a, uint32(aaC)+uint32(_consts[1])))
	bdJ = *(*int32)(unsafe.Add(a, uint32(aaC)+uint32(_consts[378])))
	bdK = m.Env.PyDict_SetItem(m, bdI, bdJ, hY)
	a = m.M
	if !(0 <= bdK) {
		uJ = 0
		bE = uJ
		bF = 1019
		bG = 1
		bH = hY
		bI = uJ
		bJ = uJ
		bK = uJ
		bL = uJ
		goto G
	}
	aaD = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < aaD {
		goto kK
	}
	aaE = aaD + -1
	*(*int32)(unsafe.Add(a, uint32(hY))) = aaE
	if aaE != 0 {
		goto kK
	}
	m.Env.X_Py_Dealloc(m, hY)
	a = m.M
kK:
	cO = m.Env.PyDict_New(m)
	a = m.M
	if cO == 0 {
		L = 1028
		N = 1
		O = 0
		goto c
	}
	aaF = m.G1
	bdL = *(*int32)(unsafe.Add(a, uint32(aaF)+uint32(_consts[328])))
	bdM = *(*int32)(unsafe.Add(a, uint32(aaF)+uint32(_consts[182])))
	bdN = m.Env.PyDict_SetItem(m, cO, bdL, bdM)
	a = m.M
	if bdN < 0 {
		goto aV
	}
	aaG = m.G1
	bdO = *(*int32)(unsafe.Add(a, uint32(aaG)+uint32(_consts[380])))
	bdP = *(*int32)(unsafe.Add(a, uint32(aaG)+uint32(_consts[321])))
	bdQ = m.Env.PyDict_SetItem(m, cO, bdO, bdP)
	a = m.M
	if bdQ < 0 {
		goto aV
	}
	aaH = m.G1
	bdR = *(*int32)(unsafe.Add(a, uint32(aaH)+uint32(_consts[381])))
	bdS = *(*int32)(unsafe.Add(a, uint32(aaH)+uint32(_consts[257])))
	bdT = m.Env.PyDict_SetItem(m, cO, bdR, bdS)
	a = m.M
	if bdT < 0 {
		goto aV
	}
	aaI = m.G1
	bdU = *(*int32)(unsafe.Add(a, uint32(aaI)+uint32(_consts[192])))
	bdV = *(*int32)(unsafe.Add(a, uint32(aaI)+uint32(_consts[193])))
	bdW = m.Env.PyDict_SetItem(m, cO, bdU, bdV)
	a = m.M
	if bdW < 0 {
		goto aV
	}
	uK = m.G1
	Fu = 0
	bdX = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[382])))
	bdY = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[189])))
	bdZ = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[1])))
	bd0 = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[383])))
	hZ = Fn6209(m, uK+797648, Fu, bdX, Fu, bdY, bdZ, bd0)
	a = m.M
	if hZ == Fu {
		goto aV
	}
	bd1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hZ)+76)) = cO
	uL = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < uL {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = uL + 1
	if uL == 1073741823 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = uL
	if uL != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
dI:
	aaJ = m.G1
	bd2 = *(*int32)(unsafe.Add(a, uint32(aaJ)+uint32(_consts[1])))
	bd3 = *(*int32)(unsafe.Add(a, uint32(aaJ)+uint32(_consts[382])))
	bd4 = m.Env.PyDict_SetItem(m, bd2, bd3, hZ)
	a = m.M
	if !(0 <= bd4) {
		h0 = 0
		e = h0
		d = b
		o = 1028
		p = 1
		f = h0
		g = h0
		h = h0
		i = h0
		j = h0
		k = h0
		l = hZ
		n = h0
		goto a
	}
	aaK = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < aaK {
		goto kL
	}
	aaL = aaK + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = aaL
	if aaL != 0 {
		goto kL
	}
	m.Env.X_Py_Dealloc(m, hZ)
	a = m.M
kL:
	bd5 = m.G1
	bd6 = *(*int32)(unsafe.Add(a, uint32(bd5)+uint32(_consts[70])))
	qx = Fn6204(m, bd6)
	a = m.M
	if qx == 0 {
		ax = 1038
		ay = 1
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qx
	bA = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bA == 0 {
		h1 = 0
		e = h1
		d = b
		o = 1038
		p = 1
		f = h1
		g = h1
		h = h1
		i = h1
		j = h1
		k = h1
		l = qx
		n = h1
		goto a
	}
	aaM = *(*int32)(unsafe.Add(a, uint32(qx)))
	if 1073741823 < aaM {
		goto kM
	}
	aaN = aaM + -1
	*(*int32)(unsafe.Add(a, uint32(qx))) = aaN
	if aaN != 0 {
		goto kM
	}
	m.Env.X_Py_Dealloc(m, qx)
	a = m.M
kM:
	aaO = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < aaO {
		goto s0
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = aaO + 1
s0:
	cP = Fn6206(m, bA)
	a = m.M
	if cP == 0 {
		le = 0
		e = le
		d = b
		o = 1038
		p = 1
		f = bA
		g = le
		h = le
		i = le
		j = le
		k = le
		l = bA
		n = le
		goto a
	}
	aaP = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < aaP {
		goto kN
	}
	aaQ = aaP + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = aaQ
	if aaQ != 0 {
		goto kN
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
kN:
	h2 = Fn6207(m, cP)
	a = m.M
	if h2 == 0 {
		lf = 0
		e = lf
		d = b
		o = 1038
		p = 1
		f = bA
		g = lf
		h = lf
		i = lf
		j = lf
		k = cP
		l = lf
		n = lf
		goto a
	}
	aaR = m.G1
	aaS = *(*int32)(unsafe.Add(a, uint32(aaR)+uint32(_consts[384])))
	bd7 = *(*int32)(unsafe.Add(a, uint32(aaR)+uint32(_consts[189])))
	cb = Fn6208(m, h2, cP, aaS, aaS, bd7, 0)
	a = m.M
	if cb == 0 {
		uM = 0
		aPb = uM
		aPc = 1038
		aPd = 1
		aPe = uM
		aPf = uM
		aPg = uM
		aPh = uM
		goto gt
	}
	if cP == bA {
		goto s1
	}
	bd8 = m.G1
	bd9 = m.Env.PyDict_SetItemString(m, cb, bd8+88111, bA)
	a = m.M
	if !(0 <= bd9) {
		Bh = 0
		aPb = Bh
		aPc = 1038
		aPd = 1
		aPe = Bh
		aPf = cb
		aPg = Bh
		aPh = Bh
		goto gt
	}
s1:
	aaT = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < aaT {
		goto kO
	}
	aaU = aaT + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = aaU
	if aaU != 0 {
		goto kO
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
kO:
	J = m.Env.X_PyDict_NewPresized(m, int32(41))
	a = m.M
	if J == 0 {
		goto gu
	}
	aaV = m.G1
	bea = *(*int32)(unsafe.Add(a, uint32(aaV)+uint32(_consts[320])))
	beb = *(*int32)(unsafe.Add(a, uint32(aaV)+uint32(_consts[321])))
	bec = m.Env.PyDict_SetItem(m, J, bea, beb)
	a = m.M
	if bec < 0 {
		goto d
	}
	aaW = m.G1
	bed = *(*int32)(unsafe.Add(a, uint32(aaW)+uint32(_consts[322])))
	bee = *(*int32)(unsafe.Add(a, uint32(aaW)+uint32(_consts[323])))
	bef = m.Env.PyDict_SetItem(m, J, bed, bee)
	a = m.M
	if bef < 0 {
		goto d
	}
	aaX = m.G1
	beg = *(*int32)(unsafe.Add(a, uint32(aaX)+uint32(_consts[385])))
	beh = *(*int32)(unsafe.Add(a, uint32(aaX)+uint32(_consts[300])))
	bei = m.Env.PyDict_SetItem(m, J, beg, beh)
	a = m.M
	if bei < 0 {
		goto d
	}
	aaY = m.G1
	bej = *(*int32)(unsafe.Add(a, uint32(aaY)+uint32(_consts[386])))
	bek = *(*int32)(unsafe.Add(a, uint32(aaY)+uint32(_consts[257])))
	bel = m.Env.PyDict_SetItem(m, J, bej, bek)
	a = m.M
	if bel < 0 {
		goto d
	}
	aaZ = m.G1
	bem = *(*int32)(unsafe.Add(a, uint32(aaZ)+uint32(_consts[387])))
	ben = *(*int32)(unsafe.Add(a, uint32(aaZ)+uint32(_consts[324])))
	beo = m.Env.PyDict_SetItem(m, J, bem, ben)
	a = m.M
	if beo < 0 {
		goto d
	}
	aa0 = m.G1
	bep = *(*int32)(unsafe.Add(a, uint32(aa0)+uint32(_consts[388])))
	beq = *(*int32)(unsafe.Add(a, uint32(aa0)+uint32(_consts[321])))
	ber = m.Env.PyDict_SetItem(m, J, bep, beq)
	a = m.M
	if ber < 0 {
		goto d
	}
	aa1 = m.G1
	bes = *(*int32)(unsafe.Add(a, uint32(aa1)+uint32(_consts[186])))
	bet = *(*int32)(unsafe.Add(a, uint32(aa1)+uint32(_consts[224])))
	beu = m.Env.PyDict_SetItem(m, J, bes, bet)
	a = m.M
	if beu < 0 {
		goto d
	}
	aa2 = m.G1
	bev = *(*int32)(unsafe.Add(a, uint32(aa2)+uint32(_consts[389])))
	bew = *(*int32)(unsafe.Add(a, uint32(aa2)+uint32(_consts[324])))
	bex = m.Env.PyDict_SetItem(m, J, bev, bew)
	a = m.M
	if bex < 0 {
		goto d
	}
	aa3 = m.G1
	bey = *(*int32)(unsafe.Add(a, uint32(aa3)+uint32(_consts[293])))
	bez = *(*int32)(unsafe.Add(a, uint32(aa3)+uint32(_consts[274])))
	beA = m.Env.PyDict_SetItem(m, J, bey, bez)
	a = m.M
	if beA < 0 {
		goto d
	}
	aa4 = m.G1
	beB = *(*int32)(unsafe.Add(a, uint32(aa4)+uint32(_consts[294])))
	beC = *(*int32)(unsafe.Add(a, uint32(aa4)+uint32(_consts[274])))
	beD = m.Env.PyDict_SetItem(m, J, beB, beC)
	a = m.M
	if beD < 0 {
		goto d
	}
	aa5 = m.G1
	beE = *(*int32)(unsafe.Add(a, uint32(aa5)+uint32(_consts[295])))
	beF = *(*int32)(unsafe.Add(a, uint32(aa5)+uint32(_consts[275])))
	beG = m.Env.PyDict_SetItem(m, J, beE, beF)
	a = m.M
	if beG < 0 {
		goto d
	}
	aa6 = m.G1
	beH = *(*int32)(unsafe.Add(a, uint32(aa6)+uint32(_consts[296])))
	beI = *(*int32)(unsafe.Add(a, uint32(aa6)+uint32(_consts[275])))
	beJ = m.Env.PyDict_SetItem(m, J, beH, beI)
	a = m.M
	if beJ < 0 {
		goto d
	}
	aa7 = m.G1
	beK = *(*int32)(unsafe.Add(a, uint32(aa7)+uint32(_consts[297])))
	beL = *(*int32)(unsafe.Add(a, uint32(aa7)+uint32(_consts[275])))
	beM = m.Env.PyDict_SetItem(m, J, beK, beL)
	a = m.M
	if beM < 0 {
		goto d
	}
	aa8 = m.G1
	beN = *(*int32)(unsafe.Add(a, uint32(aa8)+uint32(_consts[298])))
	beO = *(*int32)(unsafe.Add(a, uint32(aa8)+uint32(_consts[275])))
	beP = m.Env.PyDict_SetItem(m, J, beN, beO)
	a = m.M
	if beP < 0 {
		goto d
	}
	aa9 = m.G1
	beQ = *(*int32)(unsafe.Add(a, uint32(aa9)+uint32(_consts[390])))
	beR = *(*int32)(unsafe.Add(a, uint32(aa9)+uint32(_consts[275])))
	beS = m.Env.PyDict_SetItem(m, J, beQ, beR)
	a = m.M
	if beS < 0 {
		goto d
	}
	aba = m.G1
	beT = *(*int32)(unsafe.Add(a, uint32(aba)+uint32(_consts[290])))
	beU = *(*int32)(unsafe.Add(a, uint32(aba)+uint32(_consts[291])))
	beV = m.Env.PyDict_SetItem(m, J, beT, beU)
	a = m.M
	if beV < 0 {
		goto d
	}
	abb = m.G1
	beW = *(*int32)(unsafe.Add(a, uint32(abb)+uint32(_consts[299])))
	beX = *(*int32)(unsafe.Add(a, uint32(abb)+uint32(_consts[300])))
	beY = m.Env.PyDict_SetItem(m, J, beW, beX)
	a = m.M
	if beY < 0 {
		goto d
	}
	abc = m.G1
	beZ = *(*int32)(unsafe.Add(a, uint32(abc)+uint32(_consts[391])))
	be0 = *(*int32)(unsafe.Add(a, uint32(abc)+uint32(_consts[392])))
	be1 = m.Env.PyDict_SetItem(m, J, beZ, be0)
	a = m.M
	if be1 < 0 {
		goto d
	}
	abd = m.G1
	be2 = *(*int32)(unsafe.Add(a, uint32(abd)+uint32(_consts[393])))
	be3 = *(*int32)(unsafe.Add(a, uint32(abd)+uint32(_consts[394])))
	be4 = m.Env.PyDict_SetItem(m, J, be2, be3)
	a = m.M
	if be4 < 0 {
		goto d
	}
	abe = m.G1
	be5 = *(*int32)(unsafe.Add(a, uint32(abe)+uint32(_consts[395])))
	be6 = *(*int32)(unsafe.Add(a, uint32(abe)+uint32(_consts[396])))
	be7 = m.Env.PyDict_SetItem(m, J, be5, be6)
	a = m.M
	if be7 < 0 {
		goto d
	}
	abf = m.G1
	be8 = *(*int32)(unsafe.Add(a, uint32(abf)+uint32(_consts[302])))
	be9 = *(*int32)(unsafe.Add(a, uint32(abf)+uint32(_consts[303])))
	bfa = m.Env.PyDict_SetItem(m, J, be8, be9)
	a = m.M
	if bfa < 0 {
		goto d
	}
	abg = m.G1
	bfb = *(*int32)(unsafe.Add(a, uint32(abg)+uint32(_consts[397])))
	bfc = *(*int32)(unsafe.Add(a, uint32(abg)+uint32(_consts[285])))
	bfd = m.Env.PyDict_SetItem(m, J, bfb, bfc)
	a = m.M
	if bfd < 0 {
		goto d
	}
	abh = m.G1
	bfe = *(*int32)(unsafe.Add(a, uint32(abh)+uint32(_consts[398])))
	bff = *(*int32)(unsafe.Add(a, uint32(abh)+uint32(_consts[399])))
	bfg = m.Env.PyDict_SetItem(m, J, bfe, bff)
	a = m.M
	if bfg < 0 {
		goto d
	}
	abi = m.G1
	bfh = *(*int32)(unsafe.Add(a, uint32(abi)+uint32(_consts[400])))
	bfi = *(*int32)(unsafe.Add(a, uint32(abi)+uint32(_consts[401])))
	bfj = m.Env.PyDict_SetItem(m, J, bfh, bfi)
	a = m.M
	if bfj < 0 {
		goto d
	}
	abj = m.G1
	bfk = *(*int32)(unsafe.Add(a, uint32(abj)+uint32(_consts[318])))
	bfl = *(*int32)(unsafe.Add(a, uint32(abj)+uint32(_consts[321])))
	bfm = m.Env.PyDict_SetItem(m, J, bfk, bfl)
	a = m.M
	if bfm < 0 {
		goto d
	}
	abk = m.G1
	bfn = *(*int32)(unsafe.Add(a, uint32(abk)+uint32(_consts[402])))
	bfo = *(*int32)(unsafe.Add(a, uint32(abk)+uint32(_consts[257])))
	bfp = m.Env.PyDict_SetItem(m, J, bfn, bfo)
	a = m.M
	if bfp < 0 {
		goto d
	}
	abl = m.G1
	bfq = *(*int32)(unsafe.Add(a, uint32(abl)+uint32(_consts[403])))
	bfr = *(*int32)(unsafe.Add(a, uint32(abl)+uint32(_consts[321])))
	bfs = m.Env.PyDict_SetItem(m, J, bfq, bfr)
	a = m.M
	if bfs < 0 {
		goto d
	}
	abm = m.G1
	bft = *(*int32)(unsafe.Add(a, uint32(abm)+uint32(_consts[404])))
	bfu = *(*int32)(unsafe.Add(a, uint32(abm)+uint32(_consts[281])))
	bfv = m.Env.PyDict_SetItem(m, J, bft, bfu)
	a = m.M
	if bfv < 0 {
		goto d
	}
	abn = m.G1
	bfw = *(*int32)(unsafe.Add(a, uint32(abn)+uint32(_consts[405])))
	bfx = *(*int32)(unsafe.Add(a, uint32(abn)+uint32(_consts[406])))
	bfy = m.Env.PyDict_SetItem(m, J, bfw, bfx)
	a = m.M
	if bfy < 0 {
		goto d
	}
	abo = m.G1
	bfz = *(*int32)(unsafe.Add(a, uint32(abo)+uint32(_consts[407])))
	bfA = *(*int32)(unsafe.Add(a, uint32(abo)+uint32(_consts[321])))
	bfB = m.Env.PyDict_SetItem(m, J, bfz, bfA)
	a = m.M
	if bfB < 0 {
		goto d
	}
	abp = m.G1
	bfC = *(*int32)(unsafe.Add(a, uint32(abp)+uint32(_consts[284])))
	bfD = *(*int32)(unsafe.Add(a, uint32(abp)+uint32(_consts[285])))
	bfE = m.Env.PyDict_SetItem(m, J, bfC, bfD)
	a = m.M
	if bfE < 0 {
		goto d
	}
	abq = m.G1
	bfF = *(*int32)(unsafe.Add(a, uint32(abq)+uint32(_consts[292])))
	bfG = *(*int32)(unsafe.Add(a, uint32(abq)+uint32(_consts[272])))
	bfH = m.Env.PyDict_SetItem(m, J, bfF, bfG)
	a = m.M
	if bfH < 0 {
		goto d
	}
	abr = m.G1
	bfI = *(*int32)(unsafe.Add(a, uint32(abr)+uint32(_consts[304])))
	bfJ = *(*int32)(unsafe.Add(a, uint32(abr)+uint32(_consts[272])))
	bfK = m.Env.PyDict_SetItem(m, J, bfI, bfJ)
	a = m.M
	if bfK < 0 {
		goto d
	}
	abs = m.G1
	bfL = *(*int32)(unsafe.Add(a, uint32(abs)+uint32(_consts[319])))
	bfM = *(*int32)(unsafe.Add(a, uint32(abs)+uint32(_consts[408])))
	bfN = m.Env.PyDict_SetItem(m, J, bfL, bfM)
	a = m.M
	if bfN < 0 {
		goto d
	}
	abt = m.G1
	bfO = *(*int32)(unsafe.Add(a, uint32(abt)+uint32(_consts[409])))
	bfP = *(*int32)(unsafe.Add(a, uint32(abt)+uint32(_consts[321])))
	bfQ = m.Env.PyDict_SetItem(m, J, bfO, bfP)
	a = m.M
	if bfQ < 0 {
		goto d
	}
	abu = m.G1
	bfR = *(*int32)(unsafe.Add(a, uint32(abu)+uint32(_consts[410])))
	bfS = *(*int32)(unsafe.Add(a, uint32(abu)+uint32(_consts[411])))
	bfT = m.Env.PyDict_SetItem(m, J, bfR, bfS)
	a = m.M
	if bfT < 0 {
		goto d
	}
	abv = m.G1
	bfU = *(*int32)(unsafe.Add(a, uint32(abv)+uint32(_consts[279])))
	bfV = *(*int32)(unsafe.Add(a, uint32(abv)+uint32(_consts[96])))
	bfW = m.Env.PyDict_SetItem(m, J, bfU, bfV)
	a = m.M
	if bfW < 0 {
		goto d
	}
	abw = m.G1
	bfX = *(*int32)(unsafe.Add(a, uint32(abw)+uint32(_consts[412])))
	bfY = *(*int32)(unsafe.Add(a, uint32(abw)+uint32(_consts[275])))
	bfZ = m.Env.PyDict_SetItem(m, J, bfX, bfY)
	a = m.M
	if bfZ < 0 {
		goto d
	}
	abx = m.G1
	bf0 = *(*int32)(unsafe.Add(a, uint32(abx)+uint32(_consts[289])))
	bf1 = *(*int32)(unsafe.Add(a, uint32(abx)+uint32(_consts[272])))
	bf2 = m.Env.PyDict_SetItem(m, J, bf0, bf1)
	a = m.M
	if bf2 < 0 {
		goto d
	}
	aby = m.G1
	bf3 = *(*int32)(unsafe.Add(a, uint32(aby)+uint32(_consts[413])))
	bf4 = *(*int32)(unsafe.Add(a, uint32(aby)+uint32(_consts[275])))
	bf5 = m.Env.PyDict_SetItem(m, J, bf3, bf4)
	a = m.M
	if bf5 < 0 {
		goto d
	}
	abz = m.G1
	bf6 = *(*int32)(unsafe.Add(a, uint32(abz)+uint32(_consts[305])))
	bf7 = *(*int32)(unsafe.Add(a, uint32(abz)+uint32(_consts[275])))
	bf8 = m.Env.PyDict_SetItem(m, J, bf6, bf7)
	a = m.M
	if bf8 < 0 {
		goto d
	}
	bf9 = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	bga = m.G9
	bgb = m.G1
	abA = *(*int32)(unsafe.Add(a, uint32(bgb)+uint32(_consts[359])))
	if bf9 != bga {
		goto s2
	}
	bgc = m.Env.PyDict_SetItem(m, cb, abA, J)
	a = m.M
	abB = bgc
s3:
	if abB < 0 {
		goto d
	}
	abC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < abC {
		goto kP
	}
	abD = abC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = abD
	if abD != 0 {
		goto kP
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
kP:
	bge = m.G1
	bgf = *(*int32)(unsafe.Add(a, uint32(bge)+uint32(_consts[384])))
	lg = Fn6210(m, h2, bgf, cP, cb)
	a = m.M
	if lg == 0 {
		goto gu
	}
	bgg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lg)
	a = m.M
	abE = m.G1
	bgh = *(*int32)(unsafe.Add(a, uint32(abE)+uint32(_consts[1])))
	bgi = *(*int32)(unsafe.Add(a, uint32(abE)+uint32(_consts[384])))
	bgj = m.Env.PyDict_SetItem(m, bgh, bgi, lg)
	a = m.M
	if 0 <= bgj {
		goto s4
	}
	Bi = 0
	Ji = Bi
	Jj = 1038
	Jk = 1
	Jl = lg
	Jm = Bi
	Jn = cb
	Jo = Bi
	Jp = Bi
	goto cr
s2:
	bgd = m.Env.PyObject_SetItem(m, cb, abA, J)
	a = m.M
	abB = bgd
	goto s3
s4:
	abF = *(*int32)(unsafe.Add(a, uint32(lg)))
	if 1073741823 < abF {
		goto kQ
	}
	abG = abF + -1
	*(*int32)(unsafe.Add(a, uint32(lg))) = abG
	if abG != 0 {
		goto kQ
	}
	m.Env.X_Py_Dealloc(m, lg)
	a = m.M
kQ:
	abH = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < abH {
		goto kR
	}
	abI = abH + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = abI
	if abI != 0 {
		goto kR
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
kR:
	abJ = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < abJ {
		goto kS
	}
	abK = abJ + -1
	*(*int32)(unsafe.Add(a, uint32(h2))) = abK
	if abK != 0 {
		goto kS
	}
	m.Env.X_Py_Dealloc(m, h2)
	a = m.M
kS:
	abL = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < abL {
		goto kT
	}
	abM = abL + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = abM
	if abM != 0 {
		goto kT
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
kT:
	bgk = m.G1
	bgl = *(*int32)(unsafe.Add(a, uint32(bgk)+uint32(_consts[40])))
	h3 = Fn6204(m, bgl)
	a = m.M
	if h3 == 0 {
		aPi = 1082
		aPj = 1
		goto gp
	}
	bgm = m.G1
	abN = *(*int32)(unsafe.Add(a, uint32(bgm)+uint32(_consts[414])))
	bgn = *(*int32)(unsafe.Add(a, uint32(h3)+4))
	abO = *(*int32)(unsafe.Add(a, uint32(bgn)+72))
	if abO == 0 {
		goto s5
	}
	bgo = m.T0[abO].(func(*base.Module, int32, int32) int32)(m, h3, abN)
	a = m.M
	lh = bgo
s6:
	if lh != 0 {
		goto s7
	}
	h4 = 0
	e = h4
	d = b
	o = 1082
	p = 1
	f = h4
	g = h4
	h = h4
	i = h4
	j = h4
	k = h3
	l = h4
	n = h4
	goto a
s5:
	bgp = m.Env.PyObject_GetAttr(m, h3, abN)
	a = m.M
	lh = bgp
	goto s6
s7:
	abP = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < abP {
		goto kU
	}
	abQ = abP + -1
	*(*int32)(unsafe.Add(a, uint32(h3))) = abQ
	if abQ != 0 {
		goto kU
	}
	m.Env.X_Py_Dealloc(m, h3)
	a = m.M
kU:
	bgq = m.G33
	h5 = Fn6205(m, lh, bgq)
	a = m.M
	if h5 == 0 {
		h6 = 0
		e = h6
		d = b
		o = 1082
		p = 1
		f = h6
		g = h6
		h = h6
		i = h6
		j = h6
		k = h6
		l = lh
		n = h6
		goto a
	}
	abR = *(*int32)(unsafe.Add(a, uint32(lh)))
	if 1073741823 < abR {
		goto kV
	}
	abS = abR + -1
	*(*int32)(unsafe.Add(a, uint32(lh))) = abS
	if abS != 0 {
		goto kV
	}
	m.Env.X_Py_Dealloc(m, lh)
	a = m.M
kV:
	bgr = m.G1
	bgs = *(*int32)(unsafe.Add(a, uint32(bgr)+uint32(_consts[257])))
	qy = Fn6204(m, bgs)
	a = m.M
	if qy == 0 {
		uN = 0
		aO4 = uN
		aO5 = 1082
		aO6 = 1
		aO7 = uN
		aO8 = uN
		aO9 = uN
		aPa = uN
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qy
	bgt = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bgt
	qz = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if qz == 0 {
		li = 0
		e = li
		d = b
		o = 1082
		p = 1
		f = li
		g = li
		h = li
		i = li
		j = li
		k = h5
		l = qy
		n = li
		goto a
	}
	abT = *(*int32)(unsafe.Add(a, uint32(qy)))
	if 1073741823 < abT {
		goto kW
	}
	abU = abT + -1
	*(*int32)(unsafe.Add(a, uint32(qy))) = abU
	if abU != 0 {
		goto kW
	}
	m.Env.X_Py_Dealloc(m, qy)
	a = m.M
kW:
	bgu = m.G9
	qA = Fn6205(m, bgu, qz)
	a = m.M
	if qA == 0 {
		Bj = 0
		aO4 = Bj
		aO5 = 1082
		aO6 = 1
		aO7 = Bj
		aO8 = qz
		aO9 = Bj
		aPa = Bj
		goto gv
	}
	abV = *(*int32)(unsafe.Add(a, uint32(qz)))
	if 1073741823 < abV {
		goto kX
	}
	abW = abV + -1
	*(*int32)(unsafe.Add(a, uint32(qz))) = abW
	if abW != 0 {
		goto kX
	}
	m.Env.X_Py_Dealloc(m, qz)
	a = m.M
kX:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qA
	bgv = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bgv
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h5
	qB = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if qB == 0 {
		lj = 0
		e = lj
		d = b
		o = 1082
		p = 1
		f = lj
		g = lj
		h = lj
		i = lj
		j = lj
		k = h5
		l = qA
		n = lj
		goto a
	}
	abX = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < abX {
		goto kY
	}
	abY = abX + -1
	*(*int32)(unsafe.Add(a, uint32(h5))) = abY
	if abY != 0 {
		goto kY
	}
	m.Env.X_Py_Dealloc(m, h5)
	a = m.M
kY:
	abZ = *(*int32)(unsafe.Add(a, uint32(qA)))
	if 1073741823 < abZ {
		goto kZ
	}
	ab0 = abZ + -1
	*(*int32)(unsafe.Add(a, uint32(qA))) = ab0
	if ab0 != 0 {
		goto kZ
	}
	m.Env.X_Py_Dealloc(m, qA)
	a = m.M
kZ:
	bgw = m.G13
	qC = Fn6205(m, bgw, qB)
	a = m.M
	if qC == 0 {
		uO = 0
		bE = uO
		bF = 1082
		bG = 1
		bH = uO
		bI = uO
		bJ = qB
		bK = uO
		bL = uO
		goto G
	}
	ab1 = *(*int32)(unsafe.Add(a, uint32(qB)))
	if 1073741823 < ab1 {
		goto k0
	}
	ab2 = ab1 + -1
	*(*int32)(unsafe.Add(a, uint32(qB))) = ab2
	if ab2 != 0 {
		goto k0
	}
	m.Env.X_Py_Dealloc(m, qB)
	a = m.M
k0:
	ab3 = m.G1
	bgx = *(*int32)(unsafe.Add(a, uint32(ab3)+uint32(_consts[1])))
	bgy = *(*int32)(unsafe.Add(a, uint32(ab3)+uint32(_consts[415])))
	bgz = m.Env.PyDict_SetItem(m, bgx, bgy, qC)
	a = m.M
	if !(0 <= bgz) {
		h7 = 0
		e = h7
		d = b
		o = 1082
		p = 1
		f = h7
		g = h7
		h = h7
		i = h7
		j = h7
		k = h7
		l = qC
		n = h7
		goto a
	}
	ab4 = *(*int32)(unsafe.Add(a, uint32(qC)))
	if 1073741823 < ab4 {
		goto k1
	}
	ab5 = ab4 + -1
	*(*int32)(unsafe.Add(a, uint32(qC))) = ab5
	if ab5 != 0 {
		goto k1
	}
	m.Env.X_Py_Dealloc(m, qC)
	a = m.M
k1:
	P = m.Env.X_PyDict_NewPresized(m, int32(32))
	a = m.M
	if P == 0 {
		L = 1085
		N = 1
		O = 0
		goto c
	}
	ab6 = m.G1
	bgA = *(*int32)(unsafe.Add(a, uint32(ab6)+uint32(_consts[416])))
	bgB = *(*int32)(unsafe.Add(a, uint32(ab6)+uint32(_consts[384])))
	bgC = m.Env.PyDict_SetItem(m, P, bgA, bgB)
	a = m.M
	if bgC < 0 {
		goto aq
	}
	ab7 = m.G1
	bgD = *(*int32)(unsafe.Add(a, uint32(ab7)+uint32(_consts[320])))
	bgE = *(*int32)(unsafe.Add(a, uint32(ab7)+uint32(_consts[321])))
	bgF = m.Env.PyDict_SetItem(m, P, bgD, bgE)
	a = m.M
	if bgF < 0 {
		goto aq
	}
	ab8 = m.G1
	bgG = *(*int32)(unsafe.Add(a, uint32(ab8)+uint32(_consts[322])))
	bgH = *(*int32)(unsafe.Add(a, uint32(ab8)+uint32(_consts[323])))
	bgI = m.Env.PyDict_SetItem(m, P, bgG, bgH)
	a = m.M
	if bgI < 0 {
		goto aq
	}
	ab9 = m.G1
	bgJ = *(*int32)(unsafe.Add(a, uint32(ab9)+uint32(_consts[417])))
	bgK = *(*int32)(unsafe.Add(a, uint32(ab9)+uint32(_consts[418])))
	bgL = m.Env.PyDict_SetItem(m, P, bgJ, bgK)
	a = m.M
	if bgL < 0 {
		goto aq
	}
	aca = m.G1
	bgM = *(*int32)(unsafe.Add(a, uint32(aca)+uint32(_consts[386])))
	bgN = *(*int32)(unsafe.Add(a, uint32(aca)+uint32(_consts[257])))
	bgO = m.Env.PyDict_SetItem(m, P, bgM, bgN)
	a = m.M
	if bgO < 0 {
		goto aq
	}
	acb = m.G1
	bgP = *(*int32)(unsafe.Add(a, uint32(acb)+uint32(_consts[284])))
	bgQ = *(*int32)(unsafe.Add(a, uint32(acb)+uint32(_consts[285])))
	bgR = m.Env.PyDict_SetItem(m, P, bgP, bgQ)
	a = m.M
	if bgR < 0 {
		goto aq
	}
	acc = m.G1
	bgS = *(*int32)(unsafe.Add(a, uint32(acc)+uint32(_consts[398])))
	bgT = *(*int32)(unsafe.Add(a, uint32(acc)+uint32(_consts[419])))
	bgU = m.Env.PyDict_SetItem(m, P, bgS, bgT)
	a = m.M
	if bgU < 0 {
		goto aq
	}
	acd = m.G1
	bgV = *(*int32)(unsafe.Add(a, uint32(acd)+uint32(_consts[319])))
	bgW = *(*int32)(unsafe.Add(a, uint32(acd)+uint32(_consts[325])))
	bgX = m.Env.PyDict_SetItem(m, P, bgV, bgW)
	a = m.M
	if bgX < 0 {
		goto w
	}
	ace = m.G1
	bgY = *(*int32)(unsafe.Add(a, uint32(ace)+uint32(_consts[387])))
	bgZ = *(*int32)(unsafe.Add(a, uint32(ace)+uint32(_consts[324])))
	bg0 = m.Env.PyDict_SetItem(m, P, bgY, bgZ)
	a = m.M
	if bg0 < 0 {
		goto w
	}
	acf = m.G1
	bg1 = *(*int32)(unsafe.Add(a, uint32(acf)+uint32(_consts[409])))
	bg2 = *(*int32)(unsafe.Add(a, uint32(acf)+uint32(_consts[324])))
	bg3 = m.Env.PyDict_SetItem(m, P, bg1, bg2)
	a = m.M
	if bg3 < 0 {
		goto w
	}
	acg = m.G1
	bg4 = *(*int32)(unsafe.Add(a, uint32(acg)+uint32(_consts[388])))
	bg5 = *(*int32)(unsafe.Add(a, uint32(acg)+uint32(_consts[321])))
	bg6 = m.Env.PyDict_SetItem(m, P, bg4, bg5)
	a = m.M
	if bg6 < 0 {
		goto w
	}
	ach = m.G1
	bg7 = *(*int32)(unsafe.Add(a, uint32(ach)+uint32(_consts[400])))
	bg8 = *(*int32)(unsafe.Add(a, uint32(ach)+uint32(_consts[420])))
	bg9 = m.Env.PyDict_SetItem(m, P, bg7, bg8)
	a = m.M
	if bg9 < 0 {
		goto w
	}
	aci = m.G1
	bha = *(*int32)(unsafe.Add(a, uint32(aci)+uint32(_consts[186])))
	bhb = *(*int32)(unsafe.Add(a, uint32(aci)+uint32(_consts[224])))
	bhc = m.Env.PyDict_SetItem(m, P, bha, bhb)
	a = m.M
	if bhc < 0 {
		goto w
	}
	acj = m.G1
	bhd = *(*int32)(unsafe.Add(a, uint32(acj)+uint32(_consts[318])))
	bhe = *(*int32)(unsafe.Add(a, uint32(acj)+uint32(_consts[324])))
	bhf = m.Env.PyDict_SetItem(m, P, bhd, bhe)
	a = m.M
	if bhf < 0 {
		goto w
	}
	ack = m.G1
	bhg = *(*int32)(unsafe.Add(a, uint32(ack)+uint32(_consts[405])))
	bhh = *(*int32)(unsafe.Add(a, uint32(ack)+uint32(_consts[421])))
	bhi = m.Env.PyDict_SetItem(m, P, bhg, bhh)
	a = m.M
	if bhi < 0 {
		goto w
	}
	acl = m.G1
	bhj = *(*int32)(unsafe.Add(a, uint32(acl)+uint32(_consts[389])))
	bhk = *(*int32)(unsafe.Add(a, uint32(acl)+uint32(_consts[324])))
	bhl = m.Env.PyDict_SetItem(m, P, bhj, bhk)
	a = m.M
	if bhl < 0 {
		goto w
	}
	acm = m.G1
	bhm = *(*int32)(unsafe.Add(a, uint32(acm)+uint32(_consts[293])))
	bhn = *(*int32)(unsafe.Add(a, uint32(acm)+uint32(_consts[274])))
	bho = m.Env.PyDict_SetItem(m, P, bhm, bhn)
	a = m.M
	if bho < 0 {
		goto w
	}
	acn = m.G1
	bhp = *(*int32)(unsafe.Add(a, uint32(acn)+uint32(_consts[294])))
	bhq = *(*int32)(unsafe.Add(a, uint32(acn)+uint32(_consts[274])))
	bhr = m.Env.PyDict_SetItem(m, P, bhp, bhq)
	a = m.M
	if bhr < 0 {
		goto w
	}
	aco = m.G1
	bhs = *(*int32)(unsafe.Add(a, uint32(aco)+uint32(_consts[295])))
	bht = *(*int32)(unsafe.Add(a, uint32(aco)+uint32(_consts[275])))
	bhu = m.Env.PyDict_SetItem(m, P, bhs, bht)
	a = m.M
	if bhu < 0 {
		goto w
	}
	acp = m.G1
	bhv = *(*int32)(unsafe.Add(a, uint32(acp)+uint32(_consts[296])))
	bhw = *(*int32)(unsafe.Add(a, uint32(acp)+uint32(_consts[275])))
	bhx = m.Env.PyDict_SetItem(m, P, bhv, bhw)
	a = m.M
	if bhx < 0 {
		goto w
	}
	acq = m.G1
	bhy = *(*int32)(unsafe.Add(a, uint32(acq)+uint32(_consts[297])))
	bhz = *(*int32)(unsafe.Add(a, uint32(acq)+uint32(_consts[275])))
	bhA = m.Env.PyDict_SetItem(m, P, bhy, bhz)
	a = m.M
	if bhA < 0 {
		goto w
	}
	acr = m.G1
	bhB = *(*int32)(unsafe.Add(a, uint32(acr)+uint32(_consts[298])))
	bhC = *(*int32)(unsafe.Add(a, uint32(acr)+uint32(_consts[275])))
	bhD = m.Env.PyDict_SetItem(m, P, bhB, bhC)
	a = m.M
	if bhD < 0 {
		goto w
	}
	acs = m.G1
	bhE = *(*int32)(unsafe.Add(a, uint32(acs)+uint32(_consts[390])))
	bhF = *(*int32)(unsafe.Add(a, uint32(acs)+uint32(_consts[275])))
	bhG = m.Env.PyDict_SetItem(m, P, bhE, bhF)
	a = m.M
	if bhG < 0 {
		goto w
	}
	act = m.G1
	bhH = *(*int32)(unsafe.Add(a, uint32(act)+uint32(_consts[290])))
	bhI = *(*int32)(unsafe.Add(a, uint32(act)+uint32(_consts[291])))
	bhJ = m.Env.PyDict_SetItem(m, P, bhH, bhI)
	a = m.M
	if bhJ < 0 {
		goto w
	}
	acu = m.G1
	bhK = *(*int32)(unsafe.Add(a, uint32(acu)+uint32(_consts[299])))
	bhL = *(*int32)(unsafe.Add(a, uint32(acu)+uint32(_consts[300])))
	bhM = m.Env.PyDict_SetItem(m, P, bhK, bhL)
	a = m.M
	if bhM < 0 {
		goto w
	}
	acv = m.G1
	bhN = *(*int32)(unsafe.Add(a, uint32(acv)+uint32(_consts[391])))
	bhO = *(*int32)(unsafe.Add(a, uint32(acv)+uint32(_consts[392])))
	bhP = m.Env.PyDict_SetItem(m, P, bhN, bhO)
	a = m.M
	if bhP < 0 {
		goto w
	}
	acw = m.G1
	bhQ = *(*int32)(unsafe.Add(a, uint32(acw)+uint32(_consts[393])))
	bhR = *(*int32)(unsafe.Add(a, uint32(acw)+uint32(_consts[394])))
	bhS = m.Env.PyDict_SetItem(m, P, bhQ, bhR)
	a = m.M
	if bhS < 0 {
		goto w
	}
	acx = m.G1
	bhT = *(*int32)(unsafe.Add(a, uint32(acx)+uint32(_consts[395])))
	bhU = *(*int32)(unsafe.Add(a, uint32(acx)+uint32(_consts[396])))
	bhV = m.Env.PyDict_SetItem(m, P, bhT, bhU)
	a = m.M
	if bhV < 0 {
		goto w
	}
	acy = m.G1
	bhW = *(*int32)(unsafe.Add(a, uint32(acy)+uint32(_consts[302])))
	bhX = *(*int32)(unsafe.Add(a, uint32(acy)+uint32(_consts[303])))
	bhY = m.Env.PyDict_SetItem(m, P, bhW, bhX)
	a = m.M
	if bhY < 0 {
		goto w
	}
	acz = m.G1
	bhZ = *(*int32)(unsafe.Add(a, uint32(acz)+uint32(_consts[385])))
	bh0 = *(*int32)(unsafe.Add(a, uint32(acz)+uint32(_consts[300])))
	bh1 = m.Env.PyDict_SetItem(m, P, bhZ, bh0)
	a = m.M
	if bh1 < 0 {
		goto w
	}
	acA = m.G1
	bh2 = *(*int32)(unsafe.Add(a, uint32(acA)+uint32(_consts[397])))
	bh3 = *(*int32)(unsafe.Add(a, uint32(acA)+uint32(_consts[285])))
	bh4 = m.Env.PyDict_SetItem(m, P, bh2, bh3)
	a = m.M
	if bh4 < 0 {
		goto w
	}
	acB = m.G1
	bh5 = *(*int32)(unsafe.Add(a, uint32(acB)+uint32(_consts[192])))
	bh6 = *(*int32)(unsafe.Add(a, uint32(acB)+uint32(_consts[193])))
	bh7 = m.Env.PyDict_SetItem(m, P, bh5, bh6)
	a = m.M
	if bh7 < 0 {
		goto w
	}
	uP = m.G1
	Fv = 0
	bh8 = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[422])))
	bh9 = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[189])))
	bia = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[1])))
	bib = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[423])))
	a8 = Fn6209(m, uP+797664, Fv, bh8, Fv, bh9, bia, bib)
	a = m.M
	if a8 == Fv {
		goto w
	}
	bic = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	bid = m.G1
	bie = *(*int32)(unsafe.Add(a, uint32(bid)+uint32(_consts[424])))
	acC = m.Env.PyObject_CallObject(m, bie, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+56)) = acC
	if acC == 0 {
		z4 = 1085
		z5 = 1
		goto aW
	}
	bif = m.G1
	big = *(*int32)(unsafe.Add(a, uint32(bif)+uint32(_consts[93])))
	uQ = Fn6204(m, big)
	a = m.M
	if uQ == 0 {
		goto gz
	}
	bih = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bih
	acD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = acD
	acE = Fn6211(m, uQ, b+52, -2147483647, acD)
	a = m.M
	acF = *(*int32)(unsafe.Add(a, uint32(uQ)))
	if 1073741823 < acF {
		goto k2
	}
	acG = acF + -1
	*(*int32)(unsafe.Add(a, uint32(uQ))) = acG
	if acG != 0 {
		goto k2
	}
	m.Env.X_Py_Dealloc(m, uQ)
	a = m.M
k2:
	if acE == 0 {
		goto gz
	}
	bii = *(*int32)(unsafe.Add(a, uint32(a8)+56))
	*(*int32)(unsafe.Add(a, uint32(bii)+8)) = acE
	bij = m.G1
	bik = *(*int32)(unsafe.Add(a, uint32(bij)+uint32(_consts[93])))
	qD = Fn6204(m, bik)
	a = m.M
	if qD == 0 {
		z4 = 1110
		z5 = 1
		goto aW
	}
	bil = m.G1
	bim = *(*int32)(unsafe.Add(a, uint32(bil)+uint32(_consts[163])))
	uR = Fn6204(m, bim)
	a = m.M
	if uR == 0 {
		Bk = 0
		aON = Bk
		aOO = 1110
		aOP = 1
		aOQ = qD
		aOR = Bk
		aOS = a8
		aOT = Bk
		aOU = Bk
		goto gx
	}
	acH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = acH
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = uR
	acI = Fn6211(m, qD, b+52, -2147483647, acH)
	a = m.M
	acJ = *(*int32)(unsafe.Add(a, uint32(uR)))
	if 1073741823 < acJ {
		goto k3
	}
	acK = acJ + -1
	*(*int32)(unsafe.Add(a, uint32(uR))) = acK
	if acK != 0 {
		goto k3
	}
	m.Env.X_Py_Dealloc(m, uR)
	a = m.M
k3:
	acL = *(*int32)(unsafe.Add(a, uint32(qD)))
	if 1073741823 < acL {
		goto k4
	}
	acM = acL + -1
	*(*int32)(unsafe.Add(a, uint32(qD))) = acM
	if acM != 0 {
		goto k4
	}
	m.Env.X_Py_Dealloc(m, qD)
	a = m.M
k4:
	acN = 0
	if acI == 0 {
		aOE = 1110
		aOF = 1
		goto gA
	}
	bin = *(*int32)(unsafe.Add(a, uint32(a8)+56))
	*(*int32)(unsafe.Add(a, uint32(bin)+12)) = acI
	bio = m.G1
	bip = *(*int32)(unsafe.Add(a, uint32(bio)+uint32(_consts[93])))
	qE = Fn6204(m, bip)
	a = m.M
	if qE == 0 {
		aOE = 1114
		aOF = 1
		goto gA
	}
	biq = m.G1
	bir = *(*int32)(unsafe.Add(a, uint32(biq)+uint32(_consts[138])))
	uS = Fn6204(m, bir)
	a = m.M
	if uS == 0 {
		uT = 0
		e = uT
		d = b
		o = 1115
		p = 1
		f = uT
		g = uT
		h = a8
		i = uT
		j = qE
		k = uT
		l = P
		n = acN
		goto a
	}
	acO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = acO
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = uS
	acP = Fn6211(m, qE, b+52, -2147483647, acO)
	a = m.M
	acQ = *(*int32)(unsafe.Add(a, uint32(uS)))
	if 1073741823 < acQ {
		goto k5
	}
	acR = acQ + -1
	*(*int32)(unsafe.Add(a, uint32(uS))) = acR
	if acR != 0 {
		goto k5
	}
	m.Env.X_Py_Dealloc(m, uS)
	a = m.M
k5:
	acS = *(*int32)(unsafe.Add(a, uint32(qE)))
	if 1073741823 < acS {
		goto k6
	}
	acT = acS + -1
	*(*int32)(unsafe.Add(a, uint32(qE))) = acT
	if acT != 0 {
		goto k6
	}
	m.Env.X_Py_Dealloc(m, qE)
	a = m.M
k6:
	if acP == 0 {
		z4 = 1114
		z5 = 1
		goto aW
	}
	bis = *(*int32)(unsafe.Add(a, uint32(a8)+56))
	*(*int32)(unsafe.Add(a, uint32(bis)+16)) = acP
	bit = m.G1
	biu = *(*int32)(unsafe.Add(a, uint32(bit)+uint32(_consts[93])))
	uU = Fn6204(m, biu)
	a = m.M
	if uU == 0 {
		goto gB
	}
	biv = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = biv
	acU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = acU
	acV = Fn6211(m, uU, b+52, -2147483647, acU)
	a = m.M
	acW = *(*int32)(unsafe.Add(a, uint32(uU)))
	if 1073741823 < acW {
		goto k7
	}
	acX = acW + -1
	*(*int32)(unsafe.Add(a, uint32(uU))) = acX
	if acX != 0 {
		goto k7
	}
	m.Env.X_Py_Dealloc(m, uU)
	a = m.M
k7:
	if acV == 0 {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(a8)+76)) = P
	biw = *(*int32)(unsafe.Add(a, uint32(a8)+56))
	*(*int32)(unsafe.Add(a, uint32(biw)+20)) = acV
	bix = m.G2
	*(*int32)(unsafe.Add(a, uint32(a8)+72)) = bix + 3345
	uV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < uV {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = uV + 1
	if uV == 1073741823 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = uV
	if uV != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
dJ:
	acY = m.G1
	biy = *(*int32)(unsafe.Add(a, uint32(acY)+uint32(_consts[1])))
	biz = *(*int32)(unsafe.Add(a, uint32(acY)+uint32(_consts[422])))
	biA = m.Env.PyDict_SetItem(m, biy, biz, a8)
	a = m.M
	if !(0 <= biA) {
		Bl = 0
		ta = Bl
		tb = b
		tc = 1085
		td = 1
		te = Bl
		tf = a8
		tg = Bl
		th = Bl
		goto aP
	}
	acZ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < acZ {
		goto k8
	}
	ac0 = acZ + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ac0
	if ac0 != 0 {
		goto k8
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
k8:
	biB = m.G1
	biC = *(*int32)(unsafe.Add(a, uint32(biB)+uint32(_consts[142])))
	h8 = Fn6204(m, biC)
	a = m.M
	if h8 == 0 {
		om = 1256
		on = 1
		oo = 0
		goto aB
	}
	biD = m.G1
	ac1 = *(*int32)(unsafe.Add(a, uint32(biD)+uint32(_consts[425])))
	biE = *(*int32)(unsafe.Add(a, uint32(h8)+4))
	ac2 = *(*int32)(unsafe.Add(a, uint32(biE)+72))
	if ac2 == 0 {
		goto s8
	}
	biF = m.T0[ac2].(func(*base.Module, int32, int32) int32)(m, h8, ac1)
	a = m.M
	lk = biF
s9:
	if lk != 0 {
		goto ta
	}
	Bm = 0
	ta = Bm
	tb = b
	tc = 1256
	td = 1
	te = Bm
	tf = h8
	tg = Bm
	th = Bm
	goto aP
s8:
	biG = m.Env.PyObject_GetAttr(m, h8, ac1)
	a = m.M
	lk = biG
	goto s9
ta:
	ac3 = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < ac3 {
		goto k9
	}
	ac4 = ac3 + -1
	*(*int32)(unsafe.Add(a, uint32(h8))) = ac4
	if ac4 != 0 {
		goto k9
	}
	m.Env.X_Py_Dealloc(m, h8)
	a = m.M
k9:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lk
	E = 1
	be = m.Env.PyTuple_FromArray(m, b+48, E)
	a = m.M
	if be == 0 {
		h9 = 0
		e = h9
		d = b
		o = 1256
		p = E
		f = h9
		g = h9
		h = h9
		i = h9
		j = h9
		k = h9
		l = lk
		n = h9
		goto a
	}
	ac5 = *(*int32)(unsafe.Add(a, uint32(lk)))
	if 1073741823 < ac5 {
		goto la
	}
	ac6 = ac5 + -1
	*(*int32)(unsafe.Add(a, uint32(lk))) = ac6
	if ac6 != 0 {
		goto la
	}
	m.Env.X_Py_Dealloc(m, lk)
	a = m.M
la:
	ac7 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ac7 {
		goto tb
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = ac7 + 1
tb:
	cQ = Fn6206(m, be)
	a = m.M
	if cQ == 0 {
		ll = 0
		e = ll
		d = b
		o = 1256
		p = E
		f = ll
		g = ll
		h = be
		i = ll
		j = ll
		k = ll
		l = be
		n = ll
		goto a
	}
	ac8 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ac8 {
		goto lb
	}
	ac9 = ac8 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ac9
	if ac9 != 0 {
		goto lb
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
lb:
	ia = Fn6207(m, cQ)
	a = m.M
	if ia == 0 {
		lm = 0
		e = lm
		d = b
		o = 1256
		p = E
		f = lm
		g = lm
		h = be
		i = lm
		j = lm
		k = cQ
		l = lm
		n = lm
		goto a
	}
	ada = m.G1
	adb = *(*int32)(unsafe.Add(a, uint32(ada)+uint32(_consts[426])))
	biH = *(*int32)(unsafe.Add(a, uint32(ada)+uint32(_consts[189])))
	aD = Fn6208(m, ia, cQ, adb, adb, biH, 0)
	a = m.M
	if aD == 0 {
		qF = 0
		e = qF
		d = b
		o = 1256
		p = E
		f = qF
		g = qF
		h = be
		i = qF
		j = qF
		k = cQ
		l = ia
		n = qF
		goto a
	}
	if cQ == be {
		goto tc
	}
	adc = 0
	biI = m.G1
	biJ = m.Env.PyDict_SetItemString(m, aD, biI+88111, be)
	a = m.M
	if biJ < adc {
		aOu = adc
		aOv = be
		goto gD
	}
tc:
	add = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < add {
		goto lc
	}
	ade = add + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ade
	if ade != 0 {
		goto lc
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
lc:
	aA = m.Env.PyList_New(m, int32(0))
	a = m.M
	if aA == 0 {
		uW = 0
		js = 1256
		jt = uW
		ju = uW
		jv = uW
		jw = uW
		jx = uW
		goto al
	}
	Q = m.Env.X_PyDict_NewPresized(m, int32(34))
	a = m.M
	if Q == 0 {
		Bn = 0
		js = 1256
		jt = Bn
		ju = Bn
		jv = Bn
		jw = Bn
		jx = aA
		goto al
	}
	adf = m.G1
	biK = *(*int32)(unsafe.Add(a, uint32(adf)+uint32(_consts[385])))
	biL = *(*int32)(unsafe.Add(a, uint32(adf)+uint32(_consts[300])))
	biM = m.Env.PyDict_SetItem(m, Q, biK, biL)
	a = m.M
	if biM < 0 {
		goto i
	}
	adg = m.G1
	biN = *(*int32)(unsafe.Add(a, uint32(adg)+uint32(_consts[386])))
	biO = *(*int32)(unsafe.Add(a, uint32(adg)+uint32(_consts[257])))
	biP = m.Env.PyDict_SetItem(m, Q, biN, biO)
	a = m.M
	if biP < 0 {
		goto i
	}
	adh = m.G1
	biQ = *(*int32)(unsafe.Add(a, uint32(adh)+uint32(_consts[387])))
	biR = *(*int32)(unsafe.Add(a, uint32(adh)+uint32(_consts[324])))
	biS = m.Env.PyDict_SetItem(m, Q, biQ, biR)
	a = m.M
	if biS < 0 {
		goto i
	}
	adi = m.G1
	biT = *(*int32)(unsafe.Add(a, uint32(adi)+uint32(_consts[388])))
	biU = *(*int32)(unsafe.Add(a, uint32(adi)+uint32(_consts[321])))
	biV = m.Env.PyDict_SetItem(m, Q, biT, biU)
	a = m.M
	if biV < 0 {
		goto i
	}
	adj = m.G1
	biW = *(*int32)(unsafe.Add(a, uint32(adj)+uint32(_consts[186])))
	biX = *(*int32)(unsafe.Add(a, uint32(adj)+uint32(_consts[224])))
	biY = m.Env.PyDict_SetItem(m, Q, biW, biX)
	a = m.M
	if biY < 0 {
		goto i
	}
	adk = m.G1
	biZ = *(*int32)(unsafe.Add(a, uint32(adk)+uint32(_consts[389])))
	bi0 = *(*int32)(unsafe.Add(a, uint32(adk)+uint32(_consts[324])))
	bi1 = m.Env.PyDict_SetItem(m, Q, biZ, bi0)
	a = m.M
	if bi1 < 0 {
		goto i
	}
	adl = m.G1
	bi2 = *(*int32)(unsafe.Add(a, uint32(adl)+uint32(_consts[293])))
	bi3 = *(*int32)(unsafe.Add(a, uint32(adl)+uint32(_consts[274])))
	bi4 = m.Env.PyDict_SetItem(m, Q, bi2, bi3)
	a = m.M
	if bi4 < 0 {
		goto i
	}
	adm = m.G1
	bi5 = *(*int32)(unsafe.Add(a, uint32(adm)+uint32(_consts[294])))
	bi6 = *(*int32)(unsafe.Add(a, uint32(adm)+uint32(_consts[274])))
	bi7 = m.Env.PyDict_SetItem(m, Q, bi5, bi6)
	a = m.M
	if bi7 < 0 {
		goto i
	}
	adn = m.G1
	bi8 = *(*int32)(unsafe.Add(a, uint32(adn)+uint32(_consts[295])))
	bi9 = *(*int32)(unsafe.Add(a, uint32(adn)+uint32(_consts[275])))
	bja = m.Env.PyDict_SetItem(m, Q, bi8, bi9)
	a = m.M
	if bja < 0 {
		goto i
	}
	ado = m.G1
	bjb = *(*int32)(unsafe.Add(a, uint32(ado)+uint32(_consts[296])))
	bjc = *(*int32)(unsafe.Add(a, uint32(ado)+uint32(_consts[275])))
	bjd = m.Env.PyDict_SetItem(m, Q, bjb, bjc)
	a = m.M
	if bjd < 0 {
		goto i
	}
	adp = m.G1
	bje = *(*int32)(unsafe.Add(a, uint32(adp)+uint32(_consts[297])))
	bjf = *(*int32)(unsafe.Add(a, uint32(adp)+uint32(_consts[275])))
	bjg = m.Env.PyDict_SetItem(m, Q, bje, bjf)
	a = m.M
	if bjg < 0 {
		goto i
	}
	adq = m.G1
	bjh = *(*int32)(unsafe.Add(a, uint32(adq)+uint32(_consts[298])))
	bji = *(*int32)(unsafe.Add(a, uint32(adq)+uint32(_consts[275])))
	bjj = m.Env.PyDict_SetItem(m, Q, bjh, bji)
	a = m.M
	if bjj < 0 {
		goto i
	}
	adr = m.G1
	bjk = *(*int32)(unsafe.Add(a, uint32(adr)+uint32(_consts[390])))
	bjl = *(*int32)(unsafe.Add(a, uint32(adr)+uint32(_consts[275])))
	bjm = m.Env.PyDict_SetItem(m, Q, bjk, bjl)
	a = m.M
	if bjm < 0 {
		goto i
	}
	ads = m.G1
	bjn = *(*int32)(unsafe.Add(a, uint32(ads)+uint32(_consts[290])))
	bjo = *(*int32)(unsafe.Add(a, uint32(ads)+uint32(_consts[291])))
	bjp = m.Env.PyDict_SetItem(m, Q, bjn, bjo)
	a = m.M
	if bjp < 0 {
		goto i
	}
	adt = m.G1
	bjq = *(*int32)(unsafe.Add(a, uint32(adt)+uint32(_consts[299])))
	bjr = *(*int32)(unsafe.Add(a, uint32(adt)+uint32(_consts[300])))
	bjs = m.Env.PyDict_SetItem(m, Q, bjq, bjr)
	a = m.M
	if bjs < 0 {
		goto i
	}
	adu = m.G1
	bjt = *(*int32)(unsafe.Add(a, uint32(adu)+uint32(_consts[391])))
	bju = *(*int32)(unsafe.Add(a, uint32(adu)+uint32(_consts[392])))
	bjv = m.Env.PyDict_SetItem(m, Q, bjt, bju)
	a = m.M
	if bjv < 0 {
		goto i
	}
	adv = m.G1
	bjw = *(*int32)(unsafe.Add(a, uint32(adv)+uint32(_consts[393])))
	bjx = *(*int32)(unsafe.Add(a, uint32(adv)+uint32(_consts[394])))
	bjy = m.Env.PyDict_SetItem(m, Q, bjw, bjx)
	a = m.M
	if bjy < 0 {
		goto i
	}
	adw = m.G1
	bjz = *(*int32)(unsafe.Add(a, uint32(adw)+uint32(_consts[395])))
	bjA = *(*int32)(unsafe.Add(a, uint32(adw)+uint32(_consts[396])))
	bjB = m.Env.PyDict_SetItem(m, Q, bjz, bjA)
	a = m.M
	if bjB < 0 {
		goto i
	}
	adx = m.G1
	bjC = *(*int32)(unsafe.Add(a, uint32(adx)+uint32(_consts[302])))
	bjD = *(*int32)(unsafe.Add(a, uint32(adx)+uint32(_consts[303])))
	bjE = m.Env.PyDict_SetItem(m, Q, bjC, bjD)
	a = m.M
	if bjE < 0 {
		goto i
	}
	ady = m.G1
	bjF = *(*int32)(unsafe.Add(a, uint32(ady)+uint32(_consts[397])))
	bjG = *(*int32)(unsafe.Add(a, uint32(ady)+uint32(_consts[285])))
	bjH = m.Env.PyDict_SetItem(m, Q, bjF, bjG)
	a = m.M
	if bjH < 0 {
		goto i
	}
	adz = m.G1
	bjI = *(*int32)(unsafe.Add(a, uint32(adz)+uint32(_consts[398])))
	bjJ = *(*int32)(unsafe.Add(a, uint32(adz)+uint32(_consts[399])))
	bjK = m.Env.PyDict_SetItem(m, Q, bjI, bjJ)
	a = m.M
	if bjK < 0 {
		goto i
	}
	adA = m.G1
	bjL = *(*int32)(unsafe.Add(a, uint32(adA)+uint32(_consts[400])))
	bjM = *(*int32)(unsafe.Add(a, uint32(adA)+uint32(_consts[401])))
	bjN = m.Env.PyDict_SetItem(m, Q, bjL, bjM)
	a = m.M
	if bjN < 0 {
		goto i
	}
	adB = m.G1
	bjO = *(*int32)(unsafe.Add(a, uint32(adB)+uint32(_consts[407])))
	bjP = *(*int32)(unsafe.Add(a, uint32(adB)+uint32(_consts[321])))
	bjQ = m.Env.PyDict_SetItem(m, Q, bjO, bjP)
	a = m.M
	if bjQ < 0 {
		goto i
	}
	adC = m.G1
	bjR = *(*int32)(unsafe.Add(a, uint32(adC)+uint32(_consts[284])))
	bjS = *(*int32)(unsafe.Add(a, uint32(adC)+uint32(_consts[285])))
	bjT = m.Env.PyDict_SetItem(m, Q, bjR, bjS)
	a = m.M
	if bjT < 0 {
		goto i
	}
	adD = m.G1
	bjU = *(*int32)(unsafe.Add(a, uint32(adD)+uint32(_consts[292])))
	bjV = *(*int32)(unsafe.Add(a, uint32(adD)+uint32(_consts[272])))
	bjW = m.Env.PyDict_SetItem(m, Q, bjU, bjV)
	a = m.M
	if bjW < 0 {
		goto i
	}
	adE = m.G1
	bjX = *(*int32)(unsafe.Add(a, uint32(adE)+uint32(_consts[304])))
	bjY = *(*int32)(unsafe.Add(a, uint32(adE)+uint32(_consts[272])))
	bjZ = m.Env.PyDict_SetItem(m, Q, bjX, bjY)
	a = m.M
	if bjZ < 0 {
		goto i
	}
	adF = m.G1
	bj0 = *(*int32)(unsafe.Add(a, uint32(adF)+uint32(_consts[319])))
	bj1 = *(*int32)(unsafe.Add(a, uint32(adF)+uint32(_consts[408])))
	bj2 = m.Env.PyDict_SetItem(m, Q, bj0, bj1)
	a = m.M
	if bj2 < 0 {
		goto i
	}
	adG = m.G1
	bj3 = *(*int32)(unsafe.Add(a, uint32(adG)+uint32(_consts[409])))
	bj4 = *(*int32)(unsafe.Add(a, uint32(adG)+uint32(_consts[321])))
	bj5 = m.Env.PyDict_SetItem(m, Q, bj3, bj4)
	a = m.M
	if bj5 < 0 {
		goto i
	}
	adH = m.G1
	bj6 = *(*int32)(unsafe.Add(a, uint32(adH)+uint32(_consts[410])))
	bj7 = *(*int32)(unsafe.Add(a, uint32(adH)+uint32(_consts[411])))
	bj8 = m.Env.PyDict_SetItem(m, Q, bj6, bj7)
	a = m.M
	if bj8 < 0 {
		goto i
	}
	adI = m.G1
	bj9 = *(*int32)(unsafe.Add(a, uint32(adI)+uint32(_consts[279])))
	bka = *(*int32)(unsafe.Add(a, uint32(adI)+uint32(_consts[96])))
	bkb = m.Env.PyDict_SetItem(m, Q, bj9, bka)
	a = m.M
	if bkb < 0 {
		goto i
	}
	adJ = m.G1
	bkc = *(*int32)(unsafe.Add(a, uint32(adJ)+uint32(_consts[412])))
	bkd = *(*int32)(unsafe.Add(a, uint32(adJ)+uint32(_consts[275])))
	bke = m.Env.PyDict_SetItem(m, Q, bkc, bkd)
	a = m.M
	if bke < 0 {
		goto i
	}
	adK = m.G1
	bkf = *(*int32)(unsafe.Add(a, uint32(adK)+uint32(_consts[289])))
	bkg = *(*int32)(unsafe.Add(a, uint32(adK)+uint32(_consts[272])))
	bkh = m.Env.PyDict_SetItem(m, Q, bkf, bkg)
	a = m.M
	if bkh < 0 {
		goto i
	}
	adL = m.G1
	bki = *(*int32)(unsafe.Add(a, uint32(adL)+uint32(_consts[413])))
	bkj = *(*int32)(unsafe.Add(a, uint32(adL)+uint32(_consts[275])))
	bkk = m.Env.PyDict_SetItem(m, Q, bki, bkj)
	a = m.M
	if bkk < 0 {
		goto i
	}
	adM = m.G1
	bkl = *(*int32)(unsafe.Add(a, uint32(adM)+uint32(_consts[305])))
	bkm = *(*int32)(unsafe.Add(a, uint32(adM)+uint32(_consts[275])))
	bkn = m.Env.PyDict_SetItem(m, Q, bkl, bkm)
	a = m.M
	if bkn < 0 {
		goto i
	}
	bko = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	bkp = m.G9
	bkq = m.G1
	adN = *(*int32)(unsafe.Add(a, uint32(bkq)+uint32(_consts[359])))
	if bko != bkp {
		goto td
	}
	bkr = m.Env.PyDict_SetItem(m, aD, adN, Q)
	a = m.M
	adO = bkr
te:
	if adO < 0 {
		goto i
	}
	adP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < adP {
		goto ld
	}
	adQ = adP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = adQ
	if adQ != 0 {
		goto ld
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ld:
	U = m.Env.X_PyDict_NewPresized(m, int32(30))
	a = m.M
	if U != 0 {
		goto tf
	}
	zZ = 1292
	z0 = 0
	z1 = aA
	goto aX
td:
	bks = m.Env.PyObject_SetItem(m, aD, adN, Q)
	a = m.M
	adO = bks
	goto te
tf:
	adR = m.G1
	bkt = *(*int32)(unsafe.Add(a, uint32(adR)+uint32(_consts[320])))
	bku = *(*int32)(unsafe.Add(a, uint32(adR)+uint32(_consts[321])))
	bkv = m.Env.PyDict_SetItem(m, U, bkt, bku)
	a = m.M
	if bkv < 0 {
		goto k
	}
	adS = m.G1
	bkw = *(*int32)(unsafe.Add(a, uint32(adS)+uint32(_consts[322])))
	bkx = *(*int32)(unsafe.Add(a, uint32(adS)+uint32(_consts[323])))
	bky = m.Env.PyDict_SetItem(m, U, bkw, bkx)
	a = m.M
	if bky < 0 {
		goto k
	}
	adT = m.G1
	bkz = *(*int32)(unsafe.Add(a, uint32(adT)+uint32(_consts[386])))
	bkA = *(*int32)(unsafe.Add(a, uint32(adT)+uint32(_consts[257])))
	bkB = m.Env.PyDict_SetItem(m, U, bkz, bkA)
	a = m.M
	if bkB < 0 {
		goto k
	}
	adU = m.G1
	bkC = *(*int32)(unsafe.Add(a, uint32(adU)+uint32(_consts[284])))
	bkD = *(*int32)(unsafe.Add(a, uint32(adU)+uint32(_consts[285])))
	bkE = m.Env.PyDict_SetItem(m, U, bkC, bkD)
	a = m.M
	if bkE < 0 {
		goto k
	}
	adV = m.G1
	bkF = *(*int32)(unsafe.Add(a, uint32(adV)+uint32(_consts[398])))
	bkG = *(*int32)(unsafe.Add(a, uint32(adV)+uint32(_consts[419])))
	bkH = m.Env.PyDict_SetItem(m, U, bkF, bkG)
	a = m.M
	if bkH < 0 {
		goto k
	}
	adW = m.G1
	bkI = *(*int32)(unsafe.Add(a, uint32(adW)+uint32(_consts[319])))
	bkJ = *(*int32)(unsafe.Add(a, uint32(adW)+uint32(_consts[325])))
	bkK = m.Env.PyDict_SetItem(m, U, bkI, bkJ)
	a = m.M
	if bkK < 0 {
		goto k
	}
	adX = m.G1
	bkL = *(*int32)(unsafe.Add(a, uint32(adX)+uint32(_consts[387])))
	bkM = *(*int32)(unsafe.Add(a, uint32(adX)+uint32(_consts[324])))
	bkN = m.Env.PyDict_SetItem(m, U, bkL, bkM)
	a = m.M
	if bkN < 0 {
		goto k
	}
	adY = m.G1
	bkO = *(*int32)(unsafe.Add(a, uint32(adY)+uint32(_consts[409])))
	bkP = *(*int32)(unsafe.Add(a, uint32(adY)+uint32(_consts[324])))
	bkQ = m.Env.PyDict_SetItem(m, U, bkO, bkP)
	a = m.M
	if bkQ < 0 {
		goto k
	}
	adZ = m.G1
	bkR = *(*int32)(unsafe.Add(a, uint32(adZ)+uint32(_consts[388])))
	bkS = *(*int32)(unsafe.Add(a, uint32(adZ)+uint32(_consts[321])))
	bkT = m.Env.PyDict_SetItem(m, U, bkR, bkS)
	a = m.M
	if bkT < 0 {
		goto k
	}
	ad0 = m.G1
	bkU = *(*int32)(unsafe.Add(a, uint32(ad0)+uint32(_consts[400])))
	bkV = *(*int32)(unsafe.Add(a, uint32(ad0)+uint32(_consts[420])))
	bkW = m.Env.PyDict_SetItem(m, U, bkU, bkV)
	a = m.M
	if bkW < 0 {
		goto k
	}
	ad1 = m.G1
	bkX = *(*int32)(unsafe.Add(a, uint32(ad1)+uint32(_consts[186])))
	bkY = *(*int32)(unsafe.Add(a, uint32(ad1)+uint32(_consts[224])))
	bkZ = m.Env.PyDict_SetItem(m, U, bkX, bkY)
	a = m.M
	if bkZ < 0 {
		goto k
	}
	ad2 = m.G1
	bk0 = *(*int32)(unsafe.Add(a, uint32(ad2)+uint32(_consts[318])))
	bk1 = *(*int32)(unsafe.Add(a, uint32(ad2)+uint32(_consts[324])))
	bk2 = m.Env.PyDict_SetItem(m, U, bk0, bk1)
	a = m.M
	if bk2 < 0 {
		goto k
	}
	ad3 = m.G1
	bk3 = *(*int32)(unsafe.Add(a, uint32(ad3)+uint32(_consts[405])))
	bk4 = *(*int32)(unsafe.Add(a, uint32(ad3)+uint32(_consts[421])))
	bk5 = m.Env.PyDict_SetItem(m, U, bk3, bk4)
	a = m.M
	if bk5 < 0 {
		goto k
	}
	ad4 = m.G1
	bk6 = *(*int32)(unsafe.Add(a, uint32(ad4)+uint32(_consts[389])))
	bk7 = *(*int32)(unsafe.Add(a, uint32(ad4)+uint32(_consts[324])))
	bk8 = m.Env.PyDict_SetItem(m, U, bk6, bk7)
	a = m.M
	if bk8 < 0 {
		goto k
	}
	ad5 = m.G1
	bk9 = *(*int32)(unsafe.Add(a, uint32(ad5)+uint32(_consts[293])))
	bla = *(*int32)(unsafe.Add(a, uint32(ad5)+uint32(_consts[274])))
	blb = m.Env.PyDict_SetItem(m, U, bk9, bla)
	a = m.M
	if blb < 0 {
		goto k
	}
	ad6 = m.G1
	blc = *(*int32)(unsafe.Add(a, uint32(ad6)+uint32(_consts[294])))
	bld = *(*int32)(unsafe.Add(a, uint32(ad6)+uint32(_consts[274])))
	ble = m.Env.PyDict_SetItem(m, U, blc, bld)
	a = m.M
	if ble < 0 {
		goto k
	}
	ad7 = m.G1
	blf = *(*int32)(unsafe.Add(a, uint32(ad7)+uint32(_consts[295])))
	blg = *(*int32)(unsafe.Add(a, uint32(ad7)+uint32(_consts[275])))
	blh = m.Env.PyDict_SetItem(m, U, blf, blg)
	a = m.M
	if blh < 0 {
		goto k
	}
	ad8 = m.G1
	bli = *(*int32)(unsafe.Add(a, uint32(ad8)+uint32(_consts[296])))
	blj = *(*int32)(unsafe.Add(a, uint32(ad8)+uint32(_consts[275])))
	blk = m.Env.PyDict_SetItem(m, U, bli, blj)
	a = m.M
	if blk < 0 {
		goto k
	}
	ad9 = m.G1
	bll = *(*int32)(unsafe.Add(a, uint32(ad9)+uint32(_consts[297])))
	blm = *(*int32)(unsafe.Add(a, uint32(ad9)+uint32(_consts[275])))
	bln = m.Env.PyDict_SetItem(m, U, bll, blm)
	a = m.M
	if bln < 0 {
		goto k
	}
	aea = m.G1
	blo = *(*int32)(unsafe.Add(a, uint32(aea)+uint32(_consts[298])))
	blp = *(*int32)(unsafe.Add(a, uint32(aea)+uint32(_consts[275])))
	blq = m.Env.PyDict_SetItem(m, U, blo, blp)
	a = m.M
	if blq < 0 {
		goto k
	}
	aeb = m.G1
	blr = *(*int32)(unsafe.Add(a, uint32(aeb)+uint32(_consts[390])))
	bls = *(*int32)(unsafe.Add(a, uint32(aeb)+uint32(_consts[275])))
	blt = m.Env.PyDict_SetItem(m, U, blr, bls)
	a = m.M
	if blt < 0 {
		goto k
	}
	aec = m.G1
	blu = *(*int32)(unsafe.Add(a, uint32(aec)+uint32(_consts[290])))
	blv = *(*int32)(unsafe.Add(a, uint32(aec)+uint32(_consts[291])))
	blw = m.Env.PyDict_SetItem(m, U, blu, blv)
	a = m.M
	if blw < 0 {
		goto k
	}
	aed = m.G1
	blx = *(*int32)(unsafe.Add(a, uint32(aed)+uint32(_consts[299])))
	bly = *(*int32)(unsafe.Add(a, uint32(aed)+uint32(_consts[300])))
	blz = m.Env.PyDict_SetItem(m, U, blx, bly)
	a = m.M
	if blz < 0 {
		goto k
	}
	aee = m.G1
	blA = *(*int32)(unsafe.Add(a, uint32(aee)+uint32(_consts[391])))
	blB = *(*int32)(unsafe.Add(a, uint32(aee)+uint32(_consts[392])))
	blC = m.Env.PyDict_SetItem(m, U, blA, blB)
	a = m.M
	if blC < 0 {
		goto k
	}
	aef = m.G1
	blD = *(*int32)(unsafe.Add(a, uint32(aef)+uint32(_consts[393])))
	blE = *(*int32)(unsafe.Add(a, uint32(aef)+uint32(_consts[394])))
	blF = m.Env.PyDict_SetItem(m, U, blD, blE)
	a = m.M
	if blF < 0 {
		goto k
	}
	aeg = m.G1
	blG = *(*int32)(unsafe.Add(a, uint32(aeg)+uint32(_consts[395])))
	blH = *(*int32)(unsafe.Add(a, uint32(aeg)+uint32(_consts[427])))
	blI = m.Env.PyDict_SetItem(m, U, blG, blH)
	a = m.M
	if blI < 0 {
		goto k
	}
	aeh = m.G1
	blJ = *(*int32)(unsafe.Add(a, uint32(aeh)+uint32(_consts[302])))
	blK = *(*int32)(unsafe.Add(a, uint32(aeh)+uint32(_consts[303])))
	blL = m.Env.PyDict_SetItem(m, U, blJ, blK)
	a = m.M
	if blL < 0 {
		goto k
	}
	aei = m.G1
	blM = *(*int32)(unsafe.Add(a, uint32(aei)+uint32(_consts[397])))
	blN = *(*int32)(unsafe.Add(a, uint32(aei)+uint32(_consts[285])))
	blO = m.Env.PyDict_SetItem(m, U, blM, blN)
	a = m.M
	if blO < 0 {
		goto k
	}
	aej = m.G1
	blP = *(*int32)(unsafe.Add(a, uint32(aej)+uint32(_consts[306])))
	blQ = *(*int32)(unsafe.Add(a, uint32(aej)+uint32(_consts[307])))
	blR = m.Env.PyDict_SetItem(m, U, blP, blQ)
	a = m.M
	if blR < 0 {
		goto k
	}
	aek = m.G1
	blS = *(*int32)(unsafe.Add(a, uint32(aek)+uint32(_consts[192])))
	blT = *(*int32)(unsafe.Add(a, uint32(aek)+uint32(_consts[193])))
	blU = m.Env.PyDict_SetItem(m, U, blS, blT)
	a = m.M
	if blU < 0 {
		goto k
	}
	uX = m.G1
	Fw = 0
	blV = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[428])))
	blW = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[189])))
	blX = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[1])))
	blY = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[429])))
	bf = Fn6209(m, uX+797680, Fw, blV, Fw, blW, blX, blY)
	a = m.M
	if bf == Fw {
		goto k
	}
	blZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bf)
	a = m.M
	bl0 = m.G1
	bl1 = *(*int32)(unsafe.Add(a, uint32(bl0)+uint32(_consts[424])))
	ael = m.Env.PyObject_CallObject(m, bl1, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf)+56)) = ael
	if ael == 0 {
		zY = 1292
		goto aY
	}
	bl2 = m.G1
	bl3 = *(*int32)(unsafe.Add(a, uint32(bl2)+uint32(_consts[93])))
	uY = Fn6204(m, bl3)
	a = m.M
	if uY == 0 {
		zY = 1297
		goto aY
	}
	bl4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bl4
	aem = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aem
	aen = Fn6211(m, uY, b+52, -2147483647, aem)
	a = m.M
	aeo = *(*int32)(unsafe.Add(a, uint32(uY)))
	if 1073741823 < aeo {
		goto le
	}
	aep = aeo + -1
	*(*int32)(unsafe.Add(a, uint32(uY))) = aep
	if aep != 0 {
		goto le
	}
	m.Env.X_Py_Dealloc(m, uY)
	a = m.M
le:
	if aen == 0 {
		C2 = 1297
		goto bz
	}
	bl5 = *(*int32)(unsafe.Add(a, uint32(bf)+56))
	*(*int32)(unsafe.Add(a, uint32(bl5)+8)) = aen
	bl6 = m.G1
	bl7 = *(*int32)(unsafe.Add(a, uint32(bl6)+uint32(_consts[93])))
	qG = Fn6204(m, bl7)
	a = m.M
	if qG == 0 {
		zY = 1316
		goto aY
	}
	bl8 = m.G1
	bl9 = *(*int32)(unsafe.Add(a, uint32(bl8)+uint32(_consts[163])))
	uZ = Fn6204(m, bl9)
	a = m.M
	if uZ == 0 {
		aeq = 0
		aOq = 1316
		aOr = aeq
		aOs = aeq
		aOt = qG
		goto gE
	}
	aer = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aer
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = uZ
	aes = Fn6211(m, qG, b+52, -2147483647, aer)
	a = m.M
	aet = *(*int32)(unsafe.Add(a, uint32(uZ)))
	if 1073741823 < aet {
		goto lf
	}
	aeu = aet + -1
	*(*int32)(unsafe.Add(a, uint32(uZ))) = aeu
	if aeu != 0 {
		goto lf
	}
	m.Env.X_Py_Dealloc(m, uZ)
	a = m.M
lf:
	aev = *(*int32)(unsafe.Add(a, uint32(qG)))
	if 1073741823 < aev {
		goto lg
	}
	aew = aev + -1
	*(*int32)(unsafe.Add(a, uint32(qG))) = aew
	if aew != 0 {
		goto lg
	}
	m.Env.X_Py_Dealloc(m, qG)
	a = m.M
lg:
	if aes == 0 {
		C2 = 1316
		goto bz
	}
	bma = *(*int32)(unsafe.Add(a, uint32(bf)+56))
	*(*int32)(unsafe.Add(a, uint32(bma)+12)) = aes
	bmb = m.G1
	bmc = *(*int32)(unsafe.Add(a, uint32(bmb)+uint32(_consts[93])))
	qH = Fn6204(m, bmc)
	a = m.M
	if qH == 0 {
		zY = 1321
		goto aY
	}
	bmd = m.G1
	bme = *(*int32)(unsafe.Add(a, uint32(bmd)+uint32(_consts[138])))
	u0 = Fn6204(m, bme)
	a = m.M
	if u0 == 0 {
		aOn = 1321
		aOo = qH
		goto gF
	}
	aex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aex
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u0
	aey = Fn6211(m, qH, b+52, -2147483647, aex)
	a = m.M
	aez = *(*int32)(unsafe.Add(a, uint32(u0)))
	if 1073741823 < aez {
		goto lh
	}
	aeA = aez + -1
	*(*int32)(unsafe.Add(a, uint32(u0))) = aeA
	if aeA != 0 {
		goto lh
	}
	m.Env.X_Py_Dealloc(m, u0)
	a = m.M
lh:
	aeB = *(*int32)(unsafe.Add(a, uint32(qH)))
	if 1073741823 < aeB {
		goto li
	}
	aeC = aeB + -1
	*(*int32)(unsafe.Add(a, uint32(qH))) = aeC
	if aeC != 0 {
		goto li
	}
	m.Env.X_Py_Dealloc(m, qH)
	a = m.M
li:
	if aey == 0 {
		C2 = 1321
		goto bz
	}
	bmf = *(*int32)(unsafe.Add(a, uint32(bf)+56))
	*(*int32)(unsafe.Add(a, uint32(bmf)+16)) = aey
	bmg = m.G1
	bmh = *(*int32)(unsafe.Add(a, uint32(bmg)+uint32(_consts[93])))
	u1 = Fn6204(m, bmh)
	a = m.M
	if u1 == 0 {
		zY = 1322
		goto aY
	}
	bmi = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bmi
	aeD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aeD
	aeE = Fn6211(m, u1, b+52, -2147483647, aeD)
	a = m.M
	aeF = *(*int32)(unsafe.Add(a, uint32(u1)))
	if 1073741823 < aeF {
		goto lj
	}
	aeG = aeF + -1
	*(*int32)(unsafe.Add(a, uint32(u1))) = aeG
	if aeG != 0 {
		goto lj
	}
	m.Env.X_Py_Dealloc(m, u1)
	a = m.M
lj:
	if aeE == 0 {
		C2 = 1322
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bf)+76)) = U
	bmj = *(*int32)(unsafe.Add(a, uint32(bf)+56))
	*(*int32)(unsafe.Add(a, uint32(bmj)+20)) = aeE
	bmk = m.G2
	*(*int32)(unsafe.Add(a, uint32(bf)+72)) = bmk + 3346
	u2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < u2 {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = u2 + 1
	if u2 == 1073741823 {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = u2
	if u2 != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
dK:
	bml = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	bmm = m.G9
	bmn = m.G1
	aeH = *(*int32)(unsafe.Add(a, uint32(bmn)+uint32(_consts[196])))
	if bml != bmm {
		goto tg
	}
	bmo = m.Env.PyDict_SetItem(m, aD, aeH, bf)
	a = m.M
	aeI = bmo
th:
	if 0 <= aeI {
		goto ti
	}
	Bo = 0
	n9 = 1292
	oa = bf
	ob = Bo
	oc = Bo
	od = Bo
	oe = Bo
	of = aA
	goto ar
tg:
	bmp = m.Env.PyObject_SetItem(m, aD, aeH, bf)
	a = m.M
	aeI = bmp
	goto th
ti:
	aeJ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < aeJ {
		goto lk
	}
	aeK = aeJ + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = aeK
	if aeK != 0 {
		goto lk
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
lk:
	ib = m.Env.PyDict_New(m)
	a = m.M
	if ib == 0 {
		zZ = 1362
		z0 = 0
		z1 = aA
		goto aX
	}
	aeL = m.G1
	bmq = *(*int32)(unsafe.Add(a, uint32(aeL)+uint32(_consts[192])))
	bmr = *(*int32)(unsafe.Add(a, uint32(aeL)+uint32(_consts[308])))
	bms = m.Env.PyDict_SetItem(m, ib, bmq, bmr)
	a = m.M
	if bms < 0 {
		goto gG
	}
	u3 = m.G1
	Fx = 0
	bmt = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[430])))
	bmu = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[189])))
	bmv = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[1])))
	bmw = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[431])))
	eY = Fn6209(m, u3+797696, Fx, bmt, Fx, bmu, bmv, bmw)
	a = m.M
	if eY == Fx {
		goto gG
	}
	bmx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eY)+76)) = ib
	u4 = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < u4 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(ib))) = u4 + 1
	if u4 == 1073741823 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(ib))) = u4
	if u4 != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
dL:
	bmy = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	bmz = m.G9
	bmA = m.G1
	aeM = *(*int32)(unsafe.Add(a, uint32(bmA)+uint32(_consts[432])))
	if bmy != bmz {
		goto tj
	}
	bmB = m.Env.PyDict_SetItem(m, aD, aeM, eY)
	a = m.M
	aeN = bmB
tk:
	if 0 <= aeN {
		goto tl
	}
	Fy = 0
	js = 1362
	jt = Fy
	ju = eY
	jv = Fy
	jw = Fy
	jx = aA
	goto al
tj:
	bmC = m.Env.PyObject_SetItem(m, aD, aeM, eY)
	a = m.M
	aeN = bmC
	goto tk
tl:
	aeO = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < aeO {
		goto ll
	}
	aeP = aeO + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = aeP
	if aeP != 0 {
		goto ll
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
ll:
	eZ = m.Env.PyDict_New(m)
	a = m.M
	if eZ == 0 {
		zZ = 1389
		z0 = 0
		z1 = aA
		goto aX
	}
	aeQ = m.G1
	bmD = *(*int32)(unsafe.Add(a, uint32(aeQ)+uint32(_consts[328])))
	bmE = *(*int32)(unsafe.Add(a, uint32(aeQ)+uint32(_consts[182])))
	bmF = m.Env.PyDict_SetItem(m, eZ, bmD, bmE)
	a = m.M
	if bmF < 0 {
		goto cs
	}
	aeR = m.G1
	bmG = *(*int32)(unsafe.Add(a, uint32(aeR)+uint32(_consts[192])))
	bmH = *(*int32)(unsafe.Add(a, uint32(aeR)+uint32(_consts[329])))
	bmI = m.Env.PyDict_SetItem(m, eZ, bmG, bmH)
	a = m.M
	if bmI < 0 {
		goto cs
	}
	u5 = m.G1
	Fz = 0
	bmJ = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[433])))
	bmK = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[189])))
	bmL = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[1])))
	bmM = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[434])))
	dK = Fn6209(m, u5+797712, Fz, bmJ, Fz, bmK, bmL, bmM)
	a = m.M
	if dK == Fz {
		goto cs
	}
	bmN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dK)
	a = m.M
	bmO = m.Env.PyList_Append(m, aA, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dK)+76)) = eZ
	u6 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < u6 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = u6 + 1
	if u6 == 1073741823 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = u6
	if u6 != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
dM:
	bmP = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	bmQ = m.G9
	bmR = m.G1
	aeS = *(*int32)(unsafe.Add(a, uint32(bmR)+uint32(_consts[332])))
	if bmP != bmQ {
		goto tm
	}
	bmS = m.Env.PyDict_SetItem(m, aD, aeS, dK)
	a = m.M
	aeT = bmS
tn:
	if 0 <= aeT {
		goto to
	}
	Bp = 0
	n9 = 1389
	oa = dK
	ob = Bp
	oc = Bp
	od = Bp
	oe = Bp
	of = aA
	goto ar
tm:
	bmT = m.Env.PyObject_SetItem(m, aD, aeS, dK)
	a = m.M
	aeT = bmT
	goto tn
to:
	aeU = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < aeU {
		goto lm
	}
	aeV = aeU + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = aeV
	if aeV != 0 {
		goto lm
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
lm:
	cR = m.Env.PyDict_New(m)
	a = m.M
	if cR == 0 {
		zZ = 1399
		z0 = 0
		z1 = aA
		goto aX
	}
	aeW = m.G1
	bmU = *(*int32)(unsafe.Add(a, uint32(aeW)+uint32(_consts[328])))
	bmV = *(*int32)(unsafe.Add(a, uint32(aeW)+uint32(_consts[182])))
	bmW = m.Env.PyDict_SetItem(m, cR, bmU, bmV)
	a = m.M
	if bmW < 0 {
		goto aZ
	}
	aeX = m.G1
	bmX = *(*int32)(unsafe.Add(a, uint32(aeX)+uint32(_consts[435])))
	bmY = *(*int32)(unsafe.Add(a, uint32(aeX)+uint32(_consts[181])))
	bmZ = m.Env.PyDict_SetItem(m, cR, bmX, bmY)
	a = m.M
	if bmZ < 0 {
		goto aZ
	}
	aeY = m.G1
	bm0 = *(*int32)(unsafe.Add(a, uint32(aeY)+uint32(_consts[436])))
	bm1 = *(*int32)(unsafe.Add(a, uint32(aeY)+uint32(_consts[437])))
	bm2 = m.Env.PyDict_SetItem(m, cR, bm0, bm1)
	a = m.M
	if bm2 < 0 {
		goto aZ
	}
	aeZ = m.G1
	bm3 = *(*int32)(unsafe.Add(a, uint32(aeZ)+uint32(_consts[192])))
	bm4 = *(*int32)(unsafe.Add(a, uint32(aeZ)+uint32(_consts[193])))
	bm5 = m.Env.PyDict_SetItem(m, cR, bm3, bm4)
	a = m.M
	if bm5 < 0 {
		goto aZ
	}
	u7 = m.G1
	bm6 = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[438])))
	ae0 = 0
	bm7 = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[189])))
	bm8 = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[1])))
	bm9 = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[439])))
	e0 = Fn6209(m, u7+797728, 8, bm6, ae0, bm7, bm8, bm9)
	a = m.M
	if e0 == ae0 {
		goto aZ
	}
	bna = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e0)+76)) = cR
	u8 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < u8 {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = u8 + 1
	if u8 == 1073741823 {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = u8
	if u8 != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
dN:
	bnb = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	bnc = m.G9
	bnd = m.G1
	ae1 = *(*int32)(unsafe.Add(a, uint32(bnd)+uint32(_consts[440])))
	if bnb != bnc {
		goto tp
	}
	bne = m.Env.PyDict_SetItem(m, aD, ae1, e0)
	a = m.M
	ae2 = bne
tq:
	if 0 <= ae2 {
		goto tr
	}
	FA = 0
	js = 1399
	jt = FA
	ju = e0
	jv = FA
	jw = FA
	jx = aA
	goto al
tp:
	bnf = m.Env.PyObject_SetItem(m, aD, ae1, e0)
	a = m.M
	ae2 = bnf
	goto tq
tr:
	ae3 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < ae3 {
		goto ln
	}
	ae4 = ae3 + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = ae4
	if ae4 != 0 {
		goto ln
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
ln:
	bng = m.G1
	bnh = *(*int32)(unsafe.Add(a, uint32(bng)+uint32(_consts[426])))
	ic = Fn6210(m, ia, bnh, cQ, aD)
	a = m.M
	if ic == 0 {
		aOu = 0
		aOv = aA
		goto gD
	}
	bni = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ic)
	a = m.M
	Fn6213(m, aA, ic)
	a = m.M
	ae5 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ae5 {
		goto lo
	}
	ae6 = ae5 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ae6
	if ae6 != 0 {
		goto lo
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
lo:
	ae7 = m.G1
	bnj = *(*int32)(unsafe.Add(a, uint32(ae7)+uint32(_consts[1])))
	bnk = *(*int32)(unsafe.Add(a, uint32(ae7)+uint32(_consts[426])))
	bnl = m.Env.PyDict_SetItem(m, bnj, bnk, ic)
	a = m.M
	if !(0 <= bnl) {
		Bq = 0
		js = 1256
		jt = Bq
		ju = ic
		jv = Bq
		jw = Bq
		jx = Bq
		goto al
	}
	ae8 = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < ae8 {
		goto lp
	}
	ae9 = ae8 + -1
	*(*int32)(unsafe.Add(a, uint32(ic))) = ae9
	if ae9 != 0 {
		goto lp
	}
	m.Env.X_Py_Dealloc(m, ic)
	a = m.M
lp:
	afa = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < afa {
		goto lq
	}
	afb = afa + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = afb
	if afb != 0 {
		goto lq
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
lq:
	afc = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < afc {
		goto lr
	}
	afd = afc + -1
	*(*int32)(unsafe.Add(a, uint32(ia))) = afd
	if afd != 0 {
		goto lr
	}
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
lr:
	afe = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < afe {
		goto ls
	}
	aff = afe + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aff
	if aff != 0 {
		goto ls
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
ls:
	afg = 0
	FB = m.G1
	bnm = *(*int32)(unsafe.Add(a, uint32(FB)+uint32(_consts[4])))
	afh = *(*int32)(unsafe.Add(a, uint32(FB)+uint32(_consts[441])))
	bnn = *(*int32)(unsafe.Add(a, uint32(FB)+uint32(_consts[189])))
	C = Fn6208(m, afg, bnm, afh, afh, bnn, afg)
	a = m.M
	if C == 0 {
		om = 1427
		on = E
		oo = 0
		goto aB
	}
	aG = m.Env.X_PyDict_NewPresized(m, int32(14))
	a = m.M
	if aG == 0 {
		goto gI
	}
	afi = m.G1
	bno = *(*int32)(unsafe.Add(a, uint32(afi)+uint32(_consts[343])))
	bnp = *(*int32)(unsafe.Add(a, uint32(afi)+uint32(_consts[242])))
	bnq = m.Env.PyDict_SetItem(m, aG, bno, bnp)
	a = m.M
	if bnq < 0 {
		goto K
	}
	afj = m.G1
	bnr = *(*int32)(unsafe.Add(a, uint32(afj)+uint32(_consts[442])))
	bns = *(*int32)(unsafe.Add(a, uint32(afj)+uint32(_consts[321])))
	bnt = m.Env.PyDict_SetItem(m, aG, bnr, bns)
	a = m.M
	if bnt < 0 {
		goto K
	}
	afk = m.G1
	bnu = *(*int32)(unsafe.Add(a, uint32(afk)+uint32(_consts[398])))
	bnv = *(*int32)(unsafe.Add(a, uint32(afk)+uint32(_consts[399])))
	bnw = m.Env.PyDict_SetItem(m, aG, bnu, bnv)
	a = m.M
	if bnw < 0 {
		goto K
	}
	afl = m.G1
	bnx = *(*int32)(unsafe.Add(a, uint32(afl)+uint32(_consts[319])))
	bny = *(*int32)(unsafe.Add(a, uint32(afl)+uint32(_consts[408])))
	bnz = m.Env.PyDict_SetItem(m, aG, bnx, bny)
	a = m.M
	if bnz < 0 {
		goto K
	}
	afm = m.G1
	bnA = *(*int32)(unsafe.Add(a, uint32(afm)+uint32(_consts[443])))
	bnB = *(*int32)(unsafe.Add(a, uint32(afm)+uint32(_consts[291])))
	bnC = m.Env.PyDict_SetItem(m, aG, bnA, bnB)
	a = m.M
	if bnC < 0 {
		goto K
	}
	afn = m.G1
	bnD = *(*int32)(unsafe.Add(a, uint32(afn)+uint32(_consts[400])))
	bnE = *(*int32)(unsafe.Add(a, uint32(afn)+uint32(_consts[401])))
	bnF = m.Env.PyDict_SetItem(m, aG, bnD, bnE)
	a = m.M
	if bnF < 0 {
		goto K
	}
	afo = m.G1
	bnG = *(*int32)(unsafe.Add(a, uint32(afo)+uint32(_consts[391])))
	bnH = *(*int32)(unsafe.Add(a, uint32(afo)+uint32(_consts[444])))
	bnI = m.Env.PyDict_SetItem(m, aG, bnG, bnH)
	a = m.M
	if bnI < 0 {
		goto K
	}
	afp = m.G1
	bnJ = *(*int32)(unsafe.Add(a, uint32(afp)+uint32(_consts[186])))
	bnK = *(*int32)(unsafe.Add(a, uint32(afp)+uint32(_consts[224])))
	bnL = m.Env.PyDict_SetItem(m, aG, bnJ, bnK)
	a = m.M
	if bnL < 0 {
		goto K
	}
	afq = m.G1
	bnM = *(*int32)(unsafe.Add(a, uint32(afq)+uint32(_consts[390])))
	bnN = *(*int32)(unsafe.Add(a, uint32(afq)+uint32(_consts[275])))
	bnO = m.Env.PyDict_SetItem(m, aG, bnM, bnN)
	a = m.M
	if bnO < 0 {
		goto K
	}
	afr = m.G1
	bnP = *(*int32)(unsafe.Add(a, uint32(afr)+uint32(_consts[395])))
	bnQ = *(*int32)(unsafe.Add(a, uint32(afr)+uint32(_consts[445])))
	bnR = m.Env.PyDict_SetItem(m, aG, bnP, bnQ)
	a = m.M
	if bnR < 0 {
		goto K
	}
	afs = m.G1
	bnS = *(*int32)(unsafe.Add(a, uint32(afs)+uint32(_consts[302])))
	bnT = *(*int32)(unsafe.Add(a, uint32(afs)+uint32(_consts[303])))
	bnU = m.Env.PyDict_SetItem(m, aG, bnS, bnT)
	a = m.M
	if bnU < 0 {
		goto K
	}
	aft = m.G1
	bnV = *(*int32)(unsafe.Add(a, uint32(aft)+uint32(_consts[299])))
	bnW = *(*int32)(unsafe.Add(a, uint32(aft)+uint32(_consts[300])))
	bnX = m.Env.PyDict_SetItem(m, aG, bnV, bnW)
	a = m.M
	if bnX < 0 {
		goto K
	}
	afu = m.G1
	bnY = *(*int32)(unsafe.Add(a, uint32(afu)+uint32(_consts[397])))
	bnZ = *(*int32)(unsafe.Add(a, uint32(afu)+uint32(_consts[285])))
	bn0 = m.Env.PyDict_SetItem(m, aG, bnY, bnZ)
	a = m.M
	if bn0 < 0 {
		goto K
	}
	afv = m.G1
	bn1 = *(*int32)(unsafe.Add(a, uint32(afv)+uint32(_consts[306])))
	bn2 = *(*int32)(unsafe.Add(a, uint32(afv)+uint32(_consts[90])))
	bn3 = m.Env.PyDict_SetItem(m, aG, bn1, bn2)
	a = m.M
	if bn3 < 0 {
		goto K
	}
	bn4 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bn5 = m.G9
	bn6 = m.G1
	afw = *(*int32)(unsafe.Add(a, uint32(bn6)+uint32(_consts[359])))
	if bn4 != bn5 {
		goto ts
	}
	bn7 = m.Env.PyDict_SetItem(m, C, afw, aG)
	a = m.M
	afx = bn7
tt:
	if afx < 0 {
		goto K
	}
	afy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < afy {
		goto lt
	}
	afz = afy + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = afz
	if afz != 0 {
		goto lt
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
lt:
	bn9 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	boa = m.G9
	afA = m.G1
	afB = *(*int32)(unsafe.Add(a, uint32(afA)+uint32(_consts[446])))
	afC = *(*int32)(unsafe.Add(a, uint32(afA)+uint32(_consts[442])))
	if bn9 != boa {
		goto tu
	}
	bob = m.Env.PyDict_SetItem(m, C, afC, afB)
	a = m.M
	afD = bob
tv:
	FC = 0
	if FC <= afD {
		goto tw
	}
	bT = 1429
	bU = E
	bV = C
	bW = FC
	goto L
ts:
	bn8 = m.Env.PyObject_SetItem(m, C, afw, aG)
	a = m.M
	afx = bn8
	goto tt
tu:
	boc = m.Env.PyObject_SetItem(m, C, afC, afB)
	a = m.M
	afD = boc
	goto tv
tw:
	Br = 1430
	bod = m.G1
	boe = *(*int32)(unsafe.Add(a, uint32(bod)+uint32(_consts[61])))
	qI = Fn6204(m, boe)
	a = m.M
	if qI == 0 {
		Jb = Br
		Jc = FC
		goto ct
	}
	bof = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bof
	FD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = FD
	bog = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(bog)+uint32(_consts[447])))
	if ln == 0 {
		I7 = Br
		I8 = FD
		I9 = qI
		goto cu
	}
	afE = *(*int32)(unsafe.Add(a, uint32(ln)))
	if 1073741823 < afE {
		goto tx
	}
	*(*int32)(unsafe.Add(a, uint32(ln))) = afE + 1
tx:
	lo = m.Env.PyObject_Vectorcall(m, qI, b+52, int32(-2147483648), ln)
	a = m.M
	afF = *(*int32)(unsafe.Add(a, uint32(ln)))
	if 1073741823 < afF {
		goto lu
	}
	afG = afF + -1
	*(*int32)(unsafe.Add(a, uint32(ln))) = afG
	if afG != 0 {
		goto lu
	}
	m.Env.X_Py_Dealloc(m, ln)
	a = m.M
lu:
	afH = *(*int32)(unsafe.Add(a, uint32(qI)))
	if 1073741823 < afH {
		goto lv
	}
	afI = afH + -1
	*(*int32)(unsafe.Add(a, uint32(qI))) = afI
	if afI != 0 {
		goto lv
	}
	m.Env.X_Py_Dealloc(m, qI)
	a = m.M
lv:
	if lo == 0 {
		aN2 = Br
		aN3 = FD
		goto gL
	}
	boh = *(*int32)(unsafe.Add(a, uint32(C)+4))
	boi = m.G9
	boj = m.G1
	afJ = *(*int32)(unsafe.Add(a, uint32(boj)+uint32(_consts[398])))
	if boh != boi {
		goto ty
	}
	bok = m.Env.PyDict_SetItem(m, C, afJ, lo)
	a = m.M
	afK = bok
tz:
	if 0 <= afK {
		goto tA
	}
	lp = 0
	e = lp
	d = b
	o = Br
	p = E
	f = lp
	g = lp
	h = lp
	i = lp
	j = lp
	k = C
	l = lo
	n = lp
	goto a
ty:
	bol = m.Env.PyObject_SetItem(m, C, afJ, lo)
	a = m.M
	afK = bol
	goto tz
tA:
	afL = *(*int32)(unsafe.Add(a, uint32(lo)))
	if 1073741823 < afL {
		goto lw
	}
	afM = afL + -1
	*(*int32)(unsafe.Add(a, uint32(lo))) = afM
	if afM != 0 {
		goto lw
	}
	m.Env.X_Py_Dealloc(m, lo)
	a = m.M
lw:
	FE = 1431
	bom = m.G1
	bon = *(*int32)(unsafe.Add(a, uint32(bom)+uint32(_consts[61])))
	qJ = Fn6204(m, bon)
	a = m.M
	if qJ == 0 {
		CO = FE
		goto bB
	}
	boo = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = boo
	afN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = afN
	bop = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(bop)+uint32(_consts[447])))
	if lq != 0 {
		goto tB
	}
	afT = qJ
tC:
	FF = 0
	aN4 = FF
	aN5 = FE
	aN6 = FF
	aN7 = afT
	aN8 = afN
	aN9 = FF
	goto gK
tD:
	boq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bor = m.G9
	bos = m.G1
	afU = *(*int32)(unsafe.Add(a, uint32(bos)+uint32(_consts[319])))
	if boq != bor {
		goto tE
	}
	bot = m.Env.PyDict_SetItem(m, C, afU, lr)
	a = m.M
	afV = bot
tF:
	if 0 <= afV {
		goto tG
	}
	ls = 0
	e = ls
	d = b
	o = FE
	p = E
	f = ls
	g = ls
	h = ls
	i = ls
	j = ls
	k = C
	l = lr
	n = ls
	goto a
tB:
	afO = *(*int32)(unsafe.Add(a, uint32(lq)))
	if 1073741823 < afO {
		goto tH
	}
	*(*int32)(unsafe.Add(a, uint32(lq))) = afO + 1
tH:
	lr = m.Env.PyObject_Vectorcall(m, qJ, b+52, int32(-2147483648), lq)
	a = m.M
	afP = *(*int32)(unsafe.Add(a, uint32(lq)))
	if 1073741823 < afP {
		goto lx
	}
	afQ = afP + -1
	*(*int32)(unsafe.Add(a, uint32(lq))) = afQ
	if afQ != 0 {
		goto lx
	}
	m.Env.X_Py_Dealloc(m, lq)
	a = m.M
lx:
	afR = *(*int32)(unsafe.Add(a, uint32(qJ)))
	if 1073741823 < afR {
		goto ly
	}
	afS = afR + -1
	*(*int32)(unsafe.Add(a, uint32(qJ))) = afS
	if afS != 0 {
		goto ly
	}
	m.Env.X_Py_Dealloc(m, qJ)
	a = m.M
ly:
	if lr != 0 {
		goto tD
	}
	afT = 0
	goto tC
tE:
	bou = m.Env.PyObject_SetItem(m, C, afU, lr)
	a = m.M
	afV = bou
	goto tF
tG:
	afW = *(*int32)(unsafe.Add(a, uint32(lr)))
	if 1073741823 < afW {
		goto lz
	}
	afX = afW + -1
	*(*int32)(unsafe.Add(a, uint32(lr))) = afX
	if afX != 0 {
		goto lz
	}
	m.Env.X_Py_Dealloc(m, lr)
	a = m.M
lz:
	bov = m.G1
	bow = *(*int32)(unsafe.Add(a, uint32(bov)+uint32(_consts[61])))
	lt = Fn6204(m, bow)
	a = m.M
	if lt == 0 {
		bT = 1432
		bU = E
		bV = C
		bW = 0
		goto L
	}
	FG = 0
	u9 = m.G1
	box = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[448])))
	boy = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[189])))
	boz = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[1])))
	boA = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[449])))
	lu = Fn6209(m, u9+797744, FG, box, FG, boy, boz, boA)
	a = m.M
	if lu == 0 {
		sT = 1433
		sU = C
		sV = lt
		sW = FG
		goto aD
	}
	boB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lu
	afY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = afY
	boC = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(boC)+uint32(_consts[447])))
	if lv != 0 {
		goto tI
	}
	af7 = lu
	af8 = lt
tJ:
	IN = 1432
	IO = 0
	IP = af7
	IQ = C
	IR = af8
	IS = afY
	goto gQ
tK:
	boD = *(*int32)(unsafe.Add(a, uint32(C)+4))
	boE = m.G9
	boF = m.G1
	af9 = *(*int32)(unsafe.Add(a, uint32(boF)+uint32(_consts[443])))
	if boD != boE {
		goto tL
	}
	boG = m.Env.PyDict_SetItem(m, C, af9, lw)
	a = m.M
	aga = boG
tM:
	if 0 <= aga {
		goto tN
	}
	lx = 0
	e = lx
	d = b
	o = 1432
	p = E
	f = lx
	g = lx
	h = lx
	i = lx
	j = lx
	k = C
	l = lw
	n = lx
	goto a
tI:
	afZ = *(*int32)(unsafe.Add(a, uint32(lv)))
	if 1073741823 < afZ {
		goto tO
	}
	*(*int32)(unsafe.Add(a, uint32(lv))) = afZ + 1
tO:
	lw = m.Env.PyObject_Vectorcall(m, lt, b+52, int32(-2147483648), lv)
	a = m.M
	af0 = *(*int32)(unsafe.Add(a, uint32(lu)))
	if 1073741823 < af0 {
		goto lA
	}
	af1 = af0 + -1
	*(*int32)(unsafe.Add(a, uint32(lu))) = af1
	if af1 != 0 {
		goto lA
	}
	m.Env.X_Py_Dealloc(m, lu)
	a = m.M
lA:
	af2 = *(*int32)(unsafe.Add(a, uint32(lv)))
	if 1073741823 < af2 {
		goto lB
	}
	af3 = af2 + -1
	*(*int32)(unsafe.Add(a, uint32(lv))) = af3
	if af3 != 0 {
		goto lB
	}
	m.Env.X_Py_Dealloc(m, lv)
	a = m.M
lB:
	af4 = *(*int32)(unsafe.Add(a, uint32(lt)))
	if 1073741823 < af4 {
		goto lC
	}
	af5 = af4 + -1
	*(*int32)(unsafe.Add(a, uint32(lt))) = af5
	if af5 != 0 {
		goto lC
	}
	m.Env.X_Py_Dealloc(m, lt)
	a = m.M
lC:
	if lw != 0 {
		goto tK
	}
	af6 = 0
	af7 = af6
	af8 = af6
	goto tJ
tL:
	boH = m.Env.PyObject_SetItem(m, C, af9, lw)
	a = m.M
	aga = boH
	goto tM
tN:
	agb = *(*int32)(unsafe.Add(a, uint32(lw)))
	if 1073741823 < agb {
		goto lD
	}
	agc = agb + -1
	*(*int32)(unsafe.Add(a, uint32(lw))) = agc
	if agc != 0 {
		goto lD
	}
	m.Env.X_Py_Dealloc(m, lw)
	a = m.M
lD:
	FH = 1435
	boI = m.G1
	boJ = *(*int32)(unsafe.Add(a, uint32(boI)+uint32(_consts[61])))
	qK = Fn6204(m, boJ)
	a = m.M
	if qK == 0 {
		CO = FH
		goto bB
	}
	boK = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = boK
	agd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = agd
	boL = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(boL)+uint32(_consts[447])))
	if ly != 0 {
		goto tP
	}
	agj = qK
tQ:
	Bs = 0
	n1 = Bs
	n2 = FH
	n3 = agj
	n4 = Bs
	n5 = Bs
	n6 = agd
	n7 = Bs
	n8 = C
	goto as
tR:
	boM = *(*int32)(unsafe.Add(a, uint32(C)+4))
	boN = m.G9
	boO = m.G1
	agk = *(*int32)(unsafe.Add(a, uint32(boO)+uint32(_consts[400])))
	if boM != boN {
		goto tS
	}
	boP = m.Env.PyDict_SetItem(m, C, agk, lz)
	a = m.M
	agl = boP
tT:
	if 0 <= agl {
		goto tU
	}
	lA = 0
	e = lA
	d = b
	o = FH
	p = E
	f = lA
	g = lA
	h = lA
	i = lA
	j = lA
	k = C
	l = lz
	n = lA
	goto a
tP:
	age = *(*int32)(unsafe.Add(a, uint32(ly)))
	if 1073741823 < age {
		goto tV
	}
	*(*int32)(unsafe.Add(a, uint32(ly))) = age + 1
tV:
	lz = m.Env.PyObject_Vectorcall(m, qK, b+52, int32(-2147483648), ly)
	a = m.M
	agf = *(*int32)(unsafe.Add(a, uint32(ly)))
	if 1073741823 < agf {
		goto lE
	}
	agg = agf + -1
	*(*int32)(unsafe.Add(a, uint32(ly))) = agg
	if agg != 0 {
		goto lE
	}
	m.Env.X_Py_Dealloc(m, ly)
	a = m.M
lE:
	agh = *(*int32)(unsafe.Add(a, uint32(qK)))
	if 1073741823 < agh {
		goto lF
	}
	agi = agh + -1
	*(*int32)(unsafe.Add(a, uint32(qK))) = agi
	if agi != 0 {
		goto lF
	}
	m.Env.X_Py_Dealloc(m, qK)
	a = m.M
lF:
	if lz != 0 {
		goto tR
	}
	agj = 0
	goto tQ
tS:
	boQ = m.Env.PyObject_SetItem(m, C, agk, lz)
	a = m.M
	agl = boQ
	goto tT
tU:
	agm = *(*int32)(unsafe.Add(a, uint32(lz)))
	if 1073741823 < agm {
		goto lG
	}
	agn = agm + -1
	*(*int32)(unsafe.Add(a, uint32(lz))) = agn
	if agn != 0 {
		goto lG
	}
	m.Env.X_Py_Dealloc(m, lz)
	a = m.M
lG:
	Bt = 1436
	boR = m.G1
	boS = *(*int32)(unsafe.Add(a, uint32(boR)+uint32(_consts[61])))
	qL = Fn6204(m, boS)
	a = m.M
	if qL == 0 {
		CO = Bt
		goto bB
	}
	boT = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = boT
	FI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = FI
	boU = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(boU)+uint32(_consts[447])))
	if lB == 0 {
		I7 = Bt
		I8 = FI
		I9 = qL
		goto cu
	}
	ago = *(*int32)(unsafe.Add(a, uint32(lB)))
	if 1073741823 < ago {
		goto tW
	}
	*(*int32)(unsafe.Add(a, uint32(lB))) = ago + 1
tW:
	lC = m.Env.PyObject_Vectorcall(m, qL, b+52, int32(-2147483648), lB)
	a = m.M
	agp = *(*int32)(unsafe.Add(a, uint32(lB)))
	if 1073741823 < agp {
		goto lH
	}
	agq = agp + -1
	*(*int32)(unsafe.Add(a, uint32(lB))) = agq
	if agq != 0 {
		goto lH
	}
	m.Env.X_Py_Dealloc(m, lB)
	a = m.M
lH:
	agr = *(*int32)(unsafe.Add(a, uint32(qL)))
	if 1073741823 < agr {
		goto lI
	}
	ags = agr + -1
	*(*int32)(unsafe.Add(a, uint32(qL))) = ags
	if ags != 0 {
		goto lI
	}
	m.Env.X_Py_Dealloc(m, qL)
	a = m.M
lI:
	if lC == 0 {
		aN2 = Bt
		aN3 = FI
		goto gL
	}
	boV = *(*int32)(unsafe.Add(a, uint32(C)+4))
	boW = m.G9
	boX = m.G1
	agt = *(*int32)(unsafe.Add(a, uint32(boX)+uint32(_consts[391])))
	if boV != boW {
		goto tX
	}
	boY = m.Env.PyDict_SetItem(m, C, agt, lC)
	a = m.M
	agu = boY
tY:
	if 0 <= agu {
		goto tZ
	}
	lD = 0
	e = lD
	d = b
	o = Bt
	p = E
	f = lD
	g = lD
	h = lD
	i = lD
	j = lD
	k = C
	l = lC
	n = lD
	goto a
tX:
	boZ = m.Env.PyObject_SetItem(m, C, agt, lC)
	a = m.M
	agu = boZ
	goto tY
tZ:
	agv = *(*int32)(unsafe.Add(a, uint32(lC)))
	if 1073741823 < agv {
		goto lJ
	}
	agw = agv + -1
	*(*int32)(unsafe.Add(a, uint32(lC))) = agw
	if agw != 0 {
		goto lJ
	}
	m.Env.X_Py_Dealloc(m, lC)
	a = m.M
lJ:
	bo0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bo1 = m.G9
	bo2 = m.G1
	agx = *(*int32)(unsafe.Add(a, uint32(bo2)+uint32(_consts[186])))
	if bo0 != bo1 {
		goto t0
	}
	bo3 = m.G5
	bo4 = m.Env.PyDict_SetItem(m, C, agx, bo3)
	a = m.M
	agy = bo4
t1:
	agz = 0
	if agz <= agy {
		goto t2
	}
	bT = 1437
	bU = E
	bV = C
	bW = agz
	goto L
t0:
	bo5 = m.G5
	bo6 = m.Env.PyObject_SetItem(m, C, agx, bo5)
	a = m.M
	agy = bo6
	goto t1
t2:
	bo7 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bo8 = m.G9
	bo9 = m.G1
	agA = *(*int32)(unsafe.Add(a, uint32(bo9)+uint32(_consts[390])))
	if bo7 != bo8 {
		goto t3
	}
	bpa = m.G26
	bpb = m.Env.PyDict_SetItem(m, C, agA, bpa)
	a = m.M
	agB = bpb
t4:
	FJ = 0
	if FJ <= agB {
		goto t5
	}
	bT = 1438
	bU = E
	bV = C
	bW = FJ
	goto L
t3:
	bpc = m.G26
	bpd = m.Env.PyObject_SetItem(m, C, agA, bpc)
	a = m.M
	agB = bpd
	goto t4
t5:
	bpe = m.G1
	bpf = *(*int32)(unsafe.Add(a, uint32(bpe)+uint32(_consts[61])))
	lE = Fn6204(m, bpf)
	a = m.M
	if lE == 0 {
		Jb = 1439
		Jc = FJ
		goto ct
	}
	FK = 0
	va = m.G1
	bpg = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[448])))
	bph = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[189])))
	bpi = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[1])))
	bpj = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[450])))
	lF = Fn6209(m, va+797760, FK, bpg, FK, bph, bpi, bpj)
	a = m.M
	if lF == 0 {
		sT = 1440
		sU = C
		sV = lE
		sW = FK
		goto aD
	}
	bpk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lF
	FL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = FL
	bpl = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(bpl)+uint32(_consts[447])))
	if lG == 0 {
		sN = 1439
		sO = lF
		sP = C
		sQ = lE
		sR = FL
		goto aF
	}
	agC = *(*int32)(unsafe.Add(a, uint32(lG)))
	if 1073741823 < agC {
		goto t6
	}
	*(*int32)(unsafe.Add(a, uint32(lG))) = agC + 1
t6:
	lH = m.Env.PyObject_Vectorcall(m, lE, b+52, int32(-2147483648), lG)
	a = m.M
	agD = *(*int32)(unsafe.Add(a, uint32(lF)))
	if 1073741823 < agD {
		goto lK
	}
	agE = agD + -1
	*(*int32)(unsafe.Add(a, uint32(lF))) = agE
	if agE != 0 {
		goto lK
	}
	m.Env.X_Py_Dealloc(m, lF)
	a = m.M
lK:
	agF = *(*int32)(unsafe.Add(a, uint32(lG)))
	if 1073741823 < agF {
		goto lL
	}
	agG = agF + -1
	*(*int32)(unsafe.Add(a, uint32(lG))) = agG
	if agG != 0 {
		goto lL
	}
	m.Env.X_Py_Dealloc(m, lG)
	a = m.M
lL:
	agH = *(*int32)(unsafe.Add(a, uint32(lE)))
	if 1073741823 < agH {
		goto lM
	}
	agI = agH + -1
	*(*int32)(unsafe.Add(a, uint32(lE))) = agI
	if agI != 0 {
		goto lM
	}
	m.Env.X_Py_Dealloc(m, lE)
	a = m.M
lM:
	if lH == 0 {
		agJ = 0
		sN = 1439
		sO = agJ
		sP = C
		sQ = agJ
		sR = FL
		goto aF
	}
	bpm = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bpn = m.G9
	bpo = m.G1
	agK = *(*int32)(unsafe.Add(a, uint32(bpo)+uint32(_consts[395])))
	if bpm != bpn {
		goto t7
	}
	bpp = m.Env.PyDict_SetItem(m, C, agK, lH)
	a = m.M
	agL = bpp
t8:
	if 0 <= agL {
		goto t9
	}
	lI = 0
	e = lI
	d = b
	o = 1439
	p = E
	f = lI
	g = lI
	h = lI
	i = lI
	j = lI
	k = C
	l = lH
	n = lI
	goto a
t7:
	bpq = m.Env.PyObject_SetItem(m, C, agK, lH)
	a = m.M
	agL = bpq
	goto t8
t9:
	agM = *(*int32)(unsafe.Add(a, uint32(lH)))
	if 1073741823 < agM {
		goto lN
	}
	agN = agM + -1
	*(*int32)(unsafe.Add(a, uint32(lH))) = agN
	if agN != 0 {
		goto lN
	}
	m.Env.X_Py_Dealloc(m, lH)
	a = m.M
lN:
	FM = 1442
	bpr = m.G1
	bps = *(*int32)(unsafe.Add(a, uint32(bpr)+uint32(_consts[61])))
	lJ = Fn6204(m, bps)
	a = m.M
	if lJ == 0 {
		CO = FM
		goto bB
	}
	FN = 0
	vb = m.G1
	bpt = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[448])))
	bpu = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[189])))
	bpv = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[1])))
	bpw = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[451])))
	lK = Fn6209(m, vb+797776, FN, bpt, FN, bpu, bpv, bpw)
	a = m.M
	if lK == 0 {
		Bu = 0
		CQ = Bu
		CR = 1443
		CS = E
		CT = Bu
		CU = lJ
		CV = Bu
		CW = Bu
		CX = C
		CY = FN
		goto bA
	}
	bpx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lK
	agO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = agO
	bpy = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(bpy)+uint32(_consts[447])))
	if lL != 0 {
		goto ua
	}
	agX = lK
	agY = lJ
ub:
	FO = 0
	n1 = FO
	n2 = FM
	n3 = agX
	n4 = FO
	n5 = agY
	n6 = agO
	n7 = FO
	n8 = C
	goto as
uc:
	bpz = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bpA = m.G9
	bpB = m.G1
	agZ = *(*int32)(unsafe.Add(a, uint32(bpB)+uint32(_consts[302])))
	if bpz != bpA {
		goto ud
	}
	bpC = m.Env.PyDict_SetItem(m, C, agZ, lM)
	a = m.M
	ag0 = bpC
ue:
	if 0 <= ag0 {
		goto uf
	}
	lN = 0
	e = lN
	d = b
	o = FM
	p = E
	f = lN
	g = lN
	h = lN
	i = lN
	j = lN
	k = C
	l = lM
	n = lN
	goto a
ua:
	agP = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < agP {
		goto ug
	}
	*(*int32)(unsafe.Add(a, uint32(lL))) = agP + 1
ug:
	lM = m.Env.PyObject_Vectorcall(m, lJ, b+52, int32(-2147483648), lL)
	a = m.M
	agQ = *(*int32)(unsafe.Add(a, uint32(lK)))
	if 1073741823 < agQ {
		goto lO
	}
	agR = agQ + -1
	*(*int32)(unsafe.Add(a, uint32(lK))) = agR
	if agR != 0 {
		goto lO
	}
	m.Env.X_Py_Dealloc(m, lK)
	a = m.M
lO:
	agS = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < agS {
		goto lP
	}
	agT = agS + -1
	*(*int32)(unsafe.Add(a, uint32(lL))) = agT
	if agT != 0 {
		goto lP
	}
	m.Env.X_Py_Dealloc(m, lL)
	a = m.M
lP:
	agU = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if 1073741823 < agU {
		goto lQ
	}
	agV = agU + -1
	*(*int32)(unsafe.Add(a, uint32(lJ))) = agV
	if agV != 0 {
		goto lQ
	}
	m.Env.X_Py_Dealloc(m, lJ)
	a = m.M
lQ:
	if lM != 0 {
		goto uc
	}
	agW = 0
	agX = agW
	agY = agW
	goto ub
ud:
	bpD = m.Env.PyObject_SetItem(m, C, agZ, lM)
	a = m.M
	ag0 = bpD
	goto ue
uf:
	ag1 = *(*int32)(unsafe.Add(a, uint32(lM)))
	if 1073741823 < ag1 {
		goto lR
	}
	ag2 = ag1 + -1
	*(*int32)(unsafe.Add(a, uint32(lM))) = ag2
	if ag2 != 0 {
		goto lR
	}
	m.Env.X_Py_Dealloc(m, lM)
	a = m.M
lR:
	bpE = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bpF = m.G9
	bpG = m.G1
	ag3 = *(*int32)(unsafe.Add(a, uint32(bpG)+uint32(_consts[299])))
	if bpE != bpF {
		goto uh
	}
	bpH = m.G5
	bpI = m.Env.PyDict_SetItem(m, C, ag3, bpH)
	a = m.M
	ag4 = bpI
ui:
	ag5 = 0
	if ag5 <= ag4 {
		goto uj
	}
	bT = 1445
	bU = E
	bV = C
	bW = ag5
	goto L
uh:
	bpJ = m.G5
	bpK = m.Env.PyObject_SetItem(m, C, ag3, bpJ)
	a = m.M
	ag4 = bpK
	goto ui
uj:
	bpL = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bpM = m.G9
	bpN = m.G1
	ag6 = *(*int32)(unsafe.Add(a, uint32(bpN)+uint32(_consts[397])))
	if bpL != bpM {
		goto uk
	}
	bpO = m.G5
	bpP = m.Env.PyDict_SetItem(m, C, ag6, bpO)
	a = m.M
	ag7 = bpP
ul:
	Bv = 0
	if Bv <= ag7 {
		goto um
	}
	bT = 1446
	bU = E
	bV = C
	bW = Bv
	goto L
uk:
	bpQ = m.G5
	bpR = m.Env.PyObject_SetItem(m, C, ag6, bpQ)
	a = m.M
	ag7 = bpR
	goto ul
um:
	Bw = 1447
	bpS = m.G1
	bpT = *(*int32)(unsafe.Add(a, uint32(bpS)+uint32(_consts[61])))
	lO = Fn6204(m, bpT)
	a = m.M
	if lO == 0 {
		Jb = Bw
		Jc = Bv
		goto ct
	}
	bpU = m.G1
	bpV = *(*int32)(unsafe.Add(a, uint32(bpU)+uint32(_consts[90])))
	qM = Fn6204(m, bpV)
	a = m.M
	if qM == 0 {
		Bx = 0
		CQ = Bx
		CR = Bw
		CS = E
		CT = Bx
		CU = Bx
		CV = Bx
		CW = lO
		CX = C
		CY = Bv
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qM
	ag8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag8
	bpW = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(bpW)+uint32(_consts[447])))
	if lP != 0 {
		goto un
	}
	ahh = qM
	ahi = lO
uo:
	FP = 0
	n1 = FP
	n2 = Bw
	n3 = ahh
	n4 = FP
	n5 = FP
	n6 = ag8
	n7 = ahi
	n8 = C
	goto as
up:
	bpX = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bpY = m.G9
	bpZ = m.G1
	ahj = *(*int32)(unsafe.Add(a, uint32(bpZ)+uint32(_consts[306])))
	if bpX != bpY {
		goto uq
	}
	bp0 = m.Env.PyDict_SetItem(m, C, ahj, lQ)
	a = m.M
	ahk = bp0
ur:
	if 0 <= ahk {
		goto us
	}
	lR = 0
	e = lR
	d = b
	o = Bw
	p = E
	f = lR
	g = lR
	h = lR
	i = lR
	j = lR
	k = C
	l = lQ
	n = lR
	goto a
un:
	ag9 = *(*int32)(unsafe.Add(a, uint32(lP)))
	if 1073741823 < ag9 {
		goto ut
	}
	*(*int32)(unsafe.Add(a, uint32(lP))) = ag9 + 1
ut:
	lQ = m.Env.PyObject_Vectorcall(m, lO, b+52, int32(-2147483648), lP)
	a = m.M
	aha = *(*int32)(unsafe.Add(a, uint32(qM)))
	if 1073741823 < aha {
		goto lS
	}
	ahb = aha + -1
	*(*int32)(unsafe.Add(a, uint32(qM))) = ahb
	if ahb != 0 {
		goto lS
	}
	m.Env.X_Py_Dealloc(m, qM)
	a = m.M
lS:
	ahc = *(*int32)(unsafe.Add(a, uint32(lP)))
	if 1073741823 < ahc {
		goto lT
	}
	ahd = ahc + -1
	*(*int32)(unsafe.Add(a, uint32(lP))) = ahd
	if ahd != 0 {
		goto lT
	}
	m.Env.X_Py_Dealloc(m, lP)
	a = m.M
lT:
	ahe = *(*int32)(unsafe.Add(a, uint32(lO)))
	if 1073741823 < ahe {
		goto lU
	}
	ahf = ahe + -1
	*(*int32)(unsafe.Add(a, uint32(lO))) = ahf
	if ahf != 0 {
		goto lU
	}
	m.Env.X_Py_Dealloc(m, lO)
	a = m.M
lU:
	if lQ != 0 {
		goto up
	}
	ahg = 0
	ahh = ahg
	ahi = ahg
	goto uo
uq:
	bp1 = m.Env.PyObject_SetItem(m, C, ahj, lQ)
	a = m.M
	ahk = bp1
	goto ur
us:
	ahl = *(*int32)(unsafe.Add(a, uint32(lQ)))
	if 1073741823 < ahl {
		goto lV
	}
	ahm = ahl + -1
	*(*int32)(unsafe.Add(a, uint32(lQ))) = ahm
	if ahm != 0 {
		goto lV
	}
	m.Env.X_Py_Dealloc(m, lQ)
	a = m.M
lV:
	aB = m.Env.X_PyDict_NewPresized(m, int32(14))
	a = m.M
	if aB == 0 {
		bT = 1449
		bU = E
		bV = C
		bW = 0
		goto L
	}
	ahn = m.G1
	bp2 = *(*int32)(unsafe.Add(a, uint32(ahn)+uint32(_consts[452])))
	bp3 = *(*int32)(unsafe.Add(a, uint32(ahn)+uint32(_consts[242])))
	bp4 = m.Env.PyDict_SetItem(m, aB, bp2, bp3)
	a = m.M
	if bp4 < 0 {
		goto M
	}
	aho = m.G1
	bp5 = *(*int32)(unsafe.Add(a, uint32(aho)+uint32(_consts[343])))
	bp6 = *(*int32)(unsafe.Add(a, uint32(aho)+uint32(_consts[242])))
	bp7 = m.Env.PyDict_SetItem(m, aB, bp5, bp6)
	a = m.M
	if bp7 < 0 {
		goto M
	}
	ahp = m.G1
	bp8 = *(*int32)(unsafe.Add(a, uint32(ahp)+uint32(_consts[442])))
	bp9 = *(*int32)(unsafe.Add(a, uint32(ahp)+uint32(_consts[321])))
	bqa = m.Env.PyDict_SetItem(m, aB, bp8, bp9)
	a = m.M
	if bqa < 0 {
		goto M
	}
	ahq = m.G1
	bqb = *(*int32)(unsafe.Add(a, uint32(ahq)+uint32(_consts[398])))
	bqc = *(*int32)(unsafe.Add(a, uint32(ahq)+uint32(_consts[419])))
	bqd = m.Env.PyDict_SetItem(m, aB, bqb, bqc)
	a = m.M
	if bqd < 0 {
		goto M
	}
	ahr = m.G1
	bqe = *(*int32)(unsafe.Add(a, uint32(ahr)+uint32(_consts[319])))
	bqf = *(*int32)(unsafe.Add(a, uint32(ahr)+uint32(_consts[325])))
	bqg = m.Env.PyDict_SetItem(m, aB, bqe, bqf)
	a = m.M
	if bqg < 0 {
		goto M
	}
	ahs = m.G1
	bqh = *(*int32)(unsafe.Add(a, uint32(ahs)+uint32(_consts[443])))
	bqi = *(*int32)(unsafe.Add(a, uint32(ahs)+uint32(_consts[291])))
	bqj = m.Env.PyDict_SetItem(m, aB, bqh, bqi)
	a = m.M
	if bqj < 0 {
		goto M
	}
	aht = m.G1
	bqk = *(*int32)(unsafe.Add(a, uint32(aht)+uint32(_consts[400])))
	bql = *(*int32)(unsafe.Add(a, uint32(aht)+uint32(_consts[420])))
	bqm = m.Env.PyDict_SetItem(m, aB, bqk, bql)
	a = m.M
	if bqm < 0 {
		goto M
	}
	ahu = m.G1
	bqn = *(*int32)(unsafe.Add(a, uint32(ahu)+uint32(_consts[391])))
	bqo = *(*int32)(unsafe.Add(a, uint32(ahu)+uint32(_consts[392])))
	bqp = m.Env.PyDict_SetItem(m, aB, bqn, bqo)
	a = m.M
	if bqp < 0 {
		goto M
	}
	ahv = m.G1
	bqq = *(*int32)(unsafe.Add(a, uint32(ahv)+uint32(_consts[186])))
	bqr = *(*int32)(unsafe.Add(a, uint32(ahv)+uint32(_consts[224])))
	bqs = m.Env.PyDict_SetItem(m, aB, bqq, bqr)
	a = m.M
	if bqs < 0 {
		goto M
	}
	ahw = m.G1
	bqt = *(*int32)(unsafe.Add(a, uint32(ahw)+uint32(_consts[390])))
	bqu = *(*int32)(unsafe.Add(a, uint32(ahw)+uint32(_consts[275])))
	bqv = m.Env.PyDict_SetItem(m, aB, bqt, bqu)
	a = m.M
	if bqv < 0 {
		goto M
	}
	ahx = m.G1
	bqw = *(*int32)(unsafe.Add(a, uint32(ahx)+uint32(_consts[395])))
	bqx = *(*int32)(unsafe.Add(a, uint32(ahx)+uint32(_consts[445])))
	bqy = m.Env.PyDict_SetItem(m, aB, bqw, bqx)
	a = m.M
	if bqy < 0 {
		goto M
	}
	ahy = m.G1
	bqz = *(*int32)(unsafe.Add(a, uint32(ahy)+uint32(_consts[397])))
	bqA = *(*int32)(unsafe.Add(a, uint32(ahy)+uint32(_consts[285])))
	bqB = m.Env.PyDict_SetItem(m, aB, bqz, bqA)
	a = m.M
	if bqB < 0 {
		goto M
	}
	ahz = m.G1
	bqC = *(*int32)(unsafe.Add(a, uint32(ahz)+uint32(_consts[306])))
	bqD = *(*int32)(unsafe.Add(a, uint32(ahz)+uint32(_consts[307])))
	bqE = m.Env.PyDict_SetItem(m, aB, bqC, bqD)
	a = m.M
	if bqE < 0 {
		goto M
	}
	ahA = m.G1
	bqF = *(*int32)(unsafe.Add(a, uint32(ahA)+uint32(_consts[192])))
	bqG = *(*int32)(unsafe.Add(a, uint32(ahA)+uint32(_consts[453])))
	bqH = m.Env.PyDict_SetItem(m, aB, bqF, bqG)
	a = m.M
	if bqH < 0 {
		goto M
	}
	vc = m.G1
	bqI = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[454])))
	ahB = 0
	bqJ = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[189])))
	bqK = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[1])))
	bqL = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[455])))
	bP = Fn6209(m, vc+797792, 2, bqI, ahB, bqJ, bqK, bqL)
	a = m.M
	if bP == ahB {
		goto M
	}
	bqM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bP)
	a = m.M
	FQ = 0
	bqN = m.G1
	bqO = *(*int32)(unsafe.Add(a, uint32(bqN)+uint32(_consts[311])))
	ahC = m.Env.PyObject_CallObject(m, bqO, FQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+56)) = ahC
	if ahC == 0 {
		aNW = 1449
		goto gN
	}
	bqP = m.G1
	bqQ = *(*int32)(unsafe.Add(a, uint32(bqP)+uint32(_consts[93])))
	qN = Fn6204(m, bqQ)
	a = m.M
	if qN == 0 {
		aNW = 1458
		goto gN
	}
	bqR = m.G1
	bqS = *(*int32)(unsafe.Add(a, uint32(bqR)+uint32(_consts[163])))
	vd = Fn6204(m, bqS)
	a = m.M
	if vd == 0 {
		FR = 0
		I0 = FR
		I1 = 1459
		I2 = FR
		I3 = qN
		I4 = FR
		I5 = FQ
		goto cv
	}
	ahD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ahD
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = vd
	ahE = Fn6211(m, qN, b+52, -2147483647, ahD)
	a = m.M
	ahF = *(*int32)(unsafe.Add(a, uint32(vd)))
	if 1073741823 < ahF {
		goto lW
	}
	ahG = ahF + -1
	*(*int32)(unsafe.Add(a, uint32(vd))) = ahG
	if ahG != 0 {
		goto lW
	}
	m.Env.X_Py_Dealloc(m, vd)
	a = m.M
lW:
	ahH = *(*int32)(unsafe.Add(a, uint32(qN)))
	if 1073741823 < ahH {
		goto lX
	}
	ahI = ahH + -1
	*(*int32)(unsafe.Add(a, uint32(qN))) = ahI
	if ahI != 0 {
		goto lX
	}
	m.Env.X_Py_Dealloc(m, qN)
	a = m.M
lX:
	if ahE == 0 {
		aNV = 1458
		goto gO
	}
	bqT = *(*int32)(unsafe.Add(a, uint32(bP)+56))
	*(*int32)(unsafe.Add(a, uint32(bqT)+8)) = ahE
	bqU = m.G1
	bqV = *(*int32)(unsafe.Add(a, uint32(bqU)+uint32(_consts[93])))
	qO = Fn6204(m, bqV)
	a = m.M
	if qO == 0 {
		aNV = 1466
		goto gO
	}
	bqW = m.G1
	bqX = *(*int32)(unsafe.Add(a, uint32(bqW)+uint32(_consts[138])))
	ve = Fn6204(m, bqX)
	a = m.M
	if ve == 0 {
		vf = 0
		e = vf
		d = b
		o = 1466
		p = E
		f = vf
		g = vf
		h = vf
		i = vf
		j = bP
		k = C
		l = aB
		n = qO
		goto a
	}
	ahJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ahJ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ve
	ahK = Fn6211(m, qO, b+52, -2147483647, ahJ)
	a = m.M
	ahL = *(*int32)(unsafe.Add(a, uint32(ve)))
	if 1073741823 < ahL {
		goto lY
	}
	ahM = ahL + -1
	*(*int32)(unsafe.Add(a, uint32(ve))) = ahM
	if ahM != 0 {
		goto lY
	}
	m.Env.X_Py_Dealloc(m, ve)
	a = m.M
lY:
	ahN = *(*int32)(unsafe.Add(a, uint32(qO)))
	if 1073741823 < ahN {
		goto lZ
	}
	ahO = ahN + -1
	*(*int32)(unsafe.Add(a, uint32(qO))) = ahO
	if ahO != 0 {
		goto lZ
	}
	m.Env.X_Py_Dealloc(m, qO)
	a = m.M
lZ:
	if ahK == 0 {
		vg = 0
		I0 = vg
		I1 = 1466
		I2 = vg
		I3 = vg
		I4 = vg
		I5 = vg
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bP)+76)) = aB
	bqY = *(*int32)(unsafe.Add(a, uint32(bP)+56))
	*(*int32)(unsafe.Add(a, uint32(bqY)+12)) = ahK
	bqZ = m.G2
	*(*int32)(unsafe.Add(a, uint32(bP)+72)) = bqZ + 3347
	vh = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < vh {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = vh + 1
	if vh == 1073741823 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = vh
	if vh != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
dO:
	lS = Fn6217(m, bP)
	a = m.M
	if lS == 0 {
		By = 0
		aOa = By
		aOb = 1449
		aOc = E
		aOd = By
		aOe = By
		aOf = bP
		aOg = C
		aOh = By
		goto gJ
	}
	ahP = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ahP {
		goto l0
	}
	ahQ = ahP + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ahQ
	if ahQ != 0 {
		goto l0
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
l0:
	bq0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bq1 = m.G9
	bq2 = m.G1
	ahR = *(*int32)(unsafe.Add(a, uint32(bq2)+uint32(_consts[456])))
	if bq0 != bq1 {
		goto uu
	}
	bq3 = m.Env.PyDict_SetItem(m, C, ahR, lS)
	a = m.M
	ahS = bq3
uv:
	if 0 <= ahS {
		goto uw
	}
	lT = 0
	e = lT
	d = b
	o = 1449
	p = E
	f = lT
	g = lT
	h = lT
	i = lT
	j = lT
	k = C
	l = lS
	n = lT
	goto a
uu:
	bq4 = m.Env.PyObject_SetItem(m, C, ahR, lS)
	a = m.M
	ahS = bq4
	goto uv
uw:
	ahT = *(*int32)(unsafe.Add(a, uint32(lS)))
	if 1073741823 < ahT {
		goto l1
	}
	ahU = ahT + -1
	*(*int32)(unsafe.Add(a, uint32(lS))) = ahU
	if ahU != 0 {
		goto l1
	}
	m.Env.X_Py_Dealloc(m, lS)
	a = m.M
l1:
	e1 = m.Env.PyDict_New(m)
	a = m.M
	if e1 == 0 {
		bT = 1499
		bU = E
		bV = C
		bW = 0
		goto L
	}
	ahV = m.G1
	bq5 = *(*int32)(unsafe.Add(a, uint32(ahV)+uint32(_consts[457])))
	bq6 = *(*int32)(unsafe.Add(a, uint32(ahV)+uint32(_consts[453])))
	bq7 = m.Env.PyDict_SetItem(m, e1, bq5, bq6)
	a = m.M
	if bq7 < 0 {
		goto cw
	}
	ahW = m.G1
	bq8 = *(*int32)(unsafe.Add(a, uint32(ahW)+uint32(_consts[192])))
	bq9 = *(*int32)(unsafe.Add(a, uint32(ahW)+uint32(_consts[453])))
	bra = m.Env.PyDict_SetItem(m, e1, bq8, bq9)
	a = m.M
	if bra < 0 {
		goto cw
	}
	vi = m.G1
	FS = 0
	brb = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[458])))
	brc = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[189])))
	brd = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[1])))
	bre = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[459])))
	e2 = Fn6209(m, vi+797808, FS, brb, FS, brc, brd, bre)
	a = m.M
	if e2 == FS {
		goto cw
	}
	brf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e2)+76)) = e1
	vj = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < vj {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = vj + 1
	if vj == 1073741823 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = vj
	if vj != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
dP:
	brg = *(*int32)(unsafe.Add(a, uint32(C)+4))
	brh = m.G9
	bri = m.G1
	ahX = *(*int32)(unsafe.Add(a, uint32(bri)+uint32(_consts[460])))
	if brg != brh {
		goto ux
	}
	brj = m.Env.PyDict_SetItem(m, C, ahX, e2)
	a = m.M
	ahY = brj
uy:
	if 0 <= ahY {
		goto uz
	}
	FT = 0
	a0 = FT
	a1 = 1499
	a2 = FT
	a3 = FT
	a4 = e2
	a5 = C
	goto D
ux:
	brk = m.Env.PyObject_SetItem(m, C, ahX, e2)
	a = m.M
	ahY = brk
	goto uy
uz:
	ahZ = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < ahZ {
		goto l2
	}
	ah0 = ahZ + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = ah0
	if ah0 != 0 {
		goto l2
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
l2:
	e3 = m.Env.PyDict_New(m)
	a = m.M
	if e3 == 0 {
		bT = 1530
		bU = E
		bV = C
		bW = 0
		goto L
	}
	ah1 = m.G1
	brl = *(*int32)(unsafe.Add(a, uint32(ah1)+uint32(_consts[416])))
	brm = *(*int32)(unsafe.Add(a, uint32(ah1)+uint32(_consts[358])))
	brn = m.Env.PyDict_SetItem(m, e3, brl, brm)
	a = m.M
	if brn < 0 {
		goto cx
	}
	ah2 = m.G1
	bro = *(*int32)(unsafe.Add(a, uint32(ah2)+uint32(_consts[192])))
	brp = *(*int32)(unsafe.Add(a, uint32(ah2)+uint32(_consts[321])))
	brq = m.Env.PyDict_SetItem(m, e3, bro, brp)
	a = m.M
	if brq < 0 {
		goto cx
	}
	vk = m.G1
	FU = 0
	brr = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[461])))
	brs = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[189])))
	brt = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[1])))
	bru = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[462])))
	e4 = Fn6209(m, vk+797824, FU, brr, FU, brs, brt, bru)
	a = m.M
	if e4 == FU {
		goto cx
	}
	brv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e4)+76)) = e3
	vl = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < vl {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = vl + 1
	if vl == 1073741823 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = vl
	if vl != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
dQ:
	brw = *(*int32)(unsafe.Add(a, uint32(C)+4))
	brx = m.G9
	bry = m.G1
	ah3 = *(*int32)(unsafe.Add(a, uint32(bry)+uint32(_consts[463])))
	if brw != brx {
		goto uA
	}
	brz = m.Env.PyDict_SetItem(m, C, ah3, e4)
	a = m.M
	ah4 = brz
uB:
	if 0 <= ah4 {
		goto uC
	}
	lU = 0
	e = lU
	d = b
	o = 1530
	p = E
	f = lU
	g = lU
	h = lU
	i = lU
	j = lU
	k = C
	l = e4
	n = lU
	goto a
uA:
	brA = m.Env.PyObject_SetItem(m, C, ah3, e4)
	a = m.M
	ah4 = brA
	goto uB
uC:
	ah5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < ah5 {
		goto l3
	}
	ah6 = ah5 + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = ah6
	if ah6 != 0 {
		goto l3
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
l3:
	e5 = m.Env.PyDict_New(m)
	a = m.M
	if e5 == 0 {
		bT = 1533
		bU = E
		bV = C
		bW = 0
		goto L
	}
	ah7 = m.G1
	brB = *(*int32)(unsafe.Add(a, uint32(ah7)+uint32(_consts[416])))
	brC = *(*int32)(unsafe.Add(a, uint32(ah7)+uint32(_consts[426])))
	brD = m.Env.PyDict_SetItem(m, e5, brB, brC)
	a = m.M
	if brD < 0 {
		goto cy
	}
	ah8 = m.G1
	brE = *(*int32)(unsafe.Add(a, uint32(ah8)+uint32(_consts[192])))
	brF = *(*int32)(unsafe.Add(a, uint32(ah8)+uint32(_consts[415])))
	brG = m.Env.PyDict_SetItem(m, e5, brE, brF)
	a = m.M
	if brG < 0 {
		goto cy
	}
	vm = m.G1
	FV = 0
	brH = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[464])))
	brI = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[189])))
	brJ = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[1])))
	brK = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[465])))
	e6 = Fn6209(m, vm+797840, FV, brH, FV, brI, brJ, brK)
	a = m.M
	if e6 == FV {
		goto cy
	}
	brL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e6)+76)) = e5
	vn = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < vn {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(e5))) = vn + 1
	if vn == 1073741823 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(e5))) = vn
	if vn != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
dR:
	brM = *(*int32)(unsafe.Add(a, uint32(C)+4))
	brN = m.G9
	brO = m.G1
	ah9 = *(*int32)(unsafe.Add(a, uint32(brO)+uint32(_consts[466])))
	if brM != brN {
		goto uD
	}
	brP = m.Env.PyDict_SetItem(m, C, ah9, e6)
	a = m.M
	aia = brP
uE:
	if 0 <= aia {
		goto uF
	}
	FW = 0
	a0 = FW
	a1 = 1533
	a2 = FW
	a3 = FW
	a4 = e6
	a5 = C
	goto D
uD:
	brQ = m.Env.PyObject_SetItem(m, C, ah9, e6)
	a = m.M
	aia = brQ
	goto uE
uF:
	aib = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < aib {
		goto l4
	}
	aic = aib + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = aic
	if aic != 0 {
		goto l4
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
l4:
	aid = m.G1
	brR = *(*int32)(unsafe.Add(a, uint32(aid)+uint32(_consts[4])))
	brS = *(*int32)(unsafe.Add(a, uint32(aid)+uint32(_consts[441])))
	brT = m.G8
	id = Fn6210(m, brT, brS, brR, C)
	a = m.M
	if id == 0 {
		goto gI
	}
	brU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, id)
	a = m.M
	brV = m.G1
	brW = *(*int32)(unsafe.Add(a, uint32(brV)+uint32(_consts[60])))
	vo = Fn6204(m, brW)
	a = m.M
	if vo == 0 {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = id
	aie = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aie
	qP = Fn6211(m, vo, b+52, -2147483647, aie)
	a = m.M
	aif = *(*int32)(unsafe.Add(a, uint32(vo)))
	if 1073741823 < aif {
		goto l5
	}
	aig = aif + -1
	*(*int32)(unsafe.Add(a, uint32(vo))) = aig
	if aig != 0 {
		goto l5
	}
	m.Env.X_Py_Dealloc(m, vo)
	a = m.M
l5:
	if qP == 0 {
		goto gP
	}
	aih = m.G1
	brX = *(*int32)(unsafe.Add(a, uint32(aih)+uint32(_consts[1])))
	brY = *(*int32)(unsafe.Add(a, uint32(aih)+uint32(_consts[441])))
	brZ = m.Env.PyDict_SetItem(m, brX, brY, qP)
	a = m.M
	if !(0 <= brZ) {
		qQ = 0
		e = qQ
		d = b
		o = 1427
		p = E
		f = qQ
		g = qQ
		h = qQ
		i = qQ
		j = id
		k = C
		l = qP
		n = qQ
		goto a
	}
	aii = *(*int32)(unsafe.Add(a, uint32(qP)))
	if 1073741823 < aii {
		goto l6
	}
	aij = aii + -1
	*(*int32)(unsafe.Add(a, uint32(qP))) = aij
	if aij != 0 {
		goto l6
	}
	m.Env.X_Py_Dealloc(m, qP)
	a = m.M
l6:
	aik = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < aik {
		goto l7
	}
	ail = aik + -1
	*(*int32)(unsafe.Add(a, uint32(id))) = ail
	if ail != 0 {
		goto l7
	}
	m.Env.X_Py_Dealloc(m, id)
	a = m.M
l7:
	aim = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aim {
		goto l8
	}
	ain = aim + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ain
	if ain != 0 {
		goto l8
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l8:
	aio = 0
	FX = m.G1
	br0 = *(*int32)(unsafe.Add(a, uint32(FX)+uint32(_consts[4])))
	aip = *(*int32)(unsafe.Add(a, uint32(FX)+uint32(_consts[467])))
	br1 = *(*int32)(unsafe.Add(a, uint32(FX)+uint32(_consts[189])))
	c = Fn6208(m, aio, br0, aip, aip, br1, aio)
	a = m.M
	if c == 0 {
		om = 1540
		on = E
		oo = 0
		goto aB
	}
	G = m.Env.X_PyDict_NewPresized(m, int32(45))
	a = m.M
	if G == 0 {
		aOj = 1540
		aOk = c
		goto gH
	}
	aiq = m.G1
	br2 = *(*int32)(unsafe.Add(a, uint32(aiq)+uint32(_consts[468])))
	br3 = *(*int32)(unsafe.Add(a, uint32(aiq)+uint32(_consts[169])))
	br4 = m.Env.PyDict_SetItem(m, G, br2, br3)
	a = m.M
	if br4 < 0 {
		goto f
	}
	air = m.G1
	br5 = *(*int32)(unsafe.Add(a, uint32(air)+uint32(_consts[469])))
	br6 = *(*int32)(unsafe.Add(a, uint32(air)+uint32(_consts[470])))
	br7 = m.Env.PyDict_SetItem(m, G, br5, br6)
	a = m.M
	if br7 < 0 {
		goto f
	}
	ais = m.G1
	br8 = *(*int32)(unsafe.Add(a, uint32(ais)+uint32(_consts[252])))
	br9 = *(*int32)(unsafe.Add(a, uint32(ais)+uint32(_consts[471])))
	bsa = m.Env.PyDict_SetItem(m, G, br8, br9)
	a = m.M
	if bsa < 0 {
		goto f
	}
	ait = m.G1
	bsb = *(*int32)(unsafe.Add(a, uint32(ait)+uint32(_consts[472])))
	bsc = *(*int32)(unsafe.Add(a, uint32(ait)+uint32(_consts[321])))
	bsd = m.Env.PyDict_SetItem(m, G, bsb, bsc)
	a = m.M
	if bsd < 0 {
		goto f
	}
	aiu = m.G1
	bse = *(*int32)(unsafe.Add(a, uint32(aiu)+uint32(_consts[320])))
	bsf = *(*int32)(unsafe.Add(a, uint32(aiu)+uint32(_consts[321])))
	bsg = m.Env.PyDict_SetItem(m, G, bse, bsf)
	a = m.M
	if bsg < 0 {
		goto f
	}
	aiv = m.G1
	bsh = *(*int32)(unsafe.Add(a, uint32(aiv)+uint32(_consts[322])))
	bsi = *(*int32)(unsafe.Add(a, uint32(aiv)+uint32(_consts[473])))
	bsj = m.Env.PyDict_SetItem(m, G, bsh, bsi)
	a = m.M
	if bsj < 0 {
		goto f
	}
	aiw = m.G1
	bsk = *(*int32)(unsafe.Add(a, uint32(aiw)+uint32(_consts[385])))
	bsl = *(*int32)(unsafe.Add(a, uint32(aiw)+uint32(_consts[300])))
	bsm = m.Env.PyDict_SetItem(m, G, bsk, bsl)
	a = m.M
	if bsm < 0 {
		goto f
	}
	aix = m.G1
	bsn = *(*int32)(unsafe.Add(a, uint32(aix)+uint32(_consts[386])))
	bso = *(*int32)(unsafe.Add(a, uint32(aix)+uint32(_consts[257])))
	bsp = m.Env.PyDict_SetItem(m, G, bsn, bso)
	a = m.M
	if bsp < 0 {
		goto f
	}
	aiy = m.G1
	bsq = *(*int32)(unsafe.Add(a, uint32(aiy)+uint32(_consts[387])))
	bsr = *(*int32)(unsafe.Add(a, uint32(aiy)+uint32(_consts[324])))
	bss = m.Env.PyDict_SetItem(m, G, bsq, bsr)
	a = m.M
	if bss < 0 {
		goto f
	}
	aiz = m.G1
	bst = *(*int32)(unsafe.Add(a, uint32(aiz)+uint32(_consts[388])))
	bsu = *(*int32)(unsafe.Add(a, uint32(aiz)+uint32(_consts[321])))
	bsv = m.Env.PyDict_SetItem(m, G, bst, bsu)
	a = m.M
	if bsv < 0 {
		goto f
	}
	aiA = m.G1
	bsw = *(*int32)(unsafe.Add(a, uint32(aiA)+uint32(_consts[186])))
	bsx = *(*int32)(unsafe.Add(a, uint32(aiA)+uint32(_consts[224])))
	bsy = m.Env.PyDict_SetItem(m, G, bsw, bsx)
	a = m.M
	if bsy < 0 {
		goto f
	}
	aiB = m.G1
	bsz = *(*int32)(unsafe.Add(a, uint32(aiB)+uint32(_consts[389])))
	bsA = *(*int32)(unsafe.Add(a, uint32(aiB)+uint32(_consts[324])))
	bsB = m.Env.PyDict_SetItem(m, G, bsz, bsA)
	a = m.M
	if bsB < 0 {
		goto f
	}
	aiC = m.G1
	bsC = *(*int32)(unsafe.Add(a, uint32(aiC)+uint32(_consts[293])))
	bsD = *(*int32)(unsafe.Add(a, uint32(aiC)+uint32(_consts[274])))
	bsE = m.Env.PyDict_SetItem(m, G, bsC, bsD)
	a = m.M
	if bsE < 0 {
		goto f
	}
	aiD = m.G1
	bsF = *(*int32)(unsafe.Add(a, uint32(aiD)+uint32(_consts[294])))
	bsG = *(*int32)(unsafe.Add(a, uint32(aiD)+uint32(_consts[274])))
	bsH = m.Env.PyDict_SetItem(m, G, bsF, bsG)
	a = m.M
	if bsH < 0 {
		goto f
	}
	aiE = m.G1
	bsI = *(*int32)(unsafe.Add(a, uint32(aiE)+uint32(_consts[295])))
	bsJ = *(*int32)(unsafe.Add(a, uint32(aiE)+uint32(_consts[275])))
	bsK = m.Env.PyDict_SetItem(m, G, bsI, bsJ)
	a = m.M
	if bsK < 0 {
		goto f
	}
	aiF = m.G1
	bsL = *(*int32)(unsafe.Add(a, uint32(aiF)+uint32(_consts[296])))
	bsM = *(*int32)(unsafe.Add(a, uint32(aiF)+uint32(_consts[275])))
	bsN = m.Env.PyDict_SetItem(m, G, bsL, bsM)
	a = m.M
	if bsN < 0 {
		goto f
	}
	aiG = m.G1
	bsO = *(*int32)(unsafe.Add(a, uint32(aiG)+uint32(_consts[297])))
	bsP = *(*int32)(unsafe.Add(a, uint32(aiG)+uint32(_consts[275])))
	bsQ = m.Env.PyDict_SetItem(m, G, bsO, bsP)
	a = m.M
	if bsQ < 0 {
		goto f
	}
	aiH = m.G1
	bsR = *(*int32)(unsafe.Add(a, uint32(aiH)+uint32(_consts[298])))
	bsS = *(*int32)(unsafe.Add(a, uint32(aiH)+uint32(_consts[275])))
	bsT = m.Env.PyDict_SetItem(m, G, bsR, bsS)
	a = m.M
	if bsT < 0 {
		goto f
	}
	aiI = m.G1
	bsU = *(*int32)(unsafe.Add(a, uint32(aiI)+uint32(_consts[390])))
	bsV = *(*int32)(unsafe.Add(a, uint32(aiI)+uint32(_consts[275])))
	bsW = m.Env.PyDict_SetItem(m, G, bsU, bsV)
	a = m.M
	if bsW < 0 {
		goto f
	}
	aiJ = m.G1
	bsX = *(*int32)(unsafe.Add(a, uint32(aiJ)+uint32(_consts[290])))
	bsY = *(*int32)(unsafe.Add(a, uint32(aiJ)+uint32(_consts[291])))
	bsZ = m.Env.PyDict_SetItem(m, G, bsX, bsY)
	a = m.M
	if bsZ < 0 {
		goto f
	}
	aiK = m.G1
	bs0 = *(*int32)(unsafe.Add(a, uint32(aiK)+uint32(_consts[299])))
	bs1 = *(*int32)(unsafe.Add(a, uint32(aiK)+uint32(_consts[300])))
	bs2 = m.Env.PyDict_SetItem(m, G, bs0, bs1)
	a = m.M
	if bs2 < 0 {
		goto f
	}
	aiL = m.G1
	bs3 = *(*int32)(unsafe.Add(a, uint32(aiL)+uint32(_consts[391])))
	bs4 = *(*int32)(unsafe.Add(a, uint32(aiL)+uint32(_consts[392])))
	bs5 = m.Env.PyDict_SetItem(m, G, bs3, bs4)
	a = m.M
	if bs5 < 0 {
		goto f
	}
	aiM = m.G1
	bs6 = *(*int32)(unsafe.Add(a, uint32(aiM)+uint32(_consts[393])))
	bs7 = *(*int32)(unsafe.Add(a, uint32(aiM)+uint32(_consts[394])))
	bs8 = m.Env.PyDict_SetItem(m, G, bs6, bs7)
	a = m.M
	if bs8 < 0 {
		goto f
	}
	aiN = m.G1
	bs9 = *(*int32)(unsafe.Add(a, uint32(aiN)+uint32(_consts[395])))
	bta = *(*int32)(unsafe.Add(a, uint32(aiN)+uint32(_consts[396])))
	btb = m.Env.PyDict_SetItem(m, G, bs9, bta)
	a = m.M
	if btb < 0 {
		goto f
	}
	aiO = m.G1
	btc = *(*int32)(unsafe.Add(a, uint32(aiO)+uint32(_consts[302])))
	btd = *(*int32)(unsafe.Add(a, uint32(aiO)+uint32(_consts[303])))
	bte = m.Env.PyDict_SetItem(m, G, btc, btd)
	a = m.M
	if bte < 0 {
		goto f
	}
	aiP = m.G1
	btf = *(*int32)(unsafe.Add(a, uint32(aiP)+uint32(_consts[397])))
	btg = *(*int32)(unsafe.Add(a, uint32(aiP)+uint32(_consts[285])))
	bth = m.Env.PyDict_SetItem(m, G, btf, btg)
	a = m.M
	if bth < 0 {
		goto f
	}
	aiQ = m.G1
	bti = *(*int32)(unsafe.Add(a, uint32(aiQ)+uint32(_consts[398])))
	btj = *(*int32)(unsafe.Add(a, uint32(aiQ)+uint32(_consts[399])))
	btk = m.Env.PyDict_SetItem(m, G, bti, btj)
	a = m.M
	if btk < 0 {
		goto f
	}
	aiR = m.G1
	btl = *(*int32)(unsafe.Add(a, uint32(aiR)+uint32(_consts[400])))
	btm = *(*int32)(unsafe.Add(a, uint32(aiR)+uint32(_consts[401])))
	btn = m.Env.PyDict_SetItem(m, G, btl, btm)
	a = m.M
	if btn < 0 {
		goto f
	}
	aiS = m.G1
	bto = *(*int32)(unsafe.Add(a, uint32(aiS)+uint32(_consts[318])))
	btp = *(*int32)(unsafe.Add(a, uint32(aiS)+uint32(_consts[321])))
	btq = m.Env.PyDict_SetItem(m, G, bto, btp)
	a = m.M
	if btq < 0 {
		goto f
	}
	aiT = m.G1
	btr = *(*int32)(unsafe.Add(a, uint32(aiT)+uint32(_consts[402])))
	bts = *(*int32)(unsafe.Add(a, uint32(aiT)+uint32(_consts[257])))
	btt = m.Env.PyDict_SetItem(m, G, btr, bts)
	a = m.M
	if btt < 0 {
		goto f
	}
	aiU = m.G1
	btu = *(*int32)(unsafe.Add(a, uint32(aiU)+uint32(_consts[403])))
	btv = *(*int32)(unsafe.Add(a, uint32(aiU)+uint32(_consts[321])))
	btw = m.Env.PyDict_SetItem(m, G, btu, btv)
	a = m.M
	if btw < 0 {
		goto f
	}
	aiV = m.G1
	btx = *(*int32)(unsafe.Add(a, uint32(aiV)+uint32(_consts[404])))
	bty = *(*int32)(unsafe.Add(a, uint32(aiV)+uint32(_consts[281])))
	btz = m.Env.PyDict_SetItem(m, G, btx, bty)
	a = m.M
	if btz < 0 {
		goto f
	}
	aiW = m.G1
	btA = *(*int32)(unsafe.Add(a, uint32(aiW)+uint32(_consts[405])))
	btB = *(*int32)(unsafe.Add(a, uint32(aiW)+uint32(_consts[406])))
	btC = m.Env.PyDict_SetItem(m, G, btA, btB)
	a = m.M
	if btC < 0 {
		goto f
	}
	aiX = m.G1
	btD = *(*int32)(unsafe.Add(a, uint32(aiX)+uint32(_consts[407])))
	btE = *(*int32)(unsafe.Add(a, uint32(aiX)+uint32(_consts[321])))
	btF = m.Env.PyDict_SetItem(m, G, btD, btE)
	a = m.M
	if btF < 0 {
		goto f
	}
	aiY = m.G1
	btG = *(*int32)(unsafe.Add(a, uint32(aiY)+uint32(_consts[284])))
	btH = *(*int32)(unsafe.Add(a, uint32(aiY)+uint32(_consts[285])))
	btI = m.Env.PyDict_SetItem(m, G, btG, btH)
	a = m.M
	if btI < 0 {
		goto f
	}
	aiZ = m.G1
	btJ = *(*int32)(unsafe.Add(a, uint32(aiZ)+uint32(_consts[292])))
	btK = *(*int32)(unsafe.Add(a, uint32(aiZ)+uint32(_consts[272])))
	btL = m.Env.PyDict_SetItem(m, G, btJ, btK)
	a = m.M
	if btL < 0 {
		goto f
	}
	ai0 = m.G1
	btM = *(*int32)(unsafe.Add(a, uint32(ai0)+uint32(_consts[304])))
	btN = *(*int32)(unsafe.Add(a, uint32(ai0)+uint32(_consts[272])))
	btO = m.Env.PyDict_SetItem(m, G, btM, btN)
	a = m.M
	if btO < 0 {
		goto f
	}
	ai1 = m.G1
	btP = *(*int32)(unsafe.Add(a, uint32(ai1)+uint32(_consts[319])))
	btQ = *(*int32)(unsafe.Add(a, uint32(ai1)+uint32(_consts[408])))
	btR = m.Env.PyDict_SetItem(m, G, btP, btQ)
	a = m.M
	if btR < 0 {
		goto f
	}
	ai2 = m.G1
	btS = *(*int32)(unsafe.Add(a, uint32(ai2)+uint32(_consts[409])))
	btT = *(*int32)(unsafe.Add(a, uint32(ai2)+uint32(_consts[321])))
	btU = m.Env.PyDict_SetItem(m, G, btS, btT)
	a = m.M
	if btU < 0 {
		goto f
	}
	ai3 = m.G1
	btV = *(*int32)(unsafe.Add(a, uint32(ai3)+uint32(_consts[410])))
	btW = *(*int32)(unsafe.Add(a, uint32(ai3)+uint32(_consts[411])))
	btX = m.Env.PyDict_SetItem(m, G, btV, btW)
	a = m.M
	if btX < 0 {
		goto f
	}
	ai4 = m.G1
	btY = *(*int32)(unsafe.Add(a, uint32(ai4)+uint32(_consts[279])))
	btZ = *(*int32)(unsafe.Add(a, uint32(ai4)+uint32(_consts[474])))
	bt0 = m.Env.PyDict_SetItem(m, G, btY, btZ)
	a = m.M
	if bt0 < 0 {
		goto aE
	}
	ai5 = m.G1
	bt1 = *(*int32)(unsafe.Add(a, uint32(ai5)+uint32(_consts[412])))
	bt2 = *(*int32)(unsafe.Add(a, uint32(ai5)+uint32(_consts[275])))
	bt3 = m.Env.PyDict_SetItem(m, G, bt1, bt2)
	a = m.M
	if bt3 < 0 {
		goto aE
	}
	ai6 = m.G1
	bt4 = *(*int32)(unsafe.Add(a, uint32(ai6)+uint32(_consts[289])))
	bt5 = *(*int32)(unsafe.Add(a, uint32(ai6)+uint32(_consts[272])))
	bt6 = m.Env.PyDict_SetItem(m, G, bt4, bt5)
	a = m.M
	if bt6 < 0 {
		goto aE
	}
	ai7 = m.G1
	bt7 = *(*int32)(unsafe.Add(a, uint32(ai7)+uint32(_consts[413])))
	bt8 = *(*int32)(unsafe.Add(a, uint32(ai7)+uint32(_consts[275])))
	bt9 = m.Env.PyDict_SetItem(m, G, bt7, bt8)
	a = m.M
	if bt9 < 0 {
		goto aE
	}
	ai8 = m.G1
	bua = *(*int32)(unsafe.Add(a, uint32(ai8)+uint32(_consts[305])))
	bub = *(*int32)(unsafe.Add(a, uint32(ai8)+uint32(_consts[275])))
	buc = m.Env.PyDict_SetItem(m, G, bua, bub)
	a = m.M
	if buc < 0 {
		goto aE
	}
	bud = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bue = m.G9
	buf = m.G1
	ai9 = *(*int32)(unsafe.Add(a, uint32(buf)+uint32(_consts[359])))
	if bud != bue {
		goto uG
	}
	bug = m.Env.PyDict_SetItem(m, c, ai9, G)
	a = m.M
	aja = bug
uH:
	if aja < 0 {
		goto aE
	}
	ajb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ajb {
		goto l9
	}
	ajc = ajb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ajc
	if ajc != 0 {
		goto l9
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l9:
	bui = *(*int32)(unsafe.Add(a, uint32(c)+4))
	buj = m.G9
	buk = m.G1
	ajd = *(*int32)(unsafe.Add(a, uint32(buk)+uint32(_consts[469])))
	if bui != buj {
		goto uI
	}
	bul = m.G5
	bum = m.Env.PyDict_SetItem(m, c, ajd, bul)
	a = m.M
	aje = bum
uJ:
	FY = 0
	if FY <= aje {
		goto uK
	}
	bT = 1542
	bU = E
	bV = c
	bW = FY
	goto L
uG:
	buh = m.Env.PyObject_SetItem(m, c, ai9, G)
	a = m.M
	aja = buh
	goto uH
uI:
	bun = m.G5
	buo = m.Env.PyObject_SetItem(m, c, ajd, bun)
	a = m.M
	aje = buo
	goto uJ
uK:
	Bz = 1543
	bup = m.G1
	buq = *(*int32)(unsafe.Add(a, uint32(bup)+uint32(_consts[61])))
	qR = Fn6204(m, buq)
	a = m.M
	if qR == 0 {
		lV = 0
		e = lV
		d = b
		o = Bz
		p = E
		f = lV
		g = lV
		h = lV
		i = lV
		j = lV
		k = c
		l = lV
		n = FY
		goto a
	}
	ajf = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ajf
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ajf
	bur = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bur
	FZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = FZ
	bus = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(bus)+uint32(_consts[475])))
	if lW == 0 {
		CI = Bz
		CJ = FZ
		CK = qR
		goto bC
	}
	ajg = *(*int32)(unsafe.Add(a, uint32(lW)))
	if 1073741823 < ajg {
		goto uL
	}
	*(*int32)(unsafe.Add(a, uint32(lW))) = ajg + 1
uL:
	lX = m.Env.PyObject_Vectorcall(m, qR, b+48|4, int32(-2147483648), lW)
	a = m.M
	ajh = *(*int32)(unsafe.Add(a, uint32(lW)))
	if 1073741823 < ajh {
		goto ma
	}
	aji = ajh + -1
	*(*int32)(unsafe.Add(a, uint32(lW))) = aji
	if aji != 0 {
		goto ma
	}
	m.Env.X_Py_Dealloc(m, lW)
	a = m.M
ma:
	ajj = *(*int32)(unsafe.Add(a, uint32(qR)))
	if 1073741823 < ajj {
		goto mb
	}
	ajk = ajj + -1
	*(*int32)(unsafe.Add(a, uint32(qR))) = ajk
	if ajk != 0 {
		goto mb
	}
	m.Env.X_Py_Dealloc(m, qR)
	a = m.M
mb:
	if lX == 0 {
		IT = Bz
		IU = FZ
		goto cz
	}
	but = *(*int32)(unsafe.Add(a, uint32(c)+4))
	buu = m.G9
	buv = m.G1
	ajl = *(*int32)(unsafe.Add(a, uint32(buv)+uint32(_consts[252])))
	if but != buu {
		goto uM
	}
	buw = m.Env.PyDict_SetItem(m, c, ajl, lX)
	a = m.M
	ajm = buw
uN:
	if 0 <= ajm {
		goto uO
	}
	F0 = 0
	a0 = F0
	a1 = Bz
	a2 = F0
	a3 = F0
	a4 = lX
	a5 = c
	goto D
uM:
	bux = m.Env.PyObject_SetItem(m, c, ajl, lX)
	a = m.M
	ajm = bux
	goto uN
uO:
	ajn = *(*int32)(unsafe.Add(a, uint32(lX)))
	if 1073741823 < ajn {
		goto mc
	}
	ajo = ajn + -1
	*(*int32)(unsafe.Add(a, uint32(lX))) = ajo
	if ajo != 0 {
		goto mc
	}
	m.Env.X_Py_Dealloc(m, lX)
	a = m.M
mc:
	buy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	buz = m.G9
	ajp = m.G1
	ajq = *(*int32)(unsafe.Add(a, uint32(ajp)+uint32(_consts[446])))
	ajr = *(*int32)(unsafe.Add(a, uint32(ajp)+uint32(_consts[472])))
	if buy != buz {
		goto uP
	}
	buA = m.Env.PyDict_SetItem(m, c, ajr, ajq)
	a = m.M
	ajs = buA
uQ:
	ajt = 0
	if ajt <= ajs {
		goto uR
	}
	bT = 1544
	bU = E
	bV = c
	bW = ajt
	goto L
uP:
	buB = m.Env.PyObject_SetItem(m, c, ajr, ajq)
	a = m.M
	ajs = buB
	goto uQ
uR:
	buC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	buD = m.G9
	aju = m.G1
	ajv = *(*int32)(unsafe.Add(a, uint32(aju)+uint32(_consts[446])))
	ajw = *(*int32)(unsafe.Add(a, uint32(aju)+uint32(_consts[320])))
	if buC != buD {
		goto uS
	}
	buE = m.Env.PyDict_SetItem(m, c, ajw, ajv)
	a = m.M
	ajx = buE
uT:
	ajy = 0
	if ajy <= ajx {
		goto uU
	}
	bT = 1545
	bU = E
	bV = c
	bW = ajy
	goto L
uS:
	buF = m.Env.PyObject_SetItem(m, c, ajw, ajv)
	a = m.M
	ajx = buF
	goto uT
uU:
	buG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	buH = m.G9
	buI = m.G1
	ajz = *(*int32)(unsafe.Add(a, uint32(buI)+uint32(_consts[322])))
	if buG != buH {
		goto uV
	}
	buJ = m.G5
	buK = m.Env.PyDict_SetItem(m, c, ajz, buJ)
	a = m.M
	ajA = buK
uW:
	if 0 <= ajA {
		goto uX
	}
	Y = 1546
	goto g
uV:
	buL = m.G5
	buM = m.Env.PyObject_SetItem(m, c, ajz, buL)
	a = m.M
	ajA = buM
	goto uW
uX:
	buN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	buO = m.G9
	buP = m.G1
	ajB = *(*int32)(unsafe.Add(a, uint32(buP)+uint32(_consts[385])))
	if buN != buO {
		goto uY
	}
	buQ = m.G5
	buR = m.Env.PyDict_SetItem(m, c, ajB, buQ)
	a = m.M
	ajC = buR
uZ:
	if 0 <= ajC {
		goto u0
	}
	Y = 1547
	goto g
uY:
	buS = m.G5
	buT = m.Env.PyObject_SetItem(m, c, ajB, buS)
	a = m.M
	ajC = buT
	goto uZ
u0:
	buU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	buV = m.G9
	buW = m.G1
	ajD = *(*int32)(unsafe.Add(a, uint32(buW)+uint32(_consts[386])))
	if buU != buV {
		goto u1
	}
	buX = m.G5
	buY = m.Env.PyDict_SetItem(m, c, ajD, buX)
	a = m.M
	ajE = buY
u2:
	if 0 <= ajE {
		goto u3
	}
	Y = 1548
	goto g
u1:
	buZ = m.G5
	bu0 = m.Env.PyObject_SetItem(m, c, ajD, buZ)
	a = m.M
	ajE = bu0
	goto u2
u3:
	bu1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu2 = m.G9
	bu3 = m.G1
	ajF = *(*int32)(unsafe.Add(a, uint32(bu3)+uint32(_consts[387])))
	if bu1 != bu2 {
		goto u4
	}
	bu4 = m.G5
	bu5 = m.Env.PyDict_SetItem(m, c, ajF, bu4)
	a = m.M
	ajG = bu5
u5:
	if 0 <= ajG {
		goto u6
	}
	Y = 1549
	goto g
u4:
	bu6 = m.G5
	bu7 = m.Env.PyObject_SetItem(m, c, ajF, bu6)
	a = m.M
	ajG = bu7
	goto u5
u6:
	bu8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu9 = m.G9
	ajH = m.G1
	ajI = *(*int32)(unsafe.Add(a, uint32(ajH)+uint32(_consts[476])))
	ajJ = *(*int32)(unsafe.Add(a, uint32(ajH)+uint32(_consts[388])))
	if bu8 != bu9 {
		goto u7
	}
	bva = m.Env.PyDict_SetItem(m, c, ajJ, ajI)
	a = m.M
	ajK = bva
u8:
	if 0 <= ajK {
		goto u9
	}
	Y = 1550
	goto g
u7:
	bvb = m.Env.PyObject_SetItem(m, c, ajJ, ajI)
	a = m.M
	ajK = bvb
	goto u8
u9:
	bvc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bvd = m.G9
	bve = m.G1
	ajL = *(*int32)(unsafe.Add(a, uint32(bve)+uint32(_consts[186])))
	if bvc != bvd {
		goto va
	}
	bvf = m.G5
	bvg = m.Env.PyDict_SetItem(m, c, ajL, bvf)
	a = m.M
	ajM = bvg
vb:
	if 0 <= ajM {
		goto vc
	}
	Y = 1551
	goto g
va:
	bvh = m.G5
	bvi = m.Env.PyObject_SetItem(m, c, ajL, bvh)
	a = m.M
	ajM = bvi
	goto vb
vc:
	bvj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bvk = m.G9
	bvl = m.G1
	ajN = *(*int32)(unsafe.Add(a, uint32(bvl)+uint32(_consts[389])))
	if bvj != bvk {
		goto vd
	}
	bvm = m.G5
	bvn = m.Env.PyDict_SetItem(m, c, ajN, bvm)
	a = m.M
	ajO = bvn
ve:
	if 0 <= ajO {
		goto vf
	}
	Y = 1552
	goto g
vd:
	bvo = m.G5
	bvp = m.Env.PyObject_SetItem(m, c, ajN, bvo)
	a = m.M
	ajO = bvp
	goto ve
vf:
	bvq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bvr = m.G9
	bvs = m.G1
	ajP = *(*int32)(unsafe.Add(a, uint32(bvs)+uint32(_consts[293])))
	if bvq != bvr {
		goto vg
	}
	bvt = m.G5
	bvu = m.Env.PyDict_SetItem(m, c, ajP, bvt)
	a = m.M
	ajQ = bvu
vh:
	if 0 <= ajQ {
		goto vi
	}
	Y = 1553
	goto g
vg:
	bvv = m.G5
	bvw = m.Env.PyObject_SetItem(m, c, ajP, bvv)
	a = m.M
	ajQ = bvw
	goto vh
vi:
	bvx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bvy = m.G9
	bvz = m.G1
	ajR = *(*int32)(unsafe.Add(a, uint32(bvz)+uint32(_consts[294])))
	if bvx != bvy {
		goto vj
	}
	bvA = m.G5
	bvB = m.Env.PyDict_SetItem(m, c, ajR, bvA)
	a = m.M
	ajS = bvB
vk:
	if 0 <= ajS {
		goto vl
	}
	Y = 1554
	goto g
vj:
	bvC = m.G5
	bvD = m.Env.PyObject_SetItem(m, c, ajR, bvC)
	a = m.M
	ajS = bvD
	goto vk
vl:
	bvE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bvF = m.G9
	bvG = m.G1
	ajT = *(*int32)(unsafe.Add(a, uint32(bvG)+uint32(_consts[295])))
	if bvE != bvF {
		goto vm
	}
	bvH = m.G26
	bvI = m.Env.PyDict_SetItem(m, c, ajT, bvH)
	a = m.M
	ajU = bvI
vn:
	if 0 <= ajU {
		goto vo
	}
	Y = 1555
	goto g
vm:
	bvJ = m.G26
	bvK = m.Env.PyObject_SetItem(m, c, ajT, bvJ)
	a = m.M
	ajU = bvK
	goto vn
vo:
	bvL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bvM = m.G9
	bvN = m.G1
	ajV = *(*int32)(unsafe.Add(a, uint32(bvN)+uint32(_consts[296])))
	if bvL != bvM {
		goto vp
	}
	bvO = m.G14
	bvP = m.Env.PyDict_SetItem(m, c, ajV, bvO)
	a = m.M
	ajW = bvP
vq:
	if 0 <= ajW {
		goto vr
	}
	Y = 1556
	goto g
vp:
	bvQ = m.G14
	bvR = m.Env.PyObject_SetItem(m, c, ajV, bvQ)
	a = m.M
	ajW = bvR
	goto vq
vr:
	bvS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bvT = m.G9
	bvU = m.G1
	ajX = *(*int32)(unsafe.Add(a, uint32(bvU)+uint32(_consts[297])))
	if bvS != bvT {
		goto vs
	}
	bvV = m.G14
	bvW = m.Env.PyDict_SetItem(m, c, ajX, bvV)
	a = m.M
	ajY = bvW
vt:
	if 0 <= ajY {
		goto vu
	}
	Y = 1557
	goto g
vs:
	bvX = m.G14
	bvY = m.Env.PyObject_SetItem(m, c, ajX, bvX)
	a = m.M
	ajY = bvY
	goto vt
vu:
	bvZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv0 = m.G9
	bv1 = m.G1
	ajZ = *(*int32)(unsafe.Add(a, uint32(bv1)+uint32(_consts[298])))
	if bvZ != bv0 {
		goto vv
	}
	bv2 = m.G14
	bv3 = m.Env.PyDict_SetItem(m, c, ajZ, bv2)
	a = m.M
	aj0 = bv3
vw:
	if 0 <= aj0 {
		goto vx
	}
	Y = 1558
	goto g
vv:
	bv4 = m.G14
	bv5 = m.Env.PyObject_SetItem(m, c, ajZ, bv4)
	a = m.M
	aj0 = bv5
	goto vw
vx:
	bv6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv7 = m.G9
	bv8 = m.G1
	aj1 = *(*int32)(unsafe.Add(a, uint32(bv8)+uint32(_consts[390])))
	if bv6 != bv7 {
		goto vy
	}
	bv9 = m.G26
	bwa = m.Env.PyDict_SetItem(m, c, aj1, bv9)
	a = m.M
	aj2 = bwa
vz:
	if 0 <= aj2 {
		goto vA
	}
	Y = 1559
	goto g
vy:
	bwb = m.G26
	bwc = m.Env.PyObject_SetItem(m, c, aj1, bwb)
	a = m.M
	aj2 = bwc
	goto vz
vA:
	bwd = m.G1
	bwe = *(*int32)(unsafe.Add(a, uint32(bwd)+uint32(_consts[61])))
	lY = Fn6204(m, bwe)
	a = m.M
	if lY == 0 {
		gu = 1560
		gv = c
		goto ad
	}
	F1 = 0
	vp = m.G1
	bwf = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[477])))
	bwg = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[189])))
	bwh = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[1])))
	bwi = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[478])))
	lZ = Fn6209(m, vp+797856, F1, bwf, F1, bwg, bwh, bwi)
	a = m.M
	if lZ == 0 {
		sT = 1561
		sU = c
		sV = lY
		sW = F1
		goto aD
	}
	bwj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lZ
	aj3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj3
	bwk = m.G1
	l1 = *(*int32)(unsafe.Add(a, uint32(bwk)+uint32(_consts[447])))
	if l1 != 0 {
		goto vB
	}
	akc = lY
	akd = lZ
vC:
	sN = 1560
	sO = aj3
	sP = c
	sQ = akc
	sR = akd
	goto aF
vD:
	bwl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bwm = m.G9
	bwn = m.G1
	ake = *(*int32)(unsafe.Add(a, uint32(bwn)+uint32(_consts[290])))
	if bwl != bwm {
		goto vE
	}
	bwo = m.Env.PyDict_SetItem(m, c, ake, l2)
	a = m.M
	akf = bwo
vF:
	if 0 <= akf {
		goto vG
	}
	F2 = 0
	a0 = F2
	a1 = 1560
	a2 = F2
	a3 = F2
	a4 = l2
	a5 = c
	goto D
vB:
	aj4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aj4 {
		goto vH
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj4 + 1
vH:
	l2 = m.Env.PyObject_Vectorcall(m, lY, b+52, int32(-2147483648), l1)
	a = m.M
	aj5 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	if 1073741823 < aj5 {
		goto md
	}
	aj6 = aj5 + -1
	*(*int32)(unsafe.Add(a, uint32(lZ))) = aj6
	if aj6 != 0 {
		goto md
	}
	m.Env.X_Py_Dealloc(m, lZ)
	a = m.M
md:
	aj7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aj7 {
		goto me
	}
	aj8 = aj7 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj8
	if aj8 != 0 {
		goto me
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
me:
	aj9 = *(*int32)(unsafe.Add(a, uint32(lY)))
	if 1073741823 < aj9 {
		goto mf
	}
	aka = aj9 + -1
	*(*int32)(unsafe.Add(a, uint32(lY))) = aka
	if aka != 0 {
		goto mf
	}
	m.Env.X_Py_Dealloc(m, lY)
	a = m.M
mf:
	if l2 != 0 {
		goto vD
	}
	akb = 0
	akc = akb
	akd = akb
	goto vC
vE:
	bwp = m.Env.PyObject_SetItem(m, c, ake, l2)
	a = m.M
	akf = bwp
	goto vF
vG:
	akg = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < akg {
		goto mg
	}
	akh = akg + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = akh
	if akh != 0 {
		goto mg
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
mg:
	bwq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bwr = m.G9
	bws = m.G1
	aki = *(*int32)(unsafe.Add(a, uint32(bws)+uint32(_consts[299])))
	if bwq != bwr {
		goto vI
	}
	bwt = m.G5
	bwu = m.Env.PyDict_SetItem(m, c, aki, bwt)
	a = m.M
	akj = bwu
vJ:
	if 0 <= akj {
		goto vK
	}
	Y = 1563
	goto g
vI:
	bwv = m.G5
	bww = m.Env.PyObject_SetItem(m, c, aki, bwv)
	a = m.M
	akj = bww
	goto vJ
vK:
	bwx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bwy = m.G9
	bwz = m.G1
	akk = *(*int32)(unsafe.Add(a, uint32(bwz)+uint32(_consts[391])))
	if bwx != bwy {
		goto vL
	}
	bwA = m.G5
	bwB = m.Env.PyDict_SetItem(m, c, akk, bwA)
	a = m.M
	akl = bwB
vM:
	if 0 <= akl {
		goto vN
	}
	Y = 1564
	goto g
vL:
	bwC = m.G5
	bwD = m.Env.PyObject_SetItem(m, c, akk, bwC)
	a = m.M
	akl = bwD
	goto vM
vN:
	bwE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bwF = m.G9
	bwG = m.G1
	akm = *(*int32)(unsafe.Add(a, uint32(bwG)+uint32(_consts[393])))
	if bwE != bwF {
		goto vO
	}
	bwH = m.G5
	bwI = m.Env.PyDict_SetItem(m, c, akm, bwH)
	a = m.M
	akn = bwI
vP:
	if 0 <= akn {
		goto vQ
	}
	Y = 1565
	goto g
vO:
	bwJ = m.G5
	bwK = m.Env.PyObject_SetItem(m, c, akm, bwJ)
	a = m.M
	akn = bwK
	goto vP
vQ:
	F3 = 1566
	bwL = m.G1
	bwM = *(*int32)(unsafe.Add(a, uint32(bwL)+uint32(_consts[61])))
	l3 = Fn6204(m, bwM)
	a = m.M
	if l3 == 0 {
		gu = F3
		gv = c
		goto ad
	}
	vq = m.G1
	ako = 0
	bwN = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[477])))
	bwO = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[189])))
	bwP = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[1])))
	bwQ = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[479])))
	l4 = Fn6209(m, vq+797872, ako, bwN, ako, bwO, bwP, bwQ)
	a = m.M
	if l4 == 0 {
		vr = 0
		n1 = vr
		n2 = 1567
		n3 = l3
		n4 = vr
		n5 = vr
		n6 = vr
		n7 = vr
		n8 = c
		goto as
	}
	bwR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l4
	akp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = akp
	bwS = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(bwS)+uint32(_consts[447])))
	if l5 != 0 {
		goto vR
	}
	aky = l3
	akz = l4
vS:
	vs = 0
	e = vs
	d = b
	o = F3
	p = E
	f = aky
	g = vs
	h = vs
	i = akp
	j = vs
	k = c
	l = akz
	n = vs
	goto a
vT:
	bwT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bwU = m.G9
	bwV = m.G1
	akA = *(*int32)(unsafe.Add(a, uint32(bwV)+uint32(_consts[395])))
	if bwT != bwU {
		goto vU
	}
	bwW = m.Env.PyDict_SetItem(m, c, akA, l6)
	a = m.M
	akB = bwW
vV:
	if 0 <= akB {
		goto vW
	}
	F4 = 0
	a0 = F4
	a1 = F3
	a2 = F4
	a3 = F4
	a4 = l6
	a5 = c
	goto D
vR:
	akq = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < akq {
		goto vX
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = akq + 1
vX:
	l6 = m.Env.PyObject_Vectorcall(m, l3, b+52, int32(-2147483648), l5)
	a = m.M
	akr = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < akr {
		goto mh
	}
	aks = akr + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = aks
	if aks != 0 {
		goto mh
	}
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
mh:
	akt = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < akt {
		goto mi
	}
	aku = akt + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = aku
	if aku != 0 {
		goto mi
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
mi:
	akv = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < akv {
		goto mj
	}
	akw = akv + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = akw
	if akw != 0 {
		goto mj
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
mj:
	if l6 != 0 {
		goto vT
	}
	akx = 0
	aky = akx
	akz = akx
	goto vS
vU:
	bwX = m.Env.PyObject_SetItem(m, c, akA, l6)
	a = m.M
	akB = bwX
	goto vV
vW:
	akC = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < akC {
		goto mk
	}
	akD = akC + -1
	*(*int32)(unsafe.Add(a, uint32(l6))) = akD
	if akD != 0 {
		goto mk
	}
	m.Env.X_Py_Dealloc(m, l6)
	a = m.M
mk:
	F5 = 1569
	bwY = m.G1
	bwZ = *(*int32)(unsafe.Add(a, uint32(bwY)+uint32(_consts[61])))
	l7 = Fn6204(m, bwZ)
	a = m.M
	if l7 == 0 {
		Y = F5
		goto g
	}
	vt = m.G1
	akE = 0
	bw0 = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[477])))
	bw1 = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[189])))
	bw2 = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[1])))
	bw3 = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[480])))
	l8 = Fn6209(m, vt+797888, akE, bw0, akE, bw1, bw2, bw3)
	a = m.M
	if l8 == 0 {
		l9 = 0
		e = l9
		d = b
		o = 1570
		p = E
		f = l9
		g = l9
		h = l9
		i = l9
		j = l9
		k = c
		l = l9
		n = l7
		goto a
	}
	bw4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l8
	akF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = akF
	bw5 = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(bw5)+uint32(_consts[447])))
	if ma != 0 {
		goto vY
	}
	akO = l8
	akP = l7
vZ:
	vu = 0
	e = vu
	d = b
	o = F5
	p = E
	f = vu
	g = vu
	h = vu
	i = akF
	j = vu
	k = c
	l = akO
	n = akP
	goto a
v0:
	bw6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw7 = m.G9
	bw8 = m.G1
	akQ = *(*int32)(unsafe.Add(a, uint32(bw8)+uint32(_consts[302])))
	if bw6 != bw7 {
		goto v1
	}
	bw9 = m.Env.PyDict_SetItem(m, c, akQ, mb)
	a = m.M
	akR = bw9
v2:
	if 0 <= akR {
		goto v3
	}
	F6 = 0
	a0 = F6
	a1 = F5
	a2 = F6
	a3 = F6
	a4 = mb
	a5 = c
	goto D
vY:
	akG = *(*int32)(unsafe.Add(a, uint32(ma)))
	if 1073741823 < akG {
		goto v4
	}
	*(*int32)(unsafe.Add(a, uint32(ma))) = akG + 1
v4:
	mb = m.Env.PyObject_Vectorcall(m, l7, b+52, int32(-2147483648), ma)
	a = m.M
	akH = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 1073741823 < akH {
		goto ml
	}
	akI = akH + -1
	*(*int32)(unsafe.Add(a, uint32(l8))) = akI
	if akI != 0 {
		goto ml
	}
	m.Env.X_Py_Dealloc(m, l8)
	a = m.M
ml:
	akJ = *(*int32)(unsafe.Add(a, uint32(ma)))
	if 1073741823 < akJ {
		goto mm
	}
	akK = akJ + -1
	*(*int32)(unsafe.Add(a, uint32(ma))) = akK
	if akK != 0 {
		goto mm
	}
	m.Env.X_Py_Dealloc(m, ma)
	a = m.M
mm:
	akL = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < akL {
		goto mn
	}
	akM = akL + -1
	*(*int32)(unsafe.Add(a, uint32(l7))) = akM
	if akM != 0 {
		goto mn
	}
	m.Env.X_Py_Dealloc(m, l7)
	a = m.M
mn:
	if mb != 0 {
		goto v0
	}
	akN = 0
	akO = akN
	akP = akN
	goto vZ
v1:
	bxa = m.Env.PyObject_SetItem(m, c, akQ, mb)
	a = m.M
	akR = bxa
	goto v2
v3:
	akS = *(*int32)(unsafe.Add(a, uint32(mb)))
	if 1073741823 < akS {
		goto mo
	}
	akT = akS + -1
	*(*int32)(unsafe.Add(a, uint32(mb))) = akT
	if akT != 0 {
		goto mo
	}
	m.Env.X_Py_Dealloc(m, mb)
	a = m.M
mo:
	bxb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bxc = m.G9
	bxd = m.G1
	akU = *(*int32)(unsafe.Add(a, uint32(bxd)+uint32(_consts[397])))
	if bxb != bxc {
		goto v5
	}
	bxe = m.G5
	bxf = m.Env.PyDict_SetItem(m, c, akU, bxe)
	a = m.M
	akV = bxf
v6:
	if 0 <= akV {
		goto v7
	}
	Y = 1572
	goto g
v5:
	bxg = m.G5
	bxh = m.Env.PyObject_SetItem(m, c, akU, bxg)
	a = m.M
	akV = bxh
	goto v6
v7:
	bxi = m.G1
	bxj = *(*int32)(unsafe.Add(a, uint32(bxi)+uint32(_consts[61])))
	qS = Fn6204(m, bxj)
	a = m.M
	if qS == 0 {
		gu = 1573
		gv = c
		goto ad
	}
	bxk = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bxk
	F7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F7
	bxl = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(bxl)+uint32(_consts[447])))
	if mc == F7 {
		ak1 = qS
		goto v8
	}
	akW = *(*int32)(unsafe.Add(a, uint32(mc)))
	if 1073741823 < akW {
		goto v9
	}
	*(*int32)(unsafe.Add(a, uint32(mc))) = akW + 1
v9:
	md = m.Env.PyObject_Vectorcall(m, qS, b+52, int32(-2147483648), mc)
	a = m.M
	akX = *(*int32)(unsafe.Add(a, uint32(mc)))
	if 1073741823 < akX {
		goto mp
	}
	akY = akX + -1
	*(*int32)(unsafe.Add(a, uint32(mc))) = akY
	if akY != 0 {
		goto mp
	}
	m.Env.X_Py_Dealloc(m, mc)
	a = m.M
mp:
	akZ = *(*int32)(unsafe.Add(a, uint32(qS)))
	if 1073741823 < akZ {
		goto mq
	}
	ak0 = akZ + -1
	*(*int32)(unsafe.Add(a, uint32(qS))) = ak0
	if ak0 != 0 {
		goto mq
	}
	m.Env.X_Py_Dealloc(m, qS)
	a = m.M
mq:
	if md != 0 {
		goto wa
	}
	ak1 = 0
v8:
	sN = 1573
	sO = 0
	sP = c
	sQ = ak1
	sR = F7
	goto aF
wa:
	bxm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bxn = m.G9
	bxo = m.G1
	ak2 = *(*int32)(unsafe.Add(a, uint32(bxo)+uint32(_consts[398])))
	if bxm != bxn {
		goto wb
	}
	bxp = m.Env.PyDict_SetItem(m, c, ak2, md)
	a = m.M
	ak3 = bxp
wc:
	if 0 <= ak3 {
		goto wd
	}
	F8 = 0
	a0 = F8
	a1 = 1573
	a2 = F8
	a3 = F8
	a4 = md
	a5 = c
	goto D
wb:
	bxq = m.Env.PyObject_SetItem(m, c, ak2, md)
	a = m.M
	ak3 = bxq
	goto wc
wd:
	ak4 = *(*int32)(unsafe.Add(a, uint32(md)))
	if 1073741823 < ak4 {
		goto mr
	}
	ak5 = ak4 + -1
	*(*int32)(unsafe.Add(a, uint32(md))) = ak5
	if ak5 != 0 {
		goto mr
	}
	m.Env.X_Py_Dealloc(m, md)
	a = m.M
mr:
	BA = 1574
	bxr = m.G1
	bxs = *(*int32)(unsafe.Add(a, uint32(bxr)+uint32(_consts[61])))
	qT = Fn6204(m, bxs)
	a = m.M
	if qT == 0 {
		Y = BA
		goto g
	}
	bxt = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bxt
	F9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F9
	bxu = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(bxu)+uint32(_consts[447])))
	if me == 0 {
		zR = 0
		zS = BA
		zT = F9
		zU = c
		zV = qT
		goto a0
	}
	ak6 = *(*int32)(unsafe.Add(a, uint32(me)))
	if 1073741823 < ak6 {
		goto we
	}
	*(*int32)(unsafe.Add(a, uint32(me))) = ak6 + 1
we:
	mf = m.Env.PyObject_Vectorcall(m, qT, b+52, int32(-2147483648), me)
	a = m.M
	ak7 = *(*int32)(unsafe.Add(a, uint32(me)))
	if 1073741823 < ak7 {
		goto ms
	}
	ak8 = ak7 + -1
	*(*int32)(unsafe.Add(a, uint32(me))) = ak8
	if ak8 != 0 {
		goto ms
	}
	m.Env.X_Py_Dealloc(m, me)
	a = m.M
ms:
	ak9 = *(*int32)(unsafe.Add(a, uint32(qT)))
	if 1073741823 < ak9 {
		goto mt
	}
	ala = ak9 + -1
	*(*int32)(unsafe.Add(a, uint32(qT))) = ala
	if ala != 0 {
		goto mt
	}
	m.Env.X_Py_Dealloc(m, qT)
	a = m.M
mt:
	if mf == 0 {
		aNS = BA
		aNT = F9
		goto gR
	}
	bxv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bxw = m.G9
	bxx = m.G1
	alb = *(*int32)(unsafe.Add(a, uint32(bxx)+uint32(_consts[400])))
	if bxv != bxw {
		goto wf
	}
	bxy = m.Env.PyDict_SetItem(m, c, alb, mf)
	a = m.M
	alc = bxy
wg:
	if 0 <= alc {
		goto wh
	}
	Ga = 0
	a0 = Ga
	a1 = BA
	a2 = Ga
	a3 = Ga
	a4 = mf
	a5 = c
	goto D
wf:
	bxz = m.Env.PyObject_SetItem(m, c, alb, mf)
	a = m.M
	alc = bxz
	goto wg
wh:
	ald = *(*int32)(unsafe.Add(a, uint32(mf)))
	if 1073741823 < ald {
		goto mu
	}
	ale = ald + -1
	*(*int32)(unsafe.Add(a, uint32(mf))) = ale
	if ale != 0 {
		goto mu
	}
	m.Env.X_Py_Dealloc(m, mf)
	a = m.M
mu:
	bxA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bxB = m.G9
	alf = m.G1
	alg = *(*int32)(unsafe.Add(a, uint32(alf)+uint32(_consts[446])))
	alh = *(*int32)(unsafe.Add(a, uint32(alf)+uint32(_consts[318])))
	if bxA != bxB {
		goto wi
	}
	bxC = m.Env.PyDict_SetItem(m, c, alh, alg)
	a = m.M
	ali = bxC
wj:
	if 0 <= ali {
		goto wk
	}
	Y = 1575
	goto g
wi:
	bxD = m.Env.PyObject_SetItem(m, c, alh, alg)
	a = m.M
	ali = bxD
	goto wj
wk:
	bxE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bxF = m.G9
	bxG = m.G1
	alj = *(*int32)(unsafe.Add(a, uint32(bxG)+uint32(_consts[402])))
	if bxE != bxF {
		goto wl
	}
	bxH = m.G5
	bxI = m.Env.PyDict_SetItem(m, c, alj, bxH)
	a = m.M
	alk = bxI
wm:
	if 0 <= alk {
		goto wn
	}
	Y = 1576
	goto g
wl:
	bxJ = m.G5
	bxK = m.Env.PyObject_SetItem(m, c, alj, bxJ)
	a = m.M
	alk = bxK
	goto wm
wn:
	bxL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bxM = m.G9
	all = m.G1
	alm = *(*int32)(unsafe.Add(a, uint32(all)+uint32(_consts[446])))
	aln = *(*int32)(unsafe.Add(a, uint32(all)+uint32(_consts[403])))
	if bxL != bxM {
		goto wo
	}
	bxN = m.Env.PyDict_SetItem(m, c, aln, alm)
	a = m.M
	alo = bxN
wp:
	if 0 <= alo {
		goto wq
	}
	Y = 1577
	goto g
wo:
	bxO = m.Env.PyObject_SetItem(m, c, aln, alm)
	a = m.M
	alo = bxO
	goto wp
wq:
	BB = 1578
	bxP = m.G1
	bxQ = *(*int32)(unsafe.Add(a, uint32(bxP)+uint32(_consts[61])))
	qU = Fn6204(m, bxQ)
	a = m.M
	if qU == 0 {
		gu = BB
		gv = c
		goto ad
	}
	bxR = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bxR
	Gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Gb
	bxS = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(bxS)+uint32(_consts[447])))
	if mg == 0 {
		CI = BB
		CJ = Gb
		CK = qU
		goto bC
	}
	alp = *(*int32)(unsafe.Add(a, uint32(mg)))
	if 1073741823 < alp {
		goto wr
	}
	*(*int32)(unsafe.Add(a, uint32(mg))) = alp + 1
wr:
	mh = m.Env.PyObject_Vectorcall(m, qU, b+52, int32(-2147483648), mg)
	a = m.M
	alq = *(*int32)(unsafe.Add(a, uint32(mg)))
	if 1073741823 < alq {
		goto mv
	}
	alr = alq + -1
	*(*int32)(unsafe.Add(a, uint32(mg))) = alr
	if alr != 0 {
		goto mv
	}
	m.Env.X_Py_Dealloc(m, mg)
	a = m.M
mv:
	als = *(*int32)(unsafe.Add(a, uint32(qU)))
	if 1073741823 < als {
		goto mw
	}
	alt = als + -1
	*(*int32)(unsafe.Add(a, uint32(qU))) = alt
	if alt != 0 {
		goto mw
	}
	m.Env.X_Py_Dealloc(m, qU)
	a = m.M
mw:
	if mh == 0 {
		IT = BB
		IU = Gb
		goto cz
	}
	bxT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bxU = m.G9
	bxV = m.G1
	alu = *(*int32)(unsafe.Add(a, uint32(bxV)+uint32(_consts[404])))
	if bxT != bxU {
		goto ws
	}
	bxW = m.Env.PyDict_SetItem(m, c, alu, mh)
	a = m.M
	alv = bxW
wt:
	if 0 <= alv {
		goto wu
	}
	Gc = 0
	a0 = Gc
	a1 = BB
	a2 = Gc
	a3 = Gc
	a4 = mh
	a5 = c
	goto D
ws:
	bxX = m.Env.PyObject_SetItem(m, c, alu, mh)
	a = m.M
	alv = bxX
	goto wt
wu:
	alw = *(*int32)(unsafe.Add(a, uint32(mh)))
	if 1073741823 < alw {
		goto mx
	}
	alx = alw + -1
	*(*int32)(unsafe.Add(a, uint32(mh))) = alx
	if alx != 0 {
		goto mx
	}
	m.Env.X_Py_Dealloc(m, mh)
	a = m.M
mx:
	bxY = m.G1
	bxZ = *(*int32)(unsafe.Add(a, uint32(bxY)+uint32(_consts[61])))
	qV = Fn6204(m, bxZ)
	a = m.M
	if qV == 0 {
		Y = 1579
		goto g
	}
	bx0 = m.G44
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bx0
	Gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Gd
	bx1 = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(bx1)+uint32(_consts[447])))
	if mi == Gd {
		alD = qV
		goto wv
	}
	aly = *(*int32)(unsafe.Add(a, uint32(mi)))
	if 1073741823 < aly {
		goto ww
	}
	*(*int32)(unsafe.Add(a, uint32(mi))) = aly + 1
ww:
	mj = m.Env.PyObject_Vectorcall(m, qV, b+52, int32(-2147483648), mi)
	a = m.M
	alz = *(*int32)(unsafe.Add(a, uint32(mi)))
	if 1073741823 < alz {
		goto my
	}
	alA = alz + -1
	*(*int32)(unsafe.Add(a, uint32(mi))) = alA
	if alA != 0 {
		goto my
	}
	m.Env.X_Py_Dealloc(m, mi)
	a = m.M
my:
	alB = *(*int32)(unsafe.Add(a, uint32(qV)))
	if 1073741823 < alB {
		goto mz
	}
	alC = alB + -1
	*(*int32)(unsafe.Add(a, uint32(qV))) = alC
	if alC != 0 {
		goto mz
	}
	m.Env.X_Py_Dealloc(m, qV)
	a = m.M
mz:
	if mj != 0 {
		goto wx
	}
	alD = 0
wv:
	sN = 1579
	sO = 0
	sP = c
	sQ = alD
	sR = Gd
	goto aF
wx:
	bx2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx3 = m.G9
	bx4 = m.G1
	alE = *(*int32)(unsafe.Add(a, uint32(bx4)+uint32(_consts[405])))
	if bx2 != bx3 {
		goto wy
	}
	bx5 = m.Env.PyDict_SetItem(m, c, alE, mj)
	a = m.M
	alF = bx5
wz:
	if 0 <= alF {
		goto wA
	}
	Ge = 0
	a0 = Ge
	a1 = 1579
	a2 = Ge
	a3 = Ge
	a4 = mj
	a5 = c
	goto D
wy:
	bx6 = m.Env.PyObject_SetItem(m, c, alE, mj)
	a = m.M
	alF = bx6
	goto wz
wA:
	alG = *(*int32)(unsafe.Add(a, uint32(mj)))
	if 1073741823 < alG {
		goto mA
	}
	alH = alG + -1
	*(*int32)(unsafe.Add(a, uint32(mj))) = alH
	if alH != 0 {
		goto mA
	}
	m.Env.X_Py_Dealloc(m, mj)
	a = m.M
mA:
	bx7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx8 = m.G9
	alI = m.G1
	alJ = *(*int32)(unsafe.Add(a, uint32(alI)+uint32(_consts[446])))
	alK = *(*int32)(unsafe.Add(a, uint32(alI)+uint32(_consts[407])))
	if bx7 != bx8 {
		goto wB
	}
	bx9 = m.Env.PyDict_SetItem(m, c, alK, alJ)
	a = m.M
	alL = bx9
wC:
	if 0 <= alL {
		goto wD
	}
	Y = 1580
	goto g
wB:
	bya = m.Env.PyObject_SetItem(m, c, alK, alJ)
	a = m.M
	alL = bya
	goto wC
wD:
	byb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	byc = m.G9
	byd = m.G1
	alM = *(*int32)(unsafe.Add(a, uint32(byd)+uint32(_consts[284])))
	if byb != byc {
		goto wE
	}
	bye = m.G5
	byf = m.Env.PyDict_SetItem(m, c, alM, bye)
	a = m.M
	alN = byf
wF:
	if 0 <= alN {
		goto wG
	}
	Y = 1581
	goto g
wE:
	byg = m.G5
	byh = m.Env.PyObject_SetItem(m, c, alM, byg)
	a = m.M
	alN = byh
	goto wF
wG:
	byi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	byj = m.G9
	byk = m.G1
	alO = *(*int32)(unsafe.Add(a, uint32(byk)+uint32(_consts[292])))
	if byi != byj {
		goto wH
	}
	byl = m.G5
	bym = m.Env.PyDict_SetItem(m, c, alO, byl)
	a = m.M
	alP = bym
wI:
	if 0 <= alP {
		goto wJ
	}
	Y = 1582
	goto g
wH:
	byn = m.G5
	byo = m.Env.PyObject_SetItem(m, c, alO, byn)
	a = m.M
	alP = byo
	goto wI
wJ:
	byp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	byq = m.G9
	byr = m.G1
	alQ = *(*int32)(unsafe.Add(a, uint32(byr)+uint32(_consts[304])))
	if byp != byq {
		goto wK
	}
	bys = m.G5
	byt = m.Env.PyDict_SetItem(m, c, alQ, bys)
	a = m.M
	alR = byt
wL:
	if 0 <= alR {
		goto wM
	}
	Y = 1583
	goto g
wK:
	byu = m.G5
	byv = m.Env.PyObject_SetItem(m, c, alQ, byu)
	a = m.M
	alR = byv
	goto wL
wM:
	BC = 1584
	byw = m.G1
	byx = *(*int32)(unsafe.Add(a, uint32(byw)+uint32(_consts[61])))
	qW = Fn6204(m, byx)
	a = m.M
	if qW == 0 {
		gu = BC
		gv = c
		goto ad
	}
	byy = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = byy
	Gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Gf
	byz = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(byz)+uint32(_consts[447])))
	if mk == 0 {
		zR = 0
		zS = BC
		zT = Gf
		zU = c
		zV = qW
		goto a0
	}
	alS = *(*int32)(unsafe.Add(a, uint32(mk)))
	if 1073741823 < alS {
		goto wN
	}
	*(*int32)(unsafe.Add(a, uint32(mk))) = alS + 1
wN:
	ml = m.Env.PyObject_Vectorcall(m, qW, b+52, int32(-2147483648), mk)
	a = m.M
	alT = *(*int32)(unsafe.Add(a, uint32(mk)))
	if 1073741823 < alT {
		goto mB
	}
	alU = alT + -1
	*(*int32)(unsafe.Add(a, uint32(mk))) = alU
	if alU != 0 {
		goto mB
	}
	m.Env.X_Py_Dealloc(m, mk)
	a = m.M
mB:
	alV = *(*int32)(unsafe.Add(a, uint32(qW)))
	if 1073741823 < alV {
		goto mC
	}
	alW = alV + -1
	*(*int32)(unsafe.Add(a, uint32(qW))) = alW
	if alW != 0 {
		goto mC
	}
	m.Env.X_Py_Dealloc(m, qW)
	a = m.M
mC:
	if ml == 0 {
		aNS = BC
		aNT = Gf
		goto gR
	}
	byA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	byB = m.G9
	byC = m.G1
	alX = *(*int32)(unsafe.Add(a, uint32(byC)+uint32(_consts[319])))
	if byA != byB {
		goto wO
	}
	byD = m.Env.PyDict_SetItem(m, c, alX, ml)
	a = m.M
	alY = byD
wP:
	if 0 <= alY {
		goto wQ
	}
	Gg = 0
	a0 = Gg
	a1 = BC
	a2 = Gg
	a3 = Gg
	a4 = ml
	a5 = c
	goto D
wO:
	byE = m.Env.PyObject_SetItem(m, c, alX, ml)
	a = m.M
	alY = byE
	goto wP
wQ:
	alZ = *(*int32)(unsafe.Add(a, uint32(ml)))
	if 1073741823 < alZ {
		goto mD
	}
	al0 = alZ + -1
	*(*int32)(unsafe.Add(a, uint32(ml))) = al0
	if al0 != 0 {
		goto mD
	}
	m.Env.X_Py_Dealloc(m, ml)
	a = m.M
mD:
	byF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	byG = m.G9
	al1 = m.G1
	al2 = *(*int32)(unsafe.Add(a, uint32(al1)+uint32(_consts[446])))
	al3 = *(*int32)(unsafe.Add(a, uint32(al1)+uint32(_consts[409])))
	if byF != byG {
		goto wR
	}
	byH = m.Env.PyDict_SetItem(m, c, al3, al2)
	a = m.M
	al4 = byH
wS:
	if 0 <= al4 {
		goto wT
	}
	Y = 1585
	goto g
wR:
	byI = m.Env.PyObject_SetItem(m, c, al3, al2)
	a = m.M
	al4 = byI
	goto wS
wT:
	BD = 1586
	byJ = m.G1
	byK = *(*int32)(unsafe.Add(a, uint32(byJ)+uint32(_consts[61])))
	qX = Fn6204(m, byK)
	a = m.M
	if qX == 0 {
		gu = BD
		gv = c
		goto ad
	}
	byL = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = byL
	Gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Gh
	byM = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(byM)+uint32(_consts[447])))
	if mm == 0 {
		CI = BD
		CJ = Gh
		CK = qX
		goto bC
	}
	al5 = *(*int32)(unsafe.Add(a, uint32(mm)))
	if 1073741823 < al5 {
		goto wU
	}
	*(*int32)(unsafe.Add(a, uint32(mm))) = al5 + 1
wU:
	mn = m.Env.PyObject_Vectorcall(m, qX, b+52, int32(-2147483648), mm)
	a = m.M
	al6 = *(*int32)(unsafe.Add(a, uint32(mm)))
	if 1073741823 < al6 {
		goto mE
	}
	al7 = al6 + -1
	*(*int32)(unsafe.Add(a, uint32(mm))) = al7
	if al7 != 0 {
		goto mE
	}
	m.Env.X_Py_Dealloc(m, mm)
	a = m.M
mE:
	al8 = *(*int32)(unsafe.Add(a, uint32(qX)))
	if 1073741823 < al8 {
		goto mF
	}
	al9 = al8 + -1
	*(*int32)(unsafe.Add(a, uint32(qX))) = al9
	if al9 != 0 {
		goto mF
	}
	m.Env.X_Py_Dealloc(m, qX)
	a = m.M
mF:
	if mn == 0 {
		IT = BD
		IU = Gh
		goto cz
	}
	byN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	byO = m.G9
	byP = m.G1
	ama = *(*int32)(unsafe.Add(a, uint32(byP)+uint32(_consts[410])))
	if byN != byO {
		goto wV
	}
	byQ = m.Env.PyDict_SetItem(m, c, ama, mn)
	a = m.M
	amb = byQ
wW:
	if 0 <= amb {
		goto wX
	}
	Gi = 0
	a0 = Gi
	a1 = BD
	a2 = Gi
	a3 = Gi
	a4 = mn
	a5 = c
	goto D
wV:
	byR = m.Env.PyObject_SetItem(m, c, ama, mn)
	a = m.M
	amb = byR
	goto wW
wX:
	amc = *(*int32)(unsafe.Add(a, uint32(mn)))
	if 1073741823 < amc {
		goto mG
	}
	amd = amc + -1
	*(*int32)(unsafe.Add(a, uint32(mn))) = amd
	if amd != 0 {
		goto mG
	}
	m.Env.X_Py_Dealloc(m, mn)
	a = m.M
mG:
	byS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	byT = m.G9
	byU = m.G1
	ame = *(*int32)(unsafe.Add(a, uint32(byU)+uint32(_consts[279])))
	if byS != byT {
		goto wY
	}
	byV = m.G5
	byW = m.Env.PyDict_SetItem(m, c, ame, byV)
	a = m.M
	amf = byW
wZ:
	if 0 <= amf {
		goto w0
	}
	Y = 1587
	goto g
wY:
	byX = m.G5
	byY = m.Env.PyObject_SetItem(m, c, ame, byX)
	a = m.M
	amf = byY
	goto wZ
w0:
	byZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by0 = m.G9
	by1 = m.G1
	amg = *(*int32)(unsafe.Add(a, uint32(by1)+uint32(_consts[412])))
	if byZ != by0 {
		goto w1
	}
	by2 = m.G14
	by3 = m.Env.PyDict_SetItem(m, c, amg, by2)
	a = m.M
	amh = by3
w2:
	if 0 <= amh {
		goto w3
	}
	Y = 1588
	goto g
w1:
	by4 = m.G14
	by5 = m.Env.PyObject_SetItem(m, c, amg, by4)
	a = m.M
	amh = by5
	goto w2
w3:
	by6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by7 = m.G9
	by8 = m.G1
	ami = *(*int32)(unsafe.Add(a, uint32(by8)+uint32(_consts[289])))
	if by6 != by7 {
		goto w4
	}
	by9 = m.G5
	bza = m.Env.PyDict_SetItem(m, c, ami, by9)
	a = m.M
	amj = bza
w5:
	if 0 <= amj {
		goto w6
	}
	Y = 1589
	goto g
w4:
	bzb = m.G5
	bzc = m.Env.PyObject_SetItem(m, c, ami, bzb)
	a = m.M
	amj = bzc
	goto w5
w6:
	bzd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bze = m.G9
	bzf = m.G1
	amk = *(*int32)(unsafe.Add(a, uint32(bzf)+uint32(_consts[413])))
	if bzd != bze {
		goto w7
	}
	bzg = m.G14
	bzh = m.Env.PyDict_SetItem(m, c, amk, bzg)
	a = m.M
	aml = bzh
w8:
	if 0 <= aml {
		goto w9
	}
	Y = 1590
	goto g
w7:
	bzi = m.G14
	bzj = m.Env.PyObject_SetItem(m, c, amk, bzi)
	a = m.M
	aml = bzj
	goto w8
w9:
	bzk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bzl = m.G9
	bzm = m.G1
	amm = *(*int32)(unsafe.Add(a, uint32(bzm)+uint32(_consts[305])))
	if bzk != bzl {
		goto xa
	}
	bzn = m.G14
	bzo = m.Env.PyDict_SetItem(m, c, amm, bzn)
	a = m.M
	amn = bzo
xb:
	if 0 <= amn {
		goto xc
	}
	Y = 1591
	goto g
xa:
	bzp = m.G14
	bzq = m.Env.PyObject_SetItem(m, c, amm, bzp)
	a = m.M
	amn = bzq
	goto xb
xc:
	dL = m.Env.PyDict_New(m)
	a = m.M
	if dL == 0 {
		gu = 1593
		gv = c
		goto ad
	}
	bzr = m.G1
	bzs = *(*int32)(unsafe.Add(a, uint32(bzr)+uint32(_consts[417])))
	bzt = m.G5
	bzu = m.Env.PyDict_SetItem(m, dL, bzs, bzt)
	a = m.M
	if bzu < 0 {
		goto gS
	}
	cu = m.Env.PyDict_New(m)
	a = m.M
	if cu == 0 {
		goto gS
	}
	amo = m.G1
	bzv = *(*int32)(unsafe.Add(a, uint32(amo)+uint32(_consts[468])))
	bzw = *(*int32)(unsafe.Add(a, uint32(amo)+uint32(_consts[426])))
	bzx = m.Env.PyDict_SetItem(m, cu, bzv, bzw)
	a = m.M
	if bzx < 0 {
		goto a1
	}
	amp = m.G1
	bzy = *(*int32)(unsafe.Add(a, uint32(amp)+uint32(_consts[481])))
	bzz = *(*int32)(unsafe.Add(a, uint32(amp)+uint32(_consts[441])))
	bzA = m.Env.PyDict_SetItem(m, cu, bzy, bzz)
	a = m.M
	if bzA < 0 {
		goto a1
	}
	amq = m.G1
	bzB = *(*int32)(unsafe.Add(a, uint32(amq)+uint32(_consts[417])))
	bzC = *(*int32)(unsafe.Add(a, uint32(amq)+uint32(_consts[418])))
	bzD = m.Env.PyDict_SetItem(m, cu, bzB, bzC)
	a = m.M
	if bzD < 0 {
		goto a1
	}
	amr = m.G1
	bzE = *(*int32)(unsafe.Add(a, uint32(amr)+uint32(_consts[192])))
	bzF = *(*int32)(unsafe.Add(a, uint32(amr)+uint32(_consts[482])))
	bzG = m.Env.PyDict_SetItem(m, cu, bzE, bzF)
	a = m.M
	if bzG < 0 {
		goto a1
	}
	vv = m.G1
	bzH = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[483])))
	ams = 0
	bzI = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[189])))
	bzJ = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[1])))
	bzK = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[484])))
	e7 = Fn6209(m, vv+797904, 2, bzH, ams, bzI, bzJ, bzK)
	a = m.M
	if e7 == ams {
		goto a1
	}
	bzL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e7)+68)) = dL
	amt = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < amt {
		goto xd
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = amt + 1
xd:
	*(*int32)(unsafe.Add(a, uint32(e7)+76)) = cu
	amu = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < amu {
		goto xe
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = amu + 1
xe:
	amv = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < amv {
		goto mH
	}
	amw = amv + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = amw
	if amw != 0 {
		goto mH
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
mH:
	amx = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < amx {
		goto mI
	}
	amy = amx + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = amy
	if amy != 0 {
		goto mI
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
mI:
	mo = Fn6217(m, e7)
	a = m.M
	if mo == 0 {
		sT = 1593
		sU = c
		sV = e7
		sW = 0
		goto aD
	}
	amz = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < amz {
		goto mJ
	}
	amA = amz + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = amA
	if amA != 0 {
		goto mJ
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
mJ:
	bzM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bzN = m.G9
	bzO = m.G1
	amB = *(*int32)(unsafe.Add(a, uint32(bzO)+uint32(_consts[485])))
	if bzM != bzN {
		goto xf
	}
	bzP = m.Env.PyDict_SetItem(m, c, amB, mo)
	a = m.M
	amC = bzP
xg:
	if 0 <= amC {
		goto xh
	}
	mp = 0
	e = mp
	d = b
	o = 1593
	p = E
	f = mp
	g = mp
	h = mp
	i = mp
	j = mp
	k = c
	l = mp
	n = mo
	goto a
xf:
	bzQ = m.Env.PyObject_SetItem(m, c, amB, mo)
	a = m.M
	amC = bzQ
	goto xg
xh:
	amD = *(*int32)(unsafe.Add(a, uint32(mo)))
	if 1073741823 < amD {
		goto mK
	}
	amE = amD + -1
	*(*int32)(unsafe.Add(a, uint32(mo))) = amE
	if amE != 0 {
		goto mK
	}
	m.Env.X_Py_Dealloc(m, mo)
	a = m.M
mK:
	dM = m.Env.PyDict_New(m)
	a = m.M
	if dM == 0 {
		Y = 1663
		goto g
	}
	amF = m.G1
	bzR = *(*int32)(unsafe.Add(a, uint32(amF)+uint32(_consts[468])))
	bzS = *(*int32)(unsafe.Add(a, uint32(amF)+uint32(_consts[486])))
	bzT = m.Env.PyDict_SetItem(m, dM, bzR, bzS)
	a = m.M
	if bzT < 0 {
		goto bD
	}
	amG = m.G1
	bzU = *(*int32)(unsafe.Add(a, uint32(amG)+uint32(_consts[481])))
	bzV = *(*int32)(unsafe.Add(a, uint32(amG)+uint32(_consts[441])))
	bzW = m.Env.PyDict_SetItem(m, dM, bzU, bzV)
	a = m.M
	if bzW < 0 {
		goto bD
	}
	amH = m.G1
	bzX = *(*int32)(unsafe.Add(a, uint32(amH)+uint32(_consts[192])))
	bzY = *(*int32)(unsafe.Add(a, uint32(amH)+uint32(_consts[482])))
	bzZ = m.Env.PyDict_SetItem(m, dM, bzX, bzY)
	a = m.M
	if bzZ < 0 {
		goto bD
	}
	vw = m.G1
	bz0 = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[487])))
	amI = 0
	bz1 = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[189])))
	bz2 = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[1])))
	bz3 = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[488])))
	ie = Fn6209(m, vw+797920, 2, bz0, amI, bz1, bz2, bz3)
	a = m.M
	if ie == amI {
		goto bD
	}
	bz4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ie)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ie)+76)) = dM
	vx = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < vx {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = vx + 1
	if vx == 1073741823 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = vx
	if vx != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
dS:
	mq = Fn6217(m, ie)
	a = m.M
	if mq == 0 {
		sT = 1663
		sU = c
		sV = ie
		sW = 0
		goto aD
	}
	amJ = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < amJ {
		goto mL
	}
	amK = amJ + -1
	*(*int32)(unsafe.Add(a, uint32(ie))) = amK
	if amK != 0 {
		goto mL
	}
	m.Env.X_Py_Dealloc(m, ie)
	a = m.M
mL:
	bz5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz6 = m.G9
	bz7 = m.G1
	amL = *(*int32)(unsafe.Add(a, uint32(bz7)+uint32(_consts[489])))
	if bz5 != bz6 {
		goto xi
	}
	bz8 = m.Env.PyDict_SetItem(m, c, amL, mq)
	a = m.M
	amM = bz8
xj:
	if 0 <= amM {
		goto xk
	}
	mr = 0
	e = mr
	d = b
	o = 1663
	p = E
	f = mr
	g = mr
	h = mr
	i = mr
	j = mr
	k = c
	l = mr
	n = mq
	goto a
xi:
	bz9 = m.Env.PyObject_SetItem(m, c, amL, mq)
	a = m.M
	amM = bz9
	goto xj
xk:
	amN = *(*int32)(unsafe.Add(a, uint32(mq)))
	if 1073741823 < amN {
		goto mM
	}
	amO = amN + -1
	*(*int32)(unsafe.Add(a, uint32(mq))) = amO
	if amO != 0 {
		goto mM
	}
	m.Env.X_Py_Dealloc(m, mq)
	a = m.M
mM:
	e8 = m.Env.PyDict_New(m)
	a = m.M
	if e8 == 0 {
		Y = 1688
		goto g
	}
	amP = m.G1
	bAa = *(*int32)(unsafe.Add(a, uint32(amP)+uint32(_consts[328])))
	bAb = *(*int32)(unsafe.Add(a, uint32(amP)+uint32(_consts[182])))
	bAc = m.Env.PyDict_SetItem(m, e8, bAa, bAb)
	a = m.M
	if bAc < 0 {
		goto cA
	}
	amQ = m.G1
	bAd = *(*int32)(unsafe.Add(a, uint32(amQ)+uint32(_consts[192])))
	bAe = *(*int32)(unsafe.Add(a, uint32(amQ)+uint32(_consts[329])))
	bAf = m.Env.PyDict_SetItem(m, e8, bAd, bAe)
	a = m.M
	if bAf < 0 {
		goto cA
	}
	vy = m.G1
	Gj = 0
	bAg = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[490])))
	bAh = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[189])))
	bAi = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[1])))
	bAj = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[491])))
	e9 = Fn6209(m, vy+797936, Gj, bAg, Gj, bAh, bAi, bAj)
	a = m.M
	if e9 == Gj {
		goto cA
	}
	bAk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e9)+76)) = e8
	vz = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < vz {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(e8))) = vz + 1
	if vz == 1073741823 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(e8))) = vz
	if vz != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
dT:
	bAl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bAm = m.G9
	bAn = m.G1
	amR = *(*int32)(unsafe.Add(a, uint32(bAn)+uint32(_consts[332])))
	if bAl != bAm {
		goto xl
	}
	bAo = m.Env.PyDict_SetItem(m, c, amR, e9)
	a = m.M
	amS = bAo
xm:
	amT = 0
	if amT <= amS {
		goto xn
	}
	sT = 1688
	sU = c
	sV = e9
	sW = amT
	goto aD
xl:
	bAp = m.Env.PyObject_SetItem(m, c, amR, e9)
	a = m.M
	amS = bAp
	goto xm
xn:
	amU = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < amU {
		goto mN
	}
	amV = amU + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = amV
	if amV != 0 {
		goto mN
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
mN:
	cS = m.Env.PyDict_New(m)
	a = m.M
	if cS == 0 {
		Y = 1702
		goto g
	}
	amW = m.G1
	bAq = *(*int32)(unsafe.Add(a, uint32(amW)+uint32(_consts[318])))
	bAr = *(*int32)(unsafe.Add(a, uint32(amW)+uint32(_consts[321])))
	bAs = m.Env.PyDict_SetItem(m, cS, bAq, bAr)
	a = m.M
	if bAs < 0 {
		goto cB
	}
	amX = m.G1
	bAt = *(*int32)(unsafe.Add(a, uint32(amX)+uint32(_consts[492])))
	bAu = *(*int32)(unsafe.Add(a, uint32(amX)+uint32(_consts[257])))
	bAv = m.Env.PyDict_SetItem(m, cS, bAt, bAu)
	a = m.M
	if bAv < 0 {
		goto cB
	}
	amY = m.G1
	bAw = *(*int32)(unsafe.Add(a, uint32(amY)+uint32(_consts[192])))
	bAx = *(*int32)(unsafe.Add(a, uint32(amY)+uint32(_consts[257])))
	bAy = m.Env.PyDict_SetItem(m, cS, bAw, bAx)
	a = m.M
	if bAy < 0 {
		goto cB
	}
	vA = m.G1
	amZ = 0
	bAz = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[493])))
	bAA = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[189])))
	bAB = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[1])))
	bAC = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[494])))
	fa = Fn6209(m, vA+797952, amZ, bAz, amZ, bAA, bAB, bAC)
	a = m.M
	if fa == 0 {
		As = 1702
		At = 0
		Au = c
		Av = cS
		goto aQ
	}
	bAD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fa)+76)) = cS
	vB = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < vB {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = vB + 1
	if vB == 1073741823 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = vB
	if vB != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
dU:
	bAE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bAF = m.G9
	bAG = m.G1
	am0 = *(*int32)(unsafe.Add(a, uint32(bAG)+uint32(_consts[495])))
	if bAE != bAF {
		goto xo
	}
	bAH = m.Env.PyDict_SetItem(m, c, am0, fa)
	a = m.M
	am1 = bAH
xp:
	if 0 <= am1 {
		goto xq
	}
	ms = 0
	e = ms
	d = b
	o = 1702
	p = E
	f = ms
	g = ms
	h = ms
	i = ms
	j = ms
	k = c
	l = ms
	n = fa
	goto a
xo:
	bAI = m.Env.PyObject_SetItem(m, c, am0, fa)
	a = m.M
	am1 = bAI
	goto xp
xq:
	am2 = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < am2 {
		goto mO
	}
	am3 = am2 + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = am3
	if am3 != 0 {
		goto mO
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
mO:
	am4 = m.G1
	bAJ = *(*int32)(unsafe.Add(a, uint32(am4)+uint32(_consts[4])))
	bAK = *(*int32)(unsafe.Add(a, uint32(am4)+uint32(_consts[467])))
	bAL = m.G8
	ig = Fn6210(m, bAL, bAK, bAJ, c)
	a = m.M
	if ig == 0 {
		gu = 1540
		gv = c
		goto ad
	}
	bAM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ig)
	a = m.M
	bAN = m.G1
	bAO = *(*int32)(unsafe.Add(a, uint32(bAN)+uint32(_consts[60])))
	vC = Fn6204(m, bAO)
	a = m.M
	if vC == 0 {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ig
	am5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am5
	qY = Fn6211(m, vC, b+52, -2147483647, am5)
	a = m.M
	am6 = *(*int32)(unsafe.Add(a, uint32(vC)))
	if 1073741823 < am6 {
		goto mP
	}
	am7 = am6 + -1
	*(*int32)(unsafe.Add(a, uint32(vC))) = am7
	if am7 != 0 {
		goto mP
	}
	m.Env.X_Py_Dealloc(m, vC)
	a = m.M
mP:
	if qY == 0 {
		goto gT
	}
	am8 = 0
	am9 = m.G1
	bAP = *(*int32)(unsafe.Add(a, uint32(am9)+uint32(_consts[1])))
	bAQ = *(*int32)(unsafe.Add(a, uint32(am9)+uint32(_consts[467])))
	bAR = m.Env.PyDict_SetItem(m, bAP, bAQ, qY)
	a = m.M
	if !(am8 <= bAR) {
		BE = 0
		aNv = 1540
		aNw = BE
		aNx = BE
		aNy = c
		aNz = qY
		aNA = BE
		aNB = ig
		aNC = BE
		aND = am8
		goto g4
	}
	ana = *(*int32)(unsafe.Add(a, uint32(qY)))
	if 1073741823 < ana {
		goto mQ
	}
	anb = ana + -1
	*(*int32)(unsafe.Add(a, uint32(qY))) = anb
	if anb != 0 {
		goto mQ
	}
	m.Env.X_Py_Dealloc(m, qY)
	a = m.M
mQ:
	anc = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < anc {
		goto mR
	}
	and = anc + -1
	*(*int32)(unsafe.Add(a, uint32(ig))) = and
	if and != 0 {
		goto mR
	}
	m.Env.X_Py_Dealloc(m, ig)
	a = m.M
mR:
	ane = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ane {
		goto mS
	}
	anf = ane + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = anf
	if anf != 0 {
		goto mS
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
mS:
	cT = m.Env.PyDict_New(m)
	a = m.M
	if cT == 0 {
		nU = 1718
		goto at
	}
	ang = m.G1
	bAS = *(*int32)(unsafe.Add(a, uint32(ang)+uint32(_consts[416])))
	bAT = *(*int32)(unsafe.Add(a, uint32(ang)+uint32(_consts[496])))
	bAU = m.Env.PyDict_SetItem(m, cT, bAS, bAT)
	a = m.M
	if bAU < 0 {
		goto a2
	}
	anh = m.G1
	bAV = *(*int32)(unsafe.Add(a, uint32(anh)+uint32(_consts[328])))
	bAW = *(*int32)(unsafe.Add(a, uint32(anh)+uint32(_consts[182])))
	bAX = m.Env.PyDict_SetItem(m, cT, bAV, bAW)
	a = m.M
	if bAX < 0 {
		goto a2
	}
	ani = m.G1
	bAY = *(*int32)(unsafe.Add(a, uint32(ani)+uint32(_consts[497])))
	bAZ = *(*int32)(unsafe.Add(a, uint32(ani)+uint32(_consts[498])))
	bA0 = m.Env.PyDict_SetItem(m, cT, bAY, bAZ)
	a = m.M
	if bA0 < 0 {
		goto a2
	}
	anj = m.G1
	bA1 = *(*int32)(unsafe.Add(a, uint32(anj)+uint32(_consts[192])))
	bA2 = *(*int32)(unsafe.Add(a, uint32(anj)+uint32(_consts[329])))
	bA3 = m.Env.PyDict_SetItem(m, cT, bA1, bA2)
	a = m.M
	if bA3 < 0 {
		goto a2
	}
	vD = m.G1
	Gk = 0
	bA4 = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[499])))
	bA5 = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[189])))
	bA6 = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[1])))
	bA7 = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[500])))
	ih = Fn6209(m, vD+797968, Gk, bA4, Gk, bA5, bA6, bA7)
	a = m.M
	if ih == Gk {
		goto a2
	}
	bA8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ih)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ih)+76)) = cT
	vE = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < vE {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = vE + 1
	if vE == 1073741823 {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = vE
	if vE != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
dV:
	ank = m.G1
	bA9 = *(*int32)(unsafe.Add(a, uint32(ank)+uint32(_consts[1])))
	bBa = *(*int32)(unsafe.Add(a, uint32(ank)+uint32(_consts[499])))
	bBb = m.Env.PyDict_SetItem(m, bA9, bBa, ih)
	a = m.M
	if !(0 <= bBb) {
		qZ = 0
		ce = qZ
		cf = b
		cg = 1718
		ch = E
		ci = qZ
		cj = qZ
		ck = qZ
		cl = qZ
		cm = qZ
		cn = ih
		goto R
	}
	anl = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < anl {
		goto mT
	}
	anm = anl + -1
	*(*int32)(unsafe.Add(a, uint32(ih))) = anm
	if anm != 0 {
		goto mT
	}
	m.Env.X_Py_Dealloc(m, ih)
	a = m.M
mT:
	fb = m.Env.PyDict_New(m)
	a = m.M
	if fb == 0 {
		nU = 1733
		goto at
	}
	ann = m.G1
	bBc = *(*int32)(unsafe.Add(a, uint32(ann)+uint32(_consts[369])))
	bBd = *(*int32)(unsafe.Add(a, uint32(ann)+uint32(_consts[182])))
	bBe = m.Env.PyDict_SetItem(m, fb, bBc, bBd)
	a = m.M
	if bBe < 0 {
		goto cC
	}
	ano = m.G1
	bBf = *(*int32)(unsafe.Add(a, uint32(ano)+uint32(_consts[192])))
	bBg = *(*int32)(unsafe.Add(a, uint32(ano)+uint32(_consts[275])))
	bBh = m.Env.PyDict_SetItem(m, fb, bBf, bBg)
	a = m.M
	if bBh < 0 {
		goto cC
	}
	vF = m.G1
	Gl = 0
	bBi = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[501])))
	bBj = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[189])))
	bBk = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[1])))
	bBl = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[502])))
	ii = Fn6209(m, vF+797984, Gl, bBi, Gl, bBj, bBk, bBl)
	a = m.M
	if ii == Gl {
		goto cC
	}
	bBm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ii)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ii)+76)) = fb
	vG = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < vG {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(fb))) = vG + 1
	if vG == 1073741823 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(fb))) = vG
	if vG != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
dW:
	anp = m.G1
	bBn = *(*int32)(unsafe.Add(a, uint32(anp)+uint32(_consts[1])))
	bBo = *(*int32)(unsafe.Add(a, uint32(anp)+uint32(_consts[501])))
	bBp = m.Env.PyDict_SetItem(m, bBn, bBo, ii)
	a = m.M
	if !(0 <= bBp) {
		ij = 0
		e = ij
		d = b
		o = 1733
		p = E
		f = ij
		g = ij
		h = ij
		i = ij
		j = ij
		k = ii
		l = ij
		n = ij
		goto a
	}
	anq = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < anq {
		goto mU
	}
	anr = anq + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = anr
	if anr != 0 {
		goto mU
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
mU:
	cU = m.Env.PyDict_New(m)
	a = m.M
	if cU == 0 {
		nU = 1738
		goto at
	}
	ans = m.G1
	bBq = *(*int32)(unsafe.Add(a, uint32(ans)+uint32(_consts[328])))
	bBr = *(*int32)(unsafe.Add(a, uint32(ans)+uint32(_consts[182])))
	bBs = m.Env.PyDict_SetItem(m, cU, bBq, bBr)
	a = m.M
	if bBs < 0 {
		goto a3
	}
	ant = m.G1
	bBt = *(*int32)(unsafe.Add(a, uint32(ant)+uint32(_consts[503])))
	bBu = *(*int32)(unsafe.Add(a, uint32(ant)+uint32(_consts[182])))
	bBv = m.Env.PyDict_SetItem(m, cU, bBt, bBu)
	a = m.M
	if bBv < 0 {
		goto a3
	}
	anu = m.G1
	bBw = *(*int32)(unsafe.Add(a, uint32(anu)+uint32(_consts[504])))
	bBx = *(*int32)(unsafe.Add(a, uint32(anu)+uint32(_consts[182])))
	bBy = m.Env.PyDict_SetItem(m, cU, bBw, bBx)
	a = m.M
	if bBy < 0 {
		goto a3
	}
	anv = m.G1
	bBz = *(*int32)(unsafe.Add(a, uint32(anv)+uint32(_consts[192])))
	bBA = *(*int32)(unsafe.Add(a, uint32(anv)+uint32(_consts[275])))
	bBB = m.Env.PyDict_SetItem(m, cU, bBz, bBA)
	a = m.M
	if bBB < 0 {
		goto a3
	}
	vH = m.G1
	Gm = 0
	bBC = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[505])))
	bBD = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[189])))
	bBE = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[1])))
	bBF = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[506])))
	ik = Fn6209(m, vH+798000, Gm, bBC, Gm, bBD, bBE, bBF)
	a = m.M
	if ik == Gm {
		goto a3
	}
	bBG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ik)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ik)+76)) = cU
	vI = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < vI {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = vI + 1
	if vI == 1073741823 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = vI
	if vI != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
dX:
	anw = m.G1
	bBH = *(*int32)(unsafe.Add(a, uint32(anw)+uint32(_consts[1])))
	bBI = *(*int32)(unsafe.Add(a, uint32(anw)+uint32(_consts[505])))
	bBJ = m.Env.PyDict_SetItem(m, bBH, bBI, ik)
	a = m.M
	if !(0 <= bBJ) {
		q0 = 0
		ce = q0
		cf = b
		cg = 1738
		ch = E
		ci = q0
		cj = q0
		ck = q0
		cl = q0
		cm = q0
		cn = ik
		goto R
	}
	anx = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < anx {
		goto mV
	}
	anz = anx + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = anz
	if anz != 0 {
		goto mV
	}
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
mV:
	anA = 0
	Gn = m.G1
	bBK = *(*int32)(unsafe.Add(a, uint32(Gn)+uint32(_consts[4])))
	anB = *(*int32)(unsafe.Add(a, uint32(Gn)+uint32(_consts[507])))
	bBL = *(*int32)(unsafe.Add(a, uint32(Gn)+uint32(_consts[189])))
	F = Fn6208(m, anA, bBK, anB, anB, bBL, anA)
	a = m.M
	if F == 0 {
		nU = 1748
		goto at
	}
	fc = m.Env.PyDict_New(m)
	a = m.M
	if fc == 0 {
		jp = 1748
		goto am
	}
	anC = m.G1
	bBM = *(*int32)(unsafe.Add(a, uint32(anC)+uint32(_consts[416])))
	bBN = *(*int32)(unsafe.Add(a, uint32(anC)+uint32(_consts[169])))
	bBO = m.Env.PyDict_SetItem(m, fc, bBM, bBN)
	a = m.M
	if bBO < 0 {
		goto cD
	}
	anD = m.G1
	bBP = *(*int32)(unsafe.Add(a, uint32(anD)+uint32(_consts[508])))
	bBQ = *(*int32)(unsafe.Add(a, uint32(anD)+uint32(_consts[509])))
	bBR = m.Env.PyDict_SetItem(m, fc, bBP, bBQ)
	a = m.M
	if bBR < 0 {
		goto cD
	}
	bBS = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bBT = m.G9
	bBU = m.G1
	anE = *(*int32)(unsafe.Add(a, uint32(bBU)+uint32(_consts[359])))
	if bBS != bBT {
		goto xr
	}
	bBV = m.Env.PyDict_SetItem(m, F, anE, fc)
	a = m.M
	anF = bBV
xs:
	if anF < 0 {
		goto cD
	}
	anG = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < anG {
		goto mW
	}
	anH = anG + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = anH
	if anH != 0 {
		goto mW
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
mW:
	Go = 1750
	bBX = m.G1
	bBY = *(*int32)(unsafe.Add(a, uint32(bBX)+uint32(_consts[61])))
	q1 = Fn6204(m, bBY)
	a = m.M
	if q1 == 0 {
		L = Go
		N = E
		O = F
		goto c
	}
	bBZ = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bBZ
	bB0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bB0
	anI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = anI
	bB1 = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(bB1)+uint32(_consts[510])))
	if mt != 0 {
		goto xt
	}
	anO = q1
xu:
	q2 = 0
	e = q2
	d = b
	o = Go
	p = E
	f = q2
	g = q2
	h = q2
	i = anI
	j = q2
	k = q2
	l = anO
	n = F
	goto a
xr:
	bBW = m.Env.PyObject_SetItem(m, F, anE, fc)
	a = m.M
	anF = bBW
	goto xs
xv:
	bB2 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bB3 = m.G9
	bB4 = m.G1
	anP = *(*int32)(unsafe.Add(a, uint32(bB4)+uint32(_consts[508])))
	if bB2 != bB3 {
		goto xw
	}
	bB5 = m.Env.PyDict_SetItem(m, F, anP, mu)
	a = m.M
	anQ = bB5
xx:
	if 0 <= anQ {
		goto xy
	}
	mv = 0
	e = mv
	d = b
	o = Go
	p = E
	f = mv
	g = mv
	h = mv
	i = mv
	j = mv
	k = mu
	l = mv
	n = F
	goto a
xt:
	anJ = *(*int32)(unsafe.Add(a, uint32(mt)))
	if 1073741823 < anJ {
		goto xz
	}
	*(*int32)(unsafe.Add(a, uint32(mt))) = anJ + 1
xz:
	mu = m.Env.PyObject_Vectorcall(m, q1, b+52, int32(-2147483648), mt)
	a = m.M
	anK = *(*int32)(unsafe.Add(a, uint32(mt)))
	if 1073741823 < anK {
		goto mX
	}
	anL = anK + -1
	*(*int32)(unsafe.Add(a, uint32(mt))) = anL
	if anL != 0 {
		goto mX
	}
	m.Env.X_Py_Dealloc(m, mt)
	a = m.M
mX:
	anM = *(*int32)(unsafe.Add(a, uint32(q1)))
	if 1073741823 < anM {
		goto mY
	}
	anN = anM + -1
	*(*int32)(unsafe.Add(a, uint32(q1))) = anN
	if anN != 0 {
		goto mY
	}
	m.Env.X_Py_Dealloc(m, q1)
	a = m.M
mY:
	if mu != 0 {
		goto xv
	}
	anO = 0
	goto xu
xw:
	bB6 = m.Env.PyObject_SetItem(m, F, anP, mu)
	a = m.M
	anQ = bB6
	goto xx
xy:
	anR = *(*int32)(unsafe.Add(a, uint32(mu)))
	if 1073741823 < anR {
		goto mZ
	}
	anS = anR + -1
	*(*int32)(unsafe.Add(a, uint32(mu))) = anS
	if anS != 0 {
		goto mZ
	}
	m.Env.X_Py_Dealloc(m, mu)
	a = m.M
mZ:
	il = m.Env.PyDict_New(m)
	a = m.M
	if il == 0 {
		L = 1752
		N = E
		O = F
		goto c
	}
	anT = m.G1
	bB7 = *(*int32)(unsafe.Add(a, uint32(anT)+uint32(_consts[192])))
	bB8 = *(*int32)(unsafe.Add(a, uint32(anT)+uint32(_consts[169])))
	bB9 = m.Env.PyDict_SetItem(m, il, bB7, bB8)
	a = m.M
	if bB9 < 0 {
		goto gU
	}
	vJ = m.G1
	Gp = 0
	bCa = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[511])))
	bCb = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[189])))
	bCc = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[1])))
	bCd = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[512])))
	mw = Fn6209(m, vJ+798016, Gp, bCa, Gp, bCb, bCc, bCd)
	a = m.M
	if mw == Gp {
		goto gU
	}
	bCe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mw)+76)) = il
	vK = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < vK {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(il))) = vK + 1
	if vK == 1073741823 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(il))) = vK
	if vK != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, il)
	a = m.M
dY:
	anU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = anU
	bCf = m.G1
	bCg = *(*int32)(unsafe.Add(a, uint32(bCf)+uint32(_consts[513])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mw
	mx = Fn6211(m, bCg, b+52, -2147483647, anU)
	a = m.M
	anV = *(*int32)(unsafe.Add(a, uint32(mw)))
	if 1073741823 < anV {
		goto m0
	}
	anW = anV + -1
	*(*int32)(unsafe.Add(a, uint32(mw))) = anW
	if anW != 0 {
		goto m0
	}
	m.Env.X_Py_Dealloc(m, mw)
	a = m.M
m0:
	if mx == 0 {
		jp = 1752
		goto am
	}
	bCh = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bCi = m.G9
	bCj = m.G1
	anX = *(*int32)(unsafe.Add(a, uint32(bCj)+uint32(_consts[468])))
	if bCh != bCi {
		goto xA
	}
	bCk = m.Env.PyDict_SetItem(m, F, anX, mx)
	a = m.M
	anY = bCk
xB:
	if 0 <= anY {
		goto xC
	}
	my = 0
	e = my
	d = b
	o = 1752
	p = E
	f = my
	g = my
	h = my
	i = my
	j = my
	k = mx
	l = my
	n = F
	goto a
xA:
	bCl = m.Env.PyObject_SetItem(m, F, anX, mx)
	a = m.M
	anY = bCl
	goto xB
xC:
	anZ = *(*int32)(unsafe.Add(a, uint32(mx)))
	if 1073741823 < anZ {
		goto m1
	}
	an0 = anZ + -1
	*(*int32)(unsafe.Add(a, uint32(mx))) = an0
	if an0 != 0 {
		goto m1
	}
	m.Env.X_Py_Dealloc(m, mx)
	a = m.M
m1:
	im = m.Env.PyDict_New(m)
	a = m.M
	if im == 0 {
		L = 1758
		N = E
		O = F
		goto c
	}
	an1 = m.G1
	bCm = *(*int32)(unsafe.Add(a, uint32(an1)+uint32(_consts[192])))
	bCn = *(*int32)(unsafe.Add(a, uint32(an1)+uint32(_consts[514])))
	bCo = m.Env.PyDict_SetItem(m, im, bCm, bCn)
	a = m.M
	if bCo < 0 {
		goto gV
	}
	vL = m.G1
	Gq = 0
	bCp = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[515])))
	bCq = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[189])))
	bCr = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[1])))
	bCs = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[516])))
	mz = Fn6209(m, vL+798032, Gq, bCp, Gq, bCq, bCr, bCs)
	a = m.M
	if mz == Gq {
		goto gV
	}
	bCt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mz)+76)) = im
	vM = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < vM {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(im))) = vM + 1
	if vM == 1073741823 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(im))) = vM
	if vM != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
dZ:
	an2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an2
	bCu = m.G1
	bCv = *(*int32)(unsafe.Add(a, uint32(bCu)+uint32(_consts[513])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mz
	mA = Fn6211(m, bCv, b+52, -2147483647, an2)
	a = m.M
	an3 = *(*int32)(unsafe.Add(a, uint32(mz)))
	if 1073741823 < an3 {
		goto m2
	}
	an4 = an3 + -1
	*(*int32)(unsafe.Add(a, uint32(mz))) = an4
	if an4 != 0 {
		goto m2
	}
	m.Env.X_Py_Dealloc(m, mz)
	a = m.M
m2:
	if mA == 0 {
		jp = 1758
		goto am
	}
	bCw = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bCx = m.G9
	bCy = m.G1
	an5 = *(*int32)(unsafe.Add(a, uint32(bCy)+uint32(_consts[517])))
	if bCw != bCx {
		goto xD
	}
	bCz = m.Env.PyDict_SetItem(m, F, an5, mA)
	a = m.M
	an6 = bCz
xE:
	if 0 <= an6 {
		goto xF
	}
	mB = 0
	e = mB
	d = b
	o = 1758
	p = E
	f = mB
	g = mB
	h = mB
	i = mB
	j = mB
	k = mA
	l = mB
	n = F
	goto a
xD:
	bCA = m.Env.PyObject_SetItem(m, F, an5, mA)
	a = m.M
	an6 = bCA
	goto xE
xF:
	an7 = *(*int32)(unsafe.Add(a, uint32(mA)))
	if 1073741823 < an7 {
		goto m3
	}
	an8 = an7 + -1
	*(*int32)(unsafe.Add(a, uint32(mA))) = an8
	if an8 != 0 {
		goto m3
	}
	m.Env.X_Py_Dealloc(m, mA)
	a = m.M
m3:
	fd = m.Env.PyDict_New(m)
	a = m.M
	if fd == 0 {
		L = 1766
		N = E
		O = F
		goto c
	}
	an9 = m.G1
	bCB = *(*int32)(unsafe.Add(a, uint32(an9)+uint32(_consts[192])))
	bCC = *(*int32)(unsafe.Add(a, uint32(an9)+uint32(_consts[324])))
	bCD = m.Env.PyDict_SetItem(m, fd, bCB, bCC)
	a = m.M
	if !(0 <= bCD) {
		aNO = 1766
		aNP = fd
		goto gW
	}
	vN = m.G1
	aoa = 0
	bCE = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[518])))
	bCF = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[189])))
	bCG = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[1])))
	bCH = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[519])))
	mC = Fn6209(m, vN+798048, aoa, bCE, aoa, bCF, bCG, bCH)
	a = m.M
	if mC != 0 {
		goto xG
	}
	Gw = 1766
	Gx = fd
m4:
	iq = 0
	r = Gw
	s = iq
	t = iq
	u = iq
	v = iq
	q = Gx
	w = iq
	x = F
	y = iq
	z = iq
	A = iq
	goto b
xH:
	ao6 = 0
	ao7 = m.G1
	bEc = *(*int32)(unsafe.Add(a, uint32(ao7)+uint32(_consts[1])))
	bEd = *(*int32)(unsafe.Add(a, uint32(ao7)+uint32(_consts[507])))
	bEe = m.Env.PyDict_SetItem(m, bEc, bEd, q4)
	a = m.M
	if ao6 <= bEe {
		goto xI
	}
	q5 = 0
	r = 1748
	s = q5
	t = q5
	u = q5
	v = q4
	q = cV
	w = q5
	x = F
	y = q5
	z = ao6
	A = q5
	goto b
xG:
	bCI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mC)+76)) = fd
	vO = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < vO {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(fd))) = vO + 1
	if vO == 1073741823 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(fd))) = vO
	if vO != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
d0:
	aob = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aob
	bCJ = m.G1
	bCK = *(*int32)(unsafe.Add(a, uint32(bCJ)+uint32(_consts[513])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mC
	mD = Fn6211(m, bCK, b+52, -2147483647, aob)
	a = m.M
	aoc = *(*int32)(unsafe.Add(a, uint32(mC)))
	if 1073741823 < aoc {
		goto m5
	}
	aod = aoc + -1
	*(*int32)(unsafe.Add(a, uint32(mC))) = aod
	if aod != 0 {
		goto m5
	}
	m.Env.X_Py_Dealloc(m, mC)
	a = m.M
m5:
	if mD == 0 {
		jp = 1766
		goto am
	}
	bCL = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bCM = m.G9
	bCN = m.G1
	aoe = *(*int32)(unsafe.Add(a, uint32(bCN)+uint32(_consts[320])))
	if bCL != bCM {
		goto xJ
	}
	bCO = m.Env.PyDict_SetItem(m, F, aoe, mD)
	a = m.M
	aof = bCO
xK:
	if 0 <= aof {
		goto xL
	}
	mE = 0
	e = mE
	d = b
	o = 1766
	p = E
	f = mE
	g = mE
	h = mE
	i = mE
	j = mE
	k = mD
	l = mE
	n = F
	goto a
xJ:
	bCP = m.Env.PyObject_SetItem(m, F, aoe, mD)
	a = m.M
	aof = bCP
	goto xK
xL:
	aog = *(*int32)(unsafe.Add(a, uint32(mD)))
	if 1073741823 < aog {
		goto m6
	}
	aoh = aog + -1
	*(*int32)(unsafe.Add(a, uint32(mD))) = aoh
	if aoh != 0 {
		goto m6
	}
	m.Env.X_Py_Dealloc(m, mD)
	a = m.M
m6:
	in = m.Env.PyDict_New(m)
	a = m.M
	if in == 0 {
		L = 1770
		N = E
		O = F
		goto c
	}
	aoi = m.G1
	bCQ = *(*int32)(unsafe.Add(a, uint32(aoi)+uint32(_consts[192])))
	bCR = *(*int32)(unsafe.Add(a, uint32(aoi)+uint32(_consts[324])))
	bCS = m.Env.PyDict_SetItem(m, in, bCQ, bCR)
	a = m.M
	if bCS < 0 {
		goto gX
	}
	vP = m.G1
	Gr = 0
	bCT = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[520])))
	bCU = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[189])))
	bCV = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[1])))
	bCW = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[521])))
	mF = Fn6209(m, vP+798064, Gr, bCT, Gr, bCU, bCV, bCW)
	a = m.M
	if mF == Gr {
		goto gX
	}
	bCX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mF)+76)) = in
	vQ = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < vQ {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(in))) = vQ + 1
	if vQ == 1073741823 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(in))) = vQ
	if vQ != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, in)
	a = m.M
d1:
	aoj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aoj
	bCY = m.G1
	bCZ = *(*int32)(unsafe.Add(a, uint32(bCY)+uint32(_consts[513])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mF
	mG = Fn6211(m, bCZ, b+52, -2147483647, aoj)
	a = m.M
	aok = *(*int32)(unsafe.Add(a, uint32(mF)))
	if 1073741823 < aok {
		goto m7
	}
	aol = aok + -1
	*(*int32)(unsafe.Add(a, uint32(mF))) = aol
	if aol != 0 {
		goto m7
	}
	m.Env.X_Py_Dealloc(m, mF)
	a = m.M
m7:
	if mG == 0 {
		jp = 1770
		goto am
	}
	bC0 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bC1 = m.G9
	bC2 = m.G1
	aom = *(*int32)(unsafe.Add(a, uint32(bC2)+uint32(_consts[403])))
	if bC0 != bC1 {
		goto xM
	}
	bC3 = m.Env.PyDict_SetItem(m, F, aom, mG)
	a = m.M
	aon = bC3
xN:
	if 0 <= aon {
		goto xO
	}
	mH = 0
	e = mH
	d = b
	o = 1770
	p = E
	f = mH
	g = mH
	h = mH
	i = mH
	j = mH
	k = mG
	l = mH
	n = F
	goto a
xM:
	bC4 = m.Env.PyObject_SetItem(m, F, aom, mG)
	a = m.M
	aon = bC4
	goto xN
xO:
	aoo = *(*int32)(unsafe.Add(a, uint32(mG)))
	if 1073741823 < aoo {
		goto m8
	}
	aop = aoo + -1
	*(*int32)(unsafe.Add(a, uint32(mG))) = aop
	if aop != 0 {
		goto m8
	}
	m.Env.X_Py_Dealloc(m, mG)
	a = m.M
m8:
	io = m.Env.PyDict_New(m)
	a = m.M
	if io == 0 {
		L = 1774
		N = E
		O = F
		goto c
	}
	aoq = m.G1
	bC5 = *(*int32)(unsafe.Add(a, uint32(aoq)+uint32(_consts[192])))
	bC6 = *(*int32)(unsafe.Add(a, uint32(aoq)+uint32(_consts[324])))
	bC7 = m.Env.PyDict_SetItem(m, io, bC5, bC6)
	a = m.M
	if bC7 < 0 {
		goto gY
	}
	vR = m.G1
	Gs = 0
	bC8 = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[522])))
	bC9 = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[189])))
	bDa = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[1])))
	bDb = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[523])))
	mI = Fn6209(m, vR+798080, Gs, bC8, Gs, bC9, bDa, bDb)
	a = m.M
	if mI == Gs {
		goto gY
	}
	bDc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mI)+76)) = io
	vS = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < vS {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(io))) = vS + 1
	if vS == 1073741823 {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(io))) = vS
	if vS != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, io)
	a = m.M
d2:
	aor = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aor
	bDd = m.G1
	bDe = *(*int32)(unsafe.Add(a, uint32(bDd)+uint32(_consts[513])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mI
	mJ = Fn6211(m, bDe, b+52, -2147483647, aor)
	a = m.M
	aos = *(*int32)(unsafe.Add(a, uint32(mI)))
	if 1073741823 < aos {
		goto m9
	}
	aot = aos + -1
	*(*int32)(unsafe.Add(a, uint32(mI))) = aot
	if aot != 0 {
		goto m9
	}
	m.Env.X_Py_Dealloc(m, mI)
	a = m.M
m9:
	if mJ == 0 {
		jp = 1774
		goto am
	}
	bDf = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bDg = m.G9
	bDh = m.G1
	aou = *(*int32)(unsafe.Add(a, uint32(bDh)+uint32(_consts[318])))
	if bDf != bDg {
		goto xP
	}
	bDi = m.Env.PyDict_SetItem(m, F, aou, mJ)
	a = m.M
	aov = bDi
xQ:
	if 0 <= aov {
		goto xR
	}
	mK = 0
	e = mK
	d = b
	o = 1774
	p = E
	f = mK
	g = mK
	h = mK
	i = mK
	j = mK
	k = mJ
	l = mK
	n = F
	goto a
xP:
	bDj = m.Env.PyObject_SetItem(m, F, aou, mJ)
	a = m.M
	aov = bDj
	goto xQ
xR:
	aow = *(*int32)(unsafe.Add(a, uint32(mJ)))
	if 1073741823 < aow {
		goto na
	}
	aox = aow + -1
	*(*int32)(unsafe.Add(a, uint32(mJ))) = aox
	if aox != 0 {
		goto na
	}
	m.Env.X_Py_Dealloc(m, mJ)
	a = m.M
na:
	fe = m.Env.PyDict_New(m)
	a = m.M
	if fe == 0 {
		L = 1778
		N = E
		O = F
		goto c
	}
	aoy = m.G1
	bDk = *(*int32)(unsafe.Add(a, uint32(aoy)+uint32(_consts[192])))
	bDl = *(*int32)(unsafe.Add(a, uint32(aoy)+uint32(_consts[524])))
	bDm = m.Env.PyDict_SetItem(m, fe, bDk, bDl)
	a = m.M
	if !(0 <= bDm) {
		aNO = 1778
		aNP = fe
		goto gW
	}
	vT = m.G1
	aoz = 0
	bDn = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[525])))
	bDo = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[189])))
	bDp = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[1])))
	bDq = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[526])))
	mL = Fn6209(m, vT+798096, aoz, bDn, aoz, bDo, bDp, bDq)
	a = m.M
	if mL == 0 {
		Gw = 1778
		Gx = fe
		goto m4
	}
	bDr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mL)+76)) = fe
	vU = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < vU {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(fe))) = vU + 1
	if vU == 1073741823 {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(fe))) = vU
	if vU != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
d3:
	aoA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aoA
	bDs = m.G1
	bDt = *(*int32)(unsafe.Add(a, uint32(bDs)+uint32(_consts[513])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mL
	mM = Fn6211(m, bDt, b+52, -2147483647, aoA)
	a = m.M
	aoB = *(*int32)(unsafe.Add(a, uint32(mL)))
	if 1073741823 < aoB {
		goto nb
	}
	aoC = aoB + -1
	*(*int32)(unsafe.Add(a, uint32(mL))) = aoC
	if aoC != 0 {
		goto nb
	}
	m.Env.X_Py_Dealloc(m, mL)
	a = m.M
nb:
	if mM == 0 {
		jp = 1778
		goto am
	}
	bDu = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bDv = m.G9
	bDw = m.G1
	aoD = *(*int32)(unsafe.Add(a, uint32(bDw)+uint32(_consts[405])))
	if bDu != bDv {
		goto xS
	}
	bDx = m.Env.PyDict_SetItem(m, F, aoD, mM)
	a = m.M
	aoE = bDx
xT:
	if 0 <= aoE {
		goto xU
	}
	mN = 0
	e = mN
	d = b
	o = 1778
	p = E
	f = mN
	g = mN
	h = mN
	i = mN
	j = mN
	k = mM
	l = mN
	n = F
	goto a
xS:
	bDy = m.Env.PyObject_SetItem(m, F, aoD, mM)
	a = m.M
	aoE = bDy
	goto xT
xU:
	aoF = *(*int32)(unsafe.Add(a, uint32(mM)))
	if 1073741823 < aoF {
		goto nc
	}
	aoG = aoF + -1
	*(*int32)(unsafe.Add(a, uint32(mM))) = aoG
	if aoG != 0 {
		goto nc
	}
	m.Env.X_Py_Dealloc(m, mM)
	a = m.M
nc:
	ip = m.Env.PyDict_New(m)
	a = m.M
	if ip == 0 {
		L = 1782
		N = E
		O = F
		goto c
	}
	aoH = m.G1
	bDz = *(*int32)(unsafe.Add(a, uint32(aoH)+uint32(_consts[192])))
	bDA = *(*int32)(unsafe.Add(a, uint32(aoH)+uint32(_consts[473])))
	bDB = m.Env.PyDict_SetItem(m, ip, bDz, bDA)
	a = m.M
	if bDB < 0 {
		goto gZ
	}
	vV = m.G1
	Gt = 0
	bDC = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[527])))
	bDD = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[189])))
	bDE = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[1])))
	bDF = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[528])))
	mO = Fn6209(m, vV+798112, Gt, bDC, Gt, bDD, bDE, bDF)
	a = m.M
	if mO == Gt {
		goto gZ
	}
	bDG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mO)+76)) = ip
	vW = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < vW {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(ip))) = vW + 1
	if vW == 1073741823 {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(ip))) = vW
	if vW != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
d4:
	aoI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aoI
	bDH = m.G1
	bDI = *(*int32)(unsafe.Add(a, uint32(bDH)+uint32(_consts[513])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mO
	mP = Fn6211(m, bDI, b+52, -2147483647, aoI)
	a = m.M
	aoJ = *(*int32)(unsafe.Add(a, uint32(mO)))
	if 1073741823 < aoJ {
		goto nd
	}
	aoK = aoJ + -1
	*(*int32)(unsafe.Add(a, uint32(mO))) = aoK
	if aoK != 0 {
		goto nd
	}
	m.Env.X_Py_Dealloc(m, mO)
	a = m.M
nd:
	if mP == 0 {
		jp = 1782
		goto am
	}
	bDJ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bDK = m.G9
	bDL = m.G1
	aoL = *(*int32)(unsafe.Add(a, uint32(bDL)+uint32(_consts[322])))
	if bDJ != bDK {
		goto xV
	}
	bDM = m.Env.PyDict_SetItem(m, F, aoL, mP)
	a = m.M
	aoM = bDM
xW:
	if 0 <= aoM {
		goto xX
	}
	mQ = 0
	e = mQ
	d = b
	o = 1782
	p = E
	f = mQ
	g = mQ
	h = mQ
	i = mQ
	j = mQ
	k = mP
	l = mQ
	n = F
	goto a
xV:
	bDN = m.Env.PyObject_SetItem(m, F, aoL, mP)
	a = m.M
	aoM = bDN
	goto xW
xX:
	aoN = *(*int32)(unsafe.Add(a, uint32(mP)))
	if 1073741823 < aoN {
		goto ne
	}
	aoO = aoN + -1
	*(*int32)(unsafe.Add(a, uint32(mP))) = aoO
	if aoO != 0 {
		goto ne
	}
	m.Env.X_Py_Dealloc(m, mP)
	a = m.M
ne:
	ff = m.Env.PyDict_New(m)
	a = m.M
	if ff == 0 {
		L = 1786
		N = E
		O = F
		goto c
	}
	aoP = m.G1
	bDO = *(*int32)(unsafe.Add(a, uint32(aoP)+uint32(_consts[318])))
	bDP = *(*int32)(unsafe.Add(a, uint32(aoP)+uint32(_consts[321])))
	bDQ = m.Env.PyDict_SetItem(m, ff, bDO, bDP)
	a = m.M
	if bDQ < 0 {
		goto cE
	}
	aoQ = m.G1
	bDR = *(*int32)(unsafe.Add(a, uint32(aoQ)+uint32(_consts[192])))
	bDS = *(*int32)(unsafe.Add(a, uint32(aoQ)+uint32(_consts[257])))
	bDT = m.Env.PyDict_SetItem(m, ff, bDR, bDS)
	a = m.M
	if bDT < 0 {
		goto cE
	}
	vX = m.G1
	Gu = 0
	bDU = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[529])))
	bDV = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[189])))
	bDW = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[1])))
	bDX = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[530])))
	fg = Fn6209(m, vX+798128, Gu, bDU, Gu, bDV, bDW, bDX)
	a = m.M
	if fg == Gu {
		goto cE
	}
	bDY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fg)+76)) = ff
	vY = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < vY {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(ff))) = vY + 1
	if vY == 1073741823 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(ff))) = vY
	if vY != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
d5:
	bDZ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bD0 = m.G9
	bD1 = m.G1
	aoR = *(*int32)(unsafe.Add(a, uint32(bD1)+uint32(_consts[531])))
	if bDZ != bD0 {
		goto xY
	}
	bD2 = m.Env.PyDict_SetItem(m, F, aoR, fg)
	a = m.M
	aoS = bD2
xZ:
	aoT = 0
	if aoT <= aoS {
		goto x0
	}
	BG = 1786
	BH = 0
	BI = fg
	BJ = aoT
d6:
	BK = 0
	Aw = BG
	Ax = BK
	Ay = BH
	Az = BK
	AA = BI
	AB = BK
	AC = F
	AD = BK
	AE = BJ
	goto bl
xY:
	bD3 = m.Env.PyObject_SetItem(m, F, aoR, fg)
	a = m.M
	aoS = bD3
	goto xZ
x1:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cV
	ao3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao3
	q4 = Fn6211(m, vZ, b+52, -2147483647, ao3)
	a = m.M
	ao4 = *(*int32)(unsafe.Add(a, uint32(vZ)))
	if 1073741823 < ao4 {
		goto nf
	}
	ao5 = ao4 + -1
	*(*int32)(unsafe.Add(a, uint32(vZ))) = ao5
	if ao5 != 0 {
		goto nf
	}
	m.Env.X_Py_Dealloc(m, vZ)
	a = m.M
nf:
	if q4 != 0 {
		goto xH
	}
	Gw = BF
	Gx = cV
	goto m4
x0:
	aoU = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < aoU {
		goto ng
	}
	aoV = aoU + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = aoV
	if aoV != 0 {
		goto ng
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
ng:
	aoW = m.G1
	bD4 = *(*int32)(unsafe.Add(a, uint32(aoW)+uint32(_consts[4])))
	bD5 = *(*int32)(unsafe.Add(a, uint32(aoW)+uint32(_consts[507])))
	bD6 = m.G8
	cV = Fn6210(m, bD6, bD5, bD4, F)
	a = m.M
	if cV == 0 {
		L = 1748
		N = E
		O = F
		goto c
	}
	bD7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cV)
	a = m.M
	BF = 1747
	bD8 = m.G1
	bD9 = *(*int32)(unsafe.Add(a, uint32(bD8)+uint32(_consts[60])))
	q3 = Fn6204(m, bD9)
	a = m.M
	if q3 == 0 {
		aoX = 0
		BG = BF
		BH = aoX
		BI = cV
		BJ = aoX
		goto d6
	}
	bEa = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bEa
	Gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Gv
	bEb = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(bEb)+uint32(_consts[532])))
	if mR == 0 {
		BG = BF
		BH = Gv
		BI = cV
		BJ = q3
		goto d6
	}
	aoY = *(*int32)(unsafe.Add(a, uint32(mR)))
	if 1073741823 < aoY {
		goto x2
	}
	*(*int32)(unsafe.Add(a, uint32(mR))) = aoY + 1
x2:
	vZ = m.Env.PyObject_Vectorcall(m, q3, b+52, int32(-2147483648), mR)
	a = m.M
	aoZ = *(*int32)(unsafe.Add(a, uint32(mR)))
	if 1073741823 < aoZ {
		goto nh
	}
	ao0 = aoZ + -1
	*(*int32)(unsafe.Add(a, uint32(mR))) = ao0
	if ao0 != 0 {
		goto nh
	}
	m.Env.X_Py_Dealloc(m, mR)
	a = m.M
nh:
	ao1 = *(*int32)(unsafe.Add(a, uint32(q3)))
	if 1073741823 < ao1 {
		goto ni
	}
	ao2 = ao1 + -1
	*(*int32)(unsafe.Add(a, uint32(q3))) = ao2
	if ao2 != 0 {
		goto ni
	}
	m.Env.X_Py_Dealloc(m, q3)
	a = m.M
ni:
	if vZ != 0 {
		goto x1
	}
	BG = BF
	BH = Gv
	BI = cV
	BJ = 0
	goto d6
xI:
	ao8 = *(*int32)(unsafe.Add(a, uint32(q4)))
	if 1073741823 < ao8 {
		goto nj
	}
	ao9 = ao8 + -1
	*(*int32)(unsafe.Add(a, uint32(q4))) = ao9
	if ao9 != 0 {
		goto nj
	}
	m.Env.X_Py_Dealloc(m, q4)
	a = m.M
nj:
	apa = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < apa {
		goto nk
	}
	apb = apa + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = apb
	if apb != 0 {
		goto nk
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
nk:
	apc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < apc {
		goto nl
	}
	apd = apc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = apd
	if apd != 0 {
		goto nl
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
nl:
	bEf = m.G1
	bEg = *(*int32)(unsafe.Add(a, uint32(bEf)+uint32(_consts[170])))
	dN = Fn6204(m, bEg)
	a = m.M
	if dN == 0 {
		nU = 1790
		goto at
	}
	bEh = m.G1
	bEi = *(*int32)(unsafe.Add(a, uint32(bEh)+uint32(_consts[182])))
	fh = Fn6204(m, bEi)
	a = m.M
	if fh == 0 {
		q6 = 0
		ce = q6
		cf = b
		cg = 1790
		ch = E
		ci = q6
		cj = q6
		ck = q6
		cl = q6
		cm = q6
		cn = dN
		goto R
	}
	bEj = m.G1
	bEk = *(*int32)(unsafe.Add(a, uint32(bEj)+uint32(_consts[169])))
	q7 = Fn6204(m, bEk)
	a = m.M
	if q7 == 0 {
		BL = 0
		aNI = 1790
		aNJ = BL
		aNK = BL
		aNL = BL
		aNM = BL
		goto g0
	}
	bEl = m.G5
	ir = Fn6218(m, q7, bEl)
	a = m.M
	if ir == 0 {
		mS = 0
		r = 1790
		s = mS
		t = mS
		u = mS
		v = q7
		q = fh
		w = mS
		x = dN
		y = mS
		z = mS
		A = mS
		goto b
	}
	ape = *(*int32)(unsafe.Add(a, uint32(q7)))
	if 1073741823 < ape {
		goto nm
	}
	apf = ape + -1
	*(*int32)(unsafe.Add(a, uint32(q7))) = apf
	if apf != 0 {
		goto nm
	}
	m.Env.X_Py_Dealloc(m, q7)
	a = m.M
nm:
	bEm = m.G1
	bEn = *(*int32)(unsafe.Add(a, uint32(bEm)+uint32(_consts[467])))
	q8 = Fn6204(m, bEn)
	a = m.M
	if q8 == 0 {
		Gy = 0
		aNI = 1790
		aNJ = Gy
		aNK = ir
		aNL = Gy
		aNM = Gy
		goto g0
	}
	bEo = m.G5
	q9 = Fn6218(m, q8, bEo)
	a = m.M
	if q9 == 0 {
		ra = 0
		r = 1790
		s = ra
		t = ra
		u = ir
		v = q8
		q = fh
		w = ra
		x = dN
		y = ra
		z = ra
		A = ra
		goto b
	}
	apg = *(*int32)(unsafe.Add(a, uint32(q8)))
	if 1073741823 < apg {
		goto nn
	}
	aph = apg + -1
	*(*int32)(unsafe.Add(a, uint32(q8))) = aph
	if aph != 0 {
		goto nn
	}
	m.Env.X_Py_Dealloc(m, q8)
	a = m.M
nn:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q9
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ir
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fh
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dN
	rb = m.Env.PyTuple_FromArray(m, b+48, int32(4))
	a = m.M
	if rb == 0 {
		rc = 0
		r = 1790
		s = rc
		t = rc
		u = ir
		v = rc
		q = fh
		w = rc
		x = dN
		y = rc
		z = rc
		A = q9
		goto b
	}
	api = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < api {
		goto no
	}
	apj = api + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = apj
	if apj != 0 {
		goto no
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
no:
	apk = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < apk {
		goto np
	}
	apl = apk + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = apl
	if apl != 0 {
		goto np
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
np:
	apm = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < apm {
		goto nq
	}
	apn = apm + -1
	*(*int32)(unsafe.Add(a, uint32(ir))) = apn
	if apn != 0 {
		goto nq
	}
	m.Env.X_Py_Dealloc(m, ir)
	a = m.M
nq:
	apo = *(*int32)(unsafe.Add(a, uint32(q9)))
	if 1073741823 < apo {
		goto nr
	}
	app = apo + -1
	*(*int32)(unsafe.Add(a, uint32(q9))) = app
	if app != 0 {
		goto nr
	}
	m.Env.X_Py_Dealloc(m, q9)
	a = m.M
nr:
	bEp = m.G13
	rd = Fn6205(m, bEp, rb)
	a = m.M
	if rd == 0 {
		is = 0
		e = is
		d = b
		o = 1790
		p = E
		f = is
		g = is
		h = is
		i = is
		j = is
		k = rb
		l = is
		n = is
		goto a
	}
	apq = *(*int32)(unsafe.Add(a, uint32(rb)))
	if 1073741823 < apq {
		goto ns
	}
	apr = apq + -1
	*(*int32)(unsafe.Add(a, uint32(rb))) = apr
	if apr != 0 {
		goto ns
	}
	m.Env.X_Py_Dealloc(m, rb)
	a = m.M
ns:
	aps = m.G1
	bEq = *(*int32)(unsafe.Add(a, uint32(aps)+uint32(_consts[1])))
	bEr = *(*int32)(unsafe.Add(a, uint32(aps)+uint32(_consts[533])))
	bEs = m.Env.PyDict_SetItem(m, bEq, bEr, rd)
	a = m.M
	if !(0 <= bEs) {
		it = 0
		e = it
		d = b
		o = 1790
		p = E
		f = it
		g = it
		h = it
		i = it
		j = it
		k = it
		l = rd
		n = it
		goto a
	}
	apt = *(*int32)(unsafe.Add(a, uint32(rd)))
	if 1073741823 < apt {
		goto nt
	}
	apu = apt + -1
	*(*int32)(unsafe.Add(a, uint32(rd))) = apu
	if apu != 0 {
		goto nt
	}
	m.Env.X_Py_Dealloc(m, rd)
	a = m.M
nt:
	fi = m.Env.PyDict_New(m)
	a = m.M
	if fi == 0 {
		nU = 1793
		goto at
	}
	apv = m.G1
	bEt = *(*int32)(unsafe.Add(a, uint32(apv)+uint32(_consts[328])))
	bEu = *(*int32)(unsafe.Add(a, uint32(apv)+uint32(_consts[182])))
	bEv = m.Env.PyDict_SetItem(m, fi, bEt, bEu)
	a = m.M
	if bEv < 0 {
		goto cF
	}
	apw = m.G1
	bEw = *(*int32)(unsafe.Add(a, uint32(apw)+uint32(_consts[192])))
	bEx = *(*int32)(unsafe.Add(a, uint32(apw)+uint32(_consts[534])))
	bEy = m.Env.PyDict_SetItem(m, fi, bEw, bEx)
	a = m.M
	if bEy < 0 {
		goto cF
	}
	v0 = m.G1
	Gz = 0
	bEz = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[535])))
	bEA = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[189])))
	bEB = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[1])))
	bEC = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[536])))
	iu = Fn6209(m, v0+798144, Gz, bEz, Gz, bEA, bEB, bEC)
	a = m.M
	if iu == Gz {
		goto cF
	}
	bED = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iu)+76)) = fi
	v1 = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < v1 {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = v1 + 1
	if v1 == 1073741823 {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = v1
	if v1 != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
d7:
	apx = m.G1
	bEE = *(*int32)(unsafe.Add(a, uint32(apx)+uint32(_consts[1])))
	bEF = *(*int32)(unsafe.Add(a, uint32(apx)+uint32(_consts[535])))
	bEG = m.Env.PyDict_SetItem(m, bEE, bEF, iu)
	a = m.M
	if !(0 <= bEG) {
		iv = 0
		e = iv
		d = b
		o = 1793
		p = E
		f = iv
		g = iv
		h = iv
		i = iv
		j = iv
		k = iu
		l = iv
		n = iv
		goto a
	}
	apy = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < apy {
		goto nu
	}
	apz = apy + -1
	*(*int32)(unsafe.Add(a, uint32(iu))) = apz
	if apz != 0 {
		goto nu
	}
	m.Env.X_Py_Dealloc(m, iu)
	a = m.M
nu:
	apA = 0
	GA = m.G1
	bEH = *(*int32)(unsafe.Add(a, uint32(GA)+uint32(_consts[4])))
	apB = *(*int32)(unsafe.Add(a, uint32(GA)+uint32(_consts[537])))
	bEI = *(*int32)(unsafe.Add(a, uint32(GA)+uint32(_consts[189])))
	aK = Fn6208(m, apA, bEH, apB, apB, bEI, apA)
	a = m.M
	if aK == 0 {
		nU = 1801
		goto at
	}
	dO = m.Env.PyDict_New(m)
	a = m.M
	if dO == 0 {
		goto g1
	}
	apC = m.G1
	bEJ = *(*int32)(unsafe.Add(a, uint32(apC)+uint32(_consts[468])))
	bEK = *(*int32)(unsafe.Add(a, uint32(apC)+uint32(_consts[426])))
	bEL = m.Env.PyDict_SetItem(m, dO, bEJ, bEK)
	a = m.M
	if bEL < 0 {
		goto bG
	}
	apD = m.G1
	bEM = *(*int32)(unsafe.Add(a, uint32(apD)+uint32(_consts[417])))
	bEN = *(*int32)(unsafe.Add(a, uint32(apD)+uint32(_consts[415])))
	bEO = m.Env.PyDict_SetItem(m, dO, bEM, bEN)
	a = m.M
	if bEO < 0 {
		goto bG
	}
	apE = m.G1
	bEP = *(*int32)(unsafe.Add(a, uint32(apE)+uint32(_consts[538])))
	bEQ = *(*int32)(unsafe.Add(a, uint32(apE)+uint32(_consts[509])))
	bER = m.Env.PyDict_SetItem(m, dO, bEP, bEQ)
	a = m.M
	if bER < 0 {
		goto bG
	}
	bES = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	bET = m.G9
	bEU = m.G1
	apF = *(*int32)(unsafe.Add(a, uint32(bEU)+uint32(_consts[359])))
	if bES != bET {
		goto x3
	}
	bEV = m.Env.PyDict_SetItem(m, aK, apF, dO)
	a = m.M
	apG = bEV
x4:
	if apG < 0 {
		goto bG
	}
	apH = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < apH {
		goto nv
	}
	apI = apH + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = apI
	if apI != 0 {
		goto nv
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
nv:
	bEX = m.G1
	bEY = *(*int32)(unsafe.Add(a, uint32(bEX)+uint32(_consts[61])))
	re = Fn6204(m, bEY)
	a = m.M
	if re != 0 {
		goto x5
	}
	iw = 0
	e = iw
	d = b
	o = 1804
	p = E
	f = iw
	g = iw
	h = iw
	i = iw
	j = iw
	k = aK
	l = iw
	n = iw
	goto a
x3:
	bEW = m.Env.PyObject_SetItem(m, aK, apF, dO)
	a = m.M
	apG = bEW
	goto x4
x5:
	apJ = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = apJ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = apJ
	bEZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bEZ
	GB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = GB
	bE0 = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(bE0)+uint32(_consts[475])))
	if mT == GB {
		apP = re
		goto x6
	}
	apK = *(*int32)(unsafe.Add(a, uint32(mT)))
	if 1073741823 < apK {
		goto x7
	}
	*(*int32)(unsafe.Add(a, uint32(mT))) = apK + 1
x7:
	mU = m.Env.PyObject_Vectorcall(m, re, b+48|4, int32(-2147483648), mT)
	a = m.M
	apL = *(*int32)(unsafe.Add(a, uint32(mT)))
	if 1073741823 < apL {
		goto nw
	}
	apM = apL + -1
	*(*int32)(unsafe.Add(a, uint32(mT))) = apM
	if apM != 0 {
		goto nw
	}
	m.Env.X_Py_Dealloc(m, mT)
	a = m.M
nw:
	apN = *(*int32)(unsafe.Add(a, uint32(re)))
	if 1073741823 < apN {
		goto nx
	}
	apO = apN + -1
	*(*int32)(unsafe.Add(a, uint32(re))) = apO
	if apO != 0 {
		goto nx
	}
	m.Env.X_Py_Dealloc(m, re)
	a = m.M
nx:
	if mU != 0 {
		goto x8
	}
	apP = 0
x6:
	sN = 1804
	sO = 0
	sP = aK
	sQ = apP
	sR = GB
	goto aF
x8:
	bE1 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	bE2 = m.G9
	bE3 = m.G1
	apQ = *(*int32)(unsafe.Add(a, uint32(bE3)+uint32(_consts[538])))
	if bE1 != bE2 {
		goto x9
	}
	bE4 = m.Env.PyDict_SetItem(m, aK, apQ, mU)
	a = m.M
	apR = bE4
ya:
	if 0 <= apR {
		goto yb
	}
	mV = 0
	e = mV
	d = b
	o = 1804
	p = E
	f = mV
	g = mV
	h = mV
	i = mV
	j = mV
	k = aK
	l = mU
	n = mV
	goto a
x9:
	bE5 = m.Env.PyObject_SetItem(m, aK, apQ, mU)
	a = m.M
	apR = bE5
	goto ya
yb:
	apS = *(*int32)(unsafe.Add(a, uint32(mU)))
	if 1073741823 < apS {
		goto ny
	}
	apT = apS + -1
	*(*int32)(unsafe.Add(a, uint32(mU))) = apT
	if apT != 0 {
		goto ny
	}
	m.Env.X_Py_Dealloc(m, mU)
	a = m.M
ny:
	apU = m.G1
	bE6 = *(*int32)(unsafe.Add(a, uint32(apU)+uint32(_consts[4])))
	bE7 = *(*int32)(unsafe.Add(a, uint32(apU)+uint32(_consts[537])))
	bE8 = m.G8
	dP = Fn6210(m, bE8, bE7, bE6, aK)
	a = m.M
	if dP == 0 {
		goto g1
	}
	bE9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dP)
	a = m.M
	GC = 1800
	bFa = m.G1
	bFb = *(*int32)(unsafe.Add(a, uint32(bFa)+uint32(_consts[60])))
	rf = Fn6204(m, bFb)
	a = m.M
	if rf == 0 {
		goto g2
	}
	bFc = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bFc
	GD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = GD
	bFd = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(bFd)+uint32(_consts[539])))
	if mW == 0 {
		zR = rf
		zS = GC
		zT = GD
		zU = aK
		zV = dP
		goto a0
	}
	apV = *(*int32)(unsafe.Add(a, uint32(mW)))
	if 1073741823 < apV {
		goto yc
	}
	*(*int32)(unsafe.Add(a, uint32(mW))) = apV + 1
yc:
	v2 = m.Env.PyObject_Vectorcall(m, rf, b+52, int32(-2147483648), mW)
	a = m.M
	apW = *(*int32)(unsafe.Add(a, uint32(mW)))
	if 1073741823 < apW {
		goto nz
	}
	apX = apW + -1
	*(*int32)(unsafe.Add(a, uint32(mW))) = apX
	if apX != 0 {
		goto nz
	}
	m.Env.X_Py_Dealloc(m, mW)
	a = m.M
nz:
	apY = *(*int32)(unsafe.Add(a, uint32(rf)))
	if 1073741823 < apY {
		goto nA
	}
	apZ = apY + -1
	*(*int32)(unsafe.Add(a, uint32(rf))) = apZ
	if apZ != 0 {
		goto nA
	}
	m.Env.X_Py_Dealloc(m, rf)
	a = m.M
nA:
	if v2 == 0 {
		zR = 0
		zS = GC
		zT = GD
		zU = aK
		zV = dP
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dP
	ap0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap0
	rg = Fn6211(m, v2, b+52, -2147483647, ap0)
	a = m.M
	ap1 = *(*int32)(unsafe.Add(a, uint32(v2)))
	if 1073741823 < ap1 {
		goto nB
	}
	ap2 = ap1 + -1
	*(*int32)(unsafe.Add(a, uint32(v2))) = ap2
	if ap2 != 0 {
		goto nB
	}
	m.Env.X_Py_Dealloc(m, v2)
	a = m.M
nB:
	if rg == 0 {
		goto g2
	}
	ap3 = 0
	ap4 = m.G1
	bFe = *(*int32)(unsafe.Add(a, uint32(ap4)+uint32(_consts[1])))
	bFf = *(*int32)(unsafe.Add(a, uint32(ap4)+uint32(_consts[537])))
	bFg = m.Env.PyDict_SetItem(m, bFe, bFf, rg)
	a = m.M
	if !(ap3 <= bFg) {
		rh = 0
		r = 1801
		s = rh
		t = rh
		u = rh
		v = aK
		q = rg
		w = rh
		x = rh
		y = rh
		z = ap3
		A = dP
		goto b
	}
	ap5 = *(*int32)(unsafe.Add(a, uint32(rg)))
	if 1073741823 < ap5 {
		goto nC
	}
	ap6 = ap5 + -1
	*(*int32)(unsafe.Add(a, uint32(rg))) = ap6
	if ap6 != 0 {
		goto nC
	}
	m.Env.X_Py_Dealloc(m, rg)
	a = m.M
nC:
	ap7 = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < ap7 {
		goto nD
	}
	ap8 = ap7 + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = ap8
	if ap8 != 0 {
		goto nD
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
nD:
	ap9 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ap9 {
		goto nE
	}
	aqa = ap9 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = aqa
	if aqa != 0 {
		goto nE
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
nE:
	bFh = m.G1
	bFi = *(*int32)(unsafe.Add(a, uint32(bFh)+uint32(_consts[169])))
	ri = Fn6204(m, bFi)
	a = m.M
	if ri == 0 {
		ax = 1810
		ay = E
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ri
	bB = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bB == 0 {
		ix = 0
		e = ix
		d = b
		o = 1810
		p = 1
		f = ix
		g = ix
		h = ix
		i = ix
		j = ix
		k = ri
		l = ix
		n = ix
		goto a
	}
	aqb = *(*int32)(unsafe.Add(a, uint32(ri)))
	if 1073741823 < aqb {
		goto nF
	}
	aqc = aqb + -1
	*(*int32)(unsafe.Add(a, uint32(ri))) = aqc
	if aqc != 0 {
		goto nF
	}
	m.Env.X_Py_Dealloc(m, ri)
	a = m.M
nF:
	aqd = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < aqd {
		goto yd
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = aqd + 1
yd:
	H = Fn6206(m, bB)
	a = m.M
	if H == 0 {
		mX = 0
		e = mX
		d = b
		o = 1810
		p = 1
		f = mX
		g = mX
		h = mX
		i = mX
		j = mX
		k = bB
		l = bB
		n = mX
		goto a
	}
	aqe = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < aqe {
		goto nG
	}
	aqf = aqe + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = aqf
	if aqf != 0 {
		goto nG
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
nG:
	K = Fn6207(m, H)
	a = m.M
	if K == 0 {
		iy = 0
		r = 1810
		s = iy
		t = iy
		u = iy
		v = iy
		q = H
		w = iy
		x = iy
		y = iy
		z = iy
		A = bB
		goto b
	}
	aqg = m.G1
	aqh = *(*int32)(unsafe.Add(a, uint32(aqg)+uint32(_consts[540])))
	bFj = *(*int32)(unsafe.Add(a, uint32(aqg)+uint32(_consts[189])))
	D = Fn6208(m, K, H, aqh, aqh, bFj, 0)
	a = m.M
	if D != 0 {
		goto ye
	}
	BM = 0
	aqi = 1810
	aqj = BM
	aqk = BM
	aql = BM
	aqm = BM
yf:
	GF = 0
	r = aqi
	s = GF
	t = aqj
	u = aqk
	v = K
	q = H
	w = aql
	x = GF
	y = aqm
	z = GF
	A = bB
	goto b
nH:
	aqn = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < aqn {
		goto nI
	}
	aqo = aqn + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = aqo
	if aqo != 0 {
		goto nI
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
nI:
	bQ = m.Env.PyDict_New(m)
	a = m.M
	if bQ != 0 {
		goto yg
	}
	aqp = 0
	sF = 1810
	sG = aqp
	sH = aqp
	goto aG
ye:
	if H == bB {
		goto nH
	}
	bFk = m.G1
	bFl = m.Env.PyDict_SetItemString(m, D, bFk+88111, bB)
	a = m.M
	if 0 <= bFl {
		goto nH
	}
	GE = 0
	aqi = 1810
	aqj = GE
	aqk = D
	aql = GE
	aqm = GE
	goto yf
yg:
	aqq = m.G1
	bFm = *(*int32)(unsafe.Add(a, uint32(aqq)+uint32(_consts[541])))
	bFn = *(*int32)(unsafe.Add(a, uint32(aqq)+uint32(_consts[242])))
	bFo = m.Env.PyDict_SetItem(m, bQ, bFm, bFn)
	a = m.M
	if bFo < 0 {
		goto ae
	}
	aqr = m.G1
	bFp = *(*int32)(unsafe.Add(a, uint32(aqr)+uint32(_consts[481])))
	bFq = *(*int32)(unsafe.Add(a, uint32(aqr)+uint32(_consts[441])))
	bFr = m.Env.PyDict_SetItem(m, bQ, bFp, bFq)
	a = m.M
	if bFr < 0 {
		goto ae
	}
	aqs = m.G1
	bFs = *(*int32)(unsafe.Add(a, uint32(aqs)+uint32(_consts[542])))
	bFt = *(*int32)(unsafe.Add(a, uint32(aqs)+uint32(_consts[543])))
	bFu = m.Env.PyDict_SetItem(m, bQ, bFs, bFt)
	a = m.M
	if bFu < 0 {
		goto ae
	}
	aqt = m.G1
	bFv = *(*int32)(unsafe.Add(a, uint32(aqt)+uint32(_consts[544])))
	bFw = *(*int32)(unsafe.Add(a, uint32(aqt)+uint32(_consts[257])))
	bFx = m.Env.PyDict_SetItem(m, bQ, bFv, bFw)
	a = m.M
	if bFx < 0 {
		goto ae
	}
	aqu = m.G1
	bFy = *(*int32)(unsafe.Add(a, uint32(aqu)+uint32(_consts[545])))
	bFz = *(*int32)(unsafe.Add(a, uint32(aqu)+uint32(_consts[546])))
	bFA = m.Env.PyDict_SetItem(m, bQ, bFy, bFz)
	a = m.M
	if bFA < 0 {
		goto ae
	}
	aqv = m.G1
	bFB = *(*int32)(unsafe.Add(a, uint32(aqv)+uint32(_consts[547])))
	bFC = *(*int32)(unsafe.Add(a, uint32(aqv)+uint32(_consts[285])))
	bFD = m.Env.PyDict_SetItem(m, bQ, bFB, bFC)
	a = m.M
	if bFD < 0 {
		goto ae
	}
	aqw = m.G1
	bFE = *(*int32)(unsafe.Add(a, uint32(aqw)+uint32(_consts[548])))
	bFF = *(*int32)(unsafe.Add(a, uint32(aqw)+uint32(_consts[549])))
	bFG = m.Env.PyDict_SetItem(m, bQ, bFE, bFF)
	a = m.M
	if bFG < 0 {
		goto ae
	}
	aqx = m.G1
	bFH = *(*int32)(unsafe.Add(a, uint32(aqx)+uint32(_consts[550])))
	bFI = *(*int32)(unsafe.Add(a, uint32(aqx)+uint32(_consts[285])))
	bFJ = m.Env.PyDict_SetItem(m, bQ, bFH, bFI)
	a = m.M
	if bFJ < 0 {
		goto ae
	}
	bFK = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bFL = m.G9
	bFM = m.G1
	aqy = *(*int32)(unsafe.Add(a, uint32(bFM)+uint32(_consts[359])))
	if bFK != bFL {
		goto yh
	}
	bFN = m.Env.PyDict_SetItem(m, D, aqy, bQ)
	a = m.M
	aqz = bFN
yi:
	if aqz < 0 {
		goto ae
	}
	aqA = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < aqA {
		goto nJ
	}
	aqB = aqA + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aqB
	if aqB != 0 {
		goto nJ
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
nJ:
	GG = 1813
	bFP = m.G1
	bFQ = *(*int32)(unsafe.Add(a, uint32(bFP)+uint32(_consts[61])))
	rj = Fn6204(m, bFQ)
	a = m.M
	if rj == 0 {
		zQ = GG
		goto a4
	}
	aqC = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aqC
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aqC
	bFR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bFR
	aqD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aqD
	bFS = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(bFS)+uint32(_consts[475])))
	if mY != 0 {
		goto yj
	}
	aqJ = rj
yk:
	Dv = GG
	Dw = aqD
	Dx = D
	Dy = K
	Dz = H
	DA = aqJ
	DB = 0
	goto bo
yh:
	bFO = m.Env.PyObject_SetItem(m, D, aqy, bQ)
	a = m.M
	aqz = bFO
	goto yi
yl:
	bFT = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bFU = m.G9
	bFV = m.G1
	aqK = *(*int32)(unsafe.Add(a, uint32(bFV)+uint32(_consts[542])))
	if bFT != bFU {
		goto ym
	}
	bFW = m.Env.PyDict_SetItem(m, D, aqK, mZ)
	a = m.M
	aqL = bFW
yn:
	if 0 <= aqL {
		goto yo
	}
	rk = 0
	r = GG
	s = rk
	t = rk
	u = D
	v = K
	q = H
	w = rk
	x = rk
	y = rk
	z = rk
	A = mZ
	goto b
yj:
	aqE = *(*int32)(unsafe.Add(a, uint32(mY)))
	if 1073741823 < aqE {
		goto yp
	}
	*(*int32)(unsafe.Add(a, uint32(mY))) = aqE + 1
yp:
	mZ = m.Env.PyObject_Vectorcall(m, rj, b+48|4, int32(-2147483648), mY)
	a = m.M
	aqF = *(*int32)(unsafe.Add(a, uint32(mY)))
	if 1073741823 < aqF {
		goto nK
	}
	aqG = aqF + -1
	*(*int32)(unsafe.Add(a, uint32(mY))) = aqG
	if aqG != 0 {
		goto nK
	}
	m.Env.X_Py_Dealloc(m, mY)
	a = m.M
nK:
	aqH = *(*int32)(unsafe.Add(a, uint32(rj)))
	if 1073741823 < aqH {
		goto nL
	}
	aqI = aqH + -1
	*(*int32)(unsafe.Add(a, uint32(rj))) = aqI
	if aqI != 0 {
		goto nL
	}
	m.Env.X_Py_Dealloc(m, rj)
	a = m.M
nL:
	if mZ != 0 {
		goto yl
	}
	aqJ = 0
	goto yk
ym:
	bFX = m.Env.PyObject_SetItem(m, D, aqK, mZ)
	a = m.M
	aqL = bFX
	goto yn
yo:
	aqM = *(*int32)(unsafe.Add(a, uint32(mZ)))
	if 1073741823 < aqM {
		goto nM
	}
	aqN = aqM + -1
	*(*int32)(unsafe.Add(a, uint32(mZ))) = aqN
	if aqN != 0 {
		goto nM
	}
	m.Env.X_Py_Dealloc(m, mZ)
	a = m.M
nM:
	GH = 1816
	bFY = m.G1
	bFZ = *(*int32)(unsafe.Add(a, uint32(bFY)+uint32(_consts[61])))
	iz = Fn6204(m, bFZ)
	a = m.M
	if iz == 0 {
		aNF = GH
		goto g3
	}
	bF0 = m.G1
	bF1 = *(*int32)(unsafe.Add(a, uint32(bF0)+uint32(_consts[42])))
	iA = Fn6204(m, bF1)
	a = m.M
	if iA == 0 {
		BN = 0
		DK = 1817
		DL = iz
		DM = BN
		DN = D
		DO = K
		DP = H
		DQ = BN
		DR = BN
		DS = BN
		goto bm
	}
	bF2 = m.G1
	aqO = *(*int32)(unsafe.Add(a, uint32(bF2)+uint32(_consts[551])))
	bF3 = *(*int32)(unsafe.Add(a, uint32(iA)+4))
	aqP = *(*int32)(unsafe.Add(a, uint32(bF3)+72))
	if aqP == 0 {
		goto yq
	}
	bF4 = m.T0[aqP].(func(*base.Module, int32, int32) int32)(m, iA, aqO)
	a = m.M
	m0 = bF4
yr:
	if m0 != 0 {
		goto ys
	}
	v3 = 0
	r = 1817
	s = iz
	t = v3
	u = D
	v = K
	q = H
	w = v3
	x = iA
	y = v3
	z = v3
	A = v3
	goto b
yq:
	bF5 = m.Env.PyObject_GetAttr(m, iA, aqO)
	a = m.M
	m0 = bF5
	goto yr
ys:
	aqQ = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < aqQ {
		goto nN
	}
	aqR = aqQ + -1
	*(*int32)(unsafe.Add(a, uint32(iA))) = aqR
	if aqR != 0 {
		goto nN
	}
	m.Env.X_Py_Dealloc(m, iA)
	a = m.M
nN:
	aqS = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aqS
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aqS
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = m0
	aqT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aqT
	bF6 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(bF6)+uint32(_consts[552])))
	if m1 != 0 {
		goto yt
	}
	aq2 = iz
	aq3 = m0
yu:
	aq4 = 0
	DK = GH
	DL = aq2
	DM = aqT
	DN = D
	DO = K
	DP = H
	DQ = aq4
	DR = aq4
	DS = aq3
	goto bm
yv:
	bF7 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bF8 = m.G9
	bF9 = m.G1
	aq5 = *(*int32)(unsafe.Add(a, uint32(bF9)+uint32(_consts[544])))
	if bF7 != bF8 {
		goto yw
	}
	bGa = m.Env.PyDict_SetItem(m, D, aq5, m2)
	a = m.M
	aq6 = bGa
yx:
	if 0 <= aq6 {
		goto yy
	}
	rl = 0
	r = GH
	s = rl
	t = rl
	u = D
	v = K
	q = H
	w = rl
	x = rl
	y = rl
	z = rl
	A = m2
	goto b
yt:
	aqU = *(*int32)(unsafe.Add(a, uint32(m1)))
	if 1073741823 < aqU {
		goto yz
	}
	*(*int32)(unsafe.Add(a, uint32(m1))) = aqU + 1
yz:
	m2 = m.Env.PyObject_Vectorcall(m, iz, b+48|4, int32(-2147483648), m1)
	a = m.M
	aqV = *(*int32)(unsafe.Add(a, uint32(m0)))
	if 1073741823 < aqV {
		goto nO
	}
	aqW = aqV + -1
	*(*int32)(unsafe.Add(a, uint32(m0))) = aqW
	if aqW != 0 {
		goto nO
	}
	m.Env.X_Py_Dealloc(m, m0)
	a = m.M
nO:
	aqX = *(*int32)(unsafe.Add(a, uint32(m1)))
	if 1073741823 < aqX {
		goto nP
	}
	aqY = aqX + -1
	*(*int32)(unsafe.Add(a, uint32(m1))) = aqY
	if aqY != 0 {
		goto nP
	}
	m.Env.X_Py_Dealloc(m, m1)
	a = m.M
nP:
	aqZ = *(*int32)(unsafe.Add(a, uint32(iz)))
	if 1073741823 < aqZ {
		goto nQ
	}
	aq0 = aqZ + -1
	*(*int32)(unsafe.Add(a, uint32(iz))) = aq0
	if aq0 != 0 {
		goto nQ
	}
	m.Env.X_Py_Dealloc(m, iz)
	a = m.M
nQ:
	if m2 != 0 {
		goto yv
	}
	aq1 = 0
	aq2 = aq1
	aq3 = aq1
	goto yu
yw:
	bGb = m.Env.PyObject_SetItem(m, D, aq5, m2)
	a = m.M
	aq6 = bGb
	goto yx
yy:
	aq7 = *(*int32)(unsafe.Add(a, uint32(m2)))
	if 1073741823 < aq7 {
		goto nR
	}
	aq8 = aq7 + -1
	*(*int32)(unsafe.Add(a, uint32(m2))) = aq8
	if aq8 != 0 {
		goto nR
	}
	m.Env.X_Py_Dealloc(m, m2)
	a = m.M
nR:
	BO = 1819
	bGc = m.G1
	bGd = *(*int32)(unsafe.Add(a, uint32(bGc)+uint32(_consts[61])))
	rm = Fn6204(m, bGd)
	a = m.M
	if rm == 0 {
		zQ = BO
		goto a4
	}
	aq9 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq9
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq9
	bGe = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bGe
	BP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = BP
	bGf = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(bGf)+uint32(_consts[552])))
	if m3 == BP {
		IE = BO
		IF = BP
		IG = rm
		goto cG
	}
	ara = *(*int32)(unsafe.Add(a, uint32(m3)))
	if 1073741823 < ara {
		goto yA
	}
	*(*int32)(unsafe.Add(a, uint32(m3))) = ara + 1
yA:
	m4 = m.Env.PyObject_Vectorcall(m, rm, b+48|4, int32(-2147483648), m3)
	a = m.M
	arb = *(*int32)(unsafe.Add(a, uint32(m3)))
	if 1073741823 < arb {
		goto nS
	}
	arc = arb + -1
	*(*int32)(unsafe.Add(a, uint32(m3))) = arc
	if arc != 0 {
		goto nS
	}
	m.Env.X_Py_Dealloc(m, m3)
	a = m.M
nS:
	ard = *(*int32)(unsafe.Add(a, uint32(rm)))
	if 1073741823 < ard {
		goto nT
	}
	are = ard + -1
	*(*int32)(unsafe.Add(a, uint32(rm))) = are
	if are != 0 {
		goto nT
	}
	m.Env.X_Py_Dealloc(m, rm)
	a = m.M
nT:
	if m4 == 0 {
		aNt = BO
		aNu = BP
		goto g5
	}
	bGg = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bGh = m.G9
	bGi = m.G1
	arf = *(*int32)(unsafe.Add(a, uint32(bGi)+uint32(_consts[545])))
	if bGg != bGh {
		goto yB
	}
	bGj = m.Env.PyDict_SetItem(m, D, arf, m4)
	a = m.M
	arg = bGj
yC:
	if 0 <= arg {
		goto yD
	}
	rn = 0
	r = BO
	s = rn
	t = rn
	u = D
	v = K
	q = H
	w = rn
	x = rn
	y = rn
	z = rn
	A = m4
	goto b
yB:
	bGk = m.Env.PyObject_SetItem(m, D, arf, m4)
	a = m.M
	arg = bGk
	goto yC
yD:
	arh = *(*int32)(unsafe.Add(a, uint32(m4)))
	if 1073741823 < arh {
		goto nU
	}
	ari = arh + -1
	*(*int32)(unsafe.Add(a, uint32(m4))) = ari
	if ari != 0 {
		goto nU
	}
	m.Env.X_Py_Dealloc(m, m4)
	a = m.M
nU:
	BQ = 1822
	bGl = m.G1
	bGm = *(*int32)(unsafe.Add(a, uint32(bGl)+uint32(_consts[61])))
	ro = Fn6204(m, bGm)
	a = m.M
	if ro == 0 {
		zQ = BQ
		goto a4
	}
	arj = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = arj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = arj
	bGn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bGn
	GI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = GI
	bGo = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(bGo)+uint32(_consts[475])))
	if m5 == 0 {
		sF = BQ
		sG = GI
		sH = ro
		goto aG
	}
	ark = *(*int32)(unsafe.Add(a, uint32(m5)))
	if 1073741823 < ark {
		goto yE
	}
	*(*int32)(unsafe.Add(a, uint32(m5))) = ark + 1
yE:
	m6 = m.Env.PyObject_Vectorcall(m, ro, b+48|4, int32(-2147483648), m5)
	a = m.M
	arl = *(*int32)(unsafe.Add(a, uint32(m5)))
	if 1073741823 < arl {
		goto nV
	}
	arm = arl + -1
	*(*int32)(unsafe.Add(a, uint32(m5))) = arm
	if arm != 0 {
		goto nV
	}
	m.Env.X_Py_Dealloc(m, m5)
	a = m.M
nV:
	arn = *(*int32)(unsafe.Add(a, uint32(ro)))
	if 1073741823 < arn {
		goto nW
	}
	aro = arn + -1
	*(*int32)(unsafe.Add(a, uint32(ro))) = aro
	if aro != 0 {
		goto nW
	}
	m.Env.X_Py_Dealloc(m, ro)
	a = m.M
nW:
	if m6 == 0 {
		sF = BQ
		sG = GI
		sH = 0
		goto aG
	}
	bGp = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bGq = m.G9
	bGr = m.G1
	arp = *(*int32)(unsafe.Add(a, uint32(bGr)+uint32(_consts[547])))
	if bGp != bGq {
		goto yF
	}
	bGs = m.Env.PyDict_SetItem(m, D, arp, m6)
	a = m.M
	arq = bGs
yG:
	if 0 <= arq {
		goto yH
	}
	rp = 0
	r = BQ
	s = rp
	t = rp
	u = D
	v = K
	q = H
	w = rp
	x = rp
	y = rp
	z = rp
	A = m6
	goto b
yF:
	bGt = m.Env.PyObject_SetItem(m, D, arp, m6)
	a = m.M
	arq = bGt
	goto yG
yH:
	arr = *(*int32)(unsafe.Add(a, uint32(m6)))
	if 1073741823 < arr {
		goto nX
	}
	ars = arr + -1
	*(*int32)(unsafe.Add(a, uint32(m6))) = ars
	if ars != 0 {
		goto nX
	}
	m.Env.X_Py_Dealloc(m, m6)
	a = m.M
nX:
	GJ = 1825
	bGu = m.G1
	bGv = *(*int32)(unsafe.Add(a, uint32(bGu)+uint32(_consts[61])))
	rq = Fn6204(m, bGv)
	a = m.M
	if rq == 0 {
		zQ = GJ
		goto a4
	}
	art = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = art
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = art
	bGw = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bGw
	aru = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aru
	bGx = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(bGx)+uint32(_consts[552])))
	if m7 != 0 {
		goto yI
	}
	arA = rq
yJ:
	GK = 0
	DK = GJ
	DL = arA
	DM = aru
	DN = D
	DO = K
	DP = H
	DQ = GK
	DR = GK
	DS = GK
	goto bm
yK:
	bGy = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bGz = m.G9
	bGA = m.G1
	arB = *(*int32)(unsafe.Add(a, uint32(bGA)+uint32(_consts[548])))
	if bGy != bGz {
		goto yL
	}
	bGB = m.Env.PyDict_SetItem(m, D, arB, m8)
	a = m.M
	arC = bGB
yM:
	if 0 <= arC {
		goto yN
	}
	rr = 0
	r = GJ
	s = rr
	t = rr
	u = D
	v = K
	q = H
	w = rr
	x = rr
	y = rr
	z = rr
	A = m8
	goto b
yI:
	arv = *(*int32)(unsafe.Add(a, uint32(m7)))
	if 1073741823 < arv {
		goto yO
	}
	*(*int32)(unsafe.Add(a, uint32(m7))) = arv + 1
yO:
	m8 = m.Env.PyObject_Vectorcall(m, rq, b+48|4, int32(-2147483648), m7)
	a = m.M
	arw = *(*int32)(unsafe.Add(a, uint32(m7)))
	if 1073741823 < arw {
		goto nY
	}
	arx = arw + -1
	*(*int32)(unsafe.Add(a, uint32(m7))) = arx
	if arx != 0 {
		goto nY
	}
	m.Env.X_Py_Dealloc(m, m7)
	a = m.M
nY:
	ary = *(*int32)(unsafe.Add(a, uint32(rq)))
	if 1073741823 < ary {
		goto nZ
	}
	arz = ary + -1
	*(*int32)(unsafe.Add(a, uint32(rq))) = arz
	if arz != 0 {
		goto nZ
	}
	m.Env.X_Py_Dealloc(m, rq)
	a = m.M
nZ:
	if m8 != 0 {
		goto yK
	}
	arA = 0
	goto yJ
yL:
	bGC = m.Env.PyObject_SetItem(m, D, arB, m8)
	a = m.M
	arC = bGC
	goto yM
yN:
	arD = *(*int32)(unsafe.Add(a, uint32(m8)))
	if 1073741823 < arD {
		goto n0
	}
	arE = arD + -1
	*(*int32)(unsafe.Add(a, uint32(m8))) = arE
	if arE != 0 {
		goto n0
	}
	m.Env.X_Py_Dealloc(m, m8)
	a = m.M
n0:
	BR = 1828
	bGD = m.G1
	bGE = *(*int32)(unsafe.Add(a, uint32(bGD)+uint32(_consts[61])))
	rs = Fn6204(m, bGE)
	a = m.M
	if rs == 0 {
		zQ = BR
		goto a4
	}
	arF = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = arF
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = arF
	bGF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bGF
	BS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = BS
	bGG = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(bGG)+uint32(_consts[475])))
	if m9 == BS {
		IE = BR
		IF = BS
		IG = rs
		goto cG
	}
	arG = *(*int32)(unsafe.Add(a, uint32(m9)))
	if 1073741823 < arG {
		goto yP
	}
	*(*int32)(unsafe.Add(a, uint32(m9))) = arG + 1
yP:
	na = m.Env.PyObject_Vectorcall(m, rs, b+48|4, int32(-2147483648), m9)
	a = m.M
	arH = *(*int32)(unsafe.Add(a, uint32(m9)))
	if 1073741823 < arH {
		goto n1
	}
	arI = arH + -1
	*(*int32)(unsafe.Add(a, uint32(m9))) = arI
	if arI != 0 {
		goto n1
	}
	m.Env.X_Py_Dealloc(m, m9)
	a = m.M
n1:
	arJ = *(*int32)(unsafe.Add(a, uint32(rs)))
	if 1073741823 < arJ {
		goto n2
	}
	arK = arJ + -1
	*(*int32)(unsafe.Add(a, uint32(rs))) = arK
	if arK != 0 {
		goto n2
	}
	m.Env.X_Py_Dealloc(m, rs)
	a = m.M
n2:
	if na == 0 {
		aNt = BR
		aNu = BS
		goto g5
	}
	bGH = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bGI = m.G9
	bGJ = m.G1
	arL = *(*int32)(unsafe.Add(a, uint32(bGJ)+uint32(_consts[550])))
	if bGH != bGI {
		goto yQ
	}
	bGK = m.Env.PyDict_SetItem(m, D, arL, na)
	a = m.M
	arM = bGK
yR:
	if 0 <= arM {
		goto yS
	}
	rt = 0
	r = BR
	s = rt
	t = rt
	u = D
	v = K
	q = H
	w = rt
	x = rt
	y = rt
	z = rt
	A = na
	goto b
yQ:
	bGL = m.Env.PyObject_SetItem(m, D, arL, na)
	a = m.M
	arM = bGL
	goto yR
yS:
	arN = *(*int32)(unsafe.Add(a, uint32(na)))
	if 1073741823 < arN {
		goto n3
	}
	arO = arN + -1
	*(*int32)(unsafe.Add(a, uint32(na))) = arO
	if arO != 0 {
		goto n3
	}
	m.Env.X_Py_Dealloc(m, na)
	a = m.M
n3:
	iB = m.Env.PyDict_New(m)
	a = m.M
	if iB == 0 {
		arP = 0
		sF = 1832
		sG = arP
		sH = arP
		goto aG
	}
	arQ = m.G1
	bGM = *(*int32)(unsafe.Add(a, uint32(arQ)+uint32(_consts[192])))
	bGN = *(*int32)(unsafe.Add(a, uint32(arQ)+uint32(_consts[546])))
	bGO = m.Env.PyDict_SetItem(m, iB, bGM, bGN)
	a = m.M
	if bGO < 0 {
		goto g6
	}
	v4 = m.G1
	GL = 0
	bGP = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[553])))
	bGQ = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[189])))
	bGR = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[1])))
	bGS = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[554])))
	fj = Fn6209(m, v4+798160, GL, bGP, GL, bGQ, bGR, bGS)
	a = m.M
	if fj == GL {
		goto g6
	}
	bGT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fj)+76)) = iB
	v5 = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < v5 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(iB))) = v5 + 1
	if v5 == 1073741823 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(iB))) = v5
	if v5 != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, iB)
	a = m.M
d8:
	bGU = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bGV = m.G9
	bGW = m.G1
	arR = *(*int32)(unsafe.Add(a, uint32(bGW)+uint32(_consts[555])))
	if bGU != bGV {
		goto yT
	}
	bGX = m.Env.PyDict_SetItem(m, D, arR, fj)
	a = m.M
	arS = bGX
yU:
	if 0 <= arS {
		goto yV
	}
	ru = 0
	r = 1832
	s = ru
	t = ru
	u = D
	v = K
	q = H
	w = ru
	x = fj
	y = ru
	z = ru
	A = ru
	goto b
yT:
	bGY = m.Env.PyObject_SetItem(m, D, arR, fj)
	a = m.M
	arS = bGY
	goto yU
yV:
	arT = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < arT {
		goto n4
	}
	arU = arT + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = arU
	if arU != 0 {
		goto n4
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
n4:
	fk = m.Env.PyDict_New(m)
	a = m.M
	if fk == 0 {
		arV = 0
		sF = 1865
		sG = arV
		sH = arV
		goto aG
	}
	arW = m.G1
	bGZ = *(*int32)(unsafe.Add(a, uint32(arW)+uint32(_consts[503])))
	bG0 = *(*int32)(unsafe.Add(a, uint32(arW)+uint32(_consts[537])))
	bG1 = m.Env.PyDict_SetItem(m, fk, bGZ, bG0)
	a = m.M
	if bG1 < 0 {
		goto cH
	}
	arX = m.G1
	bG2 = *(*int32)(unsafe.Add(a, uint32(arX)+uint32(_consts[192])))
	bG3 = *(*int32)(unsafe.Add(a, uint32(arX)+uint32(_consts[467])))
	bG4 = m.Env.PyDict_SetItem(m, fk, bG2, bG3)
	a = m.M
	if bG4 < 0 {
		goto cH
	}
	v6 = m.G1
	GM = 0
	bG5 = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[556])))
	bG6 = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[189])))
	bG7 = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[1])))
	bG8 = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[557])))
	fl = Fn6209(m, v6+798176, GM, bG5, GM, bG6, bG7, bG8)
	a = m.M
	if fl == GM {
		goto cH
	}
	bG9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fl)+76)) = fk
	v7 = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < v7 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = v7 + 1
	if v7 == 1073741823 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = v7
	if v7 != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
d9:
	bHa = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bHb = m.G9
	bHc = m.G1
	arY = *(*int32)(unsafe.Add(a, uint32(bHc)+uint32(_consts[558])))
	if bHa != bHb {
		goto yW
	}
	bHd = m.Env.PyDict_SetItem(m, D, arY, fl)
	a = m.M
	arZ = bHd
yX:
	if 0 <= arZ {
		goto yY
	}
	rv = 0
	r = 1865
	s = rv
	t = rv
	u = D
	v = K
	q = H
	w = rv
	x = rv
	y = rv
	z = rv
	A = fl
	goto b
yW:
	bHe = m.Env.PyObject_SetItem(m, D, arY, fl)
	a = m.M
	arZ = bHe
	goto yX
yY:
	ar0 = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < ar0 {
		goto n5
	}
	ar1 = ar0 + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = ar1
	if ar1 != 0 {
		goto n5
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
n5:
	iC = m.Env.PyDict_New(m)
	a = m.M
	if iC == 0 {
		gs = 1878
		gt = 0
		goto af
	}
	ar2 = m.G1
	bHf = *(*int32)(unsafe.Add(a, uint32(ar2)+uint32(_consts[192])))
	bHg = *(*int32)(unsafe.Add(a, uint32(ar2)+uint32(_consts[549])))
	bHh = m.Env.PyDict_SetItem(m, iC, bHf, bHg)
	a = m.M
	if bHh < 0 {
		goto g7
	}
	v8 = m.G1
	GN = 0
	bHi = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[559])))
	bHj = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[189])))
	bHk = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[1])))
	bHl = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[560])))
	fm = Fn6209(m, v8+798192, GN, bHi, GN, bHj, bHk, bHl)
	a = m.M
	if fm == GN {
		goto g7
	}
	bHm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fm)+76)) = iC
	v9 = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < v9 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(iC))) = v9 + 1
	if v9 == 1073741823 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(iC))) = v9
	if v9 != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, iC)
	a = m.M
ea:
	bHn = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bHo = m.G9
	bHp = m.G1
	ar3 = *(*int32)(unsafe.Add(a, uint32(bHp)+uint32(_consts[561])))
	if bHn != bHo {
		goto yZ
	}
	bHq = m.Env.PyDict_SetItem(m, D, ar3, fm)
	a = m.M
	ar4 = bHq
y0:
	if 0 <= ar4 {
		goto y1
	}
	rw = 0
	r = 1878
	s = rw
	t = rw
	u = D
	v = K
	q = H
	w = rw
	x = fm
	y = rw
	z = rw
	A = rw
	goto b
yZ:
	bHr = m.Env.PyObject_SetItem(m, D, ar3, fm)
	a = m.M
	ar4 = bHr
	goto y0
y1:
	ar5 = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < ar5 {
		goto n6
	}
	ar6 = ar5 + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = ar6
	if ar6 != 0 {
		goto n6
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
n6:
	fn = m.Env.PyDict_New(m)
	a = m.M
	if fn == 0 {
		gs = 1910
		gt = 0
		goto af
	}
	ar7 = m.G1
	bHs = *(*int32)(unsafe.Add(a, uint32(ar7)+uint32(_consts[416])))
	bHt = *(*int32)(unsafe.Add(a, uint32(ar7)+uint32(_consts[169])))
	bHu = m.Env.PyDict_SetItem(m, fn, bHs, bHt)
	a = m.M
	if bHu < 0 {
		goto cI
	}
	ar8 = m.G1
	bHv = *(*int32)(unsafe.Add(a, uint32(ar8)+uint32(_consts[192])))
	bHw = *(*int32)(unsafe.Add(a, uint32(ar8)+uint32(_consts[509])))
	bHx = m.Env.PyDict_SetItem(m, fn, bHv, bHw)
	a = m.M
	if bHx < 0 {
		goto cI
	}
	wa = m.G1
	GO = 0
	bHy = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[562])))
	bHz = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[189])))
	bHA = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[1])))
	bHB = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[563])))
	fo = Fn6209(m, wa+798208, GO, bHy, GO, bHz, bHA, bHB)
	a = m.M
	if fo == GO {
		goto cI
	}
	bHC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fo)+76)) = fn
	wb = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < wb {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = wb + 1
	if wb == 1073741823 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = wb
	if wb != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
eb:
	bHD = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bHE = m.G9
	bHF = m.G1
	ar9 = *(*int32)(unsafe.Add(a, uint32(bHF)+uint32(_consts[564])))
	if bHD != bHE {
		goto y2
	}
	bHG = m.Env.PyDict_SetItem(m, D, ar9, fo)
	a = m.M
	asa = bHG
y3:
	if 0 <= asa {
		goto y4
	}
	rx = 0
	r = 1910
	s = rx
	t = rx
	u = D
	v = K
	q = H
	w = rx
	x = rx
	y = rx
	z = rx
	A = fo
	goto b
y2:
	bHH = m.Env.PyObject_SetItem(m, D, ar9, fo)
	a = m.M
	asa = bHH
	goto y3
y4:
	asb = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < asb {
		goto n7
	}
	asc = asb + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = asc
	if asc != 0 {
		goto n7
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
n7:
	fp = m.Env.PyDict_New(m)
	a = m.M
	if fp == 0 {
		gs = 1985
		gt = 0
		goto af
	}
	asd = m.G1
	bHI = *(*int32)(unsafe.Add(a, uint32(asd)+uint32(_consts[320])))
	bHJ = *(*int32)(unsafe.Add(a, uint32(asd)+uint32(_consts[321])))
	bHK = m.Env.PyDict_SetItem(m, fp, bHI, bHJ)
	a = m.M
	if bHK < 0 {
		goto cJ
	}
	ase = m.G1
	bHL = *(*int32)(unsafe.Add(a, uint32(ase)+uint32(_consts[192])))
	bHM = *(*int32)(unsafe.Add(a, uint32(ase)+uint32(_consts[275])))
	bHN = m.Env.PyDict_SetItem(m, fp, bHL, bHM)
	a = m.M
	if bHN < 0 {
		goto cJ
	}
	wc = m.G1
	GP = 0
	bHO = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[565])))
	bHP = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[189])))
	bHQ = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[1])))
	bHR = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[566])))
	fq = Fn6209(m, wc+798224, GP, bHO, GP, bHP, bHQ, bHR)
	a = m.M
	if fq == GP {
		goto cJ
	}
	bHS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fq)+76)) = fp
	wd = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < wd {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = wd + 1
	if wd == 1073741823 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = wd
	if wd != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
ec:
	bHT = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bHU = m.G9
	bHV = m.G1
	asf = *(*int32)(unsafe.Add(a, uint32(bHV)+uint32(_consts[567])))
	if bHT != bHU {
		goto y5
	}
	bHW = m.Env.PyDict_SetItem(m, D, asf, fq)
	a = m.M
	asg = bHW
y6:
	if 0 <= asg {
		goto y7
	}
	ry = 0
	r = 1985
	s = ry
	t = ry
	u = D
	v = K
	q = H
	w = ry
	x = fq
	y = ry
	z = ry
	A = ry
	goto b
y5:
	bHX = m.Env.PyObject_SetItem(m, D, asf, fq)
	a = m.M
	asg = bHX
	goto y6
y7:
	ash = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < ash {
		goto n8
	}
	asi = ash + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = asi
	if asi != 0 {
		goto n8
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
n8:
	fr = m.Env.PyDict_New(m)
	a = m.M
	if fr == 0 {
		gs = 2006
		gt = 0
		goto af
	}
	asj = m.G1
	bHY = *(*int32)(unsafe.Add(a, uint32(asj)+uint32(_consts[328])))
	bHZ = *(*int32)(unsafe.Add(a, uint32(asj)+uint32(_consts[182])))
	bH0 = m.Env.PyDict_SetItem(m, fr, bHY, bHZ)
	a = m.M
	if bH0 < 0 {
		goto cK
	}
	ask = m.G1
	bH1 = *(*int32)(unsafe.Add(a, uint32(ask)+uint32(_consts[192])))
	bH2 = *(*int32)(unsafe.Add(a, uint32(ask)+uint32(_consts[533])))
	bH3 = m.Env.PyDict_SetItem(m, fr, bH1, bH2)
	a = m.M
	if bH3 < 0 {
		goto cK
	}
	we = m.G1
	GQ = 0
	bH4 = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[568])))
	bH5 = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[189])))
	bH6 = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[1])))
	bH7 = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[569])))
	fs = Fn6209(m, we+798240, GQ, bH4, GQ, bH5, bH6, bH7)
	a = m.M
	if fs == GQ {
		goto cK
	}
	bH8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fs)+76)) = fr
	wf = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < wf {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(fr))) = wf + 1
	if wf == 1073741823 {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(fr))) = wf
	if wf != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
ed:
	bH9 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bIa = m.G9
	bIb = m.G1
	asl = *(*int32)(unsafe.Add(a, uint32(bIb)+uint32(_consts[570])))
	if bH9 != bIa {
		goto y8
	}
	bIc = m.Env.PyDict_SetItem(m, D, asl, fs)
	a = m.M
	asm = bIc
y9:
	if 0 <= asm {
		goto za
	}
	rz = 0
	r = 2006
	s = rz
	t = rz
	u = D
	v = K
	q = H
	w = rz
	x = rz
	y = rz
	z = rz
	A = fs
	goto b
y8:
	bId = m.Env.PyObject_SetItem(m, D, asl, fs)
	a = m.M
	asm = bId
	goto y9
za:
	asn = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < asn {
		goto n9
	}
	aso = asn + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = aso
	if aso != 0 {
		goto n9
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
n9:
	ft = m.Env.PyDict_New(m)
	a = m.M
	if ft == 0 {
		gs = 2058
		gt = 0
		goto af
	}
	asp = m.G1
	bIe = *(*int32)(unsafe.Add(a, uint32(asp)+uint32(_consts[328])))
	bIf = *(*int32)(unsafe.Add(a, uint32(asp)+uint32(_consts[182])))
	bIg = m.Env.PyDict_SetItem(m, ft, bIe, bIf)
	a = m.M
	if bIg < 0 {
		goto cL
	}
	asq = m.G1
	bIh = *(*int32)(unsafe.Add(a, uint32(asq)+uint32(_consts[192])))
	bIi = *(*int32)(unsafe.Add(a, uint32(asq)+uint32(_consts[329])))
	bIj = m.Env.PyDict_SetItem(m, ft, bIh, bIi)
	a = m.M
	if bIj < 0 {
		goto cL
	}
	wg = m.G1
	GR = 0
	bIk = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[571])))
	bIl = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[189])))
	bIm = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[1])))
	bIn = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[572])))
	fu = Fn6209(m, wg+798256, GR, bIk, GR, bIl, bIm, bIn)
	a = m.M
	if fu == GR {
		goto cL
	}
	bIo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fu)+76)) = ft
	wh = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < wh {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = wh + 1
	if wh == 1073741823 {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = wh
	if wh != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
ee:
	bIp = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bIq = m.G9
	bIr = m.G1
	asr = *(*int32)(unsafe.Add(a, uint32(bIr)+uint32(_consts[332])))
	if bIp != bIq {
		goto zb
	}
	bIs = m.Env.PyDict_SetItem(m, D, asr, fu)
	a = m.M
	ass = bIs
zc:
	if 0 <= ass {
		goto zd
	}
	rA = 0
	r = 2058
	s = rA
	t = rA
	u = D
	v = K
	q = H
	w = rA
	x = fu
	y = rA
	z = rA
	A = rA
	goto b
zb:
	bIt = m.Env.PyObject_SetItem(m, D, asr, fu)
	a = m.M
	ass = bIt
	goto zc
zd:
	ast = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < ast {
		goto oa
	}
	asu = ast + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = asu
	if asu != 0 {
		goto oa
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
oa:
	cW = m.Env.PyDict_New(m)
	a = m.M
	if cW == 0 {
		gs = 2091
		gt = 0
		goto af
	}
	asv = m.G1
	bIu = *(*int32)(unsafe.Add(a, uint32(asv)+uint32(_consts[328])))
	bIv = *(*int32)(unsafe.Add(a, uint32(asv)+uint32(_consts[182])))
	bIw = m.Env.PyDict_SetItem(m, cW, bIu, bIv)
	a = m.M
	if bIw < 0 {
		goto a5
	}
	asw = m.G1
	bIx = *(*int32)(unsafe.Add(a, uint32(asw)+uint32(_consts[435])))
	bIy = *(*int32)(unsafe.Add(a, uint32(asw)+uint32(_consts[181])))
	bIz = m.Env.PyDict_SetItem(m, cW, bIx, bIy)
	a = m.M
	if bIz < 0 {
		goto a5
	}
	asx = m.G1
	bIA = *(*int32)(unsafe.Add(a, uint32(asx)+uint32(_consts[436])))
	bIB = *(*int32)(unsafe.Add(a, uint32(asx)+uint32(_consts[437])))
	bIC = m.Env.PyDict_SetItem(m, cW, bIA, bIB)
	a = m.M
	if bIC < 0 {
		goto a5
	}
	asy = m.G1
	bID = *(*int32)(unsafe.Add(a, uint32(asy)+uint32(_consts[192])))
	bIE = *(*int32)(unsafe.Add(a, uint32(asy)+uint32(_consts[193])))
	bIF = m.Env.PyDict_SetItem(m, cW, bID, bIE)
	a = m.M
	if bIF < 0 {
		goto a5
	}
	wi = m.G1
	bIG = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[573])))
	asz = 0
	bIH = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[189])))
	bII = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[1])))
	bIJ = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[574])))
	fv = Fn6209(m, wi+798272, 8, bIG, asz, bIH, bII, bIJ)
	a = m.M
	if fv == asz {
		goto a5
	}
	bIK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fv)+76)) = cW
	wj = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < wj {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = wj + 1
	if wj == 1073741823 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = wj
	if wj != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
ef:
	bIL = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bIM = m.G9
	bIN = m.G1
	asA = *(*int32)(unsafe.Add(a, uint32(bIN)+uint32(_consts[440])))
	if bIL != bIM {
		goto ze
	}
	bIO = m.Env.PyDict_SetItem(m, D, asA, fv)
	a = m.M
	asB = bIO
zf:
	if 0 <= asB {
		goto zg
	}
	rB = 0
	r = 2091
	s = rB
	t = rB
	u = D
	v = K
	q = H
	w = rB
	x = rB
	y = rB
	z = rB
	A = fv
	goto b
ze:
	bIP = m.Env.PyObject_SetItem(m, D, asA, fv)
	a = m.M
	asB = bIP
	goto zf
zg:
	asC = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < asC {
		goto ob
	}
	asD = asC + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = asD
	if asD != 0 {
		goto ob
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
ob:
	cX = m.Env.PyDict_New(m)
	a = m.M
	if cX == 0 {
		gs = 2096
		gt = 0
		goto af
	}
	asE = m.G1
	bIQ = *(*int32)(unsafe.Add(a, uint32(asE)+uint32(_consts[328])))
	bIR = *(*int32)(unsafe.Add(a, uint32(asE)+uint32(_consts[182])))
	bIS = m.Env.PyDict_SetItem(m, cX, bIQ, bIR)
	a = m.M
	if bIS < 0 {
		goto a6
	}
	asF = m.G1
	bIT = *(*int32)(unsafe.Add(a, uint32(asF)+uint32(_consts[435])))
	bIU = *(*int32)(unsafe.Add(a, uint32(asF)+uint32(_consts[181])))
	bIV = m.Env.PyDict_SetItem(m, cX, bIT, bIU)
	a = m.M
	if bIV < 0 {
		goto a6
	}
	asG = m.G1
	bIW = *(*int32)(unsafe.Add(a, uint32(asG)+uint32(_consts[436])))
	bIX = *(*int32)(unsafe.Add(a, uint32(asG)+uint32(_consts[437])))
	bIY = m.Env.PyDict_SetItem(m, cX, bIW, bIX)
	a = m.M
	if bIY < 0 {
		goto a6
	}
	asH = m.G1
	bIZ = *(*int32)(unsafe.Add(a, uint32(asH)+uint32(_consts[192])))
	bI0 = *(*int32)(unsafe.Add(a, uint32(asH)+uint32(_consts[193])))
	bI1 = m.Env.PyDict_SetItem(m, cX, bIZ, bI0)
	a = m.M
	if bI1 < 0 {
		goto a6
	}
	wk = m.G1
	bI2 = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[575])))
	asI = 0
	bI3 = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[189])))
	bI4 = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[1])))
	bI5 = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[576])))
	fw = Fn6209(m, wk+798288, 8, bI2, asI, bI3, bI4, bI5)
	a = m.M
	if fw == asI {
		goto a6
	}
	bI6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fw)+76)) = cX
	wl = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < wl {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = wl + 1
	if wl == 1073741823 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = wl
	if wl != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
eg:
	bI7 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bI8 = m.G9
	bI9 = m.G1
	asJ = *(*int32)(unsafe.Add(a, uint32(bI9)+uint32(_consts[577])))
	if bI7 != bI8 {
		goto zh
	}
	bJa = m.Env.PyDict_SetItem(m, D, asJ, fw)
	a = m.M
	asK = bJa
zi:
	if 0 <= asK {
		goto zj
	}
	rC = 0
	r = 2096
	s = rC
	t = rC
	u = D
	v = K
	q = H
	w = rC
	x = fw
	y = rC
	z = rC
	A = rC
	goto b
zh:
	bJb = m.Env.PyObject_SetItem(m, D, asJ, fw)
	a = m.M
	asK = bJb
	goto zi
zj:
	asL = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < asL {
		goto oc
	}
	asM = asL + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = asM
	if asM != 0 {
		goto oc
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
oc:
	iD = m.Env.PyDict_New(m)
	a = m.M
	if iD == 0 {
		gs = 2134
		gt = 0
		goto af
	}
	asN = m.G1
	bJc = *(*int32)(unsafe.Add(a, uint32(asN)+uint32(_consts[192])))
	bJd = *(*int32)(unsafe.Add(a, uint32(asN)+uint32(_consts[578])))
	bJe = m.Env.PyDict_SetItem(m, iD, bJc, bJd)
	a = m.M
	if bJe < 0 {
		goto g8
	}
	wm = m.G1
	GS = 0
	bJf = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[579])))
	bJg = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[189])))
	bJh = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[1])))
	bJi = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[580])))
	fx = Fn6209(m, wm+798304, GS, bJf, GS, bJg, bJh, bJi)
	a = m.M
	if fx == GS {
		goto g8
	}
	bJj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fx)+76)) = iD
	wn = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < wn {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(iD))) = wn + 1
	if wn == 1073741823 {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(iD))) = wn
	if wn != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, iD)
	a = m.M
eh:
	bJk = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bJl = m.G9
	bJm = m.G1
	asO = *(*int32)(unsafe.Add(a, uint32(bJm)+uint32(_consts[581])))
	if bJk != bJl {
		goto zk
	}
	bJn = m.Env.PyDict_SetItem(m, D, asO, fx)
	a = m.M
	asP = bJn
zl:
	if 0 <= asP {
		goto zm
	}
	rD = 0
	r = 2134
	s = rD
	t = rD
	u = D
	v = K
	q = H
	w = rD
	x = rD
	y = rD
	z = rD
	A = fx
	goto b
zk:
	bJo = m.Env.PyObject_SetItem(m, D, asO, fx)
	a = m.M
	asP = bJo
	goto zl
zm:
	asQ = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < asQ {
		goto od
	}
	asR = asQ + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = asR
	if asR != 0 {
		goto od
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
od:
	dQ = m.Env.PyDict_New(m)
	a = m.M
	if dQ == 0 {
		gs = 2143
		gt = 0
		goto af
	}
	asS = m.G1
	bJp = *(*int32)(unsafe.Add(a, uint32(asS)+uint32(_consts[318])))
	bJq = *(*int32)(unsafe.Add(a, uint32(asS)+uint32(_consts[321])))
	bJr = m.Env.PyDict_SetItem(m, dQ, bJp, bJq)
	a = m.M
	if bJr < 0 {
		goto bH
	}
	asT = m.G1
	bJs = *(*int32)(unsafe.Add(a, uint32(asT)+uint32(_consts[492])))
	bJt = *(*int32)(unsafe.Add(a, uint32(asT)+uint32(_consts[257])))
	bJu = m.Env.PyDict_SetItem(m, dQ, bJs, bJt)
	a = m.M
	if bJu < 0 {
		goto bH
	}
	asU = m.G1
	bJv = *(*int32)(unsafe.Add(a, uint32(asU)+uint32(_consts[192])))
	bJw = *(*int32)(unsafe.Add(a, uint32(asU)+uint32(_consts[257])))
	bJx = m.Env.PyDict_SetItem(m, dQ, bJv, bJw)
	a = m.M
	if bJx < 0 {
		goto bH
	}
	wo = m.G1
	GT = 0
	bJy = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[582])))
	bJz = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[189])))
	bJA = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[1])))
	bJB = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[583])))
	fy = Fn6209(m, wo+798320, GT, bJy, GT, bJz, bJA, bJB)
	a = m.M
	if fy == GT {
		goto bH
	}
	bJC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fy)+76)) = dQ
	wp = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < wp {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = wp + 1
	if wp == 1073741823 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = wp
	if wp != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
ei:
	bJD = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bJE = m.G9
	bJF = m.G1
	asV = *(*int32)(unsafe.Add(a, uint32(bJF)+uint32(_consts[495])))
	if bJD != bJE {
		goto zn
	}
	bJG = m.Env.PyDict_SetItem(m, D, asV, fy)
	a = m.M
	asW = bJG
zo:
	if 0 <= asW {
		goto zp
	}
	rE = 0
	r = 2143
	s = rE
	t = rE
	u = D
	v = K
	q = H
	w = rE
	x = fy
	y = rE
	z = rE
	A = rE
	goto b
zn:
	bJH = m.Env.PyObject_SetItem(m, D, asV, fy)
	a = m.M
	asW = bJH
	goto zo
zp:
	asX = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < asX {
		goto oe
	}
	asY = asX + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = asY
	if asY != 0 {
		goto oe
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
oe:
	bJI = m.G1
	bJJ = *(*int32)(unsafe.Add(a, uint32(bJI)+uint32(_consts[540])))
	fz = Fn6210(m, K, bJJ, H, D)
	a = m.M
	if fz == 0 {
		aNF = 1810
		goto g3
	}
	bJK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fz)
	a = m.M
	bJL = m.G1
	bJM = *(*int32)(unsafe.Add(a, uint32(bJL)+uint32(_consts[60])))
	wq = Fn6204(m, bJM)
	a = m.M
	if wq == 0 {
		rF = 0
		r = 1809
		s = rF
		t = rF
		u = D
		v = K
		q = H
		w = rF
		x = fz
		y = rF
		z = rF
		A = rF
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fz
	asZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = asZ
	rG = Fn6211(m, wq, b+52, -2147483647, asZ)
	a = m.M
	as0 = *(*int32)(unsafe.Add(a, uint32(wq)))
	if 1073741823 < as0 {
		goto of
	}
	as1 = as0 + -1
	*(*int32)(unsafe.Add(a, uint32(wq))) = as1
	if as1 != 0 {
		goto of
	}
	m.Env.X_Py_Dealloc(m, wq)
	a = m.M
of:
	if rG == 0 {
		rH = 0
		r = 1809
		s = rH
		t = rH
		u = D
		v = K
		q = H
		w = rH
		x = fz
		y = rH
		z = rH
		A = rH
		goto b
	}
	as2 = m.G1
	bJN = *(*int32)(unsafe.Add(a, uint32(as2)+uint32(_consts[1])))
	bJO = *(*int32)(unsafe.Add(a, uint32(as2)+uint32(_consts[540])))
	bJP = m.Env.PyDict_SetItem(m, bJN, bJO, rG)
	a = m.M
	if !(0 <= bJP) {
		wr = 0
		r = 1810
		s = wr
		t = wr
		u = D
		v = K
		q = H
		w = wr
		x = fz
		y = wr
		z = wr
		A = rG
		goto b
	}
	as3 = *(*int32)(unsafe.Add(a, uint32(rG)))
	if 1073741823 < as3 {
		goto og
	}
	as4 = as3 + -1
	*(*int32)(unsafe.Add(a, uint32(rG))) = as4
	if as4 != 0 {
		goto og
	}
	m.Env.X_Py_Dealloc(m, rG)
	a = m.M
og:
	as5 = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < as5 {
		goto oh
	}
	as6 = as5 + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = as6
	if as6 != 0 {
		goto oh
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
oh:
	as7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < as7 {
		goto oi
	}
	as8 = as7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = as8
	if as8 != 0 {
		goto oi
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
oi:
	as9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < as9 {
		goto oj
	}
	ata = as9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ata
	if ata != 0 {
		goto oj
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
oj:
	atb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < atb {
		goto ok
	}
	atc = atb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = atc
	if atc != 0 {
		goto ok
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ok:
	bJQ = m.G1
	bJR = *(*int32)(unsafe.Add(a, uint32(bJQ)+uint32(_consts[537])))
	nb = Fn6204(m, bJR)
	a = m.M
	if nb == 0 {
		ax = 2152
		ay = 1
		goto x
	}
	bJS = m.G1
	bJT = *(*int32)(unsafe.Add(a, uint32(bJS)+uint32(_consts[467])))
	rI = Fn6204(m, bJT)
	a = m.M
	if rI == 0 {
		bM = 2152
		bN = nb
		goto J
	}
	nc = Fn6218(m, nb, rI)
	a = m.M
	if nc == 0 {
		iE = 0
		r = 2152
		s = iE
		t = iE
		u = iE
		v = rI
		q = nb
		w = iE
		x = iE
		y = iE
		z = iE
		A = iE
		goto b
	}
	atd = *(*int32)(unsafe.Add(a, uint32(nb)))
	if 1073741823 < atd {
		goto ol
	}
	ate = atd + -1
	*(*int32)(unsafe.Add(a, uint32(nb))) = ate
	if ate != 0 {
		goto ol
	}
	m.Env.X_Py_Dealloc(m, nb)
	a = m.M
ol:
	atf = *(*int32)(unsafe.Add(a, uint32(rI)))
	if 1073741823 < atf {
		goto om
	}
	atg = atf + -1
	*(*int32)(unsafe.Add(a, uint32(rI))) = atg
	if atg != 0 {
		goto om
	}
	m.Env.X_Py_Dealloc(m, rI)
	a = m.M
om:
	bJU = m.G1
	bJV = *(*int32)(unsafe.Add(a, uint32(bJU)+uint32(_consts[540])))
	rJ = Fn6204(m, bJV)
	a = m.M
	if rJ == 0 {
		GU = 0
		CA = GU
		CB = 2152
		CC = 1
		CD = GU
		CE = GU
		CF = nc
		goto bE
	}
	rK = Fn6218(m, nc, rJ)
	a = m.M
	if rK == 0 {
		nd = 0
		e = nd
		d = b
		o = 2152
		p = 1
		f = nd
		g = nd
		h = nd
		i = nd
		j = nc
		k = rJ
		l = nd
		n = nd
		goto a
	}
	ath = *(*int32)(unsafe.Add(a, uint32(nc)))
	if 1073741823 < ath {
		goto on
	}
	ati = ath + -1
	*(*int32)(unsafe.Add(a, uint32(nc))) = ati
	if ati != 0 {
		goto on
	}
	m.Env.X_Py_Dealloc(m, nc)
	a = m.M
on:
	atj = *(*int32)(unsafe.Add(a, uint32(rJ)))
	if 1073741823 < atj {
		goto oo
	}
	atk = atj + -1
	*(*int32)(unsafe.Add(a, uint32(rJ))) = atk
	if atk != 0 {
		goto oo
	}
	m.Env.X_Py_Dealloc(m, rJ)
	a = m.M
oo:
	atl = 0
	atm = m.G1
	bJW = *(*int32)(unsafe.Add(a, uint32(atm)+uint32(_consts[1])))
	bJX = *(*int32)(unsafe.Add(a, uint32(atm)+uint32(_consts[584])))
	bJY = m.Env.PyDict_SetItem(m, bJW, bJX, rK)
	a = m.M
	if !(atl <= bJY) {
		eq = 2152
		er = rK
		es = atl
		goto V
	}
	atn = *(*int32)(unsafe.Add(a, uint32(rK)))
	if 1073741823 < atn {
		goto op
	}
	ato = atn + -1
	*(*int32)(unsafe.Add(a, uint32(rK))) = ato
	if ato != 0 {
		goto op
	}
	m.Env.X_Py_Dealloc(m, rK)
	a = m.M
op:
	dR = m.Env.PyDict_New(m)
	a = m.M
	if dR == 0 {
		ax = 2155
		ay = 1
		goto x
	}
	atp = m.G1
	bJZ = *(*int32)(unsafe.Add(a, uint32(atp)+uint32(_consts[442])))
	bJ0 = *(*int32)(unsafe.Add(a, uint32(atp)+uint32(_consts[321])))
	bJ1 = m.Env.PyDict_SetItem(m, dR, bJZ, bJ0)
	a = m.M
	if bJ1 < 0 {
		goto g9
	}
	atq = m.G1
	bJ2 = *(*int32)(unsafe.Add(a, uint32(atq)+uint32(_consts[192])))
	bJ3 = *(*int32)(unsafe.Add(a, uint32(atq)+uint32(_consts[585])))
	bJ4 = m.Env.PyDict_SetItem(m, dR, bJ2, bJ3)
	a = m.M
	if bJ4 < 0 {
		goto g9
	}
	ws = m.G1
	atr = 0
	bJ5 = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[586])))
	bJ6 = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[189])))
	bJ7 = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[1])))
	bJ8 = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[587])))
	iF = Fn6209(m, ws+798336, atr, bJ5, atr, bJ6, bJ7, bJ8)
	a = m.M
	if iF == 0 {
		bM = 2155
		bN = dR
		goto J
	}
	bJ9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iF)+76)) = dR
	wt = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < wt {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = wt + 1
	if wt == 1073741823 {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = wt
	if wt != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
ej:
	ats = m.G1
	bKa = *(*int32)(unsafe.Add(a, uint32(ats)+uint32(_consts[1])))
	bKb = *(*int32)(unsafe.Add(a, uint32(ats)+uint32(_consts[586])))
	bKc = m.Env.PyDict_SetItem(m, bKa, bKb, iF)
	a = m.M
	if !(0 <= bKc) {
		iG = 0
		e = iG
		d = b
		o = 2155
		p = 1
		f = iG
		g = iG
		h = iG
		i = iG
		j = iG
		k = iF
		l = iG
		n = iG
		goto a
	}
	att = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < att {
		goto oq
	}
	atu = att + -1
	*(*int32)(unsafe.Add(a, uint32(iF))) = atu
	if atu != 0 {
		goto oq
	}
	m.Env.X_Py_Dealloc(m, iF)
	a = m.M
oq:
	fA = m.Env.PyDict_New(m)
	a = m.M
	if fA == 0 {
		ax = 2163
		ay = 1
		goto x
	}
	atv = m.G1
	bKd = *(*int32)(unsafe.Add(a, uint32(atv)+uint32(_consts[588])))
	bKe = *(*int32)(unsafe.Add(a, uint32(atv)+uint32(_consts[589])))
	bKf = m.Env.PyDict_SetItem(m, fA, bKd, bKe)
	a = m.M
	if bKf < 0 {
		goto cM
	}
	atw = m.G1
	bKg = *(*int32)(unsafe.Add(a, uint32(atw)+uint32(_consts[192])))
	bKh = *(*int32)(unsafe.Add(a, uint32(atw)+uint32(_consts[321])))
	bKi = m.Env.PyDict_SetItem(m, fA, bKg, bKh)
	a = m.M
	if bKi < 0 {
		goto cM
	}
	wu = m.G1
	GV = 0
	bKj = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[590])))
	bKk = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[189])))
	bKl = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[1])))
	bKm = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[591])))
	iH = Fn6209(m, wu+798352, GV, bKj, GV, bKk, bKl, bKm)
	a = m.M
	if iH == GV {
		goto cM
	}
	bKn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iH)+76)) = fA
	wv = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < wv {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(fA))) = wv + 1
	if wv == 1073741823 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(fA))) = wv
	if wv != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
ek:
	atx = 0
	aty = m.G1
	bKo = *(*int32)(unsafe.Add(a, uint32(aty)+uint32(_consts[1])))
	bKp = *(*int32)(unsafe.Add(a, uint32(aty)+uint32(_consts[590])))
	bKq = m.Env.PyDict_SetItem(m, bKo, bKp, iH)
	a = m.M
	if !(atx <= bKq) {
		eq = 2163
		er = iH
		es = atx
		goto V
	}
	atz = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < atz {
		goto or
	}
	atA = atz + -1
	*(*int32)(unsafe.Add(a, uint32(iH))) = atA
	if atA != 0 {
		goto or
	}
	m.Env.X_Py_Dealloc(m, iH)
	a = m.M
or:
	dS = m.Env.PyDict_New(m)
	a = m.M
	if dS == 0 {
		ax = 2193
		ay = 1
		goto x
	}
	atB = m.G1
	bKr = *(*int32)(unsafe.Add(a, uint32(atB)+uint32(_consts[588])))
	bKs = *(*int32)(unsafe.Add(a, uint32(atB)+uint32(_consts[589])))
	bKt = m.Env.PyDict_SetItem(m, dS, bKr, bKs)
	a = m.M
	if bKt < 0 {
		goto ha
	}
	atC = m.G1
	bKu = *(*int32)(unsafe.Add(a, uint32(atC)+uint32(_consts[192])))
	bKv = *(*int32)(unsafe.Add(a, uint32(atC)+uint32(_consts[592])))
	bKw = m.Env.PyDict_SetItem(m, dS, bKu, bKv)
	a = m.M
	if bKw < 0 {
		goto ha
	}
	ww = m.G1
	atD = 0
	bKx = *(*int32)(unsafe.Add(a, uint32(ww)+uint32(_consts[593])))
	bKy = *(*int32)(unsafe.Add(a, uint32(ww)+uint32(_consts[189])))
	bKz = *(*int32)(unsafe.Add(a, uint32(ww)+uint32(_consts[1])))
	bKA = *(*int32)(unsafe.Add(a, uint32(ww)+uint32(_consts[594])))
	iI = Fn6209(m, ww+798368, atD, bKx, atD, bKy, bKz, bKA)
	a = m.M
	if iI == 0 {
		bM = 2193
		bN = dS
		goto J
	}
	bKB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iI)+76)) = dS
	wx = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < wx {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = wx + 1
	if wx == 1073741823 {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = wx
	if wx != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
el:
	atE = m.G1
	bKC = *(*int32)(unsafe.Add(a, uint32(atE)+uint32(_consts[1])))
	bKD = *(*int32)(unsafe.Add(a, uint32(atE)+uint32(_consts[593])))
	bKE = m.Env.PyDict_SetItem(m, bKC, bKD, iI)
	a = m.M
	if !(0 <= bKE) {
		iJ = 0
		e = iJ
		d = b
		o = 2193
		p = 1
		f = iJ
		g = iJ
		h = iJ
		i = iJ
		j = iJ
		k = iI
		l = iJ
		n = iJ
		goto a
	}
	atF = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < atF {
		goto os
	}
	atG = atF + -1
	*(*int32)(unsafe.Add(a, uint32(iI))) = atG
	if atG != 0 {
		goto os
	}
	m.Env.X_Py_Dealloc(m, iI)
	a = m.M
os:
	fB = m.Env.PyDict_New(m)
	a = m.M
	if fB == 0 {
		ax = 2201
		ay = 1
		goto x
	}
	atH = m.G1
	bKF = *(*int32)(unsafe.Add(a, uint32(atH)+uint32(_consts[588])))
	bKG = *(*int32)(unsafe.Add(a, uint32(atH)+uint32(_consts[595])))
	bKH = m.Env.PyDict_SetItem(m, fB, bKF, bKG)
	a = m.M
	if bKH < 0 {
		goto cN
	}
	atI = m.G1
	bKI = *(*int32)(unsafe.Add(a, uint32(atI)+uint32(_consts[192])))
	bKJ = *(*int32)(unsafe.Add(a, uint32(atI)+uint32(_consts[596])))
	bKK = m.Env.PyDict_SetItem(m, fB, bKI, bKJ)
	a = m.M
	if bKK < 0 {
		goto cN
	}
	wy = m.G1
	GW = 0
	bKL = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[597])))
	bKM = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[189])))
	bKN = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[1])))
	bKO = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[598])))
	iK = Fn6209(m, wy+798384, GW, bKL, GW, bKM, bKN, bKO)
	a = m.M
	if iK == GW {
		goto cN
	}
	bKP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iK)+76)) = fB
	wz = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < wz {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = wz + 1
	if wz == 1073741823 {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = wz
	if wz != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
em:
	atJ = 0
	atK = m.G1
	bKQ = *(*int32)(unsafe.Add(a, uint32(atK)+uint32(_consts[1])))
	bKR = *(*int32)(unsafe.Add(a, uint32(atK)+uint32(_consts[597])))
	bKS = m.Env.PyDict_SetItem(m, bKQ, bKR, iK)
	a = m.M
	if !(atJ <= bKS) {
		eq = 2201
		er = iK
		es = atJ
		goto V
	}
	atL = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < atL {
		goto ot
	}
	atM = atL + -1
	*(*int32)(unsafe.Add(a, uint32(iK))) = atM
	if atM != 0 {
		goto ot
	}
	m.Env.X_Py_Dealloc(m, iK)
	a = m.M
ot:
	dT = m.Env.PyDict_New(m)
	a = m.M
	if dT == 0 {
		ax = 2215
		ay = 1
		goto x
	}
	atN = m.G1
	bKT = *(*int32)(unsafe.Add(a, uint32(atN)+uint32(_consts[588])))
	bKU = *(*int32)(unsafe.Add(a, uint32(atN)+uint32(_consts[589])))
	bKV = m.Env.PyDict_SetItem(m, dT, bKT, bKU)
	a = m.M
	if bKV < 0 {
		goto hb
	}
	atO = m.G1
	bKW = *(*int32)(unsafe.Add(a, uint32(atO)+uint32(_consts[192])))
	bKX = *(*int32)(unsafe.Add(a, uint32(atO)+uint32(_consts[599])))
	bKY = m.Env.PyDict_SetItem(m, dT, bKW, bKX)
	a = m.M
	if bKY < 0 {
		goto hb
	}
	wA = m.G1
	atP = 0
	bKZ = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[600])))
	bK0 = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[189])))
	bK1 = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[1])))
	bK2 = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[601])))
	iL = Fn6209(m, wA+798400, atP, bKZ, atP, bK0, bK1, bK2)
	a = m.M
	if iL == 0 {
		bM = 2215
		bN = dT
		goto J
	}
	bK3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iL)+76)) = dT
	wB = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < wB {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = wB + 1
	if wB == 1073741823 {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = wB
	if wB != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
en:
	atQ = m.G1
	bK4 = *(*int32)(unsafe.Add(a, uint32(atQ)+uint32(_consts[1])))
	bK5 = *(*int32)(unsafe.Add(a, uint32(atQ)+uint32(_consts[600])))
	bK6 = m.Env.PyDict_SetItem(m, bK4, bK5, iL)
	a = m.M
	if !(0 <= bK6) {
		iM = 0
		e = iM
		d = b
		o = 2215
		p = 1
		f = iM
		g = iM
		h = iM
		i = iM
		j = iM
		k = iL
		l = iM
		n = iM
		goto a
	}
	atR = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < atR {
		goto ou
	}
	atS = atR + -1
	*(*int32)(unsafe.Add(a, uint32(iL))) = atS
	if atS != 0 {
		goto ou
	}
	m.Env.X_Py_Dealloc(m, iL)
	a = m.M
ou:
	fC = m.Env.PyDict_New(m)
	a = m.M
	if fC == 0 {
		ax = 2226
		ay = 1
		goto x
	}
	atT = m.G1
	bK7 = *(*int32)(unsafe.Add(a, uint32(atT)+uint32(_consts[320])))
	bK8 = *(*int32)(unsafe.Add(a, uint32(atT)+uint32(_consts[321])))
	bK9 = m.Env.PyDict_SetItem(m, fC, bK7, bK8)
	a = m.M
	if bK9 < 0 {
		goto cO
	}
	atU = m.G1
	bLa = *(*int32)(unsafe.Add(a, uint32(atU)+uint32(_consts[192])))
	bLb = *(*int32)(unsafe.Add(a, uint32(atU)+uint32(_consts[321])))
	bLc = m.Env.PyDict_SetItem(m, fC, bLa, bLb)
	a = m.M
	if bLc < 0 {
		goto cO
	}
	wC = m.G1
	GX = 0
	bLd = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[602])))
	bLe = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[189])))
	bLf = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[1])))
	bLg = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[603])))
	iN = Fn6209(m, wC+798416, GX, bLd, GX, bLe, bLf, bLg)
	a = m.M
	if iN == GX {
		goto cO
	}
	bLh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iN)+76)) = fC
	wD = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < wD {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(fC))) = wD + 1
	if wD == 1073741823 {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(fC))) = wD
	if wD != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
eo:
	atV = 0
	atW = m.G1
	bLi = *(*int32)(unsafe.Add(a, uint32(atW)+uint32(_consts[1])))
	bLj = *(*int32)(unsafe.Add(a, uint32(atW)+uint32(_consts[602])))
	bLk = m.Env.PyDict_SetItem(m, bLi, bLj, iN)
	a = m.M
	if !(atV <= bLk) {
		eq = 2226
		er = iN
		es = atV
		goto V
	}
	atX = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < atX {
		goto ov
	}
	atY = atX + -1
	*(*int32)(unsafe.Add(a, uint32(iN))) = atY
	if atY != 0 {
		goto ov
	}
	m.Env.X_Py_Dealloc(m, iN)
	a = m.M
ov:
	cY = m.Env.PyDict_New(m)
	a = m.M
	if cY == 0 {
		ax = 2236
		ay = 1
		goto x
	}
	atZ = m.G1
	bLl = *(*int32)(unsafe.Add(a, uint32(atZ)+uint32(_consts[442])))
	bLm = *(*int32)(unsafe.Add(a, uint32(atZ)+uint32(_consts[321])))
	bLn = m.Env.PyDict_SetItem(m, cY, bLl, bLm)
	a = m.M
	if bLn < 0 {
		goto cP
	}
	at0 = m.G1
	bLo = *(*int32)(unsafe.Add(a, uint32(at0)+uint32(_consts[320])))
	bLp = *(*int32)(unsafe.Add(a, uint32(at0)+uint32(_consts[321])))
	bLq = m.Env.PyDict_SetItem(m, cY, bLo, bLp)
	a = m.M
	if bLq < 0 {
		goto cP
	}
	at1 = m.G1
	bLr = *(*int32)(unsafe.Add(a, uint32(at1)+uint32(_consts[192])))
	bLs = *(*int32)(unsafe.Add(a, uint32(at1)+uint32(_consts[321])))
	bLt = m.Env.PyDict_SetItem(m, cY, bLr, bLs)
	a = m.M
	if bLt < 0 {
		goto cP
	}
	wE = m.G1
	at2 = 0
	bLu = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[604])))
	bLv = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[189])))
	bLw = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[1])))
	bLx = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[605])))
	iO = Fn6209(m, wE+798432, at2, bLu, at2, bLv, bLw, bLx)
	a = m.M
	if iO == 0 {
		bM = 2236
		bN = cY
		goto J
	}
	bLy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iO)+76)) = cY
	wF = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < wF {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = wF + 1
	if wF == 1073741823 {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = wF
	if wF != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
ep:
	at3 = m.G1
	bLz = *(*int32)(unsafe.Add(a, uint32(at3)+uint32(_consts[1])))
	bLA = *(*int32)(unsafe.Add(a, uint32(at3)+uint32(_consts[604])))
	bLB = m.Env.PyDict_SetItem(m, bLz, bLA, iO)
	a = m.M
	if !(0 <= bLB) {
		iP = 0
		e = iP
		d = b
		o = 2236
		p = 1
		f = iP
		g = iP
		h = iP
		i = iP
		j = iP
		k = iO
		l = iP
		n = iP
		goto a
	}
	at4 = *(*int32)(unsafe.Add(a, uint32(iO)))
	if 1073741823 < at4 {
		goto ow
	}
	at5 = at4 + -1
	*(*int32)(unsafe.Add(a, uint32(iO))) = at5
	if at5 != 0 {
		goto ow
	}
	m.Env.X_Py_Dealloc(m, iO)
	a = m.M
ow:
	fD = m.Env.PyDict_New(m)
	a = m.M
	if fD == 0 {
		ax = 2244
		ay = 1
		goto x
	}
	at6 = m.G1
	bLC = *(*int32)(unsafe.Add(a, uint32(at6)+uint32(_consts[320])))
	bLD = *(*int32)(unsafe.Add(a, uint32(at6)+uint32(_consts[321])))
	bLE = m.Env.PyDict_SetItem(m, fD, bLC, bLD)
	a = m.M
	if bLE < 0 {
		goto cQ
	}
	at7 = m.G1
	bLF = *(*int32)(unsafe.Add(a, uint32(at7)+uint32(_consts[192])))
	bLG = *(*int32)(unsafe.Add(a, uint32(at7)+uint32(_consts[606])))
	bLH = m.Env.PyDict_SetItem(m, fD, bLF, bLG)
	a = m.M
	if bLH < 0 {
		goto cQ
	}
	wG = m.G1
	GY = 0
	bLI = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[607])))
	bLJ = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[189])))
	bLK = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[1])))
	bLL = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[608])))
	iQ = Fn6209(m, wG+798448, GY, bLI, GY, bLJ, bLK, bLL)
	a = m.M
	if iQ == GY {
		goto cQ
	}
	bLM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iQ)+76)) = fD
	wH = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < wH {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(fD))) = wH + 1
	if wH == 1073741823 {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(fD))) = wH
	if wH != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
eq:
	at8 = 0
	at9 = m.G1
	bLN = *(*int32)(unsafe.Add(a, uint32(at9)+uint32(_consts[1])))
	bLO = *(*int32)(unsafe.Add(a, uint32(at9)+uint32(_consts[607])))
	bLP = m.Env.PyDict_SetItem(m, bLN, bLO, iQ)
	a = m.M
	if !(at8 <= bLP) {
		s1 = 2244
		s2 = iQ
		s3 = at8
		goto aC
	}
	aua = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < aua {
		goto ox
	}
	aub = aua + -1
	*(*int32)(unsafe.Add(a, uint32(iQ))) = aub
	if aub != 0 {
		goto ox
	}
	m.Env.X_Py_Dealloc(m, iQ)
	a = m.M
ox:
	dU = m.Env.PyDict_New(m)
	a = m.M
	if dU == 0 {
		ax = 2250
		ay = 1
		goto x
	}
	auc = m.G1
	bLQ = *(*int32)(unsafe.Add(a, uint32(auc)+uint32(_consts[320])))
	bLR = *(*int32)(unsafe.Add(a, uint32(auc)+uint32(_consts[609])))
	bLS = m.Env.PyDict_SetItem(m, dU, bLQ, bLR)
	a = m.M
	if bLS < 0 {
		goto hc
	}
	aud = m.G1
	bLT = *(*int32)(unsafe.Add(a, uint32(aud)+uint32(_consts[192])))
	bLU = *(*int32)(unsafe.Add(a, uint32(aud)+uint32(_consts[321])))
	bLV = m.Env.PyDict_SetItem(m, dU, bLT, bLU)
	a = m.M
	if bLV < 0 {
		goto hc
	}
	wI = m.G1
	aue = 0
	bLW = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[610])))
	bLX = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[189])))
	bLY = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[1])))
	bLZ = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[611])))
	iR = Fn6209(m, wI+798464, aue, bLW, aue, bLX, bLY, bLZ)
	a = m.M
	if iR == 0 {
		bM = 2250
		bN = dU
		goto J
	}
	bL0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iR)+76)) = dU
	wJ = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < wJ {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = wJ + 1
	if wJ == 1073741823 {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = wJ
	if wJ != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
er:
	auf = m.G1
	bL1 = *(*int32)(unsafe.Add(a, uint32(auf)+uint32(_consts[1])))
	bL2 = *(*int32)(unsafe.Add(a, uint32(auf)+uint32(_consts[610])))
	bL3 = m.Env.PyDict_SetItem(m, bL1, bL2, iR)
	a = m.M
	if !(0 <= bL3) {
		iS = 0
		e = iS
		d = b
		o = 2250
		p = 1
		f = iS
		g = iS
		h = iS
		i = iS
		j = iS
		k = iR
		l = iS
		n = iS
		goto a
	}
	aug = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < aug {
		goto oy
	}
	auh = aug + -1
	*(*int32)(unsafe.Add(a, uint32(iR))) = auh
	if auh != 0 {
		goto oy
	}
	m.Env.X_Py_Dealloc(m, iR)
	a = m.M
oy:
	dV = m.Env.PyDict_New(m)
	a = m.M
	if dV == 0 {
		ax = 2254
		ay = 1
		goto x
	}
	aui = m.G1
	bL4 = *(*int32)(unsafe.Add(a, uint32(aui)+uint32(_consts[612])))
	bL5 = *(*int32)(unsafe.Add(a, uint32(aui)+uint32(_consts[609])))
	bL6 = m.Env.PyDict_SetItem(m, dV, bL4, bL5)
	a = m.M
	if bL6 < 0 {
		goto bI
	}
	auj = m.G1
	bL7 = *(*int32)(unsafe.Add(a, uint32(auj)+uint32(_consts[613])))
	bL8 = *(*int32)(unsafe.Add(a, uint32(auj)+uint32(_consts[614])))
	bL9 = m.Env.PyDict_SetItem(m, dV, bL7, bL8)
	a = m.M
	if bL9 < 0 {
		goto bI
	}
	auk = m.G1
	bMa = *(*int32)(unsafe.Add(a, uint32(auk)+uint32(_consts[192])))
	bMb = *(*int32)(unsafe.Add(a, uint32(auk)+uint32(_consts[275])))
	bMc = m.Env.PyDict_SetItem(m, dV, bMa, bMb)
	a = m.M
	if bMc < 0 {
		goto bI
	}
	wK = m.G1
	GZ = 0
	bMd = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[615])))
	bMe = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[189])))
	bMf = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[1])))
	bMg = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[616])))
	iT = Fn6209(m, wK+798480, GZ, bMd, GZ, bMe, bMf, bMg)
	a = m.M
	if iT == GZ {
		goto bI
	}
	bMh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iT)+76)) = dV
	wL = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < wL {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = wL + 1
	if wL == 1073741823 {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = wL
	if wL != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
es:
	aul = 0
	aum = m.G1
	bMi = *(*int32)(unsafe.Add(a, uint32(aum)+uint32(_consts[1])))
	bMj = *(*int32)(unsafe.Add(a, uint32(aum)+uint32(_consts[615])))
	bMk = m.Env.PyDict_SetItem(m, bMi, bMj, iT)
	a = m.M
	if !(aul <= bMk) {
		s1 = 2254
		s2 = iT
		s3 = aul
		goto aC
	}
	aun = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < aun {
		goto oz
	}
	auo = aun + -1
	*(*int32)(unsafe.Add(a, uint32(iT))) = auo
	if auo != 0 {
		goto oz
	}
	m.Env.X_Py_Dealloc(m, iT)
	a = m.M
oz:
	bMl = m.G1
	bMm = *(*int32)(unsafe.Add(a, uint32(bMl)+uint32(_consts[176])))
	rL = Fn6204(m, bMm)
	a = m.M
	if rL == 0 {
		ax = 2272
		ay = 1
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rL
	bC = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bC == 0 {
		bM = 2272
		bN = rL
		goto J
	}
	aup = *(*int32)(unsafe.Add(a, uint32(rL)))
	if 1073741823 < aup {
		goto oA
	}
	auq = aup + -1
	*(*int32)(unsafe.Add(a, uint32(rL))) = auq
	if auq != 0 {
		goto oA
	}
	m.Env.X_Py_Dealloc(m, rL)
	a = m.M
oA:
	aur = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < aur {
		goto zq
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = aur + 1
zq:
	aC = Fn6206(m, bC)
	a = m.M
	if aC == 0 {
		iU = 0
		r = 2272
		s = iU
		t = iU
		u = iU
		v = bC
		q = bC
		w = iU
		x = iU
		y = iU
		z = iU
		A = iU
		goto b
	}
	aus = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < aus {
		goto oB
	}
	aut = aus + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = aut
	if aut != 0 {
		goto oB
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
oB:
	aL = Fn6207(m, aC)
	a = m.M
	if aL == 0 {
		ne = 0
		e = ne
		d = b
		o = 2272
		p = 1
		f = ne
		g = ne
		h = ne
		i = ne
		j = aC
		k = bC
		l = ne
		n = ne
		goto a
	}
	auu = m.G1
	auv = *(*int32)(unsafe.Add(a, uint32(auu)+uint32(_consts[617])))
	bMn = *(*int32)(unsafe.Add(a, uint32(auu)+uint32(_consts[189])))
	I = Fn6208(m, aL, aC, auv, auv, bMn, 0)
	a = m.M
	if I != 0 {
		goto zr
	}
	rM = 0
	auw = 2272
	aux = rM
	auy = rM
	auz = rM
	auA = rM
	auB = rM
	auC = rM
zs:
	r = auw
	s = aux
	t = auy
	u = aC
	v = bC
	q = aL
	w = auz
	x = auA
	y = auB
	z = auC
	A = 0
	goto b
oC:
	auD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < auD {
		goto oD
	}
	auE = auD + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = auE
	if auE != 0 {
		goto oD
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
oD:
	bg = m.Env.PyList_New(m, int32(0))
	a = m.M
	if bg != 0 {
		goto zt
	}
	G4 = 0
	Dl = 2272
	Dm = G4
	Dn = aC
	Do = aL
	Dp = G4
	Dq = I
	Dr = G4
	goto br
zr:
	if aC == bC {
		goto oC
	}
	bMo = m.G1
	bMp = m.Env.PyDict_SetItemString(m, I, bMo+88111, bC)
	a = m.M
	if 0 <= bMp {
		goto oC
	}
	wM = 0
	auw = 2272
	aux = wM
	auy = wM
	auz = wM
	auA = I
	auB = wM
	auC = wM
	goto zs
zt:
	cZ = m.Env.PyDict_New(m)
	a = m.M
	if cZ == 0 {
		wN = 0
		cA = 2273
		cB = wN
		cC = wN
		cD = wN
		cE = wN
		cF = wN
		goto S
	}
	auF = m.G1
	bMq = *(*int32)(unsafe.Add(a, uint32(auF)+uint32(_consts[612])))
	bMr = *(*int32)(unsafe.Add(a, uint32(auF)+uint32(_consts[609])))
	bMs = m.Env.PyDict_SetItem(m, cZ, bMq, bMr)
	a = m.M
	if bMs < 0 {
		goto a7
	}
	auG = m.G1
	bMt = *(*int32)(unsafe.Add(a, uint32(auG)+uint32(_consts[618])))
	bMu = *(*int32)(unsafe.Add(a, uint32(auG)+uint32(_consts[619])))
	bMv = m.Env.PyDict_SetItem(m, cZ, bMt, bMu)
	a = m.M
	if bMv < 0 {
		goto a7
	}
	auH = m.G1
	bMw = *(*int32)(unsafe.Add(a, uint32(auH)+uint32(_consts[613])))
	bMx = *(*int32)(unsafe.Add(a, uint32(auH)+uint32(_consts[275])))
	bMy = m.Env.PyDict_SetItem(m, cZ, bMw, bMx)
	a = m.M
	if bMy < 0 {
		goto a7
	}
	auI = m.G1
	bMz = *(*int32)(unsafe.Add(a, uint32(auI)+uint32(_consts[192])))
	bMA = *(*int32)(unsafe.Add(a, uint32(auI)+uint32(_consts[193])))
	bMB = m.Env.PyDict_SetItem(m, cZ, bMz, bMA)
	a = m.M
	if bMB < 0 {
		goto a7
	}
	wO = m.G1
	Ha = 0
	bMC = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[620])))
	bMD = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[189])))
	bME = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[1])))
	bMF = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[621])))
	dW = Fn6209(m, wO+798496, Ha, bMC, Ha, bMD, bME, bMF)
	a = m.M
	if dW == Ha {
		goto a7
	}
	bMG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dW)
	a = m.M
	bMH = m.Env.PyList_Append(m, bg, dW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dW)+76)) = cZ
	wP = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < wP {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = wP + 1
	if wP == 1073741823 {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = wP
	if wP != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
et:
	bMI = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bMJ = m.G9
	bMK = m.G1
	auJ = *(*int32)(unsafe.Add(a, uint32(bMK)+uint32(_consts[196])))
	if bMI != bMJ {
		goto zu
	}
	bML = m.Env.PyDict_SetItem(m, I, auJ, dW)
	a = m.M
	auK = bML
zv:
	if 0 <= auK {
		goto zw
	}
	BT = 0
	cA = 2273
	cB = dW
	cC = BT
	cD = BT
	cE = BT
	cF = BT
	goto S
zu:
	bMM = m.Env.PyObject_SetItem(m, I, auJ, dW)
	a = m.M
	auK = bMM
	goto zv
zw:
	auL = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < auL {
		goto oE
	}
	auM = auL + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = auM
	if auM != 0 {
		goto oE
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
oE:
	fE = m.Env.PyDict_New(m)
	a = m.M
	if fE == 0 {
		eo = 2295
		goto X
	}
	auN = m.G1
	bMN = *(*int32)(unsafe.Add(a, uint32(auN)+uint32(_consts[618])))
	bMO = *(*int32)(unsafe.Add(a, uint32(auN)+uint32(_consts[321])))
	bMP = m.Env.PyDict_SetItem(m, fE, bMN, bMO)
	a = m.M
	if bMP < 0 {
		goto cR
	}
	auO = m.G1
	bMQ = *(*int32)(unsafe.Add(a, uint32(auO)+uint32(_consts[192])))
	bMR = *(*int32)(unsafe.Add(a, uint32(auO)+uint32(_consts[193])))
	bMS = m.Env.PyDict_SetItem(m, fE, bMQ, bMR)
	a = m.M
	if bMS < 0 {
		goto cR
	}
	wQ = m.G1
	Hb = 0
	bMT = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[622])))
	bMU = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[189])))
	bMV = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[1])))
	bMW = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[623])))
	fF = Fn6209(m, wQ+798512, Hb, bMT, Hb, bMU, bMV, bMW)
	a = m.M
	if fF == Hb {
		goto cR
	}
	bMX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fF)+76)) = fE
	wR = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < wR {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = wR + 1
	if wR == 1073741823 {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = wR
	if wR != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
eu:
	bMY = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bMZ = m.G9
	bM0 = m.G1
	auP = *(*int32)(unsafe.Add(a, uint32(bM0)+uint32(_consts[624])))
	if bMY != bMZ {
		goto zx
	}
	bM1 = m.Env.PyDict_SetItem(m, I, auP, fF)
	a = m.M
	auQ = bM1
zy:
	if 0 <= auQ {
		goto zz
	}
	wS = 0
	r = 2295
	s = wS
	t = wS
	u = aC
	v = bg
	q = aL
	w = wS
	x = I
	y = wS
	z = wS
	A = fF
	goto b
zx:
	bM2 = m.Env.PyObject_SetItem(m, I, auP, fF)
	a = m.M
	auQ = bM2
	goto zy
zz:
	auR = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < auR {
		goto oF
	}
	auS = auR + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = auS
	if auS != 0 {
		goto oF
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
oF:
	iV = m.Env.PyDict_New(m)
	a = m.M
	if iV == 0 {
		eo = 2304
		goto X
	}
	auT = m.G1
	bM3 = *(*int32)(unsafe.Add(a, uint32(auT)+uint32(_consts[192])))
	bM4 = *(*int32)(unsafe.Add(a, uint32(auT)+uint32(_consts[321])))
	bM5 = m.Env.PyDict_SetItem(m, iV, bM3, bM4)
	a = m.M
	if bM5 < 0 {
		goto hd
	}
	wT = m.G1
	Hc = 0
	bM6 = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[625])))
	bM7 = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[189])))
	bM8 = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[1])))
	bM9 = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[626])))
	fG = Fn6209(m, wT+798528, Hc, bM6, Hc, bM7, bM8, bM9)
	a = m.M
	if fG == Hc {
		goto hd
	}
	bNa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fG)+76)) = iV
	wU = *(*int32)(unsafe.Add(a, uint32(iV)))
	if 1073741823 < wU {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(iV))) = wU + 1
	if wU == 1073741823 {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(iV))) = wU
	if wU != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, iV)
	a = m.M
ev:
	bNb = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bNc = m.G9
	bNd = m.G1
	auU = *(*int32)(unsafe.Add(a, uint32(bNd)+uint32(_consts[627])))
	if bNb != bNc {
		goto zA
	}
	bNe = m.Env.PyDict_SetItem(m, I, auU, fG)
	a = m.M
	auV = bNe
zB:
	if 0 <= auV {
		goto zC
	}
	BU = 0
	cA = 2304
	cB = fG
	cC = BU
	cD = BU
	cE = BU
	cF = BU
	goto S
zA:
	bNf = m.Env.PyObject_SetItem(m, I, auU, fG)
	a = m.M
	auV = bNf
	goto zB
zC:
	auW = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < auW {
		goto oG
	}
	auX = auW + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = auX
	if auX != 0 {
		goto oG
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
oG:
	fH = m.Env.PyDict_New(m)
	a = m.M
	if fH == 0 {
		eo = 2308
		goto X
	}
	auY = m.G1
	bNg = *(*int32)(unsafe.Add(a, uint32(auY)+uint32(_consts[328])))
	bNh = *(*int32)(unsafe.Add(a, uint32(auY)+uint32(_consts[182])))
	bNi = m.Env.PyDict_SetItem(m, fH, bNg, bNh)
	a = m.M
	if bNi < 0 {
		goto cS
	}
	auZ = m.G1
	bNj = *(*int32)(unsafe.Add(a, uint32(auZ)+uint32(_consts[192])))
	bNk = *(*int32)(unsafe.Add(a, uint32(auZ)+uint32(_consts[321])))
	bNl = m.Env.PyDict_SetItem(m, fH, bNj, bNk)
	a = m.M
	if bNl < 0 {
		goto cS
	}
	wV = m.G1
	Hd = 0
	bNm = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[628])))
	bNn = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[189])))
	bNo = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[1])))
	bNp = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[629])))
	fI = Fn6209(m, wV+798544, Hd, bNm, Hd, bNn, bNo, bNp)
	a = m.M
	if fI == Hd {
		goto cS
	}
	bNq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fI)+76)) = fH
	wW = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < wW {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(fH))) = wW + 1
	if wW == 1073741823 {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(fH))) = wW
	if wW != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
ew:
	bNr = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bNs = m.G9
	bNt = m.G1
	au0 = *(*int32)(unsafe.Add(a, uint32(bNt)+uint32(_consts[630])))
	if bNr != bNs {
		goto zD
	}
	bNu = m.Env.PyDict_SetItem(m, I, au0, fI)
	a = m.M
	au1 = bNu
zE:
	if 0 <= au1 {
		goto zF
	}
	wX = 0
	r = 2308
	s = wX
	t = wX
	u = aC
	v = bg
	q = aL
	w = wX
	x = I
	y = wX
	z = wX
	A = fI
	goto b
zD:
	bNv = m.Env.PyObject_SetItem(m, I, au0, fI)
	a = m.M
	au1 = bNv
	goto zE
zF:
	au2 = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < au2 {
		goto oH
	}
	au3 = au2 + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = au3
	if au3 != 0 {
		goto oH
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
oH:
	fJ = m.Env.PyDict_New(m)
	a = m.M
	if fJ == 0 {
		eo = 2313
		goto X
	}
	au4 = m.G1
	bNw = *(*int32)(unsafe.Add(a, uint32(au4)+uint32(_consts[328])))
	bNx = *(*int32)(unsafe.Add(a, uint32(au4)+uint32(_consts[182])))
	bNy = m.Env.PyDict_SetItem(m, fJ, bNw, bNx)
	a = m.M
	if bNy < 0 {
		goto cT
	}
	au5 = m.G1
	bNz = *(*int32)(unsafe.Add(a, uint32(au5)+uint32(_consts[192])))
	bNA = *(*int32)(unsafe.Add(a, uint32(au5)+uint32(_consts[166])))
	bNB = m.Env.PyDict_SetItem(m, fJ, bNz, bNA)
	a = m.M
	if bNB < 0 {
		goto cT
	}
	wY = m.G1
	bNC = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[631])))
	au6 = 0
	bND = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[189])))
	bNE = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[1])))
	bNF = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[632])))
	fK = Fn6209(m, wY+798560, 8, bNC, au6, bND, bNE, bNF)
	a = m.M
	if fK == au6 {
		goto cT
	}
	bNG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fK)+76)) = fJ
	wZ = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < wZ {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(fJ))) = wZ + 1
	if wZ == 1073741823 {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(fJ))) = wZ
	if wZ != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
ex:
	bNH = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bNI = m.G9
	bNJ = m.G1
	au7 = *(*int32)(unsafe.Add(a, uint32(bNJ)+uint32(_consts[633])))
	if bNH != bNI {
		goto zG
	}
	bNK = m.Env.PyDict_SetItem(m, I, au7, fK)
	a = m.M
	au8 = bNK
zH:
	if 0 <= au8 {
		goto zI
	}
	BV = 0
	cA = 2313
	cB = fK
	cC = BV
	cD = BV
	cE = BV
	cF = BV
	goto S
zG:
	bNL = m.Env.PyObject_SetItem(m, I, au7, fK)
	a = m.M
	au8 = bNL
	goto zH
zI:
	au9 = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < au9 {
		goto oI
	}
	ava = au9 + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = ava
	if ava != 0 {
		goto oI
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
oI:
	dX = m.Env.PyDict_New(m)
	a = m.M
	if dX == 0 {
		eo = 2319
		goto X
	}
	avb = m.G1
	bNM = *(*int32)(unsafe.Add(a, uint32(avb)+uint32(_consts[320])))
	bNN = *(*int32)(unsafe.Add(a, uint32(avb)+uint32(_consts[321])))
	bNO = m.Env.PyDict_SetItem(m, dX, bNM, bNN)
	a = m.M
	if bNO < 0 {
		goto bJ
	}
	avc = m.G1
	bNP = *(*int32)(unsafe.Add(a, uint32(avc)+uint32(_consts[328])))
	bNQ = *(*int32)(unsafe.Add(a, uint32(avc)+uint32(_consts[182])))
	bNR = m.Env.PyDict_SetItem(m, dX, bNP, bNQ)
	a = m.M
	if bNR < 0 {
		goto bJ
	}
	avd = m.G1
	bNS = *(*int32)(unsafe.Add(a, uint32(avd)+uint32(_consts[192])))
	bNT = *(*int32)(unsafe.Add(a, uint32(avd)+uint32(_consts[166])))
	bNU = m.Env.PyDict_SetItem(m, dX, bNS, bNT)
	a = m.M
	if bNU < 0 {
		goto bJ
	}
	w0 = m.G1
	bNV = *(*int32)(unsafe.Add(a, uint32(w0)+uint32(_consts[634])))
	ave = 0
	bNW = *(*int32)(unsafe.Add(a, uint32(w0)+uint32(_consts[189])))
	bNX = *(*int32)(unsafe.Add(a, uint32(w0)+uint32(_consts[1])))
	bNY = *(*int32)(unsafe.Add(a, uint32(w0)+uint32(_consts[635])))
	fL = Fn6209(m, w0+798576, 8, bNV, ave, bNW, bNX, bNY)
	a = m.M
	if fL == ave {
		goto bJ
	}
	bNZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fL)+76)) = dX
	w1 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < w1 {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = w1 + 1
	if w1 == 1073741823 {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = w1
	if w1 != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
ey:
	bN0 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bN1 = m.G9
	bN2 = m.G1
	avf = *(*int32)(unsafe.Add(a, uint32(bN2)+uint32(_consts[636])))
	if bN0 != bN1 {
		goto zJ
	}
	bN3 = m.Env.PyDict_SetItem(m, I, avf, fL)
	a = m.M
	avg = bN3
zK:
	if 0 <= avg {
		goto zL
	}
	w2 = 0
	r = 2319
	s = w2
	t = w2
	u = aC
	v = bg
	q = aL
	w = w2
	x = I
	y = w2
	z = w2
	A = fL
	goto b
zJ:
	bN4 = m.Env.PyObject_SetItem(m, I, avf, fL)
	a = m.M
	avg = bN4
	goto zK
zL:
	avh = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < avh {
		goto oJ
	}
	avi = avh + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = avi
	if avi != 0 {
		goto oJ
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
oJ:
	fM = m.Env.PyDict_New(m)
	a = m.M
	if fM == 0 {
		eo = 2350
		goto X
	}
	avj = m.G1
	bN5 = *(*int32)(unsafe.Add(a, uint32(avj)+uint32(_consts[320])))
	bN6 = *(*int32)(unsafe.Add(a, uint32(avj)+uint32(_consts[321])))
	bN7 = m.Env.PyDict_SetItem(m, fM, bN5, bN6)
	a = m.M
	if bN7 < 0 {
		goto cU
	}
	avk = m.G1
	bN8 = *(*int32)(unsafe.Add(a, uint32(avk)+uint32(_consts[192])))
	bN9 = *(*int32)(unsafe.Add(a, uint32(avk)+uint32(_consts[637])))
	bOa = m.Env.PyDict_SetItem(m, fM, bN8, bN9)
	a = m.M
	if bOa < 0 {
		goto cU
	}
	w3 = m.G1
	bOb = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[638])))
	avl = 0
	bOc = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[189])))
	bOd = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[1])))
	bOe = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[639])))
	fN = Fn6209(m, w3+798592, 8, bOb, avl, bOc, bOd, bOe)
	a = m.M
	if fN == avl {
		goto cU
	}
	bOf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fN)+76)) = fM
	w4 = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < w4 {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(fM))) = w4 + 1
	if w4 == 1073741823 {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(fM))) = w4
	if w4 != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
ez:
	bOg = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bOh = m.G9
	bOi = m.G1
	avm = *(*int32)(unsafe.Add(a, uint32(bOi)+uint32(_consts[640])))
	if bOg != bOh {
		goto zM
	}
	bOj = m.Env.PyDict_SetItem(m, I, avm, fN)
	a = m.M
	avn = bOj
zN:
	if 0 <= avn {
		goto zO
	}
	BW = 0
	cA = 2350
	cB = fN
	cC = BW
	cD = BW
	cE = BW
	cF = BW
	goto S
zM:
	bOk = m.Env.PyObject_SetItem(m, I, avm, fN)
	a = m.M
	avn = bOk
	goto zN
zO:
	avo = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < avo {
		goto oK
	}
	avp = avo + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = avp
	if avp != 0 {
		goto oK
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
oK:
	fO = m.Env.PyDict_New(m)
	a = m.M
	if fO == 0 {
		eo = 2362
		goto X
	}
	avq = m.G1
	bOl = *(*int32)(unsafe.Add(a, uint32(avq)+uint32(_consts[320])))
	bOm = *(*int32)(unsafe.Add(a, uint32(avq)+uint32(_consts[321])))
	bOn = m.Env.PyDict_SetItem(m, fO, bOl, bOm)
	a = m.M
	if bOn < 0 {
		goto cV
	}
	avr = m.G1
	bOo = *(*int32)(unsafe.Add(a, uint32(avr)+uint32(_consts[192])))
	bOp = *(*int32)(unsafe.Add(a, uint32(avr)+uint32(_consts[641])))
	bOq = m.Env.PyDict_SetItem(m, fO, bOo, bOp)
	a = m.M
	if bOq < 0 {
		goto cV
	}
	w5 = m.G1
	bOr = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[642])))
	avs = 0
	bOs = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[189])))
	bOt = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[1])))
	bOu = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[643])))
	fP = Fn6209(m, w5+798608, 8, bOr, avs, bOs, bOt, bOu)
	a = m.M
	if fP == avs {
		goto cV
	}
	bOv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fP)+76)) = fO
	w6 = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < w6 {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(fO))) = w6 + 1
	if w6 == 1073741823 {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(fO))) = w6
	if w6 != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
eA:
	bOw = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bOx = m.G9
	bOy = m.G1
	avt = *(*int32)(unsafe.Add(a, uint32(bOy)+uint32(_consts[644])))
	if bOw != bOx {
		goto zP
	}
	bOz = m.Env.PyDict_SetItem(m, I, avt, fP)
	a = m.M
	avu = bOz
zQ:
	if 0 <= avu {
		goto zR
	}
	w7 = 0
	r = 2362
	s = w7
	t = w7
	u = aC
	v = bg
	q = aL
	w = w7
	x = I
	y = w7
	z = w7
	A = fP
	goto b
zP:
	bOA = m.Env.PyObject_SetItem(m, I, avt, fP)
	a = m.M
	avu = bOA
	goto zQ
zR:
	avv = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < avv {
		goto oL
	}
	avw = avv + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = avw
	if avw != 0 {
		goto oL
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
oL:
	fQ = m.Env.PyDict_New(m)
	a = m.M
	if fQ == 0 {
		eo = 2377
		goto X
	}
	avx = m.G1
	bOB = *(*int32)(unsafe.Add(a, uint32(avx)+uint32(_consts[618])))
	bOC = *(*int32)(unsafe.Add(a, uint32(avx)+uint32(_consts[321])))
	bOD = m.Env.PyDict_SetItem(m, fQ, bOB, bOC)
	a = m.M
	if bOD < 0 {
		goto cW
	}
	avy = m.G1
	bOE = *(*int32)(unsafe.Add(a, uint32(avy)+uint32(_consts[192])))
	bOF = *(*int32)(unsafe.Add(a, uint32(avy)+uint32(_consts[275])))
	bOG = m.Env.PyDict_SetItem(m, fQ, bOE, bOF)
	a = m.M
	if bOG < 0 {
		goto cW
	}
	w8 = m.G1
	bOH = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[645])))
	avz = 0
	bOI = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[189])))
	bOJ = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[1])))
	bOK = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[646])))
	fR = Fn6209(m, w8+798624, 8, bOH, avz, bOI, bOJ, bOK)
	a = m.M
	if fR == avz {
		goto cW
	}
	bOL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fR)+76)) = fQ
	w9 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < w9 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(fQ))) = w9 + 1
	if w9 == 1073741823 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(fQ))) = w9
	if w9 != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
eB:
	bOM = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bON = m.G9
	bOO = m.G1
	avA = *(*int32)(unsafe.Add(a, uint32(bOO)+uint32(_consts[647])))
	if bOM != bON {
		goto zS
	}
	bOP = m.Env.PyDict_SetItem(m, I, avA, fR)
	a = m.M
	avB = bOP
zT:
	if 0 <= avB {
		goto zU
	}
	BX = 0
	cA = 2377
	cB = fR
	cC = BX
	cD = BX
	cE = BX
	cF = BX
	goto S
zS:
	bOQ = m.Env.PyObject_SetItem(m, I, avA, fR)
	a = m.M
	avB = bOQ
	goto zT
zU:
	avC = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < avC {
		goto oM
	}
	avD = avC + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = avD
	if avD != 0 {
		goto oM
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
oM:
	c0 = m.Env.PyDict_New(m)
	a = m.M
	if c0 == 0 {
		eo = 2381
		goto X
	}
	avE = m.G1
	bOR = *(*int32)(unsafe.Add(a, uint32(avE)+uint32(_consts[618])))
	bOS = *(*int32)(unsafe.Add(a, uint32(avE)+uint32(_consts[321])))
	bOT = m.Env.PyDict_SetItem(m, c0, bOR, bOS)
	a = m.M
	if bOT < 0 {
		goto a8
	}
	avF = m.G1
	bOU = *(*int32)(unsafe.Add(a, uint32(avF)+uint32(_consts[328])))
	bOV = *(*int32)(unsafe.Add(a, uint32(avF)+uint32(_consts[182])))
	bOW = m.Env.PyDict_SetItem(m, c0, bOU, bOV)
	a = m.M
	if bOW < 0 {
		goto a8
	}
	avG = m.G1
	bOX = *(*int32)(unsafe.Add(a, uint32(avG)+uint32(_consts[284])))
	bOY = *(*int32)(unsafe.Add(a, uint32(avG)+uint32(_consts[606])))
	bOZ = m.Env.PyDict_SetItem(m, c0, bOX, bOY)
	a = m.M
	if bOZ < 0 {
		goto a8
	}
	avH = m.G1
	bO0 = *(*int32)(unsafe.Add(a, uint32(avH)+uint32(_consts[192])))
	bO1 = *(*int32)(unsafe.Add(a, uint32(avH)+uint32(_consts[166])))
	bO2 = m.Env.PyDict_SetItem(m, c0, bO0, bO1)
	a = m.M
	if bO2 < 0 {
		goto a8
	}
	xa = m.G1
	bO3 = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[648])))
	avI = 0
	bO4 = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[189])))
	bO5 = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[1])))
	bO6 = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[649])))
	fS = Fn6209(m, xa+798640, 8, bO3, avI, bO4, bO5, bO6)
	a = m.M
	if fS == avI {
		goto a8
	}
	bO7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fS)+76)) = c0
	xb = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < xb {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = xb + 1
	if xb == 1073741823 {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = xb
	if xb != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
eC:
	bO8 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bO9 = m.G9
	bPa = m.G1
	avJ = *(*int32)(unsafe.Add(a, uint32(bPa)+uint32(_consts[650])))
	if bO8 != bO9 {
		goto zV
	}
	bPb = m.Env.PyDict_SetItem(m, I, avJ, fS)
	a = m.M
	avK = bPb
zW:
	if 0 <= avK {
		goto zX
	}
	xc = 0
	r = 2381
	s = xc
	t = xc
	u = aC
	v = bg
	q = aL
	w = xc
	x = I
	y = xc
	z = xc
	A = fS
	goto b
zV:
	bPc = m.Env.PyObject_SetItem(m, I, avJ, fS)
	a = m.M
	avK = bPc
	goto zW
zX:
	avL = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < avL {
		goto oN
	}
	avM = avL + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = avM
	if avM != 0 {
		goto oN
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
oN:
	bPd = m.G1
	bPe = *(*int32)(unsafe.Add(a, uint32(bPd)+uint32(_consts[617])))
	iW = Fn6210(m, aL, bPe, aC, I)
	a = m.M
	if iW == 0 {
		eo = 2272
		goto X
	}
	bPf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iW)
	a = m.M
	Fn6213(m, bg, iW)
	a = m.M
	avN = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < avN {
		goto oO
	}
	avO = avN + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = avO
	if avO != 0 {
		goto oO
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
oO:
	avP = m.G1
	bPg = *(*int32)(unsafe.Add(a, uint32(avP)+uint32(_consts[1])))
	bPh = *(*int32)(unsafe.Add(a, uint32(avP)+uint32(_consts[617])))
	bPi = m.Env.PyDict_SetItem(m, bPg, bPh, iW)
	a = m.M
	if !(0 <= bPi) {
		rN = 0
		r = 2272
		s = rN
		t = rN
		u = aC
		v = rN
		q = aL
		w = rN
		x = I
		y = rN
		z = rN
		A = iW
		goto b
	}
	avQ = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < avQ {
		goto oP
	}
	avR = avQ + -1
	*(*int32)(unsafe.Add(a, uint32(iW))) = avR
	if avR != 0 {
		goto oP
	}
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
oP:
	avS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < avS {
		goto oQ
	}
	avT = avS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = avT
	if avT != 0 {
		goto oQ
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
oQ:
	avU = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < avU {
		goto oR
	}
	avV = avU + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = avV
	if avV != 0 {
		goto oR
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
oR:
	avW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < avW {
		goto oS
	}
	avX = avW + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = avX
	if avX != 0 {
		goto oS
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
oS:
	fT = m.Env.PyDict_New(m)
	a = m.M
	if fT == 0 {
		ax = 2396
		ay = 1
		goto x
	}
	avY = m.G1
	bPj = *(*int32)(unsafe.Add(a, uint32(avY)+uint32(_consts[651])))
	bPk = *(*int32)(unsafe.Add(a, uint32(avY)+uint32(_consts[321])))
	bPl = m.Env.PyDict_SetItem(m, fT, bPj, bPk)
	a = m.M
	if bPl < 0 {
		goto cX
	}
	avZ = m.G1
	bPm = *(*int32)(unsafe.Add(a, uint32(avZ)+uint32(_consts[192])))
	bPn = *(*int32)(unsafe.Add(a, uint32(avZ)+uint32(_consts[652])))
	bPo = m.Env.PyDict_SetItem(m, fT, bPm, bPn)
	a = m.M
	if bPo < 0 {
		goto cX
	}
	xd = m.G1
	He = 0
	bPp = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[653])))
	bPq = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[189])))
	bPr = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[1])))
	bPs = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[654])))
	iX = Fn6209(m, xd+798656, He, bPp, He, bPq, bPr, bPs)
	a = m.M
	if iX == He {
		goto cX
	}
	bPt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iX)+76)) = fT
	xe = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < xe {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(fT))) = xe + 1
	if xe == 1073741823 {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(fT))) = xe
	if xe != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
eD:
	av0 = 0
	av1 = m.G1
	bPu = *(*int32)(unsafe.Add(a, uint32(av1)+uint32(_consts[1])))
	bPv = *(*int32)(unsafe.Add(a, uint32(av1)+uint32(_consts[653])))
	bPw = m.Env.PyDict_SetItem(m, bPu, bPv, iX)
	a = m.M
	if !(av0 <= bPw) {
		s1 = 2396
		s2 = iX
		s3 = av0
		goto aC
	}
	av2 = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < av2 {
		goto oT
	}
	av3 = av2 + -1
	*(*int32)(unsafe.Add(a, uint32(iX))) = av3
	if av3 != 0 {
		goto oT
	}
	m.Env.X_Py_Dealloc(m, iX)
	a = m.M
oT:
	dY = m.Env.PyDict_New(m)
	a = m.M
	if dY == 0 {
		ax = 2413
		ay = 1
		goto x
	}
	av4 = m.G1
	bPx = *(*int32)(unsafe.Add(a, uint32(av4)+uint32(_consts[328])))
	bPy = *(*int32)(unsafe.Add(a, uint32(av4)+uint32(_consts[182])))
	bPz = m.Env.PyDict_SetItem(m, dY, bPx, bPy)
	a = m.M
	if bPz < 0 {
		goto he
	}
	av5 = m.G1
	bPA = *(*int32)(unsafe.Add(a, uint32(av5)+uint32(_consts[192])))
	bPB = *(*int32)(unsafe.Add(a, uint32(av5)+uint32(_consts[275])))
	bPC = m.Env.PyDict_SetItem(m, dY, bPA, bPB)
	a = m.M
	if bPC < 0 {
		goto he
	}
	xf = m.G1
	av6 = 0
	bPD = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[655])))
	bPE = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[189])))
	bPF = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[1])))
	bPG = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[656])))
	iY = Fn6209(m, xf+798672, av6, bPD, av6, bPE, bPF, bPG)
	a = m.M
	if iY == 0 {
		bM = 2413
		bN = dY
		goto J
	}
	bPH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iY)+76)) = dY
	xg = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < xg {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = xg + 1
	if xg == 1073741823 {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = xg
	if xg != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
eE:
	av7 = m.G1
	bPI = *(*int32)(unsafe.Add(a, uint32(av7)+uint32(_consts[1])))
	bPJ = *(*int32)(unsafe.Add(a, uint32(av7)+uint32(_consts[655])))
	bPK = m.Env.PyDict_SetItem(m, bPI, bPJ, iY)
	a = m.M
	if !(0 <= bPK) {
		BY = 0
		ta = BY
		tb = b
		tc = 2413
		td = 1
		te = BY
		tf = BY
		tg = BY
		th = iY
		goto aP
	}
	av8 = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < av8 {
		goto oU
	}
	av9 = av8 + -1
	*(*int32)(unsafe.Add(a, uint32(iY))) = av9
	if av9 != 0 {
		goto oU
	}
	m.Env.X_Py_Dealloc(m, iY)
	a = m.M
oU:
	bPL = m.G1
	bPM = *(*int32)(unsafe.Add(a, uint32(bPL)+uint32(_consts[169])))
	rO = Fn6204(m, bPM)
	a = m.M
	if rO == 0 {
		ax = 2423
		ay = 1
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rO
	bh = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bh == 0 {
		Hf = 0
		CA = Hf
		CB = 2423
		CC = 1
		CD = Hf
		CE = Hf
		CF = rO
		goto bE
	}
	awa = *(*int32)(unsafe.Add(a, uint32(rO)))
	if 1073741823 < awa {
		goto oV
	}
	awb = awa + -1
	*(*int32)(unsafe.Add(a, uint32(rO))) = awb
	if awb != 0 {
		goto oV
	}
	m.Env.X_Py_Dealloc(m, rO)
	a = m.M
oV:
	awc = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < awc {
		goto zY
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = awc + 1
zY:
	aH = Fn6206(m, bh)
	a = m.M
	if aH == 0 {
		BZ = 0
		Dl = 2423
		Dm = BZ
		Dn = bh
		Do = bh
		Dp = BZ
		Dq = BZ
		Dr = BZ
		goto br
	}
	awd = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < awd {
		goto oW
	}
	awe = awd + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = awe
	if awe != 0 {
		goto oW
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
oW:
	a9 = Fn6207(m, aH)
	a = m.M
	if a9 == 0 {
		s1 = 2423
		s2 = bh
		s3 = aH
		goto aC
	}
	awf = m.G1
	awg = *(*int32)(unsafe.Add(a, uint32(awf)+uint32(_consts[657])))
	bPN = *(*int32)(unsafe.Add(a, uint32(awf)+uint32(_consts[189])))
	af = Fn6208(m, a9, aH, awg, awg, bPN, 0)
	a = m.M
	if af == 0 {
		Hg = 0
		Dl = 2423
		Dm = Hg
		Dn = a9
		Do = bh
		Dp = Hg
		Dq = aH
		Dr = Hg
		goto br
	}
	if aH == bh {
		goto zZ
	}
	bPO = m.G1
	bPP = m.Env.PyDict_SetItemString(m, af, bPO+88111, bh)
	a = m.M
	if !(0 <= bPP) {
		rP = 0
		r = 2423
		s = rP
		t = rP
		u = a9
		v = rP
		q = bh
		w = rP
		x = aH
		y = rP
		z = rP
		A = af
		goto b
	}
zZ:
	awh = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < awh {
		goto oX
	}
	awi = awh + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = awi
	if awi != 0 {
		goto oX
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
oX:
	c1 = m.Env.PyDict_New(m)
	a = m.M
	if c1 == 0 {
		nF = 2424
		nG = 1
		goto av
	}
	awj = m.G1
	bPQ = *(*int32)(unsafe.Add(a, uint32(awj)+uint32(_consts[618])))
	bPR = *(*int32)(unsafe.Add(a, uint32(awj)+uint32(_consts[658])))
	bPS = m.Env.PyDict_SetItem(m, c1, bPQ, bPR)
	a = m.M
	if bPS < 0 {
		goto hf
	}
	b2 = m.Env.PyDict_New(m)
	a = m.M
	if b2 == 0 {
		goto hf
	}
	awk = m.G1
	bPT = *(*int32)(unsafe.Add(a, uint32(awk)+uint32(_consts[320])))
	bPU = *(*int32)(unsafe.Add(a, uint32(awk)+uint32(_consts[321])))
	bPV = m.Env.PyDict_SetItem(m, b2, bPT, bPU)
	a = m.M
	if bPV < 0 {
		goto a9
	}
	awl = m.G1
	bPW = *(*int32)(unsafe.Add(a, uint32(awl)+uint32(_consts[612])))
	bPX = *(*int32)(unsafe.Add(a, uint32(awl)+uint32(_consts[609])))
	bPY = m.Env.PyDict_SetItem(m, b2, bPW, bPX)
	a = m.M
	if bPY < 0 {
		goto a9
	}
	awm = m.G1
	bPZ = *(*int32)(unsafe.Add(a, uint32(awm)+uint32(_consts[618])))
	bP0 = *(*int32)(unsafe.Add(a, uint32(awm)+uint32(_consts[619])))
	bP1 = m.Env.PyDict_SetItem(m, b2, bPZ, bP0)
	a = m.M
	if bP1 < 0 {
		goto a9
	}
	awn = m.G1
	bP2 = *(*int32)(unsafe.Add(a, uint32(awn)+uint32(_consts[613])))
	bP3 = *(*int32)(unsafe.Add(a, uint32(awn)+uint32(_consts[275])))
	bP4 = m.Env.PyDict_SetItem(m, b2, bP2, bP3)
	a = m.M
	if bP4 < 0 {
		goto a9
	}
	awo = m.G1
	bP5 = *(*int32)(unsafe.Add(a, uint32(awo)+uint32(_consts[192])))
	bP6 = *(*int32)(unsafe.Add(a, uint32(awo)+uint32(_consts[193])))
	bP7 = m.Env.PyDict_SetItem(m, b2, bP5, bP6)
	a = m.M
	if bP7 < 0 {
		goto a9
	}
	xh = m.G1
	awp = 0
	bP8 = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[659])))
	bP9 = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[189])))
	bQa = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[1])))
	bQb = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[660])))
	dZ = Fn6209(m, xh+798688, awp, bP8, awp, bP9, bQa, bQb)
	a = m.M
	if dZ == 0 {
		xi = 0
		r = 2424
		s = xi
		t = xi
		u = a9
		v = b2
		q = c1
		w = xi
		x = aH
		y = xi
		z = xi
		A = af
		goto b
	}
	bQc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dZ)+68)) = c1
	awq = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < awq {
		goto z0
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = awq + 1
z0:
	*(*int32)(unsafe.Add(a, uint32(dZ)+76)) = b2
	awr = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < awr {
		goto z1
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = awr + 1
z1:
	aws = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < aws {
		goto oY
	}
	awt = aws + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = awt
	if awt != 0 {
		goto oY
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
oY:
	awu = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < awu {
		goto oZ
	}
	awv = awu + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = awv
	if awv != 0 {
		goto oZ
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
oZ:
	bQd = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bQe = m.G9
	bQf = m.G1
	aww = *(*int32)(unsafe.Add(a, uint32(bQf)+uint32(_consts[196])))
	if bQd != bQe {
		goto z2
	}
	bQg = m.Env.PyDict_SetItem(m, af, aww, dZ)
	a = m.M
	awx = bQg
z3:
	if 0 <= awx {
		goto z4
	}
	B0 = 0
	nH = B0
	nI = 2424
	nJ = 1
	nK = dZ
	nL = B0
	nM = B0
	nN = B0
	goto au
z2:
	bQh = m.Env.PyObject_SetItem(m, af, aww, dZ)
	a = m.M
	awx = bQh
	goto z3
z4:
	awy = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < awy {
		goto o0
	}
	awz = awy + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = awz
	if awz != 0 {
		goto o0
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
o0:
	fU = m.Env.PyDict_New(m)
	a = m.M
	if fU == 0 {
		nF = 2442
		nG = 1
		goto av
	}
	awA = m.G1
	bQi = *(*int32)(unsafe.Add(a, uint32(awA)+uint32(_consts[328])))
	bQj = *(*int32)(unsafe.Add(a, uint32(awA)+uint32(_consts[182])))
	bQk = m.Env.PyDict_SetItem(m, fU, bQi, bQj)
	a = m.M
	if bQk < 0 {
		goto cY
	}
	awB = m.G1
	bQl = *(*int32)(unsafe.Add(a, uint32(awB)+uint32(_consts[192])))
	bQm = *(*int32)(unsafe.Add(a, uint32(awB)+uint32(_consts[329])))
	bQn = m.Env.PyDict_SetItem(m, fU, bQl, bQm)
	a = m.M
	if bQn < 0 {
		goto cY
	}
	xj = m.G1
	Hh = 0
	bQo = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[661])))
	bQp = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[189])))
	bQq = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[1])))
	bQr = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[662])))
	fV = Fn6209(m, xj+798704, Hh, bQo, Hh, bQp, bQq, bQr)
	a = m.M
	if fV == Hh {
		goto cY
	}
	bQs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fV)+76)) = fU
	xk = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < xk {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(fU))) = xk + 1
	if xk == 1073741823 {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(fU))) = xk
	if xk != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
eF:
	bQt = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bQu = m.G9
	bQv = m.G1
	awC = *(*int32)(unsafe.Add(a, uint32(bQv)+uint32(_consts[332])))
	if bQt != bQu {
		goto z5
	}
	bQw = m.Env.PyDict_SetItem(m, af, awC, fV)
	a = m.M
	awD = bQw
z6:
	if 0 <= awD {
		goto z7
	}
	xl = 0
	e = xl
	d = b
	o = 2442
	p = 1
	f = xl
	g = xl
	h = xl
	i = xl
	j = a9
	k = fV
	l = af
	n = aH
	goto a
z5:
	bQx = m.Env.PyObject_SetItem(m, af, awC, fV)
	a = m.M
	awD = bQx
	goto z6
z7:
	awE = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < awE {
		goto o1
	}
	awF = awE + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = awF
	if awF != 0 {
		goto o1
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
o1:
	d0 = m.Env.PyDict_New(m)
	a = m.M
	if d0 == 0 {
		nF = 2445
		nG = 1
		goto av
	}
	awG = m.G1
	bQy = *(*int32)(unsafe.Add(a, uint32(awG)+uint32(_consts[328])))
	bQz = *(*int32)(unsafe.Add(a, uint32(awG)+uint32(_consts[182])))
	bQA = m.Env.PyDict_SetItem(m, d0, bQy, bQz)
	a = m.M
	if bQA < 0 {
		goto bK
	}
	awH = m.G1
	bQB = *(*int32)(unsafe.Add(a, uint32(awH)+uint32(_consts[320])))
	bQC = *(*int32)(unsafe.Add(a, uint32(awH)+uint32(_consts[321])))
	bQD = m.Env.PyDict_SetItem(m, d0, bQB, bQC)
	a = m.M
	if bQD < 0 {
		goto bK
	}
	awI = m.G1
	bQE = *(*int32)(unsafe.Add(a, uint32(awI)+uint32(_consts[192])))
	bQF = *(*int32)(unsafe.Add(a, uint32(awI)+uint32(_consts[329])))
	bQG = m.Env.PyDict_SetItem(m, d0, bQE, bQF)
	a = m.M
	if bQG < 0 {
		goto bK
	}
	xm = m.G1
	Hi = 0
	bQH = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[663])))
	bQI = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[189])))
	bQJ = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[1])))
	bQK = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[664])))
	fW = Fn6209(m, xm+798720, Hi, bQH, Hi, bQI, bQJ, bQK)
	a = m.M
	if fW == Hi {
		goto bK
	}
	bQL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fW)+76)) = d0
	xn = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < xn {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = xn + 1
	if xn == 1073741823 {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = xn
	if xn != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
eG:
	bQM = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bQN = m.G9
	bQO = m.G1
	awJ = *(*int32)(unsafe.Add(a, uint32(bQO)+uint32(_consts[665])))
	if bQM != bQN {
		goto z8
	}
	bQP = m.Env.PyDict_SetItem(m, af, awJ, fW)
	a = m.M
	awK = bQP
z9:
	if 0 <= awK {
		goto Aa
	}
	B1 = 0
	nH = B1
	nI = 2445
	nJ = 1
	nK = fW
	nL = B1
	nM = B1
	nN = B1
	goto au
z8:
	bQQ = m.Env.PyObject_SetItem(m, af, awJ, fW)
	a = m.M
	awK = bQQ
	goto z9
Aa:
	awL = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < awL {
		goto o2
	}
	awM = awL + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = awM
	if awM != 0 {
		goto o2
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
o2:
	d1 = m.Env.PyDict_New(m)
	a = m.M
	if d1 == 0 {
		nF = 2461
		nG = 1
		goto av
	}
	awN = m.G1
	bQR = *(*int32)(unsafe.Add(a, uint32(awN)+uint32(_consts[320])))
	bQS = *(*int32)(unsafe.Add(a, uint32(awN)+uint32(_consts[321])))
	bQT = m.Env.PyDict_SetItem(m, d1, bQR, bQS)
	a = m.M
	if bQT < 0 {
		goto bL
	}
	awO = m.G1
	bQU = *(*int32)(unsafe.Add(a, uint32(awO)+uint32(_consts[666])))
	bQV = *(*int32)(unsafe.Add(a, uint32(awO)+uint32(_consts[321])))
	bQW = m.Env.PyDict_SetItem(m, d1, bQU, bQV)
	a = m.M
	if bQW < 0 {
		goto bL
	}
	awP = m.G1
	bQX = *(*int32)(unsafe.Add(a, uint32(awP)+uint32(_consts[192])))
	bQY = *(*int32)(unsafe.Add(a, uint32(awP)+uint32(_consts[324])))
	bQZ = m.Env.PyDict_SetItem(m, d1, bQX, bQY)
	a = m.M
	if bQZ < 0 {
		goto bL
	}
	xo = m.G1
	Hj = 0
	bQ0 = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[667])))
	bQ1 = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[189])))
	bQ2 = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[1])))
	bQ3 = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[668])))
	fX = Fn6209(m, xo+798736, Hj, bQ0, Hj, bQ1, bQ2, bQ3)
	a = m.M
	if fX == Hj {
		goto bL
	}
	bQ4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fX)+76)) = d1
	xp = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < xp {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = xp + 1
	if xp == 1073741823 {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = xp
	if xp != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
eH:
	bQ5 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bQ6 = m.G9
	bQ7 = m.G1
	awQ = *(*int32)(unsafe.Add(a, uint32(bQ7)+uint32(_consts[669])))
	if bQ5 != bQ6 {
		goto Ab
	}
	bQ8 = m.Env.PyDict_SetItem(m, af, awQ, fX)
	a = m.M
	awR = bQ8
Ac:
	if 0 <= awR {
		goto Ad
	}
	xq = 0
	e = xq
	d = b
	o = 2461
	p = 1
	f = xq
	g = xq
	h = xq
	i = xq
	j = a9
	k = fX
	l = af
	n = aH
	goto a
Ab:
	bQ9 = m.Env.PyObject_SetItem(m, af, awQ, fX)
	a = m.M
	awR = bQ9
	goto Ac
Ad:
	awS = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < awS {
		goto o3
	}
	awT = awS + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = awT
	if awT != 0 {
		goto o3
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
o3:
	c2 = m.Env.PyDict_New(m)
	a = m.M
	if c2 == 0 {
		nF = 2471
		nG = 1
		goto av
	}
	awU = m.G1
	bRa = *(*int32)(unsafe.Add(a, uint32(awU)+uint32(_consts[328])))
	bRb = *(*int32)(unsafe.Add(a, uint32(awU)+uint32(_consts[182])))
	bRc = m.Env.PyDict_SetItem(m, c2, bRa, bRb)
	a = m.M
	if bRc < 0 {
		goto ba
	}
	awV = m.G1
	bRd = *(*int32)(unsafe.Add(a, uint32(awV)+uint32(_consts[435])))
	bRe = *(*int32)(unsafe.Add(a, uint32(awV)+uint32(_consts[181])))
	bRf = m.Env.PyDict_SetItem(m, c2, bRd, bRe)
	a = m.M
	if bRf < 0 {
		goto ba
	}
	awW = m.G1
	bRg = *(*int32)(unsafe.Add(a, uint32(awW)+uint32(_consts[436])))
	bRh = *(*int32)(unsafe.Add(a, uint32(awW)+uint32(_consts[437])))
	bRi = m.Env.PyDict_SetItem(m, c2, bRg, bRh)
	a = m.M
	if bRi < 0 {
		goto ba
	}
	awX = m.G1
	bRj = *(*int32)(unsafe.Add(a, uint32(awX)+uint32(_consts[192])))
	bRk = *(*int32)(unsafe.Add(a, uint32(awX)+uint32(_consts[193])))
	bRl = m.Env.PyDict_SetItem(m, c2, bRj, bRk)
	a = m.M
	if bRl < 0 {
		goto ba
	}
	xr = m.G1
	bRm = *(*int32)(unsafe.Add(a, uint32(xr)+uint32(_consts[670])))
	awY = 0
	bRn = *(*int32)(unsafe.Add(a, uint32(xr)+uint32(_consts[189])))
	bRo = *(*int32)(unsafe.Add(a, uint32(xr)+uint32(_consts[1])))
	bRp = *(*int32)(unsafe.Add(a, uint32(xr)+uint32(_consts[671])))
	fY = Fn6209(m, xr+798752, 8, bRm, awY, bRn, bRo, bRp)
	a = m.M
	if fY == awY {
		goto ba
	}
	bRq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fY)+76)) = c2
	xs = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < xs {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = xs + 1
	if xs == 1073741823 {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = xs
	if xs != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
eI:
	bRr = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bRs = m.G9
	bRt = m.G1
	awZ = *(*int32)(unsafe.Add(a, uint32(bRt)+uint32(_consts[440])))
	if bRr != bRs {
		goto Ae
	}
	bRu = m.Env.PyDict_SetItem(m, af, awZ, fY)
	a = m.M
	aw0 = bRu
Af:
	if 0 <= aw0 {
		goto Ag
	}
	B2 = 0
	nH = B2
	nI = 2471
	nJ = 1
	nK = fY
	nL = B2
	nM = B2
	nN = B2
	goto au
Ae:
	bRv = m.Env.PyObject_SetItem(m, af, awZ, fY)
	a = m.M
	aw0 = bRv
	goto Af
Ag:
	aw1 = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < aw1 {
		goto o4
	}
	aw2 = aw1 + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = aw2
	if aw2 != 0 {
		goto o4
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
o4:
	d2 = m.Env.PyDict_New(m)
	a = m.M
	if d2 == 0 {
		nF = 2475
		nG = 1
		goto av
	}
	aw3 = m.G1
	bRw = *(*int32)(unsafe.Add(a, uint32(aw3)+uint32(_consts[318])))
	bRx = *(*int32)(unsafe.Add(a, uint32(aw3)+uint32(_consts[321])))
	bRy = m.Env.PyDict_SetItem(m, d2, bRw, bRx)
	a = m.M
	if bRy < 0 {
		goto bM
	}
	aw4 = m.G1
	bRz = *(*int32)(unsafe.Add(a, uint32(aw4)+uint32(_consts[492])))
	bRA = *(*int32)(unsafe.Add(a, uint32(aw4)+uint32(_consts[257])))
	bRB = m.Env.PyDict_SetItem(m, d2, bRz, bRA)
	a = m.M
	if bRB < 0 {
		goto bM
	}
	aw5 = m.G1
	bRC = *(*int32)(unsafe.Add(a, uint32(aw5)+uint32(_consts[192])))
	bRD = *(*int32)(unsafe.Add(a, uint32(aw5)+uint32(_consts[154])))
	bRE = m.Env.PyDict_SetItem(m, d2, bRC, bRD)
	a = m.M
	if bRE < 0 {
		goto bM
	}
	xt = m.G1
	Hk = 0
	bRF = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[672])))
	bRG = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[189])))
	bRH = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[1])))
	bRI = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[673])))
	fZ = Fn6209(m, xt+798768, Hk, bRF, Hk, bRG, bRH, bRI)
	a = m.M
	if fZ == Hk {
		goto bM
	}
	bRJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fZ)+76)) = d2
	xu = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < xu {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = xu + 1
	if xu == 1073741823 {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = xu
	if xu != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
eJ:
	bRK = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bRL = m.G9
	bRM = m.G1
	aw6 = *(*int32)(unsafe.Add(a, uint32(bRM)+uint32(_consts[495])))
	if bRK != bRL {
		goto Ah
	}
	bRN = m.Env.PyDict_SetItem(m, af, aw6, fZ)
	a = m.M
	aw7 = bRN
Ai:
	if 0 <= aw7 {
		goto Aj
	}
	xv = 0
	e = xv
	d = b
	o = 2475
	p = 1
	f = xv
	g = xv
	h = xv
	i = xv
	j = a9
	k = fZ
	l = af
	n = aH
	goto a
Ah:
	bRO = m.Env.PyObject_SetItem(m, af, aw6, fZ)
	a = m.M
	aw7 = bRO
	goto Ai
Aj:
	aw8 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < aw8 {
		goto o5
	}
	aw9 = aw8 + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = aw9
	if aw9 != 0 {
		goto o5
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
o5:
	bRP = m.G1
	bRQ = *(*int32)(unsafe.Add(a, uint32(bRP)+uint32(_consts[657])))
	nf = Fn6210(m, a9, bRQ, aH, af)
	a = m.M
	if nf == 0 {
		nF = 2423
		nG = 1
		goto av
	}
	bRR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nf)
	a = m.M
	axa = m.G1
	bRS = *(*int32)(unsafe.Add(a, uint32(axa)+uint32(_consts[1])))
	bRT = *(*int32)(unsafe.Add(a, uint32(axa)+uint32(_consts[657])))
	bRU = m.Env.PyDict_SetItem(m, bRS, bRT, nf)
	a = m.M
	if !(0 <= bRU) {
		xw = 0
		e = xw
		d = b
		o = 2423
		p = 1
		f = xw
		g = xw
		h = xw
		i = xw
		j = a9
		k = nf
		l = af
		n = aH
		goto a
	}
	axb = *(*int32)(unsafe.Add(a, uint32(nf)))
	if 1073741823 < axb {
		goto o6
	}
	axc = axb + -1
	*(*int32)(unsafe.Add(a, uint32(nf))) = axc
	if axc != 0 {
		goto o6
	}
	m.Env.X_Py_Dealloc(m, nf)
	a = m.M
o6:
	axd = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < axd {
		goto o7
	}
	axe = axd + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = axe
	if axe != 0 {
		goto o7
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
o7:
	axf = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < axf {
		goto o8
	}
	axg = axf + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = axg
	if axg != 0 {
		goto o8
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
o8:
	axh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < axh {
		goto o9
	}
	axi = axh + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = axi
	if axi != 0 {
		goto o9
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
o9:
	bRV = m.G1
	bRW = *(*int32)(unsafe.Add(a, uint32(bRV)+uint32(_consts[169])))
	rQ = Fn6204(m, bRW)
	a = m.M
	if rQ == 0 {
		ax = 2479
		ay = 1
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rQ
	bD = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bD == 0 {
		rR = 0
		ce = rR
		cf = b
		cg = 2479
		ch = 1
		ci = rR
		cj = rR
		ck = rR
		cl = rR
		cm = rR
		cn = rQ
		goto R
	}
	axj = *(*int32)(unsafe.Add(a, uint32(rQ)))
	if 1073741823 < axj {
		goto pa
	}
	axk = axj + -1
	*(*int32)(unsafe.Add(a, uint32(rQ))) = axk
	if axk != 0 {
		goto pa
	}
	m.Env.X_Py_Dealloc(m, rQ)
	a = m.M
pa:
	axl = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < axl {
		goto Ak
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = axl + 1
Ak:
	c3 = Fn6206(m, bD)
	a = m.M
	if c3 == 0 {
		xx = 0
		ce = xx
		cf = b
		cg = 2479
		ch = 1
		ci = xx
		cj = xx
		ck = xx
		cl = xx
		cm = bD
		cn = bD
		goto R
	}
	axm = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < axm {
		goto pb
	}
	axn = axm + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = axn
	if axn != 0 {
		goto pb
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
pb:
	f0 = Fn6207(m, c3)
	a = m.M
	if f0 == 0 {
		rS = 0
		aNl = rS
		aNm = 2479
		aNn = 1
		aNo = rS
		aNp = rS
		aNq = rS
		aNr = rS
		aNs = rS
		goto hg
	}
	axo = m.G1
	axp = *(*int32)(unsafe.Add(a, uint32(axo)+uint32(_consts[674])))
	bRX = *(*int32)(unsafe.Add(a, uint32(axo)+uint32(_consts[189])))
	ak = Fn6208(m, f0, c3, axp, axp, bRX, 0)
	a = m.M
	if ak == 0 {
		xy = 0
		aNl = xy
		aNm = 2479
		aNn = 1
		aNo = xy
		aNp = xy
		aNq = xy
		aNr = xy
		aNs = f0
		goto hg
	}
	if c3 == bD {
		goto Al
	}
	bRY = m.G1
	bRZ = m.Env.PyDict_SetItemString(m, ak, bRY+88111, bD)
	a = m.M
	if !(0 <= bRZ) {
		Hl = 0
		nz = Hl
		nA = 2479
		nB = 1
		nC = Hl
		nD = Hl
		nE = bD
		goto aw
	}
Al:
	axq = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < axq {
		goto pc
	}
	axr = axq + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = axr
	if axr != 0 {
		goto pc
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
pc:
	c4 = m.Env.PyDict_New(m)
	a = m.M
	if c4 == 0 {
		gq = 2480
		gr = 1
		goto ag
	}
	bR0 = m.G1
	bR1 = *(*int32)(unsafe.Add(a, uint32(bR0)+uint32(_consts[319])))
	bR2 = m.G5
	bR3 = m.Env.PyDict_SetItem(m, c4, bR1, bR2)
	a = m.M
	if bR3 < 0 {
		goto cZ
	}
	bR4 = m.G1
	bR5 = *(*int32)(unsafe.Add(a, uint32(bR4)+uint32(_consts[299])))
	bR6 = m.G5
	bR7 = m.Env.PyDict_SetItem(m, c4, bR5, bR6)
	a = m.M
	if bR7 < 0 {
		goto cZ
	}
	c5 = m.Env.PyDict_New(m)
	a = m.M
	if c5 == 0 {
		goto cZ
	}
	axs = m.G1
	bR8 = *(*int32)(unsafe.Add(a, uint32(axs)+uint32(_consts[319])))
	bR9 = *(*int32)(unsafe.Add(a, uint32(axs)+uint32(_consts[325])))
	bSa = m.Env.PyDict_SetItem(m, c5, bR8, bR9)
	a = m.M
	if bSa < 0 {
		goto bN
	}
	axt = m.G1
	bSb = *(*int32)(unsafe.Add(a, uint32(axt)+uint32(_consts[299])))
	bSc = *(*int32)(unsafe.Add(a, uint32(axt)+uint32(_consts[300])))
	bSd = m.Env.PyDict_SetItem(m, c5, bSb, bSc)
	a = m.M
	if bSd < 0 {
		goto bN
	}
	axu = m.G1
	bSe = *(*int32)(unsafe.Add(a, uint32(axu)+uint32(_consts[192])))
	bSf = *(*int32)(unsafe.Add(a, uint32(axu)+uint32(_consts[193])))
	bSg = m.Env.PyDict_SetItem(m, c5, bSe, bSf)
	a = m.M
	if bSg < 0 {
		goto bN
	}
	xz = m.G1
	Hm = 0
	bSh = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[675])))
	bSi = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[189])))
	bSj = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[1])))
	bSk = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[676])))
	d3 = Fn6209(m, xz+798784, Hm, bSh, Hm, bSi, bSj, bSk)
	a = m.M
	if d3 == Hm {
		goto bN
	}
	bSl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d3)+68)) = c4
	axv = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < axv {
		goto Am
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = axv + 1
Am:
	*(*int32)(unsafe.Add(a, uint32(d3)+76)) = c5
	axw = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < axw {
		goto An
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = axw + 1
An:
	axx = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < axx {
		goto pd
	}
	axy = axx + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = axy
	if axy != 0 {
		goto pd
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
pd:
	axz = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < axz {
		goto pe
	}
	axA = axz + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = axA
	if axA != 0 {
		goto pe
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
pe:
	bSm = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bSn = m.G9
	bSo = m.G1
	axB = *(*int32)(unsafe.Add(a, uint32(bSo)+uint32(_consts[196])))
	if bSm != bSn {
		goto Ao
	}
	bSp = m.Env.PyDict_SetItem(m, ak, axB, d3)
	a = m.M
	axC = bSp
Ap:
	if 0 <= axC {
		goto Aq
	}
	aNb = 2480
	aNc = d3
	goto hi
Ao:
	bSq = m.Env.PyObject_SetItem(m, ak, axB, d3)
	a = m.M
	axC = bSq
	goto Ap
Aq:
	axD = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < axD {
		goto pf
	}
	axE = axD + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = axE
	if axE != 0 {
		goto pf
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
pf:
	c6 = m.Env.PyDict_New(m)
	a = m.M
	if c6 == 0 {
		gq = 2499
		gr = 1
		goto ag
	}
	axF = m.G1
	bSr = *(*int32)(unsafe.Add(a, uint32(axF)+uint32(_consts[618])))
	bSs = *(*int32)(unsafe.Add(a, uint32(axF)+uint32(_consts[658])))
	bSt = m.Env.PyDict_SetItem(m, c6, bSr, bSs)
	a = m.M
	if bSt < 0 {
		goto hj
	}
	b3 = m.Env.PyDict_New(m)
	a = m.M
	if b3 == 0 {
		goto hj
	}
	axG = m.G1
	bSu = *(*int32)(unsafe.Add(a, uint32(axG)+uint32(_consts[320])))
	bSv = *(*int32)(unsafe.Add(a, uint32(axG)+uint32(_consts[321])))
	bSw = m.Env.PyDict_SetItem(m, b3, bSu, bSv)
	a = m.M
	if bSw < 0 {
		goto bb
	}
	axH = m.G1
	bSx = *(*int32)(unsafe.Add(a, uint32(axH)+uint32(_consts[612])))
	bSy = *(*int32)(unsafe.Add(a, uint32(axH)+uint32(_consts[609])))
	bSz = m.Env.PyDict_SetItem(m, b3, bSx, bSy)
	a = m.M
	if bSz < 0 {
		goto bb
	}
	axI = m.G1
	bSA = *(*int32)(unsafe.Add(a, uint32(axI)+uint32(_consts[618])))
	bSB = *(*int32)(unsafe.Add(a, uint32(axI)+uint32(_consts[619])))
	bSC = m.Env.PyDict_SetItem(m, b3, bSA, bSB)
	a = m.M
	if bSC < 0 {
		goto bb
	}
	axJ = m.G1
	bSD = *(*int32)(unsafe.Add(a, uint32(axJ)+uint32(_consts[613])))
	bSE = *(*int32)(unsafe.Add(a, uint32(axJ)+uint32(_consts[275])))
	bSF = m.Env.PyDict_SetItem(m, b3, bSD, bSE)
	a = m.M
	if bSF < 0 {
		goto bb
	}
	axK = m.G1
	bSG = *(*int32)(unsafe.Add(a, uint32(axK)+uint32(_consts[192])))
	bSH = *(*int32)(unsafe.Add(a, uint32(axK)+uint32(_consts[193])))
	bSI = m.Env.PyDict_SetItem(m, b3, bSG, bSH)
	a = m.M
	if bSI < 0 {
		goto bb
	}
	xA = m.G1
	axL = 0
	bSJ = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[677])))
	bSK = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[189])))
	bSL = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[1])))
	bSM = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[678])))
	d4 = Fn6209(m, xA+798800, axL, bSJ, axL, bSK, bSL, bSM)
	a = m.M
	if d4 == 0 {
		xB = 0
		Cb = 2499
		Cc = b3
		Cd = xB
		Ce = xB
		Cf = c6
		Cg = xB
		Ch = xB
		Ci = xB
		goto bO
	}
	bSN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d4)+68)) = c6
	axM = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < axM {
		goto Ar
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = axM + 1
Ar:
	*(*int32)(unsafe.Add(a, uint32(d4)+76)) = b3
	axN = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < axN {
		goto As
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = axN + 1
As:
	axO = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < axO {
		goto pg
	}
	axP = axO + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = axP
	if axP != 0 {
		goto pg
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
pg:
	axQ = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < axQ {
		goto ph
	}
	axR = axQ + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = axR
	if axR != 0 {
		goto ph
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
ph:
	bSO = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bSP = m.G9
	bSQ = m.G1
	axS = *(*int32)(unsafe.Add(a, uint32(bSQ)+uint32(_consts[679])))
	if bSO != bSP {
		goto At
	}
	bSR = m.Env.PyDict_SetItem(m, ak, axS, d4)
	a = m.M
	axT = bSR
Au:
	if 0 <= axT {
		goto Av
	}
	Hn = 0
	aNd = Hn
	aNe = 2499
	aNf = 1
	aNg = Hn
	aNh = Hn
	aNi = d4
	goto hh
At:
	bSS = m.Env.PyObject_SetItem(m, ak, axS, d4)
	a = m.M
	axT = bSS
	goto Au
Av:
	axU = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < axU {
		goto pi
	}
	axV = axU + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = axV
	if axV != 0 {
		goto pi
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
pi:
	f1 = m.Env.PyDict_New(m)
	a = m.M
	if f1 == 0 {
		gq = 2516
		gr = 1
		goto ag
	}
	axW = m.G1
	bST = *(*int32)(unsafe.Add(a, uint32(axW)+uint32(_consts[328])))
	bSU = *(*int32)(unsafe.Add(a, uint32(axW)+uint32(_consts[182])))
	bSV = m.Env.PyDict_SetItem(m, f1, bST, bSU)
	a = m.M
	if bSV < 0 {
		goto c1
	}
	axX = m.G1
	bSW = *(*int32)(unsafe.Add(a, uint32(axX)+uint32(_consts[192])))
	bSX = *(*int32)(unsafe.Add(a, uint32(axX)+uint32(_consts[329])))
	bSY = m.Env.PyDict_SetItem(m, f1, bSW, bSX)
	a = m.M
	if bSY < 0 {
		goto c1
	}
	xC = m.G1
	Ho = 0
	bSZ = *(*int32)(unsafe.Add(a, uint32(xC)+uint32(_consts[680])))
	bS0 = *(*int32)(unsafe.Add(a, uint32(xC)+uint32(_consts[189])))
	bS1 = *(*int32)(unsafe.Add(a, uint32(xC)+uint32(_consts[1])))
	bS2 = *(*int32)(unsafe.Add(a, uint32(xC)+uint32(_consts[681])))
	f2 = Fn6209(m, xC+798816, Ho, bSZ, Ho, bS0, bS1, bS2)
	a = m.M
	if f2 == Ho {
		goto c1
	}
	bS3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, f2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f2)+76)) = f1
	xD = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < xD {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(f1))) = xD + 1
	if xD == 1073741823 {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(f1))) = xD
	if xD != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
eK:
	bS4 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bS5 = m.G9
	bS6 = m.G1
	axY = *(*int32)(unsafe.Add(a, uint32(bS6)+uint32(_consts[332])))
	if bS4 != bS5 {
		goto Aw
	}
	bS7 = m.Env.PyDict_SetItem(m, ak, axY, f2)
	a = m.M
	axZ = bS7
Ax:
	if 0 <= axZ {
		goto Ay
	}
	xE = 0
	eg = xE
	eh = 2516
	ei = 1
	ej = f2
	ek = xE
	el = xE
	em = xE
	en = xE
	goto Y
Aw:
	bS8 = m.Env.PyObject_SetItem(m, ak, axY, f2)
	a = m.M
	axZ = bS8
	goto Ax
Ay:
	ax0 = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < ax0 {
		goto pj
	}
	ax1 = ax0 + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = ax1
	if ax1 != 0 {
		goto pj
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
pj:
	d5 = m.Env.PyDict_New(m)
	a = m.M
	if d5 == 0 {
		gq = 2520
		gr = 1
		goto ag
	}
	ax2 = m.G1
	bS9 = *(*int32)(unsafe.Add(a, uint32(ax2)+uint32(_consts[328])))
	bTa = *(*int32)(unsafe.Add(a, uint32(ax2)+uint32(_consts[182])))
	bTb = m.Env.PyDict_SetItem(m, d5, bS9, bTa)
	a = m.M
	if bTb < 0 {
		goto bP
	}
	ax3 = m.G1
	bTc = *(*int32)(unsafe.Add(a, uint32(ax3)+uint32(_consts[442])))
	bTd = *(*int32)(unsafe.Add(a, uint32(ax3)+uint32(_consts[321])))
	bTe = m.Env.PyDict_SetItem(m, d5, bTc, bTd)
	a = m.M
	if bTe < 0 {
		goto bP
	}
	ax4 = m.G1
	bTf = *(*int32)(unsafe.Add(a, uint32(ax4)+uint32(_consts[192])))
	bTg = *(*int32)(unsafe.Add(a, uint32(ax4)+uint32(_consts[329])))
	bTh = m.Env.PyDict_SetItem(m, d5, bTf, bTg)
	a = m.M
	if bTh < 0 {
		goto bP
	}
	xF = m.G1
	Hp = 0
	bTi = *(*int32)(unsafe.Add(a, uint32(xF)+uint32(_consts[682])))
	bTj = *(*int32)(unsafe.Add(a, uint32(xF)+uint32(_consts[189])))
	bTk = *(*int32)(unsafe.Add(a, uint32(xF)+uint32(_consts[1])))
	bTl = *(*int32)(unsafe.Add(a, uint32(xF)+uint32(_consts[683])))
	f3 = Fn6209(m, xF+798832, Hp, bTi, Hp, bTj, bTk, bTl)
	a = m.M
	if f3 == Hp {
		goto bP
	}
	bTm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, f3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f3)+76)) = d5
	xG = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < xG {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = xG + 1
	if xG == 1073741823 {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = xG
	if xG != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
eL:
	bTn = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bTo = m.G9
	bTp = m.G1
	ax5 = *(*int32)(unsafe.Add(a, uint32(bTp)+uint32(_consts[684])))
	if bTn != bTo {
		goto Az
	}
	bTq = m.Env.PyDict_SetItem(m, ak, ax5, f3)
	a = m.M
	ax6 = bTq
AA:
	if 0 <= ax6 {
		goto AB
	}
	Hq = 0
	nz = Hq
	nA = 2520
	nB = 1
	nC = Hq
	nD = Hq
	nE = f3
	goto aw
Az:
	bTr = m.Env.PyObject_SetItem(m, ak, ax5, f3)
	a = m.M
	ax6 = bTr
	goto AA
AB:
	ax7 = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < ax7 {
		goto pk
	}
	ax8 = ax7 + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = ax8
	if ax8 != 0 {
		goto pk
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
pk:
	d6 = m.Env.PyDict_New(m)
	a = m.M
	if d6 == 0 {
		gq = 2524
		gr = 1
		goto ag
	}
	ax9 = m.G1
	bTs = *(*int32)(unsafe.Add(a, uint32(ax9)+uint32(_consts[328])))
	bTt = *(*int32)(unsafe.Add(a, uint32(ax9)+uint32(_consts[182])))
	bTu = m.Env.PyDict_SetItem(m, d6, bTs, bTt)
	a = m.M
	if bTu < 0 {
		goto bQ
	}
	aya = m.G1
	bTv = *(*int32)(unsafe.Add(a, uint32(aya)+uint32(_consts[442])))
	bTw = *(*int32)(unsafe.Add(a, uint32(aya)+uint32(_consts[321])))
	bTx = m.Env.PyDict_SetItem(m, d6, bTv, bTw)
	a = m.M
	if bTx < 0 {
		goto bQ
	}
	ayb = m.G1
	bTy = *(*int32)(unsafe.Add(a, uint32(ayb)+uint32(_consts[192])))
	bTz = *(*int32)(unsafe.Add(a, uint32(ayb)+uint32(_consts[685])))
	bTA = m.Env.PyDict_SetItem(m, d6, bTy, bTz)
	a = m.M
	if bTA < 0 {
		goto bQ
	}
	xH = m.G1
	Hr = 0
	bTB = *(*int32)(unsafe.Add(a, uint32(xH)+uint32(_consts[686])))
	bTC = *(*int32)(unsafe.Add(a, uint32(xH)+uint32(_consts[189])))
	bTD = *(*int32)(unsafe.Add(a, uint32(xH)+uint32(_consts[1])))
	bTE = *(*int32)(unsafe.Add(a, uint32(xH)+uint32(_consts[687])))
	f4 = Fn6209(m, xH+798848, Hr, bTB, Hr, bTC, bTD, bTE)
	a = m.M
	if f4 == Hr {
		goto bQ
	}
	bTF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, f4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f4)+76)) = d6
	xI = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < xI {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = xI + 1
	if xI == 1073741823 {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = xI
	if xI != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
eM:
	bTG = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bTH = m.G9
	bTI = m.G1
	ayc = *(*int32)(unsafe.Add(a, uint32(bTI)+uint32(_consts[570])))
	if bTG != bTH {
		goto AC
	}
	bTJ = m.Env.PyDict_SetItem(m, ak, ayc, f4)
	a = m.M
	ayd = bTJ
AD:
	if 0 <= ayd {
		goto AE
	}
	xJ = 0
	eg = xJ
	eh = 2524
	ei = 1
	ej = f4
	ek = xJ
	el = xJ
	em = xJ
	en = xJ
	goto Y
AC:
	bTK = m.Env.PyObject_SetItem(m, ak, ayc, f4)
	a = m.M
	ayd = bTK
	goto AD
AE:
	aye = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < aye {
		goto pl
	}
	ayf = aye + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = ayf
	if ayf != 0 {
		goto pl
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
pl:
	c7 = m.Env.PyDict_New(m)
	a = m.M
	if c7 == 0 {
		gq = 2547
		gr = 1
		goto ag
	}
	ayg = m.G1
	bTL = *(*int32)(unsafe.Add(a, uint32(ayg)+uint32(_consts[328])))
	bTM = *(*int32)(unsafe.Add(a, uint32(ayg)+uint32(_consts[182])))
	bTN = m.Env.PyDict_SetItem(m, c7, bTL, bTM)
	a = m.M
	if bTN < 0 {
		goto bc
	}
	ayh = m.G1
	bTO = *(*int32)(unsafe.Add(a, uint32(ayh)+uint32(_consts[435])))
	bTP = *(*int32)(unsafe.Add(a, uint32(ayh)+uint32(_consts[181])))
	bTQ = m.Env.PyDict_SetItem(m, c7, bTO, bTP)
	a = m.M
	if bTQ < 0 {
		goto bc
	}
	ayi = m.G1
	bTR = *(*int32)(unsafe.Add(a, uint32(ayi)+uint32(_consts[436])))
	bTS = *(*int32)(unsafe.Add(a, uint32(ayi)+uint32(_consts[437])))
	bTT = m.Env.PyDict_SetItem(m, c7, bTR, bTS)
	a = m.M
	if bTT < 0 {
		goto bc
	}
	ayj = m.G1
	bTU = *(*int32)(unsafe.Add(a, uint32(ayj)+uint32(_consts[192])))
	bTV = *(*int32)(unsafe.Add(a, uint32(ayj)+uint32(_consts[193])))
	bTW = m.Env.PyDict_SetItem(m, c7, bTU, bTV)
	a = m.M
	if bTW < 0 {
		goto bc
	}
	xK = m.G1
	bTX = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[688])))
	ayk = 0
	bTY = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[189])))
	bTZ = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[1])))
	bT0 = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[689])))
	f5 = Fn6209(m, xK+798864, 8, bTX, ayk, bTY, bTZ, bT0)
	a = m.M
	if f5 == ayk {
		goto bc
	}
	bT1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, f5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f5)+76)) = c7
	xL = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < xL {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = xL + 1
	if xL == 1073741823 {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = xL
	if xL != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
eN:
	bT2 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bT3 = m.G9
	bT4 = m.G1
	ayl = *(*int32)(unsafe.Add(a, uint32(bT4)+uint32(_consts[440])))
	if bT2 != bT3 {
		goto AF
	}
	bT5 = m.Env.PyDict_SetItem(m, ak, ayl, f5)
	a = m.M
	aym = bT5
AG:
	if 0 <= aym {
		goto AH
	}
	Hs = 0
	nz = Hs
	nA = 2547
	nB = 1
	nC = Hs
	nD = Hs
	nE = f5
	goto aw
AF:
	bT6 = m.Env.PyObject_SetItem(m, ak, ayl, f5)
	a = m.M
	aym = bT6
	goto AG
AH:
	ayn = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < ayn {
		goto pm
	}
	ayo = ayn + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = ayo
	if ayo != 0 {
		goto pm
	}
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
pm:
	d7 = m.Env.PyDict_New(m)
	a = m.M
	if d7 == 0 {
		gq = 2589
		gr = 1
		goto ag
	}
	ayp = m.G1
	bT7 = *(*int32)(unsafe.Add(a, uint32(ayp)+uint32(_consts[318])))
	bT8 = *(*int32)(unsafe.Add(a, uint32(ayp)+uint32(_consts[321])))
	bT9 = m.Env.PyDict_SetItem(m, d7, bT7, bT8)
	a = m.M
	if bT9 < 0 {
		goto bR
	}
	ayq = m.G1
	bUa = *(*int32)(unsafe.Add(a, uint32(ayq)+uint32(_consts[492])))
	bUb = *(*int32)(unsafe.Add(a, uint32(ayq)+uint32(_consts[257])))
	bUc = m.Env.PyDict_SetItem(m, d7, bUa, bUb)
	a = m.M
	if bUc < 0 {
		goto bR
	}
	ayr = m.G1
	bUd = *(*int32)(unsafe.Add(a, uint32(ayr)+uint32(_consts[192])))
	bUe = *(*int32)(unsafe.Add(a, uint32(ayr)+uint32(_consts[154])))
	bUf = m.Env.PyDict_SetItem(m, d7, bUd, bUe)
	a = m.M
	if bUf < 0 {
		goto bR
	}
	xM = m.G1
	Ht = 0
	bUg = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[690])))
	bUh = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[189])))
	bUi = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[1])))
	bUj = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[691])))
	f6 = Fn6209(m, xM+798880, Ht, bUg, Ht, bUh, bUi, bUj)
	a = m.M
	if f6 == Ht {
		goto bR
	}
	bUk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, f6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f6)+76)) = d7
	xN = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < xN {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = xN + 1
	if xN == 1073741823 {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = xN
	if xN != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
eO:
	bUl = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bUm = m.G9
	bUn = m.G1
	ays = *(*int32)(unsafe.Add(a, uint32(bUn)+uint32(_consts[495])))
	if bUl != bUm {
		goto AI
	}
	bUo = m.Env.PyDict_SetItem(m, ak, ays, f6)
	a = m.M
	ayt = bUo
AJ:
	if 0 <= ayt {
		goto AK
	}
	xO = 0
	eg = xO
	eh = 2589
	ei = 1
	ej = f6
	ek = xO
	el = xO
	em = xO
	en = xO
	goto Y
AI:
	bUp = m.Env.PyObject_SetItem(m, ak, ays, f6)
	a = m.M
	ayt = bUp
	goto AJ
AK:
	ayu = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < ayu {
		goto pn
	}
	ayv = ayu + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = ayv
	if ayv != 0 {
		goto pn
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
pn:
	bUq = m.G1
	bUr = *(*int32)(unsafe.Add(a, uint32(bUq)+uint32(_consts[56])))
	iZ = Fn6204(m, bUr)
	a = m.M
	if iZ == 0 {
		goto hk
	}
	bR = m.Env.PyDict_New(m)
	a = m.M
	if bR == 0 {
		aNb = 2595
		aNc = iZ
		goto hi
	}
	ayw = m.G1
	bUs = *(*int32)(unsafe.Add(a, uint32(ayw)+uint32(_consts[328])))
	bUt = *(*int32)(unsafe.Add(a, uint32(ayw)+uint32(_consts[182])))
	bUu = m.Env.PyDict_SetItem(m, bR, bUs, bUt)
	a = m.M
	if bUu < 0 {
		goto ax
	}
	ayx = m.G1
	bUv = *(*int32)(unsafe.Add(a, uint32(ayx)+uint32(_consts[435])))
	bUw = *(*int32)(unsafe.Add(a, uint32(ayx)+uint32(_consts[181])))
	bUx = m.Env.PyDict_SetItem(m, bR, bUv, bUw)
	a = m.M
	if bUx < 0 {
		goto ax
	}
	ayy = m.G1
	bUy = *(*int32)(unsafe.Add(a, uint32(ayy)+uint32(_consts[436])))
	bUz = *(*int32)(unsafe.Add(a, uint32(ayy)+uint32(_consts[437])))
	bUA = m.Env.PyDict_SetItem(m, bR, bUy, bUz)
	a = m.M
	if bUA < 0 {
		goto ax
	}
	ayz = m.G1
	bUB = *(*int32)(unsafe.Add(a, uint32(ayz)+uint32(_consts[279])))
	bUC = *(*int32)(unsafe.Add(a, uint32(ayz)+uint32(_consts[96])))
	bUD = m.Env.PyDict_SetItem(m, bR, bUB, bUC)
	a = m.M
	if bUD < 0 {
		goto ax
	}
	ayA = m.G1
	bUE = *(*int32)(unsafe.Add(a, uint32(ayA)+uint32(_consts[299])))
	bUF = *(*int32)(unsafe.Add(a, uint32(ayA)+uint32(_consts[300])))
	bUG = m.Env.PyDict_SetItem(m, bR, bUE, bUF)
	a = m.M
	if bUG < 0 {
		goto ax
	}
	ayB = m.G1
	bUH = *(*int32)(unsafe.Add(a, uint32(ayB)+uint32(_consts[301])))
	bUI = *(*int32)(unsafe.Add(a, uint32(ayB)+uint32(_consts[275])))
	bUJ = m.Env.PyDict_SetItem(m, bR, bUH, bUI)
	a = m.M
	if bUJ < 0 {
		goto ax
	}
	ayC = m.G1
	bUK = *(*int32)(unsafe.Add(a, uint32(ayC)+uint32(_consts[192])))
	bUL = *(*int32)(unsafe.Add(a, uint32(ayC)+uint32(_consts[692])))
	bUM = m.Env.PyDict_SetItem(m, bR, bUK, bUL)
	a = m.M
	if bUM < 0 {
		goto ax
	}
	xP = m.G1
	bUN = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[693])))
	bUO = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[189])))
	bUP = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[1])))
	bUQ = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[694])))
	ng = Fn6209(m, xP+798896, 8, bUN, 0, bUO, bUP, bUQ)
	a = m.M
	if ng == 0 {
		xQ = 0
		Cb = 2595
		Cc = xQ
		Cd = xQ
		Ce = xQ
		Cf = iZ
		Cg = xQ
		Ch = xQ
		Ci = bR
		goto bO
	}
	bUR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ng)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ng)+76)) = bR
	xR = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < xR {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = xR + 1
	if xR == 1073741823 {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = xR
	if xR != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
eP:
	ayD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ayD
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ng
	nh = Fn6211(m, iZ, b+52, -2147483647, ayD)
	a = m.M
	ayE = *(*int32)(unsafe.Add(a, uint32(ng)))
	if 1073741823 < ayE {
		goto po
	}
	ayF = ayE + -1
	*(*int32)(unsafe.Add(a, uint32(ng))) = ayF
	if ayF != 0 {
		goto po
	}
	m.Env.X_Py_Dealloc(m, ng)
	a = m.M
po:
	ayG = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < ayG {
		goto pp
	}
	ayH = ayG + -1
	*(*int32)(unsafe.Add(a, uint32(iZ))) = ayH
	if ayH != 0 {
		goto pp
	}
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
pp:
	if nh == 0 {
		goto hk
	}
	bUS = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bUT = m.G9
	bUU = m.G1
	ayI = *(*int32)(unsafe.Add(a, uint32(bUU)+uint32(_consts[695])))
	if bUS != bUT {
		goto AL
	}
	bUV = m.Env.PyDict_SetItem(m, ak, ayI, nh)
	a = m.M
	ayJ = bUV
AM:
	if 0 <= ayJ {
		goto AN
	}
	xS = 0
	eg = xS
	eh = 2595
	ei = 1
	ej = nh
	ek = xS
	el = xS
	em = xS
	en = xS
	goto Y
AL:
	bUW = m.Env.PyObject_SetItem(m, ak, ayI, nh)
	a = m.M
	ayJ = bUW
	goto AM
AN:
	ayK = *(*int32)(unsafe.Add(a, uint32(nh)))
	if 1073741823 < ayK {
		goto pq
	}
	ayL = ayK + -1
	*(*int32)(unsafe.Add(a, uint32(nh))) = ayL
	if ayL != 0 {
		goto pq
	}
	m.Env.X_Py_Dealloc(m, nh)
	a = m.M
pq:
	bUX = m.G1
	bUY = *(*int32)(unsafe.Add(a, uint32(bUX)+uint32(_consts[674])))
	ni = Fn6210(m, f0, bUY, c3, ak)
	a = m.M
	if ni == 0 {
		gq = 2479
		gr = 1
		goto ag
	}
	bUZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ni)
	a = m.M
	ayM = m.G1
	bU0 = *(*int32)(unsafe.Add(a, uint32(ayM)+uint32(_consts[1])))
	bU1 = *(*int32)(unsafe.Add(a, uint32(ayM)+uint32(_consts[674])))
	bU2 = m.Env.PyDict_SetItem(m, bU0, bU1, ni)
	a = m.M
	if !(0 <= bU2) {
		xT = 0
		eg = xT
		eh = 2479
		ei = 1
		ej = ni
		ek = xT
		el = xT
		em = xT
		en = xT
		goto Y
	}
	ayN = *(*int32)(unsafe.Add(a, uint32(ni)))
	if 1073741823 < ayN {
		goto pr
	}
	ayO = ayN + -1
	*(*int32)(unsafe.Add(a, uint32(ni))) = ayO
	if ayO != 0 {
		goto pr
	}
	m.Env.X_Py_Dealloc(m, ni)
	a = m.M
pr:
	ayP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ayP {
		goto ps
	}
	ayQ = ayP + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ayQ
	if ayQ != 0 {
		goto ps
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ps:
	ayR = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < ayR {
		goto pt
	}
	ayS = ayR + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = ayS
	if ayS != 0 {
		goto pt
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
pt:
	ayT = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < ayT {
		goto pu
	}
	ayU = ayT + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = ayU
	if ayU != 0 {
		goto pu
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
pu:
	bU3 = m.G1
	bU4 = *(*int32)(unsafe.Add(a, uint32(bU3)+uint32(_consts[142])))
	i0 = Fn6204(m, bU4)
	a = m.M
	if i0 == 0 {
		nj = 0
		ce = nj
		cf = b
		cg = 2635
		ch = 1
		ci = nj
		cj = nj
		ck = nj
		cl = nj
		cm = nj
		cn = nj
		goto R
	}
	bU5 = m.G1
	ayV = *(*int32)(unsafe.Add(a, uint32(bU5)+uint32(_consts[696])))
	bU6 = *(*int32)(unsafe.Add(a, uint32(i0)+4))
	ayW = *(*int32)(unsafe.Add(a, uint32(bU6)+72))
	if ayW == 0 {
		goto AO
	}
	bU7 = m.T0[ayW].(func(*base.Module, int32, int32) int32)(m, i0, ayV)
	a = m.M
	nk = bU7
AP:
	if nk != 0 {
		goto AQ
	}
	i1 = 0
	e = i1
	d = b
	o = 2635
	p = 1
	f = i1
	g = i1
	h = i1
	i = i1
	j = i1
	k = i1
	l = i0
	n = i1
	goto a
AO:
	bU8 = m.Env.PyObject_GetAttr(m, i0, ayV)
	a = m.M
	nk = bU8
	goto AP
AQ:
	ayX = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < ayX {
		goto pv
	}
	ayY = ayX + -1
	*(*int32)(unsafe.Add(a, uint32(i0))) = ayY
	if ayY != 0 {
		goto pv
	}
	m.Env.X_Py_Dealloc(m, i0)
	a = m.M
pv:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nk
	bS = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bS == 0 {
		rT = 0
		ce = rT
		cf = b
		cg = 2635
		ch = 1
		ci = rT
		cj = rT
		ck = rT
		cl = rT
		cm = rT
		cn = nk
		goto R
	}
	ayZ = *(*int32)(unsafe.Add(a, uint32(nk)))
	if 1073741823 < ayZ {
		goto pw
	}
	ay0 = ayZ + -1
	*(*int32)(unsafe.Add(a, uint32(nk))) = ay0
	if ay0 != 0 {
		goto pw
	}
	m.Env.X_Py_Dealloc(m, nk)
	a = m.M
pw:
	ay1 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ay1 {
		goto AR
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = ay1 + 1
AR:
	cc = Fn6206(m, bS)
	a = m.M
	if cc == 0 {
		nl = 0
		e = nl
		d = b
		o = 2635
		p = 1
		f = nl
		g = nl
		h = nl
		i = nl
		j = nl
		k = nl
		l = bS
		n = bS
		goto a
	}
	ay2 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ay2 {
		goto px
	}
	ay3 = ay2 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = ay3
	if ay3 != 0 {
		goto px
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
px:
	c8 = Fn6207(m, cc)
	a = m.M
	if c8 == 0 {
		nm = 0
		aM2 = nm
		aM3 = 2635
		aM4 = 1
		aM5 = nm
		aM6 = nm
		aM7 = nm
		aM8 = nm
		aM9 = nm
		aNa = nm
		goto hl
	}
	Hu = m.G1
	ay4 = *(*int32)(unsafe.Add(a, uint32(Hu)+uint32(_consts[697])))
	bU9 = *(*int32)(unsafe.Add(a, uint32(Hu)+uint32(_consts[189])))
	bVa = *(*int32)(unsafe.Add(a, uint32(Hu)+uint32(_consts[698])))
	B = Fn6208(m, c8, cc, ay4, ay4, bU9, bVa)
	a = m.M
	if B == 0 {
		rU = 0
		aMU = rU
		aMV = 2635
		aMW = 1
		aMX = rU
		aMY = rU
		aMZ = rU
		aM0 = rU
		aM1 = rU
		goto hm
	}
	if cc == bS {
		goto AS
	}
	bVb = m.G1
	bVc = m.Env.PyDict_SetItemString(m, B, bVb+88111, bS)
	a = m.M
	if !(0 <= bVc) {
		xU = 0
		aMU = xU
		aMV = 2635
		aMW = 1
		aMX = B
		aMY = xU
		aMZ = xU
		aM0 = xU
		aM1 = xU
		goto hm
	}
AS:
	ay5 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ay5 {
		goto py
	}
	ay6 = ay5 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = ay6
	if ay6 != 0 {
		goto py
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
py:
	d8 = m.Env.PyList_New(m, int32(0))
	a = m.M
	if d8 == 0 {
		rV = 0
		e = rV
		d = b
		o = 2635
		p = 1
		f = B
		g = rV
		h = rV
		i = rV
		j = rV
		k = cc
		l = rV
		n = c8
		goto a
	}
	al = m.Env.X_PyDict_NewPresized(m, int32(21))
	a = m.M
	if al == 0 {
		ag = 2662
		ah = 1
		goto j
	}
	ay7 = m.G1
	bVd = *(*int32)(unsafe.Add(a, uint32(ay7)+uint32(_consts[442])))
	bVe = *(*int32)(unsafe.Add(a, uint32(ay7)+uint32(_consts[699])))
	bVf = m.Env.PyDict_SetItem(m, al, bVd, bVe)
	a = m.M
	if bVf < 0 {
		goto z
	}
	ay8 = m.G1
	bVg = *(*int32)(unsafe.Add(a, uint32(ay8)+uint32(_consts[398])))
	bVh = *(*int32)(unsafe.Add(a, uint32(ay8)+uint32(_consts[700])))
	bVi = m.Env.PyDict_SetItem(m, al, bVg, bVh)
	a = m.M
	if bVi < 0 {
		goto z
	}
	ay9 = m.G1
	bVj = *(*int32)(unsafe.Add(a, uint32(ay9)+uint32(_consts[319])))
	bVk = *(*int32)(unsafe.Add(a, uint32(ay9)+uint32(_consts[701])))
	bVl = m.Env.PyDict_SetItem(m, al, bVj, bVk)
	a = m.M
	if bVl < 0 {
		goto z
	}
	aza = m.G1
	bVm = *(*int32)(unsafe.Add(a, uint32(aza)+uint32(_consts[443])))
	bVn = *(*int32)(unsafe.Add(a, uint32(aza)+uint32(_consts[702])))
	bVo = m.Env.PyDict_SetItem(m, al, bVm, bVn)
	a = m.M
	if bVo < 0 {
		goto z
	}
	azb = m.G1
	bVp = *(*int32)(unsafe.Add(a, uint32(azb)+uint32(_consts[400])))
	bVq = *(*int32)(unsafe.Add(a, uint32(azb)+uint32(_consts[703])))
	bVr = m.Env.PyDict_SetItem(m, al, bVp, bVq)
	a = m.M
	if bVr < 0 {
		goto z
	}
	azc = m.G1
	bVs = *(*int32)(unsafe.Add(a, uint32(azc)+uint32(_consts[391])))
	bVt = *(*int32)(unsafe.Add(a, uint32(azc)+uint32(_consts[704])))
	bVu = m.Env.PyDict_SetItem(m, al, bVs, bVt)
	a = m.M
	if bVu < 0 {
		goto z
	}
	azd = m.G1
	bVv = *(*int32)(unsafe.Add(a, uint32(azd)+uint32(_consts[588])))
	bVw = *(*int32)(unsafe.Add(a, uint32(azd)+uint32(_consts[705])))
	bVx = m.Env.PyDict_SetItem(m, al, bVv, bVw)
	a = m.M
	if bVx < 0 {
		goto z
	}
	aze = m.G1
	bVy = *(*int32)(unsafe.Add(a, uint32(aze)+uint32(_consts[706])))
	bVz = *(*int32)(unsafe.Add(a, uint32(aze)+uint32(_consts[707])))
	bVA = m.Env.PyDict_SetItem(m, al, bVy, bVz)
	a = m.M
	if bVA < 0 {
		goto z
	}
	azf = m.G1
	bVB = *(*int32)(unsafe.Add(a, uint32(azf)+uint32(_consts[708])))
	bVC = *(*int32)(unsafe.Add(a, uint32(azf)+uint32(_consts[709])))
	bVD = m.Env.PyDict_SetItem(m, al, bVB, bVC)
	a = m.M
	if bVD < 0 {
		goto z
	}
	azg = m.G1
	bVE = *(*int32)(unsafe.Add(a, uint32(azg)+uint32(_consts[299])))
	bVF = *(*int32)(unsafe.Add(a, uint32(azg)+uint32(_consts[710])))
	bVG = m.Env.PyDict_SetItem(m, al, bVE, bVF)
	a = m.M
	if bVG < 0 {
		goto z
	}
	azh = m.G1
	bVH = *(*int32)(unsafe.Add(a, uint32(azh)+uint32(_consts[711])))
	bVI = *(*int32)(unsafe.Add(a, uint32(azh)+uint32(_consts[712])))
	bVJ = m.Env.PyDict_SetItem(m, al, bVH, bVI)
	a = m.M
	if bVJ < 0 {
		goto z
	}
	azi = m.G1
	bVK = *(*int32)(unsafe.Add(a, uint32(azi)+uint32(_consts[713])))
	bVL = *(*int32)(unsafe.Add(a, uint32(azi)+uint32(_consts[714])))
	bVM = m.Env.PyDict_SetItem(m, al, bVK, bVL)
	a = m.M
	if bVM < 0 {
		goto z
	}
	azj = m.G1
	bVN = *(*int32)(unsafe.Add(a, uint32(azj)+uint32(_consts[715])))
	bVO = *(*int32)(unsafe.Add(a, uint32(azj)+uint32(_consts[716])))
	bVP = m.Env.PyDict_SetItem(m, al, bVN, bVO)
	a = m.M
	if bVP < 0 {
		goto z
	}
	azk = m.G1
	bVQ = *(*int32)(unsafe.Add(a, uint32(azk)+uint32(_consts[717])))
	bVR = *(*int32)(unsafe.Add(a, uint32(azk)+uint32(_consts[718])))
	bVS = m.Env.PyDict_SetItem(m, al, bVQ, bVR)
	a = m.M
	if bVS < 0 {
		goto z
	}
	azl = m.G1
	bVT = *(*int32)(unsafe.Add(a, uint32(azl)+uint32(_consts[186])))
	bVU = *(*int32)(unsafe.Add(a, uint32(azl)+uint32(_consts[719])))
	bVV = m.Env.PyDict_SetItem(m, al, bVT, bVU)
	a = m.M
	if bVV < 0 {
		goto z
	}
	azm = m.G1
	bVW = *(*int32)(unsafe.Add(a, uint32(azm)+uint32(_consts[390])))
	bVX = *(*int32)(unsafe.Add(a, uint32(azm)+uint32(_consts[720])))
	bVY = m.Env.PyDict_SetItem(m, al, bVW, bVX)
	a = m.M
	if bVY < 0 {
		goto z
	}
	azn = m.G1
	bVZ = *(*int32)(unsafe.Add(a, uint32(azn)+uint32(_consts[395])))
	bV0 = *(*int32)(unsafe.Add(a, uint32(azn)+uint32(_consts[721])))
	bV1 = m.Env.PyDict_SetItem(m, al, bVZ, bV0)
	a = m.M
	if bV1 < 0 {
		goto z
	}
	azo = m.G1
	bV2 = *(*int32)(unsafe.Add(a, uint32(azo)+uint32(_consts[302])))
	bV3 = *(*int32)(unsafe.Add(a, uint32(azo)+uint32(_consts[722])))
	bV4 = m.Env.PyDict_SetItem(m, al, bV2, bV3)
	a = m.M
	if bV4 < 0 {
		goto z
	}
	azp = m.G1
	bV5 = *(*int32)(unsafe.Add(a, uint32(azp)+uint32(_consts[397])))
	bV6 = *(*int32)(unsafe.Add(a, uint32(azp)+uint32(_consts[723])))
	bV7 = m.Env.PyDict_SetItem(m, al, bV5, bV6)
	a = m.M
	if bV7 < 0 {
		goto z
	}
	azq = m.G1
	bV8 = *(*int32)(unsafe.Add(a, uint32(azq)+uint32(_consts[306])))
	bV9 = *(*int32)(unsafe.Add(a, uint32(azq)+uint32(_consts[724])))
	bWa = m.Env.PyDict_SetItem(m, al, bV8, bV9)
	a = m.M
	if bWa < 0 {
		goto z
	}
	azr = m.G1
	bWb = *(*int32)(unsafe.Add(a, uint32(azr)+uint32(_consts[192])))
	bWc = *(*int32)(unsafe.Add(a, uint32(azr)+uint32(_consts[193])))
	bWd = m.Env.PyDict_SetItem(m, al, bWb, bWc)
	a = m.M
	if bWd < 0 {
		goto z
	}
	xV = m.G1
	Hv = 0
	bWe = *(*int32)(unsafe.Add(a, uint32(xV)+uint32(_consts[725])))
	bWf = *(*int32)(unsafe.Add(a, uint32(xV)+uint32(_consts[189])))
	bWg = *(*int32)(unsafe.Add(a, uint32(xV)+uint32(_consts[1])))
	bWh = *(*int32)(unsafe.Add(a, uint32(xV)+uint32(_consts[726])))
	aZ = Fn6209(m, xV+798912, Hv, bWe, Hv, bWf, bWg, bWh)
	a = m.M
	if aZ == Hv {
		goto z
	}
	bWi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	bWj = m.Env.PyList_Append(m, d8, aZ)
	a = m.M
	bWk = m.G1
	bWl = *(*int32)(unsafe.Add(a, uint32(bWk)+uint32(_consts[424])))
	azs = m.Env.PyObject_CallObject(m, bWl, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+56)) = azs
	if azs == 0 {
		ny = 2662
		goto ay
	}
	bWm = m.G1
	bWn = *(*int32)(unsafe.Add(a, uint32(bWm)+uint32(_consts[93])))
	rW = Fn6204(m, bWn)
	a = m.M
	if rW == 0 {
		ny = 2702
		goto ay
	}
	bWo = m.G1
	bWp = *(*int32)(unsafe.Add(a, uint32(bWo)+uint32(_consts[163])))
	xW = Fn6204(m, bWp)
	a = m.M
	if xW == 0 {
		aML = 2702
		aMM = rW
		goto ho
	}
	azt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = azt
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = xW
	azu = Fn6211(m, rW, b+52, -2147483647, azt)
	a = m.M
	azv = *(*int32)(unsafe.Add(a, uint32(xW)))
	if 1073741823 < azv {
		goto pz
	}
	azw = azv + -1
	*(*int32)(unsafe.Add(a, uint32(xW))) = azw
	if azw != 0 {
		goto pz
	}
	m.Env.X_Py_Dealloc(m, xW)
	a = m.M
pz:
	azx = *(*int32)(unsafe.Add(a, uint32(rW)))
	if 1073741823 < azx {
		goto pA
	}
	azy = azx + -1
	*(*int32)(unsafe.Add(a, uint32(rW))) = azy
	if azy != 0 {
		goto pA
	}
	m.Env.X_Py_Dealloc(m, rW)
	a = m.M
pA:
	if azu == 0 {
		ny = 2702
		goto ay
	}
	bWq = *(*int32)(unsafe.Add(a, uint32(aZ)+56))
	*(*int32)(unsafe.Add(a, uint32(bWq)+8)) = azu
	bWr = m.G1
	bWs = *(*int32)(unsafe.Add(a, uint32(bWr)+uint32(_consts[426])))
	azz = Fn6204(m, bWs)
	a = m.M
	if azz == 0 {
		Ih = 2794
		Ii = 0
		Ij = al
		Ik = aZ
		goto c3
	}
	bWt = *(*int32)(unsafe.Add(a, uint32(aZ)+56))
	*(*int32)(unsafe.Add(a, uint32(bWt)+12)) = azz
	bWu = m.G1
	bWv = *(*int32)(unsafe.Add(a, uint32(bWu)+uint32(_consts[93])))
	rX = Fn6204(m, bWv)
	a = m.M
	if rX == 0 {
		ny = 2869
		goto ay
	}
	bWw = m.G1
	bWx = *(*int32)(unsafe.Add(a, uint32(bWw)+uint32(_consts[138])))
	xX = Fn6204(m, bWx)
	a = m.M
	if xX == 0 {
		am = 2869
		an = 0
		ao = al
		ap = aZ
		aq = rX
		goto m
	}
	azA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = azA
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = xX
	azB = Fn6211(m, rX, b+52, -2147483647, azA)
	a = m.M
	azC = *(*int32)(unsafe.Add(a, uint32(xX)))
	if 1073741823 < azC {
		goto pB
	}
	azD = azC + -1
	*(*int32)(unsafe.Add(a, uint32(xX))) = azD
	if azD != 0 {
		goto pB
	}
	m.Env.X_Py_Dealloc(m, xX)
	a = m.M
pB:
	azE = *(*int32)(unsafe.Add(a, uint32(rX)))
	if 1073741823 < azE {
		goto pC
	}
	azF = azE + -1
	*(*int32)(unsafe.Add(a, uint32(rX))) = azF
	if azF != 0 {
		goto pC
	}
	m.Env.X_Py_Dealloc(m, rX)
	a = m.M
pC:
	if azB == 0 {
		ny = 2869
		goto ay
	}
	bWy = *(*int32)(unsafe.Add(a, uint32(aZ)+56))
	*(*int32)(unsafe.Add(a, uint32(bWy)+16)) = azB
	bWz = m.G1
	bWA = *(*int32)(unsafe.Add(a, uint32(bWz)+uint32(_consts[93])))
	xY = Fn6204(m, bWA)
	a = m.M
	if xY == 0 {
		ny = 2892
		goto ay
	}
	bWB = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bWB
	azG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = azG
	azH = Fn6211(m, xY, b+52, -2147483647, azG)
	a = m.M
	azI = *(*int32)(unsafe.Add(a, uint32(xY)))
	if 1073741823 < azI {
		goto pD
	}
	azJ = azI + -1
	*(*int32)(unsafe.Add(a, uint32(xY))) = azJ
	if azJ != 0 {
		goto pD
	}
	m.Env.X_Py_Dealloc(m, xY)
	a = m.M
pD:
	if azH == 0 {
		ny = 2892
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+76)) = al
	bWC = *(*int32)(unsafe.Add(a, uint32(aZ)+56))
	*(*int32)(unsafe.Add(a, uint32(bWC)+20)) = azH
	bWD = m.G2
	*(*int32)(unsafe.Add(a, uint32(aZ)+72)) = bWD + 3348
	xZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < xZ {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = xZ + 1
	if xZ == 1073741823 {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = xZ
	if xZ != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
eQ:
	bWE = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bWF = m.G9
	bWG = m.G1
	azK = *(*int32)(unsafe.Add(a, uint32(bWG)+uint32(_consts[196])))
	if bWE != bWF {
		goto AT
	}
	bWH = m.Env.PyDict_SetItem(m, B, azK, aZ)
	a = m.M
	azL = bWH
AU:
	if 0 <= azL {
		goto AV
	}
	aMP = aZ
	aMQ = 2662
	aMR = 1
	aMS = 0
	goto hn
AT:
	bWI = m.Env.PyObject_SetItem(m, B, azK, aZ)
	a = m.M
	azL = bWI
	goto AU
AV:
	azM = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < azM {
		goto pE
	}
	azN = azM + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = azN
	if azN != 0 {
		goto pE
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
pE:
	i2 = m.Env.PyDict_New(m)
	a = m.M
	if i2 == 0 {
		ag = 2977
		ah = 1
		goto j
	}
	azO = m.G1
	bWJ = *(*int32)(unsafe.Add(a, uint32(azO)+uint32(_consts[192])))
	bWK = *(*int32)(unsafe.Add(a, uint32(azO)+uint32(_consts[727])))
	bWL = m.Env.PyDict_SetItem(m, i2, bWJ, bWK)
	a = m.M
	if bWL < 0 {
		goto hq
	}
	x0 = m.G1
	Hw = 0
	bWM = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[728])))
	bWN = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[189])))
	bWO = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[1])))
	bWP = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[729])))
	f7 = Fn6209(m, x0+798928, Hw, bWM, Hw, bWN, bWO, bWP)
	a = m.M
	if f7 == Hw {
		goto hq
	}
	bWQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, f7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f7)+76)) = i2
	x1 = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < x1 {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(i2))) = x1 + 1
	if x1 == 1073741823 {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(i2))) = x1
	if x1 != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
eR:
	bWR = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bWS = m.G9
	bWT = m.G1
	azP = *(*int32)(unsafe.Add(a, uint32(bWT)+uint32(_consts[730])))
	if bWR != bWS {
		goto AW
	}
	bWU = m.Env.PyDict_SetItem(m, B, azP, f7)
	a = m.M
	azQ = bWU
AX:
	if 0 <= azQ {
		goto AY
	}
	S = 2977
	T = f7
	goto e
AW:
	bWV = m.Env.PyObject_SetItem(m, B, azP, f7)
	a = m.M
	azQ = bWV
	goto AX
AY:
	azR = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < azR {
		goto pF
	}
	azS = azR + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = azS
	if azS != 0 {
		goto pF
	}
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
pF:
	bWW = m.G1
	bWX = *(*int32)(unsafe.Add(a, uint32(bWW)+uint32(_consts[56])))
	nn = Fn6204(m, bWX)
	a = m.M
	if nn == 0 {
		azT = 0
		aMH = azT
		aMI = 2990
		aMJ = 1
		aMK = azT
		goto hp
	}
	f8 = m.Env.PyDict_New(m)
	a = m.M
	if f8 == 0 {
		Hx = 0
		ns = Hx
		nt = 2990
		nu = 1
		nv = Hx
		nw = Hx
		nx = nn
		goto az
	}
	azU = m.G1
	bWY = *(*int32)(unsafe.Add(a, uint32(azU)+uint32(_consts[252])))
	bWZ = *(*int32)(unsafe.Add(a, uint32(azU)+uint32(_consts[257])))
	bW0 = m.Env.PyDict_SetItem(m, f8, bWY, bWZ)
	a = m.M
	if bW0 < 0 {
		goto c4
	}
	azV = m.G1
	bW1 = *(*int32)(unsafe.Add(a, uint32(azV)+uint32(_consts[192])))
	bW2 = *(*int32)(unsafe.Add(a, uint32(azV)+uint32(_consts[731])))
	bW3 = m.Env.PyDict_SetItem(m, f8, bW1, bW2)
	a = m.M
	if bW3 < 0 {
		goto c4
	}
	x2 = m.G1
	bW4 = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[732])))
	azW = 0
	bW5 = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[189])))
	bW6 = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[1])))
	bW7 = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[733])))
	no = Fn6209(m, x2+798944, 8, bW4, azW, bW5, bW6, bW7)
	a = m.M
	if no == azW {
		goto c4
	}
	bW8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, no)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(no)+76)) = f8
	x3 = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < x3 {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(f8))) = x3 + 1
	if x3 == 1073741823 {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(f8))) = x3
	if x3 != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
eS:
	azX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = azX
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = no
	np = Fn6211(m, nn, b+52, -2147483647, azX)
	a = m.M
	azY = *(*int32)(unsafe.Add(a, uint32(no)))
	if 1073741823 < azY {
		goto pG
	}
	azZ = azY + -1
	*(*int32)(unsafe.Add(a, uint32(no))) = azZ
	if azZ != 0 {
		goto pG
	}
	m.Env.X_Py_Dealloc(m, no)
	a = m.M
pG:
	az0 = *(*int32)(unsafe.Add(a, uint32(nn)))
	if 1073741823 < az0 {
		goto pH
	}
	az1 = az0 + -1
	*(*int32)(unsafe.Add(a, uint32(nn))) = az1
	if az1 != 0 {
		goto pH
	}
	m.Env.X_Py_Dealloc(m, nn)
	a = m.M
pH:
	if np == 0 {
		ag = 2990
		ah = 1
		goto j
	}
	bW9 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bXa = m.G9
	bXb = m.G1
	az2 = *(*int32)(unsafe.Add(a, uint32(bXb)+uint32(_consts[734])))
	if bW9 != bXa {
		goto AZ
	}
	bXc = m.Env.PyDict_SetItem(m, B, az2, np)
	a = m.M
	az3 = bXc
A0:
	if 0 <= az3 {
		goto A1
	}
	S = 2990
	T = np
	goto e
AZ:
	bXd = m.Env.PyObject_SetItem(m, B, az2, np)
	a = m.M
	az3 = bXd
	goto A0
A1:
	az4 = *(*int32)(unsafe.Add(a, uint32(np)))
	if 1073741823 < az4 {
		goto pI
	}
	az5 = az4 + -1
	*(*int32)(unsafe.Add(a, uint32(np))) = az5
	if az5 != 0 {
		goto pI
	}
	m.Env.X_Py_Dealloc(m, np)
	a = m.M
pI:
	f9 = m.Env.PyDict_New(m)
	a = m.M
	if f9 == 0 {
		ag = 3013
		ah = 1
		goto j
	}
	az6 = m.G1
	bXe = *(*int32)(unsafe.Add(a, uint32(az6)+uint32(_consts[192])))
	bXf = *(*int32)(unsafe.Add(a, uint32(az6)+uint32(_consts[193])))
	bXg = m.Env.PyDict_SetItem(m, f9, bXe, bXf)
	a = m.M
	if !(0 <= bXg) {
		S = 3013
		T = f9
		goto e
	}
	x4 = m.G1
	az7 = 0
	bXh = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[735])))
	bXi = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[189])))
	bXj = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[1])))
	bXk = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[736])))
	ga = Fn6209(m, x4+798960, az7, bXh, az7, bXi, bXj, bXk)
	a = m.M
	if ga == 0 {
		S = 3013
		T = f9
		goto e
	}
	bXl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ga)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ga)+76)) = f9
	x5 = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < x5 {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(f9))) = x5 + 1
	if x5 == 1073741823 {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(f9))) = x5
	if x5 != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
eT:
	bXm = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bXn = m.G9
	bXo = m.G1
	az8 = *(*int32)(unsafe.Add(a, uint32(bXo)+uint32(_consts[737])))
	if bXm != bXn {
		goto A2
	}
	bXp = m.Env.PyDict_SetItem(m, B, az8, ga)
	a = m.M
	az9 = bXp
A3:
	if 0 <= az9 {
		goto A4
	}
	B3 = 0
	jc = B3
	jd = 3013
	je = 1
	jf = B3
	jg = B3
	jh = B3
	ji = ga
	goto an
A2:
	bXq = m.Env.PyObject_SetItem(m, B, az8, ga)
	a = m.M
	az9 = bXq
	goto A3
A4:
	aAa = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < aAa {
		goto pJ
	}
	aAb = aAa + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = aAb
	if aAb != 0 {
		goto pJ
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
pJ:
	gb = m.Env.PyDict_New(m)
	a = m.M
	if gb == 0 {
		ag = 3016
		ah = 1
		goto j
	}
	aAc = m.G1
	bXr = *(*int32)(unsafe.Add(a, uint32(aAc)+uint32(_consts[738])))
	bXs = *(*int32)(unsafe.Add(a, uint32(aAc)+uint32(_consts[739])))
	bXt = m.Env.PyDict_SetItem(m, gb, bXr, bXs)
	a = m.M
	if bXt < 0 {
		goto c5
	}
	aAd = m.G1
	bXu = *(*int32)(unsafe.Add(a, uint32(aAd)+uint32(_consts[192])))
	bXv = *(*int32)(unsafe.Add(a, uint32(aAd)+uint32(_consts[606])))
	bXw = m.Env.PyDict_SetItem(m, gb, bXu, bXv)
	a = m.M
	if bXw < 0 {
		goto c5
	}
	x6 = m.G1
	Hy = 0
	bXx = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[740])))
	bXy = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[189])))
	bXz = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[1])))
	bXA = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[741])))
	d9 = Fn6209(m, x6+798976, Hy, bXx, Hy, bXy, bXz, bXA)
	a = m.M
	if d9 == Hy {
		goto c5
	}
	bXB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d9)
	a = m.M
	bXC = m.G1
	Hz = *(*int32)(unsafe.Add(a, uint32(bXC)+uint32(_consts[742])))
	*(*int32)(unsafe.Add(a, uint32(d9)+64)) = Hz
	aAe = *(*int32)(unsafe.Add(a, uint32(Hz)))
	if 1073741823 < aAe {
		goto A5
	}
	*(*int32)(unsafe.Add(a, uint32(Hz))) = aAe + 1
A5:
	*(*int32)(unsafe.Add(a, uint32(d9)+76)) = gb
	x7 = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < x7 {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(gb))) = x7 + 1
	if x7 == 1073741823 {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(gb))) = x7
	if x7 != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
eU:
	bXD = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bXE = m.G9
	bXF = m.G1
	aAf = *(*int32)(unsafe.Add(a, uint32(bXF)+uint32(_consts[743])))
	if bXD != bXE {
		goto A6
	}
	bXG = m.Env.PyDict_SetItem(m, B, aAf, d9)
	a = m.M
	aAg = bXG
A7:
	if 0 <= aAg {
		goto A8
	}
	S = 3016
	T = d9
	goto e
A6:
	bXH = m.Env.PyObject_SetItem(m, B, aAf, d9)
	a = m.M
	aAg = bXH
	goto A7
A8:
	aAh = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < aAh {
		goto pK
	}
	aAi = aAh + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = aAi
	if aAi != 0 {
		goto pK
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
pK:
	c9 = m.Env.PyDict_New(m)
	a = m.M
	if c9 == 0 {
		ag = 3045
		ah = 1
		goto j
	}
	aAj = m.G1
	bXI = *(*int32)(unsafe.Add(a, uint32(aAj)+uint32(_consts[241])))
	bXJ = *(*int32)(unsafe.Add(a, uint32(aAj)+uint32(_consts[242])))
	bXK = m.Env.PyDict_SetItem(m, c9, bXI, bXJ)
	a = m.M
	if bXK < 0 {
		goto c6
	}
	aAk = m.G1
	bXL = *(*int32)(unsafe.Add(a, uint32(aAk)+uint32(_consts[738])))
	bXM = *(*int32)(unsafe.Add(a, uint32(aAk)+uint32(_consts[739])))
	bXN = m.Env.PyDict_SetItem(m, c9, bXL, bXM)
	a = m.M
	if bXN < 0 {
		goto c6
	}
	aAl = m.G1
	bXO = *(*int32)(unsafe.Add(a, uint32(aAl)+uint32(_consts[192])))
	bXP = *(*int32)(unsafe.Add(a, uint32(aAl)+uint32(_consts[275])))
	bXQ = m.Env.PyDict_SetItem(m, c9, bXO, bXP)
	a = m.M
	if bXQ < 0 {
		goto c6
	}
	x8 = m.G1
	aAm = 0
	bXR = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[744])))
	bXS = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[189])))
	bXT = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[1])))
	bXU = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[745])))
	ea = Fn6209(m, x8+798992, aAm, bXR, aAm, bXS, bXT, bXU)
	a = m.M
	if ea == 0 {
		S = 3045
		T = c9
		goto e
	}
	bXV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ea)
	a = m.M
	bXW = m.G1
	HA = *(*int32)(unsafe.Add(a, uint32(bXW)+uint32(_consts[742])))
	*(*int32)(unsafe.Add(a, uint32(ea)+64)) = HA
	aAn = *(*int32)(unsafe.Add(a, uint32(HA)))
	if 1073741823 < aAn {
		goto A9
	}
	*(*int32)(unsafe.Add(a, uint32(HA))) = aAn + 1
A9:
	*(*int32)(unsafe.Add(a, uint32(ea)+76)) = c9
	x9 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < x9 {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = x9 + 1
	if x9 == 1073741823 {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = x9
	if x9 != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
eV:
	bXX = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bXY = m.G9
	bXZ = m.G1
	aAo = *(*int32)(unsafe.Add(a, uint32(bXZ)+uint32(_consts[746])))
	if bXX != bXY {
		goto Ba
	}
	bX0 = m.Env.PyDict_SetItem(m, B, aAo, ea)
	a = m.M
	aAp = bX0
Bb:
	if 0 <= aAp {
		goto Bc
	}
	B4 = 0
	jc = B4
	jd = 3045
	je = 1
	jf = B4
	jg = B4
	jh = B4
	ji = ea
	goto an
Ba:
	bX1 = m.Env.PyObject_SetItem(m, B, aAo, ea)
	a = m.M
	aAp = bX1
	goto Bb
Bc:
	aAq = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < aAq {
		goto pL
	}
	aAr = aAq + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = aAr
	if aAr != 0 {
		goto pL
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
pL:
	cd = m.Env.PyDict_New(m)
	a = m.M
	if cd == 0 {
		ag = 3063
		ah = 1
		goto j
	}
	aAs = m.G1
	bX2 = *(*int32)(unsafe.Add(a, uint32(aAs)+uint32(_consts[320])))
	bX3 = *(*int32)(unsafe.Add(a, uint32(aAs)+uint32(_consts[321])))
	bX4 = m.Env.PyDict_SetItem(m, cd, bX2, bX3)
	a = m.M
	if bX4 < 0 {
		goto aA
	}
	aAt = m.G1
	bX5 = *(*int32)(unsafe.Add(a, uint32(aAt)+uint32(_consts[322])))
	bX6 = *(*int32)(unsafe.Add(a, uint32(aAt)+uint32(_consts[202])))
	bX7 = m.Env.PyDict_SetItem(m, cd, bX5, bX6)
	a = m.M
	if bX7 < 0 {
		goto aA
	}
	aAu = m.G1
	bX8 = *(*int32)(unsafe.Add(a, uint32(aAu)+uint32(_consts[405])))
	bX9 = *(*int32)(unsafe.Add(a, uint32(aAu)+uint32(_consts[747])))
	bYa = m.Env.PyDict_SetItem(m, cd, bX8, bX9)
	a = m.M
	if bYa < 0 {
		goto aA
	}
	aAv = m.G1
	bYb = *(*int32)(unsafe.Add(a, uint32(aAv)+uint32(_consts[318])))
	bYc = *(*int32)(unsafe.Add(a, uint32(aAv)+uint32(_consts[324])))
	bYd = m.Env.PyDict_SetItem(m, cd, bYb, bYc)
	a = m.M
	if bYd < 0 {
		goto aA
	}
	aAw = m.G1
	bYe = *(*int32)(unsafe.Add(a, uint32(aAw)+uint32(_consts[390])))
	bYf = *(*int32)(unsafe.Add(a, uint32(aAw)+uint32(_consts[275])))
	bYg = m.Env.PyDict_SetItem(m, cd, bYe, bYf)
	a = m.M
	if bYg < 0 {
		goto aA
	}
	aAx = m.G1
	bYh = *(*int32)(unsafe.Add(a, uint32(aAx)+uint32(_consts[192])))
	bYi = *(*int32)(unsafe.Add(a, uint32(aAx)+uint32(_consts[193])))
	bYj = m.Env.PyDict_SetItem(m, cd, bYh, bYi)
	a = m.M
	if bYj < 0 {
		goto aA
	}
	ya = m.G1
	HB = 0
	bYk = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[748])))
	bYl = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[189])))
	bYm = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[1])))
	bYn = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[749])))
	da = Fn6209(m, ya+799008, HB, bYk, HB, bYl, bYm, bYn)
	a = m.M
	if da == HB {
		goto aA
	}
	bYo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, da)
	a = m.M
	bYp = m.Env.PyList_Append(m, d8, da)
	a = m.M
	bYq = m.G1
	HC = *(*int32)(unsafe.Add(a, uint32(bYq)+uint32(_consts[750])))
	*(*int32)(unsafe.Add(a, uint32(da)+64)) = HC
	aAy = *(*int32)(unsafe.Add(a, uint32(HC)))
	if 1073741823 < aAy {
		goto Bd
	}
	*(*int32)(unsafe.Add(a, uint32(HC))) = aAy + 1
Bd:
	*(*int32)(unsafe.Add(a, uint32(da)+76)) = cd
	yb = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < yb {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = yb + 1
	if yb == 1073741823 {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = yb
	if yb != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
eW:
	bYr = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bYs = m.G9
	bYt = m.G1
	aAz = *(*int32)(unsafe.Add(a, uint32(bYt)+uint32(_consts[751])))
	if bYr != bYs {
		goto Be
	}
	bYu = m.Env.PyDict_SetItem(m, B, aAz, da)
	a = m.M
	aAA = bYu
Bf:
	if 0 <= aAA {
		goto Bg
	}
	S = 3063
	T = da
	goto e
Be:
	bYv = m.Env.PyObject_SetItem(m, B, aAz, da)
	a = m.M
	aAA = bYv
	goto Bf
Bg:
	aAB = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < aAB {
		goto pM
	}
	aAC = aAB + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = aAC
	if aAC != 0 {
		goto pM
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
pM:
	cv = m.Env.PyDict_New(m)
	a = m.M
	if cv == 0 {
		ag = 3080
		ah = 1
		goto j
	}
	aAD = m.G1
	bYw = *(*int32)(unsafe.Add(a, uint32(aAD)+uint32(_consts[320])))
	bYx = *(*int32)(unsafe.Add(a, uint32(aAD)+uint32(_consts[321])))
	bYy = m.Env.PyDict_SetItem(m, cv, bYw, bYx)
	a = m.M
	if bYy < 0 {
		goto bS
	}
	aAE = m.G1
	bYz = *(*int32)(unsafe.Add(a, uint32(aAE)+uint32(_consts[322])))
	bYA = *(*int32)(unsafe.Add(a, uint32(aAE)+uint32(_consts[205])))
	bYB = m.Env.PyDict_SetItem(m, cv, bYz, bYA)
	a = m.M
	if bYB < 0 {
		goto bS
	}
	aAF = m.G1
	bYC = *(*int32)(unsafe.Add(a, uint32(aAF)+uint32(_consts[318])))
	bYD = *(*int32)(unsafe.Add(a, uint32(aAF)+uint32(_consts[324])))
	bYE = m.Env.PyDict_SetItem(m, cv, bYC, bYD)
	a = m.M
	if bYE < 0 {
		goto bS
	}
	aAG = m.G1
	bYF = *(*int32)(unsafe.Add(a, uint32(aAG)+uint32(_consts[192])))
	bYG = *(*int32)(unsafe.Add(a, uint32(aAG)+uint32(_consts[193])))
	bYH = m.Env.PyDict_SetItem(m, cv, bYF, bYG)
	a = m.M
	if bYH < 0 {
		goto bS
	}
	yc = m.G1
	aAH = 0
	bYI = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[752])))
	bYJ = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[189])))
	bYK = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[1])))
	bYL = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[753])))
	db = Fn6209(m, yc+799024, aAH, bYI, aAH, bYJ, bYK, bYL)
	a = m.M
	if db == 0 {
		S = 3080
		T = cv
		goto e
	}
	bYM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, db)
	a = m.M
	bYN = m.Env.PyList_Append(m, d8, db)
	a = m.M
	bYO = m.G1
	HD = *(*int32)(unsafe.Add(a, uint32(bYO)+uint32(_consts[742])))
	*(*int32)(unsafe.Add(a, uint32(db)+64)) = HD
	aAI = *(*int32)(unsafe.Add(a, uint32(HD)))
	if 1073741823 < aAI {
		goto Bh
	}
	*(*int32)(unsafe.Add(a, uint32(HD))) = aAI + 1
Bh:
	*(*int32)(unsafe.Add(a, uint32(db)+76)) = cv
	yd = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < yd {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = yd + 1
	if yd == 1073741823 {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = yd
	if yd != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
eX:
	bYP = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bYQ = m.G9
	bYR = m.G1
	aAJ = *(*int32)(unsafe.Add(a, uint32(bYR)+uint32(_consts[754])))
	if bYP != bYQ {
		goto Bi
	}
	bYS = m.Env.PyDict_SetItem(m, B, aAJ, db)
	a = m.M
	aAK = bYS
Bj:
	if 0 <= aAK {
		goto Bk
	}
	B5 = 0
	jc = B5
	jd = 3080
	je = 1
	jf = B5
	jg = B5
	jh = B5
	ji = db
	goto an
Bi:
	bYT = m.Env.PyObject_SetItem(m, B, aAJ, db)
	a = m.M
	aAK = bYT
	goto Bj
Bk:
	aAL = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < aAL {
		goto pN
	}
	aAM = aAL + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = aAM
	if aAM != 0 {
		goto pN
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
pN:
	cw = m.Env.PyDict_New(m)
	a = m.M
	if cw == 0 {
		ag = 3089
		ah = 1
		goto j
	}
	aAN = m.G1
	bYU = *(*int32)(unsafe.Add(a, uint32(aAN)+uint32(_consts[618])))
	bYV = *(*int32)(unsafe.Add(a, uint32(aAN)+uint32(_consts[658])))
	bYW = m.Env.PyDict_SetItem(m, cw, bYU, bYV)
	a = m.M
	if bYW < 0 {
		goto c7
	}
	aAO = m.G1
	bYX = *(*int32)(unsafe.Add(a, uint32(aAO)+uint32(_consts[613])))
	bYY = *(*int32)(unsafe.Add(a, uint32(aAO)+uint32(_consts[658])))
	bYZ = m.Env.PyDict_SetItem(m, cw, bYX, bYY)
	a = m.M
	if bYZ < 0 {
		goto c7
	}
	b4 = m.Env.PyDict_New(m)
	a = m.M
	if b4 == 0 {
		goto c7
	}
	aAP = m.G1
	bY0 = *(*int32)(unsafe.Add(a, uint32(aAP)+uint32(_consts[320])))
	bY1 = *(*int32)(unsafe.Add(a, uint32(aAP)+uint32(_consts[755])))
	bY2 = m.Env.PyDict_SetItem(m, b4, bY0, bY1)
	a = m.M
	if bY2 < 0 {
		goto bd
	}
	aAQ = m.G1
	bY3 = *(*int32)(unsafe.Add(a, uint32(aAQ)+uint32(_consts[612])))
	bY4 = *(*int32)(unsafe.Add(a, uint32(aAQ)+uint32(_consts[756])))
	bY5 = m.Env.PyDict_SetItem(m, b4, bY3, bY4)
	a = m.M
	if bY5 < 0 {
		goto bd
	}
	aAR = m.G1
	bY6 = *(*int32)(unsafe.Add(a, uint32(aAR)+uint32(_consts[618])))
	bY7 = *(*int32)(unsafe.Add(a, uint32(aAR)+uint32(_consts[757])))
	bY8 = m.Env.PyDict_SetItem(m, b4, bY6, bY7)
	a = m.M
	if bY8 < 0 {
		goto bd
	}
	aAS = m.G1
	bY9 = *(*int32)(unsafe.Add(a, uint32(aAS)+uint32(_consts[613])))
	bZa = *(*int32)(unsafe.Add(a, uint32(aAS)+uint32(_consts[758])))
	bZb = m.Env.PyDict_SetItem(m, b4, bY9, bZa)
	a = m.M
	if bZb < 0 {
		goto bd
	}
	aAT = m.G1
	bZc = *(*int32)(unsafe.Add(a, uint32(aAT)+uint32(_consts[192])))
	bZd = *(*int32)(unsafe.Add(a, uint32(aAT)+uint32(_consts[193])))
	bZe = m.Env.PyDict_SetItem(m, b4, bZc, bZd)
	a = m.M
	if bZe < 0 {
		goto bd
	}
	ye = m.G1
	aAU = 0
	bZf = *(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[759])))
	bZg = *(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[189])))
	bZh = *(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[1])))
	bZi = *(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[760])))
	eb = Fn6209(m, ye+799040, aAU, bZf, aAU, bZg, bZh, bZi)
	a = m.M
	if eb == 0 {
		HE = 0
		Il = 3089
		Im = HE
		In = cw
		Io = b4
		Ip = HE
		Iq = HE
		goto c2
	}
	bZj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eb)+68)) = cw
	aAV = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aAV {
		goto Bl
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = aAV + 1
Bl:
	*(*int32)(unsafe.Add(a, uint32(eb)+76)) = b4
	aAW = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < aAW {
		goto Bm
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = aAW + 1
Bm:
	aAX = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aAX {
		goto pO
	}
	aAY = aAX + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = aAY
	if aAY != 0 {
		goto pO
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
pO:
	aAZ = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < aAZ {
		goto pP
	}
	aA0 = aAZ + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = aA0
	if aA0 != 0 {
		goto pP
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
pP:
	bZk = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bZl = m.G9
	bZm = m.G1
	aA1 = *(*int32)(unsafe.Add(a, uint32(bZm)+uint32(_consts[761])))
	if bZk != bZl {
		goto Bn
	}
	bZn = m.Env.PyDict_SetItem(m, B, aA1, eb)
	a = m.M
	aA2 = bZn
Bo:
	if 0 <= aA2 {
		goto Bp
	}
	aA3 = 0
	aM = aA3
	aN = 3089
	aO = 1
	aP = eb
	aQ = aA3
	goto B
Bn:
	bZo = m.Env.PyObject_SetItem(m, B, aA1, eb)
	a = m.M
	aA2 = bZo
	goto Bo
Bp:
	aA4 = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < aA4 {
		goto pQ
	}
	aA5 = aA4 + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = aA5
	if aA5 != 0 {
		goto pQ
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
pQ:
	dc = m.Env.PyDict_New(m)
	a = m.M
	if dc == 0 {
		ag = 3178
		ah = 1
		goto j
	}
	aA6 = m.G1
	bZp = *(*int32)(unsafe.Add(a, uint32(aA6)+uint32(_consts[328])))
	bZq = *(*int32)(unsafe.Add(a, uint32(aA6)+uint32(_consts[182])))
	bZr = m.Env.PyDict_SetItem(m, dc, bZp, bZq)
	a = m.M
	if bZr < 0 {
		goto be
	}
	aA7 = m.G1
	bZs = *(*int32)(unsafe.Add(a, uint32(aA7)+uint32(_consts[435])))
	bZt = *(*int32)(unsafe.Add(a, uint32(aA7)+uint32(_consts[181])))
	bZu = m.Env.PyDict_SetItem(m, dc, bZs, bZt)
	a = m.M
	if bZu < 0 {
		goto be
	}
	aA8 = m.G1
	bZv = *(*int32)(unsafe.Add(a, uint32(aA8)+uint32(_consts[436])))
	bZw = *(*int32)(unsafe.Add(a, uint32(aA8)+uint32(_consts[437])))
	bZx = m.Env.PyDict_SetItem(m, dc, bZv, bZw)
	a = m.M
	if bZx < 0 {
		goto be
	}
	aA9 = m.G1
	bZy = *(*int32)(unsafe.Add(a, uint32(aA9)+uint32(_consts[192])))
	bZz = *(*int32)(unsafe.Add(a, uint32(aA9)+uint32(_consts[193])))
	bZA = m.Env.PyDict_SetItem(m, dc, bZy, bZz)
	a = m.M
	if bZA < 0 {
		goto be
	}
	yf = m.G1
	bZB = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[762])))
	aBa = 0
	bZC = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[189])))
	bZD = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[1])))
	bZE = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[763])))
	gc = Fn6209(m, yf+799056, 8, bZB, aBa, bZC, bZD, bZE)
	a = m.M
	if gc == aBa {
		goto be
	}
	bZF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gc)+76)) = dc
	yg = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < yg {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = yg + 1
	if yg == 1073741823 {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = yg
	if yg != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
eY:
	bZG = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bZH = m.G9
	bZI = m.G1
	aBb = *(*int32)(unsafe.Add(a, uint32(bZI)+uint32(_consts[252])))
	if bZG != bZH {
		goto Bq
	}
	bZJ = m.Env.PyDict_SetItem(m, B, aBb, gc)
	a = m.M
	aBc = bZJ
Br:
	if 0 <= aBc {
		goto Bs
	}
	S = 3178
	T = gc
	goto e
Bq:
	bZK = m.Env.PyObject_SetItem(m, B, aBb, gc)
	a = m.M
	aBc = bZK
	goto Br
Bs:
	aBd = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < aBd {
		goto pR
	}
	aBe = aBd + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = aBe
	if aBe != 0 {
		goto pR
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
pR:
	cx = m.Env.PyDict_New(m)
	a = m.M
	if cx == 0 {
		ag = 3295
		ah = 1
		goto j
	}
	aBf = m.G1
	bZL = *(*int32)(unsafe.Add(a, uint32(aBf)+uint32(_consts[328])))
	bZM = *(*int32)(unsafe.Add(a, uint32(aBf)+uint32(_consts[182])))
	bZN = m.Env.PyDict_SetItem(m, cx, bZL, bZM)
	a = m.M
	if bZN < 0 {
		goto bT
	}
	aBg = m.G1
	bZO = *(*int32)(unsafe.Add(a, uint32(aBg)+uint32(_consts[435])))
	bZP = *(*int32)(unsafe.Add(a, uint32(aBg)+uint32(_consts[181])))
	bZQ = m.Env.PyDict_SetItem(m, cx, bZO, bZP)
	a = m.M
	if bZQ < 0 {
		goto bT
	}
	aBh = m.G1
	bZR = *(*int32)(unsafe.Add(a, uint32(aBh)+uint32(_consts[436])))
	bZS = *(*int32)(unsafe.Add(a, uint32(aBh)+uint32(_consts[437])))
	bZT = m.Env.PyDict_SetItem(m, cx, bZR, bZS)
	a = m.M
	if bZT < 0 {
		goto bT
	}
	aBi = m.G1
	bZU = *(*int32)(unsafe.Add(a, uint32(aBi)+uint32(_consts[192])))
	bZV = *(*int32)(unsafe.Add(a, uint32(aBi)+uint32(_consts[193])))
	bZW = m.Env.PyDict_SetItem(m, cx, bZU, bZV)
	a = m.M
	if bZW < 0 {
		goto bT
	}
	yh = m.G1
	bZX = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[764])))
	bZY = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[189])))
	bZZ = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[1])))
	bZ0 = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[765])))
	gd = Fn6209(m, yh+799072, 8, bZX, 0, bZY, bZZ, bZ0)
	a = m.M
	if gd == 0 {
		S = 3295
		T = cx
		goto e
	}
	bZ1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gd)+76)) = cx
	yi = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < yi {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = yi + 1
	if yi == 1073741823 {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = yi
	if yi != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
eZ:
	bZ2 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bZ3 = m.G9
	bZ4 = m.G1
	aBj = *(*int32)(unsafe.Add(a, uint32(bZ4)+uint32(_consts[440])))
	if bZ2 != bZ3 {
		goto Bt
	}
	bZ5 = m.Env.PyDict_SetItem(m, B, aBj, gd)
	a = m.M
	aBk = bZ5
Bu:
	if 0 <= aBk {
		goto Bv
	}
	aBl = 0
	aM = aBl
	aN = 3295
	aO = 1
	aP = gd
	aQ = aBl
	goto B
Bt:
	bZ6 = m.Env.PyObject_SetItem(m, B, aBj, gd)
	a = m.M
	aBk = bZ6
	goto Bu
Bv:
	aBm = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < aBm {
		goto pS
	}
	aBn = aBm + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = aBn
	if aBn != 0 {
		goto pS
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
pS:
	ge = m.Env.PyDict_New(m)
	a = m.M
	if ge == 0 {
		ag = 3305
		ah = 1
		goto j
	}
	aBo = m.G1
	bZ7 = *(*int32)(unsafe.Add(a, uint32(aBo)+uint32(_consts[328])))
	bZ8 = *(*int32)(unsafe.Add(a, uint32(aBo)+uint32(_consts[182])))
	bZ9 = m.Env.PyDict_SetItem(m, ge, bZ7, bZ8)
	a = m.M
	if bZ9 < 0 {
		goto c8
	}
	aBp = m.G1
	b0a = *(*int32)(unsafe.Add(a, uint32(aBp)+uint32(_consts[192])))
	b0b = *(*int32)(unsafe.Add(a, uint32(aBp)+uint32(_consts[329])))
	b0c = m.Env.PyDict_SetItem(m, ge, b0a, b0b)
	a = m.M
	if b0c < 0 {
		goto c8
	}
	yj = m.G1
	HF = 0
	b0d = *(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[766])))
	b0e = *(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[189])))
	b0f = *(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[1])))
	b0g = *(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[767])))
	gf = Fn6209(m, yj+799088, HF, b0d, HF, b0e, b0f, b0g)
	a = m.M
	if gf == HF {
		goto c8
	}
	b0h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gf)+76)) = ge
	yk = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < yk {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(ge))) = yk + 1
	if yk == 1073741823 {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(ge))) = yk
	if yk != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
e0:
	b0i = *(*int32)(unsafe.Add(a, uint32(B)+4))
	b0j = m.G9
	b0k = m.G1
	aBq = *(*int32)(unsafe.Add(a, uint32(b0k)+uint32(_consts[332])))
	if b0i != b0j {
		goto Bw
	}
	b0l = m.Env.PyDict_SetItem(m, B, aBq, gf)
	a = m.M
	aBr = b0l
Bx:
	if 0 <= aBr {
		goto By
	}
	S = 3305
	T = gf
	goto e
Bw:
	b0m = m.Env.PyObject_SetItem(m, B, aBq, gf)
	a = m.M
	aBr = b0m
	goto Bx
By:
	aBs = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < aBs {
		goto pT
	}
	aBt = aBs + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = aBt
	if aBt != 0 {
		goto pT
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
pT:
	gg = m.Env.PyDict_New(m)
	a = m.M
	if gg == 0 {
		ag = 3315
		ah = 1
		goto j
	}
	aBu = m.G1
	b0n = *(*int32)(unsafe.Add(a, uint32(aBu)+uint32(_consts[192])))
	b0o = *(*int32)(unsafe.Add(a, uint32(aBu)+uint32(_consts[768])))
	b0p = m.Env.PyDict_SetItem(m, gg, b0n, b0o)
	a = m.M
	if !(0 <= b0p) {
		S = 3315
		T = gg
		goto e
	}
	yl = m.G1
	aBv = 0
	b0q = *(*int32)(unsafe.Add(a, uint32(yl)+uint32(_consts[769])))
	b0r = *(*int32)(unsafe.Add(a, uint32(yl)+uint32(_consts[189])))
	b0s = *(*int32)(unsafe.Add(a, uint32(yl)+uint32(_consts[1])))
	b0t = *(*int32)(unsafe.Add(a, uint32(yl)+uint32(_consts[770])))
	gh = Fn6209(m, yl+799104, aBv, b0q, aBv, b0r, b0s, b0t)
	a = m.M
	if gh == 0 {
		S = 3315
		T = gg
		goto e
	}
	b0u = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gh)+76)) = gg
	ym = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < ym {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(gg))) = ym + 1
	if ym == 1073741823 {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(gg))) = ym
	if ym != 0 {
		goto e1
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
e1:
	b0v = *(*int32)(unsafe.Add(a, uint32(B)+4))
	b0w = m.G9
	b0x = m.G1
	aBw = *(*int32)(unsafe.Add(a, uint32(b0x)+uint32(_consts[771])))
	if b0v != b0w {
		goto Bz
	}
	b0y = m.Env.PyDict_SetItem(m, B, aBw, gh)
	a = m.M
	aBx = b0y
BA:
	if 0 <= aBx {
		goto BB
	}
	aBy = 0
	aM = aBy
	aN = 3315
	aO = 1
	aP = gh
	aQ = aBy
	goto B
Bz:
	b0z = m.Env.PyObject_SetItem(m, B, aBw, gh)
	a = m.M
	aBx = b0z
	goto BA
BB:
	aBz = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < aBz {
		goto pU
	}
	aBA = aBz + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = aBA
	if aBA != 0 {
		goto pU
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
pU:
	gi = m.Env.PyDict_New(m)
	a = m.M
	if gi == 0 {
		ag = 3323
		ah = 1
		goto j
	}
	aBB = m.G1
	b0A = *(*int32)(unsafe.Add(a, uint32(aBB)+uint32(_consts[328])))
	b0B = *(*int32)(unsafe.Add(a, uint32(aBB)+uint32(_consts[182])))
	b0C = m.Env.PyDict_SetItem(m, gi, b0A, b0B)
	a = m.M
	if b0C < 0 {
		goto c9
	}
	aBC = m.G1
	b0D = *(*int32)(unsafe.Add(a, uint32(aBC)+uint32(_consts[192])))
	b0E = *(*int32)(unsafe.Add(a, uint32(aBC)+uint32(_consts[772])))
	b0F = m.Env.PyDict_SetItem(m, gi, b0D, b0E)
	a = m.M
	if b0F < 0 {
		goto c9
	}
	yn = m.G1
	HG = 0
	b0G = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[773])))
	b0H = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[189])))
	b0I = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[1])))
	b0J = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[774])))
	gj = Fn6209(m, yn+799120, HG, b0G, HG, b0H, b0I, b0J)
	a = m.M
	if gj == HG {
		goto c9
	}
	b0K = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gj)+76)) = gi
	yo = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < yo {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(gi))) = yo + 1
	if yo == 1073741823 {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(gi))) = yo
	if yo != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
e2:
	b0L = *(*int32)(unsafe.Add(a, uint32(B)+4))
	b0M = m.G9
	b0N = m.G1
	aBD = *(*int32)(unsafe.Add(a, uint32(b0N)+uint32(_consts[775])))
	if b0L != b0M {
		goto BC
	}
	b0O = m.Env.PyDict_SetItem(m, B, aBD, gj)
	a = m.M
	aBE = b0O
BD:
	if 0 <= aBE {
		goto BE
	}
	S = 3323
	T = gj
	goto e
BC:
	b0P = m.Env.PyObject_SetItem(m, B, aBD, gj)
	a = m.M
	aBE = b0P
	goto BD
BE:
	aBF = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < aBF {
		goto pV
	}
	aBG = aBF + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = aBG
	if aBG != 0 {
		goto pV
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
pV:
	dd = m.Env.PyDict_New(m)
	a = m.M
	if dd == 0 {
		ag = 3373
		ah = 1
		goto j
	}
	aBH = m.G1
	b0Q = *(*int32)(unsafe.Add(a, uint32(aBH)+uint32(_consts[369])))
	b0R = *(*int32)(unsafe.Add(a, uint32(aBH)+uint32(_consts[182])))
	b0S = m.Env.PyDict_SetItem(m, dd, b0Q, b0R)
	a = m.M
	if b0S < 0 {
		goto da
	}
	aBI = m.G1
	b0T = *(*int32)(unsafe.Add(a, uint32(aBI)+uint32(_consts[776])))
	b0U = *(*int32)(unsafe.Add(a, uint32(aBI)+uint32(_consts[182])))
	b0V = m.Env.PyDict_SetItem(m, dd, b0T, b0U)
	a = m.M
	if b0V < 0 {
		goto da
	}
	aBJ = m.G1
	b0W = *(*int32)(unsafe.Add(a, uint32(aBJ)+uint32(_consts[192])))
	b0X = *(*int32)(unsafe.Add(a, uint32(aBJ)+uint32(_consts[275])))
	b0Y = m.Env.PyDict_SetItem(m, dd, b0W, b0X)
	a = m.M
	if b0Y < 0 {
		goto da
	}
	yp = m.G1
	aBK = 0
	b0Z = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[777])))
	b00 = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[189])))
	b01 = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[1])))
	b02 = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[778])))
	gk = Fn6209(m, yp+799136, aBK, b0Z, aBK, b00, b01, b02)
	a = m.M
	if gk == 0 {
		S = 3373
		T = dd
		goto e
	}
	b03 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gk)+76)) = dd
	yq = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < yq {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = yq + 1
	if yq == 1073741823 {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = yq
	if yq != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
e3:
	b04 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	b05 = m.G9
	b06 = m.G1
	aBL = *(*int32)(unsafe.Add(a, uint32(b06)+uint32(_consts[779])))
	if b04 != b05 {
		goto BF
	}
	b07 = m.Env.PyDict_SetItem(m, B, aBL, gk)
	a = m.M
	aBM = b07
BG:
	if 0 <= aBM {
		goto BH
	}
	aBN = 0
	aM = aBN
	aN = 3373
	aO = 1
	aP = gk
	aQ = aBN
	goto B
BF:
	b08 = m.Env.PyObject_SetItem(m, B, aBL, gk)
	a = m.M
	aBM = b08
	goto BG
BH:
	aBO = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < aBO {
		goto pW
	}
	aBP = aBO + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = aBP
	if aBP != 0 {
		goto pW
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
pW:
	cy = m.Env.PyDict_New(m)
	a = m.M
	if cy == 0 {
		ag = 3382
		ah = 1
		goto j
	}
	aBQ = m.G1
	b09 = *(*int32)(unsafe.Add(a, uint32(aBQ)+uint32(_consts[320])))
	b1a = *(*int32)(unsafe.Add(a, uint32(aBQ)+uint32(_consts[321])))
	b1b = m.Env.PyDict_SetItem(m, cy, b09, b1a)
	a = m.M
	if b1b < 0 {
		goto aH
	}
	aBR = m.G1
	b1c = *(*int32)(unsafe.Add(a, uint32(aBR)+uint32(_consts[405])))
	b1d = *(*int32)(unsafe.Add(a, uint32(aBR)+uint32(_consts[747])))
	b1e = m.Env.PyDict_SetItem(m, cy, b1c, b1d)
	a = m.M
	if b1e < 0 {
		goto aH
	}
	aBS = m.G1
	b1f = *(*int32)(unsafe.Add(a, uint32(aBS)+uint32(_consts[318])))
	b1g = *(*int32)(unsafe.Add(a, uint32(aBS)+uint32(_consts[324])))
	b1h = m.Env.PyDict_SetItem(m, cy, b1f, b1g)
	a = m.M
	if b1h < 0 {
		goto aH
	}
	aBT = m.G1
	b1i = *(*int32)(unsafe.Add(a, uint32(aBT)+uint32(_consts[390])))
	b1j = *(*int32)(unsafe.Add(a, uint32(aBT)+uint32(_consts[275])))
	b1k = m.Env.PyDict_SetItem(m, cy, b1i, b1j)
	a = m.M
	if b1k < 0 {
		goto aH
	}
	aBU = m.G1
	b1l = *(*int32)(unsafe.Add(a, uint32(aBU)+uint32(_consts[192])))
	b1m = *(*int32)(unsafe.Add(a, uint32(aBU)+uint32(_consts[780])))
	b1n = m.Env.PyDict_SetItem(m, cy, b1l, b1m)
	a = m.M
	if b1n < 0 {
		goto aH
	}
	yr = m.G1
	HH = 0
	b1o = *(*int32)(unsafe.Add(a, uint32(yr)+uint32(_consts[781])))
	b1p = *(*int32)(unsafe.Add(a, uint32(yr)+uint32(_consts[189])))
	b1q = *(*int32)(unsafe.Add(a, uint32(yr)+uint32(_consts[1])))
	b1r = *(*int32)(unsafe.Add(a, uint32(yr)+uint32(_consts[782])))
	ec = Fn6209(m, yr+799152, HH, b1o, HH, b1p, b1q, b1r)
	a = m.M
	if ec == HH {
		goto aH
	}
	b1s = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ec)
	a = m.M
	b1t = m.G1
	HI = *(*int32)(unsafe.Add(a, uint32(b1t)+uint32(_consts[750])))
	*(*int32)(unsafe.Add(a, uint32(ec)+64)) = HI
	aBV = *(*int32)(unsafe.Add(a, uint32(HI)))
	if 1073741823 < aBV {
		goto BI
	}
	*(*int32)(unsafe.Add(a, uint32(HI))) = aBV + 1
BI:
	*(*int32)(unsafe.Add(a, uint32(ec)+76)) = cy
	ys = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < ys {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = ys + 1
	if ys == 1073741823 {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = ys
	if ys != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
e4:
	b1u = *(*int32)(unsafe.Add(a, uint32(B)+4))
	b1v = m.G9
	b1w = m.G1
	aBW = *(*int32)(unsafe.Add(a, uint32(b1w)+uint32(_consts[416])))
	if b1u != b1v {
		goto BJ
	}
	b1x = m.Env.PyDict_SetItem(m, B, aBW, ec)
	a = m.M
	aBX = b1x
BK:
	if 0 <= aBX {
		goto BL
	}
	S = 3382
	T = ec
	goto e
BJ:
	b1y = m.Env.PyObject_SetItem(m, B, aBW, ec)
	a = m.M
	aBX = b1y
	goto BK
BL:
	aBY = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < aBY {
		goto pX
	}
	aBZ = aBY + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = aBZ
	if aBZ != 0 {
		goto pX
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
pX:
	R = m.Env.X_PyDict_NewPresized(m, int32(30))
	a = m.M
	if R == 0 {
		ag = 3401
		ah = 1
		goto j
	}
	aB0 = m.G1
	b1z = *(*int32)(unsafe.Add(a, uint32(aB0)+uint32(_consts[320])))
	b1A = *(*int32)(unsafe.Add(a, uint32(aB0)+uint32(_consts[321])))
	b1B = m.Env.PyDict_SetItem(m, R, b1z, b1A)
	a = m.M
	if b1B < 0 {
		goto l
	}
	aB1 = m.G1
	b1C = *(*int32)(unsafe.Add(a, uint32(aB1)+uint32(_consts[322])))
	b1D = *(*int32)(unsafe.Add(a, uint32(aB1)+uint32(_consts[323])))
	b1E = m.Env.PyDict_SetItem(m, R, b1C, b1D)
	a = m.M
	if b1E < 0 {
		goto l
	}
	aB2 = m.G1
	b1F = *(*int32)(unsafe.Add(a, uint32(aB2)+uint32(_consts[386])))
	b1G = *(*int32)(unsafe.Add(a, uint32(aB2)+uint32(_consts[257])))
	b1H = m.Env.PyDict_SetItem(m, R, b1F, b1G)
	a = m.M
	if b1H < 0 {
		goto l
	}
	aB3 = m.G1
	b1I = *(*int32)(unsafe.Add(a, uint32(aB3)+uint32(_consts[284])))
	b1J = *(*int32)(unsafe.Add(a, uint32(aB3)+uint32(_consts[285])))
	b1K = m.Env.PyDict_SetItem(m, R, b1I, b1J)
	a = m.M
	if b1K < 0 {
		goto l
	}
	aB4 = m.G1
	b1L = *(*int32)(unsafe.Add(a, uint32(aB4)+uint32(_consts[398])))
	b1M = *(*int32)(unsafe.Add(a, uint32(aB4)+uint32(_consts[419])))
	b1N = m.Env.PyDict_SetItem(m, R, b1L, b1M)
	a = m.M
	if b1N < 0 {
		goto l
	}
	aB5 = m.G1
	b1O = *(*int32)(unsafe.Add(a, uint32(aB5)+uint32(_consts[319])))
	b1P = *(*int32)(unsafe.Add(a, uint32(aB5)+uint32(_consts[325])))
	b1Q = m.Env.PyDict_SetItem(m, R, b1O, b1P)
	a = m.M
	if b1Q < 0 {
		goto l
	}
	aB6 = m.G1
	b1R = *(*int32)(unsafe.Add(a, uint32(aB6)+uint32(_consts[387])))
	b1S = *(*int32)(unsafe.Add(a, uint32(aB6)+uint32(_consts[324])))
	b1T = m.Env.PyDict_SetItem(m, R, b1R, b1S)
	a = m.M
	if b1T < 0 {
		goto l
	}
	aB7 = m.G1
	b1U = *(*int32)(unsafe.Add(a, uint32(aB7)+uint32(_consts[409])))
	b1V = *(*int32)(unsafe.Add(a, uint32(aB7)+uint32(_consts[324])))
	b1W = m.Env.PyDict_SetItem(m, R, b1U, b1V)
	a = m.M
	if b1W < 0 {
		goto l
	}
	aB8 = m.G1
	b1X = *(*int32)(unsafe.Add(a, uint32(aB8)+uint32(_consts[388])))
	b1Y = *(*int32)(unsafe.Add(a, uint32(aB8)+uint32(_consts[321])))
	b1Z = m.Env.PyDict_SetItem(m, R, b1X, b1Y)
	a = m.M
	if b1Z < 0 {
		goto l
	}
	aB9 = m.G1
	b10 = *(*int32)(unsafe.Add(a, uint32(aB9)+uint32(_consts[400])))
	b11 = *(*int32)(unsafe.Add(a, uint32(aB9)+uint32(_consts[420])))
	b12 = m.Env.PyDict_SetItem(m, R, b10, b11)
	a = m.M
	if b12 < 0 {
		goto l
	}
	aCa = m.G1
	b13 = *(*int32)(unsafe.Add(a, uint32(aCa)+uint32(_consts[186])))
	b14 = *(*int32)(unsafe.Add(a, uint32(aCa)+uint32(_consts[224])))
	b15 = m.Env.PyDict_SetItem(m, R, b13, b14)
	a = m.M
	if b15 < 0 {
		goto l
	}
	aCb = m.G1
	b16 = *(*int32)(unsafe.Add(a, uint32(aCb)+uint32(_consts[405])))
	b17 = *(*int32)(unsafe.Add(a, uint32(aCb)+uint32(_consts[421])))
	b18 = m.Env.PyDict_SetItem(m, R, b16, b17)
	a = m.M
	if b18 < 0 {
		goto l
	}
	aCc = m.G1
	b19 = *(*int32)(unsafe.Add(a, uint32(aCc)+uint32(_consts[389])))
	b2a = *(*int32)(unsafe.Add(a, uint32(aCc)+uint32(_consts[324])))
	b2b = m.Env.PyDict_SetItem(m, R, b19, b2a)
	a = m.M
	if b2b < 0 {
		goto l
	}
	aCd = m.G1
	b2c = *(*int32)(unsafe.Add(a, uint32(aCd)+uint32(_consts[293])))
	b2d = *(*int32)(unsafe.Add(a, uint32(aCd)+uint32(_consts[274])))
	b2e = m.Env.PyDict_SetItem(m, R, b2c, b2d)
	a = m.M
	if b2e < 0 {
		goto l
	}
	aCe = m.G1
	b2f = *(*int32)(unsafe.Add(a, uint32(aCe)+uint32(_consts[294])))
	b2g = *(*int32)(unsafe.Add(a, uint32(aCe)+uint32(_consts[274])))
	b2h = m.Env.PyDict_SetItem(m, R, b2f, b2g)
	a = m.M
	if b2h < 0 {
		goto l
	}
	aCf = m.G1
	b2i = *(*int32)(unsafe.Add(a, uint32(aCf)+uint32(_consts[295])))
	b2j = *(*int32)(unsafe.Add(a, uint32(aCf)+uint32(_consts[275])))
	b2k = m.Env.PyDict_SetItem(m, R, b2i, b2j)
	a = m.M
	if b2k < 0 {
		goto l
	}
	aCg = m.G1
	b2l = *(*int32)(unsafe.Add(a, uint32(aCg)+uint32(_consts[296])))
	b2m = *(*int32)(unsafe.Add(a, uint32(aCg)+uint32(_consts[275])))
	b2n = m.Env.PyDict_SetItem(m, R, b2l, b2m)
	a = m.M
	if b2n < 0 {
		goto l
	}
	aCh = m.G1
	b2o = *(*int32)(unsafe.Add(a, uint32(aCh)+uint32(_consts[297])))
	b2p = *(*int32)(unsafe.Add(a, uint32(aCh)+uint32(_consts[275])))
	b2q = m.Env.PyDict_SetItem(m, R, b2o, b2p)
	a = m.M
	if b2q < 0 {
		goto l
	}
	aCi = m.G1
	b2r = *(*int32)(unsafe.Add(a, uint32(aCi)+uint32(_consts[298])))
	b2s = *(*int32)(unsafe.Add(a, uint32(aCi)+uint32(_consts[275])))
	b2t = m.Env.PyDict_SetItem(m, R, b2r, b2s)
	a = m.M
	if b2t < 0 {
		goto l
	}
	aCj = m.G1
	b2u = *(*int32)(unsafe.Add(a, uint32(aCj)+uint32(_consts[390])))
	b2v = *(*int32)(unsafe.Add(a, uint32(aCj)+uint32(_consts[275])))
	b2w = m.Env.PyDict_SetItem(m, R, b2u, b2v)
	a = m.M
	if b2w < 0 {
		goto l
	}
	aCk = m.G1
	b2x = *(*int32)(unsafe.Add(a, uint32(aCk)+uint32(_consts[290])))
	b2y = *(*int32)(unsafe.Add(a, uint32(aCk)+uint32(_consts[291])))
	b2z = m.Env.PyDict_SetItem(m, R, b2x, b2y)
	a = m.M
	if b2z < 0 {
		goto l
	}
	aCl = m.G1
	b2A = *(*int32)(unsafe.Add(a, uint32(aCl)+uint32(_consts[318])))
	b2B = *(*int32)(unsafe.Add(a, uint32(aCl)+uint32(_consts[324])))
	b2C = m.Env.PyDict_SetItem(m, R, b2A, b2B)
	a = m.M
	if b2C < 0 {
		goto l
	}
	aCm = m.G1
	b2D = *(*int32)(unsafe.Add(a, uint32(aCm)+uint32(_consts[783])))
	b2E = *(*int32)(unsafe.Add(a, uint32(aCm)+uint32(_consts[784])))
	b2F = m.Env.PyDict_SetItem(m, R, b2D, b2E)
	a = m.M
	if b2F < 0 {
		goto l
	}
	aCn = m.G1
	b2G = *(*int32)(unsafe.Add(a, uint32(aCn)+uint32(_consts[391])))
	b2H = *(*int32)(unsafe.Add(a, uint32(aCn)+uint32(_consts[392])))
	b2I = m.Env.PyDict_SetItem(m, R, b2G, b2H)
	a = m.M
	if b2I < 0 {
		goto l
	}
	aCo = m.G1
	b2J = *(*int32)(unsafe.Add(a, uint32(aCo)+uint32(_consts[393])))
	b2K = *(*int32)(unsafe.Add(a, uint32(aCo)+uint32(_consts[394])))
	b2L = m.Env.PyDict_SetItem(m, R, b2J, b2K)
	a = m.M
	if b2L < 0 {
		goto l
	}
	aCp = m.G1
	b2M = *(*int32)(unsafe.Add(a, uint32(aCp)+uint32(_consts[395])))
	b2N = *(*int32)(unsafe.Add(a, uint32(aCp)+uint32(_consts[445])))
	b2O = m.Env.PyDict_SetItem(m, R, b2M, b2N)
	a = m.M
	if b2O < 0 {
		goto l
	}
	aCq = m.G1
	b2P = *(*int32)(unsafe.Add(a, uint32(aCq)+uint32(_consts[302])))
	b2Q = *(*int32)(unsafe.Add(a, uint32(aCq)+uint32(_consts[303])))
	b2R = m.Env.PyDict_SetItem(m, R, b2P, b2Q)
	a = m.M
	if b2R < 0 {
		goto l
	}
	aCr = m.G1
	b2S = *(*int32)(unsafe.Add(a, uint32(aCr)+uint32(_consts[397])))
	b2T = *(*int32)(unsafe.Add(a, uint32(aCr)+uint32(_consts[723])))
	b2U = m.Env.PyDict_SetItem(m, R, b2S, b2T)
	a = m.M
	if b2U < 0 {
		goto l
	}
	aCs = m.G1
	b2V = *(*int32)(unsafe.Add(a, uint32(aCs)+uint32(_consts[306])))
	b2W = *(*int32)(unsafe.Add(a, uint32(aCs)+uint32(_consts[724])))
	b2X = m.Env.PyDict_SetItem(m, R, b2V, b2W)
	a = m.M
	if b2X < 0 {
		goto l
	}
	aCt = m.G1
	b2Y = *(*int32)(unsafe.Add(a, uint32(aCt)+uint32(_consts[192])))
	b2Z = *(*int32)(unsafe.Add(a, uint32(aCt)+uint32(_consts[193])))
	b20 = m.Env.PyDict_SetItem(m, R, b2Y, b2Z)
	a = m.M
	if b20 < 0 {
		goto l
	}
	yt = m.G1
	aCu = 0
	b21 = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[785])))
	b22 = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[189])))
	b23 = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[1])))
	b24 = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[786])))
	ba = Fn6209(m, yt+799168, aCu, b21, aCu, b22, b23, b24)
	a = m.M
	if ba == 0 {
		S = 3401
		T = R
		goto e
	}
	b25 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ba)
	a = m.M
	b26 = m.G1
	b27 = *(*int32)(unsafe.Add(a, uint32(b26)+uint32(_consts[424])))
	aCv = m.Env.PyObject_CallObject(m, b27, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+56)) = aCv
	if aCv == 0 {
		zA = 3401
		goto bf
	}
	b28 = m.G1
	b29 = *(*int32)(unsafe.Add(a, uint32(b28)+uint32(_consts[93])))
	yu = Fn6204(m, b29)
	a = m.M
	if yu == 0 {
		B9 = 3406
		goto bU
	}
	b3a = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b3a
	aCw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aCw
	aCx = Fn6211(m, yu, b+52, -2147483647, aCw)
	a = m.M
	aCy = *(*int32)(unsafe.Add(a, uint32(yu)))
	if 1073741823 < aCy {
		goto pY
	}
	aCz = aCy + -1
	*(*int32)(unsafe.Add(a, uint32(yu))) = aCz
	if aCz != 0 {
		goto pY
	}
	m.Env.X_Py_Dealloc(m, yu)
	a = m.M
pY:
	if aCx == 0 {
		zA = 3406
		goto bf
	}
	b3b = *(*int32)(unsafe.Add(a, uint32(ba)+56))
	*(*int32)(unsafe.Add(a, uint32(b3b)+8)) = aCx
	b3c = m.G1
	b3d = *(*int32)(unsafe.Add(a, uint32(b3c)+uint32(_consts[93])))
	rY = Fn6204(m, b3d)
	a = m.M
	if rY == 0 {
		B9 = 3424
		goto bU
	}
	b3e = m.G1
	b3f = *(*int32)(unsafe.Add(a, uint32(b3e)+uint32(_consts[163])))
	yv = Fn6204(m, b3f)
	a = m.M
	if yv == 0 {
		am = 3424
		an = 0
		ao = R
		ap = rY
		aq = ba
		goto m
	}
	aCA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aCA
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = yv
	aCB = Fn6211(m, rY, b+52, -2147483647, aCA)
	a = m.M
	aCC = *(*int32)(unsafe.Add(a, uint32(yv)))
	if 1073741823 < aCC {
		goto pZ
	}
	aCD = aCC + -1
	*(*int32)(unsafe.Add(a, uint32(yv))) = aCD
	if aCD != 0 {
		goto pZ
	}
	m.Env.X_Py_Dealloc(m, yv)
	a = m.M
pZ:
	aCE = *(*int32)(unsafe.Add(a, uint32(rY)))
	if 1073741823 < aCE {
		goto p0
	}
	aCF = aCE + -1
	*(*int32)(unsafe.Add(a, uint32(rY))) = aCF
	if aCF != 0 {
		goto p0
	}
	m.Env.X_Py_Dealloc(m, rY)
	a = m.M
p0:
	if aCB == 0 {
		zA = 3424
		goto bf
	}
	b3g = *(*int32)(unsafe.Add(a, uint32(ba)+56))
	*(*int32)(unsafe.Add(a, uint32(b3g)+12)) = aCB
	b3h = m.G1
	b3i = *(*int32)(unsafe.Add(a, uint32(b3h)+uint32(_consts[93])))
	rZ = Fn6204(m, b3i)
	a = m.M
	if rZ == 0 {
		B9 = 3430
		goto bU
	}
	b3j = m.G1
	b3k = *(*int32)(unsafe.Add(a, uint32(b3j)+uint32(_consts[138])))
	yw = Fn6204(m, b3k)
	a = m.M
	if yw == 0 {
		aMA = 3430
		aMB = rZ
		goto hr
	}
	aCG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aCG
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = yw
	aCH = Fn6211(m, rZ, b+52, -2147483647, aCG)
	a = m.M
	aCI = *(*int32)(unsafe.Add(a, uint32(yw)))
	if 1073741823 < aCI {
		goto p1
	}
	aCJ = aCI + -1
	*(*int32)(unsafe.Add(a, uint32(yw))) = aCJ
	if aCJ != 0 {
		goto p1
	}
	m.Env.X_Py_Dealloc(m, yw)
	a = m.M
p1:
	aCK = *(*int32)(unsafe.Add(a, uint32(rZ)))
	if 1073741823 < aCK {
		goto p2
	}
	aCL = aCK + -1
	*(*int32)(unsafe.Add(a, uint32(rZ))) = aCL
	if aCL != 0 {
		goto p2
	}
	m.Env.X_Py_Dealloc(m, rZ)
	a = m.M
p2:
	if aCH == 0 {
		zA = 3430
		goto bf
	}
	b3l = *(*int32)(unsafe.Add(a, uint32(ba)+56))
	*(*int32)(unsafe.Add(a, uint32(b3l)+16)) = aCH
	b3m = m.G1
	b3n = *(*int32)(unsafe.Add(a, uint32(b3m)+uint32(_consts[93])))
	yx = Fn6204(m, b3n)
	a = m.M
	if yx == 0 {
		B9 = 3431
		goto bU
	}
	b3o = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b3o
	aCM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aCM
	aCN = Fn6211(m, yx, b+52, -2147483647, aCM)
	a = m.M
	aCO = *(*int32)(unsafe.Add(a, uint32(yx)))
	if 1073741823 < aCO {
		goto p3
	}
	aCP = aCO + -1
	*(*int32)(unsafe.Add(a, uint32(yx))) = aCP
	if aCP != 0 {
		goto p3
	}
	m.Env.X_Py_Dealloc(m, yx)
	a = m.M
p3:
	if aCN == 0 {
		zA = 3431
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ba)+76)) = R
	b3p = *(*int32)(unsafe.Add(a, uint32(ba)+56))
	*(*int32)(unsafe.Add(a, uint32(b3p)+20)) = aCN
	b3q = m.G2
	*(*int32)(unsafe.Add(a, uint32(ba)+72)) = b3q + 3349
	yy = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < yy {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = yy + 1
	if yy == 1073741823 {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = yy
	if yy != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
e5:
	b3r = *(*int32)(unsafe.Add(a, uint32(B)+4))
	b3s = m.G9
	b3t = m.G1
	aCQ = *(*int32)(unsafe.Add(a, uint32(b3t)+uint32(_consts[787])))
	if b3r != b3s {
		goto BM
	}
	b3u = m.Env.PyDict_SetItem(m, B, aCQ, ba)
	a = m.M
	aCR = b3u
BN:
	if 0 <= aCR {
		goto BO
	}
	aCS = 0
	aM = aCS
	aN = 3401
	aO = 1
	aP = ba
	aQ = aCS
	goto B
BM:
	b3v = m.Env.PyObject_SetItem(m, B, aCQ, ba)
	a = m.M
	aCR = b3v
	goto BN
BO:
	aCT = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < aCT {
		goto p4
	}
	aCU = aCT + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = aCU
	if aCU != 0 {
		goto p4
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
p4:
	V = m.Env.X_PyDict_NewPresized(m, int32(27))
	a = m.M
	if V == 0 {
		ag = 3515
		ah = 1
		goto j
	}
	aCV = m.G1
	b3w = *(*int32)(unsafe.Add(a, uint32(aCV)+uint32(_consts[320])))
	b3x = *(*int32)(unsafe.Add(a, uint32(aCV)+uint32(_consts[321])))
	b3y = m.Env.PyDict_SetItem(m, V, b3w, b3x)
	a = m.M
	if b3y < 0 {
		goto n
	}
	aCW = m.G1
	b3z = *(*int32)(unsafe.Add(a, uint32(aCW)+uint32(_consts[386])))
	b3A = *(*int32)(unsafe.Add(a, uint32(aCW)+uint32(_consts[257])))
	b3B = m.Env.PyDict_SetItem(m, V, b3z, b3A)
	a = m.M
	if b3B < 0 {
		goto n
	}
	aCX = m.G1
	b3C = *(*int32)(unsafe.Add(a, uint32(aCX)+uint32(_consts[284])))
	b3D = *(*int32)(unsafe.Add(a, uint32(aCX)+uint32(_consts[285])))
	b3E = m.Env.PyDict_SetItem(m, V, b3C, b3D)
	a = m.M
	if b3E < 0 {
		goto n
	}
	aCY = m.G1
	b3F = *(*int32)(unsafe.Add(a, uint32(aCY)+uint32(_consts[398])))
	b3G = *(*int32)(unsafe.Add(a, uint32(aCY)+uint32(_consts[419])))
	b3H = m.Env.PyDict_SetItem(m, V, b3F, b3G)
	a = m.M
	if b3H < 0 {
		goto n
	}
	aCZ = m.G1
	b3I = *(*int32)(unsafe.Add(a, uint32(aCZ)+uint32(_consts[319])))
	b3J = *(*int32)(unsafe.Add(a, uint32(aCZ)+uint32(_consts[325])))
	b3K = m.Env.PyDict_SetItem(m, V, b3I, b3J)
	a = m.M
	if b3K < 0 {
		goto n
	}
	aC0 = m.G1
	b3L = *(*int32)(unsafe.Add(a, uint32(aC0)+uint32(_consts[387])))
	b3M = *(*int32)(unsafe.Add(a, uint32(aC0)+uint32(_consts[324])))
	b3N = m.Env.PyDict_SetItem(m, V, b3L, b3M)
	a = m.M
	if b3N < 0 {
		goto n
	}
	aC1 = m.G1
	b3O = *(*int32)(unsafe.Add(a, uint32(aC1)+uint32(_consts[409])))
	b3P = *(*int32)(unsafe.Add(a, uint32(aC1)+uint32(_consts[324])))
	b3Q = m.Env.PyDict_SetItem(m, V, b3O, b3P)
	a = m.M
	if b3Q < 0 {
		goto n
	}
	aC2 = m.G1
	b3R = *(*int32)(unsafe.Add(a, uint32(aC2)+uint32(_consts[388])))
	b3S = *(*int32)(unsafe.Add(a, uint32(aC2)+uint32(_consts[321])))
	b3T = m.Env.PyDict_SetItem(m, V, b3R, b3S)
	a = m.M
	if b3T < 0 {
		goto n
	}
	aC3 = m.G1
	b3U = *(*int32)(unsafe.Add(a, uint32(aC3)+uint32(_consts[400])))
	b3V = *(*int32)(unsafe.Add(a, uint32(aC3)+uint32(_consts[420])))
	b3W = m.Env.PyDict_SetItem(m, V, b3U, b3V)
	a = m.M
	if b3W < 0 {
		goto n
	}
	aC4 = m.G1
	b3X = *(*int32)(unsafe.Add(a, uint32(aC4)+uint32(_consts[186])))
	b3Y = *(*int32)(unsafe.Add(a, uint32(aC4)+uint32(_consts[224])))
	b3Z = m.Env.PyDict_SetItem(m, V, b3X, b3Y)
	a = m.M
	if b3Z < 0 {
		goto n
	}
	aC5 = m.G1
	b30 = *(*int32)(unsafe.Add(a, uint32(aC5)+uint32(_consts[405])))
	b31 = *(*int32)(unsafe.Add(a, uint32(aC5)+uint32(_consts[788])))
	b32 = m.Env.PyDict_SetItem(m, V, b30, b31)
	a = m.M
	if b32 < 0 {
		goto n
	}
	aC6 = m.G1
	b33 = *(*int32)(unsafe.Add(a, uint32(aC6)+uint32(_consts[389])))
	b34 = *(*int32)(unsafe.Add(a, uint32(aC6)+uint32(_consts[324])))
	b35 = m.Env.PyDict_SetItem(m, V, b33, b34)
	a = m.M
	if b35 < 0 {
		goto n
	}
	aC7 = m.G1
	b36 = *(*int32)(unsafe.Add(a, uint32(aC7)+uint32(_consts[293])))
	b37 = *(*int32)(unsafe.Add(a, uint32(aC7)+uint32(_consts[274])))
	b38 = m.Env.PyDict_SetItem(m, V, b36, b37)
	a = m.M
	if b38 < 0 {
		goto n
	}
	aC8 = m.G1
	b39 = *(*int32)(unsafe.Add(a, uint32(aC8)+uint32(_consts[294])))
	b4a = *(*int32)(unsafe.Add(a, uint32(aC8)+uint32(_consts[274])))
	b4b = m.Env.PyDict_SetItem(m, V, b39, b4a)
	a = m.M
	if b4b < 0 {
		goto n
	}
	aC9 = m.G1
	b4c = *(*int32)(unsafe.Add(a, uint32(aC9)+uint32(_consts[295])))
	b4d = *(*int32)(unsafe.Add(a, uint32(aC9)+uint32(_consts[275])))
	b4e = m.Env.PyDict_SetItem(m, V, b4c, b4d)
	a = m.M
	if b4e < 0 {
		goto n
	}
	aDa = m.G1
	b4f = *(*int32)(unsafe.Add(a, uint32(aDa)+uint32(_consts[296])))
	b4g = *(*int32)(unsafe.Add(a, uint32(aDa)+uint32(_consts[275])))
	b4h = m.Env.PyDict_SetItem(m, V, b4f, b4g)
	a = m.M
	if b4h < 0 {
		goto n
	}
	aDb = m.G1
	b4i = *(*int32)(unsafe.Add(a, uint32(aDb)+uint32(_consts[297])))
	b4j = *(*int32)(unsafe.Add(a, uint32(aDb)+uint32(_consts[275])))
	b4k = m.Env.PyDict_SetItem(m, V, b4i, b4j)
	a = m.M
	if b4k < 0 {
		goto n
	}
	aDc = m.G1
	b4l = *(*int32)(unsafe.Add(a, uint32(aDc)+uint32(_consts[298])))
	b4m = *(*int32)(unsafe.Add(a, uint32(aDc)+uint32(_consts[275])))
	b4n = m.Env.PyDict_SetItem(m, V, b4l, b4m)
	a = m.M
	if b4n < 0 {
		goto n
	}
	aDd = m.G1
	b4o = *(*int32)(unsafe.Add(a, uint32(aDd)+uint32(_consts[390])))
	b4p = *(*int32)(unsafe.Add(a, uint32(aDd)+uint32(_consts[275])))
	b4q = m.Env.PyDict_SetItem(m, V, b4o, b4p)
	a = m.M
	if b4q < 0 {
		goto n
	}
	aDe = m.G1
	b4r = *(*int32)(unsafe.Add(a, uint32(aDe)+uint32(_consts[290])))
	b4s = *(*int32)(unsafe.Add(a, uint32(aDe)+uint32(_consts[789])))
	b4t = m.Env.PyDict_SetItem(m, V, b4r, b4s)
	a = m.M
	if b4t < 0 {
		goto n
	}
	aDf = m.G1
	b4u = *(*int32)(unsafe.Add(a, uint32(aDf)+uint32(_consts[318])))
	b4v = *(*int32)(unsafe.Add(a, uint32(aDf)+uint32(_consts[324])))
	b4w = m.Env.PyDict_SetItem(m, V, b4u, b4v)
	a = m.M
	if b4w < 0 {
		goto n
	}
	aDg = m.G1
	b4x = *(*int32)(unsafe.Add(a, uint32(aDg)+uint32(_consts[391])))
	b4y = *(*int32)(unsafe.Add(a, uint32(aDg)+uint32(_consts[392])))
	b4z = m.Env.PyDict_SetItem(m, V, b4x, b4y)
	a = m.M
	if b4z < 0 {
		goto n
	}
	aDh = m.G1
	b4A = *(*int32)(unsafe.Add(a, uint32(aDh)+uint32(_consts[393])))
	b4B = *(*int32)(unsafe.Add(a, uint32(aDh)+uint32(_consts[394])))
	b4C = m.Env.PyDict_SetItem(m, V, b4A, b4B)
	a = m.M
	if b4C < 0 {
		goto n
	}
	aDi = m.G1
	b4D = *(*int32)(unsafe.Add(a, uint32(aDi)+uint32(_consts[395])))
	b4E = *(*int32)(unsafe.Add(a, uint32(aDi)+uint32(_consts[790])))
	b4F = m.Env.PyDict_SetItem(m, V, b4D, b4E)
	a = m.M
	if b4F < 0 {
		goto n
	}
	aDj = m.G1
	b4G = *(*int32)(unsafe.Add(a, uint32(aDj)+uint32(_consts[397])))
	b4H = *(*int32)(unsafe.Add(a, uint32(aDj)+uint32(_consts[723])))
	b4I = m.Env.PyDict_SetItem(m, V, b4G, b4H)
	a = m.M
	if b4I < 0 {
		goto n
	}
	aDk = m.G1
	b4J = *(*int32)(unsafe.Add(a, uint32(aDk)+uint32(_consts[306])))
	b4K = *(*int32)(unsafe.Add(a, uint32(aDk)+uint32(_consts[724])))
	b4L = m.Env.PyDict_SetItem(m, V, b4J, b4K)
	a = m.M
	if b4L < 0 {
		goto n
	}
	aDl = m.G1
	b4M = *(*int32)(unsafe.Add(a, uint32(aDl)+uint32(_consts[192])))
	b4N = *(*int32)(unsafe.Add(a, uint32(aDl)+uint32(_consts[780])))
	b4O = m.Env.PyDict_SetItem(m, V, b4M, b4N)
	a = m.M
	if b4O < 0 {
		goto n
	}
	yz = m.G1
	HJ = 0
	b4P = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[791])))
	b4Q = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[189])))
	b4R = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[1])))
	b4S = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[792])))
	bb = Fn6209(m, yz+799184, HJ, b4P, HJ, b4Q, b4R, b4S)
	a = m.M
	if bb == HJ {
		goto n
	}
	b4T = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	b4U = m.G1
	b4V = *(*int32)(unsafe.Add(a, uint32(b4U)+uint32(_consts[793])))
	aDm = m.Env.PyObject_CallObject(m, b4V, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+56)) = aDm
	if aDm == 0 {
		ss = 3515
		goto aI
	}
	b4W = m.G1
	b4X = *(*int32)(unsafe.Add(a, uint32(b4W)+uint32(_consts[93])))
	yA = Fn6204(m, b4X)
	a = m.M
	if yA == 0 {
		ss = 3519
		goto aI
	}
	b4Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b4Y
	aDn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aDn
	aDo = Fn6211(m, yA, b+52, -2147483647, aDn)
	a = m.M
	aDp = *(*int32)(unsafe.Add(a, uint32(yA)))
	if 1073741823 < aDp {
		goto p5
	}
	aDq = aDp + -1
	*(*int32)(unsafe.Add(a, uint32(yA))) = aDq
	if aDq != 0 {
		goto p5
	}
	m.Env.X_Py_Dealloc(m, yA)
	a = m.M
p5:
	if aDo == 0 {
		ss = 3519
		goto aI
	}
	b4Z = *(*int32)(unsafe.Add(a, uint32(bb)+56))
	*(*int32)(unsafe.Add(a, uint32(b4Z)+8)) = aDo
	b40 = m.G1
	b41 = *(*int32)(unsafe.Add(a, uint32(b40)+uint32(_consts[93])))
	r0 = Fn6204(m, b41)
	a = m.M
	if r0 == 0 {
		ss = 3537
		goto aI
	}
	b42 = m.G1
	b43 = *(*int32)(unsafe.Add(a, uint32(b42)+uint32(_consts[163])))
	yB = Fn6204(m, b43)
	a = m.M
	if yB == 0 {
		HK = 0
		di = 3537
		dj = HK
		dk = HK
		dl = bb
		dm = HK
		dn = V
		do = r0
		goto T
	}
	aDr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aDr
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = yB
	aDs = Fn6211(m, r0, b+52, -2147483647, aDr)
	a = m.M
	aDt = *(*int32)(unsafe.Add(a, uint32(yB)))
	if 1073741823 < aDt {
		goto p6
	}
	aDu = aDt + -1
	*(*int32)(unsafe.Add(a, uint32(yB))) = aDu
	if aDu != 0 {
		goto p6
	}
	m.Env.X_Py_Dealloc(m, yB)
	a = m.M
p6:
	aDv = *(*int32)(unsafe.Add(a, uint32(r0)))
	if 1073741823 < aDv {
		goto p7
	}
	aDw = aDv + -1
	*(*int32)(unsafe.Add(a, uint32(r0))) = aDw
	if aDw != 0 {
		goto p7
	}
	m.Env.X_Py_Dealloc(m, r0)
	a = m.M
p7:
	if aDs == 0 {
		ss = 3537
		goto aI
	}
	b44 = *(*int32)(unsafe.Add(a, uint32(bb)+56))
	*(*int32)(unsafe.Add(a, uint32(b44)+12)) = aDs
	b45 = m.G1
	b46 = *(*int32)(unsafe.Add(a, uint32(b45)+uint32(_consts[93])))
	r1 = Fn6204(m, b46)
	a = m.M
	if r1 == 0 {
		ss = 3541
		goto aI
	}
	b47 = m.G1
	b48 = *(*int32)(unsafe.Add(a, uint32(b47)+uint32(_consts[138])))
	yC = Fn6204(m, b48)
	a = m.M
	if yC == 0 {
		am = 3542
		an = 0
		ao = bb
		ap = r1
		aq = V
		goto m
	}
	aDx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aDx
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = yC
	aDy = Fn6211(m, r1, b+52, -2147483647, aDx)
	a = m.M
	aDz = *(*int32)(unsafe.Add(a, uint32(yC)))
	if 1073741823 < aDz {
		goto p8
	}
	aDA = aDz + -1
	*(*int32)(unsafe.Add(a, uint32(yC))) = aDA
	if aDA != 0 {
		goto p8
	}
	m.Env.X_Py_Dealloc(m, yC)
	a = m.M
p8:
	aDB = *(*int32)(unsafe.Add(a, uint32(r1)))
	if 1073741823 < aDB {
		goto p9
	}
	aDC = aDB + -1
	*(*int32)(unsafe.Add(a, uint32(r1))) = aDC
	if aDC != 0 {
		goto p9
	}
	m.Env.X_Py_Dealloc(m, r1)
	a = m.M
p9:
	if aDy == 0 {
		aDD = 0
		am = 3541
		an = aDD
		ao = bb
		ap = aDD
		aq = V
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+76)) = V
	b49 = *(*int32)(unsafe.Add(a, uint32(bb)+56))
	*(*int32)(unsafe.Add(a, uint32(b49)+16)) = aDy
	b5a = m.G2
	*(*int32)(unsafe.Add(a, uint32(bb)+72)) = b5a + 3350
	yD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < yD {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = yD + 1
	if yD == 1073741823 {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = yD
	if yD != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
e6:
	b5b = *(*int32)(unsafe.Add(a, uint32(B)+4))
	b5c = m.G9
	b5d = m.G1
	aDE = *(*int32)(unsafe.Add(a, uint32(b5d)+uint32(_consts[794])))
	if b5b != b5c {
		goto BP
	}
	b5e = m.Env.PyDict_SetItem(m, B, aDE, bb)
	a = m.M
	aDF = b5e
BQ:
	if 0 <= aDF {
		goto BR
	}
	S = 3515
	T = bb
	goto e
BP:
	b5f = m.Env.PyObject_SetItem(m, B, aDE, bb)
	a = m.M
	aDF = b5f
	goto BQ
BR:
	aDG = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < aDG {
		goto qa
	}
	aDH = aDG + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = aDH
	if aDH != 0 {
		goto qa
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
qa:
	de = m.Env.PyDict_New(m)
	a = m.M
	if de == 0 {
		ag = 3603
		ah = 1
		goto j
	}
	b5g = m.G1
	b5h = *(*int32)(unsafe.Add(a, uint32(b5g)+uint32(_consts[319])))
	b5i = m.G5
	b5j = m.Env.PyDict_SetItem(m, de, b5h, b5i)
	a = m.M
	if b5j < 0 {
		goto hs
	}
	b5 = m.Env.PyDict_New(m)
	a = m.M
	if b5 == 0 {
		goto hs
	}
	aDI = m.G1
	b5k = *(*int32)(unsafe.Add(a, uint32(aDI)+uint32(_consts[320])))
	b5l = *(*int32)(unsafe.Add(a, uint32(aDI)+uint32(_consts[321])))
	b5m = m.Env.PyDict_SetItem(m, b5, b5k, b5l)
	a = m.M
	if b5m < 0 {
		goto bg
	}
	aDJ = m.G1
	b5n = *(*int32)(unsafe.Add(a, uint32(aDJ)+uint32(_consts[322])))
	b5o = *(*int32)(unsafe.Add(a, uint32(aDJ)+uint32(_consts[323])))
	b5p = m.Env.PyDict_SetItem(m, b5, b5n, b5o)
	a = m.M
	if b5p < 0 {
		goto bg
	}
	aDK = m.G1
	b5q = *(*int32)(unsafe.Add(a, uint32(aDK)+uint32(_consts[318])))
	b5r = *(*int32)(unsafe.Add(a, uint32(aDK)+uint32(_consts[324])))
	b5s = m.Env.PyDict_SetItem(m, b5, b5q, b5r)
	a = m.M
	if b5s < 0 {
		goto bg
	}
	aDL = m.G1
	b5t = *(*int32)(unsafe.Add(a, uint32(aDL)+uint32(_consts[319])))
	b5u = *(*int32)(unsafe.Add(a, uint32(aDL)+uint32(_consts[325])))
	b5v = m.Env.PyDict_SetItem(m, b5, b5t, b5u)
	a = m.M
	if b5v < 0 {
		goto bg
	}
	aDM = m.G1
	b5w = *(*int32)(unsafe.Add(a, uint32(aDM)+uint32(_consts[192])))
	b5x = *(*int32)(unsafe.Add(a, uint32(aDM)+uint32(_consts[193])))
	b5y = m.Env.PyDict_SetItem(m, b5, b5w, b5x)
	a = m.M
	if b5y < 0 {
		goto bg
	}
	yE = m.G1
	aDN = 0
	b5z = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[795])))
	b5A = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[189])))
	b5B = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[1])))
	b5C = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[796])))
	df = Fn6209(m, yE+799200, aDN, b5z, aDN, b5A, b5B, b5C)
	a = m.M
	if df == 0 {
		aDO = 0
		am = 3603
		an = aDO
		ao = de
		ap = aDO
		aq = b5
		goto m
	}
	b5D = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, df)
	a = m.M
	b5E = m.G1
	HL = *(*int32)(unsafe.Add(a, uint32(b5E)+uint32(_consts[742])))
	*(*int32)(unsafe.Add(a, uint32(df)+64)) = HL
	aDP = *(*int32)(unsafe.Add(a, uint32(HL)))
	if 1073741823 < aDP {
		goto BS
	}
	*(*int32)(unsafe.Add(a, uint32(HL))) = aDP + 1
BS:
	*(*int32)(unsafe.Add(a, uint32(df)+68)) = de
	aDQ = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < aDQ {
		goto BT
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = aDQ + 1
BT:
	*(*int32)(unsafe.Add(a, uint32(df)+76)) = b5
	aDR = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aDR {
		goto BU
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = aDR + 1
BU:
	aDS = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < aDS {
		goto qb
	}
	aDT = aDS + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = aDT
	if aDT != 0 {
		goto qb
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
qb:
	aDU = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aDU {
		goto qc
	}
	aDV = aDU + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = aDV
	if aDV != 0 {
		goto qc
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
qc:
	b5F = *(*int32)(unsafe.Add(a, uint32(B)+4))
	b5G = m.G9
	b5H = m.G1
	aDW = *(*int32)(unsafe.Add(a, uint32(b5H)+uint32(_consts[797])))
	if b5F != b5G {
		goto BV
	}
	b5I = m.Env.PyDict_SetItem(m, B, aDW, df)
	a = m.M
	aDX = b5I
BW:
	if 0 <= aDX {
		goto BX
	}
	B6 = 0
	jc = B6
	jd = 3603
	je = 1
	jf = B6
	jg = B6
	jh = B6
	ji = df
	goto an
BV:
	b5J = m.Env.PyObject_SetItem(m, B, aDW, df)
	a = m.M
	aDX = b5J
	goto BW
BX:
	aDY = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < aDY {
		goto qd
	}
	aDZ = aDY + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = aDZ
	if aDZ != 0 {
		goto qd
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
qd:
	ed = m.Env.PyDict_New(m)
	a = m.M
	if ed == 0 {
		ag = 3625
		ah = 1
		goto j
	}
	b5K = m.G1
	b5L = *(*int32)(unsafe.Add(a, uint32(b5K)+uint32(_consts[319])))
	b5M = m.G5
	b5N = m.Env.PyDict_SetItem(m, ed, b5L, b5M)
	a = m.M
	if b5N < 0 {
		goto ht
	}
	cz = m.Env.PyDict_New(m)
	a = m.M
	if cz == 0 {
		goto ht
	}
	aD0 = m.G1
	b5O = *(*int32)(unsafe.Add(a, uint32(aD0)+uint32(_consts[320])))
	b5P = *(*int32)(unsafe.Add(a, uint32(aD0)+uint32(_consts[798])))
	b5Q = m.Env.PyDict_SetItem(m, cz, b5O, b5P)
	a = m.M
	if b5Q < 0 {
		goto bh
	}
	aD1 = m.G1
	b5R = *(*int32)(unsafe.Add(a, uint32(aD1)+uint32(_consts[318])))
	b5S = *(*int32)(unsafe.Add(a, uint32(aD1)+uint32(_consts[799])))
	b5T = m.Env.PyDict_SetItem(m, cz, b5R, b5S)
	a = m.M
	if b5T < 0 {
		goto bh
	}
	aD2 = m.G1
	b5U = *(*int32)(unsafe.Add(a, uint32(aD2)+uint32(_consts[319])))
	b5V = *(*int32)(unsafe.Add(a, uint32(aD2)+uint32(_consts[800])))
	b5W = m.Env.PyDict_SetItem(m, cz, b5U, b5V)
	a = m.M
	if b5W < 0 {
		goto bh
	}
	aD3 = m.G1
	b5X = *(*int32)(unsafe.Add(a, uint32(aD3)+uint32(_consts[192])))
	b5Y = *(*int32)(unsafe.Add(a, uint32(aD3)+uint32(_consts[780])))
	b5Z = m.Env.PyDict_SetItem(m, cz, b5X, b5Y)
	a = m.M
	if b5Z < 0 {
		goto bh
	}
	yF = m.G1
	HM = 0
	b50 = *(*int32)(unsafe.Add(a, uint32(yF)+uint32(_consts[801])))
	b51 = *(*int32)(unsafe.Add(a, uint32(yF)+uint32(_consts[189])))
	b52 = *(*int32)(unsafe.Add(a, uint32(yF)+uint32(_consts[1])))
	b53 = *(*int32)(unsafe.Add(a, uint32(yF)+uint32(_consts[802])))
	dg = Fn6209(m, yF+799216, HM, b50, HM, b51, b52, b53)
	a = m.M
	if dg == HM {
		goto bh
	}
	b54 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dg)
	a = m.M
	b55 = m.G1
	HN = *(*int32)(unsafe.Add(a, uint32(b55)+uint32(_consts[742])))
	*(*int32)(unsafe.Add(a, uint32(dg)+64)) = HN
	aD4 = *(*int32)(unsafe.Add(a, uint32(HN)))
	if 1073741823 < aD4 {
		goto BY
	}
	*(*int32)(unsafe.Add(a, uint32(HN))) = aD4 + 1
BY:
	*(*int32)(unsafe.Add(a, uint32(dg)+68)) = ed
	aD5 = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < aD5 {
		goto BZ
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = aD5 + 1
BZ:
	*(*int32)(unsafe.Add(a, uint32(dg)+76)) = cz
	aD6 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aD6 {
		goto B0
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = aD6 + 1
B0:
	aD7 = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < aD7 {
		goto qe
	}
	aD8 = aD7 + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = aD8
	if aD8 != 0 {
		goto qe
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
qe:
	aD9 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aD9 {
		goto qf
	}
	aEa = aD9 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = aEa
	if aEa != 0 {
		goto qf
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
qf:
	b56 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	b57 = m.G9
	b58 = m.G1
	aEb = *(*int32)(unsafe.Add(a, uint32(b58)+uint32(_consts[803])))
	if b56 != b57 {
		goto B1
	}
	b59 = m.Env.PyDict_SetItem(m, B, aEb, dg)
	a = m.M
	aEc = b59
B2:
	if 0 <= aEc {
		goto B3
	}
	S = 3625
	T = dg
	goto e
B1:
	b6a = m.Env.PyObject_SetItem(m, B, aEb, dg)
	a = m.M
	aEc = b6a
	goto B2
B3:
	aEd = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < aEd {
		goto qg
	}
	aEe = aEd + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = aEe
	if aEe != 0 {
		goto qg
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
qg:
	dh = m.Env.PyDict_New(m)
	a = m.M
	if dh == 0 {
		ag = 3692
		ah = 1
		goto j
	}
	aEf = m.G1
	b6b = *(*int32)(unsafe.Add(a, uint32(aEf)+uint32(_consts[320])))
	b6c = *(*int32)(unsafe.Add(a, uint32(aEf)+uint32(_consts[321])))
	b6d = m.Env.PyDict_SetItem(m, dh, b6b, b6c)
	a = m.M
	if b6d < 0 {
		goto db
	}
	aEg = m.G1
	b6e = *(*int32)(unsafe.Add(a, uint32(aEg)+uint32(_consts[318])))
	b6f = *(*int32)(unsafe.Add(a, uint32(aEg)+uint32(_consts[324])))
	b6g = m.Env.PyDict_SetItem(m, dh, b6e, b6f)
	a = m.M
	if b6g < 0 {
		goto db
	}
	aEh = m.G1
	b6h = *(*int32)(unsafe.Add(a, uint32(aEh)+uint32(_consts[192])))
	b6i = *(*int32)(unsafe.Add(a, uint32(aEh)+uint32(_consts[780])))
	b6j = m.Env.PyDict_SetItem(m, dh, b6h, b6i)
	a = m.M
	if b6j < 0 {
		goto db
	}
	yG = m.G1
	aEi = 0
	b6k = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[804])))
	b6l = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[189])))
	b6m = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[1])))
	b6n = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[805])))
	ee = Fn6209(m, yG+799232, aEi, b6k, aEi, b6l, b6m, b6n)
	a = m.M
	if ee == 0 {
		S = 3692
		T = dh
		goto e
	}
	b6o = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ee)
	a = m.M
	b6p = m.G1
	HO = *(*int32)(unsafe.Add(a, uint32(b6p)+uint32(_consts[742])))
	*(*int32)(unsafe.Add(a, uint32(ee)+64)) = HO
	aEj = *(*int32)(unsafe.Add(a, uint32(HO)))
	if 1073741823 < aEj {
		goto B4
	}
	*(*int32)(unsafe.Add(a, uint32(HO))) = aEj + 1
B4:
	*(*int32)(unsafe.Add(a, uint32(ee)+76)) = dh
	yH = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < yH {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = yH + 1
	if yH == 1073741823 {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = yH
	if yH != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
e7:
	b6q = *(*int32)(unsafe.Add(a, uint32(B)+4))
	b6r = m.G9
	b6s = m.G1
	aEk = *(*int32)(unsafe.Add(a, uint32(b6s)+uint32(_consts[806])))
	if b6q != b6r {
		goto B5
	}
	b6t = m.Env.PyDict_SetItem(m, B, aEk, ee)
	a = m.M
	aEl = b6t
B6:
	if 0 <= aEl {
		goto B7
	}
	aEm = 0
	aM = aEm
	aN = 3692
	aO = 1
	aP = ee
	aQ = aEm
	goto B
B5:
	b6u = m.Env.PyObject_SetItem(m, B, aEk, ee)
	a = m.M
	aEl = b6u
	goto B6
B7:
	aEn = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < aEn {
		goto qh
	}
	aEo = aEn + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = aEo
	if aEo != 0 {
		goto qh
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
qh:
	aw = m.Env.X_PyDict_NewPresized(m, int32(13))
	a = m.M
	if aw == 0 {
		ag = 3701
		ah = 1
		goto j
	}
	aEp = m.G1
	b6v = *(*int32)(unsafe.Add(a, uint32(aEp)+uint32(_consts[241])))
	b6w = *(*int32)(unsafe.Add(a, uint32(aEp)+uint32(_consts[807])))
	b6x = m.Env.PyDict_SetItem(m, aw, b6v, b6w)
	a = m.M
	if b6x < 0 {
		goto O
	}
	aEq = m.G1
	b6y = *(*int32)(unsafe.Add(a, uint32(aEq)+uint32(_consts[442])))
	b6z = *(*int32)(unsafe.Add(a, uint32(aEq)+uint32(_consts[699])))
	b6A = m.Env.PyDict_SetItem(m, aw, b6y, b6z)
	a = m.M
	if b6A < 0 {
		goto O
	}
	aEr = m.G1
	b6B = *(*int32)(unsafe.Add(a, uint32(aEr)+uint32(_consts[398])))
	b6C = *(*int32)(unsafe.Add(a, uint32(aEr)+uint32(_consts[700])))
	b6D = m.Env.PyDict_SetItem(m, aw, b6B, b6C)
	a = m.M
	if b6D < 0 {
		goto O
	}
	aEs = m.G1
	b6E = *(*int32)(unsafe.Add(a, uint32(aEs)+uint32(_consts[319])))
	b6F = *(*int32)(unsafe.Add(a, uint32(aEs)+uint32(_consts[701])))
	b6G = m.Env.PyDict_SetItem(m, aw, b6E, b6F)
	a = m.M
	if b6G < 0 {
		goto O
	}
	aEt = m.G1
	b6H = *(*int32)(unsafe.Add(a, uint32(aEt)+uint32(_consts[443])))
	b6I = *(*int32)(unsafe.Add(a, uint32(aEt)+uint32(_consts[702])))
	b6J = m.Env.PyDict_SetItem(m, aw, b6H, b6I)
	a = m.M
	if b6J < 0 {
		goto O
	}
	aEu = m.G1
	b6K = *(*int32)(unsafe.Add(a, uint32(aEu)+uint32(_consts[400])))
	b6L = *(*int32)(unsafe.Add(a, uint32(aEu)+uint32(_consts[703])))
	b6M = m.Env.PyDict_SetItem(m, aw, b6K, b6L)
	a = m.M
	if b6M < 0 {
		goto O
	}
	aEv = m.G1
	b6N = *(*int32)(unsafe.Add(a, uint32(aEv)+uint32(_consts[391])))
	b6O = *(*int32)(unsafe.Add(a, uint32(aEv)+uint32(_consts[704])))
	b6P = m.Env.PyDict_SetItem(m, aw, b6N, b6O)
	a = m.M
	if b6P < 0 {
		goto O
	}
	aEw = m.G1
	b6Q = *(*int32)(unsafe.Add(a, uint32(aEw)+uint32(_consts[186])))
	b6R = *(*int32)(unsafe.Add(a, uint32(aEw)+uint32(_consts[719])))
	b6S = m.Env.PyDict_SetItem(m, aw, b6Q, b6R)
	a = m.M
	if b6S < 0 {
		goto O
	}
	aEx = m.G1
	b6T = *(*int32)(unsafe.Add(a, uint32(aEx)+uint32(_consts[390])))
	b6U = *(*int32)(unsafe.Add(a, uint32(aEx)+uint32(_consts[808])))
	b6V = m.Env.PyDict_SetItem(m, aw, b6T, b6U)
	a = m.M
	if b6V < 0 {
		goto O
	}
	aEy = m.G1
	b6W = *(*int32)(unsafe.Add(a, uint32(aEy)+uint32(_consts[395])))
	b6X = *(*int32)(unsafe.Add(a, uint32(aEy)+uint32(_consts[721])))
	b6Y = m.Env.PyDict_SetItem(m, aw, b6W, b6X)
	a = m.M
	if b6Y < 0 {
		goto O
	}
	aEz = m.G1
	b6Z = *(*int32)(unsafe.Add(a, uint32(aEz)+uint32(_consts[397])))
	b60 = *(*int32)(unsafe.Add(a, uint32(aEz)+uint32(_consts[723])))
	b61 = m.Env.PyDict_SetItem(m, aw, b6Z, b60)
	a = m.M
	if b61 < 0 {
		goto O
	}
	aEA = m.G1
	b62 = *(*int32)(unsafe.Add(a, uint32(aEA)+uint32(_consts[306])))
	b63 = *(*int32)(unsafe.Add(a, uint32(aEA)+uint32(_consts[724])))
	b64 = m.Env.PyDict_SetItem(m, aw, b62, b63)
	a = m.M
	if b64 < 0 {
		goto O
	}
	aEB = m.G1
	b65 = *(*int32)(unsafe.Add(a, uint32(aEB)+uint32(_consts[192])))
	b66 = *(*int32)(unsafe.Add(a, uint32(aEB)+uint32(_consts[193])))
	b67 = m.Env.PyDict_SetItem(m, aw, b65, b66)
	a = m.M
	if b67 < 0 {
		goto O
	}
	yI = m.G1
	HP = 0
	b68 = *(*int32)(unsafe.Add(a, uint32(yI)+uint32(_consts[809])))
	b69 = *(*int32)(unsafe.Add(a, uint32(yI)+uint32(_consts[189])))
	b7a = *(*int32)(unsafe.Add(a, uint32(yI)+uint32(_consts[1])))
	b7b = *(*int32)(unsafe.Add(a, uint32(yI)+uint32(_consts[810])))
	bi = Fn6209(m, yI+799248, HP, b68, HP, b69, b7a, b7b)
	a = m.M
	if bi == HP {
		goto O
	}
	b7c = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	b7d = m.G1
	b7e = *(*int32)(unsafe.Add(a, uint32(b7d)+uint32(_consts[311])))
	aEC = m.Env.PyObject_CallObject(m, b7e, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+56)) = aEC
	if aEC == 0 {
		Ia = 3701
		goto dc
	}
	b7f = m.G1
	b7g = *(*int32)(unsafe.Add(a, uint32(b7f)+uint32(_consts[93])))
	r2 = Fn6204(m, b7g)
	a = m.M
	if r2 == 0 {
		Ia = 3742
		goto dc
	}
	b7h = m.G1
	b7i = *(*int32)(unsafe.Add(a, uint32(b7h)+uint32(_consts[163])))
	yJ = Fn6204(m, b7i)
	a = m.M
	if yJ == 0 {
		aMt = 3742
		aMu = r2
		goto hu
	}
	aED = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aED
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = yJ
	aEE = Fn6211(m, r2, b+52, -2147483647, aED)
	a = m.M
	aEF = *(*int32)(unsafe.Add(a, uint32(yJ)))
	if 1073741823 < aEF {
		goto qi
	}
	aEG = aEF + -1
	*(*int32)(unsafe.Add(a, uint32(yJ))) = aEG
	if aEG != 0 {
		goto qi
	}
	m.Env.X_Py_Dealloc(m, yJ)
	a = m.M
qi:
	aEH = *(*int32)(unsafe.Add(a, uint32(r2)))
	if 1073741823 < aEH {
		goto qj
	}
	aEI = aEH + -1
	*(*int32)(unsafe.Add(a, uint32(r2))) = aEI
	if aEI != 0 {
		goto qj
	}
	m.Env.X_Py_Dealloc(m, r2)
	a = m.M
qj:
	if aEE == 0 {
		aEJ = 0
		am = 3742
		an = aEJ
		ao = bi
		ap = aEJ
		aq = aw
		goto m
	}
	b7j = *(*int32)(unsafe.Add(a, uint32(bi)+56))
	*(*int32)(unsafe.Add(a, uint32(b7j)+8)) = aEE
	b7k = m.G1
	b7l = *(*int32)(unsafe.Add(a, uint32(b7k)+uint32(_consts[93])))
	r3 = Fn6204(m, b7l)
	a = m.M
	if r3 == 0 {
		Ia = 3811
		goto dc
	}
	b7m = m.G1
	b7n = *(*int32)(unsafe.Add(a, uint32(b7m)+uint32(_consts[138])))
	yK = Fn6204(m, b7n)
	a = m.M
	if yK == 0 {
		HQ = 0
		di = 3811
		dj = HQ
		dk = HQ
		dl = bi
		dm = HQ
		dn = aw
		do = r3
		goto T
	}
	aEK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aEK
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = yK
	aEL = Fn6211(m, r3, b+52, -2147483647, aEK)
	a = m.M
	aEM = *(*int32)(unsafe.Add(a, uint32(yK)))
	if 1073741823 < aEM {
		goto qk
	}
	aEN = aEM + -1
	*(*int32)(unsafe.Add(a, uint32(yK))) = aEN
	if aEN != 0 {
		goto qk
	}
	m.Env.X_Py_Dealloc(m, yK)
	a = m.M
qk:
	aEO = *(*int32)(unsafe.Add(a, uint32(r3)))
	if 1073741823 < aEO {
		goto ql
	}
	aEP = aEO + -1
	*(*int32)(unsafe.Add(a, uint32(r3))) = aEP
	if aEP != 0 {
		goto ql
	}
	m.Env.X_Py_Dealloc(m, r3)
	a = m.M
ql:
	if aEL == 0 {
		aEQ = 0
		am = 3811
		an = aEQ
		ao = bi
		ap = aEQ
		aq = aw
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(bi)+76)) = aw
	b7o = *(*int32)(unsafe.Add(a, uint32(bi)+56))
	*(*int32)(unsafe.Add(a, uint32(b7o)+12)) = aEL
	b7p = m.G2
	*(*int32)(unsafe.Add(a, uint32(bi)+72)) = b7p + 3351
	yL = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < yL {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = yL + 1
	if yL == 1073741823 {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = yL
	if yL != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
e8:
	b7q = *(*int32)(unsafe.Add(a, uint32(B)+4))
	b7r = m.G9
	b7s = m.G1
	aER = *(*int32)(unsafe.Add(a, uint32(b7s)+uint32(_consts[811])))
	if b7q != b7r {
		goto B8
	}
	b7t = m.Env.PyDict_SetItem(m, B, aER, bi)
	a = m.M
	aES = b7t
B9:
	if 0 <= aES {
		goto Ca
	}
	S = 3701
	T = bi
	goto e
B8:
	b7u = m.Env.PyObject_SetItem(m, B, aER, bi)
	a = m.M
	aES = b7u
	goto B9
Ca:
	aET = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < aET {
		goto qm
	}
	aEU = aET + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = aEU
	if aEU != 0 {
		goto qm
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
qm:
	Z = m.Env.X_PyDict_NewPresized(m, int32(26))
	a = m.M
	if Z == 0 {
		ag = 3916
		ah = 1
		goto j
	}
	aEV = m.G1
	b7v = *(*int32)(unsafe.Add(a, uint32(aEV)+uint32(_consts[320])))
	b7w = *(*int32)(unsafe.Add(a, uint32(aEV)+uint32(_consts[812])))
	b7x = m.Env.PyDict_SetItem(m, Z, b7v, b7w)
	a = m.M
	if b7x < 0 {
		goto p
	}
	aEW = m.G1
	b7y = *(*int32)(unsafe.Add(a, uint32(aEW)+uint32(_consts[386])))
	b7z = *(*int32)(unsafe.Add(a, uint32(aEW)+uint32(_consts[813])))
	b7A = m.Env.PyDict_SetItem(m, Z, b7y, b7z)
	a = m.M
	if b7A < 0 {
		goto p
	}
	aEX = m.G1
	b7B = *(*int32)(unsafe.Add(a, uint32(aEX)+uint32(_consts[284])))
	b7C = *(*int32)(unsafe.Add(a, uint32(aEX)+uint32(_consts[814])))
	b7D = m.Env.PyDict_SetItem(m, Z, b7B, b7C)
	a = m.M
	if b7D < 0 {
		goto p
	}
	aEY = m.G1
	b7E = *(*int32)(unsafe.Add(a, uint32(aEY)+uint32(_consts[398])))
	b7F = *(*int32)(unsafe.Add(a, uint32(aEY)+uint32(_consts[815])))
	b7G = m.Env.PyDict_SetItem(m, Z, b7E, b7F)
	a = m.M
	if b7G < 0 {
		goto p
	}
	aEZ = m.G1
	b7H = *(*int32)(unsafe.Add(a, uint32(aEZ)+uint32(_consts[319])))
	b7I = *(*int32)(unsafe.Add(a, uint32(aEZ)+uint32(_consts[816])))
	b7J = m.Env.PyDict_SetItem(m, Z, b7H, b7I)
	a = m.M
	if b7J < 0 {
		goto p
	}
	aE0 = m.G1
	b7K = *(*int32)(unsafe.Add(a, uint32(aE0)+uint32(_consts[387])))
	b7L = *(*int32)(unsafe.Add(a, uint32(aE0)+uint32(_consts[817])))
	b7M = m.Env.PyDict_SetItem(m, Z, b7K, b7L)
	a = m.M
	if b7M < 0 {
		goto p
	}
	aE1 = m.G1
	b7N = *(*int32)(unsafe.Add(a, uint32(aE1)+uint32(_consts[409])))
	b7O = *(*int32)(unsafe.Add(a, uint32(aE1)+uint32(_consts[818])))
	b7P = m.Env.PyDict_SetItem(m, Z, b7N, b7O)
	a = m.M
	if b7P < 0 {
		goto p
	}
	aE2 = m.G1
	b7Q = *(*int32)(unsafe.Add(a, uint32(aE2)+uint32(_consts[388])))
	b7R = *(*int32)(unsafe.Add(a, uint32(aE2)+uint32(_consts[819])))
	b7S = m.Env.PyDict_SetItem(m, Z, b7Q, b7R)
	a = m.M
	if b7S < 0 {
		goto p
	}
	aE3 = m.G1
	b7T = *(*int32)(unsafe.Add(a, uint32(aE3)+uint32(_consts[400])))
	b7U = *(*int32)(unsafe.Add(a, uint32(aE3)+uint32(_consts[820])))
	b7V = m.Env.PyDict_SetItem(m, Z, b7T, b7U)
	a = m.M
	if b7V < 0 {
		goto p
	}
	aE4 = m.G1
	b7W = *(*int32)(unsafe.Add(a, uint32(aE4)+uint32(_consts[186])))
	b7X = *(*int32)(unsafe.Add(a, uint32(aE4)+uint32(_consts[821])))
	b7Y = m.Env.PyDict_SetItem(m, Z, b7W, b7X)
	a = m.M
	if b7Y < 0 {
		goto p
	}
	aE5 = m.G1
	b7Z = *(*int32)(unsafe.Add(a, uint32(aE5)+uint32(_consts[389])))
	b70 = *(*int32)(unsafe.Add(a, uint32(aE5)+uint32(_consts[822])))
	b71 = m.Env.PyDict_SetItem(m, Z, b7Z, b70)
	a = m.M
	if b71 < 0 {
		goto p
	}
	aE6 = m.G1
	b72 = *(*int32)(unsafe.Add(a, uint32(aE6)+uint32(_consts[293])))
	b73 = *(*int32)(unsafe.Add(a, uint32(aE6)+uint32(_consts[823])))
	b74 = m.Env.PyDict_SetItem(m, Z, b72, b73)
	a = m.M
	if b74 < 0 {
		goto p
	}
	aE7 = m.G1
	b75 = *(*int32)(unsafe.Add(a, uint32(aE7)+uint32(_consts[294])))
	b76 = *(*int32)(unsafe.Add(a, uint32(aE7)+uint32(_consts[824])))
	b77 = m.Env.PyDict_SetItem(m, Z, b75, b76)
	a = m.M
	if b77 < 0 {
		goto p
	}
	aE8 = m.G1
	b78 = *(*int32)(unsafe.Add(a, uint32(aE8)+uint32(_consts[295])))
	b79 = *(*int32)(unsafe.Add(a, uint32(aE8)+uint32(_consts[825])))
	b8a = m.Env.PyDict_SetItem(m, Z, b78, b79)
	a = m.M
	if b8a < 0 {
		goto p
	}
	aE9 = m.G1
	b8b = *(*int32)(unsafe.Add(a, uint32(aE9)+uint32(_consts[296])))
	b8c = *(*int32)(unsafe.Add(a, uint32(aE9)+uint32(_consts[826])))
	b8d = m.Env.PyDict_SetItem(m, Z, b8b, b8c)
	a = m.M
	if b8d < 0 {
		goto p
	}
	aFa = m.G1
	b8e = *(*int32)(unsafe.Add(a, uint32(aFa)+uint32(_consts[297])))
	b8f = *(*int32)(unsafe.Add(a, uint32(aFa)+uint32(_consts[827])))
	b8g = m.Env.PyDict_SetItem(m, Z, b8e, b8f)
	a = m.M
	if b8g < 0 {
		goto p
	}
	aFb = m.G1
	b8h = *(*int32)(unsafe.Add(a, uint32(aFb)+uint32(_consts[298])))
	b8i = *(*int32)(unsafe.Add(a, uint32(aFb)+uint32(_consts[828])))
	b8j = m.Env.PyDict_SetItem(m, Z, b8h, b8i)
	a = m.M
	if b8j < 0 {
		goto p
	}
	aFc = m.G1
	b8k = *(*int32)(unsafe.Add(a, uint32(aFc)+uint32(_consts[390])))
	b8l = *(*int32)(unsafe.Add(a, uint32(aFc)+uint32(_consts[829])))
	b8m = m.Env.PyDict_SetItem(m, Z, b8k, b8l)
	a = m.M
	if b8m < 0 {
		goto p
	}
	aFd = m.G1
	b8n = *(*int32)(unsafe.Add(a, uint32(aFd)+uint32(_consts[290])))
	b8o = *(*int32)(unsafe.Add(a, uint32(aFd)+uint32(_consts[830])))
	b8p = m.Env.PyDict_SetItem(m, Z, b8n, b8o)
	a = m.M
	if b8p < 0 {
		goto p
	}
	aFe = m.G1
	b8q = *(*int32)(unsafe.Add(a, uint32(aFe)+uint32(_consts[318])))
	b8r = *(*int32)(unsafe.Add(a, uint32(aFe)+uint32(_consts[831])))
	b8s = m.Env.PyDict_SetItem(m, Z, b8q, b8r)
	a = m.M
	if b8s < 0 {
		goto p
	}
	aFf = m.G1
	b8t = *(*int32)(unsafe.Add(a, uint32(aFf)+uint32(_consts[391])))
	b8u = *(*int32)(unsafe.Add(a, uint32(aFf)+uint32(_consts[832])))
	b8v = m.Env.PyDict_SetItem(m, Z, b8t, b8u)
	a = m.M
	if b8v < 0 {
		goto p
	}
	aFg = m.G1
	b8w = *(*int32)(unsafe.Add(a, uint32(aFg)+uint32(_consts[393])))
	b8x = *(*int32)(unsafe.Add(a, uint32(aFg)+uint32(_consts[833])))
	b8y = m.Env.PyDict_SetItem(m, Z, b8w, b8x)
	a = m.M
	if b8y < 0 {
		goto p
	}
	aFh = m.G1
	b8z = *(*int32)(unsafe.Add(a, uint32(aFh)+uint32(_consts[395])))
	b8A = *(*int32)(unsafe.Add(a, uint32(aFh)+uint32(_consts[721])))
	b8B = m.Env.PyDict_SetItem(m, Z, b8z, b8A)
	a = m.M
	if b8B < 0 {
		goto p
	}
	aFi = m.G1
	b8C = *(*int32)(unsafe.Add(a, uint32(aFi)+uint32(_consts[397])))
	b8D = *(*int32)(unsafe.Add(a, uint32(aFi)+uint32(_consts[723])))
	b8E = m.Env.PyDict_SetItem(m, Z, b8C, b8D)
	a = m.M
	if b8E < 0 {
		goto p
	}
	aFj = m.G1
	b8F = *(*int32)(unsafe.Add(a, uint32(aFj)+uint32(_consts[306])))
	b8G = *(*int32)(unsafe.Add(a, uint32(aFj)+uint32(_consts[724])))
	b8H = m.Env.PyDict_SetItem(m, Z, b8F, b8G)
	a = m.M
	if b8H < 0 {
		goto p
	}
	aFk = m.G1
	b8I = *(*int32)(unsafe.Add(a, uint32(aFk)+uint32(_consts[192])))
	b8J = *(*int32)(unsafe.Add(a, uint32(aFk)+uint32(_consts[780])))
	b8K = m.Env.PyDict_SetItem(m, Z, b8I, b8J)
	a = m.M
	if b8K < 0 {
		goto p
	}
	yM = m.G1
	HR = 0
	b8L = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[834])))
	b8M = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[189])))
	b8N = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[1])))
	b8O = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[835])))
	bj = Fn6209(m, yM+799264, HR, b8L, HR, b8M, b8N, b8O)
	a = m.M
	if bj == HR {
		goto p
	}
	b8P = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bj)
	a = m.M
	b8Q = m.G1
	b8R = *(*int32)(unsafe.Add(a, uint32(b8Q)+uint32(_consts[793])))
	aFl = m.Env.PyObject_CallObject(m, b8R, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+56)) = aFl
	if aFl == 0 {
		sr = 3916
		goto aJ
	}
	b8S = m.G1
	b8T = *(*int32)(unsafe.Add(a, uint32(b8S)+uint32(_consts[93])))
	yN = Fn6204(m, b8T)
	a = m.M
	if yN == 0 {
		sr = 3962
		goto aJ
	}
	b8U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b8U
	aFm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aFm
	aFn = Fn6211(m, yN, b+52, -2147483647, aFm)
	a = m.M
	aFo = *(*int32)(unsafe.Add(a, uint32(yN)))
	if 1073741823 < aFo {
		goto qn
	}
	aFp = aFo + -1
	*(*int32)(unsafe.Add(a, uint32(yN))) = aFp
	if aFp != 0 {
		goto qn
	}
	m.Env.X_Py_Dealloc(m, yN)
	a = m.M
qn:
	if aFn == 0 {
		sr = 3962
		goto aJ
	}
	b8V = *(*int32)(unsafe.Add(a, uint32(bj)+56))
	*(*int32)(unsafe.Add(a, uint32(b8V)+8)) = aFn
	b8W = m.G1
	b8X = *(*int32)(unsafe.Add(a, uint32(b8W)+uint32(_consts[93])))
	r4 = Fn6204(m, b8X)
	a = m.M
	if r4 == 0 {
		sr = 4195
		goto aJ
	}
	b8Y = m.G1
	b8Z = *(*int32)(unsafe.Add(a, uint32(b8Y)+uint32(_consts[163])))
	yO = Fn6204(m, b8Z)
	a = m.M
	if yO == 0 {
		HS = 0
		di = 4195
		dj = HS
		dk = HS
		dl = Z
		dm = HS
		dn = bj
		do = r4
		goto T
	}
	aFq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aFq
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = yO
	aFr = Fn6211(m, r4, b+52, -2147483647, aFq)
	a = m.M
	aFs = *(*int32)(unsafe.Add(a, uint32(yO)))
	if 1073741823 < aFs {
		goto qo
	}
	aFt = aFs + -1
	*(*int32)(unsafe.Add(a, uint32(yO))) = aFt
	if aFt != 0 {
		goto qo
	}
	m.Env.X_Py_Dealloc(m, yO)
	a = m.M
qo:
	aFu = *(*int32)(unsafe.Add(a, uint32(r4)))
	if 1073741823 < aFu {
		goto qp
	}
	aFv = aFu + -1
	*(*int32)(unsafe.Add(a, uint32(r4))) = aFv
	if aFv != 0 {
		goto qp
	}
	m.Env.X_Py_Dealloc(m, r4)
	a = m.M
qp:
	if aFr == 0 {
		sr = 4195
		goto aJ
	}
	b80 = *(*int32)(unsafe.Add(a, uint32(bj)+56))
	*(*int32)(unsafe.Add(a, uint32(b80)+12)) = aFr
	b81 = m.G1
	b82 = *(*int32)(unsafe.Add(a, uint32(b81)+uint32(_consts[93])))
	r5 = Fn6204(m, b82)
	a = m.M
	if r5 == 0 {
		sr = 4246
		goto aJ
	}
	b83 = m.G1
	b84 = *(*int32)(unsafe.Add(a, uint32(b83)+uint32(_consts[138])))
	yP = Fn6204(m, b84)
	a = m.M
	if yP == 0 {
		aMr = 4246
		aMs = r5
		goto hv
	}
	aFw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aFw
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = yP
	aFx = Fn6211(m, r5, b+52, -2147483647, aFw)
	a = m.M
	aFy = *(*int32)(unsafe.Add(a, uint32(yP)))
	if 1073741823 < aFy {
		goto qq
	}
	aFz = aFy + -1
	*(*int32)(unsafe.Add(a, uint32(yP))) = aFz
	if aFz != 0 {
		goto qq
	}
	m.Env.X_Py_Dealloc(m, yP)
	a = m.M
qq:
	aFA = *(*int32)(unsafe.Add(a, uint32(r5)))
	if 1073741823 < aFA {
		goto qr
	}
	aFB = aFA + -1
	*(*int32)(unsafe.Add(a, uint32(r5))) = aFB
	if aFB != 0 {
		goto qr
	}
	m.Env.X_Py_Dealloc(m, r5)
	a = m.M
qr:
	if aFx == 0 {
		aFC = 0
		am = 4246
		an = aFC
		ao = Z
		ap = aFC
		aq = bj
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(bj)+76)) = Z
	b85 = *(*int32)(unsafe.Add(a, uint32(bj)+56))
	*(*int32)(unsafe.Add(a, uint32(b85)+16)) = aFx
	b86 = m.G2
	*(*int32)(unsafe.Add(a, uint32(bj)+72)) = b86 + 3352
	yQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < yQ {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = yQ + 1
	if yQ == 1073741823 {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = yQ
	if yQ != 0 {
		goto e9
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
e9:
	b87 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	b88 = m.G9
	b89 = m.G1
	aFD = *(*int32)(unsafe.Add(a, uint32(b89)+uint32(_consts[836])))
	if b87 != b88 {
		goto Cb
	}
	b9a = m.Env.PyDict_SetItem(m, B, aFD, bj)
	a = m.M
	aFE = b9a
Cc:
	if 0 <= aFE {
		goto Cd
	}
	aFF = 0
	aM = aFF
	aN = 3916
	aO = 1
	aP = bj
	aQ = aFF
	goto B
Cb:
	b9b = m.Env.PyObject_SetItem(m, B, aFD, bj)
	a = m.M
	aFE = b9b
	goto Cc
Cd:
	aFG = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < aFG {
		goto qs
	}
	aFH = aFG + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = aFH
	if aFH != 0 {
		goto qs
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
qs:
	W = m.Env.X_PyDict_NewPresized(m, int32(26))
	a = m.M
	if W == 0 {
		ag = 4319
		ah = 1
		goto j
	}
	aFI = m.G1
	b9c = *(*int32)(unsafe.Add(a, uint32(aFI)+uint32(_consts[320])))
	b9d = *(*int32)(unsafe.Add(a, uint32(aFI)+uint32(_consts[812])))
	b9e = m.Env.PyDict_SetItem(m, W, b9c, b9d)
	a = m.M
	if b9e < 0 {
		goto U
	}
	aFJ = m.G1
	b9f = *(*int32)(unsafe.Add(a, uint32(aFJ)+uint32(_consts[386])))
	b9g = *(*int32)(unsafe.Add(a, uint32(aFJ)+uint32(_consts[813])))
	b9h = m.Env.PyDict_SetItem(m, W, b9f, b9g)
	a = m.M
	if b9h < 0 {
		goto U
	}
	aFK = m.G1
	b9i = *(*int32)(unsafe.Add(a, uint32(aFK)+uint32(_consts[284])))
	b9j = *(*int32)(unsafe.Add(a, uint32(aFK)+uint32(_consts[814])))
	b9k = m.Env.PyDict_SetItem(m, W, b9i, b9j)
	a = m.M
	if b9k < 0 {
		goto U
	}
	aFL = m.G1
	b9l = *(*int32)(unsafe.Add(a, uint32(aFL)+uint32(_consts[398])))
	b9m = *(*int32)(unsafe.Add(a, uint32(aFL)+uint32(_consts[815])))
	b9n = m.Env.PyDict_SetItem(m, W, b9l, b9m)
	a = m.M
	if b9n < 0 {
		goto U
	}
	aFM = m.G1
	b9o = *(*int32)(unsafe.Add(a, uint32(aFM)+uint32(_consts[319])))
	b9p = *(*int32)(unsafe.Add(a, uint32(aFM)+uint32(_consts[816])))
	b9q = m.Env.PyDict_SetItem(m, W, b9o, b9p)
	a = m.M
	if b9q < 0 {
		goto U
	}
	aFN = m.G1
	b9r = *(*int32)(unsafe.Add(a, uint32(aFN)+uint32(_consts[387])))
	b9s = *(*int32)(unsafe.Add(a, uint32(aFN)+uint32(_consts[817])))
	b9t = m.Env.PyDict_SetItem(m, W, b9r, b9s)
	a = m.M
	if b9t < 0 {
		goto U
	}
	aFO = m.G1
	b9u = *(*int32)(unsafe.Add(a, uint32(aFO)+uint32(_consts[409])))
	b9v = *(*int32)(unsafe.Add(a, uint32(aFO)+uint32(_consts[818])))
	b9w = m.Env.PyDict_SetItem(m, W, b9u, b9v)
	a = m.M
	if b9w < 0 {
		goto U
	}
	aFP = m.G1
	b9x = *(*int32)(unsafe.Add(a, uint32(aFP)+uint32(_consts[388])))
	b9y = *(*int32)(unsafe.Add(a, uint32(aFP)+uint32(_consts[819])))
	b9z = m.Env.PyDict_SetItem(m, W, b9x, b9y)
	a = m.M
	if b9z < 0 {
		goto U
	}
	aFQ = m.G1
	b9A = *(*int32)(unsafe.Add(a, uint32(aFQ)+uint32(_consts[400])))
	b9B = *(*int32)(unsafe.Add(a, uint32(aFQ)+uint32(_consts[820])))
	b9C = m.Env.PyDict_SetItem(m, W, b9A, b9B)
	a = m.M
	if b9C < 0 {
		goto U
	}
	aFR = m.G1
	b9D = *(*int32)(unsafe.Add(a, uint32(aFR)+uint32(_consts[186])))
	b9E = *(*int32)(unsafe.Add(a, uint32(aFR)+uint32(_consts[821])))
	b9F = m.Env.PyDict_SetItem(m, W, b9D, b9E)
	a = m.M
	if b9F < 0 {
		goto U
	}
	aFS = m.G1
	b9G = *(*int32)(unsafe.Add(a, uint32(aFS)+uint32(_consts[389])))
	b9H = *(*int32)(unsafe.Add(a, uint32(aFS)+uint32(_consts[822])))
	b9I = m.Env.PyDict_SetItem(m, W, b9G, b9H)
	a = m.M
	if b9I < 0 {
		goto U
	}
	aFT = m.G1
	b9J = *(*int32)(unsafe.Add(a, uint32(aFT)+uint32(_consts[293])))
	b9K = *(*int32)(unsafe.Add(a, uint32(aFT)+uint32(_consts[823])))
	b9L = m.Env.PyDict_SetItem(m, W, b9J, b9K)
	a = m.M
	if b9L < 0 {
		goto H
	}
	aFU = m.G1
	b9M = *(*int32)(unsafe.Add(a, uint32(aFU)+uint32(_consts[294])))
	b9N = *(*int32)(unsafe.Add(a, uint32(aFU)+uint32(_consts[824])))
	b9O = m.Env.PyDict_SetItem(m, W, b9M, b9N)
	a = m.M
	if b9O < 0 {
		goto H
	}
	aFV = m.G1
	b9P = *(*int32)(unsafe.Add(a, uint32(aFV)+uint32(_consts[295])))
	b9Q = *(*int32)(unsafe.Add(a, uint32(aFV)+uint32(_consts[825])))
	b9R = m.Env.PyDict_SetItem(m, W, b9P, b9Q)
	a = m.M
	if b9R < 0 {
		goto H
	}
	aFW = m.G1
	b9S = *(*int32)(unsafe.Add(a, uint32(aFW)+uint32(_consts[296])))
	b9T = *(*int32)(unsafe.Add(a, uint32(aFW)+uint32(_consts[826])))
	b9U = m.Env.PyDict_SetItem(m, W, b9S, b9T)
	a = m.M
	if b9U < 0 {
		goto H
	}
	aFX = m.G1
	b9V = *(*int32)(unsafe.Add(a, uint32(aFX)+uint32(_consts[297])))
	b9W = *(*int32)(unsafe.Add(a, uint32(aFX)+uint32(_consts[827])))
	b9X = m.Env.PyDict_SetItem(m, W, b9V, b9W)
	a = m.M
	if b9X < 0 {
		goto H
	}
	aFY = m.G1
	b9Y = *(*int32)(unsafe.Add(a, uint32(aFY)+uint32(_consts[298])))
	b9Z = *(*int32)(unsafe.Add(a, uint32(aFY)+uint32(_consts[828])))
	b90 = m.Env.PyDict_SetItem(m, W, b9Y, b9Z)
	a = m.M
	if b90 < 0 {
		goto H
	}
	aFZ = m.G1
	b91 = *(*int32)(unsafe.Add(a, uint32(aFZ)+uint32(_consts[390])))
	b92 = *(*int32)(unsafe.Add(a, uint32(aFZ)+uint32(_consts[829])))
	b93 = m.Env.PyDict_SetItem(m, W, b91, b92)
	a = m.M
	if b93 < 0 {
		goto H
	}
	aF0 = m.G1
	b94 = *(*int32)(unsafe.Add(a, uint32(aF0)+uint32(_consts[290])))
	b95 = *(*int32)(unsafe.Add(a, uint32(aF0)+uint32(_consts[830])))
	b96 = m.Env.PyDict_SetItem(m, W, b94, b95)
	a = m.M
	if b96 < 0 {
		goto H
	}
	aF1 = m.G1
	b97 = *(*int32)(unsafe.Add(a, uint32(aF1)+uint32(_consts[318])))
	b98 = *(*int32)(unsafe.Add(a, uint32(aF1)+uint32(_consts[831])))
	b99 = m.Env.PyDict_SetItem(m, W, b97, b98)
	a = m.M
	if b99 < 0 {
		goto H
	}
	aF2 = m.G1
	caa = *(*int32)(unsafe.Add(a, uint32(aF2)+uint32(_consts[391])))
	cab = *(*int32)(unsafe.Add(a, uint32(aF2)+uint32(_consts[832])))
	cac = m.Env.PyDict_SetItem(m, W, caa, cab)
	a = m.M
	if cac < 0 {
		goto H
	}
	aF3 = m.G1
	cad = *(*int32)(unsafe.Add(a, uint32(aF3)+uint32(_consts[393])))
	cae = *(*int32)(unsafe.Add(a, uint32(aF3)+uint32(_consts[833])))
	caf = m.Env.PyDict_SetItem(m, W, cad, cae)
	a = m.M
	if caf < 0 {
		goto H
	}
	aF4 = m.G1
	cag = *(*int32)(unsafe.Add(a, uint32(aF4)+uint32(_consts[395])))
	cah = *(*int32)(unsafe.Add(a, uint32(aF4)+uint32(_consts[721])))
	cai = m.Env.PyDict_SetItem(m, W, cag, cah)
	a = m.M
	if cai < 0 {
		goto H
	}
	aF5 = m.G1
	caj = *(*int32)(unsafe.Add(a, uint32(aF5)+uint32(_consts[397])))
	cak = *(*int32)(unsafe.Add(a, uint32(aF5)+uint32(_consts[723])))
	cal = m.Env.PyDict_SetItem(m, W, caj, cak)
	a = m.M
	if cal < 0 {
		goto H
	}
	aF6 = m.G1
	cam = *(*int32)(unsafe.Add(a, uint32(aF6)+uint32(_consts[306])))
	can = *(*int32)(unsafe.Add(a, uint32(aF6)+uint32(_consts[724])))
	cao = m.Env.PyDict_SetItem(m, W, cam, can)
	a = m.M
	if cao < 0 {
		goto H
	}
	aF7 = m.G1
	caq = *(*int32)(unsafe.Add(a, uint32(aF7)+uint32(_consts[192])))
	car = *(*int32)(unsafe.Add(a, uint32(aF7)+uint32(_consts[780])))
	cas = m.Env.PyDict_SetItem(m, W, caq, car)
	a = m.M
	if cas < 0 {
		goto H
	}
	yR = m.G1
	HT = 0
	cat = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[837])))
	cau = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[189])))
	cav = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[1])))
	caw = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[838])))
	bk = Fn6209(m, yR+799280, HT, cat, HT, cau, cav, caw)
	a = m.M
	if bk == HT {
		goto H
	}
	cax = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bk)
	a = m.M
	cay = m.G1
	caz = *(*int32)(unsafe.Add(a, uint32(cay)+uint32(_consts[793])))
	aF8 = m.Env.PyObject_CallObject(m, caz, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+56)) = aF8
	if aF8 == 0 {
		sq = 4319
		goto aK
	}
	caA = m.G1
	caB = *(*int32)(unsafe.Add(a, uint32(caA)+uint32(_consts[93])))
	yS = Fn6204(m, caB)
	a = m.M
	if yS == 0 {
		sq = 4365
		goto aK
	}
	caC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = caC
	aF9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aF9
	aGa = Fn6211(m, yS, b+52, -2147483647, aF9)
	a = m.M
	aGb = *(*int32)(unsafe.Add(a, uint32(yS)))
	if 1073741823 < aGb {
		goto qt
	}
	aGc = aGb + -1
	*(*int32)(unsafe.Add(a, uint32(yS))) = aGc
	if aGc != 0 {
		goto qt
	}
	m.Env.X_Py_Dealloc(m, yS)
	a = m.M
qt:
	if aGa == 0 {
		sq = 4365
		goto aK
	}
	caD = *(*int32)(unsafe.Add(a, uint32(bk)+56))
	*(*int32)(unsafe.Add(a, uint32(caD)+8)) = aGa
	caE = m.G1
	caF = *(*int32)(unsafe.Add(a, uint32(caE)+uint32(_consts[93])))
	r6 = Fn6204(m, caF)
	a = m.M
	if r6 == 0 {
		sq = 4598
		goto aK
	}
	caG = m.G1
	caH = *(*int32)(unsafe.Add(a, uint32(caG)+uint32(_consts[163])))
	yT = Fn6204(m, caH)
	a = m.M
	if yT == 0 {
		aMn = 4598
		aMo = r6
		goto hw
	}
	aGd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aGd
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = yT
	aGe = Fn6211(m, r6, b+52, -2147483647, aGd)
	a = m.M
	aGf = *(*int32)(unsafe.Add(a, uint32(yT)))
	if 1073741823 < aGf {
		goto qu
	}
	aGg = aGf + -1
	*(*int32)(unsafe.Add(a, uint32(yT))) = aGg
	if aGg != 0 {
		goto qu
	}
	m.Env.X_Py_Dealloc(m, yT)
	a = m.M
qu:
	aGh = *(*int32)(unsafe.Add(a, uint32(r6)))
	if 1073741823 < aGh {
		goto qv
	}
	aGi = aGh + -1
	*(*int32)(unsafe.Add(a, uint32(r6))) = aGi
	if aGi != 0 {
		goto qv
	}
	m.Env.X_Py_Dealloc(m, r6)
	a = m.M
qv:
	if aGe == 0 {
		sq = 4598
		goto aK
	}
	caI = *(*int32)(unsafe.Add(a, uint32(bk)+56))
	*(*int32)(unsafe.Add(a, uint32(caI)+12)) = aGe
	caJ = m.G1
	caK = *(*int32)(unsafe.Add(a, uint32(caJ)+uint32(_consts[93])))
	r7 = Fn6204(m, caK)
	a = m.M
	if r7 == 0 {
		sq = 4649
		goto aK
	}
	caL = m.G1
	caM = *(*int32)(unsafe.Add(a, uint32(caL)+uint32(_consts[138])))
	yU = Fn6204(m, caM)
	a = m.M
	if yU == 0 {
		HU = 0
		di = 4649
		dj = HU
		dk = HU
		dl = bk
		dm = HU
		dn = W
		do = r7
		goto T
	}
	aGj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aGj
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = yU
	aGk = Fn6211(m, r7, b+52, -2147483647, aGj)
	a = m.M
	aGl = *(*int32)(unsafe.Add(a, uint32(yU)))
	if 1073741823 < aGl {
		goto qw
	}
	aGm = aGl + -1
	*(*int32)(unsafe.Add(a, uint32(yU))) = aGm
	if aGm != 0 {
		goto qw
	}
	m.Env.X_Py_Dealloc(m, yU)
	a = m.M
qw:
	aGn = *(*int32)(unsafe.Add(a, uint32(r7)))
	if 1073741823 < aGn {
		goto qx
	}
	aGo = aGn + -1
	*(*int32)(unsafe.Add(a, uint32(r7))) = aGo
	if aGo != 0 {
		goto qx
	}
	m.Env.X_Py_Dealloc(m, r7)
	a = m.M
qx:
	if aGk == 0 {
		aGp = 0
		am = 4649
		an = aGp
		ao = bk
		ap = aGp
		aq = W
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(bk)+76)) = W
	caN = *(*int32)(unsafe.Add(a, uint32(bk)+56))
	*(*int32)(unsafe.Add(a, uint32(caN)+16)) = aGk
	caO = m.G2
	*(*int32)(unsafe.Add(a, uint32(bk)+72)) = caO + 3353
	yV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < yV {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = yV + 1
	if yV == 1073741823 {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = yV
	if yV != 0 {
		goto fa
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
fa:
	caP = *(*int32)(unsafe.Add(a, uint32(B)+4))
	caQ = m.G9
	caR = m.G1
	aGq = *(*int32)(unsafe.Add(a, uint32(caR)+uint32(_consts[839])))
	if caP != caQ {
		goto Ce
	}
	caS = m.Env.PyDict_SetItem(m, B, aGq, bk)
	a = m.M
	aGr = caS
Cf:
	if 0 <= aGr {
		goto Cg
	}
	S = 4319
	T = bk
	goto e
Ce:
	caT = m.Env.PyObject_SetItem(m, B, aGq, bk)
	a = m.M
	aGr = caT
	goto Cf
Cg:
	aGs = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < aGs {
		goto qy
	}
	aGt = aGs + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = aGt
	if aGt != 0 {
		goto qy
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
qy:
	aa = m.Env.X_PyDict_NewPresized(m, int32(26))
	a = m.M
	if aa == 0 {
		ag = 4727
		ah = 1
		goto j
	}
	aGu = m.G1
	caU = *(*int32)(unsafe.Add(a, uint32(aGu)+uint32(_consts[320])))
	caV = *(*int32)(unsafe.Add(a, uint32(aGu)+uint32(_consts[812])))
	caW = m.Env.PyDict_SetItem(m, aa, caU, caV)
	a = m.M
	if caW < 0 {
		goto q
	}
	aGv = m.G1
	caX = *(*int32)(unsafe.Add(a, uint32(aGv)+uint32(_consts[386])))
	caY = *(*int32)(unsafe.Add(a, uint32(aGv)+uint32(_consts[813])))
	caZ = m.Env.PyDict_SetItem(m, aa, caX, caY)
	a = m.M
	if caZ < 0 {
		goto q
	}
	aGw = m.G1
	ca0 = *(*int32)(unsafe.Add(a, uint32(aGw)+uint32(_consts[284])))
	ca1 = *(*int32)(unsafe.Add(a, uint32(aGw)+uint32(_consts[814])))
	ca2 = m.Env.PyDict_SetItem(m, aa, ca0, ca1)
	a = m.M
	if ca2 < 0 {
		goto q
	}
	aGx = m.G1
	ca3 = *(*int32)(unsafe.Add(a, uint32(aGx)+uint32(_consts[398])))
	ca4 = *(*int32)(unsafe.Add(a, uint32(aGx)+uint32(_consts[815])))
	ca5 = m.Env.PyDict_SetItem(m, aa, ca3, ca4)
	a = m.M
	if ca5 < 0 {
		goto q
	}
	aGy = m.G1
	ca6 = *(*int32)(unsafe.Add(a, uint32(aGy)+uint32(_consts[319])))
	ca7 = *(*int32)(unsafe.Add(a, uint32(aGy)+uint32(_consts[816])))
	ca8 = m.Env.PyDict_SetItem(m, aa, ca6, ca7)
	a = m.M
	if ca8 < 0 {
		goto q
	}
	aGz = m.G1
	ca9 = *(*int32)(unsafe.Add(a, uint32(aGz)+uint32(_consts[387])))
	cba = *(*int32)(unsafe.Add(a, uint32(aGz)+uint32(_consts[817])))
	cbb = m.Env.PyDict_SetItem(m, aa, ca9, cba)
	a = m.M
	if cbb < 0 {
		goto q
	}
	aGA = m.G1
	cbc = *(*int32)(unsafe.Add(a, uint32(aGA)+uint32(_consts[409])))
	cbd = *(*int32)(unsafe.Add(a, uint32(aGA)+uint32(_consts[818])))
	cbe = m.Env.PyDict_SetItem(m, aa, cbc, cbd)
	a = m.M
	if cbe < 0 {
		goto q
	}
	aGB = m.G1
	cbf = *(*int32)(unsafe.Add(a, uint32(aGB)+uint32(_consts[388])))
	cbg = *(*int32)(unsafe.Add(a, uint32(aGB)+uint32(_consts[819])))
	cbh = m.Env.PyDict_SetItem(m, aa, cbf, cbg)
	a = m.M
	if cbh < 0 {
		goto q
	}
	aGC = m.G1
	cbi = *(*int32)(unsafe.Add(a, uint32(aGC)+uint32(_consts[400])))
	cbj = *(*int32)(unsafe.Add(a, uint32(aGC)+uint32(_consts[820])))
	cbk = m.Env.PyDict_SetItem(m, aa, cbi, cbj)
	a = m.M
	if cbk < 0 {
		goto q
	}
	aGD = m.G1
	cbl = *(*int32)(unsafe.Add(a, uint32(aGD)+uint32(_consts[186])))
	cbm = *(*int32)(unsafe.Add(a, uint32(aGD)+uint32(_consts[821])))
	cbn = m.Env.PyDict_SetItem(m, aa, cbl, cbm)
	a = m.M
	if cbn < 0 {
		goto q
	}
	aGE = m.G1
	cbo = *(*int32)(unsafe.Add(a, uint32(aGE)+uint32(_consts[389])))
	cbp = *(*int32)(unsafe.Add(a, uint32(aGE)+uint32(_consts[822])))
	cbq = m.Env.PyDict_SetItem(m, aa, cbo, cbp)
	a = m.M
	if cbq < 0 {
		goto q
	}
	aGF = m.G1
	cbr = *(*int32)(unsafe.Add(a, uint32(aGF)+uint32(_consts[293])))
	cbs = *(*int32)(unsafe.Add(a, uint32(aGF)+uint32(_consts[823])))
	cbt = m.Env.PyDict_SetItem(m, aa, cbr, cbs)
	a = m.M
	if cbt < 0 {
		goto q
	}
	aGG = m.G1
	cbu = *(*int32)(unsafe.Add(a, uint32(aGG)+uint32(_consts[294])))
	cbv = *(*int32)(unsafe.Add(a, uint32(aGG)+uint32(_consts[824])))
	cbw = m.Env.PyDict_SetItem(m, aa, cbu, cbv)
	a = m.M
	if cbw < 0 {
		goto q
	}
	aGH = m.G1
	cbx = *(*int32)(unsafe.Add(a, uint32(aGH)+uint32(_consts[295])))
	cby = *(*int32)(unsafe.Add(a, uint32(aGH)+uint32(_consts[825])))
	cbz = m.Env.PyDict_SetItem(m, aa, cbx, cby)
	a = m.M
	if cbz < 0 {
		goto q
	}
	aGI = m.G1
	cbA = *(*int32)(unsafe.Add(a, uint32(aGI)+uint32(_consts[296])))
	cbB = *(*int32)(unsafe.Add(a, uint32(aGI)+uint32(_consts[826])))
	cbC = m.Env.PyDict_SetItem(m, aa, cbA, cbB)
	a = m.M
	if cbC < 0 {
		goto q
	}
	aGJ = m.G1
	cbD = *(*int32)(unsafe.Add(a, uint32(aGJ)+uint32(_consts[297])))
	cbE = *(*int32)(unsafe.Add(a, uint32(aGJ)+uint32(_consts[827])))
	cbF = m.Env.PyDict_SetItem(m, aa, cbD, cbE)
	a = m.M
	if cbF < 0 {
		goto q
	}
	aGK = m.G1
	cbG = *(*int32)(unsafe.Add(a, uint32(aGK)+uint32(_consts[298])))
	cbH = *(*int32)(unsafe.Add(a, uint32(aGK)+uint32(_consts[828])))
	cbI = m.Env.PyDict_SetItem(m, aa, cbG, cbH)
	a = m.M
	if cbI < 0 {
		goto q
	}
	aGL = m.G1
	cbJ = *(*int32)(unsafe.Add(a, uint32(aGL)+uint32(_consts[390])))
	cbK = *(*int32)(unsafe.Add(a, uint32(aGL)+uint32(_consts[829])))
	cbL = m.Env.PyDict_SetItem(m, aa, cbJ, cbK)
	a = m.M
	if cbL < 0 {
		goto q
	}
	aGM = m.G1
	cbM = *(*int32)(unsafe.Add(a, uint32(aGM)+uint32(_consts[290])))
	cbN = *(*int32)(unsafe.Add(a, uint32(aGM)+uint32(_consts[830])))
	cbO = m.Env.PyDict_SetItem(m, aa, cbM, cbN)
	a = m.M
	if cbO < 0 {
		goto q
	}
	aGN = m.G1
	cbP = *(*int32)(unsafe.Add(a, uint32(aGN)+uint32(_consts[318])))
	cbQ = *(*int32)(unsafe.Add(a, uint32(aGN)+uint32(_consts[831])))
	cbR = m.Env.PyDict_SetItem(m, aa, cbP, cbQ)
	a = m.M
	if cbR < 0 {
		goto q
	}
	aGO = m.G1
	cbS = *(*int32)(unsafe.Add(a, uint32(aGO)+uint32(_consts[391])))
	cbT = *(*int32)(unsafe.Add(a, uint32(aGO)+uint32(_consts[832])))
	cbU = m.Env.PyDict_SetItem(m, aa, cbS, cbT)
	a = m.M
	if cbU < 0 {
		goto q
	}
	aGP = m.G1
	cbV = *(*int32)(unsafe.Add(a, uint32(aGP)+uint32(_consts[393])))
	cbW = *(*int32)(unsafe.Add(a, uint32(aGP)+uint32(_consts[833])))
	cbX = m.Env.PyDict_SetItem(m, aa, cbV, cbW)
	a = m.M
	if cbX < 0 {
		goto q
	}
	aGQ = m.G1
	cbY = *(*int32)(unsafe.Add(a, uint32(aGQ)+uint32(_consts[395])))
	cbZ = *(*int32)(unsafe.Add(a, uint32(aGQ)+uint32(_consts[721])))
	cb0 = m.Env.PyDict_SetItem(m, aa, cbY, cbZ)
	a = m.M
	if cb0 < 0 {
		goto q
	}
	aGR = m.G1
	cb1 = *(*int32)(unsafe.Add(a, uint32(aGR)+uint32(_consts[397])))
	cb2 = *(*int32)(unsafe.Add(a, uint32(aGR)+uint32(_consts[723])))
	cb3 = m.Env.PyDict_SetItem(m, aa, cb1, cb2)
	a = m.M
	if cb3 < 0 {
		goto q
	}
	aGS = m.G1
	cb4 = *(*int32)(unsafe.Add(a, uint32(aGS)+uint32(_consts[306])))
	cb5 = *(*int32)(unsafe.Add(a, uint32(aGS)+uint32(_consts[724])))
	cb6 = m.Env.PyDict_SetItem(m, aa, cb4, cb5)
	a = m.M
	if cb6 < 0 {
		goto q
	}
	aGT = m.G1
	cb7 = *(*int32)(unsafe.Add(a, uint32(aGT)+uint32(_consts[192])))
	cb8 = *(*int32)(unsafe.Add(a, uint32(aGT)+uint32(_consts[780])))
	cb9 = m.Env.PyDict_SetItem(m, aa, cb7, cb8)
	a = m.M
	if cb9 < 0 {
		goto q
	}
	yW = m.G1
	HV = 0
	cca = *(*int32)(unsafe.Add(a, uint32(yW)+uint32(_consts[840])))
	ccb = *(*int32)(unsafe.Add(a, uint32(yW)+uint32(_consts[189])))
	ccc = *(*int32)(unsafe.Add(a, uint32(yW)+uint32(_consts[1])))
	ccd = *(*int32)(unsafe.Add(a, uint32(yW)+uint32(_consts[841])))
	bl = Fn6209(m, yW+799296, HV, cca, HV, ccb, ccc, ccd)
	a = m.M
	if bl == HV {
		goto q
	}
	cce = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bl)
	a = m.M
	ccf = m.G1
	ccg = *(*int32)(unsafe.Add(a, uint32(ccf)+uint32(_consts[793])))
	aGU = m.Env.PyObject_CallObject(m, ccg, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+56)) = aGU
	if aGU == 0 {
		sp = 4727
		goto aL
	}
	cch = m.G1
	cci = *(*int32)(unsafe.Add(a, uint32(cch)+uint32(_consts[93])))
	yX = Fn6204(m, cci)
	a = m.M
	if yX == 0 {
		sp = 4773
		goto aL
	}
	ccj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ccj
	aGV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aGV
	aGW = Fn6211(m, yX, b+52, -2147483647, aGV)
	a = m.M
	aGX = *(*int32)(unsafe.Add(a, uint32(yX)))
	if 1073741823 < aGX {
		goto qz
	}
	aGY = aGX + -1
	*(*int32)(unsafe.Add(a, uint32(yX))) = aGY
	if aGY != 0 {
		goto qz
	}
	m.Env.X_Py_Dealloc(m, yX)
	a = m.M
qz:
	if aGW == 0 {
		sp = 4773
		goto aL
	}
	cck = *(*int32)(unsafe.Add(a, uint32(bl)+56))
	*(*int32)(unsafe.Add(a, uint32(cck)+8)) = aGW
	ccl = m.G1
	ccm = *(*int32)(unsafe.Add(a, uint32(ccl)+uint32(_consts[93])))
	r8 = Fn6204(m, ccm)
	a = m.M
	if r8 == 0 {
		sp = 5006
		goto aL
	}
	ccn = m.G1
	cco = *(*int32)(unsafe.Add(a, uint32(ccn)+uint32(_consts[163])))
	yY = Fn6204(m, cco)
	a = m.M
	if yY == 0 {
		HW = 0
		di = 5006
		dj = HW
		dk = HW
		dl = aa
		dm = HW
		dn = bl
		do = r8
		goto T
	}
	aGZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aGZ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = yY
	aG0 = Fn6211(m, r8, b+52, -2147483647, aGZ)
	a = m.M
	aG1 = *(*int32)(unsafe.Add(a, uint32(yY)))
	if 1073741823 < aG1 {
		goto qA
	}
	aG2 = aG1 + -1
	*(*int32)(unsafe.Add(a, uint32(yY))) = aG2
	if aG2 != 0 {
		goto qA
	}
	m.Env.X_Py_Dealloc(m, yY)
	a = m.M
qA:
	aG3 = *(*int32)(unsafe.Add(a, uint32(r8)))
	if 1073741823 < aG3 {
		goto qB
	}
	aG4 = aG3 + -1
	*(*int32)(unsafe.Add(a, uint32(r8))) = aG4
	if aG4 != 0 {
		goto qB
	}
	m.Env.X_Py_Dealloc(m, r8)
	a = m.M
qB:
	if aG0 == 0 {
		sp = 5006
		goto aL
	}
	ccp = *(*int32)(unsafe.Add(a, uint32(bl)+56))
	*(*int32)(unsafe.Add(a, uint32(ccp)+12)) = aG0
	ccq = m.G1
	ccr = *(*int32)(unsafe.Add(a, uint32(ccq)+uint32(_consts[93])))
	r9 = Fn6204(m, ccr)
	a = m.M
	if r9 == 0 {
		sp = 5057
		goto aL
	}
	ccs = m.G1
	cct = *(*int32)(unsafe.Add(a, uint32(ccs)+uint32(_consts[138])))
	yZ = Fn6204(m, cct)
	a = m.M
	if yZ == 0 {
		aMl = 5057
		aMm = r9
		goto hx
	}
	aG5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aG5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = yZ
	aG6 = Fn6211(m, r9, b+52, -2147483647, aG5)
	a = m.M
	aG7 = *(*int32)(unsafe.Add(a, uint32(yZ)))
	if 1073741823 < aG7 {
		goto qC
	}
	aG8 = aG7 + -1
	*(*int32)(unsafe.Add(a, uint32(yZ))) = aG8
	if aG8 != 0 {
		goto qC
	}
	m.Env.X_Py_Dealloc(m, yZ)
	a = m.M
qC:
	aG9 = *(*int32)(unsafe.Add(a, uint32(r9)))
	if 1073741823 < aG9 {
		goto qD
	}
	aHa = aG9 + -1
	*(*int32)(unsafe.Add(a, uint32(r9))) = aHa
	if aHa != 0 {
		goto qD
	}
	m.Env.X_Py_Dealloc(m, r9)
	a = m.M
qD:
	if aG6 == 0 {
		aHb = 0
		am = 5057
		an = aHb
		ao = aa
		ap = aHb
		aq = bl
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(bl)+76)) = aa
	ccu = *(*int32)(unsafe.Add(a, uint32(bl)+56))
	*(*int32)(unsafe.Add(a, uint32(ccu)+16)) = aG6
	ccv = m.G2
	*(*int32)(unsafe.Add(a, uint32(bl)+72)) = ccv + 3354
	y0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < y0 {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = y0 + 1
	if y0 == 1073741823 {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = y0
	if y0 != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
fb:
	ccw = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ccx = m.G9
	ccy = m.G1
	aHc = *(*int32)(unsafe.Add(a, uint32(ccy)+uint32(_consts[842])))
	if ccw != ccx {
		goto Ch
	}
	ccz = m.Env.PyDict_SetItem(m, B, aHc, bl)
	a = m.M
	aHd = ccz
Ci:
	if 0 <= aHd {
		goto Cj
	}
	aHe = 0
	aM = aHe
	aN = 4727
	aO = 1
	aP = bl
	aQ = aHe
	goto B
Ch:
	ccA = m.Env.PyObject_SetItem(m, B, aHc, bl)
	a = m.M
	aHd = ccA
	goto Ci
Cj:
	aHf = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < aHf {
		goto qE
	}
	aHg = aHf + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = aHg
	if aHg != 0 {
		goto qE
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
qE:
	ab = m.Env.X_PyDict_NewPresized(m, int32(26))
	a = m.M
	if ab == 0 {
		ag = 5135
		ah = 1
		goto j
	}
	aHh = m.G1
	ccB = *(*int32)(unsafe.Add(a, uint32(aHh)+uint32(_consts[320])))
	ccC = *(*int32)(unsafe.Add(a, uint32(aHh)+uint32(_consts[812])))
	ccD = m.Env.PyDict_SetItem(m, ab, ccB, ccC)
	a = m.M
	if ccD < 0 {
		goto r
	}
	aHi = m.G1
	ccE = *(*int32)(unsafe.Add(a, uint32(aHi)+uint32(_consts[386])))
	ccF = *(*int32)(unsafe.Add(a, uint32(aHi)+uint32(_consts[813])))
	ccG = m.Env.PyDict_SetItem(m, ab, ccE, ccF)
	a = m.M
	if ccG < 0 {
		goto r
	}
	aHj = m.G1
	ccH = *(*int32)(unsafe.Add(a, uint32(aHj)+uint32(_consts[284])))
	ccI = *(*int32)(unsafe.Add(a, uint32(aHj)+uint32(_consts[814])))
	ccJ = m.Env.PyDict_SetItem(m, ab, ccH, ccI)
	a = m.M
	if ccJ < 0 {
		goto r
	}
	aHk = m.G1
	ccK = *(*int32)(unsafe.Add(a, uint32(aHk)+uint32(_consts[398])))
	ccL = *(*int32)(unsafe.Add(a, uint32(aHk)+uint32(_consts[815])))
	ccM = m.Env.PyDict_SetItem(m, ab, ccK, ccL)
	a = m.M
	if ccM < 0 {
		goto r
	}
	aHl = m.G1
	ccN = *(*int32)(unsafe.Add(a, uint32(aHl)+uint32(_consts[319])))
	ccO = *(*int32)(unsafe.Add(a, uint32(aHl)+uint32(_consts[816])))
	ccP = m.Env.PyDict_SetItem(m, ab, ccN, ccO)
	a = m.M
	if ccP < 0 {
		goto r
	}
	aHm = m.G1
	ccQ = *(*int32)(unsafe.Add(a, uint32(aHm)+uint32(_consts[387])))
	ccR = *(*int32)(unsafe.Add(a, uint32(aHm)+uint32(_consts[817])))
	ccS = m.Env.PyDict_SetItem(m, ab, ccQ, ccR)
	a = m.M
	if ccS < 0 {
		goto r
	}
	aHn = m.G1
	ccT = *(*int32)(unsafe.Add(a, uint32(aHn)+uint32(_consts[409])))
	ccU = *(*int32)(unsafe.Add(a, uint32(aHn)+uint32(_consts[818])))
	ccV = m.Env.PyDict_SetItem(m, ab, ccT, ccU)
	a = m.M
	if ccV < 0 {
		goto r
	}
	aHo = m.G1
	ccW = *(*int32)(unsafe.Add(a, uint32(aHo)+uint32(_consts[388])))
	ccX = *(*int32)(unsafe.Add(a, uint32(aHo)+uint32(_consts[819])))
	ccY = m.Env.PyDict_SetItem(m, ab, ccW, ccX)
	a = m.M
	if ccY < 0 {
		goto r
	}
	aHp = m.G1
	ccZ = *(*int32)(unsafe.Add(a, uint32(aHp)+uint32(_consts[400])))
	cc0 = *(*int32)(unsafe.Add(a, uint32(aHp)+uint32(_consts[820])))
	cc1 = m.Env.PyDict_SetItem(m, ab, ccZ, cc0)
	a = m.M
	if cc1 < 0 {
		goto r
	}
	aHq = m.G1
	cc2 = *(*int32)(unsafe.Add(a, uint32(aHq)+uint32(_consts[186])))
	cc3 = *(*int32)(unsafe.Add(a, uint32(aHq)+uint32(_consts[821])))
	cc4 = m.Env.PyDict_SetItem(m, ab, cc2, cc3)
	a = m.M
	if cc4 < 0 {
		goto r
	}
	aHr = m.G1
	cc5 = *(*int32)(unsafe.Add(a, uint32(aHr)+uint32(_consts[389])))
	cc6 = *(*int32)(unsafe.Add(a, uint32(aHr)+uint32(_consts[822])))
	cc7 = m.Env.PyDict_SetItem(m, ab, cc5, cc6)
	a = m.M
	if cc7 < 0 {
		goto r
	}
	aHs = m.G1
	cc8 = *(*int32)(unsafe.Add(a, uint32(aHs)+uint32(_consts[293])))
	cc9 = *(*int32)(unsafe.Add(a, uint32(aHs)+uint32(_consts[823])))
	cda = m.Env.PyDict_SetItem(m, ab, cc8, cc9)
	a = m.M
	if cda < 0 {
		goto r
	}
	aHt = m.G1
	cdb = *(*int32)(unsafe.Add(a, uint32(aHt)+uint32(_consts[294])))
	cdc = *(*int32)(unsafe.Add(a, uint32(aHt)+uint32(_consts[824])))
	cdd = m.Env.PyDict_SetItem(m, ab, cdb, cdc)
	a = m.M
	if cdd < 0 {
		goto r
	}
	aHu = m.G1
	cde = *(*int32)(unsafe.Add(a, uint32(aHu)+uint32(_consts[295])))
	cdf = *(*int32)(unsafe.Add(a, uint32(aHu)+uint32(_consts[825])))
	cdg = m.Env.PyDict_SetItem(m, ab, cde, cdf)
	a = m.M
	if cdg < 0 {
		goto r
	}
	aHv = m.G1
	cdh = *(*int32)(unsafe.Add(a, uint32(aHv)+uint32(_consts[296])))
	cdi = *(*int32)(unsafe.Add(a, uint32(aHv)+uint32(_consts[826])))
	cdj = m.Env.PyDict_SetItem(m, ab, cdh, cdi)
	a = m.M
	if cdj < 0 {
		goto r
	}
	aHw = m.G1
	cdk = *(*int32)(unsafe.Add(a, uint32(aHw)+uint32(_consts[297])))
	cdl = *(*int32)(unsafe.Add(a, uint32(aHw)+uint32(_consts[827])))
	cdm = m.Env.PyDict_SetItem(m, ab, cdk, cdl)
	a = m.M
	if cdm < 0 {
		goto r
	}
	aHx = m.G1
	cdn = *(*int32)(unsafe.Add(a, uint32(aHx)+uint32(_consts[298])))
	cdo = *(*int32)(unsafe.Add(a, uint32(aHx)+uint32(_consts[828])))
	cdp = m.Env.PyDict_SetItem(m, ab, cdn, cdo)
	a = m.M
	if cdp < 0 {
		goto r
	}
	aHy = m.G1
	cdq = *(*int32)(unsafe.Add(a, uint32(aHy)+uint32(_consts[390])))
	cdr = *(*int32)(unsafe.Add(a, uint32(aHy)+uint32(_consts[829])))
	cds = m.Env.PyDict_SetItem(m, ab, cdq, cdr)
	a = m.M
	if cds < 0 {
		goto r
	}
	aHz = m.G1
	cdt = *(*int32)(unsafe.Add(a, uint32(aHz)+uint32(_consts[290])))
	cdu = *(*int32)(unsafe.Add(a, uint32(aHz)+uint32(_consts[830])))
	cdv = m.Env.PyDict_SetItem(m, ab, cdt, cdu)
	a = m.M
	if cdv < 0 {
		goto r
	}
	aHA = m.G1
	cdw = *(*int32)(unsafe.Add(a, uint32(aHA)+uint32(_consts[318])))
	cdx = *(*int32)(unsafe.Add(a, uint32(aHA)+uint32(_consts[831])))
	cdy = m.Env.PyDict_SetItem(m, ab, cdw, cdx)
	a = m.M
	if cdy < 0 {
		goto r
	}
	aHB = m.G1
	cdz = *(*int32)(unsafe.Add(a, uint32(aHB)+uint32(_consts[391])))
	cdA = *(*int32)(unsafe.Add(a, uint32(aHB)+uint32(_consts[832])))
	cdB = m.Env.PyDict_SetItem(m, ab, cdz, cdA)
	a = m.M
	if cdB < 0 {
		goto r
	}
	aHC = m.G1
	cdC = *(*int32)(unsafe.Add(a, uint32(aHC)+uint32(_consts[393])))
	cdD = *(*int32)(unsafe.Add(a, uint32(aHC)+uint32(_consts[833])))
	cdE = m.Env.PyDict_SetItem(m, ab, cdC, cdD)
	a = m.M
	if cdE < 0 {
		goto r
	}
	aHD = m.G1
	cdF = *(*int32)(unsafe.Add(a, uint32(aHD)+uint32(_consts[395])))
	cdG = *(*int32)(unsafe.Add(a, uint32(aHD)+uint32(_consts[721])))
	cdH = m.Env.PyDict_SetItem(m, ab, cdF, cdG)
	a = m.M
	if cdH < 0 {
		goto r
	}
	aHE = m.G1
	cdI = *(*int32)(unsafe.Add(a, uint32(aHE)+uint32(_consts[397])))
	cdJ = *(*int32)(unsafe.Add(a, uint32(aHE)+uint32(_consts[723])))
	cdK = m.Env.PyDict_SetItem(m, ab, cdI, cdJ)
	a = m.M
	if cdK < 0 {
		goto r
	}
	aHF = m.G1
	cdL = *(*int32)(unsafe.Add(a, uint32(aHF)+uint32(_consts[306])))
	cdM = *(*int32)(unsafe.Add(a, uint32(aHF)+uint32(_consts[724])))
	cdN = m.Env.PyDict_SetItem(m, ab, cdL, cdM)
	a = m.M
	if cdN < 0 {
		goto r
	}
	aHG = m.G1
	cdO = *(*int32)(unsafe.Add(a, uint32(aHG)+uint32(_consts[192])))
	cdP = *(*int32)(unsafe.Add(a, uint32(aHG)+uint32(_consts[780])))
	cdQ = m.Env.PyDict_SetItem(m, ab, cdO, cdP)
	a = m.M
	if cdQ < 0 {
		goto r
	}
	y1 = m.G1
	HX = 0
	cdR = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[843])))
	cdS = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[189])))
	cdT = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[1])))
	cdU = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[844])))
	bm = Fn6209(m, y1+799312, HX, cdR, HX, cdS, cdT, cdU)
	a = m.M
	if bm == HX {
		goto r
	}
	cdV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bm)
	a = m.M
	cdW = m.G1
	cdX = *(*int32)(unsafe.Add(a, uint32(cdW)+uint32(_consts[793])))
	aHH = m.Env.PyObject_CallObject(m, cdX, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bm)+56)) = aHH
	if aHH == 0 {
		so = 5135
		goto aM
	}
	cdY = m.G1
	cdZ = *(*int32)(unsafe.Add(a, uint32(cdY)+uint32(_consts[93])))
	y2 = Fn6204(m, cdZ)
	a = m.M
	if y2 == 0 {
		so = 5181
		goto aM
	}
	cd0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cd0
	aHI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aHI
	aHJ = Fn6211(m, y2, b+52, -2147483647, aHI)
	a = m.M
	aHK = *(*int32)(unsafe.Add(a, uint32(y2)))
	if 1073741823 < aHK {
		goto qF
	}
	aHL = aHK + -1
	*(*int32)(unsafe.Add(a, uint32(y2))) = aHL
	if aHL != 0 {
		goto qF
	}
	m.Env.X_Py_Dealloc(m, y2)
	a = m.M
qF:
	if aHJ == 0 {
		so = 5181
		goto aM
	}
	cd1 = *(*int32)(unsafe.Add(a, uint32(bm)+56))
	*(*int32)(unsafe.Add(a, uint32(cd1)+8)) = aHJ
	cd2 = m.G1
	cd3 = *(*int32)(unsafe.Add(a, uint32(cd2)+uint32(_consts[93])))
	sa = Fn6204(m, cd3)
	a = m.M
	if sa == 0 {
		so = 5414
		goto aM
	}
	cd4 = m.G1
	cd5 = *(*int32)(unsafe.Add(a, uint32(cd4)+uint32(_consts[163])))
	y3 = Fn6204(m, cd5)
	a = m.M
	if y3 == 0 {
		aMi = 5414
		aMj = sa
		goto hy
	}
	aHM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aHM
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y3
	aHN = Fn6211(m, sa, b+52, -2147483647, aHM)
	a = m.M
	aHO = *(*int32)(unsafe.Add(a, uint32(y3)))
	if 1073741823 < aHO {
		goto qG
	}
	aHP = aHO + -1
	*(*int32)(unsafe.Add(a, uint32(y3))) = aHP
	if aHP != 0 {
		goto qG
	}
	m.Env.X_Py_Dealloc(m, y3)
	a = m.M
qG:
	aHQ = *(*int32)(unsafe.Add(a, uint32(sa)))
	if 1073741823 < aHQ {
		goto qH
	}
	aHR = aHQ + -1
	*(*int32)(unsafe.Add(a, uint32(sa))) = aHR
	if aHR != 0 {
		goto qH
	}
	m.Env.X_Py_Dealloc(m, sa)
	a = m.M
qH:
	if aHN == 0 {
		so = 5414
		goto aM
	}
	cd6 = *(*int32)(unsafe.Add(a, uint32(bm)+56))
	*(*int32)(unsafe.Add(a, uint32(cd6)+12)) = aHN
	cd7 = m.G1
	cd8 = *(*int32)(unsafe.Add(a, uint32(cd7)+uint32(_consts[93])))
	sb = Fn6204(m, cd8)
	a = m.M
	if sb == 0 {
		so = 5465
		goto aM
	}
	cd9 = m.G1
	cea = *(*int32)(unsafe.Add(a, uint32(cd9)+uint32(_consts[138])))
	y4 = Fn6204(m, cea)
	a = m.M
	if y4 == 0 {
		HY = 0
		di = 5465
		dj = HY
		dk = HY
		dl = bm
		dm = HY
		dn = ab
		do = sb
		goto T
	}
	aHS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aHS
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y4
	aHT = Fn6211(m, sb, b+52, -2147483647, aHS)
	a = m.M
	aHU = *(*int32)(unsafe.Add(a, uint32(y4)))
	if 1073741823 < aHU {
		goto qI
	}
	aHV = aHU + -1
	*(*int32)(unsafe.Add(a, uint32(y4))) = aHV
	if aHV != 0 {
		goto qI
	}
	m.Env.X_Py_Dealloc(m, y4)
	a = m.M
qI:
	aHW = *(*int32)(unsafe.Add(a, uint32(sb)))
	if 1073741823 < aHW {
		goto qJ
	}
	aHX = aHW + -1
	*(*int32)(unsafe.Add(a, uint32(sb))) = aHX
	if aHX != 0 {
		goto qJ
	}
	m.Env.X_Py_Dealloc(m, sb)
	a = m.M
qJ:
	if aHT == 0 {
		aHY = 0
		am = 5465
		an = aHY
		ao = bm
		ap = aHY
		aq = ab
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(bm)+76)) = ab
	ceb = *(*int32)(unsafe.Add(a, uint32(bm)+56))
	*(*int32)(unsafe.Add(a, uint32(ceb)+16)) = aHT
	cec = m.G2
	*(*int32)(unsafe.Add(a, uint32(bm)+72)) = cec + 3355
	y5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < y5 {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = y5 + 1
	if y5 == 1073741823 {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = y5
	if y5 != 0 {
		goto fc
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
fc:
	ced = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cee = m.G9
	cef = m.G1
	aHZ = *(*int32)(unsafe.Add(a, uint32(cef)+uint32(_consts[845])))
	if ced != cee {
		goto Ck
	}
	ceg = m.Env.PyDict_SetItem(m, B, aHZ, bm)
	a = m.M
	aH0 = ceg
Cl:
	if 0 <= aH0 {
		goto Cm
	}
	S = 5135
	T = bm
	goto e
Ck:
	ceh = m.Env.PyObject_SetItem(m, B, aHZ, bm)
	a = m.M
	aH0 = ceh
	goto Cl
Cm:
	aH1 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < aH1 {
		goto qK
	}
	aH2 = aH1 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = aH2
	if aH2 != 0 {
		goto qK
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
qK:
	ac = m.Env.X_PyDict_NewPresized(m, int32(26))
	a = m.M
	if ac == 0 {
		ag = 5538
		ah = 1
		goto j
	}
	aH3 = m.G1
	cei = *(*int32)(unsafe.Add(a, uint32(aH3)+uint32(_consts[320])))
	cej = *(*int32)(unsafe.Add(a, uint32(aH3)+uint32(_consts[812])))
	cek = m.Env.PyDict_SetItem(m, ac, cei, cej)
	a = m.M
	if cek < 0 {
		goto s
	}
	aH4 = m.G1
	cel = *(*int32)(unsafe.Add(a, uint32(aH4)+uint32(_consts[386])))
	cem = *(*int32)(unsafe.Add(a, uint32(aH4)+uint32(_consts[813])))
	cen = m.Env.PyDict_SetItem(m, ac, cel, cem)
	a = m.M
	if cen < 0 {
		goto s
	}
	aH5 = m.G1
	ceo = *(*int32)(unsafe.Add(a, uint32(aH5)+uint32(_consts[284])))
	cep = *(*int32)(unsafe.Add(a, uint32(aH5)+uint32(_consts[814])))
	ceq = m.Env.PyDict_SetItem(m, ac, ceo, cep)
	a = m.M
	if ceq < 0 {
		goto s
	}
	aH6 = m.G1
	cer = *(*int32)(unsafe.Add(a, uint32(aH6)+uint32(_consts[398])))
	ces = *(*int32)(unsafe.Add(a, uint32(aH6)+uint32(_consts[815])))
	cet = m.Env.PyDict_SetItem(m, ac, cer, ces)
	a = m.M
	if cet < 0 {
		goto s
	}
	aH7 = m.G1
	ceu = *(*int32)(unsafe.Add(a, uint32(aH7)+uint32(_consts[319])))
	cev = *(*int32)(unsafe.Add(a, uint32(aH7)+uint32(_consts[816])))
	cew = m.Env.PyDict_SetItem(m, ac, ceu, cev)
	a = m.M
	if cew < 0 {
		goto s
	}
	aH8 = m.G1
	cex = *(*int32)(unsafe.Add(a, uint32(aH8)+uint32(_consts[387])))
	cey = *(*int32)(unsafe.Add(a, uint32(aH8)+uint32(_consts[817])))
	cez = m.Env.PyDict_SetItem(m, ac, cex, cey)
	a = m.M
	if cez < 0 {
		goto s
	}
	aH9 = m.G1
	ceA = *(*int32)(unsafe.Add(a, uint32(aH9)+uint32(_consts[409])))
	ceB = *(*int32)(unsafe.Add(a, uint32(aH9)+uint32(_consts[818])))
	ceC = m.Env.PyDict_SetItem(m, ac, ceA, ceB)
	a = m.M
	if ceC < 0 {
		goto s
	}
	aIa = m.G1
	ceD = *(*int32)(unsafe.Add(a, uint32(aIa)+uint32(_consts[388])))
	ceE = *(*int32)(unsafe.Add(a, uint32(aIa)+uint32(_consts[819])))
	ceF = m.Env.PyDict_SetItem(m, ac, ceD, ceE)
	a = m.M
	if ceF < 0 {
		goto s
	}
	aIb = m.G1
	ceG = *(*int32)(unsafe.Add(a, uint32(aIb)+uint32(_consts[400])))
	ceH = *(*int32)(unsafe.Add(a, uint32(aIb)+uint32(_consts[820])))
	ceI = m.Env.PyDict_SetItem(m, ac, ceG, ceH)
	a = m.M
	if ceI < 0 {
		goto s
	}
	aIc = m.G1
	ceJ = *(*int32)(unsafe.Add(a, uint32(aIc)+uint32(_consts[186])))
	ceK = *(*int32)(unsafe.Add(a, uint32(aIc)+uint32(_consts[821])))
	ceL = m.Env.PyDict_SetItem(m, ac, ceJ, ceK)
	a = m.M
	if ceL < 0 {
		goto s
	}
	aId = m.G1
	ceM = *(*int32)(unsafe.Add(a, uint32(aId)+uint32(_consts[389])))
	ceN = *(*int32)(unsafe.Add(a, uint32(aId)+uint32(_consts[822])))
	ceO = m.Env.PyDict_SetItem(m, ac, ceM, ceN)
	a = m.M
	if ceO < 0 {
		goto s
	}
	aIe = m.G1
	ceP = *(*int32)(unsafe.Add(a, uint32(aIe)+uint32(_consts[293])))
	ceQ = *(*int32)(unsafe.Add(a, uint32(aIe)+uint32(_consts[823])))
	ceR = m.Env.PyDict_SetItem(m, ac, ceP, ceQ)
	a = m.M
	if ceR < 0 {
		goto s
	}
	aIf = m.G1
	ceS = *(*int32)(unsafe.Add(a, uint32(aIf)+uint32(_consts[294])))
	ceT = *(*int32)(unsafe.Add(a, uint32(aIf)+uint32(_consts[824])))
	ceU = m.Env.PyDict_SetItem(m, ac, ceS, ceT)
	a = m.M
	if ceU < 0 {
		goto s
	}
	aIg = m.G1
	ceV = *(*int32)(unsafe.Add(a, uint32(aIg)+uint32(_consts[295])))
	ceW = *(*int32)(unsafe.Add(a, uint32(aIg)+uint32(_consts[825])))
	ceX = m.Env.PyDict_SetItem(m, ac, ceV, ceW)
	a = m.M
	if ceX < 0 {
		goto s
	}
	aIh = m.G1
	ceY = *(*int32)(unsafe.Add(a, uint32(aIh)+uint32(_consts[296])))
	ceZ = *(*int32)(unsafe.Add(a, uint32(aIh)+uint32(_consts[826])))
	ce0 = m.Env.PyDict_SetItem(m, ac, ceY, ceZ)
	a = m.M
	if ce0 < 0 {
		goto s
	}
	aIi = m.G1
	ce1 = *(*int32)(unsafe.Add(a, uint32(aIi)+uint32(_consts[297])))
	ce2 = *(*int32)(unsafe.Add(a, uint32(aIi)+uint32(_consts[827])))
	ce3 = m.Env.PyDict_SetItem(m, ac, ce1, ce2)
	a = m.M
	if ce3 < 0 {
		goto s
	}
	aIj = m.G1
	ce4 = *(*int32)(unsafe.Add(a, uint32(aIj)+uint32(_consts[298])))
	ce5 = *(*int32)(unsafe.Add(a, uint32(aIj)+uint32(_consts[828])))
	ce6 = m.Env.PyDict_SetItem(m, ac, ce4, ce5)
	a = m.M
	if ce6 < 0 {
		goto s
	}
	aIk = m.G1
	ce7 = *(*int32)(unsafe.Add(a, uint32(aIk)+uint32(_consts[390])))
	ce8 = *(*int32)(unsafe.Add(a, uint32(aIk)+uint32(_consts[829])))
	ce9 = m.Env.PyDict_SetItem(m, ac, ce7, ce8)
	a = m.M
	if ce9 < 0 {
		goto s
	}
	aIl = m.G1
	cfa = *(*int32)(unsafe.Add(a, uint32(aIl)+uint32(_consts[290])))
	cfb = *(*int32)(unsafe.Add(a, uint32(aIl)+uint32(_consts[830])))
	cfc = m.Env.PyDict_SetItem(m, ac, cfa, cfb)
	a = m.M
	if cfc < 0 {
		goto s
	}
	aIm = m.G1
	cfd = *(*int32)(unsafe.Add(a, uint32(aIm)+uint32(_consts[318])))
	cfe = *(*int32)(unsafe.Add(a, uint32(aIm)+uint32(_consts[831])))
	cff = m.Env.PyDict_SetItem(m, ac, cfd, cfe)
	a = m.M
	if cff < 0 {
		goto s
	}
	aIn = m.G1
	cfg = *(*int32)(unsafe.Add(a, uint32(aIn)+uint32(_consts[391])))
	cfh = *(*int32)(unsafe.Add(a, uint32(aIn)+uint32(_consts[832])))
	cfi = m.Env.PyDict_SetItem(m, ac, cfg, cfh)
	a = m.M
	if cfi < 0 {
		goto s
	}
	aIo = m.G1
	cfj = *(*int32)(unsafe.Add(a, uint32(aIo)+uint32(_consts[393])))
	cfk = *(*int32)(unsafe.Add(a, uint32(aIo)+uint32(_consts[833])))
	cfl = m.Env.PyDict_SetItem(m, ac, cfj, cfk)
	a = m.M
	if cfl < 0 {
		goto s
	}
	aIp = m.G1
	cfm = *(*int32)(unsafe.Add(a, uint32(aIp)+uint32(_consts[395])))
	cfn = *(*int32)(unsafe.Add(a, uint32(aIp)+uint32(_consts[721])))
	cfo = m.Env.PyDict_SetItem(m, ac, cfm, cfn)
	a = m.M
	if cfo < 0 {
		goto s
	}
	aIq = m.G1
	cfp = *(*int32)(unsafe.Add(a, uint32(aIq)+uint32(_consts[397])))
	cfq = *(*int32)(unsafe.Add(a, uint32(aIq)+uint32(_consts[723])))
	cfr = m.Env.PyDict_SetItem(m, ac, cfp, cfq)
	a = m.M
	if cfr < 0 {
		goto s
	}
	aIr = m.G1
	cfs = *(*int32)(unsafe.Add(a, uint32(aIr)+uint32(_consts[306])))
	cft = *(*int32)(unsafe.Add(a, uint32(aIr)+uint32(_consts[724])))
	cfu = m.Env.PyDict_SetItem(m, ac, cfs, cft)
	a = m.M
	if cfu < 0 {
		goto s
	}
	aIs = m.G1
	cfv = *(*int32)(unsafe.Add(a, uint32(aIs)+uint32(_consts[192])))
	cfw = *(*int32)(unsafe.Add(a, uint32(aIs)+uint32(_consts[780])))
	cfx = m.Env.PyDict_SetItem(m, ac, cfv, cfw)
	a = m.M
	if cfx < 0 {
		goto s
	}
	y6 = m.G1
	HZ = 0
	cfy = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[846])))
	cfz = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[189])))
	cfA = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[1])))
	cfB = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[847])))
	bn = Fn6209(m, y6+799328, HZ, cfy, HZ, cfz, cfA, cfB)
	a = m.M
	if bn == HZ {
		goto s
	}
	cfC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bn)
	a = m.M
	cfD = m.G1
	cfE = *(*int32)(unsafe.Add(a, uint32(cfD)+uint32(_consts[793])))
	aIt = m.Env.PyObject_CallObject(m, cfE, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn)+56)) = aIt
	if aIt == 0 {
		sn = 5538
		goto aN
	}
	cfF = m.G1
	cfG = *(*int32)(unsafe.Add(a, uint32(cfF)+uint32(_consts[93])))
	y7 = Fn6204(m, cfG)
	a = m.M
	if y7 == 0 {
		sn = 5584
		goto aN
	}
	cfH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cfH
	aIu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aIu
	aIv = Fn6211(m, y7, b+52, -2147483647, aIu)
	a = m.M
	aIw = *(*int32)(unsafe.Add(a, uint32(y7)))
	if 1073741823 < aIw {
		goto qL
	}
	aIx = aIw + -1
	*(*int32)(unsafe.Add(a, uint32(y7))) = aIx
	if aIx != 0 {
		goto qL
	}
	m.Env.X_Py_Dealloc(m, y7)
	a = m.M
qL:
	if aIv == 0 {
		sn = 5584
		goto aN
	}
	cfI = *(*int32)(unsafe.Add(a, uint32(bn)+56))
	*(*int32)(unsafe.Add(a, uint32(cfI)+8)) = aIv
	cfJ = m.G1
	cfK = *(*int32)(unsafe.Add(a, uint32(cfJ)+uint32(_consts[93])))
	sc = Fn6204(m, cfK)
	a = m.M
	if sc == 0 {
		sn = 5817
		goto aN
	}
	cfL = m.G1
	cfM = *(*int32)(unsafe.Add(a, uint32(cfL)+uint32(_consts[163])))
	y8 = Fn6204(m, cfM)
	a = m.M
	if y8 == 0 {
		H0 = 0
		di = 5817
		dj = H0
		dk = H0
		dl = ac
		dm = H0
		dn = bn
		do = sc
		goto T
	}
	aIy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aIy
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y8
	aIz = Fn6211(m, sc, b+52, -2147483647, aIy)
	a = m.M
	aIA = *(*int32)(unsafe.Add(a, uint32(y8)))
	if 1073741823 < aIA {
		goto qM
	}
	aIB = aIA + -1
	*(*int32)(unsafe.Add(a, uint32(y8))) = aIB
	if aIB != 0 {
		goto qM
	}
	m.Env.X_Py_Dealloc(m, y8)
	a = m.M
qM:
	aIC = *(*int32)(unsafe.Add(a, uint32(sc)))
	if 1073741823 < aIC {
		goto qN
	}
	aID = aIC + -1
	*(*int32)(unsafe.Add(a, uint32(sc))) = aID
	if aID != 0 {
		goto qN
	}
	m.Env.X_Py_Dealloc(m, sc)
	a = m.M
qN:
	if aIz == 0 {
		sn = 5817
		goto aN
	}
	cfN = *(*int32)(unsafe.Add(a, uint32(bn)+56))
	*(*int32)(unsafe.Add(a, uint32(cfN)+12)) = aIz
	cfO = m.G1
	cfP = *(*int32)(unsafe.Add(a, uint32(cfO)+uint32(_consts[93])))
	sd = Fn6204(m, cfP)
	a = m.M
	if sd == 0 {
		sn = 5868
		goto aN
	}
	cfQ = m.G1
	cfR = *(*int32)(unsafe.Add(a, uint32(cfQ)+uint32(_consts[138])))
	y9 = Fn6204(m, cfR)
	a = m.M
	if y9 == 0 {
		aMg = 5868
		aMh = sd
		goto hz
	}
	aIE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aIE
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y9
	aIF = Fn6211(m, sd, b+52, -2147483647, aIE)
	a = m.M
	aIG = *(*int32)(unsafe.Add(a, uint32(y9)))
	if 1073741823 < aIG {
		goto qO
	}
	aIH = aIG + -1
	*(*int32)(unsafe.Add(a, uint32(y9))) = aIH
	if aIH != 0 {
		goto qO
	}
	m.Env.X_Py_Dealloc(m, y9)
	a = m.M
qO:
	aII = *(*int32)(unsafe.Add(a, uint32(sd)))
	if 1073741823 < aII {
		goto qP
	}
	aIJ = aII + -1
	*(*int32)(unsafe.Add(a, uint32(sd))) = aIJ
	if aIJ != 0 {
		goto qP
	}
	m.Env.X_Py_Dealloc(m, sd)
	a = m.M
qP:
	if aIF == 0 {
		aIK = 0
		am = 5868
		an = aIK
		ao = ac
		ap = aIK
		aq = bn
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(bn)+76)) = ac
	cfS = *(*int32)(unsafe.Add(a, uint32(bn)+56))
	*(*int32)(unsafe.Add(a, uint32(cfS)+16)) = aIF
	cfT = m.G2
	*(*int32)(unsafe.Add(a, uint32(bn)+72)) = cfT + 3356
	za = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < za {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = za + 1
	if za == 1073741823 {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = za
	if za != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
fd:
	cfU = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cfV = m.G9
	cfW = m.G1
	aIL = *(*int32)(unsafe.Add(a, uint32(cfW)+uint32(_consts[848])))
	if cfU != cfV {
		goto Cn
	}
	cfX = m.Env.PyDict_SetItem(m, B, aIL, bn)
	a = m.M
	aIM = cfX
Co:
	if 0 <= aIM {
		goto Cp
	}
	aIN = 0
	aM = aIN
	aN = 5538
	aO = 1
	aP = bn
	aQ = aIN
	goto B
Cn:
	cfY = m.Env.PyObject_SetItem(m, B, aIL, bn)
	a = m.M
	aIM = cfY
	goto Co
Cp:
	aIO = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < aIO {
		goto qQ
	}
	aIP = aIO + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = aIP
	if aIP != 0 {
		goto qQ
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
qQ:
	ad = m.Env.X_PyDict_NewPresized(m, int32(26))
	a = m.M
	if ad == 0 {
		ag = 5941
		ah = 1
		goto j
	}
	aIQ = m.G1
	cfZ = *(*int32)(unsafe.Add(a, uint32(aIQ)+uint32(_consts[320])))
	cf0 = *(*int32)(unsafe.Add(a, uint32(aIQ)+uint32(_consts[812])))
	cf1 = m.Env.PyDict_SetItem(m, ad, cfZ, cf0)
	a = m.M
	if cf1 < 0 {
		goto t
	}
	aIR = m.G1
	cf2 = *(*int32)(unsafe.Add(a, uint32(aIR)+uint32(_consts[386])))
	cf3 = *(*int32)(unsafe.Add(a, uint32(aIR)+uint32(_consts[813])))
	cf4 = m.Env.PyDict_SetItem(m, ad, cf2, cf3)
	a = m.M
	if cf4 < 0 {
		goto t
	}
	aIS = m.G1
	cf5 = *(*int32)(unsafe.Add(a, uint32(aIS)+uint32(_consts[284])))
	cf6 = *(*int32)(unsafe.Add(a, uint32(aIS)+uint32(_consts[814])))
	cf7 = m.Env.PyDict_SetItem(m, ad, cf5, cf6)
	a = m.M
	if cf7 < 0 {
		goto t
	}
	aIT = m.G1
	cf8 = *(*int32)(unsafe.Add(a, uint32(aIT)+uint32(_consts[398])))
	cf9 = *(*int32)(unsafe.Add(a, uint32(aIT)+uint32(_consts[815])))
	cga = m.Env.PyDict_SetItem(m, ad, cf8, cf9)
	a = m.M
	if cga < 0 {
		goto t
	}
	aIU = m.G1
	cgb = *(*int32)(unsafe.Add(a, uint32(aIU)+uint32(_consts[319])))
	cgc = *(*int32)(unsafe.Add(a, uint32(aIU)+uint32(_consts[816])))
	cgd = m.Env.PyDict_SetItem(m, ad, cgb, cgc)
	a = m.M
	if cgd < 0 {
		goto t
	}
	aIV = m.G1
	cge = *(*int32)(unsafe.Add(a, uint32(aIV)+uint32(_consts[387])))
	cgf = *(*int32)(unsafe.Add(a, uint32(aIV)+uint32(_consts[817])))
	cgg = m.Env.PyDict_SetItem(m, ad, cge, cgf)
	a = m.M
	if cgg < 0 {
		goto t
	}
	aIW = m.G1
	cgh = *(*int32)(unsafe.Add(a, uint32(aIW)+uint32(_consts[409])))
	cgi = *(*int32)(unsafe.Add(a, uint32(aIW)+uint32(_consts[818])))
	cgj = m.Env.PyDict_SetItem(m, ad, cgh, cgi)
	a = m.M
	if cgj < 0 {
		goto t
	}
	aIX = m.G1
	cgk = *(*int32)(unsafe.Add(a, uint32(aIX)+uint32(_consts[388])))
	cgl = *(*int32)(unsafe.Add(a, uint32(aIX)+uint32(_consts[819])))
	cgm = m.Env.PyDict_SetItem(m, ad, cgk, cgl)
	a = m.M
	if cgm < 0 {
		goto t
	}
	aIY = m.G1
	cgn = *(*int32)(unsafe.Add(a, uint32(aIY)+uint32(_consts[400])))
	cgo = *(*int32)(unsafe.Add(a, uint32(aIY)+uint32(_consts[820])))
	cgp = m.Env.PyDict_SetItem(m, ad, cgn, cgo)
	a = m.M
	if cgp < 0 {
		goto t
	}
	aIZ = m.G1
	cgq = *(*int32)(unsafe.Add(a, uint32(aIZ)+uint32(_consts[186])))
	cgr = *(*int32)(unsafe.Add(a, uint32(aIZ)+uint32(_consts[821])))
	cgs = m.Env.PyDict_SetItem(m, ad, cgq, cgr)
	a = m.M
	if cgs < 0 {
		goto t
	}
	aI0 = m.G1
	cgt = *(*int32)(unsafe.Add(a, uint32(aI0)+uint32(_consts[389])))
	cgu = *(*int32)(unsafe.Add(a, uint32(aI0)+uint32(_consts[822])))
	cgv = m.Env.PyDict_SetItem(m, ad, cgt, cgu)
	a = m.M
	if cgv < 0 {
		goto t
	}
	aI1 = m.G1
	cgw = *(*int32)(unsafe.Add(a, uint32(aI1)+uint32(_consts[293])))
	cgx = *(*int32)(unsafe.Add(a, uint32(aI1)+uint32(_consts[823])))
	cgy = m.Env.PyDict_SetItem(m, ad, cgw, cgx)
	a = m.M
	if cgy < 0 {
		goto t
	}
	aI2 = m.G1
	cgz = *(*int32)(unsafe.Add(a, uint32(aI2)+uint32(_consts[294])))
	cgA = *(*int32)(unsafe.Add(a, uint32(aI2)+uint32(_consts[824])))
	cgB = m.Env.PyDict_SetItem(m, ad, cgz, cgA)
	a = m.M
	if cgB < 0 {
		goto t
	}
	aI3 = m.G1
	cgC = *(*int32)(unsafe.Add(a, uint32(aI3)+uint32(_consts[295])))
	cgD = *(*int32)(unsafe.Add(a, uint32(aI3)+uint32(_consts[825])))
	cgE = m.Env.PyDict_SetItem(m, ad, cgC, cgD)
	a = m.M
	if cgE < 0 {
		goto t
	}
	aI4 = m.G1
	cgF = *(*int32)(unsafe.Add(a, uint32(aI4)+uint32(_consts[296])))
	cgG = *(*int32)(unsafe.Add(a, uint32(aI4)+uint32(_consts[826])))
	cgH = m.Env.PyDict_SetItem(m, ad, cgF, cgG)
	a = m.M
	if cgH < 0 {
		goto t
	}
	aI5 = m.G1
	cgI = *(*int32)(unsafe.Add(a, uint32(aI5)+uint32(_consts[297])))
	cgJ = *(*int32)(unsafe.Add(a, uint32(aI5)+uint32(_consts[827])))
	cgK = m.Env.PyDict_SetItem(m, ad, cgI, cgJ)
	a = m.M
	if cgK < 0 {
		goto t
	}
	aI6 = m.G1
	cgL = *(*int32)(unsafe.Add(a, uint32(aI6)+uint32(_consts[298])))
	cgM = *(*int32)(unsafe.Add(a, uint32(aI6)+uint32(_consts[828])))
	cgN = m.Env.PyDict_SetItem(m, ad, cgL, cgM)
	a = m.M
	if cgN < 0 {
		goto t
	}
	aI7 = m.G1
	cgO = *(*int32)(unsafe.Add(a, uint32(aI7)+uint32(_consts[390])))
	cgP = *(*int32)(unsafe.Add(a, uint32(aI7)+uint32(_consts[829])))
	cgQ = m.Env.PyDict_SetItem(m, ad, cgO, cgP)
	a = m.M
	if cgQ < 0 {
		goto t
	}
	aI8 = m.G1
	cgR = *(*int32)(unsafe.Add(a, uint32(aI8)+uint32(_consts[290])))
	cgS = *(*int32)(unsafe.Add(a, uint32(aI8)+uint32(_consts[830])))
	cgT = m.Env.PyDict_SetItem(m, ad, cgR, cgS)
	a = m.M
	if cgT < 0 {
		goto t
	}
	aI9 = m.G1
	cgU = *(*int32)(unsafe.Add(a, uint32(aI9)+uint32(_consts[318])))
	cgV = *(*int32)(unsafe.Add(a, uint32(aI9)+uint32(_consts[831])))
	cgW = m.Env.PyDict_SetItem(m, ad, cgU, cgV)
	a = m.M
	if cgW < 0 {
		goto t
	}
	aJa = m.G1
	cgX = *(*int32)(unsafe.Add(a, uint32(aJa)+uint32(_consts[391])))
	cgY = *(*int32)(unsafe.Add(a, uint32(aJa)+uint32(_consts[832])))
	cgZ = m.Env.PyDict_SetItem(m, ad, cgX, cgY)
	a = m.M
	if cgZ < 0 {
		goto t
	}
	aJb = m.G1
	cg0 = *(*int32)(unsafe.Add(a, uint32(aJb)+uint32(_consts[393])))
	cg1 = *(*int32)(unsafe.Add(a, uint32(aJb)+uint32(_consts[833])))
	cg2 = m.Env.PyDict_SetItem(m, ad, cg0, cg1)
	a = m.M
	if cg2 < 0 {
		goto t
	}
	aJc = m.G1
	cg3 = *(*int32)(unsafe.Add(a, uint32(aJc)+uint32(_consts[395])))
	cg4 = *(*int32)(unsafe.Add(a, uint32(aJc)+uint32(_consts[721])))
	cg5 = m.Env.PyDict_SetItem(m, ad, cg3, cg4)
	a = m.M
	if cg5 < 0 {
		goto t
	}
	aJd = m.G1
	cg6 = *(*int32)(unsafe.Add(a, uint32(aJd)+uint32(_consts[397])))
	cg7 = *(*int32)(unsafe.Add(a, uint32(aJd)+uint32(_consts[723])))
	cg8 = m.Env.PyDict_SetItem(m, ad, cg6, cg7)
	a = m.M
	if cg8 < 0 {
		goto t
	}
	aJe = m.G1
	cg9 = *(*int32)(unsafe.Add(a, uint32(aJe)+uint32(_consts[306])))
	cha = *(*int32)(unsafe.Add(a, uint32(aJe)+uint32(_consts[724])))
	chb = m.Env.PyDict_SetItem(m, ad, cg9, cha)
	a = m.M
	if chb < 0 {
		goto t
	}
	aJf = m.G1
	chc = *(*int32)(unsafe.Add(a, uint32(aJf)+uint32(_consts[192])))
	chd = *(*int32)(unsafe.Add(a, uint32(aJf)+uint32(_consts[780])))
	che = m.Env.PyDict_SetItem(m, ad, chc, chd)
	a = m.M
	if che < 0 {
		goto t
	}
	zb = m.G1
	H1 = 0
	chf = *(*int32)(unsafe.Add(a, uint32(zb)+uint32(_consts[849])))
	chg = *(*int32)(unsafe.Add(a, uint32(zb)+uint32(_consts[189])))
	chh = *(*int32)(unsafe.Add(a, uint32(zb)+uint32(_consts[1])))
	chi = *(*int32)(unsafe.Add(a, uint32(zb)+uint32(_consts[850])))
	bo = Fn6209(m, zb+799344, H1, chf, H1, chg, chh, chi)
	a = m.M
	if bo == H1 {
		goto t
	}
	chj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bo)
	a = m.M
	chk = m.G1
	chl = *(*int32)(unsafe.Add(a, uint32(chk)+uint32(_consts[793])))
	aJg = m.Env.PyObject_CallObject(m, chl, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bo)+56)) = aJg
	if aJg == 0 {
		sm = 5941
		goto aO
	}
	chm = m.G1
	chn = *(*int32)(unsafe.Add(a, uint32(chm)+uint32(_consts[93])))
	zc = Fn6204(m, chn)
	a = m.M
	if zc == 0 {
		sm = 5987
		goto aO
	}
	cho = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cho
	aJh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJh
	aJi = Fn6211(m, zc, b+52, -2147483647, aJh)
	a = m.M
	aJj = *(*int32)(unsafe.Add(a, uint32(zc)))
	if 1073741823 < aJj {
		goto qR
	}
	aJk = aJj + -1
	*(*int32)(unsafe.Add(a, uint32(zc))) = aJk
	if aJk != 0 {
		goto qR
	}
	m.Env.X_Py_Dealloc(m, zc)
	a = m.M
qR:
	if aJi == 0 {
		sm = 5987
		goto aO
	}
	chp = *(*int32)(unsafe.Add(a, uint32(bo)+56))
	*(*int32)(unsafe.Add(a, uint32(chp)+8)) = aJi
	chq = m.G1
	chr = *(*int32)(unsafe.Add(a, uint32(chq)+uint32(_consts[93])))
	se = Fn6204(m, chr)
	a = m.M
	if se == 0 {
		sm = 6220
		goto aO
	}
	chs = m.G1
	cht = *(*int32)(unsafe.Add(a, uint32(chs)+uint32(_consts[163])))
	zd = Fn6204(m, cht)
	a = m.M
	if zd == 0 {
		aMd = 6220
		aMe = se
		goto hA
	}
	aJl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJl
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = zd
	aJm = Fn6211(m, se, b+52, -2147483647, aJl)
	a = m.M
	aJn = *(*int32)(unsafe.Add(a, uint32(zd)))
	if 1073741823 < aJn {
		goto qS
	}
	aJo = aJn + -1
	*(*int32)(unsafe.Add(a, uint32(zd))) = aJo
	if aJo != 0 {
		goto qS
	}
	m.Env.X_Py_Dealloc(m, zd)
	a = m.M
qS:
	aJp = *(*int32)(unsafe.Add(a, uint32(se)))
	if 1073741823 < aJp {
		goto qT
	}
	aJq = aJp + -1
	*(*int32)(unsafe.Add(a, uint32(se))) = aJq
	if aJq != 0 {
		goto qT
	}
	m.Env.X_Py_Dealloc(m, se)
	a = m.M
qT:
	if aJm == 0 {
		sm = 6220
		goto aO
	}
	chu = *(*int32)(unsafe.Add(a, uint32(bo)+56))
	*(*int32)(unsafe.Add(a, uint32(chu)+12)) = aJm
	chv = m.G1
	chw = *(*int32)(unsafe.Add(a, uint32(chv)+uint32(_consts[93])))
	sf = Fn6204(m, chw)
	a = m.M
	if sf == 0 {
		sm = 6271
		goto aO
	}
	chx = m.G1
	chy = *(*int32)(unsafe.Add(a, uint32(chx)+uint32(_consts[138])))
	ze = Fn6204(m, chy)
	a = m.M
	if ze == 0 {
		H2 = 0
		di = 6271
		dj = H2
		dk = H2
		dl = bo
		dm = H2
		dn = ad
		do = sf
		goto T
	}
	aJr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJr
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ze
	aJs = Fn6211(m, sf, b+52, -2147483647, aJr)
	a = m.M
	aJt = *(*int32)(unsafe.Add(a, uint32(ze)))
	if 1073741823 < aJt {
		goto qU
	}
	aJu = aJt + -1
	*(*int32)(unsafe.Add(a, uint32(ze))) = aJu
	if aJu != 0 {
		goto qU
	}
	m.Env.X_Py_Dealloc(m, ze)
	a = m.M
qU:
	aJv = *(*int32)(unsafe.Add(a, uint32(sf)))
	if 1073741823 < aJv {
		goto qV
	}
	aJw = aJv + -1
	*(*int32)(unsafe.Add(a, uint32(sf))) = aJw
	if aJw != 0 {
		goto qV
	}
	m.Env.X_Py_Dealloc(m, sf)
	a = m.M
qV:
	if aJs == 0 {
		aJx = 0
		am = 6271
		an = aJx
		ao = bo
		ap = aJx
		aq = ad
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+76)) = ad
	chz = *(*int32)(unsafe.Add(a, uint32(bo)+56))
	*(*int32)(unsafe.Add(a, uint32(chz)+16)) = aJs
	chA = m.G2
	*(*int32)(unsafe.Add(a, uint32(bo)+72)) = chA + 3357
	zf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < zf {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = zf + 1
	if zf == 1073741823 {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = zf
	if zf != 0 {
		goto fe
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
fe:
	chB = *(*int32)(unsafe.Add(a, uint32(B)+4))
	chC = m.G9
	chD = m.G1
	aJy = *(*int32)(unsafe.Add(a, uint32(chD)+uint32(_consts[851])))
	if chB != chC {
		goto Cq
	}
	chE = m.Env.PyDict_SetItem(m, B, aJy, bo)
	a = m.M
	aJz = chE
Cr:
	if 0 <= aJz {
		goto Cs
	}
	S = 5941
	T = bo
	goto e
Cq:
	chF = m.Env.PyObject_SetItem(m, B, aJy, bo)
	a = m.M
	aJz = chF
	goto Cr
Cs:
	aJA = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < aJA {
		goto qW
	}
	aJB = aJA + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = aJB
	if aJB != 0 {
		goto qW
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
qW:
	X = m.Env.X_PyDict_NewPresized(m, int32(26))
	a = m.M
	if X == 0 {
		ag = 6349
		ah = 1
		goto j
	}
	aJC = m.G1
	chG = *(*int32)(unsafe.Add(a, uint32(aJC)+uint32(_consts[320])))
	chH = *(*int32)(unsafe.Add(a, uint32(aJC)+uint32(_consts[812])))
	chI = m.Env.PyDict_SetItem(m, X, chG, chH)
	a = m.M
	if chI < 0 {
		goto ah
	}
	aJD = m.G1
	chJ = *(*int32)(unsafe.Add(a, uint32(aJD)+uint32(_consts[386])))
	chK = *(*int32)(unsafe.Add(a, uint32(aJD)+uint32(_consts[813])))
	chL = m.Env.PyDict_SetItem(m, X, chJ, chK)
	a = m.M
	if chL < 0 {
		goto ah
	}
	aJE = m.G1
	chM = *(*int32)(unsafe.Add(a, uint32(aJE)+uint32(_consts[284])))
	chN = *(*int32)(unsafe.Add(a, uint32(aJE)+uint32(_consts[814])))
	chO = m.Env.PyDict_SetItem(m, X, chM, chN)
	a = m.M
	if chO < 0 {
		goto ah
	}
	aJF = m.G1
	chP = *(*int32)(unsafe.Add(a, uint32(aJF)+uint32(_consts[398])))
	chQ = *(*int32)(unsafe.Add(a, uint32(aJF)+uint32(_consts[815])))
	chR = m.Env.PyDict_SetItem(m, X, chP, chQ)
	a = m.M
	if chR < 0 {
		goto ah
	}
	aJG = m.G1
	chS = *(*int32)(unsafe.Add(a, uint32(aJG)+uint32(_consts[319])))
	chT = *(*int32)(unsafe.Add(a, uint32(aJG)+uint32(_consts[816])))
	chU = m.Env.PyDict_SetItem(m, X, chS, chT)
	a = m.M
	if chU < 0 {
		goto ah
	}
	aJH = m.G1
	chV = *(*int32)(unsafe.Add(a, uint32(aJH)+uint32(_consts[387])))
	chW = *(*int32)(unsafe.Add(a, uint32(aJH)+uint32(_consts[817])))
	chX = m.Env.PyDict_SetItem(m, X, chV, chW)
	a = m.M
	if chX < 0 {
		goto ah
	}
	aJI = m.G1
	chY = *(*int32)(unsafe.Add(a, uint32(aJI)+uint32(_consts[409])))
	chZ = *(*int32)(unsafe.Add(a, uint32(aJI)+uint32(_consts[818])))
	ch0 = m.Env.PyDict_SetItem(m, X, chY, chZ)
	a = m.M
	if ch0 < 0 {
		goto ah
	}
	aJJ = m.G1
	ch1 = *(*int32)(unsafe.Add(a, uint32(aJJ)+uint32(_consts[388])))
	ch2 = *(*int32)(unsafe.Add(a, uint32(aJJ)+uint32(_consts[819])))
	ch3 = m.Env.PyDict_SetItem(m, X, ch1, ch2)
	a = m.M
	if ch3 < 0 {
		goto ah
	}
	aJK = m.G1
	ch4 = *(*int32)(unsafe.Add(a, uint32(aJK)+uint32(_consts[400])))
	ch5 = *(*int32)(unsafe.Add(a, uint32(aJK)+uint32(_consts[820])))
	ch6 = m.Env.PyDict_SetItem(m, X, ch4, ch5)
	a = m.M
	if ch6 < 0 {
		goto ah
	}
	aJL = m.G1
	ch7 = *(*int32)(unsafe.Add(a, uint32(aJL)+uint32(_consts[186])))
	ch8 = *(*int32)(unsafe.Add(a, uint32(aJL)+uint32(_consts[821])))
	ch9 = m.Env.PyDict_SetItem(m, X, ch7, ch8)
	a = m.M
	if ch9 < 0 {
		goto E
	}
	aJM = m.G1
	cia = *(*int32)(unsafe.Add(a, uint32(aJM)+uint32(_consts[389])))
	cib = *(*int32)(unsafe.Add(a, uint32(aJM)+uint32(_consts[822])))
	cic = m.Env.PyDict_SetItem(m, X, cia, cib)
	a = m.M
	if cic < 0 {
		goto E
	}
	aJN = m.G1
	cid = *(*int32)(unsafe.Add(a, uint32(aJN)+uint32(_consts[293])))
	cie = *(*int32)(unsafe.Add(a, uint32(aJN)+uint32(_consts[823])))
	cif = m.Env.PyDict_SetItem(m, X, cid, cie)
	a = m.M
	if cif < 0 {
		goto E
	}
	aJO = m.G1
	cig = *(*int32)(unsafe.Add(a, uint32(aJO)+uint32(_consts[294])))
	cih = *(*int32)(unsafe.Add(a, uint32(aJO)+uint32(_consts[824])))
	cii = m.Env.PyDict_SetItem(m, X, cig, cih)
	a = m.M
	if cii < 0 {
		goto E
	}
	aJP = m.G1
	cij = *(*int32)(unsafe.Add(a, uint32(aJP)+uint32(_consts[295])))
	cik = *(*int32)(unsafe.Add(a, uint32(aJP)+uint32(_consts[825])))
	cil = m.Env.PyDict_SetItem(m, X, cij, cik)
	a = m.M
	if cil < 0 {
		goto E
	}
	aJQ = m.G1
	cim = *(*int32)(unsafe.Add(a, uint32(aJQ)+uint32(_consts[296])))
	cin = *(*int32)(unsafe.Add(a, uint32(aJQ)+uint32(_consts[826])))
	cio = m.Env.PyDict_SetItem(m, X, cim, cin)
	a = m.M
	if cio < 0 {
		goto E
	}
	aJR = m.G1
	cip = *(*int32)(unsafe.Add(a, uint32(aJR)+uint32(_consts[297])))
	ciq = *(*int32)(unsafe.Add(a, uint32(aJR)+uint32(_consts[827])))
	cir = m.Env.PyDict_SetItem(m, X, cip, ciq)
	a = m.M
	if cir < 0 {
		goto E
	}
	aJS = m.G1
	cis = *(*int32)(unsafe.Add(a, uint32(aJS)+uint32(_consts[298])))
	cit = *(*int32)(unsafe.Add(a, uint32(aJS)+uint32(_consts[828])))
	ciu = m.Env.PyDict_SetItem(m, X, cis, cit)
	a = m.M
	if ciu < 0 {
		goto E
	}
	aJT = m.G1
	civ = *(*int32)(unsafe.Add(a, uint32(aJT)+uint32(_consts[390])))
	ciw = *(*int32)(unsafe.Add(a, uint32(aJT)+uint32(_consts[829])))
	cix = m.Env.PyDict_SetItem(m, X, civ, ciw)
	a = m.M
	if cix < 0 {
		goto E
	}
	aJU = m.G1
	ciy = *(*int32)(unsafe.Add(a, uint32(aJU)+uint32(_consts[290])))
	ciz = *(*int32)(unsafe.Add(a, uint32(aJU)+uint32(_consts[830])))
	ciA = m.Env.PyDict_SetItem(m, X, ciy, ciz)
	a = m.M
	if ciA < 0 {
		goto E
	}
	aJV = m.G1
	ciB = *(*int32)(unsafe.Add(a, uint32(aJV)+uint32(_consts[318])))
	ciC = *(*int32)(unsafe.Add(a, uint32(aJV)+uint32(_consts[831])))
	ciD = m.Env.PyDict_SetItem(m, X, ciB, ciC)
	a = m.M
	if ciD < 0 {
		goto E
	}
	aJW = m.G1
	ciE = *(*int32)(unsafe.Add(a, uint32(aJW)+uint32(_consts[391])))
	ciF = *(*int32)(unsafe.Add(a, uint32(aJW)+uint32(_consts[832])))
	ciG = m.Env.PyDict_SetItem(m, X, ciE, ciF)
	a = m.M
	if ciG < 0 {
		goto E
	}
	aJX = m.G1
	ciH = *(*int32)(unsafe.Add(a, uint32(aJX)+uint32(_consts[393])))
	ciI = *(*int32)(unsafe.Add(a, uint32(aJX)+uint32(_consts[833])))
	ciJ = m.Env.PyDict_SetItem(m, X, ciH, ciI)
	a = m.M
	if ciJ < 0 {
		goto E
	}
	aJY = m.G1
	ciK = *(*int32)(unsafe.Add(a, uint32(aJY)+uint32(_consts[395])))
	ciL = *(*int32)(unsafe.Add(a, uint32(aJY)+uint32(_consts[721])))
	ciM = m.Env.PyDict_SetItem(m, X, ciK, ciL)
	a = m.M
	if ciM < 0 {
		goto E
	}
	aJZ = m.G1
	ciN = *(*int32)(unsafe.Add(a, uint32(aJZ)+uint32(_consts[397])))
	ciO = *(*int32)(unsafe.Add(a, uint32(aJZ)+uint32(_consts[723])))
	ciP = m.Env.PyDict_SetItem(m, X, ciN, ciO)
	a = m.M
	if ciP < 0 {
		goto E
	}
	aJ0 = m.G1
	ciQ = *(*int32)(unsafe.Add(a, uint32(aJ0)+uint32(_consts[306])))
	ciR = *(*int32)(unsafe.Add(a, uint32(aJ0)+uint32(_consts[724])))
	ciS = m.Env.PyDict_SetItem(m, X, ciQ, ciR)
	a = m.M
	if ciS < 0 {
		goto E
	}
	aJ1 = m.G1
	ciT = *(*int32)(unsafe.Add(a, uint32(aJ1)+uint32(_consts[192])))
	ciU = *(*int32)(unsafe.Add(a, uint32(aJ1)+uint32(_consts[780])))
	ciV = m.Env.PyDict_SetItem(m, X, ciT, ciU)
	a = m.M
	if ciV < 0 {
		goto E
	}
	zg = m.G1
	H3 = 0
	ciW = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[852])))
	ciX = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[189])))
	ciY = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[1])))
	ciZ = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[853])))
	bp = Fn6209(m, zg+799360, H3, ciW, H3, ciX, ciY, ciZ)
	a = m.M
	if bp == H3 {
		goto E
	}
	ci0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bp)
	a = m.M
	ci1 = m.G1
	ci2 = *(*int32)(unsafe.Add(a, uint32(ci1)+uint32(_consts[793])))
	aJ2 = m.Env.PyObject_CallObject(m, ci2, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bp)+56)) = aJ2
	if aJ2 == 0 {
		B8 = 6349
		goto bV
	}
	ci3 = m.G1
	ci4 = *(*int32)(unsafe.Add(a, uint32(ci3)+uint32(_consts[93])))
	zh = Fn6204(m, ci4)
	a = m.M
	if zh == 0 {
		goto hC
	}
	ci5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ci5
	aJ3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ3
	aJ4 = Fn6211(m, zh, b+52, -2147483647, aJ3)
	a = m.M
	aJ5 = *(*int32)(unsafe.Add(a, uint32(zh)))
	if 1073741823 < aJ5 {
		goto qX
	}
	aJ6 = aJ5 + -1
	*(*int32)(unsafe.Add(a, uint32(zh))) = aJ6
	if aJ6 != 0 {
		goto qX
	}
	m.Env.X_Py_Dealloc(m, zh)
	a = m.M
qX:
	if aJ4 == 0 {
		goto hC
	}
	ci6 = *(*int32)(unsafe.Add(a, uint32(bp)+56))
	*(*int32)(unsafe.Add(a, uint32(ci6)+8)) = aJ4
	ci7 = m.G1
	ci8 = *(*int32)(unsafe.Add(a, uint32(ci7)+uint32(_consts[93])))
	sg = Fn6204(m, ci8)
	a = m.M
	if sg == 0 {
		goto hD
	}
	ci9 = m.G1
	cja = *(*int32)(unsafe.Add(a, uint32(ci9)+uint32(_consts[163])))
	zi = Fn6204(m, cja)
	a = m.M
	if zi == 0 {
		H4 = 0
		di = 6628
		dj = H4
		dk = H4
		dl = X
		dm = H4
		dn = bp
		do = sg
		goto T
	}
	aJ7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ7
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = zi
	aJ8 = Fn6211(m, sg, b+52, -2147483647, aJ7)
	a = m.M
	aJ9 = *(*int32)(unsafe.Add(a, uint32(zi)))
	if 1073741823 < aJ9 {
		goto qY
	}
	aKa = aJ9 + -1
	*(*int32)(unsafe.Add(a, uint32(zi))) = aKa
	if aKa != 0 {
		goto qY
	}
	m.Env.X_Py_Dealloc(m, zi)
	a = m.M
qY:
	aKb = *(*int32)(unsafe.Add(a, uint32(sg)))
	if 1073741823 < aKb {
		goto qZ
	}
	aKc = aKb + -1
	*(*int32)(unsafe.Add(a, uint32(sg))) = aKc
	if aKc != 0 {
		goto qZ
	}
	m.Env.X_Py_Dealloc(m, sg)
	a = m.M
qZ:
	if aJ8 == 0 {
		goto hD
	}
	cjb = *(*int32)(unsafe.Add(a, uint32(bp)+56))
	*(*int32)(unsafe.Add(a, uint32(cjb)+12)) = aJ8
	cjc = m.G1
	cjd = *(*int32)(unsafe.Add(a, uint32(cjc)+uint32(_consts[93])))
	sh = Fn6204(m, cjd)
	a = m.M
	if sh == 0 {
		B8 = 6679
		goto bV
	}
	cje = m.G1
	cjf = *(*int32)(unsafe.Add(a, uint32(cje)+uint32(_consts[138])))
	zj = Fn6204(m, cjf)
	a = m.M
	if zj == 0 {
		aMb = 6679
		aMc = sh
		goto hB
	}
	aKd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aKd
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = zj
	aKe = Fn6211(m, sh, b+52, -2147483647, aKd)
	a = m.M
	aKf = *(*int32)(unsafe.Add(a, uint32(zj)))
	if 1073741823 < aKf {
		goto q0
	}
	aKg = aKf + -1
	*(*int32)(unsafe.Add(a, uint32(zj))) = aKg
	if aKg != 0 {
		goto q0
	}
	m.Env.X_Py_Dealloc(m, zj)
	a = m.M
q0:
	aKh = *(*int32)(unsafe.Add(a, uint32(sh)))
	if 1073741823 < aKh {
		goto q1
	}
	aKi = aKh + -1
	*(*int32)(unsafe.Add(a, uint32(sh))) = aKi
	if aKi != 0 {
		goto q1
	}
	m.Env.X_Py_Dealloc(m, sh)
	a = m.M
q1:
	if aKe == 0 {
		aKj = 0
		am = 6679
		an = aKj
		ao = X
		ap = aKj
		aq = bp
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(bp)+76)) = X
	cjg = *(*int32)(unsafe.Add(a, uint32(bp)+56))
	*(*int32)(unsafe.Add(a, uint32(cjg)+16)) = aKe
	cjh = m.G2
	*(*int32)(unsafe.Add(a, uint32(bp)+72)) = cjh + 3358
	zk = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < zk {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = zk + 1
	if zk == 1073741823 {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = zk
	if zk != 0 {
		goto ff
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ff:
	cji = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cjj = m.G9
	cjk = m.G1
	aKk = *(*int32)(unsafe.Add(a, uint32(cjk)+uint32(_consts[854])))
	if cji != cjj {
		goto Ct
	}
	cjl = m.Env.PyDict_SetItem(m, B, aKk, bp)
	a = m.M
	aKl = cjl
Cu:
	if 0 <= aKl {
		goto Cv
	}
	aKm = 0
	aM = aKm
	aN = 6349
	aO = 1
	aP = bp
	aQ = aKm
	goto B
Ct:
	cjm = m.Env.PyObject_SetItem(m, B, aKk, bp)
	a = m.M
	aKl = cjm
	goto Cu
Cv:
	aKn = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < aKn {
		goto q2
	}
	aKo = aKn + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = aKo
	if aKo != 0 {
		goto q2
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
q2:
	ae = m.Env.X_PyDict_NewPresized(m, int32(26))
	a = m.M
	if ae == 0 {
		ag = 6757
		ah = 1
		goto j
	}
	aKp = m.G1
	cjn = *(*int32)(unsafe.Add(a, uint32(aKp)+uint32(_consts[320])))
	cjo = *(*int32)(unsafe.Add(a, uint32(aKp)+uint32(_consts[812])))
	cjp = m.Env.PyDict_SetItem(m, ae, cjn, cjo)
	a = m.M
	if cjp < 0 {
		goto u
	}
	aKq = m.G1
	cjq = *(*int32)(unsafe.Add(a, uint32(aKq)+uint32(_consts[386])))
	cjr = *(*int32)(unsafe.Add(a, uint32(aKq)+uint32(_consts[813])))
	cjs = m.Env.PyDict_SetItem(m, ae, cjq, cjr)
	a = m.M
	if cjs < 0 {
		goto u
	}
	aKr = m.G1
	cjt = *(*int32)(unsafe.Add(a, uint32(aKr)+uint32(_consts[284])))
	cju = *(*int32)(unsafe.Add(a, uint32(aKr)+uint32(_consts[814])))
	cjv = m.Env.PyDict_SetItem(m, ae, cjt, cju)
	a = m.M
	if cjv < 0 {
		goto u
	}
	aKs = m.G1
	cjw = *(*int32)(unsafe.Add(a, uint32(aKs)+uint32(_consts[398])))
	cjx = *(*int32)(unsafe.Add(a, uint32(aKs)+uint32(_consts[815])))
	cjy = m.Env.PyDict_SetItem(m, ae, cjw, cjx)
	a = m.M
	if cjy < 0 {
		goto u
	}
	aKt = m.G1
	cjz = *(*int32)(unsafe.Add(a, uint32(aKt)+uint32(_consts[319])))
	cjA = *(*int32)(unsafe.Add(a, uint32(aKt)+uint32(_consts[816])))
	cjB = m.Env.PyDict_SetItem(m, ae, cjz, cjA)
	a = m.M
	if cjB < 0 {
		goto u
	}
	aKu = m.G1
	cjC = *(*int32)(unsafe.Add(a, uint32(aKu)+uint32(_consts[387])))
	cjD = *(*int32)(unsafe.Add(a, uint32(aKu)+uint32(_consts[817])))
	cjE = m.Env.PyDict_SetItem(m, ae, cjC, cjD)
	a = m.M
	if cjE < 0 {
		goto u
	}
	aKv = m.G1
	cjF = *(*int32)(unsafe.Add(a, uint32(aKv)+uint32(_consts[409])))
	cjG = *(*int32)(unsafe.Add(a, uint32(aKv)+uint32(_consts[818])))
	cjH = m.Env.PyDict_SetItem(m, ae, cjF, cjG)
	a = m.M
	if cjH < 0 {
		goto u
	}
	aKw = m.G1
	cjI = *(*int32)(unsafe.Add(a, uint32(aKw)+uint32(_consts[388])))
	cjJ = *(*int32)(unsafe.Add(a, uint32(aKw)+uint32(_consts[819])))
	cjK = m.Env.PyDict_SetItem(m, ae, cjI, cjJ)
	a = m.M
	if cjK < 0 {
		goto u
	}
	aKx = m.G1
	cjL = *(*int32)(unsafe.Add(a, uint32(aKx)+uint32(_consts[400])))
	cjM = *(*int32)(unsafe.Add(a, uint32(aKx)+uint32(_consts[820])))
	cjN = m.Env.PyDict_SetItem(m, ae, cjL, cjM)
	a = m.M
	if cjN < 0 {
		goto u
	}
	aKy = m.G1
	cjO = *(*int32)(unsafe.Add(a, uint32(aKy)+uint32(_consts[186])))
	cjP = *(*int32)(unsafe.Add(a, uint32(aKy)+uint32(_consts[821])))
	cjQ = m.Env.PyDict_SetItem(m, ae, cjO, cjP)
	a = m.M
	if cjQ < 0 {
		goto u
	}
	aKz = m.G1
	cjR = *(*int32)(unsafe.Add(a, uint32(aKz)+uint32(_consts[389])))
	cjS = *(*int32)(unsafe.Add(a, uint32(aKz)+uint32(_consts[822])))
	cjT = m.Env.PyDict_SetItem(m, ae, cjR, cjS)
	a = m.M
	if cjT < 0 {
		goto u
	}
	aKA = m.G1
	cjU = *(*int32)(unsafe.Add(a, uint32(aKA)+uint32(_consts[293])))
	cjV = *(*int32)(unsafe.Add(a, uint32(aKA)+uint32(_consts[823])))
	cjW = m.Env.PyDict_SetItem(m, ae, cjU, cjV)
	a = m.M
	if cjW < 0 {
		goto u
	}
	aKB = m.G1
	cjX = *(*int32)(unsafe.Add(a, uint32(aKB)+uint32(_consts[294])))
	cjY = *(*int32)(unsafe.Add(a, uint32(aKB)+uint32(_consts[824])))
	cjZ = m.Env.PyDict_SetItem(m, ae, cjX, cjY)
	a = m.M
	if cjZ < 0 {
		goto u
	}
	aKC = m.G1
	cj0 = *(*int32)(unsafe.Add(a, uint32(aKC)+uint32(_consts[295])))
	cj1 = *(*int32)(unsafe.Add(a, uint32(aKC)+uint32(_consts[825])))
	cj2 = m.Env.PyDict_SetItem(m, ae, cj0, cj1)
	a = m.M
	if cj2 < 0 {
		goto u
	}
	aKD = m.G1
	cj3 = *(*int32)(unsafe.Add(a, uint32(aKD)+uint32(_consts[296])))
	cj4 = *(*int32)(unsafe.Add(a, uint32(aKD)+uint32(_consts[826])))
	cj5 = m.Env.PyDict_SetItem(m, ae, cj3, cj4)
	a = m.M
	if cj5 < 0 {
		goto u
	}
	aKE = m.G1
	cj6 = *(*int32)(unsafe.Add(a, uint32(aKE)+uint32(_consts[297])))
	cj7 = *(*int32)(unsafe.Add(a, uint32(aKE)+uint32(_consts[827])))
	cj8 = m.Env.PyDict_SetItem(m, ae, cj6, cj7)
	a = m.M
	if cj8 < 0 {
		goto u
	}
	aKF = m.G1
	cj9 = *(*int32)(unsafe.Add(a, uint32(aKF)+uint32(_consts[298])))
	cka = *(*int32)(unsafe.Add(a, uint32(aKF)+uint32(_consts[828])))
	ckb = m.Env.PyDict_SetItem(m, ae, cj9, cka)
	a = m.M
	if ckb < 0 {
		goto u
	}
	aKG = m.G1
	ckc = *(*int32)(unsafe.Add(a, uint32(aKG)+uint32(_consts[390])))
	ckd = *(*int32)(unsafe.Add(a, uint32(aKG)+uint32(_consts[829])))
	cke = m.Env.PyDict_SetItem(m, ae, ckc, ckd)
	a = m.M
	if cke < 0 {
		goto u
	}
	aKH = m.G1
	ckf = *(*int32)(unsafe.Add(a, uint32(aKH)+uint32(_consts[290])))
	ckg = *(*int32)(unsafe.Add(a, uint32(aKH)+uint32(_consts[830])))
	ckh = m.Env.PyDict_SetItem(m, ae, ckf, ckg)
	a = m.M
	if ckh < 0 {
		goto u
	}
	aKI = m.G1
	cki = *(*int32)(unsafe.Add(a, uint32(aKI)+uint32(_consts[318])))
	ckj = *(*int32)(unsafe.Add(a, uint32(aKI)+uint32(_consts[831])))
	ckk = m.Env.PyDict_SetItem(m, ae, cki, ckj)
	a = m.M
	if ckk < 0 {
		goto u
	}
	aKJ = m.G1
	ckl = *(*int32)(unsafe.Add(a, uint32(aKJ)+uint32(_consts[391])))
	ckm = *(*int32)(unsafe.Add(a, uint32(aKJ)+uint32(_consts[832])))
	ckn = m.Env.PyDict_SetItem(m, ae, ckl, ckm)
	a = m.M
	if ckn < 0 {
		goto u
	}
	aKK = m.G1
	cko = *(*int32)(unsafe.Add(a, uint32(aKK)+uint32(_consts[393])))
	ckp = *(*int32)(unsafe.Add(a, uint32(aKK)+uint32(_consts[833])))
	ckq = m.Env.PyDict_SetItem(m, ae, cko, ckp)
	a = m.M
	if ckq < 0 {
		goto u
	}
	aKL = m.G1
	ckr = *(*int32)(unsafe.Add(a, uint32(aKL)+uint32(_consts[395])))
	cks = *(*int32)(unsafe.Add(a, uint32(aKL)+uint32(_consts[721])))
	ckt = m.Env.PyDict_SetItem(m, ae, ckr, cks)
	a = m.M
	if ckt < 0 {
		goto u
	}
	aKM = m.G1
	cku = *(*int32)(unsafe.Add(a, uint32(aKM)+uint32(_consts[397])))
	ckv = *(*int32)(unsafe.Add(a, uint32(aKM)+uint32(_consts[723])))
	ckw = m.Env.PyDict_SetItem(m, ae, cku, ckv)
	a = m.M
	if ckw < 0 {
		goto u
	}
	aKN = m.G1
	ckx = *(*int32)(unsafe.Add(a, uint32(aKN)+uint32(_consts[306])))
	cky = *(*int32)(unsafe.Add(a, uint32(aKN)+uint32(_consts[724])))
	ckz = m.Env.PyDict_SetItem(m, ae, ckx, cky)
	a = m.M
	if ckz < 0 {
		goto u
	}
	aKO = m.G1
	ckA = *(*int32)(unsafe.Add(a, uint32(aKO)+uint32(_consts[192])))
	ckB = *(*int32)(unsafe.Add(a, uint32(aKO)+uint32(_consts[780])))
	ckC = m.Env.PyDict_SetItem(m, ae, ckA, ckB)
	a = m.M
	if ckC < 0 {
		goto u
	}
	zl = m.G1
	H5 = 0
	ckD = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[855])))
	ckE = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[189])))
	ckF = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[1])))
	ckG = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[856])))
	bq = Fn6209(m, zl+799376, H5, ckD, H5, ckE, ckF, ckG)
	a = m.M
	if bq == H5 {
		goto u
	}
	ckH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bq)
	a = m.M
	ckI = m.G1
	ckJ = *(*int32)(unsafe.Add(a, uint32(ckI)+uint32(_consts[793])))
	aKP = m.Env.PyObject_CallObject(m, ckJ, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bq)+56)) = aKP
	if aKP == 0 {
		B7 = 6757
		goto bW
	}
	ckK = m.G1
	ckL = *(*int32)(unsafe.Add(a, uint32(ckK)+uint32(_consts[93])))
	zm = Fn6204(m, ckL)
	a = m.M
	if zm == 0 {
		goto hF
	}
	ckM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ckM
	aKQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aKQ
	aKR = Fn6211(m, zm, b+52, -2147483647, aKQ)
	a = m.M
	aKS = *(*int32)(unsafe.Add(a, uint32(zm)))
	if 1073741823 < aKS {
		goto q3
	}
	aKT = aKS + -1
	*(*int32)(unsafe.Add(a, uint32(zm))) = aKT
	if aKT != 0 {
		goto q3
	}
	m.Env.X_Py_Dealloc(m, zm)
	a = m.M
q3:
	if aKR == 0 {
		goto hF
	}
	ckN = *(*int32)(unsafe.Add(a, uint32(bq)+56))
	*(*int32)(unsafe.Add(a, uint32(ckN)+8)) = aKR
	ckO = m.G1
	ckP = *(*int32)(unsafe.Add(a, uint32(ckO)+uint32(_consts[93])))
	si = Fn6204(m, ckP)
	a = m.M
	if si == 0 {
		goto hG
	}
	ckQ = m.G1
	ckR = *(*int32)(unsafe.Add(a, uint32(ckQ)+uint32(_consts[163])))
	zn = Fn6204(m, ckR)
	a = m.M
	if zn == 0 {
		aL8 = 7036
		aL9 = si
		goto hE
	}
	aKU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aKU
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = zn
	aKV = Fn6211(m, si, b+52, -2147483647, aKU)
	a = m.M
	aKW = *(*int32)(unsafe.Add(a, uint32(zn)))
	if 1073741823 < aKW {
		goto q4
	}
	aKX = aKW + -1
	*(*int32)(unsafe.Add(a, uint32(zn))) = aKX
	if aKX != 0 {
		goto q4
	}
	m.Env.X_Py_Dealloc(m, zn)
	a = m.M
q4:
	aKY = *(*int32)(unsafe.Add(a, uint32(si)))
	if 1073741823 < aKY {
		goto q5
	}
	aKZ = aKY + -1
	*(*int32)(unsafe.Add(a, uint32(si))) = aKZ
	if aKZ != 0 {
		goto q5
	}
	m.Env.X_Py_Dealloc(m, si)
	a = m.M
q5:
	if aKV == 0 {
		goto hG
	}
	ckS = *(*int32)(unsafe.Add(a, uint32(bq)+56))
	*(*int32)(unsafe.Add(a, uint32(ckS)+12)) = aKV
	ckT = m.G1
	ckU = *(*int32)(unsafe.Add(a, uint32(ckT)+uint32(_consts[93])))
	sj = Fn6204(m, ckU)
	a = m.M
	if sj == 0 {
		B7 = 7087
		goto bW
	}
	ckV = m.G1
	ckW = *(*int32)(unsafe.Add(a, uint32(ckV)+uint32(_consts[138])))
	zo = Fn6204(m, ckW)
	a = m.M
	if zo == 0 {
		H6 = 0
		di = 7087
		dj = H6
		dk = H6
		dl = bq
		dm = H6
		dn = ae
		do = sj
		goto T
	}
	aK0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aK0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = zo
	aK1 = Fn6211(m, sj, b+52, -2147483647, aK0)
	a = m.M
	aK2 = *(*int32)(unsafe.Add(a, uint32(zo)))
	if 1073741823 < aK2 {
		goto q6
	}
	aK3 = aK2 + -1
	*(*int32)(unsafe.Add(a, uint32(zo))) = aK3
	if aK3 != 0 {
		goto q6
	}
	m.Env.X_Py_Dealloc(m, zo)
	a = m.M
q6:
	aK4 = *(*int32)(unsafe.Add(a, uint32(sj)))
	if 1073741823 < aK4 {
		goto q7
	}
	aK5 = aK4 + -1
	*(*int32)(unsafe.Add(a, uint32(sj))) = aK5
	if aK5 != 0 {
		goto q7
	}
	m.Env.X_Py_Dealloc(m, sj)
	a = m.M
q7:
	if aK1 == 0 {
		aK6 = 0
		am = 7087
		an = aK6
		ao = bq
		ap = aK6
		aq = ae
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(bq)+76)) = ae
	ckX = *(*int32)(unsafe.Add(a, uint32(bq)+56))
	*(*int32)(unsafe.Add(a, uint32(ckX)+16)) = aK1
	ckY = m.G2
	*(*int32)(unsafe.Add(a, uint32(bq)+72)) = ckY + 3359
	zp = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < zp {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = zp + 1
	if zp == 1073741823 {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = zp
	if zp != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
fg:
	ckZ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ck0 = m.G9
	ck1 = m.G1
	aK7 = *(*int32)(unsafe.Add(a, uint32(ck1)+uint32(_consts[857])))
	if ckZ != ck0 {
		goto Cw
	}
	ck2 = m.Env.PyDict_SetItem(m, B, aK7, bq)
	a = m.M
	aK8 = ck2
Cx:
	if 0 <= aK8 {
		goto Cy
	}
	S = 6757
	T = bq
	goto e
Cw:
	ck3 = m.Env.PyObject_SetItem(m, B, aK7, bq)
	a = m.M
	aK8 = ck3
	goto Cx
Cy:
	aK9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < aK9 {
		goto q8
	}
	aLa = aK9 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = aLa
	if aLa != 0 {
		goto q8
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
q8:
	i3 = m.Env.PyDict_New(m)
	a = m.M
	if i3 == 0 {
		ag = 7166
		ah = 1
		goto j
	}
	aLb = m.G1
	ck4 = *(*int32)(unsafe.Add(a, uint32(aLb)+uint32(_consts[192])))
	ck5 = *(*int32)(unsafe.Add(a, uint32(aLb)+uint32(_consts[193])))
	ck6 = m.Env.PyDict_SetItem(m, i3, ck4, ck5)
	a = m.M
	if ck6 < 0 {
		goto hH
	}
	zq = m.G1
	ck7 = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[858])))
	aLc = 0
	ck8 = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[189])))
	ck9 = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[1])))
	cla = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[859])))
	gl = Fn6209(m, zq+799392, 8, ck7, aLc, ck8, ck9, cla)
	a = m.M
	if gl == aLc {
		goto hH
	}
	clb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gl)+76)) = i3
	zr = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < zr {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(i3))) = zr + 1
	if zr == 1073741823 {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(i3))) = zr
	if zr != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, i3)
	a = m.M
fh:
	clc = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cld = m.G9
	cle = m.G1
	aLd = *(*int32)(unsafe.Add(a, uint32(cle)+uint32(_consts[860])))
	if clc != cld {
		goto Cz
	}
	clf = m.Env.PyDict_SetItem(m, B, aLd, gl)
	a = m.M
	aLe = clf
CA:
	if 0 <= aLe {
		goto CB
	}
	aLf = 0
	aM = aLf
	aN = 7166
	aO = 1
	aP = gl
	aQ = aLf
	goto B
Cz:
	clg = m.Env.PyObject_SetItem(m, B, aLd, gl)
	a = m.M
	aLe = clg
	goto CA
CB:
	aLg = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < aLg {
		goto q9
	}
	aLh = aLg + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = aLh
	if aLh != 0 {
		goto q9
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
q9:
	i4 = m.Env.PyDict_New(m)
	a = m.M
	if i4 == 0 {
		ag = 7182
		ah = 1
		goto j
	}
	aLi = m.G1
	clh = *(*int32)(unsafe.Add(a, uint32(aLi)+uint32(_consts[192])))
	cli = *(*int32)(unsafe.Add(a, uint32(aLi)+uint32(_consts[193])))
	clj = m.Env.PyDict_SetItem(m, i4, clh, cli)
	a = m.M
	if clj < 0 {
		goto hI
	}
	zs = m.G1
	clk = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[861])))
	aLj = 0
	cll = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[189])))
	clm = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[1])))
	cln = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[862])))
	gm = Fn6209(m, zs+799408, 8, clk, aLj, cll, clm, cln)
	a = m.M
	if gm == aLj {
		goto hI
	}
	clo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gm)+76)) = i4
	zt = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < zt {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(i4))) = zt + 1
	if zt == 1073741823 {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(i4))) = zt
	if zt != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, i4)
	a = m.M
fi:
	clp = *(*int32)(unsafe.Add(a, uint32(B)+4))
	clq = m.G9
	clr = m.G1
	aLk = *(*int32)(unsafe.Add(a, uint32(clr)+uint32(_consts[863])))
	if clp != clq {
		goto CC
	}
	cls = m.Env.PyDict_SetItem(m, B, aLk, gm)
	a = m.M
	aLl = cls
CD:
	if 0 <= aLl {
		goto CE
	}
	S = 7182
	T = gm
	goto e
CC:
	clt = m.Env.PyObject_SetItem(m, B, aLk, gm)
	a = m.M
	aLl = clt
	goto CD
CE:
	aLm = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < aLm {
		goto ra
	}
	aLn = aLm + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = aLn
	if aLn != 0 {
		goto ra
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
ra:
	ef = m.Env.PyDict_New(m)
	a = m.M
	if ef == 0 {
		ag = 7198
		ah = 1
		goto j
	}
	aLo = m.G1
	clu = *(*int32)(unsafe.Add(a, uint32(aLo)+uint32(_consts[864])))
	clv = *(*int32)(unsafe.Add(a, uint32(aLo)+uint32(_consts[321])))
	clw = m.Env.PyDict_SetItem(m, ef, clu, clv)
	a = m.M
	if clw < 0 {
		goto bX
	}
	aLp = m.G1
	clx = *(*int32)(unsafe.Add(a, uint32(aLp)+uint32(_consts[201])))
	cly = *(*int32)(unsafe.Add(a, uint32(aLp)+uint32(_consts[865])))
	clz = m.Env.PyDict_SetItem(m, ef, clx, cly)
	a = m.M
	if clz < 0 {
		goto bX
	}
	aLq = m.G1
	clA = *(*int32)(unsafe.Add(a, uint32(aLq)+uint32(_consts[192])))
	clB = *(*int32)(unsafe.Add(a, uint32(aLq)+uint32(_consts[193])))
	clC = m.Env.PyDict_SetItem(m, ef, clA, clB)
	a = m.M
	if clC < 0 {
		goto bX
	}
	zu = m.G1
	H7 = 0
	clD = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[866])))
	clE = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[189])))
	clF = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[1])))
	clG = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[867])))
	gn = Fn6209(m, zu+799424, H7, clD, H7, clE, clF, clG)
	a = m.M
	if gn == H7 {
		goto bX
	}
	clH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gn)+76)) = ef
	zv = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < zv {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = zv + 1
	if zv == 1073741823 {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = zv
	if zv != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
fj:
	clI = *(*int32)(unsafe.Add(a, uint32(B)+4))
	clJ = m.G9
	clK = m.G1
	aLr = *(*int32)(unsafe.Add(a, uint32(clK)+uint32(_consts[868])))
	if clI != clJ {
		goto CF
	}
	clL = m.Env.PyDict_SetItem(m, B, aLr, gn)
	a = m.M
	aLs = clL
CG:
	if 0 <= aLs {
		goto CH
	}
	aLt = 0
	aM = aLt
	aN = 7198
	aO = 1
	aP = gn
	aQ = aLt
	goto B
CF:
	clM = m.Env.PyObject_SetItem(m, B, aLr, gn)
	a = m.M
	aLs = clM
	goto CG
CH:
	aLu = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < aLu {
		goto rb
	}
	aLv = aLu + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = aLv
	if aLv != 0 {
		goto rb
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
rb:
	clN = m.G1
	clO = *(*int32)(unsafe.Add(a, uint32(clN)+uint32(_consts[186])))
	zw = Fn6204(m, clO)
	a = m.M
	if zw == 0 {
		goto hJ
	}
	aLw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aLw
	clP = m.G1
	clQ = *(*int32)(unsafe.Add(a, uint32(clP)+uint32(_consts[869])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = clQ
	sk = Fn6211(m, zw, b+52, -2147483647, aLw)
	a = m.M
	aLx = *(*int32)(unsafe.Add(a, uint32(zw)))
	if 1073741823 < aLx {
		goto rc
	}
	aLy = aLx + -1
	*(*int32)(unsafe.Add(a, uint32(zw))) = aLy
	if aLy != 0 {
		goto rc
	}
	m.Env.X_Py_Dealloc(m, zw)
	a = m.M
rc:
	if sk == 0 {
		H8 = 0
		aM = H8
		aN = 7217
		aO = 1
		aP = H8
		aQ = H8
		goto B
	}
	gp = m.Env.PyDict_New(m)
	a = m.M
	if gp == 0 {
		aLz = 0
		aL2 = aLz
		aL3 = 7217
		aL4 = 1
		aL5 = aLz
		goto hK
	}
	aLA = m.G1
	clR = *(*int32)(unsafe.Add(a, uint32(aLA)+uint32(_consts[864])))
	clS = *(*int32)(unsafe.Add(a, uint32(aLA)+uint32(_consts[870])))
	clT = m.Env.PyDict_SetItem(m, gp, clR, clS)
	a = m.M
	if clT < 0 {
		goto dd
	}
	aLB = m.G1
	clU = *(*int32)(unsafe.Add(a, uint32(aLB)+uint32(_consts[192])))
	clV = *(*int32)(unsafe.Add(a, uint32(aLB)+uint32(_consts[780])))
	clW = m.Env.PyDict_SetItem(m, gp, clU, clV)
	a = m.M
	if clW < 0 {
		goto dd
	}
	zx = m.G1
	H9 = 0
	clX = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[871])))
	clY = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[189])))
	clZ = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[1])))
	cl0 = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[872])))
	nq = Fn6209(m, zx+799440, H9, clX, H9, clY, clZ, cl0)
	a = m.M
	if nq == H9 {
		goto dd
	}
	cl1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nq)+76)) = gp
	zy = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < zy {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(gp))) = zy + 1
	if zy == 1073741823 {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(gp))) = zy
	if zy != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
fk:
	aLC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aLC
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nq
	nr = Fn6211(m, sk, b+52, -2147483647, aLC)
	a = m.M
	aLD = *(*int32)(unsafe.Add(a, uint32(nq)))
	if 1073741823 < aLD {
		goto rd
	}
	aLE = aLD + -1
	*(*int32)(unsafe.Add(a, uint32(nq))) = aLE
	if aLE != 0 {
		goto rd
	}
	m.Env.X_Py_Dealloc(m, nq)
	a = m.M
rd:
	aLF = *(*int32)(unsafe.Add(a, uint32(sk)))
	if 1073741823 < aLF {
		goto re
	}
	aLG = aLF + -1
	*(*int32)(unsafe.Add(a, uint32(sk))) = aLG
	if aLG != 0 {
		goto re
	}
	m.Env.X_Py_Dealloc(m, sk)
	a = m.M
re:
	if nr == 0 {
		goto hJ
	}
	cl2 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cl3 = m.G9
	cl4 = m.G1
	aLH = *(*int32)(unsafe.Add(a, uint32(cl4)+uint32(_consts[873])))
	if cl2 != cl3 {
		goto CI
	}
	cl5 = m.Env.PyDict_SetItem(m, B, aLH, nr)
	a = m.M
	aLI = cl5
CJ:
	if 0 <= aLI {
		goto CK
	}
	aLJ = 0
	aM = aLJ
	aN = 7217
	aO = 1
	aP = nr
	aQ = aLJ
	goto B
CI:
	cl6 = m.Env.PyObject_SetItem(m, B, aLH, nr)
	a = m.M
	aLI = cl6
	goto CJ
CK:
	aLK = *(*int32)(unsafe.Add(a, uint32(nr)))
	if 1073741823 < aLK {
		goto rf
	}
	aLL = aLK + -1
	*(*int32)(unsafe.Add(a, uint32(nr))) = aLL
	if aLL != 0 {
		goto rf
	}
	m.Env.X_Py_Dealloc(m, nr)
	a = m.M
rf:
	cl7 = m.G1
	cl8 = *(*int32)(unsafe.Add(a, uint32(cl7)+uint32(_consts[697])))
	i5 = Fn6210(m, c8, cl8, cc, B)
	a = m.M
	if i5 == 0 {
		ag = 2635
		ah = 1
		goto j
	}
	cl9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i5)
	a = m.M
	Fn6213(m, d8, i5)
	a = m.M
	aLM = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < aLM {
		goto rg
	}
	aLN = aLM + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = aLN
	if aLN != 0 {
		goto rg
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
rg:
	aLO = m.G1
	cma = *(*int32)(unsafe.Add(a, uint32(aLO)+uint32(_consts[1])))
	cmb = *(*int32)(unsafe.Add(a, uint32(aLO)+uint32(_consts[697])))
	cmc = m.Env.PyDict_SetItem(m, cma, cmb, i5)
	a = m.M
	if !(0 <= cmc) {
		zz = 0
		e = zz
		d = b
		o = 2635
		p = 1
		f = B
		g = i5
		h = zz
		i = zz
		j = zz
		k = cc
		l = zz
		n = c8
		goto a
	}
	aLP = *(*int32)(unsafe.Add(a, uint32(i5)))
	if 1073741823 < aLP {
		goto rh
	}
	aLQ = aLP + -1
	*(*int32)(unsafe.Add(a, uint32(i5))) = aLQ
	if aLQ != 0 {
		goto rh
	}
	m.Env.X_Py_Dealloc(m, i5)
	a = m.M
rh:
	aLR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aLR {
		goto ri
	}
	aLS = aLR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aLS
	if aLS != 0 {
		goto ri
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ri:
	aLT = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < aLT {
		goto rj
	}
	aLU = aLT + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = aLU
	if aLU != 0 {
		goto rj
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
rj:
	aLV = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < aLV {
		goto rk
	}
	aLW = aLV + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = aLW
	if aLW != 0 {
		goto rk
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
rk:
	sl = m.Env.PyDict_New(m)
	a = m.M
	if sl == 0 {
		aLX = 1
		ax = aLX
		ay = aLX
		goto x
	}
	aLY = m.G1
	cmd = *(*int32)(unsafe.Add(a, uint32(aLY)+uint32(_consts[1])))
	cme = *(*int32)(unsafe.Add(a, uint32(aLY)+uint32(_consts[874])))
	cmf = m.Env.PyDict_SetItem(m, cmd, cme, sl)
	a = m.M
	if !(0 <= cmf) {
		aLZ = 1
		i6 = 0
		e = i6
		d = b
		o = aLZ
		p = aLZ
		f = i6
		g = i6
		h = i6
		i = i6
		j = i6
		k = sl
		l = i6
		n = i6
		goto a
	}
	aL0 = *(*int32)(unsafe.Add(a, uint32(sl)))
	if 1073741823 < aL0 {
		gz = b
		goto ai
	}
	aL1 = aL0 + -1
	*(*int32)(unsafe.Add(a, uint32(sl))) = aL1
	if aL1 != 0 {
		gz = b
		goto ai
	}
	m.Env.X_Py_Dealloc(m, sl)
	a = m.M
	gz = b
	goto ai
fx:
	e = w
	d = b
	o = r
	p = 1
	f = s
	g = y
	h = z
	i = t
	j = u
	k = v
	l = A
	n = x
	goto a
rr:
	cmn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cmn != 0 {
		gz = d
		goto ai
	}
	cmo = m.G1
	cmp = m.G3
	cmq = *(*int32)(unsafe.Add(a, uint32(cmp)))
	m.Env.PyErr_SetString(m, cmq, cmo+57617)
	a = m.M
	gz = d
	goto ai
rt:
	aRh = 0
	goto ru
}
