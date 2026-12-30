//go:build !arm64 && !amd64

package p17

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p16"
	"unsafe"
)

func Fn236(m *base.Module, l0 int32) int32 {
	a := m.M
	var Gu, b, Gv, lO, Gw, Gx, Gy, lP, lQ, hC, jr, lR, lS, lT, lU, lV int32
	var lW, js, Gz, GA, GB, GC, jt, lX, ju, lY, GD, lZ, jv, GE, l1, GF int32
	var l2, l3, l4, l5, l6, l7, l8, jw, aA, e1, l9, ma, jx, GG, GH, dn int32
	var hD, cq, GI, GJ, mb, mc, GK, md, me, jy, e2, GL, GM, jz, hE, jA int32
	var jB, hF, hG, jC, jD, hH, jE, GN, mf, mg, hI, GO, hJ, mh, mi, GP int32
	var mj, mk, jF, hK, ml, GQ, mm, mn, jG, jH, mo, mp, mq, mr, ms, jI int32
	var mt, GR, GS, GT, mu, do, GU, mv, hL, GV, mw, GW, mx, GX, my, GY int32
	var mz, e3, mA, mB, mC, mD, GZ, G4, mE, Ha, Hb, Hc, jJ, Hd, mF, He int32
	var Hf, Hg, jK, Hh, Hi, Hj, Hk, jL, Hl, Hm, mG, Hn, Ho, Hp, Hq, Hr int32
	var Hs, Ht, Hu, Hv, Hw, Hx, Hy, Hz, HA, HB, HC, hM, HD, HE, dp, mH int32
	var HF, HG, HH, mI, mJ, hN, HI, HJ, dq, mK, HK, HL, HM, mL, mM, mN int32
	var HN, mO, HO, cr, mP, HP, mQ, dr, mR, HQ, HR, HS, mS, mT, mU, mV int32
	var mW, HT, mX, HU, cs, mY, HV, mZ, ds, m0, HW, HX, HY, m1, m2, m3 int32
	var m4, m5, HZ, m6, H0, ct, m7, H1, m8, dt, m9, H2, H3, H4, na, nb int32
	var nc, nd, ne, H5, nf, H6, cu, ng, H7, nh, du, ni, H8, H9, Ia, nj int32
	var nk, nl, nm, nn, Ib, hO, Ic, cv, no, Id, np, dv, nq, Ie, If, Ig int32
	var nr, ns, nt, nu, hP, Ih, Ii, Ij, Ik, aB, jM, nv, nw, dw, nx, dx int32
	var ny, Il, Im, In, nz, nA, dy, nB, Io, Ip, Iq, nC, nD, dz, nE, Ir int32
	var Is, It, nF, nG, nH, nI, W, Iu, Iv, Iw, Ix, Iy, Iz, IA, IB, IC int32
	var ID, IE, IF, IG, IH, II, dA, ag, IJ, IK, IL, IM, IN, IO, IP, IQ int32
	var IR, IS, IT, IU, IV, IW, jN, nJ, dB, IX, IY, IZ, nK, nL, nM, nN int32
	var nO, nP, I0, w, I1, cw, nQ, I2, nR, dC, nS, I3, I4, I5, nT, nU int32
	var nV, nW, hQ, I6, I7, I8, X, hR, nX, nY, nZ, bU, n0, dD, n1, I9 int32
	var Ja, Jb, n2, n3, dE, n4, Jc, Jd, Je, n5, n6, dF, n7, Jf, Jg, Jh int32
	var n8, n9, dG, oa, Ji, Jj, Jk, ob, oc, od, oe, e4, Jl, Jm, Jn, Jo int32
	var Jp, Y, hS, of, og, oh, bV, oi, dH, oj, Jq, Jr, Js, ok, ol, dI int32
	var om, Jt, Ju, Jv, on, oo, dJ, op, Jw, Jx, Jy, oq, or, dK, os, Jz int32
	var JA, JB, ot, ou, ov, ow, jO, JC, JD, JE, a4, ox, oy, hT, oz, dL int32
	var oA, JF, JG, JH, oB, oC, dM, oD, JI, JJ, JK, oE, oF, oG, oH, e5 int32
	var JL, JM, JN, JO, JP, Z, hU, oI, oJ, oK, bW, oL, dN, oM, JQ, JR int32
	var JS, oN, oO, dO, oP, JT, JU, JV, oQ, oR, dP, oS, JW, JX, JY, oT int32
	var oU, dQ, oV, JZ, J0, J1, oW, oX, oY, oZ, bX, J2, J3, J4, J5, J6 int32
	var J7, J8, J9, dR, cx, Ka, Kb, Kc, Kd, Ke, Kf, Kg, jP, o0, dS, Kh int32
	var Ki, Kj, o1, o2, o3, o4, o5, jQ, Kk, Kl, Km, a5, o6, o7, hV, o8 int32
	var dT, o9, Kn, Ko, Kp, pa, pb, dU, pc, Kq, Kr, Ks, pd, pe, pf, pg int32
	var jR, Kt, Ku, aC, jS, ph, pi, dV, pj, dW, pk, Kv, Kw, Kx, pl, pm int32
	var dX, pn, Ky, Kz, KA, po, pp, dY, pq, KB, KC, KD, pr, ps, pt, pu int32
	var jT, KE, KF, KG, a6, pv, pw, hW, px, dZ, py, KH, KI, KJ, pz, pA int32
	var d0, pB, KK, KL, KM, pC, pD, pE, pF, jU, KN, KO, KP, a7, pG, pH int32
	var hX, pI, d1, pJ, KQ, KR, KS, pK, pL, d2, pM, KT, KU, KV, pN, pO int32
	var pP, pQ, bp, KW, KX, KY, KZ, K0, K1, K2, K3, K4, d3, bY, K5, K6 int32
	var K7, K8, K9, La, Lb, Lc, jV, pR, d4, Ld, Le, Lf, pS, pT, pU, pV int32
	var pW, am, Lg, Lh, Li, Lj, Lk, Ll, Lm, Ln, Lo, Lp, Lq, Lr, Ls, d5 int32
	var aD, Lt, Lu, Lv, Lw, Lx, Ly, Lz, LA, LB, LC, LD, LE, jW, pX, d6 int32
	var LF, LG, LH, pY, pZ, p0, p1, p2, LI, LJ, a8, LK, LL, LM, LN, p3 int32
	var p4, p5, p6, p7, p8, LO, LP, cy, p9, LQ, qa, d7, qb, LR, LS, LT int32
	var qc, qd, qe, qf, qg, LU, LV, cz, qh, LW, qi, d8, qj, LX, LY, LZ int32
	var qk, ql, qm, qn, qo, L0, L3, cA, qp, L5, qq, d9, qr, L7, Ma, Mb int32
	var qs, qt, qu, qv, a9, Mc, Md, Me, Mf, Mg, Mh, Mi, Mj, Mk, Ml, ea int32
	var bq, Mm, Mn, Mo, Mp, Mq, Mr, Ms, Mt, Mu, jX, qw, eb, Mv, Mw, Mx int32
	var qx, qy, qz, qA, qB, My, Mz, ec, qC, jY, MA, MB, cB, qD, ed, qE int32
	var qF, qG, qH, qI, cC, qJ, qK, MC, MD, ME, qL, qM, jZ, MF, MG, MH int32
	var MI, MJ, MK, e6, qN, ML, MM, ee, qO, qP, qQ, qR, MN, MO, MP, qS int32
	var qT, aY, qU, j0, qV, MQ, MR, MS, qW, qX, MT, MU, MV, hY, e7, MW int32
	var MX, MY, MZ, bZ, M0, e8, qY, qZ, M1, M2, M3, q0, q1, br, q2, q3 int32
	var M4, M5, M6, q4, q5, M7, M8, M9, hZ, e9, Na, Nb, Nc, Nd, b0, Ne int32
	var fa, q6, q7, Nf, Ng, Nh, q8, q9, Ni, j1, Nj, Nk, Nl, ef, j2, ra int32
	var Nm, Nn, No, rb, rc, Np, Nq, eg, cD, rd, re, Nr, Ns, eh, ei, j3 int32
	var rf, rg, rh, ri, rj, rk, Nt, Nu, Nv, rl, rm, rn, ro, Nw, Nx, Ny int32
	var Nz, NA, NB, ej, P, rp, rq, rr, h0, aa, bs, rs, rt, ru, aE, rv int32
	var rw, rx, ry, rz, rA, rB, rC, rD, rE, rF, NC, ab, cE, rG, ND, NE int32
	var h1, rH, rI, rJ, Q, h2, NF, NG, ek, rK, fb, NH, NI, NJ, NK, cF int32
	var j4, NL, NM, rL, el, rM, rN, rO, rP, rQ, NN, NO, NP, fc, rR, rS int32
	var j5, bt, rT, rU, NQ, NR, NS, rV, rW, NT, NU, NV, h3, fd, NW, NX int32
	var NY, NZ, ba, N0, N1, fe, N2, N3, N4, rX, N5, N6, rY, rZ, r0, r1 int32
	var em, N7, N8, an, j6, N9, en, Oa, Ob, b1, j7, Oc, Od, eo, r2, ep int32
	var r3, r4, Oe, j8, Of, cG, r5, ff, r6, r7, r8, r9, sa, sb, j9, ka int32
	var eq, sc, sd, se, sf, sg, sh, Og, Oh, Oi, si, sj, sk, sl, sm, sn int32
	var so, sp, sq, sr, ss, st, kb, Oj, su, Ok, Ol, cH, sv, kc, sw, Om int32
	var On, Oo, sx, sy, Op, Oq, er, R, sz, sA, sB, g, cI, sC, sD, kd int32
	var sE, h, Or, Os, i, sF, ke, sG, sH, Ot, c, sI, Ou, Ov, sJ, sK int32
	var x, sL, sM, Ow, Ox, Oy, sN, sO, Oz, OA, OB, sP, sQ, OC, OD, OE int32
	var sR, sS, OF, OG, OH, sT, sU, OI, OJ, OK, sV, sW, OL, OM, ON, sX int32
	var sY, OO, OP, OQ, sZ, s0, OR, OS, OT, s1, s2, OU, OV, OW, s3, s4 int32
	var OX, OY, OZ, s5, s6, O0, O1, O2, s7, s8, O3, O4, O5, s9, ta, O6 int32
	var O7, O8, tb, tc, O9, Pa, Pb, Pc, Pd, Pe, td, Pf, Pg, te, tf, tg int32
	var th, kf, Ph, Pi, bb, fg, Pj, Pk, Pl, Pm, ti, tj, h4, tk, tl, tm int32
	var cJ, fh, Pn, Po, Pp, tn, Pq, Pr, to, tp, h5, tq, tr, Ps, Pt, Pu int32
	var ts, Pv, Pw, Px, Py, tt, tu, Pz, PA, PB, tv, PC, PD, PE, PF, tw int32
	var kg, cK, fi, PG, PH, PI, tx, PJ, PK, ty, tz, h6, tA, tB, PL, PM int32
	var cL, es, PN, PO, PP, tC, PQ, PR, tD, tE, h7, tF, tG, kh, fj, PS int32
	var PT, PU, PV, b2, PW, PX, PY, PZ, tH, P0, P1, tI, tJ, tK, tL, cM int32
	var et, P2, P3, P4, tM, P5, P6, tN, tO, h8, tP, tQ, P7, P8, P9, tR int32
	var Qa, Qb, Qc, Qd, tS, tT, tU, cN, Qe, Qf, Qg, tV, Qh, Qi, tW, tX int32
	var tY, tZ, Qj, Qk, cO, Ql, Qm, Qn, t0, Qo, Qp, t1, t2, t3, t4, Qq int32
	var Qr, t5, t6, t7, Qs, Qt, t8, t9, Qu, Qv, ua, ub, uc, Qw, Qx, ud int32
	var ki, bu, h9, ue, uf, Qy, Qz, QA, ug, uh, QB, QC, QD, ia, fk, QE int32
	var QF, QG, QH, bv, QI, fl, QJ, QK, QL, ui, QM, QN, uj, uk, ul, um int32
	var un, QO, QP, eu, kj, fm, QQ, QR, QS, QT, ev, kk, QU, uo, cP, up int32
	var uq, ur, us, QV, QW, QX, ut, QY, QZ, uu, uv, uw, ux, bw, uy, uz int32
	var Q0, Q1, Q2, fn, uA, Q3, Q4, Q5, Q6, bx, Q7, fo, Q8, Q9, Ra, uB int32
	var Rb, Rc, uC, uD, uE, uF, by, fp, uG, uH, Rd, Re, Rf, uI, uJ, Rg int32
	var Rh, Ri, ib, fq, Rj, Rk, Rl, Rm, bz, Rn, fr, Ro, Rp, Rq, uK, Rr int32
	var Rs, uL, uM, uN, uO, bA, uP, uQ, Rt, Ru, Rv, fs, uR, Rw, Rx, Ry int32
	var Rz, bB, RA, ft, RB, RC, RD, uS, RE, RF, uT, uU, uV, uW, S, fu int32
	var uX, RG, RH, RI, RJ, uY, RK, RL, RM, RN, uZ, RO, RP, RQ, RR, u0 int32
	var RS, RT, RU, RV, u1, RW, RX, RY, RZ, u2, R0, R1, R2, R3, kl, R4 int32
	var R5, R6, R7, T, u3, u4, R8, R9, Sa, u5, u6, Sb, Sc, Sd, u7, u8 int32
	var Se, Sf, Sg, u9, va, Sh, Si, Sj, vb, vc, Sk, Sl, Sm, vd, ve, Sn int32
	var So, Sp, vf, vg, Sq, Sr, Ss, vh, vi, St, Su, Sv, fv, vj, Sw, Sx int32
	var Sy, Sz, bc, SA, vk, vl, vm, vn, vo, vp, SB, SC, SD, vq, SE, SF int32
	var vr, vs, vt, vu, z, fw, vv, SG, SH, SI, SJ, vw, SK, SL, SM, SN int32
	var vx, SO, SP, SQ, SR, vy, SS, ST, SU, SV, vz, SW, SX, SY, SZ, vA int32
	var S0, S1, S2, S3, vB, S4, S5, S6, S7, vC, S8, S9, Ta, Tb, km, Tc int32
	var Td, Te, Tf, y, vD, vE, Tg, Th, Ti, vF, vG, Tj, Tk, Tl, vH, vI int32
	var Tm, Tn, To, vJ, vK, Tp, Tq, Tr, vL, vM, Ts, Tt, Tu, vN, vO, Tv int32
	var Tw, Tx, vP, vQ, Ty, Tz, TA, vR, vS, TB, TC, TD, vT, vU, TE, TF int32
	var TG, vV, vW, TH, TI, TJ, vX, vY, TK, TL, TM, fx, vZ, TN, TO, TP int32
	var TQ, bd, TR, v0, v1, v2, v3, v4, v5, TS, TT, TU, v6, TV, TW, v7 int32
	var v8, v9, wa, bC, fy, wb, wc, TX, TY, TZ, wd, we, T1, T2, T3, kn int32
	var fz, T4, T5, T6, T7, b3, T8, fA, cQ, wf, wg, T9, Ua, Ub, wh, Uc int32
	var Ud, wi, wj, wk, wl, be, fB, wm, wn, Ue, Uf, Ug, wo, wp, Uh, Ui int32
	var Uj, wq, wr, Uk, Ul, Um, ko, fC, Un, Uo, Up, Uq, b4, Ur, fD, cR int32
	var ws, wt, Us, Ut, Uu, wu, Uv, Uw, wv, ww, wx, wy, ao, fE, wz, Ux int32
	var Uy, Uz, UA, wA, wB, UB, UC, UD, wC, UE, UF, UG, UH, kp, UI, UJ int32
	var UK, UL, ac, wD, wE, UM, UN, UO, wF, wG, UP, UQ, UR, wH, wI, US int32
	var UT, UU, wJ, wK, UV, UW, UX, wL, wM, UY, UZ, U0, wN, wO, U1, U2 int32
	var U3, wP, wQ, U4, U5, U6, fF, U7, U8, U9, Va, bD, Vb, wR, wS, wT int32
	var wU, wV, wW, cS, wX, wY, Vc, Vd, Ve, wZ, Vf, Vg, w0, w1, w2, w3 int32
	var ap, w4, Vh, Vi, Vj, Vk, w5, w6, Vl, Vm, Vn, w7, Vo, Vp, Vq, Vr int32
	var kq, Vs, Vt, Vu, Vv, ad, w8, w9, Vw, Vx, Vy, xa, xb, Vz, VA, VB int32
	var xc, xd, VC, VD, VE, xe, xf, VF, VG, VH, xg, xh, VI, VJ, VK, xi int32
	var xj, VL, VM, VN, xk, xl, VO, VP, VQ, fG, VR, VS, VT, VU, bE, kr int32
	var VV, xm, xn, xo, xp, xq, xr, cT, ic, xs, xt, VW, VX, VY, xu, VZ int32
	var V0, xv, xw, ks, xx, xy, bf, xz, xA, xB, V1, V2, V3, xC, xD, V4 int32
	var V5, V6, xE, xF, V7, V8, V9, kt, fH, Wa, Wb, Wc, Wd, b5, We, fI int32
	var cU, xG, xH, ku, xI, xJ, Wf, Wg, Wh, xK, Wi, Wj, xL, xM, xN, xO int32
	var xP, aZ, xQ, xR, xS, Wk, Wl, Wm, xT, xU, Wn, Wo, Wp, xV, xW, Wq int32
	var Wr, Ws, xX, xY, Wt, Wu, Wv, kv, fJ, Ww, Wx, Wy, Wz, bF, WA, WB int32
	var kw, xZ, fK, cV, x0, x1, kx, x2, x3, WC, WD, WE, x4, WF, WG, x5 int32
	var x6, x7, x8, x9, aF, ya, yb, yc, WH, WI, WJ, ky, yd, WK, WL, WM int32
	var ye, WN, WO, WP, yf, WQ, WR, WS, yg, WT, WU, WV, fL, kz, WW, WX int32
	var WY, WZ, bG, W0, fM, W1, W2, W3, yh, W4, W5, yi, yj, yk, aq, yl int32
	var W6, W7, W8, W9, Xa, Xb, Xc, Xd, Xe, Xf, Xg, Xh, Xi, Xj, Xk, Xl int32
	var ah, ym, Xm, Xn, Xo, yn, Xp, Xq, Xr, yo, Xs, Xt, Xu, yp, Xv, Xw int32
	var Xx, yq, Xy, Xz, XA, yr, XB, XC, XD, fN, kA, XE, XF, XG, XH, bg int32
	var XI, ys, yt, yu, yv, yw, yx, XJ, XK, XL, yy, XM, XN, yz, yA, yB int32
	var yC, aG, yD, yE, XO, XP, XQ, yF, yG, XR, XS, XT, yH, yI, XU, XV int32
	var XW, yJ, fO, XX, XY, XZ, X0, aH, X1, kB, X2, X3, yK, X4, X5, yL int32
	var X6, X7, fP, cW, yM, yN, X8, X9, Ya, yO, Yb, Yc, yP, yQ, yR, yS int32
	var ar, yT, yU, Yd, Ye, Yf, yV, yW, Yg, Yh, Yi, yX, yY, Yj, Yk, Yl int32
	var yZ, y0, Ym, Yn, Yo, y1, fQ, Yp, Yq, Yr, Ys, aI, Yt, kC, Yu, Yv int32
	var y2, Yw, Yx, y3, Yy, Yz, fR, cX, y4, y5, YA, YB, YC, y6, YD, YE int32
	var y7, y8, y9, za, bH, zb, zc, YF, YG, YH, zd, fS, YI, YJ, YK, YL int32
	var b6, YM, fT, cY, ze, zf, YN, YO, YP, zg, YQ, YR, zh, zi, zj, zk int32
	var a0, zl, zm, YS, YT, YU, zn, zo, YV, YW, YX, zp, zq, YY, YZ, Y0 int32
	var zr, fU, Y1, Y2, Y3, Y4, b7, Y5, fV, cZ, zs, zt, Y6, Y7, Y8, zu int32
	var Y9, Za, zv, zw, zx, zy, a1, zz, zA, Zb, Zc, Zd, zB, zC, Ze, Zf int32
	var Zg, zD, zE, Zh, Zi, Zj, zF, fW, Zk, Zl, Zm, Zn, b8, Zo, fX, c0 int32
	var zG, zH, zI, Zp, Zq, Zr, zJ, Zs, Zt, zK, zL, zM, zN, Zu, Zv, ew int32
	var ex, ae, zO, Zw, Zx, Zy, zP, Zz, ZA, ZB, zQ, ZC, ZD, ZE, zR, ZF int32
	var ZG, ZH, zS, ZI, ZJ, ZK, zT, ZL, ZM, ZN, zU, ZO, ZP, ZQ, zV, ZR int32
	var ZS, ZT, zW, ZU, ZV, ZW, fY, ZX, zX, ZY, ZZ, Z0, c1, Z1, fZ, zY int32
	var ey, zZ, z0, z1, z2, ez, c2, z3, z4, Z2, Z3, Z4, z5, Z5, Z6, z6 int32
	var z7, z8, z9, bI, eA, Aa, Z7, Z8, Z9, Ab, aaa, aab, aac, f0, aad, Ac int32
	var aae, aaf, aag, b9, aah, f1, c3, Ad, Ae, aai, aaj, aak, Af, aal, aam, Ag int32
	var Ah, Ai, Aj, bJ, Ak, Al, aan, aao, aap, Am, An, aaq, aar, aas, kD, f2 int32
	var aat, aau, aav, aaw, ca, aax, f3, c4, Ao, Ap, aay, aaz, aaA, Aq, aaB, aaC int32
	var Ar, As, At, Au, cb, Av, Aw, aaD, aaE, aaF, id, f4, aaG, aaH, aaI, aaJ int32
	var bK, aaK, f5, aaL, aaM, aaN, Ax, aaO, aaP, Ay, Az, AA, AB, U, AC, AD int32
	var aaQ, aaR, aaS, AE, AF, aaT, aaU, aaV, AG, AH, aaW, aaX, aaY, AI, AJ, aaZ int32
	var aa0, aa1, AK, AL, aa2, aa3, aa4, AM, AN, aa5, aa6, aa7, AO, AP, aa8, aa9 int32
	var aba, AQ, AR, abb, abc, abd, f6, AS, abe, abf, abg, abh, bh, abi, abj, kE int32
	var AT, f7, abk, abl, abm, AU, abn, abo, AV, AW, AX, AY, aK, AZ, A0, abp int32
	var abq, abr, A1, A2, abs, abt, abu, A3, A4, abv, abw, abx, A5, A6, aby, abz int32
	var abA, A7, A8, abB, abC, abD, ie, f8, abE, abF, abG, abH, bi, abI, abJ, kF int32
	var A9, f9, abK, abL, abM, Ba, abN, abO, Bb, Bc, Bd, Be, bj, Bf, Bg, abP int32
	var abQ, abR, Bh, Bi, abS, abT, abU, ga, Bj, abV, abW, abX, abY, bL, abZ, gb int32
	var ab0, ab1, ab2, Bk, ab3, ab4, Bl, Bm, Bn, Bo, cc, Bp, Bq, ab5, ab6, ab7 int32
	var ig, gc, ab8, ab9, aca, acb, bM, acc, gd, acd, ace, acf, Br, acg, ach, Bs int32
	var Bt, Bu, Bv, aci, acj, c5, Bw, Bx, ack, By, Bz, acl, acm, acn, BA, BB int32
	var BC, BD, BE, BF, BG, BH, BI, BJ, cd, BK, aco, acp, acq, acr, acs, act int32
	var ce, af, ih, BL, acu, acv, acw, BM, acx, acy, acz, BN, acA, acB, acC, BO int32
	var acD, acE, acF, BP, acG, acH, acI, BQ, acJ, acK, acL, BR, acM, acN, acO, BS int32
	var acP, acQ, acR, ge, kG, acS, acT, acU, acV, a2, acW, BT, acX, acY, BU, acZ int32
	var ac0, BV, ac1, ac2, gf, BW, eB, BX, BY, BZ, B0, B1, B2, ac3, ac4, ac5 int32
	var B3, B4, ac6, ac7, bN, kH, V, B5, B6, ac8, ac9, ada, B7, B8, adb, adc int32
	var add, B9, Ca, ade, adf, adg, Cb, Cc, adh, adi, adj, Cd, Ce, adk, adl, adm int32
	var Cf, Cg, adn, ado, adp, Ch, Ci, adq, adr, ads, Cj, Ck, adt, adu, adv, ii int32
	var gg, adw, adx, ady, adz, aL, adA, kI, adB, adC, Cl, gh, adD, adE, Cm, gi int32
	var adF, adG, gj, Cn, eC, Co, Cp, Cq, Cr, Cs, Ct, adH, adI, adJ, Cu, Cv int32
	var C, Cw, Cx, adK, adL, adM, Cy, Cz, adN, adO, adP, CA, CB, adQ, adR, adS int32
	var CC, CD, adT, adU, adV, CE, CF, adW, adX, adY, CG, CH, adZ, ad0, ad1, CI int32
	var CJ, ad2, ad3, ad4, CK, CL, ad5, ad6, ad7, CM, CN, ad8, ad9, aea, ij, gk int32
	var aeb, aec, aed, aee, aJ, aef, kJ, aeg, aeh, CO, CP, CQ, aei, aej, CR, aek int32
	var ael, gl, CS, CT, aem, aen, aeo, CU, CV, CW, aep, aeq, eD, CX, aer, aes int32
	var aet, CY, CZ, ai, C0, gm, C1, aeu, aev, aew, C2, C3, aex, aey, aez, C4 int32
	var C5, aeA, aeB, aeC, C6, C7, aeD, aeE, aeF, ik, gn, aeG, aeH, aeI, aeJ, bO int32
	var aeK, aeL, kK, C8, gp, C9, Da, aeM, aeN, aeO, Db, Dc, eE, Dd, De, aeP int32
	var aeQ, aeR, Df, Dg, bk, cf, bP, il, im, in, io, Dh, Di, ip, gq, Dj int32
	var kL, Dk, eF, kM, c6, Dl, kN, kO, kP, eG, eH, iq, ir, is, it, kQ int32
	var eI, eJ, eK, eL, eM, eN, gr, Dm, iu, kR, kS, iv, iw, ix, iy, iz int32
	var Dn, kT, Do, Dp, kU, kV, kW, kX, Dq, Dr, Ds, Dt, Du, Dv, Dw, Dx int32
	var Dy, Dz, DA, DB, gs, DC, DD, DE, DF, DG, DH, DI, DJ, DK, DL, iA int32
	var DM, DN, DO, DP, DQ, DR, DS, DT, DU, DV, DW, DX, DY, DZ, D0, c7 int32
	var iB, gt, gu, gv, D1, c8, gw, kY, D2, D3, D4, D5, D6, iC, kZ, D7 int32
	var D8, D9, Ea, Eb, k0, k1, Ec, Ed, Ee, Ef, Eg, a3, bl, k2, Eh, Ei int32
	var Ej, Ek, El, bQ, bR, bS, gx, cg, k3, k4, k5, k6, iD, ch, k7, Em int32
	var En, Eo, Ep, Eq, k8, k9, Er, Es, Et, Eu, Ev, iE, iF, la, bm, bn int32
	var bo, lb, D, E, F, Ew, lc, ld, le, lf, lg, iG, iH, iI, iJ, iK int32
	var iL, Ex, gy, Ey, Ez, EA, EB, EC, lh, li, ED, EE, EF, EG, EH, EI int32
	var EJ, iM, EK, EL, iN, EM, EN, iO, aj, ci, EO, lj, lk, ll, EP, EQ int32
	var ER, ES, ET, EU, lm, EV, EW, EX, gz, ln, gA, lo, iP, EY, EZ, E0 int32
	var E1, E2, cj, ck, cl, cm, cn, co, cp, E3, E4, E5, E6, E7, E8, E9 int32
	var as, at, au, av, aw, ax, ay, gB, gC, gD, gE, gF, gG, gH, gI, lp int32
	var Fa, Fb, Fc, Fd, Fe, Ff, Fg, Fh, Fi, Fj, Fk, Fl, c9, lq, eO, iQ int32
	var iR, iS, eP, da, db, dc, iT, iU, iV, iW, Fm, ak, al, dd, de, df int32
	var gJ, gK, gL, gM, Fn, G, H, I, J, Fo, lr, ls, lt, lu, lv, lw int32
	var Fp, A, B, Fq, gN, gO, gP, gQ, Fr, Fs, Ft, Fu, Fv, Fw, Fx, Fy int32
	var Fz, FA, FB, FC, FD, FE, FF, FG, FH, FI, FJ, FK, FL, FM, FN, iX int32
	var iY, iZ, i0, i1, i2, i3, i4, i5, i6, FO, K, L, N, O, i7, FP int32
	var FQ, FR, FS, FT, FU, FV, FW, i8, aM, aN, aO, az, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, FX, FY, lx, ly, lz, lA, lB, lC, lD, lE, lF int32
	var lG, lH, lI, j, k, l, n, o, p, q, r, s, t, u, v, FZ int32
	var F0, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, gR, gS, gT, gU int32
	var gV, gW, gX, gY, gZ, g0, g1, F1, F2, g2, g3, g4, g5, g6, g7, g8 int32
	var g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, F3, F4, hm int32
	var hn, ho, hp, hq, hr, hs, ht, hu, i9, ja, jb, jc, jd, je, jf, jg int32
	var jh, F5, F6, hv, hw, hx, dg, hy, hz, hA, hB, F7, F8, ji, jj, jk int32
	var jl, jm, jn, jo, F9, Ga, dh, di, dj, dk, dl, dm, Gb, Gc, Gd, Ge int32
	var Gf, Gg, jp, Gh, Gi, Gj, aeS, aeT, aeU, lJ, lK, Gk, Gl, Gm, Gn, Go int32
	var e, d, f, aeV, Gp, aeW, aeX, lL, Gq, jq, aeY, Gr, Gs, aeZ, ae0, ae1 int32
	var ae2, bT, ae3, ae4, Gt, lM, lN int32
	var ae5, ae6, ae7, ae8, ae9, afa int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = GD, M0, Ne, NL, NM, N0, N1, N9, PW, QI, QU, Q7, Rn, RA, SA, TR
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = T8, Ur, Vb, VV, We, WA, W0, XI, X1, Yt, YM, Y5, Zo, Z1, aah, aax
	_, _, _, _, _, _, _, _, _, _ = aaK, abi, abI, abZ, acc, ack, acW, adA, aef, aeK
	Gu = m.G0
	b = Gu - 256
	m.G0 = b
	Gv = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[0])))
	if lO == 0 {
		goto ew
	}
	if lO != l0 {
		goto ex
	}
	lM = 0
	lN = b
a3:
	m.G0 = lN + 256
	return lM
ew:
	lP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < lP {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = lP + 1
ey:
	lQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[0]))) = l0
	hC = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[1]))) = hC
	jr = 0
	if hC != 0 {
		goto ez
	}
	e = jr
	d = b
	f = 1
a:
	aeV = m.G1
	Gp = *(*int32)(unsafe.Add(a, uint32(aeV)+uint32(_consts[0])))
	if Gp == 0 {
		goto eA
	}
	aeW = m.G1
	aeX = *(*int32)(unsafe.Add(a, uint32(aeW)+uint32(_consts[1])))
	if e^1|base.B2i32(aeX == 0) != 0 {
		jq = Gp
		goto eB
	}
	lL = m.G1
	Fn269(m, lL+41177, f, lL+2151)
	a = m.M
	Gq = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[0])))
	if Gq == 0 {
		bT = d
		goto s
	}
	jq = Gq
eB:
	aeY = m.G1
	*(*int32)(unsafe.Add(a, uint32(aeY)+uint32(_consts[0]))) = 0
	Gr = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < Gr {
		bT = d
		goto s
	}
	Gs = Gr + -1
	*(*int32)(unsafe.Add(a, uint32(jq))) = Gs
	if Gs != 0 {
		bT = d
		goto s
	}
	m.Env.X_Py_Dealloc(m, jq)
	a = m.M
	bT = d
s:
	ae3 = m.G1
	ae4 = *(*int32)(unsafe.Add(a, uint32(ae3)+uint32(_consts[0])))
	if ae4 != 0 {
		goto eC
	}
	Gt = -1
eD:
	lM = Gt
	lN = bT
	goto a3
ex:
	Gw = m.G1
	Gx = m.G6
	Gy = *(*int32)(unsafe.Add(a, uint32(Gx)))
	m.Env.PyErr_SetString(m, Gy, Gw+101887)
	a = m.M
	lM = -1
	lN = b
	goto a3
ez:
	lR = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < lR {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(hC))) = lR + 1
eE:
	lS = m.G1
	lT = m.Env.PyImport_AddModuleRef(m, lS+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[2]))) = lT
	if lT == 0 {
		e = jr
		d = b
		f = 1
		goto a
	}
	lU = m.G1
	lV = m.Env.PyImport_AddModuleRef(m, lU+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[3]))) = lV
	if lV == 0 {
		e = jr
		d = b
		f = 1
		goto a
	}
	lW = 0
	js = m.G1
	Gz = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[0])))
	GA = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[2])))
	GB = m.Env.PyObject_SetAttrString(m, Gz, js+84169, GA)
	a = m.M
	if !(lW <= GB) {
		e = lW
		d = b
		f = 1
		goto a
	}
	GC = m.G7
	jt = *(*int32)(unsafe.Add(a, uint32(GC)))
	if jt&-65536 == 51314688 {
		goto eF
	}
	lX = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(jt) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(jt)>>(uint(lX)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	ju = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ju + 41182
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ju + 46433
	lY = b + 48
	GD = m.Env.PyOS_snprintf(m, lY, int32(200), ju+68343, b+lX)
	a = m.M
	lZ = 1
	jv = 0
	GE = m.Env.PyErr_WarnEx(m, jv, lY, lZ)
	a = m.M
	if GE < jv {
		e = jv
		d = b
		f = lZ
		goto a
	}
eF:
	l1 = 0
	GF = m.G1
	l2 = m.Env.PyTuple_New(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(GF)+uint32(_consts[4]))) = l2
	if l2 == 0 {
		e = l1
		d = b
		f = 1
		goto a
	}
	l3 = 0
	l4 = m.G1
	l5 = m.Env.PyBytes_FromStringAndSize(m, l4+104833, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[5]))) = l5
	if l5 == 0 {
		e = l3
		d = b
		f = 1
		goto a
	}
	l6 = 0
	l7 = m.G1
	l8 = m.Env.PyUnicode_FromStringAndSize(m, l7+104833, l6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[6]))) = l8
	if l8 == 0 {
		e = l6
		d = b
		f = 1
		goto a
	}
	jw = 0
	aA = m.Env.PyBytes_FromStringAndSize(m, jw, int32(13812))
	a = m.M
	if aA == jw {
		e = jw
		d = b
		f = 1
		goto a
	}
	e1 = aA + 16
	l9 = 0
	ma = l9
	jx = l9
eG:
	GG = m.G1
	GH = int32(*(*uint8)(unsafe.Add(a, uint32(GG+107120+jx))))
	dn = ma
	hD = GH | 65280
	cq = jx + 1
eH:
	if hD&1 == 0 {
		goto eI
	}
	GI = m.G1
	GJ = int32(*(*uint8)(unsafe.Add(a, uint32(GI+107120+cq))))
	*(*uint8)(unsafe.Add(a, uint32(e1+dn))) = uint8(GJ)
	mb = 1
	hF = dn + mb
	hG = cq + mb
eJ:
	if 13812 <= uint32(hF) {
		goto eK
	}
	if hD&512 == 0 {
		ma = hF
		jx = hG
		goto eG
	}
	dn = hF
	hD = int32(uint32(hD) >> 1)
	cq = hG
	goto eH
eK:
	if hG != 9292 {
		goto eL
	}
	jC = 0
	jD = jC
	hH = jC
	jE = jC
eM:
	GN = m.G1
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(GN+104848+hH))))
	mg = 0
	hI = m.Env.PyUnicode_DecodeUTF8(m, e1+jD, mf, mg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hI
	if hI == mg {
		hJ = hI
		goto a4
	}
	if uint32(jE) < 73 {
		hJ = hI
		goto a4
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	GO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	hJ = GO
a4:
	if hJ != 0 {
		goto eN
	}
	mh = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < mh {
		goto a5
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = mi
	if mi != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
a5:
	Go = 1
eO:
	e = 0
	d = b
	f = Go
	goto a
eI:
	mc = cq + 2
	GK = m.G1
	md = GK + 107120 + cq
	me = int32(*(*int8)(unsafe.Add(a, uint32(md))))
	jy = me & 255
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(md+1))))
	if me <= -1 {
		goto eP
	}
	jz = mc
	hE = e2
	jA = jy
a6:
	jB = hE + 3
	if jB == 0 {
		goto eQ
	}
	base.MemoryCopy(m, e1+dn, e1+(dn-(jA+hE))+-3, jB)
eQ:
	hF = jB + dn
	hG = jz
	goto eJ
eP:
	if !(base.I32_extend8_s(e2) < 0) {
		jz = mc
		hE = e2 & 31
		jA = e2<<2&384 + jy
		goto a6
	}
	GL = m.G1
	GM = int32(*(*uint8)(unsafe.Add(a, uint32(GL+107120+cq+2))))
	jz = cq + 3
	hE = GM
	jA = e2<<7&16256 + jy
	goto a6
a7:
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	e = Gm
	d = b
	f = Gn
	goto a
eL:
	aeS = m.G1
	aeT = m.G6
	aeU = *(*int32)(unsafe.Add(a, uint32(aeT)))
	m.Env.PyErr_SetString(m, aeU, aeS+67512)
	a = m.M
	lJ = 1
	lK = 0
	Gk = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < Gk {
		e = lK
		d = b
		f = lJ
		goto a
	}
	Gl = Gk + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = Gl
	if Gl != 0 {
		e = lK
		d = b
		f = lJ
		goto a
	}
	Gm = lK
	Gn = lJ
	goto a7
eR:
	jF = mj
	hK = -176
eS:
	ml = m.G1
	GQ = int32(*(*uint16)(unsafe.Add(a, uint32(ml+106944+hK+176))))
	mm = GQ & 2047
	mn = m.Env.PyBytes_FromStringAndSize(m, e1+jF, mm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ml+872340+hK+2780))) = mn
	if mn != 0 {
		goto eT
	}
	jG = 1
	jH = 0
	mo = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < mo {
		e = jH
		d = b
		f = jG
		goto a
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = mp
	if mp == 0 {
		Gm = jH
		Gn = jG
		goto a7
	}
	e = jH
	d = b
	f = jG
	goto a
eN:
	GP = m.G1
	*(*int32)(unsafe.Add(a, uint32(GP+872340+hH+508))) = hJ
	mj = jD + mf
	mk = jE + 1
	if mk != 524 {
		jD = mj
		hH = hH + 4
		jE = mk
		goto eM
	}
	goto eR
eU:
	mr = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < mr {
		goto a8
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ms
	if ms != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
a8:
	jI = 508
eV:
	mt = 1
	GR = m.G1
	GS = *(*int32)(unsafe.Add(a, uint32(GR+872340+jI)))
	GT = m.Env.PyObject_Hash(m, GS)
	a = m.M
	if GT == -1 {
		Go = mt
		goto eO
	}
	mu = jI + 4
	if mu != 2780 {
		jI = mu
		goto eV
	}
	do = 0
	GU = m.G1
	mv = m.Env.PyLong_FromLong(m, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(GU)+uint32(_consts[7]))) = mv
	if mv == do {
		e = do
		d = b
		f = mt
		goto a
	}
	hL = 1
	GV = m.G1
	mw = m.Env.PyLong_FromLong(m, hL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(GV)+uint32(_consts[8]))) = mw
	if mw == 0 {
		e = do
		d = b
		f = hL
		goto a
	}
	GW = m.G1
	mx = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(GW)+uint32(_consts[9]))) = mx
	if mx == 0 {
		e = do
		d = b
		f = hL
		goto a
	}
	GX = m.G1
	my = m.Env.PyLong_FromLong(m, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(GX)+uint32(_consts[10]))) = my
	if my == 0 {
		e = do
		d = b
		f = hL
		goto a
	}
	GY = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = GY
	mz = 1
	e3 = m.Env.PyTuple_Pack(m, mz, b)
	a = m.M
	if e3 == 0 {
		goto eW
	}
	mA = m.G1
	mB = Fn237(m, 0, mA+676688, e3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[11]))) = mB
	mC = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < mC {
		mE = mB
		goto eX
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = mD
	if mD != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
eY:
	GZ = m.G1
	G4 = *(*int32)(unsafe.Add(a, uint32(GZ)+uint32(_consts[11])))
	mE = G4
eX:
	if mE != 0 {
		goto a9
	}
eW:
	Ha = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ha == 0 {
		goto a9
	}
	e = mz
	d = b
	f = 1
	goto a
eT:
	mq = hK + 4
	if mq != 0 {
		jF = jF + mm
		hK = mq
		goto eS
	}
	goto eU
a9:
	Hb = m.Env.PyErr_Occurred(m)
	a = m.M
	if Hb != 0 {
		goto c
	}
	Hc = m.Env.PyErr_Occurred(m)
	a = m.M
	if Hc != 0 {
		goto c
	}
	jJ = m.G1
	Hd = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[11])))
	mF = Fn237(m, Hd, jJ+676776, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[12]))) = mF
	if mF != 0 {
		goto eZ
	}
	He = m.Env.PyErr_Occurred(m)
	a = m.M
	if He != 0 {
		goto c
	}
eZ:
	Hf = m.G1
	Hg = *(*int32)(unsafe.Add(a, uint32(Hf)+uint32(_consts[13])))
	if Hg == 0 {
		goto e0
	}
	jK = m.G1
	Hh = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[0])))
	Hi = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[14])))
	Hj = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[15])))
	Hk = m.Env.PyObject_SetAttr(m, Hh, Hi, Hj)
	a = m.M
	if Hk < 0 {
		goto c
	}
e0:
	jL = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if jL == 0 {
		goto c
	}
	Hl = m.G1
	Hm = m.Env.PyDict_GetItemString(m, jL, Hl+41182)
	a = m.M
	if Hm != 0 {
		goto e1
	}
	mG = m.G1
	Hn = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[0])))
	Ho = m.Env.PyDict_SetItemString(m, jL, mG+41182, Hn)
	a = m.M
	if Ho < 0 {
		goto c
	}
e1:
	Hp = Fn238(m)
	a = m.M
	if Hp < 0 {
		goto c
	}
	Hq = Fn239(m)
	a = m.M
	if Hq < 0 {
		goto c
	}
	Hr = Fn240(m)
	a = m.M
	if Hr < 0 {
		goto c
	}
	Hs = Fn241(m)
	a = m.M
	if Hs < 0 {
		goto c
	}
	Ht = Fn242(m)
	a = m.M
	if Ht < 0 {
		goto c
	}
	Hu = Fn243(m)
	a = m.M
	if Hu < 0 {
		goto c
	}
	Hv = Fn244(m)
	a = m.M
	if Hv < 0 {
		goto c
	}
	Hw = Fn245(m)
	a = m.M
	if Hw < 0 {
		goto c
	}
	Hx = Fn246(m)
	a = m.M
	if Hx < 0 {
		goto c
	}
	Hy = Fn247(m)
	a = m.M
	if Hy < 0 {
		goto c
	}
	Hz = Fn248(m)
	a = m.M
	if Hz < 0 {
		goto c
	}
	HA = Fn249(m)
	a = m.M
	if HA < 0 {
		goto c
	}
	HB = Fn250(m)
	a = m.M
	if HB < 0 {
		goto c
	}
	HC = Fn251(m)
	a = m.M
	if HC < 0 {
		goto c
	}
	hM = 0
	HD = m.G1
	HE = *(*int32)(unsafe.Add(a, uint32(HD)+uint32(_consts[16])))
	dp = Fn252(m, HE, hM, hM)
	a = m.M
	if dp == hM {
		goto c
	}
	mH = m.G1
	HF = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[1])))
	HG = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[16])))
	HH = m.Env.PyDict_SetItem(m, HF, HG, dp)
	a = m.M
	if 0 <= HH {
		goto e2
	}
	gN = 1
	gO = dp
	gP = hM
	gQ = 0
O:
	Fr = gN
	Fs = gO
	Ft = gP
	Fu = 0
	Fv = gQ
e3:
	Fw = 0
	Fx = Fw
	Fy = Fr
	Fz = Fs
	FA = Fw
	FB = Ft
	FC = Fu
	FD = Fv
e4:
	FE = 0
	FF = Fx
	FG = Fy
	FH = Fz
	FI = FE
	FJ = FE
	FK = FA
	FL = FB
	FM = FC
	FN = FD
e5:
	iX = FF
	iY = FG
	iZ = FH
	i0 = FI
	i1 = FJ
	i2 = FK
	i3 = FL
	i4 = FM
	i5 = FN
	i6 = 0
Z:
	FO = 0
	aM = iX
	aN = b
	aO = iY
	az = iZ
	aP = i0
	aQ = FO
	aR = i1
	aS = i2
	aT = i3
	aU = i4
	aV = i5
	aW = i6
	aX = FO
k:
	FX = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < FX {
		goto ba
	}
	FY = FX + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = FY
	if FY != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ba:
	lx = aM
	ly = aN
	lz = aO
	lA = aP
	lB = aQ
	lC = aR
	lD = aS
	lE = aV
	lF = aU
	lG = aW
	lH = aX
	lI = aT
e6:
	if lB == 0 {
		eQ = lx
		eR = ly
		eS = lz
		eT = lA
		eU = lC
		eV = lD
		eW = lE
		eX = lF
		eY = lG
		eZ = lH
		e0 = lI
		goto P
	}
	j = lx
	k = ly
	l = lz
	n = lA
	o = lB
	p = lC
	q = lD
	r = lE
	s = lF
	t = lG
	u = lH
	v = lI
b:
	FZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < FZ {
		eQ = j
		eR = k
		eS = l
		eT = n
		eU = p
		eV = q
		eW = r
		eX = s
		eY = t
		eZ = u
		e0 = v
		goto P
	}
	F0 = FZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = F0
	if F0 != 0 {
		eQ = j
		eR = k
		eS = l
		eT = n
		eU = p
		eV = q
		eW = r
		eX = s
		eY = t
		eZ = u
		e0 = v
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	eQ = j
	eR = k
	eS = l
	eT = n
	eU = p
	eV = q
	eW = r
	eX = s
	eY = t
	eZ = u
	e0 = v
P:
	if eZ == 0 {
		g2 = eQ
		g3 = eR
		g4 = eS
		g5 = eT
		g6 = eU
		g7 = eV
		g8 = eW
		g9 = eX
		ha = eY
		hb = e0
		goto aa
	}
	gR = eQ
	gS = eR
	gT = eS
	gU = eT
	gV = eU
	gW = eV
	gX = eW
	gY = eX
	gZ = eY
	g0 = eZ
	g1 = e0
bb:
	F1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < F1 {
		g2 = gR
		g3 = gS
		g4 = gT
		g5 = gU
		g6 = gV
		g7 = gW
		g8 = gX
		g9 = gY
		ha = gZ
		hb = g1
		goto aa
	}
	F2 = F1 + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = F2
	if F2 != 0 {
		g2 = gR
		g3 = gS
		g4 = gT
		g5 = gU
		g6 = gV
		g7 = gW
		g8 = gX
		g9 = gY
		ha = gZ
		hb = g1
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
	g2 = gR
	g3 = gS
	g4 = gT
	g5 = gU
	g6 = gV
	g7 = gW
	g8 = gX
	g9 = gY
	ha = gZ
	hb = g1
aa:
	if ha == 0 {
		hm = g2
		hn = g3
		ho = g4
		hp = g5
		hq = g6
		hr = g7
		hs = g8
		ht = g9
		hu = hb
		goto ab
	}
	hc = g2
	hd = g3
	he = g4
	hf = g5
	hg = g6
	hh = g7
	hi = g8
	hj = g9
	hk = ha
	hl = hb
bc:
	F3 = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < F3 {
		hm = hc
		hn = hd
		ho = he
		hp = hf
		hq = hg
		hr = hh
		hs = hi
		ht = hj
		hu = hl
		goto ab
	}
	F4 = F3 + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = F4
	if F4 != 0 {
		hm = hc
		hn = hd
		ho = he
		hp = hf
		hq = hg
		hr = hh
		hs = hi
		ht = hj
		hu = hl
		goto ab
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
	hm = hc
	hn = hd
	ho = he
	hp = hf
	hq = hg
	hr = hh
	hs = hi
	ht = hj
	hu = hl
ab:
	if hp == 0 {
		hv = hm
		hw = hn
		hx = ho
		dg = hq
		hy = hr
		hz = hs
		hA = ht
		hB = hu
		goto ac
	}
	i9 = hm
	ja = hn
	jb = ho
	jc = hp
	jd = hq
	je = hr
	jf = hs
	jg = ht
	jh = hu
e7:
	F5 = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < F5 {
		hv = i9
		hw = ja
		hx = jb
		dg = jd
		hy = je
		hz = jf
		hA = jg
		hB = jh
		goto ac
	}
	F6 = F5 + -1
	*(*int32)(unsafe.Add(a, uint32(jc))) = F6
	if F6 != 0 {
		hv = i9
		hw = ja
		hx = jb
		dg = jd
		hy = je
		hz = jf
		hA = jg
		hB = jh
		goto ac
	}
	m.Env.X_Py_Dealloc(m, jc)
	a = m.M
	hv = i9
	hw = ja
	hx = jb
	dg = jd
	hy = je
	hz = jf
	hA = jg
	hB = jh
ac:
	if dg == 0 {
		goto ad
	}
	F7 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < F7 {
		goto ad
	}
	F8 = F7 + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = F8
	if F8 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
ad:
	if hy == 0 {
		dh = hv
		di = hw
		dj = hx
		dk = hz
		dl = hA
		dm = hB
		goto ae
	}
	ji = hv
	jj = hw
	jk = hx
	jl = hy
	jm = hz
	jn = hA
	jo = hB
e8:
	F9 = *(*int32)(unsafe.Add(a, uint32(jl)))
	if 1073741823 < F9 {
		dh = ji
		di = jj
		dj = jk
		dk = jm
		dl = jn
		dm = jo
		goto ae
	}
	Ga = F9 + -1
	*(*int32)(unsafe.Add(a, uint32(jl))) = Ga
	if Ga != 0 {
		dh = ji
		di = jj
		dj = jk
		dk = jm
		dl = jn
		dm = jo
		goto ae
	}
	m.Env.X_Py_Dealloc(m, jl)
	a = m.M
	dh = ji
	di = jj
	dj = jk
	dk = jm
	dl = jn
	dm = jo
ae:
	if dh == 0 {
		goto af
	}
	Gb = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < Gb {
		goto af
	}
	Gc = Gb + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = Gc
	if Gc != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
af:
	if dl == 0 {
		goto ag
	}
	Gd = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < Gd {
		goto ag
	}
	Ge = Gd + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = Ge
	if Ge != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
ag:
	if dk == 0 {
		goto ah
	}
	Gf = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < Gf {
		goto ah
	}
	Gg = Gf + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = Gg
	if Gg != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
ah:
	jp = 1
	if dm == 0 {
		e = jp
		d = di
		f = dj
		goto a
	}
	Gh = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < Gh {
		e = jp
		d = di
		f = dj
		goto a
	}
	Gi = Gh + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = Gi
	if Gi != 0 {
		e = jp
		d = di
		f = dj
		goto a
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
	e = jp
	d = di
	f = dj
	goto a
c:
	Gj = 1
	e = Gj
	d = b
	f = Gj
	goto a
bd:
	i8 = 0
	aM = FP
	aN = b
	aO = FQ
	az = FR
	aP = i8
	aQ = FS
	aR = i8
	aS = FT
	aT = FU
	aU = FV
	aV = FW
	aW = i8
	aX = i8
	goto k
e:
	i7 = 0
	FP = i7
	FQ = K
	FR = L
	FS = N
	FT = O
	FU = i7
	FV = i7
	FW = i7
	goto bd
e2:
	mI = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < mI {
		goto be
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = mJ
	if mJ != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
be:
	hN = 0
	HI = m.G1
	HJ = *(*int32)(unsafe.Add(a, uint32(HI)+uint32(_consts[17])))
	dq = Fn252(m, HJ, hN, hN)
	a = m.M
	if dq == 0 {
		e = 1
		d = b
		f = 2
		goto a
	}
	mK = m.G1
	HK = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[1])))
	HL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[17])))
	HM = m.Env.PyDict_SetItem(m, HK, HL, dq)
	a = m.M
	if !(0 <= HM) {
		gN = 2
		gO = dq
		gP = hN
		gQ = 0
		goto O
	}
	mL = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < mL {
		goto bf
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = mM
	if mM != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
bf:
	mN = m.G1
	HN = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HN
	mO = 1
	HO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[19])))
	cr = Fn252(m, HO, b+48, mO)
	a = m.M
	if cr == 0 {
		e = mO
		d = b
		f = 3
		goto a
	}
	mP = 3
	HP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(HP)+uint32(_consts[18])))
	dr = Fn253(m, cr, mQ)
	a = m.M
	if dr == 0 {
		gN = mP
		gO = cr
		gP = hN
		gQ = 0
		goto O
	}
	mR = 0
	HQ = m.G1
	HR = *(*int32)(unsafe.Add(a, uint32(HQ)+uint32(_consts[1])))
	HS = m.Env.PyDict_SetItem(m, HR, mQ, dr)
	a = m.M
	if HS < mR {
		K = mP
		L = cr
		N = dr
		O = mR
		goto e
	}
	mS = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < mS {
		goto bg
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = mT
	if mT != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
bg:
	mU = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < mU {
		goto bh
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = mV
	if mV != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
bh:
	mW = m.G1
	HT = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HT
	mX = 1
	HU = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[21])))
	cs = Fn252(m, HU, b+48, mX)
	a = m.M
	if cs == 0 {
		e = mX
		d = b
		f = 4
		goto a
	}
	mY = 4
	HV = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(HV)+uint32(_consts[20])))
	ds = Fn253(m, cs, mZ)
	a = m.M
	if ds == 0 {
		A = mY
		B = cs
		goto d
	}
	m0 = 0
	HW = m.G1
	HX = *(*int32)(unsafe.Add(a, uint32(HW)+uint32(_consts[1])))
	HY = m.Env.PyDict_SetItem(m, HX, mZ, ds)
	a = m.M
	if HY < m0 {
		K = mY
		L = cs
		N = ds
		O = m0
		goto e
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < m1 {
		goto bi
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = m2
	if m2 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
bi:
	m3 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < m3 {
		goto bj
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = m4
	if m4 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
bj:
	m5 = m.G1
	HZ = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HZ
	m6 = 1
	H0 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[23])))
	ct = Fn252(m, H0, b+48, m6)
	a = m.M
	if ct != 0 {
		goto e9
	}
	e = m6
	d = b
	f = 5
	goto a
d:
	Fq = 0
	gN = A
	gO = B
	gP = Fq
	gQ = Fq
	goto O
e9:
	m7 = 5
	H1 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(H1)+uint32(_consts[22])))
	dt = Fn253(m, ct, m8)
	a = m.M
	if dt == 0 {
		A = m7
		B = ct
		goto d
	}
	m9 = 0
	H2 = m.G1
	H3 = *(*int32)(unsafe.Add(a, uint32(H2)+uint32(_consts[1])))
	H4 = m.Env.PyDict_SetItem(m, H3, m8, dt)
	a = m.M
	if H4 < m9 {
		K = m7
		L = ct
		N = dt
		O = m9
		goto e
	}
	na = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < na {
		goto bk
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = nb
	if nb != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
bk:
	nc = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < nc {
		goto bl
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = nd
	if nd != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
bl:
	ne = m.G1
	H5 = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H5
	nf = 1
	H6 = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[25])))
	cu = Fn252(m, H6, b+48, nf)
	a = m.M
	if cu == 0 {
		e = nf
		d = b
		f = 6
		goto a
	}
	ng = 6
	H7 = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(H7)+uint32(_consts[24])))
	du = Fn253(m, cu, nh)
	a = m.M
	if du == 0 {
		A = ng
		B = cu
		goto d
	}
	ni = 0
	H8 = m.G1
	H9 = *(*int32)(unsafe.Add(a, uint32(H8)+uint32(_consts[1])))
	Ia = m.Env.PyDict_SetItem(m, H9, nh, du)
	a = m.M
	if Ia < ni {
		K = ng
		L = cu
		N = du
		O = ni
		goto e
	}
	nj = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < nj {
		goto bm
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = nk
	if nk != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
bm:
	nl = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < nl {
		goto bn
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = nm
	if nm != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
bn:
	nn = m.G1
	Ib = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ib
	hO = 1
	Ic = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[27])))
	cv = Fn252(m, Ic, b+48, hO)
	a = m.M
	if cv == 0 {
		e = hO
		d = b
		f = 7
		goto a
	}
	no = 7
	Id = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(Id)+uint32(_consts[26])))
	dv = Fn253(m, cv, np)
	a = m.M
	if dv == 0 {
		A = no
		B = cv
		goto d
	}
	nq = 0
	Ie = m.G1
	If = *(*int32)(unsafe.Add(a, uint32(Ie)+uint32(_consts[1])))
	Ig = m.Env.PyDict_SetItem(m, If, np, dv)
	a = m.M
	if Ig < nq {
		K = no
		L = cv
		N = dv
		O = nq
		goto e
	}
	nr = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < nr {
		goto bo
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = ns
	if ns != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
bo:
	nt = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < nt {
		goto bp
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = nu
	if nu != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
bp:
	hP = m.G1
	Ih = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ih
	Ii = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ii
	Ij = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ij
	Ik = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[31])))
	aB = Fn252(m, Ik, b+48, 3)
	a = m.M
	if aB == 0 {
		e = hO
		d = b
		f = 8
		goto a
	}
	jM = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[30])))
	nw = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[29])))
	dw = 8
	nx = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[28])))
	dx = Fn253(m, aB, nx)
	a = m.M
	if dx == 0 {
		A = dw
		B = aB
		goto d
	}
	ny = 0
	Il = m.G1
	Im = *(*int32)(unsafe.Add(a, uint32(Il)+uint32(_consts[1])))
	In = m.Env.PyDict_SetItem(m, Im, nx, dx)
	a = m.M
	if In < ny {
		G = dw
		H = aB
		I = dx
		J = ny
		goto f
	}
	nz = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < nz {
		goto bq
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = nA
	if nA != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
bq:
	dy = Fn253(m, aB, nw)
	a = m.M
	if dy == 0 {
		A = dw
		B = aB
		goto d
	}
	nB = 0
	Io = m.G1
	Ip = *(*int32)(unsafe.Add(a, uint32(Io)+uint32(_consts[1])))
	Iq = m.Env.PyDict_SetItem(m, Ip, nw, dy)
	a = m.M
	if Iq < nB {
		G = dw
		H = aB
		I = dy
		J = nB
		goto f
	}
	nC = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < nC {
		goto br
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = nD
	if nD != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
br:
	dz = Fn253(m, aB, nv)
	a = m.M
	if dz == 0 {
		A = dw
		B = aB
		goto d
	}
	nE = 0
	Ir = m.G1
	Is = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[1])))
	It = m.Env.PyDict_SetItem(m, Is, nv, dz)
	a = m.M
	if It < nE {
		K = dw
		L = aB
		N = dz
		O = nE
		goto e
	}
	nF = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < nF {
		goto bs
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = nG
	if nG != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
bs:
	nH = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < nH {
		goto bt
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = nI
	if nI != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bt:
	W = m.G1
	Iu = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Iu
	Iv = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Iv
	Iw = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Iw
	Ix = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Ix
	Iy = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Iy
	Iz = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Iz
	IA = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = IA
	IB = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = IB
	IC = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = IC
	ID = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ID
	ae5 = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae5
	IE = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = IE
	IF = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = IF
	IG = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = IG
	IH = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = IH
	II = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[47])))
	dA = Fn252(m, II, b+48, 16)
	a = m.M
	if dA != 0 {
		goto fa
	}
	e = hO
	d = b
	f = 9
	goto a
ai:
	Fp = 0
	FP = Fp
	FQ = lr
	FR = ls
	FS = lt
	FT = Fp
	FU = lu
	FV = lv
	FW = lw
	goto bd
f:
	Fo = 0
	lr = G
	ls = H
	lt = I
	lu = Fo
	lv = J
	lw = Fo
	goto ai
fa:
	ag = m.G1
	IJ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = IJ
	IK = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = IK
	IL = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = IL
	IM = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = IM
	IN = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = IN
	IO = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = IO
	IP = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = IP
	IQ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = IQ
	IR = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = IR
	IS = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = IS
	ae6 = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae6
	IT = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = IT
	IU = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = IU
	IV = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = IV
	IW = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = IW
	jN = 0
fb:
	nJ = *(*int32)(unsafe.Add(a, uint32(b+48+jN)))
	dB = Fn253(m, dA, nJ)
	a = m.M
	if dB == 0 {
		goto bu
	}
	IX = m.G1
	IY = *(*int32)(unsafe.Add(a, uint32(IX)+uint32(_consts[1])))
	IZ = m.Env.PyDict_SetItem(m, IY, nJ, dB)
	a = m.M
	if IZ < 0 {
		goto bu
	}
	nK = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < nK {
		goto bv
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = nL
	if nL != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
bv:
	nM = jN + 4
	if nM != 64 {
		jN = nM
		goto fb
	}
	nN = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < nN {
		goto bw
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = nO
	if nO != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
bw:
	nP = m.G1
	I0 = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I0
	w = 1
	I1 = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[49])))
	cw = Fn252(m, I1, b+48, w)
	a = m.M
	if cw != 0 {
		goto fc
	}
	e = w
	d = b
	f = 28
	goto a
H:
	Fn = 0
	lr = gJ
	ls = gK
	lt = gL
	lu = gM
	lv = Fn
	lw = Fn
	goto ai
fc:
	nQ = 28
	I2 = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(I2)+uint32(_consts[48])))
	dC = Fn253(m, cw, nR)
	a = m.M
	if dC == 0 {
		A = nQ
		B = cw
		goto d
	}
	nS = 0
	I3 = m.G1
	I4 = *(*int32)(unsafe.Add(a, uint32(I3)+uint32(_consts[1])))
	I5 = m.Env.PyDict_SetItem(m, I4, nR, dC)
	a = m.M
	if I5 < nS {
		K = nQ
		L = cw
		N = dC
		O = nS
		goto e
	}
	nT = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < nT {
		goto bx
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = nU
	if nU != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
bx:
	nV = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < nV {
		goto by
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = nW
	if nW != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
by:
	hQ = m.G1
	I6 = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I6
	ae7 = *(*int64)(unsafe.Add(a, uint32(hQ)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ae7
	I7 = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I7
	I8 = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[53])))
	X = Fn252(m, I8, b+48, 4)
	a = m.M
	if X != 0 {
		goto fd
	}
	e = w
	d = b
	f = 30
	goto a
bu:
	gJ = 9
	gK = dA
	gL = dB
	gM = 0
	goto H
fd:
	hR = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[52])))
	nY = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[54])))
	nZ = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[51])))
	bU = 30
	n0 = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[50])))
	dD = Fn253(m, X, n0)
	a = m.M
	if dD == 0 {
		A = bU
		B = X
		goto d
	}
	n1 = 0
	I9 = m.G1
	Ja = *(*int32)(unsafe.Add(a, uint32(I9)+uint32(_consts[1])))
	Jb = m.Env.PyDict_SetItem(m, Ja, n0, dD)
	a = m.M
	if Jb < n1 {
		G = bU
		H = X
		I = dD
		J = n1
		goto f
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < n2 {
		goto bz
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = n3
	if n3 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
bz:
	dE = Fn253(m, X, nZ)
	a = m.M
	if dE == 0 {
		A = bU
		B = X
		goto d
	}
	n4 = 0
	Jc = m.G1
	Jd = *(*int32)(unsafe.Add(a, uint32(Jc)+uint32(_consts[1])))
	Je = m.Env.PyDict_SetItem(m, Jd, nZ, dE)
	a = m.M
	if Je < n4 {
		G = bU
		H = X
		I = dE
		J = n4
		goto f
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < n5 {
		goto bA
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = n6
	if n6 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
bA:
	dF = Fn253(m, X, nY)
	a = m.M
	if dF == 0 {
		A = bU
		B = X
		goto d
	}
	n7 = 0
	Jf = m.G1
	Jg = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[1])))
	Jh = m.Env.PyDict_SetItem(m, Jg, nY, dF)
	a = m.M
	if Jh < n7 {
		G = bU
		H = X
		I = dF
		J = n7
		goto f
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < n8 {
		goto bB
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = n9
	if n9 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
bB:
	dG = Fn253(m, X, nX)
	a = m.M
	if dG == 0 {
		A = bU
		B = X
		goto d
	}
	oa = 0
	Ji = m.G1
	Jj = *(*int32)(unsafe.Add(a, uint32(Ji)+uint32(_consts[1])))
	Jk = m.Env.PyDict_SetItem(m, Jj, nX, dG)
	a = m.M
	if Jk < oa {
		K = bU
		L = X
		N = dG
		O = oa
		goto e
	}
	ob = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < ob {
		goto bC
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = oc
	if oc != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
bC:
	od = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < od {
		goto bD
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = oe
	if oe != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bD:
	e4 = m.G1
	Jl = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Jl
	Jm = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Jm
	Jn = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Jn
	Jo = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Jo
	Jp = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[59])))
	Y = Fn252(m, Jp, b+48, 4)
	a = m.M
	if Y == 0 {
		e = w
		d = b
		f = 31
		goto a
	}
	hS = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[58])))
	og = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[57])))
	oh = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[56])))
	bV = 31
	oi = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[55])))
	dH = Fn253(m, Y, oi)
	a = m.M
	if dH == 0 {
		A = bV
		B = Y
		goto d
	}
	oj = 0
	Jq = m.G1
	Jr = *(*int32)(unsafe.Add(a, uint32(Jq)+uint32(_consts[1])))
	Js = m.Env.PyDict_SetItem(m, Jr, oi, dH)
	a = m.M
	if Js < oj {
		G = bV
		H = Y
		I = dH
		J = oj
		goto f
	}
	ok = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < ok {
		goto bE
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = ol
	if ol != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
bE:
	dI = Fn253(m, Y, oh)
	a = m.M
	if dI == 0 {
		A = bV
		B = Y
		goto d
	}
	om = 0
	Jt = m.G1
	Ju = *(*int32)(unsafe.Add(a, uint32(Jt)+uint32(_consts[1])))
	Jv = m.Env.PyDict_SetItem(m, Ju, oh, dI)
	a = m.M
	if Jv < om {
		G = bV
		H = Y
		I = dI
		J = om
		goto f
	}
	on = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < on {
		goto bF
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = oo
	if oo != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
bF:
	dJ = Fn253(m, Y, og)
	a = m.M
	if dJ == 0 {
		A = bV
		B = Y
		goto d
	}
	op = 0
	Jw = m.G1
	Jx = *(*int32)(unsafe.Add(a, uint32(Jw)+uint32(_consts[1])))
	Jy = m.Env.PyDict_SetItem(m, Jx, og, dJ)
	a = m.M
	if Jy < op {
		G = bV
		H = Y
		I = dJ
		J = op
		goto f
	}
	oq = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < oq {
		goto bG
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = or
	if or != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
bG:
	dK = Fn253(m, Y, of)
	a = m.M
	if dK == 0 {
		A = bV
		B = Y
		goto d
	}
	os = 0
	Jz = m.G1
	JA = *(*int32)(unsafe.Add(a, uint32(Jz)+uint32(_consts[1])))
	JB = m.Env.PyDict_SetItem(m, JA, of, dK)
	a = m.M
	if JB < os {
		K = bV
		L = Y
		N = dK
		O = os
		goto e
	}
	ot = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < ot {
		goto bH
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = ou
	if ou != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
bH:
	ov = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ov {
		goto bI
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ow
	if ow != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bI:
	jO = m.G1
	JC = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = JC
	JD = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = JD
	JE = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[62])))
	a4 = Fn252(m, JE, b+48, 2)
	a = m.M
	if a4 == 0 {
		e = w
		d = b
		f = 32
		goto a
	}
	ox = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[61])))
	hT = 32
	oz = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[60])))
	dL = Fn253(m, a4, oz)
	a = m.M
	if dL == 0 {
		A = hT
		B = a4
		goto d
	}
	oA = 0
	JF = m.G1
	JG = *(*int32)(unsafe.Add(a, uint32(JF)+uint32(_consts[1])))
	JH = m.Env.PyDict_SetItem(m, JG, oz, dL)
	a = m.M
	if JH < oA {
		G = hT
		H = a4
		I = dL
		J = oA
		goto f
	}
	oB = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < oB {
		goto bJ
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = oC
	if oC != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
bJ:
	dM = Fn253(m, a4, oy)
	a = m.M
	if dM == 0 {
		A = hT
		B = a4
		goto d
	}
	oD = 0
	JI = m.G1
	JJ = *(*int32)(unsafe.Add(a, uint32(JI)+uint32(_consts[1])))
	JK = m.Env.PyDict_SetItem(m, JJ, oy, dM)
	a = m.M
	if JK < oD {
		K = hT
		L = a4
		N = dM
		O = oD
		goto e
	}
	oE = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < oE {
		goto bK
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = oF
	if oF != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
bK:
	oG = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < oG {
		goto bL
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = oH
	if oH != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bL:
	e5 = m.G1
	JL = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = JL
	JM = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = JM
	JN = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = JN
	JO = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = JO
	JP = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[67])))
	Z = Fn252(m, JP, b+48, 4)
	a = m.M
	if Z == 0 {
		e = w
		d = b
		f = 33
		goto a
	}
	hU = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[66])))
	oJ = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[65])))
	oK = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[64])))
	bW = 33
	oL = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[63])))
	dN = Fn253(m, Z, oL)
	a = m.M
	if dN == 0 {
		A = bW
		B = Z
		goto d
	}
	oM = 0
	JQ = m.G1
	JR = *(*int32)(unsafe.Add(a, uint32(JQ)+uint32(_consts[1])))
	JS = m.Env.PyDict_SetItem(m, JR, oL, dN)
	a = m.M
	if JS < oM {
		G = bW
		H = Z
		I = dN
		J = oM
		goto f
	}
	oN = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < oN {
		goto bM
	}
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = oO
	if oO != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
bM:
	dO = Fn253(m, Z, oK)
	a = m.M
	if dO == 0 {
		ak = bW
		al = Z
		goto h
	}
	oP = 0
	JT = m.G1
	JU = *(*int32)(unsafe.Add(a, uint32(JT)+uint32(_consts[1])))
	JV = m.Env.PyDict_SetItem(m, JU, oK, dO)
	a = m.M
	if JV < oP {
		G = bW
		H = Z
		I = dO
		J = oP
		goto f
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < oQ {
		goto bN
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = oR
	if oR != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
bN:
	dP = Fn253(m, Z, oJ)
	a = m.M
	if dP == 0 {
		ak = bW
		al = Z
		goto h
	}
	oS = 0
	JW = m.G1
	JX = *(*int32)(unsafe.Add(a, uint32(JW)+uint32(_consts[1])))
	JY = m.Env.PyDict_SetItem(m, JX, oJ, dP)
	a = m.M
	if JY < oS {
		G = bW
		H = Z
		I = dP
		J = oS
		goto f
	}
	oT = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < oT {
		goto bO
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = oU
	if oU != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
bO:
	dQ = Fn253(m, Z, oI)
	a = m.M
	if dQ == 0 {
		ak = bW
		al = Z
		goto h
	}
	oV = 0
	JZ = m.G1
	J0 = *(*int32)(unsafe.Add(a, uint32(JZ)+uint32(_consts[1])))
	J1 = m.Env.PyDict_SetItem(m, J0, oI, dQ)
	a = m.M
	if J1 < oV {
		K = bW
		L = Z
		N = dQ
		O = oV
		goto e
	}
	oW = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < oW {
		goto bP
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = oX
	if oX != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
bP:
	oY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < oY {
		goto bQ
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = oZ
	if oZ != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bQ:
	bX = m.G1
	J2 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J2
	J3 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J3
	J4 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J4
	J5 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J5
	J6 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J6
	J7 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J7
	J8 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J8
	J9 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[75])))
	dR = Fn252(m, J9, b+48, 7)
	a = m.M
	if dR != 0 {
		goto fe
	}
	e = w
	d = b
	f = 34
	goto a
y:
	gN = dd
	gO = de
	gP = 0
	gQ = df
	goto O
h:
	dd = ak
	de = al
	df = 0
	goto y
fe:
	cx = m.G1
	Ka = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ka
	Kb = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Kb
	Kc = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Kc
	Kd = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Kd
	Ke = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ke
	Kf = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Kf
	Kg = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Kg
	jP = 0
ff:
	o0 = *(*int32)(unsafe.Add(a, uint32(b+48+jP)))
	dS = Fn253(m, dR, o0)
	a = m.M
	if dS == 0 {
		goto bR
	}
	Kh = m.G1
	Ki = *(*int32)(unsafe.Add(a, uint32(Kh)+uint32(_consts[1])))
	Kj = m.Env.PyDict_SetItem(m, Ki, o0, dS)
	a = m.M
	if Kj < 0 {
		goto bR
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < o1 {
		goto bS
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = o2
	if o2 != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
bS:
	o3 = jP + 4
	if o3 != 28 {
		jP = o3
		goto ff
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < o4 {
		goto bT
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = o5
	if o5 != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
bT:
	jQ = m.G1
	Kk = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Kk
	Kl = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Kl
	Km = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[78])))
	a5 = Fn252(m, Km, b+48, 2)
	a = m.M
	if a5 != 0 {
		goto fg
	}
	e = w
	d = b
	f = 43
	goto a
bU:
	p6 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < p6 {
		goto bV
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = p7
	if p7 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bV:
	if p5 == 0 {
		goto Q
	}
	p8 = m.G1
	LO = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = LO
	LP = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[80])))
	cy = Fn252(m, LP, b+48, 1)
	a = m.M
	if cy != 0 {
		goto fh
	}
	e = 1
	d = b
	f = 75
	goto a
bW:
	gJ = 57
	gK = d5
	gL = d6
	gM = 0
	goto H
bX:
	gJ = 47
	gK = d3
	gL = d4
	gM = 0
	goto H
bR:
	gJ = 34
	gK = dR
	gL = dS
	gM = 0
	goto H
fg:
	o6 = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[77])))
	hV = 43
	o8 = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[76])))
	dT = Fn253(m, a5, o8)
	a = m.M
	if dT == 0 {
		ak = hV
		al = a5
		goto h
	}
	o9 = 0
	Kn = m.G1
	Ko = *(*int32)(unsafe.Add(a, uint32(Kn)+uint32(_consts[1])))
	Kp = m.Env.PyDict_SetItem(m, Ko, o8, dT)
	a = m.M
	if Kp < o9 {
		G = hV
		H = a5
		I = dT
		J = o9
		goto f
	}
	pa = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < pa {
		goto bY
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = pb
	if pb != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
bY:
	dU = Fn253(m, a5, o7)
	a = m.M
	if dU == 0 {
		ak = hV
		al = a5
		goto h
	}
	pc = 0
	Kq = m.G1
	Kr = *(*int32)(unsafe.Add(a, uint32(Kq)+uint32(_consts[1])))
	Ks = m.Env.PyDict_SetItem(m, Kr, o7, dU)
	a = m.M
	if Ks < pc {
		K = hV
		L = a5
		N = dU
		O = pc
		goto e
	}
	pd = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < pd {
		goto bZ
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = pe
	if pe != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
bZ:
	pf = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < pf {
		goto b0
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = pg
	if pg != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
b0:
	jR = m.G1
	Kt = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Kt
	ae8 = *(*int64)(unsafe.Add(a, uint32(jR)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ae8
	Ku = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[83])))
	aC = Fn252(m, Ku, b+48, 3)
	a = m.M
	if aC == 0 {
		e = w
		d = b
		f = 44
		goto a
	}
	jS = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[84])))
	pi = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[82])))
	dV = 44
	pj = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[81])))
	dW = Fn253(m, aC, pj)
	a = m.M
	if dW == 0 {
		ak = dV
		al = aC
		goto h
	}
	pk = 0
	Kv = m.G1
	Kw = *(*int32)(unsafe.Add(a, uint32(Kv)+uint32(_consts[1])))
	Kx = m.Env.PyDict_SetItem(m, Kw, pj, dW)
	a = m.M
	if Kx < pk {
		G = dV
		H = aC
		I = dW
		J = pk
		goto f
	}
	pl = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < pl {
		goto b1
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = pm
	if pm != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
b1:
	dX = Fn253(m, aC, pi)
	a = m.M
	if dX == 0 {
		ak = dV
		al = aC
		goto h
	}
	pn = 0
	Ky = m.G1
	Kz = *(*int32)(unsafe.Add(a, uint32(Ky)+uint32(_consts[1])))
	KA = m.Env.PyDict_SetItem(m, Kz, pi, dX)
	a = m.M
	if KA < pn {
		G = dV
		H = aC
		I = dX
		J = pn
		goto f
	}
	po = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < po {
		goto b2
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = pp
	if pp != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
b2:
	dY = Fn253(m, aC, ph)
	a = m.M
	if dY == 0 {
		ak = dV
		al = aC
		goto h
	}
	pq = 0
	KB = m.G1
	KC = *(*int32)(unsafe.Add(a, uint32(KB)+uint32(_consts[1])))
	KD = m.Env.PyDict_SetItem(m, KC, ph, dY)
	a = m.M
	if KD < pq {
		K = dV
		L = aC
		N = dY
		O = pq
		goto e
	}
	pr = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < pr {
		goto b3
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = ps
	if ps != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
b3:
	pt = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < pt {
		goto b4
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = pu
	if pu != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
b4:
	jT = m.G1
	KE = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = KE
	KF = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = KF
	KG = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[87])))
	a6 = Fn252(m, KG, b+48, 2)
	a = m.M
	if a6 == 0 {
		e = w
		d = b
		f = 45
		goto a
	}
	pv = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[86])))
	hW = 45
	px = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[85])))
	dZ = Fn253(m, a6, px)
	a = m.M
	if dZ == 0 {
		ak = hW
		al = a6
		goto h
	}
	py = 0
	KH = m.G1
	KI = *(*int32)(unsafe.Add(a, uint32(KH)+uint32(_consts[1])))
	KJ = m.Env.PyDict_SetItem(m, KI, px, dZ)
	a = m.M
	if KJ < py {
		G = hW
		H = a6
		I = dZ
		J = py
		goto f
	}
	pz = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < pz {
		goto b5
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = pA
	if pA != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
b5:
	d0 = Fn253(m, a6, pw)
	a = m.M
	if d0 == 0 {
		ak = hW
		al = a6
		goto h
	}
	pB = 0
	KK = m.G1
	KL = *(*int32)(unsafe.Add(a, uint32(KK)+uint32(_consts[1])))
	KM = m.Env.PyDict_SetItem(m, KL, pw, d0)
	a = m.M
	if KM < pB {
		K = hW
		L = a6
		N = d0
		O = pB
		goto e
	}
	pC = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < pC {
		goto b6
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = pD
	if pD != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
b6:
	pE = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < pE {
		goto b7
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = pF
	if pF != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
b7:
	jU = m.G1
	KN = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = KN
	KO = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = KO
	KP = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[90])))
	a7 = Fn252(m, KP, b+48, 2)
	a = m.M
	if a7 == 0 {
		e = w
		d = b
		f = 46
		goto a
	}
	pG = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[89])))
	hX = 46
	pI = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[88])))
	d1 = Fn253(m, a7, pI)
	a = m.M
	if d1 == 0 {
		ak = hX
		al = a7
		goto h
	}
	pJ = 0
	KQ = m.G1
	KR = *(*int32)(unsafe.Add(a, uint32(KQ)+uint32(_consts[1])))
	KS = m.Env.PyDict_SetItem(m, KR, pI, d1)
	a = m.M
	if KS < pJ {
		G = hX
		H = a7
		I = d1
		J = pJ
		goto f
	}
	pK = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < pK {
		goto b8
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = pL
	if pL != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
b8:
	d2 = Fn253(m, a7, pH)
	a = m.M
	if d2 == 0 {
		ak = hX
		al = a7
		goto h
	}
	pM = 0
	KT = m.G1
	KU = *(*int32)(unsafe.Add(a, uint32(KT)+uint32(_consts[1])))
	KV = m.Env.PyDict_SetItem(m, KU, pH, d2)
	a = m.M
	if KV < pM {
		K = hX
		L = a7
		N = d2
		O = pM
		goto e
	}
	pN = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < pN {
		goto b9
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = pO
	if pO != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
b9:
	pP = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < pP {
		goto ca
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = pQ
	if pQ != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ca:
	bp = m.G1
	KW = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = KW
	KX = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = KX
	KY = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = KY
	KZ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = KZ
	K0 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K0
	K1 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K1
	K2 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K2
	K3 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K3
	K4 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[99])))
	d3 = Fn252(m, K4, b+48, 8)
	a = m.M
	if d3 == 0 {
		e = w
		d = b
		f = 47
		goto a
	}
	bY = m.G1
	K5 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K5
	K6 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K6
	K7 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K7
	K8 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K8
	K9 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K9
	La = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = La
	Lb = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Lb
	Lc = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Lc
	jV = 0
fi:
	pR = *(*int32)(unsafe.Add(a, uint32(b+48+jV)))
	d4 = Fn253(m, d3, pR)
	a = m.M
	if d4 == 0 {
		goto bX
	}
	Ld = m.G1
	Le = *(*int32)(unsafe.Add(a, uint32(Ld)+uint32(_consts[1])))
	Lf = m.Env.PyDict_SetItem(m, Le, pR, d4)
	a = m.M
	if Lf < 0 {
		goto bX
	}
	pS = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < pS {
		goto cb
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = pT
	if pT != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
cb:
	pU = jV + 4
	if pU != 32 {
		jV = pU
		goto fi
	}
	pV = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < pV {
		goto cc
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = pW
	if pW != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
cc:
	am = m.G1
	Lg = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Lg
	Lh = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Lh
	Li = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Li
	Lj = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Lj
	Lk = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Lk
	Ll = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Ll
	Lm = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Lm
	ae9 = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = ae9
	Ln = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Ln
	Lo = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Lo
	Lp = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Lp
	Lq = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Lq
	Lr = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Lr
	Ls = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[113])))
	d5 = Fn252(m, Ls, b+48, 14)
	a = m.M
	if d5 == 0 {
		e = w
		d = b
		f = 57
		goto a
	}
	aD = m.G1
	Lt = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Lt
	Lu = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Lu
	Lv = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Lv
	Lw = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Lw
	Lx = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Lx
	Ly = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Ly
	Lz = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Lz
	afa = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = afa
	LA = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = LA
	LB = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = LB
	LC = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = LC
	LD = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = LD
	LE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = LE
	jW = 0
fj:
	pX = *(*int32)(unsafe.Add(a, uint32(b+48+jW)))
	d6 = Fn253(m, d5, pX)
	a = m.M
	if d6 == 0 {
		goto bW
	}
	LF = m.G1
	LG = *(*int32)(unsafe.Add(a, uint32(LF)+uint32(_consts[1])))
	LH = m.Env.PyDict_SetItem(m, LG, pX, d6)
	a = m.M
	if LH < 0 {
		goto bW
	}
	pY = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < pY {
		goto cd
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = pZ
	if pZ != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
cd:
	p0 = jW + 4
	if p0 != 56 {
		jW = p0
		goto fj
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < p1 {
		goto ce
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = p2
	if p2 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
ce:
	LI = m.G1
	LJ = *(*int32)(unsafe.Add(a, uint32(LI)+uint32(_consts[32])))
	a8 = Fn254(m, LJ)
	a = m.M
	if a8 == 0 {
		e = w
		d = b
		f = 74
		goto a
	}
	LK = m.G9
	if a8 == LK {
		goto cf
	}
	LL = m.G10
	if a8 == LL {
		goto cf
	}
	LM = m.G5
	if a8 != LM {
		goto fk
	}
cf:
	LN = m.G9
	p5 = base.B2i32(a8 == LN)
	goto bU
fk:
	p3 = 0
	p4 = m.Env.PyObject_IsTrue(m, a8)
	a = m.M
	if p3 <= p4 {
		p5 = p4
		goto bU
	}
	dd = 74
	de = a8
	df = p3
	goto y
R:
	Fm = 0
	Fr = iU
	Fs = iV
	Ft = Fm
	Fu = iW
	Fv = Fm
	goto e3
z:
	iT = 0
	Fx = iT
	Fy = da
	Fz = db
	FA = dc
	FB = iT
	FC = iT
	FD = iT
	goto e4
S:
	eP = 0
	hc = eP
	hd = b
	he = iQ
	hf = iR
	hg = eP
	hh = eP
	hi = eP
	hj = eP
	hk = iS
	hl = eP
	goto bc
aj:
	eO = 0
	hc = eO
	hd = b
	he = 103
	hf = lq
	hg = eO
	hh = eO
	hi = eO
	hj = eO
	hk = br
	hl = eO
	goto bc
cg:
	c9 = 0
	gR = c9
	gS = b
	gT = Fj
	gU = c9
	gV = c9
	gW = c9
	gX = c9
	gY = c9
	gZ = c9
	g0 = Fk
	g1 = Fl
	goto bb
ch:
	Fi = 0
	iX = Fa
	iY = Fb
	iZ = Fc
	i0 = Fi
	i1 = Fi
	i2 = Fd
	i3 = Fe
	i4 = Ff
	i5 = Fg
	i6 = Fh
	goto Z
I:
	lp = 0
	j = gB
	k = b
	l = gC
	n = gD
	o = gE
	p = gF
	q = gG
	r = lp
	s = lp
	t = gH
	u = gI
	v = lp
	goto b
j:
	gB = 0
	gC = as
	gD = at
	gE = au
	gF = av
	gG = aw
	gH = ax
	gI = ay
	goto I
ci:
	E9 = 0
	as = E4
	at = E5
	au = E6
	av = E9
	aw = E9
	ax = E7
	ay = E8
	goto j
t:
	E3 = 0
	aM = cj
	aN = b
	aO = ck
	az = cl
	aP = E3
	aQ = ab
	aR = E3
	aS = cm
	aT = cn
	aU = co
	aV = cp
	aW = aa
	aX = aE
	goto k
cj:
	cj = EY
	ck = EZ
	cl = Q
	cm = 0
	cn = E0
	co = E1
	cp = E2
	goto t
ak:
	iP = 0
	EY = iP
	EZ = lo
	E0 = iP
	E1 = iP
	E2 = iP
	goto cj
al:
	gA = 0
	aM = gA
	aN = b
	aO = j5
	az = Q
	aP = bt
	aQ = ab
	aR = gA
	aS = gA
	aT = gA
	aU = ln
	aV = gA
	aW = aa
	aX = aE
	goto k
ck:
	gz = 0
	aM = gz
	aN = b
	aO = EV
	az = Q
	aP = gz
	aQ = ab
	aR = EW
	aS = EX
	aT = gz
	aU = gz
	aV = gz
	aW = aa
	aX = aE
	goto k
cl:
	lm = 0
	j = lm
	k = b
	l = kd
	n = EP
	o = g
	p = EQ
	q = ER
	r = ES
	s = lm
	t = ET
	u = EU
	v = lm
	goto b
am:
	EP = lj
	EQ = 0
	ER = i
	ES = lk
	ET = h
	EU = ll
	goto cl
u:
	EO = 0
	as = ci
	at = c
	au = g
	av = EO
	aw = i
	ax = h
	ay = EO
	goto j
i:
	lj = c
	lk = aj
	ll = x
	goto am
cm:
	tl = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < tl {
		goto cn
	}
	tm = tl + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = tm
	if tm != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
cn:
	if tk == 0 {
		goto T
	}
	cJ = m.Env.PyDict_New(m)
	a = m.M
	if cJ != 0 {
		goto fl
	}
	fh = 0
	j = fh
	k = b
	l = 336
	n = c
	o = g
	p = fh
	q = i
	r = kf
	s = fh
	t = h
	u = fh
	v = fh
	goto b
co:
	gJ = 79
	gK = ea
	gL = eb
	gM = 0
	goto H
Q:
	jZ = m.G1
	MF = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[1])))
	MG = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[114])))
	MH = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[115])))
	MI = m.Env.PyDict_SetItem(m, MF, MG, MH)
	a = m.M
	if 0 <= MI {
		goto fm
	}
	e = w
	d = b
	f = 93
	goto a
fh:
	p9 = 75
	LQ = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(LQ)+uint32(_consts[79])))
	d7 = Fn253(m, cy, qa)
	a = m.M
	if d7 == 0 {
		ak = p9
		al = cy
		goto h
	}
	qb = 0
	LR = m.G1
	LS = *(*int32)(unsafe.Add(a, uint32(LR)+uint32(_consts[1])))
	LT = m.Env.PyDict_SetItem(m, LS, qa, d7)
	a = m.M
	if LT < qb {
		K = p9
		L = cy
		N = d7
		O = qb
		goto e
	}
	qc = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < qc {
		goto cp
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = qd
	if qd != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
cp:
	qe = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < qe {
		goto cq
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = qf
	if qf != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
cq:
	qg = m.G1
	LU = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = LU
	LV = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[53])))
	cz = Fn252(m, LV, b+48, 1)
	a = m.M
	if cz == 0 {
		e = 1
		d = b
		f = 77
		goto a
	}
	qh = 77
	LW = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(LW)+uint32(_consts[116])))
	d8 = Fn253(m, cz, qi)
	a = m.M
	if d8 == 0 {
		ak = qh
		al = cz
		goto h
	}
	qj = 0
	LX = m.G1
	LY = *(*int32)(unsafe.Add(a, uint32(LX)+uint32(_consts[1])))
	LZ = m.Env.PyDict_SetItem(m, LY, qi, d8)
	a = m.M
	if LZ < qj {
		K = qh
		L = cz
		N = d8
		O = qj
		goto e
	}
	qk = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < qk {
		goto cr
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = ql
	if ql != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
cr:
	qm = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < qm {
		goto cs
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = qn
	if qn != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
cs:
	qo = m.G1
	L0 = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L0
	L3 = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[90])))
	cA = Fn252(m, L3, b+48, 1)
	a = m.M
	if cA == 0 {
		e = 1
		d = b
		f = 78
		goto a
	}
	qp = 78
	L5 = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(L5)+uint32(_consts[117])))
	d9 = Fn253(m, cA, qq)
	a = m.M
	if d9 == 0 {
		ak = qp
		al = cA
		goto h
	}
	qr = 0
	L7 = m.G1
	Ma = *(*int32)(unsafe.Add(a, uint32(L7)+uint32(_consts[1])))
	Mb = m.Env.PyDict_SetItem(m, Ma, qq, d9)
	a = m.M
	if Mb < qr {
		K = qp
		L = cA
		N = d9
		O = qr
		goto e
	}
	qs = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < qs {
		goto ct
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = qt
	if qt != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
ct:
	qu = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < qu {
		goto cu
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = qv
	if qv != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
cu:
	a9 = m.G1
	Mc = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Mc
	Md = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Md
	Me = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Me
	Mf = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Mf
	Mg = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Mg
	Mh = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Mh
	Mi = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Mi
	Mj = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Mj
	Mk = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Mk
	Ml = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[99])))
	ea = Fn252(m, Ml, b+48, 9)
	a = m.M
	if ea == 0 {
		e = 1
		d = b
		f = 79
		goto a
	}
	bq = m.G1
	Mm = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Mm
	Mn = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Mn
	Mo = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Mo
	Mp = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Mp
	Mq = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Mq
	Mr = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Mr
	Ms = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Ms
	Mt = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Mt
	Mu = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Mu
	jX = 0
fn:
	qw = *(*int32)(unsafe.Add(a, uint32(b+48+jX)))
	eb = Fn253(m, ea, qw)
	a = m.M
	if eb == 0 {
		goto co
	}
	Mv = m.G1
	Mw = *(*int32)(unsafe.Add(a, uint32(Mv)+uint32(_consts[1])))
	Mx = m.Env.PyDict_SetItem(m, Mw, qw, eb)
	a = m.M
	if Mx < 0 {
		goto co
	}
	qx = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < qx {
		goto cv
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = qy
	if qy != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
cv:
	qz = jX + 4
	if qz != 36 {
		jX = qz
		goto fn
	}
	qA = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < qA {
		goto cw
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = qB
	if qB != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
cw:
	My = m.G1
	Mz = *(*int32)(unsafe.Add(a, uint32(My)+uint32(_consts[127])))
	ec = Fn254(m, Mz)
	a = m.M
	if ec == 0 {
		e = 1
		d = b
		f = 91
		goto a
	}
	qC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qC
	jY = m.G1
	MA = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = MA
	MB = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = MB
	cB = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[130])))
	if cB != 0 {
		goto fo
	}
	qI = ec
fp:
	cC = 0
	eQ = cC
	eR = b
	eS = 91
	eT = cC
	eU = cC
	eV = cC
	eW = cC
	eX = cC
	eY = qC
	eZ = qI
	e0 = cC
	goto P
fq:
	qJ = 0
	qK = m.G1
	MC = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[1])))
	MD = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[128])))
	ME = m.Env.PyDict_SetItem(m, MC, MD, ed)
	a = m.M
	if qJ <= ME {
		goto fr
	}
	dd = 91
	de = ed
	df = qJ
	goto y
fo:
	qD = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < qD {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = qD + 1
fs:
	ed = m.Env.PyObject_Vectorcall(m, ec, b+52, int32(-2147483647), cB)
	a = m.M
	qE = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < qE {
		goto cx
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = qF
	if qF != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
cx:
	qG = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < qG {
		goto cy
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = qH
	if qH != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
cy:
	if ed != 0 {
		goto fq
	}
	qI = 0
	goto fp
fr:
	qL = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < qL {
		goto Q
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = qM
	if qM != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
	goto Q
fm:
	MJ = m.G1
	MK = *(*int32)(unsafe.Add(a, uint32(MJ)+uint32(_consts[127])))
	e6 = Fn254(m, MK)
	a = m.M
	if e6 == 0 {
		e = w
		d = b
		f = 95
		goto a
	}
	qN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qN
	ML = m.G1
	MM = *(*int32)(unsafe.Add(a, uint32(ML)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = MM
	ee = Fn255(m, e6, b+52, -2147483647, qN)
	a = m.M
	qO = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < qO {
		goto cz
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = qP
	if qP != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
cz:
	if ee == 0 {
		e = w
		d = b
		f = 95
		goto a
	}
	qQ = 0
	qR = m.G1
	MN = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[1])))
	MO = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[131])))
	MP = m.Env.PyDict_SetItem(m, MN, MO, ee)
	a = m.M
	if !(qQ <= MP) {
		dd = 95
		de = ee
		df = qQ
		goto y
	}
	qS = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < qS {
		goto cA
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = qT
	if qT != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
cA:
	aY = m.Env.PyDict_New(m)
	a = m.M
	if aY == 0 {
		e = w
		d = b
		f = 98
		goto a
	}
	qU = 0
	j0 = 98
	qV = m.G1
	MQ = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[132])))
	MR = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[133])))
	MS = m.Env.PyDict_SetItem(m, aY, MQ, MR)
	a = m.M
	if MS < qU {
		iU = j0
		iV = aY
		iW = qU
		goto R
	}
	qW = 0
	qX = m.G1
	MT = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[134])))
	MU = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[135])))
	MV = m.Env.PyDict_SetItem(m, aY, MT, MU)
	a = m.M
	if MV < qW {
		iU = j0
		iV = aY
		iW = qW
		goto R
	}
	hY = 0
	e7 = m.G1
	MW = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[136])))
	MX = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[137])))
	MY = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[1])))
	MZ = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[138])))
	bZ = Fn256(m, e7+676096, hY, MW, hY, MX, MY, MZ)
	a = m.M
	if bZ == hY {
		da = j0
		db = aY
		dc = hY
		goto z
	}
	M0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+76)) = aY
	e8 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e8 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = e8 + 1
	if e8 == 1073741823 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = e8
	if e8 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
an:
	qY = 0
	qZ = m.G1
	M1 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[1])))
	M2 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[136])))
	M3 = m.Env.PyDict_SetItem(m, M1, M2, bZ)
	a = m.M
	if !(qY <= M3) {
		iQ = 98
		iR = qY
		iS = bZ
		goto S
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < q0 {
		goto cB
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = q1
	if q1 != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
cB:
	br = m.Env.PyDict_New(m)
	a = m.M
	if br == 0 {
		e = w
		d = b
		f = 103
		goto a
	}
	q2 = 0
	q3 = m.G1
	M4 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[139])))
	M5 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[140])))
	M6 = m.Env.PyDict_SetItem(m, br, M4, M5)
	a = m.M
	if M6 < q2 {
		lq = q2
		goto aj
	}
	q4 = 0
	q5 = m.G1
	M7 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[134])))
	M8 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[141])))
	M9 = m.Env.PyDict_SetItem(m, br, M7, M8)
	a = m.M
	if M9 < q4 {
		lq = q4
		goto aj
	}
	hZ = 0
	e9 = m.G1
	Na = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[142])))
	Nb = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[137])))
	Nc = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[1])))
	Nd = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[143])))
	b0 = Fn256(m, e9+676112, hZ, Na, hZ, Nb, Nc, Nd)
	a = m.M
	if b0 == hZ {
		lq = hZ
		goto aj
	}
	Ne = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+76)) = br
	fa = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fa {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = fa + 1
	if fa == 1073741823 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = fa
	if fa != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ao:
	q6 = 0
	q7 = m.G1
	Nf = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[1])))
	Ng = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[142])))
	Nh = m.Env.PyDict_SetItem(m, Nf, Ng, b0)
	a = m.M
	if !(q6 <= Nh) {
		dd = 103
		de = b0
		df = q6
		goto y
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < q8 {
		goto cC
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = q9
	if q9 != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
cC:
	Ni = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ni
	j1 = m.G1
	Nj = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Nj
	Nk = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Nk
	Nl = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Nl
	ef = m.Env.PyTuple_FromArray(m, b+48, int32(4))
	a = m.M
	if ef == 0 {
		e = w
		d = b
		f = 111
		goto a
	}
	j2 = 0
	ra = m.G1
	Nm = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[1])))
	Nn = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[147])))
	No = m.Env.PyDict_SetItem(m, Nm, Nn, ef)
	a = m.M
	if !(j2 <= No) {
		dd = 111
		de = ef
		df = j2
		goto y
	}
	rb = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < rb {
		goto cD
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = rc
	if rc != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
cD:
	Np = m.G1
	Nq = *(*int32)(unsafe.Add(a, uint32(Np)+uint32(_consts[28])))
	eg = Fn254(m, Nq)
	a = m.M
	if eg == 0 {
		e = w
		d = b
		f = 113
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eg
	cD = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if cD == 0 {
		dd = 113
		de = eg
		df = j2
		goto y
	}
	rd = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < rd {
		goto cE
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = re
	if re != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
cE:
	Nr = m.G1
	Ns = *(*int32)(unsafe.Add(a, uint32(Nr)+uint32(_consts[147])))
	eh = Fn254(m, Ns)
	a = m.M
	if eh == 0 {
		iQ = 113
		iR = 0
		iS = cD
		goto S
	}
	ei = m.Env.PyNumber_Add(m, cD, eh)
	a = m.M
	if ei != 0 {
		goto ft
	}
	j3 = 0
	rw = 113
	rx = eh
	ry = j3
	rz = j3
	rA = j3
	rB = cD
fu:
	rC = 0
	Fa = rC
	Fb = rw
	Fc = rx
	Fd = rC
	Fe = ry
	Ff = rz
	Fg = rA
	Fh = rB
	goto ch
fv:
	rD = 0
	rE = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[148])))
	NC = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[137])))
	ab = Fn259(m, aE, aa, rF, rF, rD, NC)
	a = m.M
	if ab != 0 {
		goto fw
	}
	cE = 0
	aM = cE
	aN = b
	aO = h0
	az = P
	aP = cE
	aQ = cE
	aR = cE
	aS = cE
	aT = cE
	aU = rD
	aV = cE
	aW = aa
	aX = aE
	goto k
ft:
	rf = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < rf {
		goto cF
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = rg
	if rg != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
cF:
	rh = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < rh {
		goto cG
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = ri
	if ri != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
cG:
	rj = 0
	rk = m.G1
	Nt = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[1])))
	Nu = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[149])))
	Nv = m.Env.PyDict_SetItem(m, Nt, Nu, ei)
	a = m.M
	if !(rj <= Nv) {
		Fj = 113
		Fk = ei
		Fl = rj
		goto cg
	}
	rl = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < rl {
		goto cH
	}
	rm = rl + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = rm
	if rm != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
cH:
	rn = 1
	ro = m.G1
	Nw = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[1])))
	Nx = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[150])))
	Ny = m.G10
	Nz = m.Env.PyDict_SetItem(m, Nw, Nx, Ny)
	a = m.M
	if !(0 <= Nz) {
		e = rn
		d = b
		f = 118
		goto a
	}
	NA = m.G1
	NB = *(*int32)(unsafe.Add(a, uint32(NA)+uint32(_consts[18])))
	ej = Fn254(m, NB)
	a = m.M
	if ej == 0 {
		e = rn
		d = b
		f = 122
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ej
	P = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if P == 0 {
		Fj = 122
		Fk = ej
		Fl = 0
		goto cg
	}
	rp = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < rp {
		goto cI
	}
	rq = rp + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = rq
	if rq != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
cI:
	rr = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < rr {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = rr + 1
fx:
	h0 = 122
	aa = Fn257(m, P)
	a = m.M
	if aa == 0 {
		bs = 0
		aM = bs
		aN = b
		aO = h0
		az = P
		aP = bs
		aQ = bs
		aR = bs
		aS = bs
		aT = bs
		aU = bs
		aV = bs
		aW = bs
		aX = P
		goto k
	}
	rs = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < rs {
		goto cJ
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = rt
	if rt != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
cJ:
	ru = 0
	aE = Fn258(m, ru, aa)
	a = m.M
	if aE != 0 {
		goto fv
	}
	rv = 0
	rw = h0
	rx = P
	ry = rv
	rz = ru
	rA = rv
	rB = aa
	goto fu
fw:
	if aa == P {
		goto fy
	}
	rG = 0
	ND = m.G1
	NE = m.Env.PyDict_SetItemString(m, ab, ND+84701, P)
	a = m.M
	if !(rG <= NE) {
		h1 = 0
		cj = h1
		ck = h0
		cl = P
		cm = rG
		cn = h1
		co = h1
		cp = h1
		goto t
	}
fy:
	rH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < rH {
		goto cK
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = rI
	if rI != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
cK:
	rJ = 0
	Q = m.Env.PyList_New(m, rJ)
	a = m.M
	if Q == 0 {
		E4 = 122
		E5 = rJ
		E6 = ab
		E7 = aa
		E8 = aE
		goto ci
	}
	h2 = 123
	NF = m.G1
	NG = *(*int32)(unsafe.Add(a, uint32(NF)+uint32(_consts[45])))
	ek = Fn254(m, NG)
	a = m.M
	if ek == 0 {
		lo = h2
		goto ak
	}
	rK = 0
	fb = m.G1
	NH = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[151])))
	NI = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[137])))
	NJ = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[1])))
	NK = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[152])))
	cF = Fn256(m, fb+676128, 1, NH, rK, NI, NJ, NK)
	a = m.M
	if cF == 0 {
		j4 = 0
		cj = j4
		ck = h2
		cl = Q
		cm = ek
		cn = j4
		co = rK
		cp = j4
		goto t
	}
	NL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cF)
	a = m.M
	NM = m.Env.PyList_Append(m, Q, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cF
	rL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rL
	el = Fn255(m, ek, b+52, -2147483647, rL)
	a = m.M
	rM = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < rM {
		goto cL
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = rN
	if rN != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
cL:
	rO = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < rO {
		goto cM
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = rP
	if rP != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
cM:
	if el == 0 {
		lo = h2
		goto ak
	}
	rQ = 0
	NN = m.G1
	NO = *(*int32)(unsafe.Add(a, uint32(NN)+uint32(_consts[153])))
	NP = Fn260(m, ab, NO, el)
	a = m.M
	if !(rQ <= NP) {
		fc = 0
		aM = fc
		aN = b
		aO = h2
		az = Q
		aP = el
		aQ = ab
		aR = fc
		aS = rQ
		aT = fc
		aU = fc
		aV = fc
		aW = aa
		aX = aE
		goto k
	}
	rR = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < rR {
		goto cN
	}
	rS = rR + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = rS
	if rS != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
cN:
	j5 = 321
	bt = m.Env.PyDict_New(m)
	a = m.M
	if bt == 0 {
		lo = j5
		goto ak
	}
	rT = 0
	rU = m.G1
	NQ = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[154])))
	NR = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[34])))
	NS = m.Env.PyDict_SetItem(m, bt, NQ, NR)
	a = m.M
	if NS < rT {
		ln = rT
		goto al
	}
	rV = 0
	rW = m.G1
	NT = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[134])))
	NU = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[140])))
	NV = m.Env.PyDict_SetItem(m, bt, NT, NU)
	a = m.M
	if NV < rV {
		ln = rV
		goto al
	}
	h3 = 0
	fd = m.G1
	NW = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[155])))
	NX = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[137])))
	NY = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[1])))
	NZ = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[156])))
	ba = Fn256(m, fd+676144, h3, NW, h3, NX, NY, NZ)
	a = m.M
	if ba == h3 {
		ln = h3
		goto al
	}
	N0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ba)
	a = m.M
	N1 = m.Env.PyList_Append(m, Q, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+76)) = bt
	fe = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fe {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = fe + 1
	if fe == 1073741823 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = fe
	if fe != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ap:
	N2 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	N3 = m.G11
	N4 = m.G1
	rX = *(*int32)(unsafe.Add(a, uint32(N4)+uint32(_consts[157])))
	if N2 != N3 {
		goto fz
	}
	N5 = m.Env.PyDict_SetItem(m, ab, rX, ba)
	a = m.M
	rY = N5
fA:
	rZ = 0
	if rY < rZ {
		EV = j5
		EW = rZ
		EX = ba
		goto ck
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < r0 {
		goto cO
	}
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = r1
	if r1 != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
cO:
	em = 0
	N7 = m.G1
	N8 = *(*int32)(unsafe.Add(a, uint32(N7)+uint32(_consts[148])))
	an = Fn261(m, aE, N8, aa, ab, em, em)
	a = m.M
	if an != 0 {
		goto fB
	}
	j6 = 0
	EY = em
	EZ = 122
	E0 = j6
	E1 = j6
	E2 = j6
	goto cj
fz:
	N6 = m.Env.PyObject_SetItem(m, ab, rX, ba)
	a = m.M
	rY = N6
	goto fA
fB:
	N9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	en = 121
	Oa = m.G1
	Ob = *(*int32)(unsafe.Add(a, uint32(Oa)+uint32(_consts[48])))
	b1 = Fn254(m, Ob)
	a = m.M
	if b1 == 0 {
		j7 = 0
		cj = em
		ck = en
		cl = Q
		cm = an
		cn = j7
		co = j7
		cp = j7
		goto t
	}
	Oc = m.G1
	Od = *(*int32)(unsafe.Add(a, uint32(Oc)+uint32(_consts[69])))
	eo = Fn254(m, Od)
	a = m.M
	if eo == 0 {
		r2 = 0
		cj = em
		ck = en
		cl = Q
		cm = an
		cn = r2
		co = b1
		cp = r2
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eo
	ep = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ep == 0 {
		cj = em
		ck = en
		cl = Q
		cm = an
		cn = 0
		co = b1
		cp = eo
		goto t
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < r3 {
		goto cP
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = r4
	if r4 != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ep
	Oe = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Oe
	j8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j8
	Of = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(Of)+uint32(_consts[158])))
	if cG == 0 {
		cj = 0
		ck = en
		cl = Q
		cm = an
		cn = ep
		co = b1
		cp = j8
		goto t
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < r5 {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = r5 + 1
fC:
	ff = m.Env.PyObject_Vectorcall(m, b1, b+52, int32(-2147483648), cG)
	a = m.M
	r6 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < r6 {
		goto cQ
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = r7
	if r7 != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
cQ:
	r8 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < r8 {
		goto cR
	}
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = r9
	if r9 != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
cR:
	sa = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < sa {
		goto cS
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = sb
	if sb != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
cS:
	if ff == 0 {
		j9 = 0
		cj = j9
		ck = en
		cl = Q
		cm = an
		cn = j9
		co = j9
		cp = j8
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	ka = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ka
	eq = Fn255(m, ff, b+52, -2147483647, ka)
	a = m.M
	sc = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < sc {
		goto cT
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = sd
	if sd != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
cT:
	if eq == 0 {
		EV = en
		EW = ka
		EX = an
		goto ck
	}
	Fn262(m, Q, an)
	a = m.M
	se = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < se {
		goto cU
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = sf
	if sf != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
cU:
	sg = 0
	sh = m.G1
	Og = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[1])))
	Oh = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[148])))
	Oi = m.Env.PyDict_SetItem(m, Og, Oh, eq)
	a = m.M
	if !(sg <= Oi) {
		as = 122
		at = eq
		au = ab
		av = sg
		aw = an
		ax = aa
		ay = aE
		goto j
	}
	si = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < si {
		goto cV
	}
	sj = si + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = sj
	if sj != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
cV:
	sk = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < sk {
		goto cW
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = sl
	if sl != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
cW:
	sm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < sm {
		goto cX
	}
	sn = sm + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = sn
	if sn != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cX:
	so = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < so {
		goto cY
	}
	sp = so + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = sp
	if sp != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
cY:
	sq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < sq {
		goto cZ
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = sr
	if sr != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cZ:
	ss = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[159])))
	kb = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[160])))
	Oj = *(*int32)(unsafe.Add(a, uint32(kb)+4))
	su = *(*int32)(unsafe.Add(a, uint32(Oj)+72))
	if su == 0 {
		goto fD
	}
	Ok = m.T0[su].(func(*base.Module, int32, int32) int32)(m, kb, st)
	a = m.M
	cH = Ok
fE:
	sv = 1
	if cH != 0 {
		goto fF
	}
	e = sv
	d = b
	f = 330
	goto a
fD:
	Ol = m.Env.PyObject_GetAttr(m, kb, st)
	a = m.M
	cH = Ol
	goto fE
fF:
	kc = 0
	sw = m.G1
	Om = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[1])))
	On = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[161])))
	Oo = m.Env.PyDict_SetItem(m, Om, On, cH)
	a = m.M
	if !(kc <= Oo) {
		iQ = 330
		iR = kc
		iS = cH
		goto S
	}
	sx = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < sx {
		goto c0
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = sy
	if sy != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
c0:
	Op = m.G1
	Oq = *(*int32)(unsafe.Add(a, uint32(Op)+uint32(_consts[104])))
	er = Fn254(m, Oq)
	a = m.M
	if er == 0 {
		e = sv
		d = b
		f = 333
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = er
	R = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if R == 0 {
		iQ = 333
		iR = kc
		iS = er
		goto S
	}
	sz = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < sz {
		goto c1
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = sA
	if sA != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
c1:
	sB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < sB {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = sB + 1
fG:
	g = Fn257(m, R)
	a = m.M
	if g == 0 {
		cI = 0
		gR = cI
		gS = b
		gT = 333
		gU = cI
		gV = cI
		gW = cI
		gX = cI
		gY = cI
		gZ = R
		g0 = R
		g1 = cI
		goto bb
	}
	sC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < sC {
		goto c2
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = sD
	if sD != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
c2:
	kd = 333
	sE = 0
	h = m.Env.PyDict_New(m)
	a = m.M
	if h != 0 {
		goto fH
	}
	sF = 0
fI:
	ke = 0
	EP = ke
	EQ = ke
	ER = ke
	ES = sE
	ET = sF
	EU = R
	goto cl
fJ:
	sG = m.G1
	sH = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[129])))
	Ot = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[137])))
	c = Fn259(m, i, g, sH, sH, h, Ot)
	a = m.M
	if c != 0 {
		goto fK
	}
	lj = 0
	lk = sE
	ll = R
	goto am
fH:
	Or = m.G1
	Os = *(*int32)(unsafe.Add(a, uint32(Or)+uint32(_consts[148])))
	i = Fn254(m, Os)
	a = m.M
	if i != 0 {
		goto fJ
	}
	sF = h
	goto fI
fK:
	if g == R {
		goto fL
	}
	sI = 0
	Ou = m.G1
	Ov = m.Env.PyDict_SetItemString(m, c, Ou+84701, R)
	a = m.M
	if Ov < sI {
		lj = c
		lk = sI
		ll = R
		goto am
	}
fL:
	sJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < sJ {
		goto c3
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = sK
	if sK != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
c3:
	x = m.Env.X_PyDict_NewPresized(m, int32(14))
	a = m.M
	if x == 0 {
		ci = kd
		goto u
	}
	sL = 0
	sM = m.G1
	Ow = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[162])))
	Ox = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[163])))
	Oy = m.Env.PyDict_SetItem(m, x, Ow, Ox)
	a = m.M
	if Oy < sL {
		aj = sL
		goto i
	}
	sN = 0
	sO = m.G1
	Oz = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[164])))
	OA = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[165])))
	OB = m.Env.PyDict_SetItem(m, x, Oz, OA)
	a = m.M
	if OB < sN {
		aj = sN
		goto i
	}
	sP = 0
	sQ = m.G1
	OC = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[166])))
	OD = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[165])))
	OE = m.Env.PyDict_SetItem(m, x, OC, OD)
	a = m.M
	if OE < sP {
		aj = sP
		goto i
	}
	sR = 0
	sS = m.G1
	OF = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[167])))
	OG = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[168])))
	OH = m.Env.PyDict_SetItem(m, x, OF, OG)
	a = m.M
	if OH < sR {
		aj = sR
		goto i
	}
	sT = 0
	sU = m.G1
	OI = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[169])))
	OJ = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[170])))
	OK = m.Env.PyDict_SetItem(m, x, OI, OJ)
	a = m.M
	if OK < sT {
		aj = sT
		goto i
	}
	sV = 0
	sW = m.G1
	OL = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[171])))
	OM = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[172])))
	ON = m.Env.PyDict_SetItem(m, x, OL, OM)
	a = m.M
	if ON < sV {
		aj = sV
		goto i
	}
	sX = 0
	sY = m.G1
	OO = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[173])))
	OP = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[174])))
	OQ = m.Env.PyDict_SetItem(m, x, OO, OP)
	a = m.M
	if OQ < sX {
		aj = sX
		goto i
	}
	sZ = 0
	s0 = m.G1
	OR = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[175])))
	OS = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[176])))
	OT = m.Env.PyDict_SetItem(m, x, OR, OS)
	a = m.M
	if OT < sZ {
		aj = sZ
		goto i
	}
	s1 = 0
	s2 = m.G1
	OU = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[177])))
	OV = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[178])))
	OW = m.Env.PyDict_SetItem(m, x, OU, OV)
	a = m.M
	if OW < s1 {
		aj = s1
		goto i
	}
	s3 = 0
	s4 = m.G1
	OX = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[179])))
	OY = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[180])))
	OZ = m.Env.PyDict_SetItem(m, x, OX, OY)
	a = m.M
	if OZ < s3 {
		aj = s3
		goto i
	}
	s5 = 0
	s6 = m.G1
	O0 = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[181])))
	O1 = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[182])))
	O2 = m.Env.PyDict_SetItem(m, x, O0, O1)
	a = m.M
	if O2 < s5 {
		aj = s5
		goto i
	}
	s7 = 0
	s8 = m.G1
	O3 = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[183])))
	O4 = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[184])))
	O5 = m.Env.PyDict_SetItem(m, x, O3, O4)
	a = m.M
	if O5 < s7 {
		aj = s7
		goto i
	}
	s9 = 0
	ta = m.G1
	O6 = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[185])))
	O7 = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[186])))
	O8 = m.Env.PyDict_SetItem(m, x, O6, O7)
	a = m.M
	if O8 < s9 {
		aj = s9
		goto i
	}
	tb = 0
	tc = m.G1
	O9 = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[187])))
	Pa = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[186])))
	Pb = m.Env.PyDict_SetItem(m, x, O9, Pa)
	a = m.M
	if Pb < tb {
		aj = tb
		goto i
	}
	Pc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Pd = m.G11
	Pe = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(Pe)+uint32(_consts[188])))
	if Pc != Pd {
		goto fM
	}
	Pf = m.Env.PyDict_SetItem(m, c, td, x)
	a = m.M
	te = Pf
fN:
	tf = 0
	if te < tf {
		aj = tf
		goto i
	}
	tg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < tg {
		goto c4
	}
	th = tg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = th
	if th != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
c4:
	kf = 0
	Ph = m.G1
	Pi = *(*int32)(unsafe.Add(a, uint32(Ph)+uint32(_consts[32])))
	bb = Fn254(m, Pi)
	a = m.M
	if bb != 0 {
		goto fO
	}
	fg = 0
	j = fg
	k = b
	l = 334
	n = c
	o = g
	p = fg
	q = i
	r = kf
	s = fg
	t = h
	u = fg
	v = fg
	goto b
fM:
	Pg = m.Env.PyObject_SetItem(m, c, td, x)
	a = m.M
	te = Pg
	goto fN
fO:
	Pj = m.G9
	if bb == Pj {
		goto c5
	}
	Pk = m.G10
	if bb == Pk {
		goto c5
	}
	Pl = m.G5
	if bb != Pl {
		goto fP
	}
c5:
	Pm = m.G9
	tk = base.B2i32(bb == Pm)
	goto cm
fP:
	ti = 0
	tj = m.Env.PyObject_IsTrue(m, bb)
	a = m.M
	if ti <= tj {
		tk = tj
		goto cm
	}
	h4 = 0
	j = h4
	k = b
	l = 334
	n = c
	o = g
	p = h4
	q = i
	r = h4
	s = h4
	t = h
	u = bb
	v = ti
	goto b
c6:
	iO = 0
	j = iO
	k = b
	l = 343
	n = c
	o = g
	p = iO
	q = i
	r = iO
	s = iO
	t = h
	u = EM
	v = EN
	goto b
c7:
	iN = 0
	j = iN
	k = b
	l = 349
	n = c
	o = g
	p = iN
	q = i
	r = iN
	s = iN
	t = h
	u = EK
	v = EL
	goto b
T:
	Qj = m.G1
	Qk = *(*int32)(unsafe.Add(a, uint32(Qj)+uint32(_consts[55])))
	cO = Fn254(m, Qk)
	a = m.M
	if cO != 0 {
		goto fQ
	}
	EI = kf
	EJ = 0
fR:
	iM = 0
	j = iM
	k = b
	l = 351
	n = c
	o = g
	p = iM
	q = i
	r = EI
	s = iM
	t = h
	u = EJ
	v = iM
	goto b
fl:
	Pn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Po = m.G11
	Pp = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(Pp)+uint32(_consts[162])))
	if Pn != Po {
		goto fS
	}
	Pq = m.Env.PyDict_SetItem(m, c, tn, cJ)
	a = m.M
	to = Pq
fT:
	tp = 0
	if tp <= to {
		goto fU
	}
	h5 = 0
	j = h5
	k = b
	l = 336
	n = c
	o = g
	p = h5
	q = i
	r = h5
	s = h5
	t = h
	u = cJ
	v = tp
	goto b
fS:
	Pr = m.Env.PyObject_SetItem(m, c, tn, cJ)
	a = m.M
	to = Pr
	goto fT
fU:
	tq = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < tq {
		goto c8
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = tr
	if tr != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
c8:
	Ps = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Pt = m.G11
	Pu = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(Pu)+uint32(_consts[164])))
	if Ps != Pt {
		goto fV
	}
	Pv = m.G5
	Pw = m.Env.PyDict_SetItem(m, c, ts, Pv)
	a = m.M
	tt = Pw
fW:
	tu = 0
	if tu <= tt {
		goto fX
	}
	as = 337
	at = c
	au = g
	av = 0
	aw = i
	ax = h
	ay = tu
	goto j
fV:
	Px = m.G5
	Py = m.Env.PyObject_SetItem(m, c, ts, Px)
	a = m.M
	tt = Py
	goto fW
fX:
	Pz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	PA = m.G11
	PB = m.G1
	tv = *(*int32)(unsafe.Add(a, uint32(PB)+uint32(_consts[166])))
	if Pz != PA {
		goto fY
	}
	PC = m.G5
	PD = m.Env.PyDict_SetItem(m, c, tv, PC)
	a = m.M
	tw = PD
fZ:
	kg = 0
	if kg <= tw {
		goto f0
	}
	as = 338
	at = c
	au = g
	av = 0
	aw = i
	ax = h
	ay = kg
	goto j
fY:
	PE = m.G5
	PF = m.Env.PyObject_SetItem(m, c, tv, PE)
	a = m.M
	tw = PF
	goto fZ
f0:
	cK = m.Env.PyDict_New(m)
	a = m.M
	if cK == 0 {
		fi = 0
		j = fi
		k = b
		l = 339
		n = c
		o = g
		p = fi
		q = i
		r = fi
		s = fi
		t = h
		u = kg
		v = fi
		goto b
	}
	PG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	PH = m.G11
	PI = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(PI)+uint32(_consts[167])))
	if PG != PH {
		goto f1
	}
	PJ = m.Env.PyDict_SetItem(m, c, tx, cK)
	a = m.M
	ty = PJ
f2:
	tz = 0
	if tz <= ty {
		goto f3
	}
	h6 = 0
	j = h6
	k = b
	l = 339
	n = c
	o = g
	p = h6
	q = i
	r = h6
	s = h6
	t = h
	u = cK
	v = tz
	goto b
f1:
	PK = m.Env.PyObject_SetItem(m, c, tx, cK)
	a = m.M
	ty = PK
	goto f2
f3:
	tA = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < tA {
		goto c9
	}
	tB = tA + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = tB
	if tB != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
c9:
	PL = m.G1
	PM = *(*int32)(unsafe.Add(a, uint32(PL)+uint32(_consts[55])))
	cL = Fn254(m, PM)
	a = m.M
	if cL == 0 {
		es = 0
		j = es
		k = b
		l = 342
		n = c
		o = g
		p = es
		q = i
		r = es
		s = es
		t = h
		u = es
		v = es
		goto b
	}
	PN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	PO = m.G11
	PP = m.G1
	tC = *(*int32)(unsafe.Add(a, uint32(PP)+uint32(_consts[173])))
	if PN != PO {
		goto f4
	}
	PQ = m.Env.PyDict_SetItem(m, c, tC, cL)
	a = m.M
	tD = PQ
f5:
	tE = 0
	if tE <= tD {
		goto f6
	}
	h7 = 0
	j = h7
	k = b
	l = 342
	n = c
	o = g
	p = h7
	q = i
	r = h7
	s = h7
	t = h
	u = cL
	v = tE
	goto b
f4:
	PR = m.Env.PyObject_SetItem(m, c, tC, cL)
	a = m.M
	tD = PR
	goto f5
f6:
	tF = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < tF {
		goto da
	}
	tG = tF + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = tG
	if tG != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
da:
	kh = 0
	fj = m.G1
	PS = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[189])))
	PT = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[137])))
	PU = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[1])))
	PV = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[190])))
	b2 = Fn256(m, fj+676160, kh, PS, kh, PT, PU, PV)
	a = m.M
	if b2 == 0 {
		EM = 0
		EN = kh
		goto c6
	}
	PW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b2)
	a = m.M
	PX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	PY = m.G11
	PZ = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(PZ)+uint32(_consts[175])))
	if PX != PY {
		goto f7
	}
	P0 = m.Env.PyDict_SetItem(m, c, tH, b2)
	a = m.M
	tI = P0
f8:
	tJ = 0
	if tJ <= tI {
		goto f9
	}
	EM = b2
	EN = tJ
	goto c6
f7:
	P1 = m.Env.PyObject_SetItem(m, c, tH, b2)
	a = m.M
	tI = P1
	goto f8
f9:
	tK = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < tK {
		goto db
	}
	tL = tK + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = tL
	if tL != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
db:
	cM = m.Env.PyDict_New(m)
	a = m.M
	if cM == 0 {
		et = 0
		j = et
		k = b
		l = 344
		n = c
		o = g
		p = et
		q = i
		r = et
		s = et
		t = h
		u = et
		v = et
		goto b
	}
	P2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P3 = m.G11
	P4 = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(P4)+uint32(_consts[177])))
	if P2 != P3 {
		goto ga
	}
	P5 = m.Env.PyDict_SetItem(m, c, tM, cM)
	a = m.M
	tN = P5
gb:
	tO = 0
	if tO <= tN {
		goto gc
	}
	h8 = 0
	j = h8
	k = b
	l = 344
	n = c
	o = g
	p = h8
	q = i
	r = h8
	s = h8
	t = h
	u = cM
	v = tO
	goto b
ga:
	P6 = m.Env.PyObject_SetItem(m, c, tM, cM)
	a = m.M
	tN = P6
	goto gb
gc:
	tP = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < tP {
		goto dc
	}
	tQ = tP + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = tQ
	if tQ != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
dc:
	P7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P8 = m.G11
	P9 = m.G1
	tR = *(*int32)(unsafe.Add(a, uint32(P9)+uint32(_consts[179])))
	if P7 != P8 {
		goto gd
	}
	Qa = m.G10
	Qb = m.Env.PyDict_SetItem(m, c, tR, Qa)
	a = m.M
	tS = Qb
ge:
	tT = 0
	if tT <= tS {
		goto gf
	}
	as = 345
	at = c
	au = g
	av = 0
	aw = i
	ax = h
	ay = tT
	goto j
gd:
	Qc = m.G10
	Qd = m.Env.PyObject_SetItem(m, c, tR, Qc)
	a = m.M
	tS = Qd
	goto ge
gf:
	tU = 0
	cN = m.Env.PySet_New(m, tU)
	a = m.M
	if cN == 0 {
		EK = 0
		EL = tU
		goto c7
	}
	Qe = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Qf = m.G11
	Qg = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(Qg)+uint32(_consts[187])))
	if Qe != Qf {
		goto gg
	}
	Qh = m.Env.PyDict_SetItem(m, c, tV, cN)
	a = m.M
	tW = Qh
gh:
	tX = 0
	if tX <= tW {
		goto gi
	}
	EK = cN
	EL = tX
	goto c7
gg:
	Qi = m.Env.PyObject_SetItem(m, c, tV, cN)
	a = m.M
	tW = Qi
	goto gh
gi:
	tY = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < tY {
		goto T
	}
	tZ = tY + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = tZ
	if tZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
	goto T
fQ:
	Ql = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Qm = m.G11
	Qn = m.G1
	t0 = *(*int32)(unsafe.Add(a, uint32(Qn)+uint32(_consts[191])))
	if Ql != Qm {
		goto gj
	}
	Qo = m.Env.PyDict_SetItem(m, c, t0, cO)
	a = m.M
	t1 = Qo
gk:
	t2 = 0
	if t2 <= t1 {
		goto gl
	}
	EI = t2
	EJ = cO
	goto fR
gj:
	Qp = m.Env.PyObject_SetItem(m, c, t0, cO)
	a = m.M
	t1 = Qp
	goto gk
gl:
	t3 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < t3 {
		goto dd
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = t4
	if t4 != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
dd:
	Qq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Qr = m.G11
	t5 = m.G1
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[192])))
	t7 = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[193])))
	if Qq != Qr {
		goto gm
	}
	Qs = m.Env.PyDict_SetItem(m, c, t7, t6)
	a = m.M
	t8 = Qs
gn:
	t9 = 0
	if t9 <= t8 {
		goto gp
	}
	as = 352
	at = c
	au = g
	av = 0
	aw = i
	ax = h
	ay = t9
	goto j
gm:
	Qt = m.Env.PyObject_SetItem(m, c, t7, t6)
	a = m.M
	t8 = Qt
	goto gn
gp:
	Qu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Qv = m.G11
	ua = m.G1
	ub = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[194])))
	uc = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[195])))
	if Qu != Qv {
		goto gq
	}
	Qw = m.Env.PyDict_SetItem(m, c, uc, ub)
	a = m.M
	ud = Qw
gr:
	ki = 0
	if ki <= ud {
		goto gs
	}
	as = 353
	at = c
	au = g
	av = 0
	aw = i
	ax = h
	ay = ki
	goto j
gq:
	Qx = m.Env.PyObject_SetItem(m, c, uc, ub)
	a = m.M
	ud = Qx
	goto gr
gs:
	bu = m.Env.PyDict_New(m)
	a = m.M
	if bu != 0 {
		goto gt
	}
	h9 = 0
	ED = h9
	EE = h9
	EF = h9
	EG = h9
	EH = ki
gu:
	j = ED
	k = b
	l = 355
	n = c
	o = g
	p = EE
	q = i
	r = EF
	s = EG
	t = h
	u = EH
	v = 0
	goto b
gt:
	ue = 0
	uf = m.G1
	Qy = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[196])))
	Qz = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[34])))
	QA = m.Env.PyDict_SetItem(m, bu, Qy, Qz)
	a = m.M
	if QA < ue {
		lh = ue
		goto aq
	}
	ug = 0
	uh = m.G1
	QB = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[134])))
	QC = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[135])))
	QD = m.Env.PyDict_SetItem(m, bu, QB, QC)
	a = m.M
	if QD < ug {
		lh = ug
		goto aq
	}
	ia = 0
	fk = m.G1
	QE = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[197])))
	QF = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[137])))
	QG = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[1])))
	QH = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[198])))
	bv = Fn256(m, fk+676176, ia, QE, ia, QF, QG, QH)
	a = m.M
	if bv == ia {
		lh = ia
		goto aq
	}
	QI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv)+76)) = bu
	fl = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fl {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = fl + 1
	if fl == 1073741823 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = fl
	if fl != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
ar:
	QJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	QK = m.G11
	QL = m.G1
	ui = *(*int32)(unsafe.Add(a, uint32(QL)+uint32(_consts[199])))
	if QJ != QK {
		goto gv
	}
	QM = m.Env.PyDict_SetItem(m, c, ui, bv)
	a = m.M
	uj = QM
gw:
	uk = 0
	if uk <= uj {
		goto gx
	}
	ul = 0
	lc = 355
	ld = bv
	le = ul
	lf = ul
	lg = uk
de:
	iG = 0
	iH = lc
	iI = ld
	iJ = le
	iK = lf
	iL = lg
as:
	Ex = 0
	aM = iG
	aN = b
	aO = iH
	az = iI
	aP = c
	aQ = g
	aR = Ex
	aS = i
	aT = iJ
	aU = iK
	aV = iL
	aW = h
	aX = Ex
	goto k
aq:
	li = 0
	ED = li
	EE = li
	EF = lh
	EG = li
	EH = bu
	goto gu
gv:
	QN = m.Env.PyObject_SetItem(m, c, ui, bv)
	a = m.M
	uj = QN
	goto gw
df:
	j = Ey
	k = b
	l = 374
	n = c
	o = g
	p = Ez
	q = i
	r = EA
	s = EB
	t = h
	u = EC
	v = 0
	goto b
dg:
	gy = 0
	Ey = gy
	Ez = gy
	EA = gy
	EB = gy
	EC = gy
	goto df
gx:
	um = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < um {
		goto dh
	}
	un = um + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = un
	if un != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
dh:
	QO = m.G1
	QP = *(*int32)(unsafe.Add(a, uint32(QO)+uint32(_consts[45])))
	eu = Fn254(m, QP)
	a = m.M
	if eu == 0 {
		goto dg
	}
	kj = 0
	fm = m.G1
	QQ = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[200])))
	QR = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[137])))
	QS = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[1])))
	QT = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[201])))
	ev = Fn256(m, fm+676192, kj, QQ, kj, QR, QS, QT)
	a = m.M
	if ev == 0 {
		kk = 0
		Ey = kk
		Ez = eu
		EA = kj
		EB = kk
		EC = kk
		goto df
	}
	QU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ev)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ev
	uo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uo
	cP = Fn255(m, eu, b+52, -2147483647, uo)
	a = m.M
	up = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < up {
		goto di
	}
	uq = up + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = uq
	if uq != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
di:
	ur = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < ur {
		goto dj
	}
	us = ur + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = us
	if us != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
dj:
	if cP == 0 {
		goto dg
	}
	QV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	QW = m.G11
	QX = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(QX)+uint32(_consts[159])))
	if QV != QW {
		goto gy
	}
	QY = m.Env.PyDict_SetItem(m, c, ut, cP)
	a = m.M
	uu = QY
gz:
	uv = 0
	if uv <= uu {
		goto gA
	}
	D = 374
	E = cP
	F = uv
g:
	Ew = 0
	lc = D
	ld = E
	le = Ew
	lf = F
	lg = Ew
	goto de
gy:
	QZ = m.Env.PyObject_SetItem(m, c, ut, cP)
	a = m.M
	uu = QZ
	goto gz
gA:
	uw = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < uw {
		goto dk
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = ux
	if ux != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
dk:
	bw = m.Env.PyDict_New(m)
	a = m.M
	if bw == 0 {
		ci = 430
		goto u
	}
	uy = 0
	uz = m.G1
	Q0 = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[134])))
	Q1 = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[202])))
	Q2 = m.Env.PyDict_SetItem(m, bw, Q0, Q1)
	a = m.M
	if uy <= Q2 {
		goto gB
	}
	bm = uy
	bn = 430
	bo = bw
p:
	lb = 0
	iG = bm
	iH = bn
	iI = bo
	iJ = lb
	iK = lb
	iL = lb
	goto as
gB:
	fn = m.G1
	uA = 0
	Q3 = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[203])))
	Q4 = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[137])))
	Q5 = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[1])))
	Q6 = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[204])))
	bx = Fn256(m, fn+676208, uA, Q3, uA, Q4, Q5, Q6)
	a = m.M
	if bx != 0 {
		goto gC
	}
	iE = 430
	iF = bw
at:
	la = 0
	lc = iE
	ld = iF
	le = la
	lf = la
	lg = la
	goto de
gC:
	Q7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+76)) = bw
	fo = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fo {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = fo + 1
	if fo == 1073741823 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = fo
	if fo != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
au:
	Q8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q9 = m.G11
	Ra = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(Ra)+uint32(_consts[205])))
	if Q8 != Q9 {
		goto gD
	}
	Rb = m.Env.PyDict_SetItem(m, c, uB, bx)
	a = m.M
	uC = Rb
gE:
	uD = 0
	if uD <= uC {
		goto gF
	}
	as = 430
	at = c
	au = g
	av = bx
	aw = i
	ax = h
	ay = uD
	goto j
gD:
	Rc = m.Env.PyObject_SetItem(m, c, uB, bx)
	a = m.M
	uC = Rc
	goto gE
gF:
	uE = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < uE {
		goto dl
	}
	uF = uE + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = uF
	if uF != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
dl:
	by = m.Env.PyDict_New(m)
	a = m.M
	if by != 0 {
		goto gG
	}
	fp = 0
	Er = fp
	Es = fp
	Et = fp
	Eu = fp
	Ev = fp
gH:
	j = Er
	k = b
	l = 438
	n = c
	o = g
	p = Es
	q = i
	r = Et
	s = Eu
	t = h
	u = Ev
	v = 0
	goto b
gG:
	uG = 0
	uH = m.G1
	Rd = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[206])))
	Re = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[202])))
	Rf = m.Env.PyDict_SetItem(m, by, Rd, Re)
	a = m.M
	if Rf < uG {
		k8 = uG
		goto av
	}
	uI = 0
	uJ = m.G1
	Rg = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[134])))
	Rh = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[135])))
	Ri = m.Env.PyDict_SetItem(m, by, Rg, Rh)
	a = m.M
	if Ri < uI {
		k8 = uI
		goto av
	}
	ib = 0
	fq = m.G1
	Rj = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[207])))
	Rk = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[137])))
	Rl = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[1])))
	Rm = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[208])))
	bz = Fn256(m, fq+676224, ib, Rj, ib, Rk, Rl, Rm)
	a = m.M
	if bz == ib {
		k8 = ib
		goto av
	}
	Rn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bz)+76)) = by
	fr = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fr {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = fr + 1
	if fr == 1073741823 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = fr
	if fr != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aw:
	Ro = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Rp = m.G11
	Rq = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(Rq)+uint32(_consts[209])))
	if Ro != Rp {
		goto gI
	}
	Rr = m.Env.PyDict_SetItem(m, c, uK, bz)
	a = m.M
	uL = Rr
gJ:
	uM = 0
	if uM <= uL {
		goto gK
	}
	D = 438
	E = bz
	F = uM
	goto g
av:
	k9 = 0
	Er = k9
	Es = by
	Et = k8
	Eu = k9
	Ev = k9
	goto gH
gI:
	Rs = m.Env.PyObject_SetItem(m, c, uK, bz)
	a = m.M
	uL = Rs
	goto gJ
gK:
	uN = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < uN {
		goto dm
	}
	uO = uN + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = uO
	if uO != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
dm:
	bA = m.Env.PyDict_New(m)
	a = m.M
	if bA == 0 {
		ci = 444
		goto u
	}
	uP = 0
	uQ = m.G1
	Rt = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[134])))
	Ru = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[135])))
	Rv = m.Env.PyDict_SetItem(m, bA, Rt, Ru)
	a = m.M
	if !(uP <= Rv) {
		bm = uP
		bn = 444
		bo = bA
		goto p
	}
	fs = m.G1
	uR = 0
	Rw = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[210])))
	Rx = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[137])))
	Ry = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[1])))
	Rz = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[211])))
	bB = Fn256(m, fs+676240, uR, Rw, uR, Rx, Ry, Rz)
	a = m.M
	if bB == 0 {
		iE = 444
		iF = bA
		goto at
	}
	RA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+76)) = bA
	ft = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ft {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = ft + 1
	if ft == 1073741823 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = ft
	if ft != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
ax:
	RB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	RC = m.G11
	RD = m.G1
	uS = *(*int32)(unsafe.Add(a, uint32(RD)+uint32(_consts[212])))
	if RB != RC {
		goto gL
	}
	RE = m.Env.PyDict_SetItem(m, c, uS, bB)
	a = m.M
	uT = RE
gM:
	uU = 0
	if uU <= uT {
		goto gN
	}
	as = 444
	at = c
	au = g
	av = bB
	aw = i
	ax = h
	ay = uU
	goto j
gL:
	RF = m.Env.PyObject_SetItem(m, c, uS, bB)
	a = m.M
	uT = RF
	goto gM
gN:
	uV = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < uV {
		goto dn
	}
	uW = uV + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = uW
	if uW != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
dn:
	S = m.Env.PyDict_New(m)
	a = m.M
	if S != 0 {
		goto gO
	}
	fu = 0
	Em = fu
	En = fu
	Eo = fu
	Ep = fu
	Eq = fu
gP:
	j = Em
	k = b
	l = 450
	n = c
	o = g
	p = En
	q = i
	r = Eo
	s = Ep
	t = h
	u = Eq
	v = 0
	goto b
gO:
	uX = 0
	RG = m.G1
	RH = *(*int32)(unsafe.Add(a, uint32(RG)+uint32(_consts[213])))
	RI = m.G5
	RJ = m.Env.PyDict_SetItem(m, S, RH, RI)
	a = m.M
	if RJ < uX {
		ch = uX
		goto v
	}
	uY = 0
	RK = m.G1
	RL = *(*int32)(unsafe.Add(a, uint32(RK)+uint32(_consts[214])))
	RM = m.G5
	RN = m.Env.PyDict_SetItem(m, S, RL, RM)
	a = m.M
	if RN < uY {
		ch = uY
		goto v
	}
	uZ = 0
	RO = m.G1
	RP = *(*int32)(unsafe.Add(a, uint32(RO)+uint32(_consts[215])))
	RQ = m.G10
	RR = m.Env.PyDict_SetItem(m, S, RP, RQ)
	a = m.M
	if RR < uZ {
		ch = uZ
		goto v
	}
	u0 = 0
	RS = m.G1
	RT = *(*int32)(unsafe.Add(a, uint32(RS)+uint32(_consts[216])))
	RU = m.G5
	RV = m.Env.PyDict_SetItem(m, S, RT, RU)
	a = m.M
	if RV < u0 {
		ch = u0
		goto v
	}
	u1 = 0
	RW = m.G1
	RX = *(*int32)(unsafe.Add(a, uint32(RW)+uint32(_consts[217])))
	RY = m.G10
	RZ = m.Env.PyDict_SetItem(m, S, RX, RY)
	a = m.M
	if RZ < u1 {
		ch = u1
		goto v
	}
	u2 = 0
	R0 = m.G1
	R1 = *(*int32)(unsafe.Add(a, uint32(R0)+uint32(_consts[218])))
	R2 = m.G10
	R3 = m.Env.PyDict_SetItem(m, S, R1, R2)
	a = m.M
	if R3 < u2 {
		ch = u2
		goto v
	}
	kl = 0
	R4 = m.G1
	R5 = *(*int32)(unsafe.Add(a, uint32(R4)+uint32(_consts[219])))
	R6 = m.G10
	R7 = m.Env.PyDict_SetItem(m, S, R5, R6)
	a = m.M
	if R7 < kl {
		ch = kl
		goto v
	}
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		ch = kl
		goto v
	}
	u3 = 0
	u4 = m.G1
	R8 = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[213])))
	R9 = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[220])))
	Sa = m.Env.PyDict_SetItem(m, T, R8, R9)
	a = m.M
	if Sa < u3 {
		cg = u3
		goto w
	}
	u5 = 0
	u6 = m.G1
	Sb = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[214])))
	Sc = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[220])))
	Sd = m.Env.PyDict_SetItem(m, T, Sb, Sc)
	a = m.M
	if Sd < u5 {
		cg = u5
		goto w
	}
	u7 = 0
	u8 = m.G1
	Se = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[215])))
	Sf = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[140])))
	Sg = m.Env.PyDict_SetItem(m, T, Se, Sf)
	a = m.M
	if Sg < u7 {
		cg = u7
		goto w
	}
	u9 = 0
	va = m.G1
	Sh = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[216])))
	Si = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[221])))
	Sj = m.Env.PyDict_SetItem(m, T, Sh, Si)
	a = m.M
	if Sj < u9 {
		cg = u9
		goto w
	}
	vb = 0
	vc = m.G1
	Sk = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[217])))
	Sl = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[140])))
	Sm = m.Env.PyDict_SetItem(m, T, Sk, Sl)
	a = m.M
	if Sm < vb {
		cg = vb
		goto w
	}
	vd = 0
	ve = m.G1
	Sn = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[218])))
	So = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[140])))
	Sp = m.Env.PyDict_SetItem(m, T, Sn, So)
	a = m.M
	if Sp < vd {
		cg = vd
		goto w
	}
	vf = 0
	vg = m.G1
	Sq = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[219])))
	Sr = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[140])))
	Ss = m.Env.PyDict_SetItem(m, T, Sq, Sr)
	a = m.M
	if Ss < vf {
		cg = vf
		goto w
	}
	vh = 0
	vi = m.G1
	St = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[134])))
	Su = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[222])))
	Sv = m.Env.PyDict_SetItem(m, T, St, Su)
	a = m.M
	if Sv < vh {
		cg = vh
		goto w
	}
	fv = m.G1
	vj = 0
	Sw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[223])))
	Sx = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[137])))
	Sy = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[1])))
	Sz = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[224])))
	bc = Fn256(m, fv+676256, vj, Sw, vj, Sx, Sy, Sz)
	a = m.M
	if bc != 0 {
		goto gQ
	}
	bQ = 450
	bR = T
	bS = S
x:
	gx = 0
	aM = gx
	aN = b
	aO = bQ
	az = bR
	aP = c
	aQ = g
	aR = bS
	aS = i
	aT = gx
	aU = gx
	aV = gx
	aW = h
	aX = gx
	goto k
v:
	k7 = 0
	Em = k7
	En = S
	Eo = ch
	Ep = k7
	Eq = k7
	goto gP
ay:
	iD = 0
	aM = k3
	aN = b
	aO = k4
	az = k5
	aP = c
	aQ = g
	aR = k6
	aS = i
	aT = iD
	aU = iD
	aV = iD
	aW = h
	aX = iD
	goto k
w:
	k3 = cg
	k4 = 450
	k5 = T
	k6 = S
	goto ay
gQ:
	SA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+68)) = S
	vk = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < vk {
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = vk + 1
gR:
	*(*int32)(unsafe.Add(a, uint32(bc)+76)) = T
	vl = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < vl {
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = vl + 1
gS:
	vm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < vm {
		goto do
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = vn
	if vn != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
do:
	vo = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < vo {
		goto dp
	}
	vp = vo + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = vp
	if vp != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
dp:
	SB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	SC = m.G11
	SD = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(SD)+uint32(_consts[225])))
	if SB != SC {
		goto gT
	}
	SE = m.Env.PyDict_SetItem(m, c, vq, bc)
	a = m.M
	vr = SE
gU:
	vs = 0
	if vs <= vr {
		goto gV
	}
	gB = bc
	gC = 450
	gD = c
	gE = g
	gF = 0
	gG = i
	gH = h
	gI = vs
	goto I
gT:
	SF = m.Env.PyObject_SetItem(m, c, vq, bc)
	a = m.M
	vr = SF
	goto gU
gV:
	vt = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < vt {
		goto dq
	}
	vu = vt + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = vu
	if vu != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
dq:
	z = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if z != 0 {
		goto gW
	}
	fw = 0
	Eh = fw
	Ei = fw
	Ej = fw
	Ek = fw
	El = fw
gX:
	j = Eh
	k = b
	l = 484
	n = c
	o = g
	p = Ei
	q = i
	r = Ej
	s = Ek
	t = h
	u = El
	v = 0
	goto b
gW:
	vv = 0
	SG = m.G1
	SH = *(*int32)(unsafe.Add(a, uint32(SG)+uint32(_consts[213])))
	SI = m.G5
	SJ = m.Env.PyDict_SetItem(m, z, SH, SI)
	a = m.M
	if SJ < vv {
		bl = vv
		goto m
	}
	vw = 0
	SK = m.G1
	SL = *(*int32)(unsafe.Add(a, uint32(SK)+uint32(_consts[214])))
	SM = m.G5
	SN = m.Env.PyDict_SetItem(m, z, SL, SM)
	a = m.M
	if SN < vw {
		bl = vw
		goto m
	}
	vx = 0
	SO = m.G1
	SP = *(*int32)(unsafe.Add(a, uint32(SO)+uint32(_consts[215])))
	SQ = m.G10
	SR = m.Env.PyDict_SetItem(m, z, SP, SQ)
	a = m.M
	if SR < vx {
		bl = vx
		goto m
	}
	vy = 0
	SS = m.G1
	ST = *(*int32)(unsafe.Add(a, uint32(SS)+uint32(_consts[216])))
	SU = m.G5
	SV = m.Env.PyDict_SetItem(m, z, ST, SU)
	a = m.M
	if SV < vy {
		bl = vy
		goto m
	}
	vz = 0
	SW = m.G1
	SX = *(*int32)(unsafe.Add(a, uint32(SW)+uint32(_consts[217])))
	SY = m.G10
	SZ = m.Env.PyDict_SetItem(m, z, SX, SY)
	a = m.M
	if SZ < vz {
		bl = vz
		goto m
	}
	vA = 0
	S0 = m.G1
	S1 = *(*int32)(unsafe.Add(a, uint32(S0)+uint32(_consts[218])))
	S2 = m.G10
	S3 = m.Env.PyDict_SetItem(m, z, S1, S2)
	a = m.M
	if S3 < vA {
		bl = vA
		goto m
	}
	vB = 0
	S4 = m.G1
	S5 = *(*int32)(unsafe.Add(a, uint32(S4)+uint32(_consts[219])))
	S6 = m.G10
	S7 = m.Env.PyDict_SetItem(m, z, S5, S6)
	a = m.M
	if S7 < vB {
		bl = vB
		goto m
	}
	vC = 0
	S8 = m.G1
	S9 = *(*int32)(unsafe.Add(a, uint32(S8)+uint32(_consts[226])))
	Ta = m.G5
	Tb = m.Env.PyDict_SetItem(m, z, S9, Ta)
	a = m.M
	if Tb < vC {
		bl = vC
		goto m
	}
	km = 0
	Tc = m.G1
	Td = *(*int32)(unsafe.Add(a, uint32(Tc)+uint32(_consts[227])))
	Te = m.G9
	Tf = m.Env.PyDict_SetItem(m, z, Td, Te)
	a = m.M
	if Tf < km {
		bl = km
		goto m
	}
	y = m.Env.X_PyDict_NewPresized(m, int32(11))
	a = m.M
	if y == 0 {
		bl = km
		goto m
	}
	vD = 0
	vE = m.G1
	Tg = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[213])))
	Th = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[220])))
	Ti = m.Env.PyDict_SetItem(m, y, Tg, Th)
	a = m.M
	if Ti < vD {
		a3 = vD
		goto l
	}
	vF = 0
	vG = m.G1
	Tj = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[214])))
	Tk = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[220])))
	Tl = m.Env.PyDict_SetItem(m, y, Tj, Tk)
	a = m.M
	if Tl < vF {
		a3 = vF
		goto l
	}
	vH = 0
	vI = m.G1
	Tm = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[215])))
	Tn = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[140])))
	To = m.Env.PyDict_SetItem(m, y, Tm, Tn)
	a = m.M
	if To < vH {
		a3 = vH
		goto l
	}
	vJ = 0
	vK = m.G1
	Tp = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[216])))
	Tq = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[221])))
	Tr = m.Env.PyDict_SetItem(m, y, Tp, Tq)
	a = m.M
	if Tr < vJ {
		a3 = vJ
		goto l
	}
	vL = 0
	vM = m.G1
	Ts = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[217])))
	Tt = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[140])))
	Tu = m.Env.PyDict_SetItem(m, y, Ts, Tt)
	a = m.M
	if Tu < vL {
		a3 = vL
		goto l
	}
	vN = 0
	vO = m.G1
	Tv = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[218])))
	Tw = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[140])))
	Tx = m.Env.PyDict_SetItem(m, y, Tv, Tw)
	a = m.M
	if Tx < vN {
		a3 = vN
		goto l
	}
	vP = 0
	vQ = m.G1
	Ty = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[219])))
	Tz = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[140])))
	TA = m.Env.PyDict_SetItem(m, y, Ty, Tz)
	a = m.M
	if TA < vP {
		a3 = vP
		goto l
	}
	vR = 0
	vS = m.G1
	TB = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[226])))
	TC = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[228])))
	TD = m.Env.PyDict_SetItem(m, y, TB, TC)
	a = m.M
	if TD < vR {
		a3 = vR
		goto l
	}
	vT = 0
	vU = m.G1
	TE = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[227])))
	TF = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[140])))
	TG = m.Env.PyDict_SetItem(m, y, TE, TF)
	a = m.M
	if TG < vT {
		a3 = vT
		goto l
	}
	vV = 0
	vW = m.G1
	TH = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[229])))
	TI = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[34])))
	TJ = m.Env.PyDict_SetItem(m, y, TH, TI)
	a = m.M
	if TJ < vV {
		a3 = vV
		goto l
	}
	vX = 0
	vY = m.G1
	TK = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[134])))
	TL = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[230])))
	TM = m.Env.PyDict_SetItem(m, y, TK, TL)
	a = m.M
	if TM < vX {
		a3 = vX
		goto l
	}
	fx = m.G1
	vZ = 0
	TN = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[231])))
	TO = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[137])))
	TP = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[1])))
	TQ = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[232])))
	bd = Fn256(m, fx+676272, vZ, TN, vZ, TO, TP, TQ)
	a = m.M
	if bd != 0 {
		goto gY
	}
	bm = z
	bn = 484
	bo = y
	goto p
m:
	k2 = 0
	Eh = z
	Ei = k2
	Ej = bl
	Ek = k2
	El = k2
	goto gX
l:
	k3 = z
	k4 = 484
	k5 = y
	k6 = a3
	goto ay
gY:
	TR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+68)) = z
	v0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < v0 {
		goto gZ
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = v0 + 1
gZ:
	*(*int32)(unsafe.Add(a, uint32(bd)+76)) = y
	v1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < v1 {
		goto g0
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = v1 + 1
g0:
	v2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < v2 {
		goto dr
	}
	v3 = v2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = v3
	if v3 != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
dr:
	v4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < v4 {
		goto ds
	}
	v5 = v4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = v5
	if v5 != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ds:
	TS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	TT = m.G11
	TU = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(TU)+uint32(_consts[233])))
	if TS != TT {
		goto g1
	}
	TV = m.Env.PyDict_SetItem(m, c, v6, bd)
	a = m.M
	v7 = TV
g2:
	v8 = 0
	if v8 <= v7 {
		goto g3
	}
	as = 484
	at = c
	au = g
	av = bd
	aw = i
	ax = h
	ay = v8
	goto j
g1:
	TW = m.Env.PyObject_SetItem(m, c, v6, bd)
	a = m.M
	v7 = TW
	goto g2
g3:
	v9 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < v9 {
		goto dt
	}
	wa = v9 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = wa
	if wa != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
dt:
	bC = m.Env.PyDict_New(m)
	a = m.M
	if bC != 0 {
		goto g4
	}
	fy = 0
	Ec = fy
	Ed = fy
	Ee = fy
	Ef = fy
	Eg = fy
g5:
	j = Ec
	k = b
	l = 529
	n = c
	o = g
	p = Ed
	q = i
	r = Ee
	s = Ef
	t = h
	u = Eg
	v = 0
	goto b
g4:
	wb = 0
	wc = m.G1
	TX = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[234])))
	TY = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[34])))
	TZ = m.Env.PyDict_SetItem(m, bC, TX, TY)
	a = m.M
	if TZ < wb {
		k0 = wb
		goto az
	}
	wd = 0
	we = m.G1
	T1 = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[134])))
	T2 = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[34])))
	T3 = m.Env.PyDict_SetItem(m, bC, T1, T2)
	a = m.M
	if T3 < wd {
		k0 = wd
		goto az
	}
	kn = 0
	fz = m.G1
	T4 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[235])))
	T5 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[137])))
	T6 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[1])))
	T7 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[236])))
	b3 = Fn256(m, fz+676288, 2, T4, kn, T5, T6, T7)
	a = m.M
	if b3 == kn {
		k0 = kn
		goto az
	}
	T8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3)+76)) = bC
	fA = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fA {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = fA + 1
	if fA == 1073741823 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = fA
	if fA != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aA:
	cQ = Fn263(m, b3)
	a = m.M
	if cQ != 0 {
		goto g6
	}
	D = 529
	E = b3
	F = 0
	goto g
az:
	k1 = 0
	Ec = k1
	Ed = bC
	Ee = k0
	Ef = k1
	Eg = k1
	goto g5
g6:
	wf = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < wf {
		goto du
	}
	wg = wf + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = wg
	if wg != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
du:
	T9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ua = m.G11
	Ub = m.G1
	wh = *(*int32)(unsafe.Add(a, uint32(Ub)+uint32(_consts[237])))
	if T9 != Ua {
		goto g7
	}
	Uc = m.Env.PyDict_SetItem(m, c, wh, cQ)
	a = m.M
	wi = Uc
g8:
	wj = 0
	if wj <= wi {
		goto g9
	}
	as = 529
	at = c
	au = g
	av = cQ
	aw = i
	ax = h
	ay = wj
	goto j
g7:
	Ud = m.Env.PyObject_SetItem(m, c, wh, cQ)
	a = m.M
	wi = Ud
	goto g8
g9:
	wk = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < wk {
		goto dv
	}
	wl = wk + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = wl
	if wl != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
dv:
	be = m.Env.PyDict_New(m)
	a = m.M
	if be != 0 {
		goto ha
	}
	fB = 0
	D7 = fB
	D8 = fB
	D9 = fB
	Ea = fB
	Eb = fB
hb:
	j = D7
	k = b
	l = 540
	n = c
	o = g
	p = D8
	q = i
	r = D9
	s = Ea
	t = h
	u = Eb
	v = 0
	goto b
ha:
	wm = 0
	wn = m.G1
	Ue = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[238])))
	Uf = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[239])))
	Ug = m.Env.PyDict_SetItem(m, be, Ue, Uf)
	a = m.M
	if Ug < wm {
		iC = wm
		goto U
	}
	wo = 0
	wp = m.G1
	Uh = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[234])))
	Ui = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[34])))
	Uj = m.Env.PyDict_SetItem(m, be, Uh, Ui)
	a = m.M
	if Uj < wo {
		iC = wo
		goto U
	}
	wq = 0
	wr = m.G1
	Uk = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[134])))
	Ul = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[240])))
	Um = m.Env.PyDict_SetItem(m, be, Uk, Ul)
	a = m.M
	if Um < wq {
		iC = wq
		goto U
	}
	ko = 0
	fC = m.G1
	Un = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[241])))
	Uo = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[137])))
	Up = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[1])))
	Uq = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[242])))
	b4 = Fn256(m, fC+676304, 2, Un, ko, Uo, Up, Uq)
	a = m.M
	if b4 == ko {
		iC = ko
		goto U
	}
	Ur = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b4)+76)) = be
	fD = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fD {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = fD + 1
	if fD == 1073741823 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = fD
	if fD != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aB:
	cR = Fn263(m, b4)
	a = m.M
	if cR != 0 {
		goto hc
	}
	D = 540
	E = b4
	F = 0
	goto g
U:
	kZ = 0
	D7 = kZ
	D8 = be
	D9 = iC
	Ea = kZ
	Eb = kZ
	goto hb
hc:
	ws = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ws {
		goto dw
	}
	wt = ws + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = wt
	if wt != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
dw:
	Us = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ut = m.G11
	Uu = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(Uu)+uint32(_consts[243])))
	if Us != Ut {
		goto hd
	}
	Uv = m.Env.PyDict_SetItem(m, c, wu, cR)
	a = m.M
	wv = Uv
he:
	ww = 0
	if ww <= wv {
		goto hf
	}
	as = 540
	at = c
	au = g
	av = cR
	aw = i
	ax = h
	ay = ww
	goto j
hd:
	Uw = m.Env.PyObject_SetItem(m, c, wu, cR)
	a = m.M
	wv = Uw
	goto he
hf:
	wx = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < wx {
		goto dx
	}
	wy = wx + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = wy
	if wy != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
dx:
	ao = m.Env.PyDict_New(m)
	a = m.M
	if ao != 0 {
		goto hg
	}
	fE = 0
	D2 = fE
	D3 = fE
	D4 = fE
	D5 = fE
	D6 = fE
hh:
	j = D2
	k = b
	l = 551
	n = c
	o = g
	p = D3
	q = i
	r = D4
	s = D5
	t = h
	u = D6
	v = 0
	goto b
hg:
	wz = 0
	Ux = m.G1
	Uy = *(*int32)(unsafe.Add(a, uint32(Ux)+uint32(_consts[244])))
	Uz = m.G5
	UA = m.Env.PyDict_SetItem(m, ao, Uy, Uz)
	a = m.M
	if UA < wz {
		gw = wz
		goto J
	}
	wA = 0
	wB = m.G1
	UB = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[245])))
	UC = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[246])))
	UD = m.Env.PyDict_SetItem(m, ao, UB, UC)
	a = m.M
	if UD < wA {
		gw = wA
		goto J
	}
	wC = 0
	UE = m.G1
	UF = *(*int32)(unsafe.Add(a, uint32(UE)+uint32(_consts[247])))
	UG = m.G5
	UH = m.Env.PyDict_SetItem(m, ao, UF, UG)
	a = m.M
	if UH < wC {
		gw = wC
		goto J
	}
	kp = 0
	UI = m.G1
	UJ = *(*int32)(unsafe.Add(a, uint32(UI)+uint32(_consts[248])))
	UK = m.G10
	UL = m.Env.PyDict_SetItem(m, ao, UJ, UK)
	a = m.M
	if UL < kp {
		gw = kp
		goto J
	}
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		gw = kp
		goto J
	}
	wD = 0
	wE = m.G1
	UM = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[238])))
	UN = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[239])))
	UO = m.Env.PyDict_SetItem(m, ac, UM, UN)
	a = m.M
	if UO < wD {
		c8 = wD
		goto A
	}
	wF = 0
	wG = m.G1
	UP = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[249])))
	UQ = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[89])))
	UR = m.Env.PyDict_SetItem(m, ac, UP, UQ)
	a = m.M
	if UR < wF {
		c8 = wF
		goto A
	}
	wH = 0
	wI = m.G1
	US = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[244])))
	UT = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[230])))
	UU = m.Env.PyDict_SetItem(m, ac, US, UT)
	a = m.M
	if UU < wH {
		c8 = wH
		goto A
	}
	wJ = 0
	wK = m.G1
	UV = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[245])))
	UW = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[230])))
	UX = m.Env.PyDict_SetItem(m, ac, UV, UW)
	a = m.M
	if UX < wJ {
		c8 = wJ
		goto A
	}
	wL = 0
	wM = m.G1
	UY = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[247])))
	UZ = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[81])))
	U0 = m.Env.PyDict_SetItem(m, ac, UY, UZ)
	a = m.M
	if U0 < wL {
		c8 = wL
		goto A
	}
	wN = 0
	wO = m.G1
	U1 = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[248])))
	U2 = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[140])))
	U3 = m.Env.PyDict_SetItem(m, ac, U1, U2)
	a = m.M
	if U3 < wN {
		c8 = wN
		goto A
	}
	wP = 0
	wQ = m.G1
	U4 = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[134])))
	U5 = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[240])))
	U6 = m.Env.PyDict_SetItem(m, ac, U4, U5)
	a = m.M
	if U6 < wP {
		c8 = wP
		goto A
	}
	fF = m.G1
	U7 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[250])))
	U8 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[137])))
	U9 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[1])))
	Va = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[251])))
	bD = Fn256(m, fF+676320, 2, U7, 0, U8, U9, Va)
	a = m.M
	if bD != 0 {
		goto hi
	}
	bQ = 551
	bR = ac
	bS = ao
	goto x
J:
	kY = 0
	D2 = kY
	D3 = ao
	D4 = gw
	D5 = kY
	D6 = kY
	goto hh
A:
	k3 = c8
	k4 = 551
	k5 = ac
	k6 = ao
	goto ay
hi:
	Vb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bD)+68)) = ao
	wR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < wR {
		goto hj
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = wR + 1
hj:
	*(*int32)(unsafe.Add(a, uint32(bD)+76)) = ac
	wS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < wS {
		goto hk
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = wS + 1
hk:
	wT = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < wT {
		goto dy
	}
	wU = wT + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = wU
	if wU != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
dy:
	wV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < wV {
		goto dz
	}
	wW = wV + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = wW
	if wW != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
dz:
	cS = Fn263(m, bD)
	a = m.M
	if cS != 0 {
		goto hl
	}
	gu = bD
	gv = 551
V:
	D1 = 0
	gB = gu
	gC = gv
	gD = c
	gE = g
	gF = D1
	gG = i
	gH = h
	gI = D1
	goto I
hl:
	wX = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < wX {
		goto dA
	}
	wY = wX + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = wY
	if wY != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
dA:
	Vc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Vd = m.G11
	Ve = m.G1
	wZ = *(*int32)(unsafe.Add(a, uint32(Ve)+uint32(_consts[252])))
	if Vc != Vd {
		goto hm
	}
	Vf = m.Env.PyDict_SetItem(m, c, wZ, cS)
	a = m.M
	w0 = Vf
hn:
	w1 = 0
	if w1 <= w0 {
		goto ho
	}
	D = 551
	E = cS
	F = w1
	goto g
hm:
	Vg = m.Env.PyObject_SetItem(m, c, wZ, cS)
	a = m.M
	w0 = Vg
	goto hn
ho:
	w2 = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < w2 {
		goto dB
	}
	w3 = w2 + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = w3
	if w3 != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
dB:
	ap = m.Env.PyDict_New(m)
	a = m.M
	if ap == 0 {
		ci = 574
		goto u
	}
	w4 = 0
	Vh = m.G1
	Vi = *(*int32)(unsafe.Add(a, uint32(Vh)+uint32(_consts[244])))
	Vj = m.G5
	Vk = m.Env.PyDict_SetItem(m, ap, Vi, Vj)
	a = m.M
	if Vk < w4 {
		gt = w4
		goto K
	}
	w5 = 0
	w6 = m.G1
	Vl = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[245])))
	Vm = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[246])))
	Vn = m.Env.PyDict_SetItem(m, ap, Vl, Vm)
	a = m.M
	if Vn < w5 {
		gt = w5
		goto K
	}
	w7 = 0
	Vo = m.G1
	Vp = *(*int32)(unsafe.Add(a, uint32(Vo)+uint32(_consts[247])))
	Vq = m.G5
	Vr = m.Env.PyDict_SetItem(m, ap, Vp, Vq)
	a = m.M
	if Vr < w7 {
		gt = w7
		goto K
	}
	kq = 0
	Vs = m.G1
	Vt = *(*int32)(unsafe.Add(a, uint32(Vs)+uint32(_consts[248])))
	Vu = m.G10
	Vv = m.Env.PyDict_SetItem(m, ap, Vt, Vu)
	a = m.M
	if Vv < kq {
		gt = kq
		goto K
	}
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		gt = kq
		goto K
	}
	w8 = 0
	w9 = m.G1
	Vw = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[238])))
	Vx = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[239])))
	Vy = m.Env.PyDict_SetItem(m, ad, Vw, Vx)
	a = m.M
	if Vy < w8 {
		c7 = w8
		goto B
	}
	xa = 0
	xb = m.G1
	Vz = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[253])))
	VA = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[254])))
	VB = m.Env.PyDict_SetItem(m, ad, Vz, VA)
	a = m.M
	if VB < xa {
		c7 = xa
		goto B
	}
	xc = 0
	xd = m.G1
	VC = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[244])))
	VD = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[230])))
	VE = m.Env.PyDict_SetItem(m, ad, VC, VD)
	a = m.M
	if VE < xc {
		c7 = xc
		goto B
	}
	xe = 0
	xf = m.G1
	VF = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[245])))
	VG = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[230])))
	VH = m.Env.PyDict_SetItem(m, ad, VF, VG)
	a = m.M
	if VH < xe {
		c7 = xe
		goto B
	}
	xg = 0
	xh = m.G1
	VI = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[247])))
	VJ = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[81])))
	VK = m.Env.PyDict_SetItem(m, ad, VI, VJ)
	a = m.M
	if VK < xg {
		c7 = xg
		goto B
	}
	xi = 0
	xj = m.G1
	VL = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[248])))
	VM = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[140])))
	VN = m.Env.PyDict_SetItem(m, ad, VL, VM)
	a = m.M
	if VN < xi {
		c7 = xi
		goto B
	}
	xk = 0
	xl = m.G1
	VO = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[134])))
	VP = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[240])))
	VQ = m.Env.PyDict_SetItem(m, ad, VO, VP)
	a = m.M
	if VQ < xk {
		c7 = xk
		goto B
	}
	fG = m.G1
	VR = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[255])))
	VS = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[137])))
	VT = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[1])))
	VU = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[256])))
	bE = Fn256(m, fG+676336, 2, VR, 0, VS, VT, VU)
	a = m.M
	if bE != 0 {
		goto hp
	}
	kr = 0
	iG = ad
	iH = 574
	iI = ap
	iJ = kr
	iK = kr
	iL = kr
	goto as
K:
	bm = gt
	bn = 574
	bo = ap
	goto p
B:
	iB = 0
	aM = ad
	aN = b
	aO = 574
	az = ap
	aP = c
	aQ = g
	aR = c7
	aS = i
	aT = iB
	aU = iB
	aV = iB
	aW = h
	aX = iB
	goto k
hp:
	VV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+68)) = ap
	xm = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < xm {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = xm + 1
hq:
	*(*int32)(unsafe.Add(a, uint32(bE)+76)) = ad
	xn = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < xn {
		goto hr
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = xn + 1
hr:
	xo = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < xo {
		goto dC
	}
	xp = xo + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = xp
	if xp != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
dC:
	xq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < xq {
		goto dD
	}
	xr = xq + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = xr
	if xr != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
dD:
	cT = Fn263(m, bE)
	a = m.M
	if cT != 0 {
		goto hs
	}
	ic = 0
	DW = ic
	DX = bE
	DY = ic
	DZ = ic
	D0 = ic
ht:
	j = DW
	k = b
	l = 574
	n = c
	o = g
	p = DX
	q = i
	r = DY
	s = DZ
	t = h
	u = D0
	v = 0
	goto b
hs:
	xs = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < xs {
		goto dE
	}
	xt = xs + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = xt
	if xt != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
dE:
	VW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	VX = m.G11
	VY = m.G1
	xu = *(*int32)(unsafe.Add(a, uint32(VY)+uint32(_consts[257])))
	if VW != VX {
		goto hu
	}
	VZ = m.Env.PyDict_SetItem(m, c, xu, cT)
	a = m.M
	xv = VZ
hv:
	xw = 0
	if xw <= xv {
		goto hw
	}
	ks = 0
	DW = cT
	DX = ks
	DY = xw
	DZ = ks
	D0 = ks
	goto ht
hu:
	V0 = m.Env.PyObject_SetItem(m, c, xu, cT)
	a = m.M
	xv = V0
	goto hv
hw:
	xx = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < xx {
		goto dF
	}
	xy = xx + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = xy
	if xy != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
dF:
	bf = m.Env.PyDict_New(m)
	a = m.M
	if bf != 0 {
		goto hx
	}
	xz = 0
	xG = xz
	xH = xz
hy:
	ku = 0
	DR = ku
	DS = xG
	DT = ku
	DU = ku
	DV = xH
hz:
	j = DR
	k = b
	l = 594
	n = c
	o = g
	p = DS
	q = i
	r = DT
	s = DU
	t = h
	u = DV
	v = 0
	goto b
dG:
	DR = DN
	DS = DO
	DT = DP
	DU = 0
	DV = DQ
	goto hz
W:
	DM = 0
	DN = bf
	DO = DM
	DP = iA
	DQ = DM
	goto dG
hA:
	xI = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < xI {
		goto dH
	}
	xJ = xI + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = xJ
	if xJ != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
dH:
	Wf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Wg = m.G11
	Wh = m.G1
	xK = *(*int32)(unsafe.Add(a, uint32(Wh)+uint32(_consts[258])))
	if Wf != Wg {
		goto hB
	}
	Wi = m.Env.PyDict_SetItem(m, c, xK, cU)
	a = m.M
	xL = Wi
hC:
	xM = 0
	if xM <= xL {
		goto hD
	}
	xN = 0
	DN = cU
	DO = xN
	DP = xM
	DQ = xN
	goto dG
hx:
	xA = 0
	xB = m.G1
	V1 = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[238])))
	V2 = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[239])))
	V3 = m.Env.PyDict_SetItem(m, bf, V1, V2)
	a = m.M
	if V3 < xA {
		iA = xA
		goto W
	}
	xC = 0
	xD = m.G1
	V4 = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[234])))
	V5 = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[34])))
	V6 = m.Env.PyDict_SetItem(m, bf, V4, V5)
	a = m.M
	if V6 < xC {
		iA = xC
		goto W
	}
	xE = 0
	xF = m.G1
	V7 = *(*int32)(unsafe.Add(a, uint32(xF)+uint32(_consts[134])))
	V8 = *(*int32)(unsafe.Add(a, uint32(xF)+uint32(_consts[240])))
	V9 = m.Env.PyDict_SetItem(m, bf, V7, V8)
	a = m.M
	if V9 < xE {
		iA = xE
		goto W
	}
	kt = 0
	fH = m.G1
	Wa = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[259])))
	Wb = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[137])))
	Wc = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[1])))
	Wd = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[260])))
	b5 = Fn256(m, fH+676352, 2, Wa, kt, Wb, Wc, Wd)
	a = m.M
	if b5 == kt {
		iA = kt
		goto W
	}
	We = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5)+76)) = bf
	fI = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fI {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = fI + 1
	if fI == 1073741823 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = fI
	if fI != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aC:
	cU = Fn263(m, b5)
	a = m.M
	if cU != 0 {
		goto hA
	}
	xG = b5
	xH = 0
	goto hy
hB:
	Wj = m.Env.PyObject_SetItem(m, c, xK, cU)
	a = m.M
	xL = Wj
	goto hC
hD:
	xO = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < xO {
		goto dI
	}
	xP = xO + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = xP
	if xP != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
dI:
	aZ = m.Env.PyDict_New(m)
	a = m.M
	if aZ != 0 {
		goto hE
	}
	xQ = 0
	x0 = xQ
	x1 = xQ
hF:
	kx = 0
	DH = kx
	DI = x0
	DJ = kx
	DK = kx
	DL = x1
hG:
	j = DH
	k = b
	l = 608
	n = c
	o = g
	p = DI
	q = i
	r = DJ
	s = DK
	t = h
	u = DL
	v = 0
	goto b
dJ:
	DH = DD
	DI = DE
	DJ = DF
	DK = 0
	DL = DG
	goto hG
L:
	DC = 0
	DD = aZ
	DE = DC
	DF = gs
	DG = DC
	goto dJ
hH:
	x2 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < x2 {
		goto dK
	}
	x3 = x2 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = x3
	if x3 != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
dK:
	WC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	WD = m.G11
	WE = m.G1
	x4 = *(*int32)(unsafe.Add(a, uint32(WE)+uint32(_consts[261])))
	if WC != WD {
		goto hI
	}
	WF = m.Env.PyDict_SetItem(m, c, x4, cV)
	a = m.M
	x5 = WF
hJ:
	x6 = 0
	if x6 <= x5 {
		goto hK
	}
	x7 = 0
	DD = cV
	DE = x7
	DF = x6
	DG = x7
	goto dJ
hE:
	xR = 0
	xS = m.G1
	Wk = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[238])))
	Wl = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[239])))
	Wm = m.Env.PyDict_SetItem(m, aZ, Wk, Wl)
	a = m.M
	if Wm < xR {
		gs = xR
		goto L
	}
	xT = 0
	xU = m.G1
	Wn = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[262])))
	Wo = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[263])))
	Wp = m.Env.PyDict_SetItem(m, aZ, Wn, Wo)
	a = m.M
	if Wp < xT {
		gs = xT
		goto L
	}
	xV = 0
	xW = m.G1
	Wq = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[264])))
	Wr = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[34])))
	Ws = m.Env.PyDict_SetItem(m, aZ, Wq, Wr)
	a = m.M
	if Ws < xV {
		gs = xV
		goto L
	}
	xX = 0
	xY = m.G1
	Wt = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[134])))
	Wu = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[240])))
	Wv = m.Env.PyDict_SetItem(m, aZ, Wt, Wu)
	a = m.M
	if Wv < xX {
		gs = xX
		goto L
	}
	kv = 0
	fJ = m.G1
	Ww = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[265])))
	Wx = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[137])))
	Wy = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[1])))
	Wz = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[266])))
	bF = Fn256(m, fJ+676368, 2, Ww, kv, Wx, Wy, Wz)
	a = m.M
	if bF == kv {
		gs = kv
		goto L
	}
	WA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bF)
	a = m.M
	WB = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(WB)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(bF)+64)) = kw
	xZ = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < xZ {
		goto hL
	}
	*(*int32)(unsafe.Add(a, uint32(kw))) = xZ + 1
hL:
	*(*int32)(unsafe.Add(a, uint32(bF)+76)) = aZ
	fK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fK {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fK + 1
	if fK == 1073741823 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fK
	if fK != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aD:
	cV = Fn263(m, bF)
	a = m.M
	if cV != 0 {
		goto hH
	}
	x0 = bF
	x1 = 0
	goto hF
hI:
	WG = m.Env.PyObject_SetItem(m, c, x4, cV)
	a = m.M
	x5 = WG
	goto hJ
hK:
	x8 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < x8 {
		goto dL
	}
	x9 = x8 + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = x9
	if x9 != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
dL:
	aF = m.Env.PyDict_New(m)
	a = m.M
	if aF != 0 {
		goto hM
	}
	ya = 0
	Dr = ya
	Ds = ya
hN:
	Dt = 0
	Du = Dr
	Dv = Ds
hO:
	Dw = 0
	Dx = Dt
	Dy = Du
	Dz = Dw
	DA = Dw
	DB = Dv
hP:
	j = Dx
	k = b
	l = 632
	n = c
	o = g
	p = Dy
	q = i
	r = Dz
	s = DA
	t = h
	u = DB
	v = 0
	goto b
hM:
	yb = 0
	yc = m.G1
	WH = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[268])))
	WI = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[240])))
	WJ = m.Env.PyDict_SetItem(m, aF, WH, WI)
	a = m.M
	if !(yb <= WJ) {
		ky = 0
		Dx = aF
		Dy = ky
		Dz = yb
		DA = ky
		DB = ky
		goto hP
	}
	yd = m.G1
	WK = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[264])))
	WL = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[222])))
	WM = m.Env.PyDict_SetItem(m, aF, WK, WL)
	a = m.M
	if WM < 0 {
		goto M
	}
	ye = m.G1
	WN = *(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[269])))
	WO = *(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[270])))
	WP = m.Env.PyDict_SetItem(m, aF, WN, WO)
	a = m.M
	if WP < 0 {
		goto M
	}
	yf = m.G1
	WQ = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[271])))
	WR = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[140])))
	WS = m.Env.PyDict_SetItem(m, aF, WQ, WR)
	a = m.M
	if WS < 0 {
		goto M
	}
	yg = m.G1
	WT = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[134])))
	WU = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[240])))
	WV = m.Env.PyDict_SetItem(m, aF, WT, WU)
	a = m.M
	if WV < 0 {
		goto M
	}
	fL = m.G1
	kz = 0
	WW = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[272])))
	WX = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[137])))
	WY = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[1])))
	WZ = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[273])))
	bG = Fn256(m, fL+676384, kz, WW, kz, WX, WY, WZ)
	a = m.M
	if bG == kz {
		goto M
	}
	W0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bG)+76)) = aF
	fM = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fM {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = fM + 1
	if fM == 1073741823 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = fM
	if fM != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aE:
	W1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W2 = m.G11
	W3 = m.G1
	yh = *(*int32)(unsafe.Add(a, uint32(W3)+uint32(_consts[274])))
	if W1 != W2 {
		goto hQ
	}
	W4 = m.Env.PyDict_SetItem(m, c, yh, bG)
	a = m.M
	yi = W4
hR:
	if 0 <= yi {
		goto hS
	}
	Dr = bG
	Ds = 0
	goto hN
M:
	Dq = 0
	Dt = aF
	Du = Dq
	Dv = Dq
	goto hO
hQ:
	W5 = m.Env.PyObject_SetItem(m, c, yh, bG)
	a = m.M
	yi = W5
	goto hR
hS:
	yj = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < yj {
		goto dM
	}
	yk = yj + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = yk
	if yk != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
dM:
	aq = m.Env.PyDict_New(m)
	a = m.M
	if aq != 0 {
		goto hT
	}
	yl = 0
	Do = yl
	Dp = yl
hU:
	kU = 0
	kV = Do
	kW = Dp
dN:
	kX = 0
	j = kU
	k = b
	l = 650
	n = c
	o = g
	p = kV
	q = i
	r = kX
	s = kX
	t = h
	u = kW
	v = kX
	goto b
hT:
	W6 = m.G1
	W7 = *(*int32)(unsafe.Add(a, uint32(W6)+uint32(_consts[213])))
	W8 = m.G5
	W9 = m.Env.PyDict_SetItem(m, aq, W7, W8)
	a = m.M
	if W9 < 0 {
		goto N
	}
	Xa = m.G1
	Xb = *(*int32)(unsafe.Add(a, uint32(Xa)+uint32(_consts[214])))
	Xc = m.G5
	Xd = m.Env.PyDict_SetItem(m, aq, Xb, Xc)
	a = m.M
	if Xd < 0 {
		goto N
	}
	Xe = m.G1
	Xf = *(*int32)(unsafe.Add(a, uint32(Xe)+uint32(_consts[275])))
	Xg = m.G5
	Xh = m.Env.PyDict_SetItem(m, aq, Xf, Xg)
	a = m.M
	if Xh < 0 {
		goto N
	}
	Xi = m.G1
	Xj = *(*int32)(unsafe.Add(a, uint32(Xi)+uint32(_consts[271])))
	Xk = m.G10
	Xl = m.Env.PyDict_SetItem(m, aq, Xj, Xk)
	a = m.M
	if Xl < 0 {
		goto N
	}
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		goto N
	}
	ym = m.G1
	Xm = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[268])))
	Xn = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[240])))
	Xo = m.Env.PyDict_SetItem(m, ah, Xm, Xn)
	a = m.M
	if 0 <= Xo {
		goto hV
	}
	kU = ah
	kV = aq
	kW = 0
	goto dN
N:
	Do = aq
	Dp = 0
	goto hU
hV:
	yn = m.G1
	Xp = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[213])))
	Xq = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[220])))
	Xr = m.Env.PyDict_SetItem(m, ah, Xp, Xq)
	a = m.M
	if Xr < 0 {
		goto D
	}
	yo = m.G1
	Xs = *(*int32)(unsafe.Add(a, uint32(yo)+uint32(_consts[214])))
	Xt = *(*int32)(unsafe.Add(a, uint32(yo)+uint32(_consts[220])))
	Xu = m.Env.PyDict_SetItem(m, ah, Xs, Xt)
	a = m.M
	if Xu < 0 {
		goto D
	}
	yp = m.G1
	Xv = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[275])))
	Xw = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[276])))
	Xx = m.Env.PyDict_SetItem(m, ah, Xv, Xw)
	a = m.M
	if Xx < 0 {
		goto D
	}
	yq = m.G1
	Xy = *(*int32)(unsafe.Add(a, uint32(yq)+uint32(_consts[271])))
	Xz = *(*int32)(unsafe.Add(a, uint32(yq)+uint32(_consts[140])))
	XA = m.Env.PyDict_SetItem(m, ah, Xy, Xz)
	a = m.M
	if XA < 0 {
		goto D
	}
	yr = m.G1
	XB = *(*int32)(unsafe.Add(a, uint32(yr)+uint32(_consts[134])))
	XC = *(*int32)(unsafe.Add(a, uint32(yr)+uint32(_consts[240])))
	XD = m.Env.PyDict_SetItem(m, ah, XB, XC)
	a = m.M
	if XD < 0 {
		goto D
	}
	fN = m.G1
	kA = 0
	XE = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[277])))
	XF = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[137])))
	XG = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[1])))
	XH = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[278])))
	bg = Fn256(m, fN+676400, kA, XE, kA, XF, XG, XH)
	a = m.M
	if bg == kA {
		goto D
	}
	XI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+68)) = aq
	ys = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ys {
		goto hW
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = ys + 1
hW:
	*(*int32)(unsafe.Add(a, uint32(bg)+76)) = ah
	yt = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < yt {
		goto hX
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = yt + 1
hX:
	yu = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < yu {
		goto dO
	}
	yv = yu + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = yv
	if yv != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
dO:
	yw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < yw {
		goto dP
	}
	yx = yw + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = yx
	if yx != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
dP:
	XJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	XK = m.G11
	XL = m.G1
	yy = *(*int32)(unsafe.Add(a, uint32(XL)+uint32(_consts[21])))
	if XJ != XK {
		goto hY
	}
	XM = m.Env.PyDict_SetItem(m, c, yy, bg)
	a = m.M
	yz = XM
hZ:
	yA = 0
	if yA <= yz {
		goto h0
	}
	D = 650
	E = bg
	F = yA
	goto g
D:
	kU = ah
	kV = aq
	kW = 0
	goto dN
hY:
	XN = m.Env.PyObject_SetItem(m, c, yy, bg)
	a = m.M
	yz = XN
	goto hZ
h0:
	yB = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < yB {
		goto dQ
	}
	yC = yB + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = yC
	if yC != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
dQ:
	aG = m.Env.PyDict_New(m)
	a = m.M
	if aG == 0 {
		ci = 682
		goto u
	}
	yD = 0
	yE = m.G1
	XO = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[215])))
	XP = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[140])))
	XQ = m.Env.PyDict_SetItem(m, aG, XO, XP)
	a = m.M
	if XQ < yD {
		kT = yD
		goto aF
	}
	yF = 0
	yG = m.G1
	XR = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[279])))
	XS = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[230])))
	XT = m.Env.PyDict_SetItem(m, aG, XR, XS)
	a = m.M
	if XT < yF {
		kT = yF
		goto aF
	}
	yH = 0
	yI = m.G1
	XU = *(*int32)(unsafe.Add(a, uint32(yI)+uint32(_consts[134])))
	XV = *(*int32)(unsafe.Add(a, uint32(yI)+uint32(_consts[222])))
	XW = m.Env.PyDict_SetItem(m, aG, XU, XV)
	a = m.M
	if XW < yH {
		kT = yH
		goto aF
	}
	yJ = 0
	fO = m.G1
	XX = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[280])))
	XY = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[137])))
	XZ = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[1])))
	X0 = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[281])))
	aH = Fn256(m, fO+676416, 2, XX, yJ, XY, XZ, X0)
	a = m.M
	if aH != 0 {
		goto h1
	}
	bQ = 682
	bR = aG
	bS = yJ
	goto x
aF:
	bm = kT
	bn = 682
	bo = aG
	goto p
h1:
	X1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	kB = 0
	X2 = m.G1
	X3 = *(*int32)(unsafe.Add(a, uint32(X2)+uint32(_consts[282])))
	yK = m.Env.PyObject_CallObject(m, X3, kB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+56)) = yK
	if yK != 0 {
		goto h2
	}
	iw = aH
	ix = 682
	iy = aG
	iz = kB
aG:
	Dn = 0
	iG = iw
	iH = ix
	iI = iy
	iJ = Dn
	iK = iz
	iL = Dn
	goto as
h2:
	X4 = m.G1
	X5 = *(*int32)(unsafe.Add(a, uint32(X4)+uint32(_consts[85])))
	yL = Fn254(m, X5)
	a = m.M
	if yL == 0 {
		iw = aH
		ix = 683
		iy = aG
		iz = kB
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+76)) = aG
	X6 = *(*int32)(unsafe.Add(a, uint32(aH)+56))
	*(*int32)(unsafe.Add(a, uint32(X6)+8)) = yL
	X7 = m.G2
	*(*int32)(unsafe.Add(a, uint32(aH)+72)) = X7 + 0
	fP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fP {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = fP + 1
	if fP == 1073741823 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = fP
	if fP != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aH:
	cW = Fn263(m, aH)
	a = m.M
	if cW == 0 {
		gu = aH
		gv = 682
		goto V
	}
	yM = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < yM {
		goto dR
	}
	yN = yM + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = yN
	if yN != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
dR:
	X8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X9 = m.G11
	Ya = m.G1
	yO = *(*int32)(unsafe.Add(a, uint32(Ya)+uint32(_consts[283])))
	if X8 != X9 {
		goto h3
	}
	Yb = m.Env.PyDict_SetItem(m, c, yO, cW)
	a = m.M
	yP = Yb
h4:
	yQ = 0
	if yQ <= yP {
		goto h5
	}
	D = 682
	E = cW
	F = yQ
	goto g
h3:
	Yc = m.Env.PyObject_SetItem(m, c, yO, cW)
	a = m.M
	yP = Yc
	goto h4
h5:
	yR = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < yR {
		goto dS
	}
	yS = yR + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = yS
	if yS != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
dS:
	ar = m.Env.PyDict_New(m)
	a = m.M
	if ar == 0 {
		ci = 691
		goto u
	}
	yT = 0
	yU = m.G1
	Yd = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[215])))
	Ye = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[140])))
	Yf = m.Env.PyDict_SetItem(m, ar, Yd, Ye)
	a = m.M
	if Yf < yT {
		iv = yT
		goto X
	}
	yV = 0
	yW = m.G1
	Yg = *(*int32)(unsafe.Add(a, uint32(yW)+uint32(_consts[279])))
	Yh = *(*int32)(unsafe.Add(a, uint32(yW)+uint32(_consts[230])))
	Yi = m.Env.PyDict_SetItem(m, ar, Yg, Yh)
	a = m.M
	if Yi < yV {
		iv = yV
		goto X
	}
	yX = 0
	yY = m.G1
	Yj = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[229])))
	Yk = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[34])))
	Yl = m.Env.PyDict_SetItem(m, ar, Yj, Yk)
	a = m.M
	if Yl < yX {
		iv = yX
		goto X
	}
	yZ = 0
	y0 = m.G1
	Ym = *(*int32)(unsafe.Add(a, uint32(y0)+uint32(_consts[134])))
	Yn = *(*int32)(unsafe.Add(a, uint32(y0)+uint32(_consts[230])))
	Yo = m.Env.PyDict_SetItem(m, ar, Ym, Yn)
	a = m.M
	if Yo < yZ {
		iv = yZ
		goto X
	}
	y1 = 0
	fQ = m.G1
	Yp = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[284])))
	Yq = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[137])))
	Yr = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[1])))
	Ys = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[285])))
	aI = Fn256(m, fQ+676432, 2, Yp, y1, Yq, Yr, Ys)
	a = m.M
	if aI != 0 {
		goto h6
	}
	bQ = 691
	bR = ar
	bS = y1
	goto x
X:
	bm = iv
	bn = 691
	bo = ar
	goto p
h6:
	Yt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	kC = 0
	Yu = m.G1
	Yv = *(*int32)(unsafe.Add(a, uint32(Yu)+uint32(_consts[282])))
	y2 = m.Env.PyObject_CallObject(m, Yv, kC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+56)) = y2
	if y2 == 0 {
		iw = aI
		ix = 691
		iy = ar
		iz = kC
		goto aG
	}
	Yw = m.G1
	Yx = *(*int32)(unsafe.Add(a, uint32(Yw)+uint32(_consts[85])))
	y3 = Fn254(m, Yx)
	a = m.M
	if y3 == 0 {
		iw = aI
		ix = 693
		iy = ar
		iz = kC
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+76)) = ar
	Yy = *(*int32)(unsafe.Add(a, uint32(aI)+56))
	*(*int32)(unsafe.Add(a, uint32(Yy)+8)) = y3
	Yz = m.G2
	*(*int32)(unsafe.Add(a, uint32(aI)+72)) = Yz + 1
	fR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fR {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = fR + 1
	if fR == 1073741823 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = fR
	if fR != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aI:
	cX = Fn263(m, aI)
	a = m.M
	if cX == 0 {
		gu = aI
		gv = 691
		goto V
	}
	y4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < y4 {
		goto dT
	}
	y5 = y4 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = y5
	if y5 != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
dT:
	YA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	YB = m.G11
	YC = m.G1
	y6 = *(*int32)(unsafe.Add(a, uint32(YC)+uint32(_consts[286])))
	if YA != YB {
		goto h7
	}
	YD = m.Env.PyDict_SetItem(m, c, y6, cX)
	a = m.M
	y7 = YD
h8:
	y8 = 0
	if y8 <= y7 {
		goto h9
	}
	D = 691
	E = cX
	F = y8
	goto g
h7:
	YE = m.Env.PyObject_SetItem(m, c, y6, cX)
	a = m.M
	y7 = YE
	goto h8
h9:
	y9 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < y9 {
		goto dU
	}
	za = y9 + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = za
	if za != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
dU:
	bH = m.Env.PyDict_New(m)
	a = m.M
	if bH == 0 {
		ci = 701
		goto u
	}
	zb = 0
	zc = m.G1
	YF = *(*int32)(unsafe.Add(a, uint32(zc)+uint32(_consts[134])))
	YG = *(*int32)(unsafe.Add(a, uint32(zc)+uint32(_consts[287])))
	YH = m.Env.PyDict_SetItem(m, bH, YF, YG)
	a = m.M
	if !(zb <= YH) {
		bm = zb
		bn = 701
		bo = bH
		goto p
	}
	zd = 0
	fS = m.G1
	YI = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[288])))
	YJ = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[137])))
	YK = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[1])))
	YL = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[289])))
	b6 = Fn256(m, fS+676448, 2, YI, zd, YJ, YK, YL)
	a = m.M
	if b6 == 0 {
		bQ = 701
		bR = bH
		bS = zd
		goto x
	}
	YM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b6)+76)) = bH
	fT = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fT {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = fT + 1
	if fT == 1073741823 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = fT
	if fT != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
aJ:
	cY = Fn263(m, b6)
	a = m.M
	if cY == 0 {
		gu = b6
		gv = 701
		goto V
	}
	ze = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ze {
		goto dV
	}
	zf = ze + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = zf
	if zf != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
dV:
	YN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	YO = m.G11
	YP = m.G1
	zg = *(*int32)(unsafe.Add(a, uint32(YP)+uint32(_consts[290])))
	if YN != YO {
		goto ia
	}
	YQ = m.Env.PyDict_SetItem(m, c, zg, cY)
	a = m.M
	zh = YQ
ib:
	zi = 0
	if zi <= zh {
		goto ic
	}
	D = 701
	E = cY
	F = zi
	goto g
ia:
	YR = m.Env.PyObject_SetItem(m, c, zg, cY)
	a = m.M
	zh = YR
	goto ib
ic:
	zj = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < zj {
		goto dW
	}
	zk = zj + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = zk
	if zk != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
dW:
	a0 = m.Env.PyDict_New(m)
	a = m.M
	if a0 == 0 {
		ci = 705
		goto u
	}
	zl = 0
	zm = m.G1
	YS = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[238])))
	YT = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[239])))
	YU = m.Env.PyDict_SetItem(m, a0, YS, YT)
	a = m.M
	if YU < zl {
		kS = zl
		goto aK
	}
	zn = 0
	zo = m.G1
	YV = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[291])))
	YW = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[34])))
	YX = m.Env.PyDict_SetItem(m, a0, YV, YW)
	a = m.M
	if YX < zn {
		kS = zn
		goto aK
	}
	zp = 0
	zq = m.G1
	YY = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[134])))
	YZ = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[240])))
	Y0 = m.Env.PyDict_SetItem(m, a0, YY, YZ)
	a = m.M
	if Y0 < zp {
		kS = zp
		goto aK
	}
	zr = 0
	fU = m.G1
	Y1 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[292])))
	Y2 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[137])))
	Y3 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[1])))
	Y4 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[293])))
	b7 = Fn256(m, fU+676464, 2, Y1, zr, Y2, Y3, Y4)
	a = m.M
	if b7 != 0 {
		goto id
	}
	bQ = 705
	bR = a0
	bS = zr
	goto x
aK:
	bm = kS
	bn = 705
	bo = a0
	goto p
id:
	Y5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b7)+76)) = a0
	fV = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fV {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = fV + 1
	if fV == 1073741823 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = fV
	if fV != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aL:
	cZ = Fn263(m, b7)
	a = m.M
	if cZ == 0 {
		gu = b7
		gv = 705
		goto V
	}
	zs = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < zs {
		goto dX
	}
	zt = zs + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = zt
	if zt != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
dX:
	Y6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y7 = m.G11
	Y8 = m.G1
	zu = *(*int32)(unsafe.Add(a, uint32(Y8)+uint32(_consts[294])))
	if Y6 != Y7 {
		goto ie
	}
	Y9 = m.Env.PyDict_SetItem(m, c, zu, cZ)
	a = m.M
	zv = Y9
ig:
	zw = 0
	if zw <= zv {
		goto ih
	}
	D = 705
	E = cZ
	F = zw
	goto g
ie:
	Za = m.Env.PyObject_SetItem(m, c, zu, cZ)
	a = m.M
	zv = Za
	goto ig
ih:
	zx = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < zx {
		goto dY
	}
	zy = zx + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = zy
	if zy != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
dY:
	a1 = m.Env.PyDict_New(m)
	a = m.M
	if a1 != 0 {
		goto ii
	}
	Bw = 744
ij:
	Bx = 0
	as = Bw
	at = c
	au = g
	av = Bx
	aw = i
	ax = h
	ay = Bx
	goto j
aM:
	bm = kR
	bn = 744
	bo = a1
	goto p
dZ:
	iu = 0
	j = iu
	k = b
	l = 750
	n = c
	o = g
	p = ew
	q = i
	r = iu
	s = iu
	t = h
	u = Dm
	v = iu
	goto b
n:
	Dm = ae
	goto dZ
aN:
	gr = 0
	j = gr
	k = b
	l = 824
	n = c
	o = g
	p = bI
	q = i
	r = gr
	s = gr
	t = h
	u = gr
	v = gr
	goto b
E:
	lx = eI
	ly = b
	lz = eJ
	lA = c
	lB = g
	lC = eK
	lD = i
	lE = eL
	lF = eM
	lG = h
	lH = 0
	lI = eN
	goto e6
Y:
	kQ = 0
	eI = kQ
	eJ = ir
	eK = is
	eL = kQ
	eM = kQ
	eN = it
	goto E
F:
	iq = 0
	eI = iq
	eJ = eG
	eK = iq
	eL = iq
	eM = iq
	eN = eH
	goto E
aO:
	kP = 0
	eI = kP
	eJ = 832
	eK = bJ
	eL = kP
	eM = kP
	eN = kO
	goto E
d0:
	kN = 0
	eI = kN
	eJ = 839
	eK = cb
	eL = kN
	eM = kN
	eN = Dl
	goto E
C:
	bQ = 845
	bR = U
	bS = c6
	goto x
G:
	kM = 0
	eI = kM
	eJ = 901
	eK = aK
	eL = kM
	eM = kM
	eN = eF
	goto E
d1:
	bQ = 928
	bR = bj
	bS = Dk
	goto x
d2:
	kL = 0
	eI = kL
	eJ = 934
	eK = cc
	eL = kL
	eM = kL
	eN = Dj
	goto E
ik:
	ack = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c5)
	a = m.M
	By = 0
	Bz = m.G1
	acl = *(*int32)(unsafe.Add(a, uint32(Bz)+uint32(_consts[1])))
	acm = *(*int32)(unsafe.Add(a, uint32(Bz)+uint32(_consts[129])))
	acn = m.Env.PyDict_SetItem(m, acl, acm, c5)
	a = m.M
	if By <= acn {
		goto il
	}
	D = 333
	E = c5
	F = By
	goto g
ii:
	zz = 0
	zA = m.G1
	Zb = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[238])))
	Zc = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[239])))
	Zd = m.Env.PyDict_SetItem(m, a1, Zb, Zc)
	a = m.M
	if Zd < zz {
		kR = zz
		goto aM
	}
	zB = 0
	zC = m.G1
	Ze = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[234])))
	Zf = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[34])))
	Zg = m.Env.PyDict_SetItem(m, a1, Ze, Zf)
	a = m.M
	if Zg < zB {
		kR = zB
		goto aM
	}
	zD = 0
	zE = m.G1
	Zh = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[134])))
	Zi = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[103])))
	Zj = m.Env.PyDict_SetItem(m, a1, Zh, Zi)
	a = m.M
	if Zj < zD {
		kR = zD
		goto aM
	}
	zF = 0
	fW = m.G1
	Zk = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[295])))
	Zl = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[137])))
	Zm = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[1])))
	Zn = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[296])))
	b8 = Fn256(m, fW+676480, 2, Zk, zF, Zl, Zm, Zn)
	a = m.M
	if b8 == 0 {
		bQ = 744
		bR = a1
		bS = zF
		goto x
	}
	Zo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b8)+76)) = a1
	fX = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fX {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = fX + 1
	if fX == 1073741823 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = fX
	if fX != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aP:
	c0 = Fn263(m, b8)
	a = m.M
	if c0 == 0 {
		zG = 0
		gB = b8
		gC = 744
		gD = c
		gE = g
		gF = zG
		gG = i
		gH = h
		gI = zG
		goto I
	}
	zH = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < zH {
		goto d3
	}
	zI = zH + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = zI
	if zI != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
d3:
	Zp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Zq = m.G11
	Zr = m.G1
	zJ = *(*int32)(unsafe.Add(a, uint32(Zr)+uint32(_consts[297])))
	if Zp != Zq {
		goto im
	}
	Zs = m.Env.PyDict_SetItem(m, c, zJ, c0)
	a = m.M
	zK = Zs
in:
	zL = 0
	if zL <= zK {
		goto io
	}
	D = 744
	E = c0
	F = zL
	goto g
im:
	Zt = m.Env.PyObject_SetItem(m, c, zJ, c0)
	a = m.M
	zK = Zt
	goto in
io:
	zM = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < zM {
		goto d4
	}
	zN = zM + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = zN
	if zN != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
d4:
	Zu = m.G1
	Zv = *(*int32)(unsafe.Add(a, uint32(Zu)+uint32(_consts[45])))
	ew = Fn254(m, Zv)
	a = m.M
	if ew == 0 {
		ex = 0
		j = ex
		k = b
		l = 751
		n = c
		o = g
		p = ex
		q = i
		r = ex
		s = ex
		t = h
		u = ex
		v = ex
		goto b
	}
	ae = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if ae == 0 {
		Dm = 0
		goto dZ
	}
	zO = m.G1
	Zw = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[298])))
	Zx = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[34])))
	Zy = m.Env.PyDict_SetItem(m, ae, Zw, Zx)
	a = m.M
	if Zy < 0 {
		goto n
	}
	zP = m.G1
	Zz = *(*int32)(unsafe.Add(a, uint32(zP)+uint32(_consts[299])))
	ZA = *(*int32)(unsafe.Add(a, uint32(zP)+uint32(_consts[140])))
	ZB = m.Env.PyDict_SetItem(m, ae, Zz, ZA)
	a = m.M
	if ZB < 0 {
		goto n
	}
	zQ = m.G1
	ZC = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[215])))
	ZD = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[140])))
	ZE = m.Env.PyDict_SetItem(m, ae, ZC, ZD)
	a = m.M
	if ZE < 0 {
		goto n
	}
	zR = m.G1
	ZF = *(*int32)(unsafe.Add(a, uint32(zR)+uint32(_consts[213])))
	ZG = *(*int32)(unsafe.Add(a, uint32(zR)+uint32(_consts[220])))
	ZH = m.Env.PyDict_SetItem(m, ae, ZF, ZG)
	a = m.M
	if ZH < 0 {
		goto n
	}
	zS = m.G1
	ZI = *(*int32)(unsafe.Add(a, uint32(zS)+uint32(_consts[214])))
	ZJ = *(*int32)(unsafe.Add(a, uint32(zS)+uint32(_consts[220])))
	ZK = m.Env.PyDict_SetItem(m, ae, ZI, ZJ)
	a = m.M
	if ZK < 0 {
		goto n
	}
	zT = m.G1
	ZL = *(*int32)(unsafe.Add(a, uint32(zT)+uint32(_consts[217])))
	ZM = *(*int32)(unsafe.Add(a, uint32(zT)+uint32(_consts[140])))
	ZN = m.Env.PyDict_SetItem(m, ae, ZL, ZM)
	a = m.M
	if ZN < 0 {
		goto n
	}
	zU = m.G1
	ZO = *(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[218])))
	ZP = *(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[140])))
	ZQ = m.Env.PyDict_SetItem(m, ae, ZO, ZP)
	a = m.M
	if ZQ < 0 {
		goto n
	}
	zV = m.G1
	ZR = *(*int32)(unsafe.Add(a, uint32(zV)+uint32(_consts[219])))
	ZS = *(*int32)(unsafe.Add(a, uint32(zV)+uint32(_consts[140])))
	ZT = m.Env.PyDict_SetItem(m, ae, ZR, ZS)
	a = m.M
	if ZT < 0 {
		goto n
	}
	zW = m.G1
	ZU = *(*int32)(unsafe.Add(a, uint32(zW)+uint32(_consts[134])))
	ZV = *(*int32)(unsafe.Add(a, uint32(zW)+uint32(_consts[34])))
	ZW = m.Env.PyDict_SetItem(m, ae, ZU, ZV)
	a = m.M
	if ZW < 0 {
		goto n
	}
	fY = m.G1
	ZX = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[300])))
	zX = 0
	ZY = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[137])))
	ZZ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[1])))
	Z0 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[301])))
	c1 = Fn256(m, fY+676496, 2, ZX, zX, ZY, ZZ, Z0)
	a = m.M
	if c1 == zX {
		goto n
	}
	Z1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c1)+76)) = ae
	fZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fZ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = fZ + 1
	if fZ == 1073741823 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = fZ
	if fZ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aQ:
	zY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zY
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c1
	ey = Fn255(m, ew, b+52, -2147483647, zY)
	a = m.M
	zZ = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < zZ {
		goto d5
	}
	z0 = zZ + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = z0
	if z0 != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
d5:
	z1 = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < z1 {
		goto d6
	}
	z2 = z1 + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = z2
	if z2 != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
d6:
	if ey == 0 {
		ez = 0
		j = ez
		k = b
		l = 751
		n = c
		o = g
		p = ez
		q = i
		r = ez
		s = ez
		t = h
		u = ez
		v = ez
		goto b
	}
	c2 = Fn263(m, ey)
	a = m.M
	if c2 == 0 {
		D = 750
		E = ey
		F = 0
		goto g
	}
	z3 = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < z3 {
		goto d7
	}
	z4 = z3 + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = z4
	if z4 != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
d7:
	Z2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z3 = m.G11
	Z4 = m.G1
	z5 = *(*int32)(unsafe.Add(a, uint32(Z4)+uint32(_consts[302])))
	if Z2 != Z3 {
		goto ip
	}
	Z5 = m.Env.PyDict_SetItem(m, c, z5, c2)
	a = m.M
	z6 = Z5
iq:
	z7 = 0
	if z7 <= z6 {
		goto ir
	}
	gB = z7
	gC = 750
	gD = c
	gE = g
	gF = c2
	gG = i
	gH = h
	gI = 0
	goto I
ip:
	Z6 = m.Env.PyObject_SetItem(m, c, z5, c2)
	a = m.M
	z6 = Z6
	goto iq
ir:
	z8 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < z8 {
		goto d8
	}
	z9 = z8 + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = z9
	if z9 != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
d8:
	bI = m.Env.PyDict_New(m)
	a = m.M
	if bI == 0 {
		eA = 0
		j = eA
		k = b
		l = 824
		n = c
		o = g
		p = eA
		q = i
		r = eA
		s = eA
		t = h
		u = eA
		v = eA
		goto b
	}
	Aa = m.G1
	Z7 = *(*int32)(unsafe.Add(a, uint32(Aa)+uint32(_consts[303])))
	Z8 = *(*int32)(unsafe.Add(a, uint32(Aa)+uint32(_consts[34])))
	Z9 = m.Env.PyDict_SetItem(m, bI, Z7, Z8)
	a = m.M
	if Z9 < 0 {
		goto aN
	}
	Ab = m.G1
	aaa = *(*int32)(unsafe.Add(a, uint32(Ab)+uint32(_consts[134])))
	aab = *(*int32)(unsafe.Add(a, uint32(Ab)+uint32(_consts[135])))
	aac = m.Env.PyDict_SetItem(m, bI, aaa, aab)
	a = m.M
	if aac < 0 {
		goto aN
	}
	f0 = m.G1
	aad = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[304])))
	Ac = 0
	aae = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[137])))
	aaf = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[1])))
	aag = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[305])))
	b9 = Fn256(m, f0+676512, 2, aad, Ac, aae, aaf, aag)
	a = m.M
	if b9 == Ac {
		goto aN
	}
	aah = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b9)+76)) = bI
	f1 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < f1 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = f1 + 1
	if f1 == 1073741823 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = f1
	if f1 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aR:
	c3 = Fn263(m, b9)
	a = m.M
	if c3 == 0 {
		D = 824
		E = b9
		F = 0
		goto g
	}
	Ad = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < Ad {
		goto d9
	}
	Ae = Ad + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = Ae
	if Ae != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
d9:
	aai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aaj = m.G11
	aak = m.G1
	Af = *(*int32)(unsafe.Add(a, uint32(aak)+uint32(_consts[306])))
	if aai != aaj {
		goto is
	}
	aal = m.Env.PyDict_SetItem(m, c, Af, c3)
	a = m.M
	Ag = aal
it:
	Ah = 0
	if Ah <= Ag {
		goto iu
	}
	ir = 824
	is = c3
	it = Ah
	goto Y
is:
	aam = m.Env.PyObject_SetItem(m, c, Af, c3)
	a = m.M
	Ag = aam
	goto it
iu:
	Ai = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < Ai {
		goto ea
	}
	Aj = Ai + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = Aj
	if Aj != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
ea:
	bJ = m.Env.PyDict_New(m)
	a = m.M
	if bJ == 0 {
		eG = 832
		eH = 0
		goto F
	}
	Ak = 0
	Al = m.G1
	aan = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[303])))
	aao = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[34])))
	aap = m.Env.PyDict_SetItem(m, bJ, aan, aao)
	a = m.M
	if aap < Ak {
		kO = Ak
		goto aO
	}
	Am = 0
	An = m.G1
	aaq = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[134])))
	aar = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[135])))
	aas = m.Env.PyDict_SetItem(m, bJ, aaq, aar)
	a = m.M
	if aas < Am {
		kO = Am
		goto aO
	}
	kD = 0
	f2 = m.G1
	aat = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[307])))
	aau = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[137])))
	aav = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[1])))
	aaw = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[308])))
	ca = Fn256(m, f2+676528, 2, aat, kD, aau, aav, aaw)
	a = m.M
	if ca == kD {
		kO = kD
		goto aO
	}
	aax = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ca)+76)) = bJ
	f3 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < f3 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = f3 + 1
	if f3 == 1073741823 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = f3
	if f3 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aS:
	c4 = Fn263(m, ca)
	a = m.M
	if c4 == 0 {
		D = 832
		E = ca
		F = 0
		goto g
	}
	Ao = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < Ao {
		goto eb
	}
	Ap = Ao + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = Ap
	if Ap != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
eb:
	aay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aaz = m.G11
	aaA = m.G1
	Aq = *(*int32)(unsafe.Add(a, uint32(aaA)+uint32(_consts[309])))
	if aay != aaz {
		goto iv
	}
	aaB = m.Env.PyDict_SetItem(m, c, Aq, c4)
	a = m.M
	Ar = aaB
iw:
	As = 0
	if As <= Ar {
		goto ix
	}
	ir = 832
	is = c4
	it = As
	goto Y
iv:
	aaC = m.Env.PyObject_SetItem(m, c, Aq, c4)
	a = m.M
	Ar = aaC
	goto iw
ix:
	At = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < At {
		goto ec
	}
	Au = At + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = Au
	if Au != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
ec:
	cb = m.Env.PyDict_New(m)
	a = m.M
	if cb == 0 {
		eG = 839
		eH = 0
		goto F
	}
	Av = 0
	Aw = m.G1
	aaD = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[134])))
	aaE = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[310])))
	aaF = m.Env.PyDict_SetItem(m, cb, aaD, aaE)
	a = m.M
	if aaF < Av {
		Dl = Av
		goto d0
	}
	id = 0
	f4 = m.G1
	aaG = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[311])))
	aaH = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[137])))
	aaI = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[1])))
	aaJ = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[312])))
	bK = Fn256(m, f4+676544, id, aaG, id, aaH, aaI, aaJ)
	a = m.M
	if bK == id {
		Dl = id
		goto d0
	}
	aaK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+76)) = cb
	f5 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < f5 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = f5 + 1
	if f5 == 1073741823 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = f5
	if f5 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
aT:
	aaL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aaM = m.G11
	aaN = m.G1
	Ax = *(*int32)(unsafe.Add(a, uint32(aaN)+uint32(_consts[313])))
	if aaL != aaM {
		goto iy
	}
	aaO = m.Env.PyDict_SetItem(m, c, Ax, bK)
	a = m.M
	Ay = aaO
iz:
	Az = 0
	if Az <= Ay {
		goto iA
	}
	D = 839
	E = bK
	F = Az
	goto g
iy:
	aaP = m.Env.PyObject_SetItem(m, c, Ax, bK)
	a = m.M
	Ay = aaP
	goto iz
iA:
	AA = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < AA {
		goto ed
	}
	AB = AA + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = AB
	if AB != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ed:
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		eG = 845
		eH = 0
		goto F
	}
	AC = 0
	AD = m.G1
	aaQ = *(*int32)(unsafe.Add(a, uint32(AD)+uint32(_consts[299])))
	aaR = *(*int32)(unsafe.Add(a, uint32(AD)+uint32(_consts[140])))
	aaS = m.Env.PyDict_SetItem(m, U, aaQ, aaR)
	a = m.M
	if !(AC <= aaS) {
		bm = AC
		bn = 845
		bo = U
		goto p
	}
	AE = 0
	AF = m.G1
	aaT = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[215])))
	aaU = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[140])))
	aaV = m.Env.PyDict_SetItem(m, U, aaT, aaU)
	a = m.M
	if aaV < AE {
		c6 = AE
		goto C
	}
	AG = 0
	AH = m.G1
	aaW = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[213])))
	aaX = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[220])))
	aaY = m.Env.PyDict_SetItem(m, U, aaW, aaX)
	a = m.M
	if aaY < AG {
		c6 = AG
		goto C
	}
	AI = 0
	AJ = m.G1
	aaZ = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[214])))
	aa0 = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[220])))
	aa1 = m.Env.PyDict_SetItem(m, U, aaZ, aa0)
	a = m.M
	if aa1 < AI {
		c6 = AI
		goto C
	}
	AK = 0
	AL = m.G1
	aa2 = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[217])))
	aa3 = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[140])))
	aa4 = m.Env.PyDict_SetItem(m, U, aa2, aa3)
	a = m.M
	if aa4 < AK {
		c6 = AK
		goto C
	}
	AM = 0
	AN = m.G1
	aa5 = *(*int32)(unsafe.Add(a, uint32(AN)+uint32(_consts[218])))
	aa6 = *(*int32)(unsafe.Add(a, uint32(AN)+uint32(_consts[140])))
	aa7 = m.Env.PyDict_SetItem(m, U, aa5, aa6)
	a = m.M
	if aa7 < AM {
		c6 = AM
		goto C
	}
	AO = 0
	AP = m.G1
	aa8 = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[219])))
	aa9 = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[140])))
	aba = m.Env.PyDict_SetItem(m, U, aa8, aa9)
	a = m.M
	if aba < AO {
		c6 = AO
		goto C
	}
	AQ = 0
	AR = m.G1
	abb = *(*int32)(unsafe.Add(a, uint32(AR)+uint32(_consts[134])))
	abc = *(*int32)(unsafe.Add(a, uint32(AR)+uint32(_consts[310])))
	abd = m.Env.PyDict_SetItem(m, U, abb, abc)
	a = m.M
	if abd < AQ {
		c6 = AQ
		goto C
	}
	f6 = m.G1
	AS = 0
	abe = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[314])))
	abf = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[137])))
	abg = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[1])))
	abh = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[315])))
	bh = Fn256(m, f6+676560, AS, abe, AS, abf, abg, abh)
	a = m.M
	if bh == 0 {
		iE = 845
		iF = U
		goto at
	}
	abi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bh)
	a = m.M
	abj = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(abj)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(bh)+64)) = kE
	AT = *(*int32)(unsafe.Add(a, uint32(kE)))
	if 1073741823 < AT {
		goto iB
	}
	*(*int32)(unsafe.Add(a, uint32(kE))) = AT + 1
iB:
	*(*int32)(unsafe.Add(a, uint32(bh)+76)) = U
	f7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < f7 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = f7 + 1
	if f7 == 1073741823 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = f7
	if f7 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aU:
	abk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	abl = m.G11
	abm = m.G1
	AU = *(*int32)(unsafe.Add(a, uint32(abm)+uint32(_consts[317])))
	if abk != abl {
		goto iC
	}
	abn = m.Env.PyDict_SetItem(m, c, AU, bh)
	a = m.M
	AV = abn
iD:
	AW = 0
	if AW <= AV {
		goto iE
	}
	ir = 845
	is = bh
	it = AW
	goto Y
iC:
	abo = m.Env.PyObject_SetItem(m, c, AU, bh)
	a = m.M
	AV = abo
	goto iD
iE:
	AX = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < AX {
		goto ee
	}
	AY = AX + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = AY
	if AY != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ee:
	aK = m.Env.PyDict_New(m)
	a = m.M
	if aK == 0 {
		eG = 901
		eH = 0
		goto F
	}
	AZ = 0
	A0 = m.G1
	abp = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[213])))
	abq = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[318])))
	abr = m.Env.PyDict_SetItem(m, aK, abp, abq)
	a = m.M
	if abr < AZ {
		eF = AZ
		goto G
	}
	A1 = 0
	A2 = m.G1
	abs = *(*int32)(unsafe.Add(a, uint32(A2)+uint32(_consts[214])))
	abt = *(*int32)(unsafe.Add(a, uint32(A2)+uint32(_consts[318])))
	abu = m.Env.PyDict_SetItem(m, aK, abs, abt)
	a = m.M
	if abu < A1 {
		eF = A1
		goto G
	}
	A3 = 0
	A4 = m.G1
	abv = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[217])))
	abw = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[140])))
	abx = m.Env.PyDict_SetItem(m, aK, abv, abw)
	a = m.M
	if abx < A3 {
		eF = A3
		goto G
	}
	A5 = 0
	A6 = m.G1
	aby = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[275])))
	abz = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[276])))
	abA = m.Env.PyDict_SetItem(m, aK, aby, abz)
	a = m.M
	if abA < A5 {
		eF = A5
		goto G
	}
	A7 = 0
	A8 = m.G1
	abB = *(*int32)(unsafe.Add(a, uint32(A8)+uint32(_consts[134])))
	abC = *(*int32)(unsafe.Add(a, uint32(A8)+uint32(_consts[319])))
	abD = m.Env.PyDict_SetItem(m, aK, abB, abC)
	a = m.M
	if abD < A7 {
		eF = A7
		goto G
	}
	ie = 0
	f8 = m.G1
	abE = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[320])))
	abF = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[137])))
	abG = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[1])))
	abH = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[321])))
	bi = Fn256(m, f8+676576, ie, abE, ie, abF, abG, abH)
	a = m.M
	if bi == ie {
		eF = ie
		goto G
	}
	abI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	abJ = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(abJ)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(bi)+64)) = kF
	A9 = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < A9 {
		goto iF
	}
	*(*int32)(unsafe.Add(a, uint32(kF))) = A9 + 1
iF:
	*(*int32)(unsafe.Add(a, uint32(bi)+76)) = aK
	f9 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < f9 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = f9 + 1
	if f9 == 1073741823 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = f9
	if f9 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aV:
	abK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	abL = m.G11
	abM = m.G1
	Ba = *(*int32)(unsafe.Add(a, uint32(abM)+uint32(_consts[322])))
	if abK != abL {
		goto iG
	}
	abN = m.Env.PyDict_SetItem(m, c, Ba, bi)
	a = m.M
	Bb = abN
iH:
	Bc = 0
	if Bc <= Bb {
		goto iI
	}
	D = 901
	E = bi
	F = Bc
	goto g
iG:
	abO = m.Env.PyObject_SetItem(m, c, Ba, bi)
	a = m.M
	Bb = abO
	goto iH
iI:
	Bd = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < Bd {
		goto ef
	}
	Be = Bd + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = Be
	if Be != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ef:
	bj = m.Env.PyDict_New(m)
	a = m.M
	if bj == 0 {
		eG = 928
		eH = 0
		goto F
	}
	Bf = 0
	Bg = m.G1
	abP = *(*int32)(unsafe.Add(a, uint32(Bg)+uint32(_consts[323])))
	abQ = *(*int32)(unsafe.Add(a, uint32(Bg)+uint32(_consts[34])))
	abR = m.Env.PyDict_SetItem(m, bj, abP, abQ)
	a = m.M
	if abR < Bf {
		Dk = Bf
		goto d1
	}
	Bh = 0
	Bi = m.G1
	abS = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[134])))
	abT = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[140])))
	abU = m.Env.PyDict_SetItem(m, bj, abS, abT)
	a = m.M
	if abU < Bh {
		Dk = Bh
		goto d1
	}
	ga = m.G1
	Bj = 0
	abV = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[324])))
	abW = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[137])))
	abX = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[1])))
	abY = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[325])))
	bL = Fn256(m, ga+676592, Bj, abV, Bj, abW, abX, abY)
	a = m.M
	if bL == 0 {
		iE = 928
		iF = bj
		goto at
	}
	abZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+76)) = bj
	gb = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gb {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = gb + 1
	if gb == 1073741823 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = gb
	if gb != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aW:
	ab0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab1 = m.G11
	ab2 = m.G1
	Bk = *(*int32)(unsafe.Add(a, uint32(ab2)+uint32(_consts[326])))
	if ab0 != ab1 {
		goto iJ
	}
	ab3 = m.Env.PyDict_SetItem(m, c, Bk, bL)
	a = m.M
	Bl = ab3
iK:
	Bm = 0
	if Bm <= Bl {
		goto iL
	}
	ir = 928
	is = bL
	it = Bm
	goto Y
iJ:
	ab4 = m.Env.PyObject_SetItem(m, c, Bk, bL)
	a = m.M
	Bl = ab4
	goto iK
iL:
	Bn = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < Bn {
		goto eg
	}
	Bo = Bn + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = Bo
	if Bo != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
eg:
	cc = m.Env.PyDict_New(m)
	a = m.M
	if cc == 0 {
		eG = 934
		eH = 0
		goto F
	}
	Bp = 0
	Bq = m.G1
	ab5 = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[134])))
	ab6 = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[327])))
	ab7 = m.Env.PyDict_SetItem(m, cc, ab5, ab6)
	a = m.M
	if ab7 < Bp {
		Dj = Bp
		goto d2
	}
	ig = 0
	gc = m.G1
	ab8 = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[328])))
	ab9 = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[137])))
	aca = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[1])))
	acb = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[329])))
	bM = Fn256(m, gc+676608, ig, ab8, ig, ab9, aca, acb)
	a = m.M
	if bM == ig {
		Dj = ig
		goto d2
	}
	acc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM)+76)) = cc
	gd = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < gd {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = gd + 1
	if gd == 1073741823 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = gd
	if gd != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aX:
	acd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ace = m.G11
	acf = m.G1
	Br = *(*int32)(unsafe.Add(a, uint32(acf)+uint32(_consts[330])))
	if acd != ace {
		goto iM
	}
	acg = m.Env.PyDict_SetItem(m, c, Br, bM)
	a = m.M
	Bs = acg
iN:
	Bt = 0
	if Bt <= Bs {
		goto iO
	}
	D = 934
	E = bM
	F = Bt
	goto g
iM:
	ach = m.Env.PyObject_SetItem(m, c, Br, bM)
	a = m.M
	Bs = ach
	goto iN
iO:
	Bu = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < Bu {
		goto eh
	}
	Bv = Bu + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = Bv
	if Bv != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
eh:
	aci = m.G1
	acj = *(*int32)(unsafe.Add(a, uint32(aci)+uint32(_consts[129])))
	c5 = Fn261(m, i, acj, g, c, h, 1)
	a = m.M
	if c5 != 0 {
		goto ik
	}
	Bw = kd
	goto ij
il:
	BA = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < BA {
		goto ei
	}
	BB = BA + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = BB
	if BB != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
ei:
	BC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < BC {
		goto ej
	}
	BD = BC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = BD
	if BD != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ej:
	BE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < BE {
		goto ek
	}
	BF = BE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = BF
	if BF != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ek:
	BG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < BG {
		goto el
	}
	BH = BG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = BH
	if BH != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
el:
	BI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < BI {
		goto em
	}
	BJ = BI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = BJ
	if BJ != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
em:
	cd = 1
	BK = m.G1
	aco = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[1])))
	acp = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[150])))
	acq = m.G9
	acr = m.Env.PyDict_SetItem(m, aco, acp, acq)
	a = m.M
	if !(0 <= acr) {
		e = cd
		d = b
		f = 942
		goto a
	}
	acs = m.G1
	act = *(*int32)(unsafe.Add(a, uint32(acs)+uint32(_consts[46])))
	ce = Fn254(m, act)
	a = m.M
	if ce == 0 {
		e = cd
		d = b
		f = 945
		goto a
	}
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		ih = 0
		ji = ih
		jj = b
		jk = 945
		jl = ce
		jm = ih
		jn = ih
		jo = ih
		goto e8
	}
	BL = m.G1
	acu = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[331])))
	acv = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[230])))
	acw = m.Env.PyDict_SetItem(m, af, acu, acv)
	a = m.M
	if acw < 0 {
		goto q
	}
	BM = m.G1
	acx = *(*int32)(unsafe.Add(a, uint32(BM)+uint32(_consts[173])))
	acy = *(*int32)(unsafe.Add(a, uint32(BM)+uint32(_consts[332])))
	acz = m.Env.PyDict_SetItem(m, af, acx, acy)
	a = m.M
	if acz < 0 {
		goto q
	}
	BN = m.G1
	acA = *(*int32)(unsafe.Add(a, uint32(BN)+uint32(_consts[333])))
	acB = *(*int32)(unsafe.Add(a, uint32(BN)+uint32(_consts[135])))
	acC = m.Env.PyDict_SetItem(m, af, acA, acB)
	a = m.M
	if acC < 0 {
		goto q
	}
	BO = m.G1
	acD = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[334])))
	acE = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[230])))
	acF = m.Env.PyDict_SetItem(m, af, acD, acE)
	a = m.M
	if acF < 0 {
		goto q
	}
	BP = m.G1
	acG = *(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[167])))
	acH = *(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[335])))
	acI = m.Env.PyDict_SetItem(m, af, acG, acH)
	a = m.M
	if acI < 0 {
		goto q
	}
	BQ = m.G1
	acJ = *(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[336])))
	acK = *(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[337])))
	acL = m.Env.PyDict_SetItem(m, af, acJ, acK)
	a = m.M
	if acL < 0 {
		goto q
	}
	BR = m.G1
	acM = *(*int32)(unsafe.Add(a, uint32(BR)+uint32(_consts[338])))
	acN = *(*int32)(unsafe.Add(a, uint32(BR)+uint32(_consts[34])))
	acO = m.Env.PyDict_SetItem(m, af, acM, acN)
	a = m.M
	if acO < 0 {
		goto q
	}
	BS = m.G1
	acP = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[134])))
	acQ = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[339])))
	acR = m.Env.PyDict_SetItem(m, af, acP, acQ)
	a = m.M
	if acR < 0 {
		goto q
	}
	ge = m.G1
	kG = 0
	acS = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[340])))
	acT = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[137])))
	acU = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[1])))
	acV = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[341])))
	a2 = Fn256(m, ge+676624, kG, acS, kG, acT, acU, acV)
	a = m.M
	if a2 == kG {
		goto q
	}
	acW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	BT = 0
	acX = m.G1
	acY = *(*int32)(unsafe.Add(a, uint32(acX)+uint32(_consts[282])))
	BU = m.Env.PyObject_CallObject(m, acY, BT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+56)) = BU
	if BU != 0 {
		goto iP
	}
	Di = 945
iQ:
	ip = 0
	FF = ip
	FG = Di
	FH = a2
	FI = af
	FJ = ip
	FK = ce
	FL = ip
	FM = BT
	FN = ip
	goto e5
q:
	gq = 0
	i9 = gq
	ja = b
	jb = 945
	jc = af
	jd = gq
	je = ce
	jf = gq
	jg = gq
	jh = gq
	goto e7
iP:
	acZ = m.G1
	ac0 = *(*int32)(unsafe.Add(a, uint32(acZ)+uint32(_consts[14])))
	BV = Fn254(m, ac0)
	a = m.M
	if BV == 0 {
		Di = 951
		goto iQ
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+76)) = af
	ac1 = *(*int32)(unsafe.Add(a, uint32(a2)+56))
	*(*int32)(unsafe.Add(a, uint32(ac1)+8)) = BV
	ac2 = m.G2
	*(*int32)(unsafe.Add(a, uint32(a2)+72)) = ac2 + 2
	gf = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gf {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = gf + 1
	if gf == 1073741823 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = gf
	if gf != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aY:
	BW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = BW
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a2
	eB = Fn255(m, ce, b+52, -2147483647, BW)
	a = m.M
	BX = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < BX {
		goto en
	}
	BY = BX + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = BY
	if BY != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
en:
	BZ = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < BZ {
		goto eo
	}
	B0 = BZ + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = B0
	if B0 != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
eo:
	if eB == 0 {
		e = cd
		d = b
		f = 945
		goto a
	}
	B1 = 0
	B2 = m.G1
	ac3 = *(*int32)(unsafe.Add(a, uint32(B2)+uint32(_consts[1])))
	ac4 = *(*int32)(unsafe.Add(a, uint32(B2)+uint32(_consts[340])))
	ac5 = m.Env.PyDict_SetItem(m, ac3, ac4, eB)
	a = m.M
	if B1 <= ac5 {
		goto iR
	}
	im = 945
	in = eB
	io = B1
aZ:
	Dh = 0
	E4 = im
	E5 = Dh
	E6 = in
	E7 = io
	E8 = Dh
	goto ci
iR:
	B3 = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < B3 {
		goto ep
	}
	B4 = B3 + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = B4
	if B4 != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
ep:
	ac6 = m.G1
	ac7 = *(*int32)(unsafe.Add(a, uint32(ac6)+uint32(_consts[46])))
	bN = Fn254(m, ac7)
	a = m.M
	if bN == 0 {
		e = cd
		d = b
		f = 959
		goto a
	}
	kH = 959
	V = m.Env.PyDict_New(m)
	a = m.M
	if V == 0 {
		iU = kH
		iV = bN
		iW = 0
		goto R
	}
	B5 = 0
	B6 = m.G1
	ac8 = *(*int32)(unsafe.Add(a, uint32(B6)+uint32(_consts[331])))
	ac9 = *(*int32)(unsafe.Add(a, uint32(B6)+uint32(_consts[230])))
	ada = m.Env.PyDict_SetItem(m, V, ac8, ac9)
	a = m.M
	if ada < B5 {
		bP = B5
		goto r
	}
	B7 = 0
	B8 = m.G1
	adb = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[173])))
	adc = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[332])))
	add = m.Env.PyDict_SetItem(m, V, adb, adc)
	a = m.M
	if add < B7 {
		bP = B7
		goto r
	}
	B9 = 0
	Ca = m.G1
	ade = *(*int32)(unsafe.Add(a, uint32(Ca)+uint32(_consts[333])))
	adf = *(*int32)(unsafe.Add(a, uint32(Ca)+uint32(_consts[342])))
	adg = m.Env.PyDict_SetItem(m, V, ade, adf)
	a = m.M
	if adg < B9 {
		bP = B9
		goto r
	}
	Cb = 0
	Cc = m.G1
	adh = *(*int32)(unsafe.Add(a, uint32(Cc)+uint32(_consts[334])))
	adi = *(*int32)(unsafe.Add(a, uint32(Cc)+uint32(_consts[230])))
	adj = m.Env.PyDict_SetItem(m, V, adh, adi)
	a = m.M
	if adj < Cb {
		bP = Cb
		goto r
	}
	Cd = 0
	Ce = m.G1
	adk = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[167])))
	adl = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[335])))
	adm = m.Env.PyDict_SetItem(m, V, adk, adl)
	a = m.M
	if adm < Cd {
		bP = Cd
		goto r
	}
	Cf = 0
	Cg = m.G1
	adn = *(*int32)(unsafe.Add(a, uint32(Cg)+uint32(_consts[336])))
	ado = *(*int32)(unsafe.Add(a, uint32(Cg)+uint32(_consts[337])))
	adp = m.Env.PyDict_SetItem(m, V, adn, ado)
	a = m.M
	if adp < Cf {
		bP = Cf
		goto r
	}
	Ch = 0
	Ci = m.G1
	adq = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[338])))
	adr = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[34])))
	ads = m.Env.PyDict_SetItem(m, V, adq, adr)
	a = m.M
	if ads < Ch {
		bP = Ch
		goto r
	}
	Cj = 0
	Ck = m.G1
	adt = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[134])))
	adu = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[239])))
	adv = m.Env.PyDict_SetItem(m, V, adt, adu)
	a = m.M
	if adv < Cj {
		bP = Cj
		goto r
	}
	ii = 0
	gg = m.G1
	adw = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[340])))
	adx = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[137])))
	ady = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[1])))
	adz = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[343])))
	aL = Fn256(m, gg+676640, ii, adw, ii, adx, ady, adz)
	a = m.M
	if aL == ii {
		bP = ii
		goto r
	}
	adA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	kI = 0
	adB = m.G1
	adC = *(*int32)(unsafe.Add(a, uint32(adB)+uint32(_consts[282])))
	Cl = m.Env.PyObject_CallObject(m, adC, kI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+56)) = Cl
	if Cl != 0 {
		goto iS
	}
	gh = 0
	iX = gh
	iY = kH
	iZ = bN
	i0 = aL
	i1 = gh
	i2 = gh
	i3 = gh
	i4 = kI
	i5 = gh
	i6 = V
	goto Z
r:
	il = 0
	Fa = il
	Fb = kH
	Fc = bN
	Fd = bP
	Fe = il
	Ff = il
	Fg = il
	Fh = V
	goto ch
iS:
	adD = m.G1
	adE = *(*int32)(unsafe.Add(a, uint32(adD)+uint32(_consts[14])))
	Cm = Fn254(m, adE)
	a = m.M
	if Cm == 0 {
		gi = 0
		iX = gi
		iY = 965
		iZ = bN
		i0 = aL
		i1 = gi
		i2 = gi
		i3 = gi
		i4 = kI
		i5 = gi
		i6 = V
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+76)) = V
	adF = *(*int32)(unsafe.Add(a, uint32(aL)+56))
	*(*int32)(unsafe.Add(a, uint32(adF)+8)) = Cm
	adG = m.G2
	*(*int32)(unsafe.Add(a, uint32(aL)+72)) = adG + 3
	gj = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gj {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = gj + 1
	if gj == 1073741823 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = gj
	if gj != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a0:
	Cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Cn
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL
	eC = Fn255(m, bN, b+52, -2147483647, Cn)
	a = m.M
	Co = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < Co {
		goto eq
	}
	Cp = Co + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = Cp
	if Cp != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
eq:
	Cq = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < Cq {
		goto er
	}
	Cr = Cq + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = Cr
	if Cr != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
er:
	if eC == 0 {
		e = cd
		d = b
		f = 959
		goto a
	}
	Cs = 0
	Ct = m.G1
	adH = *(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[1])))
	adI = *(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[340])))
	adJ = m.Env.PyDict_SetItem(m, adH, adI, eC)
	a = m.M
	if !(Cs <= adJ) {
		im = 959
		in = eC
		io = Cs
		goto aZ
	}
	Cu = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < Cu {
		goto es
	}
	Cv = Cu + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = Cv
	if Cv != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
es:
	C = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if C == 0 {
		e = cd
		d = b
		f = 973
		goto a
	}
	Cw = 0
	Cx = m.G1
	adK = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[331])))
	adL = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[230])))
	adM = m.Env.PyDict_SetItem(m, C, adK, adL)
	a = m.M
	if adM < Cw {
		bk = Cw
		goto o
	}
	Cy = 0
	Cz = m.G1
	adN = *(*int32)(unsafe.Add(a, uint32(Cz)+uint32(_consts[173])))
	adO = *(*int32)(unsafe.Add(a, uint32(Cz)+uint32(_consts[332])))
	adP = m.Env.PyDict_SetItem(m, C, adN, adO)
	a = m.M
	if adP < Cy {
		bk = Cy
		goto o
	}
	CA = 0
	CB = m.G1
	adQ = *(*int32)(unsafe.Add(a, uint32(CB)+uint32(_consts[333])))
	adR = *(*int32)(unsafe.Add(a, uint32(CB)+uint32(_consts[344])))
	adS = m.Env.PyDict_SetItem(m, C, adQ, adR)
	a = m.M
	if adS < CA {
		bk = CA
		goto o
	}
	CC = 0
	CD = m.G1
	adT = *(*int32)(unsafe.Add(a, uint32(CD)+uint32(_consts[334])))
	adU = *(*int32)(unsafe.Add(a, uint32(CD)+uint32(_consts[230])))
	adV = m.Env.PyDict_SetItem(m, C, adT, adU)
	a = m.M
	if adV < CC {
		bk = CC
		goto o
	}
	CE = 0
	CF = m.G1
	adW = *(*int32)(unsafe.Add(a, uint32(CF)+uint32(_consts[167])))
	adX = *(*int32)(unsafe.Add(a, uint32(CF)+uint32(_consts[335])))
	adY = m.Env.PyDict_SetItem(m, C, adW, adX)
	a = m.M
	if adY < CE {
		bk = CE
		goto o
	}
	CG = 0
	CH = m.G1
	adZ = *(*int32)(unsafe.Add(a, uint32(CH)+uint32(_consts[336])))
	ad0 = *(*int32)(unsafe.Add(a, uint32(CH)+uint32(_consts[337])))
	ad1 = m.Env.PyDict_SetItem(m, C, adZ, ad0)
	a = m.M
	if ad1 < CG {
		bk = CG
		goto o
	}
	CI = 0
	CJ = m.G1
	ad2 = *(*int32)(unsafe.Add(a, uint32(CJ)+uint32(_consts[193])))
	ad3 = *(*int32)(unsafe.Add(a, uint32(CJ)+uint32(_consts[345])))
	ad4 = m.Env.PyDict_SetItem(m, C, ad2, ad3)
	a = m.M
	if ad4 < CI {
		bk = CI
		goto o
	}
	CK = 0
	CL = m.G1
	ad5 = *(*int32)(unsafe.Add(a, uint32(CL)+uint32(_consts[338])))
	ad6 = *(*int32)(unsafe.Add(a, uint32(CL)+uint32(_consts[34])))
	ad7 = m.Env.PyDict_SetItem(m, C, ad5, ad6)
	a = m.M
	if ad7 < CK {
		bk = CK
		goto o
	}
	CM = 0
	CN = m.G1
	ad8 = *(*int32)(unsafe.Add(a, uint32(CN)+uint32(_consts[134])))
	ad9 = *(*int32)(unsafe.Add(a, uint32(CN)+uint32(_consts[239])))
	aea = m.Env.PyDict_SetItem(m, C, ad8, ad9)
	a = m.M
	if aea < CM {
		bk = CM
		goto o
	}
	ij = 0
	gk = m.G1
	aeb = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[340])))
	aec = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[137])))
	aed = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[1])))
	aee = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[346])))
	aJ = Fn256(m, gk+676656, ij, aeb, ij, aec, aed, aee)
	a = m.M
	if aJ == ij {
		bk = ij
		goto o
	}
	aef = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	kJ = 0
	aeg = m.G1
	aeh = *(*int32)(unsafe.Add(a, uint32(aeg)+uint32(_consts[282])))
	CO = m.Env.PyObject_CallObject(m, aeh, kJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+56)) = CO
	CP = 973
	if CO != 0 {
		goto iT
	}
	CQ = 0
	lr = CP
	ls = aJ
	lt = C
	lu = CQ
	lv = kJ
	lw = CQ
	goto ai
o:
	cf = 0
	j = cf
	k = b
	l = 973
	n = cf
	o = C
	p = cf
	q = cf
	r = cf
	s = cf
	t = bk
	u = cf
	v = cf
	goto b
iT:
	aei = m.G1
	aej = *(*int32)(unsafe.Add(a, uint32(aei)+uint32(_consts[14])))
	CR = Fn254(m, aej)
	a = m.M
	if CR == 0 {
		G = 978
		H = aJ
		I = C
		J = kJ
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+76)) = C
	aek = *(*int32)(unsafe.Add(a, uint32(aJ)+56))
	*(*int32)(unsafe.Add(a, uint32(aek)+8)) = CR
	ael = m.G2
	*(*int32)(unsafe.Add(a, uint32(aJ)+72)) = ael + 4
	gl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gl {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = gl + 1
	if gl == 1073741823 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = gl
	if gl != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a1:
	CS = 0
	CT = m.G1
	aem = *(*int32)(unsafe.Add(a, uint32(CT)+uint32(_consts[1])))
	aen = *(*int32)(unsafe.Add(a, uint32(CT)+uint32(_consts[340])))
	aeo = m.Env.PyDict_SetItem(m, aem, aen, aJ)
	a = m.M
	if aeo < CS {
		da = CP
		db = aJ
		dc = CS
		goto z
	}
	CU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < CU {
		goto et
	}
	CV = CU + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = CV
	if CV != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
et:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	CW = 0
	aep = m.G1
	aeq = *(*int32)(unsafe.Add(a, uint32(aep)+uint32(_consts[160])))
	eD = Fn255(m, aeq, b+52, -2147483648, CW)
	a = m.M
	if eD == 0 {
		e = cd
		d = b
		f = 1050
		goto a
	}
	CX = m.G1
	aer = *(*int32)(unsafe.Add(a, uint32(CX)+uint32(_consts[1])))
	aes = *(*int32)(unsafe.Add(a, uint32(CX)+uint32(_consts[347])))
	aet = m.Env.PyDict_SetItem(m, aer, aes, eD)
	a = m.M
	if !(0 <= aet) {
		iU = 1050
		iV = eD
		iW = CW
		goto R
	}
	CY = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < CY {
		goto eu
	}
	CZ = CY + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = CZ
	if CZ != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
eu:
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai == 0 {
		e = cd
		d = b
		f = 1053
		goto a
	}
	C0 = 0
	gm = 1053
	C1 = m.G1
	aeu = *(*int32)(unsafe.Add(a, uint32(C1)+uint32(_consts[348])))
	aev = *(*int32)(unsafe.Add(a, uint32(C1)+uint32(_consts[349])))
	aew = m.Env.PyDict_SetItem(m, ai, aeu, aev)
	a = m.M
	if aew < C0 {
		da = gm
		db = ai
		dc = C0
		goto z
	}
	C2 = 0
	C3 = m.G1
	aex = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[350])))
	aey = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[222])))
	aez = m.Env.PyDict_SetItem(m, ai, aex, aey)
	a = m.M
	if aez < C2 {
		da = gm
		db = ai
		dc = C2
		goto z
	}
	C4 = 0
	C5 = m.G1
	aeA = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[238])))
	aeB = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[351])))
	aeC = m.Env.PyDict_SetItem(m, ai, aeA, aeB)
	a = m.M
	if aeC < C4 {
		da = gm
		db = ai
		dc = C4
		goto z
	}
	C6 = 0
	C7 = m.G1
	aeD = *(*int32)(unsafe.Add(a, uint32(C7)+uint32(_consts[134])))
	aeE = *(*int32)(unsafe.Add(a, uint32(C7)+uint32(_consts[352])))
	aeF = m.Env.PyDict_SetItem(m, ai, aeD, aeE)
	a = m.M
	if aeF < C6 {
		da = gm
		db = ai
		dc = C6
		goto z
	}
	ik = 0
	gn = m.G1
	aeG = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[353])))
	aeH = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[137])))
	aeI = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[1])))
	aeJ = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[354])))
	bO = Fn256(m, gn+676672, ik, aeG, ik, aeH, aeI, aeJ)
	a = m.M
	if bO == ik {
		da = gm
		db = ai
		dc = ik
		goto z
	}
	aeK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bO)
	a = m.M
	aeL = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(aeL)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(bO)+64)) = kK
	C8 = *(*int32)(unsafe.Add(a, uint32(kK)))
	if 1073741823 < C8 {
		goto iU
	}
	*(*int32)(unsafe.Add(a, uint32(kK))) = C8 + 1
iU:
	*(*int32)(unsafe.Add(a, uint32(bO)+76)) = ai
	gp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gp {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = gp + 1
	if gp == 1073741823 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = gp
	if gp != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a2:
	C9 = 0
	Da = m.G1
	aeM = *(*int32)(unsafe.Add(a, uint32(Da)+uint32(_consts[1])))
	aeN = *(*int32)(unsafe.Add(a, uint32(Da)+uint32(_consts[353])))
	aeO = m.Env.PyDict_SetItem(m, aeM, aeN, bO)
	a = m.M
	if !(C9 <= aeO) {
		im = 1053
		in = bO
		io = C9
		goto aZ
	}
	Db = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < Db {
		goto ev
	}
	Dc = Db + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = Dc
	if Dc != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
ev:
	eE = m.Env.PyDict_New(m)
	a = m.M
	if eE == 0 {
		goto c
	}
	Dd = 0
	De = m.G1
	aeP = *(*int32)(unsafe.Add(a, uint32(De)+uint32(_consts[1])))
	aeQ = *(*int32)(unsafe.Add(a, uint32(De)+uint32(_consts[355])))
	aeR = m.Env.PyDict_SetItem(m, aeP, aeQ, eE)
	a = m.M
	if !(Dd <= aeR) {
		im = 1
		in = eE
		io = Dd
		goto aZ
	}
	Df = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < Df {
		bT = b
		goto s
	}
	Dg = Df + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = Dg
	if Dg != 0 {
		bT = b
		goto s
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
	bT = b
	goto s
eA:
	aeZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aeZ != 0 {
		bT = d
		goto s
	}
	ae0 = m.G1
	ae1 = m.G3
	ae2 = *(*int32)(unsafe.Add(a, uint32(ae1)))
	m.Env.PyErr_SetString(m, ae2, ae0+41177)
	a = m.M
	bT = d
	goto s
eC:
	Gt = 0
	goto eD
}
func Fn305(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, l2)
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+11065)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G19
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+43629)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn6247(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, s2, b, s3, hA, s4, s5, s6, hB, hC, b3, aT, hD, hE, hF, hG int32
	var hH, hI, c2, s7, s8, s9, ta, c3, hJ, c4, hK, tb, c5, tc, b4, c6 int32
	var td, hL, c7, hM, hN, c8, hO, hP, c9, I, bb, hQ, hR, da, te, tf int32
	var aU, b5, az, tg, th, hS, hT, ti, hU, hV, db, bc, tj, tk, dc, dd int32
	var b6, de, b7, b8, df, dg, b9, dh, tl, tm, hW, hX, ca, tn, cb, hY int32
	var hZ, to, h0, h1, di, cc, h2, h3, h4, dj, h5, h6, h7, h8, h9, dk int32
	var tp, tq, tr, ia, ib, bd, dl, dm, ts, tt, tu, dn, ic, id, ie, tv int32
	var be, bf, ig, ih, ii, ij, ik, tw, il, tx, ty, im, tz, tA, in, bg int32
	var io, ip, iq, ir, tB, tC, do, tD, tE, tF, is, dp, it, iu, iv, iw int32
	var ix, tG, dq, tH, tI, tJ, tK, iy, dr, tL, tM, tN, tO, ds, tP, tQ int32
	var iz, iA, tR, tS, ab, dt, iB, tT, iC, tU, iD, tV, iE, tW, iF, du int32
	var tX, dv, cd, tY, tZ, ce, iG, bh, iH, t0, t1, t2, dw, iI, iJ, cf int32
	var iK, t3, ac, t4, cg, dx, t5, iL, dy, iM, t6, t7, t8, dz, iN, iO int32
	var dA, dB, iP, iQ, iR, dC, t9, ua, ub, ch, bi, iS, iT, iU, dD, iV int32
	var uc, ud, ue, dE, iW, iX, dF, uf, dG, bj, ug, uh, ui, dH, iY, iZ int32
	var dI, dJ, i0, i1, i2, i3, uj, ci, uk, cj, dK, ul, i4, dL, bk, um int32
	var un, uo, dM, i5, i6, dN, dO, i7, i8, i9, ja, up, ck, uq, cl, dP int32
	var ur, jb, dQ, bl, us, ut, uu, dR, jc, jd, dS, dT, je, jf, jg, jh int32
	var uv, cm, uw, cn, dU, ux, ji, dV, bm, uy, uz, uA, dW, jj, jk, dX int32
	var dY, jl, jm, jn, jo, uB, R, uC, co, dZ, uD, jp, d0, jq, uE, uF int32
	var uG, d1, jr, js, d2, d3, jt, ju, jv, cp, uH, uI, uJ, uK, cq, aA int32
	var d4, jw, jx, jy, d5, jz, uL, uM, uN, d6, jA, jB, d7, uO, d8, jC int32
	var uP, uQ, uR, d9, jD, jE, ea, uS, eb, bn, uT, uU, uV, ec, jF, jG int32
	var ed, ee, jH, jI, jJ, jK, uW, cr, uX, cs, ef, uY, jL, eg, bo, uZ int32
	var u0, u1, eh, jM, jN, jO, ei, jP, jQ, u2, u3, bp, u4, jR, u5, jS int32
	var u6, u7, ej, aq, jT, ek, jU, jV, el, u8, u9, va, vb, jW, em, jX int32
	var jY, ct, jZ, vc, vd, cu, ve, j0, en, j1, vf, vg, vh, eo, j2, j3 int32
	var ep, j4, j5, j6, vi, vj, cv, vk, j7, eq, j8, vl, vm, vn, er, j9 int32
	var ka, es, kb, kc, kd, et, vo, vp, ar, ke, vq, vr, vs, vt, kf, kg int32
	var vu, cw, kh, ki, kj, eu, vv, vw, ev, cx, kk, kl, km, vx, vy, vz int32
	var ew, kn, ko, ex, kp, vA, vB, cy, vC, kq, ey, kr, vD, vE, vF, ez int32
	var ks, kt, ku, eA, kv, kw, cz, vG, vH, vI, vJ, cA, eB, kx, ky, kz int32
	var eC, kA, vK, vL, vM, eD, kB, kC, eE, vN, eF, kD, vO, vP, vQ, eG int32
	var kE, kF, eH, vR, eI, kG, vS, vT, vU, eJ, kH, kI, eK, kJ, kK, bq int32
	var br, kL, cB, vV, vW, eL, kM, vX, vY, vZ, eM, kN, kO, kP, kQ, v0 int32
	var eN, v1, eO, v2, kR, eP, v3, v4, v5, eQ, kS, kT, eR, kU, kV, kW int32
	var kX, v6, eS, v7, eT, v8, kY, eU, v9, wa, wb, eV, kZ, k0, eW, k1 int32
	var k2, cC, wc, wd, we, ad, wf, k3, wg, wh, wi, wj, eX, k4, cD, wk int32
	var aV, k5, k6, wl, wm, wn, k7, k8, k9, wo, eY, eZ, wp, aB, wq, la int32
	var aW, wr, ws, wt, lb, lc, ld, le, lf, wu, e0, e1, wv, aC, ww, lg int32
	var aX, wx, wy, wz, lh, li, lj, lk, wA, e2, wB, wC, wD, wE, wF, wG int32
	var e3, wH, wI, e4, e5, aD, as, aE, wJ, wK, wL, wM, bs, wN, wO, wP int32
	var wQ, wR, cE, wS, wT, wU, wV, ll, wW, wX, wY, wZ, e6, w0, w1, w2 int32
	var w3, e7, w4, w5, w6, w7, w8, w9, xa, e8, lm, ln, e9, lo, lp, cF int32
	var lq, xb, lr, ls, ae, cG, fa, lt, lu, cH, xc, fb, lv, xd, lw, xe int32
	var k, xf, fc, lx, xg, xh, xi, cI, ly, lz, xj, xk, lA, lB, lC, xl int32
	var xm, lD, lE, xn, xo, lF, lG, lH, xp, xq, lI, lJ, xr, xs, lK, lL int32
	var lM, xt, xu, lN, lO, xv, xw, lP, lQ, lR, xx, xy, lS, lT, xz, xA int32
	var lU, lV, lW, xB, xC, lX, lY, xD, xE, xF, xG, fd, fe, xH, D, cJ int32
	var ff, xI, xJ, aF, xK, xL, aY, cK, fg, xM, xN, aG, lZ, bt, l1, l2 int32
	var l3, l4, l5, l6, l7, xO, aZ, l8, l9, ma, mb, xP, xQ, xR, mc, md int32
	var fh, me, mf, mg, mh, fi, mi, mj, fj, fk, mk, ml, mm, fl, xS, mn int32
	var xT, mo, mp, fm, mq, mr, xU, xV, xW, ms, mt, xX, xY, xZ, x0, mu int32
	var mv, x1, x2, x3, x4, mw, mx, x5, x6, x7, x8, my, mz, x9, ya, yb int32
	var yc, fn, yd, ye, yf, mA, mB, yg, yh, mC, mD, fo, mE, mF, fp, yi int32
	var yj, yk, mG, yl, ym, yn, yo, mH, mI, fq, yp, yq, mJ, mK, mL, yr int32
	var ys, mM, mN, yt, yu, fr, yv, fs, yw, aH, mO, yx, mP, yy, mQ, mR int32
	var ft, mS, mT, fu, fv, yz, yA, yB, mU, yC, yD, mV, mW, aI, fw, mX int32
	var mY, fx, yE, yF, yG, mZ, yH, yI, yJ, yK, m0, m1, cL, cM, yL, yM int32
	var a0, yN, yO, yP, aJ, m2, yQ, yR, m3, m4, m5, m6, fy, fz, yS, yT int32
	var yU, m7, yV, yW, m8, m9, fA, na, nb, fB, nc, yX, yY, yZ, y0, fC int32
	var y1, y2, y3, fD, nd, ne, fE, y4, a1, fF, nf, ng, bu, nh, a2, ni int32
	var y5, y6, y7, nj, nk, fG, nl, nm, nn, fH, no, np, nq, fI, bv, nr int32
	var ns, y8, y9, za, nt, nu, zb, zc, zd, ze, fJ, bw, zf, zg, zh, zi int32
	var fK, zj, zk, fL, nv, fM, nw, nx, a3, ny, zl, zm, zn, zo, fN, nz int32
	var nA, fO, zp, zq, cN, a4, fP, nB, zr, nC, y, fQ, fR, nD, nE, fS int32
	var fT, nF, nG, zs, fU, fV, nH, zt, zu, zv, cO, nI, nJ, fW, fX, S int32
	var bx, nK, nL, zw, zx, zy, nM, nN, zz, zA, zB, zC, fY, by, zD, zE int32
	var zF, zG, af, zH, fZ, nO, f0, nP, nQ, f1, zI, zJ, zK, nR, zL, zM int32
	var nS, nT, nU, nV, zN, nW, zO, zP, zQ, aK, zR, nX, nY, zS, zT, zU int32
	var nZ, n0, f2, n1, n2, f3, n3, n4, n5, n6, f4, f5, zV, n7, zW, d int32
	var f6, f7, n8, n9, zX, zY, zZ, oa, ob, z0, z1, z2, z3, f8, oc, ag int32
	var aL, od, z4, z5, z6, oe, of, z7, z8, z9, Aa, og, oh, Ab, Ac, Ad int32
	var Ae, oi, oj, Af, Ag, Ah, Ai, ok, ol, Aj, Ak, Al, Am, f9, bz, An int32
	var Ao, Ap, Aq, X, Ar, ga, om, gb, on, gc, oo, op, gd, oq, or, As int32
	var At, Au, os, Av, Aw, ot, ou, ov, ow, ox, ah, oy, oz, Ax, Ay, Az int32
	var oA, bA, AA, AB, AC, AD, ge, AE, AF, bB, AG, AH, AI, oB, oC, AJ int32
	var AK, oD, oE, gf, oF, oG, oH, gg, oI, T, a5, oJ, AL, AM, AN, oK int32
	var oL, AO, AP, AQ, AR, oM, oN, AS, AT, AU, AV, oO, oP, AW, AX, AY int32
	var AZ, gh, bC, A0, A1, A2, A3, ai, A4, gi, oQ, gj, oR, oS, A5, A6 int32
	var A7, oT, A8, A9, oU, oV, oW, oX, bD, G, oY, oZ, Ba, Bb, Bc, o0 int32
	var o1, Bd, Be, Bf, o2, o3, Bg, Bh, Bi, o4, o5, Bj, Bk, Bl, o6, bE int32
	var Bm, Bn, Bo, Bp, gk, Bq, Br, bF, Bs, Bt, Bu, o7, o8, Bv, Bw, o9 int32
	var pa, gl, pb, pc, pd, gm, pe, bG, gn, pf, Bx, By, Bz, gp, bH, BA int32
	var BB, BC, BD, aj, BE, gq, pg, gr, ph, pi, BF, BG, BH, pj, BI, BJ int32
	var pk, pl, pm, pn, po, ak, pp, pq, BK, BL, BM, bI, BN, BO, BP, BQ int32
	var gs, pr, BR, BS, bJ, BT, BU, BV, ps, pt, BW, BX, pu, pv, gt, pw int32
	var px, py, pz, BY, BZ, B0, gu, B1, pA, cP, pB, B2, B3, B4, B5, gv int32
	var pC, pD, pE, pF, pG, pH, gw, B6, pI, B7, c, B8, B9, pJ, pK, pL int32
	var Ca, Cb, pM, pN, Cc, Cd, pO, pP, pQ, Ce, Cf, pR, pS, gx, pT, l int32
	var a6, pU, Cg, Ch, Ci, pV, pW, Cj, Ck, Cl, Cm, pX, gy, Cn, Co, Cp int32
	var Cq, H, pY, pZ, Cr, Cs, Ct, p0, p1, Cu, Cv, Cw, p2, p3, Cx, Cy int32
	var Cz, p4, p5, CA, CB, CC, p6, p7, CD, CE, CF, p8, p9, CG, CH, CI int32
	var gz, bK, CJ, CK, CL, CM, gA, CN, qa, gB, qb, CO, qc, qd, gC, qe int32
	var qf, qg, qh, CP, CQ, CR, qi, qj, CS, CT, qk, ql, gD, qm, qn, gE int32
	var gF, cQ, qo, qp, CU, CV, CW, gG, bL, CX, CY, CZ, C0, al, C1, gH int32
	var qq, gI, qr, qs, C2, C3, C4, qt, C5, C6, qu, qv, qw, qx, gJ, U int32
	var qy, qz, C7, C8, C9, qA, qB, Da, Db, Dc, qC, qD, Dd, De, Df, qE int32
	var qF, Dg, Dh, Di, gK, bM, Dj, Dk, Dl, Dm, gL, Dn, Do, bN, Dp, Dq int32
	var Dr, qG, qH, Ds, Dt, qI, qJ, gM, qK, qL, gN, gO, cR, qM, qN, Du int32
	var Dv, Dw, gP, bO, Dx, Dy, Dz, DA, am, DB, gQ, qO, gR, qP, qQ, DC int32
	var DD, DE, qR, DF, DG, qS, qT, qU, qV, gS, V, qW, qX, DH, DI, DJ int32
	var qY, qZ, DK, DL, DM, q0, q1, DN, DO, DP, q2, q3, DQ, DR, DS, gT int32
	var bP, DT, DU, DV, DW, gU, DX, DY, bQ, DZ, D0, D1, q4, q5, D2, D3 int32
	var q6, q7, gV, q8, q9, gW, gX, aM, ra, rb, D4, D5, D6, rc, rd, D7 int32
	var D8, D9, Ea, re, rf, Eb, Ec, Ed, Ee, rg, rh, Ef, Eg, Eh, Ei, gY int32
	var bR, Ej, Ek, El, Em, an, En, gZ, ri, g0, rj, rk, Eo, Ep, Eq, rl int32
	var Er, Es, rm, rn, ro, rp, g1, at, rq, rr, Et, Eu, Ev, g2, bS, Ew int32
	var Ex, Ey, Ez, g3, EA, EB, bT, EC, ED, EE, rs, rt, EF, EG, ru, rv int32
	var g4, rw, rx, g5, g6, cS, ry, rz, EH, EI, EJ, g7, bU, EK, EL, EM int32
	var EN, ao, EO, g8, rA, g9, rB, rC, EP, EQ, ER, rD, ES, ET, rE, rF int32
	var rG, rH, ha, au, rI, rJ, EU, EV, EW, hb, bV, EX, EY, EZ, E0, hc int32
	var E1, E2, bW, E3, E4, E5, rK, rL, E6, E7, rM, rN, hd, rO, rP, he int32
	var hf, cT, hg, rQ, E8, E9, Fa, bX, Fb, Fc, Fd, Fe, ap, Ff, hh, rR int32
	var hi, rS, rT, Fg, Fh, Fi, rU, Fj, Fk, rV, rW, rX, rY, rZ, Fl, Fm int32
	var Fn, aN, r0, Fo, r1, r2, Fp, Fq, Fr, r3, r4, r5, r6, r7, r8, a7 int32
	var r9, sa, sb, Fs, Ft, Fu, sc, sd, se, sf, bY, E, F, sg, bZ, aO int32
	var b0, b1, b2, z, A, B, C, sh, a8, a9, ba, si, sj, sk, sl, u int32
	var v, w, x, sm, J, K, L, av, aw, sn, hj, hk, hl, hm, so, sp int32
	var sq, sr, ss, st, hn, su, sv, sw, sx, ho, sy, sz, sA, n, o, p int32
	var q, sB, aP, aQ, hp, hq, hr, hs, r, s, t, ht, Y, aR, aS, hu int32
	var hv, hw, sC, sD, sE, sF, Fv, Fw, Fx, hx, sG, sH, sI, cU, cV, cW int32
	var ax, ay, cX, e, f, g, h, i, j, cY, sJ, sK, N, O, P, Z int32
	var Q, aa, cZ, sL, sM, c0, sN, sO, sP, sQ, sR, sS, sT, sU, sV, sW int32
	var Fy, sX, Fz, FA, hy, sY, c1, FB, sZ, s0, FC, FD, FE, FF, FG, FH int32
	var s1, hz int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = tb, xH, y1, zj, zH, zR, Ar, AE, A4, Bq, BE, BR, B1, CN, C1, Dn
	_, _, _, _, _, _, _, _ = DB, DX, En, EA, EO, E1, Ff, Fo
	W = 0
	s2 = m.G0
	b = s2 - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W
	s3 = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[356])))
	if hA == W {
		goto b7
	}
	if hA == l0 {
		hz = W
		goto aa
	}
	s4 = m.G1
	s5 = m.G6
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	m.Env.PyErr_SetString(m, s6, s4+100086)
	a = m.M
	hz = -1
aa:
	m.G0 = b + 288
	return hz
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0
	hB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hB {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hB + 1
b8:
	hC = m.G1
	*(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[356]))) = l0
	b3 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[357]))) = b3
	aT = 1
	if b3 == 0 {
		goto z
	}
	hD = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hD {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = hD + 1
b9:
	hE = m.G1
	hF = m.Env.PyImport_AddModuleRef(m, hE+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[358]))) = hF
	if hF == 0 {
		goto z
	}
	hG = m.G1
	hH = m.Env.PyImport_AddModuleRef(m, hG+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[359]))) = hH
	if hH == 0 {
		goto z
	}
	hI = 0
	c2 = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[356])))
	s8 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[358])))
	s9 = m.Env.PyObject_SetAttrString(m, s7, c2+84169, s8)
	a = m.M
	if s9 < hI {
		ax = hI
		ay = aT
		goto j
	}
	ta = m.G7
	c3 = *(*int32)(unsafe.Add(a, uint32(ta)))
	if c3&-65536 == 51314688 {
		goto ab
	}
	hJ = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(c3) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(c3)>>(uint(hJ)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	c4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c4 + 14836
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c4 + 46433
	hK = b + 80
	tb = m.Env.PyOS_snprintf(m, hK, int32(200), c4+68343, b+hJ)
	a = m.M
	c5 = 0
	tc = m.Env.PyErr_WarnEx(m, c5, hK, int32(1))
	a = m.M
	if c5 <= tc {
		goto ab
	}
	b4 = 0
	e = c5
	f = b4
	g = b4
	h = 1
	i = b4
	j = b4
a:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cY == 0 {
		N = e
		O = f
		P = g
		Z = h
		Q = i
		aa = j
		goto i
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < sJ {
		N = e
		O = f
		P = g
		Z = h
		Q = i
		aa = j
		goto i
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = sK
	if sK != 0 {
		N = e
		O = f
		P = g
		Z = h
		Q = i
		aa = j
		goto i
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
	N = e
	O = f
	P = g
	Z = h
	Q = i
	aa = j
i:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cZ == 0 {
		goto A
	}
	sL = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < sL {
		goto A
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = sM
	if sM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
A:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if c0 == 0 {
		goto B
	}
	sN = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < sN {
		goto B
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = sO
	if sO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
B:
	if N == 0 {
		goto C
	}
	sP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < sP {
		goto C
	}
	sQ = sP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = sQ
	if sQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
C:
	if O == 0 {
		goto D
	}
	sR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < sR {
		goto D
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = sS
	if sS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
D:
	if Q == 0 {
		goto E
	}
	sT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < sT {
		goto E
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = sU
	if sU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
E:
	if P == 0 {
		goto F
	}
	sV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < sV {
		goto F
	}
	sW = sV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = sW
	if sW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
F:
	Fy = m.G1
	sX = *(*int32)(unsafe.Add(a, uint32(Fy)+uint32(_consts[356])))
	if sX == 0 {
		goto ca
	}
	Fz = m.G1
	FA = *(*int32)(unsafe.Add(a, uint32(Fz)+uint32(_consts[357])))
	if aa^1|base.B2i32(FA == 0) != 0 {
		c1 = sX
		goto cb
	}
	hy = m.G1
	Fn6260(m, hy+14831, Z, hy+1307)
	a = m.M
	sY = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[356])))
	if sY == 0 {
		goto k
	}
	c1 = sY
cb:
	FB = m.G1
	*(*int32)(unsafe.Add(a, uint32(FB)+uint32(_consts[356]))) = 0
	sZ = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < sZ {
		goto k
	}
	s0 = sZ + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = s0
	if s0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
k:
	FG = m.G1
	FH = *(*int32)(unsafe.Add(a, uint32(FG)+uint32(_consts[356])))
	if FH != 0 {
		goto cc
	}
	s1 = -1
cd:
	hz = s1
	goto aa
j:
	cX = 0
	e = ax
	f = cX
	g = cX
	h = ay
	i = cX
	j = cX
	goto a
z:
	ax = 0
	ay = aT
	goto j
ab:
	c6 = 0
	td = m.G1
	hL = m.Env.PyTuple_New(m, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[360]))) = hL
	if hL == c6 {
		ax = c6
		ay = aT
		goto j
	}
	c7 = 0
	hM = m.G1
	hN = m.Env.PyBytes_FromStringAndSize(m, hM+104833, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[361]))) = hN
	if hN == c7 {
		ax = c7
		ay = aT
		goto j
	}
	c8 = 0
	hO = m.G1
	hP = m.Env.PyUnicode_FromStringAndSize(m, hO+104833, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[362]))) = hP
	if hP == c8 {
		ax = c8
		ay = aT
		goto j
	}
	c9 = 0
	I = m.Env.PyBytes_FromStringAndSize(m, c9, int32(3878))
	a = m.M
	if I == c9 {
		ax = c9
		ay = aT
		goto j
	}
	bb = I + 16
	hQ = 0
	hR = hQ
	da = hQ
ce:
	te = m.G1
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(te+439792+da))))
	aU = hR
	b5 = tf | 65280
	az = da + 1
cf:
	if b5&1 == 0 {
		goto cg
	}
	tg = m.G1
	th = int32(*(*uint8)(unsafe.Add(a, uint32(tg+439792+az))))
	*(*uint8)(unsafe.Add(a, uint32(bb+aU))) = uint8(th)
	hS = 1
	b7 = aU + hS
	b8 = az + hS
ch:
	if 3878 <= uint32(b7) {
		goto ci
	}
	if b5&512 == 0 {
		hR = b7
		da = b8
		goto ce
	}
	aU = b7
	b5 = int32(uint32(b5) >> 1)
	az = b8
	goto cf
ci:
	if b8 != 2482 {
		goto cj
	}
	df = 0
	dg = df
	b9 = df
	dh = df
ck:
	tl = m.G1
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(tl+438912+b9))))
	hW = tm & 127
	hX = 0
	ca = m.Env.PyUnicode_DecodeUTF8(m, bb+dg, hW, hX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ca
	if ca == hX {
		cb = ca
		goto ac
	}
	if uint32(dh) < 27 {
		cb = ca
		goto ac
	}
	m.Env.PyUnicode_InternInPlace(m, b+80)
	a = m.M
	tn = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cb = tn
ac:
	if cb != 0 {
		goto cl
	}
	hY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hY {
		goto w
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hZ
	if hZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
w:
	ax = 0
	ay = 1
	goto j
cg:
	hT = az + 2
	ti = m.G1
	hU = ti + 439792 + az
	hV = int32(*(*int8)(unsafe.Add(a, uint32(hU))))
	db = hV & 255
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(hU+1))))
	if hV <= -1 {
		goto cm
	}
	dc = hT
	dd = db
	b6 = bc
ad:
	de = b6 + 3
	if de == 0 {
		goto cn
	}
	base.MemoryCopy(m, bb+aU, bb+(aU-(dd+b6))+-3, de)
cn:
	b7 = de + aU
	b8 = dc
	goto ch
cm:
	if !(base.I32_extend8_s(bc) < 0) {
		dc = hT
		dd = bc<<2&384 + db
		b6 = bc & 31
		goto ad
	}
	tj = m.G1
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(tj+439792+az+2))))
	dc = az + 3
	dd = bc<<7&16256 + db
	b6 = tk
	goto ad
x:
	cW = 0
	e = cW
	f = cU
	g = cW
	h = cV
	i = cW
	j = cW
	goto a
ae:
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	ax = 0
	ay = sI
	goto j
cj:
	Fv = m.G1
	Fw = m.G6
	Fx = *(*int32)(unsafe.Add(a, uint32(Fw)))
	m.Env.PyErr_SetString(m, Fx, Fv+67512)
	a = m.M
	hx = 1
	sG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < sG {
		cU = 0
		cV = hx
		goto x
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = sH
	if sH != 0 {
		cU = 0
		cV = hx
		goto x
	}
	sI = hx
	goto ae
co:
	di = h0
	cc = -88
cp:
	h2 = m.G1
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(h2+439696+cc+88))))
	h4 = m.Env.PyBytes_FromStringAndSize(m, bb+di, h3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h2+929364+cc+1060))) = h4
	if h4 != 0 {
		goto cq
	}
	dj = 1
	h5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < h5 {
		cU = 0
		cV = dj
		goto x
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = h6
	if h6 != 0 {
		cU = 0
		cV = dj
		goto x
	}
	sI = dj
	goto ae
cl:
	to = m.G1
	*(*int32)(unsafe.Add(a, uint32(to+929364+b9+196))) = cb
	h0 = dg + hW
	h1 = dh + 1
	if h1 != 194 {
		dg = h0
		b9 = b9 + 4
		dh = h1
		goto ck
	}
	goto co
cr:
	h8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < h8 {
		goto af
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = h9
	if h9 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
af:
	dk = 196
cs:
	tp = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(tp+929364+dk)))
	tr = m.Env.PyObject_Hash(m, tq)
	a = m.M
	if tr == -1 {
		goto w
	}
	ia = dk + 4
	if ia != 1060 {
		dk = ia
		goto cs
	}
	ib = m.G1
	bd = 0
	dl = ib + 930424
	dm = ib + 442268
ct:
	if 6 < uint32(bd) {
		goto cu
	}
	ts = m.G1
	tt = int32(*(*int8)(unsafe.Add(a, uint32(ts+442275+bd))))
	dn = tt
ag:
	ic = m.Env.PyLong_FromLong(m, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dl))) = ic
	if ic == 0 {
		goto w
	}
	id = bd + 1
	if id != 10 {
		bd = id
		dl = dl + 4
		dm = dm + 2
		goto ct
	}
	ie = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if ie == 0 {
		goto y
	}
	tv = m.G1
	be = m.Env.PyUnicode_FromStringAndSize(m, tv+94257, int32(9))
	a = m.M
	if be == 0 {
		goto y
	}
	bf = m.Env.PyObject_GetItem(m, ie, be)
	a = m.M
	ig = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ig {
		goto ah
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ih
	if ih != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ah:
	if bf == 0 {
		goto y
	}
	ii = m.Env.PyObject_IsTrue(m, bf)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ij {
		goto ai
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = ik
	if ik != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ai:
	if ii == -1 {
		goto y
	}
	tw = m.G1
	*(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[363]))) = ii
cv:
	im = 0
	tz = m.Env.PyErr_Occurred(m)
	a = m.M
	if tz != 0 {
		Y = im
		goto h
	}
	tA = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = tA
	in = 1
	bg = m.Env.PyTuple_Pack(m, in, b)
	a = m.M
	if bg == 0 {
		goto cw
	}
	io = m.G1
	ip = Fn6248(m, 0, io+769408, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[364]))) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < iq {
		do = ip
		goto cx
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ir
	if ir != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
cy:
	tB = m.G1
	tC = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[364])))
	do = tC
cx:
	if do != 0 {
		is = do
		goto cz
	}
cw:
	tD = m.Env.PyErr_Occurred(m)
	a = m.M
	if tD != 0 {
		aR = im
		aS = in
		goto n
	}
	tE = m.G1
	tF = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[364])))
	is = tF
cz:
	dp = 0
	it = m.G1
	iu = Fn6248(m, is, it+769496, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[365]))) = iu
	if iu == dp {
		goto cA
	}
	iv = m.G1
	iw = 0
	ix = Fn6248(m, iw, iv+769516, iw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[366]))) = ix
	if ix != 0 {
		goto cB
	}
cA:
	tG = m.Env.PyErr_Occurred(m)
	a = m.M
	if tG != 0 {
		Y = dp
		goto h
	}
cB:
	dq = 0
	tH = m.Env.PyErr_Occurred(m)
	a = m.M
	if tH != 0 {
		Y = dq
		goto h
	}
	tI = m.Env.PyErr_Occurred(m)
	a = m.M
	if tI != 0 {
		Y = dq
		goto h
	}
	tJ = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[367])))
	if tK == 0 {
		goto aj
	}
	iy = 0
	dr = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[356])))
	tM = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[368])))
	tN = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[369])))
	tO = m.Env.PyObject_SetAttr(m, tL, tM, tN)
	a = m.M
	if iy <= tO {
		goto aj
	}
	hu = 0
	hv = iy
	hw = 1
ak:
	sC = hu
	sD = hv
	sE = hw
	sF = 0
cC:
	e = sC
	f = sD
	g = 0
	h = sE
	i = sF
	j = 1
	goto a
cq:
	h7 = cc + 4
	if h7 != 0 {
		di = di + h3
		cc = h7
		goto cp
	}
	goto cr
cu:
	if bd == 9 {
		dn = 1048576
		goto ag
	}
	tu = int32(*(*int16)(unsafe.Add(a, uint32(dm))))
	dn = tu
	goto ag
n:
	hu = aR
	hv = 0
	hw = aS
	goto ak
y:
	il = 1
	tx = m.G1
	*(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[363]))) = il
	ty = m.Env.PyErr_Occurred(m)
	a = m.M
	if ty == 0 {
		goto cv
	}
	aR = 0
	aS = il
	goto n
h:
	aR = Y
	aS = 1
	goto n
aj:
	ds = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ds == 0 {
		Y = dq
		goto h
	}
	tP = m.G1
	tQ = m.Env.PyDict_GetItemString(m, ds, tP+14836)
	a = m.M
	if tQ != 0 {
		goto cD
	}
	iz = 0
	iA = m.G1
	tR = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[356])))
	tS = m.Env.PyDict_SetItemString(m, ds, iA+14836, tR)
	a = m.M
	if tS < iz {
		Y = iz
		goto h
	}
cD:
	ab = m.G1
	dt = m.G11
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[370]))) = dt
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[371]))) = dt
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[372]))) = dt
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[373]))) = ab + 930320
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[374]))) = ab + 930208
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[375]))) = ab + 930084
	iB = 0
	tT = Fn6249(m)
	a = m.M
	if tT < iB {
		Y = iB
		goto h
	}
	iC = 0
	tU = Fn6250(m)
	a = m.M
	if tU < iC {
		Y = iC
		goto h
	}
	iD = 0
	tV = Fn6251(m)
	a = m.M
	if tV < iD {
		Y = iD
		goto h
	}
	iE = 0
	tW = Fn6252(m)
	a = m.M
	if tW < iE {
		Y = iE
		goto h
	}
	iF = 0
	du = 1
	tX = Fn6253(m)
	a = m.M
	if !(iF <= tX) {
		dv = 0
		e = iF
		f = dv
		g = dv
		h = 1
		i = dv
		j = du
		goto a
	}
	cd = 0
	tY = m.G1
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[376])))
	ce = Fn6254(m, tZ, cd, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ce
	iG = 3
	if ce == cd {
		r = cd
		s = iG
		t = du
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ce
	bh = 0
	iH = m.G1
	t0 = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[357])))
	t1 = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[376])))
	t2 = m.Env.PyDict_SetItem(m, t0, t1, ce)
	a = m.M
	if t2 < bh {
		e = bh
		f = bh
		g = bh
		h = iG
		i = bh
		j = du
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	iI = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < iI {
		goto al
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = iJ
	if iJ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
al:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cf
	iK = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t3
	ac = 1
	t4 = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[378])))
	cg = Fn6254(m, t4, b+80, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cg
	dx = 4
	if cg == cf {
		J = cf
		K = dx
		L = ac
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cg
	t5 = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[377])))
	dy = Fn6255(m, cg, iL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dy
	if dy == 0 {
		r = cf
		s = dx
		t = ac
		goto b
	}
	iM = 0
	t6 = m.G1
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[357])))
	t8 = m.Env.PyDict_SetItem(m, t7, iL, dy)
	a = m.M
	if t8 < iM {
		r = iM
		s = dx
		t = ac
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	iN = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < iN {
		goto am
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = iO
	if iO != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
am:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	iP = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < iP {
		goto an
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = iQ
	if iQ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
an:
	iR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iR
	dC = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t9
	ua = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ua
	ub = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[381])))
	ch = Fn6254(m, ub, b+80, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ch
	bi = 5
	if ch == iR {
		J = dA
		K = bi
		L = ac
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ch
	iS = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[380])))
	iU = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[379])))
	dD = Fn6255(m, ch, iU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dD
	if dD == 0 {
		r = dA
		s = bi
		t = ac
		goto b
	}
	iV = 0
	uc = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[357])))
	ue = m.Env.PyDict_SetItem(m, ud, iU, dD)
	a = m.M
	if ue < iV {
		r = iV
		s = bi
		t = ac
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	iW = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < iW {
		goto ao
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = iX
	if iX != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
ao:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dF
	uf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dG = Fn6255(m, uf, iT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dG
	if dG == dF {
		r = dF
		s = bi
		t = ac
		goto b
	}
	bj = 0
	ug = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[357])))
	ui = m.Env.PyDict_SetItem(m, uh, iT, dG)
	a = m.M
	if ui < bj {
		e = bj
		f = bj
		g = bj
		h = bi
		i = bj
		j = ac
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	iY = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < iY {
		goto ap
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = iZ
	if iZ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
ap:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	i0 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < i0 {
		goto aq
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = i1
	if i1 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
aq:
	i2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i2
	i3 = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = uj
	ci = 1
	uk = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[383])))
	cj = Fn6254(m, uk, b+80, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cj
	dK = 6
	if cj == i2 {
		J = dI
		K = dK
		L = ci
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cj
	ul = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[382])))
	dL = Fn6255(m, cj, i4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dL
	if dL == 0 {
		r = dI
		s = dK
		t = ci
		goto b
	}
	bk = 0
	um = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[357])))
	uo = m.Env.PyDict_SetItem(m, un, i4, dL)
	a = m.M
	if uo < bk {
		e = bk
		f = bk
		g = bk
		h = dK
		i = bk
		j = ci
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	i5 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < i5 {
		goto ar
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = i6
	if i6 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
ar:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	i7 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < i7 {
		goto as
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = i8
	if i8 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
as:
	i9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i9
	ja = m.G1
	up = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = up
	ck = 1
	uq = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[385])))
	cl = Fn6254(m, uq, b+80, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cl
	dP = 7
	if cl == i9 {
		J = dN
		K = dP
		L = ck
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cl
	ur = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[384])))
	dQ = Fn6255(m, cl, jb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dQ
	if dQ == 0 {
		r = dN
		s = dP
		t = ck
		goto b
	}
	bl = 0
	us = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[357])))
	uu = m.Env.PyDict_SetItem(m, ut, jb, dQ)
	a = m.M
	if uu < bl {
		e = bl
		f = bl
		g = bl
		h = dP
		i = bl
		j = ck
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jc = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < jc {
		goto at
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = jd
	if jd != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
at:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	je = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < je {
		goto au
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = jf
	if jf != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
au:
	jg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jg
	jh = m.G1
	uv = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = uv
	cm = 1
	uw = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[387])))
	cn = Fn6254(m, uw, b+80, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cn
	dU = 8
	if cn == jg {
		J = dS
		K = dU
		L = cm
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cn
	ux = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[386])))
	dV = Fn6255(m, cn, ji)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dV
	if dV == 0 {
		r = dS
		s = dU
		t = cm
		goto b
	}
	bm = 0
	uy = m.G1
	uz = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[357])))
	uA = m.Env.PyDict_SetItem(m, uz, ji, dV)
	a = m.M
	if uA < bm {
		e = bm
		f = bm
		g = bm
		h = dU
		i = bm
		j = cm
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jj = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < jj {
		goto av
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = jk
	if jk != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
av:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	jl = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < jl {
		goto aw
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = jm
	if jm != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
aw:
	jn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jn
	jo = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = uB
	R = 1
	uC = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[389])))
	co = Fn6254(m, uC, b+80, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = co
	dZ = 9
	if co == jn {
		J = dX
		K = dZ
		L = R
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = co
	uD = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[388])))
	d0 = Fn6255(m, co, jp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d0
	if d0 == 0 {
		r = dX
		s = dZ
		t = R
		goto b
	}
	jq = 0
	uE = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[357])))
	uG = m.Env.PyDict_SetItem(m, uF, jp, d0)
	a = m.M
	if uG < jq {
		r = jq
		s = dZ
		t = R
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jr = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < jr {
		goto ax
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = js
	if js != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
ax:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	jt = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < jt {
		goto ay
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = ju
	if ju != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
ay:
	jv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jv
	cp = m.G1
	uH = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = uH
	uI = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = uI
	uJ = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = uJ
	uK = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[393])))
	cq = Fn6254(m, uK, b+80, 3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cq
	aA = 11
	if cq == jv {
		J = d2
		K = aA
		L = R
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cq
	d4 = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[391])))
	jx = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[392])))
	jy = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[390])))
	d5 = Fn6255(m, cq, jy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d5
	if d5 == 0 {
		r = d2
		s = aA
		t = R
		goto b
	}
	jz = 0
	uL = m.G1
	uM = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[357])))
	uN = m.Env.PyDict_SetItem(m, uM, jy, d5)
	a = m.M
	if uN < jz {
		r = jz
		s = aA
		t = R
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jA = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < jA {
		goto az
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = jB
	if jB != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
az:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d7
	uO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d8 = Fn6255(m, uO, jw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d8
	if d8 == d7 {
		r = d7
		s = aA
		t = R
		goto b
	}
	jC = 0
	uP = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[357])))
	uR = m.Env.PyDict_SetItem(m, uQ, jw, d8)
	a = m.M
	if uR < jC {
		r = jC
		s = aA
		t = R
		goto b
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jD = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < jD {
		goto aA
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = jE
	if jE != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
aA:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ea
	uS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	eb = Fn6255(m, uS, jx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eb
	if eb == ea {
		r = ea
		s = aA
		t = R
		goto b
	}
	bn = 0
	uT = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[357])))
	uV = m.Env.PyDict_SetItem(m, uU, jx, eb)
	a = m.M
	if uV < bn {
		e = bn
		f = bn
		g = bn
		h = aA
		i = bn
		j = R
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jF = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < jF {
		goto aB
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = jG
	if jG != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
aB:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(b)+72))
	jH = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < jH {
		goto aC
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = jI
	if jI != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
aC:
	jJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jJ
	jK = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = uW
	cr = 1
	uX = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[395])))
	cs = Fn6254(m, uX, b+80, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cs
	ef = 12
	if cs == jJ {
		J = ed
		K = ef
		L = cr
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cs
	uY = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[394])))
	eg = Fn6255(m, cs, jL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eg
	if eg == 0 {
		r = ed
		s = ef
		t = cr
		goto b
	}
	bo = 0
	uZ = m.G1
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[357])))
	u1 = m.Env.PyDict_SetItem(m, u0, jL, eg)
	a = m.M
	if u1 < bo {
		e = bo
		f = bo
		g = bo
		h = ef
		i = bo
		j = cr
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jM = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < jM {
		goto aD
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = jN
	if jN != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
aD:
	jO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jO
	ei = *(*int32)(unsafe.Add(a, uint32(b)+72))
	jP = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < jP {
		goto aE
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = jQ
	if jQ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	u2 = m.G1
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[376])))
	bp = Fn6256(m, u3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bp
	if bp != 0 {
		goto cE
	}
	aP = jO
	aQ = 14
q:
	hp = aP
	hq = aQ
	hr = 1
aF:
	hs = 0
	N = hs
	O = hs
	P = hp
	Z = hq
	Q = hs
	aa = hr
	goto i
b:
	ht = 0
	e = ht
	f = r
	g = ht
	h = s
	i = ht
	j = t
	goto a
c:
	sB = 0
	e = n
	f = o
	g = sB
	h = p
	i = sB
	j = q
	goto a
aG:
	sA = 0
	n = sA
	o = sA
	p = sy
	q = sz
	goto c
aH:
	ho = 0
	e = ho
	f = ho
	g = sv
	h = sw
	i = ho
	j = sx
	goto a
aI:
	aR = su
	aS = 21
	goto n
G:
	n = hn
	o = 0
	p = 22
	q = 1
	goto c
aJ:
	aP = st
	aQ = 22
	goto q
aK:
	ss = 0
	e = so
	f = ss
	g = ss
	h = sp
	i = sq
	j = sr
	goto a
H:
	e = hj
	f = hk
	g = 0
	h = 52
	i = hl
	j = hm
	goto a
l:
	sn = 0
	hj = sn
	hk = av
	hl = sn
	hm = aw
	goto H
g:
	n = 0
	o = J
	p = K
	q = L
	goto c
cE:
	u4 = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[396])))
	u5 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(u5)+72))
	if jS == 0 {
		goto cF
	}
	u6 = m.T0[jS].(func(*base.Module, int32, int32) int32)(m, bp, jR)
	a = m.M
	ej = u6
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ej
	aq = 1
	jT = 14
	if ej == 0 {
		sy = jT
		sz = aq
		goto aG
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b)+72))
	jU = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < jU {
		goto aL
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = jV
	if jV != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
aL:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = el
	u8 = m.G1
	u9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	va = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[397])))
	vb = m.Env.PyObject_RichCompare(m, u9, va, int32(5))
	a = m.M
	jW = Fn6257(m, vb)
	a = m.M
	if jW < el {
		r = el
		s = jT
		t = aq
		goto b
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jX = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < jX {
		goto aM
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = jY
	if jY != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
aM:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ct
	if jW == ct {
		goto cH
	}
	jZ = m.G1
	vc = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = vc
	vd = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[399])))
	cu = Fn6254(m, vd, b+80, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cu
	if cu != 0 {
		goto cI
	}
	aR = ct
	aS = 15
	goto n
cF:
	u7 = m.Env.PyObject_GetAttr(m, bp, jR)
	a = m.M
	ej = u7
	goto cG
r:
	et = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = et
	vo = m.G1
	vp = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[386])))
	ar = Fn6256(m, vp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	ke = 19
	if ar == et {
		r = et
		s = ke
		t = aq
		goto b
	}
	vq = m.G9
	if ar == vq {
		goto aN
	}
	vr = m.G10
	if ar == vr {
		goto aN
	}
	vs = m.G5
	if ar != vs {
		goto cJ
	}
aN:
	vt = m.G9
	cw = ar
	kh = base.B2i32(ar != vt)
cK:
	ki = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < ki {
		goto aO
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = kj
	if kj != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
aO:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eu
	if kh != 0 {
		goto cL
	}
	vv = m.G1
	vw = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[400])))
	ev = 0
	cx = Fn6254(m, vw, ev, ev)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cx
	kk = 20
	if cx == ev {
		J = eu
		K = kk
		L = aq
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cx
	kl = 0
	km = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[357])))
	vy = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[401])))
	vz = m.Env.PyDict_SetItem(m, vx, vy, cx)
	a = m.M
	if vz < kl {
		sv = kl
		sw = kk
		sx = aq
		goto aH
	}
	ew = *(*int32)(unsafe.Add(a, uint32(b)+68))
	kn = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < kn {
		goto aP
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = ko
	if ko != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
aP:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ex
	kp = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = vA
	vB = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[403])))
	cy = Fn6254(m, vB, b+80, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cy
	if cy == ex {
		su = ex
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cy
	vC = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[402])))
	ey = Fn6255(m, cy, kq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ey
	if ey != 0 {
		goto cM
	}
	aP = 0
	aQ = 21
	goto q
aQ:
	m.Env.X_Py_Dealloc(m, kd)
	a = m.M
	goto r
cH:
	j6 = m.G1
	vi = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = vi
	vj = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[404])))
	cv = Fn6254(m, vj, b+80, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cv
	if cv != 0 {
		goto cN
	}
	aR = ct
	aS = 17
	goto n
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cu
	ve = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[398])))
	en = Fn6255(m, cu, j0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = en
	if en == 0 {
		aP = 0
		aQ = 15
		goto q
	}
	j1 = 0
	vf = m.G1
	vg = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[357])))
	vh = m.Env.PyDict_SetItem(m, vg, j0, en)
	a = m.M
	if !(j1 <= vh) {
		n = j1
		o = 0
		p = 15
		q = 1
		goto c
	}
	eo = *(*int32)(unsafe.Add(a, uint32(b)+72))
	j2 = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < j2 {
		goto aR
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = j3
	if j3 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ep = *(*int32)(unsafe.Add(a, uint32(b)+68))
	j4 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < j4 {
		goto r
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = j5
	if j5 == 0 {
		kd = ep
		goto aQ
	}
	goto r
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cv
	vk = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[398])))
	eq = Fn6255(m, cv, j7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eq
	if eq == 0 {
		aP = 0
		aQ = 17
		goto q
	}
	j8 = 0
	vl = m.G1
	vm = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[357])))
	vn = m.Env.PyDict_SetItem(m, vm, j7, eq)
	a = m.M
	if !(j8 <= vn) {
		n = j8
		o = 0
		p = 17
		q = 1
		goto c
	}
	er = *(*int32)(unsafe.Add(a, uint32(b)+72))
	j9 = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < j9 {
		goto aS
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = ka
	if ka != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	es = *(*int32)(unsafe.Add(a, uint32(b)+68))
	kb = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < kb {
		goto r
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = kc
	if kc != 0 {
		goto r
	}
	kd = es
	goto aQ
cJ:
	kf = 0
	kg = m.Env.PyObject_IsTrue(m, ar)
	a = m.M
	if kg < kf {
		r = kf
		s = ke
		t = aq
		goto b
	}
	vu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cw = vu
	kh = base.B2i32(kg == 0)
	goto cK
I:
	w9 = m.G1
	xa = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[382])))
	e8 = Fn6256(m, xa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e8
	if e8 != 0 {
		goto cO
	}
	n = 0
	o = eu
	p = 43
	q = aq
	goto c
cL:
	bq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn6258(m, bq, b+76, b+64, b+60)
	a = m.M
	br = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn6258(m, br, b+56, b+52, b+48)
	a = m.M
	kL = 26
	cB = 0
	vV = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[400])))
	eL = Fn6254(m, vW, cB, cB)
	a = m.M
	if eL == cB {
		ad = kL
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eL
	kM = m.G1
	vX = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[357])))
	vY = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[401])))
	vZ = m.Env.PyDict_SetItem(m, vX, vY, eL)
	a = m.M
	if vZ < 0 {
		ad = kL
		goto m
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	kN = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < kN {
		goto aT
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = kO
	if kO != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
aT:
	kP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kP
	kQ = m.G1
	v0 = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v0
	eN = 27
	v1 = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[403])))
	eO = Fn6254(m, v1, b+80, 1)
	a = m.M
	if eO == kP {
		ad = eN
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eO
	v2 = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[402])))
	eP = Fn6255(m, eO, kR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eP
	if eP == 0 {
		ad = eN
		goto m
	}
	v3 = m.G1
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[357])))
	v5 = m.Env.PyDict_SetItem(m, v4, kR, eP)
	a = m.M
	if v5 < 0 {
		ad = eN
		goto m
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	kS = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < kS {
		goto aU
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = kT
	if kT != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	eR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	kU = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < kU {
		goto aV
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = kV
	if kV != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
aV:
	kW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kW
	kX = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v6
	eS = 28
	v7 = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[406])))
	eT = Fn6254(m, v7, b+80, 1)
	a = m.M
	if eT == kW {
		ad = eS
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eT
	v8 = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[405])))
	eU = Fn6255(m, eT, kY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eU
	if eU == 0 {
		ad = eS
		goto m
	}
	v9 = m.G1
	wa = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[357])))
	wb = m.Env.PyDict_SetItem(m, wa, kY, eU)
	a = m.M
	if wb < 0 {
		ad = eS
		goto m
	}
	eV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	kZ = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < kZ {
		goto aW
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = k0
	if k0 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	eW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	k1 = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < k1 {
		goto aX
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = k2
	if k2 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
aX:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cC
	wc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn6246(m, wc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cC
	wd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn6246(m, wd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cC
	we = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn6246(m, we)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cC
cP:
	wG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn6246(m, wG)
	a = m.M
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e3
	wH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn6246(m, wH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e3
	wI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn6246(m, wI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e3
	goto I
cM:
	kr = 0
	vD = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[357])))
	vF = m.Env.PyDict_SetItem(m, vE, kq, ey)
	a = m.M
	if vF < kr {
		su = kr
		goto aI
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ks = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < ks {
		goto aY
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = kt
	if kt != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
aY:
	ku = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ku
	eA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	kv = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < kv {
		goto aZ
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = kw
	if kw != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	cz = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = vG
	vH = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = vH
	vI = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = vI
	vJ = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[406])))
	cA = Fn6254(m, vJ, b+80, 3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cA
	if cA == 0 {
		aR = ku
		aS = 22
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cA
	eB = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[408])))
	ky = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[405])))
	kz = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[407])))
	eC = Fn6255(m, cA, kz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eC
	if eC == 0 {
		aP = 0
		aQ = 22
		goto q
	}
	kA = 0
	vK = m.G1
	vL = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[357])))
	vM = m.Env.PyDict_SetItem(m, vL, kz, eC)
	a = m.M
	if vM < kA {
		hn = kA
		goto G
	}
	eD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	kB = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < kB {
		goto a0
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = kC
	if kC != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
a0:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eE
	vN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eF = Fn6255(m, vN, kx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eF
	if eF == eE {
		st = eE
		goto aJ
	}
	kD = 0
	vO = m.G1
	vP = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[357])))
	vQ = m.Env.PyDict_SetItem(m, vP, kx, eF)
	a = m.M
	if vQ < kD {
		hn = kD
		goto G
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	kE = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < kE {
		goto a1
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = kF
	if kF != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
a1:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eH
	vR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eI = Fn6255(m, vR, ky)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eI
	if eI == eH {
		st = eH
		goto aJ
	}
	kG = 0
	vS = m.G1
	vT = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[357])))
	vU = m.Env.PyDict_SetItem(m, vT, ky, eI)
	a = m.M
	if vU < kG {
		hn = kG
		goto G
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	kH = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < kH {
		goto a2
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = kI
	if kI != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	eK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	kJ = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < kJ {
		goto a3
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = kK
	if kK != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto I
o:
	wJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	wL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn6262(m, br, wJ, wK, wL)
	a = m.M
	wM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn6246(m, wM)
	a = m.M
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bs
	Fn6246(m, aD)
	a = m.M
	Fn6246(m, aE)
	a = m.M
	wN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn6246(m, wN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	wO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn6246(m, wO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	wP = m.G76
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)))
	wR = Fn6259(m, bq, wQ)
	a = m.M
	if wR == bs {
		e6 = as
		goto a4
	}
	cE = m.G1
	Fn6260(m, cE+14836, as, cE+1307)
	a = m.M
	Fn6261(m, bq, b+44, b+72, b+68)
	a = m.M
	wS = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[357])))
	wT = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[401])))
	wU = m.G5
	wV = m.Env.PyDict_SetItem(m, wS, wT, wU)
	a = m.M
	if 0 <= wV {
		goto cQ
	}
	e6 = 34
a4:
	w0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	w1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	w2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn6262(m, bq, w0, w1, w2)
	a = m.M
	n = bs
	o = 0
	p = e6
	q = aq
	goto c
J:
	aD = 0
	as = e4
	aE = e5
	goto o
m:
	wf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn6246(m, wf)
	a = m.M
	k3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k3
	wg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn6246(m, wg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k3
	wh = m.G76
	wi = *(*int32)(unsafe.Add(a, uint32(wh)))
	wj = Fn6259(m, br, wi)
	a = m.M
	if wj == 0 {
		aD = cB
		as = ad
		aE = 0
		goto o
	}
	eX = m.G1
	Fn6260(m, eX+14836, ad, eX+1307)
	a = m.M
	Fn6261(m, br, b+68, b+72, b+44)
	a = m.M
	k4 = 30
	cD = 0
	wk = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[401])))
	aV = Fn6254(m, wk, cD, cD)
	a = m.M
	if aV == cD {
		e4 = k4
		e5 = cD
		goto J
	}
	k5 = 0
	k6 = m.G1
	wl = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[357])))
	wm = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[401])))
	wn = m.Env.PyDict_SetItem(m, wl, wm, aV)
	a = m.M
	if wn < k5 {
		aD = aV
		as = k4
		aE = k5
		goto o
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < k7 {
		goto a5
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = k8
	if k8 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
a5:
	k9 = m.G1
	wo = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = wo
	eY = 31
	eZ = 0
	wp = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[409])))
	aB = Fn6254(m, wp, b+80, 1)
	a = m.M
	if aB == eZ {
		e4 = eY
		e5 = eZ
		goto J
	}
	wq = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[402])))
	aW = Fn6255(m, aB, la)
	a = m.M
	if aW == 0 {
		aD = aB
		as = eY
		aE = eZ
		goto o
	}
	wr = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[357])))
	wt = m.Env.PyDict_SetItem(m, ws, la, aW)
	a = m.M
	if !(0 <= wt) {
		aD = aB
		as = eY
		aE = aW
		goto o
	}
	lb = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < lb {
		goto a6
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = lc
	if lc != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
a6:
	ld = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ld {
		goto a7
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = le
	if le != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a7:
	lf = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = wu
	e0 = 32
	e1 = 0
	wv = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[410])))
	aC = Fn6254(m, wv, b+80, 1)
	a = m.M
	if aC == e1 {
		e4 = e0
		e5 = e1
		goto J
	}
	ww = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(ww)+uint32(_consts[405])))
	aX = Fn6255(m, aC, lg)
	a = m.M
	if aX == 0 {
		aD = aC
		as = e0
		aE = e1
		goto o
	}
	wx = m.G1
	wy = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[357])))
	wz = m.Env.PyDict_SetItem(m, wy, lg, aX)
	a = m.M
	if !(0 <= wz) {
		aD = aC
		as = e0
		aE = aX
		goto o
	}
	lh = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < lh {
		goto a8
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = li
	if li != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
a8:
	lj = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < lj {
		goto a9
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = lk
	if lk != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
a9:
	wA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn6246(m, wA)
	a = m.M
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e2
	wB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn6246(m, wB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e2
	wC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn6246(m, wC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e2
	wD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	wF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn6262(m, br, wD, wE, wF)
	a = m.M
	goto cP
cR:
	w3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn6246(m, w3)
	a = m.M
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e7
	w4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn6246(m, w4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e7
	w5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn6246(m, w5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e7
	w6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	w7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	w8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn6262(m, bq, w6, w7, w8)
	a = m.M
	goto I
cQ:
	ll = m.G1
	wW = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[357])))
	wX = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[405])))
	wY = m.G5
	wZ = m.Env.PyDict_SetItem(m, wW, wX, wY)
	a = m.M
	if 0 <= wZ {
		goto cR
	}
	e6 = 35
	goto a4
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e8
	lm = 1
	ln = m.Env.PyTuple_FromArray(m, b+80, lm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ln
	if ln == 0 {
		hp = 0
		hq = 43
		hr = lm
		goto aF
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	lo = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < lo {
		goto ba
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = lp
	if lp != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
ba:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cF
	lq = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < lq {
		lr = cF
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = lq + 1
	xb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	lr = xb
cS:
	ls = Fn6263(m, lr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ls
	ae = 1
	cG = 43
	if ls == 0 {
		sy = cG
		sz = ae
		goto aG
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	lt = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < lt {
		goto bb
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = lu
	if lu != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
bb:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cH
	xc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fb = Fn6264(m, xc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fb
	if fb == cH {
		J = cH
		K = cG
		L = ae
		goto g
	}
	lv = m.G1
	xd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[411])))
	xe = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[412])))
	k = Fn6265(m, fb, xd, lw, lw, xe)
	a = m.M
	if k == 0 {
		r = cH
		s = cG
		t = ae
		goto b
	}
	xf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if xf == fc {
		cI = fc
		goto cT
	}
	lx = 0
	xg = m.G1
	xh = m.Env.PyDict_SetItemString(m, k, xg+84701, fc)
	a = m.M
	if xh < lx {
		n = k
		o = lx
		p = cG
		q = ae
		goto c
	}
	xi = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cI = xi
cT:
	ly = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ly {
		goto bc
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = lz
	if lz != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	xj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	xk = m.G11
	lA = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[413])))
	lC = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[414])))
	if xj != xk {
		goto cU
	}
	xl = m.Env.PyDict_SetItem(m, k, lC, lB)
	a = m.M
	lD = xl
cV:
	lE = 0
	if lE <= lD {
		goto cW
	}
	n = k
	o = lE
	p = 44
	q = ae
	goto c
cU:
	xm = m.Env.PyObject_SetItem(m, k, lC, lB)
	a = m.M
	lD = xm
	goto cV
cW:
	xn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	xo = m.G11
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[415])))
	lH = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[416])))
	if xn != xo {
		goto cX
	}
	xp = m.Env.PyDict_SetItem(m, k, lH, lG)
	a = m.M
	lI = xp
cY:
	lJ = 0
	if lJ <= lI {
		goto cZ
	}
	n = k
	o = lJ
	p = 45
	q = ae
	goto c
cX:
	xq = m.Env.PyObject_SetItem(m, k, lH, lG)
	a = m.M
	lI = xq
	goto cY
cZ:
	xr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	xs = m.G11
	lK = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[417])))
	lM = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[418])))
	if xr != xs {
		goto c0
	}
	xt = m.Env.PyDict_SetItem(m, k, lM, lL)
	a = m.M
	lN = xt
c1:
	lO = 0
	if lO <= lN {
		goto c2
	}
	n = k
	o = lO
	p = 46
	q = ae
	goto c
c0:
	xu = m.Env.PyObject_SetItem(m, k, lM, lL)
	a = m.M
	lN = xu
	goto c1
c2:
	xv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	xw = m.G11
	lP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[419])))
	lR = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[420])))
	if xv != xw {
		goto c3
	}
	xx = m.Env.PyDict_SetItem(m, k, lR, lQ)
	a = m.M
	lS = xx
c4:
	lT = 0
	if lT <= lS {
		goto c5
	}
	n = k
	o = lT
	p = 47
	q = ae
	goto c
c3:
	xy = m.Env.PyObject_SetItem(m, k, lR, lQ)
	a = m.M
	lS = xy
	goto c4
c5:
	xz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	xA = m.G11
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[421])))
	lW = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[422])))
	if xz != xA {
		goto c6
	}
	xB = m.Env.PyDict_SetItem(m, k, lW, lV)
	a = m.M
	lX = xB
c7:
	lY = 0
	if lY <= lX {
		goto c8
	}
	n = k
	o = lY
	p = 48
	q = ae
	goto c
c6:
	xC = m.Env.PyObject_SetItem(m, k, lW, lV)
	a = m.M
	lX = xC
	goto c7
c8:
	xD = m.G1
	xE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	xF = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[411])))
	xG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fd = Fn6266(m, xE, xF, xG, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fd
	if fd == 0 {
		fe = 0
		N = k
		O = fe
		P = fe
		Z = 43
		Q = fe
		aa = 1
		goto i
	}
	xH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fd)
	a = m.M
	D = 1
	cJ = 38
	ff = 0
	xI = m.G1
	xJ = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[398])))
	aF = Fn6256(m, xJ)
	a = m.M
	if aF == ff {
		n = k
		o = ff
		p = cJ
		q = D
		goto c
	}
	xK = m.G1
	xL = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[394])))
	aY = Fn6256(m, xL)
	a = m.M
	if aY == 0 {
		e = k
		f = ff
		g = 0
		h = 40
		i = aF
		j = D
		goto a
	}
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aY
	fg = m.G1
	xM = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = xM
	xN = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = xN
	aG = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[424])))
	if aG == cK {
		e = k
		f = cK
		g = aY
		h = cJ
		i = aF
		j = D
		goto a
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < lZ {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = lZ + 1
c9:
	bt = m.Env.PyObject_Vectorcall(m, aF, b+80|4, int32(-2147483647), aG)
	a = m.M
	l1 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < l1 {
		goto bd
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = l2
	if l2 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bd:
	l3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < l3 {
		goto be
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = l4
	if l4 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
be:
	l5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < l5 {
		goto bf
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = l6
	if l6 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bf:
	l7 = 0
	if bt == 0 {
		e = k
		f = cK
		g = 0
		h = cJ
		i = l7
		j = D
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	xO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = xO
	aZ = Fn6267(m, bt, b+84, -2147483647)
	a = m.M
	l8 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < l8 {
		goto bg
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = l9
	if l9 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bg:
	if aZ == 0 {
		so = k
		sp = cJ
		sq = l7
		sr = D
		goto aK
	}
	ma = 0
	mb = m.G1
	xP = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[357])))
	xQ = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[411])))
	xR = m.Env.PyDict_SetItem(m, xP, xQ, aZ)
	a = m.M
	if !(ma <= xR) {
		e = k
		f = aZ
		g = 0
		h = 43
		i = ma
		j = D
		goto a
	}
	mc = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < mc {
		goto bh
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = md
	if md != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bh:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	me = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < me {
		goto bi
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = mf
	if mf != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	mg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < mg {
		goto bj
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = mh
	if mh != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bj:
	fi = *(*int32)(unsafe.Add(a, uint32(b)+68))
	mi = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < mi {
		goto bk
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = mj
	if mj != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
bk:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	mk = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < mk {
		goto bl
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = ml
	if ml != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
bl:
	mm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = mm
	fl = m.G1
	xS = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[360])))
	mn = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[425])))
	xT = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[412])))
	mo = Fn6265(m, mm, xS, mn, mn, xT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = mo
	if mo == 0 {
		mp = 0
		hj = mp
		hk = fj
		hl = mp
		hm = D
		goto H
	}
	fm = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fm
	if fm == 0 {
		av = fj
		aw = D
		goto l
	}
	mq = 0
	mr = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[426])))
	xV = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[427])))
	xW = m.Env.PyDict_SetItem(m, fm, xU, xV)
	a = m.M
	if xW < mq {
		av = mq
		aw = D
		goto l
	}
	ms = m.G1
	mt = 0
	xX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	xY = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[428])))
	xZ = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[429])))
	x0 = m.Env.PyDict_SetItem(m, xX, xY, xZ)
	a = m.M
	if x0 < mt {
		av = mt
		aw = D
		goto l
	}
	mu = m.G1
	mv = 0
	x1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	x2 = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[430])))
	x3 = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[431])))
	x4 = m.Env.PyDict_SetItem(m, x1, x2, x3)
	a = m.M
	if x4 < mv {
		av = mv
		aw = D
		goto l
	}
	mw = m.G1
	mx = 0
	x5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	x6 = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[432])))
	x7 = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[433])))
	x8 = m.Env.PyDict_SetItem(m, x5, x6, x7)
	a = m.M
	if x8 < mx {
		av = mx
		aw = D
		goto l
	}
	my = m.G1
	mz = 0
	x9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ya = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[434])))
	yb = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[435])))
	yc = m.Env.PyDict_SetItem(m, x9, ya, yb)
	a = m.M
	if yc < mz {
		av = mz
		aw = D
		goto l
	}
	fn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	yd = *(*int32)(unsafe.Add(a, uint32(fn)+4))
	ye = m.G11
	yf = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[436])))
	mB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if yd != ye {
		goto da
	}
	yg = m.Env.PyDict_SetItem(m, fn, mA, mB)
	a = m.M
	mC = yg
db:
	mD = 0
	if mC < mD {
		av = mD
		aw = D
		goto l
	}
	fo = *(*int32)(unsafe.Add(a, uint32(b)+68))
	mE = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < mE {
		goto bm
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = mF
	if mF != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	fp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	yi = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	yj = m.G11
	yk = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[426])))
	if yi != yj {
		goto dc
	}
	yl = m.G5
	ym = m.Env.PyDict_SetItem(m, fp, mG, yl)
	a = m.M
	mH = ym
dd:
	mI = 0
	if mI <= mH {
		goto de
	}
	n = mI
	o = 0
	p = 53
	q = D
	goto c
da:
	yh = m.Env.PyObject_SetItem(m, fn, mA, mB)
	a = m.M
	mC = yh
	goto db
dc:
	yn = m.G5
	yo = m.Env.PyObject_SetItem(m, fp, mG, yn)
	a = m.M
	mH = yo
	goto dd
de:
	fq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	yp = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	yq = m.G11
	mJ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[437])))
	mL = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[428])))
	if yp != yq {
		goto df
	}
	yr = m.Env.PyDict_SetItem(m, fq, mL, mK)
	a = m.M
	mM = yr
dg:
	mN = 0
	if mN <= mM {
		goto dh
	}
	n = mN
	o = 0
	p = 54
	q = D
	goto c
df:
	ys = m.Env.PyObject_SetItem(m, fq, mL, mK)
	a = m.M
	mM = ys
	goto dg
dh:
	yt = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[380])))
	fr = Fn6256(m, yu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fr
	if fr == 0 {
		aP = 0
		aQ = 55
		goto q
	}
	yv = m.G36
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = yv
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fs
	yw = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(yw)+uint32(_consts[438])))
	if aH == fs {
		goto di
	}
	mO = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < mO {
		mP = fr
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = mO + 1
	yx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	mP = yx
dj:
	yy = m.Env.PyObject_Vectorcall(m, mP, b+84, int32(-2147483648), aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = yy
	mQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < mQ {
		goto bn
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = mR
	if mR != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bn:
	ft = *(*int32)(unsafe.Add(a, uint32(b)+72))
	mS = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < mS {
		goto bo
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = mT
	if mT != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	fu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if fu != 0 {
		goto dk
	}
di:
	n = fs
	o = 0
	p = 55
	q = 1
	goto c
dk:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	yz = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	yA = m.G11
	yB = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(yB)+uint32(_consts[430])))
	if yz != yA {
		goto dl
	}
	yC = m.Env.PyDict_SetItem(m, fv, mU, fu)
	a = m.M
	mV = yC
dm:
	mW = 0
	aI = 1
	if mW <= mV {
		goto dn
	}
	n = mW
	o = 0
	p = 55
	q = aI
	goto c
dl:
	yD = m.Env.PyObject_SetItem(m, fv, mU, fu)
	a = m.M
	mV = yD
	goto dm
dn:
	fw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	mX = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < mX {
		goto bp
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = mY
	if mY != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	fx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	yE = *(*int32)(unsafe.Add(a, uint32(fx)+4))
	yF = m.G11
	yG = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[432])))
	if yE != yF {
		goto do
	}
	yH = m.G5
	yI = m.Env.PyDict_SetItem(m, fx, mZ, yH)
	a = m.M
	m0 = yI
dp:
	m1 = 0
	if m1 <= m0 {
		goto dq
	}
	n = m1
	o = 0
	p = 56
	q = aI
	goto c
do:
	yJ = m.G5
	yK = m.Env.PyObject_SetItem(m, fx, mZ, yJ)
	a = m.M
	m0 = yK
	goto dp
dq:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cL
	cM = 57
	yL = m.G1
	yM = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[380])))
	a0 = Fn6256(m, yM)
	a = m.M
	if a0 == 0 {
		n = cL
		o = 0
		p = cM
		q = aI
		goto c
	}
	yN = m.G32
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = yN
	yO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = yO
	yP = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[438])))
	if aJ == 0 {
		n = cL
		o = a0
		p = cM
		q = aI
		goto c
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < m2 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = m2 + 1
dr:
	yQ = m.Env.PyObject_Vectorcall(m, a0, b+84, int32(-2147483648), aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = yQ
	yR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn6246(m, yR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	m3 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < m3 {
		goto bq
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = m4
	if m4 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bq:
	m5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < m5 {
		goto br
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = m6
	if m6 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
br:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if fy == 0 {
		n = cL
		o = 0
		p = cM
		q = aI
		goto c
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	yS = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	yT = m.G11
	yU = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[434])))
	if yS != yT {
		goto ds
	}
	yV = m.Env.PyDict_SetItem(m, fz, m7, fy)
	a = m.M
	m8 = yV
dt:
	m9 = 0
	if m8 < m9 {
		r = m9
		s = cM
		t = aI
		goto b
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	na = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < na {
		goto bs
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = nb
	if nb != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
bs:
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fB
	nc = m.G1
	yX = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[425])))
	yY = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[360])))
	yZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	y0 = m.G8
	fC = Fn6266(m, y0, yX, yY, yZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fC
	if fC == fB {
		av = fB
		aw = aI
		goto l
	}
	y1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fC)
	a = m.M
	y2 = m.G1
	y3 = *(*int32)(unsafe.Add(a, uint32(y2)+uint32(_consts[379])))
	fD = Fn6256(m, y3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fD
	nd = 51
	ne = 1
	fE = 0
	if fD == fE {
		hp = fE
		hq = nd
		hr = ne
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	y4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y4
	a1 = Fn6267(m, fD, b+84, -2147483647)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	nf = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < nf {
		goto bt
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = ng
	if ng != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
bt:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	if a1 == bu {
		N = bu
		O = bu
		P = fE
		Z = nd
		Q = bu
		aa = ne
		goto i
	}
	nh = 0
	a2 = 1
	ni = m.G1
	y5 = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[357])))
	y6 = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[425])))
	y7 = m.Env.PyDict_SetItem(m, y5, y6, a1)
	a = m.M
	if nh <= y7 {
		goto du
	}
	hj = 0
	hk = a1
	hl = nh
	hm = a2
	goto H
ds:
	yW = m.Env.PyObject_SetItem(m, fz, m7, fy)
	a = m.M
	m8 = yW
	goto dt
du:
	nj = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < nj {
		goto bu
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = nk
	if nk != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bu:
	fG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	nl = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < nl {
		goto bv
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = nm
	if nm != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
bv:
	nn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nn
	fH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	no = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < no {
		goto bw
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = np
	if np != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
bw:
	nq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = nq
	fI = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fI
	bv = 60
	if fI == nq {
		r = nn
		s = bv
		t = a2
		goto b
	}
	nr = 0
	ns = m.G1
	y8 = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[439])))
	y9 = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[440])))
	za = m.Env.PyDict_SetItem(m, fI, y8, y9)
	a = m.M
	if za < nr {
		r = nr
		s = bv
		t = a2
		goto b
	}
	nt = m.G1
	nu = 0
	zb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	zc = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[441])))
	zd = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[429])))
	ze = m.Env.PyDict_SetItem(m, zb, zc, zd)
	a = m.M
	if ze < nu {
		r = nu
		s = bv
		t = a2
		goto b
	}
	fJ = 0
	bw = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[442])))
	zg = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[412])))
	zh = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[357])))
	zi = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[443])))
	fK = Fn6268(m, bw+769120, fJ, zf, zg, zh, zi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fK
	if fK == fJ {
		r = fJ
		s = bv
		t = a2
		goto b
	}
	zj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fK)
	a = m.M
	zk = *(*int32)(unsafe.Add(a, uint32(b)+68))
	fL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(zk)+76)) = fL
	nv = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < nv {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = nv + 1
	fM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nw = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < nw {
		goto K
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = nx
	if nx != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
K:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a3
	ny = m.G1
	zl = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[357])))
	zm = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[442])))
	zn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	zo = m.Env.PyDict_SetItem(m, zl, zm, zn)
	a = m.M
	if zo < a3 {
		e = a3
		f = a3
		g = a3
		h = bv
		i = a3
		j = a2
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	nz = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < nz {
		goto bx
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = nA
	if nA != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
bx:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fO
	zp = m.G16
	zq = *(*int32)(unsafe.Add(a, uint32(zp)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = zq
	cN = 1
	a4 = m.Env.PyTuple_FromArray(m, b+80, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4
	fP = 67
	if a4 == 0 {
		so = 0
		sp = fP
		sq = fO
		sr = cN
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4
	nB = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < nB {
		nC = a4
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = nB + 1
	zr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nC = zr
dv:
	y = Fn6263(m, nC)
	a = m.M
	if y == 0 {
		fQ = 0
		e = fQ
		f = fQ
		g = fQ
		h = fP
		i = fO
		j = cN
		goto a
	}
	fR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nD = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < nD {
		goto by
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = nE
	if nE != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
by:
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fS
	fT = Fn6264(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fT
	if fT == fS {
		z = y
		A = fP
		B = fS
		C = cN
		goto e
	}
	nF = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[444])))
	zs = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[412])))
	fU = Fn6265(m, fT, y, nG, nG, zs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fU
	if fU != 0 {
		goto dw
	}
	a8 = y
	a9 = 0
	ba = 67
s:
	si = 0
	N = si
	O = a8
	P = a9
	Z = ba
	Q = si
	aa = 1
	goto i
d:
	sm = 0
	e = sm
	f = u
	g = sm
	h = v
	i = w
	j = x
	goto a
bz:
	N = sj
	O = d
	P = sk
	Z = sl
	Q = 0
	aa = 1
	goto i
e:
	sh = 0
	e = sh
	f = z
	g = sh
	h = A
	i = B
	j = C
	goto a
dw:
	fV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if y == fV {
		cO = fV
		goto bA
	}
	nH = 0
	zt = m.G1
	zu = m.Env.PyDict_SetItemString(m, fU, zt+84701, fV)
	a = m.M
	if nH <= zu {
		goto dx
	}
	n = nH
	o = y
	p = 67
	q = 1
	goto c
bA:
	nI = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < nI {
		goto bB
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = nJ
	if nJ != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
bB:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fW
	fX = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fX
	S = 1
	bx = 68
	if fX == fW {
		z = y
		A = bx
		B = fW
		C = S
		goto e
	}
	nK = 0
	nL = m.G1
	zw = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[445])))
	zx = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[429])))
	zy = m.Env.PyDict_SetItem(m, fX, zw, zx)
	a = m.M
	if zy < nK {
		z = y
		A = bx
		B = nK
		C = S
		goto e
	}
	nM = m.G1
	nN = 0
	zz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	zA = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[441])))
	zB = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[446])))
	zC = m.Env.PyDict_SetItem(m, zz, zA, zB)
	a = m.M
	if zC < nN {
		z = y
		A = bx
		B = nN
		C = S
		goto e
	}
	fY = 0
	by = m.G1
	zD = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[447])))
	zE = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[412])))
	zF = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[357])))
	zG = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[448])))
	af = Fn6268(m, by+769136, fY, zD, zE, zF, zG)
	a = m.M
	if af == fY {
		z = y
		A = bx
		B = fY
		C = S
		goto e
	}
	zH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = fZ
	nO = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < nO {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = nO + 1
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	nP = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < nP {
		goto L
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = nQ
	if nQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	zI = *(*int32)(unsafe.Add(a, uint32(f1)+4))
	zJ = m.G11
	zK = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[449])))
	if zI != zJ {
		goto dy
	}
	zL = m.Env.PyDict_SetItem(m, f1, nR, af)
	a = m.M
	nS = zL
dz:
	nT = 0
	if nT <= nS {
		goto dA
	}
	e = af
	f = y
	g = 0
	h = bx
	i = nT
	j = S
	goto a
dx:
	zv = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cO = zv
	goto bA
dy:
	zM = m.Env.PyObject_SetItem(m, f1, nR, af)
	a = m.M
	nS = zM
	goto dz
dA:
	nU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < nU {
		goto bC
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = nV
	if nV != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bC:
	zN = m.G1
	nW = 67
	zO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	zP = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[444])))
	zQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aK = Fn6266(m, zO, zP, y, zQ)
	a = m.M
	if aK == 0 {
		J = y
		K = nW
		L = S
		goto g
	}
	zR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	nX = 0
	nY = m.G1
	zS = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[357])))
	zT = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[444])))
	zU = m.Env.PyDict_SetItem(m, zS, zT, aK)
	a = m.M
	if !(nX <= zU) {
		e = aK
		f = y
		g = 0
		h = nW
		i = nX
		j = S
		goto a
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < nZ {
		goto bD
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = n0
	if n0 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bD:
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	n1 = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < n1 {
		goto bE
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = n2
	if n2 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	n3 = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < n3 {
		goto bF
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = n4
	if n4 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	n5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < n5 {
		goto bG
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = n6
	if n6 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bG:
	f4 = 0
	f5 = m.G1
	zV = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[360])))
	n7 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[450])))
	zW = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[412])))
	d = Fn6265(m, f4, zV, n7, n7, zW)
	a = m.M
	if d == 0 {
		n = f4
		o = 0
		p = 72
		q = S
		goto c
	}
	f6 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f6
	f7 = 73
	if f6 == 0 {
		n = f4
		o = d
		p = f7
		q = S
		goto c
	}
	n8 = 0
	n9 = m.G1
	zX = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[451])))
	zY = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[452])))
	zZ = m.Env.PyDict_SetItem(m, f6, zX, zY)
	a = m.M
	if zZ < n8 {
		z = d
		A = f7
		B = n8
		C = S
		goto e
	}
	oa = m.G1
	ob = 0
	z0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	z1 = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[453])))
	z2 = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[454])))
	z3 = m.Env.PyDict_SetItem(m, z0, z1, z2)
	a = m.M
	if z3 < ob {
		z = d
		A = f7
		B = ob
		C = S
		goto e
	}
	f8 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f8
	if f8 == 0 {
		a8 = d
		a9 = 0
		ba = 73
		goto s
	}
	oc = 0
	ag = 1
	aL = 73
	od = m.G1
	z4 = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[455])))
	z5 = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[391])))
	z6 = m.Env.PyDict_SetItem(m, f8, z4, z5)
	a = m.M
	if z6 < oc {
		z = d
		A = aL
		B = oc
		C = ag
		goto e
	}
	oe = m.G1
	of = 0
	z7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	z8 = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[456])))
	z9 = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[457])))
	Aa = m.Env.PyDict_SetItem(m, z7, z8, z9)
	a = m.M
	if Aa < of {
		z = d
		A = aL
		B = of
		C = ag
		goto e
	}
	og = m.G1
	oh = 0
	Ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Ac = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[451])))
	Ad = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[458])))
	Ae = m.Env.PyDict_SetItem(m, Ab, Ac, Ad)
	a = m.M
	if Ae < oh {
		u = d
		v = aL
		w = oh
		x = ag
		goto d
	}
	oi = m.G1
	oj = 0
	Af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Ag = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[453])))
	Ah = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[459])))
	Ai = m.Env.PyDict_SetItem(m, Af, Ag, Ah)
	a = m.M
	if Ai < oj {
		u = d
		v = aL
		w = oj
		x = ag
		goto d
	}
	ok = m.G1
	ol = 0
	Aj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Ak = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[441])))
	Al = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[446])))
	Am = m.Env.PyDict_SetItem(m, Aj, Ak, Al)
	a = m.M
	if Am < ol {
		u = d
		v = aL
		w = ol
		x = ag
		goto d
	}
	f9 = 0
	bz = m.G1
	An = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[460])))
	Ao = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[412])))
	Ap = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[357])))
	Aq = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[461])))
	X = Fn6268(m, bz+769152, f9, An, Ao, Ap, Aq)
	a = m.M
	if X == f9 {
		u = d
		v = aL
		w = f9
		x = ag
		goto d
	}
	Ar = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	ga = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(X)+68)) = ga
	om = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < om {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(ga))) = om + 1
dB:
	gb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = gb
	on = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < on {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(gb))) = on + 1
dC:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	oo = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < oo {
		goto bH
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = op
	if op != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	gd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	oq = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < oq {
		goto bI
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = or
	if or != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	As = *(*int32)(unsafe.Add(a, uint32(d)+4))
	At = m.G11
	Au = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[449])))
	if As != At {
		goto dD
	}
	Av = m.Env.PyDict_SetItem(m, d, os, X)
	a = m.M
	ot = Av
dE:
	ou = 0
	if ou <= ot {
		goto dF
	}
	e = X
	f = d
	g = 0
	h = aL
	i = ou
	j = ag
	goto a
dD:
	Aw = m.Env.PyObject_SetItem(m, d, os, X)
	a = m.M
	ot = Aw
	goto dE
dF:
	ov = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ov {
		goto bJ
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ow
	if ow != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bJ:
	ox = 92
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		J = d
		K = ox
		L = ag
		goto g
	}
	oy = 0
	oz = m.G1
	Ax = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[441])))
	Ay = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[446])))
	Az = m.Env.PyDict_SetItem(m, ah, Ax, Ay)
	a = m.M
	if !(oy <= Az) {
		e = ah
		f = d
		g = 0
		h = ox
		i = oy
		j = ag
		goto a
	}
	oA = 0
	bA = m.G1
	AA = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[462])))
	AB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[412])))
	AC = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[357])))
	AD = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[463])))
	ge = Fn6268(m, bA+769168, oA, AA, AB, AC, AD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ge
	if ge == 0 {
		sj = ah
		sk = oA
		sl = 92
		goto bz
	}
	AE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ge)
	a = m.M
	AF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(AF)+76)) = ah
	bB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bB {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bB + 1
	if bB == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bB
	if bB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
M:
	AG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	AH = m.G11
	AI = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[464])))
	oC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if AG != AH {
		goto dG
	}
	AJ = m.Env.PyDict_SetItem(m, d, oB, oC)
	a = m.M
	oD = AJ
dH:
	oE = 0
	if oE <= oD {
		goto dI
	}
	n = oE
	o = d
	p = 92
	q = 1
	goto c
dG:
	AK = m.Env.PyObject_SetItem(m, d, oB, oC)
	a = m.M
	oD = AK
	goto dH
dI:
	gf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	oF = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < oF {
		goto bK
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = oG
	if oG != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
bK:
	oH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = oH
	gg = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gg
	if gg == 0 {
		a8 = d
		a9 = oH
		ba = 97
		goto s
	}
	oI = 0
	T = 1
	a5 = 97
	oJ = m.G1
	AL = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[430])))
	AM = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[465])))
	AN = m.Env.PyDict_SetItem(m, gg, AL, AM)
	a = m.M
	if AN < oI {
		u = d
		v = a5
		w = oI
		x = T
		goto d
	}
	oK = m.G1
	oL = 0
	AO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	AP = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[466])))
	AQ = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[459])))
	AR = m.Env.PyDict_SetItem(m, AO, AP, AQ)
	a = m.M
	if AR < oL {
		u = d
		v = a5
		w = oL
		x = T
		goto d
	}
	oM = m.G1
	oN = 0
	AS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	AT = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[467])))
	AU = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[459])))
	AV = m.Env.PyDict_SetItem(m, AS, AT, AU)
	a = m.M
	if AV < oN {
		u = d
		v = a5
		w = oN
		x = T
		goto d
	}
	oO = m.G1
	oP = 0
	AW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	AX = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[441])))
	AY = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[446])))
	AZ = m.Env.PyDict_SetItem(m, AW, AX, AY)
	a = m.M
	if AZ < oP {
		u = d
		v = a5
		w = oP
		x = T
		goto d
	}
	gh = 0
	bC = m.G1
	A0 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[468])))
	A1 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[412])))
	A2 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[357])))
	A3 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[469])))
	ai = Fn6268(m, bC+769184, gh, A0, A1, A2, A3)
	a = m.M
	if ai == gh {
		u = d
		v = a5
		w = gh
		x = T
		goto d
	}
	A4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(ai)+76)) = gi
	oQ = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < oQ {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(gi))) = oQ + 1
	gj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	oR = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < oR {
		goto N
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = oS
	if oS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	A5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A6 = m.G11
	A7 = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[470])))
	if A5 != A6 {
		goto dJ
	}
	A8 = m.Env.PyDict_SetItem(m, d, oT, ai)
	a = m.M
	oU = A8
dK:
	oV = 0
	if oV <= oU {
		goto dL
	}
	e = ai
	f = d
	g = 0
	h = a5
	i = oV
	j = T
	goto a
dJ:
	A9 = m.Env.PyObject_SetItem(m, d, oT, ai)
	a = m.M
	oU = A9
	goto dK
dL:
	oW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < oW {
		goto bL
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = oX
	if oX != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bL:
	bD = 103
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		J = d
		K = bD
		L = T
		goto g
	}
	oY = 0
	oZ = m.G1
	Ba = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[430])))
	Bb = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[465])))
	Bc = m.Env.PyDict_SetItem(m, G, Ba, Bb)
	a = m.M
	if !(oY <= Bc) {
		e = G
		f = d
		g = 0
		h = bD
		i = oY
		j = T
		goto a
	}
	o0 = 0
	o1 = m.G1
	Bd = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[466])))
	Be = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[459])))
	Bf = m.Env.PyDict_SetItem(m, G, Bd, Be)
	a = m.M
	if !(o0 <= Bf) {
		e = G
		f = d
		g = 0
		h = bD
		i = o0
		j = T
		goto a
	}
	o2 = 0
	o3 = m.G1
	Bg = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[467])))
	Bh = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[459])))
	Bi = m.Env.PyDict_SetItem(m, G, Bg, Bh)
	a = m.M
	if !(o2 <= Bi) {
		e = G
		f = d
		g = 0
		h = bD
		i = o2
		j = T
		goto a
	}
	o4 = 0
	o5 = m.G1
	Bj = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[441])))
	Bk = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[446])))
	Bl = m.Env.PyDict_SetItem(m, G, Bj, Bk)
	a = m.M
	if !(o4 <= Bl) {
		e = G
		f = d
		g = 0
		h = bD
		i = o4
		j = T
		goto a
	}
	o6 = 0
	bE = m.G1
	Bm = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[471])))
	Bn = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[412])))
	Bo = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[357])))
	Bp = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[472])))
	gk = Fn6268(m, bE+769200, o6, Bm, Bn, Bo, Bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gk
	if gk == 0 {
		sj = G
		sk = o6
		sl = 103
		goto bz
	}
	Bq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gk)
	a = m.M
	Br = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(Br)+76)) = G
	bF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bF {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bF + 1
	if bF == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bF
	if bF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
O:
	Bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Bt = m.G11
	Bu = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[473])))
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Bs != Bt {
		goto dM
	}
	Bv = m.Env.PyDict_SetItem(m, d, o7, o8)
	a = m.M
	o9 = Bv
dN:
	pa = 0
	if pa <= o9 {
		goto dO
	}
	z = d
	A = 103
	B = pa
	C = 1
	goto e
dM:
	Bw = m.Env.PyObject_SetItem(m, d, o7, o8)
	a = m.M
	o9 = Bw
	goto dN
dO:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	pb = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < pb {
		goto bM
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = pc
	if pc != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
bM:
	pd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = pd
	gm = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gm
	if gm == 0 {
		a8 = d
		a9 = pd
		ba = 109
		goto s
	}
	pe = 0
	bG = 1
	gn = 109
	pf = m.G1
	Bx = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[441])))
	By = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[446])))
	Bz = m.Env.PyDict_SetItem(m, gm, Bx, By)
	a = m.M
	if Bz < pe {
		u = d
		v = gn
		w = pe
		x = bG
		goto d
	}
	gp = 0
	bH = m.G1
	BA = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[474])))
	BB = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[412])))
	BC = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[357])))
	BD = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[475])))
	aj = Fn6268(m, bH+769216, gp, BA, BB, BC, BD)
	a = m.M
	if aj == gp {
		u = d
		v = gn
		w = gp
		x = bG
		goto d
	}
	BE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(aj)+76)) = gq
	pg = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < pg {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(gq))) = pg + 1
	gr = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ph = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < ph {
		goto P
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = pi
	if pi != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	BF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	BG = m.G11
	BH = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(BH)+uint32(_consts[476])))
	if BF != BG {
		goto dP
	}
	BI = m.Env.PyDict_SetItem(m, d, pj, aj)
	a = m.M
	pk = BI
dQ:
	pl = 0
	if pl <= pk {
		goto dR
	}
	e = aj
	f = d
	g = 0
	h = gn
	i = pl
	j = bG
	goto a
dP:
	BJ = m.Env.PyObject_SetItem(m, d, pj, aj)
	a = m.M
	pk = BJ
	goto dQ
dR:
	pm = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < pm {
		goto bN
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = pn
	if pn != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bN:
	po = 117
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak == 0 {
		b0 = d
		b1 = po
		b2 = bG
		goto t
	}
	pp = 0
	pq = m.G1
	BK = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[441])))
	BL = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[390])))
	BM = m.Env.PyDict_SetItem(m, ak, BK, BL)
	a = m.M
	if pp <= BM {
		goto dS
	}
	e = ak
	f = d
	g = 0
	h = po
	i = pp
	j = bG
	goto a
t:
	z = b0
	A = b1
	B = 0
	C = b2
	goto e
dS:
	bI = m.G1
	BN = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[477])))
	BO = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[412])))
	BP = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[357])))
	BQ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[478])))
	gs = Fn6268(m, bI+769232, 8, BN, BO, BP, BQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gs
	if gs == 0 {
		pr = 0
		N = ak
		O = d
		P = pr
		Z = 117
		Q = pr
		aa = 1
		goto i
	}
	BR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gs)
	a = m.M
	BS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(BS)+76)) = ak
	bJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bJ {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bJ + 1
	if bJ == 1073741823 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bJ
	if bJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
Q:
	BT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	BU = m.G11
	BV = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(BV)+uint32(_consts[479])))
	pt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if BT != BU {
		goto dT
	}
	BW = m.Env.PyDict_SetItem(m, d, ps, pt)
	a = m.M
	pu = BW
dU:
	pv = 0
	if pv <= pu {
		goto dV
	}
	z = d
	A = 117
	B = pv
	C = 1
	goto e
dT:
	BX = m.Env.PyObject_SetItem(m, d, ps, pt)
	a = m.M
	pu = BX
	goto dU
dV:
	gt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	pw = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < pw {
		goto bO
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = px
	if px != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
bO:
	py = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = py
	pz = m.G1
	BY = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[450])))
	BZ = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[360])))
	B0 = m.G8
	gu = Fn6266(m, B0, BY, BZ, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gu
	if gu == 0 {
		a8 = d
		a9 = py
		ba = 72
		goto s
	}
	B1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gu)
	a = m.M
	pA = 0
	cP = 1
	pB = m.G1
	B2 = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[357])))
	B3 = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[450])))
	B4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	B5 = m.Env.PyDict_SetItem(m, B2, B3, B4)
	a = m.M
	if !(pA <= B5) {
		z = d
		A = 72
		B = pA
		C = cP
		goto e
	}
	gv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	pC = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < pC {
		goto bP
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = pD
	if pD != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
bP:
	pE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = pE
	pF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < pF {
		goto bQ
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = pG
	if pG != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bQ:
	pH = 0
	gw = m.G1
	B6 = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[360])))
	pI = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[480])))
	B7 = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[412])))
	c = Fn6265(m, pH, B6, pI, pI, B7)
	a = m.M
	if c == pH {
		sv = pE
		sw = 133
		sx = cP
		goto aH
	}
	B8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B9 = m.G11
	pJ = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[454])))
	pL = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[481])))
	if B8 != B9 {
		goto dW
	}
	Ca = m.Env.PyDict_SetItem(m, c, pL, pK)
	a = m.M
	pM = Ca
dX:
	pN = 0
	if pN <= pM {
		goto dY
	}
	z = c
	A = 134
	B = pN
	C = cP
	goto e
dW:
	Cb = m.Env.PyObject_SetItem(m, c, pL, pK)
	a = m.M
	pM = Cb
	goto dX
dY:
	Cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Cd = m.G11
	pO = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[454])))
	pQ = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[453])))
	if Cc != Cd {
		goto dZ
	}
	Ce = m.Env.PyDict_SetItem(m, c, pQ, pP)
	a = m.M
	pR = Ce
d0:
	pS = 0
	if pS <= pR {
		goto d1
	}
	z = c
	A = 136
	B = pS
	C = cP
	goto e
dZ:
	Cf = m.Env.PyObject_SetItem(m, c, pQ, pP)
	a = m.M
	pR = Cf
	goto d0
d1:
	gx = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gx
	if gx == 0 {
		a8 = c
		a9 = 0
		ba = 139
		goto s
	}
	pT = 0
	l = 1
	a6 = 139
	pU = m.G1
	Cg = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[482])))
	Ch = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[452])))
	Ci = m.Env.PyDict_SetItem(m, gx, Cg, Ch)
	a = m.M
	if Ci < pT {
		u = c
		v = a6
		w = pT
		x = l
		goto d
	}
	pV = m.G1
	pW = 0
	Cj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Ck = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[451])))
	Cl = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[452])))
	Cm = m.Env.PyDict_SetItem(m, Cj, Ck, Cl)
	a = m.M
	if Cm < pW {
		u = c
		v = a6
		w = pW
		x = l
		goto d
	}
	pX = m.G1
	gy = 0
	Cn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Co = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[453])))
	Cp = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[454])))
	Cq = m.Env.PyDict_SetItem(m, Cn, Co, Cp)
	a = m.M
	if Cq < gy {
		z = c
		A = a6
		B = gy
		C = l
		goto e
	}
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		u = c
		v = a6
		w = gy
		x = l
		goto d
	}
	pY = 0
	pZ = m.G1
	Cr = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[455])))
	Cs = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[391])))
	Ct = m.Env.PyDict_SetItem(m, H, Cr, Cs)
	a = m.M
	if Ct < pY {
		aO = pY
		goto p
	}
	p0 = 0
	p1 = m.G1
	Cu = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[456])))
	Cv = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[457])))
	Cw = m.Env.PyDict_SetItem(m, H, Cu, Cv)
	a = m.M
	if Cw < p0 {
		aO = p0
		goto p
	}
	p2 = 0
	p3 = m.G1
	Cx = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[482])))
	Cy = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[458])))
	Cz = m.Env.PyDict_SetItem(m, H, Cx, Cy)
	a = m.M
	if Cz < p2 {
		aO = p2
		goto p
	}
	p4 = 0
	p5 = m.G1
	CA = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[451])))
	CB = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[458])))
	CC = m.Env.PyDict_SetItem(m, H, CA, CB)
	a = m.M
	if CC < p4 {
		aO = p4
		goto p
	}
	p6 = 0
	p7 = m.G1
	CD = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[453])))
	CE = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[459])))
	CF = m.Env.PyDict_SetItem(m, H, CD, CE)
	a = m.M
	if CF < p6 {
		aO = p6
		goto p
	}
	p8 = 0
	p9 = m.G1
	CG = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[441])))
	CH = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[446])))
	CI = m.Env.PyDict_SetItem(m, H, CG, CH)
	a = m.M
	if CI < p8 {
		aO = p8
		goto p
	}
	gz = 0
	bK = m.G1
	CJ = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[483])))
	CK = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[412])))
	CL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[357])))
	CM = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[484])))
	gA = Fn6268(m, bK+769248, gz, CJ, CK, CL, CM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gA
	if gA == gz {
		aO = gz
		goto p
	}
	CN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gA)
	a = m.M
	qa = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(qa)+68)) = gB
	qb = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < qb {
		qc = qa
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(gB))) = qb + 1
	CO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qc = CO
d2:
	*(*int32)(unsafe.Add(a, uint32(qc)+76)) = H
	qd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < qd {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = qd + 1
d3:
	gC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	qe = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < qe {
		goto bR
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = qf
	if qf != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	qg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < qg {
		goto bS
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = qh
	if qh != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bS:
	CP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CQ = m.G11
	CR = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(CR)+uint32(_consts[449])))
	qj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if CP != CQ {
		goto d4
	}
	CS = m.Env.PyDict_SetItem(m, c, qi, qj)
	a = m.M
	qk = CS
d5:
	ql = 0
	if qk < ql {
		u = c
		v = a6
		w = ql
		x = l
		goto d
	}
	gD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qm = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < qm {
		goto bT
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = qn
	if qn != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
bT:
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gE
	gF = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gF
	cQ = 164
	if gF == gE {
		u = c
		v = cQ
		w = gE
		x = l
		goto d
	}
	qo = 0
	qp = m.G1
	CU = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[441])))
	CV = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[446])))
	CW = m.Env.PyDict_SetItem(m, gF, CU, CV)
	a = m.M
	if CW < qo {
		u = c
		v = cQ
		w = qo
		x = l
		goto d
	}
	gG = 0
	bL = m.G1
	CX = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[485])))
	CY = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[412])))
	CZ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[357])))
	C0 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[486])))
	al = Fn6268(m, bL+769264, gG, CX, CY, CZ, C0)
	a = m.M
	if al == gG {
		u = c
		v = cQ
		w = gG
		x = l
		goto d
	}
	C1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	gH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(al)+76)) = gH
	qq = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < qq {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(gH))) = qq + 1
	gI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qr = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < qr {
		goto R
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = qs
	if qs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	C2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C3 = m.G11
	C4 = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(C4)+uint32(_consts[487])))
	if C2 != C3 {
		goto d6
	}
	C5 = m.Env.PyDict_SetItem(m, c, qt, al)
	a = m.M
	qu = C5
d7:
	qv = 0
	if qv <= qu {
		goto d8
	}
	e = al
	f = c
	g = 0
	h = cQ
	i = qv
	j = l
	goto a
p:
	e = H
	f = c
	g = 0
	h = a6
	i = aO
	j = l
	goto a
d4:
	CT = m.Env.PyObject_SetItem(m, c, qi, qj)
	a = m.M
	qk = CT
	goto d5
d6:
	C6 = m.Env.PyObject_SetItem(m, c, qt, al)
	a = m.M
	qu = C6
	goto d7
d8:
	qw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < qw {
		goto bU
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = qx
	if qx != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bU:
	gJ = 167
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		b0 = c
		b1 = gJ
		b2 = l
		goto t
	}
	qy = 0
	qz = m.G1
	C7 = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[430])))
	C8 = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[465])))
	C9 = m.Env.PyDict_SetItem(m, U, C7, C8)
	a = m.M
	if C9 < qy {
		bZ = qy
		goto u
	}
	qA = 0
	qB = m.G1
	Da = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[466])))
	Db = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[459])))
	Dc = m.Env.PyDict_SetItem(m, U, Da, Db)
	a = m.M
	if Dc < qA {
		bZ = qA
		goto u
	}
	qC = 0
	qD = m.G1
	Dd = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[467])))
	De = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[459])))
	Df = m.Env.PyDict_SetItem(m, U, Dd, De)
	a = m.M
	if Df < qC {
		bZ = qC
		goto u
	}
	qE = 0
	qF = m.G1
	Dg = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[441])))
	Dh = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[446])))
	Di = m.Env.PyDict_SetItem(m, U, Dg, Dh)
	a = m.M
	if Di < qE {
		bZ = qE
		goto u
	}
	gK = 0
	bM = m.G1
	Dj = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[488])))
	Dk = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[412])))
	Dl = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[357])))
	Dm = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[489])))
	gL = Fn6268(m, bM+769280, gK, Dj, Dk, Dl, Dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gL
	if gL == gK {
		bZ = gK
		goto u
	}
	Dn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gL)
	a = m.M
	Do = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(Do)+76)) = U
	bN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bN {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bN + 1
	if bN == 1073741823 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bN
	if bN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
S:
	Dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Dq = m.G11
	Dr = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(Dr)+uint32(_consts[490])))
	qH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if Dp != Dq {
		goto d9
	}
	Ds = m.Env.PyDict_SetItem(m, c, qG, qH)
	a = m.M
	qI = Ds
ea:
	qJ = 0
	if qI < qJ {
		u = c
		v = gJ
		w = qJ
		x = l
		goto d
	}
	gM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qK = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < qK {
		goto bV
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = qL
	if qL != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
bV:
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gN
	gO = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gO
	cR = 176
	if gO == gN {
		E = gN
		F = cR
		goto f
	}
	qM = 0
	qN = m.G1
	Du = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[441])))
	Dv = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[446])))
	Dw = m.Env.PyDict_SetItem(m, gO, Du, Dv)
	a = m.M
	if Dw < qM {
		E = qM
		F = cR
		goto f
	}
	gP = 0
	bO = m.G1
	Dx = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[491])))
	Dy = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[412])))
	Dz = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[357])))
	DA = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[492])))
	am = Fn6268(m, bO+769296, gP, Dx, Dy, Dz, DA)
	a = m.M
	if am == gP {
		E = gP
		F = cR
		goto f
	}
	DB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(am)+76)) = gQ
	qO = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < qO {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(gQ))) = qO + 1
	gR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qP = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < qP {
		goto T
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = qQ
	if qQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, gR)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	DC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	DD = m.G11
	DE = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(DE)+uint32(_consts[493])))
	if DC != DD {
		goto eb
	}
	DF = m.Env.PyDict_SetItem(m, c, qR, am)
	a = m.M
	qS = DF
ec:
	qT = 0
	if qT <= qS {
		goto ed
	}
	e = am
	f = c
	g = 0
	h = cR
	i = qT
	j = l
	goto a
u:
	e = U
	f = c
	g = 0
	h = gJ
	i = bZ
	j = l
	goto a
d9:
	Dt = m.Env.PyObject_SetItem(m, c, qG, qH)
	a = m.M
	qI = Dt
	goto ea
f:
	sg = 0
	e = sg
	f = c
	g = E
	h = F
	i = sg
	j = l
	goto a
eb:
	DG = m.Env.PyObject_SetItem(m, c, qR, am)
	a = m.M
	qS = DG
	goto ec
ed:
	qU = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < qU {
		goto bW
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = qV
	if qV != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bW:
	gS = 191
	V = m.Env.PyDict_New(m)
	a = m.M
	if V == 0 {
		b0 = c
		b1 = gS
		b2 = l
		goto t
	}
	qW = 0
	qX = m.G1
	DH = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[430])))
	DI = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[465])))
	DJ = m.Env.PyDict_SetItem(m, V, DH, DI)
	a = m.M
	if DJ < qW {
		bY = qW
		goto v
	}
	qY = 0
	qZ = m.G1
	DK = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[466])))
	DL = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[459])))
	DM = m.Env.PyDict_SetItem(m, V, DK, DL)
	a = m.M
	if DM < qY {
		bY = qY
		goto v
	}
	q0 = 0
	q1 = m.G1
	DN = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[467])))
	DO = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[459])))
	DP = m.Env.PyDict_SetItem(m, V, DN, DO)
	a = m.M
	if DP < q0 {
		bY = q0
		goto v
	}
	q2 = 0
	q3 = m.G1
	DQ = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[441])))
	DR = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[446])))
	DS = m.Env.PyDict_SetItem(m, V, DQ, DR)
	a = m.M
	if DS < q2 {
		bY = q2
		goto v
	}
	gT = 0
	bP = m.G1
	DT = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[494])))
	DU = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[412])))
	DV = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[357])))
	DW = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[495])))
	gU = Fn6268(m, bP+769312, gT, DT, DU, DV, DW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gU
	if gU == gT {
		bY = gT
		goto v
	}
	DX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gU)
	a = m.M
	DY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(DY)+76)) = V
	bQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bQ {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bQ + 1
	if bQ == 1073741823 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bQ
	if bQ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
U:
	DZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D0 = m.G11
	D1 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(D1)+uint32(_consts[496])))
	q5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if DZ != D0 {
		goto ee
	}
	D2 = m.Env.PyDict_SetItem(m, c, q4, q5)
	a = m.M
	q6 = D2
ef:
	q7 = 0
	if q6 < q7 {
		E = q7
		F = gS
		goto f
	}
	gV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	q8 = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < q8 {
		goto bX
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = q9
	if q9 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
bX:
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gW
	gX = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gX
	aM = 194
	if gX == gW {
		E = gW
		F = aM
		goto f
	}
	ra = 0
	rb = m.G1
	D4 = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[430])))
	D5 = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[465])))
	D6 = m.Env.PyDict_SetItem(m, gX, D4, D5)
	a = m.M
	if D6 < ra {
		E = ra
		F = aM
		goto f
	}
	rc = m.G1
	rd = 0
	D7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	D8 = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[466])))
	D9 = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[459])))
	Ea = m.Env.PyDict_SetItem(m, D7, D8, D9)
	a = m.M
	if Ea < rd {
		E = rd
		F = aM
		goto f
	}
	re = m.G1
	rf = 0
	Eb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Ec = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[467])))
	Ed = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[459])))
	Ee = m.Env.PyDict_SetItem(m, Eb, Ec, Ed)
	a = m.M
	if Ee < rf {
		E = rf
		F = aM
		goto f
	}
	rg = m.G1
	rh = 0
	Ef = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Eg = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[441])))
	Eh = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[446])))
	Ei = m.Env.PyDict_SetItem(m, Ef, Eg, Eh)
	a = m.M
	if Ei < rh {
		E = rh
		F = aM
		goto f
	}
	gY = 0
	bR = m.G1
	Ej = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[497])))
	Ek = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[412])))
	El = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[357])))
	Em = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[498])))
	an = Fn6268(m, bR+769328, gY, Ej, Ek, El, Em)
	a = m.M
	if an == gY {
		E = gY
		F = aM
		goto f
	}
	En = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(an)+76)) = gZ
	ri = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < ri {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(gZ))) = ri + 1
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	rj = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < rj {
		goto V
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = rk
	if rk != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	Eo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ep = m.G11
	Eq = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(Eq)+uint32(_consts[499])))
	if Eo != Ep {
		goto eg
	}
	Er = m.Env.PyDict_SetItem(m, c, rl, an)
	a = m.M
	rm = Er
eh:
	rn = 0
	if rn <= rm {
		goto ei
	}
	e = an
	f = c
	g = 0
	h = aM
	i = rn
	j = l
	goto a
v:
	e = V
	f = c
	g = 0
	h = gS
	i = bY
	j = l
	goto a
ee:
	D3 = m.Env.PyObject_SetItem(m, c, q4, q5)
	a = m.M
	q6 = D3
	goto ef
eg:
	Es = m.Env.PyObject_SetItem(m, c, rl, an)
	a = m.M
	rm = Es
	goto eh
ei:
	ro = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ro {
		goto bY
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = rp
	if rp != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bY:
	g1 = 197
	at = m.Env.PyDict_New(m)
	a = m.M
	if at == 0 {
		b0 = c
		b1 = g1
		b2 = l
		goto t
	}
	rq = 0
	rr = m.G1
	Et = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[441])))
	Eu = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[446])))
	Ev = m.Env.PyDict_SetItem(m, at, Et, Eu)
	a = m.M
	if Ev < rq {
		sf = rq
		goto bZ
	}
	g2 = 0
	bS = m.G1
	Ew = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[500])))
	Ex = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[412])))
	Ey = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[357])))
	Ez = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[501])))
	g3 = Fn6268(m, bS+769344, g2, Ew, Ex, Ey, Ez)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g3
	if g3 == g2 {
		sf = g2
		goto bZ
	}
	EA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g3)
	a = m.M
	EB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(EB)+76)) = at
	bT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bT {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bT + 1
	if bT == 1073741823 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bT
	if bT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
W:
	EC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ED = m.G11
	EE = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(EE)+uint32(_consts[502])))
	rt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if EC != ED {
		goto ej
	}
	EF = m.Env.PyDict_SetItem(m, c, rs, rt)
	a = m.M
	ru = EF
ek:
	rv = 0
	if ru < rv {
		E = rv
		F = g1
		goto f
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	rw = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < rw {
		goto b0
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = rx
	if rx != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
b0:
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g5
	g6 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g6
	cS = 205
	if g6 == g5 {
		E = g5
		F = cS
		goto f
	}
	ry = 0
	rz = m.G1
	EH = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[441])))
	EI = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[446])))
	EJ = m.Env.PyDict_SetItem(m, g6, EH, EI)
	a = m.M
	if EJ < ry {
		E = ry
		F = cS
		goto f
	}
	g7 = 0
	bU = m.G1
	EK = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[503])))
	EL = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[412])))
	EM = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[357])))
	EN = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[504])))
	ao = Fn6268(m, bU+769360, g7, EK, EL, EM, EN)
	a = m.M
	if ao == g7 {
		E = g7
		F = cS
		goto f
	}
	EO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(ao)+76)) = g8
	rA = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < rA {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(g8))) = rA + 1
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	rB = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < rB {
		goto X
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = rC
	if rC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	EP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	EQ = m.G11
	ER = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(ER)+uint32(_consts[505])))
	if EP != EQ {
		goto el
	}
	ES = m.Env.PyDict_SetItem(m, c, rD, ao)
	a = m.M
	rE = ES
em:
	rF = 0
	if rF <= rE {
		goto en
	}
	e = ao
	f = c
	g = 0
	h = cS
	i = rF
	j = l
	goto a
bZ:
	e = at
	f = c
	g = 0
	h = g1
	i = sf
	j = l
	goto a
ej:
	EG = m.Env.PyObject_SetItem(m, c, rs, rt)
	a = m.M
	ru = EG
	goto ek
el:
	ET = m.Env.PyObject_SetItem(m, c, rD, ao)
	a = m.M
	rE = ET
	goto em
en:
	rG = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < rG {
		goto b1
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = rH
	if rH != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
b1:
	ha = 230
	au = m.Env.PyDict_New(m)
	a = m.M
	if au == 0 {
		b0 = c
		b1 = ha
		b2 = l
		goto t
	}
	rI = 0
	rJ = m.G1
	EU = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[441])))
	EV = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[446])))
	EW = m.Env.PyDict_SetItem(m, au, EU, EV)
	a = m.M
	if EW < rI {
		se = rI
		goto b2
	}
	hb = 0
	bV = m.G1
	EX = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[506])))
	EY = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[412])))
	EZ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[357])))
	E0 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[507])))
	hc = Fn6268(m, bV+769376, hb, EX, EY, EZ, E0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hc
	if hc == hb {
		se = hb
		goto b2
	}
	E1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hc)
	a = m.M
	E2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(E2)+76)) = au
	bW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bW {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bW + 1
	if bW == 1073741823 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bW
	if bW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
Y:
	E3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E4 = m.G11
	E5 = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(E5)+uint32(_consts[508])))
	rL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if E3 != E4 {
		goto eo
	}
	E6 = m.Env.PyDict_SetItem(m, c, rK, rL)
	a = m.M
	rM = E6
ep:
	rN = 0
	if rM < rN {
		E = rN
		F = ha
		goto f
	}
	hd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	rO = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < rO {
		goto b3
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = rP
	if rP != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
b3:
	he = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = he
	hf = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hf
	cT = 233
	if hf == he {
		E = he
		F = cT
		goto f
	}
	hg = 0
	rQ = m.G1
	E8 = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[441])))
	E9 = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[390])))
	Fa = m.Env.PyDict_SetItem(m, hf, E8, E9)
	a = m.M
	if Fa < hg {
		z = c
		A = cT
		B = hg
		C = l
		goto e
	}
	bX = m.G1
	Fb = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[509])))
	Fc = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[412])))
	Fd = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[357])))
	Fe = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[510])))
	ap = Fn6268(m, bX+769392, 8, Fb, Fc, Fd, Fe)
	a = m.M
	if ap == 0 {
		u = c
		v = cT
		w = hg
		x = l
		goto d
	}
	Ff = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(ap)+76)) = hh
	rR = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < rR {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(hh))) = rR + 1
	hi = *(*int32)(unsafe.Add(a, uint32(b)+44))
	rS = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < rS {
		goto Z
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = rT
	if rT != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	Fg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fh = m.G11
	Fi = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(Fi)+uint32(_consts[479])))
	if Fg != Fh {
		goto eq
	}
	Fj = m.Env.PyDict_SetItem(m, c, rU, ap)
	a = m.M
	rV = Fj
er:
	rW = 0
	if rW <= rV {
		goto es
	}
	e = ap
	f = c
	g = 0
	h = cT
	i = rW
	j = l
	goto a
b2:
	e = au
	f = c
	g = 0
	h = ha
	i = se
	j = l
	goto a
eo:
	E7 = m.Env.PyObject_SetItem(m, c, rK, rL)
	a = m.M
	rM = E7
	goto ep
eq:
	Fk = m.Env.PyObject_SetItem(m, c, rU, ap)
	a = m.M
	rV = Fk
	goto er
es:
	rX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < rX {
		goto b4
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = rY
	if rY != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
b4:
	rZ = m.G1
	Fl = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[360])))
	Fm = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[480])))
	Fn = m.G8
	aN = Fn6266(m, Fn, Fm, Fl, c)
	a = m.M
	if aN != 0 {
		goto et
	}
	r0 = 0
	r3 = r0
	r4 = r0
eu:
	e = r3
	f = c
	g = 0
	h = 133
	i = r4
	j = l
	goto a
ev:
	r5 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < r5 {
		goto b5
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = r6
	if r6 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
b5:
	r7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r7 {
		goto b6
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r8
	if r8 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b6:
	a7 = m.Env.PyDict_New(m)
	a = m.M
	if a7 != 0 {
		goto ew
	}
	r9 = 0
	hu = r9
	hv = r9
	hw = 1
	goto ak
et:
	Fo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	r1 = 0
	r2 = m.G1
	Fp = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[357])))
	Fq = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[480])))
	Fr = m.Env.PyDict_SetItem(m, Fp, Fq, aN)
	a = m.M
	if r1 <= Fr {
		goto ev
	}
	r3 = aN
	r4 = r1
	goto eu
ew:
	sa = 0
	sb = m.G1
	Fs = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[357])))
	Ft = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[511])))
	Fu = m.Env.PyDict_SetItem(m, Fs, Ft, a7)
	a = m.M
	if !(sa <= Fu) {
		sC = 0
		sD = a7
		sE = 1
		sF = sa
		goto cC
	}
	sc = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < sc {
		goto k
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = sd
	if sd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	goto k
ca:
	FC = m.Env.PyErr_Occurred(m)
	a = m.M
	if FC != 0 {
		goto k
	}
	FD = m.G1
	FE = m.G3
	FF = *(*int32)(unsafe.Add(a, uint32(FE)))
	m.Env.PyErr_SetString(m, FF, FD+14831)
	a = m.M
	goto k
cc:
	s1 = 0
	goto cd
}
