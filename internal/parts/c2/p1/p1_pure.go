//go:build !arm64 && !amd64

package p1

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p0"
	"unsafe"
)

func Fn9599(m *base.Module, l0 int32) int32 {
	a := m.M
	var zb, aT4, b, aT5, Mm, aT6, aT7, aT8, Mn, Mo, zc, mc, Mp, Mq, Mr, Ms int32
	var Mt, Mu, Dv, aT9, aUa, aUb, aUc, Dw, Mv, Dx, Mw, aUd, Dy, aUe, Dz, aUf int32
	var Mx, DA, My, Mz, DB, MA, MB, DC, cm, sP, MC, MD, DD, aUg, aUh, md int32
	var zd, iM, aUi, aUj, ME, MF, aUk, MG, MH, DE, sQ, aUl, aUm, DF, ze, DG int32
	var DH, zf, zg, DI, DJ, zh, DK, aUn, aUo, MI, MJ, zi, aUp, zj, MK, ML int32
	var aUq, MM, MN, DL, zk, MO, aUr, MP, MQ, DM, MR, MS, MT, MU, MV, DN int32
	var aUs, aUt, aUu, MW, aUv, me, zl, DO, DP, aUw, aUx, aUy, MX, MY, DQ, aUz int32
	var aUA, MZ, sR, M0, M1, M2, M3, aUB, aUC, M4, aUD, aUE, DR, M5, aUF, M6 int32
	var aUG, aUH, aUI, M7, DS, aUJ, aUK, aUL, aUM, DT, M8, aUN, aUO, M9, Na, aUP int32
	var aUQ, Nb, aUR, Nc, aUS, Nd, aUT, aUU, Ne, zm, aUV, aUW, aUX, Nf, aUY, Ng int32
	var aUZ, Nh, aU0, Ni, aU1, Nj, aU2, Nk, aU3, sS, aU4, aU5, mf, Nl, Nm, aU6 int32
	var aU7, aU8, Nn, No, sT, aU9, aVa, mg, Np, Nq, aVb, aVc, aVd, Nr, Ns, sU int32
	var aVe, aVf, mh, Nt, Nu, aVg, aVh, aVi, Nv, Nw, sV, aVj, aVk, mi, Nx, Ny int32
	var aVl, aVm, aVn, Nz, NA, sW, aVo, aVp, mj, NB, NC, aVq, aVr, aVs, ND, NE int32
	var zn, aVt, aVu, aVv, DU, aVw, mk, NF, DV, aVx, aVy, aVz, NG, aVA, ml, aVB int32
	var aVC, aVD, aVE, aVF, NH, NI, NJ, NK, NL, NM, NN, aVG, NO, DW, mm, NP int32
	var NQ, aVH, aVI, NR, aVJ, mn, aVK, aVL, aVM, aVN, aVO, NS, NT, NU, NV, NW int32
	var NX, NY, NZ, aVP, DX, N0, aVQ, mo, N1, aVR, N2, mp, N3, aVS, aVT, aVU int32
	var N4, N5, N6, N7, N8, aVV, DY, N9, aVW, iN, Oa, aVX, Ob, mq, Oc, aVY int32
	var aVZ, aV0, Od, Oe, Of, Og, Oh, aV1, DZ, Oi, aV2, iO, Oj, aV3, Ok, mr int32
	var Ol, aV4, aV5, aV6, Om, On, Oo, Op, Oq, aV7, D0, Or, aV8, iP, Os, aV9 int32
	var Ot, ms, Ou, aWa, aWb, aWc, Ov, Ow, Ox, Oy, Oz, aWd, D1, D2, aWe, iQ int32
	var OA, aWf, OB, mt, OC, aWg, aWh, aWi, OD, OE, OF, OG, ep, aWj, aWk, aWl int32
	var aWm, aWn, aWo, aWp, D3, aWq, mu, OH, gl, aWr, aWs, aWt, aWu, aWv, aWw, aWx int32
	var OI, aWy, mv, aWz, aWA, aWB, aWC, aWD, OJ, OK, OL, OM, ON, OO, OP, aWE int32
	var D4, zo, aWF, iR, OQ, aWG, OR, mw, OS, aWH, aWI, aWJ, OT, OU, OV, OW int32
	var sX, aWK, aWL, mx, OX, OY, aWM, aWN, aWO, OZ, O0, zp, aWP, aWQ, aWR, D5 int32
	var aWS, my, O1, D6, aWT, aWU, aWV, O2, aWW, mz, aWX, aWY, aWZ, aW0, aW1, O3 int32
	var O4, O5, O6, O7, O8, sY, aW2, aW3, aW4, aW5, D7, aW6, mA, O9, zq, aW7 int32
	var aW8, aW9, aXa, Pa, aXb, mB, aXc, aXd, aXe, aXf, aXg, Pb, Pc, Pd, Pe, Pf int32
	var Pg, mC, aXh, aXi, aXj, aXk, aXl, D8, aXm, mD, Ph, sZ, aXn, aXo, aXp, aXq int32
	var aXr, Pi, aXs, mE, aXt, aXu, aXv, aXw, aXx, Pj, Pk, Pl, Pm, Pn, Po, s0 int32
	var aXy, aXz, aXA, Pp, aXB, aXC, mF, Pq, D9, aXD, aXE, aXF, Pr, aXG, mG, aXH int32
	var aXI, aXJ, aXK, aXL, Ps, Pt, Pu, Pv, Pw, Px, Ea, aXM, Eb, aXN, aXO, iS int32
	var Py, Pz, aXP, PA, mH, PB, aXQ, aXR, aXS, PC, PD, PE, PF, Ec, PG, aXT int32
	var aXU, mI, PH, PI, aXV, PJ, aXW, mJ, aXX, aXY, aXZ, aX0, aX1, PK, PL, PM int32
	var PN, PO, PP, PQ, Ed, aX2, Ee, aX3, aX4, iT, PR, PS, aX5, PT, mK, PU int32
	var aX6, aX7, aX8, PV, PW, PX, PY, Ef, aX9, Eg, aYa, aYb, iU, PZ, P0, aYc int32
	var P1, mL, P2, aYd, aYe, aYf, P3, P4, P5, P6, Eh, aYg, aH, aYh, aYi, iV int32
	var P7, P8, aYj, P9, mM, Qa, aYk, aYl, aYm, Qb, Qc, Qd, Qe, Qf, aYn, aYo int32
	var di, aYp, aYq, aYr, aYs, Qg, Qh, Qi, Qj, Qk, Ql, Ei, aYt, aYu, Qm, aYv int32
	var iW, Qn, aYw, Qo, mN, Qp, aYx, aYy, aYz, Qq, Qr, Qs, Qt, Ej, Ek, aYA int32
	var aYB, aYC, aYD, Qu, aYE, aYF, s1, Qv, aYG, aYH, mO, Qw, Qx, Qy, Qz, aYI int32
	var aYJ, aYK, QA, QB, aYL, aYM, gm, QC, aYN, QD, aYO, QE, aYP, aYQ, gn, QF int32
	var QG, aYR, aYS, mP, QH, bi, QI, QJ, QK, QL, QM, bj, QN, QO, b6, s2 int32
	var El, QP, aYT, aYU, aO, QQ, aYV, aYW, QR, QS, gp, QT, QU, aYX, aYY, aYZ int32
	var aY0, aY1, aY2, QV, aY3, aY4, QW, QX, QY, QZ, aY5, aY6, aY7, Q0, aY8, aY9 int32
	var aZa, aZb, Q1, Em, gq, Q2, Q3, aZc, aZd, aZe, zr, s3, aZf, aZg, aZh, aZi int32
	var eq, aZj, s4, aZk, aZl, aZm, Q4, aZn, aZo, Q5, Q6, zs, Q7, Q8, aZp, aZq int32
	var gr, aZr, zt, aZs, aZt, gs, aZu, Q9, aZv, Ra, aZw, aZx, mQ, En, Rb, Rc int32
	var zu, mR, Rd, Re, Rf, Rg, aZy, aZz, aZA, Rh, Ri, Rj, Rk, Rl, Rm, Rn int32
	var Ro, Rp, Rq, aZB, aZC, gt, Rr, Rs, aZD, aZE, s5, mS, Rt, Ru, aZF, mT int32
	var Rv, Rw, mU, Rx, Ry, Rz, RA, RB, RC, aZG, aZH, aZI, RD, RE, bk, RF int32
	var RG, aZJ, aZK, aZL, aZM, RH, aZN, aZO, aZP, aZQ, RI, aZR, aZS, aZT, aZU, RJ int32
	var aZV, aZW, aZX, aZY, RK, aZZ, aZ0, aZ1, aZ2, Eo, aZ3, aZ4, aZ5, aZ6, bI, RL int32
	var RM, aZ7, aZ8, aZ9, RN, RO, a0a, a0b, a0c, RP, RQ, a0d, a0e, a0f, RR, RS int32
	var a0g, a0h, a0i, RT, RU, a0j, a0k, a0l, RV, RW, a0m, a0n, a0o, RX, RY, a0p int32
	var a0q, a0r, zv, s6, a0s, a0t, a0u, a0v, er, a0w, RZ, R0, R1, R2, R3, R4 int32
	var R5, R6, a0x, a0y, a0z, R7, R8, a0A, a0B, es, R9, Ep, a0C, a0D, gu, a0E int32
	var Sa, a0F, Sb, a0G, a0H, mV, s7, Sc, Sd, Eq, a0I, a0J, mW, Se, Sf, a0K int32
	var mX, s8, Sg, Sh, mY, Si, Sj, Sk, Sl, Sm, Sn, a0L, a0M, a0N, So, Sp int32
	var Er, Sq, a0O, a0P, dj, a0Q, a0R, gv, a0S, Sr, a0T, Ss, a0U, a0V, mZ, St int32
	var Su, Sv, a0W, a0X, m0, Sw, Sx, a0Y, m1, Sy, Sz, m2, SA, SB, SC, SD int32
	var SE, SF, a0Z, a00, a01, SG, SH, a02, a03, gw, SI, a04, a05, gx, a06, SJ int32
	var a07, SK, a08, a09, m3, SL, SM, a1a, a1b, m4, SN, SO, a1c, m5, m6, SP int32
	var SQ, m7, SR, SS, ST, SU, SV, SW, a1d, a1e, a1f, SX, SY, zw, zx, a1g int32
	var a1h, dk, a1i, a1j, gy, a1k, SZ, a1l, S0, a1m, a1n, m8, zy, S1, S2, S3 int32
	var a1o, a1p, m9, S4, S5, a1q, na, S6, S7, nb, nc, S8, S9, Ta, Tb, Tc int32
	var Td, a1r, a1s, a1t, Te, Tf, a1u, a1v, iX, Tg, Es, a1w, a1x, s9, nd, Th int32
	var Ti, a1y, ne, nf, Tj, Tk, ng, Tl, Tm, Tn, To, Tp, Tq, a1z, a1A, a1B int32
	var Tr, Ts, a1C, a1D, gz, Tt, a1E, Tu, a1F, Tv, a1G, a1H, iY, Tw, Tx, bJ int32
	var iZ, Ty, Tz, TA, a8, nh, TB, TC, ni, bl, Et, TD, a1I, a1J, ay, TE int32
	var ta, TF, a1K, a1L, zz, TG, TH, gA, TI, TJ, a1M, a1N, a1O, a1P, a1Q, a1R int32
	var TK, a1S, a1T, TL, TM, TN, TO, a1U, a1V, a1W, TP, a1X, a1Y, a1Z, a10, TQ int32
	var Eu, gB, TR, TS, a11, a12, a13, zA, tb, a14, a15, a16, a17, et, a18, tc int32
	var a19, a2a, a2b, TT, a2c, a2d, TU, TV, zB, TW, TX, zC, a2e, a2f, gC, a2g int32
	var a2h, a2i, gD, a2j, TY, a2k, TZ, a2l, a2m, nj, T1, T2, Ev, nk, T3, T4 int32
	var T5, T6, a2n, a2o, a2p, Ew, T7, T8, T9, Ua, Ub, Uc, Ud, Ue, Uf, Ug int32
	var az, bK, Uh, Ui, a2q, a2r, a2s, a2t, Uj, a2u, a2v, a2w, a2x, Uk, a2y, a2z int32
	var a2A, a2B, Ul, a2C, a2D, a2E, a2F, Um, a2G, a2H, a2I, a2J, Un, a2K, a2L, a2M int32
	var a2N, Ex, a2O, a2P, a2Q, a2R, bL, Uo, Up, a2S, a2T, a2U, Uq, Ur, a2V, a2W int32
	var a2X, Us, Ut, a2Y, a2Z, a20, Uu, Uv, a21, a22, a23, Uw, Ux, a24, a25, a26 int32
	var Uy, Uz, a27, a28, a29, UA, UB, a3a, a3b, a3c, UC, UD, a3d, a3e, a3f, zD int32
	var td, a3g, a3h, a3i, a3j, eu, a3k, UE, UF, UG, UH, UI, UJ, UK, UL, a3l int32
	var a3m, a3n, UM, UN, zE, zF, a3o, a3p, dl, a3q, a3r, gE, a3s, UO, a3t, UP int32
	var a3u, a3v, nl, zG, UQ, UR, US, a3w, a3x, nm, UT, UU, a3y, nn, UV, UW int32
	var no, UX, UY, UZ, U0, U1, U2, a3z, a3A, a3B, U3, U4, a3C, a3D, ev, U5 int32
	var a3E, a3F, gF, U6, a3G, U7, a3H, U8, a3I, a3J, np, U9, Va, a3K, a3L, nq int32
	var Vb, Vc, a3M, nr, Vd, Ve, ns, nt, Vf, Vg, Vh, Vi, Vj, Vk, a3N, a3O int32
	var a3P, Vl, Vm, a3Q, a3R, ew, Vn, Ey, a3S, a3T, gG, a3U, Vo, a3V, Vp, a3W int32
	var a3X, nu, te, Vq, Vr, Ez, a3Y, a3Z, nv, Vs, Vt, a30, nw, tf, Vu, Vv int32
	var nx, Vw, Vx, Vy, Vz, VA, VB, a31, a32, a33, VC, VD, EA, VE, a34, a35 int32
	var dm, a36, a37, gH, a38, VF, a39, VG, a4a, a4b, ny, VH, VI, VJ, a4c, a4d int32
	var nz, VK, VL, a4e, nA, VM, VN, nB, VO, VP, VQ, VR, VS, VT, a4f, a4g int32
	var a4h, VU, VV, a4i, a4j, ex, VW, zH, a4k, a4l, tg, a4m, zI, nC, VX, VY int32
	var a4n, nD, VZ, V0, nE, nF, V1, V2, V3, V4, V5, V6, a4o, a4p, a4q, V7 int32
	var V8, EB, EC, a4r, a4s, ey, a4t, a4u, th, a4v, V9, nG, Wa, Wb, a4w, nH int32
	var Wc, Wd, nI, We, Wf, Wg, Wh, Wi, Wj, a4x, a4y, a4z, Wk, Wl, cH, Wm int32
	var Wn, a4A, a4B, a4C, a4D, Wo, a4E, a4F, a4G, a4H, ED, a4I, a4J, a4K, a4L, ct int32
	var Wp, Wq, a4M, a4N, a4O, Wr, Ws, a4P, a4Q, a4R, Wt, Wu, a4S, a4T, a4U, Wv int32
	var Ww, a4V, a4W, a4X, ti, Wx, a4Y, a4Z, a40, a41, ez, a42, Wy, Wz, WA, WB int32
	var WC, WD, WE, WF, a43, a44, a45, WG, WH, tj, zJ, a46, a47, eA, a48, a49 int32
	var tk, nJ, WI, WJ, a5a, nK, zK, WK, WL, nL, WM, WN, WO, WP, WQ, WR int32
	var a5b, a5c, a5d, WS, WT, EE, WU, a5e, a5f, gI, a5g, WV, a5h, WW, a5i, a5j int32
	var i0, tl, WX, WY, WZ, bm, W0, W1, W2, ap, zL, W3, W4, O, ax, EF int32
	var EG, W5, a5k, a5l, B, zM, W6, a5m, a5n, zN, W7, W8, bY, W9, Xa, Xb int32
	var a5o, a5p, a5q, Xc, Xd, a5r, a5s, a5t, Xe, Xf, a5u, a5v, a5w, Xg, Xh, a5x int32
	var a5y, a5z, Xi, Xj, a5A, a5B, a5C, Xk, Xl, a5D, a5E, a5F, Xm, Xn, a5G, a5H int32
	var a5I, Xo, Xp, a5J, a5K, a5L, a5M, a5N, a5O, Xq, a5P, a5Q, Xr, Xs, Xt, Xu int32
	var a5R, a5S, a5T, Xv, a5U, a5V, a5W, a5X, Xw, Xx, a5Y, a5Z, a50, Xy, a51, a52 int32
	var a53, a54, Xz, XA, a55, a56, a57, XB, a58, a59, a6a, a6b, XC, XD, a6c, a6d int32
	var a6e, XE, a6f, a6g, a6h, a6i, XF, XG, a6j, a6k, a6l, XH, a6m, a6n, a6o, a6p int32
	var XI, XJ, a6q, a6r, a6s, XK, a6t, a6u, a6v, a6w, XL, XM, a6x, a6y, a6z, XN int32
	var a6A, a6B, a6C, a6D, XO, XP, a6E, a6F, a6G, XQ, a6H, a6I, a6J, a6K, XR, EH int32
	var gJ, tm, XS, XT, a6L, a6M, a6N, zO, tn, a6O, a6P, a6Q, a6R, eB, a6S, to int32
	var a6T, a6U, a6V, XU, a6W, a6X, XV, XW, XX, XY, a6Y, a6Z, cu, XZ, a60, zP int32
	var tp, a61, a62, gK, a63, X0, a64, X1, a65, a66, i1, EI, X2, X3, a67, EJ int32
	var a68, i2, X4, tq, X5, X6, X7, X8, X9, Ya, nM, Yb, Yc, Yd, Ye, a69 int32
	var a7a, a7b, EK, Yf, Yg, Yh, Yi, Yj, Yk, Yl, Ym, Yn, Yo, gL, aJ, Yp int32
	var Yq, a7c, a7d, a7e, a7f, Yr, a7g, a7h, a7i, a7j, Ys, a7k, a7l, a7m, a7n, Yt int32
	var a7o, a7p, a7q, a7r, Yu, a7s, a7t, a7u, a7v, Yv, a7w, a7x, a7y, a7z, a7A, a7B int32
	var a7C, a7D, a7E, a7F, a7G, a7H, bn, Yw, Yx, a7I, a7J, a7K, Yy, Yz, a7L, a7M int32
	var a7N, YA, YB, a7O, a7P, a7Q, YC, YD, a7R, a7S, a7T, YE, YF, a7U, a7V, a7W int32
	var YG, YH, a7X, a7Y, a7Z, YI, YJ, a70, a71, a72, YK, YL, a73, a74, a75, YM int32
	var YN, a76, a77, a78, zQ, tr, a79, a8a, a8b, a8c, eC, a8d, YO, YP, YQ, YR int32
	var YS, YT, YU, YV, a8e, a8f, a8g, YW, YX, a8h, a8i, gM, YY, YZ, a8j, a8k int32
	var ts, nN, Y0, Y1, a8l, nO, Y2, Y3, nP, nQ, Y4, Y5, Y6, Y7, Y8, Y9 int32
	var a8m, a8n, a8o, Za, Zb, a8p, a8q, i3, Zc, a8r, a8s, nR, Zd, Ze, a8t, i4 int32
	var Zf, nS, Zg, Zh, Zi, Zj, Zk, Zl, Zm, Zn, Zo, Zp, Zq, a8u, a8v, a8w int32
	var Zr, Zs, cI, Zt, Zu, a8x, a8y, a8z, a8A, EL, a8B, a8C, a8D, a8E, cv, Zv int32
	var Zw, a8F, a8G, a8H, Zx, Zy, a8I, a8J, a8K, Zz, ZA, a8L, a8M, a8N, ZB, ZC int32
	var a8O, a8P, a8Q, zR, tt, a8R, a8S, a8T, a8U, eD, a8V, ZD, ZE, ZF, ZG, ZH int32
	var ZI, ZJ, ZK, a8W, a8X, a8Y, ZL, ZM, ZN, cJ, a8Z, a80, a81, a82, a83, a84 int32
	var a85, a86, cw, ZO, ZP, a87, a88, a89, ZQ, ZR, a9a, a9b, a9c, ZS, ZT, a9d int32
	var a9e, a9f, ZU, ZV, a9g, a9h, a9i, tu, ZW, a9j, a9k, a9l, a9m, eE, a9n, ZX int32
	var ZY, ZZ, Z0, Z1, Z2, Z3, Z4, a9o, a9p, a9q, Z5, Z6, Z7, a9r, a9s, tv int32
	var a9t, a9u, nT, Z8, Z9, aaa, aab, a9v, a9w, a9x, aac, aad, cx, aae, a9y, a9z int32
	var a9A, a9B, aaf, a9C, a9D, a9E, a9F, EM, a9G, a9H, a9I, a9J, cn, aag, aah, a9K int32
	var a9L, a9M, aai, aaj, a9N, a9O, a9P, aak, aal, a9Q, a9R, a9S, aam, aan, a9T, a9U int32
	var a9V, aao, aap, a9W, a9X, a9Y, zS, tw, a9Z, a90, a91, a92, eF, a93, aaq, aar int32
	var aas, aat, aau, aav, aaw, aax, a94, a95, a96, aay, aaz, aaA, a97, a98, tx, a99 int32
	var baa, nU, aaB, aaC, aaD, aaE, bab, bac, bad, aaF, aaG, EN, bae, baf, dn, bag int32
	var bah, bai, baj, aaH, nV, aaI, aaJ, aaK, bak, bal, gN, bam, ban, nW, bao, nX int32
	var aaL, aaM, nY, aaN, aaO, aaP, aaQ, aaR, aaS, bap, baq, bar, aaT, aaU, aaV, zT int32
	var bas, aaW, bat, bau, ah, zU, eG, aaX, aaY, aaZ, bav, baw, bax, aa0, aa1, bay int32
	var baz, baA, EO, ty, baB, baC, baD, baE, gO, baF, tz, i5, EP, EQ, ER, aa2 int32
	var aa3, aa4, baG, baH, baI, aa5, baJ, baK, aa6, aa7, nZ, aa8, aa9, zV, do, aba int32
	var abb, baL, baM, baN, abc, abd, baO, baP, baQ, abe, abf, baR, baS, baT, ES, tA int32
	var baU, baV, baW, baX, gP, baY, tB, i6, abg, abh, baZ, ba0, ba1, abi, ba2, ba3 int32
	var abj, abk, n0, abl, abm, zW, dp, abn, abo, ba4, ba5, ba6, abp, abq, ba7, ba8 int32
	var ba9, abr, abs, bba, bbb, bbc, ET, tC, bbd, bbe, bbf, bbg, gQ, bbh, tD, i7 int32
	var abt, abu, bbi, bbj, bbk, abv, bbl, bbm, abw, abx, n1, aby, abz, EU, cK, abA int32
	var bbn, bbo, bbp, abB, bbq, bbr, bbs, tE, bbt, abC, bbu, bbv, bbw, i8, bbx, tF int32
	var abD, bby, bbz, i9, abE, abF, bbA, bbB, bbC, abG, bbD, bbE, abH, abI, n2, abJ int32
	var abK, EV, gR, abL, abM, bbF, bbG, bbH, zX, tG, bbI, bbJ, bbK, bbL, eH, bbM int32
	var tH, bbN, bbO, bbP, abN, bbQ, bbR, abO, abP, abQ, abR, abS, bbS, bbT, abT, bbU int32
	var ja, bbV, abU, abV, bbW, bbX, bbY, abW, abX, abY, abZ, ab0, bo, ab1, bbZ, bb0 int32
	var bb1, bb2, ab2, bb3, bb4, bb5, bb6, ab3, bb7, bb8, bb9, bca, ab4, bcb, bcc, bcd int32
	var bce, ab5, bcf, bcg, bch, bci, ab6, bcj, bck, bcl, bcm, ab7, bcn, bco, bcp, bcq int32
	var ab8, bcr, bcs, bct, bcu, EW, bcv, bcw, bcx, bcy, bc, ab9, aca, bcz, bcA, bcB int32
	var acb, acc, bcC, bcD, bcE, acd, ace, bcF, bcG, bcH, acf, acg, bcI, bcJ, bcK, ach int32
	var aci, bcL, bcM, bcN, acj, ack, bcO, bcP, bcQ, acl, acm, bcR, bcS, bcT, acn, aco int32
	var bcU, bcV, bcW, acp, acq, bcX, bcY, bcZ, acr, acs, bc0, bc1, bc2, zY, tI, bc3 int32
	var bc4, bc5, bc6, eI, bc7, act, acu, acv, acw, acx, acy, acz, acA, bc8, bc9, bda int32
	var acB, acC, acD, acE, zZ, bdb, acF, bdc, bdd, ai, gS, acG, bde, bdf, bdg, bdh int32
	var bdi, bdj, acH, bdk, bdl, acI, acJ, acK, dq, acL, acM, bdm, bdn, bdo, acN, bdp int32
	var bdq, bdr, acO, bds, bdt, bdu, tJ, EX, bdv, bdw, bdx, bdy, eJ, bdz, tK, bdA int32
	var bdB, bdC, acP, bdD, bdE, acQ, acR, acS, acT, dr, acU, acV, acW, bdF, bdG, bdH int32
	var acX, acY, bdI, bdJ, bdK, acZ, ac0, bdL, bdM, bdN, z0, tL, bdO, bdP, bdQ, bdR int32
	var eK, bdS, tM, bdT, bdU, bdV, ac1, bdW, bdX, ac2, ac3, tN, ac4, ac5, gT, ac6 int32
	var ac7, bdY, bdZ, bd0, tO, EY, bd1, bd2, bd3, bd4, eL, bd5, tP, bd6, bd7, bd8 int32
	var ac8, bd9, bea, ac9, ada, adb, adc, add, beb, bec, bed, cy, ade, bee, tQ, EZ int32
	var bef, beg, gU, beh, adf, bei, adg, bej, bek, jb, tR, adh, adi, bel, E0, bem int32
	var jc, adj, tS, adk, adl, adm, adn, ado, n3, adp, adq, adr, ads, ben, beo, bep int32
	var adt, adu, adv, adw, adx, ady, adz, beq, ber, ds, bes, bet, gV, E1, beu, bev int32
	var tT, E2, bew, bex, n4, adA, adB, n5, adC, adD, adE, adF, n6, adG, adH, adI int32
	var adJ, adK, adL, bey, bez, beA, n7, adM, adN, beB, beC, jd, adO, beD, beE, je int32
	var beF, beG, tU, beH, beI, n8, adP, adQ, n9, adR, adS, adT, adU, oa, ob, adV int32
	var adW, adX, adY, adZ, ad0, beJ, beK, beL, ad1, ad2, E3, beM, beN, eM, beO, beP int32
	var jf, beQ, beR, tV, beS, beT, oc, ad3, ad4, od, tW, ad5, ad6, ad7, ad8, oe int32
	var ad9, aea, aeb, aec, aed, aee, beU, beV, beW, of, aef, aeg, beX, beY, eN, beZ int32
	var be0, gW, E4, be1, be2, tX, aeh, E5, be3, be4, og, aei, aej, oh, tY, aek int32
	var ael, aem, aen, oi, aeo, aep, oj, aeq, aer, aes, aet, aeu, aev, be5, be6, be7 int32
	var aew, aex, aey, be8, be9, eO, bfa, bfb, jg, bfc, bfd, tZ, bfe, bff, ok, aez int32
	var aeA, ol, t0, aeB, aeC, aeD, aeE, om, E6, aeF, aeG, aeH, aeI, aeJ, aeK, bfg int32
	var bfh, bfi, on, aeL, aeM, bfj, bfk, jh, bfl, bfm, gX, E7, bfn, bfo, t1, aeN int32
	var bfp, bfq, oo, aeO, aeP, aeQ, op, aeR, aeS, aeT, aeU, oq, aeV, aeW, aeX, aeY int32
	var aeZ, ae0, ae1, bfr, bfs, bft, ae2, ae3, ae4, bfu, bfv, dt, bfw, bfx, gY, E8 int32
	var bfy, bfz, t2, E9, bfA, bfB, or, ae5, ae6, os, ae7, ae8, ae9, afa, ot, afb int32
	var afc, afd, afe, aff, afg, bfC, bfD, bfE, ou, afh, afi, Fa, Fb, bfF, afj, bfG int32
	var C, z1, gZ, afk, bfH, bfI, bfJ, bfK, bfL, bfM, afl, bfN, bfO, afm, afn, afo int32
	var du, ji, afp, bfP, bfQ, bfR, afq, bfS, bfT, bfU, afr, bfV, bfW, bfX, t3, Fc int32
	var bfY, bfZ, bf0, bf1, eP, bf2, t4, bf3, bf4, bf5, afs, bf6, bf7, aft, ov, afu int32
	var afv, dv, jj, afw, bf8, bf9, bga, afx, bgb, bgc, bgd, afy, bge, bgf, bgg, t5 int32
	var Fd, bgh, bgi, bgj, bgk, eQ, bgl, t6, bgm, bgn, bgo, afz, bgp, bgq, afA, ow int32
	var afB, afC, cL, afD, afE, bgr, bgs, bgt, afF, afG, bgu, bgv, bgw, afH, afI, bgx int32
	var bgy, bgz, Fe, t7, bgA, bgB, bgC, bgD, jk, bgE, t8, bgF, bgG, jl, afJ, afK int32
	var jm, bgH, bgI, bgJ, afL, bgK, bgL, afM, ox, afN, afO, dw, jn, afP, bgM, bgN int32
	var bgO, afQ, bgP, bgQ, bgR, afR, bgS, bgT, bgU, t9, bgV, afS, bgW, bgX, bgY, jo int32
	var bgZ, ua, bg0, bg1, jp, afT, afU, Ff, bg2, bg3, bg4, afV, bg5, bg6, afW, oy int32
	var afX, afY, dx, jq, afZ, bg7, bg8, bg9, af0, bha, bhb, bhc, af1, bhd, bhe, bhf int32
	var ub, bhg, af2, bhh, bhi, bhj, jr, bhk, uc, bhl, bhm, js, af3, af4, jt, bhn int32
	var bho, bhp, af5, bhq, bhr, af6, oz, af7, af8, dy, af9, aga, bhs, bht, bhu, agb int32
	var agc, bhv, bhw, bhx, agd, age, bhy, bhz, bhA, Fg, ud, bhB, bhC, bhD, bhE, ju int32
	var bhF, ue, bhG, bhH, jv, agf, agg, jw, bhI, bhJ, bhK, agh, bhL, bhM, agi, oA int32
	var agj, agk, g0, jx, agl, bhN, bhO, bhP, uf, Fh, bhQ, bhR, bhS, bhT, eR, bhU int32
	var ug, bhV, bhW, bhX, agm, bhY, bhZ, agn, oB, ago, agp, agq, bh0, bh1, agr, bh2 int32
	var dz, bh3, bh4, bh5, g1, bh6, ags, bh7, agt, bh8, bh9, oC, oD, agu, agv, agw int32
	var oE, agx, agy, agz, bia, bib, bic, agA, agB, agC, agD, agE, agF, bp, bid, bie int32
	var g2, Fi, bif, big, jy, agG, bih, bii, uh, oF, bij, bik, oG, agH, agI, oH int32
	var agJ, agK, agL, agM, oI, oJ, agN, agO, agP, agQ, agR, agS, bil, bim, bin, oK int32
	var agT, agU, bio, bip, jz, agV, biq, bir, jA, agW, bis, bit, ui, biu, biv, oL int32
	var agX, agY, oM, uj, agZ, ag0, ag1, ag2, oN, ag3, ag4, ag5, ag6, ag7, Fj, ag8 int32
	var ag9, aha, ahb, ahc, ahd, biw, bix, biy, oO, ahe, ahf, biz, biA, g3, Fk, biB int32
	var biC, jB, oP, biD, biE, uk, oQ, biF, biG, oR, ahg, ahh, oS, ahi, ahj, ahk int32
	var ahl, oT, oU, ahm, ahn, aho, ahp, ahq, ahr, biH, biI, biJ, oV, ahs, aht, biK int32
	var biL, g4, ahu, biM, biN, jC, ul, biO, biP, um, biQ, biR, oW, ahv, ahw, oX int32
	var un, ahx, ahy, ahz, ahA, oY, uo, ahB, ahC, ahD, ahE, ahF, ahG, ahH, ahI, ahJ int32
	var ahK, ahL, ahM, ahN, biS, biT, biU, oZ, ahO, ahP, Fl, biV, biW, dA, biX, biY int32
	var biZ, bi0, ahQ, ahR, ahS, ahT, ahU, ahV, bi1, bi2, o0, bi3, bi4, o1, bi5, o2 int32
	var ahW, ahX, ahY, o3, ahZ, ah0, ah1, ah2, ah3, ah4, bi6, bi7, bi8, ah5, ah6, z2 int32
	var ah7, z3, bi9, ah8, bja, bjb, ac, eS, ah9, aia, bjc, bjd, bje, aib, aic, bjf int32
	var bjg, bjh, up, bji, bjj, bjk, bjl, g5, bjm, uq, jD, o4, aid, aie, bjn, bjo int32
	var bjp, aif, bjq, bjr, aig, aih, ur, aii, aij, dB, aik, ail, aim, bjs, bjt, bju int32
	var ain, aio, bjv, bjw, bjx, aip, aiq, bjy, bjz, bjA, us, bjB, bjC, bjD, bjE, g6 int32
	var bjF, ut, jE, o5, air, ais, bjG, bjH, bjI, ait, bjJ, bjK, aiu, aiv, uu, aiw int32
	var aix, g7, aiy, aiz, bjL, bjM, bjN, uv, Fm, bjO, bjP, bjQ, bjR, eT, bjS, uw int32
	var bjT, bjU, bjV, aiA, bjW, bjX, aiB, aiC, ux, aiD, aiE, g8, aiF, aiG, bjY, bjZ int32
	var bj0, uy, Fn, bj1, bj2, bj3, bj4, eU, bj5, uz, bj6, bj7, bj8, aiH, bj9, bka int32
	var aiI, aiJ, uA, aiK, aiL, eV, aiM, aiN, bkb, bkc, bkd, aiO, bke, bkf, bkg, uB int32
	var Fo, bkh, bki, bkj, bkk, eW, bkl, uC, bkm, bkn, bko, aiP, bkp, bkq, aiQ, aiR int32
	var uD, aiS, aiT, aiU, bkr, bks, bkt, jF, aiV, bku, aiW, aiX, bkv, bkw, bkx, uE int32
	var aiY, aiZ, ai0, ai1, ai2, ai3, bky, bkz, o6, ai4, ai5, bkA, ai6, bkB, jG, ai7 int32
	var o7, ai8, ai9, aja, ajb, ajc, ajd, bkC, bkD, bkE, o8, aje, ajf, ajg, bkF, bkG int32
	var jH, bkH, bkI, o9, pa, pb, ajh, aji, ajj, ajk, g9, bq, ajl, ajm, ajn, Fp int32
	var cM, pc, ajo, ajp, ha, pd, ajq, ajr, bkJ, ar, uF, ajs, bkK, bkL, ajt, aju int32
	var Fq, eX, ajv, bkM, bkN, bkO, ajw, bkP, bkQ, bkR, uG, Fr, bkS, bkT, bkU, bkV int32
	var eY, bkW, uH, bkX, bkY, bkZ, ajx, bk0, bk1, ajy, Fs, ajz, ajA, Ft, hb, ajB int32
	var bk2, bk3, bk4, uI, Fu, bk5, bk6, bk7, bk8, eZ, bk9, uJ, bla, blb, blc, ajC int32
	var bld, ble, ajD, ajE, ajF, Fv, e0, ajG, blf, blg, blh, ajH, bli, blj, blk, uK int32
	var Fw, bll, blm, bln, blo, e1, blp, uL, blq, blr, bls, ajI, blt, blu, ajJ, Fx int32
	var ajK, ajL, Fy, hc, ajM, blv, blw, blx, uM, Fz, bly, blz, blA, blB, e2, blC int32
	var uN, blD, blE, blF, ajN, blG, blH, ajO, ajP, ajQ, FA, hd, ajR, blI, blJ, blK int32
	var uO, FB, blL, blM, blN, blO, e3, blP, uP, blQ, blR, blS, ajS, blT, blU, ajT int32
	var FC, ajU, ajV, FD, he, ajW, blV, blW, blX, uQ, FE, blY, blZ, bl0, bl1, e4 int32
	var bl2, uR, bl3, bl4, bl5, ajX, bl6, bl7, ajY, ajZ, aj0, FF, hf, aj1, bl8, bl9 int32
	var bma, uS, FG, bmb, bmc, bmd, bme, e5, bmf, uT, bmg, bmh, bmi, aj2, bmj, bmk int32
	var aj3, FH, aj4, aj5, aj6, bml, bmm, jI, bmn, aj7, bmo, bmp, bmq, FI, aj8, aj9 int32
	var aka, akb, akc, akd, ake, akf, FJ, dC, akg, bmr, bms, bmt, akh, bmu, bmv, bmw int32
	var aki, bmx, bmy, bmz, uU, FK, bmA, bmB, bmC, bmD, hg, bmE, uV, akj, bmF, bmG int32
	var bmH, pe, akk, akl, FL, bmI, bmJ, jJ, bmK, bmL, pf, pg, ph, uW, akm, akn int32
	var ako, akp, br, jK, akq, akr, aks, aA, pi, akt, aku, jL, aP, FM, FN, akv int32
	var bmM, bmN, an, z4, bmO, bmP, z5, akw, akx, FO, hh, aky, bmQ, bmR, bmS, uX int32
	var FP, bmT, bmU, bmV, bmW, e6, bmX, uY, bmY, bmZ, bm0, akz, bm1, bm2, akA, akB int32
	var akC, z6, dD, akD, bm3, bm4, bm5, akE, bm6, bm7, bm8, akF, bm9, bna, bnb, uZ int32
	var bnc, akG, bnd, bne, bnf, hi, bng, u0, jM, akH, akI, akJ, bnh, bni, bnj, akK int32
	var bnk, bnl, akL, akM, akN, bnm, bnn, cz, z7, bno, bnp, hj, bnq, akO, bnr, akP int32
	var bns, bnt, jN, akQ, akR, z8, bnu, bnv, hk, akS, akT, bnw, akU, bnx, akV, bny int32
	var bnz, FQ, akW, akX, bnA, bnB, pj, akY, bnC, FR, akZ, bnD, jO, ak0, bnE, pk int32
	var ak1, ak2, ak3, ak4, FS, ak5, ak6, ak7, ak8, bnF, u1, ak9, bnG, ala, u2, alb int32
	var alc, FT, ald, ale, alf, alg, alh, ali, jP, alj, alk, all, alm, bnH, bnI, bnJ int32
	var aln, bnK, bnL, alo, z9, alp, alq, bnM, bnN, jQ, Aa, bnO, alr, bnP, bnQ, bnR int32
	var Ab, als, alt, alu, alv, alw, alx, aly, alz, alA, e7, alB, bnS, bnT, bnU, alC int32
	var bnV, bnW, bnX, u3, FU, bnY, bnZ, bn0, bn1, hl, bn2, u4, alD, alE, bn3, bn4 int32
	var bn5, pl, alF, alG, cN, alH, bn6, bn7, bn8, alI, bn9, boa, bob, alJ, boc, bod int32
	var boe, u5, alK, bof, bog, boh, boi, hm, jR, boj, u6, alL, alM, bok, bol, bom int32
	var alN, alO, alP, alQ, alR, alS, alT, alU, bon, boo, jS, bop, boq, pm, alV, pn int32
	var po, alW, alX, alY, alZ, Ac, bM, FV, al0, al1, al2, FW, aK, u7, al3, al4 int32
	var a4, u8, al5, al6, al7, al8, al9, ama, amb, amc, bor, as, u9, bos, bot, Ad int32
	var amd, ame, e8, amf, bou, bov, bow, amg, box, boy, boz, boA, boB, boC, amh, boD int32
	var boE, ami, amj, amk, dE, aml, boF, boG, boH, amm, boI, boJ, boK, amn, boL, boM int32
	var boN, va, boO, amo, boP, boQ, boR, hn, boS, vb, jT, vc, amp, amq, boT, boU int32
	var boV, amr, boW, boX, ams, amt, FX, amu, amv, boY, boZ, dF, amw, bo0, bo1, vd int32
	var bo2, amx, bo3, amy, bo4, bo5, cA, FY, amz, amA, Ae, bo6, bo7, ho, bo8, amB int32
	var bo9, amC, bpa, bpb, hp, amD, amE, bpc, bpd, pp, amF, bpe, FZ, amG, bpf, jU int32
	var amH, bpg, amI, amJ, amK, amL, amM, amN, amO, amP, F0, bph, jV, amQ, ve, amR int32
	var F1, amS, amT, amU, amV, amW, amX, amY, F2, F3, F4, amZ, jW, am0, am1, am2 int32
	var am3, bpi, bpj, bpk, am4, bpl, bpm, am5, am6, F5, am7, am8, bpn, bpo, jX, bpp int32
	var am9, ana, bpq, bpr, bps, F6, anb, anc, and, ane, anf, ang, anh, ani, Af, bpt int32
	var bpu, pq, bpv, pr, ps, anj, ank, Ag, bN, anl, anm, ann, ano, bO, vf, anp int32
	var anq, b7, F7, F8, anr, bpw, bpx, ak, ans, ant, anu, anv, anw, F9, anx, bpy int32
	var bpz, anz, anA, Ah, e9, anB, bpA, bpB, bpC, anC, bpD, bpE, bpF, bpG, bpH, bpI int32
	var anD, bpJ, bpK, anE, anF, anG, bpL, bpM, hq, bpN, anH, bpO, anI, bpP, bpQ, pt int32
	var anJ, anK, jY, anL, anM, bpR, bpS, bpT, anN, bpU, bpV, anO, anP, anQ, bpW, bpX int32
	var anR, anS, anT, bpY, bpZ, anU, Ga, hr, anV, bp0, bp1, bp2, vg, Gb, bp3, bp4 int32
	var bp5, bp6, fa, bp7, vh, bp8, bp9, bqa, anW, bqb, bqc, anX, anY, anZ, an0, hs int32
	var an1, an2, bqd, bqe, bqf, Ai, vi, bqg, bqh, bqi, bqj, fb, bqk, vj, bql, bqm int32
	var bqn, an3, bqo, bqp, an4, an5, an6, an7, fc, vk, an8, bqq, bqr, bqs, an9, bqt int32
	var bqu, bqv, vl, Gc, bqw, bqx, bqy, bqz, fd, bqA, vm, bqB, bqC, bqD, aoa, bqE int32
	var bqF, aob, aoc, aod, aoe, ht, aof, aog, bqG, bqH, bqI, Aj, vn, bqJ, bqK, bqL int32
	var bqM, fe, bqN, vo, bqO, bqP, bqQ, aoh, bqR, bqS, aoi, aoj, aok, aol, bqT, bqU int32
	var jZ, bqV, aom, bqW, bqX, bqY, aon, aoo, aop, aoq, aor, aos, aot, aou, bqZ, bq0 int32
	var pu, bq1, pv, j0, aov, aow, Ak, bs, Gd, aox, aoy, aoz, aL, pw, aoA, aoB int32
	var Al, a3, vp, Ge, aoC, bq2, bq3, P, bq4, bq5, aoD, aoE, ff, aoF, bq6, bq7 int32
	var bq8, aoG, bq9, bra, brb, brc, brd, bre, aoH, brf, brg, aoI, aoJ, aoK, brh, bri int32
	var hu, brj, aoL, brk, aoM, brl, brm, px, aoN, aoO, aoP, j1, aoQ, aoR, vq, brn int32
	var bro, brp, aoS, brq, brr, aoT, aoU, aoV, brs, brt, aoW, aoX, aoY, bru, brv, aoZ int32
	var Gf, hv, ao0, ao1, brw, brx, bry, vr, Gg, brz, brA, brB, brC, fg, brD, vs int32
	var brE, brF, brG, ao2, brH, brI, ao3, ao4, ao5, ao6, hw, vt, ao7, brJ, brK, brL int32
	var vu, Gh, brM, brN, brO, brP, fh, brQ, vv, brR, brS, brT, ao8, brU, brV, ao9 int32
	var Am, apa, apb, fi, vw, apc, brW, brX, brY, apd, brZ, br0, br1, vx, Gi, br2 int32
	var br3, br4, br5, fj, br6, vy, br7, br8, br9, ape, bsa, bsb, apf, An, apg, aph int32
	var hx, vz, api, bsc, bsd, bse, vA, Gj, bsf, bsg, bsh, bsi, fk, bsj, vB, bsk int32
	var bsl, bsm, apj, bsn, bso, apk, Ao, apl, apm, bsp, bsq, j2, bsr, apn, bss, bst int32
	var bsu, Ap, apo, app, apq, apr, aps, apt, apu, apv, bsv, bsw, py, bsx, bP, j3 int32
	var apw, apx, apy, cO, pz, apz, apA, hy, Gk, Gl, apB, apC, bsy, aB, bsz, bsA int32
	var apD, apE, bsB, bsC, apF, apG, apH, bsD, bsE, apI, apJ, bsF, bsG, apK, apL, apM int32
	var bsH, bsI, apN, apO, bsJ, bsK, apP, apQ, apR, bsL, bsM, apS, apT, bsN, bsO, bsP int32
	var Aq, bsQ, bsR, apU, Gm, hz, apV, bsS, bsT, bsU, vC, Gn, bsV, bsW, bsX, bsY int32
	var fl, bsZ, vD, bs0, bs1, bs2, apW, bs3, bs4, apX, apY, apZ, bs5, bs6, j4, bs7 int32
	var ap0, bs8, bs9, bta, Go, ap1, ap2, ap3, ap4, ap5, ap6, ap7, ap8, btb, ap9, bt int32
	var aqa, am, pA, aqb, aqc, aq, vE, Gp, aqd, btc, btd, y, bte, btf, aqe, aqf int32
	var co, Gq, Gr, Gs, Gt, aqg, aqh, btg, bth, bti, aqi, btj, btk, btl, aqj, btm int32
	var btn, bto, aqk, btp, btq, btr, aql, bts, btt, btu, aqm, btv, btw, btx, bty, btz int32
	var btA, aqn, btB, btC, aqo, aqp, aqq, btD, btE, btF, aqr, btG, btH, btI, btJ, aqs int32
	var aqt, btK, btL, aqu, aqv, aqw, btM, btN, aqx, aqy, btO, btP, aqz, aqA, aqB, btQ int32
	var btR, aqC, Gu, hA, aqD, btS, btT, btU, vF, Gv, btV, btW, btX, btY, fm, btZ int32
	var vG, bt0, bt1, bt2, aqE, bt3, bt4, aqF, Gw, aqG, aqH, dG, aqI, aqJ, bt5, bt6 int32
	var bt7, aqK, bt8, bt9, bua, aqL, bub, buc, bud, vH, bue, aqM, buf, bug, buh, hB int32
	var bui, vI, j5, aqN, aqO, buj, buk, bul, aqP, bum, bun, aqQ, Gx, aqR, aqS, dH int32
	var aqT, aqU, buo, bup, buq, aqV, bur, bus, but, aqW, buu, buv, buw, vJ, bux, aqX int32
	var buy, buz, buA, hC, buB, vK, j6, aqY, aqZ, buC, buD, buE, aq0, buF, buG, aq1 int32
	var Gy, aq2, aq3, hD, aq4, aq5, aq6, buH, buI, buJ, Ar, vL, buK, buL, buM, buN int32
	var j7, buO, vM, buP, buQ, j8, aq7, aq8, As, buR, buS, buT, aq9, buU, buV, ara int32
	var Gz, arb, arc, fn, At, ard, buW, buX, buY, are, buZ, bu0, bu1, vN, bu2, arf int32
	var bu3, bu4, bu5, hE, bu6, vO, j9, GA, arg, arh, bu7, bu8, bu9, ari, bva, bvb int32
	var arj, GB, ark, arl, fo, Au, arm, bvc, bvd, bve, arn, bvf, bvg, bvh, vP, bvi int32
	var aro, bvj, bvk, bvl, hF, bvm, vQ, ka, GC, arp, arq, bvn, bvo, bvp, arr, bvq int32
	var bvr, ars, GD, art, aru, fp, vR, arv, bvs, bvt, bvu, arw, bvv, bvw, bvx, vS int32
	var bvy, arx, bvz, bvA, bvB, kb, bvC, vT, bvD, bvE, kc, ary, arz, bvF, bvG, bvH int32
	var arA, bvI, bvJ, arB, GE, arC, arD, GF, bvK, bvL, cP, bvM, GG, bvN, bvO, kd int32
	var bvP, bvQ, GH, arE, arF, arG, bvR, hG, arH, vU, GI, arI, arJ, arK, arL, arM int32
	var arN, arO, arP, pB, arQ, arR, arS, arT, bvS, bvT, bvU, GJ, arU, arV, arW, arX int32
	var arY, arZ, ar0, ar1, ar2, ar3, bvV, ar4, bu, ar5, al, pC, ar6, ar7, ao, pD int32
	var pE, GK, ar8, bvW, bvX, z, ar9, bvY, bvZ, asa, asb, hH, asc, bv0, bv1, bv2 int32
	var bv3, bv4, bv5, asd, bv6, bv7, ase, asf, asg, ag, vV, ash, bv8, bv9, bwa, asi int32
	var bwb, bwc, bwd, asj, bwe, bwf, bwg, ask, bwh, bwi, bwj, asl, bwk, bwl, bwm, asm int32
	var bwn, bwo, bwp, asn, bwq, bwr, bws, aso, bwt, bwu, bwv, asp, bww, bwx, bwy, asq int32
	var bwz, bwA, bwB, asr, bwC, bwD, bwE, ass, bwF, bwG, bwH, GL, ast, bwI, bwJ, bwK int32
	var pF, asu, bwL, bwM, bwN, asv, asw, pG, asx, bwO, bwP, bwQ, asy, asz, pH, asA int32
	var bwR, bwS, bwT, asB, asC, pI, asD, bwU, bwV, bwW, asE, asF, asG, bwX, bwY, pJ int32
	var asH, bwZ, bw0, bw1, asI, asJ, asK, bw2, bw3, pK, asL, bw4, bw5, bw6, asM, asN int32
	var asO, bw7, bw8, pL, asP, bw9, bxa, bxb, asQ, asR, pM, asS, bxc, bxd, bxe, asT int32
	var asU, pN, asV, bxf, bxg, bxh, asW, asX, pO, bxi, bxj, bxk, asY, asZ, as0, bxl int32
	var bxm, pP, bxn, bxo, bxp, as1, as2, as3, bxq, bxr, pQ, bxs, bxt, bxu, as4, as5 int32
	var as6, bxv, bxw, pR, bxx, bxy, bxz, as7, as8, bxA, bxB, bxC, as9, bxD, bxE, ata int32
	var atb, atc, atd, bxF, bxG, ate, bxH, bxI, atf, hI, bxJ, atg, bxK, ath, bxL, bxM int32
	var ke, ati, atj, atk, GM, kf, GN, bxN, bxO, GO, bxP, bxQ, GP, vW, bxR, bxS int32
	var atl, atm, atn, GQ, fq, bxT, bxU, bxV, pS, bxW, bxX, bxY, bxZ, GR, bx0, bx1 int32
	var ato, bx2, Av, atp, bx3, atq, Aw, bx4, bx5, pT, bx6, GS, atr, ats, att, bx7 int32
	var bx8, bx9, bya, GT, atu, atv, atw, atx, Ax, byb, GU, byc, Ay, aty, atz, atA int32
	var atB, hJ, Az, byd, atC, bye, atD, atE, byf, byg, atF, atG, atH, byh, byi, atI int32
	var AA, byj, byk, hK, byl, atJ, bym, atK, byn, byo, hL, atL, atM, atN, byp, byq int32
	var atO, byr, bys, atP, pU, byt, byu, hM, byv, atQ, byw, atR, byx, byy, GV, atS int32
	var atT, byz, kg, atU, atV, GW, atW, atX, atY, atZ, at0, byA, byB, byC, at1, byD int32
	var byE, at2, AB, at3, at4, dI, at5, byF, byG, byH, at6, byI, byJ, byK, at7, byL int32
	var byM, byN, vX, byO, at8, byP, byQ, byR, hN, byS, vY, kh, at9, aua, byT, byU int32
	var byV, aub, byW, byX, auc, aud, GX, aue, auf, dJ, aug, byY, byZ, by0, auh, by1 int32
	var by2, by3, aui, by4, by5, by6, vZ, by7, auj, by8, by9, bza, hO, bzb, v0, ki int32
	var auk, aul, bzc, bzd, bze, aum, bzf, bzg, aun, auo, GY, aup, auq, dK, aur, bzh int32
	var bzi, bzj, aus, bzk, bzl, bzm, aut, bzn, bzo, bzp, v1, GZ, bzq, bzr, bzs, bzt int32
	var dL, bzu, bzv, G2, auu, v2, bzw, bzx, bzy, auv, bzz, bzA, auw, aux, AC, AD int32
	var AE, auy, auz, auA, fr, auB, bzB, bzC, bzD, auC, bzE, bzF, bzG, v3, G4, bzH int32
	var bzI, bzJ, bzK, fs, bzL, v4, bzM, bzN, bzO, auD, bzP, bzQ, auE, auF, G9, auG int32
	var auH, bzR, bzS, kj, v5, bzT, auI, bzU, bzV, bzW, auJ, auK, auL, auM, auN, auO int32
	var auP, auQ, auR, Z, cQ, auS, bzX, bzY, bzZ, auT, bz0, bz1, bz2, auU, bz3, bz4 int32
	var bz5, auV, bz6, bz7, bz8, v6, Ha, bz9, bAa, bAb, bAc, hP, bAd, v7, auW, auX int32
	var bAe, bAf, bAg, pV, auY, auZ, Hb, bAh, bAi, dM, bAj, bAk, bAl, bAm, au0, au1 int32
	var au2, au3, au4, au5, bAn, bAo, kk, bAp, bAq, pW, Hc, bAr, pX, au6, au7, au8 int32
	var pY, pZ, au9, ava, avb, avc, avd, ave, bAs, bAt, bAu, v8, avf, avg, avh, bAv int32
	var bAw, kl, bAx, bAy, p0, Hd, bAz, p1, avi, avj, avk, p2, p3, avl, avm, avn int32
	var avo, avp, avq, bAA, bAB, bAC, He, avr, avs, AF, Hf, AG, bAD, avt, bAE, bAF int32
	var a9, dN, Hg, avu, bAG, bAH, bAI, avv, bAJ, bAK, bAL, avw, bAM, bAN, bAO, v9 int32
	var bAP, avx, bAQ, bAR, bAS, hQ, bAT, wa, km, wb, avy, avz, bAU, bAV, bAW, avA int32
	var bAX, bAY, avB, avC, wc, avD, avE, hR, avF, bAZ, bA0, bA1, wd, Hh, bA2, bA3 int32
	var bA4, bA5, ft, bA6, we, bA7, bA8, bA9, avG, bBa, bBb, avH, avI, AH, avJ, avK int32
	var avL, bBc, bBd, bBe, kn, avM, avN, avO, bBf, avP, bBg, bBh, bBi, wf, avQ, avR int32
	var avS, avT, avU, AI, bBj, avV, bBk, bBl, ba, avW, dO, avX, avY, bBm, bBn, bBo int32
	var avZ, bBp, bBq, bBr, av0, bBs, bBt, bBu, wg, bBv, av1, bBw, bBx, bBy, hS, bBz int32
	var wh, ko, p4, av2, av3, bBA, bBB, bBC, av4, bBD, bBE, av5, av6, AJ, av7, av8 int32
	var av9, hT, awa, bBF, bBG, bBH, wi, Hi, bBI, bBJ, bBK, bBL, fu, bBM, wj, bBN int32
	var bBO, bBP, awb, bBQ, bBR, awc, awd, wk, awe, awf, awg, bBS, bBT, bBU, kp, bBV int32
	var awh, awi, bBW, bBX, bBY, wl, awj, awk, awl, awm, awn, awo, b8, bBZ, bB0, bB1 int32
	var bB2, bB3, bB4, bB5, bB6, bB7, bB8, bB9, bCa, bCb, bCc, bCd, bCe, bCf, bCg, bCh int32
	var bCi, b9, awp, bCj, bCk, bCl, awq, bCm, bCn, bCo, awr, bCp, bCq, bCr, aws, bCs int32
	var bCt, bCu, awt, bCv, bCw, bCx, awu, bCy, bCz, bCA, wm, Hj, bCB, bCC, bCD, bCE int32
	var fv, bCF, awv, aww, awx, awy, awz, awA, awB, awC, bCG, bCH, bCI, wn, awD, awE int32
	var wo, awF, bCJ, bCK, dP, bCL, bCM, bCN, bCO, awG, p5, awH, awI, awJ, awK, bCP int32
	var bCQ, hU, bCR, bCS, p6, wp, bCT, p7, p8, awL, awM, p9, wq, awN, awO, awP int32
	var awQ, awR, awS, bCU, bCV, bCW, qa, awT, awU, bCX, bCY, kq, bCZ, bC0, qb, qc int32
	var bC1, qd, wr, awV, awW, qe, qf, awX, awY, awZ, aw0, aw1, aw2, bC2, bC3, bC4 int32
	var aw3, aw4, aw5, Hk, bC5, bC6, hV, bC7, bC8, qg, aw6, bC9, qh, ws, aw7, aw8 int32
	var qi, qj, aw9, axa, axb, axc, axd, axe, bDa, bDb, bDc, wt, axf, axg, axh, bDd int32
	var bDe, hW, bDf, bDg, qk, ql, bDh, qm, qn, axi, axj, qo, wu, axk, axl, axm int32
	var axn, axo, axp, bDi, bDj, bDk, qp, axq, axr, axs, AK, bDl, axt, bDm, bDn, bQ int32
	var dQ, AL, axu, bDo, bDp, bDq, axv, bDr, bDs, bDt, axw, bDu, bDv, bDw, wv, bDx int32
	var axx, bDy, bDz, bDA, hX, bDB, ww, kr, Hl, axy, axz, bDC, bDD, bDE, axA, bDF int32
	var bDG, axB, wx, axC, axD, hY, ks, axE, bDH, bDI, bDJ, wy, Hm, bDK, bDL, bDM int32
	var bDN, fw, bDO, wz, bDP, bDQ, bDR, axF, bDS, bDT, axG, wA, axH, axI, axJ, bDU int32
	var bDV, bDW, kt, ku, bDX, axK, bDY, bDZ, bD0, qq, axL, axM, axN, axO, axP, AM int32
	var bD1, axQ, bD2, bD3, bR, dR, qr, axR, bD4, bD5, bD6, axS, bD7, bD8, bD9, axT int32
	var bEa, bEb, bEc, wB, bEd, axU, bEe, bEf, bEg, hZ, bEh, wC, kv, wD, axV, axW int32
	var bEi, bEj, bEk, axX, bEl, bEm, axY, axZ, ax0, ax1, h0, kw, ax2, bEn, bEo, bEp int32
	var wE, Hn, bEq, bEr, bEs, bEt, fx, bEu, wF, bEv, bEw, bEx, ax3, bEy, bEz, ax4 int32
	var wG, ax5, ax6, ax7, bEA, bEB, bEC, kx, ky, bED, ax8, bEE, bEF, bEG, qs, ax9 int32
	var aya, ayb, ayc, ayd, AN, bEH, aye, bEI, bEJ, bS, dS, AO, ayf, bEK, bEL, bEM int32
	var ayg, bEN, bEO, bEP, ayh, bEQ, bER, bES, wH, bET, ayi, bEU, bEV, bEW, h1, bEX int32
	var wI, kz, Ho, ayj, ayk, bEY, bEZ, bE0, ayl, bE1, bE2, aym, wJ, ayn, ayo, h2 int32
	var kA, ayp, bE3, bE4, bE5, wK, Hp, bE6, bE7, bE8, bE9, fy, bFa, wL, bFb, bFc int32
	var bFd, ayq, bFe, bFf, ayr, wM, ays, ayt, ayu, bFg, bFh, bFi, kB, kC, bFj, ayv int32
	var bFk, bFl, bFm, qt, ayw, ayx, ayy, ayz, ayA, AP, bFn, ayB, bFo, bFp, bT, dT int32
	var qu, ayC, bFq, bFr, bFs, ayD, bFt, bFu, bFv, ayE, bFw, bFx, bFy, wN, bFz, ayF int32
	var bFA, bFB, bFC, h3, bFD, wO, kD, wP, ayG, ayH, bFE, bFF, bFG, ayI, bFH, bFI int32
	var ayJ, ayK, ayL, ayM, h4, kE, ayN, bFJ, bFK, bFL, wQ, Hq, bFM, bFN, bFO, bFP int32
	var fz, bFQ, wR, bFR, bFS, bFT, ayO, bFU, bFV, ayP, wS, ayQ, ayR, ayS, bFW, bFX int32
	var bFY, kF, kG, bFZ, ayT, bF0, bF1, bF2, qv, ayU, ayV, ayW, ayX, ayY, bF3, bF4 int32
	var qw, bv, kH, ayZ, ay0, ay1, bw, qx, ay2, ay3, ay4, ca, wT, Hr, ay5, bF5 int32
	var bF6, aC, AQ, bF7, bF8, Hs, ay6, ay7, fA, AR, ay8, bF9, bGa, bGb, ay9, bGc int32
	var bGd, bGe, wU, bGf, aza, bGg, bGh, bGi, h5, bGj, wV, kI, azb, azc, bGk, bGl int32
	var bGm, azd, bGn, bGo, aze, azf, azg, azh, azi, azj, azk, azl, azm, fB, AS, azn int32
	var bGp, bGq, bGr, azo, bGs, bGt, bGu, wW, bGv, azp, bGw, bGx, bGy, h6, bGz, wX int32
	var kJ, azq, azr, bGA, bGB, bGC, azs, bGD, bGE, azt, azu, azv, azw, azx, azy, azz int32
	var azA, azB, h7, AT, azC, bGF, bGG, bGH, wY, bGI, azD, bGJ, bGK, bGL, h8, bGM int32
	var wZ, kK, azE, azF, bGN, bGO, bGP, azG, bGQ, bGR, azH, azI, azJ, azK, azL, azM int32
	var azN, azO, azP, bGS, bGT, kL, AU, bGU, azQ, bGV, bGW, bGX, Ht, azR, azS, azT int32
	var azU, azV, azW, azX, azY, azZ, bGY, bGZ, qy, w0, bZ, qz, az0, az1, az2, bd int32
	var qA, az3, az4, bx, az5, Hu, az6, bG0, bG1, aD, bG2, bG3, Hv, az7, az8, fC int32
	var az9, bG4, bG5, bG6, aAa, bG7, bG8, bG9, w1, bHa, aAb, bHb, bHc, bHd, h9, bHe int32
	var w2, kM, aAc, aAd, aAe, bHf, bHg, bHh, aAf, bHi, bHj, aAg, aAh, Hw, aAi, aAj int32
	var fD, aAk, bHk, bHl, bHm, aAl, bHn, bHo, bHp, w3, bHq, aAm, bHr, bHs, bHt, ia int32
	var bHu, w4, kN, aAn, aAo, aAp, bHv, bHw, bHx, aAq, bHy, bHz, aAr, aAs, Hx, aAt int32
	var aAu, ib, aAv, bHA, bHB, bHC, w5, bHD, aAw, bHE, bHF, bHG, ic, bHH, w6, kO int32
	var aAx, aAy, aAz, bHI, bHJ, bHK, aAA, bHL, bHM, aAB, aAC, Hy, aAD, aAE, bHN, bHO int32
	var kP, bHP, aAF, aAG, bHQ, bHR, bHS, Hz, aAH, aAI, aAJ, aAK, aAL, aAM, aAN, aAO int32
	var bHT, aAP, bHU, bHV, aAQ, bHW, bHX, bHY, bHZ, kQ, aAR, bH0, bH1, qB, qC, aAS int32
	var aAT, aAU, aAV, bH2, bH3, bH4, w7, aAW, aAX, aAY, bH5, bH6, qD, o, b0, qE int32
	var aAZ, aA0, aA1, bb, w8, aA2, aA3, bU, w9, HA, aA4, bH7, bH8, aI, AV, aA5 int32
	var bH9, bIa, aA6, aA7, fE, aA8, aA9, bIb, bIc, bId, aBa, bIe, bIf, bIg, xa, bIh int32
	var aBb, bIi, bIj, bIk, id, bIl, xb, kR, aBc, aBd, bIm, bIn, bIo, aBe, bIp, bIq int32
	var aBf, aBg, aBh, aBi, HB, aBj, aBk, fF, aBl, aBm, bIr, bIs, bIt, aBn, bIu, bIv int32
	var bIw, xc, bIx, aBo, bIy, bIz, bIA, ie, bIB, xd, kS, aBp, aBq, bIC, bID, bIE int32
	var aBr, bIF, bIG, aBs, aBt, aBu, aBv, HC, aBw, aBx, ig, aBy, aBz, bIH, bII, bIJ int32
	var xe, bIK, aBA, bIL, bIM, bIN, ih, bIO, xf, kT, aBB, aBC, bIP, bIQ, bIR, aBD int32
	var bIS, bIT, aBE, aBF, aBG, aBH, HD, aBI, aBJ, bIU, bIV, kU, aBK, bIW, aBL, bIX int32
	var bIY, bIZ, AW, aBM, aBN, aBO, aBP, aBQ, aBR, aBS, aBT, HE, aBU, AX, bI0, aBV int32
	var bI1, bI2, ab, ii, aBW, bI3, bI4, bI5, bI6, bI7, bI8, aBX, bI9, bJa, aBY, aBZ int32
	var aB0, aB1, dU, aB2, bJb, bJc, bJd, aB3, bJe, bJf, bJg, aB4, bJh, bJi, bJj, xg int32
	var HF, bJk, bJl, bJm, bJn, fG, bJo, xh, bJp, bJq, bJr, aB5, bJs, bJt, aB6, aB7 int32
	var xi, aB8, aB9, dV, aCa, bJu, bJv, bJw, aCb, bJx, bJy, bJz, aCc, bJA, bJB, bJC int32
	var xj, HG, bJD, bJE, bJF, bJG, fH, bJH, xk, bJI, bJJ, bJK, aCd, bJL, bJM, aCe int32
	var aCf, AY, aCg, aCh, aCi, dW, aCj, bJN, bJO, bJP, aCk, bJQ, bJR, bJS, aCl, bJT int32
	var bJU, bJV, xl, HH, bJW, bJX, bJY, bJZ, fI, bJ0, xm, bJ1, bJ2, bJ3, aCm, bJ4 int32
	var bJ5, aCn, aCo, xn, aCp, aCq, fJ, aCr, bJ6, bJ7, bJ8, aCs, bJ9, bKa, bKb, xo int32
	var HI, bKc, bKd, bKe, bKf, fK, bKg, xp, bKh, bKi, bKj, aCt, bKk, bKl, aCu, aCv int32
	var AZ, aCw, aCx, aCy, ij, aCz, bKm, bKn, bKo, xq, HJ, bKp, bKq, bKr, bKs, fL int32
	var bKt, xr, bKu, bKv, bKw, aCA, bKx, bKy, aCB, aCC, xs, aCD, aCE, aCF, bKz, bKA int32
	var bKB, dX, bKC, HK, HL, bKD, bKE, ik, bKF, aCG, bKG, aCH, bKH, bKI, kV, aCI int32
	var aCJ, bKJ, bKK, bKL, kW, aCK, xt, bKM, aCL, aCM, aCN, aCO, aCP, aCQ, qF, aCR int32
	var aCS, qG, aCT, aCU, bKN, bKO, bKP, A0, aCV, aCW, aCX, aCY, aCZ, aC0, aC1, aC2 int32
	var A1, bKQ, aC3, bKR, bKS, aa, il, aC4, bKT, bKU, bKV, bKW, bKX, bKY, aC5, bKZ int32
	var bK0, aC6, aC7, aC8, dY, aC9, bK1, bK2, bK3, aDa, bK4, bK5, bK6, aDb, bK7, bK8 int32
	var bK9, xu, HM, bLa, bLb, bLc, bLd, fM, bLe, xv, bLf, bLg, bLh, aDc, bLi, bLj int32
	var aDd, aDe, A2, aDf, aDg, aDh, dZ, aDi, bLk, bLl, bLm, aDj, bLn, bLo, bLp, aDk int32
	var bLq, bLr, bLs, xw, HN, bLt, bLu, bLv, bLw, fN, bLx, xx, bLy, bLz, bLA, aDl int32
	var bLB, bLC, aDm, qH, aDn, aDo, d0, aDp, bLD, bLE, bLF, aDq, bLG, bLH, bLI, aDr int32
	var bLJ, bLK, bLL, xy, HO, bLM, bLN, bLO, bLP, fO, bLQ, xz, bLR, bLS, bLT, aDs int32
	var bLU, bLV, aDt, aDu, A3, aDv, aDw, aDx, fP, aDy, bLW, bLX, bLY, aDz, bLZ, bL0 int32
	var bL1, xA, HP, bL2, bL3, bL4, bL5, fQ, bL6, xB, bL7, bL8, bL9, aDA, bMa, bMb int32
	var aDB, qI, aDC, aDD, im, aDE, bMc, bMd, bMe, xC, HQ, bMf, bMg, bMh, bMi, fR int32
	var bMj, xD, bMk, bMl, bMm, aDF, bMn, bMo, aDG, aDH, A4, aDI, aDJ, aDK, bMp, bMq int32
	var HR, bMr, cB, bMs, xE, bMt, bMu, in, aDL, bMv, aDM, bMw, aDN, bMx, bMy, HS int32
	var HT, aDO, aDP, bMz, A5, bMA, kX, aDQ, bMB, xF, aDR, aDS, HU, aDT, aDU, b1 int32
	var b2, b3, b4, b5, qJ, aDV, aDW, HV, aDX, bMC, bMD, bME, xG, aDY, aDZ, aD0 int32
	var aD1, aD2, aD3, aD4, bMF, bMG, cR, bMH, bMI, kY, bMJ, bMK, qK, qL, HW, bML int32
	var xH, aD5, bMM, aD6, qM, aD7, aD8, HX, aD9, aEa, aEb, aEc, aEd, bMN, qN, xI int32
	var aEe, aEf, qO, qP, aEg, aEh, aEi, aEj, aEk, aEl, bMO, bMP, bMQ, xJ, aEm, aEn int32
	var HY, bMR, bMS, d1, bMT, bMU, aEo, bMV, bMW, qQ, HZ, bMX, kZ, aEp, bMY, qR int32
	var aEq, aEr, aEs, aEt, H0, aEu, aEv, aEw, aEx, bMZ, aEy, qS, aEz, aEA, bM0, qT int32
	var A6, aEB, aEC, H1, aED, aEE, H2, aEF, bM1, bM2, bM3, qU, aEG, aEH, bM4, bM5 int32
	var fS, bM6, bM7, k0, bM8, bM9, qV, qW, aEI, bNa, k1, aEJ, bNb, aEK, aEL, aEM int32
	var aEN, aEO, aEP, aEQ, aER, aES, aET, bNc, qX, H3, aEU, aEV, aEW, qY, aEX, aEY int32
	var aEZ, aE0, aE1, aE2, bNd, bNe, bNf, bNg, H4, aE3, aE4, aE5, bNh, bNi, aE6, H5 int32
	var bNj, bNk, k2, bNl, bNm, qZ, aE7, aE8, bNn, k3, aE9, q0, aFa, aFb, aFc, aFd int32
	var aFe, aFf, aFg, aFh, aFi, xK, xL, xM, xN, xO, H6, H7, H8, H9, Ia, Ib int32
	var fT, bNo, q1, k4, aFj, aFk, bNp, q2, Ic, Id, aFl, aFm, aFn, aFo, aFp, bNq int32
	var bNr, bNs, k5, aFq, aFr, bNt, bNu, aFs, Ie, bNv, bNw, xP, bNx, q3, aFt, aFu int32
	var If, aFv, aFw, aFx, aFy, bNy, bNz, bNA, k6, aFz, aFA, aFB, A7, bNB, aFC, bNC int32
	var bND, aj, Ig, k7, aFD, bNE, bNF, bNG, aFE, bNH, bNI, bNJ, bNK, bNL, bNM, bNN int32
	var aFF, aFG, bNO, bNP, aFH, Ih, aFI, aFJ, bNQ, bNR, bNS, aFK, bNT, bNU, bNV, bNW int32
	var aFL, k8, bNX, bNY, bNZ, aFM, bN0, bN1, bN2, bN3, aFN, k9, bN4, bN5, io, la int32
	var bN6, bN7, bN8, bN9, aFO, lb, bOa, A8, aFP, aFQ, aFR, aFS, Ii, aFT, bOb, bOc int32
	var bOd, aFU, bOe, bOf, bOg, bOh, xQ, Ij, bOi, bOj, bOk, bOl, fU, bOm, Ik, aFV int32
	var Il, aFW, aFX, bOn, bOo, bOp, aFY, bOq, bOr, aFZ, aF0, aF1, aF2, aF3, aF4, Im int32
	var bOs, aF5, bOt, bOu, ip, lc, bOv, bOw, bOx, aF6, bOy, bOz, aF7, q4, aF8, aF9 int32
	var aGa, bOA, bOB, bOC, cC, ld, bOD, xR, bOE, bOF, iq, In, bOG, aGb, bOH, aGc int32
	var bOI, bOJ, le, aGd, aGe, aGf, bOK, Io, bOL, lf, aGg, xS, aGh, aGi, aGj, aGk int32
	var aGl, aGm, aGn, aGo, bOM, Ip, q5, aGp, bON, bOO, bOP, aGq, Iq, aGr, aGs, aGt int32
	var aGu, aGv, aGw, aGx, A9, bOQ, aGy, bOR, bOS, aQ, ir, lg, aGz, bOT, bOU, bOV int32
	var bOW, bOX, bOY, aGA, bOZ, bO0, aGB, aGC, aGD, d2, lh, aGE, bO1, bO2, bO3, aGF int32
	var bO4, bO5, bO6, aGG, bO7, bO8, bO9, xT, Ir, bPa, bPb, bPc, bPd, Is, bPe, bPf int32
	var xU, bPg, bPh, bPi, aGH, aGI, bPj, bPk, aGJ, li, It, aGK, aGL, aGM, bPl, bPm int32
	var bPn, Iu, lj, bPo, xV, bPp, bPq, is, bPr, aGN, bPs, aGO, bPt, bPu, lk, aGP int32
	var aGQ, aGR, Iv, bPv, ll, aGS, xW, aGT, aGU, aGV, aGW, it, iu, iv, iw, aGX int32
	var bPw, q6, aGY, aGZ, aG0, bPx, bPy, bPz, aG1, aG2, aG3, Iw, aG4, aG5, aG6, aG7 int32
	var aG8, Ba, bPA, aG9, bPB, bPC, ae, Ix, lm, aHa, bPD, bPE, bPF, aHb, bPG, bPH int32
	var bPI, bPJ, aHc, bPK, bPL, bPM, bPN, aHd, bPO, bPP, bPQ, bPR, bPS, bPT, bPU, aHe int32
	var aHf, bPV, bPW, aHg, Iy, aHh, aHi, bPX, bPY, bPZ, aHj, bP0, bP1, bP2, bP3, aHk int32
	var ln, bP4, bP5, bP6, aHl, bP7, bP8, bP9, bQa, aHm, lo, bQb, bQc, bQd, aHn, bQe int32
	var bQf, bQg, bQh, aHo, lp, Iz, aHp, bQi, bQj, bQk, aHq, bQl, bQm, bQn, bQo, aHr int32
	var bQp, bQq, bQr, bQs, xX, IA, bQt, bQu, bQv, bQw, fV, bQx, IB, aHs, IC, aHt int32
	var aHu, bQy, bQz, bQA, aHv, bQB, bQC, aHw, aHx, aHy, aHz, cS, lq, aHA, bQD, bQE int32
	var bQF, aHB, bQG, bQH, bQI, aHC, bQJ, bQK, bQL, aHD, bQM, bQN, bQO, xY, ID, bQP int32
	var bQQ, bQR, bQS, IE, bQT, bQU, aHE, IF, aHF, bQV, aHG, xZ, bQW, bQX, bQY, aHH int32
	var aHI, bQZ, bQ0, aHJ, lr, IG, aHK, aHL, aHM, bQ1, bQ2, bQ3, IH, ls, bQ4, x0 int32
	var bQ5, bQ6, ix, bQ7, aHN, bQ8, aHO, bQ9, bRa, lt, aHP, aHQ, aHR, II, bRb, lu int32
	var aHS, x1, aHT, aHU, aHV, aHW, aHX, bRc, q7, aHY, aHZ, aH0, bRd, bRe, bRf, aH1 int32
	var aH2, aH3, IJ, aH4, aH5, aH6, aH7, aH8, cb, bRg, bRh, bRi, bRj, bRk, bRl, bRm int32
	var bRn, bRo, bRp, bRq, bRr, bRs, bRt, bRu, aH9, bRv, bRw, bRx, aIa, aIb, fW, aIc int32
	var bRy, bRz, bRA, aId, bRB, bRC, bRD, x2, IK, bRE, bRF, bRG, bRH, IL, bRI, bRJ int32
	var x3, aIe, aIf, bRK, bRL, bRM, bRN, IM, aIg, aIh, q8, IN, bRO, aIi, bRP, aIj int32
	var aIk, d3, aIl, bRQ, bRR, bRS, aIm, bRT, bRU, bRV, aIn, bRW, bRX, bRY, x4, bRZ int32
	var aIo, bR0, bR1, bR2, iy, bR3, x5, lv, q9, aIp, aIq, IO, bR4, bR5, bR6, aIr int32
	var bR7, bR8, aIs, lw, aIt, aIu, aIv, bR9, bSa, bSb, bSc, lx, bSd, aIw, bSe, bSf int32
	var bSg, ly, aIx, aIy, IP, aIz, aIA, aIB, bSh, bSi, iz, aIC, bSj, bSk, bSl, bSm int32
	var aID, bSn, Bb, aIE, aIF, aIG, Bc, IQ, bSo, bSp, bSq, bSr, IR, bSs, bSt, ad int32
	var bSu, bSv, af, bSw, bSx, fX, bSy, bSz, bSA, lz, aIH, bSB, bSC, x6, bSD, bSE int32
	var ra, aII, aIJ, rb, Bd, aIK, aIL, aIM, aIN, cT, IS, aIO, aIP, aIQ, aIR, bSF int32
	var bSG, fY, bSH, bSI, bSJ, rc, bSK, rd, aIS, aIT, aIU, bSL, bSM, re, bSN, bSO int32
	var rf, aIV, aIW, aIX, rg, aIY, aIZ, aI0, aI1, rh, aI2, aI3, aI4, aI5, aI6, ri int32
	var IT, aI7, aI8, aI9, aJa, bSP, bSQ, iA, bSR, bSS, x7, bST, bSU, rj, aJb, aJc int32
	var bSV, rk, x8, aJd, aJe, rl, IU, aJf, aJg, aJh, aJi, iB, IV, aJj, aJk, aJl int32
	var aJm, bSW, bSX, rm, Be, bSY, bSZ, x9, bS0, bS1, rn, aJn, aJo, bS2, ro, aJp int32
	var aJq, rp, aJr, aJs, aJt, aJu, fZ, Bf, aJv, aJw, aJx, aJy, bS3, bS4, rq, bS5 int32
	var bS6, ya, bS7, bS8, rr, aJz, aJA, bS9, rs, IW, aJB, aJC, rt, aJD, aJE, aJF int32
	var aJG, iC, IX, aJH, aJI, aJJ, aJK, bTa, bTb, lA, IY, aJL, bTc, bTd, yb, IZ int32
	var bTe, bTf, ru, aJM, aJN, bTg, rv, aJO, aJP, rw, Bg, aJQ, aJR, aJS, aJT, f0 int32
	var aJU, aJV, aJW, aJX, aJY, bTh, bTi, lB, bTj, bTk, rx, bTl, bTm, ry, aJZ, aJ0 int32
	var aJ1, bTn, rz, aJ2, aJ3, aJ4, rA, aJ5, aJ6, aJ7, aJ8, rB, I0, aJ9, aKa, aKb int32
	var aKc, aKd, aKe, bTo, bTp, lC, Bh, bTq, bTr, rC, I1, aKf, I2, bTs, bTt, lD int32
	var aKg, lE, aKh, aKi, aKj, aKk, aKl, aKm, aKn, aKo, aKp, aKq, aKr, bTu, bTv, rD int32
	var I3, rE, aKs, aKt, aKu, aKv, aKw, aKx, aKy, yc, rF, aKz, aKA, aKB, aKC, bTw int32
	var bTx, bTy, aKD, aKE, aKF, aKG, aKH, aKI, bTz, bTA, bTB, I4, aKJ, aKK, aKL, I5 int32
	var bTC, aKM, bTD, aKN, Bi, d4, aKO, bTE, bTF, bTG, aKP, bTH, bTI, bTJ, aKQ, bTK int32
	var bTL, bTM, yd, bTN, aKR, bTO, bTP, bTQ, iD, bTR, ye, lF, aKS, aKT, aKU, I6 int32
	var bTS, bTT, bTU, aKV, bTV, bTW, aKW, rG, aKX, aKY, aKZ, bTX, bTY, bTZ, bT0, lG int32
	var bT1, aK0, bT2, bT3, bT4, rH, aK1, aK2, I7, aK3, aK4, aK5, bT5, bT6, aK6, I8 int32
	var bT7, bT8, rI, bT9, bUa, rJ, aK7, rK, aK8, aK9, aLa, aLb, bUb, rL, lH, I9 int32
	var aLc, aLd, aLe, aLf, aLg, aLh, bUc, bUd, bUe, aLi, aLj, aLk, bUf, bUg, iE, bUh int32
	var aLl, bUi, aLm, bUj, bUk, iF, aLn, aLo, bUl, bUm, rM, lI, aLp, rN, aLq, aLr int32
	var aLs, aLt, lJ, aLu, cD, aLv, aLw, aLx, d5, lK, Ja, aLy, bUn, bUo, by, Jb int32
	var Jc, bUp, bUq, bUr, Bj, aLz, aLA, aLB, Jd, aLC, bUs, bUt, bUu, bUv, bUw, bUx int32
	var aLD, aLE, bUy, bUz, aLF, Je, aLG, aLH, bUA, bUB, bUC, aLI, bUD, bUE, bUF, bUG int32
	var aLJ, yf, bUH, bUI, Jf, bUJ, bUK, bUL, iG, yg, bUM, aLK, bUN, aLL, bUO, bUP int32
	var lL, Bk, aLM, aLN, bUQ, rO, aLO, aLP, yh, aLQ, bUR, bUS, bUT, aLR, aLS, Jg int32
	var aLT, aLU, aLV, aLW, aLX, aLY, aLZ, aL0, rP, aL1, aL2, bUU, bUV, bUW, lM, aL3 int32
	var aL4, aL5, aL6, aL7, aL8, aL9, aMa, aMb, Jh, Ji, Jj, Jk, aMc, aMd, aMe, aMf int32
	var aMg, aMh, aMi, aMj, aMk, Bl, rQ, aMl, aMm, aMn, aMo, aMp, aMq, aMr, aMs, aMt int32
	var aMu, aMv, aMw, Jl, aMx, aMy, aMz, aMA, aMB, aMC, aMD, aME, aMF, aMG, aMH, Jm int32
	var aMI, aMJ, aMK, aML, aMM, aMN, lN, aMO, aMP, aMQ, lO, lP, lQ, rR, Jn, aMR int32
	var aMS, aMT, Bm, Jo, aMU, aMV, aMW, Bn, aMX, aMY, Bo, aMZ, aM0, aM1, Jp, Jq int32
	var Jr, Js, aM2, rS, aM3, aM4, aM5, aM6, Bp, Jt, aM7, aM8, aM9, Bq, Ju, aNa int32
	var aNb, aNc, Br, rT, yi, rU, yj, aNd, yk, yl, aNe, rV, rW, aNf, aNg, ym int32
	var rX, yn, rY, yo, Jv, Bs, Bt, aNh, yp, aNi, aNj, aNk, Bu, Bv, Jw, Jx int32
	var Jy, aNl, Bw, aNm, aNn, Jz, JA, JB, JC, JD, JE, JF, JG, Bx, By, JH int32
	var JI, JJ, JK, JL, Bz, BA, BB, BC, aNo, aNp, JM, aNq, aNr, aNs, aNt, aNu int32
	var BD, BE, JN, JO, JP, BF, BG, BH, BI, BJ, BK, BL, yq, aNv, aNw, aNx int32
	var aNy, aNz, aNA, aNB, aNC, aND, aNE, JQ, JR, JS, JT, JU, JV, JW, yr, aNF int32
	var aNG, aNH, aNI, aNJ, aNK, ys, aNL, aNM, aNN, aNO, aNP, JX, JY, JZ, J0, J1 int32
	var J2, yt, aNQ, aNR, aNS, aNT, aNU, aNV, aNW, aNX, aNY, aNZ, J3, J4, J5, J6 int32
	var J7, J8, J9, yu, aN0, aN1, aN2, aN3, aN4, aN5, yv, aN6, aN7, aN8, aN9, aOa int32
	var Ka, Kb, Kc, Kd, Ke, Kf, aOb, aOc, aOd, aOe, aOf, aOg, rZ, aOh, yw, aOi int32
	var aOj, aOk, yx, r0, r1, aOl, aOm, aOn, Kg, aOo, aOp, aOq, BM, r2, yy, yz int32
	var yA, yB, yC, yD, aOr, BN, BO, BP, aOs, aOt, Kh, lR, lS, aOu, aOv, aOw int32
	var aOx, BQ, BR, f1, f2, Ki, cc, cd, aOy, aOz, aOA, aOB, aOC, Kj, BS, BT int32
	var BU, BV, BW, aOD, aOE, Kk, aOF, aOG, aOH, aOI, Kl, BX, BY, BZ, B0, Km int32
	var B1, B2, B3, B4, aOJ, aOK, aOL, aOM, aON, B5, Kn, aOO, aOP, aOQ, Ko, Kp int32
	var Kq, Kr, Ks, aOR, aOS, aOT, Kt, Ku, Kv, Kw, aOU, aOV, aOW, aOX, aOY, aOZ int32
	var aO0, Kx, Ky, Kz, KA, KB, bz, bA, bB, bC, bD, bE, KC, KD, aO1, aO2 int32
	var aO3, aO4, aO5, aO6, aO7, yE, yF, KE, aO8, KF, KG, KH, KI, KJ, KK, KL int32
	var B6, B7, B8, B9, aO9, aPa, aPb, aPc, aPd, aPe, aPf, aPg, aPh, aPi, aPj, aPk int32
	var aPl, KM, KN, aPm, aPn, aPo, aPp, aPq, aPr, aPs, aPt, aPu, aPv, aPw, aPx, aPy int32
	var aPz, Ca, aPA, aPB, aPC, aPD, Cb, aPE, aPF, aPG, Cc, aPH, Cd, aPI, aPJ, aPK int32
	var KO, Ce, Cf, Cg, aPL, KP, KQ, KR, aPM, aPN, aPO, aPP, aPQ, Ch, Ci, Cj int32
	var KS, KT, lT, r3, yG, KU, KV, aPR, aPS, aPT, KW, cU, cV, cW, cX, cY int32
	var cZ, c0, aPU, aPV, aPW, aPX, aPY, aPZ, r4, KX, KY, KZ, iH, aP0, f3, f4 int32
	var f5, aP1, f6, f7, f8, f9, ga, K0, K1, K2, K3, r5, r6, r7, K4, aP2 int32
	var aP3, yH, aP4, aP5, aP6, yI, cp, cq, cr, K5, aP7, aP8, aP9, K6, aQa, aQb int32
	var aQc, aQd, aQe, Ck, aQf, aQg, aQh, aQi, aQj, K7, Cl, Cm, Cn, Co, Cp, Cq int32
	var Cr, Cs, aQk, aQl, yJ, aQm, Ct, aQn, aQo, aQp, aQq, aQr, aQs, aQt, aQu, Cu int32
	var aQv, aQw, aQx, aQy, aQz, aQA, aQB, aQC, aQD, aQE, yK, r8, Cv, r9, aQF, aQG int32
	var aQH, aQI, Cw, aQJ, aQK, sa, sb, K8, aQL, yL, yM, yN, aQM, aQN, aQO, aQP int32
	var Cx, Cy, Cz, CA, CB, yO, yP, yQ, yR, yS, yT, aQQ, aQR, aQS, aQT, aQU int32
	var CC, K9, La, Lb, aQV, sc, sd, se, sf, sg, CD, CE, CF, CG, sh, CH int32
	var si, sj, sk, sl, sm, Lc, Ld, Le, Lf, Lg, Lh, aQW, lU, lV, lW, lX int32
	var lY, lZ, l1, l2, aQX, sn, so, yU, yV, CI, c1, d6, aQY, aQZ, aQ0, sp int32
	var CJ, aQ1, CK, sq, aQ2, aQ3, Li, CL, sr, yW, Lj, Lk, ss, iI, iJ, iK int32
	var Ll, st, su, CM, aQ4, ce, cf, aQ5, CN, aQ6, aQ7, yX, sv, yY, yZ, bF int32
	var bG, bH, aQ8, y0, sw, Lm, aQ9, aRa, aRb, aRc, CO, d7, y1, Ln, Lo, Lp int32
	var CP, aRd, CQ, gb, CR, aRe, aRf, aRg, aRh, aRi, aRj, aRk, aRl, CS, aRm, aRn int32
	var CT, CU, y2, aRo, aRp, aRq, aRr, aRs, aRt, aRu, aRv, aRw, sx, Lq, Lr, Ls int32
	var Lt, aRx, aRy, aRz, aRA, aRB, aRC, aRD, Lu, CV, CW, CX, y3, gc, iL, Lv int32
	var CY, Lw, Lx, Ly, Lz, LA, LB, aRE, CZ, d8, d9, ea, eb, ec, LC, aRF int32
	var C0, LD, LE, LF, LG, aRG, aRH, aRI, aRJ, aRK, LH, ed, ee, ef, eg, eh int32
	var ei, ej, ek, aRL, aRM, sy, sz, sA, sB, LI, el, em, en, eo, C1, aRN int32
	var aRO, aRP, aRQ, aRR, aRS, aRT, aRU, C2, C3, C4, C5, aRV, aRW, aRX, aRY, aRZ int32
	var aR0, aR1, aR2, aR3, aR4, aR5, aR6, aR7, aR8, aR9, aSa, aSb, aSc, aSd, aSe, sC int32
	var LJ, LK, LL, LM, LN, aSf, aSg, aSh, aSi, aSj, aSk, aSl, aSm, aSn, aSo, aSp int32
	var aSq, LO, aSr, aSs, aSt, aSu, aSv, aSw, aSx, LP, LQ, LR, LS, y4, sD, sE int32
	var sF, sG, aSy, LT, LU, LV, LW, LX, LY, sH, sI, sJ, sK, sL, sM, sN int32
	var aSz, aSA, y5, C6, LZ, C7, C8, C9, L0, bV, bW, bX, sO, aSB, aSC, aSD int32
	var aSE, L3, aSF, aSG, aSH, cg, ch, ci, cj, ck, cl, aSI, aSJ, aSK, aSL, aSM int32
	var aSN, aSO, L4, L6, Ma, aSP, aSQ, aSR, aSS, aST, aSU, aSV, aSW, aSX, aSY, Da int32
	var Db, Dc, Dd, aSZ, aS0, aS1, aS2, aS3, aS4, aS5, aS6, aS7, aS8, aS9, De, a5 int32
	var a6, a7, aTa, y6, y7, y8, y9, za, aTb, aTc, aTd, aR, aS, aT, aU, aTe int32
	var cE, cF, cG, be, bf, bg, bh, Df, Dg, Dh, Di, Dj, aTf, aTg, aTh, aTi int32
	var aTj, aTk, Mb, Mc, Md, Me, Mf, Mg, Mh, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, aTl, D, E, A, F, G, H, I, J, K, L, aTm, aTn, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, c, d, e, f, g, h, i, j int32
	var k, l, aTo, aTp, l3, l4, l5, l6, l7, l8, l9, ma, mb, Q, R, S int32
	var N, T, U, V, W, X, Y, aTq, aTr, aTs, aTt, aTu, aTv, aTw, aTx, aTy int32
	var aTz, aTA, aTB, cs, aTC, bUX, bUY, bUZ, Mi, aTD, aTE, aTF, aM, aN, gd, ge int32
	var aE, aF, aG, at, au, av, aw, gf, gg, gh, gi, gj, dc, dd, de, df int32
	var dg, dh, Dk, Dl, Dm, Dn, Do, Dp, Dq, aTG, p, n, w, q, x, r int32
	var s, t, u, v, aTH, aTI, aTJ, aTK, Dr, aTL, aTM, aTN, aTO, aTP, aTQ, aTR int32
	var aTS, aTT, aTU, Ds, aTV, aTW, aTX, aTY, bU0, aTZ, bU1, bU2, Mj, aT0, Dt, bU3 int32
	var aT1, aT2, bU4, bU5, bU6, bU7, gk, bU8, bU9, aT3, Mk, Ml int32
	var bVa, bVb, bVc, bVd, Du, bVe, bVf, bVg, bVh int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aUd, aZj, aZr, a0w, a18, a2g, a3k, a42, a6S, a60, a8d, a8V, a9n, a93, baF, baY
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bbh, bbx, bbM, bbV, bc7, bdz, bdS, bd5, bee, bf2, bgl, bgE, bgZ, bhk, bhF, bhU
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bh3, bjm, bjF, bjS, bj5, bkl, bku, bkW, bk9, blp, blC, blP, bl2, bmf, bmn, bmE
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bmX, bng, bnO, bn2, boj, boS, bpp, bp7, bqk, bqA, bqN, bqV, brD, brQ, br6, bsj
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bsr, bsZ, bs7, btZ, bui, buB, buO, bu6, bvm, bvC, bvM, byS, bzb, bzu, bzL, bzT
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bAd, bAT, bA6, bBf, bBz, bBM, bBV, bCF, bDB, bDO, bDX, bEh, bEu, bED, bEX, bFa
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bFj, bFD, bFQ, bFZ, bGj, bGz, bGM, bGU, bHe, bHu, bHH, bHP, bIl, bIB, bIO, bIW
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bJo, bJH, bJ0, bKg, bKt, bKC, bLe, bLx, bLQ, bL6, bMj, bMs, bOm, bOD, bPe, bPo
	_, _, _, _, _, _, _, _, _ = bQx, bQT, bQ4, bRI, bR3, bSd, bTR, bT1, bUJ
	zb = 0
	aT4 = m.G0
	b = aT4 - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zb
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = zb
	aT5 = m.G1
	Mm = *(*int32)(unsafe.Add(a, uint32(aT5)+uint32(_consts[0])))
	if Mm == zb {
		goto tZ
	}
	if Mm == l0 {
		Mk = b
		Ml = zb
		goto ek
	}
	aT6 = m.G1
	aT7 = m.G6
	aT8 = *(*int32)(unsafe.Add(a, uint32(aT7)))
	m.Env.PyErr_SetString(m, aT8, aT6+120523)
	a = m.M
	Mk = b
	Ml = -1
ek:
	m.G0 = Mk + 272
	return Ml
tZ:
	Mn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Mn {
		goto t0
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Mn + 1
t0:
	Mo = m.G1
	*(*int32)(unsafe.Add(a, uint32(Mo)+uint32(_consts[0]))) = l0
	zc = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Mo)+uint32(_consts[1]))) = zc
	mc = 1
	if zc == 0 {
		goto bv
	}
	Mp = *(*int32)(unsafe.Add(a, uint32(zc)))
	if 1073741823 < Mp {
		goto t1
	}
	*(*int32)(unsafe.Add(a, uint32(zc))) = Mp + 1
t1:
	Mq = m.G1
	Mr = m.Env.PyImport_AddModuleRef(m, Mq+19590)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Mq)+uint32(_consts[2]))) = Mr
	if Mr == 0 {
		goto bv
	}
	Ms = m.G1
	Mt = m.Env.PyImport_AddModuleRef(m, Ms+63221)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Ms)+uint32(_consts[3]))) = Mt
	if Mt == 0 {
		goto bv
	}
	Mu = 0
	Dv = m.G1
	aT9 = *(*int32)(unsafe.Add(a, uint32(Dv)+uint32(_consts[0])))
	aUa = *(*int32)(unsafe.Add(a, uint32(Dv)+uint32(_consts[2])))
	aUb = m.Env.PyObject_SetAttrString(m, aT9, Dv+95542, aUa)
	a = m.M
	if aUb < Mu {
		gd = Mu
		ge = mc
		goto K
	}
	aUc = m.G7
	Dw = *(*int32)(unsafe.Add(a, uint32(aUc)))
	if Dw&-65536 == 51314688 {
		goto el
	}
	Mv = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(Dw) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(Dw)>>(uint(Mv)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	Dx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Dx + 24887
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Dx + 54148
	Mw = b + 64
	aUd = m.Env.PyOS_snprintf(m, Mw, int32(200), Dx+72410, b+Mv)
	a = m.M
	Dy = 0
	aUe = m.Env.PyErr_WarnEx(m, Dy, Mw, int32(1))
	a = m.M
	if Dy <= aUe {
		goto el
	}
	gd = Dy
	ge = 1
K:
	aE = 0
	aF = gd
	aG = ge
f:
	at = aE
	au = aF
	av = 0
	aw = aG
e:
	gf = at
	gg = au
	gh = av
	gi = aw
	gj = 0
L:
	dc = gf
	dd = gg
	de = gh
	df = gi
	dg = gj
	dh = 0
y:
	Dk = dc
	Dl = dd
	Dm = de
	Dn = df
	Do = dg
	Dp = dh
	Dq = 0
bw:
	aTG = 0
	p = Dk
	n = b
	w = Dl
	q = Dm
	x = Dn
	r = Do
	s = aTG
	t = Dp
	u = Dq
	v = aTG
b:
	if s == 0 {
		goto bx
	}
	aTH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aTH {
		goto bx
	}
	aTI = aTH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aTI
	if aTI != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bx:
	if v == 0 {
		goto by
	}
	aTJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aTJ {
		goto by
	}
	aTK = aTJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aTK
	if aTK != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
by:
	Dr = *(*int32)(unsafe.Add(a, uint32(n)+56))
	if Dr == 0 {
		goto bz
	}
	aTL = *(*int32)(unsafe.Add(a, uint32(Dr)))
	if 1073741823 < aTL {
		goto bz
	}
	aTM = aTL + -1
	*(*int32)(unsafe.Add(a, uint32(Dr))) = aTM
	if aTM != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, Dr)
	a = m.M
bz:
	if u == 0 {
		goto bA
	}
	aTN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aTN {
		goto bA
	}
	aTO = aTN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aTO
	if aTO != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bA:
	if t == 0 {
		goto bB
	}
	aTP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aTP {
		goto bB
	}
	aTQ = aTP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aTQ
	if aTQ != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bB:
	if r == 0 {
		goto bC
	}
	aTR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aTR {
		goto bC
	}
	aTS = aTR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aTS
	if aTS != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bC:
	if q == 0 {
		goto bD
	}
	aTT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aTT {
		goto bD
	}
	aTU = aTT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aTU
	if aTU != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bD:
	Ds = *(*int32)(unsafe.Add(a, uint32(n)+52))
	if Ds == 0 {
		goto bE
	}
	aTV = *(*int32)(unsafe.Add(a, uint32(Ds)))
	if 1073741823 < aTV {
		goto bE
	}
	aTW = aTV + -1
	*(*int32)(unsafe.Add(a, uint32(Ds))) = aTW
	if aTW != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, Ds)
	a = m.M
bE:
	if p == 0 {
		goto bF
	}
	aTX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aTX {
		goto bF
	}
	aTY = aTX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aTY
	if aTY != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bF:
	bU0 = m.G1
	aTZ = *(*int32)(unsafe.Add(a, uint32(bU0)+uint32(_consts[0])))
	if aTZ == 0 {
		goto t2
	}
	bU1 = m.G1
	bU2 = *(*int32)(unsafe.Add(a, uint32(bU1)+uint32(_consts[1])))
	if w^1|base.B2i32(bU2 == 0) != 0 {
		Dt = aTZ
		goto t3
	}
	Mj = m.G1
	Fn9626(m, Mj+24882, x, Mj+2429)
	a = m.M
	aT0 = *(*int32)(unsafe.Add(a, uint32(Mj)+uint32(_consts[0])))
	if aT0 == 0 {
		gk = n
		goto M
	}
	Dt = aT0
t3:
	bU3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(bU3)+uint32(_consts[0]))) = 0
	aT1 = *(*int32)(unsafe.Add(a, uint32(Dt)))
	if 1073741823 < aT1 {
		gk = n
		goto M
	}
	aT2 = aT1 + -1
	*(*int32)(unsafe.Add(a, uint32(Dt))) = aT2
	if aT2 != 0 {
		gk = n
		goto M
	}
	m.Env.X_Py_Dealloc(m, Dt)
	a = m.M
	gk = n
M:
	bU8 = m.G1
	bU9 = *(*int32)(unsafe.Add(a, uint32(bU8)+uint32(_consts[0])))
	if bU9 != 0 {
		goto t4
	}
	aT3 = -1
t5:
	Mk = gk
	Ml = aT3
	goto ek
bv:
	gd = 0
	ge = mc
	goto K
el:
	Dz = 0
	aUf = m.G1
	Mx = m.Env.PyTuple_New(m, Dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aUf)+uint32(_consts[4]))) = Mx
	if Mx == Dz {
		gd = Dz
		ge = mc
		goto K
	}
	DA = 0
	My = m.G1
	Mz = m.Env.PyBytes_FromStringAndSize(m, My+124857, DA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(My)+uint32(_consts[5]))) = Mz
	if Mz == DA {
		gd = DA
		ge = mc
		goto K
	}
	DB = 0
	MA = m.G1
	MB = m.Env.PyUnicode_FromStringAndSize(m, MA+124857, DB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(MA)+uint32(_consts[6]))) = MB
	if MB == DB {
		gd = DB
		ge = mc
		goto K
	}
	DC = 0
	cm = m.Env.PyBytes_FromStringAndSize(m, DC, int32(42434))
	a = m.M
	if cm == DC {
		gd = DC
		ge = mc
		goto K
	}
	sP = cm + 16
	MC = 0
	MD = MC
	DD = MC
t6:
	aUg = m.G1
	aUh = int32(*(*uint8)(unsafe.Add(a, uint32(aUg+666128+DD))))
	md = MD
	zd = aUh | 65280
	iM = DD + 1
t7:
	if zd&1 == 0 {
		goto t8
	}
	aUi = m.G1
	aUj = int32(*(*uint8)(unsafe.Add(a, uint32(aUi+666128+iM))))
	*(*uint8)(unsafe.Add(a, uint32(sP+md))) = uint8(aUj)
	ME = 1
	zf = md + ME
	zg = iM + ME
t9:
	if 42434 <= uint32(zf) {
		goto ua
	}
	if zd&512 == 0 {
		MD = zf
		DD = zg
		goto t6
	}
	md = zf
	zd = int32(uint32(zd) >> 1)
	iM = zg
	goto t7
ua:
	if zg != 18779 {
		goto ub
	}
	DI = 0
	DJ = DI
	zh = DI
	DK = DI
uc:
	aUn = m.G1
	aUo = int32(*(*uint16)(unsafe.Add(a, uint32(aUn+662848+zh))))
	MI = aUo & 4095
	MJ = 0
	zi = m.Env.PyUnicode_DecodeUTF8(m, sP+DJ, MI, MJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = zi
	if zi == MJ {
		zj = zi
		goto em
	}
	if uint32(DK) < 140 {
		zj = zi
		goto em
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	aUp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	zj = aUp
em:
	if zj != 0 {
		goto ud
	}
	MK = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < MK {
		goto az
	}
	ML = MK + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = ML
	if ML != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
az:
	gd = 0
	ge = 1
	goto K
t8:
	MF = iM + 2
	aUk = m.G1
	MG = aUk + 666128 + iM
	MH = int32(*(*int8)(unsafe.Add(a, uint32(MG))))
	DE = MH & 255
	sQ = int32(*(*uint8)(unsafe.Add(a, uint32(MG+1))))
	if MH <= -1 {
		goto ue
	}
	DF = MF
	ze = sQ
	DG = DE
en:
	DH = ze + 3
	if DH == 0 {
		goto uf
	}
	base.MemoryCopy(m, sP+md, sP+(md-(DG+ze))+-3, DH)
uf:
	zf = DH + md
	zg = DF
	goto t9
ue:
	if !(base.I32_extend8_s(sQ) < 0) {
		DF = MF
		ze = sQ & 31
		DG = sQ<<2&384 + DE
		goto en
	}
	aUl = m.G1
	aUm = int32(*(*uint8)(unsafe.Add(a, uint32(aUl+666128+iM+2))))
	DF = iM + 3
	ze = aUm
	DG = sQ<<7&16256 + DE
	goto en
g:
	aE = 0
	aF = aM
	aG = aN
	goto f
eo:
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	gd = 0
	ge = aTF
	goto K
ub:
	bUX = m.G1
	bUY = m.G6
	bUZ = *(*int32)(unsafe.Add(a, uint32(bUY)))
	m.Env.PyErr_SetString(m, bUZ, bUX+71391)
	a = m.M
	Mi = 1
	aTD = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < aTD {
		aM = 0
		aN = Mi
		goto g
	}
	aTE = aTD + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = aTE
	if aTE != 0 {
		aM = 0
		aN = Mi
		goto g
	}
	aTF = Mi
	goto eo
ug:
	DL = MM
	zk = -360
uh:
	MO = m.G1
	aUr = int32(*(*uint16)(unsafe.Add(a, uint32(MO+665760+zk+360))))
	MP = aUr & 1023
	MQ = m.Env.PyBytes_FromStringAndSize(m, sP+DL, MP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(MO+1039268+zk+4068))) = MQ
	if MQ != 0 {
		goto ui
	}
	DM = 1
	MR = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < MR {
		aM = 0
		aN = DM
		goto g
	}
	MS = MR + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = MS
	if MS != 0 {
		aM = 0
		aN = DM
		goto g
	}
	aTF = DM
	goto eo
ud:
	aUq = m.G1
	*(*int32)(unsafe.Add(a, uint32(aUq+1039268+zh+796))) = zj
	MM = DJ + MI
	MN = DK + 1
	if MN != 728 {
		DJ = MM
		zh = zh + 4
		DK = MN
		goto uc
	}
	goto ug
uj:
	MU = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < MU {
		goto ep
	}
	MV = MU + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = MV
	if MV != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
ep:
	DN = 796
uk:
	aUs = m.G1
	aUt = *(*int32)(unsafe.Add(a, uint32(aUs+1039268+DN)))
	aUu = m.Env.PyObject_Hash(m, aUt)
	a = m.M
	if aUu == -1 {
		goto az
	}
	MW = DN + 4
	if MW != 4068 {
		DN = MW
		goto uk
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1152921504606846976
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 1000000000000000000
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 1125899906842624
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 1000000000000000
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 1099511627776
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 1000000000000
	aUv = m.G1
	me = 0
	zl = -120
	DO = aUv + 684894
	DP = b + -128
ul:
	if 17 < uint32(me) {
		goto um
	}
	aUw = m.G1
	bVa = int64(*(*int8)(unsafe.Add(a, uint32(aUw+684912+me))))
	Du = bVa
bG:
	aUy = m.G1
	MX = m.Env.PyLong_FromLongLong(m, Du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aUy+1039268+zl)+uint32(_consts[7]))) = MX
	if MX == 0 {
		goto az
	}
	MY = zl + 4
	if MY != 0 {
		me = me + 1
		zl = MY
		DO = DO + 2
		DP = DP + 8
		goto ul
	}
	DQ = 0
	aUz = m.Env.PyErr_Occurred(m)
	a = m.M
	if aUz != 0 {
		cs = DQ
		goto s
	}
	aUA = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = aUA
	MZ = 1
	sR = m.Env.PyTuple_Pack(m, MZ, b)
	a = m.M
	if sR == 0 {
		goto un
	}
	M0 = m.G1
	M1 = Fn9600(m, 0, M0+909248, sR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(M0)+uint32(_consts[8]))) = M1
	M2 = *(*int32)(unsafe.Add(a, uint32(sR)))
	if 1073741823 < M2 {
		M4 = M1
		goto uo
	}
	M3 = M2 + -1
	*(*int32)(unsafe.Add(a, uint32(sR))) = M3
	if M3 != 0 {
		goto up
	}
	m.Env.X_Py_Dealloc(m, sR)
	a = m.M
up:
	aUB = m.G1
	aUC = *(*int32)(unsafe.Add(a, uint32(aUB)+uint32(_consts[8])))
	M4 = aUC
uo:
	if M4 != 0 {
		goto eq
	}
un:
	aUD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aUD == 0 {
		goto eq
	}
	aE = DQ
	aF = MZ
	aG = 1
	goto f
ui:
	MT = zk + 4
	if MT != 0 {
		DL = DL + MP
		zk = MT
		goto uh
	}
	goto uj
um:
	if !(19 < uint32(me)) {
		bVb = int64(*(*int16)(unsafe.Add(a, uint32(DO))))
		Du = bVb
		goto bG
	}
	if !(23 < uint32(me)) {
		aUx = m.G1
		bVc = int64(*(*int32)(unsafe.Add(a, uint32(aUx+684944+zl+40))))
		Du = bVc
		goto bG
	}
	bVd = *(*int64)(unsafe.Add(a, uint32(DP)))
	Du = bVd
	goto bG
s:
	aTC = 1
	aE = cs
	aF = aTC
	aG = aTC
	goto f
eq:
	aUE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aUE != 0 {
		cs = DQ
		goto s
	}
	DR = m.G1
	M5 = 0
	aUF = *(*int32)(unsafe.Add(a, uint32(DR)+uint32(_consts[8])))
	M6 = Fn9600(m, aUF, DR+909336, M5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(DR)+uint32(_consts[9]))) = M6
	if M6 != 0 {
		goto uq
	}
	aUG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aUG != 0 {
		cs = M5
		goto s
	}
uq:
	aUH = m.G1
	aUI = *(*int32)(unsafe.Add(a, uint32(aUH)+uint32(_consts[10])))
	if aUI == 0 {
		goto ur
	}
	M7 = 0
	DS = m.G1
	aUJ = *(*int32)(unsafe.Add(a, uint32(DS)+uint32(_consts[0])))
	aUK = *(*int32)(unsafe.Add(a, uint32(DS)+uint32(_consts[11])))
	aUL = *(*int32)(unsafe.Add(a, uint32(DS)+uint32(_consts[12])))
	aUM = m.Env.PyObject_SetAttr(m, aUJ, aUK, aUL)
	a = m.M
	if aUM < M7 {
		cs = M7
		goto s
	}
ur:
	DT = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if DT == 0 {
		M8 = 1
		aE = 0
		aF = M8
		aG = M8
		goto f
	}
	aUN = m.G1
	aUO = m.Env.PyDict_GetItemString(m, DT, aUN+24887)
	a = m.M
	if aUO != 0 {
		goto us
	}
	M9 = 0
	Na = m.G1
	aUP = *(*int32)(unsafe.Add(a, uint32(Na)+uint32(_consts[0])))
	aUQ = m.Env.PyDict_SetItemString(m, DT, Na+24887, aUP)
	a = m.M
	if aUQ < M9 {
		cs = M9
		goto s
	}
us:
	Nb = 0
	aUR = Fn9601(m)
	a = m.M
	if aUR < Nb {
		cs = Nb
		goto s
	}
	Nc = 0
	aUS = Fn9602(m)
	a = m.M
	if aUS < Nc {
		cs = Nc
		goto s
	}
	Nd = 0
	aUT = Fn9603(m)
	a = m.M
	if aUT < Nd {
		cs = Nd
		goto s
	}
	aUU = m.G1
	Ne = m.G5
	*(*int32)(unsafe.Add(a, uint32(aUU)+uint32(_consts[13]))) = Ne
	zm = *(*int32)(unsafe.Add(a, uint32(Ne)))
	if zm < 1073741824 {
		goto ut
	}
	aUV = m.G1
	aUW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aUV)+uint32(_consts[14]))) = aUW
er:
	Ng = 0
	aUZ = Fn9604(m)
	a = m.M
	if aUZ < Ng {
		cs = Ng
		goto s
	}
	Nh = 0
	aU0 = Fn9605(m)
	a = m.M
	if aU0 < Nh {
		cs = Nh
		goto s
	}
	Ni = 0
	aU1 = Fn9606(m)
	a = m.M
	if aU1 < Ni {
		cs = Ni
		goto s
	}
	Nj = 0
	aU2 = Fn9607(m)
	a = m.M
	if aU2 < Nj {
		cs = Nj
		goto s
	}
	Nk = 0
	aU3 = Fn9608(m)
	a = m.M
	if aU3 < Nk {
		cs = Nk
		goto s
	}
	sS = 0
	aU4 = m.G1
	aU5 = *(*int32)(unsafe.Add(a, uint32(aU4)+uint32(_consts[15])))
	mf = Fn9609(m, aU5, sS, sS, sS, sS)
	a = m.M
	if mf != 0 {
		goto uu
	}
	aE = sS
	aF = 1
	aG = 5
	goto f
ut:
	aUX = m.G1
	Nf = m.G5
	*(*int32)(unsafe.Add(a, uint32(aUX)+uint32(_consts[14]))) = Nf
	*(*int32)(unsafe.Add(a, uint32(Nf))) = zm + 1
	if zm == 1073741823 {
		goto er
	}
	aUY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aUY))) = zm + 2
	goto er
uu:
	Nl = 0
	Nm = m.G1
	aU6 = *(*int32)(unsafe.Add(a, uint32(Nm)+uint32(_consts[1])))
	aU7 = *(*int32)(unsafe.Add(a, uint32(Nm)+uint32(_consts[15])))
	aU8 = m.Env.PyDict_SetItem(m, aU6, aU7, mf)
	a = m.M
	if Nl <= aU8 {
		goto uv
	}
	cE = Nl
	cF = mf
	cG = 5
v:
	be = cE
	bf = cF
	bg = cG
	bh = 0
k:
	Df = be
	Dg = bf
	Dh = bg
	Di = 0
	Dj = bh
bH:
	aTf = Df
	aTg = 0
	aTh = Dg
	aTi = Dh
	aTj = Di
	aTk = Dj
uw:
	Mb = aTf
	Mc = aTg
	Md = aTh
	Me = 0
	Mf = aTi
	Mg = aTj
	Mh = aTk
es:
	aV = Mb
	aW = Mc
	aX = Md
	aY = Me
	aZ = Mf
	a0 = 0
	a1 = Mg
	a2 = Mh
i:
	aTl = 0
	D = aV
	E = aW
	A = aX
	F = aY
	G = aTl
	H = aZ
	I = a0
	J = a1
	K = a2
	L = aTl
c:
	aTm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aTm {
		goto et
	}
	aTn = aTm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aTn
	if aTn != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
et:
	c2 = D
	c3 = b
	c4 = L
	c5 = G
	c6 = H
	c7 = I
	c8 = J
	c9 = K
	da = E
	db = F
E:
	if c2 == 0 {
		l3 = c3
		l4 = c4
		l5 = c5
		l6 = c6
		l7 = c7
		l8 = c8
		l9 = c9
		ma = da
		mb = db
		goto ad
	}
	c = c2
	d = c3
	e = c4
	f = c5
	g = c6
	h = c7
	i = c8
	j = c9
	k = da
	l = db
a:
	aTo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aTo {
		l3 = d
		l4 = e
		l5 = f
		l6 = g
		l7 = h
		l8 = i
		l9 = j
		ma = k
		mb = l
		goto ad
	}
	aTp = aTo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aTp
	if aTp != 0 {
		l3 = d
		l4 = e
		l5 = f
		l6 = g
		l7 = h
		l8 = i
		l9 = j
		ma = k
		mb = l
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l3 = d
	l4 = e
	l5 = f
	l6 = g
	l7 = h
	l8 = i
	l9 = j
	ma = k
	mb = l
ad:
	if l5 != 0 {
		Q = l3
		R = 0
		S = l4
		N = l5
		T = l6
		U = l7
		V = l8
		W = l9
		X = ma
		Y = mb
		goto d
	}
	aTs = 0
	aTt = l3
	aTu = 1
	aTv = l6
	aTw = l4
	aTx = l7
	aTy = l8
	aTz = l9
	aTA = ma
	aTB = mb
ux:
	p = aTs
	n = aTt
	w = aTu
	q = aTz
	x = aTv
	r = aTy
	s = aTw
	t = aTA
	u = aTB
	v = aTx
	goto b
d:
	aTq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aTq {
		goto eu
	}
	aTr = aTq + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aTr
	if aTr != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	p = R
	n = Q
	w = 1
	q = W
	x = T
	r = V
	s = S
	t = X
	u = Y
	v = U
	goto b
uv:
	Nn = *(*int32)(unsafe.Add(a, uint32(mf)))
	if 1073741823 < Nn {
		goto ev
	}
	No = Nn + -1
	*(*int32)(unsafe.Add(a, uint32(mf))) = No
	if No != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, mf)
	a = m.M
ev:
	sT = 0
	aU9 = m.G1
	aVa = *(*int32)(unsafe.Add(a, uint32(aU9)+uint32(_consts[16])))
	mg = Fn9609(m, aVa, sT, sT, sT, sT)
	a = m.M
	if mg == 0 {
		aE = sT
		aF = 1
		aG = 6
		goto f
	}
	Np = 0
	Nq = m.G1
	aVb = *(*int32)(unsafe.Add(a, uint32(Nq)+uint32(_consts[1])))
	aVc = *(*int32)(unsafe.Add(a, uint32(Nq)+uint32(_consts[17])))
	aVd = m.Env.PyDict_SetItem(m, aVb, aVc, mg)
	a = m.M
	if !(Np <= aVd) {
		cE = Np
		cF = mg
		cG = 6
		goto v
	}
	Nr = *(*int32)(unsafe.Add(a, uint32(mg)))
	if 1073741823 < Nr {
		goto ew
	}
	Ns = Nr + -1
	*(*int32)(unsafe.Add(a, uint32(mg))) = Ns
	if Ns != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, mg)
	a = m.M
ew:
	sU = 0
	aVe = m.G1
	aVf = *(*int32)(unsafe.Add(a, uint32(aVe)+uint32(_consts[18])))
	mh = Fn9609(m, aVf, sU, sU, sU, sU)
	a = m.M
	if mh == 0 {
		aE = sU
		aF = 1
		aG = 7
		goto f
	}
	Nt = 0
	Nu = m.G1
	aVg = *(*int32)(unsafe.Add(a, uint32(Nu)+uint32(_consts[1])))
	aVh = *(*int32)(unsafe.Add(a, uint32(Nu)+uint32(_consts[18])))
	aVi = m.Env.PyDict_SetItem(m, aVg, aVh, mh)
	a = m.M
	if !(Nt <= aVi) {
		cE = Nt
		cF = mh
		cG = 7
		goto v
	}
	Nv = *(*int32)(unsafe.Add(a, uint32(mh)))
	if 1073741823 < Nv {
		goto ex
	}
	Nw = Nv + -1
	*(*int32)(unsafe.Add(a, uint32(mh))) = Nw
	if Nw != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, mh)
	a = m.M
ex:
	sV = 0
	aVj = m.G1
	aVk = *(*int32)(unsafe.Add(a, uint32(aVj)+uint32(_consts[19])))
	mi = Fn9609(m, aVk, sV, sV, sV, sV)
	a = m.M
	if mi == 0 {
		aE = sV
		aF = 1
		aG = 8
		goto f
	}
	Nx = 0
	Ny = m.G1
	aVl = *(*int32)(unsafe.Add(a, uint32(Ny)+uint32(_consts[1])))
	aVm = *(*int32)(unsafe.Add(a, uint32(Ny)+uint32(_consts[19])))
	aVn = m.Env.PyDict_SetItem(m, aVl, aVm, mi)
	a = m.M
	if !(Nx <= aVn) {
		cE = Nx
		cF = mi
		cG = 8
		goto v
	}
	Nz = *(*int32)(unsafe.Add(a, uint32(mi)))
	if 1073741823 < Nz {
		goto ey
	}
	NA = Nz + -1
	*(*int32)(unsafe.Add(a, uint32(mi))) = NA
	if NA != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, mi)
	a = m.M
ey:
	sW = 0
	aVo = m.G1
	aVp = *(*int32)(unsafe.Add(a, uint32(aVo)+uint32(_consts[20])))
	mj = Fn9609(m, aVp, sW, sW, sW, sW)
	a = m.M
	if mj == 0 {
		aE = sW
		aF = 1
		aG = 9
		goto f
	}
	NB = 0
	NC = m.G1
	aVq = *(*int32)(unsafe.Add(a, uint32(NC)+uint32(_consts[1])))
	aVr = *(*int32)(unsafe.Add(a, uint32(NC)+uint32(_consts[20])))
	aVs = m.Env.PyDict_SetItem(m, aVq, aVr, mj)
	a = m.M
	if !(NB <= aVs) {
		cE = NB
		cF = mj
		cG = 9
		goto v
	}
	ND = *(*int32)(unsafe.Add(a, uint32(mj)))
	if 1073741823 < ND {
		goto ez
	}
	NE = ND + -1
	*(*int32)(unsafe.Add(a, uint32(mj))) = NE
	if NE != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, mj)
	a = m.M
ez:
	zn = m.G1
	aVt = *(*int32)(unsafe.Add(a, uint32(zn)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aVt
	aVu = *(*int32)(unsafe.Add(a, uint32(zn)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aVu
	aVv = *(*int32)(unsafe.Add(a, uint32(zn)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aVv
	DU = 0
	aVw = *(*int32)(unsafe.Add(a, uint32(zn)+uint32(_consts[24])))
	mk = Fn9609(m, aVw, b+64, 3, DU, DU)
	a = m.M
	if mk == 0 {
		aE = DU
		aF = 1
		aG = 10
		goto f
	}
	NF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = NF
	DV = m.G1
	aVx = *(*int32)(unsafe.Add(a, uint32(DV)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aVx
	aVy = *(*int32)(unsafe.Add(a, uint32(DV)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aVy
	aVz = *(*int32)(unsafe.Add(a, uint32(DV)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aVz
	NG = NF
uy:
	aVA = *(*int32)(unsafe.Add(a, uint32(b+64+NG<<2)))
	ml = Fn9610(m, mk, aVA)
	a = m.M
	if ml == 0 {
		goto eA
	}
	aVB = m.G1
	aVC = *(*int32)(unsafe.Add(a, uint32(aVB)+uint32(_consts[1])))
	aVD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aVE = *(*int32)(unsafe.Add(a, uint32(b+64+aVD<<2)))
	aVF = m.Env.PyDict_SetItem(m, aVC, aVE, ml)
	a = m.M
	if aVF < 0 {
		goto eA
	}
	NH = *(*int32)(unsafe.Add(a, uint32(ml)))
	if 1073741823 < NH {
		goto eB
	}
	NI = NH + -1
	*(*int32)(unsafe.Add(a, uint32(ml))) = NI
	if NI != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, ml)
	a = m.M
eB:
	NJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	NK = NJ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = NK
	if NJ < 2 {
		NG = NK
		goto uy
	}
	NL = *(*int32)(unsafe.Add(a, uint32(mk)))
	if 1073741823 < NL {
		goto eC
	}
	NM = NL + -1
	*(*int32)(unsafe.Add(a, uint32(mk))) = NM
	if NM != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, mk)
	a = m.M
eC:
	NN = m.G1
	aVG = *(*int32)(unsafe.Add(a, uint32(NN)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aVG
	NO = *(*int32)(unsafe.Add(a, uint32(NN)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = NO
	DW = 0
	mm = Fn9609(m, NO, b+64, 2, DW, DW)
	a = m.M
	if mm != 0 {
		goto uz
	}
	aE = DW
	aF = 1
	aG = 11
	goto f
h:
	aTe = 0
	aTf = aR
	aTg = aS
	aTh = aT
	aTi = aU
	aTj = aTe
	aTk = aTe
	goto uw
eD:
	aR = aTc
	aS = aTd
	aT = mo
	aU = 12
	goto h
ae:
	aTb = 0
	Dk = y6
	Dl = y7
	Dm = y8
	Dn = y9
	Do = aTb
	Dp = aTb
	Dq = za
	goto bw
j:
	aTa = 0
	y6 = aTa
	y7 = a5
	y8 = aTa
	y9 = a6
	za = a7
	goto ae
eE:
	De = 0
	D = aS4
	E = De
	A = aS5
	F = De
	G = aS6
	H = aS7
	I = De
	J = aS8
	K = aS9
	L = De
	goto c
eF:
	aS4 = aSZ
	aS5 = aS0
	aS6 = aS1
	aS7 = aS2
	aS8 = 0
	aS9 = aS3
	goto eE
aA:
	aSZ = Da
	aS0 = Db
	aS1 = Dc
	aS2 = Dd
	aS3 = 0
	goto eF
eG:
	aSY = 0
	D = aSQ
	E = aSR
	A = aSS
	F = aSY
	G = aST
	H = aSU
	I = aSY
	J = aSV
	K = aSW
	L = aSX
	goto c
bI:
	aSP = 0
	aSQ = L4
	aSR = L6
	aSS = b6
	aST = bj
	aSU = Ma
	aSV = aSP
	aSW = aSP
	aSX = aO
	goto eG
eH:
	aSQ = aSI
	aSR = 0
	aSS = aSJ
	aST = aSK
	aSU = aSL
	aSV = aSM
	aSW = aSN
	aSX = aSO
	goto eG
p:
	aSI = cg
	aSJ = ch
	aSK = ci
	aSL = cj
	aSM = 0
	aSN = ck
	aSO = cl
	goto eH
eI:
	aSH = 0
	cg = aSH
	ch = b6
	ci = bj
	cj = s2
	ck = aSH
	cl = aO
	goto p
eJ:
	L4 = gp
	L6 = aSG
	Ma = s2
	goto bI
eK:
	L4 = gq
	L6 = aSF
	Ma = 145
	goto bI
eL:
	L3 = 0
	D = aSC
	E = aSD
	A = b6
	F = L3
	G = bj
	H = aSE
	I = gr
	J = L3
	K = L3
	L = aO
	goto c
eM:
	aSC = 0
	aSD = aSB
	aSE = 122
	goto eL
n:
	sO = 0
	Q = b
	R = bV
	S = sO
	N = bW
	T = bX
	U = sO
	V = sO
	W = sO
	X = sO
	Y = sO
	goto d
eN:
	bV = Rs
	bW = gt
	bX = 151
	goto n
bJ:
	aR = 0
	aS = L0
	aT = bk
	aU = 157
	goto h
aB:
	C9 = 0
	Mb = C9
	Mc = C9
	Md = bk
	Me = C8
	Mf = 157
	Mg = C9
	Mh = C9
	goto es
bK:
	C7 = 0
	aV = C7
	aW = C7
	aX = bk
	aY = LZ
	aZ = 157
	a0 = bI
	a1 = C7
	a2 = C7
	goto i
af:
	C6 = 0
	aV = C6
	aW = C6
	aX = bk
	aY = y5
	aZ = 157
	a0 = bI
	a1 = C6
	a2 = C6
	goto i
eO:
	bV = aSA
	bW = es
	bX = 244
	goto n
W:
	aSz = 0
	p = sH
	n = b
	w = sI
	q = sJ
	x = sK
	r = sL
	s = aSz
	t = sM
	u = aSz
	v = sN
	goto b
bL:
	sH = LT
	sI = LU
	sJ = LV
	sK = LW
	sL = LX
	sM = 0
	sN = LY
	goto W
X:
	aSy = 0
	LT = aSy
	LU = sD
	LV = sE
	LW = sF
	LX = aSy
	LY = sG
	goto bL
bM:
	y4 = 0
	p = y4
	n = b
	w = LP
	q = y4
	x = LQ
	r = y4
	s = y4
	t = y4
	u = LR
	v = LS
	goto b
eP:
	aSx = 0
	aV = aSr
	aW = aSx
	aX = aSs
	aY = aSx
	aZ = aSt
	a0 = aSu
	a1 = aSv
	a2 = aSw
	goto i
eQ:
	LO = 0
	aSr = LO
	aSs = aSo
	aSt = aSp
	aSu = aSq
	aSv = LO
	aSw = LO
	goto eP
eR:
	aSn = 0
	p = aSg
	n = b
	w = aSh
	q = aSi
	x = aSj
	r = aSk
	s = aSl
	t = aSn
	u = aSn
	v = aSm
	goto b
bN:
	aSf = 0
	aSg = aSf
	aSh = LJ
	aSi = LK
	aSj = LL
	aSk = aSf
	aSl = LM
	aSm = LN
	goto eR
eS:
	sC = 0
	c = gw
	d = b
	e = sC
	f = aSe
	g = 306
	h = sC
	i = sC
	j = sC
	k = sC
	l = sC
	goto a
eT:
	aSe = 0
	goto eS
eU:
	aSd = 0
	p = aR6
	n = b
	w = aR7
	q = aR8
	x = aR9
	r = aSa
	s = aSb
	t = aSc
	u = aSd
	v = aSd
	goto b
eV:
	aR6 = aR0
	aR7 = aR1
	aR8 = aR2
	aR9 = aR3
	aSa = aR4
	aSb = aR5
	aSc = 0
	goto eU
eW:
	aR0 = aRV
	aR1 = aRW
	aR2 = aRX
	aR3 = aRY
	aR4 = 0
	aR5 = aRZ
	goto eV
aC:
	aRV = 0
	aRW = C2
	aRX = C3
	aRY = C4
	aRZ = C5
	goto eW
eX:
	p = aRN
	n = b
	w = aRO
	q = aRP
	x = aRQ
	r = aRR
	s = aRU
	t = aRS
	u = aRT
	v = 0
	goto b
z:
	C1 = 0
	aRN = C1
	aRO = el
	aRP = C1
	aRQ = em
	aRR = C1
	aRS = C1
	aRT = en
	aRU = eo
	goto eX
Y:
	LI = 0
	Mb = sy
	Mc = LI
	Md = sz
	Me = sA
	Mf = sB
	Mg = LI
	Mh = LI
	goto es
eY:
	sy = aRM
	sz = iX
	sA = Es
	sB = 368
	goto Y
eZ:
	aRM = 0
	goto eY
A:
	aRL = 0
	D = ed
	E = ee
	A = ef
	F = eg
	G = aRL
	H = eh
	I = aRL
	J = ei
	K = ej
	L = ek
	goto c
e0:
	LH = 0
	ed = aRG
	ee = LH
	ef = aRH
	eg = LH
	eh = aRI
	ei = LH
	ej = aRJ
	ek = aRK
	goto A
bO:
	aRG = LD
	aRH = LE
	aRI = LF
	aRJ = 0
	aRK = LG
	goto e0
e1:
	C0 = 0
	D = bl
	E = C0
	A = a8
	F = aRF
	G = gA
	H = ni
	I = C0
	J = C0
	K = C0
	L = ay
	goto c
B:
	LC = 0
	ed = d8
	ee = LC
	ef = d9
	eg = LC
	eh = ea
	ei = LC
	ej = eb
	ek = ec
	goto A
e2:
	CZ = 0
	D = bl
	E = CZ
	A = a8
	F = aRE
	G = gB
	H = 413
	I = CZ
	J = CZ
	K = CZ
	L = ay
	goto c
bP:
	LB = 0
	ed = Lw
	ee = LB
	ef = Lx
	eg = Ly
	eh = Lz
	ei = LB
	ej = LB
	ek = LA
	goto A
bQ:
	CY = 0
	D = bl
	E = CY
	A = a8
	F = Lv
	G = CY
	H = 392
	I = gC
	J = CY
	K = CY
	L = ay
	goto c
N:
	sy = 0
	sz = bK
	sA = iL
	sB = 417
	goto Y
F:
	sy = bL
	sz = bK
	sA = gc
	sB = 417
	goto Y
aD:
	y3 = 0
	p = y3
	n = b
	w = az
	q = y3
	x = CV
	r = y3
	s = CW
	t = y3
	u = CX
	v = y3
	goto b
e3:
	Lu = 0
	Q = b
	R = aRy
	S = aRz
	N = aRA
	T = aRB
	U = Lu
	V = aRC
	W = aRD
	X = Lu
	Y = Lu
	goto d
bR:
	aRx = 0
	aRy = Lq
	aRz = Lr
	aRA = Ls
	aRB = Lt
	aRC = aRx
	aRD = aRx
	goto e3
e4:
	sx = 0
	c = ev
	d = b
	e = sx
	f = aRw
	g = 537
	h = sx
	i = sx
	j = sx
	k = sx
	l = sx
	goto a
e5:
	bV = aRv
	bW = ew
	bX = 568
	goto n
e6:
	Q = b
	R = aRo
	S = 0
	N = cH
	T = aRp
	U = aRq
	V = aRr
	W = aRs
	X = aRt
	Y = aRu
	goto d
aE:
	y2 = 0
	aRo = CU
	aRp = 669
	aRq = y2
	aRr = y2
	aRs = y2
	aRt = y2
	aRu = y2
	goto e6
e7:
	CT = 0
	aRo = aRm
	aRp = aRn
	aRq = ct
	aRr = CT
	aRs = CT
	aRt = CT
	aRu = CT
	goto e6
aF:
	aRm = CS
	aRn = 669
	goto e7
e8:
	aRl = 0
	p = aRe
	n = b
	w = aRf
	q = aRg
	x = aRh
	r = aRi
	s = aRk
	t = aRl
	u = aRl
	v = aRj
	goto b
G:
	CR = 0
	D = CR
	E = CR
	A = ax
	F = gb
	G = B
	H = 700
	I = bY
	J = CR
	K = CR
	L = ap
	goto c
e9:
	CQ = 0
	D = CQ
	E = CQ
	A = ax
	F = aRd
	G = B
	H = 736
	I = gJ
	J = CQ
	K = CQ
	L = ap
	goto c
bS:
	CP = 0
	D = Ln
	E = CP
	A = ax
	F = Lo
	G = B
	H = Lp
	I = CP
	J = CP
	K = CP
	L = ap
	goto c
bT:
	y1 = 0
	aRN = y1
	aRO = O
	aRP = y1
	aRQ = gL
	aRR = y1
	aRS = y1
	aRT = y1
	aRU = aJ
	goto eX
C:
	Lw = 0
	Lx = bn
	Ly = d7
	Lz = 759
	LA = aJ
	goto bP
fa:
	bV = YZ
	bW = gM
	bX = 844
	goto n
fb:
	CO = 0
	l3 = b
	l4 = aQ9
	l5 = aRa
	l6 = aRb
	l7 = aRc
	l8 = CO
	l9 = CO
	ma = CO
	mb = CO
	goto ad
bU:
	sy = 0
	sz = cI
	sA = Lm
	sB = 852
	goto Y
ag:
	sw = 0
	D = sw
	E = sw
	A = cI
	F = sw
	G = cv
	H = 852
	I = sw
	J = sw
	K = sw
	L = y0
	goto c
l:
	aQ8 = 0
	gf = aQ8
	gg = bF
	gh = aQ8
	gi = bG
	gj = bH
	goto L
ah:
	bF = yY
	bG = yZ
	bH = 0
	goto l
bV:
	sv = 0
	p = sv
	n = b
	w = O
	q = sv
	x = ZN
	r = sv
	s = sv
	t = sv
	u = sv
	v = cJ
	goto b
fc:
	yX = 0
	Q = b
	R = aQ6
	S = yX
	N = cw
	T = aQ7
	U = cJ
	V = yX
	W = yX
	X = yX
	Y = yX
	goto d
aG:
	aQ6 = CN
	aQ7 = 868
	goto fc
q:
	aQ5 = 0
	at = aQ5
	au = ce
	av = aQ5
	aw = cf
	goto e
aH:
	aQ4 = 0
	d8 = aQ4
	d9 = cx
	ea = 887
	eb = aQ4
	ec = CM
	goto B
Z:
	su = 0
	D = su
	E = su
	A = cx
	F = su
	G = su
	H = 887
	I = cn
	J = su
	K = su
	L = st
	goto c
O:
	Ll = 0
	dc = Ll
	dd = iI
	de = Ll
	df = iJ
	dg = Ll
	dh = iK
	goto y
bW:
	ss = 0
	D = ss
	E = ss
	A = ah
	F = ss
	G = ss
	H = zU
	I = eG
	J = ss
	K = ss
	L = Lk
	goto c
ai:
	Lj = 0
	Df = Lj
	Dg = ah
	Dh = yW
	Di = Lj
	Dj = Lj
	goto bH
aI:
	sr = 0
	D = sr
	E = sr
	A = ah
	F = sr
	G = sr
	H = zV
	I = do
	J = sr
	K = sr
	L = CL
	goto c
fd:
	Li = 0
	aS4 = Li
	aS5 = ah
	aS6 = aQ2
	aS7 = aQ3
	aS8 = Li
	aS9 = Li
	goto eE
aJ:
	sq = 0
	D = sq
	E = sq
	A = ah
	F = sq
	G = sq
	H = zW
	I = dp
	J = sq
	K = sq
	L = CK
	goto c
aK:
	aQ1 = 0
	d8 = aQ1
	d9 = ah
	ea = EU
	eb = aQ1
	ec = CJ
	goto B
fe:
	sp = 0
	D = sp
	E = sp
	A = ah
	F = sp
	G = sp
	H = EV
	I = gR
	J = sp
	K = sp
	L = aQ0
	goto c
ff:
	d8 = aQY
	d9 = bo
	ea = 1053
	eb = 0
	ec = aQZ
	goto B
D:
	aQY = 0
	aQZ = d6
	goto ff
w:
	aQY = bc
	aQZ = c1
	goto ff
aj:
	CI = 0
	sH = CI
	sI = O
	sJ = CI
	sK = yU
	sL = CI
	sM = CI
	sN = yV
	goto W
fg:
	so = 0
	c = gS
	d = b
	e = so
	f = so
	g = 1151
	h = ai
	i = so
	j = so
	k = so
	l = so
	goto a
aL:
	sn = 0
	c = dq
	d = b
	e = sn
	f = sn
	g = 1172
	h = ai
	i = sn
	j = sn
	k = sn
	l = sn
	goto a
S:
	aQX = 0
	D = lU
	E = lV
	A = lW
	F = aQX
	G = aQX
	H = lX
	I = lY
	J = lZ
	K = l1
	L = l2
	goto c
bX:
	aQW = 0
	lU = Lc
	lV = aQW
	lW = Ld
	lX = Le
	lY = Lf
	lZ = aQW
	l1 = Lg
	l2 = Lh
	goto S
aa:
	Lc = si
	Ld = sj
	Le = sk
	Lf = sl
	Lg = 0
	Lh = sm
	goto bX
aM:
	si = 0
	sj = dr
	sk = 1180
	sl = ai
	sm = CH
	goto aa
fh:
	sh = 0
	c = gT
	d = b
	e = sh
	f = sh
	g = 1186
	h = ai
	i = sh
	j = sh
	k = sh
	l = sh
	goto a
aN:
	si = 0
	sj = CD
	sk = CE
	sl = CF
	sm = CG
	goto aa
ab:
	aSr = sc
	aSs = sd
	aSt = se
	aSu = sf
	aSv = sg
	aSw = 0
	goto eP
bY:
	aQV = 0
	sc = aQV
	sd = K9
	se = La
	sf = Lb
	sg = aQV
	goto ab
fi:
	CC = 0
	c = jd
	d = b
	e = aQS
	f = aQT
	g = adO
	h = aQU
	i = CC
	j = CC
	k = CC
	l = CC
	goto a
fj:
	aQR = 0
	aQS = aQR
	aQT = aQQ
	aQU = aQR
	goto fi
fk:
	aQQ = je
	goto fj
fl:
	yT = 0
	p = yT
	n = b
	w = O
	q = yT
	x = E3
	r = yT
	s = jf
	t = yT
	u = yT
	v = eM
	goto b
ak:
	yS = 0
	Q = b
	R = yO
	S = yS
	N = yP
	T = yQ
	U = yR
	V = yS
	W = yS
	X = yS
	Y = yS
	goto d
fm:
	yO = 0
	yP = jg
	yQ = 1246
	yR = eO
	goto ak
aO:
	CB = 0
	c = jh
	d = b
	e = Cy
	f = Cz
	g = 1260
	h = CA
	i = CB
	j = CB
	k = CB
	l = CB
	goto a
fn:
	Cx = 0
	c = C
	d = b
	e = aQM
	f = aQN
	g = aQO
	h = aQP
	i = Cx
	j = Cx
	k = Cx
	l = Cx
	goto a
al:
	aQM = yL
	aQN = yM
	aQO = yN
	aQP = 0
	goto fn
bZ:
	aQL = 0
	yL = aQL
	yM = aQL
	yN = K8
	goto al
fo:
	yL = 0
	yM = gZ
	yN = z1
	goto al
aP:
	sb = 0
	c = C
	d = b
	e = sb
	f = du
	g = 1296
	h = sb
	i = sb
	j = sb
	k = sb
	l = sb
	goto a
aQ:
	sa = 0
	c = C
	d = b
	e = sa
	f = sa
	g = 1304
	h = dv
	i = sa
	j = sa
	k = sa
	l = sa
	goto a
fp:
	d8 = C
	d9 = cL
	ea = 1317
	eb = 0
	ec = aQK
	goto B
fq:
	d8 = C
	d9 = cL
	ea = 1317
	eb = 0
	ec = aQJ
	goto B
fr:
	Cw = 0
	c = C
	d = b
	e = aQG
	f = aQH
	g = 1324
	h = aQI
	i = Cw
	j = Cw
	k = Cw
	l = Cw
	goto a
aR:
	aQF = 0
	aQG = aQF
	aQH = aQF
	aQI = dw
	goto fr
aS:
	r9 = 0
	c = C
	d = b
	e = dx
	f = r9
	g = 1331
	h = r9
	i = r9
	j = r9
	k = r9
	l = r9
	goto a
aT:
	d8 = C
	d9 = dy
	ea = 1338
	eb = 0
	ec = Cv
	goto B
fs:
	r8 = 0
	c = C
	d = b
	e = r8
	f = g0
	g = 1347
	h = r8
	i = r8
	j = r8
	k = r8
	l = r8
	goto a
ft:
	yK = 0
	c = g2
	d = b
	e = aQD
	f = aQE
	g = Fi
	h = yK
	i = yK
	j = yK
	k = yK
	l = yK
	goto a
fu:
	aQD = jy
	aQE = aQC
	goto ft
fv:
	Q = b
	R = aQv
	S = 0
	N = jz
	T = aQw
	U = aQx
	V = aQy
	W = aQz
	X = aQA
	Y = aQB
	goto d
fw:
	Cu = 0
	aQv = aQt
	aQw = aQu
	aQx = jA
	aQy = Cu
	aQz = Cu
	aQA = Cu
	aQB = Cu
	goto fv
fx:
	c = g3
	d = b
	e = aQn
	f = aQo
	g = Fk
	h = aQp
	i = aQq
	j = 0
	k = aQr
	l = aQs
	goto a
fy:
	Ct = 0
	aQn = Ct
	aQo = aQm
	aQp = Ct
	aQq = jB
	aQr = Ct
	aQs = Ct
	goto fx
fz:
	yJ = 0
	Q = b
	R = aQk
	S = jC
	N = g4
	T = aQl
	U = yJ
	V = yJ
	W = yJ
	X = yJ
	Y = yJ
	goto d
aU:
	c2 = Cl
	c3 = b
	c4 = Cm
	c5 = 0
	c6 = Cn
	c7 = Co
	c8 = Cp
	c9 = Cq
	da = Cr
	db = Cs
	goto E
fA:
	K7 = 0
	Cl = aQf
	Cm = K7
	Cn = aQg
	Co = K7
	Cp = aQh
	Cq = aQi
	Cr = aQj
	Cs = K7
	goto aU
fB:
	Ck = 0
	c = o0
	d = b
	e = aQc
	f = aQd
	g = 1445
	h = aQe
	i = Ck
	j = Ck
	k = Ck
	l = Ck
	goto a
fC:
	aQb = 0
	aQc = aQb
	aQd = aQa
	aQe = aQb
	goto fB
fD:
	K6 = 0
	sH = K6
	sI = bp
	sJ = K6
	sK = aP7
	sL = K6
	sM = aP8
	sN = aP9
	goto W
t:
	K5 = 0
	dc = K5
	dd = cp
	de = K5
	df = cq
	dg = K5
	dh = cr
	goto y
fE:
	yI = 0
	Q = b
	R = aP5
	S = yI
	N = eS
	T = aP6
	U = ac
	V = yI
	W = yI
	X = yI
	Y = yI
	goto d
fF:
	aP5 = aP4
	aP6 = 1522
	goto fE
fG:
	yH = 0
	Q = b
	R = aP2
	S = yH
	N = dB
	T = aP3
	U = ac
	V = yH
	W = yH
	X = yH
	Y = yH
	goto d
b0:
	aP2 = K4
	aP3 = 1526
	goto fG
fH:
	r7 = 0
	Q = b
	R = r7
	S = r7
	N = g7
	T = 1533
	U = ac
	V = r7
	W = r7
	X = r7
	Y = r7
	goto d
fI:
	r6 = 0
	c = g8
	d = b
	e = r6
	f = r6
	g = 1536
	h = ac
	i = r6
	j = r6
	k = r6
	l = r6
	goto a
b1:
	r5 = 0
	Q = b
	R = r5
	S = r5
	N = eV
	T = 1539
	U = ac
	V = r5
	W = r5
	X = r5
	Y = r5
	goto d
b2:
	K3 = 0
	LT = K3
	LU = K0
	LV = K3
	LW = K1
	LX = K3
	LY = K2
	goto bL
H:
	c = ar
	d = b
	e = ha
	f = f6
	g = f7
	h = cM
	i = f8
	j = 0
	k = f9
	l = ga
	goto a
I:
	aP1 = 0
	f6 = f3
	f7 = f4
	f8 = aP1
	f9 = aP1
	ga = f5
	goto H
P:
	aP0 = 0
	f3 = aP0
	f4 = iH
	f5 = aP0
	goto I
b3:
	f3 = eX
	f4 = Fq
	f5 = 0
	goto I
fJ:
	KZ = 0
	f6 = KZ
	f7 = Ft
	f8 = hb
	f9 = KZ
	ga = KZ
	goto H
b4:
	f3 = e0
	f4 = Fv
	f5 = 0
	goto I
fK:
	KY = 0
	f6 = KY
	f7 = Fy
	f8 = hc
	f9 = KY
	ga = KY
	goto H
fL:
	f3 = hd
	f4 = FA
	f5 = 0
	goto I
fM:
	KX = 0
	f6 = KX
	f7 = FD
	f8 = he
	f9 = KX
	ga = KX
	goto H
fN:
	f3 = hf
	f4 = FF
	f5 = 0
	goto I
aV:
	r4 = 0
	p = r4
	n = b
	w = g9
	q = r4
	x = FJ
	r = r4
	s = r4
	t = r4
	u = r4
	v = dC
	goto b
fO:
	c = aP
	d = b
	e = aA
	f = aPV
	g = 1584
	h = aPW
	i = aPX
	j = 0
	k = aPY
	l = aPZ
	goto a
x:
	aPU = 0
	c = cU
	d = b
	e = cV
	f = cW
	g = cX
	h = cY
	i = cZ
	j = aPU
	k = aPU
	l = c0
	goto a
fP:
	KW = 0
	cU = aP
	cV = aA
	cW = KW
	cX = aPT
	cY = KW
	cZ = an
	c0 = KW
	goto x
fQ:
	aPS = 0
	cU = aP
	cV = aA
	cW = aPS
	cX = FO
	cY = hh
	cZ = an
	c0 = aPS
	goto x
b5:
	aPR = 0
	cU = aP
	cV = aA
	cW = KU
	cX = KV
	cY = aPR
	cZ = an
	c0 = aPR
	goto x
aW:
	KU = dD
	KV = z6
	goto b5
fR:
	yG = 0
	c = aP
	d = b
	e = aA
	f = yG
	g = 1738
	h = yG
	i = an
	j = yG
	k = yG
	l = yG
	goto a
b6:
	r3 = 0
	p = r3
	n = b
	w = jL
	q = r3
	x = alA
	r = r3
	s = e7
	t = r3
	u = r3
	v = r3
	goto b
b7:
	lT = 0
	c = cN
	d = b
	e = lT
	f = lT
	g = 1753
	h = lT
	i = lT
	j = lT
	k = lT
	l = lT
	goto a
b8:
	aRy = KS
	aRz = aK
	aRA = as
	aRB = KT
	aRC = a4
	aRD = 0
	goto e3
fS:
	KS = 0
	KT = 1764
	goto b8
b9:
	Cj = 0
	c = e8
	d = b
	e = aK
	f = as
	g = 1764
	h = Cj
	i = a4
	j = Cj
	k = Cj
	l = Cj
	goto a
aX:
	Ci = 0
	c = dE
	d = b
	e = aK
	f = as
	g = 1768
	h = Ci
	i = a4
	j = Ci
	k = Ci
	l = Ci
	goto a
fT:
	KS = 0
	KT = 1808
	goto b8
fU:
	Ch = 0
	Q = b
	R = Ch
	S = aK
	N = as
	T = 1809
	U = Ch
	V = a4
	W = Ch
	X = Ch
	Y = dF
	goto d
fV:
	aPQ = 0
	c = ak
	d = b
	e = aPM
	f = bO
	g = aPN
	h = aPO
	i = b7
	j = aPQ
	k = aPQ
	l = aPP
	goto a
ca:
	aPM = KP
	aPN = KQ
	aPO = 0
	aPP = KR
	goto fV
aY:
	aPL = 0
	aPM = Cf
	aPN = Cg
	aPO = aPL
	aPP = aPL
	goto fV
aZ:
	Cf = 0
	Cg = Ce
	goto aY
cb:
	Cf = e9
	Cg = Ah
	goto aY
fW:
	KO = 0
	c = ak
	d = b
	e = aPJ
	f = bO
	g = 1879
	h = aPK
	i = b7
	j = KO
	k = KO
	l = KO
	goto a
fX:
	aPJ = aPI
	aPK = 0
	goto fW
fY:
	aPI = 0
	goto fX
fZ:
	Cd = 0
	c = ak
	d = b
	e = aPH
	f = bO
	g = 1882
	h = Cd
	i = b7
	j = Cd
	k = Cd
	l = Cd
	goto a
f0:
	aPH = hr
	goto fZ
f1:
	Cc = 0
	D = ak
	E = aPE
	A = aPF
	F = Cc
	G = bO
	H = aPG
	I = Cc
	J = b7
	K = Cc
	L = Cc
	goto c
f2:
	Cb = 0
	D = ak
	E = Cb
	A = aPB
	F = Cb
	G = bO
	H = aPC
	I = Cb
	J = b7
	K = Cb
	L = aPD
	goto c
f3:
	aPB = hs
	aPC = 1885
	aPD = aPA
	goto f2
cc:
	Ca = 0
	c = ak
	d = b
	e = fc
	f = bO
	g = 1888
	h = Ca
	i = b7
	j = Ca
	k = Ca
	l = Ca
	goto a
f4:
	aPB = ht
	aPC = 1898
	aPD = aPz
	goto f2
f5:
	c = aL
	d = b
	e = aPs
	f = aPt
	g = aPu
	h = aPv
	i = aPw
	j = 0
	k = aPx
	l = aPy
	goto a
f6:
	aPs = aPn
	aPt = aPo
	aPu = aPp
	aPv = aPq
	aPw = a3
	aPx = 0
	aPy = aPr
	goto f5
cd:
	aPm = 0
	aPn = KM
	aPo = KN
	aPp = Al
	aPq = aPm
	aPr = aPm
	goto f6
f7:
	aPl = 0
	aPn = P
	aPo = aPl
	aPp = aPj
	aPq = aPl
	aPr = aPk
	goto f6
f8:
	aPj = Al
	aPk = 0
	goto f7
ce:
	KM = P
	KN = ff
	goto cd
f9:
	aPi = 0
	c = aL
	d = b
	e = P
	f = aPf
	g = 1927
	h = aPg
	i = a3
	j = aPi
	k = aPi
	l = aPh
	goto a
ga:
	aPe = 0
	aPf = aPd
	aPg = aPe
	aPh = aPe
	goto f9
gb:
	aPc = 0
	c = aL
	d = b
	e = P
	f = aO9
	g = 1930
	h = aPa
	i = a3
	j = aPc
	k = aPc
	l = aPb
	goto a
gc:
	B9 = 0
	c = aL
	d = b
	e = P
	f = hv
	g = 1930
	h = B9
	i = a3
	j = B9
	k = B9
	l = B9
	goto a
gd:
	B8 = 0
	c = aL
	d = b
	e = P
	f = B8
	g = 1933
	h = hw
	i = a3
	j = B8
	k = B8
	l = B8
	goto a
cf:
	B7 = 0
	c = aL
	d = b
	e = P
	f = fi
	g = 1936
	h = B7
	i = a3
	j = B7
	k = B7
	l = B7
	goto a
ge:
	B6 = 0
	c = aL
	d = b
	e = P
	f = B6
	g = 1942
	h = hx
	i = a3
	j = B6
	k = B6
	l = B6
	goto a
cg:
	c = hy
	d = b
	e = cO
	f = KG
	g = KH
	h = KI
	i = KJ
	j = 0
	k = KK
	l = KL
	goto a
gf:
	KF = 0
	KG = aO8
	KH = Gl
	KI = KF
	KJ = bP
	KK = KF
	KL = KF
	goto cg
am:
	KE = 0
	KG = aB
	KH = yE
	KI = KE
	KJ = KE
	KK = KE
	KL = yF
	goto cg
gg:
	c = hy
	d = b
	e = cO
	f = aB
	g = 1955
	h = aO4
	i = aO5
	j = 0
	k = aO6
	l = aO7
	goto a
gh:
	aO3 = 0
	aO4 = aO1
	aO5 = aO3
	aO6 = aO3
	aO7 = aO2
	goto gg
gi:
	KD = 0
	aO4 = KD
	aO5 = hz
	aO6 = KD
	aO7 = KD
	goto gg
m:
	KC = 0
	c = bz
	d = b
	e = bA
	f = bB
	g = bC
	h = bD
	i = KC
	j = KC
	k = KC
	l = bE
	goto a
ch:
	bz = Kx
	bA = Ky
	bB = Kz
	bC = KA
	bD = 0
	bE = KB
	goto m
T:
	bz = aq
	bA = co
	bB = am
	bC = vE
	bD = y
	bE = 0
	goto m
gj:
	c = aq
	d = b
	e = aOX
	f = am
	g = 1974
	h = y
	i = aOY
	j = 0
	k = aOZ
	l = aO0
	goto a
gk:
	aOW = 0
	aOX = aOU
	aOY = aOW
	aOZ = aOW
	aO0 = aOV
	goto gj
gl:
	aOU = hA
	aOV = 0
	goto gk
ci:
	c = aq
	d = b
	e = Kt
	f = am
	g = 1983
	h = y
	i = Ku
	j = 0
	k = Kv
	l = Kw
	goto a
gm:
	aOT = 0
	Kt = aOR
	Ku = aOT
	Kv = aOT
	Kw = aOS
	goto ci
a0:
	Ks = 0
	Kt = Ks
	Ku = dG
	Kv = Ks
	Kw = Ks
	goto ci
cj:
	c = aq
	d = b
	e = Ko
	f = am
	g = 1992
	h = y
	i = Kp
	j = 0
	k = Kq
	l = Kr
	goto a
gn:
	aOQ = 0
	Ko = aOO
	Kp = aOQ
	Kq = aOQ
	Kr = aOP
	goto cj
a1:
	Kn = 0
	Ko = Kn
	Kp = dH
	Kq = Kn
	Kr = Kn
	goto cj
gp:
	B5 = 0
	D = aq
	E = B5
	A = hD
	F = B5
	G = am
	H = 1997
	I = y
	J = B5
	K = B5
	L = aON
	goto c
gq:
	c = aq
	d = b
	e = aOJ
	f = am
	g = 1997
	h = y
	i = aOK
	j = 0
	k = aOL
	l = aOM
	goto a
a2:
	c = aq
	d = b
	e = B1
	f = am
	g = 2007
	h = y
	i = B2
	j = 0
	k = B3
	l = B4
	goto a
ck:
	Km = 0
	B1 = Km
	B2 = fn
	B3 = Km
	B4 = Km
	goto a2
a3:
	c = aq
	d = b
	e = BX
	f = am
	g = 2013
	h = y
	i = BY
	j = 0
	k = BZ
	l = B0
	goto a
cl:
	Kl = 0
	BX = Kl
	BY = fo
	BZ = Kl
	B0 = Kl
	goto a3
gr:
	c = aq
	d = b
	e = aOF
	f = am
	g = 2031
	h = y
	i = aOG
	j = 0
	k = aOH
	l = aOI
	goto a
gs:
	Kk = 0
	aOF = aOE
	aOG = Kk
	aOH = Kk
	aOI = Kk
	goto gr
cm:
	aOE = fp
	goto gs
a4:
	aOD = 0
	cU = BS
	cV = aOD
	cW = BT
	cX = BU
	cY = BV
	cZ = BW
	c0 = aOD
	goto x
gt:
	Kj = 0
	cU = ao
	cV = Kj
	cW = Kj
	cX = aOC
	cY = al
	cZ = z
	c0 = Kj
	goto x
gu:
	BS = ao
	BT = hH
	BU = pE
	BV = al
	BW = z
	goto a4
gv:
	aOB = 0
	c = ao
	d = b
	e = aOz
	f = ag
	g = 2108
	h = al
	i = z
	j = aOB
	k = aOB
	l = aOA
	goto a
u:
	aOy = 0
	aOz = aOy
	aOA = aOy
	goto gv
r:
	cU = ao
	cV = 0
	cW = ag
	cX = cc
	cY = al
	cZ = z
	c0 = cd
	goto x
J:
	Ki = 0
	D = ao
	E = Ki
	A = f1
	F = Ki
	G = ag
	H = 2108
	I = al
	J = z
	K = Ki
	L = f2
	goto c
a5:
	BR = 0
	D = ao
	E = BR
	A = BQ
	F = BR
	G = ag
	H = 2108
	I = al
	J = z
	K = BR
	L = BR
	goto c
gw:
	aOx = 0
	Cl = ao
	Cm = aOx
	Cn = aOu
	Co = al
	Cp = z
	Cq = aOv
	Cr = aOw
	Cs = aOx
	goto aU
U:
	aOu = lR
	aOv = 0
	aOw = lS
	goto gw
gx:
	Kh = 0
	D = ao
	E = Kh
	A = hL
	F = Kh
	G = Kh
	H = aOs
	I = al
	J = z
	K = aOt
	L = pU
	goto c
a6:
	BP = 0
	c2 = ao
	c3 = b
	c4 = BP
	c5 = dI
	c6 = 2140
	c7 = al
	c8 = z
	c9 = BP
	da = BP
	db = BP
	goto E
a7:
	BO = 0
	c2 = ao
	c3 = b
	c4 = BO
	c5 = dJ
	c6 = 2157
	c7 = al
	c8 = z
	c9 = BO
	da = BO
	db = BO
	goto E
a8:
	BN = 0
	c2 = ao
	c3 = b
	c4 = BN
	c5 = dK
	c6 = 2182
	c7 = al
	c8 = z
	c9 = BN
	da = BN
	db = BN
	goto E
an:
	aOr = 0
	aV = yy
	aW = aOr
	aX = yz
	aY = aOr
	aZ = yA
	a0 = yB
	a1 = yC
	a2 = yD
	goto i
cn:
	yy = ao
	yz = fr
	yA = 2213
	yB = al
	yC = z
	yD = 0
	goto an
ao:
	r2 = 0
	p = r2
	n = b
	w = Z
	q = r2
	x = auR
	r = r2
	s = r2
	t = r2
	u = r2
	v = cQ
	goto b
gy:
	BM = 0
	c = kk
	d = b
	e = aOo
	f = aOp
	g = 2242
	h = aOq
	i = BM
	j = BM
	k = BM
	l = BM
	goto a
gz:
	Kg = 0
	p = aOl
	n = b
	w = Z
	q = aOm
	x = avh
	r = aOn
	s = Kg
	t = Kg
	u = Kg
	v = kl
	goto b
a9:
	r1 = 0
	c = dN
	d = b
	e = r1
	f = r1
	g = 2249
	h = r1
	i = a9
	j = r1
	k = r1
	l = r1
	goto a
gA:
	r0 = 0
	c = hR
	d = b
	e = r0
	f = r0
	g = 2262
	h = r0
	i = a9
	j = r0
	k = r0
	l = r0
	goto a
ba:
	yx = 0
	p = yx
	n = b
	w = Z
	q = yx
	x = avW
	r = ba
	s = yx
	t = yx
	u = yx
	v = dO
	goto b
gB:
	aOk = 0
	dc = aOk
	dd = Z
	de = aOk
	df = aOi
	dg = ba
	dh = aOj
	goto y
gC:
	yw = 0
	p = yw
	n = b
	w = Z
	q = yw
	x = av9
	r = ba
	s = yw
	t = yw
	u = yw
	v = hT
	goto b
ac:
	aOh = 0
	gf = aOh
	gg = Z
	gh = aOh
	gi = awo
	gj = b8
	goto L
V:
	rZ = 0
	c = b9
	d = b
	e = rZ
	f = rZ
	g = 2285
	h = rZ
	i = b8
	j = rZ
	k = rZ
	l = rZ
	goto a
gD:
	c = kq
	d = b
	e = aOb
	f = aOc
	g = 2316
	h = aOd
	i = aOe
	j = 0
	k = aOf
	l = aOg
	goto a
co:
	c = bQ
	d = b
	e = Ka
	f = Kb
	g = 2325
	h = Kc
	i = Kd
	j = 0
	k = Ke
	l = Kf
	goto a
gE:
	aOa = 0
	Ka = aN6
	Kb = aN7
	Kc = aN8
	Kd = aOa
	Ke = aN9
	Kf = aOa
	goto co
bb:
	yv = 0
	Ka = yv
	Kb = yv
	Kc = yv
	Kd = dQ
	Ke = yv
	Kf = yv
	goto co
gF:
	c = bQ
	d = b
	e = aN0
	f = aN1
	g = 2338
	h = aN2
	i = aN3
	j = 0
	k = aN4
	l = aN5
	goto a
gG:
	yu = 0
	aN0 = yu
	aN1 = yu
	aN2 = yu
	aN3 = hY
	aN4 = yu
	aN5 = yu
	goto gF
cp:
	c = bR
	d = b
	e = J4
	f = J5
	g = 2344
	h = J6
	i = J7
	j = 0
	k = J8
	l = J9
	goto a
gH:
	J3 = 0
	J4 = aNX
	J5 = aNY
	J6 = aNZ
	J7 = J3
	J8 = J3
	J9 = J3
	goto cp
bc:
	aNW = 0
	aNX = aNW
	aNY = aNW
	aNZ = dR
	goto gH
gI:
	c = bR
	d = b
	e = aNQ
	f = aNR
	g = 2357
	h = aNS
	i = aNT
	j = 0
	k = aNU
	l = aNV
	goto a
gJ:
	yt = 0
	aNQ = yt
	aNR = yt
	aNS = h0
	aNT = yt
	aNU = yt
	aNV = yt
	goto gI
cq:
	c = bS
	d = b
	e = JX
	f = JY
	g = 2363
	h = JZ
	i = J0
	j = 0
	k = J1
	l = J2
	goto a
gK:
	aNP = 0
	JX = aNL
	JY = aNM
	JZ = aNN
	J0 = aNP
	J1 = aNO
	J2 = aNP
	goto cq
bd:
	ys = 0
	JX = ys
	JY = ys
	JZ = ys
	J0 = dS
	J1 = ys
	J2 = ys
	goto cq
gL:
	c = bS
	d = b
	e = aNF
	f = aNG
	g = 2376
	h = aNH
	i = aNI
	j = 0
	k = aNJ
	l = aNK
	goto a
gM:
	yr = 0
	aNF = yr
	aNG = yr
	aNH = yr
	aNI = h2
	aNJ = yr
	aNK = yr
	goto gL
cr:
	c = bT
	d = b
	e = JR
	f = JS
	g = 2382
	h = JT
	i = JU
	j = 0
	k = JV
	l = JW
	goto a
gN:
	JQ = 0
	JR = aNC
	JS = aND
	JT = aNE
	JU = JQ
	JV = JQ
	JW = JQ
	goto cr
be:
	aNB = 0
	aNC = aNB
	aND = aNB
	aNE = dT
	goto gN
gO:
	c = bT
	d = b
	e = aNv
	f = aNw
	g = 2395
	h = aNx
	i = aNy
	j = 0
	k = aNz
	l = aNA
	goto a
gP:
	yq = 0
	aNv = yq
	aNw = yq
	aNx = h4
	aNy = yq
	aNz = yq
	aNA = yq
	goto gO
bf:
	c = ca
	d = b
	e = BH
	f = BI
	g = 2402
	h = bw
	i = BJ
	j = 0
	k = BK
	l = BL
	goto a
cs:
	BG = 0
	c = ca
	d = b
	e = BG
	f = aC
	g = 2405
	h = bw
	i = fA
	j = BG
	k = BG
	l = BG
	goto a
ct:
	BF = 0
	D = ca
	E = JN
	A = JO
	F = BF
	G = aC
	H = JP
	I = bw
	J = BF
	K = BF
	L = BF
	goto c
cu:
	BE = 0
	c = ca
	d = b
	e = BE
	f = aC
	g = 2417
	h = bw
	i = fB
	j = BE
	k = BE
	l = BE
	goto a
gQ:
	BD = 0
	c = ca
	d = b
	e = BD
	f = aC
	g = 2429
	h = bw
	i = h7
	j = BD
	k = BD
	l = BD
	goto a
gR:
	c = bZ
	d = b
	e = aNq
	f = bd
	g = 2439
	h = aNr
	i = aNs
	j = 0
	k = aNt
	l = aNu
	goto a
gS:
	JM = 0
	aNq = aNo
	aNr = aNp
	aNs = JM
	aNt = JM
	aNu = JM
	goto gR
bg:
	BC = 0
	Q = b
	R = BA
	S = BC
	N = bd
	T = BB
	U = bx
	V = aD
	W = BC
	X = BC
	Y = BC
	goto d
cv:
	Bz = 0
	c = fC
	d = b
	e = Bz
	f = bd
	g = 2442
	h = bx
	i = aD
	j = Bz
	k = Bz
	l = Bz
	goto a
cw:
	JL = 0
	D = JH
	E = JI
	A = JJ
	F = JL
	G = bd
	H = JK
	I = bx
	J = aD
	K = JL
	L = JL
	goto c
cx:
	By = 0
	c = fD
	d = b
	e = By
	f = bd
	g = 2457
	h = bx
	i = aD
	j = By
	k = By
	l = By
	goto a
gT:
	Bx = 0
	c = ib
	d = b
	e = Bx
	f = bd
	g = 2469
	h = bx
	i = aD
	j = Bx
	k = Bx
	l = Bx
	goto a
cy:
	Q = b
	R = JA
	S = 0
	N = b0
	T = JB
	U = JC
	V = JD
	W = JE
	X = JF
	Y = JG
	goto d
gU:
	Jz = 0
	c = aI
	d = b
	e = Jz
	f = aNm
	g = 2482
	h = bU
	i = bb
	j = Jz
	k = aNn
	l = Jz
	goto a
cz:
	Bw = 0
	c = aI
	d = b
	e = Bw
	f = fE
	g = 2485
	h = bU
	i = bb
	j = Bw
	k = Bw
	l = Bw
	goto a
cA:
	aNl = 0
	aV = aI
	aW = Jw
	aX = Jx
	aY = aNl
	aZ = Jy
	a0 = bU
	a1 = bb
	a2 = aNl
	goto i
cB:
	Bv = 0
	c = aI
	d = b
	e = Bv
	f = fF
	g = 2508
	h = bU
	i = bb
	j = Bv
	k = Bv
	l = Bv
	goto a
gV:
	Bu = 0
	c = aI
	d = b
	e = Bu
	f = ig
	g = 2520
	h = bU
	i = bb
	j = Bu
	k = Bu
	l = Bu
	goto a
gW:
	aNk = 0
	gf = aNk
	gg = o
	gh = aNk
	gi = aNi
	gj = aNj
	goto L
gX:
	yp = 0
	p = yp
	n = b
	w = o
	q = yp
	x = HE
	r = ab
	s = yp
	t = yp
	u = yp
	v = ii
	goto b
bh:
	aNh = 0
	dc = aNh
	dd = o
	de = aNh
	df = Bs
	dg = ab
	dh = Bt
	goto y
cC:
	Bs = Jv
	Bt = 0
	goto bh
bi:
	yo = 0
	p = yo
	n = b
	w = o
	q = yo
	x = aB1
	r = ab
	s = yo
	t = yo
	u = yo
	v = dU
	goto b
bj:
	rY = 0
	c = dV
	d = b
	e = rY
	f = rY
	g = 2594
	h = rY
	i = ab
	j = rY
	k = rY
	l = rY
	goto a
bk:
	yn = 0
	p = yn
	n = b
	w = o
	q = yn
	x = aCi
	r = ab
	s = yn
	t = yn
	u = yn
	v = dW
	goto b
cD:
	rX = 0
	c = fJ
	d = b
	e = rX
	f = rX
	g = 2614
	h = rX
	i = ab
	j = rX
	k = rX
	l = rX
	goto a
gY:
	ym = 0
	p = ym
	n = b
	w = o
	q = ym
	x = aCy
	r = ab
	s = ym
	t = ym
	u = ym
	v = ij
	goto b
gZ:
	aNg = 0
	cU = dX
	cV = aNf
	cW = HK
	cX = HL
	cY = aNg
	cZ = ab
	c0 = aNg
	goto x
g0:
	rW = 0
	c = il
	d = b
	e = rW
	f = rW
	g = 2630
	h = rW
	i = aa
	j = rW
	k = rW
	l = rW
	goto a
bl:
	rV = 0
	c = dY
	d = b
	e = rV
	f = rV
	g = 2686
	h = rV
	i = aa
	j = rV
	k = rV
	l = rV
	goto a
ap:
	aNe = 0
	dc = aNe
	dd = o
	de = aNe
	df = yk
	dg = aa
	dh = yl
	goto y
g1:
	yk = aNd
	yl = 0
	goto ap
bm:
	yj = 0
	p = yj
	n = b
	w = o
	q = yj
	x = aDh
	r = aa
	s = yj
	t = yj
	u = yj
	v = dZ
	goto b
bn:
	rU = 0
	c = d0
	d = b
	e = rU
	f = rU
	g = 2702
	h = rU
	i = aa
	j = rU
	k = rU
	l = rU
	goto a
cE:
	yi = 0
	p = yi
	n = b
	w = o
	q = yi
	x = aDx
	r = aa
	s = yi
	t = yi
	u = yi
	v = fP
	goto b
g2:
	rT = 0
	c = im
	d = b
	e = rT
	f = rT
	g = 2724
	h = rT
	i = aa
	j = rT
	k = rT
	l = rT
	goto a
g3:
	bV = 0
	bW = fS
	bX = 2851
	goto n
g4:
	Br = 0
	c = aj
	d = b
	e = aNa
	f = aNb
	g = 2895
	h = aNc
	i = Br
	j = Br
	k = Br
	l = Br
	goto a
cF:
	Ju = 0
	aNa = Ju
	aNb = Ju
	aNc = Ju
	goto g4
g5:
	Bq = 0
	c = aj
	d = b
	e = aM7
	f = aM8
	g = 2929
	h = aM9
	i = Bq
	j = Bq
	k = Bq
	l = Bq
	goto a
bo:
	Jt = 0
	aM7 = Jt
	aM8 = Jt
	aM9 = Jt
	goto g5
g6:
	Bp = 0
	c = aQ
	d = b
	e = aM4
	f = aM5
	g = 2942
	h = aM6
	i = Bp
	j = Bp
	k = Bp
	l = Bp
	goto a
g7:
	aM3 = 0
	aM4 = aM3
	aM5 = aM3
	aM6 = ir
	goto g6
bp:
	rS = 0
	c = aQ
	d = b
	e = rS
	f = rS
	g = 3016
	h = d2
	i = rS
	j = rS
	k = rS
	l = rS
	goto a
cG:
	aM2 = 0
	bz = Jp
	bA = Jq
	bB = Jr
	bC = Js
	bD = aM2
	bE = aM2
	goto m
g8:
	aM1 = 0
	Jp = aMZ
	Jq = aM1
	Jr = aM1
	Js = aM0
	goto cG
uA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bPw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bPw
	q6 = Fn9612(m, xW, b+68, -2147483647)
	a = m.M
	aGY = *(*int32)(unsafe.Add(a, uint32(xW)))
	if 1073741823 < aGY {
		goto g9
	}
	aGZ = aGY + -1
	*(*int32)(unsafe.Add(a, uint32(xW))) = aGZ
	if aGZ != 0 {
		goto g9
	}
	m.Env.X_Py_Dealloc(m, xW)
	a = m.M
g9:
	if q6 == 0 {
		aMX = aQ
		aMY = xV
		goto ha
	}
	aG0 = m.G1
	bPx = *(*int32)(unsafe.Add(a, uint32(aG0)+uint32(_consts[1])))
	bPy = *(*int32)(unsafe.Add(a, uint32(aG0)+uint32(_consts[27])))
	bPz = m.Env.PyDict_SetItem(m, bPx, bPy, q6)
	a = m.M
	if 0 <= bPz {
		goto uB
	}
	aG1 = 0
	aM4 = aG1
	aM5 = aG1
	aM6 = q6
	goto g6
Q:
	aGX = 0
	bz = it
	bA = iu
	bB = iv
	bC = iw
	bD = aGX
	bE = aGX
	goto m
uC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q0
	bNo = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bNo
	q1 = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if q1 != 0 {
		goto uD
	}
	k4 = 0
	c = q0
	d = b
	e = k4
	f = k4
	g = 2870
	h = k4
	i = k4
	j = k4
	k = k4
	l = k4
	goto a
hb:
	fT = 0
	if H7 == fT {
		c2 = H6
		c3 = b
		c4 = fT
		c5 = H8
		c6 = H9
		c7 = Ia
		c8 = Ib
		c9 = fT
		da = fT
		db = fT
		goto E
	}
	D = H6
	E = fT
	A = H7
	F = fT
	G = H8
	H = H9
	I = Ia
	J = Ib
	K = fT
	L = fT
	goto c
aq:
	H6 = 0
	H7 = xK
	H8 = xL
	H9 = xM
	Ia = xN
	Ib = xO
	goto hb
hc:
	Qk = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < Qk {
		goto hd
	}
	Ql = Qk + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = Ql
	if Ql != 0 {
		goto hd
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
hd:
	if Qj == 0 {
		goto bq
	}
	Ei = m.G1
	aYt = *(*int32)(unsafe.Add(a, uint32(Ei)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aYt
	aYu = *(*int32)(unsafe.Add(a, uint32(Ei)+uint32(_consts[29])))
	Qm = 1
	aYv = *(*int32)(unsafe.Add(a, uint32(Ei)+uint32(_consts[30])))
	iW = Fn9609(m, aYu, b+64, Qm, aYv, Qm)
	a = m.M
	if iW != 0 {
		goto uE
	}
	at = 0
	au = 1
	av = Qf
	aw = 49
	goto e
he:
	be = mJ
	bf = mI
	bg = 43
	bh = 0
	goto k
hf:
	be = mG
	bf = mF
	bg = 41
	bh = 0
	goto k
hg:
	be = mE
	bf = mD
	bg = 33
	bh = 0
	goto k
hh:
	be = mB
	bf = mA
	bg = 32
	bh = 0
	goto k
hi:
	be = mz
	bf = my
	bg = 31
	bh = 0
	goto k
hj:
	be = mv
	bf = mu
	bg = 17
	bh = 0
	goto k
hk:
	be = mn
	bf = mm
	bg = 11
	bh = 0
	goto k
eA:
	be = ml
	bf = mk
	bg = 10
	bh = 0
	goto k
uz:
	NP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = NP
	NQ = m.G1
	aVH = *(*int32)(unsafe.Add(a, uint32(NQ)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aVH
	aVI = *(*int32)(unsafe.Add(a, uint32(NQ)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aVI
	NR = NP
uF:
	aVJ = *(*int32)(unsafe.Add(a, uint32(b+64+NR<<2)))
	mn = Fn9610(m, mm, aVJ)
	a = m.M
	if mn == 0 {
		goto hk
	}
	aVK = m.G1
	aVL = *(*int32)(unsafe.Add(a, uint32(aVK)+uint32(_consts[1])))
	aVM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aVN = *(*int32)(unsafe.Add(a, uint32(b+64+aVM<<2)))
	aVO = m.Env.PyDict_SetItem(m, aVL, aVN, mn)
	a = m.M
	if aVO < 0 {
		goto hk
	}
	NS = *(*int32)(unsafe.Add(a, uint32(mn)))
	if 1073741823 < NS {
		goto hl
	}
	NT = NS + -1
	*(*int32)(unsafe.Add(a, uint32(mn))) = NT
	if NT != 0 {
		goto hl
	}
	m.Env.X_Py_Dealloc(m, mn)
	a = m.M
hl:
	NU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	NV = 1
	NW = NU + NV
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = NW
	if NU < NV {
		NR = NW
		goto uF
	}
	NX = *(*int32)(unsafe.Add(a, uint32(mm)))
	if 1073741823 < NX {
		goto hm
	}
	NY = NX + -1
	*(*int32)(unsafe.Add(a, uint32(mm))) = NY
	if NY != 0 {
		goto hm
	}
	m.Env.X_Py_Dealloc(m, mm)
	a = m.M
hm:
	NZ = m.G1
	aVP = *(*int32)(unsafe.Add(a, uint32(NZ)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aVP
	DX = 0
	N0 = 1
	aVQ = *(*int32)(unsafe.Add(a, uint32(NZ)+uint32(_consts[32])))
	mo = Fn9609(m, aVQ, b+64, N0, DX, DX)
	a = m.M
	if mo == 0 {
		aE = DX
		aF = N0
		aG = 12
		goto f
	}
	N1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N1
	aVR = m.G1
	N2 = *(*int32)(unsafe.Add(a, uint32(aVR)+uint32(_consts[31])))
	mp = Fn9610(m, mo, N2)
	a = m.M
	if mp == 0 {
		aTc = 0
		aTd = N1
		goto eD
	}
	N3 = 0
	aVS = m.G1
	aVT = *(*int32)(unsafe.Add(a, uint32(aVS)+uint32(_consts[1])))
	aVU = m.Env.PyDict_SetItem(m, aVT, N2, mp)
	a = m.M
	if !(N3 <= aVU) {
		aTc = mp
		aTd = N3
		goto eD
	}
	N4 = *(*int32)(unsafe.Add(a, uint32(mp)))
	if 1073741823 < N4 {
		goto hn
	}
	N5 = N4 + -1
	*(*int32)(unsafe.Add(a, uint32(mp))) = N5
	if N5 != 0 {
		goto hn
	}
	m.Env.X_Py_Dealloc(m, mp)
	a = m.M
hn:
	N6 = *(*int32)(unsafe.Add(a, uint32(mo)))
	if 1073741823 < N6 {
		goto ho
	}
	N7 = N6 + -1
	*(*int32)(unsafe.Add(a, uint32(mo))) = N7
	if N7 != 0 {
		goto ho
	}
	m.Env.X_Py_Dealloc(m, mo)
	a = m.M
ho:
	N8 = m.G1
	aVV = *(*int32)(unsafe.Add(a, uint32(N8)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aVV
	DY = 0
	N9 = 1
	aVW = *(*int32)(unsafe.Add(a, uint32(N8)+uint32(_consts[34])))
	iN = Fn9609(m, aVW, b+64, N9, DY, DY)
	a = m.M
	if iN == 0 {
		aE = DY
		aF = N9
		aG = 13
		goto f
	}
	Oa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Oa
	aVX = m.G1
	Ob = *(*int32)(unsafe.Add(a, uint32(aVX)+uint32(_consts[33])))
	mq = Fn9610(m, iN, Ob)
	a = m.M
	if mq == 0 {
		aR = 0
		aS = Oa
		aT = iN
		aU = 13
		goto h
	}
	Oc = 0
	aVY = m.G1
	aVZ = *(*int32)(unsafe.Add(a, uint32(aVY)+uint32(_consts[1])))
	aV0 = m.Env.PyDict_SetItem(m, aVZ, Ob, mq)
	a = m.M
	if !(Oc <= aV0) {
		aR = mq
		aS = Oc
		aT = iN
		aU = 13
		goto h
	}
	Od = *(*int32)(unsafe.Add(a, uint32(mq)))
	if 1073741823 < Od {
		goto hp
	}
	Oe = Od + -1
	*(*int32)(unsafe.Add(a, uint32(mq))) = Oe
	if Oe != 0 {
		goto hp
	}
	m.Env.X_Py_Dealloc(m, mq)
	a = m.M
hp:
	Of = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < Of {
		goto hq
	}
	Og = Of + -1
	*(*int32)(unsafe.Add(a, uint32(iN))) = Og
	if Og != 0 {
		goto hq
	}
	m.Env.X_Py_Dealloc(m, iN)
	a = m.M
hq:
	Oh = m.G1
	aV1 = *(*int32)(unsafe.Add(a, uint32(Oh)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV1
	DZ = 0
	Oi = 1
	aV2 = *(*int32)(unsafe.Add(a, uint32(Oh)+uint32(_consts[36])))
	iO = Fn9609(m, aV2, b+64, Oi, DZ, DZ)
	a = m.M
	if iO == 0 {
		aE = DZ
		aF = Oi
		aG = 14
		goto f
	}
	Oj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Oj
	aV3 = m.G1
	Ok = *(*int32)(unsafe.Add(a, uint32(aV3)+uint32(_consts[35])))
	mr = Fn9610(m, iO, Ok)
	a = m.M
	if mr == 0 {
		aR = 0
		aS = Oj
		aT = iO
		aU = 14
		goto h
	}
	Ol = 0
	aV4 = m.G1
	aV5 = *(*int32)(unsafe.Add(a, uint32(aV4)+uint32(_consts[1])))
	aV6 = m.Env.PyDict_SetItem(m, aV5, Ok, mr)
	a = m.M
	if !(Ol <= aV6) {
		aR = mr
		aS = Ol
		aT = iO
		aU = 14
		goto h
	}
	Om = *(*int32)(unsafe.Add(a, uint32(mr)))
	if 1073741823 < Om {
		goto hr
	}
	On = Om + -1
	*(*int32)(unsafe.Add(a, uint32(mr))) = On
	if On != 0 {
		goto hr
	}
	m.Env.X_Py_Dealloc(m, mr)
	a = m.M
hr:
	Oo = *(*int32)(unsafe.Add(a, uint32(iO)))
	if 1073741823 < Oo {
		goto hs
	}
	Op = Oo + -1
	*(*int32)(unsafe.Add(a, uint32(iO))) = Op
	if Op != 0 {
		goto hs
	}
	m.Env.X_Py_Dealloc(m, iO)
	a = m.M
hs:
	Oq = m.G1
	aV7 = *(*int32)(unsafe.Add(a, uint32(Oq)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV7
	D0 = 0
	Or = 1
	aV8 = *(*int32)(unsafe.Add(a, uint32(Oq)+uint32(_consts[18])))
	iP = Fn9609(m, aV8, b+64, Or, D0, D0)
	a = m.M
	if iP == 0 {
		aE = D0
		aF = Or
		aG = 15
		goto f
	}
	Os = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Os
	aV9 = m.G1
	Ot = *(*int32)(unsafe.Add(a, uint32(aV9)+uint32(_consts[37])))
	ms = Fn9610(m, iP, Ot)
	a = m.M
	if ms == 0 {
		aR = 0
		aS = Os
		aT = iP
		aU = 15
		goto h
	}
	Ou = 0
	aWa = m.G1
	aWb = *(*int32)(unsafe.Add(a, uint32(aWa)+uint32(_consts[1])))
	aWc = m.Env.PyDict_SetItem(m, aWb, Ot, ms)
	a = m.M
	if !(Ou <= aWc) {
		aR = ms
		aS = Ou
		aT = iP
		aU = 15
		goto h
	}
	Ov = *(*int32)(unsafe.Add(a, uint32(ms)))
	if 1073741823 < Ov {
		goto ht
	}
	Ow = Ov + -1
	*(*int32)(unsafe.Add(a, uint32(ms))) = Ow
	if Ow != 0 {
		goto ht
	}
	m.Env.X_Py_Dealloc(m, ms)
	a = m.M
ht:
	Ox = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < Ox {
		goto hu
	}
	Oy = Ox + -1
	*(*int32)(unsafe.Add(a, uint32(iP))) = Oy
	if Oy != 0 {
		goto hu
	}
	m.Env.X_Py_Dealloc(m, iP)
	a = m.M
hu:
	Oz = m.G1
	aWd = *(*int32)(unsafe.Add(a, uint32(Oz)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aWd
	D1 = 0
	D2 = 1
	aWe = *(*int32)(unsafe.Add(a, uint32(Oz)+uint32(_consts[39])))
	iQ = Fn9609(m, aWe, b+64, D2, D1, D1)
	a = m.M
	if iQ == 0 {
		aE = D1
		aF = D2
		aG = 16
		goto f
	}
	OA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = OA
	aWf = m.G1
	OB = *(*int32)(unsafe.Add(a, uint32(aWf)+uint32(_consts[38])))
	mt = Fn9610(m, iQ, OB)
	a = m.M
	if mt == 0 {
		aR = 0
		aS = OA
		aT = iQ
		aU = 16
		goto h
	}
	OC = 0
	aWg = m.G1
	aWh = *(*int32)(unsafe.Add(a, uint32(aWg)+uint32(_consts[1])))
	aWi = m.Env.PyDict_SetItem(m, aWh, OB, mt)
	a = m.M
	if !(OC <= aWi) {
		aR = mt
		aS = OC
		aT = iQ
		aU = 16
		goto h
	}
	OD = *(*int32)(unsafe.Add(a, uint32(mt)))
	if 1073741823 < OD {
		goto hv
	}
	OE = OD + -1
	*(*int32)(unsafe.Add(a, uint32(mt))) = OE
	if OE != 0 {
		goto hv
	}
	m.Env.X_Py_Dealloc(m, mt)
	a = m.M
hv:
	OF = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < OF {
		goto hw
	}
	OG = OF + -1
	*(*int32)(unsafe.Add(a, uint32(iQ))) = OG
	if OG != 0 {
		goto hw
	}
	m.Env.X_Py_Dealloc(m, iQ)
	a = m.M
hw:
	ep = m.G1
	aWj = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aWj
	bVe = *(*int64)(unsafe.Add(a, uint32(ep)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bVe
	aWk = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aWk
	aWl = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aWl
	aWm = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aWm
	aWn = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aWn
	aWo = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aWo
	aWp = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aWp
	D3 = 0
	aWq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[48])))
	mu = Fn9609(m, aWq, b+64, 9, D3, D3)
	a = m.M
	if mu == 0 {
		aE = D3
		aF = D2
		aG = 17
		goto f
	}
	OH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = OH
	gl = m.G1
	aWr = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aWr
	bVf = *(*int64)(unsafe.Add(a, uint32(gl)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bVf
	aWs = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aWs
	aWt = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aWt
	aWu = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aWu
	aWv = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aWv
	aWw = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aWw
	aWx = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aWx
	OI = OH
uG:
	aWy = *(*int32)(unsafe.Add(a, uint32(b+64+OI<<2)))
	mv = Fn9610(m, mu, aWy)
	a = m.M
	if mv == 0 {
		goto hj
	}
	aWz = m.G1
	aWA = *(*int32)(unsafe.Add(a, uint32(aWz)+uint32(_consts[1])))
	aWB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aWC = *(*int32)(unsafe.Add(a, uint32(b+64+aWB<<2)))
	aWD = m.Env.PyDict_SetItem(m, aWA, aWC, mv)
	a = m.M
	if aWD < 0 {
		goto hj
	}
	OJ = *(*int32)(unsafe.Add(a, uint32(mv)))
	if 1073741823 < OJ {
		goto hx
	}
	OK = OJ + -1
	*(*int32)(unsafe.Add(a, uint32(mv))) = OK
	if OK != 0 {
		goto hx
	}
	m.Env.X_Py_Dealloc(m, mv)
	a = m.M
hx:
	OL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	OM = OL + 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = OM
	if OL < 8 {
		OI = OM
		goto uG
	}
	ON = *(*int32)(unsafe.Add(a, uint32(mu)))
	if 1073741823 < ON {
		goto hy
	}
	OO = ON + -1
	*(*int32)(unsafe.Add(a, uint32(mu))) = OO
	if OO != 0 {
		goto hy
	}
	m.Env.X_Py_Dealloc(m, mu)
	a = m.M
hy:
	OP = m.G1
	aWE = *(*int32)(unsafe.Add(a, uint32(OP)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aWE
	D4 = 0
	zo = 1
	aWF = *(*int32)(unsafe.Add(a, uint32(OP)+uint32(_consts[50])))
	iR = Fn9609(m, aWF, b+64, zo, D4, D4)
	a = m.M
	if iR == 0 {
		aE = D4
		aF = zo
		aG = 28
		goto f
	}
	OQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = OQ
	aWG = m.G1
	OR = *(*int32)(unsafe.Add(a, uint32(aWG)+uint32(_consts[49])))
	mw = Fn9610(m, iR, OR)
	a = m.M
	if mw == 0 {
		aR = 0
		aS = OQ
		aT = iR
		aU = 28
		goto h
	}
	OS = 0
	aWH = m.G1
	aWI = *(*int32)(unsafe.Add(a, uint32(aWH)+uint32(_consts[1])))
	aWJ = m.Env.PyDict_SetItem(m, aWI, OR, mw)
	a = m.M
	if !(OS <= aWJ) {
		aR = mw
		aS = OS
		aT = iR
		aU = 28
		goto h
	}
	OT = *(*int32)(unsafe.Add(a, uint32(mw)))
	if 1073741823 < OT {
		goto hz
	}
	OU = OT + -1
	*(*int32)(unsafe.Add(a, uint32(mw))) = OU
	if OU != 0 {
		goto hz
	}
	m.Env.X_Py_Dealloc(m, mw)
	a = m.M
hz:
	OV = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < OV {
		goto hA
	}
	OW = OV + -1
	*(*int32)(unsafe.Add(a, uint32(iR))) = OW
	if OW != 0 {
		goto hA
	}
	m.Env.X_Py_Dealloc(m, iR)
	a = m.M
hA:
	sX = 0
	aWK = m.G1
	aWL = *(*int32)(unsafe.Add(a, uint32(aWK)+uint32(_consts[51])))
	mx = Fn9609(m, aWL, sX, sX, sX, sX)
	a = m.M
	if mx == 0 {
		aE = sX
		aF = zo
		aG = 30
		goto f
	}
	OX = 0
	OY = m.G1
	aWM = *(*int32)(unsafe.Add(a, uint32(OY)+uint32(_consts[1])))
	aWN = *(*int32)(unsafe.Add(a, uint32(OY)+uint32(_consts[51])))
	aWO = m.Env.PyDict_SetItem(m, aWM, aWN, mx)
	a = m.M
	if !(OX <= aWO) {
		cE = OX
		cF = mx
		cG = 30
		goto v
	}
	OZ = *(*int32)(unsafe.Add(a, uint32(mx)))
	if 1073741823 < OZ {
		goto hB
	}
	O0 = OZ + -1
	*(*int32)(unsafe.Add(a, uint32(mx))) = O0
	if O0 != 0 {
		goto hB
	}
	m.Env.X_Py_Dealloc(m, mx)
	a = m.M
hB:
	zp = m.G1
	aWP = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aWP
	aWQ = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aWQ
	aWR = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aWR
	D5 = 0
	aWS = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[51])))
	my = Fn9609(m, aWS, b+64, 3, D5, D5)
	a = m.M
	if my == 0 {
		aE = D5
		aF = zo
		aG = 31
		goto f
	}
	O1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O1
	D6 = m.G1
	aWT = *(*int32)(unsafe.Add(a, uint32(D6)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aWT
	aWU = *(*int32)(unsafe.Add(a, uint32(D6)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aWU
	aWV = *(*int32)(unsafe.Add(a, uint32(D6)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aWV
	O2 = O1
uH:
	aWW = *(*int32)(unsafe.Add(a, uint32(b+64+O2<<2)))
	mz = Fn9610(m, my, aWW)
	a = m.M
	if mz == 0 {
		goto hi
	}
	aWX = m.G1
	aWY = *(*int32)(unsafe.Add(a, uint32(aWX)+uint32(_consts[1])))
	aWZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aW0 = *(*int32)(unsafe.Add(a, uint32(b+64+aWZ<<2)))
	aW1 = m.Env.PyDict_SetItem(m, aWY, aW0, mz)
	a = m.M
	if aW1 < 0 {
		goto hi
	}
	O3 = *(*int32)(unsafe.Add(a, uint32(mz)))
	if 1073741823 < O3 {
		goto hC
	}
	O4 = O3 + -1
	*(*int32)(unsafe.Add(a, uint32(mz))) = O4
	if O4 != 0 {
		goto hC
	}
	m.Env.X_Py_Dealloc(m, mz)
	a = m.M
hC:
	O5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	O6 = O5 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O6
	if O5 < 2 {
		O2 = O6
		goto uH
	}
	O7 = *(*int32)(unsafe.Add(a, uint32(my)))
	if 1073741823 < O7 {
		goto hD
	}
	O8 = O7 + -1
	*(*int32)(unsafe.Add(a, uint32(my))) = O8
	if O8 != 0 {
		goto hD
	}
	m.Env.X_Py_Dealloc(m, my)
	a = m.M
hD:
	sY = m.G1
	aW2 = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW2
	aW3 = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW3
	aW4 = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW4
	aW5 = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aW5
	D7 = 0
	aW6 = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[59])))
	mA = Fn9609(m, aW6, b+64, 4, D7, D7)
	a = m.M
	if mA == 0 {
		aE = D7
		aF = 1
		aG = 32
		goto f
	}
	O9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O9
	zq = m.G1
	aW7 = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW7
	aW8 = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW8
	aW9 = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW9
	aXa = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aXa
	Pa = O9
uI:
	aXb = *(*int32)(unsafe.Add(a, uint32(b+64+Pa<<2)))
	mB = Fn9610(m, mA, aXb)
	a = m.M
	if mB == 0 {
		goto hh
	}
	aXc = m.G1
	aXd = *(*int32)(unsafe.Add(a, uint32(aXc)+uint32(_consts[1])))
	aXe = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aXf = *(*int32)(unsafe.Add(a, uint32(b+64+aXe<<2)))
	aXg = m.Env.PyDict_SetItem(m, aXd, aXf, mB)
	a = m.M
	if aXg < 0 {
		goto hh
	}
	Pb = *(*int32)(unsafe.Add(a, uint32(mB)))
	if 1073741823 < Pb {
		goto hE
	}
	Pc = Pb + -1
	*(*int32)(unsafe.Add(a, uint32(mB))) = Pc
	if Pc != 0 {
		goto hE
	}
	m.Env.X_Py_Dealloc(m, mB)
	a = m.M
hE:
	Pd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Pe = Pd + 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Pe
	if Pd < 3 {
		Pa = Pe
		goto uI
	}
	Pf = *(*int32)(unsafe.Add(a, uint32(mA)))
	if 1073741823 < Pf {
		goto hF
	}
	Pg = Pf + -1
	*(*int32)(unsafe.Add(a, uint32(mA))) = Pg
	if Pg != 0 {
		goto hF
	}
	m.Env.X_Py_Dealloc(m, mA)
	a = m.M
hF:
	mC = m.G1
	aXh = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aXh
	aXi = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aXi
	aXj = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aXj
	aXk = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aXk
	aXl = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aXl
	D8 = 0
	aXm = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[65])))
	mD = Fn9609(m, aXm, b+64, 5, D8, D8)
	a = m.M
	if mD == 0 {
		aE = D8
		aF = 1
		aG = 33
		goto f
	}
	Ph = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Ph
	sZ = m.G1
	aXn = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aXn
	aXo = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aXo
	aXp = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aXp
	aXq = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aXq
	aXr = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aXr
	Pi = Ph
uJ:
	aXs = *(*int32)(unsafe.Add(a, uint32(b+64+Pi<<2)))
	mE = Fn9610(m, mD, aXs)
	a = m.M
	if mE == 0 {
		goto hg
	}
	aXt = m.G1
	aXu = *(*int32)(unsafe.Add(a, uint32(aXt)+uint32(_consts[1])))
	aXv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aXw = *(*int32)(unsafe.Add(a, uint32(b+64+aXv<<2)))
	aXx = m.Env.PyDict_SetItem(m, aXu, aXw, mE)
	a = m.M
	if aXx < 0 {
		goto hg
	}
	Pj = *(*int32)(unsafe.Add(a, uint32(mE)))
	if 1073741823 < Pj {
		goto hG
	}
	Pk = Pj + -1
	*(*int32)(unsafe.Add(a, uint32(mE))) = Pk
	if Pk != 0 {
		goto hG
	}
	m.Env.X_Py_Dealloc(m, mE)
	a = m.M
hG:
	Pl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Pm = Pl + 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Pm
	if Pl < 4 {
		Pi = Pm
		goto uJ
	}
	Pn = *(*int32)(unsafe.Add(a, uint32(mD)))
	if 1073741823 < Pn {
		goto hH
	}
	Po = Pn + -1
	*(*int32)(unsafe.Add(a, uint32(mD))) = Po
	if Po != 0 {
		goto hH
	}
	m.Env.X_Py_Dealloc(m, mD)
	a = m.M
hH:
	s0 = m.G1
	aXy = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aXy
	aXz = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aXz
	aXA = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aXA
	Pp = 1
	aXB = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[69])))
	aXC = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[70])))
	mF = Fn9609(m, aXB, b+64, 3, aXC, Pp)
	a = m.M
	if mF == 0 {
		aE = 0
		aF = Pp
		aG = 41
		goto f
	}
	Pq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Pq
	D9 = m.G1
	aXD = *(*int32)(unsafe.Add(a, uint32(D9)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aXD
	aXE = *(*int32)(unsafe.Add(a, uint32(D9)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aXE
	aXF = *(*int32)(unsafe.Add(a, uint32(D9)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aXF
	Pr = Pq
uK:
	aXG = *(*int32)(unsafe.Add(a, uint32(b+64+Pr<<2)))
	mG = Fn9610(m, mF, aXG)
	a = m.M
	if mG == 0 {
		goto hf
	}
	aXH = m.G1
	aXI = *(*int32)(unsafe.Add(a, uint32(aXH)+uint32(_consts[1])))
	aXJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aXK = *(*int32)(unsafe.Add(a, uint32(b+64+aXJ<<2)))
	aXL = m.Env.PyDict_SetItem(m, aXI, aXK, mG)
	a = m.M
	if aXL < 0 {
		goto hf
	}
	Ps = *(*int32)(unsafe.Add(a, uint32(mG)))
	if 1073741823 < Ps {
		goto hI
	}
	Pt = Ps + -1
	*(*int32)(unsafe.Add(a, uint32(mG))) = Pt
	if Pt != 0 {
		goto hI
	}
	m.Env.X_Py_Dealloc(m, mG)
	a = m.M
hI:
	Pu = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Pv = Pu + 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Pv
	if Pu < 2 {
		Pr = Pv
		goto uK
	}
	Pw = *(*int32)(unsafe.Add(a, uint32(mF)))
	if 1073741823 < Pw {
		goto hJ
	}
	Px = Pw + -1
	*(*int32)(unsafe.Add(a, uint32(mF))) = Px
	if Px != 0 {
		goto hJ
	}
	m.Env.X_Py_Dealloc(m, mF)
	a = m.M
hJ:
	Ea = m.G1
	aXM = *(*int32)(unsafe.Add(a, uint32(Ea)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aXM
	Eb = 1
	aXN = *(*int32)(unsafe.Add(a, uint32(Ea)+uint32(_consts[72])))
	aXO = *(*int32)(unsafe.Add(a, uint32(Ea)+uint32(_consts[73])))
	iS = Fn9609(m, aXN, b+64, Eb, aXO, Eb)
	a = m.M
	if iS == 0 {
		Py = 0
		at = Py
		au = Eb
		av = Py
		aw = 42
		goto e
	}
	Pz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Pz
	aXP = m.G1
	PA = *(*int32)(unsafe.Add(a, uint32(aXP)+uint32(_consts[71])))
	mH = Fn9610(m, iS, PA)
	a = m.M
	if mH == 0 {
		aR = 0
		aS = Pz
		aT = iS
		aU = 42
		goto h
	}
	PB = 0
	aXQ = m.G1
	aXR = *(*int32)(unsafe.Add(a, uint32(aXQ)+uint32(_consts[1])))
	aXS = m.Env.PyDict_SetItem(m, aXR, PA, mH)
	a = m.M
	if !(PB <= aXS) {
		aR = mH
		aS = PB
		aT = iS
		aU = 42
		goto h
	}
	PC = *(*int32)(unsafe.Add(a, uint32(mH)))
	if 1073741823 < PC {
		goto hK
	}
	PD = PC + -1
	*(*int32)(unsafe.Add(a, uint32(mH))) = PD
	if PD != 0 {
		goto hK
	}
	m.Env.X_Py_Dealloc(m, mH)
	a = m.M
hK:
	PE = *(*int32)(unsafe.Add(a, uint32(iS)))
	if 1073741823 < PE {
		goto hL
	}
	PF = PE + -1
	*(*int32)(unsafe.Add(a, uint32(iS))) = PF
	if PF != 0 {
		goto hL
	}
	m.Env.X_Py_Dealloc(m, iS)
	a = m.M
hL:
	Ec = m.G1
	bVg = *(*int64)(unsafe.Add(a, uint32(Ec)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bVg
	PG = 1
	aXT = *(*int32)(unsafe.Add(a, uint32(Ec)+uint32(_consts[75])))
	aXU = *(*int32)(unsafe.Add(a, uint32(Ec)+uint32(_consts[76])))
	mI = Fn9609(m, aXT, b+64, 2, aXU, PG)
	a = m.M
	if mI == 0 {
		PH = 0
		at = PH
		au = PG
		av = PH
		aw = 43
		goto e
	}
	PI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = PI
	aXV = m.G1
	bVh = *(*int64)(unsafe.Add(a, uint32(aXV)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bVh
	PJ = PI
uL:
	aXW = *(*int32)(unsafe.Add(a, uint32(b+64+PJ<<2)))
	mJ = Fn9610(m, mI, aXW)
	a = m.M
	if mJ == 0 {
		goto he
	}
	aXX = m.G1
	aXY = *(*int32)(unsafe.Add(a, uint32(aXX)+uint32(_consts[1])))
	aXZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aX0 = *(*int32)(unsafe.Add(a, uint32(b+64+aXZ<<2)))
	aX1 = m.Env.PyDict_SetItem(m, aXY, aX0, mJ)
	a = m.M
	if aX1 < 0 {
		goto he
	}
	PK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	if 1073741823 < PK {
		goto hM
	}
	PL = PK + -1
	*(*int32)(unsafe.Add(a, uint32(mJ))) = PL
	if PL != 0 {
		goto hM
	}
	m.Env.X_Py_Dealloc(m, mJ)
	a = m.M
hM:
	PM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	PN = 1
	PO = PM + PN
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = PO
	if PM < PN {
		PJ = PO
		goto uL
	}
	PP = *(*int32)(unsafe.Add(a, uint32(mI)))
	if 1073741823 < PP {
		goto hN
	}
	PQ = PP + -1
	*(*int32)(unsafe.Add(a, uint32(mI))) = PQ
	if PQ != 0 {
		goto hN
	}
	m.Env.X_Py_Dealloc(m, mI)
	a = m.M
hN:
	Ed = m.G1
	aX2 = *(*int32)(unsafe.Add(a, uint32(Ed)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX2
	Ee = 1
	aX3 = *(*int32)(unsafe.Add(a, uint32(Ed)+uint32(_consts[78])))
	aX4 = *(*int32)(unsafe.Add(a, uint32(Ed)+uint32(_consts[79])))
	iT = Fn9609(m, aX3, b+64, Ee, aX4, Ee)
	a = m.M
	if iT == 0 {
		PR = 0
		at = PR
		au = Ee
		av = PR
		aw = 44
		goto e
	}
	PS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = PS
	aX5 = m.G1
	PT = *(*int32)(unsafe.Add(a, uint32(aX5)+uint32(_consts[77])))
	mK = Fn9610(m, iT, PT)
	a = m.M
	if mK == 0 {
		aR = 0
		aS = PS
		aT = iT
		aU = 44
		goto h
	}
	PU = 0
	aX6 = m.G1
	aX7 = *(*int32)(unsafe.Add(a, uint32(aX6)+uint32(_consts[1])))
	aX8 = m.Env.PyDict_SetItem(m, aX7, PT, mK)
	a = m.M
	if !(PU <= aX8) {
		aR = mK
		aS = PU
		aT = iT
		aU = 44
		goto h
	}
	PV = *(*int32)(unsafe.Add(a, uint32(mK)))
	if 1073741823 < PV {
		goto hO
	}
	PW = PV + -1
	*(*int32)(unsafe.Add(a, uint32(mK))) = PW
	if PW != 0 {
		goto hO
	}
	m.Env.X_Py_Dealloc(m, mK)
	a = m.M
hO:
	PX = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < PX {
		goto hP
	}
	PY = PX + -1
	*(*int32)(unsafe.Add(a, uint32(iT))) = PY
	if PY != 0 {
		goto hP
	}
	m.Env.X_Py_Dealloc(m, iT)
	a = m.M
hP:
	Ef = m.G1
	aX9 = *(*int32)(unsafe.Add(a, uint32(Ef)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX9
	Eg = 1
	aYa = *(*int32)(unsafe.Add(a, uint32(Ef)+uint32(_consts[81])))
	aYb = *(*int32)(unsafe.Add(a, uint32(Ef)+uint32(_consts[82])))
	iU = Fn9609(m, aYa, b+64, Eg, aYb, Eg)
	a = m.M
	if iU == 0 {
		PZ = 0
		at = PZ
		au = Eg
		av = PZ
		aw = 45
		goto e
	}
	P0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P0
	aYc = m.G1
	P1 = *(*int32)(unsafe.Add(a, uint32(aYc)+uint32(_consts[80])))
	mL = Fn9610(m, iU, P1)
	a = m.M
	if mL == 0 {
		aR = 0
		aS = P0
		aT = iU
		aU = 45
		goto h
	}
	P2 = 0
	aYd = m.G1
	aYe = *(*int32)(unsafe.Add(a, uint32(aYd)+uint32(_consts[1])))
	aYf = m.Env.PyDict_SetItem(m, aYe, P1, mL)
	a = m.M
	if !(P2 <= aYf) {
		aR = mL
		aS = P2
		aT = iU
		aU = 45
		goto h
	}
	P3 = *(*int32)(unsafe.Add(a, uint32(mL)))
	if 1073741823 < P3 {
		goto hQ
	}
	P4 = P3 + -1
	*(*int32)(unsafe.Add(a, uint32(mL))) = P4
	if P4 != 0 {
		goto hQ
	}
	m.Env.X_Py_Dealloc(m, mL)
	a = m.M
hQ:
	P5 = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < P5 {
		goto hR
	}
	P6 = P5 + -1
	*(*int32)(unsafe.Add(a, uint32(iU))) = P6
	if P6 != 0 {
		goto hR
	}
	m.Env.X_Py_Dealloc(m, iU)
	a = m.M
hR:
	Eh = m.G1
	aYg = *(*int32)(unsafe.Add(a, uint32(Eh)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aYg
	aH = 1
	aYh = *(*int32)(unsafe.Add(a, uint32(Eh)+uint32(_consts[84])))
	aYi = *(*int32)(unsafe.Add(a, uint32(Eh)+uint32(_consts[85])))
	iV = Fn9609(m, aYh, b+64, aH, aYi, aH)
	a = m.M
	if iV == 0 {
		P7 = 0
		at = P7
		au = aH
		av = P7
		aw = 46
		goto e
	}
	P8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P8
	aYj = m.G1
	P9 = *(*int32)(unsafe.Add(a, uint32(aYj)+uint32(_consts[83])))
	mM = Fn9610(m, iV, P9)
	a = m.M
	if mM == 0 {
		aR = 0
		aS = P8
		aT = iV
		aU = 46
		goto h
	}
	Qa = 0
	aYk = m.G1
	aYl = *(*int32)(unsafe.Add(a, uint32(aYk)+uint32(_consts[1])))
	aYm = m.Env.PyDict_SetItem(m, aYl, P9, mM)
	a = m.M
	if !(Qa <= aYm) {
		aR = mM
		aS = Qa
		aT = iV
		aU = 46
		goto h
	}
	Qb = *(*int32)(unsafe.Add(a, uint32(mM)))
	if 1073741823 < Qb {
		goto hS
	}
	Qc = Qb + -1
	*(*int32)(unsafe.Add(a, uint32(mM))) = Qc
	if Qc != 0 {
		goto hS
	}
	m.Env.X_Py_Dealloc(m, mM)
	a = m.M
hS:
	Qd = *(*int32)(unsafe.Add(a, uint32(iV)))
	if 1073741823 < Qd {
		goto hT
	}
	Qe = Qd + -1
	*(*int32)(unsafe.Add(a, uint32(iV))) = Qe
	if Qe != 0 {
		goto hT
	}
	m.Env.X_Py_Dealloc(m, iV)
	a = m.M
hT:
	Qf = 0
	aYn = m.G1
	aYo = *(*int32)(unsafe.Add(a, uint32(aYn)+uint32(_consts[40])))
	di = Fn9611(m, aYo)
	a = m.M
	if di == 0 {
		at = 0
		au = aH
		av = Qf
		aw = 48
		goto e
	}
	aYp = m.G18
	if di == aYp {
		goto hU
	}
	aYq = m.G17
	if di == aYq {
		goto hU
	}
	aYr = m.G5
	if di != aYr {
		goto uM
	}
hU:
	aYs = m.G18
	Qj = base.B2i32(di == aYs)
	goto hc
uM:
	Qg = 0
	Qh = m.Env.PyObject_IsTrue(m, di)
	a = m.M
	if Qg <= Qh {
		Qj = Qh
		goto hc
	}
	Qi = 0
	xK = di
	xL = Qg
	xM = 48
	xN = Qi
	xO = Qi
	goto aq
bq:
	Ej = 0
	Ek = m.G1
	aYA = *(*int32)(unsafe.Add(a, uint32(Ek)+uint32(_consts[1])))
	aYB = *(*int32)(unsafe.Add(a, uint32(Ek)+uint32(_consts[86])))
	aYC = *(*int32)(unsafe.Add(a, uint32(Ek)+uint32(_consts[87])))
	aYD = m.Env.PyDict_SetItem(m, aYA, aYB, aYC)
	a = m.M
	if Ej <= aYD {
		goto uN
	}
	at = 0
	au = aH
	av = Ej
	aw = 51
	goto e
uE:
	Qn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Qn
	aYw = m.G1
	Qo = *(*int32)(unsafe.Add(a, uint32(aYw)+uint32(_consts[28])))
	mN = Fn9610(m, iW, Qo)
	a = m.M
	if mN == 0 {
		aR = 0
		aS = Qn
		aT = iW
		aU = 49
		goto h
	}
	Qp = 0
	aYx = m.G1
	aYy = *(*int32)(unsafe.Add(a, uint32(aYx)+uint32(_consts[1])))
	aYz = m.Env.PyDict_SetItem(m, aYy, Qo, mN)
	a = m.M
	if !(Qp <= aYz) {
		aR = mN
		aS = Qp
		aT = iW
		aU = 49
		goto h
	}
	Qq = *(*int32)(unsafe.Add(a, uint32(mN)))
	if 1073741823 < Qq {
		goto hV
	}
	Qr = Qq + -1
	*(*int32)(unsafe.Add(a, uint32(mN))) = Qr
	if Qr != 0 {
		goto hV
	}
	m.Env.X_Py_Dealloc(m, mN)
	a = m.M
hV:
	Qs = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < Qs {
		goto bq
	}
	Qt = Qs + -1
	*(*int32)(unsafe.Add(a, uint32(iW))) = Qt
	if Qt != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
	goto bq
uN:
	Qu = 119
	aYE = m.G1
	aYF = *(*int32)(unsafe.Add(a, uint32(aYE)+uint32(_consts[46])))
	s1 = Fn9611(m, aYF)
	a = m.M
	if s1 == 0 {
		at = 0
		au = aH
		av = Ej
		aw = Qu
		goto e
	}
	Qv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Qv
	aYG = m.G1
	aYH = *(*int32)(unsafe.Add(a, uint32(aYG)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aYH
	mO = Fn9612(m, s1, b+68, -2147483647)
	a = m.M
	Qw = *(*int32)(unsafe.Add(a, uint32(s1)))
	if 1073741823 < Qw {
		goto hW
	}
	Qx = Qw + -1
	*(*int32)(unsafe.Add(a, uint32(s1))) = Qx
	if Qx != 0 {
		goto hW
	}
	m.Env.X_Py_Dealloc(m, s1)
	a = m.M
hW:
	if mO == 0 {
		a5 = aH
		a6 = Qu
		a7 = Qv
		goto j
	}
	Qy = 0
	Qz = m.G1
	aYI = *(*int32)(unsafe.Add(a, uint32(Qz)+uint32(_consts[1])))
	aYJ = *(*int32)(unsafe.Add(a, uint32(Qz)+uint32(_consts[88])))
	aYK = m.Env.PyDict_SetItem(m, aYI, aYJ, mO)
	a = m.M
	if !(Qy <= aYK) {
		cE = Qy
		cF = mO
		cG = 119
		goto v
	}
	QA = *(*int32)(unsafe.Add(a, uint32(mO)))
	if 1073741823 < QA {
		goto hX
	}
	QB = QA + -1
	*(*int32)(unsafe.Add(a, uint32(mO))) = QB
	if QB != 0 {
		goto hX
	}
	m.Env.X_Py_Dealloc(m, mO)
	a = m.M
hX:
	aYL = m.G1
	aYM = *(*int32)(unsafe.Add(a, uint32(aYL)+uint32(_consts[66])))
	gm = Fn9611(m, aYM)
	a = m.M
	if gm == 0 {
		QC = 0
		at = QC
		au = aH
		av = QC
		aw = 123
		goto e
	}
	aYN = m.G1
	QD = *(*int32)(unsafe.Add(a, uint32(aYN)+uint32(_consts[89])))
	aYO = *(*int32)(unsafe.Add(a, uint32(gm)+4))
	QE = *(*int32)(unsafe.Add(a, uint32(aYO)+72))
	if QE == 0 {
		goto uO
	}
	aYP = m.T0[QE].(func(*base.Module, int32, int32) int32)(m, gm, QD)
	a = m.M
	gn = aYP
uP:
	if gn != 0 {
		goto uQ
	}
	cE = 0
	cF = gm
	cG = 123
	goto v
uO:
	aYQ = m.Env.PyObject_GetAttr(m, gm, QD)
	a = m.M
	gn = aYQ
	goto uP
uQ:
	QF = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < QF {
		goto hY
	}
	QG = QF + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = QG
	if QG != 0 {
		goto hY
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
hY:
	aYR = m.G1
	aYS = *(*int32)(unsafe.Add(a, uint32(aYR)+uint32(_consts[52])))
	mP = Fn9611(m, aYS)
	a = m.M
	if mP == 0 {
		bV = 0
		bW = gn
		bX = 123
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gn
	QH = 123
	bi = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if bi == 0 {
		Da = 0
		Db = mP
		Dc = gn
		Dd = QH
		goto aA
	}
	QI = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < QI {
		goto hZ
	}
	QJ = QI + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = QJ
	if QJ != 0 {
		goto hZ
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
hZ:
	QK = *(*int32)(unsafe.Add(a, uint32(mP)))
	if 1073741823 < QK {
		goto h0
	}
	QL = QK + -1
	*(*int32)(unsafe.Add(a, uint32(mP))) = QL
	if QL != 0 {
		goto h0
	}
	m.Env.X_Py_Dealloc(m, mP)
	a = m.M
h0:
	QM = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < QM {
		goto uR
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = QM + 1
uR:
	bj = Fn9613(m, bi)
	a = m.M
	if bj == 0 {
		be = bi
		bf = bi
		bg = QH
		bh = 0
		goto k
	}
	QN = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < QN {
		goto h1
	}
	QO = QN + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = QO
	if QO != 0 {
		goto h1
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
h1:
	b6 = Fn9614(m, bj)
	a = m.M
	if b6 == 0 {
		it = bi
		iu = 0
		iv = bj
		iw = 123
		goto Q
	}
	s2 = 123
	El = m.G1
	QP = *(*int32)(unsafe.Add(a, uint32(El)+uint32(_consts[90])))
	aYT = *(*int32)(unsafe.Add(a, uint32(El)+uint32(_consts[91])))
	aYU = *(*int32)(unsafe.Add(a, uint32(El)+uint32(_consts[92])))
	aO = Fn9615(m, b6, bj, QP, QP, aYT, aYU)
	a = m.M
	if aO == 0 {
		Da = bi
		Db = b6
		Dc = bj
		Dd = s2
		goto aA
	}
	if bj == bi {
		goto uS
	}
	QQ = 0
	aYV = m.G1
	aYW = m.Env.PyDict_SetItemString(m, aO, aYV+96495, bi)
	a = m.M
	if aYW < QQ {
		L4 = bi
		L6 = QQ
		Ma = s2
		goto bI
	}
uS:
	QR = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < QR {
		goto h2
	}
	QS = QR + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = QS
	if QS != 0 {
		goto h2
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
h2:
	gp = m.Env.PyDict_New(m)
	a = m.M
	if gp == 0 {
		goto eI
	}
	QT = 0
	QU = m.G1
	aYX = *(*int32)(unsafe.Add(a, uint32(QU)+uint32(_consts[93])))
	aYY = *(*int32)(unsafe.Add(a, uint32(QU)+uint32(_consts[94])))
	aYZ = m.Env.PyDict_SetItem(m, gp, aYX, aYY)
	a = m.M
	if aYZ < QT {
		aSG = QT
		goto eJ
	}
	aY0 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	aY1 = m.G16
	aY2 = m.G1
	QV = *(*int32)(unsafe.Add(a, uint32(aY2)+uint32(_consts[95])))
	if aY0 != aY1 {
		goto uT
	}
	aY3 = m.Env.PyDict_SetItem(m, aO, QV, gp)
	a = m.M
	QW = aY3
uU:
	QX = 0
	if QW < QX {
		aSG = QX
		goto eJ
	}
	QY = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < QY {
		goto h3
	}
	QZ = QY + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = QZ
	if QZ != 0 {
		goto h3
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
h3:
	aY5 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	aY6 = m.G16
	aY7 = m.G1
	Q0 = *(*int32)(unsafe.Add(a, uint32(aY7)+uint32(_consts[93])))
	if aY5 != aY6 {
		goto uV
	}
	aY8 = m.G18
	aY9 = m.Env.PyDict_SetItem(m, aO, Q0, aY8)
	a = m.M
	Q1 = aY9
uW:
	Em = 0
	if Em <= Q1 {
		goto uX
	}
	cg = Em
	ch = b6
	ci = bj
	cj = 143
	ck = 0
	cl = aO
	goto p
uT:
	aY4 = m.Env.PyObject_SetItem(m, aO, QV, gp)
	a = m.M
	QW = aY4
	goto uU
uV:
	aZa = m.G18
	aZb = m.Env.PyObject_SetItem(m, aO, Q0, aZa)
	a = m.M
	Q1 = aZb
	goto uW
uX:
	gq = m.Env.PyDict_New(m)
	a = m.M
	if gq == 0 {
		cg = Em
		ch = b6
		ci = bj
		cj = 145
		ck = 0
		cl = aO
		goto p
	}
	Q2 = 0
	Q3 = m.G1
	aZc = *(*int32)(unsafe.Add(a, uint32(Q3)+uint32(_consts[96])))
	aZd = *(*int32)(unsafe.Add(a, uint32(Q3)+uint32(_consts[97])))
	aZe = m.Env.PyDict_SetItem(m, gq, aZc, aZd)
	a = m.M
	if aZe < Q2 {
		aSF = Q2
		goto eK
	}
	zr = 0
	s3 = m.G1
	aZf = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[98])))
	aZg = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[91])))
	aZh = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[1])))
	aZi = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[99])))
	eq = Fn9616(m, s3+907584, zr, aZf, zr, aZg, aZh, aZi)
	a = m.M
	if eq == zr {
		aSF = zr
		goto eK
	}
	aZj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eq)+76)) = gq
	s4 = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < s4 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(gq))) = s4 + 1
	if s4 == 1073741823 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(gq))) = s4
	if s4 != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
cH:
	aZk = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	aZl = m.G16
	aZm = m.G1
	Q4 = *(*int32)(unsafe.Add(a, uint32(aZm)+uint32(_consts[100])))
	if aZk != aZl {
		goto uY
	}
	aZn = m.Env.PyDict_SetItem(m, aO, Q4, eq)
	a = m.M
	Q5 = aZn
uZ:
	Q6 = 0
	if Q6 <= Q5 {
		goto u0
	}
	zs = 0
	D = zs
	E = Q6
	A = b6
	F = zs
	G = bj
	H = 145
	I = eq
	J = zs
	K = zs
	L = aO
	goto c
uY:
	aZo = m.Env.PyObject_SetItem(m, aO, Q4, eq)
	a = m.M
	Q5 = aZo
	goto uZ
u0:
	Q7 = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < Q7 {
		goto h4
	}
	Q8 = Q7 + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = Q8
	if Q8 != 0 {
		goto h4
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
h4:
	aZp = m.G1
	aZq = *(*int32)(unsafe.Add(a, uint32(aZp)+uint32(_consts[90])))
	gr = Fn9617(m, b6, aZq, bj, aO)
	a = m.M
	if gr == 0 {
		goto eI
	}
	aZr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gr)
	a = m.M
	zt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zt
	aZs = m.G1
	aZt = *(*int32)(unsafe.Add(a, uint32(aZs)+uint32(_consts[17])))
	gs = Fn9611(m, aZt)
	a = m.M
	if gs == zt {
		aSB = zt
		goto eM
	}
	aZu = m.G1
	Q9 = *(*int32)(unsafe.Add(a, uint32(aZu)+uint32(_consts[101])))
	aZv = *(*int32)(unsafe.Add(a, uint32(gs)+4))
	Ra = *(*int32)(unsafe.Add(a, uint32(aZv)+72))
	if Ra == 0 {
		goto u1
	}
	aZw = m.T0[Ra].(func(*base.Module, int32, int32) int32)(m, gs, Q9)
	a = m.M
	mQ = aZw
u2:
	if mQ != 0 {
		goto u3
	}
	En = 0
	D = En
	E = zt
	A = b6
	F = gs
	G = bj
	H = 122
	I = gr
	J = En
	K = En
	L = aO
	goto c
u1:
	aZx = m.Env.PyObject_GetAttr(m, gs, Q9)
	a = m.M
	mQ = aZx
	goto u2
u3:
	Rb = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < Rb {
		goto h5
	}
	Rc = Rb + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = Rc
	if Rc != 0 {
		goto h5
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
h5:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gr
	zu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = zu
	mR = Fn9612(m, mQ, b+68, -2147483647)
	a = m.M
	Fn9598(m, zu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zu
	Rd = *(*int32)(unsafe.Add(a, uint32(mQ)))
	if 1073741823 < Rd {
		goto h6
	}
	Re = Rd + -1
	*(*int32)(unsafe.Add(a, uint32(mQ))) = Re
	if Re != 0 {
		goto h6
	}
	m.Env.X_Py_Dealloc(m, mQ)
	a = m.M
h6:
	if mR == 0 {
		aSB = zu
		goto eM
	}
	Rf = 0
	Rg = m.G1
	aZy = *(*int32)(unsafe.Add(a, uint32(Rg)+uint32(_consts[1])))
	aZz = *(*int32)(unsafe.Add(a, uint32(Rg)+uint32(_consts[90])))
	aZA = m.Env.PyDict_SetItem(m, aZy, aZz, mR)
	a = m.M
	if !(Rf <= aZA) {
		aSC = mR
		aSD = Rf
		aSE = s2
		goto eL
	}
	Rh = *(*int32)(unsafe.Add(a, uint32(mR)))
	if 1073741823 < Rh {
		goto h7
	}
	Ri = Rh + -1
	*(*int32)(unsafe.Add(a, uint32(mR))) = Ri
	if Ri != 0 {
		goto h7
	}
	m.Env.X_Py_Dealloc(m, mR)
	a = m.M
h7:
	Rj = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < Rj {
		goto h8
	}
	Rk = Rj + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = Rk
	if Rk != 0 {
		goto h8
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
h8:
	Rl = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < Rl {
		goto h9
	}
	Rm = Rl + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = Rm
	if Rm != 0 {
		goto h9
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
h9:
	Rn = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < Rn {
		goto ia
	}
	Ro = Rn + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = Ro
	if Ro != 0 {
		goto ia
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
ia:
	Rp = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < Rp {
		goto ib
	}
	Rq = Rp + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = Rq
	if Rq != 0 {
		goto ib
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ib:
	aZB = m.G1
	aZC = *(*int32)(unsafe.Add(a, uint32(aZB)+uint32(_consts[41])))
	gt = Fn9611(m, aZC)
	a = m.M
	if gt == 0 {
		Rr = 0
		at = Rr
		au = aH
		av = Rr
		aw = 151
		goto e
	}
	Rs = 0
	aZD = m.G1
	aZE = *(*int32)(unsafe.Add(a, uint32(aZD)+uint32(_consts[90])))
	s5 = Fn9611(m, aZE)
	a = m.M
	if s5 == Rs {
		goto eN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	mS = Fn9612(m, s5, b+68, -2147483648)
	a = m.M
	Rt = *(*int32)(unsafe.Add(a, uint32(s5)))
	if 1073741823 < Rt {
		goto ic
	}
	Ru = Rt + -1
	*(*int32)(unsafe.Add(a, uint32(s5))) = Ru
	if Ru != 0 {
		goto ic
	}
	m.Env.X_Py_Dealloc(m, s5)
	a = m.M
ic:
	if mS == 0 {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mS
	aZF = m.G47
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aZF
	mT = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if mT == 0 {
		Da = 0
		Db = mS
		Dc = gt
		Dd = 151
		goto aA
	}
	Rv = *(*int32)(unsafe.Add(a, uint32(mS)))
	if 1073741823 < Rv {
		goto id
	}
	Rw = Rv + -1
	*(*int32)(unsafe.Add(a, uint32(mS))) = Rw
	if Rw != 0 {
		goto id
	}
	m.Env.X_Py_Dealloc(m, mS)
	a = m.M
id:
	mU = Fn9618(m, gt, mT)
	a = m.M
	if mU == 0 {
		yO = 0
		yP = gt
		yQ = 151
		yR = mT
		goto ak
	}
	Rx = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < Rx {
		goto ie
	}
	Ry = Rx + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = Ry
	if Ry != 0 {
		goto ie
	}
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
ie:
	Rz = *(*int32)(unsafe.Add(a, uint32(mT)))
	if 1073741823 < Rz {
		goto ig
	}
	RA = Rz + -1
	*(*int32)(unsafe.Add(a, uint32(mT))) = RA
	if RA != 0 {
		goto ig
	}
	m.Env.X_Py_Dealloc(m, mT)
	a = m.M
ig:
	RB = 0
	RC = m.G1
	aZG = *(*int32)(unsafe.Add(a, uint32(RC)+uint32(_consts[1])))
	aZH = *(*int32)(unsafe.Add(a, uint32(RC)+uint32(_consts[102])))
	aZI = m.Env.PyDict_SetItem(m, aZG, aZH, mU)
	a = m.M
	if !(RB <= aZI) {
		cE = RB
		cF = mU
		cG = 151
		goto v
	}
	RD = *(*int32)(unsafe.Add(a, uint32(mU)))
	if 1073741823 < RD {
		goto ih
	}
	RE = RD + -1
	*(*int32)(unsafe.Add(a, uint32(mU))) = RE
	if RE != 0 {
		goto ih
	}
	m.Env.X_Py_Dealloc(m, mU)
	a = m.M
ih:
	bk = m.Env.PyDict_New(m)
	a = m.M
	if bk == 0 {
		RF = 0
		at = RF
		au = aH
		av = RF
		aw = 157
		goto e
	}
	RG = 0
	aZJ = m.G1
	aZK = *(*int32)(unsafe.Add(a, uint32(aZJ)+uint32(_consts[93])))
	aZL = m.G5
	aZM = m.Env.PyDict_SetItem(m, bk, aZK, aZL)
	a = m.M
	if aZM < RG {
		L0 = RG
		goto bJ
	}
	RH = 0
	aZN = m.G1
	aZO = *(*int32)(unsafe.Add(a, uint32(aZN)+uint32(_consts[103])))
	aZP = m.G5
	aZQ = m.Env.PyDict_SetItem(m, bk, aZO, aZP)
	a = m.M
	if aZQ < RH {
		L0 = RH
		goto bJ
	}
	RI = 0
	aZR = m.G1
	aZS = *(*int32)(unsafe.Add(a, uint32(aZR)+uint32(_consts[104])))
	aZT = m.G5
	aZU = m.Env.PyDict_SetItem(m, bk, aZS, aZT)
	a = m.M
	if aZU < RI {
		L0 = RI
		goto bJ
	}
	RJ = 0
	aZV = m.G1
	aZW = *(*int32)(unsafe.Add(a, uint32(aZV)+uint32(_consts[105])))
	aZX = m.G5
	aZY = m.Env.PyDict_SetItem(m, bk, aZW, aZX)
	a = m.M
	if aZY < RJ {
		C8 = RJ
		goto aB
	}
	RK = 0
	aZZ = m.G1
	aZ0 = *(*int32)(unsafe.Add(a, uint32(aZZ)+uint32(_consts[106])))
	aZ1 = m.G5
	aZ2 = m.Env.PyDict_SetItem(m, bk, aZ0, aZ1)
	a = m.M
	if aZ2 < RK {
		C8 = RK
		goto aB
	}
	Eo = 0
	aZ3 = m.G1
	aZ4 = *(*int32)(unsafe.Add(a, uint32(aZ3)+uint32(_consts[107])))
	aZ5 = m.G5
	aZ6 = m.Env.PyDict_SetItem(m, bk, aZ4, aZ5)
	a = m.M
	if aZ6 < Eo {
		C8 = Eo
		goto aB
	}
	bI = m.Env.PyDict_New(m)
	a = m.M
	if bI == 0 {
		C8 = Eo
		goto aB
	}
	RL = 0
	RM = m.G1
	aZ7 = *(*int32)(unsafe.Add(a, uint32(RM)+uint32(_consts[93])))
	aZ8 = *(*int32)(unsafe.Add(a, uint32(RM)+uint32(_consts[108])))
	aZ9 = m.Env.PyDict_SetItem(m, bI, aZ7, aZ8)
	a = m.M
	if aZ9 < RL {
		LZ = RL
		goto bK
	}
	RN = 0
	RO = m.G1
	a0a = *(*int32)(unsafe.Add(a, uint32(RO)+uint32(_consts[103])))
	a0b = *(*int32)(unsafe.Add(a, uint32(RO)+uint32(_consts[109])))
	a0c = m.Env.PyDict_SetItem(m, bI, a0a, a0b)
	a = m.M
	if a0c < RN {
		LZ = RN
		goto bK
	}
	RP = 0
	RQ = m.G1
	a0d = *(*int32)(unsafe.Add(a, uint32(RQ)+uint32(_consts[104])))
	a0e = *(*int32)(unsafe.Add(a, uint32(RQ)+uint32(_consts[109])))
	a0f = m.Env.PyDict_SetItem(m, bI, a0d, a0e)
	a = m.M
	if a0f < RP {
		LZ = RP
		goto bK
	}
	RR = 0
	RS = m.G1
	a0g = *(*int32)(unsafe.Add(a, uint32(RS)+uint32(_consts[105])))
	a0h = *(*int32)(unsafe.Add(a, uint32(RS)+uint32(_consts[109])))
	a0i = m.Env.PyDict_SetItem(m, bI, a0g, a0h)
	a = m.M
	if a0i < RR {
		y5 = RR
		goto af
	}
	RT = 0
	RU = m.G1
	a0j = *(*int32)(unsafe.Add(a, uint32(RU)+uint32(_consts[106])))
	a0k = *(*int32)(unsafe.Add(a, uint32(RU)+uint32(_consts[109])))
	a0l = m.Env.PyDict_SetItem(m, bI, a0j, a0k)
	a = m.M
	if a0l < RT {
		y5 = RT
		goto af
	}
	RV = 0
	RW = m.G1
	a0m = *(*int32)(unsafe.Add(a, uint32(RW)+uint32(_consts[107])))
	a0n = *(*int32)(unsafe.Add(a, uint32(RW)+uint32(_consts[109])))
	a0o = m.Env.PyDict_SetItem(m, bI, a0m, a0n)
	a = m.M
	if a0o < RV {
		y5 = RV
		goto af
	}
	RX = 0
	RY = m.G1
	a0p = *(*int32)(unsafe.Add(a, uint32(RY)+uint32(_consts[96])))
	a0q = *(*int32)(unsafe.Add(a, uint32(RY)+uint32(_consts[110])))
	a0r = m.Env.PyDict_SetItem(m, bI, a0p, a0q)
	a = m.M
	if a0r < RX {
		y5 = RX
		goto af
	}
	zv = 0
	s6 = m.G1
	a0s = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[111])))
	a0t = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[91])))
	a0u = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[1])))
	a0v = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[112])))
	er = Fn9616(m, s6+907600, zv, a0s, zv, a0t, a0u, a0v)
	a = m.M
	if er == zv {
		y5 = zv
		goto af
	}
	a0w = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(er)+68)) = bk
	RZ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < RZ {
		goto u4
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = RZ + 1
u4:
	*(*int32)(unsafe.Add(a, uint32(er)+76)) = bI
	R0 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < R0 {
		goto u5
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = R0 + 1
u5:
	R1 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < R1 {
		goto ii
	}
	R2 = R1 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = R2
	if R2 != 0 {
		goto ii
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ii:
	R3 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < R3 {
		goto ij
	}
	R4 = R3 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = R4
	if R4 != 0 {
		goto ij
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
ij:
	R5 = 0
	R6 = m.G1
	a0x = *(*int32)(unsafe.Add(a, uint32(R6)+uint32(_consts[1])))
	a0y = *(*int32)(unsafe.Add(a, uint32(R6)+uint32(_consts[111])))
	a0z = m.Env.PyDict_SetItem(m, a0x, a0y, er)
	a = m.M
	if !(R5 <= a0z) {
		bV = R5
		bW = er
		bX = 157
		goto n
	}
	R7 = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < R7 {
		goto ik
	}
	R8 = R7 + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = R8
	if R8 != 0 {
		goto ik
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
ik:
	a0A = m.G1
	a0B = *(*int32)(unsafe.Add(a, uint32(a0A)+uint32(_consts[41])))
	es = Fn9611(m, a0B)
	a = m.M
	if es == 0 {
		R9 = 0
		at = R9
		au = aH
		av = R9
		aw = 244
		goto e
	}
	Ep = 0
	a0C = m.G1
	a0D = *(*int32)(unsafe.Add(a, uint32(a0C)+uint32(_consts[51])))
	gu = Fn9611(m, a0D)
	a = m.M
	if gu == Ep {
		aSA = Ep
		goto eO
	}
	a0E = m.G1
	Sa = *(*int32)(unsafe.Add(a, uint32(a0E)+uint32(_consts[113])))
	a0F = *(*int32)(unsafe.Add(a, uint32(gu)+4))
	Sb = *(*int32)(unsafe.Add(a, uint32(a0F)+72))
	if Sb == 0 {
		goto u6
	}
	a0G = m.T0[Sb].(func(*base.Module, int32, int32) int32)(m, gu, Sa)
	a = m.M
	mV = a0G
u7:
	if mV != 0 {
		goto u8
	}
	s7 = 0
	Q = b
	R = Ep
	S = gu
	N = es
	T = 244
	U = s7
	V = s7
	W = s7
	X = s7
	Y = s7
	goto d
u6:
	a0H = m.Env.PyObject_GetAttr(m, gu, Sa)
	a = m.M
	mV = a0H
	goto u7
u8:
	Sc = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < Sc {
		goto il
	}
	Sd = Sc + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = Sd
	if Sd != 0 {
		goto il
	}
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
il:
	Eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Eq
	a0I = m.G1
	a0J = *(*int32)(unsafe.Add(a, uint32(a0I)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0J
	mW = Fn9612(m, mV, b+68, -2147483647)
	a = m.M
	Se = *(*int32)(unsafe.Add(a, uint32(mV)))
	if 1073741823 < Se {
		goto im
	}
	Sf = Se + -1
	*(*int32)(unsafe.Add(a, uint32(mV))) = Sf
	if Sf != 0 {
		goto im
	}
	m.Env.X_Py_Dealloc(m, mV)
	a = m.M
im:
	if mW == 0 {
		aSA = Eq
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mW
	a0K = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0K
	mX = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if mX == 0 {
		s8 = 0
		Q = b
		R = Eq
		S = s8
		N = es
		T = 244
		U = mW
		V = s8
		W = s8
		X = s8
		Y = s8
		goto d
	}
	Sg = *(*int32)(unsafe.Add(a, uint32(mW)))
	if 1073741823 < Sg {
		goto in
	}
	Sh = Sg + -1
	*(*int32)(unsafe.Add(a, uint32(mW))) = Sh
	if Sh != 0 {
		goto in
	}
	m.Env.X_Py_Dealloc(m, mW)
	a = m.M
in:
	mY = Fn9618(m, es, mX)
	a = m.M
	if mY == 0 {
		it = mX
		iu = 0
		iv = es
		iw = 244
		goto Q
	}
	Si = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < Si {
		goto io
	}
	Sj = Si + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = Sj
	if Sj != 0 {
		goto io
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
io:
	Sk = *(*int32)(unsafe.Add(a, uint32(mX)))
	if 1073741823 < Sk {
		goto ip
	}
	Sl = Sk + -1
	*(*int32)(unsafe.Add(a, uint32(mX))) = Sl
	if Sl != 0 {
		goto ip
	}
	m.Env.X_Py_Dealloc(m, mX)
	a = m.M
ip:
	Sm = 0
	Sn = m.G1
	a0L = *(*int32)(unsafe.Add(a, uint32(Sn)+uint32(_consts[1])))
	a0M = *(*int32)(unsafe.Add(a, uint32(Sn)+uint32(_consts[115])))
	a0N = m.Env.PyDict_SetItem(m, a0L, a0M, mY)
	a = m.M
	if !(Sm <= a0N) {
		sD = aH
		sE = Sm
		sF = 244
		sG = mY
		goto X
	}
	So = *(*int32)(unsafe.Add(a, uint32(mY)))
	if 1073741823 < So {
		goto iq
	}
	Sp = So + -1
	*(*int32)(unsafe.Add(a, uint32(mY))) = Sp
	if Sp != 0 {
		goto iq
	}
	m.Env.X_Py_Dealloc(m, mY)
	a = m.M
iq:
	Er = 0
	Sq = 275
	a0O = m.G1
	a0P = *(*int32)(unsafe.Add(a, uint32(a0O)+uint32(_consts[41])))
	dj = Fn9611(m, a0P)
	a = m.M
	if dj == Er {
		a5 = aH
		a6 = Sq
		a7 = Er
		goto j
	}
	a0Q = m.G1
	a0R = *(*int32)(unsafe.Add(a, uint32(a0Q)+uint32(_consts[51])))
	gv = Fn9611(m, a0R)
	a = m.M
	if gv == 0 {
		LP = aH
		LQ = Sq
		LR = Er
		LS = dj
		goto bM
	}
	a0S = m.G1
	Sr = *(*int32)(unsafe.Add(a, uint32(a0S)+uint32(_consts[116])))
	a0T = *(*int32)(unsafe.Add(a, uint32(gv)+4))
	Ss = *(*int32)(unsafe.Add(a, uint32(a0T)+72))
	if Ss == 0 {
		goto u9
	}
	a0U = m.T0[Ss].(func(*base.Module, int32, int32) int32)(m, gv, Sr)
	a = m.M
	mZ = a0U
va:
	if mZ != 0 {
		goto vb
	}
	aSo = gv
	aSp = 275
	aSq = dj
	goto eQ
u9:
	a0V = m.Env.PyObject_GetAttr(m, gv, Sr)
	a = m.M
	mZ = a0V
	goto va
vb:
	St = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < St {
		goto ir
	}
	Su = St + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = Su
	if Su != 0 {
		goto ir
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
ir:
	Sv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Sv
	a0W = m.G1
	a0X = *(*int32)(unsafe.Add(a, uint32(a0W)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0X
	m0 = Fn9612(m, mZ, b+68, -2147483647)
	a = m.M
	Sw = *(*int32)(unsafe.Add(a, uint32(mZ)))
	if 1073741823 < Sw {
		goto is
	}
	Sx = Sw + -1
	*(*int32)(unsafe.Add(a, uint32(mZ))) = Sx
	if Sx != 0 {
		goto is
	}
	m.Env.X_Py_Dealloc(m, mZ)
	a = m.M
is:
	if m0 == 0 {
		sD = aH
		sE = Sv
		sF = 275
		sG = dj
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = m0
	a0Y = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0Y
	m1 = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if m1 != 0 {
		goto vc
	}
	Gq = m0
	Gr = 0
	Gs = 275
	Gt = dj
it:
	aqg = 0
	bz = Gq
	bA = aqg
	bB = Gr
	bC = Gs
	bD = Gt
	bE = aqg
	goto m
vd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	qJ = Fn9612(m, xF, b+68, -2147483647)
	a = m.M
	aDV = *(*int32)(unsafe.Add(a, uint32(xF)))
	if 1073741823 < aDV {
		goto iu
	}
	aDW = aDV + -1
	*(*int32)(unsafe.Add(a, uint32(xF))) = aDW
	if aDW != 0 {
		goto iu
	}
	m.Env.X_Py_Dealloc(m, xF)
	a = m.M
iu:
	if qJ != 0 {
		goto ve
	}
	HV = 0
	sH = HV
	sI = o
	sJ = HV
	sK = xE
	sL = aa
	sM = HV
	sN = cB
	goto W
o:
	LT = b1
	LU = b2
	LV = 0
	LW = b3
	LX = b4
	LY = b5
	goto bL
vf:
	aqh = m.G1
	btg = *(*int32)(unsafe.Add(a, uint32(aqh)+uint32(_consts[117])))
	bth = *(*int32)(unsafe.Add(a, uint32(aqh)+uint32(_consts[118])))
	bti = m.Env.PyDict_SetItem(m, co, btg, bth)
	a = m.M
	if bti < 0 {
		goto T
	}
	aqi = m.G1
	btj = *(*int32)(unsafe.Add(a, uint32(aqi)+uint32(_consts[119])))
	btk = *(*int32)(unsafe.Add(a, uint32(aqi)+uint32(_consts[120])))
	btl = m.Env.PyDict_SetItem(m, co, btj, btk)
	a = m.M
	if btl < 0 {
		goto T
	}
	aqj = m.G1
	btm = *(*int32)(unsafe.Add(a, uint32(aqj)+uint32(_consts[121])))
	btn = *(*int32)(unsafe.Add(a, uint32(aqj)+uint32(_consts[120])))
	bto = m.Env.PyDict_SetItem(m, co, btm, btn)
	a = m.M
	if bto < 0 {
		goto T
	}
	aqk = m.G1
	btp = *(*int32)(unsafe.Add(a, uint32(aqk)+uint32(_consts[122])))
	btq = *(*int32)(unsafe.Add(a, uint32(aqk)+uint32(_consts[123])))
	btr = m.Env.PyDict_SetItem(m, co, btp, btq)
	a = m.M
	if btr < 0 {
		goto T
	}
	aql = m.G1
	bts = *(*int32)(unsafe.Add(a, uint32(aql)+uint32(_consts[124])))
	btt = *(*int32)(unsafe.Add(a, uint32(aql)+uint32(_consts[123])))
	btu = m.Env.PyDict_SetItem(m, co, bts, btt)
	a = m.M
	if btu < 0 {
		goto T
	}
	aqm = m.G1
	btv = *(*int32)(unsafe.Add(a, uint32(aqm)+uint32(_consts[125])))
	btw = *(*int32)(unsafe.Add(a, uint32(aqm)+uint32(_consts[126])))
	btx = m.Env.PyDict_SetItem(m, co, btv, btw)
	a = m.M
	if btx < 0 {
		goto T
	}
	bty = *(*int32)(unsafe.Add(a, uint32(y)+4))
	btz = m.G16
	btA = m.G1
	aqn = *(*int32)(unsafe.Add(a, uint32(btA)+uint32(_consts[95])))
	if bty != btz {
		goto vg
	}
	btB = m.Env.PyDict_SetItem(m, y, aqn, co)
	a = m.M
	aqo = btB
vh:
	if aqo < 0 {
		goto T
	}
	aqp = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < aqp {
		goto iv
	}
	aqq = aqp + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = aqq
	if aqq != 0 {
		goto iv
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
iv:
	btD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	btE = m.G16
	btF = m.G1
	aqr = *(*int32)(unsafe.Add(a, uint32(btF)+uint32(_consts[117])))
	if btD != btE {
		goto vi
	}
	btG = m.G18
	btH = m.Env.PyDict_SetItem(m, y, aqr, btG)
	a = m.M
	aqs = btH
vj:
	aqt = 0
	if aqt <= aqs {
		goto vk
	}
	bz = aq
	bA = aqt
	bB = am
	bC = 1967
	bD = y
	bE = 0
	goto m
vc:
	Sy = *(*int32)(unsafe.Add(a, uint32(m0)))
	if 1073741823 < Sy {
		goto iw
	}
	Sz = Sy + -1
	*(*int32)(unsafe.Add(a, uint32(m0))) = Sz
	if Sz != 0 {
		goto iw
	}
	m.Env.X_Py_Dealloc(m, m0)
	a = m.M
iw:
	m2 = Fn9618(m, dj, m1)
	a = m.M
	if m2 == 0 {
		LJ = aH
		LK = 0
		LL = 275
		LM = m1
		LN = dj
		goto bN
	}
	SA = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < SA {
		goto ix
	}
	SB = SA + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = SB
	if SB != 0 {
		goto ix
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
ix:
	SC = *(*int32)(unsafe.Add(a, uint32(m1)))
	if 1073741823 < SC {
		goto iy
	}
	SD = SC + -1
	*(*int32)(unsafe.Add(a, uint32(m1))) = SD
	if SD != 0 {
		goto iy
	}
	m.Env.X_Py_Dealloc(m, m1)
	a = m.M
iy:
	SE = 0
	SF = m.G1
	a0Z = *(*int32)(unsafe.Add(a, uint32(SF)+uint32(_consts[1])))
	a00 = *(*int32)(unsafe.Add(a, uint32(SF)+uint32(_consts[127])))
	a01 = m.Env.PyDict_SetItem(m, a0Z, a00, m2)
	a = m.M
	if !(SE <= a01) {
		it = m2
		iu = 0
		iv = SE
		iw = 275
		goto Q
	}
	SG = *(*int32)(unsafe.Add(a, uint32(m2)))
	if 1073741823 < SG {
		goto iz
	}
	SH = SG + -1
	*(*int32)(unsafe.Add(a, uint32(m2))) = SH
	if SH != 0 {
		goto iz
	}
	m.Env.X_Py_Dealloc(m, m2)
	a = m.M
iz:
	a02 = m.G1
	a03 = *(*int32)(unsafe.Add(a, uint32(a02)+uint32(_consts[41])))
	gw = Fn9611(m, a03)
	a = m.M
	if gw == 0 {
		SI = 0
		at = SI
		au = aH
		av = SI
		aw = 306
		goto e
	}
	a04 = m.G1
	a05 = *(*int32)(unsafe.Add(a, uint32(a04)+uint32(_consts[51])))
	gx = Fn9611(m, a05)
	a = m.M
	if gx == 0 {
		goto eT
	}
	a06 = m.G1
	SJ = *(*int32)(unsafe.Add(a, uint32(a06)+uint32(_consts[128])))
	a07 = *(*int32)(unsafe.Add(a, uint32(gx)+4))
	SK = *(*int32)(unsafe.Add(a, uint32(a07)+72))
	if SK == 0 {
		goto vl
	}
	a08 = m.T0[SK].(func(*base.Module, int32, int32) int32)(m, gx, SJ)
	a = m.M
	m3 = a08
vm:
	if m3 != 0 {
		goto vn
	}
	aSe = gx
	goto eS
vl:
	a09 = m.Env.PyObject_GetAttr(m, gx, SJ)
	a = m.M
	m3 = a09
	goto vm
vn:
	SL = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < SL {
		goto iA
	}
	SM = SL + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = SM
	if SM != 0 {
		goto iA
	}
	m.Env.X_Py_Dealloc(m, gx)
	a = m.M
iA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	a1a = m.G1
	a1b = *(*int32)(unsafe.Add(a, uint32(a1a)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1b
	m4 = Fn9612(m, m3, b+68, -2147483647)
	a = m.M
	SN = *(*int32)(unsafe.Add(a, uint32(m3)))
	if 1073741823 < SN {
		goto iB
	}
	SO = SN + -1
	*(*int32)(unsafe.Add(a, uint32(m3))) = SO
	if SO != 0 {
		goto iB
	}
	m.Env.X_Py_Dealloc(m, m3)
	a = m.M
iB:
	if m4 == 0 {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = m4
	a1c = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1c
	m5 = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if m5 == 0 {
		m6 = 0
		c = gw
		d = b
		e = m4
		f = m6
		g = 306
		h = m6
		i = m6
		j = m6
		k = m6
		l = m6
		goto a
	}
	SP = *(*int32)(unsafe.Add(a, uint32(m4)))
	if 1073741823 < SP {
		goto iC
	}
	SQ = SP + -1
	*(*int32)(unsafe.Add(a, uint32(m4))) = SQ
	if SQ != 0 {
		goto iC
	}
	m.Env.X_Py_Dealloc(m, m4)
	a = m.M
iC:
	m7 = Fn9618(m, gw, m5)
	a = m.M
	if m7 == 0 {
		be = gw
		bf = m5
		bg = 306
		bh = 0
		goto k
	}
	SR = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < SR {
		goto iD
	}
	SS = SR + -1
	*(*int32)(unsafe.Add(a, uint32(gw))) = SS
	if SS != 0 {
		goto iD
	}
	m.Env.X_Py_Dealloc(m, gw)
	a = m.M
iD:
	ST = *(*int32)(unsafe.Add(a, uint32(m5)))
	if 1073741823 < ST {
		goto iE
	}
	SU = ST + -1
	*(*int32)(unsafe.Add(a, uint32(m5))) = SU
	if SU != 0 {
		goto iE
	}
	m.Env.X_Py_Dealloc(m, m5)
	a = m.M
iE:
	SV = 0
	SW = m.G1
	a1d = *(*int32)(unsafe.Add(a, uint32(SW)+uint32(_consts[1])))
	a1e = *(*int32)(unsafe.Add(a, uint32(SW)+uint32(_consts[129])))
	a1f = m.Env.PyDict_SetItem(m, a1d, a1e, m7)
	a = m.M
	if !(SV <= a1f) {
		C2 = aH
		C3 = SV
		C4 = 306
		C5 = m7
		goto aC
	}
	SX = *(*int32)(unsafe.Add(a, uint32(m7)))
	if 1073741823 < SX {
		goto iF
	}
	SY = SX + -1
	*(*int32)(unsafe.Add(a, uint32(m7))) = SY
	if SY != 0 {
		goto iF
	}
	m.Env.X_Py_Dealloc(m, m7)
	a = m.M
iF:
	zw = 0
	zx = 337
	a1g = m.G1
	a1h = *(*int32)(unsafe.Add(a, uint32(a1g)+uint32(_consts[41])))
	dk = Fn9611(m, a1h)
	a = m.M
	if dk == zw {
		a5 = aH
		a6 = zx
		a7 = zw
		goto j
	}
	a1i = m.G1
	a1j = *(*int32)(unsafe.Add(a, uint32(a1i)+uint32(_consts[51])))
	gy = Fn9611(m, a1j)
	a = m.M
	if gy == 0 {
		el = aH
		em = zx
		en = zw
		eo = dk
		goto z
	}
	a1k = m.G1
	SZ = *(*int32)(unsafe.Add(a, uint32(a1k)+uint32(_consts[130])))
	a1l = *(*int32)(unsafe.Add(a, uint32(gy)+4))
	S0 = *(*int32)(unsafe.Add(a, uint32(a1l)+72))
	if S0 == 0 {
		goto vo
	}
	a1m = m.T0[S0].(func(*base.Module, int32, int32) int32)(m, gy, SZ)
	a = m.M
	m8 = a1m
vp:
	if m8 != 0 {
		goto vq
	}
	zy = 0
	p = zy
	n = b
	w = aH
	q = zy
	x = zx
	r = zy
	s = dk
	t = zy
	u = zw
	v = gy
	goto b
vo:
	a1n = m.Env.PyObject_GetAttr(m, gy, SZ)
	a = m.M
	m8 = a1n
	goto vp
vq:
	S1 = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < S1 {
		goto iG
	}
	S2 = S1 + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = S2
	if S2 != 0 {
		goto iG
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
iG:
	S3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S3
	a1o = m.G1
	a1p = *(*int32)(unsafe.Add(a, uint32(a1o)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1p
	m9 = Fn9612(m, m8, b+68, -2147483647)
	a = m.M
	S4 = *(*int32)(unsafe.Add(a, uint32(m8)))
	if 1073741823 < S4 {
		goto iH
	}
	S5 = S4 + -1
	*(*int32)(unsafe.Add(a, uint32(m8))) = S5
	if S5 != 0 {
		goto iH
	}
	m.Env.X_Py_Dealloc(m, m8)
	a = m.M
iH:
	if m9 == 0 {
		el = aH
		em = zx
		en = S3
		eo = dk
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = m9
	a1q = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1q
	na = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if na == 0 {
		LD = 0
		LE = m9
		LF = 337
		LG = dk
		goto bO
	}
	S6 = *(*int32)(unsafe.Add(a, uint32(m9)))
	if 1073741823 < S6 {
		goto iI
	}
	S7 = S6 + -1
	*(*int32)(unsafe.Add(a, uint32(m9))) = S7
	if S7 != 0 {
		goto iI
	}
	m.Env.X_Py_Dealloc(m, m9)
	a = m.M
iI:
	nb = Fn9618(m, dk, na)
	a = m.M
	if nb == 0 {
		nc = 0
		Q = b
		R = nc
		S = dk
		N = na
		T = 337
		U = nc
		V = nc
		W = nc
		X = nc
		Y = nc
		goto d
	}
	S8 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < S8 {
		goto iJ
	}
	S9 = S8 + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = S9
	if S9 != 0 {
		goto iJ
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
iJ:
	Ta = *(*int32)(unsafe.Add(a, uint32(na)))
	if 1073741823 < Ta {
		goto iK
	}
	Tb = Ta + -1
	*(*int32)(unsafe.Add(a, uint32(na))) = Tb
	if Tb != 0 {
		goto iK
	}
	m.Env.X_Py_Dealloc(m, na)
	a = m.M
iK:
	Tc = 0
	Td = m.G1
	a1r = *(*int32)(unsafe.Add(a, uint32(Td)+uint32(_consts[1])))
	a1s = *(*int32)(unsafe.Add(a, uint32(Td)+uint32(_consts[131])))
	a1t = m.Env.PyDict_SetItem(m, a1r, a1s, nb)
	a = m.M
	if !(Tc <= a1t) {
		cE = Tc
		cF = nb
		cG = 337
		goto v
	}
	Te = *(*int32)(unsafe.Add(a, uint32(nb)))
	if 1073741823 < Te {
		goto iL
	}
	Tf = Te + -1
	*(*int32)(unsafe.Add(a, uint32(nb))) = Tf
	if Tf != 0 {
		goto iL
	}
	m.Env.X_Py_Dealloc(m, nb)
	a = m.M
iL:
	a1u = m.G1
	a1v = *(*int32)(unsafe.Add(a, uint32(a1u)+uint32(_consts[41])))
	iX = Fn9611(m, a1v)
	a = m.M
	if iX == 0 {
		Tg = 0
		at = Tg
		au = aH
		av = Tg
		aw = 368
		goto e
	}
	Es = 0
	a1w = m.G1
	a1x = *(*int32)(unsafe.Add(a, uint32(a1w)+uint32(_consts[90])))
	s9 = Fn9611(m, a1x)
	a = m.M
	if s9 == Es {
		goto eZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	nd = Fn9612(m, s9, b+68, -2147483648)
	a = m.M
	Th = *(*int32)(unsafe.Add(a, uint32(s9)))
	if 1073741823 < Th {
		goto iM
	}
	Ti = Th + -1
	*(*int32)(unsafe.Add(a, uint32(s9))) = Ti
	if Ti != 0 {
		goto iM
	}
	m.Env.X_Py_Dealloc(m, s9)
	a = m.M
iM:
	if nd == 0 {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nd
	a1y = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1y
	ne = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if ne == 0 {
		nf = 0
		D = nf
		E = nf
		A = iX
		F = Es
		G = nd
		H = 368
		I = nf
		J = nf
		K = nf
		L = nf
		goto c
	}
	Tj = *(*int32)(unsafe.Add(a, uint32(nd)))
	if 1073741823 < Tj {
		goto iN
	}
	Tk = Tj + -1
	*(*int32)(unsafe.Add(a, uint32(nd))) = Tk
	if Tk != 0 {
		goto iN
	}
	m.Env.X_Py_Dealloc(m, nd)
	a = m.M
iN:
	ng = Fn9618(m, iX, ne)
	a = m.M
	if ng == 0 {
		aRM = ne
		goto eY
	}
	Tl = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < Tl {
		goto iO
	}
	Tm = Tl + -1
	*(*int32)(unsafe.Add(a, uint32(iX))) = Tm
	if Tm != 0 {
		goto iO
	}
	m.Env.X_Py_Dealloc(m, iX)
	a = m.M
iO:
	Tn = *(*int32)(unsafe.Add(a, uint32(ne)))
	if 1073741823 < Tn {
		goto iP
	}
	To = Tn + -1
	*(*int32)(unsafe.Add(a, uint32(ne))) = To
	if To != 0 {
		goto iP
	}
	m.Env.X_Py_Dealloc(m, ne)
	a = m.M
iP:
	Tp = 0
	Tq = m.G1
	a1z = *(*int32)(unsafe.Add(a, uint32(Tq)+uint32(_consts[1])))
	a1A = *(*int32)(unsafe.Add(a, uint32(Tq)+uint32(_consts[132])))
	a1B = m.Env.PyDict_SetItem(m, a1z, a1A, ng)
	a = m.M
	if !(Tp <= a1B) {
		bV = Tp
		bW = ng
		bX = 368
		goto n
	}
	Tr = *(*int32)(unsafe.Add(a, uint32(ng)))
	if 1073741823 < Tr {
		goto iQ
	}
	Ts = Tr + -1
	*(*int32)(unsafe.Add(a, uint32(ng))) = Ts
	if Ts != 0 {
		goto iQ
	}
	m.Env.X_Py_Dealloc(m, ng)
	a = m.M
iQ:
	a1C = m.G1
	a1D = *(*int32)(unsafe.Add(a, uint32(a1C)+uint32(_consts[66])))
	gz = Fn9611(m, a1D)
	a = m.M
	if gz == 0 {
		Tt = 0
		at = Tt
		au = aH
		av = Tt
		aw = 393
		goto e
	}
	a1E = m.G1
	Tu = *(*int32)(unsafe.Add(a, uint32(a1E)+uint32(_consts[89])))
	a1F = *(*int32)(unsafe.Add(a, uint32(gz)+4))
	Tv = *(*int32)(unsafe.Add(a, uint32(a1F)+72))
	if Tv == 0 {
		goto vr
	}
	a1G = m.T0[Tv].(func(*base.Module, int32, int32) int32)(m, gz, Tu)
	a = m.M
	iY = a1G
vs:
	if iY != 0 {
		goto vt
	}
	bV = 0
	bW = gz
	bX = 393
	goto n
vr:
	a1H = m.Env.PyObject_GetAttr(m, gz, Tu)
	a = m.M
	iY = a1H
	goto vs
vt:
	Tw = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < Tw {
		goto iR
	}
	Tx = Tw + -1
	*(*int32)(unsafe.Add(a, uint32(gz))) = Tx
	if Tx != 0 {
		goto iR
	}
	m.Env.X_Py_Dealloc(m, gz)
	a = m.M
iR:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iY
	bJ = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if bJ == 0 {
		iZ = 0
		c = iY
		d = b
		e = iZ
		f = iZ
		g = 393
		h = iZ
		i = iZ
		j = iZ
		k = iZ
		l = iZ
		goto a
	}
	Ty = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < Ty {
		goto iS
	}
	Tz = Ty + -1
	*(*int32)(unsafe.Add(a, uint32(iY))) = Tz
	if Tz != 0 {
		goto iS
	}
	m.Env.X_Py_Dealloc(m, iY)
	a = m.M
iS:
	TA = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < TA {
		goto vu
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = TA + 1
vu:
	a8 = Fn9613(m, bJ)
	a = m.M
	if a8 == 0 {
		nh = 0
		c = bJ
		d = b
		e = nh
		f = bJ
		g = 393
		h = nh
		i = nh
		j = nh
		k = nh
		l = nh
		goto a
	}
	TB = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < TB {
		goto iT
	}
	TC = TB + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = TC
	if TC != 0 {
		goto iT
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
iT:
	ni = 393
	bl = Fn9614(m, a8)
	a = m.M
	if bl != 0 {
		goto vv
	}
	TE = 0
vw:
	ta = 0
	D = TE
	E = ta
	A = a8
	F = 0
	G = bJ
	H = ni
	I = ta
	J = ta
	K = ta
	L = ta
	goto c
vx:
	if a8 == bJ {
		goto iU
	}
	TF = 0
	a1K = m.G1
	a1L = m.Env.PyDict_SetItemString(m, ay, a1K+96495, bJ)
	a = m.M
	if TF <= a1L {
		goto iU
	}
	zz = 0
	D = bl
	E = zz
	A = a8
	F = TF
	G = bJ
	H = ni
	I = zz
	J = zz
	K = zz
	L = ay
	goto c
vv:
	Et = m.G1
	TD = *(*int32)(unsafe.Add(a, uint32(Et)+uint32(_consts[133])))
	a1I = *(*int32)(unsafe.Add(a, uint32(Et)+uint32(_consts[91])))
	a1J = *(*int32)(unsafe.Add(a, uint32(Et)+uint32(_consts[134])))
	ay = Fn9615(m, bl, a8, TD, TD, a1I, a1J)
	a = m.M
	if ay != 0 {
		goto vx
	}
	TE = bl
	goto vw
iU:
	TG = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < TG {
		goto iV
	}
	TH = TG + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = TH
	if TH != 0 {
		goto iV
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
iV:
	gA = m.Env.PyDict_New(m)
	a = m.M
	if gA == 0 {
		LD = bl
		LE = a8
		LF = ni
		LG = ay
		goto bO
	}
	TI = 0
	TJ = m.G1
	a1M = *(*int32)(unsafe.Add(a, uint32(TJ)+uint32(_consts[135])))
	a1N = *(*int32)(unsafe.Add(a, uint32(TJ)+uint32(_consts[94])))
	a1O = m.Env.PyDict_SetItem(m, gA, a1M, a1N)
	a = m.M
	if a1O < TI {
		aRF = TI
		goto e1
	}
	a1P = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	a1Q = m.G16
	a1R = m.G1
	TK = *(*int32)(unsafe.Add(a, uint32(a1R)+uint32(_consts[95])))
	if a1P != a1Q {
		goto vy
	}
	a1S = m.Env.PyDict_SetItem(m, ay, TK, gA)
	a = m.M
	TL = a1S
vz:
	TM = 0
	if TL < TM {
		aRF = TM
		goto e1
	}
	TN = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < TN {
		goto iW
	}
	TO = TN + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = TO
	if TO != 0 {
		goto iW
	}
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
iW:
	a1U = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	a1V = m.G16
	a1W = m.G1
	TP = *(*int32)(unsafe.Add(a, uint32(a1W)+uint32(_consts[135])))
	if a1U != a1V {
		goto vA
	}
	a1X = m.G18
	a1Y = m.Env.PyDict_SetItem(m, ay, TP, a1X)
	a = m.M
	TQ = a1Y
vB:
	Eu = 0
	if Eu <= TQ {
		goto vC
	}
	aRG = bl
	aRH = a8
	aRI = 411
	aRJ = Eu
	aRK = ay
	goto e0
vy:
	a1T = m.Env.PyObject_SetItem(m, ay, TK, gA)
	a = m.M
	TL = a1T
	goto vz
vA:
	a1Z = m.G18
	a10 = m.Env.PyObject_SetItem(m, ay, TP, a1Z)
	a = m.M
	TQ = a10
	goto vB
vC:
	gB = m.Env.PyDict_New(m)
	a = m.M
	if gB == 0 {
		d8 = bl
		d9 = a8
		ea = 413
		eb = Eu
		ec = ay
		goto B
	}
	TR = 0
	TS = m.G1
	a11 = *(*int32)(unsafe.Add(a, uint32(TS)+uint32(_consts[96])))
	a12 = *(*int32)(unsafe.Add(a, uint32(TS)+uint32(_consts[97])))
	a13 = m.Env.PyDict_SetItem(m, gB, a11, a12)
	a = m.M
	if a13 < TR {
		aRE = TR
		goto e2
	}
	zA = 0
	tb = m.G1
	a14 = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[136])))
	a15 = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[91])))
	a16 = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[1])))
	a17 = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[137])))
	et = Fn9616(m, tb+907616, zA, a14, zA, a15, a16, a17)
	a = m.M
	if et == zA {
		aRE = zA
		goto e2
	}
	a18 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, et)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(et)+76)) = gB
	tc = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < tc {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(gB))) = tc + 1
	if tc == 1073741823 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(gB))) = tc
	if tc != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
cI:
	a19 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	a2a = m.G16
	a2b = m.G1
	TT = *(*int32)(unsafe.Add(a, uint32(a2b)+uint32(_consts[100])))
	if a19 != a2a {
		goto vD
	}
	a2c = m.Env.PyDict_SetItem(m, ay, TT, et)
	a = m.M
	TU = a2c
vE:
	TV = 0
	if TV <= TU {
		goto vF
	}
	zB = 0
	D = bl
	E = zB
	A = a8
	F = TV
	G = zB
	H = 413
	I = et
	J = zB
	K = zB
	L = ay
	goto c
vD:
	a2d = m.Env.PyObject_SetItem(m, ay, TT, et)
	a = m.M
	TU = a2d
	goto vE
vF:
	TW = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < TW {
		goto iX
	}
	TX = TW + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = TX
	if TX != 0 {
		goto iX
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
iX:
	zC = 0
	a2e = m.G1
	a2f = *(*int32)(unsafe.Add(a, uint32(a2e)+uint32(_consts[133])))
	gC = Fn9617(m, bl, a2f, a8, ay)
	a = m.M
	if gC == zC {
		Lw = bl
		Lx = a8
		Ly = zC
		Lz = ni
		LA = ay
		goto bP
	}
	a2g = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gC)
	a = m.M
	a2h = m.G1
	a2i = *(*int32)(unsafe.Add(a, uint32(a2h)+uint32(_consts[17])))
	gD = Fn9611(m, a2i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gD
	if gD == 0 {
		Lv = zC
		goto bQ
	}
	a2j = m.G1
	TY = *(*int32)(unsafe.Add(a, uint32(a2j)+uint32(_consts[101])))
	a2k = *(*int32)(unsafe.Add(a, uint32(gD)+4))
	TZ = *(*int32)(unsafe.Add(a, uint32(a2k)+72))
	if TZ == 0 {
		goto vG
	}
	a2l = m.T0[TZ].(func(*base.Module, int32, int32) int32)(m, gD, TY)
	a = m.M
	nj = a2l
vH:
	if nj == 0 {
		Lv = zC
		goto bQ
	}
	T1 = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < T1 {
		goto iY
	}
	T2 = T1 + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = T2
	if T2 != 0 {
		goto iY
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
iY:
	Ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ev
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gC
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ev
	nk = Fn9612(m, nj, b+68, -2147483647)
	a = m.M
	T3 = *(*int32)(unsafe.Add(a, uint32(nj)))
	if 1073741823 < T3 {
		goto iZ
	}
	T4 = T3 + -1
	*(*int32)(unsafe.Add(a, uint32(nj))) = T4
	if T4 != 0 {
		goto iZ
	}
	m.Env.X_Py_Dealloc(m, nj)
	a = m.M
iZ:
	if nk == 0 {
		Lv = Ev
		goto bQ
	}
	T5 = 0
	T6 = m.G1
	a2n = *(*int32)(unsafe.Add(a, uint32(T6)+uint32(_consts[1])))
	a2o = *(*int32)(unsafe.Add(a, uint32(T6)+uint32(_consts[133])))
	a2p = m.Env.PyDict_SetItem(m, a2n, a2o, nk)
	a = m.M
	if T5 <= a2p {
		goto vI
	}
	Ew = 0
	D = bl
	E = Ew
	A = a8
	F = T5
	G = nk
	H = ni
	I = gC
	J = Ew
	K = Ew
	L = ay
	goto c
vG:
	a2m = m.Env.PyObject_GetAttr(m, gD, TY)
	a = m.M
	nj = a2m
	goto vH
vI:
	T7 = *(*int32)(unsafe.Add(a, uint32(nk)))
	if 1073741823 < T7 {
		goto i0
	}
	T8 = T7 + -1
	*(*int32)(unsafe.Add(a, uint32(nk))) = T8
	if T8 != 0 {
		goto i0
	}
	m.Env.X_Py_Dealloc(m, nk)
	a = m.M
i0:
	T9 = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < T9 {
		goto i1
	}
	Ua = T9 + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = Ua
	if Ua != 0 {
		goto i1
	}
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
i1:
	Ub = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < Ub {
		goto i2
	}
	Uc = Ub + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = Uc
	if Uc != 0 {
		goto i2
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
i2:
	Ud = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < Ud {
		goto i3
	}
	Ue = Ud + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = Ue
	if Ue != 0 {
		goto i3
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
i3:
	Uf = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < Uf {
		goto i4
	}
	Ug = Uf + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = Ug
	if Ug != 0 {
		goto i4
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
i4:
	az = 1
	bK = m.Env.PyDict_New(m)
	a = m.M
	if bK == 0 {
		Uh = 0
		at = Uh
		au = az
		av = Uh
		aw = 417
		goto e
	}
	Ui = 0
	a2q = m.G1
	a2r = *(*int32)(unsafe.Add(a, uint32(a2q)+uint32(_consts[93])))
	a2s = m.G5
	a2t = m.Env.PyDict_SetItem(m, bK, a2r, a2s)
	a = m.M
	if a2t < Ui {
		iL = Ui
		goto N
	}
	Uj = 0
	a2u = m.G1
	a2v = *(*int32)(unsafe.Add(a, uint32(a2u)+uint32(_consts[103])))
	a2w = m.G5
	a2x = m.Env.PyDict_SetItem(m, bK, a2v, a2w)
	a = m.M
	if a2x < Uj {
		iL = Uj
		goto N
	}
	Uk = 0
	a2y = m.G1
	a2z = *(*int32)(unsafe.Add(a, uint32(a2y)+uint32(_consts[104])))
	a2A = m.G5
	a2B = m.Env.PyDict_SetItem(m, bK, a2z, a2A)
	a = m.M
	if a2B < Uk {
		iL = Uk
		goto N
	}
	Ul = 0
	a2C = m.G1
	a2D = *(*int32)(unsafe.Add(a, uint32(a2C)+uint32(_consts[105])))
	a2E = m.G5
	a2F = m.Env.PyDict_SetItem(m, bK, a2D, a2E)
	a = m.M
	if a2F < Ul {
		iL = Ul
		goto N
	}
	Um = 0
	a2G = m.G1
	a2H = *(*int32)(unsafe.Add(a, uint32(a2G)+uint32(_consts[106])))
	a2I = m.G5
	a2J = m.Env.PyDict_SetItem(m, bK, a2H, a2I)
	a = m.M
	if a2J < Um {
		iL = Um
		goto N
	}
	Un = 0
	a2K = m.G1
	a2L = *(*int32)(unsafe.Add(a, uint32(a2K)+uint32(_consts[107])))
	a2M = m.G5
	a2N = m.Env.PyDict_SetItem(m, bK, a2L, a2M)
	a = m.M
	if a2N < Un {
		iL = Un
		goto N
	}
	Ex = 0
	a2O = m.G1
	a2P = *(*int32)(unsafe.Add(a, uint32(a2O)+uint32(_consts[135])))
	a2Q = m.G5
	a2R = m.Env.PyDict_SetItem(m, bK, a2P, a2Q)
	a = m.M
	if a2R < Ex {
		iL = Ex
		goto N
	}
	bL = m.Env.PyDict_New(m)
	a = m.M
	if bL == 0 {
		iL = Ex
		goto N
	}
	Uo = 0
	Up = m.G1
	a2S = *(*int32)(unsafe.Add(a, uint32(Up)+uint32(_consts[93])))
	a2T = *(*int32)(unsafe.Add(a, uint32(Up)+uint32(_consts[108])))
	a2U = m.Env.PyDict_SetItem(m, bL, a2S, a2T)
	a = m.M
	if a2U < Uo {
		gc = Uo
		goto F
	}
	Uq = 0
	Ur = m.G1
	a2V = *(*int32)(unsafe.Add(a, uint32(Ur)+uint32(_consts[103])))
	a2W = *(*int32)(unsafe.Add(a, uint32(Ur)+uint32(_consts[138])))
	a2X = m.Env.PyDict_SetItem(m, bL, a2V, a2W)
	a = m.M
	if a2X < Uq {
		gc = Uq
		goto F
	}
	Us = 0
	Ut = m.G1
	a2Y = *(*int32)(unsafe.Add(a, uint32(Ut)+uint32(_consts[104])))
	a2Z = *(*int32)(unsafe.Add(a, uint32(Ut)+uint32(_consts[138])))
	a20 = m.Env.PyDict_SetItem(m, bL, a2Y, a2Z)
	a = m.M
	if a20 < Us {
		gc = Us
		goto F
	}
	Uu = 0
	Uv = m.G1
	a21 = *(*int32)(unsafe.Add(a, uint32(Uv)+uint32(_consts[105])))
	a22 = *(*int32)(unsafe.Add(a, uint32(Uv)+uint32(_consts[138])))
	a23 = m.Env.PyDict_SetItem(m, bL, a21, a22)
	a = m.M
	if a23 < Uu {
		gc = Uu
		goto F
	}
	Uw = 0
	Ux = m.G1
	a24 = *(*int32)(unsafe.Add(a, uint32(Ux)+uint32(_consts[106])))
	a25 = *(*int32)(unsafe.Add(a, uint32(Ux)+uint32(_consts[138])))
	a26 = m.Env.PyDict_SetItem(m, bL, a24, a25)
	a = m.M
	if a26 < Uw {
		gc = Uw
		goto F
	}
	Uy = 0
	Uz = m.G1
	a27 = *(*int32)(unsafe.Add(a, uint32(Uz)+uint32(_consts[107])))
	a28 = *(*int32)(unsafe.Add(a, uint32(Uz)+uint32(_consts[138])))
	a29 = m.Env.PyDict_SetItem(m, bL, a27, a28)
	a = m.M
	if a29 < Uy {
		gc = Uy
		goto F
	}
	UA = 0
	UB = m.G1
	a3a = *(*int32)(unsafe.Add(a, uint32(UB)+uint32(_consts[135])))
	a3b = *(*int32)(unsafe.Add(a, uint32(UB)+uint32(_consts[108])))
	a3c = m.Env.PyDict_SetItem(m, bL, a3a, a3b)
	a = m.M
	if a3c < UA {
		gc = UA
		goto F
	}
	UC = 0
	UD = m.G1
	a3d = *(*int32)(unsafe.Add(a, uint32(UD)+uint32(_consts[96])))
	a3e = *(*int32)(unsafe.Add(a, uint32(UD)+uint32(_consts[139])))
	a3f = m.Env.PyDict_SetItem(m, bL, a3d, a3e)
	a = m.M
	if a3f < UC {
		gc = UC
		goto F
	}
	zD = 0
	td = m.G1
	a3g = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[140])))
	a3h = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[91])))
	a3i = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[1])))
	a3j = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[141])))
	eu = Fn9616(m, td+907632, zD, a3g, zD, a3h, a3i, a3j)
	a = m.M
	if eu == zD {
		gc = zD
		goto F
	}
	a3k = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eu)+68)) = bK
	UE = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < UE {
		goto vJ
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = UE + 1
vJ:
	*(*int32)(unsafe.Add(a, uint32(eu)+76)) = bL
	UF = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < UF {
		goto vK
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = UF + 1
vK:
	UG = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < UG {
		goto i5
	}
	UH = UG + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = UH
	if UH != 0 {
		goto i5
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
i5:
	UI = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < UI {
		goto i6
	}
	UJ = UI + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = UJ
	if UJ != 0 {
		goto i6
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
i6:
	UK = 0
	UL = m.G1
	a3l = *(*int32)(unsafe.Add(a, uint32(UL)+uint32(_consts[1])))
	a3m = *(*int32)(unsafe.Add(a, uint32(UL)+uint32(_consts[140])))
	a3n = m.Env.PyDict_SetItem(m, a3l, a3m, eu)
	a = m.M
	if !(UK <= a3n) {
		C2 = az
		C3 = UK
		C4 = 417
		C5 = eu
		goto aC
	}
	UM = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < UM {
		goto i7
	}
	UN = UM + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = UN
	if UN != 0 {
		goto i7
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
i7:
	zE = 0
	zF = 506
	a3o = m.G1
	a3p = *(*int32)(unsafe.Add(a, uint32(a3o)+uint32(_consts[41])))
	dl = Fn9611(m, a3p)
	a = m.M
	if dl == zE {
		a5 = az
		a6 = zF
		a7 = zE
		goto j
	}
	a3q = m.G1
	a3r = *(*int32)(unsafe.Add(a, uint32(a3q)+uint32(_consts[51])))
	gE = Fn9611(m, a3r)
	a = m.M
	if gE == 0 {
		CV = zF
		CW = dl
		CX = zE
		goto aD
	}
	a3s = m.G1
	UO = *(*int32)(unsafe.Add(a, uint32(a3s)+uint32(_consts[113])))
	a3t = *(*int32)(unsafe.Add(a, uint32(gE)+4))
	UP = *(*int32)(unsafe.Add(a, uint32(a3t)+72))
	if UP == 0 {
		goto vL
	}
	a3u = m.T0[UP].(func(*base.Module, int32, int32) int32)(m, gE, UO)
	a = m.M
	nl = a3u
vM:
	if nl != 0 {
		goto vN
	}
	zG = 0
	p = zG
	n = b
	w = az
	q = zG
	x = zF
	r = zG
	s = dl
	t = zG
	u = zE
	v = gE
	goto b
vL:
	a3v = m.Env.PyObject_GetAttr(m, gE, UO)
	a = m.M
	nl = a3v
	goto vM
vN:
	UQ = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < UQ {
		goto i8
	}
	UR = UQ + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = UR
	if UR != 0 {
		goto i8
	}
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
i8:
	US = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = US
	a3w = m.G1
	a3x = *(*int32)(unsafe.Add(a, uint32(a3w)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3x
	nm = Fn9612(m, nl, b+68, -2147483647)
	a = m.M
	UT = *(*int32)(unsafe.Add(a, uint32(nl)))
	if 1073741823 < UT {
		goto i9
	}
	UU = UT + -1
	*(*int32)(unsafe.Add(a, uint32(nl))) = UU
	if UU != 0 {
		goto i9
	}
	m.Env.X_Py_Dealloc(m, nl)
	a = m.M
i9:
	if nm == 0 {
		CV = zF
		CW = dl
		CX = US
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nm
	a3y = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3y
	nn = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if nn == 0 {
		it = nm
		iu = dl
		iv = 0
		iw = 506
		goto Q
	}
	UV = *(*int32)(unsafe.Add(a, uint32(nm)))
	if 1073741823 < UV {
		goto ja
	}
	UW = UV + -1
	*(*int32)(unsafe.Add(a, uint32(nm))) = UW
	if UW != 0 {
		goto ja
	}
	m.Env.X_Py_Dealloc(m, nm)
	a = m.M
ja:
	no = Fn9618(m, dl, nn)
	a = m.M
	if no == 0 {
		Lq = 0
		Lr = dl
		Ls = nn
		Lt = 506
		goto bR
	}
	UX = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < UX {
		goto jb
	}
	UY = UX + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = UY
	if UY != 0 {
		goto jb
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
jb:
	UZ = *(*int32)(unsafe.Add(a, uint32(nn)))
	if 1073741823 < UZ {
		goto jc
	}
	U0 = UZ + -1
	*(*int32)(unsafe.Add(a, uint32(nn))) = U0
	if U0 != 0 {
		goto jc
	}
	m.Env.X_Py_Dealloc(m, nn)
	a = m.M
jc:
	U1 = 0
	U2 = m.G1
	a3z = *(*int32)(unsafe.Add(a, uint32(U2)+uint32(_consts[1])))
	a3A = *(*int32)(unsafe.Add(a, uint32(U2)+uint32(_consts[142])))
	a3B = m.Env.PyDict_SetItem(m, a3z, a3A, no)
	a = m.M
	if !(U1 <= a3B) {
		it = no
		iu = 0
		iv = U1
		iw = 506
		goto Q
	}
	U3 = *(*int32)(unsafe.Add(a, uint32(no)))
	if 1073741823 < U3 {
		goto jd
	}
	U4 = U3 + -1
	*(*int32)(unsafe.Add(a, uint32(no))) = U4
	if U4 != 0 {
		goto jd
	}
	m.Env.X_Py_Dealloc(m, no)
	a = m.M
jd:
	a3C = m.G1
	a3D = *(*int32)(unsafe.Add(a, uint32(a3C)+uint32(_consts[41])))
	ev = Fn9611(m, a3D)
	a = m.M
	if ev == 0 {
		U5 = 0
		at = U5
		au = az
		av = U5
		aw = 537
		goto e
	}
	a3E = m.G1
	a3F = *(*int32)(unsafe.Add(a, uint32(a3E)+uint32(_consts[51])))
	gF = Fn9611(m, a3F)
	a = m.M
	if gF == 0 {
		U6 = 0
		it = ev
		iu = U6
		iv = U6
		iw = 537
		goto Q
	}
	a3G = m.G1
	U7 = *(*int32)(unsafe.Add(a, uint32(a3G)+uint32(_consts[116])))
	a3H = *(*int32)(unsafe.Add(a, uint32(gF)+4))
	U8 = *(*int32)(unsafe.Add(a, uint32(a3H)+72))
	if U8 == 0 {
		goto vO
	}
	a3I = m.T0[U8].(func(*base.Module, int32, int32) int32)(m, gF, U7)
	a = m.M
	np = a3I
vP:
	if np != 0 {
		goto vQ
	}
	be = ev
	bf = gF
	bg = 537
	bh = 0
	goto k
vO:
	a3J = m.Env.PyObject_GetAttr(m, gF, U7)
	a = m.M
	np = a3J
	goto vP
vQ:
	U9 = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < U9 {
		goto je
	}
	Va = U9 + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = Va
	if Va != 0 {
		goto je
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
je:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	a3K = m.G1
	a3L = *(*int32)(unsafe.Add(a, uint32(a3K)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3L
	nq = Fn9612(m, np, b+68, -2147483647)
	a = m.M
	Vb = *(*int32)(unsafe.Add(a, uint32(np)))
	if 1073741823 < Vb {
		goto jf
	}
	Vc = Vb + -1
	*(*int32)(unsafe.Add(a, uint32(np))) = Vc
	if Vc != 0 {
		goto jf
	}
	m.Env.X_Py_Dealloc(m, np)
	a = m.M
jf:
	if nq == 0 {
		aRw = 0
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nq
	a3M = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3M
	nr = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if nr == 0 {
		aRw = nq
		goto e4
	}
	Vd = *(*int32)(unsafe.Add(a, uint32(nq)))
	if 1073741823 < Vd {
		goto jg
	}
	Ve = Vd + -1
	*(*int32)(unsafe.Add(a, uint32(nq))) = Ve
	if Ve != 0 {
		goto jg
	}
	m.Env.X_Py_Dealloc(m, nq)
	a = m.M
jg:
	ns = Fn9618(m, ev, nr)
	a = m.M
	if ns == 0 {
		nt = 0
		c = ev
		d = b
		e = nt
		f = nt
		g = 537
		h = nr
		i = nt
		j = nt
		k = nt
		l = nt
		goto a
	}
	Vf = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < Vf {
		goto jh
	}
	Vg = Vf + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = Vg
	if Vg != 0 {
		goto jh
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
jh:
	Vh = *(*int32)(unsafe.Add(a, uint32(nr)))
	if 1073741823 < Vh {
		goto ji
	}
	Vi = Vh + -1
	*(*int32)(unsafe.Add(a, uint32(nr))) = Vi
	if Vi != 0 {
		goto ji
	}
	m.Env.X_Py_Dealloc(m, nr)
	a = m.M
ji:
	Vj = 0
	Vk = m.G1
	a3N = *(*int32)(unsafe.Add(a, uint32(Vk)+uint32(_consts[1])))
	a3O = *(*int32)(unsafe.Add(a, uint32(Vk)+uint32(_consts[143])))
	a3P = m.Env.PyDict_SetItem(m, a3N, a3O, ns)
	a = m.M
	if !(Vj <= a3P) {
		bV = Vj
		bW = ns
		bX = 537
		goto n
	}
	Vl = *(*int32)(unsafe.Add(a, uint32(ns)))
	if 1073741823 < Vl {
		goto jj
	}
	Vm = Vl + -1
	*(*int32)(unsafe.Add(a, uint32(ns))) = Vm
	if Vm != 0 {
		goto jj
	}
	m.Env.X_Py_Dealloc(m, ns)
	a = m.M
jj:
	a3Q = m.G1
	a3R = *(*int32)(unsafe.Add(a, uint32(a3Q)+uint32(_consts[41])))
	ew = Fn9611(m, a3R)
	a = m.M
	if ew == 0 {
		Vn = 0
		at = Vn
		au = az
		av = Vn
		aw = 568
		goto e
	}
	Ey = 0
	a3S = m.G1
	a3T = *(*int32)(unsafe.Add(a, uint32(a3S)+uint32(_consts[51])))
	gG = Fn9611(m, a3T)
	a = m.M
	if gG == Ey {
		aRv = Ey
		goto e5
	}
	a3U = m.G1
	Vo = *(*int32)(unsafe.Add(a, uint32(a3U)+uint32(_consts[128])))
	a3V = *(*int32)(unsafe.Add(a, uint32(gG)+4))
	Vp = *(*int32)(unsafe.Add(a, uint32(a3V)+72))
	if Vp == 0 {
		goto vR
	}
	a3W = m.T0[Vp].(func(*base.Module, int32, int32) int32)(m, gG, Vo)
	a = m.M
	nu = a3W
vS:
	if nu != 0 {
		goto vT
	}
	te = 0
	Q = b
	R = Ey
	S = gG
	N = ew
	T = 568
	U = te
	V = te
	W = te
	X = te
	Y = te
	goto d
vR:
	a3X = m.Env.PyObject_GetAttr(m, gG, Vo)
	a = m.M
	nu = a3X
	goto vS
vT:
	Vq = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < Vq {
		goto jk
	}
	Vr = Vq + -1
	*(*int32)(unsafe.Add(a, uint32(gG))) = Vr
	if Vr != 0 {
		goto jk
	}
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
jk:
	Ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ez
	a3Y = m.G1
	a3Z = *(*int32)(unsafe.Add(a, uint32(a3Y)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3Z
	nv = Fn9612(m, nu, b+68, -2147483647)
	a = m.M
	Vs = *(*int32)(unsafe.Add(a, uint32(nu)))
	if 1073741823 < Vs {
		goto jl
	}
	Vt = Vs + -1
	*(*int32)(unsafe.Add(a, uint32(nu))) = Vt
	if Vt != 0 {
		goto jl
	}
	m.Env.X_Py_Dealloc(m, nu)
	a = m.M
jl:
	if nv == 0 {
		aRv = Ez
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nv
	a30 = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a30
	nw = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if nw == 0 {
		tf = 0
		Q = b
		R = Ez
		S = tf
		N = ew
		T = 568
		U = nv
		V = tf
		W = tf
		X = tf
		Y = tf
		goto d
	}
	Vu = *(*int32)(unsafe.Add(a, uint32(nv)))
	if 1073741823 < Vu {
		goto jm
	}
	Vv = Vu + -1
	*(*int32)(unsafe.Add(a, uint32(nv))) = Vv
	if Vv != 0 {
		goto jm
	}
	m.Env.X_Py_Dealloc(m, nv)
	a = m.M
jm:
	nx = Fn9618(m, ew, nw)
	a = m.M
	if nx == 0 {
		Da = 0
		Db = nw
		Dc = ew
		Dd = 568
		goto aA
	}
	Vw = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < Vw {
		goto jn
	}
	Vx = Vw + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = Vx
	if Vx != 0 {
		goto jn
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
jn:
	Vy = *(*int32)(unsafe.Add(a, uint32(nw)))
	if 1073741823 < Vy {
		goto jo
	}
	Vz = Vy + -1
	*(*int32)(unsafe.Add(a, uint32(nw))) = Vz
	if Vz != 0 {
		goto jo
	}
	m.Env.X_Py_Dealloc(m, nw)
	a = m.M
jo:
	VA = 0
	VB = m.G1
	a31 = *(*int32)(unsafe.Add(a, uint32(VB)+uint32(_consts[1])))
	a32 = *(*int32)(unsafe.Add(a, uint32(VB)+uint32(_consts[144])))
	a33 = m.Env.PyDict_SetItem(m, a31, a32, nx)
	a = m.M
	if !(VA <= a33) {
		sD = az
		sE = VA
		sF = 568
		sG = nx
		goto X
	}
	VC = *(*int32)(unsafe.Add(a, uint32(nx)))
	if 1073741823 < VC {
		goto jp
	}
	VD = VC + -1
	*(*int32)(unsafe.Add(a, uint32(nx))) = VD
	if VD != 0 {
		goto jp
	}
	m.Env.X_Py_Dealloc(m, nx)
	a = m.M
jp:
	EA = 0
	VE = 599
	a34 = m.G1
	a35 = *(*int32)(unsafe.Add(a, uint32(a34)+uint32(_consts[41])))
	dm = Fn9611(m, a35)
	a = m.M
	if dm == EA {
		a5 = az
		a6 = VE
		a7 = EA
		goto j
	}
	a36 = m.G1
	a37 = *(*int32)(unsafe.Add(a, uint32(a36)+uint32(_consts[51])))
	gH = Fn9611(m, a37)
	a = m.M
	if gH == 0 {
		LP = az
		LQ = VE
		LR = EA
		LS = dm
		goto bM
	}
	a38 = m.G1
	VF = *(*int32)(unsafe.Add(a, uint32(a38)+uint32(_consts[130])))
	a39 = *(*int32)(unsafe.Add(a, uint32(gH)+4))
	VG = *(*int32)(unsafe.Add(a, uint32(a39)+72))
	if VG == 0 {
		goto vU
	}
	a4a = m.T0[VG].(func(*base.Module, int32, int32) int32)(m, gH, VF)
	a = m.M
	ny = a4a
vV:
	if ny != 0 {
		goto vW
	}
	Gq = gH
	Gr = 0
	Gs = 599
	Gt = dm
	goto it
vU:
	a4b = m.Env.PyObject_GetAttr(m, gH, VF)
	a = m.M
	ny = a4b
	goto vV
vW:
	VH = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < VH {
		goto jq
	}
	VI = VH + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = VI
	if VI != 0 {
		goto jq
	}
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
jq:
	VJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = VJ
	a4c = m.G1
	a4d = *(*int32)(unsafe.Add(a, uint32(a4c)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4d
	nz = Fn9612(m, ny, b+68, -2147483647)
	a = m.M
	VK = *(*int32)(unsafe.Add(a, uint32(ny)))
	if 1073741823 < VK {
		goto jr
	}
	VL = VK + -1
	*(*int32)(unsafe.Add(a, uint32(ny))) = VL
	if VL != 0 {
		goto jr
	}
	m.Env.X_Py_Dealloc(m, ny)
	a = m.M
jr:
	if nz == 0 {
		sD = az
		sE = VJ
		sF = 599
		sG = dm
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nz
	a4e = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4e
	nA = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if nA == 0 {
		aSo = nz
		aSp = 599
		aSq = dm
		goto eQ
	}
	VM = *(*int32)(unsafe.Add(a, uint32(nz)))
	if 1073741823 < VM {
		goto js
	}
	VN = VM + -1
	*(*int32)(unsafe.Add(a, uint32(nz))) = VN
	if VN != 0 {
		goto js
	}
	m.Env.X_Py_Dealloc(m, nz)
	a = m.M
js:
	nB = Fn9618(m, dm, nA)
	a = m.M
	if nB == 0 {
		LJ = az
		LK = 0
		LL = 599
		LM = nA
		LN = dm
		goto bN
	}
	VO = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < VO {
		goto jt
	}
	VP = VO + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = VP
	if VP != 0 {
		goto jt
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
jt:
	VQ = *(*int32)(unsafe.Add(a, uint32(nA)))
	if 1073741823 < VQ {
		goto ju
	}
	VR = VQ + -1
	*(*int32)(unsafe.Add(a, uint32(nA))) = VR
	if VR != 0 {
		goto ju
	}
	m.Env.X_Py_Dealloc(m, nA)
	a = m.M
ju:
	VS = 0
	VT = m.G1
	a4f = *(*int32)(unsafe.Add(a, uint32(VT)+uint32(_consts[1])))
	a4g = *(*int32)(unsafe.Add(a, uint32(VT)+uint32(_consts[145])))
	a4h = m.Env.PyDict_SetItem(m, a4f, a4g, nB)
	a = m.M
	if !(VS <= a4h) {
		cE = VS
		cF = nB
		cG = 599
		goto v
	}
	VU = *(*int32)(unsafe.Add(a, uint32(nB)))
	if 1073741823 < VU {
		goto jv
	}
	VV = VU + -1
	*(*int32)(unsafe.Add(a, uint32(nB))) = VV
	if VV != 0 {
		goto jv
	}
	m.Env.X_Py_Dealloc(m, nB)
	a = m.M
jv:
	a4i = m.G1
	a4j = *(*int32)(unsafe.Add(a, uint32(a4i)+uint32(_consts[41])))
	ex = Fn9611(m, a4j)
	a = m.M
	if ex == 0 {
		VW = 0
		at = VW
		au = az
		av = VW
		aw = 630
		goto e
	}
	zH = 630
	a4k = m.G1
	a4l = *(*int32)(unsafe.Add(a, uint32(a4k)+uint32(_consts[90])))
	tg = Fn9611(m, a4l)
	a = m.M
	if tg == 0 {
		cE = 0
		cF = ex
		cG = zH
		goto v
	}
	a4m = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4m
	zI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = zI
	nC = Fn9612(m, tg, b+68, -2147483647)
	a = m.M
	VX = *(*int32)(unsafe.Add(a, uint32(tg)))
	if 1073741823 < VX {
		goto jw
	}
	VY = VX + -1
	*(*int32)(unsafe.Add(a, uint32(tg))) = VY
	if VY != 0 {
		goto jw
	}
	m.Env.X_Py_Dealloc(m, tg)
	a = m.M
jw:
	if nC == 0 {
		sy = 0
		sz = ex
		sA = zI
		sB = zH
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nC
	a4n = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4n
	nD = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if nD == 0 {
		Lw = 0
		Lx = ex
		Ly = zI
		Lz = zH
		LA = nC
		goto bP
	}
	VZ = *(*int32)(unsafe.Add(a, uint32(nC)))
	if 1073741823 < VZ {
		goto jx
	}
	V0 = VZ + -1
	*(*int32)(unsafe.Add(a, uint32(nC))) = V0
	if V0 != 0 {
		goto jx
	}
	m.Env.X_Py_Dealloc(m, nC)
	a = m.M
jx:
	nE = Fn9618(m, ex, nD)
	a = m.M
	if nE == 0 {
		nF = 0
		D = nF
		E = nF
		A = ex
		F = zI
		G = nD
		H = zH
		I = nF
		J = nF
		K = nF
		L = nF
		goto c
	}
	V1 = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < V1 {
		goto jy
	}
	V2 = V1 + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = V2
	if V2 != 0 {
		goto jy
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
jy:
	V3 = *(*int32)(unsafe.Add(a, uint32(nD)))
	if 1073741823 < V3 {
		goto jz
	}
	V4 = V3 + -1
	*(*int32)(unsafe.Add(a, uint32(nD))) = V4
	if V4 != 0 {
		goto jz
	}
	m.Env.X_Py_Dealloc(m, nD)
	a = m.M
jz:
	V5 = 0
	V6 = m.G1
	a4o = *(*int32)(unsafe.Add(a, uint32(V6)+uint32(_consts[1])))
	a4p = *(*int32)(unsafe.Add(a, uint32(V6)+uint32(_consts[146])))
	a4q = m.Env.PyDict_SetItem(m, a4o, a4p, nE)
	a = m.M
	if !(V5 <= a4q) {
		C2 = az
		C3 = V5
		C4 = 630
		C5 = nE
		goto aC
	}
	V7 = *(*int32)(unsafe.Add(a, uint32(nE)))
	if 1073741823 < V7 {
		goto jA
	}
	V8 = V7 + -1
	*(*int32)(unsafe.Add(a, uint32(nE))) = V8
	if V8 != 0 {
		goto jA
	}
	m.Env.X_Py_Dealloc(m, nE)
	a = m.M
jA:
	EB = 0
	EC = 650
	a4r = m.G1
	a4s = *(*int32)(unsafe.Add(a, uint32(a4r)+uint32(_consts[41])))
	ey = Fn9611(m, a4s)
	a = m.M
	if ey == EB {
		a5 = az
		a6 = EC
		a7 = EB
		goto j
	}
	a4t = m.G1
	a4u = *(*int32)(unsafe.Add(a, uint32(a4t)+uint32(_consts[133])))
	th = Fn9611(m, a4u)
	a = m.M
	if th == 0 {
		CV = EC
		CW = ey
		CX = EB
		goto aD
	}
	a4v = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4v
	V9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V9
	nG = Fn9612(m, th, b+68, -2147483647)
	a = m.M
	Wa = *(*int32)(unsafe.Add(a, uint32(th)))
	if 1073741823 < Wa {
		goto jB
	}
	Wb = Wa + -1
	*(*int32)(unsafe.Add(a, uint32(th))) = Wb
	if Wb != 0 {
		goto jB
	}
	m.Env.X_Py_Dealloc(m, th)
	a = m.M
jB:
	if nG == 0 {
		CV = EC
		CW = ey
		CX = V9
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nG
	a4w = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4w
	nH = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if nH == 0 {
		Lq = 0
		Lr = ey
		Ls = nG
		Lt = 650
		goto bR
	}
	Wc = *(*int32)(unsafe.Add(a, uint32(nG)))
	if 1073741823 < Wc {
		goto jC
	}
	Wd = Wc + -1
	*(*int32)(unsafe.Add(a, uint32(nG))) = Wd
	if Wd != 0 {
		goto jC
	}
	m.Env.X_Py_Dealloc(m, nG)
	a = m.M
jC:
	nI = Fn9618(m, ey, nH)
	a = m.M
	if nI == 0 {
		LJ = az
		LK = 0
		LL = 650
		LM = ey
		LN = nH
		goto bN
	}
	We = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < We {
		goto jD
	}
	Wf = We + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = Wf
	if Wf != 0 {
		goto jD
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
jD:
	Wg = *(*int32)(unsafe.Add(a, uint32(nH)))
	if 1073741823 < Wg {
		goto jE
	}
	Wh = Wg + -1
	*(*int32)(unsafe.Add(a, uint32(nH))) = Wh
	if Wh != 0 {
		goto jE
	}
	m.Env.X_Py_Dealloc(m, nH)
	a = m.M
jE:
	Wi = 0
	Wj = m.G1
	a4x = *(*int32)(unsafe.Add(a, uint32(Wj)+uint32(_consts[1])))
	a4y = *(*int32)(unsafe.Add(a, uint32(Wj)+uint32(_consts[147])))
	a4z = m.Env.PyDict_SetItem(m, a4x, a4y, nI)
	a = m.M
	if !(Wi <= a4z) {
		bV = Wi
		bW = nI
		bX = 650
		goto n
	}
	Wk = *(*int32)(unsafe.Add(a, uint32(nI)))
	if 1073741823 < Wk {
		goto jF
	}
	Wl = Wk + -1
	*(*int32)(unsafe.Add(a, uint32(nI))) = Wl
	if Wl != 0 {
		goto jF
	}
	m.Env.X_Py_Dealloc(m, nI)
	a = m.M
jF:
	cH = m.Env.PyDict_New(m)
	a = m.M
	if cH == 0 {
		Wm = 0
		at = Wm
		au = az
		av = Wm
		aw = 669
		goto e
	}
	Wn = 0
	a4A = m.G1
	a4B = *(*int32)(unsafe.Add(a, uint32(a4A)+uint32(_consts[119])))
	a4C = m.G5
	a4D = m.Env.PyDict_SetItem(m, cH, a4B, a4C)
	a = m.M
	if a4D < Wn {
		CU = Wn
		goto aE
	}
	Wo = 0
	a4E = m.G1
	a4F = *(*int32)(unsafe.Add(a, uint32(a4E)+uint32(_consts[121])))
	a4G = m.G5
	a4H = m.Env.PyDict_SetItem(m, cH, a4F, a4G)
	a = m.M
	if a4H < Wo {
		CU = Wo
		goto aE
	}
	ED = 0
	a4I = m.G1
	a4J = *(*int32)(unsafe.Add(a, uint32(a4I)+uint32(_consts[93])))
	a4K = m.G5
	a4L = m.Env.PyDict_SetItem(m, cH, a4J, a4K)
	a = m.M
	if a4L < ED {
		CU = ED
		goto aE
	}
	ct = m.Env.PyDict_New(m)
	a = m.M
	if ct == 0 {
		CU = ED
		goto aE
	}
	Wp = 0
	Wq = m.G1
	a4M = *(*int32)(unsafe.Add(a, uint32(Wq)+uint32(_consts[119])))
	a4N = *(*int32)(unsafe.Add(a, uint32(Wq)+uint32(_consts[109])))
	a4O = m.Env.PyDict_SetItem(m, ct, a4M, a4N)
	a = m.M
	if a4O < Wp {
		CS = Wp
		goto aF
	}
	Wr = 0
	Ws = m.G1
	a4P = *(*int32)(unsafe.Add(a, uint32(Ws)+uint32(_consts[121])))
	a4Q = *(*int32)(unsafe.Add(a, uint32(Ws)+uint32(_consts[109])))
	a4R = m.Env.PyDict_SetItem(m, ct, a4P, a4Q)
	a = m.M
	if a4R < Wr {
		CS = Wr
		goto aF
	}
	Wt = 0
	Wu = m.G1
	a4S = *(*int32)(unsafe.Add(a, uint32(Wu)+uint32(_consts[93])))
	a4T = *(*int32)(unsafe.Add(a, uint32(Wu)+uint32(_consts[108])))
	a4U = m.Env.PyDict_SetItem(m, ct, a4S, a4T)
	a = m.M
	if a4U < Wt {
		CS = Wt
		goto aF
	}
	Wv = 0
	Ww = m.G1
	a4V = *(*int32)(unsafe.Add(a, uint32(Ww)+uint32(_consts[96])))
	a4W = *(*int32)(unsafe.Add(a, uint32(Ww)+uint32(_consts[148])))
	a4X = m.Env.PyDict_SetItem(m, ct, a4V, a4W)
	a = m.M
	if a4X < Wv {
		CS = Wv
		goto aF
	}
	ti = m.G1
	Wx = 0
	a4Y = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[149])))
	a4Z = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[91])))
	a40 = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[1])))
	a41 = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[150])))
	ez = Fn9616(m, ti+907648, Wx, a4Y, Wx, a4Z, a40, a41)
	a = m.M
	if ez == 0 {
		aRm = 0
		aRn = 669
		goto e7
	}
	a42 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ez)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ez)+68)) = cH
	Wy = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < Wy {
		goto vX
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = Wy + 1
vX:
	*(*int32)(unsafe.Add(a, uint32(ez)+76)) = ct
	Wz = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < Wz {
		goto vY
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = Wz + 1
vY:
	WA = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < WA {
		goto jG
	}
	WB = WA + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = WB
	if WB != 0 {
		goto jG
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
jG:
	WC = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < WC {
		goto jH
	}
	WD = WC + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = WD
	if WD != 0 {
		goto jH
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
jH:
	WE = 0
	WF = m.G1
	a43 = *(*int32)(unsafe.Add(a, uint32(WF)+uint32(_consts[1])))
	a44 = *(*int32)(unsafe.Add(a, uint32(WF)+uint32(_consts[149])))
	a45 = m.Env.PyDict_SetItem(m, a43, a44, ez)
	a = m.M
	if !(WE <= a45) {
		C2 = az
		C3 = WE
		C4 = 669
		C5 = ez
		goto aC
	}
	WG = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < WG {
		goto jI
	}
	WH = WG + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = WH
	if WH != 0 {
		goto jI
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
jI:
	tj = 0
	zJ = 692
	a46 = m.G1
	a47 = *(*int32)(unsafe.Add(a, uint32(a46)+uint32(_consts[41])))
	eA = Fn9611(m, a47)
	a = m.M
	if eA == tj {
		a5 = az
		a6 = zJ
		a7 = tj
		goto j
	}
	a48 = m.G1
	a49 = *(*int32)(unsafe.Add(a, uint32(a48)+uint32(_consts[90])))
	tk = Fn9611(m, a49)
	a = m.M
	if tk == 0 {
		el = az
		em = zJ
		en = tj
		eo = eA
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	nJ = Fn9612(m, tk, b+68, -2147483648)
	a = m.M
	WI = *(*int32)(unsafe.Add(a, uint32(tk)))
	if 1073741823 < WI {
		goto jJ
	}
	WJ = WI + -1
	*(*int32)(unsafe.Add(a, uint32(tk))) = WJ
	if WJ != 0 {
		goto jJ
	}
	m.Env.X_Py_Dealloc(m, tk)
	a = m.M
jJ:
	if nJ == 0 {
		el = az
		em = zJ
		en = tj
		eo = eA
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nJ
	a5a = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5a
	nK = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if nK == 0 {
		zK = 0
		p = zK
		n = b
		w = az
		q = zK
		x = zJ
		r = zK
		s = eA
		t = zK
		u = tj
		v = nJ
		goto b
	}
	WK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	if 1073741823 < WK {
		goto jK
	}
	WL = WK + -1
	*(*int32)(unsafe.Add(a, uint32(nJ))) = WL
	if WL != 0 {
		goto jK
	}
	m.Env.X_Py_Dealloc(m, nJ)
	a = m.M
jK:
	nL = Fn9618(m, eA, nK)
	a = m.M
	if nL == 0 {
		LD = 0
		LE = nK
		LF = 692
		LG = eA
		goto bO
	}
	WM = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < WM {
		goto jL
	}
	WN = WM + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = WN
	if WN != 0 {
		goto jL
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
jL:
	WO = *(*int32)(unsafe.Add(a, uint32(nK)))
	if 1073741823 < WO {
		goto jM
	}
	WP = WO + -1
	*(*int32)(unsafe.Add(a, uint32(nK))) = WP
	if WP != 0 {
		goto jM
	}
	m.Env.X_Py_Dealloc(m, nK)
	a = m.M
jM:
	WQ = 0
	WR = m.G1
	a5b = *(*int32)(unsafe.Add(a, uint32(WR)+uint32(_consts[1])))
	a5c = *(*int32)(unsafe.Add(a, uint32(WR)+uint32(_consts[151])))
	a5d = m.Env.PyDict_SetItem(m, a5b, a5c, nL)
	a = m.M
	if !(WQ <= a5d) {
		sD = az
		sE = WQ
		sF = 692
		sG = nL
		goto X
	}
	WS = *(*int32)(unsafe.Add(a, uint32(nL)))
	if 1073741823 < WS {
		goto jN
	}
	WT = WS + -1
	*(*int32)(unsafe.Add(a, uint32(nL))) = WT
	if WT != 0 {
		goto jN
	}
	m.Env.X_Py_Dealloc(m, nL)
	a = m.M
jN:
	EE = 0
	WU = 700
	a5e = m.G1
	a5f = *(*int32)(unsafe.Add(a, uint32(a5e)+uint32(_consts[51])))
	gI = Fn9611(m, a5f)
	a = m.M
	if gI == EE {
		a5 = az
		a6 = WU
		a7 = EE
		goto j
	}
	a5g = m.G1
	WV = *(*int32)(unsafe.Add(a, uint32(a5g)+uint32(_consts[152])))
	a5h = *(*int32)(unsafe.Add(a, uint32(gI)+4))
	WW = *(*int32)(unsafe.Add(a, uint32(a5h)+72))
	if WW == 0 {
		goto vZ
	}
	a5i = m.T0[WW].(func(*base.Module, int32, int32) int32)(m, gI, WV)
	a = m.M
	i0 = a5i
v0:
	if i0 != 0 {
		goto v1
	}
	tl = 0
	p = tl
	n = b
	w = az
	q = tl
	x = WU
	r = tl
	s = tl
	t = tl
	u = EE
	v = gI
	goto b
vZ:
	a5j = m.Env.PyObject_GetAttr(m, gI, WV)
	a = m.M
	i0 = a5j
	goto v0
v1:
	WX = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < WX {
		goto jO
	}
	WY = WX + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = WY
	if WY != 0 {
		goto jO
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
jO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i0
	WZ = 0
	bm = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if bm == 0 {
		sy = 0
		sz = i0
		sA = WZ
		sB = 700
		goto Y
	}
	W0 = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < W0 {
		goto jP
	}
	W1 = W0 + -1
	*(*int32)(unsafe.Add(a, uint32(i0))) = W1
	if W1 != 0 {
		goto jP
	}
	m.Env.X_Py_Dealloc(m, i0)
	a = m.M
jP:
	W2 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < W2 {
		goto v2
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = W2 + 1
v2:
	ap = Fn9613(m, bm)
	a = m.M
	if ap == 0 {
		zL = 0
		aV = zL
		aW = zL
		aX = bm
		aY = WZ
		aZ = 700
		a0 = bm
		a1 = zL
		a2 = zL
		goto i
	}
	W3 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < W3 {
		goto jQ
	}
	W4 = W3 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = W4
	if W4 != 0 {
		goto jQ
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
jQ:
	O = 1
	ax = Fn9614(m, ap)
	a = m.M
	if ax == 0 {
		EF = 0
		aRe = EF
		aRf = O
		aRg = EF
		aRh = 700
		aRi = EF
		aRj = bm
		aRk = ap
		goto e8
	}
	EG = m.G1
	W5 = *(*int32)(unsafe.Add(a, uint32(EG)+uint32(_consts[153])))
	a5k = *(*int32)(unsafe.Add(a, uint32(EG)+uint32(_consts[91])))
	a5l = *(*int32)(unsafe.Add(a, uint32(EG)+uint32(_consts[154])))
	B = Fn9615(m, ax, ap, W5, W5, a5k, a5l)
	a = m.M
	if B == 0 {
		zM = 0
		lU = zM
		lV = zM
		lW = ax
		lX = 700
		lY = bm
		lZ = zM
		l1 = zM
		l2 = ap
		goto S
	}
	if ap == bm {
		goto v3
	}
	W6 = 0
	a5m = m.G1
	a5n = m.Env.PyDict_SetItemString(m, B, a5m+96495, bm)
	a = m.M
	if !(W6 <= a5n) {
		zN = 0
		D = zN
		E = zN
		A = ax
		F = W6
		G = B
		H = 700
		I = bm
		J = zN
		K = zN
		L = ap
		goto c
	}
v3:
	W7 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < W7 {
		goto jR
	}
	W8 = W7 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = W8
	if W8 != 0 {
		goto jR
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
jR:
	bY = m.Env.PyDict_New(m)
	a = m.M
	if bY == 0 {
		W9 = 0
		cg = W9
		ch = ax
		ci = B
		cj = 700
		ck = W9
		cl = ap
		goto p
	}
	Xa = 0
	Xb = m.G1
	a5o = *(*int32)(unsafe.Add(a, uint32(Xb)+uint32(_consts[117])))
	a5p = *(*int32)(unsafe.Add(a, uint32(Xb)+uint32(_consts[108])))
	a5q = m.Env.PyDict_SetItem(m, bY, a5o, a5p)
	a = m.M
	if a5q < Xa {
		gb = Xa
		goto G
	}
	Xc = 0
	Xd = m.G1
	a5r = *(*int32)(unsafe.Add(a, uint32(Xd)+uint32(_consts[155])))
	a5s = *(*int32)(unsafe.Add(a, uint32(Xd)+uint32(_consts[108])))
	a5t = m.Env.PyDict_SetItem(m, bY, a5r, a5s)
	a = m.M
	if a5t < Xc {
		gb = Xc
		goto G
	}
	Xe = 0
	Xf = m.G1
	a5u = *(*int32)(unsafe.Add(a, uint32(Xf)+uint32(_consts[156])))
	a5v = *(*int32)(unsafe.Add(a, uint32(Xf)+uint32(_consts[108])))
	a5w = m.Env.PyDict_SetItem(m, bY, a5u, a5v)
	a = m.M
	if a5w < Xe {
		gb = Xe
		goto G
	}
	Xg = 0
	Xh = m.G1
	a5x = *(*int32)(unsafe.Add(a, uint32(Xh)+uint32(_consts[93])))
	a5y = *(*int32)(unsafe.Add(a, uint32(Xh)+uint32(_consts[108])))
	a5z = m.Env.PyDict_SetItem(m, bY, a5x, a5y)
	a = m.M
	if a5z < Xg {
		gb = Xg
		goto G
	}
	Xi = 0
	Xj = m.G1
	a5A = *(*int32)(unsafe.Add(a, uint32(Xj)+uint32(_consts[119])))
	a5B = *(*int32)(unsafe.Add(a, uint32(Xj)+uint32(_consts[109])))
	a5C = m.Env.PyDict_SetItem(m, bY, a5A, a5B)
	a = m.M
	if a5C < Xi {
		gb = Xi
		goto G
	}
	Xk = 0
	Xl = m.G1
	a5D = *(*int32)(unsafe.Add(a, uint32(Xl)+uint32(_consts[121])))
	a5E = *(*int32)(unsafe.Add(a, uint32(Xl)+uint32(_consts[109])))
	a5F = m.Env.PyDict_SetItem(m, bY, a5D, a5E)
	a = m.M
	if a5F < Xk {
		gb = Xk
		goto G
	}
	Xm = 0
	Xn = m.G1
	a5G = *(*int32)(unsafe.Add(a, uint32(Xn)+uint32(_consts[157])))
	a5H = *(*int32)(unsafe.Add(a, uint32(Xn)+uint32(_consts[158])))
	a5I = m.Env.PyDict_SetItem(m, bY, a5G, a5H)
	a = m.M
	if a5I < Xm {
		gb = Xm
		goto G
	}
	Xo = 0
	Xp = m.G1
	a5J = *(*int32)(unsafe.Add(a, uint32(Xp)+uint32(_consts[159])))
	a5K = *(*int32)(unsafe.Add(a, uint32(Xp)+uint32(_consts[108])))
	a5L = m.Env.PyDict_SetItem(m, bY, a5J, a5K)
	a = m.M
	if a5L < Xo {
		gb = Xo
		goto G
	}
	a5M = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a5N = m.G16
	a5O = m.G1
	Xq = *(*int32)(unsafe.Add(a, uint32(a5O)+uint32(_consts[95])))
	if a5M != a5N {
		goto v4
	}
	a5P = m.Env.PyDict_SetItem(m, B, Xq, bY)
	a = m.M
	Xr = a5P
v5:
	Xs = 0
	if Xr < Xs {
		gb = Xs
		goto G
	}
	Xt = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < Xt {
		goto jS
	}
	Xu = Xt + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = Xu
	if Xu != 0 {
		goto jS
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
jS:
	a5R = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a5S = m.G16
	a5T = m.G1
	Xv = *(*int32)(unsafe.Add(a, uint32(a5T)+uint32(_consts[117])))
	if a5R != a5S {
		goto v6
	}
	a5U = m.G5
	a5V = m.Env.PyDict_SetItem(m, B, Xv, a5U)
	a = m.M
	Xw = a5V
v7:
	Xx = 0
	if Xx <= Xw {
		goto v8
	}
	cg = Xx
	ch = ax
	ci = B
	cj = 727
	ck = 0
	cl = ap
	goto p
v4:
	a5Q = m.Env.PyObject_SetItem(m, B, Xq, bY)
	a = m.M
	Xr = a5Q
	goto v5
v6:
	a5W = m.G5
	a5X = m.Env.PyObject_SetItem(m, B, Xv, a5W)
	a = m.M
	Xw = a5X
	goto v7
v8:
	a5Y = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a5Z = m.G16
	a50 = m.G1
	Xy = *(*int32)(unsafe.Add(a, uint32(a50)+uint32(_consts[155])))
	if a5Y != a5Z {
		goto v9
	}
	a51 = m.G5
	a52 = m.Env.PyDict_SetItem(m, B, Xy, a51)
	a = m.M
	Xz = a52
wa:
	XA = 0
	if XA <= Xz {
		goto wb
	}
	cg = XA
	ch = ax
	ci = B
	cj = 728
	ck = 0
	cl = ap
	goto p
v9:
	a53 = m.G5
	a54 = m.Env.PyObject_SetItem(m, B, Xy, a53)
	a = m.M
	Xz = a54
	goto wa
wb:
	a55 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a56 = m.G16
	a57 = m.G1
	XB = *(*int32)(unsafe.Add(a, uint32(a57)+uint32(_consts[156])))
	if a55 != a56 {
		goto wc
	}
	a58 = m.G5
	a59 = m.Env.PyDict_SetItem(m, B, XB, a58)
	a = m.M
	XC = a59
wd:
	XD = 0
	if XD <= XC {
		goto we
	}
	cg = XD
	ch = ax
	ci = B
	cj = 729
	ck = 0
	cl = ap
	goto p
wc:
	a6a = m.G5
	a6b = m.Env.PyObject_SetItem(m, B, XB, a6a)
	a = m.M
	XC = a6b
	goto wd
we:
	a6c = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a6d = m.G16
	a6e = m.G1
	XE = *(*int32)(unsafe.Add(a, uint32(a6e)+uint32(_consts[93])))
	if a6c != a6d {
		goto wf
	}
	a6f = m.G5
	a6g = m.Env.PyDict_SetItem(m, B, XE, a6f)
	a = m.M
	XF = a6g
wg:
	XG = 0
	if XG <= XF {
		goto wh
	}
	cg = XG
	ch = ax
	ci = B
	cj = 730
	ck = 0
	cl = ap
	goto p
wf:
	a6h = m.G5
	a6i = m.Env.PyObject_SetItem(m, B, XE, a6h)
	a = m.M
	XF = a6i
	goto wg
wh:
	a6j = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a6k = m.G16
	a6l = m.G1
	XH = *(*int32)(unsafe.Add(a, uint32(a6l)+uint32(_consts[119])))
	if a6j != a6k {
		goto wi
	}
	a6m = m.G5
	a6n = m.Env.PyDict_SetItem(m, B, XH, a6m)
	a = m.M
	XI = a6n
wj:
	XJ = 0
	if XJ <= XI {
		goto wk
	}
	cg = XJ
	ch = ax
	ci = B
	cj = 731
	ck = 0
	cl = ap
	goto p
wi:
	a6o = m.G5
	a6p = m.Env.PyObject_SetItem(m, B, XH, a6o)
	a = m.M
	XI = a6p
	goto wj
wk:
	a6q = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a6r = m.G16
	a6s = m.G1
	XK = *(*int32)(unsafe.Add(a, uint32(a6s)+uint32(_consts[121])))
	if a6q != a6r {
		goto wl
	}
	a6t = m.G5
	a6u = m.Env.PyDict_SetItem(m, B, XK, a6t)
	a = m.M
	XL = a6u
wm:
	XM = 0
	if XM <= XL {
		goto wn
	}
	cg = XM
	ch = ax
	ci = B
	cj = 732
	ck = 0
	cl = ap
	goto p
wl:
	a6v = m.G5
	a6w = m.Env.PyObject_SetItem(m, B, XK, a6v)
	a = m.M
	XL = a6w
	goto wm
wn:
	a6x = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a6y = m.G16
	a6z = m.G1
	XN = *(*int32)(unsafe.Add(a, uint32(a6z)+uint32(_consts[157])))
	if a6x != a6y {
		goto wo
	}
	a6A = m.G5
	a6B = m.Env.PyDict_SetItem(m, B, XN, a6A)
	a = m.M
	XO = a6B
wp:
	XP = 0
	if XP <= XO {
		goto wq
	}
	cg = 0
	ch = ax
	ci = B
	cj = 733
	ck = XP
	cl = ap
	goto p
wo:
	a6C = m.G5
	a6D = m.Env.PyObject_SetItem(m, B, XN, a6C)
	a = m.M
	XO = a6D
	goto wp
wq:
	a6E = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a6F = m.G16
	a6G = m.G1
	XQ = *(*int32)(unsafe.Add(a, uint32(a6G)+uint32(_consts[159])))
	if a6E != a6F {
		goto wr
	}
	a6H = m.G5
	a6I = m.Env.PyDict_SetItem(m, B, XQ, a6H)
	a = m.M
	XR = a6I
ws:
	EH = 0
	if EH <= XR {
		goto wt
	}
	cg = 0
	ch = ax
	ci = B
	cj = 734
	ck = EH
	cl = ap
	goto p
wr:
	a6J = m.G5
	a6K = m.Env.PyObject_SetItem(m, B, XQ, a6J)
	a = m.M
	XR = a6K
	goto ws
wt:
	gJ = m.Env.PyDict_New(m)
	a = m.M
	if gJ == 0 {
		tm = 0
		D = tm
		E = tm
		A = ax
		F = tm
		G = B
		H = 736
		I = tm
		J = tm
		K = EH
		L = ap
		goto c
	}
	XS = 0
	XT = m.G1
	a6L = *(*int32)(unsafe.Add(a, uint32(XT)+uint32(_consts[96])))
	a6M = *(*int32)(unsafe.Add(a, uint32(XT)+uint32(_consts[160])))
	a6N = m.Env.PyDict_SetItem(m, gJ, a6L, a6M)
	a = m.M
	if a6N < XS {
		aRd = XS
		goto e9
	}
	zO = 0
	tn = m.G1
	a6O = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[161])))
	a6P = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[91])))
	a6Q = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[1])))
	a6R = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[162])))
	eB = Fn9616(m, tn+907664, zO, a6O, zO, a6P, a6Q, a6R)
	a = m.M
	if eB == zO {
		aRd = zO
		goto e9
	}
	a6S = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eB)+76)) = gJ
	to = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < to {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(gJ))) = to + 1
	if to == 1073741823 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(gJ))) = to
	if to != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
cJ:
	a6T = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a6U = m.G16
	a6V = m.G1
	XU = *(*int32)(unsafe.Add(a, uint32(a6V)+uint32(_consts[163])))
	if a6T != a6U {
		goto wu
	}
	a6W = m.Env.PyDict_SetItem(m, B, XU, eB)
	a = m.M
	XV = a6W
wv:
	XW = 0
	if XW <= XV {
		goto ww
	}
	Ln = eB
	Lo = XW
	Lp = 736
	goto bS
wu:
	a6X = m.Env.PyObject_SetItem(m, B, XU, eB)
	a = m.M
	XV = a6X
	goto wv
ww:
	XX = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < XX {
		goto jT
	}
	XY = XX + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = XY
	if XY != 0 {
		goto jT
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
jT:
	a6Y = m.G1
	a6Z = *(*int32)(unsafe.Add(a, uint32(a6Y)+uint32(_consts[153])))
	cu = Fn9617(m, ax, a6Z, ap, B)
	a = m.M
	if cu == 0 {
		XZ = 0
		cg = XZ
		ch = ax
		ci = B
		cj = 700
		ck = XZ
		cl = ap
		goto p
	}
	a60 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cu)
	a = m.M
	zP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zP
	tp = 699
	a61 = m.G1
	a62 = *(*int32)(unsafe.Add(a, uint32(a61)+uint32(_consts[17])))
	gK = Fn9611(m, a62)
	a = m.M
	if gK == zP {
		Ln = cu
		Lo = zP
		Lp = tp
		goto bS
	}
	a63 = m.G1
	X0 = *(*int32)(unsafe.Add(a, uint32(a63)+uint32(_consts[101])))
	a64 = *(*int32)(unsafe.Add(a, uint32(gK)+4))
	X1 = *(*int32)(unsafe.Add(a, uint32(a64)+72))
	if X1 == 0 {
		goto wx
	}
	a65 = m.T0[X1].(func(*base.Module, int32, int32) int32)(m, gK, X0)
	a = m.M
	i1 = a65
wy:
	if i1 != 0 {
		goto wz
	}
	EI = 0
	D = cu
	E = gK
	A = ax
	F = zP
	G = B
	H = tp
	I = EI
	J = EI
	K = EI
	L = ap
	goto c
wx:
	a66 = m.Env.PyObject_GetAttr(m, gK, X0)
	a = m.M
	i1 = a66
	goto wy
wz:
	X2 = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < X2 {
		goto jU
	}
	X3 = X2 + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = X3
	if X3 != 0 {
		goto jU
	}
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
jU:
	a67 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a67
	EJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = EJ
	a68 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(a68)+uint32(_consts[164])))
	if i2 == 0 {
		aSI = cu
		aSJ = ax
		aSK = B
		aSL = tp
		aSM = i1
		aSN = EJ
		aSO = ap
		goto eH
	}
	X4 = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < X4 {
		goto wA
	}
	*(*int32)(unsafe.Add(a, uint32(i2))) = X4 + 1
wA:
	tq = m.Env.PyObject_Vectorcall(m, i1, b+68, int32(-2147483648), i2)
	a = m.M
	X5 = 0
	Fn9598(m, X5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X5
	X6 = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < X6 {
		goto jV
	}
	X7 = X6 + -1
	*(*int32)(unsafe.Add(a, uint32(i2))) = X7
	if X7 != 0 {
		goto jV
	}
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
jV:
	X8 = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < X8 {
		goto jW
	}
	X9 = X8 + -1
	*(*int32)(unsafe.Add(a, uint32(i1))) = X9
	if X9 != 0 {
		goto jW
	}
	m.Env.X_Py_Dealloc(m, i1)
	a = m.M
jW:
	if tq == 0 {
		cg = cu
		ch = ax
		ci = B
		cj = tp
		ck = EJ
		cl = ap
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cu
	Ya = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ya
	nM = Fn9612(m, tq, b+68, -2147483647)
	a = m.M
	Yb = *(*int32)(unsafe.Add(a, uint32(tq)))
	if 1073741823 < Yb {
		goto jX
	}
	Yc = Yb + -1
	*(*int32)(unsafe.Add(a, uint32(tq))) = Yc
	if Yc != 0 {
		goto jX
	}
	m.Env.X_Py_Dealloc(m, tq)
	a = m.M
jX:
	if nM == 0 {
		Ln = cu
		Lo = Ya
		Lp = tp
		goto bS
	}
	Yd = 0
	Ye = m.G1
	a69 = *(*int32)(unsafe.Add(a, uint32(Ye)+uint32(_consts[1])))
	a7a = *(*int32)(unsafe.Add(a, uint32(Ye)+uint32(_consts[153])))
	a7b = m.Env.PyDict_SetItem(m, a69, a7a, nM)
	a = m.M
	if !(Yd <= a7b) {
		EK = 0
		D = cu
		E = EK
		A = ax
		F = Yd
		G = B
		H = 700
		I = nM
		J = EK
		K = EK
		L = ap
		goto c
	}
	Yf = *(*int32)(unsafe.Add(a, uint32(nM)))
	if 1073741823 < Yf {
		goto jY
	}
	Yg = Yf + -1
	*(*int32)(unsafe.Add(a, uint32(nM))) = Yg
	if Yg != 0 {
		goto jY
	}
	m.Env.X_Py_Dealloc(m, nM)
	a = m.M
jY:
	Yh = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < Yh {
		goto jZ
	}
	Yi = Yh + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = Yi
	if Yi != 0 {
		goto jZ
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
jZ:
	Yj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Yj {
		goto j0
	}
	Yk = Yj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = Yk
	if Yk != 0 {
		goto j0
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j0:
	Yl = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < Yl {
		goto j1
	}
	Ym = Yl + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = Ym
	if Ym != 0 {
		goto j1
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
j1:
	Yn = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < Yn {
		goto j2
	}
	Yo = Yn + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = Yo
	if Yo != 0 {
		goto j2
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
j2:
	gL = 759
	aJ = m.Env.PyDict_New(m)
	a = m.M
	if aJ == 0 {
		Yp = 0
		at = Yp
		au = O
		av = Yp
		aw = gL
		goto e
	}
	Yq = 0
	a7c = m.G1
	a7d = *(*int32)(unsafe.Add(a, uint32(a7c)+uint32(_consts[117])))
	a7e = m.G5
	a7f = m.Env.PyDict_SetItem(m, aJ, a7d, a7e)
	a = m.M
	if a7f < Yq {
		el = O
		em = gL
		en = Yq
		eo = aJ
		goto z
	}
	Yr = 0
	a7g = m.G1
	a7h = *(*int32)(unsafe.Add(a, uint32(a7g)+uint32(_consts[155])))
	a7i = m.G5
	a7j = m.Env.PyDict_SetItem(m, aJ, a7h, a7i)
	a = m.M
	if a7j < Yr {
		el = O
		em = gL
		en = Yr
		eo = aJ
		goto z
	}
	Ys = 0
	a7k = m.G1
	a7l = *(*int32)(unsafe.Add(a, uint32(a7k)+uint32(_consts[156])))
	a7m = m.G5
	a7n = m.Env.PyDict_SetItem(m, aJ, a7l, a7m)
	a = m.M
	if a7n < Ys {
		el = O
		em = gL
		en = Ys
		eo = aJ
		goto z
	}
	Yt = 0
	a7o = m.G1
	a7p = *(*int32)(unsafe.Add(a, uint32(a7o)+uint32(_consts[93])))
	a7q = m.G5
	a7r = m.Env.PyDict_SetItem(m, aJ, a7p, a7q)
	a = m.M
	if a7r < Yt {
		el = O
		em = gL
		en = Yt
		eo = aJ
		goto z
	}
	Yu = 0
	a7s = m.G1
	a7t = *(*int32)(unsafe.Add(a, uint32(a7s)+uint32(_consts[119])))
	a7u = m.G5
	a7v = m.Env.PyDict_SetItem(m, aJ, a7t, a7u)
	a = m.M
	if a7v < Yu {
		el = O
		em = gL
		en = Yu
		eo = aJ
		goto z
	}
	Yv = 0
	a7w = m.G1
	a7x = *(*int32)(unsafe.Add(a, uint32(a7w)+uint32(_consts[121])))
	a7y = m.G5
	a7z = m.Env.PyDict_SetItem(m, aJ, a7x, a7y)
	a = m.M
	if a7z < Yv {
		el = O
		em = gL
		en = Yv
		eo = aJ
		goto z
	}
	a7A = m.G1
	a7B = *(*int32)(unsafe.Add(a, uint32(a7A)+uint32(_consts[157])))
	a7C = m.G5
	a7D = m.Env.PyDict_SetItem(m, aJ, a7B, a7C)
	a = m.M
	if a7D < 0 {
		goto bT
	}
	a7E = m.G1
	a7F = *(*int32)(unsafe.Add(a, uint32(a7E)+uint32(_consts[159])))
	a7G = m.G5
	a7H = m.Env.PyDict_SetItem(m, aJ, a7F, a7G)
	a = m.M
	if a7H < 0 {
		goto bT
	}
	bn = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if bn == 0 {
		goto bT
	}
	Yw = 0
	Yx = m.G1
	a7I = *(*int32)(unsafe.Add(a, uint32(Yx)+uint32(_consts[117])))
	a7J = *(*int32)(unsafe.Add(a, uint32(Yx)+uint32(_consts[108])))
	a7K = m.Env.PyDict_SetItem(m, bn, a7I, a7J)
	a = m.M
	if a7K < Yw {
		d7 = Yw
		goto C
	}
	Yy = 0
	Yz = m.G1
	a7L = *(*int32)(unsafe.Add(a, uint32(Yz)+uint32(_consts[155])))
	a7M = *(*int32)(unsafe.Add(a, uint32(Yz)+uint32(_consts[108])))
	a7N = m.Env.PyDict_SetItem(m, bn, a7L, a7M)
	a = m.M
	if a7N < Yy {
		d7 = Yy
		goto C
	}
	YA = 0
	YB = m.G1
	a7O = *(*int32)(unsafe.Add(a, uint32(YB)+uint32(_consts[156])))
	a7P = *(*int32)(unsafe.Add(a, uint32(YB)+uint32(_consts[108])))
	a7Q = m.Env.PyDict_SetItem(m, bn, a7O, a7P)
	a = m.M
	if a7Q < YA {
		d7 = YA
		goto C
	}
	YC = 0
	YD = m.G1
	a7R = *(*int32)(unsafe.Add(a, uint32(YD)+uint32(_consts[93])))
	a7S = *(*int32)(unsafe.Add(a, uint32(YD)+uint32(_consts[108])))
	a7T = m.Env.PyDict_SetItem(m, bn, a7R, a7S)
	a = m.M
	if a7T < YC {
		d7 = YC
		goto C
	}
	YE = 0
	YF = m.G1
	a7U = *(*int32)(unsafe.Add(a, uint32(YF)+uint32(_consts[119])))
	a7V = *(*int32)(unsafe.Add(a, uint32(YF)+uint32(_consts[109])))
	a7W = m.Env.PyDict_SetItem(m, bn, a7U, a7V)
	a = m.M
	if a7W < YE {
		d7 = YE
		goto C
	}
	YG = 0
	YH = m.G1
	a7X = *(*int32)(unsafe.Add(a, uint32(YH)+uint32(_consts[121])))
	a7Y = *(*int32)(unsafe.Add(a, uint32(YH)+uint32(_consts[109])))
	a7Z = m.Env.PyDict_SetItem(m, bn, a7X, a7Y)
	a = m.M
	if a7Z < YG {
		d7 = YG
		goto C
	}
	YI = 0
	YJ = m.G1
	a70 = *(*int32)(unsafe.Add(a, uint32(YJ)+uint32(_consts[157])))
	a71 = *(*int32)(unsafe.Add(a, uint32(YJ)+uint32(_consts[158])))
	a72 = m.Env.PyDict_SetItem(m, bn, a70, a71)
	a = m.M
	if a72 < YI {
		d7 = YI
		goto C
	}
	YK = 0
	YL = m.G1
	a73 = *(*int32)(unsafe.Add(a, uint32(YL)+uint32(_consts[159])))
	a74 = *(*int32)(unsafe.Add(a, uint32(YL)+uint32(_consts[108])))
	a75 = m.Env.PyDict_SetItem(m, bn, a73, a74)
	a = m.M
	if a75 < YK {
		d7 = YK
		goto C
	}
	YM = 0
	YN = m.G1
	a76 = *(*int32)(unsafe.Add(a, uint32(YN)+uint32(_consts[96])))
	a77 = *(*int32)(unsafe.Add(a, uint32(YN)+uint32(_consts[165])))
	a78 = m.Env.PyDict_SetItem(m, bn, a76, a77)
	a = m.M
	if a78 < YM {
		d7 = YM
		goto C
	}
	zQ = 0
	tr = m.G1
	a79 = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[166])))
	a8a = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[91])))
	a8b = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[1])))
	a8c = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[167])))
	eC = Fn9616(m, tr+907680, zQ, a79, zQ, a8a, a8b, a8c)
	a = m.M
	if eC == zQ {
		d7 = zQ
		goto C
	}
	a8d = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eC)+68)) = aJ
	YO = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < YO {
		goto wB
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = YO + 1
wB:
	*(*int32)(unsafe.Add(a, uint32(eC)+76)) = bn
	YP = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < YP {
		goto wC
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = YP + 1
wC:
	YQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < YQ {
		goto j3
	}
	YR = YQ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = YR
	if YR != 0 {
		goto j3
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
j3:
	YS = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < YS {
		goto j4
	}
	YT = YS + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = YT
	if YT != 0 {
		goto j4
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
j4:
	YU = 0
	YV = m.G1
	a8e = *(*int32)(unsafe.Add(a, uint32(YV)+uint32(_consts[1])))
	a8f = *(*int32)(unsafe.Add(a, uint32(YV)+uint32(_consts[166])))
	a8g = m.Env.PyDict_SetItem(m, a8e, a8f, eC)
	a = m.M
	if !(YU <= a8g) {
		bV = YU
		bW = eC
		bX = 759
		goto n
	}
	YW = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < YW {
		goto j5
	}
	YX = YW + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = YX
	if YX != 0 {
		goto j5
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
j5:
	a8h = m.G1
	a8i = *(*int32)(unsafe.Add(a, uint32(a8h)+uint32(_consts[41])))
	gM = Fn9611(m, a8i)
	a = m.M
	if gM == 0 {
		YY = 0
		at = YY
		au = O
		av = YY
		aw = 844
		goto e
	}
	YZ = 0
	a8j = m.G1
	a8k = *(*int32)(unsafe.Add(a, uint32(a8j)+uint32(_consts[90])))
	ts = Fn9611(m, a8k)
	a = m.M
	if ts == YZ {
		goto fa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	nN = Fn9612(m, ts, b+68, -2147483648)
	a = m.M
	Y0 = *(*int32)(unsafe.Add(a, uint32(ts)))
	if 1073741823 < Y0 {
		goto j6
	}
	Y1 = Y0 + -1
	*(*int32)(unsafe.Add(a, uint32(ts))) = Y1
	if Y1 != 0 {
		goto j6
	}
	m.Env.X_Py_Dealloc(m, ts)
	a = m.M
j6:
	if nN == 0 {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nN
	a8l = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8l
	nO = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if nO != 0 {
		goto wD
	}
	EP = nN
	EQ = gM
	ER = 844
j7:
	aa2 = 0
	aSZ = aa2
	aS0 = EP
	aS1 = EQ
	aS2 = ER
	aS3 = aa2
	goto eF
ar:
	bo = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if bo != 0 {
		goto wE
	}
	bF = O
	bG = 1053
	bH = EN
	goto l
j8:
	m.Env.X_Py_Dealloc(m, ab0)
	a = m.M
	goto ar
wF:
	aa3 = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < aa3 {
		goto j9
	}
	aa4 = aa3 + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = aa4
	if aa4 != 0 {
		goto j9
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
j9:
	baG = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	baH = m.G16
	baI = m.G1
	aa5 = *(*int32)(unsafe.Add(a, uint32(baI)+uint32(_consts[168])))
	if baG != baH {
		goto wG
	}
	baJ = m.Env.PyDict_SetItem(m, ah, aa5, i5)
	a = m.M
	aa6 = baJ
wH:
	aa7 = 0
	if aa7 <= aa6 {
		goto wI
	}
	nZ = 0
	D = nZ
	E = nZ
	A = ah
	F = nZ
	G = nZ
	H = zU
	I = i5
	J = nZ
	K = nZ
	L = aa7
	goto c
wD:
	Y2 = *(*int32)(unsafe.Add(a, uint32(nN)))
	if 1073741823 < Y2 {
		goto ka
	}
	Y3 = Y2 + -1
	*(*int32)(unsafe.Add(a, uint32(nN))) = Y3
	if Y3 != 0 {
		goto ka
	}
	m.Env.X_Py_Dealloc(m, nN)
	a = m.M
ka:
	nP = Fn9618(m, gM, nO)
	a = m.M
	if nP == 0 {
		nQ = 0
		c = nO
		d = b
		e = nQ
		f = gM
		g = 844
		h = nQ
		i = nQ
		j = nQ
		k = nQ
		l = nQ
		goto a
	}
	Y4 = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < Y4 {
		goto kb
	}
	Y5 = Y4 + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = Y5
	if Y5 != 0 {
		goto kb
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
kb:
	Y6 = *(*int32)(unsafe.Add(a, uint32(nO)))
	if 1073741823 < Y6 {
		goto kc
	}
	Y7 = Y6 + -1
	*(*int32)(unsafe.Add(a, uint32(nO))) = Y7
	if Y7 != 0 {
		goto kc
	}
	m.Env.X_Py_Dealloc(m, nO)
	a = m.M
kc:
	Y8 = 0
	Y9 = m.G1
	a8m = *(*int32)(unsafe.Add(a, uint32(Y9)+uint32(_consts[1])))
	a8n = *(*int32)(unsafe.Add(a, uint32(Y9)+uint32(_consts[169])))
	a8o = m.Env.PyDict_SetItem(m, a8m, a8n, nP)
	a = m.M
	if !(Y8 <= a8o) {
		be = 0
		bf = nP
		bg = 844
		bh = Y8
		goto k
	}
	Za = *(*int32)(unsafe.Add(a, uint32(nP)))
	if 1073741823 < Za {
		goto kd
	}
	Zb = Za + -1
	*(*int32)(unsafe.Add(a, uint32(nP))) = Zb
	if Zb != 0 {
		goto kd
	}
	m.Env.X_Py_Dealloc(m, nP)
	a = m.M
kd:
	a8p = m.G1
	a8q = *(*int32)(unsafe.Add(a, uint32(a8p)+uint32(_consts[46])))
	i3 = Fn9611(m, a8q)
	a = m.M
	if i3 == 0 {
		Zc = 0
		at = Zc
		au = O
		av = Zc
		aw = 849
		goto e
	}
	a8r = m.G1
	a8s = *(*int32)(unsafe.Add(a, uint32(a8r)+uint32(_consts[22])))
	nR = Fn9611(m, a8s)
	a = m.M
	if nR == 0 {
		bV = 0
		bW = i3
		bX = 849
		goto n
	}
	Zd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Zd
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nR
	Ze = m.G1
	a8t = *(*int32)(unsafe.Add(a, uint32(Ze)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8t
	i4 = *(*int32)(unsafe.Add(a, uint32(Ze)+uint32(_consts[171])))
	if i4 != 0 {
		goto wJ
	}
	Zn = nR
	Zo = i3
wK:
	aQ9 = Zn
	aRa = Zo
	aRb = 849
	aRc = Zd
	goto fb
wL:
	Zp = 0
	Zq = m.G1
	a8u = *(*int32)(unsafe.Add(a, uint32(Zq)+uint32(_consts[1])))
	a8v = *(*int32)(unsafe.Add(a, uint32(Zq)+uint32(_consts[170])))
	a8w = m.Env.PyDict_SetItem(m, a8u, a8v, nS)
	a = m.M
	if Zp <= a8w {
		goto wM
	}
	be = 0
	bf = nS
	bg = 849
	bh = Zp
	goto k
wJ:
	Zf = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < Zf {
		goto wN
	}
	*(*int32)(unsafe.Add(a, uint32(i4))) = Zf + 1
wN:
	nS = m.Env.PyObject_Vectorcall(m, i3, b+68, int32(-2147483647), i4)
	a = m.M
	Zg = *(*int32)(unsafe.Add(a, uint32(nR)))
	if 1073741823 < Zg {
		goto ke
	}
	Zh = Zg + -1
	*(*int32)(unsafe.Add(a, uint32(nR))) = Zh
	if Zh != 0 {
		goto ke
	}
	m.Env.X_Py_Dealloc(m, nR)
	a = m.M
ke:
	Zi = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < Zi {
		goto kf
	}
	Zj = Zi + -1
	*(*int32)(unsafe.Add(a, uint32(i4))) = Zj
	if Zj != 0 {
		goto kf
	}
	m.Env.X_Py_Dealloc(m, i4)
	a = m.M
kf:
	Zk = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < Zk {
		goto kg
	}
	Zl = Zk + -1
	*(*int32)(unsafe.Add(a, uint32(i3))) = Zl
	if Zl != 0 {
		goto kg
	}
	m.Env.X_Py_Dealloc(m, i3)
	a = m.M
kg:
	if nS != 0 {
		goto wL
	}
	Zm = 0
	Zn = Zm
	Zo = Zm
	goto wK
wM:
	Zr = *(*int32)(unsafe.Add(a, uint32(nS)))
	if 1073741823 < Zr {
		goto kh
	}
	Zs = Zr + -1
	*(*int32)(unsafe.Add(a, uint32(nS))) = Zs
	if Zs != 0 {
		goto kh
	}
	m.Env.X_Py_Dealloc(m, nS)
	a = m.M
kh:
	cI = m.Env.PyDict_New(m)
	a = m.M
	if cI == 0 {
		Zt = 0
		at = Zt
		au = O
		av = Zt
		aw = 852
		goto e
	}
	Zu = 0
	a8x = m.G1
	a8y = *(*int32)(unsafe.Add(a, uint32(a8x)+uint32(_consts[119])))
	a8z = m.G5
	a8A = m.Env.PyDict_SetItem(m, cI, a8y, a8z)
	a = m.M
	if a8A < Zu {
		Lm = Zu
		goto bU
	}
	EL = 0
	a8B = m.G1
	a8C = *(*int32)(unsafe.Add(a, uint32(a8B)+uint32(_consts[121])))
	a8D = m.G5
	a8E = m.Env.PyDict_SetItem(m, cI, a8C, a8D)
	a = m.M
	if a8E < EL {
		Lm = EL
		goto bU
	}
	cv = m.Env.PyDict_New(m)
	a = m.M
	if cv == 0 {
		Lm = EL
		goto bU
	}
	Zv = 0
	Zw = m.G1
	a8F = *(*int32)(unsafe.Add(a, uint32(Zw)+uint32(_consts[172])))
	a8G = *(*int32)(unsafe.Add(a, uint32(Zw)+uint32(_consts[173])))
	a8H = m.Env.PyDict_SetItem(m, cv, a8F, a8G)
	a = m.M
	if a8H < Zv {
		y0 = Zv
		goto ag
	}
	Zx = 0
	Zy = m.G1
	a8I = *(*int32)(unsafe.Add(a, uint32(Zy)+uint32(_consts[119])))
	a8J = *(*int32)(unsafe.Add(a, uint32(Zy)+uint32(_consts[109])))
	a8K = m.Env.PyDict_SetItem(m, cv, a8I, a8J)
	a = m.M
	if a8K < Zx {
		y0 = Zx
		goto ag
	}
	Zz = 0
	ZA = m.G1
	a8L = *(*int32)(unsafe.Add(a, uint32(ZA)+uint32(_consts[121])))
	a8M = *(*int32)(unsafe.Add(a, uint32(ZA)+uint32(_consts[109])))
	a8N = m.Env.PyDict_SetItem(m, cv, a8L, a8M)
	a = m.M
	if a8N < Zz {
		y0 = Zz
		goto ag
	}
	ZB = 0
	ZC = m.G1
	a8O = *(*int32)(unsafe.Add(a, uint32(ZC)+uint32(_consts[96])))
	a8P = *(*int32)(unsafe.Add(a, uint32(ZC)+uint32(_consts[174])))
	a8Q = m.Env.PyDict_SetItem(m, cv, a8O, a8P)
	a = m.M
	if a8Q < ZB {
		y0 = ZB
		goto ag
	}
	zR = 0
	tt = m.G1
	a8R = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[175])))
	a8S = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[91])))
	a8T = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[1])))
	a8U = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[176])))
	eD = Fn9616(m, tt+907696, zR, a8R, zR, a8S, a8T, a8U)
	a = m.M
	if eD == zR {
		y0 = zR
		goto ag
	}
	a8V = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eD)+68)) = cI
	ZD = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ZD {
		goto wO
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = ZD + 1
wO:
	*(*int32)(unsafe.Add(a, uint32(eD)+76)) = cv
	ZE = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < ZE {
		goto wP
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = ZE + 1
wP:
	ZF = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ZF {
		goto ki
	}
	ZG = ZF + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = ZG
	if ZG != 0 {
		goto ki
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
ki:
	ZH = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < ZH {
		goto kj
	}
	ZI = ZH + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = ZI
	if ZI != 0 {
		goto kj
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
kj:
	ZJ = 0
	ZK = m.G1
	a8W = *(*int32)(unsafe.Add(a, uint32(ZK)+uint32(_consts[1])))
	a8X = *(*int32)(unsafe.Add(a, uint32(ZK)+uint32(_consts[175])))
	a8Y = m.Env.PyDict_SetItem(m, a8W, a8X, eD)
	a = m.M
	if !(ZJ <= a8Y) {
		sD = O
		sE = ZJ
		sF = 852
		sG = eD
		goto X
	}
	ZL = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < ZL {
		goto kk
	}
	ZM = ZL + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = ZM
	if ZM != 0 {
		goto kk
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
kk:
	ZN = 868
	cJ = m.Env.PyDict_New(m)
	a = m.M
	if cJ == 0 {
		yY = O
		yZ = ZN
		goto ah
	}
	a8Z = m.G1
	a80 = *(*int32)(unsafe.Add(a, uint32(a8Z)+uint32(_consts[119])))
	a81 = m.G5
	a82 = m.Env.PyDict_SetItem(m, cJ, a80, a81)
	a = m.M
	if a82 < 0 {
		goto bV
	}
	a83 = m.G1
	a84 = *(*int32)(unsafe.Add(a, uint32(a83)+uint32(_consts[121])))
	a85 = m.G5
	a86 = m.Env.PyDict_SetItem(m, cJ, a84, a85)
	a = m.M
	if a86 < 0 {
		goto bV
	}
	cw = m.Env.PyDict_New(m)
	a = m.M
	if cw == 0 {
		goto bV
	}
	ZO = 0
	ZP = m.G1
	a87 = *(*int32)(unsafe.Add(a, uint32(ZP)+uint32(_consts[172])))
	a88 = *(*int32)(unsafe.Add(a, uint32(ZP)+uint32(_consts[173])))
	a89 = m.Env.PyDict_SetItem(m, cw, a87, a88)
	a = m.M
	if a89 < ZO {
		CN = ZO
		goto aG
	}
	ZQ = 0
	ZR = m.G1
	a9a = *(*int32)(unsafe.Add(a, uint32(ZR)+uint32(_consts[119])))
	a9b = *(*int32)(unsafe.Add(a, uint32(ZR)+uint32(_consts[109])))
	a9c = m.Env.PyDict_SetItem(m, cw, a9a, a9b)
	a = m.M
	if a9c < ZQ {
		CN = ZQ
		goto aG
	}
	ZS = 0
	ZT = m.G1
	a9d = *(*int32)(unsafe.Add(a, uint32(ZT)+uint32(_consts[121])))
	a9e = *(*int32)(unsafe.Add(a, uint32(ZT)+uint32(_consts[109])))
	a9f = m.Env.PyDict_SetItem(m, cw, a9d, a9e)
	a = m.M
	if a9f < ZS {
		CN = ZS
		goto aG
	}
	ZU = 0
	ZV = m.G1
	a9g = *(*int32)(unsafe.Add(a, uint32(ZV)+uint32(_consts[96])))
	a9h = *(*int32)(unsafe.Add(a, uint32(ZV)+uint32(_consts[177])))
	a9i = m.Env.PyDict_SetItem(m, cw, a9g, a9h)
	a = m.M
	if a9i < ZU {
		CN = ZU
		goto aG
	}
	tu = m.G1
	ZW = 0
	a9j = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[178])))
	a9k = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[91])))
	a9l = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[1])))
	a9m = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[179])))
	eE = Fn9616(m, tu+907712, ZW, a9j, ZW, a9k, a9l, a9m)
	a = m.M
	if eE == 0 {
		aQ6 = 0
		aQ7 = 868
		goto fc
	}
	a9n = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eE)+68)) = cJ
	ZX = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < ZX {
		goto wQ
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = ZX + 1
wQ:
	*(*int32)(unsafe.Add(a, uint32(eE)+76)) = cw
	ZY = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < ZY {
		goto wR
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = ZY + 1
wR:
	ZZ = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < ZZ {
		goto kl
	}
	Z0 = ZZ + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = Z0
	if Z0 != 0 {
		goto kl
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
kl:
	Z1 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < Z1 {
		goto km
	}
	Z2 = Z1 + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = Z2
	if Z2 != 0 {
		goto km
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
km:
	Z3 = 0
	Z4 = m.G1
	a9o = *(*int32)(unsafe.Add(a, uint32(Z4)+uint32(_consts[1])))
	a9p = *(*int32)(unsafe.Add(a, uint32(Z4)+uint32(_consts[178])))
	a9q = m.Env.PyDict_SetItem(m, a9o, a9p, eE)
	a = m.M
	if !(Z3 <= a9q) {
		be = 0
		bf = eE
		bg = 868
		bh = Z3
		goto k
	}
	Z5 = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < Z5 {
		goto kn
	}
	Z6 = Z5 + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = Z6
	if Z6 != 0 {
		goto kn
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
kn:
	Z7 = 884
	a9r = m.G1
	a9s = *(*int32)(unsafe.Add(a, uint32(a9r)+uint32(_consts[46])))
	tv = Fn9611(m, a9s)
	a = m.M
	if tv == 0 {
		yY = O
		yZ = Z7
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	a9t = m.G1
	a9u = *(*int32)(unsafe.Add(a, uint32(a9t)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9u
	nT = Fn9612(m, tv, b+68, -2147483647)
	a = m.M
	Z8 = *(*int32)(unsafe.Add(a, uint32(tv)))
	if 1073741823 < Z8 {
		goto ko
	}
	Z9 = Z8 + -1
	*(*int32)(unsafe.Add(a, uint32(tv))) = Z9
	if Z9 != 0 {
		goto ko
	}
	m.Env.X_Py_Dealloc(m, tv)
	a = m.M
ko:
	if nT == 0 {
		ce = O
		cf = Z7
		goto q
	}
	aaa = 0
	aab = m.G1
	a9v = *(*int32)(unsafe.Add(a, uint32(aab)+uint32(_consts[1])))
	a9w = *(*int32)(unsafe.Add(a, uint32(aab)+uint32(_consts[180])))
	a9x = m.Env.PyDict_SetItem(m, a9v, a9w, nT)
	a = m.M
	if !(aaa <= a9x) {
		be = 0
		bf = nT
		bg = 884
		bh = aaa
		goto k
	}
	aac = *(*int32)(unsafe.Add(a, uint32(nT)))
	if 1073741823 < aac {
		goto kp
	}
	aad = aac + -1
	*(*int32)(unsafe.Add(a, uint32(nT))) = aad
	if aad != 0 {
		goto kp
	}
	m.Env.X_Py_Dealloc(m, nT)
	a = m.M
kp:
	cx = m.Env.PyDict_New(m)
	a = m.M
	if cx == 0 {
		bF = O
		bG = 887
		bH = 0
		goto l
	}
	aae = 0
	a9y = m.G1
	a9z = *(*int32)(unsafe.Add(a, uint32(a9y)+uint32(_consts[119])))
	a9A = m.G5
	a9B = m.Env.PyDict_SetItem(m, cx, a9z, a9A)
	a = m.M
	if a9B < aae {
		CM = aae
		goto aH
	}
	aaf = 0
	a9C = m.G1
	a9D = *(*int32)(unsafe.Add(a, uint32(a9C)+uint32(_consts[121])))
	a9E = m.G5
	a9F = m.Env.PyDict_SetItem(m, cx, a9D, a9E)
	a = m.M
	if a9F < aaf {
		CM = aaf
		goto aH
	}
	EM = 0
	a9G = m.G1
	a9H = *(*int32)(unsafe.Add(a, uint32(a9G)+uint32(_consts[181])))
	a9I = m.G5
	a9J = m.Env.PyDict_SetItem(m, cx, a9H, a9I)
	a = m.M
	if a9J < EM {
		CM = EM
		goto aH
	}
	cn = m.Env.PyDict_New(m)
	a = m.M
	if cn == 0 {
		CM = EM
		goto aH
	}
	aag = 0
	aah = m.G1
	a9K = *(*int32)(unsafe.Add(a, uint32(aah)+uint32(_consts[172])))
	a9L = *(*int32)(unsafe.Add(a, uint32(aah)+uint32(_consts[182])))
	a9M = m.Env.PyDict_SetItem(m, cn, a9K, a9L)
	a = m.M
	if a9M < aag {
		st = aag
		goto Z
	}
	aai = 0
	aaj = m.G1
	a9N = *(*int32)(unsafe.Add(a, uint32(aaj)+uint32(_consts[119])))
	a9O = *(*int32)(unsafe.Add(a, uint32(aaj)+uint32(_consts[109])))
	a9P = m.Env.PyDict_SetItem(m, cn, a9N, a9O)
	a = m.M
	if a9P < aai {
		st = aai
		goto Z
	}
	aak = 0
	aal = m.G1
	a9Q = *(*int32)(unsafe.Add(a, uint32(aal)+uint32(_consts[121])))
	a9R = *(*int32)(unsafe.Add(a, uint32(aal)+uint32(_consts[109])))
	a9S = m.Env.PyDict_SetItem(m, cn, a9Q, a9R)
	a = m.M
	if a9S < aak {
		st = aak
		goto Z
	}
	aam = 0
	aan = m.G1
	a9T = *(*int32)(unsafe.Add(a, uint32(aan)+uint32(_consts[181])))
	a9U = *(*int32)(unsafe.Add(a, uint32(aan)+uint32(_consts[108])))
	a9V = m.Env.PyDict_SetItem(m, cn, a9T, a9U)
	a = m.M
	if a9V < aam {
		st = aam
		goto Z
	}
	aao = 0
	aap = m.G1
	a9W = *(*int32)(unsafe.Add(a, uint32(aap)+uint32(_consts[96])))
	a9X = *(*int32)(unsafe.Add(a, uint32(aap)+uint32(_consts[183])))
	a9Y = m.Env.PyDict_SetItem(m, cn, a9W, a9X)
	a = m.M
	if a9Y < aao {
		st = aao
		goto Z
	}
	zS = 0
	tw = m.G1
	a9Z = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[184])))
	a90 = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[91])))
	a91 = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[1])))
	a92 = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[185])))
	eF = Fn9616(m, tw+907728, zS, a9Z, zS, a90, a91, a92)
	a = m.M
	if eF == zS {
		st = zS
		goto Z
	}
	a93 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eF)+68)) = cx
	aaq = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < aaq {
		goto wS
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = aaq + 1
wS:
	*(*int32)(unsafe.Add(a, uint32(eF)+76)) = cn
	aar = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < aar {
		goto wT
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = aar + 1
wT:
	aas = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < aas {
		goto kq
	}
	aat = aas + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = aat
	if aat != 0 {
		goto kq
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
kq:
	aau = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < aau {
		goto kr
	}
	aav = aau + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = aav
	if aav != 0 {
		goto kr
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
kr:
	aaw = 0
	aax = m.G1
	a94 = *(*int32)(unsafe.Add(a, uint32(aax)+uint32(_consts[1])))
	a95 = *(*int32)(unsafe.Add(a, uint32(aax)+uint32(_consts[184])))
	a96 = m.Env.PyDict_SetItem(m, a94, a95, eF)
	a = m.M
	if !(aaw <= a96) {
		bV = aaw
		bW = eF
		bX = 887
		goto n
	}
	aay = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < aay {
		goto ks
	}
	aaz = aay + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = aaz
	if aaz != 0 {
		goto ks
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
ks:
	aaA = 921
	a97 = m.G1
	a98 = *(*int32)(unsafe.Add(a, uint32(a97)+uint32(_consts[46])))
	tx = Fn9611(m, a98)
	a = m.M
	if tx == 0 {
		yY = O
		yZ = aaA
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	a99 = m.G1
	baa = *(*int32)(unsafe.Add(a, uint32(a99)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = baa
	nU = Fn9612(m, tx, b+68, -2147483647)
	a = m.M
	aaB = *(*int32)(unsafe.Add(a, uint32(tx)))
	if 1073741823 < aaB {
		goto kt
	}
	aaC = aaB + -1
	*(*int32)(unsafe.Add(a, uint32(tx))) = aaC
	if aaC != 0 {
		goto kt
	}
	m.Env.X_Py_Dealloc(m, tx)
	a = m.M
kt:
	if nU == 0 {
		ce = O
		cf = aaA
		goto q
	}
	aaD = 0
	aaE = m.G1
	bab = *(*int32)(unsafe.Add(a, uint32(aaE)+uint32(_consts[1])))
	bac = *(*int32)(unsafe.Add(a, uint32(aaE)+uint32(_consts[186])))
	bad = m.Env.PyDict_SetItem(m, bab, bac, nU)
	a = m.M
	if !(aaD <= bad) {
		bV = aaD
		bW = nU
		bX = 921
		goto n
	}
	aaF = *(*int32)(unsafe.Add(a, uint32(nU)))
	if 1073741823 < aaF {
		goto ku
	}
	aaG = aaF + -1
	*(*int32)(unsafe.Add(a, uint32(nU))) = aaG
	if aaG != 0 {
		goto ku
	}
	m.Env.X_Py_Dealloc(m, nU)
	a = m.M
ku:
	EN = 0
	bae = m.G1
	baf = *(*int32)(unsafe.Add(a, uint32(bae)+uint32(_consts[40])))
	dn = Fn9611(m, baf)
	a = m.M
	if dn == 0 {
		bF = O
		bG = 922
		bH = EN
		goto l
	}
	bag = m.G18
	if dn == bag {
		goto kv
	}
	bah = m.G17
	if dn == bah {
		goto kv
	}
	bai = m.G5
	if dn != bai {
		goto wU
	}
kv:
	baj = m.G18
	aaI = base.B2i32(dn == baj)
wV:
	aaJ = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < aaJ {
		goto kw
	}
	aaK = aaJ + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = aaK
	if aaK != 0 {
		goto kw
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
kw:
	if aaI == 0 {
		goto wW
	}
	bak = m.G1
	bal = *(*int32)(unsafe.Add(a, uint32(bak)+uint32(_consts[41])))
	gN = Fn9611(m, bal)
	a = m.M
	if gN != 0 {
		goto wX
	}
	bF = O
	bG = 923
	bH = EN
	goto l
wU:
	aaH = m.Env.PyObject_IsTrue(m, dn)
	a = m.M
	if 0 <= aaH {
		aaI = aaH
		goto wV
	}
	nV = 0
	l3 = b
	l4 = nV
	l5 = dn
	l6 = 922
	l7 = nV
	l8 = nV
	l9 = nV
	ma = nV
	mb = nV
	goto ad
wW:
	aaV = 0
	zT = m.G1
	bas = *(*int32)(unsafe.Add(a, uint32(zT)+uint32(_consts[4])))
	aaW = *(*int32)(unsafe.Add(a, uint32(zT)+uint32(_consts[187])))
	bat = *(*int32)(unsafe.Add(a, uint32(zT)+uint32(_consts[91])))
	bau = *(*int32)(unsafe.Add(a, uint32(zT)+uint32(_consts[188])))
	ah = Fn9615(m, aaV, bas, aaW, aaW, bat, bau)
	a = m.M
	if ah != 0 {
		goto wY
	}
	iI = O
	iJ = 926
	iK = aaV
	goto O
wX:
	bam = m.G1
	ban = *(*int32)(unsafe.Add(a, uint32(bam)+uint32(_consts[186])))
	nW = Fn9611(m, ban)
	a = m.M
	if nW == 0 {
		bV = 0
		bW = gN
		bX = 923
		goto n
	}
	bao = m.G52
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bao
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = nW
	nX = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if nX == 0 {
		EP = nW
		EQ = gN
		ER = 923
		goto j7
	}
	aaL = *(*int32)(unsafe.Add(a, uint32(nW)))
	if 1073741823 < aaL {
		goto kx
	}
	aaM = aaL + -1
	*(*int32)(unsafe.Add(a, uint32(nW))) = aaM
	if aaM != 0 {
		goto kx
	}
	m.Env.X_Py_Dealloc(m, nW)
	a = m.M
kx:
	nY = Fn9618(m, gN, nX)
	a = m.M
	if nY == 0 {
		yO = 0
		yP = gN
		yQ = 923
		yR = nX
		goto ak
	}
	aaN = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < aaN {
		goto ky
	}
	aaO = aaN + -1
	*(*int32)(unsafe.Add(a, uint32(gN))) = aaO
	if aaO != 0 {
		goto ky
	}
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
ky:
	aaP = *(*int32)(unsafe.Add(a, uint32(nX)))
	if 1073741823 < aaP {
		goto kz
	}
	aaQ = aaP + -1
	*(*int32)(unsafe.Add(a, uint32(nX))) = aaQ
	if aaQ != 0 {
		goto kz
	}
	m.Env.X_Py_Dealloc(m, nX)
	a = m.M
kz:
	aaR = 0
	aaS = m.G1
	bap = *(*int32)(unsafe.Add(a, uint32(aaS)+uint32(_consts[1])))
	baq = *(*int32)(unsafe.Add(a, uint32(aaS)+uint32(_consts[187])))
	bar = m.Env.PyDict_SetItem(m, bap, baq, nY)
	a = m.M
	if !(aaR <= bar) {
		be = 0
		bf = nY
		bg = 923
		bh = aaR
		goto k
	}
	aaT = *(*int32)(unsafe.Add(a, uint32(nY)))
	if 1073741823 < aaT {
		goto ar
	}
	aaU = aaT + -1
	*(*int32)(unsafe.Add(a, uint32(nY))) = aaU
	if aaU == 0 {
		ab0 = nY
		goto j8
	}
	goto ar
wY:
	zU = 1006
	eG = m.Env.PyDict_New(m)
	a = m.M
	if eG == 0 {
		aaX = 0
		be = aaX
		bf = ah
		bg = zU
		bh = aaX
		goto k
	}
	aaY = 0
	aaZ = m.G1
	bav = *(*int32)(unsafe.Add(a, uint32(aaZ)+uint32(_consts[189])))
	baw = *(*int32)(unsafe.Add(a, uint32(aaZ)+uint32(_consts[186])))
	bax = m.Env.PyDict_SetItem(m, eG, bav, baw)
	a = m.M
	if bax < aaY {
		Lk = aaY
		goto bW
	}
	aa0 = 0
	aa1 = m.G1
	bay = *(*int32)(unsafe.Add(a, uint32(aa1)+uint32(_consts[96])))
	baz = *(*int32)(unsafe.Add(a, uint32(aa1)+uint32(_consts[186])))
	baA = m.Env.PyDict_SetItem(m, eG, bay, baz)
	a = m.M
	if baA < aa0 {
		Lk = aa0
		goto bW
	}
	EO = 0
	ty = m.G1
	baB = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[190])))
	baC = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[91])))
	baD = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[1])))
	baE = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[191])))
	gO = Fn9616(m, ty+907744, 2, baB, EO, baC, baD, baE)
	a = m.M
	if gO == EO {
		Lk = EO
		goto bW
	}
	baF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gO)+76)) = eG
	tz = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < tz {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = tz + 1
	if tz == 1073741823 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = tz
	if tz != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
cK:
	i5 = Fn9619(m, gO)
	a = m.M
	if i5 != 0 {
		goto wF
	}
	EP = ah
	EQ = gO
	ER = zU
	goto j7
wG:
	baK = m.Env.PyObject_SetItem(m, ah, aa5, i5)
	a = m.M
	aa6 = baK
	goto wH
wI:
	aa8 = *(*int32)(unsafe.Add(a, uint32(i5)))
	if 1073741823 < aa8 {
		goto kA
	}
	aa9 = aa8 + -1
	*(*int32)(unsafe.Add(a, uint32(i5))) = aa9
	if aa9 != 0 {
		goto kA
	}
	m.Env.X_Py_Dealloc(m, i5)
	a = m.M
kA:
	zV = 1010
	do = m.Env.PyDict_New(m)
	a = m.M
	if do == 0 {
		yW = zV
		goto ai
	}
	aba = 0
	abb = m.G1
	baL = *(*int32)(unsafe.Add(a, uint32(abb)+uint32(_consts[192])))
	baM = *(*int32)(unsafe.Add(a, uint32(abb)+uint32(_consts[193])))
	baN = m.Env.PyDict_SetItem(m, do, baL, baM)
	a = m.M
	if baN < aba {
		CL = aba
		goto aI
	}
	abc = 0
	abd = m.G1
	baO = *(*int32)(unsafe.Add(a, uint32(abd)+uint32(_consts[194])))
	baP = *(*int32)(unsafe.Add(a, uint32(abd)+uint32(_consts[74])))
	baQ = m.Env.PyDict_SetItem(m, do, baO, baP)
	a = m.M
	if baQ < abc {
		CL = abc
		goto aI
	}
	abe = 0
	abf = m.G1
	baR = *(*int32)(unsafe.Add(a, uint32(abf)+uint32(_consts[96])))
	baS = *(*int32)(unsafe.Add(a, uint32(abf)+uint32(_consts[195])))
	baT = m.Env.PyDict_SetItem(m, do, baR, baS)
	a = m.M
	if baT < abe {
		CL = abe
		goto aI
	}
	ES = 0
	tA = m.G1
	baU = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[196])))
	baV = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[91])))
	baW = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[1])))
	baX = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[197])))
	gP = Fn9616(m, tA+907760, 2, baU, ES, baV, baW, baX)
	a = m.M
	if gP == ES {
		CL = ES
		goto aI
	}
	baY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gP)+76)) = do
	tB = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < tB {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = tB + 1
	if tB == 1073741823 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = tB
	if tB != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
cL:
	i6 = Fn9619(m, gP)
	a = m.M
	if i6 == 0 {
		aQ2 = gP
		aQ3 = zV
		goto fd
	}
	abg = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < abg {
		goto kB
	}
	abh = abg + -1
	*(*int32)(unsafe.Add(a, uint32(gP))) = abh
	if abh != 0 {
		goto kB
	}
	m.Env.X_Py_Dealloc(m, gP)
	a = m.M
kB:
	baZ = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ba0 = m.G16
	ba1 = m.G1
	abi = *(*int32)(unsafe.Add(a, uint32(ba1)+uint32(_consts[198])))
	if baZ != ba0 {
		goto wZ
	}
	ba2 = m.Env.PyDict_SetItem(m, ah, abi, i6)
	a = m.M
	abj = ba2
w0:
	abk = 0
	if abk <= abj {
		goto w1
	}
	n0 = 0
	D = n0
	E = n0
	A = ah
	F = n0
	G = n0
	H = zV
	I = i6
	J = n0
	K = n0
	L = abk
	goto c
wZ:
	ba3 = m.Env.PyObject_SetItem(m, ah, abi, i6)
	a = m.M
	abj = ba3
	goto w0
w1:
	abl = *(*int32)(unsafe.Add(a, uint32(i6)))
	if 1073741823 < abl {
		goto kC
	}
	abm = abl + -1
	*(*int32)(unsafe.Add(a, uint32(i6))) = abm
	if abm != 0 {
		goto kC
	}
	m.Env.X_Py_Dealloc(m, i6)
	a = m.M
kC:
	zW = 1025
	dp = m.Env.PyDict_New(m)
	a = m.M
	if dp == 0 {
		yW = zW
		goto ai
	}
	abn = 0
	abo = m.G1
	ba4 = *(*int32)(unsafe.Add(a, uint32(abo)+uint32(_consts[199])))
	ba5 = *(*int32)(unsafe.Add(a, uint32(abo)+uint32(_consts[55])))
	ba6 = m.Env.PyDict_SetItem(m, dp, ba4, ba5)
	a = m.M
	if ba6 < abn {
		CK = abn
		goto aJ
	}
	abp = 0
	abq = m.G1
	ba7 = *(*int32)(unsafe.Add(a, uint32(abq)+uint32(_consts[194])))
	ba8 = *(*int32)(unsafe.Add(a, uint32(abq)+uint32(_consts[200])))
	ba9 = m.Env.PyDict_SetItem(m, dp, ba7, ba8)
	a = m.M
	if ba9 < abp {
		CK = abp
		goto aJ
	}
	abr = 0
	abs = m.G1
	bba = *(*int32)(unsafe.Add(a, uint32(abs)+uint32(_consts[96])))
	bbb = *(*int32)(unsafe.Add(a, uint32(abs)+uint32(_consts[80])))
	bbc = m.Env.PyDict_SetItem(m, dp, bba, bbb)
	a = m.M
	if bbc < abr {
		CK = abr
		goto aJ
	}
	ET = 0
	tC = m.G1
	bbd = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[201])))
	bbe = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[91])))
	bbf = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[1])))
	bbg = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[202])))
	gQ = Fn9616(m, tC+907776, 2, bbd, ET, bbe, bbf, bbg)
	a = m.M
	if gQ == ET {
		CK = ET
		goto aJ
	}
	bbh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gQ)+76)) = dp
	tD = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < tD {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = tD + 1
	if tD == 1073741823 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = tD
	if tD != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
cM:
	i7 = Fn9619(m, gQ)
	a = m.M
	if i7 == 0 {
		aQ2 = gQ
		aQ3 = zW
		goto fd
	}
	abt = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < abt {
		goto kD
	}
	abu = abt + -1
	*(*int32)(unsafe.Add(a, uint32(gQ))) = abu
	if abu != 0 {
		goto kD
	}
	m.Env.X_Py_Dealloc(m, gQ)
	a = m.M
kD:
	bbi = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bbj = m.G16
	bbk = m.G1
	abv = *(*int32)(unsafe.Add(a, uint32(bbk)+uint32(_consts[203])))
	if bbi != bbj {
		goto w2
	}
	bbl = m.Env.PyDict_SetItem(m, ah, abv, i7)
	a = m.M
	abw = bbl
w3:
	abx = 0
	if abx <= abw {
		goto w4
	}
	n1 = 0
	D = n1
	E = n1
	A = ah
	F = n1
	G = n1
	H = zW
	I = i7
	J = n1
	K = n1
	L = abx
	goto c
w2:
	bbm = m.Env.PyObject_SetItem(m, ah, abv, i7)
	a = m.M
	abw = bbm
	goto w3
w4:
	aby = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < aby {
		goto kE
	}
	abz = aby + -1
	*(*int32)(unsafe.Add(a, uint32(i7))) = abz
	if abz != 0 {
		goto kE
	}
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
kE:
	EU = 1029
	cK = m.Env.PyDict_New(m)
	a = m.M
	if cK == 0 {
		yW = EU
		goto ai
	}
	abA = m.G1
	bbn = *(*int32)(unsafe.Add(a, uint32(abA)+uint32(_consts[204])))
	bbo = *(*int32)(unsafe.Add(a, uint32(abA)+uint32(_consts[205])))
	bbp = m.Env.PyDict_SetItem(m, cK, bbn, bbo)
	a = m.M
	if bbp < 0 {
		CJ = cK
		goto aK
	}
	abB = m.G1
	bbq = *(*int32)(unsafe.Add(a, uint32(abB)+uint32(_consts[96])))
	bbr = *(*int32)(unsafe.Add(a, uint32(abB)+uint32(_consts[123])))
	bbs = m.Env.PyDict_SetItem(m, cK, bbq, bbr)
	a = m.M
	if bbs < 0 {
		CJ = cK
		goto aK
	}
	tE = m.G1
	bbt = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[206])))
	abC = 0
	bbu = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[91])))
	bbv = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[1])))
	bbw = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[207])))
	i8 = Fn9616(m, tE+907792, 1, bbt, abC, bbu, bbv, bbw)
	a = m.M
	if i8 == abC {
		CJ = cK
		goto aK
	}
	bbx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i8)+76)) = cK
	tF = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < tF {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = tF + 1
	if tF == 1073741823 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = tF
	if tF != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
cN:
	abD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = abD
	bby = m.G1
	bbz = *(*int32)(unsafe.Add(a, uint32(bby)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i8
	i9 = Fn9612(m, bbz, b+68, -2147483647)
	a = m.M
	abE = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < abE {
		goto kF
	}
	abF = abE + -1
	*(*int32)(unsafe.Add(a, uint32(i8))) = abF
	if abF != 0 {
		goto kF
	}
	m.Env.X_Py_Dealloc(m, i8)
	a = m.M
kF:
	if i9 == 0 {
		CJ = abD
		goto aK
	}
	bbA = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bbB = m.G16
	bbC = m.G1
	abG = *(*int32)(unsafe.Add(a, uint32(bbC)+uint32(_consts[209])))
	if bbA != bbB {
		goto w5
	}
	bbD = m.Env.PyDict_SetItem(m, ah, abG, i9)
	a = m.M
	abH = bbD
w6:
	abI = 0
	if abI <= abH {
		goto w7
	}
	n2 = 0
	D = n2
	E = n2
	A = ah
	F = n2
	G = n2
	H = EU
	I = i9
	J = n2
	K = n2
	L = abI
	goto c
w5:
	bbE = m.Env.PyObject_SetItem(m, ah, abG, i9)
	a = m.M
	abH = bbE
	goto w6
w7:
	abJ = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < abJ {
		goto kG
	}
	abK = abJ + -1
	*(*int32)(unsafe.Add(a, uint32(i9))) = abK
	if abK != 0 {
		goto kG
	}
	m.Env.X_Py_Dealloc(m, i9)
	a = m.M
kG:
	EV = 1046
	gR = m.Env.PyDict_New(m)
	a = m.M
	if gR == 0 {
		yW = EV
		goto ai
	}
	abL = 0
	abM = m.G1
	bbF = *(*int32)(unsafe.Add(a, uint32(abM)+uint32(_consts[96])))
	bbG = *(*int32)(unsafe.Add(a, uint32(abM)+uint32(_consts[123])))
	bbH = m.Env.PyDict_SetItem(m, gR, bbF, bbG)
	a = m.M
	if bbH < abL {
		aQ0 = abL
		goto fe
	}
	zX = 0
	tG = m.G1
	bbI = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[210])))
	bbJ = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[91])))
	bbK = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[1])))
	bbL = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[211])))
	eH = Fn9616(m, tG+907808, zX, bbI, zX, bbJ, bbK, bbL)
	a = m.M
	if eH == zX {
		aQ0 = zX
		goto fe
	}
	bbM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eH)+76)) = gR
	tH = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < tH {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(gR))) = tH + 1
	if tH == 1073741823 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(gR))) = tH
	if tH != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, gR)
	a = m.M
cO:
	bbN = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bbO = m.G16
	bbP = m.G1
	abN = *(*int32)(unsafe.Add(a, uint32(bbP)+uint32(_consts[212])))
	if bbN != bbO {
		goto w8
	}
	bbQ = m.Env.PyDict_SetItem(m, ah, abN, eH)
	a = m.M
	abO = bbQ
w9:
	abP = 0
	if abP <= abO {
		goto xa
	}
	d8 = eH
	d9 = ah
	ea = EV
	eb = 0
	ec = abP
	goto B
w8:
	bbR = m.Env.PyObject_SetItem(m, ah, abN, eH)
	a = m.M
	abO = bbR
	goto w9
xa:
	abQ = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < abQ {
		goto kH
	}
	abR = abQ + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = abR
	if abR != 0 {
		goto kH
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
kH:
	abS = m.G1
	bbS = *(*int32)(unsafe.Add(a, uint32(abS)+uint32(_consts[4])))
	bbT = *(*int32)(unsafe.Add(a, uint32(abS)+uint32(_consts[187])))
	abT = 926
	bbU = m.G8
	ja = Fn9617(m, bbU, bbT, bbS, ah)
	a = m.M
	if ja == 0 {
		yW = abT
		goto ai
	}
	bbV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ja)
	a = m.M
	abU = 0
	abV = m.G1
	bbW = *(*int32)(unsafe.Add(a, uint32(abV)+uint32(_consts[1])))
	bbX = *(*int32)(unsafe.Add(a, uint32(abV)+uint32(_consts[187])))
	bbY = m.Env.PyDict_SetItem(m, bbW, bbX, ja)
	a = m.M
	if !(abU <= bbY) {
		d8 = ja
		d9 = ah
		ea = abT
		eb = 0
		ec = abU
		goto B
	}
	abW = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < abW {
		goto kI
	}
	abX = abW + -1
	*(*int32)(unsafe.Add(a, uint32(ja))) = abX
	if abX != 0 {
		goto kI
	}
	m.Env.X_Py_Dealloc(m, ja)
	a = m.M
kI:
	abY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < abY {
		goto ar
	}
	abZ = abY + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = abZ
	if abZ != 0 {
		goto ar
	}
	ab0 = ah
	goto j8
wE:
	ab1 = 0
	bbZ = m.G1
	bb0 = *(*int32)(unsafe.Add(a, uint32(bbZ)+uint32(_consts[93])))
	bb1 = m.G5
	bb2 = m.Env.PyDict_SetItem(m, bo, bb0, bb1)
	a = m.M
	if bb2 < ab1 {
		d6 = ab1
		goto D
	}
	ab2 = 0
	bb3 = m.G1
	bb4 = *(*int32)(unsafe.Add(a, uint32(bb3)+uint32(_consts[103])))
	bb5 = m.G5
	bb6 = m.Env.PyDict_SetItem(m, bo, bb4, bb5)
	a = m.M
	if bb6 < ab2 {
		d6 = ab2
		goto D
	}
	ab3 = 0
	bb7 = m.G1
	bb8 = *(*int32)(unsafe.Add(a, uint32(bb7)+uint32(_consts[104])))
	bb9 = m.G5
	bca = m.Env.PyDict_SetItem(m, bo, bb8, bb9)
	a = m.M
	if bca < ab3 {
		d6 = ab3
		goto D
	}
	ab4 = 0
	bcb = m.G1
	bcc = *(*int32)(unsafe.Add(a, uint32(bcb)+uint32(_consts[105])))
	bcd = m.G5
	bce = m.Env.PyDict_SetItem(m, bo, bcc, bcd)
	a = m.M
	if bce < ab4 {
		d6 = ab4
		goto D
	}
	ab5 = 0
	bcf = m.G1
	bcg = *(*int32)(unsafe.Add(a, uint32(bcf)+uint32(_consts[106])))
	bch = m.G5
	bci = m.Env.PyDict_SetItem(m, bo, bcg, bch)
	a = m.M
	if bci < ab5 {
		d6 = ab5
		goto D
	}
	ab6 = 0
	bcj = m.G1
	bck = *(*int32)(unsafe.Add(a, uint32(bcj)+uint32(_consts[107])))
	bcl = m.G5
	bcm = m.Env.PyDict_SetItem(m, bo, bck, bcl)
	a = m.M
	if bcm < ab6 {
		d6 = ab6
		goto D
	}
	ab7 = 0
	bcn = m.G1
	bco = *(*int32)(unsafe.Add(a, uint32(bcn)+uint32(_consts[213])))
	bcp = m.G5
	bcq = m.Env.PyDict_SetItem(m, bo, bco, bcp)
	a = m.M
	if bcq < ab7 {
		d6 = ab7
		goto D
	}
	ab8 = 0
	bcr = m.G1
	bcs = *(*int32)(unsafe.Add(a, uint32(bcr)+uint32(_consts[214])))
	bct = m.G5
	bcu = m.Env.PyDict_SetItem(m, bo, bcs, bct)
	a = m.M
	if bcu < ab8 {
		d6 = ab8
		goto D
	}
	EW = 0
	bcv = m.G1
	bcw = *(*int32)(unsafe.Add(a, uint32(bcv)+uint32(_consts[135])))
	bcx = m.G5
	bcy = m.Env.PyDict_SetItem(m, bo, bcw, bcx)
	a = m.M
	if bcy < EW {
		d6 = EW
		goto D
	}
	bc = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if bc == 0 {
		d6 = EW
		goto D
	}
	ab9 = 0
	aca = m.G1
	bcz = *(*int32)(unsafe.Add(a, uint32(aca)+uint32(_consts[93])))
	bcA = *(*int32)(unsafe.Add(a, uint32(aca)+uint32(_consts[108])))
	bcB = m.Env.PyDict_SetItem(m, bc, bcz, bcA)
	a = m.M
	if bcB < ab9 {
		c1 = ab9
		goto w
	}
	acb = 0
	acc = m.G1
	bcC = *(*int32)(unsafe.Add(a, uint32(acc)+uint32(_consts[103])))
	bcD = *(*int32)(unsafe.Add(a, uint32(acc)+uint32(_consts[215])))
	bcE = m.Env.PyDict_SetItem(m, bc, bcC, bcD)
	a = m.M
	if bcE < acb {
		c1 = acb
		goto w
	}
	acd = 0
	ace = m.G1
	bcF = *(*int32)(unsafe.Add(a, uint32(ace)+uint32(_consts[104])))
	bcG = *(*int32)(unsafe.Add(a, uint32(ace)+uint32(_consts[215])))
	bcH = m.Env.PyDict_SetItem(m, bc, bcF, bcG)
	a = m.M
	if bcH < acd {
		c1 = acd
		goto w
	}
	acf = 0
	acg = m.G1
	bcI = *(*int32)(unsafe.Add(a, uint32(acg)+uint32(_consts[105])))
	bcJ = *(*int32)(unsafe.Add(a, uint32(acg)+uint32(_consts[215])))
	bcK = m.Env.PyDict_SetItem(m, bc, bcI, bcJ)
	a = m.M
	if bcK < acf {
		c1 = acf
		goto w
	}
	ach = 0
	aci = m.G1
	bcL = *(*int32)(unsafe.Add(a, uint32(aci)+uint32(_consts[106])))
	bcM = *(*int32)(unsafe.Add(a, uint32(aci)+uint32(_consts[215])))
	bcN = m.Env.PyDict_SetItem(m, bc, bcL, bcM)
	a = m.M
	if bcN < ach {
		c1 = ach
		goto w
	}
	acj = 0
	ack = m.G1
	bcO = *(*int32)(unsafe.Add(a, uint32(ack)+uint32(_consts[107])))
	bcP = *(*int32)(unsafe.Add(a, uint32(ack)+uint32(_consts[215])))
	bcQ = m.Env.PyDict_SetItem(m, bc, bcO, bcP)
	a = m.M
	if bcQ < acj {
		c1 = acj
		goto w
	}
	acl = 0
	acm = m.G1
	bcR = *(*int32)(unsafe.Add(a, uint32(acm)+uint32(_consts[213])))
	bcS = *(*int32)(unsafe.Add(a, uint32(acm)+uint32(_consts[109])))
	bcT = m.Env.PyDict_SetItem(m, bc, bcR, bcS)
	a = m.M
	if bcT < acl {
		c1 = acl
		goto w
	}
	acn = 0
	aco = m.G1
	bcU = *(*int32)(unsafe.Add(a, uint32(aco)+uint32(_consts[214])))
	bcV = *(*int32)(unsafe.Add(a, uint32(aco)+uint32(_consts[109])))
	bcW = m.Env.PyDict_SetItem(m, bc, bcU, bcV)
	a = m.M
	if bcW < acn {
		c1 = acn
		goto w
	}
	acp = 0
	acq = m.G1
	bcX = *(*int32)(unsafe.Add(a, uint32(acq)+uint32(_consts[135])))
	bcY = *(*int32)(unsafe.Add(a, uint32(acq)+uint32(_consts[108])))
	bcZ = m.Env.PyDict_SetItem(m, bc, bcX, bcY)
	a = m.M
	if bcZ < acp {
		c1 = acp
		goto w
	}
	acr = 0
	acs = m.G1
	bc0 = *(*int32)(unsafe.Add(a, uint32(acs)+uint32(_consts[96])))
	bc1 = *(*int32)(unsafe.Add(a, uint32(acs)+uint32(_consts[216])))
	bc2 = m.Env.PyDict_SetItem(m, bc, bc0, bc1)
	a = m.M
	if bc2 < acr {
		c1 = acr
		goto w
	}
	zY = 0
	tI = m.G1
	bc3 = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[217])))
	bc4 = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[91])))
	bc5 = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[1])))
	bc6 = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[218])))
	eI = Fn9616(m, tI+907824, zY, bc3, zY, bc4, bc5, bc6)
	a = m.M
	if eI == zY {
		c1 = zY
		goto w
	}
	bc7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eI)+68)) = bo
	act = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < act {
		goto xb
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = act + 1
xb:
	*(*int32)(unsafe.Add(a, uint32(eI)+76)) = bc
	acu = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < acu {
		goto xc
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = acu + 1
xc:
	acv = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < acv {
		goto kJ
	}
	acw = acv + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = acw
	if acw != 0 {
		goto kJ
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
kJ:
	acx = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < acx {
		goto kK
	}
	acy = acx + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = acy
	if acy != 0 {
		goto kK
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
kK:
	acz = 0
	acA = m.G1
	bc8 = *(*int32)(unsafe.Add(a, uint32(acA)+uint32(_consts[1])))
	bc9 = *(*int32)(unsafe.Add(a, uint32(acA)+uint32(_consts[217])))
	bda = m.Env.PyDict_SetItem(m, bc8, bc9, eI)
	a = m.M
	if !(acz <= bda) {
		b1 = 0
		b2 = O
		b3 = 1053
		b4 = acz
		b5 = eI
		goto o
	}
	acB = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < acB {
		goto kL
	}
	acC = acB + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = acC
	if acC != 0 {
		goto kL
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
kL:
	acD = 1151
	acE = 0
	zZ = m.G1
	bdb = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[4])))
	acF = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[219])))
	bdc = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[91])))
	bdd = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[220])))
	ai = Fn9615(m, acE, bdb, acF, acF, bdc, bdd)
	a = m.M
	if ai == acE {
		ce = O
		cf = acD
		goto q
	}
	gS = m.Env.PyDict_New(m)
	a = m.M
	if gS == 0 {
		yU = acD
		yV = ai
		goto aj
	}
	acG = m.G1
	bde = *(*int32)(unsafe.Add(a, uint32(acG)+uint32(_consts[221])))
	bdf = *(*int32)(unsafe.Add(a, uint32(acG)+uint32(_consts[222])))
	bdg = m.Env.PyDict_SetItem(m, gS, bde, bdf)
	a = m.M
	if bdg < 0 {
		goto fg
	}
	bdh = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bdi = m.G16
	bdj = m.G1
	acH = *(*int32)(unsafe.Add(a, uint32(bdj)+uint32(_consts[95])))
	if bdh != bdi {
		goto xd
	}
	bdk = m.Env.PyDict_SetItem(m, ai, acH, gS)
	a = m.M
	acI = bdk
xe:
	if acI < 0 {
		goto fg
	}
	acJ = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < acJ {
		goto kM
	}
	acK = acJ + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = acK
	if acK != 0 {
		goto kM
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
kM:
	dq = m.Env.PyDict_New(m)
	a = m.M
	if dq != 0 {
		goto xf
	}
	acL = 0
	b1 = acL
	b2 = O
	b3 = 1172
	b4 = acL
	b5 = ai
	goto o
xd:
	bdl = m.Env.PyObject_SetItem(m, ai, acH, gS)
	a = m.M
	acI = bdl
	goto xe
xf:
	acM = m.G1
	bdm = *(*int32)(unsafe.Add(a, uint32(acM)+uint32(_consts[58])))
	bdn = *(*int32)(unsafe.Add(a, uint32(acM)+uint32(_consts[195])))
	bdo = m.Env.PyDict_SetItem(m, dq, bdm, bdn)
	a = m.M
	if bdo < 0 {
		goto aL
	}
	acN = m.G1
	bdp = *(*int32)(unsafe.Add(a, uint32(acN)+uint32(_consts[194])))
	bdq = *(*int32)(unsafe.Add(a, uint32(acN)+uint32(_consts[200])))
	bdr = m.Env.PyDict_SetItem(m, dq, bdp, bdq)
	a = m.M
	if bdr < 0 {
		goto aL
	}
	acO = m.G1
	bds = *(*int32)(unsafe.Add(a, uint32(acO)+uint32(_consts[96])))
	bdt = *(*int32)(unsafe.Add(a, uint32(acO)+uint32(_consts[80])))
	bdu = m.Env.PyDict_SetItem(m, dq, bds, bdt)
	a = m.M
	if bdu < 0 {
		goto aL
	}
	tJ = m.G1
	EX = 0
	bdv = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[223])))
	bdw = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[91])))
	bdx = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[1])))
	bdy = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[224])))
	eJ = Fn9616(m, tJ+907840, EX, bdv, EX, bdw, bdx, bdy)
	a = m.M
	if eJ == EX {
		goto aL
	}
	bdz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eJ)+76)) = dq
	tK = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < tK {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = tK + 1
	if tK == 1073741823 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = tK
	if tK != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
cP:
	bdA = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bdB = m.G16
	bdC = m.G1
	acP = *(*int32)(unsafe.Add(a, uint32(bdC)+uint32(_consts[203])))
	if bdA != bdB {
		goto xg
	}
	bdD = m.Env.PyDict_SetItem(m, ai, acP, eJ)
	a = m.M
	acQ = bdD
xh:
	acR = 0
	if acR <= acQ {
		goto xi
	}
	sc = 0
	sd = eJ
	se = 1172
	sf = ai
	sg = acR
	goto ab
xg:
	bdE = m.Env.PyObject_SetItem(m, ai, acP, eJ)
	a = m.M
	acQ = bdE
	goto xh
xi:
	acS = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < acS {
		goto kN
	}
	acT = acS + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = acT
	if acT != 0 {
		goto kN
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
kN:
	dr = m.Env.PyDict_New(m)
	a = m.M
	if dr == 0 {
		acU = 0
		b1 = acU
		b2 = O
		b3 = 1180
		b4 = acU
		b5 = ai
		goto o
	}
	acV = 0
	acW = m.G1
	bdF = *(*int32)(unsafe.Add(a, uint32(acW)+uint32(_consts[192])))
	bdG = *(*int32)(unsafe.Add(a, uint32(acW)+uint32(_consts[205])))
	bdH = m.Env.PyDict_SetItem(m, dr, bdF, bdG)
	a = m.M
	if bdH < acV {
		CH = acV
		goto aM
	}
	acX = 0
	acY = m.G1
	bdI = *(*int32)(unsafe.Add(a, uint32(acY)+uint32(_consts[194])))
	bdJ = *(*int32)(unsafe.Add(a, uint32(acY)+uint32(_consts[74])))
	bdK = m.Env.PyDict_SetItem(m, dr, bdI, bdJ)
	a = m.M
	if bdK < acX {
		CH = acX
		goto aM
	}
	acZ = 0
	ac0 = m.G1
	bdL = *(*int32)(unsafe.Add(a, uint32(ac0)+uint32(_consts[96])))
	bdM = *(*int32)(unsafe.Add(a, uint32(ac0)+uint32(_consts[195])))
	bdN = m.Env.PyDict_SetItem(m, dr, bdL, bdM)
	a = m.M
	if bdN < acZ {
		CH = acZ
		goto aM
	}
	z0 = 0
	tL = m.G1
	bdO = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[225])))
	bdP = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[91])))
	bdQ = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[1])))
	bdR = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[226])))
	eK = Fn9616(m, tL+907856, z0, bdO, z0, bdP, bdQ, bdR)
	a = m.M
	if eK == z0 {
		CH = z0
		goto aM
	}
	bdS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eK)+76)) = dr
	tM = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < tM {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = tM + 1
	if tM == 1073741823 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = tM
	if tM != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
cQ:
	bdT = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bdU = m.G16
	bdV = m.G1
	ac1 = *(*int32)(unsafe.Add(a, uint32(bdV)+uint32(_consts[198])))
	if bdT != bdU {
		goto xj
	}
	bdW = m.Env.PyDict_SetItem(m, ai, ac1, eK)
	a = m.M
	ac2 = bdW
xk:
	ac3 = 0
	if ac3 <= ac2 {
		goto xl
	}
	tN = 0
	c = eK
	d = b
	e = tN
	f = ac3
	g = 1180
	h = ai
	i = tN
	j = tN
	k = tN
	l = tN
	goto a
xj:
	bdX = m.Env.PyObject_SetItem(m, ai, ac1, eK)
	a = m.M
	ac2 = bdX
	goto xk
xl:
	ac4 = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < ac4 {
		goto kO
	}
	ac5 = ac4 + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = ac5
	if ac5 != 0 {
		goto kO
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
kO:
	gT = m.Env.PyDict_New(m)
	a = m.M
	if gT == 0 {
		ac6 = 0
		b1 = ac6
		b2 = O
		b3 = 1186
		b4 = ac6
		b5 = ai
		goto o
	}
	ac7 = m.G1
	bdY = *(*int32)(unsafe.Add(a, uint32(ac7)+uint32(_consts[96])))
	bdZ = *(*int32)(unsafe.Add(a, uint32(ac7)+uint32(_consts[97])))
	bd0 = m.Env.PyDict_SetItem(m, gT, bdY, bdZ)
	a = m.M
	if bd0 < 0 {
		goto fh
	}
	tO = m.G1
	EY = 0
	bd1 = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[227])))
	bd2 = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[91])))
	bd3 = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[1])))
	bd4 = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[228])))
	eL = Fn9616(m, tO+907872, EY, bd1, EY, bd2, bd3, bd4)
	a = m.M
	if eL == EY {
		goto fh
	}
	bd5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eL)+76)) = gT
	tP = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < tP {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(gT))) = tP + 1
	if tP == 1073741823 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(gT))) = tP
	if tP != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
cR:
	bd6 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bd7 = m.G16
	bd8 = m.G1
	ac8 = *(*int32)(unsafe.Add(a, uint32(bd8)+uint32(_consts[100])))
	if bd6 != bd7 {
		goto xm
	}
	bd9 = m.Env.PyDict_SetItem(m, ai, ac8, eL)
	a = m.M
	ac9 = bd9
xn:
	ada = 0
	if ada <= ac9 {
		goto xo
	}
	sc = 0
	sd = eL
	se = 1186
	sf = ai
	sg = ada
	goto ab
xm:
	bea = m.Env.PyObject_SetItem(m, ai, ac8, eL)
	a = m.M
	ac9 = bea
	goto xn
xo:
	adb = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < adb {
		goto kP
	}
	adc = adb + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = adc
	if adc != 0 {
		goto kP
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
kP:
	add = m.G1
	beb = *(*int32)(unsafe.Add(a, uint32(add)+uint32(_consts[4])))
	bec = *(*int32)(unsafe.Add(a, uint32(add)+uint32(_consts[219])))
	bed = m.G8
	cy = Fn9617(m, bed, bec, beb, ai)
	a = m.M
	if cy == 0 {
		ade = 0
		b1 = ade
		b2 = O
		b3 = 1151
		b4 = ade
		b5 = ai
		goto o
	}
	bee = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cy)
	a = m.M
	tQ = 1150
	EZ = 0
	bef = m.G1
	beg = *(*int32)(unsafe.Add(a, uint32(bef)+uint32(_consts[17])))
	gU = Fn9611(m, beg)
	a = m.M
	if gU == EZ {
		CD = cy
		CE = tQ
		CF = ai
		CG = EZ
		goto aN
	}
	beh = m.G1
	adf = *(*int32)(unsafe.Add(a, uint32(beh)+uint32(_consts[101])))
	bei = *(*int32)(unsafe.Add(a, uint32(gU)+4))
	adg = *(*int32)(unsafe.Add(a, uint32(bei)+72))
	if adg == 0 {
		goto xp
	}
	bej = m.T0[adg].(func(*base.Module, int32, int32) int32)(m, gU, adf)
	a = m.M
	jb = bej
xq:
	if jb != 0 {
		goto xr
	}
	tR = 0
	D = tR
	E = tR
	A = cy
	F = gU
	G = tR
	H = tQ
	I = ai
	J = tR
	K = tR
	L = EZ
	goto c
xp:
	bek = m.Env.PyObject_GetAttr(m, gU, adf)
	a = m.M
	jb = bek
	goto xq
xr:
	adh = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < adh {
		goto kQ
	}
	adi = adh + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = adi
	if adi != 0 {
		goto kQ
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
kQ:
	bel = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bel
	E0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E0
	bem = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(bem)+uint32(_consts[229])))
	if jc == 0 {
		sc = E0
		sd = cy
		se = tQ
		sf = ai
		sg = jb
		goto ab
	}
	adj = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < adj {
		goto xs
	}
	*(*int32)(unsafe.Add(a, uint32(jc))) = adj + 1
xs:
	tS = m.Env.PyObject_Vectorcall(m, jb, b+68, int32(-2147483648), jc)
	a = m.M
	adk = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < adk {
		goto kR
	}
	adl = adk + -1
	*(*int32)(unsafe.Add(a, uint32(jc))) = adl
	if adl != 0 {
		goto kR
	}
	m.Env.X_Py_Dealloc(m, jc)
	a = m.M
kR:
	adm = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < adm {
		goto kS
	}
	adn = adm + -1
	*(*int32)(unsafe.Add(a, uint32(jb))) = adn
	if adn != 0 {
		goto kS
	}
	m.Env.X_Py_Dealloc(m, jb)
	a = m.M
kS:
	if tS == 0 {
		sc = E0
		sd = cy
		se = tQ
		sf = ai
		sg = 0
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cy
	ado = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ado
	n3 = Fn9612(m, tS, b+68, -2147483647)
	a = m.M
	adp = *(*int32)(unsafe.Add(a, uint32(tS)))
	if 1073741823 < adp {
		goto kT
	}
	adq = adp + -1
	*(*int32)(unsafe.Add(a, uint32(tS))) = adq
	if adq != 0 {
		goto kT
	}
	m.Env.X_Py_Dealloc(m, tS)
	a = m.M
kT:
	if n3 == 0 {
		CD = cy
		CE = tQ
		CF = ai
		CG = ado
		goto aN
	}
	adr = 0
	ads = m.G1
	ben = *(*int32)(unsafe.Add(a, uint32(ads)+uint32(_consts[1])))
	beo = *(*int32)(unsafe.Add(a, uint32(ads)+uint32(_consts[219])))
	bep = m.Env.PyDict_SetItem(m, ben, beo, n3)
	a = m.M
	if !(adr <= bep) {
		sc = n3
		sd = cy
		se = 1151
		sf = ai
		sg = adr
		goto ab
	}
	adt = *(*int32)(unsafe.Add(a, uint32(n3)))
	if 1073741823 < adt {
		goto kU
	}
	adu = adt + -1
	*(*int32)(unsafe.Add(a, uint32(n3))) = adu
	if adu != 0 {
		goto kU
	}
	m.Env.X_Py_Dealloc(m, n3)
	a = m.M
kU:
	adv = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < adv {
		goto kV
	}
	adw = adv + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = adw
	if adw != 0 {
		goto kV
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
kV:
	adx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < adx {
		goto kW
	}
	ady = adx + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ady
	if ady != 0 {
		goto kW
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
kW:
	adz = 1190
	beq = m.G1
	ber = *(*int32)(unsafe.Add(a, uint32(beq)+uint32(_consts[41])))
	ds = Fn9611(m, ber)
	a = m.M
	if ds == 0 {
		ce = O
		cf = adz
		goto q
	}
	bes = m.G1
	bet = *(*int32)(unsafe.Add(a, uint32(bes)+uint32(_consts[49])))
	gV = Fn9611(m, bet)
	a = m.M
	if gV == 0 {
		yU = adz
		yV = ds
		goto aj
	}
	E1 = 1190
	beu = m.G1
	bev = *(*int32)(unsafe.Add(a, uint32(beu)+uint32(_consts[219])))
	tT = Fn9611(m, bev)
	a = m.M
	if tT == 0 {
		K9 = gV
		La = E1
		Lb = ds
		goto bY
	}
	E2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E2
	bew = m.G1
	bex = *(*int32)(unsafe.Add(a, uint32(bew)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bex
	n4 = Fn9612(m, tT, b+68, -2147483647)
	a = m.M
	adA = *(*int32)(unsafe.Add(a, uint32(tT)))
	if 1073741823 < adA {
		goto kX
	}
	adB = adA + -1
	*(*int32)(unsafe.Add(a, uint32(tT))) = adB
	if adB != 0 {
		goto kX
	}
	m.Env.X_Py_Dealloc(m, tT)
	a = m.M
kX:
	if n4 == 0 {
		CD = gV
		CE = E1
		CF = ds
		CG = E2
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gV
	n5 = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if n5 == 0 {
		si = n4
		sj = gV
		sk = E1
		sl = ds
		sm = E2
		goto aa
	}
	adC = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < adC {
		goto kY
	}
	adD = adC + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = adD
	if adD != 0 {
		goto kY
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
kY:
	adE = *(*int32)(unsafe.Add(a, uint32(n4)))
	if 1073741823 < adE {
		goto kZ
	}
	adF = adE + -1
	*(*int32)(unsafe.Add(a, uint32(n4))) = adF
	if adF != 0 {
		goto kZ
	}
	m.Env.X_Py_Dealloc(m, n4)
	a = m.M
kZ:
	n6 = Fn9618(m, ds, n5)
	a = m.M
	if n6 == 0 {
		yO = 0
		yP = n5
		yQ = 1190
		yR = ds
		goto ak
	}
	adG = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < adG {
		goto k0
	}
	adH = adG + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = adH
	if adH != 0 {
		goto k0
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
k0:
	adI = *(*int32)(unsafe.Add(a, uint32(n5)))
	if 1073741823 < adI {
		goto k1
	}
	adJ = adI + -1
	*(*int32)(unsafe.Add(a, uint32(n5))) = adJ
	if adJ != 0 {
		goto k1
	}
	m.Env.X_Py_Dealloc(m, n5)
	a = m.M
k1:
	adK = 0
	adL = m.G1
	bey = *(*int32)(unsafe.Add(a, uint32(adL)+uint32(_consts[1])))
	bez = *(*int32)(unsafe.Add(a, uint32(adL)+uint32(_consts[231])))
	beA = m.Env.PyDict_SetItem(m, bey, bez, n6)
	a = m.M
	if !(adK <= beA) {
		n7 = 0
		c = n6
		d = b
		e = n7
		f = adK
		g = 1190
		h = n7
		i = n7
		j = n7
		k = n7
		l = n7
		goto a
	}
	adM = *(*int32)(unsafe.Add(a, uint32(n6)))
	if 1073741823 < adM {
		goto k2
	}
	adN = adM + -1
	*(*int32)(unsafe.Add(a, uint32(n6))) = adN
	if adN != 0 {
		goto k2
	}
	m.Env.X_Py_Dealloc(m, n6)
	a = m.M
k2:
	beB = m.G1
	beC = *(*int32)(unsafe.Add(a, uint32(beB)+uint32(_consts[41])))
	jd = Fn9611(m, beC)
	a = m.M
	if jd == 0 {
		bF = O
		bG = 1204
		bH = 0
		goto l
	}
	adO = 1204
	beD = m.G1
	beE = *(*int32)(unsafe.Add(a, uint32(beD)+uint32(_consts[49])))
	je = Fn9611(m, beE)
	a = m.M
	if je == 0 {
		aQQ = 0
		goto fj
	}
	beF = m.G1
	beG = *(*int32)(unsafe.Add(a, uint32(beF)+uint32(_consts[219])))
	tU = Fn9611(m, beG)
	a = m.M
	if tU == 0 {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	beH = m.G1
	beI = *(*int32)(unsafe.Add(a, uint32(beH)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = beI
	n8 = Fn9612(m, tU, b+68, -2147483647)
	a = m.M
	adP = *(*int32)(unsafe.Add(a, uint32(tU)))
	if 1073741823 < adP {
		goto k3
	}
	adQ = adP + -1
	*(*int32)(unsafe.Add(a, uint32(tU))) = adQ
	if adQ != 0 {
		goto k3
	}
	m.Env.X_Py_Dealloc(m, tU)
	a = m.M
k3:
	if n8 == 0 {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = je
	n9 = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if n9 == 0 {
		aQS = 0
		aQT = je
		aQU = n8
		goto fi
	}
	adR = *(*int32)(unsafe.Add(a, uint32(je)))
	if 1073741823 < adR {
		goto k4
	}
	adS = adR + -1
	*(*int32)(unsafe.Add(a, uint32(je))) = adS
	if adS != 0 {
		goto k4
	}
	m.Env.X_Py_Dealloc(m, je)
	a = m.M
k4:
	adT = *(*int32)(unsafe.Add(a, uint32(n8)))
	if 1073741823 < adT {
		goto k5
	}
	adU = adT + -1
	*(*int32)(unsafe.Add(a, uint32(n8))) = adU
	if adU != 0 {
		goto k5
	}
	m.Env.X_Py_Dealloc(m, n8)
	a = m.M
k5:
	oa = Fn9618(m, jd, n9)
	a = m.M
	if oa == 0 {
		ob = 0
		c = jd
		d = b
		e = n9
		f = ob
		g = adO
		h = ob
		i = ob
		j = ob
		k = ob
		l = ob
		goto a
	}
	adV = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < adV {
		goto k6
	}
	adW = adV + -1
	*(*int32)(unsafe.Add(a, uint32(jd))) = adW
	if adW != 0 {
		goto k6
	}
	m.Env.X_Py_Dealloc(m, jd)
	a = m.M
k6:
	adX = *(*int32)(unsafe.Add(a, uint32(n9)))
	if 1073741823 < adX {
		goto k7
	}
	adY = adX + -1
	*(*int32)(unsafe.Add(a, uint32(n9))) = adY
	if adY != 0 {
		goto k7
	}
	m.Env.X_Py_Dealloc(m, n9)
	a = m.M
k7:
	adZ = 0
	ad0 = m.G1
	beJ = *(*int32)(unsafe.Add(a, uint32(ad0)+uint32(_consts[1])))
	beK = *(*int32)(unsafe.Add(a, uint32(ad0)+uint32(_consts[233])))
	beL = m.Env.PyDict_SetItem(m, beJ, beK, oa)
	a = m.M
	if !(adZ <= beL) {
		b1 = 0
		b2 = O
		b3 = 1204
		b4 = adZ
		b5 = oa
		goto o
	}
	ad1 = *(*int32)(unsafe.Add(a, uint32(oa)))
	if 1073741823 < ad1 {
		goto k8
	}
	ad2 = ad1 + -1
	*(*int32)(unsafe.Add(a, uint32(oa))) = ad2
	if ad2 != 0 {
		goto k8
	}
	m.Env.X_Py_Dealloc(m, oa)
	a = m.M
k8:
	E3 = 1218
	beM = m.G1
	beN = *(*int32)(unsafe.Add(a, uint32(beM)+uint32(_consts[41])))
	eM = Fn9611(m, beN)
	a = m.M
	if eM == 0 {
		ce = O
		cf = E3
		goto q
	}
	beO = m.G1
	beP = *(*int32)(unsafe.Add(a, uint32(beO)+uint32(_consts[49])))
	jf = Fn9611(m, beP)
	a = m.M
	if jf == 0 {
		yU = E3
		yV = eM
		goto aj
	}
	beQ = m.G1
	beR = *(*int32)(unsafe.Add(a, uint32(beQ)+uint32(_consts[219])))
	tV = Fn9611(m, beR)
	a = m.M
	if tV == 0 {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	beS = m.G1
	beT = *(*int32)(unsafe.Add(a, uint32(beS)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = beT
	oc = Fn9612(m, tV, b+68, -2147483647)
	a = m.M
	ad3 = *(*int32)(unsafe.Add(a, uint32(tV)))
	if 1073741823 < ad3 {
		goto k9
	}
	ad4 = ad3 + -1
	*(*int32)(unsafe.Add(a, uint32(tV))) = ad4
	if ad4 != 0 {
		goto k9
	}
	m.Env.X_Py_Dealloc(m, tV)
	a = m.M
k9:
	if oc == 0 {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oc
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jf
	od = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if od == 0 {
		tW = 0
		c = oc
		d = b
		e = jf
		f = tW
		g = 1218
		h = eM
		i = tW
		j = tW
		k = tW
		l = tW
		goto a
	}
	ad5 = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < ad5 {
		goto la
	}
	ad6 = ad5 + -1
	*(*int32)(unsafe.Add(a, uint32(jf))) = ad6
	if ad6 != 0 {
		goto la
	}
	m.Env.X_Py_Dealloc(m, jf)
	a = m.M
la:
	ad7 = *(*int32)(unsafe.Add(a, uint32(oc)))
	if 1073741823 < ad7 {
		goto lb
	}
	ad8 = ad7 + -1
	*(*int32)(unsafe.Add(a, uint32(oc))) = ad8
	if ad8 != 0 {
		goto lb
	}
	m.Env.X_Py_Dealloc(m, oc)
	a = m.M
lb:
	oe = Fn9618(m, eM, od)
	a = m.M
	if oe == 0 {
		K9 = od
		La = 1218
		Lb = eM
		goto bY
	}
	ad9 = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < ad9 {
		goto lc
	}
	aea = ad9 + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = aea
	if aea != 0 {
		goto lc
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
lc:
	aeb = *(*int32)(unsafe.Add(a, uint32(od)))
	if 1073741823 < aeb {
		goto ld
	}
	aec = aeb + -1
	*(*int32)(unsafe.Add(a, uint32(od))) = aec
	if aec != 0 {
		goto ld
	}
	m.Env.X_Py_Dealloc(m, od)
	a = m.M
ld:
	aed = 0
	aee = m.G1
	beU = *(*int32)(unsafe.Add(a, uint32(aee)+uint32(_consts[1])))
	beV = *(*int32)(unsafe.Add(a, uint32(aee)+uint32(_consts[235])))
	beW = m.Env.PyDict_SetItem(m, beU, beV, oe)
	a = m.M
	if !(aed <= beW) {
		of = 0
		c = oe
		d = b
		e = of
		f = aed
		g = 1218
		h = of
		i = of
		j = of
		k = of
		l = of
		goto a
	}
	aef = *(*int32)(unsafe.Add(a, uint32(oe)))
	if 1073741823 < aef {
		goto le
	}
	aeg = aef + -1
	*(*int32)(unsafe.Add(a, uint32(oe))) = aeg
	if aeg != 0 {
		goto le
	}
	m.Env.X_Py_Dealloc(m, oe)
	a = m.M
le:
	beX = m.G1
	beY = *(*int32)(unsafe.Add(a, uint32(beX)+uint32(_consts[41])))
	eN = Fn9611(m, beY)
	a = m.M
	if eN == 0 {
		bF = O
		bG = 1232
		bH = 0
		goto l
	}
	beZ = m.G1
	be0 = *(*int32)(unsafe.Add(a, uint32(beZ)+uint32(_consts[49])))
	gW = Fn9611(m, be0)
	a = m.M
	if gW != 0 {
		goto xt
	}
	aeo = 0
	aep = 1232
xu:
	oj = 0
	c = eN
	d = b
	e = oj
	f = aeo
	g = aep
	h = oj
	i = oj
	j = oj
	k = oj
	l = oj
	goto a
xv:
	aeq = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < aeq {
		goto lf
	}
	aer = aeq + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = aer
	if aer != 0 {
		goto lf
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
lf:
	aes = *(*int32)(unsafe.Add(a, uint32(oh)))
	if 1073741823 < aes {
		goto lg
	}
	aet = aes + -1
	*(*int32)(unsafe.Add(a, uint32(oh))) = aet
	if aet != 0 {
		goto lg
	}
	m.Env.X_Py_Dealloc(m, oh)
	a = m.M
lg:
	aeu = 0
	aev = m.G1
	be5 = *(*int32)(unsafe.Add(a, uint32(aev)+uint32(_consts[1])))
	be6 = *(*int32)(unsafe.Add(a, uint32(aev)+uint32(_consts[236])))
	be7 = m.Env.PyDict_SetItem(m, be5, be6, oi)
	a = m.M
	if aeu <= be7 {
		goto xw
	}
	b1 = 0
	b2 = O
	b3 = 1232
	b4 = aeu
	b5 = oi
	goto o
xt:
	E4 = 1232
	be1 = m.G1
	be2 = *(*int32)(unsafe.Add(a, uint32(be1)+uint32(_consts[219])))
	tX = Fn9611(m, be2)
	a = m.M
	if tX == 0 {
		aeh = 0
		Df = eN
		Dg = gW
		Dh = E4
		Di = aeh
		Dj = aeh
		goto bH
	}
	E5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E5
	be3 = m.G1
	be4 = *(*int32)(unsafe.Add(a, uint32(be3)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be4
	og = Fn9612(m, tX, b+68, -2147483647)
	a = m.M
	aei = *(*int32)(unsafe.Add(a, uint32(tX)))
	if 1073741823 < aei {
		goto lh
	}
	aej = aei + -1
	*(*int32)(unsafe.Add(a, uint32(tX))) = aej
	if aej != 0 {
		goto lh
	}
	m.Env.X_Py_Dealloc(m, tX)
	a = m.M
lh:
	if og == 0 {
		d8 = eN
		d9 = gW
		ea = E4
		eb = 0
		ec = E5
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = og
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gW
	oh = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if oh == 0 {
		tY = 0
		D = eN
		E = tY
		A = gW
		F = tY
		G = tY
		H = E4
		I = og
		J = tY
		K = tY
		L = E5
		goto c
	}
	aek = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < aek {
		goto li
	}
	ael = aek + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = ael
	if ael != 0 {
		goto li
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
li:
	aem = *(*int32)(unsafe.Add(a, uint32(og)))
	if 1073741823 < aem {
		goto lj
	}
	aen = aem + -1
	*(*int32)(unsafe.Add(a, uint32(og))) = aen
	if aen != 0 {
		goto lj
	}
	m.Env.X_Py_Dealloc(m, og)
	a = m.M
lj:
	oi = Fn9618(m, eN, oh)
	a = m.M
	if oi != 0 {
		goto xv
	}
	aeo = oh
	aep = 1232
	goto xu
xw:
	aew = *(*int32)(unsafe.Add(a, uint32(oi)))
	if 1073741823 < aew {
		goto lk
	}
	aex = aew + -1
	*(*int32)(unsafe.Add(a, uint32(oi))) = aex
	if aex != 0 {
		goto lk
	}
	m.Env.X_Py_Dealloc(m, oi)
	a = m.M
lk:
	aey = 1246
	be8 = m.G1
	be9 = *(*int32)(unsafe.Add(a, uint32(be8)+uint32(_consts[41])))
	eO = Fn9611(m, be9)
	a = m.M
	if eO == 0 {
		ce = O
		cf = aey
		goto q
	}
	bfa = m.G1
	bfb = *(*int32)(unsafe.Add(a, uint32(bfa)+uint32(_consts[49])))
	jg = Fn9611(m, bfb)
	a = m.M
	if jg == 0 {
		yU = aey
		yV = eO
		goto aj
	}
	bfc = m.G1
	bfd = *(*int32)(unsafe.Add(a, uint32(bfc)+uint32(_consts[219])))
	tZ = Fn9611(m, bfd)
	a = m.M
	if tZ == 0 {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bfe = m.G1
	bff = *(*int32)(unsafe.Add(a, uint32(bfe)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bff
	ok = Fn9612(m, tZ, b+68, -2147483647)
	a = m.M
	aez = *(*int32)(unsafe.Add(a, uint32(tZ)))
	if 1073741823 < aez {
		goto ll
	}
	aeA = aez + -1
	*(*int32)(unsafe.Add(a, uint32(tZ))) = aeA
	if aeA != 0 {
		goto ll
	}
	m.Env.X_Py_Dealloc(m, tZ)
	a = m.M
ll:
	if ok == 0 {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ok
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jg
	ol = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if ol == 0 {
		t0 = 0
		c = ok
		d = b
		e = t0
		f = jg
		g = 1246
		h = eO
		i = t0
		j = t0
		k = t0
		l = t0
		goto a
	}
	aeB = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < aeB {
		goto lm
	}
	aeC = aeB + -1
	*(*int32)(unsafe.Add(a, uint32(jg))) = aeC
	if aeC != 0 {
		goto lm
	}
	m.Env.X_Py_Dealloc(m, jg)
	a = m.M
lm:
	aeD = *(*int32)(unsafe.Add(a, uint32(ok)))
	if 1073741823 < aeD {
		goto ln
	}
	aeE = aeD + -1
	*(*int32)(unsafe.Add(a, uint32(ok))) = aeE
	if aeE != 0 {
		goto ln
	}
	m.Env.X_Py_Dealloc(m, ok)
	a = m.M
ln:
	om = Fn9618(m, eO, ol)
	a = m.M
	if om == 0 {
		E6 = 0
		aSg = E6
		aSh = O
		aSi = E6
		aSj = 1246
		aSk = E6
		aSl = ol
		aSm = eO
		goto eR
	}
	aeF = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < aeF {
		goto lo
	}
	aeG = aeF + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = aeG
	if aeG != 0 {
		goto lo
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
lo:
	aeH = *(*int32)(unsafe.Add(a, uint32(ol)))
	if 1073741823 < aeH {
		goto lp
	}
	aeI = aeH + -1
	*(*int32)(unsafe.Add(a, uint32(ol))) = aeI
	if aeI != 0 {
		goto lp
	}
	m.Env.X_Py_Dealloc(m, ol)
	a = m.M
lp:
	aeJ = 0
	aeK = m.G1
	bfg = *(*int32)(unsafe.Add(a, uint32(aeK)+uint32(_consts[1])))
	bfh = *(*int32)(unsafe.Add(a, uint32(aeK)+uint32(_consts[239])))
	bfi = m.Env.PyDict_SetItem(m, bfg, bfh, om)
	a = m.M
	if !(aeJ <= bfi) {
		on = 0
		c = om
		d = b
		e = on
		f = aeJ
		g = 1246
		h = on
		i = on
		j = on
		k = on
		l = on
		goto a
	}
	aeL = *(*int32)(unsafe.Add(a, uint32(om)))
	if 1073741823 < aeL {
		goto lq
	}
	aeM = aeL + -1
	*(*int32)(unsafe.Add(a, uint32(om))) = aeM
	if aeM != 0 {
		goto lq
	}
	m.Env.X_Py_Dealloc(m, om)
	a = m.M
lq:
	bfj = m.G1
	bfk = *(*int32)(unsafe.Add(a, uint32(bfj)+uint32(_consts[41])))
	jh = Fn9611(m, bfk)
	a = m.M
	if jh == 0 {
		bF = O
		bG = 1260
		bH = 0
		goto l
	}
	bfl = m.G1
	bfm = *(*int32)(unsafe.Add(a, uint32(bfl)+uint32(_consts[49])))
	gX = Fn9611(m, bfm)
	a = m.M
	if gX == 0 {
		E7 = 0
		Cy = E7
		Cz = E7
		CA = E7
		goto aO
	}
	bfn = m.G1
	bfo = *(*int32)(unsafe.Add(a, uint32(bfn)+uint32(_consts[219])))
	t1 = Fn9611(m, bfo)
	a = m.M
	if t1 == 0 {
		aeN = 0
		Cy = gX
		Cz = aeN
		CA = aeN
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bfp = m.G1
	bfq = *(*int32)(unsafe.Add(a, uint32(bfp)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bfq
	oo = Fn9612(m, t1, b+68, -2147483647)
	a = m.M
	aeO = *(*int32)(unsafe.Add(a, uint32(t1)))
	if 1073741823 < aeO {
		goto lr
	}
	aeP = aeO + -1
	*(*int32)(unsafe.Add(a, uint32(t1))) = aeP
	if aeP != 0 {
		goto lr
	}
	m.Env.X_Py_Dealloc(m, t1)
	a = m.M
lr:
	if oo == 0 {
		aeQ = 0
		Cy = gX
		Cz = aeQ
		CA = aeQ
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oo
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gX
	op = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if op == 0 {
		Cy = gX
		Cz = 0
		CA = oo
		goto aO
	}
	aeR = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < aeR {
		goto ls
	}
	aeS = aeR + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = aeS
	if aeS != 0 {
		goto ls
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
ls:
	aeT = *(*int32)(unsafe.Add(a, uint32(oo)))
	if 1073741823 < aeT {
		goto lt
	}
	aeU = aeT + -1
	*(*int32)(unsafe.Add(a, uint32(oo))) = aeU
	if aeU != 0 {
		goto lt
	}
	m.Env.X_Py_Dealloc(m, oo)
	a = m.M
lt:
	oq = Fn9618(m, jh, op)
	a = m.M
	if oq == 0 {
		aeV = 0
		Df = jh
		Dg = op
		Dh = 1260
		Di = aeV
		Dj = aeV
		goto bH
	}
	aeW = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < aeW {
		goto lu
	}
	aeX = aeW + -1
	*(*int32)(unsafe.Add(a, uint32(jh))) = aeX
	if aeX != 0 {
		goto lu
	}
	m.Env.X_Py_Dealloc(m, jh)
	a = m.M
lu:
	aeY = *(*int32)(unsafe.Add(a, uint32(op)))
	if 1073741823 < aeY {
		goto lv
	}
	aeZ = aeY + -1
	*(*int32)(unsafe.Add(a, uint32(op))) = aeZ
	if aeZ != 0 {
		goto lv
	}
	m.Env.X_Py_Dealloc(m, op)
	a = m.M
lv:
	ae0 = 0
	ae1 = m.G1
	bfr = *(*int32)(unsafe.Add(a, uint32(ae1)+uint32(_consts[1])))
	bfs = *(*int32)(unsafe.Add(a, uint32(ae1)+uint32(_consts[241])))
	bft = m.Env.PyDict_SetItem(m, bfr, bfs, oq)
	a = m.M
	if !(ae0 <= bft) {
		b1 = 0
		b2 = O
		b3 = 1260
		b4 = ae0
		b5 = oq
		goto o
	}
	ae2 = *(*int32)(unsafe.Add(a, uint32(oq)))
	if 1073741823 < ae2 {
		goto lw
	}
	ae3 = ae2 + -1
	*(*int32)(unsafe.Add(a, uint32(oq))) = ae3
	if ae3 != 0 {
		goto lw
	}
	m.Env.X_Py_Dealloc(m, oq)
	a = m.M
lw:
	ae4 = 1274
	bfu = m.G1
	bfv = *(*int32)(unsafe.Add(a, uint32(bfu)+uint32(_consts[41])))
	dt = Fn9611(m, bfv)
	a = m.M
	if dt == 0 {
		ce = O
		cf = ae4
		goto q
	}
	bfw = m.G1
	bfx = *(*int32)(unsafe.Add(a, uint32(bfw)+uint32(_consts[49])))
	gY = Fn9611(m, bfx)
	a = m.M
	if gY == 0 {
		yU = ae4
		yV = dt
		goto aj
	}
	E8 = 1274
	bfy = m.G1
	bfz = *(*int32)(unsafe.Add(a, uint32(bfy)+uint32(_consts[219])))
	t2 = Fn9611(m, bfz)
	a = m.M
	if t2 == 0 {
		K9 = gY
		La = E8
		Lb = dt
		goto bY
	}
	E9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E9
	bfA = m.G1
	bfB = *(*int32)(unsafe.Add(a, uint32(bfA)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bfB
	or = Fn9612(m, t2, b+68, -2147483647)
	a = m.M
	ae5 = *(*int32)(unsafe.Add(a, uint32(t2)))
	if 1073741823 < ae5 {
		goto lx
	}
	ae6 = ae5 + -1
	*(*int32)(unsafe.Add(a, uint32(t2))) = ae6
	if ae6 != 0 {
		goto lx
	}
	m.Env.X_Py_Dealloc(m, t2)
	a = m.M
lx:
	if or == 0 {
		CD = gY
		CE = E8
		CF = dt
		CG = E9
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = or
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gY
	os = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if os == 0 {
		si = or
		sj = gY
		sk = E8
		sl = dt
		sm = E9
		goto aa
	}
	ae7 = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < ae7 {
		goto ly
	}
	ae8 = ae7 + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = ae8
	if ae8 != 0 {
		goto ly
	}
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
ly:
	ae9 = *(*int32)(unsafe.Add(a, uint32(or)))
	if 1073741823 < ae9 {
		goto lz
	}
	afa = ae9 + -1
	*(*int32)(unsafe.Add(a, uint32(or))) = afa
	if afa != 0 {
		goto lz
	}
	m.Env.X_Py_Dealloc(m, or)
	a = m.M
lz:
	ot = Fn9618(m, dt, os)
	a = m.M
	if ot == 0 {
		yO = 0
		yP = os
		yQ = 1274
		yR = dt
		goto ak
	}
	afb = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < afb {
		goto lA
	}
	afc = afb + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = afc
	if afc != 0 {
		goto lA
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
lA:
	afd = *(*int32)(unsafe.Add(a, uint32(os)))
	if 1073741823 < afd {
		goto lB
	}
	afe = afd + -1
	*(*int32)(unsafe.Add(a, uint32(os))) = afe
	if afe != 0 {
		goto lB
	}
	m.Env.X_Py_Dealloc(m, os)
	a = m.M
lB:
	aff = 0
	afg = m.G1
	bfC = *(*int32)(unsafe.Add(a, uint32(afg)+uint32(_consts[1])))
	bfD = *(*int32)(unsafe.Add(a, uint32(afg)+uint32(_consts[243])))
	bfE = m.Env.PyDict_SetItem(m, bfC, bfD, ot)
	a = m.M
	if !(aff <= bfE) {
		ou = 0
		c = ot
		d = b
		e = ou
		f = aff
		g = 1274
		h = ou
		i = ou
		j = ou
		k = ou
		l = ou
		goto a
	}
	afh = *(*int32)(unsafe.Add(a, uint32(ot)))
	if 1073741823 < afh {
		goto lC
	}
	afi = afh + -1
	*(*int32)(unsafe.Add(a, uint32(ot))) = afi
	if afi != 0 {
		goto lC
	}
	m.Env.X_Py_Dealloc(m, ot)
	a = m.M
lC:
	Fa = 0
	Fb = m.G1
	bfF = *(*int32)(unsafe.Add(a, uint32(Fb)+uint32(_consts[4])))
	afj = *(*int32)(unsafe.Add(a, uint32(Fb)+uint32(_consts[244])))
	bfG = *(*int32)(unsafe.Add(a, uint32(Fb)+uint32(_consts[91])))
	C = Fn9615(m, Fa, bfF, afj, afj, bfG, Fa)
	a = m.M
	if C == 0 {
		bF = O
		bG = 1293
		bH = Fa
		goto l
	}
	z1 = 1293
	gZ = m.Env.PyDict_New(m)
	a = m.M
	if gZ == 0 {
		K8 = z1
		goto bZ
	}
	afk = m.G1
	bfH = *(*int32)(unsafe.Add(a, uint32(afk)+uint32(_consts[245])))
	bfI = *(*int32)(unsafe.Add(a, uint32(afk)+uint32(_consts[246])))
	bfJ = m.Env.PyDict_SetItem(m, gZ, bfH, bfI)
	a = m.M
	if bfJ < 0 {
		goto fo
	}
	bfK = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bfL = m.G16
	bfM = m.G1
	afl = *(*int32)(unsafe.Add(a, uint32(bfM)+uint32(_consts[95])))
	if bfK != bfL {
		goto xx
	}
	bfN = m.Env.PyDict_SetItem(m, C, afl, gZ)
	a = m.M
	afm = bfN
xy:
	if afm < 0 {
		goto fo
	}
	afn = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < afn {
		goto lD
	}
	afo = afn + -1
	*(*int32)(unsafe.Add(a, uint32(gZ))) = afo
	if afo != 0 {
		goto lD
	}
	m.Env.X_Py_Dealloc(m, gZ)
	a = m.M
lD:
	du = m.Env.PyDict_New(m)
	a = m.M
	if du != 0 {
		goto xz
	}
	ji = 0
	c = C
	d = b
	e = ji
	f = ji
	g = 1296
	h = ji
	i = ji
	j = ji
	k = ji
	l = ji
	goto a
xx:
	bfO = m.Env.PyObject_SetItem(m, C, afl, gZ)
	a = m.M
	afm = bfO
	goto xy
xz:
	afp = m.G1
	bfP = *(*int32)(unsafe.Add(a, uint32(afp)+uint32(_consts[58])))
	bfQ = *(*int32)(unsafe.Add(a, uint32(afp)+uint32(_consts[195])))
	bfR = m.Env.PyDict_SetItem(m, du, bfP, bfQ)
	a = m.M
	if bfR < 0 {
		goto aP
	}
	afq = m.G1
	bfS = *(*int32)(unsafe.Add(a, uint32(afq)+uint32(_consts[194])))
	bfT = *(*int32)(unsafe.Add(a, uint32(afq)+uint32(_consts[200])))
	bfU = m.Env.PyDict_SetItem(m, du, bfS, bfT)
	a = m.M
	if bfU < 0 {
		goto aP
	}
	afr = m.G1
	bfV = *(*int32)(unsafe.Add(a, uint32(afr)+uint32(_consts[96])))
	bfW = *(*int32)(unsafe.Add(a, uint32(afr)+uint32(_consts[80])))
	bfX = m.Env.PyDict_SetItem(m, du, bfV, bfW)
	a = m.M
	if bfX < 0 {
		goto aP
	}
	t3 = m.G1
	Fc = 0
	bfY = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[247])))
	bfZ = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[91])))
	bf0 = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[1])))
	bf1 = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[248])))
	eP = Fn9616(m, t3+907888, Fc, bfY, Fc, bfZ, bf0, bf1)
	a = m.M
	if eP == Fc {
		goto aP
	}
	bf2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eP)+76)) = du
	t4 = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < t4 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = t4 + 1
	if t4 == 1073741823 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = t4
	if t4 != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
cS:
	bf3 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bf4 = m.G16
	bf5 = m.G1
	afs = *(*int32)(unsafe.Add(a, uint32(bf5)+uint32(_consts[203])))
	if bf3 != bf4 {
		goto xA
	}
	bf6 = m.Env.PyDict_SetItem(m, C, afs, eP)
	a = m.M
	aft = bf6
xB:
	if 0 <= aft {
		goto xC
	}
	ov = 0
	c = C
	d = b
	e = ov
	f = ov
	g = 1296
	h = eP
	i = ov
	j = ov
	k = ov
	l = ov
	goto a
xA:
	bf7 = m.Env.PyObject_SetItem(m, C, afs, eP)
	a = m.M
	aft = bf7
	goto xB
xC:
	afu = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < afu {
		goto lE
	}
	afv = afu + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = afv
	if afv != 0 {
		goto lE
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
lE:
	dv = m.Env.PyDict_New(m)
	a = m.M
	if dv == 0 {
		jj = 0
		c = C
		d = b
		e = jj
		f = jj
		g = 1304
		h = jj
		i = jj
		j = jj
		k = jj
		l = jj
		goto a
	}
	afw = m.G1
	bf8 = *(*int32)(unsafe.Add(a, uint32(afw)+uint32(_consts[192])))
	bf9 = *(*int32)(unsafe.Add(a, uint32(afw)+uint32(_consts[205])))
	bga = m.Env.PyDict_SetItem(m, dv, bf8, bf9)
	a = m.M
	if bga < 0 {
		goto aQ
	}
	afx = m.G1
	bgb = *(*int32)(unsafe.Add(a, uint32(afx)+uint32(_consts[194])))
	bgc = *(*int32)(unsafe.Add(a, uint32(afx)+uint32(_consts[74])))
	bgd = m.Env.PyDict_SetItem(m, dv, bgb, bgc)
	a = m.M
	if bgd < 0 {
		goto aQ
	}
	afy = m.G1
	bge = *(*int32)(unsafe.Add(a, uint32(afy)+uint32(_consts[96])))
	bgf = *(*int32)(unsafe.Add(a, uint32(afy)+uint32(_consts[195])))
	bgg = m.Env.PyDict_SetItem(m, dv, bge, bgf)
	a = m.M
	if bgg < 0 {
		goto aQ
	}
	t5 = m.G1
	Fd = 0
	bgh = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[249])))
	bgi = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[91])))
	bgj = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[1])))
	bgk = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[250])))
	eQ = Fn9616(m, t5+907904, Fd, bgh, Fd, bgi, bgj, bgk)
	a = m.M
	if eQ == Fd {
		goto aQ
	}
	bgl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eQ)+76)) = dv
	t6 = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < t6 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = t6 + 1
	if t6 == 1073741823 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = t6
	if t6 != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
cT:
	bgm = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bgn = m.G16
	bgo = m.G1
	afz = *(*int32)(unsafe.Add(a, uint32(bgo)+uint32(_consts[198])))
	if bgm != bgn {
		goto xD
	}
	bgp = m.Env.PyDict_SetItem(m, C, afz, eQ)
	a = m.M
	afA = bgp
xE:
	if 0 <= afA {
		goto xF
	}
	ow = 0
	c = C
	d = b
	e = ow
	f = eQ
	g = 1304
	h = ow
	i = ow
	j = ow
	k = ow
	l = ow
	goto a
xD:
	bgq = m.Env.PyObject_SetItem(m, C, afz, eQ)
	a = m.M
	afA = bgq
	goto xE
xF:
	afB = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < afB {
		goto lF
	}
	afC = afB + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = afC
	if afC != 0 {
		goto lF
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
lF:
	cL = m.Env.PyDict_New(m)
	a = m.M
	if cL == 0 {
		K8 = 1317
		goto bZ
	}
	afD = 0
	afE = m.G1
	bgr = *(*int32)(unsafe.Add(a, uint32(afE)+uint32(_consts[251])))
	bgs = *(*int32)(unsafe.Add(a, uint32(afE)+uint32(_consts[35])))
	bgt = m.Env.PyDict_SetItem(m, cL, bgr, bgs)
	a = m.M
	if bgt < afD {
		aQK = afD
		goto fp
	}
	afF = 0
	afG = m.G1
	bgu = *(*int32)(unsafe.Add(a, uint32(afG)+uint32(_consts[252])))
	bgv = *(*int32)(unsafe.Add(a, uint32(afG)+uint32(_consts[253])))
	bgw = m.Env.PyDict_SetItem(m, cL, bgu, bgv)
	a = m.M
	if bgw < afF {
		aQK = afF
		goto fp
	}
	afH = 0
	afI = m.G1
	bgx = *(*int32)(unsafe.Add(a, uint32(afI)+uint32(_consts[96])))
	bgy = *(*int32)(unsafe.Add(a, uint32(afI)+uint32(_consts[35])))
	bgz = m.Env.PyDict_SetItem(m, cL, bgx, bgy)
	a = m.M
	if bgz < afH {
		aQJ = afH
		goto fq
	}
	Fe = 0
	t7 = m.G1
	bgA = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[254])))
	bgB = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[91])))
	bgC = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[1])))
	bgD = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[255])))
	jk = Fn9616(m, t7+907920, 1, bgA, Fe, bgB, bgC, bgD)
	a = m.M
	if jk == Fe {
		aQJ = Fe
		goto fq
	}
	bgE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jk)+76)) = cL
	t8 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < t8 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = t8 + 1
	if t8 == 1073741823 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = t8
	if t8 != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bgF = m.G1
	bgG = *(*int32)(unsafe.Add(a, uint32(bgF)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jk
	jl = Fn9612(m, bgG, b+68, -2147483647)
	a = m.M
	afJ = *(*int32)(unsafe.Add(a, uint32(jk)))
	if 1073741823 < afJ {
		goto lG
	}
	afK = afJ + -1
	*(*int32)(unsafe.Add(a, uint32(jk))) = afK
	if afK != 0 {
		goto lG
	}
	m.Env.X_Py_Dealloc(m, jk)
	a = m.M
lG:
	if jl == 0 {
		jm = 0
		c = C
		d = b
		e = jm
		f = jm
		g = 1317
		h = jm
		i = jm
		j = jm
		k = jm
		l = jm
		goto a
	}
	bgH = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bgI = m.G16
	bgJ = m.G1
	afL = *(*int32)(unsafe.Add(a, uint32(bgJ)+uint32(_consts[256])))
	if bgH != bgI {
		goto xG
	}
	bgK = m.Env.PyDict_SetItem(m, C, afL, jl)
	a = m.M
	afM = bgK
xH:
	if 0 <= afM {
		goto xI
	}
	ox = 0
	c = C
	d = b
	e = ox
	f = jl
	g = 1317
	h = ox
	i = ox
	j = ox
	k = ox
	l = ox
	goto a
xG:
	bgL = m.Env.PyObject_SetItem(m, C, afL, jl)
	a = m.M
	afM = bgL
	goto xH
xI:
	afN = *(*int32)(unsafe.Add(a, uint32(jl)))
	if 1073741823 < afN {
		goto lH
	}
	afO = afN + -1
	*(*int32)(unsafe.Add(a, uint32(jl))) = afO
	if afO != 0 {
		goto lH
	}
	m.Env.X_Py_Dealloc(m, jl)
	a = m.M
lH:
	dw = m.Env.PyDict_New(m)
	a = m.M
	if dw == 0 {
		jn = 0
		c = C
		d = b
		e = jn
		f = jn
		g = 1324
		h = jn
		i = jn
		j = jn
		k = jn
		l = jn
		goto a
	}
	afP = m.G1
	bgM = *(*int32)(unsafe.Add(a, uint32(afP)+uint32(_consts[251])))
	bgN = *(*int32)(unsafe.Add(a, uint32(afP)+uint32(_consts[35])))
	bgO = m.Env.PyDict_SetItem(m, dw, bgM, bgN)
	a = m.M
	if bgO < 0 {
		goto aR
	}
	afQ = m.G1
	bgP = *(*int32)(unsafe.Add(a, uint32(afQ)+uint32(_consts[252])))
	bgQ = *(*int32)(unsafe.Add(a, uint32(afQ)+uint32(_consts[253])))
	bgR = m.Env.PyDict_SetItem(m, dw, bgP, bgQ)
	a = m.M
	if bgR < 0 {
		goto aR
	}
	afR = m.G1
	bgS = *(*int32)(unsafe.Add(a, uint32(afR)+uint32(_consts[96])))
	bgT = *(*int32)(unsafe.Add(a, uint32(afR)+uint32(_consts[35])))
	bgU = m.Env.PyDict_SetItem(m, dw, bgS, bgT)
	a = m.M
	if bgU < 0 {
		goto aR
	}
	t9 = m.G1
	bgV = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[257])))
	afS = 0
	bgW = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[91])))
	bgX = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[1])))
	bgY = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[258])))
	jo = Fn9616(m, t9+907936, 1, bgV, afS, bgW, bgX, bgY)
	a = m.M
	if jo == afS {
		goto aR
	}
	bgZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jo)+76)) = dw
	ua = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < ua {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = ua + 1
	if ua == 1073741823 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = ua
	if ua != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bg0 = m.G1
	bg1 = *(*int32)(unsafe.Add(a, uint32(bg0)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jo
	jp = Fn9612(m, bg1, b+68, -2147483647)
	a = m.M
	afT = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < afT {
		goto lI
	}
	afU = afT + -1
	*(*int32)(unsafe.Add(a, uint32(jo))) = afU
	if afU != 0 {
		goto lI
	}
	m.Env.X_Py_Dealloc(m, jo)
	a = m.M
lI:
	if jp == 0 {
		Ff = 0
		aQG = Ff
		aQH = Ff
		aQI = Ff
		goto fr
	}
	bg2 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bg3 = m.G16
	bg4 = m.G1
	afV = *(*int32)(unsafe.Add(a, uint32(bg4)+uint32(_consts[259])))
	if bg2 != bg3 {
		goto xJ
	}
	bg5 = m.Env.PyDict_SetItem(m, C, afV, jp)
	a = m.M
	afW = bg5
xK:
	if 0 <= afW {
		goto xL
	}
	oy = 0
	c = C
	d = b
	e = oy
	f = jp
	g = 1324
	h = oy
	i = oy
	j = oy
	k = oy
	l = oy
	goto a
xJ:
	bg6 = m.Env.PyObject_SetItem(m, C, afV, jp)
	a = m.M
	afW = bg6
	goto xK
xL:
	afX = *(*int32)(unsafe.Add(a, uint32(jp)))
	if 1073741823 < afX {
		goto lJ
	}
	afY = afX + -1
	*(*int32)(unsafe.Add(a, uint32(jp))) = afY
	if afY != 0 {
		goto lJ
	}
	m.Env.X_Py_Dealloc(m, jp)
	a = m.M
lJ:
	dx = m.Env.PyDict_New(m)
	a = m.M
	if dx == 0 {
		jq = 0
		c = C
		d = b
		e = jq
		f = jq
		g = 1331
		h = jq
		i = jq
		j = jq
		k = jq
		l = jq
		goto a
	}
	afZ = m.G1
	bg7 = *(*int32)(unsafe.Add(a, uint32(afZ)+uint32(_consts[251])))
	bg8 = *(*int32)(unsafe.Add(a, uint32(afZ)+uint32(_consts[35])))
	bg9 = m.Env.PyDict_SetItem(m, dx, bg7, bg8)
	a = m.M
	if bg9 < 0 {
		goto aS
	}
	af0 = m.G1
	bha = *(*int32)(unsafe.Add(a, uint32(af0)+uint32(_consts[252])))
	bhb = *(*int32)(unsafe.Add(a, uint32(af0)+uint32(_consts[253])))
	bhc = m.Env.PyDict_SetItem(m, dx, bha, bhb)
	a = m.M
	if bhc < 0 {
		goto aS
	}
	af1 = m.G1
	bhd = *(*int32)(unsafe.Add(a, uint32(af1)+uint32(_consts[96])))
	bhe = *(*int32)(unsafe.Add(a, uint32(af1)+uint32(_consts[35])))
	bhf = m.Env.PyDict_SetItem(m, dx, bhd, bhe)
	a = m.M
	if bhf < 0 {
		goto aS
	}
	ub = m.G1
	bhg = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[260])))
	af2 = 0
	bhh = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[91])))
	bhi = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[1])))
	bhj = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[261])))
	jr = Fn9616(m, ub+907952, 1, bhg, af2, bhh, bhi, bhj)
	a = m.M
	if jr == af2 {
		goto aS
	}
	bhk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jr)+76)) = dx
	uc = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < uc {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = uc + 1
	if uc == 1073741823 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = uc
	if uc != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bhl = m.G1
	bhm = *(*int32)(unsafe.Add(a, uint32(bhl)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jr
	js = Fn9612(m, bhm, b+68, -2147483647)
	a = m.M
	af3 = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < af3 {
		goto lK
	}
	af4 = af3 + -1
	*(*int32)(unsafe.Add(a, uint32(jr))) = af4
	if af4 != 0 {
		goto lK
	}
	m.Env.X_Py_Dealloc(m, jr)
	a = m.M
lK:
	if js == 0 {
		jt = 0
		c = C
		d = b
		e = jt
		f = jt
		g = 1331
		h = jt
		i = jt
		j = jt
		k = jt
		l = jt
		goto a
	}
	bhn = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bho = m.G16
	bhp = m.G1
	af5 = *(*int32)(unsafe.Add(a, uint32(bhp)+uint32(_consts[262])))
	if bhn != bho {
		goto xM
	}
	bhq = m.Env.PyDict_SetItem(m, C, af5, js)
	a = m.M
	af6 = bhq
xN:
	if 0 <= af6 {
		goto xO
	}
	oz = 0
	c = C
	d = b
	e = oz
	f = js
	g = 1331
	h = oz
	i = oz
	j = oz
	k = oz
	l = oz
	goto a
xM:
	bhr = m.Env.PyObject_SetItem(m, C, af5, js)
	a = m.M
	af6 = bhr
	goto xN
xO:
	af7 = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < af7 {
		goto lL
	}
	af8 = af7 + -1
	*(*int32)(unsafe.Add(a, uint32(js))) = af8
	if af8 != 0 {
		goto lL
	}
	m.Env.X_Py_Dealloc(m, js)
	a = m.M
lL:
	dy = m.Env.PyDict_New(m)
	a = m.M
	if dy == 0 {
		K8 = 1338
		goto bZ
	}
	af9 = 0
	aga = m.G1
	bhs = *(*int32)(unsafe.Add(a, uint32(aga)+uint32(_consts[251])))
	bht = *(*int32)(unsafe.Add(a, uint32(aga)+uint32(_consts[35])))
	bhu = m.Env.PyDict_SetItem(m, dy, bhs, bht)
	a = m.M
	if bhu < af9 {
		Cv = af9
		goto aT
	}
	agb = 0
	agc = m.G1
	bhv = *(*int32)(unsafe.Add(a, uint32(agc)+uint32(_consts[252])))
	bhw = *(*int32)(unsafe.Add(a, uint32(agc)+uint32(_consts[253])))
	bhx = m.Env.PyDict_SetItem(m, dy, bhv, bhw)
	a = m.M
	if bhx < agb {
		Cv = agb
		goto aT
	}
	agd = 0
	age = m.G1
	bhy = *(*int32)(unsafe.Add(a, uint32(age)+uint32(_consts[96])))
	bhz = *(*int32)(unsafe.Add(a, uint32(age)+uint32(_consts[35])))
	bhA = m.Env.PyDict_SetItem(m, dy, bhy, bhz)
	a = m.M
	if bhA < agd {
		Cv = agd
		goto aT
	}
	Fg = 0
	ud = m.G1
	bhB = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[263])))
	bhC = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[91])))
	bhD = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[1])))
	bhE = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[264])))
	ju = Fn9616(m, ud+907968, 1, bhB, Fg, bhC, bhD, bhE)
	a = m.M
	if ju == Fg {
		Cv = Fg
		goto aT
	}
	bhF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ju)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ju)+76)) = dy
	ue = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < ue {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = ue + 1
	if ue == 1073741823 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = ue
	if ue != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bhG = m.G1
	bhH = *(*int32)(unsafe.Add(a, uint32(bhG)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ju
	jv = Fn9612(m, bhH, b+68, -2147483647)
	a = m.M
	agf = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < agf {
		goto lM
	}
	agg = agf + -1
	*(*int32)(unsafe.Add(a, uint32(ju))) = agg
	if agg != 0 {
		goto lM
	}
	m.Env.X_Py_Dealloc(m, ju)
	a = m.M
lM:
	if jv == 0 {
		jw = 0
		c = C
		d = b
		e = jw
		f = jw
		g = 1338
		h = jw
		i = jw
		j = jw
		k = jw
		l = jw
		goto a
	}
	bhI = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bhJ = m.G16
	bhK = m.G1
	agh = *(*int32)(unsafe.Add(a, uint32(bhK)+uint32(_consts[265])))
	if bhI != bhJ {
		goto xP
	}
	bhL = m.Env.PyDict_SetItem(m, C, agh, jv)
	a = m.M
	agi = bhL
xQ:
	if 0 <= agi {
		goto xR
	}
	oA = 0
	c = C
	d = b
	e = oA
	f = jv
	g = 1338
	h = oA
	i = oA
	j = oA
	k = oA
	l = oA
	goto a
xP:
	bhM = m.Env.PyObject_SetItem(m, C, agh, jv)
	a = m.M
	agi = bhM
	goto xQ
xR:
	agj = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < agj {
		goto lN
	}
	agk = agj + -1
	*(*int32)(unsafe.Add(a, uint32(jv))) = agk
	if agk != 0 {
		goto lN
	}
	m.Env.X_Py_Dealloc(m, jv)
	a = m.M
lN:
	g0 = m.Env.PyDict_New(m)
	a = m.M
	if g0 == 0 {
		jx = 0
		c = C
		d = b
		e = jx
		f = jx
		g = 1347
		h = jx
		i = jx
		j = jx
		k = jx
		l = jx
		goto a
	}
	agl = m.G1
	bhN = *(*int32)(unsafe.Add(a, uint32(agl)+uint32(_consts[96])))
	bhO = *(*int32)(unsafe.Add(a, uint32(agl)+uint32(_consts[97])))
	bhP = m.Env.PyDict_SetItem(m, g0, bhN, bhO)
	a = m.M
	if bhP < 0 {
		goto fs
	}
	uf = m.G1
	Fh = 0
	bhQ = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[266])))
	bhR = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[91])))
	bhS = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[1])))
	bhT = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[267])))
	eR = Fn9616(m, uf+907984, Fh, bhQ, Fh, bhR, bhS, bhT)
	a = m.M
	if eR == Fh {
		goto fs
	}
	bhU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eR)+76)) = g0
	ug = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < ug {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(g0))) = ug + 1
	if ug == 1073741823 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(g0))) = ug
	if ug != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
cY:
	bhV = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bhW = m.G16
	bhX = m.G1
	agm = *(*int32)(unsafe.Add(a, uint32(bhX)+uint32(_consts[100])))
	if bhV != bhW {
		goto xS
	}
	bhY = m.Env.PyDict_SetItem(m, C, agm, eR)
	a = m.M
	agn = bhY
xT:
	if 0 <= agn {
		goto xU
	}
	oB = 0
	c = C
	d = b
	e = eR
	f = oB
	g = 1347
	h = oB
	i = oB
	j = oB
	k = oB
	l = oB
	goto a
xS:
	bhZ = m.Env.PyObject_SetItem(m, C, agm, eR)
	a = m.M
	agn = bhZ
	goto xT
xU:
	ago = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < ago {
		goto lO
	}
	agp = ago + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = agp
	if agp != 0 {
		goto lO
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
lO:
	agq = m.G1
	bh0 = *(*int32)(unsafe.Add(a, uint32(agq)+uint32(_consts[4])))
	bh1 = *(*int32)(unsafe.Add(a, uint32(agq)+uint32(_consts[244])))
	agr = 0
	bh2 = m.G8
	dz = Fn9617(m, bh2, bh1, bh0, C)
	a = m.M
	if dz == 0 {
		yL = 0
		yM = agr
		yN = z1
		goto al
	}
	bh3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dz)
	a = m.M
	bh4 = m.G1
	bh5 = *(*int32)(unsafe.Add(a, uint32(bh4)+uint32(_consts[17])))
	g1 = Fn9611(m, bh5)
	a = m.M
	if g1 == 0 {
		yL = dz
		yM = agr
		yN = 1292
		goto al
	}
	bh6 = m.G1
	ags = *(*int32)(unsafe.Add(a, uint32(bh6)+uint32(_consts[101])))
	bh7 = *(*int32)(unsafe.Add(a, uint32(g1)+4))
	agt = *(*int32)(unsafe.Add(a, uint32(bh7)+72))
	if agt == 0 {
		goto xV
	}
	bh8 = m.T0[agt].(func(*base.Module, int32, int32) int32)(m, g1, ags)
	a = m.M
	oC = bh8
xW:
	if oC != 0 {
		goto xX
	}
	oD = 0
	D = C
	E = oD
	A = g1
	F = oD
	G = oD
	H = 1292
	I = oD
	J = oD
	K = oD
	L = dz
	goto c
xV:
	bh9 = m.Env.PyObject_GetAttr(m, g1, ags)
	a = m.M
	oC = bh9
	goto xW
xX:
	agu = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < agu {
		goto lP
	}
	agv = agu + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = agv
	if agv != 0 {
		goto lP
	}
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
lP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dz
	agw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = agw
	oE = Fn9612(m, oC, b+68, -2147483647)
	a = m.M
	agx = *(*int32)(unsafe.Add(a, uint32(oC)))
	if 1073741823 < agx {
		goto lQ
	}
	agy = agx + -1
	*(*int32)(unsafe.Add(a, uint32(oC))) = agy
	if agy != 0 {
		goto lQ
	}
	m.Env.X_Py_Dealloc(m, oC)
	a = m.M
lQ:
	if oE == 0 {
		aQM = dz
		aQN = 0
		aQO = 1292
		aQP = agw
		goto fn
	}
	agz = m.G1
	bia = *(*int32)(unsafe.Add(a, uint32(agz)+uint32(_consts[1])))
	bib = *(*int32)(unsafe.Add(a, uint32(agz)+uint32(_consts[244])))
	bic = m.Env.PyDict_SetItem(m, bia, bib, oE)
	a = m.M
	if !(0 <= bic) {
		yL = dz
		yM = oE
		yN = z1
		goto al
	}
	agA = *(*int32)(unsafe.Add(a, uint32(oE)))
	if 1073741823 < agA {
		goto lR
	}
	agB = agA + -1
	*(*int32)(unsafe.Add(a, uint32(oE))) = agB
	if agB != 0 {
		goto lR
	}
	m.Env.X_Py_Dealloc(m, oE)
	a = m.M
lR:
	agC = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < agC {
		goto lS
	}
	agD = agC + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = agD
	if agD != 0 {
		goto lS
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
lS:
	agE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < agE {
		goto lT
	}
	agF = agE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = agF
	if agF != 0 {
		goto lT
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
lT:
	bp = 1
	bid = m.G1
	bie = *(*int32)(unsafe.Add(a, uint32(bid)+uint32(_consts[41])))
	g2 = Fn9611(m, bie)
	a = m.M
	if g2 == 0 {
		bF = bp
		bG = 1351
		bH = 0
		goto l
	}
	Fi = 1351
	bif = m.G1
	big = *(*int32)(unsafe.Add(a, uint32(bif)+uint32(_consts[35])))
	jy = Fn9611(m, big)
	a = m.M
	if jy == 0 {
		agG = 0
		aQD = agG
		aQE = agG
		goto ft
	}
	bih = m.G1
	bii = *(*int32)(unsafe.Add(a, uint32(bih)+uint32(_consts[244])))
	uh = Fn9611(m, bii)
	a = m.M
	if uh == 0 {
		oF = 0
		c = g2
		d = b
		e = jy
		f = oF
		g = Fi
		h = oF
		i = oF
		j = oF
		k = oF
		l = oF
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bij = m.G1
	bik = *(*int32)(unsafe.Add(a, uint32(bij)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bik
	oG = Fn9612(m, uh, b+68, -2147483647)
	a = m.M
	agH = *(*int32)(unsafe.Add(a, uint32(uh)))
	if 1073741823 < agH {
		goto lU
	}
	agI = agH + -1
	*(*int32)(unsafe.Add(a, uint32(uh))) = agI
	if agI != 0 {
		goto lU
	}
	m.Env.X_Py_Dealloc(m, uh)
	a = m.M
lU:
	if oG == 0 {
		aQC = 0
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jy
	oH = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if oH == 0 {
		aQC = oG
		goto fu
	}
	agJ = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < agJ {
		goto lV
	}
	agK = agJ + -1
	*(*int32)(unsafe.Add(a, uint32(jy))) = agK
	if agK != 0 {
		goto lV
	}
	m.Env.X_Py_Dealloc(m, jy)
	a = m.M
lV:
	agL = *(*int32)(unsafe.Add(a, uint32(oG)))
	if 1073741823 < agL {
		goto lW
	}
	agM = agL + -1
	*(*int32)(unsafe.Add(a, uint32(oG))) = agM
	if agM != 0 {
		goto lW
	}
	m.Env.X_Py_Dealloc(m, oG)
	a = m.M
lW:
	oI = Fn9618(m, g2, oH)
	a = m.M
	if oI == 0 {
		oJ = 0
		c = g2
		d = b
		e = oJ
		f = oJ
		g = Fi
		h = oH
		i = oJ
		j = oJ
		k = oJ
		l = oJ
		goto a
	}
	agN = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < agN {
		goto lX
	}
	agO = agN + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = agO
	if agO != 0 {
		goto lX
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
lX:
	agP = *(*int32)(unsafe.Add(a, uint32(oH)))
	if 1073741823 < agP {
		goto lY
	}
	agQ = agP + -1
	*(*int32)(unsafe.Add(a, uint32(oH))) = agQ
	if agQ != 0 {
		goto lY
	}
	m.Env.X_Py_Dealloc(m, oH)
	a = m.M
lY:
	agR = 0
	agS = m.G1
	bil = *(*int32)(unsafe.Add(a, uint32(agS)+uint32(_consts[1])))
	bim = *(*int32)(unsafe.Add(a, uint32(agS)+uint32(_consts[269])))
	bin = m.Env.PyDict_SetItem(m, bil, bim, oI)
	a = m.M
	if !(agR <= bin) {
		oK = 0
		Q = b
		R = agR
		S = oK
		N = oI
		T = 1351
		U = oK
		V = oK
		W = oK
		X = oK
		Y = oK
		goto d
	}
	agT = *(*int32)(unsafe.Add(a, uint32(oI)))
	if 1073741823 < agT {
		goto lZ
	}
	agU = agT + -1
	*(*int32)(unsafe.Add(a, uint32(oI))) = agU
	if agU != 0 {
		goto lZ
	}
	m.Env.X_Py_Dealloc(m, oI)
	a = m.M
lZ:
	bio = m.G1
	bip = *(*int32)(unsafe.Add(a, uint32(bio)+uint32(_consts[41])))
	jz = Fn9611(m, bip)
	a = m.M
	if jz == 0 {
		bF = bp
		bG = 1393
		bH = 0
		goto l
	}
	agV = 0
	biq = m.G1
	bir = *(*int32)(unsafe.Add(a, uint32(biq)+uint32(_consts[35])))
	jA = Fn9611(m, bir)
	a = m.M
	if jA != 0 {
		goto xY
	}
	agW = 0
	ag4 = agV
	ag5 = 1393
	ag6 = agW
	ag7 = agW
xZ:
	Fj = 0
	aQv = ag4
	aQw = ag5
	aQx = Fj
	aQy = ag6
	aQz = ag7
	aQA = Fj
	aQB = Fj
	goto fv
x0:
	ag8 = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < ag8 {
		goto l0
	}
	ag9 = ag8 + -1
	*(*int32)(unsafe.Add(a, uint32(jz))) = ag9
	if ag9 != 0 {
		goto l0
	}
	m.Env.X_Py_Dealloc(m, jz)
	a = m.M
l0:
	aha = *(*int32)(unsafe.Add(a, uint32(oM)))
	if 1073741823 < aha {
		goto l1
	}
	ahb = aha + -1
	*(*int32)(unsafe.Add(a, uint32(oM))) = ahb
	if ahb != 0 {
		goto l1
	}
	m.Env.X_Py_Dealloc(m, oM)
	a = m.M
l1:
	ahc = 0
	ahd = m.G1
	biw = *(*int32)(unsafe.Add(a, uint32(ahd)+uint32(_consts[1])))
	bix = *(*int32)(unsafe.Add(a, uint32(ahd)+uint32(_consts[270])))
	biy = m.Env.PyDict_SetItem(m, biw, bix, oN)
	a = m.M
	if ahc <= biy {
		goto x1
	}
	oO = 0
	c = oN
	d = b
	e = ahc
	f = oO
	g = 1393
	h = oO
	i = oO
	j = oO
	k = oO
	l = oO
	goto a
xY:
	bis = m.G1
	bit = *(*int32)(unsafe.Add(a, uint32(bis)+uint32(_consts[244])))
	ui = Fn9611(m, bit)
	a = m.M
	if ui == 0 {
		aQt = agV
		aQu = 1393
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	biu = m.G1
	biv = *(*int32)(unsafe.Add(a, uint32(biu)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = biv
	oL = Fn9612(m, ui, b+68, -2147483647)
	a = m.M
	agX = *(*int32)(unsafe.Add(a, uint32(ui)))
	if 1073741823 < agX {
		goto l2
	}
	agY = agX + -1
	*(*int32)(unsafe.Add(a, uint32(ui))) = agY
	if agY != 0 {
		goto l2
	}
	m.Env.X_Py_Dealloc(m, ui)
	a = m.M
l2:
	if oL == 0 {
		aQt = 0
		aQu = 1393
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oL
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jA
	oM = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if oM == 0 {
		uj = 0
		c = oL
		d = b
		e = uj
		f = jz
		g = 1393
		h = jA
		i = uj
		j = uj
		k = uj
		l = uj
		goto a
	}
	agZ = *(*int32)(unsafe.Add(a, uint32(jA)))
	if 1073741823 < agZ {
		goto l3
	}
	ag0 = agZ + -1
	*(*int32)(unsafe.Add(a, uint32(jA))) = ag0
	if ag0 != 0 {
		goto l3
	}
	m.Env.X_Py_Dealloc(m, jA)
	a = m.M
l3:
	ag1 = *(*int32)(unsafe.Add(a, uint32(oL)))
	if 1073741823 < ag1 {
		goto l4
	}
	ag2 = ag1 + -1
	*(*int32)(unsafe.Add(a, uint32(oL))) = ag2
	if ag2 != 0 {
		goto l4
	}
	m.Env.X_Py_Dealloc(m, oL)
	a = m.M
l4:
	oN = Fn9618(m, jz, oM)
	a = m.M
	if oN != 0 {
		goto x0
	}
	ag3 = 0
	ag4 = ag3
	ag5 = 1393
	ag6 = oM
	ag7 = ag3
	goto xZ
x1:
	ahe = *(*int32)(unsafe.Add(a, uint32(oN)))
	if 1073741823 < ahe {
		goto l5
	}
	ahf = ahe + -1
	*(*int32)(unsafe.Add(a, uint32(oN))) = ahf
	if ahf != 0 {
		goto l5
	}
	m.Env.X_Py_Dealloc(m, oN)
	a = m.M
l5:
	biz = m.G1
	biA = *(*int32)(unsafe.Add(a, uint32(biz)+uint32(_consts[41])))
	g3 = Fn9611(m, biA)
	a = m.M
	if g3 == 0 {
		bF = bp
		bG = 1435
		bH = 0
		goto l
	}
	Fk = 1435
	biB = m.G1
	biC = *(*int32)(unsafe.Add(a, uint32(biB)+uint32(_consts[35])))
	jB = Fn9611(m, biC)
	a = m.M
	if jB == 0 {
		oP = 0
		aQn = oP
		aQo = oP
		aQp = oP
		aQq = oP
		aQr = oP
		aQs = oP
		goto fx
	}
	biD = m.G1
	biE = *(*int32)(unsafe.Add(a, uint32(biD)+uint32(_consts[244])))
	uk = Fn9611(m, biE)
	a = m.M
	if uk == 0 {
		oQ = 0
		c = g3
		d = b
		e = oQ
		f = oQ
		g = Fk
		h = oQ
		i = jB
		j = oQ
		k = oQ
		l = oQ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	biF = m.G1
	biG = *(*int32)(unsafe.Add(a, uint32(biF)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = biG
	oR = Fn9612(m, uk, b+68, -2147483647)
	a = m.M
	ahg = *(*int32)(unsafe.Add(a, uint32(uk)))
	if 1073741823 < ahg {
		goto l6
	}
	ahh = ahg + -1
	*(*int32)(unsafe.Add(a, uint32(uk))) = ahh
	if ahh != 0 {
		goto l6
	}
	m.Env.X_Py_Dealloc(m, uk)
	a = m.M
l6:
	if oR == 0 {
		aQm = 0
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oR
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jB
	oS = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if oS == 0 {
		aQm = oR
		goto fy
	}
	ahi = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < ahi {
		goto l7
	}
	ahj = ahi + -1
	*(*int32)(unsafe.Add(a, uint32(jB))) = ahj
	if ahj != 0 {
		goto l7
	}
	m.Env.X_Py_Dealloc(m, jB)
	a = m.M
l7:
	ahk = *(*int32)(unsafe.Add(a, uint32(oR)))
	if 1073741823 < ahk {
		goto l8
	}
	ahl = ahk + -1
	*(*int32)(unsafe.Add(a, uint32(oR))) = ahl
	if ahl != 0 {
		goto l8
	}
	m.Env.X_Py_Dealloc(m, oR)
	a = m.M
l8:
	oT = Fn9618(m, g3, oS)
	a = m.M
	if oT == 0 {
		oU = 0
		c = g3
		d = b
		e = oS
		f = oU
		g = Fk
		h = oU
		i = oU
		j = oU
		k = oU
		l = oU
		goto a
	}
	ahm = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < ahm {
		goto l9
	}
	ahn = ahm + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = ahn
	if ahn != 0 {
		goto l9
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
l9:
	aho = *(*int32)(unsafe.Add(a, uint32(oS)))
	if 1073741823 < aho {
		goto ma
	}
	ahp = aho + -1
	*(*int32)(unsafe.Add(a, uint32(oS))) = ahp
	if ahp != 0 {
		goto ma
	}
	m.Env.X_Py_Dealloc(m, oS)
	a = m.M
ma:
	ahq = 0
	ahr = m.G1
	biH = *(*int32)(unsafe.Add(a, uint32(ahr)+uint32(_consts[1])))
	biI = *(*int32)(unsafe.Add(a, uint32(ahr)+uint32(_consts[273])))
	biJ = m.Env.PyDict_SetItem(m, biH, biI, oT)
	a = m.M
	if !(ahq <= biJ) {
		oV = 0
		Q = b
		R = ahq
		S = oV
		N = oT
		T = 1435
		U = oV
		V = oV
		W = oV
		X = oV
		Y = oV
		goto d
	}
	ahs = *(*int32)(unsafe.Add(a, uint32(oT)))
	if 1073741823 < ahs {
		goto mb
	}
	aht = ahs + -1
	*(*int32)(unsafe.Add(a, uint32(oT))) = aht
	if aht != 0 {
		goto mb
	}
	m.Env.X_Py_Dealloc(m, oT)
	a = m.M
mb:
	biK = m.G1
	biL = *(*int32)(unsafe.Add(a, uint32(biK)+uint32(_consts[41])))
	g4 = Fn9611(m, biL)
	a = m.M
	if g4 == 0 {
		bF = bp
		bG = 1438
		bH = 0
		goto l
	}
	ahu = 0
	biM = m.G1
	biN = *(*int32)(unsafe.Add(a, uint32(biM)+uint32(_consts[35])))
	jC = Fn9611(m, biN)
	a = m.M
	if jC != 0 {
		goto x2
	}
	ul = 0
	ahB = ahu
	ahC = 1438
	ahD = ul
	ahE = ul
	ahF = ul
	ahG = ul
	ahH = ul
x3:
	Q = b
	R = ahB
	S = 0
	N = g4
	T = ahC
	U = ahD
	V = ahE
	W = ahF
	X = ahG
	Y = ahH
	goto d
x4:
	ahI = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < ahI {
		goto mc
	}
	ahJ = ahI + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = ahJ
	if ahJ != 0 {
		goto mc
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
mc:
	ahK = *(*int32)(unsafe.Add(a, uint32(oX)))
	if 1073741823 < ahK {
		goto md
	}
	ahL = ahK + -1
	*(*int32)(unsafe.Add(a, uint32(oX))) = ahL
	if ahL != 0 {
		goto md
	}
	m.Env.X_Py_Dealloc(m, oX)
	a = m.M
md:
	ahM = 0
	ahN = m.G1
	biS = *(*int32)(unsafe.Add(a, uint32(ahN)+uint32(_consts[1])))
	biT = *(*int32)(unsafe.Add(a, uint32(ahN)+uint32(_consts[274])))
	biU = m.Env.PyDict_SetItem(m, biS, biT, oY)
	a = m.M
	if ahM <= biU {
		goto x5
	}
	oZ = 0
	c = oY
	d = b
	e = ahM
	f = oZ
	g = 1438
	h = oZ
	i = oZ
	j = oZ
	k = oZ
	l = oZ
	goto a
x2:
	biO = m.G1
	biP = *(*int32)(unsafe.Add(a, uint32(biO)+uint32(_consts[244])))
	um = Fn9611(m, biP)
	a = m.M
	if um == 0 {
		aQk = ahu
		aQl = 1438
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	biQ = m.G1
	biR = *(*int32)(unsafe.Add(a, uint32(biQ)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = biR
	oW = Fn9612(m, um, b+68, -2147483647)
	a = m.M
	ahv = *(*int32)(unsafe.Add(a, uint32(um)))
	if 1073741823 < ahv {
		goto me
	}
	ahw = ahv + -1
	*(*int32)(unsafe.Add(a, uint32(um))) = ahw
	if ahw != 0 {
		goto me
	}
	m.Env.X_Py_Dealloc(m, um)
	a = m.M
me:
	if oW == 0 {
		aQk = 0
		aQl = 1438
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oW
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jC
	oX = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if oX == 0 {
		un = 0
		c = oW
		d = b
		e = jC
		f = g4
		g = 1438
		h = un
		i = un
		j = un
		k = un
		l = un
		goto a
	}
	ahx = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < ahx {
		goto mf
	}
	ahy = ahx + -1
	*(*int32)(unsafe.Add(a, uint32(jC))) = ahy
	if ahy != 0 {
		goto mf
	}
	m.Env.X_Py_Dealloc(m, jC)
	a = m.M
mf:
	ahz = *(*int32)(unsafe.Add(a, uint32(oW)))
	if 1073741823 < ahz {
		goto mg
	}
	ahA = ahz + -1
	*(*int32)(unsafe.Add(a, uint32(oW))) = ahA
	if ahA != 0 {
		goto mg
	}
	m.Env.X_Py_Dealloc(m, oW)
	a = m.M
mg:
	oY = Fn9618(m, g4, oX)
	a = m.M
	if oY != 0 {
		goto x4
	}
	uo = 0
	ahB = uo
	ahC = 1438
	ahD = oX
	ahE = uo
	ahF = uo
	ahG = uo
	ahH = uo
	goto x3
x5:
	ahO = *(*int32)(unsafe.Add(a, uint32(oY)))
	if 1073741823 < ahO {
		goto mh
	}
	ahP = ahO + -1
	*(*int32)(unsafe.Add(a, uint32(oY))) = ahP
	if ahP != 0 {
		goto mh
	}
	m.Env.X_Py_Dealloc(m, oY)
	a = m.M
mh:
	Fl = 0
	biV = m.G1
	biW = *(*int32)(unsafe.Add(a, uint32(biV)+uint32(_consts[40])))
	dA = Fn9611(m, biW)
	a = m.M
	if dA == 0 {
		bF = bp
		bG = 1443
		bH = Fl
		goto l
	}
	biX = m.G18
	if dA == biX {
		goto mi
	}
	biY = m.G17
	if dA == biY {
		goto mi
	}
	biZ = m.G5
	if dA != biZ {
		goto x6
	}
mi:
	bi0 = m.G18
	ahT = base.B2i32(dA == bi0)
x7:
	ahU = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < ahU {
		goto mj
	}
	ahV = ahU + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = ahV
	if ahV != 0 {
		goto mj
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
mj:
	if ahT == 0 {
		goto x8
	}
	bi1 = m.G1
	bi2 = *(*int32)(unsafe.Add(a, uint32(bi1)+uint32(_consts[41])))
	o0 = Fn9611(m, bi2)
	a = m.M
	if o0 != 0 {
		goto x9
	}
	bF = bp
	bG = 1445
	bH = Fl
	goto l
x6:
	ahQ = 0
	ahR = m.Env.PyObject_IsTrue(m, dA)
	a = m.M
	if ahQ <= ahR {
		ahT = ahR
		goto x7
	}
	ahS = 0
	aQf = dA
	aQg = 1443
	aQh = ahQ
	aQi = ahS
	aQj = ahS
	goto fA
as:
	ai3 = 1546
	bky = m.G1
	bkz = *(*int32)(unsafe.Add(a, uint32(bky)+uint32(_consts[46])))
	o6 = Fn9611(m, bkz)
	a = m.M
	if o6 != 0 {
		goto ya
	}
	ai4 = 0
	gf = ai4
	gg = bp
	gh = ai4
	gi = ai3
	gj = Fl
	goto L
mk:
	m.Env.X_Py_Dealloc(m, ai2)
	a = m.M
	goto as
x8:
	z2 = 0
	ah7 = 1449
	z3 = m.G1
	bi9 = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[4])))
	ah8 = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[276])))
	bja = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[91])))
	bjb = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[277])))
	ac = Fn9615(m, z2, bi9, ah8, ah8, bja, bjb)
	a = m.M
	if ac == z2 {
		cp = bp
		cq = ah7
		cr = z2
		goto t
	}
	eS = m.Env.PyDict_New(m)
	a = m.M
	if eS != 0 {
		goto yb
	}
	aP7 = 1522
	aP8 = z2
	aP9 = ac
	goto fD
x9:
	bi3 = m.G1
	bi4 = *(*int32)(unsafe.Add(a, uint32(bi3)+uint32(_consts[186])))
	o1 = Fn9611(m, bi4)
	a = m.M
	if o1 == 0 {
		aQa = 0
		goto fC
	}
	bi5 = m.G52
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o1
	o2 = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if o2 == 0 {
		ahW = 0
		aQc = ahW
		aQd = ahW
		aQe = o1
		goto fB
	}
	ahX = *(*int32)(unsafe.Add(a, uint32(o1)))
	if 1073741823 < ahX {
		goto ml
	}
	ahY = ahX + -1
	*(*int32)(unsafe.Add(a, uint32(o1))) = ahY
	if ahY != 0 {
		goto ml
	}
	m.Env.X_Py_Dealloc(m, o1)
	a = m.M
ml:
	o3 = Fn9618(m, o0, o2)
	a = m.M
	if o3 == 0 {
		aQa = o2
		goto fC
	}
	ahZ = *(*int32)(unsafe.Add(a, uint32(o0)))
	if 1073741823 < ahZ {
		goto mm
	}
	ah0 = ahZ + -1
	*(*int32)(unsafe.Add(a, uint32(o0))) = ah0
	if ah0 != 0 {
		goto mm
	}
	m.Env.X_Py_Dealloc(m, o0)
	a = m.M
mm:
	ah1 = *(*int32)(unsafe.Add(a, uint32(o2)))
	if 1073741823 < ah1 {
		goto mn
	}
	ah2 = ah1 + -1
	*(*int32)(unsafe.Add(a, uint32(o2))) = ah2
	if ah2 != 0 {
		goto mn
	}
	m.Env.X_Py_Dealloc(m, o2)
	a = m.M
mn:
	ah3 = 0
	ah4 = m.G1
	bi6 = *(*int32)(unsafe.Add(a, uint32(ah4)+uint32(_consts[1])))
	bi7 = *(*int32)(unsafe.Add(a, uint32(ah4)+uint32(_consts[276])))
	bi8 = m.Env.PyDict_SetItem(m, bi6, bi7, o3)
	a = m.M
	if !(ah3 <= bi8) {
		aP7 = 1445
		aP8 = ah3
		aP9 = o3
		goto fD
	}
	ah5 = *(*int32)(unsafe.Add(a, uint32(o3)))
	if 1073741823 < ah5 {
		goto as
	}
	ah6 = ah5 + -1
	*(*int32)(unsafe.Add(a, uint32(o3))) = ah6
	if ah6 == 0 {
		ai2 = o3
		goto mk
	}
	goto as
yb:
	ah9 = 0
	aia = m.G1
	bjc = *(*int32)(unsafe.Add(a, uint32(aia)+uint32(_consts[189])))
	bjd = *(*int32)(unsafe.Add(a, uint32(aia)+uint32(_consts[186])))
	bje = m.Env.PyDict_SetItem(m, eS, bjc, bjd)
	a = m.M
	if bje < ah9 {
		aP4 = ah9
		goto fF
	}
	aib = 0
	aic = m.G1
	bjf = *(*int32)(unsafe.Add(a, uint32(aic)+uint32(_consts[96])))
	bjg = *(*int32)(unsafe.Add(a, uint32(aic)+uint32(_consts[186])))
	bjh = m.Env.PyDict_SetItem(m, eS, bjf, bjg)
	a = m.M
	if bjh < aib {
		aP4 = aib
		goto fF
	}
	up = m.G1
	bji = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[278])))
	bjj = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[91])))
	bjk = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[1])))
	bjl = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[279])))
	g5 = Fn9616(m, up+908000, 2, bji, 0, bjj, bjk, bjl)
	a = m.M
	if g5 == 0 {
		aP5 = 0
		aP6 = 1522
		goto fE
	}
	bjm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g5)+76)) = eS
	uq = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < uq {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = uq + 1
	if uq == 1073741823 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = uq
	if uq != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
cZ:
	jD = Fn9619(m, g5)
	a = m.M
	if jD == 0 {
		o4 = 0
		c = g5
		d = b
		e = o4
		f = o4
		g = 1522
		h = ac
		i = o4
		j = o4
		k = o4
		l = o4
		goto a
	}
	aid = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < aid {
		goto mo
	}
	aie = aid + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = aie
	if aie != 0 {
		goto mo
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
mo:
	bjn = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bjo = m.G16
	bjp = m.G1
	aif = *(*int32)(unsafe.Add(a, uint32(bjp)+uint32(_consts[168])))
	if bjn != bjo {
		goto yc
	}
	bjq = m.Env.PyDict_SetItem(m, ac, aif, jD)
	a = m.M
	aig = bjq
yd:
	aih = 0
	if aih <= aig {
		goto ye
	}
	ur = 0
	Q = b
	R = aih
	S = ur
	N = jD
	T = 1522
	U = ac
	V = ur
	W = ur
	X = ur
	Y = ur
	goto d
yc:
	bjr = m.Env.PyObject_SetItem(m, ac, aif, jD)
	a = m.M
	aig = bjr
	goto yd
ye:
	aii = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < aii {
		goto mp
	}
	aij = aii + -1
	*(*int32)(unsafe.Add(a, uint32(jD))) = aij
	if aij != 0 {
		goto mp
	}
	m.Env.X_Py_Dealloc(m, jD)
	a = m.M
mp:
	dB = m.Env.PyDict_New(m)
	a = m.M
	if dB == 0 {
		aik = 0
		b1 = aik
		b2 = bp
		b3 = 1526
		b4 = aik
		b5 = ac
		goto o
	}
	ail = 0
	aim = m.G1
	bjs = *(*int32)(unsafe.Add(a, uint32(aim)+uint32(_consts[192])))
	bjt = *(*int32)(unsafe.Add(a, uint32(aim)+uint32(_consts[205])))
	bju = m.Env.PyDict_SetItem(m, dB, bjs, bjt)
	a = m.M
	if bju < ail {
		K4 = ail
		goto b0
	}
	ain = 0
	aio = m.G1
	bjv = *(*int32)(unsafe.Add(a, uint32(aio)+uint32(_consts[194])))
	bjw = *(*int32)(unsafe.Add(a, uint32(aio)+uint32(_consts[74])))
	bjx = m.Env.PyDict_SetItem(m, dB, bjv, bjw)
	a = m.M
	if bjx < ain {
		K4 = ain
		goto b0
	}
	aip = 0
	aiq = m.G1
	bjy = *(*int32)(unsafe.Add(a, uint32(aiq)+uint32(_consts[96])))
	bjz = *(*int32)(unsafe.Add(a, uint32(aiq)+uint32(_consts[195])))
	bjA = m.Env.PyDict_SetItem(m, dB, bjy, bjz)
	a = m.M
	if bjA < aip {
		K4 = aip
		goto b0
	}
	us = m.G1
	bjB = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[280])))
	bjC = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[91])))
	bjD = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[1])))
	bjE = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[281])))
	g6 = Fn9616(m, us+908016, 2, bjB, 0, bjC, bjD, bjE)
	a = m.M
	if g6 == 0 {
		aP2 = 0
		aP3 = 1526
		goto fG
	}
	bjF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g6)+76)) = dB
	ut = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < ut {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = ut + 1
	if ut == 1073741823 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = ut
	if ut != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
c0:
	jE = Fn9619(m, g6)
	a = m.M
	if jE == 0 {
		o5 = 0
		c = g6
		d = b
		e = o5
		f = o5
		g = 1526
		h = ac
		i = o5
		j = o5
		k = o5
		l = o5
		goto a
	}
	air = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < air {
		goto mq
	}
	ais = air + -1
	*(*int32)(unsafe.Add(a, uint32(g6))) = ais
	if ais != 0 {
		goto mq
	}
	m.Env.X_Py_Dealloc(m, g6)
	a = m.M
mq:
	bjG = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bjH = m.G16
	bjI = m.G1
	ait = *(*int32)(unsafe.Add(a, uint32(bjI)+uint32(_consts[198])))
	if bjG != bjH {
		goto yf
	}
	bjJ = m.Env.PyDict_SetItem(m, ac, ait, jE)
	a = m.M
	aiu = bjJ
yg:
	aiv = 0
	if aiv <= aiu {
		goto yh
	}
	uu = 0
	Q = b
	R = aiv
	S = uu
	N = jE
	T = 1526
	U = ac
	V = uu
	W = uu
	X = uu
	Y = uu
	goto d
yf:
	bjK = m.Env.PyObject_SetItem(m, ac, ait, jE)
	a = m.M
	aiu = bjK
	goto yg
yh:
	aiw = *(*int32)(unsafe.Add(a, uint32(jE)))
	if 1073741823 < aiw {
		goto mr
	}
	aix = aiw + -1
	*(*int32)(unsafe.Add(a, uint32(jE))) = aix
	if aix != 0 {
		goto mr
	}
	m.Env.X_Py_Dealloc(m, jE)
	a = m.M
mr:
	g7 = m.Env.PyDict_New(m)
	a = m.M
	if g7 == 0 {
		aiy = 0
		b1 = aiy
		b2 = bp
		b3 = 1533
		b4 = aiy
		b5 = ac
		goto o
	}
	aiz = m.G1
	bjL = *(*int32)(unsafe.Add(a, uint32(aiz)+uint32(_consts[96])))
	bjM = *(*int32)(unsafe.Add(a, uint32(aiz)+uint32(_consts[123])))
	bjN = m.Env.PyDict_SetItem(m, g7, bjL, bjM)
	a = m.M
	if bjN < 0 {
		goto fH
	}
	uv = m.G1
	Fm = 0
	bjO = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[282])))
	bjP = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[91])))
	bjQ = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[1])))
	bjR = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[283])))
	eT = Fn9616(m, uv+908032, Fm, bjO, Fm, bjP, bjQ, bjR)
	a = m.M
	if eT == Fm {
		goto fH
	}
	bjS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eT)+76)) = g7
	uw = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < uw {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(g7))) = uw + 1
	if uw == 1073741823 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(g7))) = uw
	if uw != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
c1:
	bjT = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bjU = m.G16
	bjV = m.G1
	aiA = *(*int32)(unsafe.Add(a, uint32(bjV)+uint32(_consts[212])))
	if bjT != bjU {
		goto yi
	}
	bjW = m.Env.PyDict_SetItem(m, ac, aiA, eT)
	a = m.M
	aiB = bjW
yj:
	aiC = 0
	if aiC <= aiB {
		goto yk
	}
	ux = 0
	c = eT
	d = b
	e = aiC
	f = ux
	g = 1533
	h = ac
	i = ux
	j = ux
	k = ux
	l = ux
	goto a
yi:
	bjX = m.Env.PyObject_SetItem(m, ac, aiA, eT)
	a = m.M
	aiB = bjX
	goto yj
yk:
	aiD = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < aiD {
		goto ms
	}
	aiE = aiD + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = aiE
	if aiE != 0 {
		goto ms
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
ms:
	g8 = m.Env.PyDict_New(m)
	a = m.M
	if g8 == 0 {
		aiF = 0
		b1 = aiF
		b2 = bp
		b3 = 1536
		b4 = aiF
		b5 = ac
		goto o
	}
	aiG = m.G1
	bjY = *(*int32)(unsafe.Add(a, uint32(aiG)+uint32(_consts[96])))
	bjZ = *(*int32)(unsafe.Add(a, uint32(aiG)+uint32(_consts[97])))
	bj0 = m.Env.PyDict_SetItem(m, g8, bjY, bjZ)
	a = m.M
	if bj0 < 0 {
		goto fI
	}
	uy = m.G1
	Fn = 0
	bj1 = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[284])))
	bj2 = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[91])))
	bj3 = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[1])))
	bj4 = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[285])))
	eU = Fn9616(m, uy+908048, Fn, bj1, Fn, bj2, bj3, bj4)
	a = m.M
	if eU == Fn {
		goto fI
	}
	bj5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eU)+76)) = g8
	uz = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < uz {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(g8))) = uz + 1
	if uz == 1073741823 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(g8))) = uz
	if uz != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
c2:
	bj6 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bj7 = m.G16
	bj8 = m.G1
	aiH = *(*int32)(unsafe.Add(a, uint32(bj8)+uint32(_consts[100])))
	if bj6 != bj7 {
		goto yl
	}
	bj9 = m.Env.PyDict_SetItem(m, ac, aiH, eU)
	a = m.M
	aiI = bj9
ym:
	aiJ = 0
	if aiJ <= aiI {
		goto yn
	}
	uA = 0
	Q = b
	R = aiJ
	S = uA
	N = eU
	T = 1536
	U = ac
	V = uA
	W = uA
	X = uA
	Y = uA
	goto d
yl:
	bka = m.Env.PyObject_SetItem(m, ac, aiH, eU)
	a = m.M
	aiI = bka
	goto ym
yn:
	aiK = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < aiK {
		goto mt
	}
	aiL = aiK + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = aiL
	if aiL != 0 {
		goto mt
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
mt:
	eV = m.Env.PyDict_New(m)
	a = m.M
	if eV == 0 {
		aiM = 0
		b1 = aiM
		b2 = bp
		b3 = 1539
		b4 = aiM
		b5 = ac
		goto o
	}
	aiN = m.G1
	bkb = *(*int32)(unsafe.Add(a, uint32(aiN)+uint32(_consts[286])))
	bkc = *(*int32)(unsafe.Add(a, uint32(aiN)+uint32(_consts[205])))
	bkd = m.Env.PyDict_SetItem(m, eV, bkb, bkc)
	a = m.M
	if bkd < 0 {
		goto b1
	}
	aiO = m.G1
	bke = *(*int32)(unsafe.Add(a, uint32(aiO)+uint32(_consts[96])))
	bkf = *(*int32)(unsafe.Add(a, uint32(aiO)+uint32(_consts[94])))
	bkg = m.Env.PyDict_SetItem(m, eV, bke, bkf)
	a = m.M
	if bkg < 0 {
		goto b1
	}
	uB = m.G1
	Fo = 0
	bkh = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[287])))
	bki = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[91])))
	bkj = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[1])))
	bkk = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[288])))
	eW = Fn9616(m, uB+908064, Fo, bkh, Fo, bki, bkj, bkk)
	a = m.M
	if eW == Fo {
		goto b1
	}
	bkl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eW)+76)) = eV
	uC = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < uC {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(eV))) = uC + 1
	if uC == 1073741823 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(eV))) = uC
	if uC != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
c3:
	bkm = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bkn = m.G16
	bko = m.G1
	aiP = *(*int32)(unsafe.Add(a, uint32(bko)+uint32(_consts[289])))
	if bkm != bkn {
		goto yo
	}
	bkp = m.Env.PyDict_SetItem(m, ac, aiP, eW)
	a = m.M
	aiQ = bkp
yp:
	aiR = 0
	if aiR <= aiQ {
		goto yq
	}
	uD = 0
	c = eW
	d = b
	e = aiR
	f = uD
	g = 1539
	h = ac
	i = uD
	j = uD
	k = uD
	l = uD
	goto a
yo:
	bkq = m.Env.PyObject_SetItem(m, ac, aiP, eW)
	a = m.M
	aiQ = bkq
	goto yp
yq:
	aiS = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < aiS {
		goto mu
	}
	aiT = aiS + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = aiT
	if aiT != 0 {
		goto mu
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
mu:
	aiU = m.G1
	bkr = *(*int32)(unsafe.Add(a, uint32(aiU)+uint32(_consts[4])))
	bks = *(*int32)(unsafe.Add(a, uint32(aiU)+uint32(_consts[276])))
	bkt = m.G8
	jF = Fn9617(m, bkt, bks, bkr, ac)
	a = m.M
	if jF == 0 {
		aiV = 0
		b1 = aiV
		b2 = bp
		b3 = ah7
		b4 = aiV
		b5 = ac
		goto o
	}
	bku = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jF)
	a = m.M
	aiW = 0
	aiX = m.G1
	bkv = *(*int32)(unsafe.Add(a, uint32(aiX)+uint32(_consts[1])))
	bkw = *(*int32)(unsafe.Add(a, uint32(aiX)+uint32(_consts[276])))
	bkx = m.Env.PyDict_SetItem(m, bkv, bkw, jF)
	a = m.M
	if !(aiW <= bkx) {
		uE = 0
		c = jF
		d = b
		e = aiW
		f = uE
		g = 1449
		h = ac
		i = uE
		j = uE
		k = uE
		l = uE
		goto a
	}
	aiY = *(*int32)(unsafe.Add(a, uint32(jF)))
	if 1073741823 < aiY {
		goto mv
	}
	aiZ = aiY + -1
	*(*int32)(unsafe.Add(a, uint32(jF))) = aiZ
	if aiZ != 0 {
		goto mv
	}
	m.Env.X_Py_Dealloc(m, jF)
	a = m.M
mv:
	ai0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ai0 {
		goto as
	}
	ai1 = ai0 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ai1
	if ai1 != 0 {
		goto as
	}
	ai2 = ac
	goto mk
ya:
	ai5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai5
	bkA = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bkA
	ai6 = m.G1
	bkB = *(*int32)(unsafe.Add(a, uint32(ai6)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bkB
	jG = *(*int32)(unsafe.Add(a, uint32(ai6)+uint32(_consts[291])))
	if jG != 0 {
		goto yr
	}
	ajc = o6
ys:
	aQ9 = ai5
	aRa = ajc
	aRb = 1546
	aRc = 0
	goto fb
yt:
	ajd = m.G1
	bkC = *(*int32)(unsafe.Add(a, uint32(ajd)+uint32(_consts[1])))
	bkD = *(*int32)(unsafe.Add(a, uint32(ajd)+uint32(_consts[290])))
	bkE = m.Env.PyDict_SetItem(m, bkC, bkD, o7)
	a = m.M
	if 0 <= bkE {
		goto yu
	}
	o8 = 0
	p = o8
	n = b
	w = bp
	q = o8
	x = ai3
	r = o8
	s = o8
	t = o8
	u = o8
	v = o7
	goto b
yr:
	ai7 = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < ai7 {
		goto yv
	}
	*(*int32)(unsafe.Add(a, uint32(jG))) = ai7 + 1
yv:
	o7 = m.Env.PyObject_Vectorcall(m, o6, b+68, int32(-2147483647), jG)
	a = m.M
	ai8 = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < ai8 {
		goto mw
	}
	ai9 = ai8 + -1
	*(*int32)(unsafe.Add(a, uint32(jG))) = ai9
	if ai9 != 0 {
		goto mw
	}
	m.Env.X_Py_Dealloc(m, jG)
	a = m.M
mw:
	aja = *(*int32)(unsafe.Add(a, uint32(o6)))
	if 1073741823 < aja {
		goto mx
	}
	ajb = aja + -1
	*(*int32)(unsafe.Add(a, uint32(o6))) = ajb
	if ajb != 0 {
		goto mx
	}
	m.Env.X_Py_Dealloc(m, o6)
	a = m.M
mx:
	if o7 != 0 {
		goto yt
	}
	ajc = 0
	goto ys
yu:
	aje = *(*int32)(unsafe.Add(a, uint32(o7)))
	if 1073741823 < aje {
		goto my
	}
	ajf = aje + -1
	*(*int32)(unsafe.Add(a, uint32(o7))) = ajf
	if ajf != 0 {
		goto my
	}
	m.Env.X_Py_Dealloc(m, o7)
	a = m.M
my:
	ajg = 1549
	bkF = m.G1
	bkG = *(*int32)(unsafe.Add(a, uint32(bkF)+uint32(_consts[43])))
	jH = Fn9611(m, bkG)
	a = m.M
	if jH == 0 {
		ce = bp
		cf = ajg
		goto q
	}
	bkH = m.G1
	bkI = *(*int32)(unsafe.Add(a, uint32(bkH)+uint32(_consts[290])))
	o9 = Fn9611(m, bkI)
	a = m.M
	if o9 == 0 {
		K0 = bp
		K1 = ajg
		K2 = jH
		goto b2
	}
	pa = Fn9618(m, jH, o9)
	a = m.M
	if pa == 0 {
		pb = 0
		Q = b
		R = pb
		S = pb
		N = o9
		T = 1549
		U = jH
		V = pb
		W = pb
		X = pb
		Y = pb
		goto d
	}
	ajh = *(*int32)(unsafe.Add(a, uint32(jH)))
	if 1073741823 < ajh {
		goto mz
	}
	aji = ajh + -1
	*(*int32)(unsafe.Add(a, uint32(jH))) = aji
	if aji != 0 {
		goto mz
	}
	m.Env.X_Py_Dealloc(m, jH)
	a = m.M
mz:
	ajj = *(*int32)(unsafe.Add(a, uint32(o9)))
	if 1073741823 < ajj {
		goto mA
	}
	ajk = ajj + -1
	*(*int32)(unsafe.Add(a, uint32(o9))) = ajk
	if ajk != 0 {
		goto mA
	}
	m.Env.X_Py_Dealloc(m, o9)
	a = m.M
mA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pa
	g9 = 1
	bq = m.Env.PyTuple_FromArray(m, b+64, g9)
	a = m.M
	if bq != 0 {
		goto yw
	}
	alN = g9
	alO = 1549
	alP = 0
	alQ = pa
yx:
	alR = 0
	aR0 = alR
	aR1 = alN
	aR2 = alR
	aR3 = alO
	aR4 = alP
	aR5 = alQ
	goto eV
yy:
	alS = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < alS {
		goto mB
	}
	alT = alS + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = alT
	if alT != 0 {
		goto mB
	}
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
mB:
	alU = 1764
	bon = m.G1
	boo = *(*int32)(unsafe.Add(a, uint32(bon)+uint32(_consts[292])))
	jS = Fn9611(m, boo)
	a = m.M
	if jS == 0 {
		ce = jL
		cf = alU
		goto q
	}
	bop = m.G1
	boq = *(*int32)(unsafe.Add(a, uint32(bop)+uint32(_consts[290])))
	pm = Fn9611(m, boq)
	a = m.M
	if pm != 0 {
		goto yz
	}
	alV = 0
	aRV = alV
	aRW = jL
	aRX = alV
	aRY = alU
	aRZ = jS
	goto eW
yw:
	ajl = *(*int32)(unsafe.Add(a, uint32(pa)))
	if 1073741823 < ajl {
		goto mC
	}
	ajm = ajl + -1
	*(*int32)(unsafe.Add(a, uint32(pa))) = ajm
	if ajm != 0 {
		goto mC
	}
	m.Env.X_Py_Dealloc(m, pa)
	a = m.M
mC:
	ajn = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ajn {
		goto yA
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ajn + 1
yA:
	Fp = 1549
	cM = Fn9613(m, bq)
	a = m.M
	if cM == 0 {
		pc = 0
		Q = b
		R = pc
		S = bq
		N = bq
		T = Fp
		U = pc
		V = pc
		W = pc
		X = pc
		Y = pc
		goto d
	}
	ajo = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ajo {
		goto mD
	}
	ajp = ajo + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = ajp
	if ajp != 0 {
		goto mD
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
mD:
	ha = Fn9614(m, cM)
	a = m.M
	if ha == 0 {
		pd = 0
		Q = b
		R = pd
		S = pd
		N = bq
		T = Fp
		U = cM
		V = pd
		W = pd
		X = pd
		Y = pd
		goto d
	}
	ajq = m.G1
	ajr = *(*int32)(unsafe.Add(a, uint32(ajq)+uint32(_consts[292])))
	bkJ = *(*int32)(unsafe.Add(a, uint32(ajq)+uint32(_consts[91])))
	ar = Fn9615(m, ha, cM, ajr, ajr, bkJ, 0)
	a = m.M
	if ar == 0 {
		uF = 0
		Q = b
		R = uF
		S = ha
		N = bq
		T = Fp
		U = cM
		V = uF
		W = uF
		X = uF
		Y = uF
		goto d
	}
	if cM == bq {
		goto yB
	}
	ajs = 0
	bkK = m.G1
	bkL = m.Env.PyDict_SetItemString(m, ar, bkK+96495, bq)
	a = m.M
	if !(ajs <= bkL) {
		f3 = bq
		f4 = 1549
		f5 = ajs
		goto I
	}
yB:
	ajt = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ajt {
		goto mE
	}
	aju = ajt + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = aju
	if aju != 0 {
		goto mE
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
mE:
	Fq = 1550
	eX = m.Env.PyDict_New(m)
	a = m.M
	if eX == 0 {
		iH = Fq
		goto P
	}
	ajv = m.G1
	bkM = *(*int32)(unsafe.Add(a, uint32(ajv)+uint32(_consts[293])))
	bkN = *(*int32)(unsafe.Add(a, uint32(ajv)+uint32(_consts[290])))
	bkO = m.Env.PyDict_SetItem(m, eX, bkM, bkN)
	a = m.M
	if bkO < 0 {
		goto b3
	}
	ajw = m.G1
	bkP = *(*int32)(unsafe.Add(a, uint32(ajw)+uint32(_consts[96])))
	bkQ = *(*int32)(unsafe.Add(a, uint32(ajw)+uint32(_consts[294])))
	bkR = m.Env.PyDict_SetItem(m, eX, bkP, bkQ)
	a = m.M
	if bkR < 0 {
		goto b3
	}
	uG = m.G1
	Fr = 0
	bkS = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[295])))
	bkT = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[91])))
	bkU = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[1])))
	bkV = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[296])))
	eY = Fn9616(m, uG+908080, Fr, bkS, Fr, bkT, bkU, bkV)
	a = m.M
	if eY == Fr {
		goto b3
	}
	bkW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eY)+76)) = eX
	uH = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < uH {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(eX))) = uH + 1
	if uH == 1073741823 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(eX))) = uH
	if uH != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
c4:
	bkX = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	bkY = m.G16
	bkZ = m.G1
	ajx = *(*int32)(unsafe.Add(a, uint32(bkZ)+uint32(_consts[297])))
	if bkX != bkY {
		goto yC
	}
	bk0 = m.Env.PyDict_SetItem(m, ar, ajx, eY)
	a = m.M
	ajy = bk0
yD:
	if 0 <= ajy {
		goto yE
	}
	Fs = 0
	f6 = Fs
	f7 = Fq
	f8 = eY
	f9 = Fs
	ga = Fs
	goto H
yC:
	bk1 = m.Env.PyObject_SetItem(m, ar, ajx, eY)
	a = m.M
	ajy = bk1
	goto yD
yE:
	ajz = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < ajz {
		goto mF
	}
	ajA = ajz + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = ajA
	if ajA != 0 {
		goto mF
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
mF:
	Ft = 1553
	hb = m.Env.PyDict_New(m)
	a = m.M
	if hb == 0 {
		iH = Ft
		goto P
	}
	ajB = m.G1
	bk2 = *(*int32)(unsafe.Add(a, uint32(ajB)+uint32(_consts[96])))
	bk3 = *(*int32)(unsafe.Add(a, uint32(ajB)+uint32(_consts[290])))
	bk4 = m.Env.PyDict_SetItem(m, hb, bk2, bk3)
	a = m.M
	if bk4 < 0 {
		goto fJ
	}
	uI = m.G1
	Fu = 0
	bk5 = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[298])))
	bk6 = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[91])))
	bk7 = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[1])))
	bk8 = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[299])))
	eZ = Fn9616(m, uI+908096, Fu, bk5, Fu, bk6, bk7, bk8)
	a = m.M
	if eZ == Fu {
		goto fJ
	}
	bk9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eZ)+76)) = hb
	uJ = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < uJ {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(hb))) = uJ + 1
	if uJ == 1073741823 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(hb))) = uJ
	if uJ != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
c5:
	bla = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	blb = m.G16
	blc = m.G1
	ajC = *(*int32)(unsafe.Add(a, uint32(blc)+uint32(_consts[300])))
	if bla != blb {
		goto yF
	}
	bld = m.Env.PyDict_SetItem(m, ar, ajC, eZ)
	a = m.M
	ajD = bld
yG:
	if 0 <= ajD {
		goto yH
	}
	f3 = eZ
	f4 = Ft
	f5 = 0
	goto I
yF:
	ble = m.Env.PyObject_SetItem(m, ar, ajC, eZ)
	a = m.M
	ajD = ble
	goto yG
yH:
	ajE = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < ajE {
		goto mG
	}
	ajF = ajE + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = ajF
	if ajF != 0 {
		goto mG
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
mG:
	Fv = 1561
	e0 = m.Env.PyDict_New(m)
	a = m.M
	if e0 == 0 {
		iH = Fv
		goto P
	}
	ajG = m.G1
	blf = *(*int32)(unsafe.Add(a, uint32(ajG)+uint32(_consts[286])))
	blg = *(*int32)(unsafe.Add(a, uint32(ajG)+uint32(_consts[205])))
	blh = m.Env.PyDict_SetItem(m, e0, blf, blg)
	a = m.M
	if blh < 0 {
		goto b4
	}
	ajH = m.G1
	bli = *(*int32)(unsafe.Add(a, uint32(ajH)+uint32(_consts[96])))
	blj = *(*int32)(unsafe.Add(a, uint32(ajH)+uint32(_consts[94])))
	blk = m.Env.PyDict_SetItem(m, e0, bli, blj)
	a = m.M
	if blk < 0 {
		goto b4
	}
	uK = m.G1
	Fw = 0
	bll = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[301])))
	blm = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[91])))
	bln = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[1])))
	blo = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[302])))
	e1 = Fn9616(m, uK+908112, Fw, bll, Fw, blm, bln, blo)
	a = m.M
	if e1 == Fw {
		goto b4
	}
	blp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e1)+76)) = e0
	uL = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < uL {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = uL + 1
	if uL == 1073741823 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = uL
	if uL != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
c6:
	blq = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	blr = m.G16
	bls = m.G1
	ajI = *(*int32)(unsafe.Add(a, uint32(bls)+uint32(_consts[289])))
	if blq != blr {
		goto yI
	}
	blt = m.Env.PyDict_SetItem(m, ar, ajI, e1)
	a = m.M
	ajJ = blt
yJ:
	if 0 <= ajJ {
		goto yK
	}
	Fx = 0
	f6 = Fx
	f7 = Fv
	f8 = e1
	f9 = Fx
	ga = Fx
	goto H
yI:
	blu = m.Env.PyObject_SetItem(m, ar, ajI, e1)
	a = m.M
	ajJ = blu
	goto yJ
yK:
	ajK = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < ajK {
		goto mH
	}
	ajL = ajK + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = ajL
	if ajL != 0 {
		goto mH
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
mH:
	Fy = 1564
	hc = m.Env.PyDict_New(m)
	a = m.M
	if hc == 0 {
		iH = Fy
		goto P
	}
	ajM = m.G1
	blv = *(*int32)(unsafe.Add(a, uint32(ajM)+uint32(_consts[96])))
	blw = *(*int32)(unsafe.Add(a, uint32(ajM)+uint32(_consts[97])))
	blx = m.Env.PyDict_SetItem(m, hc, blv, blw)
	a = m.M
	if blx < 0 {
		goto fK
	}
	uM = m.G1
	Fz = 0
	bly = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[303])))
	blz = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[91])))
	blA = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[1])))
	blB = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[304])))
	e2 = Fn9616(m, uM+908128, Fz, bly, Fz, blz, blA, blB)
	a = m.M
	if e2 == Fz {
		goto fK
	}
	blC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e2)+76)) = hc
	uN = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < uN {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(hc))) = uN + 1
	if uN == 1073741823 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(hc))) = uN
	if uN != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
c7:
	blD = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	blE = m.G16
	blF = m.G1
	ajN = *(*int32)(unsafe.Add(a, uint32(blF)+uint32(_consts[100])))
	if blD != blE {
		goto yL
	}
	blG = m.Env.PyDict_SetItem(m, ar, ajN, e2)
	a = m.M
	ajO = blG
yM:
	if 0 <= ajO {
		goto yN
	}
	f3 = e2
	f4 = Fy
	f5 = 0
	goto I
yL:
	blH = m.Env.PyObject_SetItem(m, ar, ajN, e2)
	a = m.M
	ajO = blH
	goto yM
yN:
	ajP = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < ajP {
		goto mI
	}
	ajQ = ajP + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = ajQ
	if ajQ != 0 {
		goto mI
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
mI:
	FA = 1567
	hd = m.Env.PyDict_New(m)
	a = m.M
	if hd == 0 {
		iH = FA
		goto P
	}
	ajR = m.G1
	blI = *(*int32)(unsafe.Add(a, uint32(ajR)+uint32(_consts[96])))
	blJ = *(*int32)(unsafe.Add(a, uint32(ajR)+uint32(_consts[123])))
	blK = m.Env.PyDict_SetItem(m, hd, blI, blJ)
	a = m.M
	if blK < 0 {
		goto fL
	}
	uO = m.G1
	FB = 0
	blL = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[305])))
	blM = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[91])))
	blN = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[1])))
	blO = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[306])))
	e3 = Fn9616(m, uO+908144, FB, blL, FB, blM, blN, blO)
	a = m.M
	if e3 == FB {
		goto fL
	}
	blP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e3)+76)) = hd
	uP = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < uP {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(hd))) = uP + 1
	if uP == 1073741823 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(hd))) = uP
	if uP != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
c8:
	blQ = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	blR = m.G16
	blS = m.G1
	ajS = *(*int32)(unsafe.Add(a, uint32(blS)+uint32(_consts[307])))
	if blQ != blR {
		goto yO
	}
	blT = m.Env.PyDict_SetItem(m, ar, ajS, e3)
	a = m.M
	ajT = blT
yP:
	if 0 <= ajT {
		goto yQ
	}
	FC = 0
	f6 = FC
	f7 = FA
	f8 = e3
	f9 = FC
	ga = FC
	goto H
yO:
	blU = m.Env.PyObject_SetItem(m, ar, ajS, e3)
	a = m.M
	ajT = blU
	goto yP
yQ:
	ajU = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < ajU {
		goto mJ
	}
	ajV = ajU + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = ajV
	if ajV != 0 {
		goto mJ
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
mJ:
	FD = 1570
	he = m.Env.PyDict_New(m)
	a = m.M
	if he == 0 {
		iH = FD
		goto P
	}
	ajW = m.G1
	blV = *(*int32)(unsafe.Add(a, uint32(ajW)+uint32(_consts[96])))
	blW = *(*int32)(unsafe.Add(a, uint32(ajW)+uint32(_consts[123])))
	blX = m.Env.PyDict_SetItem(m, he, blV, blW)
	a = m.M
	if blX < 0 {
		goto fM
	}
	uQ = m.G1
	FE = 0
	blY = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[308])))
	blZ = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[91])))
	bl0 = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[1])))
	bl1 = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[309])))
	e4 = Fn9616(m, uQ+908160, FE, blY, FE, blZ, bl0, bl1)
	a = m.M
	if e4 == FE {
		goto fM
	}
	bl2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e4)+76)) = he
	uR = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < uR {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(he))) = uR + 1
	if uR == 1073741823 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(he))) = uR
	if uR != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
c9:
	bl3 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	bl4 = m.G16
	bl5 = m.G1
	ajX = *(*int32)(unsafe.Add(a, uint32(bl5)+uint32(_consts[212])))
	if bl3 != bl4 {
		goto yR
	}
	bl6 = m.Env.PyDict_SetItem(m, ar, ajX, e4)
	a = m.M
	ajY = bl6
yS:
	if 0 <= ajY {
		goto yT
	}
	f3 = e4
	f4 = FD
	f5 = 0
	goto I
yR:
	bl7 = m.Env.PyObject_SetItem(m, ar, ajX, e4)
	a = m.M
	ajY = bl7
	goto yS
yT:
	ajZ = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < ajZ {
		goto mK
	}
	aj0 = ajZ + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = aj0
	if aj0 != 0 {
		goto mK
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
mK:
	FF = 1573
	hf = m.Env.PyDict_New(m)
	a = m.M
	if hf == 0 {
		iH = FF
		goto P
	}
	aj1 = m.G1
	bl8 = *(*int32)(unsafe.Add(a, uint32(aj1)+uint32(_consts[96])))
	bl9 = *(*int32)(unsafe.Add(a, uint32(aj1)+uint32(_consts[310])))
	bma = m.Env.PyDict_SetItem(m, hf, bl8, bl9)
	a = m.M
	if bma < 0 {
		goto fN
	}
	uS = m.G1
	FG = 0
	bmb = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[311])))
	bmc = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[91])))
	bmd = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[1])))
	bme = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[312])))
	e5 = Fn9616(m, uS+908176, FG, bmb, FG, bmc, bmd, bme)
	a = m.M
	if e5 == FG {
		goto fN
	}
	bmf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e5)+76)) = hf
	uT = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < uT {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(hf))) = uT + 1
	if uT == 1073741823 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(hf))) = uT
	if uT != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
da:
	bmg = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	bmh = m.G16
	bmi = m.G1
	aj2 = *(*int32)(unsafe.Add(a, uint32(bmi)+uint32(_consts[313])))
	if bmg != bmh {
		goto yU
	}
	bmj = m.Env.PyDict_SetItem(m, ar, aj2, e5)
	a = m.M
	aj3 = bmj
yV:
	if 0 <= aj3 {
		goto yW
	}
	FH = 0
	f6 = FH
	f7 = FF
	f8 = e5
	f9 = FH
	ga = FH
	goto H
yU:
	bmk = m.Env.PyObject_SetItem(m, ar, aj2, e5)
	a = m.M
	aj3 = bmk
	goto yV
yW:
	aj4 = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < aj4 {
		goto mL
	}
	aj5 = aj4 + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = aj5
	if aj5 != 0 {
		goto mL
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
mL:
	aj6 = 1549
	bml = m.G1
	bmm = *(*int32)(unsafe.Add(a, uint32(bml)+uint32(_consts[292])))
	jI = Fn9617(m, ha, bmm, cM, ar)
	a = m.M
	if jI == 0 {
		iH = aj6
		goto P
	}
	bmn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jI)
	a = m.M
	aj7 = m.G1
	bmo = *(*int32)(unsafe.Add(a, uint32(aj7)+uint32(_consts[1])))
	bmp = *(*int32)(unsafe.Add(a, uint32(aj7)+uint32(_consts[292])))
	bmq = m.Env.PyDict_SetItem(m, bmo, bmp, jI)
	a = m.M
	if !(0 <= bmq) {
		FI = 0
		f6 = FI
		f7 = aj6
		f8 = jI
		f9 = FI
		ga = FI
		goto H
	}
	aj8 = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < aj8 {
		goto mM
	}
	aj9 = aj8 + -1
	*(*int32)(unsafe.Add(a, uint32(jI))) = aj9
	if aj9 != 0 {
		goto mM
	}
	m.Env.X_Py_Dealloc(m, jI)
	a = m.M
mM:
	aka = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aka {
		goto mN
	}
	akb = aka + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = akb
	if akb != 0 {
		goto mN
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
mN:
	akc = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < akc {
		goto mO
	}
	akd = akc + -1
	*(*int32)(unsafe.Add(a, uint32(ha))) = akd
	if akd != 0 {
		goto mO
	}
	m.Env.X_Py_Dealloc(m, ha)
	a = m.M
mO:
	ake = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < ake {
		goto mP
	}
	akf = ake + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = akf
	if akf != 0 {
		goto mP
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
mP:
	FJ = 1577
	dC = m.Env.PyDict_New(m)
	a = m.M
	if dC == 0 {
		yY = g9
		yZ = FJ
		goto ah
	}
	akg = m.G1
	bmr = *(*int32)(unsafe.Add(a, uint32(akg)+uint32(_consts[314])))
	bms = *(*int32)(unsafe.Add(a, uint32(akg)+uint32(_consts[315])))
	bmt = m.Env.PyDict_SetItem(m, dC, bmr, bms)
	a = m.M
	if bmt < 0 {
		goto aV
	}
	akh = m.G1
	bmu = *(*int32)(unsafe.Add(a, uint32(akh)+uint32(_consts[316])))
	bmv = *(*int32)(unsafe.Add(a, uint32(akh)+uint32(_consts[317])))
	bmw = m.Env.PyDict_SetItem(m, dC, bmu, bmv)
	a = m.M
	if bmw < 0 {
		goto aV
	}
	aki = m.G1
	bmx = *(*int32)(unsafe.Add(a, uint32(aki)+uint32(_consts[96])))
	bmy = *(*int32)(unsafe.Add(a, uint32(aki)+uint32(_consts[318])))
	bmz = m.Env.PyDict_SetItem(m, dC, bmx, bmy)
	a = m.M
	if bmz < 0 {
		goto aV
	}
	uU = m.G1
	FK = 0
	bmA = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[319])))
	bmB = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[91])))
	bmC = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[1])))
	bmD = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[320])))
	hg = Fn9616(m, uU+908192, FK, bmA, FK, bmB, bmC, bmD)
	a = m.M
	if hg == FK {
		goto aV
	}
	bmE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hg)+76)) = dC
	uV = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < uV {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = uV + 1
	if uV == 1073741823 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = uV
	if uV != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
db:
	akj = m.G1
	bmF = *(*int32)(unsafe.Add(a, uint32(akj)+uint32(_consts[1])))
	bmG = *(*int32)(unsafe.Add(a, uint32(akj)+uint32(_consts[319])))
	bmH = m.Env.PyDict_SetItem(m, bmF, bmG, hg)
	a = m.M
	if !(0 <= bmH) {
		pe = 0
		p = pe
		n = b
		w = g9
		q = pe
		x = FJ
		r = pe
		s = hg
		t = pe
		u = pe
		v = pe
		goto b
	}
	akk = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < akk {
		goto mQ
	}
	akl = akk + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = akl
	if akl != 0 {
		goto mQ
	}
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
mQ:
	FL = 1584
	bmI = m.G1
	bmJ = *(*int32)(unsafe.Add(a, uint32(bmI)+uint32(_consts[292])))
	jJ = Fn9611(m, bmJ)
	a = m.M
	if jJ == 0 {
		ce = g9
		cf = FL
		goto q
	}
	bmK = m.G1
	bmL = *(*int32)(unsafe.Add(a, uint32(bmK)+uint32(_consts[290])))
	pf = Fn9611(m, bmL)
	a = m.M
	if pf == 0 {
		pg = 0
		p = pg
		n = b
		w = g9
		q = pg
		x = FL
		r = pg
		s = jJ
		t = pg
		u = pg
		v = pg
		goto b
	}
	ph = Fn9618(m, jJ, pf)
	a = m.M
	if ph == 0 {
		uW = 0
		p = uW
		n = b
		w = g9
		q = uW
		x = FL
		r = uW
		s = jJ
		t = uW
		u = uW
		v = pf
		goto b
	}
	akm = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < akm {
		goto mR
	}
	akn = akm + -1
	*(*int32)(unsafe.Add(a, uint32(jJ))) = akn
	if akn != 0 {
		goto mR
	}
	m.Env.X_Py_Dealloc(m, jJ)
	a = m.M
mR:
	ako = *(*int32)(unsafe.Add(a, uint32(pf)))
	if 1073741823 < ako {
		goto mS
	}
	akp = ako + -1
	*(*int32)(unsafe.Add(a, uint32(pf))) = akp
	if akp != 0 {
		goto mS
	}
	m.Env.X_Py_Dealloc(m, pf)
	a = m.M
mS:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ph
	br = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if br == 0 {
		jK = 0
		c = ph
		d = b
		e = jK
		f = jK
		g = 1584
		h = jK
		i = jK
		j = jK
		k = jK
		l = jK
		goto a
	}
	akq = *(*int32)(unsafe.Add(a, uint32(ph)))
	if 1073741823 < akq {
		goto mT
	}
	akr = akq + -1
	*(*int32)(unsafe.Add(a, uint32(ph))) = akr
	if akr != 0 {
		goto mT
	}
	m.Env.X_Py_Dealloc(m, ph)
	a = m.M
mT:
	aks = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < aks {
		goto yX
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = aks + 1
yX:
	aA = Fn9613(m, br)
	a = m.M
	if aA == 0 {
		pi = 0
		c = br
		d = b
		e = pi
		f = pi
		g = 1584
		h = br
		i = pi
		j = pi
		k = pi
		l = pi
		goto a
	}
	akt = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < akt {
		goto mU
	}
	aku = akt + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = aku
	if aku != 0 {
		goto mU
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
mU:
	jL = 1
	aP = Fn9614(m, aA)
	a = m.M
	if aP == 0 {
		FM = 0
		aRe = FM
		aRf = jL
		aRg = FM
		aRh = 1584
		aRi = FM
		aRj = br
		aRk = aA
		goto e8
	}
	FN = m.G1
	akv = *(*int32)(unsafe.Add(a, uint32(FN)+uint32(_consts[321])))
	bmM = *(*int32)(unsafe.Add(a, uint32(FN)+uint32(_consts[91])))
	bmN = *(*int32)(unsafe.Add(a, uint32(FN)+uint32(_consts[322])))
	an = Fn9615(m, aP, aA, akv, akv, bmM, bmN)
	a = m.M
	if an == 0 {
		z4 = 0
		aPV = z4
		aPW = br
		aPX = z4
		aPY = z4
		aPZ = z4
		goto fO
	}
	if aA == br {
		goto yY
	}
	bmO = m.G1
	bmP = m.Env.PyDict_SetItemString(m, an, bmO+96495, br)
	a = m.M
	if !(0 <= bmP) {
		z5 = 0
		c = aP
		d = b
		e = aA
		f = z5
		g = 1584
		h = br
		i = an
		j = z5
		k = z5
		l = z5
		goto a
	}
yY:
	akw = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < akw {
		goto mV
	}
	akx = akw + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = akx
	if akx != 0 {
		goto mV
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
mV:
	FO = 1695
	hh = m.Env.PyDict_New(m)
	a = m.M
	if hh == 0 {
		aPT = FO
		goto fP
	}
	aky = m.G1
	bmQ = *(*int32)(unsafe.Add(a, uint32(aky)+uint32(_consts[96])))
	bmR = *(*int32)(unsafe.Add(a, uint32(aky)+uint32(_consts[310])))
	bmS = m.Env.PyDict_SetItem(m, hh, bmQ, bmR)
	a = m.M
	if bmS < 0 {
		goto fQ
	}
	uX = m.G1
	FP = 0
	bmT = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[323])))
	bmU = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[91])))
	bmV = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[1])))
	bmW = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[324])))
	e6 = Fn9616(m, uX+908208, FP, bmT, FP, bmU, bmV, bmW)
	a = m.M
	if e6 == FP {
		goto fQ
	}
	bmX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e6)+76)) = hh
	uY = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < uY {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(hh))) = uY + 1
	if uY == 1073741823 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(hh))) = uY
	if uY != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
dc:
	bmY = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bmZ = m.G16
	bm0 = m.G1
	akz = *(*int32)(unsafe.Add(a, uint32(bm0)+uint32(_consts[313])))
	if bmY != bmZ {
		goto yZ
	}
	bm1 = m.Env.PyDict_SetItem(m, an, akz, e6)
	a = m.M
	akA = bm1
y0:
	if 0 <= akA {
		goto y1
	}
	KU = e6
	KV = FO
	goto b5
yZ:
	bm2 = m.Env.PyObject_SetItem(m, an, akz, e6)
	a = m.M
	akA = bm2
	goto y0
y1:
	akB = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < akB {
		goto mW
	}
	akC = akB + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = akC
	if akC != 0 {
		goto mW
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
mW:
	z6 = 1698
	dD = m.Env.PyDict_New(m)
	a = m.M
	if dD == 0 {
		aPT = z6
		goto fP
	}
	akD = m.G1
	bm3 = *(*int32)(unsafe.Add(a, uint32(akD)+uint32(_consts[192])))
	bm4 = *(*int32)(unsafe.Add(a, uint32(akD)+uint32(_consts[193])))
	bm5 = m.Env.PyDict_SetItem(m, dD, bm3, bm4)
	a = m.M
	if bm5 < 0 {
		goto aW
	}
	akE = m.G1
	bm6 = *(*int32)(unsafe.Add(a, uint32(akE)+uint32(_consts[194])))
	bm7 = *(*int32)(unsafe.Add(a, uint32(akE)+uint32(_consts[74])))
	bm8 = m.Env.PyDict_SetItem(m, dD, bm6, bm7)
	a = m.M
	if bm8 < 0 {
		goto aW
	}
	akF = m.G1
	bm9 = *(*int32)(unsafe.Add(a, uint32(akF)+uint32(_consts[96])))
	bna = *(*int32)(unsafe.Add(a, uint32(akF)+uint32(_consts[195])))
	bnb = m.Env.PyDict_SetItem(m, dD, bm9, bna)
	a = m.M
	if bnb < 0 {
		goto aW
	}
	uZ = m.G1
	bnc = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[325])))
	akG = 0
	bnd = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[91])))
	bne = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[1])))
	bnf = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[326])))
	hi = Fn9616(m, uZ+908224, 2, bnc, akG, bnd, bne, bnf)
	a = m.M
	if hi == akG {
		goto aW
	}
	bng = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hi)+76)) = dD
	u0 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < u0 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = u0 + 1
	if u0 == 1073741823 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = u0
	if u0 != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
dd:
	jM = Fn9619(m, hi)
	a = m.M
	if jM == 0 {
		akH = 0
		cU = aP
		cV = aA
		cW = akH
		cX = z6
		cY = hi
		cZ = an
		c0 = akH
		goto x
	}
	akI = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < akI {
		goto mX
	}
	akJ = akI + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = akJ
	if akJ != 0 {
		goto mX
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
mX:
	bnh = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bni = m.G16
	bnj = m.G1
	akK = *(*int32)(unsafe.Add(a, uint32(bnj)+uint32(_consts[198])))
	if bnh != bni {
		goto y2
	}
	bnk = m.Env.PyDict_SetItem(m, an, akK, jM)
	a = m.M
	akL = bnk
y3:
	if 0 <= akL {
		goto y4
	}
	KU = jM
	KV = z6
	goto b5
y2:
	bnl = m.Env.PyObject_SetItem(m, an, akK, jM)
	a = m.M
	akL = bnl
	goto y3
y4:
	akM = *(*int32)(unsafe.Add(a, uint32(jM)))
	if 1073741823 < akM {
		goto mY
	}
	akN = akM + -1
	*(*int32)(unsafe.Add(a, uint32(jM))) = akN
	if akN != 0 {
		goto mY
	}
	m.Env.X_Py_Dealloc(m, jM)
	a = m.M
mY:
	bnm = m.G1
	bnn = *(*int32)(unsafe.Add(a, uint32(bnm)+uint32(_consts[57])))
	cz = Fn9611(m, bnn)
	a = m.M
	if cz == 0 {
		goto fR
	}
	z7 = 0
	bno = m.G1
	bnp = *(*int32)(unsafe.Add(a, uint32(bno)+uint32(_consts[58])))
	hj = Fn9611(m, bnp)
	a = m.M
	if hj != 0 {
		goto y5
	}
	akS = 1739
y6:
	akT = 0
	ed = aP
	ee = akT
	ef = cz
	eg = z7
	eh = akS
	ei = an
	ej = akT
	ek = aA
	goto A
y7:
	bnw = m.G1
	akU = *(*int32)(unsafe.Add(a, uint32(bnw)+uint32(_consts[327])))
	bnx = *(*int32)(unsafe.Add(a, uint32(hk)+4))
	akV = *(*int32)(unsafe.Add(a, uint32(bnx)+72))
	if akV == 0 {
		goto y8
	}
	bny = m.T0[akV].(func(*base.Module, int32, int32) int32)(m, hk, akU)
	a = m.M
	FQ = bny
y9:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = FQ
	if FQ != 0 {
		goto za
	}
	ed = aP
	ee = 0
	ef = cz
	eg = z7
	eh = z8
	ei = an
	ej = hk
	ek = aA
	goto A
y5:
	bnq = m.G1
	akO = *(*int32)(unsafe.Add(a, uint32(bnq)+uint32(_consts[328])))
	bnr = *(*int32)(unsafe.Add(a, uint32(hj)+4))
	akP = *(*int32)(unsafe.Add(a, uint32(bnr)+72))
	if akP == 0 {
		goto zb
	}
	bns = m.T0[akP].(func(*base.Module, int32, int32) int32)(m, hj, akO)
	a = m.M
	jN = bns
zc:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jN
	if jN != 0 {
		goto zd
	}
	ed = aP
	ee = hj
	ef = cz
	eg = z7
	eh = 1739
	ei = an
	ej = 0
	ek = aA
	goto A
zb:
	bnt = m.Env.PyObject_GetAttr(m, hj, akO)
	a = m.M
	jN = bnt
	goto zc
zd:
	akQ = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < akQ {
		goto mZ
	}
	akR = akQ + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = akR
	if akR != 0 {
		goto mZ
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
mZ:
	z8 = 1740
	bnu = m.G1
	bnv = *(*int32)(unsafe.Add(a, uint32(bnu)+uint32(_consts[58])))
	hk = Fn9611(m, bnv)
	a = m.M
	if hk != 0 {
		goto y7
	}
	akS = z8
	goto y6
y8:
	bnz = m.Env.PyObject_GetAttr(m, hk, akU)
	a = m.M
	FQ = bnz
	goto y9
za:
	akW = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < akW {
		goto m0
	}
	akX = akW + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = akX
	if akX != 0 {
		goto m0
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
m0:
	bnA = m.G1
	bnB = *(*int32)(unsafe.Add(a, uint32(bnA)+uint32(_consts[319])))
	pj = Fn9611(m, bnB)
	a = m.M
	if pj == 0 {
		akY = 0
		ed = aP
		ee = akY
		ef = cz
		eg = z7
		eh = 1741
		ei = an
		ej = akY
		ek = aA
		goto A
	}
	bnC = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bnC
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pj
	FR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = FR
	akZ = m.G1
	bnD = *(*int32)(unsafe.Add(a, uint32(akZ)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bnD
	jO = *(*int32)(unsafe.Add(a, uint32(akZ)+uint32(_consts[330])))
	if jO == 0 {
		ed = aP
		ee = FR
		ef = cz
		eg = 0
		eh = z8
		ei = an
		ej = pj
		ek = aA
		goto A
	}
	ak0 = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < ak0 {
		goto ze
	}
	*(*int32)(unsafe.Add(a, uint32(jO))) = ak0 + 1
ze:
	bnE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	pk = m.Env.PyObject_Vectorcall(m, bnE, b+64|4, int32(-2147483647), jO)
	a = m.M
	ak1 = *(*int32)(unsafe.Add(a, uint32(pj)))
	if 1073741823 < ak1 {
		goto m1
	}
	ak2 = ak1 + -1
	*(*int32)(unsafe.Add(a, uint32(pj))) = ak2
	if ak2 != 0 {
		goto m1
	}
	m.Env.X_Py_Dealloc(m, pj)
	a = m.M
m1:
	ak3 = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < ak3 {
		goto m2
	}
	ak4 = ak3 + -1
	*(*int32)(unsafe.Add(a, uint32(jO))) = ak4
	if ak4 != 0 {
		goto m2
	}
	m.Env.X_Py_Dealloc(m, jO)
	a = m.M
m2:
	FS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ak5 = *(*int32)(unsafe.Add(a, uint32(FS)))
	if 1073741823 < ak5 {
		goto m3
	}
	ak6 = ak5 + -1
	*(*int32)(unsafe.Add(a, uint32(FS))) = ak6
	if ak6 != 0 {
		goto m3
	}
	m.Env.X_Py_Dealloc(m, FS)
	a = m.M
m3:
	ak7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak7
	if pk == 0 {
		ed = aP
		ee = FR
		ef = cz
		eg = 0
		eh = z8
		ei = an
		ej = ak7
		ek = aA
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pk
	ak8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak8
	bnF = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(bnF)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u1
	if u1 != 0 {
		goto zf
	}
	ali = pk
zg:
	ed = aP
	ee = ali
	ef = cz
	eg = 0
	eh = 1739
	ei = an
	ej = ak8
	ek = aA
	goto A
zh:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u2
	jP = Fn9612(m, cz, b+68, -2147483647)
	a = m.M
	alj = *(*int32)(unsafe.Add(a, uint32(u2)))
	if 1073741823 < alj {
		goto m4
	}
	alk = alj + -1
	*(*int32)(unsafe.Add(a, uint32(u2))) = alk
	if alk != 0 {
		goto m4
	}
	m.Env.X_Py_Dealloc(m, u2)
	a = m.M
m4:
	all = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < all {
		goto m5
	}
	alm = all + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = alm
	if alm != 0 {
		goto m5
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
m5:
	if jP == 0 {
		goto fR
	}
	bnH = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bnI = m.G16
	bnJ = m.G1
	aln = *(*int32)(unsafe.Add(a, uint32(bnJ)+uint32(_consts[332])))
	if bnH != bnI {
		goto zi
	}
	bnK = m.Env.PyDict_SetItem(m, an, aln, jP)
	a = m.M
	alo = bnK
zj:
	if 0 <= alo {
		goto zk
	}
	z9 = 0
	c = aP
	d = b
	e = aA
	f = jP
	g = 1738
	h = z9
	i = an
	j = z9
	k = z9
	l = z9
	goto a
zf:
	ak9 = *(*int32)(unsafe.Add(a, uint32(u1)))
	if 1073741823 < ak9 {
		ala = u1
		goto zl
	}
	*(*int32)(unsafe.Add(a, uint32(u1))) = ak9 + 1
	bnG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ala = bnG
zl:
	u2 = m.Env.PyObject_Vectorcall(m, jN, b+68, int32(-2147483648), ala)
	a = m.M
	alb = *(*int32)(unsafe.Add(a, uint32(pk)))
	if 1073741823 < alb {
		goto m6
	}
	alc = alb + -1
	*(*int32)(unsafe.Add(a, uint32(pk))) = alc
	if alc != 0 {
		goto m6
	}
	m.Env.X_Py_Dealloc(m, pk)
	a = m.M
m6:
	FT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ald = *(*int32)(unsafe.Add(a, uint32(FT)))
	if 1073741823 < ald {
		goto m7
	}
	ale = ald + -1
	*(*int32)(unsafe.Add(a, uint32(FT))) = ale
	if ale != 0 {
		goto m7
	}
	m.Env.X_Py_Dealloc(m, FT)
	a = m.M
m7:
	alf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = alf
	alg = *(*int32)(unsafe.Add(a, uint32(jN)))
	if 1073741823 < alg {
		goto m8
	}
	alh = alg + -1
	*(*int32)(unsafe.Add(a, uint32(jN))) = alh
	if alh != 0 {
		goto m8
	}
	m.Env.X_Py_Dealloc(m, jN)
	a = m.M
m8:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if u2 != 0 {
		goto zh
	}
	ali = alf
	goto zg
zi:
	bnL = m.Env.PyObject_SetItem(m, an, aln, jP)
	a = m.M
	alo = bnL
	goto zj
zk:
	alp = *(*int32)(unsafe.Add(a, uint32(jP)))
	if 1073741823 < alp {
		goto m9
	}
	alq = alp + -1
	*(*int32)(unsafe.Add(a, uint32(jP))) = alq
	if alq != 0 {
		goto m9
	}
	m.Env.X_Py_Dealloc(m, jP)
	a = m.M
m9:
	bnM = m.G1
	bnN = *(*int32)(unsafe.Add(a, uint32(bnM)+uint32(_consts[321])))
	jQ = Fn9617(m, aP, bnN, aA, an)
	a = m.M
	if jQ == 0 {
		Aa = 0
		aPV = Aa
		aPW = Aa
		aPX = an
		aPY = Aa
		aPZ = Aa
		goto fO
	}
	bnO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jQ)
	a = m.M
	alr = m.G1
	bnP = *(*int32)(unsafe.Add(a, uint32(alr)+uint32(_consts[1])))
	bnQ = *(*int32)(unsafe.Add(a, uint32(alr)+uint32(_consts[321])))
	bnR = m.Env.PyDict_SetItem(m, bnP, bnQ, jQ)
	a = m.M
	if !(0 <= bnR) {
		Ab = 0
		c = aP
		d = b
		e = aA
		f = jQ
		g = 1584
		h = Ab
		i = an
		j = Ab
		k = Ab
		l = Ab
		goto a
	}
	als = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if 1073741823 < als {
		goto na
	}
	alt = als + -1
	*(*int32)(unsafe.Add(a, uint32(jQ))) = alt
	if alt != 0 {
		goto na
	}
	m.Env.X_Py_Dealloc(m, jQ)
	a = m.M
na:
	alu = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < alu {
		goto nb
	}
	alv = alu + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = alv
	if alv != 0 {
		goto nb
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
nb:
	alw = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < alw {
		goto nc
	}
	alx = alw + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = alx
	if alx != 0 {
		goto nc
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
nc:
	aly = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aly {
		goto nd
	}
	alz = aly + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = alz
	if alz != 0 {
		goto nd
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
nd:
	alA = 1749
	e7 = m.Env.PyDict_New(m)
	a = m.M
	if e7 == 0 {
		yY = jL
		yZ = alA
		goto ah
	}
	alB = m.G1
	bnS = *(*int32)(unsafe.Add(a, uint32(alB)+uint32(_consts[314])))
	bnT = *(*int32)(unsafe.Add(a, uint32(alB)+uint32(_consts[290])))
	bnU = m.Env.PyDict_SetItem(m, e7, bnS, bnT)
	a = m.M
	if bnU < 0 {
		goto b6
	}
	alC = m.G1
	bnV = *(*int32)(unsafe.Add(a, uint32(alC)+uint32(_consts[96])))
	bnW = *(*int32)(unsafe.Add(a, uint32(alC)+uint32(_consts[123])))
	bnX = m.Env.PyDict_SetItem(m, e7, bnV, bnW)
	a = m.M
	if bnX < 0 {
		goto b6
	}
	u3 = m.G1
	FU = 0
	bnY = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[333])))
	bnZ = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[91])))
	bn0 = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[1])))
	bn1 = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[334])))
	hl = Fn9616(m, u3+908240, FU, bnY, FU, bnZ, bn0, bn1)
	a = m.M
	if hl == FU {
		goto b6
	}
	bn2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hl)+76)) = e7
	u4 = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < u4 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(e7))) = u4 + 1
	if u4 == 1073741823 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(e7))) = u4
	if u4 != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
de:
	alD = 0
	alE = m.G1
	bn3 = *(*int32)(unsafe.Add(a, uint32(alE)+uint32(_consts[1])))
	bn4 = *(*int32)(unsafe.Add(a, uint32(alE)+uint32(_consts[333])))
	bn5 = m.Env.PyDict_SetItem(m, bn3, bn4, hl)
	a = m.M
	if !(alD <= bn5) {
		pl = 0
		c = hl
		d = b
		e = alD
		f = pl
		g = 1749
		h = pl
		i = pl
		j = pl
		k = pl
		l = pl
		goto a
	}
	alF = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < alF {
		goto ne
	}
	alG = alF + -1
	*(*int32)(unsafe.Add(a, uint32(hl))) = alG
	if alG != 0 {
		goto ne
	}
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
ne:
	cN = m.Env.PyDict_New(m)
	a = m.M
	if cN == 0 {
		bF = jL
		bG = 1753
		bH = 0
		goto l
	}
	alH = m.G1
	bn6 = *(*int32)(unsafe.Add(a, uint32(alH)+uint32(_consts[314])))
	bn7 = *(*int32)(unsafe.Add(a, uint32(alH)+uint32(_consts[335])))
	bn8 = m.Env.PyDict_SetItem(m, cN, bn6, bn7)
	a = m.M
	if bn8 < 0 {
		goto b7
	}
	alI = m.G1
	bn9 = *(*int32)(unsafe.Add(a, uint32(alI)+uint32(_consts[316])))
	boa = *(*int32)(unsafe.Add(a, uint32(alI)+uint32(_consts[317])))
	bob = m.Env.PyDict_SetItem(m, cN, bn9, boa)
	a = m.M
	if bob < 0 {
		goto b7
	}
	alJ = m.G1
	boc = *(*int32)(unsafe.Add(a, uint32(alJ)+uint32(_consts[96])))
	bod = *(*int32)(unsafe.Add(a, uint32(alJ)+uint32(_consts[336])))
	boe = m.Env.PyDict_SetItem(m, cN, boc, bod)
	a = m.M
	if boe < 0 {
		goto b7
	}
	u5 = m.G1
	alK = 0
	bof = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[337])))
	bog = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[91])))
	boh = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[1])))
	boi = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[338])))
	hm = Fn9616(m, u5+908256, alK, bof, alK, bog, boh, boi)
	a = m.M
	if hm == 0 {
		jR = 0
		c = cN
		d = b
		e = jR
		f = jR
		g = 1753
		h = jR
		i = jR
		j = jR
		k = jR
		l = jR
		goto a
	}
	boj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hm)+76)) = cN
	u6 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < u6 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = u6 + 1
	if u6 == 1073741823 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = u6
	if u6 != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
df:
	alL = 0
	alM = m.G1
	bok = *(*int32)(unsafe.Add(a, uint32(alM)+uint32(_consts[1])))
	bol = *(*int32)(unsafe.Add(a, uint32(alM)+uint32(_consts[337])))
	bom = m.Env.PyDict_SetItem(m, bok, bol, hm)
	a = m.M
	if alL <= bom {
		goto yy
	}
	alN = jL
	alO = 1753
	alP = alL
	alQ = hm
	goto yx
yz:
	pn = Fn9618(m, jS, pm)
	a = m.M
	if pn == 0 {
		po = 0
		c = pm
		d = b
		e = jS
		f = po
		g = 1764
		h = po
		i = po
		j = po
		k = po
		l = po
		goto a
	}
	alW = *(*int32)(unsafe.Add(a, uint32(jS)))
	if 1073741823 < alW {
		goto nf
	}
	alX = alW + -1
	*(*int32)(unsafe.Add(a, uint32(jS))) = alX
	if alX != 0 {
		goto nf
	}
	m.Env.X_Py_Dealloc(m, jS)
	a = m.M
nf:
	alY = *(*int32)(unsafe.Add(a, uint32(pm)))
	if 1073741823 < alY {
		goto ng
	}
	alZ = alY + -1
	*(*int32)(unsafe.Add(a, uint32(pm))) = alZ
	if alZ != 0 {
		goto ng
	}
	m.Env.X_Py_Dealloc(m, pm)
	a = m.M
ng:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pn
	Ac = 1
	bM = m.Env.PyTuple_FromArray(m, b+64, Ac)
	a = m.M
	if bM == 0 {
		FV = 0
		dc = FV
		dd = Ac
		de = FV
		df = 1764
		dg = pn
		dh = FV
		goto y
	}
	al0 = *(*int32)(unsafe.Add(a, uint32(pn)))
	if 1073741823 < al0 {
		goto nh
	}
	al1 = al0 + -1
	*(*int32)(unsafe.Add(a, uint32(pn))) = al1
	if al1 != 0 {
		goto nh
	}
	m.Env.X_Py_Dealloc(m, pn)
	a = m.M
nh:
	al2 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < al2 {
		goto zm
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = al2 + 1
zm:
	FW = 1764
	aK = Fn9613(m, bM)
	a = m.M
	if aK != 0 {
		goto zn
	}
	u7 = 0
	al5 = u7
	al6 = u7
	al7 = u7
	al8 = bM
	al9 = u7
	ama = u7
zo:
	c = bM
	d = b
	e = al5
	f = al6
	g = FW
	h = al7
	i = al8
	j = 0
	k = al9
	l = ama
	goto a
zp:
	amb = m.G1
	amc = *(*int32)(unsafe.Add(a, uint32(amb)+uint32(_consts[339])))
	bor = *(*int32)(unsafe.Add(a, uint32(amb)+uint32(_consts[91])))
	as = Fn9615(m, a4, aK, amc, amc, bor, 0)
	a = m.M
	if as != 0 {
		goto zq
	}
	u9 = 0
	c = bM
	d = b
	e = aK
	f = u9
	g = FW
	h = u9
	i = a4
	j = u9
	k = u9
	l = u9
	goto a
zn:
	al3 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < al3 {
		goto ni
	}
	al4 = al3 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = al4
	if al4 != 0 {
		goto ni
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ni:
	a4 = Fn9614(m, aK)
	a = m.M
	if a4 != 0 {
		goto zp
	}
	u8 = 0
	al5 = aK
	al6 = u8
	al7 = u8
	al8 = u8
	al9 = u8
	ama = u8
	goto zo
zq:
	if aK == bM {
		goto zr
	}
	bos = m.G1
	bot = m.Env.PyDict_SetItemString(m, as, bos+96495, bM)
	a = m.M
	if !(0 <= bot) {
		Ad = 0
		c = bM
		d = b
		e = aK
		f = as
		g = FW
		h = Ad
		i = a4
		j = Ad
		k = Ad
		l = Ad
		goto a
	}
zr:
	amd = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < amd {
		goto nj
	}
	ame = amd + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = ame
	if ame != 0 {
		goto nj
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
nj:
	e8 = m.Env.PyDict_New(m)
	a = m.M
	if e8 == 0 {
		goto fS
	}
	amf = m.G1
	bou = *(*int32)(unsafe.Add(a, uint32(amf)+uint32(_consts[340])))
	bov = *(*int32)(unsafe.Add(a, uint32(amf)+uint32(_consts[341])))
	bow = m.Env.PyDict_SetItem(m, e8, bou, bov)
	a = m.M
	if bow < 0 {
		goto b9
	}
	amg = m.G1
	box = *(*int32)(unsafe.Add(a, uint32(amg)+uint32(_consts[342])))
	boy = *(*int32)(unsafe.Add(a, uint32(amg)+uint32(_consts[343])))
	boz = m.Env.PyDict_SetItem(m, e8, box, boy)
	a = m.M
	if boz < 0 {
		goto b9
	}
	boA = *(*int32)(unsafe.Add(a, uint32(as)+4))
	boB = m.G16
	boC = m.G1
	amh = *(*int32)(unsafe.Add(a, uint32(boC)+uint32(_consts[95])))
	if boA != boB {
		goto zs
	}
	boD = m.Env.PyDict_SetItem(m, as, amh, e8)
	a = m.M
	ami = boD
zt:
	if ami < 0 {
		goto b9
	}
	amj = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < amj {
		goto nk
	}
	amk = amj + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = amk
	if amk != 0 {
		goto nk
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
nk:
	dE = m.Env.PyDict_New(m)
	a = m.M
	if dE != 0 {
		goto zu
	}
	KS = 0
	KT = 1768
	goto b8
zs:
	boE = m.Env.PyObject_SetItem(m, as, amh, e8)
	a = m.M
	ami = boE
	goto zt
zu:
	aml = m.G1
	boF = *(*int32)(unsafe.Add(a, uint32(aml)+uint32(_consts[192])))
	boG = *(*int32)(unsafe.Add(a, uint32(aml)+uint32(_consts[193])))
	boH = m.Env.PyDict_SetItem(m, dE, boF, boG)
	a = m.M
	if boH < 0 {
		goto aX
	}
	amm = m.G1
	boI = *(*int32)(unsafe.Add(a, uint32(amm)+uint32(_consts[194])))
	boJ = *(*int32)(unsafe.Add(a, uint32(amm)+uint32(_consts[74])))
	boK = m.Env.PyDict_SetItem(m, dE, boI, boJ)
	a = m.M
	if boK < 0 {
		goto aX
	}
	amn = m.G1
	boL = *(*int32)(unsafe.Add(a, uint32(amn)+uint32(_consts[96])))
	boM = *(*int32)(unsafe.Add(a, uint32(amn)+uint32(_consts[195])))
	boN = m.Env.PyDict_SetItem(m, dE, boL, boM)
	a = m.M
	if boN < 0 {
		goto aX
	}
	va = m.G1
	boO = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[344])))
	amo = 0
	boP = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[91])))
	boQ = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[1])))
	boR = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[345])))
	hn = Fn9616(m, va+908272, 2, boO, amo, boP, boQ, boR)
	a = m.M
	if hn == amo {
		goto aX
	}
	boS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hn)+76)) = dE
	vb = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < vb {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = vb + 1
	if vb == 1073741823 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = vb
	if vb != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
dg:
	jT = Fn9619(m, hn)
	a = m.M
	if jT == 0 {
		vc = 0
		D = vc
		E = vc
		A = hn
		F = vc
		G = as
		H = 1768
		I = vc
		J = a4
		K = vc
		L = aK
		goto c
	}
	amp = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < amp {
		goto nl
	}
	amq = amp + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = amq
	if amq != 0 {
		goto nl
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
nl:
	boT = *(*int32)(unsafe.Add(a, uint32(as)+4))
	boU = m.G16
	boV = m.G1
	amr = *(*int32)(unsafe.Add(a, uint32(boV)+uint32(_consts[198])))
	if boT != boU {
		goto zv
	}
	boW = m.Env.PyDict_SetItem(m, as, amr, jT)
	a = m.M
	ams = boW
zw:
	amt = 0
	if amt <= ams {
		goto zx
	}
	FX = 0
	c = jT
	d = b
	e = aK
	f = as
	g = 1768
	h = FX
	i = a4
	j = FX
	k = FX
	l = amt
	goto a
zv:
	boX = m.Env.PyObject_SetItem(m, as, amr, jT)
	a = m.M
	ams = boX
	goto zw
zx:
	amu = *(*int32)(unsafe.Add(a, uint32(jT)))
	if 1073741823 < amu {
		goto nm
	}
	amv = amu + -1
	*(*int32)(unsafe.Add(a, uint32(jT))) = amv
	if amv != 0 {
		goto nm
	}
	m.Env.X_Py_Dealloc(m, jT)
	a = m.M
nm:
	boY = m.G1
	boZ = *(*int32)(unsafe.Add(a, uint32(boY)+uint32(_consts[57])))
	dF = Fn9611(m, boZ)
	a = m.M
	if dF == 0 {
		goto fT
	}
	amw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = amw
	bo0 = m.G1
	bo1 = *(*int32)(unsafe.Add(a, uint32(bo0)+uint32(_consts[58])))
	vd = Fn9611(m, bo1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = vd
	if vd == amw {
		goto fU
	}
	bo2 = m.G1
	amx = *(*int32)(unsafe.Add(a, uint32(bo2)+uint32(_consts[328])))
	bo3 = *(*int32)(unsafe.Add(a, uint32(vd)+4))
	amy = *(*int32)(unsafe.Add(a, uint32(bo3)+72))
	if amy == 0 {
		goto zy
	}
	bo4 = m.T0[amy].(func(*base.Module, int32, int32) int32)(m, vd, amx)
	a = m.M
	cA = bo4
zz:
	if cA == 0 {
		goto fU
	}
	FY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	amz = *(*int32)(unsafe.Add(a, uint32(FY)))
	if 1073741823 < amz {
		goto nn
	}
	amA = amz + -1
	*(*int32)(unsafe.Add(a, uint32(FY))) = amA
	if amA != 0 {
		goto nn
	}
	m.Env.X_Py_Dealloc(m, FY)
	a = m.M
nn:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	Ae = 1810
	bo6 = m.G1
	bo7 = *(*int32)(unsafe.Add(a, uint32(bo6)+uint32(_consts[58])))
	ho = Fn9611(m, bo7)
	a = m.M
	if ho != 0 {
		goto zA
	}
	F2 = 0
	F3 = Ae
	F4 = cA
no:
	amZ = 0
	Q = b
	R = F2
	S = aK
	N = as
	T = F3
	U = amZ
	V = a4
	W = amZ
	X = F4
	Y = dF
	goto d
zy:
	bo5 = m.Env.PyObject_GetAttr(m, vd, amx)
	a = m.M
	cA = bo5
	goto zz
zB:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ve
	jW = Fn9612(m, dF, b+68, -2147483647)
	a = m.M
	am0 = *(*int32)(unsafe.Add(a, uint32(ve)))
	if 1073741823 < am0 {
		goto np
	}
	am1 = am0 + -1
	*(*int32)(unsafe.Add(a, uint32(ve))) = am1
	if am1 != 0 {
		goto np
	}
	m.Env.X_Py_Dealloc(m, ve)
	a = m.M
np:
	am2 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < am2 {
		goto nq
	}
	am3 = am2 + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = am3
	if am3 != 0 {
		goto nq
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
nq:
	if jW == 0 {
		goto fT
	}
	bpi = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bpj = m.G16
	bpk = m.G1
	am4 = *(*int32)(unsafe.Add(a, uint32(bpk)+uint32(_consts[332])))
	if bpi != bpj {
		goto zC
	}
	bpl = m.Env.PyDict_SetItem(m, as, am4, jW)
	a = m.M
	am5 = bpl
zD:
	am6 = 0
	if am6 <= am5 {
		goto zE
	}
	F5 = 0
	c = jW
	d = b
	e = aK
	f = as
	g = 1808
	h = F5
	i = a4
	j = F5
	k = F5
	l = am6
	goto a
zA:
	bo8 = m.G1
	amB = *(*int32)(unsafe.Add(a, uint32(bo8)+uint32(_consts[327])))
	bo9 = *(*int32)(unsafe.Add(a, uint32(ho)+4))
	amC = *(*int32)(unsafe.Add(a, uint32(bo9)+72))
	if amC == 0 {
		goto zF
	}
	bpa = m.T0[amC].(func(*base.Module, int32, int32) int32)(m, ho, amB)
	a = m.M
	hp = bpa
zG:
	if hp != 0 {
		goto zH
	}
	F2 = ho
	F3 = Ae
	F4 = cA
	goto no
zF:
	bpb = m.Env.PyObject_GetAttr(m, ho, amB)
	a = m.M
	hp = bpb
	goto zG
zH:
	amD = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < amD {
		goto nr
	}
	amE = amD + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = amE
	if amE != 0 {
		goto nr
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
nr:
	bpc = m.G1
	bpd = *(*int32)(unsafe.Add(a, uint32(bpc)+uint32(_consts[337])))
	pp = Fn9611(m, bpd)
	a = m.M
	if pp == 0 {
		amF = 0
		Q = b
		R = amF
		S = aK
		N = as
		T = 1811
		U = amF
		V = a4
		W = hp
		X = cA
		Y = dF
		goto d
	}
	bpe = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bpe
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pp
	FZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = FZ
	amG = m.G1
	bpf = *(*int32)(unsafe.Add(a, uint32(amG)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bpf
	jU = *(*int32)(unsafe.Add(a, uint32(amG)+uint32(_consts[330])))
	if jU == 0 {
		Q = b
		R = pp
		S = aK
		N = as
		T = Ae
		U = FZ
		V = a4
		W = hp
		X = cA
		Y = dF
		goto d
	}
	amH = *(*int32)(unsafe.Add(a, uint32(jU)))
	if 1073741823 < amH {
		goto zI
	}
	*(*int32)(unsafe.Add(a, uint32(jU))) = amH + 1
zI:
	bpg = m.Env.PyObject_Vectorcall(m, hp, b+64|4, int32(-2147483647), jU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bpg
	amI = *(*int32)(unsafe.Add(a, uint32(pp)))
	if 1073741823 < amI {
		goto ns
	}
	amJ = amI + -1
	*(*int32)(unsafe.Add(a, uint32(pp))) = amJ
	if amJ != 0 {
		goto ns
	}
	m.Env.X_Py_Dealloc(m, pp)
	a = m.M
ns:
	amK = *(*int32)(unsafe.Add(a, uint32(jU)))
	if 1073741823 < amK {
		goto nt
	}
	amL = amK + -1
	*(*int32)(unsafe.Add(a, uint32(jU))) = amL
	if amL != 0 {
		goto nt
	}
	m.Env.X_Py_Dealloc(m, jU)
	a = m.M
nt:
	amM = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < amM {
		goto nu
	}
	amN = amM + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = amN
	if amN != 0 {
		goto nu
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
nu:
	amO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if amO == 0 {
		amP = 0
		Q = b
		R = amP
		S = aK
		N = as
		T = Ae
		U = FZ
		V = a4
		W = amP
		X = cA
		Y = dF
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = amO
	F0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F0
	bph = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(bph)+uint32(_consts[331])))
	if jV == F0 {
		amY = cA
		goto zJ
	}
	amQ = *(*int32)(unsafe.Add(a, uint32(jV)))
	if 1073741823 < amQ {
		goto zK
	}
	*(*int32)(unsafe.Add(a, uint32(jV))) = amQ + 1
zK:
	ve = m.Env.PyObject_Vectorcall(m, cA, b+68, int32(-2147483648), jV)
	a = m.M
	amR = 0
	Fn9598(m, amR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = amR
	F1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	amS = *(*int32)(unsafe.Add(a, uint32(F1)))
	if 1073741823 < amS {
		goto nv
	}
	amT = amS + -1
	*(*int32)(unsafe.Add(a, uint32(F1))) = amT
	if amT != 0 {
		goto nv
	}
	m.Env.X_Py_Dealloc(m, F1)
	a = m.M
nv:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	amU = *(*int32)(unsafe.Add(a, uint32(jV)))
	if 1073741823 < amU {
		goto nw
	}
	amV = amU + -1
	*(*int32)(unsafe.Add(a, uint32(jV))) = amV
	if amV != 0 {
		goto nw
	}
	m.Env.X_Py_Dealloc(m, jV)
	a = m.M
nw:
	amW = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < amW {
		goto nx
	}
	amX = amW + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = amX
	if amX != 0 {
		goto nx
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
nx:
	if ve != 0 {
		goto zB
	}
	amY = 0
zJ:
	F2 = F0
	F3 = 1809
	F4 = amY
	goto no
zC:
	bpm = m.Env.PyObject_SetItem(m, as, am4, jW)
	a = m.M
	am5 = bpm
	goto zD
zE:
	am7 = *(*int32)(unsafe.Add(a, uint32(jW)))
	if 1073741823 < am7 {
		goto ny
	}
	am8 = am7 + -1
	*(*int32)(unsafe.Add(a, uint32(jW))) = am8
	if am8 != 0 {
		goto ny
	}
	m.Env.X_Py_Dealloc(m, jW)
	a = m.M
ny:
	bpn = m.G1
	bpo = *(*int32)(unsafe.Add(a, uint32(bpn)+uint32(_consts[339])))
	jX = Fn9617(m, a4, bpo, aK, as)
	a = m.M
	if jX == 0 {
		goto fS
	}
	bpp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jX)
	a = m.M
	am9 = 0
	ana = m.G1
	bpq = *(*int32)(unsafe.Add(a, uint32(ana)+uint32(_consts[1])))
	bpr = *(*int32)(unsafe.Add(a, uint32(ana)+uint32(_consts[339])))
	bps = m.Env.PyDict_SetItem(m, bpq, bpr, jX)
	a = m.M
	if !(am9 <= bps) {
		F6 = 0
		c = jX
		d = b
		e = aK
		f = as
		g = 1764
		h = F6
		i = a4
		j = F6
		k = F6
		l = am9
		goto a
	}
	anb = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < anb {
		goto nz
	}
	anc = anb + -1
	*(*int32)(unsafe.Add(a, uint32(jX))) = anc
	if anc != 0 {
		goto nz
	}
	m.Env.X_Py_Dealloc(m, jX)
	a = m.M
nz:
	and = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < and {
		goto nA
	}
	ane = and + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ane
	if ane != 0 {
		goto nA
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
nA:
	anf = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < anf {
		goto nB
	}
	ang = anf + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ang
	if ang != 0 {
		goto nB
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
nB:
	anh = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < anh {
		goto nC
	}
	ani = anh + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ani
	if ani != 0 {
		goto nC
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
nC:
	Af = 1819
	bpt = m.G1
	bpu = *(*int32)(unsafe.Add(a, uint32(bpt)+uint32(_consts[339])))
	pq = Fn9611(m, bpu)
	a = m.M
	if pq == 0 {
		ce = Ac
		cf = Af
		goto q
	}
	bpv = m.G27
	pr = Fn9618(m, pq, bpv)
	a = m.M
	if pr == 0 {
		ps = 0
		p = ps
		n = b
		w = Ac
		q = ps
		x = Af
		r = ps
		s = pq
		t = ps
		u = ps
		v = ps
		goto b
	}
	anj = *(*int32)(unsafe.Add(a, uint32(pq)))
	if 1073741823 < anj {
		goto nD
	}
	ank = anj + -1
	*(*int32)(unsafe.Add(a, uint32(pq))) = ank
	if ank != 0 {
		goto nD
	}
	m.Env.X_Py_Dealloc(m, pq)
	a = m.M
nD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pr
	Ag = 1
	bN = m.Env.PyTuple_FromArray(m, b+64, Ag)
	a = m.M
	if bN == 0 {
		anl = 0
		gf = anl
		gg = Ag
		gh = anl
		gi = Af
		gj = pr
		goto L
	}
	anm = *(*int32)(unsafe.Add(a, uint32(pr)))
	if 1073741823 < anm {
		goto nE
	}
	ann = anm + -1
	*(*int32)(unsafe.Add(a, uint32(pr))) = ann
	if ann != 0 {
		goto nE
	}
	m.Env.X_Py_Dealloc(m, pr)
	a = m.M
nE:
	ano = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ano {
		goto zL
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = ano + 1
zL:
	bO = Fn9613(m, bN)
	a = m.M
	if bO == 0 {
		vf = 0
		p = vf
		n = b
		w = Ag
		q = vf
		x = Af
		r = bN
		s = bN
		t = vf
		u = vf
		v = vf
		goto b
	}
	anp = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < anp {
		goto nF
	}
	anq = anp + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = anq
	if anq != 0 {
		goto nF
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
nF:
	b7 = Fn9614(m, bO)
	a = m.M
	if b7 != 0 {
		goto zM
	}
	F7 = 0
	ant = F7
	anu = 1819
	anv = F7
	anw = F7
zN:
	F9 = 0
	Q = b
	R = ant
	S = bN
	N = bO
	T = anu
	U = F9
	V = anv
	W = anw
	X = F9
	Y = F9
	goto d
zO:
	if bO == bN {
		goto nG
	}
	anx = 0
	bpy = m.G1
	bpz = m.Env.PyDict_SetItemString(m, ak, bpy+96495, bN)
	a = m.M
	if anx <= bpz {
		goto nG
	}
	KP = bN
	KQ = 1819
	KR = anx
	goto ca
zM:
	F8 = m.G1
	anr = *(*int32)(unsafe.Add(a, uint32(F8)+uint32(_consts[346])))
	bpw = *(*int32)(unsafe.Add(a, uint32(F8)+uint32(_consts[91])))
	bpx = *(*int32)(unsafe.Add(a, uint32(F8)+uint32(_consts[347])))
	ak = Fn9615(m, b7, bO, anr, anr, bpw, bpx)
	a = m.M
	if ak != 0 {
		goto zO
	}
	ans = 0
	ant = ans
	anu = 1819
	anv = b7
	anw = ans
	goto zN
nG:
	anz = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < anz {
		goto nH
	}
	anA = anz + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = anA
	if anA != 0 {
		goto nH
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
nH:
	Ah = 1819
	e9 = m.Env.PyDict_New(m)
	a = m.M
	if e9 == 0 {
		Ce = Ah
		goto aZ
	}
	anB = m.G1
	bpA = *(*int32)(unsafe.Add(a, uint32(anB)+uint32(_consts[340])))
	bpB = *(*int32)(unsafe.Add(a, uint32(anB)+uint32(_consts[341])))
	bpC = m.Env.PyDict_SetItem(m, e9, bpA, bpB)
	a = m.M
	if bpC < 0 {
		goto cb
	}
	anC = m.G1
	bpD = *(*int32)(unsafe.Add(a, uint32(anC)+uint32(_consts[342])))
	bpE = *(*int32)(unsafe.Add(a, uint32(anC)+uint32(_consts[343])))
	bpF = m.Env.PyDict_SetItem(m, e9, bpD, bpE)
	a = m.M
	if bpF < 0 {
		goto cb
	}
	bpG = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bpH = m.G16
	bpI = m.G1
	anD = *(*int32)(unsafe.Add(a, uint32(bpI)+uint32(_consts[95])))
	if bpG != bpH {
		goto zP
	}
	bpJ = m.Env.PyDict_SetItem(m, ak, anD, e9)
	a = m.M
	anE = bpJ
zQ:
	if anE < 0 {
		goto cb
	}
	anF = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < anF {
		goto nI
	}
	anG = anF + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = anG
	if anG != 0 {
		goto nI
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
nI:
	bpL = m.G1
	bpM = *(*int32)(unsafe.Add(a, uint32(bpL)+uint32(_consts[58])))
	hq = Fn9611(m, bpM)
	a = m.M
	if hq == 0 {
		goto fY
	}
	bpN = m.G1
	anH = *(*int32)(unsafe.Add(a, uint32(bpN)+uint32(_consts[348])))
	bpO = *(*int32)(unsafe.Add(a, uint32(hq)+4))
	anI = *(*int32)(unsafe.Add(a, uint32(bpO)+72))
	if anI == 0 {
		goto zR
	}
	bpP = m.T0[anI].(func(*base.Module, int32, int32) int32)(m, hq, anH)
	a = m.M
	pt = bpP
zS:
	if pt != 0 {
		goto zT
	}
	aPJ = 0
	aPK = hq
	goto fW
zP:
	bpK = m.Env.PyObject_SetItem(m, ak, anD, e9)
	a = m.M
	anE = bpK
	goto zQ
zR:
	bpQ = m.Env.PyObject_GetAttr(m, hq, anH)
	a = m.M
	pt = bpQ
	goto zS
zT:
	anJ = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < anJ {
		goto nJ
	}
	anK = anJ + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = anK
	if anK != 0 {
		goto nJ
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
nJ:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	jY = Fn9612(m, pt, b+68, -2147483648)
	a = m.M
	anL = *(*int32)(unsafe.Add(a, uint32(pt)))
	if 1073741823 < anL {
		goto nK
	}
	anM = anL + -1
	*(*int32)(unsafe.Add(a, uint32(pt))) = anM
	if anM != 0 {
		goto nK
	}
	m.Env.X_Py_Dealloc(m, pt)
	a = m.M
nK:
	if jY == 0 {
		goto fY
	}
	bpR = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bpS = m.G16
	bpT = m.G1
	anN = *(*int32)(unsafe.Add(a, uint32(bpT)+uint32(_consts[340])))
	if bpR != bpS {
		goto zU
	}
	bpU = m.Env.PyDict_SetItem(m, ak, anN, jY)
	a = m.M
	anO = bpU
zV:
	if 0 <= anO {
		goto zW
	}
	aPI = jY
	goto fX
zU:
	bpV = m.Env.PyObject_SetItem(m, ak, anN, jY)
	a = m.M
	anO = bpV
	goto zV
zW:
	anP = *(*int32)(unsafe.Add(a, uint32(jY)))
	if 1073741823 < anP {
		goto nL
	}
	anQ = anP + -1
	*(*int32)(unsafe.Add(a, uint32(jY))) = anQ
	if anQ != 0 {
		goto nL
	}
	m.Env.X_Py_Dealloc(m, jY)
	a = m.M
nL:
	bpW = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bpX = m.G16
	anR = m.G1
	anS = *(*int32)(unsafe.Add(a, uint32(anR)+uint32(_consts[349])))
	anT = *(*int32)(unsafe.Add(a, uint32(anR)+uint32(_consts[342])))
	if bpW != bpX {
		goto zX
	}
	bpY = m.Env.PyDict_SetItem(m, ak, anT, anS)
	a = m.M
	anU = bpY
zY:
	Ga = 0
	if Ga <= anU {
		goto zZ
	}
	Cf = Ga
	Cg = 1880
	goto aY
zX:
	bpZ = m.Env.PyObject_SetItem(m, ak, anT, anS)
	a = m.M
	anU = bpZ
	goto zY
zZ:
	hr = m.Env.PyDict_New(m)
	a = m.M
	if hr == 0 {
		aPH = Ga
		goto fZ
	}
	anV = m.G1
	bp0 = *(*int32)(unsafe.Add(a, uint32(anV)+uint32(_consts[96])))
	bp1 = *(*int32)(unsafe.Add(a, uint32(anV)+uint32(_consts[97])))
	bp2 = m.Env.PyDict_SetItem(m, hr, bp0, bp1)
	a = m.M
	if bp2 < 0 {
		goto f0
	}
	vg = m.G1
	Gb = 0
	bp3 = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[350])))
	bp4 = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[91])))
	bp5 = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[1])))
	bp6 = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[351])))
	fa = Fn9616(m, vg+908288, Gb, bp3, Gb, bp4, bp5, bp6)
	a = m.M
	if fa == Gb {
		goto f0
	}
	bp7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fa)+76)) = hr
	vh = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < vh {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(hr))) = vh + 1
	if vh == 1073741823 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(hr))) = vh
	if vh != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
dh:
	bp8 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bp9 = m.G16
	bqa = m.G1
	anW = *(*int32)(unsafe.Add(a, uint32(bqa)+uint32(_consts[352])))
	if bp8 != bp9 {
		goto z0
	}
	bqb = m.Env.PyDict_SetItem(m, ak, anW, fa)
	a = m.M
	anX = bqb
z1:
	anY = 0
	if anY <= anX {
		goto z2
	}
	aPE = anY
	aPF = fa
	aPG = 1882
	goto f1
z0:
	bqc = m.Env.PyObject_SetItem(m, ak, anW, fa)
	a = m.M
	anX = bqc
	goto z1
z2:
	anZ = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < anZ {
		goto nM
	}
	an0 = anZ + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = an0
	if an0 != 0 {
		goto nM
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
nM:
	hs = m.Env.PyDict_New(m)
	a = m.M
	if hs == 0 {
		Ce = 1885
		goto aZ
	}
	an1 = 0
	an2 = m.G1
	bqd = *(*int32)(unsafe.Add(a, uint32(an2)+uint32(_consts[96])))
	bqe = *(*int32)(unsafe.Add(a, uint32(an2)+uint32(_consts[97])))
	bqf = m.Env.PyDict_SetItem(m, hs, bqd, bqe)
	a = m.M
	if bqf < an1 {
		aPA = an1
		goto f3
	}
	Ai = 0
	vi = m.G1
	bqg = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[353])))
	bqh = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[91])))
	bqi = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[1])))
	bqj = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[354])))
	fb = Fn9616(m, vi+908304, Ai, bqg, Ai, bqh, bqi, bqj)
	a = m.M
	if fb == Ai {
		aPA = Ai
		goto f3
	}
	bqk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fb)+76)) = hs
	vj = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < vj {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(hs))) = vj + 1
	if vj == 1073741823 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(hs))) = vj
	if vj != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
di:
	bql = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bqm = m.G16
	bqn = m.G1
	an3 = *(*int32)(unsafe.Add(a, uint32(bqn)+uint32(_consts[100])))
	if bql != bqm {
		goto z3
	}
	bqo = m.Env.PyDict_SetItem(m, ak, an3, fb)
	a = m.M
	an4 = bqo
z4:
	an5 = 0
	if an5 <= an4 {
		goto z5
	}
	KP = fb
	KQ = 1885
	KR = an5
	goto ca
z3:
	bqp = m.Env.PyObject_SetItem(m, ak, an3, fb)
	a = m.M
	an4 = bqp
	goto z4
z5:
	an6 = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < an6 {
		goto nN
	}
	an7 = an6 + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = an7
	if an7 != 0 {
		goto nN
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
nN:
	fc = m.Env.PyDict_New(m)
	a = m.M
	if fc == 0 {
		vk = 0
		c = ak
		d = b
		e = vk
		f = bO
		g = 1888
		h = vk
		i = b7
		j = vk
		k = vk
		l = vk
		goto a
	}
	an8 = m.G1
	bqq = *(*int32)(unsafe.Add(a, uint32(an8)+uint32(_consts[286])))
	bqr = *(*int32)(unsafe.Add(a, uint32(an8)+uint32(_consts[205])))
	bqs = m.Env.PyDict_SetItem(m, fc, bqq, bqr)
	a = m.M
	if bqs < 0 {
		goto cc
	}
	an9 = m.G1
	bqt = *(*int32)(unsafe.Add(a, uint32(an9)+uint32(_consts[96])))
	bqu = *(*int32)(unsafe.Add(a, uint32(an9)+uint32(_consts[94])))
	bqv = m.Env.PyDict_SetItem(m, fc, bqt, bqu)
	a = m.M
	if bqv < 0 {
		goto cc
	}
	vl = m.G1
	Gc = 0
	bqw = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[355])))
	bqx = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[91])))
	bqy = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[1])))
	bqz = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[356])))
	fd = Fn9616(m, vl+908320, Gc, bqw, Gc, bqx, bqy, bqz)
	a = m.M
	if fd == Gc {
		goto cc
	}
	bqA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fd)+76)) = fc
	vm = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < vm {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(fc))) = vm + 1
	if vm == 1073741823 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(fc))) = vm
	if vm != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
dj:
	bqB = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bqC = m.G16
	bqD = m.G1
	aoa = *(*int32)(unsafe.Add(a, uint32(bqD)+uint32(_consts[289])))
	if bqB != bqC {
		goto z6
	}
	bqE = m.Env.PyDict_SetItem(m, ak, aoa, fd)
	a = m.M
	aob = bqE
z7:
	aoc = 0
	if aoc <= aob {
		goto z8
	}
	aPE = aoc
	aPF = fd
	aPG = 1888
	goto f1
z6:
	bqF = m.Env.PyObject_SetItem(m, ak, aoa, fd)
	a = m.M
	aob = bqF
	goto z7
z8:
	aod = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < aod {
		goto nO
	}
	aoe = aod + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = aoe
	if aoe != 0 {
		goto nO
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
nO:
	ht = m.Env.PyDict_New(m)
	a = m.M
	if ht == 0 {
		Ce = 1898
		goto aZ
	}
	aof = 0
	aog = m.G1
	bqG = *(*int32)(unsafe.Add(a, uint32(aog)+uint32(_consts[96])))
	bqH = *(*int32)(unsafe.Add(a, uint32(aog)+uint32(_consts[123])))
	bqI = m.Env.PyDict_SetItem(m, ht, bqG, bqH)
	a = m.M
	if bqI < aof {
		aPz = aof
		goto f4
	}
	Aj = 0
	vn = m.G1
	bqJ = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[357])))
	bqK = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[91])))
	bqL = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[1])))
	bqM = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[358])))
	fe = Fn9616(m, vn+908336, Aj, bqJ, Aj, bqK, bqL, bqM)
	a = m.M
	if fe == Aj {
		aPz = Aj
		goto f4
	}
	bqN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fe)+76)) = ht
	vo = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < vo {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(ht))) = vo + 1
	if vo == 1073741823 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(ht))) = vo
	if vo != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, ht)
	a = m.M
dk:
	bqO = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bqP = m.G16
	bqQ = m.G1
	aoh = *(*int32)(unsafe.Add(a, uint32(bqQ)+uint32(_consts[313])))
	if bqO != bqP {
		goto z9
	}
	bqR = m.Env.PyDict_SetItem(m, ak, aoh, fe)
	a = m.M
	aoi = bqR
Aa:
	aoj = 0
	if aoj <= aoi {
		goto Ab
	}
	KP = fe
	KQ = 1898
	KR = aoj
	goto ca
z9:
	bqS = m.Env.PyObject_SetItem(m, ak, aoh, fe)
	a = m.M
	aoi = bqS
	goto Aa
Ab:
	aok = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < aok {
		goto nP
	}
	aol = aok + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = aol
	if aol != 0 {
		goto nP
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
nP:
	bqT = m.G1
	bqU = *(*int32)(unsafe.Add(a, uint32(bqT)+uint32(_consts[346])))
	jZ = Fn9617(m, b7, bqU, bO, ak)
	a = m.M
	if jZ == 0 {
		Ce = Ah
		goto aZ
	}
	bqV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jZ)
	a = m.M
	aom = m.G1
	bqW = *(*int32)(unsafe.Add(a, uint32(aom)+uint32(_consts[1])))
	bqX = *(*int32)(unsafe.Add(a, uint32(aom)+uint32(_consts[346])))
	bqY = m.Env.PyDict_SetItem(m, bqW, bqX, jZ)
	a = m.M
	if !(0 <= bqY) {
		Cf = jZ
		Cg = Ah
		goto aY
	}
	aon = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if 1073741823 < aon {
		goto nQ
	}
	aoo = aon + -1
	*(*int32)(unsafe.Add(a, uint32(jZ))) = aoo
	if aoo != 0 {
		goto nQ
	}
	m.Env.X_Py_Dealloc(m, jZ)
	a = m.M
nQ:
	aop = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aop {
		goto nR
	}
	aoq = aop + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = aoq
	if aoq != 0 {
		goto nR
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
nR:
	aor = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < aor {
		goto nS
	}
	aos = aor + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = aos
	if aos != 0 {
		goto nS
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
nS:
	aot = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < aot {
		goto nT
	}
	aou = aot + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = aou
	if aou != 0 {
		goto nT
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
nT:
	bqZ = m.G1
	bq0 = *(*int32)(unsafe.Add(a, uint32(bqZ)+uint32(_consts[339])))
	pu = Fn9611(m, bq0)
	a = m.M
	if pu == 0 {
		iI = Ag
		iJ = 1902
		iK = 0
		goto O
	}
	bq1 = m.G31
	pv = Fn9618(m, pu, bq1)
	a = m.M
	if pv == 0 {
		j0 = 0
		Q = b
		R = j0
		S = j0
		N = pu
		T = 1902
		U = j0
		V = j0
		W = j0
		X = j0
		Y = j0
		goto d
	}
	aov = *(*int32)(unsafe.Add(a, uint32(pu)))
	if 1073741823 < aov {
		goto nU
	}
	aow = aov + -1
	*(*int32)(unsafe.Add(a, uint32(pu))) = aow
	if aow != 0 {
		goto nU
	}
	m.Env.X_Py_Dealloc(m, pu)
	a = m.M
nU:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pv
	Ak = 1
	bs = m.Env.PyTuple_FromArray(m, b+64, Ak)
	a = m.M
	if bs == 0 {
		Gd = 0
		dc = Gd
		dd = Ak
		de = Gd
		df = 1902
		dg = pv
		dh = Gd
		goto y
	}
	aox = *(*int32)(unsafe.Add(a, uint32(pv)))
	if 1073741823 < aox {
		goto nV
	}
	aoy = aox + -1
	*(*int32)(unsafe.Add(a, uint32(pv))) = aoy
	if aoy != 0 {
		goto nV
	}
	m.Env.X_Py_Dealloc(m, pv)
	a = m.M
nV:
	aoz = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < aoz {
		goto Ac
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = aoz + 1
Ac:
	aL = Fn9613(m, bs)
	a = m.M
	if aL == 0 {
		pw = 0
		Q = b
		R = pw
		S = pw
		N = bs
		T = 1902
		U = pw
		V = bs
		W = pw
		X = pw
		Y = pw
		goto d
	}
	aoA = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < aoA {
		goto nW
	}
	aoB = aoA + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = aoB
	if aoB != 0 {
		goto nW
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
nW:
	Al = 1902
	a3 = Fn9614(m, aL)
	a = m.M
	if a3 == 0 {
		vp = 0
		aPs = vp
		aPt = bs
		aPu = Al
		aPv = vp
		aPw = vp
		aPx = vp
		aPy = vp
		goto f5
	}
	Ge = m.G1
	aoC = *(*int32)(unsafe.Add(a, uint32(Ge)+uint32(_consts[359])))
	bq2 = *(*int32)(unsafe.Add(a, uint32(Ge)+uint32(_consts[91])))
	bq3 = *(*int32)(unsafe.Add(a, uint32(Ge)+uint32(_consts[360])))
	P = Fn9615(m, a3, aL, aoC, aoC, bq2, bq3)
	a = m.M
	if P == 0 {
		KM = 0
		KN = bs
		goto cd
	}
	if aL == bs {
		goto Ad
	}
	bq4 = m.G1
	bq5 = m.Env.PyDict_SetItemString(m, P, bq4+96495, bs)
	a = m.M
	if !(0 <= bq5) {
		KM = P
		KN = bs
		goto cd
	}
Ad:
	aoD = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < aoD {
		goto nX
	}
	aoE = aoD + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = aoE
	if aoE != 0 {
		goto nX
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
nX:
	ff = m.Env.PyDict_New(m)
	a = m.M
	if ff == 0 {
		goto f8
	}
	aoF = m.G1
	bq6 = *(*int32)(unsafe.Add(a, uint32(aoF)+uint32(_consts[340])))
	bq7 = *(*int32)(unsafe.Add(a, uint32(aoF)+uint32(_consts[341])))
	bq8 = m.Env.PyDict_SetItem(m, ff, bq6, bq7)
	a = m.M
	if bq8 < 0 {
		goto ce
	}
	aoG = m.G1
	bq9 = *(*int32)(unsafe.Add(a, uint32(aoG)+uint32(_consts[342])))
	bra = *(*int32)(unsafe.Add(a, uint32(aoG)+uint32(_consts[343])))
	brb = m.Env.PyDict_SetItem(m, ff, bq9, bra)
	a = m.M
	if brb < 0 {
		goto ce
	}
	brc = *(*int32)(unsafe.Add(a, uint32(P)+4))
	brd = m.G16
	bre = m.G1
	aoH = *(*int32)(unsafe.Add(a, uint32(bre)+uint32(_consts[95])))
	if brc != brd {
		goto Ae
	}
	brf = m.Env.PyDict_SetItem(m, P, aoH, ff)
	a = m.M
	aoI = brf
Af:
	if aoI < 0 {
		goto ce
	}
	aoJ = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < aoJ {
		goto nY
	}
	aoK = aoJ + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = aoK
	if aoK != 0 {
		goto nY
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
nY:
	brh = m.G1
	bri = *(*int32)(unsafe.Add(a, uint32(brh)+uint32(_consts[58])))
	hu = Fn9611(m, bri)
	a = m.M
	if hu != 0 {
		goto Ag
	}
	aPd = 0
	goto ga
Ae:
	brg = m.Env.PyObject_SetItem(m, P, aoH, ff)
	a = m.M
	aoI = brg
	goto Af
Ag:
	brj = m.G1
	aoL = *(*int32)(unsafe.Add(a, uint32(brj)+uint32(_consts[361])))
	brk = *(*int32)(unsafe.Add(a, uint32(hu)+4))
	aoM = *(*int32)(unsafe.Add(a, uint32(brk)+72))
	if aoM == 0 {
		goto Ah
	}
	brl = m.T0[aoM].(func(*base.Module, int32, int32) int32)(m, hu, aoL)
	a = m.M
	px = brl
Ai:
	if px != 0 {
		goto Aj
	}
	aoN = 0
	aPf = aoN
	aPg = aoN
	aPh = hu
	goto f9
Ah:
	brm = m.Env.PyObject_GetAttr(m, hu, aoL)
	a = m.M
	px = brm
	goto Ai
Aj:
	aoO = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < aoO {
		goto nZ
	}
	aoP = aoO + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = aoP
	if aoP != 0 {
		goto nZ
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
nZ:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	j1 = Fn9612(m, px, b+68, -2147483648)
	a = m.M
	aoQ = *(*int32)(unsafe.Add(a, uint32(px)))
	if 1073741823 < aoQ {
		goto n0
	}
	aoR = aoQ + -1
	*(*int32)(unsafe.Add(a, uint32(px))) = aoR
	if aoR != 0 {
		goto n0
	}
	m.Env.X_Py_Dealloc(m, px)
	a = m.M
n0:
	if j1 == 0 {
		vq = 0
		c = aL
		d = b
		e = P
		f = vq
		g = 1927
		h = vq
		i = a3
		j = vq
		k = vq
		l = vq
		goto a
	}
	brn = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bro = m.G16
	brp = m.G1
	aoS = *(*int32)(unsafe.Add(a, uint32(brp)+uint32(_consts[340])))
	if brn != bro {
		goto Ak
	}
	brq = m.Env.PyDict_SetItem(m, P, aoS, j1)
	a = m.M
	aoT = brq
Al:
	if 0 <= aoT {
		goto Am
	}
	aPd = j1
	goto ga
Ak:
	brr = m.Env.PyObject_SetItem(m, P, aoS, j1)
	a = m.M
	aoT = brr
	goto Al
Am:
	aoU = *(*int32)(unsafe.Add(a, uint32(j1)))
	if 1073741823 < aoU {
		goto n1
	}
	aoV = aoU + -1
	*(*int32)(unsafe.Add(a, uint32(j1))) = aoV
	if aoV != 0 {
		goto n1
	}
	m.Env.X_Py_Dealloc(m, j1)
	a = m.M
n1:
	brs = *(*int32)(unsafe.Add(a, uint32(P)+4))
	brt = m.G16
	aoW = m.G1
	aoX = *(*int32)(unsafe.Add(a, uint32(aoW)+uint32(_consts[362])))
	aoY = *(*int32)(unsafe.Add(a, uint32(aoW)+uint32(_consts[342])))
	if brs != brt {
		goto An
	}
	bru = m.Env.PyDict_SetItem(m, P, aoY, aoX)
	a = m.M
	aoZ = bru
Ao:
	Gf = 0
	if Gf <= aoZ {
		goto Ap
	}
	aPj = 1928
	aPk = Gf
	goto f7
An:
	brv = m.Env.PyObject_SetItem(m, P, aoY, aoX)
	a = m.M
	aoZ = brv
	goto Ao
Ap:
	hv = m.Env.PyDict_New(m)
	a = m.M
	if hv == 0 {
		ao0 = 0
		aO9 = ao0
		aPa = ao0
		aPb = Gf
		goto gb
	}
	ao1 = m.G1
	brw = *(*int32)(unsafe.Add(a, uint32(ao1)+uint32(_consts[96])))
	brx = *(*int32)(unsafe.Add(a, uint32(ao1)+uint32(_consts[97])))
	bry = m.Env.PyDict_SetItem(m, hv, brw, brx)
	a = m.M
	if bry < 0 {
		goto gc
	}
	vr = m.G1
	Gg = 0
	brz = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[363])))
	brA = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[91])))
	brB = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[1])))
	brC = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[364])))
	fg = Fn9616(m, vr+908352, Gg, brz, Gg, brA, brB, brC)
	a = m.M
	if fg == Gg {
		goto gc
	}
	brD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fg)+76)) = hv
	vs = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < vs {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(hv))) = vs + 1
	if vs == 1073741823 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(hv))) = vs
	if vs != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
dl:
	brE = *(*int32)(unsafe.Add(a, uint32(P)+4))
	brF = m.G16
	brG = m.G1
	ao2 = *(*int32)(unsafe.Add(a, uint32(brG)+uint32(_consts[352])))
	if brE != brF {
		goto Aq
	}
	brH = m.Env.PyDict_SetItem(m, P, ao2, fg)
	a = m.M
	ao3 = brH
Ar:
	if 0 <= ao3 {
		goto As
	}
	ao4 = 0
	aO9 = ao4
	aPa = fg
	aPb = ao4
	goto gb
Aq:
	brI = m.Env.PyObject_SetItem(m, P, ao2, fg)
	a = m.M
	ao3 = brI
	goto Ar
As:
	ao5 = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < ao5 {
		goto n2
	}
	ao6 = ao5 + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = ao6
	if ao6 != 0 {
		goto n2
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
n2:
	hw = m.Env.PyDict_New(m)
	a = m.M
	if hw == 0 {
		vt = 0
		c = aL
		d = b
		e = P
		f = vt
		g = 1933
		h = vt
		i = a3
		j = vt
		k = vt
		l = vt
		goto a
	}
	ao7 = m.G1
	brJ = *(*int32)(unsafe.Add(a, uint32(ao7)+uint32(_consts[96])))
	brK = *(*int32)(unsafe.Add(a, uint32(ao7)+uint32(_consts[97])))
	brL = m.Env.PyDict_SetItem(m, hw, brJ, brK)
	a = m.M
	if brL < 0 {
		goto gd
	}
	vu = m.G1
	Gh = 0
	brM = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[365])))
	brN = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[91])))
	brO = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[1])))
	brP = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[366])))
	fh = Fn9616(m, vu+908368, Gh, brM, Gh, brN, brO, brP)
	a = m.M
	if fh == Gh {
		goto gd
	}
	brQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fh)+76)) = hw
	vv = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < vv {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(hw))) = vv + 1
	if vv == 1073741823 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(hw))) = vv
	if vv != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, hw)
	a = m.M
dm:
	brR = *(*int32)(unsafe.Add(a, uint32(P)+4))
	brS = m.G16
	brT = m.G1
	ao8 = *(*int32)(unsafe.Add(a, uint32(brT)+uint32(_consts[100])))
	if brR != brS {
		goto At
	}
	brU = m.Env.PyDict_SetItem(m, P, ao8, fh)
	a = m.M
	ao9 = brU
Au:
	if 0 <= ao9 {
		goto Av
	}
	Am = 0
	c = aL
	d = b
	e = P
	f = fh
	g = 1933
	h = Am
	i = a3
	j = Am
	k = Am
	l = Am
	goto a
At:
	brV = m.Env.PyObject_SetItem(m, P, ao8, fh)
	a = m.M
	ao9 = brV
	goto Au
Av:
	apa = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < apa {
		goto n3
	}
	apb = apa + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = apb
	if apb != 0 {
		goto n3
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
n3:
	fi = m.Env.PyDict_New(m)
	a = m.M
	if fi == 0 {
		vw = 0
		c = aL
		d = b
		e = P
		f = vw
		g = 1936
		h = vw
		i = a3
		j = vw
		k = vw
		l = vw
		goto a
	}
	apc = m.G1
	brW = *(*int32)(unsafe.Add(a, uint32(apc)+uint32(_consts[286])))
	brX = *(*int32)(unsafe.Add(a, uint32(apc)+uint32(_consts[205])))
	brY = m.Env.PyDict_SetItem(m, fi, brW, brX)
	a = m.M
	if brY < 0 {
		goto cf
	}
	apd = m.G1
	brZ = *(*int32)(unsafe.Add(a, uint32(apd)+uint32(_consts[96])))
	br0 = *(*int32)(unsafe.Add(a, uint32(apd)+uint32(_consts[94])))
	br1 = m.Env.PyDict_SetItem(m, fi, brZ, br0)
	a = m.M
	if br1 < 0 {
		goto cf
	}
	vx = m.G1
	Gi = 0
	br2 = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[367])))
	br3 = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[91])))
	br4 = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[1])))
	br5 = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[368])))
	fj = Fn9616(m, vx+908384, Gi, br2, Gi, br3, br4, br5)
	a = m.M
	if fj == Gi {
		goto cf
	}
	br6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fj)+76)) = fi
	vy = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < vy {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = vy + 1
	if vy == 1073741823 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = vy
	if vy != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
dn:
	br7 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	br8 = m.G16
	br9 = m.G1
	ape = *(*int32)(unsafe.Add(a, uint32(br9)+uint32(_consts[289])))
	if br7 != br8 {
		goto Aw
	}
	bsa = m.Env.PyDict_SetItem(m, P, ape, fj)
	a = m.M
	apf = bsa
Ax:
	if 0 <= apf {
		goto Ay
	}
	An = 0
	c = aL
	d = b
	e = P
	f = An
	g = 1936
	h = fj
	i = a3
	j = An
	k = An
	l = An
	goto a
Aw:
	bsb = m.Env.PyObject_SetItem(m, P, ape, fj)
	a = m.M
	apf = bsb
	goto Ax
Ay:
	apg = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < apg {
		goto n4
	}
	aph = apg + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = aph
	if aph != 0 {
		goto n4
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
n4:
	hx = m.Env.PyDict_New(m)
	a = m.M
	if hx == 0 {
		vz = 0
		c = aL
		d = b
		e = P
		f = vz
		g = 1942
		h = vz
		i = a3
		j = vz
		k = vz
		l = vz
		goto a
	}
	api = m.G1
	bsc = *(*int32)(unsafe.Add(a, uint32(api)+uint32(_consts[96])))
	bsd = *(*int32)(unsafe.Add(a, uint32(api)+uint32(_consts[369])))
	bse = m.Env.PyDict_SetItem(m, hx, bsc, bsd)
	a = m.M
	if bse < 0 {
		goto ge
	}
	vA = m.G1
	Gj = 0
	bsf = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[370])))
	bsg = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[91])))
	bsh = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[1])))
	bsi = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[371])))
	fk = Fn9616(m, vA+908400, Gj, bsf, Gj, bsg, bsh, bsi)
	a = m.M
	if fk == Gj {
		goto ge
	}
	bsj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fk)+76)) = hx
	vB = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < vB {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(hx))) = vB + 1
	if vB == 1073741823 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(hx))) = vB
	if vB != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
do:
	bsk = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bsl = m.G16
	bsm = m.G1
	apj = *(*int32)(unsafe.Add(a, uint32(bsm)+uint32(_consts[313])))
	if bsk != bsl {
		goto Az
	}
	bsn = m.Env.PyDict_SetItem(m, P, apj, fk)
	a = m.M
	apk = bsn
AA:
	if 0 <= apk {
		goto AB
	}
	Ao = 0
	c = aL
	d = b
	e = P
	f = fk
	g = 1942
	h = Ao
	i = a3
	j = Ao
	k = Ao
	l = Ao
	goto a
Az:
	bso = m.Env.PyObject_SetItem(m, P, apj, fk)
	a = m.M
	apk = bso
	goto AA
AB:
	apl = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < apl {
		goto n5
	}
	apm = apl + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = apm
	if apm != 0 {
		goto n5
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
n5:
	bsp = m.G1
	bsq = *(*int32)(unsafe.Add(a, uint32(bsp)+uint32(_consts[359])))
	j2 = Fn9617(m, a3, bsq, aL, P)
	a = m.M
	if j2 == 0 {
		goto f8
	}
	bsr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j2)
	a = m.M
	apn = m.G1
	bss = *(*int32)(unsafe.Add(a, uint32(apn)+uint32(_consts[1])))
	bst = *(*int32)(unsafe.Add(a, uint32(apn)+uint32(_consts[359])))
	bsu = m.Env.PyDict_SetItem(m, bss, bst, j2)
	a = m.M
	if !(0 <= bsu) {
		Ap = 0
		c = aL
		d = b
		e = P
		f = j2
		g = Al
		h = Ap
		i = a3
		j = Ap
		k = Ap
		l = Ap
		goto a
	}
	apo = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < apo {
		goto n6
	}
	app = apo + -1
	*(*int32)(unsafe.Add(a, uint32(j2))) = app
	if app != 0 {
		goto n6
	}
	m.Env.X_Py_Dealloc(m, j2)
	a = m.M
n6:
	apq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < apq {
		goto n7
	}
	apr = apq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = apr
	if apr != 0 {
		goto n7
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n7:
	aps = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < aps {
		goto n8
	}
	apt = aps + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = apt
	if apt != 0 {
		goto n8
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
n8:
	apu = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < apu {
		goto n9
	}
	apv = apu + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = apv
	if apv != 0 {
		goto n9
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
n9:
	bsv = m.G1
	bsw = *(*int32)(unsafe.Add(a, uint32(bsv)+uint32(_consts[33])))
	py = Fn9611(m, bsw)
	a = m.M
	if py == 0 {
		iI = Ak
		iJ = 1949
		iK = 0
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = py
	bsx = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bsx
	bP = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if bP == 0 {
		j3 = 0
		c = py
		d = b
		e = j3
		f = j3
		g = 1949
		h = j3
		i = j3
		j = j3
		k = j3
		l = j3
		goto a
	}
	apw = *(*int32)(unsafe.Add(a, uint32(py)))
	if 1073741823 < apw {
		goto oa
	}
	apx = apw + -1
	*(*int32)(unsafe.Add(a, uint32(py))) = apx
	if apx != 0 {
		goto oa
	}
	m.Env.X_Py_Dealloc(m, py)
	a = m.M
oa:
	apy = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < apy {
		goto AC
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = apy + 1
AC:
	cO = Fn9613(m, bP)
	a = m.M
	if cO == 0 {
		pz = 0
		c = bP
		d = b
		e = pz
		f = pz
		g = 1949
		h = pz
		i = bP
		j = pz
		k = pz
		l = pz
		goto a
	}
	apz = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < apz {
		goto ob
	}
	apA = apz + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = apA
	if apA != 0 {
		goto ob
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
ob:
	hy = Fn9614(m, cO)
	a = m.M
	if hy == 0 {
		Gk = 0
		aR6 = Gk
		aR7 = Ak
		aR8 = Gk
		aR9 = 1949
		aSa = bP
		aSb = cO
		aSc = Gk
		goto eU
	}
	Gl = 1949
	apB = m.G1
	apC = *(*int32)(unsafe.Add(a, uint32(apB)+uint32(_consts[126])))
	bsy = *(*int32)(unsafe.Add(a, uint32(apB)+uint32(_consts[91])))
	aB = Fn9615(m, hy, cO, apC, apC, bsy, 0)
	a = m.M
	if aB == 0 {
		aO8 = 0
		goto gf
	}
	if cO == bP {
		goto AD
	}
	bsz = m.G1
	bsA = m.Env.PyDict_SetItemString(m, aB, bsz+96495, bP)
	a = m.M
	if !(0 <= bsA) {
		aO8 = aB
		goto gf
	}
AD:
	apD = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < apD {
		goto oc
	}
	apE = apD + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = apE
	if apE != 0 {
		goto oc
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
oc:
	bsB = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	bsC = m.G16
	apF = m.G1
	apG = *(*int32)(unsafe.Add(a, uint32(apF)+uint32(_consts[372])))
	apH = *(*int32)(unsafe.Add(a, uint32(apF)+uint32(_consts[373])))
	if bsB != bsC {
		goto AE
	}
	bsD = m.Env.PyDict_SetItem(m, aB, apH, apG)
	a = m.M
	apI = bsD
AF:
	apJ = 0
	if apJ <= apI {
		goto AG
	}
	yE = 1950
	yF = apJ
	goto am
AE:
	bsE = m.Env.PyObject_SetItem(m, aB, apH, apG)
	a = m.M
	apI = bsE
	goto AF
AG:
	bsF = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	bsG = m.G16
	apK = m.G1
	apL = *(*int32)(unsafe.Add(a, uint32(apK)+uint32(_consts[374])))
	apM = *(*int32)(unsafe.Add(a, uint32(apK)+uint32(_consts[375])))
	if bsF != bsG {
		goto AH
	}
	bsH = m.Env.PyDict_SetItem(m, aB, apM, apL)
	a = m.M
	apN = bsH
AI:
	apO = 0
	if apO <= apN {
		goto AJ
	}
	yE = 1951
	yF = apO
	goto am
AH:
	bsI = m.Env.PyObject_SetItem(m, aB, apM, apL)
	a = m.M
	apN = bsI
	goto AI
AJ:
	bsJ = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	bsK = m.G16
	apP = m.G1
	apQ = *(*int32)(unsafe.Add(a, uint32(apP)+uint32(_consts[376])))
	apR = *(*int32)(unsafe.Add(a, uint32(apP)+uint32(_consts[377])))
	if bsJ != bsK {
		goto AK
	}
	bsL = m.Env.PyDict_SetItem(m, aB, apR, apQ)
	a = m.M
	apS = bsL
AL:
	apT = 0
	if apT <= apS {
		goto AM
	}
	yE = 1952
	yF = apT
	goto am
AK:
	bsM = m.Env.PyObject_SetItem(m, aB, apR, apQ)
	a = m.M
	apS = bsM
	goto AL
AM:
	bsN = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	bsO = m.G16
	bsP = m.G1
	Aq = *(*int32)(unsafe.Add(a, uint32(bsP)+uint32(_consts[286])))
	if bsN != bsO {
		goto AN
	}
	bsQ = m.Env.PyDict_SetItem(m, aB, Aq, Aq)
	a = m.M
	apU = bsQ
AO:
	Gm = 0
	if Gm <= apU {
		goto AP
	}
	yE = 1953
	yF = Gm
	goto am
AN:
	bsR = m.Env.PyObject_SetItem(m, aB, Aq, Aq)
	a = m.M
	apU = bsR
	goto AO
AP:
	hz = m.Env.PyDict_New(m)
	a = m.M
	if hz == 0 {
		aO1 = 0
		aO2 = Gm
		goto gh
	}
	apV = m.G1
	bsS = *(*int32)(unsafe.Add(a, uint32(apV)+uint32(_consts[96])))
	bsT = *(*int32)(unsafe.Add(a, uint32(apV)+uint32(_consts[123])))
	bsU = m.Env.PyDict_SetItem(m, hz, bsS, bsT)
	a = m.M
	if bsU < 0 {
		goto gi
	}
	vC = m.G1
	Gn = 0
	bsV = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[378])))
	bsW = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[91])))
	bsX = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[1])))
	bsY = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[379])))
	fl = Fn9616(m, vC+908416, Gn, bsV, Gn, bsW, bsX, bsY)
	a = m.M
	if fl == Gn {
		goto gi
	}
	bsZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fl)+76)) = hz
	vD = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < vD {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(hz))) = vD + 1
	if vD == 1073741823 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(hz))) = vD
	if vD != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, hz)
	a = m.M
dp:
	bs0 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	bs1 = m.G16
	bs2 = m.G1
	apW = *(*int32)(unsafe.Add(a, uint32(bs2)+uint32(_consts[307])))
	if bs0 != bs1 {
		goto AQ
	}
	bs3 = m.Env.PyDict_SetItem(m, aB, apW, fl)
	a = m.M
	apX = bs3
AR:
	if 0 <= apX {
		goto AS
	}
	aO1 = fl
	aO2 = 0
	goto gh
AQ:
	bs4 = m.Env.PyObject_SetItem(m, aB, apW, fl)
	a = m.M
	apX = bs4
	goto AR
AS:
	apY = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < apY {
		goto od
	}
	apZ = apY + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = apZ
	if apZ != 0 {
		goto od
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
od:
	bs5 = m.G1
	bs6 = *(*int32)(unsafe.Add(a, uint32(bs5)+uint32(_consts[126])))
	j4 = Fn9617(m, hy, bs6, cO, aB)
	a = m.M
	if j4 == 0 {
		yE = Gl
		yF = 0
		goto am
	}
	bs7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j4)
	a = m.M
	ap0 = m.G1
	bs8 = *(*int32)(unsafe.Add(a, uint32(ap0)+uint32(_consts[1])))
	bs9 = *(*int32)(unsafe.Add(a, uint32(ap0)+uint32(_consts[126])))
	bta = m.Env.PyDict_SetItem(m, bs8, bs9, j4)
	a = m.M
	if !(0 <= bta) {
		Go = 0
		KG = aB
		KH = Gl
		KI = j4
		KJ = Go
		KK = Go
		KL = Go
		goto cg
	}
	ap1 = *(*int32)(unsafe.Add(a, uint32(j4)))
	if 1073741823 < ap1 {
		goto oe
	}
	ap2 = ap1 + -1
	*(*int32)(unsafe.Add(a, uint32(j4))) = ap2
	if ap2 != 0 {
		goto oe
	}
	m.Env.X_Py_Dealloc(m, j4)
	a = m.M
oe:
	ap3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ap3 {
		goto of
	}
	ap4 = ap3 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ap4
	if ap4 != 0 {
		goto of
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
of:
	ap5 = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < ap5 {
		goto og
	}
	ap6 = ap5 + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = ap6
	if ap6 != 0 {
		goto og
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
og:
	ap7 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ap7 {
		goto oh
	}
	ap8 = ap7 + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = ap8
	if ap8 != 0 {
		goto oh
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
oh:
	btb = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = btb
	ap9 = 1
	bt = m.Env.PyTuple_FromArray(m, b+64, ap9)
	a = m.M
	if bt == 0 {
		iI = ap9
		iJ = 1964
		iK = 0
		goto O
	}
	aqa = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < aqa {
		goto AT
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = aqa + 1
AT:
	am = Fn9613(m, bt)
	a = m.M
	if am == 0 {
		pA = 0
		c = bt
		d = b
		e = bt
		f = pA
		g = 1964
		h = pA
		i = pA
		j = pA
		k = pA
		l = pA
		goto a
	}
	aqb = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < aqb {
		goto oi
	}
	aqc = aqb + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = aqc
	if aqc != 0 {
		goto oi
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
oi:
	aq = Fn9614(m, am)
	a = m.M
	if aq == 0 {
		Lq = 0
		Lr = bt
		Ls = am
		Lt = 1964
		goto bR
	}
	vE = 1964
	Gp = m.G1
	aqd = *(*int32)(unsafe.Add(a, uint32(Gp)+uint32(_consts[380])))
	btc = *(*int32)(unsafe.Add(a, uint32(Gp)+uint32(_consts[91])))
	btd = *(*int32)(unsafe.Add(a, uint32(Gp)+uint32(_consts[381])))
	y = Fn9615(m, aq, am, aqd, aqd, btc, btd)
	a = m.M
	if y == 0 {
		Kx = aq
		Ky = bt
		Kz = am
		KA = vE
		KB = 0
		goto ch
	}
	if am == bt {
		goto AU
	}
	bte = m.G1
	btf = m.Env.PyDict_SetItemString(m, y, bte+96495, bt)
	a = m.M
	if !(0 <= btf) {
		bz = aq
		bA = bt
		bB = am
		bC = vE
		bD = y
		bE = 0
		goto m
	}
AU:
	aqe = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < aqe {
		goto oj
	}
	aqf = aqe + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = aqf
	if aqf != 0 {
		goto oj
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
oj:
	co = m.Env.PyDict_New(m)
	a = m.M
	if co != 0 {
		goto vf
	}
	Gq = aq
	Gr = am
	Gs = vE
	Gt = y
	goto it
vg:
	btC = m.Env.PyObject_SetItem(m, y, aqn, co)
	a = m.M
	aqo = btC
	goto vh
vi:
	btI = m.G18
	btJ = m.Env.PyObject_SetItem(m, y, aqr, btI)
	a = m.M
	aqs = btJ
	goto vj
vk:
	btK = *(*int32)(unsafe.Add(a, uint32(y)+4))
	btL = m.G16
	aqu = m.G1
	aqv = *(*int32)(unsafe.Add(a, uint32(aqu)+uint32(_consts[382])))
	aqw = *(*int32)(unsafe.Add(a, uint32(aqu)+uint32(_consts[119])))
	if btK != btL {
		goto AV
	}
	btM = m.Env.PyDict_SetItem(m, y, aqw, aqv)
	a = m.M
	aqx = btM
AW:
	aqy = 0
	if aqy <= aqx {
		goto AX
	}
	bz = aq
	bA = 0
	bB = am
	bC = 1968
	bD = y
	bE = aqy
	goto m
AV:
	btN = m.Env.PyObject_SetItem(m, y, aqw, aqv)
	a = m.M
	aqx = btN
	goto AW
AX:
	btO = *(*int32)(unsafe.Add(a, uint32(y)+4))
	btP = m.G16
	aqz = m.G1
	aqA = *(*int32)(unsafe.Add(a, uint32(aqz)+uint32(_consts[383])))
	aqB = *(*int32)(unsafe.Add(a, uint32(aqz)+uint32(_consts[121])))
	if btO != btP {
		goto AY
	}
	btQ = m.Env.PyDict_SetItem(m, y, aqB, aqA)
	a = m.M
	aqC = btQ
AZ:
	Gu = 0
	if Gu <= aqC {
		goto A0
	}
	bz = aq
	bA = 0
	bB = am
	bC = 1969
	bD = y
	bE = Gu
	goto m
AY:
	btR = m.Env.PyObject_SetItem(m, y, aqB, aqA)
	a = m.M
	aqC = btR
	goto AZ
A0:
	hA = m.Env.PyDict_New(m)
	a = m.M
	if hA == 0 {
		aOU = 0
		aOV = Gu
		goto gk
	}
	aqD = m.G1
	btS = *(*int32)(unsafe.Add(a, uint32(aqD)+uint32(_consts[384])))
	btT = *(*int32)(unsafe.Add(a, uint32(aqD)+uint32(_consts[123])))
	btU = m.Env.PyDict_SetItem(m, hA, btS, btT)
	a = m.M
	if btU < 0 {
		goto gl
	}
	vF = m.G1
	Gv = 0
	btV = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[385])))
	btW = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[91])))
	btX = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[1])))
	btY = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[386])))
	fm = Fn9616(m, vF+908432, Gv, btV, Gv, btW, btX, btY)
	a = m.M
	if fm == Gv {
		goto gl
	}
	btZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fm)+76)) = hA
	vG = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < vG {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(hA))) = vG + 1
	if vG == 1073741823 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(hA))) = vG
	if vG != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
dq:
	bt0 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bt1 = m.G16
	bt2 = m.G1
	aqE = *(*int32)(unsafe.Add(a, uint32(bt2)+uint32(_consts[297])))
	if bt0 != bt1 {
		goto A1
	}
	bt3 = m.Env.PyDict_SetItem(m, y, aqE, fm)
	a = m.M
	aqF = bt3
A2:
	if 0 <= aqF {
		goto A3
	}
	Gw = 0
	aOX = Gw
	aOY = fm
	aOZ = Gw
	aO0 = Gw
	goto gj
A1:
	bt4 = m.Env.PyObject_SetItem(m, y, aqE, fm)
	a = m.M
	aqF = bt4
	goto A2
A3:
	aqG = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < aqG {
		goto ok
	}
	aqH = aqG + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = aqH
	if aqH != 0 {
		goto ok
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
ok:
	dG = m.Env.PyDict_New(m)
	a = m.M
	if dG == 0 {
		aqI = 0
		aOR = aqI
		aOS = aqI
		goto gm
	}
	aqJ = m.G1
	bt5 = *(*int32)(unsafe.Add(a, uint32(aqJ)+uint32(_consts[192])))
	bt6 = *(*int32)(unsafe.Add(a, uint32(aqJ)+uint32(_consts[193])))
	bt7 = m.Env.PyDict_SetItem(m, dG, bt5, bt6)
	a = m.M
	if bt7 < 0 {
		goto a0
	}
	aqK = m.G1
	bt8 = *(*int32)(unsafe.Add(a, uint32(aqK)+uint32(_consts[194])))
	bt9 = *(*int32)(unsafe.Add(a, uint32(aqK)+uint32(_consts[74])))
	bua = m.Env.PyDict_SetItem(m, dG, bt8, bt9)
	a = m.M
	if bua < 0 {
		goto a0
	}
	aqL = m.G1
	bub = *(*int32)(unsafe.Add(a, uint32(aqL)+uint32(_consts[96])))
	buc = *(*int32)(unsafe.Add(a, uint32(aqL)+uint32(_consts[195])))
	bud = m.Env.PyDict_SetItem(m, dG, bub, buc)
	a = m.M
	if bud < 0 {
		goto a0
	}
	vH = m.G1
	bue = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[387])))
	aqM = 0
	buf = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[91])))
	bug = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[1])))
	buh = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[388])))
	hB = Fn9616(m, vH+908448, 2, bue, aqM, buf, bug, buh)
	a = m.M
	if hB == aqM {
		goto a0
	}
	bui = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hB)+76)) = dG
	vI = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < vI {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = vI + 1
	if vI == 1073741823 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = vI
	if vI != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
dr:
	j5 = Fn9619(m, hB)
	a = m.M
	if j5 == 0 {
		aOR = hB
		aOS = 0
		goto gm
	}
	aqN = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < aqN {
		goto ol
	}
	aqO = aqN + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = aqO
	if aqO != 0 {
		goto ol
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
ol:
	buj = *(*int32)(unsafe.Add(a, uint32(y)+4))
	buk = m.G16
	bul = m.G1
	aqP = *(*int32)(unsafe.Add(a, uint32(bul)+uint32(_consts[198])))
	if buj != buk {
		goto A4
	}
	bum = m.Env.PyDict_SetItem(m, y, aqP, j5)
	a = m.M
	aqQ = bum
A5:
	if 0 <= aqQ {
		goto A6
	}
	Gx = 0
	Kt = Gx
	Ku = j5
	Kv = Gx
	Kw = Gx
	goto ci
A4:
	bun = m.Env.PyObject_SetItem(m, y, aqP, j5)
	a = m.M
	aqQ = bun
	goto A5
A6:
	aqR = *(*int32)(unsafe.Add(a, uint32(j5)))
	if 1073741823 < aqR {
		goto om
	}
	aqS = aqR + -1
	*(*int32)(unsafe.Add(a, uint32(j5))) = aqS
	if aqS != 0 {
		goto om
	}
	m.Env.X_Py_Dealloc(m, j5)
	a = m.M
om:
	dH = m.Env.PyDict_New(m)
	a = m.M
	if dH == 0 {
		aqT = 0
		aOO = aqT
		aOP = aqT
		goto gn
	}
	aqU = m.G1
	buo = *(*int32)(unsafe.Add(a, uint32(aqU)+uint32(_consts[389])))
	bup = *(*int32)(unsafe.Add(a, uint32(aqU)+uint32(_consts[123])))
	buq = m.Env.PyDict_SetItem(m, dH, buo, bup)
	a = m.M
	if buq < 0 {
		goto a1
	}
	aqV = m.G1
	bur = *(*int32)(unsafe.Add(a, uint32(aqV)+uint32(_consts[252])))
	bus = *(*int32)(unsafe.Add(a, uint32(aqV)+uint32(_consts[253])))
	but = m.Env.PyDict_SetItem(m, dH, bur, bus)
	a = m.M
	if but < 0 {
		goto a1
	}
	aqW = m.G1
	buu = *(*int32)(unsafe.Add(a, uint32(aqW)+uint32(_consts[96])))
	buv = *(*int32)(unsafe.Add(a, uint32(aqW)+uint32(_consts[380])))
	buw = m.Env.PyDict_SetItem(m, dH, buu, buv)
	a = m.M
	if buw < 0 {
		goto a1
	}
	vJ = m.G1
	bux = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[390])))
	aqX = 0
	buy = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[91])))
	buz = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[1])))
	buA = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[391])))
	hC = Fn9616(m, vJ+908464, 2, bux, aqX, buy, buz, buA)
	a = m.M
	if hC == aqX {
		goto a1
	}
	buB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hC)+76)) = dH
	vK = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < vK {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = vK + 1
	if vK == 1073741823 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = vK
	if vK != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
ds:
	j6 = Fn9619(m, hC)
	a = m.M
	if j6 == 0 {
		aOO = hC
		aOP = 0
		goto gn
	}
	aqY = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < aqY {
		goto on
	}
	aqZ = aqY + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = aqZ
	if aqZ != 0 {
		goto on
	}
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
on:
	buC = *(*int32)(unsafe.Add(a, uint32(y)+4))
	buD = m.G16
	buE = m.G1
	aq0 = *(*int32)(unsafe.Add(a, uint32(buE)+uint32(_consts[392])))
	if buC != buD {
		goto A7
	}
	buF = m.Env.PyDict_SetItem(m, y, aq0, j6)
	a = m.M
	aq1 = buF
A8:
	if 0 <= aq1 {
		goto A9
	}
	Gy = 0
	Ko = Gy
	Kp = j6
	Kq = Gy
	Kr = Gy
	goto cj
A7:
	buG = m.Env.PyObject_SetItem(m, y, aq0, j6)
	a = m.M
	aq1 = buG
	goto A8
A9:
	aq2 = *(*int32)(unsafe.Add(a, uint32(j6)))
	if 1073741823 < aq2 {
		goto oo
	}
	aq3 = aq2 + -1
	*(*int32)(unsafe.Add(a, uint32(j6))) = aq3
	if aq3 != 0 {
		goto oo
	}
	m.Env.X_Py_Dealloc(m, j6)
	a = m.M
oo:
	hD = m.Env.PyDict_New(m)
	a = m.M
	if hD == 0 {
		aq4 = 0
		bz = aq
		bA = aq4
		bB = am
		bC = 1997
		bD = y
		bE = aq4
		goto m
	}
	aq5 = 0
	aq6 = m.G1
	buH = *(*int32)(unsafe.Add(a, uint32(aq6)+uint32(_consts[96])))
	buI = *(*int32)(unsafe.Add(a, uint32(aq6)+uint32(_consts[123])))
	buJ = m.Env.PyDict_SetItem(m, hD, buH, buI)
	a = m.M
	if buJ < aq5 {
		aON = aq5
		goto gp
	}
	Ar = 0
	vL = m.G1
	buK = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[393])))
	buL = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[91])))
	buM = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[1])))
	buN = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[394])))
	j7 = Fn9616(m, vL+908480, Ar, buK, Ar, buL, buM, buN)
	a = m.M
	if j7 == Ar {
		aON = Ar
		goto gp
	}
	buO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j7)+76)) = hD
	vM = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < vM {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(hD))) = vM + 1
	if vM == 1073741823 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(hD))) = vM
	if vM != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, hD)
	a = m.M
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	buP = m.G1
	buQ = *(*int32)(unsafe.Add(a, uint32(buP)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j7
	j8 = Fn9612(m, buQ, b+68, -2147483647)
	a = m.M
	aq7 = *(*int32)(unsafe.Add(a, uint32(j7)))
	if 1073741823 < aq7 {
		goto op
	}
	aq8 = aq7 + -1
	*(*int32)(unsafe.Add(a, uint32(j7))) = aq8
	if aq8 != 0 {
		goto op
	}
	m.Env.X_Py_Dealloc(m, j7)
	a = m.M
op:
	if j8 == 0 {
		As = 0
		aOJ = As
		aOK = As
		aOL = As
		aOM = As
		goto gq
	}
	buR = *(*int32)(unsafe.Add(a, uint32(y)+4))
	buS = m.G16
	buT = m.G1
	aq9 = *(*int32)(unsafe.Add(a, uint32(buT)+uint32(_consts[396])))
	if buR != buS {
		goto Ba
	}
	buU = m.Env.PyDict_SetItem(m, y, aq9, j8)
	a = m.M
	ara = buU
Bb:
	if 0 <= ara {
		goto Bc
	}
	Gz = 0
	aOJ = Gz
	aOK = j8
	aOL = Gz
	aOM = Gz
	goto gq
Ba:
	buV = m.Env.PyObject_SetItem(m, y, aq9, j8)
	a = m.M
	ara = buV
	goto Bb
Bc:
	arb = *(*int32)(unsafe.Add(a, uint32(j8)))
	if 1073741823 < arb {
		goto oq
	}
	arc = arb + -1
	*(*int32)(unsafe.Add(a, uint32(j8))) = arc
	if arc != 0 {
		goto oq
	}
	m.Env.X_Py_Dealloc(m, j8)
	a = m.M
oq:
	fn = m.Env.PyDict_New(m)
	a = m.M
	if fn == 0 {
		At = 0
		B1 = At
		B2 = At
		B3 = At
		B4 = At
		goto a2
	}
	ard = m.G1
	buW = *(*int32)(unsafe.Add(a, uint32(ard)+uint32(_consts[384])))
	buX = *(*int32)(unsafe.Add(a, uint32(ard)+uint32(_consts[123])))
	buY = m.Env.PyDict_SetItem(m, fn, buW, buX)
	a = m.M
	if buY < 0 {
		goto ck
	}
	are = m.G1
	buZ = *(*int32)(unsafe.Add(a, uint32(are)+uint32(_consts[96])))
	bu0 = *(*int32)(unsafe.Add(a, uint32(are)+uint32(_consts[294])))
	bu1 = m.Env.PyDict_SetItem(m, fn, buZ, bu0)
	a = m.M
	if bu1 < 0 {
		goto ck
	}
	vN = m.G1
	bu2 = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[397])))
	arf = 0
	bu3 = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[91])))
	bu4 = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[1])))
	bu5 = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[398])))
	hE = Fn9616(m, vN+908496, 2, bu2, arf, bu3, bu4, bu5)
	a = m.M
	if hE == arf {
		goto ck
	}
	bu6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hE)+76)) = fn
	vO = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < vO {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = vO + 1
	if vO == 1073741823 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = vO
	if vO != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
du:
	j9 = Fn9619(m, hE)
	a = m.M
	if j9 == 0 {
		GA = 0
		B1 = GA
		B2 = GA
		B3 = GA
		B4 = hE
		goto a2
	}
	arg = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < arg {
		goto or
	}
	arh = arg + -1
	*(*int32)(unsafe.Add(a, uint32(hE))) = arh
	if arh != 0 {
		goto or
	}
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
or:
	bu7 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bu8 = m.G16
	bu9 = m.G1
	ari = *(*int32)(unsafe.Add(a, uint32(bu9)+uint32(_consts[399])))
	if bu7 != bu8 {
		goto Bd
	}
	bva = m.Env.PyDict_SetItem(m, y, ari, j9)
	a = m.M
	arj = bva
Be:
	if 0 <= arj {
		goto Bf
	}
	GB = 0
	B1 = GB
	B2 = j9
	B3 = GB
	B4 = GB
	goto a2
Bd:
	bvb = m.Env.PyObject_SetItem(m, y, ari, j9)
	a = m.M
	arj = bvb
	goto Be
Bf:
	ark = *(*int32)(unsafe.Add(a, uint32(j9)))
	if 1073741823 < ark {
		goto os
	}
	arl = ark + -1
	*(*int32)(unsafe.Add(a, uint32(j9))) = arl
	if arl != 0 {
		goto os
	}
	m.Env.X_Py_Dealloc(m, j9)
	a = m.M
os:
	fo = m.Env.PyDict_New(m)
	a = m.M
	if fo == 0 {
		Au = 0
		BX = Au
		BY = Au
		BZ = Au
		B0 = Au
		goto a3
	}
	arm = m.G1
	bvc = *(*int32)(unsafe.Add(a, uint32(arm)+uint32(_consts[384])))
	bvd = *(*int32)(unsafe.Add(a, uint32(arm)+uint32(_consts[123])))
	bve = m.Env.PyDict_SetItem(m, fo, bvc, bvd)
	a = m.M
	if bve < 0 {
		goto cl
	}
	arn = m.G1
	bvf = *(*int32)(unsafe.Add(a, uint32(arn)+uint32(_consts[96])))
	bvg = *(*int32)(unsafe.Add(a, uint32(arn)+uint32(_consts[123])))
	bvh = m.Env.PyDict_SetItem(m, fo, bvf, bvg)
	a = m.M
	if bvh < 0 {
		goto cl
	}
	vP = m.G1
	bvi = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[400])))
	aro = 0
	bvj = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[91])))
	bvk = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[1])))
	bvl = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[401])))
	hF = Fn9616(m, vP+908512, 2, bvi, aro, bvj, bvk, bvl)
	a = m.M
	if hF == aro {
		goto cl
	}
	bvm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hF)+76)) = fo
	vQ = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < vQ {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = vQ + 1
	if vQ == 1073741823 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = vQ
	if vQ != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
dv:
	ka = Fn9619(m, hF)
	a = m.M
	if ka == 0 {
		GC = 0
		BX = GC
		BY = GC
		BZ = GC
		B0 = hF
		goto a3
	}
	arp = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < arp {
		goto ot
	}
	arq = arp + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = arq
	if arq != 0 {
		goto ot
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
ot:
	bvn = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bvo = m.G16
	bvp = m.G1
	arr = *(*int32)(unsafe.Add(a, uint32(bvp)+uint32(_consts[402])))
	if bvn != bvo {
		goto Bg
	}
	bvq = m.Env.PyDict_SetItem(m, y, arr, ka)
	a = m.M
	ars = bvq
Bh:
	if 0 <= ars {
		goto Bi
	}
	GD = 0
	BX = GD
	BY = ka
	BZ = GD
	B0 = GD
	goto a3
Bg:
	bvr = m.Env.PyObject_SetItem(m, y, arr, ka)
	a = m.M
	ars = bvr
	goto Bh
Bi:
	art = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < art {
		goto ou
	}
	aru = art + -1
	*(*int32)(unsafe.Add(a, uint32(ka))) = aru
	if aru != 0 {
		goto ou
	}
	m.Env.X_Py_Dealloc(m, ka)
	a = m.M
ou:
	fp = m.Env.PyDict_New(m)
	a = m.M
	if fp == 0 {
		vR = 0
		c = aq
		d = b
		e = vR
		f = am
		g = 2031
		h = y
		i = vR
		j = vR
		k = vR
		l = vR
		goto a
	}
	arv = m.G1
	bvs = *(*int32)(unsafe.Add(a, uint32(arv)+uint32(_consts[384])))
	bvt = *(*int32)(unsafe.Add(a, uint32(arv)+uint32(_consts[123])))
	bvu = m.Env.PyDict_SetItem(m, fp, bvs, bvt)
	a = m.M
	if bvu < 0 {
		goto cm
	}
	arw = m.G1
	bvv = *(*int32)(unsafe.Add(a, uint32(arw)+uint32(_consts[96])))
	bvw = *(*int32)(unsafe.Add(a, uint32(arw)+uint32(_consts[126])))
	bvx = m.Env.PyDict_SetItem(m, fp, bvv, bvw)
	a = m.M
	if bvx < 0 {
		goto cm
	}
	vS = m.G1
	bvy = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[403])))
	arx = 0
	bvz = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[91])))
	bvA = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[1])))
	bvB = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[404])))
	kb = Fn9616(m, vS+908528, 1, bvy, arx, bvz, bvA, bvB)
	a = m.M
	if kb == arx {
		goto cm
	}
	bvC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kb)+76)) = fp
	vT = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < vT {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = vT + 1
	if vT == 1073741823 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = vT
	if vT != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bvD = m.G1
	bvE = *(*int32)(unsafe.Add(a, uint32(bvD)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kb
	kc = Fn9612(m, bvE, b+68, -2147483647)
	a = m.M
	ary = *(*int32)(unsafe.Add(a, uint32(kb)))
	if 1073741823 < ary {
		goto ov
	}
	arz = ary + -1
	*(*int32)(unsafe.Add(a, uint32(kb))) = arz
	if arz != 0 {
		goto ov
	}
	m.Env.X_Py_Dealloc(m, kb)
	a = m.M
ov:
	if kc == 0 {
		aOE = 0
		goto gs
	}
	bvF = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bvG = m.G16
	bvH = m.G1
	arA = *(*int32)(unsafe.Add(a, uint32(bvH)+uint32(_consts[405])))
	if bvF != bvG {
		goto Bj
	}
	bvI = m.Env.PyDict_SetItem(m, y, arA, kc)
	a = m.M
	arB = bvI
Bk:
	if 0 <= arB {
		goto Bl
	}
	GE = 0
	aOF = GE
	aOG = kc
	aOH = GE
	aOI = GE
	goto gr
Bj:
	bvJ = m.Env.PyObject_SetItem(m, y, arA, kc)
	a = m.M
	arB = bvJ
	goto Bk
Bl:
	arC = *(*int32)(unsafe.Add(a, uint32(kc)))
	if 1073741823 < arC {
		goto ow
	}
	arD = arC + -1
	*(*int32)(unsafe.Add(a, uint32(kc))) = arD
	if arD != 0 {
		goto ow
	}
	m.Env.X_Py_Dealloc(m, kc)
	a = m.M
ow:
	GF = 0
	bvK = m.G1
	bvL = *(*int32)(unsafe.Add(a, uint32(bvK)+uint32(_consts[380])))
	cP = Fn9617(m, aq, bvL, am, y)
	a = m.M
	if cP == 0 {
		bz = aq
		bA = 0
		bB = am
		bC = vE
		bD = y
		bE = GF
		goto m
	}
	bvM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cP)
	a = m.M
	GG = 1959
	bvN = m.G1
	bvO = *(*int32)(unsafe.Add(a, uint32(bvN)+uint32(_consts[62])))
	kd = Fn9611(m, bvO)
	a = m.M
	if kd == 0 {
		cU = aq
		cV = 0
		cW = am
		cX = GG
		cY = y
		cZ = cP
		c0 = GF
		goto x
	}
	bvP = m.G1
	bvQ = *(*int32)(unsafe.Add(a, uint32(bvP)+uint32(_consts[83])))
	GH = Fn9611(m, bvQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = GH
	if GH == 0 {
		arE = 0
		c = aq
		d = b
		e = arE
		f = am
		g = 1962
		h = y
		i = cP
		j = kd
		k = arE
		l = GF
		goto a
	}
	arF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = arF
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = GH
	arG = m.G1
	bvR = *(*int32)(unsafe.Add(a, uint32(arG)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bvR
	hG = *(*int32)(unsafe.Add(a, uint32(arG)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hG
	if hG != 0 {
		goto Bm
	}
	arO = kd
Bn:
	arP = 0
	c = aq
	d = b
	e = arF
	f = am
	g = GG
	h = y
	i = cP
	j = arO
	k = arP
	l = arP
	goto a
Bo:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	pB = Fn9612(m, vU, b+68, -2147483647)
	a = m.M
	arQ = *(*int32)(unsafe.Add(a, uint32(vU)))
	if 1073741823 < arQ {
		goto ox
	}
	arR = arQ + -1
	*(*int32)(unsafe.Add(a, uint32(vU))) = arR
	if arR != 0 {
		goto ox
	}
	m.Env.X_Py_Dealloc(m, vU)
	a = m.M
ox:
	if pB == 0 {
		BS = aq
		BT = am
		BU = GG
		BV = y
		BW = cP
		goto a4
	}
	arS = 0
	arT = m.G1
	bvS = *(*int32)(unsafe.Add(a, uint32(arT)+uint32(_consts[1])))
	bvT = *(*int32)(unsafe.Add(a, uint32(arT)+uint32(_consts[380])))
	bvU = m.Env.PyDict_SetItem(m, bvS, bvT, pB)
	a = m.M
	if arS <= bvU {
		goto Bp
	}
	GJ = 0
	D = aq
	E = arS
	A = pB
	F = GJ
	G = am
	H = 1964
	I = y
	J = cP
	K = GJ
	L = GJ
	goto c
Bm:
	arH = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < arH {
		goto Bq
	}
	*(*int32)(unsafe.Add(a, uint32(hG))) = arH + 1
Bq:
	vU = m.Env.PyObject_Vectorcall(m, kd, b+68, int32(-2147483647), hG)
	a = m.M
	GI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	arI = *(*int32)(unsafe.Add(a, uint32(GI)))
	if 1073741823 < arI {
		goto oy
	}
	arJ = arI + -1
	*(*int32)(unsafe.Add(a, uint32(GI))) = arJ
	if arJ != 0 {
		goto oy
	}
	m.Env.X_Py_Dealloc(m, GI)
	a = m.M
oy:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	arK = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < arK {
		goto oz
	}
	arL = arK + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = arL
	if arL != 0 {
		goto oz
	}
	m.Env.X_Py_Dealloc(m, hG)
	a = m.M
oz:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	arM = *(*int32)(unsafe.Add(a, uint32(kd)))
	if 1073741823 < arM {
		goto oA
	}
	arN = arM + -1
	*(*int32)(unsafe.Add(a, uint32(kd))) = arN
	if arN != 0 {
		goto oA
	}
	m.Env.X_Py_Dealloc(m, kd)
	a = m.M
oA:
	if vU != 0 {
		goto Bo
	}
	arO = 0
	goto Bn
Bp:
	arU = *(*int32)(unsafe.Add(a, uint32(pB)))
	if 1073741823 < arU {
		goto oB
	}
	arV = arU + -1
	*(*int32)(unsafe.Add(a, uint32(pB))) = arV
	if arV != 0 {
		goto oB
	}
	m.Env.X_Py_Dealloc(m, pB)
	a = m.M
oB:
	arW = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < arW {
		goto oC
	}
	arX = arW + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = arX
	if arX != 0 {
		goto oC
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
oC:
	arY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < arY {
		goto oD
	}
	arZ = arY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = arZ
	if arZ != 0 {
		goto oD
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
oD:
	ar0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar0 {
		goto oE
	}
	ar1 = ar0 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar1
	if ar1 != 0 {
		goto oE
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
oE:
	ar2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ar2 {
		goto oF
	}
	ar3 = ar2 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ar3
	if ar3 != 0 {
		goto oF
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
oF:
	bvV = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bvV
	ar4 = 1
	bu = m.Env.PyTuple_FromArray(m, b+64, ar4)
	a = m.M
	if bu == 0 {
		iI = ar4
		iJ = 2070
		iK = 0
		goto O
	}
	ar5 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ar5 {
		goto Br
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ar5 + 1
Br:
	al = Fn9613(m, bu)
	a = m.M
	if al == 0 {
		pC = 0
		c = bu
		d = b
		e = pC
		f = bu
		g = 2070
		h = pC
		i = pC
		j = pC
		k = pC
		l = pC
		goto a
	}
	ar6 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ar6 {
		goto oG
	}
	ar7 = ar6 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = ar7
	if ar7 != 0 {
		goto oG
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
oG:
	ao = Fn9614(m, al)
	a = m.M
	if ao == 0 {
		pD = 0
		Q = b
		R = pD
		S = pD
		N = bu
		T = 2070
		U = al
		V = pD
		W = pD
		X = pD
		Y = pD
		goto d
	}
	pE = 2070
	GK = m.G1
	ar8 = *(*int32)(unsafe.Add(a, uint32(GK)+uint32(_consts[408])))
	bvW = *(*int32)(unsafe.Add(a, uint32(GK)+uint32(_consts[91])))
	bvX = *(*int32)(unsafe.Add(a, uint32(GK)+uint32(_consts[409])))
	z = Fn9615(m, ao, al, ar8, ar8, bvW, bvX)
	a = m.M
	if z == 0 {
		ar9 = 0
		bz = ao
		bA = ar9
		bB = bu
		bC = pE
		bD = al
		bE = ar9
		goto m
	}
	if al == bu {
		goto Bs
	}
	bvY = m.G1
	bvZ = m.Env.PyDict_SetItemString(m, z, bvY+96495, bu)
	a = m.M
	if !(0 <= bvZ) {
		BS = ao
		BT = bu
		BU = pE
		BV = al
		BW = z
		goto a4
	}
Bs:
	asa = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < asa {
		goto oH
	}
	asb = asa + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = asb
	if asb != 0 {
		goto oH
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
oH:
	hH = m.Env.PyDict_New(m)
	a = m.M
	if hH == 0 {
		aOC = pE
		goto gt
	}
	asc = m.G1
	bv0 = *(*int32)(unsafe.Add(a, uint32(asc)+uint32(_consts[410])))
	bv1 = *(*int32)(unsafe.Add(a, uint32(asc)+uint32(_consts[411])))
	bv2 = m.Env.PyDict_SetItem(m, hH, bv0, bv1)
	a = m.M
	if bv2 < 0 {
		goto gu
	}
	bv3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bv4 = m.G16
	bv5 = m.G1
	asd = *(*int32)(unsafe.Add(a, uint32(bv5)+uint32(_consts[95])))
	if bv3 != bv4 {
		goto Bt
	}
	bv6 = m.Env.PyDict_SetItem(m, z, asd, hH)
	a = m.M
	ase = bv6
Bu:
	if ase < 0 {
		goto gu
	}
	asf = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < asf {
		goto oI
	}
	asg = asf + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = asg
	if asg != 0 {
		goto oI
	}
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
oI:
	ag = m.Env.X_PyDict_NewPresized(m, int32(26))
	a = m.M
	if ag != 0 {
		goto Bv
	}
	vV = 0
	c = ao
	d = b
	e = vV
	f = vV
	g = 2108
	h = al
	i = z
	j = vV
	k = vV
	l = vV
	goto a
Bt:
	bv7 = m.Env.PyObject_SetItem(m, z, asd, hH)
	a = m.M
	ase = bv7
	goto Bu
Bv:
	ash = m.G1
	bv8 = *(*int32)(unsafe.Add(a, uint32(ash)+uint32(_consts[412])))
	bv9 = *(*int32)(unsafe.Add(a, uint32(ash)+uint32(_consts[230])))
	bwa = m.Env.PyDict_SetItem(m, ag, bv8, bv9)
	a = m.M
	if bwa < 0 {
		goto u
	}
	asi = m.G1
	bwb = *(*int32)(unsafe.Add(a, uint32(asi)+uint32(_consts[413])))
	bwc = *(*int32)(unsafe.Add(a, uint32(asi)+uint32(_consts[414])))
	bwd = m.Env.PyDict_SetItem(m, ag, bwb, bwc)
	a = m.M
	if bwd < 0 {
		goto u
	}
	asj = m.G1
	bwe = *(*int32)(unsafe.Add(a, uint32(asj)+uint32(_consts[415])))
	bwf = *(*int32)(unsafe.Add(a, uint32(asj)+uint32(_consts[416])))
	bwg = m.Env.PyDict_SetItem(m, ag, bwe, bwf)
	a = m.M
	if bwg < 0 {
		goto u
	}
	ask = m.G1
	bwh = *(*int32)(unsafe.Add(a, uint32(ask)+uint32(_consts[417])))
	bwi = *(*int32)(unsafe.Add(a, uint32(ask)+uint32(_consts[418])))
	bwj = m.Env.PyDict_SetItem(m, ag, bwh, bwi)
	a = m.M
	if bwj < 0 {
		goto u
	}
	asl = m.G1
	bwk = *(*int32)(unsafe.Add(a, uint32(asl)+uint32(_consts[419])))
	bwl = *(*int32)(unsafe.Add(a, uint32(asl)+uint32(_consts[420])))
	bwm = m.Env.PyDict_SetItem(m, ag, bwk, bwl)
	a = m.M
	if bwm < 0 {
		goto u
	}
	asm = m.G1
	bwn = *(*int32)(unsafe.Add(a, uint32(asm)+uint32(_consts[421])))
	bwo = *(*int32)(unsafe.Add(a, uint32(asm)+uint32(_consts[422])))
	bwp = m.Env.PyDict_SetItem(m, ag, bwn, bwo)
	a = m.M
	if bwp < 0 {
		goto u
	}
	asn = m.G1
	bwq = *(*int32)(unsafe.Add(a, uint32(asn)+uint32(_consts[423])))
	bwr = *(*int32)(unsafe.Add(a, uint32(asn)+uint32(_consts[424])))
	bws = m.Env.PyDict_SetItem(m, ag, bwq, bwr)
	a = m.M
	if bws < 0 {
		goto u
	}
	aso = m.G1
	bwt = *(*int32)(unsafe.Add(a, uint32(aso)+uint32(_consts[425])))
	bwu = *(*int32)(unsafe.Add(a, uint32(aso)+uint32(_consts[426])))
	bwv = m.Env.PyDict_SetItem(m, ag, bwt, bwu)
	a = m.M
	if bwv < 0 {
		goto u
	}
	asp = m.G1
	bww = *(*int32)(unsafe.Add(a, uint32(asp)+uint32(_consts[427])))
	bwx = *(*int32)(unsafe.Add(a, uint32(asp)+uint32(_consts[428])))
	bwy = m.Env.PyDict_SetItem(m, ag, bww, bwx)
	a = m.M
	if bwy < 0 {
		goto u
	}
	asq = m.G1
	bwz = *(*int32)(unsafe.Add(a, uint32(asq)+uint32(_consts[429])))
	bwA = *(*int32)(unsafe.Add(a, uint32(asq)+uint32(_consts[430])))
	bwB = m.Env.PyDict_SetItem(m, ag, bwz, bwA)
	a = m.M
	if bwB < 0 {
		goto u
	}
	asr = m.G1
	bwC = *(*int32)(unsafe.Add(a, uint32(asr)+uint32(_consts[431])))
	bwD = *(*int32)(unsafe.Add(a, uint32(asr)+uint32(_consts[432])))
	bwE = m.Env.PyDict_SetItem(m, ag, bwC, bwD)
	a = m.M
	if bwE < 0 {
		goto u
	}
	ass = m.G1
	bwF = *(*int32)(unsafe.Add(a, uint32(ass)+uint32(_consts[433])))
	bwG = *(*int32)(unsafe.Add(a, uint32(ass)+uint32(_consts[434])))
	bwH = m.Env.PyDict_SetItem(m, ag, bwF, bwG)
	a = m.M
	if bwH < 0 {
		goto u
	}
	GL = 0
	ast = m.G1
	bwI = *(*int32)(unsafe.Add(a, uint32(ast)+uint32(_consts[435])))
	bwJ = *(*int32)(unsafe.Add(a, uint32(ast)+uint32(_consts[436])))
	bwK = m.Env.PyDict_SetItem(m, ag, bwI, bwJ)
	a = m.M
	if !(GL <= bwK) {
		aOz = 0
		aOA = GL
		goto gv
	}
	pF = m.Env.PyFloat_FromDouble(m, float64(0.125))
	a = m.M
	if pF == 0 {
		cc = 2121
		cd = GL
		goto r
	}
	asu = 0
	bwL = m.G1
	bwM = *(*int32)(unsafe.Add(a, uint32(bwL)+uint32(_consts[437])))
	bwN = m.Env.PyDict_SetItem(m, ag, bwM, pF)
	a = m.M
	if bwN < asu {
		f1 = pF
		f2 = asu
		goto J
	}
	asv = *(*int32)(unsafe.Add(a, uint32(pF)))
	if 1073741823 < asv {
		goto oJ
	}
	asw = asv + -1
	*(*int32)(unsafe.Add(a, uint32(pF))) = asw
	if asw != 0 {
		goto oJ
	}
	m.Env.X_Py_Dealloc(m, pF)
	a = m.M
oJ:
	pG = m.Env.PyFloat_FromDouble(m, float64(125))
	a = m.M
	if pG == 0 {
		cc = 2122
		cd = 0
		goto r
	}
	asx = 0
	bwO = m.G1
	bwP = *(*int32)(unsafe.Add(a, uint32(bwO)+uint32(_consts[438])))
	bwQ = m.Env.PyDict_SetItem(m, ag, bwP, pG)
	a = m.M
	if bwQ < asx {
		f1 = pG
		f2 = asx
		goto J
	}
	asy = *(*int32)(unsafe.Add(a, uint32(pG)))
	if 1073741823 < asy {
		goto oK
	}
	asz = asy + -1
	*(*int32)(unsafe.Add(a, uint32(pG))) = asz
	if asz != 0 {
		goto oK
	}
	m.Env.X_Py_Dealloc(m, pG)
	a = m.M
oK:
	pH = m.Env.PyFloat_FromDouble(m, float64(125000))
	a = m.M
	if pH == 0 {
		cc = 2123
		cd = 0
		goto r
	}
	asA = 0
	bwR = m.G1
	bwS = *(*int32)(unsafe.Add(a, uint32(bwR)+uint32(_consts[439])))
	bwT = m.Env.PyDict_SetItem(m, ag, bwS, pH)
	a = m.M
	if bwT < asA {
		f1 = pH
		f2 = asA
		goto J
	}
	asB = *(*int32)(unsafe.Add(a, uint32(pH)))
	if 1073741823 < asB {
		goto oL
	}
	asC = asB + -1
	*(*int32)(unsafe.Add(a, uint32(pH))) = asC
	if asC != 0 {
		goto oL
	}
	m.Env.X_Py_Dealloc(m, pH)
	a = m.M
oL:
	pI = m.Env.PyFloat_FromDouble(m, float64(1.25e+08))
	a = m.M
	if pI == 0 {
		cc = 2124
		cd = 0
		goto r
	}
	asD = 0
	bwU = m.G1
	bwV = *(*int32)(unsafe.Add(a, uint32(bwU)+uint32(_consts[440])))
	bwW = m.Env.PyDict_SetItem(m, ag, bwV, pI)
	a = m.M
	if bwW < asD {
		f1 = pI
		f2 = asD
		goto J
	}
	asE = *(*int32)(unsafe.Add(a, uint32(pI)))
	if 1073741823 < asE {
		goto oM
	}
	asF = asE + -1
	*(*int32)(unsafe.Add(a, uint32(pI))) = asF
	if asF != 0 {
		goto oM
	}
	m.Env.X_Py_Dealloc(m, pI)
	a = m.M
oM:
	asG = m.G1
	bwX = *(*int32)(unsafe.Add(a, uint32(asG)+uint32(_consts[420])))
	bwY = *(*int32)(unsafe.Add(a, uint32(asG)+uint32(_consts[242])))
	pJ = Fn9620(m, bwX, bwY)
	a = m.M
	if pJ == 0 {
		cc = 2125
		cd = 0
		goto r
	}
	asH = 0
	bwZ = m.G1
	bw0 = *(*int32)(unsafe.Add(a, uint32(bwZ)+uint32(_consts[441])))
	bw1 = m.Env.PyDict_SetItem(m, ag, bw0, pJ)
	a = m.M
	if bw1 < asH {
		f1 = pJ
		f2 = asH
		goto J
	}
	asI = *(*int32)(unsafe.Add(a, uint32(pJ)))
	if 1073741823 < asI {
		goto oN
	}
	asJ = asI + -1
	*(*int32)(unsafe.Add(a, uint32(pJ))) = asJ
	if asJ != 0 {
		goto oN
	}
	m.Env.X_Py_Dealloc(m, pJ)
	a = m.M
oN:
	asK = m.G1
	bw2 = *(*int32)(unsafe.Add(a, uint32(asK)+uint32(_consts[422])))
	bw3 = *(*int32)(unsafe.Add(a, uint32(asK)+uint32(_consts[242])))
	pK = Fn9620(m, bw2, bw3)
	a = m.M
	if pK == 0 {
		cc = 2126
		cd = 0
		goto r
	}
	asL = 0
	bw4 = m.G1
	bw5 = *(*int32)(unsafe.Add(a, uint32(bw4)+uint32(_consts[442])))
	bw6 = m.Env.PyDict_SetItem(m, ag, bw5, pK)
	a = m.M
	if bw6 < asL {
		f1 = pK
		f2 = asL
		goto J
	}
	asM = *(*int32)(unsafe.Add(a, uint32(pK)))
	if 1073741823 < asM {
		goto oO
	}
	asN = asM + -1
	*(*int32)(unsafe.Add(a, uint32(pK))) = asN
	if asN != 0 {
		goto oO
	}
	m.Env.X_Py_Dealloc(m, pK)
	a = m.M
oO:
	asO = m.G1
	bw7 = *(*int32)(unsafe.Add(a, uint32(asO)+uint32(_consts[424])))
	bw8 = *(*int32)(unsafe.Add(a, uint32(asO)+uint32(_consts[242])))
	pL = Fn9620(m, bw7, bw8)
	a = m.M
	if pL == 0 {
		cc = 2127
		cd = 0
		goto r
	}
	asP = 0
	bw9 = m.G1
	bxa = *(*int32)(unsafe.Add(a, uint32(bw9)+uint32(_consts[443])))
	bxb = m.Env.PyDict_SetItem(m, ag, bxa, pL)
	a = m.M
	if bxb < asP {
		f1 = pL
		f2 = asP
		goto J
	}
	asQ = *(*int32)(unsafe.Add(a, uint32(pL)))
	if 1073741823 < asQ {
		goto oP
	}
	asR = asQ + -1
	*(*int32)(unsafe.Add(a, uint32(pL))) = asR
	if asR != 0 {
		goto oP
	}
	m.Env.X_Py_Dealloc(m, pL)
	a = m.M
oP:
	pM = m.Env.PyFloat_FromDouble(m, float64(128))
	a = m.M
	if pM == 0 {
		cc = 2128
		cd = 0
		goto r
	}
	asS = 0
	bxc = m.G1
	bxd = *(*int32)(unsafe.Add(a, uint32(bxc)+uint32(_consts[444])))
	bxe = m.Env.PyDict_SetItem(m, ag, bxd, pM)
	a = m.M
	if bxe < asS {
		f1 = pM
		f2 = asS
		goto J
	}
	asT = *(*int32)(unsafe.Add(a, uint32(pM)))
	if 1073741823 < asT {
		goto oQ
	}
	asU = asT + -1
	*(*int32)(unsafe.Add(a, uint32(pM))) = asU
	if asU != 0 {
		goto oQ
	}
	m.Env.X_Py_Dealloc(m, pM)
	a = m.M
oQ:
	pN = m.Env.PyFloat_FromDouble(m, float64(131072))
	a = m.M
	if pN == 0 {
		cc = 2129
		cd = 0
		goto r
	}
	asV = 0
	bxf = m.G1
	bxg = *(*int32)(unsafe.Add(a, uint32(bxf)+uint32(_consts[445])))
	bxh = m.Env.PyDict_SetItem(m, ag, bxg, pN)
	a = m.M
	if bxh < asV {
		f1 = pN
		f2 = asV
		goto J
	}
	asW = *(*int32)(unsafe.Add(a, uint32(pN)))
	if 1073741823 < asW {
		goto oR
	}
	asX = asW + -1
	*(*int32)(unsafe.Add(a, uint32(pN))) = asX
	if asX != 0 {
		goto oR
	}
	m.Env.X_Py_Dealloc(m, pN)
	a = m.M
oR:
	pO = m.Env.PyFloat_FromDouble(m, float64(1.34217728e+08))
	a = m.M
	if pO == 0 {
		cc = 2130
		cd = 0
		goto r
	}
	bxi = m.G1
	bxj = *(*int32)(unsafe.Add(a, uint32(bxi)+uint32(_consts[446])))
	bxk = m.Env.PyDict_SetItem(m, ag, bxj, pO)
	a = m.M
	if bxk < 0 {
		BQ = pO
		goto a5
	}
	asY = *(*int32)(unsafe.Add(a, uint32(pO)))
	if 1073741823 < asY {
		goto oS
	}
	asZ = asY + -1
	*(*int32)(unsafe.Add(a, uint32(pO))) = asZ
	if asZ != 0 {
		goto oS
	}
	m.Env.X_Py_Dealloc(m, pO)
	a = m.M
oS:
	as0 = m.G1
	bxl = *(*int32)(unsafe.Add(a, uint32(as0)+uint32(_consts[432])))
	bxm = *(*int32)(unsafe.Add(a, uint32(as0)+uint32(_consts[242])))
	pP = Fn9620(m, bxl, bxm)
	a = m.M
	if pP == 0 {
		cc = 2131
		cd = 0
		goto r
	}
	bxn = m.G1
	bxo = *(*int32)(unsafe.Add(a, uint32(bxn)+uint32(_consts[447])))
	bxp = m.Env.PyDict_SetItem(m, ag, bxo, pP)
	a = m.M
	if bxp < 0 {
		BQ = pP
		goto a5
	}
	as1 = *(*int32)(unsafe.Add(a, uint32(pP)))
	if 1073741823 < as1 {
		goto oT
	}
	as2 = as1 + -1
	*(*int32)(unsafe.Add(a, uint32(pP))) = as2
	if as2 != 0 {
		goto oT
	}
	m.Env.X_Py_Dealloc(m, pP)
	a = m.M
oT:
	as3 = m.G1
	bxq = *(*int32)(unsafe.Add(a, uint32(as3)+uint32(_consts[434])))
	bxr = *(*int32)(unsafe.Add(a, uint32(as3)+uint32(_consts[242])))
	pQ = Fn9620(m, bxq, bxr)
	a = m.M
	if pQ == 0 {
		cc = 2132
		cd = 0
		goto r
	}
	bxs = m.G1
	bxt = *(*int32)(unsafe.Add(a, uint32(bxs)+uint32(_consts[448])))
	bxu = m.Env.PyDict_SetItem(m, ag, bxt, pQ)
	a = m.M
	if bxu < 0 {
		BQ = pQ
		goto a5
	}
	as4 = *(*int32)(unsafe.Add(a, uint32(pQ)))
	if 1073741823 < as4 {
		goto oU
	}
	as5 = as4 + -1
	*(*int32)(unsafe.Add(a, uint32(pQ))) = as5
	if as5 != 0 {
		goto oU
	}
	m.Env.X_Py_Dealloc(m, pQ)
	a = m.M
oU:
	as6 = m.G1
	bxv = *(*int32)(unsafe.Add(a, uint32(as6)+uint32(_consts[436])))
	bxw = *(*int32)(unsafe.Add(a, uint32(as6)+uint32(_consts[242])))
	pR = Fn9620(m, bxv, bxw)
	a = m.M
	if pR == 0 {
		cc = 2133
		cd = 0
		goto r
	}
	bxx = m.G1
	bxy = *(*int32)(unsafe.Add(a, uint32(bxx)+uint32(_consts[449])))
	bxz = m.Env.PyDict_SetItem(m, ag, bxy, pR)
	a = m.M
	if bxz < 0 {
		BQ = pR
		goto a5
	}
	as7 = *(*int32)(unsafe.Add(a, uint32(pR)))
	if 1073741823 < as7 {
		goto oV
	}
	as8 = as7 + -1
	*(*int32)(unsafe.Add(a, uint32(pR))) = as8
	if as8 != 0 {
		goto oV
	}
	m.Env.X_Py_Dealloc(m, pR)
	a = m.M
oV:
	bxA = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bxB = m.G16
	bxC = m.G1
	as9 = *(*int32)(unsafe.Add(a, uint32(bxC)+uint32(_consts[410])))
	if bxA != bxB {
		goto Bw
	}
	bxD = m.Env.PyDict_SetItem(m, z, as9, ag)
	a = m.M
	ata = bxD
Bx:
	atb = 0
	if atb <= ata {
		goto By
	}
	cc = 2107
	cd = atb
	goto r
Bw:
	bxE = m.Env.PyObject_SetItem(m, z, as9, ag)
	a = m.M
	ata = bxE
	goto Bx
By:
	atc = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < atc {
		goto oW
	}
	atd = atc + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = atd
	if atd != 0 {
		goto oW
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
oW:
	bxF = m.G1
	bxG = *(*int32)(unsafe.Add(a, uint32(bxF)+uint32(_consts[410])))
	ate = m.Env.PyObject_GetItem(m, z, bxG)
	a = m.M
	if ate != 0 {
		hI = ate
		goto oX
	}
	bxH = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	bxI = *(*int32)(unsafe.Add(a, uint32(bxH)+uint32(_consts[410])))
	atf = Fn9611(m, bxI)
	a = m.M
	if atf != 0 {
		hI = atf
		goto oX
	}
	aOC = 2135
	goto gt
oX:
	bxJ = m.G1
	atg = *(*int32)(unsafe.Add(a, uint32(bxJ)+uint32(_consts[450])))
	bxK = *(*int32)(unsafe.Add(a, uint32(hI)+4))
	ath = *(*int32)(unsafe.Add(a, uint32(bxK)+72))
	if ath == 0 {
		goto Bz
	}
	bxL = m.T0[ath].(func(*base.Module, int32, int32) int32)(m, hI, atg)
	a = m.M
	ke = bxL
BA:
	if ke != 0 {
		goto BB
	}
	ati = 0
	cU = ao
	cV = hI
	cW = ati
	cX = 2135
	cY = al
	cZ = z
	c0 = ati
	goto x
Bz:
	bxM = m.Env.PyObject_GetAttr(m, hI, atg)
	a = m.M
	ke = bxM
	goto BA
BB:
	atj = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < atj {
		goto oY
	}
	atk = atj + -1
	*(*int32)(unsafe.Add(a, uint32(hI))) = atk
	if atk != 0 {
		goto oY
	}
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
oY:
	GM = 0
	kf = m.Env.PyDict_New(m)
	a = m.M
	if kf == GM {
		hJ = GM
		goto R
	}
	GN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = GN
	bxN = m.G1
	bxO = *(*int32)(unsafe.Add(a, uint32(bxN)+uint32(_consts[410])))
	GO = m.Env.PyObject_GetItem(m, z, bxO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = GO
	if GO != 0 {
		vW = GO
		goto BC
	}
	bxP = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	bxQ = *(*int32)(unsafe.Add(a, uint32(bxP)+uint32(_consts[410])))
	GP = Fn9611(m, bxQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = GP
	if GP == 0 {
		hJ = GN
		goto R
	}
	vW = GP
BC:
	bxR = m.G1
	bxS = *(*int32)(unsafe.Add(a, uint32(bxR)+uint32(_consts[451])))
	atl = Fn9621(m, vW, bxS, b+48, b+44)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = atl
	if atl == 0 {
		hJ = GN
		goto R
	}
	atm = *(*int32)(unsafe.Add(a, uint32(vW)))
	if 1073741823 < atm {
		goto oZ
	}
	atn = atm + -1
	*(*int32)(unsafe.Add(a, uint32(vW))) = atn
	if atn != 0 {
		goto oZ
	}
	m.Env.X_Py_Dealloc(m, vW)
	a = m.M
oZ:
	GQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = GQ
	Fn9598(m, GQ)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = GQ
	bxT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bxU = *(*int32)(unsafe.Add(a, uint32(b)+48))
o0:
	bxV = Fn9622(m, fq, bxU, b+60, b+52, b+56, bxT)
	a = m.M
	switch bxV + 1 {
	case 0:
		hJ = fq
		goto R
	case 1:
		goto BD
	default:
	}
	pS = m.G1
	bxW = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[13])))
	bxX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[13]))) = bxX
	Fn9598(m, bxW)
	a = m.M
	bxY = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[14])))
	bxZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[14]))) = bxZ
	GR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = GR
	Fn9598(m, bxY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = GR
	bx0 = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[13])))
	bx1 = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[452])))
	ato = m.Env.PySequence_Contains(m, bx0, bx1)
	a = m.M
	if ato < GR {
		hJ = fq
		goto R
	}
	if ato != 0 {
		goto o0
	}
	bx2 = m.G1
	Av = *(*int32)(unsafe.Add(a, uint32(bx2)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Av
	atp = *(*int32)(unsafe.Add(a, uint32(Av)))
	if 1073741823 < atp {
		atq = Av
		goto BE
	}
	*(*int32)(unsafe.Add(a, uint32(Av))) = atp + 1
	bx3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	atq = bx3
BE:
	Aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Aw
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = atq
	bx4 = m.G1
	bx5 = *(*int32)(unsafe.Add(a, uint32(bx4)+uint32(_consts[453])))
	pT = m.Env.PyObject_VectorcallMethod(m, bx5, b+64, int32(-2147483647), Aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pT
	bx6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9598(m, bx6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Aw
	if pT == Aw {
		hJ = fq
		goto R
	}
	GS = 0
	atr = Fn9623(m, pT, GS, GS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = atr
	if atr == GS {
		hJ = fq
		goto R
	}
	ats = *(*int32)(unsafe.Add(a, uint32(pT)))
	if 1073741823 < ats {
		goto o1
	}
	att = ats + -1
	*(*int32)(unsafe.Add(a, uint32(pT))) = att
	if att != 0 {
		goto o1
	}
	m.Env.X_Py_Dealloc(m, pT)
	a = m.M
o1:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	bx7 = m.G1
	bx8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bx9 = *(*int32)(unsafe.Add(a, uint32(bx7)+uint32(_consts[14])))
	bya = m.Env.PyDict_SetItem(m, kf, bx8, bx9)
	a = m.M
	if bya != 0 {
		hJ = fq
		goto R
	}
	GT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	atu = *(*int32)(unsafe.Add(a, uint32(GT)))
	if 1073741823 < atu {
		goto o2
	}
	atv = atu + -1
	*(*int32)(unsafe.Add(a, uint32(GT))) = atv
	if atv != 0 {
		goto o2
	}
	m.Env.X_Py_Dealloc(m, GT)
	a = m.M
o2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	goto o0
BF:
	atD = *(*int32)(unsafe.Add(a, uint32(Ay)))
	if 1073741823 < atD {
		goto o3
	}
	atE = atD + -1
	*(*int32)(unsafe.Add(a, uint32(Ay))) = atE
	if atE != 0 {
		goto o3
	}
	m.Env.X_Py_Dealloc(m, Ay)
	a = m.M
o3:
	byf = *(*int32)(unsafe.Add(a, uint32(z)+4))
	byg = m.G16
	atF = m.G1
	atG = *(*int32)(unsafe.Add(a, uint32(atF)+uint32(_consts[454])))
	atH = *(*int32)(unsafe.Add(a, uint32(atF)+uint32(_consts[455])))
	if byf != byg {
		goto BG
	}
	byh = m.Env.PyDict_SetItem(m, z, atH, atG)
	a = m.M
	atI = byh
BH:
	AA = 0
	if AA <= atI {
		goto BI
	}
	lR = 2137
	lS = AA
	goto U
R:
	Az = m.G1
	byd = *(*int32)(unsafe.Add(a, uint32(Az)+uint32(_consts[13])))
	Fn9598(m, byd)
	a = m.M
	atC = 0
	*(*int32)(unsafe.Add(a, uint32(Az)+uint32(_consts[13]))) = atC
	bye = *(*int32)(unsafe.Add(a, uint32(Az)+uint32(_consts[14])))
	Fn9598(m, bye)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Az)+uint32(_consts[14]))) = atC
	Cl = ao
	Cm = kf
	Cn = 2135
	Co = al
	Cp = z
	Cq = hJ
	Cr = GM
	Cs = ke
	goto aU
BD:
	atw = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < atw {
		goto o4
	}
	atx = atw + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = atx
	if atx != 0 {
		goto o4
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
o4:
	Ax = m.G1
	byb = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[13])))
	Fn9598(m, byb)
	a = m.M
	GU = 0
	*(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[13]))) = GU
	byc = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[14])))
	Fn9598(m, byc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[14]))) = GU
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = GU
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kf
	Ay = Fn9612(m, ke, b+68, -2147483647)
	a = m.M
	aty = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < aty {
		goto o5
	}
	atz = aty + -1
	*(*int32)(unsafe.Add(a, uint32(kf))) = atz
	if atz != 0 {
		goto o5
	}
	m.Env.X_Py_Dealloc(m, kf)
	a = m.M
o5:
	atA = *(*int32)(unsafe.Add(a, uint32(ke)))
	if 1073741823 < atA {
		goto o6
	}
	atB = atA + -1
	*(*int32)(unsafe.Add(a, uint32(ke))) = atB
	if atB != 0 {
		goto o6
	}
	m.Env.X_Py_Dealloc(m, ke)
	a = m.M
o6:
	if Ay != 0 {
		goto BF
	}
	lR = 2135
	lS = 0
	goto U
BG:
	byi = m.Env.PyObject_SetItem(m, z, atH, atG)
	a = m.M
	atI = byi
	goto BH
BI:
	byj = m.G1
	byk = *(*int32)(unsafe.Add(a, uint32(byj)+uint32(_consts[18])))
	hK = Fn9611(m, byk)
	a = m.M
	if hK == 0 {
		lR = 2138
		lS = AA
		goto U
	}
	byl = m.G1
	atJ = *(*int32)(unsafe.Add(a, uint32(byl)+uint32(_consts[456])))
	bym = *(*int32)(unsafe.Add(a, uint32(hK)+4))
	atK = *(*int32)(unsafe.Add(a, uint32(bym)+72))
	if atK == 0 {
		goto BJ
	}
	byn = m.T0[atK].(func(*base.Module, int32, int32) int32)(m, hK, atJ)
	a = m.M
	hL = byn
BK:
	if hL != 0 {
		goto BL
	}
	atL = 0
	Cl = ao
	Cm = hK
	Cn = 2138
	Co = al
	Cp = z
	Cq = atL
	Cr = AA
	Cs = atL
	goto aU
BJ:
	byo = m.Env.PyObject_GetAttr(m, hK, atJ)
	a = m.M
	hL = byo
	goto BK
BL:
	atM = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < atM {
		goto o7
	}
	atN = atM + -1
	*(*int32)(unsafe.Add(a, uint32(hK))) = atN
	if atN != 0 {
		goto o7
	}
	m.Env.X_Py_Dealloc(m, hK)
	a = m.M
o7:
	byp = m.G1
	byq = *(*int32)(unsafe.Add(a, uint32(byp)+uint32(_consts[455])))
	atO = m.Env.PyObject_GetItem(m, z, byq)
	a = m.M
	if atO != 0 {
		pU = atO
		goto o8
	}
	byr = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	bys = *(*int32)(unsafe.Add(a, uint32(byr)+uint32(_consts[455])))
	atP = Fn9611(m, bys)
	a = m.M
	if atP != 0 {
		pU = atP
		goto o8
	}
	AC = 0
	AD = hL
	AE = 2138
dx:
	auy = 0
	aV = ao
	aW = AC
	aX = AD
	aY = auy
	aZ = AE
	a0 = al
	a1 = z
	a2 = auy
	goto i
BM:
	auz = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < auz {
		goto o9
	}
	auA = auz + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = auA
	if auA != 0 {
		goto o9
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
o9:
	fr = m.Env.PyDict_New(m)
	a = m.M
	if fr != 0 {
		goto BN
	}
	lR = 2213
	lS = 0
	goto U
o8:
	byt = m.G1
	byu = *(*int32)(unsafe.Add(a, uint32(byt)+uint32(_consts[18])))
	hM = Fn9611(m, byu)
	a = m.M
	if hM == 0 {
		aOs = 2138
		aOt = 0
		goto gx
	}
	byv = m.G1
	atQ = *(*int32)(unsafe.Add(a, uint32(byv)+uint32(_consts[457])))
	byw = *(*int32)(unsafe.Add(a, uint32(hM)+4))
	atR = *(*int32)(unsafe.Add(a, uint32(byw)+72))
	if atR == 0 {
		goto BO
	}
	byx = m.T0[atR].(func(*base.Module, int32, int32) int32)(m, hM, atQ)
	a = m.M
	GV = byx
BP:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = GV
	if GV != 0 {
		goto BQ
	}
	aOs = 2138
	aOt = hM
	goto gx
BO:
	byy = m.Env.PyObject_GetAttr(m, hM, atQ)
	a = m.M
	GV = byy
	goto BP
BQ:
	atS = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < atS {
		goto pa
	}
	atT = atS + -1
	*(*int32)(unsafe.Add(a, uint32(hM))) = atT
	if atT != 0 {
		goto pa
	}
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
pa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	byz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = byz
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pU
	kg = Fn9612(m, hL, b+68, -2147483646)
	a = m.M
	atU = *(*int32)(unsafe.Add(a, uint32(pU)))
	if 1073741823 < atU {
		goto pb
	}
	atV = atU + -1
	*(*int32)(unsafe.Add(a, uint32(pU))) = atV
	if atV != 0 {
		goto pb
	}
	m.Env.X_Py_Dealloc(m, pU)
	a = m.M
pb:
	GW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	atW = *(*int32)(unsafe.Add(a, uint32(GW)))
	if 1073741823 < atW {
		goto pc
	}
	atX = atW + -1
	*(*int32)(unsafe.Add(a, uint32(GW))) = atX
	if atX != 0 {
		goto pc
	}
	m.Env.X_Py_Dealloc(m, GW)
	a = m.M
pc:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	atY = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < atY {
		goto pd
	}
	atZ = atY + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = atZ
	if atZ != 0 {
		goto pd
	}
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
pd:
	if kg == 0 {
		at0 = 0
		aOu = 2138
		aOv = at0
		aOw = at0
		goto gw
	}
	byA = *(*int32)(unsafe.Add(a, uint32(z)+4))
	byB = m.G16
	byC = m.G1
	at1 = *(*int32)(unsafe.Add(a, uint32(byC)+uint32(_consts[458])))
	if byA != byB {
		goto BR
	}
	byD = m.Env.PyDict_SetItem(m, z, at1, kg)
	a = m.M
	at2 = byD
BS:
	if 0 <= at2 {
		goto BT
	}
	AB = 0
	c2 = ao
	c3 = b
	c4 = AB
	c5 = kg
	c6 = 2138
	c7 = al
	c8 = z
	c9 = AB
	da = AB
	db = AB
	goto E
BR:
	byE = m.Env.PyObject_SetItem(m, z, at1, kg)
	a = m.M
	at2 = byE
	goto BS
BT:
	at3 = *(*int32)(unsafe.Add(a, uint32(kg)))
	if 1073741823 < at3 {
		goto pe
	}
	at4 = at3 + -1
	*(*int32)(unsafe.Add(a, uint32(kg))) = at4
	if at4 != 0 {
		goto pe
	}
	m.Env.X_Py_Dealloc(m, kg)
	a = m.M
pe:
	dI = m.Env.PyDict_New(m)
	a = m.M
	if dI == 0 {
		lR = 2140
		lS = 0
		goto U
	}
	at5 = m.G1
	byF = *(*int32)(unsafe.Add(a, uint32(at5)+uint32(_consts[192])))
	byG = *(*int32)(unsafe.Add(a, uint32(at5)+uint32(_consts[193])))
	byH = m.Env.PyDict_SetItem(m, dI, byF, byG)
	a = m.M
	if byH < 0 {
		goto a6
	}
	at6 = m.G1
	byI = *(*int32)(unsafe.Add(a, uint32(at6)+uint32(_consts[194])))
	byJ = *(*int32)(unsafe.Add(a, uint32(at6)+uint32(_consts[74])))
	byK = m.Env.PyDict_SetItem(m, dI, byI, byJ)
	a = m.M
	if byK < 0 {
		goto a6
	}
	at7 = m.G1
	byL = *(*int32)(unsafe.Add(a, uint32(at7)+uint32(_consts[96])))
	byM = *(*int32)(unsafe.Add(a, uint32(at7)+uint32(_consts[195])))
	byN = m.Env.PyDict_SetItem(m, dI, byL, byM)
	a = m.M
	if byN < 0 {
		goto a6
	}
	vX = m.G1
	byO = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[459])))
	at8 = 0
	byP = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[91])))
	byQ = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[1])))
	byR = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[460])))
	hN = Fn9616(m, vX+908544, 2, byO, at8, byP, byQ, byR)
	a = m.M
	if hN == at8 {
		goto a6
	}
	byS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hN)+76)) = dI
	vY = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < vY {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = vY + 1
	if vY == 1073741823 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = vY
	if vY != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
dy:
	kh = Fn9619(m, hN)
	a = m.M
	if kh == 0 {
		AC = 0
		AD = hN
		AE = 2140
		goto dx
	}
	at9 = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < at9 {
		goto pf
	}
	aua = at9 + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = aua
	if aua != 0 {
		goto pf
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
pf:
	byT = *(*int32)(unsafe.Add(a, uint32(z)+4))
	byU = m.G16
	byV = m.G1
	aub = *(*int32)(unsafe.Add(a, uint32(byV)+uint32(_consts[198])))
	if byT != byU {
		goto BU
	}
	byW = m.Env.PyDict_SetItem(m, z, aub, kh)
	a = m.M
	auc = byW
BV:
	aud = 0
	if aud <= auc {
		goto BW
	}
	GX = 0
	c2 = ao
	c3 = b
	c4 = GX
	c5 = kh
	c6 = 2140
	c7 = al
	c8 = z
	c9 = GX
	da = aud
	db = GX
	goto E
BU:
	byX = m.Env.PyObject_SetItem(m, z, aub, kh)
	a = m.M
	auc = byX
	goto BV
BW:
	aue = *(*int32)(unsafe.Add(a, uint32(kh)))
	if 1073741823 < aue {
		goto pg
	}
	auf = aue + -1
	*(*int32)(unsafe.Add(a, uint32(kh))) = auf
	if auf != 0 {
		goto pg
	}
	m.Env.X_Py_Dealloc(m, kh)
	a = m.M
pg:
	dJ = m.Env.PyDict_New(m)
	a = m.M
	if dJ == 0 {
		lR = 2157
		lS = 0
		goto U
	}
	aug = m.G1
	byY = *(*int32)(unsafe.Add(a, uint32(aug)+uint32(_consts[389])))
	byZ = *(*int32)(unsafe.Add(a, uint32(aug)+uint32(_consts[205])))
	by0 = m.Env.PyDict_SetItem(m, dJ, byY, byZ)
	a = m.M
	if by0 < 0 {
		goto a7
	}
	auh = m.G1
	by1 = *(*int32)(unsafe.Add(a, uint32(auh)+uint32(_consts[252])))
	by2 = *(*int32)(unsafe.Add(a, uint32(auh)+uint32(_consts[253])))
	by3 = m.Env.PyDict_SetItem(m, dJ, by1, by2)
	a = m.M
	if by3 < 0 {
		goto a7
	}
	aui = m.G1
	by4 = *(*int32)(unsafe.Add(a, uint32(aui)+uint32(_consts[96])))
	by5 = *(*int32)(unsafe.Add(a, uint32(aui)+uint32(_consts[408])))
	by6 = m.Env.PyDict_SetItem(m, dJ, by4, by5)
	a = m.M
	if by6 < 0 {
		goto a7
	}
	vZ = m.G1
	by7 = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[461])))
	auj = 0
	by8 = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[91])))
	by9 = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[1])))
	bza = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[462])))
	hO = Fn9616(m, vZ+908560, 2, by7, auj, by8, by9, bza)
	a = m.M
	if hO == auj {
		goto a7
	}
	bzb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hO)+76)) = dJ
	v0 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < v0 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = v0 + 1
	if v0 == 1073741823 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = v0
	if v0 != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
dz:
	ki = Fn9619(m, hO)
	a = m.M
	if ki == 0 {
		AC = 0
		AD = hO
		AE = 2157
		goto dx
	}
	auk = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < auk {
		goto ph
	}
	aul = auk + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = aul
	if aul != 0 {
		goto ph
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
ph:
	bzc = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bzd = m.G16
	bze = m.G1
	aum = *(*int32)(unsafe.Add(a, uint32(bze)+uint32(_consts[463])))
	if bzc != bzd {
		goto BX
	}
	bzf = m.Env.PyDict_SetItem(m, z, aum, ki)
	a = m.M
	aun = bzf
BY:
	auo = 0
	if auo <= aun {
		goto BZ
	}
	GY = 0
	c2 = ao
	c3 = b
	c4 = GY
	c5 = ki
	c6 = 2157
	c7 = al
	c8 = z
	c9 = GY
	da = auo
	db = GY
	goto E
BX:
	bzg = m.Env.PyObject_SetItem(m, z, aum, ki)
	a = m.M
	aun = bzg
	goto BY
BZ:
	aup = *(*int32)(unsafe.Add(a, uint32(ki)))
	if 1073741823 < aup {
		goto pi
	}
	auq = aup + -1
	*(*int32)(unsafe.Add(a, uint32(ki))) = auq
	if auq != 0 {
		goto pi
	}
	m.Env.X_Py_Dealloc(m, ki)
	a = m.M
pi:
	dK = m.Env.PyDict_New(m)
	a = m.M
	if dK == 0 {
		lR = 2182
		lS = 0
		goto U
	}
	aur = m.G1
	bzh = *(*int32)(unsafe.Add(a, uint32(aur)+uint32(_consts[32])))
	bzi = *(*int32)(unsafe.Add(a, uint32(aur)+uint32(_consts[94])))
	bzj = m.Env.PyDict_SetItem(m, dK, bzh, bzi)
	a = m.M
	if bzj < 0 {
		goto a8
	}
	aus = m.G1
	bzk = *(*int32)(unsafe.Add(a, uint32(aus)+uint32(_consts[464])))
	bzl = *(*int32)(unsafe.Add(a, uint32(aus)+uint32(_consts[123])))
	bzm = m.Env.PyDict_SetItem(m, dK, bzk, bzl)
	a = m.M
	if bzm < 0 {
		goto a8
	}
	aut = m.G1
	bzn = *(*int32)(unsafe.Add(a, uint32(aut)+uint32(_consts[96])))
	bzo = *(*int32)(unsafe.Add(a, uint32(aut)+uint32(_consts[123])))
	bzp = m.Env.PyDict_SetItem(m, dK, bzn, bzo)
	a = m.M
	if bzp < 0 {
		goto a8
	}
	v1 = m.G1
	GZ = 0
	bzq = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[465])))
	bzr = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[91])))
	bzs = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[1])))
	bzt = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[466])))
	dL = Fn9616(m, v1+908576, GZ, bzq, GZ, bzr, bzs, bzt)
	a = m.M
	if dL == GZ {
		goto a8
	}
	bzu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dL)
	a = m.M
	bzv = m.G1
	G2 = *(*int32)(unsafe.Add(a, uint32(bzv)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(dL)+64)) = G2
	auu = *(*int32)(unsafe.Add(a, uint32(G2)))
	if 1073741823 < auu {
		goto B0
	}
	*(*int32)(unsafe.Add(a, uint32(G2))) = auu + 1
B0:
	*(*int32)(unsafe.Add(a, uint32(dL)+76)) = dK
	v2 = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < v2 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = v2 + 1
	if v2 == 1073741823 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = v2
	if v2 != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
dA:
	bzw = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bzx = m.G16
	bzy = m.G1
	auv = *(*int32)(unsafe.Add(a, uint32(bzy)+uint32(_consts[468])))
	if bzw != bzx {
		goto B1
	}
	bzz = m.Env.PyDict_SetItem(m, z, auv, dL)
	a = m.M
	auw = bzz
B2:
	aux = 0
	if aux <= auw {
		goto BM
	}
	AC = aux
	AD = dL
	AE = 2182
	goto dx
B1:
	bzA = m.Env.PyObject_SetItem(m, z, auv, dL)
	a = m.M
	auw = bzA
	goto B2
BN:
	auB = m.G1
	bzB = *(*int32)(unsafe.Add(a, uint32(auB)+uint32(_consts[469])))
	bzC = *(*int32)(unsafe.Add(a, uint32(auB)+uint32(_consts[123])))
	bzD = m.Env.PyDict_SetItem(m, fr, bzB, bzC)
	a = m.M
	if bzD < 0 {
		goto cn
	}
	auC = m.G1
	bzE = *(*int32)(unsafe.Add(a, uint32(auC)+uint32(_consts[96])))
	bzF = *(*int32)(unsafe.Add(a, uint32(auC)+uint32(_consts[470])))
	bzG = m.Env.PyDict_SetItem(m, fr, bzE, bzF)
	a = m.M
	if bzG < 0 {
		goto cn
	}
	v3 = m.G1
	G4 = 0
	bzH = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[471])))
	bzI = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[91])))
	bzJ = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[1])))
	bzK = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[472])))
	fs = Fn9616(m, v3+908592, G4, bzH, G4, bzI, bzJ, bzK)
	a = m.M
	if fs == G4 {
		goto cn
	}
	bzL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fs)+76)) = fr
	v4 = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < v4 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(fr))) = v4 + 1
	if v4 == 1073741823 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(fr))) = v4
	if v4 != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
dB:
	bzM = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bzN = m.G16
	bzO = m.G1
	auD = *(*int32)(unsafe.Add(a, uint32(bzO)+uint32(_consts[473])))
	if bzM != bzN {
		goto B3
	}
	bzP = m.Env.PyDict_SetItem(m, z, auD, fs)
	a = m.M
	auE = bzP
B4:
	auF = 0
	if auF <= auE {
		goto B5
	}
	G9 = 0
	c2 = ao
	c3 = b
	c4 = G9
	c5 = fs
	c6 = 2213
	c7 = al
	c8 = z
	c9 = G9
	da = auF
	db = G9
	goto E
B3:
	bzQ = m.Env.PyObject_SetItem(m, z, auD, fs)
	a = m.M
	auE = bzQ
	goto B4
B5:
	auG = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < auG {
		goto pj
	}
	auH = auG + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = auH
	if auH != 0 {
		goto pj
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
pj:
	bzR = m.G1
	bzS = *(*int32)(unsafe.Add(a, uint32(bzR)+uint32(_consts[408])))
	kj = Fn9617(m, ao, bzS, al, z)
	a = m.M
	if kj == 0 {
		v5 = 0
		c = ao
		d = b
		e = v5
		f = v5
		g = pE
		h = al
		i = z
		j = v5
		k = v5
		l = v5
		goto a
	}
	bzT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kj)
	a = m.M
	auI = m.G1
	bzU = *(*int32)(unsafe.Add(a, uint32(auI)+uint32(_consts[1])))
	bzV = *(*int32)(unsafe.Add(a, uint32(auI)+uint32(_consts[408])))
	bzW = m.Env.PyDict_SetItem(m, bzU, bzV, kj)
	a = m.M
	if !(0 <= bzW) {
		BS = ao
		BT = kj
		BU = pE
		BV = al
		BW = z
		goto a4
	}
	auJ = *(*int32)(unsafe.Add(a, uint32(kj)))
	if 1073741823 < auJ {
		goto pk
	}
	auK = auJ + -1
	*(*int32)(unsafe.Add(a, uint32(kj))) = auK
	if auK != 0 {
		goto pk
	}
	m.Env.X_Py_Dealloc(m, kj)
	a = m.M
pk:
	auL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < auL {
		goto pl
	}
	auM = auL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = auM
	if auM != 0 {
		goto pl
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
pl:
	auN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < auN {
		goto pm
	}
	auO = auN + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = auO
	if auO != 0 {
		goto pm
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
pm:
	auP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < auP {
		goto pn
	}
	auQ = auP + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = auQ
	if auQ != 0 {
		goto pn
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
pn:
	auR = 2236
	Z = 1
	cQ = m.Env.PyDict_New(m)
	a = m.M
	if cQ == 0 {
		iI = Z
		iJ = auR
		iK = 0
		goto O
	}
	auS = m.G1
	bzX = *(*int32)(unsafe.Add(a, uint32(auS)+uint32(_consts[474])))
	bzY = *(*int32)(unsafe.Add(a, uint32(auS)+uint32(_consts[123])))
	bzZ = m.Env.PyDict_SetItem(m, cQ, bzX, bzY)
	a = m.M
	if bzZ < 0 {
		goto ao
	}
	auT = m.G1
	bz0 = *(*int32)(unsafe.Add(a, uint32(auT)+uint32(_consts[475])))
	bz1 = *(*int32)(unsafe.Add(a, uint32(auT)+uint32(_consts[123])))
	bz2 = m.Env.PyDict_SetItem(m, cQ, bz0, bz1)
	a = m.M
	if bz2 < 0 {
		goto ao
	}
	auU = m.G1
	bz3 = *(*int32)(unsafe.Add(a, uint32(auU)+uint32(_consts[476])))
	bz4 = *(*int32)(unsafe.Add(a, uint32(auU)+uint32(_consts[123])))
	bz5 = m.Env.PyDict_SetItem(m, cQ, bz3, bz4)
	a = m.M
	if bz5 < 0 {
		goto ao
	}
	auV = m.G1
	bz6 = *(*int32)(unsafe.Add(a, uint32(auV)+uint32(_consts[96])))
	bz7 = *(*int32)(unsafe.Add(a, uint32(auV)+uint32(_consts[294])))
	bz8 = m.Env.PyDict_SetItem(m, cQ, bz6, bz7)
	a = m.M
	if bz8 < 0 {
		goto ao
	}
	v6 = m.G1
	Ha = 0
	bz9 = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[477])))
	bAa = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[91])))
	bAb = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[1])))
	bAc = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[478])))
	hP = Fn9616(m, v6+908608, Ha, bz9, Ha, bAa, bAb, bAc)
	a = m.M
	if hP == Ha {
		goto ao
	}
	bAd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hP)+76)) = cQ
	v7 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < v7 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = v7 + 1
	if v7 == 1073741823 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = v7
	if v7 != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
dC:
	auW = 0
	auX = m.G1
	bAe = *(*int32)(unsafe.Add(a, uint32(auX)+uint32(_consts[1])))
	bAf = *(*int32)(unsafe.Add(a, uint32(auX)+uint32(_consts[477])))
	bAg = m.Env.PyDict_SetItem(m, bAe, bAf, hP)
	a = m.M
	if !(auW <= bAg) {
		pV = 0
		c = hP
		d = b
		e = pV
		f = pV
		g = 2236
		h = pV
		i = pV
		j = pV
		k = auW
		l = pV
		goto a
	}
	auY = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < auY {
		goto po
	}
	auZ = auY + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = auZ
	if auZ != 0 {
		goto po
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
po:
	Hb = 0
	bAh = m.G1
	bAi = *(*int32)(unsafe.Add(a, uint32(bAh)+uint32(_consts[40])))
	dM = Fn9611(m, bAi)
	a = m.M
	if dM == 0 {
		iI = Z
		iJ = 2241
		iK = Hb
		goto O
	}
	bAj = m.G18
	if dM == bAj {
		goto pp
	}
	bAk = m.G17
	if dM == bAk {
		goto pp
	}
	bAl = m.G5
	if dM != bAl {
		goto B6
	}
pp:
	bAm = m.G18
	au3 = base.B2i32(dM == bAm)
B7:
	au4 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < au4 {
		goto pq
	}
	au5 = au4 + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = au5
	if au5 != 0 {
		goto pq
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
pq:
	if au3 == 0 {
		goto B8
	}
	bAn = m.G1
	bAo = *(*int32)(unsafe.Add(a, uint32(bAn)+uint32(_consts[41])))
	kk = Fn9611(m, bAo)
	a = m.M
	if kk != 0 {
		goto B9
	}
	iI = Z
	iJ = 2242
	iK = Hb
	goto O
B6:
	au0 = 0
	au1 = m.Env.PyObject_IsTrue(m, dM)
	a = m.M
	if au0 <= au1 {
		au3 = au1
		goto B7
	}
	au2 = 0
	aQf = dM
	aQg = 2241
	aQh = au2
	aQi = au2
	aQj = au0
	goto fA
at:
	awo = 2285
	b8 = m.Env.PyDict_New(m)
	a = m.M
	if b8 == 0 {
		cp = Z
		cq = awo
		cr = Hb
		goto t
	}
	bBZ = m.G1
	bB0 = *(*int32)(unsafe.Add(a, uint32(bBZ)+uint32(_consts[93])))
	bB1 = m.G5
	bB2 = m.Env.PyDict_SetItem(m, b8, bB0, bB1)
	a = m.M
	if bB2 < 0 {
		goto ac
	}
	bB3 = m.G1
	bB4 = *(*int32)(unsafe.Add(a, uint32(bB3)+uint32(_consts[103])))
	bB5 = m.G5
	bB6 = m.Env.PyDict_SetItem(m, b8, bB4, bB5)
	a = m.M
	if bB6 < 0 {
		goto ac
	}
	bB7 = m.G1
	bB8 = *(*int32)(unsafe.Add(a, uint32(bB7)+uint32(_consts[104])))
	bB9 = m.G5
	bCa = m.Env.PyDict_SetItem(m, b8, bB8, bB9)
	a = m.M
	if bCa < 0 {
		goto ac
	}
	bCb = m.G1
	bCc = *(*int32)(unsafe.Add(a, uint32(bCb)+uint32(_consts[105])))
	bCd = m.G5
	bCe = m.Env.PyDict_SetItem(m, b8, bCc, bCd)
	a = m.M
	if bCe < 0 {
		goto ac
	}
	bCf = m.G1
	bCg = *(*int32)(unsafe.Add(a, uint32(bCf)+uint32(_consts[106])))
	bCh = m.G5
	bCi = m.Env.PyDict_SetItem(m, b8, bCg, bCh)
	a = m.M
	if bCi < 0 {
		goto ac
	}
	b9 = m.Env.PyDict_New(m)
	a = m.M
	if b9 == 0 {
		goto ac
	}
	awp = m.G1
	bCj = *(*int32)(unsafe.Add(a, uint32(awp)+uint32(_consts[93])))
	bCk = *(*int32)(unsafe.Add(a, uint32(awp)+uint32(_consts[108])))
	bCl = m.Env.PyDict_SetItem(m, b9, bCj, bCk)
	a = m.M
	if bCl < 0 {
		goto V
	}
	awq = m.G1
	bCm = *(*int32)(unsafe.Add(a, uint32(awq)+uint32(_consts[103])))
	bCn = *(*int32)(unsafe.Add(a, uint32(awq)+uint32(_consts[479])))
	bCo = m.Env.PyDict_SetItem(m, b9, bCm, bCn)
	a = m.M
	if bCo < 0 {
		goto V
	}
	awr = m.G1
	bCp = *(*int32)(unsafe.Add(a, uint32(awr)+uint32(_consts[104])))
	bCq = *(*int32)(unsafe.Add(a, uint32(awr)+uint32(_consts[479])))
	bCr = m.Env.PyDict_SetItem(m, b9, bCp, bCq)
	a = m.M
	if bCr < 0 {
		goto V
	}
	aws = m.G1
	bCs = *(*int32)(unsafe.Add(a, uint32(aws)+uint32(_consts[105])))
	bCt = *(*int32)(unsafe.Add(a, uint32(aws)+uint32(_consts[479])))
	bCu = m.Env.PyDict_SetItem(m, b9, bCs, bCt)
	a = m.M
	if bCu < 0 {
		goto V
	}
	awt = m.G1
	bCv = *(*int32)(unsafe.Add(a, uint32(awt)+uint32(_consts[106])))
	bCw = *(*int32)(unsafe.Add(a, uint32(awt)+uint32(_consts[479])))
	bCx = m.Env.PyDict_SetItem(m, b9, bCv, bCw)
	a = m.M
	if bCx < 0 {
		goto V
	}
	awu = m.G1
	bCy = *(*int32)(unsafe.Add(a, uint32(awu)+uint32(_consts[96])))
	bCz = *(*int32)(unsafe.Add(a, uint32(awu)+uint32(_consts[480])))
	bCA = m.Env.PyDict_SetItem(m, b9, bCy, bCz)
	a = m.M
	if bCA < 0 {
		goto V
	}
	wm = m.G1
	Hj = 0
	bCB = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[481])))
	bCC = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[91])))
	bCD = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[1])))
	bCE = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[482])))
	fv = Fn9616(m, wm+908688, Hj, bCB, Hj, bCC, bCD, bCE)
	a = m.M
	if fv == Hj {
		goto V
	}
	bCF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fv)+68)) = b8
	awv = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < awv {
		goto Ca
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = awv + 1
Ca:
	*(*int32)(unsafe.Add(a, uint32(fv)+76)) = b9
	aww = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < aww {
		goto Cb
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = aww + 1
Cb:
	awx = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < awx {
		goto pr
	}
	awy = awx + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = awy
	if awy != 0 {
		goto pr
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
pr:
	awz = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < awz {
		goto ps
	}
	awA = awz + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = awA
	if awA != 0 {
		goto ps
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
ps:
	awB = 0
	awC = m.G1
	bCG = *(*int32)(unsafe.Add(a, uint32(awC)+uint32(_consts[1])))
	bCH = *(*int32)(unsafe.Add(a, uint32(awC)+uint32(_consts[481])))
	bCI = m.Env.PyDict_SetItem(m, bCG, bCH, fv)
	a = m.M
	if awB <= bCI {
		goto Cc
	}
	wn = 0
	p = wn
	n = b
	w = Z
	q = wn
	x = 2285
	r = wn
	s = wn
	t = awB
	u = wn
	v = fv
	goto b
pt:
	m.Env.X_Py_Dealloc(m, awn)
	a = m.M
	goto at
B8:
	AF = 0
	Hf = 2246
	AG = m.G1
	bAD = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[4])))
	avt = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[483])))
	bAE = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[91])))
	bAF = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[484])))
	a9 = Fn9615(m, AF, bAD, avt, avt, bAE, bAF)
	a = m.M
	if a9 == AF {
		a5 = Z
		a6 = Hf
		a7 = AF
		goto j
	}
	dN = m.Env.PyDict_New(m)
	a = m.M
	if dN != 0 {
		goto Cd
	}
	Hg = 0
	Dk = Hg
	Dl = Z
	Dm = Hg
	Dn = 2249
	Do = a9
	Dp = Hg
	Dq = AF
	goto bw
B9:
	bAp = m.G1
	bAq = *(*int32)(unsafe.Add(a, uint32(bAp)+uint32(_consts[25])))
	pW = Fn9611(m, bAq)
	a = m.M
	if pW == 0 {
		Hc = 0
		aOo = Hc
		aOp = Hc
		aOq = Hc
		goto gy
	}
	bAr = m.G52
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bAr
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pW
	pX = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if pX == 0 {
		au6 = 0
		aOo = au6
		aOp = au6
		aOq = pW
		goto gy
	}
	au7 = *(*int32)(unsafe.Add(a, uint32(pW)))
	if 1073741823 < au7 {
		goto pu
	}
	au8 = au7 + -1
	*(*int32)(unsafe.Add(a, uint32(pW))) = au8
	if au8 != 0 {
		goto pu
	}
	m.Env.X_Py_Dealloc(m, pW)
	a = m.M
pu:
	pY = Fn9618(m, kk, pX)
	a = m.M
	if pY == 0 {
		pZ = 0
		c = kk
		d = b
		e = pZ
		f = pZ
		g = 2242
		h = pZ
		i = pX
		j = pZ
		k = pZ
		l = pZ
		goto a
	}
	au9 = *(*int32)(unsafe.Add(a, uint32(kk)))
	if 1073741823 < au9 {
		goto pv
	}
	ava = au9 + -1
	*(*int32)(unsafe.Add(a, uint32(kk))) = ava
	if ava != 0 {
		goto pv
	}
	m.Env.X_Py_Dealloc(m, kk)
	a = m.M
pv:
	avb = *(*int32)(unsafe.Add(a, uint32(pX)))
	if 1073741823 < avb {
		goto pw
	}
	avc = avb + -1
	*(*int32)(unsafe.Add(a, uint32(pX))) = avc
	if avc != 0 {
		goto pw
	}
	m.Env.X_Py_Dealloc(m, pX)
	a = m.M
pw:
	avd = 0
	ave = m.G1
	bAs = *(*int32)(unsafe.Add(a, uint32(ave)+uint32(_consts[1])))
	bAt = *(*int32)(unsafe.Add(a, uint32(ave)+uint32(_consts[483])))
	bAu = m.Env.PyDict_SetItem(m, bAs, bAt, pY)
	a = m.M
	if !(avd <= bAu) {
		v8 = 0
		p = v8
		n = b
		w = Z
		q = v8
		x = 2242
		r = v8
		s = v8
		t = v8
		u = avd
		v = pY
		goto b
	}
	avf = *(*int32)(unsafe.Add(a, uint32(pY)))
	if 1073741823 < avf {
		goto px
	}
	avg = avf + -1
	*(*int32)(unsafe.Add(a, uint32(pY))) = avg
	if avg != 0 {
		goto px
	}
	m.Env.X_Py_Dealloc(m, pY)
	a = m.M
px:
	avh = 2243
	bAv = m.G1
	bAw = *(*int32)(unsafe.Add(a, uint32(bAv)+uint32(_consts[41])))
	kl = Fn9611(m, bAw)
	a = m.M
	if kl == 0 {
		ce = Z
		cf = avh
		goto q
	}
	bAx = m.G1
	bAy = *(*int32)(unsafe.Add(a, uint32(bAx)+uint32(_consts[25])))
	p0 = Fn9611(m, bAy)
	a = m.M
	if p0 == 0 {
		Hd = 0
		aOl = Hd
		aOm = Hd
		aOn = Hd
		goto gz
	}
	bAz = m.G52
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bAz
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p0
	p1 = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if p1 == 0 {
		avi = 0
		aOl = avi
		aOm = avi
		aOn = p0
		goto gz
	}
	avj = *(*int32)(unsafe.Add(a, uint32(p0)))
	if 1073741823 < avj {
		goto py
	}
	avk = avj + -1
	*(*int32)(unsafe.Add(a, uint32(p0))) = avk
	if avk != 0 {
		goto py
	}
	m.Env.X_Py_Dealloc(m, p0)
	a = m.M
py:
	p2 = Fn9618(m, kl, p1)
	a = m.M
	if p2 == 0 {
		p3 = 0
		c = p1
		d = b
		e = p3
		f = p3
		g = 2243
		h = kl
		i = p3
		j = p3
		k = p3
		l = p3
		goto a
	}
	avl = *(*int32)(unsafe.Add(a, uint32(kl)))
	if 1073741823 < avl {
		goto pz
	}
	avm = avl + -1
	*(*int32)(unsafe.Add(a, uint32(kl))) = avm
	if avm != 0 {
		goto pz
	}
	m.Env.X_Py_Dealloc(m, kl)
	a = m.M
pz:
	avn = *(*int32)(unsafe.Add(a, uint32(p1)))
	if 1073741823 < avn {
		goto pA
	}
	avo = avn + -1
	*(*int32)(unsafe.Add(a, uint32(p1))) = avo
	if avo != 0 {
		goto pA
	}
	m.Env.X_Py_Dealloc(m, p1)
	a = m.M
pA:
	avp = 0
	avq = m.G1
	bAA = *(*int32)(unsafe.Add(a, uint32(avq)+uint32(_consts[1])))
	bAB = *(*int32)(unsafe.Add(a, uint32(avq)+uint32(_consts[485])))
	bAC = m.Env.PyDict_SetItem(m, bAA, bAB, p2)
	a = m.M
	if !(avp <= bAC) {
		He = 0
		Dk = He
		Dl = Z
		Dm = He
		Dn = 2243
		Do = p2
		Dp = He
		Dq = avp
		goto bw
	}
	avr = *(*int32)(unsafe.Add(a, uint32(p2)))
	if 1073741823 < avr {
		goto at
	}
	avs = avr + -1
	*(*int32)(unsafe.Add(a, uint32(p2))) = avs
	if avs == 0 {
		awn = p2
		goto pt
	}
	goto at
Cd:
	avu = m.G1
	bAG = *(*int32)(unsafe.Add(a, uint32(avu)+uint32(_consts[192])))
	bAH = *(*int32)(unsafe.Add(a, uint32(avu)+uint32(_consts[193])))
	bAI = m.Env.PyDict_SetItem(m, dN, bAG, bAH)
	a = m.M
	if bAI < 0 {
		goto a9
	}
	avv = m.G1
	bAJ = *(*int32)(unsafe.Add(a, uint32(avv)+uint32(_consts[194])))
	bAK = *(*int32)(unsafe.Add(a, uint32(avv)+uint32(_consts[74])))
	bAL = m.Env.PyDict_SetItem(m, dN, bAJ, bAK)
	a = m.M
	if bAL < 0 {
		goto a9
	}
	avw = m.G1
	bAM = *(*int32)(unsafe.Add(a, uint32(avw)+uint32(_consts[96])))
	bAN = *(*int32)(unsafe.Add(a, uint32(avw)+uint32(_consts[195])))
	bAO = m.Env.PyDict_SetItem(m, dN, bAM, bAN)
	a = m.M
	if bAO < 0 {
		goto a9
	}
	v9 = m.G1
	bAP = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[486])))
	avx = 0
	bAQ = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[91])))
	bAR = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[1])))
	bAS = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[487])))
	hQ = Fn9616(m, v9+908624, 2, bAP, avx, bAQ, bAR, bAS)
	a = m.M
	if hQ == avx {
		goto a9
	}
	bAT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hQ)+76)) = dN
	wa = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < wa {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = wa + 1
	if wa == 1073741823 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = wa
	if wa != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
dD:
	km = Fn9619(m, hQ)
	a = m.M
	if km == 0 {
		wb = 0
		p = wb
		n = b
		w = Z
		q = wb
		x = 2249
		r = a9
		s = wb
		t = wb
		u = wb
		v = hQ
		goto b
	}
	avy = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < avy {
		goto pB
	}
	avz = avy + -1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = avz
	if avz != 0 {
		goto pB
	}
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
pB:
	bAU = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	bAV = m.G16
	bAW = m.G1
	avA = *(*int32)(unsafe.Add(a, uint32(bAW)+uint32(_consts[198])))
	if bAU != bAV {
		goto Ce
	}
	bAX = m.Env.PyDict_SetItem(m, a9, avA, km)
	a = m.M
	avB = bAX
Cf:
	avC = 0
	if avC <= avB {
		goto Cg
	}
	wc = 0
	c = km
	d = b
	e = wc
	f = wc
	g = 2249
	h = wc
	i = a9
	j = wc
	k = avC
	l = wc
	goto a
Ce:
	bAY = m.Env.PyObject_SetItem(m, a9, avA, km)
	a = m.M
	avB = bAY
	goto Cf
Cg:
	avD = *(*int32)(unsafe.Add(a, uint32(km)))
	if 1073741823 < avD {
		goto pC
	}
	avE = avD + -1
	*(*int32)(unsafe.Add(a, uint32(km))) = avE
	if avE != 0 {
		goto pC
	}
	m.Env.X_Py_Dealloc(m, km)
	a = m.M
pC:
	hR = m.Env.PyDict_New(m)
	a = m.M
	if hR != 0 {
		goto Ch
	}
	avM = 2262
	avN = 0
Ci:
	avO = 0
	dc = avO
	dd = Z
	de = avO
	df = avM
	dg = a9
	dh = avN
	goto y
Cj:
	bBf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kn)
	a = m.M
	avP = m.G1
	bBg = *(*int32)(unsafe.Add(a, uint32(avP)+uint32(_consts[1])))
	bBh = *(*int32)(unsafe.Add(a, uint32(avP)+uint32(_consts[483])))
	bBi = m.Env.PyDict_SetItem(m, bBg, bBh, kn)
	a = m.M
	if 0 <= bBi {
		goto Ck
	}
	wf = 0
	p = wf
	n = b
	w = Z
	q = wf
	x = Hf
	r = a9
	s = wf
	t = wf
	u = wf
	v = kn
	goto b
Ch:
	avF = m.G1
	bAZ = *(*int32)(unsafe.Add(a, uint32(avF)+uint32(_consts[96])))
	bA0 = *(*int32)(unsafe.Add(a, uint32(avF)+uint32(_consts[123])))
	bA1 = m.Env.PyDict_SetItem(m, hR, bAZ, bA0)
	a = m.M
	if bA1 < 0 {
		goto gA
	}
	wd = m.G1
	Hh = 0
	bA2 = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[488])))
	bA3 = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[91])))
	bA4 = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[1])))
	bA5 = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[489])))
	ft = Fn9616(m, wd+908640, Hh, bA2, Hh, bA3, bA4, bA5)
	a = m.M
	if ft == Hh {
		goto gA
	}
	bA6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ft)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ft)+76)) = hR
	we = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < we {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(hR))) = we + 1
	if we == 1073741823 {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(hR))) = we
	if we != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, hR)
	a = m.M
dE:
	bA7 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	bA8 = m.G16
	bA9 = m.G1
	avG = *(*int32)(unsafe.Add(a, uint32(bA9)+uint32(_consts[212])))
	if bA7 != bA8 {
		goto Cl
	}
	bBa = m.Env.PyDict_SetItem(m, a9, avG, ft)
	a = m.M
	avH = bBa
Cm:
	avI = 0
	if avI <= avH {
		goto Cn
	}
	AH = 0
	p = AH
	n = b
	w = Z
	q = AH
	x = 2262
	r = a9
	s = AH
	t = AH
	u = avI
	v = ft
	goto b
Cl:
	bBb = m.Env.PyObject_SetItem(m, a9, avG, ft)
	a = m.M
	avH = bBb
	goto Cm
Cn:
	avJ = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < avJ {
		goto pD
	}
	avK = avJ + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = avK
	if avK != 0 {
		goto pD
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
pD:
	avL = m.G1
	bBc = *(*int32)(unsafe.Add(a, uint32(avL)+uint32(_consts[4])))
	bBd = *(*int32)(unsafe.Add(a, uint32(avL)+uint32(_consts[483])))
	bBe = m.G8
	kn = Fn9617(m, bBe, bBd, bBc, a9)
	a = m.M
	if kn != 0 {
		goto Cj
	}
	avM = Hf
	avN = 0
	goto Ci
Ck:
	avQ = *(*int32)(unsafe.Add(a, uint32(kn)))
	if 1073741823 < avQ {
		goto pE
	}
	avR = avQ + -1
	*(*int32)(unsafe.Add(a, uint32(kn))) = avR
	if avR != 0 {
		goto pE
	}
	m.Env.X_Py_Dealloc(m, kn)
	a = m.M
pE:
	avS = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < avS {
		goto pF
	}
	avT = avS + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = avT
	if avT != 0 {
		goto pF
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
pF:
	avU = 0
	AI = m.G1
	bBj = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[4])))
	avV = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[485])))
	bBk = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[91])))
	bBl = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[490])))
	ba = Fn9615(m, avU, bBj, avV, avV, bBk, bBl)
	a = m.M
	if ba == avU {
		ce = Z
		cf = 2265
		goto q
	}
	avW = 2268
	dO = m.Env.PyDict_New(m)
	a = m.M
	if dO == 0 {
		avX = 0
		gf = avX
		gg = Z
		gh = avX
		gi = avW
		gj = ba
		goto L
	}
	avY = m.G1
	bBm = *(*int32)(unsafe.Add(a, uint32(avY)+uint32(_consts[192])))
	bBn = *(*int32)(unsafe.Add(a, uint32(avY)+uint32(_consts[193])))
	bBo = m.Env.PyDict_SetItem(m, dO, bBm, bBn)
	a = m.M
	if bBo < 0 {
		goto ba
	}
	avZ = m.G1
	bBp = *(*int32)(unsafe.Add(a, uint32(avZ)+uint32(_consts[194])))
	bBq = *(*int32)(unsafe.Add(a, uint32(avZ)+uint32(_consts[74])))
	bBr = m.Env.PyDict_SetItem(m, dO, bBp, bBq)
	a = m.M
	if bBr < 0 {
		goto ba
	}
	av0 = m.G1
	bBs = *(*int32)(unsafe.Add(a, uint32(av0)+uint32(_consts[96])))
	bBt = *(*int32)(unsafe.Add(a, uint32(av0)+uint32(_consts[195])))
	bBu = m.Env.PyDict_SetItem(m, dO, bBs, bBt)
	a = m.M
	if bBu < 0 {
		goto ba
	}
	wg = m.G1
	bBv = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[491])))
	av1 = 0
	bBw = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[91])))
	bBx = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[1])))
	bBy = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[492])))
	hS = Fn9616(m, wg+908656, 2, bBv, av1, bBw, bBx, bBy)
	a = m.M
	if hS == av1 {
		goto ba
	}
	bBz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hS)+76)) = dO
	wh = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < wh {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = wh + 1
	if wh == 1073741823 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = wh
	if wh != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
dF:
	ko = Fn9619(m, hS)
	a = m.M
	if ko == 0 {
		p4 = 0
		c = hS
		d = b
		e = p4
		f = p4
		g = 2268
		h = p4
		i = ba
		j = p4
		k = p4
		l = p4
		goto a
	}
	av2 = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < av2 {
		goto pG
	}
	av3 = av2 + -1
	*(*int32)(unsafe.Add(a, uint32(hS))) = av3
	if av3 != 0 {
		goto pG
	}
	m.Env.X_Py_Dealloc(m, hS)
	a = m.M
pG:
	bBA = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	bBB = m.G16
	bBC = m.G1
	av4 = *(*int32)(unsafe.Add(a, uint32(bBC)+uint32(_consts[198])))
	if bBA != bBB {
		goto Co
	}
	bBD = m.Env.PyDict_SetItem(m, ba, av4, ko)
	a = m.M
	av5 = bBD
Cp:
	av6 = 0
	if av6 <= av5 {
		goto Cq
	}
	AJ = 0
	p = AJ
	n = b
	w = Z
	q = AJ
	x = 2268
	r = ba
	s = AJ
	t = AJ
	u = av6
	v = ko
	goto b
Co:
	bBE = m.Env.PyObject_SetItem(m, ba, av4, ko)
	a = m.M
	av5 = bBE
	goto Cp
Cq:
	av7 = *(*int32)(unsafe.Add(a, uint32(ko)))
	if 1073741823 < av7 {
		goto pH
	}
	av8 = av7 + -1
	*(*int32)(unsafe.Add(a, uint32(ko))) = av8
	if av8 != 0 {
		goto pH
	}
	m.Env.X_Py_Dealloc(m, ko)
	a = m.M
pH:
	av9 = 2281
	hT = m.Env.PyDict_New(m)
	a = m.M
	if hT == 0 {
		aOi = av9
		aOj = 0
		goto gB
	}
	awa = m.G1
	bBF = *(*int32)(unsafe.Add(a, uint32(awa)+uint32(_consts[96])))
	bBG = *(*int32)(unsafe.Add(a, uint32(awa)+uint32(_consts[123])))
	bBH = m.Env.PyDict_SetItem(m, hT, bBF, bBG)
	a = m.M
	if bBH < 0 {
		goto gC
	}
	wi = m.G1
	Hi = 0
	bBI = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[493])))
	bBJ = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[91])))
	bBK = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[1])))
	bBL = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[494])))
	fu = Fn9616(m, wi+908672, Hi, bBI, Hi, bBJ, bBK, bBL)
	a = m.M
	if fu == Hi {
		goto gC
	}
	bBM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fu)+76)) = hT
	wj = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < wj {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(hT))) = wj + 1
	if wj == 1073741823 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(hT))) = wj
	if wj != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
dG:
	bBN = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	bBO = m.G16
	bBP = m.G1
	awb = *(*int32)(unsafe.Add(a, uint32(bBP)+uint32(_consts[212])))
	if bBN != bBO {
		goto Cr
	}
	bBQ = m.Env.PyDict_SetItem(m, ba, awb, fu)
	a = m.M
	awc = bBQ
Cs:
	awd = 0
	if awd <= awc {
		goto Ct
	}
	wk = 0
	c = fu
	d = b
	e = wk
	f = wk
	g = 2281
	h = wk
	i = ba
	j = wk
	k = awd
	l = wk
	goto a
Cr:
	bBR = m.Env.PyObject_SetItem(m, ba, awb, fu)
	a = m.M
	awc = bBR
	goto Cs
Ct:
	awe = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < awe {
		goto pI
	}
	awf = awe + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = awf
	if awf != 0 {
		goto pI
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
pI:
	awg = m.G1
	bBS = *(*int32)(unsafe.Add(a, uint32(awg)+uint32(_consts[4])))
	bBT = *(*int32)(unsafe.Add(a, uint32(awg)+uint32(_consts[485])))
	bBU = m.G8
	kp = Fn9617(m, bBU, bBT, bBS, ba)
	a = m.M
	if kp == 0 {
		aOi = 2265
		aOj = 0
		goto gB
	}
	bBV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kp)
	a = m.M
	awh = 0
	awi = m.G1
	bBW = *(*int32)(unsafe.Add(a, uint32(awi)+uint32(_consts[1])))
	bBX = *(*int32)(unsafe.Add(a, uint32(awi)+uint32(_consts[485])))
	bBY = m.Env.PyDict_SetItem(m, bBW, bBX, kp)
	a = m.M
	if !(awh <= bBY) {
		wl = 0
		c = kp
		d = b
		e = wl
		f = wl
		g = 2265
		h = wl
		i = ba
		j = wl
		k = awh
		l = wl
		goto a
	}
	awj = *(*int32)(unsafe.Add(a, uint32(kp)))
	if 1073741823 < awj {
		goto pJ
	}
	awk = awj + -1
	*(*int32)(unsafe.Add(a, uint32(kp))) = awk
	if awk != 0 {
		goto pJ
	}
	m.Env.X_Py_Dealloc(m, kp)
	a = m.M
pJ:
	awl = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < awl {
		goto at
	}
	awm = awl + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = awm
	if awm != 0 {
		goto at
	}
	awn = ba
	goto pt
Cc:
	awD = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < awD {
		goto pK
	}
	awE = awD + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = awE
	if awE != 0 {
		goto pK
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
pK:
	wo = 0
	awF = 2314
	bCJ = m.G1
	bCK = *(*int32)(unsafe.Add(a, uint32(bCJ)+uint32(_consts[40])))
	dP = Fn9611(m, bCK)
	a = m.M
	if dP == wo {
		a5 = Z
		a6 = awF
		a7 = wo
		goto j
	}
	bCL = m.G18
	if dP == bCL {
		goto pL
	}
	bCM = m.G17
	if dP == bCM {
		goto pL
	}
	bCN = m.G5
	if dP != bCN {
		goto Cu
	}
pL:
	bCO = m.G18
	awH = base.B2i32(dP == bCO)
Cv:
	awI = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < awI {
		goto pM
	}
	awJ = awI + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = awJ
	if awJ != 0 {
		goto pM
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
pM:
	if awH == 0 {
		goto Cw
	}
	awK = 2315
	bCP = m.G1
	bCQ = *(*int32)(unsafe.Add(a, uint32(bCP)+uint32(_consts[41])))
	hU = Fn9611(m, bCQ)
	a = m.M
	if hU == 0 {
		a5 = Z
		a6 = awK
		a7 = wo
		goto j
	}
	bCR = m.G1
	bCS = *(*int32)(unsafe.Add(a, uint32(bCR)+uint32(_consts[26])))
	p6 = Fn9611(m, bCS)
	a = m.M
	if p6 != 0 {
		goto Cx
	}
	wp = 0
	p = wp
	n = b
	w = Z
	q = wp
	x = awK
	r = wp
	s = wp
	t = wp
	u = wo
	v = hU
	goto b
Cu:
	awG = m.Env.PyObject_IsTrue(m, dP)
	a = m.M
	if 0 <= awG {
		awH = awG
		goto Cv
	}
	p5 = 0
	p = p5
	n = b
	w = Z
	q = p5
	x = awF
	r = p5
	s = p5
	t = p5
	u = p5
	v = dP
	goto b
au:
	bF3 = m.G1
	bF4 = *(*int32)(unsafe.Add(a, uint32(bF3)+uint32(_consts[60])))
	qw = Fn9611(m, bF4)
	a = m.M
	if qw != 0 {
		goto Cy
	}
	a5 = Z
	a6 = 2402
	a7 = wo
	goto j
pN:
	m.Env.X_Py_Dealloc(m, ayY)
	a = m.M
	goto au
Cw:
	axs = 0
	AK = m.G1
	bDl = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[4])))
	axt = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[495])))
	bDm = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[91])))
	bDn = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[496])))
	bQ = Fn9615(m, axs, bDl, axt, axt, bDm, bDn)
	a = m.M
	if bQ != 0 {
		goto Cz
	}
	cp = Z
	cq = 2322
	cr = axs
	goto t
Cx:
	bCT = m.G52
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bCT
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p6
	p7 = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if p7 == 0 {
		p8 = 0
		c = p6
		d = b
		e = p8
		f = p8
		g = 2315
		h = hU
		i = p8
		j = p8
		k = p8
		l = p8
		goto a
	}
	awL = *(*int32)(unsafe.Add(a, uint32(p6)))
	if 1073741823 < awL {
		goto pO
	}
	awM = awL + -1
	*(*int32)(unsafe.Add(a, uint32(p6))) = awM
	if awM != 0 {
		goto pO
	}
	m.Env.X_Py_Dealloc(m, p6)
	a = m.M
pO:
	p9 = Fn9618(m, hU, p7)
	a = m.M
	if p9 == 0 {
		wq = 0
		p = wq
		n = b
		w = Z
		q = wq
		x = 2315
		r = p7
		s = wq
		t = wq
		u = wq
		v = hU
		goto b
	}
	awN = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < awN {
		goto pP
	}
	awO = awN + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = awO
	if awO != 0 {
		goto pP
	}
	m.Env.X_Py_Dealloc(m, hU)
	a = m.M
pP:
	awP = *(*int32)(unsafe.Add(a, uint32(p7)))
	if 1073741823 < awP {
		goto pQ
	}
	awQ = awP + -1
	*(*int32)(unsafe.Add(a, uint32(p7))) = awQ
	if awQ != 0 {
		goto pQ
	}
	m.Env.X_Py_Dealloc(m, p7)
	a = m.M
pQ:
	awR = 0
	awS = m.G1
	bCU = *(*int32)(unsafe.Add(a, uint32(awS)+uint32(_consts[1])))
	bCV = *(*int32)(unsafe.Add(a, uint32(awS)+uint32(_consts[495])))
	bCW = m.Env.PyDict_SetItem(m, bCU, bCV, p9)
	a = m.M
	if !(awR <= bCW) {
		qa = 0
		c = p9
		d = b
		e = qa
		f = qa
		g = 2315
		h = qa
		i = qa
		j = qa
		k = awR
		l = qa
		goto a
	}
	awT = *(*int32)(unsafe.Add(a, uint32(p9)))
	if 1073741823 < awT {
		goto pR
	}
	awU = awT + -1
	*(*int32)(unsafe.Add(a, uint32(p9))) = awU
	if awU != 0 {
		goto pR
	}
	m.Env.X_Py_Dealloc(m, p9)
	a = m.M
pR:
	bCX = m.G1
	bCY = *(*int32)(unsafe.Add(a, uint32(bCX)+uint32(_consts[41])))
	kq = Fn9611(m, bCY)
	a = m.M
	if kq == 0 {
		cp = Z
		cq = 2316
		cr = 0
		goto t
	}
	bCZ = m.G1
	bC0 = *(*int32)(unsafe.Add(a, uint32(bCZ)+uint32(_consts[26])))
	qb = Fn9611(m, bC0)
	a = m.M
	if qb == 0 {
		qc = 0
		aOb = qc
		aOc = qc
		aOd = qc
		aOe = qc
		aOf = qc
		aOg = qc
		goto gD
	}
	bC1 = m.G52
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bC1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qb
	qd = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if qd == 0 {
		wr = 0
		aOb = wr
		aOc = wr
		aOd = wr
		aOe = qb
		aOf = wr
		aOg = wr
		goto gD
	}
	awV = *(*int32)(unsafe.Add(a, uint32(qb)))
	if 1073741823 < awV {
		goto pS
	}
	awW = awV + -1
	*(*int32)(unsafe.Add(a, uint32(qb))) = awW
	if awW != 0 {
		goto pS
	}
	m.Env.X_Py_Dealloc(m, qb)
	a = m.M
pS:
	qe = Fn9618(m, kq, qd)
	a = m.M
	if qe == 0 {
		qf = 0
		c = kq
		d = b
		e = qf
		f = qf
		g = 2316
		h = qd
		i = qf
		j = qf
		k = qf
		l = qf
		goto a
	}
	awX = *(*int32)(unsafe.Add(a, uint32(kq)))
	if 1073741823 < awX {
		goto pT
	}
	awY = awX + -1
	*(*int32)(unsafe.Add(a, uint32(kq))) = awY
	if awY != 0 {
		goto pT
	}
	m.Env.X_Py_Dealloc(m, kq)
	a = m.M
pT:
	awZ = *(*int32)(unsafe.Add(a, uint32(qd)))
	if 1073741823 < awZ {
		goto pU
	}
	aw0 = awZ + -1
	*(*int32)(unsafe.Add(a, uint32(qd))) = aw0
	if aw0 != 0 {
		goto pU
	}
	m.Env.X_Py_Dealloc(m, qd)
	a = m.M
pU:
	aw1 = 0
	aw2 = m.G1
	bC2 = *(*int32)(unsafe.Add(a, uint32(aw2)+uint32(_consts[1])))
	bC3 = *(*int32)(unsafe.Add(a, uint32(aw2)+uint32(_consts[497])))
	bC4 = m.Env.PyDict_SetItem(m, bC2, bC3, qe)
	a = m.M
	if !(aw1 <= bC4) {
		aw3 = 0
		dc = aw3
		dd = Z
		de = aw3
		df = 2316
		dg = qe
		dh = aw1
		goto y
	}
	aw4 = *(*int32)(unsafe.Add(a, uint32(qe)))
	if 1073741823 < aw4 {
		goto pV
	}
	aw5 = aw4 + -1
	*(*int32)(unsafe.Add(a, uint32(qe))) = aw5
	if aw5 != 0 {
		goto pV
	}
	m.Env.X_Py_Dealloc(m, qe)
	a = m.M
pV:
	Hk = 2317
	bC5 = m.G1
	bC6 = *(*int32)(unsafe.Add(a, uint32(bC5)+uint32(_consts[41])))
	hV = Fn9611(m, bC6)
	a = m.M
	if hV == 0 {
		ce = Z
		cf = Hk
		goto q
	}
	bC7 = m.G1
	bC8 = *(*int32)(unsafe.Add(a, uint32(bC7)+uint32(_consts[26])))
	qg = Fn9611(m, bC8)
	a = m.M
	if qg == 0 {
		aw6 = 0
		gf = aw6
		gg = Z
		gh = aw6
		gi = Hk
		gj = hV
		goto L
	}
	bC9 = m.G52
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bC9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qg
	qh = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if qh == 0 {
		ws = 0
		p = ws
		n = b
		w = Z
		q = ws
		x = Hk
		r = hV
		s = ws
		t = ws
		u = ws
		v = qg
		goto b
	}
	aw7 = *(*int32)(unsafe.Add(a, uint32(qg)))
	if 1073741823 < aw7 {
		goto pW
	}
	aw8 = aw7 + -1
	*(*int32)(unsafe.Add(a, uint32(qg))) = aw8
	if aw8 != 0 {
		goto pW
	}
	m.Env.X_Py_Dealloc(m, qg)
	a = m.M
pW:
	qi = Fn9618(m, hV, qh)
	a = m.M
	if qi == 0 {
		qj = 0
		c = qh
		d = b
		e = qj
		f = qj
		g = 2317
		h = qj
		i = hV
		j = qj
		k = qj
		l = qj
		goto a
	}
	aw9 = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < aw9 {
		goto pX
	}
	axa = aw9 + -1
	*(*int32)(unsafe.Add(a, uint32(hV))) = axa
	if axa != 0 {
		goto pX
	}
	m.Env.X_Py_Dealloc(m, hV)
	a = m.M
pX:
	axb = *(*int32)(unsafe.Add(a, uint32(qh)))
	if 1073741823 < axb {
		goto pY
	}
	axc = axb + -1
	*(*int32)(unsafe.Add(a, uint32(qh))) = axc
	if axc != 0 {
		goto pY
	}
	m.Env.X_Py_Dealloc(m, qh)
	a = m.M
pY:
	axd = 0
	axe = m.G1
	bDa = *(*int32)(unsafe.Add(a, uint32(axe)+uint32(_consts[1])))
	bDb = *(*int32)(unsafe.Add(a, uint32(axe)+uint32(_consts[498])))
	bDc = m.Env.PyDict_SetItem(m, bDa, bDb, qi)
	a = m.M
	if !(axd <= bDc) {
		wt = 0
		p = wt
		n = b
		w = Z
		q = wt
		x = 2317
		r = wt
		s = wt
		t = axd
		u = wt
		v = qi
		goto b
	}
	axf = *(*int32)(unsafe.Add(a, uint32(qi)))
	if 1073741823 < axf {
		goto pZ
	}
	axg = axf + -1
	*(*int32)(unsafe.Add(a, uint32(qi))) = axg
	if axg != 0 {
		goto pZ
	}
	m.Env.X_Py_Dealloc(m, qi)
	a = m.M
pZ:
	axh = 2318
	bDd = m.G1
	bDe = *(*int32)(unsafe.Add(a, uint32(bDd)+uint32(_consts[41])))
	hW = Fn9611(m, bDe)
	a = m.M
	if hW == 0 {
		aM = Z
		aN = axh
		goto g
	}
	bDf = m.G1
	bDg = *(*int32)(unsafe.Add(a, uint32(bDf)+uint32(_consts[26])))
	qk = Fn9611(m, bDg)
	a = m.M
	if qk == 0 {
		ql = 0
		p = ql
		n = b
		w = Z
		q = ql
		x = axh
		r = ql
		s = ql
		t = ql
		u = ql
		v = hW
		goto b
	}
	bDh = m.G52
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bDh
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qk
	qm = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if qm == 0 {
		qn = 0
		c = qk
		d = b
		e = qn
		f = qn
		g = 2318
		h = hW
		i = qn
		j = qn
		k = qn
		l = qn
		goto a
	}
	axi = *(*int32)(unsafe.Add(a, uint32(qk)))
	if 1073741823 < axi {
		goto p0
	}
	axj = axi + -1
	*(*int32)(unsafe.Add(a, uint32(qk))) = axj
	if axj != 0 {
		goto p0
	}
	m.Env.X_Py_Dealloc(m, qk)
	a = m.M
p0:
	qo = Fn9618(m, hW, qm)
	a = m.M
	if qo == 0 {
		wu = 0
		p = wu
		n = b
		w = Z
		q = wu
		x = 2318
		r = qm
		s = wu
		t = wu
		u = wu
		v = hW
		goto b
	}
	axk = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < axk {
		goto p1
	}
	axl = axk + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = axl
	if axl != 0 {
		goto p1
	}
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
p1:
	axm = *(*int32)(unsafe.Add(a, uint32(qm)))
	if 1073741823 < axm {
		goto p2
	}
	axn = axm + -1
	*(*int32)(unsafe.Add(a, uint32(qm))) = axn
	if axn != 0 {
		goto p2
	}
	m.Env.X_Py_Dealloc(m, qm)
	a = m.M
p2:
	axo = 0
	axp = m.G1
	bDi = *(*int32)(unsafe.Add(a, uint32(axp)+uint32(_consts[1])))
	bDj = *(*int32)(unsafe.Add(a, uint32(axp)+uint32(_consts[499])))
	bDk = m.Env.PyDict_SetItem(m, bDi, bDj, qo)
	a = m.M
	if !(axo <= bDk) {
		qp = 0
		c = qo
		d = b
		e = qp
		f = qp
		g = 2318
		h = qp
		i = qp
		j = qp
		k = axo
		l = qp
		goto a
	}
	axq = *(*int32)(unsafe.Add(a, uint32(qo)))
	if 1073741823 < axq {
		goto au
	}
	axr = axq + -1
	*(*int32)(unsafe.Add(a, uint32(qo))) = axr
	if axr == 0 {
		ayY = qo
		goto pN
	}
	goto au
Cz:
	dQ = m.Env.PyDict_New(m)
	a = m.M
	if dQ == 0 {
		AL = 0
		aN6 = AL
		aN7 = AL
		aN8 = AL
		aN9 = AL
		goto gE
	}
	axu = m.G1
	bDo = *(*int32)(unsafe.Add(a, uint32(axu)+uint32(_consts[192])))
	bDp = *(*int32)(unsafe.Add(a, uint32(axu)+uint32(_consts[193])))
	bDq = m.Env.PyDict_SetItem(m, dQ, bDo, bDp)
	a = m.M
	if bDq < 0 {
		goto bb
	}
	axv = m.G1
	bDr = *(*int32)(unsafe.Add(a, uint32(axv)+uint32(_consts[194])))
	bDs = *(*int32)(unsafe.Add(a, uint32(axv)+uint32(_consts[74])))
	bDt = m.Env.PyDict_SetItem(m, dQ, bDr, bDs)
	a = m.M
	if bDt < 0 {
		goto bb
	}
	axw = m.G1
	bDu = *(*int32)(unsafe.Add(a, uint32(axw)+uint32(_consts[96])))
	bDv = *(*int32)(unsafe.Add(a, uint32(axw)+uint32(_consts[195])))
	bDw = m.Env.PyDict_SetItem(m, dQ, bDu, bDv)
	a = m.M
	if bDw < 0 {
		goto bb
	}
	wv = m.G1
	bDx = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[500])))
	axx = 0
	bDy = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[91])))
	bDz = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[1])))
	bDA = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[501])))
	hX = Fn9616(m, wv+908704, 2, bDx, axx, bDy, bDz, bDA)
	a = m.M
	if hX == axx {
		goto bb
	}
	bDB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hX)+76)) = dQ
	ww = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < ww {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = ww + 1
	if ww == 1073741823 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = ww
	if ww != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
dH:
	kr = Fn9619(m, hX)
	a = m.M
	if kr == 0 {
		Hl = 0
		aN6 = Hl
		aN7 = Hl
		aN8 = hX
		aN9 = Hl
		goto gE
	}
	axy = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < axy {
		goto p3
	}
	axz = axy + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = axz
	if axz != 0 {
		goto p3
	}
	m.Env.X_Py_Dealloc(m, hX)
	a = m.M
p3:
	bDC = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	bDD = m.G16
	bDE = m.G1
	axA = *(*int32)(unsafe.Add(a, uint32(bDE)+uint32(_consts[198])))
	if bDC != bDD {
		goto CA
	}
	bDF = m.Env.PyDict_SetItem(m, bQ, axA, kr)
	a = m.M
	axB = bDF
CB:
	if 0 <= axB {
		goto CC
	}
	wx = 0
	Ka = wx
	Kb = wx
	Kc = wx
	Kd = kr
	Ke = wx
	Kf = wx
	goto co
CA:
	bDG = m.Env.PyObject_SetItem(m, bQ, axA, kr)
	a = m.M
	axB = bDG
	goto CB
CC:
	axC = *(*int32)(unsafe.Add(a, uint32(kr)))
	if 1073741823 < axC {
		goto p4
	}
	axD = axC + -1
	*(*int32)(unsafe.Add(a, uint32(kr))) = axD
	if axD != 0 {
		goto p4
	}
	m.Env.X_Py_Dealloc(m, kr)
	a = m.M
p4:
	hY = m.Env.PyDict_New(m)
	a = m.M
	if hY == 0 {
		ks = 0
		c = bQ
		d = b
		e = ks
		f = ks
		g = 2338
		h = ks
		i = ks
		j = ks
		k = ks
		l = ks
		goto a
	}
	axE = m.G1
	bDH = *(*int32)(unsafe.Add(a, uint32(axE)+uint32(_consts[96])))
	bDI = *(*int32)(unsafe.Add(a, uint32(axE)+uint32(_consts[123])))
	bDJ = m.Env.PyDict_SetItem(m, hY, bDH, bDI)
	a = m.M
	if bDJ < 0 {
		goto gG
	}
	wy = m.G1
	Hm = 0
	bDK = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[502])))
	bDL = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[91])))
	bDM = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[1])))
	bDN = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[503])))
	fw = Fn9616(m, wy+908720, Hm, bDK, Hm, bDL, bDM, bDN)
	a = m.M
	if fw == Hm {
		goto gG
	}
	bDO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fw)+76)) = hY
	wz = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < wz {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(hY))) = wz + 1
	if wz == 1073741823 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(hY))) = wz
	if wz != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, hY)
	a = m.M
dI:
	bDP = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	bDQ = m.G16
	bDR = m.G1
	axF = *(*int32)(unsafe.Add(a, uint32(bDR)+uint32(_consts[212])))
	if bDP != bDQ {
		goto CD
	}
	bDS = m.Env.PyDict_SetItem(m, bQ, axF, fw)
	a = m.M
	axG = bDS
CE:
	if 0 <= axG {
		goto CF
	}
	wA = 0
	aN0 = wA
	aN1 = wA
	aN2 = fw
	aN3 = wA
	aN4 = wA
	aN5 = wA
	goto gF
CD:
	bDT = m.Env.PyObject_SetItem(m, bQ, axF, fw)
	a = m.M
	axG = bDT
	goto CE
CF:
	axH = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < axH {
		goto p5
	}
	axI = axH + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = axI
	if axI != 0 {
		goto p5
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
p5:
	axJ = m.G1
	bDU = *(*int32)(unsafe.Add(a, uint32(axJ)+uint32(_consts[4])))
	bDV = *(*int32)(unsafe.Add(a, uint32(axJ)+uint32(_consts[495])))
	bDW = m.G8
	kt = Fn9617(m, bDW, bDV, bDU, bQ)
	a = m.M
	if kt == 0 {
		ku = 0
		c = bQ
		d = b
		e = ku
		f = ku
		g = 2322
		h = ku
		i = ku
		j = ku
		k = ku
		l = ku
		goto a
	}
	bDX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kt)
	a = m.M
	axK = m.G1
	bDY = *(*int32)(unsafe.Add(a, uint32(axK)+uint32(_consts[1])))
	bDZ = *(*int32)(unsafe.Add(a, uint32(axK)+uint32(_consts[495])))
	bD0 = m.Env.PyDict_SetItem(m, bDY, bDZ, kt)
	a = m.M
	if !(0 <= bD0) {
		qq = 0
		c = bQ
		d = b
		e = qq
		f = qq
		g = 2322
		h = kt
		i = qq
		j = qq
		k = qq
		l = qq
		goto a
	}
	axL = *(*int32)(unsafe.Add(a, uint32(kt)))
	if 1073741823 < axL {
		goto p6
	}
	axM = axL + -1
	*(*int32)(unsafe.Add(a, uint32(kt))) = axM
	if axM != 0 {
		goto p6
	}
	m.Env.X_Py_Dealloc(m, kt)
	a = m.M
p6:
	axN = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < axN {
		goto p7
	}
	axO = axN + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = axO
	if axO != 0 {
		goto p7
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
p7:
	axP = 0
	AM = m.G1
	bD1 = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[4])))
	axQ = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[497])))
	bD2 = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[91])))
	bD3 = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[504])))
	bR = Fn9615(m, axP, bD1, axQ, axQ, bD2, bD3)
	a = m.M
	if bR == 0 {
		cp = Z
		cq = 2341
		cr = axP
		goto t
	}
	dR = m.Env.PyDict_New(m)
	a = m.M
	if dR == 0 {
		qr = 0
		J4 = qr
		J5 = qr
		J6 = qr
		J7 = qr
		J8 = qr
		J9 = qr
		goto cp
	}
	axR = m.G1
	bD4 = *(*int32)(unsafe.Add(a, uint32(axR)+uint32(_consts[192])))
	bD5 = *(*int32)(unsafe.Add(a, uint32(axR)+uint32(_consts[193])))
	bD6 = m.Env.PyDict_SetItem(m, dR, bD4, bD5)
	a = m.M
	if bD6 < 0 {
		goto bc
	}
	axS = m.G1
	bD7 = *(*int32)(unsafe.Add(a, uint32(axS)+uint32(_consts[194])))
	bD8 = *(*int32)(unsafe.Add(a, uint32(axS)+uint32(_consts[74])))
	bD9 = m.Env.PyDict_SetItem(m, dR, bD7, bD8)
	a = m.M
	if bD9 < 0 {
		goto bc
	}
	axT = m.G1
	bEa = *(*int32)(unsafe.Add(a, uint32(axT)+uint32(_consts[96])))
	bEb = *(*int32)(unsafe.Add(a, uint32(axT)+uint32(_consts[195])))
	bEc = m.Env.PyDict_SetItem(m, dR, bEa, bEb)
	a = m.M
	if bEc < 0 {
		goto bc
	}
	wB = m.G1
	bEd = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[505])))
	axU = 0
	bEe = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[91])))
	bEf = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[1])))
	bEg = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[506])))
	hZ = Fn9616(m, wB+908736, 2, bEd, axU, bEe, bEf, bEg)
	a = m.M
	if hZ == axU {
		goto bc
	}
	bEh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hZ)+76)) = dR
	wC = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < wC {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = wC + 1
	if wC == 1073741823 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = wC
	if wC != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
dJ:
	kv = Fn9619(m, hZ)
	a = m.M
	if kv == 0 {
		wD = 0
		J4 = wD
		J5 = wD
		J6 = wD
		J7 = hZ
		J8 = wD
		J9 = wD
		goto cp
	}
	axV = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < axV {
		goto p8
	}
	axW = axV + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = axW
	if axW != 0 {
		goto p8
	}
	m.Env.X_Py_Dealloc(m, hZ)
	a = m.M
p8:
	bEi = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	bEj = m.G16
	bEk = m.G1
	axX = *(*int32)(unsafe.Add(a, uint32(bEk)+uint32(_consts[198])))
	if bEi != bEj {
		goto CG
	}
	bEl = m.Env.PyDict_SetItem(m, bR, axX, kv)
	a = m.M
	axY = bEl
CH:
	if 0 <= axY {
		goto CI
	}
	axZ = 0
	aNX = axZ
	aNY = axZ
	aNZ = kv
	goto gH
CG:
	bEm = m.Env.PyObject_SetItem(m, bR, axX, kv)
	a = m.M
	axY = bEm
	goto CH
CI:
	ax0 = *(*int32)(unsafe.Add(a, uint32(kv)))
	if 1073741823 < ax0 {
		goto p9
	}
	ax1 = ax0 + -1
	*(*int32)(unsafe.Add(a, uint32(kv))) = ax1
	if ax1 != 0 {
		goto p9
	}
	m.Env.X_Py_Dealloc(m, kv)
	a = m.M
p9:
	h0 = m.Env.PyDict_New(m)
	a = m.M
	if h0 == 0 {
		kw = 0
		c = bR
		d = b
		e = kw
		f = kw
		g = 2357
		h = kw
		i = kw
		j = kw
		k = kw
		l = kw
		goto a
	}
	ax2 = m.G1
	bEn = *(*int32)(unsafe.Add(a, uint32(ax2)+uint32(_consts[96])))
	bEo = *(*int32)(unsafe.Add(a, uint32(ax2)+uint32(_consts[123])))
	bEp = m.Env.PyDict_SetItem(m, h0, bEn, bEo)
	a = m.M
	if bEp < 0 {
		goto gJ
	}
	wE = m.G1
	Hn = 0
	bEq = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[507])))
	bEr = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[91])))
	bEs = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[1])))
	bEt = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[508])))
	fx = Fn9616(m, wE+908752, Hn, bEq, Hn, bEr, bEs, bEt)
	a = m.M
	if fx == Hn {
		goto gJ
	}
	bEu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fx)+76)) = h0
	wF = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < wF {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(h0))) = wF + 1
	if wF == 1073741823 {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(h0))) = wF
	if wF != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
dK:
	bEv = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	bEw = m.G16
	bEx = m.G1
	ax3 = *(*int32)(unsafe.Add(a, uint32(bEx)+uint32(_consts[212])))
	if bEv != bEw {
		goto CJ
	}
	bEy = m.Env.PyDict_SetItem(m, bR, ax3, fx)
	a = m.M
	ax4 = bEy
CK:
	if 0 <= ax4 {
		goto CL
	}
	wG = 0
	aNQ = wG
	aNR = wG
	aNS = wG
	aNT = fx
	aNU = wG
	aNV = wG
	goto gI
CJ:
	bEz = m.Env.PyObject_SetItem(m, bR, ax3, fx)
	a = m.M
	ax4 = bEz
	goto CK
CL:
	ax5 = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < ax5 {
		goto qa
	}
	ax6 = ax5 + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = ax6
	if ax6 != 0 {
		goto qa
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
qa:
	ax7 = m.G1
	bEA = *(*int32)(unsafe.Add(a, uint32(ax7)+uint32(_consts[4])))
	bEB = *(*int32)(unsafe.Add(a, uint32(ax7)+uint32(_consts[497])))
	bEC = m.G8
	kx = Fn9617(m, bEC, bEB, bEA, bR)
	a = m.M
	if kx == 0 {
		ky = 0
		c = bR
		d = b
		e = ky
		f = ky
		g = 2341
		h = ky
		i = ky
		j = ky
		k = ky
		l = ky
		goto a
	}
	bED = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kx)
	a = m.M
	ax8 = m.G1
	bEE = *(*int32)(unsafe.Add(a, uint32(ax8)+uint32(_consts[1])))
	bEF = *(*int32)(unsafe.Add(a, uint32(ax8)+uint32(_consts[497])))
	bEG = m.Env.PyDict_SetItem(m, bEE, bEF, kx)
	a = m.M
	if !(0 <= bEG) {
		qs = 0
		c = bR
		d = b
		e = qs
		f = qs
		g = 2341
		h = qs
		i = kx
		j = qs
		k = qs
		l = qs
		goto a
	}
	ax9 = *(*int32)(unsafe.Add(a, uint32(kx)))
	if 1073741823 < ax9 {
		goto qb
	}
	aya = ax9 + -1
	*(*int32)(unsafe.Add(a, uint32(kx))) = aya
	if aya != 0 {
		goto qb
	}
	m.Env.X_Py_Dealloc(m, kx)
	a = m.M
qb:
	ayb = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ayb {
		goto qc
	}
	ayc = ayb + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = ayc
	if ayc != 0 {
		goto qc
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
qc:
	ayd = 0
	AN = m.G1
	bEH = *(*int32)(unsafe.Add(a, uint32(AN)+uint32(_consts[4])))
	aye = *(*int32)(unsafe.Add(a, uint32(AN)+uint32(_consts[498])))
	bEI = *(*int32)(unsafe.Add(a, uint32(AN)+uint32(_consts[91])))
	bEJ = *(*int32)(unsafe.Add(a, uint32(AN)+uint32(_consts[509])))
	bS = Fn9615(m, ayd, bEH, aye, aye, bEI, bEJ)
	a = m.M
	if bS == 0 {
		cp = Z
		cq = 2360
		cr = ayd
		goto t
	}
	dS = m.Env.PyDict_New(m)
	a = m.M
	if dS == 0 {
		AO = 0
		aNL = AO
		aNM = AO
		aNN = AO
		aNO = AO
		goto gK
	}
	ayf = m.G1
	bEK = *(*int32)(unsafe.Add(a, uint32(ayf)+uint32(_consts[192])))
	bEL = *(*int32)(unsafe.Add(a, uint32(ayf)+uint32(_consts[193])))
	bEM = m.Env.PyDict_SetItem(m, dS, bEK, bEL)
	a = m.M
	if bEM < 0 {
		goto bd
	}
	ayg = m.G1
	bEN = *(*int32)(unsafe.Add(a, uint32(ayg)+uint32(_consts[194])))
	bEO = *(*int32)(unsafe.Add(a, uint32(ayg)+uint32(_consts[74])))
	bEP = m.Env.PyDict_SetItem(m, dS, bEN, bEO)
	a = m.M
	if bEP < 0 {
		goto bd
	}
	ayh = m.G1
	bEQ = *(*int32)(unsafe.Add(a, uint32(ayh)+uint32(_consts[96])))
	bER = *(*int32)(unsafe.Add(a, uint32(ayh)+uint32(_consts[195])))
	bES = m.Env.PyDict_SetItem(m, dS, bEQ, bER)
	a = m.M
	if bES < 0 {
		goto bd
	}
	wH = m.G1
	bET = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[510])))
	ayi = 0
	bEU = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[91])))
	bEV = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[1])))
	bEW = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[511])))
	h1 = Fn9616(m, wH+908768, 2, bET, ayi, bEU, bEV, bEW)
	a = m.M
	if h1 == ayi {
		goto bd
	}
	bEX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h1)+76)) = dS
	wI = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < wI {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = wI + 1
	if wI == 1073741823 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = wI
	if wI != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
dL:
	kz = Fn9619(m, h1)
	a = m.M
	if kz == 0 {
		Ho = 0
		aNL = Ho
		aNM = Ho
		aNN = h1
		aNO = Ho
		goto gK
	}
	ayj = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < ayj {
		goto qd
	}
	ayk = ayj + -1
	*(*int32)(unsafe.Add(a, uint32(h1))) = ayk
	if ayk != 0 {
		goto qd
	}
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
qd:
	bEY = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	bEZ = m.G16
	bE0 = m.G1
	ayl = *(*int32)(unsafe.Add(a, uint32(bE0)+uint32(_consts[198])))
	if bEY != bEZ {
		goto CM
	}
	bE1 = m.Env.PyDict_SetItem(m, bS, ayl, kz)
	a = m.M
	aym = bE1
CN:
	if 0 <= aym {
		goto CO
	}
	wJ = 0
	JX = wJ
	JY = wJ
	JZ = wJ
	J0 = kz
	J1 = wJ
	J2 = wJ
	goto cq
CM:
	bE2 = m.Env.PyObject_SetItem(m, bS, ayl, kz)
	a = m.M
	aym = bE2
	goto CN
CO:
	ayn = *(*int32)(unsafe.Add(a, uint32(kz)))
	if 1073741823 < ayn {
		goto qe
	}
	ayo = ayn + -1
	*(*int32)(unsafe.Add(a, uint32(kz))) = ayo
	if ayo != 0 {
		goto qe
	}
	m.Env.X_Py_Dealloc(m, kz)
	a = m.M
qe:
	h2 = m.Env.PyDict_New(m)
	a = m.M
	if h2 == 0 {
		kA = 0
		c = bS
		d = b
		e = kA
		f = kA
		g = 2376
		h = kA
		i = kA
		j = kA
		k = kA
		l = kA
		goto a
	}
	ayp = m.G1
	bE3 = *(*int32)(unsafe.Add(a, uint32(ayp)+uint32(_consts[96])))
	bE4 = *(*int32)(unsafe.Add(a, uint32(ayp)+uint32(_consts[123])))
	bE5 = m.Env.PyDict_SetItem(m, h2, bE3, bE4)
	a = m.M
	if bE5 < 0 {
		goto gM
	}
	wK = m.G1
	Hp = 0
	bE6 = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[512])))
	bE7 = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[91])))
	bE8 = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[1])))
	bE9 = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[513])))
	fy = Fn9616(m, wK+908784, Hp, bE6, Hp, bE7, bE8, bE9)
	a = m.M
	if fy == Hp {
		goto gM
	}
	bFa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fy)+76)) = h2
	wL = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < wL {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(h2))) = wL + 1
	if wL == 1073741823 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(h2))) = wL
	if wL != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, h2)
	a = m.M
dM:
	bFb = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	bFc = m.G16
	bFd = m.G1
	ayq = *(*int32)(unsafe.Add(a, uint32(bFd)+uint32(_consts[212])))
	if bFb != bFc {
		goto CP
	}
	bFe = m.Env.PyDict_SetItem(m, bS, ayq, fy)
	a = m.M
	ayr = bFe
CQ:
	if 0 <= ayr {
		goto CR
	}
	wM = 0
	aNF = wM
	aNG = wM
	aNH = fy
	aNI = wM
	aNJ = wM
	aNK = wM
	goto gL
CP:
	bFf = m.Env.PyObject_SetItem(m, bS, ayq, fy)
	a = m.M
	ayr = bFf
	goto CQ
CR:
	ays = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < ays {
		goto qf
	}
	ayt = ays + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = ayt
	if ayt != 0 {
		goto qf
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
qf:
	ayu = m.G1
	bFg = *(*int32)(unsafe.Add(a, uint32(ayu)+uint32(_consts[4])))
	bFh = *(*int32)(unsafe.Add(a, uint32(ayu)+uint32(_consts[498])))
	bFi = m.G8
	kB = Fn9617(m, bFi, bFh, bFg, bS)
	a = m.M
	if kB == 0 {
		kC = 0
		c = bS
		d = b
		e = kC
		f = kC
		g = 2360
		h = kC
		i = kC
		j = kC
		k = kC
		l = kC
		goto a
	}
	bFj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kB)
	a = m.M
	ayv = m.G1
	bFk = *(*int32)(unsafe.Add(a, uint32(ayv)+uint32(_consts[1])))
	bFl = *(*int32)(unsafe.Add(a, uint32(ayv)+uint32(_consts[498])))
	bFm = m.Env.PyDict_SetItem(m, bFk, bFl, kB)
	a = m.M
	if !(0 <= bFm) {
		qt = 0
		c = bS
		d = b
		e = qt
		f = qt
		g = 2360
		h = kB
		i = qt
		j = qt
		k = qt
		l = qt
		goto a
	}
	ayw = *(*int32)(unsafe.Add(a, uint32(kB)))
	if 1073741823 < ayw {
		goto qg
	}
	ayx = ayw + -1
	*(*int32)(unsafe.Add(a, uint32(kB))) = ayx
	if ayx != 0 {
		goto qg
	}
	m.Env.X_Py_Dealloc(m, kB)
	a = m.M
qg:
	ayy = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ayy {
		goto qh
	}
	ayz = ayy + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = ayz
	if ayz != 0 {
		goto qh
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
qh:
	ayA = 0
	AP = m.G1
	bFn = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[4])))
	ayB = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[499])))
	bFo = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[91])))
	bFp = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[514])))
	bT = Fn9615(m, ayA, bFn, ayB, ayB, bFo, bFp)
	a = m.M
	if bT == 0 {
		cp = Z
		cq = 2379
		cr = ayA
		goto t
	}
	dT = m.Env.PyDict_New(m)
	a = m.M
	if dT == 0 {
		qu = 0
		JR = qu
		JS = qu
		JT = qu
		JU = qu
		JV = qu
		JW = qu
		goto cr
	}
	ayC = m.G1
	bFq = *(*int32)(unsafe.Add(a, uint32(ayC)+uint32(_consts[192])))
	bFr = *(*int32)(unsafe.Add(a, uint32(ayC)+uint32(_consts[193])))
	bFs = m.Env.PyDict_SetItem(m, dT, bFq, bFr)
	a = m.M
	if bFs < 0 {
		goto be
	}
	ayD = m.G1
	bFt = *(*int32)(unsafe.Add(a, uint32(ayD)+uint32(_consts[194])))
	bFu = *(*int32)(unsafe.Add(a, uint32(ayD)+uint32(_consts[74])))
	bFv = m.Env.PyDict_SetItem(m, dT, bFt, bFu)
	a = m.M
	if bFv < 0 {
		goto be
	}
	ayE = m.G1
	bFw = *(*int32)(unsafe.Add(a, uint32(ayE)+uint32(_consts[96])))
	bFx = *(*int32)(unsafe.Add(a, uint32(ayE)+uint32(_consts[195])))
	bFy = m.Env.PyDict_SetItem(m, dT, bFw, bFx)
	a = m.M
	if bFy < 0 {
		goto be
	}
	wN = m.G1
	bFz = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[515])))
	ayF = 0
	bFA = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[91])))
	bFB = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[1])))
	bFC = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[516])))
	h3 = Fn9616(m, wN+908800, 2, bFz, ayF, bFA, bFB, bFC)
	a = m.M
	if h3 == ayF {
		goto be
	}
	bFD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h3)+76)) = dT
	wO = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < wO {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = wO + 1
	if wO == 1073741823 {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = wO
	if wO != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
dN:
	kD = Fn9619(m, h3)
	a = m.M
	if kD == 0 {
		wP = 0
		JR = wP
		JS = wP
		JT = wP
		JU = h3
		JV = wP
		JW = wP
		goto cr
	}
	ayG = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < ayG {
		goto qi
	}
	ayH = ayG + -1
	*(*int32)(unsafe.Add(a, uint32(h3))) = ayH
	if ayH != 0 {
		goto qi
	}
	m.Env.X_Py_Dealloc(m, h3)
	a = m.M
qi:
	bFE = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	bFF = m.G16
	bFG = m.G1
	ayI = *(*int32)(unsafe.Add(a, uint32(bFG)+uint32(_consts[198])))
	if bFE != bFF {
		goto CS
	}
	bFH = m.Env.PyDict_SetItem(m, bT, ayI, kD)
	a = m.M
	ayJ = bFH
CT:
	if 0 <= ayJ {
		goto CU
	}
	ayK = 0
	aNC = ayK
	aND = ayK
	aNE = kD
	goto gN
CS:
	bFI = m.Env.PyObject_SetItem(m, bT, ayI, kD)
	a = m.M
	ayJ = bFI
	goto CT
CU:
	ayL = *(*int32)(unsafe.Add(a, uint32(kD)))
	if 1073741823 < ayL {
		goto qj
	}
	ayM = ayL + -1
	*(*int32)(unsafe.Add(a, uint32(kD))) = ayM
	if ayM != 0 {
		goto qj
	}
	m.Env.X_Py_Dealloc(m, kD)
	a = m.M
qj:
	h4 = m.Env.PyDict_New(m)
	a = m.M
	if h4 == 0 {
		kE = 0
		c = bT
		d = b
		e = kE
		f = kE
		g = 2395
		h = kE
		i = kE
		j = kE
		k = kE
		l = kE
		goto a
	}
	ayN = m.G1
	bFJ = *(*int32)(unsafe.Add(a, uint32(ayN)+uint32(_consts[96])))
	bFK = *(*int32)(unsafe.Add(a, uint32(ayN)+uint32(_consts[123])))
	bFL = m.Env.PyDict_SetItem(m, h4, bFJ, bFK)
	a = m.M
	if bFL < 0 {
		goto gP
	}
	wQ = m.G1
	Hq = 0
	bFM = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[517])))
	bFN = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[91])))
	bFO = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[1])))
	bFP = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[518])))
	fz = Fn9616(m, wQ+908816, Hq, bFM, Hq, bFN, bFO, bFP)
	a = m.M
	if fz == Hq {
		goto gP
	}
	bFQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fz)+76)) = h4
	wR = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < wR {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(h4))) = wR + 1
	if wR == 1073741823 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(h4))) = wR
	if wR != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, h4)
	a = m.M
dO:
	bFR = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	bFS = m.G16
	bFT = m.G1
	ayO = *(*int32)(unsafe.Add(a, uint32(bFT)+uint32(_consts[212])))
	if bFR != bFS {
		goto CV
	}
	bFU = m.Env.PyDict_SetItem(m, bT, ayO, fz)
	a = m.M
	ayP = bFU
CW:
	if 0 <= ayP {
		goto CX
	}
	wS = 0
	aNv = wS
	aNw = wS
	aNx = wS
	aNy = fz
	aNz = wS
	aNA = wS
	goto gO
CV:
	bFV = m.Env.PyObject_SetItem(m, bT, ayO, fz)
	a = m.M
	ayP = bFV
	goto CW
CX:
	ayQ = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < ayQ {
		goto qk
	}
	ayR = ayQ + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = ayR
	if ayR != 0 {
		goto qk
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
qk:
	ayS = m.G1
	bFW = *(*int32)(unsafe.Add(a, uint32(ayS)+uint32(_consts[4])))
	bFX = *(*int32)(unsafe.Add(a, uint32(ayS)+uint32(_consts[499])))
	bFY = m.G8
	kF = Fn9617(m, bFY, bFX, bFW, bT)
	a = m.M
	if kF == 0 {
		kG = 0
		c = bT
		d = b
		e = kG
		f = kG
		g = 2379
		h = kG
		i = kG
		j = kG
		k = kG
		l = kG
		goto a
	}
	bFZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kF)
	a = m.M
	ayT = m.G1
	bF0 = *(*int32)(unsafe.Add(a, uint32(ayT)+uint32(_consts[1])))
	bF1 = *(*int32)(unsafe.Add(a, uint32(ayT)+uint32(_consts[499])))
	bF2 = m.Env.PyDict_SetItem(m, bF0, bF1, kF)
	a = m.M
	if !(0 <= bF2) {
		qv = 0
		c = bT
		d = b
		e = qv
		f = qv
		g = 2379
		h = qv
		i = kF
		j = qv
		k = qv
		l = qv
		goto a
	}
	ayU = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < ayU {
		goto ql
	}
	ayV = ayU + -1
	*(*int32)(unsafe.Add(a, uint32(kF))) = ayV
	if ayV != 0 {
		goto ql
	}
	m.Env.X_Py_Dealloc(m, kF)
	a = m.M
ql:
	ayW = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ayW {
		goto au
	}
	ayX = ayW + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = ayX
	if ayX != 0 {
		goto au
	}
	ayY = bT
	goto pN
Cy:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qw
	bv = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if bv == 0 {
		kH = 0
		c = qw
		d = b
		e = kH
		f = kH
		g = 2402
		h = kH
		i = kH
		j = kH
		k = kH
		l = kH
		goto a
	}
	ayZ = *(*int32)(unsafe.Add(a, uint32(qw)))
	if 1073741823 < ayZ {
		goto qm
	}
	ay0 = ayZ + -1
	*(*int32)(unsafe.Add(a, uint32(qw))) = ay0
	if ay0 != 0 {
		goto qm
	}
	m.Env.X_Py_Dealloc(m, qw)
	a = m.M
qm:
	ay1 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ay1 {
		goto CY
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ay1 + 1
CY:
	bw = Fn9613(m, bv)
	a = m.M
	if bw == 0 {
		qx = 0
		c = bv
		d = b
		e = qx
		f = qx
		g = 2402
		h = qx
		i = bv
		j = qx
		k = qx
		l = qx
		goto a
	}
	ay2 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ay2 {
		goto qn
	}
	ay3 = ay2 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ay3
	if ay3 != 0 {
		goto qn
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
qn:
	ay4 = 1
	ca = Fn9614(m, bw)
	a = m.M
	if ca == 0 {
		wT = 0
		p = wT
		n = b
		w = ay4
		q = wT
		x = 2402
		r = bv
		s = wT
		t = wT
		u = wT
		v = bw
		goto b
	}
	Hr = m.G1
	ay5 = *(*int32)(unsafe.Add(a, uint32(Hr)+uint32(_consts[519])))
	bF5 = *(*int32)(unsafe.Add(a, uint32(Hr)+uint32(_consts[91])))
	bF6 = *(*int32)(unsafe.Add(a, uint32(Hr)+uint32(_consts[520])))
	aC = Fn9615(m, ca, bw, ay5, ay5, bF5, bF6)
	a = m.M
	if aC == 0 {
		AQ = 0
		BH = AQ
		BI = AQ
		BJ = bv
		BK = AQ
		BL = AQ
		goto bf
	}
	if bw == bv {
		goto CZ
	}
	bF7 = m.G1
	bF8 = m.Env.PyDict_SetItemString(m, aC, bF7+96495, bv)
	a = m.M
	if !(0 <= bF8) {
		Hs = 0
		BH = Hs
		BI = aC
		BJ = bv
		BK = Hs
		BL = Hs
		goto bf
	}
CZ:
	ay6 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ay6 {
		goto qo
	}
	ay7 = ay6 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ay7
	if ay7 != 0 {
		goto qo
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
qo:
	fA = m.Env.PyDict_New(m)
	a = m.M
	if fA != 0 {
		goto C0
	}
	AR = 0
	azh = AR
	azi = AR
	azj = AR
	azk = AR
C1:
	c = ca
	d = b
	e = azh
	f = aC
	g = 2405
	h = bw
	i = azi
	j = 0
	k = azj
	l = azk
	goto a
C2:
	azl = *(*int32)(unsafe.Add(a, uint32(kI)))
	if 1073741823 < azl {
		goto qp
	}
	azm = azl + -1
	*(*int32)(unsafe.Add(a, uint32(kI))) = azm
	if azm != 0 {
		goto qp
	}
	m.Env.X_Py_Dealloc(m, kI)
	a = m.M
qp:
	fB = m.Env.PyDict_New(m)
	a = m.M
	if fB != 0 {
		goto C3
	}
	AS = 0
	azw = AS
	azx = AS
	azy = AS
	azz = AS
C4:
	c = ca
	d = b
	e = azw
	f = aC
	g = 2417
	h = bw
	i = azx
	j = 0
	k = azy
	l = azz
	goto a
C0:
	ay8 = m.G1
	bF9 = *(*int32)(unsafe.Add(a, uint32(ay8)+uint32(_consts[521])))
	bGa = *(*int32)(unsafe.Add(a, uint32(ay8)+uint32(_consts[369])))
	bGb = m.Env.PyDict_SetItem(m, fA, bF9, bGa)
	a = m.M
	if bGb < 0 {
		goto cs
	}
	ay9 = m.G1
	bGc = *(*int32)(unsafe.Add(a, uint32(ay9)+uint32(_consts[96])))
	bGd = *(*int32)(unsafe.Add(a, uint32(ay9)+uint32(_consts[369])))
	bGe = m.Env.PyDict_SetItem(m, fA, bGc, bGd)
	a = m.M
	if bGe < 0 {
		goto cs
	}
	wU = m.G1
	bGf = *(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[522])))
	aza = 0
	bGg = *(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[91])))
	bGh = *(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[1])))
	bGi = *(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[523])))
	h5 = Fn9616(m, wU+908832, 2, bGf, aza, bGg, bGh, bGi)
	a = m.M
	if h5 == aza {
		goto cs
	}
	bGj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h5)+76)) = fA
	wV = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < wV {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(fA))) = wV + 1
	if wV == 1073741823 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(fA))) = wV
	if wV != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
dP:
	kI = Fn9619(m, h5)
	a = m.M
	if kI == 0 {
		JN = 0
		JO = h5
		JP = 2405
		goto ct
	}
	azb = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < azb {
		goto qq
	}
	azc = azb + -1
	*(*int32)(unsafe.Add(a, uint32(h5))) = azc
	if azc != 0 {
		goto qq
	}
	m.Env.X_Py_Dealloc(m, h5)
	a = m.M
qq:
	bGk = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	bGl = m.G16
	bGm = m.G1
	azd = *(*int32)(unsafe.Add(a, uint32(bGm)+uint32(_consts[524])))
	if bGk != bGl {
		goto C5
	}
	bGn = m.Env.PyDict_SetItem(m, aC, azd, kI)
	a = m.M
	aze = bGn
C6:
	azf = 0
	if azf <= aze {
		goto C2
	}
	azg = 0
	azh = azg
	azi = kI
	azj = azf
	azk = azg
	goto C1
C5:
	bGo = m.Env.PyObject_SetItem(m, aC, azd, kI)
	a = m.M
	aze = bGo
	goto C6
C7:
	azA = *(*int32)(unsafe.Add(a, uint32(kJ)))
	if 1073741823 < azA {
		goto qr
	}
	azB = azA + -1
	*(*int32)(unsafe.Add(a, uint32(kJ))) = azB
	if azB != 0 {
		goto qr
	}
	m.Env.X_Py_Dealloc(m, kJ)
	a = m.M
qr:
	h7 = m.Env.PyDict_New(m)
	a = m.M
	if h7 != 0 {
		goto C8
	}
	AT = 0
	azK = AT
	azL = AT
	azM = AT
	azN = AT
C9:
	c = ca
	d = b
	e = azK
	f = aC
	g = 2429
	h = bw
	i = azL
	j = 0
	k = azM
	l = azN
	goto a
C3:
	azn = m.G1
	bGp = *(*int32)(unsafe.Add(a, uint32(azn)+uint32(_consts[314])))
	bGq = *(*int32)(unsafe.Add(a, uint32(azn)+uint32(_consts[369])))
	bGr = m.Env.PyDict_SetItem(m, fB, bGp, bGq)
	a = m.M
	if bGr < 0 {
		goto cu
	}
	azo = m.G1
	bGs = *(*int32)(unsafe.Add(a, uint32(azo)+uint32(_consts[96])))
	bGt = *(*int32)(unsafe.Add(a, uint32(azo)+uint32(_consts[369])))
	bGu = m.Env.PyDict_SetItem(m, fB, bGs, bGt)
	a = m.M
	if bGu < 0 {
		goto cu
	}
	wW = m.G1
	bGv = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[525])))
	azp = 0
	bGw = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[91])))
	bGx = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[1])))
	bGy = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[526])))
	h6 = Fn9616(m, wW+908848, 2, bGv, azp, bGw, bGx, bGy)
	a = m.M
	if h6 == azp {
		goto cu
	}
	bGz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h6)+76)) = fB
	wX = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < wX {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = wX + 1
	if wX == 1073741823 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = wX
	if wX != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
dQ:
	kJ = Fn9619(m, h6)
	a = m.M
	if kJ == 0 {
		JN = 0
		JO = h6
		JP = 2417
		goto ct
	}
	azq = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < azq {
		goto qs
	}
	azr = azq + -1
	*(*int32)(unsafe.Add(a, uint32(h6))) = azr
	if azr != 0 {
		goto qs
	}
	m.Env.X_Py_Dealloc(m, h6)
	a = m.M
qs:
	bGA = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	bGB = m.G16
	bGC = m.G1
	azs = *(*int32)(unsafe.Add(a, uint32(bGC)+uint32(_consts[527])))
	if bGA != bGB {
		goto Da
	}
	bGD = m.Env.PyDict_SetItem(m, aC, azs, kJ)
	a = m.M
	azt = bGD
Db:
	azu = 0
	if azu <= azt {
		goto C7
	}
	azv = 0
	azw = azv
	azx = kJ
	azy = azu
	azz = azv
	goto C4
Da:
	bGE = m.Env.PyObject_SetItem(m, aC, azs, kJ)
	a = m.M
	azt = bGE
	goto Db
Dc:
	azO = *(*int32)(unsafe.Add(a, uint32(kK)))
	if 1073741823 < azO {
		goto qt
	}
	azP = azO + -1
	*(*int32)(unsafe.Add(a, uint32(kK))) = azP
	if azP != 0 {
		goto qt
	}
	m.Env.X_Py_Dealloc(m, kK)
	a = m.M
qt:
	bGS = m.G1
	bGT = *(*int32)(unsafe.Add(a, uint32(bGS)+uint32(_consts[519])))
	kL = Fn9617(m, ca, bGT, bw, aC)
	a = m.M
	if kL != 0 {
		goto Dd
	}
	AU = 0
	BH = AU
	BI = aC
	BJ = AU
	BK = AU
	BL = AU
	goto bf
C8:
	azC = m.G1
	bGF = *(*int32)(unsafe.Add(a, uint32(azC)+uint32(_consts[96])))
	bGG = *(*int32)(unsafe.Add(a, uint32(azC)+uint32(_consts[123])))
	bGH = m.Env.PyDict_SetItem(m, h7, bGF, bGG)
	a = m.M
	if bGH < 0 {
		goto gQ
	}
	wY = m.G1
	bGI = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[528])))
	azD = 0
	bGJ = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[91])))
	bGK = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[1])))
	bGL = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[529])))
	h8 = Fn9616(m, wY+908864, 2, bGI, azD, bGJ, bGK, bGL)
	a = m.M
	if h8 == azD {
		goto gQ
	}
	bGM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h8)+76)) = h7
	wZ = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < wZ {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(h7))) = wZ + 1
	if wZ == 1073741823 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(h7))) = wZ
	if wZ != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, h7)
	a = m.M
dR:
	kK = Fn9619(m, h8)
	a = m.M
	if kK == 0 {
		JN = 0
		JO = h8
		JP = 2429
		goto ct
	}
	azE = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < azE {
		goto qu
	}
	azF = azE + -1
	*(*int32)(unsafe.Add(a, uint32(h8))) = azF
	if azF != 0 {
		goto qu
	}
	m.Env.X_Py_Dealloc(m, h8)
	a = m.M
qu:
	bGN = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	bGO = m.G16
	bGP = m.G1
	azG = *(*int32)(unsafe.Add(a, uint32(bGP)+uint32(_consts[530])))
	if bGN != bGO {
		goto De
	}
	bGQ = m.Env.PyDict_SetItem(m, aC, azG, kK)
	a = m.M
	azH = bGQ
Df:
	azI = 0
	if azI <= azH {
		goto Dc
	}
	azJ = 0
	azK = azJ
	azL = kK
	azM = azI
	azN = azJ
	goto C9
De:
	bGR = m.Env.PyObject_SetItem(m, aC, azG, kK)
	a = m.M
	azH = bGR
	goto Df
Dd:
	bGU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kL)
	a = m.M
	azQ = m.G1
	bGV = *(*int32)(unsafe.Add(a, uint32(azQ)+uint32(_consts[1])))
	bGW = *(*int32)(unsafe.Add(a, uint32(azQ)+uint32(_consts[519])))
	bGX = m.Env.PyDict_SetItem(m, bGV, bGW, kL)
	a = m.M
	if !(0 <= bGX) {
		Ht = 0
		BH = Ht
		BI = aC
		BJ = kL
		BK = Ht
		BL = Ht
		goto bf
	}
	azR = *(*int32)(unsafe.Add(a, uint32(kL)))
	if 1073741823 < azR {
		goto qv
	}
	azS = azR + -1
	*(*int32)(unsafe.Add(a, uint32(kL))) = azS
	if azS != 0 {
		goto qv
	}
	m.Env.X_Py_Dealloc(m, kL)
	a = m.M
qv:
	azT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < azT {
		goto qw
	}
	azU = azT + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = azU
	if azU != 0 {
		goto qw
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
qw:
	azV = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < azV {
		goto qx
	}
	azW = azV + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = azW
	if azW != 0 {
		goto qx
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
qx:
	azX = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < azX {
		goto qy
	}
	azY = azX + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = azY
	if azY != 0 {
		goto qy
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
qy:
	azZ = 2439
	bGY = m.G1
	bGZ = *(*int32)(unsafe.Add(a, uint32(bGY)+uint32(_consts[519])))
	qy = Fn9611(m, bGZ)
	a = m.M
	if qy == 0 {
		aM = ay4
		aN = azZ
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qy
	w0 = 1
	bZ = m.Env.PyTuple_FromArray(m, b+64, w0)
	a = m.M
	if bZ == 0 {
		qz = 0
		p = qz
		n = b
		w = w0
		q = qz
		x = azZ
		r = qz
		s = qz
		t = qz
		u = qz
		v = qy
		goto b
	}
	az0 = *(*int32)(unsafe.Add(a, uint32(qy)))
	if 1073741823 < az0 {
		goto qz
	}
	az1 = az0 + -1
	*(*int32)(unsafe.Add(a, uint32(qy))) = az1
	if az1 != 0 {
		goto qz
	}
	m.Env.X_Py_Dealloc(m, qy)
	a = m.M
qz:
	az2 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < az2 {
		goto Dg
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = az2 + 1
Dg:
	bd = Fn9613(m, bZ)
	a = m.M
	if bd == 0 {
		qA = 0
		c = bZ
		d = b
		e = qA
		f = qA
		g = 2439
		h = bZ
		i = qA
		j = qA
		k = qA
		l = qA
		goto a
	}
	az3 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < az3 {
		goto qA
	}
	az4 = az3 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = az4
	if az4 != 0 {
		goto qA
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
qA:
	bx = Fn9614(m, bd)
	a = m.M
	if bx == 0 {
		az5 = 0
		aNo = az5
		aNp = az5
		goto gS
	}
	Hu = m.G1
	az6 = *(*int32)(unsafe.Add(a, uint32(Hu)+uint32(_consts[531])))
	bG0 = *(*int32)(unsafe.Add(a, uint32(Hu)+uint32(_consts[91])))
	bG1 = *(*int32)(unsafe.Add(a, uint32(Hu)+uint32(_consts[532])))
	aD = Fn9615(m, bx, bd, az6, az6, bG0, bG1)
	a = m.M
	if aD == 0 {
		aNo = 0
		aNp = bx
		goto gS
	}
	if bd == bZ {
		goto Dh
	}
	bG2 = m.G1
	bG3 = m.Env.PyDict_SetItemString(m, aD, bG2+96495, bZ)
	a = m.M
	if !(0 <= bG3) {
		Hv = 0
		aNq = Hv
		aNr = bx
		aNs = aD
		aNt = Hv
		aNu = Hv
		goto gR
	}
Dh:
	az7 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < az7 {
		goto qB
	}
	az8 = az7 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = az8
	if az8 != 0 {
		goto qB
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
qB:
	fC = m.Env.PyDict_New(m)
	a = m.M
	if fC == 0 {
		BA = 0
		BB = 2442
		goto bg
	}
	az9 = m.G1
	bG4 = *(*int32)(unsafe.Add(a, uint32(az9)+uint32(_consts[521])))
	bG5 = *(*int32)(unsafe.Add(a, uint32(az9)+uint32(_consts[369])))
	bG6 = m.Env.PyDict_SetItem(m, fC, bG4, bG5)
	a = m.M
	if bG6 < 0 {
		goto cv
	}
	aAa = m.G1
	bG7 = *(*int32)(unsafe.Add(a, uint32(aAa)+uint32(_consts[96])))
	bG8 = *(*int32)(unsafe.Add(a, uint32(aAa)+uint32(_consts[369])))
	bG9 = m.Env.PyDict_SetItem(m, fC, bG7, bG8)
	a = m.M
	if bG9 < 0 {
		goto cv
	}
	w1 = m.G1
	bHa = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[533])))
	aAb = 0
	bHb = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[91])))
	bHc = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[1])))
	bHd = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[534])))
	h9 = Fn9616(m, w1+908880, 2, bHa, aAb, bHb, bHc, bHd)
	a = m.M
	if h9 == aAb {
		goto cv
	}
	bHe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h9)+76)) = fC
	w2 = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < w2 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(fC))) = w2 + 1
	if w2 == 1073741823 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(fC))) = w2
	if w2 != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
dS:
	kM = Fn9619(m, h9)
	a = m.M
	if kM == 0 {
		aAc = 0
		JH = aAc
		JI = aAc
		JJ = h9
		JK = 2442
		goto cw
	}
	aAd = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < aAd {
		goto qC
	}
	aAe = aAd + -1
	*(*int32)(unsafe.Add(a, uint32(h9))) = aAe
	if aAe != 0 {
		goto qC
	}
	m.Env.X_Py_Dealloc(m, h9)
	a = m.M
qC:
	bHf = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	bHg = m.G16
	bHh = m.G1
	aAf = *(*int32)(unsafe.Add(a, uint32(bHh)+uint32(_consts[524])))
	if bHf != bHg {
		goto Di
	}
	bHi = m.Env.PyDict_SetItem(m, aD, aAf, kM)
	a = m.M
	aAg = bHi
Dj:
	aAh = 0
	if aAh <= aAg {
		goto Dk
	}
	Hw = 0
	c = kM
	d = b
	e = Hw
	f = bd
	g = 2442
	h = bx
	i = aD
	j = Hw
	k = aAh
	l = Hw
	goto a
Di:
	bHj = m.Env.PyObject_SetItem(m, aD, aAf, kM)
	a = m.M
	aAg = bHj
	goto Dj
Dk:
	aAi = *(*int32)(unsafe.Add(a, uint32(kM)))
	if 1073741823 < aAi {
		goto qD
	}
	aAj = aAi + -1
	*(*int32)(unsafe.Add(a, uint32(kM))) = aAj
	if aAj != 0 {
		goto qD
	}
	m.Env.X_Py_Dealloc(m, kM)
	a = m.M
qD:
	fD = m.Env.PyDict_New(m)
	a = m.M
	if fD == 0 {
		BA = 0
		BB = 2457
		goto bg
	}
	aAk = m.G1
	bHk = *(*int32)(unsafe.Add(a, uint32(aAk)+uint32(_consts[314])))
	bHl = *(*int32)(unsafe.Add(a, uint32(aAk)+uint32(_consts[369])))
	bHm = m.Env.PyDict_SetItem(m, fD, bHk, bHl)
	a = m.M
	if bHm < 0 {
		goto cx
	}
	aAl = m.G1
	bHn = *(*int32)(unsafe.Add(a, uint32(aAl)+uint32(_consts[96])))
	bHo = *(*int32)(unsafe.Add(a, uint32(aAl)+uint32(_consts[369])))
	bHp = m.Env.PyDict_SetItem(m, fD, bHn, bHo)
	a = m.M
	if bHp < 0 {
		goto cx
	}
	w3 = m.G1
	bHq = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[535])))
	aAm = 0
	bHr = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[91])))
	bHs = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[1])))
	bHt = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[536])))
	ia = Fn9616(m, w3+908896, 2, bHq, aAm, bHr, bHs, bHt)
	a = m.M
	if ia == aAm {
		goto cx
	}
	bHu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ia)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ia)+76)) = fD
	w4 = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < w4 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(fD))) = w4 + 1
	if w4 == 1073741823 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(fD))) = w4
	if w4 != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
dT:
	kN = Fn9619(m, ia)
	a = m.M
	if kN == 0 {
		aAn = 0
		JH = aAn
		JI = aAn
		JJ = ia
		JK = 2457
		goto cw
	}
	aAo = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < aAo {
		goto qE
	}
	aAp = aAo + -1
	*(*int32)(unsafe.Add(a, uint32(ia))) = aAp
	if aAp != 0 {
		goto qE
	}
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
qE:
	bHv = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	bHw = m.G16
	bHx = m.G1
	aAq = *(*int32)(unsafe.Add(a, uint32(bHx)+uint32(_consts[527])))
	if bHv != bHw {
		goto Dl
	}
	bHy = m.Env.PyDict_SetItem(m, aD, aAq, kN)
	a = m.M
	aAr = bHy
Dm:
	aAs = 0
	if aAs <= aAr {
		goto Dn
	}
	Hx = 0
	c = kN
	d = b
	e = Hx
	f = bd
	g = 2457
	h = bx
	i = aD
	j = Hx
	k = aAs
	l = Hx
	goto a
Dl:
	bHz = m.Env.PyObject_SetItem(m, aD, aAq, kN)
	a = m.M
	aAr = bHz
	goto Dm
Dn:
	aAt = *(*int32)(unsafe.Add(a, uint32(kN)))
	if 1073741823 < aAt {
		goto qF
	}
	aAu = aAt + -1
	*(*int32)(unsafe.Add(a, uint32(kN))) = aAu
	if aAu != 0 {
		goto qF
	}
	m.Env.X_Py_Dealloc(m, kN)
	a = m.M
qF:
	ib = m.Env.PyDict_New(m)
	a = m.M
	if ib == 0 {
		BA = 0
		BB = 2469
		goto bg
	}
	aAv = m.G1
	bHA = *(*int32)(unsafe.Add(a, uint32(aAv)+uint32(_consts[96])))
	bHB = *(*int32)(unsafe.Add(a, uint32(aAv)+uint32(_consts[537])))
	bHC = m.Env.PyDict_SetItem(m, ib, bHA, bHB)
	a = m.M
	if bHC < 0 {
		goto gT
	}
	w5 = m.G1
	bHD = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[538])))
	aAw = 0
	bHE = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[91])))
	bHF = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[1])))
	bHG = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[539])))
	ic = Fn9616(m, w5+908912, 2, bHD, aAw, bHE, bHF, bHG)
	a = m.M
	if ic == aAw {
		goto gT
	}
	bHH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ic)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ic)+76)) = ib
	w6 = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < w6 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(ib))) = w6 + 1
	if w6 == 1073741823 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(ib))) = w6
	if w6 != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
dU:
	kO = Fn9619(m, ic)
	a = m.M
	if kO == 0 {
		aAx = 0
		JH = aAx
		JI = aAx
		JJ = ic
		JK = 2469
		goto cw
	}
	aAy = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < aAy {
		goto qG
	}
	aAz = aAy + -1
	*(*int32)(unsafe.Add(a, uint32(ic))) = aAz
	if aAz != 0 {
		goto qG
	}
	m.Env.X_Py_Dealloc(m, ic)
	a = m.M
qG:
	bHI = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	bHJ = m.G16
	bHK = m.G1
	aAA = *(*int32)(unsafe.Add(a, uint32(bHK)+uint32(_consts[530])))
	if bHI != bHJ {
		goto Do
	}
	bHL = m.Env.PyDict_SetItem(m, aD, aAA, kO)
	a = m.M
	aAB = bHL
Dp:
	aAC = 0
	if aAC <= aAB {
		goto Dq
	}
	Hy = 0
	c = kO
	d = b
	e = Hy
	f = bd
	g = 2469
	h = bx
	i = aD
	j = Hy
	k = aAC
	l = Hy
	goto a
Do:
	bHM = m.Env.PyObject_SetItem(m, aD, aAA, kO)
	a = m.M
	aAB = bHM
	goto Dp
Dq:
	aAD = *(*int32)(unsafe.Add(a, uint32(kO)))
	if 1073741823 < aAD {
		goto qH
	}
	aAE = aAD + -1
	*(*int32)(unsafe.Add(a, uint32(kO))) = aAE
	if aAE != 0 {
		goto qH
	}
	m.Env.X_Py_Dealloc(m, kO)
	a = m.M
qH:
	bHN = m.G1
	bHO = *(*int32)(unsafe.Add(a, uint32(bHN)+uint32(_consts[531])))
	kP = Fn9617(m, bx, bHO, bd, aD)
	a = m.M
	if kP == 0 {
		BA = 0
		BB = 2439
		goto bg
	}
	bHP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kP)
	a = m.M
	aAF = 0
	aAG = m.G1
	bHQ = *(*int32)(unsafe.Add(a, uint32(aAG)+uint32(_consts[1])))
	bHR = *(*int32)(unsafe.Add(a, uint32(aAG)+uint32(_consts[531])))
	bHS = m.Env.PyDict_SetItem(m, bHQ, bHR, kP)
	a = m.M
	if !(aAF <= bHS) {
		Hz = 0
		c = kP
		d = b
		e = Hz
		f = bd
		g = 2439
		h = bx
		i = aD
		j = Hz
		k = aAF
		l = Hz
		goto a
	}
	aAH = *(*int32)(unsafe.Add(a, uint32(kP)))
	if 1073741823 < aAH {
		goto qI
	}
	aAI = aAH + -1
	*(*int32)(unsafe.Add(a, uint32(kP))) = aAI
	if aAI != 0 {
		goto qI
	}
	m.Env.X_Py_Dealloc(m, kP)
	a = m.M
qI:
	aAJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aAJ {
		goto qJ
	}
	aAK = aAJ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = aAK
	if aAK != 0 {
		goto qJ
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
qJ:
	aAL = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < aAL {
		goto qK
	}
	aAM = aAL + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = aAM
	if aAM != 0 {
		goto qK
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
qK:
	aAN = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < aAN {
		goto qL
	}
	aAO = aAN + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = aAO
	if aAO != 0 {
		goto qL
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
qL:
	bHT = m.G1
	aAP = *(*int32)(unsafe.Add(a, uint32(bHT)+uint32(_consts[540])))
	bHU = m.G31
	bHV = *(*int32)(unsafe.Add(a, uint32(bHU)+4))
	aAQ = *(*int32)(unsafe.Add(a, uint32(bHV)+72))
	if aAQ == 0 {
		goto Dr
	}
	bHW = m.G31
	bHX = m.T0[aAQ].(func(*base.Module, int32, int32) int32)(m, bHW, aAP)
	a = m.M
	kQ = bHX
Ds:
	if kQ != 0 {
		goto Dt
	}
	cp = w0
	cq = 2479
	cr = 0
	goto t
Dr:
	bHY = m.G31
	bHZ = m.Env.PyObject_GetAttr(m, bHY, aAP)
	a = m.M
	kQ = bHZ
	goto Ds
Dt:
	aAR = 0
	bH0 = m.G1
	bH1 = *(*int32)(unsafe.Add(a, uint32(bH0)+uint32(_consts[541])))
	qB = Fn9624(m, kQ, bH1, aAR)
	a = m.M
	if qB == 0 {
		qC = 0
		Q = b
		R = aAR
		S = qC
		N = kQ
		T = 2479
		U = qC
		V = qC
		W = qC
		X = qC
		Y = qC
		goto d
	}
	aAS = *(*int32)(unsafe.Add(a, uint32(kQ)))
	if 1073741823 < aAS {
		goto qM
	}
	aAT = aAS + -1
	*(*int32)(unsafe.Add(a, uint32(kQ))) = aAT
	if aAT != 0 {
		goto qM
	}
	m.Env.X_Py_Dealloc(m, kQ)
	a = m.M
qM:
	aAU = 0
	aAV = m.G1
	bH2 = *(*int32)(unsafe.Add(a, uint32(aAV)+uint32(_consts[1])))
	bH3 = *(*int32)(unsafe.Add(a, uint32(aAV)+uint32(_consts[542])))
	bH4 = m.Env.PyDict_SetItem(m, bH2, bH3, qB)
	a = m.M
	if !(aAU <= bH4) {
		w7 = 0
		p = w7
		n = b
		w = w0
		q = w7
		x = 2479
		r = w7
		s = w7
		t = aAU
		u = w7
		v = qB
		goto b
	}
	aAW = *(*int32)(unsafe.Add(a, uint32(qB)))
	if 1073741823 < aAW {
		goto qN
	}
	aAX = aAW + -1
	*(*int32)(unsafe.Add(a, uint32(qB))) = aAX
	if aAX != 0 {
		goto qN
	}
	m.Env.X_Py_Dealloc(m, qB)
	a = m.M
qN:
	aAY = 2482
	bH5 = m.G1
	bH6 = *(*int32)(unsafe.Add(a, uint32(bH5)+uint32(_consts[519])))
	qD = Fn9611(m, bH6)
	a = m.M
	if qD == 0 {
		aM = w0
		aN = aAY
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qD
	o = 1
	b0 = m.Env.PyTuple_FromArray(m, b+64, o)
	a = m.M
	if b0 == 0 {
		qE = 0
		p = qE
		n = b
		w = o
		q = qE
		x = aAY
		r = qE
		s = qE
		t = qE
		u = qE
		v = qD
		goto b
	}
	aAZ = *(*int32)(unsafe.Add(a, uint32(qD)))
	if 1073741823 < aAZ {
		goto qO
	}
	aA0 = aAZ + -1
	*(*int32)(unsafe.Add(a, uint32(qD))) = aA0
	if aA0 != 0 {
		goto qO
	}
	m.Env.X_Py_Dealloc(m, qD)
	a = m.M
qO:
	aA1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < aA1 {
		goto Du
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = aA1 + 1
Du:
	bb = Fn9613(m, b0)
	a = m.M
	if bb == 0 {
		w8 = 0
		JA = w8
		JB = 2482
		JC = b0
		JD = w8
		JE = w8
		JF = w8
		JG = w8
		goto cy
	}
	aA2 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < aA2 {
		goto qP
	}
	aA3 = aA2 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = aA3
	if aA3 != 0 {
		goto qP
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
qP:
	bU = Fn9614(m, bb)
	a = m.M
	if bU == 0 {
		w9 = 0
		JA = w9
		JB = 2482
		JC = w9
		JD = bb
		JE = w9
		JF = w9
		JG = w9
		goto cy
	}
	HA = m.G1
	aA4 = *(*int32)(unsafe.Add(a, uint32(HA)+uint32(_consts[543])))
	bH7 = *(*int32)(unsafe.Add(a, uint32(HA)+uint32(_consts[91])))
	bH8 = *(*int32)(unsafe.Add(a, uint32(HA)+uint32(_consts[544])))
	aI = Fn9615(m, bU, bb, aA4, aA4, bH7, bH8)
	a = m.M
	if aI == 0 {
		AV = 0
		JA = AV
		JB = 2482
		JC = bU
		JD = bb
		JE = AV
		JF = AV
		JG = AV
		goto cy
	}
	if bb == b0 {
		goto Dv
	}
	aA5 = 0
	bH9 = m.G1
	bIa = m.Env.PyDict_SetItemString(m, aI, bH9+96495, b0)
	a = m.M
	if !(aA5 <= bIa) {
		aNm = b0
		aNn = aA5
		goto gU
	}
Dv:
	aA6 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < aA6 {
		goto qQ
	}
	aA7 = aA6 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = aA7
	if aA7 != 0 {
		goto qQ
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
qQ:
	fE = m.Env.PyDict_New(m)
	a = m.M
	if fE != 0 {
		goto Dw
	}
	aA8 = 0
	aBh = aA8
	aBi = aA8
Dx:
	HB = 0
	c = aI
	d = b
	e = HB
	f = aBh
	g = 2485
	h = bU
	i = bb
	j = HB
	k = aBi
	l = HB
	goto a
Dy:
	aBj = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < aBj {
		goto qR
	}
	aBk = aBj + -1
	*(*int32)(unsafe.Add(a, uint32(kR))) = aBk
	if aBk != 0 {
		goto qR
	}
	m.Env.X_Py_Dealloc(m, kR)
	a = m.M
qR:
	fF = m.Env.PyDict_New(m)
	a = m.M
	if fF != 0 {
		goto Dz
	}
	aBl = 0
	aBu = aBl
	aBv = aBl
DA:
	HC = 0
	c = aI
	d = b
	e = HC
	f = aBu
	g = 2508
	h = bU
	i = bb
	j = HC
	k = aBv
	l = HC
	goto a
Dw:
	aA9 = m.G1
	bIb = *(*int32)(unsafe.Add(a, uint32(aA9)+uint32(_consts[521])))
	bIc = *(*int32)(unsafe.Add(a, uint32(aA9)+uint32(_consts[369])))
	bId = m.Env.PyDict_SetItem(m, fE, bIb, bIc)
	a = m.M
	if bId < 0 {
		goto cz
	}
	aBa = m.G1
	bIe = *(*int32)(unsafe.Add(a, uint32(aBa)+uint32(_consts[96])))
	bIf = *(*int32)(unsafe.Add(a, uint32(aBa)+uint32(_consts[369])))
	bIg = m.Env.PyDict_SetItem(m, fE, bIe, bIf)
	a = m.M
	if bIg < 0 {
		goto cz
	}
	xa = m.G1
	bIh = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[545])))
	aBb = 0
	bIi = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[91])))
	bIj = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[1])))
	bIk = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[546])))
	id = Fn9616(m, xa+908928, 2, bIh, aBb, bIi, bIj, bIk)
	a = m.M
	if id == aBb {
		goto cz
	}
	bIl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, id)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(id)+76)) = fE
	xb = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < xb {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = xb + 1
	if xb == 1073741823 {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = xb
	if xb != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
dV:
	kR = Fn9619(m, id)
	a = m.M
	if kR == 0 {
		Jw = 0
		Jx = id
		Jy = 2485
		goto cA
	}
	aBc = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < aBc {
		goto qS
	}
	aBd = aBc + -1
	*(*int32)(unsafe.Add(a, uint32(id))) = aBd
	if aBd != 0 {
		goto qS
	}
	m.Env.X_Py_Dealloc(m, id)
	a = m.M
qS:
	bIm = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	bIn = m.G16
	bIo = m.G1
	aBe = *(*int32)(unsafe.Add(a, uint32(bIo)+uint32(_consts[524])))
	if bIm != bIn {
		goto DB
	}
	bIp = m.Env.PyDict_SetItem(m, aI, aBe, kR)
	a = m.M
	aBf = bIp
DC:
	aBg = 0
	if aBg <= aBf {
		goto Dy
	}
	aBh = kR
	aBi = aBg
	goto Dx
DB:
	bIq = m.Env.PyObject_SetItem(m, aI, aBe, kR)
	a = m.M
	aBf = bIq
	goto DC
DD:
	aBw = *(*int32)(unsafe.Add(a, uint32(kS)))
	if 1073741823 < aBw {
		goto qT
	}
	aBx = aBw + -1
	*(*int32)(unsafe.Add(a, uint32(kS))) = aBx
	if aBx != 0 {
		goto qT
	}
	m.Env.X_Py_Dealloc(m, kS)
	a = m.M
qT:
	ig = m.Env.PyDict_New(m)
	a = m.M
	if ig != 0 {
		goto DE
	}
	aBy = 0
	aBG = aBy
	aBH = aBy
DF:
	HD = 0
	c = aI
	d = b
	e = HD
	f = aBG
	g = 2520
	h = bU
	i = bb
	j = HD
	k = aBH
	l = HD
	goto a
Dz:
	aBm = m.G1
	bIr = *(*int32)(unsafe.Add(a, uint32(aBm)+uint32(_consts[314])))
	bIs = *(*int32)(unsafe.Add(a, uint32(aBm)+uint32(_consts[369])))
	bIt = m.Env.PyDict_SetItem(m, fF, bIr, bIs)
	a = m.M
	if bIt < 0 {
		goto cB
	}
	aBn = m.G1
	bIu = *(*int32)(unsafe.Add(a, uint32(aBn)+uint32(_consts[96])))
	bIv = *(*int32)(unsafe.Add(a, uint32(aBn)+uint32(_consts[369])))
	bIw = m.Env.PyDict_SetItem(m, fF, bIu, bIv)
	a = m.M
	if bIw < 0 {
		goto cB
	}
	xc = m.G1
	bIx = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[547])))
	aBo = 0
	bIy = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[91])))
	bIz = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[1])))
	bIA = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[548])))
	ie = Fn9616(m, xc+908944, 2, bIx, aBo, bIy, bIz, bIA)
	a = m.M
	if ie == aBo {
		goto cB
	}
	bIB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ie)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ie)+76)) = fF
	xd = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < xd {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(fF))) = xd + 1
	if xd == 1073741823 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(fF))) = xd
	if xd != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
dW:
	kS = Fn9619(m, ie)
	a = m.M
	if kS == 0 {
		Jw = 0
		Jx = ie
		Jy = 2508
		goto cA
	}
	aBp = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < aBp {
		goto qU
	}
	aBq = aBp + -1
	*(*int32)(unsafe.Add(a, uint32(ie))) = aBq
	if aBq != 0 {
		goto qU
	}
	m.Env.X_Py_Dealloc(m, ie)
	a = m.M
qU:
	bIC = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	bID = m.G16
	bIE = m.G1
	aBr = *(*int32)(unsafe.Add(a, uint32(bIE)+uint32(_consts[527])))
	if bIC != bID {
		goto DG
	}
	bIF = m.Env.PyDict_SetItem(m, aI, aBr, kS)
	a = m.M
	aBs = bIF
DH:
	aBt = 0
	if aBt <= aBs {
		goto DD
	}
	aBu = kS
	aBv = aBt
	goto DA
DG:
	bIG = m.Env.PyObject_SetItem(m, aI, aBr, kS)
	a = m.M
	aBs = bIG
	goto DH
DI:
	aBI = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < aBI {
		goto qV
	}
	aBJ = aBI + -1
	*(*int32)(unsafe.Add(a, uint32(kT))) = aBJ
	if aBJ != 0 {
		goto qV
	}
	m.Env.X_Py_Dealloc(m, kT)
	a = m.M
qV:
	bIU = m.G1
	bIV = *(*int32)(unsafe.Add(a, uint32(bIU)+uint32(_consts[543])))
	kU = Fn9617(m, bU, bIV, bb, aI)
	a = m.M
	if kU != 0 {
		goto DJ
	}
	aBK = 0
	aNm = aBK
	aNn = aBK
	goto gU
DE:
	aBz = m.G1
	bIH = *(*int32)(unsafe.Add(a, uint32(aBz)+uint32(_consts[96])))
	bII = *(*int32)(unsafe.Add(a, uint32(aBz)+uint32(_consts[549])))
	bIJ = m.Env.PyDict_SetItem(m, ig, bIH, bII)
	a = m.M
	if bIJ < 0 {
		goto gV
	}
	xe = m.G1
	bIK = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[550])))
	aBA = 0
	bIL = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[91])))
	bIM = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[1])))
	bIN = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[551])))
	ih = Fn9616(m, xe+908960, 2, bIK, aBA, bIL, bIM, bIN)
	a = m.M
	if ih == aBA {
		goto gV
	}
	bIO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ih)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ih)+76)) = ig
	xf = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < xf {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(ig))) = xf + 1
	if xf == 1073741823 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(ig))) = xf
	if xf != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, ig)
	a = m.M
dX:
	kT = Fn9619(m, ih)
	a = m.M
	if kT == 0 {
		Jw = 0
		Jx = ih
		Jy = 2520
		goto cA
	}
	aBB = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < aBB {
		goto qW
	}
	aBC = aBB + -1
	*(*int32)(unsafe.Add(a, uint32(ih))) = aBC
	if aBC != 0 {
		goto qW
	}
	m.Env.X_Py_Dealloc(m, ih)
	a = m.M
qW:
	bIP = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	bIQ = m.G16
	bIR = m.G1
	aBD = *(*int32)(unsafe.Add(a, uint32(bIR)+uint32(_consts[530])))
	if bIP != bIQ {
		goto DK
	}
	bIS = m.Env.PyDict_SetItem(m, aI, aBD, kT)
	a = m.M
	aBE = bIS
DL:
	aBF = 0
	if aBF <= aBE {
		goto DI
	}
	aBG = kT
	aBH = aBF
	goto DF
DK:
	bIT = m.Env.PyObject_SetItem(m, aI, aBD, kT)
	a = m.M
	aBE = bIT
	goto DL
DJ:
	bIW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kU)
	a = m.M
	aBL = m.G1
	bIX = *(*int32)(unsafe.Add(a, uint32(aBL)+uint32(_consts[1])))
	bIY = *(*int32)(unsafe.Add(a, uint32(aBL)+uint32(_consts[543])))
	bIZ = m.Env.PyDict_SetItem(m, bIX, bIY, kU)
	a = m.M
	if !(0 <= bIZ) {
		AW = 0
		c = aI
		d = b
		e = AW
		f = kU
		g = 2482
		h = bU
		i = bb
		j = AW
		k = AW
		l = AW
		goto a
	}
	aBM = *(*int32)(unsafe.Add(a, uint32(kU)))
	if 1073741823 < aBM {
		goto qX
	}
	aBN = aBM + -1
	*(*int32)(unsafe.Add(a, uint32(kU))) = aBN
	if aBN != 0 {
		goto qX
	}
	m.Env.X_Py_Dealloc(m, kU)
	a = m.M
qX:
	aBO = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < aBO {
		goto qY
	}
	aBP = aBO + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aBP
	if aBP != 0 {
		goto qY
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
qY:
	aBQ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < aBQ {
		goto qZ
	}
	aBR = aBQ + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = aBR
	if aBR != 0 {
		goto qZ
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
qZ:
	aBS = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < aBS {
		goto q0
	}
	aBT = aBS + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = aBT
	if aBT != 0 {
		goto q0
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
q0:
	HE = 2531
	aBU = 0
	AX = m.G1
	bI0 = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[4])))
	aBV = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[552])))
	bI1 = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[91])))
	bI2 = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[553])))
	ab = Fn9615(m, aBU, bI0, aBV, aBV, bI1, bI2)
	a = m.M
	if ab == aBU {
		aM = o
		aN = HE
		goto g
	}
	ii = m.Env.PyDict_New(m)
	a = m.M
	if ii == 0 {
		aNi = HE
		aNj = ab
		goto gW
	}
	aBW = m.G1
	bI3 = *(*int32)(unsafe.Add(a, uint32(aBW)+uint32(_consts[554])))
	bI4 = *(*int32)(unsafe.Add(a, uint32(aBW)+uint32(_consts[555])))
	bI5 = m.Env.PyDict_SetItem(m, ii, bI3, bI4)
	a = m.M
	if bI5 < 0 {
		goto gX
	}
	bI6 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bI7 = m.G16
	bI8 = m.G1
	aBX = *(*int32)(unsafe.Add(a, uint32(bI8)+uint32(_consts[95])))
	if bI6 != bI7 {
		goto DM
	}
	bI9 = m.Env.PyDict_SetItem(m, ab, aBX, ii)
	a = m.M
	aBY = bI9
DN:
	if aBY < 0 {
		goto gX
	}
	aBZ = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < aBZ {
		goto q1
	}
	aB0 = aBZ + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = aB0
	if aB0 != 0 {
		goto q1
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
q1:
	aB1 = 2587
	dU = m.Env.PyDict_New(m)
	a = m.M
	if dU == 0 {
		Jv = aB1
		goto cC
	}
	aB2 = m.G1
	bJb = *(*int32)(unsafe.Add(a, uint32(aB2)+uint32(_consts[58])))
	bJc = *(*int32)(unsafe.Add(a, uint32(aB2)+uint32(_consts[195])))
	bJd = m.Env.PyDict_SetItem(m, dU, bJb, bJc)
	a = m.M
	if bJd < 0 {
		goto bi
	}
	aB3 = m.G1
	bJe = *(*int32)(unsafe.Add(a, uint32(aB3)+uint32(_consts[194])))
	bJf = *(*int32)(unsafe.Add(a, uint32(aB3)+uint32(_consts[200])))
	bJg = m.Env.PyDict_SetItem(m, dU, bJe, bJf)
	a = m.M
	if bJg < 0 {
		goto bi
	}
	aB4 = m.G1
	bJh = *(*int32)(unsafe.Add(a, uint32(aB4)+uint32(_consts[96])))
	bJi = *(*int32)(unsafe.Add(a, uint32(aB4)+uint32(_consts[80])))
	bJj = m.Env.PyDict_SetItem(m, dU, bJh, bJi)
	a = m.M
	if bJj < 0 {
		goto bi
	}
	xg = m.G1
	HF = 0
	bJk = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[556])))
	bJl = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[91])))
	bJm = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[1])))
	bJn = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[557])))
	fG = Fn9616(m, xg+908976, HF, bJk, HF, bJl, bJm, bJn)
	a = m.M
	if fG == HF {
		goto bi
	}
	bJo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fG)+76)) = dU
	xh = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < xh {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = xh + 1
	if xh == 1073741823 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = xh
	if xh != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
dY:
	bJp = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bJq = m.G16
	bJr = m.G1
	aB5 = *(*int32)(unsafe.Add(a, uint32(bJr)+uint32(_consts[203])))
	if bJp != bJq {
		goto DO
	}
	bJs = m.Env.PyDict_SetItem(m, ab, aB5, fG)
	a = m.M
	aB6 = bJs
DP:
	aB7 = 0
	if aB7 <= aB6 {
		goto DQ
	}
	xi = 0
	c = fG
	d = b
	e = xi
	f = xi
	g = 2587
	h = xi
	i = ab
	j = xi
	k = aB7
	l = xi
	goto a
DM:
	bJa = m.Env.PyObject_SetItem(m, ab, aBX, ii)
	a = m.M
	aBY = bJa
	goto DN
DO:
	bJt = m.Env.PyObject_SetItem(m, ab, aB5, fG)
	a = m.M
	aB6 = bJt
	goto DP
DQ:
	aB8 = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < aB8 {
		goto q2
	}
	aB9 = aB8 + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = aB9
	if aB9 != 0 {
		goto q2
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
q2:
	dV = m.Env.PyDict_New(m)
	a = m.M
	if dV == 0 {
		Bs = 2594
		Bt = 0
		goto bh
	}
	aCa = m.G1
	bJu = *(*int32)(unsafe.Add(a, uint32(aCa)+uint32(_consts[192])))
	bJv = *(*int32)(unsafe.Add(a, uint32(aCa)+uint32(_consts[193])))
	bJw = m.Env.PyDict_SetItem(m, dV, bJu, bJv)
	a = m.M
	if bJw < 0 {
		goto bj
	}
	aCb = m.G1
	bJx = *(*int32)(unsafe.Add(a, uint32(aCb)+uint32(_consts[194])))
	bJy = *(*int32)(unsafe.Add(a, uint32(aCb)+uint32(_consts[74])))
	bJz = m.Env.PyDict_SetItem(m, dV, bJx, bJy)
	a = m.M
	if bJz < 0 {
		goto bj
	}
	aCc = m.G1
	bJA = *(*int32)(unsafe.Add(a, uint32(aCc)+uint32(_consts[96])))
	bJB = *(*int32)(unsafe.Add(a, uint32(aCc)+uint32(_consts[195])))
	bJC = m.Env.PyDict_SetItem(m, dV, bJA, bJB)
	a = m.M
	if bJC < 0 {
		goto bj
	}
	xj = m.G1
	HG = 0
	bJD = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[558])))
	bJE = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[91])))
	bJF = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[1])))
	bJG = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[559])))
	fH = Fn9616(m, xj+908992, HG, bJD, HG, bJE, bJF, bJG)
	a = m.M
	if fH == HG {
		goto bj
	}
	bJH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fH)+76)) = dV
	xk = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < xk {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = xk + 1
	if xk == 1073741823 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = xk
	if xk != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
dZ:
	bJI = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bJJ = m.G16
	bJK = m.G1
	aCd = *(*int32)(unsafe.Add(a, uint32(bJK)+uint32(_consts[198])))
	if bJI != bJJ {
		goto DR
	}
	bJL = m.Env.PyDict_SetItem(m, ab, aCd, fH)
	a = m.M
	aCe = bJL
DS:
	aCf = 0
	if aCf <= aCe {
		goto DT
	}
	AY = 0
	p = AY
	n = b
	w = o
	q = AY
	x = 2594
	r = ab
	s = AY
	t = aCf
	u = AY
	v = fH
	goto b
DR:
	bJM = m.Env.PyObject_SetItem(m, ab, aCd, fH)
	a = m.M
	aCe = bJM
	goto DS
DT:
	aCg = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < aCg {
		goto q3
	}
	aCh = aCg + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = aCh
	if aCh != 0 {
		goto q3
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
q3:
	aCi = 2603
	dW = m.Env.PyDict_New(m)
	a = m.M
	if dW == 0 {
		Jv = aCi
		goto cC
	}
	aCj = m.G1
	bJN = *(*int32)(unsafe.Add(a, uint32(aCj)+uint32(_consts[521])))
	bJO = *(*int32)(unsafe.Add(a, uint32(aCj)+uint32(_consts[369])))
	bJP = m.Env.PyDict_SetItem(m, dW, bJN, bJO)
	a = m.M
	if bJP < 0 {
		goto bk
	}
	aCk = m.G1
	bJQ = *(*int32)(unsafe.Add(a, uint32(aCk)+uint32(_consts[252])))
	bJR = *(*int32)(unsafe.Add(a, uint32(aCk)+uint32(_consts[253])))
	bJS = m.Env.PyDict_SetItem(m, dW, bJQ, bJR)
	a = m.M
	if bJS < 0 {
		goto bk
	}
	aCl = m.G1
	bJT = *(*int32)(unsafe.Add(a, uint32(aCl)+uint32(_consts[96])))
	bJU = *(*int32)(unsafe.Add(a, uint32(aCl)+uint32(_consts[369])))
	bJV = m.Env.PyDict_SetItem(m, dW, bJT, bJU)
	a = m.M
	if bJV < 0 {
		goto bk
	}
	xl = m.G1
	HH = 0
	bJW = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[560])))
	bJX = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[91])))
	bJY = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[1])))
	bJZ = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[561])))
	fI = Fn9616(m, xl+909008, HH, bJW, HH, bJX, bJY, bJZ)
	a = m.M
	if fI == HH {
		goto bk
	}
	bJ0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fI)+76)) = dW
	xm = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < xm {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = xm + 1
	if xm == 1073741823 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = xm
	if xm != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
d0:
	bJ1 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bJ2 = m.G16
	bJ3 = m.G1
	aCm = *(*int32)(unsafe.Add(a, uint32(bJ3)+uint32(_consts[524])))
	if bJ1 != bJ2 {
		goto DU
	}
	bJ4 = m.Env.PyDict_SetItem(m, ab, aCm, fI)
	a = m.M
	aCn = bJ4
DV:
	aCo = 0
	if aCo <= aCn {
		goto DW
	}
	xn = 0
	c = fI
	d = b
	e = xn
	f = xn
	g = 2603
	h = xn
	i = ab
	j = xn
	k = aCo
	l = xn
	goto a
DU:
	bJ5 = m.Env.PyObject_SetItem(m, ab, aCm, fI)
	a = m.M
	aCn = bJ5
	goto DV
DW:
	aCp = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < aCp {
		goto q4
	}
	aCq = aCp + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = aCq
	if aCq != 0 {
		goto q4
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
q4:
	fJ = m.Env.PyDict_New(m)
	a = m.M
	if fJ == 0 {
		Bs = 2614
		Bt = 0
		goto bh
	}
	aCr = m.G1
	bJ6 = *(*int32)(unsafe.Add(a, uint32(aCr)+uint32(_consts[314])))
	bJ7 = *(*int32)(unsafe.Add(a, uint32(aCr)+uint32(_consts[369])))
	bJ8 = m.Env.PyDict_SetItem(m, fJ, bJ6, bJ7)
	a = m.M
	if bJ8 < 0 {
		goto cD
	}
	aCs = m.G1
	bJ9 = *(*int32)(unsafe.Add(a, uint32(aCs)+uint32(_consts[96])))
	bKa = *(*int32)(unsafe.Add(a, uint32(aCs)+uint32(_consts[369])))
	bKb = m.Env.PyDict_SetItem(m, fJ, bJ9, bKa)
	a = m.M
	if bKb < 0 {
		goto cD
	}
	xo = m.G1
	HI = 0
	bKc = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[562])))
	bKd = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[91])))
	bKe = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[1])))
	bKf = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[563])))
	fK = Fn9616(m, xo+909024, HI, bKc, HI, bKd, bKe, bKf)
	a = m.M
	if fK == HI {
		goto cD
	}
	bKg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fK)+76)) = fJ
	xp = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < xp {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(fJ))) = xp + 1
	if xp == 1073741823 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(fJ))) = xp
	if xp != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
d1:
	bKh = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bKi = m.G16
	bKj = m.G1
	aCt = *(*int32)(unsafe.Add(a, uint32(bKj)+uint32(_consts[527])))
	if bKh != bKi {
		goto DX
	}
	bKk = m.Env.PyDict_SetItem(m, ab, aCt, fK)
	a = m.M
	aCu = bKk
DY:
	aCv = 0
	if aCv <= aCu {
		goto DZ
	}
	AZ = 0
	p = AZ
	n = b
	w = o
	q = AZ
	x = 2614
	r = ab
	s = AZ
	t = aCv
	u = AZ
	v = fK
	goto b
DX:
	bKl = m.Env.PyObject_SetItem(m, ab, aCt, fK)
	a = m.M
	aCu = bKl
	goto DY
DZ:
	aCw = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < aCw {
		goto q5
	}
	aCx = aCw + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = aCx
	if aCx != 0 {
		goto q5
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
q5:
	aCy = 2625
	ij = m.Env.PyDict_New(m)
	a = m.M
	if ij == 0 {
		Jv = aCy
		goto cC
	}
	aCz = m.G1
	bKm = *(*int32)(unsafe.Add(a, uint32(aCz)+uint32(_consts[96])))
	bKn = *(*int32)(unsafe.Add(a, uint32(aCz)+uint32(_consts[97])))
	bKo = m.Env.PyDict_SetItem(m, ij, bKm, bKn)
	a = m.M
	if bKo < 0 {
		goto gY
	}
	xq = m.G1
	HJ = 0
	bKp = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[564])))
	bKq = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[91])))
	bKr = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[1])))
	bKs = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[565])))
	fL = Fn9616(m, xq+909040, HJ, bKp, HJ, bKq, bKr, bKs)
	a = m.M
	if fL == HJ {
		goto gY
	}
	bKt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fL)+76)) = ij
	xr = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < xr {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(ij))) = xr + 1
	if xr == 1073741823 {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(ij))) = xr
	if xr != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
d2:
	bKu = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bKv = m.G16
	bKw = m.G1
	aCA = *(*int32)(unsafe.Add(a, uint32(bKw)+uint32(_consts[100])))
	if bKu != bKv {
		goto D0
	}
	bKx = m.Env.PyDict_SetItem(m, ab, aCA, fL)
	a = m.M
	aCB = bKx
D1:
	aCC = 0
	if aCC <= aCB {
		goto D2
	}
	xs = 0
	c = fL
	d = b
	e = xs
	f = xs
	g = 2625
	h = xs
	i = ab
	j = xs
	k = aCC
	l = xs
	goto a
D0:
	bKy = m.Env.PyObject_SetItem(m, ab, aCA, fL)
	a = m.M
	aCB = bKy
	goto D1
D2:
	aCD = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < aCD {
		goto q6
	}
	aCE = aCD + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = aCE
	if aCE != 0 {
		goto q6
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
q6:
	aCF = m.G1
	bKz = *(*int32)(unsafe.Add(a, uint32(aCF)+uint32(_consts[4])))
	bKA = *(*int32)(unsafe.Add(a, uint32(aCF)+uint32(_consts[552])))
	bKB = m.G8
	dX = Fn9617(m, bKB, bKA, bKz, ab)
	a = m.M
	if dX == 0 {
		Bs = 2531
		Bt = 0
		goto bh
	}
	bKC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dX)
	a = m.M
	HK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = HK
	HL = 2530
	bKD = m.G1
	bKE = *(*int32)(unsafe.Add(a, uint32(bKD)+uint32(_consts[17])))
	ik = Fn9611(m, bKE)
	a = m.M
	if ik == 0 {
		aNf = 0
		goto gZ
	}
	bKF = m.G1
	aCG = *(*int32)(unsafe.Add(a, uint32(bKF)+uint32(_consts[101])))
	bKG = *(*int32)(unsafe.Add(a, uint32(ik)+4))
	aCH = *(*int32)(unsafe.Add(a, uint32(bKG)+72))
	if aCH == 0 {
		goto D3
	}
	bKH = m.T0[aCH].(func(*base.Module, int32, int32) int32)(m, ik, aCG)
	a = m.M
	kV = bKH
D4:
	if kV != 0 {
		goto D5
	}
	aNf = ik
	goto gZ
D3:
	bKI = m.Env.PyObject_GetAttr(m, ik, aCG)
	a = m.M
	kV = bKI
	goto D4
D5:
	aCI = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < aCI {
		goto q7
	}
	aCJ = aCI + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = aCJ
	if aCJ != 0 {
		goto q7
	}
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
q7:
	bKJ = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bKJ
	bKK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bKK
	bKL = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(bKL)+uint32(_consts[229])))
	if kW != 0 {
		goto D6
	}
	aCP = kV
D7:
	aCQ = 0
	cU = dX
	cV = aCQ
	cW = HK
	cX = HL
	cY = aCQ
	cZ = ab
	c0 = aCP
	goto x
D8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	qF = Fn9612(m, xt, b+68, -2147483647)
	a = m.M
	aCR = *(*int32)(unsafe.Add(a, uint32(xt)))
	if 1073741823 < aCR {
		goto q8
	}
	aCS = aCR + -1
	*(*int32)(unsafe.Add(a, uint32(xt))) = aCS
	if aCS != 0 {
		goto q8
	}
	m.Env.X_Py_Dealloc(m, xt)
	a = m.M
q8:
	if qF != 0 {
		goto D9
	}
	qG = 0
	c = dX
	d = b
	e = qG
	f = qG
	g = HL
	h = qG
	i = ab
	j = qG
	k = qG
	l = qG
	goto a
D6:
	aCK = *(*int32)(unsafe.Add(a, uint32(kW)))
	if 1073741823 < aCK {
		goto Ea
	}
	*(*int32)(unsafe.Add(a, uint32(kW))) = aCK + 1
Ea:
	xt = m.Env.PyObject_Vectorcall(m, kV, b+68, int32(-2147483648), kW)
	a = m.M
	bKM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9598(m, bKM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aCL = *(*int32)(unsafe.Add(a, uint32(kW)))
	if 1073741823 < aCL {
		goto q9
	}
	aCM = aCL + -1
	*(*int32)(unsafe.Add(a, uint32(kW))) = aCM
	if aCM != 0 {
		goto q9
	}
	m.Env.X_Py_Dealloc(m, kW)
	a = m.M
q9:
	aCN = *(*int32)(unsafe.Add(a, uint32(kV)))
	if 1073741823 < aCN {
		goto ra
	}
	aCO = aCN + -1
	*(*int32)(unsafe.Add(a, uint32(kV))) = aCO
	if aCO != 0 {
		goto ra
	}
	m.Env.X_Py_Dealloc(m, kV)
	a = m.M
ra:
	if xt != 0 {
		goto D8
	}
	aCP = 0
	goto D7
D9:
	aCT = 0
	aCU = m.G1
	bKN = *(*int32)(unsafe.Add(a, uint32(aCU)+uint32(_consts[1])))
	bKO = *(*int32)(unsafe.Add(a, uint32(aCU)+uint32(_consts[552])))
	bKP = m.Env.PyDict_SetItem(m, bKN, bKO, qF)
	a = m.M
	if !(aCT <= bKP) {
		A0 = 0
		c = dX
		d = b
		e = A0
		f = A0
		g = 2531
		h = qF
		i = ab
		j = A0
		k = aCT
		l = A0
		goto a
	}
	aCV = *(*int32)(unsafe.Add(a, uint32(qF)))
	if 1073741823 < aCV {
		goto rb
	}
	aCW = aCV + -1
	*(*int32)(unsafe.Add(a, uint32(qF))) = aCW
	if aCW != 0 {
		goto rb
	}
	m.Env.X_Py_Dealloc(m, qF)
	a = m.M
rb:
	aCX = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < aCX {
		goto rc
	}
	aCY = aCX + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = aCY
	if aCY != 0 {
		goto rc
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
rc:
	aCZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aCZ {
		goto rd
	}
	aC0 = aCZ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = aC0
	if aC0 != 0 {
		goto rd
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
rd:
	aC1 = 2630
	aC2 = 0
	A1 = m.G1
	bKQ = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[4])))
	aC3 = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[566])))
	bKR = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[91])))
	bKS = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[567])))
	aa = Fn9615(m, aC2, bKQ, aC3, aC3, bKR, bKS)
	a = m.M
	if aa == aC2 {
		aM = o
		aN = aC1
		goto g
	}
	il = m.Env.PyDict_New(m)
	a = m.M
	if il == 0 {
		bF = o
		bG = aC1
		bH = aa
		goto l
	}
	aC4 = m.G1
	bKT = *(*int32)(unsafe.Add(a, uint32(aC4)+uint32(_consts[554])))
	bKU = *(*int32)(unsafe.Add(a, uint32(aC4)+uint32(_consts[555])))
	bKV = m.Env.PyDict_SetItem(m, il, bKT, bKU)
	a = m.M
	if bKV < 0 {
		goto g0
	}
	bKW = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bKX = m.G16
	bKY = m.G1
	aC5 = *(*int32)(unsafe.Add(a, uint32(bKY)+uint32(_consts[95])))
	if bKW != bKX {
		goto Eb
	}
	bKZ = m.Env.PyDict_SetItem(m, aa, aC5, il)
	a = m.M
	aC6 = bKZ
Ec:
	if aC6 < 0 {
		goto g0
	}
	aC7 = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < aC7 {
		goto re
	}
	aC8 = aC7 + -1
	*(*int32)(unsafe.Add(a, uint32(il))) = aC8
	if aC8 != 0 {
		goto re
	}
	m.Env.X_Py_Dealloc(m, il)
	a = m.M
re:
	dY = m.Env.PyDict_New(m)
	a = m.M
	if dY != 0 {
		goto Ed
	}
	yk = 2686
	yl = 0
	goto ap
Eb:
	bK0 = m.Env.PyObject_SetItem(m, aa, aC5, il)
	a = m.M
	aC6 = bK0
	goto Ec
Ed:
	aC9 = m.G1
	bK1 = *(*int32)(unsafe.Add(a, uint32(aC9)+uint32(_consts[58])))
	bK2 = *(*int32)(unsafe.Add(a, uint32(aC9)+uint32(_consts[195])))
	bK3 = m.Env.PyDict_SetItem(m, dY, bK1, bK2)
	a = m.M
	if bK3 < 0 {
		goto bl
	}
	aDa = m.G1
	bK4 = *(*int32)(unsafe.Add(a, uint32(aDa)+uint32(_consts[194])))
	bK5 = *(*int32)(unsafe.Add(a, uint32(aDa)+uint32(_consts[200])))
	bK6 = m.Env.PyDict_SetItem(m, dY, bK4, bK5)
	a = m.M
	if bK6 < 0 {
		goto bl
	}
	aDb = m.G1
	bK7 = *(*int32)(unsafe.Add(a, uint32(aDb)+uint32(_consts[96])))
	bK8 = *(*int32)(unsafe.Add(a, uint32(aDb)+uint32(_consts[80])))
	bK9 = m.Env.PyDict_SetItem(m, dY, bK7, bK8)
	a = m.M
	if bK9 < 0 {
		goto bl
	}
	xu = m.G1
	HM = 0
	bLa = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[568])))
	bLb = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[91])))
	bLc = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[1])))
	bLd = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[569])))
	fM = Fn9616(m, xu+909056, HM, bLa, HM, bLb, bLc, bLd)
	a = m.M
	if fM == HM {
		goto bl
	}
	bLe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fM)+76)) = dY
	xv = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < xv {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = xv + 1
	if xv == 1073741823 {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = xv
	if xv != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
d3:
	bLf = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bLg = m.G16
	bLh = m.G1
	aDc = *(*int32)(unsafe.Add(a, uint32(bLh)+uint32(_consts[203])))
	if bLf != bLg {
		goto Ee
	}
	bLi = m.Env.PyDict_SetItem(m, aa, aDc, fM)
	a = m.M
	aDd = bLi
Ef:
	aDe = 0
	if aDe <= aDd {
		goto Eg
	}
	A2 = 0
	p = A2
	n = b
	w = o
	q = A2
	x = 2686
	r = aa
	s = A2
	t = aDe
	u = A2
	v = fM
	goto b
Ee:
	bLj = m.Env.PyObject_SetItem(m, aa, aDc, fM)
	a = m.M
	aDd = bLj
	goto Ef
Eg:
	aDf = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < aDf {
		goto rf
	}
	aDg = aDf + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = aDg
	if aDg != 0 {
		goto rf
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
rf:
	aDh = 2693
	dZ = m.Env.PyDict_New(m)
	a = m.M
	if dZ == 0 {
		aNd = aDh
		goto g1
	}
	aDi = m.G1
	bLk = *(*int32)(unsafe.Add(a, uint32(aDi)+uint32(_consts[192])))
	bLl = *(*int32)(unsafe.Add(a, uint32(aDi)+uint32(_consts[193])))
	bLm = m.Env.PyDict_SetItem(m, dZ, bLk, bLl)
	a = m.M
	if bLm < 0 {
		goto bm
	}
	aDj = m.G1
	bLn = *(*int32)(unsafe.Add(a, uint32(aDj)+uint32(_consts[194])))
	bLo = *(*int32)(unsafe.Add(a, uint32(aDj)+uint32(_consts[74])))
	bLp = m.Env.PyDict_SetItem(m, dZ, bLn, bLo)
	a = m.M
	if bLp < 0 {
		goto bm
	}
	aDk = m.G1
	bLq = *(*int32)(unsafe.Add(a, uint32(aDk)+uint32(_consts[96])))
	bLr = *(*int32)(unsafe.Add(a, uint32(aDk)+uint32(_consts[195])))
	bLs = m.Env.PyDict_SetItem(m, dZ, bLq, bLr)
	a = m.M
	if bLs < 0 {
		goto bm
	}
	xw = m.G1
	HN = 0
	bLt = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[570])))
	bLu = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[91])))
	bLv = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[1])))
	bLw = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[571])))
	fN = Fn9616(m, xw+909072, HN, bLt, HN, bLu, bLv, bLw)
	a = m.M
	if fN == HN {
		goto bm
	}
	bLx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fN)+76)) = dZ
	xx = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < xx {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = xx + 1
	if xx == 1073741823 {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = xx
	if xx != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
d4:
	bLy = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bLz = m.G16
	bLA = m.G1
	aDl = *(*int32)(unsafe.Add(a, uint32(bLA)+uint32(_consts[198])))
	if bLy != bLz {
		goto Eh
	}
	bLB = m.Env.PyDict_SetItem(m, aa, aDl, fN)
	a = m.M
	aDm = bLB
Ei:
	if 0 <= aDm {
		goto Ej
	}
	qH = 0
	c = fN
	d = b
	e = qH
	f = qH
	g = 2693
	h = qH
	i = aa
	j = qH
	k = qH
	l = qH
	goto a
Eh:
	bLC = m.Env.PyObject_SetItem(m, aa, aDl, fN)
	a = m.M
	aDm = bLC
	goto Ei
Ej:
	aDn = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < aDn {
		goto rg
	}
	aDo = aDn + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = aDo
	if aDo != 0 {
		goto rg
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
rg:
	d0 = m.Env.PyDict_New(m)
	a = m.M
	if d0 == 0 {
		yk = 2702
		yl = 0
		goto ap
	}
	aDp = m.G1
	bLD = *(*int32)(unsafe.Add(a, uint32(aDp)+uint32(_consts[521])))
	bLE = *(*int32)(unsafe.Add(a, uint32(aDp)+uint32(_consts[123])))
	bLF = m.Env.PyDict_SetItem(m, d0, bLD, bLE)
	a = m.M
	if bLF < 0 {
		goto bn
	}
	aDq = m.G1
	bLG = *(*int32)(unsafe.Add(a, uint32(aDq)+uint32(_consts[252])))
	bLH = *(*int32)(unsafe.Add(a, uint32(aDq)+uint32(_consts[253])))
	bLI = m.Env.PyDict_SetItem(m, d0, bLG, bLH)
	a = m.M
	if bLI < 0 {
		goto bn
	}
	aDr = m.G1
	bLJ = *(*int32)(unsafe.Add(a, uint32(aDr)+uint32(_consts[96])))
	bLK = *(*int32)(unsafe.Add(a, uint32(aDr)+uint32(_consts[123])))
	bLL = m.Env.PyDict_SetItem(m, d0, bLJ, bLK)
	a = m.M
	if bLL < 0 {
		goto bn
	}
	xy = m.G1
	HO = 0
	bLM = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[572])))
	bLN = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[91])))
	bLO = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[1])))
	bLP = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[573])))
	fO = Fn9616(m, xy+909088, HO, bLM, HO, bLN, bLO, bLP)
	a = m.M
	if fO == HO {
		goto bn
	}
	bLQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fO)+76)) = d0
	xz = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < xz {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = xz + 1
	if xz == 1073741823 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = xz
	if xz != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
d5:
	bLR = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bLS = m.G16
	bLT = m.G1
	aDs = *(*int32)(unsafe.Add(a, uint32(bLT)+uint32(_consts[574])))
	if bLR != bLS {
		goto Ek
	}
	bLU = m.Env.PyDict_SetItem(m, aa, aDs, fO)
	a = m.M
	aDt = bLU
El:
	aDu = 0
	if aDu <= aDt {
		goto Em
	}
	A3 = 0
	p = A3
	n = b
	w = o
	q = A3
	x = 2702
	r = aa
	s = A3
	t = aDu
	u = A3
	v = fO
	goto b
Ek:
	bLV = m.Env.PyObject_SetItem(m, aa, aDs, fO)
	a = m.M
	aDt = bLV
	goto El
Em:
	aDv = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < aDv {
		goto rh
	}
	aDw = aDv + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = aDw
	if aDw != 0 {
		goto rh
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
rh:
	aDx = 2713
	fP = m.Env.PyDict_New(m)
	a = m.M
	if fP == 0 {
		aNd = aDx
		goto g1
	}
	aDy = m.G1
	bLW = *(*int32)(unsafe.Add(a, uint32(aDy)+uint32(_consts[314])))
	bLX = *(*int32)(unsafe.Add(a, uint32(aDy)+uint32(_consts[123])))
	bLY = m.Env.PyDict_SetItem(m, fP, bLW, bLX)
	a = m.M
	if bLY < 0 {
		goto cE
	}
	aDz = m.G1
	bLZ = *(*int32)(unsafe.Add(a, uint32(aDz)+uint32(_consts[96])))
	bL0 = *(*int32)(unsafe.Add(a, uint32(aDz)+uint32(_consts[123])))
	bL1 = m.Env.PyDict_SetItem(m, fP, bLZ, bL0)
	a = m.M
	if bL1 < 0 {
		goto cE
	}
	xA = m.G1
	HP = 0
	bL2 = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[575])))
	bL3 = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[91])))
	bL4 = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[1])))
	bL5 = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[576])))
	fQ = Fn9616(m, xA+909104, HP, bL2, HP, bL3, bL4, bL5)
	a = m.M
	if fQ == HP {
		goto cE
	}
	bL6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fQ)+76)) = fP
	xB = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < xB {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = xB + 1
	if xB == 1073741823 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = xB
	if xB != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
d6:
	bL7 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bL8 = m.G16
	bL9 = m.G1
	aDA = *(*int32)(unsafe.Add(a, uint32(bL9)+uint32(_consts[577])))
	if bL7 != bL8 {
		goto En
	}
	bMa = m.Env.PyDict_SetItem(m, aa, aDA, fQ)
	a = m.M
	aDB = bMa
Eo:
	if 0 <= aDB {
		goto Ep
	}
	qI = 0
	c = fQ
	d = b
	e = qI
	f = qI
	g = 2713
	h = qI
	i = aa
	j = qI
	k = qI
	l = qI
	goto a
En:
	bMb = m.Env.PyObject_SetItem(m, aa, aDA, fQ)
	a = m.M
	aDB = bMb
	goto Eo
Ep:
	aDC = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < aDC {
		goto ri
	}
	aDD = aDC + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = aDD
	if aDD != 0 {
		goto ri
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
ri:
	im = m.Env.PyDict_New(m)
	a = m.M
	if im == 0 {
		yk = 2724
		yl = 0
		goto ap
	}
	aDE = m.G1
	bMc = *(*int32)(unsafe.Add(a, uint32(aDE)+uint32(_consts[96])))
	bMd = *(*int32)(unsafe.Add(a, uint32(aDE)+uint32(_consts[97])))
	bMe = m.Env.PyDict_SetItem(m, im, bMc, bMd)
	a = m.M
	if bMe < 0 {
		goto g2
	}
	xC = m.G1
	HQ = 0
	bMf = *(*int32)(unsafe.Add(a, uint32(xC)+uint32(_consts[578])))
	bMg = *(*int32)(unsafe.Add(a, uint32(xC)+uint32(_consts[91])))
	bMh = *(*int32)(unsafe.Add(a, uint32(xC)+uint32(_consts[1])))
	bMi = *(*int32)(unsafe.Add(a, uint32(xC)+uint32(_consts[579])))
	fR = Fn9616(m, xC+909120, HQ, bMf, HQ, bMg, bMh, bMi)
	a = m.M
	if fR == HQ {
		goto g2
	}
	bMj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fR)+76)) = im
	xD = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < xD {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(im))) = xD + 1
	if xD == 1073741823 {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(im))) = xD
	if xD != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
d7:
	bMk = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bMl = m.G16
	bMm = m.G1
	aDF = *(*int32)(unsafe.Add(a, uint32(bMm)+uint32(_consts[100])))
	if bMk != bMl {
		goto Eq
	}
	bMn = m.Env.PyDict_SetItem(m, aa, aDF, fR)
	a = m.M
	aDG = bMn
Er:
	aDH = 0
	if aDH <= aDG {
		goto Es
	}
	A4 = 0
	p = A4
	n = b
	w = o
	q = A4
	x = 2724
	r = aa
	s = A4
	t = aDH
	u = A4
	v = fR
	goto b
Eq:
	bMo = m.Env.PyObject_SetItem(m, aa, aDF, fR)
	a = m.M
	aDG = bMo
	goto Er
Es:
	aDI = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < aDI {
		goto rj
	}
	aDJ = aDI + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = aDJ
	if aDJ != 0 {
		goto rj
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
rj:
	aDK = m.G1
	bMp = *(*int32)(unsafe.Add(a, uint32(aDK)+uint32(_consts[4])))
	bMq = *(*int32)(unsafe.Add(a, uint32(aDK)+uint32(_consts[566])))
	HR = 0
	bMr = m.G8
	cB = Fn9617(m, bMr, bMq, bMp, aa)
	a = m.M
	if cB == 0 {
		yk = 2630
		yl = HR
		goto ap
	}
	bMs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cB)
	a = m.M
	xE = 2629
	bMt = m.G1
	bMu = *(*int32)(unsafe.Add(a, uint32(bMt)+uint32(_consts[17])))
	in = Fn9611(m, bMu)
	a = m.M
	if in == 0 {
		aDL = 0
		sH = aDL
		sI = o
		sJ = aDL
		sK = xE
		sL = aa
		sM = HR
		sN = cB
		goto W
	}
	bMv = m.G1
	aDM = *(*int32)(unsafe.Add(a, uint32(bMv)+uint32(_consts[101])))
	bMw = *(*int32)(unsafe.Add(a, uint32(in)+4))
	aDN = *(*int32)(unsafe.Add(a, uint32(bMw)+72))
	if aDN == 0 {
		goto Et
	}
	bMx = m.T0[aDN].(func(*base.Module, int32, int32) int32)(m, in, aDM)
	a = m.M
	HS = bMx
Eu:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = HS
	if HS != 0 {
		goto Ev
	}
	HT = 0
	p = HT
	n = b
	w = o
	q = HT
	x = xE
	r = aa
	s = in
	t = HR
	u = HT
	v = cB
	goto b
Et:
	bMy = m.Env.PyObject_GetAttr(m, in, aDM)
	a = m.M
	HS = bMy
	goto Eu
Ev:
	aDO = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < aDO {
		goto rk
	}
	aDP = aDO + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = aDP
	if aDP != 0 {
		goto rk
	}
	m.Env.X_Py_Dealloc(m, in)
	a = m.M
rk:
	bMz = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bMz
	A5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A5
	bMA = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(bMA)+uint32(_consts[229])))
	if kX == A5 {
		b1 = A5
		b2 = o
		b3 = xE
		b4 = aa
		b5 = cB
		goto o
	}
	aDQ = *(*int32)(unsafe.Add(a, uint32(kX)))
	if 1073741823 < aDQ {
		goto Ew
	}
	*(*int32)(unsafe.Add(a, uint32(kX))) = aDQ + 1
Ew:
	bMB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	xF = m.Env.PyObject_Vectorcall(m, bMB, b+68, int32(-2147483648), kX)
	a = m.M
	aDR = *(*int32)(unsafe.Add(a, uint32(kX)))
	if 1073741823 < aDR {
		goto rl
	}
	aDS = aDR + -1
	*(*int32)(unsafe.Add(a, uint32(kX))) = aDS
	if aDS != 0 {
		goto rl
	}
	m.Env.X_Py_Dealloc(m, kX)
	a = m.M
rl:
	HU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aDT = *(*int32)(unsafe.Add(a, uint32(HU)))
	if 1073741823 < aDT {
		goto rm
	}
	aDU = aDT + -1
	*(*int32)(unsafe.Add(a, uint32(HU))) = aDU
	if aDU != 0 {
		goto rm
	}
	m.Env.X_Py_Dealloc(m, HU)
	a = m.M
rm:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if xF != 0 {
		goto vd
	}
	b1 = A5
	b2 = o
	b3 = xE
	b4 = aa
	b5 = cB
	goto o
ve:
	aDX = m.G1
	bMC = *(*int32)(unsafe.Add(a, uint32(aDX)+uint32(_consts[1])))
	bMD = *(*int32)(unsafe.Add(a, uint32(aDX)+uint32(_consts[566])))
	bME = m.Env.PyDict_SetItem(m, bMC, bMD, qJ)
	a = m.M
	if !(0 <= bME) {
		xG = 0
		c = qJ
		d = b
		e = xG
		f = xG
		g = 2630
		h = cB
		i = aa
		j = xG
		k = xG
		l = xG
		goto a
	}
	aDY = *(*int32)(unsafe.Add(a, uint32(qJ)))
	if 1073741823 < aDY {
		goto rn
	}
	aDZ = aDY + -1
	*(*int32)(unsafe.Add(a, uint32(qJ))) = aDZ
	if aDZ != 0 {
		goto rn
	}
	m.Env.X_Py_Dealloc(m, qJ)
	a = m.M
rn:
	aD0 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < aD0 {
		goto ro
	}
	aD1 = aD0 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = aD1
	if aD1 != 0 {
		goto ro
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
ro:
	aD2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aD2 {
		goto rp
	}
	aD3 = aD2 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = aD3
	if aD3 != 0 {
		goto rp
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
rp:
	aD4 = 2728
	bMF = m.G1
	bMG = *(*int32)(unsafe.Add(a, uint32(bMF)+uint32(_consts[41])))
	cR = Fn9611(m, bMG)
	a = m.M
	if cR == 0 {
		aM = o
		aN = aD4
		goto g
	}
	bMH = m.G1
	bMI = *(*int32)(unsafe.Add(a, uint32(bMH)+uint32(_consts[552])))
	kY = Fn9611(m, bMI)
	a = m.M
	if kY == 0 {
		aNi = aD4
		aNj = cR
		goto gW
	}
	bMJ = m.G1
	bMK = *(*int32)(unsafe.Add(a, uint32(bMJ)+uint32(_consts[531])))
	qK = Fn9611(m, bMK)
	a = m.M
	if qK == 0 {
		qL = 0
		Q = b
		R = qL
		S = qL
		N = kY
		T = 2728
		U = qL
		V = cR
		W = qL
		X = qL
		Y = qL
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qK
	HW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = HW
	bML = m.G1
	xH = *(*int32)(unsafe.Add(a, uint32(bML)+uint32(_consts[580])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = xH
	if xH == 0 {
		xK = qK
		xL = kY
		xM = 2728
		xN = HW
		xO = cR
		goto aq
	}
	aD5 = *(*int32)(unsafe.Add(a, uint32(xH)))
	if 1073741823 < aD5 {
		aD6 = xH
		goto Ex
	}
	*(*int32)(unsafe.Add(a, uint32(xH))) = aD5 + 1
	bMM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aD6 = bMM
Ex:
	qM = m.Env.PyObject_Vectorcall(m, kY, b+68, int32(-2147483648), aD6)
	a = m.M
	aD7 = *(*int32)(unsafe.Add(a, uint32(qK)))
	if 1073741823 < aD7 {
		goto rq
	}
	aD8 = aD7 + -1
	*(*int32)(unsafe.Add(a, uint32(qK))) = aD8
	if aD8 != 0 {
		goto rq
	}
	m.Env.X_Py_Dealloc(m, qK)
	a = m.M
rq:
	HX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aD9 = *(*int32)(unsafe.Add(a, uint32(HX)))
	if 1073741823 < aD9 {
		goto rr
	}
	aEa = aD9 + -1
	*(*int32)(unsafe.Add(a, uint32(HX))) = aEa
	if aEa != 0 {
		goto rr
	}
	m.Env.X_Py_Dealloc(m, HX)
	a = m.M
rr:
	aEb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aEb
	aEc = *(*int32)(unsafe.Add(a, uint32(kY)))
	if 1073741823 < aEc {
		goto rs
	}
	aEd = aEc + -1
	*(*int32)(unsafe.Add(a, uint32(kY))) = aEd
	if aEd != 0 {
		goto rs
	}
	m.Env.X_Py_Dealloc(m, kY)
	a = m.M
rs:
	if qM == 0 {
		xK = 0
		xL = aEb
		xM = 2728
		xN = HW
		xO = cR
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qM
	bMN = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bMN
	qN = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if qN == 0 {
		xI = 0
		p = xI
		n = b
		w = o
		q = xI
		x = 2728
		r = cR
		s = xI
		t = xI
		u = xI
		v = qM
		goto b
	}
	aEe = *(*int32)(unsafe.Add(a, uint32(qM)))
	if 1073741823 < aEe {
		goto rt
	}
	aEf = aEe + -1
	*(*int32)(unsafe.Add(a, uint32(qM))) = aEf
	if aEf != 0 {
		goto rt
	}
	m.Env.X_Py_Dealloc(m, qM)
	a = m.M
rt:
	qO = Fn9618(m, cR, qN)
	a = m.M
	if qO == 0 {
		qP = 0
		Q = b
		R = qP
		S = qP
		N = qN
		T = 2728
		U = qP
		V = cR
		W = qP
		X = qP
		Y = qP
		goto d
	}
	aEg = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < aEg {
		goto ru
	}
	aEh = aEg + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = aEh
	if aEh != 0 {
		goto ru
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
ru:
	aEi = *(*int32)(unsafe.Add(a, uint32(qN)))
	if 1073741823 < aEi {
		goto rv
	}
	aEj = aEi + -1
	*(*int32)(unsafe.Add(a, uint32(qN))) = aEj
	if aEj != 0 {
		goto rv
	}
	m.Env.X_Py_Dealloc(m, qN)
	a = m.M
rv:
	aEk = 0
	aEl = m.G1
	bMO = *(*int32)(unsafe.Add(a, uint32(aEl)+uint32(_consts[1])))
	bMP = *(*int32)(unsafe.Add(a, uint32(aEl)+uint32(_consts[581])))
	bMQ = m.Env.PyDict_SetItem(m, bMO, bMP, qO)
	a = m.M
	if !(aEk <= bMQ) {
		xJ = 0
		p = xJ
		n = b
		w = o
		q = xJ
		x = 2728
		r = xJ
		s = xJ
		t = aEk
		u = xJ
		v = qO
		goto b
	}
	aEm = *(*int32)(unsafe.Add(a, uint32(qO)))
	if 1073741823 < aEm {
		goto rw
	}
	aEn = aEm + -1
	*(*int32)(unsafe.Add(a, uint32(qO))) = aEn
	if aEn != 0 {
		goto rw
	}
	m.Env.X_Py_Dealloc(m, qO)
	a = m.M
rw:
	HY = 2804
	bMR = m.G1
	bMS = *(*int32)(unsafe.Add(a, uint32(bMR)+uint32(_consts[41])))
	d1 = Fn9611(m, bMS)
	a = m.M
	if d1 == 0 {
		aM = o
		aN = HY
		goto g
	}
	bMT = m.G1
	bMU = *(*int32)(unsafe.Add(a, uint32(bMT)+uint32(_consts[566])))
	aEo = Fn9611(m, bMU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aEo
	if aEo == 0 {
		K0 = o
		K1 = HY
		K2 = d1
		goto b2
	}
	bMV = m.G1
	bMW = *(*int32)(unsafe.Add(a, uint32(bMV)+uint32(_consts[531])))
	qQ = Fn9611(m, bMW)
	a = m.M
	if qQ == 0 {
		K0 = o
		K1 = HY
		K2 = d1
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qQ
	HZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = HZ
	bMX = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(bMX)+uint32(_consts[580])))
	if kZ == HZ {
		aEx = qQ
		goto Ey
	}
	aEp = *(*int32)(unsafe.Add(a, uint32(kZ)))
	if 1073741823 < aEp {
		goto Ez
	}
	*(*int32)(unsafe.Add(a, uint32(kZ))) = aEp + 1
Ez:
	bMY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	qR = m.Env.PyObject_Vectorcall(m, bMY, b+68, int32(-2147483648), kZ)
	a = m.M
	aEq = *(*int32)(unsafe.Add(a, uint32(qQ)))
	if 1073741823 < aEq {
		goto rx
	}
	aEr = aEq + -1
	*(*int32)(unsafe.Add(a, uint32(qQ))) = aEr
	if aEr != 0 {
		goto rx
	}
	m.Env.X_Py_Dealloc(m, qQ)
	a = m.M
rx:
	aEs = *(*int32)(unsafe.Add(a, uint32(kZ)))
	if 1073741823 < aEs {
		goto ry
	}
	aEt = aEs + -1
	*(*int32)(unsafe.Add(a, uint32(kZ))) = aEt
	if aEt != 0 {
		goto ry
	}
	m.Env.X_Py_Dealloc(m, kZ)
	a = m.M
ry:
	H0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aEu = *(*int32)(unsafe.Add(a, uint32(H0)))
	if 1073741823 < aEu {
		goto rz
	}
	aEv = aEu + -1
	*(*int32)(unsafe.Add(a, uint32(H0))) = aEv
	if aEv != 0 {
		goto rz
	}
	m.Env.X_Py_Dealloc(m, H0)
	a = m.M
rz:
	aEw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aEw
	if qR != 0 {
		goto EA
	}
	aEx = aEw
Ey:
	xK = aEx
	xL = HZ
	xM = 2804
	xN = d1
	xO = 0
	goto aq
EA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qR
	bMZ = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bMZ
	aEy = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aEy
	if aEy == 0 {
		qS = 0
		Q = b
		R = qS
		S = qS
		N = qR
		T = 2804
		U = d1
		V = qS
		W = qS
		X = qS
		Y = qS
		goto d
	}
	aEz = *(*int32)(unsafe.Add(a, uint32(qR)))
	if 1073741823 < aEz {
		goto rA
	}
	aEA = aEz + -1
	*(*int32)(unsafe.Add(a, uint32(qR))) = aEA
	if aEA != 0 {
		goto rA
	}
	m.Env.X_Py_Dealloc(m, qR)
	a = m.M
rA:
	bM0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	qT = Fn9618(m, d1, bM0)
	a = m.M
	if qT == 0 {
		A6 = 0
		sH = A6
		sI = o
		sJ = A6
		sK = 2804
		sL = A6
		sM = A6
		sN = d1
		goto W
	}
	aEB = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < aEB {
		goto rB
	}
	aEC = aEB + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = aEC
	if aEC != 0 {
		goto rB
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
rB:
	H1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aED = *(*int32)(unsafe.Add(a, uint32(H1)))
	if 1073741823 < aED {
		goto rC
	}
	aEE = aED + -1
	*(*int32)(unsafe.Add(a, uint32(H1))) = aEE
	if aEE != 0 {
		goto rC
	}
	m.Env.X_Py_Dealloc(m, H1)
	a = m.M
rC:
	H2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H2
	aEF = m.G1
	bM1 = *(*int32)(unsafe.Add(a, uint32(aEF)+uint32(_consts[1])))
	bM2 = *(*int32)(unsafe.Add(a, uint32(aEF)+uint32(_consts[582])))
	bM3 = m.Env.PyDict_SetItem(m, bM1, bM2, qT)
	a = m.M
	if !(H2 <= bM3) {
		qU = 0
		Q = b
		R = H2
		S = qU
		N = qT
		T = 2804
		U = qU
		V = qU
		W = qU
		X = qU
		Y = qU
		goto d
	}
	aEG = *(*int32)(unsafe.Add(a, uint32(qT)))
	if 1073741823 < aEG {
		goto rD
	}
	aEH = aEG + -1
	*(*int32)(unsafe.Add(a, uint32(qT))) = aEH
	if aEH != 0 {
		goto rD
	}
	m.Env.X_Py_Dealloc(m, qT)
	a = m.M
rD:
	bM4 = m.G1
	bM5 = *(*int32)(unsafe.Add(a, uint32(bM4)+uint32(_consts[41])))
	fS = Fn9611(m, bM5)
	a = m.M
	if fS == 0 {
		cp = o
		cq = 2851
		cr = 0
		goto t
	}
	bM6 = m.G1
	bM7 = *(*int32)(unsafe.Add(a, uint32(bM6)+uint32(_consts[552])))
	k0 = Fn9611(m, bM7)
	a = m.M
	if k0 == 0 {
		goto g3
	}
	bM8 = m.G1
	bM9 = *(*int32)(unsafe.Add(a, uint32(bM8)+uint32(_consts[543])))
	qV = Fn9611(m, bM9)
	a = m.M
	if qV == 0 {
		qW = 0
		c = k0
		d = b
		e = qW
		f = fS
		g = 2851
		h = qW
		i = qW
		j = qW
		k = qW
		l = qW
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qV
	aEI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aEI
	bNa = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(bNa)+uint32(_consts[580])))
	if k1 != 0 {
		goto EB
	}
	aES = k0
	aET = qV
EC:
	H6 = aES
	H7 = aET
	H8 = fS
	H9 = 2851
	Ia = aEI
	Ib = 0
	goto hb
ED:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aEQ
	bNc = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bNc
	qX = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if qX == 0 {
		goto g3
	}
	H3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aEU = *(*int32)(unsafe.Add(a, uint32(H3)))
	if 1073741823 < aEU {
		goto rE
	}
	aEV = aEU + -1
	*(*int32)(unsafe.Add(a, uint32(H3))) = aEV
	if aEV != 0 {
		goto rE
	}
	m.Env.X_Py_Dealloc(m, H3)
	a = m.M
rE:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aEW = Fn9618(m, fS, qX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aEW
	if aEW != 0 {
		goto EE
	}
	qY = 0
	c = qX
	d = b
	e = qY
	f = fS
	g = 2851
	h = qY
	i = qY
	j = qY
	k = qY
	l = qY
	goto a
EB:
	aEJ = *(*int32)(unsafe.Add(a, uint32(k1)))
	if 1073741823 < aEJ {
		goto EF
	}
	*(*int32)(unsafe.Add(a, uint32(k1))) = aEJ + 1
EF:
	bNb = m.Env.PyObject_Vectorcall(m, k0, b+68, int32(-2147483648), k1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bNb
	aEK = *(*int32)(unsafe.Add(a, uint32(qV)))
	if 1073741823 < aEK {
		goto rF
	}
	aEL = aEK + -1
	*(*int32)(unsafe.Add(a, uint32(qV))) = aEL
	if aEL != 0 {
		goto rF
	}
	m.Env.X_Py_Dealloc(m, qV)
	a = m.M
rF:
	aEM = *(*int32)(unsafe.Add(a, uint32(k1)))
	if 1073741823 < aEM {
		goto rG
	}
	aEN = aEM + -1
	*(*int32)(unsafe.Add(a, uint32(k1))) = aEN
	if aEN != 0 {
		goto rG
	}
	m.Env.X_Py_Dealloc(m, k1)
	a = m.M
rG:
	aEO = *(*int32)(unsafe.Add(a, uint32(k0)))
	if 1073741823 < aEO {
		goto rH
	}
	aEP = aEO + -1
	*(*int32)(unsafe.Add(a, uint32(k0))) = aEP
	if aEP != 0 {
		goto rH
	}
	m.Env.X_Py_Dealloc(m, k0)
	a = m.M
rH:
	aEQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aEQ != 0 {
		goto ED
	}
	aER = 0
	aES = aER
	aET = aER
	goto EC
EE:
	aEX = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < aEX {
		goto rI
	}
	aEY = aEX + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = aEY
	if aEY != 0 {
		goto rI
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
rI:
	aEZ = *(*int32)(unsafe.Add(a, uint32(qX)))
	if 1073741823 < aEZ {
		goto rJ
	}
	aE0 = aEZ + -1
	*(*int32)(unsafe.Add(a, uint32(qX))) = aE0
	if aE0 != 0 {
		goto rJ
	}
	m.Env.X_Py_Dealloc(m, qX)
	a = m.M
rJ:
	aE1 = 0
	aE2 = m.G1
	bNd = *(*int32)(unsafe.Add(a, uint32(aE2)+uint32(_consts[1])))
	bNe = *(*int32)(unsafe.Add(a, uint32(aE2)+uint32(_consts[583])))
	bNf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bNg = m.Env.PyDict_SetItem(m, bNd, bNe, bNf)
	a = m.M
	if !(aE1 <= bNg) {
		cp = o
		cq = 2851
		cr = aE1
		goto t
	}
	H4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aE3 = *(*int32)(unsafe.Add(a, uint32(H4)))
	if 1073741823 < aE3 {
		goto rK
	}
	aE4 = aE3 + -1
	*(*int32)(unsafe.Add(a, uint32(H4))) = aE4
	if aE4 != 0 {
		goto rK
	}
	m.Env.X_Py_Dealloc(m, H4)
	a = m.M
rK:
	aE5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE5
	bNh = m.G1
	bNi = *(*int32)(unsafe.Add(a, uint32(bNh)+uint32(_consts[41])))
	aE6 = Fn9611(m, bNi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE6
	H5 = 2870
	if aE6 == aE5 {
		aM = o
		aN = H5
		goto g
	}
	bNj = m.G1
	bNk = *(*int32)(unsafe.Add(a, uint32(bNj)+uint32(_consts[566])))
	k2 = Fn9611(m, bNk)
	a = m.M
	if k2 == 0 {
		aM = o
		aN = H5
		goto g
	}
	bNl = m.G1
	bNm = *(*int32)(unsafe.Add(a, uint32(bNl)+uint32(_consts[543])))
	qZ = Fn9611(m, bNm)
	a = m.M
	if qZ == 0 {
		aE7 = 0
		gf = aE7
		gg = o
		gh = aE7
		gi = H5
		gj = k2
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qZ
	aE8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE8
	bNn = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(bNn)+uint32(_consts[580])))
	if k3 != 0 {
		goto EG
	}
	aFh = qZ
	aFi = k2
EH:
	xK = aFh
	xL = aE8
	xM = 2870
	xN = 0
	xO = aFi
	goto aq
EG:
	aE9 = *(*int32)(unsafe.Add(a, uint32(k3)))
	if 1073741823 < aE9 {
		goto EI
	}
	*(*int32)(unsafe.Add(a, uint32(k3))) = aE9 + 1
EI:
	q0 = m.Env.PyObject_Vectorcall(m, k2, b+68, int32(-2147483648), k3)
	a = m.M
	aFa = *(*int32)(unsafe.Add(a, uint32(qZ)))
	if 1073741823 < aFa {
		goto rL
	}
	aFb = aFa + -1
	*(*int32)(unsafe.Add(a, uint32(qZ))) = aFb
	if aFb != 0 {
		goto rL
	}
	m.Env.X_Py_Dealloc(m, qZ)
	a = m.M
rL:
	aFc = *(*int32)(unsafe.Add(a, uint32(k3)))
	if 1073741823 < aFc {
		goto rM
	}
	aFd = aFc + -1
	*(*int32)(unsafe.Add(a, uint32(k3))) = aFd
	if aFd != 0 {
		goto rM
	}
	m.Env.X_Py_Dealloc(m, k3)
	a = m.M
rM:
	aFe = *(*int32)(unsafe.Add(a, uint32(k2)))
	if 1073741823 < aFe {
		goto rN
	}
	aFf = aFe + -1
	*(*int32)(unsafe.Add(a, uint32(k2))) = aFf
	if aFf != 0 {
		goto rN
	}
	m.Env.X_Py_Dealloc(m, k2)
	a = m.M
rN:
	if q0 != 0 {
		goto uC
	}
	aFg = 0
	aFh = aFg
	aFi = aFg
	goto EH
uD:
	aFj = *(*int32)(unsafe.Add(a, uint32(q0)))
	if 1073741823 < aFj {
		goto rO
	}
	aFk = aFj + -1
	*(*int32)(unsafe.Add(a, uint32(q0))) = aFk
	if aFk != 0 {
		goto rO
	}
	m.Env.X_Py_Dealloc(m, q0)
	a = m.M
rO:
	bNp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	q2 = Fn9618(m, bNp, q1)
	a = m.M
	if q2 == 0 {
		Ic = 0
		dc = Ic
		dd = o
		de = Ic
		df = 2870
		dg = q1
		dh = Ic
		goto y
	}
	Id = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aFl = *(*int32)(unsafe.Add(a, uint32(Id)))
	if 1073741823 < aFl {
		goto rP
	}
	aFm = aFl + -1
	*(*int32)(unsafe.Add(a, uint32(Id))) = aFm
	if aFm != 0 {
		goto rP
	}
	m.Env.X_Py_Dealloc(m, Id)
	a = m.M
rP:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aFn = *(*int32)(unsafe.Add(a, uint32(q1)))
	if 1073741823 < aFn {
		goto rQ
	}
	aFo = aFn + -1
	*(*int32)(unsafe.Add(a, uint32(q1))) = aFo
	if aFo != 0 {
		goto rQ
	}
	m.Env.X_Py_Dealloc(m, q1)
	a = m.M
rQ:
	aFp = m.G1
	bNq = *(*int32)(unsafe.Add(a, uint32(aFp)+uint32(_consts[1])))
	bNr = *(*int32)(unsafe.Add(a, uint32(aFp)+uint32(_consts[584])))
	bNs = m.Env.PyDict_SetItem(m, bNq, bNr, q2)
	a = m.M
	if !(0 <= bNs) {
		k5 = 0
		c = q2
		d = b
		e = k5
		f = k5
		g = 2870
		h = k5
		i = k5
		j = k5
		k = k5
		l = k5
		goto a
	}
	aFq = *(*int32)(unsafe.Add(a, uint32(q2)))
	if 1073741823 < aFq {
		goto rR
	}
	aFr = aFq + -1
	*(*int32)(unsafe.Add(a, uint32(q2))) = aFr
	if aFr != 0 {
		goto rR
	}
	m.Env.X_Py_Dealloc(m, q2)
	a = m.M
rR:
	bNt = m.G1
	bNu = *(*int32)(unsafe.Add(a, uint32(bNt)+uint32(_consts[71])))
	aFs = Fn9611(m, bNu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aFs
	Ie = 2891
	if aFs == 0 {
		aM = o
		aN = Ie
		goto g
	}
	bNv = m.G1
	bNw = *(*int32)(unsafe.Add(a, uint32(bNv)+uint32(_consts[11])))
	xP = Fn9611(m, bNw)
	a = m.M
	if xP == 0 {
		aM = o
		aN = Ie
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = xP
	bNx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	q3 = Fn9612(m, bNx, b+68, -2147483647)
	a = m.M
	aFt = *(*int32)(unsafe.Add(a, uint32(xP)))
	if 1073741823 < aFt {
		goto rS
	}
	aFu = aFt + -1
	*(*int32)(unsafe.Add(a, uint32(xP))) = aFu
	if aFu != 0 {
		goto rS
	}
	m.Env.X_Py_Dealloc(m, xP)
	a = m.M
rS:
	If = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aFv = *(*int32)(unsafe.Add(a, uint32(If)))
	if 1073741823 < aFv {
		goto rT
	}
	aFw = aFv + -1
	*(*int32)(unsafe.Add(a, uint32(If))) = aFw
	if aFw != 0 {
		goto rT
	}
	m.Env.X_Py_Dealloc(m, If)
	a = m.M
rT:
	aFx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aFx
	if q3 == aFx {
		aM = o
		aN = Ie
		goto g
	}
	aFy = m.G1
	bNy = *(*int32)(unsafe.Add(a, uint32(aFy)+uint32(_consts[1])))
	bNz = *(*int32)(unsafe.Add(a, uint32(aFy)+uint32(_consts[585])))
	bNA = m.Env.PyDict_SetItem(m, bNy, bNz, q3)
	a = m.M
	if !(0 <= bNA) {
		k6 = 0
		c = q3
		d = b
		e = k6
		f = k6
		g = 2891
		h = k6
		i = k6
		j = k6
		k = k6
		l = k6
		goto a
	}
	aFz = *(*int32)(unsafe.Add(a, uint32(q3)))
	if 1073741823 < aFz {
		goto rU
	}
	aFA = aFz + -1
	*(*int32)(unsafe.Add(a, uint32(q3))) = aFA
	if aFA != 0 {
		goto rU
	}
	m.Env.X_Py_Dealloc(m, q3)
	a = m.M
rU:
	aFB = 0
	A7 = m.G1
	bNB = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[4])))
	aFC = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[586])))
	bNC = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[91])))
	bND = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[587])))
	aj = Fn9615(m, aFB, bNB, aFC, aFC, bNC, bND)
	a = m.M
	if aj == 0 {
		cp = o
		cq = 2895
		cr = aFB
		goto t
	}
	Ig = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ig
	if Ig == 0 {
		k7 = 0
		c = aj
		d = b
		e = k7
		f = k7
		g = 2895
		h = k7
		i = k7
		j = k7
		k = k7
		l = k7
		goto a
	}
	aFD = m.G1
	bNE = *(*int32)(unsafe.Add(a, uint32(aFD)+uint32(_consts[588])))
	bNF = *(*int32)(unsafe.Add(a, uint32(aFD)+uint32(_consts[589])))
	bNG = m.Env.PyDict_SetItem(m, Ig, bNE, bNF)
	a = m.M
	if bNG < 0 {
		goto cF
	}
	aFE = m.G1
	bNH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bNI = *(*int32)(unsafe.Add(a, uint32(aFE)+uint32(_consts[590])))
	bNJ = *(*int32)(unsafe.Add(a, uint32(aFE)+uint32(_consts[591])))
	bNK = m.Env.PyDict_SetItem(m, bNH, bNI, bNJ)
	a = m.M
	if bNK < 0 {
		goto cF
	}
	bNL = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bNM = m.G16
	bNN = m.G1
	aFF = *(*int32)(unsafe.Add(a, uint32(bNN)+uint32(_consts[95])))
	aFG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bNL != bNM {
		goto EJ
	}
	bNO = m.Env.PyDict_SetItem(m, aj, aFF, aFG)
	a = m.M
	aFH = bNO
EK:
	if aFH < 0 {
		goto cF
	}
	Ih = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aFI = *(*int32)(unsafe.Add(a, uint32(Ih)))
	if 1073741823 < aFI {
		goto rV
	}
	aFJ = aFI + -1
	*(*int32)(unsafe.Add(a, uint32(Ih))) = aFJ
	if aFJ != 0 {
		goto rV
	}
	m.Env.X_Py_Dealloc(m, Ih)
	a = m.M
rV:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	bNQ = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bNR = m.G16
	bNS = m.G1
	aFK = *(*int32)(unsafe.Add(a, uint32(bNS)+uint32(_consts[588])))
	if bNQ != bNR {
		goto EL
	}
	bNT = m.G5
	bNU = m.Env.PyDict_SetItem(m, aj, aFK, bNT)
	a = m.M
	aFL = bNU
EM:
	if 0 <= aFL {
		goto EN
	}
	k8 = 0
	c = aj
	d = b
	e = k8
	f = k8
	g = 2920
	h = k8
	i = k8
	j = k8
	k = k8
	l = k8
	goto a
EJ:
	bNP = m.Env.PyObject_SetItem(m, aj, aFF, aFG)
	a = m.M
	aFH = bNP
	goto EK
EL:
	bNV = m.G5
	bNW = m.Env.PyObject_SetItem(m, aj, aFK, bNV)
	a = m.M
	aFL = bNW
	goto EM
EN:
	bNX = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bNY = m.G16
	bNZ = m.G1
	aFM = *(*int32)(unsafe.Add(a, uint32(bNZ)+uint32(_consts[590])))
	if bNX != bNY {
		goto EO
	}
	bN0 = m.G5
	bN1 = m.Env.PyDict_SetItem(m, aj, aFM, bN0)
	a = m.M
	aFN = bN1
EP:
	if 0 <= aFN {
		goto EQ
	}
	k9 = 0
	c = aj
	d = b
	e = k9
	f = k9
	g = 2921
	h = k9
	i = k9
	j = k9
	k = k9
	l = k9
	goto a
EO:
	bN2 = m.G5
	bN3 = m.Env.PyObject_SetItem(m, aj, aFM, bN2)
	a = m.M
	aFN = bN3
	goto EP
EQ:
	bN4 = m.G1
	bN5 = *(*int32)(unsafe.Add(a, uint32(bN4)+uint32(_consts[40])))
	io = Fn9611(m, bN5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = io
	if io == 0 {
		la = 0
		c = aj
		d = b
		e = la
		f = la
		g = 2926
		h = la
		i = la
		j = la
		k = la
		l = la
		goto a
	}
	bN6 = m.G18
	if io == bN6 {
		goto rW
	}
	bN7 = m.G17
	if io == bN7 {
		goto rW
	}
	bN8 = m.G5
	if io != bN8 {
		goto ER
	}
rW:
	bN9 = m.G18
	A8 = io
	aFP = base.B2i32(io != bN9)
ES:
	aFQ = *(*int32)(unsafe.Add(a, uint32(A8)))
	if 1073741823 < aFQ {
		goto rX
	}
	aFR = aFQ + -1
	*(*int32)(unsafe.Add(a, uint32(A8))) = aFR
	if aFR != 0 {
		goto rX
	}
	m.Env.X_Py_Dealloc(m, A8)
	a = m.M
rX:
	aFS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aFS
	if aFP == aFS {
		goto br
	}
	Ii = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ii
	if Ii == 0 {
		goto bo
	}
	aFT = m.G1
	bOb = *(*int32)(unsafe.Add(a, uint32(aFT)+uint32(_consts[189])))
	bOc = *(*int32)(unsafe.Add(a, uint32(aFT)+uint32(_consts[123])))
	bOd = m.Env.PyDict_SetItem(m, Ii, bOb, bOc)
	a = m.M
	if bOd < 0 {
		goto bo
	}
	aFU = m.G1
	bOe = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bOf = *(*int32)(unsafe.Add(a, uint32(aFU)+uint32(_consts[96])))
	bOg = *(*int32)(unsafe.Add(a, uint32(aFU)+uint32(_consts[205])))
	bOh = m.Env.PyDict_SetItem(m, bOe, bOf, bOg)
	a = m.M
	if bOh < 0 {
		goto bo
	}
	xQ = m.G1
	Ij = 0
	bOi = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[592])))
	bOj = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[91])))
	bOk = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[1])))
	bOl = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[593])))
	fU = Fn9616(m, xQ+909136, Ij, bOi, Ij, bOj, bOk, bOl)
	a = m.M
	if fU == Ij {
		goto bo
	}
	bOm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fU)
	a = m.M
	Ik = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(fU)+76)) = Ik
	aFV = *(*int32)(unsafe.Add(a, uint32(Ik)))
	if 1073741823 < aFV {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(Ik))) = aFV + 1
	Il = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aFW = *(*int32)(unsafe.Add(a, uint32(Il)))
	if 1073741823 < aFW {
		goto d8
	}
	aFX = aFW + -1
	*(*int32)(unsafe.Add(a, uint32(Il))) = aFX
	if aFX != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, Il)
	a = m.M
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	bOn = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bOo = m.G16
	bOp = m.G1
	aFY = *(*int32)(unsafe.Add(a, uint32(bOp)+uint32(_consts[585])))
	if bOn != bOo {
		goto ET
	}
	bOq = m.Env.PyDict_SetItem(m, aj, aFY, fU)
	a = m.M
	aFZ = bOq
EU:
	if 0 <= aFZ {
		goto EV
	}
	aF0 = 0
	aM7 = aF0
	aM8 = aF0
	aM9 = fU
	goto g5
ER:
	aFO = m.Env.PyObject_IsTrue(m, io)
	a = m.M
	if !(0 <= aFO) {
		lb = 0
		c = aj
		d = b
		e = lb
		f = lb
		g = 2926
		h = lb
		i = lb
		j = lb
		k = lb
		l = lb
		goto a
	}
	bOa = *(*int32)(unsafe.Add(a, uint32(b)+52))
	A8 = bOa
	aFP = base.B2i32(aFO == 0)
	goto ES
br:
	aF3 = m.G1
	aF4 = *(*int32)(unsafe.Add(a, uint32(aF3)+uint32(_consts[100])))
	Im = *(*int32)(unsafe.Add(a, uint32(aF3)+uint32(_consts[594])))
	bOs = *(*int32)(unsafe.Add(a, uint32(Im)+4))
	aF5 = *(*int32)(unsafe.Add(a, uint32(bOs)+72))
	if aF5 == 0 {
		goto EW
	}
	bOt = m.T0[aF5].(func(*base.Module, int32, int32) int32)(m, Im, aF4)
	a = m.M
	ip = bOt
EX:
	if ip != 0 {
		goto EY
	}
	lc = 0
	c = aj
	d = b
	e = lc
	f = lc
	g = 2938
	h = lc
	i = lc
	j = lc
	k = lc
	l = lc
	goto a
ET:
	bOr = m.Env.PyObject_SetItem(m, aj, aFY, fU)
	a = m.M
	aFZ = bOr
	goto EU
EV:
	aF1 = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < aF1 {
		goto br
	}
	aF2 = aF1 + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = aF2
	if aF2 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
	goto br
EW:
	bOu = m.Env.PyObject_GetAttr(m, Im, aF4)
	a = m.M
	ip = bOu
	goto EX
EY:
	bOv = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bOw = m.G16
	bOx = m.G1
	aF6 = *(*int32)(unsafe.Add(a, uint32(bOx)+uint32(_consts[100])))
	if bOv != bOw {
		goto EZ
	}
	bOy = m.Env.PyDict_SetItem(m, aj, aF6, ip)
	a = m.M
	aF7 = bOy
E0:
	if 0 <= aF7 {
		goto E1
	}
	q4 = 0
	c = aj
	d = b
	e = q4
	f = q4
	g = 2938
	h = ip
	i = q4
	j = q4
	k = q4
	l = q4
	goto a
EZ:
	bOz = m.Env.PyObject_SetItem(m, aj, aF6, ip)
	a = m.M
	aF7 = bOz
	goto E0
E1:
	aF8 = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < aF8 {
		goto rY
	}
	aF9 = aF8 + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = aF9
	if aF9 != 0 {
		goto rY
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
rY:
	aGa = m.G1
	bOA = *(*int32)(unsafe.Add(a, uint32(aGa)+uint32(_consts[4])))
	bOB = *(*int32)(unsafe.Add(a, uint32(aGa)+uint32(_consts[586])))
	bOC = m.G8
	cC = Fn9617(m, bOC, bOB, bOA, aj)
	a = m.M
	if cC == 0 {
		ld = 0
		c = aj
		d = b
		e = ld
		f = ld
		g = 2895
		h = ld
		i = ld
		j = ld
		k = ld
		l = ld
		goto a
	}
	bOD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cC)
	a = m.M
	xR = 2894
	bOE = m.G1
	bOF = *(*int32)(unsafe.Add(a, uint32(bOE)+uint32(_consts[17])))
	iq = Fn9611(m, bOF)
	a = m.M
	if iq == 0 {
		In = 0
		bz = aj
		bA = In
		bB = In
		bC = xR
		bD = cC
		bE = In
		goto m
	}
	bOG = m.G1
	aGb = *(*int32)(unsafe.Add(a, uint32(bOG)+uint32(_consts[101])))
	bOH = *(*int32)(unsafe.Add(a, uint32(iq)+4))
	aGc = *(*int32)(unsafe.Add(a, uint32(bOH)+72))
	if aGc == 0 {
		goto E2
	}
	bOI = m.T0[aGc].(func(*base.Module, int32, int32) int32)(m, iq, aGb)
	a = m.M
	le = bOI
E3:
	if le != 0 {
		goto E4
	}
	aGd = 0
	bz = aj
	bA = iq
	bB = aGd
	bC = xR
	bD = cC
	bE = aGd
	goto m
E2:
	bOJ = m.Env.PyObject_GetAttr(m, iq, aGb)
	a = m.M
	le = bOJ
	goto E3
E4:
	aGe = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < aGe {
		goto rZ
	}
	aGf = aGe + -1
	*(*int32)(unsafe.Add(a, uint32(iq))) = aGf
	if aGf != 0 {
		goto rZ
	}
	m.Env.X_Py_Dealloc(m, iq)
	a = m.M
rZ:
	bOK = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bOK
	Io = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Io
	bOL = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(bOL)+uint32(_consts[229])))
	if lf == 0 {
		bz = aj
		bA = 0
		bB = Io
		bC = xR
		bD = cC
		bE = le
		goto m
	}
	aGg = *(*int32)(unsafe.Add(a, uint32(lf)))
	if 1073741823 < aGg {
		goto E5
	}
	*(*int32)(unsafe.Add(a, uint32(lf))) = aGg + 1
E5:
	xS = m.Env.PyObject_Vectorcall(m, le, b+68, int32(-2147483648), lf)
	a = m.M
	aGh = *(*int32)(unsafe.Add(a, uint32(lf)))
	if 1073741823 < aGh {
		goto r0
	}
	aGi = aGh + -1
	*(*int32)(unsafe.Add(a, uint32(lf))) = aGi
	if aGi != 0 {
		goto r0
	}
	m.Env.X_Py_Dealloc(m, lf)
	a = m.M
r0:
	aGj = *(*int32)(unsafe.Add(a, uint32(le)))
	if 1073741823 < aGj {
		goto r1
	}
	aGk = aGj + -1
	*(*int32)(unsafe.Add(a, uint32(le))) = aGk
	if aGk != 0 {
		goto r1
	}
	m.Env.X_Py_Dealloc(m, le)
	a = m.M
r1:
	if xS == 0 {
		aGl = 0
		bz = aj
		bA = aGl
		bB = Io
		bC = xR
		bD = cC
		bE = aGl
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aGm = Fn9612(m, xS, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aGm
	aGn = *(*int32)(unsafe.Add(a, uint32(xS)))
	if 1073741823 < aGn {
		Ip = aGm
		goto E6
	}
	aGo = aGn + -1
	*(*int32)(unsafe.Add(a, uint32(xS))) = aGo
	if aGo != 0 {
		goto E7
	}
	m.Env.X_Py_Dealloc(m, xS)
	a = m.M
E7:
	bOM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Ip = bOM
E6:
	if Ip == 0 {
		q5 = 0
		c = aj
		d = b
		e = q5
		f = q5
		g = xR
		h = cC
		i = q5
		j = q5
		k = q5
		l = q5
		goto a
	}
	aGp = m.G1
	bON = *(*int32)(unsafe.Add(a, uint32(aGp)+uint32(_consts[1])))
	bOO = *(*int32)(unsafe.Add(a, uint32(aGp)+uint32(_consts[586])))
	bOP = m.Env.PyDict_SetItem(m, bON, bOO, Ip)
	a = m.M
	if !(0 <= bOP) {
		aGq = 0
		aNa = aGq
		aNb = aGq
		aNc = cC
		goto g4
	}
	Iq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aGr = *(*int32)(unsafe.Add(a, uint32(Iq)))
	if 1073741823 < aGr {
		goto r2
	}
	aGs = aGr + -1
	*(*int32)(unsafe.Add(a, uint32(Iq))) = aGs
	if aGs != 0 {
		goto r2
	}
	m.Env.X_Py_Dealloc(m, Iq)
	a = m.M
r2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aGt = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < aGt {
		goto r3
	}
	aGu = aGt + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = aGu
	if aGu != 0 {
		goto r3
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
r3:
	aGv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aGv {
		goto r4
	}
	aGw = aGv + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = aGw
	if aGw != 0 {
		goto r4
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
r4:
	aGx = 0
	A9 = m.G1
	bOQ = *(*int32)(unsafe.Add(a, uint32(A9)+uint32(_consts[4])))
	aGy = *(*int32)(unsafe.Add(a, uint32(A9)+uint32(_consts[27])))
	bOR = *(*int32)(unsafe.Add(a, uint32(A9)+uint32(_consts[91])))
	bOS = *(*int32)(unsafe.Add(a, uint32(A9)+uint32(_consts[595])))
	aQ = Fn9615(m, aGx, bOQ, aGy, aGy, bOR, bOS)
	a = m.M
	if aQ == 0 {
		cp = o
		cq = 2942
		cr = aGx
		goto t
	}
	ir = m.Env.PyDict_New(m)
	a = m.M
	if ir == 0 {
		lg = 0
		c = aQ
		d = b
		e = lg
		f = lg
		g = 2942
		h = lg
		i = lg
		j = lg
		k = lg
		l = lg
		goto a
	}
	aGz = m.G1
	bOT = *(*int32)(unsafe.Add(a, uint32(aGz)+uint32(_consts[596])))
	bOU = *(*int32)(unsafe.Add(a, uint32(aGz)+uint32(_consts[123])))
	bOV = m.Env.PyDict_SetItem(m, ir, bOT, bOU)
	a = m.M
	if bOV < 0 {
		goto g7
	}
	bOW = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	bOX = m.G16
	bOY = m.G1
	aGA = *(*int32)(unsafe.Add(a, uint32(bOY)+uint32(_consts[95])))
	if bOW != bOX {
		goto E8
	}
	bOZ = m.Env.PyDict_SetItem(m, aQ, aGA, ir)
	a = m.M
	aGB = bOZ
E9:
	if aGB < 0 {
		goto g7
	}
	aGC = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < aGC {
		goto r5
	}
	aGD = aGC + -1
	*(*int32)(unsafe.Add(a, uint32(ir))) = aGD
	if aGD != 0 {
		goto r5
	}
	m.Env.X_Py_Dealloc(m, ir)
	a = m.M
r5:
	d2 = m.Env.PyDict_New(m)
	a = m.M
	if d2 != 0 {
		goto Fa
	}
	lh = 0
	c = aQ
	d = b
	e = lh
	f = lh
	g = 3016
	h = lh
	i = lh
	j = lh
	k = lh
	l = lh
	goto a
E8:
	bO0 = m.Env.PyObject_SetItem(m, aQ, aGA, ir)
	a = m.M
	aGB = bO0
	goto E9
Fa:
	aGE = m.G1
	bO1 = *(*int32)(unsafe.Add(a, uint32(aGE)+uint32(_consts[597])))
	bO2 = *(*int32)(unsafe.Add(a, uint32(aGE)+uint32(_consts[205])))
	bO3 = m.Env.PyDict_SetItem(m, d2, bO1, bO2)
	a = m.M
	if bO3 < 0 {
		goto bp
	}
	aGF = m.G1
	bO4 = *(*int32)(unsafe.Add(a, uint32(aGF)+uint32(_consts[194])))
	bO5 = *(*int32)(unsafe.Add(a, uint32(aGF)+uint32(_consts[74])))
	bO6 = m.Env.PyDict_SetItem(m, d2, bO4, bO5)
	a = m.M
	if bO6 < 0 {
		goto bp
	}
	aGG = m.G1
	bO7 = *(*int32)(unsafe.Add(a, uint32(aGG)+uint32(_consts[96])))
	bO8 = *(*int32)(unsafe.Add(a, uint32(aGG)+uint32(_consts[55])))
	bO9 = m.Env.PyDict_SetItem(m, d2, bO7, bO8)
	a = m.M
	if bO9 < 0 {
		goto bp
	}
	xT = m.G1
	Ir = 0
	bPa = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[598])))
	bPb = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[91])))
	bPc = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[1])))
	bPd = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[599])))
	Is = Fn9616(m, xT+909152, Ir, bPa, Ir, bPb, bPc, bPd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Is
	if Is == Ir {
		goto bp
	}
	bPe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Is)
	a = m.M
	bPf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(bPf)+76)) = d2
	xU = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < xU {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = xU + 1
	if xU == 1073741823 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = xU
	if xU != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
d9:
	bPg = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	bPh = m.G16
	bPi = m.G1
	aGH = *(*int32)(unsafe.Add(a, uint32(bPi)+uint32(_consts[198])))
	aGI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bPg != bPh {
		goto Fb
	}
	bPj = m.Env.PyDict_SetItem(m, aQ, aGH, aGI)
	a = m.M
	aGJ = bPj
Fc:
	if 0 <= aGJ {
		goto Fd
	}
	li = 0
	c = aQ
	d = b
	e = li
	f = li
	g = 3016
	h = li
	i = li
	j = li
	k = li
	l = li
	goto a
Fb:
	bPk = m.Env.PyObject_SetItem(m, aQ, aGH, aGI)
	a = m.M
	aGJ = bPk
	goto Fc
Fd:
	It = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aGK = *(*int32)(unsafe.Add(a, uint32(It)))
	if 1073741823 < aGK {
		goto r6
	}
	aGL = aGK + -1
	*(*int32)(unsafe.Add(a, uint32(It))) = aGL
	if aGL != 0 {
		goto r6
	}
	m.Env.X_Py_Dealloc(m, It)
	a = m.M
r6:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aGM = m.G1
	bPl = *(*int32)(unsafe.Add(a, uint32(aGM)+uint32(_consts[27])))
	bPm = *(*int32)(unsafe.Add(a, uint32(aGM)+uint32(_consts[4])))
	bPn = m.G8
	Iu = Fn9617(m, bPn, bPl, bPm, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Iu
	if Iu == 0 {
		lj = 0
		c = aQ
		d = b
		e = lj
		f = lj
		g = 2942
		h = lj
		i = lj
		j = lj
		k = lj
		l = lj
		goto a
	}
	bPo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Iu)
	a = m.M
	xV = 2941
	bPp = m.G1
	bPq = *(*int32)(unsafe.Add(a, uint32(bPp)+uint32(_consts[17])))
	is = Fn9611(m, bPq)
	a = m.M
	if is == 0 {
		aMZ = aQ
		aM0 = xV
		goto g8
	}
	bPr = m.G1
	aGN = *(*int32)(unsafe.Add(a, uint32(bPr)+uint32(_consts[101])))
	bPs = *(*int32)(unsafe.Add(a, uint32(is)+4))
	aGO = *(*int32)(unsafe.Add(a, uint32(bPs)+72))
	if aGO == 0 {
		goto Fe
	}
	bPt = m.T0[aGO].(func(*base.Module, int32, int32) int32)(m, is, aGN)
	a = m.M
	lk = bPt
Ff:
	if lk != 0 {
		goto Fg
	}
	Jp = aQ
	Jq = is
	Jr = 0
	Js = xV
	goto cG
Fe:
	bPu = m.Env.PyObject_GetAttr(m, is, aGN)
	a = m.M
	lk = bPu
	goto Ff
Fg:
	aGP = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < aGP {
		goto r7
	}
	aGQ = aGP + -1
	*(*int32)(unsafe.Add(a, uint32(is))) = aGQ
	if aGQ != 0 {
		goto r7
	}
	m.Env.X_Py_Dealloc(m, is)
	a = m.M
r7:
	aGR = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aGR
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aGR
	Iv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Iv
	bPv = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(bPv)+uint32(_consts[600])))
	if ll == 0 {
		it = aQ
		iu = Iv
		iv = lk
		iw = xV
		goto Q
	}
	aGS = *(*int32)(unsafe.Add(a, uint32(ll)))
	if 1073741823 < aGS {
		goto Fh
	}
	*(*int32)(unsafe.Add(a, uint32(ll))) = aGS + 1
Fh:
	xW = m.Env.PyObject_Vectorcall(m, lk, b+68, int32(-2147483648), ll)
	a = m.M
	aGT = *(*int32)(unsafe.Add(a, uint32(ll)))
	if 1073741823 < aGT {
		goto r8
	}
	aGU = aGT + -1
	*(*int32)(unsafe.Add(a, uint32(ll))) = aGU
	if aGU != 0 {
		goto r8
	}
	m.Env.X_Py_Dealloc(m, ll)
	a = m.M
r8:
	aGV = *(*int32)(unsafe.Add(a, uint32(lk)))
	if 1073741823 < aGV {
		goto r9
	}
	aGW = aGV + -1
	*(*int32)(unsafe.Add(a, uint32(lk))) = aGW
	if aGW != 0 {
		goto r9
	}
	m.Env.X_Py_Dealloc(m, lk)
	a = m.M
r9:
	if xW != 0 {
		goto uA
	}
	it = aQ
	iu = Iv
	iv = 0
	iw = xV
	goto Q
ha:
	Bo = 0
	bz = aMX
	bA = Bo
	bB = Bo
	bC = aMY
	bD = Bo
	bE = Bo
	goto m
uB:
	aG2 = *(*int32)(unsafe.Add(a, uint32(q6)))
	if 1073741823 < aG2 {
		goto sa
	}
	aG3 = aG2 + -1
	*(*int32)(unsafe.Add(a, uint32(q6))) = aG3
	if aG3 != 0 {
		goto sa
	}
	m.Env.X_Py_Dealloc(m, q6)
	a = m.M
sa:
	Iw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aG4 = *(*int32)(unsafe.Add(a, uint32(Iw)))
	if 1073741823 < aG4 {
		goto sb
	}
	aG5 = aG4 + -1
	*(*int32)(unsafe.Add(a, uint32(Iw))) = aG5
	if aG5 != 0 {
		goto sb
	}
	m.Env.X_Py_Dealloc(m, Iw)
	a = m.M
sb:
	aG6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG6
	aG7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < aG7 {
		goto sc
	}
	aG8 = aG7 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aG8
	if aG8 != 0 {
		goto sc
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
sc:
	Ba = m.G1
	bPA = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[4])))
	aG9 = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[601])))
	bPB = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[91])))
	bPC = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[602])))
	ae = Fn9615(m, 0, bPA, aG9, aG9, bPB, bPC)
	a = m.M
	if ae == 0 {
		cp = o
		cq = 3024
		cr = aG6
		goto t
	}
	Ix = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ix
	if Ix == 0 {
		lm = 0
		c = ae
		d = b
		e = lm
		f = lm
		g = 3024
		h = lm
		i = lm
		j = lm
		k = lm
		l = lm
		goto a
	}
	aHa = m.G1
	bPD = *(*int32)(unsafe.Add(a, uint32(aHa)+uint32(_consts[603])))
	bPE = *(*int32)(unsafe.Add(a, uint32(aHa)+uint32(_consts[604])))
	bPF = m.Env.PyDict_SetItem(m, Ix, bPD, bPE)
	a = m.M
	if bPF < 0 {
		goto av
	}
	aHb = m.G1
	bPG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bPH = *(*int32)(unsafe.Add(a, uint32(aHb)+uint32(_consts[605])))
	bPI = *(*int32)(unsafe.Add(a, uint32(aHb)+uint32(_consts[606])))
	bPJ = m.Env.PyDict_SetItem(m, bPG, bPH, bPI)
	a = m.M
	if bPJ < 0 {
		goto av
	}
	aHc = m.G1
	bPK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bPL = *(*int32)(unsafe.Add(a, uint32(aHc)+uint32(_consts[607])))
	bPM = *(*int32)(unsafe.Add(a, uint32(aHc)+uint32(_consts[606])))
	bPN = m.Env.PyDict_SetItem(m, bPK, bPL, bPM)
	a = m.M
	if bPN < 0 {
		goto av
	}
	aHd = m.G1
	bPO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bPP = *(*int32)(unsafe.Add(a, uint32(aHd)+uint32(_consts[608])))
	bPQ = *(*int32)(unsafe.Add(a, uint32(aHd)+uint32(_consts[609])))
	bPR = m.Env.PyDict_SetItem(m, bPO, bPP, bPQ)
	a = m.M
	if bPR < 0 {
		goto av
	}
	bPS = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bPT = m.G16
	bPU = m.G1
	aHe = *(*int32)(unsafe.Add(a, uint32(bPU)+uint32(_consts[95])))
	aHf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bPS != bPT {
		goto Fi
	}
	bPV = m.Env.PyDict_SetItem(m, ae, aHe, aHf)
	a = m.M
	aHg = bPV
Fj:
	if aHg < 0 {
		goto av
	}
	Iy = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aHh = *(*int32)(unsafe.Add(a, uint32(Iy)))
	if 1073741823 < aHh {
		goto sd
	}
	aHi = aHh + -1
	*(*int32)(unsafe.Add(a, uint32(Iy))) = aHi
	if aHi != 0 {
		goto sd
	}
	m.Env.X_Py_Dealloc(m, Iy)
	a = m.M
sd:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	bPX = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bPY = m.G16
	bPZ = m.G1
	aHj = *(*int32)(unsafe.Add(a, uint32(bPZ)+uint32(_consts[605])))
	if bPX != bPY {
		goto Fk
	}
	bP0 = m.G5
	bP1 = m.Env.PyDict_SetItem(m, ae, aHj, bP0)
	a = m.M
	aHk = bP1
Fl:
	if 0 <= aHk {
		goto Fm
	}
	ln = 0
	c = ae
	d = b
	e = ln
	f = ln
	g = 3099
	h = ln
	i = ln
	j = ln
	k = ln
	l = ln
	goto a
se:
	Bn = 0
	c = ae
	d = b
	e = aMU
	f = aMV
	g = 3024
	h = aMW
	i = Bn
	j = Bn
	k = Bn
	l = Bn
	goto a
av:
	Jo = 0
	aMU = Jo
	aMV = Jo
	aMW = Jo
	goto se
Fi:
	bPW = m.Env.PyObject_SetItem(m, ae, aHe, aHf)
	a = m.M
	aHg = bPW
	goto Fj
Fk:
	bP2 = m.G5
	bP3 = m.Env.PyObject_SetItem(m, ae, aHj, bP2)
	a = m.M
	aHk = bP3
	goto Fl
Fm:
	bP4 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bP5 = m.G16
	bP6 = m.G1
	aHl = *(*int32)(unsafe.Add(a, uint32(bP6)+uint32(_consts[607])))
	if bP4 != bP5 {
		goto Fn
	}
	bP7 = m.G5
	bP8 = m.Env.PyDict_SetItem(m, ae, aHl, bP7)
	a = m.M
	aHm = bP8
Fo:
	if 0 <= aHm {
		goto Fp
	}
	lo = 0
	c = ae
	d = b
	e = lo
	f = lo
	g = 3103
	h = lo
	i = lo
	j = lo
	k = lo
	l = lo
	goto a
Fn:
	bP9 = m.G5
	bQa = m.Env.PyObject_SetItem(m, ae, aHl, bP9)
	a = m.M
	aHm = bQa
	goto Fo
Fp:
	bQb = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bQc = m.G16
	bQd = m.G1
	aHn = *(*int32)(unsafe.Add(a, uint32(bQd)+uint32(_consts[608])))
	if bQb != bQc {
		goto Fq
	}
	bQe = m.G5
	bQf = m.Env.PyDict_SetItem(m, ae, aHn, bQe)
	a = m.M
	aHo = bQf
Fr:
	if 0 <= aHo {
		goto Fs
	}
	lp = 0
	c = ae
	d = b
	e = lp
	f = lp
	g = 3105
	h = lp
	i = lp
	j = lp
	k = lp
	l = lp
	goto a
Fq:
	bQg = m.G5
	bQh = m.Env.PyObject_SetItem(m, ae, aHn, bQg)
	a = m.M
	aHo = bQh
	goto Fr
Fs:
	Iz = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Iz
	if Iz == 0 {
		goto aw
	}
	aHp = m.G1
	bQi = *(*int32)(unsafe.Add(a, uint32(aHp)+uint32(_consts[597])))
	bQj = *(*int32)(unsafe.Add(a, uint32(aHp)+uint32(_consts[205])))
	bQk = m.Env.PyDict_SetItem(m, Iz, bQi, bQj)
	a = m.M
	if bQk < 0 {
		goto aw
	}
	aHq = m.G1
	bQl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bQm = *(*int32)(unsafe.Add(a, uint32(aHq)+uint32(_consts[194])))
	bQn = *(*int32)(unsafe.Add(a, uint32(aHq)+uint32(_consts[74])))
	bQo = m.Env.PyDict_SetItem(m, bQl, bQm, bQn)
	a = m.M
	if bQo < 0 {
		goto aw
	}
	aHr = m.G1
	bQp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bQq = *(*int32)(unsafe.Add(a, uint32(aHr)+uint32(_consts[96])))
	bQr = *(*int32)(unsafe.Add(a, uint32(aHr)+uint32(_consts[55])))
	bQs = m.Env.PyDict_SetItem(m, bQp, bQq, bQr)
	a = m.M
	if bQs < 0 {
		goto aw
	}
	xX = m.G1
	IA = 0
	bQt = *(*int32)(unsafe.Add(a, uint32(xX)+uint32(_consts[610])))
	bQu = *(*int32)(unsafe.Add(a, uint32(xX)+uint32(_consts[91])))
	bQv = *(*int32)(unsafe.Add(a, uint32(xX)+uint32(_consts[1])))
	bQw = *(*int32)(unsafe.Add(a, uint32(xX)+uint32(_consts[611])))
	fV = Fn9616(m, xX+909168, IA, bQt, IA, bQu, bQv, bQw)
	a = m.M
	if fV == IA {
		goto aw
	}
	bQx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fV)
	a = m.M
	IB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(fV)+76)) = IB
	aHs = *(*int32)(unsafe.Add(a, uint32(IB)))
	if 1073741823 < aHs {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(IB))) = aHs + 1
	IC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aHt = *(*int32)(unsafe.Add(a, uint32(IC)))
	if 1073741823 < aHt {
		goto ea
	}
	aHu = aHt + -1
	*(*int32)(unsafe.Add(a, uint32(IC))) = aHu
	if aHu != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, IC)
	a = m.M
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	bQy = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bQz = m.G16
	bQA = m.G1
	aHv = *(*int32)(unsafe.Add(a, uint32(bQA)+uint32(_consts[198])))
	if bQy != bQz {
		goto Ft
	}
	bQB = m.Env.PyDict_SetItem(m, ae, aHv, fV)
	a = m.M
	aHw = bQB
Fu:
	if 0 <= aHw {
		goto Fv
	}
	aHx = 0
	aMR = aHx
	aMS = aHx
	aMT = fV
Fw:
	Bm = 0
	c = ae
	d = b
	e = aMR
	f = aMS
	g = 3108
	h = aMT
	i = Bm
	j = Bm
	k = Bm
	l = Bm
	goto a
aw:
	Jn = 0
	aMR = Jn
	aMS = Jn
	aMT = Jn
	goto Fw
Ft:
	bQC = m.Env.PyObject_SetItem(m, ae, aHv, fV)
	a = m.M
	aHw = bQC
	goto Fu
Fv:
	aHy = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < aHy {
		goto sf
	}
	aHz = aHy + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = aHz
	if aHz != 0 {
		goto sf
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
sf:
	cS = m.Env.PyDict_New(m)
	a = m.M
	if cS == 0 {
		lq = 0
		c = ae
		d = b
		e = lq
		f = lq
		g = 3117
		h = lq
		i = lq
		j = lq
		k = lq
		l = lq
		goto a
	}
	aHA = m.G1
	bQD = *(*int32)(unsafe.Add(a, uint32(aHA)+uint32(_consts[612])))
	bQE = *(*int32)(unsafe.Add(a, uint32(aHA)+uint32(_consts[195])))
	bQF = m.Env.PyDict_SetItem(m, cS, bQD, bQE)
	a = m.M
	if bQF < 0 {
		goto ax
	}
	aHB = m.G1
	bQG = *(*int32)(unsafe.Add(a, uint32(aHB)+uint32(_consts[194])))
	bQH = *(*int32)(unsafe.Add(a, uint32(aHB)+uint32(_consts[613])))
	bQI = m.Env.PyDict_SetItem(m, cS, bQG, bQH)
	a = m.M
	if bQI < 0 {
		goto ax
	}
	aHC = m.G1
	bQJ = *(*int32)(unsafe.Add(a, uint32(aHC)+uint32(_consts[614])))
	bQK = *(*int32)(unsafe.Add(a, uint32(aHC)+uint32(_consts[615])))
	bQL = m.Env.PyDict_SetItem(m, cS, bQJ, bQK)
	a = m.M
	if bQL < 0 {
		goto ax
	}
	aHD = m.G1
	bQM = *(*int32)(unsafe.Add(a, uint32(aHD)+uint32(_consts[96])))
	bQN = *(*int32)(unsafe.Add(a, uint32(aHD)+uint32(_consts[616])))
	bQO = m.Env.PyDict_SetItem(m, cS, bQM, bQN)
	a = m.M
	if bQO < 0 {
		goto ax
	}
	xY = m.G1
	ID = 0
	bQP = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[617])))
	bQQ = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[91])))
	bQR = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[1])))
	bQS = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[618])))
	IE = Fn9616(m, xY+909184, ID, bQP, ID, bQQ, bQR, bQS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = IE
	if IE == ID {
		goto ax
	}
	bQT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, IE)
	a = m.M
	bQU = m.G1
	aHE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	IF = *(*int32)(unsafe.Add(a, uint32(bQU)+uint32(_consts[619])))
	*(*int32)(unsafe.Add(a, uint32(aHE)+64)) = IF
	aHF = *(*int32)(unsafe.Add(a, uint32(IF)))
	if 1073741823 < aHF {
		aHG = aHE
		goto Fx
	}
	*(*int32)(unsafe.Add(a, uint32(IF))) = aHF + 1
	bQV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aHG = bQV
Fx:
	*(*int32)(unsafe.Add(a, uint32(aHG)+76)) = cS
	xZ = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < xZ {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = xZ + 1
	if xZ == 1073741823 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = xZ
	if xZ != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
eb:
	bQW = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bQX = m.G16
	bQY = m.G1
	aHH = *(*int32)(unsafe.Add(a, uint32(bQY)+uint32(_consts[620])))
	aHI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bQW != bQX {
		goto Fy
	}
	bQZ = m.Env.PyDict_SetItem(m, ae, aHH, aHI)
	a = m.M
	aHJ = bQZ
Fz:
	if 0 <= aHJ {
		goto FA
	}
	lr = 0
	c = ae
	d = b
	e = lr
	f = lr
	g = 3117
	h = lr
	i = lr
	j = lr
	k = lr
	l = lr
	goto a
ax:
	rR = 0
	c = ae
	d = b
	e = rR
	f = rR
	g = 3117
	h = cS
	i = rR
	j = rR
	k = rR
	l = rR
	goto a
Fy:
	bQ0 = m.Env.PyObject_SetItem(m, ae, aHH, aHI)
	a = m.M
	aHJ = bQ0
	goto Fz
FA:
	IG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aHK = *(*int32)(unsafe.Add(a, uint32(IG)))
	if 1073741823 < aHK {
		goto sg
	}
	aHL = aHK + -1
	*(*int32)(unsafe.Add(a, uint32(IG))) = aHL
	if aHL != 0 {
		goto sg
	}
	m.Env.X_Py_Dealloc(m, IG)
	a = m.M
sg:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aHM = m.G1
	bQ1 = *(*int32)(unsafe.Add(a, uint32(aHM)+uint32(_consts[601])))
	bQ2 = *(*int32)(unsafe.Add(a, uint32(aHM)+uint32(_consts[4])))
	bQ3 = m.G8
	IH = Fn9617(m, bQ3, bQ1, bQ2, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = IH
	if IH == 0 {
		ls = 0
		c = ae
		d = b
		e = ls
		f = ls
		g = 3024
		h = ls
		i = ls
		j = ls
		k = ls
		l = ls
		goto a
	}
	bQ4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, IH)
	a = m.M
	x0 = 3023
	bQ5 = m.G1
	bQ6 = *(*int32)(unsafe.Add(a, uint32(bQ5)+uint32(_consts[17])))
	ix = Fn9611(m, bQ6)
	a = m.M
	if ix == 0 {
		aMZ = ae
		aM0 = x0
		goto g8
	}
	bQ7 = m.G1
	aHN = *(*int32)(unsafe.Add(a, uint32(bQ7)+uint32(_consts[101])))
	bQ8 = *(*int32)(unsafe.Add(a, uint32(ix)+4))
	aHO = *(*int32)(unsafe.Add(a, uint32(bQ8)+72))
	if aHO == 0 {
		goto FB
	}
	bQ9 = m.T0[aHO].(func(*base.Module, int32, int32) int32)(m, ix, aHN)
	a = m.M
	lt = bQ9
FC:
	if lt != 0 {
		goto FD
	}
	Jp = ae
	Jq = ix
	Jr = 0
	Js = x0
	goto cG
FB:
	bRa = m.Env.PyObject_GetAttr(m, ix, aHN)
	a = m.M
	lt = bRa
	goto FC
FD:
	aHP = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < aHP {
		goto sh
	}
	aHQ = aHP + -1
	*(*int32)(unsafe.Add(a, uint32(ix))) = aHQ
	if aHQ != 0 {
		goto sh
	}
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
sh:
	aHR = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aHR
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aHR
	II = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = II
	bRb = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(bRb)+uint32(_consts[600])))
	if lu == 0 {
		Kx = ae
		Ky = 0
		Kz = II
		KA = x0
		KB = lt
		goto ch
	}
	aHS = *(*int32)(unsafe.Add(a, uint32(lu)))
	if 1073741823 < aHS {
		goto FE
	}
	*(*int32)(unsafe.Add(a, uint32(lu))) = aHS + 1
FE:
	x1 = m.Env.PyObject_Vectorcall(m, lt, b+68, int32(-2147483648), lu)
	a = m.M
	aHT = *(*int32)(unsafe.Add(a, uint32(lu)))
	if 1073741823 < aHT {
		goto si
	}
	aHU = aHT + -1
	*(*int32)(unsafe.Add(a, uint32(lu))) = aHU
	if aHU != 0 {
		goto si
	}
	m.Env.X_Py_Dealloc(m, lu)
	a = m.M
si:
	aHV = *(*int32)(unsafe.Add(a, uint32(lt)))
	if 1073741823 < aHV {
		goto sj
	}
	aHW = aHV + -1
	*(*int32)(unsafe.Add(a, uint32(lt))) = aHW
	if aHW != 0 {
		goto sj
	}
	m.Env.X_Py_Dealloc(m, lt)
	a = m.M
sj:
	if x1 == 0 {
		aHX = 0
		Kx = ae
		Ky = aHX
		Kz = II
		KA = x0
		KB = aHX
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bRc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bRc
	q7 = Fn9612(m, x1, b+68, -2147483647)
	a = m.M
	aHY = *(*int32)(unsafe.Add(a, uint32(x1)))
	if 1073741823 < aHY {
		goto sk
	}
	aHZ = aHY + -1
	*(*int32)(unsafe.Add(a, uint32(x1))) = aHZ
	if aHZ != 0 {
		goto sk
	}
	m.Env.X_Py_Dealloc(m, x1)
	a = m.M
sk:
	if q7 == 0 {
		aMX = ae
		aMY = x0
		goto ha
	}
	aH0 = m.G1
	bRd = *(*int32)(unsafe.Add(a, uint32(aH0)+uint32(_consts[1])))
	bRe = *(*int32)(unsafe.Add(a, uint32(aH0)+uint32(_consts[601])))
	bRf = m.Env.PyDict_SetItem(m, bRd, bRe, q7)
	a = m.M
	if !(0 <= bRf) {
		aH1 = 0
		aMU = aH1
		aMV = aH1
		aMW = q7
		goto se
	}
	aH2 = *(*int32)(unsafe.Add(a, uint32(q7)))
	if 1073741823 < aH2 {
		goto sl
	}
	aH3 = aH2 + -1
	*(*int32)(unsafe.Add(a, uint32(q7))) = aH3
	if aH3 != 0 {
		goto sl
	}
	m.Env.X_Py_Dealloc(m, q7)
	a = m.M
sl:
	IJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aH4 = *(*int32)(unsafe.Add(a, uint32(IJ)))
	if 1073741823 < aH4 {
		goto sm
	}
	aH5 = aH4 + -1
	*(*int32)(unsafe.Add(a, uint32(IJ))) = aH5
	if aH5 != 0 {
		goto sm
	}
	m.Env.X_Py_Dealloc(m, IJ)
	a = m.M
sm:
	aH6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aH6
	aH7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aH7 {
		goto sn
	}
	aH8 = aH7 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = aH8
	if aH8 != 0 {
		goto sn
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
sn:
	cb = m.Env.PySet_New(m, int32(0))
	a = m.M
	if cb == 0 {
		a5 = o
		a6 = 3209
		a7 = aH6
		goto j
	}
	bRg = m.G26
	bRh = m.Env.PySet_Add(m, cb, bRg)
	a = m.M
	if bRh < 0 {
		goto ay
	}
	bRi = m.G10
	bRj = m.Env.PySet_Add(m, cb, bRi)
	a = m.M
	if bRj < 0 {
		goto ay
	}
	bRk = m.G27
	bRl = m.Env.PySet_Add(m, cb, bRk)
	a = m.M
	if bRl < 0 {
		goto ay
	}
	bRm = m.G47
	bRn = m.Env.PySet_Add(m, cb, bRm)
	a = m.M
	if bRn < 0 {
		goto ay
	}
	bRo = m.G14
	bRp = m.Env.PySet_Add(m, cb, bRo)
	a = m.M
	if bRp < 0 {
		goto ay
	}
	bRq = m.G16
	bRr = m.Env.PySet_Add(m, cb, bRq)
	a = m.M
	if bRr < 0 {
		goto ec
	}
	bRs = m.G5
	bRt = *(*int32)(unsafe.Add(a, uint32(bRs)+4))
	bRu = m.Env.PySet_Add(m, cb, bRt)
	a = m.M
	if bRu < 0 {
		goto ec
	}
	aH9 = m.G1
	bRv = *(*int32)(unsafe.Add(a, uint32(aH9)+uint32(_consts[1])))
	bRw = *(*int32)(unsafe.Add(a, uint32(aH9)+uint32(_consts[621])))
	bRx = m.Env.PyDict_SetItem(m, bRv, bRw, cb)
	a = m.M
	if bRx < 0 {
		goto ec
	}
	aIa = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < aIa {
		goto so
	}
	aIb = aIa + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = aIb
	if aIb != 0 {
		goto so
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
so:
	fW = m.Env.PyDict_New(m)
	a = m.M
	if fW != 0 {
		goto FF
	}
	a5 = o
	a6 = 3212
	a7 = 0
	goto j
ay:
	lQ = 0
	c = cb
	d = b
	e = lQ
	f = lQ
	g = 3209
	h = lQ
	i = lQ
	j = lQ
	k = lQ
	l = lQ
	goto a
ec:
	lP = 0
	c = cb
	d = b
	e = lP
	f = lP
	g = 3209
	h = lP
	i = lP
	j = lP
	k = lP
	l = lP
	goto a
FF:
	aIc = m.G1
	bRy = *(*int32)(unsafe.Add(a, uint32(aIc)+uint32(_consts[622])))
	bRz = *(*int32)(unsafe.Add(a, uint32(aIc)+uint32(_consts[205])))
	bRA = m.Env.PyDict_SetItem(m, fW, bRy, bRz)
	a = m.M
	if bRA < 0 {
		goto ed
	}
	aId = m.G1
	bRB = *(*int32)(unsafe.Add(a, uint32(aId)+uint32(_consts[96])))
	bRC = *(*int32)(unsafe.Add(a, uint32(aId)+uint32(_consts[123])))
	bRD = m.Env.PyDict_SetItem(m, fW, bRB, bRC)
	a = m.M
	if bRD < 0 {
		goto ed
	}
	x2 = m.G1
	IK = 0
	bRE = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[623])))
	bRF = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[91])))
	bRG = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[1])))
	bRH = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[624])))
	IL = Fn9616(m, x2+909200, IK, bRE, IK, bRF, bRG, bRH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = IL
	if IL == IK {
		goto ed
	}
	bRI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, IL)
	a = m.M
	bRJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(bRJ)+76)) = fW
	x3 = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < x3 {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(fW))) = x3 + 1
	if x3 == 1073741823 {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(fW))) = x3
	if x3 != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
ee:
	aIe = 0
	aIf = m.G1
	bRK = *(*int32)(unsafe.Add(a, uint32(aIf)+uint32(_consts[1])))
	bRL = *(*int32)(unsafe.Add(a, uint32(aIf)+uint32(_consts[623])))
	bRM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bRN = m.Env.PyDict_SetItem(m, bRK, bRL, bRM)
	a = m.M
	if aIe <= bRN {
		goto FG
	}
	a5 = o
	a6 = 3212
	a7 = aIe
	goto j
ed:
	lO = 0
	c = fW
	d = b
	e = lO
	f = lO
	g = 3212
	h = lO
	i = lO
	j = lO
	k = lO
	l = lO
	goto a
FG:
	IM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aIg = *(*int32)(unsafe.Add(a, uint32(IM)))
	if 1073741823 < aIg {
		goto sp
	}
	aIh = aIg + -1
	*(*int32)(unsafe.Add(a, uint32(IM))) = aIh
	if aIh != 0 {
		goto sp
	}
	m.Env.X_Py_Dealloc(m, IM)
	a = m.M
sp:
	q8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q8
	IN = m.G1
	bRO = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[4])))
	aIi = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[625])))
	bRP = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[91])))
	aIj = Fn9615(m, q8, bRO, aIi, aIi, bRP, q8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aIj
	aIk = 3233
	if aIj == q8 {
		aMO = aIk
		aMP = q8
		goto sq
	}
	d3 = m.Env.PyDict_New(m)
	a = m.M
	if d3 != 0 {
		goto FH
	}
	a5 = o
	a6 = 3234
	a7 = q8
	goto j
sq:
	aMQ = 0
	y6 = aMQ
	y7 = o
	y8 = aMQ
	y9 = aMO
	za = aMP
	goto ae
FH:
	aIl = m.G1
	bRQ = *(*int32)(unsafe.Add(a, uint32(aIl)+uint32(_consts[597])))
	bRR = *(*int32)(unsafe.Add(a, uint32(aIl)+uint32(_consts[205])))
	bRS = m.Env.PyDict_SetItem(m, d3, bRQ, bRR)
	a = m.M
	if bRS < 0 {
		goto bs
	}
	aIm = m.G1
	bRT = *(*int32)(unsafe.Add(a, uint32(aIm)+uint32(_consts[194])))
	bRU = *(*int32)(unsafe.Add(a, uint32(aIm)+uint32(_consts[74])))
	bRV = m.Env.PyDict_SetItem(m, d3, bRT, bRU)
	a = m.M
	if bRV < 0 {
		goto bs
	}
	aIn = m.G1
	bRW = *(*int32)(unsafe.Add(a, uint32(aIn)+uint32(_consts[96])))
	bRX = *(*int32)(unsafe.Add(a, uint32(aIn)+uint32(_consts[55])))
	bRY = m.Env.PyDict_SetItem(m, d3, bRW, bRX)
	a = m.M
	if bRY < 0 {
		goto bs
	}
	x4 = m.G1
	bRZ = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[626])))
	aIo = 0
	bR0 = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[91])))
	bR1 = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[1])))
	bR2 = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[627])))
	iy = Fn9616(m, x4+909216, 2, bRZ, aIo, bR0, bR1, bR2)
	a = m.M
	if iy == aIo {
		goto bs
	}
	bR3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iy)+76)) = d3
	x5 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < x5 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = x5 + 1
	if x5 == 1073741823 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = x5
	if x5 != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
ef:
	lv = Fn9619(m, iy)
	a = m.M
	if lv != 0 {
		goto FI
	}
	q9 = 0
	p = q9
	n = b
	w = o
	q = q9
	x = 3234
	r = q9
	s = q9
	t = q9
	u = q9
	v = iy
	goto b
bs:
	lN = 0
	c = d3
	d = b
	e = lN
	f = lN
	g = 3234
	h = lN
	i = lN
	j = lN
	k = lN
	l = lN
	goto a
FI:
	aIp = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < aIp {
		goto sr
	}
	aIq = aIp + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = aIq
	if aIq != 0 {
		goto sr
	}
	m.Env.X_Py_Dealloc(m, iy)
	a = m.M
sr:
	IO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bR4 = *(*int32)(unsafe.Add(a, uint32(IO)+4))
	bR5 = m.G16
	bR6 = m.G1
	aIr = *(*int32)(unsafe.Add(a, uint32(bR6)+uint32(_consts[198])))
	if bR4 != bR5 {
		goto FJ
	}
	bR7 = m.Env.PyDict_SetItem(m, IO, aIr, lv)
	a = m.M
	aIs = bR7
FK:
	if 0 <= aIs {
		goto FL
	}
	lw = 0
	c = lv
	d = b
	e = lw
	f = lw
	g = 3234
	h = lw
	i = lw
	j = lw
	k = lw
	l = lw
	goto a
FJ:
	bR8 = m.Env.PyObject_SetItem(m, IO, aIr, lv)
	a = m.M
	aIs = bR8
	goto FK
FL:
	aIt = *(*int32)(unsafe.Add(a, uint32(lv)))
	if 1073741823 < aIt {
		goto ss
	}
	aIu = aIt + -1
	*(*int32)(unsafe.Add(a, uint32(lv))) = aIu
	if aIu != 0 {
		goto ss
	}
	m.Env.X_Py_Dealloc(m, lv)
	a = m.M
ss:
	aIv = m.G1
	bR9 = *(*int32)(unsafe.Add(a, uint32(aIv)+uint32(_consts[4])))
	bSa = *(*int32)(unsafe.Add(a, uint32(aIv)+uint32(_consts[625])))
	bSb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bSc = m.G8
	lx = Fn9617(m, bSc, bSa, bR9, bSb)
	a = m.M
	if lx == 0 {
		aMN = aIk
		goto st
	}
	bSd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lx)
	a = m.M
	aIw = m.G1
	bSe = *(*int32)(unsafe.Add(a, uint32(aIw)+uint32(_consts[1])))
	bSf = *(*int32)(unsafe.Add(a, uint32(aIw)+uint32(_consts[625])))
	bSg = m.Env.PyDict_SetItem(m, bSe, bSf, lx)
	a = m.M
	if 0 <= bSg {
		goto FM
	}
	ly = 0
	c = lx
	d = b
	e = ly
	f = ly
	g = 3233
	h = ly
	i = ly
	j = ly
	k = ly
	l = ly
	goto a
st:
	a5 = o
	a6 = aMN
	a7 = 0
	goto j
FM:
	aIx = *(*int32)(unsafe.Add(a, uint32(lx)))
	if 1073741823 < aIx {
		goto su
	}
	aIy = aIx + -1
	*(*int32)(unsafe.Add(a, uint32(lx))) = aIy
	if aIy != 0 {
		goto su
	}
	m.Env.X_Py_Dealloc(m, lx)
	a = m.M
su:
	IP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aIz = *(*int32)(unsafe.Add(a, uint32(IP)))
	if 1073741823 < aIz {
		goto sv
	}
	aIA = aIz + -1
	*(*int32)(unsafe.Add(a, uint32(IP))) = aIA
	if aIA != 0 {
		goto sv
	}
	m.Env.X_Py_Dealloc(m, IP)
	a = m.M
sv:
	aIB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aIB
	bSh = m.G1
	bSi = *(*int32)(unsafe.Add(a, uint32(bSh)+uint32(_consts[40])))
	iz = Fn9611(m, bSi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iz
	aIC = 3240
	if iz == aIB {
		aM = o
		aN = aIC
		goto g
	}
	bSj = m.G18
	if iz == bSj {
		goto sw
	}
	bSk = m.G17
	if iz == bSk {
		goto sw
	}
	bSl = m.G5
	if iz != bSl {
		goto FN
	}
sw:
	bSm = m.G18
	Bb = iz
	aIE = base.B2i32(iz != bSm)
FO:
	aIF = *(*int32)(unsafe.Add(a, uint32(Bb)))
	if 1073741823 < aIF {
		goto sx
	}
	aIG = aIF + -1
	*(*int32)(unsafe.Add(a, uint32(Bb))) = aIG
	if aIG != 0 {
		goto sx
	}
	m.Env.X_Py_Dealloc(m, Bb)
	a = m.M
sx:
	Bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Bc
	if aIE != 0 {
		goto FP
	}
	IQ = m.G1
	bSo = *(*int32)(unsafe.Add(a, uint32(IQ)+uint32(_consts[1])))
	bSp = *(*int32)(unsafe.Add(a, uint32(IQ)+uint32(_consts[628])))
	bSq = *(*int32)(unsafe.Add(a, uint32(IQ)+uint32(_consts[629])))
	bSr = m.Env.PyDict_SetItem(m, bSo, bSp, bSq)
	a = m.M
	if 0 <= bSr {
		goto sy
	}
	a5 = o
	a6 = 3242
	a7 = Bc
	goto j
FN:
	aID = m.Env.PyObject_IsTrue(m, iz)
	a = m.M
	if aID < 0 {
		aM = o
		aN = aIC
		goto g
	}
	bSn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Bb = bSn
	aIE = base.B2i32(aID == 0)
	goto FO
sz:
	yy = aMK
	yz = af
	yA = aML
	yB = ad
	yC = 0
	yD = aMM
	goto an
sA:
	aMK = aMI
	aML = aMJ
	aMM = 0
	goto sz
sB:
	Jm = 0
	aV = Jm
	aW = Jm
	aX = af
	aY = lz
	aZ = 3290
	a0 = ad
	a1 = fX
	a2 = Jm
	goto i
sC:
	aMH = 0
	D = aME
	E = aMH
	A = af
	F = rd
	G = aMH
	H = aMF
	I = ad
	J = aMG
	K = fY
	L = cT
	goto c
sD:
	aMD = 0
	aME = aMD
	aMF = 3291
	aMG = aMD
	goto sC
sE:
	lU = aMy
	lV = aMz
	lW = af
	lX = aMA
	lY = ad
	lZ = 0
	l1 = aMB
	l2 = aMC
	goto S
sF:
	aMx = 0
	yy = aMx
	yz = af
	yA = 3292
	yB = ad
	yC = iA
	yD = aMx
	goto an
sG:
	Jl = 0
	D = aMu
	E = Jl
	A = af
	F = iB
	G = Jl
	H = aMv
	I = ad
	J = Jl
	K = aMw
	L = rm
	goto c
eg:
	aMt = 0
	aMu = aMt
	aMv = 3293
	aMw = aMt
	goto sG
eh:
	aMK = 0
	aML = 3294
	aMM = fZ
	goto sz
sH:
	aV = aMp
	aW = aMq
	aX = af
	aY = 0
	aZ = aMr
	a0 = ad
	a1 = iC
	a2 = aMs
	goto i
sI:
	aV = aMm
	aW = 0
	aX = af
	aY = lA
	aZ = aMn
	a0 = ad
	a1 = iC
	a2 = aMo
	goto i
sJ:
	aMl = 0
	aMm = aMl
	aMn = 3295
	aMo = aMl
	goto sI
ei:
	Lc = 0
	Ld = af
	Le = 3296
	Lf = ad
	Lg = lB
	Lh = f0
	goto bX
sy:
	aKL = 0
	I5 = m.G1
	bTC = *(*int32)(unsafe.Add(a, uint32(I5)+uint32(_consts[4])))
	aKM = *(*int32)(unsafe.Add(a, uint32(I5)+uint32(_consts[630])))
	bTD = *(*int32)(unsafe.Add(a, uint32(I5)+uint32(_consts[91])))
	aKN = Fn9615(m, aKL, bTC, aKM, aKM, bTD, aKL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aKN
	if aKN != 0 {
		goto FQ
	}
	aE = 0
	aF = o
	aG = 3307
	goto f
FP:
	IR = 3287
	bSs = m.G1
	bSt = *(*int32)(unsafe.Add(a, uint32(bSs)+uint32(_consts[61])))
	ad = Fn9611(m, bSt)
	a = m.M
	if ad == 0 {
		aMO = IR
		aMP = Bc
		goto sq
	}
	bSu = m.G1
	bSv = *(*int32)(unsafe.Add(a, uint32(bSu)+uint32(_consts[41])))
	af = Fn9611(m, bSv)
	a = m.M
	if af == 0 {
		LP = o
		LQ = 3289
		LR = Bc
		LS = ad
		goto bM
	}
	bSw = m.G1
	bSx = *(*int32)(unsafe.Add(a, uint32(bSw)+uint32(_consts[41])))
	fX = Fn9611(m, bSx)
	a = m.M
	if fX == 0 {
		aMI = 0
		aMJ = 3290
		goto sA
	}
	bSy = m.G1
	bSz = *(*int32)(unsafe.Add(a, uint32(bSy)+uint32(_consts[628])))
	bSA = m.G14
	lz = Fn9618(m, bSA, bSz)
	a = m.M
	if lz == 0 {
		aIH = 0
		yy = aIH
		yz = af
		yA = 3290
		yB = ad
		yC = fX
		yD = aIH
		goto an
	}
	bSB = m.G1
	bSC = *(*int32)(unsafe.Add(a, uint32(bSB)+uint32(_consts[27])))
	x6 = Fn9611(m, bSC)
	a = m.M
	if x6 == 0 {
		goto sB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bSD = m.G1
	bSE = *(*int32)(unsafe.Add(a, uint32(bSD)+uint32(_consts[631])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bSE
	ra = Fn9612(m, x6, b+68, -2147483647)
	a = m.M
	aII = *(*int32)(unsafe.Add(a, uint32(x6)))
	if 1073741823 < aII {
		goto sK
	}
	aIJ = aII + -1
	*(*int32)(unsafe.Add(a, uint32(x6))) = aIJ
	if aIJ != 0 {
		goto sK
	}
	m.Env.X_Py_Dealloc(m, x6)
	a = m.M
sK:
	if ra == 0 {
		goto sB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ra
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lz
	rb = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if rb == 0 {
		Bd = 0
		D = Bd
		E = Bd
		A = af
		F = lz
		G = Bd
		H = 3290
		I = ad
		J = fX
		K = Bd
		L = ra
		goto c
	}
	aIK = *(*int32)(unsafe.Add(a, uint32(lz)))
	if 1073741823 < aIK {
		goto sL
	}
	aIL = aIK + -1
	*(*int32)(unsafe.Add(a, uint32(lz))) = aIL
	if aIL != 0 {
		goto sL
	}
	m.Env.X_Py_Dealloc(m, lz)
	a = m.M
sL:
	aIM = *(*int32)(unsafe.Add(a, uint32(ra)))
	if 1073741823 < aIM {
		goto sM
	}
	aIN = aIM + -1
	*(*int32)(unsafe.Add(a, uint32(ra))) = aIN
	if aIN != 0 {
		goto sM
	}
	m.Env.X_Py_Dealloc(m, ra)
	a = m.M
sM:
	cT = Fn9618(m, fX, rb)
	a = m.M
	if cT == 0 {
		IS = 0
		aV = IS
		aW = IS
		aX = af
		aY = IS
		aZ = 3290
		a0 = ad
		a1 = fX
		a2 = rb
		goto i
	}
	aIO = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < aIO {
		goto sN
	}
	aIP = aIO + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = aIP
	if aIP != 0 {
		goto sN
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
sN:
	aIQ = *(*int32)(unsafe.Add(a, uint32(rb)))
	if 1073741823 < aIQ {
		goto sO
	}
	aIR = aIQ + -1
	*(*int32)(unsafe.Add(a, uint32(rb))) = aIR
	if aIR != 0 {
		goto sO
	}
	m.Env.X_Py_Dealloc(m, rb)
	a = m.M
sO:
	bSF = m.G1
	bSG = *(*int32)(unsafe.Add(a, uint32(bSF)+uint32(_consts[41])))
	fY = Fn9611(m, bSG)
	a = m.M
	if fY == 0 {
		si = 0
		sj = af
		sk = 3291
		sl = ad
		sm = cT
		goto aa
	}
	bSH = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bSH
	bSI = m.G1
	bSJ = *(*int32)(unsafe.Add(a, uint32(bSI)+uint32(_consts[628])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bSJ
	rc = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if rc == 0 {
		Lc = 0
		Ld = af
		Le = 3291
		Lf = ad
		Lg = fY
		Lh = cT
		goto bX
	}
	bSK = m.G16
	rd = Fn9618(m, bSK, rc)
	a = m.M
	if rd == 0 {
		aIS = 0
		lU = aIS
		lV = aIS
		lW = af
		lX = 3291
		lY = ad
		lZ = rc
		l1 = fY
		l2 = cT
		goto S
	}
	aIT = *(*int32)(unsafe.Add(a, uint32(rc)))
	if 1073741823 < aIT {
		goto sP
	}
	aIU = aIT + -1
	*(*int32)(unsafe.Add(a, uint32(rc))) = aIU
	if aIU != 0 {
		goto sP
	}
	m.Env.X_Py_Dealloc(m, rc)
	a = m.M
sP:
	bSL = m.G1
	bSM = *(*int32)(unsafe.Add(a, uint32(bSL)+uint32(_consts[27])))
	re = Fn9611(m, bSM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = re
	if re == 0 {
		goto sD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bSN = m.G1
	bSO = *(*int32)(unsafe.Add(a, uint32(bSN)+uint32(_consts[632])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bSO
	rf = Fn9612(m, re, b+68, -2147483647)
	a = m.M
	aIV = *(*int32)(unsafe.Add(a, uint32(re)))
	if 1073741823 < aIV {
		goto sQ
	}
	aIW = aIV + -1
	*(*int32)(unsafe.Add(a, uint32(re))) = aIW
	if aIW != 0 {
		goto sQ
	}
	m.Env.X_Py_Dealloc(m, re)
	a = m.M
sQ:
	aIX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aIX
	if rf == aIX {
		goto sD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = rf
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = rd
	rg = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rg
	if rg == 0 {
		aME = 0
		aMF = 3291
		aMG = rf
		goto sC
	}
	aIY = *(*int32)(unsafe.Add(a, uint32(rd)))
	if 1073741823 < aIY {
		goto sR
	}
	aIZ = aIY + -1
	*(*int32)(unsafe.Add(a, uint32(rd))) = aIZ
	if aIZ != 0 {
		goto sR
	}
	m.Env.X_Py_Dealloc(m, rd)
	a = m.M
sR:
	aI0 = *(*int32)(unsafe.Add(a, uint32(rf)))
	if 1073741823 < aI0 {
		goto sS
	}
	aI1 = aI0 + -1
	*(*int32)(unsafe.Add(a, uint32(rf))) = aI1
	if aI1 != 0 {
		goto sS
	}
	m.Env.X_Py_Dealloc(m, rf)
	a = m.M
sS:
	rh = Fn9618(m, fY, rg)
	a = m.M
	if rh == 0 {
		aI2 = 0
		aMy = aI2
		aMz = aI2
		aMA = 3291
		aMB = fY
		aMC = cT
		goto sE
	}
	aI3 = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < aI3 {
		goto sT
	}
	aI4 = aI3 + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = aI4
	if aI4 != 0 {
		goto sT
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
sT:
	aI5 = *(*int32)(unsafe.Add(a, uint32(rg)))
	if 1073741823 < aI5 {
		goto sU
	}
	aI6 = aI5 + -1
	*(*int32)(unsafe.Add(a, uint32(rg))) = aI6
	if aI6 != 0 {
		goto sU
	}
	m.Env.X_Py_Dealloc(m, rg)
	a = m.M
sU:
	ri = Fn9625(m, cT, rh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ri
	if ri == 0 {
		IT = 0
		lU = IT
		lV = IT
		lW = af
		lX = 3291
		lY = ad
		lZ = rh
		l1 = IT
		l2 = cT
		goto S
	}
	aI7 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < aI7 {
		goto sV
	}
	aI8 = aI7 + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = aI8
	if aI8 != 0 {
		goto sV
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
sV:
	aI9 = *(*int32)(unsafe.Add(a, uint32(rh)))
	if 1073741823 < aI9 {
		goto sW
	}
	aJa = aI9 + -1
	*(*int32)(unsafe.Add(a, uint32(rh))) = aJa
	if aJa != 0 {
		goto sW
	}
	m.Env.X_Py_Dealloc(m, rh)
	a = m.M
sW:
	bSP = m.G1
	bSQ = *(*int32)(unsafe.Add(a, uint32(bSP)+uint32(_consts[41])))
	iA = Fn9611(m, bSQ)
	a = m.M
	if iA == 0 {
		aMI = 0
		aMJ = 3292
		goto sA
	}
	bSR = m.G1
	bSS = *(*int32)(unsafe.Add(a, uint32(bSR)+uint32(_consts[27])))
	x7 = Fn9611(m, bSS)
	a = m.M
	if x7 == 0 {
		goto sF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bST = m.G1
	bSU = *(*int32)(unsafe.Add(a, uint32(bST)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bSU
	rj = Fn9612(m, x7, b+68, -2147483647)
	a = m.M
	aJb = *(*int32)(unsafe.Add(a, uint32(x7)))
	if 1073741823 < aJb {
		goto sX
	}
	aJc = aJb + -1
	*(*int32)(unsafe.Add(a, uint32(x7))) = aJc
	if aJc != 0 {
		goto sX
	}
	m.Env.X_Py_Dealloc(m, x7)
	a = m.M
sX:
	if rj == 0 {
		goto sF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = rj
	bSV = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bSV
	rk = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if rk == 0 {
		x8 = 0
		D = x8
		E = x8
		A = af
		F = x8
		G = x8
		H = 3292
		I = ad
		J = iA
		K = x8
		L = rj
		goto c
	}
	aJd = *(*int32)(unsafe.Add(a, uint32(rj)))
	if 1073741823 < aJd {
		goto sY
	}
	aJe = aJd + -1
	*(*int32)(unsafe.Add(a, uint32(rj))) = aJe
	if aJe != 0 {
		goto sY
	}
	m.Env.X_Py_Dealloc(m, rj)
	a = m.M
sY:
	rl = Fn9618(m, iA, rk)
	a = m.M
	if rl == 0 {
		IU = 0
		aV = IU
		aW = IU
		aX = af
		aY = rk
		aZ = 3292
		a0 = ad
		a1 = iA
		a2 = IU
		goto i
	}
	aJf = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < aJf {
		goto sZ
	}
	aJg = aJf + -1
	*(*int32)(unsafe.Add(a, uint32(iA))) = aJg
	if aJg != 0 {
		goto sZ
	}
	m.Env.X_Py_Dealloc(m, iA)
	a = m.M
sZ:
	aJh = *(*int32)(unsafe.Add(a, uint32(rk)))
	if 1073741823 < aJh {
		goto s0
	}
	aJi = aJh + -1
	*(*int32)(unsafe.Add(a, uint32(rk))) = aJi
	if aJi != 0 {
		goto s0
	}
	m.Env.X_Py_Dealloc(m, rk)
	a = m.M
s0:
	iB = Fn9625(m, ri, rl)
	a = m.M
	if iB == 0 {
		IV = 0
		aMy = IV
		aMz = IV
		aMA = 3292
		aMB = IV
		aMC = rl
		goto sE
	}
	aJj = *(*int32)(unsafe.Add(a, uint32(ri)))
	if 1073741823 < aJj {
		goto s1
	}
	aJk = aJj + -1
	*(*int32)(unsafe.Add(a, uint32(ri))) = aJk
	if aJk != 0 {
		goto s1
	}
	m.Env.X_Py_Dealloc(m, ri)
	a = m.M
s1:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aJl = *(*int32)(unsafe.Add(a, uint32(rl)))
	if 1073741823 < aJl {
		goto s2
	}
	aJm = aJl + -1
	*(*int32)(unsafe.Add(a, uint32(rl))) = aJm
	if aJm != 0 {
		goto s2
	}
	m.Env.X_Py_Dealloc(m, rl)
	a = m.M
s2:
	bSW = m.G1
	bSX = *(*int32)(unsafe.Add(a, uint32(bSW)+uint32(_consts[41])))
	rm = Fn9611(m, bSX)
	a = m.M
	if rm == 0 {
		Be = 0
		aV = Be
		aW = Be
		aX = af
		aY = iB
		aZ = 3293
		a0 = ad
		a1 = Be
		a2 = Be
		goto i
	}
	bSY = m.G1
	bSZ = *(*int32)(unsafe.Add(a, uint32(bSY)+uint32(_consts[27])))
	x9 = Fn9611(m, bSZ)
	a = m.M
	if x9 == 0 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bS0 = m.G1
	bS1 = *(*int32)(unsafe.Add(a, uint32(bS0)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bS1
	rn = Fn9612(m, x9, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rn
	aJn = *(*int32)(unsafe.Add(a, uint32(x9)))
	if 1073741823 < aJn {
		goto s3
	}
	aJo = aJn + -1
	*(*int32)(unsafe.Add(a, uint32(x9))) = aJo
	if aJo != 0 {
		goto s3
	}
	m.Env.X_Py_Dealloc(m, x9)
	a = m.M
s3:
	if rn == 0 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = rn
	bS2 = m.G47
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bS2
	ro = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if ro == 0 {
		goto eg
	}
	aJp = *(*int32)(unsafe.Add(a, uint32(rn)))
	if 1073741823 < aJp {
		goto s4
	}
	aJq = aJp + -1
	*(*int32)(unsafe.Add(a, uint32(rn))) = aJq
	if aJq != 0 {
		goto s4
	}
	m.Env.X_Py_Dealloc(m, rn)
	a = m.M
s4:
	rp = Fn9618(m, rm, ro)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rp
	if rp == 0 {
		aMu = 0
		aMv = 3293
		aMw = ro
		goto sG
	}
	aJr = *(*int32)(unsafe.Add(a, uint32(rm)))
	if 1073741823 < aJr {
		goto s5
	}
	aJs = aJr + -1
	*(*int32)(unsafe.Add(a, uint32(rm))) = aJs
	if aJs != 0 {
		goto s5
	}
	m.Env.X_Py_Dealloc(m, rm)
	a = m.M
s5:
	aJt = *(*int32)(unsafe.Add(a, uint32(ro)))
	if 1073741823 < aJt {
		goto s6
	}
	aJu = aJt + -1
	*(*int32)(unsafe.Add(a, uint32(ro))) = aJu
	if aJu != 0 {
		goto s6
	}
	m.Env.X_Py_Dealloc(m, ro)
	a = m.M
s6:
	fZ = Fn9625(m, iB, rp)
	a = m.M
	if fZ == 0 {
		Bf = 0
		aV = Bf
		aW = Bf
		aX = af
		aY = iB
		aZ = 3293
		a0 = ad
		a1 = Bf
		a2 = Bf
		goto i
	}
	aJv = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < aJv {
		goto s7
	}
	aJw = aJv + -1
	*(*int32)(unsafe.Add(a, uint32(iB))) = aJw
	if aJw != 0 {
		goto s7
	}
	m.Env.X_Py_Dealloc(m, iB)
	a = m.M
s7:
	aJx = *(*int32)(unsafe.Add(a, uint32(rp)))
	if 1073741823 < aJx {
		goto s8
	}
	aJy = aJx + -1
	*(*int32)(unsafe.Add(a, uint32(rp))) = aJy
	if aJy != 0 {
		goto s8
	}
	m.Env.X_Py_Dealloc(m, rp)
	a = m.M
s8:
	bS3 = m.G1
	bS4 = *(*int32)(unsafe.Add(a, uint32(bS3)+uint32(_consts[41])))
	rq = Fn9611(m, bS4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rq
	if rq == 0 {
		goto eh
	}
	bS5 = m.G1
	bS6 = *(*int32)(unsafe.Add(a, uint32(bS5)+uint32(_consts[27])))
	ya = Fn9611(m, bS6)
	a = m.M
	if ya == 0 {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bS7 = m.G1
	bS8 = *(*int32)(unsafe.Add(a, uint32(bS7)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bS8
	rr = Fn9612(m, ya, b+68, -2147483647)
	a = m.M
	aJz = *(*int32)(unsafe.Add(a, uint32(ya)))
	if 1073741823 < aJz {
		goto s9
	}
	aJA = aJz + -1
	*(*int32)(unsafe.Add(a, uint32(ya))) = aJA
	if aJA != 0 {
		goto s9
	}
	m.Env.X_Py_Dealloc(m, ya)
	a = m.M
s9:
	if rr == 0 {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = rr
	bS9 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bS9
	rs = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if rs == 0 {
		IW = 0
		aV = IW
		aW = IW
		aX = af
		aY = rr
		aZ = 3294
		a0 = ad
		a1 = IW
		a2 = fZ
		goto i
	}
	aJB = *(*int32)(unsafe.Add(a, uint32(rr)))
	if 1073741823 < aJB {
		goto ta
	}
	aJC = aJB + -1
	*(*int32)(unsafe.Add(a, uint32(rr))) = aJC
	if aJC != 0 {
		goto ta
	}
	m.Env.X_Py_Dealloc(m, rr)
	a = m.M
ta:
	rt = Fn9618(m, rq, rs)
	a = m.M
	if rt == 0 {
		yy = 0
		yz = af
		yA = 3294
		yB = ad
		yC = rs
		yD = fZ
		goto an
	}
	aJD = *(*int32)(unsafe.Add(a, uint32(rq)))
	if 1073741823 < aJD {
		goto tb
	}
	aJE = aJD + -1
	*(*int32)(unsafe.Add(a, uint32(rq))) = aJE
	if aJE != 0 {
		goto tb
	}
	m.Env.X_Py_Dealloc(m, rq)
	a = m.M
tb:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aJF = *(*int32)(unsafe.Add(a, uint32(rs)))
	if 1073741823 < aJF {
		goto tc
	}
	aJG = aJF + -1
	*(*int32)(unsafe.Add(a, uint32(rs))) = aJG
	if aJG != 0 {
		goto tc
	}
	m.Env.X_Py_Dealloc(m, rs)
	a = m.M
tc:
	iC = Fn9625(m, fZ, rt)
	a = m.M
	if iC == 0 {
		IX = 0
		aV = IX
		aW = IX
		aX = af
		aY = rt
		aZ = 3294
		a0 = ad
		a1 = IX
		a2 = fZ
		goto i
	}
	aJH = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < aJH {
		goto td
	}
	aJI = aJH + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = aJI
	if aJI != 0 {
		goto td
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
td:
	aJJ = *(*int32)(unsafe.Add(a, uint32(rt)))
	if 1073741823 < aJJ {
		goto te
	}
	aJK = aJJ + -1
	*(*int32)(unsafe.Add(a, uint32(rt))) = aJK
	if aJK != 0 {
		goto te
	}
	m.Env.X_Py_Dealloc(m, rt)
	a = m.M
te:
	bTa = m.G1
	bTb = *(*int32)(unsafe.Add(a, uint32(bTa)+uint32(_consts[41])))
	lA = Fn9611(m, bTb)
	a = m.M
	if lA == 0 {
		IY = 0
		aMp = IY
		aMq = IY
		aMr = 3295
		aMs = IY
		goto sH
	}
	aJL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJL
	bTc = m.G1
	bTd = *(*int32)(unsafe.Add(a, uint32(bTc)+uint32(_consts[27])))
	yb = Fn9611(m, bTd)
	a = m.M
	if yb == aJL {
		goto sJ
	}
	IZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = IZ
	bTe = m.G1
	bTf = *(*int32)(unsafe.Add(a, uint32(bTe)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bTf
	ru = Fn9612(m, yb, b+68, -2147483647)
	a = m.M
	Fn9598(m, IZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = IZ
	aJM = *(*int32)(unsafe.Add(a, uint32(yb)))
	if 1073741823 < aJM {
		goto tf
	}
	aJN = aJM + -1
	*(*int32)(unsafe.Add(a, uint32(yb))) = aJN
	if aJN != 0 {
		goto tf
	}
	m.Env.X_Py_Dealloc(m, yb)
	a = m.M
tf:
	if ru == 0 {
		goto sJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ru
	bTg = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bTg
	rv = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if rv == 0 {
		aMm = 0
		aMn = 3295
		aMo = ru
		goto sI
	}
	aJO = *(*int32)(unsafe.Add(a, uint32(ru)))
	if 1073741823 < aJO {
		goto tg
	}
	aJP = aJO + -1
	*(*int32)(unsafe.Add(a, uint32(ru))) = aJP
	if aJP != 0 {
		goto tg
	}
	m.Env.X_Py_Dealloc(m, ru)
	a = m.M
tg:
	rw = Fn9618(m, lA, rv)
	a = m.M
	if rw == 0 {
		Bg = 0
		D = Bg
		E = Bg
		A = af
		F = lA
		G = Bg
		H = 3295
		I = ad
		J = iC
		K = Bg
		L = rv
		goto c
	}
	aJQ = *(*int32)(unsafe.Add(a, uint32(lA)))
	if 1073741823 < aJQ {
		goto th
	}
	aJR = aJQ + -1
	*(*int32)(unsafe.Add(a, uint32(lA))) = aJR
	if aJR != 0 {
		goto th
	}
	m.Env.X_Py_Dealloc(m, lA)
	a = m.M
th:
	aJS = *(*int32)(unsafe.Add(a, uint32(rv)))
	if 1073741823 < aJS {
		goto ti
	}
	aJT = aJS + -1
	*(*int32)(unsafe.Add(a, uint32(rv))) = aJT
	if aJT != 0 {
		goto ti
	}
	m.Env.X_Py_Dealloc(m, rv)
	a = m.M
ti:
	f0 = Fn9625(m, iC, rw)
	a = m.M
	if f0 == 0 {
		aJU = 0
		aMp = aJU
		aMq = aJU
		aMr = 3295
		aMs = rw
		goto sH
	}
	aJV = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < aJV {
		goto tj
	}
	aJW = aJV + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = aJW
	if aJW != 0 {
		goto tj
	}
	m.Env.X_Py_Dealloc(m, iC)
	a = m.M
tj:
	aJX = *(*int32)(unsafe.Add(a, uint32(rw)))
	if 1073741823 < aJX {
		goto tk
	}
	aJY = aJX + -1
	*(*int32)(unsafe.Add(a, uint32(rw))) = aJY
	if aJY != 0 {
		goto tk
	}
	m.Env.X_Py_Dealloc(m, rw)
	a = m.M
tk:
	bTh = m.G1
	bTi = *(*int32)(unsafe.Add(a, uint32(bTh)+uint32(_consts[41])))
	lB = Fn9611(m, bTi)
	a = m.M
	if lB == 0 {
		si = 0
		sj = af
		sk = 3296
		sl = ad
		sm = f0
		goto aa
	}
	bTj = m.G1
	bTk = *(*int32)(unsafe.Add(a, uint32(bTj)+uint32(_consts[27])))
	rx = Fn9611(m, bTk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rx
	if rx == 0 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bTl = m.G1
	bTm = *(*int32)(unsafe.Add(a, uint32(bTl)+uint32(_consts[633])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bTm
	ry = Fn9612(m, rx, b+68, -2147483647)
	a = m.M
	aJZ = *(*int32)(unsafe.Add(a, uint32(rx)))
	if 1073741823 < aJZ {
		goto tl
	}
	aJ0 = aJZ + -1
	*(*int32)(unsafe.Add(a, uint32(rx))) = aJ0
	if aJ0 != 0 {
		goto tl
	}
	m.Env.X_Py_Dealloc(m, rx)
	a = m.M
tl:
	aJ1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ1
	if ry == aJ1 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ry
	bTn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bTn
	rz = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rz
	if rz == 0 {
		aJ2 = 0
		lU = aJ2
		lV = aJ2
		lW = af
		lX = 3296
		lY = ad
		lZ = ry
		l1 = lB
		l2 = f0
		goto S
	}
	aJ3 = *(*int32)(unsafe.Add(a, uint32(ry)))
	if 1073741823 < aJ3 {
		goto tm
	}
	aJ4 = aJ3 + -1
	*(*int32)(unsafe.Add(a, uint32(ry))) = aJ4
	if aJ4 != 0 {
		goto tm
	}
	m.Env.X_Py_Dealloc(m, ry)
	a = m.M
tm:
	rA = Fn9618(m, lB, rz)
	a = m.M
	if rA == 0 {
		goto ei
	}
	aJ5 = *(*int32)(unsafe.Add(a, uint32(lB)))
	if 1073741823 < aJ5 {
		goto tn
	}
	aJ6 = aJ5 + -1
	*(*int32)(unsafe.Add(a, uint32(lB))) = aJ6
	if aJ6 != 0 {
		goto tn
	}
	m.Env.X_Py_Dealloc(m, lB)
	a = m.M
tn:
	aJ7 = *(*int32)(unsafe.Add(a, uint32(rz)))
	if 1073741823 < aJ7 {
		goto to
	}
	aJ8 = aJ7 + -1
	*(*int32)(unsafe.Add(a, uint32(rz))) = aJ8
	if aJ8 != 0 {
		goto to
	}
	m.Env.X_Py_Dealloc(m, rz)
	a = m.M
to:
	rB = Fn9625(m, f0, rA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rB
	if rB == 0 {
		I0 = 0
		lU = I0
		lV = I0
		lW = af
		lX = 3296
		lY = ad
		lZ = rA
		l1 = I0
		l2 = f0
		goto S
	}
	aJ9 = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < aJ9 {
		goto tp
	}
	aKa = aJ9 + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = aKa
	if aKa != 0 {
		goto tp
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
tp:
	aKb = *(*int32)(unsafe.Add(a, uint32(rA)))
	if 1073741823 < aKb {
		goto tq
	}
	aKc = aKb + -1
	*(*int32)(unsafe.Add(a, uint32(rA))) = aKc
	if aKc != 0 {
		goto tq
	}
	m.Env.X_Py_Dealloc(m, rA)
	a = m.M
tq:
	aKd = 3297
	aKe = 0
	bTo = m.G1
	bTp = *(*int32)(unsafe.Add(a, uint32(bTo)+uint32(_consts[601])))
	lC = Fn9611(m, bTp)
	a = m.M
	if lC == 0 {
		Bh = 0
		aV = Bh
		aW = aKe
		aX = af
		aY = Bh
		aZ = aKd
		a0 = ad
		a1 = Bh
		a2 = Bh
		goto i
	}
	bTq = m.G1
	bTr = *(*int32)(unsafe.Add(a, uint32(bTq)+uint32(_consts[623])))
	rC = Fn9611(m, bTr)
	a = m.M
	if rC == 0 {
		I1 = 0
		aV = I1
		aW = aKe
		aX = af
		aY = I1
		aZ = 3298
		a0 = ad
		a1 = I1
		a2 = lC
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = rC
	aKf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aKf
	I2 = m.G1
	bTs = *(*int32)(unsafe.Add(a, uint32(I2)+uint32(_consts[634])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bTs
	bTt = *(*int32)(unsafe.Add(a, uint32(I2)+uint32(_consts[635])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bTt
	lD = *(*int32)(unsafe.Add(a, uint32(I2)+uint32(_consts[636])))
	if lD != 0 {
		goto FR
	}
	aKo = rC
	aKp = lC
FS:
	aKq = 0
	aV = aKf
	aW = aKq
	aX = af
	aY = aKo
	aZ = aKd
	a0 = ad
	a1 = aKq
	a2 = aKp
	goto i
FT:
	aKr = 0
	bTu = m.G1
	bTv = *(*int32)(unsafe.Add(a, uint32(bTu)+uint32(_consts[625])))
	rD = Fn9611(m, bTv)
	a = m.M
	if rD != 0 {
		goto FU
	}
	I3 = 0
	aV = I3
	aW = aKr
	aX = af
	aY = I3
	aZ = 3302
	a0 = ad
	a1 = lE
	a2 = I3
	goto i
FR:
	aKg = *(*int32)(unsafe.Add(a, uint32(lD)))
	if 1073741823 < aKg {
		goto FV
	}
	*(*int32)(unsafe.Add(a, uint32(lD))) = aKg + 1
FV:
	lE = m.Env.PyObject_Vectorcall(m, lC, b+64|4, int32(-2147483647), lD)
	a = m.M
	aKh = *(*int32)(unsafe.Add(a, uint32(rC)))
	if 1073741823 < aKh {
		goto tr
	}
	aKi = aKh + -1
	*(*int32)(unsafe.Add(a, uint32(rC))) = aKi
	if aKi != 0 {
		goto tr
	}
	m.Env.X_Py_Dealloc(m, rC)
	a = m.M
tr:
	aKj = *(*int32)(unsafe.Add(a, uint32(lD)))
	if 1073741823 < aKj {
		goto ts
	}
	aKk = aKj + -1
	*(*int32)(unsafe.Add(a, uint32(lD))) = aKk
	if aKk != 0 {
		goto ts
	}
	m.Env.X_Py_Dealloc(m, lD)
	a = m.M
ts:
	aKl = *(*int32)(unsafe.Add(a, uint32(lC)))
	if 1073741823 < aKl {
		goto tt
	}
	aKm = aKl + -1
	*(*int32)(unsafe.Add(a, uint32(lC))) = aKm
	if aKm != 0 {
		goto tt
	}
	m.Env.X_Py_Dealloc(m, lC)
	a = m.M
tt:
	if lE != 0 {
		goto FT
	}
	aKn = 0
	aKo = aKn
	aKp = aKn
	goto FS
FU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = rD
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lE
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = rB
	rE = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if rE == 0 {
		aKs = 0
		aV = aKs
		aW = aKr
		aX = af
		aY = aKs
		aZ = 3289
		a0 = ad
		a1 = lE
		a2 = rD
		goto i
	}
	aKt = *(*int32)(unsafe.Add(a, uint32(rB)))
	if 1073741823 < aKt {
		goto tu
	}
	aKu = aKt + -1
	*(*int32)(unsafe.Add(a, uint32(rB))) = aKu
	if aKu != 0 {
		goto tu
	}
	m.Env.X_Py_Dealloc(m, rB)
	a = m.M
tu:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aKv = *(*int32)(unsafe.Add(a, uint32(lE)))
	if 1073741823 < aKv {
		goto tv
	}
	aKw = aKv + -1
	*(*int32)(unsafe.Add(a, uint32(lE))) = aKw
	if aKw != 0 {
		goto tv
	}
	m.Env.X_Py_Dealloc(m, lE)
	a = m.M
tv:
	aKx = *(*int32)(unsafe.Add(a, uint32(rD)))
	if 1073741823 < aKx {
		goto tw
	}
	aKy = aKx + -1
	*(*int32)(unsafe.Add(a, uint32(rD))) = aKy
	if aKy != 0 {
		goto tw
	}
	m.Env.X_Py_Dealloc(m, rD)
	a = m.M
tw:
	yc = Fn9618(m, af, rE)
	a = m.M
	if yc == 0 {
		rF = 0
		D = rF
		E = rF
		A = af
		F = rF
		G = rE
		H = 3289
		I = ad
		J = rF
		K = rF
		L = rF
		goto c
	}
	aKz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aKz {
		goto tx
	}
	aKA = aKz + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = aKA
	if aKA != 0 {
		goto tx
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
tx:
	aKB = *(*int32)(unsafe.Add(a, uint32(rE)))
	if 1073741823 < aKB {
		goto ty
	}
	aKC = aKB + -1
	*(*int32)(unsafe.Add(a, uint32(rE))) = aKC
	if aKC != 0 {
		goto ty
	}
	m.Env.X_Py_Dealloc(m, rE)
	a = m.M
ty:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bTw = m.G1
	bTx = *(*int32)(unsafe.Add(a, uint32(bTw)+uint32(_consts[628])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bTx
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = yc
	bTy = Fn9612(m, ad, b+68, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bTy
	aKD = *(*int32)(unsafe.Add(a, uint32(yc)))
	if 1073741823 < aKD {
		goto tz
	}
	aKE = aKD + -1
	*(*int32)(unsafe.Add(a, uint32(yc))) = aKE
	if aKE != 0 {
		goto tz
	}
	m.Env.X_Py_Dealloc(m, yc)
	a = m.M
tz:
	aKF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aKF {
		goto tA
	}
	aKG = aKF + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = aKG
	if aKG != 0 {
		goto tA
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
tA:
	aKH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aKH == 0 {
		aMN = IR
		goto st
	}
	aKI = m.G1
	bTz = *(*int32)(unsafe.Add(a, uint32(aKI)+uint32(_consts[1])))
	bTA = *(*int32)(unsafe.Add(a, uint32(aKI)+uint32(_consts[628])))
	bTB = m.Env.PyDict_SetItem(m, bTz, bTA, aKH)
	a = m.M
	if bTB < 0 {
		aM = o
		aN = IR
		goto g
	}
	I4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aKJ = *(*int32)(unsafe.Add(a, uint32(I4)))
	if 1073741823 < aKJ {
		goto tB
	}
	aKK = aKJ + -1
	*(*int32)(unsafe.Add(a, uint32(I4))) = aKK
	if aKK != 0 {
		goto tB
	}
	m.Env.X_Py_Dealloc(m, I4)
	a = m.M
tB:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	goto sy
FQ:
	Bi = 3308
	d4 = m.Env.PyDict_New(m)
	a = m.M
	if d4 == 0 {
		aM = o
		aN = Bi
		goto g
	}
	aKO = m.G1
	bTE = *(*int32)(unsafe.Add(a, uint32(aKO)+uint32(_consts[597])))
	bTF = *(*int32)(unsafe.Add(a, uint32(aKO)+uint32(_consts[205])))
	bTG = m.Env.PyDict_SetItem(m, d4, bTE, bTF)
	a = m.M
	if bTG < 0 {
		goto bt
	}
	aKP = m.G1
	bTH = *(*int32)(unsafe.Add(a, uint32(aKP)+uint32(_consts[194])))
	bTI = *(*int32)(unsafe.Add(a, uint32(aKP)+uint32(_consts[74])))
	bTJ = m.Env.PyDict_SetItem(m, d4, bTH, bTI)
	a = m.M
	if bTJ < 0 {
		goto bt
	}
	aKQ = m.G1
	bTK = *(*int32)(unsafe.Add(a, uint32(aKQ)+uint32(_consts[96])))
	bTL = *(*int32)(unsafe.Add(a, uint32(aKQ)+uint32(_consts[55])))
	bTM = m.Env.PyDict_SetItem(m, d4, bTK, bTL)
	a = m.M
	if bTM < 0 {
		goto bt
	}
	yd = m.G1
	bTN = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[637])))
	aKR = 0
	bTO = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[91])))
	bTP = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[1])))
	bTQ = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[638])))
	iD = Fn9616(m, yd+909232, 2, bTN, aKR, bTO, bTP, bTQ)
	a = m.M
	if iD == aKR {
		goto bt
	}
	bTR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iD)+76)) = d4
	ye = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < ye {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = ye + 1
	if ye == 1073741823 {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = ye
	if ye != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
ej:
	lF = Fn9619(m, iD)
	a = m.M
	if lF != 0 {
		goto FW
	}
	aKS = 0
	y6 = aKS
	y7 = o
	y8 = iD
	y9 = Bi
	za = aKS
	goto ae
bt:
	rQ = 0
	p = rQ
	n = b
	w = o
	q = rQ
	x = Bi
	r = rQ
	s = rQ
	t = rQ
	u = rQ
	v = d4
	goto b
FW:
	aKT = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < aKT {
		goto tC
	}
	aKU = aKT + -1
	*(*int32)(unsafe.Add(a, uint32(iD))) = aKU
	if aKU != 0 {
		goto tC
	}
	m.Env.X_Py_Dealloc(m, iD)
	a = m.M
tC:
	I6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bTS = *(*int32)(unsafe.Add(a, uint32(I6)+4))
	bTT = m.G16
	bTU = m.G1
	aKV = *(*int32)(unsafe.Add(a, uint32(bTU)+uint32(_consts[198])))
	if bTS != bTT {
		goto FX
	}
	bTV = m.Env.PyDict_SetItem(m, I6, aKV, lF)
	a = m.M
	aKW = bTV
FY:
	if 0 <= aKW {
		goto FZ
	}
	rG = 0
	p = rG
	n = b
	w = o
	q = rG
	x = Bi
	r = rG
	s = rG
	t = rG
	u = rG
	v = lF
	goto b
FX:
	bTW = m.Env.PyObject_SetItem(m, I6, aKV, lF)
	a = m.M
	aKW = bTW
	goto FY
FZ:
	aKX = *(*int32)(unsafe.Add(a, uint32(lF)))
	if 1073741823 < aKX {
		goto tD
	}
	aKY = aKX + -1
	*(*int32)(unsafe.Add(a, uint32(lF))) = aKY
	if aKY != 0 {
		goto tD
	}
	m.Env.X_Py_Dealloc(m, lF)
	a = m.M
tD:
	aKZ = m.G1
	bTX = *(*int32)(unsafe.Add(a, uint32(aKZ)+uint32(_consts[4])))
	bTY = *(*int32)(unsafe.Add(a, uint32(aKZ)+uint32(_consts[630])))
	bTZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bT0 = m.G8
	lG = Fn9617(m, bT0, bTY, bTX, bTZ)
	a = m.M
	if lG == 0 {
		a5 = o
		a6 = 3307
		a7 = 0
		goto j
	}
	bT1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lG)
	a = m.M
	aK0 = m.G1
	bT2 = *(*int32)(unsafe.Add(a, uint32(aK0)+uint32(_consts[1])))
	bT3 = *(*int32)(unsafe.Add(a, uint32(aK0)+uint32(_consts[630])))
	bT4 = m.Env.PyDict_SetItem(m, bT2, bT3, lG)
	a = m.M
	if !(0 <= bT4) {
		rH = 0
		p = rH
		n = b
		w = o
		q = rH
		x = 3307
		r = rH
		s = rH
		t = rH
		u = rH
		v = lG
		goto b
	}
	aK1 = *(*int32)(unsafe.Add(a, uint32(lG)))
	if 1073741823 < aK1 {
		goto tE
	}
	aK2 = aK1 + -1
	*(*int32)(unsafe.Add(a, uint32(lG))) = aK2
	if aK2 != 0 {
		goto tE
	}
	m.Env.X_Py_Dealloc(m, lG)
	a = m.M
tE:
	I7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aK3 = *(*int32)(unsafe.Add(a, uint32(I7)))
	if 1073741823 < aK3 {
		goto tF
	}
	aK4 = aK3 + -1
	*(*int32)(unsafe.Add(a, uint32(I7))) = aK4
	if aK4 != 0 {
		goto tF
	}
	m.Env.X_Py_Dealloc(m, I7)
	a = m.M
tF:
	aK5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK5
	bT5 = m.G1
	bT6 = *(*int32)(unsafe.Add(a, uint32(bT5)+uint32(_consts[41])))
	aK6 = Fn9611(m, bT6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK6
	I8 = 3316
	if aK6 == aK5 {
		aM = o
		aN = I8
		goto g
	}
	bT7 = m.G1
	bT8 = *(*int32)(unsafe.Add(a, uint32(bT7)+uint32(_consts[88])))
	rI = Fn9611(m, bT8)
	a = m.M
	if rI == 0 {
		aM = o
		aN = I8
		goto g
	}
	bT9 = m.G1
	bUa = *(*int32)(unsafe.Add(a, uint32(bT9)+uint32(_consts[630])))
	rJ = Fn9611(m, bUa)
	a = m.M
	if rJ != 0 {
		goto F0
	}
	aK7 = 0
	aMj = aK7
	aMk = aK7
F1:
	Bl = 0
	p = aMj
	n = b
	w = o
	q = aMk
	x = I8
	r = Bl
	s = Bl
	t = Bl
	u = Bl
	v = rI
	goto b
F0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = rJ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = rI
	rK = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if rK == 0 {
		aMj = 0
		aMk = rJ
		goto F1
	}
	aK8 = *(*int32)(unsafe.Add(a, uint32(rI)))
	if 1073741823 < aK8 {
		goto tG
	}
	aK9 = aK8 + -1
	*(*int32)(unsafe.Add(a, uint32(rI))) = aK9
	if aK9 != 0 {
		goto tG
	}
	m.Env.X_Py_Dealloc(m, rI)
	a = m.M
tG:
	aLa = *(*int32)(unsafe.Add(a, uint32(rJ)))
	if 1073741823 < aLa {
		goto tH
	}
	aLb = aLa + -1
	*(*int32)(unsafe.Add(a, uint32(rJ))) = aLb
	if aLb != 0 {
		goto tH
	}
	m.Env.X_Py_Dealloc(m, rJ)
	a = m.M
tH:
	bUb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	rL = Fn9618(m, bUb, rK)
	a = m.M
	if rL == 0 {
		lH = 0
		c = rK
		d = b
		e = lH
		f = lH
		g = 3316
		h = lH
		i = lH
		j = lH
		k = lH
		l = lH
		goto a
	}
	I9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aLc = *(*int32)(unsafe.Add(a, uint32(I9)))
	if 1073741823 < aLc {
		goto tI
	}
	aLd = aLc + -1
	*(*int32)(unsafe.Add(a, uint32(I9))) = aLd
	if aLd != 0 {
		goto tI
	}
	m.Env.X_Py_Dealloc(m, I9)
	a = m.M
tI:
	aLe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aLe
	aLf = *(*int32)(unsafe.Add(a, uint32(rK)))
	if 1073741823 < aLf {
		goto tJ
	}
	aLg = aLf + -1
	*(*int32)(unsafe.Add(a, uint32(rK))) = aLg
	if aLg != 0 {
		goto tJ
	}
	m.Env.X_Py_Dealloc(m, rK)
	a = m.M
tJ:
	aLh = m.G1
	bUc = *(*int32)(unsafe.Add(a, uint32(aLh)+uint32(_consts[1])))
	bUd = *(*int32)(unsafe.Add(a, uint32(aLh)+uint32(_consts[639])))
	bUe = m.Env.PyDict_SetItem(m, bUc, bUd, rL)
	a = m.M
	if !(0 <= bUe) {
		y6 = 0
		y7 = o
		y8 = rL
		y9 = 3316
		za = aLe
		goto ae
	}
	aLi = *(*int32)(unsafe.Add(a, uint32(rL)))
	if 1073741823 < aLi {
		goto tK
	}
	aLj = aLi + -1
	*(*int32)(unsafe.Add(a, uint32(rL))) = aLj
	if aLj != 0 {
		goto tK
	}
	m.Env.X_Py_Dealloc(m, rL)
	a = m.M
tK:
	aLk = 3371
	bUf = m.G1
	bUg = *(*int32)(unsafe.Add(a, uint32(bUf)+uint32(_consts[66])))
	iE = Fn9611(m, bUg)
	a = m.M
	if iE == 0 {
		aM = o
		aN = aLk
		goto g
	}
	bUh = m.G1
	aLl = *(*int32)(unsafe.Add(a, uint32(bUh)+uint32(_consts[89])))
	bUi = *(*int32)(unsafe.Add(a, uint32(iE)+4))
	aLm = *(*int32)(unsafe.Add(a, uint32(bUi)+72))
	if aLm == 0 {
		goto F2
	}
	bUj = m.T0[aLm].(func(*base.Module, int32, int32) int32)(m, iE, aLl)
	a = m.M
	iF = bUj
F3:
	if iF != 0 {
		goto F4
	}
	at = 0
	au = o
	av = iE
	aw = aLk
	goto e
F2:
	bUk = m.Env.PyObject_GetAttr(m, iE, aLl)
	a = m.M
	iF = bUk
	goto F3
F4:
	aLn = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < aLn {
		goto tL
	}
	aLo = aLn + -1
	*(*int32)(unsafe.Add(a, uint32(iE))) = aLo
	if aLo != 0 {
		goto tL
	}
	m.Env.X_Py_Dealloc(m, iE)
	a = m.M
tL:
	bUl = m.G1
	bUm = *(*int32)(unsafe.Add(a, uint32(bUl)+uint32(_consts[52])))
	rM = Fn9611(m, bUm)
	a = m.M
	if rM == 0 {
		lI = 0
		c = iF
		d = b
		e = lI
		f = lI
		g = 3371
		h = lI
		i = lI
		j = lI
		k = lI
		l = lI
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = rM
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iF
	aLp = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aLp
	if aLp == 0 {
		rN = 0
		c = iF
		d = b
		e = rN
		f = rN
		g = 3371
		h = rN
		i = rN
		j = rM
		k = rN
		l = rN
		goto a
	}
	aLq = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < aLq {
		goto tM
	}
	aLr = aLq + -1
	*(*int32)(unsafe.Add(a, uint32(iF))) = aLr
	if aLr != 0 {
		goto tM
	}
	m.Env.X_Py_Dealloc(m, iF)
	a = m.M
tM:
	aLs = *(*int32)(unsafe.Add(a, uint32(rM)))
	if 1073741823 < aLs {
		goto tN
	}
	aLt = aLs + -1
	*(*int32)(unsafe.Add(a, uint32(rM))) = aLt
	if aLt != 0 {
		goto tN
	}
	m.Env.X_Py_Dealloc(m, rM)
	a = m.M
tN:
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aLu = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if 1073741823 < aLu {
		goto F5
	}
	*(*int32)(unsafe.Add(a, uint32(lJ))) = aLu + 1
F5:
	cD = Fn9613(m, lJ)
	a = m.M
	if cD == 0 {
		aLv = 0
		y6 = aLv
		y7 = o
		y8 = lJ
		y9 = 3371
		za = aLv
		goto ae
	}
	aLw = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if 1073741823 < aLw {
		goto tO
	}
	aLx = aLw + -1
	*(*int32)(unsafe.Add(a, uint32(lJ))) = aLx
	if aLx != 0 {
		goto tO
	}
	m.Env.X_Py_Dealloc(m, lJ)
	a = m.M
tO:
	d5 = Fn9614(m, cD)
	a = m.M
	if d5 != 0 {
		goto F6
	}
	lK = 0
	aMc = lK
	aMd = lK
	aMe = lK
	aMf = lK
	aMg = lK
	aMh = lK
	aMi = lK
F7:
	c = cD
	d = b
	e = aMc
	f = aMd
	g = 3371
	h = aMe
	i = aMf
	j = aMg
	k = aMh
	l = aMi
	goto a
F6:
	Ja = m.G1
	aLy = *(*int32)(unsafe.Add(a, uint32(Ja)+uint32(_consts[640])))
	bUn = *(*int32)(unsafe.Add(a, uint32(Ja)+uint32(_consts[91])))
	bUo = *(*int32)(unsafe.Add(a, uint32(Ja)+uint32(_consts[641])))
	by = Fn9615(m, d5, cD, aLy, aLy, bUn, bUo)
	a = m.M
	if by != 0 {
		goto F8
	}
	Jb = 0
	Jh = Jb
	Ji = Jb
	Jj = Jb
tP:
	Jk = 0
	aMc = Jh
	aMd = Ji
	aMe = Jj
	aMf = Jk
	aMg = d5
	aMh = Jk
	aMi = Jk
	goto F7
F8:
	Jc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cD == Jc {
		Bj = Jc
		goto F9
	}
	bUp = m.G1
	bUq = m.Env.PyDict_SetItemString(m, by, bUp+96495, Jc)
	a = m.M
	if bUq < 0 {
		goto bu
	}
	bUr = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Bj = bUr
F9:
	aLz = *(*int32)(unsafe.Add(a, uint32(Bj)))
	if 1073741823 < aLz {
		goto tQ
	}
	aLA = aLz + -1
	*(*int32)(unsafe.Add(a, uint32(Bj))) = aLA
	if aLA != 0 {
		goto tQ
	}
	m.Env.X_Py_Dealloc(m, Bj)
	a = m.M
tQ:
	aLB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aLB
	Jd = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Jd
	if Jd == aLB {
		goto bu
	}
	aLC = m.G1
	bUs = *(*int32)(unsafe.Add(a, uint32(aLC)+uint32(_consts[642])))
	bUt = *(*int32)(unsafe.Add(a, uint32(aLC)+uint32(_consts[94])))
	bUu = m.Env.PyDict_SetItem(m, Jd, bUs, bUt)
	a = m.M
	if bUu < 0 {
		goto bu
	}
	bUv = *(*int32)(unsafe.Add(a, uint32(by)+4))
	bUw = m.G16
	bUx = m.G1
	aLD = *(*int32)(unsafe.Add(a, uint32(bUx)+uint32(_consts[95])))
	aLE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bUv != bUw {
		goto Ga
	}
	bUy = m.Env.PyDict_SetItem(m, by, aLD, aLE)
	a = m.M
	aLF = bUy
Gb:
	if aLF < 0 {
		goto bu
	}
	Je = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aLG = *(*int32)(unsafe.Add(a, uint32(Je)))
	if 1073741823 < aLG {
		goto tR
	}
	aLH = aLG + -1
	*(*int32)(unsafe.Add(a, uint32(Je))) = aLH
	if aLH != 0 {
		goto tR
	}
	m.Env.X_Py_Dealloc(m, Je)
	a = m.M
tR:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	bUA = *(*int32)(unsafe.Add(a, uint32(by)+4))
	bUB = m.G16
	bUC = m.G1
	aLI = *(*int32)(unsafe.Add(a, uint32(bUC)+uint32(_consts[642])))
	if bUA != bUB {
		goto Gc
	}
	bUD = m.G18
	bUE = m.Env.PyDict_SetItem(m, by, aLI, bUD)
	a = m.M
	aLJ = bUE
Gd:
	if 0 <= aLJ {
		goto Ge
	}
	yf = 0
	c = cD
	d = b
	e = yf
	f = yf
	g = 3405
	h = by
	i = yf
	j = d5
	k = yf
	l = yf
	goto a
bu:
	aMb = 0
	Jh = aMb
	Ji = aMb
	Jj = by
	goto tP
Ga:
	bUz = m.Env.PyObject_SetItem(m, by, aLD, aLE)
	a = m.M
	aLF = bUz
	goto Gb
Gc:
	bUF = m.G18
	bUG = m.Env.PyObject_SetItem(m, by, aLI, bUF)
	a = m.M
	aLJ = bUG
	goto Gd
Ge:
	bUH = m.G1
	bUI = *(*int32)(unsafe.Add(a, uint32(bUH)+uint32(_consts[640])))
	Jf = Fn9617(m, d5, bUI, cD, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Jf
	if Jf != 0 {
		goto Gf
	}
	aMa = 0
Gg:
	Jh = 0
	Ji = aMa
	Jj = by
	goto tP
Gf:
	bUJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Jf)
	a = m.M
	bUK = m.G1
	bUL = *(*int32)(unsafe.Add(a, uint32(bUK)+uint32(_consts[17])))
	iG = Fn9611(m, bUL)
	a = m.M
	if iG == 0 {
		yg = 0
		c = cD
		d = b
		e = yg
		f = yg
		g = 3370
		h = by
		i = yg
		j = d5
		k = yg
		l = yg
		goto a
	}
	bUM = m.G1
	aLK = *(*int32)(unsafe.Add(a, uint32(bUM)+uint32(_consts[101])))
	bUN = *(*int32)(unsafe.Add(a, uint32(iG)+4))
	aLL = *(*int32)(unsafe.Add(a, uint32(bUN)+72))
	if aLL == 0 {
		goto Gh
	}
	bUO = m.T0[aLL].(func(*base.Module, int32, int32) int32)(m, iG, aLK)
	a = m.M
	lL = bUO
Gi:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lL
	if lL != 0 {
		goto Gj
	}
	Bk = 0
	aL5 = Bk
	aL6 = Bk
	aL7 = iG
	aL8 = Bk
	aL9 = Bk
Gk:
	c = cD
	d = b
	e = aL5
	f = aL6
	g = 3370
	h = by
	i = aL7
	j = d5
	k = aL8
	l = aL9
	goto a
Gh:
	bUP = m.Env.PyObject_GetAttr(m, iG, aLK)
	a = m.M
	lL = bUP
	goto Gi
Gj:
	aLM = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < aLM {
		goto tS
	}
	aLN = aLM + -1
	*(*int32)(unsafe.Add(a, uint32(iG))) = aLN
	if aLN != 0 {
		goto tS
	}
	m.Env.X_Py_Dealloc(m, iG)
	a = m.M
tS:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bUQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bUQ
	rO = Fn9612(m, lL, b+68, -2147483647)
	a = m.M
	aLO = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < aLO {
		goto tT
	}
	aLP = aLO + -1
	*(*int32)(unsafe.Add(a, uint32(lL))) = aLP
	if aLP != 0 {
		goto tT
	}
	m.Env.X_Py_Dealloc(m, lL)
	a = m.M
tT:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if rO == 0 {
		yh = 0
		aL5 = yh
		aL6 = yh
		aL7 = yh
		aL8 = yh
		aL9 = yh
		goto Gk
	}
	aLQ = m.G1
	bUR = *(*int32)(unsafe.Add(a, uint32(aLQ)+uint32(_consts[1])))
	bUS = *(*int32)(unsafe.Add(a, uint32(aLQ)+uint32(_consts[640])))
	bUT = m.Env.PyDict_SetItem(m, bUR, bUS, rO)
	a = m.M
	if !(0 <= bUT) {
		aMa = rO
		goto Gg
	}
	aLR = *(*int32)(unsafe.Add(a, uint32(rO)))
	if 1073741823 < aLR {
		goto tU
	}
	aLS = aLR + -1
	*(*int32)(unsafe.Add(a, uint32(rO))) = aLS
	if aLS != 0 {
		goto tU
	}
	m.Env.X_Py_Dealloc(m, rO)
	a = m.M
tU:
	Jg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aLT = *(*int32)(unsafe.Add(a, uint32(Jg)))
	if 1073741823 < aLT {
		goto tV
	}
	aLU = aLT + -1
	*(*int32)(unsafe.Add(a, uint32(Jg))) = aLU
	if aLU != 0 {
		goto tV
	}
	m.Env.X_Py_Dealloc(m, Jg)
	a = m.M
tV:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aLV = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < aLV {
		goto tW
	}
	aLW = aLV + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = aLW
	if aLW != 0 {
		goto tW
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
tW:
	aLX = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < aLX {
		goto tX
	}
	aLY = aLX + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = aLY
	if aLY != 0 {
		goto tX
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
tX:
	aLZ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < aLZ {
		goto tY
	}
	aL0 = aLZ + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = aL0
	if aL0 != 0 {
		goto tY
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
tY:
	rP = m.Env.PyDict_New(m)
	a = m.M
	if rP == 0 {
		aL1 = 1
		a5 = aL1
		a6 = aL1
		a7 = 0
		goto j
	}
	aL2 = m.G1
	bUU = *(*int32)(unsafe.Add(a, uint32(aL2)+uint32(_consts[1])))
	bUV = *(*int32)(unsafe.Add(a, uint32(aL2)+uint32(_consts[643])))
	bUW = m.Env.PyDict_SetItem(m, bUU, bUV, rP)
	a = m.M
	if !(0 <= bUW) {
		lM = 0
		c = rP
		d = b
		e = lM
		f = lM
		g = 1
		h = lM
		i = lM
		j = lM
		k = lM
		l = lM
		goto a
	}
	aL3 = *(*int32)(unsafe.Add(a, uint32(rP)))
	if 1073741823 < aL3 {
		gk = b
		goto M
	}
	aL4 = aL3 + -1
	*(*int32)(unsafe.Add(a, uint32(rP))) = aL4
	if aL4 != 0 {
		gk = b
		goto M
	}
	m.Env.X_Py_Dealloc(m, rP)
	a = m.M
	gk = b
	goto M
eu:
	aTs = R
	aTt = Q
	aTu = 1
	aTv = T
	aTw = S
	aTx = U
	aTy = V
	aTz = W
	aTA = X
	aTB = Y
	goto ux
t2:
	bU4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU4 != 0 {
		gk = n
		goto M
	}
	bU5 = m.G1
	bU6 = m.G3
	bU7 = *(*int32)(unsafe.Add(a, uint32(bU6)))
	m.Env.PyErr_SetString(m, bU7, bU5+24882)
	a = m.M
	gk = n
	goto M
t4:
	aT3 = 0
	goto t5
}
