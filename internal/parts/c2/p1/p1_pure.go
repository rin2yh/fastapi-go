//go:build !arm64 && !amd64

package p1

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p0"
	"unsafe"
)

func Fn8863(m *base.Module, l0 int32) int32 {
	a := m.M
	var zb, aT5, b, aT6, Mn, aT7, aT8, aT9, Mo, Mp, zc, mc, Mq, Mr, Ms, Mt int32
	var Mu, Mv, Dv, aUa, aUb, aUc, aUd, Dw, Mw, Dx, Mx, aUe, Dy, aUf, Dz, aUg int32
	var My, DA, Mz, MA, DB, MB, MC, DC, cm, sP, MD, ME, DD, aUh, aUi, md int32
	var zd, iM, aUj, aUk, MF, MG, aUl, MH, MI, DE, sQ, aUm, aUn, DF, ze, DG int32
	var DH, zf, zg, DI, DJ, zh, DK, aUo, aUp, MJ, MK, zi, aUq, zj, ML, MM int32
	var aUr, MN, MO, DL, zk, MP, aUs, MQ, MR, DM, MS, MT, MU, MV, MW, DN int32
	var aUt, aUu, aUv, MX, aUw, me, zl, DO, DP, aUx, aUy, aUz, MY, MZ, DQ, aUA int32
	var aUB, M0, sR, M1, M2, M3, M4, aUC, aUD, M5, aUE, aUF, DR, M6, aUG, M7 int32
	var aUH, aUI, aUJ, M8, DS, aUK, aUL, aUM, aUN, DT, M9, aUO, aUP, Na, Nb, aUQ int32
	var aUR, Nc, aUS, Nd, aUT, Ne, aUU, aUV, Nf, zm, aUW, aUX, aUY, Ng, aUZ, Nh int32
	var aU0, Ni, aU1, Nj, aU2, Nk, aU3, Nl, aU4, sS, aU5, aU6, mf, Nm, Nn, aU7 int32
	var aU8, aU9, No, Np, sT, aVa, aVb, mg, Nq, Nr, aVc, aVd, aVe, Ns, Nt, sU int32
	var aVf, aVg, mh, Nu, Nv, aVh, aVi, aVj, Nw, Nx, sV, aVk, aVl, mi, Ny, Nz int32
	var aVm, aVn, aVo, NA, NB, sW, aVp, aVq, mj, NC, ND, aVr, aVs, aVt, NE, NF int32
	var zn, aVu, aVv, aVw, DU, aVx, mk, NG, DV, aVy, aVz, aVA, NH, aVB, ml, aVC int32
	var aVD, aVE, aVF, aVG, NI, NJ, NK, NL, NM, NN, NO, aVH, NP, DW, mm, NQ int32
	var NR, aVI, aVJ, NS, aVK, mn, aVL, aVM, aVN, aVO, aVP, NT, NU, NV, NW, NX int32
	var NY, NZ, N0, aVQ, DX, N1, aVR, mo, N2, aVS, N3, mp, N4, aVT, aVU, aVV int32
	var N5, N6, N7, N8, N9, aVW, DY, Oa, aVX, iN, Ob, aVY, Oc, mq, Od, aVZ int32
	var aV0, aV1, Oe, Of, Og, Oh, Oi, aV2, DZ, Oj, aV3, iO, Ok, aV4, Ol, mr int32
	var Om, aV5, aV6, aV7, On, Oo, Op, Oq, Or, aV8, D0, Os, aV9, iP, Ot, aWa int32
	var Ou, ms, Ov, aWb, aWc, aWd, Ow, Ox, Oy, Oz, OA, aWe, D1, D2, aWf, iQ int32
	var OB, aWg, OC, mt, OD, aWh, aWi, aWj, OE, OF, OG, OH, ep, aWk, aWl, aWm int32
	var aWn, aWo, aWp, aWq, D3, aWr, mu, OI, gl, aWs, aWt, aWu, aWv, aWw, aWx, aWy int32
	var OJ, aWz, mv, aWA, aWB, aWC, aWD, aWE, OK, OL, OM, ON, OO, OP, OQ, aWF int32
	var D4, zo, aWG, iR, OR, aWH, OS, mw, OT, aWI, aWJ, aWK, OU, OV, OW, OX int32
	var sX, aWL, aWM, mx, OY, OZ, aWN, aWO, aWP, O0, O1, zp, aWQ, aWR, aWS, D5 int32
	var aWT, my, O2, D6, aWU, aWV, aWW, O3, aWX, mz, aWY, aWZ, aW0, aW1, aW2, O4 int32
	var O5, O6, O7, O8, O9, sY, aW3, aW4, aW5, aW6, D7, aW7, mA, Pa, zq, aW8 int32
	var aW9, aXa, aXb, Pb, aXc, mB, aXd, aXe, aXf, aXg, aXh, Pc, Pd, Pe, Pf, Pg int32
	var Ph, mC, aXi, aXj, aXk, aXl, aXm, D8, aXn, mD, Pi, sZ, aXo, aXp, aXq, aXr int32
	var aXs, Pj, aXt, mE, aXu, aXv, aXw, aXx, aXy, Pk, Pl, Pm, Pn, Po, Pp, s0 int32
	var aXz, aXA, aXB, Pq, aXC, aXD, mF, Pr, D9, aXE, aXF, aXG, Ps, aXH, mG, aXI int32
	var aXJ, aXK, aXL, aXM, Pt, Pu, Pv, Pw, Px, Py, Ea, aXN, Eb, aXO, aXP, iS int32
	var Pz, PA, aXQ, PB, mH, PC, aXR, aXS, aXT, PD, PE, PF, PG, Ec, PH, aXU int32
	var aXV, mI, PI, PJ, aXW, PK, aXX, mJ, aXY, aXZ, aX0, aX1, aX2, PL, PM, PN int32
	var PO, PP, PQ, PR, Ed, aX3, Ee, aX4, aX5, iT, PS, PT, aX6, PU, mK, PV int32
	var aX7, aX8, aX9, PW, PX, PY, PZ, Ef, aYa, Eg, aYb, aYc, iU, P0, P1, aYd int32
	var P2, mL, P3, aYe, aYf, aYg, P4, P5, P6, P7, Eh, aYh, aH, aYi, aYj, iV int32
	var P8, P9, aYk, Qa, mM, Qb, aYl, aYm, aYn, Qc, Qd, Qe, Qf, Qg, aYo, aYp int32
	var di, aYq, aYr, aYs, aYt, Qh, Qi, Qj, Qk, Ql, Qm, Ei, aYu, aYv, Qn, aYw int32
	var iW, Qo, aYx, Qp, mN, Qq, aYy, aYz, aYA, Qr, Qs, Qt, Qu, Ej, Ek, aYB int32
	var aYC, aYD, aYE, Qv, aYF, aYG, s1, Qw, aYH, aYI, mO, Qx, Qy, Qz, QA, aYJ int32
	var aYK, aYL, QB, QC, aYM, aYN, gm, QD, aYO, QE, aYP, QF, aYQ, aYR, gn, QG int32
	var QH, aYS, aYT, mP, QI, bi, QJ, QK, QL, QM, QN, bj, QO, QP, b6, s2 int32
	var El, QQ, aYU, aYV, aO, QR, aYW, aYX, QS, QT, gp, QU, QV, aYY, aYZ, aY0 int32
	var aY1, aY2, aY3, QW, aY4, aY5, QX, QY, QZ, Q0, aY6, aY7, aY8, Q1, aY9, aZa int32
	var aZb, aZc, Q2, Em, gq, Q3, Q4, aZd, aZe, aZf, zr, s3, aZg, aZh, aZi, aZj int32
	var eq, aZk, s4, aZl, aZm, aZn, Q5, aZo, aZp, Q6, Q7, zs, Q8, Q9, aZq, aZr int32
	var gr, aZs, zt, aZt, aZu, gs, aZv, Ra, aZw, Rb, aZx, aZy, mQ, En, Rc, Rd int32
	var zu, mR, Re, Rf, Rg, Rh, aZz, aZA, aZB, Ri, Rj, Rk, Rl, Rm, Rn, Ro int32
	var Rp, Rq, Rr, aZC, aZD, gt, Rs, Rt, aZE, aZF, s5, mS, Ru, Rv, aZG, mT int32
	var Rw, Rx, mU, Ry, Rz, RA, RB, RC, RD, aZH, aZI, aZJ, RE, RF, bk, RG int32
	var RH, aZK, aZL, aZM, aZN, RI, aZO, aZP, aZQ, aZR, RJ, aZS, aZT, aZU, aZV, RK int32
	var aZW, aZX, aZY, aZZ, RL, aZ0, aZ1, aZ2, aZ3, Eo, aZ4, aZ5, aZ6, aZ7, bI, RM int32
	var RN, aZ8, aZ9, a0a, RO, RP, a0b, a0c, a0d, RQ, RR, a0e, a0f, a0g, RS, RT int32
	var a0h, a0i, a0j, RU, RV, a0k, a0l, a0m, RW, RX, a0n, a0o, a0p, RY, RZ, a0q int32
	var a0r, a0s, zv, s6, a0t, a0u, a0v, a0w, er, a0x, R0, R1, R2, R3, R4, R5 int32
	var R6, R7, a0y, a0z, a0A, R8, R9, a0B, a0C, es, Sa, Ep, a0D, a0E, gu, a0F int32
	var Sb, a0G, Sc, a0H, a0I, mV, s7, Sd, Se, Eq, a0J, a0K, mW, Sf, Sg, a0L int32
	var mX, s8, Sh, Si, mY, Sj, Sk, Sl, Sm, Sn, So, a0M, a0N, a0O, Sp, Sq int32
	var Er, Sr, a0P, a0Q, dj, a0R, a0S, gv, a0T, Ss, a0U, St, a0V, a0W, mZ, Su int32
	var Sv, Sw, a0X, a0Y, m0, Sx, Sy, a0Z, m1, Sz, SA, m2, SB, SC, SD, SE int32
	var SF, SG, a00, a01, a02, SH, SI, a03, a04, gw, SJ, a05, a06, gx, a07, SK int32
	var a08, SL, a09, a1a, m3, SM, SN, a1b, a1c, m4, SO, SP, a1d, m5, m6, SQ int32
	var SR, m7, SS, ST, SU, SV, SW, SX, a1e, a1f, a1g, SY, SZ, zw, zx, a1h int32
	var a1i, dk, a1j, a1k, gy, a1l, S0, a1m, S1, a1n, a1o, m8, zy, S2, S3, S4 int32
	var a1p, a1q, m9, S5, S6, a1r, na, S7, S8, nb, nc, S9, Ta, Tb, Tc, Td int32
	var Te, a1s, a1t, a1u, Tf, Tg, a1v, a1w, iX, Th, Es, a1x, a1y, s9, nd, Ti int32
	var Tj, a1z, ne, nf, Tk, Tl, ng, Tm, Tn, To, Tp, Tq, Tr, a1A, a1B, a1C int32
	var Ts, Tt, a1D, a1E, gz, Tu, a1F, Tv, a1G, Tw, a1H, a1I, iY, Tx, Ty, bJ int32
	var iZ, Tz, TA, TB, a8, nh, TC, TD, ni, bl, Et, TE, a1J, a1K, ay, TF int32
	var ta, TG, a1L, a1M, zz, TH, TI, gA, TJ, TK, a1N, a1O, a1P, a1Q, a1R, a1S int32
	var TL, a1T, a1U, TM, TN, TO, TP, a1V, a1W, a1X, TQ, a1Y, a1Z, a10, a11, TR int32
	var Eu, gB, TS, TT, a12, a13, a14, zA, tb, a15, a16, a17, a18, et, a19, tc int32
	var a2a, a2b, a2c, TU, a2d, a2e, TV, TW, zB, TX, TY, zC, a2f, a2g, gC, a2h int32
	var a2i, a2j, gD, a2k, TZ, a2l, T1, a2m, a2n, nj, T2, T3, Ev, nk, T4, T5 int32
	var T6, T7, a2o, a2p, a2q, Ew, T8, T9, Ua, Ub, Uc, Ud, Ue, Uf, Ug, Uh int32
	var az, bK, Ui, Uj, a2r, a2s, a2t, a2u, Uk, a2v, a2w, a2x, a2y, Ul, a2z, a2A int32
	var a2B, a2C, Um, a2D, a2E, a2F, a2G, Un, a2H, a2I, a2J, a2K, Uo, a2L, a2M, a2N int32
	var a2O, Ex, a2P, a2Q, a2R, a2S, bL, Up, Uq, a2T, a2U, a2V, Ur, Us, a2W, a2X int32
	var a2Y, Ut, Uu, a2Z, a20, a21, Uv, Uw, a22, a23, a24, Ux, Uy, a25, a26, a27 int32
	var Uz, UA, a28, a29, a3a, UB, UC, a3b, a3c, a3d, UD, UE, a3e, a3f, a3g, zD int32
	var td, a3h, a3i, a3j, a3k, eu, a3l, UF, UG, UH, UI, UJ, UK, UL, UM, a3m int32
	var a3n, a3o, UN, UO, zE, zF, a3p, a3q, dl, a3r, a3s, gE, a3t, UP, a3u, UQ int32
	var a3v, a3w, nl, zG, UR, US, UT, a3x, a3y, nm, UU, UV, a3z, nn, UW, UX int32
	var no, UY, UZ, U0, U1, U2, U3, a3A, a3B, a3C, U4, U5, a3D, a3E, ev, U6 int32
	var a3F, a3G, gF, U7, a3H, U8, a3I, U9, a3J, a3K, np, Va, Vb, a3L, a3M, nq int32
	var Vc, Vd, a3N, nr, Ve, Vf, ns, nt, Vg, Vh, Vi, Vj, Vk, Vl, a3O, a3P int32
	var a3Q, Vm, Vn, a3R, a3S, ew, Vo, Ey, a3T, a3U, gG, a3V, Vp, a3W, Vq, a3X int32
	var a3Y, nu, te, Vr, Vs, Ez, a3Z, a30, nv, Vt, Vu, a31, nw, tf, Vv, Vw int32
	var nx, Vx, Vy, Vz, VA, VB, VC, a32, a33, a34, VD, VE, EA, VF, a35, a36 int32
	var dm, a37, a38, gH, a39, VG, a4a, VH, a4b, a4c, ny, VI, VJ, VK, a4d, a4e int32
	var nz, VL, VM, a4f, nA, VN, VO, nB, VP, VQ, VR, VS, VT, VU, a4g, a4h int32
	var a4i, VV, VW, a4j, a4k, ex, VX, zH, a4l, a4m, tg, a4n, zI, nC, VY, VZ int32
	var a4o, nD, V0, V1, nE, nF, V2, V3, V4, V5, V6, V7, a4p, a4q, a4r, V8 int32
	var V9, EB, EC, a4s, a4t, ey, a4u, a4v, th, a4w, Wa, nG, Wb, Wc, a4x, nH int32
	var Wd, We, nI, Wf, Wg, Wh, Wi, Wj, Wk, a4y, a4z, a4A, Wl, Wm, cH, Wn int32
	var Wo, a4B, a4C, a4D, a4E, Wp, a4F, a4G, a4H, a4I, ED, a4J, a4K, a4L, a4M, ct int32
	var Wq, Wr, a4N, a4O, a4P, Ws, Wt, a4Q, a4R, a4S, Wu, Wv, a4T, a4U, a4V, Ww int32
	var Wx, a4W, a4X, a4Y, ti, Wy, a4Z, a40, a41, a42, ez, a43, Wz, WA, WB, WC int32
	var WD, WE, WF, WG, a44, a45, a46, WH, WI, tj, zJ, a47, a48, eA, a49, a5a int32
	var tk, nJ, WJ, WK, a5b, nK, zK, WL, WM, nL, WN, WO, WP, WQ, WR, WS int32
	var a5c, a5d, a5e, WT, WU, EE, WV, a5f, a5g, gI, a5h, WW, a5i, WX, a5j, a5k int32
	var i0, tl, WY, WZ, W0, bm, W1, W2, W3, ap, zL, W4, W5, O, ax, EF int32
	var EG, W6, a5l, a5m, B, zM, W7, a5n, a5o, zN, W8, W9, bY, Xa, Xb, Xc int32
	var a5p, a5q, a5r, Xd, Xe, a5s, a5t, a5u, Xf, Xg, a5v, a5w, a5x, Xh, Xi, a5y int32
	var a5z, a5A, Xj, Xk, a5B, a5C, a5D, Xl, Xm, a5E, a5F, a5G, Xn, Xo, a5H, a5I int32
	var a5J, Xp, Xq, a5K, a5L, a5M, a5N, a5O, a5P, Xr, a5Q, a5R, Xs, Xt, Xu, Xv int32
	var a5S, a5T, a5U, Xw, a5V, a5W, a5X, a5Y, Xx, Xy, a5Z, a50, a51, Xz, a52, a53 int32
	var a54, a55, XA, XB, a56, a57, a58, XC, a59, a6a, a6b, a6c, XD, XE, a6d, a6e int32
	var a6f, XF, a6g, a6h, a6i, a6j, XG, XH, a6k, a6l, a6m, XI, a6n, a6o, a6p, a6q int32
	var XJ, XK, a6r, a6s, a6t, XL, a6u, a6v, a6w, a6x, XM, XN, a6y, a6z, a6A, XO int32
	var a6B, a6C, a6D, a6E, XP, XQ, a6F, a6G, a6H, XR, a6I, a6J, a6K, a6L, XS, EH int32
	var gJ, tm, XT, XU, a6M, a6N, a6O, zO, tn, a6P, a6Q, a6R, a6S, eB, a6T, to int32
	var a6U, a6V, a6W, XV, a6X, a6Y, XW, XX, XY, XZ, a6Z, a60, cu, X0, a61, zP int32
	var tp, a62, a63, gK, a64, X1, a65, X2, a66, a67, i1, EI, X3, X4, a68, EJ int32
	var a69, i2, X5, tq, X6, X7, X8, X9, Ya, Yb, nM, Yc, Yd, Ye, Yf, a7a int32
	var a7b, a7c, EK, Yg, Yh, Yi, Yj, Yk, Yl, Ym, Yn, Yo, Yp, gL, aJ, Yq int32
	var Yr, a7d, a7e, a7f, a7g, Ys, a7h, a7i, a7j, a7k, Yt, a7l, a7m, a7n, a7o, Yu int32
	var a7p, a7q, a7r, a7s, Yv, a7t, a7u, a7v, a7w, Yw, a7x, a7y, a7z, a7A, a7B, a7C int32
	var a7D, a7E, a7F, a7G, a7H, a7I, bn, Yx, Yy, a7J, a7K, a7L, Yz, YA, a7M, a7N int32
	var a7O, YB, YC, a7P, a7Q, a7R, YD, YE, a7S, a7T, a7U, YF, YG, a7V, a7W, a7X int32
	var YH, YI, a7Y, a7Z, a70, YJ, YK, a71, a72, a73, YL, YM, a74, a75, a76, YN int32
	var YO, a77, a78, a79, zQ, tr, a8a, a8b, a8c, a8d, eC, a8e, YP, YQ, YR, YS int32
	var YT, YU, YV, YW, a8f, a8g, a8h, YX, YY, a8i, a8j, gM, YZ, Y0, a8k, a8l int32
	var ts, nN, Y1, Y2, a8m, nO, Y3, Y4, nP, nQ, Y5, Y6, Y7, Y8, Y9, Za int32
	var a8n, a8o, a8p, Zb, Zc, a8q, a8r, i3, Zd, a8s, a8t, nR, Ze, Zf, a8u, i4 int32
	var Zg, nS, Zh, Zi, Zj, Zk, Zl, Zm, Zn, Zo, Zp, Zq, Zr, a8v, a8w, a8x int32
	var Zs, Zt, cI, Zu, Zv, a8y, a8z, a8A, a8B, EL, a8C, a8D, a8E, a8F, cv, Zw int32
	var Zx, a8G, a8H, a8I, Zy, Zz, a8J, a8K, a8L, ZA, ZB, a8M, a8N, a8O, ZC, ZD int32
	var a8P, a8Q, a8R, zR, tt, a8S, a8T, a8U, a8V, eD, a8W, ZE, ZF, ZG, ZH, ZI int32
	var ZJ, ZK, ZL, a8X, a8Y, a8Z, ZM, ZN, ZO, cJ, a80, a81, a82, a83, a84, a85 int32
	var a86, a87, cw, ZP, ZQ, a88, a89, a9a, ZR, ZS, a9b, a9c, a9d, ZT, ZU, a9e int32
	var a9f, a9g, ZV, ZW, a9h, a9i, a9j, tu, ZX, a9k, a9l, a9m, a9n, eE, a9o, ZY int32
	var ZZ, Z0, Z1, Z2, Z3, Z4, Z5, a9p, a9q, a9r, Z6, Z7, Z8, a9s, a9t, tv int32
	var a9u, a9v, nT, Z9, aaa, aab, aac, a9w, a9x, a9y, aad, aae, cx, aaf, a9z, a9A int32
	var a9B, a9C, aag, a9D, a9E, a9F, a9G, EM, a9H, a9I, a9J, a9K, cn, aah, aai, a9L int32
	var a9M, a9N, aaj, aak, a9O, a9P, a9Q, aal, aam, a9R, a9S, a9T, aan, aao, a9U, a9V int32
	var a9W, aap, aaq, a9X, a9Y, a9Z, zS, tw, a90, a91, a92, a93, eF, a94, aar, aas int32
	var aat, aau, aav, aaw, aax, aay, a95, a96, a97, aaz, aaA, aaB, a98, a99, tx, baa int32
	var bab, nU, aaC, aaD, aaE, aaF, bac, bad, bae, aaG, aaH, EN, baf, bag, dn, bah int32
	var bai, baj, bak, aaI, nV, aaJ, aaK, aaL, bal, bam, gN, ban, bao, nW, bap, nX int32
	var aaM, aaN, nY, aaO, aaP, aaQ, aaR, aaS, aaT, baq, bar, bas, aaU, aaV, aaW, zT int32
	var bat, aaX, bau, bav, ah, zU, eG, aaY, aaZ, aa0, baw, bax, bay, aa1, aa2, baz int32
	var baA, baB, EO, ty, baC, baD, baE, baF, gO, baG, tz, i5, EP, EQ, ER, aa3 int32
	var aa4, aa5, baH, baI, baJ, aa6, baK, baL, aa7, aa8, nZ, aa9, aba, zV, do, abb int32
	var abc, baM, baN, baO, abd, abe, baP, baQ, baR, abf, abg, baS, baT, baU, ES, tA int32
	var baV, baW, baX, baY, gP, baZ, tB, i6, abh, abi, ba0, ba1, ba2, abj, ba3, ba4 int32
	var abk, abl, n0, abm, abn, zW, dp, abo, abp, ba5, ba6, ba7, abq, abr, ba8, ba9 int32
	var bba, abs, abt, bbb, bbc, bbd, ET, tC, bbe, bbf, bbg, bbh, gQ, bbi, tD, i7 int32
	var abu, abv, bbj, bbk, bbl, abw, bbm, bbn, abx, aby, n1, abz, abA, EU, cK, abB int32
	var bbo, bbp, bbq, abC, bbr, bbs, bbt, tE, bbu, abD, bbv, bbw, bbx, i8, bby, tF int32
	var abE, bbz, bbA, i9, abF, abG, bbB, bbC, bbD, abH, bbE, bbF, abI, abJ, n2, abK int32
	var abL, EV, gR, abM, abN, bbG, bbH, bbI, zX, tG, bbJ, bbK, bbL, bbM, eH, bbN int32
	var tH, bbO, bbP, bbQ, abO, bbR, bbS, abP, abQ, abR, abS, abT, bbT, bbU, abU, bbV int32
	var ja, bbW, abV, abW, bbX, bbY, bbZ, abX, abY, abZ, ab0, ab1, bo, ab2, bb0, bb1 int32
	var bb2, bb3, ab3, bb4, bb5, bb6, bb7, ab4, bb8, bb9, bca, bcb, ab5, bcc, bcd, bce int32
	var bcf, ab6, bcg, bch, bci, bcj, ab7, bck, bcl, bcm, bcn, ab8, bco, bcp, bcq, bcr int32
	var ab9, bcs, bct, bcu, bcv, EW, bcw, bcx, bcy, bcz, bc, aca, acb, bcA, bcB, bcC int32
	var acc, acd, bcD, bcE, bcF, ace, acf, bcG, bcH, bcI, acg, ach, bcJ, bcK, bcL, aci int32
	var acj, bcM, bcN, bcO, ack, acl, bcP, bcQ, bcR, acm, acn, bcS, bcT, bcU, aco, acp int32
	var bcV, bcW, bcX, acq, acr, bcY, bcZ, bc0, acs, act, bc1, bc2, bc3, zY, tI, bc4 int32
	var bc5, bc6, bc7, eI, bc8, acu, acv, acw, acx, acy, acz, acA, acB, bc9, bda, bdb int32
	var acC, acD, acE, acF, zZ, bdc, acG, bdd, bde, ai, gS, acH, bdf, bdg, bdh, bdi int32
	var bdj, bdk, acI, bdl, bdm, acJ, acK, acL, dq, acM, acN, bdn, bdo, bdp, acO, bdq int32
	var bdr, bds, acP, bdt, bdu, bdv, tJ, EX, bdw, bdx, bdy, bdz, eJ, bdA, tK, bdB int32
	var bdC, bdD, acQ, bdE, bdF, acR, acS, acT, acU, dr, acV, acW, acX, bdG, bdH, bdI int32
	var acY, acZ, bdJ, bdK, bdL, ac0, ac1, bdM, bdN, bdO, z0, tL, bdP, bdQ, bdR, bdS int32
	var eK, bdT, tM, bdU, bdV, bdW, ac2, bdX, bdY, ac3, ac4, tN, ac5, ac6, gT, ac7 int32
	var ac8, bdZ, bd0, bd1, tO, EY, bd2, bd3, bd4, bd5, eL, bd6, tP, bd7, bd8, bd9 int32
	var ac9, bea, beb, ada, adb, adc, add, ade, bec, bed, bee, cy, adf, bef, tQ, EZ int32
	var beg, beh, gU, bei, adg, bej, adh, bek, bel, jb, tR, adi, adj, bem, E0, ben int32
	var jc, adk, tS, adl, adm, adn, ado, adp, n3, adq, adr, ads, adt, beo, bep, beq int32
	var adu, adv, adw, adx, ady, adz, adA, ber, bes, ds, bet, beu, gV, E1, bev, bew int32
	var tT, E2, bex, bey, n4, adB, adC, n5, adD, adE, adF, adG, n6, adH, adI, adJ int32
	var adK, adL, adM, bez, beA, beB, n7, adN, adO, beC, beD, jd, adP, beE, beF, je int32
	var beG, beH, tU, beI, beJ, n8, adQ, adR, n9, adS, adT, adU, adV, oa, ob, adW int32
	var adX, adY, adZ, ad0, ad1, beK, beL, beM, ad2, ad3, E3, beN, beO, eM, beP, beQ int32
	var jf, beR, beS, tV, beT, beU, oc, ad4, ad5, od, tW, ad6, ad7, ad8, ad9, oe int32
	var aea, aeb, aec, aed, aee, aef, beV, beW, beX, of, aeg, aeh, beY, beZ, eN, be0 int32
	var be1, gW, E4, be2, be3, tX, aei, E5, be4, be5, og, aej, aek, oh, tY, ael int32
	var aem, aen, aeo, oi, aep, aeq, oj, aer, aes, aet, aeu, aev, aew, be6, be7, be8 int32
	var aex, aey, aez, be9, bfa, eO, bfb, bfc, jg, bfd, bfe, tZ, bff, bfg, ok, aeA int32
	var aeB, ol, t0, aeC, aeD, aeE, aeF, om, E6, aeG, aeH, aeI, aeJ, aeK, aeL, bfh int32
	var bfi, bfj, on, aeM, aeN, bfk, bfl, jh, bfm, bfn, gX, E7, bfo, bfp, t1, aeO int32
	var bfq, bfr, oo, aeP, aeQ, aeR, op, aeS, aeT, aeU, aeV, oq, aeW, aeX, aeY, aeZ int32
	var ae0, ae1, ae2, bfs, bft, bfu, ae3, ae4, ae5, bfv, bfw, dt, bfx, bfy, gY, E8 int32
	var bfz, bfA, t2, E9, bfB, bfC, or, ae6, ae7, os, ae8, ae9, afa, afb, ot, afc int32
	var afd, afe, aff, afg, afh, bfD, bfE, bfF, ou, afi, afj, Fa, Fb, bfG, afk, bfH int32
	var C, z1, gZ, afl, bfI, bfJ, bfK, bfL, bfM, bfN, afm, bfO, bfP, afn, afo, afp int32
	var du, ji, afq, bfQ, bfR, bfS, afr, bfT, bfU, bfV, afs, bfW, bfX, bfY, t3, Fc int32
	var bfZ, bf0, bf1, bf2, eP, bf3, t4, bf4, bf5, bf6, aft, bf7, bf8, afu, ov, afv int32
	var afw, dv, jj, afx, bf9, bga, bgb, afy, bgc, bgd, bge, afz, bgf, bgg, bgh, t5 int32
	var Fd, bgi, bgj, bgk, bgl, eQ, bgm, t6, bgn, bgo, bgp, afA, bgq, bgr, afB, ow int32
	var afC, afD, cL, afE, afF, bgs, bgt, bgu, afG, afH, bgv, bgw, bgx, afI, afJ, bgy int32
	var bgz, bgA, Fe, t7, bgB, bgC, bgD, bgE, jk, bgF, t8, bgG, bgH, jl, afK, afL int32
	var jm, bgI, bgJ, bgK, afM, bgL, bgM, afN, ox, afO, afP, dw, jn, afQ, bgN, bgO int32
	var bgP, afR, bgQ, bgR, bgS, afS, bgT, bgU, bgV, t9, bgW, afT, bgX, bgY, bgZ, jo int32
	var bg0, ua, bg1, bg2, jp, afU, afV, Ff, bg3, bg4, bg5, afW, bg6, bg7, afX, oy int32
	var afY, afZ, dx, jq, af0, bg8, bg9, bha, af1, bhb, bhc, bhd, af2, bhe, bhf, bhg int32
	var ub, bhh, af3, bhi, bhj, bhk, jr, bhl, uc, bhm, bhn, js, af4, af5, jt, bho int32
	var bhp, bhq, af6, bhr, bhs, af7, oz, af8, af9, dy, aga, agb, bht, bhu, bhv, agc int32
	var agd, bhw, bhx, bhy, age, agf, bhz, bhA, bhB, Fg, ud, bhC, bhD, bhE, bhF, ju int32
	var bhG, ue, bhH, bhI, jv, agg, agh, jw, bhJ, bhK, bhL, agi, bhM, bhN, agj, oA int32
	var agk, agl, g0, jx, agm, bhO, bhP, bhQ, uf, Fh, bhR, bhS, bhT, bhU, eR, bhV int32
	var ug, bhW, bhX, bhY, agn, bhZ, bh0, ago, oB, agp, agq, agr, bh1, bh2, ags, bh3 int32
	var dz, bh4, bh5, bh6, g1, bh7, agt, bh8, agu, bh9, bia, oC, oD, agv, agw, agx int32
	var oE, agy, agz, agA, bib, bic, bid, agB, agC, agD, agE, agF, agG, bp, bie, bif int32
	var g2, Fi, big, bih, jy, agH, bii, bij, uh, oF, bik, bil, oG, agI, agJ, oH int32
	var agK, agL, agM, agN, oI, oJ, agO, agP, agQ, agR, agS, agT, bim, bin, bio, oK int32
	var agU, agV, bip, biq, jz, agW, bir, bis, jA, agX, bit, biu, ui, biv, biw, oL int32
	var agY, agZ, oM, uj, ag0, ag1, ag2, ag3, oN, ag4, ag5, ag6, ag7, ag8, Fj, ag9 int32
	var aha, ahb, ahc, ahd, ahe, bix, biy, biz, oO, ahf, ahg, biA, biB, g3, Fk, biC int32
	var biD, jB, oP, biE, biF, uk, oQ, biG, biH, oR, ahh, ahi, oS, ahj, ahk, ahl int32
	var ahm, oT, oU, ahn, aho, ahp, ahq, ahr, ahs, biI, biJ, biK, oV, aht, ahu, biL int32
	var biM, g4, ahv, biN, biO, jC, ul, biP, biQ, um, biR, biS, oW, ahw, ahx, oX int32
	var un, ahy, ahz, ahA, ahB, oY, uo, ahC, ahD, ahE, ahF, ahG, ahH, ahI, ahJ, ahK int32
	var ahL, ahM, ahN, ahO, biT, biU, biV, oZ, ahP, ahQ, Fl, biW, biX, dA, biY, biZ int32
	var bi0, bi1, ahR, ahS, ahT, ahU, ahV, ahW, bi2, bi3, o0, bi4, bi5, o1, bi6, o2 int32
	var ahX, ahY, ahZ, o3, ah0, ah1, ah2, ah3, ah4, ah5, bi7, bi8, bi9, ah6, ah7, z2 int32
	var ah8, z3, bja, ah9, bjb, bjc, ac, eS, aia, aib, bjd, bje, bjf, aic, aid, bjg int32
	var bjh, bji, up, bjj, bjk, bjl, bjm, g5, bjn, uq, jD, o4, aie, aif, bjo, bjp int32
	var bjq, aig, bjr, bjs, aih, aii, ur, aij, aik, dB, ail, aim, ain, bjt, bju, bjv int32
	var aio, aip, bjw, bjx, bjy, aiq, air, bjz, bjA, bjB, us, bjC, bjD, bjE, bjF, g6 int32
	var bjG, ut, jE, o5, ais, ait, bjH, bjI, bjJ, aiu, bjK, bjL, aiv, aiw, uu, aix int32
	var aiy, g7, aiz, aiA, bjM, bjN, bjO, uv, Fm, bjP, bjQ, bjR, bjS, eT, bjT, uw int32
	var bjU, bjV, bjW, aiB, bjX, bjY, aiC, aiD, ux, aiE, aiF, g8, aiG, aiH, bjZ, bj0 int32
	var bj1, uy, Fn, bj2, bj3, bj4, bj5, eU, bj6, uz, bj7, bj8, bj9, aiI, bka, bkb int32
	var aiJ, aiK, uA, aiL, aiM, eV, aiN, aiO, bkc, bkd, bke, aiP, bkf, bkg, bkh, uB int32
	var Fo, bki, bkj, bkk, bkl, eW, bkm, uC, bkn, bko, bkp, aiQ, bkq, bkr, aiR, aiS int32
	var uD, aiT, aiU, aiV, bks, bkt, bku, jF, aiW, bkv, aiX, aiY, bkw, bkx, bky, uE int32
	var aiZ, ai0, ai1, ai2, ai3, ai4, bkz, bkA, o6, ai5, ai6, bkB, ai7, bkC, jG, ai8 int32
	var o7, ai9, aja, ajb, ajc, ajd, aje, bkD, bkE, bkF, o8, ajf, ajg, ajh, bkG, bkH int32
	var jH, bkI, bkJ, o9, pa, pb, aji, ajj, ajk, ajl, g9, bq, ajm, ajn, ajo, Fp int32
	var cM, pc, ajp, ajq, ha, pd, ajr, ajs, bkK, ar, uF, ajt, bkL, bkM, aju, ajv int32
	var Fq, eX, ajw, bkN, bkO, bkP, ajx, bkQ, bkR, bkS, uG, Fr, bkT, bkU, bkV, bkW int32
	var eY, bkX, uH, bkY, bkZ, bk0, ajy, bk1, bk2, ajz, Fs, ajA, ajB, Ft, hb, ajC int32
	var bk3, bk4, bk5, uI, Fu, bk6, bk7, bk8, bk9, eZ, bla, uJ, blb, blc, bld, ajD int32
	var ble, blf, ajE, ajF, ajG, Fv, e0, ajH, blg, blh, bli, ajI, blj, blk, bll, uK int32
	var Fw, blm, bln, blo, blp, e1, blq, uL, blr, bls, blt, ajJ, blu, blv, ajK, Fx int32
	var ajL, ajM, Fy, hc, ajN, blw, blx, bly, uM, Fz, blz, blA, blB, blC, e2, blD int32
	var uN, blE, blF, blG, ajO, blH, blI, ajP, ajQ, ajR, FA, hd, ajS, blJ, blK, blL int32
	var uO, FB, blM, blN, blO, blP, e3, blQ, uP, blR, blS, blT, ajT, blU, blV, ajU int32
	var FC, ajV, ajW, FD, he, ajX, blW, blX, blY, uQ, FE, blZ, bl0, bl1, bl2, e4 int32
	var bl3, uR, bl4, bl5, bl6, ajY, bl7, bl8, ajZ, aj0, aj1, FF, hf, aj2, bl9, bma int32
	var bmb, uS, FG, bmc, bmd, bme, bmf, e5, bmg, uT, bmh, bmi, bmj, aj3, bmk, bml int32
	var aj4, FH, aj5, aj6, aj7, bmm, bmn, jI, bmo, aj8, bmp, bmq, bmr, FI, aj9, aka int32
	var akb, akc, akd, ake, akf, akg, FJ, dC, akh, bms, bmt, bmu, aki, bmv, bmw, bmx int32
	var akj, bmy, bmz, bmA, uU, FK, bmB, bmC, bmD, bmE, hg, bmF, uV, akk, bmG, bmH int32
	var bmI, pe, akl, akm, FL, bmJ, bmK, jJ, bmL, bmM, pf, pg, ph, uW, akn, ako int32
	var akp, akq, br, jK, akr, aks, akt, aA, pi, aku, akv, jL, aP, FM, FN, akw int32
	var bmN, bmO, an, z4, bmP, bmQ, z5, akx, aky, FO, hh, akz, bmR, bmS, bmT, uX int32
	var FP, bmU, bmV, bmW, bmX, e6, bmY, uY, bmZ, bm0, bm1, akA, bm2, bm3, akB, akC int32
	var akD, z6, dD, akE, bm4, bm5, bm6, akF, bm7, bm8, bm9, akG, bna, bnb, bnc, uZ int32
	var bnd, akH, bne, bnf, bng, hi, bnh, u0, jM, akI, akJ, akK, bni, bnj, bnk, akL int32
	var bnl, bnm, akM, akN, akO, bnn, bno, cz, z7, bnp, bnq, hj, bnr, akP, bns, akQ int32
	var bnt, bnu, jN, akR, akS, z8, bnv, bnw, hk, akT, akU, bnx, akV, bny, akW, bnz int32
	var bnA, FQ, akX, akY, bnB, bnC, pj, akZ, bnD, FR, ak0, bnE, jO, ak1, bnF, pk int32
	var ak2, ak3, ak4, ak5, FS, ak6, ak7, ak8, ak9, bnG, u1, ala, bnH, alb, u2, alc int32
	var ald, FT, ale, alf, alg, alh, ali, alj, jP, alk, all, alm, aln, bnI, bnJ, bnK int32
	var alo, bnL, bnM, alp, z9, alq, alr, bnN, bnO, jQ, Aa, bnP, als, bnQ, bnR, bnS int32
	var Ab, alt, alu, alv, alw, alx, aly, alz, alA, alB, e7, alC, bnT, bnU, bnV, alD int32
	var bnW, bnX, bnY, u3, FU, bnZ, bn0, bn1, bn2, hl, bn3, u4, alE, alF, bn4, bn5 int32
	var bn6, pl, alG, alH, cN, alI, bn7, bn8, bn9, alJ, boa, bob, boc, alK, bod, boe int32
	var bof, u5, alL, bog, boh, boi, boj, hm, jR, bok, u6, alM, alN, bol, bom, bon int32
	var alO, alP, alQ, alR, alS, alT, alU, alV, boo, bop, jS, boq, bor, pm, alW, pn int32
	var po, alX, alY, alZ, al0, Ac, bM, FV, al1, al2, al3, FW, aK, u7, al4, al5 int32
	var a4, u8, al6, al7, al8, al9, ama, amb, amc, amd, bos, as, u9, bot, bou, Ad int32
	var ame, amf, e8, amg, bov, bow, box, amh, boy, boz, boA, boB, boC, boD, ami, boE int32
	var boF, amj, amk, aml, dE, amm, boG, boH, boI, amn, boJ, boK, boL, amo, boM, boN int32
	var boO, va, boP, amp, boQ, boR, boS, hn, boT, vb, jT, vc, amq, amr, boU, boV int32
	var boW, ams, boX, boY, amt, amu, FX, amv, amw, boZ, bo0, dF, amx, bo1, bo2, vd int32
	var bo3, amy, bo4, amz, bo5, bo6, cA, FY, amA, amB, Ae, bo7, bo8, ho, bo9, amC int32
	var bpa, amD, bpb, bpc, hp, amE, amF, bpd, bpe, pp, amG, bpf, FZ, amH, bpg, jU int32
	var amI, bph, amJ, amK, amL, amM, amN, amO, amP, amQ, F0, bpi, jV, amR, ve, amS int32
	var F1, amT, amU, amV, amW, amX, amY, amZ, F2, F3, F4, am0, jW, am1, am2, am3 int32
	var am4, bpj, bpk, bpl, am5, bpm, bpn, am6, am7, F5, am8, am9, bpo, bpp, jX, bpq int32
	var ana, anb, bpr, bps, bpt, F6, anc, and, ane, anf, ang, anh, ani, anj, Af, bpu int32
	var bpv, pq, bpw, pr, ps, ank, anl, Ag, bN, anm, ann, ano, anp, bO, vf, anq int32
	var anr, b7, F7, F8, ans, bpx, bpy, ak, ant, anu, anv, anw, anx, F9, anz, bpz int32
	var bpA, anA, anB, Ah, e9, anC, bpB, bpC, bpD, anD, bpE, bpF, bpG, bpH, bpI, bpJ int32
	var anE, bpK, bpL, anF, anG, anH, bpM, bpN, hq, bpO, anI, bpP, anJ, bpQ, bpR, pt int32
	var anK, anL, jY, anM, anN, bpS, bpT, bpU, anO, bpV, bpW, anP, anQ, anR, bpX, bpY int32
	var anS, anT, anU, bpZ, bp0, anV, Ga, hr, anW, bp1, bp2, bp3, vg, Gb, bp4, bp5 int32
	var bp6, bp7, fa, bp8, vh, bp9, bqa, bqb, anX, bqc, bqd, anY, anZ, an0, an1, hs int32
	var an2, an3, bqe, bqf, bqg, Ai, vi, bqh, bqi, bqj, bqk, fb, bql, vj, bqm, bqn int32
	var bqo, an4, bqp, bqq, an5, an6, an7, an8, fc, vk, an9, bqr, bqs, bqt, aoa, bqu int32
	var bqv, bqw, vl, Gc, bqx, bqy, bqz, bqA, fd, bqB, vm, bqC, bqD, bqE, aob, bqF int32
	var bqG, aoc, aod, aoe, aof, ht, aog, aoh, bqH, bqI, bqJ, Aj, vn, bqK, bqL, bqM int32
	var bqN, fe, bqO, vo, bqP, bqQ, bqR, aoi, bqS, bqT, aoj, aok, aol, aom, bqU, bqV int32
	var jZ, bqW, aon, bqX, bqY, bqZ, aoo, aop, aoq, aor, aos, aot, aou, aov, bq0, bq1 int32
	var pu, bq2, pv, j0, aow, aox, Ak, bs, Gd, aoy, aoz, aoA, aL, pw, aoB, aoC int32
	var Al, a3, vp, Ge, aoD, bq3, bq4, P, bq5, bq6, aoE, aoF, ff, aoG, bq7, bq8 int32
	var bq9, aoH, bra, brb, brc, brd, bre, brf, aoI, brg, brh, aoJ, aoK, aoL, bri, brj int32
	var hu, brk, aoM, brl, aoN, brm, brn, px, aoO, aoP, aoQ, j1, aoR, aoS, vq, bro int32
	var brp, brq, aoT, brr, brs, aoU, aoV, aoW, brt, bru, aoX, aoY, aoZ, brv, brw, ao0 int32
	var Gf, hv, ao1, ao2, brx, bry, brz, vr, Gg, brA, brB, brC, brD, fg, brE, vs int32
	var brF, brG, brH, ao3, brI, brJ, ao4, ao5, ao6, ao7, hw, vt, ao8, brK, brL, brM int32
	var vu, Gh, brN, brO, brP, brQ, fh, brR, vv, brS, brT, brU, ao9, brV, brW, apa int32
	var Am, apb, apc, fi, vw, apd, brX, brY, brZ, ape, br0, br1, br2, vx, Gi, br3 int32
	var br4, br5, br6, fj, br7, vy, br8, br9, bsa, apf, bsb, bsc, apg, An, aph, api int32
	var hx, vz, apj, bsd, bse, bsf, vA, Gj, bsg, bsh, bsi, bsj, fk, bsk, vB, bsl int32
	var bsm, bsn, apk, bso, bsp, apl, Ao, apm, apn, bsq, bsr, j2, bss, apo, bst, bsu int32
	var bsv, Ap, app, apq, apr, aps, apt, apu, apv, apw, bsw, bsx, py, bsy, bP, j3 int32
	var apx, apy, apz, cO, pz, apA, apB, hy, Gk, Gl, apC, apD, bsz, aB, bsA, bsB int32
	var apE, apF, bsC, bsD, apG, apH, apI, bsE, bsF, apJ, apK, bsG, bsH, apL, apM, apN int32
	var bsI, bsJ, apO, apP, bsK, bsL, apQ, apR, apS, bsM, bsN, apT, apU, bsO, bsP, bsQ int32
	var Aq, bsR, bsS, apV, Gm, hz, apW, bsT, bsU, bsV, vC, Gn, bsW, bsX, bsY, bsZ int32
	var fl, bs0, vD, bs1, bs2, bs3, apX, bs4, bs5, apY, apZ, ap0, bs6, bs7, j4, bs8 int32
	var ap1, bs9, bta, btb, Go, ap2, ap3, ap4, ap5, ap6, ap7, ap8, ap9, btc, aqa, bt int32
	var aqb, am, pA, aqc, aqd, aq, vE, Gp, aqe, btd, bte, y, btf, btg, aqf, aqg int32
	var co, Gq, Gr, Gs, Gt, aqh, aqi, bth, bti, btj, aqj, btk, btl, btm, aqk, btn int32
	var bto, btp, aql, btq, btr, bts, aqm, btt, btu, btv, aqn, btw, btx, bty, btz, btA int32
	var btB, aqo, btC, btD, aqp, aqq, aqr, btE, btF, btG, aqs, btH, btI, btJ, btK, aqt int32
	var aqu, btL, btM, aqv, aqw, aqx, btN, btO, aqy, aqz, btP, btQ, aqA, aqB, aqC, btR int32
	var btS, aqD, Gu, hA, aqE, btT, btU, btV, vF, Gv, btW, btX, btY, btZ, fm, bt0 int32
	var vG, bt1, bt2, bt3, aqF, bt4, bt5, aqG, Gw, aqH, aqI, dG, aqJ, aqK, bt6, bt7 int32
	var bt8, aqL, bt9, bua, bub, aqM, buc, bud, bue, vH, buf, aqN, bug, buh, bui, hB int32
	var buj, vI, j5, aqO, aqP, buk, bul, bum, aqQ, bun, buo, aqR, Gx, aqS, aqT, dH int32
	var aqU, aqV, bup, buq, bur, aqW, bus, but, buu, aqX, buv, buw, bux, vJ, buy, aqY int32
	var buz, buA, buB, hC, buC, vK, j6, aqZ, aq0, buD, buE, buF, aq1, buG, buH, aq2 int32
	var Gy, aq3, aq4, hD, aq5, aq6, aq7, buI, buJ, buK, Ar, vL, buL, buM, buN, buO int32
	var j7, buP, vM, buQ, buR, j8, aq8, aq9, As, buS, buT, buU, ara, buV, buW, arb int32
	var Gz, arc, ard, fn, At, are, buX, buY, buZ, arf, bu0, bu1, bu2, vN, bu3, arg int32
	var bu4, bu5, bu6, hE, bu7, vO, j9, GA, arh, ari, bu8, bu9, bva, arj, bvb, bvc int32
	var ark, GB, arl, arm, fo, Au, arn, bvd, bve, bvf, aro, bvg, bvh, bvi, vP, bvj int32
	var arp, bvk, bvl, bvm, hF, bvn, vQ, ka, GC, arq, arr, bvo, bvp, bvq, ars, bvr int32
	var bvs, art, GD, aru, arv, fp, vR, arw, bvt, bvu, bvv, arx, bvw, bvx, bvy, vS int32
	var bvz, ary, bvA, bvB, bvC, kb, bvD, vT, bvE, bvF, kc, arz, arA, bvG, bvH, bvI int32
	var arB, bvJ, bvK, arC, GE, arD, arE, GF, bvL, bvM, cP, bvN, GG, bvO, bvP, kd int32
	var bvQ, bvR, GH, arF, arG, arH, bvS, hG, arI, vU, GI, arJ, arK, arL, arM, arN int32
	var arO, arP, arQ, pB, arR, arS, arT, arU, bvT, bvU, bvV, GJ, arV, arW, arX, arY int32
	var arZ, ar0, ar1, ar2, ar3, ar4, bvW, ar5, bu, ar6, al, pC, ar7, ar8, ao, pD int32
	var pE, GK, ar9, bvX, bvY, z, asa, bvZ, bv0, asb, asc, hH, asd, bv1, bv2, bv3 int32
	var bv4, bv5, bv6, ase, bv7, bv8, asf, asg, ash, ag, vV, asi, bv9, bwa, bwb, asj int32
	var bwc, bwd, bwe, ask, bwf, bwg, bwh, asl, bwi, bwj, bwk, asm, bwl, bwm, bwn, asn int32
	var bwo, bwp, bwq, aso, bwr, bws, bwt, asp, bwu, bwv, bww, asq, bwx, bwy, bwz, asr int32
	var bwA, bwB, bwC, ass, bwD, bwE, bwF, ast, bwG, bwH, bwI, GL, asu, bwJ, bwK, bwL int32
	var pF, asv, bwM, bwN, bwO, asw, asx, pG, asy, bwP, bwQ, bwR, asz, asA, pH, asB int32
	var bwS, bwT, bwU, asC, asD, pI, asE, bwV, bwW, bwX, asF, asG, asH, bwY, bwZ, pJ int32
	var asI, bw0, bw1, bw2, asJ, asK, asL, bw3, bw4, pK, asM, bw5, bw6, bw7, asN, asO int32
	var asP, bw8, bw9, pL, asQ, bxa, bxb, bxc, asR, asS, pM, asT, bxd, bxe, bxf, asU int32
	var asV, pN, asW, bxg, bxh, bxi, asX, asY, pO, bxj, bxk, bxl, asZ, as0, as1, bxm int32
	var bxn, pP, bxo, bxp, bxq, as2, as3, as4, bxr, bxs, pQ, bxt, bxu, bxv, as5, as6 int32
	var as7, bxw, bxx, pR, bxy, bxz, bxA, as8, as9, bxB, bxC, bxD, ata, bxE, bxF, atb int32
	var atc, atd, ate, bxG, bxH, atf, bxI, bxJ, atg, hI, bxK, ath, bxL, ati, bxM, bxN int32
	var ke, atj, atk, atl, GM, kf, GN, bxO, bxP, GO, bxQ, bxR, GP, vW, bxS, bxT int32
	var atm, atn, ato, GQ, fq, bxU, bxV, bxW, pS, bxX, bxY, bxZ, bx0, GR, bx1, bx2 int32
	var atp, bx3, Av, atq, bx4, atr, Aw, bx5, bx6, pT, bx7, GS, ats, att, atu, bx8 int32
	var bx9, bya, byb, GT, atv, atw, atx, aty, Ax, byc, GU, byd, Ay, atz, atA, atB int32
	var atC, hJ, Az, bye, atD, byf, atE, atF, byg, byh, atG, atH, atI, byi, byj, atJ int32
	var AA, byk, byl, hK, bym, atK, byn, atL, byo, byp, hL, atM, atN, atO, byq, byr int32
	var atP, bys, byt, atQ, pU, byu, byv, hM, byw, atR, byx, atS, byy, byz, GV, atT int32
	var atU, byA, kg, atV, atW, GW, atX, atY, atZ, at0, at1, byB, byC, byD, at2, byE int32
	var byF, at3, AB, at4, at5, dI, at6, byG, byH, byI, at7, byJ, byK, byL, at8, byM int32
	var byN, byO, vX, byP, at9, byQ, byR, byS, hN, byT, vY, kh, aua, aub, byU, byV int32
	var byW, auc, byX, byY, aud, aue, GX, auf, aug, dJ, auh, byZ, by0, by1, aui, by2 int32
	var by3, by4, auj, by5, by6, by7, vZ, by8, auk, by9, bza, bzb, hO, bzc, v0, ki int32
	var aul, aum, bzd, bze, bzf, aun, bzg, bzh, auo, aup, GY, auq, aur, dK, aus, bzi int32
	var bzj, bzk, aut, bzl, bzm, bzn, auu, bzo, bzp, bzq, v1, GZ, bzr, bzs, bzt, bzu int32
	var dL, bzv, bzw, G2, auv, v2, bzx, bzy, bzz, auw, bzA, bzB, aux, auy, AC, AD int32
	var AE, auz, auA, auB, fr, auC, bzC, bzD, bzE, auD, bzF, bzG, bzH, v3, G4, bzI int32
	var bzJ, bzK, bzL, fs, bzM, v4, bzN, bzO, bzP, auE, bzQ, bzR, auF, auG, Ha, auH int32
	var auI, bzS, bzT, kj, v5, bzU, auJ, bzV, bzW, bzX, auK, auL, auM, auN, auO, auP int32
	var auQ, auR, auS, Z, cQ, auT, bzY, bzZ, bz0, auU, bz1, bz2, bz3, auV, bz4, bz5 int32
	var bz6, auW, bz7, bz8, bz9, v6, Hb, bAa, bAb, bAc, bAd, hP, bAe, v7, auX, auY int32
	var bAf, bAg, bAh, pV, auZ, au0, Hc, bAi, bAj, dM, bAk, bAl, bAm, bAn, au1, au2 int32
	var au3, au4, au5, au6, bAo, bAp, kk, bAq, bAr, pW, Hd, bAs, pX, au7, au8, au9 int32
	var pY, pZ, ava, avb, avc, avd, ave, avf, bAt, bAu, bAv, v8, avg, avh, avi, bAw int32
	var bAx, kl, bAy, bAz, p0, He, bAA, p1, avj, avk, avl, p2, p3, avm, avn, avo int32
	var avp, avq, avr, bAB, bAC, bAD, Hf, avs, avt, AF, Hg, AG, bAE, avu, bAF, bAG int32
	var a9, dN, Hh, avv, bAH, bAI, bAJ, avw, bAK, bAL, bAM, avx, bAN, bAO, bAP, v9 int32
	var bAQ, avy, bAR, bAS, bAT, hQ, bAU, wa, km, wb, avz, avA, bAV, bAW, bAX, avB int32
	var bAY, bAZ, avC, avD, wc, avE, avF, hR, avG, bA0, bA1, bA2, wd, Hi, bA3, bA4 int32
	var bA5, bA6, ft, bA7, we, bA8, bA9, bBa, avH, bBb, bBc, avI, avJ, AH, avK, avL int32
	var avM, bBd, bBe, bBf, kn, avN, avO, avP, bBg, avQ, bBh, bBi, bBj, wf, avR, avS int32
	var avT, avU, avV, AI, bBk, avW, bBl, bBm, ba, avX, dO, avY, avZ, bBn, bBo, bBp int32
	var av0, bBq, bBr, bBs, av1, bBt, bBu, bBv, wg, bBw, av2, bBx, bBy, bBz, hS, bBA int32
	var wh, ko, p4, av3, av4, bBB, bBC, bBD, av5, bBE, bBF, av6, av7, AJ, av8, av9 int32
	var awa, hT, awb, bBG, bBH, bBI, wi, Hj, bBJ, bBK, bBL, bBM, fu, bBN, wj, bBO int32
	var bBP, bBQ, awc, bBR, bBS, awd, awe, wk, awf, awg, awh, bBT, bBU, bBV, kp, bBW int32
	var awi, awj, bBX, bBY, bBZ, wl, awk, awl, awm, awn, awo, awp, b8, bB0, bB1, bB2 int32
	var bB3, bB4, bB5, bB6, bB7, bB8, bB9, bCa, bCb, bCc, bCd, bCe, bCf, bCg, bCh, bCi int32
	var bCj, b9, awq, bCk, bCl, bCm, awr, bCn, bCo, bCp, aws, bCq, bCr, bCs, awt, bCt int32
	var bCu, bCv, awu, bCw, bCx, bCy, awv, bCz, bCA, bCB, wm, Hk, bCC, bCD, bCE, bCF int32
	var fv, bCG, aww, awx, awy, awz, awA, awB, awC, awD, bCH, bCI, bCJ, wn, awE, awF int32
	var wo, awG, bCK, bCL, dP, bCM, bCN, bCO, bCP, awH, p5, awI, awJ, awK, awL, bCQ int32
	var bCR, hU, bCS, bCT, p6, wp, bCU, p7, p8, awM, awN, p9, wq, awO, awP, awQ int32
	var awR, awS, awT, bCV, bCW, bCX, qa, awU, awV, bCY, bCZ, kq, bC0, bC1, qb, qc int32
	var bC2, qd, wr, awW, awX, qe, qf, awY, awZ, aw0, aw1, aw2, aw3, bC3, bC4, bC5 int32
	var aw4, aw5, aw6, Hl, bC6, bC7, hV, bC8, bC9, qg, aw7, bDa, qh, ws, aw8, aw9 int32
	var qi, qj, axa, axb, axc, axd, axe, axf, bDb, bDc, bDd, wt, axg, axh, axi, bDe int32
	var bDf, hW, bDg, bDh, qk, ql, bDi, qm, qn, axj, axk, qo, wu, axl, axm, axn int32
	var axo, axp, axq, bDj, bDk, bDl, qp, axr, axs, axt, AK, bDm, axu, bDn, bDo, bQ int32
	var dQ, AL, axv, bDp, bDq, bDr, axw, bDs, bDt, bDu, axx, bDv, bDw, bDx, wv, bDy int32
	var axy, bDz, bDA, bDB, hX, bDC, ww, kr, Hm, axz, axA, bDD, bDE, bDF, axB, bDG int32
	var bDH, axC, wx, axD, axE, hY, ks, axF, bDI, bDJ, bDK, wy, Hn, bDL, bDM, bDN int32
	var bDO, fw, bDP, wz, bDQ, bDR, bDS, axG, bDT, bDU, axH, wA, axI, axJ, axK, bDV int32
	var bDW, bDX, kt, ku, bDY, axL, bDZ, bD0, bD1, qq, axM, axN, axO, axP, axQ, AM int32
	var bD2, axR, bD3, bD4, bR, dR, qr, axS, bD5, bD6, bD7, axT, bD8, bD9, bEa, axU int32
	var bEb, bEc, bEd, wB, bEe, axV, bEf, bEg, bEh, hZ, bEi, wC, kv, wD, axW, axX int32
	var bEj, bEk, bEl, axY, bEm, bEn, axZ, ax0, ax1, ax2, h0, kw, ax3, bEo, bEp, bEq int32
	var wE, Ho, bEr, bEs, bEt, bEu, fx, bEv, wF, bEw, bEx, bEy, ax4, bEz, bEA, ax5 int32
	var wG, ax6, ax7, ax8, bEB, bEC, bED, kx, ky, bEE, ax9, bEF, bEG, bEH, qs, aya int32
	var ayb, ayc, ayd, aye, AN, bEI, ayf, bEJ, bEK, bS, dS, AO, ayg, bEL, bEM, bEN int32
	var ayh, bEO, bEP, bEQ, ayi, bER, bES, bET, wH, bEU, ayj, bEV, bEW, bEX, h1, bEY int32
	var wI, kz, Hp, ayk, ayl, bEZ, bE0, bE1, aym, bE2, bE3, ayn, wJ, ayo, ayp, h2 int32
	var kA, ayq, bE4, bE5, bE6, wK, Hq, bE7, bE8, bE9, bFa, fy, bFb, wL, bFc, bFd int32
	var bFe, ayr, bFf, bFg, ays, wM, ayt, ayu, ayv, bFh, bFi, bFj, kB, kC, bFk, ayw int32
	var bFl, bFm, bFn, qt, ayx, ayy, ayz, ayA, ayB, AP, bFo, ayC, bFp, bFq, bT, dT int32
	var qu, ayD, bFr, bFs, bFt, ayE, bFu, bFv, bFw, ayF, bFx, bFy, bFz, wN, bFA, ayG int32
	var bFB, bFC, bFD, h3, bFE, wO, kD, wP, ayH, ayI, bFF, bFG, bFH, ayJ, bFI, bFJ int32
	var ayK, ayL, ayM, ayN, h4, kE, ayO, bFK, bFL, bFM, wQ, Hr, bFN, bFO, bFP, bFQ int32
	var fz, bFR, wR, bFS, bFT, bFU, ayP, bFV, bFW, ayQ, wS, ayR, ayS, ayT, bFX, bFY int32
	var bFZ, kF, kG, bF0, ayU, bF1, bF2, bF3, qv, ayV, ayW, ayX, ayY, ayZ, bF4, bF5 int32
	var qw, bv, kH, ay0, ay1, ay2, bw, qx, ay3, ay4, ay5, ca, wT, Hs, ay6, bF6 int32
	var bF7, aC, AQ, bF8, bF9, Ht, ay7, ay8, fA, AR, ay9, bGa, bGb, bGc, aza, bGd int32
	var bGe, bGf, wU, bGg, azb, bGh, bGi, bGj, h5, bGk, wV, kI, azc, azd, bGl, bGm int32
	var bGn, aze, bGo, bGp, azf, azg, azh, azi, azj, azk, azl, azm, azn, fB, AS, azo int32
	var bGq, bGr, bGs, azp, bGt, bGu, bGv, wW, bGw, azq, bGx, bGy, bGz, h6, bGA, wX int32
	var kJ, azr, azs, bGB, bGC, bGD, azt, bGE, bGF, azu, azv, azw, azx, azy, azz, azA int32
	var azB, azC, h7, AT, azD, bGG, bGH, bGI, wY, bGJ, azE, bGK, bGL, bGM, h8, bGN int32
	var wZ, kK, azF, azG, bGO, bGP, bGQ, azH, bGR, bGS, azI, azJ, azK, azL, azM, azN int32
	var azO, azP, azQ, bGT, bGU, kL, AU, bGV, azR, bGW, bGX, bGY, Hu, azS, azT, azU int32
	var azV, azW, azX, azY, azZ, az0, bGZ, bG0, qy, w0, bZ, qz, az1, az2, az3, bd int32
	var qA, az4, az5, bx, az6, Hv, az7, bG1, bG2, aD, bG3, bG4, Hw, az8, az9, fC int32
	var aAa, bG5, bG6, bG7, aAb, bG8, bG9, bHa, w1, bHb, aAc, bHc, bHd, bHe, h9, bHf int32
	var w2, kM, aAd, aAe, aAf, bHg, bHh, bHi, aAg, bHj, bHk, aAh, aAi, Hx, aAj, aAk int32
	var fD, aAl, bHl, bHm, bHn, aAm, bHo, bHp, bHq, w3, bHr, aAn, bHs, bHt, bHu, ia int32
	var bHv, w4, kN, aAo, aAp, aAq, bHw, bHx, bHy, aAr, bHz, bHA, aAs, aAt, Hy, aAu int32
	var aAv, ib, aAw, bHB, bHC, bHD, w5, bHE, aAx, bHF, bHG, bHH, ic, bHI, w6, kO int32
	var aAy, aAz, aAA, bHJ, bHK, bHL, aAB, bHM, bHN, aAC, aAD, Hz, aAE, aAF, bHO, bHP int32
	var kP, bHQ, aAG, aAH, bHR, bHS, bHT, HA, aAI, aAJ, aAK, aAL, aAM, aAN, aAO, aAP int32
	var bHU, aAQ, bHV, bHW, aAR, bHX, bHY, bHZ, bH0, kQ, aAS, bH1, bH2, qB, qC, aAT int32
	var aAU, aAV, aAW, bH3, bH4, bH5, w7, aAX, aAY, aAZ, bH6, bH7, qD, o, b0, qE int32
	var aA0, aA1, aA2, bb, w8, aA3, aA4, bU, w9, HB, aA5, bH8, bH9, aI, AV, aA6 int32
	var bIa, bIb, aA7, aA8, fE, aA9, aBa, bIc, bId, bIe, aBb, bIf, bIg, bIh, xa, bIi int32
	var aBc, bIj, bIk, bIl, id, bIm, xb, kR, aBd, aBe, bIn, bIo, bIp, aBf, bIq, bIr int32
	var aBg, aBh, aBi, aBj, HC, aBk, aBl, fF, aBm, aBn, bIs, bIt, bIu, aBo, bIv, bIw int32
	var bIx, xc, bIy, aBp, bIz, bIA, bIB, ie, bIC, xd, kS, aBq, aBr, bID, bIE, bIF int32
	var aBs, bIG, bIH, aBt, aBu, aBv, aBw, HD, aBx, aBy, ig, aBz, aBA, bII, bIJ, bIK int32
	var xe, bIL, aBB, bIM, bIN, bIO, ih, bIP, xf, kT, aBC, aBD, bIQ, bIR, bIS, aBE int32
	var bIT, bIU, aBF, aBG, aBH, aBI, HE, aBJ, aBK, bIV, bIW, kU, aBL, bIX, aBM, bIY int32
	var bIZ, bI0, AW, aBN, aBO, aBP, aBQ, aBR, aBS, aBT, aBU, HF, aBV, AX, bI1, aBW int32
	var bI2, bI3, ab, ii, aBX, bI4, bI5, bI6, bI7, bI8, bI9, aBY, bJa, bJb, aBZ, aB0 int32
	var aB1, aB2, dU, aB3, bJc, bJd, bJe, aB4, bJf, bJg, bJh, aB5, bJi, bJj, bJk, xg int32
	var HG, bJl, bJm, bJn, bJo, fG, bJp, xh, bJq, bJr, bJs, aB6, bJt, bJu, aB7, aB8 int32
	var xi, aB9, aCa, dV, aCb, bJv, bJw, bJx, aCc, bJy, bJz, bJA, aCd, bJB, bJC, bJD int32
	var xj, HH, bJE, bJF, bJG, bJH, fH, bJI, xk, bJJ, bJK, bJL, aCe, bJM, bJN, aCf int32
	var aCg, AY, aCh, aCi, aCj, dW, aCk, bJO, bJP, bJQ, aCl, bJR, bJS, bJT, aCm, bJU int32
	var bJV, bJW, xl, HI, bJX, bJY, bJZ, bJ0, fI, bJ1, xm, bJ2, bJ3, bJ4, aCn, bJ5 int32
	var bJ6, aCo, aCp, xn, aCq, aCr, fJ, aCs, bJ7, bJ8, bJ9, aCt, bKa, bKb, bKc, xo int32
	var HJ, bKd, bKe, bKf, bKg, fK, bKh, xp, bKi, bKj, bKk, aCu, bKl, bKm, aCv, aCw int32
	var AZ, aCx, aCy, aCz, ij, aCA, bKn, bKo, bKp, xq, HK, bKq, bKr, bKs, bKt, fL int32
	var bKu, xr, bKv, bKw, bKx, aCB, bKy, bKz, aCC, aCD, xs, aCE, aCF, aCG, bKA, bKB int32
	var bKC, dX, bKD, HL, HM, bKE, bKF, ik, bKG, aCH, bKH, aCI, bKI, bKJ, kV, aCJ int32
	var aCK, bKK, bKL, bKM, kW, aCL, xt, bKN, aCM, aCN, aCO, aCP, aCQ, aCR, qF, aCS int32
	var aCT, qG, aCU, aCV, bKO, bKP, bKQ, A0, aCW, aCX, aCY, aCZ, aC0, aC1, aC2, aC3 int32
	var A1, bKR, aC4, bKS, bKT, aa, il, aC5, bKU, bKV, bKW, bKX, bKY, bKZ, aC6, bK0 int32
	var bK1, aC7, aC8, aC9, dY, aDa, bK2, bK3, bK4, aDb, bK5, bK6, bK7, aDc, bK8, bK9 int32
	var bLa, xu, HN, bLb, bLc, bLd, bLe, fM, bLf, xv, bLg, bLh, bLi, aDd, bLj, bLk int32
	var aDe, aDf, A2, aDg, aDh, aDi, dZ, aDj, bLl, bLm, bLn, aDk, bLo, bLp, bLq, aDl int32
	var bLr, bLs, bLt, xw, HO, bLu, bLv, bLw, bLx, fN, bLy, xx, bLz, bLA, bLB, aDm int32
	var bLC, bLD, aDn, qH, aDo, aDp, d0, aDq, bLE, bLF, bLG, aDr, bLH, bLI, bLJ, aDs int32
	var bLK, bLL, bLM, xy, HP, bLN, bLO, bLP, bLQ, fO, bLR, xz, bLS, bLT, bLU, aDt int32
	var bLV, bLW, aDu, aDv, A3, aDw, aDx, aDy, fP, aDz, bLX, bLY, bLZ, aDA, bL0, bL1 int32
	var bL2, xA, HQ, bL3, bL4, bL5, bL6, fQ, bL7, xB, bL8, bL9, bMa, aDB, bMb, bMc int32
	var aDC, qI, aDD, aDE, im, aDF, bMd, bMe, bMf, xC, HR, bMg, bMh, bMi, bMj, fR int32
	var bMk, xD, bMl, bMm, bMn, aDG, bMo, bMp, aDH, aDI, A4, aDJ, aDK, aDL, bMq, bMr int32
	var HS, bMs, cB, bMt, xE, bMu, bMv, in, aDM, bMw, aDN, bMx, aDO, bMy, bMz, HT int32
	var HU, aDP, aDQ, bMA, A5, bMB, kX, aDR, bMC, xF, aDS, aDT, HV, aDU, aDV, b1 int32
	var b2, b3, b4, b5, qJ, aDW, aDX, HW, aDY, bMD, bME, bMF, xG, aDZ, aD0, aD1 int32
	var aD2, aD3, aD4, aD5, bMG, bMH, cR, bMI, bMJ, kY, bMK, bML, qK, qL, HX, bMM int32
	var xH, aD6, bMN, aD7, qM, aD8, aD9, HY, aEa, aEb, aEc, aEd, aEe, bMO, qN, xI int32
	var aEf, aEg, qO, qP, aEh, aEi, aEj, aEk, aEl, aEm, bMP, bMQ, bMR, xJ, aEn, aEo int32
	var HZ, bMS, bMT, d1, bMU, bMV, aEp, bMW, bMX, qQ, H0, bMY, kZ, aEq, bMZ, qR int32
	var aEr, aEs, aEt, aEu, H1, aEv, aEw, aEx, aEy, bM0, aEz, qS, aEA, aEB, bM1, qT int32
	var A6, aEC, aED, H2, aEE, aEF, H3, aEG, bM2, bM3, bM4, qU, aEH, aEI, bM5, bM6 int32
	var fS, bM7, bM8, k0, bM9, bNa, qV, qW, aEJ, bNb, k1, aEK, bNc, aEL, aEM, aEN int32
	var aEO, aEP, aEQ, aER, aES, aET, aEU, bNd, qX, H4, aEV, aEW, aEX, qY, aEY, aEZ int32
	var aE0, aE1, aE2, aE3, bNe, bNf, bNg, bNh, H5, aE4, aE5, aE6, bNi, bNj, aE7, H6 int32
	var bNk, bNl, k2, bNm, bNn, qZ, aE8, aE9, bNo, k3, aFa, q0, aFb, aFc, aFd, aFe int32
	var aFf, aFg, aFh, aFi, aFj, xK, xL, xM, xN, xO, H7, H8, H9, Ia, Ib, Ic int32
	var fT, bNp, q1, k4, aFk, aFl, bNq, q2, Id, Ie, aFm, aFn, aFo, aFp, aFq, bNr int32
	var bNs, bNt, k5, aFr, aFs, bNu, bNv, aFt, If, bNw, bNx, xP, bNy, q3, aFu, aFv int32
	var Ig, aFw, aFx, aFy, aFz, bNz, bNA, bNB, k6, aFA, aFB, aFC, A7, bNC, aFD, bND int32
	var bNE, aj, Ih, k7, aFE, bNF, bNG, bNH, aFF, bNI, bNJ, bNK, bNL, bNM, bNN, bNO int32
	var aFG, aFH, bNP, bNQ, aFI, Ii, aFJ, aFK, bNR, bNS, bNT, aFL, bNU, bNV, bNW, bNX int32
	var aFM, k8, bNY, bNZ, bN0, aFN, bN1, bN2, bN3, bN4, aFO, k9, bN5, bN6, io, la int32
	var bN7, bN8, bN9, bOa, aFP, lb, bOb, A8, aFQ, aFR, aFS, aFT, Ij, aFU, bOc, bOd int32
	var bOe, aFV, bOf, bOg, bOh, bOi, xQ, Ik, bOj, bOk, bOl, bOm, fU, bOn, Il, aFW int32
	var Im, aFX, aFY, bOo, bOp, bOq, aFZ, bOr, bOs, aF0, aF1, aF2, aF3, aF4, aF5, In int32
	var bOt, aF6, bOu, bOv, ip, lc, bOw, bOx, bOy, aF7, bOz, bOA, aF8, q4, aF9, aGa int32
	var aGb, bOB, bOC, bOD, cC, ld, bOE, xR, bOF, bOG, iq, Io, bOH, aGc, bOI, aGd int32
	var bOJ, bOK, le, aGe, aGf, aGg, bOL, Ip, bOM, lf, aGh, xS, aGi, aGj, aGk, aGl int32
	var aGm, aGn, aGo, aGp, bON, Iq, q5, aGq, bOO, bOP, bOQ, aGr, Ir, aGs, aGt, aGu int32
	var aGv, aGw, aGx, aGy, A9, bOR, aGz, bOS, bOT, aQ, ir, lg, aGA, bOU, bOV, bOW int32
	var bOX, bOY, bOZ, aGB, bO0, bO1, aGC, aGD, aGE, d2, lh, aGF, bO2, bO3, bO4, aGG int32
	var bO5, bO6, bO7, aGH, bO8, bO9, bPa, xT, Is, bPb, bPc, bPd, bPe, It, bPf, bPg int32
	var xU, bPh, bPi, bPj, aGI, aGJ, bPk, bPl, aGK, li, Iu, aGL, aGM, aGN, bPm, bPn int32
	var bPo, Iv, lj, bPp, xV, bPq, bPr, is, bPs, aGO, bPt, aGP, bPu, bPv, lk, aGQ int32
	var aGR, aGS, Iw, bPw, ll, aGT, xW, aGU, aGV, aGW, aGX, it, iu, iv, iw, aGY int32
	var bPx, q6, aGZ, aG0, aG1, bPy, bPz, bPA, aG2, aG3, aG4, Ix, aG5, aG6, aG7, aG8 int32
	var aG9, Ba, bPB, aHa, bPC, bPD, ae, Iy, lm, aHb, bPE, bPF, bPG, aHc, bPH, bPI int32
	var bPJ, bPK, aHd, bPL, bPM, bPN, bPO, aHe, bPP, bPQ, bPR, bPS, bPT, bPU, bPV, aHf int32
	var aHg, bPW, bPX, aHh, Iz, aHi, aHj, bPY, bPZ, bP0, aHk, bP1, bP2, bP3, bP4, aHl int32
	var ln, bP5, bP6, bP7, aHm, bP8, bP9, bQa, bQb, aHn, lo, bQc, bQd, bQe, aHo, bQf int32
	var bQg, bQh, bQi, aHp, lp, IA, aHq, bQj, bQk, bQl, aHr, bQm, bQn, bQo, bQp, aHs int32
	var bQq, bQr, bQs, bQt, xX, IB, bQu, bQv, bQw, bQx, fV, bQy, IC, aHt, ID, aHu int32
	var aHv, bQz, bQA, bQB, aHw, bQC, bQD, aHx, aHy, aHz, aHA, cS, lq, aHB, bQE, bQF int32
	var bQG, aHC, bQH, bQI, bQJ, aHD, bQK, bQL, bQM, aHE, bQN, bQO, bQP, xY, IE, bQQ int32
	var bQR, bQS, bQT, IF, bQU, bQV, aHF, IG, aHG, bQW, aHH, xZ, bQX, bQY, bQZ, aHI int32
	var aHJ, bQ0, bQ1, aHK, lr, IH, aHL, aHM, aHN, bQ2, bQ3, bQ4, II, ls, bQ5, x0 int32
	var bQ6, bQ7, ix, bQ8, aHO, bQ9, aHP, bRa, bRb, lt, aHQ, aHR, aHS, IJ, bRc, lu int32
	var aHT, x1, aHU, aHV, aHW, aHX, aHY, bRd, q7, aHZ, aH0, aH1, bRe, bRf, bRg, aH2 int32
	var aH3, aH4, IK, aH5, aH6, aH7, aH8, aH9, cb, bRh, bRi, bRj, bRk, bRl, bRm, bRn int32
	var bRo, bRp, bRq, bRr, bRs, bRt, bRu, bRv, aIa, bRw, bRx, bRy, aIb, aIc, fW, aId int32
	var bRz, bRA, bRB, aIe, bRC, bRD, bRE, x2, IL, bRF, bRG, bRH, bRI, IM, bRJ, bRK int32
	var x3, aIf, aIg, bRL, bRM, bRN, bRO, IN, aIh, aIi, q8, IO, bRP, aIj, bRQ, aIk int32
	var aIl, d3, aIm, bRR, bRS, bRT, aIn, bRU, bRV, bRW, aIo, bRX, bRY, bRZ, x4, bR0 int32
	var aIp, bR1, bR2, bR3, iy, bR4, x5, lv, q9, aIq, aIr, IP, bR5, bR6, bR7, aIs int32
	var bR8, bR9, aIt, lw, aIu, aIv, aIw, bSa, bSb, bSc, bSd, lx, bSe, aIx, bSf, bSg int32
	var bSh, ly, aIy, aIz, IQ, aIA, aIB, aIC, bSi, bSj, iz, aID, bSk, bSl, bSm, bSn int32
	var aIE, bSo, Bb, aIF, aIG, aIH, Bc, IR, bSp, bSq, bSr, bSs, IS, bSt, bSu, ad int32
	var bSv, bSw, af, bSx, bSy, fX, bSz, bSA, bSB, lz, aII, bSC, bSD, x6, bSE, bSF int32
	var ra, aIJ, aIK, rb, Bd, aIL, aIM, aIN, aIO, cT, IT, aIP, aIQ, aIR, aIS, bSG int32
	var bSH, fY, bSI, bSJ, bSK, rc, bSL, rd, aIT, aIU, aIV, bSM, bSN, re, bSO, bSP int32
	var rf, aIW, aIX, aIY, rg, aIZ, aI0, aI1, aI2, rh, aI3, aI4, aI5, aI6, aI7, ri int32
	var IU, aI8, aI9, aJa, aJb, bSQ, bSR, iA, bSS, bST, x7, bSU, bSV, rj, aJc, aJd int32
	var bSW, rk, x8, aJe, aJf, rl, IV, aJg, aJh, aJi, aJj, iB, IW, aJk, aJl, aJm int32
	var aJn, bSX, bSY, rm, Be, bSZ, bS0, x9, bS1, bS2, rn, aJo, aJp, bS3, ro, aJq int32
	var aJr, rp, aJs, aJt, aJu, aJv, fZ, Bf, aJw, aJx, aJy, aJz, bS4, bS5, rq, bS6 int32
	var bS7, ya, bS8, bS9, rr, aJA, aJB, bTa, rs, IX, aJC, aJD, rt, aJE, aJF, aJG int32
	var aJH, iC, IY, aJI, aJJ, aJK, aJL, bTb, bTc, lA, IZ, aJM, bTd, bTe, yb, I0 int32
	var bTf, bTg, ru, aJN, aJO, bTh, rv, aJP, aJQ, rw, Bg, aJR, aJS, aJT, aJU, f0 int32
	var aJV, aJW, aJX, aJY, aJZ, bTi, bTj, lB, bTk, bTl, rx, bTm, bTn, ry, aJ0, aJ1 int32
	var aJ2, bTo, rz, aJ3, aJ4, aJ5, rA, aJ6, aJ7, aJ8, aJ9, rB, I1, aKa, aKb, aKc int32
	var aKd, aKe, aKf, bTp, bTq, lC, Bh, bTr, bTs, rC, I2, aKg, I3, bTt, bTu, lD int32
	var aKh, lE, aKi, aKj, aKk, aKl, aKm, aKn, aKo, aKp, aKq, aKr, aKs, bTv, bTw, rD int32
	var I4, rE, aKt, aKu, aKv, aKw, aKx, aKy, aKz, yc, rF, aKA, aKB, aKC, aKD, bTx int32
	var bTy, bTz, aKE, aKF, aKG, aKH, aKI, aKJ, bTA, bTB, bTC, I5, aKK, aKL, aKM, I6 int32
	var bTD, aKN, bTE, aKO, Bi, d4, aKP, bTF, bTG, bTH, aKQ, bTI, bTJ, bTK, aKR, bTL int32
	var bTM, bTN, yd, bTO, aKS, bTP, bTQ, bTR, iD, bTS, ye, lF, aKT, aKU, aKV, I7 int32
	var bTT, bTU, bTV, aKW, bTW, bTX, aKX, rG, aKY, aKZ, aK0, bTY, bTZ, bT0, bT1, lG int32
	var bT2, aK1, bT3, bT4, bT5, rH, aK2, aK3, I8, aK4, aK5, aK6, bT6, bT7, aK7, I9 int32
	var bT8, bT9, rI, bUa, bUb, rJ, aK8, rK, aK9, aLa, aLb, aLc, bUc, rL, lH, Ja int32
	var aLd, aLe, aLf, aLg, aLh, aLi, bUd, bUe, bUf, aLj, aLk, aLl, bUg, bUh, iE, bUi int32
	var aLm, bUj, aLn, bUk, bUl, iF, aLo, aLp, bUm, bUn, rM, lI, aLq, rN, aLr, aLs int32
	var aLt, aLu, lJ, aLv, cD, aLw, aLx, aLy, d5, lK, Jb, aLz, bUo, bUp, by, Jc int32
	var Jd, bUq, bUr, bUs, Bj, aLA, aLB, aLC, Je, aLD, bUt, bUu, bUv, bUw, bUx, bUy int32
	var aLE, aLF, bUz, bUA, aLG, Jf, aLH, aLI, bUB, bUC, bUD, aLJ, bUE, bUF, bUG, bUH int32
	var aLK, yf, bUI, bUJ, Jg, bUK, bUL, bUM, iG, yg, bUN, aLL, bUO, aLM, bUP, bUQ int32
	var lL, Bk, aLN, aLO, bUR, rO, aLP, aLQ, yh, aLR, bUS, bUT, bUU, aLS, aLT, Jh int32
	var aLU, aLV, aLW, aLX, aLY, aLZ, aL0, aL1, rP, aL2, aL3, bUV, bUW, bUX, lM, aL4 int32
	var aL5, aL6, aL7, aL8, aL9, aMa, aMb, aMc, Ji, Jj, Jk, Jl, aMd, aMe, aMf, aMg int32
	var aMh, aMi, aMj, aMk, aMl, Bl, rQ, aMm, aMn, aMo, aMp, aMq, aMr, aMs, aMt, aMu int32
	var aMv, aMw, aMx, Jm, aMy, aMz, aMA, aMB, aMC, aMD, aME, aMF, aMG, aMH, aMI, Jn int32
	var aMJ, aMK, aML, aMM, aMN, aMO, lN, aMP, aMQ, aMR, lO, lP, lQ, rR, Jo, aMS int32
	var aMT, aMU, Bm, Jp, aMV, aMW, aMX, Bn, aMY, aMZ, Bo, aM0, aM1, aM2, Jq, Jr int32
	var Js, Jt, aM3, rS, aM4, aM5, aM6, aM7, Bp, Ju, aM8, aM9, aNa, Bq, Jv, aNb int32
	var aNc, aNd, Br, rT, yi, rU, yj, aNe, yk, yl, aNf, rV, rW, aNg, aNh, ym int32
	var rX, yn, rY, yo, Jw, Bs, Bt, aNi, yp, aNj, aNk, aNl, Bu, Bv, Jx, Jy int32
	var Jz, aNm, Bw, aNn, aNo, JA, JB, JC, JD, JE, JF, JG, JH, Bx, By, JI int32
	var JJ, JK, JL, JM, Bz, BA, BB, BC, aNp, aNq, JN, aNr, aNs, aNt, aNu, aNv int32
	var BD, BE, JO, JP, JQ, BF, BG, BH, BI, BJ, BK, BL, yq, aNw, aNx, aNy int32
	var aNz, aNA, aNB, aNC, aND, aNE, aNF, JR, JS, JT, JU, JV, JW, JX, yr, aNG int32
	var aNH, aNI, aNJ, aNK, aNL, ys, aNM, aNN, aNO, aNP, aNQ, JY, JZ, J0, J1, J2 int32
	var J3, yt, aNR, aNS, aNT, aNU, aNV, aNW, aNX, aNY, aNZ, aN0, J4, J5, J6, J7 int32
	var J8, J9, Ka, yu, aN1, aN2, aN3, aN4, aN5, aN6, yv, aN7, aN8, aN9, aOa, aOb int32
	var Kb, Kc, Kd, Ke, Kf, Kg, aOc, aOd, aOe, aOf, aOg, aOh, rZ, aOi, yw, aOj int32
	var aOk, aOl, yx, r0, r1, aOm, aOn, aOo, Kh, aOp, aOq, aOr, BM, r2, yy, yz int32
	var yA, yB, yC, yD, aOs, BN, BO, BP, aOt, aOu, Ki, lR, lS, aOv, aOw, aOx int32
	var aOy, BQ, BR, f1, f2, Kj, cc, cd, aOz, aOA, aOB, aOC, aOD, Kk, BS, BT int32
	var BU, BV, BW, aOE, aOF, Kl, aOG, aOH, aOI, aOJ, Km, BX, BY, BZ, B0, Kn int32
	var B1, B2, B3, B4, aOK, aOL, aOM, aON, aOO, B5, Ko, aOP, aOQ, aOR, Kp, Kq int32
	var Kr, Ks, Kt, aOS, aOT, aOU, Ku, Kv, Kw, Kx, aOV, aOW, aOX, aOY, aOZ, aO0 int32
	var aO1, Ky, Kz, KA, KB, KC, bz, bA, bB, bC, bD, bE, KD, KE, aO2, aO3 int32
	var aO4, aO5, aO6, aO7, aO8, yE, yF, KF, aO9, KG, KH, KI, KJ, KK, KL, KM int32
	var B6, B7, B8, B9, aPa, aPb, aPc, aPd, aPe, aPf, aPg, aPh, aPi, aPj, aPk, aPl int32
	var aPm, KN, KO, aPn, aPo, aPp, aPq, aPr, aPs, aPt, aPu, aPv, aPw, aPx, aPy, aPz int32
	var aPA, Ca, aPB, aPC, aPD, aPE, Cb, aPF, aPG, aPH, Cc, aPI, Cd, aPJ, aPK, aPL int32
	var KP, Ce, Cf, Cg, aPM, KQ, KR, KS, aPN, aPO, aPP, aPQ, aPR, Ch, Ci, Cj int32
	var KT, KU, lT, r3, yG, KV, KW, aPS, aPT, aPU, KX, cU, cV, cW, cX, cY int32
	var cZ, c0, aPV, aPW, aPX, aPY, aPZ, aP0, r4, KY, KZ, K0, iH, aP1, f3, f4 int32
	var f5, aP2, f6, f7, f8, f9, ga, K1, K2, K3, K4, r5, r6, r7, K5, aP3 int32
	var aP4, yH, aP5, aP6, aP7, yI, cp, cq, cr, K6, aP8, aP9, aQa, K7, aQb, aQc int32
	var aQd, aQe, aQf, Ck, aQg, aQh, aQi, aQj, aQk, K8, Cl, Cm, Cn, Co, Cp, Cq int32
	var Cr, Cs, aQl, aQm, yJ, aQn, Ct, aQo, aQp, aQq, aQr, aQs, aQt, aQu, aQv, Cu int32
	var aQw, aQx, aQy, aQz, aQA, aQB, aQC, aQD, aQE, aQF, yK, r8, Cv, r9, aQG, aQH int32
	var aQI, aQJ, Cw, aQK, aQL, sa, sb, K9, aQM, yL, yM, yN, aQN, aQO, aQP, aQQ int32
	var Cx, Cy, Cz, CA, CB, yO, yP, yQ, yR, yS, yT, aQR, aQS, aQT, aQU, aQV int32
	var CC, La, Lb, Lc, aQW, sc, sd, se, sf, sg, CD, CE, CF, CG, sh, CH int32
	var si, sj, sk, sl, sm, Ld, Le, Lf, Lg, Lh, Li, aQX, lU, lV, lW, lX int32
	var lY, lZ, l1, l2, aQY, sn, so, yU, yV, CI, c1, d6, aQZ, aQ0, aQ1, sp int32
	var CJ, aQ2, CK, sq, aQ3, aQ4, Lj, CL, sr, yW, Lk, Ll, ss, iI, iJ, iK int32
	var Lm, st, su, CM, aQ5, ce, cf, aQ6, CN, aQ7, aQ8, yX, sv, yY, yZ, bF int32
	var bG, bH, aQ9, y0, sw, Ln, aRa, aRb, aRc, aRd, CO, d7, y1, Lo, Lp, Lq int32
	var CP, aRe, CQ, gb, CR, aRf, aRg, aRh, aRi, aRj, aRk, aRl, aRm, CS, aRn, aRo int32
	var CT, CU, y2, aRp, aRq, aRr, aRs, aRt, aRu, aRv, aRw, aRx, sx, Lr, Ls, Lt int32
	var Lu, aRy, aRz, aRA, aRB, aRC, aRD, aRE, Lv, CV, CW, CX, y3, gc, iL, Lw int32
	var CY, Lx, Ly, Lz, LA, LB, LC, aRF, CZ, d8, d9, ea, eb, ec, LD, aRG int32
	var C0, LE, LF, LG, LH, aRH, aRI, aRJ, aRK, aRL, LI, ed, ee, ef, eg, eh int32
	var ei, ej, ek, aRM, aRN, sy, sz, sA, sB, LJ, el, em, en, eo, C1, aRO int32
	var aRP, aRQ, aRR, aRS, aRT, aRU, aRV, C2, C3, C4, C5, aRW, aRX, aRY, aRZ, aR0 int32
	var aR1, aR2, aR3, aR4, aR5, aR6, aR7, aR8, aR9, aSa, aSb, aSc, aSd, aSe, aSf, sC int32
	var LK, LL, LM, LN, LO, aSg, aSh, aSi, aSj, aSk, aSl, aSm, aSn, aSo, aSp, aSq int32
	var aSr, LP, aSs, aSt, aSu, aSv, aSw, aSx, aSy, LQ, LR, LS, LT, y4, sD, sE int32
	var sF, sG, aSz, LU, LV, LW, LX, LY, LZ, sH, sI, sJ, sK, sL, sM, sN int32
	var aSA, aSB, y5, C6, L0, C7, C8, C9, L3, bV, bW, bX, sO, aSC, aSD, aSE int32
	var aSF, L4, aSG, aSH, aSI, cg, ch, ci, cj, ck, cl, aSJ, aSK, aSL, aSM, aSN int32
	var aSO, aSP, L6, Ma, Mb, aSQ, aSR, aSS, aST, aSU, aSV, aSW, aSX, aSY, aSZ, Da int32
	var Db, Dc, Dd, aS0, aS1, aS2, aS3, aS4, aS5, aS6, aS7, aS8, aS9, aTa, De, a5 int32
	var a6, a7, aTb, y6, y7, y8, y9, za, aTc, aTd, aTe, aR, aS, aT, aU, aTf int32
	var cE, cF, cG, be, bf, bg, bh, Df, Dg, Dh, Di, Dj, aTg, aTh, aTi, aTj int32
	var aTk, aTl, Mc, Md, Me, Mf, Mg, Mh, Mi, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, aTm, D, E, A, F, G, H, I, J, K, L, aTn, aTo, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, c, d, e, f, g, h, i, j int32
	var k, l, aTp, aTq, l3, l4, l5, l6, l7, l8, l9, ma, mb, Q, R, S int32
	var N, T, U, V, W, X, Y, aTr, aTs, aTt, aTu, aTv, aTw, aTx, aTy, aTz int32
	var aTA, aTB, aTC, cs, aTD, bUY, bUZ, bU0, Mj, aTE, aTF, aTG, aM, aN, gd, ge int32
	var aE, aF, aG, at, au, av, aw, gf, gg, gh, gi, gj, dc, dd, de, df int32
	var dg, dh, Dk, Dl, Dm, Dn, Do, Dp, Dq, aTH, p, n, w, q, x, r int32
	var s, t, u, v, aTI, aTJ, aTK, aTL, Dr, aTM, aTN, aTO, aTP, aTQ, aTR, aTS int32
	var aTT, aTU, aTV, Ds, aTW, aTX, aTY, aTZ, bU1, aT0, bU2, bU3, Mk, aT1, Dt, bU4 int32
	var aT2, aT3, bU5, bU6, bU7, bU8, gk, bU9, bVa, aT4, Ml, Mm int32
	var bVb, bVc, bVd, bVe, Du, bVf, bVg, bVh, bVi int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aUe, aZk, aZs, a0x, a19, a2h, a3l, a43, a6T, a61, a8e, a8W, a9o, a94, baG, baZ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bbi, bby, bbN, bbW, bc8, bdA, bdT, bd6, bef, bf3, bgm, bgF, bg0, bhl, bhG, bhV
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bh4, bjn, bjG, bjT, bj6, bkm, bkv, bkX, bla, blq, blD, blQ, bl3, bmg, bmo, bmF
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bmY, bnh, bnP, bn3, bok, boT, bpq, bp8, bql, bqB, bqO, bqW, brE, brR, br7, bsk
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bss, bs0, bs8, bt0, buj, buC, buP, bu7, bvn, bvD, bvN, byT, bzc, bzv, bzM, bzU
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bAe, bAU, bA7, bBg, bBA, bBN, bBW, bCG, bDC, bDP, bDY, bEi, bEv, bEE, bEY, bFb
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bFk, bFE, bFR, bF0, bGk, bGA, bGN, bGV, bHf, bHv, bHI, bHQ, bIm, bIC, bIP, bIX
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bJp, bJI, bJ1, bKh, bKu, bKD, bLf, bLy, bLR, bL7, bMk, bMt, bOn, bOE, bPf, bPp
	_, _, _, _, _, _, _, _, _ = bQy, bQU, bQ5, bRJ, bR4, bSe, bTS, bT2, bUK
	zb = 0
	aT5 = m.G0
	b = aT5 - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zb
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = zb
	aT6 = m.G1
	Mn = *(*int32)(unsafe.Add(a, uint32(aT6)+uint32(_consts[0])))
	if Mn == zb {
		goto tZ
	}
	if Mn == l0 {
		Ml = b
		Mm = zb
		goto ek
	}
	aT7 = m.G1
	aT8 = m.G6
	aT9 = *(*int32)(unsafe.Add(a, uint32(aT8)))
	m.Env.PyErr_SetString(m, aT9, aT7+118454)
	a = m.M
	Ml = b
	Mm = -1
ek:
	m.G0 = Ml + 272
	return Mm
tZ:
	Mo = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Mo {
		goto t0
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Mo + 1
t0:
	Mp = m.G1
	*(*int32)(unsafe.Add(a, uint32(Mp)+uint32(_consts[0]))) = l0
	zc = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Mp)+uint32(_consts[1]))) = zc
	mc = 1
	if zc == 0 {
		goto bv
	}
	Mq = *(*int32)(unsafe.Add(a, uint32(zc)))
	if 1073741823 < Mq {
		goto t1
	}
	*(*int32)(unsafe.Add(a, uint32(zc))) = Mq + 1
t1:
	Mr = m.G1
	Ms = m.Env.PyImport_AddModuleRef(m, Mr+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Mr)+uint32(_consts[2]))) = Ms
	if Ms == 0 {
		goto bv
	}
	Mt = m.G1
	Mu = m.Env.PyImport_AddModuleRef(m, Mt+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Mt)+uint32(_consts[3]))) = Mu
	if Mu == 0 {
		goto bv
	}
	Mv = 0
	Dv = m.G1
	aUa = *(*int32)(unsafe.Add(a, uint32(Dv)+uint32(_consts[0])))
	aUb = *(*int32)(unsafe.Add(a, uint32(Dv)+uint32(_consts[2])))
	aUc = m.Env.PyObject_SetAttrString(m, aUa, Dv+93996, aUb)
	a = m.M
	if aUc < Mv {
		gd = Mv
		ge = mc
		goto K
	}
	aUd = m.G7
	Dw = *(*int32)(unsafe.Add(a, uint32(aUd)))
	if Dw&-65536 == 51314688 {
		goto el
	}
	Mw = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(Dw) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(Dw)>>(uint(Mw)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	Dx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Dx + 24563
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Dx + 53884
	Mx = b + 64
	aUe = m.Env.PyOS_snprintf(m, Mx, int32(200), Dx+71310, b+Mw)
	a = m.M
	Dy = 0
	aUf = m.Env.PyErr_WarnEx(m, Dy, Mx, int32(1))
	a = m.M
	if Dy <= aUf {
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
	aTH = 0
	p = Dk
	n = b
	w = Dl
	q = Dm
	x = Dn
	r = Do
	s = aTH
	t = Dp
	u = Dq
	v = aTH
b:
	if s == 0 {
		goto bx
	}
	aTI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aTI {
		goto bx
	}
	aTJ = aTI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aTJ
	if aTJ != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bx:
	if v == 0 {
		goto by
	}
	aTK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aTK {
		goto by
	}
	aTL = aTK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aTL
	if aTL != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
by:
	Dr = *(*int32)(unsafe.Add(a, uint32(n)+56))
	if Dr == 0 {
		goto bz
	}
	aTM = *(*int32)(unsafe.Add(a, uint32(Dr)))
	if 1073741823 < aTM {
		goto bz
	}
	aTN = aTM + -1
	*(*int32)(unsafe.Add(a, uint32(Dr))) = aTN
	if aTN != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, Dr)
	a = m.M
bz:
	if u == 0 {
		goto bA
	}
	aTO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aTO {
		goto bA
	}
	aTP = aTO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aTP
	if aTP != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bA:
	if t == 0 {
		goto bB
	}
	aTQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aTQ {
		goto bB
	}
	aTR = aTQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aTR
	if aTR != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bB:
	if r == 0 {
		goto bC
	}
	aTS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aTS {
		goto bC
	}
	aTT = aTS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aTT
	if aTT != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bC:
	if q == 0 {
		goto bD
	}
	aTU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aTU {
		goto bD
	}
	aTV = aTU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aTV
	if aTV != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bD:
	Ds = *(*int32)(unsafe.Add(a, uint32(n)+52))
	if Ds == 0 {
		goto bE
	}
	aTW = *(*int32)(unsafe.Add(a, uint32(Ds)))
	if 1073741823 < aTW {
		goto bE
	}
	aTX = aTW + -1
	*(*int32)(unsafe.Add(a, uint32(Ds))) = aTX
	if aTX != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, Ds)
	a = m.M
bE:
	if p == 0 {
		goto bF
	}
	aTY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aTY {
		goto bF
	}
	aTZ = aTY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aTZ
	if aTZ != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bF:
	bU1 = m.G1
	aT0 = *(*int32)(unsafe.Add(a, uint32(bU1)+uint32(_consts[0])))
	if aT0 == 0 {
		goto t2
	}
	bU2 = m.G1
	bU3 = *(*int32)(unsafe.Add(a, uint32(bU2)+uint32(_consts[1])))
	if w^1|base.B2i32(bU3 == 0) != 0 {
		Dt = aT0
		goto t3
	}
	Mk = m.G1
	Fn8890(m, Mk+24558, x, Mk+2197)
	a = m.M
	aT1 = *(*int32)(unsafe.Add(a, uint32(Mk)+uint32(_consts[0])))
	if aT1 == 0 {
		gk = n
		goto M
	}
	Dt = aT1
t3:
	bU4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(bU4)+uint32(_consts[0]))) = 0
	aT2 = *(*int32)(unsafe.Add(a, uint32(Dt)))
	if 1073741823 < aT2 {
		gk = n
		goto M
	}
	aT3 = aT2 + -1
	*(*int32)(unsafe.Add(a, uint32(Dt))) = aT3
	if aT3 != 0 {
		gk = n
		goto M
	}
	m.Env.X_Py_Dealloc(m, Dt)
	a = m.M
	gk = n
M:
	bU9 = m.G1
	bVa = *(*int32)(unsafe.Add(a, uint32(bU9)+uint32(_consts[0])))
	if bVa != 0 {
		goto t4
	}
	aT4 = -1
t5:
	Ml = gk
	Mm = aT4
	goto ek
bv:
	gd = 0
	ge = mc
	goto K
el:
	Dz = 0
	aUg = m.G1
	My = m.Env.PyTuple_New(m, Dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aUg)+uint32(_consts[4]))) = My
	if My == Dz {
		gd = Dz
		ge = mc
		goto K
	}
	DA = 0
	Mz = m.G1
	MA = m.Env.PyBytes_FromStringAndSize(m, Mz+122704, DA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Mz)+uint32(_consts[5]))) = MA
	if MA == DA {
		gd = DA
		ge = mc
		goto K
	}
	DB = 0
	MB = m.G1
	MC = m.Env.PyUnicode_FromStringAndSize(m, MB+122704, DB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(MB)+uint32(_consts[6]))) = MC
	if MC == DB {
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
	MD = 0
	ME = MD
	DD = MD
t6:
	aUh = m.G1
	aUi = int32(*(*uint8)(unsafe.Add(a, uint32(aUh+612736+DD))))
	md = ME
	zd = aUi | 65280
	iM = DD + 1
t7:
	if zd&1 == 0 {
		goto t8
	}
	aUj = m.G1
	aUk = int32(*(*uint8)(unsafe.Add(a, uint32(aUj+612736+iM))))
	*(*uint8)(unsafe.Add(a, uint32(sP+md))) = uint8(aUk)
	MF = 1
	zf = md + MF
	zg = iM + MF
t9:
	if 42434 <= uint32(zf) {
		goto ua
	}
	if zd&512 == 0 {
		ME = zf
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
	aUo = m.G1
	aUp = int32(*(*uint16)(unsafe.Add(a, uint32(aUo+609456+zh))))
	MJ = aUp & 4095
	MK = 0
	zi = m.Env.PyUnicode_DecodeUTF8(m, sP+DJ, MJ, MK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = zi
	if zi == MK {
		zj = zi
		goto em
	}
	if uint32(DK) < 140 {
		zj = zi
		goto em
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	aUq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	zj = aUq
em:
	if zj != 0 {
		goto ud
	}
	ML = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ML {
		goto az
	}
	MM = ML + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = MM
	if MM != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
az:
	gd = 0
	ge = 1
	goto K
t8:
	MG = iM + 2
	aUl = m.G1
	MH = aUl + 612736 + iM
	MI = int32(*(*int8)(unsafe.Add(a, uint32(MH))))
	DE = MI & 255
	sQ = int32(*(*uint8)(unsafe.Add(a, uint32(MH+1))))
	if MI <= -1 {
		goto ue
	}
	DF = MG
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
		DF = MG
		ze = sQ & 31
		DG = sQ<<2&384 + DE
		goto en
	}
	aUm = m.G1
	aUn = int32(*(*uint8)(unsafe.Add(a, uint32(aUm+612736+iM+2))))
	DF = iM + 3
	ze = aUn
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
	ge = aTG
	goto K
ub:
	bUY = m.G1
	bUZ = m.G6
	bU0 = *(*int32)(unsafe.Add(a, uint32(bUZ)))
	m.Env.PyErr_SetString(m, bU0, bUY+70322)
	a = m.M
	Mj = 1
	aTE = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < aTE {
		aM = 0
		aN = Mj
		goto g
	}
	aTF = aTE + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = aTF
	if aTF != 0 {
		aM = 0
		aN = Mj
		goto g
	}
	aTG = Mj
	goto eo
ug:
	DL = MN
	zk = -360
uh:
	MP = m.G1
	aUs = int32(*(*uint16)(unsafe.Add(a, uint32(MP+612368+zk+360))))
	MQ = aUs & 1023
	MR = m.Env.PyBytes_FromStringAndSize(m, sP+DL, MQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(MP+984164+zk+4068))) = MR
	if MR != 0 {
		goto ui
	}
	DM = 1
	MS = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < MS {
		aM = 0
		aN = DM
		goto g
	}
	MT = MS + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = MT
	if MT != 0 {
		aM = 0
		aN = DM
		goto g
	}
	aTG = DM
	goto eo
ud:
	aUr = m.G1
	*(*int32)(unsafe.Add(a, uint32(aUr+984164+zh+796))) = zj
	MN = DJ + MJ
	MO = DK + 1
	if MO != 728 {
		DJ = MN
		zh = zh + 4
		DK = MO
		goto uc
	}
	goto ug
uj:
	MV = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < MV {
		goto ep
	}
	MW = MV + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = MW
	if MW != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
ep:
	DN = 796
uk:
	aUt = m.G1
	aUu = *(*int32)(unsafe.Add(a, uint32(aUt+984164+DN)))
	aUv = m.Env.PyObject_Hash(m, aUu)
	a = m.M
	if aUv == -1 {
		goto az
	}
	MX = DN + 4
	if MX != 4068 {
		DN = MX
		goto uk
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1152921504606846976
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 1000000000000000000
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 1125899906842624
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 1000000000000000
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 1099511627776
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 1000000000000
	aUw = m.G1
	me = 0
	zl = -120
	DO = aUw + 631502
	DP = b + -128
ul:
	if 17 < uint32(me) {
		goto um
	}
	aUx = m.G1
	bVb = int64(*(*int8)(unsafe.Add(a, uint32(aUx+631520+me))))
	Du = bVb
bG:
	aUz = m.G1
	MY = m.Env.PyLong_FromLongLong(m, Du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aUz+984164+zl)+uint32(_consts[7]))) = MY
	if MY == 0 {
		goto az
	}
	MZ = zl + 4
	if MZ != 0 {
		me = me + 1
		zl = MZ
		DO = DO + 2
		DP = DP + 8
		goto ul
	}
	DQ = 0
	aUA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aUA != 0 {
		cs = DQ
		goto s
	}
	aUB = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = aUB
	M0 = 1
	sR = m.Env.PyTuple_Pack(m, M0, b)
	a = m.M
	if sR == 0 {
		goto un
	}
	M1 = m.G1
	M2 = Fn8864(m, 0, M1+863088, sR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(M1)+uint32(_consts[8]))) = M2
	M3 = *(*int32)(unsafe.Add(a, uint32(sR)))
	if 1073741823 < M3 {
		M5 = M2
		goto uo
	}
	M4 = M3 + -1
	*(*int32)(unsafe.Add(a, uint32(sR))) = M4
	if M4 != 0 {
		goto up
	}
	m.Env.X_Py_Dealloc(m, sR)
	a = m.M
up:
	aUC = m.G1
	aUD = *(*int32)(unsafe.Add(a, uint32(aUC)+uint32(_consts[8])))
	M5 = aUD
uo:
	if M5 != 0 {
		goto eq
	}
un:
	aUE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aUE == 0 {
		goto eq
	}
	aE = DQ
	aF = M0
	aG = 1
	goto f
ui:
	MU = zk + 4
	if MU != 0 {
		DL = DL + MQ
		zk = MU
		goto uh
	}
	goto uj
um:
	if !(19 < uint32(me)) {
		bVc = int64(*(*int16)(unsafe.Add(a, uint32(DO))))
		Du = bVc
		goto bG
	}
	if !(23 < uint32(me)) {
		aUy = m.G1
		bVd = int64(*(*int32)(unsafe.Add(a, uint32(aUy+631552+zl+40))))
		Du = bVd
		goto bG
	}
	bVe = *(*int64)(unsafe.Add(a, uint32(DP)))
	Du = bVe
	goto bG
s:
	aTD = 1
	aE = cs
	aF = aTD
	aG = aTD
	goto f
eq:
	aUF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aUF != 0 {
		cs = DQ
		goto s
	}
	DR = m.G1
	M6 = 0
	aUG = *(*int32)(unsafe.Add(a, uint32(DR)+uint32(_consts[8])))
	M7 = Fn8864(m, aUG, DR+863176, M6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(DR)+uint32(_consts[9]))) = M7
	if M7 != 0 {
		goto uq
	}
	aUH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aUH != 0 {
		cs = M6
		goto s
	}
uq:
	aUI = m.G1
	aUJ = *(*int32)(unsafe.Add(a, uint32(aUI)+uint32(_consts[10])))
	if aUJ == 0 {
		goto ur
	}
	M8 = 0
	DS = m.G1
	aUK = *(*int32)(unsafe.Add(a, uint32(DS)+uint32(_consts[0])))
	aUL = *(*int32)(unsafe.Add(a, uint32(DS)+uint32(_consts[11])))
	aUM = *(*int32)(unsafe.Add(a, uint32(DS)+uint32(_consts[12])))
	aUN = m.Env.PyObject_SetAttr(m, aUK, aUL, aUM)
	a = m.M
	if aUN < M8 {
		cs = M8
		goto s
	}
ur:
	DT = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if DT == 0 {
		M9 = 1
		aE = 0
		aF = M9
		aG = M9
		goto f
	}
	aUO = m.G1
	aUP = m.Env.PyDict_GetItemString(m, DT, aUO+24563)
	a = m.M
	if aUP != 0 {
		goto us
	}
	Na = 0
	Nb = m.G1
	aUQ = *(*int32)(unsafe.Add(a, uint32(Nb)+uint32(_consts[0])))
	aUR = m.Env.PyDict_SetItemString(m, DT, Nb+24563, aUQ)
	a = m.M
	if aUR < Na {
		cs = Na
		goto s
	}
us:
	Nc = 0
	aUS = Fn8865(m)
	a = m.M
	if aUS < Nc {
		cs = Nc
		goto s
	}
	Nd = 0
	aUT = Fn8866(m)
	a = m.M
	if aUT < Nd {
		cs = Nd
		goto s
	}
	Ne = 0
	aUU = Fn8867(m)
	a = m.M
	if aUU < Ne {
		cs = Ne
		goto s
	}
	aUV = m.G1
	Nf = m.G5
	*(*int32)(unsafe.Add(a, uint32(aUV)+uint32(_consts[13]))) = Nf
	zm = *(*int32)(unsafe.Add(a, uint32(Nf)))
	if zm < 1073741824 {
		goto ut
	}
	aUW = m.G1
	aUX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aUW)+uint32(_consts[14]))) = aUX
er:
	Nh = 0
	aU0 = Fn8868(m)
	a = m.M
	if aU0 < Nh {
		cs = Nh
		goto s
	}
	Ni = 0
	aU1 = Fn8869(m)
	a = m.M
	if aU1 < Ni {
		cs = Ni
		goto s
	}
	Nj = 0
	aU2 = Fn8870(m)
	a = m.M
	if aU2 < Nj {
		cs = Nj
		goto s
	}
	Nk = 0
	aU3 = Fn8871(m)
	a = m.M
	if aU3 < Nk {
		cs = Nk
		goto s
	}
	Nl = 0
	aU4 = Fn8872(m)
	a = m.M
	if aU4 < Nl {
		cs = Nl
		goto s
	}
	sS = 0
	aU5 = m.G1
	aU6 = *(*int32)(unsafe.Add(a, uint32(aU5)+uint32(_consts[15])))
	mf = Fn8873(m, aU6, sS, sS, sS, sS)
	a = m.M
	if mf != 0 {
		goto uu
	}
	aE = sS
	aF = 1
	aG = 5
	goto f
ut:
	aUY = m.G1
	Ng = m.G5
	*(*int32)(unsafe.Add(a, uint32(aUY)+uint32(_consts[14]))) = Ng
	*(*int32)(unsafe.Add(a, uint32(Ng))) = zm + 1
	if zm == 1073741823 {
		goto er
	}
	aUZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aUZ))) = zm + 2
	goto er
uu:
	Nm = 0
	Nn = m.G1
	aU7 = *(*int32)(unsafe.Add(a, uint32(Nn)+uint32(_consts[1])))
	aU8 = *(*int32)(unsafe.Add(a, uint32(Nn)+uint32(_consts[15])))
	aU9 = m.Env.PyDict_SetItem(m, aU7, aU8, mf)
	a = m.M
	if Nm <= aU9 {
		goto uv
	}
	cE = Nm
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
	aTg = Df
	aTh = 0
	aTi = Dg
	aTj = Dh
	aTk = Di
	aTl = Dj
uw:
	Mc = aTg
	Md = aTh
	Me = aTi
	Mf = 0
	Mg = aTj
	Mh = aTk
	Mi = aTl
es:
	aV = Mc
	aW = Md
	aX = Me
	aY = Mf
	aZ = Mg
	a0 = 0
	a1 = Mh
	a2 = Mi
i:
	aTm = 0
	D = aV
	E = aW
	A = aX
	F = aY
	G = aTm
	H = aZ
	I = a0
	J = a1
	K = a2
	L = aTm
c:
	aTn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aTn {
		goto et
	}
	aTo = aTn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aTo
	if aTo != 0 {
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
	aTp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aTp {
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
	aTq = aTp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aTq
	if aTq != 0 {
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
	aTt = 0
	aTu = l3
	aTv = 1
	aTw = l6
	aTx = l4
	aTy = l7
	aTz = l8
	aTA = l9
	aTB = ma
	aTC = mb
ux:
	p = aTt
	n = aTu
	w = aTv
	q = aTA
	x = aTw
	r = aTz
	s = aTx
	t = aTB
	u = aTC
	v = aTy
	goto b
d:
	aTr = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aTr {
		goto eu
	}
	aTs = aTr + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aTs
	if aTs != 0 {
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
	No = *(*int32)(unsafe.Add(a, uint32(mf)))
	if 1073741823 < No {
		goto ev
	}
	Np = No + -1
	*(*int32)(unsafe.Add(a, uint32(mf))) = Np
	if Np != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, mf)
	a = m.M
ev:
	sT = 0
	aVa = m.G1
	aVb = *(*int32)(unsafe.Add(a, uint32(aVa)+uint32(_consts[16])))
	mg = Fn8873(m, aVb, sT, sT, sT, sT)
	a = m.M
	if mg == 0 {
		aE = sT
		aF = 1
		aG = 6
		goto f
	}
	Nq = 0
	Nr = m.G1
	aVc = *(*int32)(unsafe.Add(a, uint32(Nr)+uint32(_consts[1])))
	aVd = *(*int32)(unsafe.Add(a, uint32(Nr)+uint32(_consts[17])))
	aVe = m.Env.PyDict_SetItem(m, aVc, aVd, mg)
	a = m.M
	if !(Nq <= aVe) {
		cE = Nq
		cF = mg
		cG = 6
		goto v
	}
	Ns = *(*int32)(unsafe.Add(a, uint32(mg)))
	if 1073741823 < Ns {
		goto ew
	}
	Nt = Ns + -1
	*(*int32)(unsafe.Add(a, uint32(mg))) = Nt
	if Nt != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, mg)
	a = m.M
ew:
	sU = 0
	aVf = m.G1
	aVg = *(*int32)(unsafe.Add(a, uint32(aVf)+uint32(_consts[18])))
	mh = Fn8873(m, aVg, sU, sU, sU, sU)
	a = m.M
	if mh == 0 {
		aE = sU
		aF = 1
		aG = 7
		goto f
	}
	Nu = 0
	Nv = m.G1
	aVh = *(*int32)(unsafe.Add(a, uint32(Nv)+uint32(_consts[1])))
	aVi = *(*int32)(unsafe.Add(a, uint32(Nv)+uint32(_consts[18])))
	aVj = m.Env.PyDict_SetItem(m, aVh, aVi, mh)
	a = m.M
	if !(Nu <= aVj) {
		cE = Nu
		cF = mh
		cG = 7
		goto v
	}
	Nw = *(*int32)(unsafe.Add(a, uint32(mh)))
	if 1073741823 < Nw {
		goto ex
	}
	Nx = Nw + -1
	*(*int32)(unsafe.Add(a, uint32(mh))) = Nx
	if Nx != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, mh)
	a = m.M
ex:
	sV = 0
	aVk = m.G1
	aVl = *(*int32)(unsafe.Add(a, uint32(aVk)+uint32(_consts[19])))
	mi = Fn8873(m, aVl, sV, sV, sV, sV)
	a = m.M
	if mi == 0 {
		aE = sV
		aF = 1
		aG = 8
		goto f
	}
	Ny = 0
	Nz = m.G1
	aVm = *(*int32)(unsafe.Add(a, uint32(Nz)+uint32(_consts[1])))
	aVn = *(*int32)(unsafe.Add(a, uint32(Nz)+uint32(_consts[19])))
	aVo = m.Env.PyDict_SetItem(m, aVm, aVn, mi)
	a = m.M
	if !(Ny <= aVo) {
		cE = Ny
		cF = mi
		cG = 8
		goto v
	}
	NA = *(*int32)(unsafe.Add(a, uint32(mi)))
	if 1073741823 < NA {
		goto ey
	}
	NB = NA + -1
	*(*int32)(unsafe.Add(a, uint32(mi))) = NB
	if NB != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, mi)
	a = m.M
ey:
	sW = 0
	aVp = m.G1
	aVq = *(*int32)(unsafe.Add(a, uint32(aVp)+uint32(_consts[20])))
	mj = Fn8873(m, aVq, sW, sW, sW, sW)
	a = m.M
	if mj == 0 {
		aE = sW
		aF = 1
		aG = 9
		goto f
	}
	NC = 0
	ND = m.G1
	aVr = *(*int32)(unsafe.Add(a, uint32(ND)+uint32(_consts[1])))
	aVs = *(*int32)(unsafe.Add(a, uint32(ND)+uint32(_consts[20])))
	aVt = m.Env.PyDict_SetItem(m, aVr, aVs, mj)
	a = m.M
	if !(NC <= aVt) {
		cE = NC
		cF = mj
		cG = 9
		goto v
	}
	NE = *(*int32)(unsafe.Add(a, uint32(mj)))
	if 1073741823 < NE {
		goto ez
	}
	NF = NE + -1
	*(*int32)(unsafe.Add(a, uint32(mj))) = NF
	if NF != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, mj)
	a = m.M
ez:
	zn = m.G1
	aVu = *(*int32)(unsafe.Add(a, uint32(zn)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aVu
	aVv = *(*int32)(unsafe.Add(a, uint32(zn)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aVv
	aVw = *(*int32)(unsafe.Add(a, uint32(zn)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aVw
	DU = 0
	aVx = *(*int32)(unsafe.Add(a, uint32(zn)+uint32(_consts[24])))
	mk = Fn8873(m, aVx, b+64, 3, DU, DU)
	a = m.M
	if mk == 0 {
		aE = DU
		aF = 1
		aG = 10
		goto f
	}
	NG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = NG
	DV = m.G1
	aVy = *(*int32)(unsafe.Add(a, uint32(DV)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aVy
	aVz = *(*int32)(unsafe.Add(a, uint32(DV)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aVz
	aVA = *(*int32)(unsafe.Add(a, uint32(DV)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aVA
	NH = NG
uy:
	aVB = *(*int32)(unsafe.Add(a, uint32(b+64+NH<<2)))
	ml = Fn8874(m, mk, aVB)
	a = m.M
	if ml == 0 {
		goto eA
	}
	aVC = m.G1
	aVD = *(*int32)(unsafe.Add(a, uint32(aVC)+uint32(_consts[1])))
	aVE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aVF = *(*int32)(unsafe.Add(a, uint32(b+64+aVE<<2)))
	aVG = m.Env.PyDict_SetItem(m, aVD, aVF, ml)
	a = m.M
	if aVG < 0 {
		goto eA
	}
	NI = *(*int32)(unsafe.Add(a, uint32(ml)))
	if 1073741823 < NI {
		goto eB
	}
	NJ = NI + -1
	*(*int32)(unsafe.Add(a, uint32(ml))) = NJ
	if NJ != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, ml)
	a = m.M
eB:
	NK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	NL = NK + 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = NL
	if NK < 2 {
		NH = NL
		goto uy
	}
	NM = *(*int32)(unsafe.Add(a, uint32(mk)))
	if 1073741823 < NM {
		goto eC
	}
	NN = NM + -1
	*(*int32)(unsafe.Add(a, uint32(mk))) = NN
	if NN != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, mk)
	a = m.M
eC:
	NO = m.G1
	aVH = *(*int32)(unsafe.Add(a, uint32(NO)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aVH
	NP = *(*int32)(unsafe.Add(a, uint32(NO)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = NP
	DW = 0
	mm = Fn8873(m, NP, b+64, 2, DW, DW)
	a = m.M
	if mm != 0 {
		goto uz
	}
	aE = DW
	aF = 1
	aG = 11
	goto f
h:
	aTf = 0
	aTg = aR
	aTh = aS
	aTi = aT
	aTj = aU
	aTk = aTf
	aTl = aTf
	goto uw
eD:
	aR = aTd
	aS = aTe
	aT = mo
	aU = 12
	goto h
ae:
	aTc = 0
	Dk = y6
	Dl = y7
	Dm = y8
	Dn = y9
	Do = aTc
	Dp = aTc
	Dq = za
	goto bw
j:
	aTb = 0
	y6 = aTb
	y7 = a5
	y8 = aTb
	y9 = a6
	za = a7
	goto ae
eE:
	De = 0
	D = aS5
	E = De
	A = aS6
	F = De
	G = aS7
	H = aS8
	I = De
	J = aS9
	K = aTa
	L = De
	goto c
eF:
	aS5 = aS0
	aS6 = aS1
	aS7 = aS2
	aS8 = aS3
	aS9 = 0
	aTa = aS4
	goto eE
aA:
	aS0 = Da
	aS1 = Db
	aS2 = Dc
	aS3 = Dd
	aS4 = 0
	goto eF
eG:
	aSZ = 0
	D = aSR
	E = aSS
	A = aST
	F = aSZ
	G = aSU
	H = aSV
	I = aSZ
	J = aSW
	K = aSX
	L = aSY
	goto c
bI:
	aSQ = 0
	aSR = L6
	aSS = Ma
	aST = b6
	aSU = bj
	aSV = Mb
	aSW = aSQ
	aSX = aSQ
	aSY = aO
	goto eG
eH:
	aSR = aSJ
	aSS = 0
	aST = aSK
	aSU = aSL
	aSV = aSM
	aSW = aSN
	aSX = aSO
	aSY = aSP
	goto eG
p:
	aSJ = cg
	aSK = ch
	aSL = ci
	aSM = cj
	aSN = 0
	aSO = ck
	aSP = cl
	goto eH
eI:
	aSI = 0
	cg = aSI
	ch = b6
	ci = bj
	cj = s2
	ck = aSI
	cl = aO
	goto p
eJ:
	L6 = gp
	Ma = aSH
	Mb = s2
	goto bI
eK:
	L6 = gq
	Ma = aSG
	Mb = 145
	goto bI
eL:
	L4 = 0
	D = aSD
	E = aSE
	A = b6
	F = L4
	G = bj
	H = aSF
	I = gr
	J = L4
	K = L4
	L = aO
	goto c
eM:
	aSD = 0
	aSE = aSC
	aSF = 122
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
	bV = Rt
	bW = gt
	bX = 151
	goto n
bJ:
	aR = 0
	aS = L3
	aT = bk
	aU = 157
	goto h
aB:
	C9 = 0
	Mc = C9
	Md = C9
	Me = bk
	Mf = C8
	Mg = 157
	Mh = C9
	Mi = C9
	goto es
bK:
	C7 = 0
	aV = C7
	aW = C7
	aX = bk
	aY = L0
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
	bV = aSB
	bW = es
	bX = 244
	goto n
W:
	aSA = 0
	p = sH
	n = b
	w = sI
	q = sJ
	x = sK
	r = sL
	s = aSA
	t = sM
	u = aSA
	v = sN
	goto b
bL:
	sH = LU
	sI = LV
	sJ = LW
	sK = LX
	sL = LY
	sM = 0
	sN = LZ
	goto W
X:
	aSz = 0
	LU = aSz
	LV = sD
	LW = sE
	LX = sF
	LY = aSz
	LZ = sG
	goto bL
bM:
	y4 = 0
	p = y4
	n = b
	w = LQ
	q = y4
	x = LR
	r = y4
	s = y4
	t = y4
	u = LS
	v = LT
	goto b
eP:
	aSy = 0
	aV = aSs
	aW = aSy
	aX = aSt
	aY = aSy
	aZ = aSu
	a0 = aSv
	a1 = aSw
	a2 = aSx
	goto i
eQ:
	LP = 0
	aSs = LP
	aSt = aSp
	aSu = aSq
	aSv = aSr
	aSw = LP
	aSx = LP
	goto eP
eR:
	aSo = 0
	p = aSh
	n = b
	w = aSi
	q = aSj
	x = aSk
	r = aSl
	s = aSm
	t = aSo
	u = aSo
	v = aSn
	goto b
bN:
	aSg = 0
	aSh = aSg
	aSi = LK
	aSj = LL
	aSk = LM
	aSl = aSg
	aSm = LN
	aSn = LO
	goto eR
eS:
	sC = 0
	c = gw
	d = b
	e = sC
	f = aSf
	g = 306
	h = sC
	i = sC
	j = sC
	k = sC
	l = sC
	goto a
eT:
	aSf = 0
	goto eS
eU:
	aSe = 0
	p = aR7
	n = b
	w = aR8
	q = aR9
	x = aSa
	r = aSb
	s = aSc
	t = aSd
	u = aSe
	v = aSe
	goto b
eV:
	aR7 = aR1
	aR8 = aR2
	aR9 = aR3
	aSa = aR4
	aSb = aR5
	aSc = aR6
	aSd = 0
	goto eU
eW:
	aR1 = aRW
	aR2 = aRX
	aR3 = aRY
	aR4 = aRZ
	aR5 = 0
	aR6 = aR0
	goto eV
aC:
	aRW = 0
	aRX = C2
	aRY = C3
	aRZ = C4
	aR0 = C5
	goto eW
eX:
	p = aRO
	n = b
	w = aRP
	q = aRQ
	x = aRR
	r = aRS
	s = aRV
	t = aRT
	u = aRU
	v = 0
	goto b
z:
	C1 = 0
	aRO = C1
	aRP = el
	aRQ = C1
	aRR = em
	aRS = C1
	aRT = C1
	aRU = en
	aRV = eo
	goto eX
Y:
	LJ = 0
	Mc = sy
	Md = LJ
	Me = sz
	Mf = sA
	Mg = sB
	Mh = LJ
	Mi = LJ
	goto es
eY:
	sy = aRN
	sz = iX
	sA = Es
	sB = 368
	goto Y
eZ:
	aRN = 0
	goto eY
A:
	aRM = 0
	D = ed
	E = ee
	A = ef
	F = eg
	G = aRM
	H = eh
	I = aRM
	J = ei
	K = ej
	L = ek
	goto c
e0:
	LI = 0
	ed = aRH
	ee = LI
	ef = aRI
	eg = LI
	eh = aRJ
	ei = LI
	ej = aRK
	ek = aRL
	goto A
bO:
	aRH = LE
	aRI = LF
	aRJ = LG
	aRK = 0
	aRL = LH
	goto e0
e1:
	C0 = 0
	D = bl
	E = C0
	A = a8
	F = aRG
	G = gA
	H = ni
	I = C0
	J = C0
	K = C0
	L = ay
	goto c
B:
	LD = 0
	ed = d8
	ee = LD
	ef = d9
	eg = LD
	eh = ea
	ei = LD
	ej = eb
	ek = ec
	goto A
e2:
	CZ = 0
	D = bl
	E = CZ
	A = a8
	F = aRF
	G = gB
	H = 413
	I = CZ
	J = CZ
	K = CZ
	L = ay
	goto c
bP:
	LC = 0
	ed = Lx
	ee = LC
	ef = Ly
	eg = Lz
	eh = LA
	ei = LC
	ej = LC
	ek = LB
	goto A
bQ:
	CY = 0
	D = bl
	E = CY
	A = a8
	F = Lw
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
	Lv = 0
	Q = b
	R = aRz
	S = aRA
	N = aRB
	T = aRC
	U = Lv
	V = aRD
	W = aRE
	X = Lv
	Y = Lv
	goto d
bR:
	aRy = 0
	aRz = Lr
	aRA = Ls
	aRB = Lt
	aRC = Lu
	aRD = aRy
	aRE = aRy
	goto e3
e4:
	sx = 0
	c = ev
	d = b
	e = sx
	f = aRx
	g = 537
	h = sx
	i = sx
	j = sx
	k = sx
	l = sx
	goto a
e5:
	bV = aRw
	bW = ew
	bX = 568
	goto n
e6:
	Q = b
	R = aRp
	S = 0
	N = cH
	T = aRq
	U = aRr
	V = aRs
	W = aRt
	X = aRu
	Y = aRv
	goto d
aE:
	y2 = 0
	aRp = CU
	aRq = 669
	aRr = y2
	aRs = y2
	aRt = y2
	aRu = y2
	aRv = y2
	goto e6
e7:
	CT = 0
	aRp = aRn
	aRq = aRo
	aRr = ct
	aRs = CT
	aRt = CT
	aRu = CT
	aRv = CT
	goto e6
aF:
	aRn = CS
	aRo = 669
	goto e7
e8:
	aRm = 0
	p = aRf
	n = b
	w = aRg
	q = aRh
	x = aRi
	r = aRj
	s = aRl
	t = aRm
	u = aRm
	v = aRk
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
	F = aRe
	G = B
	H = 736
	I = gJ
	J = CQ
	K = CQ
	L = ap
	goto c
bS:
	CP = 0
	D = Lo
	E = CP
	A = ax
	F = Lp
	G = B
	H = Lq
	I = CP
	J = CP
	K = CP
	L = ap
	goto c
bT:
	y1 = 0
	aRO = y1
	aRP = O
	aRQ = y1
	aRR = gL
	aRS = y1
	aRT = y1
	aRU = y1
	aRV = aJ
	goto eX
C:
	Lx = 0
	Ly = bn
	Lz = d7
	LA = 759
	LB = aJ
	goto bP
fa:
	bV = Y0
	bW = gM
	bX = 844
	goto n
fb:
	CO = 0
	l3 = b
	l4 = aRa
	l5 = aRb
	l6 = aRc
	l7 = aRd
	l8 = CO
	l9 = CO
	ma = CO
	mb = CO
	goto ad
bU:
	sy = 0
	sz = cI
	sA = Ln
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
	aQ9 = 0
	gf = aQ9
	gg = bF
	gh = aQ9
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
	x = ZO
	r = sv
	s = sv
	t = sv
	u = sv
	v = cJ
	goto b
fc:
	yX = 0
	Q = b
	R = aQ7
	S = yX
	N = cw
	T = aQ8
	U = cJ
	V = yX
	W = yX
	X = yX
	Y = yX
	goto d
aG:
	aQ7 = CN
	aQ8 = 868
	goto fc
q:
	aQ6 = 0
	at = aQ6
	au = ce
	av = aQ6
	aw = cf
	goto e
aH:
	aQ5 = 0
	d8 = aQ5
	d9 = cx
	ea = 887
	eb = aQ5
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
	Lm = 0
	dc = Lm
	dd = iI
	de = Lm
	df = iJ
	dg = Lm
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
	L = Ll
	goto c
ai:
	Lk = 0
	Df = Lk
	Dg = ah
	Dh = yW
	Di = Lk
	Dj = Lk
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
	Lj = 0
	aS5 = Lj
	aS6 = ah
	aS7 = aQ3
	aS8 = aQ4
	aS9 = Lj
	aTa = Lj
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
	aQ2 = 0
	d8 = aQ2
	d9 = ah
	ea = EU
	eb = aQ2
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
	L = aQ1
	goto c
ff:
	d8 = aQZ
	d9 = bo
	ea = 1053
	eb = 0
	ec = aQ0
	goto B
D:
	aQZ = 0
	aQ0 = d6
	goto ff
w:
	aQZ = bc
	aQ0 = c1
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
	aQY = 0
	D = lU
	E = lV
	A = lW
	F = aQY
	G = aQY
	H = lX
	I = lY
	J = lZ
	K = l1
	L = l2
	goto c
bX:
	aQX = 0
	lU = Ld
	lV = aQX
	lW = Le
	lX = Lf
	lY = Lg
	lZ = aQX
	l1 = Lh
	l2 = Li
	goto S
aa:
	Ld = si
	Le = sj
	Lf = sk
	Lg = sl
	Lh = 0
	Li = sm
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
	aSs = sc
	aSt = sd
	aSu = se
	aSv = sf
	aSw = sg
	aSx = 0
	goto eP
bY:
	aQW = 0
	sc = aQW
	sd = La
	se = Lb
	sf = Lc
	sg = aQW
	goto ab
fi:
	CC = 0
	c = jd
	d = b
	e = aQT
	f = aQU
	g = adP
	h = aQV
	i = CC
	j = CC
	k = CC
	l = CC
	goto a
fj:
	aQS = 0
	aQT = aQS
	aQU = aQR
	aQV = aQS
	goto fi
fk:
	aQR = je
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
	e = aQN
	f = aQO
	g = aQP
	h = aQQ
	i = Cx
	j = Cx
	k = Cx
	l = Cx
	goto a
al:
	aQN = yL
	aQO = yM
	aQP = yN
	aQQ = 0
	goto fn
bZ:
	aQM = 0
	yL = aQM
	yM = aQM
	yN = K9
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
	ec = aQL
	goto B
fq:
	d8 = C
	d9 = cL
	ea = 1317
	eb = 0
	ec = aQK
	goto B
fr:
	Cw = 0
	c = C
	d = b
	e = aQH
	f = aQI
	g = 1324
	h = aQJ
	i = Cw
	j = Cw
	k = Cw
	l = Cw
	goto a
aR:
	aQG = 0
	aQH = aQG
	aQI = aQG
	aQJ = dw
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
	e = aQE
	f = aQF
	g = Fi
	h = yK
	i = yK
	j = yK
	k = yK
	l = yK
	goto a
fu:
	aQE = jy
	aQF = aQD
	goto ft
fv:
	Q = b
	R = aQw
	S = 0
	N = jz
	T = aQx
	U = aQy
	V = aQz
	W = aQA
	X = aQB
	Y = aQC
	goto d
fw:
	Cu = 0
	aQw = aQu
	aQx = aQv
	aQy = jA
	aQz = Cu
	aQA = Cu
	aQB = Cu
	aQC = Cu
	goto fv
fx:
	c = g3
	d = b
	e = aQo
	f = aQp
	g = Fk
	h = aQq
	i = aQr
	j = 0
	k = aQs
	l = aQt
	goto a
fy:
	Ct = 0
	aQo = Ct
	aQp = aQn
	aQq = Ct
	aQr = jB
	aQs = Ct
	aQt = Ct
	goto fx
fz:
	yJ = 0
	Q = b
	R = aQl
	S = jC
	N = g4
	T = aQm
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
	K8 = 0
	Cl = aQg
	Cm = K8
	Cn = aQh
	Co = K8
	Cp = aQi
	Cq = aQj
	Cr = aQk
	Cs = K8
	goto aU
fB:
	Ck = 0
	c = o0
	d = b
	e = aQd
	f = aQe
	g = 1445
	h = aQf
	i = Ck
	j = Ck
	k = Ck
	l = Ck
	goto a
fC:
	aQc = 0
	aQd = aQc
	aQe = aQb
	aQf = aQc
	goto fB
fD:
	K7 = 0
	sH = K7
	sI = bp
	sJ = K7
	sK = aP8
	sL = K7
	sM = aP9
	sN = aQa
	goto W
t:
	K6 = 0
	dc = K6
	dd = cp
	de = K6
	df = cq
	dg = K6
	dh = cr
	goto y
fE:
	yI = 0
	Q = b
	R = aP6
	S = yI
	N = eS
	T = aP7
	U = ac
	V = yI
	W = yI
	X = yI
	Y = yI
	goto d
fF:
	aP6 = aP5
	aP7 = 1522
	goto fE
fG:
	yH = 0
	Q = b
	R = aP3
	S = yH
	N = dB
	T = aP4
	U = ac
	V = yH
	W = yH
	X = yH
	Y = yH
	goto d
b0:
	aP3 = K5
	aP4 = 1526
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
	K4 = 0
	LU = K4
	LV = K1
	LW = K4
	LX = K2
	LY = K4
	LZ = K3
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
	aP2 = 0
	f6 = f3
	f7 = f4
	f8 = aP2
	f9 = aP2
	ga = f5
	goto H
P:
	aP1 = 0
	f3 = aP1
	f4 = iH
	f5 = aP1
	goto I
b3:
	f3 = eX
	f4 = Fq
	f5 = 0
	goto I
fJ:
	K0 = 0
	f6 = K0
	f7 = Ft
	f8 = hb
	f9 = K0
	ga = K0
	goto H
b4:
	f3 = e0
	f4 = Fv
	f5 = 0
	goto I
fK:
	KZ = 0
	f6 = KZ
	f7 = Fy
	f8 = hc
	f9 = KZ
	ga = KZ
	goto H
fL:
	f3 = hd
	f4 = FA
	f5 = 0
	goto I
fM:
	KY = 0
	f6 = KY
	f7 = FD
	f8 = he
	f9 = KY
	ga = KY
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
	f = aPW
	g = 1584
	h = aPX
	i = aPY
	j = 0
	k = aPZ
	l = aP0
	goto a
x:
	aPV = 0
	c = cU
	d = b
	e = cV
	f = cW
	g = cX
	h = cY
	i = cZ
	j = aPV
	k = aPV
	l = c0
	goto a
fP:
	KX = 0
	cU = aP
	cV = aA
	cW = KX
	cX = aPU
	cY = KX
	cZ = an
	c0 = KX
	goto x
fQ:
	aPT = 0
	cU = aP
	cV = aA
	cW = aPT
	cX = FO
	cY = hh
	cZ = an
	c0 = aPT
	goto x
b5:
	aPS = 0
	cU = aP
	cV = aA
	cW = KV
	cX = KW
	cY = aPS
	cZ = an
	c0 = aPS
	goto x
aW:
	KV = dD
	KW = z6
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
	x = alB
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
	aRz = KT
	aRA = aK
	aRB = as
	aRC = KU
	aRD = a4
	aRE = 0
	goto e3
fS:
	KT = 0
	KU = 1764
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
	KT = 0
	KU = 1808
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
	aPR = 0
	c = ak
	d = b
	e = aPN
	f = bO
	g = aPO
	h = aPP
	i = b7
	j = aPR
	k = aPR
	l = aPQ
	goto a
ca:
	aPN = KQ
	aPO = KR
	aPP = 0
	aPQ = KS
	goto fV
aY:
	aPM = 0
	aPN = Cf
	aPO = Cg
	aPP = aPM
	aPQ = aPM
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
	KP = 0
	c = ak
	d = b
	e = aPK
	f = bO
	g = 1879
	h = aPL
	i = b7
	j = KP
	k = KP
	l = KP
	goto a
fX:
	aPK = aPJ
	aPL = 0
	goto fW
fY:
	aPJ = 0
	goto fX
fZ:
	Cd = 0
	c = ak
	d = b
	e = aPI
	f = bO
	g = 1882
	h = Cd
	i = b7
	j = Cd
	k = Cd
	l = Cd
	goto a
f0:
	aPI = hr
	goto fZ
f1:
	Cc = 0
	D = ak
	E = aPF
	A = aPG
	F = Cc
	G = bO
	H = aPH
	I = Cc
	J = b7
	K = Cc
	L = Cc
	goto c
f2:
	Cb = 0
	D = ak
	E = Cb
	A = aPC
	F = Cb
	G = bO
	H = aPD
	I = Cb
	J = b7
	K = Cb
	L = aPE
	goto c
f3:
	aPC = hs
	aPD = 1885
	aPE = aPB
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
	aPC = ht
	aPD = 1898
	aPE = aPA
	goto f2
f5:
	c = aL
	d = b
	e = aPt
	f = aPu
	g = aPv
	h = aPw
	i = aPx
	j = 0
	k = aPy
	l = aPz
	goto a
f6:
	aPt = aPo
	aPu = aPp
	aPv = aPq
	aPw = aPr
	aPx = a3
	aPy = 0
	aPz = aPs
	goto f5
cd:
	aPn = 0
	aPo = KN
	aPp = KO
	aPq = Al
	aPr = aPn
	aPs = aPn
	goto f6
f7:
	aPm = 0
	aPo = P
	aPp = aPm
	aPq = aPk
	aPr = aPm
	aPs = aPl
	goto f6
f8:
	aPk = Al
	aPl = 0
	goto f7
ce:
	KN = P
	KO = ff
	goto cd
f9:
	aPj = 0
	c = aL
	d = b
	e = P
	f = aPg
	g = 1927
	h = aPh
	i = a3
	j = aPj
	k = aPj
	l = aPi
	goto a
ga:
	aPf = 0
	aPg = aPe
	aPh = aPf
	aPi = aPf
	goto f9
gb:
	aPd = 0
	c = aL
	d = b
	e = P
	f = aPa
	g = 1930
	h = aPb
	i = a3
	j = aPd
	k = aPd
	l = aPc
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
	f = KH
	g = KI
	h = KJ
	i = KK
	j = 0
	k = KL
	l = KM
	goto a
gf:
	KG = 0
	KH = aO9
	KI = Gl
	KJ = KG
	KK = bP
	KL = KG
	KM = KG
	goto cg
am:
	KF = 0
	KH = aB
	KI = yE
	KJ = KF
	KK = KF
	KL = KF
	KM = yF
	goto cg
gg:
	c = hy
	d = b
	e = cO
	f = aB
	g = 1955
	h = aO5
	i = aO6
	j = 0
	k = aO7
	l = aO8
	goto a
gh:
	aO4 = 0
	aO5 = aO2
	aO6 = aO4
	aO7 = aO4
	aO8 = aO3
	goto gg
gi:
	KE = 0
	aO5 = KE
	aO6 = hz
	aO7 = KE
	aO8 = KE
	goto gg
m:
	KD = 0
	c = bz
	d = b
	e = bA
	f = bB
	g = bC
	h = bD
	i = KD
	j = KD
	k = KD
	l = bE
	goto a
ch:
	bz = Ky
	bA = Kz
	bB = KA
	bC = KB
	bD = 0
	bE = KC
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
	e = aOY
	f = am
	g = 1974
	h = y
	i = aOZ
	j = 0
	k = aO0
	l = aO1
	goto a
gk:
	aOX = 0
	aOY = aOV
	aOZ = aOX
	aO0 = aOX
	aO1 = aOW
	goto gj
gl:
	aOV = hA
	aOW = 0
	goto gk
ci:
	c = aq
	d = b
	e = Ku
	f = am
	g = 1983
	h = y
	i = Kv
	j = 0
	k = Kw
	l = Kx
	goto a
gm:
	aOU = 0
	Ku = aOS
	Kv = aOU
	Kw = aOU
	Kx = aOT
	goto ci
a0:
	Kt = 0
	Ku = Kt
	Kv = dG
	Kw = Kt
	Kx = Kt
	goto ci
cj:
	c = aq
	d = b
	e = Kp
	f = am
	g = 1992
	h = y
	i = Kq
	j = 0
	k = Kr
	l = Ks
	goto a
gn:
	aOR = 0
	Kp = aOP
	Kq = aOR
	Kr = aOR
	Ks = aOQ
	goto cj
a1:
	Ko = 0
	Kp = Ko
	Kq = dH
	Kr = Ko
	Ks = Ko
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
	L = aOO
	goto c
gq:
	c = aq
	d = b
	e = aOK
	f = am
	g = 1997
	h = y
	i = aOL
	j = 0
	k = aOM
	l = aON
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
	Kn = 0
	B1 = Kn
	B2 = fn
	B3 = Kn
	B4 = Kn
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
	Km = 0
	BX = Km
	BY = fo
	BZ = Km
	B0 = Km
	goto a3
gr:
	c = aq
	d = b
	e = aOG
	f = am
	g = 2031
	h = y
	i = aOH
	j = 0
	k = aOI
	l = aOJ
	goto a
gs:
	Kl = 0
	aOG = aOF
	aOH = Kl
	aOI = Kl
	aOJ = Kl
	goto gr
cm:
	aOF = fp
	goto gs
a4:
	aOE = 0
	cU = BS
	cV = aOE
	cW = BT
	cX = BU
	cY = BV
	cZ = BW
	c0 = aOE
	goto x
gt:
	Kk = 0
	cU = ao
	cV = Kk
	cW = Kk
	cX = aOD
	cY = al
	cZ = z
	c0 = Kk
	goto x
gu:
	BS = ao
	BT = hH
	BU = pE
	BV = al
	BW = z
	goto a4
gv:
	aOC = 0
	c = ao
	d = b
	e = aOA
	f = ag
	g = 2108
	h = al
	i = z
	j = aOC
	k = aOC
	l = aOB
	goto a
u:
	aOz = 0
	aOA = aOz
	aOB = aOz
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
	Kj = 0
	D = ao
	E = Kj
	A = f1
	F = Kj
	G = ag
	H = 2108
	I = al
	J = z
	K = Kj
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
	aOy = 0
	Cl = ao
	Cm = aOy
	Cn = aOv
	Co = al
	Cp = z
	Cq = aOw
	Cr = aOx
	Cs = aOy
	goto aU
U:
	aOv = lR
	aOw = 0
	aOx = lS
	goto gw
gx:
	Ki = 0
	D = ao
	E = Ki
	A = hL
	F = Ki
	G = Ki
	H = aOt
	I = al
	J = z
	K = aOu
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
	aOs = 0
	aV = yy
	aW = aOs
	aX = yz
	aY = aOs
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
	x = auS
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
	e = aOp
	f = aOq
	g = 2242
	h = aOr
	i = BM
	j = BM
	k = BM
	l = BM
	goto a
gz:
	Kh = 0
	p = aOm
	n = b
	w = Z
	q = aOn
	x = avi
	r = aOo
	s = Kh
	t = Kh
	u = Kh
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
	x = avX
	r = ba
	s = yx
	t = yx
	u = yx
	v = dO
	goto b
gB:
	aOl = 0
	dc = aOl
	dd = Z
	de = aOl
	df = aOj
	dg = ba
	dh = aOk
	goto y
gC:
	yw = 0
	p = yw
	n = b
	w = Z
	q = yw
	x = awa
	r = ba
	s = yw
	t = yw
	u = yw
	v = hT
	goto b
ac:
	aOi = 0
	gf = aOi
	gg = Z
	gh = aOi
	gi = awp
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
	e = aOc
	f = aOd
	g = 2316
	h = aOe
	i = aOf
	j = 0
	k = aOg
	l = aOh
	goto a
co:
	c = bQ
	d = b
	e = Kb
	f = Kc
	g = 2325
	h = Kd
	i = Ke
	j = 0
	k = Kf
	l = Kg
	goto a
gE:
	aOb = 0
	Kb = aN7
	Kc = aN8
	Kd = aN9
	Ke = aOb
	Kf = aOa
	Kg = aOb
	goto co
bb:
	yv = 0
	Kb = yv
	Kc = yv
	Kd = yv
	Ke = dQ
	Kf = yv
	Kg = yv
	goto co
gF:
	c = bQ
	d = b
	e = aN1
	f = aN2
	g = 2338
	h = aN3
	i = aN4
	j = 0
	k = aN5
	l = aN6
	goto a
gG:
	yu = 0
	aN1 = yu
	aN2 = yu
	aN3 = yu
	aN4 = hY
	aN5 = yu
	aN6 = yu
	goto gF
cp:
	c = bR
	d = b
	e = J5
	f = J6
	g = 2344
	h = J7
	i = J8
	j = 0
	k = J9
	l = Ka
	goto a
gH:
	J4 = 0
	J5 = aNY
	J6 = aNZ
	J7 = aN0
	J8 = J4
	J9 = J4
	Ka = J4
	goto cp
bc:
	aNX = 0
	aNY = aNX
	aNZ = aNX
	aN0 = dR
	goto gH
gI:
	c = bR
	d = b
	e = aNR
	f = aNS
	g = 2357
	h = aNT
	i = aNU
	j = 0
	k = aNV
	l = aNW
	goto a
gJ:
	yt = 0
	aNR = yt
	aNS = yt
	aNT = h0
	aNU = yt
	aNV = yt
	aNW = yt
	goto gI
cq:
	c = bS
	d = b
	e = JY
	f = JZ
	g = 2363
	h = J0
	i = J1
	j = 0
	k = J2
	l = J3
	goto a
gK:
	aNQ = 0
	JY = aNM
	JZ = aNN
	J0 = aNO
	J1 = aNQ
	J2 = aNP
	J3 = aNQ
	goto cq
bd:
	ys = 0
	JY = ys
	JZ = ys
	J0 = ys
	J1 = dS
	J2 = ys
	J3 = ys
	goto cq
gL:
	c = bS
	d = b
	e = aNG
	f = aNH
	g = 2376
	h = aNI
	i = aNJ
	j = 0
	k = aNK
	l = aNL
	goto a
gM:
	yr = 0
	aNG = yr
	aNH = yr
	aNI = yr
	aNJ = h2
	aNK = yr
	aNL = yr
	goto gL
cr:
	c = bT
	d = b
	e = JS
	f = JT
	g = 2382
	h = JU
	i = JV
	j = 0
	k = JW
	l = JX
	goto a
gN:
	JR = 0
	JS = aND
	JT = aNE
	JU = aNF
	JV = JR
	JW = JR
	JX = JR
	goto cr
be:
	aNC = 0
	aND = aNC
	aNE = aNC
	aNF = dT
	goto gN
gO:
	c = bT
	d = b
	e = aNw
	f = aNx
	g = 2395
	h = aNy
	i = aNz
	j = 0
	k = aNA
	l = aNB
	goto a
gP:
	yq = 0
	aNw = yq
	aNx = yq
	aNy = h4
	aNz = yq
	aNA = yq
	aNB = yq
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
	E = JO
	A = JP
	F = BF
	G = aC
	H = JQ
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
	e = aNr
	f = bd
	g = 2439
	h = aNs
	i = aNt
	j = 0
	k = aNu
	l = aNv
	goto a
gS:
	JN = 0
	aNr = aNp
	aNs = aNq
	aNt = JN
	aNu = JN
	aNv = JN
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
	JM = 0
	D = JI
	E = JJ
	A = JK
	F = JM
	G = bd
	H = JL
	I = bx
	J = aD
	K = JM
	L = JM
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
	R = JB
	S = 0
	N = b0
	T = JC
	U = JD
	V = JE
	W = JF
	X = JG
	Y = JH
	goto d
gU:
	JA = 0
	c = aI
	d = b
	e = JA
	f = aNn
	g = 2482
	h = bU
	i = bb
	j = JA
	k = aNo
	l = JA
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
	aNm = 0
	aV = aI
	aW = Jx
	aX = Jy
	aY = aNm
	aZ = Jz
	a0 = bU
	a1 = bb
	a2 = aNm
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
	aNl = 0
	gf = aNl
	gg = o
	gh = aNl
	gi = aNj
	gj = aNk
	goto L
gX:
	yp = 0
	p = yp
	n = b
	w = o
	q = yp
	x = HF
	r = ab
	s = yp
	t = yp
	u = yp
	v = ii
	goto b
bh:
	aNi = 0
	dc = aNi
	dd = o
	de = aNi
	df = Bs
	dg = ab
	dh = Bt
	goto y
cC:
	Bs = Jw
	Bt = 0
	goto bh
bi:
	yo = 0
	p = yo
	n = b
	w = o
	q = yo
	x = aB2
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
	x = aCj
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
	x = aCz
	r = ab
	s = ym
	t = ym
	u = ym
	v = ij
	goto b
gZ:
	aNh = 0
	cU = dX
	cV = aNg
	cW = HL
	cX = HM
	cY = aNh
	cZ = ab
	c0 = aNh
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
	aNf = 0
	dc = aNf
	dd = o
	de = aNf
	df = yk
	dg = aa
	dh = yl
	goto y
g1:
	yk = aNe
	yl = 0
	goto ap
bm:
	yj = 0
	p = yj
	n = b
	w = o
	q = yj
	x = aDi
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
	x = aDy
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
	e = aNb
	f = aNc
	g = 2895
	h = aNd
	i = Br
	j = Br
	k = Br
	l = Br
	goto a
cF:
	Jv = 0
	aNb = Jv
	aNc = Jv
	aNd = Jv
	goto g4
g5:
	Bq = 0
	c = aj
	d = b
	e = aM8
	f = aM9
	g = 2929
	h = aNa
	i = Bq
	j = Bq
	k = Bq
	l = Bq
	goto a
bo:
	Ju = 0
	aM8 = Ju
	aM9 = Ju
	aNa = Ju
	goto g5
g6:
	Bp = 0
	c = aQ
	d = b
	e = aM5
	f = aM6
	g = 2942
	h = aM7
	i = Bp
	j = Bp
	k = Bp
	l = Bp
	goto a
g7:
	aM4 = 0
	aM5 = aM4
	aM6 = aM4
	aM7 = ir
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
	aM3 = 0
	bz = Jq
	bA = Jr
	bB = Js
	bC = Jt
	bD = aM3
	bE = aM3
	goto m
g8:
	aM2 = 0
	Jq = aM0
	Jr = aM2
	Js = aM2
	Jt = aM1
	goto cG
uA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bPx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bPx
	q6 = Fn8876(m, xW, b+68, -2147483647)
	a = m.M
	aGZ = *(*int32)(unsafe.Add(a, uint32(xW)))
	if 1073741823 < aGZ {
		goto g9
	}
	aG0 = aGZ + -1
	*(*int32)(unsafe.Add(a, uint32(xW))) = aG0
	if aG0 != 0 {
		goto g9
	}
	m.Env.X_Py_Dealloc(m, xW)
	a = m.M
g9:
	if q6 == 0 {
		aMY = aQ
		aMZ = xV
		goto ha
	}
	aG1 = m.G1
	bPy = *(*int32)(unsafe.Add(a, uint32(aG1)+uint32(_consts[1])))
	bPz = *(*int32)(unsafe.Add(a, uint32(aG1)+uint32(_consts[27])))
	bPA = m.Env.PyDict_SetItem(m, bPy, bPz, q6)
	a = m.M
	if 0 <= bPA {
		goto uB
	}
	aG2 = 0
	aM5 = aG2
	aM6 = aG2
	aM7 = q6
	goto g6
Q:
	aGY = 0
	bz = it
	bA = iu
	bB = iv
	bC = iw
	bD = aGY
	bE = aGY
	goto m
uC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q0
	bNp = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bNp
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
	if H8 == fT {
		c2 = H7
		c3 = b
		c4 = fT
		c5 = H9
		c6 = Ia
		c7 = Ib
		c8 = Ic
		c9 = fT
		da = fT
		db = fT
		goto E
	}
	D = H7
	E = fT
	A = H8
	F = fT
	G = H9
	H = Ia
	I = Ib
	J = Ic
	K = fT
	L = fT
	goto c
aq:
	H7 = 0
	H8 = xK
	H9 = xL
	Ia = xM
	Ib = xN
	Ic = xO
	goto hb
hc:
	Ql = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < Ql {
		goto hd
	}
	Qm = Ql + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = Qm
	if Qm != 0 {
		goto hd
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
hd:
	if Qk == 0 {
		goto bq
	}
	Ei = m.G1
	aYu = *(*int32)(unsafe.Add(a, uint32(Ei)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aYu
	aYv = *(*int32)(unsafe.Add(a, uint32(Ei)+uint32(_consts[29])))
	Qn = 1
	aYw = *(*int32)(unsafe.Add(a, uint32(Ei)+uint32(_consts[30])))
	iW = Fn8873(m, aYv, b+64, Qn, aYw, Qn)
	a = m.M
	if iW != 0 {
		goto uE
	}
	at = 0
	au = 1
	av = Qg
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
	NQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = NQ
	NR = m.G1
	aVI = *(*int32)(unsafe.Add(a, uint32(NR)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aVI
	aVJ = *(*int32)(unsafe.Add(a, uint32(NR)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aVJ
	NS = NQ
uF:
	aVK = *(*int32)(unsafe.Add(a, uint32(b+64+NS<<2)))
	mn = Fn8874(m, mm, aVK)
	a = m.M
	if mn == 0 {
		goto hk
	}
	aVL = m.G1
	aVM = *(*int32)(unsafe.Add(a, uint32(aVL)+uint32(_consts[1])))
	aVN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aVO = *(*int32)(unsafe.Add(a, uint32(b+64+aVN<<2)))
	aVP = m.Env.PyDict_SetItem(m, aVM, aVO, mn)
	a = m.M
	if aVP < 0 {
		goto hk
	}
	NT = *(*int32)(unsafe.Add(a, uint32(mn)))
	if 1073741823 < NT {
		goto hl
	}
	NU = NT + -1
	*(*int32)(unsafe.Add(a, uint32(mn))) = NU
	if NU != 0 {
		goto hl
	}
	m.Env.X_Py_Dealloc(m, mn)
	a = m.M
hl:
	NV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	NW = 1
	NX = NV + NW
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = NX
	if NV < NW {
		NS = NX
		goto uF
	}
	NY = *(*int32)(unsafe.Add(a, uint32(mm)))
	if 1073741823 < NY {
		goto hm
	}
	NZ = NY + -1
	*(*int32)(unsafe.Add(a, uint32(mm))) = NZ
	if NZ != 0 {
		goto hm
	}
	m.Env.X_Py_Dealloc(m, mm)
	a = m.M
hm:
	N0 = m.G1
	aVQ = *(*int32)(unsafe.Add(a, uint32(N0)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aVQ
	DX = 0
	N1 = 1
	aVR = *(*int32)(unsafe.Add(a, uint32(N0)+uint32(_consts[32])))
	mo = Fn8873(m, aVR, b+64, N1, DX, DX)
	a = m.M
	if mo == 0 {
		aE = DX
		aF = N1
		aG = 12
		goto f
	}
	N2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N2
	aVS = m.G1
	N3 = *(*int32)(unsafe.Add(a, uint32(aVS)+uint32(_consts[31])))
	mp = Fn8874(m, mo, N3)
	a = m.M
	if mp == 0 {
		aTd = 0
		aTe = N2
		goto eD
	}
	N4 = 0
	aVT = m.G1
	aVU = *(*int32)(unsafe.Add(a, uint32(aVT)+uint32(_consts[1])))
	aVV = m.Env.PyDict_SetItem(m, aVU, N3, mp)
	a = m.M
	if !(N4 <= aVV) {
		aTd = mp
		aTe = N4
		goto eD
	}
	N5 = *(*int32)(unsafe.Add(a, uint32(mp)))
	if 1073741823 < N5 {
		goto hn
	}
	N6 = N5 + -1
	*(*int32)(unsafe.Add(a, uint32(mp))) = N6
	if N6 != 0 {
		goto hn
	}
	m.Env.X_Py_Dealloc(m, mp)
	a = m.M
hn:
	N7 = *(*int32)(unsafe.Add(a, uint32(mo)))
	if 1073741823 < N7 {
		goto ho
	}
	N8 = N7 + -1
	*(*int32)(unsafe.Add(a, uint32(mo))) = N8
	if N8 != 0 {
		goto ho
	}
	m.Env.X_Py_Dealloc(m, mo)
	a = m.M
ho:
	N9 = m.G1
	aVW = *(*int32)(unsafe.Add(a, uint32(N9)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aVW
	DY = 0
	Oa = 1
	aVX = *(*int32)(unsafe.Add(a, uint32(N9)+uint32(_consts[34])))
	iN = Fn8873(m, aVX, b+64, Oa, DY, DY)
	a = m.M
	if iN == 0 {
		aE = DY
		aF = Oa
		aG = 13
		goto f
	}
	Ob = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Ob
	aVY = m.G1
	Oc = *(*int32)(unsafe.Add(a, uint32(aVY)+uint32(_consts[33])))
	mq = Fn8874(m, iN, Oc)
	a = m.M
	if mq == 0 {
		aR = 0
		aS = Ob
		aT = iN
		aU = 13
		goto h
	}
	Od = 0
	aVZ = m.G1
	aV0 = *(*int32)(unsafe.Add(a, uint32(aVZ)+uint32(_consts[1])))
	aV1 = m.Env.PyDict_SetItem(m, aV0, Oc, mq)
	a = m.M
	if !(Od <= aV1) {
		aR = mq
		aS = Od
		aT = iN
		aU = 13
		goto h
	}
	Oe = *(*int32)(unsafe.Add(a, uint32(mq)))
	if 1073741823 < Oe {
		goto hp
	}
	Of = Oe + -1
	*(*int32)(unsafe.Add(a, uint32(mq))) = Of
	if Of != 0 {
		goto hp
	}
	m.Env.X_Py_Dealloc(m, mq)
	a = m.M
hp:
	Og = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < Og {
		goto hq
	}
	Oh = Og + -1
	*(*int32)(unsafe.Add(a, uint32(iN))) = Oh
	if Oh != 0 {
		goto hq
	}
	m.Env.X_Py_Dealloc(m, iN)
	a = m.M
hq:
	Oi = m.G1
	aV2 = *(*int32)(unsafe.Add(a, uint32(Oi)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV2
	DZ = 0
	Oj = 1
	aV3 = *(*int32)(unsafe.Add(a, uint32(Oi)+uint32(_consts[36])))
	iO = Fn8873(m, aV3, b+64, Oj, DZ, DZ)
	a = m.M
	if iO == 0 {
		aE = DZ
		aF = Oj
		aG = 14
		goto f
	}
	Ok = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Ok
	aV4 = m.G1
	Ol = *(*int32)(unsafe.Add(a, uint32(aV4)+uint32(_consts[35])))
	mr = Fn8874(m, iO, Ol)
	a = m.M
	if mr == 0 {
		aR = 0
		aS = Ok
		aT = iO
		aU = 14
		goto h
	}
	Om = 0
	aV5 = m.G1
	aV6 = *(*int32)(unsafe.Add(a, uint32(aV5)+uint32(_consts[1])))
	aV7 = m.Env.PyDict_SetItem(m, aV6, Ol, mr)
	a = m.M
	if !(Om <= aV7) {
		aR = mr
		aS = Om
		aT = iO
		aU = 14
		goto h
	}
	On = *(*int32)(unsafe.Add(a, uint32(mr)))
	if 1073741823 < On {
		goto hr
	}
	Oo = On + -1
	*(*int32)(unsafe.Add(a, uint32(mr))) = Oo
	if Oo != 0 {
		goto hr
	}
	m.Env.X_Py_Dealloc(m, mr)
	a = m.M
hr:
	Op = *(*int32)(unsafe.Add(a, uint32(iO)))
	if 1073741823 < Op {
		goto hs
	}
	Oq = Op + -1
	*(*int32)(unsafe.Add(a, uint32(iO))) = Oq
	if Oq != 0 {
		goto hs
	}
	m.Env.X_Py_Dealloc(m, iO)
	a = m.M
hs:
	Or = m.G1
	aV8 = *(*int32)(unsafe.Add(a, uint32(Or)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV8
	D0 = 0
	Os = 1
	aV9 = *(*int32)(unsafe.Add(a, uint32(Or)+uint32(_consts[18])))
	iP = Fn8873(m, aV9, b+64, Os, D0, D0)
	a = m.M
	if iP == 0 {
		aE = D0
		aF = Os
		aG = 15
		goto f
	}
	Ot = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Ot
	aWa = m.G1
	Ou = *(*int32)(unsafe.Add(a, uint32(aWa)+uint32(_consts[37])))
	ms = Fn8874(m, iP, Ou)
	a = m.M
	if ms == 0 {
		aR = 0
		aS = Ot
		aT = iP
		aU = 15
		goto h
	}
	Ov = 0
	aWb = m.G1
	aWc = *(*int32)(unsafe.Add(a, uint32(aWb)+uint32(_consts[1])))
	aWd = m.Env.PyDict_SetItem(m, aWc, Ou, ms)
	a = m.M
	if !(Ov <= aWd) {
		aR = ms
		aS = Ov
		aT = iP
		aU = 15
		goto h
	}
	Ow = *(*int32)(unsafe.Add(a, uint32(ms)))
	if 1073741823 < Ow {
		goto ht
	}
	Ox = Ow + -1
	*(*int32)(unsafe.Add(a, uint32(ms))) = Ox
	if Ox != 0 {
		goto ht
	}
	m.Env.X_Py_Dealloc(m, ms)
	a = m.M
ht:
	Oy = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < Oy {
		goto hu
	}
	Oz = Oy + -1
	*(*int32)(unsafe.Add(a, uint32(iP))) = Oz
	if Oz != 0 {
		goto hu
	}
	m.Env.X_Py_Dealloc(m, iP)
	a = m.M
hu:
	OA = m.G1
	aWe = *(*int32)(unsafe.Add(a, uint32(OA)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aWe
	D1 = 0
	D2 = 1
	aWf = *(*int32)(unsafe.Add(a, uint32(OA)+uint32(_consts[39])))
	iQ = Fn8873(m, aWf, b+64, D2, D1, D1)
	a = m.M
	if iQ == 0 {
		aE = D1
		aF = D2
		aG = 16
		goto f
	}
	OB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = OB
	aWg = m.G1
	OC = *(*int32)(unsafe.Add(a, uint32(aWg)+uint32(_consts[38])))
	mt = Fn8874(m, iQ, OC)
	a = m.M
	if mt == 0 {
		aR = 0
		aS = OB
		aT = iQ
		aU = 16
		goto h
	}
	OD = 0
	aWh = m.G1
	aWi = *(*int32)(unsafe.Add(a, uint32(aWh)+uint32(_consts[1])))
	aWj = m.Env.PyDict_SetItem(m, aWi, OC, mt)
	a = m.M
	if !(OD <= aWj) {
		aR = mt
		aS = OD
		aT = iQ
		aU = 16
		goto h
	}
	OE = *(*int32)(unsafe.Add(a, uint32(mt)))
	if 1073741823 < OE {
		goto hv
	}
	OF = OE + -1
	*(*int32)(unsafe.Add(a, uint32(mt))) = OF
	if OF != 0 {
		goto hv
	}
	m.Env.X_Py_Dealloc(m, mt)
	a = m.M
hv:
	OG = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < OG {
		goto hw
	}
	OH = OG + -1
	*(*int32)(unsafe.Add(a, uint32(iQ))) = OH
	if OH != 0 {
		goto hw
	}
	m.Env.X_Py_Dealloc(m, iQ)
	a = m.M
hw:
	ep = m.G1
	aWk = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aWk
	bVf = *(*int64)(unsafe.Add(a, uint32(ep)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bVf
	aWl = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aWl
	aWm = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aWm
	aWn = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aWn
	aWo = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aWo
	aWp = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aWp
	aWq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aWq
	D3 = 0
	aWr = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[48])))
	mu = Fn8873(m, aWr, b+64, 9, D3, D3)
	a = m.M
	if mu == 0 {
		aE = D3
		aF = D2
		aG = 17
		goto f
	}
	OI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = OI
	gl = m.G1
	aWs = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aWs
	bVg = *(*int64)(unsafe.Add(a, uint32(gl)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bVg
	aWt = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aWt
	aWu = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aWu
	aWv = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aWv
	aWw = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aWw
	aWx = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aWx
	aWy = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aWy
	OJ = OI
uG:
	aWz = *(*int32)(unsafe.Add(a, uint32(b+64+OJ<<2)))
	mv = Fn8874(m, mu, aWz)
	a = m.M
	if mv == 0 {
		goto hj
	}
	aWA = m.G1
	aWB = *(*int32)(unsafe.Add(a, uint32(aWA)+uint32(_consts[1])))
	aWC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aWD = *(*int32)(unsafe.Add(a, uint32(b+64+aWC<<2)))
	aWE = m.Env.PyDict_SetItem(m, aWB, aWD, mv)
	a = m.M
	if aWE < 0 {
		goto hj
	}
	OK = *(*int32)(unsafe.Add(a, uint32(mv)))
	if 1073741823 < OK {
		goto hx
	}
	OL = OK + -1
	*(*int32)(unsafe.Add(a, uint32(mv))) = OL
	if OL != 0 {
		goto hx
	}
	m.Env.X_Py_Dealloc(m, mv)
	a = m.M
hx:
	OM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ON = OM + 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ON
	if OM < 8 {
		OJ = ON
		goto uG
	}
	OO = *(*int32)(unsafe.Add(a, uint32(mu)))
	if 1073741823 < OO {
		goto hy
	}
	OP = OO + -1
	*(*int32)(unsafe.Add(a, uint32(mu))) = OP
	if OP != 0 {
		goto hy
	}
	m.Env.X_Py_Dealloc(m, mu)
	a = m.M
hy:
	OQ = m.G1
	aWF = *(*int32)(unsafe.Add(a, uint32(OQ)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aWF
	D4 = 0
	zo = 1
	aWG = *(*int32)(unsafe.Add(a, uint32(OQ)+uint32(_consts[50])))
	iR = Fn8873(m, aWG, b+64, zo, D4, D4)
	a = m.M
	if iR == 0 {
		aE = D4
		aF = zo
		aG = 28
		goto f
	}
	OR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = OR
	aWH = m.G1
	OS = *(*int32)(unsafe.Add(a, uint32(aWH)+uint32(_consts[49])))
	mw = Fn8874(m, iR, OS)
	a = m.M
	if mw == 0 {
		aR = 0
		aS = OR
		aT = iR
		aU = 28
		goto h
	}
	OT = 0
	aWI = m.G1
	aWJ = *(*int32)(unsafe.Add(a, uint32(aWI)+uint32(_consts[1])))
	aWK = m.Env.PyDict_SetItem(m, aWJ, OS, mw)
	a = m.M
	if !(OT <= aWK) {
		aR = mw
		aS = OT
		aT = iR
		aU = 28
		goto h
	}
	OU = *(*int32)(unsafe.Add(a, uint32(mw)))
	if 1073741823 < OU {
		goto hz
	}
	OV = OU + -1
	*(*int32)(unsafe.Add(a, uint32(mw))) = OV
	if OV != 0 {
		goto hz
	}
	m.Env.X_Py_Dealloc(m, mw)
	a = m.M
hz:
	OW = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < OW {
		goto hA
	}
	OX = OW + -1
	*(*int32)(unsafe.Add(a, uint32(iR))) = OX
	if OX != 0 {
		goto hA
	}
	m.Env.X_Py_Dealloc(m, iR)
	a = m.M
hA:
	sX = 0
	aWL = m.G1
	aWM = *(*int32)(unsafe.Add(a, uint32(aWL)+uint32(_consts[51])))
	mx = Fn8873(m, aWM, sX, sX, sX, sX)
	a = m.M
	if mx == 0 {
		aE = sX
		aF = zo
		aG = 30
		goto f
	}
	OY = 0
	OZ = m.G1
	aWN = *(*int32)(unsafe.Add(a, uint32(OZ)+uint32(_consts[1])))
	aWO = *(*int32)(unsafe.Add(a, uint32(OZ)+uint32(_consts[51])))
	aWP = m.Env.PyDict_SetItem(m, aWN, aWO, mx)
	a = m.M
	if !(OY <= aWP) {
		cE = OY
		cF = mx
		cG = 30
		goto v
	}
	O0 = *(*int32)(unsafe.Add(a, uint32(mx)))
	if 1073741823 < O0 {
		goto hB
	}
	O1 = O0 + -1
	*(*int32)(unsafe.Add(a, uint32(mx))) = O1
	if O1 != 0 {
		goto hB
	}
	m.Env.X_Py_Dealloc(m, mx)
	a = m.M
hB:
	zp = m.G1
	aWQ = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aWQ
	aWR = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aWR
	aWS = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aWS
	D5 = 0
	aWT = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[51])))
	my = Fn8873(m, aWT, b+64, 3, D5, D5)
	a = m.M
	if my == 0 {
		aE = D5
		aF = zo
		aG = 31
		goto f
	}
	O2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O2
	D6 = m.G1
	aWU = *(*int32)(unsafe.Add(a, uint32(D6)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aWU
	aWV = *(*int32)(unsafe.Add(a, uint32(D6)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aWV
	aWW = *(*int32)(unsafe.Add(a, uint32(D6)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aWW
	O3 = O2
uH:
	aWX = *(*int32)(unsafe.Add(a, uint32(b+64+O3<<2)))
	mz = Fn8874(m, my, aWX)
	a = m.M
	if mz == 0 {
		goto hi
	}
	aWY = m.G1
	aWZ = *(*int32)(unsafe.Add(a, uint32(aWY)+uint32(_consts[1])))
	aW0 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aW1 = *(*int32)(unsafe.Add(a, uint32(b+64+aW0<<2)))
	aW2 = m.Env.PyDict_SetItem(m, aWZ, aW1, mz)
	a = m.M
	if aW2 < 0 {
		goto hi
	}
	O4 = *(*int32)(unsafe.Add(a, uint32(mz)))
	if 1073741823 < O4 {
		goto hC
	}
	O5 = O4 + -1
	*(*int32)(unsafe.Add(a, uint32(mz))) = O5
	if O5 != 0 {
		goto hC
	}
	m.Env.X_Py_Dealloc(m, mz)
	a = m.M
hC:
	O6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	O7 = O6 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O7
	if O6 < 2 {
		O3 = O7
		goto uH
	}
	O8 = *(*int32)(unsafe.Add(a, uint32(my)))
	if 1073741823 < O8 {
		goto hD
	}
	O9 = O8 + -1
	*(*int32)(unsafe.Add(a, uint32(my))) = O9
	if O9 != 0 {
		goto hD
	}
	m.Env.X_Py_Dealloc(m, my)
	a = m.M
hD:
	sY = m.G1
	aW3 = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW3
	aW4 = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW4
	aW5 = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW5
	aW6 = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aW6
	D7 = 0
	aW7 = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[59])))
	mA = Fn8873(m, aW7, b+64, 4, D7, D7)
	a = m.M
	if mA == 0 {
		aE = D7
		aF = 1
		aG = 32
		goto f
	}
	Pa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Pa
	zq = m.G1
	aW8 = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW8
	aW9 = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW9
	aXa = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aXa
	aXb = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aXb
	Pb = Pa
uI:
	aXc = *(*int32)(unsafe.Add(a, uint32(b+64+Pb<<2)))
	mB = Fn8874(m, mA, aXc)
	a = m.M
	if mB == 0 {
		goto hh
	}
	aXd = m.G1
	aXe = *(*int32)(unsafe.Add(a, uint32(aXd)+uint32(_consts[1])))
	aXf = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aXg = *(*int32)(unsafe.Add(a, uint32(b+64+aXf<<2)))
	aXh = m.Env.PyDict_SetItem(m, aXe, aXg, mB)
	a = m.M
	if aXh < 0 {
		goto hh
	}
	Pc = *(*int32)(unsafe.Add(a, uint32(mB)))
	if 1073741823 < Pc {
		goto hE
	}
	Pd = Pc + -1
	*(*int32)(unsafe.Add(a, uint32(mB))) = Pd
	if Pd != 0 {
		goto hE
	}
	m.Env.X_Py_Dealloc(m, mB)
	a = m.M
hE:
	Pe = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Pf = Pe + 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Pf
	if Pe < 3 {
		Pb = Pf
		goto uI
	}
	Pg = *(*int32)(unsafe.Add(a, uint32(mA)))
	if 1073741823 < Pg {
		goto hF
	}
	Ph = Pg + -1
	*(*int32)(unsafe.Add(a, uint32(mA))) = Ph
	if Ph != 0 {
		goto hF
	}
	m.Env.X_Py_Dealloc(m, mA)
	a = m.M
hF:
	mC = m.G1
	aXi = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aXi
	aXj = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aXj
	aXk = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aXk
	aXl = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aXl
	aXm = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aXm
	D8 = 0
	aXn = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[65])))
	mD = Fn8873(m, aXn, b+64, 5, D8, D8)
	a = m.M
	if mD == 0 {
		aE = D8
		aF = 1
		aG = 33
		goto f
	}
	Pi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Pi
	sZ = m.G1
	aXo = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aXo
	aXp = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aXp
	aXq = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aXq
	aXr = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aXr
	aXs = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aXs
	Pj = Pi
uJ:
	aXt = *(*int32)(unsafe.Add(a, uint32(b+64+Pj<<2)))
	mE = Fn8874(m, mD, aXt)
	a = m.M
	if mE == 0 {
		goto hg
	}
	aXu = m.G1
	aXv = *(*int32)(unsafe.Add(a, uint32(aXu)+uint32(_consts[1])))
	aXw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aXx = *(*int32)(unsafe.Add(a, uint32(b+64+aXw<<2)))
	aXy = m.Env.PyDict_SetItem(m, aXv, aXx, mE)
	a = m.M
	if aXy < 0 {
		goto hg
	}
	Pk = *(*int32)(unsafe.Add(a, uint32(mE)))
	if 1073741823 < Pk {
		goto hG
	}
	Pl = Pk + -1
	*(*int32)(unsafe.Add(a, uint32(mE))) = Pl
	if Pl != 0 {
		goto hG
	}
	m.Env.X_Py_Dealloc(m, mE)
	a = m.M
hG:
	Pm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Pn = Pm + 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Pn
	if Pm < 4 {
		Pj = Pn
		goto uJ
	}
	Po = *(*int32)(unsafe.Add(a, uint32(mD)))
	if 1073741823 < Po {
		goto hH
	}
	Pp = Po + -1
	*(*int32)(unsafe.Add(a, uint32(mD))) = Pp
	if Pp != 0 {
		goto hH
	}
	m.Env.X_Py_Dealloc(m, mD)
	a = m.M
hH:
	s0 = m.G1
	aXz = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aXz
	aXA = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aXA
	aXB = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aXB
	Pq = 1
	aXC = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[69])))
	aXD = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[70])))
	mF = Fn8873(m, aXC, b+64, 3, aXD, Pq)
	a = m.M
	if mF == 0 {
		aE = 0
		aF = Pq
		aG = 41
		goto f
	}
	Pr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Pr
	D9 = m.G1
	aXE = *(*int32)(unsafe.Add(a, uint32(D9)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aXE
	aXF = *(*int32)(unsafe.Add(a, uint32(D9)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aXF
	aXG = *(*int32)(unsafe.Add(a, uint32(D9)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aXG
	Ps = Pr
uK:
	aXH = *(*int32)(unsafe.Add(a, uint32(b+64+Ps<<2)))
	mG = Fn8874(m, mF, aXH)
	a = m.M
	if mG == 0 {
		goto hf
	}
	aXI = m.G1
	aXJ = *(*int32)(unsafe.Add(a, uint32(aXI)+uint32(_consts[1])))
	aXK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aXL = *(*int32)(unsafe.Add(a, uint32(b+64+aXK<<2)))
	aXM = m.Env.PyDict_SetItem(m, aXJ, aXL, mG)
	a = m.M
	if aXM < 0 {
		goto hf
	}
	Pt = *(*int32)(unsafe.Add(a, uint32(mG)))
	if 1073741823 < Pt {
		goto hI
	}
	Pu = Pt + -1
	*(*int32)(unsafe.Add(a, uint32(mG))) = Pu
	if Pu != 0 {
		goto hI
	}
	m.Env.X_Py_Dealloc(m, mG)
	a = m.M
hI:
	Pv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Pw = Pv + 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Pw
	if Pv < 2 {
		Ps = Pw
		goto uK
	}
	Px = *(*int32)(unsafe.Add(a, uint32(mF)))
	if 1073741823 < Px {
		goto hJ
	}
	Py = Px + -1
	*(*int32)(unsafe.Add(a, uint32(mF))) = Py
	if Py != 0 {
		goto hJ
	}
	m.Env.X_Py_Dealloc(m, mF)
	a = m.M
hJ:
	Ea = m.G1
	aXN = *(*int32)(unsafe.Add(a, uint32(Ea)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aXN
	Eb = 1
	aXO = *(*int32)(unsafe.Add(a, uint32(Ea)+uint32(_consts[72])))
	aXP = *(*int32)(unsafe.Add(a, uint32(Ea)+uint32(_consts[73])))
	iS = Fn8873(m, aXO, b+64, Eb, aXP, Eb)
	a = m.M
	if iS == 0 {
		Pz = 0
		at = Pz
		au = Eb
		av = Pz
		aw = 42
		goto e
	}
	PA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = PA
	aXQ = m.G1
	PB = *(*int32)(unsafe.Add(a, uint32(aXQ)+uint32(_consts[71])))
	mH = Fn8874(m, iS, PB)
	a = m.M
	if mH == 0 {
		aR = 0
		aS = PA
		aT = iS
		aU = 42
		goto h
	}
	PC = 0
	aXR = m.G1
	aXS = *(*int32)(unsafe.Add(a, uint32(aXR)+uint32(_consts[1])))
	aXT = m.Env.PyDict_SetItem(m, aXS, PB, mH)
	a = m.M
	if !(PC <= aXT) {
		aR = mH
		aS = PC
		aT = iS
		aU = 42
		goto h
	}
	PD = *(*int32)(unsafe.Add(a, uint32(mH)))
	if 1073741823 < PD {
		goto hK
	}
	PE = PD + -1
	*(*int32)(unsafe.Add(a, uint32(mH))) = PE
	if PE != 0 {
		goto hK
	}
	m.Env.X_Py_Dealloc(m, mH)
	a = m.M
hK:
	PF = *(*int32)(unsafe.Add(a, uint32(iS)))
	if 1073741823 < PF {
		goto hL
	}
	PG = PF + -1
	*(*int32)(unsafe.Add(a, uint32(iS))) = PG
	if PG != 0 {
		goto hL
	}
	m.Env.X_Py_Dealloc(m, iS)
	a = m.M
hL:
	Ec = m.G1
	bVh = *(*int64)(unsafe.Add(a, uint32(Ec)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bVh
	PH = 1
	aXU = *(*int32)(unsafe.Add(a, uint32(Ec)+uint32(_consts[75])))
	aXV = *(*int32)(unsafe.Add(a, uint32(Ec)+uint32(_consts[76])))
	mI = Fn8873(m, aXU, b+64, 2, aXV, PH)
	a = m.M
	if mI == 0 {
		PI = 0
		at = PI
		au = PH
		av = PI
		aw = 43
		goto e
	}
	PJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = PJ
	aXW = m.G1
	bVi = *(*int64)(unsafe.Add(a, uint32(aXW)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bVi
	PK = PJ
uL:
	aXX = *(*int32)(unsafe.Add(a, uint32(b+64+PK<<2)))
	mJ = Fn8874(m, mI, aXX)
	a = m.M
	if mJ == 0 {
		goto he
	}
	aXY = m.G1
	aXZ = *(*int32)(unsafe.Add(a, uint32(aXY)+uint32(_consts[1])))
	aX0 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aX1 = *(*int32)(unsafe.Add(a, uint32(b+64+aX0<<2)))
	aX2 = m.Env.PyDict_SetItem(m, aXZ, aX1, mJ)
	a = m.M
	if aX2 < 0 {
		goto he
	}
	PL = *(*int32)(unsafe.Add(a, uint32(mJ)))
	if 1073741823 < PL {
		goto hM
	}
	PM = PL + -1
	*(*int32)(unsafe.Add(a, uint32(mJ))) = PM
	if PM != 0 {
		goto hM
	}
	m.Env.X_Py_Dealloc(m, mJ)
	a = m.M
hM:
	PN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	PO = 1
	PP = PN + PO
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = PP
	if PN < PO {
		PK = PP
		goto uL
	}
	PQ = *(*int32)(unsafe.Add(a, uint32(mI)))
	if 1073741823 < PQ {
		goto hN
	}
	PR = PQ + -1
	*(*int32)(unsafe.Add(a, uint32(mI))) = PR
	if PR != 0 {
		goto hN
	}
	m.Env.X_Py_Dealloc(m, mI)
	a = m.M
hN:
	Ed = m.G1
	aX3 = *(*int32)(unsafe.Add(a, uint32(Ed)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX3
	Ee = 1
	aX4 = *(*int32)(unsafe.Add(a, uint32(Ed)+uint32(_consts[78])))
	aX5 = *(*int32)(unsafe.Add(a, uint32(Ed)+uint32(_consts[79])))
	iT = Fn8873(m, aX4, b+64, Ee, aX5, Ee)
	a = m.M
	if iT == 0 {
		PS = 0
		at = PS
		au = Ee
		av = PS
		aw = 44
		goto e
	}
	PT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = PT
	aX6 = m.G1
	PU = *(*int32)(unsafe.Add(a, uint32(aX6)+uint32(_consts[77])))
	mK = Fn8874(m, iT, PU)
	a = m.M
	if mK == 0 {
		aR = 0
		aS = PT
		aT = iT
		aU = 44
		goto h
	}
	PV = 0
	aX7 = m.G1
	aX8 = *(*int32)(unsafe.Add(a, uint32(aX7)+uint32(_consts[1])))
	aX9 = m.Env.PyDict_SetItem(m, aX8, PU, mK)
	a = m.M
	if !(PV <= aX9) {
		aR = mK
		aS = PV
		aT = iT
		aU = 44
		goto h
	}
	PW = *(*int32)(unsafe.Add(a, uint32(mK)))
	if 1073741823 < PW {
		goto hO
	}
	PX = PW + -1
	*(*int32)(unsafe.Add(a, uint32(mK))) = PX
	if PX != 0 {
		goto hO
	}
	m.Env.X_Py_Dealloc(m, mK)
	a = m.M
hO:
	PY = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < PY {
		goto hP
	}
	PZ = PY + -1
	*(*int32)(unsafe.Add(a, uint32(iT))) = PZ
	if PZ != 0 {
		goto hP
	}
	m.Env.X_Py_Dealloc(m, iT)
	a = m.M
hP:
	Ef = m.G1
	aYa = *(*int32)(unsafe.Add(a, uint32(Ef)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aYa
	Eg = 1
	aYb = *(*int32)(unsafe.Add(a, uint32(Ef)+uint32(_consts[81])))
	aYc = *(*int32)(unsafe.Add(a, uint32(Ef)+uint32(_consts[82])))
	iU = Fn8873(m, aYb, b+64, Eg, aYc, Eg)
	a = m.M
	if iU == 0 {
		P0 = 0
		at = P0
		au = Eg
		av = P0
		aw = 45
		goto e
	}
	P1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P1
	aYd = m.G1
	P2 = *(*int32)(unsafe.Add(a, uint32(aYd)+uint32(_consts[80])))
	mL = Fn8874(m, iU, P2)
	a = m.M
	if mL == 0 {
		aR = 0
		aS = P1
		aT = iU
		aU = 45
		goto h
	}
	P3 = 0
	aYe = m.G1
	aYf = *(*int32)(unsafe.Add(a, uint32(aYe)+uint32(_consts[1])))
	aYg = m.Env.PyDict_SetItem(m, aYf, P2, mL)
	a = m.M
	if !(P3 <= aYg) {
		aR = mL
		aS = P3
		aT = iU
		aU = 45
		goto h
	}
	P4 = *(*int32)(unsafe.Add(a, uint32(mL)))
	if 1073741823 < P4 {
		goto hQ
	}
	P5 = P4 + -1
	*(*int32)(unsafe.Add(a, uint32(mL))) = P5
	if P5 != 0 {
		goto hQ
	}
	m.Env.X_Py_Dealloc(m, mL)
	a = m.M
hQ:
	P6 = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < P6 {
		goto hR
	}
	P7 = P6 + -1
	*(*int32)(unsafe.Add(a, uint32(iU))) = P7
	if P7 != 0 {
		goto hR
	}
	m.Env.X_Py_Dealloc(m, iU)
	a = m.M
hR:
	Eh = m.G1
	aYh = *(*int32)(unsafe.Add(a, uint32(Eh)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aYh
	aH = 1
	aYi = *(*int32)(unsafe.Add(a, uint32(Eh)+uint32(_consts[84])))
	aYj = *(*int32)(unsafe.Add(a, uint32(Eh)+uint32(_consts[85])))
	iV = Fn8873(m, aYi, b+64, aH, aYj, aH)
	a = m.M
	if iV == 0 {
		P8 = 0
		at = P8
		au = aH
		av = P8
		aw = 46
		goto e
	}
	P9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P9
	aYk = m.G1
	Qa = *(*int32)(unsafe.Add(a, uint32(aYk)+uint32(_consts[83])))
	mM = Fn8874(m, iV, Qa)
	a = m.M
	if mM == 0 {
		aR = 0
		aS = P9
		aT = iV
		aU = 46
		goto h
	}
	Qb = 0
	aYl = m.G1
	aYm = *(*int32)(unsafe.Add(a, uint32(aYl)+uint32(_consts[1])))
	aYn = m.Env.PyDict_SetItem(m, aYm, Qa, mM)
	a = m.M
	if !(Qb <= aYn) {
		aR = mM
		aS = Qb
		aT = iV
		aU = 46
		goto h
	}
	Qc = *(*int32)(unsafe.Add(a, uint32(mM)))
	if 1073741823 < Qc {
		goto hS
	}
	Qd = Qc + -1
	*(*int32)(unsafe.Add(a, uint32(mM))) = Qd
	if Qd != 0 {
		goto hS
	}
	m.Env.X_Py_Dealloc(m, mM)
	a = m.M
hS:
	Qe = *(*int32)(unsafe.Add(a, uint32(iV)))
	if 1073741823 < Qe {
		goto hT
	}
	Qf = Qe + -1
	*(*int32)(unsafe.Add(a, uint32(iV))) = Qf
	if Qf != 0 {
		goto hT
	}
	m.Env.X_Py_Dealloc(m, iV)
	a = m.M
hT:
	Qg = 0
	aYo = m.G1
	aYp = *(*int32)(unsafe.Add(a, uint32(aYo)+uint32(_consts[40])))
	di = Fn8875(m, aYp)
	a = m.M
	if di == 0 {
		at = 0
		au = aH
		av = Qg
		aw = 48
		goto e
	}
	aYq = m.G22
	if di == aYq {
		goto hU
	}
	aYr = m.G21
	if di == aYr {
		goto hU
	}
	aYs = m.G5
	if di != aYs {
		goto uM
	}
hU:
	aYt = m.G22
	Qk = base.B2i32(di == aYt)
	goto hc
uM:
	Qh = 0
	Qi = m.Env.PyObject_IsTrue(m, di)
	a = m.M
	if Qh <= Qi {
		Qk = Qi
		goto hc
	}
	Qj = 0
	xK = di
	xL = Qh
	xM = 48
	xN = Qj
	xO = Qj
	goto aq
bq:
	Ej = 0
	Ek = m.G1
	aYB = *(*int32)(unsafe.Add(a, uint32(Ek)+uint32(_consts[1])))
	aYC = *(*int32)(unsafe.Add(a, uint32(Ek)+uint32(_consts[86])))
	aYD = *(*int32)(unsafe.Add(a, uint32(Ek)+uint32(_consts[87])))
	aYE = m.Env.PyDict_SetItem(m, aYB, aYC, aYD)
	a = m.M
	if Ej <= aYE {
		goto uN
	}
	at = 0
	au = aH
	av = Ej
	aw = 51
	goto e
uE:
	Qo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Qo
	aYx = m.G1
	Qp = *(*int32)(unsafe.Add(a, uint32(aYx)+uint32(_consts[28])))
	mN = Fn8874(m, iW, Qp)
	a = m.M
	if mN == 0 {
		aR = 0
		aS = Qo
		aT = iW
		aU = 49
		goto h
	}
	Qq = 0
	aYy = m.G1
	aYz = *(*int32)(unsafe.Add(a, uint32(aYy)+uint32(_consts[1])))
	aYA = m.Env.PyDict_SetItem(m, aYz, Qp, mN)
	a = m.M
	if !(Qq <= aYA) {
		aR = mN
		aS = Qq
		aT = iW
		aU = 49
		goto h
	}
	Qr = *(*int32)(unsafe.Add(a, uint32(mN)))
	if 1073741823 < Qr {
		goto hV
	}
	Qs = Qr + -1
	*(*int32)(unsafe.Add(a, uint32(mN))) = Qs
	if Qs != 0 {
		goto hV
	}
	m.Env.X_Py_Dealloc(m, mN)
	a = m.M
hV:
	Qt = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < Qt {
		goto bq
	}
	Qu = Qt + -1
	*(*int32)(unsafe.Add(a, uint32(iW))) = Qu
	if Qu != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
	goto bq
uN:
	Qv = 119
	aYF = m.G1
	aYG = *(*int32)(unsafe.Add(a, uint32(aYF)+uint32(_consts[46])))
	s1 = Fn8875(m, aYG)
	a = m.M
	if s1 == 0 {
		at = 0
		au = aH
		av = Ej
		aw = Qv
		goto e
	}
	Qw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Qw
	aYH = m.G1
	aYI = *(*int32)(unsafe.Add(a, uint32(aYH)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aYI
	mO = Fn8876(m, s1, b+68, -2147483647)
	a = m.M
	Qx = *(*int32)(unsafe.Add(a, uint32(s1)))
	if 1073741823 < Qx {
		goto hW
	}
	Qy = Qx + -1
	*(*int32)(unsafe.Add(a, uint32(s1))) = Qy
	if Qy != 0 {
		goto hW
	}
	m.Env.X_Py_Dealloc(m, s1)
	a = m.M
hW:
	if mO == 0 {
		a5 = aH
		a6 = Qv
		a7 = Qw
		goto j
	}
	Qz = 0
	QA = m.G1
	aYJ = *(*int32)(unsafe.Add(a, uint32(QA)+uint32(_consts[1])))
	aYK = *(*int32)(unsafe.Add(a, uint32(QA)+uint32(_consts[88])))
	aYL = m.Env.PyDict_SetItem(m, aYJ, aYK, mO)
	a = m.M
	if !(Qz <= aYL) {
		cE = Qz
		cF = mO
		cG = 119
		goto v
	}
	QB = *(*int32)(unsafe.Add(a, uint32(mO)))
	if 1073741823 < QB {
		goto hX
	}
	QC = QB + -1
	*(*int32)(unsafe.Add(a, uint32(mO))) = QC
	if QC != 0 {
		goto hX
	}
	m.Env.X_Py_Dealloc(m, mO)
	a = m.M
hX:
	aYM = m.G1
	aYN = *(*int32)(unsafe.Add(a, uint32(aYM)+uint32(_consts[66])))
	gm = Fn8875(m, aYN)
	a = m.M
	if gm == 0 {
		QD = 0
		at = QD
		au = aH
		av = QD
		aw = 123
		goto e
	}
	aYO = m.G1
	QE = *(*int32)(unsafe.Add(a, uint32(aYO)+uint32(_consts[89])))
	aYP = *(*int32)(unsafe.Add(a, uint32(gm)+4))
	QF = *(*int32)(unsafe.Add(a, uint32(aYP)+72))
	if QF == 0 {
		goto uO
	}
	aYQ = m.T0[QF].(func(*base.Module, int32, int32) int32)(m, gm, QE)
	a = m.M
	gn = aYQ
uP:
	if gn != 0 {
		goto uQ
	}
	cE = 0
	cF = gm
	cG = 123
	goto v
uO:
	aYR = m.Env.PyObject_GetAttr(m, gm, QE)
	a = m.M
	gn = aYR
	goto uP
uQ:
	QG = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < QG {
		goto hY
	}
	QH = QG + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = QH
	if QH != 0 {
		goto hY
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
hY:
	aYS = m.G1
	aYT = *(*int32)(unsafe.Add(a, uint32(aYS)+uint32(_consts[52])))
	mP = Fn8875(m, aYT)
	a = m.M
	if mP == 0 {
		bV = 0
		bW = gn
		bX = 123
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gn
	QI = 123
	bi = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if bi == 0 {
		Da = 0
		Db = mP
		Dc = gn
		Dd = QI
		goto aA
	}
	QJ = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < QJ {
		goto hZ
	}
	QK = QJ + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = QK
	if QK != 0 {
		goto hZ
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
hZ:
	QL = *(*int32)(unsafe.Add(a, uint32(mP)))
	if 1073741823 < QL {
		goto h0
	}
	QM = QL + -1
	*(*int32)(unsafe.Add(a, uint32(mP))) = QM
	if QM != 0 {
		goto h0
	}
	m.Env.X_Py_Dealloc(m, mP)
	a = m.M
h0:
	QN = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < QN {
		goto uR
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = QN + 1
uR:
	bj = Fn8877(m, bi)
	a = m.M
	if bj == 0 {
		be = bi
		bf = bi
		bg = QI
		bh = 0
		goto k
	}
	QO = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < QO {
		goto h1
	}
	QP = QO + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = QP
	if QP != 0 {
		goto h1
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
h1:
	b6 = Fn8878(m, bj)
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
	QQ = *(*int32)(unsafe.Add(a, uint32(El)+uint32(_consts[90])))
	aYU = *(*int32)(unsafe.Add(a, uint32(El)+uint32(_consts[91])))
	aYV = *(*int32)(unsafe.Add(a, uint32(El)+uint32(_consts[92])))
	aO = Fn8879(m, b6, bj, QQ, QQ, aYU, aYV)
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
	QR = 0
	aYW = m.G1
	aYX = m.Env.PyDict_SetItemString(m, aO, aYW+95045, bi)
	a = m.M
	if aYX < QR {
		L6 = bi
		Ma = QR
		Mb = s2
		goto bI
	}
uS:
	QS = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < QS {
		goto h2
	}
	QT = QS + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = QT
	if QT != 0 {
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
	QU = 0
	QV = m.G1
	aYY = *(*int32)(unsafe.Add(a, uint32(QV)+uint32(_consts[93])))
	aYZ = *(*int32)(unsafe.Add(a, uint32(QV)+uint32(_consts[94])))
	aY0 = m.Env.PyDict_SetItem(m, gp, aYY, aYZ)
	a = m.M
	if aY0 < QU {
		aSH = QU
		goto eJ
	}
	aY1 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	aY2 = m.G9
	aY3 = m.G1
	QW = *(*int32)(unsafe.Add(a, uint32(aY3)+uint32(_consts[95])))
	if aY1 != aY2 {
		goto uT
	}
	aY4 = m.Env.PyDict_SetItem(m, aO, QW, gp)
	a = m.M
	QX = aY4
uU:
	QY = 0
	if QX < QY {
		aSH = QY
		goto eJ
	}
	QZ = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < QZ {
		goto h3
	}
	Q0 = QZ + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = Q0
	if Q0 != 0 {
		goto h3
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
h3:
	aY6 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	aY7 = m.G9
	aY8 = m.G1
	Q1 = *(*int32)(unsafe.Add(a, uint32(aY8)+uint32(_consts[93])))
	if aY6 != aY7 {
		goto uV
	}
	aY9 = m.G22
	aZa = m.Env.PyDict_SetItem(m, aO, Q1, aY9)
	a = m.M
	Q2 = aZa
uW:
	Em = 0
	if Em <= Q2 {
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
	aY5 = m.Env.PyObject_SetItem(m, aO, QW, gp)
	a = m.M
	QX = aY5
	goto uU
uV:
	aZb = m.G22
	aZc = m.Env.PyObject_SetItem(m, aO, Q1, aZb)
	a = m.M
	Q2 = aZc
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
	Q3 = 0
	Q4 = m.G1
	aZd = *(*int32)(unsafe.Add(a, uint32(Q4)+uint32(_consts[96])))
	aZe = *(*int32)(unsafe.Add(a, uint32(Q4)+uint32(_consts[97])))
	aZf = m.Env.PyDict_SetItem(m, gq, aZd, aZe)
	a = m.M
	if aZf < Q3 {
		aSG = Q3
		goto eK
	}
	zr = 0
	s3 = m.G1
	aZg = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[98])))
	aZh = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[91])))
	aZi = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[1])))
	aZj = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[99])))
	eq = Fn8880(m, s3+861424, zr, aZg, zr, aZh, aZi, aZj)
	a = m.M
	if eq == zr {
		aSG = zr
		goto eK
	}
	aZk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eq)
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
	aZl = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	aZm = m.G9
	aZn = m.G1
	Q5 = *(*int32)(unsafe.Add(a, uint32(aZn)+uint32(_consts[100])))
	if aZl != aZm {
		goto uY
	}
	aZo = m.Env.PyDict_SetItem(m, aO, Q5, eq)
	a = m.M
	Q6 = aZo
uZ:
	Q7 = 0
	if Q7 <= Q6 {
		goto u0
	}
	zs = 0
	D = zs
	E = Q7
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
	aZp = m.Env.PyObject_SetItem(m, aO, Q5, eq)
	a = m.M
	Q6 = aZp
	goto uZ
u0:
	Q8 = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < Q8 {
		goto h4
	}
	Q9 = Q8 + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = Q9
	if Q9 != 0 {
		goto h4
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
h4:
	aZq = m.G1
	aZr = *(*int32)(unsafe.Add(a, uint32(aZq)+uint32(_consts[90])))
	gr = Fn8881(m, b6, aZr, bj, aO)
	a = m.M
	if gr == 0 {
		goto eI
	}
	aZs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gr)
	a = m.M
	zt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zt
	aZt = m.G1
	aZu = *(*int32)(unsafe.Add(a, uint32(aZt)+uint32(_consts[17])))
	gs = Fn8875(m, aZu)
	a = m.M
	if gs == zt {
		aSC = zt
		goto eM
	}
	aZv = m.G1
	Ra = *(*int32)(unsafe.Add(a, uint32(aZv)+uint32(_consts[101])))
	aZw = *(*int32)(unsafe.Add(a, uint32(gs)+4))
	Rb = *(*int32)(unsafe.Add(a, uint32(aZw)+72))
	if Rb == 0 {
		goto u1
	}
	aZx = m.T0[Rb].(func(*base.Module, int32, int32) int32)(m, gs, Ra)
	a = m.M
	mQ = aZx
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
	aZy = m.Env.PyObject_GetAttr(m, gs, Ra)
	a = m.M
	mQ = aZy
	goto u2
u3:
	Rc = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < Rc {
		goto h5
	}
	Rd = Rc + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = Rd
	if Rd != 0 {
		goto h5
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
h5:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gr
	zu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = zu
	mR = Fn8876(m, mQ, b+68, -2147483647)
	a = m.M
	Fn8862(m, zu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zu
	Re = *(*int32)(unsafe.Add(a, uint32(mQ)))
	if 1073741823 < Re {
		goto h6
	}
	Rf = Re + -1
	*(*int32)(unsafe.Add(a, uint32(mQ))) = Rf
	if Rf != 0 {
		goto h6
	}
	m.Env.X_Py_Dealloc(m, mQ)
	a = m.M
h6:
	if mR == 0 {
		aSC = zu
		goto eM
	}
	Rg = 0
	Rh = m.G1
	aZz = *(*int32)(unsafe.Add(a, uint32(Rh)+uint32(_consts[1])))
	aZA = *(*int32)(unsafe.Add(a, uint32(Rh)+uint32(_consts[90])))
	aZB = m.Env.PyDict_SetItem(m, aZz, aZA, mR)
	a = m.M
	if !(Rg <= aZB) {
		aSD = mR
		aSE = Rg
		aSF = s2
		goto eL
	}
	Ri = *(*int32)(unsafe.Add(a, uint32(mR)))
	if 1073741823 < Ri {
		goto h7
	}
	Rj = Ri + -1
	*(*int32)(unsafe.Add(a, uint32(mR))) = Rj
	if Rj != 0 {
		goto h7
	}
	m.Env.X_Py_Dealloc(m, mR)
	a = m.M
h7:
	Rk = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < Rk {
		goto h8
	}
	Rl = Rk + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = Rl
	if Rl != 0 {
		goto h8
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
h8:
	Rm = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < Rm {
		goto h9
	}
	Rn = Rm + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = Rn
	if Rn != 0 {
		goto h9
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
h9:
	Ro = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < Ro {
		goto ia
	}
	Rp = Ro + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = Rp
	if Rp != 0 {
		goto ia
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
ia:
	Rq = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < Rq {
		goto ib
	}
	Rr = Rq + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = Rr
	if Rr != 0 {
		goto ib
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ib:
	aZC = m.G1
	aZD = *(*int32)(unsafe.Add(a, uint32(aZC)+uint32(_consts[41])))
	gt = Fn8875(m, aZD)
	a = m.M
	if gt == 0 {
		Rs = 0
		at = Rs
		au = aH
		av = Rs
		aw = 151
		goto e
	}
	Rt = 0
	aZE = m.G1
	aZF = *(*int32)(unsafe.Add(a, uint32(aZE)+uint32(_consts[90])))
	s5 = Fn8875(m, aZF)
	a = m.M
	if s5 == Rt {
		goto eN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	mS = Fn8876(m, s5, b+68, -2147483648)
	a = m.M
	Ru = *(*int32)(unsafe.Add(a, uint32(s5)))
	if 1073741823 < Ru {
		goto ic
	}
	Rv = Ru + -1
	*(*int32)(unsafe.Add(a, uint32(s5))) = Rv
	if Rv != 0 {
		goto ic
	}
	m.Env.X_Py_Dealloc(m, s5)
	a = m.M
ic:
	if mS == 0 {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mS
	aZG = m.G42
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aZG
	mT = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if mT == 0 {
		Da = 0
		Db = mS
		Dc = gt
		Dd = 151
		goto aA
	}
	Rw = *(*int32)(unsafe.Add(a, uint32(mS)))
	if 1073741823 < Rw {
		goto id
	}
	Rx = Rw + -1
	*(*int32)(unsafe.Add(a, uint32(mS))) = Rx
	if Rx != 0 {
		goto id
	}
	m.Env.X_Py_Dealloc(m, mS)
	a = m.M
id:
	mU = Fn8882(m, gt, mT)
	a = m.M
	if mU == 0 {
		yO = 0
		yP = gt
		yQ = 151
		yR = mT
		goto ak
	}
	Ry = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < Ry {
		goto ie
	}
	Rz = Ry + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = Rz
	if Rz != 0 {
		goto ie
	}
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
ie:
	RA = *(*int32)(unsafe.Add(a, uint32(mT)))
	if 1073741823 < RA {
		goto ig
	}
	RB = RA + -1
	*(*int32)(unsafe.Add(a, uint32(mT))) = RB
	if RB != 0 {
		goto ig
	}
	m.Env.X_Py_Dealloc(m, mT)
	a = m.M
ig:
	RC = 0
	RD = m.G1
	aZH = *(*int32)(unsafe.Add(a, uint32(RD)+uint32(_consts[1])))
	aZI = *(*int32)(unsafe.Add(a, uint32(RD)+uint32(_consts[102])))
	aZJ = m.Env.PyDict_SetItem(m, aZH, aZI, mU)
	a = m.M
	if !(RC <= aZJ) {
		cE = RC
		cF = mU
		cG = 151
		goto v
	}
	RE = *(*int32)(unsafe.Add(a, uint32(mU)))
	if 1073741823 < RE {
		goto ih
	}
	RF = RE + -1
	*(*int32)(unsafe.Add(a, uint32(mU))) = RF
	if RF != 0 {
		goto ih
	}
	m.Env.X_Py_Dealloc(m, mU)
	a = m.M
ih:
	bk = m.Env.PyDict_New(m)
	a = m.M
	if bk == 0 {
		RG = 0
		at = RG
		au = aH
		av = RG
		aw = 157
		goto e
	}
	RH = 0
	aZK = m.G1
	aZL = *(*int32)(unsafe.Add(a, uint32(aZK)+uint32(_consts[93])))
	aZM = m.G5
	aZN = m.Env.PyDict_SetItem(m, bk, aZL, aZM)
	a = m.M
	if aZN < RH {
		L3 = RH
		goto bJ
	}
	RI = 0
	aZO = m.G1
	aZP = *(*int32)(unsafe.Add(a, uint32(aZO)+uint32(_consts[103])))
	aZQ = m.G5
	aZR = m.Env.PyDict_SetItem(m, bk, aZP, aZQ)
	a = m.M
	if aZR < RI {
		L3 = RI
		goto bJ
	}
	RJ = 0
	aZS = m.G1
	aZT = *(*int32)(unsafe.Add(a, uint32(aZS)+uint32(_consts[104])))
	aZU = m.G5
	aZV = m.Env.PyDict_SetItem(m, bk, aZT, aZU)
	a = m.M
	if aZV < RJ {
		L3 = RJ
		goto bJ
	}
	RK = 0
	aZW = m.G1
	aZX = *(*int32)(unsafe.Add(a, uint32(aZW)+uint32(_consts[105])))
	aZY = m.G5
	aZZ = m.Env.PyDict_SetItem(m, bk, aZX, aZY)
	a = m.M
	if aZZ < RK {
		C8 = RK
		goto aB
	}
	RL = 0
	aZ0 = m.G1
	aZ1 = *(*int32)(unsafe.Add(a, uint32(aZ0)+uint32(_consts[106])))
	aZ2 = m.G5
	aZ3 = m.Env.PyDict_SetItem(m, bk, aZ1, aZ2)
	a = m.M
	if aZ3 < RL {
		C8 = RL
		goto aB
	}
	Eo = 0
	aZ4 = m.G1
	aZ5 = *(*int32)(unsafe.Add(a, uint32(aZ4)+uint32(_consts[107])))
	aZ6 = m.G5
	aZ7 = m.Env.PyDict_SetItem(m, bk, aZ5, aZ6)
	a = m.M
	if aZ7 < Eo {
		C8 = Eo
		goto aB
	}
	bI = m.Env.PyDict_New(m)
	a = m.M
	if bI == 0 {
		C8 = Eo
		goto aB
	}
	RM = 0
	RN = m.G1
	aZ8 = *(*int32)(unsafe.Add(a, uint32(RN)+uint32(_consts[93])))
	aZ9 = *(*int32)(unsafe.Add(a, uint32(RN)+uint32(_consts[108])))
	a0a = m.Env.PyDict_SetItem(m, bI, aZ8, aZ9)
	a = m.M
	if a0a < RM {
		L0 = RM
		goto bK
	}
	RO = 0
	RP = m.G1
	a0b = *(*int32)(unsafe.Add(a, uint32(RP)+uint32(_consts[103])))
	a0c = *(*int32)(unsafe.Add(a, uint32(RP)+uint32(_consts[109])))
	a0d = m.Env.PyDict_SetItem(m, bI, a0b, a0c)
	a = m.M
	if a0d < RO {
		L0 = RO
		goto bK
	}
	RQ = 0
	RR = m.G1
	a0e = *(*int32)(unsafe.Add(a, uint32(RR)+uint32(_consts[104])))
	a0f = *(*int32)(unsafe.Add(a, uint32(RR)+uint32(_consts[109])))
	a0g = m.Env.PyDict_SetItem(m, bI, a0e, a0f)
	a = m.M
	if a0g < RQ {
		L0 = RQ
		goto bK
	}
	RS = 0
	RT = m.G1
	a0h = *(*int32)(unsafe.Add(a, uint32(RT)+uint32(_consts[105])))
	a0i = *(*int32)(unsafe.Add(a, uint32(RT)+uint32(_consts[109])))
	a0j = m.Env.PyDict_SetItem(m, bI, a0h, a0i)
	a = m.M
	if a0j < RS {
		y5 = RS
		goto af
	}
	RU = 0
	RV = m.G1
	a0k = *(*int32)(unsafe.Add(a, uint32(RV)+uint32(_consts[106])))
	a0l = *(*int32)(unsafe.Add(a, uint32(RV)+uint32(_consts[109])))
	a0m = m.Env.PyDict_SetItem(m, bI, a0k, a0l)
	a = m.M
	if a0m < RU {
		y5 = RU
		goto af
	}
	RW = 0
	RX = m.G1
	a0n = *(*int32)(unsafe.Add(a, uint32(RX)+uint32(_consts[107])))
	a0o = *(*int32)(unsafe.Add(a, uint32(RX)+uint32(_consts[109])))
	a0p = m.Env.PyDict_SetItem(m, bI, a0n, a0o)
	a = m.M
	if a0p < RW {
		y5 = RW
		goto af
	}
	RY = 0
	RZ = m.G1
	a0q = *(*int32)(unsafe.Add(a, uint32(RZ)+uint32(_consts[96])))
	a0r = *(*int32)(unsafe.Add(a, uint32(RZ)+uint32(_consts[110])))
	a0s = m.Env.PyDict_SetItem(m, bI, a0q, a0r)
	a = m.M
	if a0s < RY {
		y5 = RY
		goto af
	}
	zv = 0
	s6 = m.G1
	a0t = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[111])))
	a0u = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[91])))
	a0v = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[1])))
	a0w = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[112])))
	er = Fn8880(m, s6+861440, zv, a0t, zv, a0u, a0v, a0w)
	a = m.M
	if er == zv {
		y5 = zv
		goto af
	}
	a0x = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(er)+68)) = bk
	R0 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < R0 {
		goto u4
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = R0 + 1
u4:
	*(*int32)(unsafe.Add(a, uint32(er)+76)) = bI
	R1 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < R1 {
		goto u5
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = R1 + 1
u5:
	R2 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < R2 {
		goto ii
	}
	R3 = R2 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = R3
	if R3 != 0 {
		goto ii
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ii:
	R4 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < R4 {
		goto ij
	}
	R5 = R4 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = R5
	if R5 != 0 {
		goto ij
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
ij:
	R6 = 0
	R7 = m.G1
	a0y = *(*int32)(unsafe.Add(a, uint32(R7)+uint32(_consts[1])))
	a0z = *(*int32)(unsafe.Add(a, uint32(R7)+uint32(_consts[111])))
	a0A = m.Env.PyDict_SetItem(m, a0y, a0z, er)
	a = m.M
	if !(R6 <= a0A) {
		bV = R6
		bW = er
		bX = 157
		goto n
	}
	R8 = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < R8 {
		goto ik
	}
	R9 = R8 + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = R9
	if R9 != 0 {
		goto ik
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
ik:
	a0B = m.G1
	a0C = *(*int32)(unsafe.Add(a, uint32(a0B)+uint32(_consts[41])))
	es = Fn8875(m, a0C)
	a = m.M
	if es == 0 {
		Sa = 0
		at = Sa
		au = aH
		av = Sa
		aw = 244
		goto e
	}
	Ep = 0
	a0D = m.G1
	a0E = *(*int32)(unsafe.Add(a, uint32(a0D)+uint32(_consts[51])))
	gu = Fn8875(m, a0E)
	a = m.M
	if gu == Ep {
		aSB = Ep
		goto eO
	}
	a0F = m.G1
	Sb = *(*int32)(unsafe.Add(a, uint32(a0F)+uint32(_consts[113])))
	a0G = *(*int32)(unsafe.Add(a, uint32(gu)+4))
	Sc = *(*int32)(unsafe.Add(a, uint32(a0G)+72))
	if Sc == 0 {
		goto u6
	}
	a0H = m.T0[Sc].(func(*base.Module, int32, int32) int32)(m, gu, Sb)
	a = m.M
	mV = a0H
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
	a0I = m.Env.PyObject_GetAttr(m, gu, Sb)
	a = m.M
	mV = a0I
	goto u7
u8:
	Sd = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < Sd {
		goto il
	}
	Se = Sd + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = Se
	if Se != 0 {
		goto il
	}
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
il:
	Eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Eq
	a0J = m.G1
	a0K = *(*int32)(unsafe.Add(a, uint32(a0J)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0K
	mW = Fn8876(m, mV, b+68, -2147483647)
	a = m.M
	Sf = *(*int32)(unsafe.Add(a, uint32(mV)))
	if 1073741823 < Sf {
		goto im
	}
	Sg = Sf + -1
	*(*int32)(unsafe.Add(a, uint32(mV))) = Sg
	if Sg != 0 {
		goto im
	}
	m.Env.X_Py_Dealloc(m, mV)
	a = m.M
im:
	if mW == 0 {
		aSB = Eq
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mW
	a0L = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0L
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
	Sh = *(*int32)(unsafe.Add(a, uint32(mW)))
	if 1073741823 < Sh {
		goto in
	}
	Si = Sh + -1
	*(*int32)(unsafe.Add(a, uint32(mW))) = Si
	if Si != 0 {
		goto in
	}
	m.Env.X_Py_Dealloc(m, mW)
	a = m.M
in:
	mY = Fn8882(m, es, mX)
	a = m.M
	if mY == 0 {
		it = mX
		iu = 0
		iv = es
		iw = 244
		goto Q
	}
	Sj = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < Sj {
		goto io
	}
	Sk = Sj + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = Sk
	if Sk != 0 {
		goto io
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
io:
	Sl = *(*int32)(unsafe.Add(a, uint32(mX)))
	if 1073741823 < Sl {
		goto ip
	}
	Sm = Sl + -1
	*(*int32)(unsafe.Add(a, uint32(mX))) = Sm
	if Sm != 0 {
		goto ip
	}
	m.Env.X_Py_Dealloc(m, mX)
	a = m.M
ip:
	Sn = 0
	So = m.G1
	a0M = *(*int32)(unsafe.Add(a, uint32(So)+uint32(_consts[1])))
	a0N = *(*int32)(unsafe.Add(a, uint32(So)+uint32(_consts[115])))
	a0O = m.Env.PyDict_SetItem(m, a0M, a0N, mY)
	a = m.M
	if !(Sn <= a0O) {
		sD = aH
		sE = Sn
		sF = 244
		sG = mY
		goto X
	}
	Sp = *(*int32)(unsafe.Add(a, uint32(mY)))
	if 1073741823 < Sp {
		goto iq
	}
	Sq = Sp + -1
	*(*int32)(unsafe.Add(a, uint32(mY))) = Sq
	if Sq != 0 {
		goto iq
	}
	m.Env.X_Py_Dealloc(m, mY)
	a = m.M
iq:
	Er = 0
	Sr = 275
	a0P = m.G1
	a0Q = *(*int32)(unsafe.Add(a, uint32(a0P)+uint32(_consts[41])))
	dj = Fn8875(m, a0Q)
	a = m.M
	if dj == Er {
		a5 = aH
		a6 = Sr
		a7 = Er
		goto j
	}
	a0R = m.G1
	a0S = *(*int32)(unsafe.Add(a, uint32(a0R)+uint32(_consts[51])))
	gv = Fn8875(m, a0S)
	a = m.M
	if gv == 0 {
		LQ = aH
		LR = Sr
		LS = Er
		LT = dj
		goto bM
	}
	a0T = m.G1
	Ss = *(*int32)(unsafe.Add(a, uint32(a0T)+uint32(_consts[116])))
	a0U = *(*int32)(unsafe.Add(a, uint32(gv)+4))
	St = *(*int32)(unsafe.Add(a, uint32(a0U)+72))
	if St == 0 {
		goto u9
	}
	a0V = m.T0[St].(func(*base.Module, int32, int32) int32)(m, gv, Ss)
	a = m.M
	mZ = a0V
va:
	if mZ != 0 {
		goto vb
	}
	aSp = gv
	aSq = 275
	aSr = dj
	goto eQ
u9:
	a0W = m.Env.PyObject_GetAttr(m, gv, Ss)
	a = m.M
	mZ = a0W
	goto va
vb:
	Su = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < Su {
		goto ir
	}
	Sv = Su + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = Sv
	if Sv != 0 {
		goto ir
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
ir:
	Sw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Sw
	a0X = m.G1
	a0Y = *(*int32)(unsafe.Add(a, uint32(a0X)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0Y
	m0 = Fn8876(m, mZ, b+68, -2147483647)
	a = m.M
	Sx = *(*int32)(unsafe.Add(a, uint32(mZ)))
	if 1073741823 < Sx {
		goto is
	}
	Sy = Sx + -1
	*(*int32)(unsafe.Add(a, uint32(mZ))) = Sy
	if Sy != 0 {
		goto is
	}
	m.Env.X_Py_Dealloc(m, mZ)
	a = m.M
is:
	if m0 == 0 {
		sD = aH
		sE = Sw
		sF = 275
		sG = dj
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = m0
	a0Z = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0Z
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
	aqh = 0
	bz = Gq
	bA = aqh
	bB = Gr
	bC = Gs
	bD = Gt
	bE = aqh
	goto m
vd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	qJ = Fn8876(m, xF, b+68, -2147483647)
	a = m.M
	aDW = *(*int32)(unsafe.Add(a, uint32(xF)))
	if 1073741823 < aDW {
		goto iu
	}
	aDX = aDW + -1
	*(*int32)(unsafe.Add(a, uint32(xF))) = aDX
	if aDX != 0 {
		goto iu
	}
	m.Env.X_Py_Dealloc(m, xF)
	a = m.M
iu:
	if qJ != 0 {
		goto ve
	}
	HW = 0
	sH = HW
	sI = o
	sJ = HW
	sK = xE
	sL = aa
	sM = HW
	sN = cB
	goto W
o:
	LU = b1
	LV = b2
	LW = 0
	LX = b3
	LY = b4
	LZ = b5
	goto bL
vf:
	aqi = m.G1
	bth = *(*int32)(unsafe.Add(a, uint32(aqi)+uint32(_consts[117])))
	bti = *(*int32)(unsafe.Add(a, uint32(aqi)+uint32(_consts[118])))
	btj = m.Env.PyDict_SetItem(m, co, bth, bti)
	a = m.M
	if btj < 0 {
		goto T
	}
	aqj = m.G1
	btk = *(*int32)(unsafe.Add(a, uint32(aqj)+uint32(_consts[119])))
	btl = *(*int32)(unsafe.Add(a, uint32(aqj)+uint32(_consts[120])))
	btm = m.Env.PyDict_SetItem(m, co, btk, btl)
	a = m.M
	if btm < 0 {
		goto T
	}
	aqk = m.G1
	btn = *(*int32)(unsafe.Add(a, uint32(aqk)+uint32(_consts[121])))
	bto = *(*int32)(unsafe.Add(a, uint32(aqk)+uint32(_consts[120])))
	btp = m.Env.PyDict_SetItem(m, co, btn, bto)
	a = m.M
	if btp < 0 {
		goto T
	}
	aql = m.G1
	btq = *(*int32)(unsafe.Add(a, uint32(aql)+uint32(_consts[122])))
	btr = *(*int32)(unsafe.Add(a, uint32(aql)+uint32(_consts[123])))
	bts = m.Env.PyDict_SetItem(m, co, btq, btr)
	a = m.M
	if bts < 0 {
		goto T
	}
	aqm = m.G1
	btt = *(*int32)(unsafe.Add(a, uint32(aqm)+uint32(_consts[124])))
	btu = *(*int32)(unsafe.Add(a, uint32(aqm)+uint32(_consts[123])))
	btv = m.Env.PyDict_SetItem(m, co, btt, btu)
	a = m.M
	if btv < 0 {
		goto T
	}
	aqn = m.G1
	btw = *(*int32)(unsafe.Add(a, uint32(aqn)+uint32(_consts[125])))
	btx = *(*int32)(unsafe.Add(a, uint32(aqn)+uint32(_consts[126])))
	bty = m.Env.PyDict_SetItem(m, co, btw, btx)
	a = m.M
	if bty < 0 {
		goto T
	}
	btz = *(*int32)(unsafe.Add(a, uint32(y)+4))
	btA = m.G9
	btB = m.G1
	aqo = *(*int32)(unsafe.Add(a, uint32(btB)+uint32(_consts[95])))
	if btz != btA {
		goto vg
	}
	btC = m.Env.PyDict_SetItem(m, y, aqo, co)
	a = m.M
	aqp = btC
vh:
	if aqp < 0 {
		goto T
	}
	aqq = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < aqq {
		goto iv
	}
	aqr = aqq + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = aqr
	if aqr != 0 {
		goto iv
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
iv:
	btE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	btF = m.G9
	btG = m.G1
	aqs = *(*int32)(unsafe.Add(a, uint32(btG)+uint32(_consts[117])))
	if btE != btF {
		goto vi
	}
	btH = m.G22
	btI = m.Env.PyDict_SetItem(m, y, aqs, btH)
	a = m.M
	aqt = btI
vj:
	aqu = 0
	if aqu <= aqt {
		goto vk
	}
	bz = aq
	bA = aqu
	bB = am
	bC = 1967
	bD = y
	bE = 0
	goto m
vc:
	Sz = *(*int32)(unsafe.Add(a, uint32(m0)))
	if 1073741823 < Sz {
		goto iw
	}
	SA = Sz + -1
	*(*int32)(unsafe.Add(a, uint32(m0))) = SA
	if SA != 0 {
		goto iw
	}
	m.Env.X_Py_Dealloc(m, m0)
	a = m.M
iw:
	m2 = Fn8882(m, dj, m1)
	a = m.M
	if m2 == 0 {
		LK = aH
		LL = 0
		LM = 275
		LN = m1
		LO = dj
		goto bN
	}
	SB = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < SB {
		goto ix
	}
	SC = SB + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = SC
	if SC != 0 {
		goto ix
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
ix:
	SD = *(*int32)(unsafe.Add(a, uint32(m1)))
	if 1073741823 < SD {
		goto iy
	}
	SE = SD + -1
	*(*int32)(unsafe.Add(a, uint32(m1))) = SE
	if SE != 0 {
		goto iy
	}
	m.Env.X_Py_Dealloc(m, m1)
	a = m.M
iy:
	SF = 0
	SG = m.G1
	a00 = *(*int32)(unsafe.Add(a, uint32(SG)+uint32(_consts[1])))
	a01 = *(*int32)(unsafe.Add(a, uint32(SG)+uint32(_consts[127])))
	a02 = m.Env.PyDict_SetItem(m, a00, a01, m2)
	a = m.M
	if !(SF <= a02) {
		it = m2
		iu = 0
		iv = SF
		iw = 275
		goto Q
	}
	SH = *(*int32)(unsafe.Add(a, uint32(m2)))
	if 1073741823 < SH {
		goto iz
	}
	SI = SH + -1
	*(*int32)(unsafe.Add(a, uint32(m2))) = SI
	if SI != 0 {
		goto iz
	}
	m.Env.X_Py_Dealloc(m, m2)
	a = m.M
iz:
	a03 = m.G1
	a04 = *(*int32)(unsafe.Add(a, uint32(a03)+uint32(_consts[41])))
	gw = Fn8875(m, a04)
	a = m.M
	if gw == 0 {
		SJ = 0
		at = SJ
		au = aH
		av = SJ
		aw = 306
		goto e
	}
	a05 = m.G1
	a06 = *(*int32)(unsafe.Add(a, uint32(a05)+uint32(_consts[51])))
	gx = Fn8875(m, a06)
	a = m.M
	if gx == 0 {
		goto eT
	}
	a07 = m.G1
	SK = *(*int32)(unsafe.Add(a, uint32(a07)+uint32(_consts[128])))
	a08 = *(*int32)(unsafe.Add(a, uint32(gx)+4))
	SL = *(*int32)(unsafe.Add(a, uint32(a08)+72))
	if SL == 0 {
		goto vl
	}
	a09 = m.T0[SL].(func(*base.Module, int32, int32) int32)(m, gx, SK)
	a = m.M
	m3 = a09
vm:
	if m3 != 0 {
		goto vn
	}
	aSf = gx
	goto eS
vl:
	a1a = m.Env.PyObject_GetAttr(m, gx, SK)
	a = m.M
	m3 = a1a
	goto vm
vn:
	SM = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < SM {
		goto iA
	}
	SN = SM + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = SN
	if SN != 0 {
		goto iA
	}
	m.Env.X_Py_Dealloc(m, gx)
	a = m.M
iA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	a1b = m.G1
	a1c = *(*int32)(unsafe.Add(a, uint32(a1b)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1c
	m4 = Fn8876(m, m3, b+68, -2147483647)
	a = m.M
	SO = *(*int32)(unsafe.Add(a, uint32(m3)))
	if 1073741823 < SO {
		goto iB
	}
	SP = SO + -1
	*(*int32)(unsafe.Add(a, uint32(m3))) = SP
	if SP != 0 {
		goto iB
	}
	m.Env.X_Py_Dealloc(m, m3)
	a = m.M
iB:
	if m4 == 0 {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = m4
	a1d = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1d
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
	SQ = *(*int32)(unsafe.Add(a, uint32(m4)))
	if 1073741823 < SQ {
		goto iC
	}
	SR = SQ + -1
	*(*int32)(unsafe.Add(a, uint32(m4))) = SR
	if SR != 0 {
		goto iC
	}
	m.Env.X_Py_Dealloc(m, m4)
	a = m.M
iC:
	m7 = Fn8882(m, gw, m5)
	a = m.M
	if m7 == 0 {
		be = gw
		bf = m5
		bg = 306
		bh = 0
		goto k
	}
	SS = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < SS {
		goto iD
	}
	ST = SS + -1
	*(*int32)(unsafe.Add(a, uint32(gw))) = ST
	if ST != 0 {
		goto iD
	}
	m.Env.X_Py_Dealloc(m, gw)
	a = m.M
iD:
	SU = *(*int32)(unsafe.Add(a, uint32(m5)))
	if 1073741823 < SU {
		goto iE
	}
	SV = SU + -1
	*(*int32)(unsafe.Add(a, uint32(m5))) = SV
	if SV != 0 {
		goto iE
	}
	m.Env.X_Py_Dealloc(m, m5)
	a = m.M
iE:
	SW = 0
	SX = m.G1
	a1e = *(*int32)(unsafe.Add(a, uint32(SX)+uint32(_consts[1])))
	a1f = *(*int32)(unsafe.Add(a, uint32(SX)+uint32(_consts[129])))
	a1g = m.Env.PyDict_SetItem(m, a1e, a1f, m7)
	a = m.M
	if !(SW <= a1g) {
		C2 = aH
		C3 = SW
		C4 = 306
		C5 = m7
		goto aC
	}
	SY = *(*int32)(unsafe.Add(a, uint32(m7)))
	if 1073741823 < SY {
		goto iF
	}
	SZ = SY + -1
	*(*int32)(unsafe.Add(a, uint32(m7))) = SZ
	if SZ != 0 {
		goto iF
	}
	m.Env.X_Py_Dealloc(m, m7)
	a = m.M
iF:
	zw = 0
	zx = 337
	a1h = m.G1
	a1i = *(*int32)(unsafe.Add(a, uint32(a1h)+uint32(_consts[41])))
	dk = Fn8875(m, a1i)
	a = m.M
	if dk == zw {
		a5 = aH
		a6 = zx
		a7 = zw
		goto j
	}
	a1j = m.G1
	a1k = *(*int32)(unsafe.Add(a, uint32(a1j)+uint32(_consts[51])))
	gy = Fn8875(m, a1k)
	a = m.M
	if gy == 0 {
		el = aH
		em = zx
		en = zw
		eo = dk
		goto z
	}
	a1l = m.G1
	S0 = *(*int32)(unsafe.Add(a, uint32(a1l)+uint32(_consts[130])))
	a1m = *(*int32)(unsafe.Add(a, uint32(gy)+4))
	S1 = *(*int32)(unsafe.Add(a, uint32(a1m)+72))
	if S1 == 0 {
		goto vo
	}
	a1n = m.T0[S1].(func(*base.Module, int32, int32) int32)(m, gy, S0)
	a = m.M
	m8 = a1n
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
	a1o = m.Env.PyObject_GetAttr(m, gy, S0)
	a = m.M
	m8 = a1o
	goto vp
vq:
	S2 = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < S2 {
		goto iG
	}
	S3 = S2 + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = S3
	if S3 != 0 {
		goto iG
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
iG:
	S4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S4
	a1p = m.G1
	a1q = *(*int32)(unsafe.Add(a, uint32(a1p)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1q
	m9 = Fn8876(m, m8, b+68, -2147483647)
	a = m.M
	S5 = *(*int32)(unsafe.Add(a, uint32(m8)))
	if 1073741823 < S5 {
		goto iH
	}
	S6 = S5 + -1
	*(*int32)(unsafe.Add(a, uint32(m8))) = S6
	if S6 != 0 {
		goto iH
	}
	m.Env.X_Py_Dealloc(m, m8)
	a = m.M
iH:
	if m9 == 0 {
		el = aH
		em = zx
		en = S4
		eo = dk
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = m9
	a1r = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1r
	na = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if na == 0 {
		LE = 0
		LF = m9
		LG = 337
		LH = dk
		goto bO
	}
	S7 = *(*int32)(unsafe.Add(a, uint32(m9)))
	if 1073741823 < S7 {
		goto iI
	}
	S8 = S7 + -1
	*(*int32)(unsafe.Add(a, uint32(m9))) = S8
	if S8 != 0 {
		goto iI
	}
	m.Env.X_Py_Dealloc(m, m9)
	a = m.M
iI:
	nb = Fn8882(m, dk, na)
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
	S9 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < S9 {
		goto iJ
	}
	Ta = S9 + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = Ta
	if Ta != 0 {
		goto iJ
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
iJ:
	Tb = *(*int32)(unsafe.Add(a, uint32(na)))
	if 1073741823 < Tb {
		goto iK
	}
	Tc = Tb + -1
	*(*int32)(unsafe.Add(a, uint32(na))) = Tc
	if Tc != 0 {
		goto iK
	}
	m.Env.X_Py_Dealloc(m, na)
	a = m.M
iK:
	Td = 0
	Te = m.G1
	a1s = *(*int32)(unsafe.Add(a, uint32(Te)+uint32(_consts[1])))
	a1t = *(*int32)(unsafe.Add(a, uint32(Te)+uint32(_consts[131])))
	a1u = m.Env.PyDict_SetItem(m, a1s, a1t, nb)
	a = m.M
	if !(Td <= a1u) {
		cE = Td
		cF = nb
		cG = 337
		goto v
	}
	Tf = *(*int32)(unsafe.Add(a, uint32(nb)))
	if 1073741823 < Tf {
		goto iL
	}
	Tg = Tf + -1
	*(*int32)(unsafe.Add(a, uint32(nb))) = Tg
	if Tg != 0 {
		goto iL
	}
	m.Env.X_Py_Dealloc(m, nb)
	a = m.M
iL:
	a1v = m.G1
	a1w = *(*int32)(unsafe.Add(a, uint32(a1v)+uint32(_consts[41])))
	iX = Fn8875(m, a1w)
	a = m.M
	if iX == 0 {
		Th = 0
		at = Th
		au = aH
		av = Th
		aw = 368
		goto e
	}
	Es = 0
	a1x = m.G1
	a1y = *(*int32)(unsafe.Add(a, uint32(a1x)+uint32(_consts[90])))
	s9 = Fn8875(m, a1y)
	a = m.M
	if s9 == Es {
		goto eZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	nd = Fn8876(m, s9, b+68, -2147483648)
	a = m.M
	Ti = *(*int32)(unsafe.Add(a, uint32(s9)))
	if 1073741823 < Ti {
		goto iM
	}
	Tj = Ti + -1
	*(*int32)(unsafe.Add(a, uint32(s9))) = Tj
	if Tj != 0 {
		goto iM
	}
	m.Env.X_Py_Dealloc(m, s9)
	a = m.M
iM:
	if nd == 0 {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nd
	a1z = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1z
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
	Tk = *(*int32)(unsafe.Add(a, uint32(nd)))
	if 1073741823 < Tk {
		goto iN
	}
	Tl = Tk + -1
	*(*int32)(unsafe.Add(a, uint32(nd))) = Tl
	if Tl != 0 {
		goto iN
	}
	m.Env.X_Py_Dealloc(m, nd)
	a = m.M
iN:
	ng = Fn8882(m, iX, ne)
	a = m.M
	if ng == 0 {
		aRN = ne
		goto eY
	}
	Tm = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < Tm {
		goto iO
	}
	Tn = Tm + -1
	*(*int32)(unsafe.Add(a, uint32(iX))) = Tn
	if Tn != 0 {
		goto iO
	}
	m.Env.X_Py_Dealloc(m, iX)
	a = m.M
iO:
	To = *(*int32)(unsafe.Add(a, uint32(ne)))
	if 1073741823 < To {
		goto iP
	}
	Tp = To + -1
	*(*int32)(unsafe.Add(a, uint32(ne))) = Tp
	if Tp != 0 {
		goto iP
	}
	m.Env.X_Py_Dealloc(m, ne)
	a = m.M
iP:
	Tq = 0
	Tr = m.G1
	a1A = *(*int32)(unsafe.Add(a, uint32(Tr)+uint32(_consts[1])))
	a1B = *(*int32)(unsafe.Add(a, uint32(Tr)+uint32(_consts[132])))
	a1C = m.Env.PyDict_SetItem(m, a1A, a1B, ng)
	a = m.M
	if !(Tq <= a1C) {
		bV = Tq
		bW = ng
		bX = 368
		goto n
	}
	Ts = *(*int32)(unsafe.Add(a, uint32(ng)))
	if 1073741823 < Ts {
		goto iQ
	}
	Tt = Ts + -1
	*(*int32)(unsafe.Add(a, uint32(ng))) = Tt
	if Tt != 0 {
		goto iQ
	}
	m.Env.X_Py_Dealloc(m, ng)
	a = m.M
iQ:
	a1D = m.G1
	a1E = *(*int32)(unsafe.Add(a, uint32(a1D)+uint32(_consts[66])))
	gz = Fn8875(m, a1E)
	a = m.M
	if gz == 0 {
		Tu = 0
		at = Tu
		au = aH
		av = Tu
		aw = 393
		goto e
	}
	a1F = m.G1
	Tv = *(*int32)(unsafe.Add(a, uint32(a1F)+uint32(_consts[89])))
	a1G = *(*int32)(unsafe.Add(a, uint32(gz)+4))
	Tw = *(*int32)(unsafe.Add(a, uint32(a1G)+72))
	if Tw == 0 {
		goto vr
	}
	a1H = m.T0[Tw].(func(*base.Module, int32, int32) int32)(m, gz, Tv)
	a = m.M
	iY = a1H
vs:
	if iY != 0 {
		goto vt
	}
	bV = 0
	bW = gz
	bX = 393
	goto n
vr:
	a1I = m.Env.PyObject_GetAttr(m, gz, Tv)
	a = m.M
	iY = a1I
	goto vs
vt:
	Tx = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < Tx {
		goto iR
	}
	Ty = Tx + -1
	*(*int32)(unsafe.Add(a, uint32(gz))) = Ty
	if Ty != 0 {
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
	Tz = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < Tz {
		goto iS
	}
	TA = Tz + -1
	*(*int32)(unsafe.Add(a, uint32(iY))) = TA
	if TA != 0 {
		goto iS
	}
	m.Env.X_Py_Dealloc(m, iY)
	a = m.M
iS:
	TB = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < TB {
		goto vu
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = TB + 1
vu:
	a8 = Fn8877(m, bJ)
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
	TC = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < TC {
		goto iT
	}
	TD = TC + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = TD
	if TD != 0 {
		goto iT
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
iT:
	ni = 393
	bl = Fn8878(m, a8)
	a = m.M
	if bl != 0 {
		goto vv
	}
	TF = 0
vw:
	ta = 0
	D = TF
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
	TG = 0
	a1L = m.G1
	a1M = m.Env.PyDict_SetItemString(m, ay, a1L+95045, bJ)
	a = m.M
	if TG <= a1M {
		goto iU
	}
	zz = 0
	D = bl
	E = zz
	A = a8
	F = TG
	G = bJ
	H = ni
	I = zz
	J = zz
	K = zz
	L = ay
	goto c
vv:
	Et = m.G1
	TE = *(*int32)(unsafe.Add(a, uint32(Et)+uint32(_consts[133])))
	a1J = *(*int32)(unsafe.Add(a, uint32(Et)+uint32(_consts[91])))
	a1K = *(*int32)(unsafe.Add(a, uint32(Et)+uint32(_consts[134])))
	ay = Fn8879(m, bl, a8, TE, TE, a1J, a1K)
	a = m.M
	if ay != 0 {
		goto vx
	}
	TF = bl
	goto vw
iU:
	TH = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < TH {
		goto iV
	}
	TI = TH + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = TI
	if TI != 0 {
		goto iV
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
iV:
	gA = m.Env.PyDict_New(m)
	a = m.M
	if gA == 0 {
		LE = bl
		LF = a8
		LG = ni
		LH = ay
		goto bO
	}
	TJ = 0
	TK = m.G1
	a1N = *(*int32)(unsafe.Add(a, uint32(TK)+uint32(_consts[135])))
	a1O = *(*int32)(unsafe.Add(a, uint32(TK)+uint32(_consts[94])))
	a1P = m.Env.PyDict_SetItem(m, gA, a1N, a1O)
	a = m.M
	if a1P < TJ {
		aRG = TJ
		goto e1
	}
	a1Q = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	a1R = m.G9
	a1S = m.G1
	TL = *(*int32)(unsafe.Add(a, uint32(a1S)+uint32(_consts[95])))
	if a1Q != a1R {
		goto vy
	}
	a1T = m.Env.PyDict_SetItem(m, ay, TL, gA)
	a = m.M
	TM = a1T
vz:
	TN = 0
	if TM < TN {
		aRG = TN
		goto e1
	}
	TO = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < TO {
		goto iW
	}
	TP = TO + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = TP
	if TP != 0 {
		goto iW
	}
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
iW:
	a1V = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	a1W = m.G9
	a1X = m.G1
	TQ = *(*int32)(unsafe.Add(a, uint32(a1X)+uint32(_consts[135])))
	if a1V != a1W {
		goto vA
	}
	a1Y = m.G22
	a1Z = m.Env.PyDict_SetItem(m, ay, TQ, a1Y)
	a = m.M
	TR = a1Z
vB:
	Eu = 0
	if Eu <= TR {
		goto vC
	}
	aRH = bl
	aRI = a8
	aRJ = 411
	aRK = Eu
	aRL = ay
	goto e0
vy:
	a1U = m.Env.PyObject_SetItem(m, ay, TL, gA)
	a = m.M
	TM = a1U
	goto vz
vA:
	a10 = m.G22
	a11 = m.Env.PyObject_SetItem(m, ay, TQ, a10)
	a = m.M
	TR = a11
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
	TS = 0
	TT = m.G1
	a12 = *(*int32)(unsafe.Add(a, uint32(TT)+uint32(_consts[96])))
	a13 = *(*int32)(unsafe.Add(a, uint32(TT)+uint32(_consts[97])))
	a14 = m.Env.PyDict_SetItem(m, gB, a12, a13)
	a = m.M
	if a14 < TS {
		aRF = TS
		goto e2
	}
	zA = 0
	tb = m.G1
	a15 = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[136])))
	a16 = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[91])))
	a17 = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[1])))
	a18 = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[137])))
	et = Fn8880(m, tb+861456, zA, a15, zA, a16, a17, a18)
	a = m.M
	if et == zA {
		aRF = zA
		goto e2
	}
	a19 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, et)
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
	a2a = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	a2b = m.G9
	a2c = m.G1
	TU = *(*int32)(unsafe.Add(a, uint32(a2c)+uint32(_consts[100])))
	if a2a != a2b {
		goto vD
	}
	a2d = m.Env.PyDict_SetItem(m, ay, TU, et)
	a = m.M
	TV = a2d
vE:
	TW = 0
	if TW <= TV {
		goto vF
	}
	zB = 0
	D = bl
	E = zB
	A = a8
	F = TW
	G = zB
	H = 413
	I = et
	J = zB
	K = zB
	L = ay
	goto c
vD:
	a2e = m.Env.PyObject_SetItem(m, ay, TU, et)
	a = m.M
	TV = a2e
	goto vE
vF:
	TX = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < TX {
		goto iX
	}
	TY = TX + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = TY
	if TY != 0 {
		goto iX
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
iX:
	zC = 0
	a2f = m.G1
	a2g = *(*int32)(unsafe.Add(a, uint32(a2f)+uint32(_consts[133])))
	gC = Fn8881(m, bl, a2g, a8, ay)
	a = m.M
	if gC == zC {
		Lx = bl
		Ly = a8
		Lz = zC
		LA = ni
		LB = ay
		goto bP
	}
	a2h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gC)
	a = m.M
	a2i = m.G1
	a2j = *(*int32)(unsafe.Add(a, uint32(a2i)+uint32(_consts[17])))
	gD = Fn8875(m, a2j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gD
	if gD == 0 {
		Lw = zC
		goto bQ
	}
	a2k = m.G1
	TZ = *(*int32)(unsafe.Add(a, uint32(a2k)+uint32(_consts[101])))
	a2l = *(*int32)(unsafe.Add(a, uint32(gD)+4))
	T1 = *(*int32)(unsafe.Add(a, uint32(a2l)+72))
	if T1 == 0 {
		goto vG
	}
	a2m = m.T0[T1].(func(*base.Module, int32, int32) int32)(m, gD, TZ)
	a = m.M
	nj = a2m
vH:
	if nj == 0 {
		Lw = zC
		goto bQ
	}
	T2 = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < T2 {
		goto iY
	}
	T3 = T2 + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = T3
	if T3 != 0 {
		goto iY
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
iY:
	Ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ev
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gC
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ev
	nk = Fn8876(m, nj, b+68, -2147483647)
	a = m.M
	T4 = *(*int32)(unsafe.Add(a, uint32(nj)))
	if 1073741823 < T4 {
		goto iZ
	}
	T5 = T4 + -1
	*(*int32)(unsafe.Add(a, uint32(nj))) = T5
	if T5 != 0 {
		goto iZ
	}
	m.Env.X_Py_Dealloc(m, nj)
	a = m.M
iZ:
	if nk == 0 {
		Lw = Ev
		goto bQ
	}
	T6 = 0
	T7 = m.G1
	a2o = *(*int32)(unsafe.Add(a, uint32(T7)+uint32(_consts[1])))
	a2p = *(*int32)(unsafe.Add(a, uint32(T7)+uint32(_consts[133])))
	a2q = m.Env.PyDict_SetItem(m, a2o, a2p, nk)
	a = m.M
	if T6 <= a2q {
		goto vI
	}
	Ew = 0
	D = bl
	E = Ew
	A = a8
	F = T6
	G = nk
	H = ni
	I = gC
	J = Ew
	K = Ew
	L = ay
	goto c
vG:
	a2n = m.Env.PyObject_GetAttr(m, gD, TZ)
	a = m.M
	nj = a2n
	goto vH
vI:
	T8 = *(*int32)(unsafe.Add(a, uint32(nk)))
	if 1073741823 < T8 {
		goto i0
	}
	T9 = T8 + -1
	*(*int32)(unsafe.Add(a, uint32(nk))) = T9
	if T9 != 0 {
		goto i0
	}
	m.Env.X_Py_Dealloc(m, nk)
	a = m.M
i0:
	Ua = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < Ua {
		goto i1
	}
	Ub = Ua + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = Ub
	if Ub != 0 {
		goto i1
	}
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
i1:
	Uc = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < Uc {
		goto i2
	}
	Ud = Uc + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = Ud
	if Ud != 0 {
		goto i2
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
i2:
	Ue = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < Ue {
		goto i3
	}
	Uf = Ue + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = Uf
	if Uf != 0 {
		goto i3
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
i3:
	Ug = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < Ug {
		goto i4
	}
	Uh = Ug + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = Uh
	if Uh != 0 {
		goto i4
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
i4:
	az = 1
	bK = m.Env.PyDict_New(m)
	a = m.M
	if bK == 0 {
		Ui = 0
		at = Ui
		au = az
		av = Ui
		aw = 417
		goto e
	}
	Uj = 0
	a2r = m.G1
	a2s = *(*int32)(unsafe.Add(a, uint32(a2r)+uint32(_consts[93])))
	a2t = m.G5
	a2u = m.Env.PyDict_SetItem(m, bK, a2s, a2t)
	a = m.M
	if a2u < Uj {
		iL = Uj
		goto N
	}
	Uk = 0
	a2v = m.G1
	a2w = *(*int32)(unsafe.Add(a, uint32(a2v)+uint32(_consts[103])))
	a2x = m.G5
	a2y = m.Env.PyDict_SetItem(m, bK, a2w, a2x)
	a = m.M
	if a2y < Uk {
		iL = Uk
		goto N
	}
	Ul = 0
	a2z = m.G1
	a2A = *(*int32)(unsafe.Add(a, uint32(a2z)+uint32(_consts[104])))
	a2B = m.G5
	a2C = m.Env.PyDict_SetItem(m, bK, a2A, a2B)
	a = m.M
	if a2C < Ul {
		iL = Ul
		goto N
	}
	Um = 0
	a2D = m.G1
	a2E = *(*int32)(unsafe.Add(a, uint32(a2D)+uint32(_consts[105])))
	a2F = m.G5
	a2G = m.Env.PyDict_SetItem(m, bK, a2E, a2F)
	a = m.M
	if a2G < Um {
		iL = Um
		goto N
	}
	Un = 0
	a2H = m.G1
	a2I = *(*int32)(unsafe.Add(a, uint32(a2H)+uint32(_consts[106])))
	a2J = m.G5
	a2K = m.Env.PyDict_SetItem(m, bK, a2I, a2J)
	a = m.M
	if a2K < Un {
		iL = Un
		goto N
	}
	Uo = 0
	a2L = m.G1
	a2M = *(*int32)(unsafe.Add(a, uint32(a2L)+uint32(_consts[107])))
	a2N = m.G5
	a2O = m.Env.PyDict_SetItem(m, bK, a2M, a2N)
	a = m.M
	if a2O < Uo {
		iL = Uo
		goto N
	}
	Ex = 0
	a2P = m.G1
	a2Q = *(*int32)(unsafe.Add(a, uint32(a2P)+uint32(_consts[135])))
	a2R = m.G5
	a2S = m.Env.PyDict_SetItem(m, bK, a2Q, a2R)
	a = m.M
	if a2S < Ex {
		iL = Ex
		goto N
	}
	bL = m.Env.PyDict_New(m)
	a = m.M
	if bL == 0 {
		iL = Ex
		goto N
	}
	Up = 0
	Uq = m.G1
	a2T = *(*int32)(unsafe.Add(a, uint32(Uq)+uint32(_consts[93])))
	a2U = *(*int32)(unsafe.Add(a, uint32(Uq)+uint32(_consts[108])))
	a2V = m.Env.PyDict_SetItem(m, bL, a2T, a2U)
	a = m.M
	if a2V < Up {
		gc = Up
		goto F
	}
	Ur = 0
	Us = m.G1
	a2W = *(*int32)(unsafe.Add(a, uint32(Us)+uint32(_consts[103])))
	a2X = *(*int32)(unsafe.Add(a, uint32(Us)+uint32(_consts[138])))
	a2Y = m.Env.PyDict_SetItem(m, bL, a2W, a2X)
	a = m.M
	if a2Y < Ur {
		gc = Ur
		goto F
	}
	Ut = 0
	Uu = m.G1
	a2Z = *(*int32)(unsafe.Add(a, uint32(Uu)+uint32(_consts[104])))
	a20 = *(*int32)(unsafe.Add(a, uint32(Uu)+uint32(_consts[138])))
	a21 = m.Env.PyDict_SetItem(m, bL, a2Z, a20)
	a = m.M
	if a21 < Ut {
		gc = Ut
		goto F
	}
	Uv = 0
	Uw = m.G1
	a22 = *(*int32)(unsafe.Add(a, uint32(Uw)+uint32(_consts[105])))
	a23 = *(*int32)(unsafe.Add(a, uint32(Uw)+uint32(_consts[138])))
	a24 = m.Env.PyDict_SetItem(m, bL, a22, a23)
	a = m.M
	if a24 < Uv {
		gc = Uv
		goto F
	}
	Ux = 0
	Uy = m.G1
	a25 = *(*int32)(unsafe.Add(a, uint32(Uy)+uint32(_consts[106])))
	a26 = *(*int32)(unsafe.Add(a, uint32(Uy)+uint32(_consts[138])))
	a27 = m.Env.PyDict_SetItem(m, bL, a25, a26)
	a = m.M
	if a27 < Ux {
		gc = Ux
		goto F
	}
	Uz = 0
	UA = m.G1
	a28 = *(*int32)(unsafe.Add(a, uint32(UA)+uint32(_consts[107])))
	a29 = *(*int32)(unsafe.Add(a, uint32(UA)+uint32(_consts[138])))
	a3a = m.Env.PyDict_SetItem(m, bL, a28, a29)
	a = m.M
	if a3a < Uz {
		gc = Uz
		goto F
	}
	UB = 0
	UC = m.G1
	a3b = *(*int32)(unsafe.Add(a, uint32(UC)+uint32(_consts[135])))
	a3c = *(*int32)(unsafe.Add(a, uint32(UC)+uint32(_consts[108])))
	a3d = m.Env.PyDict_SetItem(m, bL, a3b, a3c)
	a = m.M
	if a3d < UB {
		gc = UB
		goto F
	}
	UD = 0
	UE = m.G1
	a3e = *(*int32)(unsafe.Add(a, uint32(UE)+uint32(_consts[96])))
	a3f = *(*int32)(unsafe.Add(a, uint32(UE)+uint32(_consts[139])))
	a3g = m.Env.PyDict_SetItem(m, bL, a3e, a3f)
	a = m.M
	if a3g < UD {
		gc = UD
		goto F
	}
	zD = 0
	td = m.G1
	a3h = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[140])))
	a3i = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[91])))
	a3j = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[1])))
	a3k = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[141])))
	eu = Fn8880(m, td+861472, zD, a3h, zD, a3i, a3j, a3k)
	a = m.M
	if eu == zD {
		gc = zD
		goto F
	}
	a3l = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eu)+68)) = bK
	UF = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < UF {
		goto vJ
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = UF + 1
vJ:
	*(*int32)(unsafe.Add(a, uint32(eu)+76)) = bL
	UG = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < UG {
		goto vK
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = UG + 1
vK:
	UH = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < UH {
		goto i5
	}
	UI = UH + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = UI
	if UI != 0 {
		goto i5
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
i5:
	UJ = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < UJ {
		goto i6
	}
	UK = UJ + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = UK
	if UK != 0 {
		goto i6
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
i6:
	UL = 0
	UM = m.G1
	a3m = *(*int32)(unsafe.Add(a, uint32(UM)+uint32(_consts[1])))
	a3n = *(*int32)(unsafe.Add(a, uint32(UM)+uint32(_consts[140])))
	a3o = m.Env.PyDict_SetItem(m, a3m, a3n, eu)
	a = m.M
	if !(UL <= a3o) {
		C2 = az
		C3 = UL
		C4 = 417
		C5 = eu
		goto aC
	}
	UN = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < UN {
		goto i7
	}
	UO = UN + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = UO
	if UO != 0 {
		goto i7
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
i7:
	zE = 0
	zF = 506
	a3p = m.G1
	a3q = *(*int32)(unsafe.Add(a, uint32(a3p)+uint32(_consts[41])))
	dl = Fn8875(m, a3q)
	a = m.M
	if dl == zE {
		a5 = az
		a6 = zF
		a7 = zE
		goto j
	}
	a3r = m.G1
	a3s = *(*int32)(unsafe.Add(a, uint32(a3r)+uint32(_consts[51])))
	gE = Fn8875(m, a3s)
	a = m.M
	if gE == 0 {
		CV = zF
		CW = dl
		CX = zE
		goto aD
	}
	a3t = m.G1
	UP = *(*int32)(unsafe.Add(a, uint32(a3t)+uint32(_consts[113])))
	a3u = *(*int32)(unsafe.Add(a, uint32(gE)+4))
	UQ = *(*int32)(unsafe.Add(a, uint32(a3u)+72))
	if UQ == 0 {
		goto vL
	}
	a3v = m.T0[UQ].(func(*base.Module, int32, int32) int32)(m, gE, UP)
	a = m.M
	nl = a3v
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
	a3w = m.Env.PyObject_GetAttr(m, gE, UP)
	a = m.M
	nl = a3w
	goto vM
vN:
	UR = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < UR {
		goto i8
	}
	US = UR + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = US
	if US != 0 {
		goto i8
	}
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
i8:
	UT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = UT
	a3x = m.G1
	a3y = *(*int32)(unsafe.Add(a, uint32(a3x)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3y
	nm = Fn8876(m, nl, b+68, -2147483647)
	a = m.M
	UU = *(*int32)(unsafe.Add(a, uint32(nl)))
	if 1073741823 < UU {
		goto i9
	}
	UV = UU + -1
	*(*int32)(unsafe.Add(a, uint32(nl))) = UV
	if UV != 0 {
		goto i9
	}
	m.Env.X_Py_Dealloc(m, nl)
	a = m.M
i9:
	if nm == 0 {
		CV = zF
		CW = dl
		CX = UT
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nm
	a3z = m.G25
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3z
	nn = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if nn == 0 {
		it = nm
		iu = dl
		iv = 0
		iw = 506
		goto Q
	}
	UW = *(*int32)(unsafe.Add(a, uint32(nm)))
	if 1073741823 < UW {
		goto ja
	}
	UX = UW + -1
	*(*int32)(unsafe.Add(a, uint32(nm))) = UX
	if UX != 0 {
		goto ja
	}
	m.Env.X_Py_Dealloc(m, nm)
	a = m.M
ja:
	no = Fn8882(m, dl, nn)
	a = m.M
	if no == 0 {
		Lr = 0
		Ls = dl
		Lt = nn
		Lu = 506
		goto bR
	}
	UY = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < UY {
		goto jb
	}
	UZ = UY + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = UZ
	if UZ != 0 {
		goto jb
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
jb:
	U0 = *(*int32)(unsafe.Add(a, uint32(nn)))
	if 1073741823 < U0 {
		goto jc
	}
	U1 = U0 + -1
	*(*int32)(unsafe.Add(a, uint32(nn))) = U1
	if U1 != 0 {
		goto jc
	}
	m.Env.X_Py_Dealloc(m, nn)
	a = m.M
jc:
	U2 = 0
	U3 = m.G1
	a3A = *(*int32)(unsafe.Add(a, uint32(U3)+uint32(_consts[1])))
	a3B = *(*int32)(unsafe.Add(a, uint32(U3)+uint32(_consts[142])))
	a3C = m.Env.PyDict_SetItem(m, a3A, a3B, no)
	a = m.M
	if !(U2 <= a3C) {
		it = no
		iu = 0
		iv = U2
		iw = 506
		goto Q
	}
	U4 = *(*int32)(unsafe.Add(a, uint32(no)))
	if 1073741823 < U4 {
		goto jd
	}
	U5 = U4 + -1
	*(*int32)(unsafe.Add(a, uint32(no))) = U5
	if U5 != 0 {
		goto jd
	}
	m.Env.X_Py_Dealloc(m, no)
	a = m.M
jd:
	a3D = m.G1
	a3E = *(*int32)(unsafe.Add(a, uint32(a3D)+uint32(_consts[41])))
	ev = Fn8875(m, a3E)
	a = m.M
	if ev == 0 {
		U6 = 0
		at = U6
		au = az
		av = U6
		aw = 537
		goto e
	}
	a3F = m.G1
	a3G = *(*int32)(unsafe.Add(a, uint32(a3F)+uint32(_consts[51])))
	gF = Fn8875(m, a3G)
	a = m.M
	if gF == 0 {
		U7 = 0
		it = ev
		iu = U7
		iv = U7
		iw = 537
		goto Q
	}
	a3H = m.G1
	U8 = *(*int32)(unsafe.Add(a, uint32(a3H)+uint32(_consts[116])))
	a3I = *(*int32)(unsafe.Add(a, uint32(gF)+4))
	U9 = *(*int32)(unsafe.Add(a, uint32(a3I)+72))
	if U9 == 0 {
		goto vO
	}
	a3J = m.T0[U9].(func(*base.Module, int32, int32) int32)(m, gF, U8)
	a = m.M
	np = a3J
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
	a3K = m.Env.PyObject_GetAttr(m, gF, U8)
	a = m.M
	np = a3K
	goto vP
vQ:
	Va = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < Va {
		goto je
	}
	Vb = Va + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = Vb
	if Vb != 0 {
		goto je
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
je:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	a3L = m.G1
	a3M = *(*int32)(unsafe.Add(a, uint32(a3L)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3M
	nq = Fn8876(m, np, b+68, -2147483647)
	a = m.M
	Vc = *(*int32)(unsafe.Add(a, uint32(np)))
	if 1073741823 < Vc {
		goto jf
	}
	Vd = Vc + -1
	*(*int32)(unsafe.Add(a, uint32(np))) = Vd
	if Vd != 0 {
		goto jf
	}
	m.Env.X_Py_Dealloc(m, np)
	a = m.M
jf:
	if nq == 0 {
		aRx = 0
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nq
	a3N = m.G25
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3N
	nr = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if nr == 0 {
		aRx = nq
		goto e4
	}
	Ve = *(*int32)(unsafe.Add(a, uint32(nq)))
	if 1073741823 < Ve {
		goto jg
	}
	Vf = Ve + -1
	*(*int32)(unsafe.Add(a, uint32(nq))) = Vf
	if Vf != 0 {
		goto jg
	}
	m.Env.X_Py_Dealloc(m, nq)
	a = m.M
jg:
	ns = Fn8882(m, ev, nr)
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
	Vg = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < Vg {
		goto jh
	}
	Vh = Vg + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = Vh
	if Vh != 0 {
		goto jh
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
jh:
	Vi = *(*int32)(unsafe.Add(a, uint32(nr)))
	if 1073741823 < Vi {
		goto ji
	}
	Vj = Vi + -1
	*(*int32)(unsafe.Add(a, uint32(nr))) = Vj
	if Vj != 0 {
		goto ji
	}
	m.Env.X_Py_Dealloc(m, nr)
	a = m.M
ji:
	Vk = 0
	Vl = m.G1
	a3O = *(*int32)(unsafe.Add(a, uint32(Vl)+uint32(_consts[1])))
	a3P = *(*int32)(unsafe.Add(a, uint32(Vl)+uint32(_consts[143])))
	a3Q = m.Env.PyDict_SetItem(m, a3O, a3P, ns)
	a = m.M
	if !(Vk <= a3Q) {
		bV = Vk
		bW = ns
		bX = 537
		goto n
	}
	Vm = *(*int32)(unsafe.Add(a, uint32(ns)))
	if 1073741823 < Vm {
		goto jj
	}
	Vn = Vm + -1
	*(*int32)(unsafe.Add(a, uint32(ns))) = Vn
	if Vn != 0 {
		goto jj
	}
	m.Env.X_Py_Dealloc(m, ns)
	a = m.M
jj:
	a3R = m.G1
	a3S = *(*int32)(unsafe.Add(a, uint32(a3R)+uint32(_consts[41])))
	ew = Fn8875(m, a3S)
	a = m.M
	if ew == 0 {
		Vo = 0
		at = Vo
		au = az
		av = Vo
		aw = 568
		goto e
	}
	Ey = 0
	a3T = m.G1
	a3U = *(*int32)(unsafe.Add(a, uint32(a3T)+uint32(_consts[51])))
	gG = Fn8875(m, a3U)
	a = m.M
	if gG == Ey {
		aRw = Ey
		goto e5
	}
	a3V = m.G1
	Vp = *(*int32)(unsafe.Add(a, uint32(a3V)+uint32(_consts[128])))
	a3W = *(*int32)(unsafe.Add(a, uint32(gG)+4))
	Vq = *(*int32)(unsafe.Add(a, uint32(a3W)+72))
	if Vq == 0 {
		goto vR
	}
	a3X = m.T0[Vq].(func(*base.Module, int32, int32) int32)(m, gG, Vp)
	a = m.M
	nu = a3X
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
	a3Y = m.Env.PyObject_GetAttr(m, gG, Vp)
	a = m.M
	nu = a3Y
	goto vS
vT:
	Vr = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < Vr {
		goto jk
	}
	Vs = Vr + -1
	*(*int32)(unsafe.Add(a, uint32(gG))) = Vs
	if Vs != 0 {
		goto jk
	}
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
jk:
	Ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ez
	a3Z = m.G1
	a30 = *(*int32)(unsafe.Add(a, uint32(a3Z)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a30
	nv = Fn8876(m, nu, b+68, -2147483647)
	a = m.M
	Vt = *(*int32)(unsafe.Add(a, uint32(nu)))
	if 1073741823 < Vt {
		goto jl
	}
	Vu = Vt + -1
	*(*int32)(unsafe.Add(a, uint32(nu))) = Vu
	if Vu != 0 {
		goto jl
	}
	m.Env.X_Py_Dealloc(m, nu)
	a = m.M
jl:
	if nv == 0 {
		aRw = Ez
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nv
	a31 = m.G25
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a31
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
	Vv = *(*int32)(unsafe.Add(a, uint32(nv)))
	if 1073741823 < Vv {
		goto jm
	}
	Vw = Vv + -1
	*(*int32)(unsafe.Add(a, uint32(nv))) = Vw
	if Vw != 0 {
		goto jm
	}
	m.Env.X_Py_Dealloc(m, nv)
	a = m.M
jm:
	nx = Fn8882(m, ew, nw)
	a = m.M
	if nx == 0 {
		Da = 0
		Db = nw
		Dc = ew
		Dd = 568
		goto aA
	}
	Vx = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < Vx {
		goto jn
	}
	Vy = Vx + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = Vy
	if Vy != 0 {
		goto jn
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
jn:
	Vz = *(*int32)(unsafe.Add(a, uint32(nw)))
	if 1073741823 < Vz {
		goto jo
	}
	VA = Vz + -1
	*(*int32)(unsafe.Add(a, uint32(nw))) = VA
	if VA != 0 {
		goto jo
	}
	m.Env.X_Py_Dealloc(m, nw)
	a = m.M
jo:
	VB = 0
	VC = m.G1
	a32 = *(*int32)(unsafe.Add(a, uint32(VC)+uint32(_consts[1])))
	a33 = *(*int32)(unsafe.Add(a, uint32(VC)+uint32(_consts[144])))
	a34 = m.Env.PyDict_SetItem(m, a32, a33, nx)
	a = m.M
	if !(VB <= a34) {
		sD = az
		sE = VB
		sF = 568
		sG = nx
		goto X
	}
	VD = *(*int32)(unsafe.Add(a, uint32(nx)))
	if 1073741823 < VD {
		goto jp
	}
	VE = VD + -1
	*(*int32)(unsafe.Add(a, uint32(nx))) = VE
	if VE != 0 {
		goto jp
	}
	m.Env.X_Py_Dealloc(m, nx)
	a = m.M
jp:
	EA = 0
	VF = 599
	a35 = m.G1
	a36 = *(*int32)(unsafe.Add(a, uint32(a35)+uint32(_consts[41])))
	dm = Fn8875(m, a36)
	a = m.M
	if dm == EA {
		a5 = az
		a6 = VF
		a7 = EA
		goto j
	}
	a37 = m.G1
	a38 = *(*int32)(unsafe.Add(a, uint32(a37)+uint32(_consts[51])))
	gH = Fn8875(m, a38)
	a = m.M
	if gH == 0 {
		LQ = az
		LR = VF
		LS = EA
		LT = dm
		goto bM
	}
	a39 = m.G1
	VG = *(*int32)(unsafe.Add(a, uint32(a39)+uint32(_consts[130])))
	a4a = *(*int32)(unsafe.Add(a, uint32(gH)+4))
	VH = *(*int32)(unsafe.Add(a, uint32(a4a)+72))
	if VH == 0 {
		goto vU
	}
	a4b = m.T0[VH].(func(*base.Module, int32, int32) int32)(m, gH, VG)
	a = m.M
	ny = a4b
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
	a4c = m.Env.PyObject_GetAttr(m, gH, VG)
	a = m.M
	ny = a4c
	goto vV
vW:
	VI = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < VI {
		goto jq
	}
	VJ = VI + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = VJ
	if VJ != 0 {
		goto jq
	}
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
jq:
	VK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = VK
	a4d = m.G1
	a4e = *(*int32)(unsafe.Add(a, uint32(a4d)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4e
	nz = Fn8876(m, ny, b+68, -2147483647)
	a = m.M
	VL = *(*int32)(unsafe.Add(a, uint32(ny)))
	if 1073741823 < VL {
		goto jr
	}
	VM = VL + -1
	*(*int32)(unsafe.Add(a, uint32(ny))) = VM
	if VM != 0 {
		goto jr
	}
	m.Env.X_Py_Dealloc(m, ny)
	a = m.M
jr:
	if nz == 0 {
		sD = az
		sE = VK
		sF = 599
		sG = dm
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nz
	a4f = m.G25
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4f
	nA = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if nA == 0 {
		aSp = nz
		aSq = 599
		aSr = dm
		goto eQ
	}
	VN = *(*int32)(unsafe.Add(a, uint32(nz)))
	if 1073741823 < VN {
		goto js
	}
	VO = VN + -1
	*(*int32)(unsafe.Add(a, uint32(nz))) = VO
	if VO != 0 {
		goto js
	}
	m.Env.X_Py_Dealloc(m, nz)
	a = m.M
js:
	nB = Fn8882(m, dm, nA)
	a = m.M
	if nB == 0 {
		LK = az
		LL = 0
		LM = 599
		LN = nA
		LO = dm
		goto bN
	}
	VP = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < VP {
		goto jt
	}
	VQ = VP + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = VQ
	if VQ != 0 {
		goto jt
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
jt:
	VR = *(*int32)(unsafe.Add(a, uint32(nA)))
	if 1073741823 < VR {
		goto ju
	}
	VS = VR + -1
	*(*int32)(unsafe.Add(a, uint32(nA))) = VS
	if VS != 0 {
		goto ju
	}
	m.Env.X_Py_Dealloc(m, nA)
	a = m.M
ju:
	VT = 0
	VU = m.G1
	a4g = *(*int32)(unsafe.Add(a, uint32(VU)+uint32(_consts[1])))
	a4h = *(*int32)(unsafe.Add(a, uint32(VU)+uint32(_consts[145])))
	a4i = m.Env.PyDict_SetItem(m, a4g, a4h, nB)
	a = m.M
	if !(VT <= a4i) {
		cE = VT
		cF = nB
		cG = 599
		goto v
	}
	VV = *(*int32)(unsafe.Add(a, uint32(nB)))
	if 1073741823 < VV {
		goto jv
	}
	VW = VV + -1
	*(*int32)(unsafe.Add(a, uint32(nB))) = VW
	if VW != 0 {
		goto jv
	}
	m.Env.X_Py_Dealloc(m, nB)
	a = m.M
jv:
	a4j = m.G1
	a4k = *(*int32)(unsafe.Add(a, uint32(a4j)+uint32(_consts[41])))
	ex = Fn8875(m, a4k)
	a = m.M
	if ex == 0 {
		VX = 0
		at = VX
		au = az
		av = VX
		aw = 630
		goto e
	}
	zH = 630
	a4l = m.G1
	a4m = *(*int32)(unsafe.Add(a, uint32(a4l)+uint32(_consts[90])))
	tg = Fn8875(m, a4m)
	a = m.M
	if tg == 0 {
		cE = 0
		cF = ex
		cG = zH
		goto v
	}
	a4n = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4n
	zI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = zI
	nC = Fn8876(m, tg, b+68, -2147483647)
	a = m.M
	VY = *(*int32)(unsafe.Add(a, uint32(tg)))
	if 1073741823 < VY {
		goto jw
	}
	VZ = VY + -1
	*(*int32)(unsafe.Add(a, uint32(tg))) = VZ
	if VZ != 0 {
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
	a4o = m.G25
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4o
	nD = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if nD == 0 {
		Lx = 0
		Ly = ex
		Lz = zI
		LA = zH
		LB = nC
		goto bP
	}
	V0 = *(*int32)(unsafe.Add(a, uint32(nC)))
	if 1073741823 < V0 {
		goto jx
	}
	V1 = V0 + -1
	*(*int32)(unsafe.Add(a, uint32(nC))) = V1
	if V1 != 0 {
		goto jx
	}
	m.Env.X_Py_Dealloc(m, nC)
	a = m.M
jx:
	nE = Fn8882(m, ex, nD)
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
	V2 = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < V2 {
		goto jy
	}
	V3 = V2 + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = V3
	if V3 != 0 {
		goto jy
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
jy:
	V4 = *(*int32)(unsafe.Add(a, uint32(nD)))
	if 1073741823 < V4 {
		goto jz
	}
	V5 = V4 + -1
	*(*int32)(unsafe.Add(a, uint32(nD))) = V5
	if V5 != 0 {
		goto jz
	}
	m.Env.X_Py_Dealloc(m, nD)
	a = m.M
jz:
	V6 = 0
	V7 = m.G1
	a4p = *(*int32)(unsafe.Add(a, uint32(V7)+uint32(_consts[1])))
	a4q = *(*int32)(unsafe.Add(a, uint32(V7)+uint32(_consts[146])))
	a4r = m.Env.PyDict_SetItem(m, a4p, a4q, nE)
	a = m.M
	if !(V6 <= a4r) {
		C2 = az
		C3 = V6
		C4 = 630
		C5 = nE
		goto aC
	}
	V8 = *(*int32)(unsafe.Add(a, uint32(nE)))
	if 1073741823 < V8 {
		goto jA
	}
	V9 = V8 + -1
	*(*int32)(unsafe.Add(a, uint32(nE))) = V9
	if V9 != 0 {
		goto jA
	}
	m.Env.X_Py_Dealloc(m, nE)
	a = m.M
jA:
	EB = 0
	EC = 650
	a4s = m.G1
	a4t = *(*int32)(unsafe.Add(a, uint32(a4s)+uint32(_consts[41])))
	ey = Fn8875(m, a4t)
	a = m.M
	if ey == EB {
		a5 = az
		a6 = EC
		a7 = EB
		goto j
	}
	a4u = m.G1
	a4v = *(*int32)(unsafe.Add(a, uint32(a4u)+uint32(_consts[133])))
	th = Fn8875(m, a4v)
	a = m.M
	if th == 0 {
		CV = EC
		CW = ey
		CX = EB
		goto aD
	}
	a4w = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4w
	Wa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Wa
	nG = Fn8876(m, th, b+68, -2147483647)
	a = m.M
	Wb = *(*int32)(unsafe.Add(a, uint32(th)))
	if 1073741823 < Wb {
		goto jB
	}
	Wc = Wb + -1
	*(*int32)(unsafe.Add(a, uint32(th))) = Wc
	if Wc != 0 {
		goto jB
	}
	m.Env.X_Py_Dealloc(m, th)
	a = m.M
jB:
	if nG == 0 {
		CV = EC
		CW = ey
		CX = Wa
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nG
	a4x = m.G25
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4x
	nH = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if nH == 0 {
		Lr = 0
		Ls = ey
		Lt = nG
		Lu = 650
		goto bR
	}
	Wd = *(*int32)(unsafe.Add(a, uint32(nG)))
	if 1073741823 < Wd {
		goto jC
	}
	We = Wd + -1
	*(*int32)(unsafe.Add(a, uint32(nG))) = We
	if We != 0 {
		goto jC
	}
	m.Env.X_Py_Dealloc(m, nG)
	a = m.M
jC:
	nI = Fn8882(m, ey, nH)
	a = m.M
	if nI == 0 {
		LK = az
		LL = 0
		LM = 650
		LN = ey
		LO = nH
		goto bN
	}
	Wf = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < Wf {
		goto jD
	}
	Wg = Wf + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = Wg
	if Wg != 0 {
		goto jD
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
jD:
	Wh = *(*int32)(unsafe.Add(a, uint32(nH)))
	if 1073741823 < Wh {
		goto jE
	}
	Wi = Wh + -1
	*(*int32)(unsafe.Add(a, uint32(nH))) = Wi
	if Wi != 0 {
		goto jE
	}
	m.Env.X_Py_Dealloc(m, nH)
	a = m.M
jE:
	Wj = 0
	Wk = m.G1
	a4y = *(*int32)(unsafe.Add(a, uint32(Wk)+uint32(_consts[1])))
	a4z = *(*int32)(unsafe.Add(a, uint32(Wk)+uint32(_consts[147])))
	a4A = m.Env.PyDict_SetItem(m, a4y, a4z, nI)
	a = m.M
	if !(Wj <= a4A) {
		bV = Wj
		bW = nI
		bX = 650
		goto n
	}
	Wl = *(*int32)(unsafe.Add(a, uint32(nI)))
	if 1073741823 < Wl {
		goto jF
	}
	Wm = Wl + -1
	*(*int32)(unsafe.Add(a, uint32(nI))) = Wm
	if Wm != 0 {
		goto jF
	}
	m.Env.X_Py_Dealloc(m, nI)
	a = m.M
jF:
	cH = m.Env.PyDict_New(m)
	a = m.M
	if cH == 0 {
		Wn = 0
		at = Wn
		au = az
		av = Wn
		aw = 669
		goto e
	}
	Wo = 0
	a4B = m.G1
	a4C = *(*int32)(unsafe.Add(a, uint32(a4B)+uint32(_consts[119])))
	a4D = m.G5
	a4E = m.Env.PyDict_SetItem(m, cH, a4C, a4D)
	a = m.M
	if a4E < Wo {
		CU = Wo
		goto aE
	}
	Wp = 0
	a4F = m.G1
	a4G = *(*int32)(unsafe.Add(a, uint32(a4F)+uint32(_consts[121])))
	a4H = m.G5
	a4I = m.Env.PyDict_SetItem(m, cH, a4G, a4H)
	a = m.M
	if a4I < Wp {
		CU = Wp
		goto aE
	}
	ED = 0
	a4J = m.G1
	a4K = *(*int32)(unsafe.Add(a, uint32(a4J)+uint32(_consts[93])))
	a4L = m.G5
	a4M = m.Env.PyDict_SetItem(m, cH, a4K, a4L)
	a = m.M
	if a4M < ED {
		CU = ED
		goto aE
	}
	ct = m.Env.PyDict_New(m)
	a = m.M
	if ct == 0 {
		CU = ED
		goto aE
	}
	Wq = 0
	Wr = m.G1
	a4N = *(*int32)(unsafe.Add(a, uint32(Wr)+uint32(_consts[119])))
	a4O = *(*int32)(unsafe.Add(a, uint32(Wr)+uint32(_consts[109])))
	a4P = m.Env.PyDict_SetItem(m, ct, a4N, a4O)
	a = m.M
	if a4P < Wq {
		CS = Wq
		goto aF
	}
	Ws = 0
	Wt = m.G1
	a4Q = *(*int32)(unsafe.Add(a, uint32(Wt)+uint32(_consts[121])))
	a4R = *(*int32)(unsafe.Add(a, uint32(Wt)+uint32(_consts[109])))
	a4S = m.Env.PyDict_SetItem(m, ct, a4Q, a4R)
	a = m.M
	if a4S < Ws {
		CS = Ws
		goto aF
	}
	Wu = 0
	Wv = m.G1
	a4T = *(*int32)(unsafe.Add(a, uint32(Wv)+uint32(_consts[93])))
	a4U = *(*int32)(unsafe.Add(a, uint32(Wv)+uint32(_consts[108])))
	a4V = m.Env.PyDict_SetItem(m, ct, a4T, a4U)
	a = m.M
	if a4V < Wu {
		CS = Wu
		goto aF
	}
	Ww = 0
	Wx = m.G1
	a4W = *(*int32)(unsafe.Add(a, uint32(Wx)+uint32(_consts[96])))
	a4X = *(*int32)(unsafe.Add(a, uint32(Wx)+uint32(_consts[148])))
	a4Y = m.Env.PyDict_SetItem(m, ct, a4W, a4X)
	a = m.M
	if a4Y < Ww {
		CS = Ww
		goto aF
	}
	ti = m.G1
	Wy = 0
	a4Z = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[149])))
	a40 = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[91])))
	a41 = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[1])))
	a42 = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[150])))
	ez = Fn8880(m, ti+861488, Wy, a4Z, Wy, a40, a41, a42)
	a = m.M
	if ez == 0 {
		aRn = 0
		aRo = 669
		goto e7
	}
	a43 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ez)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ez)+68)) = cH
	Wz = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < Wz {
		goto vX
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = Wz + 1
vX:
	*(*int32)(unsafe.Add(a, uint32(ez)+76)) = ct
	WA = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < WA {
		goto vY
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = WA + 1
vY:
	WB = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < WB {
		goto jG
	}
	WC = WB + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = WC
	if WC != 0 {
		goto jG
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
jG:
	WD = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < WD {
		goto jH
	}
	WE = WD + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = WE
	if WE != 0 {
		goto jH
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
jH:
	WF = 0
	WG = m.G1
	a44 = *(*int32)(unsafe.Add(a, uint32(WG)+uint32(_consts[1])))
	a45 = *(*int32)(unsafe.Add(a, uint32(WG)+uint32(_consts[149])))
	a46 = m.Env.PyDict_SetItem(m, a44, a45, ez)
	a = m.M
	if !(WF <= a46) {
		C2 = az
		C3 = WF
		C4 = 669
		C5 = ez
		goto aC
	}
	WH = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < WH {
		goto jI
	}
	WI = WH + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = WI
	if WI != 0 {
		goto jI
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
jI:
	tj = 0
	zJ = 692
	a47 = m.G1
	a48 = *(*int32)(unsafe.Add(a, uint32(a47)+uint32(_consts[41])))
	eA = Fn8875(m, a48)
	a = m.M
	if eA == tj {
		a5 = az
		a6 = zJ
		a7 = tj
		goto j
	}
	a49 = m.G1
	a5a = *(*int32)(unsafe.Add(a, uint32(a49)+uint32(_consts[90])))
	tk = Fn8875(m, a5a)
	a = m.M
	if tk == 0 {
		el = az
		em = zJ
		en = tj
		eo = eA
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	nJ = Fn8876(m, tk, b+68, -2147483648)
	a = m.M
	WJ = *(*int32)(unsafe.Add(a, uint32(tk)))
	if 1073741823 < WJ {
		goto jJ
	}
	WK = WJ + -1
	*(*int32)(unsafe.Add(a, uint32(tk))) = WK
	if WK != 0 {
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
	a5b = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5b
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
	WL = *(*int32)(unsafe.Add(a, uint32(nJ)))
	if 1073741823 < WL {
		goto jK
	}
	WM = WL + -1
	*(*int32)(unsafe.Add(a, uint32(nJ))) = WM
	if WM != 0 {
		goto jK
	}
	m.Env.X_Py_Dealloc(m, nJ)
	a = m.M
jK:
	nL = Fn8882(m, eA, nK)
	a = m.M
	if nL == 0 {
		LE = 0
		LF = nK
		LG = 692
		LH = eA
		goto bO
	}
	WN = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < WN {
		goto jL
	}
	WO = WN + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = WO
	if WO != 0 {
		goto jL
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
jL:
	WP = *(*int32)(unsafe.Add(a, uint32(nK)))
	if 1073741823 < WP {
		goto jM
	}
	WQ = WP + -1
	*(*int32)(unsafe.Add(a, uint32(nK))) = WQ
	if WQ != 0 {
		goto jM
	}
	m.Env.X_Py_Dealloc(m, nK)
	a = m.M
jM:
	WR = 0
	WS = m.G1
	a5c = *(*int32)(unsafe.Add(a, uint32(WS)+uint32(_consts[1])))
	a5d = *(*int32)(unsafe.Add(a, uint32(WS)+uint32(_consts[151])))
	a5e = m.Env.PyDict_SetItem(m, a5c, a5d, nL)
	a = m.M
	if !(WR <= a5e) {
		sD = az
		sE = WR
		sF = 692
		sG = nL
		goto X
	}
	WT = *(*int32)(unsafe.Add(a, uint32(nL)))
	if 1073741823 < WT {
		goto jN
	}
	WU = WT + -1
	*(*int32)(unsafe.Add(a, uint32(nL))) = WU
	if WU != 0 {
		goto jN
	}
	m.Env.X_Py_Dealloc(m, nL)
	a = m.M
jN:
	EE = 0
	WV = 700
	a5f = m.G1
	a5g = *(*int32)(unsafe.Add(a, uint32(a5f)+uint32(_consts[51])))
	gI = Fn8875(m, a5g)
	a = m.M
	if gI == EE {
		a5 = az
		a6 = WV
		a7 = EE
		goto j
	}
	a5h = m.G1
	WW = *(*int32)(unsafe.Add(a, uint32(a5h)+uint32(_consts[152])))
	a5i = *(*int32)(unsafe.Add(a, uint32(gI)+4))
	WX = *(*int32)(unsafe.Add(a, uint32(a5i)+72))
	if WX == 0 {
		goto vZ
	}
	a5j = m.T0[WX].(func(*base.Module, int32, int32) int32)(m, gI, WW)
	a = m.M
	i0 = a5j
v0:
	if i0 != 0 {
		goto v1
	}
	tl = 0
	p = tl
	n = b
	w = az
	q = tl
	x = WV
	r = tl
	s = tl
	t = tl
	u = EE
	v = gI
	goto b
vZ:
	a5k = m.Env.PyObject_GetAttr(m, gI, WW)
	a = m.M
	i0 = a5k
	goto v0
v1:
	WY = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < WY {
		goto jO
	}
	WZ = WY + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = WZ
	if WZ != 0 {
		goto jO
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
jO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i0
	W0 = 0
	bm = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if bm == 0 {
		sy = 0
		sz = i0
		sA = W0
		sB = 700
		goto Y
	}
	W1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < W1 {
		goto jP
	}
	W2 = W1 + -1
	*(*int32)(unsafe.Add(a, uint32(i0))) = W2
	if W2 != 0 {
		goto jP
	}
	m.Env.X_Py_Dealloc(m, i0)
	a = m.M
jP:
	W3 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < W3 {
		goto v2
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = W3 + 1
v2:
	ap = Fn8877(m, bm)
	a = m.M
	if ap == 0 {
		zL = 0
		aV = zL
		aW = zL
		aX = bm
		aY = W0
		aZ = 700
		a0 = bm
		a1 = zL
		a2 = zL
		goto i
	}
	W4 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < W4 {
		goto jQ
	}
	W5 = W4 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = W5
	if W5 != 0 {
		goto jQ
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
jQ:
	O = 1
	ax = Fn8878(m, ap)
	a = m.M
	if ax == 0 {
		EF = 0
		aRf = EF
		aRg = O
		aRh = EF
		aRi = 700
		aRj = EF
		aRk = bm
		aRl = ap
		goto e8
	}
	EG = m.G1
	W6 = *(*int32)(unsafe.Add(a, uint32(EG)+uint32(_consts[153])))
	a5l = *(*int32)(unsafe.Add(a, uint32(EG)+uint32(_consts[91])))
	a5m = *(*int32)(unsafe.Add(a, uint32(EG)+uint32(_consts[154])))
	B = Fn8879(m, ax, ap, W6, W6, a5l, a5m)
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
	W7 = 0
	a5n = m.G1
	a5o = m.Env.PyDict_SetItemString(m, B, a5n+95045, bm)
	a = m.M
	if !(W7 <= a5o) {
		zN = 0
		D = zN
		E = zN
		A = ax
		F = W7
		G = B
		H = 700
		I = bm
		J = zN
		K = zN
		L = ap
		goto c
	}
v3:
	W8 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < W8 {
		goto jR
	}
	W9 = W8 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = W9
	if W9 != 0 {
		goto jR
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
jR:
	bY = m.Env.PyDict_New(m)
	a = m.M
	if bY == 0 {
		Xa = 0
		cg = Xa
		ch = ax
		ci = B
		cj = 700
		ck = Xa
		cl = ap
		goto p
	}
	Xb = 0
	Xc = m.G1
	a5p = *(*int32)(unsafe.Add(a, uint32(Xc)+uint32(_consts[117])))
	a5q = *(*int32)(unsafe.Add(a, uint32(Xc)+uint32(_consts[108])))
	a5r = m.Env.PyDict_SetItem(m, bY, a5p, a5q)
	a = m.M
	if a5r < Xb {
		gb = Xb
		goto G
	}
	Xd = 0
	Xe = m.G1
	a5s = *(*int32)(unsafe.Add(a, uint32(Xe)+uint32(_consts[155])))
	a5t = *(*int32)(unsafe.Add(a, uint32(Xe)+uint32(_consts[108])))
	a5u = m.Env.PyDict_SetItem(m, bY, a5s, a5t)
	a = m.M
	if a5u < Xd {
		gb = Xd
		goto G
	}
	Xf = 0
	Xg = m.G1
	a5v = *(*int32)(unsafe.Add(a, uint32(Xg)+uint32(_consts[156])))
	a5w = *(*int32)(unsafe.Add(a, uint32(Xg)+uint32(_consts[108])))
	a5x = m.Env.PyDict_SetItem(m, bY, a5v, a5w)
	a = m.M
	if a5x < Xf {
		gb = Xf
		goto G
	}
	Xh = 0
	Xi = m.G1
	a5y = *(*int32)(unsafe.Add(a, uint32(Xi)+uint32(_consts[93])))
	a5z = *(*int32)(unsafe.Add(a, uint32(Xi)+uint32(_consts[108])))
	a5A = m.Env.PyDict_SetItem(m, bY, a5y, a5z)
	a = m.M
	if a5A < Xh {
		gb = Xh
		goto G
	}
	Xj = 0
	Xk = m.G1
	a5B = *(*int32)(unsafe.Add(a, uint32(Xk)+uint32(_consts[119])))
	a5C = *(*int32)(unsafe.Add(a, uint32(Xk)+uint32(_consts[109])))
	a5D = m.Env.PyDict_SetItem(m, bY, a5B, a5C)
	a = m.M
	if a5D < Xj {
		gb = Xj
		goto G
	}
	Xl = 0
	Xm = m.G1
	a5E = *(*int32)(unsafe.Add(a, uint32(Xm)+uint32(_consts[121])))
	a5F = *(*int32)(unsafe.Add(a, uint32(Xm)+uint32(_consts[109])))
	a5G = m.Env.PyDict_SetItem(m, bY, a5E, a5F)
	a = m.M
	if a5G < Xl {
		gb = Xl
		goto G
	}
	Xn = 0
	Xo = m.G1
	a5H = *(*int32)(unsafe.Add(a, uint32(Xo)+uint32(_consts[157])))
	a5I = *(*int32)(unsafe.Add(a, uint32(Xo)+uint32(_consts[158])))
	a5J = m.Env.PyDict_SetItem(m, bY, a5H, a5I)
	a = m.M
	if a5J < Xn {
		gb = Xn
		goto G
	}
	Xp = 0
	Xq = m.G1
	a5K = *(*int32)(unsafe.Add(a, uint32(Xq)+uint32(_consts[159])))
	a5L = *(*int32)(unsafe.Add(a, uint32(Xq)+uint32(_consts[108])))
	a5M = m.Env.PyDict_SetItem(m, bY, a5K, a5L)
	a = m.M
	if a5M < Xp {
		gb = Xp
		goto G
	}
	a5N = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a5O = m.G9
	a5P = m.G1
	Xr = *(*int32)(unsafe.Add(a, uint32(a5P)+uint32(_consts[95])))
	if a5N != a5O {
		goto v4
	}
	a5Q = m.Env.PyDict_SetItem(m, B, Xr, bY)
	a = m.M
	Xs = a5Q
v5:
	Xt = 0
	if Xs < Xt {
		gb = Xt
		goto G
	}
	Xu = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < Xu {
		goto jS
	}
	Xv = Xu + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = Xv
	if Xv != 0 {
		goto jS
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
jS:
	a5S = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a5T = m.G9
	a5U = m.G1
	Xw = *(*int32)(unsafe.Add(a, uint32(a5U)+uint32(_consts[117])))
	if a5S != a5T {
		goto v6
	}
	a5V = m.G5
	a5W = m.Env.PyDict_SetItem(m, B, Xw, a5V)
	a = m.M
	Xx = a5W
v7:
	Xy = 0
	if Xy <= Xx {
		goto v8
	}
	cg = Xy
	ch = ax
	ci = B
	cj = 727
	ck = 0
	cl = ap
	goto p
v4:
	a5R = m.Env.PyObject_SetItem(m, B, Xr, bY)
	a = m.M
	Xs = a5R
	goto v5
v6:
	a5X = m.G5
	a5Y = m.Env.PyObject_SetItem(m, B, Xw, a5X)
	a = m.M
	Xx = a5Y
	goto v7
v8:
	a5Z = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a50 = m.G9
	a51 = m.G1
	Xz = *(*int32)(unsafe.Add(a, uint32(a51)+uint32(_consts[155])))
	if a5Z != a50 {
		goto v9
	}
	a52 = m.G5
	a53 = m.Env.PyDict_SetItem(m, B, Xz, a52)
	a = m.M
	XA = a53
wa:
	XB = 0
	if XB <= XA {
		goto wb
	}
	cg = XB
	ch = ax
	ci = B
	cj = 728
	ck = 0
	cl = ap
	goto p
v9:
	a54 = m.G5
	a55 = m.Env.PyObject_SetItem(m, B, Xz, a54)
	a = m.M
	XA = a55
	goto wa
wb:
	a56 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a57 = m.G9
	a58 = m.G1
	XC = *(*int32)(unsafe.Add(a, uint32(a58)+uint32(_consts[156])))
	if a56 != a57 {
		goto wc
	}
	a59 = m.G5
	a6a = m.Env.PyDict_SetItem(m, B, XC, a59)
	a = m.M
	XD = a6a
wd:
	XE = 0
	if XE <= XD {
		goto we
	}
	cg = XE
	ch = ax
	ci = B
	cj = 729
	ck = 0
	cl = ap
	goto p
wc:
	a6b = m.G5
	a6c = m.Env.PyObject_SetItem(m, B, XC, a6b)
	a = m.M
	XD = a6c
	goto wd
we:
	a6d = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a6e = m.G9
	a6f = m.G1
	XF = *(*int32)(unsafe.Add(a, uint32(a6f)+uint32(_consts[93])))
	if a6d != a6e {
		goto wf
	}
	a6g = m.G5
	a6h = m.Env.PyDict_SetItem(m, B, XF, a6g)
	a = m.M
	XG = a6h
wg:
	XH = 0
	if XH <= XG {
		goto wh
	}
	cg = XH
	ch = ax
	ci = B
	cj = 730
	ck = 0
	cl = ap
	goto p
wf:
	a6i = m.G5
	a6j = m.Env.PyObject_SetItem(m, B, XF, a6i)
	a = m.M
	XG = a6j
	goto wg
wh:
	a6k = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a6l = m.G9
	a6m = m.G1
	XI = *(*int32)(unsafe.Add(a, uint32(a6m)+uint32(_consts[119])))
	if a6k != a6l {
		goto wi
	}
	a6n = m.G5
	a6o = m.Env.PyDict_SetItem(m, B, XI, a6n)
	a = m.M
	XJ = a6o
wj:
	XK = 0
	if XK <= XJ {
		goto wk
	}
	cg = XK
	ch = ax
	ci = B
	cj = 731
	ck = 0
	cl = ap
	goto p
wi:
	a6p = m.G5
	a6q = m.Env.PyObject_SetItem(m, B, XI, a6p)
	a = m.M
	XJ = a6q
	goto wj
wk:
	a6r = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a6s = m.G9
	a6t = m.G1
	XL = *(*int32)(unsafe.Add(a, uint32(a6t)+uint32(_consts[121])))
	if a6r != a6s {
		goto wl
	}
	a6u = m.G5
	a6v = m.Env.PyDict_SetItem(m, B, XL, a6u)
	a = m.M
	XM = a6v
wm:
	XN = 0
	if XN <= XM {
		goto wn
	}
	cg = XN
	ch = ax
	ci = B
	cj = 732
	ck = 0
	cl = ap
	goto p
wl:
	a6w = m.G5
	a6x = m.Env.PyObject_SetItem(m, B, XL, a6w)
	a = m.M
	XM = a6x
	goto wm
wn:
	a6y = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a6z = m.G9
	a6A = m.G1
	XO = *(*int32)(unsafe.Add(a, uint32(a6A)+uint32(_consts[157])))
	if a6y != a6z {
		goto wo
	}
	a6B = m.G5
	a6C = m.Env.PyDict_SetItem(m, B, XO, a6B)
	a = m.M
	XP = a6C
wp:
	XQ = 0
	if XQ <= XP {
		goto wq
	}
	cg = 0
	ch = ax
	ci = B
	cj = 733
	ck = XQ
	cl = ap
	goto p
wo:
	a6D = m.G5
	a6E = m.Env.PyObject_SetItem(m, B, XO, a6D)
	a = m.M
	XP = a6E
	goto wp
wq:
	a6F = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a6G = m.G9
	a6H = m.G1
	XR = *(*int32)(unsafe.Add(a, uint32(a6H)+uint32(_consts[159])))
	if a6F != a6G {
		goto wr
	}
	a6I = m.G5
	a6J = m.Env.PyDict_SetItem(m, B, XR, a6I)
	a = m.M
	XS = a6J
ws:
	EH = 0
	if EH <= XS {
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
	a6K = m.G5
	a6L = m.Env.PyObject_SetItem(m, B, XR, a6K)
	a = m.M
	XS = a6L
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
	XT = 0
	XU = m.G1
	a6M = *(*int32)(unsafe.Add(a, uint32(XU)+uint32(_consts[96])))
	a6N = *(*int32)(unsafe.Add(a, uint32(XU)+uint32(_consts[160])))
	a6O = m.Env.PyDict_SetItem(m, gJ, a6M, a6N)
	a = m.M
	if a6O < XT {
		aRe = XT
		goto e9
	}
	zO = 0
	tn = m.G1
	a6P = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[161])))
	a6Q = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[91])))
	a6R = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[1])))
	a6S = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[162])))
	eB = Fn8880(m, tn+861504, zO, a6P, zO, a6Q, a6R, a6S)
	a = m.M
	if eB == zO {
		aRe = zO
		goto e9
	}
	a6T = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eB)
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
	a6U = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a6V = m.G9
	a6W = m.G1
	XV = *(*int32)(unsafe.Add(a, uint32(a6W)+uint32(_consts[163])))
	if a6U != a6V {
		goto wu
	}
	a6X = m.Env.PyDict_SetItem(m, B, XV, eB)
	a = m.M
	XW = a6X
wv:
	XX = 0
	if XX <= XW {
		goto ww
	}
	Lo = eB
	Lp = XX
	Lq = 736
	goto bS
wu:
	a6Y = m.Env.PyObject_SetItem(m, B, XV, eB)
	a = m.M
	XW = a6Y
	goto wv
ww:
	XY = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < XY {
		goto jT
	}
	XZ = XY + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = XZ
	if XZ != 0 {
		goto jT
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
jT:
	a6Z = m.G1
	a60 = *(*int32)(unsafe.Add(a, uint32(a6Z)+uint32(_consts[153])))
	cu = Fn8881(m, ax, a60, ap, B)
	a = m.M
	if cu == 0 {
		X0 = 0
		cg = X0
		ch = ax
		ci = B
		cj = 700
		ck = X0
		cl = ap
		goto p
	}
	a61 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cu)
	a = m.M
	zP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zP
	tp = 699
	a62 = m.G1
	a63 = *(*int32)(unsafe.Add(a, uint32(a62)+uint32(_consts[17])))
	gK = Fn8875(m, a63)
	a = m.M
	if gK == zP {
		Lo = cu
		Lp = zP
		Lq = tp
		goto bS
	}
	a64 = m.G1
	X1 = *(*int32)(unsafe.Add(a, uint32(a64)+uint32(_consts[101])))
	a65 = *(*int32)(unsafe.Add(a, uint32(gK)+4))
	X2 = *(*int32)(unsafe.Add(a, uint32(a65)+72))
	if X2 == 0 {
		goto wx
	}
	a66 = m.T0[X2].(func(*base.Module, int32, int32) int32)(m, gK, X1)
	a = m.M
	i1 = a66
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
	a67 = m.Env.PyObject_GetAttr(m, gK, X1)
	a = m.M
	i1 = a67
	goto wy
wz:
	X3 = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < X3 {
		goto jU
	}
	X4 = X3 + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = X4
	if X4 != 0 {
		goto jU
	}
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
jU:
	a68 = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a68
	EJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = EJ
	a69 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(a69)+uint32(_consts[164])))
	if i2 == 0 {
		aSJ = cu
		aSK = ax
		aSL = B
		aSM = tp
		aSN = i1
		aSO = EJ
		aSP = ap
		goto eH
	}
	X5 = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < X5 {
		goto wA
	}
	*(*int32)(unsafe.Add(a, uint32(i2))) = X5 + 1
wA:
	tq = m.Env.PyObject_Vectorcall(m, i1, b+68, int32(-2147483648), i2)
	a = m.M
	X6 = 0
	Fn8862(m, X6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X6
	X7 = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < X7 {
		goto jV
	}
	X8 = X7 + -1
	*(*int32)(unsafe.Add(a, uint32(i2))) = X8
	if X8 != 0 {
		goto jV
	}
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
jV:
	X9 = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < X9 {
		goto jW
	}
	Ya = X9 + -1
	*(*int32)(unsafe.Add(a, uint32(i1))) = Ya
	if Ya != 0 {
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
	Yb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Yb
	nM = Fn8876(m, tq, b+68, -2147483647)
	a = m.M
	Yc = *(*int32)(unsafe.Add(a, uint32(tq)))
	if 1073741823 < Yc {
		goto jX
	}
	Yd = Yc + -1
	*(*int32)(unsafe.Add(a, uint32(tq))) = Yd
	if Yd != 0 {
		goto jX
	}
	m.Env.X_Py_Dealloc(m, tq)
	a = m.M
jX:
	if nM == 0 {
		Lo = cu
		Lp = Yb
		Lq = tp
		goto bS
	}
	Ye = 0
	Yf = m.G1
	a7a = *(*int32)(unsafe.Add(a, uint32(Yf)+uint32(_consts[1])))
	a7b = *(*int32)(unsafe.Add(a, uint32(Yf)+uint32(_consts[153])))
	a7c = m.Env.PyDict_SetItem(m, a7a, a7b, nM)
	a = m.M
	if !(Ye <= a7c) {
		EK = 0
		D = cu
		E = EK
		A = ax
		F = Ye
		G = B
		H = 700
		I = nM
		J = EK
		K = EK
		L = ap
		goto c
	}
	Yg = *(*int32)(unsafe.Add(a, uint32(nM)))
	if 1073741823 < Yg {
		goto jY
	}
	Yh = Yg + -1
	*(*int32)(unsafe.Add(a, uint32(nM))) = Yh
	if Yh != 0 {
		goto jY
	}
	m.Env.X_Py_Dealloc(m, nM)
	a = m.M
jY:
	Yi = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < Yi {
		goto jZ
	}
	Yj = Yi + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = Yj
	if Yj != 0 {
		goto jZ
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
jZ:
	Yk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Yk {
		goto j0
	}
	Yl = Yk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = Yl
	if Yl != 0 {
		goto j0
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j0:
	Ym = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < Ym {
		goto j1
	}
	Yn = Ym + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = Yn
	if Yn != 0 {
		goto j1
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
j1:
	Yo = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < Yo {
		goto j2
	}
	Yp = Yo + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = Yp
	if Yp != 0 {
		goto j2
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
j2:
	gL = 759
	aJ = m.Env.PyDict_New(m)
	a = m.M
	if aJ == 0 {
		Yq = 0
		at = Yq
		au = O
		av = Yq
		aw = gL
		goto e
	}
	Yr = 0
	a7d = m.G1
	a7e = *(*int32)(unsafe.Add(a, uint32(a7d)+uint32(_consts[117])))
	a7f = m.G5
	a7g = m.Env.PyDict_SetItem(m, aJ, a7e, a7f)
	a = m.M
	if a7g < Yr {
		el = O
		em = gL
		en = Yr
		eo = aJ
		goto z
	}
	Ys = 0
	a7h = m.G1
	a7i = *(*int32)(unsafe.Add(a, uint32(a7h)+uint32(_consts[155])))
	a7j = m.G5
	a7k = m.Env.PyDict_SetItem(m, aJ, a7i, a7j)
	a = m.M
	if a7k < Ys {
		el = O
		em = gL
		en = Ys
		eo = aJ
		goto z
	}
	Yt = 0
	a7l = m.G1
	a7m = *(*int32)(unsafe.Add(a, uint32(a7l)+uint32(_consts[156])))
	a7n = m.G5
	a7o = m.Env.PyDict_SetItem(m, aJ, a7m, a7n)
	a = m.M
	if a7o < Yt {
		el = O
		em = gL
		en = Yt
		eo = aJ
		goto z
	}
	Yu = 0
	a7p = m.G1
	a7q = *(*int32)(unsafe.Add(a, uint32(a7p)+uint32(_consts[93])))
	a7r = m.G5
	a7s = m.Env.PyDict_SetItem(m, aJ, a7q, a7r)
	a = m.M
	if a7s < Yu {
		el = O
		em = gL
		en = Yu
		eo = aJ
		goto z
	}
	Yv = 0
	a7t = m.G1
	a7u = *(*int32)(unsafe.Add(a, uint32(a7t)+uint32(_consts[119])))
	a7v = m.G5
	a7w = m.Env.PyDict_SetItem(m, aJ, a7u, a7v)
	a = m.M
	if a7w < Yv {
		el = O
		em = gL
		en = Yv
		eo = aJ
		goto z
	}
	Yw = 0
	a7x = m.G1
	a7y = *(*int32)(unsafe.Add(a, uint32(a7x)+uint32(_consts[121])))
	a7z = m.G5
	a7A = m.Env.PyDict_SetItem(m, aJ, a7y, a7z)
	a = m.M
	if a7A < Yw {
		el = O
		em = gL
		en = Yw
		eo = aJ
		goto z
	}
	a7B = m.G1
	a7C = *(*int32)(unsafe.Add(a, uint32(a7B)+uint32(_consts[157])))
	a7D = m.G5
	a7E = m.Env.PyDict_SetItem(m, aJ, a7C, a7D)
	a = m.M
	if a7E < 0 {
		goto bT
	}
	a7F = m.G1
	a7G = *(*int32)(unsafe.Add(a, uint32(a7F)+uint32(_consts[159])))
	a7H = m.G5
	a7I = m.Env.PyDict_SetItem(m, aJ, a7G, a7H)
	a = m.M
	if a7I < 0 {
		goto bT
	}
	bn = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if bn == 0 {
		goto bT
	}
	Yx = 0
	Yy = m.G1
	a7J = *(*int32)(unsafe.Add(a, uint32(Yy)+uint32(_consts[117])))
	a7K = *(*int32)(unsafe.Add(a, uint32(Yy)+uint32(_consts[108])))
	a7L = m.Env.PyDict_SetItem(m, bn, a7J, a7K)
	a = m.M
	if a7L < Yx {
		d7 = Yx
		goto C
	}
	Yz = 0
	YA = m.G1
	a7M = *(*int32)(unsafe.Add(a, uint32(YA)+uint32(_consts[155])))
	a7N = *(*int32)(unsafe.Add(a, uint32(YA)+uint32(_consts[108])))
	a7O = m.Env.PyDict_SetItem(m, bn, a7M, a7N)
	a = m.M
	if a7O < Yz {
		d7 = Yz
		goto C
	}
	YB = 0
	YC = m.G1
	a7P = *(*int32)(unsafe.Add(a, uint32(YC)+uint32(_consts[156])))
	a7Q = *(*int32)(unsafe.Add(a, uint32(YC)+uint32(_consts[108])))
	a7R = m.Env.PyDict_SetItem(m, bn, a7P, a7Q)
	a = m.M
	if a7R < YB {
		d7 = YB
		goto C
	}
	YD = 0
	YE = m.G1
	a7S = *(*int32)(unsafe.Add(a, uint32(YE)+uint32(_consts[93])))
	a7T = *(*int32)(unsafe.Add(a, uint32(YE)+uint32(_consts[108])))
	a7U = m.Env.PyDict_SetItem(m, bn, a7S, a7T)
	a = m.M
	if a7U < YD {
		d7 = YD
		goto C
	}
	YF = 0
	YG = m.G1
	a7V = *(*int32)(unsafe.Add(a, uint32(YG)+uint32(_consts[119])))
	a7W = *(*int32)(unsafe.Add(a, uint32(YG)+uint32(_consts[109])))
	a7X = m.Env.PyDict_SetItem(m, bn, a7V, a7W)
	a = m.M
	if a7X < YF {
		d7 = YF
		goto C
	}
	YH = 0
	YI = m.G1
	a7Y = *(*int32)(unsafe.Add(a, uint32(YI)+uint32(_consts[121])))
	a7Z = *(*int32)(unsafe.Add(a, uint32(YI)+uint32(_consts[109])))
	a70 = m.Env.PyDict_SetItem(m, bn, a7Y, a7Z)
	a = m.M
	if a70 < YH {
		d7 = YH
		goto C
	}
	YJ = 0
	YK = m.G1
	a71 = *(*int32)(unsafe.Add(a, uint32(YK)+uint32(_consts[157])))
	a72 = *(*int32)(unsafe.Add(a, uint32(YK)+uint32(_consts[158])))
	a73 = m.Env.PyDict_SetItem(m, bn, a71, a72)
	a = m.M
	if a73 < YJ {
		d7 = YJ
		goto C
	}
	YL = 0
	YM = m.G1
	a74 = *(*int32)(unsafe.Add(a, uint32(YM)+uint32(_consts[159])))
	a75 = *(*int32)(unsafe.Add(a, uint32(YM)+uint32(_consts[108])))
	a76 = m.Env.PyDict_SetItem(m, bn, a74, a75)
	a = m.M
	if a76 < YL {
		d7 = YL
		goto C
	}
	YN = 0
	YO = m.G1
	a77 = *(*int32)(unsafe.Add(a, uint32(YO)+uint32(_consts[96])))
	a78 = *(*int32)(unsafe.Add(a, uint32(YO)+uint32(_consts[165])))
	a79 = m.Env.PyDict_SetItem(m, bn, a77, a78)
	a = m.M
	if a79 < YN {
		d7 = YN
		goto C
	}
	zQ = 0
	tr = m.G1
	a8a = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[166])))
	a8b = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[91])))
	a8c = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[1])))
	a8d = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[167])))
	eC = Fn8880(m, tr+861520, zQ, a8a, zQ, a8b, a8c, a8d)
	a = m.M
	if eC == zQ {
		d7 = zQ
		goto C
	}
	a8e = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eC)+68)) = aJ
	YP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < YP {
		goto wB
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = YP + 1
wB:
	*(*int32)(unsafe.Add(a, uint32(eC)+76)) = bn
	YQ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < YQ {
		goto wC
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = YQ + 1
wC:
	YR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < YR {
		goto j3
	}
	YS = YR + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = YS
	if YS != 0 {
		goto j3
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
j3:
	YT = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < YT {
		goto j4
	}
	YU = YT + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = YU
	if YU != 0 {
		goto j4
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
j4:
	YV = 0
	YW = m.G1
	a8f = *(*int32)(unsafe.Add(a, uint32(YW)+uint32(_consts[1])))
	a8g = *(*int32)(unsafe.Add(a, uint32(YW)+uint32(_consts[166])))
	a8h = m.Env.PyDict_SetItem(m, a8f, a8g, eC)
	a = m.M
	if !(YV <= a8h) {
		bV = YV
		bW = eC
		bX = 759
		goto n
	}
	YX = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < YX {
		goto j5
	}
	YY = YX + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = YY
	if YY != 0 {
		goto j5
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
j5:
	a8i = m.G1
	a8j = *(*int32)(unsafe.Add(a, uint32(a8i)+uint32(_consts[41])))
	gM = Fn8875(m, a8j)
	a = m.M
	if gM == 0 {
		YZ = 0
		at = YZ
		au = O
		av = YZ
		aw = 844
		goto e
	}
	Y0 = 0
	a8k = m.G1
	a8l = *(*int32)(unsafe.Add(a, uint32(a8k)+uint32(_consts[90])))
	ts = Fn8875(m, a8l)
	a = m.M
	if ts == Y0 {
		goto fa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	nN = Fn8876(m, ts, b+68, -2147483648)
	a = m.M
	Y1 = *(*int32)(unsafe.Add(a, uint32(ts)))
	if 1073741823 < Y1 {
		goto j6
	}
	Y2 = Y1 + -1
	*(*int32)(unsafe.Add(a, uint32(ts))) = Y2
	if Y2 != 0 {
		goto j6
	}
	m.Env.X_Py_Dealloc(m, ts)
	a = m.M
j6:
	if nN == 0 {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nN
	a8m = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8m
	nO = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if nO != 0 {
		goto wD
	}
	EP = nN
	EQ = gM
	ER = 844
j7:
	aa3 = 0
	aS0 = aa3
	aS1 = EP
	aS2 = EQ
	aS3 = ER
	aS4 = aa3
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
	m.Env.X_Py_Dealloc(m, ab1)
	a = m.M
	goto ar
wF:
	aa4 = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < aa4 {
		goto j9
	}
	aa5 = aa4 + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = aa5
	if aa5 != 0 {
		goto j9
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
j9:
	baH = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	baI = m.G9
	baJ = m.G1
	aa6 = *(*int32)(unsafe.Add(a, uint32(baJ)+uint32(_consts[168])))
	if baH != baI {
		goto wG
	}
	baK = m.Env.PyDict_SetItem(m, ah, aa6, i5)
	a = m.M
	aa7 = baK
wH:
	aa8 = 0
	if aa8 <= aa7 {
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
	L = aa8
	goto c
wD:
	Y3 = *(*int32)(unsafe.Add(a, uint32(nN)))
	if 1073741823 < Y3 {
		goto ka
	}
	Y4 = Y3 + -1
	*(*int32)(unsafe.Add(a, uint32(nN))) = Y4
	if Y4 != 0 {
		goto ka
	}
	m.Env.X_Py_Dealloc(m, nN)
	a = m.M
ka:
	nP = Fn8882(m, gM, nO)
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
	Y5 = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < Y5 {
		goto kb
	}
	Y6 = Y5 + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = Y6
	if Y6 != 0 {
		goto kb
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
kb:
	Y7 = *(*int32)(unsafe.Add(a, uint32(nO)))
	if 1073741823 < Y7 {
		goto kc
	}
	Y8 = Y7 + -1
	*(*int32)(unsafe.Add(a, uint32(nO))) = Y8
	if Y8 != 0 {
		goto kc
	}
	m.Env.X_Py_Dealloc(m, nO)
	a = m.M
kc:
	Y9 = 0
	Za = m.G1
	a8n = *(*int32)(unsafe.Add(a, uint32(Za)+uint32(_consts[1])))
	a8o = *(*int32)(unsafe.Add(a, uint32(Za)+uint32(_consts[169])))
	a8p = m.Env.PyDict_SetItem(m, a8n, a8o, nP)
	a = m.M
	if !(Y9 <= a8p) {
		be = 0
		bf = nP
		bg = 844
		bh = Y9
		goto k
	}
	Zb = *(*int32)(unsafe.Add(a, uint32(nP)))
	if 1073741823 < Zb {
		goto kd
	}
	Zc = Zb + -1
	*(*int32)(unsafe.Add(a, uint32(nP))) = Zc
	if Zc != 0 {
		goto kd
	}
	m.Env.X_Py_Dealloc(m, nP)
	a = m.M
kd:
	a8q = m.G1
	a8r = *(*int32)(unsafe.Add(a, uint32(a8q)+uint32(_consts[46])))
	i3 = Fn8875(m, a8r)
	a = m.M
	if i3 == 0 {
		Zd = 0
		at = Zd
		au = O
		av = Zd
		aw = 849
		goto e
	}
	a8s = m.G1
	a8t = *(*int32)(unsafe.Add(a, uint32(a8s)+uint32(_consts[22])))
	nR = Fn8875(m, a8t)
	a = m.M
	if nR == 0 {
		bV = 0
		bW = i3
		bX = 849
		goto n
	}
	Ze = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ze
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nR
	Zf = m.G1
	a8u = *(*int32)(unsafe.Add(a, uint32(Zf)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8u
	i4 = *(*int32)(unsafe.Add(a, uint32(Zf)+uint32(_consts[171])))
	if i4 != 0 {
		goto wJ
	}
	Zo = nR
	Zp = i3
wK:
	aRa = Zo
	aRb = Zp
	aRc = 849
	aRd = Ze
	goto fb
wL:
	Zq = 0
	Zr = m.G1
	a8v = *(*int32)(unsafe.Add(a, uint32(Zr)+uint32(_consts[1])))
	a8w = *(*int32)(unsafe.Add(a, uint32(Zr)+uint32(_consts[170])))
	a8x = m.Env.PyDict_SetItem(m, a8v, a8w, nS)
	a = m.M
	if Zq <= a8x {
		goto wM
	}
	be = 0
	bf = nS
	bg = 849
	bh = Zq
	goto k
wJ:
	Zg = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < Zg {
		goto wN
	}
	*(*int32)(unsafe.Add(a, uint32(i4))) = Zg + 1
wN:
	nS = m.Env.PyObject_Vectorcall(m, i3, b+68, int32(-2147483647), i4)
	a = m.M
	Zh = *(*int32)(unsafe.Add(a, uint32(nR)))
	if 1073741823 < Zh {
		goto ke
	}
	Zi = Zh + -1
	*(*int32)(unsafe.Add(a, uint32(nR))) = Zi
	if Zi != 0 {
		goto ke
	}
	m.Env.X_Py_Dealloc(m, nR)
	a = m.M
ke:
	Zj = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < Zj {
		goto kf
	}
	Zk = Zj + -1
	*(*int32)(unsafe.Add(a, uint32(i4))) = Zk
	if Zk != 0 {
		goto kf
	}
	m.Env.X_Py_Dealloc(m, i4)
	a = m.M
kf:
	Zl = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < Zl {
		goto kg
	}
	Zm = Zl + -1
	*(*int32)(unsafe.Add(a, uint32(i3))) = Zm
	if Zm != 0 {
		goto kg
	}
	m.Env.X_Py_Dealloc(m, i3)
	a = m.M
kg:
	if nS != 0 {
		goto wL
	}
	Zn = 0
	Zo = Zn
	Zp = Zn
	goto wK
wM:
	Zs = *(*int32)(unsafe.Add(a, uint32(nS)))
	if 1073741823 < Zs {
		goto kh
	}
	Zt = Zs + -1
	*(*int32)(unsafe.Add(a, uint32(nS))) = Zt
	if Zt != 0 {
		goto kh
	}
	m.Env.X_Py_Dealloc(m, nS)
	a = m.M
kh:
	cI = m.Env.PyDict_New(m)
	a = m.M
	if cI == 0 {
		Zu = 0
		at = Zu
		au = O
		av = Zu
		aw = 852
		goto e
	}
	Zv = 0
	a8y = m.G1
	a8z = *(*int32)(unsafe.Add(a, uint32(a8y)+uint32(_consts[119])))
	a8A = m.G5
	a8B = m.Env.PyDict_SetItem(m, cI, a8z, a8A)
	a = m.M
	if a8B < Zv {
		Ln = Zv
		goto bU
	}
	EL = 0
	a8C = m.G1
	a8D = *(*int32)(unsafe.Add(a, uint32(a8C)+uint32(_consts[121])))
	a8E = m.G5
	a8F = m.Env.PyDict_SetItem(m, cI, a8D, a8E)
	a = m.M
	if a8F < EL {
		Ln = EL
		goto bU
	}
	cv = m.Env.PyDict_New(m)
	a = m.M
	if cv == 0 {
		Ln = EL
		goto bU
	}
	Zw = 0
	Zx = m.G1
	a8G = *(*int32)(unsafe.Add(a, uint32(Zx)+uint32(_consts[172])))
	a8H = *(*int32)(unsafe.Add(a, uint32(Zx)+uint32(_consts[173])))
	a8I = m.Env.PyDict_SetItem(m, cv, a8G, a8H)
	a = m.M
	if a8I < Zw {
		y0 = Zw
		goto ag
	}
	Zy = 0
	Zz = m.G1
	a8J = *(*int32)(unsafe.Add(a, uint32(Zz)+uint32(_consts[119])))
	a8K = *(*int32)(unsafe.Add(a, uint32(Zz)+uint32(_consts[109])))
	a8L = m.Env.PyDict_SetItem(m, cv, a8J, a8K)
	a = m.M
	if a8L < Zy {
		y0 = Zy
		goto ag
	}
	ZA = 0
	ZB = m.G1
	a8M = *(*int32)(unsafe.Add(a, uint32(ZB)+uint32(_consts[121])))
	a8N = *(*int32)(unsafe.Add(a, uint32(ZB)+uint32(_consts[109])))
	a8O = m.Env.PyDict_SetItem(m, cv, a8M, a8N)
	a = m.M
	if a8O < ZA {
		y0 = ZA
		goto ag
	}
	ZC = 0
	ZD = m.G1
	a8P = *(*int32)(unsafe.Add(a, uint32(ZD)+uint32(_consts[96])))
	a8Q = *(*int32)(unsafe.Add(a, uint32(ZD)+uint32(_consts[174])))
	a8R = m.Env.PyDict_SetItem(m, cv, a8P, a8Q)
	a = m.M
	if a8R < ZC {
		y0 = ZC
		goto ag
	}
	zR = 0
	tt = m.G1
	a8S = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[175])))
	a8T = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[91])))
	a8U = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[1])))
	a8V = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[176])))
	eD = Fn8880(m, tt+861536, zR, a8S, zR, a8T, a8U, a8V)
	a = m.M
	if eD == zR {
		y0 = zR
		goto ag
	}
	a8W = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eD)+68)) = cI
	ZE = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ZE {
		goto wO
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = ZE + 1
wO:
	*(*int32)(unsafe.Add(a, uint32(eD)+76)) = cv
	ZF = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < ZF {
		goto wP
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = ZF + 1
wP:
	ZG = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ZG {
		goto ki
	}
	ZH = ZG + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = ZH
	if ZH != 0 {
		goto ki
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
ki:
	ZI = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < ZI {
		goto kj
	}
	ZJ = ZI + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = ZJ
	if ZJ != 0 {
		goto kj
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
kj:
	ZK = 0
	ZL = m.G1
	a8X = *(*int32)(unsafe.Add(a, uint32(ZL)+uint32(_consts[1])))
	a8Y = *(*int32)(unsafe.Add(a, uint32(ZL)+uint32(_consts[175])))
	a8Z = m.Env.PyDict_SetItem(m, a8X, a8Y, eD)
	a = m.M
	if !(ZK <= a8Z) {
		sD = O
		sE = ZK
		sF = 852
		sG = eD
		goto X
	}
	ZM = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < ZM {
		goto kk
	}
	ZN = ZM + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = ZN
	if ZN != 0 {
		goto kk
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
kk:
	ZO = 868
	cJ = m.Env.PyDict_New(m)
	a = m.M
	if cJ == 0 {
		yY = O
		yZ = ZO
		goto ah
	}
	a80 = m.G1
	a81 = *(*int32)(unsafe.Add(a, uint32(a80)+uint32(_consts[119])))
	a82 = m.G5
	a83 = m.Env.PyDict_SetItem(m, cJ, a81, a82)
	a = m.M
	if a83 < 0 {
		goto bV
	}
	a84 = m.G1
	a85 = *(*int32)(unsafe.Add(a, uint32(a84)+uint32(_consts[121])))
	a86 = m.G5
	a87 = m.Env.PyDict_SetItem(m, cJ, a85, a86)
	a = m.M
	if a87 < 0 {
		goto bV
	}
	cw = m.Env.PyDict_New(m)
	a = m.M
	if cw == 0 {
		goto bV
	}
	ZP = 0
	ZQ = m.G1
	a88 = *(*int32)(unsafe.Add(a, uint32(ZQ)+uint32(_consts[172])))
	a89 = *(*int32)(unsafe.Add(a, uint32(ZQ)+uint32(_consts[173])))
	a9a = m.Env.PyDict_SetItem(m, cw, a88, a89)
	a = m.M
	if a9a < ZP {
		CN = ZP
		goto aG
	}
	ZR = 0
	ZS = m.G1
	a9b = *(*int32)(unsafe.Add(a, uint32(ZS)+uint32(_consts[119])))
	a9c = *(*int32)(unsafe.Add(a, uint32(ZS)+uint32(_consts[109])))
	a9d = m.Env.PyDict_SetItem(m, cw, a9b, a9c)
	a = m.M
	if a9d < ZR {
		CN = ZR
		goto aG
	}
	ZT = 0
	ZU = m.G1
	a9e = *(*int32)(unsafe.Add(a, uint32(ZU)+uint32(_consts[121])))
	a9f = *(*int32)(unsafe.Add(a, uint32(ZU)+uint32(_consts[109])))
	a9g = m.Env.PyDict_SetItem(m, cw, a9e, a9f)
	a = m.M
	if a9g < ZT {
		CN = ZT
		goto aG
	}
	ZV = 0
	ZW = m.G1
	a9h = *(*int32)(unsafe.Add(a, uint32(ZW)+uint32(_consts[96])))
	a9i = *(*int32)(unsafe.Add(a, uint32(ZW)+uint32(_consts[177])))
	a9j = m.Env.PyDict_SetItem(m, cw, a9h, a9i)
	a = m.M
	if a9j < ZV {
		CN = ZV
		goto aG
	}
	tu = m.G1
	ZX = 0
	a9k = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[178])))
	a9l = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[91])))
	a9m = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[1])))
	a9n = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[179])))
	eE = Fn8880(m, tu+861552, ZX, a9k, ZX, a9l, a9m, a9n)
	a = m.M
	if eE == 0 {
		aQ7 = 0
		aQ8 = 868
		goto fc
	}
	a9o = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eE)+68)) = cJ
	ZY = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < ZY {
		goto wQ
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = ZY + 1
wQ:
	*(*int32)(unsafe.Add(a, uint32(eE)+76)) = cw
	ZZ = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < ZZ {
		goto wR
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = ZZ + 1
wR:
	Z0 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < Z0 {
		goto kl
	}
	Z1 = Z0 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = Z1
	if Z1 != 0 {
		goto kl
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
kl:
	Z2 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < Z2 {
		goto km
	}
	Z3 = Z2 + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = Z3
	if Z3 != 0 {
		goto km
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
km:
	Z4 = 0
	Z5 = m.G1
	a9p = *(*int32)(unsafe.Add(a, uint32(Z5)+uint32(_consts[1])))
	a9q = *(*int32)(unsafe.Add(a, uint32(Z5)+uint32(_consts[178])))
	a9r = m.Env.PyDict_SetItem(m, a9p, a9q, eE)
	a = m.M
	if !(Z4 <= a9r) {
		be = 0
		bf = eE
		bg = 868
		bh = Z4
		goto k
	}
	Z6 = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < Z6 {
		goto kn
	}
	Z7 = Z6 + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = Z7
	if Z7 != 0 {
		goto kn
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
kn:
	Z8 = 884
	a9s = m.G1
	a9t = *(*int32)(unsafe.Add(a, uint32(a9s)+uint32(_consts[46])))
	tv = Fn8875(m, a9t)
	a = m.M
	if tv == 0 {
		yY = O
		yZ = Z8
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	a9u = m.G1
	a9v = *(*int32)(unsafe.Add(a, uint32(a9u)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9v
	nT = Fn8876(m, tv, b+68, -2147483647)
	a = m.M
	Z9 = *(*int32)(unsafe.Add(a, uint32(tv)))
	if 1073741823 < Z9 {
		goto ko
	}
	aaa = Z9 + -1
	*(*int32)(unsafe.Add(a, uint32(tv))) = aaa
	if aaa != 0 {
		goto ko
	}
	m.Env.X_Py_Dealloc(m, tv)
	a = m.M
ko:
	if nT == 0 {
		ce = O
		cf = Z8
		goto q
	}
	aab = 0
	aac = m.G1
	a9w = *(*int32)(unsafe.Add(a, uint32(aac)+uint32(_consts[1])))
	a9x = *(*int32)(unsafe.Add(a, uint32(aac)+uint32(_consts[180])))
	a9y = m.Env.PyDict_SetItem(m, a9w, a9x, nT)
	a = m.M
	if !(aab <= a9y) {
		be = 0
		bf = nT
		bg = 884
		bh = aab
		goto k
	}
	aad = *(*int32)(unsafe.Add(a, uint32(nT)))
	if 1073741823 < aad {
		goto kp
	}
	aae = aad + -1
	*(*int32)(unsafe.Add(a, uint32(nT))) = aae
	if aae != 0 {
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
	aaf = 0
	a9z = m.G1
	a9A = *(*int32)(unsafe.Add(a, uint32(a9z)+uint32(_consts[119])))
	a9B = m.G5
	a9C = m.Env.PyDict_SetItem(m, cx, a9A, a9B)
	a = m.M
	if a9C < aaf {
		CM = aaf
		goto aH
	}
	aag = 0
	a9D = m.G1
	a9E = *(*int32)(unsafe.Add(a, uint32(a9D)+uint32(_consts[121])))
	a9F = m.G5
	a9G = m.Env.PyDict_SetItem(m, cx, a9E, a9F)
	a = m.M
	if a9G < aag {
		CM = aag
		goto aH
	}
	EM = 0
	a9H = m.G1
	a9I = *(*int32)(unsafe.Add(a, uint32(a9H)+uint32(_consts[181])))
	a9J = m.G5
	a9K = m.Env.PyDict_SetItem(m, cx, a9I, a9J)
	a = m.M
	if a9K < EM {
		CM = EM
		goto aH
	}
	cn = m.Env.PyDict_New(m)
	a = m.M
	if cn == 0 {
		CM = EM
		goto aH
	}
	aah = 0
	aai = m.G1
	a9L = *(*int32)(unsafe.Add(a, uint32(aai)+uint32(_consts[172])))
	a9M = *(*int32)(unsafe.Add(a, uint32(aai)+uint32(_consts[182])))
	a9N = m.Env.PyDict_SetItem(m, cn, a9L, a9M)
	a = m.M
	if a9N < aah {
		st = aah
		goto Z
	}
	aaj = 0
	aak = m.G1
	a9O = *(*int32)(unsafe.Add(a, uint32(aak)+uint32(_consts[119])))
	a9P = *(*int32)(unsafe.Add(a, uint32(aak)+uint32(_consts[109])))
	a9Q = m.Env.PyDict_SetItem(m, cn, a9O, a9P)
	a = m.M
	if a9Q < aaj {
		st = aaj
		goto Z
	}
	aal = 0
	aam = m.G1
	a9R = *(*int32)(unsafe.Add(a, uint32(aam)+uint32(_consts[121])))
	a9S = *(*int32)(unsafe.Add(a, uint32(aam)+uint32(_consts[109])))
	a9T = m.Env.PyDict_SetItem(m, cn, a9R, a9S)
	a = m.M
	if a9T < aal {
		st = aal
		goto Z
	}
	aan = 0
	aao = m.G1
	a9U = *(*int32)(unsafe.Add(a, uint32(aao)+uint32(_consts[181])))
	a9V = *(*int32)(unsafe.Add(a, uint32(aao)+uint32(_consts[108])))
	a9W = m.Env.PyDict_SetItem(m, cn, a9U, a9V)
	a = m.M
	if a9W < aan {
		st = aan
		goto Z
	}
	aap = 0
	aaq = m.G1
	a9X = *(*int32)(unsafe.Add(a, uint32(aaq)+uint32(_consts[96])))
	a9Y = *(*int32)(unsafe.Add(a, uint32(aaq)+uint32(_consts[183])))
	a9Z = m.Env.PyDict_SetItem(m, cn, a9X, a9Y)
	a = m.M
	if a9Z < aap {
		st = aap
		goto Z
	}
	zS = 0
	tw = m.G1
	a90 = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[184])))
	a91 = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[91])))
	a92 = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[1])))
	a93 = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[185])))
	eF = Fn8880(m, tw+861568, zS, a90, zS, a91, a92, a93)
	a = m.M
	if eF == zS {
		st = zS
		goto Z
	}
	a94 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eF)+68)) = cx
	aar = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < aar {
		goto wS
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = aar + 1
wS:
	*(*int32)(unsafe.Add(a, uint32(eF)+76)) = cn
	aas = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < aas {
		goto wT
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = aas + 1
wT:
	aat = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < aat {
		goto kq
	}
	aau = aat + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = aau
	if aau != 0 {
		goto kq
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
kq:
	aav = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < aav {
		goto kr
	}
	aaw = aav + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = aaw
	if aaw != 0 {
		goto kr
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
kr:
	aax = 0
	aay = m.G1
	a95 = *(*int32)(unsafe.Add(a, uint32(aay)+uint32(_consts[1])))
	a96 = *(*int32)(unsafe.Add(a, uint32(aay)+uint32(_consts[184])))
	a97 = m.Env.PyDict_SetItem(m, a95, a96, eF)
	a = m.M
	if !(aax <= a97) {
		bV = aax
		bW = eF
		bX = 887
		goto n
	}
	aaz = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < aaz {
		goto ks
	}
	aaA = aaz + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = aaA
	if aaA != 0 {
		goto ks
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
ks:
	aaB = 921
	a98 = m.G1
	a99 = *(*int32)(unsafe.Add(a, uint32(a98)+uint32(_consts[46])))
	tx = Fn8875(m, a99)
	a = m.M
	if tx == 0 {
		yY = O
		yZ = aaB
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	baa = m.G1
	bab = *(*int32)(unsafe.Add(a, uint32(baa)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bab
	nU = Fn8876(m, tx, b+68, -2147483647)
	a = m.M
	aaC = *(*int32)(unsafe.Add(a, uint32(tx)))
	if 1073741823 < aaC {
		goto kt
	}
	aaD = aaC + -1
	*(*int32)(unsafe.Add(a, uint32(tx))) = aaD
	if aaD != 0 {
		goto kt
	}
	m.Env.X_Py_Dealloc(m, tx)
	a = m.M
kt:
	if nU == 0 {
		ce = O
		cf = aaB
		goto q
	}
	aaE = 0
	aaF = m.G1
	bac = *(*int32)(unsafe.Add(a, uint32(aaF)+uint32(_consts[1])))
	bad = *(*int32)(unsafe.Add(a, uint32(aaF)+uint32(_consts[186])))
	bae = m.Env.PyDict_SetItem(m, bac, bad, nU)
	a = m.M
	if !(aaE <= bae) {
		bV = aaE
		bW = nU
		bX = 921
		goto n
	}
	aaG = *(*int32)(unsafe.Add(a, uint32(nU)))
	if 1073741823 < aaG {
		goto ku
	}
	aaH = aaG + -1
	*(*int32)(unsafe.Add(a, uint32(nU))) = aaH
	if aaH != 0 {
		goto ku
	}
	m.Env.X_Py_Dealloc(m, nU)
	a = m.M
ku:
	EN = 0
	baf = m.G1
	bag = *(*int32)(unsafe.Add(a, uint32(baf)+uint32(_consts[40])))
	dn = Fn8875(m, bag)
	a = m.M
	if dn == 0 {
		bF = O
		bG = 922
		bH = EN
		goto l
	}
	bah = m.G22
	if dn == bah {
		goto kv
	}
	bai = m.G21
	if dn == bai {
		goto kv
	}
	baj = m.G5
	if dn != baj {
		goto wU
	}
kv:
	bak = m.G22
	aaJ = base.B2i32(dn == bak)
wV:
	aaK = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < aaK {
		goto kw
	}
	aaL = aaK + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = aaL
	if aaL != 0 {
		goto kw
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
kw:
	if aaJ == 0 {
		goto wW
	}
	bal = m.G1
	bam = *(*int32)(unsafe.Add(a, uint32(bal)+uint32(_consts[41])))
	gN = Fn8875(m, bam)
	a = m.M
	if gN != 0 {
		goto wX
	}
	bF = O
	bG = 923
	bH = EN
	goto l
wU:
	aaI = m.Env.PyObject_IsTrue(m, dn)
	a = m.M
	if 0 <= aaI {
		aaJ = aaI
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
	aaW = 0
	zT = m.G1
	bat = *(*int32)(unsafe.Add(a, uint32(zT)+uint32(_consts[4])))
	aaX = *(*int32)(unsafe.Add(a, uint32(zT)+uint32(_consts[187])))
	bau = *(*int32)(unsafe.Add(a, uint32(zT)+uint32(_consts[91])))
	bav = *(*int32)(unsafe.Add(a, uint32(zT)+uint32(_consts[188])))
	ah = Fn8879(m, aaW, bat, aaX, aaX, bau, bav)
	a = m.M
	if ah != 0 {
		goto wY
	}
	iI = O
	iJ = 926
	iK = aaW
	goto O
wX:
	ban = m.G1
	bao = *(*int32)(unsafe.Add(a, uint32(ban)+uint32(_consts[186])))
	nW = Fn8875(m, bao)
	a = m.M
	if nW == 0 {
		bV = 0
		bW = gN
		bX = 923
		goto n
	}
	bap = m.G47
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bap
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = nW
	nX = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if nX == 0 {
		EP = nW
		EQ = gN
		ER = 923
		goto j7
	}
	aaM = *(*int32)(unsafe.Add(a, uint32(nW)))
	if 1073741823 < aaM {
		goto kx
	}
	aaN = aaM + -1
	*(*int32)(unsafe.Add(a, uint32(nW))) = aaN
	if aaN != 0 {
		goto kx
	}
	m.Env.X_Py_Dealloc(m, nW)
	a = m.M
kx:
	nY = Fn8882(m, gN, nX)
	a = m.M
	if nY == 0 {
		yO = 0
		yP = gN
		yQ = 923
		yR = nX
		goto ak
	}
	aaO = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < aaO {
		goto ky
	}
	aaP = aaO + -1
	*(*int32)(unsafe.Add(a, uint32(gN))) = aaP
	if aaP != 0 {
		goto ky
	}
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
ky:
	aaQ = *(*int32)(unsafe.Add(a, uint32(nX)))
	if 1073741823 < aaQ {
		goto kz
	}
	aaR = aaQ + -1
	*(*int32)(unsafe.Add(a, uint32(nX))) = aaR
	if aaR != 0 {
		goto kz
	}
	m.Env.X_Py_Dealloc(m, nX)
	a = m.M
kz:
	aaS = 0
	aaT = m.G1
	baq = *(*int32)(unsafe.Add(a, uint32(aaT)+uint32(_consts[1])))
	bar = *(*int32)(unsafe.Add(a, uint32(aaT)+uint32(_consts[187])))
	bas = m.Env.PyDict_SetItem(m, baq, bar, nY)
	a = m.M
	if !(aaS <= bas) {
		be = 0
		bf = nY
		bg = 923
		bh = aaS
		goto k
	}
	aaU = *(*int32)(unsafe.Add(a, uint32(nY)))
	if 1073741823 < aaU {
		goto ar
	}
	aaV = aaU + -1
	*(*int32)(unsafe.Add(a, uint32(nY))) = aaV
	if aaV == 0 {
		ab1 = nY
		goto j8
	}
	goto ar
wY:
	zU = 1006
	eG = m.Env.PyDict_New(m)
	a = m.M
	if eG == 0 {
		aaY = 0
		be = aaY
		bf = ah
		bg = zU
		bh = aaY
		goto k
	}
	aaZ = 0
	aa0 = m.G1
	baw = *(*int32)(unsafe.Add(a, uint32(aa0)+uint32(_consts[189])))
	bax = *(*int32)(unsafe.Add(a, uint32(aa0)+uint32(_consts[186])))
	bay = m.Env.PyDict_SetItem(m, eG, baw, bax)
	a = m.M
	if bay < aaZ {
		Ll = aaZ
		goto bW
	}
	aa1 = 0
	aa2 = m.G1
	baz = *(*int32)(unsafe.Add(a, uint32(aa2)+uint32(_consts[96])))
	baA = *(*int32)(unsafe.Add(a, uint32(aa2)+uint32(_consts[186])))
	baB = m.Env.PyDict_SetItem(m, eG, baz, baA)
	a = m.M
	if baB < aa1 {
		Ll = aa1
		goto bW
	}
	EO = 0
	ty = m.G1
	baC = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[190])))
	baD = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[91])))
	baE = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[1])))
	baF = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[191])))
	gO = Fn8880(m, ty+861584, 2, baC, EO, baD, baE, baF)
	a = m.M
	if gO == EO {
		Ll = EO
		goto bW
	}
	baG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gO)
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
	i5 = Fn8883(m, gO)
	a = m.M
	if i5 != 0 {
		goto wF
	}
	EP = ah
	EQ = gO
	ER = zU
	goto j7
wG:
	baL = m.Env.PyObject_SetItem(m, ah, aa6, i5)
	a = m.M
	aa7 = baL
	goto wH
wI:
	aa9 = *(*int32)(unsafe.Add(a, uint32(i5)))
	if 1073741823 < aa9 {
		goto kA
	}
	aba = aa9 + -1
	*(*int32)(unsafe.Add(a, uint32(i5))) = aba
	if aba != 0 {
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
	abb = 0
	abc = m.G1
	baM = *(*int32)(unsafe.Add(a, uint32(abc)+uint32(_consts[192])))
	baN = *(*int32)(unsafe.Add(a, uint32(abc)+uint32(_consts[193])))
	baO = m.Env.PyDict_SetItem(m, do, baM, baN)
	a = m.M
	if baO < abb {
		CL = abb
		goto aI
	}
	abd = 0
	abe = m.G1
	baP = *(*int32)(unsafe.Add(a, uint32(abe)+uint32(_consts[194])))
	baQ = *(*int32)(unsafe.Add(a, uint32(abe)+uint32(_consts[74])))
	baR = m.Env.PyDict_SetItem(m, do, baP, baQ)
	a = m.M
	if baR < abd {
		CL = abd
		goto aI
	}
	abf = 0
	abg = m.G1
	baS = *(*int32)(unsafe.Add(a, uint32(abg)+uint32(_consts[96])))
	baT = *(*int32)(unsafe.Add(a, uint32(abg)+uint32(_consts[195])))
	baU = m.Env.PyDict_SetItem(m, do, baS, baT)
	a = m.M
	if baU < abf {
		CL = abf
		goto aI
	}
	ES = 0
	tA = m.G1
	baV = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[196])))
	baW = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[91])))
	baX = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[1])))
	baY = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[197])))
	gP = Fn8880(m, tA+861600, 2, baV, ES, baW, baX, baY)
	a = m.M
	if gP == ES {
		CL = ES
		goto aI
	}
	baZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gP)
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
	i6 = Fn8883(m, gP)
	a = m.M
	if i6 == 0 {
		aQ3 = gP
		aQ4 = zV
		goto fd
	}
	abh = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < abh {
		goto kB
	}
	abi = abh + -1
	*(*int32)(unsafe.Add(a, uint32(gP))) = abi
	if abi != 0 {
		goto kB
	}
	m.Env.X_Py_Dealloc(m, gP)
	a = m.M
kB:
	ba0 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ba1 = m.G9
	ba2 = m.G1
	abj = *(*int32)(unsafe.Add(a, uint32(ba2)+uint32(_consts[198])))
	if ba0 != ba1 {
		goto wZ
	}
	ba3 = m.Env.PyDict_SetItem(m, ah, abj, i6)
	a = m.M
	abk = ba3
w0:
	abl = 0
	if abl <= abk {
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
	L = abl
	goto c
wZ:
	ba4 = m.Env.PyObject_SetItem(m, ah, abj, i6)
	a = m.M
	abk = ba4
	goto w0
w1:
	abm = *(*int32)(unsafe.Add(a, uint32(i6)))
	if 1073741823 < abm {
		goto kC
	}
	abn = abm + -1
	*(*int32)(unsafe.Add(a, uint32(i6))) = abn
	if abn != 0 {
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
	abo = 0
	abp = m.G1
	ba5 = *(*int32)(unsafe.Add(a, uint32(abp)+uint32(_consts[199])))
	ba6 = *(*int32)(unsafe.Add(a, uint32(abp)+uint32(_consts[55])))
	ba7 = m.Env.PyDict_SetItem(m, dp, ba5, ba6)
	a = m.M
	if ba7 < abo {
		CK = abo
		goto aJ
	}
	abq = 0
	abr = m.G1
	ba8 = *(*int32)(unsafe.Add(a, uint32(abr)+uint32(_consts[194])))
	ba9 = *(*int32)(unsafe.Add(a, uint32(abr)+uint32(_consts[200])))
	bba = m.Env.PyDict_SetItem(m, dp, ba8, ba9)
	a = m.M
	if bba < abq {
		CK = abq
		goto aJ
	}
	abs = 0
	abt = m.G1
	bbb = *(*int32)(unsafe.Add(a, uint32(abt)+uint32(_consts[96])))
	bbc = *(*int32)(unsafe.Add(a, uint32(abt)+uint32(_consts[80])))
	bbd = m.Env.PyDict_SetItem(m, dp, bbb, bbc)
	a = m.M
	if bbd < abs {
		CK = abs
		goto aJ
	}
	ET = 0
	tC = m.G1
	bbe = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[201])))
	bbf = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[91])))
	bbg = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[1])))
	bbh = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[202])))
	gQ = Fn8880(m, tC+861616, 2, bbe, ET, bbf, bbg, bbh)
	a = m.M
	if gQ == ET {
		CK = ET
		goto aJ
	}
	bbi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gQ)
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
	i7 = Fn8883(m, gQ)
	a = m.M
	if i7 == 0 {
		aQ3 = gQ
		aQ4 = zW
		goto fd
	}
	abu = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < abu {
		goto kD
	}
	abv = abu + -1
	*(*int32)(unsafe.Add(a, uint32(gQ))) = abv
	if abv != 0 {
		goto kD
	}
	m.Env.X_Py_Dealloc(m, gQ)
	a = m.M
kD:
	bbj = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bbk = m.G9
	bbl = m.G1
	abw = *(*int32)(unsafe.Add(a, uint32(bbl)+uint32(_consts[203])))
	if bbj != bbk {
		goto w2
	}
	bbm = m.Env.PyDict_SetItem(m, ah, abw, i7)
	a = m.M
	abx = bbm
w3:
	aby = 0
	if aby <= abx {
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
	L = aby
	goto c
w2:
	bbn = m.Env.PyObject_SetItem(m, ah, abw, i7)
	a = m.M
	abx = bbn
	goto w3
w4:
	abz = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < abz {
		goto kE
	}
	abA = abz + -1
	*(*int32)(unsafe.Add(a, uint32(i7))) = abA
	if abA != 0 {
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
	abB = m.G1
	bbo = *(*int32)(unsafe.Add(a, uint32(abB)+uint32(_consts[204])))
	bbp = *(*int32)(unsafe.Add(a, uint32(abB)+uint32(_consts[205])))
	bbq = m.Env.PyDict_SetItem(m, cK, bbo, bbp)
	a = m.M
	if bbq < 0 {
		CJ = cK
		goto aK
	}
	abC = m.G1
	bbr = *(*int32)(unsafe.Add(a, uint32(abC)+uint32(_consts[96])))
	bbs = *(*int32)(unsafe.Add(a, uint32(abC)+uint32(_consts[123])))
	bbt = m.Env.PyDict_SetItem(m, cK, bbr, bbs)
	a = m.M
	if bbt < 0 {
		CJ = cK
		goto aK
	}
	tE = m.G1
	bbu = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[206])))
	abD = 0
	bbv = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[91])))
	bbw = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[1])))
	bbx = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[207])))
	i8 = Fn8880(m, tE+861632, 1, bbu, abD, bbv, bbw, bbx)
	a = m.M
	if i8 == abD {
		CJ = cK
		goto aK
	}
	bby = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i8)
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
	abE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = abE
	bbz = m.G1
	bbA = *(*int32)(unsafe.Add(a, uint32(bbz)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i8
	i9 = Fn8876(m, bbA, b+68, -2147483647)
	a = m.M
	abF = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < abF {
		goto kF
	}
	abG = abF + -1
	*(*int32)(unsafe.Add(a, uint32(i8))) = abG
	if abG != 0 {
		goto kF
	}
	m.Env.X_Py_Dealloc(m, i8)
	a = m.M
kF:
	if i9 == 0 {
		CJ = abE
		goto aK
	}
	bbB = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bbC = m.G9
	bbD = m.G1
	abH = *(*int32)(unsafe.Add(a, uint32(bbD)+uint32(_consts[209])))
	if bbB != bbC {
		goto w5
	}
	bbE = m.Env.PyDict_SetItem(m, ah, abH, i9)
	a = m.M
	abI = bbE
w6:
	abJ = 0
	if abJ <= abI {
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
	L = abJ
	goto c
w5:
	bbF = m.Env.PyObject_SetItem(m, ah, abH, i9)
	a = m.M
	abI = bbF
	goto w6
w7:
	abK = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < abK {
		goto kG
	}
	abL = abK + -1
	*(*int32)(unsafe.Add(a, uint32(i9))) = abL
	if abL != 0 {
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
	abM = 0
	abN = m.G1
	bbG = *(*int32)(unsafe.Add(a, uint32(abN)+uint32(_consts[96])))
	bbH = *(*int32)(unsafe.Add(a, uint32(abN)+uint32(_consts[123])))
	bbI = m.Env.PyDict_SetItem(m, gR, bbG, bbH)
	a = m.M
	if bbI < abM {
		aQ1 = abM
		goto fe
	}
	zX = 0
	tG = m.G1
	bbJ = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[210])))
	bbK = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[91])))
	bbL = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[1])))
	bbM = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[211])))
	eH = Fn8880(m, tG+861648, zX, bbJ, zX, bbK, bbL, bbM)
	a = m.M
	if eH == zX {
		aQ1 = zX
		goto fe
	}
	bbN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eH)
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
	bbO = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bbP = m.G9
	bbQ = m.G1
	abO = *(*int32)(unsafe.Add(a, uint32(bbQ)+uint32(_consts[212])))
	if bbO != bbP {
		goto w8
	}
	bbR = m.Env.PyDict_SetItem(m, ah, abO, eH)
	a = m.M
	abP = bbR
w9:
	abQ = 0
	if abQ <= abP {
		goto xa
	}
	d8 = eH
	d9 = ah
	ea = EV
	eb = 0
	ec = abQ
	goto B
w8:
	bbS = m.Env.PyObject_SetItem(m, ah, abO, eH)
	a = m.M
	abP = bbS
	goto w9
xa:
	abR = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < abR {
		goto kH
	}
	abS = abR + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = abS
	if abS != 0 {
		goto kH
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
kH:
	abT = m.G1
	bbT = *(*int32)(unsafe.Add(a, uint32(abT)+uint32(_consts[4])))
	bbU = *(*int32)(unsafe.Add(a, uint32(abT)+uint32(_consts[187])))
	abU = 926
	bbV = m.G8
	ja = Fn8881(m, bbV, bbU, bbT, ah)
	a = m.M
	if ja == 0 {
		yW = abU
		goto ai
	}
	bbW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ja)
	a = m.M
	abV = 0
	abW = m.G1
	bbX = *(*int32)(unsafe.Add(a, uint32(abW)+uint32(_consts[1])))
	bbY = *(*int32)(unsafe.Add(a, uint32(abW)+uint32(_consts[187])))
	bbZ = m.Env.PyDict_SetItem(m, bbX, bbY, ja)
	a = m.M
	if !(abV <= bbZ) {
		d8 = ja
		d9 = ah
		ea = abU
		eb = 0
		ec = abV
		goto B
	}
	abX = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < abX {
		goto kI
	}
	abY = abX + -1
	*(*int32)(unsafe.Add(a, uint32(ja))) = abY
	if abY != 0 {
		goto kI
	}
	m.Env.X_Py_Dealloc(m, ja)
	a = m.M
kI:
	abZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < abZ {
		goto ar
	}
	ab0 = abZ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ab0
	if ab0 != 0 {
		goto ar
	}
	ab1 = ah
	goto j8
wE:
	ab2 = 0
	bb0 = m.G1
	bb1 = *(*int32)(unsafe.Add(a, uint32(bb0)+uint32(_consts[93])))
	bb2 = m.G5
	bb3 = m.Env.PyDict_SetItem(m, bo, bb1, bb2)
	a = m.M
	if bb3 < ab2 {
		d6 = ab2
		goto D
	}
	ab3 = 0
	bb4 = m.G1
	bb5 = *(*int32)(unsafe.Add(a, uint32(bb4)+uint32(_consts[103])))
	bb6 = m.G5
	bb7 = m.Env.PyDict_SetItem(m, bo, bb5, bb6)
	a = m.M
	if bb7 < ab3 {
		d6 = ab3
		goto D
	}
	ab4 = 0
	bb8 = m.G1
	bb9 = *(*int32)(unsafe.Add(a, uint32(bb8)+uint32(_consts[104])))
	bca = m.G5
	bcb = m.Env.PyDict_SetItem(m, bo, bb9, bca)
	a = m.M
	if bcb < ab4 {
		d6 = ab4
		goto D
	}
	ab5 = 0
	bcc = m.G1
	bcd = *(*int32)(unsafe.Add(a, uint32(bcc)+uint32(_consts[105])))
	bce = m.G5
	bcf = m.Env.PyDict_SetItem(m, bo, bcd, bce)
	a = m.M
	if bcf < ab5 {
		d6 = ab5
		goto D
	}
	ab6 = 0
	bcg = m.G1
	bch = *(*int32)(unsafe.Add(a, uint32(bcg)+uint32(_consts[106])))
	bci = m.G5
	bcj = m.Env.PyDict_SetItem(m, bo, bch, bci)
	a = m.M
	if bcj < ab6 {
		d6 = ab6
		goto D
	}
	ab7 = 0
	bck = m.G1
	bcl = *(*int32)(unsafe.Add(a, uint32(bck)+uint32(_consts[107])))
	bcm = m.G5
	bcn = m.Env.PyDict_SetItem(m, bo, bcl, bcm)
	a = m.M
	if bcn < ab7 {
		d6 = ab7
		goto D
	}
	ab8 = 0
	bco = m.G1
	bcp = *(*int32)(unsafe.Add(a, uint32(bco)+uint32(_consts[213])))
	bcq = m.G5
	bcr = m.Env.PyDict_SetItem(m, bo, bcp, bcq)
	a = m.M
	if bcr < ab8 {
		d6 = ab8
		goto D
	}
	ab9 = 0
	bcs = m.G1
	bct = *(*int32)(unsafe.Add(a, uint32(bcs)+uint32(_consts[214])))
	bcu = m.G5
	bcv = m.Env.PyDict_SetItem(m, bo, bct, bcu)
	a = m.M
	if bcv < ab9 {
		d6 = ab9
		goto D
	}
	EW = 0
	bcw = m.G1
	bcx = *(*int32)(unsafe.Add(a, uint32(bcw)+uint32(_consts[135])))
	bcy = m.G5
	bcz = m.Env.PyDict_SetItem(m, bo, bcx, bcy)
	a = m.M
	if bcz < EW {
		d6 = EW
		goto D
	}
	bc = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if bc == 0 {
		d6 = EW
		goto D
	}
	aca = 0
	acb = m.G1
	bcA = *(*int32)(unsafe.Add(a, uint32(acb)+uint32(_consts[93])))
	bcB = *(*int32)(unsafe.Add(a, uint32(acb)+uint32(_consts[108])))
	bcC = m.Env.PyDict_SetItem(m, bc, bcA, bcB)
	a = m.M
	if bcC < aca {
		c1 = aca
		goto w
	}
	acc = 0
	acd = m.G1
	bcD = *(*int32)(unsafe.Add(a, uint32(acd)+uint32(_consts[103])))
	bcE = *(*int32)(unsafe.Add(a, uint32(acd)+uint32(_consts[215])))
	bcF = m.Env.PyDict_SetItem(m, bc, bcD, bcE)
	a = m.M
	if bcF < acc {
		c1 = acc
		goto w
	}
	ace = 0
	acf = m.G1
	bcG = *(*int32)(unsafe.Add(a, uint32(acf)+uint32(_consts[104])))
	bcH = *(*int32)(unsafe.Add(a, uint32(acf)+uint32(_consts[215])))
	bcI = m.Env.PyDict_SetItem(m, bc, bcG, bcH)
	a = m.M
	if bcI < ace {
		c1 = ace
		goto w
	}
	acg = 0
	ach = m.G1
	bcJ = *(*int32)(unsafe.Add(a, uint32(ach)+uint32(_consts[105])))
	bcK = *(*int32)(unsafe.Add(a, uint32(ach)+uint32(_consts[215])))
	bcL = m.Env.PyDict_SetItem(m, bc, bcJ, bcK)
	a = m.M
	if bcL < acg {
		c1 = acg
		goto w
	}
	aci = 0
	acj = m.G1
	bcM = *(*int32)(unsafe.Add(a, uint32(acj)+uint32(_consts[106])))
	bcN = *(*int32)(unsafe.Add(a, uint32(acj)+uint32(_consts[215])))
	bcO = m.Env.PyDict_SetItem(m, bc, bcM, bcN)
	a = m.M
	if bcO < aci {
		c1 = aci
		goto w
	}
	ack = 0
	acl = m.G1
	bcP = *(*int32)(unsafe.Add(a, uint32(acl)+uint32(_consts[107])))
	bcQ = *(*int32)(unsafe.Add(a, uint32(acl)+uint32(_consts[215])))
	bcR = m.Env.PyDict_SetItem(m, bc, bcP, bcQ)
	a = m.M
	if bcR < ack {
		c1 = ack
		goto w
	}
	acm = 0
	acn = m.G1
	bcS = *(*int32)(unsafe.Add(a, uint32(acn)+uint32(_consts[213])))
	bcT = *(*int32)(unsafe.Add(a, uint32(acn)+uint32(_consts[109])))
	bcU = m.Env.PyDict_SetItem(m, bc, bcS, bcT)
	a = m.M
	if bcU < acm {
		c1 = acm
		goto w
	}
	aco = 0
	acp = m.G1
	bcV = *(*int32)(unsafe.Add(a, uint32(acp)+uint32(_consts[214])))
	bcW = *(*int32)(unsafe.Add(a, uint32(acp)+uint32(_consts[109])))
	bcX = m.Env.PyDict_SetItem(m, bc, bcV, bcW)
	a = m.M
	if bcX < aco {
		c1 = aco
		goto w
	}
	acq = 0
	acr = m.G1
	bcY = *(*int32)(unsafe.Add(a, uint32(acr)+uint32(_consts[135])))
	bcZ = *(*int32)(unsafe.Add(a, uint32(acr)+uint32(_consts[108])))
	bc0 = m.Env.PyDict_SetItem(m, bc, bcY, bcZ)
	a = m.M
	if bc0 < acq {
		c1 = acq
		goto w
	}
	acs = 0
	act = m.G1
	bc1 = *(*int32)(unsafe.Add(a, uint32(act)+uint32(_consts[96])))
	bc2 = *(*int32)(unsafe.Add(a, uint32(act)+uint32(_consts[216])))
	bc3 = m.Env.PyDict_SetItem(m, bc, bc1, bc2)
	a = m.M
	if bc3 < acs {
		c1 = acs
		goto w
	}
	zY = 0
	tI = m.G1
	bc4 = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[217])))
	bc5 = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[91])))
	bc6 = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[1])))
	bc7 = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[218])))
	eI = Fn8880(m, tI+861664, zY, bc4, zY, bc5, bc6, bc7)
	a = m.M
	if eI == zY {
		c1 = zY
		goto w
	}
	bc8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eI)+68)) = bo
	acu = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < acu {
		goto xb
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = acu + 1
xb:
	*(*int32)(unsafe.Add(a, uint32(eI)+76)) = bc
	acv = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < acv {
		goto xc
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = acv + 1
xc:
	acw = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < acw {
		goto kJ
	}
	acx = acw + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = acx
	if acx != 0 {
		goto kJ
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
kJ:
	acy = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < acy {
		goto kK
	}
	acz = acy + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = acz
	if acz != 0 {
		goto kK
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
kK:
	acA = 0
	acB = m.G1
	bc9 = *(*int32)(unsafe.Add(a, uint32(acB)+uint32(_consts[1])))
	bda = *(*int32)(unsafe.Add(a, uint32(acB)+uint32(_consts[217])))
	bdb = m.Env.PyDict_SetItem(m, bc9, bda, eI)
	a = m.M
	if !(acA <= bdb) {
		b1 = 0
		b2 = O
		b3 = 1053
		b4 = acA
		b5 = eI
		goto o
	}
	acC = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < acC {
		goto kL
	}
	acD = acC + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = acD
	if acD != 0 {
		goto kL
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
kL:
	acE = 1151
	acF = 0
	zZ = m.G1
	bdc = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[4])))
	acG = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[219])))
	bdd = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[91])))
	bde = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[220])))
	ai = Fn8879(m, acF, bdc, acG, acG, bdd, bde)
	a = m.M
	if ai == acF {
		ce = O
		cf = acE
		goto q
	}
	gS = m.Env.PyDict_New(m)
	a = m.M
	if gS == 0 {
		yU = acE
		yV = ai
		goto aj
	}
	acH = m.G1
	bdf = *(*int32)(unsafe.Add(a, uint32(acH)+uint32(_consts[221])))
	bdg = *(*int32)(unsafe.Add(a, uint32(acH)+uint32(_consts[222])))
	bdh = m.Env.PyDict_SetItem(m, gS, bdf, bdg)
	a = m.M
	if bdh < 0 {
		goto fg
	}
	bdi = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bdj = m.G9
	bdk = m.G1
	acI = *(*int32)(unsafe.Add(a, uint32(bdk)+uint32(_consts[95])))
	if bdi != bdj {
		goto xd
	}
	bdl = m.Env.PyDict_SetItem(m, ai, acI, gS)
	a = m.M
	acJ = bdl
xe:
	if acJ < 0 {
		goto fg
	}
	acK = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < acK {
		goto kM
	}
	acL = acK + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = acL
	if acL != 0 {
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
	acM = 0
	b1 = acM
	b2 = O
	b3 = 1172
	b4 = acM
	b5 = ai
	goto o
xd:
	bdm = m.Env.PyObject_SetItem(m, ai, acI, gS)
	a = m.M
	acJ = bdm
	goto xe
xf:
	acN = m.G1
	bdn = *(*int32)(unsafe.Add(a, uint32(acN)+uint32(_consts[58])))
	bdo = *(*int32)(unsafe.Add(a, uint32(acN)+uint32(_consts[195])))
	bdp = m.Env.PyDict_SetItem(m, dq, bdn, bdo)
	a = m.M
	if bdp < 0 {
		goto aL
	}
	acO = m.G1
	bdq = *(*int32)(unsafe.Add(a, uint32(acO)+uint32(_consts[194])))
	bdr = *(*int32)(unsafe.Add(a, uint32(acO)+uint32(_consts[200])))
	bds = m.Env.PyDict_SetItem(m, dq, bdq, bdr)
	a = m.M
	if bds < 0 {
		goto aL
	}
	acP = m.G1
	bdt = *(*int32)(unsafe.Add(a, uint32(acP)+uint32(_consts[96])))
	bdu = *(*int32)(unsafe.Add(a, uint32(acP)+uint32(_consts[80])))
	bdv = m.Env.PyDict_SetItem(m, dq, bdt, bdu)
	a = m.M
	if bdv < 0 {
		goto aL
	}
	tJ = m.G1
	EX = 0
	bdw = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[223])))
	bdx = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[91])))
	bdy = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[1])))
	bdz = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[224])))
	eJ = Fn8880(m, tJ+861680, EX, bdw, EX, bdx, bdy, bdz)
	a = m.M
	if eJ == EX {
		goto aL
	}
	bdA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eJ)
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
	bdB = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bdC = m.G9
	bdD = m.G1
	acQ = *(*int32)(unsafe.Add(a, uint32(bdD)+uint32(_consts[203])))
	if bdB != bdC {
		goto xg
	}
	bdE = m.Env.PyDict_SetItem(m, ai, acQ, eJ)
	a = m.M
	acR = bdE
xh:
	acS = 0
	if acS <= acR {
		goto xi
	}
	sc = 0
	sd = eJ
	se = 1172
	sf = ai
	sg = acS
	goto ab
xg:
	bdF = m.Env.PyObject_SetItem(m, ai, acQ, eJ)
	a = m.M
	acR = bdF
	goto xh
xi:
	acT = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < acT {
		goto kN
	}
	acU = acT + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = acU
	if acU != 0 {
		goto kN
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
kN:
	dr = m.Env.PyDict_New(m)
	a = m.M
	if dr == 0 {
		acV = 0
		b1 = acV
		b2 = O
		b3 = 1180
		b4 = acV
		b5 = ai
		goto o
	}
	acW = 0
	acX = m.G1
	bdG = *(*int32)(unsafe.Add(a, uint32(acX)+uint32(_consts[192])))
	bdH = *(*int32)(unsafe.Add(a, uint32(acX)+uint32(_consts[205])))
	bdI = m.Env.PyDict_SetItem(m, dr, bdG, bdH)
	a = m.M
	if bdI < acW {
		CH = acW
		goto aM
	}
	acY = 0
	acZ = m.G1
	bdJ = *(*int32)(unsafe.Add(a, uint32(acZ)+uint32(_consts[194])))
	bdK = *(*int32)(unsafe.Add(a, uint32(acZ)+uint32(_consts[74])))
	bdL = m.Env.PyDict_SetItem(m, dr, bdJ, bdK)
	a = m.M
	if bdL < acY {
		CH = acY
		goto aM
	}
	ac0 = 0
	ac1 = m.G1
	bdM = *(*int32)(unsafe.Add(a, uint32(ac1)+uint32(_consts[96])))
	bdN = *(*int32)(unsafe.Add(a, uint32(ac1)+uint32(_consts[195])))
	bdO = m.Env.PyDict_SetItem(m, dr, bdM, bdN)
	a = m.M
	if bdO < ac0 {
		CH = ac0
		goto aM
	}
	z0 = 0
	tL = m.G1
	bdP = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[225])))
	bdQ = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[91])))
	bdR = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[1])))
	bdS = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[226])))
	eK = Fn8880(m, tL+861696, z0, bdP, z0, bdQ, bdR, bdS)
	a = m.M
	if eK == z0 {
		CH = z0
		goto aM
	}
	bdT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eK)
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
	bdU = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bdV = m.G9
	bdW = m.G1
	ac2 = *(*int32)(unsafe.Add(a, uint32(bdW)+uint32(_consts[198])))
	if bdU != bdV {
		goto xj
	}
	bdX = m.Env.PyDict_SetItem(m, ai, ac2, eK)
	a = m.M
	ac3 = bdX
xk:
	ac4 = 0
	if ac4 <= ac3 {
		goto xl
	}
	tN = 0
	c = eK
	d = b
	e = tN
	f = ac4
	g = 1180
	h = ai
	i = tN
	j = tN
	k = tN
	l = tN
	goto a
xj:
	bdY = m.Env.PyObject_SetItem(m, ai, ac2, eK)
	a = m.M
	ac3 = bdY
	goto xk
xl:
	ac5 = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < ac5 {
		goto kO
	}
	ac6 = ac5 + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = ac6
	if ac6 != 0 {
		goto kO
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
kO:
	gT = m.Env.PyDict_New(m)
	a = m.M
	if gT == 0 {
		ac7 = 0
		b1 = ac7
		b2 = O
		b3 = 1186
		b4 = ac7
		b5 = ai
		goto o
	}
	ac8 = m.G1
	bdZ = *(*int32)(unsafe.Add(a, uint32(ac8)+uint32(_consts[96])))
	bd0 = *(*int32)(unsafe.Add(a, uint32(ac8)+uint32(_consts[97])))
	bd1 = m.Env.PyDict_SetItem(m, gT, bdZ, bd0)
	a = m.M
	if bd1 < 0 {
		goto fh
	}
	tO = m.G1
	EY = 0
	bd2 = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[227])))
	bd3 = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[91])))
	bd4 = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[1])))
	bd5 = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[228])))
	eL = Fn8880(m, tO+861712, EY, bd2, EY, bd3, bd4, bd5)
	a = m.M
	if eL == EY {
		goto fh
	}
	bd6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eL)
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
	bd7 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bd8 = m.G9
	bd9 = m.G1
	ac9 = *(*int32)(unsafe.Add(a, uint32(bd9)+uint32(_consts[100])))
	if bd7 != bd8 {
		goto xm
	}
	bea = m.Env.PyDict_SetItem(m, ai, ac9, eL)
	a = m.M
	ada = bea
xn:
	adb = 0
	if adb <= ada {
		goto xo
	}
	sc = 0
	sd = eL
	se = 1186
	sf = ai
	sg = adb
	goto ab
xm:
	beb = m.Env.PyObject_SetItem(m, ai, ac9, eL)
	a = m.M
	ada = beb
	goto xn
xo:
	adc = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < adc {
		goto kP
	}
	add = adc + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = add
	if add != 0 {
		goto kP
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
kP:
	ade = m.G1
	bec = *(*int32)(unsafe.Add(a, uint32(ade)+uint32(_consts[4])))
	bed = *(*int32)(unsafe.Add(a, uint32(ade)+uint32(_consts[219])))
	bee = m.G8
	cy = Fn8881(m, bee, bed, bec, ai)
	a = m.M
	if cy == 0 {
		adf = 0
		b1 = adf
		b2 = O
		b3 = 1151
		b4 = adf
		b5 = ai
		goto o
	}
	bef = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cy)
	a = m.M
	tQ = 1150
	EZ = 0
	beg = m.G1
	beh = *(*int32)(unsafe.Add(a, uint32(beg)+uint32(_consts[17])))
	gU = Fn8875(m, beh)
	a = m.M
	if gU == EZ {
		CD = cy
		CE = tQ
		CF = ai
		CG = EZ
		goto aN
	}
	bei = m.G1
	adg = *(*int32)(unsafe.Add(a, uint32(bei)+uint32(_consts[101])))
	bej = *(*int32)(unsafe.Add(a, uint32(gU)+4))
	adh = *(*int32)(unsafe.Add(a, uint32(bej)+72))
	if adh == 0 {
		goto xp
	}
	bek = m.T0[adh].(func(*base.Module, int32, int32) int32)(m, gU, adg)
	a = m.M
	jb = bek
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
	bel = m.Env.PyObject_GetAttr(m, gU, adg)
	a = m.M
	jb = bel
	goto xq
xr:
	adi = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < adi {
		goto kQ
	}
	adj = adi + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = adj
	if adj != 0 {
		goto kQ
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
kQ:
	bem = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bem
	E0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E0
	ben = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(ben)+uint32(_consts[229])))
	if jc == 0 {
		sc = E0
		sd = cy
		se = tQ
		sf = ai
		sg = jb
		goto ab
	}
	adk = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < adk {
		goto xs
	}
	*(*int32)(unsafe.Add(a, uint32(jc))) = adk + 1
xs:
	tS = m.Env.PyObject_Vectorcall(m, jb, b+68, int32(-2147483648), jc)
	a = m.M
	adl = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < adl {
		goto kR
	}
	adm = adl + -1
	*(*int32)(unsafe.Add(a, uint32(jc))) = adm
	if adm != 0 {
		goto kR
	}
	m.Env.X_Py_Dealloc(m, jc)
	a = m.M
kR:
	adn = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < adn {
		goto kS
	}
	ado = adn + -1
	*(*int32)(unsafe.Add(a, uint32(jb))) = ado
	if ado != 0 {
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
	adp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = adp
	n3 = Fn8876(m, tS, b+68, -2147483647)
	a = m.M
	adq = *(*int32)(unsafe.Add(a, uint32(tS)))
	if 1073741823 < adq {
		goto kT
	}
	adr = adq + -1
	*(*int32)(unsafe.Add(a, uint32(tS))) = adr
	if adr != 0 {
		goto kT
	}
	m.Env.X_Py_Dealloc(m, tS)
	a = m.M
kT:
	if n3 == 0 {
		CD = cy
		CE = tQ
		CF = ai
		CG = adp
		goto aN
	}
	ads = 0
	adt = m.G1
	beo = *(*int32)(unsafe.Add(a, uint32(adt)+uint32(_consts[1])))
	bep = *(*int32)(unsafe.Add(a, uint32(adt)+uint32(_consts[219])))
	beq = m.Env.PyDict_SetItem(m, beo, bep, n3)
	a = m.M
	if !(ads <= beq) {
		sc = n3
		sd = cy
		se = 1151
		sf = ai
		sg = ads
		goto ab
	}
	adu = *(*int32)(unsafe.Add(a, uint32(n3)))
	if 1073741823 < adu {
		goto kU
	}
	adv = adu + -1
	*(*int32)(unsafe.Add(a, uint32(n3))) = adv
	if adv != 0 {
		goto kU
	}
	m.Env.X_Py_Dealloc(m, n3)
	a = m.M
kU:
	adw = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < adw {
		goto kV
	}
	adx = adw + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = adx
	if adx != 0 {
		goto kV
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
kV:
	ady = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ady {
		goto kW
	}
	adz = ady + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = adz
	if adz != 0 {
		goto kW
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
kW:
	adA = 1190
	ber = m.G1
	bes = *(*int32)(unsafe.Add(a, uint32(ber)+uint32(_consts[41])))
	ds = Fn8875(m, bes)
	a = m.M
	if ds == 0 {
		ce = O
		cf = adA
		goto q
	}
	bet = m.G1
	beu = *(*int32)(unsafe.Add(a, uint32(bet)+uint32(_consts[49])))
	gV = Fn8875(m, beu)
	a = m.M
	if gV == 0 {
		yU = adA
		yV = ds
		goto aj
	}
	E1 = 1190
	bev = m.G1
	bew = *(*int32)(unsafe.Add(a, uint32(bev)+uint32(_consts[219])))
	tT = Fn8875(m, bew)
	a = m.M
	if tT == 0 {
		La = gV
		Lb = E1
		Lc = ds
		goto bY
	}
	E2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E2
	bex = m.G1
	bey = *(*int32)(unsafe.Add(a, uint32(bex)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bey
	n4 = Fn8876(m, tT, b+68, -2147483647)
	a = m.M
	adB = *(*int32)(unsafe.Add(a, uint32(tT)))
	if 1073741823 < adB {
		goto kX
	}
	adC = adB + -1
	*(*int32)(unsafe.Add(a, uint32(tT))) = adC
	if adC != 0 {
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
	adD = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < adD {
		goto kY
	}
	adE = adD + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = adE
	if adE != 0 {
		goto kY
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
kY:
	adF = *(*int32)(unsafe.Add(a, uint32(n4)))
	if 1073741823 < adF {
		goto kZ
	}
	adG = adF + -1
	*(*int32)(unsafe.Add(a, uint32(n4))) = adG
	if adG != 0 {
		goto kZ
	}
	m.Env.X_Py_Dealloc(m, n4)
	a = m.M
kZ:
	n6 = Fn8882(m, ds, n5)
	a = m.M
	if n6 == 0 {
		yO = 0
		yP = n5
		yQ = 1190
		yR = ds
		goto ak
	}
	adH = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < adH {
		goto k0
	}
	adI = adH + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = adI
	if adI != 0 {
		goto k0
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
k0:
	adJ = *(*int32)(unsafe.Add(a, uint32(n5)))
	if 1073741823 < adJ {
		goto k1
	}
	adK = adJ + -1
	*(*int32)(unsafe.Add(a, uint32(n5))) = adK
	if adK != 0 {
		goto k1
	}
	m.Env.X_Py_Dealloc(m, n5)
	a = m.M
k1:
	adL = 0
	adM = m.G1
	bez = *(*int32)(unsafe.Add(a, uint32(adM)+uint32(_consts[1])))
	beA = *(*int32)(unsafe.Add(a, uint32(adM)+uint32(_consts[231])))
	beB = m.Env.PyDict_SetItem(m, bez, beA, n6)
	a = m.M
	if !(adL <= beB) {
		n7 = 0
		c = n6
		d = b
		e = n7
		f = adL
		g = 1190
		h = n7
		i = n7
		j = n7
		k = n7
		l = n7
		goto a
	}
	adN = *(*int32)(unsafe.Add(a, uint32(n6)))
	if 1073741823 < adN {
		goto k2
	}
	adO = adN + -1
	*(*int32)(unsafe.Add(a, uint32(n6))) = adO
	if adO != 0 {
		goto k2
	}
	m.Env.X_Py_Dealloc(m, n6)
	a = m.M
k2:
	beC = m.G1
	beD = *(*int32)(unsafe.Add(a, uint32(beC)+uint32(_consts[41])))
	jd = Fn8875(m, beD)
	a = m.M
	if jd == 0 {
		bF = O
		bG = 1204
		bH = 0
		goto l
	}
	adP = 1204
	beE = m.G1
	beF = *(*int32)(unsafe.Add(a, uint32(beE)+uint32(_consts[49])))
	je = Fn8875(m, beF)
	a = m.M
	if je == 0 {
		aQR = 0
		goto fj
	}
	beG = m.G1
	beH = *(*int32)(unsafe.Add(a, uint32(beG)+uint32(_consts[219])))
	tU = Fn8875(m, beH)
	a = m.M
	if tU == 0 {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	beI = m.G1
	beJ = *(*int32)(unsafe.Add(a, uint32(beI)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = beJ
	n8 = Fn8876(m, tU, b+68, -2147483647)
	a = m.M
	adQ = *(*int32)(unsafe.Add(a, uint32(tU)))
	if 1073741823 < adQ {
		goto k3
	}
	adR = adQ + -1
	*(*int32)(unsafe.Add(a, uint32(tU))) = adR
	if adR != 0 {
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
		aQT = 0
		aQU = je
		aQV = n8
		goto fi
	}
	adS = *(*int32)(unsafe.Add(a, uint32(je)))
	if 1073741823 < adS {
		goto k4
	}
	adT = adS + -1
	*(*int32)(unsafe.Add(a, uint32(je))) = adT
	if adT != 0 {
		goto k4
	}
	m.Env.X_Py_Dealloc(m, je)
	a = m.M
k4:
	adU = *(*int32)(unsafe.Add(a, uint32(n8)))
	if 1073741823 < adU {
		goto k5
	}
	adV = adU + -1
	*(*int32)(unsafe.Add(a, uint32(n8))) = adV
	if adV != 0 {
		goto k5
	}
	m.Env.X_Py_Dealloc(m, n8)
	a = m.M
k5:
	oa = Fn8882(m, jd, n9)
	a = m.M
	if oa == 0 {
		ob = 0
		c = jd
		d = b
		e = n9
		f = ob
		g = adP
		h = ob
		i = ob
		j = ob
		k = ob
		l = ob
		goto a
	}
	adW = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < adW {
		goto k6
	}
	adX = adW + -1
	*(*int32)(unsafe.Add(a, uint32(jd))) = adX
	if adX != 0 {
		goto k6
	}
	m.Env.X_Py_Dealloc(m, jd)
	a = m.M
k6:
	adY = *(*int32)(unsafe.Add(a, uint32(n9)))
	if 1073741823 < adY {
		goto k7
	}
	adZ = adY + -1
	*(*int32)(unsafe.Add(a, uint32(n9))) = adZ
	if adZ != 0 {
		goto k7
	}
	m.Env.X_Py_Dealloc(m, n9)
	a = m.M
k7:
	ad0 = 0
	ad1 = m.G1
	beK = *(*int32)(unsafe.Add(a, uint32(ad1)+uint32(_consts[1])))
	beL = *(*int32)(unsafe.Add(a, uint32(ad1)+uint32(_consts[233])))
	beM = m.Env.PyDict_SetItem(m, beK, beL, oa)
	a = m.M
	if !(ad0 <= beM) {
		b1 = 0
		b2 = O
		b3 = 1204
		b4 = ad0
		b5 = oa
		goto o
	}
	ad2 = *(*int32)(unsafe.Add(a, uint32(oa)))
	if 1073741823 < ad2 {
		goto k8
	}
	ad3 = ad2 + -1
	*(*int32)(unsafe.Add(a, uint32(oa))) = ad3
	if ad3 != 0 {
		goto k8
	}
	m.Env.X_Py_Dealloc(m, oa)
	a = m.M
k8:
	E3 = 1218
	beN = m.G1
	beO = *(*int32)(unsafe.Add(a, uint32(beN)+uint32(_consts[41])))
	eM = Fn8875(m, beO)
	a = m.M
	if eM == 0 {
		ce = O
		cf = E3
		goto q
	}
	beP = m.G1
	beQ = *(*int32)(unsafe.Add(a, uint32(beP)+uint32(_consts[49])))
	jf = Fn8875(m, beQ)
	a = m.M
	if jf == 0 {
		yU = E3
		yV = eM
		goto aj
	}
	beR = m.G1
	beS = *(*int32)(unsafe.Add(a, uint32(beR)+uint32(_consts[219])))
	tV = Fn8875(m, beS)
	a = m.M
	if tV == 0 {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	beT = m.G1
	beU = *(*int32)(unsafe.Add(a, uint32(beT)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = beU
	oc = Fn8876(m, tV, b+68, -2147483647)
	a = m.M
	ad4 = *(*int32)(unsafe.Add(a, uint32(tV)))
	if 1073741823 < ad4 {
		goto k9
	}
	ad5 = ad4 + -1
	*(*int32)(unsafe.Add(a, uint32(tV))) = ad5
	if ad5 != 0 {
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
	ad6 = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < ad6 {
		goto la
	}
	ad7 = ad6 + -1
	*(*int32)(unsafe.Add(a, uint32(jf))) = ad7
	if ad7 != 0 {
		goto la
	}
	m.Env.X_Py_Dealloc(m, jf)
	a = m.M
la:
	ad8 = *(*int32)(unsafe.Add(a, uint32(oc)))
	if 1073741823 < ad8 {
		goto lb
	}
	ad9 = ad8 + -1
	*(*int32)(unsafe.Add(a, uint32(oc))) = ad9
	if ad9 != 0 {
		goto lb
	}
	m.Env.X_Py_Dealloc(m, oc)
	a = m.M
lb:
	oe = Fn8882(m, eM, od)
	a = m.M
	if oe == 0 {
		La = od
		Lb = 1218
		Lc = eM
		goto bY
	}
	aea = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < aea {
		goto lc
	}
	aeb = aea + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = aeb
	if aeb != 0 {
		goto lc
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
lc:
	aec = *(*int32)(unsafe.Add(a, uint32(od)))
	if 1073741823 < aec {
		goto ld
	}
	aed = aec + -1
	*(*int32)(unsafe.Add(a, uint32(od))) = aed
	if aed != 0 {
		goto ld
	}
	m.Env.X_Py_Dealloc(m, od)
	a = m.M
ld:
	aee = 0
	aef = m.G1
	beV = *(*int32)(unsafe.Add(a, uint32(aef)+uint32(_consts[1])))
	beW = *(*int32)(unsafe.Add(a, uint32(aef)+uint32(_consts[235])))
	beX = m.Env.PyDict_SetItem(m, beV, beW, oe)
	a = m.M
	if !(aee <= beX) {
		of = 0
		c = oe
		d = b
		e = of
		f = aee
		g = 1218
		h = of
		i = of
		j = of
		k = of
		l = of
		goto a
	}
	aeg = *(*int32)(unsafe.Add(a, uint32(oe)))
	if 1073741823 < aeg {
		goto le
	}
	aeh = aeg + -1
	*(*int32)(unsafe.Add(a, uint32(oe))) = aeh
	if aeh != 0 {
		goto le
	}
	m.Env.X_Py_Dealloc(m, oe)
	a = m.M
le:
	beY = m.G1
	beZ = *(*int32)(unsafe.Add(a, uint32(beY)+uint32(_consts[41])))
	eN = Fn8875(m, beZ)
	a = m.M
	if eN == 0 {
		bF = O
		bG = 1232
		bH = 0
		goto l
	}
	be0 = m.G1
	be1 = *(*int32)(unsafe.Add(a, uint32(be0)+uint32(_consts[49])))
	gW = Fn8875(m, be1)
	a = m.M
	if gW != 0 {
		goto xt
	}
	aep = 0
	aeq = 1232
xu:
	oj = 0
	c = eN
	d = b
	e = oj
	f = aep
	g = aeq
	h = oj
	i = oj
	j = oj
	k = oj
	l = oj
	goto a
xv:
	aer = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < aer {
		goto lf
	}
	aes = aer + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = aes
	if aes != 0 {
		goto lf
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
lf:
	aet = *(*int32)(unsafe.Add(a, uint32(oh)))
	if 1073741823 < aet {
		goto lg
	}
	aeu = aet + -1
	*(*int32)(unsafe.Add(a, uint32(oh))) = aeu
	if aeu != 0 {
		goto lg
	}
	m.Env.X_Py_Dealloc(m, oh)
	a = m.M
lg:
	aev = 0
	aew = m.G1
	be6 = *(*int32)(unsafe.Add(a, uint32(aew)+uint32(_consts[1])))
	be7 = *(*int32)(unsafe.Add(a, uint32(aew)+uint32(_consts[236])))
	be8 = m.Env.PyDict_SetItem(m, be6, be7, oi)
	a = m.M
	if aev <= be8 {
		goto xw
	}
	b1 = 0
	b2 = O
	b3 = 1232
	b4 = aev
	b5 = oi
	goto o
xt:
	E4 = 1232
	be2 = m.G1
	be3 = *(*int32)(unsafe.Add(a, uint32(be2)+uint32(_consts[219])))
	tX = Fn8875(m, be3)
	a = m.M
	if tX == 0 {
		aei = 0
		Df = eN
		Dg = gW
		Dh = E4
		Di = aei
		Dj = aei
		goto bH
	}
	E5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E5
	be4 = m.G1
	be5 = *(*int32)(unsafe.Add(a, uint32(be4)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be5
	og = Fn8876(m, tX, b+68, -2147483647)
	a = m.M
	aej = *(*int32)(unsafe.Add(a, uint32(tX)))
	if 1073741823 < aej {
		goto lh
	}
	aek = aej + -1
	*(*int32)(unsafe.Add(a, uint32(tX))) = aek
	if aek != 0 {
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
	ael = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < ael {
		goto li
	}
	aem = ael + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = aem
	if aem != 0 {
		goto li
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
li:
	aen = *(*int32)(unsafe.Add(a, uint32(og)))
	if 1073741823 < aen {
		goto lj
	}
	aeo = aen + -1
	*(*int32)(unsafe.Add(a, uint32(og))) = aeo
	if aeo != 0 {
		goto lj
	}
	m.Env.X_Py_Dealloc(m, og)
	a = m.M
lj:
	oi = Fn8882(m, eN, oh)
	a = m.M
	if oi != 0 {
		goto xv
	}
	aep = oh
	aeq = 1232
	goto xu
xw:
	aex = *(*int32)(unsafe.Add(a, uint32(oi)))
	if 1073741823 < aex {
		goto lk
	}
	aey = aex + -1
	*(*int32)(unsafe.Add(a, uint32(oi))) = aey
	if aey != 0 {
		goto lk
	}
	m.Env.X_Py_Dealloc(m, oi)
	a = m.M
lk:
	aez = 1246
	be9 = m.G1
	bfa = *(*int32)(unsafe.Add(a, uint32(be9)+uint32(_consts[41])))
	eO = Fn8875(m, bfa)
	a = m.M
	if eO == 0 {
		ce = O
		cf = aez
		goto q
	}
	bfb = m.G1
	bfc = *(*int32)(unsafe.Add(a, uint32(bfb)+uint32(_consts[49])))
	jg = Fn8875(m, bfc)
	a = m.M
	if jg == 0 {
		yU = aez
		yV = eO
		goto aj
	}
	bfd = m.G1
	bfe = *(*int32)(unsafe.Add(a, uint32(bfd)+uint32(_consts[219])))
	tZ = Fn8875(m, bfe)
	a = m.M
	if tZ == 0 {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bff = m.G1
	bfg = *(*int32)(unsafe.Add(a, uint32(bff)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bfg
	ok = Fn8876(m, tZ, b+68, -2147483647)
	a = m.M
	aeA = *(*int32)(unsafe.Add(a, uint32(tZ)))
	if 1073741823 < aeA {
		goto ll
	}
	aeB = aeA + -1
	*(*int32)(unsafe.Add(a, uint32(tZ))) = aeB
	if aeB != 0 {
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
	aeC = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < aeC {
		goto lm
	}
	aeD = aeC + -1
	*(*int32)(unsafe.Add(a, uint32(jg))) = aeD
	if aeD != 0 {
		goto lm
	}
	m.Env.X_Py_Dealloc(m, jg)
	a = m.M
lm:
	aeE = *(*int32)(unsafe.Add(a, uint32(ok)))
	if 1073741823 < aeE {
		goto ln
	}
	aeF = aeE + -1
	*(*int32)(unsafe.Add(a, uint32(ok))) = aeF
	if aeF != 0 {
		goto ln
	}
	m.Env.X_Py_Dealloc(m, ok)
	a = m.M
ln:
	om = Fn8882(m, eO, ol)
	a = m.M
	if om == 0 {
		E6 = 0
		aSh = E6
		aSi = O
		aSj = E6
		aSk = 1246
		aSl = E6
		aSm = ol
		aSn = eO
		goto eR
	}
	aeG = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < aeG {
		goto lo
	}
	aeH = aeG + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = aeH
	if aeH != 0 {
		goto lo
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
lo:
	aeI = *(*int32)(unsafe.Add(a, uint32(ol)))
	if 1073741823 < aeI {
		goto lp
	}
	aeJ = aeI + -1
	*(*int32)(unsafe.Add(a, uint32(ol))) = aeJ
	if aeJ != 0 {
		goto lp
	}
	m.Env.X_Py_Dealloc(m, ol)
	a = m.M
lp:
	aeK = 0
	aeL = m.G1
	bfh = *(*int32)(unsafe.Add(a, uint32(aeL)+uint32(_consts[1])))
	bfi = *(*int32)(unsafe.Add(a, uint32(aeL)+uint32(_consts[239])))
	bfj = m.Env.PyDict_SetItem(m, bfh, bfi, om)
	a = m.M
	if !(aeK <= bfj) {
		on = 0
		c = om
		d = b
		e = on
		f = aeK
		g = 1246
		h = on
		i = on
		j = on
		k = on
		l = on
		goto a
	}
	aeM = *(*int32)(unsafe.Add(a, uint32(om)))
	if 1073741823 < aeM {
		goto lq
	}
	aeN = aeM + -1
	*(*int32)(unsafe.Add(a, uint32(om))) = aeN
	if aeN != 0 {
		goto lq
	}
	m.Env.X_Py_Dealloc(m, om)
	a = m.M
lq:
	bfk = m.G1
	bfl = *(*int32)(unsafe.Add(a, uint32(bfk)+uint32(_consts[41])))
	jh = Fn8875(m, bfl)
	a = m.M
	if jh == 0 {
		bF = O
		bG = 1260
		bH = 0
		goto l
	}
	bfm = m.G1
	bfn = *(*int32)(unsafe.Add(a, uint32(bfm)+uint32(_consts[49])))
	gX = Fn8875(m, bfn)
	a = m.M
	if gX == 0 {
		E7 = 0
		Cy = E7
		Cz = E7
		CA = E7
		goto aO
	}
	bfo = m.G1
	bfp = *(*int32)(unsafe.Add(a, uint32(bfo)+uint32(_consts[219])))
	t1 = Fn8875(m, bfp)
	a = m.M
	if t1 == 0 {
		aeO = 0
		Cy = gX
		Cz = aeO
		CA = aeO
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bfq = m.G1
	bfr = *(*int32)(unsafe.Add(a, uint32(bfq)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bfr
	oo = Fn8876(m, t1, b+68, -2147483647)
	a = m.M
	aeP = *(*int32)(unsafe.Add(a, uint32(t1)))
	if 1073741823 < aeP {
		goto lr
	}
	aeQ = aeP + -1
	*(*int32)(unsafe.Add(a, uint32(t1))) = aeQ
	if aeQ != 0 {
		goto lr
	}
	m.Env.X_Py_Dealloc(m, t1)
	a = m.M
lr:
	if oo == 0 {
		aeR = 0
		Cy = gX
		Cz = aeR
		CA = aeR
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
	aeS = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < aeS {
		goto ls
	}
	aeT = aeS + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = aeT
	if aeT != 0 {
		goto ls
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
ls:
	aeU = *(*int32)(unsafe.Add(a, uint32(oo)))
	if 1073741823 < aeU {
		goto lt
	}
	aeV = aeU + -1
	*(*int32)(unsafe.Add(a, uint32(oo))) = aeV
	if aeV != 0 {
		goto lt
	}
	m.Env.X_Py_Dealloc(m, oo)
	a = m.M
lt:
	oq = Fn8882(m, jh, op)
	a = m.M
	if oq == 0 {
		aeW = 0
		Df = jh
		Dg = op
		Dh = 1260
		Di = aeW
		Dj = aeW
		goto bH
	}
	aeX = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < aeX {
		goto lu
	}
	aeY = aeX + -1
	*(*int32)(unsafe.Add(a, uint32(jh))) = aeY
	if aeY != 0 {
		goto lu
	}
	m.Env.X_Py_Dealloc(m, jh)
	a = m.M
lu:
	aeZ = *(*int32)(unsafe.Add(a, uint32(op)))
	if 1073741823 < aeZ {
		goto lv
	}
	ae0 = aeZ + -1
	*(*int32)(unsafe.Add(a, uint32(op))) = ae0
	if ae0 != 0 {
		goto lv
	}
	m.Env.X_Py_Dealloc(m, op)
	a = m.M
lv:
	ae1 = 0
	ae2 = m.G1
	bfs = *(*int32)(unsafe.Add(a, uint32(ae2)+uint32(_consts[1])))
	bft = *(*int32)(unsafe.Add(a, uint32(ae2)+uint32(_consts[241])))
	bfu = m.Env.PyDict_SetItem(m, bfs, bft, oq)
	a = m.M
	if !(ae1 <= bfu) {
		b1 = 0
		b2 = O
		b3 = 1260
		b4 = ae1
		b5 = oq
		goto o
	}
	ae3 = *(*int32)(unsafe.Add(a, uint32(oq)))
	if 1073741823 < ae3 {
		goto lw
	}
	ae4 = ae3 + -1
	*(*int32)(unsafe.Add(a, uint32(oq))) = ae4
	if ae4 != 0 {
		goto lw
	}
	m.Env.X_Py_Dealloc(m, oq)
	a = m.M
lw:
	ae5 = 1274
	bfv = m.G1
	bfw = *(*int32)(unsafe.Add(a, uint32(bfv)+uint32(_consts[41])))
	dt = Fn8875(m, bfw)
	a = m.M
	if dt == 0 {
		ce = O
		cf = ae5
		goto q
	}
	bfx = m.G1
	bfy = *(*int32)(unsafe.Add(a, uint32(bfx)+uint32(_consts[49])))
	gY = Fn8875(m, bfy)
	a = m.M
	if gY == 0 {
		yU = ae5
		yV = dt
		goto aj
	}
	E8 = 1274
	bfz = m.G1
	bfA = *(*int32)(unsafe.Add(a, uint32(bfz)+uint32(_consts[219])))
	t2 = Fn8875(m, bfA)
	a = m.M
	if t2 == 0 {
		La = gY
		Lb = E8
		Lc = dt
		goto bY
	}
	E9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E9
	bfB = m.G1
	bfC = *(*int32)(unsafe.Add(a, uint32(bfB)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bfC
	or = Fn8876(m, t2, b+68, -2147483647)
	a = m.M
	ae6 = *(*int32)(unsafe.Add(a, uint32(t2)))
	if 1073741823 < ae6 {
		goto lx
	}
	ae7 = ae6 + -1
	*(*int32)(unsafe.Add(a, uint32(t2))) = ae7
	if ae7 != 0 {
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
	ae8 = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < ae8 {
		goto ly
	}
	ae9 = ae8 + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = ae9
	if ae9 != 0 {
		goto ly
	}
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
ly:
	afa = *(*int32)(unsafe.Add(a, uint32(or)))
	if 1073741823 < afa {
		goto lz
	}
	afb = afa + -1
	*(*int32)(unsafe.Add(a, uint32(or))) = afb
	if afb != 0 {
		goto lz
	}
	m.Env.X_Py_Dealloc(m, or)
	a = m.M
lz:
	ot = Fn8882(m, dt, os)
	a = m.M
	if ot == 0 {
		yO = 0
		yP = os
		yQ = 1274
		yR = dt
		goto ak
	}
	afc = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < afc {
		goto lA
	}
	afd = afc + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = afd
	if afd != 0 {
		goto lA
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
lA:
	afe = *(*int32)(unsafe.Add(a, uint32(os)))
	if 1073741823 < afe {
		goto lB
	}
	aff = afe + -1
	*(*int32)(unsafe.Add(a, uint32(os))) = aff
	if aff != 0 {
		goto lB
	}
	m.Env.X_Py_Dealloc(m, os)
	a = m.M
lB:
	afg = 0
	afh = m.G1
	bfD = *(*int32)(unsafe.Add(a, uint32(afh)+uint32(_consts[1])))
	bfE = *(*int32)(unsafe.Add(a, uint32(afh)+uint32(_consts[243])))
	bfF = m.Env.PyDict_SetItem(m, bfD, bfE, ot)
	a = m.M
	if !(afg <= bfF) {
		ou = 0
		c = ot
		d = b
		e = ou
		f = afg
		g = 1274
		h = ou
		i = ou
		j = ou
		k = ou
		l = ou
		goto a
	}
	afi = *(*int32)(unsafe.Add(a, uint32(ot)))
	if 1073741823 < afi {
		goto lC
	}
	afj = afi + -1
	*(*int32)(unsafe.Add(a, uint32(ot))) = afj
	if afj != 0 {
		goto lC
	}
	m.Env.X_Py_Dealloc(m, ot)
	a = m.M
lC:
	Fa = 0
	Fb = m.G1
	bfG = *(*int32)(unsafe.Add(a, uint32(Fb)+uint32(_consts[4])))
	afk = *(*int32)(unsafe.Add(a, uint32(Fb)+uint32(_consts[244])))
	bfH = *(*int32)(unsafe.Add(a, uint32(Fb)+uint32(_consts[91])))
	C = Fn8879(m, Fa, bfG, afk, afk, bfH, Fa)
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
		K9 = z1
		goto bZ
	}
	afl = m.G1
	bfI = *(*int32)(unsafe.Add(a, uint32(afl)+uint32(_consts[245])))
	bfJ = *(*int32)(unsafe.Add(a, uint32(afl)+uint32(_consts[246])))
	bfK = m.Env.PyDict_SetItem(m, gZ, bfI, bfJ)
	a = m.M
	if bfK < 0 {
		goto fo
	}
	bfL = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bfM = m.G9
	bfN = m.G1
	afm = *(*int32)(unsafe.Add(a, uint32(bfN)+uint32(_consts[95])))
	if bfL != bfM {
		goto xx
	}
	bfO = m.Env.PyDict_SetItem(m, C, afm, gZ)
	a = m.M
	afn = bfO
xy:
	if afn < 0 {
		goto fo
	}
	afo = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < afo {
		goto lD
	}
	afp = afo + -1
	*(*int32)(unsafe.Add(a, uint32(gZ))) = afp
	if afp != 0 {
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
	bfP = m.Env.PyObject_SetItem(m, C, afm, gZ)
	a = m.M
	afn = bfP
	goto xy
xz:
	afq = m.G1
	bfQ = *(*int32)(unsafe.Add(a, uint32(afq)+uint32(_consts[58])))
	bfR = *(*int32)(unsafe.Add(a, uint32(afq)+uint32(_consts[195])))
	bfS = m.Env.PyDict_SetItem(m, du, bfQ, bfR)
	a = m.M
	if bfS < 0 {
		goto aP
	}
	afr = m.G1
	bfT = *(*int32)(unsafe.Add(a, uint32(afr)+uint32(_consts[194])))
	bfU = *(*int32)(unsafe.Add(a, uint32(afr)+uint32(_consts[200])))
	bfV = m.Env.PyDict_SetItem(m, du, bfT, bfU)
	a = m.M
	if bfV < 0 {
		goto aP
	}
	afs = m.G1
	bfW = *(*int32)(unsafe.Add(a, uint32(afs)+uint32(_consts[96])))
	bfX = *(*int32)(unsafe.Add(a, uint32(afs)+uint32(_consts[80])))
	bfY = m.Env.PyDict_SetItem(m, du, bfW, bfX)
	a = m.M
	if bfY < 0 {
		goto aP
	}
	t3 = m.G1
	Fc = 0
	bfZ = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[247])))
	bf0 = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[91])))
	bf1 = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[1])))
	bf2 = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[248])))
	eP = Fn8880(m, t3+861728, Fc, bfZ, Fc, bf0, bf1, bf2)
	a = m.M
	if eP == Fc {
		goto aP
	}
	bf3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eP)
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
	bf4 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bf5 = m.G9
	bf6 = m.G1
	aft = *(*int32)(unsafe.Add(a, uint32(bf6)+uint32(_consts[203])))
	if bf4 != bf5 {
		goto xA
	}
	bf7 = m.Env.PyDict_SetItem(m, C, aft, eP)
	a = m.M
	afu = bf7
xB:
	if 0 <= afu {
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
	bf8 = m.Env.PyObject_SetItem(m, C, aft, eP)
	a = m.M
	afu = bf8
	goto xB
xC:
	afv = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < afv {
		goto lE
	}
	afw = afv + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = afw
	if afw != 0 {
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
	afx = m.G1
	bf9 = *(*int32)(unsafe.Add(a, uint32(afx)+uint32(_consts[192])))
	bga = *(*int32)(unsafe.Add(a, uint32(afx)+uint32(_consts[205])))
	bgb = m.Env.PyDict_SetItem(m, dv, bf9, bga)
	a = m.M
	if bgb < 0 {
		goto aQ
	}
	afy = m.G1
	bgc = *(*int32)(unsafe.Add(a, uint32(afy)+uint32(_consts[194])))
	bgd = *(*int32)(unsafe.Add(a, uint32(afy)+uint32(_consts[74])))
	bge = m.Env.PyDict_SetItem(m, dv, bgc, bgd)
	a = m.M
	if bge < 0 {
		goto aQ
	}
	afz = m.G1
	bgf = *(*int32)(unsafe.Add(a, uint32(afz)+uint32(_consts[96])))
	bgg = *(*int32)(unsafe.Add(a, uint32(afz)+uint32(_consts[195])))
	bgh = m.Env.PyDict_SetItem(m, dv, bgf, bgg)
	a = m.M
	if bgh < 0 {
		goto aQ
	}
	t5 = m.G1
	Fd = 0
	bgi = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[249])))
	bgj = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[91])))
	bgk = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[1])))
	bgl = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[250])))
	eQ = Fn8880(m, t5+861744, Fd, bgi, Fd, bgj, bgk, bgl)
	a = m.M
	if eQ == Fd {
		goto aQ
	}
	bgm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eQ)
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
	bgn = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bgo = m.G9
	bgp = m.G1
	afA = *(*int32)(unsafe.Add(a, uint32(bgp)+uint32(_consts[198])))
	if bgn != bgo {
		goto xD
	}
	bgq = m.Env.PyDict_SetItem(m, C, afA, eQ)
	a = m.M
	afB = bgq
xE:
	if 0 <= afB {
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
	bgr = m.Env.PyObject_SetItem(m, C, afA, eQ)
	a = m.M
	afB = bgr
	goto xE
xF:
	afC = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < afC {
		goto lF
	}
	afD = afC + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = afD
	if afD != 0 {
		goto lF
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
lF:
	cL = m.Env.PyDict_New(m)
	a = m.M
	if cL == 0 {
		K9 = 1317
		goto bZ
	}
	afE = 0
	afF = m.G1
	bgs = *(*int32)(unsafe.Add(a, uint32(afF)+uint32(_consts[251])))
	bgt = *(*int32)(unsafe.Add(a, uint32(afF)+uint32(_consts[35])))
	bgu = m.Env.PyDict_SetItem(m, cL, bgs, bgt)
	a = m.M
	if bgu < afE {
		aQL = afE
		goto fp
	}
	afG = 0
	afH = m.G1
	bgv = *(*int32)(unsafe.Add(a, uint32(afH)+uint32(_consts[252])))
	bgw = *(*int32)(unsafe.Add(a, uint32(afH)+uint32(_consts[253])))
	bgx = m.Env.PyDict_SetItem(m, cL, bgv, bgw)
	a = m.M
	if bgx < afG {
		aQL = afG
		goto fp
	}
	afI = 0
	afJ = m.G1
	bgy = *(*int32)(unsafe.Add(a, uint32(afJ)+uint32(_consts[96])))
	bgz = *(*int32)(unsafe.Add(a, uint32(afJ)+uint32(_consts[35])))
	bgA = m.Env.PyDict_SetItem(m, cL, bgy, bgz)
	a = m.M
	if bgA < afI {
		aQK = afI
		goto fq
	}
	Fe = 0
	t7 = m.G1
	bgB = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[254])))
	bgC = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[91])))
	bgD = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[1])))
	bgE = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[255])))
	jk = Fn8880(m, t7+861760, 1, bgB, Fe, bgC, bgD, bgE)
	a = m.M
	if jk == Fe {
		aQK = Fe
		goto fq
	}
	bgF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jk)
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
	bgG = m.G1
	bgH = *(*int32)(unsafe.Add(a, uint32(bgG)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jk
	jl = Fn8876(m, bgH, b+68, -2147483647)
	a = m.M
	afK = *(*int32)(unsafe.Add(a, uint32(jk)))
	if 1073741823 < afK {
		goto lG
	}
	afL = afK + -1
	*(*int32)(unsafe.Add(a, uint32(jk))) = afL
	if afL != 0 {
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
	bgI = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bgJ = m.G9
	bgK = m.G1
	afM = *(*int32)(unsafe.Add(a, uint32(bgK)+uint32(_consts[256])))
	if bgI != bgJ {
		goto xG
	}
	bgL = m.Env.PyDict_SetItem(m, C, afM, jl)
	a = m.M
	afN = bgL
xH:
	if 0 <= afN {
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
	bgM = m.Env.PyObject_SetItem(m, C, afM, jl)
	a = m.M
	afN = bgM
	goto xH
xI:
	afO = *(*int32)(unsafe.Add(a, uint32(jl)))
	if 1073741823 < afO {
		goto lH
	}
	afP = afO + -1
	*(*int32)(unsafe.Add(a, uint32(jl))) = afP
	if afP != 0 {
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
	afQ = m.G1
	bgN = *(*int32)(unsafe.Add(a, uint32(afQ)+uint32(_consts[251])))
	bgO = *(*int32)(unsafe.Add(a, uint32(afQ)+uint32(_consts[35])))
	bgP = m.Env.PyDict_SetItem(m, dw, bgN, bgO)
	a = m.M
	if bgP < 0 {
		goto aR
	}
	afR = m.G1
	bgQ = *(*int32)(unsafe.Add(a, uint32(afR)+uint32(_consts[252])))
	bgR = *(*int32)(unsafe.Add(a, uint32(afR)+uint32(_consts[253])))
	bgS = m.Env.PyDict_SetItem(m, dw, bgQ, bgR)
	a = m.M
	if bgS < 0 {
		goto aR
	}
	afS = m.G1
	bgT = *(*int32)(unsafe.Add(a, uint32(afS)+uint32(_consts[96])))
	bgU = *(*int32)(unsafe.Add(a, uint32(afS)+uint32(_consts[35])))
	bgV = m.Env.PyDict_SetItem(m, dw, bgT, bgU)
	a = m.M
	if bgV < 0 {
		goto aR
	}
	t9 = m.G1
	bgW = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[257])))
	afT = 0
	bgX = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[91])))
	bgY = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[1])))
	bgZ = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[258])))
	jo = Fn8880(m, t9+861776, 1, bgW, afT, bgX, bgY, bgZ)
	a = m.M
	if jo == afT {
		goto aR
	}
	bg0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jo)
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
	bg1 = m.G1
	bg2 = *(*int32)(unsafe.Add(a, uint32(bg1)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jo
	jp = Fn8876(m, bg2, b+68, -2147483647)
	a = m.M
	afU = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < afU {
		goto lI
	}
	afV = afU + -1
	*(*int32)(unsafe.Add(a, uint32(jo))) = afV
	if afV != 0 {
		goto lI
	}
	m.Env.X_Py_Dealloc(m, jo)
	a = m.M
lI:
	if jp == 0 {
		Ff = 0
		aQH = Ff
		aQI = Ff
		aQJ = Ff
		goto fr
	}
	bg3 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bg4 = m.G9
	bg5 = m.G1
	afW = *(*int32)(unsafe.Add(a, uint32(bg5)+uint32(_consts[259])))
	if bg3 != bg4 {
		goto xJ
	}
	bg6 = m.Env.PyDict_SetItem(m, C, afW, jp)
	a = m.M
	afX = bg6
xK:
	if 0 <= afX {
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
	bg7 = m.Env.PyObject_SetItem(m, C, afW, jp)
	a = m.M
	afX = bg7
	goto xK
xL:
	afY = *(*int32)(unsafe.Add(a, uint32(jp)))
	if 1073741823 < afY {
		goto lJ
	}
	afZ = afY + -1
	*(*int32)(unsafe.Add(a, uint32(jp))) = afZ
	if afZ != 0 {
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
	af0 = m.G1
	bg8 = *(*int32)(unsafe.Add(a, uint32(af0)+uint32(_consts[251])))
	bg9 = *(*int32)(unsafe.Add(a, uint32(af0)+uint32(_consts[35])))
	bha = m.Env.PyDict_SetItem(m, dx, bg8, bg9)
	a = m.M
	if bha < 0 {
		goto aS
	}
	af1 = m.G1
	bhb = *(*int32)(unsafe.Add(a, uint32(af1)+uint32(_consts[252])))
	bhc = *(*int32)(unsafe.Add(a, uint32(af1)+uint32(_consts[253])))
	bhd = m.Env.PyDict_SetItem(m, dx, bhb, bhc)
	a = m.M
	if bhd < 0 {
		goto aS
	}
	af2 = m.G1
	bhe = *(*int32)(unsafe.Add(a, uint32(af2)+uint32(_consts[96])))
	bhf = *(*int32)(unsafe.Add(a, uint32(af2)+uint32(_consts[35])))
	bhg = m.Env.PyDict_SetItem(m, dx, bhe, bhf)
	a = m.M
	if bhg < 0 {
		goto aS
	}
	ub = m.G1
	bhh = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[260])))
	af3 = 0
	bhi = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[91])))
	bhj = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[1])))
	bhk = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[261])))
	jr = Fn8880(m, ub+861792, 1, bhh, af3, bhi, bhj, bhk)
	a = m.M
	if jr == af3 {
		goto aS
	}
	bhl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jr)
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
	bhm = m.G1
	bhn = *(*int32)(unsafe.Add(a, uint32(bhm)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jr
	js = Fn8876(m, bhn, b+68, -2147483647)
	a = m.M
	af4 = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < af4 {
		goto lK
	}
	af5 = af4 + -1
	*(*int32)(unsafe.Add(a, uint32(jr))) = af5
	if af5 != 0 {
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
	bho = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bhp = m.G9
	bhq = m.G1
	af6 = *(*int32)(unsafe.Add(a, uint32(bhq)+uint32(_consts[262])))
	if bho != bhp {
		goto xM
	}
	bhr = m.Env.PyDict_SetItem(m, C, af6, js)
	a = m.M
	af7 = bhr
xN:
	if 0 <= af7 {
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
	bhs = m.Env.PyObject_SetItem(m, C, af6, js)
	a = m.M
	af7 = bhs
	goto xN
xO:
	af8 = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < af8 {
		goto lL
	}
	af9 = af8 + -1
	*(*int32)(unsafe.Add(a, uint32(js))) = af9
	if af9 != 0 {
		goto lL
	}
	m.Env.X_Py_Dealloc(m, js)
	a = m.M
lL:
	dy = m.Env.PyDict_New(m)
	a = m.M
	if dy == 0 {
		K9 = 1338
		goto bZ
	}
	aga = 0
	agb = m.G1
	bht = *(*int32)(unsafe.Add(a, uint32(agb)+uint32(_consts[251])))
	bhu = *(*int32)(unsafe.Add(a, uint32(agb)+uint32(_consts[35])))
	bhv = m.Env.PyDict_SetItem(m, dy, bht, bhu)
	a = m.M
	if bhv < aga {
		Cv = aga
		goto aT
	}
	agc = 0
	agd = m.G1
	bhw = *(*int32)(unsafe.Add(a, uint32(agd)+uint32(_consts[252])))
	bhx = *(*int32)(unsafe.Add(a, uint32(agd)+uint32(_consts[253])))
	bhy = m.Env.PyDict_SetItem(m, dy, bhw, bhx)
	a = m.M
	if bhy < agc {
		Cv = agc
		goto aT
	}
	age = 0
	agf = m.G1
	bhz = *(*int32)(unsafe.Add(a, uint32(agf)+uint32(_consts[96])))
	bhA = *(*int32)(unsafe.Add(a, uint32(agf)+uint32(_consts[35])))
	bhB = m.Env.PyDict_SetItem(m, dy, bhz, bhA)
	a = m.M
	if bhB < age {
		Cv = age
		goto aT
	}
	Fg = 0
	ud = m.G1
	bhC = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[263])))
	bhD = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[91])))
	bhE = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[1])))
	bhF = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[264])))
	ju = Fn8880(m, ud+861808, 1, bhC, Fg, bhD, bhE, bhF)
	a = m.M
	if ju == Fg {
		Cv = Fg
		goto aT
	}
	bhG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ju)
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
	bhH = m.G1
	bhI = *(*int32)(unsafe.Add(a, uint32(bhH)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ju
	jv = Fn8876(m, bhI, b+68, -2147483647)
	a = m.M
	agg = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < agg {
		goto lM
	}
	agh = agg + -1
	*(*int32)(unsafe.Add(a, uint32(ju))) = agh
	if agh != 0 {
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
	bhJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bhK = m.G9
	bhL = m.G1
	agi = *(*int32)(unsafe.Add(a, uint32(bhL)+uint32(_consts[265])))
	if bhJ != bhK {
		goto xP
	}
	bhM = m.Env.PyDict_SetItem(m, C, agi, jv)
	a = m.M
	agj = bhM
xQ:
	if 0 <= agj {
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
	bhN = m.Env.PyObject_SetItem(m, C, agi, jv)
	a = m.M
	agj = bhN
	goto xQ
xR:
	agk = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < agk {
		goto lN
	}
	agl = agk + -1
	*(*int32)(unsafe.Add(a, uint32(jv))) = agl
	if agl != 0 {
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
	agm = m.G1
	bhO = *(*int32)(unsafe.Add(a, uint32(agm)+uint32(_consts[96])))
	bhP = *(*int32)(unsafe.Add(a, uint32(agm)+uint32(_consts[97])))
	bhQ = m.Env.PyDict_SetItem(m, g0, bhO, bhP)
	a = m.M
	if bhQ < 0 {
		goto fs
	}
	uf = m.G1
	Fh = 0
	bhR = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[266])))
	bhS = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[91])))
	bhT = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[1])))
	bhU = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[267])))
	eR = Fn8880(m, uf+861824, Fh, bhR, Fh, bhS, bhT, bhU)
	a = m.M
	if eR == Fh {
		goto fs
	}
	bhV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eR)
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
	bhW = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bhX = m.G9
	bhY = m.G1
	agn = *(*int32)(unsafe.Add(a, uint32(bhY)+uint32(_consts[100])))
	if bhW != bhX {
		goto xS
	}
	bhZ = m.Env.PyDict_SetItem(m, C, agn, eR)
	a = m.M
	ago = bhZ
xT:
	if 0 <= ago {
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
	bh0 = m.Env.PyObject_SetItem(m, C, agn, eR)
	a = m.M
	ago = bh0
	goto xT
xU:
	agp = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < agp {
		goto lO
	}
	agq = agp + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = agq
	if agq != 0 {
		goto lO
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
lO:
	agr = m.G1
	bh1 = *(*int32)(unsafe.Add(a, uint32(agr)+uint32(_consts[4])))
	bh2 = *(*int32)(unsafe.Add(a, uint32(agr)+uint32(_consts[244])))
	ags = 0
	bh3 = m.G8
	dz = Fn8881(m, bh3, bh2, bh1, C)
	a = m.M
	if dz == 0 {
		yL = 0
		yM = ags
		yN = z1
		goto al
	}
	bh4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dz)
	a = m.M
	bh5 = m.G1
	bh6 = *(*int32)(unsafe.Add(a, uint32(bh5)+uint32(_consts[17])))
	g1 = Fn8875(m, bh6)
	a = m.M
	if g1 == 0 {
		yL = dz
		yM = ags
		yN = 1292
		goto al
	}
	bh7 = m.G1
	agt = *(*int32)(unsafe.Add(a, uint32(bh7)+uint32(_consts[101])))
	bh8 = *(*int32)(unsafe.Add(a, uint32(g1)+4))
	agu = *(*int32)(unsafe.Add(a, uint32(bh8)+72))
	if agu == 0 {
		goto xV
	}
	bh9 = m.T0[agu].(func(*base.Module, int32, int32) int32)(m, g1, agt)
	a = m.M
	oC = bh9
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
	bia = m.Env.PyObject_GetAttr(m, g1, agt)
	a = m.M
	oC = bia
	goto xW
xX:
	agv = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < agv {
		goto lP
	}
	agw = agv + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = agw
	if agw != 0 {
		goto lP
	}
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
lP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dz
	agx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = agx
	oE = Fn8876(m, oC, b+68, -2147483647)
	a = m.M
	agy = *(*int32)(unsafe.Add(a, uint32(oC)))
	if 1073741823 < agy {
		goto lQ
	}
	agz = agy + -1
	*(*int32)(unsafe.Add(a, uint32(oC))) = agz
	if agz != 0 {
		goto lQ
	}
	m.Env.X_Py_Dealloc(m, oC)
	a = m.M
lQ:
	if oE == 0 {
		aQN = dz
		aQO = 0
		aQP = 1292
		aQQ = agx
		goto fn
	}
	agA = m.G1
	bib = *(*int32)(unsafe.Add(a, uint32(agA)+uint32(_consts[1])))
	bic = *(*int32)(unsafe.Add(a, uint32(agA)+uint32(_consts[244])))
	bid = m.Env.PyDict_SetItem(m, bib, bic, oE)
	a = m.M
	if !(0 <= bid) {
		yL = dz
		yM = oE
		yN = z1
		goto al
	}
	agB = *(*int32)(unsafe.Add(a, uint32(oE)))
	if 1073741823 < agB {
		goto lR
	}
	agC = agB + -1
	*(*int32)(unsafe.Add(a, uint32(oE))) = agC
	if agC != 0 {
		goto lR
	}
	m.Env.X_Py_Dealloc(m, oE)
	a = m.M
lR:
	agD = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < agD {
		goto lS
	}
	agE = agD + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = agE
	if agE != 0 {
		goto lS
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
lS:
	agF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < agF {
		goto lT
	}
	agG = agF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = agG
	if agG != 0 {
		goto lT
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
lT:
	bp = 1
	bie = m.G1
	bif = *(*int32)(unsafe.Add(a, uint32(bie)+uint32(_consts[41])))
	g2 = Fn8875(m, bif)
	a = m.M
	if g2 == 0 {
		bF = bp
		bG = 1351
		bH = 0
		goto l
	}
	Fi = 1351
	big = m.G1
	bih = *(*int32)(unsafe.Add(a, uint32(big)+uint32(_consts[35])))
	jy = Fn8875(m, bih)
	a = m.M
	if jy == 0 {
		agH = 0
		aQE = agH
		aQF = agH
		goto ft
	}
	bii = m.G1
	bij = *(*int32)(unsafe.Add(a, uint32(bii)+uint32(_consts[244])))
	uh = Fn8875(m, bij)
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
	bik = m.G1
	bil = *(*int32)(unsafe.Add(a, uint32(bik)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bil
	oG = Fn8876(m, uh, b+68, -2147483647)
	a = m.M
	agI = *(*int32)(unsafe.Add(a, uint32(uh)))
	if 1073741823 < agI {
		goto lU
	}
	agJ = agI + -1
	*(*int32)(unsafe.Add(a, uint32(uh))) = agJ
	if agJ != 0 {
		goto lU
	}
	m.Env.X_Py_Dealloc(m, uh)
	a = m.M
lU:
	if oG == 0 {
		aQD = 0
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jy
	oH = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if oH == 0 {
		aQD = oG
		goto fu
	}
	agK = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < agK {
		goto lV
	}
	agL = agK + -1
	*(*int32)(unsafe.Add(a, uint32(jy))) = agL
	if agL != 0 {
		goto lV
	}
	m.Env.X_Py_Dealloc(m, jy)
	a = m.M
lV:
	agM = *(*int32)(unsafe.Add(a, uint32(oG)))
	if 1073741823 < agM {
		goto lW
	}
	agN = agM + -1
	*(*int32)(unsafe.Add(a, uint32(oG))) = agN
	if agN != 0 {
		goto lW
	}
	m.Env.X_Py_Dealloc(m, oG)
	a = m.M
lW:
	oI = Fn8882(m, g2, oH)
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
	agO = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < agO {
		goto lX
	}
	agP = agO + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = agP
	if agP != 0 {
		goto lX
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
lX:
	agQ = *(*int32)(unsafe.Add(a, uint32(oH)))
	if 1073741823 < agQ {
		goto lY
	}
	agR = agQ + -1
	*(*int32)(unsafe.Add(a, uint32(oH))) = agR
	if agR != 0 {
		goto lY
	}
	m.Env.X_Py_Dealloc(m, oH)
	a = m.M
lY:
	agS = 0
	agT = m.G1
	bim = *(*int32)(unsafe.Add(a, uint32(agT)+uint32(_consts[1])))
	bin = *(*int32)(unsafe.Add(a, uint32(agT)+uint32(_consts[269])))
	bio = m.Env.PyDict_SetItem(m, bim, bin, oI)
	a = m.M
	if !(agS <= bio) {
		oK = 0
		Q = b
		R = agS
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
	agU = *(*int32)(unsafe.Add(a, uint32(oI)))
	if 1073741823 < agU {
		goto lZ
	}
	agV = agU + -1
	*(*int32)(unsafe.Add(a, uint32(oI))) = agV
	if agV != 0 {
		goto lZ
	}
	m.Env.X_Py_Dealloc(m, oI)
	a = m.M
lZ:
	bip = m.G1
	biq = *(*int32)(unsafe.Add(a, uint32(bip)+uint32(_consts[41])))
	jz = Fn8875(m, biq)
	a = m.M
	if jz == 0 {
		bF = bp
		bG = 1393
		bH = 0
		goto l
	}
	agW = 0
	bir = m.G1
	bis = *(*int32)(unsafe.Add(a, uint32(bir)+uint32(_consts[35])))
	jA = Fn8875(m, bis)
	a = m.M
	if jA != 0 {
		goto xY
	}
	agX = 0
	ag5 = agW
	ag6 = 1393
	ag7 = agX
	ag8 = agX
xZ:
	Fj = 0
	aQw = ag5
	aQx = ag6
	aQy = Fj
	aQz = ag7
	aQA = ag8
	aQB = Fj
	aQC = Fj
	goto fv
x0:
	ag9 = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < ag9 {
		goto l0
	}
	aha = ag9 + -1
	*(*int32)(unsafe.Add(a, uint32(jz))) = aha
	if aha != 0 {
		goto l0
	}
	m.Env.X_Py_Dealloc(m, jz)
	a = m.M
l0:
	ahb = *(*int32)(unsafe.Add(a, uint32(oM)))
	if 1073741823 < ahb {
		goto l1
	}
	ahc = ahb + -1
	*(*int32)(unsafe.Add(a, uint32(oM))) = ahc
	if ahc != 0 {
		goto l1
	}
	m.Env.X_Py_Dealloc(m, oM)
	a = m.M
l1:
	ahd = 0
	ahe = m.G1
	bix = *(*int32)(unsafe.Add(a, uint32(ahe)+uint32(_consts[1])))
	biy = *(*int32)(unsafe.Add(a, uint32(ahe)+uint32(_consts[270])))
	biz = m.Env.PyDict_SetItem(m, bix, biy, oN)
	a = m.M
	if ahd <= biz {
		goto x1
	}
	oO = 0
	c = oN
	d = b
	e = ahd
	f = oO
	g = 1393
	h = oO
	i = oO
	j = oO
	k = oO
	l = oO
	goto a
xY:
	bit = m.G1
	biu = *(*int32)(unsafe.Add(a, uint32(bit)+uint32(_consts[244])))
	ui = Fn8875(m, biu)
	a = m.M
	if ui == 0 {
		aQu = agW
		aQv = 1393
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	biv = m.G1
	biw = *(*int32)(unsafe.Add(a, uint32(biv)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = biw
	oL = Fn8876(m, ui, b+68, -2147483647)
	a = m.M
	agY = *(*int32)(unsafe.Add(a, uint32(ui)))
	if 1073741823 < agY {
		goto l2
	}
	agZ = agY + -1
	*(*int32)(unsafe.Add(a, uint32(ui))) = agZ
	if agZ != 0 {
		goto l2
	}
	m.Env.X_Py_Dealloc(m, ui)
	a = m.M
l2:
	if oL == 0 {
		aQu = 0
		aQv = 1393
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
	ag0 = *(*int32)(unsafe.Add(a, uint32(jA)))
	if 1073741823 < ag0 {
		goto l3
	}
	ag1 = ag0 + -1
	*(*int32)(unsafe.Add(a, uint32(jA))) = ag1
	if ag1 != 0 {
		goto l3
	}
	m.Env.X_Py_Dealloc(m, jA)
	a = m.M
l3:
	ag2 = *(*int32)(unsafe.Add(a, uint32(oL)))
	if 1073741823 < ag2 {
		goto l4
	}
	ag3 = ag2 + -1
	*(*int32)(unsafe.Add(a, uint32(oL))) = ag3
	if ag3 != 0 {
		goto l4
	}
	m.Env.X_Py_Dealloc(m, oL)
	a = m.M
l4:
	oN = Fn8882(m, jz, oM)
	a = m.M
	if oN != 0 {
		goto x0
	}
	ag4 = 0
	ag5 = ag4
	ag6 = 1393
	ag7 = oM
	ag8 = ag4
	goto xZ
x1:
	ahf = *(*int32)(unsafe.Add(a, uint32(oN)))
	if 1073741823 < ahf {
		goto l5
	}
	ahg = ahf + -1
	*(*int32)(unsafe.Add(a, uint32(oN))) = ahg
	if ahg != 0 {
		goto l5
	}
	m.Env.X_Py_Dealloc(m, oN)
	a = m.M
l5:
	biA = m.G1
	biB = *(*int32)(unsafe.Add(a, uint32(biA)+uint32(_consts[41])))
	g3 = Fn8875(m, biB)
	a = m.M
	if g3 == 0 {
		bF = bp
		bG = 1435
		bH = 0
		goto l
	}
	Fk = 1435
	biC = m.G1
	biD = *(*int32)(unsafe.Add(a, uint32(biC)+uint32(_consts[35])))
	jB = Fn8875(m, biD)
	a = m.M
	if jB == 0 {
		oP = 0
		aQo = oP
		aQp = oP
		aQq = oP
		aQr = oP
		aQs = oP
		aQt = oP
		goto fx
	}
	biE = m.G1
	biF = *(*int32)(unsafe.Add(a, uint32(biE)+uint32(_consts[244])))
	uk = Fn8875(m, biF)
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
	biG = m.G1
	biH = *(*int32)(unsafe.Add(a, uint32(biG)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = biH
	oR = Fn8876(m, uk, b+68, -2147483647)
	a = m.M
	ahh = *(*int32)(unsafe.Add(a, uint32(uk)))
	if 1073741823 < ahh {
		goto l6
	}
	ahi = ahh + -1
	*(*int32)(unsafe.Add(a, uint32(uk))) = ahi
	if ahi != 0 {
		goto l6
	}
	m.Env.X_Py_Dealloc(m, uk)
	a = m.M
l6:
	if oR == 0 {
		aQn = 0
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oR
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jB
	oS = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if oS == 0 {
		aQn = oR
		goto fy
	}
	ahj = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < ahj {
		goto l7
	}
	ahk = ahj + -1
	*(*int32)(unsafe.Add(a, uint32(jB))) = ahk
	if ahk != 0 {
		goto l7
	}
	m.Env.X_Py_Dealloc(m, jB)
	a = m.M
l7:
	ahl = *(*int32)(unsafe.Add(a, uint32(oR)))
	if 1073741823 < ahl {
		goto l8
	}
	ahm = ahl + -1
	*(*int32)(unsafe.Add(a, uint32(oR))) = ahm
	if ahm != 0 {
		goto l8
	}
	m.Env.X_Py_Dealloc(m, oR)
	a = m.M
l8:
	oT = Fn8882(m, g3, oS)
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
	ahn = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < ahn {
		goto l9
	}
	aho = ahn + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = aho
	if aho != 0 {
		goto l9
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
l9:
	ahp = *(*int32)(unsafe.Add(a, uint32(oS)))
	if 1073741823 < ahp {
		goto ma
	}
	ahq = ahp + -1
	*(*int32)(unsafe.Add(a, uint32(oS))) = ahq
	if ahq != 0 {
		goto ma
	}
	m.Env.X_Py_Dealloc(m, oS)
	a = m.M
ma:
	ahr = 0
	ahs = m.G1
	biI = *(*int32)(unsafe.Add(a, uint32(ahs)+uint32(_consts[1])))
	biJ = *(*int32)(unsafe.Add(a, uint32(ahs)+uint32(_consts[273])))
	biK = m.Env.PyDict_SetItem(m, biI, biJ, oT)
	a = m.M
	if !(ahr <= biK) {
		oV = 0
		Q = b
		R = ahr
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
	aht = *(*int32)(unsafe.Add(a, uint32(oT)))
	if 1073741823 < aht {
		goto mb
	}
	ahu = aht + -1
	*(*int32)(unsafe.Add(a, uint32(oT))) = ahu
	if ahu != 0 {
		goto mb
	}
	m.Env.X_Py_Dealloc(m, oT)
	a = m.M
mb:
	biL = m.G1
	biM = *(*int32)(unsafe.Add(a, uint32(biL)+uint32(_consts[41])))
	g4 = Fn8875(m, biM)
	a = m.M
	if g4 == 0 {
		bF = bp
		bG = 1438
		bH = 0
		goto l
	}
	ahv = 0
	biN = m.G1
	biO = *(*int32)(unsafe.Add(a, uint32(biN)+uint32(_consts[35])))
	jC = Fn8875(m, biO)
	a = m.M
	if jC != 0 {
		goto x2
	}
	ul = 0
	ahC = ahv
	ahD = 1438
	ahE = ul
	ahF = ul
	ahG = ul
	ahH = ul
	ahI = ul
x3:
	Q = b
	R = ahC
	S = 0
	N = g4
	T = ahD
	U = ahE
	V = ahF
	W = ahG
	X = ahH
	Y = ahI
	goto d
x4:
	ahJ = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < ahJ {
		goto mc
	}
	ahK = ahJ + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = ahK
	if ahK != 0 {
		goto mc
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
mc:
	ahL = *(*int32)(unsafe.Add(a, uint32(oX)))
	if 1073741823 < ahL {
		goto md
	}
	ahM = ahL + -1
	*(*int32)(unsafe.Add(a, uint32(oX))) = ahM
	if ahM != 0 {
		goto md
	}
	m.Env.X_Py_Dealloc(m, oX)
	a = m.M
md:
	ahN = 0
	ahO = m.G1
	biT = *(*int32)(unsafe.Add(a, uint32(ahO)+uint32(_consts[1])))
	biU = *(*int32)(unsafe.Add(a, uint32(ahO)+uint32(_consts[274])))
	biV = m.Env.PyDict_SetItem(m, biT, biU, oY)
	a = m.M
	if ahN <= biV {
		goto x5
	}
	oZ = 0
	c = oY
	d = b
	e = ahN
	f = oZ
	g = 1438
	h = oZ
	i = oZ
	j = oZ
	k = oZ
	l = oZ
	goto a
x2:
	biP = m.G1
	biQ = *(*int32)(unsafe.Add(a, uint32(biP)+uint32(_consts[244])))
	um = Fn8875(m, biQ)
	a = m.M
	if um == 0 {
		aQl = ahv
		aQm = 1438
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	biR = m.G1
	biS = *(*int32)(unsafe.Add(a, uint32(biR)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = biS
	oW = Fn8876(m, um, b+68, -2147483647)
	a = m.M
	ahw = *(*int32)(unsafe.Add(a, uint32(um)))
	if 1073741823 < ahw {
		goto me
	}
	ahx = ahw + -1
	*(*int32)(unsafe.Add(a, uint32(um))) = ahx
	if ahx != 0 {
		goto me
	}
	m.Env.X_Py_Dealloc(m, um)
	a = m.M
me:
	if oW == 0 {
		aQl = 0
		aQm = 1438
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
	ahy = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < ahy {
		goto mf
	}
	ahz = ahy + -1
	*(*int32)(unsafe.Add(a, uint32(jC))) = ahz
	if ahz != 0 {
		goto mf
	}
	m.Env.X_Py_Dealloc(m, jC)
	a = m.M
mf:
	ahA = *(*int32)(unsafe.Add(a, uint32(oW)))
	if 1073741823 < ahA {
		goto mg
	}
	ahB = ahA + -1
	*(*int32)(unsafe.Add(a, uint32(oW))) = ahB
	if ahB != 0 {
		goto mg
	}
	m.Env.X_Py_Dealloc(m, oW)
	a = m.M
mg:
	oY = Fn8882(m, g4, oX)
	a = m.M
	if oY != 0 {
		goto x4
	}
	uo = 0
	ahC = uo
	ahD = 1438
	ahE = oX
	ahF = uo
	ahG = uo
	ahH = uo
	ahI = uo
	goto x3
x5:
	ahP = *(*int32)(unsafe.Add(a, uint32(oY)))
	if 1073741823 < ahP {
		goto mh
	}
	ahQ = ahP + -1
	*(*int32)(unsafe.Add(a, uint32(oY))) = ahQ
	if ahQ != 0 {
		goto mh
	}
	m.Env.X_Py_Dealloc(m, oY)
	a = m.M
mh:
	Fl = 0
	biW = m.G1
	biX = *(*int32)(unsafe.Add(a, uint32(biW)+uint32(_consts[40])))
	dA = Fn8875(m, biX)
	a = m.M
	if dA == 0 {
		bF = bp
		bG = 1443
		bH = Fl
		goto l
	}
	biY = m.G22
	if dA == biY {
		goto mi
	}
	biZ = m.G21
	if dA == biZ {
		goto mi
	}
	bi0 = m.G5
	if dA != bi0 {
		goto x6
	}
mi:
	bi1 = m.G22
	ahU = base.B2i32(dA == bi1)
x7:
	ahV = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < ahV {
		goto mj
	}
	ahW = ahV + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = ahW
	if ahW != 0 {
		goto mj
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
mj:
	if ahU == 0 {
		goto x8
	}
	bi2 = m.G1
	bi3 = *(*int32)(unsafe.Add(a, uint32(bi2)+uint32(_consts[41])))
	o0 = Fn8875(m, bi3)
	a = m.M
	if o0 != 0 {
		goto x9
	}
	bF = bp
	bG = 1445
	bH = Fl
	goto l
x6:
	ahR = 0
	ahS = m.Env.PyObject_IsTrue(m, dA)
	a = m.M
	if ahR <= ahS {
		ahU = ahS
		goto x7
	}
	ahT = 0
	aQg = dA
	aQh = 1443
	aQi = ahR
	aQj = ahT
	aQk = ahT
	goto fA
as:
	ai4 = 1546
	bkz = m.G1
	bkA = *(*int32)(unsafe.Add(a, uint32(bkz)+uint32(_consts[46])))
	o6 = Fn8875(m, bkA)
	a = m.M
	if o6 != 0 {
		goto ya
	}
	ai5 = 0
	gf = ai5
	gg = bp
	gh = ai5
	gi = ai4
	gj = Fl
	goto L
mk:
	m.Env.X_Py_Dealloc(m, ai3)
	a = m.M
	goto as
x8:
	z2 = 0
	ah8 = 1449
	z3 = m.G1
	bja = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[4])))
	ah9 = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[276])))
	bjb = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[91])))
	bjc = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[277])))
	ac = Fn8879(m, z2, bja, ah9, ah9, bjb, bjc)
	a = m.M
	if ac == z2 {
		cp = bp
		cq = ah8
		cr = z2
		goto t
	}
	eS = m.Env.PyDict_New(m)
	a = m.M
	if eS != 0 {
		goto yb
	}
	aP8 = 1522
	aP9 = z2
	aQa = ac
	goto fD
x9:
	bi4 = m.G1
	bi5 = *(*int32)(unsafe.Add(a, uint32(bi4)+uint32(_consts[186])))
	o1 = Fn8875(m, bi5)
	a = m.M
	if o1 == 0 {
		aQb = 0
		goto fC
	}
	bi6 = m.G47
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi6
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o1
	o2 = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if o2 == 0 {
		ahX = 0
		aQd = ahX
		aQe = ahX
		aQf = o1
		goto fB
	}
	ahY = *(*int32)(unsafe.Add(a, uint32(o1)))
	if 1073741823 < ahY {
		goto ml
	}
	ahZ = ahY + -1
	*(*int32)(unsafe.Add(a, uint32(o1))) = ahZ
	if ahZ != 0 {
		goto ml
	}
	m.Env.X_Py_Dealloc(m, o1)
	a = m.M
ml:
	o3 = Fn8882(m, o0, o2)
	a = m.M
	if o3 == 0 {
		aQb = o2
		goto fC
	}
	ah0 = *(*int32)(unsafe.Add(a, uint32(o0)))
	if 1073741823 < ah0 {
		goto mm
	}
	ah1 = ah0 + -1
	*(*int32)(unsafe.Add(a, uint32(o0))) = ah1
	if ah1 != 0 {
		goto mm
	}
	m.Env.X_Py_Dealloc(m, o0)
	a = m.M
mm:
	ah2 = *(*int32)(unsafe.Add(a, uint32(o2)))
	if 1073741823 < ah2 {
		goto mn
	}
	ah3 = ah2 + -1
	*(*int32)(unsafe.Add(a, uint32(o2))) = ah3
	if ah3 != 0 {
		goto mn
	}
	m.Env.X_Py_Dealloc(m, o2)
	a = m.M
mn:
	ah4 = 0
	ah5 = m.G1
	bi7 = *(*int32)(unsafe.Add(a, uint32(ah5)+uint32(_consts[1])))
	bi8 = *(*int32)(unsafe.Add(a, uint32(ah5)+uint32(_consts[276])))
	bi9 = m.Env.PyDict_SetItem(m, bi7, bi8, o3)
	a = m.M
	if !(ah4 <= bi9) {
		aP8 = 1445
		aP9 = ah4
		aQa = o3
		goto fD
	}
	ah6 = *(*int32)(unsafe.Add(a, uint32(o3)))
	if 1073741823 < ah6 {
		goto as
	}
	ah7 = ah6 + -1
	*(*int32)(unsafe.Add(a, uint32(o3))) = ah7
	if ah7 == 0 {
		ai3 = o3
		goto mk
	}
	goto as
yb:
	aia = 0
	aib = m.G1
	bjd = *(*int32)(unsafe.Add(a, uint32(aib)+uint32(_consts[189])))
	bje = *(*int32)(unsafe.Add(a, uint32(aib)+uint32(_consts[186])))
	bjf = m.Env.PyDict_SetItem(m, eS, bjd, bje)
	a = m.M
	if bjf < aia {
		aP5 = aia
		goto fF
	}
	aic = 0
	aid = m.G1
	bjg = *(*int32)(unsafe.Add(a, uint32(aid)+uint32(_consts[96])))
	bjh = *(*int32)(unsafe.Add(a, uint32(aid)+uint32(_consts[186])))
	bji = m.Env.PyDict_SetItem(m, eS, bjg, bjh)
	a = m.M
	if bji < aic {
		aP5 = aic
		goto fF
	}
	up = m.G1
	bjj = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[278])))
	bjk = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[91])))
	bjl = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[1])))
	bjm = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[279])))
	g5 = Fn8880(m, up+861840, 2, bjj, 0, bjk, bjl, bjm)
	a = m.M
	if g5 == 0 {
		aP6 = 0
		aP7 = 1522
		goto fE
	}
	bjn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g5)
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
	jD = Fn8883(m, g5)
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
	aie = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < aie {
		goto mo
	}
	aif = aie + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = aif
	if aif != 0 {
		goto mo
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
mo:
	bjo = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bjp = m.G9
	bjq = m.G1
	aig = *(*int32)(unsafe.Add(a, uint32(bjq)+uint32(_consts[168])))
	if bjo != bjp {
		goto yc
	}
	bjr = m.Env.PyDict_SetItem(m, ac, aig, jD)
	a = m.M
	aih = bjr
yd:
	aii = 0
	if aii <= aih {
		goto ye
	}
	ur = 0
	Q = b
	R = aii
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
	bjs = m.Env.PyObject_SetItem(m, ac, aig, jD)
	a = m.M
	aih = bjs
	goto yd
ye:
	aij = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < aij {
		goto mp
	}
	aik = aij + -1
	*(*int32)(unsafe.Add(a, uint32(jD))) = aik
	if aik != 0 {
		goto mp
	}
	m.Env.X_Py_Dealloc(m, jD)
	a = m.M
mp:
	dB = m.Env.PyDict_New(m)
	a = m.M
	if dB == 0 {
		ail = 0
		b1 = ail
		b2 = bp
		b3 = 1526
		b4 = ail
		b5 = ac
		goto o
	}
	aim = 0
	ain = m.G1
	bjt = *(*int32)(unsafe.Add(a, uint32(ain)+uint32(_consts[192])))
	bju = *(*int32)(unsafe.Add(a, uint32(ain)+uint32(_consts[205])))
	bjv = m.Env.PyDict_SetItem(m, dB, bjt, bju)
	a = m.M
	if bjv < aim {
		K5 = aim
		goto b0
	}
	aio = 0
	aip = m.G1
	bjw = *(*int32)(unsafe.Add(a, uint32(aip)+uint32(_consts[194])))
	bjx = *(*int32)(unsafe.Add(a, uint32(aip)+uint32(_consts[74])))
	bjy = m.Env.PyDict_SetItem(m, dB, bjw, bjx)
	a = m.M
	if bjy < aio {
		K5 = aio
		goto b0
	}
	aiq = 0
	air = m.G1
	bjz = *(*int32)(unsafe.Add(a, uint32(air)+uint32(_consts[96])))
	bjA = *(*int32)(unsafe.Add(a, uint32(air)+uint32(_consts[195])))
	bjB = m.Env.PyDict_SetItem(m, dB, bjz, bjA)
	a = m.M
	if bjB < aiq {
		K5 = aiq
		goto b0
	}
	us = m.G1
	bjC = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[280])))
	bjD = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[91])))
	bjE = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[1])))
	bjF = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[281])))
	g6 = Fn8880(m, us+861856, 2, bjC, 0, bjD, bjE, bjF)
	a = m.M
	if g6 == 0 {
		aP3 = 0
		aP4 = 1526
		goto fG
	}
	bjG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g6)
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
	jE = Fn8883(m, g6)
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
	ais = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < ais {
		goto mq
	}
	ait = ais + -1
	*(*int32)(unsafe.Add(a, uint32(g6))) = ait
	if ait != 0 {
		goto mq
	}
	m.Env.X_Py_Dealloc(m, g6)
	a = m.M
mq:
	bjH = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bjI = m.G9
	bjJ = m.G1
	aiu = *(*int32)(unsafe.Add(a, uint32(bjJ)+uint32(_consts[198])))
	if bjH != bjI {
		goto yf
	}
	bjK = m.Env.PyDict_SetItem(m, ac, aiu, jE)
	a = m.M
	aiv = bjK
yg:
	aiw = 0
	if aiw <= aiv {
		goto yh
	}
	uu = 0
	Q = b
	R = aiw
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
	bjL = m.Env.PyObject_SetItem(m, ac, aiu, jE)
	a = m.M
	aiv = bjL
	goto yg
yh:
	aix = *(*int32)(unsafe.Add(a, uint32(jE)))
	if 1073741823 < aix {
		goto mr
	}
	aiy = aix + -1
	*(*int32)(unsafe.Add(a, uint32(jE))) = aiy
	if aiy != 0 {
		goto mr
	}
	m.Env.X_Py_Dealloc(m, jE)
	a = m.M
mr:
	g7 = m.Env.PyDict_New(m)
	a = m.M
	if g7 == 0 {
		aiz = 0
		b1 = aiz
		b2 = bp
		b3 = 1533
		b4 = aiz
		b5 = ac
		goto o
	}
	aiA = m.G1
	bjM = *(*int32)(unsafe.Add(a, uint32(aiA)+uint32(_consts[96])))
	bjN = *(*int32)(unsafe.Add(a, uint32(aiA)+uint32(_consts[123])))
	bjO = m.Env.PyDict_SetItem(m, g7, bjM, bjN)
	a = m.M
	if bjO < 0 {
		goto fH
	}
	uv = m.G1
	Fm = 0
	bjP = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[282])))
	bjQ = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[91])))
	bjR = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[1])))
	bjS = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[283])))
	eT = Fn8880(m, uv+861872, Fm, bjP, Fm, bjQ, bjR, bjS)
	a = m.M
	if eT == Fm {
		goto fH
	}
	bjT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eT)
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
	bjU = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bjV = m.G9
	bjW = m.G1
	aiB = *(*int32)(unsafe.Add(a, uint32(bjW)+uint32(_consts[212])))
	if bjU != bjV {
		goto yi
	}
	bjX = m.Env.PyDict_SetItem(m, ac, aiB, eT)
	a = m.M
	aiC = bjX
yj:
	aiD = 0
	if aiD <= aiC {
		goto yk
	}
	ux = 0
	c = eT
	d = b
	e = aiD
	f = ux
	g = 1533
	h = ac
	i = ux
	j = ux
	k = ux
	l = ux
	goto a
yi:
	bjY = m.Env.PyObject_SetItem(m, ac, aiB, eT)
	a = m.M
	aiC = bjY
	goto yj
yk:
	aiE = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < aiE {
		goto ms
	}
	aiF = aiE + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = aiF
	if aiF != 0 {
		goto ms
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
ms:
	g8 = m.Env.PyDict_New(m)
	a = m.M
	if g8 == 0 {
		aiG = 0
		b1 = aiG
		b2 = bp
		b3 = 1536
		b4 = aiG
		b5 = ac
		goto o
	}
	aiH = m.G1
	bjZ = *(*int32)(unsafe.Add(a, uint32(aiH)+uint32(_consts[96])))
	bj0 = *(*int32)(unsafe.Add(a, uint32(aiH)+uint32(_consts[97])))
	bj1 = m.Env.PyDict_SetItem(m, g8, bjZ, bj0)
	a = m.M
	if bj1 < 0 {
		goto fI
	}
	uy = m.G1
	Fn = 0
	bj2 = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[284])))
	bj3 = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[91])))
	bj4 = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[1])))
	bj5 = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[285])))
	eU = Fn8880(m, uy+861888, Fn, bj2, Fn, bj3, bj4, bj5)
	a = m.M
	if eU == Fn {
		goto fI
	}
	bj6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eU)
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
	bj7 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bj8 = m.G9
	bj9 = m.G1
	aiI = *(*int32)(unsafe.Add(a, uint32(bj9)+uint32(_consts[100])))
	if bj7 != bj8 {
		goto yl
	}
	bka = m.Env.PyDict_SetItem(m, ac, aiI, eU)
	a = m.M
	aiJ = bka
ym:
	aiK = 0
	if aiK <= aiJ {
		goto yn
	}
	uA = 0
	Q = b
	R = aiK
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
	bkb = m.Env.PyObject_SetItem(m, ac, aiI, eU)
	a = m.M
	aiJ = bkb
	goto ym
yn:
	aiL = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < aiL {
		goto mt
	}
	aiM = aiL + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = aiM
	if aiM != 0 {
		goto mt
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
mt:
	eV = m.Env.PyDict_New(m)
	a = m.M
	if eV == 0 {
		aiN = 0
		b1 = aiN
		b2 = bp
		b3 = 1539
		b4 = aiN
		b5 = ac
		goto o
	}
	aiO = m.G1
	bkc = *(*int32)(unsafe.Add(a, uint32(aiO)+uint32(_consts[286])))
	bkd = *(*int32)(unsafe.Add(a, uint32(aiO)+uint32(_consts[205])))
	bke = m.Env.PyDict_SetItem(m, eV, bkc, bkd)
	a = m.M
	if bke < 0 {
		goto b1
	}
	aiP = m.G1
	bkf = *(*int32)(unsafe.Add(a, uint32(aiP)+uint32(_consts[96])))
	bkg = *(*int32)(unsafe.Add(a, uint32(aiP)+uint32(_consts[94])))
	bkh = m.Env.PyDict_SetItem(m, eV, bkf, bkg)
	a = m.M
	if bkh < 0 {
		goto b1
	}
	uB = m.G1
	Fo = 0
	bki = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[287])))
	bkj = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[91])))
	bkk = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[1])))
	bkl = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[288])))
	eW = Fn8880(m, uB+861904, Fo, bki, Fo, bkj, bkk, bkl)
	a = m.M
	if eW == Fo {
		goto b1
	}
	bkm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eW)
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
	bkn = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bko = m.G9
	bkp = m.G1
	aiQ = *(*int32)(unsafe.Add(a, uint32(bkp)+uint32(_consts[289])))
	if bkn != bko {
		goto yo
	}
	bkq = m.Env.PyDict_SetItem(m, ac, aiQ, eW)
	a = m.M
	aiR = bkq
yp:
	aiS = 0
	if aiS <= aiR {
		goto yq
	}
	uD = 0
	c = eW
	d = b
	e = aiS
	f = uD
	g = 1539
	h = ac
	i = uD
	j = uD
	k = uD
	l = uD
	goto a
yo:
	bkr = m.Env.PyObject_SetItem(m, ac, aiQ, eW)
	a = m.M
	aiR = bkr
	goto yp
yq:
	aiT = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < aiT {
		goto mu
	}
	aiU = aiT + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = aiU
	if aiU != 0 {
		goto mu
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
mu:
	aiV = m.G1
	bks = *(*int32)(unsafe.Add(a, uint32(aiV)+uint32(_consts[4])))
	bkt = *(*int32)(unsafe.Add(a, uint32(aiV)+uint32(_consts[276])))
	bku = m.G8
	jF = Fn8881(m, bku, bkt, bks, ac)
	a = m.M
	if jF == 0 {
		aiW = 0
		b1 = aiW
		b2 = bp
		b3 = ah8
		b4 = aiW
		b5 = ac
		goto o
	}
	bkv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jF)
	a = m.M
	aiX = 0
	aiY = m.G1
	bkw = *(*int32)(unsafe.Add(a, uint32(aiY)+uint32(_consts[1])))
	bkx = *(*int32)(unsafe.Add(a, uint32(aiY)+uint32(_consts[276])))
	bky = m.Env.PyDict_SetItem(m, bkw, bkx, jF)
	a = m.M
	if !(aiX <= bky) {
		uE = 0
		c = jF
		d = b
		e = aiX
		f = uE
		g = 1449
		h = ac
		i = uE
		j = uE
		k = uE
		l = uE
		goto a
	}
	aiZ = *(*int32)(unsafe.Add(a, uint32(jF)))
	if 1073741823 < aiZ {
		goto mv
	}
	ai0 = aiZ + -1
	*(*int32)(unsafe.Add(a, uint32(jF))) = ai0
	if ai0 != 0 {
		goto mv
	}
	m.Env.X_Py_Dealloc(m, jF)
	a = m.M
mv:
	ai1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ai1 {
		goto as
	}
	ai2 = ai1 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ai2
	if ai2 != 0 {
		goto as
	}
	ai3 = ac
	goto mk
ya:
	ai6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai6
	bkB = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bkB
	ai7 = m.G1
	bkC = *(*int32)(unsafe.Add(a, uint32(ai7)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bkC
	jG = *(*int32)(unsafe.Add(a, uint32(ai7)+uint32(_consts[291])))
	if jG != 0 {
		goto yr
	}
	ajd = o6
ys:
	aRa = ai6
	aRb = ajd
	aRc = 1546
	aRd = 0
	goto fb
yt:
	aje = m.G1
	bkD = *(*int32)(unsafe.Add(a, uint32(aje)+uint32(_consts[1])))
	bkE = *(*int32)(unsafe.Add(a, uint32(aje)+uint32(_consts[290])))
	bkF = m.Env.PyDict_SetItem(m, bkD, bkE, o7)
	a = m.M
	if 0 <= bkF {
		goto yu
	}
	o8 = 0
	p = o8
	n = b
	w = bp
	q = o8
	x = ai4
	r = o8
	s = o8
	t = o8
	u = o8
	v = o7
	goto b
yr:
	ai8 = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < ai8 {
		goto yv
	}
	*(*int32)(unsafe.Add(a, uint32(jG))) = ai8 + 1
yv:
	o7 = m.Env.PyObject_Vectorcall(m, o6, b+68, int32(-2147483647), jG)
	a = m.M
	ai9 = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < ai9 {
		goto mw
	}
	aja = ai9 + -1
	*(*int32)(unsafe.Add(a, uint32(jG))) = aja
	if aja != 0 {
		goto mw
	}
	m.Env.X_Py_Dealloc(m, jG)
	a = m.M
mw:
	ajb = *(*int32)(unsafe.Add(a, uint32(o6)))
	if 1073741823 < ajb {
		goto mx
	}
	ajc = ajb + -1
	*(*int32)(unsafe.Add(a, uint32(o6))) = ajc
	if ajc != 0 {
		goto mx
	}
	m.Env.X_Py_Dealloc(m, o6)
	a = m.M
mx:
	if o7 != 0 {
		goto yt
	}
	ajd = 0
	goto ys
yu:
	ajf = *(*int32)(unsafe.Add(a, uint32(o7)))
	if 1073741823 < ajf {
		goto my
	}
	ajg = ajf + -1
	*(*int32)(unsafe.Add(a, uint32(o7))) = ajg
	if ajg != 0 {
		goto my
	}
	m.Env.X_Py_Dealloc(m, o7)
	a = m.M
my:
	ajh = 1549
	bkG = m.G1
	bkH = *(*int32)(unsafe.Add(a, uint32(bkG)+uint32(_consts[43])))
	jH = Fn8875(m, bkH)
	a = m.M
	if jH == 0 {
		ce = bp
		cf = ajh
		goto q
	}
	bkI = m.G1
	bkJ = *(*int32)(unsafe.Add(a, uint32(bkI)+uint32(_consts[290])))
	o9 = Fn8875(m, bkJ)
	a = m.M
	if o9 == 0 {
		K1 = bp
		K2 = ajh
		K3 = jH
		goto b2
	}
	pa = Fn8882(m, jH, o9)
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
	aji = *(*int32)(unsafe.Add(a, uint32(jH)))
	if 1073741823 < aji {
		goto mz
	}
	ajj = aji + -1
	*(*int32)(unsafe.Add(a, uint32(jH))) = ajj
	if ajj != 0 {
		goto mz
	}
	m.Env.X_Py_Dealloc(m, jH)
	a = m.M
mz:
	ajk = *(*int32)(unsafe.Add(a, uint32(o9)))
	if 1073741823 < ajk {
		goto mA
	}
	ajl = ajk + -1
	*(*int32)(unsafe.Add(a, uint32(o9))) = ajl
	if ajl != 0 {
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
	alO = g9
	alP = 1549
	alQ = 0
	alR = pa
yx:
	alS = 0
	aR1 = alS
	aR2 = alO
	aR3 = alS
	aR4 = alP
	aR5 = alQ
	aR6 = alR
	goto eV
yy:
	alT = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < alT {
		goto mB
	}
	alU = alT + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = alU
	if alU != 0 {
		goto mB
	}
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
mB:
	alV = 1764
	boo = m.G1
	bop = *(*int32)(unsafe.Add(a, uint32(boo)+uint32(_consts[292])))
	jS = Fn8875(m, bop)
	a = m.M
	if jS == 0 {
		ce = jL
		cf = alV
		goto q
	}
	boq = m.G1
	bor = *(*int32)(unsafe.Add(a, uint32(boq)+uint32(_consts[290])))
	pm = Fn8875(m, bor)
	a = m.M
	if pm != 0 {
		goto yz
	}
	alW = 0
	aRW = alW
	aRX = jL
	aRY = alW
	aRZ = alV
	aR0 = jS
	goto eW
yw:
	ajm = *(*int32)(unsafe.Add(a, uint32(pa)))
	if 1073741823 < ajm {
		goto mC
	}
	ajn = ajm + -1
	*(*int32)(unsafe.Add(a, uint32(pa))) = ajn
	if ajn != 0 {
		goto mC
	}
	m.Env.X_Py_Dealloc(m, pa)
	a = m.M
mC:
	ajo = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ajo {
		goto yA
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ajo + 1
yA:
	Fp = 1549
	cM = Fn8877(m, bq)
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
	ajp = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ajp {
		goto mD
	}
	ajq = ajp + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = ajq
	if ajq != 0 {
		goto mD
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
mD:
	ha = Fn8878(m, cM)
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
	ajr = m.G1
	ajs = *(*int32)(unsafe.Add(a, uint32(ajr)+uint32(_consts[292])))
	bkK = *(*int32)(unsafe.Add(a, uint32(ajr)+uint32(_consts[91])))
	ar = Fn8879(m, ha, cM, ajs, ajs, bkK, 0)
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
	ajt = 0
	bkL = m.G1
	bkM = m.Env.PyDict_SetItemString(m, ar, bkL+95045, bq)
	a = m.M
	if !(ajt <= bkM) {
		f3 = bq
		f4 = 1549
		f5 = ajt
		goto I
	}
yB:
	aju = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < aju {
		goto mE
	}
	ajv = aju + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = ajv
	if ajv != 0 {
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
	ajw = m.G1
	bkN = *(*int32)(unsafe.Add(a, uint32(ajw)+uint32(_consts[293])))
	bkO = *(*int32)(unsafe.Add(a, uint32(ajw)+uint32(_consts[290])))
	bkP = m.Env.PyDict_SetItem(m, eX, bkN, bkO)
	a = m.M
	if bkP < 0 {
		goto b3
	}
	ajx = m.G1
	bkQ = *(*int32)(unsafe.Add(a, uint32(ajx)+uint32(_consts[96])))
	bkR = *(*int32)(unsafe.Add(a, uint32(ajx)+uint32(_consts[294])))
	bkS = m.Env.PyDict_SetItem(m, eX, bkQ, bkR)
	a = m.M
	if bkS < 0 {
		goto b3
	}
	uG = m.G1
	Fr = 0
	bkT = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[295])))
	bkU = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[91])))
	bkV = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[1])))
	bkW = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[296])))
	eY = Fn8880(m, uG+861920, Fr, bkT, Fr, bkU, bkV, bkW)
	a = m.M
	if eY == Fr {
		goto b3
	}
	bkX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eY)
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
	bkY = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	bkZ = m.G9
	bk0 = m.G1
	ajy = *(*int32)(unsafe.Add(a, uint32(bk0)+uint32(_consts[297])))
	if bkY != bkZ {
		goto yC
	}
	bk1 = m.Env.PyDict_SetItem(m, ar, ajy, eY)
	a = m.M
	ajz = bk1
yD:
	if 0 <= ajz {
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
	bk2 = m.Env.PyObject_SetItem(m, ar, ajy, eY)
	a = m.M
	ajz = bk2
	goto yD
yE:
	ajA = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < ajA {
		goto mF
	}
	ajB = ajA + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = ajB
	if ajB != 0 {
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
	ajC = m.G1
	bk3 = *(*int32)(unsafe.Add(a, uint32(ajC)+uint32(_consts[96])))
	bk4 = *(*int32)(unsafe.Add(a, uint32(ajC)+uint32(_consts[290])))
	bk5 = m.Env.PyDict_SetItem(m, hb, bk3, bk4)
	a = m.M
	if bk5 < 0 {
		goto fJ
	}
	uI = m.G1
	Fu = 0
	bk6 = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[298])))
	bk7 = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[91])))
	bk8 = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[1])))
	bk9 = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[299])))
	eZ = Fn8880(m, uI+861936, Fu, bk6, Fu, bk7, bk8, bk9)
	a = m.M
	if eZ == Fu {
		goto fJ
	}
	bla = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eZ)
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
	blb = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	blc = m.G9
	bld = m.G1
	ajD = *(*int32)(unsafe.Add(a, uint32(bld)+uint32(_consts[300])))
	if blb != blc {
		goto yF
	}
	ble = m.Env.PyDict_SetItem(m, ar, ajD, eZ)
	a = m.M
	ajE = ble
yG:
	if 0 <= ajE {
		goto yH
	}
	f3 = eZ
	f4 = Ft
	f5 = 0
	goto I
yF:
	blf = m.Env.PyObject_SetItem(m, ar, ajD, eZ)
	a = m.M
	ajE = blf
	goto yG
yH:
	ajF = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < ajF {
		goto mG
	}
	ajG = ajF + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = ajG
	if ajG != 0 {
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
	ajH = m.G1
	blg = *(*int32)(unsafe.Add(a, uint32(ajH)+uint32(_consts[286])))
	blh = *(*int32)(unsafe.Add(a, uint32(ajH)+uint32(_consts[205])))
	bli = m.Env.PyDict_SetItem(m, e0, blg, blh)
	a = m.M
	if bli < 0 {
		goto b4
	}
	ajI = m.G1
	blj = *(*int32)(unsafe.Add(a, uint32(ajI)+uint32(_consts[96])))
	blk = *(*int32)(unsafe.Add(a, uint32(ajI)+uint32(_consts[94])))
	bll = m.Env.PyDict_SetItem(m, e0, blj, blk)
	a = m.M
	if bll < 0 {
		goto b4
	}
	uK = m.G1
	Fw = 0
	blm = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[301])))
	bln = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[91])))
	blo = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[1])))
	blp = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[302])))
	e1 = Fn8880(m, uK+861952, Fw, blm, Fw, bln, blo, blp)
	a = m.M
	if e1 == Fw {
		goto b4
	}
	blq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e1)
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
	blr = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	bls = m.G9
	blt = m.G1
	ajJ = *(*int32)(unsafe.Add(a, uint32(blt)+uint32(_consts[289])))
	if blr != bls {
		goto yI
	}
	blu = m.Env.PyDict_SetItem(m, ar, ajJ, e1)
	a = m.M
	ajK = blu
yJ:
	if 0 <= ajK {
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
	blv = m.Env.PyObject_SetItem(m, ar, ajJ, e1)
	a = m.M
	ajK = blv
	goto yJ
yK:
	ajL = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < ajL {
		goto mH
	}
	ajM = ajL + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = ajM
	if ajM != 0 {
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
	ajN = m.G1
	blw = *(*int32)(unsafe.Add(a, uint32(ajN)+uint32(_consts[96])))
	blx = *(*int32)(unsafe.Add(a, uint32(ajN)+uint32(_consts[97])))
	bly = m.Env.PyDict_SetItem(m, hc, blw, blx)
	a = m.M
	if bly < 0 {
		goto fK
	}
	uM = m.G1
	Fz = 0
	blz = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[303])))
	blA = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[91])))
	blB = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[1])))
	blC = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[304])))
	e2 = Fn8880(m, uM+861968, Fz, blz, Fz, blA, blB, blC)
	a = m.M
	if e2 == Fz {
		goto fK
	}
	blD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e2)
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
	blE = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	blF = m.G9
	blG = m.G1
	ajO = *(*int32)(unsafe.Add(a, uint32(blG)+uint32(_consts[100])))
	if blE != blF {
		goto yL
	}
	blH = m.Env.PyDict_SetItem(m, ar, ajO, e2)
	a = m.M
	ajP = blH
yM:
	if 0 <= ajP {
		goto yN
	}
	f3 = e2
	f4 = Fy
	f5 = 0
	goto I
yL:
	blI = m.Env.PyObject_SetItem(m, ar, ajO, e2)
	a = m.M
	ajP = blI
	goto yM
yN:
	ajQ = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < ajQ {
		goto mI
	}
	ajR = ajQ + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = ajR
	if ajR != 0 {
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
	ajS = m.G1
	blJ = *(*int32)(unsafe.Add(a, uint32(ajS)+uint32(_consts[96])))
	blK = *(*int32)(unsafe.Add(a, uint32(ajS)+uint32(_consts[123])))
	blL = m.Env.PyDict_SetItem(m, hd, blJ, blK)
	a = m.M
	if blL < 0 {
		goto fL
	}
	uO = m.G1
	FB = 0
	blM = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[305])))
	blN = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[91])))
	blO = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[1])))
	blP = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[306])))
	e3 = Fn8880(m, uO+861984, FB, blM, FB, blN, blO, blP)
	a = m.M
	if e3 == FB {
		goto fL
	}
	blQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e3)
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
	blR = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	blS = m.G9
	blT = m.G1
	ajT = *(*int32)(unsafe.Add(a, uint32(blT)+uint32(_consts[307])))
	if blR != blS {
		goto yO
	}
	blU = m.Env.PyDict_SetItem(m, ar, ajT, e3)
	a = m.M
	ajU = blU
yP:
	if 0 <= ajU {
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
	blV = m.Env.PyObject_SetItem(m, ar, ajT, e3)
	a = m.M
	ajU = blV
	goto yP
yQ:
	ajV = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < ajV {
		goto mJ
	}
	ajW = ajV + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = ajW
	if ajW != 0 {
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
	ajX = m.G1
	blW = *(*int32)(unsafe.Add(a, uint32(ajX)+uint32(_consts[96])))
	blX = *(*int32)(unsafe.Add(a, uint32(ajX)+uint32(_consts[123])))
	blY = m.Env.PyDict_SetItem(m, he, blW, blX)
	a = m.M
	if blY < 0 {
		goto fM
	}
	uQ = m.G1
	FE = 0
	blZ = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[308])))
	bl0 = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[91])))
	bl1 = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[1])))
	bl2 = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[309])))
	e4 = Fn8880(m, uQ+862000, FE, blZ, FE, bl0, bl1, bl2)
	a = m.M
	if e4 == FE {
		goto fM
	}
	bl3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e4)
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
	bl4 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	bl5 = m.G9
	bl6 = m.G1
	ajY = *(*int32)(unsafe.Add(a, uint32(bl6)+uint32(_consts[212])))
	if bl4 != bl5 {
		goto yR
	}
	bl7 = m.Env.PyDict_SetItem(m, ar, ajY, e4)
	a = m.M
	ajZ = bl7
yS:
	if 0 <= ajZ {
		goto yT
	}
	f3 = e4
	f4 = FD
	f5 = 0
	goto I
yR:
	bl8 = m.Env.PyObject_SetItem(m, ar, ajY, e4)
	a = m.M
	ajZ = bl8
	goto yS
yT:
	aj0 = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < aj0 {
		goto mK
	}
	aj1 = aj0 + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = aj1
	if aj1 != 0 {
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
	aj2 = m.G1
	bl9 = *(*int32)(unsafe.Add(a, uint32(aj2)+uint32(_consts[96])))
	bma = *(*int32)(unsafe.Add(a, uint32(aj2)+uint32(_consts[310])))
	bmb = m.Env.PyDict_SetItem(m, hf, bl9, bma)
	a = m.M
	if bmb < 0 {
		goto fN
	}
	uS = m.G1
	FG = 0
	bmc = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[311])))
	bmd = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[91])))
	bme = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[1])))
	bmf = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[312])))
	e5 = Fn8880(m, uS+862016, FG, bmc, FG, bmd, bme, bmf)
	a = m.M
	if e5 == FG {
		goto fN
	}
	bmg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e5)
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
	bmh = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	bmi = m.G9
	bmj = m.G1
	aj3 = *(*int32)(unsafe.Add(a, uint32(bmj)+uint32(_consts[313])))
	if bmh != bmi {
		goto yU
	}
	bmk = m.Env.PyDict_SetItem(m, ar, aj3, e5)
	a = m.M
	aj4 = bmk
yV:
	if 0 <= aj4 {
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
	bml = m.Env.PyObject_SetItem(m, ar, aj3, e5)
	a = m.M
	aj4 = bml
	goto yV
yW:
	aj5 = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < aj5 {
		goto mL
	}
	aj6 = aj5 + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = aj6
	if aj6 != 0 {
		goto mL
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
mL:
	aj7 = 1549
	bmm = m.G1
	bmn = *(*int32)(unsafe.Add(a, uint32(bmm)+uint32(_consts[292])))
	jI = Fn8881(m, ha, bmn, cM, ar)
	a = m.M
	if jI == 0 {
		iH = aj7
		goto P
	}
	bmo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jI)
	a = m.M
	aj8 = m.G1
	bmp = *(*int32)(unsafe.Add(a, uint32(aj8)+uint32(_consts[1])))
	bmq = *(*int32)(unsafe.Add(a, uint32(aj8)+uint32(_consts[292])))
	bmr = m.Env.PyDict_SetItem(m, bmp, bmq, jI)
	a = m.M
	if !(0 <= bmr) {
		FI = 0
		f6 = FI
		f7 = aj7
		f8 = jI
		f9 = FI
		ga = FI
		goto H
	}
	aj9 = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < aj9 {
		goto mM
	}
	aka = aj9 + -1
	*(*int32)(unsafe.Add(a, uint32(jI))) = aka
	if aka != 0 {
		goto mM
	}
	m.Env.X_Py_Dealloc(m, jI)
	a = m.M
mM:
	akb = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < akb {
		goto mN
	}
	akc = akb + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = akc
	if akc != 0 {
		goto mN
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
mN:
	akd = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < akd {
		goto mO
	}
	ake = akd + -1
	*(*int32)(unsafe.Add(a, uint32(ha))) = ake
	if ake != 0 {
		goto mO
	}
	m.Env.X_Py_Dealloc(m, ha)
	a = m.M
mO:
	akf = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < akf {
		goto mP
	}
	akg = akf + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = akg
	if akg != 0 {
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
	akh = m.G1
	bms = *(*int32)(unsafe.Add(a, uint32(akh)+uint32(_consts[314])))
	bmt = *(*int32)(unsafe.Add(a, uint32(akh)+uint32(_consts[315])))
	bmu = m.Env.PyDict_SetItem(m, dC, bms, bmt)
	a = m.M
	if bmu < 0 {
		goto aV
	}
	aki = m.G1
	bmv = *(*int32)(unsafe.Add(a, uint32(aki)+uint32(_consts[316])))
	bmw = *(*int32)(unsafe.Add(a, uint32(aki)+uint32(_consts[317])))
	bmx = m.Env.PyDict_SetItem(m, dC, bmv, bmw)
	a = m.M
	if bmx < 0 {
		goto aV
	}
	akj = m.G1
	bmy = *(*int32)(unsafe.Add(a, uint32(akj)+uint32(_consts[96])))
	bmz = *(*int32)(unsafe.Add(a, uint32(akj)+uint32(_consts[318])))
	bmA = m.Env.PyDict_SetItem(m, dC, bmy, bmz)
	a = m.M
	if bmA < 0 {
		goto aV
	}
	uU = m.G1
	FK = 0
	bmB = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[319])))
	bmC = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[91])))
	bmD = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[1])))
	bmE = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[320])))
	hg = Fn8880(m, uU+862032, FK, bmB, FK, bmC, bmD, bmE)
	a = m.M
	if hg == FK {
		goto aV
	}
	bmF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hg)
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
	akk = m.G1
	bmG = *(*int32)(unsafe.Add(a, uint32(akk)+uint32(_consts[1])))
	bmH = *(*int32)(unsafe.Add(a, uint32(akk)+uint32(_consts[319])))
	bmI = m.Env.PyDict_SetItem(m, bmG, bmH, hg)
	a = m.M
	if !(0 <= bmI) {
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
	akl = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < akl {
		goto mQ
	}
	akm = akl + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = akm
	if akm != 0 {
		goto mQ
	}
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
mQ:
	FL = 1584
	bmJ = m.G1
	bmK = *(*int32)(unsafe.Add(a, uint32(bmJ)+uint32(_consts[292])))
	jJ = Fn8875(m, bmK)
	a = m.M
	if jJ == 0 {
		ce = g9
		cf = FL
		goto q
	}
	bmL = m.G1
	bmM = *(*int32)(unsafe.Add(a, uint32(bmL)+uint32(_consts[290])))
	pf = Fn8875(m, bmM)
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
	ph = Fn8882(m, jJ, pf)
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
	akn = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < akn {
		goto mR
	}
	ako = akn + -1
	*(*int32)(unsafe.Add(a, uint32(jJ))) = ako
	if ako != 0 {
		goto mR
	}
	m.Env.X_Py_Dealloc(m, jJ)
	a = m.M
mR:
	akp = *(*int32)(unsafe.Add(a, uint32(pf)))
	if 1073741823 < akp {
		goto mS
	}
	akq = akp + -1
	*(*int32)(unsafe.Add(a, uint32(pf))) = akq
	if akq != 0 {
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
	akr = *(*int32)(unsafe.Add(a, uint32(ph)))
	if 1073741823 < akr {
		goto mT
	}
	aks = akr + -1
	*(*int32)(unsafe.Add(a, uint32(ph))) = aks
	if aks != 0 {
		goto mT
	}
	m.Env.X_Py_Dealloc(m, ph)
	a = m.M
mT:
	akt = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < akt {
		goto yX
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = akt + 1
yX:
	aA = Fn8877(m, br)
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
	aku = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < aku {
		goto mU
	}
	akv = aku + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = akv
	if akv != 0 {
		goto mU
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
mU:
	jL = 1
	aP = Fn8878(m, aA)
	a = m.M
	if aP == 0 {
		FM = 0
		aRf = FM
		aRg = jL
		aRh = FM
		aRi = 1584
		aRj = FM
		aRk = br
		aRl = aA
		goto e8
	}
	FN = m.G1
	akw = *(*int32)(unsafe.Add(a, uint32(FN)+uint32(_consts[321])))
	bmN = *(*int32)(unsafe.Add(a, uint32(FN)+uint32(_consts[91])))
	bmO = *(*int32)(unsafe.Add(a, uint32(FN)+uint32(_consts[322])))
	an = Fn8879(m, aP, aA, akw, akw, bmN, bmO)
	a = m.M
	if an == 0 {
		z4 = 0
		aPW = z4
		aPX = br
		aPY = z4
		aPZ = z4
		aP0 = z4
		goto fO
	}
	if aA == br {
		goto yY
	}
	bmP = m.G1
	bmQ = m.Env.PyDict_SetItemString(m, an, bmP+95045, br)
	a = m.M
	if !(0 <= bmQ) {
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
	akx = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < akx {
		goto mV
	}
	aky = akx + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = aky
	if aky != 0 {
		goto mV
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
mV:
	FO = 1695
	hh = m.Env.PyDict_New(m)
	a = m.M
	if hh == 0 {
		aPU = FO
		goto fP
	}
	akz = m.G1
	bmR = *(*int32)(unsafe.Add(a, uint32(akz)+uint32(_consts[96])))
	bmS = *(*int32)(unsafe.Add(a, uint32(akz)+uint32(_consts[310])))
	bmT = m.Env.PyDict_SetItem(m, hh, bmR, bmS)
	a = m.M
	if bmT < 0 {
		goto fQ
	}
	uX = m.G1
	FP = 0
	bmU = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[323])))
	bmV = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[91])))
	bmW = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[1])))
	bmX = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[324])))
	e6 = Fn8880(m, uX+862048, FP, bmU, FP, bmV, bmW, bmX)
	a = m.M
	if e6 == FP {
		goto fQ
	}
	bmY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e6)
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
	bmZ = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bm0 = m.G9
	bm1 = m.G1
	akA = *(*int32)(unsafe.Add(a, uint32(bm1)+uint32(_consts[313])))
	if bmZ != bm0 {
		goto yZ
	}
	bm2 = m.Env.PyDict_SetItem(m, an, akA, e6)
	a = m.M
	akB = bm2
y0:
	if 0 <= akB {
		goto y1
	}
	KV = e6
	KW = FO
	goto b5
yZ:
	bm3 = m.Env.PyObject_SetItem(m, an, akA, e6)
	a = m.M
	akB = bm3
	goto y0
y1:
	akC = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < akC {
		goto mW
	}
	akD = akC + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = akD
	if akD != 0 {
		goto mW
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
mW:
	z6 = 1698
	dD = m.Env.PyDict_New(m)
	a = m.M
	if dD == 0 {
		aPU = z6
		goto fP
	}
	akE = m.G1
	bm4 = *(*int32)(unsafe.Add(a, uint32(akE)+uint32(_consts[192])))
	bm5 = *(*int32)(unsafe.Add(a, uint32(akE)+uint32(_consts[193])))
	bm6 = m.Env.PyDict_SetItem(m, dD, bm4, bm5)
	a = m.M
	if bm6 < 0 {
		goto aW
	}
	akF = m.G1
	bm7 = *(*int32)(unsafe.Add(a, uint32(akF)+uint32(_consts[194])))
	bm8 = *(*int32)(unsafe.Add(a, uint32(akF)+uint32(_consts[74])))
	bm9 = m.Env.PyDict_SetItem(m, dD, bm7, bm8)
	a = m.M
	if bm9 < 0 {
		goto aW
	}
	akG = m.G1
	bna = *(*int32)(unsafe.Add(a, uint32(akG)+uint32(_consts[96])))
	bnb = *(*int32)(unsafe.Add(a, uint32(akG)+uint32(_consts[195])))
	bnc = m.Env.PyDict_SetItem(m, dD, bna, bnb)
	a = m.M
	if bnc < 0 {
		goto aW
	}
	uZ = m.G1
	bnd = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[325])))
	akH = 0
	bne = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[91])))
	bnf = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[1])))
	bng = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[326])))
	hi = Fn8880(m, uZ+862064, 2, bnd, akH, bne, bnf, bng)
	a = m.M
	if hi == akH {
		goto aW
	}
	bnh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hi)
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
	jM = Fn8883(m, hi)
	a = m.M
	if jM == 0 {
		akI = 0
		cU = aP
		cV = aA
		cW = akI
		cX = z6
		cY = hi
		cZ = an
		c0 = akI
		goto x
	}
	akJ = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < akJ {
		goto mX
	}
	akK = akJ + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = akK
	if akK != 0 {
		goto mX
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
mX:
	bni = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bnj = m.G9
	bnk = m.G1
	akL = *(*int32)(unsafe.Add(a, uint32(bnk)+uint32(_consts[198])))
	if bni != bnj {
		goto y2
	}
	bnl = m.Env.PyDict_SetItem(m, an, akL, jM)
	a = m.M
	akM = bnl
y3:
	if 0 <= akM {
		goto y4
	}
	KV = jM
	KW = z6
	goto b5
y2:
	bnm = m.Env.PyObject_SetItem(m, an, akL, jM)
	a = m.M
	akM = bnm
	goto y3
y4:
	akN = *(*int32)(unsafe.Add(a, uint32(jM)))
	if 1073741823 < akN {
		goto mY
	}
	akO = akN + -1
	*(*int32)(unsafe.Add(a, uint32(jM))) = akO
	if akO != 0 {
		goto mY
	}
	m.Env.X_Py_Dealloc(m, jM)
	a = m.M
mY:
	bnn = m.G1
	bno = *(*int32)(unsafe.Add(a, uint32(bnn)+uint32(_consts[57])))
	cz = Fn8875(m, bno)
	a = m.M
	if cz == 0 {
		goto fR
	}
	z7 = 0
	bnp = m.G1
	bnq = *(*int32)(unsafe.Add(a, uint32(bnp)+uint32(_consts[58])))
	hj = Fn8875(m, bnq)
	a = m.M
	if hj != 0 {
		goto y5
	}
	akT = 1739
y6:
	akU = 0
	ed = aP
	ee = akU
	ef = cz
	eg = z7
	eh = akT
	ei = an
	ej = akU
	ek = aA
	goto A
y7:
	bnx = m.G1
	akV = *(*int32)(unsafe.Add(a, uint32(bnx)+uint32(_consts[327])))
	bny = *(*int32)(unsafe.Add(a, uint32(hk)+4))
	akW = *(*int32)(unsafe.Add(a, uint32(bny)+72))
	if akW == 0 {
		goto y8
	}
	bnz = m.T0[akW].(func(*base.Module, int32, int32) int32)(m, hk, akV)
	a = m.M
	FQ = bnz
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
	bnr = m.G1
	akP = *(*int32)(unsafe.Add(a, uint32(bnr)+uint32(_consts[328])))
	bns = *(*int32)(unsafe.Add(a, uint32(hj)+4))
	akQ = *(*int32)(unsafe.Add(a, uint32(bns)+72))
	if akQ == 0 {
		goto zb
	}
	bnt = m.T0[akQ].(func(*base.Module, int32, int32) int32)(m, hj, akP)
	a = m.M
	jN = bnt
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
	bnu = m.Env.PyObject_GetAttr(m, hj, akP)
	a = m.M
	jN = bnu
	goto zc
zd:
	akR = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < akR {
		goto mZ
	}
	akS = akR + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = akS
	if akS != 0 {
		goto mZ
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
mZ:
	z8 = 1740
	bnv = m.G1
	bnw = *(*int32)(unsafe.Add(a, uint32(bnv)+uint32(_consts[58])))
	hk = Fn8875(m, bnw)
	a = m.M
	if hk != 0 {
		goto y7
	}
	akT = z8
	goto y6
y8:
	bnA = m.Env.PyObject_GetAttr(m, hk, akV)
	a = m.M
	FQ = bnA
	goto y9
za:
	akX = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < akX {
		goto m0
	}
	akY = akX + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = akY
	if akY != 0 {
		goto m0
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
m0:
	bnB = m.G1
	bnC = *(*int32)(unsafe.Add(a, uint32(bnB)+uint32(_consts[319])))
	pj = Fn8875(m, bnC)
	a = m.M
	if pj == 0 {
		akZ = 0
		ed = aP
		ee = akZ
		ef = cz
		eg = z7
		eh = 1741
		ei = an
		ej = akZ
		ek = aA
		goto A
	}
	bnD = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bnD
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pj
	FR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = FR
	ak0 = m.G1
	bnE = *(*int32)(unsafe.Add(a, uint32(ak0)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bnE
	jO = *(*int32)(unsafe.Add(a, uint32(ak0)+uint32(_consts[330])))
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
	ak1 = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < ak1 {
		goto ze
	}
	*(*int32)(unsafe.Add(a, uint32(jO))) = ak1 + 1
ze:
	bnF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	pk = m.Env.PyObject_Vectorcall(m, bnF, b+64|4, int32(-2147483647), jO)
	a = m.M
	ak2 = *(*int32)(unsafe.Add(a, uint32(pj)))
	if 1073741823 < ak2 {
		goto m1
	}
	ak3 = ak2 + -1
	*(*int32)(unsafe.Add(a, uint32(pj))) = ak3
	if ak3 != 0 {
		goto m1
	}
	m.Env.X_Py_Dealloc(m, pj)
	a = m.M
m1:
	ak4 = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < ak4 {
		goto m2
	}
	ak5 = ak4 + -1
	*(*int32)(unsafe.Add(a, uint32(jO))) = ak5
	if ak5 != 0 {
		goto m2
	}
	m.Env.X_Py_Dealloc(m, jO)
	a = m.M
m2:
	FS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ak6 = *(*int32)(unsafe.Add(a, uint32(FS)))
	if 1073741823 < ak6 {
		goto m3
	}
	ak7 = ak6 + -1
	*(*int32)(unsafe.Add(a, uint32(FS))) = ak7
	if ak7 != 0 {
		goto m3
	}
	m.Env.X_Py_Dealloc(m, FS)
	a = m.M
m3:
	ak8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak8
	if pk == 0 {
		ed = aP
		ee = FR
		ef = cz
		eg = 0
		eh = z8
		ei = an
		ej = ak8
		ek = aA
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pk
	ak9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak9
	bnG = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(bnG)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u1
	if u1 != 0 {
		goto zf
	}
	alj = pk
zg:
	ed = aP
	ee = alj
	ef = cz
	eg = 0
	eh = 1739
	ei = an
	ej = ak9
	ek = aA
	goto A
zh:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u2
	jP = Fn8876(m, cz, b+68, -2147483647)
	a = m.M
	alk = *(*int32)(unsafe.Add(a, uint32(u2)))
	if 1073741823 < alk {
		goto m4
	}
	all = alk + -1
	*(*int32)(unsafe.Add(a, uint32(u2))) = all
	if all != 0 {
		goto m4
	}
	m.Env.X_Py_Dealloc(m, u2)
	a = m.M
m4:
	alm = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < alm {
		goto m5
	}
	aln = alm + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = aln
	if aln != 0 {
		goto m5
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
m5:
	if jP == 0 {
		goto fR
	}
	bnI = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bnJ = m.G9
	bnK = m.G1
	alo = *(*int32)(unsafe.Add(a, uint32(bnK)+uint32(_consts[332])))
	if bnI != bnJ {
		goto zi
	}
	bnL = m.Env.PyDict_SetItem(m, an, alo, jP)
	a = m.M
	alp = bnL
zj:
	if 0 <= alp {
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
	ala = *(*int32)(unsafe.Add(a, uint32(u1)))
	if 1073741823 < ala {
		alb = u1
		goto zl
	}
	*(*int32)(unsafe.Add(a, uint32(u1))) = ala + 1
	bnH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	alb = bnH
zl:
	u2 = m.Env.PyObject_Vectorcall(m, jN, b+68, int32(-2147483648), alb)
	a = m.M
	alc = *(*int32)(unsafe.Add(a, uint32(pk)))
	if 1073741823 < alc {
		goto m6
	}
	ald = alc + -1
	*(*int32)(unsafe.Add(a, uint32(pk))) = ald
	if ald != 0 {
		goto m6
	}
	m.Env.X_Py_Dealloc(m, pk)
	a = m.M
m6:
	FT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ale = *(*int32)(unsafe.Add(a, uint32(FT)))
	if 1073741823 < ale {
		goto m7
	}
	alf = ale + -1
	*(*int32)(unsafe.Add(a, uint32(FT))) = alf
	if alf != 0 {
		goto m7
	}
	m.Env.X_Py_Dealloc(m, FT)
	a = m.M
m7:
	alg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = alg
	alh = *(*int32)(unsafe.Add(a, uint32(jN)))
	if 1073741823 < alh {
		goto m8
	}
	ali = alh + -1
	*(*int32)(unsafe.Add(a, uint32(jN))) = ali
	if ali != 0 {
		goto m8
	}
	m.Env.X_Py_Dealloc(m, jN)
	a = m.M
m8:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if u2 != 0 {
		goto zh
	}
	alj = alg
	goto zg
zi:
	bnM = m.Env.PyObject_SetItem(m, an, alo, jP)
	a = m.M
	alp = bnM
	goto zj
zk:
	alq = *(*int32)(unsafe.Add(a, uint32(jP)))
	if 1073741823 < alq {
		goto m9
	}
	alr = alq + -1
	*(*int32)(unsafe.Add(a, uint32(jP))) = alr
	if alr != 0 {
		goto m9
	}
	m.Env.X_Py_Dealloc(m, jP)
	a = m.M
m9:
	bnN = m.G1
	bnO = *(*int32)(unsafe.Add(a, uint32(bnN)+uint32(_consts[321])))
	jQ = Fn8881(m, aP, bnO, aA, an)
	a = m.M
	if jQ == 0 {
		Aa = 0
		aPW = Aa
		aPX = Aa
		aPY = an
		aPZ = Aa
		aP0 = Aa
		goto fO
	}
	bnP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jQ)
	a = m.M
	als = m.G1
	bnQ = *(*int32)(unsafe.Add(a, uint32(als)+uint32(_consts[1])))
	bnR = *(*int32)(unsafe.Add(a, uint32(als)+uint32(_consts[321])))
	bnS = m.Env.PyDict_SetItem(m, bnQ, bnR, jQ)
	a = m.M
	if !(0 <= bnS) {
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
	alt = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if 1073741823 < alt {
		goto na
	}
	alu = alt + -1
	*(*int32)(unsafe.Add(a, uint32(jQ))) = alu
	if alu != 0 {
		goto na
	}
	m.Env.X_Py_Dealloc(m, jQ)
	a = m.M
na:
	alv = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < alv {
		goto nb
	}
	alw = alv + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = alw
	if alw != 0 {
		goto nb
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
nb:
	alx = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < alx {
		goto nc
	}
	aly = alx + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = aly
	if aly != 0 {
		goto nc
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
nc:
	alz = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < alz {
		goto nd
	}
	alA = alz + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = alA
	if alA != 0 {
		goto nd
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
nd:
	alB = 1749
	e7 = m.Env.PyDict_New(m)
	a = m.M
	if e7 == 0 {
		yY = jL
		yZ = alB
		goto ah
	}
	alC = m.G1
	bnT = *(*int32)(unsafe.Add(a, uint32(alC)+uint32(_consts[314])))
	bnU = *(*int32)(unsafe.Add(a, uint32(alC)+uint32(_consts[290])))
	bnV = m.Env.PyDict_SetItem(m, e7, bnT, bnU)
	a = m.M
	if bnV < 0 {
		goto b6
	}
	alD = m.G1
	bnW = *(*int32)(unsafe.Add(a, uint32(alD)+uint32(_consts[96])))
	bnX = *(*int32)(unsafe.Add(a, uint32(alD)+uint32(_consts[123])))
	bnY = m.Env.PyDict_SetItem(m, e7, bnW, bnX)
	a = m.M
	if bnY < 0 {
		goto b6
	}
	u3 = m.G1
	FU = 0
	bnZ = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[333])))
	bn0 = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[91])))
	bn1 = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[1])))
	bn2 = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[334])))
	hl = Fn8880(m, u3+862080, FU, bnZ, FU, bn0, bn1, bn2)
	a = m.M
	if hl == FU {
		goto b6
	}
	bn3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hl)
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
	alE = 0
	alF = m.G1
	bn4 = *(*int32)(unsafe.Add(a, uint32(alF)+uint32(_consts[1])))
	bn5 = *(*int32)(unsafe.Add(a, uint32(alF)+uint32(_consts[333])))
	bn6 = m.Env.PyDict_SetItem(m, bn4, bn5, hl)
	a = m.M
	if !(alE <= bn6) {
		pl = 0
		c = hl
		d = b
		e = alE
		f = pl
		g = 1749
		h = pl
		i = pl
		j = pl
		k = pl
		l = pl
		goto a
	}
	alG = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < alG {
		goto ne
	}
	alH = alG + -1
	*(*int32)(unsafe.Add(a, uint32(hl))) = alH
	if alH != 0 {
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
	alI = m.G1
	bn7 = *(*int32)(unsafe.Add(a, uint32(alI)+uint32(_consts[314])))
	bn8 = *(*int32)(unsafe.Add(a, uint32(alI)+uint32(_consts[335])))
	bn9 = m.Env.PyDict_SetItem(m, cN, bn7, bn8)
	a = m.M
	if bn9 < 0 {
		goto b7
	}
	alJ = m.G1
	boa = *(*int32)(unsafe.Add(a, uint32(alJ)+uint32(_consts[316])))
	bob = *(*int32)(unsafe.Add(a, uint32(alJ)+uint32(_consts[317])))
	boc = m.Env.PyDict_SetItem(m, cN, boa, bob)
	a = m.M
	if boc < 0 {
		goto b7
	}
	alK = m.G1
	bod = *(*int32)(unsafe.Add(a, uint32(alK)+uint32(_consts[96])))
	boe = *(*int32)(unsafe.Add(a, uint32(alK)+uint32(_consts[336])))
	bof = m.Env.PyDict_SetItem(m, cN, bod, boe)
	a = m.M
	if bof < 0 {
		goto b7
	}
	u5 = m.G1
	alL = 0
	bog = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[337])))
	boh = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[91])))
	boi = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[1])))
	boj = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[338])))
	hm = Fn8880(m, u5+862096, alL, bog, alL, boh, boi, boj)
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
	bok = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hm)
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
	alM = 0
	alN = m.G1
	bol = *(*int32)(unsafe.Add(a, uint32(alN)+uint32(_consts[1])))
	bom = *(*int32)(unsafe.Add(a, uint32(alN)+uint32(_consts[337])))
	bon = m.Env.PyDict_SetItem(m, bol, bom, hm)
	a = m.M
	if alM <= bon {
		goto yy
	}
	alO = jL
	alP = 1753
	alQ = alM
	alR = hm
	goto yx
yz:
	pn = Fn8882(m, jS, pm)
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
	alX = *(*int32)(unsafe.Add(a, uint32(jS)))
	if 1073741823 < alX {
		goto nf
	}
	alY = alX + -1
	*(*int32)(unsafe.Add(a, uint32(jS))) = alY
	if alY != 0 {
		goto nf
	}
	m.Env.X_Py_Dealloc(m, jS)
	a = m.M
nf:
	alZ = *(*int32)(unsafe.Add(a, uint32(pm)))
	if 1073741823 < alZ {
		goto ng
	}
	al0 = alZ + -1
	*(*int32)(unsafe.Add(a, uint32(pm))) = al0
	if al0 != 0 {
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
	al1 = *(*int32)(unsafe.Add(a, uint32(pn)))
	if 1073741823 < al1 {
		goto nh
	}
	al2 = al1 + -1
	*(*int32)(unsafe.Add(a, uint32(pn))) = al2
	if al2 != 0 {
		goto nh
	}
	m.Env.X_Py_Dealloc(m, pn)
	a = m.M
nh:
	al3 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < al3 {
		goto zm
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = al3 + 1
zm:
	FW = 1764
	aK = Fn8877(m, bM)
	a = m.M
	if aK != 0 {
		goto zn
	}
	u7 = 0
	al6 = u7
	al7 = u7
	al8 = u7
	al9 = bM
	ama = u7
	amb = u7
zo:
	c = bM
	d = b
	e = al6
	f = al7
	g = FW
	h = al8
	i = al9
	j = 0
	k = ama
	l = amb
	goto a
zp:
	amc = m.G1
	amd = *(*int32)(unsafe.Add(a, uint32(amc)+uint32(_consts[339])))
	bos = *(*int32)(unsafe.Add(a, uint32(amc)+uint32(_consts[91])))
	as = Fn8879(m, a4, aK, amd, amd, bos, 0)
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
	al4 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < al4 {
		goto ni
	}
	al5 = al4 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = al5
	if al5 != 0 {
		goto ni
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ni:
	a4 = Fn8878(m, aK)
	a = m.M
	if a4 != 0 {
		goto zp
	}
	u8 = 0
	al6 = aK
	al7 = u8
	al8 = u8
	al9 = u8
	ama = u8
	amb = u8
	goto zo
zq:
	if aK == bM {
		goto zr
	}
	bot = m.G1
	bou = m.Env.PyDict_SetItemString(m, as, bot+95045, bM)
	a = m.M
	if !(0 <= bou) {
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
	ame = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ame {
		goto nj
	}
	amf = ame + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = amf
	if amf != 0 {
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
	amg = m.G1
	bov = *(*int32)(unsafe.Add(a, uint32(amg)+uint32(_consts[340])))
	bow = *(*int32)(unsafe.Add(a, uint32(amg)+uint32(_consts[341])))
	box = m.Env.PyDict_SetItem(m, e8, bov, bow)
	a = m.M
	if box < 0 {
		goto b9
	}
	amh = m.G1
	boy = *(*int32)(unsafe.Add(a, uint32(amh)+uint32(_consts[342])))
	boz = *(*int32)(unsafe.Add(a, uint32(amh)+uint32(_consts[343])))
	boA = m.Env.PyDict_SetItem(m, e8, boy, boz)
	a = m.M
	if boA < 0 {
		goto b9
	}
	boB = *(*int32)(unsafe.Add(a, uint32(as)+4))
	boC = m.G9
	boD = m.G1
	ami = *(*int32)(unsafe.Add(a, uint32(boD)+uint32(_consts[95])))
	if boB != boC {
		goto zs
	}
	boE = m.Env.PyDict_SetItem(m, as, ami, e8)
	a = m.M
	amj = boE
zt:
	if amj < 0 {
		goto b9
	}
	amk = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < amk {
		goto nk
	}
	aml = amk + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = aml
	if aml != 0 {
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
	KT = 0
	KU = 1768
	goto b8
zs:
	boF = m.Env.PyObject_SetItem(m, as, ami, e8)
	a = m.M
	amj = boF
	goto zt
zu:
	amm = m.G1
	boG = *(*int32)(unsafe.Add(a, uint32(amm)+uint32(_consts[192])))
	boH = *(*int32)(unsafe.Add(a, uint32(amm)+uint32(_consts[193])))
	boI = m.Env.PyDict_SetItem(m, dE, boG, boH)
	a = m.M
	if boI < 0 {
		goto aX
	}
	amn = m.G1
	boJ = *(*int32)(unsafe.Add(a, uint32(amn)+uint32(_consts[194])))
	boK = *(*int32)(unsafe.Add(a, uint32(amn)+uint32(_consts[74])))
	boL = m.Env.PyDict_SetItem(m, dE, boJ, boK)
	a = m.M
	if boL < 0 {
		goto aX
	}
	amo = m.G1
	boM = *(*int32)(unsafe.Add(a, uint32(amo)+uint32(_consts[96])))
	boN = *(*int32)(unsafe.Add(a, uint32(amo)+uint32(_consts[195])))
	boO = m.Env.PyDict_SetItem(m, dE, boM, boN)
	a = m.M
	if boO < 0 {
		goto aX
	}
	va = m.G1
	boP = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[344])))
	amp = 0
	boQ = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[91])))
	boR = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[1])))
	boS = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[345])))
	hn = Fn8880(m, va+862112, 2, boP, amp, boQ, boR, boS)
	a = m.M
	if hn == amp {
		goto aX
	}
	boT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hn)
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
	jT = Fn8883(m, hn)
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
	amq = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < amq {
		goto nl
	}
	amr = amq + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = amr
	if amr != 0 {
		goto nl
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
nl:
	boU = *(*int32)(unsafe.Add(a, uint32(as)+4))
	boV = m.G9
	boW = m.G1
	ams = *(*int32)(unsafe.Add(a, uint32(boW)+uint32(_consts[198])))
	if boU != boV {
		goto zv
	}
	boX = m.Env.PyDict_SetItem(m, as, ams, jT)
	a = m.M
	amt = boX
zw:
	amu = 0
	if amu <= amt {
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
	l = amu
	goto a
zv:
	boY = m.Env.PyObject_SetItem(m, as, ams, jT)
	a = m.M
	amt = boY
	goto zw
zx:
	amv = *(*int32)(unsafe.Add(a, uint32(jT)))
	if 1073741823 < amv {
		goto nm
	}
	amw = amv + -1
	*(*int32)(unsafe.Add(a, uint32(jT))) = amw
	if amw != 0 {
		goto nm
	}
	m.Env.X_Py_Dealloc(m, jT)
	a = m.M
nm:
	boZ = m.G1
	bo0 = *(*int32)(unsafe.Add(a, uint32(boZ)+uint32(_consts[57])))
	dF = Fn8875(m, bo0)
	a = m.M
	if dF == 0 {
		goto fT
	}
	amx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = amx
	bo1 = m.G1
	bo2 = *(*int32)(unsafe.Add(a, uint32(bo1)+uint32(_consts[58])))
	vd = Fn8875(m, bo2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = vd
	if vd == amx {
		goto fU
	}
	bo3 = m.G1
	amy = *(*int32)(unsafe.Add(a, uint32(bo3)+uint32(_consts[328])))
	bo4 = *(*int32)(unsafe.Add(a, uint32(vd)+4))
	amz = *(*int32)(unsafe.Add(a, uint32(bo4)+72))
	if amz == 0 {
		goto zy
	}
	bo5 = m.T0[amz].(func(*base.Module, int32, int32) int32)(m, vd, amy)
	a = m.M
	cA = bo5
zz:
	if cA == 0 {
		goto fU
	}
	FY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	amA = *(*int32)(unsafe.Add(a, uint32(FY)))
	if 1073741823 < amA {
		goto nn
	}
	amB = amA + -1
	*(*int32)(unsafe.Add(a, uint32(FY))) = amB
	if amB != 0 {
		goto nn
	}
	m.Env.X_Py_Dealloc(m, FY)
	a = m.M
nn:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	Ae = 1810
	bo7 = m.G1
	bo8 = *(*int32)(unsafe.Add(a, uint32(bo7)+uint32(_consts[58])))
	ho = Fn8875(m, bo8)
	a = m.M
	if ho != 0 {
		goto zA
	}
	F2 = 0
	F3 = Ae
	F4 = cA
no:
	am0 = 0
	Q = b
	R = F2
	S = aK
	N = as
	T = F3
	U = am0
	V = a4
	W = am0
	X = F4
	Y = dF
	goto d
zy:
	bo6 = m.Env.PyObject_GetAttr(m, vd, amy)
	a = m.M
	cA = bo6
	goto zz
zB:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ve
	jW = Fn8876(m, dF, b+68, -2147483647)
	a = m.M
	am1 = *(*int32)(unsafe.Add(a, uint32(ve)))
	if 1073741823 < am1 {
		goto np
	}
	am2 = am1 + -1
	*(*int32)(unsafe.Add(a, uint32(ve))) = am2
	if am2 != 0 {
		goto np
	}
	m.Env.X_Py_Dealloc(m, ve)
	a = m.M
np:
	am3 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < am3 {
		goto nq
	}
	am4 = am3 + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = am4
	if am4 != 0 {
		goto nq
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
nq:
	if jW == 0 {
		goto fT
	}
	bpj = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bpk = m.G9
	bpl = m.G1
	am5 = *(*int32)(unsafe.Add(a, uint32(bpl)+uint32(_consts[332])))
	if bpj != bpk {
		goto zC
	}
	bpm = m.Env.PyDict_SetItem(m, as, am5, jW)
	a = m.M
	am6 = bpm
zD:
	am7 = 0
	if am7 <= am6 {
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
	l = am7
	goto a
zA:
	bo9 = m.G1
	amC = *(*int32)(unsafe.Add(a, uint32(bo9)+uint32(_consts[327])))
	bpa = *(*int32)(unsafe.Add(a, uint32(ho)+4))
	amD = *(*int32)(unsafe.Add(a, uint32(bpa)+72))
	if amD == 0 {
		goto zF
	}
	bpb = m.T0[amD].(func(*base.Module, int32, int32) int32)(m, ho, amC)
	a = m.M
	hp = bpb
zG:
	if hp != 0 {
		goto zH
	}
	F2 = ho
	F3 = Ae
	F4 = cA
	goto no
zF:
	bpc = m.Env.PyObject_GetAttr(m, ho, amC)
	a = m.M
	hp = bpc
	goto zG
zH:
	amE = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < amE {
		goto nr
	}
	amF = amE + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = amF
	if amF != 0 {
		goto nr
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
nr:
	bpd = m.G1
	bpe = *(*int32)(unsafe.Add(a, uint32(bpd)+uint32(_consts[337])))
	pp = Fn8875(m, bpe)
	a = m.M
	if pp == 0 {
		amG = 0
		Q = b
		R = amG
		S = aK
		N = as
		T = 1811
		U = amG
		V = a4
		W = hp
		X = cA
		Y = dF
		goto d
	}
	bpf = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bpf
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pp
	FZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = FZ
	amH = m.G1
	bpg = *(*int32)(unsafe.Add(a, uint32(amH)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bpg
	jU = *(*int32)(unsafe.Add(a, uint32(amH)+uint32(_consts[330])))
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
	amI = *(*int32)(unsafe.Add(a, uint32(jU)))
	if 1073741823 < amI {
		goto zI
	}
	*(*int32)(unsafe.Add(a, uint32(jU))) = amI + 1
zI:
	bph = m.Env.PyObject_Vectorcall(m, hp, b+64|4, int32(-2147483647), jU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bph
	amJ = *(*int32)(unsafe.Add(a, uint32(pp)))
	if 1073741823 < amJ {
		goto ns
	}
	amK = amJ + -1
	*(*int32)(unsafe.Add(a, uint32(pp))) = amK
	if amK != 0 {
		goto ns
	}
	m.Env.X_Py_Dealloc(m, pp)
	a = m.M
ns:
	amL = *(*int32)(unsafe.Add(a, uint32(jU)))
	if 1073741823 < amL {
		goto nt
	}
	amM = amL + -1
	*(*int32)(unsafe.Add(a, uint32(jU))) = amM
	if amM != 0 {
		goto nt
	}
	m.Env.X_Py_Dealloc(m, jU)
	a = m.M
nt:
	amN = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < amN {
		goto nu
	}
	amO = amN + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = amO
	if amO != 0 {
		goto nu
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
nu:
	amP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if amP == 0 {
		amQ = 0
		Q = b
		R = amQ
		S = aK
		N = as
		T = Ae
		U = FZ
		V = a4
		W = amQ
		X = cA
		Y = dF
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = amP
	F0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F0
	bpi = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(bpi)+uint32(_consts[331])))
	if jV == F0 {
		amZ = cA
		goto zJ
	}
	amR = *(*int32)(unsafe.Add(a, uint32(jV)))
	if 1073741823 < amR {
		goto zK
	}
	*(*int32)(unsafe.Add(a, uint32(jV))) = amR + 1
zK:
	ve = m.Env.PyObject_Vectorcall(m, cA, b+68, int32(-2147483648), jV)
	a = m.M
	amS = 0
	Fn8862(m, amS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = amS
	F1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	amT = *(*int32)(unsafe.Add(a, uint32(F1)))
	if 1073741823 < amT {
		goto nv
	}
	amU = amT + -1
	*(*int32)(unsafe.Add(a, uint32(F1))) = amU
	if amU != 0 {
		goto nv
	}
	m.Env.X_Py_Dealloc(m, F1)
	a = m.M
nv:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	amV = *(*int32)(unsafe.Add(a, uint32(jV)))
	if 1073741823 < amV {
		goto nw
	}
	amW = amV + -1
	*(*int32)(unsafe.Add(a, uint32(jV))) = amW
	if amW != 0 {
		goto nw
	}
	m.Env.X_Py_Dealloc(m, jV)
	a = m.M
nw:
	amX = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < amX {
		goto nx
	}
	amY = amX + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = amY
	if amY != 0 {
		goto nx
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
nx:
	if ve != 0 {
		goto zB
	}
	amZ = 0
zJ:
	F2 = F0
	F3 = 1809
	F4 = amZ
	goto no
zC:
	bpn = m.Env.PyObject_SetItem(m, as, am5, jW)
	a = m.M
	am6 = bpn
	goto zD
zE:
	am8 = *(*int32)(unsafe.Add(a, uint32(jW)))
	if 1073741823 < am8 {
		goto ny
	}
	am9 = am8 + -1
	*(*int32)(unsafe.Add(a, uint32(jW))) = am9
	if am9 != 0 {
		goto ny
	}
	m.Env.X_Py_Dealloc(m, jW)
	a = m.M
ny:
	bpo = m.G1
	bpp = *(*int32)(unsafe.Add(a, uint32(bpo)+uint32(_consts[339])))
	jX = Fn8881(m, a4, bpp, aK, as)
	a = m.M
	if jX == 0 {
		goto fS
	}
	bpq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jX)
	a = m.M
	ana = 0
	anb = m.G1
	bpr = *(*int32)(unsafe.Add(a, uint32(anb)+uint32(_consts[1])))
	bps = *(*int32)(unsafe.Add(a, uint32(anb)+uint32(_consts[339])))
	bpt = m.Env.PyDict_SetItem(m, bpr, bps, jX)
	a = m.M
	if !(ana <= bpt) {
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
		l = ana
		goto a
	}
	anc = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < anc {
		goto nz
	}
	and = anc + -1
	*(*int32)(unsafe.Add(a, uint32(jX))) = and
	if and != 0 {
		goto nz
	}
	m.Env.X_Py_Dealloc(m, jX)
	a = m.M
nz:
	ane = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ane {
		goto nA
	}
	anf = ane + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = anf
	if anf != 0 {
		goto nA
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
nA:
	ang = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ang {
		goto nB
	}
	anh = ang + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = anh
	if anh != 0 {
		goto nB
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
nB:
	ani = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ani {
		goto nC
	}
	anj = ani + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = anj
	if anj != 0 {
		goto nC
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
nC:
	Af = 1819
	bpu = m.G1
	bpv = *(*int32)(unsafe.Add(a, uint32(bpu)+uint32(_consts[339])))
	pq = Fn8875(m, bpv)
	a = m.M
	if pq == 0 {
		ce = Ac
		cf = Af
		goto q
	}
	bpw = m.G26
	pr = Fn8882(m, pq, bpw)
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
	ank = *(*int32)(unsafe.Add(a, uint32(pq)))
	if 1073741823 < ank {
		goto nD
	}
	anl = ank + -1
	*(*int32)(unsafe.Add(a, uint32(pq))) = anl
	if anl != 0 {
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
		anm = 0
		gf = anm
		gg = Ag
		gh = anm
		gi = Af
		gj = pr
		goto L
	}
	ann = *(*int32)(unsafe.Add(a, uint32(pr)))
	if 1073741823 < ann {
		goto nE
	}
	ano = ann + -1
	*(*int32)(unsafe.Add(a, uint32(pr))) = ano
	if ano != 0 {
		goto nE
	}
	m.Env.X_Py_Dealloc(m, pr)
	a = m.M
nE:
	anp = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < anp {
		goto zL
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = anp + 1
zL:
	bO = Fn8877(m, bN)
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
	anq = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < anq {
		goto nF
	}
	anr = anq + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = anr
	if anr != 0 {
		goto nF
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
nF:
	b7 = Fn8878(m, bO)
	a = m.M
	if b7 != 0 {
		goto zM
	}
	F7 = 0
	anu = F7
	anv = 1819
	anw = F7
	anx = F7
zN:
	F9 = 0
	Q = b
	R = anu
	S = bN
	N = bO
	T = anv
	U = F9
	V = anw
	W = anx
	X = F9
	Y = F9
	goto d
zO:
	if bO == bN {
		goto nG
	}
	anz = 0
	bpz = m.G1
	bpA = m.Env.PyDict_SetItemString(m, ak, bpz+95045, bN)
	a = m.M
	if anz <= bpA {
		goto nG
	}
	KQ = bN
	KR = 1819
	KS = anz
	goto ca
zM:
	F8 = m.G1
	ans = *(*int32)(unsafe.Add(a, uint32(F8)+uint32(_consts[346])))
	bpx = *(*int32)(unsafe.Add(a, uint32(F8)+uint32(_consts[91])))
	bpy = *(*int32)(unsafe.Add(a, uint32(F8)+uint32(_consts[347])))
	ak = Fn8879(m, b7, bO, ans, ans, bpx, bpy)
	a = m.M
	if ak != 0 {
		goto zO
	}
	ant = 0
	anu = ant
	anv = 1819
	anw = b7
	anx = ant
	goto zN
nG:
	anA = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < anA {
		goto nH
	}
	anB = anA + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = anB
	if anB != 0 {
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
	anC = m.G1
	bpB = *(*int32)(unsafe.Add(a, uint32(anC)+uint32(_consts[340])))
	bpC = *(*int32)(unsafe.Add(a, uint32(anC)+uint32(_consts[341])))
	bpD = m.Env.PyDict_SetItem(m, e9, bpB, bpC)
	a = m.M
	if bpD < 0 {
		goto cb
	}
	anD = m.G1
	bpE = *(*int32)(unsafe.Add(a, uint32(anD)+uint32(_consts[342])))
	bpF = *(*int32)(unsafe.Add(a, uint32(anD)+uint32(_consts[343])))
	bpG = m.Env.PyDict_SetItem(m, e9, bpE, bpF)
	a = m.M
	if bpG < 0 {
		goto cb
	}
	bpH = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bpI = m.G9
	bpJ = m.G1
	anE = *(*int32)(unsafe.Add(a, uint32(bpJ)+uint32(_consts[95])))
	if bpH != bpI {
		goto zP
	}
	bpK = m.Env.PyDict_SetItem(m, ak, anE, e9)
	a = m.M
	anF = bpK
zQ:
	if anF < 0 {
		goto cb
	}
	anG = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < anG {
		goto nI
	}
	anH = anG + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = anH
	if anH != 0 {
		goto nI
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
nI:
	bpM = m.G1
	bpN = *(*int32)(unsafe.Add(a, uint32(bpM)+uint32(_consts[58])))
	hq = Fn8875(m, bpN)
	a = m.M
	if hq == 0 {
		goto fY
	}
	bpO = m.G1
	anI = *(*int32)(unsafe.Add(a, uint32(bpO)+uint32(_consts[348])))
	bpP = *(*int32)(unsafe.Add(a, uint32(hq)+4))
	anJ = *(*int32)(unsafe.Add(a, uint32(bpP)+72))
	if anJ == 0 {
		goto zR
	}
	bpQ = m.T0[anJ].(func(*base.Module, int32, int32) int32)(m, hq, anI)
	a = m.M
	pt = bpQ
zS:
	if pt != 0 {
		goto zT
	}
	aPK = 0
	aPL = hq
	goto fW
zP:
	bpL = m.Env.PyObject_SetItem(m, ak, anE, e9)
	a = m.M
	anF = bpL
	goto zQ
zR:
	bpR = m.Env.PyObject_GetAttr(m, hq, anI)
	a = m.M
	pt = bpR
	goto zS
zT:
	anK = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < anK {
		goto nJ
	}
	anL = anK + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = anL
	if anL != 0 {
		goto nJ
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
nJ:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	jY = Fn8876(m, pt, b+68, -2147483648)
	a = m.M
	anM = *(*int32)(unsafe.Add(a, uint32(pt)))
	if 1073741823 < anM {
		goto nK
	}
	anN = anM + -1
	*(*int32)(unsafe.Add(a, uint32(pt))) = anN
	if anN != 0 {
		goto nK
	}
	m.Env.X_Py_Dealloc(m, pt)
	a = m.M
nK:
	if jY == 0 {
		goto fY
	}
	bpS = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bpT = m.G9
	bpU = m.G1
	anO = *(*int32)(unsafe.Add(a, uint32(bpU)+uint32(_consts[340])))
	if bpS != bpT {
		goto zU
	}
	bpV = m.Env.PyDict_SetItem(m, ak, anO, jY)
	a = m.M
	anP = bpV
zV:
	if 0 <= anP {
		goto zW
	}
	aPJ = jY
	goto fX
zU:
	bpW = m.Env.PyObject_SetItem(m, ak, anO, jY)
	a = m.M
	anP = bpW
	goto zV
zW:
	anQ = *(*int32)(unsafe.Add(a, uint32(jY)))
	if 1073741823 < anQ {
		goto nL
	}
	anR = anQ + -1
	*(*int32)(unsafe.Add(a, uint32(jY))) = anR
	if anR != 0 {
		goto nL
	}
	m.Env.X_Py_Dealloc(m, jY)
	a = m.M
nL:
	bpX = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bpY = m.G9
	anS = m.G1
	anT = *(*int32)(unsafe.Add(a, uint32(anS)+uint32(_consts[349])))
	anU = *(*int32)(unsafe.Add(a, uint32(anS)+uint32(_consts[342])))
	if bpX != bpY {
		goto zX
	}
	bpZ = m.Env.PyDict_SetItem(m, ak, anU, anT)
	a = m.M
	anV = bpZ
zY:
	Ga = 0
	if Ga <= anV {
		goto zZ
	}
	Cf = Ga
	Cg = 1880
	goto aY
zX:
	bp0 = m.Env.PyObject_SetItem(m, ak, anU, anT)
	a = m.M
	anV = bp0
	goto zY
zZ:
	hr = m.Env.PyDict_New(m)
	a = m.M
	if hr == 0 {
		aPI = Ga
		goto fZ
	}
	anW = m.G1
	bp1 = *(*int32)(unsafe.Add(a, uint32(anW)+uint32(_consts[96])))
	bp2 = *(*int32)(unsafe.Add(a, uint32(anW)+uint32(_consts[97])))
	bp3 = m.Env.PyDict_SetItem(m, hr, bp1, bp2)
	a = m.M
	if bp3 < 0 {
		goto f0
	}
	vg = m.G1
	Gb = 0
	bp4 = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[350])))
	bp5 = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[91])))
	bp6 = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[1])))
	bp7 = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[351])))
	fa = Fn8880(m, vg+862128, Gb, bp4, Gb, bp5, bp6, bp7)
	a = m.M
	if fa == Gb {
		goto f0
	}
	bp8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fa)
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
	bp9 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bqa = m.G9
	bqb = m.G1
	anX = *(*int32)(unsafe.Add(a, uint32(bqb)+uint32(_consts[352])))
	if bp9 != bqa {
		goto z0
	}
	bqc = m.Env.PyDict_SetItem(m, ak, anX, fa)
	a = m.M
	anY = bqc
z1:
	anZ = 0
	if anZ <= anY {
		goto z2
	}
	aPF = anZ
	aPG = fa
	aPH = 1882
	goto f1
z0:
	bqd = m.Env.PyObject_SetItem(m, ak, anX, fa)
	a = m.M
	anY = bqd
	goto z1
z2:
	an0 = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < an0 {
		goto nM
	}
	an1 = an0 + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = an1
	if an1 != 0 {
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
	an2 = 0
	an3 = m.G1
	bqe = *(*int32)(unsafe.Add(a, uint32(an3)+uint32(_consts[96])))
	bqf = *(*int32)(unsafe.Add(a, uint32(an3)+uint32(_consts[97])))
	bqg = m.Env.PyDict_SetItem(m, hs, bqe, bqf)
	a = m.M
	if bqg < an2 {
		aPB = an2
		goto f3
	}
	Ai = 0
	vi = m.G1
	bqh = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[353])))
	bqi = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[91])))
	bqj = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[1])))
	bqk = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[354])))
	fb = Fn8880(m, vi+862144, Ai, bqh, Ai, bqi, bqj, bqk)
	a = m.M
	if fb == Ai {
		aPB = Ai
		goto f3
	}
	bql = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fb)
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
	bqm = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bqn = m.G9
	bqo = m.G1
	an4 = *(*int32)(unsafe.Add(a, uint32(bqo)+uint32(_consts[100])))
	if bqm != bqn {
		goto z3
	}
	bqp = m.Env.PyDict_SetItem(m, ak, an4, fb)
	a = m.M
	an5 = bqp
z4:
	an6 = 0
	if an6 <= an5 {
		goto z5
	}
	KQ = fb
	KR = 1885
	KS = an6
	goto ca
z3:
	bqq = m.Env.PyObject_SetItem(m, ak, an4, fb)
	a = m.M
	an5 = bqq
	goto z4
z5:
	an7 = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < an7 {
		goto nN
	}
	an8 = an7 + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = an8
	if an8 != 0 {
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
	an9 = m.G1
	bqr = *(*int32)(unsafe.Add(a, uint32(an9)+uint32(_consts[286])))
	bqs = *(*int32)(unsafe.Add(a, uint32(an9)+uint32(_consts[205])))
	bqt = m.Env.PyDict_SetItem(m, fc, bqr, bqs)
	a = m.M
	if bqt < 0 {
		goto cc
	}
	aoa = m.G1
	bqu = *(*int32)(unsafe.Add(a, uint32(aoa)+uint32(_consts[96])))
	bqv = *(*int32)(unsafe.Add(a, uint32(aoa)+uint32(_consts[94])))
	bqw = m.Env.PyDict_SetItem(m, fc, bqu, bqv)
	a = m.M
	if bqw < 0 {
		goto cc
	}
	vl = m.G1
	Gc = 0
	bqx = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[355])))
	bqy = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[91])))
	bqz = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[1])))
	bqA = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[356])))
	fd = Fn8880(m, vl+862160, Gc, bqx, Gc, bqy, bqz, bqA)
	a = m.M
	if fd == Gc {
		goto cc
	}
	bqB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fd)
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
	bqC = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bqD = m.G9
	bqE = m.G1
	aob = *(*int32)(unsafe.Add(a, uint32(bqE)+uint32(_consts[289])))
	if bqC != bqD {
		goto z6
	}
	bqF = m.Env.PyDict_SetItem(m, ak, aob, fd)
	a = m.M
	aoc = bqF
z7:
	aod = 0
	if aod <= aoc {
		goto z8
	}
	aPF = aod
	aPG = fd
	aPH = 1888
	goto f1
z6:
	bqG = m.Env.PyObject_SetItem(m, ak, aob, fd)
	a = m.M
	aoc = bqG
	goto z7
z8:
	aoe = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < aoe {
		goto nO
	}
	aof = aoe + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = aof
	if aof != 0 {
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
	aog = 0
	aoh = m.G1
	bqH = *(*int32)(unsafe.Add(a, uint32(aoh)+uint32(_consts[96])))
	bqI = *(*int32)(unsafe.Add(a, uint32(aoh)+uint32(_consts[123])))
	bqJ = m.Env.PyDict_SetItem(m, ht, bqH, bqI)
	a = m.M
	if bqJ < aog {
		aPA = aog
		goto f4
	}
	Aj = 0
	vn = m.G1
	bqK = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[357])))
	bqL = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[91])))
	bqM = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[1])))
	bqN = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[358])))
	fe = Fn8880(m, vn+862176, Aj, bqK, Aj, bqL, bqM, bqN)
	a = m.M
	if fe == Aj {
		aPA = Aj
		goto f4
	}
	bqO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fe)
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
	bqP = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bqQ = m.G9
	bqR = m.G1
	aoi = *(*int32)(unsafe.Add(a, uint32(bqR)+uint32(_consts[313])))
	if bqP != bqQ {
		goto z9
	}
	bqS = m.Env.PyDict_SetItem(m, ak, aoi, fe)
	a = m.M
	aoj = bqS
Aa:
	aok = 0
	if aok <= aoj {
		goto Ab
	}
	KQ = fe
	KR = 1898
	KS = aok
	goto ca
z9:
	bqT = m.Env.PyObject_SetItem(m, ak, aoi, fe)
	a = m.M
	aoj = bqT
	goto Aa
Ab:
	aol = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < aol {
		goto nP
	}
	aom = aol + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = aom
	if aom != 0 {
		goto nP
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
nP:
	bqU = m.G1
	bqV = *(*int32)(unsafe.Add(a, uint32(bqU)+uint32(_consts[346])))
	jZ = Fn8881(m, b7, bqV, bO, ak)
	a = m.M
	if jZ == 0 {
		Ce = Ah
		goto aZ
	}
	bqW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jZ)
	a = m.M
	aon = m.G1
	bqX = *(*int32)(unsafe.Add(a, uint32(aon)+uint32(_consts[1])))
	bqY = *(*int32)(unsafe.Add(a, uint32(aon)+uint32(_consts[346])))
	bqZ = m.Env.PyDict_SetItem(m, bqX, bqY, jZ)
	a = m.M
	if !(0 <= bqZ) {
		Cf = jZ
		Cg = Ah
		goto aY
	}
	aoo = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if 1073741823 < aoo {
		goto nQ
	}
	aop = aoo + -1
	*(*int32)(unsafe.Add(a, uint32(jZ))) = aop
	if aop != 0 {
		goto nQ
	}
	m.Env.X_Py_Dealloc(m, jZ)
	a = m.M
nQ:
	aoq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aoq {
		goto nR
	}
	aor = aoq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = aor
	if aor != 0 {
		goto nR
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
nR:
	aos = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < aos {
		goto nS
	}
	aot = aos + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = aot
	if aot != 0 {
		goto nS
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
nS:
	aou = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < aou {
		goto nT
	}
	aov = aou + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = aov
	if aov != 0 {
		goto nT
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
nT:
	bq0 = m.G1
	bq1 = *(*int32)(unsafe.Add(a, uint32(bq0)+uint32(_consts[339])))
	pu = Fn8875(m, bq1)
	a = m.M
	if pu == 0 {
		iI = Ag
		iJ = 1902
		iK = 0
		goto O
	}
	bq2 = m.G30
	pv = Fn8882(m, pu, bq2)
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
	aow = *(*int32)(unsafe.Add(a, uint32(pu)))
	if 1073741823 < aow {
		goto nU
	}
	aox = aow + -1
	*(*int32)(unsafe.Add(a, uint32(pu))) = aox
	if aox != 0 {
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
	aoy = *(*int32)(unsafe.Add(a, uint32(pv)))
	if 1073741823 < aoy {
		goto nV
	}
	aoz = aoy + -1
	*(*int32)(unsafe.Add(a, uint32(pv))) = aoz
	if aoz != 0 {
		goto nV
	}
	m.Env.X_Py_Dealloc(m, pv)
	a = m.M
nV:
	aoA = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < aoA {
		goto Ac
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = aoA + 1
Ac:
	aL = Fn8877(m, bs)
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
	aoB = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < aoB {
		goto nW
	}
	aoC = aoB + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = aoC
	if aoC != 0 {
		goto nW
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
nW:
	Al = 1902
	a3 = Fn8878(m, aL)
	a = m.M
	if a3 == 0 {
		vp = 0
		aPt = vp
		aPu = bs
		aPv = Al
		aPw = vp
		aPx = vp
		aPy = vp
		aPz = vp
		goto f5
	}
	Ge = m.G1
	aoD = *(*int32)(unsafe.Add(a, uint32(Ge)+uint32(_consts[359])))
	bq3 = *(*int32)(unsafe.Add(a, uint32(Ge)+uint32(_consts[91])))
	bq4 = *(*int32)(unsafe.Add(a, uint32(Ge)+uint32(_consts[360])))
	P = Fn8879(m, a3, aL, aoD, aoD, bq3, bq4)
	a = m.M
	if P == 0 {
		KN = 0
		KO = bs
		goto cd
	}
	if aL == bs {
		goto Ad
	}
	bq5 = m.G1
	bq6 = m.Env.PyDict_SetItemString(m, P, bq5+95045, bs)
	a = m.M
	if !(0 <= bq6) {
		KN = P
		KO = bs
		goto cd
	}
Ad:
	aoE = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < aoE {
		goto nX
	}
	aoF = aoE + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = aoF
	if aoF != 0 {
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
	aoG = m.G1
	bq7 = *(*int32)(unsafe.Add(a, uint32(aoG)+uint32(_consts[340])))
	bq8 = *(*int32)(unsafe.Add(a, uint32(aoG)+uint32(_consts[341])))
	bq9 = m.Env.PyDict_SetItem(m, ff, bq7, bq8)
	a = m.M
	if bq9 < 0 {
		goto ce
	}
	aoH = m.G1
	bra = *(*int32)(unsafe.Add(a, uint32(aoH)+uint32(_consts[342])))
	brb = *(*int32)(unsafe.Add(a, uint32(aoH)+uint32(_consts[343])))
	brc = m.Env.PyDict_SetItem(m, ff, bra, brb)
	a = m.M
	if brc < 0 {
		goto ce
	}
	brd = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bre = m.G9
	brf = m.G1
	aoI = *(*int32)(unsafe.Add(a, uint32(brf)+uint32(_consts[95])))
	if brd != bre {
		goto Ae
	}
	brg = m.Env.PyDict_SetItem(m, P, aoI, ff)
	a = m.M
	aoJ = brg
Af:
	if aoJ < 0 {
		goto ce
	}
	aoK = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < aoK {
		goto nY
	}
	aoL = aoK + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = aoL
	if aoL != 0 {
		goto nY
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
nY:
	bri = m.G1
	brj = *(*int32)(unsafe.Add(a, uint32(bri)+uint32(_consts[58])))
	hu = Fn8875(m, brj)
	a = m.M
	if hu != 0 {
		goto Ag
	}
	aPe = 0
	goto ga
Ae:
	brh = m.Env.PyObject_SetItem(m, P, aoI, ff)
	a = m.M
	aoJ = brh
	goto Af
Ag:
	brk = m.G1
	aoM = *(*int32)(unsafe.Add(a, uint32(brk)+uint32(_consts[361])))
	brl = *(*int32)(unsafe.Add(a, uint32(hu)+4))
	aoN = *(*int32)(unsafe.Add(a, uint32(brl)+72))
	if aoN == 0 {
		goto Ah
	}
	brm = m.T0[aoN].(func(*base.Module, int32, int32) int32)(m, hu, aoM)
	a = m.M
	px = brm
Ai:
	if px != 0 {
		goto Aj
	}
	aoO = 0
	aPg = aoO
	aPh = aoO
	aPi = hu
	goto f9
Ah:
	brn = m.Env.PyObject_GetAttr(m, hu, aoM)
	a = m.M
	px = brn
	goto Ai
Aj:
	aoP = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < aoP {
		goto nZ
	}
	aoQ = aoP + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = aoQ
	if aoQ != 0 {
		goto nZ
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
nZ:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	j1 = Fn8876(m, px, b+68, -2147483648)
	a = m.M
	aoR = *(*int32)(unsafe.Add(a, uint32(px)))
	if 1073741823 < aoR {
		goto n0
	}
	aoS = aoR + -1
	*(*int32)(unsafe.Add(a, uint32(px))) = aoS
	if aoS != 0 {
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
	bro = *(*int32)(unsafe.Add(a, uint32(P)+4))
	brp = m.G9
	brq = m.G1
	aoT = *(*int32)(unsafe.Add(a, uint32(brq)+uint32(_consts[340])))
	if bro != brp {
		goto Ak
	}
	brr = m.Env.PyDict_SetItem(m, P, aoT, j1)
	a = m.M
	aoU = brr
Al:
	if 0 <= aoU {
		goto Am
	}
	aPe = j1
	goto ga
Ak:
	brs = m.Env.PyObject_SetItem(m, P, aoT, j1)
	a = m.M
	aoU = brs
	goto Al
Am:
	aoV = *(*int32)(unsafe.Add(a, uint32(j1)))
	if 1073741823 < aoV {
		goto n1
	}
	aoW = aoV + -1
	*(*int32)(unsafe.Add(a, uint32(j1))) = aoW
	if aoW != 0 {
		goto n1
	}
	m.Env.X_Py_Dealloc(m, j1)
	a = m.M
n1:
	brt = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bru = m.G9
	aoX = m.G1
	aoY = *(*int32)(unsafe.Add(a, uint32(aoX)+uint32(_consts[362])))
	aoZ = *(*int32)(unsafe.Add(a, uint32(aoX)+uint32(_consts[342])))
	if brt != bru {
		goto An
	}
	brv = m.Env.PyDict_SetItem(m, P, aoZ, aoY)
	a = m.M
	ao0 = brv
Ao:
	Gf = 0
	if Gf <= ao0 {
		goto Ap
	}
	aPk = 1928
	aPl = Gf
	goto f7
An:
	brw = m.Env.PyObject_SetItem(m, P, aoZ, aoY)
	a = m.M
	ao0 = brw
	goto Ao
Ap:
	hv = m.Env.PyDict_New(m)
	a = m.M
	if hv == 0 {
		ao1 = 0
		aPa = ao1
		aPb = ao1
		aPc = Gf
		goto gb
	}
	ao2 = m.G1
	brx = *(*int32)(unsafe.Add(a, uint32(ao2)+uint32(_consts[96])))
	bry = *(*int32)(unsafe.Add(a, uint32(ao2)+uint32(_consts[97])))
	brz = m.Env.PyDict_SetItem(m, hv, brx, bry)
	a = m.M
	if brz < 0 {
		goto gc
	}
	vr = m.G1
	Gg = 0
	brA = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[363])))
	brB = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[91])))
	brC = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[1])))
	brD = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[364])))
	fg = Fn8880(m, vr+862192, Gg, brA, Gg, brB, brC, brD)
	a = m.M
	if fg == Gg {
		goto gc
	}
	brE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fg)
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
	brF = *(*int32)(unsafe.Add(a, uint32(P)+4))
	brG = m.G9
	brH = m.G1
	ao3 = *(*int32)(unsafe.Add(a, uint32(brH)+uint32(_consts[352])))
	if brF != brG {
		goto Aq
	}
	brI = m.Env.PyDict_SetItem(m, P, ao3, fg)
	a = m.M
	ao4 = brI
Ar:
	if 0 <= ao4 {
		goto As
	}
	ao5 = 0
	aPa = ao5
	aPb = fg
	aPc = ao5
	goto gb
Aq:
	brJ = m.Env.PyObject_SetItem(m, P, ao3, fg)
	a = m.M
	ao4 = brJ
	goto Ar
As:
	ao6 = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < ao6 {
		goto n2
	}
	ao7 = ao6 + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = ao7
	if ao7 != 0 {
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
	ao8 = m.G1
	brK = *(*int32)(unsafe.Add(a, uint32(ao8)+uint32(_consts[96])))
	brL = *(*int32)(unsafe.Add(a, uint32(ao8)+uint32(_consts[97])))
	brM = m.Env.PyDict_SetItem(m, hw, brK, brL)
	a = m.M
	if brM < 0 {
		goto gd
	}
	vu = m.G1
	Gh = 0
	brN = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[365])))
	brO = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[91])))
	brP = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[1])))
	brQ = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[366])))
	fh = Fn8880(m, vu+862208, Gh, brN, Gh, brO, brP, brQ)
	a = m.M
	if fh == Gh {
		goto gd
	}
	brR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fh)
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
	brS = *(*int32)(unsafe.Add(a, uint32(P)+4))
	brT = m.G9
	brU = m.G1
	ao9 = *(*int32)(unsafe.Add(a, uint32(brU)+uint32(_consts[100])))
	if brS != brT {
		goto At
	}
	brV = m.Env.PyDict_SetItem(m, P, ao9, fh)
	a = m.M
	apa = brV
Au:
	if 0 <= apa {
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
	brW = m.Env.PyObject_SetItem(m, P, ao9, fh)
	a = m.M
	apa = brW
	goto Au
Av:
	apb = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < apb {
		goto n3
	}
	apc = apb + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = apc
	if apc != 0 {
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
	apd = m.G1
	brX = *(*int32)(unsafe.Add(a, uint32(apd)+uint32(_consts[286])))
	brY = *(*int32)(unsafe.Add(a, uint32(apd)+uint32(_consts[205])))
	brZ = m.Env.PyDict_SetItem(m, fi, brX, brY)
	a = m.M
	if brZ < 0 {
		goto cf
	}
	ape = m.G1
	br0 = *(*int32)(unsafe.Add(a, uint32(ape)+uint32(_consts[96])))
	br1 = *(*int32)(unsafe.Add(a, uint32(ape)+uint32(_consts[94])))
	br2 = m.Env.PyDict_SetItem(m, fi, br0, br1)
	a = m.M
	if br2 < 0 {
		goto cf
	}
	vx = m.G1
	Gi = 0
	br3 = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[367])))
	br4 = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[91])))
	br5 = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[1])))
	br6 = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[368])))
	fj = Fn8880(m, vx+862224, Gi, br3, Gi, br4, br5, br6)
	a = m.M
	if fj == Gi {
		goto cf
	}
	br7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fj)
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
	br8 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	br9 = m.G9
	bsa = m.G1
	apf = *(*int32)(unsafe.Add(a, uint32(bsa)+uint32(_consts[289])))
	if br8 != br9 {
		goto Aw
	}
	bsb = m.Env.PyDict_SetItem(m, P, apf, fj)
	a = m.M
	apg = bsb
Ax:
	if 0 <= apg {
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
	bsc = m.Env.PyObject_SetItem(m, P, apf, fj)
	a = m.M
	apg = bsc
	goto Ax
Ay:
	aph = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < aph {
		goto n4
	}
	api = aph + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = api
	if api != 0 {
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
	apj = m.G1
	bsd = *(*int32)(unsafe.Add(a, uint32(apj)+uint32(_consts[96])))
	bse = *(*int32)(unsafe.Add(a, uint32(apj)+uint32(_consts[369])))
	bsf = m.Env.PyDict_SetItem(m, hx, bsd, bse)
	a = m.M
	if bsf < 0 {
		goto ge
	}
	vA = m.G1
	Gj = 0
	bsg = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[370])))
	bsh = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[91])))
	bsi = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[1])))
	bsj = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[371])))
	fk = Fn8880(m, vA+862240, Gj, bsg, Gj, bsh, bsi, bsj)
	a = m.M
	if fk == Gj {
		goto ge
	}
	bsk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fk)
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
	bsl = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bsm = m.G9
	bsn = m.G1
	apk = *(*int32)(unsafe.Add(a, uint32(bsn)+uint32(_consts[313])))
	if bsl != bsm {
		goto Az
	}
	bso = m.Env.PyDict_SetItem(m, P, apk, fk)
	a = m.M
	apl = bso
AA:
	if 0 <= apl {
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
	bsp = m.Env.PyObject_SetItem(m, P, apk, fk)
	a = m.M
	apl = bsp
	goto AA
AB:
	apm = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < apm {
		goto n5
	}
	apn = apm + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = apn
	if apn != 0 {
		goto n5
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
n5:
	bsq = m.G1
	bsr = *(*int32)(unsafe.Add(a, uint32(bsq)+uint32(_consts[359])))
	j2 = Fn8881(m, a3, bsr, aL, P)
	a = m.M
	if j2 == 0 {
		goto f8
	}
	bss = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j2)
	a = m.M
	apo = m.G1
	bst = *(*int32)(unsafe.Add(a, uint32(apo)+uint32(_consts[1])))
	bsu = *(*int32)(unsafe.Add(a, uint32(apo)+uint32(_consts[359])))
	bsv = m.Env.PyDict_SetItem(m, bst, bsu, j2)
	a = m.M
	if !(0 <= bsv) {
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
	app = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < app {
		goto n6
	}
	apq = app + -1
	*(*int32)(unsafe.Add(a, uint32(j2))) = apq
	if apq != 0 {
		goto n6
	}
	m.Env.X_Py_Dealloc(m, j2)
	a = m.M
n6:
	apr = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < apr {
		goto n7
	}
	aps = apr + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aps
	if aps != 0 {
		goto n7
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n7:
	apt = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < apt {
		goto n8
	}
	apu = apt + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = apu
	if apu != 0 {
		goto n8
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
n8:
	apv = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < apv {
		goto n9
	}
	apw = apv + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = apw
	if apw != 0 {
		goto n9
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
n9:
	bsw = m.G1
	bsx = *(*int32)(unsafe.Add(a, uint32(bsw)+uint32(_consts[33])))
	py = Fn8875(m, bsx)
	a = m.M
	if py == 0 {
		iI = Ak
		iJ = 1949
		iK = 0
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = py
	bsy = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bsy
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
	apx = *(*int32)(unsafe.Add(a, uint32(py)))
	if 1073741823 < apx {
		goto oa
	}
	apy = apx + -1
	*(*int32)(unsafe.Add(a, uint32(py))) = apy
	if apy != 0 {
		goto oa
	}
	m.Env.X_Py_Dealloc(m, py)
	a = m.M
oa:
	apz = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < apz {
		goto AC
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = apz + 1
AC:
	cO = Fn8877(m, bP)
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
	apA = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < apA {
		goto ob
	}
	apB = apA + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = apB
	if apB != 0 {
		goto ob
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
ob:
	hy = Fn8878(m, cO)
	a = m.M
	if hy == 0 {
		Gk = 0
		aR7 = Gk
		aR8 = Ak
		aR9 = Gk
		aSa = 1949
		aSb = bP
		aSc = cO
		aSd = Gk
		goto eU
	}
	Gl = 1949
	apC = m.G1
	apD = *(*int32)(unsafe.Add(a, uint32(apC)+uint32(_consts[126])))
	bsz = *(*int32)(unsafe.Add(a, uint32(apC)+uint32(_consts[91])))
	aB = Fn8879(m, hy, cO, apD, apD, bsz, 0)
	a = m.M
	if aB == 0 {
		aO9 = 0
		goto gf
	}
	if cO == bP {
		goto AD
	}
	bsA = m.G1
	bsB = m.Env.PyDict_SetItemString(m, aB, bsA+95045, bP)
	a = m.M
	if !(0 <= bsB) {
		aO9 = aB
		goto gf
	}
AD:
	apE = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < apE {
		goto oc
	}
	apF = apE + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = apF
	if apF != 0 {
		goto oc
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
oc:
	bsC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	bsD = m.G9
	apG = m.G1
	apH = *(*int32)(unsafe.Add(a, uint32(apG)+uint32(_consts[372])))
	apI = *(*int32)(unsafe.Add(a, uint32(apG)+uint32(_consts[373])))
	if bsC != bsD {
		goto AE
	}
	bsE = m.Env.PyDict_SetItem(m, aB, apI, apH)
	a = m.M
	apJ = bsE
AF:
	apK = 0
	if apK <= apJ {
		goto AG
	}
	yE = 1950
	yF = apK
	goto am
AE:
	bsF = m.Env.PyObject_SetItem(m, aB, apI, apH)
	a = m.M
	apJ = bsF
	goto AF
AG:
	bsG = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	bsH = m.G9
	apL = m.G1
	apM = *(*int32)(unsafe.Add(a, uint32(apL)+uint32(_consts[374])))
	apN = *(*int32)(unsafe.Add(a, uint32(apL)+uint32(_consts[375])))
	if bsG != bsH {
		goto AH
	}
	bsI = m.Env.PyDict_SetItem(m, aB, apN, apM)
	a = m.M
	apO = bsI
AI:
	apP = 0
	if apP <= apO {
		goto AJ
	}
	yE = 1951
	yF = apP
	goto am
AH:
	bsJ = m.Env.PyObject_SetItem(m, aB, apN, apM)
	a = m.M
	apO = bsJ
	goto AI
AJ:
	bsK = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	bsL = m.G9
	apQ = m.G1
	apR = *(*int32)(unsafe.Add(a, uint32(apQ)+uint32(_consts[376])))
	apS = *(*int32)(unsafe.Add(a, uint32(apQ)+uint32(_consts[377])))
	if bsK != bsL {
		goto AK
	}
	bsM = m.Env.PyDict_SetItem(m, aB, apS, apR)
	a = m.M
	apT = bsM
AL:
	apU = 0
	if apU <= apT {
		goto AM
	}
	yE = 1952
	yF = apU
	goto am
AK:
	bsN = m.Env.PyObject_SetItem(m, aB, apS, apR)
	a = m.M
	apT = bsN
	goto AL
AM:
	bsO = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	bsP = m.G9
	bsQ = m.G1
	Aq = *(*int32)(unsafe.Add(a, uint32(bsQ)+uint32(_consts[286])))
	if bsO != bsP {
		goto AN
	}
	bsR = m.Env.PyDict_SetItem(m, aB, Aq, Aq)
	a = m.M
	apV = bsR
AO:
	Gm = 0
	if Gm <= apV {
		goto AP
	}
	yE = 1953
	yF = Gm
	goto am
AN:
	bsS = m.Env.PyObject_SetItem(m, aB, Aq, Aq)
	a = m.M
	apV = bsS
	goto AO
AP:
	hz = m.Env.PyDict_New(m)
	a = m.M
	if hz == 0 {
		aO2 = 0
		aO3 = Gm
		goto gh
	}
	apW = m.G1
	bsT = *(*int32)(unsafe.Add(a, uint32(apW)+uint32(_consts[96])))
	bsU = *(*int32)(unsafe.Add(a, uint32(apW)+uint32(_consts[123])))
	bsV = m.Env.PyDict_SetItem(m, hz, bsT, bsU)
	a = m.M
	if bsV < 0 {
		goto gi
	}
	vC = m.G1
	Gn = 0
	bsW = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[378])))
	bsX = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[91])))
	bsY = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[1])))
	bsZ = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[379])))
	fl = Fn8880(m, vC+862256, Gn, bsW, Gn, bsX, bsY, bsZ)
	a = m.M
	if fl == Gn {
		goto gi
	}
	bs0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fl)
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
	bs1 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	bs2 = m.G9
	bs3 = m.G1
	apX = *(*int32)(unsafe.Add(a, uint32(bs3)+uint32(_consts[307])))
	if bs1 != bs2 {
		goto AQ
	}
	bs4 = m.Env.PyDict_SetItem(m, aB, apX, fl)
	a = m.M
	apY = bs4
AR:
	if 0 <= apY {
		goto AS
	}
	aO2 = fl
	aO3 = 0
	goto gh
AQ:
	bs5 = m.Env.PyObject_SetItem(m, aB, apX, fl)
	a = m.M
	apY = bs5
	goto AR
AS:
	apZ = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < apZ {
		goto od
	}
	ap0 = apZ + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = ap0
	if ap0 != 0 {
		goto od
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
od:
	bs6 = m.G1
	bs7 = *(*int32)(unsafe.Add(a, uint32(bs6)+uint32(_consts[126])))
	j4 = Fn8881(m, hy, bs7, cO, aB)
	a = m.M
	if j4 == 0 {
		yE = Gl
		yF = 0
		goto am
	}
	bs8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j4)
	a = m.M
	ap1 = m.G1
	bs9 = *(*int32)(unsafe.Add(a, uint32(ap1)+uint32(_consts[1])))
	bta = *(*int32)(unsafe.Add(a, uint32(ap1)+uint32(_consts[126])))
	btb = m.Env.PyDict_SetItem(m, bs9, bta, j4)
	a = m.M
	if !(0 <= btb) {
		Go = 0
		KH = aB
		KI = Gl
		KJ = j4
		KK = Go
		KL = Go
		KM = Go
		goto cg
	}
	ap2 = *(*int32)(unsafe.Add(a, uint32(j4)))
	if 1073741823 < ap2 {
		goto oe
	}
	ap3 = ap2 + -1
	*(*int32)(unsafe.Add(a, uint32(j4))) = ap3
	if ap3 != 0 {
		goto oe
	}
	m.Env.X_Py_Dealloc(m, j4)
	a = m.M
oe:
	ap4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ap4 {
		goto of
	}
	ap5 = ap4 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ap5
	if ap5 != 0 {
		goto of
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
of:
	ap6 = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < ap6 {
		goto og
	}
	ap7 = ap6 + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = ap7
	if ap7 != 0 {
		goto og
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
og:
	ap8 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ap8 {
		goto oh
	}
	ap9 = ap8 + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = ap9
	if ap9 != 0 {
		goto oh
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
oh:
	btc = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = btc
	aqa = 1
	bt = m.Env.PyTuple_FromArray(m, b+64, aqa)
	a = m.M
	if bt == 0 {
		iI = aqa
		iJ = 1964
		iK = 0
		goto O
	}
	aqb = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < aqb {
		goto AT
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = aqb + 1
AT:
	am = Fn8877(m, bt)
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
	aqc = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < aqc {
		goto oi
	}
	aqd = aqc + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = aqd
	if aqd != 0 {
		goto oi
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
oi:
	aq = Fn8878(m, am)
	a = m.M
	if aq == 0 {
		Lr = 0
		Ls = bt
		Lt = am
		Lu = 1964
		goto bR
	}
	vE = 1964
	Gp = m.G1
	aqe = *(*int32)(unsafe.Add(a, uint32(Gp)+uint32(_consts[380])))
	btd = *(*int32)(unsafe.Add(a, uint32(Gp)+uint32(_consts[91])))
	bte = *(*int32)(unsafe.Add(a, uint32(Gp)+uint32(_consts[381])))
	y = Fn8879(m, aq, am, aqe, aqe, btd, bte)
	a = m.M
	if y == 0 {
		Ky = aq
		Kz = bt
		KA = am
		KB = vE
		KC = 0
		goto ch
	}
	if am == bt {
		goto AU
	}
	btf = m.G1
	btg = m.Env.PyDict_SetItemString(m, y, btf+95045, bt)
	a = m.M
	if !(0 <= btg) {
		bz = aq
		bA = bt
		bB = am
		bC = vE
		bD = y
		bE = 0
		goto m
	}
AU:
	aqf = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < aqf {
		goto oj
	}
	aqg = aqf + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = aqg
	if aqg != 0 {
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
	btD = m.Env.PyObject_SetItem(m, y, aqo, co)
	a = m.M
	aqp = btD
	goto vh
vi:
	btJ = m.G22
	btK = m.Env.PyObject_SetItem(m, y, aqs, btJ)
	a = m.M
	aqt = btK
	goto vj
vk:
	btL = *(*int32)(unsafe.Add(a, uint32(y)+4))
	btM = m.G9
	aqv = m.G1
	aqw = *(*int32)(unsafe.Add(a, uint32(aqv)+uint32(_consts[382])))
	aqx = *(*int32)(unsafe.Add(a, uint32(aqv)+uint32(_consts[119])))
	if btL != btM {
		goto AV
	}
	btN = m.Env.PyDict_SetItem(m, y, aqx, aqw)
	a = m.M
	aqy = btN
AW:
	aqz = 0
	if aqz <= aqy {
		goto AX
	}
	bz = aq
	bA = 0
	bB = am
	bC = 1968
	bD = y
	bE = aqz
	goto m
AV:
	btO = m.Env.PyObject_SetItem(m, y, aqx, aqw)
	a = m.M
	aqy = btO
	goto AW
AX:
	btP = *(*int32)(unsafe.Add(a, uint32(y)+4))
	btQ = m.G9
	aqA = m.G1
	aqB = *(*int32)(unsafe.Add(a, uint32(aqA)+uint32(_consts[383])))
	aqC = *(*int32)(unsafe.Add(a, uint32(aqA)+uint32(_consts[121])))
	if btP != btQ {
		goto AY
	}
	btR = m.Env.PyDict_SetItem(m, y, aqC, aqB)
	a = m.M
	aqD = btR
AZ:
	Gu = 0
	if Gu <= aqD {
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
	btS = m.Env.PyObject_SetItem(m, y, aqC, aqB)
	a = m.M
	aqD = btS
	goto AZ
A0:
	hA = m.Env.PyDict_New(m)
	a = m.M
	if hA == 0 {
		aOV = 0
		aOW = Gu
		goto gk
	}
	aqE = m.G1
	btT = *(*int32)(unsafe.Add(a, uint32(aqE)+uint32(_consts[384])))
	btU = *(*int32)(unsafe.Add(a, uint32(aqE)+uint32(_consts[123])))
	btV = m.Env.PyDict_SetItem(m, hA, btT, btU)
	a = m.M
	if btV < 0 {
		goto gl
	}
	vF = m.G1
	Gv = 0
	btW = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[385])))
	btX = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[91])))
	btY = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[1])))
	btZ = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[386])))
	fm = Fn8880(m, vF+862272, Gv, btW, Gv, btX, btY, btZ)
	a = m.M
	if fm == Gv {
		goto gl
	}
	bt0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fm)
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
	bt1 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bt2 = m.G9
	bt3 = m.G1
	aqF = *(*int32)(unsafe.Add(a, uint32(bt3)+uint32(_consts[297])))
	if bt1 != bt2 {
		goto A1
	}
	bt4 = m.Env.PyDict_SetItem(m, y, aqF, fm)
	a = m.M
	aqG = bt4
A2:
	if 0 <= aqG {
		goto A3
	}
	Gw = 0
	aOY = Gw
	aOZ = fm
	aO0 = Gw
	aO1 = Gw
	goto gj
A1:
	bt5 = m.Env.PyObject_SetItem(m, y, aqF, fm)
	a = m.M
	aqG = bt5
	goto A2
A3:
	aqH = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < aqH {
		goto ok
	}
	aqI = aqH + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = aqI
	if aqI != 0 {
		goto ok
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
ok:
	dG = m.Env.PyDict_New(m)
	a = m.M
	if dG == 0 {
		aqJ = 0
		aOS = aqJ
		aOT = aqJ
		goto gm
	}
	aqK = m.G1
	bt6 = *(*int32)(unsafe.Add(a, uint32(aqK)+uint32(_consts[192])))
	bt7 = *(*int32)(unsafe.Add(a, uint32(aqK)+uint32(_consts[193])))
	bt8 = m.Env.PyDict_SetItem(m, dG, bt6, bt7)
	a = m.M
	if bt8 < 0 {
		goto a0
	}
	aqL = m.G1
	bt9 = *(*int32)(unsafe.Add(a, uint32(aqL)+uint32(_consts[194])))
	bua = *(*int32)(unsafe.Add(a, uint32(aqL)+uint32(_consts[74])))
	bub = m.Env.PyDict_SetItem(m, dG, bt9, bua)
	a = m.M
	if bub < 0 {
		goto a0
	}
	aqM = m.G1
	buc = *(*int32)(unsafe.Add(a, uint32(aqM)+uint32(_consts[96])))
	bud = *(*int32)(unsafe.Add(a, uint32(aqM)+uint32(_consts[195])))
	bue = m.Env.PyDict_SetItem(m, dG, buc, bud)
	a = m.M
	if bue < 0 {
		goto a0
	}
	vH = m.G1
	buf = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[387])))
	aqN = 0
	bug = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[91])))
	buh = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[1])))
	bui = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[388])))
	hB = Fn8880(m, vH+862288, 2, buf, aqN, bug, buh, bui)
	a = m.M
	if hB == aqN {
		goto a0
	}
	buj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hB)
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
	j5 = Fn8883(m, hB)
	a = m.M
	if j5 == 0 {
		aOS = hB
		aOT = 0
		goto gm
	}
	aqO = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < aqO {
		goto ol
	}
	aqP = aqO + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = aqP
	if aqP != 0 {
		goto ol
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
ol:
	buk = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bul = m.G9
	bum = m.G1
	aqQ = *(*int32)(unsafe.Add(a, uint32(bum)+uint32(_consts[198])))
	if buk != bul {
		goto A4
	}
	bun = m.Env.PyDict_SetItem(m, y, aqQ, j5)
	a = m.M
	aqR = bun
A5:
	if 0 <= aqR {
		goto A6
	}
	Gx = 0
	Ku = Gx
	Kv = j5
	Kw = Gx
	Kx = Gx
	goto ci
A4:
	buo = m.Env.PyObject_SetItem(m, y, aqQ, j5)
	a = m.M
	aqR = buo
	goto A5
A6:
	aqS = *(*int32)(unsafe.Add(a, uint32(j5)))
	if 1073741823 < aqS {
		goto om
	}
	aqT = aqS + -1
	*(*int32)(unsafe.Add(a, uint32(j5))) = aqT
	if aqT != 0 {
		goto om
	}
	m.Env.X_Py_Dealloc(m, j5)
	a = m.M
om:
	dH = m.Env.PyDict_New(m)
	a = m.M
	if dH == 0 {
		aqU = 0
		aOP = aqU
		aOQ = aqU
		goto gn
	}
	aqV = m.G1
	bup = *(*int32)(unsafe.Add(a, uint32(aqV)+uint32(_consts[389])))
	buq = *(*int32)(unsafe.Add(a, uint32(aqV)+uint32(_consts[123])))
	bur = m.Env.PyDict_SetItem(m, dH, bup, buq)
	a = m.M
	if bur < 0 {
		goto a1
	}
	aqW = m.G1
	bus = *(*int32)(unsafe.Add(a, uint32(aqW)+uint32(_consts[252])))
	but = *(*int32)(unsafe.Add(a, uint32(aqW)+uint32(_consts[253])))
	buu = m.Env.PyDict_SetItem(m, dH, bus, but)
	a = m.M
	if buu < 0 {
		goto a1
	}
	aqX = m.G1
	buv = *(*int32)(unsafe.Add(a, uint32(aqX)+uint32(_consts[96])))
	buw = *(*int32)(unsafe.Add(a, uint32(aqX)+uint32(_consts[380])))
	bux = m.Env.PyDict_SetItem(m, dH, buv, buw)
	a = m.M
	if bux < 0 {
		goto a1
	}
	vJ = m.G1
	buy = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[390])))
	aqY = 0
	buz = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[91])))
	buA = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[1])))
	buB = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[391])))
	hC = Fn8880(m, vJ+862304, 2, buy, aqY, buz, buA, buB)
	a = m.M
	if hC == aqY {
		goto a1
	}
	buC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hC)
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
	j6 = Fn8883(m, hC)
	a = m.M
	if j6 == 0 {
		aOP = hC
		aOQ = 0
		goto gn
	}
	aqZ = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < aqZ {
		goto on
	}
	aq0 = aqZ + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = aq0
	if aq0 != 0 {
		goto on
	}
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
on:
	buD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	buE = m.G9
	buF = m.G1
	aq1 = *(*int32)(unsafe.Add(a, uint32(buF)+uint32(_consts[392])))
	if buD != buE {
		goto A7
	}
	buG = m.Env.PyDict_SetItem(m, y, aq1, j6)
	a = m.M
	aq2 = buG
A8:
	if 0 <= aq2 {
		goto A9
	}
	Gy = 0
	Kp = Gy
	Kq = j6
	Kr = Gy
	Ks = Gy
	goto cj
A7:
	buH = m.Env.PyObject_SetItem(m, y, aq1, j6)
	a = m.M
	aq2 = buH
	goto A8
A9:
	aq3 = *(*int32)(unsafe.Add(a, uint32(j6)))
	if 1073741823 < aq3 {
		goto oo
	}
	aq4 = aq3 + -1
	*(*int32)(unsafe.Add(a, uint32(j6))) = aq4
	if aq4 != 0 {
		goto oo
	}
	m.Env.X_Py_Dealloc(m, j6)
	a = m.M
oo:
	hD = m.Env.PyDict_New(m)
	a = m.M
	if hD == 0 {
		aq5 = 0
		bz = aq
		bA = aq5
		bB = am
		bC = 1997
		bD = y
		bE = aq5
		goto m
	}
	aq6 = 0
	aq7 = m.G1
	buI = *(*int32)(unsafe.Add(a, uint32(aq7)+uint32(_consts[96])))
	buJ = *(*int32)(unsafe.Add(a, uint32(aq7)+uint32(_consts[123])))
	buK = m.Env.PyDict_SetItem(m, hD, buI, buJ)
	a = m.M
	if buK < aq6 {
		aOO = aq6
		goto gp
	}
	Ar = 0
	vL = m.G1
	buL = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[393])))
	buM = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[91])))
	buN = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[1])))
	buO = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[394])))
	j7 = Fn8880(m, vL+862320, Ar, buL, Ar, buM, buN, buO)
	a = m.M
	if j7 == Ar {
		aOO = Ar
		goto gp
	}
	buP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j7)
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
	buQ = m.G1
	buR = *(*int32)(unsafe.Add(a, uint32(buQ)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j7
	j8 = Fn8876(m, buR, b+68, -2147483647)
	a = m.M
	aq8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	if 1073741823 < aq8 {
		goto op
	}
	aq9 = aq8 + -1
	*(*int32)(unsafe.Add(a, uint32(j7))) = aq9
	if aq9 != 0 {
		goto op
	}
	m.Env.X_Py_Dealloc(m, j7)
	a = m.M
op:
	if j8 == 0 {
		As = 0
		aOK = As
		aOL = As
		aOM = As
		aON = As
		goto gq
	}
	buS = *(*int32)(unsafe.Add(a, uint32(y)+4))
	buT = m.G9
	buU = m.G1
	ara = *(*int32)(unsafe.Add(a, uint32(buU)+uint32(_consts[396])))
	if buS != buT {
		goto Ba
	}
	buV = m.Env.PyDict_SetItem(m, y, ara, j8)
	a = m.M
	arb = buV
Bb:
	if 0 <= arb {
		goto Bc
	}
	Gz = 0
	aOK = Gz
	aOL = j8
	aOM = Gz
	aON = Gz
	goto gq
Ba:
	buW = m.Env.PyObject_SetItem(m, y, ara, j8)
	a = m.M
	arb = buW
	goto Bb
Bc:
	arc = *(*int32)(unsafe.Add(a, uint32(j8)))
	if 1073741823 < arc {
		goto oq
	}
	ard = arc + -1
	*(*int32)(unsafe.Add(a, uint32(j8))) = ard
	if ard != 0 {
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
	are = m.G1
	buX = *(*int32)(unsafe.Add(a, uint32(are)+uint32(_consts[384])))
	buY = *(*int32)(unsafe.Add(a, uint32(are)+uint32(_consts[123])))
	buZ = m.Env.PyDict_SetItem(m, fn, buX, buY)
	a = m.M
	if buZ < 0 {
		goto ck
	}
	arf = m.G1
	bu0 = *(*int32)(unsafe.Add(a, uint32(arf)+uint32(_consts[96])))
	bu1 = *(*int32)(unsafe.Add(a, uint32(arf)+uint32(_consts[294])))
	bu2 = m.Env.PyDict_SetItem(m, fn, bu0, bu1)
	a = m.M
	if bu2 < 0 {
		goto ck
	}
	vN = m.G1
	bu3 = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[397])))
	arg = 0
	bu4 = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[91])))
	bu5 = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[1])))
	bu6 = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[398])))
	hE = Fn8880(m, vN+862336, 2, bu3, arg, bu4, bu5, bu6)
	a = m.M
	if hE == arg {
		goto ck
	}
	bu7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hE)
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
	j9 = Fn8883(m, hE)
	a = m.M
	if j9 == 0 {
		GA = 0
		B1 = GA
		B2 = GA
		B3 = GA
		B4 = hE
		goto a2
	}
	arh = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < arh {
		goto or
	}
	ari = arh + -1
	*(*int32)(unsafe.Add(a, uint32(hE))) = ari
	if ari != 0 {
		goto or
	}
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
or:
	bu8 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bu9 = m.G9
	bva = m.G1
	arj = *(*int32)(unsafe.Add(a, uint32(bva)+uint32(_consts[399])))
	if bu8 != bu9 {
		goto Bd
	}
	bvb = m.Env.PyDict_SetItem(m, y, arj, j9)
	a = m.M
	ark = bvb
Be:
	if 0 <= ark {
		goto Bf
	}
	GB = 0
	B1 = GB
	B2 = j9
	B3 = GB
	B4 = GB
	goto a2
Bd:
	bvc = m.Env.PyObject_SetItem(m, y, arj, j9)
	a = m.M
	ark = bvc
	goto Be
Bf:
	arl = *(*int32)(unsafe.Add(a, uint32(j9)))
	if 1073741823 < arl {
		goto os
	}
	arm = arl + -1
	*(*int32)(unsafe.Add(a, uint32(j9))) = arm
	if arm != 0 {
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
	arn = m.G1
	bvd = *(*int32)(unsafe.Add(a, uint32(arn)+uint32(_consts[384])))
	bve = *(*int32)(unsafe.Add(a, uint32(arn)+uint32(_consts[123])))
	bvf = m.Env.PyDict_SetItem(m, fo, bvd, bve)
	a = m.M
	if bvf < 0 {
		goto cl
	}
	aro = m.G1
	bvg = *(*int32)(unsafe.Add(a, uint32(aro)+uint32(_consts[96])))
	bvh = *(*int32)(unsafe.Add(a, uint32(aro)+uint32(_consts[123])))
	bvi = m.Env.PyDict_SetItem(m, fo, bvg, bvh)
	a = m.M
	if bvi < 0 {
		goto cl
	}
	vP = m.G1
	bvj = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[400])))
	arp = 0
	bvk = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[91])))
	bvl = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[1])))
	bvm = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[401])))
	hF = Fn8880(m, vP+862352, 2, bvj, arp, bvk, bvl, bvm)
	a = m.M
	if hF == arp {
		goto cl
	}
	bvn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hF)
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
	ka = Fn8883(m, hF)
	a = m.M
	if ka == 0 {
		GC = 0
		BX = GC
		BY = GC
		BZ = GC
		B0 = hF
		goto a3
	}
	arq = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < arq {
		goto ot
	}
	arr = arq + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = arr
	if arr != 0 {
		goto ot
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
ot:
	bvo = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bvp = m.G9
	bvq = m.G1
	ars = *(*int32)(unsafe.Add(a, uint32(bvq)+uint32(_consts[402])))
	if bvo != bvp {
		goto Bg
	}
	bvr = m.Env.PyDict_SetItem(m, y, ars, ka)
	a = m.M
	art = bvr
Bh:
	if 0 <= art {
		goto Bi
	}
	GD = 0
	BX = GD
	BY = ka
	BZ = GD
	B0 = GD
	goto a3
Bg:
	bvs = m.Env.PyObject_SetItem(m, y, ars, ka)
	a = m.M
	art = bvs
	goto Bh
Bi:
	aru = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < aru {
		goto ou
	}
	arv = aru + -1
	*(*int32)(unsafe.Add(a, uint32(ka))) = arv
	if arv != 0 {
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
	arw = m.G1
	bvt = *(*int32)(unsafe.Add(a, uint32(arw)+uint32(_consts[384])))
	bvu = *(*int32)(unsafe.Add(a, uint32(arw)+uint32(_consts[123])))
	bvv = m.Env.PyDict_SetItem(m, fp, bvt, bvu)
	a = m.M
	if bvv < 0 {
		goto cm
	}
	arx = m.G1
	bvw = *(*int32)(unsafe.Add(a, uint32(arx)+uint32(_consts[96])))
	bvx = *(*int32)(unsafe.Add(a, uint32(arx)+uint32(_consts[126])))
	bvy = m.Env.PyDict_SetItem(m, fp, bvw, bvx)
	a = m.M
	if bvy < 0 {
		goto cm
	}
	vS = m.G1
	bvz = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[403])))
	ary = 0
	bvA = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[91])))
	bvB = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[1])))
	bvC = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[404])))
	kb = Fn8880(m, vS+862368, 1, bvz, ary, bvA, bvB, bvC)
	a = m.M
	if kb == ary {
		goto cm
	}
	bvD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kb)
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
	bvE = m.G1
	bvF = *(*int32)(unsafe.Add(a, uint32(bvE)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kb
	kc = Fn8876(m, bvF, b+68, -2147483647)
	a = m.M
	arz = *(*int32)(unsafe.Add(a, uint32(kb)))
	if 1073741823 < arz {
		goto ov
	}
	arA = arz + -1
	*(*int32)(unsafe.Add(a, uint32(kb))) = arA
	if arA != 0 {
		goto ov
	}
	m.Env.X_Py_Dealloc(m, kb)
	a = m.M
ov:
	if kc == 0 {
		aOF = 0
		goto gs
	}
	bvG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bvH = m.G9
	bvI = m.G1
	arB = *(*int32)(unsafe.Add(a, uint32(bvI)+uint32(_consts[405])))
	if bvG != bvH {
		goto Bj
	}
	bvJ = m.Env.PyDict_SetItem(m, y, arB, kc)
	a = m.M
	arC = bvJ
Bk:
	if 0 <= arC {
		goto Bl
	}
	GE = 0
	aOG = GE
	aOH = kc
	aOI = GE
	aOJ = GE
	goto gr
Bj:
	bvK = m.Env.PyObject_SetItem(m, y, arB, kc)
	a = m.M
	arC = bvK
	goto Bk
Bl:
	arD = *(*int32)(unsafe.Add(a, uint32(kc)))
	if 1073741823 < arD {
		goto ow
	}
	arE = arD + -1
	*(*int32)(unsafe.Add(a, uint32(kc))) = arE
	if arE != 0 {
		goto ow
	}
	m.Env.X_Py_Dealloc(m, kc)
	a = m.M
ow:
	GF = 0
	bvL = m.G1
	bvM = *(*int32)(unsafe.Add(a, uint32(bvL)+uint32(_consts[380])))
	cP = Fn8881(m, aq, bvM, am, y)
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
	bvN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cP)
	a = m.M
	GG = 1959
	bvO = m.G1
	bvP = *(*int32)(unsafe.Add(a, uint32(bvO)+uint32(_consts[62])))
	kd = Fn8875(m, bvP)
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
	bvQ = m.G1
	bvR = *(*int32)(unsafe.Add(a, uint32(bvQ)+uint32(_consts[83])))
	GH = Fn8875(m, bvR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = GH
	if GH == 0 {
		arF = 0
		c = aq
		d = b
		e = arF
		f = am
		g = 1962
		h = y
		i = cP
		j = kd
		k = arF
		l = GF
		goto a
	}
	arG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = arG
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = GH
	arH = m.G1
	bvS = *(*int32)(unsafe.Add(a, uint32(arH)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bvS
	hG = *(*int32)(unsafe.Add(a, uint32(arH)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hG
	if hG != 0 {
		goto Bm
	}
	arP = kd
Bn:
	arQ = 0
	c = aq
	d = b
	e = arG
	f = am
	g = GG
	h = y
	i = cP
	j = arP
	k = arQ
	l = arQ
	goto a
Bo:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	pB = Fn8876(m, vU, b+68, -2147483647)
	a = m.M
	arR = *(*int32)(unsafe.Add(a, uint32(vU)))
	if 1073741823 < arR {
		goto ox
	}
	arS = arR + -1
	*(*int32)(unsafe.Add(a, uint32(vU))) = arS
	if arS != 0 {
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
	arT = 0
	arU = m.G1
	bvT = *(*int32)(unsafe.Add(a, uint32(arU)+uint32(_consts[1])))
	bvU = *(*int32)(unsafe.Add(a, uint32(arU)+uint32(_consts[380])))
	bvV = m.Env.PyDict_SetItem(m, bvT, bvU, pB)
	a = m.M
	if arT <= bvV {
		goto Bp
	}
	GJ = 0
	D = aq
	E = arT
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
	arI = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < arI {
		goto Bq
	}
	*(*int32)(unsafe.Add(a, uint32(hG))) = arI + 1
Bq:
	vU = m.Env.PyObject_Vectorcall(m, kd, b+68, int32(-2147483647), hG)
	a = m.M
	GI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	arJ = *(*int32)(unsafe.Add(a, uint32(GI)))
	if 1073741823 < arJ {
		goto oy
	}
	arK = arJ + -1
	*(*int32)(unsafe.Add(a, uint32(GI))) = arK
	if arK != 0 {
		goto oy
	}
	m.Env.X_Py_Dealloc(m, GI)
	a = m.M
oy:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	arL = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < arL {
		goto oz
	}
	arM = arL + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = arM
	if arM != 0 {
		goto oz
	}
	m.Env.X_Py_Dealloc(m, hG)
	a = m.M
oz:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	arN = *(*int32)(unsafe.Add(a, uint32(kd)))
	if 1073741823 < arN {
		goto oA
	}
	arO = arN + -1
	*(*int32)(unsafe.Add(a, uint32(kd))) = arO
	if arO != 0 {
		goto oA
	}
	m.Env.X_Py_Dealloc(m, kd)
	a = m.M
oA:
	if vU != 0 {
		goto Bo
	}
	arP = 0
	goto Bn
Bp:
	arV = *(*int32)(unsafe.Add(a, uint32(pB)))
	if 1073741823 < arV {
		goto oB
	}
	arW = arV + -1
	*(*int32)(unsafe.Add(a, uint32(pB))) = arW
	if arW != 0 {
		goto oB
	}
	m.Env.X_Py_Dealloc(m, pB)
	a = m.M
oB:
	arX = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < arX {
		goto oC
	}
	arY = arX + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = arY
	if arY != 0 {
		goto oC
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
oC:
	arZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < arZ {
		goto oD
	}
	ar0 = arZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ar0
	if ar0 != 0 {
		goto oD
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
oD:
	ar1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar1 {
		goto oE
	}
	ar2 = ar1 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar2
	if ar2 != 0 {
		goto oE
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
oE:
	ar3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ar3 {
		goto oF
	}
	ar4 = ar3 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ar4
	if ar4 != 0 {
		goto oF
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
oF:
	bvW = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bvW
	ar5 = 1
	bu = m.Env.PyTuple_FromArray(m, b+64, ar5)
	a = m.M
	if bu == 0 {
		iI = ar5
		iJ = 2070
		iK = 0
		goto O
	}
	ar6 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ar6 {
		goto Br
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ar6 + 1
Br:
	al = Fn8877(m, bu)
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
	ar7 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ar7 {
		goto oG
	}
	ar8 = ar7 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = ar8
	if ar8 != 0 {
		goto oG
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
oG:
	ao = Fn8878(m, al)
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
	ar9 = *(*int32)(unsafe.Add(a, uint32(GK)+uint32(_consts[408])))
	bvX = *(*int32)(unsafe.Add(a, uint32(GK)+uint32(_consts[91])))
	bvY = *(*int32)(unsafe.Add(a, uint32(GK)+uint32(_consts[409])))
	z = Fn8879(m, ao, al, ar9, ar9, bvX, bvY)
	a = m.M
	if z == 0 {
		asa = 0
		bz = ao
		bA = asa
		bB = bu
		bC = pE
		bD = al
		bE = asa
		goto m
	}
	if al == bu {
		goto Bs
	}
	bvZ = m.G1
	bv0 = m.Env.PyDict_SetItemString(m, z, bvZ+95045, bu)
	a = m.M
	if !(0 <= bv0) {
		BS = ao
		BT = bu
		BU = pE
		BV = al
		BW = z
		goto a4
	}
Bs:
	asb = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < asb {
		goto oH
	}
	asc = asb + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = asc
	if asc != 0 {
		goto oH
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
oH:
	hH = m.Env.PyDict_New(m)
	a = m.M
	if hH == 0 {
		aOD = pE
		goto gt
	}
	asd = m.G1
	bv1 = *(*int32)(unsafe.Add(a, uint32(asd)+uint32(_consts[410])))
	bv2 = *(*int32)(unsafe.Add(a, uint32(asd)+uint32(_consts[411])))
	bv3 = m.Env.PyDict_SetItem(m, hH, bv1, bv2)
	a = m.M
	if bv3 < 0 {
		goto gu
	}
	bv4 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bv5 = m.G9
	bv6 = m.G1
	ase = *(*int32)(unsafe.Add(a, uint32(bv6)+uint32(_consts[95])))
	if bv4 != bv5 {
		goto Bt
	}
	bv7 = m.Env.PyDict_SetItem(m, z, ase, hH)
	a = m.M
	asf = bv7
Bu:
	if asf < 0 {
		goto gu
	}
	asg = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < asg {
		goto oI
	}
	ash = asg + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = ash
	if ash != 0 {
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
	bv8 = m.Env.PyObject_SetItem(m, z, ase, hH)
	a = m.M
	asf = bv8
	goto Bu
Bv:
	asi = m.G1
	bv9 = *(*int32)(unsafe.Add(a, uint32(asi)+uint32(_consts[412])))
	bwa = *(*int32)(unsafe.Add(a, uint32(asi)+uint32(_consts[230])))
	bwb = m.Env.PyDict_SetItem(m, ag, bv9, bwa)
	a = m.M
	if bwb < 0 {
		goto u
	}
	asj = m.G1
	bwc = *(*int32)(unsafe.Add(a, uint32(asj)+uint32(_consts[413])))
	bwd = *(*int32)(unsafe.Add(a, uint32(asj)+uint32(_consts[414])))
	bwe = m.Env.PyDict_SetItem(m, ag, bwc, bwd)
	a = m.M
	if bwe < 0 {
		goto u
	}
	ask = m.G1
	bwf = *(*int32)(unsafe.Add(a, uint32(ask)+uint32(_consts[415])))
	bwg = *(*int32)(unsafe.Add(a, uint32(ask)+uint32(_consts[416])))
	bwh = m.Env.PyDict_SetItem(m, ag, bwf, bwg)
	a = m.M
	if bwh < 0 {
		goto u
	}
	asl = m.G1
	bwi = *(*int32)(unsafe.Add(a, uint32(asl)+uint32(_consts[417])))
	bwj = *(*int32)(unsafe.Add(a, uint32(asl)+uint32(_consts[418])))
	bwk = m.Env.PyDict_SetItem(m, ag, bwi, bwj)
	a = m.M
	if bwk < 0 {
		goto u
	}
	asm = m.G1
	bwl = *(*int32)(unsafe.Add(a, uint32(asm)+uint32(_consts[419])))
	bwm = *(*int32)(unsafe.Add(a, uint32(asm)+uint32(_consts[420])))
	bwn = m.Env.PyDict_SetItem(m, ag, bwl, bwm)
	a = m.M
	if bwn < 0 {
		goto u
	}
	asn = m.G1
	bwo = *(*int32)(unsafe.Add(a, uint32(asn)+uint32(_consts[421])))
	bwp = *(*int32)(unsafe.Add(a, uint32(asn)+uint32(_consts[422])))
	bwq = m.Env.PyDict_SetItem(m, ag, bwo, bwp)
	a = m.M
	if bwq < 0 {
		goto u
	}
	aso = m.G1
	bwr = *(*int32)(unsafe.Add(a, uint32(aso)+uint32(_consts[423])))
	bws = *(*int32)(unsafe.Add(a, uint32(aso)+uint32(_consts[424])))
	bwt = m.Env.PyDict_SetItem(m, ag, bwr, bws)
	a = m.M
	if bwt < 0 {
		goto u
	}
	asp = m.G1
	bwu = *(*int32)(unsafe.Add(a, uint32(asp)+uint32(_consts[425])))
	bwv = *(*int32)(unsafe.Add(a, uint32(asp)+uint32(_consts[426])))
	bww = m.Env.PyDict_SetItem(m, ag, bwu, bwv)
	a = m.M
	if bww < 0 {
		goto u
	}
	asq = m.G1
	bwx = *(*int32)(unsafe.Add(a, uint32(asq)+uint32(_consts[427])))
	bwy = *(*int32)(unsafe.Add(a, uint32(asq)+uint32(_consts[428])))
	bwz = m.Env.PyDict_SetItem(m, ag, bwx, bwy)
	a = m.M
	if bwz < 0 {
		goto u
	}
	asr = m.G1
	bwA = *(*int32)(unsafe.Add(a, uint32(asr)+uint32(_consts[429])))
	bwB = *(*int32)(unsafe.Add(a, uint32(asr)+uint32(_consts[430])))
	bwC = m.Env.PyDict_SetItem(m, ag, bwA, bwB)
	a = m.M
	if bwC < 0 {
		goto u
	}
	ass = m.G1
	bwD = *(*int32)(unsafe.Add(a, uint32(ass)+uint32(_consts[431])))
	bwE = *(*int32)(unsafe.Add(a, uint32(ass)+uint32(_consts[432])))
	bwF = m.Env.PyDict_SetItem(m, ag, bwD, bwE)
	a = m.M
	if bwF < 0 {
		goto u
	}
	ast = m.G1
	bwG = *(*int32)(unsafe.Add(a, uint32(ast)+uint32(_consts[433])))
	bwH = *(*int32)(unsafe.Add(a, uint32(ast)+uint32(_consts[434])))
	bwI = m.Env.PyDict_SetItem(m, ag, bwG, bwH)
	a = m.M
	if bwI < 0 {
		goto u
	}
	GL = 0
	asu = m.G1
	bwJ = *(*int32)(unsafe.Add(a, uint32(asu)+uint32(_consts[435])))
	bwK = *(*int32)(unsafe.Add(a, uint32(asu)+uint32(_consts[436])))
	bwL = m.Env.PyDict_SetItem(m, ag, bwJ, bwK)
	a = m.M
	if !(GL <= bwL) {
		aOA = 0
		aOB = GL
		goto gv
	}
	pF = m.Env.PyFloat_FromDouble(m, float64(0.125))
	a = m.M
	if pF == 0 {
		cc = 2121
		cd = GL
		goto r
	}
	asv = 0
	bwM = m.G1
	bwN = *(*int32)(unsafe.Add(a, uint32(bwM)+uint32(_consts[437])))
	bwO = m.Env.PyDict_SetItem(m, ag, bwN, pF)
	a = m.M
	if bwO < asv {
		f1 = pF
		f2 = asv
		goto J
	}
	asw = *(*int32)(unsafe.Add(a, uint32(pF)))
	if 1073741823 < asw {
		goto oJ
	}
	asx = asw + -1
	*(*int32)(unsafe.Add(a, uint32(pF))) = asx
	if asx != 0 {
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
	asy = 0
	bwP = m.G1
	bwQ = *(*int32)(unsafe.Add(a, uint32(bwP)+uint32(_consts[438])))
	bwR = m.Env.PyDict_SetItem(m, ag, bwQ, pG)
	a = m.M
	if bwR < asy {
		f1 = pG
		f2 = asy
		goto J
	}
	asz = *(*int32)(unsafe.Add(a, uint32(pG)))
	if 1073741823 < asz {
		goto oK
	}
	asA = asz + -1
	*(*int32)(unsafe.Add(a, uint32(pG))) = asA
	if asA != 0 {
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
	asB = 0
	bwS = m.G1
	bwT = *(*int32)(unsafe.Add(a, uint32(bwS)+uint32(_consts[439])))
	bwU = m.Env.PyDict_SetItem(m, ag, bwT, pH)
	a = m.M
	if bwU < asB {
		f1 = pH
		f2 = asB
		goto J
	}
	asC = *(*int32)(unsafe.Add(a, uint32(pH)))
	if 1073741823 < asC {
		goto oL
	}
	asD = asC + -1
	*(*int32)(unsafe.Add(a, uint32(pH))) = asD
	if asD != 0 {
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
	asE = 0
	bwV = m.G1
	bwW = *(*int32)(unsafe.Add(a, uint32(bwV)+uint32(_consts[440])))
	bwX = m.Env.PyDict_SetItem(m, ag, bwW, pI)
	a = m.M
	if bwX < asE {
		f1 = pI
		f2 = asE
		goto J
	}
	asF = *(*int32)(unsafe.Add(a, uint32(pI)))
	if 1073741823 < asF {
		goto oM
	}
	asG = asF + -1
	*(*int32)(unsafe.Add(a, uint32(pI))) = asG
	if asG != 0 {
		goto oM
	}
	m.Env.X_Py_Dealloc(m, pI)
	a = m.M
oM:
	asH = m.G1
	bwY = *(*int32)(unsafe.Add(a, uint32(asH)+uint32(_consts[420])))
	bwZ = *(*int32)(unsafe.Add(a, uint32(asH)+uint32(_consts[242])))
	pJ = Fn8884(m, bwY, bwZ)
	a = m.M
	if pJ == 0 {
		cc = 2125
		cd = 0
		goto r
	}
	asI = 0
	bw0 = m.G1
	bw1 = *(*int32)(unsafe.Add(a, uint32(bw0)+uint32(_consts[441])))
	bw2 = m.Env.PyDict_SetItem(m, ag, bw1, pJ)
	a = m.M
	if bw2 < asI {
		f1 = pJ
		f2 = asI
		goto J
	}
	asJ = *(*int32)(unsafe.Add(a, uint32(pJ)))
	if 1073741823 < asJ {
		goto oN
	}
	asK = asJ + -1
	*(*int32)(unsafe.Add(a, uint32(pJ))) = asK
	if asK != 0 {
		goto oN
	}
	m.Env.X_Py_Dealloc(m, pJ)
	a = m.M
oN:
	asL = m.G1
	bw3 = *(*int32)(unsafe.Add(a, uint32(asL)+uint32(_consts[422])))
	bw4 = *(*int32)(unsafe.Add(a, uint32(asL)+uint32(_consts[242])))
	pK = Fn8884(m, bw3, bw4)
	a = m.M
	if pK == 0 {
		cc = 2126
		cd = 0
		goto r
	}
	asM = 0
	bw5 = m.G1
	bw6 = *(*int32)(unsafe.Add(a, uint32(bw5)+uint32(_consts[442])))
	bw7 = m.Env.PyDict_SetItem(m, ag, bw6, pK)
	a = m.M
	if bw7 < asM {
		f1 = pK
		f2 = asM
		goto J
	}
	asN = *(*int32)(unsafe.Add(a, uint32(pK)))
	if 1073741823 < asN {
		goto oO
	}
	asO = asN + -1
	*(*int32)(unsafe.Add(a, uint32(pK))) = asO
	if asO != 0 {
		goto oO
	}
	m.Env.X_Py_Dealloc(m, pK)
	a = m.M
oO:
	asP = m.G1
	bw8 = *(*int32)(unsafe.Add(a, uint32(asP)+uint32(_consts[424])))
	bw9 = *(*int32)(unsafe.Add(a, uint32(asP)+uint32(_consts[242])))
	pL = Fn8884(m, bw8, bw9)
	a = m.M
	if pL == 0 {
		cc = 2127
		cd = 0
		goto r
	}
	asQ = 0
	bxa = m.G1
	bxb = *(*int32)(unsafe.Add(a, uint32(bxa)+uint32(_consts[443])))
	bxc = m.Env.PyDict_SetItem(m, ag, bxb, pL)
	a = m.M
	if bxc < asQ {
		f1 = pL
		f2 = asQ
		goto J
	}
	asR = *(*int32)(unsafe.Add(a, uint32(pL)))
	if 1073741823 < asR {
		goto oP
	}
	asS = asR + -1
	*(*int32)(unsafe.Add(a, uint32(pL))) = asS
	if asS != 0 {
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
	asT = 0
	bxd = m.G1
	bxe = *(*int32)(unsafe.Add(a, uint32(bxd)+uint32(_consts[444])))
	bxf = m.Env.PyDict_SetItem(m, ag, bxe, pM)
	a = m.M
	if bxf < asT {
		f1 = pM
		f2 = asT
		goto J
	}
	asU = *(*int32)(unsafe.Add(a, uint32(pM)))
	if 1073741823 < asU {
		goto oQ
	}
	asV = asU + -1
	*(*int32)(unsafe.Add(a, uint32(pM))) = asV
	if asV != 0 {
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
	asW = 0
	bxg = m.G1
	bxh = *(*int32)(unsafe.Add(a, uint32(bxg)+uint32(_consts[445])))
	bxi = m.Env.PyDict_SetItem(m, ag, bxh, pN)
	a = m.M
	if bxi < asW {
		f1 = pN
		f2 = asW
		goto J
	}
	asX = *(*int32)(unsafe.Add(a, uint32(pN)))
	if 1073741823 < asX {
		goto oR
	}
	asY = asX + -1
	*(*int32)(unsafe.Add(a, uint32(pN))) = asY
	if asY != 0 {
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
	bxj = m.G1
	bxk = *(*int32)(unsafe.Add(a, uint32(bxj)+uint32(_consts[446])))
	bxl = m.Env.PyDict_SetItem(m, ag, bxk, pO)
	a = m.M
	if bxl < 0 {
		BQ = pO
		goto a5
	}
	asZ = *(*int32)(unsafe.Add(a, uint32(pO)))
	if 1073741823 < asZ {
		goto oS
	}
	as0 = asZ + -1
	*(*int32)(unsafe.Add(a, uint32(pO))) = as0
	if as0 != 0 {
		goto oS
	}
	m.Env.X_Py_Dealloc(m, pO)
	a = m.M
oS:
	as1 = m.G1
	bxm = *(*int32)(unsafe.Add(a, uint32(as1)+uint32(_consts[432])))
	bxn = *(*int32)(unsafe.Add(a, uint32(as1)+uint32(_consts[242])))
	pP = Fn8884(m, bxm, bxn)
	a = m.M
	if pP == 0 {
		cc = 2131
		cd = 0
		goto r
	}
	bxo = m.G1
	bxp = *(*int32)(unsafe.Add(a, uint32(bxo)+uint32(_consts[447])))
	bxq = m.Env.PyDict_SetItem(m, ag, bxp, pP)
	a = m.M
	if bxq < 0 {
		BQ = pP
		goto a5
	}
	as2 = *(*int32)(unsafe.Add(a, uint32(pP)))
	if 1073741823 < as2 {
		goto oT
	}
	as3 = as2 + -1
	*(*int32)(unsafe.Add(a, uint32(pP))) = as3
	if as3 != 0 {
		goto oT
	}
	m.Env.X_Py_Dealloc(m, pP)
	a = m.M
oT:
	as4 = m.G1
	bxr = *(*int32)(unsafe.Add(a, uint32(as4)+uint32(_consts[434])))
	bxs = *(*int32)(unsafe.Add(a, uint32(as4)+uint32(_consts[242])))
	pQ = Fn8884(m, bxr, bxs)
	a = m.M
	if pQ == 0 {
		cc = 2132
		cd = 0
		goto r
	}
	bxt = m.G1
	bxu = *(*int32)(unsafe.Add(a, uint32(bxt)+uint32(_consts[448])))
	bxv = m.Env.PyDict_SetItem(m, ag, bxu, pQ)
	a = m.M
	if bxv < 0 {
		BQ = pQ
		goto a5
	}
	as5 = *(*int32)(unsafe.Add(a, uint32(pQ)))
	if 1073741823 < as5 {
		goto oU
	}
	as6 = as5 + -1
	*(*int32)(unsafe.Add(a, uint32(pQ))) = as6
	if as6 != 0 {
		goto oU
	}
	m.Env.X_Py_Dealloc(m, pQ)
	a = m.M
oU:
	as7 = m.G1
	bxw = *(*int32)(unsafe.Add(a, uint32(as7)+uint32(_consts[436])))
	bxx = *(*int32)(unsafe.Add(a, uint32(as7)+uint32(_consts[242])))
	pR = Fn8884(m, bxw, bxx)
	a = m.M
	if pR == 0 {
		cc = 2133
		cd = 0
		goto r
	}
	bxy = m.G1
	bxz = *(*int32)(unsafe.Add(a, uint32(bxy)+uint32(_consts[449])))
	bxA = m.Env.PyDict_SetItem(m, ag, bxz, pR)
	a = m.M
	if bxA < 0 {
		BQ = pR
		goto a5
	}
	as8 = *(*int32)(unsafe.Add(a, uint32(pR)))
	if 1073741823 < as8 {
		goto oV
	}
	as9 = as8 + -1
	*(*int32)(unsafe.Add(a, uint32(pR))) = as9
	if as9 != 0 {
		goto oV
	}
	m.Env.X_Py_Dealloc(m, pR)
	a = m.M
oV:
	bxB = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bxC = m.G9
	bxD = m.G1
	ata = *(*int32)(unsafe.Add(a, uint32(bxD)+uint32(_consts[410])))
	if bxB != bxC {
		goto Bw
	}
	bxE = m.Env.PyDict_SetItem(m, z, ata, ag)
	a = m.M
	atb = bxE
Bx:
	atc = 0
	if atc <= atb {
		goto By
	}
	cc = 2107
	cd = atc
	goto r
Bw:
	bxF = m.Env.PyObject_SetItem(m, z, ata, ag)
	a = m.M
	atb = bxF
	goto Bx
By:
	atd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < atd {
		goto oW
	}
	ate = atd + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ate
	if ate != 0 {
		goto oW
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
oW:
	bxG = m.G1
	bxH = *(*int32)(unsafe.Add(a, uint32(bxG)+uint32(_consts[410])))
	atf = m.Env.PyObject_GetItem(m, z, bxH)
	a = m.M
	if atf != 0 {
		hI = atf
		goto oX
	}
	bxI = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	bxJ = *(*int32)(unsafe.Add(a, uint32(bxI)+uint32(_consts[410])))
	atg = Fn8875(m, bxJ)
	a = m.M
	if atg != 0 {
		hI = atg
		goto oX
	}
	aOD = 2135
	goto gt
oX:
	bxK = m.G1
	ath = *(*int32)(unsafe.Add(a, uint32(bxK)+uint32(_consts[450])))
	bxL = *(*int32)(unsafe.Add(a, uint32(hI)+4))
	ati = *(*int32)(unsafe.Add(a, uint32(bxL)+72))
	if ati == 0 {
		goto Bz
	}
	bxM = m.T0[ati].(func(*base.Module, int32, int32) int32)(m, hI, ath)
	a = m.M
	ke = bxM
BA:
	if ke != 0 {
		goto BB
	}
	atj = 0
	cU = ao
	cV = hI
	cW = atj
	cX = 2135
	cY = al
	cZ = z
	c0 = atj
	goto x
Bz:
	bxN = m.Env.PyObject_GetAttr(m, hI, ath)
	a = m.M
	ke = bxN
	goto BA
BB:
	atk = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < atk {
		goto oY
	}
	atl = atk + -1
	*(*int32)(unsafe.Add(a, uint32(hI))) = atl
	if atl != 0 {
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
	bxO = m.G1
	bxP = *(*int32)(unsafe.Add(a, uint32(bxO)+uint32(_consts[410])))
	GO = m.Env.PyObject_GetItem(m, z, bxP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = GO
	if GO != 0 {
		vW = GO
		goto BC
	}
	bxQ = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	bxR = *(*int32)(unsafe.Add(a, uint32(bxQ)+uint32(_consts[410])))
	GP = Fn8875(m, bxR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = GP
	if GP == 0 {
		hJ = GN
		goto R
	}
	vW = GP
BC:
	bxS = m.G1
	bxT = *(*int32)(unsafe.Add(a, uint32(bxS)+uint32(_consts[451])))
	atm = Fn8885(m, vW, bxT, b+48, b+44)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = atm
	if atm == 0 {
		hJ = GN
		goto R
	}
	atn = *(*int32)(unsafe.Add(a, uint32(vW)))
	if 1073741823 < atn {
		goto oZ
	}
	ato = atn + -1
	*(*int32)(unsafe.Add(a, uint32(vW))) = ato
	if ato != 0 {
		goto oZ
	}
	m.Env.X_Py_Dealloc(m, vW)
	a = m.M
oZ:
	GQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = GQ
	Fn8862(m, GQ)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = GQ
	bxU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bxV = *(*int32)(unsafe.Add(a, uint32(b)+48))
o0:
	bxW = Fn8886(m, fq, bxV, b+60, b+52, b+56, bxU)
	a = m.M
	switch bxW + 1 {
	case 0:
		hJ = fq
		goto R
	case 1:
		goto BD
	default:
	}
	pS = m.G1
	bxX = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[13])))
	bxY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[13]))) = bxY
	Fn8862(m, bxX)
	a = m.M
	bxZ = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[14])))
	bx0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[14]))) = bx0
	GR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = GR
	Fn8862(m, bxZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = GR
	bx1 = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[13])))
	bx2 = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[452])))
	atp = m.Env.PySequence_Contains(m, bx1, bx2)
	a = m.M
	if atp < GR {
		hJ = fq
		goto R
	}
	if atp != 0 {
		goto o0
	}
	bx3 = m.G1
	Av = *(*int32)(unsafe.Add(a, uint32(bx3)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Av
	atq = *(*int32)(unsafe.Add(a, uint32(Av)))
	if 1073741823 < atq {
		atr = Av
		goto BE
	}
	*(*int32)(unsafe.Add(a, uint32(Av))) = atq + 1
	bx4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	atr = bx4
BE:
	Aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Aw
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = atr
	bx5 = m.G1
	bx6 = *(*int32)(unsafe.Add(a, uint32(bx5)+uint32(_consts[453])))
	pT = m.Env.PyObject_VectorcallMethod(m, bx6, b+64, int32(-2147483647), Aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pT
	bx7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn8862(m, bx7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Aw
	if pT == Aw {
		hJ = fq
		goto R
	}
	GS = 0
	ats = Fn8887(m, pT, GS, GS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ats
	if ats == GS {
		hJ = fq
		goto R
	}
	att = *(*int32)(unsafe.Add(a, uint32(pT)))
	if 1073741823 < att {
		goto o1
	}
	atu = att + -1
	*(*int32)(unsafe.Add(a, uint32(pT))) = atu
	if atu != 0 {
		goto o1
	}
	m.Env.X_Py_Dealloc(m, pT)
	a = m.M
o1:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	bx8 = m.G1
	bx9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bya = *(*int32)(unsafe.Add(a, uint32(bx8)+uint32(_consts[14])))
	byb = m.Env.PyDict_SetItem(m, kf, bx9, bya)
	a = m.M
	if byb != 0 {
		hJ = fq
		goto R
	}
	GT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	atv = *(*int32)(unsafe.Add(a, uint32(GT)))
	if 1073741823 < atv {
		goto o2
	}
	atw = atv + -1
	*(*int32)(unsafe.Add(a, uint32(GT))) = atw
	if atw != 0 {
		goto o2
	}
	m.Env.X_Py_Dealloc(m, GT)
	a = m.M
o2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	goto o0
BF:
	atE = *(*int32)(unsafe.Add(a, uint32(Ay)))
	if 1073741823 < atE {
		goto o3
	}
	atF = atE + -1
	*(*int32)(unsafe.Add(a, uint32(Ay))) = atF
	if atF != 0 {
		goto o3
	}
	m.Env.X_Py_Dealloc(m, Ay)
	a = m.M
o3:
	byg = *(*int32)(unsafe.Add(a, uint32(z)+4))
	byh = m.G9
	atG = m.G1
	atH = *(*int32)(unsafe.Add(a, uint32(atG)+uint32(_consts[454])))
	atI = *(*int32)(unsafe.Add(a, uint32(atG)+uint32(_consts[455])))
	if byg != byh {
		goto BG
	}
	byi = m.Env.PyDict_SetItem(m, z, atI, atH)
	a = m.M
	atJ = byi
BH:
	AA = 0
	if AA <= atJ {
		goto BI
	}
	lR = 2137
	lS = AA
	goto U
R:
	Az = m.G1
	bye = *(*int32)(unsafe.Add(a, uint32(Az)+uint32(_consts[13])))
	Fn8862(m, bye)
	a = m.M
	atD = 0
	*(*int32)(unsafe.Add(a, uint32(Az)+uint32(_consts[13]))) = atD
	byf = *(*int32)(unsafe.Add(a, uint32(Az)+uint32(_consts[14])))
	Fn8862(m, byf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Az)+uint32(_consts[14]))) = atD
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
	atx = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < atx {
		goto o4
	}
	aty = atx + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = aty
	if aty != 0 {
		goto o4
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
o4:
	Ax = m.G1
	byc = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[13])))
	Fn8862(m, byc)
	a = m.M
	GU = 0
	*(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[13]))) = GU
	byd = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[14])))
	Fn8862(m, byd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[14]))) = GU
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = GU
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kf
	Ay = Fn8876(m, ke, b+68, -2147483647)
	a = m.M
	atz = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < atz {
		goto o5
	}
	atA = atz + -1
	*(*int32)(unsafe.Add(a, uint32(kf))) = atA
	if atA != 0 {
		goto o5
	}
	m.Env.X_Py_Dealloc(m, kf)
	a = m.M
o5:
	atB = *(*int32)(unsafe.Add(a, uint32(ke)))
	if 1073741823 < atB {
		goto o6
	}
	atC = atB + -1
	*(*int32)(unsafe.Add(a, uint32(ke))) = atC
	if atC != 0 {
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
	byj = m.Env.PyObject_SetItem(m, z, atI, atH)
	a = m.M
	atJ = byj
	goto BH
BI:
	byk = m.G1
	byl = *(*int32)(unsafe.Add(a, uint32(byk)+uint32(_consts[18])))
	hK = Fn8875(m, byl)
	a = m.M
	if hK == 0 {
		lR = 2138
		lS = AA
		goto U
	}
	bym = m.G1
	atK = *(*int32)(unsafe.Add(a, uint32(bym)+uint32(_consts[456])))
	byn = *(*int32)(unsafe.Add(a, uint32(hK)+4))
	atL = *(*int32)(unsafe.Add(a, uint32(byn)+72))
	if atL == 0 {
		goto BJ
	}
	byo = m.T0[atL].(func(*base.Module, int32, int32) int32)(m, hK, atK)
	a = m.M
	hL = byo
BK:
	if hL != 0 {
		goto BL
	}
	atM = 0
	Cl = ao
	Cm = hK
	Cn = 2138
	Co = al
	Cp = z
	Cq = atM
	Cr = AA
	Cs = atM
	goto aU
BJ:
	byp = m.Env.PyObject_GetAttr(m, hK, atK)
	a = m.M
	hL = byp
	goto BK
BL:
	atN = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < atN {
		goto o7
	}
	atO = atN + -1
	*(*int32)(unsafe.Add(a, uint32(hK))) = atO
	if atO != 0 {
		goto o7
	}
	m.Env.X_Py_Dealloc(m, hK)
	a = m.M
o7:
	byq = m.G1
	byr = *(*int32)(unsafe.Add(a, uint32(byq)+uint32(_consts[455])))
	atP = m.Env.PyObject_GetItem(m, z, byr)
	a = m.M
	if atP != 0 {
		pU = atP
		goto o8
	}
	bys = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	byt = *(*int32)(unsafe.Add(a, uint32(bys)+uint32(_consts[455])))
	atQ = Fn8875(m, byt)
	a = m.M
	if atQ != 0 {
		pU = atQ
		goto o8
	}
	AC = 0
	AD = hL
	AE = 2138
dx:
	auz = 0
	aV = ao
	aW = AC
	aX = AD
	aY = auz
	aZ = AE
	a0 = al
	a1 = z
	a2 = auz
	goto i
BM:
	auA = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < auA {
		goto o9
	}
	auB = auA + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = auB
	if auB != 0 {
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
	byu = m.G1
	byv = *(*int32)(unsafe.Add(a, uint32(byu)+uint32(_consts[18])))
	hM = Fn8875(m, byv)
	a = m.M
	if hM == 0 {
		aOt = 2138
		aOu = 0
		goto gx
	}
	byw = m.G1
	atR = *(*int32)(unsafe.Add(a, uint32(byw)+uint32(_consts[457])))
	byx = *(*int32)(unsafe.Add(a, uint32(hM)+4))
	atS = *(*int32)(unsafe.Add(a, uint32(byx)+72))
	if atS == 0 {
		goto BO
	}
	byy = m.T0[atS].(func(*base.Module, int32, int32) int32)(m, hM, atR)
	a = m.M
	GV = byy
BP:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = GV
	if GV != 0 {
		goto BQ
	}
	aOt = 2138
	aOu = hM
	goto gx
BO:
	byz = m.Env.PyObject_GetAttr(m, hM, atR)
	a = m.M
	GV = byz
	goto BP
BQ:
	atT = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < atT {
		goto pa
	}
	atU = atT + -1
	*(*int32)(unsafe.Add(a, uint32(hM))) = atU
	if atU != 0 {
		goto pa
	}
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
pa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	byA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = byA
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pU
	kg = Fn8876(m, hL, b+68, -2147483646)
	a = m.M
	atV = *(*int32)(unsafe.Add(a, uint32(pU)))
	if 1073741823 < atV {
		goto pb
	}
	atW = atV + -1
	*(*int32)(unsafe.Add(a, uint32(pU))) = atW
	if atW != 0 {
		goto pb
	}
	m.Env.X_Py_Dealloc(m, pU)
	a = m.M
pb:
	GW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	atX = *(*int32)(unsafe.Add(a, uint32(GW)))
	if 1073741823 < atX {
		goto pc
	}
	atY = atX + -1
	*(*int32)(unsafe.Add(a, uint32(GW))) = atY
	if atY != 0 {
		goto pc
	}
	m.Env.X_Py_Dealloc(m, GW)
	a = m.M
pc:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	atZ = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < atZ {
		goto pd
	}
	at0 = atZ + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = at0
	if at0 != 0 {
		goto pd
	}
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
pd:
	if kg == 0 {
		at1 = 0
		aOv = 2138
		aOw = at1
		aOx = at1
		goto gw
	}
	byB = *(*int32)(unsafe.Add(a, uint32(z)+4))
	byC = m.G9
	byD = m.G1
	at2 = *(*int32)(unsafe.Add(a, uint32(byD)+uint32(_consts[458])))
	if byB != byC {
		goto BR
	}
	byE = m.Env.PyDict_SetItem(m, z, at2, kg)
	a = m.M
	at3 = byE
BS:
	if 0 <= at3 {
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
	byF = m.Env.PyObject_SetItem(m, z, at2, kg)
	a = m.M
	at3 = byF
	goto BS
BT:
	at4 = *(*int32)(unsafe.Add(a, uint32(kg)))
	if 1073741823 < at4 {
		goto pe
	}
	at5 = at4 + -1
	*(*int32)(unsafe.Add(a, uint32(kg))) = at5
	if at5 != 0 {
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
	at6 = m.G1
	byG = *(*int32)(unsafe.Add(a, uint32(at6)+uint32(_consts[192])))
	byH = *(*int32)(unsafe.Add(a, uint32(at6)+uint32(_consts[193])))
	byI = m.Env.PyDict_SetItem(m, dI, byG, byH)
	a = m.M
	if byI < 0 {
		goto a6
	}
	at7 = m.G1
	byJ = *(*int32)(unsafe.Add(a, uint32(at7)+uint32(_consts[194])))
	byK = *(*int32)(unsafe.Add(a, uint32(at7)+uint32(_consts[74])))
	byL = m.Env.PyDict_SetItem(m, dI, byJ, byK)
	a = m.M
	if byL < 0 {
		goto a6
	}
	at8 = m.G1
	byM = *(*int32)(unsafe.Add(a, uint32(at8)+uint32(_consts[96])))
	byN = *(*int32)(unsafe.Add(a, uint32(at8)+uint32(_consts[195])))
	byO = m.Env.PyDict_SetItem(m, dI, byM, byN)
	a = m.M
	if byO < 0 {
		goto a6
	}
	vX = m.G1
	byP = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[459])))
	at9 = 0
	byQ = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[91])))
	byR = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[1])))
	byS = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[460])))
	hN = Fn8880(m, vX+862384, 2, byP, at9, byQ, byR, byS)
	a = m.M
	if hN == at9 {
		goto a6
	}
	byT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hN)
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
	kh = Fn8883(m, hN)
	a = m.M
	if kh == 0 {
		AC = 0
		AD = hN
		AE = 2140
		goto dx
	}
	aua = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < aua {
		goto pf
	}
	aub = aua + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = aub
	if aub != 0 {
		goto pf
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
pf:
	byU = *(*int32)(unsafe.Add(a, uint32(z)+4))
	byV = m.G9
	byW = m.G1
	auc = *(*int32)(unsafe.Add(a, uint32(byW)+uint32(_consts[198])))
	if byU != byV {
		goto BU
	}
	byX = m.Env.PyDict_SetItem(m, z, auc, kh)
	a = m.M
	aud = byX
BV:
	aue = 0
	if aue <= aud {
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
	da = aue
	db = GX
	goto E
BU:
	byY = m.Env.PyObject_SetItem(m, z, auc, kh)
	a = m.M
	aud = byY
	goto BV
BW:
	auf = *(*int32)(unsafe.Add(a, uint32(kh)))
	if 1073741823 < auf {
		goto pg
	}
	aug = auf + -1
	*(*int32)(unsafe.Add(a, uint32(kh))) = aug
	if aug != 0 {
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
	auh = m.G1
	byZ = *(*int32)(unsafe.Add(a, uint32(auh)+uint32(_consts[389])))
	by0 = *(*int32)(unsafe.Add(a, uint32(auh)+uint32(_consts[205])))
	by1 = m.Env.PyDict_SetItem(m, dJ, byZ, by0)
	a = m.M
	if by1 < 0 {
		goto a7
	}
	aui = m.G1
	by2 = *(*int32)(unsafe.Add(a, uint32(aui)+uint32(_consts[252])))
	by3 = *(*int32)(unsafe.Add(a, uint32(aui)+uint32(_consts[253])))
	by4 = m.Env.PyDict_SetItem(m, dJ, by2, by3)
	a = m.M
	if by4 < 0 {
		goto a7
	}
	auj = m.G1
	by5 = *(*int32)(unsafe.Add(a, uint32(auj)+uint32(_consts[96])))
	by6 = *(*int32)(unsafe.Add(a, uint32(auj)+uint32(_consts[408])))
	by7 = m.Env.PyDict_SetItem(m, dJ, by5, by6)
	a = m.M
	if by7 < 0 {
		goto a7
	}
	vZ = m.G1
	by8 = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[461])))
	auk = 0
	by9 = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[91])))
	bza = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[1])))
	bzb = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[462])))
	hO = Fn8880(m, vZ+862400, 2, by8, auk, by9, bza, bzb)
	a = m.M
	if hO == auk {
		goto a7
	}
	bzc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hO)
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
	ki = Fn8883(m, hO)
	a = m.M
	if ki == 0 {
		AC = 0
		AD = hO
		AE = 2157
		goto dx
	}
	aul = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < aul {
		goto ph
	}
	aum = aul + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = aum
	if aum != 0 {
		goto ph
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
ph:
	bzd = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bze = m.G9
	bzf = m.G1
	aun = *(*int32)(unsafe.Add(a, uint32(bzf)+uint32(_consts[463])))
	if bzd != bze {
		goto BX
	}
	bzg = m.Env.PyDict_SetItem(m, z, aun, ki)
	a = m.M
	auo = bzg
BY:
	aup = 0
	if aup <= auo {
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
	da = aup
	db = GY
	goto E
BX:
	bzh = m.Env.PyObject_SetItem(m, z, aun, ki)
	a = m.M
	auo = bzh
	goto BY
BZ:
	auq = *(*int32)(unsafe.Add(a, uint32(ki)))
	if 1073741823 < auq {
		goto pi
	}
	aur = auq + -1
	*(*int32)(unsafe.Add(a, uint32(ki))) = aur
	if aur != 0 {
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
	aus = m.G1
	bzi = *(*int32)(unsafe.Add(a, uint32(aus)+uint32(_consts[32])))
	bzj = *(*int32)(unsafe.Add(a, uint32(aus)+uint32(_consts[94])))
	bzk = m.Env.PyDict_SetItem(m, dK, bzi, bzj)
	a = m.M
	if bzk < 0 {
		goto a8
	}
	aut = m.G1
	bzl = *(*int32)(unsafe.Add(a, uint32(aut)+uint32(_consts[464])))
	bzm = *(*int32)(unsafe.Add(a, uint32(aut)+uint32(_consts[123])))
	bzn = m.Env.PyDict_SetItem(m, dK, bzl, bzm)
	a = m.M
	if bzn < 0 {
		goto a8
	}
	auu = m.G1
	bzo = *(*int32)(unsafe.Add(a, uint32(auu)+uint32(_consts[96])))
	bzp = *(*int32)(unsafe.Add(a, uint32(auu)+uint32(_consts[123])))
	bzq = m.Env.PyDict_SetItem(m, dK, bzo, bzp)
	a = m.M
	if bzq < 0 {
		goto a8
	}
	v1 = m.G1
	GZ = 0
	bzr = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[465])))
	bzs = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[91])))
	bzt = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[1])))
	bzu = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[466])))
	dL = Fn8880(m, v1+862416, GZ, bzr, GZ, bzs, bzt, bzu)
	a = m.M
	if dL == GZ {
		goto a8
	}
	bzv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dL)
	a = m.M
	bzw = m.G1
	G2 = *(*int32)(unsafe.Add(a, uint32(bzw)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(dL)+64)) = G2
	auv = *(*int32)(unsafe.Add(a, uint32(G2)))
	if 1073741823 < auv {
		goto B0
	}
	*(*int32)(unsafe.Add(a, uint32(G2))) = auv + 1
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
	bzx = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bzy = m.G9
	bzz = m.G1
	auw = *(*int32)(unsafe.Add(a, uint32(bzz)+uint32(_consts[468])))
	if bzx != bzy {
		goto B1
	}
	bzA = m.Env.PyDict_SetItem(m, z, auw, dL)
	a = m.M
	aux = bzA
B2:
	auy = 0
	if auy <= aux {
		goto BM
	}
	AC = auy
	AD = dL
	AE = 2182
	goto dx
B1:
	bzB = m.Env.PyObject_SetItem(m, z, auw, dL)
	a = m.M
	aux = bzB
	goto B2
BN:
	auC = m.G1
	bzC = *(*int32)(unsafe.Add(a, uint32(auC)+uint32(_consts[469])))
	bzD = *(*int32)(unsafe.Add(a, uint32(auC)+uint32(_consts[123])))
	bzE = m.Env.PyDict_SetItem(m, fr, bzC, bzD)
	a = m.M
	if bzE < 0 {
		goto cn
	}
	auD = m.G1
	bzF = *(*int32)(unsafe.Add(a, uint32(auD)+uint32(_consts[96])))
	bzG = *(*int32)(unsafe.Add(a, uint32(auD)+uint32(_consts[470])))
	bzH = m.Env.PyDict_SetItem(m, fr, bzF, bzG)
	a = m.M
	if bzH < 0 {
		goto cn
	}
	v3 = m.G1
	G4 = 0
	bzI = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[471])))
	bzJ = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[91])))
	bzK = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[1])))
	bzL = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[472])))
	fs = Fn8880(m, v3+862432, G4, bzI, G4, bzJ, bzK, bzL)
	a = m.M
	if fs == G4 {
		goto cn
	}
	bzM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fs)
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
	bzN = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bzO = m.G9
	bzP = m.G1
	auE = *(*int32)(unsafe.Add(a, uint32(bzP)+uint32(_consts[473])))
	if bzN != bzO {
		goto B3
	}
	bzQ = m.Env.PyDict_SetItem(m, z, auE, fs)
	a = m.M
	auF = bzQ
B4:
	auG = 0
	if auG <= auF {
		goto B5
	}
	Ha = 0
	c2 = ao
	c3 = b
	c4 = Ha
	c5 = fs
	c6 = 2213
	c7 = al
	c8 = z
	c9 = Ha
	da = auG
	db = Ha
	goto E
B3:
	bzR = m.Env.PyObject_SetItem(m, z, auE, fs)
	a = m.M
	auF = bzR
	goto B4
B5:
	auH = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < auH {
		goto pj
	}
	auI = auH + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = auI
	if auI != 0 {
		goto pj
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
pj:
	bzS = m.G1
	bzT = *(*int32)(unsafe.Add(a, uint32(bzS)+uint32(_consts[408])))
	kj = Fn8881(m, ao, bzT, al, z)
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
	bzU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kj)
	a = m.M
	auJ = m.G1
	bzV = *(*int32)(unsafe.Add(a, uint32(auJ)+uint32(_consts[1])))
	bzW = *(*int32)(unsafe.Add(a, uint32(auJ)+uint32(_consts[408])))
	bzX = m.Env.PyDict_SetItem(m, bzV, bzW, kj)
	a = m.M
	if !(0 <= bzX) {
		BS = ao
		BT = kj
		BU = pE
		BV = al
		BW = z
		goto a4
	}
	auK = *(*int32)(unsafe.Add(a, uint32(kj)))
	if 1073741823 < auK {
		goto pk
	}
	auL = auK + -1
	*(*int32)(unsafe.Add(a, uint32(kj))) = auL
	if auL != 0 {
		goto pk
	}
	m.Env.X_Py_Dealloc(m, kj)
	a = m.M
pk:
	auM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < auM {
		goto pl
	}
	auN = auM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = auN
	if auN != 0 {
		goto pl
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
pl:
	auO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < auO {
		goto pm
	}
	auP = auO + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = auP
	if auP != 0 {
		goto pm
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
pm:
	auQ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < auQ {
		goto pn
	}
	auR = auQ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = auR
	if auR != 0 {
		goto pn
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
pn:
	auS = 2236
	Z = 1
	cQ = m.Env.PyDict_New(m)
	a = m.M
	if cQ == 0 {
		iI = Z
		iJ = auS
		iK = 0
		goto O
	}
	auT = m.G1
	bzY = *(*int32)(unsafe.Add(a, uint32(auT)+uint32(_consts[474])))
	bzZ = *(*int32)(unsafe.Add(a, uint32(auT)+uint32(_consts[123])))
	bz0 = m.Env.PyDict_SetItem(m, cQ, bzY, bzZ)
	a = m.M
	if bz0 < 0 {
		goto ao
	}
	auU = m.G1
	bz1 = *(*int32)(unsafe.Add(a, uint32(auU)+uint32(_consts[475])))
	bz2 = *(*int32)(unsafe.Add(a, uint32(auU)+uint32(_consts[123])))
	bz3 = m.Env.PyDict_SetItem(m, cQ, bz1, bz2)
	a = m.M
	if bz3 < 0 {
		goto ao
	}
	auV = m.G1
	bz4 = *(*int32)(unsafe.Add(a, uint32(auV)+uint32(_consts[476])))
	bz5 = *(*int32)(unsafe.Add(a, uint32(auV)+uint32(_consts[123])))
	bz6 = m.Env.PyDict_SetItem(m, cQ, bz4, bz5)
	a = m.M
	if bz6 < 0 {
		goto ao
	}
	auW = m.G1
	bz7 = *(*int32)(unsafe.Add(a, uint32(auW)+uint32(_consts[96])))
	bz8 = *(*int32)(unsafe.Add(a, uint32(auW)+uint32(_consts[294])))
	bz9 = m.Env.PyDict_SetItem(m, cQ, bz7, bz8)
	a = m.M
	if bz9 < 0 {
		goto ao
	}
	v6 = m.G1
	Hb = 0
	bAa = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[477])))
	bAb = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[91])))
	bAc = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[1])))
	bAd = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[478])))
	hP = Fn8880(m, v6+862448, Hb, bAa, Hb, bAb, bAc, bAd)
	a = m.M
	if hP == Hb {
		goto ao
	}
	bAe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hP)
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
	auX = 0
	auY = m.G1
	bAf = *(*int32)(unsafe.Add(a, uint32(auY)+uint32(_consts[1])))
	bAg = *(*int32)(unsafe.Add(a, uint32(auY)+uint32(_consts[477])))
	bAh = m.Env.PyDict_SetItem(m, bAf, bAg, hP)
	a = m.M
	if !(auX <= bAh) {
		pV = 0
		c = hP
		d = b
		e = pV
		f = pV
		g = 2236
		h = pV
		i = pV
		j = pV
		k = auX
		l = pV
		goto a
	}
	auZ = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < auZ {
		goto po
	}
	au0 = auZ + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = au0
	if au0 != 0 {
		goto po
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
po:
	Hc = 0
	bAi = m.G1
	bAj = *(*int32)(unsafe.Add(a, uint32(bAi)+uint32(_consts[40])))
	dM = Fn8875(m, bAj)
	a = m.M
	if dM == 0 {
		iI = Z
		iJ = 2241
		iK = Hc
		goto O
	}
	bAk = m.G22
	if dM == bAk {
		goto pp
	}
	bAl = m.G21
	if dM == bAl {
		goto pp
	}
	bAm = m.G5
	if dM != bAm {
		goto B6
	}
pp:
	bAn = m.G22
	au4 = base.B2i32(dM == bAn)
B7:
	au5 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < au5 {
		goto pq
	}
	au6 = au5 + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = au6
	if au6 != 0 {
		goto pq
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
pq:
	if au4 == 0 {
		goto B8
	}
	bAo = m.G1
	bAp = *(*int32)(unsafe.Add(a, uint32(bAo)+uint32(_consts[41])))
	kk = Fn8875(m, bAp)
	a = m.M
	if kk != 0 {
		goto B9
	}
	iI = Z
	iJ = 2242
	iK = Hc
	goto O
B6:
	au1 = 0
	au2 = m.Env.PyObject_IsTrue(m, dM)
	a = m.M
	if au1 <= au2 {
		au4 = au2
		goto B7
	}
	au3 = 0
	aQg = dM
	aQh = 2241
	aQi = au3
	aQj = au3
	aQk = au1
	goto fA
at:
	awp = 2285
	b8 = m.Env.PyDict_New(m)
	a = m.M
	if b8 == 0 {
		cp = Z
		cq = awp
		cr = Hc
		goto t
	}
	bB0 = m.G1
	bB1 = *(*int32)(unsafe.Add(a, uint32(bB0)+uint32(_consts[93])))
	bB2 = m.G5
	bB3 = m.Env.PyDict_SetItem(m, b8, bB1, bB2)
	a = m.M
	if bB3 < 0 {
		goto ac
	}
	bB4 = m.G1
	bB5 = *(*int32)(unsafe.Add(a, uint32(bB4)+uint32(_consts[103])))
	bB6 = m.G5
	bB7 = m.Env.PyDict_SetItem(m, b8, bB5, bB6)
	a = m.M
	if bB7 < 0 {
		goto ac
	}
	bB8 = m.G1
	bB9 = *(*int32)(unsafe.Add(a, uint32(bB8)+uint32(_consts[104])))
	bCa = m.G5
	bCb = m.Env.PyDict_SetItem(m, b8, bB9, bCa)
	a = m.M
	if bCb < 0 {
		goto ac
	}
	bCc = m.G1
	bCd = *(*int32)(unsafe.Add(a, uint32(bCc)+uint32(_consts[105])))
	bCe = m.G5
	bCf = m.Env.PyDict_SetItem(m, b8, bCd, bCe)
	a = m.M
	if bCf < 0 {
		goto ac
	}
	bCg = m.G1
	bCh = *(*int32)(unsafe.Add(a, uint32(bCg)+uint32(_consts[106])))
	bCi = m.G5
	bCj = m.Env.PyDict_SetItem(m, b8, bCh, bCi)
	a = m.M
	if bCj < 0 {
		goto ac
	}
	b9 = m.Env.PyDict_New(m)
	a = m.M
	if b9 == 0 {
		goto ac
	}
	awq = m.G1
	bCk = *(*int32)(unsafe.Add(a, uint32(awq)+uint32(_consts[93])))
	bCl = *(*int32)(unsafe.Add(a, uint32(awq)+uint32(_consts[108])))
	bCm = m.Env.PyDict_SetItem(m, b9, bCk, bCl)
	a = m.M
	if bCm < 0 {
		goto V
	}
	awr = m.G1
	bCn = *(*int32)(unsafe.Add(a, uint32(awr)+uint32(_consts[103])))
	bCo = *(*int32)(unsafe.Add(a, uint32(awr)+uint32(_consts[479])))
	bCp = m.Env.PyDict_SetItem(m, b9, bCn, bCo)
	a = m.M
	if bCp < 0 {
		goto V
	}
	aws = m.G1
	bCq = *(*int32)(unsafe.Add(a, uint32(aws)+uint32(_consts[104])))
	bCr = *(*int32)(unsafe.Add(a, uint32(aws)+uint32(_consts[479])))
	bCs = m.Env.PyDict_SetItem(m, b9, bCq, bCr)
	a = m.M
	if bCs < 0 {
		goto V
	}
	awt = m.G1
	bCt = *(*int32)(unsafe.Add(a, uint32(awt)+uint32(_consts[105])))
	bCu = *(*int32)(unsafe.Add(a, uint32(awt)+uint32(_consts[479])))
	bCv = m.Env.PyDict_SetItem(m, b9, bCt, bCu)
	a = m.M
	if bCv < 0 {
		goto V
	}
	awu = m.G1
	bCw = *(*int32)(unsafe.Add(a, uint32(awu)+uint32(_consts[106])))
	bCx = *(*int32)(unsafe.Add(a, uint32(awu)+uint32(_consts[479])))
	bCy = m.Env.PyDict_SetItem(m, b9, bCw, bCx)
	a = m.M
	if bCy < 0 {
		goto V
	}
	awv = m.G1
	bCz = *(*int32)(unsafe.Add(a, uint32(awv)+uint32(_consts[96])))
	bCA = *(*int32)(unsafe.Add(a, uint32(awv)+uint32(_consts[480])))
	bCB = m.Env.PyDict_SetItem(m, b9, bCz, bCA)
	a = m.M
	if bCB < 0 {
		goto V
	}
	wm = m.G1
	Hk = 0
	bCC = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[481])))
	bCD = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[91])))
	bCE = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[1])))
	bCF = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[482])))
	fv = Fn8880(m, wm+862528, Hk, bCC, Hk, bCD, bCE, bCF)
	a = m.M
	if fv == Hk {
		goto V
	}
	bCG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fv)+68)) = b8
	aww = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < aww {
		goto Ca
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = aww + 1
Ca:
	*(*int32)(unsafe.Add(a, uint32(fv)+76)) = b9
	awx = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < awx {
		goto Cb
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = awx + 1
Cb:
	awy = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < awy {
		goto pr
	}
	awz = awy + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = awz
	if awz != 0 {
		goto pr
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
pr:
	awA = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < awA {
		goto ps
	}
	awB = awA + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = awB
	if awB != 0 {
		goto ps
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
ps:
	awC = 0
	awD = m.G1
	bCH = *(*int32)(unsafe.Add(a, uint32(awD)+uint32(_consts[1])))
	bCI = *(*int32)(unsafe.Add(a, uint32(awD)+uint32(_consts[481])))
	bCJ = m.Env.PyDict_SetItem(m, bCH, bCI, fv)
	a = m.M
	if awC <= bCJ {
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
	t = awC
	u = wn
	v = fv
	goto b
pt:
	m.Env.X_Py_Dealloc(m, awo)
	a = m.M
	goto at
B8:
	AF = 0
	Hg = 2246
	AG = m.G1
	bAE = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[4])))
	avu = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[483])))
	bAF = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[91])))
	bAG = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[484])))
	a9 = Fn8879(m, AF, bAE, avu, avu, bAF, bAG)
	a = m.M
	if a9 == AF {
		a5 = Z
		a6 = Hg
		a7 = AF
		goto j
	}
	dN = m.Env.PyDict_New(m)
	a = m.M
	if dN != 0 {
		goto Cd
	}
	Hh = 0
	Dk = Hh
	Dl = Z
	Dm = Hh
	Dn = 2249
	Do = a9
	Dp = Hh
	Dq = AF
	goto bw
B9:
	bAq = m.G1
	bAr = *(*int32)(unsafe.Add(a, uint32(bAq)+uint32(_consts[25])))
	pW = Fn8875(m, bAr)
	a = m.M
	if pW == 0 {
		Hd = 0
		aOp = Hd
		aOq = Hd
		aOr = Hd
		goto gy
	}
	bAs = m.G47
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bAs
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pW
	pX = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if pX == 0 {
		au7 = 0
		aOp = au7
		aOq = au7
		aOr = pW
		goto gy
	}
	au8 = *(*int32)(unsafe.Add(a, uint32(pW)))
	if 1073741823 < au8 {
		goto pu
	}
	au9 = au8 + -1
	*(*int32)(unsafe.Add(a, uint32(pW))) = au9
	if au9 != 0 {
		goto pu
	}
	m.Env.X_Py_Dealloc(m, pW)
	a = m.M
pu:
	pY = Fn8882(m, kk, pX)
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
	ava = *(*int32)(unsafe.Add(a, uint32(kk)))
	if 1073741823 < ava {
		goto pv
	}
	avb = ava + -1
	*(*int32)(unsafe.Add(a, uint32(kk))) = avb
	if avb != 0 {
		goto pv
	}
	m.Env.X_Py_Dealloc(m, kk)
	a = m.M
pv:
	avc = *(*int32)(unsafe.Add(a, uint32(pX)))
	if 1073741823 < avc {
		goto pw
	}
	avd = avc + -1
	*(*int32)(unsafe.Add(a, uint32(pX))) = avd
	if avd != 0 {
		goto pw
	}
	m.Env.X_Py_Dealloc(m, pX)
	a = m.M
pw:
	ave = 0
	avf = m.G1
	bAt = *(*int32)(unsafe.Add(a, uint32(avf)+uint32(_consts[1])))
	bAu = *(*int32)(unsafe.Add(a, uint32(avf)+uint32(_consts[483])))
	bAv = m.Env.PyDict_SetItem(m, bAt, bAu, pY)
	a = m.M
	if !(ave <= bAv) {
		v8 = 0
		p = v8
		n = b
		w = Z
		q = v8
		x = 2242
		r = v8
		s = v8
		t = v8
		u = ave
		v = pY
		goto b
	}
	avg = *(*int32)(unsafe.Add(a, uint32(pY)))
	if 1073741823 < avg {
		goto px
	}
	avh = avg + -1
	*(*int32)(unsafe.Add(a, uint32(pY))) = avh
	if avh != 0 {
		goto px
	}
	m.Env.X_Py_Dealloc(m, pY)
	a = m.M
px:
	avi = 2243
	bAw = m.G1
	bAx = *(*int32)(unsafe.Add(a, uint32(bAw)+uint32(_consts[41])))
	kl = Fn8875(m, bAx)
	a = m.M
	if kl == 0 {
		ce = Z
		cf = avi
		goto q
	}
	bAy = m.G1
	bAz = *(*int32)(unsafe.Add(a, uint32(bAy)+uint32(_consts[25])))
	p0 = Fn8875(m, bAz)
	a = m.M
	if p0 == 0 {
		He = 0
		aOm = He
		aOn = He
		aOo = He
		goto gz
	}
	bAA = m.G47
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bAA
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p0
	p1 = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if p1 == 0 {
		avj = 0
		aOm = avj
		aOn = avj
		aOo = p0
		goto gz
	}
	avk = *(*int32)(unsafe.Add(a, uint32(p0)))
	if 1073741823 < avk {
		goto py
	}
	avl = avk + -1
	*(*int32)(unsafe.Add(a, uint32(p0))) = avl
	if avl != 0 {
		goto py
	}
	m.Env.X_Py_Dealloc(m, p0)
	a = m.M
py:
	p2 = Fn8882(m, kl, p1)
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
	avm = *(*int32)(unsafe.Add(a, uint32(kl)))
	if 1073741823 < avm {
		goto pz
	}
	avn = avm + -1
	*(*int32)(unsafe.Add(a, uint32(kl))) = avn
	if avn != 0 {
		goto pz
	}
	m.Env.X_Py_Dealloc(m, kl)
	a = m.M
pz:
	avo = *(*int32)(unsafe.Add(a, uint32(p1)))
	if 1073741823 < avo {
		goto pA
	}
	avp = avo + -1
	*(*int32)(unsafe.Add(a, uint32(p1))) = avp
	if avp != 0 {
		goto pA
	}
	m.Env.X_Py_Dealloc(m, p1)
	a = m.M
pA:
	avq = 0
	avr = m.G1
	bAB = *(*int32)(unsafe.Add(a, uint32(avr)+uint32(_consts[1])))
	bAC = *(*int32)(unsafe.Add(a, uint32(avr)+uint32(_consts[485])))
	bAD = m.Env.PyDict_SetItem(m, bAB, bAC, p2)
	a = m.M
	if !(avq <= bAD) {
		Hf = 0
		Dk = Hf
		Dl = Z
		Dm = Hf
		Dn = 2243
		Do = p2
		Dp = Hf
		Dq = avq
		goto bw
	}
	avs = *(*int32)(unsafe.Add(a, uint32(p2)))
	if 1073741823 < avs {
		goto at
	}
	avt = avs + -1
	*(*int32)(unsafe.Add(a, uint32(p2))) = avt
	if avt == 0 {
		awo = p2
		goto pt
	}
	goto at
Cd:
	avv = m.G1
	bAH = *(*int32)(unsafe.Add(a, uint32(avv)+uint32(_consts[192])))
	bAI = *(*int32)(unsafe.Add(a, uint32(avv)+uint32(_consts[193])))
	bAJ = m.Env.PyDict_SetItem(m, dN, bAH, bAI)
	a = m.M
	if bAJ < 0 {
		goto a9
	}
	avw = m.G1
	bAK = *(*int32)(unsafe.Add(a, uint32(avw)+uint32(_consts[194])))
	bAL = *(*int32)(unsafe.Add(a, uint32(avw)+uint32(_consts[74])))
	bAM = m.Env.PyDict_SetItem(m, dN, bAK, bAL)
	a = m.M
	if bAM < 0 {
		goto a9
	}
	avx = m.G1
	bAN = *(*int32)(unsafe.Add(a, uint32(avx)+uint32(_consts[96])))
	bAO = *(*int32)(unsafe.Add(a, uint32(avx)+uint32(_consts[195])))
	bAP = m.Env.PyDict_SetItem(m, dN, bAN, bAO)
	a = m.M
	if bAP < 0 {
		goto a9
	}
	v9 = m.G1
	bAQ = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[486])))
	avy = 0
	bAR = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[91])))
	bAS = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[1])))
	bAT = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[487])))
	hQ = Fn8880(m, v9+862464, 2, bAQ, avy, bAR, bAS, bAT)
	a = m.M
	if hQ == avy {
		goto a9
	}
	bAU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hQ)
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
	km = Fn8883(m, hQ)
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
	avz = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < avz {
		goto pB
	}
	avA = avz + -1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = avA
	if avA != 0 {
		goto pB
	}
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
pB:
	bAV = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	bAW = m.G9
	bAX = m.G1
	avB = *(*int32)(unsafe.Add(a, uint32(bAX)+uint32(_consts[198])))
	if bAV != bAW {
		goto Ce
	}
	bAY = m.Env.PyDict_SetItem(m, a9, avB, km)
	a = m.M
	avC = bAY
Cf:
	avD = 0
	if avD <= avC {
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
	k = avD
	l = wc
	goto a
Ce:
	bAZ = m.Env.PyObject_SetItem(m, a9, avB, km)
	a = m.M
	avC = bAZ
	goto Cf
Cg:
	avE = *(*int32)(unsafe.Add(a, uint32(km)))
	if 1073741823 < avE {
		goto pC
	}
	avF = avE + -1
	*(*int32)(unsafe.Add(a, uint32(km))) = avF
	if avF != 0 {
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
	avN = 2262
	avO = 0
Ci:
	avP = 0
	dc = avP
	dd = Z
	de = avP
	df = avN
	dg = a9
	dh = avO
	goto y
Cj:
	bBg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kn)
	a = m.M
	avQ = m.G1
	bBh = *(*int32)(unsafe.Add(a, uint32(avQ)+uint32(_consts[1])))
	bBi = *(*int32)(unsafe.Add(a, uint32(avQ)+uint32(_consts[483])))
	bBj = m.Env.PyDict_SetItem(m, bBh, bBi, kn)
	a = m.M
	if 0 <= bBj {
		goto Ck
	}
	wf = 0
	p = wf
	n = b
	w = Z
	q = wf
	x = Hg
	r = a9
	s = wf
	t = wf
	u = wf
	v = kn
	goto b
Ch:
	avG = m.G1
	bA0 = *(*int32)(unsafe.Add(a, uint32(avG)+uint32(_consts[96])))
	bA1 = *(*int32)(unsafe.Add(a, uint32(avG)+uint32(_consts[123])))
	bA2 = m.Env.PyDict_SetItem(m, hR, bA0, bA1)
	a = m.M
	if bA2 < 0 {
		goto gA
	}
	wd = m.G1
	Hi = 0
	bA3 = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[488])))
	bA4 = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[91])))
	bA5 = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[1])))
	bA6 = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[489])))
	ft = Fn8880(m, wd+862480, Hi, bA3, Hi, bA4, bA5, bA6)
	a = m.M
	if ft == Hi {
		goto gA
	}
	bA7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ft)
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
	bA8 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	bA9 = m.G9
	bBa = m.G1
	avH = *(*int32)(unsafe.Add(a, uint32(bBa)+uint32(_consts[212])))
	if bA8 != bA9 {
		goto Cl
	}
	bBb = m.Env.PyDict_SetItem(m, a9, avH, ft)
	a = m.M
	avI = bBb
Cm:
	avJ = 0
	if avJ <= avI {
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
	u = avJ
	v = ft
	goto b
Cl:
	bBc = m.Env.PyObject_SetItem(m, a9, avH, ft)
	a = m.M
	avI = bBc
	goto Cm
Cn:
	avK = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < avK {
		goto pD
	}
	avL = avK + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = avL
	if avL != 0 {
		goto pD
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
pD:
	avM = m.G1
	bBd = *(*int32)(unsafe.Add(a, uint32(avM)+uint32(_consts[4])))
	bBe = *(*int32)(unsafe.Add(a, uint32(avM)+uint32(_consts[483])))
	bBf = m.G8
	kn = Fn8881(m, bBf, bBe, bBd, a9)
	a = m.M
	if kn != 0 {
		goto Cj
	}
	avN = Hg
	avO = 0
	goto Ci
Ck:
	avR = *(*int32)(unsafe.Add(a, uint32(kn)))
	if 1073741823 < avR {
		goto pE
	}
	avS = avR + -1
	*(*int32)(unsafe.Add(a, uint32(kn))) = avS
	if avS != 0 {
		goto pE
	}
	m.Env.X_Py_Dealloc(m, kn)
	a = m.M
pE:
	avT = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < avT {
		goto pF
	}
	avU = avT + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = avU
	if avU != 0 {
		goto pF
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
pF:
	avV = 0
	AI = m.G1
	bBk = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[4])))
	avW = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[485])))
	bBl = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[91])))
	bBm = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[490])))
	ba = Fn8879(m, avV, bBk, avW, avW, bBl, bBm)
	a = m.M
	if ba == avV {
		ce = Z
		cf = 2265
		goto q
	}
	avX = 2268
	dO = m.Env.PyDict_New(m)
	a = m.M
	if dO == 0 {
		avY = 0
		gf = avY
		gg = Z
		gh = avY
		gi = avX
		gj = ba
		goto L
	}
	avZ = m.G1
	bBn = *(*int32)(unsafe.Add(a, uint32(avZ)+uint32(_consts[192])))
	bBo = *(*int32)(unsafe.Add(a, uint32(avZ)+uint32(_consts[193])))
	bBp = m.Env.PyDict_SetItem(m, dO, bBn, bBo)
	a = m.M
	if bBp < 0 {
		goto ba
	}
	av0 = m.G1
	bBq = *(*int32)(unsafe.Add(a, uint32(av0)+uint32(_consts[194])))
	bBr = *(*int32)(unsafe.Add(a, uint32(av0)+uint32(_consts[74])))
	bBs = m.Env.PyDict_SetItem(m, dO, bBq, bBr)
	a = m.M
	if bBs < 0 {
		goto ba
	}
	av1 = m.G1
	bBt = *(*int32)(unsafe.Add(a, uint32(av1)+uint32(_consts[96])))
	bBu = *(*int32)(unsafe.Add(a, uint32(av1)+uint32(_consts[195])))
	bBv = m.Env.PyDict_SetItem(m, dO, bBt, bBu)
	a = m.M
	if bBv < 0 {
		goto ba
	}
	wg = m.G1
	bBw = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[491])))
	av2 = 0
	bBx = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[91])))
	bBy = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[1])))
	bBz = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[492])))
	hS = Fn8880(m, wg+862496, 2, bBw, av2, bBx, bBy, bBz)
	a = m.M
	if hS == av2 {
		goto ba
	}
	bBA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hS)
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
	ko = Fn8883(m, hS)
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
	av3 = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < av3 {
		goto pG
	}
	av4 = av3 + -1
	*(*int32)(unsafe.Add(a, uint32(hS))) = av4
	if av4 != 0 {
		goto pG
	}
	m.Env.X_Py_Dealloc(m, hS)
	a = m.M
pG:
	bBB = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	bBC = m.G9
	bBD = m.G1
	av5 = *(*int32)(unsafe.Add(a, uint32(bBD)+uint32(_consts[198])))
	if bBB != bBC {
		goto Co
	}
	bBE = m.Env.PyDict_SetItem(m, ba, av5, ko)
	a = m.M
	av6 = bBE
Cp:
	av7 = 0
	if av7 <= av6 {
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
	u = av7
	v = ko
	goto b
Co:
	bBF = m.Env.PyObject_SetItem(m, ba, av5, ko)
	a = m.M
	av6 = bBF
	goto Cp
Cq:
	av8 = *(*int32)(unsafe.Add(a, uint32(ko)))
	if 1073741823 < av8 {
		goto pH
	}
	av9 = av8 + -1
	*(*int32)(unsafe.Add(a, uint32(ko))) = av9
	if av9 != 0 {
		goto pH
	}
	m.Env.X_Py_Dealloc(m, ko)
	a = m.M
pH:
	awa = 2281
	hT = m.Env.PyDict_New(m)
	a = m.M
	if hT == 0 {
		aOj = awa
		aOk = 0
		goto gB
	}
	awb = m.G1
	bBG = *(*int32)(unsafe.Add(a, uint32(awb)+uint32(_consts[96])))
	bBH = *(*int32)(unsafe.Add(a, uint32(awb)+uint32(_consts[123])))
	bBI = m.Env.PyDict_SetItem(m, hT, bBG, bBH)
	a = m.M
	if bBI < 0 {
		goto gC
	}
	wi = m.G1
	Hj = 0
	bBJ = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[493])))
	bBK = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[91])))
	bBL = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[1])))
	bBM = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[494])))
	fu = Fn8880(m, wi+862512, Hj, bBJ, Hj, bBK, bBL, bBM)
	a = m.M
	if fu == Hj {
		goto gC
	}
	bBN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fu)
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
	bBO = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	bBP = m.G9
	bBQ = m.G1
	awc = *(*int32)(unsafe.Add(a, uint32(bBQ)+uint32(_consts[212])))
	if bBO != bBP {
		goto Cr
	}
	bBR = m.Env.PyDict_SetItem(m, ba, awc, fu)
	a = m.M
	awd = bBR
Cs:
	awe = 0
	if awe <= awd {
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
	k = awe
	l = wk
	goto a
Cr:
	bBS = m.Env.PyObject_SetItem(m, ba, awc, fu)
	a = m.M
	awd = bBS
	goto Cs
Ct:
	awf = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < awf {
		goto pI
	}
	awg = awf + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = awg
	if awg != 0 {
		goto pI
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
pI:
	awh = m.G1
	bBT = *(*int32)(unsafe.Add(a, uint32(awh)+uint32(_consts[4])))
	bBU = *(*int32)(unsafe.Add(a, uint32(awh)+uint32(_consts[485])))
	bBV = m.G8
	kp = Fn8881(m, bBV, bBU, bBT, ba)
	a = m.M
	if kp == 0 {
		aOj = 2265
		aOk = 0
		goto gB
	}
	bBW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kp)
	a = m.M
	awi = 0
	awj = m.G1
	bBX = *(*int32)(unsafe.Add(a, uint32(awj)+uint32(_consts[1])))
	bBY = *(*int32)(unsafe.Add(a, uint32(awj)+uint32(_consts[485])))
	bBZ = m.Env.PyDict_SetItem(m, bBX, bBY, kp)
	a = m.M
	if !(awi <= bBZ) {
		wl = 0
		c = kp
		d = b
		e = wl
		f = wl
		g = 2265
		h = wl
		i = ba
		j = wl
		k = awi
		l = wl
		goto a
	}
	awk = *(*int32)(unsafe.Add(a, uint32(kp)))
	if 1073741823 < awk {
		goto pJ
	}
	awl = awk + -1
	*(*int32)(unsafe.Add(a, uint32(kp))) = awl
	if awl != 0 {
		goto pJ
	}
	m.Env.X_Py_Dealloc(m, kp)
	a = m.M
pJ:
	awm = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < awm {
		goto at
	}
	awn = awm + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = awn
	if awn != 0 {
		goto at
	}
	awo = ba
	goto pt
Cc:
	awE = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < awE {
		goto pK
	}
	awF = awE + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = awF
	if awF != 0 {
		goto pK
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
pK:
	wo = 0
	awG = 2314
	bCK = m.G1
	bCL = *(*int32)(unsafe.Add(a, uint32(bCK)+uint32(_consts[40])))
	dP = Fn8875(m, bCL)
	a = m.M
	if dP == wo {
		a5 = Z
		a6 = awG
		a7 = wo
		goto j
	}
	bCM = m.G22
	if dP == bCM {
		goto pL
	}
	bCN = m.G21
	if dP == bCN {
		goto pL
	}
	bCO = m.G5
	if dP != bCO {
		goto Cu
	}
pL:
	bCP = m.G22
	awI = base.B2i32(dP == bCP)
Cv:
	awJ = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < awJ {
		goto pM
	}
	awK = awJ + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = awK
	if awK != 0 {
		goto pM
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
pM:
	if awI == 0 {
		goto Cw
	}
	awL = 2315
	bCQ = m.G1
	bCR = *(*int32)(unsafe.Add(a, uint32(bCQ)+uint32(_consts[41])))
	hU = Fn8875(m, bCR)
	a = m.M
	if hU == 0 {
		a5 = Z
		a6 = awL
		a7 = wo
		goto j
	}
	bCS = m.G1
	bCT = *(*int32)(unsafe.Add(a, uint32(bCS)+uint32(_consts[26])))
	p6 = Fn8875(m, bCT)
	a = m.M
	if p6 != 0 {
		goto Cx
	}
	wp = 0
	p = wp
	n = b
	w = Z
	q = wp
	x = awL
	r = wp
	s = wp
	t = wp
	u = wo
	v = hU
	goto b
Cu:
	awH = m.Env.PyObject_IsTrue(m, dP)
	a = m.M
	if 0 <= awH {
		awI = awH
		goto Cv
	}
	p5 = 0
	p = p5
	n = b
	w = Z
	q = p5
	x = awG
	r = p5
	s = p5
	t = p5
	u = p5
	v = dP
	goto b
au:
	bF4 = m.G1
	bF5 = *(*int32)(unsafe.Add(a, uint32(bF4)+uint32(_consts[60])))
	qw = Fn8875(m, bF5)
	a = m.M
	if qw != 0 {
		goto Cy
	}
	a5 = Z
	a6 = 2402
	a7 = wo
	goto j
pN:
	m.Env.X_Py_Dealloc(m, ayZ)
	a = m.M
	goto au
Cw:
	axt = 0
	AK = m.G1
	bDm = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[4])))
	axu = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[495])))
	bDn = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[91])))
	bDo = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[496])))
	bQ = Fn8879(m, axt, bDm, axu, axu, bDn, bDo)
	a = m.M
	if bQ != 0 {
		goto Cz
	}
	cp = Z
	cq = 2322
	cr = axt
	goto t
Cx:
	bCU = m.G47
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bCU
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
	awM = *(*int32)(unsafe.Add(a, uint32(p6)))
	if 1073741823 < awM {
		goto pO
	}
	awN = awM + -1
	*(*int32)(unsafe.Add(a, uint32(p6))) = awN
	if awN != 0 {
		goto pO
	}
	m.Env.X_Py_Dealloc(m, p6)
	a = m.M
pO:
	p9 = Fn8882(m, hU, p7)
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
	awO = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < awO {
		goto pP
	}
	awP = awO + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = awP
	if awP != 0 {
		goto pP
	}
	m.Env.X_Py_Dealloc(m, hU)
	a = m.M
pP:
	awQ = *(*int32)(unsafe.Add(a, uint32(p7)))
	if 1073741823 < awQ {
		goto pQ
	}
	awR = awQ + -1
	*(*int32)(unsafe.Add(a, uint32(p7))) = awR
	if awR != 0 {
		goto pQ
	}
	m.Env.X_Py_Dealloc(m, p7)
	a = m.M
pQ:
	awS = 0
	awT = m.G1
	bCV = *(*int32)(unsafe.Add(a, uint32(awT)+uint32(_consts[1])))
	bCW = *(*int32)(unsafe.Add(a, uint32(awT)+uint32(_consts[495])))
	bCX = m.Env.PyDict_SetItem(m, bCV, bCW, p9)
	a = m.M
	if !(awS <= bCX) {
		qa = 0
		c = p9
		d = b
		e = qa
		f = qa
		g = 2315
		h = qa
		i = qa
		j = qa
		k = awS
		l = qa
		goto a
	}
	awU = *(*int32)(unsafe.Add(a, uint32(p9)))
	if 1073741823 < awU {
		goto pR
	}
	awV = awU + -1
	*(*int32)(unsafe.Add(a, uint32(p9))) = awV
	if awV != 0 {
		goto pR
	}
	m.Env.X_Py_Dealloc(m, p9)
	a = m.M
pR:
	bCY = m.G1
	bCZ = *(*int32)(unsafe.Add(a, uint32(bCY)+uint32(_consts[41])))
	kq = Fn8875(m, bCZ)
	a = m.M
	if kq == 0 {
		cp = Z
		cq = 2316
		cr = 0
		goto t
	}
	bC0 = m.G1
	bC1 = *(*int32)(unsafe.Add(a, uint32(bC0)+uint32(_consts[26])))
	qb = Fn8875(m, bC1)
	a = m.M
	if qb == 0 {
		qc = 0
		aOc = qc
		aOd = qc
		aOe = qc
		aOf = qc
		aOg = qc
		aOh = qc
		goto gD
	}
	bC2 = m.G47
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bC2
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qb
	qd = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if qd == 0 {
		wr = 0
		aOc = wr
		aOd = wr
		aOe = wr
		aOf = qb
		aOg = wr
		aOh = wr
		goto gD
	}
	awW = *(*int32)(unsafe.Add(a, uint32(qb)))
	if 1073741823 < awW {
		goto pS
	}
	awX = awW + -1
	*(*int32)(unsafe.Add(a, uint32(qb))) = awX
	if awX != 0 {
		goto pS
	}
	m.Env.X_Py_Dealloc(m, qb)
	a = m.M
pS:
	qe = Fn8882(m, kq, qd)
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
	awY = *(*int32)(unsafe.Add(a, uint32(kq)))
	if 1073741823 < awY {
		goto pT
	}
	awZ = awY + -1
	*(*int32)(unsafe.Add(a, uint32(kq))) = awZ
	if awZ != 0 {
		goto pT
	}
	m.Env.X_Py_Dealloc(m, kq)
	a = m.M
pT:
	aw0 = *(*int32)(unsafe.Add(a, uint32(qd)))
	if 1073741823 < aw0 {
		goto pU
	}
	aw1 = aw0 + -1
	*(*int32)(unsafe.Add(a, uint32(qd))) = aw1
	if aw1 != 0 {
		goto pU
	}
	m.Env.X_Py_Dealloc(m, qd)
	a = m.M
pU:
	aw2 = 0
	aw3 = m.G1
	bC3 = *(*int32)(unsafe.Add(a, uint32(aw3)+uint32(_consts[1])))
	bC4 = *(*int32)(unsafe.Add(a, uint32(aw3)+uint32(_consts[497])))
	bC5 = m.Env.PyDict_SetItem(m, bC3, bC4, qe)
	a = m.M
	if !(aw2 <= bC5) {
		aw4 = 0
		dc = aw4
		dd = Z
		de = aw4
		df = 2316
		dg = qe
		dh = aw2
		goto y
	}
	aw5 = *(*int32)(unsafe.Add(a, uint32(qe)))
	if 1073741823 < aw5 {
		goto pV
	}
	aw6 = aw5 + -1
	*(*int32)(unsafe.Add(a, uint32(qe))) = aw6
	if aw6 != 0 {
		goto pV
	}
	m.Env.X_Py_Dealloc(m, qe)
	a = m.M
pV:
	Hl = 2317
	bC6 = m.G1
	bC7 = *(*int32)(unsafe.Add(a, uint32(bC6)+uint32(_consts[41])))
	hV = Fn8875(m, bC7)
	a = m.M
	if hV == 0 {
		ce = Z
		cf = Hl
		goto q
	}
	bC8 = m.G1
	bC9 = *(*int32)(unsafe.Add(a, uint32(bC8)+uint32(_consts[26])))
	qg = Fn8875(m, bC9)
	a = m.M
	if qg == 0 {
		aw7 = 0
		gf = aw7
		gg = Z
		gh = aw7
		gi = Hl
		gj = hV
		goto L
	}
	bDa = m.G47
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bDa
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qg
	qh = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if qh == 0 {
		ws = 0
		p = ws
		n = b
		w = Z
		q = ws
		x = Hl
		r = hV
		s = ws
		t = ws
		u = ws
		v = qg
		goto b
	}
	aw8 = *(*int32)(unsafe.Add(a, uint32(qg)))
	if 1073741823 < aw8 {
		goto pW
	}
	aw9 = aw8 + -1
	*(*int32)(unsafe.Add(a, uint32(qg))) = aw9
	if aw9 != 0 {
		goto pW
	}
	m.Env.X_Py_Dealloc(m, qg)
	a = m.M
pW:
	qi = Fn8882(m, hV, qh)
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
	axa = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < axa {
		goto pX
	}
	axb = axa + -1
	*(*int32)(unsafe.Add(a, uint32(hV))) = axb
	if axb != 0 {
		goto pX
	}
	m.Env.X_Py_Dealloc(m, hV)
	a = m.M
pX:
	axc = *(*int32)(unsafe.Add(a, uint32(qh)))
	if 1073741823 < axc {
		goto pY
	}
	axd = axc + -1
	*(*int32)(unsafe.Add(a, uint32(qh))) = axd
	if axd != 0 {
		goto pY
	}
	m.Env.X_Py_Dealloc(m, qh)
	a = m.M
pY:
	axe = 0
	axf = m.G1
	bDb = *(*int32)(unsafe.Add(a, uint32(axf)+uint32(_consts[1])))
	bDc = *(*int32)(unsafe.Add(a, uint32(axf)+uint32(_consts[498])))
	bDd = m.Env.PyDict_SetItem(m, bDb, bDc, qi)
	a = m.M
	if !(axe <= bDd) {
		wt = 0
		p = wt
		n = b
		w = Z
		q = wt
		x = 2317
		r = wt
		s = wt
		t = axe
		u = wt
		v = qi
		goto b
	}
	axg = *(*int32)(unsafe.Add(a, uint32(qi)))
	if 1073741823 < axg {
		goto pZ
	}
	axh = axg + -1
	*(*int32)(unsafe.Add(a, uint32(qi))) = axh
	if axh != 0 {
		goto pZ
	}
	m.Env.X_Py_Dealloc(m, qi)
	a = m.M
pZ:
	axi = 2318
	bDe = m.G1
	bDf = *(*int32)(unsafe.Add(a, uint32(bDe)+uint32(_consts[41])))
	hW = Fn8875(m, bDf)
	a = m.M
	if hW == 0 {
		aM = Z
		aN = axi
		goto g
	}
	bDg = m.G1
	bDh = *(*int32)(unsafe.Add(a, uint32(bDg)+uint32(_consts[26])))
	qk = Fn8875(m, bDh)
	a = m.M
	if qk == 0 {
		ql = 0
		p = ql
		n = b
		w = Z
		q = ql
		x = axi
		r = ql
		s = ql
		t = ql
		u = ql
		v = hW
		goto b
	}
	bDi = m.G47
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bDi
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
	axj = *(*int32)(unsafe.Add(a, uint32(qk)))
	if 1073741823 < axj {
		goto p0
	}
	axk = axj + -1
	*(*int32)(unsafe.Add(a, uint32(qk))) = axk
	if axk != 0 {
		goto p0
	}
	m.Env.X_Py_Dealloc(m, qk)
	a = m.M
p0:
	qo = Fn8882(m, hW, qm)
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
	axl = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < axl {
		goto p1
	}
	axm = axl + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = axm
	if axm != 0 {
		goto p1
	}
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
p1:
	axn = *(*int32)(unsafe.Add(a, uint32(qm)))
	if 1073741823 < axn {
		goto p2
	}
	axo = axn + -1
	*(*int32)(unsafe.Add(a, uint32(qm))) = axo
	if axo != 0 {
		goto p2
	}
	m.Env.X_Py_Dealloc(m, qm)
	a = m.M
p2:
	axp = 0
	axq = m.G1
	bDj = *(*int32)(unsafe.Add(a, uint32(axq)+uint32(_consts[1])))
	bDk = *(*int32)(unsafe.Add(a, uint32(axq)+uint32(_consts[499])))
	bDl = m.Env.PyDict_SetItem(m, bDj, bDk, qo)
	a = m.M
	if !(axp <= bDl) {
		qp = 0
		c = qo
		d = b
		e = qp
		f = qp
		g = 2318
		h = qp
		i = qp
		j = qp
		k = axp
		l = qp
		goto a
	}
	axr = *(*int32)(unsafe.Add(a, uint32(qo)))
	if 1073741823 < axr {
		goto au
	}
	axs = axr + -1
	*(*int32)(unsafe.Add(a, uint32(qo))) = axs
	if axs == 0 {
		ayZ = qo
		goto pN
	}
	goto au
Cz:
	dQ = m.Env.PyDict_New(m)
	a = m.M
	if dQ == 0 {
		AL = 0
		aN7 = AL
		aN8 = AL
		aN9 = AL
		aOa = AL
		goto gE
	}
	axv = m.G1
	bDp = *(*int32)(unsafe.Add(a, uint32(axv)+uint32(_consts[192])))
	bDq = *(*int32)(unsafe.Add(a, uint32(axv)+uint32(_consts[193])))
	bDr = m.Env.PyDict_SetItem(m, dQ, bDp, bDq)
	a = m.M
	if bDr < 0 {
		goto bb
	}
	axw = m.G1
	bDs = *(*int32)(unsafe.Add(a, uint32(axw)+uint32(_consts[194])))
	bDt = *(*int32)(unsafe.Add(a, uint32(axw)+uint32(_consts[74])))
	bDu = m.Env.PyDict_SetItem(m, dQ, bDs, bDt)
	a = m.M
	if bDu < 0 {
		goto bb
	}
	axx = m.G1
	bDv = *(*int32)(unsafe.Add(a, uint32(axx)+uint32(_consts[96])))
	bDw = *(*int32)(unsafe.Add(a, uint32(axx)+uint32(_consts[195])))
	bDx = m.Env.PyDict_SetItem(m, dQ, bDv, bDw)
	a = m.M
	if bDx < 0 {
		goto bb
	}
	wv = m.G1
	bDy = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[500])))
	axy = 0
	bDz = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[91])))
	bDA = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[1])))
	bDB = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[501])))
	hX = Fn8880(m, wv+862544, 2, bDy, axy, bDz, bDA, bDB)
	a = m.M
	if hX == axy {
		goto bb
	}
	bDC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hX)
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
	kr = Fn8883(m, hX)
	a = m.M
	if kr == 0 {
		Hm = 0
		aN7 = Hm
		aN8 = Hm
		aN9 = hX
		aOa = Hm
		goto gE
	}
	axz = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < axz {
		goto p3
	}
	axA = axz + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = axA
	if axA != 0 {
		goto p3
	}
	m.Env.X_Py_Dealloc(m, hX)
	a = m.M
p3:
	bDD = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	bDE = m.G9
	bDF = m.G1
	axB = *(*int32)(unsafe.Add(a, uint32(bDF)+uint32(_consts[198])))
	if bDD != bDE {
		goto CA
	}
	bDG = m.Env.PyDict_SetItem(m, bQ, axB, kr)
	a = m.M
	axC = bDG
CB:
	if 0 <= axC {
		goto CC
	}
	wx = 0
	Kb = wx
	Kc = wx
	Kd = wx
	Ke = kr
	Kf = wx
	Kg = wx
	goto co
CA:
	bDH = m.Env.PyObject_SetItem(m, bQ, axB, kr)
	a = m.M
	axC = bDH
	goto CB
CC:
	axD = *(*int32)(unsafe.Add(a, uint32(kr)))
	if 1073741823 < axD {
		goto p4
	}
	axE = axD + -1
	*(*int32)(unsafe.Add(a, uint32(kr))) = axE
	if axE != 0 {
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
	axF = m.G1
	bDI = *(*int32)(unsafe.Add(a, uint32(axF)+uint32(_consts[96])))
	bDJ = *(*int32)(unsafe.Add(a, uint32(axF)+uint32(_consts[123])))
	bDK = m.Env.PyDict_SetItem(m, hY, bDI, bDJ)
	a = m.M
	if bDK < 0 {
		goto gG
	}
	wy = m.G1
	Hn = 0
	bDL = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[502])))
	bDM = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[91])))
	bDN = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[1])))
	bDO = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[503])))
	fw = Fn8880(m, wy+862560, Hn, bDL, Hn, bDM, bDN, bDO)
	a = m.M
	if fw == Hn {
		goto gG
	}
	bDP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fw)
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
	bDQ = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	bDR = m.G9
	bDS = m.G1
	axG = *(*int32)(unsafe.Add(a, uint32(bDS)+uint32(_consts[212])))
	if bDQ != bDR {
		goto CD
	}
	bDT = m.Env.PyDict_SetItem(m, bQ, axG, fw)
	a = m.M
	axH = bDT
CE:
	if 0 <= axH {
		goto CF
	}
	wA = 0
	aN1 = wA
	aN2 = wA
	aN3 = fw
	aN4 = wA
	aN5 = wA
	aN6 = wA
	goto gF
CD:
	bDU = m.Env.PyObject_SetItem(m, bQ, axG, fw)
	a = m.M
	axH = bDU
	goto CE
CF:
	axI = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < axI {
		goto p5
	}
	axJ = axI + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = axJ
	if axJ != 0 {
		goto p5
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
p5:
	axK = m.G1
	bDV = *(*int32)(unsafe.Add(a, uint32(axK)+uint32(_consts[4])))
	bDW = *(*int32)(unsafe.Add(a, uint32(axK)+uint32(_consts[495])))
	bDX = m.G8
	kt = Fn8881(m, bDX, bDW, bDV, bQ)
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
	bDY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kt)
	a = m.M
	axL = m.G1
	bDZ = *(*int32)(unsafe.Add(a, uint32(axL)+uint32(_consts[1])))
	bD0 = *(*int32)(unsafe.Add(a, uint32(axL)+uint32(_consts[495])))
	bD1 = m.Env.PyDict_SetItem(m, bDZ, bD0, kt)
	a = m.M
	if !(0 <= bD1) {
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
	axM = *(*int32)(unsafe.Add(a, uint32(kt)))
	if 1073741823 < axM {
		goto p6
	}
	axN = axM + -1
	*(*int32)(unsafe.Add(a, uint32(kt))) = axN
	if axN != 0 {
		goto p6
	}
	m.Env.X_Py_Dealloc(m, kt)
	a = m.M
p6:
	axO = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < axO {
		goto p7
	}
	axP = axO + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = axP
	if axP != 0 {
		goto p7
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
p7:
	axQ = 0
	AM = m.G1
	bD2 = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[4])))
	axR = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[497])))
	bD3 = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[91])))
	bD4 = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[504])))
	bR = Fn8879(m, axQ, bD2, axR, axR, bD3, bD4)
	a = m.M
	if bR == 0 {
		cp = Z
		cq = 2341
		cr = axQ
		goto t
	}
	dR = m.Env.PyDict_New(m)
	a = m.M
	if dR == 0 {
		qr = 0
		J5 = qr
		J6 = qr
		J7 = qr
		J8 = qr
		J9 = qr
		Ka = qr
		goto cp
	}
	axS = m.G1
	bD5 = *(*int32)(unsafe.Add(a, uint32(axS)+uint32(_consts[192])))
	bD6 = *(*int32)(unsafe.Add(a, uint32(axS)+uint32(_consts[193])))
	bD7 = m.Env.PyDict_SetItem(m, dR, bD5, bD6)
	a = m.M
	if bD7 < 0 {
		goto bc
	}
	axT = m.G1
	bD8 = *(*int32)(unsafe.Add(a, uint32(axT)+uint32(_consts[194])))
	bD9 = *(*int32)(unsafe.Add(a, uint32(axT)+uint32(_consts[74])))
	bEa = m.Env.PyDict_SetItem(m, dR, bD8, bD9)
	a = m.M
	if bEa < 0 {
		goto bc
	}
	axU = m.G1
	bEb = *(*int32)(unsafe.Add(a, uint32(axU)+uint32(_consts[96])))
	bEc = *(*int32)(unsafe.Add(a, uint32(axU)+uint32(_consts[195])))
	bEd = m.Env.PyDict_SetItem(m, dR, bEb, bEc)
	a = m.M
	if bEd < 0 {
		goto bc
	}
	wB = m.G1
	bEe = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[505])))
	axV = 0
	bEf = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[91])))
	bEg = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[1])))
	bEh = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[506])))
	hZ = Fn8880(m, wB+862576, 2, bEe, axV, bEf, bEg, bEh)
	a = m.M
	if hZ == axV {
		goto bc
	}
	bEi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hZ)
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
	kv = Fn8883(m, hZ)
	a = m.M
	if kv == 0 {
		wD = 0
		J5 = wD
		J6 = wD
		J7 = wD
		J8 = hZ
		J9 = wD
		Ka = wD
		goto cp
	}
	axW = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < axW {
		goto p8
	}
	axX = axW + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = axX
	if axX != 0 {
		goto p8
	}
	m.Env.X_Py_Dealloc(m, hZ)
	a = m.M
p8:
	bEj = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	bEk = m.G9
	bEl = m.G1
	axY = *(*int32)(unsafe.Add(a, uint32(bEl)+uint32(_consts[198])))
	if bEj != bEk {
		goto CG
	}
	bEm = m.Env.PyDict_SetItem(m, bR, axY, kv)
	a = m.M
	axZ = bEm
CH:
	if 0 <= axZ {
		goto CI
	}
	ax0 = 0
	aNY = ax0
	aNZ = ax0
	aN0 = kv
	goto gH
CG:
	bEn = m.Env.PyObject_SetItem(m, bR, axY, kv)
	a = m.M
	axZ = bEn
	goto CH
CI:
	ax1 = *(*int32)(unsafe.Add(a, uint32(kv)))
	if 1073741823 < ax1 {
		goto p9
	}
	ax2 = ax1 + -1
	*(*int32)(unsafe.Add(a, uint32(kv))) = ax2
	if ax2 != 0 {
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
	ax3 = m.G1
	bEo = *(*int32)(unsafe.Add(a, uint32(ax3)+uint32(_consts[96])))
	bEp = *(*int32)(unsafe.Add(a, uint32(ax3)+uint32(_consts[123])))
	bEq = m.Env.PyDict_SetItem(m, h0, bEo, bEp)
	a = m.M
	if bEq < 0 {
		goto gJ
	}
	wE = m.G1
	Ho = 0
	bEr = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[507])))
	bEs = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[91])))
	bEt = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[1])))
	bEu = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[508])))
	fx = Fn8880(m, wE+862592, Ho, bEr, Ho, bEs, bEt, bEu)
	a = m.M
	if fx == Ho {
		goto gJ
	}
	bEv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fx)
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
	bEw = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	bEx = m.G9
	bEy = m.G1
	ax4 = *(*int32)(unsafe.Add(a, uint32(bEy)+uint32(_consts[212])))
	if bEw != bEx {
		goto CJ
	}
	bEz = m.Env.PyDict_SetItem(m, bR, ax4, fx)
	a = m.M
	ax5 = bEz
CK:
	if 0 <= ax5 {
		goto CL
	}
	wG = 0
	aNR = wG
	aNS = wG
	aNT = wG
	aNU = fx
	aNV = wG
	aNW = wG
	goto gI
CJ:
	bEA = m.Env.PyObject_SetItem(m, bR, ax4, fx)
	a = m.M
	ax5 = bEA
	goto CK
CL:
	ax6 = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < ax6 {
		goto qa
	}
	ax7 = ax6 + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = ax7
	if ax7 != 0 {
		goto qa
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
qa:
	ax8 = m.G1
	bEB = *(*int32)(unsafe.Add(a, uint32(ax8)+uint32(_consts[4])))
	bEC = *(*int32)(unsafe.Add(a, uint32(ax8)+uint32(_consts[497])))
	bED = m.G8
	kx = Fn8881(m, bED, bEC, bEB, bR)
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
	bEE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kx)
	a = m.M
	ax9 = m.G1
	bEF = *(*int32)(unsafe.Add(a, uint32(ax9)+uint32(_consts[1])))
	bEG = *(*int32)(unsafe.Add(a, uint32(ax9)+uint32(_consts[497])))
	bEH = m.Env.PyDict_SetItem(m, bEF, bEG, kx)
	a = m.M
	if !(0 <= bEH) {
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
	aya = *(*int32)(unsafe.Add(a, uint32(kx)))
	if 1073741823 < aya {
		goto qb
	}
	ayb = aya + -1
	*(*int32)(unsafe.Add(a, uint32(kx))) = ayb
	if ayb != 0 {
		goto qb
	}
	m.Env.X_Py_Dealloc(m, kx)
	a = m.M
qb:
	ayc = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ayc {
		goto qc
	}
	ayd = ayc + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = ayd
	if ayd != 0 {
		goto qc
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
qc:
	aye = 0
	AN = m.G1
	bEI = *(*int32)(unsafe.Add(a, uint32(AN)+uint32(_consts[4])))
	ayf = *(*int32)(unsafe.Add(a, uint32(AN)+uint32(_consts[498])))
	bEJ = *(*int32)(unsafe.Add(a, uint32(AN)+uint32(_consts[91])))
	bEK = *(*int32)(unsafe.Add(a, uint32(AN)+uint32(_consts[509])))
	bS = Fn8879(m, aye, bEI, ayf, ayf, bEJ, bEK)
	a = m.M
	if bS == 0 {
		cp = Z
		cq = 2360
		cr = aye
		goto t
	}
	dS = m.Env.PyDict_New(m)
	a = m.M
	if dS == 0 {
		AO = 0
		aNM = AO
		aNN = AO
		aNO = AO
		aNP = AO
		goto gK
	}
	ayg = m.G1
	bEL = *(*int32)(unsafe.Add(a, uint32(ayg)+uint32(_consts[192])))
	bEM = *(*int32)(unsafe.Add(a, uint32(ayg)+uint32(_consts[193])))
	bEN = m.Env.PyDict_SetItem(m, dS, bEL, bEM)
	a = m.M
	if bEN < 0 {
		goto bd
	}
	ayh = m.G1
	bEO = *(*int32)(unsafe.Add(a, uint32(ayh)+uint32(_consts[194])))
	bEP = *(*int32)(unsafe.Add(a, uint32(ayh)+uint32(_consts[74])))
	bEQ = m.Env.PyDict_SetItem(m, dS, bEO, bEP)
	a = m.M
	if bEQ < 0 {
		goto bd
	}
	ayi = m.G1
	bER = *(*int32)(unsafe.Add(a, uint32(ayi)+uint32(_consts[96])))
	bES = *(*int32)(unsafe.Add(a, uint32(ayi)+uint32(_consts[195])))
	bET = m.Env.PyDict_SetItem(m, dS, bER, bES)
	a = m.M
	if bET < 0 {
		goto bd
	}
	wH = m.G1
	bEU = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[510])))
	ayj = 0
	bEV = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[91])))
	bEW = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[1])))
	bEX = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[511])))
	h1 = Fn8880(m, wH+862608, 2, bEU, ayj, bEV, bEW, bEX)
	a = m.M
	if h1 == ayj {
		goto bd
	}
	bEY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h1)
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
	kz = Fn8883(m, h1)
	a = m.M
	if kz == 0 {
		Hp = 0
		aNM = Hp
		aNN = Hp
		aNO = h1
		aNP = Hp
		goto gK
	}
	ayk = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < ayk {
		goto qd
	}
	ayl = ayk + -1
	*(*int32)(unsafe.Add(a, uint32(h1))) = ayl
	if ayl != 0 {
		goto qd
	}
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
qd:
	bEZ = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	bE0 = m.G9
	bE1 = m.G1
	aym = *(*int32)(unsafe.Add(a, uint32(bE1)+uint32(_consts[198])))
	if bEZ != bE0 {
		goto CM
	}
	bE2 = m.Env.PyDict_SetItem(m, bS, aym, kz)
	a = m.M
	ayn = bE2
CN:
	if 0 <= ayn {
		goto CO
	}
	wJ = 0
	JY = wJ
	JZ = wJ
	J0 = wJ
	J1 = kz
	J2 = wJ
	J3 = wJ
	goto cq
CM:
	bE3 = m.Env.PyObject_SetItem(m, bS, aym, kz)
	a = m.M
	ayn = bE3
	goto CN
CO:
	ayo = *(*int32)(unsafe.Add(a, uint32(kz)))
	if 1073741823 < ayo {
		goto qe
	}
	ayp = ayo + -1
	*(*int32)(unsafe.Add(a, uint32(kz))) = ayp
	if ayp != 0 {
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
	ayq = m.G1
	bE4 = *(*int32)(unsafe.Add(a, uint32(ayq)+uint32(_consts[96])))
	bE5 = *(*int32)(unsafe.Add(a, uint32(ayq)+uint32(_consts[123])))
	bE6 = m.Env.PyDict_SetItem(m, h2, bE4, bE5)
	a = m.M
	if bE6 < 0 {
		goto gM
	}
	wK = m.G1
	Hq = 0
	bE7 = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[512])))
	bE8 = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[91])))
	bE9 = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[1])))
	bFa = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[513])))
	fy = Fn8880(m, wK+862624, Hq, bE7, Hq, bE8, bE9, bFa)
	a = m.M
	if fy == Hq {
		goto gM
	}
	bFb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fy)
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
	bFc = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	bFd = m.G9
	bFe = m.G1
	ayr = *(*int32)(unsafe.Add(a, uint32(bFe)+uint32(_consts[212])))
	if bFc != bFd {
		goto CP
	}
	bFf = m.Env.PyDict_SetItem(m, bS, ayr, fy)
	a = m.M
	ays = bFf
CQ:
	if 0 <= ays {
		goto CR
	}
	wM = 0
	aNG = wM
	aNH = wM
	aNI = fy
	aNJ = wM
	aNK = wM
	aNL = wM
	goto gL
CP:
	bFg = m.Env.PyObject_SetItem(m, bS, ayr, fy)
	a = m.M
	ays = bFg
	goto CQ
CR:
	ayt = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < ayt {
		goto qf
	}
	ayu = ayt + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = ayu
	if ayu != 0 {
		goto qf
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
qf:
	ayv = m.G1
	bFh = *(*int32)(unsafe.Add(a, uint32(ayv)+uint32(_consts[4])))
	bFi = *(*int32)(unsafe.Add(a, uint32(ayv)+uint32(_consts[498])))
	bFj = m.G8
	kB = Fn8881(m, bFj, bFi, bFh, bS)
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
	bFk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kB)
	a = m.M
	ayw = m.G1
	bFl = *(*int32)(unsafe.Add(a, uint32(ayw)+uint32(_consts[1])))
	bFm = *(*int32)(unsafe.Add(a, uint32(ayw)+uint32(_consts[498])))
	bFn = m.Env.PyDict_SetItem(m, bFl, bFm, kB)
	a = m.M
	if !(0 <= bFn) {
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
	ayx = *(*int32)(unsafe.Add(a, uint32(kB)))
	if 1073741823 < ayx {
		goto qg
	}
	ayy = ayx + -1
	*(*int32)(unsafe.Add(a, uint32(kB))) = ayy
	if ayy != 0 {
		goto qg
	}
	m.Env.X_Py_Dealloc(m, kB)
	a = m.M
qg:
	ayz = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ayz {
		goto qh
	}
	ayA = ayz + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = ayA
	if ayA != 0 {
		goto qh
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
qh:
	ayB = 0
	AP = m.G1
	bFo = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[4])))
	ayC = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[499])))
	bFp = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[91])))
	bFq = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[514])))
	bT = Fn8879(m, ayB, bFo, ayC, ayC, bFp, bFq)
	a = m.M
	if bT == 0 {
		cp = Z
		cq = 2379
		cr = ayB
		goto t
	}
	dT = m.Env.PyDict_New(m)
	a = m.M
	if dT == 0 {
		qu = 0
		JS = qu
		JT = qu
		JU = qu
		JV = qu
		JW = qu
		JX = qu
		goto cr
	}
	ayD = m.G1
	bFr = *(*int32)(unsafe.Add(a, uint32(ayD)+uint32(_consts[192])))
	bFs = *(*int32)(unsafe.Add(a, uint32(ayD)+uint32(_consts[193])))
	bFt = m.Env.PyDict_SetItem(m, dT, bFr, bFs)
	a = m.M
	if bFt < 0 {
		goto be
	}
	ayE = m.G1
	bFu = *(*int32)(unsafe.Add(a, uint32(ayE)+uint32(_consts[194])))
	bFv = *(*int32)(unsafe.Add(a, uint32(ayE)+uint32(_consts[74])))
	bFw = m.Env.PyDict_SetItem(m, dT, bFu, bFv)
	a = m.M
	if bFw < 0 {
		goto be
	}
	ayF = m.G1
	bFx = *(*int32)(unsafe.Add(a, uint32(ayF)+uint32(_consts[96])))
	bFy = *(*int32)(unsafe.Add(a, uint32(ayF)+uint32(_consts[195])))
	bFz = m.Env.PyDict_SetItem(m, dT, bFx, bFy)
	a = m.M
	if bFz < 0 {
		goto be
	}
	wN = m.G1
	bFA = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[515])))
	ayG = 0
	bFB = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[91])))
	bFC = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[1])))
	bFD = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[516])))
	h3 = Fn8880(m, wN+862640, 2, bFA, ayG, bFB, bFC, bFD)
	a = m.M
	if h3 == ayG {
		goto be
	}
	bFE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h3)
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
	kD = Fn8883(m, h3)
	a = m.M
	if kD == 0 {
		wP = 0
		JS = wP
		JT = wP
		JU = wP
		JV = h3
		JW = wP
		JX = wP
		goto cr
	}
	ayH = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < ayH {
		goto qi
	}
	ayI = ayH + -1
	*(*int32)(unsafe.Add(a, uint32(h3))) = ayI
	if ayI != 0 {
		goto qi
	}
	m.Env.X_Py_Dealloc(m, h3)
	a = m.M
qi:
	bFF = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	bFG = m.G9
	bFH = m.G1
	ayJ = *(*int32)(unsafe.Add(a, uint32(bFH)+uint32(_consts[198])))
	if bFF != bFG {
		goto CS
	}
	bFI = m.Env.PyDict_SetItem(m, bT, ayJ, kD)
	a = m.M
	ayK = bFI
CT:
	if 0 <= ayK {
		goto CU
	}
	ayL = 0
	aND = ayL
	aNE = ayL
	aNF = kD
	goto gN
CS:
	bFJ = m.Env.PyObject_SetItem(m, bT, ayJ, kD)
	a = m.M
	ayK = bFJ
	goto CT
CU:
	ayM = *(*int32)(unsafe.Add(a, uint32(kD)))
	if 1073741823 < ayM {
		goto qj
	}
	ayN = ayM + -1
	*(*int32)(unsafe.Add(a, uint32(kD))) = ayN
	if ayN != 0 {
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
	ayO = m.G1
	bFK = *(*int32)(unsafe.Add(a, uint32(ayO)+uint32(_consts[96])))
	bFL = *(*int32)(unsafe.Add(a, uint32(ayO)+uint32(_consts[123])))
	bFM = m.Env.PyDict_SetItem(m, h4, bFK, bFL)
	a = m.M
	if bFM < 0 {
		goto gP
	}
	wQ = m.G1
	Hr = 0
	bFN = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[517])))
	bFO = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[91])))
	bFP = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[1])))
	bFQ = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[518])))
	fz = Fn8880(m, wQ+862656, Hr, bFN, Hr, bFO, bFP, bFQ)
	a = m.M
	if fz == Hr {
		goto gP
	}
	bFR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fz)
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
	bFS = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	bFT = m.G9
	bFU = m.G1
	ayP = *(*int32)(unsafe.Add(a, uint32(bFU)+uint32(_consts[212])))
	if bFS != bFT {
		goto CV
	}
	bFV = m.Env.PyDict_SetItem(m, bT, ayP, fz)
	a = m.M
	ayQ = bFV
CW:
	if 0 <= ayQ {
		goto CX
	}
	wS = 0
	aNw = wS
	aNx = wS
	aNy = wS
	aNz = fz
	aNA = wS
	aNB = wS
	goto gO
CV:
	bFW = m.Env.PyObject_SetItem(m, bT, ayP, fz)
	a = m.M
	ayQ = bFW
	goto CW
CX:
	ayR = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < ayR {
		goto qk
	}
	ayS = ayR + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = ayS
	if ayS != 0 {
		goto qk
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
qk:
	ayT = m.G1
	bFX = *(*int32)(unsafe.Add(a, uint32(ayT)+uint32(_consts[4])))
	bFY = *(*int32)(unsafe.Add(a, uint32(ayT)+uint32(_consts[499])))
	bFZ = m.G8
	kF = Fn8881(m, bFZ, bFY, bFX, bT)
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
	bF0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kF)
	a = m.M
	ayU = m.G1
	bF1 = *(*int32)(unsafe.Add(a, uint32(ayU)+uint32(_consts[1])))
	bF2 = *(*int32)(unsafe.Add(a, uint32(ayU)+uint32(_consts[499])))
	bF3 = m.Env.PyDict_SetItem(m, bF1, bF2, kF)
	a = m.M
	if !(0 <= bF3) {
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
	ayV = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < ayV {
		goto ql
	}
	ayW = ayV + -1
	*(*int32)(unsafe.Add(a, uint32(kF))) = ayW
	if ayW != 0 {
		goto ql
	}
	m.Env.X_Py_Dealloc(m, kF)
	a = m.M
ql:
	ayX = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ayX {
		goto au
	}
	ayY = ayX + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = ayY
	if ayY != 0 {
		goto au
	}
	ayZ = bT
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
	ay0 = *(*int32)(unsafe.Add(a, uint32(qw)))
	if 1073741823 < ay0 {
		goto qm
	}
	ay1 = ay0 + -1
	*(*int32)(unsafe.Add(a, uint32(qw))) = ay1
	if ay1 != 0 {
		goto qm
	}
	m.Env.X_Py_Dealloc(m, qw)
	a = m.M
qm:
	ay2 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ay2 {
		goto CY
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ay2 + 1
CY:
	bw = Fn8877(m, bv)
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
	ay3 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ay3 {
		goto qn
	}
	ay4 = ay3 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ay4
	if ay4 != 0 {
		goto qn
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
qn:
	ay5 = 1
	ca = Fn8878(m, bw)
	a = m.M
	if ca == 0 {
		wT = 0
		p = wT
		n = b
		w = ay5
		q = wT
		x = 2402
		r = bv
		s = wT
		t = wT
		u = wT
		v = bw
		goto b
	}
	Hs = m.G1
	ay6 = *(*int32)(unsafe.Add(a, uint32(Hs)+uint32(_consts[519])))
	bF6 = *(*int32)(unsafe.Add(a, uint32(Hs)+uint32(_consts[91])))
	bF7 = *(*int32)(unsafe.Add(a, uint32(Hs)+uint32(_consts[520])))
	aC = Fn8879(m, ca, bw, ay6, ay6, bF6, bF7)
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
	bF8 = m.G1
	bF9 = m.Env.PyDict_SetItemString(m, aC, bF8+95045, bv)
	a = m.M
	if !(0 <= bF9) {
		Ht = 0
		BH = Ht
		BI = aC
		BJ = bv
		BK = Ht
		BL = Ht
		goto bf
	}
CZ:
	ay7 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ay7 {
		goto qo
	}
	ay8 = ay7 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ay8
	if ay8 != 0 {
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
	azi = AR
	azj = AR
	azk = AR
	azl = AR
C1:
	c = ca
	d = b
	e = azi
	f = aC
	g = 2405
	h = bw
	i = azj
	j = 0
	k = azk
	l = azl
	goto a
C2:
	azm = *(*int32)(unsafe.Add(a, uint32(kI)))
	if 1073741823 < azm {
		goto qp
	}
	azn = azm + -1
	*(*int32)(unsafe.Add(a, uint32(kI))) = azn
	if azn != 0 {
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
	azx = AS
	azy = AS
	azz = AS
	azA = AS
C4:
	c = ca
	d = b
	e = azx
	f = aC
	g = 2417
	h = bw
	i = azy
	j = 0
	k = azz
	l = azA
	goto a
C0:
	ay9 = m.G1
	bGa = *(*int32)(unsafe.Add(a, uint32(ay9)+uint32(_consts[521])))
	bGb = *(*int32)(unsafe.Add(a, uint32(ay9)+uint32(_consts[369])))
	bGc = m.Env.PyDict_SetItem(m, fA, bGa, bGb)
	a = m.M
	if bGc < 0 {
		goto cs
	}
	aza = m.G1
	bGd = *(*int32)(unsafe.Add(a, uint32(aza)+uint32(_consts[96])))
	bGe = *(*int32)(unsafe.Add(a, uint32(aza)+uint32(_consts[369])))
	bGf = m.Env.PyDict_SetItem(m, fA, bGd, bGe)
	a = m.M
	if bGf < 0 {
		goto cs
	}
	wU = m.G1
	bGg = *(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[522])))
	azb = 0
	bGh = *(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[91])))
	bGi = *(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[1])))
	bGj = *(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[523])))
	h5 = Fn8880(m, wU+862672, 2, bGg, azb, bGh, bGi, bGj)
	a = m.M
	if h5 == azb {
		goto cs
	}
	bGk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h5)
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
	kI = Fn8883(m, h5)
	a = m.M
	if kI == 0 {
		JO = 0
		JP = h5
		JQ = 2405
		goto ct
	}
	azc = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < azc {
		goto qq
	}
	azd = azc + -1
	*(*int32)(unsafe.Add(a, uint32(h5))) = azd
	if azd != 0 {
		goto qq
	}
	m.Env.X_Py_Dealloc(m, h5)
	a = m.M
qq:
	bGl = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	bGm = m.G9
	bGn = m.G1
	aze = *(*int32)(unsafe.Add(a, uint32(bGn)+uint32(_consts[524])))
	if bGl != bGm {
		goto C5
	}
	bGo = m.Env.PyDict_SetItem(m, aC, aze, kI)
	a = m.M
	azf = bGo
C6:
	azg = 0
	if azg <= azf {
		goto C2
	}
	azh = 0
	azi = azh
	azj = kI
	azk = azg
	azl = azh
	goto C1
C5:
	bGp = m.Env.PyObject_SetItem(m, aC, aze, kI)
	a = m.M
	azf = bGp
	goto C6
C7:
	azB = *(*int32)(unsafe.Add(a, uint32(kJ)))
	if 1073741823 < azB {
		goto qr
	}
	azC = azB + -1
	*(*int32)(unsafe.Add(a, uint32(kJ))) = azC
	if azC != 0 {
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
	azL = AT
	azM = AT
	azN = AT
	azO = AT
C9:
	c = ca
	d = b
	e = azL
	f = aC
	g = 2429
	h = bw
	i = azM
	j = 0
	k = azN
	l = azO
	goto a
C3:
	azo = m.G1
	bGq = *(*int32)(unsafe.Add(a, uint32(azo)+uint32(_consts[314])))
	bGr = *(*int32)(unsafe.Add(a, uint32(azo)+uint32(_consts[369])))
	bGs = m.Env.PyDict_SetItem(m, fB, bGq, bGr)
	a = m.M
	if bGs < 0 {
		goto cu
	}
	azp = m.G1
	bGt = *(*int32)(unsafe.Add(a, uint32(azp)+uint32(_consts[96])))
	bGu = *(*int32)(unsafe.Add(a, uint32(azp)+uint32(_consts[369])))
	bGv = m.Env.PyDict_SetItem(m, fB, bGt, bGu)
	a = m.M
	if bGv < 0 {
		goto cu
	}
	wW = m.G1
	bGw = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[525])))
	azq = 0
	bGx = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[91])))
	bGy = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[1])))
	bGz = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[526])))
	h6 = Fn8880(m, wW+862688, 2, bGw, azq, bGx, bGy, bGz)
	a = m.M
	if h6 == azq {
		goto cu
	}
	bGA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h6)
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
	kJ = Fn8883(m, h6)
	a = m.M
	if kJ == 0 {
		JO = 0
		JP = h6
		JQ = 2417
		goto ct
	}
	azr = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < azr {
		goto qs
	}
	azs = azr + -1
	*(*int32)(unsafe.Add(a, uint32(h6))) = azs
	if azs != 0 {
		goto qs
	}
	m.Env.X_Py_Dealloc(m, h6)
	a = m.M
qs:
	bGB = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	bGC = m.G9
	bGD = m.G1
	azt = *(*int32)(unsafe.Add(a, uint32(bGD)+uint32(_consts[527])))
	if bGB != bGC {
		goto Da
	}
	bGE = m.Env.PyDict_SetItem(m, aC, azt, kJ)
	a = m.M
	azu = bGE
Db:
	azv = 0
	if azv <= azu {
		goto C7
	}
	azw = 0
	azx = azw
	azy = kJ
	azz = azv
	azA = azw
	goto C4
Da:
	bGF = m.Env.PyObject_SetItem(m, aC, azt, kJ)
	a = m.M
	azu = bGF
	goto Db
Dc:
	azP = *(*int32)(unsafe.Add(a, uint32(kK)))
	if 1073741823 < azP {
		goto qt
	}
	azQ = azP + -1
	*(*int32)(unsafe.Add(a, uint32(kK))) = azQ
	if azQ != 0 {
		goto qt
	}
	m.Env.X_Py_Dealloc(m, kK)
	a = m.M
qt:
	bGT = m.G1
	bGU = *(*int32)(unsafe.Add(a, uint32(bGT)+uint32(_consts[519])))
	kL = Fn8881(m, ca, bGU, bw, aC)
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
	azD = m.G1
	bGG = *(*int32)(unsafe.Add(a, uint32(azD)+uint32(_consts[96])))
	bGH = *(*int32)(unsafe.Add(a, uint32(azD)+uint32(_consts[123])))
	bGI = m.Env.PyDict_SetItem(m, h7, bGG, bGH)
	a = m.M
	if bGI < 0 {
		goto gQ
	}
	wY = m.G1
	bGJ = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[528])))
	azE = 0
	bGK = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[91])))
	bGL = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[1])))
	bGM = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[529])))
	h8 = Fn8880(m, wY+862704, 2, bGJ, azE, bGK, bGL, bGM)
	a = m.M
	if h8 == azE {
		goto gQ
	}
	bGN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h8)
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
	kK = Fn8883(m, h8)
	a = m.M
	if kK == 0 {
		JO = 0
		JP = h8
		JQ = 2429
		goto ct
	}
	azF = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < azF {
		goto qu
	}
	azG = azF + -1
	*(*int32)(unsafe.Add(a, uint32(h8))) = azG
	if azG != 0 {
		goto qu
	}
	m.Env.X_Py_Dealloc(m, h8)
	a = m.M
qu:
	bGO = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	bGP = m.G9
	bGQ = m.G1
	azH = *(*int32)(unsafe.Add(a, uint32(bGQ)+uint32(_consts[530])))
	if bGO != bGP {
		goto De
	}
	bGR = m.Env.PyDict_SetItem(m, aC, azH, kK)
	a = m.M
	azI = bGR
Df:
	azJ = 0
	if azJ <= azI {
		goto Dc
	}
	azK = 0
	azL = azK
	azM = kK
	azN = azJ
	azO = azK
	goto C9
De:
	bGS = m.Env.PyObject_SetItem(m, aC, azH, kK)
	a = m.M
	azI = bGS
	goto Df
Dd:
	bGV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kL)
	a = m.M
	azR = m.G1
	bGW = *(*int32)(unsafe.Add(a, uint32(azR)+uint32(_consts[1])))
	bGX = *(*int32)(unsafe.Add(a, uint32(azR)+uint32(_consts[519])))
	bGY = m.Env.PyDict_SetItem(m, bGW, bGX, kL)
	a = m.M
	if !(0 <= bGY) {
		Hu = 0
		BH = Hu
		BI = aC
		BJ = kL
		BK = Hu
		BL = Hu
		goto bf
	}
	azS = *(*int32)(unsafe.Add(a, uint32(kL)))
	if 1073741823 < azS {
		goto qv
	}
	azT = azS + -1
	*(*int32)(unsafe.Add(a, uint32(kL))) = azT
	if azT != 0 {
		goto qv
	}
	m.Env.X_Py_Dealloc(m, kL)
	a = m.M
qv:
	azU = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < azU {
		goto qw
	}
	azV = azU + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = azV
	if azV != 0 {
		goto qw
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
qw:
	azW = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < azW {
		goto qx
	}
	azX = azW + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = azX
	if azX != 0 {
		goto qx
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
qx:
	azY = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < azY {
		goto qy
	}
	azZ = azY + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = azZ
	if azZ != 0 {
		goto qy
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
qy:
	az0 = 2439
	bGZ = m.G1
	bG0 = *(*int32)(unsafe.Add(a, uint32(bGZ)+uint32(_consts[519])))
	qy = Fn8875(m, bG0)
	a = m.M
	if qy == 0 {
		aM = ay5
		aN = az0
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
		x = az0
		r = qz
		s = qz
		t = qz
		u = qz
		v = qy
		goto b
	}
	az1 = *(*int32)(unsafe.Add(a, uint32(qy)))
	if 1073741823 < az1 {
		goto qz
	}
	az2 = az1 + -1
	*(*int32)(unsafe.Add(a, uint32(qy))) = az2
	if az2 != 0 {
		goto qz
	}
	m.Env.X_Py_Dealloc(m, qy)
	a = m.M
qz:
	az3 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < az3 {
		goto Dg
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = az3 + 1
Dg:
	bd = Fn8877(m, bZ)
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
	az4 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < az4 {
		goto qA
	}
	az5 = az4 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = az5
	if az5 != 0 {
		goto qA
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
qA:
	bx = Fn8878(m, bd)
	a = m.M
	if bx == 0 {
		az6 = 0
		aNp = az6
		aNq = az6
		goto gS
	}
	Hv = m.G1
	az7 = *(*int32)(unsafe.Add(a, uint32(Hv)+uint32(_consts[531])))
	bG1 = *(*int32)(unsafe.Add(a, uint32(Hv)+uint32(_consts[91])))
	bG2 = *(*int32)(unsafe.Add(a, uint32(Hv)+uint32(_consts[532])))
	aD = Fn8879(m, bx, bd, az7, az7, bG1, bG2)
	a = m.M
	if aD == 0 {
		aNp = 0
		aNq = bx
		goto gS
	}
	if bd == bZ {
		goto Dh
	}
	bG3 = m.G1
	bG4 = m.Env.PyDict_SetItemString(m, aD, bG3+95045, bZ)
	a = m.M
	if !(0 <= bG4) {
		Hw = 0
		aNr = Hw
		aNs = bx
		aNt = aD
		aNu = Hw
		aNv = Hw
		goto gR
	}
Dh:
	az8 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < az8 {
		goto qB
	}
	az9 = az8 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = az9
	if az9 != 0 {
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
	aAa = m.G1
	bG5 = *(*int32)(unsafe.Add(a, uint32(aAa)+uint32(_consts[521])))
	bG6 = *(*int32)(unsafe.Add(a, uint32(aAa)+uint32(_consts[369])))
	bG7 = m.Env.PyDict_SetItem(m, fC, bG5, bG6)
	a = m.M
	if bG7 < 0 {
		goto cv
	}
	aAb = m.G1
	bG8 = *(*int32)(unsafe.Add(a, uint32(aAb)+uint32(_consts[96])))
	bG9 = *(*int32)(unsafe.Add(a, uint32(aAb)+uint32(_consts[369])))
	bHa = m.Env.PyDict_SetItem(m, fC, bG8, bG9)
	a = m.M
	if bHa < 0 {
		goto cv
	}
	w1 = m.G1
	bHb = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[533])))
	aAc = 0
	bHc = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[91])))
	bHd = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[1])))
	bHe = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[534])))
	h9 = Fn8880(m, w1+862720, 2, bHb, aAc, bHc, bHd, bHe)
	a = m.M
	if h9 == aAc {
		goto cv
	}
	bHf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h9)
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
	kM = Fn8883(m, h9)
	a = m.M
	if kM == 0 {
		aAd = 0
		JI = aAd
		JJ = aAd
		JK = h9
		JL = 2442
		goto cw
	}
	aAe = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < aAe {
		goto qC
	}
	aAf = aAe + -1
	*(*int32)(unsafe.Add(a, uint32(h9))) = aAf
	if aAf != 0 {
		goto qC
	}
	m.Env.X_Py_Dealloc(m, h9)
	a = m.M
qC:
	bHg = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	bHh = m.G9
	bHi = m.G1
	aAg = *(*int32)(unsafe.Add(a, uint32(bHi)+uint32(_consts[524])))
	if bHg != bHh {
		goto Di
	}
	bHj = m.Env.PyDict_SetItem(m, aD, aAg, kM)
	a = m.M
	aAh = bHj
Dj:
	aAi = 0
	if aAi <= aAh {
		goto Dk
	}
	Hx = 0
	c = kM
	d = b
	e = Hx
	f = bd
	g = 2442
	h = bx
	i = aD
	j = Hx
	k = aAi
	l = Hx
	goto a
Di:
	bHk = m.Env.PyObject_SetItem(m, aD, aAg, kM)
	a = m.M
	aAh = bHk
	goto Dj
Dk:
	aAj = *(*int32)(unsafe.Add(a, uint32(kM)))
	if 1073741823 < aAj {
		goto qD
	}
	aAk = aAj + -1
	*(*int32)(unsafe.Add(a, uint32(kM))) = aAk
	if aAk != 0 {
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
	aAl = m.G1
	bHl = *(*int32)(unsafe.Add(a, uint32(aAl)+uint32(_consts[314])))
	bHm = *(*int32)(unsafe.Add(a, uint32(aAl)+uint32(_consts[369])))
	bHn = m.Env.PyDict_SetItem(m, fD, bHl, bHm)
	a = m.M
	if bHn < 0 {
		goto cx
	}
	aAm = m.G1
	bHo = *(*int32)(unsafe.Add(a, uint32(aAm)+uint32(_consts[96])))
	bHp = *(*int32)(unsafe.Add(a, uint32(aAm)+uint32(_consts[369])))
	bHq = m.Env.PyDict_SetItem(m, fD, bHo, bHp)
	a = m.M
	if bHq < 0 {
		goto cx
	}
	w3 = m.G1
	bHr = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[535])))
	aAn = 0
	bHs = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[91])))
	bHt = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[1])))
	bHu = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[536])))
	ia = Fn8880(m, w3+862736, 2, bHr, aAn, bHs, bHt, bHu)
	a = m.M
	if ia == aAn {
		goto cx
	}
	bHv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ia)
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
	kN = Fn8883(m, ia)
	a = m.M
	if kN == 0 {
		aAo = 0
		JI = aAo
		JJ = aAo
		JK = ia
		JL = 2457
		goto cw
	}
	aAp = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < aAp {
		goto qE
	}
	aAq = aAp + -1
	*(*int32)(unsafe.Add(a, uint32(ia))) = aAq
	if aAq != 0 {
		goto qE
	}
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
qE:
	bHw = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	bHx = m.G9
	bHy = m.G1
	aAr = *(*int32)(unsafe.Add(a, uint32(bHy)+uint32(_consts[527])))
	if bHw != bHx {
		goto Dl
	}
	bHz = m.Env.PyDict_SetItem(m, aD, aAr, kN)
	a = m.M
	aAs = bHz
Dm:
	aAt = 0
	if aAt <= aAs {
		goto Dn
	}
	Hy = 0
	c = kN
	d = b
	e = Hy
	f = bd
	g = 2457
	h = bx
	i = aD
	j = Hy
	k = aAt
	l = Hy
	goto a
Dl:
	bHA = m.Env.PyObject_SetItem(m, aD, aAr, kN)
	a = m.M
	aAs = bHA
	goto Dm
Dn:
	aAu = *(*int32)(unsafe.Add(a, uint32(kN)))
	if 1073741823 < aAu {
		goto qF
	}
	aAv = aAu + -1
	*(*int32)(unsafe.Add(a, uint32(kN))) = aAv
	if aAv != 0 {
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
	aAw = m.G1
	bHB = *(*int32)(unsafe.Add(a, uint32(aAw)+uint32(_consts[96])))
	bHC = *(*int32)(unsafe.Add(a, uint32(aAw)+uint32(_consts[537])))
	bHD = m.Env.PyDict_SetItem(m, ib, bHB, bHC)
	a = m.M
	if bHD < 0 {
		goto gT
	}
	w5 = m.G1
	bHE = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[538])))
	aAx = 0
	bHF = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[91])))
	bHG = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[1])))
	bHH = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[539])))
	ic = Fn8880(m, w5+862752, 2, bHE, aAx, bHF, bHG, bHH)
	a = m.M
	if ic == aAx {
		goto gT
	}
	bHI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ic)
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
	kO = Fn8883(m, ic)
	a = m.M
	if kO == 0 {
		aAy = 0
		JI = aAy
		JJ = aAy
		JK = ic
		JL = 2469
		goto cw
	}
	aAz = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < aAz {
		goto qG
	}
	aAA = aAz + -1
	*(*int32)(unsafe.Add(a, uint32(ic))) = aAA
	if aAA != 0 {
		goto qG
	}
	m.Env.X_Py_Dealloc(m, ic)
	a = m.M
qG:
	bHJ = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	bHK = m.G9
	bHL = m.G1
	aAB = *(*int32)(unsafe.Add(a, uint32(bHL)+uint32(_consts[530])))
	if bHJ != bHK {
		goto Do
	}
	bHM = m.Env.PyDict_SetItem(m, aD, aAB, kO)
	a = m.M
	aAC = bHM
Dp:
	aAD = 0
	if aAD <= aAC {
		goto Dq
	}
	Hz = 0
	c = kO
	d = b
	e = Hz
	f = bd
	g = 2469
	h = bx
	i = aD
	j = Hz
	k = aAD
	l = Hz
	goto a
Do:
	bHN = m.Env.PyObject_SetItem(m, aD, aAB, kO)
	a = m.M
	aAC = bHN
	goto Dp
Dq:
	aAE = *(*int32)(unsafe.Add(a, uint32(kO)))
	if 1073741823 < aAE {
		goto qH
	}
	aAF = aAE + -1
	*(*int32)(unsafe.Add(a, uint32(kO))) = aAF
	if aAF != 0 {
		goto qH
	}
	m.Env.X_Py_Dealloc(m, kO)
	a = m.M
qH:
	bHO = m.G1
	bHP = *(*int32)(unsafe.Add(a, uint32(bHO)+uint32(_consts[531])))
	kP = Fn8881(m, bx, bHP, bd, aD)
	a = m.M
	if kP == 0 {
		BA = 0
		BB = 2439
		goto bg
	}
	bHQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kP)
	a = m.M
	aAG = 0
	aAH = m.G1
	bHR = *(*int32)(unsafe.Add(a, uint32(aAH)+uint32(_consts[1])))
	bHS = *(*int32)(unsafe.Add(a, uint32(aAH)+uint32(_consts[531])))
	bHT = m.Env.PyDict_SetItem(m, bHR, bHS, kP)
	a = m.M
	if !(aAG <= bHT) {
		HA = 0
		c = kP
		d = b
		e = HA
		f = bd
		g = 2439
		h = bx
		i = aD
		j = HA
		k = aAG
		l = HA
		goto a
	}
	aAI = *(*int32)(unsafe.Add(a, uint32(kP)))
	if 1073741823 < aAI {
		goto qI
	}
	aAJ = aAI + -1
	*(*int32)(unsafe.Add(a, uint32(kP))) = aAJ
	if aAJ != 0 {
		goto qI
	}
	m.Env.X_Py_Dealloc(m, kP)
	a = m.M
qI:
	aAK = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aAK {
		goto qJ
	}
	aAL = aAK + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = aAL
	if aAL != 0 {
		goto qJ
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
qJ:
	aAM = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < aAM {
		goto qK
	}
	aAN = aAM + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = aAN
	if aAN != 0 {
		goto qK
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
qK:
	aAO = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < aAO {
		goto qL
	}
	aAP = aAO + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = aAP
	if aAP != 0 {
		goto qL
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
qL:
	bHU = m.G1
	aAQ = *(*int32)(unsafe.Add(a, uint32(bHU)+uint32(_consts[540])))
	bHV = m.G30
	bHW = *(*int32)(unsafe.Add(a, uint32(bHV)+4))
	aAR = *(*int32)(unsafe.Add(a, uint32(bHW)+72))
	if aAR == 0 {
		goto Dr
	}
	bHX = m.G30
	bHY = m.T0[aAR].(func(*base.Module, int32, int32) int32)(m, bHX, aAQ)
	a = m.M
	kQ = bHY
Ds:
	if kQ != 0 {
		goto Dt
	}
	cp = w0
	cq = 2479
	cr = 0
	goto t
Dr:
	bHZ = m.G30
	bH0 = m.Env.PyObject_GetAttr(m, bHZ, aAQ)
	a = m.M
	kQ = bH0
	goto Ds
Dt:
	aAS = 0
	bH1 = m.G1
	bH2 = *(*int32)(unsafe.Add(a, uint32(bH1)+uint32(_consts[541])))
	qB = Fn8888(m, kQ, bH2, aAS)
	a = m.M
	if qB == 0 {
		qC = 0
		Q = b
		R = aAS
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
	aAT = *(*int32)(unsafe.Add(a, uint32(kQ)))
	if 1073741823 < aAT {
		goto qM
	}
	aAU = aAT + -1
	*(*int32)(unsafe.Add(a, uint32(kQ))) = aAU
	if aAU != 0 {
		goto qM
	}
	m.Env.X_Py_Dealloc(m, kQ)
	a = m.M
qM:
	aAV = 0
	aAW = m.G1
	bH3 = *(*int32)(unsafe.Add(a, uint32(aAW)+uint32(_consts[1])))
	bH4 = *(*int32)(unsafe.Add(a, uint32(aAW)+uint32(_consts[542])))
	bH5 = m.Env.PyDict_SetItem(m, bH3, bH4, qB)
	a = m.M
	if !(aAV <= bH5) {
		w7 = 0
		p = w7
		n = b
		w = w0
		q = w7
		x = 2479
		r = w7
		s = w7
		t = aAV
		u = w7
		v = qB
		goto b
	}
	aAX = *(*int32)(unsafe.Add(a, uint32(qB)))
	if 1073741823 < aAX {
		goto qN
	}
	aAY = aAX + -1
	*(*int32)(unsafe.Add(a, uint32(qB))) = aAY
	if aAY != 0 {
		goto qN
	}
	m.Env.X_Py_Dealloc(m, qB)
	a = m.M
qN:
	aAZ = 2482
	bH6 = m.G1
	bH7 = *(*int32)(unsafe.Add(a, uint32(bH6)+uint32(_consts[519])))
	qD = Fn8875(m, bH7)
	a = m.M
	if qD == 0 {
		aM = w0
		aN = aAZ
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
		x = aAZ
		r = qE
		s = qE
		t = qE
		u = qE
		v = qD
		goto b
	}
	aA0 = *(*int32)(unsafe.Add(a, uint32(qD)))
	if 1073741823 < aA0 {
		goto qO
	}
	aA1 = aA0 + -1
	*(*int32)(unsafe.Add(a, uint32(qD))) = aA1
	if aA1 != 0 {
		goto qO
	}
	m.Env.X_Py_Dealloc(m, qD)
	a = m.M
qO:
	aA2 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < aA2 {
		goto Du
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = aA2 + 1
Du:
	bb = Fn8877(m, b0)
	a = m.M
	if bb == 0 {
		w8 = 0
		JB = w8
		JC = 2482
		JD = b0
		JE = w8
		JF = w8
		JG = w8
		JH = w8
		goto cy
	}
	aA3 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < aA3 {
		goto qP
	}
	aA4 = aA3 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = aA4
	if aA4 != 0 {
		goto qP
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
qP:
	bU = Fn8878(m, bb)
	a = m.M
	if bU == 0 {
		w9 = 0
		JB = w9
		JC = 2482
		JD = w9
		JE = bb
		JF = w9
		JG = w9
		JH = w9
		goto cy
	}
	HB = m.G1
	aA5 = *(*int32)(unsafe.Add(a, uint32(HB)+uint32(_consts[543])))
	bH8 = *(*int32)(unsafe.Add(a, uint32(HB)+uint32(_consts[91])))
	bH9 = *(*int32)(unsafe.Add(a, uint32(HB)+uint32(_consts[544])))
	aI = Fn8879(m, bU, bb, aA5, aA5, bH8, bH9)
	a = m.M
	if aI == 0 {
		AV = 0
		JB = AV
		JC = 2482
		JD = bU
		JE = bb
		JF = AV
		JG = AV
		JH = AV
		goto cy
	}
	if bb == b0 {
		goto Dv
	}
	aA6 = 0
	bIa = m.G1
	bIb = m.Env.PyDict_SetItemString(m, aI, bIa+95045, b0)
	a = m.M
	if !(aA6 <= bIb) {
		aNn = b0
		aNo = aA6
		goto gU
	}
Dv:
	aA7 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < aA7 {
		goto qQ
	}
	aA8 = aA7 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = aA8
	if aA8 != 0 {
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
	aA9 = 0
	aBi = aA9
	aBj = aA9
Dx:
	HC = 0
	c = aI
	d = b
	e = HC
	f = aBi
	g = 2485
	h = bU
	i = bb
	j = HC
	k = aBj
	l = HC
	goto a
Dy:
	aBk = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < aBk {
		goto qR
	}
	aBl = aBk + -1
	*(*int32)(unsafe.Add(a, uint32(kR))) = aBl
	if aBl != 0 {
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
	aBm = 0
	aBv = aBm
	aBw = aBm
DA:
	HD = 0
	c = aI
	d = b
	e = HD
	f = aBv
	g = 2508
	h = bU
	i = bb
	j = HD
	k = aBw
	l = HD
	goto a
Dw:
	aBa = m.G1
	bIc = *(*int32)(unsafe.Add(a, uint32(aBa)+uint32(_consts[521])))
	bId = *(*int32)(unsafe.Add(a, uint32(aBa)+uint32(_consts[369])))
	bIe = m.Env.PyDict_SetItem(m, fE, bIc, bId)
	a = m.M
	if bIe < 0 {
		goto cz
	}
	aBb = m.G1
	bIf = *(*int32)(unsafe.Add(a, uint32(aBb)+uint32(_consts[96])))
	bIg = *(*int32)(unsafe.Add(a, uint32(aBb)+uint32(_consts[369])))
	bIh = m.Env.PyDict_SetItem(m, fE, bIf, bIg)
	a = m.M
	if bIh < 0 {
		goto cz
	}
	xa = m.G1
	bIi = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[545])))
	aBc = 0
	bIj = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[91])))
	bIk = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[1])))
	bIl = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[546])))
	id = Fn8880(m, xa+862768, 2, bIi, aBc, bIj, bIk, bIl)
	a = m.M
	if id == aBc {
		goto cz
	}
	bIm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, id)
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
	kR = Fn8883(m, id)
	a = m.M
	if kR == 0 {
		Jx = 0
		Jy = id
		Jz = 2485
		goto cA
	}
	aBd = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < aBd {
		goto qS
	}
	aBe = aBd + -1
	*(*int32)(unsafe.Add(a, uint32(id))) = aBe
	if aBe != 0 {
		goto qS
	}
	m.Env.X_Py_Dealloc(m, id)
	a = m.M
qS:
	bIn = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	bIo = m.G9
	bIp = m.G1
	aBf = *(*int32)(unsafe.Add(a, uint32(bIp)+uint32(_consts[524])))
	if bIn != bIo {
		goto DB
	}
	bIq = m.Env.PyDict_SetItem(m, aI, aBf, kR)
	a = m.M
	aBg = bIq
DC:
	aBh = 0
	if aBh <= aBg {
		goto Dy
	}
	aBi = kR
	aBj = aBh
	goto Dx
DB:
	bIr = m.Env.PyObject_SetItem(m, aI, aBf, kR)
	a = m.M
	aBg = bIr
	goto DC
DD:
	aBx = *(*int32)(unsafe.Add(a, uint32(kS)))
	if 1073741823 < aBx {
		goto qT
	}
	aBy = aBx + -1
	*(*int32)(unsafe.Add(a, uint32(kS))) = aBy
	if aBy != 0 {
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
	aBz = 0
	aBH = aBz
	aBI = aBz
DF:
	HE = 0
	c = aI
	d = b
	e = HE
	f = aBH
	g = 2520
	h = bU
	i = bb
	j = HE
	k = aBI
	l = HE
	goto a
Dz:
	aBn = m.G1
	bIs = *(*int32)(unsafe.Add(a, uint32(aBn)+uint32(_consts[314])))
	bIt = *(*int32)(unsafe.Add(a, uint32(aBn)+uint32(_consts[369])))
	bIu = m.Env.PyDict_SetItem(m, fF, bIs, bIt)
	a = m.M
	if bIu < 0 {
		goto cB
	}
	aBo = m.G1
	bIv = *(*int32)(unsafe.Add(a, uint32(aBo)+uint32(_consts[96])))
	bIw = *(*int32)(unsafe.Add(a, uint32(aBo)+uint32(_consts[369])))
	bIx = m.Env.PyDict_SetItem(m, fF, bIv, bIw)
	a = m.M
	if bIx < 0 {
		goto cB
	}
	xc = m.G1
	bIy = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[547])))
	aBp = 0
	bIz = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[91])))
	bIA = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[1])))
	bIB = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[548])))
	ie = Fn8880(m, xc+862784, 2, bIy, aBp, bIz, bIA, bIB)
	a = m.M
	if ie == aBp {
		goto cB
	}
	bIC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ie)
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
	kS = Fn8883(m, ie)
	a = m.M
	if kS == 0 {
		Jx = 0
		Jy = ie
		Jz = 2508
		goto cA
	}
	aBq = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < aBq {
		goto qU
	}
	aBr = aBq + -1
	*(*int32)(unsafe.Add(a, uint32(ie))) = aBr
	if aBr != 0 {
		goto qU
	}
	m.Env.X_Py_Dealloc(m, ie)
	a = m.M
qU:
	bID = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	bIE = m.G9
	bIF = m.G1
	aBs = *(*int32)(unsafe.Add(a, uint32(bIF)+uint32(_consts[527])))
	if bID != bIE {
		goto DG
	}
	bIG = m.Env.PyDict_SetItem(m, aI, aBs, kS)
	a = m.M
	aBt = bIG
DH:
	aBu = 0
	if aBu <= aBt {
		goto DD
	}
	aBv = kS
	aBw = aBu
	goto DA
DG:
	bIH = m.Env.PyObject_SetItem(m, aI, aBs, kS)
	a = m.M
	aBt = bIH
	goto DH
DI:
	aBJ = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < aBJ {
		goto qV
	}
	aBK = aBJ + -1
	*(*int32)(unsafe.Add(a, uint32(kT))) = aBK
	if aBK != 0 {
		goto qV
	}
	m.Env.X_Py_Dealloc(m, kT)
	a = m.M
qV:
	bIV = m.G1
	bIW = *(*int32)(unsafe.Add(a, uint32(bIV)+uint32(_consts[543])))
	kU = Fn8881(m, bU, bIW, bb, aI)
	a = m.M
	if kU != 0 {
		goto DJ
	}
	aBL = 0
	aNn = aBL
	aNo = aBL
	goto gU
DE:
	aBA = m.G1
	bII = *(*int32)(unsafe.Add(a, uint32(aBA)+uint32(_consts[96])))
	bIJ = *(*int32)(unsafe.Add(a, uint32(aBA)+uint32(_consts[549])))
	bIK = m.Env.PyDict_SetItem(m, ig, bII, bIJ)
	a = m.M
	if bIK < 0 {
		goto gV
	}
	xe = m.G1
	bIL = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[550])))
	aBB = 0
	bIM = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[91])))
	bIN = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[1])))
	bIO = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[551])))
	ih = Fn8880(m, xe+862800, 2, bIL, aBB, bIM, bIN, bIO)
	a = m.M
	if ih == aBB {
		goto gV
	}
	bIP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ih)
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
	kT = Fn8883(m, ih)
	a = m.M
	if kT == 0 {
		Jx = 0
		Jy = ih
		Jz = 2520
		goto cA
	}
	aBC = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < aBC {
		goto qW
	}
	aBD = aBC + -1
	*(*int32)(unsafe.Add(a, uint32(ih))) = aBD
	if aBD != 0 {
		goto qW
	}
	m.Env.X_Py_Dealloc(m, ih)
	a = m.M
qW:
	bIQ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	bIR = m.G9
	bIS = m.G1
	aBE = *(*int32)(unsafe.Add(a, uint32(bIS)+uint32(_consts[530])))
	if bIQ != bIR {
		goto DK
	}
	bIT = m.Env.PyDict_SetItem(m, aI, aBE, kT)
	a = m.M
	aBF = bIT
DL:
	aBG = 0
	if aBG <= aBF {
		goto DI
	}
	aBH = kT
	aBI = aBG
	goto DF
DK:
	bIU = m.Env.PyObject_SetItem(m, aI, aBE, kT)
	a = m.M
	aBF = bIU
	goto DL
DJ:
	bIX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kU)
	a = m.M
	aBM = m.G1
	bIY = *(*int32)(unsafe.Add(a, uint32(aBM)+uint32(_consts[1])))
	bIZ = *(*int32)(unsafe.Add(a, uint32(aBM)+uint32(_consts[543])))
	bI0 = m.Env.PyDict_SetItem(m, bIY, bIZ, kU)
	a = m.M
	if !(0 <= bI0) {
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
	aBN = *(*int32)(unsafe.Add(a, uint32(kU)))
	if 1073741823 < aBN {
		goto qX
	}
	aBO = aBN + -1
	*(*int32)(unsafe.Add(a, uint32(kU))) = aBO
	if aBO != 0 {
		goto qX
	}
	m.Env.X_Py_Dealloc(m, kU)
	a = m.M
qX:
	aBP = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < aBP {
		goto qY
	}
	aBQ = aBP + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aBQ
	if aBQ != 0 {
		goto qY
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
qY:
	aBR = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < aBR {
		goto qZ
	}
	aBS = aBR + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = aBS
	if aBS != 0 {
		goto qZ
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
qZ:
	aBT = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < aBT {
		goto q0
	}
	aBU = aBT + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = aBU
	if aBU != 0 {
		goto q0
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
q0:
	HF = 2531
	aBV = 0
	AX = m.G1
	bI1 = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[4])))
	aBW = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[552])))
	bI2 = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[91])))
	bI3 = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[553])))
	ab = Fn8879(m, aBV, bI1, aBW, aBW, bI2, bI3)
	a = m.M
	if ab == aBV {
		aM = o
		aN = HF
		goto g
	}
	ii = m.Env.PyDict_New(m)
	a = m.M
	if ii == 0 {
		aNj = HF
		aNk = ab
		goto gW
	}
	aBX = m.G1
	bI4 = *(*int32)(unsafe.Add(a, uint32(aBX)+uint32(_consts[554])))
	bI5 = *(*int32)(unsafe.Add(a, uint32(aBX)+uint32(_consts[555])))
	bI6 = m.Env.PyDict_SetItem(m, ii, bI4, bI5)
	a = m.M
	if bI6 < 0 {
		goto gX
	}
	bI7 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bI8 = m.G9
	bI9 = m.G1
	aBY = *(*int32)(unsafe.Add(a, uint32(bI9)+uint32(_consts[95])))
	if bI7 != bI8 {
		goto DM
	}
	bJa = m.Env.PyDict_SetItem(m, ab, aBY, ii)
	a = m.M
	aBZ = bJa
DN:
	if aBZ < 0 {
		goto gX
	}
	aB0 = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < aB0 {
		goto q1
	}
	aB1 = aB0 + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = aB1
	if aB1 != 0 {
		goto q1
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
q1:
	aB2 = 2587
	dU = m.Env.PyDict_New(m)
	a = m.M
	if dU == 0 {
		Jw = aB2
		goto cC
	}
	aB3 = m.G1
	bJc = *(*int32)(unsafe.Add(a, uint32(aB3)+uint32(_consts[58])))
	bJd = *(*int32)(unsafe.Add(a, uint32(aB3)+uint32(_consts[195])))
	bJe = m.Env.PyDict_SetItem(m, dU, bJc, bJd)
	a = m.M
	if bJe < 0 {
		goto bi
	}
	aB4 = m.G1
	bJf = *(*int32)(unsafe.Add(a, uint32(aB4)+uint32(_consts[194])))
	bJg = *(*int32)(unsafe.Add(a, uint32(aB4)+uint32(_consts[200])))
	bJh = m.Env.PyDict_SetItem(m, dU, bJf, bJg)
	a = m.M
	if bJh < 0 {
		goto bi
	}
	aB5 = m.G1
	bJi = *(*int32)(unsafe.Add(a, uint32(aB5)+uint32(_consts[96])))
	bJj = *(*int32)(unsafe.Add(a, uint32(aB5)+uint32(_consts[80])))
	bJk = m.Env.PyDict_SetItem(m, dU, bJi, bJj)
	a = m.M
	if bJk < 0 {
		goto bi
	}
	xg = m.G1
	HG = 0
	bJl = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[556])))
	bJm = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[91])))
	bJn = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[1])))
	bJo = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[557])))
	fG = Fn8880(m, xg+862816, HG, bJl, HG, bJm, bJn, bJo)
	a = m.M
	if fG == HG {
		goto bi
	}
	bJp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fG)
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
	bJq = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bJr = m.G9
	bJs = m.G1
	aB6 = *(*int32)(unsafe.Add(a, uint32(bJs)+uint32(_consts[203])))
	if bJq != bJr {
		goto DO
	}
	bJt = m.Env.PyDict_SetItem(m, ab, aB6, fG)
	a = m.M
	aB7 = bJt
DP:
	aB8 = 0
	if aB8 <= aB7 {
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
	k = aB8
	l = xi
	goto a
DM:
	bJb = m.Env.PyObject_SetItem(m, ab, aBY, ii)
	a = m.M
	aBZ = bJb
	goto DN
DO:
	bJu = m.Env.PyObject_SetItem(m, ab, aB6, fG)
	a = m.M
	aB7 = bJu
	goto DP
DQ:
	aB9 = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < aB9 {
		goto q2
	}
	aCa = aB9 + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = aCa
	if aCa != 0 {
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
	aCb = m.G1
	bJv = *(*int32)(unsafe.Add(a, uint32(aCb)+uint32(_consts[192])))
	bJw = *(*int32)(unsafe.Add(a, uint32(aCb)+uint32(_consts[193])))
	bJx = m.Env.PyDict_SetItem(m, dV, bJv, bJw)
	a = m.M
	if bJx < 0 {
		goto bj
	}
	aCc = m.G1
	bJy = *(*int32)(unsafe.Add(a, uint32(aCc)+uint32(_consts[194])))
	bJz = *(*int32)(unsafe.Add(a, uint32(aCc)+uint32(_consts[74])))
	bJA = m.Env.PyDict_SetItem(m, dV, bJy, bJz)
	a = m.M
	if bJA < 0 {
		goto bj
	}
	aCd = m.G1
	bJB = *(*int32)(unsafe.Add(a, uint32(aCd)+uint32(_consts[96])))
	bJC = *(*int32)(unsafe.Add(a, uint32(aCd)+uint32(_consts[195])))
	bJD = m.Env.PyDict_SetItem(m, dV, bJB, bJC)
	a = m.M
	if bJD < 0 {
		goto bj
	}
	xj = m.G1
	HH = 0
	bJE = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[558])))
	bJF = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[91])))
	bJG = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[1])))
	bJH = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[559])))
	fH = Fn8880(m, xj+862832, HH, bJE, HH, bJF, bJG, bJH)
	a = m.M
	if fH == HH {
		goto bj
	}
	bJI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fH)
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
	bJJ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bJK = m.G9
	bJL = m.G1
	aCe = *(*int32)(unsafe.Add(a, uint32(bJL)+uint32(_consts[198])))
	if bJJ != bJK {
		goto DR
	}
	bJM = m.Env.PyDict_SetItem(m, ab, aCe, fH)
	a = m.M
	aCf = bJM
DS:
	aCg = 0
	if aCg <= aCf {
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
	t = aCg
	u = AY
	v = fH
	goto b
DR:
	bJN = m.Env.PyObject_SetItem(m, ab, aCe, fH)
	a = m.M
	aCf = bJN
	goto DS
DT:
	aCh = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < aCh {
		goto q3
	}
	aCi = aCh + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = aCi
	if aCi != 0 {
		goto q3
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
q3:
	aCj = 2603
	dW = m.Env.PyDict_New(m)
	a = m.M
	if dW == 0 {
		Jw = aCj
		goto cC
	}
	aCk = m.G1
	bJO = *(*int32)(unsafe.Add(a, uint32(aCk)+uint32(_consts[521])))
	bJP = *(*int32)(unsafe.Add(a, uint32(aCk)+uint32(_consts[369])))
	bJQ = m.Env.PyDict_SetItem(m, dW, bJO, bJP)
	a = m.M
	if bJQ < 0 {
		goto bk
	}
	aCl = m.G1
	bJR = *(*int32)(unsafe.Add(a, uint32(aCl)+uint32(_consts[252])))
	bJS = *(*int32)(unsafe.Add(a, uint32(aCl)+uint32(_consts[253])))
	bJT = m.Env.PyDict_SetItem(m, dW, bJR, bJS)
	a = m.M
	if bJT < 0 {
		goto bk
	}
	aCm = m.G1
	bJU = *(*int32)(unsafe.Add(a, uint32(aCm)+uint32(_consts[96])))
	bJV = *(*int32)(unsafe.Add(a, uint32(aCm)+uint32(_consts[369])))
	bJW = m.Env.PyDict_SetItem(m, dW, bJU, bJV)
	a = m.M
	if bJW < 0 {
		goto bk
	}
	xl = m.G1
	HI = 0
	bJX = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[560])))
	bJY = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[91])))
	bJZ = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[1])))
	bJ0 = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[561])))
	fI = Fn8880(m, xl+862848, HI, bJX, HI, bJY, bJZ, bJ0)
	a = m.M
	if fI == HI {
		goto bk
	}
	bJ1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fI)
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
	bJ2 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bJ3 = m.G9
	bJ4 = m.G1
	aCn = *(*int32)(unsafe.Add(a, uint32(bJ4)+uint32(_consts[524])))
	if bJ2 != bJ3 {
		goto DU
	}
	bJ5 = m.Env.PyDict_SetItem(m, ab, aCn, fI)
	a = m.M
	aCo = bJ5
DV:
	aCp = 0
	if aCp <= aCo {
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
	k = aCp
	l = xn
	goto a
DU:
	bJ6 = m.Env.PyObject_SetItem(m, ab, aCn, fI)
	a = m.M
	aCo = bJ6
	goto DV
DW:
	aCq = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < aCq {
		goto q4
	}
	aCr = aCq + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = aCr
	if aCr != 0 {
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
	aCs = m.G1
	bJ7 = *(*int32)(unsafe.Add(a, uint32(aCs)+uint32(_consts[314])))
	bJ8 = *(*int32)(unsafe.Add(a, uint32(aCs)+uint32(_consts[369])))
	bJ9 = m.Env.PyDict_SetItem(m, fJ, bJ7, bJ8)
	a = m.M
	if bJ9 < 0 {
		goto cD
	}
	aCt = m.G1
	bKa = *(*int32)(unsafe.Add(a, uint32(aCt)+uint32(_consts[96])))
	bKb = *(*int32)(unsafe.Add(a, uint32(aCt)+uint32(_consts[369])))
	bKc = m.Env.PyDict_SetItem(m, fJ, bKa, bKb)
	a = m.M
	if bKc < 0 {
		goto cD
	}
	xo = m.G1
	HJ = 0
	bKd = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[562])))
	bKe = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[91])))
	bKf = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[1])))
	bKg = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[563])))
	fK = Fn8880(m, xo+862864, HJ, bKd, HJ, bKe, bKf, bKg)
	a = m.M
	if fK == HJ {
		goto cD
	}
	bKh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fK)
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
	bKi = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bKj = m.G9
	bKk = m.G1
	aCu = *(*int32)(unsafe.Add(a, uint32(bKk)+uint32(_consts[527])))
	if bKi != bKj {
		goto DX
	}
	bKl = m.Env.PyDict_SetItem(m, ab, aCu, fK)
	a = m.M
	aCv = bKl
DY:
	aCw = 0
	if aCw <= aCv {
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
	t = aCw
	u = AZ
	v = fK
	goto b
DX:
	bKm = m.Env.PyObject_SetItem(m, ab, aCu, fK)
	a = m.M
	aCv = bKm
	goto DY
DZ:
	aCx = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < aCx {
		goto q5
	}
	aCy = aCx + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = aCy
	if aCy != 0 {
		goto q5
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
q5:
	aCz = 2625
	ij = m.Env.PyDict_New(m)
	a = m.M
	if ij == 0 {
		Jw = aCz
		goto cC
	}
	aCA = m.G1
	bKn = *(*int32)(unsafe.Add(a, uint32(aCA)+uint32(_consts[96])))
	bKo = *(*int32)(unsafe.Add(a, uint32(aCA)+uint32(_consts[97])))
	bKp = m.Env.PyDict_SetItem(m, ij, bKn, bKo)
	a = m.M
	if bKp < 0 {
		goto gY
	}
	xq = m.G1
	HK = 0
	bKq = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[564])))
	bKr = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[91])))
	bKs = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[1])))
	bKt = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[565])))
	fL = Fn8880(m, xq+862880, HK, bKq, HK, bKr, bKs, bKt)
	a = m.M
	if fL == HK {
		goto gY
	}
	bKu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fL)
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
	bKv = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bKw = m.G9
	bKx = m.G1
	aCB = *(*int32)(unsafe.Add(a, uint32(bKx)+uint32(_consts[100])))
	if bKv != bKw {
		goto D0
	}
	bKy = m.Env.PyDict_SetItem(m, ab, aCB, fL)
	a = m.M
	aCC = bKy
D1:
	aCD = 0
	if aCD <= aCC {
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
	k = aCD
	l = xs
	goto a
D0:
	bKz = m.Env.PyObject_SetItem(m, ab, aCB, fL)
	a = m.M
	aCC = bKz
	goto D1
D2:
	aCE = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < aCE {
		goto q6
	}
	aCF = aCE + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = aCF
	if aCF != 0 {
		goto q6
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
q6:
	aCG = m.G1
	bKA = *(*int32)(unsafe.Add(a, uint32(aCG)+uint32(_consts[4])))
	bKB = *(*int32)(unsafe.Add(a, uint32(aCG)+uint32(_consts[552])))
	bKC = m.G8
	dX = Fn8881(m, bKC, bKB, bKA, ab)
	a = m.M
	if dX == 0 {
		Bs = 2531
		Bt = 0
		goto bh
	}
	bKD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dX)
	a = m.M
	HL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = HL
	HM = 2530
	bKE = m.G1
	bKF = *(*int32)(unsafe.Add(a, uint32(bKE)+uint32(_consts[17])))
	ik = Fn8875(m, bKF)
	a = m.M
	if ik == 0 {
		aNg = 0
		goto gZ
	}
	bKG = m.G1
	aCH = *(*int32)(unsafe.Add(a, uint32(bKG)+uint32(_consts[101])))
	bKH = *(*int32)(unsafe.Add(a, uint32(ik)+4))
	aCI = *(*int32)(unsafe.Add(a, uint32(bKH)+72))
	if aCI == 0 {
		goto D3
	}
	bKI = m.T0[aCI].(func(*base.Module, int32, int32) int32)(m, ik, aCH)
	a = m.M
	kV = bKI
D4:
	if kV != 0 {
		goto D5
	}
	aNg = ik
	goto gZ
D3:
	bKJ = m.Env.PyObject_GetAttr(m, ik, aCH)
	a = m.M
	kV = bKJ
	goto D4
D5:
	aCJ = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < aCJ {
		goto q7
	}
	aCK = aCJ + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = aCK
	if aCK != 0 {
		goto q7
	}
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
q7:
	bKK = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bKK
	bKL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bKL
	bKM = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(bKM)+uint32(_consts[229])))
	if kW != 0 {
		goto D6
	}
	aCQ = kV
D7:
	aCR = 0
	cU = dX
	cV = aCR
	cW = HL
	cX = HM
	cY = aCR
	cZ = ab
	c0 = aCQ
	goto x
D8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	qF = Fn8876(m, xt, b+68, -2147483647)
	a = m.M
	aCS = *(*int32)(unsafe.Add(a, uint32(xt)))
	if 1073741823 < aCS {
		goto q8
	}
	aCT = aCS + -1
	*(*int32)(unsafe.Add(a, uint32(xt))) = aCT
	if aCT != 0 {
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
	g = HM
	h = qG
	i = ab
	j = qG
	k = qG
	l = qG
	goto a
D6:
	aCL = *(*int32)(unsafe.Add(a, uint32(kW)))
	if 1073741823 < aCL {
		goto Ea
	}
	*(*int32)(unsafe.Add(a, uint32(kW))) = aCL + 1
Ea:
	xt = m.Env.PyObject_Vectorcall(m, kV, b+68, int32(-2147483648), kW)
	a = m.M
	bKN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn8862(m, bKN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aCM = *(*int32)(unsafe.Add(a, uint32(kW)))
	if 1073741823 < aCM {
		goto q9
	}
	aCN = aCM + -1
	*(*int32)(unsafe.Add(a, uint32(kW))) = aCN
	if aCN != 0 {
		goto q9
	}
	m.Env.X_Py_Dealloc(m, kW)
	a = m.M
q9:
	aCO = *(*int32)(unsafe.Add(a, uint32(kV)))
	if 1073741823 < aCO {
		goto ra
	}
	aCP = aCO + -1
	*(*int32)(unsafe.Add(a, uint32(kV))) = aCP
	if aCP != 0 {
		goto ra
	}
	m.Env.X_Py_Dealloc(m, kV)
	a = m.M
ra:
	if xt != 0 {
		goto D8
	}
	aCQ = 0
	goto D7
D9:
	aCU = 0
	aCV = m.G1
	bKO = *(*int32)(unsafe.Add(a, uint32(aCV)+uint32(_consts[1])))
	bKP = *(*int32)(unsafe.Add(a, uint32(aCV)+uint32(_consts[552])))
	bKQ = m.Env.PyDict_SetItem(m, bKO, bKP, qF)
	a = m.M
	if !(aCU <= bKQ) {
		A0 = 0
		c = dX
		d = b
		e = A0
		f = A0
		g = 2531
		h = qF
		i = ab
		j = A0
		k = aCU
		l = A0
		goto a
	}
	aCW = *(*int32)(unsafe.Add(a, uint32(qF)))
	if 1073741823 < aCW {
		goto rb
	}
	aCX = aCW + -1
	*(*int32)(unsafe.Add(a, uint32(qF))) = aCX
	if aCX != 0 {
		goto rb
	}
	m.Env.X_Py_Dealloc(m, qF)
	a = m.M
rb:
	aCY = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < aCY {
		goto rc
	}
	aCZ = aCY + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = aCZ
	if aCZ != 0 {
		goto rc
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
rc:
	aC0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aC0 {
		goto rd
	}
	aC1 = aC0 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = aC1
	if aC1 != 0 {
		goto rd
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
rd:
	aC2 = 2630
	aC3 = 0
	A1 = m.G1
	bKR = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[4])))
	aC4 = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[566])))
	bKS = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[91])))
	bKT = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[567])))
	aa = Fn8879(m, aC3, bKR, aC4, aC4, bKS, bKT)
	a = m.M
	if aa == aC3 {
		aM = o
		aN = aC2
		goto g
	}
	il = m.Env.PyDict_New(m)
	a = m.M
	if il == 0 {
		bF = o
		bG = aC2
		bH = aa
		goto l
	}
	aC5 = m.G1
	bKU = *(*int32)(unsafe.Add(a, uint32(aC5)+uint32(_consts[554])))
	bKV = *(*int32)(unsafe.Add(a, uint32(aC5)+uint32(_consts[555])))
	bKW = m.Env.PyDict_SetItem(m, il, bKU, bKV)
	a = m.M
	if bKW < 0 {
		goto g0
	}
	bKX = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bKY = m.G9
	bKZ = m.G1
	aC6 = *(*int32)(unsafe.Add(a, uint32(bKZ)+uint32(_consts[95])))
	if bKX != bKY {
		goto Eb
	}
	bK0 = m.Env.PyDict_SetItem(m, aa, aC6, il)
	a = m.M
	aC7 = bK0
Ec:
	if aC7 < 0 {
		goto g0
	}
	aC8 = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < aC8 {
		goto re
	}
	aC9 = aC8 + -1
	*(*int32)(unsafe.Add(a, uint32(il))) = aC9
	if aC9 != 0 {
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
	bK1 = m.Env.PyObject_SetItem(m, aa, aC6, il)
	a = m.M
	aC7 = bK1
	goto Ec
Ed:
	aDa = m.G1
	bK2 = *(*int32)(unsafe.Add(a, uint32(aDa)+uint32(_consts[58])))
	bK3 = *(*int32)(unsafe.Add(a, uint32(aDa)+uint32(_consts[195])))
	bK4 = m.Env.PyDict_SetItem(m, dY, bK2, bK3)
	a = m.M
	if bK4 < 0 {
		goto bl
	}
	aDb = m.G1
	bK5 = *(*int32)(unsafe.Add(a, uint32(aDb)+uint32(_consts[194])))
	bK6 = *(*int32)(unsafe.Add(a, uint32(aDb)+uint32(_consts[200])))
	bK7 = m.Env.PyDict_SetItem(m, dY, bK5, bK6)
	a = m.M
	if bK7 < 0 {
		goto bl
	}
	aDc = m.G1
	bK8 = *(*int32)(unsafe.Add(a, uint32(aDc)+uint32(_consts[96])))
	bK9 = *(*int32)(unsafe.Add(a, uint32(aDc)+uint32(_consts[80])))
	bLa = m.Env.PyDict_SetItem(m, dY, bK8, bK9)
	a = m.M
	if bLa < 0 {
		goto bl
	}
	xu = m.G1
	HN = 0
	bLb = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[568])))
	bLc = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[91])))
	bLd = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[1])))
	bLe = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[569])))
	fM = Fn8880(m, xu+862896, HN, bLb, HN, bLc, bLd, bLe)
	a = m.M
	if fM == HN {
		goto bl
	}
	bLf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fM)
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
	bLg = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bLh = m.G9
	bLi = m.G1
	aDd = *(*int32)(unsafe.Add(a, uint32(bLi)+uint32(_consts[203])))
	if bLg != bLh {
		goto Ee
	}
	bLj = m.Env.PyDict_SetItem(m, aa, aDd, fM)
	a = m.M
	aDe = bLj
Ef:
	aDf = 0
	if aDf <= aDe {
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
	t = aDf
	u = A2
	v = fM
	goto b
Ee:
	bLk = m.Env.PyObject_SetItem(m, aa, aDd, fM)
	a = m.M
	aDe = bLk
	goto Ef
Eg:
	aDg = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < aDg {
		goto rf
	}
	aDh = aDg + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = aDh
	if aDh != 0 {
		goto rf
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
rf:
	aDi = 2693
	dZ = m.Env.PyDict_New(m)
	a = m.M
	if dZ == 0 {
		aNe = aDi
		goto g1
	}
	aDj = m.G1
	bLl = *(*int32)(unsafe.Add(a, uint32(aDj)+uint32(_consts[192])))
	bLm = *(*int32)(unsafe.Add(a, uint32(aDj)+uint32(_consts[193])))
	bLn = m.Env.PyDict_SetItem(m, dZ, bLl, bLm)
	a = m.M
	if bLn < 0 {
		goto bm
	}
	aDk = m.G1
	bLo = *(*int32)(unsafe.Add(a, uint32(aDk)+uint32(_consts[194])))
	bLp = *(*int32)(unsafe.Add(a, uint32(aDk)+uint32(_consts[74])))
	bLq = m.Env.PyDict_SetItem(m, dZ, bLo, bLp)
	a = m.M
	if bLq < 0 {
		goto bm
	}
	aDl = m.G1
	bLr = *(*int32)(unsafe.Add(a, uint32(aDl)+uint32(_consts[96])))
	bLs = *(*int32)(unsafe.Add(a, uint32(aDl)+uint32(_consts[195])))
	bLt = m.Env.PyDict_SetItem(m, dZ, bLr, bLs)
	a = m.M
	if bLt < 0 {
		goto bm
	}
	xw = m.G1
	HO = 0
	bLu = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[570])))
	bLv = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[91])))
	bLw = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[1])))
	bLx = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[571])))
	fN = Fn8880(m, xw+862912, HO, bLu, HO, bLv, bLw, bLx)
	a = m.M
	if fN == HO {
		goto bm
	}
	bLy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fN)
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
	bLz = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bLA = m.G9
	bLB = m.G1
	aDm = *(*int32)(unsafe.Add(a, uint32(bLB)+uint32(_consts[198])))
	if bLz != bLA {
		goto Eh
	}
	bLC = m.Env.PyDict_SetItem(m, aa, aDm, fN)
	a = m.M
	aDn = bLC
Ei:
	if 0 <= aDn {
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
	bLD = m.Env.PyObject_SetItem(m, aa, aDm, fN)
	a = m.M
	aDn = bLD
	goto Ei
Ej:
	aDo = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < aDo {
		goto rg
	}
	aDp = aDo + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = aDp
	if aDp != 0 {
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
	aDq = m.G1
	bLE = *(*int32)(unsafe.Add(a, uint32(aDq)+uint32(_consts[521])))
	bLF = *(*int32)(unsafe.Add(a, uint32(aDq)+uint32(_consts[123])))
	bLG = m.Env.PyDict_SetItem(m, d0, bLE, bLF)
	a = m.M
	if bLG < 0 {
		goto bn
	}
	aDr = m.G1
	bLH = *(*int32)(unsafe.Add(a, uint32(aDr)+uint32(_consts[252])))
	bLI = *(*int32)(unsafe.Add(a, uint32(aDr)+uint32(_consts[253])))
	bLJ = m.Env.PyDict_SetItem(m, d0, bLH, bLI)
	a = m.M
	if bLJ < 0 {
		goto bn
	}
	aDs = m.G1
	bLK = *(*int32)(unsafe.Add(a, uint32(aDs)+uint32(_consts[96])))
	bLL = *(*int32)(unsafe.Add(a, uint32(aDs)+uint32(_consts[123])))
	bLM = m.Env.PyDict_SetItem(m, d0, bLK, bLL)
	a = m.M
	if bLM < 0 {
		goto bn
	}
	xy = m.G1
	HP = 0
	bLN = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[572])))
	bLO = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[91])))
	bLP = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[1])))
	bLQ = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[573])))
	fO = Fn8880(m, xy+862928, HP, bLN, HP, bLO, bLP, bLQ)
	a = m.M
	if fO == HP {
		goto bn
	}
	bLR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fO)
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
	bLS = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bLT = m.G9
	bLU = m.G1
	aDt = *(*int32)(unsafe.Add(a, uint32(bLU)+uint32(_consts[574])))
	if bLS != bLT {
		goto Ek
	}
	bLV = m.Env.PyDict_SetItem(m, aa, aDt, fO)
	a = m.M
	aDu = bLV
El:
	aDv = 0
	if aDv <= aDu {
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
	t = aDv
	u = A3
	v = fO
	goto b
Ek:
	bLW = m.Env.PyObject_SetItem(m, aa, aDt, fO)
	a = m.M
	aDu = bLW
	goto El
Em:
	aDw = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < aDw {
		goto rh
	}
	aDx = aDw + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = aDx
	if aDx != 0 {
		goto rh
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
rh:
	aDy = 2713
	fP = m.Env.PyDict_New(m)
	a = m.M
	if fP == 0 {
		aNe = aDy
		goto g1
	}
	aDz = m.G1
	bLX = *(*int32)(unsafe.Add(a, uint32(aDz)+uint32(_consts[314])))
	bLY = *(*int32)(unsafe.Add(a, uint32(aDz)+uint32(_consts[123])))
	bLZ = m.Env.PyDict_SetItem(m, fP, bLX, bLY)
	a = m.M
	if bLZ < 0 {
		goto cE
	}
	aDA = m.G1
	bL0 = *(*int32)(unsafe.Add(a, uint32(aDA)+uint32(_consts[96])))
	bL1 = *(*int32)(unsafe.Add(a, uint32(aDA)+uint32(_consts[123])))
	bL2 = m.Env.PyDict_SetItem(m, fP, bL0, bL1)
	a = m.M
	if bL2 < 0 {
		goto cE
	}
	xA = m.G1
	HQ = 0
	bL3 = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[575])))
	bL4 = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[91])))
	bL5 = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[1])))
	bL6 = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[576])))
	fQ = Fn8880(m, xA+862944, HQ, bL3, HQ, bL4, bL5, bL6)
	a = m.M
	if fQ == HQ {
		goto cE
	}
	bL7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fQ)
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
	bL8 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bL9 = m.G9
	bMa = m.G1
	aDB = *(*int32)(unsafe.Add(a, uint32(bMa)+uint32(_consts[577])))
	if bL8 != bL9 {
		goto En
	}
	bMb = m.Env.PyDict_SetItem(m, aa, aDB, fQ)
	a = m.M
	aDC = bMb
Eo:
	if 0 <= aDC {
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
	bMc = m.Env.PyObject_SetItem(m, aa, aDB, fQ)
	a = m.M
	aDC = bMc
	goto Eo
Ep:
	aDD = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < aDD {
		goto ri
	}
	aDE = aDD + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = aDE
	if aDE != 0 {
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
	aDF = m.G1
	bMd = *(*int32)(unsafe.Add(a, uint32(aDF)+uint32(_consts[96])))
	bMe = *(*int32)(unsafe.Add(a, uint32(aDF)+uint32(_consts[97])))
	bMf = m.Env.PyDict_SetItem(m, im, bMd, bMe)
	a = m.M
	if bMf < 0 {
		goto g2
	}
	xC = m.G1
	HR = 0
	bMg = *(*int32)(unsafe.Add(a, uint32(xC)+uint32(_consts[578])))
	bMh = *(*int32)(unsafe.Add(a, uint32(xC)+uint32(_consts[91])))
	bMi = *(*int32)(unsafe.Add(a, uint32(xC)+uint32(_consts[1])))
	bMj = *(*int32)(unsafe.Add(a, uint32(xC)+uint32(_consts[579])))
	fR = Fn8880(m, xC+862960, HR, bMg, HR, bMh, bMi, bMj)
	a = m.M
	if fR == HR {
		goto g2
	}
	bMk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fR)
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
	bMl = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bMm = m.G9
	bMn = m.G1
	aDG = *(*int32)(unsafe.Add(a, uint32(bMn)+uint32(_consts[100])))
	if bMl != bMm {
		goto Eq
	}
	bMo = m.Env.PyDict_SetItem(m, aa, aDG, fR)
	a = m.M
	aDH = bMo
Er:
	aDI = 0
	if aDI <= aDH {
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
	t = aDI
	u = A4
	v = fR
	goto b
Eq:
	bMp = m.Env.PyObject_SetItem(m, aa, aDG, fR)
	a = m.M
	aDH = bMp
	goto Er
Es:
	aDJ = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < aDJ {
		goto rj
	}
	aDK = aDJ + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = aDK
	if aDK != 0 {
		goto rj
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
rj:
	aDL = m.G1
	bMq = *(*int32)(unsafe.Add(a, uint32(aDL)+uint32(_consts[4])))
	bMr = *(*int32)(unsafe.Add(a, uint32(aDL)+uint32(_consts[566])))
	HS = 0
	bMs = m.G8
	cB = Fn8881(m, bMs, bMr, bMq, aa)
	a = m.M
	if cB == 0 {
		yk = 2630
		yl = HS
		goto ap
	}
	bMt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cB)
	a = m.M
	xE = 2629
	bMu = m.G1
	bMv = *(*int32)(unsafe.Add(a, uint32(bMu)+uint32(_consts[17])))
	in = Fn8875(m, bMv)
	a = m.M
	if in == 0 {
		aDM = 0
		sH = aDM
		sI = o
		sJ = aDM
		sK = xE
		sL = aa
		sM = HS
		sN = cB
		goto W
	}
	bMw = m.G1
	aDN = *(*int32)(unsafe.Add(a, uint32(bMw)+uint32(_consts[101])))
	bMx = *(*int32)(unsafe.Add(a, uint32(in)+4))
	aDO = *(*int32)(unsafe.Add(a, uint32(bMx)+72))
	if aDO == 0 {
		goto Et
	}
	bMy = m.T0[aDO].(func(*base.Module, int32, int32) int32)(m, in, aDN)
	a = m.M
	HT = bMy
Eu:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = HT
	if HT != 0 {
		goto Ev
	}
	HU = 0
	p = HU
	n = b
	w = o
	q = HU
	x = xE
	r = aa
	s = in
	t = HS
	u = HU
	v = cB
	goto b
Et:
	bMz = m.Env.PyObject_GetAttr(m, in, aDN)
	a = m.M
	HT = bMz
	goto Eu
Ev:
	aDP = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < aDP {
		goto rk
	}
	aDQ = aDP + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = aDQ
	if aDQ != 0 {
		goto rk
	}
	m.Env.X_Py_Dealloc(m, in)
	a = m.M
rk:
	bMA = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bMA
	A5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A5
	bMB = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(bMB)+uint32(_consts[229])))
	if kX == A5 {
		b1 = A5
		b2 = o
		b3 = xE
		b4 = aa
		b5 = cB
		goto o
	}
	aDR = *(*int32)(unsafe.Add(a, uint32(kX)))
	if 1073741823 < aDR {
		goto Ew
	}
	*(*int32)(unsafe.Add(a, uint32(kX))) = aDR + 1
Ew:
	bMC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	xF = m.Env.PyObject_Vectorcall(m, bMC, b+68, int32(-2147483648), kX)
	a = m.M
	aDS = *(*int32)(unsafe.Add(a, uint32(kX)))
	if 1073741823 < aDS {
		goto rl
	}
	aDT = aDS + -1
	*(*int32)(unsafe.Add(a, uint32(kX))) = aDT
	if aDT != 0 {
		goto rl
	}
	m.Env.X_Py_Dealloc(m, kX)
	a = m.M
rl:
	HV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aDU = *(*int32)(unsafe.Add(a, uint32(HV)))
	if 1073741823 < aDU {
		goto rm
	}
	aDV = aDU + -1
	*(*int32)(unsafe.Add(a, uint32(HV))) = aDV
	if aDV != 0 {
		goto rm
	}
	m.Env.X_Py_Dealloc(m, HV)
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
	aDY = m.G1
	bMD = *(*int32)(unsafe.Add(a, uint32(aDY)+uint32(_consts[1])))
	bME = *(*int32)(unsafe.Add(a, uint32(aDY)+uint32(_consts[566])))
	bMF = m.Env.PyDict_SetItem(m, bMD, bME, qJ)
	a = m.M
	if !(0 <= bMF) {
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
	aDZ = *(*int32)(unsafe.Add(a, uint32(qJ)))
	if 1073741823 < aDZ {
		goto rn
	}
	aD0 = aDZ + -1
	*(*int32)(unsafe.Add(a, uint32(qJ))) = aD0
	if aD0 != 0 {
		goto rn
	}
	m.Env.X_Py_Dealloc(m, qJ)
	a = m.M
rn:
	aD1 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < aD1 {
		goto ro
	}
	aD2 = aD1 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = aD2
	if aD2 != 0 {
		goto ro
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
ro:
	aD3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aD3 {
		goto rp
	}
	aD4 = aD3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = aD4
	if aD4 != 0 {
		goto rp
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
rp:
	aD5 = 2728
	bMG = m.G1
	bMH = *(*int32)(unsafe.Add(a, uint32(bMG)+uint32(_consts[41])))
	cR = Fn8875(m, bMH)
	a = m.M
	if cR == 0 {
		aM = o
		aN = aD5
		goto g
	}
	bMI = m.G1
	bMJ = *(*int32)(unsafe.Add(a, uint32(bMI)+uint32(_consts[552])))
	kY = Fn8875(m, bMJ)
	a = m.M
	if kY == 0 {
		aNj = aD5
		aNk = cR
		goto gW
	}
	bMK = m.G1
	bML = *(*int32)(unsafe.Add(a, uint32(bMK)+uint32(_consts[531])))
	qK = Fn8875(m, bML)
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
	HX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = HX
	bMM = m.G1
	xH = *(*int32)(unsafe.Add(a, uint32(bMM)+uint32(_consts[580])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = xH
	if xH == 0 {
		xK = qK
		xL = kY
		xM = 2728
		xN = HX
		xO = cR
		goto aq
	}
	aD6 = *(*int32)(unsafe.Add(a, uint32(xH)))
	if 1073741823 < aD6 {
		aD7 = xH
		goto Ex
	}
	*(*int32)(unsafe.Add(a, uint32(xH))) = aD6 + 1
	bMN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aD7 = bMN
Ex:
	qM = m.Env.PyObject_Vectorcall(m, kY, b+68, int32(-2147483648), aD7)
	a = m.M
	aD8 = *(*int32)(unsafe.Add(a, uint32(qK)))
	if 1073741823 < aD8 {
		goto rq
	}
	aD9 = aD8 + -1
	*(*int32)(unsafe.Add(a, uint32(qK))) = aD9
	if aD9 != 0 {
		goto rq
	}
	m.Env.X_Py_Dealloc(m, qK)
	a = m.M
rq:
	HY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aEa = *(*int32)(unsafe.Add(a, uint32(HY)))
	if 1073741823 < aEa {
		goto rr
	}
	aEb = aEa + -1
	*(*int32)(unsafe.Add(a, uint32(HY))) = aEb
	if aEb != 0 {
		goto rr
	}
	m.Env.X_Py_Dealloc(m, HY)
	a = m.M
rr:
	aEc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aEc
	aEd = *(*int32)(unsafe.Add(a, uint32(kY)))
	if 1073741823 < aEd {
		goto rs
	}
	aEe = aEd + -1
	*(*int32)(unsafe.Add(a, uint32(kY))) = aEe
	if aEe != 0 {
		goto rs
	}
	m.Env.X_Py_Dealloc(m, kY)
	a = m.M
rs:
	if qM == 0 {
		xK = 0
		xL = aEc
		xM = 2728
		xN = HX
		xO = cR
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qM
	bMO = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bMO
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
	aEf = *(*int32)(unsafe.Add(a, uint32(qM)))
	if 1073741823 < aEf {
		goto rt
	}
	aEg = aEf + -1
	*(*int32)(unsafe.Add(a, uint32(qM))) = aEg
	if aEg != 0 {
		goto rt
	}
	m.Env.X_Py_Dealloc(m, qM)
	a = m.M
rt:
	qO = Fn8882(m, cR, qN)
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
	aEh = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < aEh {
		goto ru
	}
	aEi = aEh + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = aEi
	if aEi != 0 {
		goto ru
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
ru:
	aEj = *(*int32)(unsafe.Add(a, uint32(qN)))
	if 1073741823 < aEj {
		goto rv
	}
	aEk = aEj + -1
	*(*int32)(unsafe.Add(a, uint32(qN))) = aEk
	if aEk != 0 {
		goto rv
	}
	m.Env.X_Py_Dealloc(m, qN)
	a = m.M
rv:
	aEl = 0
	aEm = m.G1
	bMP = *(*int32)(unsafe.Add(a, uint32(aEm)+uint32(_consts[1])))
	bMQ = *(*int32)(unsafe.Add(a, uint32(aEm)+uint32(_consts[581])))
	bMR = m.Env.PyDict_SetItem(m, bMP, bMQ, qO)
	a = m.M
	if !(aEl <= bMR) {
		xJ = 0
		p = xJ
		n = b
		w = o
		q = xJ
		x = 2728
		r = xJ
		s = xJ
		t = aEl
		u = xJ
		v = qO
		goto b
	}
	aEn = *(*int32)(unsafe.Add(a, uint32(qO)))
	if 1073741823 < aEn {
		goto rw
	}
	aEo = aEn + -1
	*(*int32)(unsafe.Add(a, uint32(qO))) = aEo
	if aEo != 0 {
		goto rw
	}
	m.Env.X_Py_Dealloc(m, qO)
	a = m.M
rw:
	HZ = 2804
	bMS = m.G1
	bMT = *(*int32)(unsafe.Add(a, uint32(bMS)+uint32(_consts[41])))
	d1 = Fn8875(m, bMT)
	a = m.M
	if d1 == 0 {
		aM = o
		aN = HZ
		goto g
	}
	bMU = m.G1
	bMV = *(*int32)(unsafe.Add(a, uint32(bMU)+uint32(_consts[566])))
	aEp = Fn8875(m, bMV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aEp
	if aEp == 0 {
		K1 = o
		K2 = HZ
		K3 = d1
		goto b2
	}
	bMW = m.G1
	bMX = *(*int32)(unsafe.Add(a, uint32(bMW)+uint32(_consts[531])))
	qQ = Fn8875(m, bMX)
	a = m.M
	if qQ == 0 {
		K1 = o
		K2 = HZ
		K3 = d1
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qQ
	H0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H0
	bMY = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(bMY)+uint32(_consts[580])))
	if kZ == H0 {
		aEy = qQ
		goto Ey
	}
	aEq = *(*int32)(unsafe.Add(a, uint32(kZ)))
	if 1073741823 < aEq {
		goto Ez
	}
	*(*int32)(unsafe.Add(a, uint32(kZ))) = aEq + 1
Ez:
	bMZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	qR = m.Env.PyObject_Vectorcall(m, bMZ, b+68, int32(-2147483648), kZ)
	a = m.M
	aEr = *(*int32)(unsafe.Add(a, uint32(qQ)))
	if 1073741823 < aEr {
		goto rx
	}
	aEs = aEr + -1
	*(*int32)(unsafe.Add(a, uint32(qQ))) = aEs
	if aEs != 0 {
		goto rx
	}
	m.Env.X_Py_Dealloc(m, qQ)
	a = m.M
rx:
	aEt = *(*int32)(unsafe.Add(a, uint32(kZ)))
	if 1073741823 < aEt {
		goto ry
	}
	aEu = aEt + -1
	*(*int32)(unsafe.Add(a, uint32(kZ))) = aEu
	if aEu != 0 {
		goto ry
	}
	m.Env.X_Py_Dealloc(m, kZ)
	a = m.M
ry:
	H1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aEv = *(*int32)(unsafe.Add(a, uint32(H1)))
	if 1073741823 < aEv {
		goto rz
	}
	aEw = aEv + -1
	*(*int32)(unsafe.Add(a, uint32(H1))) = aEw
	if aEw != 0 {
		goto rz
	}
	m.Env.X_Py_Dealloc(m, H1)
	a = m.M
rz:
	aEx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aEx
	if qR != 0 {
		goto EA
	}
	aEy = aEx
Ey:
	xK = aEy
	xL = H0
	xM = 2804
	xN = d1
	xO = 0
	goto aq
EA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qR
	bM0 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bM0
	aEz = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aEz
	if aEz == 0 {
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
	aEA = *(*int32)(unsafe.Add(a, uint32(qR)))
	if 1073741823 < aEA {
		goto rA
	}
	aEB = aEA + -1
	*(*int32)(unsafe.Add(a, uint32(qR))) = aEB
	if aEB != 0 {
		goto rA
	}
	m.Env.X_Py_Dealloc(m, qR)
	a = m.M
rA:
	bM1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	qT = Fn8882(m, d1, bM1)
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
	aEC = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < aEC {
		goto rB
	}
	aED = aEC + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = aED
	if aED != 0 {
		goto rB
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
rB:
	H2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aEE = *(*int32)(unsafe.Add(a, uint32(H2)))
	if 1073741823 < aEE {
		goto rC
	}
	aEF = aEE + -1
	*(*int32)(unsafe.Add(a, uint32(H2))) = aEF
	if aEF != 0 {
		goto rC
	}
	m.Env.X_Py_Dealloc(m, H2)
	a = m.M
rC:
	H3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H3
	aEG = m.G1
	bM2 = *(*int32)(unsafe.Add(a, uint32(aEG)+uint32(_consts[1])))
	bM3 = *(*int32)(unsafe.Add(a, uint32(aEG)+uint32(_consts[582])))
	bM4 = m.Env.PyDict_SetItem(m, bM2, bM3, qT)
	a = m.M
	if !(H3 <= bM4) {
		qU = 0
		Q = b
		R = H3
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
	aEH = *(*int32)(unsafe.Add(a, uint32(qT)))
	if 1073741823 < aEH {
		goto rD
	}
	aEI = aEH + -1
	*(*int32)(unsafe.Add(a, uint32(qT))) = aEI
	if aEI != 0 {
		goto rD
	}
	m.Env.X_Py_Dealloc(m, qT)
	a = m.M
rD:
	bM5 = m.G1
	bM6 = *(*int32)(unsafe.Add(a, uint32(bM5)+uint32(_consts[41])))
	fS = Fn8875(m, bM6)
	a = m.M
	if fS == 0 {
		cp = o
		cq = 2851
		cr = 0
		goto t
	}
	bM7 = m.G1
	bM8 = *(*int32)(unsafe.Add(a, uint32(bM7)+uint32(_consts[552])))
	k0 = Fn8875(m, bM8)
	a = m.M
	if k0 == 0 {
		goto g3
	}
	bM9 = m.G1
	bNa = *(*int32)(unsafe.Add(a, uint32(bM9)+uint32(_consts[543])))
	qV = Fn8875(m, bNa)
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
	aEJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aEJ
	bNb = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(bNb)+uint32(_consts[580])))
	if k1 != 0 {
		goto EB
	}
	aET = k0
	aEU = qV
EC:
	H7 = aET
	H8 = aEU
	H9 = fS
	Ia = 2851
	Ib = aEJ
	Ic = 0
	goto hb
ED:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aER
	bNd = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bNd
	qX = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if qX == 0 {
		goto g3
	}
	H4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aEV = *(*int32)(unsafe.Add(a, uint32(H4)))
	if 1073741823 < aEV {
		goto rE
	}
	aEW = aEV + -1
	*(*int32)(unsafe.Add(a, uint32(H4))) = aEW
	if aEW != 0 {
		goto rE
	}
	m.Env.X_Py_Dealloc(m, H4)
	a = m.M
rE:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aEX = Fn8882(m, fS, qX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aEX
	if aEX != 0 {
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
	aEK = *(*int32)(unsafe.Add(a, uint32(k1)))
	if 1073741823 < aEK {
		goto EF
	}
	*(*int32)(unsafe.Add(a, uint32(k1))) = aEK + 1
EF:
	bNc = m.Env.PyObject_Vectorcall(m, k0, b+68, int32(-2147483648), k1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bNc
	aEL = *(*int32)(unsafe.Add(a, uint32(qV)))
	if 1073741823 < aEL {
		goto rF
	}
	aEM = aEL + -1
	*(*int32)(unsafe.Add(a, uint32(qV))) = aEM
	if aEM != 0 {
		goto rF
	}
	m.Env.X_Py_Dealloc(m, qV)
	a = m.M
rF:
	aEN = *(*int32)(unsafe.Add(a, uint32(k1)))
	if 1073741823 < aEN {
		goto rG
	}
	aEO = aEN + -1
	*(*int32)(unsafe.Add(a, uint32(k1))) = aEO
	if aEO != 0 {
		goto rG
	}
	m.Env.X_Py_Dealloc(m, k1)
	a = m.M
rG:
	aEP = *(*int32)(unsafe.Add(a, uint32(k0)))
	if 1073741823 < aEP {
		goto rH
	}
	aEQ = aEP + -1
	*(*int32)(unsafe.Add(a, uint32(k0))) = aEQ
	if aEQ != 0 {
		goto rH
	}
	m.Env.X_Py_Dealloc(m, k0)
	a = m.M
rH:
	aER = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aER != 0 {
		goto ED
	}
	aES = 0
	aET = aES
	aEU = aES
	goto EC
EE:
	aEY = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < aEY {
		goto rI
	}
	aEZ = aEY + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = aEZ
	if aEZ != 0 {
		goto rI
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
rI:
	aE0 = *(*int32)(unsafe.Add(a, uint32(qX)))
	if 1073741823 < aE0 {
		goto rJ
	}
	aE1 = aE0 + -1
	*(*int32)(unsafe.Add(a, uint32(qX))) = aE1
	if aE1 != 0 {
		goto rJ
	}
	m.Env.X_Py_Dealloc(m, qX)
	a = m.M
rJ:
	aE2 = 0
	aE3 = m.G1
	bNe = *(*int32)(unsafe.Add(a, uint32(aE3)+uint32(_consts[1])))
	bNf = *(*int32)(unsafe.Add(a, uint32(aE3)+uint32(_consts[583])))
	bNg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bNh = m.Env.PyDict_SetItem(m, bNe, bNf, bNg)
	a = m.M
	if !(aE2 <= bNh) {
		cp = o
		cq = 2851
		cr = aE2
		goto t
	}
	H5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aE4 = *(*int32)(unsafe.Add(a, uint32(H5)))
	if 1073741823 < aE4 {
		goto rK
	}
	aE5 = aE4 + -1
	*(*int32)(unsafe.Add(a, uint32(H5))) = aE5
	if aE5 != 0 {
		goto rK
	}
	m.Env.X_Py_Dealloc(m, H5)
	a = m.M
rK:
	aE6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE6
	bNi = m.G1
	bNj = *(*int32)(unsafe.Add(a, uint32(bNi)+uint32(_consts[41])))
	aE7 = Fn8875(m, bNj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE7
	H6 = 2870
	if aE7 == aE6 {
		aM = o
		aN = H6
		goto g
	}
	bNk = m.G1
	bNl = *(*int32)(unsafe.Add(a, uint32(bNk)+uint32(_consts[566])))
	k2 = Fn8875(m, bNl)
	a = m.M
	if k2 == 0 {
		aM = o
		aN = H6
		goto g
	}
	bNm = m.G1
	bNn = *(*int32)(unsafe.Add(a, uint32(bNm)+uint32(_consts[543])))
	qZ = Fn8875(m, bNn)
	a = m.M
	if qZ == 0 {
		aE8 = 0
		gf = aE8
		gg = o
		gh = aE8
		gi = H6
		gj = k2
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qZ
	aE9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE9
	bNo = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(bNo)+uint32(_consts[580])))
	if k3 != 0 {
		goto EG
	}
	aFi = qZ
	aFj = k2
EH:
	xK = aFi
	xL = aE9
	xM = 2870
	xN = 0
	xO = aFj
	goto aq
EG:
	aFa = *(*int32)(unsafe.Add(a, uint32(k3)))
	if 1073741823 < aFa {
		goto EI
	}
	*(*int32)(unsafe.Add(a, uint32(k3))) = aFa + 1
EI:
	q0 = m.Env.PyObject_Vectorcall(m, k2, b+68, int32(-2147483648), k3)
	a = m.M
	aFb = *(*int32)(unsafe.Add(a, uint32(qZ)))
	if 1073741823 < aFb {
		goto rL
	}
	aFc = aFb + -1
	*(*int32)(unsafe.Add(a, uint32(qZ))) = aFc
	if aFc != 0 {
		goto rL
	}
	m.Env.X_Py_Dealloc(m, qZ)
	a = m.M
rL:
	aFd = *(*int32)(unsafe.Add(a, uint32(k3)))
	if 1073741823 < aFd {
		goto rM
	}
	aFe = aFd + -1
	*(*int32)(unsafe.Add(a, uint32(k3))) = aFe
	if aFe != 0 {
		goto rM
	}
	m.Env.X_Py_Dealloc(m, k3)
	a = m.M
rM:
	aFf = *(*int32)(unsafe.Add(a, uint32(k2)))
	if 1073741823 < aFf {
		goto rN
	}
	aFg = aFf + -1
	*(*int32)(unsafe.Add(a, uint32(k2))) = aFg
	if aFg != 0 {
		goto rN
	}
	m.Env.X_Py_Dealloc(m, k2)
	a = m.M
rN:
	if q0 != 0 {
		goto uC
	}
	aFh = 0
	aFi = aFh
	aFj = aFh
	goto EH
uD:
	aFk = *(*int32)(unsafe.Add(a, uint32(q0)))
	if 1073741823 < aFk {
		goto rO
	}
	aFl = aFk + -1
	*(*int32)(unsafe.Add(a, uint32(q0))) = aFl
	if aFl != 0 {
		goto rO
	}
	m.Env.X_Py_Dealloc(m, q0)
	a = m.M
rO:
	bNq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	q2 = Fn8882(m, bNq, q1)
	a = m.M
	if q2 == 0 {
		Id = 0
		dc = Id
		dd = o
		de = Id
		df = 2870
		dg = q1
		dh = Id
		goto y
	}
	Ie = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aFm = *(*int32)(unsafe.Add(a, uint32(Ie)))
	if 1073741823 < aFm {
		goto rP
	}
	aFn = aFm + -1
	*(*int32)(unsafe.Add(a, uint32(Ie))) = aFn
	if aFn != 0 {
		goto rP
	}
	m.Env.X_Py_Dealloc(m, Ie)
	a = m.M
rP:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aFo = *(*int32)(unsafe.Add(a, uint32(q1)))
	if 1073741823 < aFo {
		goto rQ
	}
	aFp = aFo + -1
	*(*int32)(unsafe.Add(a, uint32(q1))) = aFp
	if aFp != 0 {
		goto rQ
	}
	m.Env.X_Py_Dealloc(m, q1)
	a = m.M
rQ:
	aFq = m.G1
	bNr = *(*int32)(unsafe.Add(a, uint32(aFq)+uint32(_consts[1])))
	bNs = *(*int32)(unsafe.Add(a, uint32(aFq)+uint32(_consts[584])))
	bNt = m.Env.PyDict_SetItem(m, bNr, bNs, q2)
	a = m.M
	if !(0 <= bNt) {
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
	aFr = *(*int32)(unsafe.Add(a, uint32(q2)))
	if 1073741823 < aFr {
		goto rR
	}
	aFs = aFr + -1
	*(*int32)(unsafe.Add(a, uint32(q2))) = aFs
	if aFs != 0 {
		goto rR
	}
	m.Env.X_Py_Dealloc(m, q2)
	a = m.M
rR:
	bNu = m.G1
	bNv = *(*int32)(unsafe.Add(a, uint32(bNu)+uint32(_consts[71])))
	aFt = Fn8875(m, bNv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aFt
	If = 2891
	if aFt == 0 {
		aM = o
		aN = If
		goto g
	}
	bNw = m.G1
	bNx = *(*int32)(unsafe.Add(a, uint32(bNw)+uint32(_consts[11])))
	xP = Fn8875(m, bNx)
	a = m.M
	if xP == 0 {
		aM = o
		aN = If
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = xP
	bNy = *(*int32)(unsafe.Add(a, uint32(b)+52))
	q3 = Fn8876(m, bNy, b+68, -2147483647)
	a = m.M
	aFu = *(*int32)(unsafe.Add(a, uint32(xP)))
	if 1073741823 < aFu {
		goto rS
	}
	aFv = aFu + -1
	*(*int32)(unsafe.Add(a, uint32(xP))) = aFv
	if aFv != 0 {
		goto rS
	}
	m.Env.X_Py_Dealloc(m, xP)
	a = m.M
rS:
	Ig = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aFw = *(*int32)(unsafe.Add(a, uint32(Ig)))
	if 1073741823 < aFw {
		goto rT
	}
	aFx = aFw + -1
	*(*int32)(unsafe.Add(a, uint32(Ig))) = aFx
	if aFx != 0 {
		goto rT
	}
	m.Env.X_Py_Dealloc(m, Ig)
	a = m.M
rT:
	aFy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aFy
	if q3 == aFy {
		aM = o
		aN = If
		goto g
	}
	aFz = m.G1
	bNz = *(*int32)(unsafe.Add(a, uint32(aFz)+uint32(_consts[1])))
	bNA = *(*int32)(unsafe.Add(a, uint32(aFz)+uint32(_consts[585])))
	bNB = m.Env.PyDict_SetItem(m, bNz, bNA, q3)
	a = m.M
	if !(0 <= bNB) {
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
	aFA = *(*int32)(unsafe.Add(a, uint32(q3)))
	if 1073741823 < aFA {
		goto rU
	}
	aFB = aFA + -1
	*(*int32)(unsafe.Add(a, uint32(q3))) = aFB
	if aFB != 0 {
		goto rU
	}
	m.Env.X_Py_Dealloc(m, q3)
	a = m.M
rU:
	aFC = 0
	A7 = m.G1
	bNC = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[4])))
	aFD = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[586])))
	bND = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[91])))
	bNE = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[587])))
	aj = Fn8879(m, aFC, bNC, aFD, aFD, bND, bNE)
	a = m.M
	if aj == 0 {
		cp = o
		cq = 2895
		cr = aFC
		goto t
	}
	Ih = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ih
	if Ih == 0 {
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
	aFE = m.G1
	bNF = *(*int32)(unsafe.Add(a, uint32(aFE)+uint32(_consts[588])))
	bNG = *(*int32)(unsafe.Add(a, uint32(aFE)+uint32(_consts[589])))
	bNH = m.Env.PyDict_SetItem(m, Ih, bNF, bNG)
	a = m.M
	if bNH < 0 {
		goto cF
	}
	aFF = m.G1
	bNI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bNJ = *(*int32)(unsafe.Add(a, uint32(aFF)+uint32(_consts[590])))
	bNK = *(*int32)(unsafe.Add(a, uint32(aFF)+uint32(_consts[591])))
	bNL = m.Env.PyDict_SetItem(m, bNI, bNJ, bNK)
	a = m.M
	if bNL < 0 {
		goto cF
	}
	bNM = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bNN = m.G9
	bNO = m.G1
	aFG = *(*int32)(unsafe.Add(a, uint32(bNO)+uint32(_consts[95])))
	aFH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bNM != bNN {
		goto EJ
	}
	bNP = m.Env.PyDict_SetItem(m, aj, aFG, aFH)
	a = m.M
	aFI = bNP
EK:
	if aFI < 0 {
		goto cF
	}
	Ii = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aFJ = *(*int32)(unsafe.Add(a, uint32(Ii)))
	if 1073741823 < aFJ {
		goto rV
	}
	aFK = aFJ + -1
	*(*int32)(unsafe.Add(a, uint32(Ii))) = aFK
	if aFK != 0 {
		goto rV
	}
	m.Env.X_Py_Dealloc(m, Ii)
	a = m.M
rV:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	bNR = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bNS = m.G9
	bNT = m.G1
	aFL = *(*int32)(unsafe.Add(a, uint32(bNT)+uint32(_consts[588])))
	if bNR != bNS {
		goto EL
	}
	bNU = m.G5
	bNV = m.Env.PyDict_SetItem(m, aj, aFL, bNU)
	a = m.M
	aFM = bNV
EM:
	if 0 <= aFM {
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
	bNQ = m.Env.PyObject_SetItem(m, aj, aFG, aFH)
	a = m.M
	aFI = bNQ
	goto EK
EL:
	bNW = m.G5
	bNX = m.Env.PyObject_SetItem(m, aj, aFL, bNW)
	a = m.M
	aFM = bNX
	goto EM
EN:
	bNY = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bNZ = m.G9
	bN0 = m.G1
	aFN = *(*int32)(unsafe.Add(a, uint32(bN0)+uint32(_consts[590])))
	if bNY != bNZ {
		goto EO
	}
	bN1 = m.G5
	bN2 = m.Env.PyDict_SetItem(m, aj, aFN, bN1)
	a = m.M
	aFO = bN2
EP:
	if 0 <= aFO {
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
	bN3 = m.G5
	bN4 = m.Env.PyObject_SetItem(m, aj, aFN, bN3)
	a = m.M
	aFO = bN4
	goto EP
EQ:
	bN5 = m.G1
	bN6 = *(*int32)(unsafe.Add(a, uint32(bN5)+uint32(_consts[40])))
	io = Fn8875(m, bN6)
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
	bN7 = m.G22
	if io == bN7 {
		goto rW
	}
	bN8 = m.G21
	if io == bN8 {
		goto rW
	}
	bN9 = m.G5
	if io != bN9 {
		goto ER
	}
rW:
	bOa = m.G22
	A8 = io
	aFQ = base.B2i32(io != bOa)
ES:
	aFR = *(*int32)(unsafe.Add(a, uint32(A8)))
	if 1073741823 < aFR {
		goto rX
	}
	aFS = aFR + -1
	*(*int32)(unsafe.Add(a, uint32(A8))) = aFS
	if aFS != 0 {
		goto rX
	}
	m.Env.X_Py_Dealloc(m, A8)
	a = m.M
rX:
	aFT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aFT
	if aFQ == aFT {
		goto br
	}
	Ij = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ij
	if Ij == 0 {
		goto bo
	}
	aFU = m.G1
	bOc = *(*int32)(unsafe.Add(a, uint32(aFU)+uint32(_consts[189])))
	bOd = *(*int32)(unsafe.Add(a, uint32(aFU)+uint32(_consts[123])))
	bOe = m.Env.PyDict_SetItem(m, Ij, bOc, bOd)
	a = m.M
	if bOe < 0 {
		goto bo
	}
	aFV = m.G1
	bOf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bOg = *(*int32)(unsafe.Add(a, uint32(aFV)+uint32(_consts[96])))
	bOh = *(*int32)(unsafe.Add(a, uint32(aFV)+uint32(_consts[205])))
	bOi = m.Env.PyDict_SetItem(m, bOf, bOg, bOh)
	a = m.M
	if bOi < 0 {
		goto bo
	}
	xQ = m.G1
	Ik = 0
	bOj = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[592])))
	bOk = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[91])))
	bOl = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[1])))
	bOm = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[593])))
	fU = Fn8880(m, xQ+862976, Ik, bOj, Ik, bOk, bOl, bOm)
	a = m.M
	if fU == Ik {
		goto bo
	}
	bOn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fU)
	a = m.M
	Il = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(fU)+76)) = Il
	aFW = *(*int32)(unsafe.Add(a, uint32(Il)))
	if 1073741823 < aFW {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(Il))) = aFW + 1
	Im = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aFX = *(*int32)(unsafe.Add(a, uint32(Im)))
	if 1073741823 < aFX {
		goto d8
	}
	aFY = aFX + -1
	*(*int32)(unsafe.Add(a, uint32(Im))) = aFY
	if aFY != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, Im)
	a = m.M
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	bOo = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bOp = m.G9
	bOq = m.G1
	aFZ = *(*int32)(unsafe.Add(a, uint32(bOq)+uint32(_consts[585])))
	if bOo != bOp {
		goto ET
	}
	bOr = m.Env.PyDict_SetItem(m, aj, aFZ, fU)
	a = m.M
	aF0 = bOr
EU:
	if 0 <= aF0 {
		goto EV
	}
	aF1 = 0
	aM8 = aF1
	aM9 = aF1
	aNa = fU
	goto g5
ER:
	aFP = m.Env.PyObject_IsTrue(m, io)
	a = m.M
	if !(0 <= aFP) {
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
	bOb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	A8 = bOb
	aFQ = base.B2i32(aFP == 0)
	goto ES
br:
	aF4 = m.G1
	aF5 = *(*int32)(unsafe.Add(a, uint32(aF4)+uint32(_consts[100])))
	In = *(*int32)(unsafe.Add(a, uint32(aF4)+uint32(_consts[594])))
	bOt = *(*int32)(unsafe.Add(a, uint32(In)+4))
	aF6 = *(*int32)(unsafe.Add(a, uint32(bOt)+72))
	if aF6 == 0 {
		goto EW
	}
	bOu = m.T0[aF6].(func(*base.Module, int32, int32) int32)(m, In, aF5)
	a = m.M
	ip = bOu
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
	bOs = m.Env.PyObject_SetItem(m, aj, aFZ, fU)
	a = m.M
	aF0 = bOs
	goto EU
EV:
	aF2 = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < aF2 {
		goto br
	}
	aF3 = aF2 + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = aF3
	if aF3 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
	goto br
EW:
	bOv = m.Env.PyObject_GetAttr(m, In, aF5)
	a = m.M
	ip = bOv
	goto EX
EY:
	bOw = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bOx = m.G9
	bOy = m.G1
	aF7 = *(*int32)(unsafe.Add(a, uint32(bOy)+uint32(_consts[100])))
	if bOw != bOx {
		goto EZ
	}
	bOz = m.Env.PyDict_SetItem(m, aj, aF7, ip)
	a = m.M
	aF8 = bOz
E0:
	if 0 <= aF8 {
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
	bOA = m.Env.PyObject_SetItem(m, aj, aF7, ip)
	a = m.M
	aF8 = bOA
	goto E0
E1:
	aF9 = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < aF9 {
		goto rY
	}
	aGa = aF9 + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = aGa
	if aGa != 0 {
		goto rY
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
rY:
	aGb = m.G1
	bOB = *(*int32)(unsafe.Add(a, uint32(aGb)+uint32(_consts[4])))
	bOC = *(*int32)(unsafe.Add(a, uint32(aGb)+uint32(_consts[586])))
	bOD = m.G8
	cC = Fn8881(m, bOD, bOC, bOB, aj)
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
	bOE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cC)
	a = m.M
	xR = 2894
	bOF = m.G1
	bOG = *(*int32)(unsafe.Add(a, uint32(bOF)+uint32(_consts[17])))
	iq = Fn8875(m, bOG)
	a = m.M
	if iq == 0 {
		Io = 0
		bz = aj
		bA = Io
		bB = Io
		bC = xR
		bD = cC
		bE = Io
		goto m
	}
	bOH = m.G1
	aGc = *(*int32)(unsafe.Add(a, uint32(bOH)+uint32(_consts[101])))
	bOI = *(*int32)(unsafe.Add(a, uint32(iq)+4))
	aGd = *(*int32)(unsafe.Add(a, uint32(bOI)+72))
	if aGd == 0 {
		goto E2
	}
	bOJ = m.T0[aGd].(func(*base.Module, int32, int32) int32)(m, iq, aGc)
	a = m.M
	le = bOJ
E3:
	if le != 0 {
		goto E4
	}
	aGe = 0
	bz = aj
	bA = iq
	bB = aGe
	bC = xR
	bD = cC
	bE = aGe
	goto m
E2:
	bOK = m.Env.PyObject_GetAttr(m, iq, aGc)
	a = m.M
	le = bOK
	goto E3
E4:
	aGf = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < aGf {
		goto rZ
	}
	aGg = aGf + -1
	*(*int32)(unsafe.Add(a, uint32(iq))) = aGg
	if aGg != 0 {
		goto rZ
	}
	m.Env.X_Py_Dealloc(m, iq)
	a = m.M
rZ:
	bOL = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bOL
	Ip = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ip
	bOM = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(bOM)+uint32(_consts[229])))
	if lf == 0 {
		bz = aj
		bA = 0
		bB = Ip
		bC = xR
		bD = cC
		bE = le
		goto m
	}
	aGh = *(*int32)(unsafe.Add(a, uint32(lf)))
	if 1073741823 < aGh {
		goto E5
	}
	*(*int32)(unsafe.Add(a, uint32(lf))) = aGh + 1
E5:
	xS = m.Env.PyObject_Vectorcall(m, le, b+68, int32(-2147483648), lf)
	a = m.M
	aGi = *(*int32)(unsafe.Add(a, uint32(lf)))
	if 1073741823 < aGi {
		goto r0
	}
	aGj = aGi + -1
	*(*int32)(unsafe.Add(a, uint32(lf))) = aGj
	if aGj != 0 {
		goto r0
	}
	m.Env.X_Py_Dealloc(m, lf)
	a = m.M
r0:
	aGk = *(*int32)(unsafe.Add(a, uint32(le)))
	if 1073741823 < aGk {
		goto r1
	}
	aGl = aGk + -1
	*(*int32)(unsafe.Add(a, uint32(le))) = aGl
	if aGl != 0 {
		goto r1
	}
	m.Env.X_Py_Dealloc(m, le)
	a = m.M
r1:
	if xS == 0 {
		aGm = 0
		bz = aj
		bA = aGm
		bB = Ip
		bC = xR
		bD = cC
		bE = aGm
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aGn = Fn8876(m, xS, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aGn
	aGo = *(*int32)(unsafe.Add(a, uint32(xS)))
	if 1073741823 < aGo {
		Iq = aGn
		goto E6
	}
	aGp = aGo + -1
	*(*int32)(unsafe.Add(a, uint32(xS))) = aGp
	if aGp != 0 {
		goto E7
	}
	m.Env.X_Py_Dealloc(m, xS)
	a = m.M
E7:
	bON = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Iq = bON
E6:
	if Iq == 0 {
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
	aGq = m.G1
	bOO = *(*int32)(unsafe.Add(a, uint32(aGq)+uint32(_consts[1])))
	bOP = *(*int32)(unsafe.Add(a, uint32(aGq)+uint32(_consts[586])))
	bOQ = m.Env.PyDict_SetItem(m, bOO, bOP, Iq)
	a = m.M
	if !(0 <= bOQ) {
		aGr = 0
		aNb = aGr
		aNc = aGr
		aNd = cC
		goto g4
	}
	Ir = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aGs = *(*int32)(unsafe.Add(a, uint32(Ir)))
	if 1073741823 < aGs {
		goto r2
	}
	aGt = aGs + -1
	*(*int32)(unsafe.Add(a, uint32(Ir))) = aGt
	if aGt != 0 {
		goto r2
	}
	m.Env.X_Py_Dealloc(m, Ir)
	a = m.M
r2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aGu = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < aGu {
		goto r3
	}
	aGv = aGu + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = aGv
	if aGv != 0 {
		goto r3
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
r3:
	aGw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aGw {
		goto r4
	}
	aGx = aGw + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = aGx
	if aGx != 0 {
		goto r4
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
r4:
	aGy = 0
	A9 = m.G1
	bOR = *(*int32)(unsafe.Add(a, uint32(A9)+uint32(_consts[4])))
	aGz = *(*int32)(unsafe.Add(a, uint32(A9)+uint32(_consts[27])))
	bOS = *(*int32)(unsafe.Add(a, uint32(A9)+uint32(_consts[91])))
	bOT = *(*int32)(unsafe.Add(a, uint32(A9)+uint32(_consts[595])))
	aQ = Fn8879(m, aGy, bOR, aGz, aGz, bOS, bOT)
	a = m.M
	if aQ == 0 {
		cp = o
		cq = 2942
		cr = aGy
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
	aGA = m.G1
	bOU = *(*int32)(unsafe.Add(a, uint32(aGA)+uint32(_consts[596])))
	bOV = *(*int32)(unsafe.Add(a, uint32(aGA)+uint32(_consts[123])))
	bOW = m.Env.PyDict_SetItem(m, ir, bOU, bOV)
	a = m.M
	if bOW < 0 {
		goto g7
	}
	bOX = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	bOY = m.G9
	bOZ = m.G1
	aGB = *(*int32)(unsafe.Add(a, uint32(bOZ)+uint32(_consts[95])))
	if bOX != bOY {
		goto E8
	}
	bO0 = m.Env.PyDict_SetItem(m, aQ, aGB, ir)
	a = m.M
	aGC = bO0
E9:
	if aGC < 0 {
		goto g7
	}
	aGD = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < aGD {
		goto r5
	}
	aGE = aGD + -1
	*(*int32)(unsafe.Add(a, uint32(ir))) = aGE
	if aGE != 0 {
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
	bO1 = m.Env.PyObject_SetItem(m, aQ, aGB, ir)
	a = m.M
	aGC = bO1
	goto E9
Fa:
	aGF = m.G1
	bO2 = *(*int32)(unsafe.Add(a, uint32(aGF)+uint32(_consts[597])))
	bO3 = *(*int32)(unsafe.Add(a, uint32(aGF)+uint32(_consts[205])))
	bO4 = m.Env.PyDict_SetItem(m, d2, bO2, bO3)
	a = m.M
	if bO4 < 0 {
		goto bp
	}
	aGG = m.G1
	bO5 = *(*int32)(unsafe.Add(a, uint32(aGG)+uint32(_consts[194])))
	bO6 = *(*int32)(unsafe.Add(a, uint32(aGG)+uint32(_consts[74])))
	bO7 = m.Env.PyDict_SetItem(m, d2, bO5, bO6)
	a = m.M
	if bO7 < 0 {
		goto bp
	}
	aGH = m.G1
	bO8 = *(*int32)(unsafe.Add(a, uint32(aGH)+uint32(_consts[96])))
	bO9 = *(*int32)(unsafe.Add(a, uint32(aGH)+uint32(_consts[55])))
	bPa = m.Env.PyDict_SetItem(m, d2, bO8, bO9)
	a = m.M
	if bPa < 0 {
		goto bp
	}
	xT = m.G1
	Is = 0
	bPb = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[598])))
	bPc = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[91])))
	bPd = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[1])))
	bPe = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[599])))
	It = Fn8880(m, xT+862992, Is, bPb, Is, bPc, bPd, bPe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = It
	if It == Is {
		goto bp
	}
	bPf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, It)
	a = m.M
	bPg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(bPg)+76)) = d2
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
	bPh = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	bPi = m.G9
	bPj = m.G1
	aGI = *(*int32)(unsafe.Add(a, uint32(bPj)+uint32(_consts[198])))
	aGJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bPh != bPi {
		goto Fb
	}
	bPk = m.Env.PyDict_SetItem(m, aQ, aGI, aGJ)
	a = m.M
	aGK = bPk
Fc:
	if 0 <= aGK {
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
	bPl = m.Env.PyObject_SetItem(m, aQ, aGI, aGJ)
	a = m.M
	aGK = bPl
	goto Fc
Fd:
	Iu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aGL = *(*int32)(unsafe.Add(a, uint32(Iu)))
	if 1073741823 < aGL {
		goto r6
	}
	aGM = aGL + -1
	*(*int32)(unsafe.Add(a, uint32(Iu))) = aGM
	if aGM != 0 {
		goto r6
	}
	m.Env.X_Py_Dealloc(m, Iu)
	a = m.M
r6:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aGN = m.G1
	bPm = *(*int32)(unsafe.Add(a, uint32(aGN)+uint32(_consts[27])))
	bPn = *(*int32)(unsafe.Add(a, uint32(aGN)+uint32(_consts[4])))
	bPo = m.G8
	Iv = Fn8881(m, bPo, bPm, bPn, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Iv
	if Iv == 0 {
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
	bPp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Iv)
	a = m.M
	xV = 2941
	bPq = m.G1
	bPr = *(*int32)(unsafe.Add(a, uint32(bPq)+uint32(_consts[17])))
	is = Fn8875(m, bPr)
	a = m.M
	if is == 0 {
		aM0 = aQ
		aM1 = xV
		goto g8
	}
	bPs = m.G1
	aGO = *(*int32)(unsafe.Add(a, uint32(bPs)+uint32(_consts[101])))
	bPt = *(*int32)(unsafe.Add(a, uint32(is)+4))
	aGP = *(*int32)(unsafe.Add(a, uint32(bPt)+72))
	if aGP == 0 {
		goto Fe
	}
	bPu = m.T0[aGP].(func(*base.Module, int32, int32) int32)(m, is, aGO)
	a = m.M
	lk = bPu
Ff:
	if lk != 0 {
		goto Fg
	}
	Jq = aQ
	Jr = is
	Js = 0
	Jt = xV
	goto cG
Fe:
	bPv = m.Env.PyObject_GetAttr(m, is, aGO)
	a = m.M
	lk = bPv
	goto Ff
Fg:
	aGQ = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < aGQ {
		goto r7
	}
	aGR = aGQ + -1
	*(*int32)(unsafe.Add(a, uint32(is))) = aGR
	if aGR != 0 {
		goto r7
	}
	m.Env.X_Py_Dealloc(m, is)
	a = m.M
r7:
	aGS = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aGS
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aGS
	Iw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Iw
	bPw = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(bPw)+uint32(_consts[600])))
	if ll == 0 {
		it = aQ
		iu = Iw
		iv = lk
		iw = xV
		goto Q
	}
	aGT = *(*int32)(unsafe.Add(a, uint32(ll)))
	if 1073741823 < aGT {
		goto Fh
	}
	*(*int32)(unsafe.Add(a, uint32(ll))) = aGT + 1
Fh:
	xW = m.Env.PyObject_Vectorcall(m, lk, b+68, int32(-2147483648), ll)
	a = m.M
	aGU = *(*int32)(unsafe.Add(a, uint32(ll)))
	if 1073741823 < aGU {
		goto r8
	}
	aGV = aGU + -1
	*(*int32)(unsafe.Add(a, uint32(ll))) = aGV
	if aGV != 0 {
		goto r8
	}
	m.Env.X_Py_Dealloc(m, ll)
	a = m.M
r8:
	aGW = *(*int32)(unsafe.Add(a, uint32(lk)))
	if 1073741823 < aGW {
		goto r9
	}
	aGX = aGW + -1
	*(*int32)(unsafe.Add(a, uint32(lk))) = aGX
	if aGX != 0 {
		goto r9
	}
	m.Env.X_Py_Dealloc(m, lk)
	a = m.M
r9:
	if xW != 0 {
		goto uA
	}
	it = aQ
	iu = Iw
	iv = 0
	iw = xV
	goto Q
ha:
	Bo = 0
	bz = aMY
	bA = Bo
	bB = Bo
	bC = aMZ
	bD = Bo
	bE = Bo
	goto m
uB:
	aG3 = *(*int32)(unsafe.Add(a, uint32(q6)))
	if 1073741823 < aG3 {
		goto sa
	}
	aG4 = aG3 + -1
	*(*int32)(unsafe.Add(a, uint32(q6))) = aG4
	if aG4 != 0 {
		goto sa
	}
	m.Env.X_Py_Dealloc(m, q6)
	a = m.M
sa:
	Ix = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aG5 = *(*int32)(unsafe.Add(a, uint32(Ix)))
	if 1073741823 < aG5 {
		goto sb
	}
	aG6 = aG5 + -1
	*(*int32)(unsafe.Add(a, uint32(Ix))) = aG6
	if aG6 != 0 {
		goto sb
	}
	m.Env.X_Py_Dealloc(m, Ix)
	a = m.M
sb:
	aG7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG7
	aG8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < aG8 {
		goto sc
	}
	aG9 = aG8 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aG9
	if aG9 != 0 {
		goto sc
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
sc:
	Ba = m.G1
	bPB = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[4])))
	aHa = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[601])))
	bPC = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[91])))
	bPD = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[602])))
	ae = Fn8879(m, 0, bPB, aHa, aHa, bPC, bPD)
	a = m.M
	if ae == 0 {
		cp = o
		cq = 3024
		cr = aG7
		goto t
	}
	Iy = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Iy
	if Iy == 0 {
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
	aHb = m.G1
	bPE = *(*int32)(unsafe.Add(a, uint32(aHb)+uint32(_consts[603])))
	bPF = *(*int32)(unsafe.Add(a, uint32(aHb)+uint32(_consts[604])))
	bPG = m.Env.PyDict_SetItem(m, Iy, bPE, bPF)
	a = m.M
	if bPG < 0 {
		goto av
	}
	aHc = m.G1
	bPH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bPI = *(*int32)(unsafe.Add(a, uint32(aHc)+uint32(_consts[605])))
	bPJ = *(*int32)(unsafe.Add(a, uint32(aHc)+uint32(_consts[606])))
	bPK = m.Env.PyDict_SetItem(m, bPH, bPI, bPJ)
	a = m.M
	if bPK < 0 {
		goto av
	}
	aHd = m.G1
	bPL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bPM = *(*int32)(unsafe.Add(a, uint32(aHd)+uint32(_consts[607])))
	bPN = *(*int32)(unsafe.Add(a, uint32(aHd)+uint32(_consts[606])))
	bPO = m.Env.PyDict_SetItem(m, bPL, bPM, bPN)
	a = m.M
	if bPO < 0 {
		goto av
	}
	aHe = m.G1
	bPP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bPQ = *(*int32)(unsafe.Add(a, uint32(aHe)+uint32(_consts[608])))
	bPR = *(*int32)(unsafe.Add(a, uint32(aHe)+uint32(_consts[609])))
	bPS = m.Env.PyDict_SetItem(m, bPP, bPQ, bPR)
	a = m.M
	if bPS < 0 {
		goto av
	}
	bPT = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bPU = m.G9
	bPV = m.G1
	aHf = *(*int32)(unsafe.Add(a, uint32(bPV)+uint32(_consts[95])))
	aHg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bPT != bPU {
		goto Fi
	}
	bPW = m.Env.PyDict_SetItem(m, ae, aHf, aHg)
	a = m.M
	aHh = bPW
Fj:
	if aHh < 0 {
		goto av
	}
	Iz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aHi = *(*int32)(unsafe.Add(a, uint32(Iz)))
	if 1073741823 < aHi {
		goto sd
	}
	aHj = aHi + -1
	*(*int32)(unsafe.Add(a, uint32(Iz))) = aHj
	if aHj != 0 {
		goto sd
	}
	m.Env.X_Py_Dealloc(m, Iz)
	a = m.M
sd:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	bPY = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bPZ = m.G9
	bP0 = m.G1
	aHk = *(*int32)(unsafe.Add(a, uint32(bP0)+uint32(_consts[605])))
	if bPY != bPZ {
		goto Fk
	}
	bP1 = m.G5
	bP2 = m.Env.PyDict_SetItem(m, ae, aHk, bP1)
	a = m.M
	aHl = bP2
Fl:
	if 0 <= aHl {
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
	e = aMV
	f = aMW
	g = 3024
	h = aMX
	i = Bn
	j = Bn
	k = Bn
	l = Bn
	goto a
av:
	Jp = 0
	aMV = Jp
	aMW = Jp
	aMX = Jp
	goto se
Fi:
	bPX = m.Env.PyObject_SetItem(m, ae, aHf, aHg)
	a = m.M
	aHh = bPX
	goto Fj
Fk:
	bP3 = m.G5
	bP4 = m.Env.PyObject_SetItem(m, ae, aHk, bP3)
	a = m.M
	aHl = bP4
	goto Fl
Fm:
	bP5 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bP6 = m.G9
	bP7 = m.G1
	aHm = *(*int32)(unsafe.Add(a, uint32(bP7)+uint32(_consts[607])))
	if bP5 != bP6 {
		goto Fn
	}
	bP8 = m.G5
	bP9 = m.Env.PyDict_SetItem(m, ae, aHm, bP8)
	a = m.M
	aHn = bP9
Fo:
	if 0 <= aHn {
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
	bQa = m.G5
	bQb = m.Env.PyObject_SetItem(m, ae, aHm, bQa)
	a = m.M
	aHn = bQb
	goto Fo
Fp:
	bQc = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bQd = m.G9
	bQe = m.G1
	aHo = *(*int32)(unsafe.Add(a, uint32(bQe)+uint32(_consts[608])))
	if bQc != bQd {
		goto Fq
	}
	bQf = m.G5
	bQg = m.Env.PyDict_SetItem(m, ae, aHo, bQf)
	a = m.M
	aHp = bQg
Fr:
	if 0 <= aHp {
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
	bQh = m.G5
	bQi = m.Env.PyObject_SetItem(m, ae, aHo, bQh)
	a = m.M
	aHp = bQi
	goto Fr
Fs:
	IA = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = IA
	if IA == 0 {
		goto aw
	}
	aHq = m.G1
	bQj = *(*int32)(unsafe.Add(a, uint32(aHq)+uint32(_consts[597])))
	bQk = *(*int32)(unsafe.Add(a, uint32(aHq)+uint32(_consts[205])))
	bQl = m.Env.PyDict_SetItem(m, IA, bQj, bQk)
	a = m.M
	if bQl < 0 {
		goto aw
	}
	aHr = m.G1
	bQm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bQn = *(*int32)(unsafe.Add(a, uint32(aHr)+uint32(_consts[194])))
	bQo = *(*int32)(unsafe.Add(a, uint32(aHr)+uint32(_consts[74])))
	bQp = m.Env.PyDict_SetItem(m, bQm, bQn, bQo)
	a = m.M
	if bQp < 0 {
		goto aw
	}
	aHs = m.G1
	bQq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bQr = *(*int32)(unsafe.Add(a, uint32(aHs)+uint32(_consts[96])))
	bQs = *(*int32)(unsafe.Add(a, uint32(aHs)+uint32(_consts[55])))
	bQt = m.Env.PyDict_SetItem(m, bQq, bQr, bQs)
	a = m.M
	if bQt < 0 {
		goto aw
	}
	xX = m.G1
	IB = 0
	bQu = *(*int32)(unsafe.Add(a, uint32(xX)+uint32(_consts[610])))
	bQv = *(*int32)(unsafe.Add(a, uint32(xX)+uint32(_consts[91])))
	bQw = *(*int32)(unsafe.Add(a, uint32(xX)+uint32(_consts[1])))
	bQx = *(*int32)(unsafe.Add(a, uint32(xX)+uint32(_consts[611])))
	fV = Fn8880(m, xX+863008, IB, bQu, IB, bQv, bQw, bQx)
	a = m.M
	if fV == IB {
		goto aw
	}
	bQy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fV)
	a = m.M
	IC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(fV)+76)) = IC
	aHt = *(*int32)(unsafe.Add(a, uint32(IC)))
	if 1073741823 < aHt {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(IC))) = aHt + 1
	ID = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aHu = *(*int32)(unsafe.Add(a, uint32(ID)))
	if 1073741823 < aHu {
		goto ea
	}
	aHv = aHu + -1
	*(*int32)(unsafe.Add(a, uint32(ID))) = aHv
	if aHv != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, ID)
	a = m.M
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	bQz = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bQA = m.G9
	bQB = m.G1
	aHw = *(*int32)(unsafe.Add(a, uint32(bQB)+uint32(_consts[198])))
	if bQz != bQA {
		goto Ft
	}
	bQC = m.Env.PyDict_SetItem(m, ae, aHw, fV)
	a = m.M
	aHx = bQC
Fu:
	if 0 <= aHx {
		goto Fv
	}
	aHy = 0
	aMS = aHy
	aMT = aHy
	aMU = fV
Fw:
	Bm = 0
	c = ae
	d = b
	e = aMS
	f = aMT
	g = 3108
	h = aMU
	i = Bm
	j = Bm
	k = Bm
	l = Bm
	goto a
aw:
	Jo = 0
	aMS = Jo
	aMT = Jo
	aMU = Jo
	goto Fw
Ft:
	bQD = m.Env.PyObject_SetItem(m, ae, aHw, fV)
	a = m.M
	aHx = bQD
	goto Fu
Fv:
	aHz = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < aHz {
		goto sf
	}
	aHA = aHz + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = aHA
	if aHA != 0 {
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
	aHB = m.G1
	bQE = *(*int32)(unsafe.Add(a, uint32(aHB)+uint32(_consts[612])))
	bQF = *(*int32)(unsafe.Add(a, uint32(aHB)+uint32(_consts[195])))
	bQG = m.Env.PyDict_SetItem(m, cS, bQE, bQF)
	a = m.M
	if bQG < 0 {
		goto ax
	}
	aHC = m.G1
	bQH = *(*int32)(unsafe.Add(a, uint32(aHC)+uint32(_consts[194])))
	bQI = *(*int32)(unsafe.Add(a, uint32(aHC)+uint32(_consts[613])))
	bQJ = m.Env.PyDict_SetItem(m, cS, bQH, bQI)
	a = m.M
	if bQJ < 0 {
		goto ax
	}
	aHD = m.G1
	bQK = *(*int32)(unsafe.Add(a, uint32(aHD)+uint32(_consts[614])))
	bQL = *(*int32)(unsafe.Add(a, uint32(aHD)+uint32(_consts[615])))
	bQM = m.Env.PyDict_SetItem(m, cS, bQK, bQL)
	a = m.M
	if bQM < 0 {
		goto ax
	}
	aHE = m.G1
	bQN = *(*int32)(unsafe.Add(a, uint32(aHE)+uint32(_consts[96])))
	bQO = *(*int32)(unsafe.Add(a, uint32(aHE)+uint32(_consts[616])))
	bQP = m.Env.PyDict_SetItem(m, cS, bQN, bQO)
	a = m.M
	if bQP < 0 {
		goto ax
	}
	xY = m.G1
	IE = 0
	bQQ = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[617])))
	bQR = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[91])))
	bQS = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[1])))
	bQT = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[618])))
	IF = Fn8880(m, xY+863024, IE, bQQ, IE, bQR, bQS, bQT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = IF
	if IF == IE {
		goto ax
	}
	bQU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, IF)
	a = m.M
	bQV = m.G1
	aHF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	IG = *(*int32)(unsafe.Add(a, uint32(bQV)+uint32(_consts[619])))
	*(*int32)(unsafe.Add(a, uint32(aHF)+64)) = IG
	aHG = *(*int32)(unsafe.Add(a, uint32(IG)))
	if 1073741823 < aHG {
		aHH = aHF
		goto Fx
	}
	*(*int32)(unsafe.Add(a, uint32(IG))) = aHG + 1
	bQW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aHH = bQW
Fx:
	*(*int32)(unsafe.Add(a, uint32(aHH)+76)) = cS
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
	bQX = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bQY = m.G9
	bQZ = m.G1
	aHI = *(*int32)(unsafe.Add(a, uint32(bQZ)+uint32(_consts[620])))
	aHJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bQX != bQY {
		goto Fy
	}
	bQ0 = m.Env.PyDict_SetItem(m, ae, aHI, aHJ)
	a = m.M
	aHK = bQ0
Fz:
	if 0 <= aHK {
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
	bQ1 = m.Env.PyObject_SetItem(m, ae, aHI, aHJ)
	a = m.M
	aHK = bQ1
	goto Fz
FA:
	IH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aHL = *(*int32)(unsafe.Add(a, uint32(IH)))
	if 1073741823 < aHL {
		goto sg
	}
	aHM = aHL + -1
	*(*int32)(unsafe.Add(a, uint32(IH))) = aHM
	if aHM != 0 {
		goto sg
	}
	m.Env.X_Py_Dealloc(m, IH)
	a = m.M
sg:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aHN = m.G1
	bQ2 = *(*int32)(unsafe.Add(a, uint32(aHN)+uint32(_consts[601])))
	bQ3 = *(*int32)(unsafe.Add(a, uint32(aHN)+uint32(_consts[4])))
	bQ4 = m.G8
	II = Fn8881(m, bQ4, bQ2, bQ3, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = II
	if II == 0 {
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
	bQ5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, II)
	a = m.M
	x0 = 3023
	bQ6 = m.G1
	bQ7 = *(*int32)(unsafe.Add(a, uint32(bQ6)+uint32(_consts[17])))
	ix = Fn8875(m, bQ7)
	a = m.M
	if ix == 0 {
		aM0 = ae
		aM1 = x0
		goto g8
	}
	bQ8 = m.G1
	aHO = *(*int32)(unsafe.Add(a, uint32(bQ8)+uint32(_consts[101])))
	bQ9 = *(*int32)(unsafe.Add(a, uint32(ix)+4))
	aHP = *(*int32)(unsafe.Add(a, uint32(bQ9)+72))
	if aHP == 0 {
		goto FB
	}
	bRa = m.T0[aHP].(func(*base.Module, int32, int32) int32)(m, ix, aHO)
	a = m.M
	lt = bRa
FC:
	if lt != 0 {
		goto FD
	}
	Jq = ae
	Jr = ix
	Js = 0
	Jt = x0
	goto cG
FB:
	bRb = m.Env.PyObject_GetAttr(m, ix, aHO)
	a = m.M
	lt = bRb
	goto FC
FD:
	aHQ = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < aHQ {
		goto sh
	}
	aHR = aHQ + -1
	*(*int32)(unsafe.Add(a, uint32(ix))) = aHR
	if aHR != 0 {
		goto sh
	}
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
sh:
	aHS = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aHS
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aHS
	IJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = IJ
	bRc = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(bRc)+uint32(_consts[600])))
	if lu == 0 {
		Ky = ae
		Kz = 0
		KA = IJ
		KB = x0
		KC = lt
		goto ch
	}
	aHT = *(*int32)(unsafe.Add(a, uint32(lu)))
	if 1073741823 < aHT {
		goto FE
	}
	*(*int32)(unsafe.Add(a, uint32(lu))) = aHT + 1
FE:
	x1 = m.Env.PyObject_Vectorcall(m, lt, b+68, int32(-2147483648), lu)
	a = m.M
	aHU = *(*int32)(unsafe.Add(a, uint32(lu)))
	if 1073741823 < aHU {
		goto si
	}
	aHV = aHU + -1
	*(*int32)(unsafe.Add(a, uint32(lu))) = aHV
	if aHV != 0 {
		goto si
	}
	m.Env.X_Py_Dealloc(m, lu)
	a = m.M
si:
	aHW = *(*int32)(unsafe.Add(a, uint32(lt)))
	if 1073741823 < aHW {
		goto sj
	}
	aHX = aHW + -1
	*(*int32)(unsafe.Add(a, uint32(lt))) = aHX
	if aHX != 0 {
		goto sj
	}
	m.Env.X_Py_Dealloc(m, lt)
	a = m.M
sj:
	if x1 == 0 {
		aHY = 0
		Ky = ae
		Kz = aHY
		KA = IJ
		KB = x0
		KC = aHY
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bRd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bRd
	q7 = Fn8876(m, x1, b+68, -2147483647)
	a = m.M
	aHZ = *(*int32)(unsafe.Add(a, uint32(x1)))
	if 1073741823 < aHZ {
		goto sk
	}
	aH0 = aHZ + -1
	*(*int32)(unsafe.Add(a, uint32(x1))) = aH0
	if aH0 != 0 {
		goto sk
	}
	m.Env.X_Py_Dealloc(m, x1)
	a = m.M
sk:
	if q7 == 0 {
		aMY = ae
		aMZ = x0
		goto ha
	}
	aH1 = m.G1
	bRe = *(*int32)(unsafe.Add(a, uint32(aH1)+uint32(_consts[1])))
	bRf = *(*int32)(unsafe.Add(a, uint32(aH1)+uint32(_consts[601])))
	bRg = m.Env.PyDict_SetItem(m, bRe, bRf, q7)
	a = m.M
	if !(0 <= bRg) {
		aH2 = 0
		aMV = aH2
		aMW = aH2
		aMX = q7
		goto se
	}
	aH3 = *(*int32)(unsafe.Add(a, uint32(q7)))
	if 1073741823 < aH3 {
		goto sl
	}
	aH4 = aH3 + -1
	*(*int32)(unsafe.Add(a, uint32(q7))) = aH4
	if aH4 != 0 {
		goto sl
	}
	m.Env.X_Py_Dealloc(m, q7)
	a = m.M
sl:
	IK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aH5 = *(*int32)(unsafe.Add(a, uint32(IK)))
	if 1073741823 < aH5 {
		goto sm
	}
	aH6 = aH5 + -1
	*(*int32)(unsafe.Add(a, uint32(IK))) = aH6
	if aH6 != 0 {
		goto sm
	}
	m.Env.X_Py_Dealloc(m, IK)
	a = m.M
sm:
	aH7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aH7
	aH8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aH8 {
		goto sn
	}
	aH9 = aH8 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = aH9
	if aH9 != 0 {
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
		a7 = aH7
		goto j
	}
	bRh = m.G24
	bRi = m.Env.PySet_Add(m, cb, bRh)
	a = m.M
	if bRi < 0 {
		goto ay
	}
	bRj = m.G25
	bRk = m.Env.PySet_Add(m, cb, bRj)
	a = m.M
	if bRk < 0 {
		goto ay
	}
	bRl = m.G26
	bRm = m.Env.PySet_Add(m, cb, bRl)
	a = m.M
	if bRm < 0 {
		goto ay
	}
	bRn = m.G42
	bRo = m.Env.PySet_Add(m, cb, bRn)
	a = m.M
	if bRo < 0 {
		goto ay
	}
	bRp = m.G28
	bRq = m.Env.PySet_Add(m, cb, bRp)
	a = m.M
	if bRq < 0 {
		goto ay
	}
	bRr = m.G9
	bRs = m.Env.PySet_Add(m, cb, bRr)
	a = m.M
	if bRs < 0 {
		goto ec
	}
	bRt = m.G5
	bRu = *(*int32)(unsafe.Add(a, uint32(bRt)+4))
	bRv = m.Env.PySet_Add(m, cb, bRu)
	a = m.M
	if bRv < 0 {
		goto ec
	}
	aIa = m.G1
	bRw = *(*int32)(unsafe.Add(a, uint32(aIa)+uint32(_consts[1])))
	bRx = *(*int32)(unsafe.Add(a, uint32(aIa)+uint32(_consts[621])))
	bRy = m.Env.PyDict_SetItem(m, bRw, bRx, cb)
	a = m.M
	if bRy < 0 {
		goto ec
	}
	aIb = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < aIb {
		goto so
	}
	aIc = aIb + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = aIc
	if aIc != 0 {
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
	aId = m.G1
	bRz = *(*int32)(unsafe.Add(a, uint32(aId)+uint32(_consts[622])))
	bRA = *(*int32)(unsafe.Add(a, uint32(aId)+uint32(_consts[205])))
	bRB = m.Env.PyDict_SetItem(m, fW, bRz, bRA)
	a = m.M
	if bRB < 0 {
		goto ed
	}
	aIe = m.G1
	bRC = *(*int32)(unsafe.Add(a, uint32(aIe)+uint32(_consts[96])))
	bRD = *(*int32)(unsafe.Add(a, uint32(aIe)+uint32(_consts[123])))
	bRE = m.Env.PyDict_SetItem(m, fW, bRC, bRD)
	a = m.M
	if bRE < 0 {
		goto ed
	}
	x2 = m.G1
	IL = 0
	bRF = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[623])))
	bRG = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[91])))
	bRH = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[1])))
	bRI = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[624])))
	IM = Fn8880(m, x2+863040, IL, bRF, IL, bRG, bRH, bRI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = IM
	if IM == IL {
		goto ed
	}
	bRJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, IM)
	a = m.M
	bRK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(bRK)+76)) = fW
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
	aIf = 0
	aIg = m.G1
	bRL = *(*int32)(unsafe.Add(a, uint32(aIg)+uint32(_consts[1])))
	bRM = *(*int32)(unsafe.Add(a, uint32(aIg)+uint32(_consts[623])))
	bRN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bRO = m.Env.PyDict_SetItem(m, bRL, bRM, bRN)
	a = m.M
	if aIf <= bRO {
		goto FG
	}
	a5 = o
	a6 = 3212
	a7 = aIf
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
	IN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aIh = *(*int32)(unsafe.Add(a, uint32(IN)))
	if 1073741823 < aIh {
		goto sp
	}
	aIi = aIh + -1
	*(*int32)(unsafe.Add(a, uint32(IN))) = aIi
	if aIi != 0 {
		goto sp
	}
	m.Env.X_Py_Dealloc(m, IN)
	a = m.M
sp:
	q8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q8
	IO = m.G1
	bRP = *(*int32)(unsafe.Add(a, uint32(IO)+uint32(_consts[4])))
	aIj = *(*int32)(unsafe.Add(a, uint32(IO)+uint32(_consts[625])))
	bRQ = *(*int32)(unsafe.Add(a, uint32(IO)+uint32(_consts[91])))
	aIk = Fn8879(m, q8, bRP, aIj, aIj, bRQ, q8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aIk
	aIl = 3233
	if aIk == q8 {
		aMP = aIl
		aMQ = q8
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
	aMR = 0
	y6 = aMR
	y7 = o
	y8 = aMR
	y9 = aMP
	za = aMQ
	goto ae
FH:
	aIm = m.G1
	bRR = *(*int32)(unsafe.Add(a, uint32(aIm)+uint32(_consts[597])))
	bRS = *(*int32)(unsafe.Add(a, uint32(aIm)+uint32(_consts[205])))
	bRT = m.Env.PyDict_SetItem(m, d3, bRR, bRS)
	a = m.M
	if bRT < 0 {
		goto bs
	}
	aIn = m.G1
	bRU = *(*int32)(unsafe.Add(a, uint32(aIn)+uint32(_consts[194])))
	bRV = *(*int32)(unsafe.Add(a, uint32(aIn)+uint32(_consts[74])))
	bRW = m.Env.PyDict_SetItem(m, d3, bRU, bRV)
	a = m.M
	if bRW < 0 {
		goto bs
	}
	aIo = m.G1
	bRX = *(*int32)(unsafe.Add(a, uint32(aIo)+uint32(_consts[96])))
	bRY = *(*int32)(unsafe.Add(a, uint32(aIo)+uint32(_consts[55])))
	bRZ = m.Env.PyDict_SetItem(m, d3, bRX, bRY)
	a = m.M
	if bRZ < 0 {
		goto bs
	}
	x4 = m.G1
	bR0 = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[626])))
	aIp = 0
	bR1 = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[91])))
	bR2 = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[1])))
	bR3 = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[627])))
	iy = Fn8880(m, x4+863056, 2, bR0, aIp, bR1, bR2, bR3)
	a = m.M
	if iy == aIp {
		goto bs
	}
	bR4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iy)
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
	lv = Fn8883(m, iy)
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
	aIq = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < aIq {
		goto sr
	}
	aIr = aIq + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = aIr
	if aIr != 0 {
		goto sr
	}
	m.Env.X_Py_Dealloc(m, iy)
	a = m.M
sr:
	IP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bR5 = *(*int32)(unsafe.Add(a, uint32(IP)+4))
	bR6 = m.G9
	bR7 = m.G1
	aIs = *(*int32)(unsafe.Add(a, uint32(bR7)+uint32(_consts[198])))
	if bR5 != bR6 {
		goto FJ
	}
	bR8 = m.Env.PyDict_SetItem(m, IP, aIs, lv)
	a = m.M
	aIt = bR8
FK:
	if 0 <= aIt {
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
	bR9 = m.Env.PyObject_SetItem(m, IP, aIs, lv)
	a = m.M
	aIt = bR9
	goto FK
FL:
	aIu = *(*int32)(unsafe.Add(a, uint32(lv)))
	if 1073741823 < aIu {
		goto ss
	}
	aIv = aIu + -1
	*(*int32)(unsafe.Add(a, uint32(lv))) = aIv
	if aIv != 0 {
		goto ss
	}
	m.Env.X_Py_Dealloc(m, lv)
	a = m.M
ss:
	aIw = m.G1
	bSa = *(*int32)(unsafe.Add(a, uint32(aIw)+uint32(_consts[4])))
	bSb = *(*int32)(unsafe.Add(a, uint32(aIw)+uint32(_consts[625])))
	bSc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bSd = m.G8
	lx = Fn8881(m, bSd, bSb, bSa, bSc)
	a = m.M
	if lx == 0 {
		aMO = aIl
		goto st
	}
	bSe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lx)
	a = m.M
	aIx = m.G1
	bSf = *(*int32)(unsafe.Add(a, uint32(aIx)+uint32(_consts[1])))
	bSg = *(*int32)(unsafe.Add(a, uint32(aIx)+uint32(_consts[625])))
	bSh = m.Env.PyDict_SetItem(m, bSf, bSg, lx)
	a = m.M
	if 0 <= bSh {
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
	a6 = aMO
	a7 = 0
	goto j
FM:
	aIy = *(*int32)(unsafe.Add(a, uint32(lx)))
	if 1073741823 < aIy {
		goto su
	}
	aIz = aIy + -1
	*(*int32)(unsafe.Add(a, uint32(lx))) = aIz
	if aIz != 0 {
		goto su
	}
	m.Env.X_Py_Dealloc(m, lx)
	a = m.M
su:
	IQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aIA = *(*int32)(unsafe.Add(a, uint32(IQ)))
	if 1073741823 < aIA {
		goto sv
	}
	aIB = aIA + -1
	*(*int32)(unsafe.Add(a, uint32(IQ))) = aIB
	if aIB != 0 {
		goto sv
	}
	m.Env.X_Py_Dealloc(m, IQ)
	a = m.M
sv:
	aIC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aIC
	bSi = m.G1
	bSj = *(*int32)(unsafe.Add(a, uint32(bSi)+uint32(_consts[40])))
	iz = Fn8875(m, bSj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iz
	aID = 3240
	if iz == aIC {
		aM = o
		aN = aID
		goto g
	}
	bSk = m.G22
	if iz == bSk {
		goto sw
	}
	bSl = m.G21
	if iz == bSl {
		goto sw
	}
	bSm = m.G5
	if iz != bSm {
		goto FN
	}
sw:
	bSn = m.G22
	Bb = iz
	aIF = base.B2i32(iz != bSn)
FO:
	aIG = *(*int32)(unsafe.Add(a, uint32(Bb)))
	if 1073741823 < aIG {
		goto sx
	}
	aIH = aIG + -1
	*(*int32)(unsafe.Add(a, uint32(Bb))) = aIH
	if aIH != 0 {
		goto sx
	}
	m.Env.X_Py_Dealloc(m, Bb)
	a = m.M
sx:
	Bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Bc
	if aIF != 0 {
		goto FP
	}
	IR = m.G1
	bSp = *(*int32)(unsafe.Add(a, uint32(IR)+uint32(_consts[1])))
	bSq = *(*int32)(unsafe.Add(a, uint32(IR)+uint32(_consts[628])))
	bSr = *(*int32)(unsafe.Add(a, uint32(IR)+uint32(_consts[629])))
	bSs = m.Env.PyDict_SetItem(m, bSp, bSq, bSr)
	a = m.M
	if 0 <= bSs {
		goto sy
	}
	a5 = o
	a6 = 3242
	a7 = Bc
	goto j
FN:
	aIE = m.Env.PyObject_IsTrue(m, iz)
	a = m.M
	if aIE < 0 {
		aM = o
		aN = aID
		goto g
	}
	bSo = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Bb = bSo
	aIF = base.B2i32(aIE == 0)
	goto FO
sz:
	yy = aML
	yz = af
	yA = aMM
	yB = ad
	yC = 0
	yD = aMN
	goto an
sA:
	aML = aMJ
	aMM = aMK
	aMN = 0
	goto sz
sB:
	Jn = 0
	aV = Jn
	aW = Jn
	aX = af
	aY = lz
	aZ = 3290
	a0 = ad
	a1 = fX
	a2 = Jn
	goto i
sC:
	aMI = 0
	D = aMF
	E = aMI
	A = af
	F = rd
	G = aMI
	H = aMG
	I = ad
	J = aMH
	K = fY
	L = cT
	goto c
sD:
	aME = 0
	aMF = aME
	aMG = 3291
	aMH = aME
	goto sC
sE:
	lU = aMz
	lV = aMA
	lW = af
	lX = aMB
	lY = ad
	lZ = 0
	l1 = aMC
	l2 = aMD
	goto S
sF:
	aMy = 0
	yy = aMy
	yz = af
	yA = 3292
	yB = ad
	yC = iA
	yD = aMy
	goto an
sG:
	Jm = 0
	D = aMv
	E = Jm
	A = af
	F = iB
	G = Jm
	H = aMw
	I = ad
	J = Jm
	K = aMx
	L = rm
	goto c
eg:
	aMu = 0
	aMv = aMu
	aMw = 3293
	aMx = aMu
	goto sG
eh:
	aML = 0
	aMM = 3294
	aMN = fZ
	goto sz
sH:
	aV = aMq
	aW = aMr
	aX = af
	aY = 0
	aZ = aMs
	a0 = ad
	a1 = iC
	a2 = aMt
	goto i
sI:
	aV = aMn
	aW = 0
	aX = af
	aY = lA
	aZ = aMo
	a0 = ad
	a1 = iC
	a2 = aMp
	goto i
sJ:
	aMm = 0
	aMn = aMm
	aMo = 3295
	aMp = aMm
	goto sI
ei:
	Ld = 0
	Le = af
	Lf = 3296
	Lg = ad
	Lh = lB
	Li = f0
	goto bX
sy:
	aKM = 0
	I6 = m.G1
	bTD = *(*int32)(unsafe.Add(a, uint32(I6)+uint32(_consts[4])))
	aKN = *(*int32)(unsafe.Add(a, uint32(I6)+uint32(_consts[630])))
	bTE = *(*int32)(unsafe.Add(a, uint32(I6)+uint32(_consts[91])))
	aKO = Fn8879(m, aKM, bTD, aKN, aKN, bTE, aKM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aKO
	if aKO != 0 {
		goto FQ
	}
	aE = 0
	aF = o
	aG = 3307
	goto f
FP:
	IS = 3287
	bSt = m.G1
	bSu = *(*int32)(unsafe.Add(a, uint32(bSt)+uint32(_consts[61])))
	ad = Fn8875(m, bSu)
	a = m.M
	if ad == 0 {
		aMP = IS
		aMQ = Bc
		goto sq
	}
	bSv = m.G1
	bSw = *(*int32)(unsafe.Add(a, uint32(bSv)+uint32(_consts[41])))
	af = Fn8875(m, bSw)
	a = m.M
	if af == 0 {
		LQ = o
		LR = 3289
		LS = Bc
		LT = ad
		goto bM
	}
	bSx = m.G1
	bSy = *(*int32)(unsafe.Add(a, uint32(bSx)+uint32(_consts[41])))
	fX = Fn8875(m, bSy)
	a = m.M
	if fX == 0 {
		aMJ = 0
		aMK = 3290
		goto sA
	}
	bSz = m.G1
	bSA = *(*int32)(unsafe.Add(a, uint32(bSz)+uint32(_consts[628])))
	bSB = m.G28
	lz = Fn8882(m, bSB, bSA)
	a = m.M
	if lz == 0 {
		aII = 0
		yy = aII
		yz = af
		yA = 3290
		yB = ad
		yC = fX
		yD = aII
		goto an
	}
	bSC = m.G1
	bSD = *(*int32)(unsafe.Add(a, uint32(bSC)+uint32(_consts[27])))
	x6 = Fn8875(m, bSD)
	a = m.M
	if x6 == 0 {
		goto sB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bSE = m.G1
	bSF = *(*int32)(unsafe.Add(a, uint32(bSE)+uint32(_consts[631])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bSF
	ra = Fn8876(m, x6, b+68, -2147483647)
	a = m.M
	aIJ = *(*int32)(unsafe.Add(a, uint32(x6)))
	if 1073741823 < aIJ {
		goto sK
	}
	aIK = aIJ + -1
	*(*int32)(unsafe.Add(a, uint32(x6))) = aIK
	if aIK != 0 {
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
	aIL = *(*int32)(unsafe.Add(a, uint32(lz)))
	if 1073741823 < aIL {
		goto sL
	}
	aIM = aIL + -1
	*(*int32)(unsafe.Add(a, uint32(lz))) = aIM
	if aIM != 0 {
		goto sL
	}
	m.Env.X_Py_Dealloc(m, lz)
	a = m.M
sL:
	aIN = *(*int32)(unsafe.Add(a, uint32(ra)))
	if 1073741823 < aIN {
		goto sM
	}
	aIO = aIN + -1
	*(*int32)(unsafe.Add(a, uint32(ra))) = aIO
	if aIO != 0 {
		goto sM
	}
	m.Env.X_Py_Dealloc(m, ra)
	a = m.M
sM:
	cT = Fn8882(m, fX, rb)
	a = m.M
	if cT == 0 {
		IT = 0
		aV = IT
		aW = IT
		aX = af
		aY = IT
		aZ = 3290
		a0 = ad
		a1 = fX
		a2 = rb
		goto i
	}
	aIP = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < aIP {
		goto sN
	}
	aIQ = aIP + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = aIQ
	if aIQ != 0 {
		goto sN
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
sN:
	aIR = *(*int32)(unsafe.Add(a, uint32(rb)))
	if 1073741823 < aIR {
		goto sO
	}
	aIS = aIR + -1
	*(*int32)(unsafe.Add(a, uint32(rb))) = aIS
	if aIS != 0 {
		goto sO
	}
	m.Env.X_Py_Dealloc(m, rb)
	a = m.M
sO:
	bSG = m.G1
	bSH = *(*int32)(unsafe.Add(a, uint32(bSG)+uint32(_consts[41])))
	fY = Fn8875(m, bSH)
	a = m.M
	if fY == 0 {
		si = 0
		sj = af
		sk = 3291
		sl = ad
		sm = cT
		goto aa
	}
	bSI = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bSI
	bSJ = m.G1
	bSK = *(*int32)(unsafe.Add(a, uint32(bSJ)+uint32(_consts[628])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bSK
	rc = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if rc == 0 {
		Ld = 0
		Le = af
		Lf = 3291
		Lg = ad
		Lh = fY
		Li = cT
		goto bX
	}
	bSL = m.G9
	rd = Fn8882(m, bSL, rc)
	a = m.M
	if rd == 0 {
		aIT = 0
		lU = aIT
		lV = aIT
		lW = af
		lX = 3291
		lY = ad
		lZ = rc
		l1 = fY
		l2 = cT
		goto S
	}
	aIU = *(*int32)(unsafe.Add(a, uint32(rc)))
	if 1073741823 < aIU {
		goto sP
	}
	aIV = aIU + -1
	*(*int32)(unsafe.Add(a, uint32(rc))) = aIV
	if aIV != 0 {
		goto sP
	}
	m.Env.X_Py_Dealloc(m, rc)
	a = m.M
sP:
	bSM = m.G1
	bSN = *(*int32)(unsafe.Add(a, uint32(bSM)+uint32(_consts[27])))
	re = Fn8875(m, bSN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = re
	if re == 0 {
		goto sD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bSO = m.G1
	bSP = *(*int32)(unsafe.Add(a, uint32(bSO)+uint32(_consts[632])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bSP
	rf = Fn8876(m, re, b+68, -2147483647)
	a = m.M
	aIW = *(*int32)(unsafe.Add(a, uint32(re)))
	if 1073741823 < aIW {
		goto sQ
	}
	aIX = aIW + -1
	*(*int32)(unsafe.Add(a, uint32(re))) = aIX
	if aIX != 0 {
		goto sQ
	}
	m.Env.X_Py_Dealloc(m, re)
	a = m.M
sQ:
	aIY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aIY
	if rf == aIY {
		goto sD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = rf
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = rd
	rg = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rg
	if rg == 0 {
		aMF = 0
		aMG = 3291
		aMH = rf
		goto sC
	}
	aIZ = *(*int32)(unsafe.Add(a, uint32(rd)))
	if 1073741823 < aIZ {
		goto sR
	}
	aI0 = aIZ + -1
	*(*int32)(unsafe.Add(a, uint32(rd))) = aI0
	if aI0 != 0 {
		goto sR
	}
	m.Env.X_Py_Dealloc(m, rd)
	a = m.M
sR:
	aI1 = *(*int32)(unsafe.Add(a, uint32(rf)))
	if 1073741823 < aI1 {
		goto sS
	}
	aI2 = aI1 + -1
	*(*int32)(unsafe.Add(a, uint32(rf))) = aI2
	if aI2 != 0 {
		goto sS
	}
	m.Env.X_Py_Dealloc(m, rf)
	a = m.M
sS:
	rh = Fn8882(m, fY, rg)
	a = m.M
	if rh == 0 {
		aI3 = 0
		aMz = aI3
		aMA = aI3
		aMB = 3291
		aMC = fY
		aMD = cT
		goto sE
	}
	aI4 = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < aI4 {
		goto sT
	}
	aI5 = aI4 + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = aI5
	if aI5 != 0 {
		goto sT
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
sT:
	aI6 = *(*int32)(unsafe.Add(a, uint32(rg)))
	if 1073741823 < aI6 {
		goto sU
	}
	aI7 = aI6 + -1
	*(*int32)(unsafe.Add(a, uint32(rg))) = aI7
	if aI7 != 0 {
		goto sU
	}
	m.Env.X_Py_Dealloc(m, rg)
	a = m.M
sU:
	ri = Fn8889(m, cT, rh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ri
	if ri == 0 {
		IU = 0
		lU = IU
		lV = IU
		lW = af
		lX = 3291
		lY = ad
		lZ = rh
		l1 = IU
		l2 = cT
		goto S
	}
	aI8 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < aI8 {
		goto sV
	}
	aI9 = aI8 + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = aI9
	if aI9 != 0 {
		goto sV
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
sV:
	aJa = *(*int32)(unsafe.Add(a, uint32(rh)))
	if 1073741823 < aJa {
		goto sW
	}
	aJb = aJa + -1
	*(*int32)(unsafe.Add(a, uint32(rh))) = aJb
	if aJb != 0 {
		goto sW
	}
	m.Env.X_Py_Dealloc(m, rh)
	a = m.M
sW:
	bSQ = m.G1
	bSR = *(*int32)(unsafe.Add(a, uint32(bSQ)+uint32(_consts[41])))
	iA = Fn8875(m, bSR)
	a = m.M
	if iA == 0 {
		aMJ = 0
		aMK = 3292
		goto sA
	}
	bSS = m.G1
	bST = *(*int32)(unsafe.Add(a, uint32(bSS)+uint32(_consts[27])))
	x7 = Fn8875(m, bST)
	a = m.M
	if x7 == 0 {
		goto sF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bSU = m.G1
	bSV = *(*int32)(unsafe.Add(a, uint32(bSU)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bSV
	rj = Fn8876(m, x7, b+68, -2147483647)
	a = m.M
	aJc = *(*int32)(unsafe.Add(a, uint32(x7)))
	if 1073741823 < aJc {
		goto sX
	}
	aJd = aJc + -1
	*(*int32)(unsafe.Add(a, uint32(x7))) = aJd
	if aJd != 0 {
		goto sX
	}
	m.Env.X_Py_Dealloc(m, x7)
	a = m.M
sX:
	if rj == 0 {
		goto sF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = rj
	bSW = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bSW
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
	aJe = *(*int32)(unsafe.Add(a, uint32(rj)))
	if 1073741823 < aJe {
		goto sY
	}
	aJf = aJe + -1
	*(*int32)(unsafe.Add(a, uint32(rj))) = aJf
	if aJf != 0 {
		goto sY
	}
	m.Env.X_Py_Dealloc(m, rj)
	a = m.M
sY:
	rl = Fn8882(m, iA, rk)
	a = m.M
	if rl == 0 {
		IV = 0
		aV = IV
		aW = IV
		aX = af
		aY = rk
		aZ = 3292
		a0 = ad
		a1 = iA
		a2 = IV
		goto i
	}
	aJg = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < aJg {
		goto sZ
	}
	aJh = aJg + -1
	*(*int32)(unsafe.Add(a, uint32(iA))) = aJh
	if aJh != 0 {
		goto sZ
	}
	m.Env.X_Py_Dealloc(m, iA)
	a = m.M
sZ:
	aJi = *(*int32)(unsafe.Add(a, uint32(rk)))
	if 1073741823 < aJi {
		goto s0
	}
	aJj = aJi + -1
	*(*int32)(unsafe.Add(a, uint32(rk))) = aJj
	if aJj != 0 {
		goto s0
	}
	m.Env.X_Py_Dealloc(m, rk)
	a = m.M
s0:
	iB = Fn8889(m, ri, rl)
	a = m.M
	if iB == 0 {
		IW = 0
		aMz = IW
		aMA = IW
		aMB = 3292
		aMC = IW
		aMD = rl
		goto sE
	}
	aJk = *(*int32)(unsafe.Add(a, uint32(ri)))
	if 1073741823 < aJk {
		goto s1
	}
	aJl = aJk + -1
	*(*int32)(unsafe.Add(a, uint32(ri))) = aJl
	if aJl != 0 {
		goto s1
	}
	m.Env.X_Py_Dealloc(m, ri)
	a = m.M
s1:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aJm = *(*int32)(unsafe.Add(a, uint32(rl)))
	if 1073741823 < aJm {
		goto s2
	}
	aJn = aJm + -1
	*(*int32)(unsafe.Add(a, uint32(rl))) = aJn
	if aJn != 0 {
		goto s2
	}
	m.Env.X_Py_Dealloc(m, rl)
	a = m.M
s2:
	bSX = m.G1
	bSY = *(*int32)(unsafe.Add(a, uint32(bSX)+uint32(_consts[41])))
	rm = Fn8875(m, bSY)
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
	bSZ = m.G1
	bS0 = *(*int32)(unsafe.Add(a, uint32(bSZ)+uint32(_consts[27])))
	x9 = Fn8875(m, bS0)
	a = m.M
	if x9 == 0 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bS1 = m.G1
	bS2 = *(*int32)(unsafe.Add(a, uint32(bS1)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bS2
	rn = Fn8876(m, x9, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rn
	aJo = *(*int32)(unsafe.Add(a, uint32(x9)))
	if 1073741823 < aJo {
		goto s3
	}
	aJp = aJo + -1
	*(*int32)(unsafe.Add(a, uint32(x9))) = aJp
	if aJp != 0 {
		goto s3
	}
	m.Env.X_Py_Dealloc(m, x9)
	a = m.M
s3:
	if rn == 0 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = rn
	bS3 = m.G42
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bS3
	ro = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if ro == 0 {
		goto eg
	}
	aJq = *(*int32)(unsafe.Add(a, uint32(rn)))
	if 1073741823 < aJq {
		goto s4
	}
	aJr = aJq + -1
	*(*int32)(unsafe.Add(a, uint32(rn))) = aJr
	if aJr != 0 {
		goto s4
	}
	m.Env.X_Py_Dealloc(m, rn)
	a = m.M
s4:
	rp = Fn8882(m, rm, ro)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rp
	if rp == 0 {
		aMv = 0
		aMw = 3293
		aMx = ro
		goto sG
	}
	aJs = *(*int32)(unsafe.Add(a, uint32(rm)))
	if 1073741823 < aJs {
		goto s5
	}
	aJt = aJs + -1
	*(*int32)(unsafe.Add(a, uint32(rm))) = aJt
	if aJt != 0 {
		goto s5
	}
	m.Env.X_Py_Dealloc(m, rm)
	a = m.M
s5:
	aJu = *(*int32)(unsafe.Add(a, uint32(ro)))
	if 1073741823 < aJu {
		goto s6
	}
	aJv = aJu + -1
	*(*int32)(unsafe.Add(a, uint32(ro))) = aJv
	if aJv != 0 {
		goto s6
	}
	m.Env.X_Py_Dealloc(m, ro)
	a = m.M
s6:
	fZ = Fn8889(m, iB, rp)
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
	aJw = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < aJw {
		goto s7
	}
	aJx = aJw + -1
	*(*int32)(unsafe.Add(a, uint32(iB))) = aJx
	if aJx != 0 {
		goto s7
	}
	m.Env.X_Py_Dealloc(m, iB)
	a = m.M
s7:
	aJy = *(*int32)(unsafe.Add(a, uint32(rp)))
	if 1073741823 < aJy {
		goto s8
	}
	aJz = aJy + -1
	*(*int32)(unsafe.Add(a, uint32(rp))) = aJz
	if aJz != 0 {
		goto s8
	}
	m.Env.X_Py_Dealloc(m, rp)
	a = m.M
s8:
	bS4 = m.G1
	bS5 = *(*int32)(unsafe.Add(a, uint32(bS4)+uint32(_consts[41])))
	rq = Fn8875(m, bS5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rq
	if rq == 0 {
		goto eh
	}
	bS6 = m.G1
	bS7 = *(*int32)(unsafe.Add(a, uint32(bS6)+uint32(_consts[27])))
	ya = Fn8875(m, bS7)
	a = m.M
	if ya == 0 {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bS8 = m.G1
	bS9 = *(*int32)(unsafe.Add(a, uint32(bS8)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bS9
	rr = Fn8876(m, ya, b+68, -2147483647)
	a = m.M
	aJA = *(*int32)(unsafe.Add(a, uint32(ya)))
	if 1073741823 < aJA {
		goto s9
	}
	aJB = aJA + -1
	*(*int32)(unsafe.Add(a, uint32(ya))) = aJB
	if aJB != 0 {
		goto s9
	}
	m.Env.X_Py_Dealloc(m, ya)
	a = m.M
s9:
	if rr == 0 {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = rr
	bTa = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bTa
	rs = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if rs == 0 {
		IX = 0
		aV = IX
		aW = IX
		aX = af
		aY = rr
		aZ = 3294
		a0 = ad
		a1 = IX
		a2 = fZ
		goto i
	}
	aJC = *(*int32)(unsafe.Add(a, uint32(rr)))
	if 1073741823 < aJC {
		goto ta
	}
	aJD = aJC + -1
	*(*int32)(unsafe.Add(a, uint32(rr))) = aJD
	if aJD != 0 {
		goto ta
	}
	m.Env.X_Py_Dealloc(m, rr)
	a = m.M
ta:
	rt = Fn8882(m, rq, rs)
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
	aJE = *(*int32)(unsafe.Add(a, uint32(rq)))
	if 1073741823 < aJE {
		goto tb
	}
	aJF = aJE + -1
	*(*int32)(unsafe.Add(a, uint32(rq))) = aJF
	if aJF != 0 {
		goto tb
	}
	m.Env.X_Py_Dealloc(m, rq)
	a = m.M
tb:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aJG = *(*int32)(unsafe.Add(a, uint32(rs)))
	if 1073741823 < aJG {
		goto tc
	}
	aJH = aJG + -1
	*(*int32)(unsafe.Add(a, uint32(rs))) = aJH
	if aJH != 0 {
		goto tc
	}
	m.Env.X_Py_Dealloc(m, rs)
	a = m.M
tc:
	iC = Fn8889(m, fZ, rt)
	a = m.M
	if iC == 0 {
		IY = 0
		aV = IY
		aW = IY
		aX = af
		aY = rt
		aZ = 3294
		a0 = ad
		a1 = IY
		a2 = fZ
		goto i
	}
	aJI = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < aJI {
		goto td
	}
	aJJ = aJI + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = aJJ
	if aJJ != 0 {
		goto td
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
td:
	aJK = *(*int32)(unsafe.Add(a, uint32(rt)))
	if 1073741823 < aJK {
		goto te
	}
	aJL = aJK + -1
	*(*int32)(unsafe.Add(a, uint32(rt))) = aJL
	if aJL != 0 {
		goto te
	}
	m.Env.X_Py_Dealloc(m, rt)
	a = m.M
te:
	bTb = m.G1
	bTc = *(*int32)(unsafe.Add(a, uint32(bTb)+uint32(_consts[41])))
	lA = Fn8875(m, bTc)
	a = m.M
	if lA == 0 {
		IZ = 0
		aMq = IZ
		aMr = IZ
		aMs = 3295
		aMt = IZ
		goto sH
	}
	aJM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJM
	bTd = m.G1
	bTe = *(*int32)(unsafe.Add(a, uint32(bTd)+uint32(_consts[27])))
	yb = Fn8875(m, bTe)
	a = m.M
	if yb == aJM {
		goto sJ
	}
	I0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I0
	bTf = m.G1
	bTg = *(*int32)(unsafe.Add(a, uint32(bTf)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bTg
	ru = Fn8876(m, yb, b+68, -2147483647)
	a = m.M
	Fn8862(m, I0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I0
	aJN = *(*int32)(unsafe.Add(a, uint32(yb)))
	if 1073741823 < aJN {
		goto tf
	}
	aJO = aJN + -1
	*(*int32)(unsafe.Add(a, uint32(yb))) = aJO
	if aJO != 0 {
		goto tf
	}
	m.Env.X_Py_Dealloc(m, yb)
	a = m.M
tf:
	if ru == 0 {
		goto sJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ru
	bTh = m.G25
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bTh
	rv = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if rv == 0 {
		aMn = 0
		aMo = 3295
		aMp = ru
		goto sI
	}
	aJP = *(*int32)(unsafe.Add(a, uint32(ru)))
	if 1073741823 < aJP {
		goto tg
	}
	aJQ = aJP + -1
	*(*int32)(unsafe.Add(a, uint32(ru))) = aJQ
	if aJQ != 0 {
		goto tg
	}
	m.Env.X_Py_Dealloc(m, ru)
	a = m.M
tg:
	rw = Fn8882(m, lA, rv)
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
	aJR = *(*int32)(unsafe.Add(a, uint32(lA)))
	if 1073741823 < aJR {
		goto th
	}
	aJS = aJR + -1
	*(*int32)(unsafe.Add(a, uint32(lA))) = aJS
	if aJS != 0 {
		goto th
	}
	m.Env.X_Py_Dealloc(m, lA)
	a = m.M
th:
	aJT = *(*int32)(unsafe.Add(a, uint32(rv)))
	if 1073741823 < aJT {
		goto ti
	}
	aJU = aJT + -1
	*(*int32)(unsafe.Add(a, uint32(rv))) = aJU
	if aJU != 0 {
		goto ti
	}
	m.Env.X_Py_Dealloc(m, rv)
	a = m.M
ti:
	f0 = Fn8889(m, iC, rw)
	a = m.M
	if f0 == 0 {
		aJV = 0
		aMq = aJV
		aMr = aJV
		aMs = 3295
		aMt = rw
		goto sH
	}
	aJW = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < aJW {
		goto tj
	}
	aJX = aJW + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = aJX
	if aJX != 0 {
		goto tj
	}
	m.Env.X_Py_Dealloc(m, iC)
	a = m.M
tj:
	aJY = *(*int32)(unsafe.Add(a, uint32(rw)))
	if 1073741823 < aJY {
		goto tk
	}
	aJZ = aJY + -1
	*(*int32)(unsafe.Add(a, uint32(rw))) = aJZ
	if aJZ != 0 {
		goto tk
	}
	m.Env.X_Py_Dealloc(m, rw)
	a = m.M
tk:
	bTi = m.G1
	bTj = *(*int32)(unsafe.Add(a, uint32(bTi)+uint32(_consts[41])))
	lB = Fn8875(m, bTj)
	a = m.M
	if lB == 0 {
		si = 0
		sj = af
		sk = 3296
		sl = ad
		sm = f0
		goto aa
	}
	bTk = m.G1
	bTl = *(*int32)(unsafe.Add(a, uint32(bTk)+uint32(_consts[27])))
	rx = Fn8875(m, bTl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rx
	if rx == 0 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bTm = m.G1
	bTn = *(*int32)(unsafe.Add(a, uint32(bTm)+uint32(_consts[633])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bTn
	ry = Fn8876(m, rx, b+68, -2147483647)
	a = m.M
	aJ0 = *(*int32)(unsafe.Add(a, uint32(rx)))
	if 1073741823 < aJ0 {
		goto tl
	}
	aJ1 = aJ0 + -1
	*(*int32)(unsafe.Add(a, uint32(rx))) = aJ1
	if aJ1 != 0 {
		goto tl
	}
	m.Env.X_Py_Dealloc(m, rx)
	a = m.M
tl:
	aJ2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ2
	if ry == aJ2 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ry
	bTo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bTo
	rz = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rz
	if rz == 0 {
		aJ3 = 0
		lU = aJ3
		lV = aJ3
		lW = af
		lX = 3296
		lY = ad
		lZ = ry
		l1 = lB
		l2 = f0
		goto S
	}
	aJ4 = *(*int32)(unsafe.Add(a, uint32(ry)))
	if 1073741823 < aJ4 {
		goto tm
	}
	aJ5 = aJ4 + -1
	*(*int32)(unsafe.Add(a, uint32(ry))) = aJ5
	if aJ5 != 0 {
		goto tm
	}
	m.Env.X_Py_Dealloc(m, ry)
	a = m.M
tm:
	rA = Fn8882(m, lB, rz)
	a = m.M
	if rA == 0 {
		goto ei
	}
	aJ6 = *(*int32)(unsafe.Add(a, uint32(lB)))
	if 1073741823 < aJ6 {
		goto tn
	}
	aJ7 = aJ6 + -1
	*(*int32)(unsafe.Add(a, uint32(lB))) = aJ7
	if aJ7 != 0 {
		goto tn
	}
	m.Env.X_Py_Dealloc(m, lB)
	a = m.M
tn:
	aJ8 = *(*int32)(unsafe.Add(a, uint32(rz)))
	if 1073741823 < aJ8 {
		goto to
	}
	aJ9 = aJ8 + -1
	*(*int32)(unsafe.Add(a, uint32(rz))) = aJ9
	if aJ9 != 0 {
		goto to
	}
	m.Env.X_Py_Dealloc(m, rz)
	a = m.M
to:
	rB = Fn8889(m, f0, rA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rB
	if rB == 0 {
		I1 = 0
		lU = I1
		lV = I1
		lW = af
		lX = 3296
		lY = ad
		lZ = rA
		l1 = I1
		l2 = f0
		goto S
	}
	aKa = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < aKa {
		goto tp
	}
	aKb = aKa + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = aKb
	if aKb != 0 {
		goto tp
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
tp:
	aKc = *(*int32)(unsafe.Add(a, uint32(rA)))
	if 1073741823 < aKc {
		goto tq
	}
	aKd = aKc + -1
	*(*int32)(unsafe.Add(a, uint32(rA))) = aKd
	if aKd != 0 {
		goto tq
	}
	m.Env.X_Py_Dealloc(m, rA)
	a = m.M
tq:
	aKe = 3297
	aKf = 0
	bTp = m.G1
	bTq = *(*int32)(unsafe.Add(a, uint32(bTp)+uint32(_consts[601])))
	lC = Fn8875(m, bTq)
	a = m.M
	if lC == 0 {
		Bh = 0
		aV = Bh
		aW = aKf
		aX = af
		aY = Bh
		aZ = aKe
		a0 = ad
		a1 = Bh
		a2 = Bh
		goto i
	}
	bTr = m.G1
	bTs = *(*int32)(unsafe.Add(a, uint32(bTr)+uint32(_consts[623])))
	rC = Fn8875(m, bTs)
	a = m.M
	if rC == 0 {
		I2 = 0
		aV = I2
		aW = aKf
		aX = af
		aY = I2
		aZ = 3298
		a0 = ad
		a1 = I2
		a2 = lC
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = rC
	aKg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aKg
	I3 = m.G1
	bTt = *(*int32)(unsafe.Add(a, uint32(I3)+uint32(_consts[634])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bTt
	bTu = *(*int32)(unsafe.Add(a, uint32(I3)+uint32(_consts[635])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bTu
	lD = *(*int32)(unsafe.Add(a, uint32(I3)+uint32(_consts[636])))
	if lD != 0 {
		goto FR
	}
	aKp = rC
	aKq = lC
FS:
	aKr = 0
	aV = aKg
	aW = aKr
	aX = af
	aY = aKp
	aZ = aKe
	a0 = ad
	a1 = aKr
	a2 = aKq
	goto i
FT:
	aKs = 0
	bTv = m.G1
	bTw = *(*int32)(unsafe.Add(a, uint32(bTv)+uint32(_consts[625])))
	rD = Fn8875(m, bTw)
	a = m.M
	if rD != 0 {
		goto FU
	}
	I4 = 0
	aV = I4
	aW = aKs
	aX = af
	aY = I4
	aZ = 3302
	a0 = ad
	a1 = lE
	a2 = I4
	goto i
FR:
	aKh = *(*int32)(unsafe.Add(a, uint32(lD)))
	if 1073741823 < aKh {
		goto FV
	}
	*(*int32)(unsafe.Add(a, uint32(lD))) = aKh + 1
FV:
	lE = m.Env.PyObject_Vectorcall(m, lC, b+64|4, int32(-2147483647), lD)
	a = m.M
	aKi = *(*int32)(unsafe.Add(a, uint32(rC)))
	if 1073741823 < aKi {
		goto tr
	}
	aKj = aKi + -1
	*(*int32)(unsafe.Add(a, uint32(rC))) = aKj
	if aKj != 0 {
		goto tr
	}
	m.Env.X_Py_Dealloc(m, rC)
	a = m.M
tr:
	aKk = *(*int32)(unsafe.Add(a, uint32(lD)))
	if 1073741823 < aKk {
		goto ts
	}
	aKl = aKk + -1
	*(*int32)(unsafe.Add(a, uint32(lD))) = aKl
	if aKl != 0 {
		goto ts
	}
	m.Env.X_Py_Dealloc(m, lD)
	a = m.M
ts:
	aKm = *(*int32)(unsafe.Add(a, uint32(lC)))
	if 1073741823 < aKm {
		goto tt
	}
	aKn = aKm + -1
	*(*int32)(unsafe.Add(a, uint32(lC))) = aKn
	if aKn != 0 {
		goto tt
	}
	m.Env.X_Py_Dealloc(m, lC)
	a = m.M
tt:
	if lE != 0 {
		goto FT
	}
	aKo = 0
	aKp = aKo
	aKq = aKo
	goto FS
FU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = rD
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lE
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = rB
	rE = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if rE == 0 {
		aKt = 0
		aV = aKt
		aW = aKs
		aX = af
		aY = aKt
		aZ = 3289
		a0 = ad
		a1 = lE
		a2 = rD
		goto i
	}
	aKu = *(*int32)(unsafe.Add(a, uint32(rB)))
	if 1073741823 < aKu {
		goto tu
	}
	aKv = aKu + -1
	*(*int32)(unsafe.Add(a, uint32(rB))) = aKv
	if aKv != 0 {
		goto tu
	}
	m.Env.X_Py_Dealloc(m, rB)
	a = m.M
tu:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aKw = *(*int32)(unsafe.Add(a, uint32(lE)))
	if 1073741823 < aKw {
		goto tv
	}
	aKx = aKw + -1
	*(*int32)(unsafe.Add(a, uint32(lE))) = aKx
	if aKx != 0 {
		goto tv
	}
	m.Env.X_Py_Dealloc(m, lE)
	a = m.M
tv:
	aKy = *(*int32)(unsafe.Add(a, uint32(rD)))
	if 1073741823 < aKy {
		goto tw
	}
	aKz = aKy + -1
	*(*int32)(unsafe.Add(a, uint32(rD))) = aKz
	if aKz != 0 {
		goto tw
	}
	m.Env.X_Py_Dealloc(m, rD)
	a = m.M
tw:
	yc = Fn8882(m, af, rE)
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
	aKA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aKA {
		goto tx
	}
	aKB = aKA + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = aKB
	if aKB != 0 {
		goto tx
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
tx:
	aKC = *(*int32)(unsafe.Add(a, uint32(rE)))
	if 1073741823 < aKC {
		goto ty
	}
	aKD = aKC + -1
	*(*int32)(unsafe.Add(a, uint32(rE))) = aKD
	if aKD != 0 {
		goto ty
	}
	m.Env.X_Py_Dealloc(m, rE)
	a = m.M
ty:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bTx = m.G1
	bTy = *(*int32)(unsafe.Add(a, uint32(bTx)+uint32(_consts[628])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bTy
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = yc
	bTz = Fn8876(m, ad, b+68, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bTz
	aKE = *(*int32)(unsafe.Add(a, uint32(yc)))
	if 1073741823 < aKE {
		goto tz
	}
	aKF = aKE + -1
	*(*int32)(unsafe.Add(a, uint32(yc))) = aKF
	if aKF != 0 {
		goto tz
	}
	m.Env.X_Py_Dealloc(m, yc)
	a = m.M
tz:
	aKG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aKG {
		goto tA
	}
	aKH = aKG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = aKH
	if aKH != 0 {
		goto tA
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
tA:
	aKI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aKI == 0 {
		aMO = IS
		goto st
	}
	aKJ = m.G1
	bTA = *(*int32)(unsafe.Add(a, uint32(aKJ)+uint32(_consts[1])))
	bTB = *(*int32)(unsafe.Add(a, uint32(aKJ)+uint32(_consts[628])))
	bTC = m.Env.PyDict_SetItem(m, bTA, bTB, aKI)
	a = m.M
	if bTC < 0 {
		aM = o
		aN = IS
		goto g
	}
	I5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aKK = *(*int32)(unsafe.Add(a, uint32(I5)))
	if 1073741823 < aKK {
		goto tB
	}
	aKL = aKK + -1
	*(*int32)(unsafe.Add(a, uint32(I5))) = aKL
	if aKL != 0 {
		goto tB
	}
	m.Env.X_Py_Dealloc(m, I5)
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
	aKP = m.G1
	bTF = *(*int32)(unsafe.Add(a, uint32(aKP)+uint32(_consts[597])))
	bTG = *(*int32)(unsafe.Add(a, uint32(aKP)+uint32(_consts[205])))
	bTH = m.Env.PyDict_SetItem(m, d4, bTF, bTG)
	a = m.M
	if bTH < 0 {
		goto bt
	}
	aKQ = m.G1
	bTI = *(*int32)(unsafe.Add(a, uint32(aKQ)+uint32(_consts[194])))
	bTJ = *(*int32)(unsafe.Add(a, uint32(aKQ)+uint32(_consts[74])))
	bTK = m.Env.PyDict_SetItem(m, d4, bTI, bTJ)
	a = m.M
	if bTK < 0 {
		goto bt
	}
	aKR = m.G1
	bTL = *(*int32)(unsafe.Add(a, uint32(aKR)+uint32(_consts[96])))
	bTM = *(*int32)(unsafe.Add(a, uint32(aKR)+uint32(_consts[55])))
	bTN = m.Env.PyDict_SetItem(m, d4, bTL, bTM)
	a = m.M
	if bTN < 0 {
		goto bt
	}
	yd = m.G1
	bTO = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[637])))
	aKS = 0
	bTP = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[91])))
	bTQ = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[1])))
	bTR = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[638])))
	iD = Fn8880(m, yd+863072, 2, bTO, aKS, bTP, bTQ, bTR)
	a = m.M
	if iD == aKS {
		goto bt
	}
	bTS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iD)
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
	lF = Fn8883(m, iD)
	a = m.M
	if lF != 0 {
		goto FW
	}
	aKT = 0
	y6 = aKT
	y7 = o
	y8 = iD
	y9 = Bi
	za = aKT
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
	aKU = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < aKU {
		goto tC
	}
	aKV = aKU + -1
	*(*int32)(unsafe.Add(a, uint32(iD))) = aKV
	if aKV != 0 {
		goto tC
	}
	m.Env.X_Py_Dealloc(m, iD)
	a = m.M
tC:
	I7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bTT = *(*int32)(unsafe.Add(a, uint32(I7)+4))
	bTU = m.G9
	bTV = m.G1
	aKW = *(*int32)(unsafe.Add(a, uint32(bTV)+uint32(_consts[198])))
	if bTT != bTU {
		goto FX
	}
	bTW = m.Env.PyDict_SetItem(m, I7, aKW, lF)
	a = m.M
	aKX = bTW
FY:
	if 0 <= aKX {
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
	bTX = m.Env.PyObject_SetItem(m, I7, aKW, lF)
	a = m.M
	aKX = bTX
	goto FY
FZ:
	aKY = *(*int32)(unsafe.Add(a, uint32(lF)))
	if 1073741823 < aKY {
		goto tD
	}
	aKZ = aKY + -1
	*(*int32)(unsafe.Add(a, uint32(lF))) = aKZ
	if aKZ != 0 {
		goto tD
	}
	m.Env.X_Py_Dealloc(m, lF)
	a = m.M
tD:
	aK0 = m.G1
	bTY = *(*int32)(unsafe.Add(a, uint32(aK0)+uint32(_consts[4])))
	bTZ = *(*int32)(unsafe.Add(a, uint32(aK0)+uint32(_consts[630])))
	bT0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bT1 = m.G8
	lG = Fn8881(m, bT1, bTZ, bTY, bT0)
	a = m.M
	if lG == 0 {
		a5 = o
		a6 = 3307
		a7 = 0
		goto j
	}
	bT2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lG)
	a = m.M
	aK1 = m.G1
	bT3 = *(*int32)(unsafe.Add(a, uint32(aK1)+uint32(_consts[1])))
	bT4 = *(*int32)(unsafe.Add(a, uint32(aK1)+uint32(_consts[630])))
	bT5 = m.Env.PyDict_SetItem(m, bT3, bT4, lG)
	a = m.M
	if !(0 <= bT5) {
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
	aK2 = *(*int32)(unsafe.Add(a, uint32(lG)))
	if 1073741823 < aK2 {
		goto tE
	}
	aK3 = aK2 + -1
	*(*int32)(unsafe.Add(a, uint32(lG))) = aK3
	if aK3 != 0 {
		goto tE
	}
	m.Env.X_Py_Dealloc(m, lG)
	a = m.M
tE:
	I8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aK4 = *(*int32)(unsafe.Add(a, uint32(I8)))
	if 1073741823 < aK4 {
		goto tF
	}
	aK5 = aK4 + -1
	*(*int32)(unsafe.Add(a, uint32(I8))) = aK5
	if aK5 != 0 {
		goto tF
	}
	m.Env.X_Py_Dealloc(m, I8)
	a = m.M
tF:
	aK6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK6
	bT6 = m.G1
	bT7 = *(*int32)(unsafe.Add(a, uint32(bT6)+uint32(_consts[41])))
	aK7 = Fn8875(m, bT7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK7
	I9 = 3316
	if aK7 == aK6 {
		aM = o
		aN = I9
		goto g
	}
	bT8 = m.G1
	bT9 = *(*int32)(unsafe.Add(a, uint32(bT8)+uint32(_consts[88])))
	rI = Fn8875(m, bT9)
	a = m.M
	if rI == 0 {
		aM = o
		aN = I9
		goto g
	}
	bUa = m.G1
	bUb = *(*int32)(unsafe.Add(a, uint32(bUa)+uint32(_consts[630])))
	rJ = Fn8875(m, bUb)
	a = m.M
	if rJ != 0 {
		goto F0
	}
	aK8 = 0
	aMk = aK8
	aMl = aK8
F1:
	Bl = 0
	p = aMk
	n = b
	w = o
	q = aMl
	x = I9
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
		aMk = 0
		aMl = rJ
		goto F1
	}
	aK9 = *(*int32)(unsafe.Add(a, uint32(rI)))
	if 1073741823 < aK9 {
		goto tG
	}
	aLa = aK9 + -1
	*(*int32)(unsafe.Add(a, uint32(rI))) = aLa
	if aLa != 0 {
		goto tG
	}
	m.Env.X_Py_Dealloc(m, rI)
	a = m.M
tG:
	aLb = *(*int32)(unsafe.Add(a, uint32(rJ)))
	if 1073741823 < aLb {
		goto tH
	}
	aLc = aLb + -1
	*(*int32)(unsafe.Add(a, uint32(rJ))) = aLc
	if aLc != 0 {
		goto tH
	}
	m.Env.X_Py_Dealloc(m, rJ)
	a = m.M
tH:
	bUc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	rL = Fn8882(m, bUc, rK)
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
	Ja = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aLd = *(*int32)(unsafe.Add(a, uint32(Ja)))
	if 1073741823 < aLd {
		goto tI
	}
	aLe = aLd + -1
	*(*int32)(unsafe.Add(a, uint32(Ja))) = aLe
	if aLe != 0 {
		goto tI
	}
	m.Env.X_Py_Dealloc(m, Ja)
	a = m.M
tI:
	aLf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aLf
	aLg = *(*int32)(unsafe.Add(a, uint32(rK)))
	if 1073741823 < aLg {
		goto tJ
	}
	aLh = aLg + -1
	*(*int32)(unsafe.Add(a, uint32(rK))) = aLh
	if aLh != 0 {
		goto tJ
	}
	m.Env.X_Py_Dealloc(m, rK)
	a = m.M
tJ:
	aLi = m.G1
	bUd = *(*int32)(unsafe.Add(a, uint32(aLi)+uint32(_consts[1])))
	bUe = *(*int32)(unsafe.Add(a, uint32(aLi)+uint32(_consts[639])))
	bUf = m.Env.PyDict_SetItem(m, bUd, bUe, rL)
	a = m.M
	if !(0 <= bUf) {
		y6 = 0
		y7 = o
		y8 = rL
		y9 = 3316
		za = aLf
		goto ae
	}
	aLj = *(*int32)(unsafe.Add(a, uint32(rL)))
	if 1073741823 < aLj {
		goto tK
	}
	aLk = aLj + -1
	*(*int32)(unsafe.Add(a, uint32(rL))) = aLk
	if aLk != 0 {
		goto tK
	}
	m.Env.X_Py_Dealloc(m, rL)
	a = m.M
tK:
	aLl = 3371
	bUg = m.G1
	bUh = *(*int32)(unsafe.Add(a, uint32(bUg)+uint32(_consts[66])))
	iE = Fn8875(m, bUh)
	a = m.M
	if iE == 0 {
		aM = o
		aN = aLl
		goto g
	}
	bUi = m.G1
	aLm = *(*int32)(unsafe.Add(a, uint32(bUi)+uint32(_consts[89])))
	bUj = *(*int32)(unsafe.Add(a, uint32(iE)+4))
	aLn = *(*int32)(unsafe.Add(a, uint32(bUj)+72))
	if aLn == 0 {
		goto F2
	}
	bUk = m.T0[aLn].(func(*base.Module, int32, int32) int32)(m, iE, aLm)
	a = m.M
	iF = bUk
F3:
	if iF != 0 {
		goto F4
	}
	at = 0
	au = o
	av = iE
	aw = aLl
	goto e
F2:
	bUl = m.Env.PyObject_GetAttr(m, iE, aLm)
	a = m.M
	iF = bUl
	goto F3
F4:
	aLo = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < aLo {
		goto tL
	}
	aLp = aLo + -1
	*(*int32)(unsafe.Add(a, uint32(iE))) = aLp
	if aLp != 0 {
		goto tL
	}
	m.Env.X_Py_Dealloc(m, iE)
	a = m.M
tL:
	bUm = m.G1
	bUn = *(*int32)(unsafe.Add(a, uint32(bUm)+uint32(_consts[52])))
	rM = Fn8875(m, bUn)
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
	aLq = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aLq
	if aLq == 0 {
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
	aLr = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < aLr {
		goto tM
	}
	aLs = aLr + -1
	*(*int32)(unsafe.Add(a, uint32(iF))) = aLs
	if aLs != 0 {
		goto tM
	}
	m.Env.X_Py_Dealloc(m, iF)
	a = m.M
tM:
	aLt = *(*int32)(unsafe.Add(a, uint32(rM)))
	if 1073741823 < aLt {
		goto tN
	}
	aLu = aLt + -1
	*(*int32)(unsafe.Add(a, uint32(rM))) = aLu
	if aLu != 0 {
		goto tN
	}
	m.Env.X_Py_Dealloc(m, rM)
	a = m.M
tN:
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aLv = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if 1073741823 < aLv {
		goto F5
	}
	*(*int32)(unsafe.Add(a, uint32(lJ))) = aLv + 1
F5:
	cD = Fn8877(m, lJ)
	a = m.M
	if cD == 0 {
		aLw = 0
		y6 = aLw
		y7 = o
		y8 = lJ
		y9 = 3371
		za = aLw
		goto ae
	}
	aLx = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if 1073741823 < aLx {
		goto tO
	}
	aLy = aLx + -1
	*(*int32)(unsafe.Add(a, uint32(lJ))) = aLy
	if aLy != 0 {
		goto tO
	}
	m.Env.X_Py_Dealloc(m, lJ)
	a = m.M
tO:
	d5 = Fn8878(m, cD)
	a = m.M
	if d5 != 0 {
		goto F6
	}
	lK = 0
	aMd = lK
	aMe = lK
	aMf = lK
	aMg = lK
	aMh = lK
	aMi = lK
	aMj = lK
F7:
	c = cD
	d = b
	e = aMd
	f = aMe
	g = 3371
	h = aMf
	i = aMg
	j = aMh
	k = aMi
	l = aMj
	goto a
F6:
	Jb = m.G1
	aLz = *(*int32)(unsafe.Add(a, uint32(Jb)+uint32(_consts[640])))
	bUo = *(*int32)(unsafe.Add(a, uint32(Jb)+uint32(_consts[91])))
	bUp = *(*int32)(unsafe.Add(a, uint32(Jb)+uint32(_consts[641])))
	by = Fn8879(m, d5, cD, aLz, aLz, bUo, bUp)
	a = m.M
	if by != 0 {
		goto F8
	}
	Jc = 0
	Ji = Jc
	Jj = Jc
	Jk = Jc
tP:
	Jl = 0
	aMd = Ji
	aMe = Jj
	aMf = Jk
	aMg = Jl
	aMh = d5
	aMi = Jl
	aMj = Jl
	goto F7
F8:
	Jd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cD == Jd {
		Bj = Jd
		goto F9
	}
	bUq = m.G1
	bUr = m.Env.PyDict_SetItemString(m, by, bUq+95045, Jd)
	a = m.M
	if bUr < 0 {
		goto bu
	}
	bUs = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Bj = bUs
F9:
	aLA = *(*int32)(unsafe.Add(a, uint32(Bj)))
	if 1073741823 < aLA {
		goto tQ
	}
	aLB = aLA + -1
	*(*int32)(unsafe.Add(a, uint32(Bj))) = aLB
	if aLB != 0 {
		goto tQ
	}
	m.Env.X_Py_Dealloc(m, Bj)
	a = m.M
tQ:
	aLC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aLC
	Je = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Je
	if Je == aLC {
		goto bu
	}
	aLD = m.G1
	bUt = *(*int32)(unsafe.Add(a, uint32(aLD)+uint32(_consts[642])))
	bUu = *(*int32)(unsafe.Add(a, uint32(aLD)+uint32(_consts[94])))
	bUv = m.Env.PyDict_SetItem(m, Je, bUt, bUu)
	a = m.M
	if bUv < 0 {
		goto bu
	}
	bUw = *(*int32)(unsafe.Add(a, uint32(by)+4))
	bUx = m.G9
	bUy = m.G1
	aLE = *(*int32)(unsafe.Add(a, uint32(bUy)+uint32(_consts[95])))
	aLF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bUw != bUx {
		goto Ga
	}
	bUz = m.Env.PyDict_SetItem(m, by, aLE, aLF)
	a = m.M
	aLG = bUz
Gb:
	if aLG < 0 {
		goto bu
	}
	Jf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aLH = *(*int32)(unsafe.Add(a, uint32(Jf)))
	if 1073741823 < aLH {
		goto tR
	}
	aLI = aLH + -1
	*(*int32)(unsafe.Add(a, uint32(Jf))) = aLI
	if aLI != 0 {
		goto tR
	}
	m.Env.X_Py_Dealloc(m, Jf)
	a = m.M
tR:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	bUB = *(*int32)(unsafe.Add(a, uint32(by)+4))
	bUC = m.G9
	bUD = m.G1
	aLJ = *(*int32)(unsafe.Add(a, uint32(bUD)+uint32(_consts[642])))
	if bUB != bUC {
		goto Gc
	}
	bUE = m.G22
	bUF = m.Env.PyDict_SetItem(m, by, aLJ, bUE)
	a = m.M
	aLK = bUF
Gd:
	if 0 <= aLK {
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
	aMc = 0
	Ji = aMc
	Jj = aMc
	Jk = by
	goto tP
Ga:
	bUA = m.Env.PyObject_SetItem(m, by, aLE, aLF)
	a = m.M
	aLG = bUA
	goto Gb
Gc:
	bUG = m.G22
	bUH = m.Env.PyObject_SetItem(m, by, aLJ, bUG)
	a = m.M
	aLK = bUH
	goto Gd
Ge:
	bUI = m.G1
	bUJ = *(*int32)(unsafe.Add(a, uint32(bUI)+uint32(_consts[640])))
	Jg = Fn8881(m, d5, bUJ, cD, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Jg
	if Jg != 0 {
		goto Gf
	}
	aMb = 0
Gg:
	Ji = 0
	Jj = aMb
	Jk = by
	goto tP
Gf:
	bUK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Jg)
	a = m.M
	bUL = m.G1
	bUM = *(*int32)(unsafe.Add(a, uint32(bUL)+uint32(_consts[17])))
	iG = Fn8875(m, bUM)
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
	bUN = m.G1
	aLL = *(*int32)(unsafe.Add(a, uint32(bUN)+uint32(_consts[101])))
	bUO = *(*int32)(unsafe.Add(a, uint32(iG)+4))
	aLM = *(*int32)(unsafe.Add(a, uint32(bUO)+72))
	if aLM == 0 {
		goto Gh
	}
	bUP = m.T0[aLM].(func(*base.Module, int32, int32) int32)(m, iG, aLL)
	a = m.M
	lL = bUP
Gi:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lL
	if lL != 0 {
		goto Gj
	}
	Bk = 0
	aL6 = Bk
	aL7 = Bk
	aL8 = iG
	aL9 = Bk
	aMa = Bk
Gk:
	c = cD
	d = b
	e = aL6
	f = aL7
	g = 3370
	h = by
	i = aL8
	j = d5
	k = aL9
	l = aMa
	goto a
Gh:
	bUQ = m.Env.PyObject_GetAttr(m, iG, aLL)
	a = m.M
	lL = bUQ
	goto Gi
Gj:
	aLN = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < aLN {
		goto tS
	}
	aLO = aLN + -1
	*(*int32)(unsafe.Add(a, uint32(iG))) = aLO
	if aLO != 0 {
		goto tS
	}
	m.Env.X_Py_Dealloc(m, iG)
	a = m.M
tS:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bUR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bUR
	rO = Fn8876(m, lL, b+68, -2147483647)
	a = m.M
	aLP = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < aLP {
		goto tT
	}
	aLQ = aLP + -1
	*(*int32)(unsafe.Add(a, uint32(lL))) = aLQ
	if aLQ != 0 {
		goto tT
	}
	m.Env.X_Py_Dealloc(m, lL)
	a = m.M
tT:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if rO == 0 {
		yh = 0
		aL6 = yh
		aL7 = yh
		aL8 = yh
		aL9 = yh
		aMa = yh
		goto Gk
	}
	aLR = m.G1
	bUS = *(*int32)(unsafe.Add(a, uint32(aLR)+uint32(_consts[1])))
	bUT = *(*int32)(unsafe.Add(a, uint32(aLR)+uint32(_consts[640])))
	bUU = m.Env.PyDict_SetItem(m, bUS, bUT, rO)
	a = m.M
	if !(0 <= bUU) {
		aMb = rO
		goto Gg
	}
	aLS = *(*int32)(unsafe.Add(a, uint32(rO)))
	if 1073741823 < aLS {
		goto tU
	}
	aLT = aLS + -1
	*(*int32)(unsafe.Add(a, uint32(rO))) = aLT
	if aLT != 0 {
		goto tU
	}
	m.Env.X_Py_Dealloc(m, rO)
	a = m.M
tU:
	Jh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aLU = *(*int32)(unsafe.Add(a, uint32(Jh)))
	if 1073741823 < aLU {
		goto tV
	}
	aLV = aLU + -1
	*(*int32)(unsafe.Add(a, uint32(Jh))) = aLV
	if aLV != 0 {
		goto tV
	}
	m.Env.X_Py_Dealloc(m, Jh)
	a = m.M
tV:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aLW = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < aLW {
		goto tW
	}
	aLX = aLW + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = aLX
	if aLX != 0 {
		goto tW
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
tW:
	aLY = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < aLY {
		goto tX
	}
	aLZ = aLY + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = aLZ
	if aLZ != 0 {
		goto tX
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
tX:
	aL0 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < aL0 {
		goto tY
	}
	aL1 = aL0 + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = aL1
	if aL1 != 0 {
		goto tY
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
tY:
	rP = m.Env.PyDict_New(m)
	a = m.M
	if rP == 0 {
		aL2 = 1
		a5 = aL2
		a6 = aL2
		a7 = 0
		goto j
	}
	aL3 = m.G1
	bUV = *(*int32)(unsafe.Add(a, uint32(aL3)+uint32(_consts[1])))
	bUW = *(*int32)(unsafe.Add(a, uint32(aL3)+uint32(_consts[643])))
	bUX = m.Env.PyDict_SetItem(m, bUV, bUW, rP)
	a = m.M
	if !(0 <= bUX) {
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
	aL4 = *(*int32)(unsafe.Add(a, uint32(rP)))
	if 1073741823 < aL4 {
		gk = b
		goto M
	}
	aL5 = aL4 + -1
	*(*int32)(unsafe.Add(a, uint32(rP))) = aL5
	if aL5 != 0 {
		gk = b
		goto M
	}
	m.Env.X_Py_Dealloc(m, rP)
	a = m.M
	gk = b
	goto M
eu:
	aTt = R
	aTu = Q
	aTv = 1
	aTw = T
	aTx = S
	aTy = U
	aTz = V
	aTA = W
	aTB = X
	aTC = Y
	goto ux
t2:
	bU5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU5 != 0 {
		gk = n
		goto M
	}
	bU6 = m.G1
	bU7 = m.G3
	bU8 = *(*int32)(unsafe.Add(a, uint32(bU7)))
	m.Env.PyErr_SetString(m, bU8, bU6+24558)
	a = m.M
	gk = n
	goto M
t4:
	aT4 = 0
	goto t5
}
