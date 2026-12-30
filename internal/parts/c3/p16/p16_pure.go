//go:build !arm64 && !amd64

package p16

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p15"
	"unsafe"
)

func Fn1788(m *base.Module, l0 int32) int32 {
	a := m.M
	var Fb, b, Fc, mR, Fd, Fe, Ff, mS, mT, i0, kx, mU, mV, mW, mX, mY int32
	var mZ, ky, Fg, Fh, Fi, Fj, kz, m0, kA, m1, Fk, m2, kB, Fl, m3, Fm int32
	var m4, m5, m6, m7, m8, m9, na, kC, aN, fm, nb, nc, kD, Fn, Fo, ef int32
	var i1, dw, Fp, Fq, nd, ne, Fr, nf, ng, kE, fn, Fs, Ft, kF, i2, kG int32
	var kH, i3, i4, kI, kJ, i5, kK, Fu, Fv, nh, ni, i6, Fw, i7, nj, nk int32
	var Fx, nl, nm, kL, i8, nn, Fy, no, np, kM, kN, nq, nr, ns, nt, nu int32
	var kO, nv, i9, Fz, FA, FB, nw, FC, nx, cM, FD, ny, FE, nz, fo, FF int32
	var nA, FG, nB, FH, nC, FI, nD, FJ, nE, FK, fp, fq, nF, nG, nH, nI int32
	var nJ, FL, nK, FM, FN, FO, nL, fr, nM, nN, nO, nP, FP, FQ, nQ, FR int32
	var FS, kP, FT, nR, FU, FV, FW, kQ, FX, FY, FZ, F0, kR, F1, F2, nS int32
	var F3, F4, F5, F6, F7, F8, F9, Ga, Gb, Gc, Gd, Ge, Gf, Gg, Gh, Gi int32
	var Gj, Gk, Gl, kS, eg, nT, nU, Gm, Gn, Go, nV, nW, kT, kU, Gp, Gq int32
	var eh, nX, Gr, Gs, Gt, nY, nZ, ja, Gu, Gv, ei, n0, Gw, Gx, Gy, n1 int32
	var n2, jb, Gz, GA, GB, GC, aO, kV, n3, n4, ej, n5, ek, n6, GD, GE int32
	var GF, n7, n8, el, n9, GG, GH, GI, oa, ob, em, oc, GJ, GK, GL, od int32
	var oe, of, og, oh, GM, fs, GN, dx, oi, GO, oj, en, ok, GP, GQ, GR int32
	var ol, om, on, oo, kW, GS, GT, GU, bn, op, oq, jc, or, eo, os, GV int32
	var GW, GX, ot, ou, ep, ov, GY, GZ, G4, ow, ox, oy, oz, dy, Ha, Hb int32
	var Hc, Hd, He, Hf, Hg, eq, er, Hh, Hi, Hj, Hk, Hl, Hm, kX, oA, es int32
	var Hn, Ho, Hp, oB, oC, oD, oE, oF, Z, Hq, Hr, Hs, Ht, Hu, Hv, Hw int32
	var Hx, Hy, Hz, HA, HB, HC, et, aj, HD, HE, HF, HG, HH, HI, HJ, HK int32
	var HL, HM, HN, HO, kY, oG, eu, HP, HQ, HR, oH, oI, oJ, oK, oL, oM int32
	var HS, oN, HT, dz, oO, HU, oP, ev, oQ, HV, HW, HX, oR, oS, oT, oU int32
	var oV, HY, kZ, HZ, dA, oW, H0, oX, ew, oY, H1, H2, H3, oZ, o0, o1 int32
	var o2, bH, H4, H5, H6, H7, H8, H9, Ia, Ib, Ic, ex, cN, Id, Ie, If int32
	var Ig, Ih, Ii, Ij, Ik, k0, o3, ey, Il, Im, In, o4, o5, o6, o7, o8 int32
	var o9, Io, y, Ip, dB, pa, Iq, pb, ez, pc, Ir, Is, It, pd, pe, pf int32
	var pg, Iu, Iv, bo, Iw, Ix, Iy, Iz, ph, pi, pj, pk, pl, pm, IA, IB int32
	var dC, pn, IC, po, eA, pp, ID, IE, IF, pq, pr, ps, pt, pu, IG, IH int32
	var dD, pv, II, pw, eB, px, IJ, IK, IL, py, pz, pA, pB, pC, IM, IN int32
	var dE, pD, IO, pE, eC, pF, IP, IQ, IR, pG, pH, pI, pJ, pK, IS, IT int32
	var dF, pL, IU, pM, eD, pN, IV, IW, IX, pO, pP, pQ, pR, pS, IY, IZ int32
	var dG, pT, I0, pU, eE, pV, I1, I2, I3, pW, pX, pY, pZ, p0, I4, I5 int32
	var dH, p1, I6, p2, eF, p3, I7, I8, I9, p4, p5, p6, p7, eG, Ja, Jb int32
	var Jc, Jd, Je, Jf, G, ft, p8, p9, qa, qb, bp, qc, eH, qd, Jg, Jh int32
	var Ji, qe, qf, eI, qg, Jj, Jk, Jl, qh, qi, eJ, qj, Jm, Jn, Jo, qk int32
	var ql, eK, qm, Jp, Jq, Jr, qn, qo, eL, qp, Js, Jt, Ju, qq, qr, qs int32
	var qt, Jv, Jw, U, eM, aZ, Jx, Jy, aa, k1, Jz, JA, ak, qu, JB, JC int32
	var dI, eN, JD, JE, eO, eP, a0, fu, qv, qw, qx, qy, JF, JG, cO, fv int32
	var JH, JI, eQ, jd, JJ, eR, je, qz, qA, cP, k2, qB, qC, qD, qE, JK int32
	var JL, bI, k3, JM, JN, dJ, k4, JO, JP, eS, k5, JQ, eT, qF, qG, qH int32
	var qI, qJ, eU, qK, qL, qM, qN, qO, eV, qP, qQ, qR, qS, qT, qU, qV int32
	var qW, qX, eW, qY, qZ, q0, q1, eX, q2, q3, q4, q5, q6, q7, q8, JR int32
	var JS, JT, q9, ra, k6, JU, JV, JW, JX, k7, JY, JZ, J0, J1, J2, J3 int32
	var ab, J4, J5, ac, J6, J7, ad, dK, J8, J9, ae, k8, rb, Ka, Kb, cQ int32
	var jf, Kc, rc, Kd, rd, Ke, Kf, af, k9, re, rf, Kg, Kh, ax, la, Ki int32
	var Kj, ay, rg, rh, ri, lb, Kk, rj, Kl, Km, al, rk, rl, rm, lc, Kn int32
	var rn, Ko, Kp, az, jg, x, Kq, Kr, Ks, Kt, Ku, Kv, Kw, Kx, Ky, Kz int32
	var KA, KB, KC, KD, KE, ro, rp, KF, rq, rr, KG, rs, rt, ru, rv, KH int32
	var rw, rx, ry, KI, rz, rA, rB, KJ, rC, rD, rE, KK, ld, rF, rG, KL int32
	var rH, rI, rJ, KM, le, rK, rL, rM, KN, KO, KP, rN, rO, KQ, KR, bJ int32
	var KS, KT, bK, KU, KV, bL, rP, V, rQ, lf, KW, KX, rR, KY, KZ, rS int32
	var K0, K1, rT, K2, K3, rU, K4, K5, rV, K6, rW, rX, rY, K7, rZ, r0 int32
	var r1, K8, r2, r3, r4, r5, K9, La, Lb, r6, r7, a7, r8, lg, r9, Lc int32
	var Ld, Le, sa, sb, Lf, Lg, Lh, lh, fw, Li, Lj, Lk, Ll, cR, Lm, fx int32
	var sc, sd, Ln, Lo, Lp, se, sf, aP, sg, Lq, Lr, Ls, aA, sh, jh, si int32
	var Lt, Lu, Lv, sj, sk, Lw, Lx, Ly, sl, sm, Lz, LA, LB, li, fy, LC int32
	var LD, LE, LF, bM, LG, sn, so, sp, sq, sr, ss, st, su, LH, LI, LJ int32
	var sv, sw, bN, sx, LK, LL, LM, sy, LN, LO, LP, fz, sz, LQ, LR, LS int32
	var LT, cS, LU, fA, sA, sB, LV, LW, LX, sC, sD, aQ, sE, ji, sF, LY int32
	var LZ, L0, sG, sH, L3, L5, L7, sI, sJ, Ma, Mb, Mc, lj, fB, Md, Me int32
	var Mf, Mg, cT, Mh, fC, sK, sL, Mi, Mj, Mk, sM, sN, bq, sO, Ml, Mm int32
	var Mn, sP, Mo, Mp, Mq, sQ, Mr, Ms, Mt, fD, sR, Mu, Mv, Mw, Mx, cU int32
	var My, fE, sS, sT, Mz, MA, MB, sU, sV, aR, sW, jj, sX, MC, MD, ME int32
	var sY, sZ, MF, MG, MH, s0, s1, MI, MJ, MK, lk, fF, ML, MM, MN, MO int32
	var cV, MP, fG, s2, s3, MQ, MR, MS, s4, s5, cW, s6, MT, MU, MV, fH int32
	var s7, MW, MX, MY, MZ, cX, M0, fI, s8, s9, M1, M2, M3, ta, tb, a8 int32
	var tc, ll, td, M4, M5, M6, te, tf, M7, M8, M9, lm, fJ, Na, Nb, Nc int32
	var Nd, cY, Ne, fK, tg, th, Nf, Ng, Nh, ti, tj, tk, Ni, Nj, fL, tl int32
	var Nk, Nl, eY, tm, tn, to, tp, Nm, Nn, No, tq, tr, br, ts, Np, Nq int32
	var Nr, tt, Ns, Nt, Nu, tu, Nv, Nw, Nx, fM, tv, Ny, Nz, NA, NB, cZ int32
	var NC, fN, tw, tx, ND, NE, NF, ty, tz, bs, tA, NG, NH, NI, tB, NJ int32
	var NK, NL, tC, NM, NN, NO, fO, tD, NP, NQ, NR, NS, c0, NT, fP, tE int32
	var tF, NU, NV, NW, tG, tH, bO, tI, NX, NY, NZ, a1, tJ, N0, N1, N2 int32
	var tK, N3, N4, N5, tL, N6, N7, N8, tM, N9, Oa, Ob, fQ, tN, Oc, Od int32
	var Oe, Of, bP, Og, tO, tP, tQ, tR, tS, tT, tU, tV, Oh, Oi, Oj, tW int32
	var tX, am, tY, fR, tZ, Ok, Ol, Om, t0, t1, On, Oo, Op, t2, t3, Oq int32
	var Or, Os, t4, t5, Ot, Ou, Ov, ln, fS, Ow, Ox, Oy, Oz, c1, OA, fT int32
	var t6, t7, OB, OC, OD, t8, t9, bQ, ua, OE, OF, OG, ub, OH, OI, OJ int32
	var fU, uc, OK, OL, OM, ON, c2, OO, fV, ud, ue, OP, OQ, OR, uf, ug int32
	var a9, uh, lo, ui, OS, OT, OU, uj, uk, OV, OW, OX, lp, fW, OY, OZ int32
	var O0, O1, c3, O2, fX, ul, um, O3, O4, O5, un, uo, bR, up, O6, O7 int32
	var O8, uq, O9, Pa, Pb, fY, ur, Pc, Pd, Pe, Pf, c4, Pg, fZ, us, ut int32
	var Ph, Pi, Pj, uu, uv, uw, Pk, Pl, f0, ux, Pm, Pn, eZ, uy, uz, uA int32
	var uB, Po, Pp, Pq, uC, uD, ba, uE, uF, uG, Pr, Ps, Pt, uH, uI, Pu int32
	var Pv, Pw, uJ, uK, Px, Py, Pz, lq, f1, PA, PB, PC, PD, bb, PE, lr int32
	var PF, PG, ls, PH, uL, PI, PJ, PK, f2, uM, uN, PL, PM, PN, uO, uP int32
	var PO, jk, W, uQ, an, e0, uR, uS, a2, uT, jl, lt, uU, PP, PQ, aB int32
	var lu, uV, PR, PS, uW, uX, c5, uY, uZ, PT, PU, PV, lv, f3, PW, PX int32
	var PY, PZ, bS, P0, f4, P1, P2, P3, u0, P4, P5, u1, u2, u3, P6, P7 int32
	var dL, u4, u5, P8, u6, P9, Qa, Qb, u7, u8, u9, va, vb, vc, vd, ve int32
	var vf, jm, Qc, vg, Qd, Qe, h, bT, vh, vi, vj, Qf, Qg, Qh, Qi, Qj int32
	var Qk, vk, Ql, Qm, vl, vm, vn, vo, vp, Qn, dM, Qo, Qp, Qq, vq, Qr int32
	var Qs, vr, vs, vt, vu, bU, vv, vw, vx, Qt, Qu, Qv, lw, f5, Qw, Qx int32
	var Qy, Qz, bV, QA, f6, QB, QC, QD, vy, QE, QF, vz, vA, vB, vC, vD int32
	var c6, vE, QG, QH, QI, f7, vF, QJ, QK, QL, QM, bW, QN, f8, QO, QP int32
	var QQ, vG, QR, QS, vH, vI, vJ, vK, bc, vL, lx, vM, QT, QU, QV, vN int32
	var vO, QW, QX, QY, ly, f9, QZ, Q0, Q1, Q2, bX, Q3, ga, Q4, Q5, Q6 int32
	var vP, Q7, Q8, vQ, vR, vS, vT, vU, bt, vV, Q9, Ra, Rb, vW, Rc, Rd int32
	var Re, vX, Rf, Rg, Rh, gb, vY, Ri, Rj, Rk, Rl, bY, Rm, gc, Rn, Ro int32
	var Rp, vZ, Rq, Rr, v0, v1, v2, v3, bZ, v4, v5, v6, Rs, Rt, Ru, lz int32
	var gd, Rv, Rw, Rx, Ry, b0, Rz, ge, RA, RB, RC, v7, RD, RE, v8, v9 int32
	var wa, wb, wc, c7, wd, RF, RG, RH, gf, we, RI, RJ, RK, RL, b1, RM int32
	var gg, RN, RO, RP, wf, RQ, RR, wg, wh, wi, wj, b2, wk, wl, wm, RS int32
	var RT, RU, lA, gh, RV, RW, RX, RY, b3, RZ, gi, R0, R1, R2, wn, R3 int32
	var R4, wo, wp, wq, wr, ws, R5, R6, wt, R7, dN, R8, wu, R9, Sa, Sb int32
	var wv, ww, wx, wy, Sc, Sd, e1, wz, X, lB, wA, wB, wC, i, wD, wE int32
	var wF, wG, j, lC, wH, Se, Sf, f, wI, Sg, Sh, wJ, wK, Si, Sj, wL int32
	var wM, wN, Sk, Sl, wO, lD, lE, c8, wP, wQ, Sm, Sn, So, lF, gj, Sp int32
	var Sq, Sr, Ss, b4, St, gk, Su, Sv, Sw, wR, Sx, Sy, wS, jn, wT, wU int32
	var gl, bd, wV, wW, Sz, SA, SB, wX, wY, SC, SD, SE, lG, gm, SF, SG int32
	var SH, SI, b5, SJ, gn, SK, SL, SM, wZ, SN, SO, w0, w1, w2, lH, bu int32
	var w3, w4, SP, SQ, SR, w5, w6, SS, ST, SU, w7, w8, SV, SW, SX, lI int32
	var gp, SY, SZ, S0, S1, bv, S2, S3, lJ, w9, gq, S4, S5, S6, xa, S7 int32
	var S8, xb, jo, xc, xd, jp, b6, xe, xf, S9, Ta, Tb, lK, gr, Tc, Td int32
	var Te, Tf, b7, Tg, gs, Th, Ti, Tj, xg, Tk, Tl, xh, xi, xj, lL, c9 int32
	var xk, xl, Tm, Tn, To, lM, gt, Tp, Tq, Tr, Ts, b8, Tt, gu, Tu, Tv int32
	var Tw, xm, Tx, Ty, xn, jq, xo, xp, jr, b9, xq, xr, Tz, TA, TB, lN int32
	var gv, TC, TD, TE, TF, ca, TG, gw, TH, TI, TJ, xs, TK, TL, xt, xu int32
	var xv, js, cb, xw, xx, TM, TN, TO, xy, gx, TP, TQ, TR, TS, cc, TT int32
	var gy, TU, TV, TW, xz, TX, TY, xA, jt, xB, xC, ju, cd, xD, TZ, T1 int32
	var T2, gz, xE, T3, T4, T5, T6, ce, T7, gA, T8, T9, Ua, xF, Ub, Uc int32
	var xG, xH, xI, lO, da, xJ, xK, Ud, Ue, Uf, lP, gB, Ug, Uh, Ui, Uj int32
	var cf, Uk, gC, Ul, Um, Un, xL, Uo, Up, xM, jv, xN, xO, gD, be, xP int32
	var Uq, Ur, Us, xQ, Ut, Uu, Uv, gE, xR, Uw, Ux, Uy, Uz, cg, UA, gF int32
	var UB, UC, UD, xS, UE, UF, xT, xU, xV, lQ, ch, xW, xX, UG, UH, UI int32
	var xY, xZ, UJ, UK, UL, lR, gG, UM, UN, UO, UP, ci, UQ, gH, UR, US int32
	var UT, x0, UU, UV, x1, jw, x2, x3, jx, cj, x4, UW, UX, UY, gI, x5 int32
	var UZ, U0, U1, U2, ck, U3, gJ, U4, U5, U6, x6, U7, U8, x7, x8, x9 int32
	var lS, db, ya, yb, U9, Va, Vb, lT, gK, Vc, Vd, Ve, Vf, cl, Vg, gL int32
	var Vh, Vi, Vj, yc, Vk, Vl, yd, jy, ye, yf, Vm, Vn, dO, Vo, yg, Vp int32
	var Vq, Vr, jz, yh, yi, yj, yk, yl, ym, yn, yo, Vs, Vt, e2, yp, yq int32
	var Y, jA, yr, ys, yt, k, gM, yu, yv, l, yw, jB, lU, yx, Vu, Vv int32
	var g, Vw, Vx, yy, yz, Vy, Vz, yA, yB, yC, VA, VB, yD, lV, bw, yE int32
	var VC, VD, VE, yF, VF, VG, VH, yG, VI, VJ, VK, gN, yH, VL, VM, VN int32
	var VO, cm, VP, gO, VQ, VR, VS, yI, VT, VU, yJ, yK, yL, cn, yM, VV int32
	var VW, VX, yN, VY, VZ, V0, gP, yO, V1, V2, V3, V4, co, V5, gQ, V6 int32
	var V7, V8, yP, V9, Wa, yQ, jC, yR, yS, cp, yT, Wb, Wc, Wd, yU, We int32
	var Wf, Wg, gR, yV, Wh, Wi, Wj, Wk, cq, Wl, gS, Wm, Wn, Wo, yW, Wp int32
	var Wq, yX, yY, yZ, cr, y0, Wr, Ws, Wt, y1, Wu, Wv, Ww, gT, y2, Wx int32
	var Wy, Wz, WA, cs, WB, gU, WC, WD, WE, y3, WF, WG, y4, jD, y5, y6 int32
	var bx, y7, WH, WI, WJ, y8, WK, WL, WM, y9, WN, WO, WP, gV, za, WQ int32
	var WR, WS, WT, ct, WU, gW, WV, WW, WX, zb, WY, WZ, zc, zd, ze, bf int32
	var zf, W0, W1, W2, zg, W3, W4, W5, zh, W6, W7, W8, zi, W9, Xa, Xb int32
	var gX, Xc, Xd, Xe, Xf, cu, Xg, Xh, lW, zj, gY, dP, jE, zk, zl, Xi int32
	var Xj, Xk, zm, Xl, Xm, zn, zo, zp, cv, zq, Xn, Xo, Xp, zr, Xq, Xr int32
	var Xs, gZ, Xt, Xu, Xv, Xw, dQ, Xx, g0, zs, Xy, Xz, dR, zt, zu, XA int32
	var XB, XC, zv, XD, XE, zw, zx, zy, cw, zz, XF, XG, XH, zA, XI, XJ int32
	var XK, g1, XL, XM, XN, XO, dc, XP, g2, dS, g3, zB, zC, XQ, XR, XS int32
	var zD, XT, XU, zE, zF, zG, zH, cx, zI, XV, XW, XX, zJ, XY, XZ, X0 int32
	var g4, X1, X2, X3, X4, dT, X5, g5, zK, X6, X7, dU, zL, zM, X8, X9 int32
	var Ya, zN, Yb, Yc, zO, zP, zQ, dd, zR, Yd, Ye, Yf, g6, zS, Yg, Yh int32
	var Yi, Yj, cy, Yk, g7, Yl, Ym, Yn, zT, Yo, Yp, zU, jF, zV, zW, Yq int32
	var Yr, dV, Ys, zX, Yt, Yu, Yv, jG, zY, zZ, z0, z1, z2, z3, z4, z5 int32
	var ao, jH, Yw, z6, Yx, Yy, A, Yz, YA, z7, z8, z9, YB, YC, Aa, lX int32
	var aS, Ab, jI, Ac, YD, YE, YF, Ad, Ae, YG, YH, YI, Af, Ag, YJ, YK int32
	var YL, g8, Ah, YM, YN, YO, YP, cz, YQ, g9, YR, YS, YT, Ai, YU, YV int32
	var Aj, Ak, Al, Am, An, by, Ao, YW, YX, YY, Ap, YZ, Y0, Y1, Aq, Y2 int32
	var Y3, Y4, ha, Ar, Y5, Y6, Y7, Y8, cA, Y9, hb, Za, Zb, Zc, As, Zd int32
	var Ze, At, Au, Av, Aw, Ax, Zf, Zg, Zh, dW, Zi, Ay, Az, Zj, Zk, Zl int32
	var AA, AB, AC, AD, E, de, AE, Zm, Zn, Zo, AF, Zp, Zq, Zr, AG, Zs int32
	var Zt, Zu, AH, Zv, Zw, Zx, AI, Zy, Zz, ZA, AJ, ZB, ZC, ZD, AK, ZE int32
	var ZF, ZG, AL, ZH, ZI, ZJ, AM, AN, ZK, ZL, ZM, AO, AP, bg, lY, AQ int32
	var ZN, ZO, ZP, AR, ZQ, ZR, ZS, hc, AS, ZT, ZU, ZV, ZW, df, ZX, hd int32
	var AT, AU, ZY, ZZ, Z0, AV, AW, AX, Z1, Z2, he, AY, Z3, Z4, e3, AZ int32
	var A0, A1, A2, Z5, Z6, Z7, A3, A4, bh, A5, lZ, A6, Z8, Z9, aaa, A7 int32
	var A8, aab, aac, aad, l1, hf, aae, aaf, aag, aah, dg, aai, hg, A9, Ba, aaj int32
	var aak, aal, Bb, Bc, cB, Bd, aam, aan, aao, Be, aap, aaq, aar, hh, Bf, aas int32
	var aat, aau, aav, dh, aaw, hi, Bg, Bh, aax, aay, aaz, Bi, Bj, Bk, z, bz int32
	var aaA, aaB, aaC, Bl, aaD, aaE, aaF, Bm, aaG, aaH, aaI, Bn, aaJ, aaK, aaL, Bo int32
	var aaM, aaN, aaO, Bp, aaP, aaQ, aaR, Bq, aaS, aaT, aaU, Br, aaV, aaW, aaX, Bs int32
	var aaY, aaZ, aa0, Bt, aa1, aa2, aa3, Bu, Bv, aa4, aa5, aa6, Bw, Bx, bi, By int32
	var l2, Bz, aa7, aa8, aa9, BA, BB, aba, abb, abc, l3, hj, abd, abe, abf, abg int32
	var di, abh, hk, BC, BD, abi, abj, abk, BE, BF, BG, abl, abm, e4, BH, abn int32
	var abo, abp, BI, BJ, bA, BK, abq, abr, abs, BL, abt, abu, abv, BM, abw, abx int32
	var aby, hl, BN, abz, abA, abB, abC, dj, abD, hm, BO, BP, abE, abF, abG, BQ int32
	var BR, aT, BS, jJ, BT, abH, abI, abJ, BU, BV, abK, abL, abM, BW, BX, abN int32
	var abO, abP, l4, hn, abQ, abR, abS, abT, dk, abU, ho, BY, BZ, abV, abW, abX int32
	var B0, B1, bB, B2, abY, abZ, ab0, B3, ab1, ab2, ab3, B4, ab4, ab5, ab6, hp int32
	var B5, ab7, ab8, ab9, aca, dl, acb, hq, B6, B7, acc, acd, ace, B8, B9, aU int32
	var Ca, jK, Cb, acf, acg, ach, Cc, Cd, aci, acj, ack, Ce, Cf, acl, acm, acn int32
	var l5, hr, aco, acp, acq, acr, dm, acs, hs, Cg, Ch, act, acu, acv, Ci, Cj int32
	var bC, Ck, acw, acx, acy, Cl, acz, acA, acB, Cm, acC, acD, acE, ht, Cn, acF int32
	var acG, acH, acI, dn, acJ, hu, Co, Cp, acK, acL, acM, Cq, Cr, bD, Cs, l6 int32
	var Ct, acN, acO, acP, Cu, Cv, acQ, acR, acS, Cw, Cx, acT, acU, acV, Cy, Cz int32
	var hv, hw, hx, hy, hz, hA, hB, CA, bE, bF, bG, jL, dX, dY, dZ, CB int32
	var CC, CD, CE, l7, a3, a4, e5, e6, e7, CF, CG, CH, CI, CJ, CK, CL int32
	var CM, CN, l8, jM, jN, jO, jP, jQ, a5, a6, CO, CP, CQ, CR, CS, CT int32
	var CU, CV, CW, CX, CY, CZ, C0, C1, l9, C2, do, dp, dq, dr, ds, hC int32
	var hD, hE, hF, hG, hH, ma, C3, jR, d0, d1, d2, mb, bj, C4, hI, hJ int32
	var hK, mc, md, me, C5, jS, jT, jU, jV, C6, C7, mf, mg, mh, mi, mj int32
	var mk, ml, C8, jW, jX, jY, jZ, aC, aD, aE, aF, aG, C9, Da, Db, Dc int32
	var Dd, De, Df, Dg, Dh, j0, Di, Dj, Dk, Dl, mm, mn, mo, mp, j1, Dm int32
	var Dn, Do, Dp, mq, hL, hM, hN, hO, d3, d4, d5, Dq, Dr, Ds, Dt, Du int32
	var Dv, Dw, Dx, Dy, Dz, cC, cD, cE, cF, DA, DB, DC, DD, DE, DF, hP int32
	var hQ, hR, DG, bk, bl, bm, DH, B, C, D, j2, ag, ah, ai, mr, dt int32
	var du, dv, DI, DJ, DK, DL, DM, DN, j3, j4, j5, j6, j7, j8, ms, mt int32
	var mu, mv, mw, mx, my, DO, d6, d7, d8, d9, cG, cH, cI, cJ, cK, DP int32
	var hS, hT, hU, hV, hW, hX, hY, DQ, e8, j9, ka, kb, kc, kd, ke, mz int32
	var DR, DS, DT, DU, DV, DW, DX, DY, DZ, D0, D1, D2, D3, D4, mA, mB int32
	var mC, mD, D5, D6, kf, D7, D8, D9, mE, mF, mG, mH, mI, Ea, aV, aW int32
	var aX, aY, mJ, H, I, ea, eb, ec, ed, Eb, Ec, Ed, Ee, Ef, Eg, Eh int32
	var Ei, Ej, Ek, El, Em, En, Eo, mK, e9, fa, fb, fc, fd, fe, ff, fg int32
	var fh, fi, fj, fk, fl, hZ, Ep, Eq, Er, Es, Et, Eu, Ev, Ew, Ex, Ey int32
	var Ez, EA, EB, EC, ED, EE, EF, EG, F, J, K, L, N, O, P, Q int32
	var R, S, T, EH, EI, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, EJ int32
	var EK, ia, ib, ic, id, ie, ig, ih, ii, ij, n, o, p, q, r, s int32
	var t, u, v, w, EL, EM, ik, il, im, in, io, ip, iq, ir, is, kg int32
	var kh, ki, kj, kk, kl, km, kn, ko, EN, EO, it, iu, iv, iw, ix, iy int32
	var iz, iA, ap, aq, ar, as, at, au, av, aw, EP, EQ, iB, iC, ee, iD int32
	var iE, iF, iG, ER, ES, aH, aI, aJ, aK, aL, aM, ET, EU, iH, iI, iJ int32
	var iK, iL, kp, kq, kr, ks, kt, EV, EW, iM, iN, iO, iP, iQ, iR, iS int32
	var iT, EX, EY, iU, iV, iW, iX, iY, iZ, mL, EZ, E0, ku, kv, E1, acW int32
	var acX, acY, mM, mN, E2, E3, E4, E5, c, d, e, acZ, E6, ac0, ac1, mO int32
	var E7, kw, ac2, E8, E9, ac3, ac4, ac5, ac6, cL, ac7, ac8, Fa, mP, mQ int32
	var ac9, ada, adb, adc, add, ade int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Fk, Lm, LG, LU, Mh, My, MP, M0, Ne, NC, NT, Og, OA, OO, O2, Pg
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = PE, P0, P8, QA, QN, Q3, Rm, Rz, RM, RZ, R8, St, SJ, S2, Tg, Tt
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = TG, TT, T7, Uk, UA, UQ, U3, Vg, Vo, VP, V5, Wl, WB, WU, Xg, Xx
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = XP, X5, Yk, Ys, YQ, Y9, Zi, ZX, aai, aaw, abh, abD, abU, acb, acs, acJ
	Fb = m.G0
	b = Fb - 256
	m.G0 = b
	Fc = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(Fc)+uint32(_consts[0])))
	if mR == 0 {
		goto e6
	}
	if mR != l0 {
		goto e7
	}
	mP = 0
	mQ = b
bx:
	m.G0 = mQ + 256
	return mP
e6:
	mS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < mS {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = mS + 1
e8:
	mT = m.G1
	*(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[0]))) = l0
	i0 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[1]))) = i0
	kx = 0
	if i0 != 0 {
		goto e9
	}
	c = b
	d = kx
	e = 1
a:
	acZ = m.G1
	E6 = *(*int32)(unsafe.Add(a, uint32(acZ)+uint32(_consts[0])))
	if E6 == 0 {
		goto fa
	}
	ac0 = m.G1
	ac1 = *(*int32)(unsafe.Add(a, uint32(ac0)+uint32(_consts[1])))
	if d^1|base.B2i32(ac1 == 0) != 0 {
		kw = E6
		goto fb
	}
	mO = m.G1
	Fn1817(m, mO+17112, e, mO+1609)
	a = m.M
	E7 = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[0])))
	if E7 == 0 {
		cL = c
		goto s
	}
	kw = E7
fb:
	ac2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(ac2)+uint32(_consts[0]))) = 0
	E8 = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < E8 {
		cL = c
		goto s
	}
	E9 = E8 + -1
	*(*int32)(unsafe.Add(a, uint32(kw))) = E9
	if E9 != 0 {
		cL = c
		goto s
	}
	m.Env.X_Py_Dealloc(m, kw)
	a = m.M
	cL = c
s:
	ac7 = m.G1
	ac8 = *(*int32)(unsafe.Add(a, uint32(ac7)+uint32(_consts[0])))
	if ac8 != 0 {
		goto fc
	}
	Fa = -1
fd:
	mP = Fa
	mQ = cL
	goto bx
e7:
	Fd = m.G1
	Fe = m.G6
	Ff = *(*int32)(unsafe.Add(a, uint32(Fe)))
	m.Env.PyErr_SetString(m, Ff, Fd+100659)
	a = m.M
	mP = -1
	mQ = b
	goto bx
e9:
	mU = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < mU {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(i0))) = mU + 1
fe:
	mV = m.G1
	mW = m.Env.PyImport_AddModuleRef(m, mV+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[2]))) = mW
	if mW == 0 {
		c = b
		d = kx
		e = 1
		goto a
	}
	mX = m.G1
	mY = m.Env.PyImport_AddModuleRef(m, mX+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[3]))) = mY
	if mY == 0 {
		c = b
		d = kx
		e = 1
		goto a
	}
	mZ = 0
	ky = m.G1
	Fg = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[0])))
	Fh = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[2])))
	Fi = m.Env.PyObject_SetAttrString(m, Fg, ky+84169, Fh)
	a = m.M
	if !(mZ <= Fi) {
		c = b
		d = mZ
		e = 1
		goto a
	}
	Fj = m.G7
	kz = *(*int32)(unsafe.Add(a, uint32(Fj)))
	if kz&-65536 == 51314688 {
		goto ff
	}
	m0 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(kz) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(kz)>>(uint(m0)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	kA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = kA + 17117
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = kA + 46433
	m1 = b + 48
	Fk = m.Env.PyOS_snprintf(m, m1, int32(200), kA+68343, b+m0)
	a = m.M
	m2 = 1
	kB = 0
	Fl = m.Env.PyErr_WarnEx(m, kB, m1, m2)
	a = m.M
	if Fl < kB {
		c = b
		d = kB
		e = m2
		goto a
	}
ff:
	m3 = 0
	Fm = m.G1
	m4 = m.Env.PyTuple_New(m, m3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[4]))) = m4
	if m4 == 0 {
		c = b
		d = m3
		e = 1
		goto a
	}
	m5 = 0
	m6 = m.G1
	m7 = m.Env.PyBytes_FromStringAndSize(m, m6+104833, m5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[5]))) = m7
	if m7 == 0 {
		c = b
		d = m5
		e = 1
		goto a
	}
	m8 = 0
	m9 = m.G1
	na = m.Env.PyUnicode_FromStringAndSize(m, m9+104833, m8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[6]))) = na
	if na == 0 {
		c = b
		d = m8
		e = 1
		goto a
	}
	kC = 0
	aN = m.Env.PyBytes_FromStringAndSize(m, kC, int32(10504))
	a = m.M
	if aN == kC {
		c = b
		d = kC
		e = 1
		goto a
	}
	fm = aN + 16
	nb = 0
	nc = nb
	kD = nb
fg:
	Fn = m.G1
	Fo = int32(*(*uint8)(unsafe.Add(a, uint32(Fn+169776+kD))))
	ef = nc
	i1 = Fo | 65280
	dw = kD + 1
fh:
	if i1&1 == 0 {
		goto fi
	}
	Fp = m.G1
	Fq = int32(*(*uint8)(unsafe.Add(a, uint32(Fp+169776+dw))))
	*(*uint8)(unsafe.Add(a, uint32(fm+ef))) = uint8(Fq)
	nd = 1
	i3 = ef + nd
	i4 = dw + nd
fj:
	if 10504 <= uint32(i3) {
		goto fk
	}
	if i1&512 == 0 {
		nc = i3
		kD = i4
		goto fg
	}
	ef = i3
	i1 = int32(uint32(i1) >> 1)
	dw = i4
	goto fh
fk:
	if i4 != 7142 {
		goto fl
	}
	kI = 0
	kJ = kI
	i5 = kI
	kK = kI
fm:
	Fu = m.G1
	Fv = int32(*(*uint16)(unsafe.Add(a, uint32(Fu+167664+i5))))
	nh = Fv & 511
	ni = 0
	i6 = m.Env.PyUnicode_DecodeUTF8(m, fm+kJ, nh, ni)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i6
	if i6 == ni {
		i7 = i6
		goto by
	}
	if uint32(kK) < 91 {
		i7 = i6
		goto by
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	Fw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	i7 = Fw
by:
	if i7 != 0 {
		goto fn
	}
	nj = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < nj {
		goto bz
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = nk
	if nk != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bz:
	c = b
	d = 0
	e = 1
	goto a
fi:
	ne = dw + 2
	Fr = m.G1
	nf = Fr + 169776 + dw
	ng = int32(*(*int8)(unsafe.Add(a, uint32(nf))))
	kE = ng & 255
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(nf+1))))
	if ng <= -1 {
		goto fo
	}
	kF = ne
	i2 = fn
	kG = kE
bA:
	kH = i2 + 3
	if kH == 0 {
		goto fp
	}
	base.MemoryCopy(m, fm+ef, fm+(ef-(kG+i2))+-3, kH)
fp:
	i3 = kH + ef
	i4 = kF
	goto fj
fo:
	if !(base.I32_extend8_s(fn) < 0) {
		kF = ne
		i2 = fn & 31
		kG = fn<<2&384 + kE
		goto bA
	}
	Fs = m.G1
	Ft = int32(*(*uint8)(unsafe.Add(a, uint32(Fs+169776+dw+2))))
	kF = dw + 3
	i2 = Ft
	kG = fn<<7&16256 + kE
	goto bA
bB:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	c = b
	d = E4
	e = E5
	goto a
fl:
	acW = m.G1
	acX = m.G6
	acY = *(*int32)(unsafe.Add(a, uint32(acX)))
	m.Env.PyErr_SetString(m, acY, acW+67512)
	a = m.M
	mM = 0
	mN = 1
	E2 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < E2 {
		c = b
		d = mM
		e = mN
		goto a
	}
	E3 = E2 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = E3
	if E3 != 0 {
		c = b
		d = mM
		e = mN
		goto a
	}
	E4 = mM
	E5 = mN
	goto bB
fq:
	kL = nl
	i8 = -252
fr:
	nn = m.G1
	Fy = int32(*(*uint16)(unsafe.Add(a, uint32(nn+169520+i8+252))))
	no = Fy & 511
	np = m.Env.PyBytes_FromStringAndSize(m, fm+kL, no)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nn+887492+i8+2624))) = np
	if np != 0 {
		goto fs
	}
	kM = 0
	kN = 1
	nq = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < nq {
		c = b
		d = kM
		e = kN
		goto a
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = nr
	if nr == 0 {
		E4 = kM
		E5 = kN
		goto bB
	}
	c = b
	d = kM
	e = kN
	goto a
fn:
	Fx = m.G1
	*(*int32)(unsafe.Add(a, uint32(Fx+887492+i5+516))) = i7
	nl = kJ + nh
	nm = kK + 1
	if nm != 464 {
		kJ = nl
		i5 = i5 + 4
		kK = nm
		goto fm
	}
	goto fq
ft:
	nt = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < nt {
		goto bC
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = nu
	if nu != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bC:
	kO = 516
fu:
	nv = 0
	i9 = 1
	Fz = m.G1
	FA = *(*int32)(unsafe.Add(a, uint32(Fz+887492+kO)))
	FB = m.Env.PyObject_Hash(m, FA)
	a = m.M
	if FB == -1 {
		c = b
		d = nv
		e = i9
		goto a
	}
	nw = kO + 4
	if nw != 2624 {
		kO = nw
		goto fu
	}
	FC = m.G1
	nx = m.Env.PyFloat_FromDouble(m, float64(1e-08))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(FC)+uint32(_consts[7]))) = nx
	if nx == 0 {
		c = b
		d = nv
		e = i9
		goto a
	}
	cM = 0
	FD = m.G1
	ny = m.Env.PyLong_FromLong(m, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(FD)+uint32(_consts[8]))) = ny
	if ny == cM {
		c = b
		d = cM
		e = i9
		goto a
	}
	FE = m.G1
	nz = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(FE)+uint32(_consts[9]))) = nz
	if nz == 0 {
		c = b
		d = cM
		e = i9
		goto a
	}
	fo = 1
	FF = m.G1
	nA = m.Env.PyLong_FromLong(m, fo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(FF)+uint32(_consts[10]))) = nA
	if nA == 0 {
		c = b
		d = cM
		e = fo
		goto a
	}
	FG = m.G1
	nB = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(FG)+uint32(_consts[11]))) = nB
	if nB == 0 {
		c = b
		d = cM
		e = fo
		goto a
	}
	FH = m.G1
	nC = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(FH)+uint32(_consts[12]))) = nC
	if nC == 0 {
		c = b
		d = cM
		e = fo
		goto a
	}
	FI = m.G1
	nD = m.Env.PyLong_FromLong(m, int32(80))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(FI)+uint32(_consts[13]))) = nD
	if nD == 0 {
		c = b
		d = cM
		e = fo
		goto a
	}
	FJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if FJ != 0 {
		goto d
	}
	nE = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if nE == 0 {
		goto J
	}
	FK = m.G1
	fp = m.Env.PyUnicode_FromStringAndSize(m, FK+94257, int32(9))
	a = m.M
	if fp == 0 {
		goto J
	}
	fq = m.Env.PyObject_GetItem(m, nE, fp)
	a = m.M
	nF = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < nF {
		goto bD
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = nG
	if nG != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
bD:
	if fq == 0 {
		goto J
	}
	nH = m.Env.PyObject_IsTrue(m, fq)
	a = m.M
	nI = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < nI {
		goto bE
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = nJ
	if nJ != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
bE:
	if nH == -1 {
		goto J
	}
	FL = m.G1
	*(*int32)(unsafe.Add(a, uint32(FL)+uint32(_consts[14]))) = nH
fv:
	FO = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = FO
	nL = 1
	fr = m.Env.PyTuple_Pack(m, nL, b)
	a = m.M
	if fr == 0 {
		goto fw
	}
	nM = m.G1
	nN = Fn1789(m, 0, nM+703664, fr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[15]))) = nN
	nO = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < nO {
		nQ = nN
		goto fx
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = nP
	if nP != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
fy:
	FP = m.G1
	FQ = *(*int32)(unsafe.Add(a, uint32(FP)+uint32(_consts[15])))
	nQ = FQ
fx:
	if nQ != 0 {
		goto fz
	}
fw:
	FR = m.Env.PyErr_Occurred(m)
	a = m.M
	if FR != 0 {
		ku = b
		kv = nL
		goto K
	}
fz:
	FS = m.Env.PyErr_Occurred(m)
	a = m.M
	if FS != 0 {
		goto d
	}
	kP = m.G1
	FT = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[15])))
	nR = Fn1789(m, FT, kP+703752, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[16]))) = nR
	if nR != 0 {
		goto fA
	}
	FU = m.Env.PyErr_Occurred(m)
	a = m.M
	if FU != 0 {
		goto d
	}
fA:
	FV = m.G1
	FW = *(*int32)(unsafe.Add(a, uint32(FV)+uint32(_consts[17])))
	if FW == 0 {
		goto fB
	}
	kQ = m.G1
	FX = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[0])))
	FY = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[18])))
	FZ = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[19])))
	F0 = m.Env.PyObject_SetAttr(m, FX, FY, FZ)
	a = m.M
	if F0 < 0 {
		goto d
	}
fB:
	kR = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if kR == 0 {
		goto d
	}
	F1 = m.G1
	F2 = m.Env.PyDict_GetItemString(m, kR, F1+17117)
	a = m.M
	if F2 != 0 {
		goto fC
	}
	nS = m.G1
	F3 = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[0])))
	F4 = m.Env.PyDict_SetItemString(m, kR, nS+17117, F3)
	a = m.M
	if F4 < 0 {
		goto d
	}
fC:
	F5 = Fn1790(m)
	a = m.M
	if F5 < 0 {
		goto d
	}
	F6 = Fn1791(m)
	a = m.M
	if F6 < 0 {
		goto d
	}
	F7 = Fn1792(m)
	a = m.M
	if F7 < 0 {
		goto d
	}
	F8 = Fn1793(m)
	a = m.M
	if F8 < 0 {
		goto d
	}
	F9 = Fn1794(m)
	a = m.M
	if F9 < 0 {
		goto d
	}
	Ga = Fn1795(m)
	a = m.M
	if Ga < 0 {
		goto d
	}
	Gb = Fn1796(m)
	a = m.M
	if Gb < 0 {
		goto d
	}
	Gc = Fn1797(m)
	a = m.M
	if Gc < 0 {
		goto d
	}
	Gd = Fn1798(m)
	a = m.M
	if Gd < 0 {
		goto d
	}
	Ge = Fn1799(m)
	a = m.M
	if Ge < 0 {
		goto d
	}
	Gf = Fn1800(m)
	a = m.M
	if Gf < 0 {
		goto d
	}
	Gg = Fn1801(m)
	a = m.M
	if Gg < 0 {
		goto d
	}
	Gh = Fn1802(m)
	a = m.M
	if Gh < 0 {
		goto d
	}
	Gi = Fn1803(m)
	a = m.M
	if Gi < 0 {
		goto d
	}
	Gj = Fn1804(m)
	a = m.M
	if Gj < 0 {
		goto d
	}
	Gk = m.G1
	Gl = *(*int32)(unsafe.Add(a, uint32(Gk)+uint32(_consts[20])))
	kS = 0
	eg = Fn1805(m, Gl, kS, kS)
	a = m.M
	if eg == kS {
		goto d
	}
	nT = 0
	nU = m.G1
	Gm = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[1])))
	Gn = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[20])))
	Go = m.Env.PyDict_SetItem(m, Gm, Gn, eg)
	a = m.M
	if nT <= Go {
		goto fD
	}
	fj = eg
	fk = 1
	fl = nT
D:
	hZ = 0
	Ep = fj
	Eq = fk
	Er = hZ
	Es = fl
	Et = hZ
	Eu = hZ
	Ev = hZ
	Ew = hZ
fE:
	Ex = Ep
	Ey = Eq
	Ez = Er
	EA = 0
	EB = Es
	EC = Et
	ED = Eu
	EE = Ev
	EF = Ew
fF:
	EG = 0
	F = Ex
	J = Ey
	K = Ez
	L = EG
	N = EA
	O = EB
	P = EC
	Q = ED
	R = EE
	S = EF
	T = EG
f:
	EH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < EH {
		goto bF
	}
	EI = EH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = EI
	if EI != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bF:
	if L == 0 {
		ia = J
		ib = K
		ic = N
		id = O
		ie = P
		ig = Q
		ih = R
		ii = S
		ij = T
		goto af
	}
	h0 = J
	h1 = K
	h2 = L
	h3 = N
	h4 = O
	h5 = P
	h6 = Q
	h7 = R
	h8 = S
	h9 = T
bG:
	EJ = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < EJ {
		ia = h0
		ib = h1
		ic = h3
		id = h4
		ie = h5
		ig = h6
		ih = h7
		ii = h8
		ij = h9
		goto af
	}
	EK = EJ + -1
	*(*int32)(unsafe.Add(a, uint32(h2))) = EK
	if EK != 0 {
		ia = h0
		ib = h1
		ic = h3
		id = h4
		ie = h5
		ig = h6
		ih = h7
		ii = h8
		ij = h9
		goto af
	}
	m.Env.X_Py_Dealloc(m, h2)
	a = m.M
	ia = h0
	ib = h1
	ic = h3
	id = h4
	ie = h5
	ig = h6
	ih = h7
	ii = h8
	ij = h9
af:
	if ij == 0 {
		ik = b
		il = ia
		im = ib
		in = ic
		io = id
		ip = ie
		iq = ig
		ir = ih
		is = ii
		goto ag
	}
	n = b
	o = ia
	p = ib
	q = ic
	r = id
	s = ie
	t = ig
	u = ih
	v = ii
	w = ij
b:
	EL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < EL {
		ik = n
		il = o
		im = p
		in = q
		io = r
		ip = s
		iq = t
		ir = u
		is = v
		goto ag
	}
	EM = EL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = EM
	if EM != 0 {
		ik = n
		il = o
		im = p
		in = q
		io = r
		ip = s
		iq = t
		ir = u
		is = v
		goto ag
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	ik = n
	il = o
	im = p
	in = q
	io = r
	ip = s
	iq = t
	ir = u
	is = v
ag:
	if in == 0 {
		it = ik
		iu = il
		iv = im
		iw = io
		ix = ip
		iy = iq
		iz = ir
		iA = is
		goto ah
	}
	kg = ik
	kh = il
	ki = im
	kj = in
	kk = io
	kl = ip
	km = iq
	kn = ir
	ko = is
fG:
	EN = *(*int32)(unsafe.Add(a, uint32(kj)))
	if 1073741823 < EN {
		it = kg
		iu = kh
		iv = ki
		iw = kk
		ix = kl
		iy = km
		iz = kn
		iA = ko
		goto ah
	}
	EO = EN + -1
	*(*int32)(unsafe.Add(a, uint32(kj))) = EO
	if EO != 0 {
		it = kg
		iu = kh
		iv = ki
		iw = kk
		ix = kl
		iy = km
		iz = kn
		iA = ko
		goto ah
	}
	m.Env.X_Py_Dealloc(m, kj)
	a = m.M
	it = kg
	iu = kh
	iv = ki
	iw = kk
	ix = kl
	iy = km
	iz = kn
	iA = ko
ah:
	if iz == 0 {
		iB = it
		iC = iu
		ee = iv
		iD = iw
		iE = ix
		iF = iy
		iG = iA
		goto ai
	}
	ap = it
	aq = iu
	ar = iv
	as = iw
	at = ix
	au = iy
	av = iz
	aw = iA
j:
	EP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < EP {
		iB = ap
		iC = aq
		ee = ar
		iD = as
		iE = at
		iF = au
		iG = aw
		goto ai
	}
	EQ = EP + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = EQ
	if EQ != 0 {
		iB = ap
		iC = aq
		ee = ar
		iD = as
		iE = at
		iF = au
		iG = aw
		goto ai
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	iB = ap
	iC = aq
	ee = ar
	iD = as
	iE = at
	iF = au
	iG = aw
ai:
	if ee == 0 {
		goto aj
	}
	ER = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < ER {
		goto aj
	}
	ES = ER + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = ES
	if ES != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
aj:
	if iF == 0 {
		iH = iB
		iI = iC
		iJ = iD
		iK = iE
		iL = iG
		goto ak
	}
	aH = iB
	aI = iC
	aJ = iD
	aK = iE
	aL = iF
	aM = iG
m:
	ET = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ET {
		iH = aH
		iI = aI
		iJ = aJ
		iK = aK
		iL = aM
		goto ak
	}
	EU = ET + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = EU
	if EU != 0 {
		iH = aH
		iI = aI
		iJ = aJ
		iK = aK
		iL = aM
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	iH = aH
	iI = aI
	iJ = aJ
	iK = aK
	iL = aM
ak:
	if iK == 0 {
		iM = iH
		iN = iI
		iO = iJ
		iP = iL
		goto al
	}
	kp = iH
	kq = iI
	kr = iJ
	ks = iK
	kt = iL
fH:
	EV = *(*int32)(unsafe.Add(a, uint32(ks)))
	if 1073741823 < EV {
		iM = kp
		iN = kq
		iO = kr
		iP = kt
		goto al
	}
	EW = EV + -1
	*(*int32)(unsafe.Add(a, uint32(ks))) = EW
	if EW != 0 {
		iM = kp
		iN = kq
		iO = kr
		iP = kt
		goto al
	}
	m.Env.X_Py_Dealloc(m, ks)
	a = m.M
	iM = kp
	iN = kq
	iO = kr
	iP = kt
al:
	if iP == 0 {
		iU = iM
		iV = iN
		iW = iO
		goto am
	}
	iQ = iM
	iR = iN
	iS = iO
	iT = iP
bH:
	EX = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < EX {
		iU = iQ
		iV = iR
		iW = iS
		goto am
	}
	EY = EX + -1
	*(*int32)(unsafe.Add(a, uint32(iT))) = EY
	if EY != 0 {
		iU = iQ
		iV = iR
		iW = iS
		goto am
	}
	m.Env.X_Py_Dealloc(m, iT)
	a = m.M
	iU = iQ
	iV = iR
	iW = iS
am:
	if iW == 0 {
		ku = iU
		kv = iV
		goto K
	}
	iX = iU
	iY = iV
	iZ = iW
bI:
	mL = 1
	EZ = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < EZ {
		c = iX
		d = mL
		e = iY
		goto a
	}
	E0 = EZ + -1
	*(*int32)(unsafe.Add(a, uint32(iZ))) = E0
	if E0 != 0 {
		c = iX
		d = mL
		e = iY
		goto a
	}
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
	c = iX
	d = mL
	e = iY
	goto a
fs:
	ns = i8 + 4
	if ns != 0 {
		kL = kL + no
		i8 = ns
		goto fr
	}
	goto ft
d:
	E1 = 1
	c = b
	d = E1
	e = E1
	goto a
K:
	c = ku
	d = 1
	e = kv
	goto a
J:
	nK = 1
	FM = m.G1
	*(*int32)(unsafe.Add(a, uint32(FM)+uint32(_consts[14]))) = nK
	FN = m.Env.PyErr_Occurred(m)
	a = m.M
	if FN != 0 {
		ku = b
		kv = nK
		goto K
	}
	goto fv
fD:
	nV = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < nV {
		goto bJ
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = nW
	if nW != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
bJ:
	kT = 1
	kU = 0
	Gp = m.G1
	Gq = *(*int32)(unsafe.Add(a, uint32(Gp)+uint32(_consts[21])))
	eh = Fn1805(m, Gq, kU, kU)
	a = m.M
	if eh == 0 {
		c = b
		d = kT
		e = 2
		goto a
	}
	nX = m.G1
	Gr = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[1])))
	Gs = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[21])))
	Gt = m.Env.PyDict_SetItem(m, Gr, Gs, eh)
	a = m.M
	if !(0 <= Gt) {
		fj = eh
		fk = 2
		fl = kU
		goto D
	}
	nY = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < nY {
		goto bK
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = nZ
	if nZ != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
bK:
	ja = 0
	Gu = m.G1
	Gv = *(*int32)(unsafe.Add(a, uint32(Gu)+uint32(_consts[22])))
	ei = Fn1805(m, Gv, ja, ja)
	a = m.M
	if ei == 0 {
		c = b
		d = kT
		e = 3
		goto a
	}
	n0 = m.G1
	Gw = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[1])))
	Gx = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[22])))
	Gy = m.Env.PyDict_SetItem(m, Gw, Gx, ei)
	a = m.M
	if !(0 <= Gy) {
		fj = ei
		fk = 3
		fl = ja
		goto D
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < n1 {
		goto bL
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = n2
	if n2 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
bL:
	jb = m.G1
	Gz = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Gz
	GA = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = GA
	GB = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = GB
	GC = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[26])))
	aO = Fn1805(m, GC, b+48, 3)
	a = m.M
	if aO == 0 {
		c = b
		d = kT
		e = 4
		goto a
	}
	kV = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[25])))
	n4 = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[24])))
	ej = 4
	n5 = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[23])))
	ek = Fn1806(m, aO, n5)
	a = m.M
	if ek == 0 {
		fj = aO
		fk = ej
		fl = ja
		goto D
	}
	n6 = 0
	GD = m.G1
	GE = *(*int32)(unsafe.Add(a, uint32(GD)+uint32(_consts[1])))
	GF = m.Env.PyDict_SetItem(m, GE, n5, ek)
	a = m.M
	if GF < n6 {
		ea = aO
		eb = ej
		ec = ek
		ed = n6
		goto w
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < n7 {
		goto bM
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = n8
	if n8 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
bM:
	el = Fn1806(m, aO, n4)
	a = m.M
	if el == 0 {
		H = aO
		I = ej
		goto e
	}
	n9 = 0
	GG = m.G1
	GH = *(*int32)(unsafe.Add(a, uint32(GG)+uint32(_consts[1])))
	GI = m.Env.PyDict_SetItem(m, GH, n4, el)
	a = m.M
	if GI < n9 {
		ea = aO
		eb = ej
		ec = el
		ed = n9
		goto w
	}
	oa = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < oa {
		goto bN
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = ob
	if ob != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
bN:
	em = Fn1806(m, aO, n3)
	a = m.M
	if em == 0 {
		H = aO
		I = ej
		goto e
	}
	oc = 0
	GJ = m.G1
	GK = *(*int32)(unsafe.Add(a, uint32(GJ)+uint32(_consts[1])))
	GL = m.Env.PyDict_SetItem(m, GK, n3, em)
	a = m.M
	if GL < oc {
		aV = aO
		aW = ej
		aX = em
		aY = oc
		goto i
	}
	od = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < od {
		goto bO
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = oe
	if oe != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
bO:
	of = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < of {
		goto bP
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = og
	if og != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bP:
	oh = m.G1
	GM = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = GM
	fs = 1
	GN = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[28])))
	dx = Fn1805(m, GN, b+48, fs)
	a = m.M
	if dx != 0 {
		goto fI
	}
	c = b
	d = fs
	e = 5
	goto a
z:
	F = e9
	J = fa
	K = fb
	L = fc
	N = fd
	O = fe
	P = ff
	Q = fg
	R = fh
	S = fi
	T = 0
	goto f
bQ:
	mK = 0
	e9 = Ei
	fa = Ej
	fb = mK
	fc = Ek
	fd = mK
	fe = El
	ff = Em
	fg = En
	fh = mK
	fi = Eo
	goto z
bR:
	Ei = Ec
	Ej = Ed
	Ek = Ee
	El = Ef
	Em = Eg
	En = 0
	Eo = Eh
	goto bQ
w:
	Eb = 0
	Ec = ea
	Ed = eb
	Ee = ec
	Ef = Eb
	Eg = ed
	Eh = Eb
	goto bR
e:
	fj = H
	fk = I
	fl = 0
	goto D
i:
	mJ = 0
	Ei = aV
	Ej = aW
	Ek = aX
	El = mJ
	Em = mJ
	En = aY
	Eo = mJ
	goto bQ
fI:
	oi = 5
	GO = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(GO)+uint32(_consts[27])))
	en = Fn1806(m, dx, oj)
	a = m.M
	if en == 0 {
		H = dx
		I = oi
		goto e
	}
	ok = 0
	GP = m.G1
	GQ = *(*int32)(unsafe.Add(a, uint32(GP)+uint32(_consts[1])))
	GR = m.Env.PyDict_SetItem(m, GQ, oj, en)
	a = m.M
	if GR < ok {
		aV = dx
		aW = oi
		aX = en
		aY = ok
		goto i
	}
	ol = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < ol {
		goto bS
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = om
	if om != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
bS:
	on = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < on {
		goto bT
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = oo
	if oo != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
bT:
	kW = m.G1
	GS = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = GS
	GT = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = GT
	GU = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[31])))
	bn = Fn1805(m, GU, b+48, 2)
	a = m.M
	if bn == 0 {
		c = b
		d = fs
		e = 6
		goto a
	}
	op = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[30])))
	jc = 6
	or = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[29])))
	eo = Fn1806(m, bn, or)
	a = m.M
	if eo == 0 {
		H = bn
		I = jc
		goto e
	}
	os = 0
	GV = m.G1
	GW = *(*int32)(unsafe.Add(a, uint32(GV)+uint32(_consts[1])))
	GX = m.Env.PyDict_SetItem(m, GW, or, eo)
	a = m.M
	if GX < os {
		ea = bn
		eb = jc
		ec = eo
		ed = os
		goto w
	}
	ot = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < ot {
		goto bU
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = ou
	if ou != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
bU:
	ep = Fn1806(m, bn, oq)
	a = m.M
	if ep == 0 {
		H = bn
		I = jc
		goto e
	}
	ov = 0
	GY = m.G1
	GZ = *(*int32)(unsafe.Add(a, uint32(GY)+uint32(_consts[1])))
	G4 = m.Env.PyDict_SetItem(m, GZ, oq, ep)
	a = m.M
	if G4 < ov {
		aV = bn
		aW = jc
		aX = ep
		aY = ov
		goto i
	}
	ow = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < ow {
		goto bV
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = ox
	if ox != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
bV:
	oy = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < oy {
		goto bW
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = oz
	if oz != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bW:
	dy = m.G1
	Ha = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ha
	Hb = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Hb
	Hc = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Hc
	Hd = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Hd
	He = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = He
	Hf = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Hf
	Hg = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[38])))
	eq = Fn1805(m, Hg, b+48, 6)
	a = m.M
	if eq == 0 {
		c = b
		d = fs
		e = 7
		goto a
	}
	er = m.G1
	Hh = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Hh
	Hi = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Hi
	Hj = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Hj
	Hk = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Hk
	Hl = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Hl
	Hm = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Hm
	kX = 0
fJ:
	oA = *(*int32)(unsafe.Add(a, uint32(b+48+kX)))
	es = Fn1806(m, eq, oA)
	a = m.M
	if es == 0 {
		goto bX
	}
	Hn = m.G1
	Ho = *(*int32)(unsafe.Add(a, uint32(Hn)+uint32(_consts[1])))
	Hp = m.Env.PyDict_SetItem(m, Ho, oA, es)
	a = m.M
	if Hp < 0 {
		goto bX
	}
	oB = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < oB {
		goto bY
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = oC
	if oC != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
bY:
	oD = kX + 4
	if oD != 24 {
		kX = oD
		goto fJ
	}
	oE = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < oE {
		goto bZ
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = oF
	if oF != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
bZ:
	Z = m.G1
	Hq = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Hq
	Hr = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Hr
	Hs = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Hs
	Ht = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Ht
	Hu = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Hu
	Hv = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Hv
	Hw = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Hw
	ac9 = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = ac9
	Hx = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Hx
	Hy = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Hy
	Hz = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Hz
	HA = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = HA
	HB = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = HB
	ada = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ada
	adb = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = adb
	HC = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[54])))
	et = Fn1805(m, HC, b+48, 18)
	a = m.M
	if et != 0 {
		goto fK
	}
	c = b
	d = fs
	e = 8
	goto a
an:
	Ea = 0
	Ec = mF
	Ed = mG
	Ee = mH
	Ef = mI
	Eg = Ea
	Eh = Ea
	goto bR
fK:
	aj = m.G1
	HD = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HD
	HE = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = HE
	HF = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = HF
	HG = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = HG
	HH = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = HH
	HI = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = HI
	HJ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = HJ
	adc = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = adc
	HK = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = HK
	HL = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = HL
	HM = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = HM
	HN = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = HN
	HO = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = HO
	add = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = add
	ade = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ade
	kY = 0
fL:
	oG = *(*int32)(unsafe.Add(a, uint32(b+48+kY)))
	eu = Fn1806(m, et, oG)
	a = m.M
	if eu == 0 {
		goto b0
	}
	HP = m.G1
	HQ = *(*int32)(unsafe.Add(a, uint32(HP)+uint32(_consts[1])))
	HR = m.Env.PyDict_SetItem(m, HQ, oG, eu)
	a = m.M
	if HR < 0 {
		goto b0
	}
	oH = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < oH {
		goto b1
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = oI
	if oI != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
b1:
	oJ = kY + 4
	if oJ != 72 {
		kY = oJ
		goto fL
	}
	oK = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < oK {
		goto b2
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = oL
	if oL != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
b2:
	oM = m.G1
	HS = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HS
	oN = 1
	HT = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[56])))
	dz = Fn1805(m, HT, b+48, oN)
	a = m.M
	if dz != 0 {
		goto fM
	}
	c = b
	d = oN
	e = 29
	goto a
bX:
	mF = eq
	mG = 7
	mH = es
	mI = 0
	goto an
b3:
	pk = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < pk {
		goto b4
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = pl
	if pl != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
b4:
	if pj == 0 {
		goto L
	}
	pm = m.G1
	IA = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = IA
	IB = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[58])))
	dC = Fn1805(m, IB, b+48, 1)
	a = m.M
	if dC != 0 {
		goto fN
	}
	c = b
	d = 1
	e = 45
	goto a
b5:
	mF = ex
	mG = 32
	mH = ey
	mI = 0
	goto an
b0:
	mF = et
	mG = 8
	mH = eu
	mI = 0
	goto an
fM:
	oO = 29
	HU = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(HU)+uint32(_consts[55])))
	ev = Fn1806(m, dz, oP)
	a = m.M
	if ev == 0 {
		H = dz
		I = oO
		goto e
	}
	oQ = 0
	HV = m.G1
	HW = *(*int32)(unsafe.Add(a, uint32(HV)+uint32(_consts[1])))
	HX = m.Env.PyDict_SetItem(m, HW, oP, ev)
	a = m.M
	if HX < oQ {
		aV = dz
		aW = oO
		aX = ev
		aY = oQ
		goto i
	}
	oR = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < oR {
		goto b6
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = oS
	if oS != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
b6:
	oT = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < oT {
		goto b7
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = oU
	if oU != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
b7:
	oV = m.G1
	HY = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HY
	kZ = 1
	HZ = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[60])))
	dA = Fn1805(m, HZ, b+48, kZ)
	a = m.M
	if dA == 0 {
		c = b
		d = kZ
		e = 31
		goto a
	}
	oW = 31
	H0 = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[59])))
	ew = Fn1806(m, dA, oX)
	a = m.M
	if ew == 0 {
		H = dA
		I = oW
		goto e
	}
	oY = 0
	H1 = m.G1
	H2 = *(*int32)(unsafe.Add(a, uint32(H1)+uint32(_consts[1])))
	H3 = m.Env.PyDict_SetItem(m, H2, oX, ew)
	a = m.M
	if H3 < oY {
		aV = dA
		aW = oW
		aX = ew
		aY = oY
		goto i
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < oZ {
		goto b8
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = o0
	if o0 != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
b8:
	o1 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < o1 {
		goto b9
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = o2
	if o2 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
b9:
	bH = m.G1
	H4 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H4
	H5 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H5
	H6 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H6
	H7 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H7
	H8 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H8
	H9 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H9
	Ia = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Ia
	Ib = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Ib
	Ic = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[69])))
	ex = Fn1805(m, Ic, b+48, 8)
	a = m.M
	if ex == 0 {
		c = b
		d = kZ
		e = 32
		goto a
	}
	cN = m.G1
	Id = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Id
	Ie = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ie
	If = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = If
	Ig = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Ig
	Ih = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ih
	Ii = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Ii
	Ij = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Ij
	Ik = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Ik
	k0 = 0
fO:
	o3 = *(*int32)(unsafe.Add(a, uint32(b+48+k0)))
	ey = Fn1806(m, ex, o3)
	a = m.M
	if ey == 0 {
		goto b5
	}
	Il = m.G1
	Im = *(*int32)(unsafe.Add(a, uint32(Il)+uint32(_consts[1])))
	In = m.Env.PyDict_SetItem(m, Im, o3, ey)
	a = m.M
	if In < 0 {
		goto b5
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < o4 {
		goto ca
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = o5
	if o5 != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
ca:
	o6 = k0 + 4
	if o6 != 32 {
		k0 = o6
		goto fO
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < o7 {
		goto cb
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = o8
	if o8 != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
cb:
	o9 = m.G1
	Io = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Io
	y = 1
	Ip = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[71])))
	dB = Fn1805(m, Ip, b+48, y)
	a = m.M
	if dB == 0 {
		c = b
		d = y
		e = 42
		goto a
	}
	pa = 42
	Iq = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[70])))
	ez = Fn1806(m, dB, pb)
	a = m.M
	if ez == 0 {
		H = dB
		I = pa
		goto e
	}
	pc = 0
	Ir = m.G1
	Is = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[1])))
	It = m.Env.PyDict_SetItem(m, Is, pb, ez)
	a = m.M
	if It < pc {
		aV = dB
		aW = pa
		aX = ez
		aY = pc
		goto i
	}
	pd = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < pd {
		goto cc
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = pe
	if pe != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
cc:
	pf = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < pf {
		goto cd
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = pg
	if pg != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
cd:
	Iu = m.G1
	Iv = *(*int32)(unsafe.Add(a, uint32(Iu)+uint32(_consts[39])))
	bo = Fn1807(m, Iv)
	a = m.M
	if bo == 0 {
		c = b
		d = y
		e = 44
		goto a
	}
	Iw = m.G9
	if bo == Iw {
		goto ce
	}
	Ix = m.G10
	if bo == Ix {
		goto ce
	}
	Iy = m.G5
	if bo != Iy {
		goto fP
	}
ce:
	Iz = m.G9
	pj = base.B2i32(bo == Iz)
	goto b3
fP:
	ph = 0
	pi = m.Env.PyObject_IsTrue(m, bo)
	a = m.M
	if ph <= pi {
		pj = pi
		goto b3
	}
	fj = bo
	fk = 44
	fl = ph
	goto D
cf:
	mE = 0
	Ex = U
	Ey = aZ
	Ez = mE
	EA = eM
	EB = D7
	EC = D8
	ED = mE
	EE = mE
	EF = D9
	goto fF
cg:
	kf = 0
	e9 = U
	fa = aZ
	fb = kf
	fc = aa
	fd = eM
	fe = D5
	ff = kf
	fg = kf
	fh = kf
	fi = D6
	goto z
ao:
	F = U
	J = aZ
	K = a0
	L = aa
	N = cP
	O = mA
	P = mB
	Q = mC
	R = 0
	S = mD
	T = ak
	goto f
ch:
	mA = D2
	mB = D3
	mC = 0
	mD = D4
	goto ao
L:
	k6 = m.G1
	JU = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[1])))
	JV = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[72])))
	JW = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[73])))
	JX = m.Env.PyDict_SetItem(m, JU, JV, JW)
	a = m.M
	if 0 <= JX {
		goto fQ
	}
	c = b
	d = y
	e = 56
	goto a
fN:
	pn = 45
	IC = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(IC)+uint32(_consts[57])))
	eA = Fn1806(m, dC, po)
	a = m.M
	if eA == 0 {
		H = dC
		I = pn
		goto e
	}
	pp = 0
	ID = m.G1
	IE = *(*int32)(unsafe.Add(a, uint32(ID)+uint32(_consts[1])))
	IF = m.Env.PyDict_SetItem(m, IE, po, eA)
	a = m.M
	if IF < pp {
		aV = dC
		aW = pn
		aX = eA
		aY = pp
		goto i
	}
	pq = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < pq {
		goto ci
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = pr
	if pr != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
ci:
	ps = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < ps {
		goto cj
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = pt
	if pt != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
cj:
	pu = m.G1
	IG = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = IG
	IH = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[75])))
	dD = Fn1805(m, IH, b+48, 1)
	a = m.M
	if dD == 0 {
		c = b
		d = 1
		e = 46
		goto a
	}
	pv = 46
	II = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(II)+uint32(_consts[74])))
	eB = Fn1806(m, dD, pw)
	a = m.M
	if eB == 0 {
		H = dD
		I = pv
		goto e
	}
	px = 0
	IJ = m.G1
	IK = *(*int32)(unsafe.Add(a, uint32(IJ)+uint32(_consts[1])))
	IL = m.Env.PyDict_SetItem(m, IK, pw, eB)
	a = m.M
	if IL < px {
		aV = dD
		aW = pv
		aX = eB
		aY = px
		goto i
	}
	py = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < py {
		goto ck
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = pz
	if pz != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
ck:
	pA = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < pA {
		goto cl
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = pB
	if pB != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
cl:
	pC = m.G1
	IM = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = IM
	IN = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[77])))
	dE = Fn1805(m, IN, b+48, 1)
	a = m.M
	if dE == 0 {
		c = b
		d = 1
		e = 48
		goto a
	}
	pD = 48
	IO = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(IO)+uint32(_consts[76])))
	eC = Fn1806(m, dE, pE)
	a = m.M
	if eC == 0 {
		H = dE
		I = pD
		goto e
	}
	pF = 0
	IP = m.G1
	IQ = *(*int32)(unsafe.Add(a, uint32(IP)+uint32(_consts[1])))
	IR = m.Env.PyDict_SetItem(m, IQ, pE, eC)
	a = m.M
	if IR < pF {
		aV = dE
		aW = pD
		aX = eC
		aY = pF
		goto i
	}
	pG = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < pG {
		goto cm
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = pH
	if pH != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
cm:
	pI = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < pI {
		goto cn
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = pJ
	if pJ != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
cn:
	pK = m.G1
	IS = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = IS
	IT = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[79])))
	dF = Fn1805(m, IT, b+48, 1)
	a = m.M
	if dF == 0 {
		c = b
		d = 1
		e = 49
		goto a
	}
	pL = 49
	IU = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(IU)+uint32(_consts[78])))
	eD = Fn1806(m, dF, pM)
	a = m.M
	if eD == 0 {
		H = dF
		I = pL
		goto e
	}
	pN = 0
	IV = m.G1
	IW = *(*int32)(unsafe.Add(a, uint32(IV)+uint32(_consts[1])))
	IX = m.Env.PyDict_SetItem(m, IW, pM, eD)
	a = m.M
	if IX < pN {
		aV = dF
		aW = pL
		aX = eD
		aY = pN
		goto i
	}
	pO = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < pO {
		goto co
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = pP
	if pP != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
co:
	pQ = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < pQ {
		goto cp
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = pR
	if pR != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
cp:
	pS = m.G1
	IY = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = IY
	IZ = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[81])))
	dG = Fn1805(m, IZ, b+48, 1)
	a = m.M
	if dG == 0 {
		c = b
		d = 1
		e = 50
		goto a
	}
	pT = 50
	I0 = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(I0)+uint32(_consts[80])))
	eE = Fn1806(m, dG, pU)
	a = m.M
	if eE == 0 {
		H = dG
		I = pT
		goto e
	}
	pV = 0
	I1 = m.G1
	I2 = *(*int32)(unsafe.Add(a, uint32(I1)+uint32(_consts[1])))
	I3 = m.Env.PyDict_SetItem(m, I2, pU, eE)
	a = m.M
	if I3 < pV {
		aV = dG
		aW = pT
		aX = eE
		aY = pV
		goto i
	}
	pW = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < pW {
		goto cq
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = pX
	if pX != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
cq:
	pY = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < pY {
		goto cr
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = pZ
	if pZ != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
cr:
	p0 = m.G1
	I4 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I4
	I5 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[83])))
	dH = Fn1805(m, I5, b+48, 1)
	a = m.M
	if dH == 0 {
		c = b
		d = 1
		e = 51
		goto a
	}
	p1 = 51
	I6 = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(I6)+uint32(_consts[82])))
	eF = Fn1806(m, dH, p2)
	a = m.M
	if eF == 0 {
		H = dH
		I = p1
		goto e
	}
	p3 = 0
	I7 = m.G1
	I8 = *(*int32)(unsafe.Add(a, uint32(I7)+uint32(_consts[1])))
	I9 = m.Env.PyDict_SetItem(m, I8, p2, eF)
	a = m.M
	if I9 < p3 {
		aV = dH
		aW = p1
		aX = eF
		aY = p3
		goto i
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < p4 {
		goto cs
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = p5
	if p5 != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
cs:
	p6 = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < p6 {
		goto ct
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = p7
	if p7 != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
ct:
	eG = m.G1
	Ja = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ja
	Jb = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Jb
	Jc = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Jc
	Jd = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Jd
	Je = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Je
	Jf = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[69])))
	G = Fn1805(m, Jf, b+48, 5)
	a = m.M
	if G == 0 {
		c = b
		d = 1
		e = 52
		goto a
	}
	ft = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[88])))
	p9 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[87])))
	qa = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[86])))
	qb = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[85])))
	bp = 52
	qc = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[84])))
	eH = Fn1806(m, G, qc)
	a = m.M
	if eH == 0 {
		H = G
		I = bp
		goto e
	}
	qd = 0
	Jg = m.G1
	Jh = *(*int32)(unsafe.Add(a, uint32(Jg)+uint32(_consts[1])))
	Ji = m.Env.PyDict_SetItem(m, Jh, qc, eH)
	a = m.M
	if Ji < qd {
		ea = G
		eb = bp
		ec = eH
		ed = qd
		goto w
	}
	qe = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < qe {
		goto cu
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = qf
	if qf != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
cu:
	eI = Fn1806(m, G, qb)
	a = m.M
	if eI == 0 {
		H = G
		I = bp
		goto e
	}
	qg = 0
	Jj = m.G1
	Jk = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[1])))
	Jl = m.Env.PyDict_SetItem(m, Jk, qb, eI)
	a = m.M
	if Jl < qg {
		ea = G
		eb = bp
		ec = eI
		ed = qg
		goto w
	}
	qh = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < qh {
		goto cv
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = qi
	if qi != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
cv:
	eJ = Fn1806(m, G, qa)
	a = m.M
	if eJ == 0 {
		H = G
		I = bp
		goto e
	}
	qj = 0
	Jm = m.G1
	Jn = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[1])))
	Jo = m.Env.PyDict_SetItem(m, Jn, qa, eJ)
	a = m.M
	if Jo < qj {
		ea = G
		eb = bp
		ec = eJ
		ed = qj
		goto w
	}
	qk = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < qk {
		goto cw
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = ql
	if ql != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
cw:
	eK = Fn1806(m, G, p9)
	a = m.M
	if eK == 0 {
		H = G
		I = bp
		goto e
	}
	qm = 0
	Jp = m.G1
	Jq = *(*int32)(unsafe.Add(a, uint32(Jp)+uint32(_consts[1])))
	Jr = m.Env.PyDict_SetItem(m, Jq, p9, eK)
	a = m.M
	if Jr < qm {
		ea = G
		eb = bp
		ec = eK
		ed = qm
		goto w
	}
	qn = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < qn {
		goto cx
	}
	qo = qn + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = qo
	if qo != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
cx:
	eL = Fn1806(m, G, p8)
	a = m.M
	if eL == 0 {
		H = G
		I = bp
		goto e
	}
	qp = 0
	Js = m.G1
	Jt = *(*int32)(unsafe.Add(a, uint32(Js)+uint32(_consts[1])))
	Ju = m.Env.PyDict_SetItem(m, Jt, p8, eL)
	a = m.M
	if Ju < qp {
		aV = G
		aW = bp
		aX = eL
		aY = qp
		goto i
	}
	qq = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < qq {
		goto cy
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = qr
	if qr != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
cy:
	qs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < qs {
		goto cz
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = qt
	if qt != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
cz:
	Jv = m.G1
	Jw = *(*int32)(unsafe.Add(a, uint32(Jv)+uint32(_consts[46])))
	U = Fn1807(m, Jw)
	a = m.M
	if U == 0 {
		ku = b
		kv = 54
		goto K
	}
	eM = 0
	aZ = 54
	Jx = m.G1
	Jy = *(*int32)(unsafe.Add(a, uint32(Jx)+uint32(_consts[89])))
	aa = Fn1807(m, Jy)
	a = m.M
	if aa == 0 {
		k1 = 0
		D7 = k1
		D8 = k1
		D9 = k1
		goto cf
	}
	Jz = m.G1
	JA = *(*int32)(unsafe.Add(a, uint32(Jz)+uint32(_consts[41])))
	ak = Fn1807(m, JA)
	a = m.M
	if ak == 0 {
		qu = 0
		D5 = qu
		D6 = qu
		goto cg
	}
	JB = m.G1
	JC = *(*int32)(unsafe.Add(a, uint32(JB)+uint32(_consts[52])))
	dI = Fn1807(m, JC)
	a = m.M
	if dI == 0 {
		eN = 0
		F = U
		J = aZ
		K = eN
		L = aa
		N = eM
		O = eN
		P = eN
		Q = eN
		R = eN
		S = eN
		T = ak
		goto f
	}
	JD = m.G1
	JE = *(*int32)(unsafe.Add(a, uint32(JD)+uint32(_consts[41])))
	eO = Fn1807(m, JE)
	a = m.M
	if eO == 0 {
		eP = 0
		F = U
		J = aZ
		K = eP
		L = aa
		N = dI
		O = eP
		P = eP
		Q = eP
		R = eP
		S = eP
		T = ak
		goto f
	}
	a0 = Fn1808(m, dI, eO)
	a = m.M
	if a0 == 0 {
		fu = 0
		F = U
		J = aZ
		K = fu
		L = aa
		N = dI
		O = fu
		P = fu
		Q = fu
		R = eO
		S = fu
		T = ak
		goto f
	}
	qv = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < qv {
		goto cA
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = qw
	if qw != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
cA:
	qx = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < qx {
		goto cB
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = qy
	if qy != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
cB:
	JF = m.G1
	JG = *(*int32)(unsafe.Add(a, uint32(JF)+uint32(_consts[52])))
	cO = Fn1807(m, JG)
	a = m.M
	if cO == 0 {
		fv = 0
		F = U
		J = aZ
		K = a0
		L = aa
		N = eM
		O = fv
		P = fv
		Q = fv
		R = fv
		S = fv
		T = ak
		goto f
	}
	JH = m.G1
	JI = *(*int32)(unsafe.Add(a, uint32(JH)+uint32(_consts[41])))
	eQ = Fn1807(m, JI)
	a = m.M
	if eQ == 0 {
		jd = 0
		F = U
		J = aZ
		K = a0
		L = aa
		N = eM
		O = jd
		P = jd
		Q = jd
		R = cO
		S = jd
		T = ak
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eQ
	JJ = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = JJ
	eR = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if eR == 0 {
		je = 0
		F = U
		J = aZ
		K = a0
		L = aa
		N = eQ
		O = je
		P = je
		Q = je
		R = cO
		S = je
		T = ak
		goto f
	}
	qz = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < qz {
		goto cC
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = qA
	if qA != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
cC:
	cP = Fn1808(m, cO, eR)
	a = m.M
	if cP == 0 {
		k2 = 0
		F = U
		J = aZ
		K = a0
		L = aa
		N = eM
		O = k2
		P = k2
		Q = eR
		R = cO
		S = k2
		T = ak
		goto f
	}
	qB = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < qB {
		goto cD
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = qC
	if qC != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
cD:
	qD = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < qD {
		goto cE
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = qE
	if qE != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
cE:
	JK = m.G1
	JL = *(*int32)(unsafe.Add(a, uint32(JK)+uint32(_consts[52])))
	bI = Fn1807(m, JL)
	a = m.M
	if bI == 0 {
		k3 = 0
		D2 = k3
		D3 = k3
		D4 = k3
		goto ch
	}
	JM = m.G1
	JN = *(*int32)(unsafe.Add(a, uint32(JM)+uint32(_consts[41])))
	dJ = Fn1807(m, JN)
	a = m.M
	if dJ == 0 {
		k4 = 0
		mA = k4
		mB = k4
		mC = bI
		mD = k4
		goto ao
	}
	JO = m.G1
	JP = *(*int32)(unsafe.Add(a, uint32(JO)+uint32(_consts[41])))
	eS = Fn1807(m, JP)
	a = m.M
	if eS == 0 {
		k5 = 0
		F = U
		J = aZ
		K = a0
		L = aa
		N = cP
		O = k5
		P = k5
		Q = bI
		R = dJ
		S = k5
		T = ak
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dJ
	JQ = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = JQ
	eT = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if eT == 0 {
		qF = 0
		F = U
		J = aZ
		K = a0
		L = aa
		N = cP
		O = qF
		P = eS
		Q = bI
		R = dJ
		S = qF
		T = ak
		goto f
	}
	qG = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < qG {
		goto cF
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = qH
	if qH != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
cF:
	qI = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < qI {
		goto cG
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = qJ
	if qJ != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
cG:
	eU = Fn1808(m, bI, eT)
	a = m.M
	if eU == 0 {
		qK = 0
		mA = qK
		mB = qK
		mC = bI
		mD = eT
		goto ao
	}
	qL = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < qL {
		goto cH
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = qM
	if qM != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
cH:
	qN = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < qN {
		goto cI
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = qO
	if qO != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	eV = m.Env.PyTuple_FromArray(m, b+48, int32(4))
	a = m.M
	if eV == 0 {
		qP = 0
		D2 = qP
		D3 = eU
		D4 = qP
		goto ch
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < qQ {
		goto cJ
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = qR
	if qR != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
cJ:
	qS = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < qS {
		goto cK
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = qT
	if qT != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
cK:
	qU = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < qU {
		goto cL
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = qV
	if qV != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
cL:
	qW = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < qW {
		goto cM
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = qX
	if qX != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
cM:
	eW = Fn1808(m, aa, eV)
	a = m.M
	if eW == 0 {
		D5 = 0
		D6 = eV
		goto cg
	}
	qY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < qY {
		goto cN
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = qZ
	if qZ != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cN:
	q0 = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < q0 {
		goto cO
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = q1
	if q1 != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
cO:
	eX = Fn1808(m, U, eW)
	a = m.M
	if eX == 0 {
		q2 = 0
		D7 = q2
		D8 = eW
		D9 = q2
		goto cf
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < q3 {
		goto cP
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = q4
	if q4 != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
cP:
	q5 = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < q5 {
		goto cQ
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = q6
	if q6 != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
cQ:
	q7 = 0
	q8 = m.G1
	JR = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[1])))
	JS = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[90])))
	JT = m.Env.PyDict_SetItem(m, JR, JS, eX)
	a = m.M
	if !(q7 <= JT) {
		iQ = b
		iR = 54
		iS = q7
		iT = eX
		goto bH
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < q9 {
		goto L
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = ra
	if ra != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
	goto L
fQ:
	k7 = m.G1
	JY = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[1])))
	JZ = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[91])))
	J0 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[92])))
	J1 = m.Env.PyDict_SetItem(m, JY, JZ, J0)
	a = m.M
	if !(0 <= J1) {
		c = b
		d = y
		e = 85
		goto a
	}
	J2 = m.G1
	J3 = *(*int32)(unsafe.Add(a, uint32(J2)+uint32(_consts[61])))
	ab = Fn1807(m, J3)
	a = m.M
	if ab == 0 {
		c = b
		d = y
		e = 95
		goto a
	}
	J4 = m.G1
	J5 = *(*int32)(unsafe.Add(a, uint32(J4)+uint32(_consts[34])))
	ac = Fn1807(m, J5)
	a = m.M
	if ac == 0 {
		iQ = b
		iR = 96
		iS = 0
		iT = ab
		goto bH
	}
	J6 = m.G1
	J7 = *(*int32)(unsafe.Add(a, uint32(J6)+uint32(_consts[32])))
	ad = Fn1807(m, J7)
	a = m.M
	if ad == 0 {
		kp = b
		kq = 97
		kr = 0
		ks = ac
		kt = ab
		goto fH
	}
	dK = 0
	J8 = m.G1
	J9 = *(*int32)(unsafe.Add(a, uint32(J8)+uint32(_consts[36])))
	ae = Fn1807(m, J9)
	a = m.M
	if ae == 0 {
		k8 = 0
		Ep = ad
		Eq = 98
		Er = k8
		Es = k8
		Et = ac
		Eu = k8
		Ev = dK
		Ew = ab
		goto fE
	}
	rb = 99
	Ka = m.G1
	Kb = *(*int32)(unsafe.Add(a, uint32(Ka)+uint32(_consts[22])))
	cQ = Fn1807(m, Kb)
	a = m.M
	if cQ == 0 {
		jf = 0
		e9 = ad
		fa = rb
		fb = jf
		fc = ae
		fd = jf
		fe = jf
		ff = ac
		fg = jf
		fh = dK
		fi = ab
		goto z
	}
	Kc = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(Kc)+uint32(_consts[93])))
	Kd = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	rd = *(*int32)(unsafe.Add(a, uint32(Kd)+72))
	if rd == 0 {
		goto fR
	}
	Ke = m.T0[rd].(func(*base.Module, int32, int32) int32)(m, cQ, rc)
	a = m.M
	af = Ke
fS:
	if af != 0 {
		goto fT
	}
	k9 = 0
	e9 = ad
	fa = rb
	fb = k9
	fc = ae
	fd = cQ
	fe = k9
	ff = ac
	fg = k9
	fh = dK
	fi = ab
	goto z
fR:
	Kf = m.Env.PyObject_GetAttr(m, cQ, rc)
	a = m.M
	af = Kf
	goto fS
fT:
	re = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < re {
		goto cR
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = rf
	if rf != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
cR:
	Kg = m.G1
	Kh = *(*int32)(unsafe.Add(a, uint32(Kg)+uint32(_consts[33])))
	ax = Fn1807(m, Kh)
	a = m.M
	if ax == 0 {
		la = 0
		e9 = ad
		fa = 100
		fb = af
		fc = ae
		fd = la
		fe = la
		ff = ac
		fg = la
		fh = dK
		fi = ab
		goto z
	}
	Ki = m.G1
	Kj = *(*int32)(unsafe.Add(a, uint32(Ki)+uint32(_consts[37])))
	ay = Fn1807(m, Kj)
	a = m.M
	if ay == 0 {
		rg = 0
		e9 = ad
		fa = 104
		fb = af
		fc = ae
		fd = ax
		fe = rg
		ff = ac
		fg = rg
		fh = dK
		fi = ab
		goto z
	}
	rh = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[94])))
	lb = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[95])))
	Kk = *(*int32)(unsafe.Add(a, uint32(lb)+4))
	rj = *(*int32)(unsafe.Add(a, uint32(Kk)+72))
	if rj == 0 {
		goto fU
	}
	Kl = m.T0[rj].(func(*base.Module, int32, int32) int32)(m, lb, ri)
	a = m.M
	al = Kl
fV:
	if al != 0 {
		goto fW
	}
	rk = 0
	F = ad
	J = 105
	K = af
	L = ae
	N = ax
	O = rk
	P = ac
	Q = rk
	R = dK
	S = ab
	T = ay
	goto f
fU:
	Km = m.Env.PyObject_GetAttr(m, lb, ri)
	a = m.M
	al = Km
	goto fV
fW:
	rl = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[94])))
	lc = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[96])))
	Kn = *(*int32)(unsafe.Add(a, uint32(lc)+4))
	rn = *(*int32)(unsafe.Add(a, uint32(Kn)+72))
	if rn == 0 {
		goto fX
	}
	Ko = m.T0[rn].(func(*base.Module, int32, int32) int32)(m, lc, rm)
	a = m.M
	az = Ko
fY:
	if az != 0 {
		goto fZ
	}
	F = ad
	J = 106
	K = af
	L = ae
	N = ax
	O = 0
	P = ac
	Q = al
	R = dK
	S = ab
	T = ay
	goto f
fX:
	Kp = m.Env.PyObject_GetAttr(m, lc, rm)
	a = m.M
	az = Kp
	goto fY
fZ:
	jg = 88
	x = m.Env.PySet_New(m, int32(0))
	a = m.M
	if x == 0 {
		F = ad
		J = jg
		K = af
		L = ae
		N = ax
		O = 0
		P = ac
		Q = al
		R = az
		S = ab
		T = ay
		goto f
	}
	Kq = m.G28
	Kr = m.Env.PySet_Add(m, x, Kq)
	a = m.M
	if Kr < 0 {
		goto t
	}
	Ks = m.G29
	Kt = m.Env.PySet_Add(m, x, Ks)
	a = m.M
	if Kt < 0 {
		goto t
	}
	Ku = m.G52
	Kv = m.Env.PySet_Add(m, x, Ku)
	a = m.M
	if Kv < 0 {
		goto t
	}
	Kw = m.G27
	Kx = m.Env.PySet_Add(m, x, Kw)
	a = m.M
	if Kx < 0 {
		goto t
	}
	Ky = m.G47
	Kz = m.Env.PySet_Add(m, x, Ky)
	a = m.M
	if Kz < 0 {
		goto t
	}
	KA = m.G35
	KB = m.Env.PySet_Add(m, x, KA)
	a = m.M
	if KB < 0 {
		goto t
	}
	KC = m.G8
	KD = m.Env.PySet_Add(m, x, KC)
	a = m.M
	if KD < 0 {
		goto t
	}
	KE = m.Env.PySet_Add(m, x, ab)
	a = m.M
	if KE < 0 {
		goto t
	}
	ro = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ro {
		goto cS
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = rp
	if rp != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cS:
	KF = m.Env.PySet_Add(m, x, ac)
	a = m.M
	if 0 <= KF {
		goto f0
	}
	F = ad
	J = jg
	K = af
	L = ae
	N = ax
	O = x
	P = ac
	Q = al
	R = az
	S = 0
	T = ay
	goto f
t:
	F = ad
	J = jg
	K = af
	L = ae
	N = ax
	O = x
	P = ac
	Q = al
	R = az
	S = ab
	T = ay
	goto f
f0:
	rq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < rq {
		goto cT
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = rr
	if rr != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
cT:
	KG = m.Env.PySet_Add(m, x, ad)
	a = m.M
	if !(0 <= KG) {
		rs = 0
		F = ad
		J = jg
		K = af
		L = ae
		N = ax
		O = x
		P = rs
		Q = al
		R = az
		S = rs
		T = ay
		goto f
	}
	rt = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < rt {
		goto cU
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ru
	if ru != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cU:
	rv = 0
	KH = m.Env.PySet_Add(m, x, ae)
	a = m.M
	if !(rv <= KH) {
		h0 = 88
		h1 = af
		h2 = ae
		h3 = ax
		h4 = x
		h5 = rv
		h6 = al
		h7 = az
		h8 = 0
		h9 = ay
		goto bG
	}
	rw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < rw {
		goto cV
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = rx
	if rx != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cV:
	ry = 88
	KI = m.Env.PySet_Add(m, x, af)
	a = m.M
	if KI < 0 {
		D0 = af
		goto cW
	}
	rz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < rz {
		goto cX
	}
	rA = rz + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = rA
	if rA != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
cX:
	rB = 0
	KJ = m.Env.PySet_Add(m, x, ax)
	a = m.M
	if KJ < rB {
		D0 = rB
		goto cW
	}
	rC = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < rC {
		goto cY
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = rD
	if rD != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
cY:
	rE = 0
	KK = m.Env.PySet_Add(m, x, ay)
	a = m.M
	if rE <= KK {
		goto f1
	}
	ld = 0
	n = b
	o = ry
	p = ld
	q = rE
	r = x
	s = ld
	t = al
	u = az
	v = ld
	w = ay
	goto b
cW:
	D1 = 0
	n = b
	o = ry
	p = D0
	q = ax
	r = x
	s = D1
	t = al
	u = az
	v = D1
	w = ay
	goto b
f1:
	rF = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < rF {
		goto cZ
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = rG
	if rG != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
cZ:
	KL = m.Env.PySet_Add(m, x, al)
	a = m.M
	if 0 <= KL {
		goto f2
	}
	rH = 0
	DX = rH
	DY = al
	DZ = rH
f3:
	ap = b
	aq = 88
	ar = 0
	as = x
	at = DX
	au = DY
	av = az
	aw = DZ
	goto j
f2:
	rI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < rI {
		goto c0
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = rJ
	if rJ != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
c0:
	KM = m.Env.PySet_Add(m, x, az)
	a = m.M
	if !(0 <= KM) {
		le = 0
		DX = le
		DY = le
		DZ = le
		goto f3
	}
	rK = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < rK {
		goto c1
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = rL
	if rL != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
c1:
	rM = m.G1
	KN = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[1])))
	KO = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[97])))
	KP = m.Env.PyDict_SetItem(m, KN, KO, x)
	a = m.M
	if !(0 <= KP) {
		iX = b
		iY = 87
		iZ = x
		goto bI
	}
	rN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < rN {
		goto c2
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = rO
	if rO != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
c2:
	KQ = m.G1
	KR = *(*int32)(unsafe.Add(a, uint32(KQ)+uint32(_consts[23])))
	bJ = Fn1807(m, KR)
	a = m.M
	if bJ == 0 {
		c = b
		d = y
		e = 116
		goto a
	}
	KS = m.G1
	KT = *(*int32)(unsafe.Add(a, uint32(KS)+uint32(_consts[24])))
	bK = Fn1807(m, KT)
	a = m.M
	if bK == 0 {
		iX = b
		iY = 117
		iZ = bJ
		goto bI
	}
	KU = m.G1
	KV = *(*int32)(unsafe.Add(a, uint32(KU)+uint32(_consts[25])))
	bL = Fn1807(m, KV)
	a = m.M
	if bL != 0 {
		goto f4
	}
	Dq = 118
	Dr = bJ
	Ds = bK
	Dt = 0
f5:
	Du = Dq
	Dv = Dr
	Dw = 0
	Dx = Ds
	Dy = Dt
f6:
	Dz = 0
	ap = b
	aq = Du
	ar = Dz
	as = Dv
	at = Dw
	au = Dz
	av = Dx
	aw = Dy
	goto j
c3:
	DW = 0
	ap = b
	aq = DR
	ar = DW
	as = DS
	at = DW
	au = DT
	av = DU
	aw = DV
	goto j
M:
	mz = 0
	n = b
	o = j9
	p = ka
	q = mz
	r = kb
	s = mz
	t = kc
	u = kd
	v = mz
	w = ke
	goto b
A:
	j9 = lf
	ka = e8
	kb = bJ
	kc = bL
	kd = bK
	ke = V
	goto M
E:
	DQ = 0
	n = b
	o = hS
	p = DQ
	q = hT
	r = hU
	s = hV
	t = hW
	u = DQ
	v = hX
	w = hY
	goto b
q:
	DP = 0
	hS = cG
	hT = cH
	hU = cI
	hV = DP
	hW = cJ
	hX = DP
	hY = cK
	goto E
x:
	cG = d6
	cH = d7
	cI = 0
	cJ = d8
	cK = d9
	goto q
ap:
	DO = 0
	n = b
	o = ms
	p = mt
	q = DO
	r = mu
	s = mv
	t = mw
	u = DO
	v = mx
	w = my
	goto b
N:
	ms = j3
	mt = 0
	mu = j4
	mv = j5
	mw = j6
	mx = j7
	my = j8
	goto ap
c4:
	j3 = DJ
	j4 = DK
	j5 = DL
	j6 = 0
	j7 = DM
	j8 = DN
	goto N
u:
	DI = 0
	DJ = dt
	DK = DI
	DL = DI
	DM = du
	DN = dv
	goto c4
g:
	mr = 0
	j3 = ag
	j4 = mr
	j5 = mr
	j6 = ah
	j7 = mr
	j8 = ai
	goto N
c:
	j2 = 0
	hS = B
	hT = C
	hU = j2
	hV = j2
	hW = j2
	hX = j2
	hY = D
	goto E
n:
	DH = 0
	aH = b
	aI = bk
	aJ = DH
	aK = DH
	aL = bl
	aM = bm
	goto m
F:
	DG = 0
	aH = b
	aI = hP
	aJ = hQ
	aK = DG
	aL = hR
	aM = DG
	goto m
c5:
	hP = 141
	hQ = 0
	hR = aP
	goto F
c6:
	DF = 0
	ms = DA
	mt = DB
	mu = DC
	mv = DF
	mw = DD
	mx = DF
	my = DE
	goto ap
r:
	DA = cC
	DB = cD
	DC = 0
	DD = cE
	DE = cF
	goto c6
f4:
	rP = 0
	V = m.Env.PySet_New(m, rP)
	a = m.M
	if V == 0 {
		DR = 111
		DS = bJ
		DT = bL
		DU = bK
		DV = rP
		goto c3
	}
	rQ = 0
	lf = 111
	KW = m.G32
	KX = m.Env.PySet_Add(m, V, KW)
	a = m.M
	if KX < rQ {
		e8 = rQ
		goto A
	}
	rR = 0
	KY = m.G14
	KZ = m.Env.PySet_Add(m, V, KY)
	a = m.M
	if KZ < rR {
		e8 = rR
		goto A
	}
	rS = 0
	K0 = m.G31
	K1 = m.Env.PySet_Add(m, V, K0)
	a = m.M
	if K1 < rS {
		e8 = rS
		goto A
	}
	rT = 0
	K2 = m.G39
	K3 = m.Env.PySet_Add(m, V, K2)
	a = m.M
	if K3 < rT {
		e8 = rT
		goto A
	}
	rU = 0
	K4 = m.G11
	K5 = m.Env.PySet_Add(m, V, K4)
	a = m.M
	if K5 < rU {
		e8 = rU
		goto A
	}
	rV = 0
	K6 = m.Env.PySet_Add(m, V, bJ)
	a = m.M
	if K6 < rV {
		e8 = rV
		goto A
	}
	rW = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < rW {
		goto c7
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = rX
	if rX != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
c7:
	rY = 0
	K7 = m.Env.PySet_Add(m, V, bK)
	a = m.M
	if !(rY <= K7) {
		j9 = lf
		ka = rY
		kb = 0
		kc = bL
		kd = bK
		ke = V
		goto M
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < rZ {
		goto c8
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = r0
	if r0 != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
c8:
	r1 = 0
	K8 = m.Env.PySet_Add(m, V, bL)
	a = m.M
	if K8 < r1 {
		d6 = lf
		d7 = r1
		d8 = bL
		d9 = V
		goto x
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < r2 {
		goto c9
	}
	r3 = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = r3
	if r3 != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
c9:
	r4 = 0
	r5 = m.G1
	K9 = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[1])))
	La = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[98])))
	Lb = m.Env.PyDict_SetItem(m, K9, La, V)
	a = m.M
	if !(r4 <= Lb) {
		dt = 110
		du = r4
		dv = V
		goto u
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < r6 {
		goto da
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = r7
	if r7 != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
da:
	a7 = m.Env.PyDict_New(m)
	a = m.M
	if a7 == 0 {
		c = b
		d = y
		e = 122
		goto a
	}
	r8 = 0
	lg = 122
	r9 = m.G1
	Lc = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[99])))
	Ld = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[100])))
	Le = m.Env.PyDict_SetItem(m, a7, Lc, Ld)
	a = m.M
	if Le < r8 {
		ag = lg
		ah = r8
		ai = a7
		goto g
	}
	sa = 0
	sb = m.G1
	Lf = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[101])))
	Lg = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[41])))
	Lh = m.Env.PyDict_SetItem(m, a7, Lf, Lg)
	a = m.M
	if Lh < sa {
		ag = lg
		ah = sa
		ai = a7
		goto g
	}
	lh = 0
	fw = m.G1
	Li = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[102])))
	Lj = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[103])))
	Lk = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[1])))
	Ll = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[104])))
	cR = Fn1809(m, fw+702736, lh, Li, Lj, Lk, Ll)
	a = m.M
	if cR == lh {
		B = lg
		C = lh
		D = a7
		goto c
	}
	Lm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cR)+76)) = a7
	fx = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fx {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = fx + 1
	if fx == 1073741823 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = fx
	if fx != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aq:
	sc = 0
	sd = m.G1
	Ln = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[1])))
	Lo = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[102])))
	Lp = m.Env.PyDict_SetItem(m, Ln, Lo, cR)
	a = m.M
	if !(sc <= Lp) {
		bk = 122
		bl = cR
		bm = sc
		goto n
	}
	se = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < se {
		goto db
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = sf
	if sf != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
db:
	aP = m.Env.PyDict_New(m)
	a = m.M
	if aP == 0 {
		c = b
		d = y
		e = 141
		goto a
	}
	sg = m.G1
	Lq = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[105])))
	Lr = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[13])))
	Ls = m.Env.PyDict_SetItem(m, aP, Lq, Lr)
	a = m.M
	if Ls < 0 {
		goto c5
	}
	aA = m.Env.PyDict_New(m)
	a = m.M
	if aA == 0 {
		goto c5
	}
	sh = 0
	jh = 141
	si = m.G1
	Lt = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[106])))
	Lu = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[107])))
	Lv = m.Env.PyDict_SetItem(m, aA, Lt, Lu)
	a = m.M
	if Lv < sh {
		cC = jh
		cD = sh
		cE = aP
		cF = aA
		goto r
	}
	sj = 0
	sk = m.G1
	Lw = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[105])))
	Lx = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[108])))
	Ly = m.Env.PyDict_SetItem(m, aA, Lw, Lx)
	a = m.M
	if Ly < sj {
		cC = jh
		cD = sj
		cE = aP
		cF = aA
		goto r
	}
	sl = 0
	sm = m.G1
	Lz = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[101])))
	LA = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[100])))
	LB = m.Env.PyDict_SetItem(m, aA, Lz, LA)
	a = m.M
	if LB < sl {
		cC = jh
		cD = sl
		cE = aP
		cF = aA
		goto r
	}
	li = 0
	fy = m.G1
	LC = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[109])))
	LD = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[103])))
	LE = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[1])))
	LF = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[110])))
	bM = Fn1809(m, fy+702752, li, LC, LD, LE, LF)
	a = m.M
	if bM == li {
		d6 = jh
		d7 = li
		d8 = aP
		d9 = aA
		goto x
	}
	LG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM)+68)) = aP
	sn = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < sn {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = sn + 1
f7:
	*(*int32)(unsafe.Add(a, uint32(bM)+76)) = aA
	so = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < so {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = so + 1
f8:
	sp = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < sp {
		goto dc
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = sq
	if sq != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
dc:
	sr = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < sr {
		goto dd
	}
	ss = sr + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ss
	if ss != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
dd:
	st = 0
	su = m.G1
	LH = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[1])))
	LI = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[109])))
	LJ = m.Env.PyDict_SetItem(m, LH, LI, bM)
	a = m.M
	if st <= LJ {
		goto f9
	}
	d3 = 141
	d4 = bM
	d5 = st
B:
	Dq = d3
	Dr = 0
	Ds = d4
	Dt = d5
	goto f5
f9:
	sv = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < sv {
		goto de
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = sw
	if sw != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
de:
	bN = m.Env.PyDict_New(m)
	a = m.M
	if bN == 0 {
		c = b
		d = y
		e = 158
		goto a
	}
	sx = m.G1
	LK = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[106])))
	LL = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[41])))
	LM = m.Env.PyDict_SetItem(m, bN, LK, LL)
	a = m.M
	if LM < 0 {
		goto ar
	}
	sy = m.G1
	LN = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[101])))
	LO = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[111])))
	LP = m.Env.PyDict_SetItem(m, bN, LN, LO)
	a = m.M
	if LP < 0 {
		goto ar
	}
	fz = m.G1
	sz = 0
	LQ = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[112])))
	LR = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[103])))
	LS = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[1])))
	LT = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[113])))
	cS = Fn1809(m, fz+702768, sz, LQ, LR, LS, LT)
	a = m.M
	if cS == sz {
		goto ar
	}
	LU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cS)+76)) = bN
	fA = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fA {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = fA + 1
	if fA == 1073741823 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = fA
	if fA != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
as:
	sA = 0
	sB = m.G1
	LV = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[1])))
	LW = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[112])))
	LX = m.Env.PyDict_SetItem(m, LV, LW, cS)
	a = m.M
	if sA <= LX {
		goto ga
	}
	dt = 158
	du = sA
	dv = cS
	goto u
ar:
	hO = 0
	ap = b
	aq = 158
	ar = hO
	as = hO
	at = hO
	au = hO
	av = bN
	aw = hO
	goto j
ga:
	sC = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < sC {
		goto df
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = sD
	if sD != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
df:
	aQ = m.Env.PyDict_New(m)
	a = m.M
	if aQ == 0 {
		c = b
		d = y
		e = 162
		goto a
	}
	sE = 0
	ji = 162
	sF = m.G1
	LY = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[114])))
	LZ = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[115])))
	L0 = m.Env.PyDict_SetItem(m, aQ, LY, LZ)
	a = m.M
	if L0 < sE {
		ag = ji
		ah = sE
		ai = aQ
		goto g
	}
	sG = 0
	sH = m.G1
	L3 = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[116])))
	L5 = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[100])))
	L7 = m.Env.PyDict_SetItem(m, aQ, L3, L5)
	a = m.M
	if L7 < sG {
		ag = ji
		ah = sG
		ai = aQ
		goto g
	}
	sI = 0
	sJ = m.G1
	Ma = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[101])))
	Mb = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[117])))
	Mc = m.Env.PyDict_SetItem(m, aQ, Ma, Mb)
	a = m.M
	if Mc < sI {
		ag = ji
		ah = sI
		ai = aQ
		goto g
	}
	lj = 0
	fB = m.G1
	Md = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[118])))
	Me = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[103])))
	Mf = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[1])))
	Mg = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[119])))
	cT = Fn1809(m, fB+702784, lj, Md, Me, Mf, Mg)
	a = m.M
	if cT == lj {
		B = ji
		C = lj
		D = aQ
		goto c
	}
	Mh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cT)+76)) = aQ
	fC = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fC {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fC + 1
	if fC == 1073741823 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fC
	if fC != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
at:
	sK = 0
	sL = m.G1
	Mi = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[1])))
	Mj = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[118])))
	Mk = m.Env.PyDict_SetItem(m, Mi, Mj, cT)
	a = m.M
	if !(sK <= Mk) {
		d3 = 162
		d4 = cT
		d5 = sK
		goto B
	}
	sM = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < sM {
		goto dg
	}
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = sN
	if sN != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
dg:
	bq = m.Env.PyDict_New(m)
	a = m.M
	if bq == 0 {
		c = b
		d = y
		e = 174
		goto a
	}
	sO = m.G1
	Ml = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[120])))
	Mm = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[41])))
	Mn = m.Env.PyDict_SetItem(m, bq, Ml, Mm)
	a = m.M
	if Mn < 0 {
		goto O
	}
	sP = m.G1
	Mo = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[121])))
	Mp = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[122])))
	Mq = m.Env.PyDict_SetItem(m, bq, Mo, Mp)
	a = m.M
	if Mq < 0 {
		goto O
	}
	sQ = m.G1
	Mr = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[101])))
	Ms = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[111])))
	Mt = m.Env.PyDict_SetItem(m, bq, Mr, Ms)
	a = m.M
	if Mt < 0 {
		goto O
	}
	fD = m.G1
	sR = 0
	Mu = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[123])))
	Mv = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[103])))
	Mw = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[1])))
	Mx = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[124])))
	cU = Fn1809(m, fD+702800, sR, Mu, Mv, Mw, Mx)
	a = m.M
	if cU == sR {
		goto O
	}
	My = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cU)+76)) = bq
	fE = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fE {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = fE + 1
	if fE == 1073741823 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = fE
	if fE != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
au:
	sS = 0
	sT = m.G1
	Mz = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[1])))
	MA = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[123])))
	MB = m.Env.PyDict_SetItem(m, Mz, MA, cU)
	a = m.M
	if sS <= MB {
		goto gb
	}
	dt = 174
	du = sS
	dv = cU
	goto u
O:
	hN = 0
	ap = b
	aq = 174
	ar = hN
	as = hN
	at = hN
	au = hN
	av = bq
	aw = hN
	goto j
gb:
	sU = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < sU {
		goto dh
	}
	sV = sU + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = sV
	if sV != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
dh:
	aR = m.Env.PyDict_New(m)
	a = m.M
	if aR == 0 {
		c = b
		d = y
		e = 181
		goto a
	}
	sW = 0
	jj = 181
	sX = m.G1
	MC = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[125])))
	MD = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[41])))
	ME = m.Env.PyDict_SetItem(m, aR, MC, MD)
	a = m.M
	if ME < sW {
		ag = jj
		ah = sW
		ai = aR
		goto g
	}
	sY = 0
	sZ = m.G1
	MF = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[121])))
	MG = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[122])))
	MH = m.Env.PyDict_SetItem(m, aR, MF, MG)
	a = m.M
	if MH < sY {
		ag = jj
		ah = sY
		ai = aR
		goto g
	}
	s0 = 0
	s1 = m.G1
	MI = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[101])))
	MJ = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[111])))
	MK = m.Env.PyDict_SetItem(m, aR, MI, MJ)
	a = m.M
	if MK < s0 {
		ag = jj
		ah = s0
		ai = aR
		goto g
	}
	lk = 0
	fF = m.G1
	ML = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[126])))
	MM = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[103])))
	MN = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[1])))
	MO = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[127])))
	cV = Fn1809(m, fF+702816, lk, ML, MM, MN, MO)
	a = m.M
	if cV == lk {
		B = jj
		C = lk
		D = aR
		goto c
	}
	MP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cV)+76)) = aR
	fG = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fG {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = fG + 1
	if fG == 1073741823 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = fG
	if fG != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
av:
	s2 = 0
	s3 = m.G1
	MQ = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[1])))
	MR = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[126])))
	MS = m.Env.PyDict_SetItem(m, MQ, MR, cV)
	a = m.M
	if !(s2 <= MS) {
		d3 = 181
		d4 = cV
		d5 = s2
		goto B
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < s4 {
		goto di
	}
	s5 = s4 + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = s5
	if s5 != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
di:
	cW = m.Env.PyDict_New(m)
	a = m.M
	if cW == 0 {
		c = b
		d = y
		e = 190
		goto a
	}
	s6 = m.G1
	MT = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[101])))
	MU = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[111])))
	MV = m.Env.PyDict_SetItem(m, cW, MT, MU)
	a = m.M
	if MV < 0 {
		goto dj
	}
	fH = m.G1
	s7 = 0
	MW = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[128])))
	MX = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[103])))
	MY = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[1])))
	MZ = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[129])))
	cX = Fn1809(m, fH+702832, s7, MW, MX, MY, MZ)
	a = m.M
	if cX == s7 {
		goto dj
	}
	M0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cX)+76)) = cW
	fI = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < fI {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = fI + 1
	if fI == 1073741823 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = fI
	if fI != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
aw:
	s8 = 0
	s9 = m.G1
	M1 = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[1])))
	M2 = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[128])))
	M3 = m.Env.PyDict_SetItem(m, M1, M2, cX)
	a = m.M
	if s8 <= M3 {
		goto gc
	}
	dt = 190
	du = s8
	dv = cX
	goto u
dj:
	hM = 0
	ap = b
	aq = 190
	ar = hM
	as = hM
	at = hM
	au = hM
	av = cW
	aw = hM
	goto j
gc:
	ta = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < ta {
		goto dk
	}
	tb = ta + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = tb
	if tb != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
dk:
	a8 = m.Env.PyDict_New(m)
	a = m.M
	if a8 == 0 {
		c = b
		d = y
		e = 202
		goto a
	}
	tc = 0
	ll = 202
	td = m.G1
	M4 = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[130])))
	M5 = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[100])))
	M6 = m.Env.PyDict_SetItem(m, a8, M4, M5)
	a = m.M
	if M6 < tc {
		ag = ll
		ah = tc
		ai = a8
		goto g
	}
	te = 0
	tf = m.G1
	M7 = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[101])))
	M8 = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[111])))
	M9 = m.Env.PyDict_SetItem(m, a8, M7, M8)
	a = m.M
	if M9 < te {
		ag = ll
		ah = te
		ai = a8
		goto g
	}
	lm = 0
	fJ = m.G1
	Na = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[131])))
	Nb = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[103])))
	Nc = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[1])))
	Nd = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[132])))
	cY = Fn1809(m, fJ+702848, lm, Na, Nb, Nc, Nd)
	a = m.M
	if cY == lm {
		B = ll
		C = lm
		D = a8
		goto c
	}
	Ne = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cY)+76)) = a8
	fK = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fK {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = fK + 1
	if fK == 1073741823 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = fK
	if fK != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
ax:
	tg = 0
	th = m.G1
	Nf = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[1])))
	Ng = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[131])))
	Nh = m.Env.PyDict_SetItem(m, Nf, Ng, cY)
	a = m.M
	if !(tg <= Nh) {
		d3 = 202
		d4 = cY
		d5 = tg
		goto B
	}
	ti = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < ti {
		goto dl
	}
	tj = ti + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = tj
	if tj != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
dl:
	tk = 211
	Ni = m.G1
	Nj = *(*int32)(unsafe.Add(a, uint32(Ni)+uint32(_consts[53])))
	fL = Fn1807(m, Nj)
	a = m.M
	if fL == 0 {
		c = b
		d = y
		e = tk
		goto a
	}
	tl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tl
	Nk = m.G1
	Nl = *(*int32)(unsafe.Add(a, uint32(Nk)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Nl
	eY = Fn1810(m, fL, b+52, -2147483647, tl)
	a = m.M
	tm = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < tm {
		goto dm
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = tn
	if tn != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
dm:
	if eY == 0 {
		c = b
		d = y
		e = tk
		goto a
	}
	to = 0
	tp = m.G1
	Nm = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[1])))
	Nn = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[133])))
	No = m.Env.PyDict_SetItem(m, Nm, Nn, eY)
	a = m.M
	if !(to <= No) {
		d3 = 211
		d4 = eY
		d5 = to
		goto B
	}
	tq = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < tq {
		goto dn
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = tr
	if tr != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
dn:
	br = m.Env.PyDict_New(m)
	a = m.M
	if br == 0 {
		c = b
		d = y
		e = 214
		goto a
	}
	ts = m.G1
	Np = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[134])))
	Nq = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[135])))
	Nr = m.Env.PyDict_SetItem(m, br, Np, Nq)
	a = m.M
	if Nr < 0 {
		goto P
	}
	tt = m.G1
	Ns = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[136])))
	Nt = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[135])))
	Nu = m.Env.PyDict_SetItem(m, br, Ns, Nt)
	a = m.M
	if Nu < 0 {
		goto P
	}
	tu = m.G1
	Nv = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[101])))
	Nw = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[135])))
	Nx = m.Env.PyDict_SetItem(m, br, Nv, Nw)
	a = m.M
	if Nx < 0 {
		goto P
	}
	fM = m.G1
	tv = 0
	Ny = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[137])))
	Nz = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[103])))
	NA = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[1])))
	NB = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[138])))
	cZ = Fn1809(m, fM+702864, tv, Ny, Nz, NA, NB)
	a = m.M
	if cZ == tv {
		goto P
	}
	NC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cZ)+76)) = br
	fN = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fN {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = fN + 1
	if fN == 1073741823 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = fN
	if fN != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ay:
	tw = 0
	tx = m.G1
	ND = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[1])))
	NE = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[137])))
	NF = m.Env.PyDict_SetItem(m, ND, NE, cZ)
	a = m.M
	if tw <= NF {
		goto gd
	}
	bk = 214
	bl = cZ
	bm = tw
	goto n
P:
	hL = 0
	ap = b
	aq = 214
	ar = hL
	as = hL
	at = hL
	au = hL
	av = br
	aw = hL
	goto j
gd:
	ty = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < ty {
		goto do
	}
	tz = ty + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = tz
	if tz != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
do:
	bs = m.Env.PyDict_New(m)
	a = m.M
	if bs == 0 {
		c = b
		d = y
		e = 225
		goto a
	}
	tA = m.G1
	NG = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[134])))
	NH = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[139])))
	NI = m.Env.PyDict_SetItem(m, bs, NG, NH)
	a = m.M
	if NI < 0 {
		goto Q
	}
	tB = m.G1
	NJ = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[140])))
	NK = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[41])))
	NL = m.Env.PyDict_SetItem(m, bs, NJ, NK)
	a = m.M
	if NL < 0 {
		goto Q
	}
	tC = m.G1
	NM = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[101])))
	NN = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[117])))
	NO = m.Env.PyDict_SetItem(m, bs, NM, NN)
	a = m.M
	if NO < 0 {
		goto Q
	}
	fO = m.G1
	tD = 0
	NP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[141])))
	NQ = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[103])))
	NR = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[1])))
	NS = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[142])))
	c0 = Fn1809(m, fO+702880, tD, NP, NQ, NR, NS)
	a = m.M
	if c0 == tD {
		goto Q
	}
	NT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c0)+76)) = bs
	fP = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fP {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = fP + 1
	if fP == 1073741823 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = fP
	if fP != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
az:
	tE = 0
	tF = m.G1
	NU = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[1])))
	NV = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[141])))
	NW = m.Env.PyDict_SetItem(m, NU, NV, c0)
	a = m.M
	if tE <= NW {
		goto ge
	}
	d3 = 225
	d4 = c0
	d5 = tE
	goto B
Q:
	mq = 0
	aH = b
	aI = 225
	aJ = mq
	aK = mq
	aL = bs
	aM = mq
	goto m
ge:
	tG = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < tG {
		goto dp
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = tH
	if tH != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
dp:
	bO = m.Env.PyDict_New(m)
	a = m.M
	if bO == 0 {
		c = b
		d = y
		e = 229
		goto a
	}
	tI = m.G1
	NX = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[143])))
	NY = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[7])))
	NZ = m.Env.PyDict_SetItem(m, bO, NX, NY)
	a = m.M
	if NZ < 0 {
		goto dq
	}
	a1 = m.Env.PyDict_New(m)
	a = m.M
	if a1 == 0 {
		goto dq
	}
	tJ = m.G1
	N0 = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[144])))
	N1 = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[145])))
	N2 = m.Env.PyDict_SetItem(m, a1, N0, N1)
	a = m.M
	if N2 < 0 {
		goto G
	}
	tK = m.G1
	N3 = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[146])))
	N4 = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[145])))
	N5 = m.Env.PyDict_SetItem(m, a1, N3, N4)
	a = m.M
	if N5 < 0 {
		goto G
	}
	tL = m.G1
	N6 = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[143])))
	N7 = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[145])))
	N8 = m.Env.PyDict_SetItem(m, a1, N6, N7)
	a = m.M
	if N8 < 0 {
		goto G
	}
	tM = m.G1
	N9 = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[101])))
	Oa = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[111])))
	Ob = m.Env.PyDict_SetItem(m, a1, N9, Oa)
	a = m.M
	if Ob < 0 {
		goto G
	}
	fQ = m.G1
	tN = 0
	Oc = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[147])))
	Od = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[103])))
	Oe = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[1])))
	Of = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[148])))
	bP = Fn1809(m, fQ+702896, tN, Oc, Od, Oe, Of)
	a = m.M
	if bP == tN {
		goto G
	}
	Og = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+68)) = bO
	tO = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < tO {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = tO + 1
gf:
	*(*int32)(unsafe.Add(a, uint32(bP)+76)) = a1
	tP = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < tP {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = tP + 1
gg:
	tQ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < tQ {
		goto dr
	}
	tR = tQ + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = tR
	if tR != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
dr:
	tS = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < tS {
		goto ds
	}
	tT = tS + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = tT
	if tT != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ds:
	tU = 0
	tV = m.G1
	Oh = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[1])))
	Oi = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[147])))
	Oj = m.Env.PyDict_SetItem(m, Oh, Oi, bP)
	a = m.M
	if tU <= Oj {
		goto gh
	}
	dt = 229
	du = tU
	dv = bP
	goto u
dt:
	ap = b
	aq = 229
	ar = 0
	as = Dm
	at = Dn
	au = Do
	av = bO
	aw = Dp
	goto j
dq:
	j1 = 0
	Dm = j1
	Dn = j1
	Do = j1
	Dp = j1
	goto dt
G:
	mp = 0
	Dm = mp
	Dn = mp
	Do = a1
	Dp = mp
	goto dt
gh:
	tW = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < tW {
		goto du
	}
	tX = tW + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = tX
	if tX != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
du:
	am = m.Env.PyDict_New(m)
	a = m.M
	if am == 0 {
		c = b
		d = y
		e = 236
		goto a
	}
	tY = 0
	fR = 236
	tZ = m.G1
	Ok = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[149])))
	Ol = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[150])))
	Om = m.Env.PyDict_SetItem(m, am, Ok, Ol)
	a = m.M
	if Om < tY {
		ag = fR
		ah = tY
		ai = am
		goto g
	}
	t0 = 0
	t1 = m.G1
	On = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[151])))
	Oo = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[152])))
	Op = m.Env.PyDict_SetItem(m, am, On, Oo)
	a = m.M
	if Op < t0 {
		ag = fR
		ah = t0
		ai = am
		goto g
	}
	t2 = 0
	t3 = m.G1
	Oq = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[153])))
	Or = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[154])))
	Os = m.Env.PyDict_SetItem(m, am, Oq, Or)
	a = m.M
	if Os < t2 {
		ag = fR
		ah = t2
		ai = am
		goto g
	}
	t4 = 0
	t5 = m.G1
	Ot = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[101])))
	Ou = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[155])))
	Ov = m.Env.PyDict_SetItem(m, am, Ot, Ou)
	a = m.M
	if Ov < t4 {
		ag = fR
		ah = t4
		ai = am
		goto g
	}
	ln = 0
	fS = m.G1
	Ow = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[156])))
	Ox = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[103])))
	Oy = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[1])))
	Oz = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[157])))
	c1 = Fn1809(m, fS+702912, ln, Ow, Ox, Oy, Oz)
	a = m.M
	if c1 == ln {
		B = fR
		C = ln
		D = am
		goto c
	}
	OA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c1)+76)) = am
	fT = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fT {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = fT + 1
	if fT == 1073741823 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = fT
	if fT != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aA:
	t6 = 0
	t7 = m.G1
	OB = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[1])))
	OC = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[156])))
	OD = m.Env.PyDict_SetItem(m, OB, OC, c1)
	a = m.M
	if !(t6 <= OD) {
		bk = 236
		bl = c1
		bm = t6
		goto n
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < t8 {
		goto dv
	}
	t9 = t8 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = t9
	if t9 != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
dv:
	bQ = m.Env.PyDict_New(m)
	a = m.M
	if bQ == 0 {
		c = b
		d = y
		e = 301
		goto a
	}
	ua = m.G1
	OE = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[158])))
	OF = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[159])))
	OG = m.Env.PyDict_SetItem(m, bQ, OE, OF)
	a = m.M
	if OG < 0 {
		goto aB
	}
	ub = m.G1
	OH = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[101])))
	OI = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[160])))
	OJ = m.Env.PyDict_SetItem(m, bQ, OH, OI)
	a = m.M
	if OJ < 0 {
		goto aB
	}
	fU = m.G1
	uc = 0
	OK = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[161])))
	OL = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[103])))
	OM = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[1])))
	ON = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[162])))
	c2 = Fn1809(m, fU+702928, uc, OK, OL, OM, ON)
	a = m.M
	if c2 == uc {
		goto aB
	}
	OO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c2)+76)) = bQ
	fV = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fV {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fV + 1
	if fV == 1073741823 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fV
	if fV != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aC:
	ud = 0
	ue = m.G1
	OP = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[1])))
	OQ = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[161])))
	OR = m.Env.PyDict_SetItem(m, OP, OQ, c2)
	a = m.M
	if ud <= OR {
		goto gi
	}
	dt = 301
	du = ud
	dv = c2
	goto u
aB:
	mo = 0
	aH = b
	aI = 301
	aJ = mo
	aK = mo
	aL = bQ
	aM = mo
	goto m
gi:
	uf = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < uf {
		goto dw
	}
	ug = uf + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = ug
	if ug != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
dw:
	a9 = m.Env.PyDict_New(m)
	a = m.M
	if a9 == 0 {
		c = b
		d = y
		e = 314
		goto a
	}
	uh = 0
	lo = 314
	ui = m.G1
	OS = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[163])))
	OT = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[100])))
	OU = m.Env.PyDict_SetItem(m, a9, OS, OT)
	a = m.M
	if OU < uh {
		ag = lo
		ah = uh
		ai = a9
		goto g
	}
	uj = 0
	uk = m.G1
	OV = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[101])))
	OW = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[100])))
	OX = m.Env.PyDict_SetItem(m, a9, OV, OW)
	a = m.M
	if OX < uj {
		ag = lo
		ah = uj
		ai = a9
		goto g
	}
	lp = 0
	fW = m.G1
	OY = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[164])))
	OZ = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[103])))
	O0 = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[1])))
	O1 = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[165])))
	c3 = Fn1809(m, fW+702944, lp, OY, OZ, O0, O1)
	a = m.M
	if c3 == lp {
		B = lo
		C = lp
		D = a9
		goto c
	}
	O2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c3)+76)) = a9
	fX = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fX {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fX + 1
	if fX == 1073741823 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fX
	if fX != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aD:
	ul = 0
	um = m.G1
	O3 = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[1])))
	O4 = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[164])))
	O5 = m.Env.PyDict_SetItem(m, O3, O4, c3)
	a = m.M
	if !(ul <= O5) {
		bk = 314
		bl = c3
		bm = ul
		goto n
	}
	un = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < un {
		goto dx
	}
	uo = un + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = uo
	if uo != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
dx:
	bR = m.Env.PyDict_New(m)
	a = m.M
	if bR == 0 {
		c = b
		d = y
		e = 318
		goto a
	}
	up = m.G1
	O6 = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[163])))
	O7 = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[100])))
	O8 = m.Env.PyDict_SetItem(m, bR, O6, O7)
	a = m.M
	if O8 < 0 {
		goto aE
	}
	uq = m.G1
	O9 = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[101])))
	Pa = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[100])))
	Pb = m.Env.PyDict_SetItem(m, bR, O9, Pa)
	a = m.M
	if Pb < 0 {
		goto aE
	}
	fY = m.G1
	ur = 0
	Pc = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[166])))
	Pd = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[103])))
	Pe = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[1])))
	Pf = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[167])))
	c4 = Fn1809(m, fY+702960, ur, Pc, Pd, Pe, Pf)
	a = m.M
	if c4 == ur {
		goto aE
	}
	Pg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4)+76)) = bR
	fZ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fZ {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = fZ + 1
	if fZ == 1073741823 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = fZ
	if fZ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aF:
	us = 0
	ut = m.G1
	Ph = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[1])))
	Pi = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[166])))
	Pj = m.Env.PyDict_SetItem(m, Ph, Pi, c4)
	a = m.M
	if us <= Pj {
		goto gj
	}
	dt = 318
	du = us
	dv = c4
	goto u
aE:
	mn = 0
	aH = b
	aI = 318
	aJ = mn
	aK = mn
	aL = bR
	aM = mn
	goto m
gj:
	uu = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < uu {
		goto dy
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = uv
	if uv != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
dy:
	uw = 325
	Pk = m.G1
	Pl = *(*int32)(unsafe.Add(a, uint32(Pk)+uint32(_consts[53])))
	f0 = Fn1807(m, Pl)
	a = m.M
	if f0 == 0 {
		c = b
		d = y
		e = uw
		goto a
	}
	ux = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ux
	Pm = m.G1
	Pn = *(*int32)(unsafe.Add(a, uint32(Pm)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Pn
	eZ = Fn1810(m, f0, b+52, -2147483647, ux)
	a = m.M
	uy = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < uy {
		goto dz
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = uz
	if uz != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
dz:
	if eZ == 0 {
		c = b
		d = y
		e = uw
		goto a
	}
	uA = 0
	uB = m.G1
	Po = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[1])))
	Pp = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[168])))
	Pq = m.Env.PyDict_SetItem(m, Po, Pp, eZ)
	a = m.M
	if !(uA <= Pq) {
		dt = 325
		du = uA
		dv = eZ
		goto u
	}
	uC = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < uC {
		goto dA
	}
	uD = uC + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = uD
	if uD != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
dA:
	ba = m.Env.PyDict_New(m)
	a = m.M
	if ba == 0 {
		c = b
		d = y
		e = 328
		goto a
	}
	uE = 0
	uF = 328
	uG = m.G1
	Pr = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[169])))
	Ps = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[170])))
	Pt = m.Env.PyDict_SetItem(m, ba, Pr, Ps)
	a = m.M
	if Pt < uE {
		j0 = uE
		goto R
	}
	uH = 0
	uI = m.G1
	Pu = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[171])))
	Pv = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[172])))
	Pw = m.Env.PyDict_SetItem(m, ba, Pu, Pv)
	a = m.M
	if Pw < uH {
		j0 = uH
		goto R
	}
	uJ = 0
	uK = m.G1
	Px = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[101])))
	Py = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[173])))
	Pz = m.Env.PyDict_SetItem(m, ba, Px, Py)
	a = m.M
	if Pz < uJ {
		j0 = uJ
		goto R
	}
	lq = 0
	f1 = m.G1
	PA = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[174])))
	PB = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[103])))
	PC = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[1])))
	PD = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[175])))
	bb = Fn1809(m, f1+702976, lq, PA, PB, PC, PD)
	a = m.M
	if bb == lq {
		j0 = lq
		goto R
	}
	PE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	lr = 0
	PF = m.G1
	PG = *(*int32)(unsafe.Add(a, uint32(PF)+uint32(_consts[176])))
	ls = m.Env.PyObject_CallObject(m, PG, lr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+56)) = ls
	if ls == lr {
		jW = uF
		jX = lr
		jY = bb
		jZ = ba
		goto S
	}
	PH = m.G27
	uL = *(*int32)(unsafe.Add(a, uint32(PH)))
	if 1073741823 < uL {
		goto gk
	}
	PI = m.G27
	*(*int32)(unsafe.Add(a, uint32(PI))) = uL + 1
gk:
	*(*int32)(unsafe.Add(a, uint32(bb)+76)) = ba
	PJ = m.G27
	*(*int32)(unsafe.Add(a, uint32(ls)+8)) = PJ
	PK = m.G2
	*(*int32)(unsafe.Add(a, uint32(bb)+72)) = PK + 927
	f2 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < f2 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = f2 + 1
	if f2 == 1073741823 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = f2
	if f2 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aG:
	uM = 0
	uN = m.G1
	PL = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[1])))
	PM = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[174])))
	PN = m.Env.PyDict_SetItem(m, PL, PM, bb)
	a = m.M
	if uM <= PN {
		goto gl
	}
	d3 = 328
	d4 = bb
	d5 = uM
	goto B
dB:
	mm = 0
	ms = Di
	mt = Dj
	mu = Dk
	mv = mm
	mw = mm
	mx = mm
	my = Dl
	goto ap
R:
	Di = uF
	Dj = j0
	Dk = 0
	Dl = ba
	goto dB
dC:
	Dh = 0
	n = b
	o = Da
	p = Dh
	q = Db
	r = Dc
	s = Dd
	t = Dh
	u = De
	v = Df
	w = Dg
	goto b
h:
	C9 = 0
	Da = aC
	Db = aD
	Dc = aE
	Dd = C9
	De = aF
	Df = C9
	Dg = aG
	goto dC
S:
	aC = jW
	aD = jX
	aE = 0
	aF = jY
	aG = jZ
	goto h
gl:
	uO = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < uO {
		goto dD
	}
	uP = uO + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = uP
	if uP != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
dD:
	PO = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = PO
	jk = 1
	W = m.Env.PyTuple_FromArray(m, b+48, jk)
	a = m.M
	if W == 0 {
		c = b
		d = jk
		e = 351
		goto a
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < uQ {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = uQ + 1
gm:
	an = Fn1812(m, W)
	a = m.M
	if an == 0 {
		e0 = 0
		n = b
		o = 351
		p = e0
		q = e0
		r = e0
		s = e0
		t = e0
		u = W
		v = e0
		w = W
		goto b
	}
	uR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < uR {
		goto dE
	}
	uS = uR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = uS
	if uS != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
dE:
	a2 = Fn1813(m, an)
	a = m.M
	if a2 == 0 {
		uT = 0
		DR = 351
		DS = uT
		DT = an
		DU = W
		DV = uT
		goto c3
	}
	jl = 351
	lt = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[177])))
	PP = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[103])))
	PQ = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[178])))
	aB = Fn1814(m, a2, an, uU, uU, PP, PQ)
	a = m.M
	if aB != 0 {
		goto gn
	}
	lu = 0
	mf = jl
	mg = lu
	mh = lu
	mi = an
	mj = W
	mk = lu
	ml = a2
dF:
	C8 = 0
	n = b
	o = mf
	p = C8
	q = C8
	r = mg
	s = mh
	t = mi
	u = mj
	v = mk
	w = ml
	goto b
gn:
	if an == W {
		goto gp
	}
	uV = 0
	PR = m.G1
	PS = m.Env.PyDict_SetItemString(m, aB, PR+84701, W)
	a = m.M
	if !(uV <= PS) {
		j9 = jl
		ka = uV
		kb = aB
		kc = an
		kd = W
		ke = a2
		goto M
	}
gp:
	uW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < uW {
		goto dG
	}
	uX = uW + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = uX
	if uX != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
dG:
	c5 = m.Env.PyDict_New(m)
	a = m.M
	if c5 != 0 {
		goto gq
	}
	u4 = 357
	u5 = 0
gr:
	j3 = u4
	j4 = aB
	j5 = 0
	j6 = an
	j7 = u5
	j8 = a2
	goto N
dH:
	j9 = 357
	ka = C7
	kb = aB
	kc = an
	kd = c5
	ke = a2
	goto M
gs:
	P8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dL)
	a = m.M
	u6 = m.G1
	P9 = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[1])))
	Qa = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[177])))
	Qb = m.Env.PyDict_SetItem(m, P9, Qa, dL)
	a = m.M
	if 0 <= Qb {
		goto gt
	}
	cG = jl
	cH = dL
	cI = aB
	cJ = an
	cK = a2
	goto q
gq:
	uY = 0
	uZ = m.G1
	PT = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[101])))
	PU = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[100])))
	PV = m.Env.PyDict_SetItem(m, c5, PT, PU)
	a = m.M
	if PV < uY {
		C7 = uY
		goto dH
	}
	lv = 0
	f3 = m.G1
	PW = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[179])))
	PX = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[103])))
	PY = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[1])))
	PZ = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[180])))
	bS = Fn1809(m, f3+702992, lv, PW, PX, PY, PZ)
	a = m.M
	if bS == lv {
		C7 = lv
		goto dH
	}
	P0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bS)+76)) = c5
	f4 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < f4 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = f4 + 1
	if f4 == 1073741823 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = f4
	if f4 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
aH:
	P1 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	P2 = m.G11
	P3 = m.G1
	u0 = *(*int32)(unsafe.Add(a, uint32(P3)+uint32(_consts[181])))
	if P1 != P2 {
		goto gu
	}
	P4 = m.Env.PyDict_SetItem(m, aB, u0, bS)
	a = m.M
	u1 = P4
gv:
	if 0 <= u1 {
		goto gw
	}
	cG = 357
	cH = bS
	cI = aB
	cJ = an
	cK = a2
	goto q
gu:
	P5 = m.Env.PyObject_SetItem(m, aB, u0, bS)
	a = m.M
	u1 = P5
	goto gv
gw:
	u2 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < u2 {
		goto dI
	}
	u3 = u2 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = u3
	if u3 != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
dI:
	P6 = m.G1
	P7 = *(*int32)(unsafe.Add(a, uint32(P6)+uint32(_consts[177])))
	dL = Fn1815(m, a2, P7, an, aB)
	a = m.M
	if dL != 0 {
		goto gs
	}
	u4 = jl
	u5 = 0
	goto gr
gt:
	u7 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < u7 {
		goto dJ
	}
	u8 = u7 + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = u8
	if u8 != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
dJ:
	u9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < u9 {
		goto dK
	}
	va = u9 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = va
	if va != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
dK:
	vb = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < vb {
		goto dL
	}
	vc = vb + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = vc
	if vc != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
dL:
	vd = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < vd {
		goto dM
	}
	ve = vd + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ve
	if ve != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
dM:
	vf = 0
	jm = m.G1
	Qc = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[4])))
	vg = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[182])))
	Qd = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[103])))
	Qe = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[183])))
	h = Fn1814(m, vf, Qc, vg, vg, Qd, Qe)
	a = m.M
	if h == 0 {
		c = b
		d = jk
		e = 361
		goto a
	}
	bT = m.Env.PyDict_New(m)
	a = m.M
	if bT == 0 {
		bk = 361
		bl = h
		bm = vf
		goto n
	}
	vh = 0
	vi = 361
	vj = m.G1
	Qf = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[184])))
	Qg = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[185])))
	Qh = m.Env.PyDict_SetItem(m, bT, Qf, Qg)
	a = m.M
	if Qh < vh {
		cC = vi
		cD = vh
		cE = h
		cF = bT
		goto r
	}
	Qi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Qj = m.G11
	Qk = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(Qk)+uint32(_consts[186])))
	if Qi != Qj {
		goto gx
	}
	Ql = m.Env.PyDict_SetItem(m, h, vk, bT)
	a = m.M
	vl = Ql
gy:
	vm = 0
	if vl < vm {
		d6 = vi
		d7 = vm
		d8 = h
		d9 = bT
		goto x
	}
	vn = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < vn {
		goto dN
	}
	vo = vn + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = vo
	if vo != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
dN:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	vp = 0
	Qn = m.G31
	dM = Fn1810(m, Qn, b+52, -2147483648, vp)
	a = m.M
	if dM != 0 {
		goto gz
	}
	bk = 369
	bl = h
	bm = vp
	goto n
gx:
	Qm = m.Env.PyObject_SetItem(m, h, vk, bT)
	a = m.M
	vl = Qm
	goto gy
gz:
	Qo = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Qp = m.G11
	Qq = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(Qq)+uint32(_consts[184])))
	if Qo != Qp {
		goto gA
	}
	Qr = m.Env.PyDict_SetItem(m, h, vq, dM)
	a = m.M
	vr = Qr
gB:
	vs = 0
	if vs <= vr {
		goto gC
	}
	jT = 369
	jU = vs
	jV = dM
aI:
	C6 = 0
	j3 = jT
	j4 = C6
	j5 = C6
	j6 = h
	j7 = jU
	j8 = jV
	goto N
gA:
	Qs = m.Env.PyObject_SetItem(m, h, vq, dM)
	a = m.M
	vr = Qs
	goto gB
gC:
	vt = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < vt {
		goto dO
	}
	vu = vt + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = vu
	if vu != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
dO:
	bU = m.Env.PyDict_New(m)
	a = m.M
	if bU == 0 {
		bk = 371
		bl = h
		bm = 0
		goto n
	}
	vv = 0
	vw = 371
	vx = m.G1
	Qt = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[101])))
	Qu = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[187])))
	Qv = m.Env.PyDict_SetItem(m, bU, Qt, Qu)
	a = m.M
	if Qv < vv {
		cC = vw
		cD = vv
		cE = h
		cF = bU
		goto r
	}
	lw = 0
	f5 = m.G1
	Qw = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[188])))
	Qx = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[103])))
	Qy = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[1])))
	Qz = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[189])))
	bV = Fn1809(m, f5+703008, lw, Qw, Qx, Qy, Qz)
	a = m.M
	if bV == lw {
		d6 = vw
		d7 = lw
		d8 = h
		d9 = bU
		goto x
	}
	QA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV)+76)) = bU
	f6 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < f6 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = f6 + 1
	if f6 == 1073741823 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = f6
	if f6 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aJ:
	QB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	QC = m.G11
	QD = m.G1
	vy = *(*int32)(unsafe.Add(a, uint32(QD)+uint32(_consts[190])))
	if QB != QC {
		goto gD
	}
	QE = m.Env.PyDict_SetItem(m, h, vy, bV)
	a = m.M
	vz = QE
gE:
	vA = 0
	if vA <= vz {
		goto gF
	}
	aH = b
	aI = 371
	aJ = bV
	aK = 0
	aL = h
	aM = vA
	goto m
gD:
	QF = m.Env.PyObject_SetItem(m, h, vy, bV)
	a = m.M
	vz = QF
	goto gE
gF:
	vB = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < vB {
		goto dP
	}
	vC = vB + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = vC
	if vC != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
dP:
	vD = 382
	c6 = m.Env.PyDict_New(m)
	a = m.M
	if c6 == 0 {
		jS = vD
		goto T
	}
	vE = m.G1
	QG = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[101])))
	QH = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[100])))
	QI = m.Env.PyDict_SetItem(m, c6, QG, QH)
	a = m.M
	if QI < 0 {
		goto dQ
	}
	f7 = m.G1
	vF = 0
	QJ = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[191])))
	QK = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[103])))
	QL = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[1])))
	QM = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[192])))
	bW = Fn1809(m, f7+703024, vF, QJ, QK, QL, QM)
	a = m.M
	if bW == vF {
		goto dQ
	}
	QN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bW)+76)) = c6
	f8 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < f8 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = f8 + 1
	if f8 == 1073741823 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = f8
	if f8 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
aK:
	QO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	QP = m.G11
	QQ = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(QQ)+uint32(_consts[193])))
	if QO != QP {
		goto gG
	}
	QR = m.Env.PyDict_SetItem(m, h, vG, bW)
	a = m.M
	vH = QR
gH:
	vI = 0
	if vI <= vH {
		goto gI
	}
	jT = 382
	jU = vI
	jV = bW
	goto aI
T:
	bk = jS
	bl = h
	bm = 0
	goto n
dQ:
	hP = vD
	hQ = c6
	hR = h
	goto F
gG:
	QS = m.Env.PyObject_SetItem(m, h, vG, bW)
	a = m.M
	vH = QS
	goto gH
gI:
	vJ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < vJ {
		goto dR
	}
	vK = vJ + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = vK
	if vK != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
dR:
	bc = m.Env.PyDict_New(m)
	a = m.M
	if bc == 0 {
		bk = 388
		bl = h
		bm = 0
		goto n
	}
	vL = 0
	lx = 388
	vM = m.G1
	QT = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[194])))
	QU = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[100])))
	QV = m.Env.PyDict_SetItem(m, bc, QT, QU)
	a = m.M
	if QV < vL {
		cC = lx
		cD = vL
		cE = h
		cF = bc
		goto r
	}
	vN = 0
	vO = m.G1
	QW = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[101])))
	QX = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[100])))
	QY = m.Env.PyDict_SetItem(m, bc, QW, QX)
	a = m.M
	if QY < vN {
		cC = lx
		cD = vN
		cE = h
		cF = bc
		goto r
	}
	ly = 0
	f9 = m.G1
	QZ = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[195])))
	Q0 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[103])))
	Q1 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[1])))
	Q2 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[196])))
	bX = Fn1809(m, f9+703040, ly, QZ, Q0, Q1, Q2)
	a = m.M
	if bX == ly {
		d6 = lx
		d7 = ly
		d8 = h
		d9 = bc
		goto x
	}
	Q3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bX)+76)) = bc
	ga = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ga {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ga + 1
	if ga == 1073741823 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ga
	if ga != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aL:
	Q4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Q5 = m.G11
	Q6 = m.G1
	vP = *(*int32)(unsafe.Add(a, uint32(Q6)+uint32(_consts[197])))
	if Q4 != Q5 {
		goto gJ
	}
	Q7 = m.Env.PyDict_SetItem(m, h, vP, bX)
	a = m.M
	vQ = Q7
gK:
	vR = 0
	if vR <= vQ {
		goto gL
	}
	aH = b
	aI = 388
	aJ = bX
	aK = 0
	aL = h
	aM = vR
	goto m
gJ:
	Q8 = m.Env.PyObject_SetItem(m, h, vP, bX)
	a = m.M
	vQ = Q8
	goto gK
gL:
	vS = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < vS {
		goto dS
	}
	vT = vS + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = vT
	if vT != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
dS:
	vU = 391
	bt = m.Env.PyDict_New(m)
	a = m.M
	if bt == 0 {
		jS = vU
		goto T
	}
	vV = m.G1
	Q9 = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[198])))
	Ra = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[199])))
	Rb = m.Env.PyDict_SetItem(m, bt, Q9, Ra)
	a = m.M
	if Rb < 0 {
		goto U
	}
	vW = m.G1
	Rc = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[200])))
	Rd = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[41])))
	Re = m.Env.PyDict_SetItem(m, bt, Rc, Rd)
	a = m.M
	if Re < 0 {
		goto U
	}
	vX = m.G1
	Rf = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[101])))
	Rg = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[201])))
	Rh = m.Env.PyDict_SetItem(m, bt, Rf, Rg)
	a = m.M
	if Rh < 0 {
		goto U
	}
	gb = m.G1
	vY = 0
	Ri = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[202])))
	Rj = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[103])))
	Rk = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[1])))
	Rl = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[203])))
	bY = Fn1809(m, gb+703056, vY, Ri, Rj, Rk, Rl)
	a = m.M
	if bY == vY {
		goto U
	}
	Rm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bY)+76)) = bt
	gc = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gc {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = gc + 1
	if gc == 1073741823 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = gc
	if gc != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aM:
	Rn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Ro = m.G11
	Rp = m.G1
	vZ = *(*int32)(unsafe.Add(a, uint32(Rp)+uint32(_consts[204])))
	if Rn != Ro {
		goto gM
	}
	Rq = m.Env.PyDict_SetItem(m, h, vZ, bY)
	a = m.M
	v0 = Rq
gN:
	v1 = 0
	if v1 <= v0 {
		goto gO
	}
	jT = 391
	jU = v1
	jV = bY
	goto aI
U:
	hP = vU
	hQ = bt
	hR = h
	goto F
gM:
	Rr = m.Env.PyObject_SetItem(m, h, vZ, bY)
	a = m.M
	v0 = Rr
	goto gN
gO:
	v2 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < v2 {
		goto dT
	}
	v3 = v2 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = v3
	if v3 != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
dT:
	bZ = m.Env.PyDict_New(m)
	a = m.M
	if bZ == 0 {
		bk = 406
		bl = h
		bm = 0
		goto n
	}
	v4 = 0
	v5 = 406
	v6 = m.G1
	Rs = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[101])))
	Rt = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[100])))
	Ru = m.Env.PyDict_SetItem(m, bZ, Rs, Rt)
	a = m.M
	if Ru < v4 {
		cC = v5
		cD = v4
		cE = h
		cF = bZ
		goto r
	}
	lz = 0
	gd = m.G1
	Rv = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[205])))
	Rw = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[103])))
	Rx = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[1])))
	Ry = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[206])))
	b0 = Fn1809(m, gd+703072, lz, Rv, Rw, Rx, Ry)
	a = m.M
	if b0 == lz {
		d6 = v5
		d7 = lz
		d8 = h
		d9 = bZ
		goto x
	}
	Rz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+76)) = bZ
	ge = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ge {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ge + 1
	if ge == 1073741823 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ge
	if ge != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aN:
	RA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	RB = m.G11
	RC = m.G1
	v7 = *(*int32)(unsafe.Add(a, uint32(RC)+uint32(_consts[207])))
	if RA != RB {
		goto gP
	}
	RD = m.Env.PyDict_SetItem(m, h, v7, b0)
	a = m.M
	v8 = RD
gQ:
	v9 = 0
	if v9 <= v8 {
		goto gR
	}
	aH = b
	aI = 406
	aJ = b0
	aK = 0
	aL = h
	aM = v9
	goto m
gP:
	RE = m.Env.PyObject_SetItem(m, h, v7, b0)
	a = m.M
	v8 = RE
	goto gQ
gR:
	wa = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < wa {
		goto dU
	}
	wb = wa + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = wb
	if wb != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
dU:
	wc = 409
	c7 = m.Env.PyDict_New(m)
	a = m.M
	if c7 == 0 {
		jS = wc
		goto T
	}
	wd = m.G1
	RF = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[101])))
	RG = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[100])))
	RH = m.Env.PyDict_SetItem(m, c7, RF, RG)
	a = m.M
	if RH < 0 {
		goto dV
	}
	gf = m.G1
	we = 0
	RI = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[208])))
	RJ = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[103])))
	RK = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[1])))
	RL = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[209])))
	b1 = Fn1809(m, gf+703088, we, RI, RJ, RK, RL)
	a = m.M
	if b1 == we {
		goto dV
	}
	RM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b1)+76)) = c7
	gg = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < gg {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = gg + 1
	if gg == 1073741823 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = gg
	if gg != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
aO:
	RN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	RO = m.G11
	RP = m.G1
	wf = *(*int32)(unsafe.Add(a, uint32(RP)+uint32(_consts[181])))
	if RN != RO {
		goto gS
	}
	RQ = m.Env.PyDict_SetItem(m, h, wf, b1)
	a = m.M
	wg = RQ
gT:
	wh = 0
	if wh <= wg {
		goto gU
	}
	jT = 409
	jU = wh
	jV = b1
	goto aI
dV:
	hP = wc
	hQ = c7
	hR = h
	goto F
gS:
	RR = m.Env.PyObject_SetItem(m, h, wf, b1)
	a = m.M
	wg = RR
	goto gT
gU:
	wi = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < wi {
		goto dW
	}
	wj = wi + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = wj
	if wj != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
dW:
	b2 = m.Env.PyDict_New(m)
	a = m.M
	if b2 == 0 {
		bk = 412
		bl = h
		bm = 0
		goto n
	}
	wk = 0
	wl = 412
	wm = m.G1
	RS = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[101])))
	RT = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[210])))
	RU = m.Env.PyDict_SetItem(m, b2, RS, RT)
	a = m.M
	if RU < wk {
		cC = wl
		cD = wk
		cE = h
		cF = b2
		goto r
	}
	lA = 0
	gh = m.G1
	RV = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[211])))
	RW = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[103])))
	RX = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[1])))
	RY = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[212])))
	b3 = Fn1809(m, gh+703104, lA, RV, RW, RX, RY)
	a = m.M
	if b3 == lA {
		d6 = wl
		d7 = lA
		d8 = h
		d9 = b2
		goto x
	}
	RZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3)+76)) = b2
	gi = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gi {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = gi + 1
	if gi == 1073741823 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = gi
	if gi != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aP:
	R0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	R1 = m.G11
	R2 = m.G1
	wn = *(*int32)(unsafe.Add(a, uint32(R2)+uint32(_consts[213])))
	if R0 != R1 {
		goto gV
	}
	R3 = m.Env.PyDict_SetItem(m, h, wn, b3)
	a = m.M
	wo = R3
gW:
	wp = 0
	if wp <= wo {
		goto gX
	}
	aH = b
	aI = 412
	aJ = b3
	aK = 0
	aL = h
	aM = wp
	goto m
gV:
	R4 = m.Env.PyObject_SetItem(m, h, wn, b3)
	a = m.M
	wo = R4
	goto gW
gX:
	wq = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < wq {
		goto dX
	}
	wr = wq + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = wr
	if wr != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
dX:
	ws = m.G1
	R5 = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[4])))
	R6 = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[182])))
	wt = 361
	R7 = m.G8
	dN = Fn1815(m, R7, R6, R5, h)
	a = m.M
	if dN == 0 {
		jS = wt
		goto T
	}
	R8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dN)
	a = m.M
	wu = m.G1
	R9 = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[1])))
	Sa = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[182])))
	Sb = m.Env.PyDict_SetItem(m, R9, Sa, dN)
	a = m.M
	if !(0 <= Sb) {
		hP = wt
		hQ = dN
		hR = h
		goto F
	}
	wv = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < wv {
		goto dY
	}
	ww = wv + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = ww
	if ww != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
dY:
	wx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < wx {
		goto dZ
	}
	wy = wx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = wy
	if wy != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
dZ:
	Sc = m.G1
	Sd = *(*int32)(unsafe.Add(a, uint32(Sc)+uint32(_consts[182])))
	e1 = Fn1807(m, Sd)
	a = m.M
	if e1 == 0 {
		c = b
		d = jk
		e = 421
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e1
	wz = 421
	X = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if X == 0 {
		lB = 0
		aH = b
		aI = wz
		aJ = lB
		aK = lB
		aL = e1
		aM = lB
		goto m
	}
	wA = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < wA {
		goto d0
	}
	wB = wA + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = wB
	if wB != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
d0:
	wC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < wC {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = wC + 1
gY:
	i = Fn1812(m, X)
	a = m.M
	if i == 0 {
		wD = 0
		aH = b
		aI = wz
		aJ = X
		aK = wD
		aL = X
		aM = wD
		goto m
	}
	wE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < wE {
		goto d1
	}
	wF = wE + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = wF
	if wF != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
d1:
	wG = 0
	j = Fn1813(m, i)
	a = m.M
	if j == 0 {
		Di = 421
		Dj = wG
		Dk = X
		Dl = i
		goto dB
	}
	lC = m.G1
	wH = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[214])))
	Se = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[103])))
	Sf = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[215])))
	f = Fn1814(m, j, i, wH, wH, Se, Sf)
	a = m.M
	if f == 0 {
		DA = 421
		DB = wG
		DC = X
		DD = j
		DE = i
		goto c6
	}
	if i == X {
		goto d2
	}
	wI = 0
	Sg = m.G1
	Sh = m.Env.PyDict_SetItemString(m, f, Sg+84701, X)
	a = m.M
	if wI <= Sh {
		goto d2
	}
	hI = 421
	hJ = wI
	hK = X
V:
	mc = 0
	n = b
	o = hI
	p = hJ
	q = f
	r = hK
	s = mc
	t = j
	u = mc
	v = mc
	w = i
	goto b
aQ:
	C5 = 0
	hS = md
	hT = f
	hU = C5
	hV = C5
	hW = j
	hX = me
	hY = i
	goto E
d2:
	wJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < wJ {
		goto d3
	}
	wK = wJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = wK
	if wK != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
d3:
	Si = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Sj = m.G11
	wL = m.G1
	wM = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[216])))
	wN = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[184])))
	if Si != Sj {
		goto gZ
	}
	Sk = m.Env.PyDict_SetItem(m, f, wN, wM)
	a = m.M
	wO = Sk
g0:
	lD = 0
	if lD <= wO {
		goto g1
	}
	md = 428
	me = lD
	goto aQ
gZ:
	Sl = m.Env.PyObject_SetItem(m, f, wN, wM)
	a = m.M
	wO = Sl
	goto g0
g1:
	lE = 430
	c8 = m.Env.PyDict_New(m)
	a = m.M
	if c8 == 0 {
		md = lE
		me = lD
		goto aQ
	}
	wP = 0
	wQ = m.G1
	Sm = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[158])))
	Sn = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[41])))
	So = m.Env.PyDict_SetItem(m, c8, Sm, Sn)
	a = m.M
	if So < wP {
		C4 = wP
		goto d4
	}
	lF = 0
	gj = m.G1
	Sp = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[217])))
	Sq = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[103])))
	Sr = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[1])))
	Ss = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[218])))
	b4 = Fn1809(m, gj+703120, lF, Sp, Sq, Sr, Ss)
	a = m.M
	if b4 == lF {
		C4 = lF
		goto d4
	}
	St = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b4)+76)) = c8
	gk = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < gk {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = gk + 1
	if gk == 1073741823 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = gk
	if gk != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
aR:
	Su = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Sv = m.G11
	Sw = m.G1
	wR = *(*int32)(unsafe.Add(a, uint32(Sw)+uint32(_consts[219])))
	if Su != Sv {
		goto g2
	}
	Sx = m.Env.PyDict_SetItem(m, f, wR, b4)
	a = m.M
	wS = Sx
g3:
	if 0 <= wS {
		goto g4
	}
	jn = 0
	n = b
	o = lE
	p = jn
	q = f
	r = jn
	s = jn
	t = j
	u = b4
	v = jn
	w = i
	goto b
d4:
	hI = lE
	hJ = C4
	hK = c8
	goto V
g2:
	Sy = m.Env.PyObject_SetItem(m, f, wR, b4)
	a = m.M
	wS = Sy
	goto g3
g4:
	wT = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < wT {
		goto d5
	}
	wU = wT + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = wU
	if wU != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
d5:
	gl = 433
	bd = m.Env.PyDict_New(m)
	a = m.M
	if bd == 0 {
		bj = gl
		goto o
	}
	wV = 0
	wW = m.G1
	Sz = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[220])))
	SA = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[100])))
	SB = m.Env.PyDict_SetItem(m, bd, Sz, SA)
	a = m.M
	if SB < wV {
		d0 = gl
		d1 = wV
		d2 = bd
		goto y
	}
	wX = 0
	wY = m.G1
	SC = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[101])))
	SD = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[41])))
	SE = m.Env.PyDict_SetItem(m, bd, SC, SD)
	a = m.M
	if SE < wX {
		d0 = gl
		d1 = wX
		d2 = bd
		goto y
	}
	lG = 0
	gm = m.G1
	SF = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[221])))
	SG = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[103])))
	SH = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[1])))
	SI = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[222])))
	b5 = Fn1809(m, gm+703136, lG, SF, SG, SH, SI)
	a = m.M
	if b5 == lG {
		d0 = gl
		d1 = lG
		d2 = bd
		goto y
	}
	SJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5)+76)) = bd
	gn = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gn {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = gn + 1
	if gn == 1073741823 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = gn
	if gn != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aS:
	SK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	SL = m.G11
	SM = m.G1
	wZ = *(*int32)(unsafe.Add(a, uint32(SM)+uint32(_consts[223])))
	if SK != SL {
		goto g5
	}
	SN = m.Env.PyDict_SetItem(m, f, wZ, b5)
	a = m.M
	w0 = SN
g6:
	if 0 <= w0 {
		goto g7
	}
	cG = gl
	cH = f
	cI = b5
	cJ = j
	cK = i
	goto q
o:
	md = bj
	me = 0
	goto aQ
y:
	mb = 0
	n = b
	o = d0
	p = d1
	q = f
	r = mb
	s = mb
	t = j
	u = d2
	v = mb
	w = i
	goto b
g5:
	SO = m.Env.PyObject_SetItem(m, f, wZ, b5)
	a = m.M
	w0 = SO
	goto g6
g7:
	w1 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < w1 {
		goto d6
	}
	w2 = w1 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = w2
	if w2 != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
d6:
	lH = 439
	bu = m.Env.PyDict_New(m)
	a = m.M
	if bu == 0 {
		bj = lH
		goto o
	}
	w3 = 0
	w4 = m.G1
	SP = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[220])))
	SQ = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[41])))
	SR = m.Env.PyDict_SetItem(m, bu, SP, SQ)
	a = m.M
	if SR < w3 {
		jR = w3
		goto W
	}
	w5 = 0
	w6 = m.G1
	SS = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[224])))
	ST = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[41])))
	SU = m.Env.PyDict_SetItem(m, bu, SS, ST)
	a = m.M
	if SU < w5 {
		jR = w5
		goto W
	}
	w7 = 0
	w8 = m.G1
	SV = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[101])))
	SW = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[41])))
	SX = m.Env.PyDict_SetItem(m, bu, SV, SW)
	a = m.M
	if SX < w7 {
		jR = w7
		goto W
	}
	lI = 0
	gp = m.G1
	SY = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[225])))
	SZ = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[103])))
	S0 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[1])))
	S1 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[226])))
	bv = Fn1809(m, gp+703152, lI, SY, SZ, S0, S1)
	a = m.M
	if bv == lI {
		jR = lI
		goto W
	}
	S2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bv)
	a = m.M
	S3 = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(S3)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(bv)+64)) = lJ
	w9 = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if 1073741823 < w9 {
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(lJ))) = w9 + 1
g8:
	*(*int32)(unsafe.Add(a, uint32(bv)+76)) = bu
	gq = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gq {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = gq + 1
	if gq == 1073741823 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = gq
	if gq != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aT:
	S4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S5 = m.G11
	S6 = m.G1
	xa = *(*int32)(unsafe.Add(a, uint32(S6)+uint32(_consts[228])))
	if S4 != S5 {
		goto g9
	}
	S7 = m.Env.PyDict_SetItem(m, f, xa, bv)
	a = m.M
	xb = S7
ha:
	if 0 <= xb {
		goto hb
	}
	jo = 0
	n = b
	o = lH
	p = jo
	q = f
	r = jo
	s = jo
	t = j
	u = bv
	v = jo
	w = i
	goto b
W:
	hI = lH
	hJ = jR
	hK = bu
	goto V
g9:
	S8 = m.Env.PyObject_SetItem(m, f, xa, bv)
	a = m.M
	xb = S8
	goto ha
hb:
	xc = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < xc {
		goto d7
	}
	xd = xc + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = xd
	if xd != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
d7:
	jp = 442
	b6 = m.Env.PyDict_New(m)
	a = m.M
	if b6 == 0 {
		bj = jp
		goto o
	}
	xe = 0
	xf = m.G1
	S9 = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[101])))
	Ta = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[229])))
	Tb = m.Env.PyDict_SetItem(m, b6, S9, Ta)
	a = m.M
	if Tb < xe {
		d0 = jp
		d1 = xe
		d2 = b6
		goto y
	}
	lK = 0
	gr = m.G1
	Tc = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[230])))
	Td = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[103])))
	Te = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[1])))
	Tf = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[231])))
	b7 = Fn1809(m, gr+703168, lK, Tc, Td, Te, Tf)
	a = m.M
	if b7 == lK {
		d0 = jp
		d1 = lK
		d2 = b6
		goto y
	}
	Tg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b7)+76)) = b6
	gs = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gs {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = gs + 1
	if gs == 1073741823 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = gs
	if gs != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aU:
	Th = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Ti = m.G11
	Tj = m.G1
	xg = *(*int32)(unsafe.Add(a, uint32(Tj)+uint32(_consts[232])))
	if Th != Ti {
		goto hc
	}
	Tk = m.Env.PyDict_SetItem(m, f, xg, b7)
	a = m.M
	xh = Tk
hd:
	if 0 <= xh {
		goto he
	}
	cG = jp
	cH = f
	cI = b7
	cJ = j
	cK = i
	goto q
hc:
	Tl = m.Env.PyObject_SetItem(m, f, xg, b7)
	a = m.M
	xh = Tl
	goto hd
he:
	xi = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < xi {
		goto d8
	}
	xj = xi + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = xj
	if xj != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
d8:
	lL = 448
	c9 = m.Env.PyDict_New(m)
	a = m.M
	if c9 == 0 {
		bj = lL
		goto o
	}
	xk = 0
	xl = m.G1
	Tm = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[101])))
	Tn = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[233])))
	To = m.Env.PyDict_SetItem(m, c9, Tm, Tn)
	a = m.M
	if To < xk {
		C3 = xk
		goto d9
	}
	lM = 0
	gt = m.G1
	Tp = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[234])))
	Tq = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[103])))
	Tr = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[1])))
	Ts = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[235])))
	b8 = Fn1809(m, gt+703184, lM, Tp, Tq, Tr, Ts)
	a = m.M
	if b8 == lM {
		C3 = lM
		goto d9
	}
	Tt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b8)+76)) = c9
	gu = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < gu {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = gu + 1
	if gu == 1073741823 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = gu
	if gu != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
aV:
	Tu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Tv = m.G11
	Tw = m.G1
	xm = *(*int32)(unsafe.Add(a, uint32(Tw)+uint32(_consts[236])))
	if Tu != Tv {
		goto hf
	}
	Tx = m.Env.PyDict_SetItem(m, f, xm, b8)
	a = m.M
	xn = Tx
hg:
	if 0 <= xn {
		goto hh
	}
	jq = 0
	n = b
	o = lL
	p = jq
	q = f
	r = jq
	s = jq
	t = j
	u = b8
	v = jq
	w = i
	goto b
d9:
	hI = lL
	hJ = C3
	hK = c9
	goto V
hf:
	Ty = m.Env.PyObject_SetItem(m, f, xm, b8)
	a = m.M
	xn = Ty
	goto hg
hh:
	xo = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < xo {
		goto ea
	}
	xp = xo + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = xp
	if xp != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
ea:
	jr = 455
	b9 = m.Env.PyDict_New(m)
	a = m.M
	if b9 == 0 {
		bj = jr
		goto o
	}
	xq = 0
	xr = m.G1
	Tz = *(*int32)(unsafe.Add(a, uint32(xr)+uint32(_consts[101])))
	TA = *(*int32)(unsafe.Add(a, uint32(xr)+uint32(_consts[233])))
	TB = m.Env.PyDict_SetItem(m, b9, Tz, TA)
	a = m.M
	if TB < xq {
		d0 = jr
		d1 = xq
		d2 = b9
		goto y
	}
	lN = 0
	gv = m.G1
	TC = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[237])))
	TD = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[103])))
	TE = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[1])))
	TF = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[238])))
	ca = Fn1809(m, gv+703200, lN, TC, TD, TE, TF)
	a = m.M
	if ca == lN {
		d0 = jr
		d1 = lN
		d2 = b9
		goto y
	}
	TG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ca)+76)) = b9
	gw = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < gw {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = gw + 1
	if gw == 1073741823 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = gw
	if gw != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aW:
	TH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	TI = m.G11
	TJ = m.G1
	xs = *(*int32)(unsafe.Add(a, uint32(TJ)+uint32(_consts[239])))
	if TH != TI {
		goto hi
	}
	TK = m.Env.PyDict_SetItem(m, f, xs, ca)
	a = m.M
	xt = TK
hj:
	if 0 <= xt {
		goto hk
	}
	cG = jr
	cH = f
	cI = ca
	cJ = j
	cK = i
	goto q
hi:
	TL = m.Env.PyObject_SetItem(m, f, xs, ca)
	a = m.M
	xt = TL
	goto hj
hk:
	xu = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < xu {
		goto eb
	}
	xv = xu + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = xv
	if xv != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
eb:
	js = 458
	cb = m.Env.PyDict_New(m)
	a = m.M
	if cb == 0 {
		bj = js
		goto o
	}
	xw = 0
	xx = m.G1
	TM = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[101])))
	TN = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[240])))
	TO = m.Env.PyDict_SetItem(m, cb, TM, TN)
	a = m.M
	if !(xw <= TO) {
		hI = js
		hJ = xw
		hK = cb
		goto V
	}
	xy = 0
	gx = m.G1
	TP = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[241])))
	TQ = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[103])))
	TR = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[1])))
	TS = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[242])))
	cc = Fn1809(m, gx+703216, xy, TP, TQ, TR, TS)
	a = m.M
	if cc != 0 {
		goto hl
	}
	hC = js
	hD = f
	hE = cb
	hF = j
	hG = xy
	hH = i
X:
	ma = 0
	n = b
	o = hC
	p = ma
	q = hD
	r = hE
	s = ma
	t = hF
	u = hG
	v = ma
	w = hH
	goto b
hl:
	TT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+76)) = cb
	gy = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gy {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = gy + 1
	if gy == 1073741823 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = gy
	if gy != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
aX:
	TU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	TV = m.G11
	TW = m.G1
	xz = *(*int32)(unsafe.Add(a, uint32(TW)+uint32(_consts[243])))
	if TU != TV {
		goto hm
	}
	TX = m.Env.PyDict_SetItem(m, f, xz, cc)
	a = m.M
	xA = TX
hn:
	if 0 <= xA {
		goto ho
	}
	jt = 0
	n = b
	o = js
	p = jt
	q = f
	r = jt
	s = jt
	t = j
	u = cc
	v = jt
	w = i
	goto b
hm:
	TY = m.Env.PyObject_SetItem(m, f, xz, cc)
	a = m.M
	xA = TY
	goto hn
ho:
	xB = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < xB {
		goto ec
	}
	xC = xB + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = xC
	if xC != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
ec:
	ju = 462
	cd = m.Env.PyDict_New(m)
	a = m.M
	if cd == 0 {
		bj = ju
		goto o
	}
	xD = m.G1
	TZ = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[101])))
	T1 = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[244])))
	T2 = m.Env.PyDict_SetItem(m, cd, TZ, T1)
	a = m.M
	if T2 < 0 {
		do = ju
		dp = f
		dq = j
		dr = cd
		ds = i
		goto v
	}
	gz = m.G1
	xE = 0
	T3 = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[245])))
	T4 = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[103])))
	T5 = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[1])))
	T6 = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[246])))
	ce = Fn1809(m, gz+703232, xE, T3, T4, T5, T6)
	a = m.M
	if ce == xE {
		do = ju
		dp = f
		dq = j
		dr = cd
		ds = i
		goto v
	}
	T7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+76)) = cd
	gA = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < gA {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = gA + 1
	if gA == 1073741823 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = gA
	if gA != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aY:
	T8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	T9 = m.G11
	Ua = m.G1
	xF = *(*int32)(unsafe.Add(a, uint32(Ua)+uint32(_consts[247])))
	if T8 != T9 {
		goto hp
	}
	Ub = m.Env.PyDict_SetItem(m, f, xF, ce)
	a = m.M
	xG = Ub
hq:
	if 0 <= xG {
		goto hr
	}
	cG = ju
	cH = f
	cI = ce
	cJ = j
	cK = i
	goto q
v:
	hC = do
	hD = dp
	hE = 0
	hF = dq
	hG = dr
	hH = ds
	goto X
hp:
	Uc = m.Env.PyObject_SetItem(m, f, xF, ce)
	a = m.M
	xG = Uc
	goto hq
hr:
	xH = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < xH {
		goto ed
	}
	xI = xH + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = xI
	if xI != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
ed:
	lO = 467
	da = m.Env.PyDict_New(m)
	a = m.M
	if da == 0 {
		bj = lO
		goto o
	}
	xJ = 0
	xK = m.G1
	Ud = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[101])))
	Ue = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[108])))
	Uf = m.Env.PyDict_SetItem(m, da, Ud, Ue)
	a = m.M
	if Uf < xJ {
		C2 = xJ
		goto ee
	}
	lP = 0
	gB = m.G1
	Ug = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[248])))
	Uh = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[103])))
	Ui = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[1])))
	Uj = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[249])))
	cf = Fn1809(m, gB+703248, lP, Ug, Uh, Ui, Uj)
	a = m.M
	if cf == lP {
		C2 = lP
		goto ee
	}
	Uk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cf)+76)) = da
	gC = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < gC {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = gC + 1
	if gC == 1073741823 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = gC
	if gC != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
aZ:
	Ul = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Um = m.G11
	Un = m.G1
	xL = *(*int32)(unsafe.Add(a, uint32(Un)+uint32(_consts[250])))
	if Ul != Um {
		goto hs
	}
	Uo = m.Env.PyDict_SetItem(m, f, xL, cf)
	a = m.M
	xM = Uo
ht:
	if 0 <= xM {
		goto hu
	}
	jv = 0
	n = b
	o = lO
	p = jv
	q = f
	r = jv
	s = jv
	t = j
	u = cf
	v = jv
	w = i
	goto b
ee:
	hC = lO
	hD = f
	hE = da
	hF = j
	hG = C2
	hH = i
	goto X
hs:
	Up = m.Env.PyObject_SetItem(m, f, xL, cf)
	a = m.M
	xM = Up
	goto ht
hu:
	xN = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < xN {
		goto ef
	}
	xO = xN + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = xO
	if xO != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
ef:
	gD = 470
	be = m.Env.PyDict_New(m)
	a = m.M
	if be == 0 {
		bj = gD
		goto o
	}
	xP = m.G1
	Uq = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[251])))
	Ur = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[41])))
	Us = m.Env.PyDict_SetItem(m, be, Uq, Ur)
	a = m.M
	if Us < 0 {
		do = gD
		dp = f
		dq = j
		dr = be
		ds = i
		goto v
	}
	xQ = m.G1
	Ut = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[101])))
	Uu = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[111])))
	Uv = m.Env.PyDict_SetItem(m, be, Ut, Uu)
	a = m.M
	if Uv < 0 {
		do = gD
		dp = f
		dq = j
		dr = be
		ds = i
		goto v
	}
	gE = m.G1
	xR = 0
	Uw = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[252])))
	Ux = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[103])))
	Uy = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[1])))
	Uz = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[253])))
	cg = Fn1809(m, gE+703264, xR, Uw, Ux, Uy, Uz)
	a = m.M
	if cg == xR {
		do = gD
		dp = f
		dq = j
		dr = be
		ds = i
		goto v
	}
	UA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+76)) = be
	gF = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gF {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = gF + 1
	if gF == 1073741823 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = gF
	if gF != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
a0:
	UB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	UC = m.G11
	UD = m.G1
	xS = *(*int32)(unsafe.Add(a, uint32(UD)+uint32(_consts[254])))
	if UB != UC {
		goto hv
	}
	UE = m.Env.PyDict_SetItem(m, f, xS, cg)
	a = m.M
	xT = UE
hw:
	if 0 <= xT {
		goto hx
	}
	cG = gD
	cH = f
	cI = cg
	cJ = j
	cK = i
	goto q
hv:
	UF = m.Env.PyObject_SetItem(m, f, xS, cg)
	a = m.M
	xT = UF
	goto hw
hx:
	xU = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < xU {
		goto eg
	}
	xV = xU + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = xV
	if xV != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
eg:
	lQ = 473
	ch = m.Env.PyDict_New(m)
	a = m.M
	if ch == 0 {
		bj = lQ
		goto o
	}
	xW = 0
	xX = m.G1
	UG = *(*int32)(unsafe.Add(a, uint32(xX)+uint32(_consts[255])))
	UH = *(*int32)(unsafe.Add(a, uint32(xX)+uint32(_consts[41])))
	UI = m.Env.PyDict_SetItem(m, ch, UG, UH)
	a = m.M
	if UI < xW {
		l9 = xW
		goto a1
	}
	xY = 0
	xZ = m.G1
	UJ = *(*int32)(unsafe.Add(a, uint32(xZ)+uint32(_consts[101])))
	UK = *(*int32)(unsafe.Add(a, uint32(xZ)+uint32(_consts[111])))
	UL = m.Env.PyDict_SetItem(m, ch, UJ, UK)
	a = m.M
	if UL < xY {
		l9 = xY
		goto a1
	}
	lR = 0
	gG = m.G1
	UM = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[256])))
	UN = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[103])))
	UO = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[1])))
	UP = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[257])))
	ci = Fn1809(m, gG+703280, lR, UM, UN, UO, UP)
	a = m.M
	if ci == lR {
		l9 = lR
		goto a1
	}
	UQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci)+76)) = ch
	gH = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < gH {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = gH + 1
	if gH == 1073741823 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = gH
	if gH != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
a2:
	UR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	US = m.G11
	UT = m.G1
	x0 = *(*int32)(unsafe.Add(a, uint32(UT)+uint32(_consts[258])))
	if UR != US {
		goto hy
	}
	UU = m.Env.PyDict_SetItem(m, f, x0, ci)
	a = m.M
	x1 = UU
hz:
	if 0 <= x1 {
		goto hA
	}
	jw = 0
	n = b
	o = lQ
	p = jw
	q = f
	r = jw
	s = jw
	t = j
	u = ci
	v = jw
	w = i
	goto b
a1:
	hC = lQ
	hD = f
	hE = ch
	hF = j
	hG = l9
	hH = i
	goto X
hy:
	UV = m.Env.PyObject_SetItem(m, f, x0, ci)
	a = m.M
	x1 = UV
	goto hz
hA:
	x2 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < x2 {
		goto eh
	}
	x3 = x2 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = x3
	if x3 != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
eh:
	jx = 476
	cj = m.Env.PyDict_New(m)
	a = m.M
	if cj == 0 {
		bj = jx
		goto o
	}
	x4 = m.G1
	UW = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[101])))
	UX = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[187])))
	UY = m.Env.PyDict_SetItem(m, cj, UW, UX)
	a = m.M
	if UY < 0 {
		do = jx
		dp = f
		dq = j
		dr = cj
		ds = i
		goto v
	}
	gI = m.G1
	x5 = 0
	UZ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[259])))
	U0 = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[103])))
	U1 = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[1])))
	U2 = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[260])))
	ck = Fn1809(m, gI+703296, x5, UZ, U0, U1, U2)
	a = m.M
	if ck == x5 {
		do = jx
		dp = f
		dq = j
		dr = cj
		ds = i
		goto v
	}
	U3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ck)+76)) = cj
	gJ = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < gJ {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = gJ + 1
	if gJ == 1073741823 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = gJ
	if gJ != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
a3:
	U4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U5 = m.G11
	U6 = m.G1
	x6 = *(*int32)(unsafe.Add(a, uint32(U6)+uint32(_consts[190])))
	if U4 != U5 {
		goto hB
	}
	U7 = m.Env.PyDict_SetItem(m, f, x6, ck)
	a = m.M
	x7 = U7
hC:
	if 0 <= x7 {
		goto hD
	}
	cG = jx
	cH = f
	cI = ck
	cJ = j
	cK = i
	goto q
hB:
	U8 = m.Env.PyObject_SetItem(m, f, x6, ck)
	a = m.M
	x7 = U8
	goto hC
hD:
	x8 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < x8 {
		goto ei
	}
	x9 = x8 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = x9
	if x9 != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
ei:
	lS = 479
	db = m.Env.PyDict_New(m)
	a = m.M
	if db == 0 {
		CS = lS
		CT = f
		CU = j
		CV = i
		goto ej
	}
	ya = 0
	yb = m.G1
	U9 = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[101])))
	Va = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[100])))
	Vb = m.Env.PyDict_SetItem(m, db, U9, Va)
	a = m.M
	if Vb < ya {
		CR = ya
		goto ek
	}
	lT = 0
	gK = m.G1
	Vc = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[261])))
	Vd = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[103])))
	Ve = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[1])))
	Vf = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[262])))
	cl = Fn1809(m, gK+703312, lT, Vc, Vd, Ve, Vf)
	a = m.M
	if cl == lT {
		CR = lT
		goto ek
	}
	Vg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+76)) = db
	gL = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < gL {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = gL + 1
	if gL == 1073741823 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = gL
	if gL != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
a4:
	Vh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Vi = m.G11
	Vj = m.G1
	yc = *(*int32)(unsafe.Add(a, uint32(Vj)+uint32(_consts[193])))
	if Vh != Vi {
		goto hE
	}
	Vk = m.Env.PyDict_SetItem(m, f, yc, cl)
	a = m.M
	yd = Vk
hF:
	if 0 <= yd {
		goto hG
	}
	jy = 0
	n = b
	o = lS
	p = jy
	q = f
	r = jy
	s = jy
	t = j
	u = cl
	v = jy
	w = i
	goto b
el:
	C1 = 0
	hS = CW
	hT = CX
	hU = C1
	hV = CY
	hW = CZ
	hX = C1
	hY = C0
	goto E
ej:
	CW = CS
	CX = CT
	CY = 0
	CZ = CU
	C0 = CV
	goto el
ek:
	hC = lS
	hD = f
	hE = db
	hF = j
	hG = CR
	hH = i
	goto X
hE:
	Vl = m.Env.PyObject_SetItem(m, f, yc, cl)
	a = m.M
	yd = Vl
	goto hF
hG:
	ye = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ye {
		goto em
	}
	yf = ye + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = yf
	if yf != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
em:
	Vm = m.G1
	Vn = *(*int32)(unsafe.Add(a, uint32(Vm)+uint32(_consts[214])))
	dO = Fn1815(m, j, Vn, i, f)
	a = m.M
	if dO == 0 {
		CW = 421
		CX = f
		CY = 0
		CZ = j
		C0 = i
		goto el
	}
	Vo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dO)
	a = m.M
	yg = m.G1
	Vp = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[1])))
	Vq = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[214])))
	Vr = m.Env.PyDict_SetItem(m, Vp, Vq, dO)
	a = m.M
	if !(0 <= Vr) {
		jz = 0
		n = b
		o = 421
		p = jz
		q = f
		r = jz
		s = jz
		t = j
		u = dO
		v = jz
		w = i
		goto b
	}
	yh = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < yh {
		goto en
	}
	yi = yh + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = yi
	if yi != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
en:
	yj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < yj {
		goto eo
	}
	yk = yj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = yk
	if yk != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
eo:
	yl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < yl {
		goto ep
	}
	ym = yl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ym
	if ym != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ep:
	yn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < yn {
		goto eq
	}
	yo = yn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = yo
	if yo != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
eq:
	Vs = m.G1
	Vt = *(*int32)(unsafe.Add(a, uint32(Vs)+uint32(_consts[182])))
	e2 = Fn1807(m, Vt)
	a = m.M
	if e2 == 0 {
		c = b
		d = 1
		e = 483
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e2
	yp = 0
	yq = 483
	Y = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if Y == 0 {
		jA = 0
		mf = yq
		mg = jA
		mh = jA
		mi = jA
		mj = yp
		mk = jA
		ml = e2
		goto dF
	}
	yr = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < yr {
		goto er
	}
	ys = yr + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = ys
	if ys != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
er:
	yt = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < yt {
		goto hH
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = yt + 1
hH:
	k = Fn1812(m, Y)
	a = m.M
	if k == 0 {
		gM = 0
		n = b
		o = yq
		p = gM
		q = gM
		r = gM
		s = gM
		t = Y
		u = yp
		v = gM
		w = Y
		goto b
	}
	yu = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < yu {
		goto es
	}
	yv = yu + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = yv
	if yv != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
es:
	l = Fn1813(m, k)
	a = m.M
	if l != 0 {
		goto hI
	}
	yw = 0
	CJ = 483
	CK = yw
	CL = k
	CM = Y
	CN = yw
hJ:
	l8 = 0
	kg = b
	kh = CJ
	ki = CK
	kj = CL
	kk = l8
	kl = l8
	km = CM
	kn = CN
	ko = l8
	goto fG
et:
	Da = CO
	Db = k
	Dc = CP
	Dd = CQ
	De = g
	Df = 0
	Dg = l
	goto dC
k:
	CO = a5
	CP = 0
	CQ = a6
	goto et
Y:
	jQ = 0
	n = b
	o = 490
	p = jQ
	q = k
	r = jQ
	s = jQ
	t = bw
	u = g
	v = jQ
	w = l
	goto b
a5:
	aC = 498
	aD = k
	aE = cn
	aF = g
	aG = l
	goto h
a6:
	jP = 0
	n = b
	o = 506
	p = jP
	q = k
	r = jP
	s = jP
	t = cp
	u = g
	v = jP
	w = l
	goto b
a7:
	aC = 514
	aD = k
	aE = cr
	aF = g
	aG = l
	goto h
Z:
	jO = 0
	n = b
	o = 523
	p = jO
	q = k
	r = jO
	s = jO
	t = bx
	u = g
	v = jO
	w = l
	goto b
H:
	aC = 562
	aD = k
	aE = bf
	aF = g
	aG = l
	goto h
a8:
	jN = 0
	n = b
	o = 601
	p = cv
	q = k
	r = jN
	s = jN
	t = jN
	u = g
	v = jN
	w = l
	goto b
a9:
	aC = 615
	aD = k
	aE = cw
	aF = g
	aG = l
	goto h
ba:
	jM = 0
	n = b
	o = 621
	p = jM
	q = k
	r = jM
	s = jM
	t = cx
	u = g
	v = jM
	w = l
	goto b
eu:
	aC = 625
	aD = k
	aE = dd
	aF = g
	aG = l
	goto h
hI:
	jB = 483
	lU = m.G1
	yx = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[263])))
	Vu = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[103])))
	Vv = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[264])))
	g = Fn1814(m, l, k, yx, yx, Vu, Vv)
	a = m.M
	if g == 0 {
		CS = jB
		CT = k
		CU = Y
		CV = l
		goto ej
	}
	if k == Y {
		goto hK
	}
	Vw = m.G1
	Vx = m.Env.PyDict_SetItemString(m, g, Vw+84701, Y)
	a = m.M
	if Vx < 0 {
		do = jB
		dp = k
		dq = Y
		dr = g
		ds = l
		goto v
	}
hK:
	yy = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < yy {
		goto ev
	}
	yz = yy + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = yz
	if yz != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ev:
	Vy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Vz = m.G11
	yA = m.G1
	yB = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[265])))
	yC = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[184])))
	if Vy != Vz {
		goto hL
	}
	VA = m.Env.PyDict_SetItem(m, g, yC, yB)
	a = m.M
	yD = VA
hM:
	lV = 0
	if lV <= yD {
		goto hN
	}
	a5 = 488
	a6 = lV
	goto k
hL:
	VB = m.Env.PyObject_SetItem(m, g, yC, yB)
	a = m.M
	yD = VB
	goto hM
hN:
	bw = m.Env.PyDict_New(m)
	a = m.M
	if bw == 0 {
		a5 = 490
		a6 = lV
		goto k
	}
	yE = m.G1
	VC = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[266])))
	VD = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[41])))
	VE = m.Env.PyDict_SetItem(m, bw, VC, VD)
	a = m.M
	if VE < 0 {
		goto Y
	}
	yF = m.G1
	VF = *(*int32)(unsafe.Add(a, uint32(yF)+uint32(_consts[243])))
	VG = *(*int32)(unsafe.Add(a, uint32(yF)+uint32(_consts[267])))
	VH = m.Env.PyDict_SetItem(m, bw, VF, VG)
	a = m.M
	if VH < 0 {
		goto Y
	}
	yG = m.G1
	VI = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[101])))
	VJ = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[117])))
	VK = m.Env.PyDict_SetItem(m, bw, VI, VJ)
	a = m.M
	if VK < 0 {
		goto Y
	}
	gN = m.G1
	yH = 0
	VL = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[268])))
	VM = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[103])))
	VN = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[1])))
	VO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[269])))
	cm = Fn1809(m, gN+703328, yH, VL, VM, VN, VO)
	a = m.M
	if cm == yH {
		goto Y
	}
	VP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cm)+76)) = bw
	gO = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gO {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = gO + 1
	if gO == 1073741823 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = gO
	if gO != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bb:
	VQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	VR = m.G11
	VS = m.G1
	yI = *(*int32)(unsafe.Add(a, uint32(VS)+uint32(_consts[219])))
	if VQ != VR {
		goto hO
	}
	VT = m.Env.PyDict_SetItem(m, g, yI, cm)
	a = m.M
	yJ = VT
hP:
	if 0 <= yJ {
		goto hQ
	}
	aC = 490
	aD = k
	aE = cm
	aF = g
	aG = l
	goto h
hO:
	VU = m.Env.PyObject_SetItem(m, g, yI, cm)
	a = m.M
	yJ = VU
	goto hP
hQ:
	yK = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < yK {
		goto ew
	}
	yL = yK + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = yL
	if yL != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
ew:
	cn = m.Env.PyDict_New(m)
	a = m.M
	if cn == 0 {
		a5 = 498
		a6 = 0
		goto k
	}
	yM = m.G1
	VV = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[251])))
	VW = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[41])))
	VX = m.Env.PyDict_SetItem(m, cn, VV, VW)
	a = m.M
	if VX < 0 {
		goto a5
	}
	yN = m.G1
	VY = *(*int32)(unsafe.Add(a, uint32(yN)+uint32(_consts[101])))
	VZ = *(*int32)(unsafe.Add(a, uint32(yN)+uint32(_consts[111])))
	V0 = m.Env.PyDict_SetItem(m, cn, VY, VZ)
	a = m.M
	if V0 < 0 {
		goto a5
	}
	gP = m.G1
	yO = 0
	V1 = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[270])))
	V2 = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[103])))
	V3 = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[1])))
	V4 = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[271])))
	co = Fn1809(m, gP+703344, yO, V1, V2, V3, V4)
	a = m.M
	if co == yO {
		goto a5
	}
	V5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(co)+76)) = cn
	gQ = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < gQ {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = gQ + 1
	if gQ == 1073741823 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = gQ
	if gQ != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
bc:
	V6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	V7 = m.G11
	V8 = m.G1
	yP = *(*int32)(unsafe.Add(a, uint32(V8)+uint32(_consts[272])))
	if V6 != V7 {
		goto hR
	}
	V9 = m.Env.PyDict_SetItem(m, g, yP, co)
	a = m.M
	yQ = V9
hS:
	if 0 <= yQ {
		goto hT
	}
	jC = 0
	n = b
	o = 498
	p = jC
	q = k
	r = jC
	s = jC
	t = co
	u = g
	v = jC
	w = l
	goto b
hR:
	Wa = m.Env.PyObject_SetItem(m, g, yP, co)
	a = m.M
	yQ = Wa
	goto hS
hT:
	yR = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < yR {
		goto ex
	}
	yS = yR + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = yS
	if yS != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
ex:
	cp = m.Env.PyDict_New(m)
	a = m.M
	if cp == 0 {
		a5 = 506
		a6 = 0
		goto k
	}
	yT = m.G1
	Wb = *(*int32)(unsafe.Add(a, uint32(yT)+uint32(_consts[251])))
	Wc = *(*int32)(unsafe.Add(a, uint32(yT)+uint32(_consts[41])))
	Wd = m.Env.PyDict_SetItem(m, cp, Wb, Wc)
	a = m.M
	if Wd < 0 {
		goto a6
	}
	yU = m.G1
	We = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[101])))
	Wf = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[111])))
	Wg = m.Env.PyDict_SetItem(m, cp, We, Wf)
	a = m.M
	if Wg < 0 {
		goto a6
	}
	gR = m.G1
	yV = 0
	Wh = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[273])))
	Wi = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[103])))
	Wj = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[1])))
	Wk = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[274])))
	cq = Fn1809(m, gR+703360, yV, Wh, Wi, Wj, Wk)
	a = m.M
	if cq == yV {
		goto a6
	}
	Wl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cq)+76)) = cp
	gS = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < gS {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = gS + 1
	if gS == 1073741823 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = gS
	if gS != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
bd:
	Wm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Wn = m.G11
	Wo = m.G1
	yW = *(*int32)(unsafe.Add(a, uint32(Wo)+uint32(_consts[275])))
	if Wm != Wn {
		goto hU
	}
	Wp = m.Env.PyDict_SetItem(m, g, yW, cq)
	a = m.M
	yX = Wp
hV:
	if 0 <= yX {
		goto hW
	}
	aC = 506
	aD = k
	aE = cq
	aF = g
	aG = l
	goto h
hU:
	Wq = m.Env.PyObject_SetItem(m, g, yW, cq)
	a = m.M
	yX = Wq
	goto hV
hW:
	yY = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < yY {
		goto ey
	}
	yZ = yY + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = yZ
	if yZ != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
ey:
	cr = m.Env.PyDict_New(m)
	a = m.M
	if cr == 0 {
		a5 = 514
		a6 = 0
		goto k
	}
	y0 = m.G1
	Wr = *(*int32)(unsafe.Add(a, uint32(y0)+uint32(_consts[276])))
	Ws = *(*int32)(unsafe.Add(a, uint32(y0)+uint32(_consts[277])))
	Wt = m.Env.PyDict_SetItem(m, cr, Wr, Ws)
	a = m.M
	if Wt < 0 {
		goto a7
	}
	y1 = m.G1
	Wu = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[101])))
	Wv = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[278])))
	Ww = m.Env.PyDict_SetItem(m, cr, Wu, Wv)
	a = m.M
	if Ww < 0 {
		goto a7
	}
	gT = m.G1
	y2 = 0
	Wx = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[279])))
	Wy = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[103])))
	Wz = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[1])))
	WA = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[280])))
	cs = Fn1809(m, gT+703376, y2, Wx, Wy, Wz, WA)
	a = m.M
	if cs == y2 {
		goto a7
	}
	WB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cs)+76)) = cr
	gU = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < gU {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = gU + 1
	if gU == 1073741823 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = gU
	if gU != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
be:
	WC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	WD = m.G11
	WE = m.G1
	y3 = *(*int32)(unsafe.Add(a, uint32(WE)+uint32(_consts[281])))
	if WC != WD {
		goto hX
	}
	WF = m.Env.PyDict_SetItem(m, g, y3, cs)
	a = m.M
	y4 = WF
hY:
	if 0 <= y4 {
		goto hZ
	}
	jD = 0
	n = b
	o = 514
	p = jD
	q = k
	r = jD
	s = jD
	t = cs
	u = g
	v = jD
	w = l
	goto b
hX:
	WG = m.Env.PyObject_SetItem(m, g, y3, cs)
	a = m.M
	y4 = WG
	goto hY
hZ:
	y5 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < y5 {
		goto ez
	}
	y6 = y5 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = y6
	if y6 != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
ez:
	bx = m.Env.PyDict_New(m)
	a = m.M
	if bx == 0 {
		a5 = 523
		a6 = 0
		goto k
	}
	y7 = m.G1
	WH = *(*int32)(unsafe.Add(a, uint32(y7)+uint32(_consts[243])))
	WI = *(*int32)(unsafe.Add(a, uint32(y7)+uint32(_consts[282])))
	WJ = m.Env.PyDict_SetItem(m, bx, WH, WI)
	a = m.M
	if WJ < 0 {
		goto Z
	}
	y8 = m.G1
	WK = *(*int32)(unsafe.Add(a, uint32(y8)+uint32(_consts[283])))
	WL = *(*int32)(unsafe.Add(a, uint32(y8)+uint32(_consts[108])))
	WM = m.Env.PyDict_SetItem(m, bx, WK, WL)
	a = m.M
	if WM < 0 {
		goto Z
	}
	y9 = m.G1
	WN = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[101])))
	WO = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[284])))
	WP = m.Env.PyDict_SetItem(m, bx, WN, WO)
	a = m.M
	if WP < 0 {
		goto Z
	}
	gV = m.G1
	za = 0
	WQ = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[285])))
	WR = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[103])))
	WS = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[1])))
	WT = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[286])))
	ct = Fn1809(m, gV+703392, za, WQ, WR, WS, WT)
	a = m.M
	if ct == za {
		goto Z
	}
	WU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ct)+76)) = bx
	gW = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gW {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = gW + 1
	if gW == 1073741823 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = gW
	if gW != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bf:
	WV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	WW = m.G11
	WX = m.G1
	zb = *(*int32)(unsafe.Add(a, uint32(WX)+uint32(_consts[287])))
	if WV != WW {
		goto h0
	}
	WY = m.Env.PyDict_SetItem(m, g, zb, ct)
	a = m.M
	zc = WY
h1:
	if 0 <= zc {
		goto h2
	}
	aC = 523
	aD = k
	aE = ct
	aF = g
	aG = l
	goto h
h0:
	WZ = m.Env.PyObject_SetItem(m, g, zb, ct)
	a = m.M
	zc = WZ
	goto h1
h2:
	zd = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < zd {
		goto eA
	}
	ze = zd + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = ze
	if ze != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
eA:
	bf = m.Env.PyDict_New(m)
	a = m.M
	if bf == 0 {
		a5 = 562
		a6 = 0
		goto k
	}
	zf = m.G1
	W0 = *(*int32)(unsafe.Add(a, uint32(zf)+uint32(_consts[288])))
	W1 = *(*int32)(unsafe.Add(a, uint32(zf)+uint32(_consts[41])))
	W2 = m.Env.PyDict_SetItem(m, bf, W0, W1)
	a = m.M
	if W2 < 0 {
		goto H
	}
	zg = m.G1
	W3 = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[289])))
	W4 = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[41])))
	W5 = m.Env.PyDict_SetItem(m, bf, W3, W4)
	a = m.M
	if W5 < 0 {
		goto H
	}
	zh = m.G1
	W6 = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[290])))
	W7 = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[111])))
	W8 = m.Env.PyDict_SetItem(m, bf, W6, W7)
	a = m.M
	if W8 < 0 {
		goto H
	}
	zi = m.G1
	W9 = *(*int32)(unsafe.Add(a, uint32(zi)+uint32(_consts[101])))
	Xa = *(*int32)(unsafe.Add(a, uint32(zi)+uint32(_consts[41])))
	Xb = m.Env.PyDict_SetItem(m, bf, W9, Xa)
	a = m.M
	if Xb < 0 {
		goto H
	}
	gX = m.G1
	Xc = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[291])))
	Xd = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[103])))
	Xe = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[1])))
	Xf = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[292])))
	cu = Fn1809(m, gX+703408, 2, Xc, Xd, Xe, Xf)
	a = m.M
	if cu == 0 {
		goto H
	}
	Xg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cu)
	a = m.M
	Xh = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(Xh)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(cu)+64)) = lW
	zj = *(*int32)(unsafe.Add(a, uint32(lW)))
	if 1073741823 < zj {
		goto h3
	}
	*(*int32)(unsafe.Add(a, uint32(lW))) = zj + 1
h3:
	*(*int32)(unsafe.Add(a, uint32(cu)+76)) = bf
	gY = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gY {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = gY + 1
	if gY == 1073741823 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = gY
	if gY != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bg:
	dP = Fn1816(m, cu)
	a = m.M
	if dP == 0 {
		jE = 0
		n = b
		o = 562
		p = jE
		q = k
		r = jE
		s = jE
		t = cu
		u = g
		v = jE
		w = l
		goto b
	}
	zk = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < zk {
		goto eB
	}
	zl = zk + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = zl
	if zl != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
eB:
	Xi = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Xj = m.G11
	Xk = m.G1
	zm = *(*int32)(unsafe.Add(a, uint32(Xk)+uint32(_consts[294])))
	if Xi != Xj {
		goto h4
	}
	Xl = m.Env.PyDict_SetItem(m, g, zm, dP)
	a = m.M
	zn = Xl
h5:
	if 0 <= zn {
		goto h6
	}
	aC = 562
	aD = k
	aE = dP
	aF = g
	aG = l
	goto h
h4:
	Xm = m.Env.PyObject_SetItem(m, g, zm, dP)
	a = m.M
	zn = Xm
	goto h5
h6:
	zo = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < zo {
		goto eC
	}
	zp = zo + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = zp
	if zp != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
eC:
	cv = m.Env.PyDict_New(m)
	a = m.M
	if cv == 0 {
		a5 = 601
		a6 = 0
		goto k
	}
	zq = m.G1
	Xn = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[243])))
	Xo = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[267])))
	Xp = m.Env.PyDict_SetItem(m, cv, Xn, Xo)
	a = m.M
	if Xp < 0 {
		goto a8
	}
	zr = m.G1
	Xq = *(*int32)(unsafe.Add(a, uint32(zr)+uint32(_consts[101])))
	Xr = *(*int32)(unsafe.Add(a, uint32(zr)+uint32(_consts[282])))
	Xs = m.Env.PyDict_SetItem(m, cv, Xq, Xr)
	a = m.M
	if Xs < 0 {
		goto a8
	}
	gZ = m.G1
	Xt = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[295])))
	Xu = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[103])))
	Xv = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[1])))
	Xw = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[296])))
	dQ = Fn1809(m, gZ+703424, 1, Xt, Xu, Xv, Xw)
	a = m.M
	if dQ == 0 {
		goto a8
	}
	Xx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dQ)+76)) = cv
	g0 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < g0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = g0 + 1
	if g0 == 1073741823 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = g0
	if g0 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
bh:
	zs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zs
	Xy = m.G1
	Xz = *(*int32)(unsafe.Add(a, uint32(Xy)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dQ
	dR = Fn1810(m, Xz, b+52, -2147483647, zs)
	a = m.M
	zt = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < zt {
		goto eD
	}
	zu = zt + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = zu
	if zu != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
eD:
	if dR == 0 {
		aC = 601
		aD = k
		aE = 0
		aF = g
		aG = l
		goto h
	}
	XA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	XB = m.G11
	XC = m.G1
	zv = *(*int32)(unsafe.Add(a, uint32(XC)+uint32(_consts[298])))
	if XA != XB {
		goto h7
	}
	XD = m.Env.PyDict_SetItem(m, g, zv, dR)
	a = m.M
	zw = XD
h8:
	if 0 <= zw {
		goto h9
	}
	aC = 601
	aD = k
	aE = dR
	aF = g
	aG = l
	goto h
h7:
	XE = m.Env.PyObject_SetItem(m, g, zv, dR)
	a = m.M
	zw = XE
	goto h8
h9:
	zx = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < zx {
		goto eE
	}
	zy = zx + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = zy
	if zy != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
eE:
	cw = m.Env.PyDict_New(m)
	a = m.M
	if cw == 0 {
		a5 = 615
		a6 = 0
		goto k
	}
	zz = m.G1
	XF = *(*int32)(unsafe.Add(a, uint32(zz)+uint32(_consts[266])))
	XG = *(*int32)(unsafe.Add(a, uint32(zz)+uint32(_consts[41])))
	XH = m.Env.PyDict_SetItem(m, cw, XF, XG)
	a = m.M
	if XH < 0 {
		goto a9
	}
	zA = m.G1
	XI = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[101])))
	XJ = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[41])))
	XK = m.Env.PyDict_SetItem(m, cw, XI, XJ)
	a = m.M
	if XK < 0 {
		goto a9
	}
	g1 = m.G1
	XL = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[299])))
	XM = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[103])))
	XN = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[1])))
	XO = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[300])))
	dc = Fn1809(m, g1+703440, 2, XL, XM, XN, XO)
	a = m.M
	if dc == 0 {
		goto a9
	}
	XP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dc)+76)) = cw
	g2 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < g2 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = g2 + 1
	if g2 == 1073741823 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = g2
	if g2 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
bi:
	dS = Fn1816(m, dc)
	a = m.M
	if dS == 0 {
		g3 = 0
		h0 = 615
		h1 = g3
		h2 = dc
		h3 = k
		h4 = g3
		h5 = g3
		h6 = g3
		h7 = g
		h8 = g3
		h9 = l
		goto bG
	}
	zB = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < zB {
		goto eF
	}
	zC = zB + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = zC
	if zC != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
eF:
	XQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	XR = m.G11
	XS = m.G1
	zD = *(*int32)(unsafe.Add(a, uint32(XS)+uint32(_consts[301])))
	if XQ != XR {
		goto ia
	}
	XT = m.Env.PyDict_SetItem(m, g, zD, dS)
	a = m.M
	zE = XT
ib:
	zF = 0
	if zF <= zE {
		goto ic
	}
	CO = 615
	CP = dS
	CQ = zF
	goto et
ia:
	XU = m.Env.PyObject_SetItem(m, g, zD, dS)
	a = m.M
	zE = XU
	goto ib
ic:
	zG = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < zG {
		goto eG
	}
	zH = zG + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = zH
	if zH != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
eG:
	cx = m.Env.PyDict_New(m)
	a = m.M
	if cx == 0 {
		a5 = 621
		a6 = 0
		goto k
	}
	zI = m.G1
	XV = *(*int32)(unsafe.Add(a, uint32(zI)+uint32(_consts[106])))
	XW = *(*int32)(unsafe.Add(a, uint32(zI)+uint32(_consts[41])))
	XX = m.Env.PyDict_SetItem(m, cx, XV, XW)
	a = m.M
	if XX < 0 {
		goto ba
	}
	zJ = m.G1
	XY = *(*int32)(unsafe.Add(a, uint32(zJ)+uint32(_consts[101])))
	XZ = *(*int32)(unsafe.Add(a, uint32(zJ)+uint32(_consts[111])))
	X0 = m.Env.PyDict_SetItem(m, cx, XY, XZ)
	a = m.M
	if X0 < 0 {
		goto ba
	}
	g4 = m.G1
	X1 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[302])))
	X2 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[103])))
	X3 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[1])))
	X4 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[303])))
	dT = Fn1809(m, g4+703456, 1, X1, X2, X3, X4)
	a = m.M
	if dT == 0 {
		goto ba
	}
	X5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dT)+76)) = cx
	g5 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < g5 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = g5 + 1
	if g5 == 1073741823 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = g5
	if g5 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
bj:
	zK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zK
	X6 = m.G1
	X7 = *(*int32)(unsafe.Add(a, uint32(X6)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dT
	dU = Fn1810(m, X7, b+52, -2147483647, zK)
	a = m.M
	zL = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < zL {
		goto eH
	}
	zM = zL + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = zM
	if zM != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
eH:
	if dU == 0 {
		aC = 621
		aD = k
		aE = 0
		aF = g
		aG = l
		goto h
	}
	X8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	X9 = m.G11
	Ya = m.G1
	zN = *(*int32)(unsafe.Add(a, uint32(Ya)+uint32(_consts[304])))
	if X8 != X9 {
		goto id
	}
	Yb = m.Env.PyDict_SetItem(m, g, zN, dU)
	a = m.M
	zO = Yb
ie:
	if 0 <= zO {
		goto ig
	}
	aC = 621
	aD = k
	aE = dU
	aF = g
	aG = l
	goto h
id:
	Yc = m.Env.PyObject_SetItem(m, g, zN, dU)
	a = m.M
	zO = Yc
	goto ie
ig:
	zP = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < zP {
		goto eI
	}
	zQ = zP + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = zQ
	if zQ != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
eI:
	dd = m.Env.PyDict_New(m)
	a = m.M
	if dd == 0 {
		a5 = 625
		a6 = 0
		goto k
	}
	zR = m.G1
	Yd = *(*int32)(unsafe.Add(a, uint32(zR)+uint32(_consts[101])))
	Ye = *(*int32)(unsafe.Add(a, uint32(zR)+uint32(_consts[187])))
	Yf = m.Env.PyDict_SetItem(m, dd, Yd, Ye)
	a = m.M
	if Yf < 0 {
		goto eu
	}
	g6 = m.G1
	zS = 0
	Yg = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[305])))
	Yh = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[103])))
	Yi = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[1])))
	Yj = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[306])))
	cy = Fn1809(m, g6+703472, zS, Yg, Yh, Yi, Yj)
	a = m.M
	if cy == zS {
		goto eu
	}
	Yk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cy)+76)) = dd
	g7 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < g7 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = g7 + 1
	if g7 == 1073741823 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = g7
	if g7 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
bk:
	Yl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Ym = m.G11
	Yn = m.G1
	zT = *(*int32)(unsafe.Add(a, uint32(Yn)+uint32(_consts[190])))
	if Yl != Ym {
		goto ih
	}
	Yo = m.Env.PyDict_SetItem(m, g, zT, cy)
	a = m.M
	zU = Yo
ii:
	if 0 <= zU {
		goto ij
	}
	jF = 0
	n = b
	o = 625
	p = cy
	q = k
	r = jF
	s = jF
	t = jF
	u = g
	v = jF
	w = l
	goto b
ih:
	Yp = m.Env.PyObject_SetItem(m, g, zT, cy)
	a = m.M
	zU = Yp
	goto ii
ij:
	zV = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < zV {
		goto eJ
	}
	zW = zV + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = zW
	if zW != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
eJ:
	Yq = m.G1
	Yr = *(*int32)(unsafe.Add(a, uint32(Yq)+uint32(_consts[263])))
	dV = Fn1815(m, l, Yr, k, g)
	a = m.M
	if dV == 0 {
		a5 = jB
		a6 = 0
		goto k
	}
	Ys = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dV)
	a = m.M
	zX = m.G1
	Yt = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[1])))
	Yu = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[263])))
	Yv = m.Env.PyDict_SetItem(m, Yt, Yu, dV)
	a = m.M
	if !(0 <= Yv) {
		jG = 0
		n = b
		o = jB
		p = dV
		q = k
		r = jG
		s = jG
		t = jG
		u = g
		v = jG
		w = l
		goto b
	}
	zY = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < zY {
		goto eK
	}
	zZ = zY + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = zZ
	if zZ != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
eK:
	z0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < z0 {
		goto eL
	}
	z1 = z0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z1
	if z1 != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
eL:
	z2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z2 {
		goto eM
	}
	z3 = z2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = z3
	if z3 != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
eM:
	z4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < z4 {
		goto eN
	}
	z5 = z4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = z5
	if z5 != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
eN:
	ao = 1
	jH = m.G1
	Yw = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[4])))
	z6 = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[307])))
	Yx = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[103])))
	Yy = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[308])))
	A = Fn1814(m, 0, Yw, z6, z6, Yx, Yy)
	a = m.M
	if A == 0 {
		c = b
		d = ao
		e = 629
		goto a
	}
	Yz = *(*int32)(unsafe.Add(a, uint32(A)+4))
	YA = m.G11
	z7 = m.G1
	z8 = *(*int32)(unsafe.Add(a, uint32(z7)+uint32(_consts[309])))
	z9 = *(*int32)(unsafe.Add(a, uint32(z7)+uint32(_consts[184])))
	if Yz != YA {
		goto ik
	}
	YB = m.Env.PyDict_SetItem(m, A, z9, z8)
	a = m.M
	Aa = YB
il:
	lX = 0
	if lX <= Aa {
		goto im
	}
	e5 = 634
	e6 = A
	e7 = lX
I:
	CF = e5
	CG = 0
	CH = e6
	CI = e7
in:
	CJ = CF
	CK = CG
	CL = CH
	CM = 0
	CN = CI
	goto hJ
ik:
	YC = m.Env.PyObject_SetItem(m, A, z9, z8)
	a = m.M
	Aa = YC
	goto il
im:
	aS = m.Env.PyDict_New(m)
	a = m.M
	if aS == 0 {
		e5 = 639
		e6 = A
		e7 = lX
		goto I
	}
	Ab = 0
	jI = 639
	Ac = m.G1
	YD = *(*int32)(unsafe.Add(a, uint32(Ac)+uint32(_consts[310])))
	YE = *(*int32)(unsafe.Add(a, uint32(Ac)+uint32(_consts[100])))
	YF = m.Env.PyDict_SetItem(m, aS, YD, YE)
	a = m.M
	if YF < Ab {
		jW = jI
		jX = A
		jY = Ab
		jZ = aS
		goto S
	}
	Ad = 0
	Ae = m.G1
	YG = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[266])))
	YH = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[41])))
	YI = m.Env.PyDict_SetItem(m, aS, YG, YH)
	a = m.M
	if YI < Ad {
		jW = jI
		jX = A
		jY = Ad
		jZ = aS
		goto S
	}
	Af = 0
	Ag = m.G1
	YJ = *(*int32)(unsafe.Add(a, uint32(Ag)+uint32(_consts[101])))
	YK = *(*int32)(unsafe.Add(a, uint32(Ag)+uint32(_consts[117])))
	YL = m.Env.PyDict_SetItem(m, aS, YJ, YK)
	a = m.M
	if YL < Af {
		jW = jI
		jX = A
		jY = Af
		jZ = aS
		goto S
	}
	g8 = m.G1
	Ah = 0
	YM = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[311])))
	YN = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[103])))
	YO = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[1])))
	YP = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[312])))
	cz = Fn1809(m, g8+703488, Ah, YM, YN, YO, YP)
	a = m.M
	if cz == Ah {
		B = jI
		C = A
		D = aS
		goto c
	}
	YQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cz)+76)) = aS
	g9 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < g9 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = g9 + 1
	if g9 == 1073741823 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = g9
	if g9 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bl:
	YR = *(*int32)(unsafe.Add(a, uint32(A)+4))
	YS = m.G11
	YT = m.G1
	Ai = *(*int32)(unsafe.Add(a, uint32(YT)+uint32(_consts[219])))
	if YR != YS {
		goto io
	}
	YU = m.Env.PyDict_SetItem(m, A, Ai, cz)
	a = m.M
	Aj = YU
ip:
	Ak = 0
	if Ak <= Aj {
		goto iq
	}
	CF = 639
	CG = Ak
	CH = A
	CI = cz
	goto in
io:
	YV = m.Env.PyObject_SetItem(m, A, Ai, cz)
	a = m.M
	Aj = YV
	goto ip
iq:
	Al = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < Al {
		goto eO
	}
	Am = Al + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = Am
	if Am != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
eO:
	An = 643
	by = m.Env.PyDict_New(m)
	a = m.M
	if by == 0 {
		a3 = An
		a4 = A
		goto l
	}
	Ao = m.G1
	YW = *(*int32)(unsafe.Add(a, uint32(Ao)+uint32(_consts[313])))
	YX = *(*int32)(unsafe.Add(a, uint32(Ao)+uint32(_consts[41])))
	YY = m.Env.PyDict_SetItem(m, by, YW, YX)
	a = m.M
	if YY < 0 {
		goto aa
	}
	Ap = m.G1
	YZ = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[314])))
	Y0 = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[315])))
	Y1 = m.Env.PyDict_SetItem(m, by, YZ, Y0)
	a = m.M
	if Y1 < 0 {
		goto aa
	}
	Aq = m.G1
	Y2 = *(*int32)(unsafe.Add(a, uint32(Aq)+uint32(_consts[101])))
	Y3 = *(*int32)(unsafe.Add(a, uint32(Aq)+uint32(_consts[117])))
	Y4 = m.Env.PyDict_SetItem(m, by, Y2, Y3)
	a = m.M
	if Y4 < 0 {
		goto aa
	}
	ha = m.G1
	Ar = 0
	Y5 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[316])))
	Y6 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[103])))
	Y7 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[1])))
	Y8 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[317])))
	cA = Fn1809(m, ha+703504, Ar, Y5, Y6, Y7, Y8)
	a = m.M
	if cA == Ar {
		goto aa
	}
	Y9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cA)+76)) = by
	hb = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hb {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = hb + 1
	if hb == 1073741823 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = hb
	if hb != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bm:
	Za = *(*int32)(unsafe.Add(a, uint32(A)+4))
	Zb = m.G11
	Zc = m.G1
	As = *(*int32)(unsafe.Add(a, uint32(Zc)+uint32(_consts[318])))
	if Za != Zb {
		goto ir
	}
	Zd = m.Env.PyDict_SetItem(m, A, As, cA)
	a = m.M
	At = Zd
is:
	Au = 0
	if Au <= At {
		goto it
	}
	CC = 643
	CD = Au
	CE = cA
iu:
	l7 = 0
	hS = CC
	hT = A
	hU = l7
	hV = CD
	hW = l7
	hX = l7
	hY = CE
	goto E
l:
	e5 = a3
	e6 = a4
	e7 = 0
	goto I
aa:
	e5 = An
	e6 = A
	e7 = by
	goto I
ir:
	Ze = m.Env.PyObject_SetItem(m, A, As, cA)
	a = m.M
	At = Ze
	goto is
it:
	Av = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < Av {
		goto eP
	}
	Aw = Av + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = Aw
	if Aw != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
eP:
	Ax = m.G1
	Zf = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[4])))
	Zg = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[307])))
	Zh = m.G8
	dW = Fn1815(m, Zh, Zg, Zf, A)
	a = m.M
	if dW == 0 {
		e5 = 629
		e6 = A
		e7 = 0
		goto I
	}
	Zi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dW)
	a = m.M
	Ay = 0
	Az = m.G1
	Zj = *(*int32)(unsafe.Add(a, uint32(Az)+uint32(_consts[1])))
	Zk = *(*int32)(unsafe.Add(a, uint32(Az)+uint32(_consts[307])))
	Zl = m.Env.PyDict_SetItem(m, Zj, Zk, dW)
	a = m.M
	if !(Ay <= Zl) {
		CC = 629
		CD = Ay
		CE = dW
		goto iu
	}
	AA = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < AA {
		goto eQ
	}
	AB = AA + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = AB
	if AB != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
eQ:
	AC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < AC {
		goto eR
	}
	AD = AC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = AD
	if AD != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
eR:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		c = b
		d = ao
		e = 650
		goto a
	}
	de = 650
	AE = m.G1
	Zm = *(*int32)(unsafe.Add(a, uint32(AE)+uint32(_consts[319])))
	Zn = *(*int32)(unsafe.Add(a, uint32(AE)+uint32(_consts[320])))
	Zo = m.Env.PyDict_SetItem(m, E, Zm, Zn)
	a = m.M
	if Zo < 0 {
		a3 = de
		a4 = E
		goto l
	}
	AF = m.G1
	Zp = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[321])))
	Zq = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[322])))
	Zr = m.Env.PyDict_SetItem(m, E, Zp, Zq)
	a = m.M
	if Zr < 0 {
		a3 = de
		a4 = E
		goto l
	}
	AG = m.G1
	Zs = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[323])))
	Zt = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[324])))
	Zu = m.Env.PyDict_SetItem(m, E, Zs, Zt)
	a = m.M
	if Zu < 0 {
		a3 = de
		a4 = E
		goto l
	}
	AH = m.G1
	Zv = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[325])))
	Zw = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[326])))
	Zx = m.Env.PyDict_SetItem(m, E, Zv, Zw)
	a = m.M
	if Zx < 0 {
		a3 = de
		a4 = E
		goto l
	}
	AI = m.G1
	Zy = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[327])))
	Zz = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[328])))
	ZA = m.Env.PyDict_SetItem(m, E, Zy, Zz)
	a = m.M
	if ZA < 0 {
		a3 = de
		a4 = E
		goto l
	}
	AJ = m.G1
	ZB = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[329])))
	ZC = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[330])))
	ZD = m.Env.PyDict_SetItem(m, E, ZB, ZC)
	a = m.M
	if ZD < 0 {
		a3 = de
		a4 = E
		goto l
	}
	AK = m.G1
	ZE = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[331])))
	ZF = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[332])))
	ZG = m.Env.PyDict_SetItem(m, E, ZE, ZF)
	a = m.M
	if ZG < 0 {
		a3 = de
		a4 = E
		goto l
	}
	AL = m.G1
	ZH = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[333])))
	ZI = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[334])))
	ZJ = m.Env.PyDict_SetItem(m, E, ZH, ZI)
	a = m.M
	if ZJ < 0 {
		a3 = de
		a4 = E
		goto l
	}
	AM = 0
	AN = m.G1
	ZK = *(*int32)(unsafe.Add(a, uint32(AN)+uint32(_consts[1])))
	ZL = *(*int32)(unsafe.Add(a, uint32(AN)+uint32(_consts[335])))
	ZM = m.Env.PyDict_SetItem(m, ZK, ZL, E)
	a = m.M
	if !(AM <= ZM) {
		e5 = 649
		e6 = E
		e7 = AM
		goto I
	}
	AO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < AO {
		goto eS
	}
	AP = AO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = AP
	if AP != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
eS:
	bg = m.Env.PyDict_New(m)
	a = m.M
	if bg == 0 {
		c = b
		d = ao
		e = 661
		goto a
	}
	lY = 661
	AQ = m.G1
	ZN = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[336])))
	ZO = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[337])))
	ZP = m.Env.PyDict_SetItem(m, bg, ZN, ZO)
	a = m.M
	if ZP < 0 {
		a3 = lY
		a4 = bg
		goto l
	}
	AR = m.G1
	ZQ = *(*int32)(unsafe.Add(a, uint32(AR)+uint32(_consts[101])))
	ZR = *(*int32)(unsafe.Add(a, uint32(AR)+uint32(_consts[100])))
	ZS = m.Env.PyDict_SetItem(m, bg, ZQ, ZR)
	a = m.M
	if ZS < 0 {
		a3 = lY
		a4 = bg
		goto l
	}
	hc = m.G1
	AS = 0
	ZT = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[338])))
	ZU = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[103])))
	ZV = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[1])))
	ZW = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[339])))
	df = Fn1809(m, hc+703520, AS, ZT, ZU, ZV, ZW)
	a = m.M
	if df == AS {
		a3 = lY
		a4 = bg
		goto l
	}
	ZX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(df)+76)) = bg
	hd = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hd {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = hd + 1
	if hd == 1073741823 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = hd
	if hd != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bn:
	AT = 0
	AU = m.G1
	ZY = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[1])))
	ZZ = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[338])))
	Z0 = m.Env.PyDict_SetItem(m, ZY, ZZ, df)
	a = m.M
	if AT <= Z0 {
		goto iv
	}
	dX = 661
	dY = AT
	dZ = df
C:
	CB = 0
	DJ = dX
	DK = CB
	DL = dY
	DM = CB
	DN = dZ
	goto c4
iv:
	AV = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < AV {
		goto eT
	}
	AW = AV + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = AW
	if AW != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
eT:
	AX = 673
	Z1 = m.G1
	Z2 = *(*int32)(unsafe.Add(a, uint32(Z1)+uint32(_consts[53])))
	he = Fn1807(m, Z2)
	a = m.M
	if he == 0 {
		c = b
		d = ao
		e = AX
		goto a
	}
	AY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = AY
	Z3 = m.G1
	Z4 = *(*int32)(unsafe.Add(a, uint32(Z3)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z4
	e3 = Fn1810(m, he, b+52, -2147483647, AY)
	a = m.M
	AZ = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < AZ {
		goto eU
	}
	A0 = AZ + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = A0
	if A0 != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
eU:
	if e3 == 0 {
		c = b
		d = ao
		e = AX
		goto a
	}
	A1 = 0
	A2 = m.G1
	Z5 = *(*int32)(unsafe.Add(a, uint32(A2)+uint32(_consts[1])))
	Z6 = *(*int32)(unsafe.Add(a, uint32(A2)+uint32(_consts[340])))
	Z7 = m.Env.PyDict_SetItem(m, Z5, Z6, e3)
	a = m.M
	if !(A1 <= Z7) {
		dX = 673
		dY = A1
		dZ = e3
		goto C
	}
	A3 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < A3 {
		goto eV
	}
	A4 = A3 + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = A4
	if A4 != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
eV:
	bh = m.Env.PyDict_New(m)
	a = m.M
	if bh == 0 {
		c = b
		d = ao
		e = 676
		goto a
	}
	A5 = 0
	lZ = 676
	A6 = m.G1
	Z8 = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[158])))
	Z9 = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[340])))
	aaa = m.Env.PyDict_SetItem(m, bh, Z8, Z9)
	a = m.M
	if aaa < A5 {
		bE = lZ
		bF = A5
		bG = bh
		goto p
	}
	A7 = 0
	A8 = m.G1
	aab = *(*int32)(unsafe.Add(a, uint32(A8)+uint32(_consts[101])))
	aac = *(*int32)(unsafe.Add(a, uint32(A8)+uint32(_consts[340])))
	aad = m.Env.PyDict_SetItem(m, bh, aab, aac)
	a = m.M
	if aad < A7 {
		bE = lZ
		bF = A7
		bG = bh
		goto p
	}
	l1 = 0
	hf = m.G1
	aae = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[341])))
	aaf = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[103])))
	aag = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[1])))
	aah = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[342])))
	dg = Fn1809(m, hf+703536, l1, aae, aaf, aag, aah)
	a = m.M
	if dg == l1 {
		B = lZ
		C = l1
		D = bh
		goto c
	}
	aai = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dg)+76)) = bh
	hg = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hg {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = hg + 1
	if hg == 1073741823 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = hg
	if hg != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bo:
	A9 = 0
	Ba = m.G1
	aaj = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[1])))
	aak = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[341])))
	aal = m.Env.PyDict_SetItem(m, aaj, aak, dg)
	a = m.M
	if A9 <= aal {
		goto iw
	}
	hz = 676
	hA = A9
	hB = dg
ab:
	CA = 0
	Du = hz
	Dv = CA
	Dw = hA
	Dx = hB
	Dy = CA
	goto f6
p:
	jL = 0
	mf = bE
	mg = jL
	mh = jL
	mi = jL
	mj = bF
	mk = jL
	ml = bG
	goto dF
iw:
	Bb = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < Bb {
		goto eW
	}
	Bc = Bb + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = Bc
	if Bc != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
eW:
	cB = m.Env.PyDict_New(m)
	a = m.M
	if cB == 0 {
		c = b
		d = ao
		e = 697
		goto a
	}
	Bd = m.G1
	aam = *(*int32)(unsafe.Add(a, uint32(Bd)+uint32(_consts[310])))
	aan = *(*int32)(unsafe.Add(a, uint32(Bd)+uint32(_consts[100])))
	aao = m.Env.PyDict_SetItem(m, cB, aam, aan)
	a = m.M
	if aao < 0 {
		goto bp
	}
	Be = m.G1
	aap = *(*int32)(unsafe.Add(a, uint32(Be)+uint32(_consts[101])))
	aaq = *(*int32)(unsafe.Add(a, uint32(Be)+uint32(_consts[111])))
	aar = m.Env.PyDict_SetItem(m, cB, aap, aaq)
	a = m.M
	if aar < 0 {
		goto bp
	}
	hh = m.G1
	Bf = 0
	aas = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[343])))
	aat = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[103])))
	aau = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[1])))
	aav = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[344])))
	dh = Fn1809(m, hh+703552, Bf, aas, aat, aau, aav)
	a = m.M
	if dh == Bf {
		goto bp
	}
	aaw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dh)+76)) = cB
	hi = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < hi {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = hi + 1
	if hi == 1073741823 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = hi
	if hi != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
bq:
	Bg = 0
	Bh = m.G1
	aax = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[1])))
	aay = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[343])))
	aaz = m.Env.PyDict_SetItem(m, aax, aay, dh)
	a = m.M
	if Bg <= aaz {
		goto ix
	}
	dX = 697
	dY = Bg
	dZ = dh
	goto C
bp:
	hy = 0
	ap = b
	aq = 697
	ar = hy
	as = hy
	at = hy
	au = hy
	av = cB
	aw = hy
	goto j
ix:
	Bi = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < Bi {
		goto eX
	}
	Bj = Bi + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = Bj
	if Bj != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
eX:
	Bk = 0
	z = m.Env.PySet_New(m, Bk)
	a = m.M
	if z == 0 {
		c = b
		d = ao
		e = 704
		goto a
	}
	bz = 704
	aaA = m.G1
	aaB = *(*int32)(unsafe.Add(a, uint32(aaA)+uint32(_consts[186])))
	aaC = m.Env.PySet_Add(m, z, aaB)
	a = m.M
	if aaC < 0 {
		bE = bz
		bF = Bk
		bG = z
		goto p
	}
	Bl = 0
	aaD = m.G1
	aaE = *(*int32)(unsafe.Add(a, uint32(aaD)+uint32(_consts[345])))
	aaF = m.Env.PySet_Add(m, z, aaE)
	a = m.M
	if aaF < Bl {
		bE = bz
		bF = Bl
		bG = z
		goto p
	}
	Bm = 0
	aaG = m.G1
	aaH = *(*int32)(unsafe.Add(a, uint32(aaG)+uint32(_consts[346])))
	aaI = m.Env.PySet_Add(m, z, aaH)
	a = m.M
	if aaI < Bm {
		bE = bz
		bF = Bm
		bG = z
		goto p
	}
	Bn = 0
	aaJ = m.G1
	aaK = *(*int32)(unsafe.Add(a, uint32(aaJ)+uint32(_consts[347])))
	aaL = m.Env.PySet_Add(m, z, aaK)
	a = m.M
	if aaL < Bn {
		bE = bz
		bF = Bn
		bG = z
		goto p
	}
	Bo = 0
	aaM = m.G1
	aaN = *(*int32)(unsafe.Add(a, uint32(aaM)+uint32(_consts[348])))
	aaO = m.Env.PySet_Add(m, z, aaN)
	a = m.M
	if aaO < Bo {
		bE = bz
		bF = Bo
		bG = z
		goto p
	}
	Bp = 0
	aaP = m.G1
	aaQ = *(*int32)(unsafe.Add(a, uint32(aaP)+uint32(_consts[349])))
	aaR = m.Env.PySet_Add(m, z, aaQ)
	a = m.M
	if aaR < Bp {
		bE = bz
		bF = Bp
		bG = z
		goto p
	}
	Bq = 0
	aaS = m.G1
	aaT = *(*int32)(unsafe.Add(a, uint32(aaS)+uint32(_consts[350])))
	aaU = m.Env.PySet_Add(m, z, aaT)
	a = m.M
	if aaU < Bq {
		bE = bz
		bF = Bq
		bG = z
		goto p
	}
	Br = 0
	aaV = m.G1
	aaW = *(*int32)(unsafe.Add(a, uint32(aaV)+uint32(_consts[351])))
	aaX = m.Env.PySet_Add(m, z, aaW)
	a = m.M
	if aaX < Br {
		bE = bz
		bF = Br
		bG = z
		goto p
	}
	Bs = 0
	aaY = m.G1
	aaZ = *(*int32)(unsafe.Add(a, uint32(aaY)+uint32(_consts[352])))
	aa0 = m.Env.PySet_Add(m, z, aaZ)
	a = m.M
	if aa0 < Bs {
		B = bz
		C = Bs
		D = z
		goto c
	}
	Bt = 0
	aa1 = m.G1
	aa2 = *(*int32)(unsafe.Add(a, uint32(aa1)+uint32(_consts[353])))
	aa3 = m.Env.PySet_Add(m, z, aa2)
	a = m.M
	if aa3 < Bt {
		B = bz
		C = Bt
		D = z
		goto c
	}
	Bu = 0
	Bv = m.G1
	aa4 = *(*int32)(unsafe.Add(a, uint32(Bv)+uint32(_consts[1])))
	aa5 = *(*int32)(unsafe.Add(a, uint32(Bv)+uint32(_consts[354])))
	aa6 = m.Env.PyDict_SetItem(m, aa4, aa5, z)
	a = m.M
	if !(Bu <= aa6) {
		dX = 703
		dY = Bu
		dZ = z
		goto C
	}
	Bw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Bw {
		goto eY
	}
	Bx = Bw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = Bx
	if Bx != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
eY:
	bi = m.Env.PyDict_New(m)
	a = m.M
	if bi == 0 {
		c = b
		d = ao
		e = 717
		goto a
	}
	By = 0
	l2 = 717
	Bz = m.G1
	aa7 = *(*int32)(unsafe.Add(a, uint32(Bz)+uint32(_consts[310])))
	aa8 = *(*int32)(unsafe.Add(a, uint32(Bz)+uint32(_consts[100])))
	aa9 = m.Env.PyDict_SetItem(m, bi, aa7, aa8)
	a = m.M
	if aa9 < By {
		B = l2
		C = By
		D = bi
		goto c
	}
	BA = 0
	BB = m.G1
	aba = *(*int32)(unsafe.Add(a, uint32(BB)+uint32(_consts[101])))
	abb = *(*int32)(unsafe.Add(a, uint32(BB)+uint32(_consts[111])))
	abc = m.Env.PyDict_SetItem(m, bi, aba, abb)
	a = m.M
	if abc < BA {
		B = l2
		C = BA
		D = bi
		goto c
	}
	l3 = 0
	hj = m.G1
	abd = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[355])))
	abe = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[103])))
	abf = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[1])))
	abg = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[356])))
	di = Fn1809(m, hj+703568, l3, abd, abe, abf, abg)
	a = m.M
	if di == l3 {
		B = l2
		C = l3
		D = bi
		goto c
	}
	abh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(di)+76)) = bi
	hk = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hk {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = hk + 1
	if hk == 1073741823 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = hk
	if hk != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
br:
	BC = 0
	BD = m.G1
	abi = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[1])))
	abj = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[355])))
	abk = m.Env.PyDict_SetItem(m, abi, abj, di)
	a = m.M
	if !(BC <= abk) {
		hz = 717
		hA = BC
		hB = di
		goto ab
	}
	BE = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < BE {
		goto eZ
	}
	BF = BE + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = BF
	if BF != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
eZ:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	BG = 0
	abl = m.G1
	abm = *(*int32)(unsafe.Add(a, uint32(abl)+uint32(_consts[357])))
	e4 = Fn1810(m, abm, b+52, -2147483648, BG)
	a = m.M
	if e4 == 0 {
		c = b
		d = ao
		e = 721
		goto a
	}
	BH = m.G1
	abn = *(*int32)(unsafe.Add(a, uint32(BH)+uint32(_consts[1])))
	abo = *(*int32)(unsafe.Add(a, uint32(BH)+uint32(_consts[358])))
	abp = m.Env.PyDict_SetItem(m, abn, abo, e4)
	a = m.M
	if !(0 <= abp) {
		hz = 721
		hA = BG
		hB = e4
		goto ab
	}
	BI = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < BI {
		goto e0
	}
	BJ = BI + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = BJ
	if BJ != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
e0:
	bA = m.Env.PyDict_New(m)
	a = m.M
	if bA == 0 {
		c = b
		d = ao
		e = 724
		goto a
	}
	BK = m.G1
	abq = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[359])))
	abr = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[360])))
	abs = m.Env.PyDict_SetItem(m, bA, abq, abr)
	a = m.M
	if abs < 0 {
		goto ac
	}
	BL = m.G1
	abt = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[361])))
	abu = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[360])))
	abv = m.Env.PyDict_SetItem(m, bA, abt, abu)
	a = m.M
	if abv < 0 {
		goto ac
	}
	BM = m.G1
	abw = *(*int32)(unsafe.Add(a, uint32(BM)+uint32(_consts[101])))
	abx = *(*int32)(unsafe.Add(a, uint32(BM)+uint32(_consts[111])))
	aby = m.Env.PyDict_SetItem(m, bA, abw, abx)
	a = m.M
	if aby < 0 {
		goto ac
	}
	hl = m.G1
	BN = 0
	abz = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[362])))
	abA = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[103])))
	abB = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[1])))
	abC = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[363])))
	dj = Fn1809(m, hl+703584, BN, abz, abA, abB, abC)
	a = m.M
	if dj == BN {
		goto ac
	}
	abD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dj)+76)) = bA
	hm = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hm {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = hm + 1
	if hm == 1073741823 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = hm
	if hm != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bs:
	BO = 0
	BP = m.G1
	abE = *(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[1])))
	abF = *(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[362])))
	abG = m.Env.PyDict_SetItem(m, abE, abF, dj)
	a = m.M
	if BO <= abG {
		goto iy
	}
	dX = 724
	dY = BO
	dZ = dj
	goto C
ac:
	hx = 0
	ap = b
	aq = 724
	ar = hx
	as = hx
	at = hx
	au = hx
	av = bA
	aw = hx
	goto j
iy:
	BQ = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < BQ {
		goto e1
	}
	BR = BQ + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = BR
	if BR != 0 {
		goto e1
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
e1:
	aT = m.Env.PyDict_New(m)
	a = m.M
	if aT == 0 {
		c = b
		d = ao
		e = 740
		goto a
	}
	BS = 0
	jJ = 740
	BT = m.G1
	abH = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[158])))
	abI = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[49])))
	abJ = m.Env.PyDict_SetItem(m, aT, abH, abI)
	a = m.M
	if abJ < BS {
		B = jJ
		C = BS
		D = aT
		goto c
	}
	BU = 0
	BV = m.G1
	abK = *(*int32)(unsafe.Add(a, uint32(BV)+uint32(_consts[364])))
	abL = *(*int32)(unsafe.Add(a, uint32(BV)+uint32(_consts[100])))
	abM = m.Env.PyDict_SetItem(m, aT, abK, abL)
	a = m.M
	if abM < BU {
		B = jJ
		C = BU
		D = aT
		goto c
	}
	BW = 0
	BX = m.G1
	abN = *(*int32)(unsafe.Add(a, uint32(BX)+uint32(_consts[101])))
	abO = *(*int32)(unsafe.Add(a, uint32(BX)+uint32(_consts[49])))
	abP = m.Env.PyDict_SetItem(m, aT, abN, abO)
	a = m.M
	if abP < BW {
		B = jJ
		C = BW
		D = aT
		goto c
	}
	l4 = 0
	hn = m.G1
	abQ = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[365])))
	abR = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[103])))
	abS = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[1])))
	abT = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[366])))
	dk = Fn1809(m, hn+703600, l4, abQ, abR, abS, abT)
	a = m.M
	if dk == l4 {
		B = jJ
		C = l4
		D = aT
		goto c
	}
	abU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dk)+76)) = aT
	ho = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ho {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ho + 1
	if ho == 1073741823 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ho
	if ho != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bt:
	BY = 0
	BZ = m.G1
	abV = *(*int32)(unsafe.Add(a, uint32(BZ)+uint32(_consts[1])))
	abW = *(*int32)(unsafe.Add(a, uint32(BZ)+uint32(_consts[365])))
	abX = m.Env.PyDict_SetItem(m, abV, abW, dk)
	a = m.M
	if !(BY <= abX) {
		hz = 740
		hA = BY
		hB = dk
		goto ab
	}
	B0 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < B0 {
		goto e2
	}
	B1 = B0 + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = B1
	if B1 != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
e2:
	bB = m.Env.PyDict_New(m)
	a = m.M
	if bB == 0 {
		c = b
		d = ao
		e = 750
		goto a
	}
	B2 = m.G1
	abY = *(*int32)(unsafe.Add(a, uint32(B2)+uint32(_consts[367])))
	abZ = *(*int32)(unsafe.Add(a, uint32(B2)+uint32(_consts[368])))
	ab0 = m.Env.PyDict_SetItem(m, bB, abY, abZ)
	a = m.M
	if ab0 < 0 {
		goto ad
	}
	B3 = m.G1
	ab1 = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[369])))
	ab2 = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[100])))
	ab3 = m.Env.PyDict_SetItem(m, bB, ab1, ab2)
	a = m.M
	if ab3 < 0 {
		goto ad
	}
	B4 = m.G1
	ab4 = *(*int32)(unsafe.Add(a, uint32(B4)+uint32(_consts[101])))
	ab5 = *(*int32)(unsafe.Add(a, uint32(B4)+uint32(_consts[100])))
	ab6 = m.Env.PyDict_SetItem(m, bB, ab4, ab5)
	a = m.M
	if ab6 < 0 {
		goto ad
	}
	hp = m.G1
	B5 = 0
	ab7 = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[370])))
	ab8 = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[103])))
	ab9 = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[1])))
	aca = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[371])))
	dl = Fn1809(m, hp+703616, B5, ab7, ab8, ab9, aca)
	a = m.M
	if dl == B5 {
		goto ad
	}
	acb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dl)+76)) = bB
	hq = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hq {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = hq + 1
	if hq == 1073741823 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = hq
	if hq != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bu:
	B6 = 0
	B7 = m.G1
	acc = *(*int32)(unsafe.Add(a, uint32(B7)+uint32(_consts[1])))
	acd = *(*int32)(unsafe.Add(a, uint32(B7)+uint32(_consts[370])))
	ace = m.Env.PyDict_SetItem(m, acc, acd, dl)
	a = m.M
	if B6 <= ace {
		goto iz
	}
	dX = 750
	dY = B6
	dZ = dl
	goto C
ad:
	hw = 0
	ap = b
	aq = 750
	ar = hw
	as = hw
	at = hw
	au = hw
	av = bB
	aw = hw
	goto j
iz:
	B8 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < B8 {
		goto e3
	}
	B9 = B8 + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = B9
	if B9 != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
e3:
	aU = m.Env.PyDict_New(m)
	a = m.M
	if aU == 0 {
		c = b
		d = ao
		e = 760
		goto a
	}
	Ca = 0
	jK = 760
	Cb = m.G1
	acf = *(*int32)(unsafe.Add(a, uint32(Cb)+uint32(_consts[372])))
	acg = *(*int32)(unsafe.Add(a, uint32(Cb)+uint32(_consts[41])))
	ach = m.Env.PyDict_SetItem(m, aU, acf, acg)
	a = m.M
	if ach < Ca {
		B = jK
		C = Ca
		D = aU
		goto c
	}
	Cc = 0
	Cd = m.G1
	aci = *(*int32)(unsafe.Add(a, uint32(Cd)+uint32(_consts[369])))
	acj = *(*int32)(unsafe.Add(a, uint32(Cd)+uint32(_consts[100])))
	ack = m.Env.PyDict_SetItem(m, aU, aci, acj)
	a = m.M
	if ack < Cc {
		B = jK
		C = Cc
		D = aU
		goto c
	}
	Ce = 0
	Cf = m.G1
	acl = *(*int32)(unsafe.Add(a, uint32(Cf)+uint32(_consts[101])))
	acm = *(*int32)(unsafe.Add(a, uint32(Cf)+uint32(_consts[373])))
	acn = m.Env.PyDict_SetItem(m, aU, acl, acm)
	a = m.M
	if acn < Ce {
		B = jK
		C = Ce
		D = aU
		goto c
	}
	l5 = 0
	hr = m.G1
	aco = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[374])))
	acp = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[103])))
	acq = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[1])))
	acr = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[375])))
	dm = Fn1809(m, hr+703632, l5, aco, acp, acq, acr)
	a = m.M
	if dm == l5 {
		B = jK
		C = l5
		D = aU
		goto c
	}
	acs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dm)+76)) = aU
	hs = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hs {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = hs + 1
	if hs == 1073741823 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = hs
	if hs != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bv:
	Cg = 0
	Ch = m.G1
	act = *(*int32)(unsafe.Add(a, uint32(Ch)+uint32(_consts[1])))
	acu = *(*int32)(unsafe.Add(a, uint32(Ch)+uint32(_consts[374])))
	acv = m.Env.PyDict_SetItem(m, act, acu, dm)
	a = m.M
	if !(Cg <= acv) {
		hz = 760
		hA = Cg
		hB = dm
		goto ab
	}
	Ci = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < Ci {
		goto e4
	}
	Cj = Ci + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = Cj
	if Cj != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
e4:
	bC = m.Env.PyDict_New(m)
	a = m.M
	if bC == 0 {
		c = b
		d = ao
		e = 801
		goto a
	}
	Ck = m.G1
	acw = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[376])))
	acx = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[315])))
	acy = m.Env.PyDict_SetItem(m, bC, acw, acx)
	a = m.M
	if acy < 0 {
		goto ae
	}
	Cl = m.G1
	acz = *(*int32)(unsafe.Add(a, uint32(Cl)+uint32(_consts[369])))
	acA = *(*int32)(unsafe.Add(a, uint32(Cl)+uint32(_consts[100])))
	acB = m.Env.PyDict_SetItem(m, bC, acz, acA)
	a = m.M
	if acB < 0 {
		goto ae
	}
	Cm = m.G1
	acC = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[101])))
	acD = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[377])))
	acE = m.Env.PyDict_SetItem(m, bC, acC, acD)
	a = m.M
	if acE < 0 {
		goto ae
	}
	ht = m.G1
	Cn = 0
	acF = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[378])))
	acG = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[103])))
	acH = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[1])))
	acI = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[379])))
	dn = Fn1809(m, ht+703648, Cn, acF, acG, acH, acI)
	a = m.M
	if dn == Cn {
		goto ae
	}
	acJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dn)+76)) = bC
	hu = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hu {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = hu + 1
	if hu == 1073741823 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = hu
	if hu != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bw:
	Co = 0
	Cp = m.G1
	acK = *(*int32)(unsafe.Add(a, uint32(Cp)+uint32(_consts[1])))
	acL = *(*int32)(unsafe.Add(a, uint32(Cp)+uint32(_consts[378])))
	acM = m.Env.PyDict_SetItem(m, acK, acL, dn)
	a = m.M
	if Co <= acM {
		goto iA
	}
	dX = 801
	dY = Co
	dZ = dn
	goto C
ae:
	hv = 0
	ap = b
	aq = 801
	ar = hv
	as = hv
	at = hv
	au = hv
	av = bC
	aw = hv
	goto j
iA:
	Cq = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < Cq {
		goto e5
	}
	Cr = Cq + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = Cr
	if Cr != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
e5:
	bD = m.Env.PyDict_New(m)
	a = m.M
	if bD == 0 {
		goto d
	}
	Cs = 0
	l6 = 1
	Ct = m.G1
	acN = *(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[380])))
	acO = *(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[381])))
	acP = m.Env.PyDict_SetItem(m, bD, acN, acO)
	a = m.M
	if acP < Cs {
		B = l6
		C = Cs
		D = bD
		goto c
	}
	Cu = 0
	Cv = m.G1
	acQ = *(*int32)(unsafe.Add(a, uint32(Cv)+uint32(_consts[382])))
	acR = *(*int32)(unsafe.Add(a, uint32(Cv)+uint32(_consts[383])))
	acS = m.Env.PyDict_SetItem(m, bD, acQ, acR)
	a = m.M
	if acS < Cu {
		B = l6
		C = Cu
		D = bD
		goto c
	}
	Cw = 0
	Cx = m.G1
	acT = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[1])))
	acU = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[384])))
	acV = m.Env.PyDict_SetItem(m, acT, acU, bD)
	a = m.M
	if acV < Cw {
		B = l6
		C = Cw
		D = bD
		goto c
	}
	Cy = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < Cy {
		cL = b
		goto s
	}
	Cz = Cy + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = Cz
	if Cz != 0 {
		cL = b
		goto s
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	cL = b
	goto s
fa:
	ac3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac3 != 0 {
		cL = c
		goto s
	}
	ac4 = m.G1
	ac5 = m.G3
	ac6 = *(*int32)(unsafe.Add(a, uint32(ac5)))
	m.Env.PyErr_SetString(m, ac6, ac4+17112)
	a = m.M
	cL = c
	goto s
fc:
	Fa = 0
	goto fd
}
func Fn3587(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn3588(m)
	return a
}
func Fn4559(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, tb, b, hg, dc, hh, tc, hi, hj, cp, td, te, hk, hl, hm, hn int32
	var ho, hp, c, hq, tf, bu, tg, th, ti, tj, bv, hr, dd, hs, ht, cq int32
	var bw, cr, tk, eW, aR, tl, hu, eX, hv, eY, hw, tm, bx, hx, hy, tn int32
	var eZ, to, cs, hz, hA, tp, tq, tr, e0, aS, ts, hB, tt, hC, tu, tv int32
	var I, hD, hE, tw, tx, by, bz, hF, hG, e1, e2, hH, hI, al, aT, de int32
	var df, hJ, d, hK, hL, hM, hN, hO, hP, dg, hQ, hR, hS, dh, hT, hU int32
	var hV, hW, ct, ty, e3, aU, tz, hX, e4, di, hY, hZ, h0, dj, h1, h2 int32
	var h3, dk, h4, h5, e5, h6, tA, dl, aV, am, tB, h7, tC, tD, tE, tF int32
	var tG, e6, h8, e7, h9, tH, ia, e8, ib, tI, tJ, e9, ic, D, id, fa int32
	var ie, tK, J, ig, tL, fb, tM, cu, ih, ii, tN, tO, tP, ij, aa, tQ int32
	var ik, tR, il, tS, tT, aW, im, in, tU, tV, bA, cv, io, ip, fc, fd int32
	var iq, ir, an, aX, dm, dn, is, cw, it, iu, iv, iw, ix, iy, tW, iz int32
	var iA, tX, iB, tY, fe, iC, iD, ff, iE, iF, iG, fg, iH, iI, iJ, iK int32
	var do, tZ, iL, dp, dq, iM, iN, iO, iP, t0, iQ, t1, iR, iS, iT, fh int32
	var iU, t2, bB, iV, iW, t3, fi, t4, cx, iX, iY, t5, t6, t7, fj, ao int32
	var t8, t9, bC, bD, iZ, i0, fk, fl, i1, i2, aY, ap, dr, ds, i3, K int32
	var i4, i5, i6, i7, i8, i9, ua, ub, uc, ud, ja, jb, jc, jd, je, cy int32
	var ue, uf, ug, uh, bE, jf, fm, jg, jh, L, dt, ji, jj, jk, du, jl int32
	var jm, fn, dv, jn, jo, jp, dw, jq, jr, js, dx, jt, ju, jv, jw, ui int32
	var aZ, aq, uj, jx, uk, dy, jy, jz, jA, dz, jB, jC, jD, jE, jF, jG int32
	var cz, ul, um, un, uo, e, up, uq, ur, us, fo, jH, fp, jI, ut, jJ int32
	var fq, jK, uu, uv, fr, jL, ab, jM, fs, jN, uw, ac, jO, ux, ft, uy int32
	var cA, jP, jQ, uz, uA, uB, jR, fu, fv, jS, uC, fw, uD, cB, jT, jU int32
	var uE, uF, uG, jV, fx, a0, uH, jW, uI, jX, uJ, uK, N, dA, cC, jY int32
	var jZ, j0, uL, fy, uM, cD, j1, j2, uN, uO, uP, j3, fz, a1, uQ, j4 int32
	var uR, j5, uS, uT, a2, j6, j7, uU, uV, dB, dC, j8, j9, ka, kb, bF int32
	var cE, kc, kd, uW, uX, ar, ke, kf, kg, kh, ki, kj, kk, kl, km, kn int32
	var f, ko, uY, uZ, kp, kq, kr, fA, ks, u0, kt, dD, fB, cF, bG, bH int32
	var a3, a4, a5, a6, as, u1, u2, ku, u3, fC, kv, fD, kw, kx, fE, dE int32
	var fF, ky, u4, u5, u6, kz, kA, kB, at, u7, u8, au, u9, va, kC, vb int32
	var kD, vc, vd, O, kE, kF, ve, vf, bI, bJ, kG, kH, fG, fH, kI, kJ int32
	var cG, a7, dF, dG, kK, cH, kL, kM, fI, kN, kO, dH, vg, vh, vi, fJ int32
	var a8, vj, vk, vl, vm, vn, vo, vp, vq, dI, kP, kQ, kR, vr, vs, vt int32
	var kS, P, kT, fK, fL, kU, vu, H, vv, vw, av, vx, kV, vy, kW, vz int32
	var vA, bK, kX, kY, vB, vC, bL, bM, kZ, k0, fM, fN, k1, k2, a9, dJ int32
	var cI, dK, k3, cJ, k4, k5, k6, k7, k8, vD, vE, k9, la, lb, lc, ld int32
	var le, lf, dL, Q, lg, lh, vF, vG, vH, vI, vJ, vK, bN, li, vL, vM int32
	var vN, lj, lk, ll, lm, vO, fO, vP, vQ, vR, vS, ln, lo, lp, lq, j int32
	var lr, ls, vT, vU, lt, lu, fP, lv, vV, fQ, fR, lw, vW, lx, fS, ly int32
	var lz, cK, vX, vY, vZ, v0, lA, lB, lC, v1, v2, v3, fT, lD, fU, lE int32
	var fV, lF, lG, lH, v4, A, dM, lI, lJ, lK, v5, dN, fW, v6, lL, v7 int32
	var lM, v8, v9, wa, lN, lO, v, lP, lQ, lR, g, lS, lT, lU, h, lV int32
	var lW, lX, wb, wc, lY, lZ, l3, fX, l4, wd, l5, fY, dO, y, i, B int32
	var aw, we, wf, l6, wg, fZ, l7, f0, l8, f1, l9, dP, f2, ma, wh, wi int32
	var wj, mb, mc, md, wk, wl, me, mf, mg, f3, mh, wm, mi, f4, dQ, R int32
	var C, S, ax, wn, wo, mj, wp, f5, mk, f6, ml, f7, mm, dR, f8, mn int32
	var wq, wr, ws, mo, mp, T, cL, mq, mr, ms, mt, wt, f9, wu, cM, mu int32
	var mv, wv, ww, wx, ga, ba, wy, mw, wz, mx, wA, wB, E, my, mz, mA int32
	var mB, wC, wD, ad, mC, gb, mD, mE, mF, mG, mH, ay, wE, gc, bb, wF int32
	var mI, gd, mJ, ge, mK, wG, bO, mL, mM, wH, gf, wI, cN, mN, mO, wJ int32
	var wK, wL, gg, bc, wM, mP, wN, mQ, wO, wP, U, mR, mS, mT, wQ, wR int32
	var bP, bQ, mU, mV, gh, gi, mW, mX, az, bd, dS, dT, mY, cO, mZ, m0 int32
	var m1, m2, m3, m4, m5, m6, dU, m7, m8, m9, dV, na, nb, nc, nd, ne int32
	var nf, dW, ng, nh, dX, ni, nj, nk, dY, nl, nm, nn, dZ, no, np, nq int32
	var nr, wS, gj, be, aA, wT, ns, wU, wV, wW, wX, wY, gk, nt, gl, nu int32
	var wZ, nv, gm, nw, w0, w1, gn, nx, gp, ny, nz, gq, nA, nB, nC, d0 int32
	var nD, nE, nF, d1, w2, nG, d2, d3, nH, nI, nJ, nK, nL, nM, w3, nN int32
	var aB, V, w4, nO, w5, w6, w7, w8, w9, nP, gr, nQ, gs, gt, nR, nS int32
	var gu, nT, xa, cP, nU, xb, gv, nV, W, nW, gw, nX, xc, X, xd, xe int32
	var aC, xf, nY, xg, nZ, xh, xi, bR, n0, n1, xj, xk, gx, gy, n2, n3 int32
	var n4, n5, cQ, n6, gz, n7, cR, n8, n9, oa, ob, oc, od, oe, d4, aD int32
	var xl, of, og, xm, xn, xo, xp, xq, xr, bS, d5, xs, xt, xu, oh, oi int32
	var oj, ok, xv, gA, xw, xx, xy, xz, w, aE, ol, om, on, oo, xA, gB int32
	var xB, cS, op, oq, xC, xD, xE, gC, bf, xF, or, xG, os, xH, xI, F int32
	var ot, ou, ov, ow, xJ, xK, z, ox, gD, oy, oz, oA, oB, oC, aF, xL int32
	var gE, bg, xM, oD, gF, oE, gG, oF, xN, bT, oG, oH, xO, gH, xP, cT int32
	var oI, oJ, xQ, xR, xS, gI, bh, xT, oK, xU, oL, xV, xW, Y, oM, oN int32
	var oO, xX, xY, bU, bV, oP, oQ, gJ, gK, oR, oS, aG, bi, d6, d7, oT int32
	var xZ, oU, oV, oW, oX, oY, d8, oZ, o0, o1, d9, o2, o3, o4, ea, o5 int32
	var o6, o7, o8, o9, eb, pa, pb, pc, ec, pd, pe, gL, ed, pf, pg, ph int32
	var pi, x0, cU, bj, aH, x1, pj, x2, x3, x4, x5, x6, gM, pk, gN, pl int32
	var x7, pm, gO, pn, x8, x9, gP, po, gQ, pp, pq, gR, pr, ps, pt, ee int32
	var pu, pv, pw, ef, ya, px, eg, eh, py, pz, pA, pB, pC, pD, yb, pE int32
	var bk, aI, yc, pF, yd, ye, yf, yg, yh, gS, pG, gT, pH, yi, pI, gU int32
	var pJ, yj, yk, gV, pK, G, pL, gW, pM, yl, Z, pN, ym, gX, yn, cV int32
	var pO, pP, yo, yp, yq, pQ, ae, yr, pR, ys, pS, yt, yu, bW, pT, pU int32
	var yv, yw, gY, gZ, pV, pW, pX, pY, bX, cW, pZ, p0, p1, cX, p2, p3 int32
	var p4, p5, p6, p7, p8, p9, qa, qb, qc, ei, qd, qe, qf, qg, qh, ej int32
	var qi, qj, qk, ek, yx, ql, el, em, qm, qn, qo, qp, qq, qr, g0, g1 int32
	var en, aJ, yy, qs, qt, yz, yA, yB, yC, yD, yE, bY, af, qu, eo, yF int32
	var ep, eq, qv, qw, qx, qy, qz, qA, bZ, b0, b1, g2, g3, qB, qC, yG int32
	var yH, yI, yJ, yK, ag, er, bl, bm, cY, aK, yL, qD, yM, qE, yN, yO int32
	var ah, qF, qG, yP, qH, yQ, qI, yR, yS, bn, qJ, qK, yT, yU, b2, cZ int32
	var qL, qM, g4, g5, qN, qO, aL, bo, es, et, qP, c0, qQ, qR, qS, qT int32
	var qU, qV, yV, qW, qX, yW, qY, yX, g6, qZ, q0, g7, q1, q2, g8, q3 int32
	var q4, q5, q6, q7, eu, yY, q8, ev, ew, q9, ra, rb, rc, rd, yZ, re int32
	var y0, rf, y1, y2, ex, b3, g9, b4, b5, c1, bp, rg, rh, ri, rj, rk int32
	var ey, rl, rm, rn, ez, ro, rp, rq, ai, y3, rr, y4, rs, rt, ru, ha int32
	var rv, c2, rw, hb, rx, b6, b7, hc, ry, rz, rA, eA, rB, rC, rD, rE int32
	var rF, rG, b8, eB, eC, y5, y6, eD, rH, rI, rJ, rK, rL, rM, b9, aM int32
	var rN, eE, y7, eF, eG, rO, rP, rQ, rR, c3, rS, rT, c4, c5, ca, rU int32
	var rV, c6, c7, c8, c9, bq, rW, rX, rY, rZ, r0, r1, r2, eH, r3, r4 int32
	var r5, eI, r6, r7, r8, aj, y8, r9, y9, sa, sb, sc, hd, sd, da, se int32
	var he, sf, cb, cc, hf, sg, sh, si, eJ, sj, sk, sl, sm, sn, so, cd int32
	var eK, eL, za, zb, eM, sp, sq, sr, ss, st, su, ce, aN, sv, eN, zc int32
	var eO, eP, sw, sx, sy, sz, db, sA, sB, aO, aP, aQ, br, k, l, n int32
	var o, p, q, r, s, t, u, eQ, sC, sD, eR, sE, sF, eS, sG, sH int32
	var eT, sI, sJ, eU, sK, sL, eV, sM, sN, sO, cf, cg, ch, ci, cj, ck int32
	var cl, cm, cn, co, sP, sQ, sR, sS, sT, sU, sV, sW, sX, sY, sZ, s0 int32
	var s1, s2, s3, s4, s5, s6, s7, s8, bs, bt, ak, s9, ta int32
	_, _, _, _, _, _ = td, v0, v3, yK, y6, zb
	x = 0
	tb = m.G0
	b = tb - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	hg = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[385])))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[386])))
	if hh < 1 {
		goto bE
	}
	tc = *(*int32)(unsafe.Add(a, uint32(dc)+16))
	if tc != 12 {
		goto bE
	}
	hi = m.G1
	hj = hh + -1
	*(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[386]))) = hj
	cp = *(*int32)(unsafe.Add(a, uint32(hi+912836+hj<<2)+3108))
	*(*int32)(unsafe.Add(a, uint32(cp)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(cp))) = 0
	td = m.Env.PyObject_Init(m, cp, dc)
	a = m.M
	m.Env.PyObject_GC_Track(m, cp)
	a = m.M
	c = cp
dz:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	hq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < hq {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = hq + 1
dA:
	tf = m.G5
	if l1 == tf {
		goto dB
	}
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bu
	tg = m.G1
	th = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = th
	ti = m.G60
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	bv = Fn4371(m, tj, b+52, -2147483647, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bv
	Fn4328(m, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bu
	hr = 671
	if bv == bu {
		aO = bu
		aP = c
		aQ = hr
		goto c
	}
	dd = 0
	Fn4400(m, bv, dd, dd, dd)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hs {
		goto bF
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ht
	if ht != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	aO = dd
	aP = c
	aQ = hr
c:
	br = 0
	k = aO
	l = br
	n = aP
	o = aQ
	p = br
	q = br
	r = br
	s = br
	t = br
	u = br
a:
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if eQ == 0 {
		goto E
	}
	sC = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < sC {
		goto E
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = sD
	if sD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
E:
	eR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if eR == 0 {
		goto F
	}
	sE = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < sE {
		goto F
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = sF
	if sF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
F:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if eS == 0 {
		goto G
	}
	sG = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < sG {
		goto G
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = sH
	if sH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
G:
	eT = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if eT == 0 {
		goto H
	}
	sI = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < sI {
		goto H
	}
	sJ = sI + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = sJ
	if sJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
H:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if eU == 0 {
		goto I
	}
	sK = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < sK {
		goto I
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = sL
	if sL != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
I:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if eV == 0 {
		goto J
	}
	sM = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < sM {
		goto J
	}
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = sN
	if sN != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
J:
	sO = m.G1
	Fn4346(m, sO+62240, o, sO+2225)
	a = m.M
	cf = k
	cg = l
	ch = 0
	ci = n
	cj = p
	ck = q
	cl = r
	cm = s
	cn = t
	co = u
bG:
	if ck == 0 {
		goto K
	}
	sP = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < sP {
		goto K
	}
	sQ = sP + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = sQ
	if sQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
K:
	if cl == 0 {
		goto L
	}
	sR = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < sR {
		goto L
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = sS
	if sS != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
L:
	if cm == 0 {
		goto M
	}
	sT = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < sT {
		goto M
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = sU
	if sU != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
M:
	if cj == 0 {
		goto N
	}
	sV = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < sV {
		goto N
	}
	sW = sV + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = sW
	if sW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
N:
	if co == 0 {
		goto O
	}
	sX = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < sX {
		goto O
	}
	sY = sX + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = sY
	if sY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
O:
	if cn == 0 {
		goto P
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < sZ {
		goto P
	}
	s0 = sZ + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = s0
	if s0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
P:
	if cg == 0 {
		goto Q
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < s1 {
		goto Q
	}
	s2 = s1 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = s2
	if s2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
Q:
	if cf == 0 {
		bs = b
		bt = ch
		ak = ci
		goto f
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < s3 {
		bs = b
		bt = ch
		ak = ci
		goto f
	}
	s4 = s3 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = s4
	if s4 != 0 {
		bs = b
		bt = ch
		ak = ci
		goto f
	}
	s5 = cf
	s6 = b
	s7 = ch
	s8 = ci
dC:
	m.Env.X_Py_Dealloc(m, s5)
	a = m.M
	bs = s6
	bt = s7
	ak = s8
f:
	s9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < s9 {
		goto bH
	}
	ta = s9 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ta
	if ta != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bH:
	m.G0 = bs + 128
	return bt
bE:
	te = *(*int32)(unsafe.Add(a, uint32(dc)+152))
	hk = m.T0[te].(func(*base.Module, int32, int32) int32)(m, dc, 0)
	a = m.M
	if hk != 0 {
		c = hk
		goto dz
	}
	hl = 0
	hm = 669
	hn = m.G5
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < ho {
		aO = hl
		aP = hn
		aQ = hm
		goto c
	}
	hp = m.G5
	*(*int32)(unsafe.Add(a, uint32(hp))) = ho + 1
	aO = hl
	aP = hp
	aQ = hm
	goto c
dB:
	cq = b + 52
	bw = b + 48 | 4
	cr = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	tk = *(*int32)(unsafe.Add(a, uint32(cr)+92))
	eW = tk
dD:
	aR = *(*int32)(unsafe.Add(a, uint32(eW)))
	if aR == 0 {
		goto dE
	}
	tl = m.G5
	if aR != tl {
		goto dF
	}
dE:
	hu = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	if hu != 0 {
		eW = hu
		goto dD
	}
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eX
	bx = eX
dG:
	hx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hx
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bx
	hy = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[388])))
	eZ = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[389])))
	to = *(*int32)(unsafe.Add(a, uint32(eZ)+12))
	cs = m.Env.X_PyDict_GetItem_KnownHash(m, tn, eZ, to)
	a = m.M
	if cs == hx {
		goto dH
	}
	hz = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < hz {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = hz + 1
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cs
	aS = cs
dJ:
	ts = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[390])))
	tt = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(tt)+72))
	if hC == 0 {
		goto dK
	}
	tu = m.T0[hC].(func(*base.Module, int32, int32) int32)(m, aS, hB)
	a = m.M
	I = tu
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	if I == 0 {
		goto d
	}
	hD = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hD {
		goto bI
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hE
	if hE != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	tw = *(*int32)(unsafe.Add(a, uint32(I)+4))
	tx = m.G21
	if tw == tx {
		goto dM
	}
	al = 0
	aT = I
	de = cq
	df = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	hJ = 0
	d = Fn4371(m, aT, de, df, hJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	if al == hJ {
		goto S
	}
	hK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hK {
		goto S
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hL
	if hL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	hM = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hM {
		goto bJ
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hN
	if hN != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bJ:
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hO
	if d == hO {
		goto dN
	}
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hP
	dg = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dg == hP {
		goto T
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < hQ {
		goto T
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = hR
	if hR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
T:
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hS
	dh = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dh == hS {
		goto U
	}
	hT = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < hT {
		goto U
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = hU
	if hU != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
U:
	if bx == 0 {
		goto V
	}
	hV = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hV {
		goto V
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hW
	if hW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
V:
	ct = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ty = *(*int32)(unsafe.Add(a, uint32(ct)+92))
	e3 = ty
dO:
	aU = *(*int32)(unsafe.Add(a, uint32(e3)))
	if aU == 0 {
		goto dP
	}
	tz = m.G5
	if aU != tz {
		goto dQ
	}
dP:
	hX = *(*int32)(unsafe.Add(a, uint32(e3)+4))
	if hX != 0 {
		e3 = hX
		goto dO
	}
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e4
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e4
	bB = e4
dR:
	iV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iV
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bB
	iW = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[388])))
	fi = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[391])))
	t4 = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	cx = m.Env.X_PyDict_GetItem_KnownHash(m, t3, fi, t4)
	a = m.M
	if cx == iV {
		goto dS
	}
	iX = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < iX {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = iX + 1
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cx
	ao = cx
dU:
	t8 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	t9 = m.G21
	if t8 == t9 {
		goto dV
	}
	aY = ao
	ap = 0
	dr = -2147483647
	ds = cq
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap
	i3 = 0
	K = Fn4371(m, aY, ds, dr, i3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = K
	if ap == i3 {
		goto X
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < i4 {
		goto X
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = i5
	if i5 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	i6 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < i6 {
		goto bK
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = i7
	if i7 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bK:
	i8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i8
	i9 = 678
	if K == i8 {
		L = i9
		goto j
	}
	ua = m.G9
	if K == ua {
		goto bL
	}
	ub = m.G10
	if K == ub {
		goto bL
	}
	uc = m.G5
	if K != uc {
		goto dW
	}
bL:
	ud = m.G9
	jb = base.B2i32(K == ud)
dX:
	jc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < jc {
		goto bM
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = jd
	if jd != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bM:
	je = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = je
	if jb == je {
		goto dY
	}
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cy
	ue = m.G1
	uf = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = uf
	ug = m.G55
	uh = *(*int32)(unsafe.Add(a, uint32(ug)))
	bE = Fn4371(m, uh, b+52, -2147483647, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bE
	Fn4328(m, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cy
	jf = 680
	if bE == cy {
		L = jf
		goto j
	}
	fm = 0
	Fn4400(m, bE, fm, fm, fm)
	a = m.M
	jg = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < jg {
		goto bN
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = jh
	if jh != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	L = jf
j:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dt == 0 {
		goto Y
	}
	ji = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < ji {
		goto Y
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = jj
	if jj != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
Y:
	jk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = jk
	du = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if du == jk {
		goto Z
	}
	jl = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < jl {
		goto Z
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = jm
	if jm != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
Z:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fn
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fn
	dv = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dv == fn {
		goto aa
	}
	jn = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < jn {
		goto aa
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = jo
	if jo != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
aa:
	jp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = jp
	dw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dw == jp {
		goto ab
	}
	jq = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < jq {
		goto ab
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = jr
	if jr != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
ab:
	js = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = js
	dx = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dx == js {
		goto ac
	}
	jt = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < jt {
		goto ac
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = ju
	if ju != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
ac:
	jv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(ct)+88))
	ui = m.G55
	if jw == jv {
		aM = L
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(jw)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ui)))
	if aZ == aq {
		goto ad
	}
	uj = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	jx = *(*int32)(unsafe.Add(a, uint32(uj)+84))
	if jx&67108864 == 0 {
		goto dZ
	}
	uk = Fn4368(m, aZ, aq)
	a = m.M
	fr = uk
bO:
	if fr == 0 {
		aM = L
		goto q
	}
ad:
	jL = m.G1
	Fn4346(m, jL+62240, L, jL+2225)
	a = m.M
	Fn4347(m, ct, b+120, b+124, b+100)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+124))
	jM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jM {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = jM + 1
d0:
	fs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jN = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < jN {
		ac = fs
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(fs))) = jN + 1
	uw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ac = uw
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ac
	jO = m.G1
	ux = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[388])))
	ft = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[389])))
	uy = *(*int32)(unsafe.Add(a, uint32(ft)+12))
	cA = m.Env.X_PyDict_GetItem_KnownHash(m, ux, ft, uy)
	a = m.M
	if cA == 0 {
		goto d2
	}
	jP = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < jP {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = jP + 1
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cA
	aK = cA
d4:
	yL = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[393])))
	yM = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	qE = *(*int32)(unsafe.Add(a, uint32(yM)+72))
	if qE == 0 {
		goto d5
	}
	yN = m.T0[qE].(func(*base.Module, int32, int32) int32)(m, aK, qD)
	a = m.M
	ah = yN
d6:
	if ah == 0 {
		g9 = aK
		goto ae
	}
	qF = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < qF {
		goto bP
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = qG
	if qG != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bP:
	yP = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[394])))
	yQ = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	qI = *(*int32)(unsafe.Add(a, uint32(yQ)+72))
	if qI == 0 {
		goto d7
	}
	yR = m.T0[qI].(func(*base.Module, int32, int32) int32)(m, ah, qH)
	a = m.M
	bn = yR
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bn
	if bn != 0 {
		goto d9
	}
	b4 = 0
	b5 = ah
bQ:
	c1 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bp
	if b4 == bp {
		goto af
	}
	rg = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < rg {
		goto af
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = rh
	if rh != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
af:
	ri = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ri
	if b5 == ri {
		goto ag
	}
	rj = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < rj {
		goto ag
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = rk
	if rk != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
ag:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ey == 0 {
		goto ah
	}
	rl = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < rl {
		goto ah
	}
	rm = rl + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = rm
	if rm != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
ah:
	rn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = rn
	ez = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ez == rn {
		goto ai
	}
	ro = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < ro {
		goto ai
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = rp
	if rp != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
ai:
	rq = *(*int32)(unsafe.Add(a, uint32(c1)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(rq)))
	y3 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(rq))) = y3
	rr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = rr
	if ai == rr {
		goto ea
	}
	y4 = m.G5
	if ai != y4 {
		goto eb
	}
ea:
	rs = 0
	if ai == rs {
		goto aj
	}
	rt = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < rt {
		goto aj
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ru
	if ru != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aj:
	rx = 0
	b6 = rx
	b7 = rx
	hc = rs
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hc
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b6
	Fn4347(m, c1, b+68, b+72, b+76)
	a = m.M
	ry = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ry {
		goto bR
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = rz
	if rz != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bR:
	rA = *(*int32)(unsafe.Add(a, uint32(c1)+92))
	eA = *(*int32)(unsafe.Add(a, uint32(rA)))
	*(*int32)(unsafe.Add(a, uint32(rA))) = hc
	if eA == 0 {
		goto ak
	}
	rB = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < rB {
		goto ak
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = rC
	if rC != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
ak:
	if b7 == 0 {
		goto al
	}
	rD = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < rD {
		goto al
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = rE
	if rE != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
al:
	if b6 == 0 {
		goto am
	}
	rF = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < rF {
		goto am
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = rG
	if rG != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
am:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if eC == 0 {
		goto bS
	}
	y5 = *(*int32)(unsafe.Add(a, uint32(eC)+20))
	if y5 == b8 {
		goto bS
	}
	y6 = m.Env.PyException_SetTraceback(m, eC, b8)
	a = m.M
bS:
	eD = *(*int32)(unsafe.Add(a, uint32(c1)+88))
	*(*int32)(unsafe.Add(a, uint32(c1)+88)) = eC
	if eD == 0 {
		goto an
	}
	rH = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < rH {
		goto an
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = rI
	if rI != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
an:
	if eB == 0 {
		goto ao
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < rJ {
		goto ao
	}
	rK = rJ + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = rK
	if rK != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
ao:
	if b8 == 0 {
		goto ap
	}
	rL = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < rL {
		goto ap
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = rM
	if rM != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
ap:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b9
	aM = 682
q:
	rN = *(*int32)(unsafe.Add(a, uint32(ct)+92))
	eE = *(*int32)(unsafe.Add(a, uint32(rN)))
	y7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(rN))) = y7
	eF = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if eE == 0 {
		goto aq
	}
	rO = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < rO {
		goto aq
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = rP
	if rP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
aq:
	if eG == 0 {
		goto ar
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < rQ {
		goto ar
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = rR
	if rR != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
ar:
	c3 = 0
	if eF == c3 {
		c4 = c3
		c5 = aM
		goto r
	}
	rS = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < rS {
		c4 = c3
		c5 = aM
		goto r
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = rT
	if rT != 0 {
		c4 = c3
		c5 = aM
		goto r
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
	c4 = c3
	c5 = aM
r:
	ca = 0
	k = c4
	l = ca
	n = c
	o = c5
	p = ca
	q = d
	r = ca
	s = ca
	t = ca
	u = ca
	goto a
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aR
	hv = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hv {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = hv + 1
ed:
	eY = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eY
	hw = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < hw {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = hw + 1
ee:
	tm = m.Env.PyException_GetTraceback(m, aR)
	a = m.M
	bx = tm
	goto dG
k:
	sv = *(*int32)(unsafe.Add(a, uint32(cr)+92))
	eN = *(*int32)(unsafe.Add(a, uint32(sv)))
	zc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(sv))) = zc
	eO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if eN == 0 {
		goto as
	}
	sw = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < sw {
		goto as
	}
	sx = sw + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = sx
	if sx != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
as:
	if eP == 0 {
		goto at
	}
	sy = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < sy {
		goto at
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = sz
	if sz != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
at:
	db = 0
	if eO == db {
		aO = db
		aP = c
		aQ = aN
		goto c
	}
	sA = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < sA {
		aO = db
		aP = c
		aQ = aN
		goto c
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = sB
	if sB != 0 {
		aO = db
		aP = c
		aQ = aN
		goto c
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
	aO = db
	aP = c
	aQ = aN
	goto c
bT:
	c9 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	if c8 == bq {
		goto au
	}
	rW = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < rW {
		goto au
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = rX
	if rX != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
au:
	rY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = rY
	if c7 == rY {
		goto av
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < rZ {
		goto av
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = r0
	if r0 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
av:
	if c6 == 0 {
		goto aw
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < r1 {
		goto aw
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = r2
	if r2 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
aw:
	eH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if eH == 0 {
		goto ax
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < r3 {
		goto ax
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = r4
	if r4 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
ax:
	r5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r5
	eI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if eI == r5 {
		goto ay
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < r6 {
		goto ay
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = r7
	if r7 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
ay:
	r8 = *(*int32)(unsafe.Add(a, uint32(c9)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(r8)))
	y8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(r8))) = y8
	r9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r9
	if aj == r9 {
		goto ef
	}
	y9 = m.G5
	if aj != y9 {
		goto eg
	}
ef:
	sa = 0
	if aj == sa {
		goto az
	}
	sb = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < sb {
		goto az
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = sc
	if sc != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
az:
	sf = 0
	cb = sf
	cc = sf
	hf = sa
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hf
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cb
	Fn4347(m, c9, b+88, b+84, b+80)
	a = m.M
	sg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < sg {
		goto bU
	}
	sh = sg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = sh
	if sh != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bU:
	si = *(*int32)(unsafe.Add(a, uint32(c9)+92))
	eJ = *(*int32)(unsafe.Add(a, uint32(si)))
	*(*int32)(unsafe.Add(a, uint32(si))) = hf
	if eJ == 0 {
		goto aA
	}
	sj = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < sj {
		goto aA
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = sk
	if sk != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
aA:
	if cc == 0 {
		goto aB
	}
	sl = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < sl {
		goto aB
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = sm
	if sm != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aB:
	if cb == 0 {
		goto aC
	}
	sn = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < sn {
		goto aC
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = so
	if so != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
aC:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+80))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if eL == 0 {
		goto bV
	}
	za = *(*int32)(unsafe.Add(a, uint32(eL)+20))
	if za == cd {
		goto bV
	}
	zb = m.Env.PyException_SetTraceback(m, eL, cd)
	a = m.M
bV:
	eM = *(*int32)(unsafe.Add(a, uint32(c9)+88))
	*(*int32)(unsafe.Add(a, uint32(c9)+88)) = eL
	if eM == 0 {
		goto aD
	}
	sp = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < sp {
		goto aD
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = sq
	if sq != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
aD:
	if eK == 0 {
		goto aE
	}
	sr = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < sr {
		goto aE
	}
	ss = sr + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = ss
	if ss != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
aE:
	if cd == 0 {
		goto aF
	}
	st = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < st {
		goto aF
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = su
	if su != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aF:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ce
	aN = 675
	goto k
bW:
	c6 = 0
	c7 = rU
	c8 = rV
	goto bT
bX:
	rU = J
	rV = 0
	goto bW
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aU
	iT = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < iT {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = iT + 1
ei:
	fh = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fh
	iU = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < iU {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(fh))) = iU + 1
ej:
	t2 = m.Env.PyException_GetTraceback(m, aU)
	a = m.M
	bB = t2
	goto dR
d:
	h0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h0
	dj = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dj == h0 {
		goto aG
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < h1 {
		goto aG
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = h2
	if h2 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
aG:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h3
	dk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dk == h3 {
		goto aH
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < h4 {
		goto aH
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = h5
	if h5 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
aH:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e5
	h6 = *(*int32)(unsafe.Add(a, uint32(cr)+88))
	tA = m.G55
	dl = 673
	if h6 == e5 {
		aN = dl
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h6)+4))
	am = *(*int32)(unsafe.Add(a, uint32(tA)))
	if aV == am {
		goto aI
	}
	tB = *(*int32)(unsafe.Add(a, uint32(am)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(tB)+84))
	if h7&67108864 == 0 {
		goto ek
	}
	tC = Fn4368(m, aV, am)
	a = m.M
	e9 = tC
bY:
	if e9 == 0 {
		aN = dl
		goto k
	}
aI:
	ic = m.G1
	Fn4346(m, ic+62240, 673, ic+2225)
	a = m.M
	Fn4347(m, cr, b+124, b+100, b+120)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	id = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < id {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = id + 1
el:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	fa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ie = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < ie {
		J = fa
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(fa))) = ie + 1
	tK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = tK
em:
	ig = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[388])))
	fb = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[389])))
	tM = *(*int32)(unsafe.Add(a, uint32(fb)+12))
	cu = m.Env.X_PyDict_GetItem_KnownHash(m, tL, fb, tM)
	a = m.M
	if cu == 0 {
		goto en
	}
	ih = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ih {
		aa = cu
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = ih + 1
	aa = cu
bZ:
	tQ = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[390])))
	tR = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	il = *(*int32)(unsafe.Add(a, uint32(tR)+72))
	if il == 0 {
		goto eo
	}
	tS = m.T0[il].(func(*base.Module, int32, int32) int32)(m, aa, ik)
	a = m.M
	aW = tS
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aW
	if aW != 0 {
		goto eq
	}
	c6 = aa
	c7 = J
	c8 = 0
	goto bT
dH:
	hA = m.Env.PyErr_Occurred(m)
	a = m.M
	if hA == 0 {
		goto b0
	}
	tp = m.G16
	tq = *(*int32)(unsafe.Add(a, uint32(tp)))
	tr = m.Env.PyErr_GivenExceptionMatches(m, hA, tq)
	a = m.M
	if tr != 0 {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto d
b0:
	e0 = Fn4370(m, eZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e0
	if e0 == 0 {
		goto d
	}
	aS = e0
	goto dJ
er:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b0
dK:
	tv = m.Env.PyObject_GetAttr(m, aS, hB)
	a = m.M
	I = tv
	goto dL
dM:
	by = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(I)+8))
	hF = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hF {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = hF + 1
es:
	hG = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hG {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = hG + 1
et:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bz
	e1 = 2
	e2 = b + 48
	hH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hH {
		al = by
		aT = bz
		de = e2
		df = e1
		goto R
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hI
	if hI != 0 {
		al = by
		aT = bz
		de = e2
		df = e1
		goto R
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	al = by
	aT = bz
	de = e2
	df = e1
	goto R
dN:
	di = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if di == 0 {
		goto d
	}
	hY = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < hY {
		goto d
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = hZ
	if hZ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
	goto d
ek:
	tD = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	tE = *(*int32)(unsafe.Add(a, uint32(tD)+84))
	if -1 < tE {
		goto s
	}
	if -1 < h7 {
		goto s
	}
	tF = *(*int32)(unsafe.Add(a, uint32(aV)+84))
	if tF&1073741824 == 0 {
		goto s
	}
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(am)+87)))
	if tG&64 == 0 {
		goto s
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aV)+172))
	if e6 == 0 {
		goto eu
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(e6)+8))
	if h8 < 1 {
		aN = dl
		goto k
	}
	e7 = e6 + 16
	h9 = h8
ev:
	tH = *(*int32)(unsafe.Add(a, uint32(e7)))
	if tH == am {
		goto aI
	}
	ia = h9 + -1
	if ia == 0 {
		aN = dl
		goto k
	}
	e7 = e7 + 4
	h9 = ia
	goto ev
s:
	tJ = m.Env.PyErr_GivenExceptionMatches(m, aV, am)
	a = m.M
	e9 = tJ
	goto bY
eu:
	e8 = aV
ew:
	if e8 == 0 {
		goto ex
	}
	ib = *(*int32)(unsafe.Add(a, uint32(e8)+128))
	if ib != am {
		e8 = ib
		goto ew
	}
	goto aI
ex:
	tI = m.G18
	e9 = base.B2i32(am == tI)
	goto bY
en:
	ii = m.Env.PyErr_Occurred(m)
	a = m.M
	if ii == 0 {
		goto ey
	}
	tN = m.G16
	tO = *(*int32)(unsafe.Add(a, uint32(tN)))
	tP = m.Env.PyErr_GivenExceptionMatches(m, ii, tO)
	a = m.M
	if tP == 0 {
		goto bX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ey:
	ij = Fn4370(m, fb)
	a = m.M
	if ij == 0 {
		goto bX
	}
	aa = ij
	goto bZ
eo:
	tT = m.Env.PyObject_GetAttr(m, aa, ik)
	a = m.M
	aW = tT
	goto ep
eq:
	im = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < im {
		goto b1
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = in
	if in != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
b1:
	tU = *(*int32)(unsafe.Add(a, uint32(J)+4))
	tV = m.G21
	if tU == tV {
		goto ez
	}
	an = 0
	aX = J
	dm = bw
	dn = -2147483645
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	is = 0
	cw = Fn4371(m, aX, dm, dn, is)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cw
	if an == is {
		goto aK
	}
	it = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < it {
		goto aK
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = iu
	if iu != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	iv = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iv {
		goto b2
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = iw
	if iw != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ix = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ix {
		goto b3
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = iy
	if iy != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
b3:
	if cw != 0 {
		goto eA
	}
	tW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	rU = 0
	rV = tW
	goto bW
ez:
	bA = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bA
	cv = *(*int32)(unsafe.Add(a, uint32(J)+8))
	io = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < io {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = io + 1
eB:
	ip = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < ip {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = ip + 1
eC:
	fc = 4
	fd = b + 48
	iq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < iq {
		an = bA
		aX = cv
		dm = fd
		dn = fc
		goto aJ
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ir
	if ir != 0 {
		an = bA
		aX = cv
		dm = fd
		dn = fc
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	an = bA
	aX = cv
	dm = fd
	dn = fc
	goto aJ
eA:
	iz = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < iz {
		goto b4
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = iA
	if iA != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	tX = m.G5
	iB = *(*int32)(unsafe.Add(a, uint32(tX)))
	if 1073741823 < iB {
		goto eD
	}
	tY = m.G5
	*(*int32)(unsafe.Add(a, uint32(tY))) = iB + 1
eD:
	fe = *(*int32)(unsafe.Add(a, uint32(b)+124))
	iC = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < iC {
		goto b5
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = iD
	if iD != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ff = *(*int32)(unsafe.Add(a, uint32(b)+120))
	iE = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < iE {
		goto b6
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = iF
	if iF != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	iG = *(*int32)(unsafe.Add(a, uint32(D)))
	if iG < 1073741824 {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
aL:
	iK = *(*int32)(unsafe.Add(a, uint32(cr)+92))
	do = *(*int32)(unsafe.Add(a, uint32(iK)))
	tZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(iK))) = tZ
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iL
	dp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if do == iL {
		goto aM
	}
	iM = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < iM {
		goto aM
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = iN
	if iN != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
aM:
	if dq == 0 {
		goto aN
	}
	iO = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < iO {
		goto aN
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = iP
	if iP != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
aN:
	t0 = m.G5
	if dp == 0 {
		bs = b
		bt = t0
		ak = c
		goto f
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(dp)))
	t1 = m.G5
	if 1073741823 < iQ {
		bs = b
		bt = t1
		ak = c
		goto f
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = iR
	iS = m.G5
	if iR != 0 {
		bs = b
		bt = iS
		ak = c
		goto f
	}
	s5 = dp
	s6 = b
	s7 = iS
	s8 = c
	goto dC
eE:
	fg = iG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fg
	if fg == 0 {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	iI = fg
eG:
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = iJ
	if iJ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto aL
eF:
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	iH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < iH {
		goto aL
	}
	iI = iH
	goto eG
ae:
	b4 = g9
	b5 = 0
	goto bQ
eH:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fv
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fv
	jS = m.G1
	uC = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[388])))
	fw = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[389])))
	uD = *(*int32)(unsafe.Add(a, uint32(fw)+12))
	cB = m.Env.X_PyDict_GetItem_KnownHash(m, uC, fw, uD)
	a = m.M
	if cB == fv {
		goto eI
	}
	jT = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < jT {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = jT + 1
eJ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cB
	a0 = cB
eK:
	uH = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[395])))
	uI = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	jX = *(*int32)(unsafe.Add(a, uint32(uI)+72))
	if jX == 0 {
		goto eL
	}
	uJ = m.T0[jX].(func(*base.Module, int32, int32) int32)(m, a0, jW)
	a = m.M
	N = uJ
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	dA = 0
	cC = 688
	if N == dA {
		bl = dA
		bm = cC
		goto g
	}
	jY = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jY {
		goto b7
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jZ
	if jZ != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
b7:
	j0 = m.G1
	uL = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[388])))
	fy = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[389])))
	uM = *(*int32)(unsafe.Add(a, uint32(fy)+12))
	cD = m.Env.X_PyDict_GetItem_KnownHash(m, uL, fy, uM)
	a = m.M
	if cD == 0 {
		goto eN
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < j1 {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = j1 + 1
eO:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cD
	a1 = cD
eP:
	uQ = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[396])))
	uR = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(uR)+72))
	if j5 == 0 {
		goto eQ
	}
	uS = m.T0[j5].(func(*base.Module, int32, int32) int32)(m, a1, j4)
	a = m.M
	a2 = uS
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a2
	if a2 == 0 {
		bl = dA
		bm = cC
		goto g
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < j6 {
		goto b8
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = j7
	if j7 != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
b8:
	uU = *(*int32)(unsafe.Add(a, uint32(N)+4))
	uV = m.G21
	if uU == uV {
		goto eS
	}
	bF = 0
	cE = N
	kc = -2147483647
	kd = bw
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	uW = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uW
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bF
	uX = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	if ar == 0 {
		goto eU
	}
	ke = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ke {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ke + 1
eV:
	kf = m.Env.PyObject_Vectorcall(m, cE, kd, kc, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kf
	if bF == 0 {
		goto aO
	}
	kg = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < kg {
		goto aO
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = kh
	if kh != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ki = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ki {
		goto b9
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = kj
	if kj != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	kk = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < kk {
		goto ca
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = kl
	if kl != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	km = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < km {
		goto cb
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = kn
	if kn != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if kf != 0 {
		goto eW
	}
eU:
	bl = 0
	bm = cC
g:
	cY = 0
	k = bl
	l = cY
	n = c
	o = bm
	p = cY
	q = d
	r = e
	s = cY
	t = cY
	u = cY
	goto a
dZ:
	up = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	uq = *(*int32)(unsafe.Add(a, uint32(up)+84))
	if -1 < uq {
		goto t
	}
	if -1 < jx {
		goto t
	}
	ur = *(*int32)(unsafe.Add(a, uint32(aZ)+84))
	if ur&1073741824 == 0 {
		goto t
	}
	us = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+87)))
	if us&64 == 0 {
		goto t
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aZ)+172))
	if fo == 0 {
		goto eX
	}
	jH = *(*int32)(unsafe.Add(a, uint32(fo)+8))
	if jH < 1 {
		aM = L
		goto q
	}
	fp = fo + 16
	jI = jH
eY:
	ut = *(*int32)(unsafe.Add(a, uint32(fp)))
	if ut == aq {
		goto ad
	}
	jJ = jI + -1
	if jJ == 0 {
		aM = L
		goto q
	}
	fp = fp + 4
	jI = jJ
	goto eY
dY:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dy == 0 {
		goto aP
	}
	jy = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < jy {
		goto aP
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = jz
	if jz != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
aP:
	jA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = jA
	dz = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dz == jA {
		goto aQ
	}
	jB = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < jB {
		goto aQ
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = jC
	if jC != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
aQ:
	jD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jD
	if bB == jD {
		goto aR
	}
	jE = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < jE {
		goto aR
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = jF
	if jF != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aR:
	jG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jG
	cz = m.G1
	ul = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[398])))
	um = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[399])))
	un = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[388])))
	uo = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[400])))
	e = Fn4358(m, cz+743416, ul, c, um, un, uo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	if e != 0 {
		goto eH
	}
	c4 = jG
	c5 = 685
	goto r
dS:
	iY = m.Env.PyErr_Occurred(m)
	a = m.M
	if iY == 0 {
		goto cc
	}
	t5 = m.G16
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)))
	t7 = m.Env.PyErr_GivenExceptionMatches(m, iY, t6)
	a = m.M
	if t7 != 0 {
		goto eZ
	}
	L = 678
	goto j
cc:
	fj = Fn4370(m, fi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fj
	if fj != 0 {
		ao = fj
		goto dU
	}
	L = 678
	goto j
eZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cc
dV:
	bC = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	iZ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < iZ {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = iZ + 1
e0:
	i0 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < i0 {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = i0 + 1
e1:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bD
	fk = 2
	fl = b + 48
	i1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < i1 {
		aY = bD
		ap = bC
		dr = fk
		ds = fl
		goto W
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = i2
	if i2 != 0 {
		aY = bD
		ap = bC
		dr = fk
		ds = fl
		goto W
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	aY = bD
	ap = bC
	dr = fk
	ds = fl
	goto W
dW:
	ja = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if ja < 0 {
		L = i9
		goto j
	}
	jb = ja
	goto dX
t:
	uv = m.Env.PyErr_GivenExceptionMatches(m, aZ, aq)
	a = m.M
	fr = uv
	goto bO
eX:
	fq = aZ
e2:
	if fq == 0 {
		goto e3
	}
	jK = *(*int32)(unsafe.Add(a, uint32(fq)+128))
	if jK != aq {
		fq = jK
		goto e2
	}
	goto ad
e3:
	uu = m.G18
	fr = base.B2i32(aq == uu)
	goto bO
d2:
	jQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jQ == 0 {
		goto cd
	}
	uz = m.G16
	uA = *(*int32)(unsafe.Add(a, uint32(uz)))
	uB = m.Env.PyErr_GivenExceptionMatches(m, jQ, uA)
	a = m.M
	if uB != 0 {
		goto e4
	}
	jR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = jR
	g9 = jR
	goto ae
cd:
	fu = Fn4370(m, ft)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fu
	if fu != 0 {
		aK = fu
		goto d4
	}
	g9 = 0
	goto ae
e4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cd
eI:
	jU = m.Env.PyErr_Occurred(m)
	a = m.M
	if jU == 0 {
		goto ce
	}
	uE = m.G16
	uF = *(*int32)(unsafe.Add(a, uint32(uE)))
	uG = m.Env.PyErr_GivenExceptionMatches(m, jU, uF)
	a = m.M
	if uG != 0 {
		goto e5
	}
	jV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = jV
	bl = jV
	bm = 688
	goto g
ce:
	fx = Fn4370(m, fw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fx
	if fx != 0 {
		a0 = fx
		goto eK
	}
	bl = 0
	bm = 688
	goto g
e5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ce
eL:
	uK = m.Env.PyObject_GetAttr(m, a0, jW)
	a = m.M
	N = uK
	goto eM
eN:
	j2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j2 == 0 {
		goto cf
	}
	uN = m.G16
	uO = *(*int32)(unsafe.Add(a, uint32(uN)))
	uP = m.Env.PyErr_GivenExceptionMatches(m, j2, uO)
	a = m.M
	if uP != 0 {
		goto e6
	}
	j3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j3
	bl = j3
	bm = cC
	goto g
cf:
	fz = Fn4370(m, fy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fz
	if fz == 0 {
		bl = dA
		bm = cC
		goto g
	}
	a1 = fz
	goto eP
e6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cf
eQ:
	uT = m.Env.PyObject_GetAttr(m, a1, j4)
	a = m.M
	a2 = uT
	goto eR
eS:
	dB = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(N)+8))
	j8 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < j8 {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = j8 + 1
e7:
	j9 = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < j9 {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = j9 + 1
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dC
	ka = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ka {
		goto cg
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = kb
	if kb != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
cg:
	bF = dB
	cE = dC
	kc = 2
	kd = b + 48
	goto eT
eW:
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ko = *(*int32)(unsafe.Add(a, uint32(f)+4))
	uY = m.G32
	if ko == uY {
		goto e9
	}
	uZ = m.G31
	if ko != uZ {
		goto fa
	}
e9:
	kp = 0
	kq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < kq {
		dD = kp
		fB = kp
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = kq + 1
	kr = 0
	dD = kr
	fB = kr
ch:
	cF = 0
	bG = cF
	bH = cF
	a3 = cF
	a4 = cF
	a5 = cF
	a6 = fB
fb:
	as = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dD != 0 {
		goto fc
	}
	u1 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	u2 = m.G32
	ku = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if u1 != u2 {
		goto fd
	}
	if ku <= a6 {
		goto u
	}
	u3 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(u3+a6<<2)))
	kv = *(*int32)(unsafe.Add(a, uint32(fC)))
	if kv < 1073741824 {
		kx = kv
		fE = fC
		goto ci
	}
	dE = fC
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dE
	j = dE
	lr = a6 + 1
fe:
	ls = *(*int32)(unsafe.Add(a, uint32(j)+4))
	vT = m.G31
	if ls == vT {
		goto ff
	}
	vU = m.G32
	if ls != vU {
		goto fg
	}
	lt = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if lt != 3 {
		cK = lt
		goto ck
	}
	lu = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fP = *(*int32)(unsafe.Add(a, uint32(lu)))
	lv = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < lv {
		fQ = lu
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = lv + 1
	vV = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fQ = vV
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fP
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	lw = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < lw {
		lx = fQ
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(fR))) = lw + 1
	vW = *(*int32)(unsafe.Add(a, uint32(j)+12))
	lx = vW
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(lx)+8))
	ly = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < ly {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = ly + 1
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fS
cl:
	lG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < lG {
		goto cm
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = lH
	if lH != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	v4 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	v = v4
fk:
	if a3 == 0 {
		goto aS
	}
	lP = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < lP {
		goto aS
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = lQ
	if lQ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aS:
	lR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lR
	g = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a4 == lR {
		goto aT
	}
	lS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < lS {
		goto aT
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = lT
	if lT != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aT:
	lU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = lU
	h = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a5 == lU {
		goto aU
	}
	lV = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < lV {
		goto aU
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = lW
	if lW != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	lX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	wb = m.G32
	if lX == wb {
		goto fl
	}
	wc = m.G31
	if lX != wc {
		goto fm
	}
fl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	lY = 0
	lZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < lZ {
		fY = lY
		dO = lY
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = lZ + 1
	l3 = 0
	fY = l3
	dO = l3
cn:
	y = bG
	i = bH
	B = fY
e:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dO != 0 {
		goto fn
	}
	we = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	wf = m.G32
	l6 = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if we != wf {
		goto fo
	}
	if l6 <= B {
		goto v
	}
	wg = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(wg+B<<2)))
	l7 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if l7 < 1073741824 {
		f1 = fZ
		l9 = l7
		goto co
	}
	dP = fZ
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dP
	w = dP
	aE = B + 1
fp:
	if y == 0 {
		goto aV
	}
	ol = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ol {
		goto aV
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = om
	if om != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aV:
	on = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = on
	oo = m.G1
	xA = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[388])))
	gB = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[389])))
	xB = *(*int32)(unsafe.Add(a, uint32(gB)+12))
	cS = m.Env.X_PyDict_GetItem_KnownHash(m, xA, gB, xB)
	a = m.M
	if cS == on {
		goto fq
	}
	op = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < op {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = op + 1
fr:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cS
	bf = cS
fs:
	xF = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(xF)+uint32(_consts[393])))
	xG = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	os = *(*int32)(unsafe.Add(a, uint32(xG)+72))
	if os == 0 {
		goto ft
	}
	xH = m.T0[os].(func(*base.Module, int32, int32) int32)(m, bf, or)
	a = m.M
	F = xH
fu:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	ot = 691
	if F != 0 {
		goto fv
	}
	k = i
	l = w
	n = c
	o = ot
	p = v
	q = d
	r = e
	s = f
	t = h
	u = g
	goto a
cq:
	er = 0
	k = ks
	l = er
	n = c
	o = 689
	p = er
	q = d
	r = e
	s = f
	t = er
	u = er
	goto a
fa:
	fA = m.Env.PyObject_GetIter(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fA
	ks = 0
	if fA == ks {
		goto cq
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	kt = *(*int32)(unsafe.Add(a, uint32(u0)+112))
	if kt == 0 {
		goto cq
	}
	dD = kt
	fB = -1
	goto ch
b:
	k = bH
	l = bG
	n = c
	o = ag
	p = a3
	q = d
	r = e
	s = f
	t = a5
	u = a4
	goto a
aW:
	qB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < qB {
		goto cr
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = qC
	if qC != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	yG = Fn4561(m)
	a = m.M
	if yG != 0 {
		ag = dM
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g3
	yH = m.G1
	yI = m.G22
	yJ = *(*int32)(unsafe.Add(a, uint32(yI)))
	yK = m.Env.PyErr_Format(m, yJ, yH+45284, b+32)
	a = m.M
	ag = dM
	goto b
fw:
	k = b0
	l = bZ
	n = c
	o = b1
	p = v
	q = d
	r = e
	s = f
	t = h
	u = g
	goto a
u:
	kz = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < kz {
		goto cs
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = kA
	if kA != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
cs:
	kB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kB
	at = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn4344(m, at, b+116, b+112, b+108)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = kB
	u7 = m.G1
	u8 = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[389])))
	au = Fn4350(m, u8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = au
	if au != 0 {
		goto fx
	}
	u9 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fJ = u9
ct:
	Fn4328(m, fJ)
	a = m.M
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a8
	vj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn4328(m, vj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a8
	vk = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn4328(m, vk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a8
	vl = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn4328(m, vl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a8
	vm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn4328(m, vm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a8
	vn = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn4328(m, vn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a8
	vo = m.G63
	vp = *(*int32)(unsafe.Add(a, uint32(vo)))
	vq = Fn4345(m, at, vp)
	a = m.M
	if vq == a8 {
		goto fy
	}
	dI = *(*int32)(unsafe.Add(a, uint32(at)+88))
	kP = 0
	*(*int32)(unsafe.Add(a, uint32(at)+88)) = kP
	if dI == kP {
		goto w
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < kQ {
		goto w
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = kR
	if kR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
w:
	vQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	vR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	vS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn4348(m, at, vQ, vR, vS)
	a = m.M
fz:
	ln = m.G5
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	if 1073741823 < lo {
		lq = ln
		goto fA
	}
	lp = m.G5
	*(*int32)(unsafe.Add(a, uint32(lp))) = lo + 1
	lq = lp
fA:
	cf = bH
	cg = bG
	ch = lq
	ci = c
	cj = a3
	ck = d
	cl = e
	cm = f
	cn = a5
	co = a4
	goto bG
fc:
	fF = m.T0[dD].(func(*base.Module, int32) int32)(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fF
	if fF != 0 {
		j = fF
		lr = a6
		goto fe
	}
	ky = m.Env.PyErr_Occurred(m)
	a = m.M
	if ky == 0 {
		goto u
	}
	u4 = m.G23
	u5 = *(*int32)(unsafe.Add(a, uint32(u4)))
	u6 = Fn4390(m, ky, u5)
	a = m.M
	if u6 != 0 {
		goto fB
	}
	ag = 689
	goto b
ci:
	*(*int32)(unsafe.Add(a, uint32(fE))) = kx + 1
	dE = fE
	goto cj
fd:
	if ku <= a6 {
		goto u
	}
	fD = *(*int32)(unsafe.Add(a, uint32(as+a6<<2+16)))
	kw = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < kw {
		dE = fD
		goto cj
	}
	kx = kw
	fE = fD
	goto ci
fB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
fx:
	va = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[401])))
	vb = *(*int32)(unsafe.Add(a, uint32(au)+4))
	kD = *(*int32)(unsafe.Add(a, uint32(vb)+72))
	if kD == 0 {
		goto fC
	}
	vc = m.T0[kD].(func(*base.Module, int32, int32) int32)(m, au, kC)
	a = m.M
	O = vc
fD:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	if O != 0 {
		goto fE
	}
	fJ = 0
	goto ct
fC:
	vd = m.Env.PyObject_GetAttr(m, au, kC)
	a = m.M
	O = vd
	goto fD
fE:
	kE = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < kE {
		goto cu
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = kF
	if kF != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ve = *(*int32)(unsafe.Add(a, uint32(O)+4))
	vf = m.G21
	if ve == vf {
		goto fF
	}
	cG = 0
	a7 = O
	dF = -2147483647
	dG = cq
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cG
	kK = 0
	cH = Fn4371(m, a7, dG, dF, kK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cH
	Fn4328(m, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < kL {
		goto cv
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = kM
	if kM != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
cv:
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fI
	if cH == fI {
		fJ = fI
		goto ct
	}
	kN = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < kN {
		goto cw
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = kO
	if kO != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
cw:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dH
	vg = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn4328(m, vg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dH
	vh = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn4328(m, vh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dH
	vi = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn4328(m, vi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dH
	goto fz
fF:
	bI = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(O)+8))
	kG = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < kG {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = kG + 1
fG:
	kH = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < kH {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = kH + 1
fH:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bJ
	fG = 2
	fH = b + 48
	kI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < kI {
		cG = bI
		a7 = bJ
		dF = fG
		dG = fH
		goto aX
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = kJ
	if kJ != 0 {
		cG = bI
		a7 = bJ
		dF = fG
		dG = fH
		goto aX
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	cG = bI
	a7 = bJ
	dF = fG
	dG = fH
	goto aX
fy:
	vr = m.G55
	vs = *(*int32)(unsafe.Add(a, uint32(vr)))
	vt = Fn4345(m, at, vs)
	a = m.M
	if vt != 0 {
		goto fI
	}
	li = 707
fJ:
	vL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	vM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	vN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn4348(m, at, vL, vM, vN)
	a = m.M
	ag = li
	goto b
fK:
	lj = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < lj {
		goto cx
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = lk
	if lk != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ll = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ll {
		goto cy
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = lm
	if lm != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
cy:
	vO = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn4328(m, vO)
	a = m.M
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fO
	Fn4328(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fO
	vP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn4328(m, vP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fO
	goto w
fI:
	kS = m.G1
	Fn4346(m, kS+62240, 707, kS+2225)
	a = m.M
	Fn4347(m, at, b+100, b+96, b+104)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	kT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < kT {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = kT + 1
fL:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	kU = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < kU {
		H = fL
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = kU + 1
	vu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = vu
fM:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	vv = m.G1
	vw = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[389])))
	av = Fn4350(m, vw)
	a = m.M
	if av != 0 {
		goto fN
	}
	k9 = H
	la = 0
	lb = fK
fO:
	lc = 0
	ld = k9
	le = la
	lf = lb
fP:
	dL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	Fn4328(m, le)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	Fn4328(m, lf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Q
	Fn4328(m, Q)
	a = m.M
	Fn4328(m, lc)
	a = m.M
	Fn4328(m, ld)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Q
	Fn4496(m, dL, b+76, b+72, b+68)
	a = m.M
	Fn4347(m, dL, b+88, b+84, b+80)
	a = m.M
	lg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < lg {
		goto cz
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = lh
	if lh != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
cz:
	vF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	vG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	vH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4348(m, dL, vF, vG, vH)
	a = m.M
	vI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	vJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	vK = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn4391(m, dL, vI, vJ, vK)
	a = m.M
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	li = 711
	goto fJ
fN:
	vx = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[401])))
	vy = *(*int32)(unsafe.Add(a, uint32(av)+4))
	kW = *(*int32)(unsafe.Add(a, uint32(vy)+72))
	if kW == 0 {
		goto fQ
	}
	vz = m.T0[kW].(func(*base.Module, int32, int32) int32)(m, av, kV)
	a = m.M
	bK = vz
fR:
	if bK != 0 {
		goto fS
	}
	lc = av
	ld = H
	le = 0
	lf = fK
	goto fP
fQ:
	vA = m.Env.PyObject_GetAttr(m, av, kV)
	a = m.M
	bK = vA
	goto fR
fS:
	kX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < kX {
		goto cA
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = kY
	if kY != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cA:
	vB = *(*int32)(unsafe.Add(a, uint32(H)+4))
	vC = m.G21
	if vB == vC {
		goto fT
	}
	a9 = H
	dJ = -2147483645
	cI = 0
	dK = bw
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bK
	k3 = 0
	cJ = Fn4371(m, a9, dK, dJ, k3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cJ
	Fn4328(m, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k3
	k4 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < k4 {
		goto cB
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = k5
	if k5 != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
cB:
	k6 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < k6 {
		goto cC
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = k7
	if k7 != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
cC:
	k8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k8
	if cJ != 0 {
		goto fK
	}
	vD = *(*int32)(unsafe.Add(a, uint32(b)+124))
	vE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	k9 = k8
	la = vE
	lb = vD
	goto fO
fT:
	bL = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(H)+8))
	kZ = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < kZ {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = kZ + 1
fU:
	k0 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < k0 {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = k0 + 1
fV:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bM
	fM = 4
	fN = b + 48
	k1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < k1 {
		a9 = bM
		dJ = fM
		cI = bL
		dK = fN
		goto aY
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = k2
	if k2 != 0 {
		a9 = bM
		dJ = fM
		cI = bL
		dK = fN
		goto aY
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	a9 = bM
	dJ = fM
	cI = bL
	dK = fN
	goto aY
fg:
	A = m.Env.PyObject_GetIter(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	dM = 689
	if A == 0 {
		ag = dM
		goto b
	}
	lI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < lI {
		goto cD
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = lJ
	if lJ != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
cD:
	lK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = lK
	v5 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(v5)+112))
	fW = m.T0[dN].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fW
	v6 = m.G1
	if fW != 0 {
		goto fW
	}
	g2 = lK
	g3 = v6 + 21920
	goto aW
fX:
	fT = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fT
	lD = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < lD {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(fT))) = lD + 1
fY:
	fU = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fU
	lE = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < lE {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(fU))) = lE + 1
fZ:
	fV = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fV
	lF = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < lF {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(fV))) = lF + 1
	goto cl
ck:
	if cK < 4 {
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	vX = m.G1
	vY = m.G22
	vZ = *(*int32)(unsafe.Add(a, uint32(vY)))
	v0 = m.Env.PyErr_Format(m, vZ, vX+104371, b)
	a = m.M
	ag = 689
	goto b
ff:
	lz = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if lz == 3 {
		goto fX
	}
	cK = lz
	goto ck
f0:
	lA = 689
	if cK < 0 {
		ag = lA
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cK
	lB = m.G1
	if cK == 1 {
		goto f1
	}
	lC = 21920
f2:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lB + lC
	v1 = m.G22
	v2 = *(*int32)(unsafe.Add(a, uint32(v1)))
	v3 = m.Env.PyErr_Format(m, v2, lB+45284, b+16)
	a = m.M
	ag = lA
	goto b
f1:
	lC = 104833
	goto f2
fW:
	lL = m.T0[dN].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = lL
	v7 = m.G1
	if lL == 0 {
		g2 = 1
		g3 = v7 + 104833
		goto aW
	}
	lM = m.T0[dN].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = lM
	v8 = m.G1
	if lM == 0 {
		g2 = 2
		g3 = v8 + 21920
		goto aW
	}
	v9 = m.T0[dN].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	wa = Fn4560(m, v9, 3)
	a = m.M
	if wa < 0 {
		ag = dM
		goto b
	}
	lN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < lN {
		goto cE
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = lO
	if lO != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	v = fW
	goto fk
h:
	goto fw
fm:
	fX = m.Env.PyObject_GetIter(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fX
	l4 = 690
	if fX == 0 {
		bZ = bG
		b0 = bH
		b1 = l4
		goto h
	}
	wd = *(*int32)(unsafe.Add(a, uint32(fX)+4))
	l5 = *(*int32)(unsafe.Add(a, uint32(wd)+112))
	if l5 == 0 {
		bZ = bG
		b0 = bH
		b1 = l4
		goto h
	}
	fY = -1
	dO = l5
	goto cn
v:
	mb = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < mb {
		goto cF
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = mc
	if mc != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
cF:
	md = *(*int32)(unsafe.Add(a, uint32(h)+4))
	wk = m.G32
	if md == wk {
		goto f3
	}
	wl = m.G31
	if md != wl {
		goto f4
	}
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	me = 0
	mf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < mf {
		f4 = me
		dQ = me
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = mf + 1
	mg = 0
	f4 = mg
	dQ = mg
cG:
	R = y
	C = i
	S = f4
x:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dQ != 0 {
		goto f5
	}
	wn = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	wo = m.G32
	mj = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if wn != wo {
		goto f6
	}
	if mj <= S {
		goto y
	}
	wp = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(wp+S<<2)))
	mk = *(*int32)(unsafe.Add(a, uint32(f5)))
	if mk < 1073741824 {
		f7 = f5
		mm = mk
		goto cH
	}
	dR = f5
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dR
	T = dR
	cL = S + 1
f7:
	if R == 0 {
		goto aZ
	}
	mq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < mq {
		goto aZ
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = mr
	if mr != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aZ:
	ms = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ms
	mt = m.G1
	wt = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[388])))
	f9 = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[389])))
	wu = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	cM = m.Env.X_PyDict_GetItem_KnownHash(m, wt, f9, wu)
	a = m.M
	if cM == ms {
		goto f8
	}
	mu = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < mu {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = mu + 1
f9:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cM
	ba = cM
ga:
	wy = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[393])))
	wz = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	mx = *(*int32)(unsafe.Add(a, uint32(wz)+72))
	if mx == 0 {
		goto gb
	}
	wA = m.T0[mx].(func(*base.Module, int32, int32) int32)(m, ba, mw)
	a = m.M
	E = wA
gc:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	my = 699
	if E != 0 {
		goto gd
	}
	k = C
	l = T
	n = c
	o = my
	p = v
	q = d
	r = e
	s = f
	t = h
	u = g
	goto a
fn:
	f2 = m.T0[dO].(func(*base.Module, int32) int32)(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f2
	if f2 != 0 {
		w = f2
		aE = B
		goto fp
	}
	ma = m.Env.PyErr_Occurred(m)
	a = m.M
	if ma == 0 {
		goto v
	}
	wh = m.G23
	wi = *(*int32)(unsafe.Add(a, uint32(wh)))
	wj = Fn4390(m, ma, wi)
	a = m.M
	if wj != 0 {
		goto ge
	}
	bZ = y
	b0 = i
	b1 = 690
	goto h
co:
	*(*int32)(unsafe.Add(a, uint32(f1))) = l9 + 1
	dP = f1
	goto cp
fo:
	if l6 <= B {
		goto v
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aw+B<<2+16)))
	l8 = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < l8 {
		dP = f0
		goto cp
	}
	f1 = f0
	l9 = l8
	goto co
ge:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
f4:
	f3 = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f3
	mh = 698
	if f3 == 0 {
		bZ = y
		b0 = i
		b1 = mh
		goto h
	}
	wm = *(*int32)(unsafe.Add(a, uint32(f3)+4))
	mi = *(*int32)(unsafe.Add(a, uint32(wm)+112))
	if mi == 0 {
		bZ = y
		b0 = i
		b1 = mh
		goto h
	}
	f4 = -1
	dQ = mi
	goto cG
y:
	mo = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < mo {
		goto cJ
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = mp
	if mp != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bG = R
	bH = C
	a3 = v
	a4 = g
	a5 = h
	a6 = lr
	goto fb
f5:
	f8 = m.T0[dQ].(func(*base.Module, int32) int32)(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f8
	if f8 != 0 {
		T = f8
		cL = S
		goto f7
	}
	mn = m.Env.PyErr_Occurred(m)
	a = m.M
	if mn == 0 {
		goto y
	}
	wq = m.G23
	wr = *(*int32)(unsafe.Add(a, uint32(wq)))
	ws = Fn4390(m, mn, wr)
	a = m.M
	if ws != 0 {
		goto gf
	}
	bZ = R
	b0 = C
	b1 = 698
	goto h
cH:
	*(*int32)(unsafe.Add(a, uint32(f7))) = mm + 1
	dR = f7
	goto cI
f6:
	if mj <= S {
		goto y
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(ax+S<<2+16)))
	ml = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < ml {
		dR = f6
		goto cI
	}
	f7 = f6
	mm = ml
	goto cH
gf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
f8:
	mv = m.Env.PyErr_Occurred(m)
	a = m.M
	if mv == 0 {
		goto cK
	}
	wv = m.G16
	ww = *(*int32)(unsafe.Add(a, uint32(wv)))
	wx = m.Env.PyErr_GivenExceptionMatches(m, mv, ww)
	a = m.M
	if wx != 0 {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
gh:
	k = C
	l = T
	n = c
	o = 699
	p = v
	q = d
	r = e
	s = f
	t = h
	u = g
	goto a
cK:
	ga = Fn4370(m, f9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ga
	if ga != 0 {
		ba = ga
		goto ga
	}
	goto gh
gg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cK
gb:
	wB = m.Env.PyObject_GetAttr(m, ba, mw)
	a = m.M
	E = wB
	goto gc
gd:
	mz = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < mz {
		goto cL
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = mA
	if mA != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	mB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < mB {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = mB + 1
gi:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	wC = m.G1
	wD = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	ad = m.Env.PyObject_VectorcallMethod(m, wD, b+48, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ad
	mC = *(*int32)(unsafe.Add(a, uint32(E)))
	if mC < 1073741824 {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if ad != 0 {
		goto gk
	}
	k = C
	l = T
	n = c
	o = my
	p = v
	q = d
	r = e
	s = f
	t = h
	u = g
	goto a
gj:
	gb = mC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gb
	if gb == 0 {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	mE = gb
gm:
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = mF
	if mF != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto a0
gl:
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	mD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < mD {
		goto a0
	}
	mE = mD
	goto gm
gk:
	if C == 0 {
		goto a1
	}
	mG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < mG {
		goto a1
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = mH
	if mH != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ay = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	wE = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	gc = wE
gn:
	bb = *(*int32)(unsafe.Add(a, uint32(gc)))
	if bb == 0 {
		goto gp
	}
	wF = m.G5
	if bb != wF {
		goto gq
	}
gp:
	mI = *(*int32)(unsafe.Add(a, uint32(gc)+4))
	if mI != 0 {
		gc = mI
		goto gn
	}
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gd
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gd
	bO = gd
gr:
	mL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = mL
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bO
	mM = m.G1
	wH = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[388])))
	gf = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[389])))
	wI = *(*int32)(unsafe.Add(a, uint32(gf)+12))
	cN = m.Env.X_PyDict_GetItem_KnownHash(m, wH, gf, wI)
	a = m.M
	if cN == mL {
		goto gs
	}
	mN = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < mN {
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = mN + 1
gt:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cN
	bc = cN
gu:
	wM = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[403])))
	wN = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	mQ = *(*int32)(unsafe.Add(a, uint32(wN)+72))
	if mQ == 0 {
		goto gv
	}
	wO = m.T0[mQ].(func(*base.Module, int32, int32) int32)(m, bc, mP)
	a = m.M
	U = wO
gw:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	if U == 0 {
		goto l
	}
	mR = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < mR {
		goto cM
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = mS
	if mS != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
cM:
	mT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = mT
	wQ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	wR = m.G21
	if wQ == wR {
		goto gx
	}
	az = mT
	bd = U
	dS = -2147483647
	dT = cq
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	mY = 0
	cO = Fn4371(m, bd, dT, dS, mY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cO
	if az == mY {
		goto a3
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < mZ {
		goto a3
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = m0
	if m0 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	m1 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < m1 {
		goto cN
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = m2
	if m2 != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
cN:
	m3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = m3
	if cO == m3 {
		goto gy
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < m4 {
		goto cO
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = m5
	if m5 != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
cO:
	m6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = m6
	dU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dU == m6 {
		goto a4
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < m7 {
		goto a4
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = m8
	if m8 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
a4:
	m9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = m9
	dV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dV == m9 {
		goto a5
	}
	na = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < na {
		goto a5
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = nb
	if nb != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
a5:
	nc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = nc
	if bO == nc {
		goto a6
	}
	nd = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < nd {
		goto a6
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ne
	if ne != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
cP:
	R = T
	C = ad
	S = cL
	goto x
gq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bb
	mJ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < mJ {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = mJ + 1
gz:
	ge = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ge
	mK = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < mK {
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(ge))) = mK + 1
gA:
	wG = m.Env.PyException_GetTraceback(m, bb)
	a = m.M
	bO = wG
	goto gr
m:
	nk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = nk
	dY = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dY == nk {
		goto a7
	}
	nl = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < nl {
		goto a7
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = nm
	if nm != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
a7:
	nn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = nn
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dZ == nn {
		goto a8
	}
	no = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < no {
		goto a8
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = np
	if np != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
a8:
	nq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = nq
	nr = *(*int32)(unsafe.Add(a, uint32(ay)+88))
	wS = m.G63
	gj = 701
	if nr == nq {
		d5 = gj
		goto z
	}
	be = *(*int32)(unsafe.Add(a, uint32(nr)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(wS)))
	if be == aA {
		goto a9
	}
	wT = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	ns = *(*int32)(unsafe.Add(a, uint32(wT)+84))
	if ns&67108864 == 0 {
		goto gB
	}
	wU = Fn4368(m, be, aA)
	a = m.M
	gn = wU
cQ:
	if gn == 0 {
		goto ba
	}
a9:
	nx = m.G1
	Fn4346(m, nx+62240, 701, nx+2225)
	a = m.M
	Fn4347(m, ay, b+124, b+96, b+92)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ny = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < ny {
		goto cR
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = nz
	if nz != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	gq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	nA = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < nA {
		goto cS
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = nB
	if nB != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
cS:
	nC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = nC
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if d0 == nC {
		goto bb
	}
	nD = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < nD {
		goto bb
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = nE
	if nE != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
bb:
	nF = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	d1 = *(*int32)(unsafe.Add(a, uint32(nF)))
	w2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(nF))) = w2
	nG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = nG
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if d1 == nG {
		goto bc
	}
	nH = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < nH {
		goto bc
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = nI
	if nI != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
bc:
	if d3 == 0 {
		goto bd
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < nJ {
		goto bd
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = nK
	if nK != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
bd:
	if d2 == 0 {
		R = T
		C = ad
		S = cL
		goto x
	}
	nL = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < nL {
		R = T
		C = ad
		S = cL
		goto x
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = nM
	if nM != 0 {
		R = T
		C = ad
		S = cL
		goto x
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
	goto cP
l:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	goto m
cT:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dX == 0 {
		goto l
	}
	ni = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < ni {
		goto l
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = nj
	if nj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
	goto l
gs:
	mO = m.Env.PyErr_Occurred(m)
	a = m.M
	if mO == 0 {
		goto cU
	}
	wJ = m.G16
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)))
	wL = m.Env.PyErr_GivenExceptionMatches(m, mO, wK)
	a = m.M
	if wL != 0 {
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto cT
cU:
	gg = Fn4370(m, gf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gg
	if gg == 0 {
		goto cT
	}
	bc = gg
	goto gu
gC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cU
gv:
	wP = m.Env.PyObject_GetAttr(m, bc, mP)
	a = m.M
	U = wP
	goto gw
gx:
	bP = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(U)+8))
	mU = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < mU {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = mU + 1
gD:
	mV = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < mV {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = mV + 1
gE:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bQ
	gh = 2
	gi = b + 48
	mW = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < mW {
		az = bP
		bd = bQ
		dS = gh
		dT = gi
		goto a2
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = mX
	if mX != 0 {
		az = bP
		bd = bQ
		dS = gh
		dT = gi
		goto a2
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	az = bP
	bd = bQ
	dS = gh
	dT = gi
	goto a2
gy:
	nf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = nf
	dW = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dW == nf {
		goto m
	}
	ng = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < ng {
		goto m
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = nh
	if nh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
	goto m
gF:
	oh = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < oh {
		goto cV
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = oi
	if oi != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	oj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < oj {
		goto cW
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ok
	if ok != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
cW:
	xv = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn4328(m, xv)
	a = m.M
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gA
	Fn4328(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gA
	xw = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn4328(m, xw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gA
	xx = *(*int32)(unsafe.Add(a, uint32(b)+108))
	xy = *(*int32)(unsafe.Add(a, uint32(b)+112))
	xz = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn4348(m, ay, xx, xy, xz)
	a = m.M
	goto cP
z:
	xs = *(*int32)(unsafe.Add(a, uint32(b)+108))
	xt = *(*int32)(unsafe.Add(a, uint32(b)+112))
	xu = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn4348(m, ay, xs, xt, xu)
	a = m.M
	k = ad
	l = T
	n = c
	o = d5
	p = v
	q = d
	r = e
	s = f
	t = h
	u = g
	goto a
ba:
	w3 = m.G55
	nN = *(*int32)(unsafe.Add(a, uint32(ay)+88))
	if nN == 0 {
		d5 = gj
		goto z
	}
	aB = *(*int32)(unsafe.Add(a, uint32(nN)+4))
	V = *(*int32)(unsafe.Add(a, uint32(w3)))
	if aB == V {
		goto gG
	}
	w4 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	nO = *(*int32)(unsafe.Add(a, uint32(w4)+84))
	if nO&67108864 == 0 {
		goto gH
	}
	w5 = Fn4368(m, aB, V)
	a = m.M
	gv = w5
cX:
	if gv == 0 {
		d5 = gj
		goto z
	}
gG:
	nV = m.G1
	Fn4346(m, nV+62240, 701, nV+2225)
	a = m.M
	Fn4347(m, ay, b+92, b+96, b+124)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+96))
	nW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < nW {
		goto gI
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = nW + 1
gI:
	gw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	nX = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < nX {
		X = gw
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(gw))) = nX + 1
	xc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = xc
gJ:
	xd = m.G1
	xe = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[389])))
	aC = Fn4350(m, xe)
	a = m.M
	if aC == 0 {
		oc = X
		goto gK
	}
	xf = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[403])))
	xg = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	nZ = *(*int32)(unsafe.Add(a, uint32(xg)+72))
	if nZ == 0 {
		goto gL
	}
	xh = m.T0[nZ].(func(*base.Module, int32, int32) int32)(m, aC, nY)
	a = m.M
	bR = xh
gM:
	if bR == 0 {
		od = X
		oe = aC
		goto gN
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < n0 {
		goto cY
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = n1
	if n1 != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
cY:
	xj = *(*int32)(unsafe.Add(a, uint32(X)+4))
	xk = m.G21
	if xj == xk {
		goto gO
	}
	cQ = X
	n6 = -2147483645
	gz = 0
	n7 = bw
gP:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gz
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bR
	cR = Fn4371(m, cQ, n7, n6, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cR
	Fn4328(m, gz)
	a = m.M
	n8 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < n8 {
		goto cZ
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = n9
	if n9 != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
cZ:
	oa = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < oa {
		goto c0
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ob
	if ob != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
c0:
	if cR != 0 {
		goto gF
	}
	oc = 0
gK:
	od = oc
	oe = 0
gN:
	d4 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	Fn4328(m, oe)
	a = m.M
	Fn4328(m, aD)
	a = m.M
	Fn4328(m, od)
	a = m.M
	xl = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn4328(m, xl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	Fn4496(m, d4, b+80, b+84, b+88)
	a = m.M
	Fn4347(m, d4, b+68, b+72, b+76)
	a = m.M
	of = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < of {
		goto c1
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = og
	if og != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
c1:
	xm = *(*int32)(unsafe.Add(a, uint32(b)+80))
	xn = *(*int32)(unsafe.Add(a, uint32(b)+84))
	xo = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn4348(m, d4, xm, xn, xo)
	a = m.M
	xp = *(*int32)(unsafe.Add(a, uint32(b)+68))
	xq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	xr = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4391(m, d4, xp, xq, xr)
	a = m.M
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bS
	d5 = 705
	goto z
gB:
	wV = *(*int32)(unsafe.Add(a, uint32(be)+4))
	wW = *(*int32)(unsafe.Add(a, uint32(wV)+84))
	if -1 < wW {
		goto A
	}
	if -1 < ns {
		goto A
	}
	wX = *(*int32)(unsafe.Add(a, uint32(be)+84))
	if wX&1073741824 == 0 {
		goto A
	}
	wY = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+87)))
	if wY&64 == 0 {
		goto A
	}
	gk = *(*int32)(unsafe.Add(a, uint32(be)+172))
	if gk == 0 {
		goto gQ
	}
	nt = *(*int32)(unsafe.Add(a, uint32(gk)+8))
	if nt < 1 {
		goto ba
	}
	gl = gk + 16
	nu = nt
gR:
	wZ = *(*int32)(unsafe.Add(a, uint32(gl)))
	if wZ == aA {
		goto a9
	}
	nv = nu + -1
	if nv == 0 {
		goto ba
	}
	gl = gl + 4
	nu = nv
	goto gR
A:
	w1 = m.Env.PyErr_GivenExceptionMatches(m, be, aA)
	a = m.M
	gn = w1
	goto cQ
gQ:
	gm = be
gS:
	if gm == 0 {
		goto gT
	}
	nw = *(*int32)(unsafe.Add(a, uint32(gm)+128))
	if nw != aA {
		gm = nw
		goto gS
	}
	goto a9
gT:
	w0 = m.G18
	gn = base.B2i32(aA == w0)
	goto cQ
gH:
	w6 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)+84))
	if -1 < w7 {
		goto B
	}
	if -1 < nO {
		goto B
	}
	w8 = *(*int32)(unsafe.Add(a, uint32(aB)+84))
	if w8&1073741824 == 0 {
		goto B
	}
	w9 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+87)))
	if w9&64 == 0 {
		goto B
	}
	nP = 1
	if aB == V {
		cP = nP
		goto n
	}
	gr = *(*int32)(unsafe.Add(a, uint32(aB)+172))
	if gr == 0 {
		goto gU
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(gr)+8))
	if 1 <= nQ {
		goto gV
	}
	nU = 0
gW:
	gv = nU
	goto cX
B:
	xb = m.Env.PyErr_GivenExceptionMatches(m, aB, V)
	a = m.M
	gv = xb
	goto cX
n:
	nU = cP
	goto gW
gU:
	gu = aB
gX:
	if gu == 0 {
		goto gY
	}
	nT = *(*int32)(unsafe.Add(a, uint32(gu)+128))
	if nT != V {
		gu = nT
		goto gX
	}
	cP = nP
	goto n
gV:
	gs = gr + 16
	gt = nQ + -1
gZ:
	nR = *(*int32)(unsafe.Add(a, uint32(gs)))
	nS = base.B2i32(nR == V)
	if nR == V {
		cP = nS
		goto n
	}
	if gt != 0 {
		gs = gs + 4
		gt = gt + -1
		goto gZ
	}
	cP = nS
	goto n
gY:
	xa = m.G18
	cP = base.B2i32(V == xa)
	goto n
gL:
	xi = m.Env.PyObject_GetAttr(m, aC, nY)
	a = m.M
	bR = xi
	goto gM
gO:
	gx = *(*int32)(unsafe.Add(a, uint32(X)+8))
	gy = *(*int32)(unsafe.Add(a, uint32(X)+12))
	n2 = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < n2 {
		goto g0
	}
	*(*int32)(unsafe.Add(a, uint32(gy))) = n2 + 1
g0:
	n3 = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < n3 {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(gx))) = n3 + 1
g1:
	n4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < n4 {
		goto c2
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = n5
	if n5 != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
c2:
	cQ = gx
	n6 = 4
	gz = gy
	n7 = b + 48
	goto gP
fq:
	oq = m.Env.PyErr_Occurred(m)
	a = m.M
	if oq == 0 {
		goto c3
	}
	xC = m.G16
	xD = *(*int32)(unsafe.Add(a, uint32(xC)))
	xE = m.Env.PyErr_GivenExceptionMatches(m, oq, xD)
	a = m.M
	if xE != 0 {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
g3:
	k = i
	l = w
	n = c
	o = 691
	p = v
	q = d
	r = e
	s = f
	t = h
	u = g
	goto a
c3:
	gC = Fn4370(m, gB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gC
	if gC != 0 {
		bf = gC
		goto fs
	}
	goto g3
g2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c3
ft:
	xI = m.Env.PyObject_GetAttr(m, bf, or)
	a = m.M
	F = xI
	goto fu
fv:
	ou = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ou {
		goto c4
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = ov
	if ov != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ow = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ow {
		goto g4
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ow + 1
g4:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	xJ = m.G1
	xK = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F
	z = m.Env.PyObject_VectorcallMethod(m, xK, b+48, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = z
	ox = *(*int32)(unsafe.Add(a, uint32(F)))
	if ox < 1073741824 {
		goto g5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
be:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	if z != 0 {
		goto g6
	}
	k = i
	l = w
	n = c
	o = ot
	p = v
	q = d
	r = e
	s = f
	t = h
	u = g
	goto a
g5:
	gD = ox + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gD
	if gD == 0 {
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	oz = gD
g8:
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = oA
	if oA != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto be
g7:
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	oy = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < oy {
		goto be
	}
	oz = oy
	goto g8
g6:
	if i == 0 {
		goto bf
	}
	oB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < oB {
		goto bf
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = oC
	if oC != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	aF = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	xL = *(*int32)(unsafe.Add(a, uint32(aF)+92))
	gE = xL
g9:
	bg = *(*int32)(unsafe.Add(a, uint32(gE)))
	if bg == 0 {
		goto ha
	}
	xM = m.G5
	if bg != xM {
		goto hb
	}
ha:
	oD = *(*int32)(unsafe.Add(a, uint32(gE)+4))
	if oD != 0 {
		gE = oD
		goto g9
	}
	gF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gF
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gF
	bT = gF
hc:
	oG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = oG
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bT
	oH = m.G1
	xO = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[388])))
	gH = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[389])))
	xP = *(*int32)(unsafe.Add(a, uint32(gH)+12))
	cT = m.Env.X_PyDict_GetItem_KnownHash(m, xO, gH, xP)
	a = m.M
	if cT == oG {
		goto hd
	}
	oI = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < oI {
		goto he
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = oI + 1
he:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cT
	bh = cT
hf:
	xT = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[401])))
	xU = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	oL = *(*int32)(unsafe.Add(a, uint32(xU)+72))
	if oL == 0 {
		goto hg
	}
	xV = m.T0[oL].(func(*base.Module, int32, int32) int32)(m, bh, oK)
	a = m.M
	Y = xV
hh:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Y
	if Y == 0 {
		goto o
	}
	oM = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < oM {
		goto c5
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = oN
	if oN != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
c5:
	oO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = oO
	xX = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	xY = m.G21
	if xX == xY {
		goto hi
	}
	aG = oO
	bi = Y
	d6 = -2147483647
	d7 = cq
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aG
	oT = 0
	xZ = Fn4371(m, bi, d7, d6, oT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = xZ
	if aG == oT {
		goto bh
	}
	oU = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < oU {
		goto bh
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = oV
	if oV != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	oW = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < oW {
		goto c6
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = oX
	if oX != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
c6:
	oY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = oY
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if d8 == oY {
		goto hj
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < oZ {
		goto c7
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = o0
	if o0 != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
c7:
	o1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o1
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if d9 == o1 {
		goto bi
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < o2 {
		goto bi
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = o3
	if o3 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
bi:
	o4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o4
	ea = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ea == o4 {
		goto bj
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < o5 {
		goto bj
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = o6
	if o6 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
bj:
	o7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o7
	if bT == o7 {
		goto bk
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < o8 {
		goto bk
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = o9
	if o9 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
c8:
	y = w
	i = z
	B = aE
	goto e
hb:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bg
	oE = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < oE {
		goto hk
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = oE + 1
hk:
	gG = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gG
	oF = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < oF {
		goto hl
	}
	*(*int32)(unsafe.Add(a, uint32(gG))) = oF + 1
hl:
	xN = m.Env.PyException_GetTraceback(m, bg)
	a = m.M
	bT = xN
	goto hc
p:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gL
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gL
	ed = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ed == gL {
		goto bl
	}
	pf = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < pf {
		goto bl
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = pg
	if pg != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
bl:
	ph = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ph
	pi = *(*int32)(unsafe.Add(a, uint32(aF)+88))
	x0 = m.G63
	cU = 693
	if pi == ph {
		af = cU
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(pi)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(x0)))
	if bj == aH {
		goto bm
	}
	x1 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	pj = *(*int32)(unsafe.Add(a, uint32(x1)+84))
	if pj&67108864 == 0 {
		goto hm
	}
	x2 = Fn4368(m, bj, aH)
	a = m.M
	gP = x2
c9:
	if gP == 0 {
		goto bn
	}
bm:
	po = m.G1
	Fn4346(m, po+62240, 693, po+2225)
	a = m.M
	Fn4347(m, aF, b+124, b+120, b+96)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	pp = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < pp {
		goto da
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(gQ))) = pq
	if pq != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, gQ)
	a = m.M
da:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	gR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	pr = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < pr {
		goto db
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = ps
	if ps != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, gR)
	a = m.M
db:
	pt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = pt
	ee = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ee == pt {
		goto bo
	}
	pu = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < pu {
		goto bo
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = pv
	if pv != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
bo:
	pw = *(*int32)(unsafe.Add(a, uint32(aF)+92))
	ef = *(*int32)(unsafe.Add(a, uint32(pw)))
	ya = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(pw))) = ya
	px = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = px
	eg = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ef == px {
		goto bp
	}
	py = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < py {
		goto bp
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = pz
	if pz != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
bp:
	if eh == 0 {
		goto bq
	}
	pA = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < pA {
		goto bq
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = pB
	if pB != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
bq:
	if eg == 0 {
		y = w
		i = z
		B = aE
		goto e
	}
	pC = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < pC {
		y = w
		i = z
		B = aE
		goto e
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = pD
	if pD != 0 {
		y = w
		i = z
		B = aE
		goto e
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
	goto c8
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	goto p
hd:
	oJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if oJ == 0 {
		goto hn
	}
	xQ = m.G16
	xR = *(*int32)(unsafe.Add(a, uint32(xQ)))
	xS = m.Env.PyErr_GivenExceptionMatches(m, oJ, xR)
	a = m.M
	if xS == 0 {
		goto dc
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hn:
	gI = Fn4370(m, gH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gI
	if gI == 0 {
		goto dc
	}
	bh = gI
	goto hf
hg:
	xW = m.Env.PyObject_GetAttr(m, bh, oK)
	a = m.M
	Y = xW
	goto hh
o:
	pc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = pc
	ec = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ec == pc {
		goto p
	}
	pd = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < pd {
		goto p
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = pe
	if pe != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
	goto p
hi:
	bU = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	oP = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < oP {
		goto ho
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = oP + 1
ho:
	oQ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < oQ {
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = oQ + 1
hp:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bV
	gJ = 2
	gK = b + 48
	oR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < oR {
		aG = bU
		bi = bV
		d6 = gJ
		d7 = gK
		goto bg
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = oS
	if oS != 0 {
		aG = bU
		bi = bV
		d6 = gJ
		d7 = gK
		goto bg
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	aG = bU
	bi = bV
	d6 = gJ
	d7 = gK
	goto bg
hj:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if eb == 0 {
		goto o
	}
	pa = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < pa {
		goto o
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = pb
	if pb != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
	goto o
i:
	qu = *(*int32)(unsafe.Add(a, uint32(aF)+92))
	eo = *(*int32)(unsafe.Add(a, uint32(qu)))
	yF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(qu))) = yF
	ep = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if eo == 0 {
		goto br
	}
	qv = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < qv {
		goto br
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = qw
	if qw != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
br:
	if eq == 0 {
		goto bs
	}
	qx = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < qx {
		goto bs
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = qy
	if qy != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
bs:
	if ep == 0 {
		k = z
		l = w
		n = c
		o = af
		p = v
		q = d
		r = e
		s = f
		t = h
		u = g
		goto a
	}
	qz = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < qz {
		k = z
		l = w
		n = c
		o = af
		p = v
		q = d
		r = e
		s = f
		t = h
		u = g
		goto a
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = qA
	if qA != 0 {
		k = z
		l = w
		n = c
		o = af
		p = v
		q = d
		r = e
		s = f
		t = h
		u = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
	k = z
	l = w
	n = c
	o = af
	p = v
	q = d
	r = e
	s = f
	t = h
	u = g
	goto a
bn:
	yb = m.G55
	pE = *(*int32)(unsafe.Add(a, uint32(aF)+88))
	if pE == 0 {
		af = cU
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(pE)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(yb)))
	if bk == aI {
		goto bt
	}
	yc = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	pF = *(*int32)(unsafe.Add(a, uint32(yc)+84))
	if pF&67108864 == 0 {
		goto hq
	}
	yd = Fn4368(m, bk, aI)
	a = m.M
	gV = yd
dd:
	if gV == 0 {
		af = cU
		goto i
	}
bt:
	pK = m.G1
	Fn4346(m, pK+62240, 693, pK+2225)
	a = m.M
	Fn4347(m, aF, b+96, b+120, b+124)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+120))
	pL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < pL {
		goto hr
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = pL + 1
hr:
	gW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	pM = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < pM {
		Z = gW
		goto hs
	}
	*(*int32)(unsafe.Add(a, uint32(gW))) = pM + 1
	yl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = yl
hs:
	pN = m.G1
	ym = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[388])))
	gX = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[389])))
	yn = *(*int32)(unsafe.Add(a, uint32(gX)+12))
	cV = m.Env.X_PyDict_GetItem_KnownHash(m, ym, gX, yn)
	a = m.M
	if cV == 0 {
		goto ht
	}
	pO = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < pO {
		ae = cV
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = pO + 1
	ae = cV
de:
	yr = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(yr)+uint32(_consts[401])))
	ys = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	pS = *(*int32)(unsafe.Add(a, uint32(ys)+72))
	if pS == 0 {
		goto hu
	}
	yt = m.T0[pS].(func(*base.Module, int32, int32) int32)(m, ae, pR)
	a = m.M
	bW = yt
hv:
	if bW == 0 {
		g0 = ae
		g1 = Z
		goto df
	}
	pT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < pT {
		goto dg
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = pU
	if pU != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
dg:
	yv = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	yw = m.G21
	if yv == yw {
		goto hw
	}
	bX = 0
	cW = Z
	pZ = -2147483645
	p0 = bw
hx:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bX
	p1 = 0
	cX = Fn4371(m, cW, p0, pZ, p1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cX
	if bX == p1 {
		goto bu
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < p2 {
		goto bu
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = p3
	if p3 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bu:
	p4 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < p4 {
		goto dh
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = p5
	if p5 != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
dh:
	p6 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < p6 {
		goto di
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = p7
	if p7 != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
di:
	if cX != 0 {
		goto hy
	}
	p8 = 0
	g0 = p8
	g1 = p8
df:
	en = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	Fn4328(m, g1)
	a = m.M
	yy = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn4328(m, yy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ
	Fn4328(m, g0)
	a = m.M
	Fn4328(m, aJ)
	a = m.M
	Fn4496(m, en, b+76, b+72, b+68)
	a = m.M
	Fn4347(m, en, b+88, b+84, b+80)
	a = m.M
	qs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < qs {
		goto dj
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = qt
	if qt != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
dj:
	yz = *(*int32)(unsafe.Add(a, uint32(b)+76))
	yA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	yB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4348(m, en, yz, yA, yB)
	a = m.M
	yC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	yD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	yE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn4391(m, en, yC, yD, yE)
	a = m.M
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bY
	af = 697
	goto i
hm:
	x3 = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)+84))
	if -1 < x4 {
		goto C
	}
	if -1 < pj {
		goto C
	}
	x5 = *(*int32)(unsafe.Add(a, uint32(bj)+84))
	if x5&1073741824 == 0 {
		goto C
	}
	x6 = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+87)))
	if x6&64 == 0 {
		goto C
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bj)+172))
	if gM == 0 {
		goto hz
	}
	pk = *(*int32)(unsafe.Add(a, uint32(gM)+8))
	if pk < 1 {
		goto bn
	}
	gN = gM + 16
	pl = pk
hA:
	x7 = *(*int32)(unsafe.Add(a, uint32(gN)))
	if x7 == aH {
		goto bm
	}
	pm = pl + -1
	if pm == 0 {
		goto bn
	}
	gN = gN + 4
	pl = pm
	goto hA
C:
	x9 = m.Env.PyErr_GivenExceptionMatches(m, bj, aH)
	a = m.M
	gP = x9
	goto c9
hz:
	gO = bj
hB:
	if gO == 0 {
		goto hC
	}
	pn = *(*int32)(unsafe.Add(a, uint32(gO)+128))
	if pn != aH {
		gO = pn
		goto hB
	}
	goto bm
hC:
	x8 = m.G18
	gP = base.B2i32(aH == x8)
	goto c9
hq:
	ye = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	yf = *(*int32)(unsafe.Add(a, uint32(ye)+84))
	if -1 < yf {
		goto D
	}
	if -1 < pF {
		goto D
	}
	yg = *(*int32)(unsafe.Add(a, uint32(bk)+84))
	if yg&1073741824 == 0 {
		goto D
	}
	yh = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+87)))
	if yh&64 == 0 {
		goto D
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bk)+172))
	if gS == 0 {
		goto hD
	}
	pG = *(*int32)(unsafe.Add(a, uint32(gS)+8))
	if pG < 1 {
		af = cU
		goto i
	}
	gT = gS + 16
	pH = pG
hE:
	yi = *(*int32)(unsafe.Add(a, uint32(gT)))
	if yi == aI {
		goto bt
	}
	pI = pH + -1
	if pI == 0 {
		af = cU
		goto i
	}
	gT = gT + 4
	pH = pI
	goto hE
D:
	yk = m.Env.PyErr_GivenExceptionMatches(m, bk, aI)
	a = m.M
	gV = yk
	goto dd
hD:
	gU = bk
hF:
	if gU == 0 {
		goto hG
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(gU)+128))
	if pJ != aI {
		gU = pJ
		goto hF
	}
	goto bt
hG:
	yj = m.G18
	gV = base.B2i32(aI == yj)
	goto dd
dk:
	g0 = 0
	g1 = Z
	goto df
ht:
	pP = m.Env.PyErr_Occurred(m)
	a = m.M
	if pP == 0 {
		goto hH
	}
	yo = m.G16
	yp = *(*int32)(unsafe.Add(a, uint32(yo)))
	yq = m.Env.PyErr_GivenExceptionMatches(m, pP, yp)
	a = m.M
	if yq == 0 {
		goto dk
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hH:
	pQ = Fn4370(m, gX)
	a = m.M
	if pQ == 0 {
		goto dk
	}
	ae = pQ
	goto de
hu:
	yu = m.Env.PyObject_GetAttr(m, ae, pR)
	a = m.M
	bW = yu
	goto hv
hw:
	gY = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	gZ = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	pV = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < pV {
		goto hI
	}
	*(*int32)(unsafe.Add(a, uint32(gZ))) = pV + 1
hI:
	pW = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < pW {
		goto hJ
	}
	*(*int32)(unsafe.Add(a, uint32(gY))) = pW + 1
hJ:
	pX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < pX {
		goto dl
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = pY
	if pY != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
dl:
	bX = gZ
	cW = gY
	pZ = 4
	p0 = b + 48
	goto hx
hy:
	p9 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < p9 {
		goto dm
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = qa
	if qa != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	qb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < qb {
		goto dn
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = qc
	if qc != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
dn:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ei == 0 {
		goto bv
	}
	qd = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < qd {
		goto bv
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = qe
	if qe != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	qf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < qf {
		goto do
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = qg
	if qg != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
do:
	qh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = qh
	ej = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ej == qh {
		goto bw
	}
	qi = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < qi {
		goto bw
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = qj
	if qj != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
bw:
	qk = *(*int32)(unsafe.Add(a, uint32(aF)+92))
	ek = *(*int32)(unsafe.Add(a, uint32(qk)))
	yx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(qk))) = yx
	ql = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ql
	el = *(*int32)(unsafe.Add(a, uint32(b)+108))
	em = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ek == ql {
		goto bx
	}
	qm = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < qm {
		goto bx
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = qn
	if qn != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
bx:
	if em == 0 {
		goto by
	}
	qo = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < qo {
		goto by
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = qp
	if qp != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
by:
	if el == 0 {
		y = w
		i = z
		B = aE
		goto e
	}
	qq = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < qq {
		y = w
		i = z
		B = aE
		goto e
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = qr
	if qr != 0 {
		y = w
		i = z
		B = aE
		goto e
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
	goto c8
d5:
	yO = m.Env.PyObject_GetAttr(m, aK, qD)
	a = m.M
	ah = yO
	goto d6
d7:
	yS = m.Env.PyObject_GetAttr(m, ah, qH)
	a = m.M
	bn = yS
	goto d8
d9:
	qJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < qJ {
		goto dp
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = qK
	if qK != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
dp:
	yT = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	yU = m.G21
	if yT == yU {
		goto hK
	}
	aL = 0
	bo = ac
	es = -2147483645
	et = bw
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL
	qP = 0
	c0 = Fn4371(m, bo, et, es, qP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c0
	if aL == qP {
		goto bA
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < qQ {
		goto bA
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = qR
	if qR != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bA:
	qS = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < qS {
		goto dq
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = qT
	if qT != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	qU = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < qU {
		goto dr
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = qV
	if qV != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if c0 != 0 {
		goto hL
	}
	yV = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b4 = yV
	b5 = 0
	goto bQ
hK:
	b2 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	qL = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < qL {
		goto hM
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = qL + 1
hM:
	qM = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < qM {
		goto hN
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = qM + 1
hN:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b2
	g4 = 4
	g5 = b + 48
	qN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < qN {
		aL = cZ
		bo = b2
		es = g4
		et = g5
		goto bz
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = qO
	if qO != 0 {
		aL = cZ
		bo = b2
		es = g4
		et = g5
		goto bz
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	aL = cZ
	bo = b2
	es = g4
	et = g5
	goto bz
hL:
	qW = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < qW {
		goto ds
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = qX
	if qX != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	yW = m.G5
	qY = *(*int32)(unsafe.Add(a, uint32(yW)))
	if 1073741823 < qY {
		goto hO
	}
	yX = m.G5
	*(*int32)(unsafe.Add(a, uint32(yX))) = qY + 1
hO:
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	qZ = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < qZ {
		goto dt
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(g6))) = q0
	if q0 != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, g6)
	a = m.M
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	q1 = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < q1 {
		goto du
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = q2
	if q2 != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
du:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	q3 = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < q3 {
		goto dv
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(g8))) = q4
	if q4 != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	q5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < q5 {
		goto dw
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = q6
	if q6 != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
dw:
	q7 = *(*int32)(unsafe.Add(a, uint32(ct)+92))
	eu = *(*int32)(unsafe.Add(a, uint32(q7)))
	yY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(q7))) = yY
	q8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q8
	ev = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if eu == q8 {
		goto bB
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < q9 {
		goto bB
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = ra
	if ra != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
bB:
	if ew == 0 {
		goto bC
	}
	rb = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < rb {
		goto bC
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = rc
	if rc != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
bC:
	rd = 0
	yZ = m.G5
	if ev == rd {
		ex = yZ
		goto bD
	}
	re = *(*int32)(unsafe.Add(a, uint32(ev)))
	y0 = m.G5
	if 1073741823 < re {
		ex = y0
		goto bD
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = rf
	y1 = m.G5
	if rf != 0 {
		ex = y1
		goto bD
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
	y2 = m.G5
	ex = y2
bD:
	b3 = 0
	cf = rd
	cg = b3
	ch = ex
	ci = c
	cj = b3
	ck = d
	cl = b3
	cm = b3
	cn = b3
	co = b3
	goto bG
eb:
	ha = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	rv = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < rv {
		goto hP
	}
	*(*int32)(unsafe.Add(a, uint32(ha))) = rv + 1
hP:
	c2 = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	if c2 != 0 {
		goto hQ
	}
	hb = 0
dx:
	b6 = hb
	b7 = ha
	hc = ai
	goto ec
hQ:
	rw = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < rw {
		hb = c2
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = rw + 1
	hb = c2
	goto dx
eg:
	hd = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	sd = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < sd {
		goto hR
	}
	*(*int32)(unsafe.Add(a, uint32(hd))) = sd + 1
hR:
	da = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if da != 0 {
		goto hS
	}
	he = 0
dy:
	cb = he
	cc = hd
	hf = aj
	goto eh
hS:
	se = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < se {
		he = da
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = se + 1
	he = da
	goto dy
}
