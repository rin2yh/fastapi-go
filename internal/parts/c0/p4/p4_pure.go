//go:build !arm64 && !amd64

package p4

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p3"
	"unsafe"
)

func Fn1911(m *base.Module, l0 int32) int32 {
	a := m.M
	var bA, Gu, b, Gv, nV, Gw, Gx, Gy, nW, nX, eS, au, nY, nZ, n0, n1 int32
	var n2, n3, gt, Gz, GA, GB, GC, gu, n4, gv, n5, GD, gw, GE, gx, gy int32
	var GF, n6, gz, n7, n8, gA, n9, oa, gB, N, cb, ob, oc, gC, GG, GH int32
	var bK, eT, bB, GI, GJ, od, oe, GK, of, og, gD, cc, GL, GM, gE, eU int32
	var gF, gG, eV, eW, gH, gI, eX, gJ, GN, GO, oh, oi, eY, GP, eZ, oj int32
	var ok, GQ, ol, om, gK, e0, on, GR, oo, op, gL, oq, or, os, ot, ou int32
	var gM, cd, GS, GT, GU, ov, GV, ow, GW, ox, GX, oy, gN, GY, oz, bL int32
	var GZ, oA, G4, oB, Ha, oC, Hb, oD, Hc, oE, oF, Hd, He, oG, ce, oH int32
	var oI, oJ, oK, Hf, Hg, gO, Hh, Hi, Hj, oL, gP, oM, oN, oO, oP, oQ int32
	var Hk, gQ, Hl, oR, Hm, cf, cg, oS, oT, oU, oV, oW, Hn, oX, Ho, Hp int32
	var Hq, gR, oY, Hr, oZ, Hs, Ht, Hu, o0, gS, Hv, Hw, Hx, Hy, gT, Hz int32
	var HA, o1, o2, HB, HC, o3, HD, o4, HE, o5, HF, o6, HG, o7, HH, o8 int32
	var HI, o9, HJ, pa, HK, pb, HL, pc, HM, pd, HN, pe, HO, pf, HP, pg int32
	var HQ, ph, HR, pi, HS, pj, HT, pk, HU, pl, HV, pm, HW, pn, HX, po int32
	var HY, pp, HZ, pq, H0, pr, H1, ps, H2, pt, H3, pu, H4, pv, H5, pw int32
	var H6, px, H7, py, H8, pz, H9, pA, Ia, pB, Ib, pC, Ic, pD, Id, pE int32
	var Ie, pF, If, pG, Ig, pH, Ih, pI, o, Ii, pJ, Ij, Ik, ch, e1, pK int32
	var Il, Im, In, gU, pL, pM, bM, Io, Ip, e2, pN, Iq, Ir, Is, gV, pO int32
	var pP, bN, It, Iu, e3, pQ, Iv, Iw, Ix, gW, pR, pS, bO, Iy, Iz, e4 int32
	var pT, IA, IB, IC, gX, pU, pV, bP, ID, IE, e5, pW, IF, IG, IH, gY int32
	var pX, pY, ci, II, IJ, e6, gZ, pZ, IK, IL, IM, g0, g1, p0, p1, cj int32
	var IN, IO, e7, g2, p2, IP, IQ, IR, g3, g4, p3, p4, ck, IS, IT, e8 int32
	var g5, p5, IU, IV, IW, g6, g7, p6, p7, cl, IX, IY, e9, g8, p8, IZ int32
	var I0, I1, g9, ha, p9, qa, cm, I2, I3, fa, hb, qb, I4, I5, I6, hc int32
	var hd, qc, qd, cn, I7, I8, fb, he, qe, I9, Ja, Jb, hf, hg, qf, qg int32
	var co, Jc, Jd, fc, hh, qh, Je, Jf, Jg, hi, hj, qi, qj, cp, Jh, Ji int32
	var fd, hk, qk, Jj, Jk, Jl, hl, hm, ql, qm, cq, Jm, Jn, fe, hn, qn int32
	var Jo, Jp, Jq, ho, hp, qo, qp, cr, Jr, Js, ff, hq, qq, Jt, Ju, Jv int32
	var hr, hs, qr, qs, cs, Jw, Jx, fg, ht, qt, Jy, Jz, JA, hu, hv, qu int32
	var qv, ct, JB, JC, fh, hw, qw, JD, JE, JF, hx, hy, qx, qy, cu, JG int32
	var JH, fi, hz, qz, JI, JJ, JK, hA, hB, qA, qB, bQ, cv, JL, JM, hC int32
	var qC, JN, JO, JP, hD, qD, qE, hE, JQ, JR, JS, JT, JU, JV, JW, fj int32
	var JX, JY, JZ, J0, qF, J1, J2, J3, hF, J4, hG, J5, J6, J7, J8, J9 int32
	var hH, Ka, cw, Kb, Kc, fk, hI, hJ, Kd, qG, bR, fl, Ke, Kf, Kg, qH int32
	var qI, hK, hL, qJ, qK, qL, hM, Kh, cx, Ki, Kj, fm, hN, Kk, qM, bS int32
	var fn, Kl, Km, Kn, qN, qO, hO, hP, qP, qQ, qR, hQ, Ko, cy, Kp, Kq int32
	var fo, hR, Kr, qS, bT, fp, Ks, Kt, Ku, qT, qU, hS, hT, qV, qW, qX int32
	var hU, Kv, cz, Kw, Kx, fq, hV, Ky, qY, bU, fr, Kz, KA, KB, qZ, q0 int32
	var hW, hX, q1, q2, q3, hY, KC, cA, KD, KE, fs, hZ, KF, q4, bV, ft int32
	var KG, KH, KI, q5, q6, h0, h1, q7, q8, q9, h2, KJ, cB, KK, KL, fu int32
	var h3, KM, ra, bW, fv, KN, KO, KP, rb, rc, h4, h5, rd, re, rf, h6 int32
	var KQ, cC, KR, KS, fw, h7, KT, rg, bX, fx, KU, KV, KW, rh, ri, h8 int32
	var h9, rj, rk, rl, ia, KX, cD, KY, KZ, fy, ib, K0, rm, bY, fz, K1 int32
	var K2, K3, rn, ro, ic, id, rp, rq, rr, ie, K4, cE, K5, K6, fA, ig int32
	var K7, rs, bZ, fB, K8, K9, La, rt, ru, ih, ii, rv, rw, rx, ij, Lb int32
	var cF, Lc, Ld, fC, ik, Le, ry, b0, fD, Lf, Lg, Lh, rz, rA, il, im int32
	var rB, rC, rD, in, Li, cG, Lj, Lk, fE, io, Ll, rE, b1, fF, Lm, Ln int32
	var Lo, rF, rG, ip, iq, rH, rI, rJ, ir, Lp, cH, Lq, Lr, fG, is, Ls int32
	var rK, b2, fH, Lt, Lu, Lv, rL, rM, it, iu, rN, rO, rP, iv, Lw, p int32
	var Lx, Ly, fI, iw, Lz, rQ, b3, LA, LB, LC, rR, rS, rT, ix, rU, rV int32
	var rW, iy, LD, LE, LF, LG, rX, iz, LH, LI, LJ, LK, fJ, iA, LL, LM int32
	var LN, LO, LP, LQ, iB, iC, LR, LS, rY, iD, rZ, r0, LT, LU, cI, r1 int32
	var r2, LV, LW, LX, iE, r3, r4, iF, iG, LY, LZ, L0, L3, cJ, r5, L4 int32
	var L6, Ma, Mb, iH, iI, Mc, r6, Md, Me, Mf, Mg, iJ, iK, r7, r8, iL int32
	var cK, Mh, Mi, Mj, Mk, iM, iN, Ml, r9, Mm, Mn, Mo, Mp, iO, iP, sa int32
	var sb, iQ, cL, Mq, Mr, Ms, Mt, iR, iS, Mu, sc, Mv, Mw, Mx, My, iT int32
	var iU, sd, se, iV, cM, Mz, MA, MB, MC, iW, iX, MD, ME, sf, iY, sg int32
	var MF, sh, si, MG, MH, MI, iZ, i0, sj, sk, i1, cN, MJ, MK, ML, MM int32
	var i2, i3, MN, MO, sl, i4, sm, MP, sn, so, MQ, MR, MS, i5, i6, sp int32
	var sq, i7, cO, MT, MU, MV, MW, i8, i9, MX, sr, MY, MZ, M0, M1, ja int32
	var jb, ss, st, fK, M2, M3, jc, su, M4, M5, sv, sw, jd, sx, sy, sz int32
	var je, sA, sB, sC, sD, sE, M6, jf, jg, M7, sF, M8, M9, Na, Nb, jh int32
	var ji, sG, sH, sI, sJ, Nc, jj, jk, Nd, sK, Ne, Nf, Ng, Nh, jl, jm int32
	var sL, sM, sN, jn, cP, Ni, Nj, Nk, Nl, jo, jp, Nm, sO, Nn, No, Np int32
	var Nq, jq, jr, sP, sQ, fL, Nr, Ns, cQ, js, Nt, sR, Nu, sS, Nv, Nw int32
	var bC, jt, sT, sU, cR, sV, sW, sX, sY, bD, sZ, s0, s1, s2, Nx, bE int32
	var J, fM, ju, s3, Ny, s4, Nz, k, NA, jv, s5, NB, NC, ND, fN, s6 int32
	var s7, cS, cT, NE, NF, NG, NH, jw, NI, NJ, NK, NL, s8, s9, NM, NN int32
	var ta, tb, jx, tc, td, fO, cU, NO, NP, NQ, NR, jy, NS, NT, NU, NV int32
	var te, tf, NW, NX, tg, th, jz, ti, tj, cV, cW, NY, NZ, N0, N1, jA int32
	var N2, N3, N4, N5, tk, tl, N6, N7, tm, tn, jB, to, tp, fP, cX, N8 int32
	var N9, Oa, Ob, jC, Oc, Od, Oe, Of, tq, tr, Og, Oh, ts, tt, jD, tu int32
	var tv, cY, cZ, Oi, Oj, Ok, Ol, jE, Om, On, Oo, Op, tw, tx, Oq, Or int32
	var ty, tz, jF, tA, tB, c0, c1, Os, Ot, Ou, Ov, jG, Ow, Ox, Oy, Oz int32
	var tC, tD, OA, OB, tE, tF, jH, tG, tH, c2, c3, OC, OD, OE, OF, jI int32
	var OG, OH, OI, OJ, tI, tJ, OK, OL, tK, tL, jJ, tM, tN, c4, c5, OM int32
	var ON, OO, OP, jK, OQ, OR, OS, OT, tO, tP, OU, OV, tQ, tR, jL, tS int32
	var tT, fQ, c6, OW, OX, OY, OZ, jM, O0, O1, O2, O3, tU, tV, O4, O5 int32
	var tW, tX, jN, tY, tZ, jO, O6, O7, O8, jP, O9, t0, t1, Pa, Pb, Pc int32
	var Pd, jQ, t2, t3, t4, t5, t6, t7, t8, jR, t9, ua, Pe, Pf, c7, ub int32
	var uc, Pg, ud, Ph, ue, Pi, Pj, bF, jS, uf, ug, uh, ui, uj, uk, ul int32
	var bG, um, fR, fS, jT, l, un, uo, up, bH, uq, ur, Pk, jU, jV, us int32
	var Pl, Pm, Pn, fT, ut, uu, fU, c8, Po, Pp, Pq, Pr, jW, Ps, Pt, Pu int32
	var jX, uv, jY, Pv, Pw, Px, uw, ux, Py, Pz, uy, uz, jZ, uA, uB, fV int32
	var c9, PA, PB, PC, PD, j0, PE, j1, PF, PG, PH, uC, uD, PI, PJ, uE int32
	var uF, j2, uG, uH, fW, da, PK, PL, PM, PN, j3, PO, j4, PP, PQ, PR int32
	var uI, uJ, PS, PT, uK, uL, j5, uM, uN, fX, db, PU, PV, PW, PX, j6 int32
	var PY, j7, PZ, P0, P1, uO, uP, P2, P3, uQ, uR, j8, uS, uT, fY, dc int32
	var P4, P5, P6, P7, j9, P8, ka, P9, Qa, Qb, uU, uV, Qc, Qd, uW, uX int32
	var kb, uY, uZ, fZ, dd, Qe, Qf, Qg, Qh, kc, Qi, kd, Qj, Qk, Ql, u0 int32
	var u1, Qm, Qn, u2, u3, ke, u4, u5, f0, de, Qo, Qp, Qq, Qr, kf, Qs int32
	var kg, Qt, Qu, Qv, u6, u7, Qw, Qx, u8, u9, kh, va, vb, f1, df, Qy int32
	var Qz, QA, QB, ki, QC, kj, QD, QE, QF, vc, vd, QG, QH, ve, vf, f2 int32
	var kk, vg, vh, dg, kl, dh, QI, QJ, QK, QL, b4, QM, km, QN, QO, vi int32
	var vj, vk, QP, f3, kn, QQ, QR, QS, vl, QT, QU, vm, vn, ko, vo, vp int32
	var f4, di, QV, QW, QX, QY, kp, QZ, kq, Q0, Q1, Q2, vq, vr, Q3, Q4 int32
	var vs, vt, kr, vu, vv, f5, dj, Q5, Q6, Q7, Q8, ks, Q9, kt, Ra, Rb int32
	var Rc, vw, vx, Rd, Re, vy, vz, ku, vA, vB, f6, dk, Rf, Rg, Rh, Ri int32
	var kv, Rj, kw, Rk, Rl, Rm, vC, vD, Rn, Ro, vE, vF, kx, vG, vH, ky int32
	var dl, Rp, Rq, Rr, Rs, kz, Rt, kA, Ru, Rv, Rw, vI, vJ, Rx, Ry, vK int32
	var vL, kB, vM, vN, kC, dm, Rz, RA, RB, RC, kD, RD, kE, RE, RF, RG int32
	var vO, vP, RH, RI, vQ, vR, kF, vS, vT, kG, dn, RJ, RK, RL, RM, kH int32
	var RN, kI, RO, RP, RQ, vU, vV, RR, RS, vW, vX, kJ, vY, vZ, v0, RT int32
	var RU, RV, kK, RW, v1, kL, v2, RX, RY, RZ, R0, kM, v3, v4, kN, v5 int32
	var v6, v7, v8, do, v9, wa, f7, R1, R2, av, R3, wb, R4, wc, R5, R6 int32
	var bI, wd, we, f8, u, wf, wg, wh, wi, wj, wk, R7, kO, wl, R8, wm int32
	var R9, kP, Sa, wn, Sb, Sc, wo, wp, h, wq, dp, kQ, Sd, Se, Sf, Sg int32
	var aw, Sh, kR, Si, Sj, Sk, wr, Sl, Sm, ws, wt, wu, wv, ww, dq, kS int32
	var Sn, So, Sp, Sq, ax, Sr, kT, Ss, St, Su, wx, Sv, Sw, wy, wz, wA int32
	var wB, wC, dr, kU, Sx, Sy, Sz, SA, ay, SB, kV, SC, SD, SE, wD, SF int32
	var SG, wE, wF, wG, wH, wI, ds, kW, SH, SI, SJ, SK, az, SL, kX, SM int32
	var SN, SO, wJ, SP, SQ, wK, wL, wM, wN, wO, dt, kY, SR, SS, ST, SU int32
	var aA, SV, kZ, SW, SX, SY, wP, SZ, S0, wQ, wR, wS, wT, wU, du, k0 int32
	var S1, S2, S3, S4, aB, S5, k1, S6, S7, S8, wV, S9, Ta, wW, wX, wY int32
	var wZ, k2, ac, w0, Tb, Tc, Td, Te, w1, Tf, Tg, Th, Ti, f9, dv, Tj int32
	var Tk, Tl, Tm, U, Tn, To, k3, w2, dw, k4, Tp, Tq, Tr, w3, Ts, Tt int32
	var w4, w5, w6, w7, k5, H, Tu, Tv, Tw, Tx, Ty, Tz, TA, TB, TC, TD int32
	var TE, TF, TG, TH, TI, TJ, TK, TL, TM, TN, TO, TP, TQ, TR, TS, TT int32
	var TU, TV, TW, TX, TY, TZ, dx, k6, T1, T2, T3, T4, V, T5, T6, k7 int32
	var w8, dy, k8, T7, T8, T9, w9, Ua, Ub, xa, xb, xc, xd, xe, dz, k9 int32
	var Uc, Ud, Ue, Uf, ad, Ug, Uh, la, xf, lb, Ui, Uj, Uk, xg, Ul, Um int32
	var xh, xi, xj, xk, xl, dA, lc, Un, Uo, Up, Uq, ae, Ur, Us, ld, xm int32
	var le, Ut, Uu, Uv, xn, Uw, Ux, xo, xp, xq, xr, xs, dB, lf, Uy, Uz int32
	var UA, UB, af, UC, UD, lg, xt, lh, UE, UF, UG, xu, UH, UI, xv, xw int32
	var xx, xy, xz, dC, UJ, xA, UK, UL, UM, ag, UN, UO, li, xB, lj, UP int32
	var UQ, UR, xC, US, UT, xD, xE, xF, xG, xH, dD, lk, UU, UV, UW, UX int32
	var aC, UY, ll, UZ, U0, U1, xI, U2, U3, xJ, xK, xL, xM, xN, dE, lm int32
	var U4, U5, U6, U7, aD, U8, ln, U9, Va, Vb, xO, Vc, Vd, xP, xQ, xR int32
	var xS, xT, dF, lo, Ve, Vf, Vg, Vh, aE, Vi, lp, Vj, Vk, Vl, xU, Vm int32
	var Vn, xV, xW, xX, xY, xZ, dG, lq, Vo, Vp, Vq, Vr, aF, Vs, lr, Vt int32
	var Vu, Vv, x0, Vw, Vx, x1, x2, x3, x4, x5, dH, ls, Vy, Vz, VA, VB int32
	var aG, VC, lt, VD, VE, VF, x6, VG, VH, x7, x8, x9, ya, yb, dI, lu int32
	var VI, VJ, VK, VL, aH, VM, lv, VN, VO, VP, yc, VQ, VR, yd, ye, yf int32
	var yg, yh, dJ, VS, yi, VT, VU, VV, aI, VW, lw, VX, VY, VZ, yj, V0 int32
	var V1, yk, yl, ym, yn, yo, dK, V2, yp, V3, V4, V5, ah, V6, V7, lx int32
	var yq, ly, V8, V9, Wa, yr, Wb, Wc, ys, yt, yu, yv, yw, dL, lz, Wd int32
	var We, Wf, Wg, aJ, Wh, lA, Wi, Wj, Wk, yx, Wl, Wm, yy, yz, yA, yB int32
	var yC, dM, lB, Wn, Wo, Wp, Wq, aK, Wr, lC, Ws, Wt, Wu, yD, Wv, Ww int32
	var yE, yF, yG, yH, yI, dN, lD, Wx, Wy, Wz, WA, aL, WB, lE, WC, WD int32
	var WE, yJ, WF, WG, yK, yL, yM, yN, yO, dO, lF, WH, WI, WJ, WK, aM int32
	var WL, lG, WM, WN, WO, yP, WP, WQ, yQ, yR, yS, yT, yU, dP, lH, WR int32
	var WS, WT, WU, aN, WV, lI, WW, WX, WY, yV, WZ, W0, yW, yX, yY, yZ int32
	var y0, dQ, lJ, W1, W2, W3, W4, aO, W5, lK, W6, W7, W8, y1, W9, Xa int32
	var y2, y3, y4, y5, y6, dR, lL, Xb, Xc, Xd, Xe, aP, Xf, lM, Xg, Xh int32
	var Xi, y7, Xj, Xk, y8, y9, za, zb, zc, dS, lN, Xl, Xm, Xn, Xo, aQ int32
	var Xp, lO, Xq, Xr, Xs, zd, Xt, Xu, ze, zf, zg, zh, zi, dT, lP, Xv int32
	var Xw, Xx, Xy, aR, Xz, lQ, XA, XB, XC, zj, XD, XE, zk, zl, zm, zn int32
	var lR, dU, lS, XF, XG, XH, XI, P, XJ, ga, XK, XL, zo, XM, XN, aS int32
	var XO, zp, XP, zq, XQ, XR, lT, zr, zs, XS, XT, lU, XU, XV, XW, zt int32
	var XX, XY, zu, zv, zw, zx, zy, dV, lV, XZ, X0, X1, X2, aT, X3, lW int32
	var X4, X5, X6, zz, X7, X8, zA, zB, zC, zD, zE, dW, lX, X9, Ya, Yb int32
	var Yc, aU, Yd, lY, Ye, Yf, Yg, zF, Yh, Yi, zG, zH, zI, zJ, lZ, aV int32
	var zK, Yj, Yk, Yl, Ym, gb, dX, Yn, Yo, Yp, Yq, ai, Yr, dY, l1, Ys int32
	var Yt, Yu, zL, Yv, Yw, zM, zN, zO, zP, l2, aW, Yx, Yy, Yz, YA, dZ int32
	var l3, YB, YC, YD, YE, aj, YF, d0, l4, YG, YH, YI, zQ, YJ, YK, zR int32
	var zS, zT, zU, l5, aX, zV, YL, YM, YN, YO, gc, d1, YP, YQ, YR, YS int32
	var ak, YT, d2, l6, YU, YV, YW, zW, YX, YY, zX, zY, zZ, z0, z1, d3 int32
	var l7, YZ, Y0, Y1, Y2, aY, Y3, l8, Y4, Y5, Y6, z2, Y7, Y8, z3, z4 int32
	var z5, z6, z7, d4, l9, Y9, Za, Zb, Zc, aZ, Zd, ma, Ze, Zf, Zg, z8 int32
	var Zh, Zi, z9, Aa, Ab, Ac, Ad, d5, mb, Zj, Zk, Zl, Zm, a0, Zn, mc int32
	var Zo, Zp, Zq, Ae, Zr, Zs, Af, Ag, Ah, Ai, md, a1, Zt, Zu, Zv, Zw int32
	var d6, me, Zx, Zy, Zz, ZA, al, ZB, d7, mf, ZC, ZD, ZE, Aj, ZF, ZG int32
	var Ak, Al, Am, An, Ao, d8, mg, ZH, ZI, ZJ, ZK, a2, ZL, mh, ZM, ZN int32
	var ZO, Ap, ZP, ZQ, Aq, Ar, As, At, Au, d9, mi, ZR, ZS, ZT, ZU, a3 int32
	var ZV, mj, ZW, ZX, ZY, Av, ZZ, Z0, Aw, Ax, Ay, Az, AA, ea, mk, Z1 int32
	var Z2, Z3, Z4, a4, Z5, ml, Z6, Z7, Z8, AB, Z9, aaa, AC, AD, AE, AF int32
	var mm, S, AG, AH, aab, aac, aad, AI, AJ, aae, aaf, aag, AK, AL, aah, aai int32
	var aaj, AM, AN, aak, aal, aam, mn, eb, aan, aao, aap, aaq, am, aar, ec, mo int32
	var aas, aat, aau, AO, aav, aaw, AP, AQ, AR, AS, ed, aax, aay, aaz, aaA, an int32
	var mp, aaB, aaC, mq, AT, mr, aaD, aaE, aaF, AU, aaG, aaH, AV, AW, AX, AY int32
	var ms, a5, aaI, aaJ, aaK, aaL, ee, aaM, AZ, aaN, aaO, aaP, W, aaQ, aaR, mt int32
	var A0, ef, mu, aaS, aaT, aaU, A1, aaV, aaW, A2, A3, A4, A5, A6, eg, aaX int32
	var A7, aaY, aaZ, aa0, a6, aa1, mv, aa2, aa3, aa4, A8, aa5, aa6, A9, Ba, Bb int32
	var Bc, Bd, eh, aa7, Be, aa8, aa9, aba, a7, abb, mw, abc, abd, abe, Bf, abf int32
	var abg, Bg, Bh, Bi, Bj, Bk, ei, mx, abh, abi, abj, abk, a8, abl, my, abm int32
	var abn, abo, Bl, abp, abq, Bm, Bn, Bo, Bp, Bq, ej, abr, Br, abs, abt, abu int32
	var ao, abv, abw, mz, Bs, mA, abx, aby, abz, Bt, abA, abB, Bu, Bv, Bw, Bx int32
	var mB, t, By, abC, abD, abE, abF, Bz, BA, abG, abH, abI, BB, BC, abJ, abK int32
	var abL, BD, BE, abM, abN, abO, BF, abP, abQ, abR, abS, BG, abT, abU, abV, abW int32
	var BH, abX, abY, abZ, ab0, BI, ab1, ab2, ab3, ab4, BJ, ab5, ab6, ab7, ab8, BK int32
	var ab9, aca, acb, acc, BL, acd, ace, acf, acg, BM, ach, aci, acj, ack, mC, ek int32
	var acl, acm, acn, aco, X, acp, acq, mD, BN, el, mE, acr, acs, act, BO, acu int32
	var acv, BP, BQ, BR, BS, em, acw, acx, acy, acz, ap, mF, acA, acB, mG, BT int32
	var mH, acC, acD, acE, BU, acF, acG, BV, BW, BX, BY, mI, a9, acH, acI, acJ int32
	var acK, en, acL, BZ, acM, acN, acO, Y, acP, acQ, mJ, B0, eo, mK, acR, acS int32
	var acT, B1, acU, acV, B2, B3, B4, B5, B6, ep, acW, B7, acX, acY, acZ, ba int32
	var ac0, mL, ac1, ac2, ac3, B8, ac4, ac5, B9, Ca, Cb, Cc, Cd, eq, ac6, Ce int32
	var ac7, ac8, ac9, bb, ada, mM, adb, adc, add, Cf, ade, adf, Cg, Ch, Ci, Cj int32
	var mN, T, Ck, adg, adh, adi, adj, Cl, adk, adl, adm, adn, Cm, ado, adp, adq int32
	var adr, Cn, ads, adt, adu, adv, mO, er, adw, adx, ady, adz, aq, adA, es, mP int32
	var adB, adC, adD, Co, adE, adF, Cp, Cq, Cr, Cs, gd, K, Ct, adG, adH, adI int32
	var Cu, Cv, adJ, adK, adL, Cw, adM, adN, adO, adP, adQ, adR, adS, adT, adU, adV int32
	var adW, adX, adY, adZ, ad0, et, ad1, Cx, ad2, ad3, ad4, Z, ad5, ad6, mQ, Cy int32
	var eu, mR, ad7, ad8, ad9, Cz, aea, aeb, CA, CB, CC, CD, ev, aec, CE, aed int32
	var aee, aef, Q, aeg, aeh, aei, CF, CG, aej, aek, bc, ael, CH, aem, CI, aen int32
	var aeo, mS, CJ, CK, aep, aeq, mT, aer, aes, aet, CL, aeu, aev, CM, CN, CO int32
	var CP, ew, aew, CQ, aex, aey, aez, bd, aeA, mU, aeB, aeC, aeD, CR, aeE, aeF int32
	var CS, CT, CU, CV, ex, aeG, CW, aeH, aeI, aeJ, I, aeK, aeL, aeM, CX, CY int32
	var aeN, aeO, be, CZ, aeP, C0, aeQ, C1, aeR, aeS, mV, C2, C3, aeT, aeU, aeV int32
	var bf, aeW, C4, aeX, C5, aeY, aeZ, mW, C6, C7, ae0, ae1, mX, ae2, ae3, ae4 int32
	var C8, ae5, ae6, C9, Da, Db, mY, aa, ae7, ae8, ae9, afa, afb, afc, afd, afe int32
	var aff, afg, afh, afi, ey, afj, Dc, afk, afl, afm, ar, afn, ez, mZ, afo, afp int32
	var afq, Dd, afr, afs, De, Df, Dg, Dh, eA, aft, afu, afv, afw, bg, m0, afx int32
	var m1, afy, afz, afA, Di, afB, afC, Dj, Dk, Dl, Dm, eB, afD, afE, afF, afG int32
	var bh, m2, afH, m3, afI, afJ, afK, Dn, afL, afM, Do, Dp, Dq, Dr, eC, Ds int32
	var afN, afO, afP, afQ, bi, m4, afR, m5, afS, afT, afU, Dt, afV, afW, Du, Dv int32
	var Dw, Dx, m6, eD, afX, Dy, afY, afZ, af0, v, af1, af2, af3, Dz, DA, af4 int32
	var af5, bj, af6, DB, af7, DC, af8, af9, m7, DD, DE, aga, agb, agc, bk, DF int32
	var agd, DG, age, DH, agf, agg, m8, DI, DJ, agh, agi, agj, bl, agk, DK, agl int32
	var DL, agm, agn, m9, DM, DN, ago, agp, na, agq, agr, ags, DO, agt, agu, DP int32
	var DQ, DR, DS, nb, eE, agv, DT, agw, agx, agy, w, agz, agA, agB, DU, DV int32
	var agC, agD, bm, agE, DW, agF, DX, agG, agH, nc, DY, DZ, agI, agJ, agK, bn int32
	var agL, D0, agM, D1, agN, agO, nd, D2, D3, agP, agQ, agR, bo, D4, agS, D5 int32
	var agT, D6, agU, agV, ne, D7, D8, agW, agX, nf, agY, agZ, ag0, D9, ag1, ag2 int32
	var Ea, Eb, Ec, Ed, eF, Ee, ag3, ag4, ag5, ag6, bp, ng, ag7, nh, ag8, ag9 int32
	var aha, Ef, ahb, ahc, Eg, Eh, Ei, Ej, eG, Ek, ahd, ahe, ahf, ahg, bq, ni int32
	var ahh, nj, ahi, ahj, ahk, El, ahl, ahm, Em, En, Eo, Ep, eH, Eq, ahn, aho int32
	var ahp, ahq, br, nk, ahr, nl, ahs, aht, ahu, Er, ahv, ahw, Es, Et, Eu, Ev int32
	var eI, Ew, ahx, ahy, ahz, ahA, bs, nm, ahB, nn, ahC, ahD, ahE, Ex, ahF, ahG int32
	var Ey, Ez, EA, EB, eJ, EC, ahH, ahI, ahJ, ahK, bt, no, ahL, np, ahM, ahN int32
	var ahO, ED, ahP, ahQ, EE, EF, EG, EH, eK, EI, ahR, ahS, ahT, ahU, bu, nq int32
	var ahV, nr, ahW, ahX, ahY, EJ, ahZ, ah0, EK, EL, EM, EN, eL, EO, ah1, ah2 int32
	var ah3, ah4, bv, ns, ah5, nt, ah6, ah7, ah8, EP, ah9, aia, EQ, ER, ES, ET int32
	var eM, EU, aib, aic, aid, aie, bw, nu, aif, nv, aig, aih, aii, EV, aij, aik int32
	var EW, EX, EY, EZ, eN, E0, ail, aim, ain, aio, bx, nw, aip, nx, aiq, air int32
	var ais, E1, ait, aiu, E2, E3, E4, E5, eO, E6, aiv, aiw, aix, aiy, by, ny int32
	var aiz, nz, aiA, aiB, aiC, E7, aiD, aiE, E8, E9, Fa, Fb, eP, Fc, aiF, aiG int32
	var aiH, aiI, bz, nA, aiJ, nB, aiK, aiL, aiM, Fd, aiN, aiO, Fe, Ff, Fg, Fh int32
	var aiP, Fi, ge, aiQ, aiR, aiS, bJ, aiT, Fj, aiU, aiV, aiW, Fk, Fl, Fm, nC int32
	var Fn, Fo, Fp, Fq, nD, Fr, Fs, nE, nF, Ft, Fu, aiX, aiY, aiZ, nG, Fv int32
	var Fw, Fx, Fy, Fz, FA, FB, FC, FD, FE, FF, FG, eQ, FH, O, FI, eR int32
	var FJ, FK, FL, FM, nH, FN, nI, L, FO, FP, gf, gg, gh, gi, x, y int32
	var z, A, B, C, D, gj, gk, gl, FQ, FR, FS, FT, FU, FV, FW, FX int32
	var FY, FZ, F0, F1, F2, F3, b5, b6, b7, F4, E, F, G, F5, q, r int32
	var s, F6, nJ, nK, nL, nM, nN, ab, n, gm, gn, F7, F8, F9, ai0, ai1 int32
	var ai2, nO, Ga, Gb, Gc, i, j, nP, R, as, at, nQ, c, d, e, f int32
	var g, gp, Gd, Ge, b8, nR, b9, ca, nS, gq, Gf, Gg, gr, Gh, Gi, Gj int32
	var Gk, Gl, Gm, Gn, Go, ai3, Gp, ai4, ai5, nT, Gq, gs, ai6, Gr, Gs, ai7 int32
	var ai8, ai9, aja, ajb, ajc, Gt, nU int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = GD, Mc, Ml, Mu, MD, MN, MX, M7, Nd, Nm, NI, NS, N2, Oc, Om, Ow
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = OG, OQ, O0, O9, Ps, PE, PO, PY, P8, Qi, Qs, QC, QM, QZ, Q9, Rj
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Rt, RD, RN, RW, Sh, Sr, SB, SL, SV, S5, Tn, T5, Ug, Ur, UC, UN
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = UY, U8, Vi, Vs, VC, VM, VW, V6, Wh, Wr, WB, WL, WV, W5, Xf, Xp
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Xz, XJ, X3, Yd, Yr, YF, YT, Y3, Zd, Zn, ZB, ZL, ZV, Z5, aar, aaB
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aaQ, aa1, abb, abl, abv, acp, acA, acP, ac0, ada, adA, ad5, aeg, aeA, aeK, afn
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = afx, afH, afR, af1, agz, ag7, ahh, ahr, ahB, ahL, ahV, ah5, aif, aip, aiz, aiJ
	_ = aiT
	bA = 0
	Gu = m.G0
	b = Gu - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bA
	Gv = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[0])))
	if nV == bA {
		goto dJ
	}
	if nV == l0 {
		nU = bA
		goto T
	}
	Gw = m.G1
	Gx = m.G6
	Gy = *(*int32)(unsafe.Add(a, uint32(Gx)))
	m.Env.PyErr_SetString(m, Gy, Gw+93879)
	a = m.M
	nU = -1
T:
	m.G0 = b + 272
	return nU
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	nW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < nW {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = nW + 1
dK:
	nX = m.G1
	*(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[0]))) = l0
	eS = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[1]))) = eS
	au = 1
	if eS == 0 {
		R = au
		goto j
	}
	nY = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < nY {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = nY + 1
dL:
	nZ = m.G1
	n0 = m.Env.PyImport_AddModuleRef(m, nZ+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[2]))) = n0
	if n0 == 0 {
		R = au
		goto j
	}
	n1 = m.G1
	n2 = m.Env.PyImport_AddModuleRef(m, n1+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[3]))) = n2
	if n2 == 0 {
		R = au
		goto j
	}
	n3 = 0
	gt = m.G1
	Gz = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[0])))
	GA = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[2])))
	GB = m.Env.PyObject_SetAttrString(m, Gz, gt+83040, GA)
	a = m.M
	if GB < n3 {
		as = n3
		at = au
		goto l
	}
	GC = m.G7
	gu = *(*int32)(unsafe.Add(a, uint32(GC)))
	if gu&-65536 == 51314688 {
		goto U
	}
	n4 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(gu) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(gu)>>(uint(n4)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	gv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gv + 16992
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gv + 50801
	n5 = b + 64
	GD = m.Env.PyOS_snprintf(m, n5, int32(200), gv+74492, b+n4)
	a = m.M
	gw = 0
	GE = m.Env.PyErr_WarnEx(m, gw, n5, int32(1))
	a = m.M
	if gw <= GE {
		goto U
	}
	gx = 0
	c = gw
	d = 1
	e = gx
	f = gx
	g = gx
a:
	gp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if gp == 0 {
		goto x
	}
	Gd = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < Gd {
		goto x
	}
	Ge = Gd + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = Ge
	if Ge != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
x:
	b8 = c
	nR = d
	b9 = e
	ca = f
	nS = g
V:
	gq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if gq == 0 {
		goto y
	}
	Gf = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < Gf {
		goto y
	}
	Gg = Gf + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = Gg
	if Gg != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
y:
	gr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if gr == 0 {
		goto z
	}
	Gh = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < Gh {
		goto z
	}
	Gi = Gh + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = Gi
	if Gi != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
z:
	if b8 == 0 {
		goto A
	}
	Gj = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < Gj {
		goto A
	}
	Gk = Gj + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = Gk
	if Gk != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
A:
	if b9 == 0 {
		goto B
	}
	Gl = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < Gl {
		goto B
	}
	Gm = Gl + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = Gm
	if Gm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
B:
	if ca == 0 {
		goto C
	}
	Gn = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < Gn {
		goto C
	}
	Go = Gn + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = Go
	if Go != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
C:
	ai3 = m.G1
	Gp = *(*int32)(unsafe.Add(a, uint32(ai3)+uint32(_consts[0])))
	if Gp == 0 {
		goto dM
	}
	ai4 = m.G1
	ai5 = *(*int32)(unsafe.Add(a, uint32(ai4)+uint32(_consts[1])))
	if nS^1|base.B2i32(ai5 == 0) != 0 {
		gs = Gp
		goto dN
	}
	nT = m.G1
	Fn1958(m, nT+16987, nR, nT+1003)
	a = m.M
	Gq = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[0])))
	if Gq == 0 {
		goto n
	}
	gs = Gq
dN:
	ai6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(ai6)+uint32(_consts[0]))) = 0
	Gr = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < Gr {
		goto n
	}
	Gs = Gr + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = Gs
	if Gs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
n:
	ajb = m.G1
	ajc = *(*int32)(unsafe.Add(a, uint32(ajb)+uint32(_consts[0])))
	if ajc != 0 {
		goto dO
	}
	Gt = -1
dP:
	nU = Gt
	goto T
l:
	nQ = 0
	c = as
	d = at
	e = nQ
	f = nQ
	g = nQ
	goto a
j:
	as = 0
	at = R
	goto l
U:
	gy = 0
	GF = m.G1
	n6 = m.Env.PyTuple_New(m, gy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(GF)+uint32(_consts[4]))) = n6
	if n6 == gy {
		as = gy
		at = au
		goto l
	}
	gz = 0
	n7 = m.G1
	n8 = m.Env.PyBytes_FromStringAndSize(m, n7+98896, gz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[5]))) = n8
	if n8 == gz {
		as = gz
		at = au
		goto l
	}
	gA = 0
	n9 = m.G1
	oa = m.Env.PyUnicode_FromStringAndSize(m, n9+98896, gA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[6]))) = oa
	if oa == gA {
		as = gA
		at = au
		goto l
	}
	gB = 0
	N = m.Env.PyBytes_FromStringAndSize(m, gB, int32(18278))
	a = m.M
	if N == gB {
		as = gB
		at = au
		goto l
	}
	cb = N + 16
	ob = 0
	oc = ob
	gC = ob
dQ:
	GG = m.G1
	GH = int32(*(*uint8)(unsafe.Add(a, uint32(GG+270416+gC))))
	bK = oc
	eT = GH | 65280
	bB = gC + 1
dR:
	if eT&1 == 0 {
		goto dS
	}
	GI = m.G1
	GJ = int32(*(*uint8)(unsafe.Add(a, uint32(GI+270416+bB))))
	*(*uint8)(unsafe.Add(a, uint32(cb+bK))) = uint8(GJ)
	od = 1
	eV = bK + od
	eW = bB + od
dT:
	if 18278 <= uint32(eV) {
		goto dU
	}
	if eT&512 == 0 {
		oc = eV
		gC = eW
		goto dQ
	}
	bK = eV
	eT = int32(uint32(eT) >> 1)
	bB = eW
	goto dR
dU:
	if eW != 10488 {
		goto dV
	}
	gH = 0
	gI = gH
	eX = gH
	gJ = gH
dW:
	GN = m.G1
	GO = int32(*(*uint8)(unsafe.Add(a, uint32(GN+266832+eX))))
	oh = GO & 127
	oi = 0
	eY = m.Env.PyUnicode_DecodeUTF8(m, cb+gI, oh, oi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eY
	if eY == oi {
		eZ = eY
		goto W
	}
	if uint32(gJ) < 143 {
		eZ = eY
		goto W
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	GP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eZ = GP
W:
	if eZ != 0 {
		goto dX
	}
	oj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < oj {
		goto X
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ok
	if ok != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
X:
	as = 0
	at = 1
	goto l
dS:
	oe = bB + 2
	GK = m.G1
	of = GK + 270416 + bB
	og = int32(*(*int8)(unsafe.Add(a, uint32(of))))
	gD = og & 255
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(of+1))))
	if og <= -1 {
		goto dY
	}
	gE = oe
	eU = cc
	gF = gD
Y:
	gG = eU + 3
	if gG == 0 {
		goto dZ
	}
	base.MemoryCopy(m, cb+bK, cb+(bK-(gF+eU))+-3, gG)
dZ:
	eV = gG + bK
	eW = gE
	goto dT
dY:
	if !(base.I32_extend8_s(cc) < 0) {
		gE = oe
		eU = cc & 31
		gF = cc<<2&384 + gD
		goto Y
	}
	GL = m.G1
	GM = int32(*(*uint8)(unsafe.Add(a, uint32(GL+270416+bB+2))))
	gE = bB + 3
	eU = GM
	gF = cc<<7&16256 + gD
	goto Y
b:
	nP = 0
	c = nP
	d = i
	e = nP
	f = nP
	g = j
	goto a
Z:
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	as = 0
	at = Gc
	goto l
dV:
	ai0 = m.G1
	ai1 = m.G6
	ai2 = *(*int32)(unsafe.Add(a, uint32(ai1)))
	m.Env.PyErr_SetString(m, ai2, ai0+73750)
	a = m.M
	nO = 1
	Ga = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < Ga {
		i = nO
		j = 0
		goto b
	}
	Gb = Ga + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = Gb
	if Gb != 0 {
		i = nO
		j = 0
		goto b
	}
	Gc = nO
	goto Z
d0:
	gK = ol
	e0 = -392
d1:
	on = m.G1
	GR = int32(*(*uint16)(unsafe.Add(a, uint32(on+270016+e0+392))))
	oo = GR & 511
	op = m.Env.PyBytes_FromStringAndSize(m, cb+gK, oo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(on+787972+e0)+uint32(_consts[7]))) = op
	if op != 0 {
		goto d2
	}
	gL = 1
	oq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < oq {
		i = gL
		j = 0
		goto b
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = or
	if or != 0 {
		i = gL
		j = 0
		goto b
	}
	Gc = gL
	goto Z
dX:
	GQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(GQ+787972+eX+1008))) = eZ
	ol = gI + oh
	om = gJ + 1
	if om != 796 {
		gI = ol
		eX = eX + 4
		gJ = om
		goto dW
	}
	goto d0
d3:
	ot = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ot {
		goto aa
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ou
	if ou != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aa:
	gM = 1008
d4:
	cd = 1
	GS = m.G1
	GT = *(*int32)(unsafe.Add(a, uint32(GS+787972+gM)))
	GU = m.Env.PyObject_Hash(m, GT)
	a = m.M
	if GU == -1 {
		R = cd
		goto j
	}
	ov = gM + 4
	if ov != 4584 {
		gM = ov
		goto d4
	}
	GV = m.G1
	ow = m.Env.PyFloat_FromDouble(m, float64(0.1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(GV)+uint32(_consts[8]))) = ow
	if ow == 0 {
		R = cd
		goto j
	}
	GW = m.G1
	ox = m.Env.PyFloat_FromDouble(m, float64(0.5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(GW)+uint32(_consts[9]))) = ox
	if ox == 0 {
		R = cd
		goto j
	}
	GX = m.G1
	oy = m.Env.PyFloat_FromDouble(m, float64(1000))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(GX)+uint32(_consts[10]))) = oy
	if oy == 0 {
		R = cd
		goto j
	}
	gN = 0
	GY = m.G1
	oz = m.Env.PyLong_FromLong(m, gN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(GY)+uint32(_consts[11]))) = oz
	if oz == gN {
		as = gN
		at = cd
		goto l
	}
	bL = 1
	GZ = m.G1
	oA = m.Env.PyLong_FromLong(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(GZ)+uint32(_consts[12]))) = oA
	if oA == 0 {
		R = bL
		goto j
	}
	G4 = m.G1
	oB = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G4)+uint32(_consts[13]))) = oB
	if oB == 0 {
		R = bL
		goto j
	}
	Ha = m.G1
	oC = m.Env.PyLong_FromLong(m, int32(100))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Ha)+uint32(_consts[14]))) = oC
	if oC == 0 {
		R = bL
		goto j
	}
	Hb = m.G1
	oD = m.Env.PyLong_FromLong(m, int32(16384))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Hb)+uint32(_consts[15]))) = oD
	if oD == 0 {
		R = bL
		goto j
	}
	Hc = m.G1
	oE = m.Env.PyLong_FromLong(m, int32(86400))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Hc)+uint32(_consts[16]))) = oE
	if oE == 0 {
		R = bL
		goto j
	}
	oF = 0
	Hd = m.Env.PyErr_Occurred(m)
	a = m.M
	if Hd != 0 {
		n = oF
		goto c
	}
	He = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = He
	oG = 1
	ce = m.Env.PyTuple_Pack(m, oG, b)
	a = m.M
	if ce == 0 {
		goto d5
	}
	oH = m.G1
	oI = Fn1912(m, 0, oH+640560, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[17]))) = oI
	oJ = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < oJ {
		gO = oI
		goto d6
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = oK
	if oK != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
d7:
	Hf = m.G1
	Hg = *(*int32)(unsafe.Add(a, uint32(Hf)+uint32(_consts[17])))
	gO = Hg
d6:
	if gO != 0 {
		oL = gO
		goto d8
	}
d5:
	Hh = m.Env.PyErr_Occurred(m)
	a = m.M
	if Hh != 0 {
		gm = oF
		gn = oG
		goto D
	}
	Hi = m.G1
	Hj = *(*int32)(unsafe.Add(a, uint32(Hi)+uint32(_consts[17])))
	oL = Hj
d8:
	gP = 0
	oM = m.G1
	oN = Fn1912(m, oL, oM+640648, gP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[18]))) = oN
	if oN == gP {
		goto d9
	}
	oO = m.G1
	oP = 0
	oQ = Fn1912(m, oP, oO+640668, oP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[19]))) = oQ
	if oQ != 0 {
		goto ea
	}
d9:
	Hk = m.Env.PyErr_Occurred(m)
	a = m.M
	if Hk != 0 {
		n = gP
		goto c
	}
ea:
	gQ = 0
	Hl = m.Env.PyErr_Occurred(m)
	a = m.M
	if Hl != 0 {
		n = gQ
		goto c
	}
	oR = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if oR == 0 {
		goto t
	}
	Hm = m.G1
	cf = m.Env.PyUnicode_FromStringAndSize(m, Hm+89535, int32(9))
	a = m.M
	if cf == 0 {
		goto t
	}
	cg = m.Env.PyObject_GetItem(m, oR, cf)
	a = m.M
	oS = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < oS {
		goto ab
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = oT
	if oT != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
ab:
	if cg == 0 {
		goto t
	}
	oU = m.Env.PyObject_IsTrue(m, cg)
	a = m.M
	oV = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < oV {
		goto ac
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = oW
	if oW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
ac:
	if oU == -1 {
		goto t
	}
	Hn = m.G1
	*(*int32)(unsafe.Add(a, uint32(Hn)+uint32(_consts[20]))) = oU
eb:
	Hq = m.Env.PyErr_Occurred(m)
	a = m.M
	if Hq != 0 {
		n = gQ
		goto c
	}
	gR = m.G1
	oY = 0
	Hr = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[17])))
	oZ = Fn1912(m, Hr, gR+641232, oY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[21]))) = oZ
	if oZ != 0 {
		goto ec
	}
	Hs = m.Env.PyErr_Occurred(m)
	a = m.M
	if Hs != 0 {
		n = oY
		goto c
	}
ec:
	Ht = m.G1
	Hu = *(*int32)(unsafe.Add(a, uint32(Ht)+uint32(_consts[22])))
	if Hu == 0 {
		goto ed
	}
	o0 = 0
	gS = m.G1
	Hv = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[0])))
	Hw = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[23])))
	Hx = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[24])))
	Hy = m.Env.PyObject_SetAttr(m, Hv, Hw, Hx)
	a = m.M
	if Hy < o0 {
		n = o0
		goto c
	}
ed:
	gT = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if gT != 0 {
		goto ee
	}
	gm = 0
	gn = 1
D:
	F7 = gm
	F8 = gn
	F9 = 0
ef:
	c = F7
	d = F8
	e = F9
	f = 0
	g = 1
	goto a
d2:
	os = e0 + 4
	if os != 0 {
		gK = gK + oo
		e0 = os
		goto d1
	}
	goto d3
c:
	gm = n
	gn = 1
	goto D
t:
	oX = 1
	Ho = m.G1
	*(*int32)(unsafe.Add(a, uint32(Ho)+uint32(_consts[20]))) = oX
	Hp = m.Env.PyErr_Occurred(m)
	a = m.M
	if Hp != 0 {
		gm = gQ
		gn = oX
		goto D
	}
	goto eb
ee:
	Hz = m.G1
	HA = m.Env.PyDict_GetItemString(m, gT, Hz+16992)
	a = m.M
	if HA != 0 {
		goto eg
	}
	o1 = 0
	o2 = m.G1
	HB = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[0])))
	HC = m.Env.PyDict_SetItemString(m, gT, o2+16992, HB)
	a = m.M
	if HC < o1 {
		n = o1
		goto c
	}
eg:
	o3 = 0
	HD = Fn1913(m)
	a = m.M
	if HD < o3 {
		n = o3
		goto c
	}
	o4 = 0
	HE = Fn1914(m)
	a = m.M
	if HE < o4 {
		n = o4
		goto c
	}
	o5 = 0
	HF = Fn1915(m)
	a = m.M
	if HF < o5 {
		n = o5
		goto c
	}
	o6 = 0
	HG = Fn1916(m)
	a = m.M
	if HG < o6 {
		n = o6
		goto c
	}
	o7 = 0
	HH = Fn1917(m)
	a = m.M
	if HH < o7 {
		n = o7
		goto c
	}
	o8 = 0
	HI = Fn1918(m)
	a = m.M
	if HI < o8 {
		n = o8
		goto c
	}
	o9 = 0
	HJ = Fn1919(m)
	a = m.M
	if HJ < o9 {
		n = o9
		goto c
	}
	pa = 0
	HK = Fn1920(m)
	a = m.M
	if HK < pa {
		n = pa
		goto c
	}
	pb = 0
	HL = Fn1921(m)
	a = m.M
	if HL < pb {
		n = pb
		goto c
	}
	pc = 0
	HM = Fn1922(m)
	a = m.M
	if HM < pc {
		n = pc
		goto c
	}
	pd = 0
	HN = Fn1923(m)
	a = m.M
	if HN < pd {
		n = pd
		goto c
	}
	pe = 0
	HO = Fn1924(m)
	a = m.M
	if HO < pe {
		n = pe
		goto c
	}
	pf = 0
	HP = Fn1925(m)
	a = m.M
	if HP < pf {
		n = pf
		goto c
	}
	pg = 0
	HQ = Fn1926(m)
	a = m.M
	if HQ < pg {
		n = pg
		goto c
	}
	ph = 0
	HR = Fn1927(m)
	a = m.M
	if HR < ph {
		n = ph
		goto c
	}
	pi = 0
	HS = Fn1928(m)
	a = m.M
	if HS < pi {
		n = pi
		goto c
	}
	pj = 0
	HT = Fn1929(m)
	a = m.M
	if HT < pj {
		n = pj
		goto c
	}
	pk = 0
	HU = Fn1930(m)
	a = m.M
	if HU < pk {
		n = pk
		goto c
	}
	pl = 0
	HV = Fn1931(m)
	a = m.M
	if HV < pl {
		n = pl
		goto c
	}
	pm = 0
	HW = Fn1932(m)
	a = m.M
	if HW < pm {
		n = pm
		goto c
	}
	pn = 0
	HX = Fn1933(m)
	a = m.M
	if HX < pn {
		n = pn
		goto c
	}
	po = 0
	HY = Fn1934(m)
	a = m.M
	if HY < po {
		n = po
		goto c
	}
	pp = 0
	HZ = Fn1935(m)
	a = m.M
	if HZ < pp {
		n = pp
		goto c
	}
	pq = 0
	H0 = Fn1936(m)
	a = m.M
	if H0 < pq {
		n = pq
		goto c
	}
	pr = 0
	H1 = Fn1937(m)
	a = m.M
	if H1 < pr {
		n = pr
		goto c
	}
	ps = 0
	H2 = Fn1938(m)
	a = m.M
	if H2 < ps {
		n = ps
		goto c
	}
	pt = 0
	H3 = Fn1939(m)
	a = m.M
	if H3 < pt {
		n = pt
		goto c
	}
	pu = 0
	H4 = Fn1940(m)
	a = m.M
	if H4 < pu {
		n = pu
		goto c
	}
	pv = 0
	H5 = Fn1941(m)
	a = m.M
	if H5 < pv {
		n = pv
		goto c
	}
	pw = 0
	H6 = Fn1942(m)
	a = m.M
	if H6 < pw {
		n = pw
		goto c
	}
	px = 0
	H7 = Fn1943(m)
	a = m.M
	if H7 < px {
		n = px
		goto c
	}
	py = 0
	H8 = Fn1944(m)
	a = m.M
	if H8 < py {
		n = py
		goto c
	}
	pz = 0
	H9 = Fn1945(m)
	a = m.M
	if H9 < pz {
		n = pz
		goto c
	}
	pA = 0
	Ia = Fn1946(m)
	a = m.M
	if Ia < pA {
		ab = pA
		goto k
	}
	pB = 0
	Ib = Fn1947(m)
	a = m.M
	if Ib < pB {
		ab = pB
		goto k
	}
	pC = 0
	Ic = Fn1948(m)
	a = m.M
	if Ic < pC {
		ab = pC
		goto k
	}
	pD = 0
	Id = Fn1949(m)
	a = m.M
	if Id < pD {
		ab = pD
		goto k
	}
	pE = 0
	Ie = Fn1950(m)
	a = m.M
	if Ie < pE {
		ab = pE
		goto k
	}
	pF = 0
	If = Fn1951(m)
	a = m.M
	if If < pF {
		ab = pF
		goto k
	}
	pG = 0
	Ig = Fn1952(m)
	a = m.M
	if Ig < pG {
		ab = pG
		goto k
	}
	pH = 0
	Ih = Fn1953(m)
	a = m.M
	if Ih < pH {
		ab = pH
		goto k
	}
	pI = 0
	o = 1
	Ii = Fn1954(m)
	a = m.M
	if pI <= Ii {
		goto eh
	}
	pJ = 0
	c = pJ
	d = 1
	e = pI
	f = pJ
	g = o
	goto a
k:
	F7 = 0
	F8 = 1
	F9 = ab
	goto ef
eh:
	Ij = m.G1
	Ik = *(*int32)(unsafe.Add(a, uint32(Ij)+uint32(_consts[25])))
	ch = 0
	e1 = Fn1955(m, Ik, ch, ch, ch, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e1
	if e1 == ch {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e1
	pK = m.G1
	Il = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[1])))
	Im = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[25])))
	In = m.Env.PyDict_SetItem(m, Il, Im, e1)
	a = m.M
	if In < 0 {
		goto ad
	}
	gU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pL = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < pL {
		goto ae
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = pM
	if pM != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
ae:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bM
	Io = m.G1
	Ip = *(*int32)(unsafe.Add(a, uint32(Io)+uint32(_consts[26])))
	e2 = Fn1955(m, Ip, bM, bM, bM, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e2
	if e2 == bM {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e2
	pN = m.G1
	Iq = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[1])))
	Ir = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[26])))
	Is = m.Env.PyDict_SetItem(m, Iq, Ir, e2)
	a = m.M
	if Is < 0 {
		goto af
	}
	gV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pO = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < pO {
		goto ag
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = pP
	if pP != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
ag:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bN
	It = m.G1
	Iu = *(*int32)(unsafe.Add(a, uint32(It)+uint32(_consts[27])))
	e3 = Fn1955(m, Iu, bN, bN, bN, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e3
	if e3 == bN {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e3
	pQ = m.G1
	Iv = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[1])))
	Iw = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[25])))
	Ix = m.Env.PyDict_SetItem(m, Iv, Iw, e3)
	a = m.M
	if Ix < 0 {
		goto ah
	}
	gW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pR = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < pR {
		goto ai
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = pS
	if pS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
ai:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bO
	Iy = m.G1
	Iz = *(*int32)(unsafe.Add(a, uint32(Iy)+uint32(_consts[28])))
	e4 = Fn1955(m, Iz, bO, bO, bO, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e4
	if e4 == bO {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e4
	pT = m.G1
	IA = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[1])))
	IB = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[29])))
	IC = m.Env.PyDict_SetItem(m, IA, IB, e4)
	a = m.M
	if IC < 0 {
		goto aj
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pU = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < pU {
		goto ak
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = pV
	if pV != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
ak:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bP
	ID = m.G1
	IE = *(*int32)(unsafe.Add(a, uint32(ID)+uint32(_consts[30])))
	e5 = Fn1955(m, IE, bP, bP, bP, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e5
	if e5 == bP {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e5
	pW = m.G1
	IF = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[1])))
	IG = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[30])))
	IH = m.Env.PyDict_SetItem(m, IF, IG, e5)
	a = m.M
	if IH < 0 {
		goto al
	}
	gY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pX = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < pX {
		goto am
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = pY
	if pY != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
am:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ci
	II = m.G1
	IJ = *(*int32)(unsafe.Add(a, uint32(II)+uint32(_consts[31])))
	e6 = Fn1955(m, IJ, ci, ci, ci, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e6
	if e6 != 0 {
		goto ei
	}
	gZ = 0
	c = gZ
	d = 21
	e = gZ
	f = gZ
	g = o
	goto a
ad:
	nN = 0
	c = nN
	d = 16
	e = nN
	f = nN
	g = o
	goto a
af:
	nM = 0
	c = nM
	d = 17
	e = nM
	f = nM
	g = o
	goto a
ah:
	nL = 0
	c = nL
	d = 18
	e = nL
	f = nL
	g = o
	goto a
aj:
	nK = 0
	c = nK
	d = 19
	e = nK
	f = nK
	g = o
	goto a
al:
	nJ = 0
	c = nJ
	d = 20
	e = nJ
	f = nJ
	g = o
	goto a
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e6
	pZ = m.G1
	IK = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[1])))
	IL = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[31])))
	IM = m.Env.PyDict_SetItem(m, IK, IL, e6)
	a = m.M
	if !(0 <= IM) {
		g0 = 0
		c = g0
		d = 21
		e = g0
		f = g0
		g = o
		goto a
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	p0 = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < p0 {
		goto an
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = p1
	if p1 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
an:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cj
	IN = m.G1
	IO = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[32])))
	e7 = Fn1955(m, IO, cj, cj, cj, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e7
	if e7 == 0 {
		g2 = 0
		c = g2
		d = 22
		e = g2
		f = g2
		g = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e7
	p2 = m.G1
	IP = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[1])))
	IQ = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[32])))
	IR = m.Env.PyDict_SetItem(m, IP, IQ, e7)
	a = m.M
	if !(0 <= IR) {
		g3 = 0
		c = g3
		d = 22
		e = g3
		f = g3
		g = o
		goto a
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	p3 = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < p3 {
		goto ao
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = p4
	if p4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
ao:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ck
	IS = m.G1
	IT = *(*int32)(unsafe.Add(a, uint32(IS)+uint32(_consts[33])))
	e8 = Fn1955(m, IT, ck, ck, ck, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e8
	if e8 == 0 {
		g5 = 0
		c = g5
		d = 23
		e = g5
		f = g5
		g = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e8
	p5 = m.G1
	IU = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[1])))
	IV = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[33])))
	IW = m.Env.PyDict_SetItem(m, IU, IV, e8)
	a = m.M
	if !(0 <= IW) {
		g6 = 0
		c = g6
		d = 23
		e = g6
		f = g6
		g = o
		goto a
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	p6 = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < p6 {
		goto ap
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = p7
	if p7 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
ap:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cl
	IX = m.G1
	IY = *(*int32)(unsafe.Add(a, uint32(IX)+uint32(_consts[34])))
	e9 = Fn1955(m, IY, cl, cl, cl, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e9
	if e9 == 0 {
		g8 = 0
		c = g8
		d = 24
		e = g8
		f = g8
		g = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e9
	p8 = m.G1
	IZ = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[1])))
	I0 = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[34])))
	I1 = m.Env.PyDict_SetItem(m, IZ, I0, e9)
	a = m.M
	if !(0 <= I1) {
		g9 = 0
		c = g9
		d = 24
		e = g9
		f = g9
		g = o
		goto a
	}
	ha = *(*int32)(unsafe.Add(a, uint32(b)+56))
	p9 = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < p9 {
		goto aq
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(ha))) = qa
	if qa != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ha)
	a = m.M
aq:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cm
	I2 = m.G1
	I3 = *(*int32)(unsafe.Add(a, uint32(I2)+uint32(_consts[35])))
	fa = Fn1955(m, I3, cm, cm, cm, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fa
	if fa == 0 {
		hb = 0
		c = hb
		d = 25
		e = hb
		f = hb
		g = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fa
	qb = m.G1
	I4 = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[1])))
	I5 = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[35])))
	I6 = m.Env.PyDict_SetItem(m, I4, I5, fa)
	a = m.M
	if !(0 <= I6) {
		hc = 0
		c = hc
		d = 25
		e = hc
		f = hc
		g = o
		goto a
	}
	hd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qc = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < qc {
		goto ar
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = qd
	if qd != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
ar:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cn
	I7 = m.G1
	I8 = *(*int32)(unsafe.Add(a, uint32(I7)+uint32(_consts[36])))
	fb = Fn1955(m, I8, cn, cn, cn, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fb
	if fb == 0 {
		he = 0
		c = he
		d = 26
		e = he
		f = he
		g = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fb
	qe = m.G1
	I9 = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[1])))
	Ja = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[36])))
	Jb = m.Env.PyDict_SetItem(m, I9, Ja, fb)
	a = m.M
	if !(0 <= Jb) {
		hf = 0
		c = hf
		d = 26
		e = hf
		f = hf
		g = o
		goto a
	}
	hg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qf = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < qf {
		goto as
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = qg
	if qg != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
as:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = co
	Jc = m.G1
	Jd = *(*int32)(unsafe.Add(a, uint32(Jc)+uint32(_consts[37])))
	fc = Fn1955(m, Jd, co, co, co, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fc
	if fc == 0 {
		hh = 0
		c = hh
		d = 27
		e = hh
		f = hh
		g = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fc
	qh = m.G1
	Je = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[1])))
	Jf = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[37])))
	Jg = m.Env.PyDict_SetItem(m, Je, Jf, fc)
	a = m.M
	if !(0 <= Jg) {
		hi = 0
		c = hi
		d = 27
		e = hi
		f = hi
		g = o
		goto a
	}
	hj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qi = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < qi {
		goto at
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = qj
	if qj != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
at:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cp
	Jh = m.G1
	Ji = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[38])))
	fd = Fn1955(m, Ji, cp, cp, cp, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fd
	if fd == 0 {
		hk = 0
		c = hk
		d = 28
		e = hk
		f = hk
		g = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fd
	qk = m.G1
	Jj = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[1])))
	Jk = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[38])))
	Jl = m.Env.PyDict_SetItem(m, Jj, Jk, fd)
	a = m.M
	if !(0 <= Jl) {
		hl = 0
		c = hl
		d = 28
		e = hl
		f = hl
		g = o
		goto a
	}
	hm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ql = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < ql {
		goto au
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = qm
	if qm != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
au:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cq
	Jm = m.G1
	Jn = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[39])))
	fe = Fn1955(m, Jn, cq, cq, cq, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fe
	if fe == 0 {
		hn = 0
		c = hn
		d = 29
		e = hn
		f = hn
		g = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fe
	qn = m.G1
	Jo = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[1])))
	Jp = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[39])))
	Jq = m.Env.PyDict_SetItem(m, Jo, Jp, fe)
	a = m.M
	if !(0 <= Jq) {
		ho = 0
		c = ho
		d = 29
		e = ho
		f = ho
		g = o
		goto a
	}
	hp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qo = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < qo {
		goto av
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = qp
	if qp != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
av:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cr
	Jr = m.G1
	Js = *(*int32)(unsafe.Add(a, uint32(Jr)+uint32(_consts[40])))
	ff = Fn1955(m, Js, cr, cr, cr, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ff
	if ff == 0 {
		hq = 0
		c = hq
		d = 30
		e = hq
		f = hq
		g = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ff
	qq = m.G1
	Jt = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[1])))
	Ju = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[40])))
	Jv = m.Env.PyDict_SetItem(m, Jt, Ju, ff)
	a = m.M
	if !(0 <= Jv) {
		hr = 0
		c = hr
		d = 30
		e = hr
		f = hr
		g = o
		goto a
	}
	hs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qr = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < qr {
		goto aw
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(hs))) = qs
	if qs != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
aw:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cs
	Jw = m.G1
	Jx = *(*int32)(unsafe.Add(a, uint32(Jw)+uint32(_consts[41])))
	fg = Fn1955(m, Jx, cs, cs, cs, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fg
	if fg == 0 {
		ht = 0
		c = ht
		d = 31
		e = ht
		f = ht
		g = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fg
	qt = m.G1
	Jy = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[1])))
	Jz = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[41])))
	JA = m.Env.PyDict_SetItem(m, Jy, Jz, fg)
	a = m.M
	if !(0 <= JA) {
		hu = 0
		c = hu
		d = 31
		e = hu
		f = hu
		g = o
		goto a
	}
	hv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qu = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < qu {
		goto ax
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = qv
	if qv != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
ax:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ct
	JB = m.G1
	JC = *(*int32)(unsafe.Add(a, uint32(JB)+uint32(_consts[42])))
	fh = Fn1955(m, JC, ct, ct, ct, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fh
	if fh == 0 {
		hw = 0
		c = hw
		d = 32
		e = hw
		f = hw
		g = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fh
	qw = m.G1
	JD = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[1])))
	JE = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[42])))
	JF = m.Env.PyDict_SetItem(m, JD, JE, fh)
	a = m.M
	if !(0 <= JF) {
		hx = 0
		c = hx
		d = 32
		e = hx
		f = hx
		g = o
		goto a
	}
	hy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qx = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < qx {
		goto ay
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = qy
	if qy != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
ay:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cu
	JG = m.G1
	JH = *(*int32)(unsafe.Add(a, uint32(JG)+uint32(_consts[43])))
	fi = Fn1955(m, JH, cu, cu, cu, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fi
	if fi == 0 {
		hz = 0
		c = hz
		d = 33
		e = hz
		f = hz
		g = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fi
	qz = m.G1
	JI = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[1])))
	JJ = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[43])))
	JK = m.Env.PyDict_SetItem(m, JI, JJ, fi)
	a = m.M
	if !(0 <= JK) {
		hA = 0
		c = hA
		d = 33
		e = hA
		f = hA
		g = o
		goto a
	}
	hB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qA = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < qA {
		goto az
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = qB
	if qB != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
az:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bQ
	cv = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn1956(m, cv, b+60, b+52, b+48)
	a = m.M
	JL = m.G1
	JM = *(*int32)(unsafe.Add(a, uint32(JL)+uint32(_consts[44])))
	hC = Fn1955(m, JM, bQ, bQ, bQ, bQ)
	a = m.M
	if hC == bQ {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hC
	qC = m.G1
	JN = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[1])))
	JO = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[44])))
	JP = m.Env.PyDict_SetItem(m, JN, JO, hC)
	a = m.M
	if JP < 0 {
		goto aA
	}
	hD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qD = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < qD {
		goto aB
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(hD))) = qE
	if qE != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, hD)
	a = m.M
aB:
	hE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hE
	JQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn1910(m, JQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hE
	JR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn1910(m, JR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hE
	JS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn1910(m, JS)
	a = m.M
ej:
	hH = m.G1
	Ka = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ka
	cw = 1
	Kb = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[46])))
	Kc = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[47])))
	fk = Fn1955(m, Kb, b+64, cw, Kc, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fk
	hI = 40
	hJ = 0
	if fk == hJ {
		q = hI
		r = hJ
		s = cw
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fk
	Kd = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(Kd)+uint32(_consts[45])))
	bR = Fn1961(m, fk, qG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bR
	if bR == 0 {
		E = hI
		F = hJ
		G = cw
		goto e
	}
	fl = 0
	Ke = m.G1
	Kf = *(*int32)(unsafe.Add(a, uint32(Ke)+uint32(_consts[1])))
	Kg = m.Env.PyDict_SetItem(m, Kf, qG, bR)
	a = m.M
	if Kg < fl {
		c = fl
		d = hI
		e = fl
		f = fl
		g = cw
		goto a
	}
	qH = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < qH {
		goto aC
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = qI
	if qI != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aC:
	hK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	qJ = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < qJ {
		goto aD
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = qK
	if qK != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
aD:
	qL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = qL
	hM = m.G1
	Kh = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Kh
	cx = 1
	Ki = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[46])))
	Kj = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[47])))
	fm = Fn1955(m, Ki, b+64, cx, Kj, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fm
	hN = 41
	if fm == qL {
		q = hN
		r = hK
		s = cx
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fm
	Kk = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(Kk)+uint32(_consts[48])))
	bS = Fn1961(m, fm, qM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bS
	if bS == 0 {
		E = hN
		F = hK
		G = cx
		goto e
	}
	fn = 0
	Kl = m.G1
	Km = *(*int32)(unsafe.Add(a, uint32(Kl)+uint32(_consts[1])))
	Kn = m.Env.PyDict_SetItem(m, Km, qM, bS)
	a = m.M
	if Kn < fn {
		c = fn
		d = hN
		e = fn
		f = fn
		g = cx
		goto a
	}
	qN = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < qN {
		goto aE
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = qO
	if qO != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
aE:
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	qP = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < qP {
		goto aF
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = qQ
	if qQ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
aF:
	qR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = qR
	hQ = m.G1
	Ko = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ko
	cy = 1
	Kp = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[46])))
	Kq = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[47])))
	fo = Fn1955(m, Kp, b+64, cy, Kq, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fo
	hR = 42
	if fo == qR {
		q = hR
		r = hO
		s = cy
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fo
	Kr = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(Kr)+uint32(_consts[49])))
	bT = Fn1961(m, fo, qS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bT
	if bT == 0 {
		E = hR
		F = hO
		G = cy
		goto e
	}
	fp = 0
	Ks = m.G1
	Kt = *(*int32)(unsafe.Add(a, uint32(Ks)+uint32(_consts[1])))
	Ku = m.Env.PyDict_SetItem(m, Kt, qS, bT)
	a = m.M
	if Ku < fp {
		c = fp
		d = hR
		e = fp
		f = fp
		g = cy
		goto a
	}
	qT = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < qT {
		goto aG
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = qU
	if qU != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aG:
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	qV = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < qV {
		goto aH
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = qW
	if qW != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
aH:
	qX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = qX
	hU = m.G1
	Kv = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Kv
	cz = 1
	Kw = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[46])))
	Kx = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[47])))
	fq = Fn1955(m, Kw, b+64, cz, Kx, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fq
	hV = 43
	if fq == qX {
		q = hV
		r = hS
		s = cz
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fq
	Ky = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(Ky)+uint32(_consts[50])))
	bU = Fn1961(m, fq, qY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bU
	if bU == 0 {
		E = hV
		F = hS
		G = cz
		goto e
	}
	fr = 0
	Kz = m.G1
	KA = *(*int32)(unsafe.Add(a, uint32(Kz)+uint32(_consts[1])))
	KB = m.Env.PyDict_SetItem(m, KA, qY, bU)
	a = m.M
	if KB < fr {
		c = fr
		d = hV
		e = fr
		f = fr
		g = cz
		goto a
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < qZ {
		goto aI
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = q0
	if q0 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aI:
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	q1 = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < q1 {
		goto aJ
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = q2
	if q2 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, hX)
	a = m.M
aJ:
	q3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q3
	hY = m.G1
	KC = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = KC
	cA = 1
	KD = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[46])))
	KE = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[47])))
	fs = Fn1955(m, KD, b+64, cA, KE, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fs
	hZ = 44
	if fs == q3 {
		q = hZ
		r = hW
		s = cA
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fs
	KF = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(KF)+uint32(_consts[51])))
	bV = Fn1961(m, fs, q4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bV
	if bV == 0 {
		E = hZ
		F = hW
		G = cA
		goto e
	}
	ft = 0
	KG = m.G1
	KH = *(*int32)(unsafe.Add(a, uint32(KG)+uint32(_consts[1])))
	KI = m.Env.PyDict_SetItem(m, KH, q4, bV)
	a = m.M
	if KI < ft {
		c = ft
		d = hZ
		e = ft
		f = ft
		g = cA
		goto a
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < q5 {
		goto aK
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = q6
	if q6 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aK:
	h0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	q7 = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < q7 {
		goto aL
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(h1))) = q8
	if q8 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
aL:
	q9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q9
	h2 = m.G1
	KJ = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = KJ
	cB = 1
	KK = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[46])))
	KL = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[47])))
	fu = Fn1955(m, KK, b+64, cB, KL, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fu
	h3 = 45
	if fu == q9 {
		q = h3
		r = h0
		s = cB
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fu
	KM = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(KM)+uint32(_consts[52])))
	bW = Fn1961(m, fu, ra)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bW
	if bW == 0 {
		E = h3
		F = h0
		G = cB
		goto e
	}
	fv = 0
	KN = m.G1
	KO = *(*int32)(unsafe.Add(a, uint32(KN)+uint32(_consts[1])))
	KP = m.Env.PyDict_SetItem(m, KO, ra, bW)
	a = m.M
	if KP < fv {
		c = fv
		d = h3
		e = fv
		f = fv
		g = cB
		goto a
	}
	rb = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < rb {
		goto aM
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = rc
	if rc != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aM:
	h4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	rd = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < rd {
		goto aN
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(h5))) = re
	if re != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, h5)
	a = m.M
aN:
	rf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = rf
	h6 = m.G1
	KQ = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = KQ
	cC = 1
	KR = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[46])))
	KS = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[47])))
	fw = Fn1955(m, KR, b+64, cC, KS, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fw
	h7 = 46
	if fw == rf {
		q = h7
		r = h4
		s = cC
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fw
	KT = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(KT)+uint32(_consts[53])))
	bX = Fn1961(m, fw, rg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bX
	if bX == 0 {
		E = h7
		F = h4
		G = cC
		goto e
	}
	fx = 0
	KU = m.G1
	KV = *(*int32)(unsafe.Add(a, uint32(KU)+uint32(_consts[1])))
	KW = m.Env.PyDict_SetItem(m, KV, rg, bX)
	a = m.M
	if KW < fx {
		c = fx
		d = h7
		e = fx
		f = fx
		g = cC
		goto a
	}
	rh = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < rh {
		goto aO
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ri
	if ri != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aO:
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	rj = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < rj {
		goto aP
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(h9))) = rk
	if rk != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, h9)
	a = m.M
aP:
	rl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = rl
	ia = m.G1
	KX = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = KX
	cD = 1
	KY = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[46])))
	KZ = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[47])))
	fy = Fn1955(m, KY, b+64, cD, KZ, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fy
	ib = 47
	if fy == rl {
		q = ib
		r = h8
		s = cD
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fy
	K0 = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(K0)+uint32(_consts[54])))
	bY = Fn1961(m, fy, rm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bY
	if bY == 0 {
		E = ib
		F = h8
		G = cD
		goto e
	}
	fz = 0
	K1 = m.G1
	K2 = *(*int32)(unsafe.Add(a, uint32(K1)+uint32(_consts[1])))
	K3 = m.Env.PyDict_SetItem(m, K2, rm, bY)
	a = m.M
	if K3 < fz {
		c = fz
		d = ib
		e = fz
		f = fz
		g = cD
		goto a
	}
	rn = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < rn {
		goto aQ
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ro
	if ro != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aQ:
	ic = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(b)+40))
	rp = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < rp {
		goto aR
	}
	rq = rp + -1
	*(*int32)(unsafe.Add(a, uint32(id))) = rq
	if rq != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, id)
	a = m.M
aR:
	rr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = rr
	ie = m.G1
	K4 = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K4
	cE = 1
	K5 = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[46])))
	K6 = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[47])))
	fA = Fn1955(m, K5, b+64, cE, K6, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fA
	ig = 48
	if fA == rr {
		q = ig
		r = ic
		s = cE
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fA
	K7 = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(K7)+uint32(_consts[55])))
	bZ = Fn1961(m, fA, rs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bZ
	if bZ == 0 {
		E = ig
		F = ic
		G = cE
		goto e
	}
	fB = 0
	K8 = m.G1
	K9 = *(*int32)(unsafe.Add(a, uint32(K8)+uint32(_consts[1])))
	La = m.Env.PyDict_SetItem(m, K9, rs, bZ)
	a = m.M
	if La < fB {
		c = fB
		d = ig
		e = fB
		f = fB
		g = cE
		goto a
	}
	rt = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < rt {
		goto aS
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ru
	if ru != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aS:
	ih = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(b)+40))
	rv = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < rv {
		goto aT
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = rw
	if rw != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
aT:
	rx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = rx
	ij = m.G1
	Lb = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Lb
	cF = 1
	Lc = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[46])))
	Ld = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[47])))
	fC = Fn1955(m, Lc, b+64, cF, Ld, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fC
	ik = 49
	if fC == rx {
		q = ik
		r = ih
		s = cF
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fC
	Le = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(Le)+uint32(_consts[56])))
	b0 = Fn1961(m, fC, ry)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b0
	if b0 == 0 {
		E = ik
		F = ih
		G = cF
		goto e
	}
	fD = 0
	Lf = m.G1
	Lg = *(*int32)(unsafe.Add(a, uint32(Lf)+uint32(_consts[1])))
	Lh = m.Env.PyDict_SetItem(m, Lg, ry, b0)
	a = m.M
	if Lh < fD {
		c = fD
		d = ik
		e = fD
		f = fD
		g = cF
		goto a
	}
	rz = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < rz {
		goto aU
	}
	rA = rz + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = rA
	if rA != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
aU:
	il = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = il
	im = *(*int32)(unsafe.Add(a, uint32(b)+40))
	rB = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < rB {
		goto aV
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = rC
	if rC != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
aV:
	rD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = rD
	in = m.G1
	Li = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Li
	cG = 1
	Lj = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[46])))
	Lk = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[47])))
	fE = Fn1955(m, Lj, b+64, cG, Lk, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fE
	io = 50
	if fE == rD {
		q = io
		r = il
		s = cG
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fE
	Ll = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(Ll)+uint32(_consts[57])))
	b1 = Fn1961(m, fE, rE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b1
	if b1 == 0 {
		E = io
		F = il
		G = cG
		goto e
	}
	fF = 0
	Lm = m.G1
	Ln = *(*int32)(unsafe.Add(a, uint32(Lm)+uint32(_consts[1])))
	Lo = m.Env.PyDict_SetItem(m, Ln, rE, b1)
	a = m.M
	if Lo < fF {
		c = fF
		d = io
		e = fF
		f = fF
		g = cG
		goto a
	}
	rF = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < rF {
		goto aW
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = rG
	if rG != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aW:
	ip = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	rH = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < rH {
		goto aX
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(iq))) = rI
	if rI != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, iq)
	a = m.M
aX:
	rJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = rJ
	ir = m.G1
	Lp = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Lp
	cH = 1
	Lq = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[46])))
	Lr = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[47])))
	fG = Fn1955(m, Lq, b+64, cH, Lr, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fG
	is = 51
	if fG == rJ {
		q = is
		r = ip
		s = cH
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fG
	Ls = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(Ls)+uint32(_consts[58])))
	b2 = Fn1961(m, fG, rK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b2
	if b2 == 0 {
		E = is
		F = ip
		G = cH
		goto e
	}
	fH = 0
	Lt = m.G1
	Lu = *(*int32)(unsafe.Add(a, uint32(Lt)+uint32(_consts[1])))
	Lv = m.Env.PyDict_SetItem(m, Lu, rK, b2)
	a = m.M
	if Lv < fH {
		c = fH
		d = is
		e = fH
		f = fH
		g = cH
		goto a
	}
	rL = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < rL {
		goto aY
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = rM
	if rM != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aY:
	it = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	rN = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < rN {
		goto aZ
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(iu))) = rO
	if rO != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, iu)
	a = m.M
aZ:
	rP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = rP
	iv = m.G1
	Lw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Lw
	p = 1
	Lx = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[60])))
	Ly = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[61])))
	fI = Fn1955(m, Lx, b+64, p, Ly, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fI
	iw = 52
	if fI == rP {
		q = iw
		r = it
		s = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fI
	Lz = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(Lz)+uint32(_consts[59])))
	b3 = Fn1961(m, fI, rQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b3
	if b3 == 0 {
		E = iw
		F = it
		G = p
		goto e
	}
	LA = m.G1
	LB = *(*int32)(unsafe.Add(a, uint32(LA)+uint32(_consts[1])))
	LC = m.Env.PyDict_SetItem(m, LB, rQ, b3)
	a = m.M
	if LC < 0 {
		F3 = iw
		goto a0
	}
	rR = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < rR {
		goto a1
	}
	rS = rR + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = rS
	if rS != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
a1:
	rT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = rT
	ix = *(*int32)(unsafe.Add(a, uint32(b)+40))
	rU = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < rU {
		goto a2
	}
	rV = rU + -1
	*(*int32)(unsafe.Add(a, uint32(ix))) = rV
	if rV != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
a2:
	rW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = rW
	iy = m.G1
	LD = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[1])))
	LE = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[62])))
	LF = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[63])))
	LG = m.Env.PyDict_SetItem(m, LD, LE, LF)
	a = m.M
	if rW <= LG {
		goto ek
	}
	q = 55
	r = rT
	s = p
d:
	F6 = 0
	c = F6
	d = q
	e = r
	f = F6
	g = s
	goto a
aA:
	JT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn1910(m, JT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	JU = m.G3
	JV = *(*int32)(unsafe.Add(a, uint32(JU)))
	JW = Fn1957(m, cv, JV)
	a = m.M
	if JW != 0 {
		goto el
	}
	qF = 36
em:
	J1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	J2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	J3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn1960(m, cv, J1, J2, J3)
	a = m.M
	hF = 0
	c = hF
	d = qF
	e = hF
	f = hF
	g = o
	goto a
en:
	J4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn1910(m, J4)
	a = m.M
	hG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hG
	J5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn1910(m, J5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hG
	J6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn1910(m, J6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hG
	J7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	J8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	J9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn1960(m, cv, J7, J8, J9)
	a = m.M
	goto ej
el:
	fj = m.G1
	Fn1958(m, fj+16992, 36, fj+1003)
	a = m.M
	Fn1959(m, cv, b+56, b+44, b+40)
	a = m.M
	JX = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[1])))
	JY = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[44])))
	JZ = m.G5
	J0 = m.Env.PyDict_SetItem(m, JX, JY, JZ)
	a = m.M
	if 0 <= J0 {
		goto en
	}
	qF = 38
	goto em
e:
	F5 = 0
	c = F5
	d = E
	e = F
	f = F5
	g = G
	goto a
o:
	F4 = 0
	c = b5
	d = b6
	e = F4
	f = F4
	g = b7
	goto a
a0:
	b5 = 0
	b6 = F3
	b7 = p
	goto o
ek:
	rX = 0
	iz = m.G1
	LH = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[1])))
	LI = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[64])))
	LJ = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[14])))
	LK = m.Env.PyDict_SetItem(m, LH, LI, LJ)
	a = m.M
	if !(rX <= LK) {
		q = 60
		r = rX
		s = p
		goto d
	}
	fJ = 0
	iA = m.G1
	LL = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[1])))
	LM = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[65])))
	LN = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[9])))
	LO = m.Env.PyDict_SetItem(m, LL, LM, LN)
	a = m.M
	if !(fJ <= LO) {
		q = 64
		r = fJ
		s = p
		goto d
	}
	LP = m.G1
	LQ = *(*int32)(unsafe.Add(a, uint32(LP)+uint32(_consts[35])))
	iB = Fn1962(m, LQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iB
	iC = 67
	if iB == 0 {
		q = iC
		r = fJ
		s = p
		goto d
	}
	LR = m.G1
	LS = *(*int32)(unsafe.Add(a, uint32(LR)+uint32(_consts[66])))
	rY = m.Env.PyObject_HasAttrWithError(m, iB, LS)
	a = m.M
	if rY == -1 {
		E = iC
		F = fJ
		G = p
		goto e
	}
	iD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	rZ = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < rZ {
		goto a3
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(iD))) = r0
	if r0 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, iD)
	a = m.M
a3:
	LT = m.G30
	LU = m.G31
	if rY != 0 {
		goto eo
	}
	cI = LT
ep:
	r1 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < r1 {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = r1 + 1
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cI
	r2 = m.G1
	LV = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[1])))
	LW = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[67])))
	LX = m.Env.PyDict_SetItem(m, LV, LW, cI)
	a = m.M
	if LX < 0 {
		F3 = iC
		goto a0
	}
	iE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	r3 = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < r3 {
		goto a4
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(iE))) = r4
	if r4 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, iE)
	a = m.M
a4:
	iF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iF
	iG = m.G1
	LY = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[1])))
	LZ = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[68])))
	L0 = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[16])))
	L3 = m.Env.PyDict_SetItem(m, LY, LZ, L0)
	a = m.M
	if iF <= L3 {
		goto er
	}
	q = 70
	r = iF
	s = p
	goto d
eo:
	cI = LU
	goto ep
er:
	cJ = m.G1
	r5 = 0
	L4 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[69])))
	L6 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[70])))
	Ma = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[1])))
	Mb = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[71])))
	iH = Fn1963(m, cJ+638816, r5, L4, r5, L6, Ma, Mb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iH
	if iH == 0 {
		iI = 0
		c = iI
		d = 73
		e = iI
		f = iI
		g = p
		goto a
	}
	Mc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iH)
	a = m.M
	r6 = m.G1
	Md = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[1])))
	Me = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[69])))
	Mf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Mg = m.Env.PyDict_SetItem(m, Md, Me, Mf)
	a = m.M
	if !(0 <= Mg) {
		iJ = 0
		c = iJ
		d = 73
		e = iJ
		f = iJ
		g = p
		goto a
	}
	iK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	r7 = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < r7 {
		goto a5
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(iK))) = r8
	if r8 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, iK)
	a = m.M
a5:
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iL
	cK = m.G1
	Mh = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[72])))
	Mi = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[70])))
	Mj = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[1])))
	Mk = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[73])))
	iM = Fn1963(m, cK+638832, iL, Mh, iL, Mi, Mj, Mk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iM
	if iM == 0 {
		iN = 0
		c = iN
		d = 82
		e = iN
		f = iN
		g = p
		goto a
	}
	Ml = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iM)
	a = m.M
	r9 = m.G1
	Mm = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[1])))
	Mn = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[72])))
	Mo = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Mp = m.Env.PyDict_SetItem(m, Mm, Mn, Mo)
	a = m.M
	if !(0 <= Mp) {
		iO = 0
		c = iO
		d = 82
		e = iO
		f = iO
		g = p
		goto a
	}
	iP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	sa = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < sa {
		goto a6
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, uint32(iP))) = sb
	if sb != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, iP)
	a = m.M
a6:
	iQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iQ
	cL = m.G1
	Mq = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[74])))
	Mr = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[70])))
	Ms = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[1])))
	Mt = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[75])))
	iR = Fn1963(m, cL+638848, iQ, Mq, iQ, Mr, Ms, Mt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iR
	if iR == 0 {
		iS = 0
		c = iS
		d = 91
		e = iS
		f = iS
		g = p
		goto a
	}
	Mu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iR)
	a = m.M
	sc = m.G1
	Mv = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[1])))
	Mw = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[74])))
	Mx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	My = m.Env.PyDict_SetItem(m, Mv, Mw, Mx)
	a = m.M
	if !(0 <= My) {
		iT = 0
		c = iT
		d = 91
		e = iT
		f = iT
		g = p
		goto a
	}
	iU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	sd = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < sd {
		goto a7
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(iU))) = se
	if se != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, iU)
	a = m.M
a7:
	iV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iV
	cM = m.G1
	Mz = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[76])))
	MA = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[70])))
	MB = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[1])))
	MC = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[77])))
	iW = Fn1963(m, cM+638864, iV, Mz, iV, MA, MB, MC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iW
	if iW == 0 {
		iX = 0
		c = iX
		d = 102
		e = iX
		f = iX
		g = p
		goto a
	}
	MD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iW)
	a = m.M
	ME = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	iY = *(*int32)(unsafe.Add(a, uint32(ME)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(sf)+64)) = iY
	sg = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < sg {
		sh = sf
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(iY))) = sg + 1
	MF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	sh = MF
es:
	si = m.G1
	MG = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[1])))
	MH = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[76])))
	MI = m.Env.PyDict_SetItem(m, MG, MH, sh)
	a = m.M
	if !(0 <= MI) {
		iZ = 0
		c = iZ
		d = 102
		e = iZ
		f = iZ
		g = p
		goto a
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	sj = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < sj {
		goto a8
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(i0))) = sk
	if sk != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, i0)
	a = m.M
a8:
	i1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i1
	cN = m.G1
	MJ = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[79])))
	MK = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[70])))
	ML = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[1])))
	MM = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[80])))
	i2 = Fn1963(m, cN+638880, i1, MJ, i1, MK, ML, MM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i2
	if i2 == 0 {
		i3 = 0
		c = i3
		d = 161
		e = i3
		f = i3
		g = p
		goto a
	}
	MN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i2)
	a = m.M
	MO = m.G1
	sl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	i4 = *(*int32)(unsafe.Add(a, uint32(MO)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(sl)+64)) = i4
	sm = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < sm {
		sn = sl
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(i4))) = sm + 1
	MP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	sn = MP
et:
	so = m.G1
	MQ = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[1])))
	MR = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[79])))
	MS = m.Env.PyDict_SetItem(m, MQ, MR, sn)
	a = m.M
	if !(0 <= MS) {
		i5 = 0
		c = i5
		d = 161
		e = i5
		f = i5
		g = p
		goto a
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	sp = *(*int32)(unsafe.Add(a, uint32(i6)))
	if 1073741823 < sp {
		goto a9
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(i6))) = sq
	if sq != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, i6)
	a = m.M
a9:
	i7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i7
	cO = m.G1
	MT = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[82])))
	MU = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[70])))
	MV = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[1])))
	MW = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[83])))
	i8 = Fn1963(m, cO+638896, i7, MT, i7, MU, MV, MW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i8
	if i8 == 0 {
		i9 = 0
		c = i9
		d = 183
		e = i9
		f = i9
		g = p
		goto a
	}
	MX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i8)
	a = m.M
	sr = m.G1
	MY = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[1])))
	MZ = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[82])))
	M0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	M1 = m.Env.PyDict_SetItem(m, MY, MZ, M0)
	a = m.M
	if !(0 <= M1) {
		ja = 0
		c = ja
		d = 183
		e = ja
		f = ja
		g = p
		goto a
	}
	jb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ss = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < ss {
		goto ba
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(jb))) = st
	if st != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, jb)
	a = m.M
ba:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fK
	M2 = m.G1
	M3 = *(*int32)(unsafe.Add(a, uint32(M2)+uint32(_consts[35])))
	jc = Fn1962(m, M3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jc
	su = 193
	if jc == fK {
		q = su
		r = fK
		s = p
		goto d
	}
	M4 = m.G1
	M5 = *(*int32)(unsafe.Add(a, uint32(M4)+uint32(_consts[84])))
	sv = m.Env.PyObject_HasAttrWithError(m, jc, M5)
	a = m.M
	if sv == -1 {
		sw = 0
		c = sw
		d = su
		e = fK
		f = sw
		g = p
		goto a
	}
	jd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	sx = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < sx {
		goto bb
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(jd))) = sy
	if sy != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, jd)
	a = m.M
bb:
	sz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = sz
	je = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[1])))
	sB = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[70])))
	sC = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[85])))
	if sv == sz {
		goto eu
	}
	sD = m.G1
	sE = 0
	M6 = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[86])))
	jf = Fn1963(m, sD+638912, sE, sC, sE, sB, sA, M6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jf
	if jf != 0 {
		goto ev
	}
	jg = 0
	c = jg
	d = 194
	e = jg
	f = jg
	g = p
	goto a
q:
	jn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jn
	cP = m.G1
	Ni = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[87])))
	Nj = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[70])))
	Nk = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[1])))
	Nl = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[88])))
	jo = Fn1963(m, cP+638944, jn, Ni, jn, Nj, Nk, Nl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jo
	if jo != 0 {
		goto ew
	}
	jp = 0
	c = jp
	d = 204
	e = jp
	f = jp
	g = p
	goto a
bc:
	m.Env.X_Py_Dealloc(m, sN)
	a = m.M
	goto q
eu:
	sI = m.G1
	sJ = 0
	Nc = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[89])))
	jj = Fn1963(m, sI+638928, sJ, sC, sJ, sB, sA, Nc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jj
	if jj != 0 {
		goto ex
	}
	jk = 0
	c = jk
	d = 200
	e = jk
	f = jk
	g = p
	goto a
ev:
	M7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jf)
	a = m.M
	sF = m.G1
	M8 = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[1])))
	M9 = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[85])))
	Na = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Nb = m.Env.PyDict_SetItem(m, M8, M9, Na)
	a = m.M
	if !(0 <= Nb) {
		jh = 0
		c = jh
		d = 194
		e = jh
		f = jh
		g = p
		goto a
	}
	ji = *(*int32)(unsafe.Add(a, uint32(b)+40))
	sG = *(*int32)(unsafe.Add(a, uint32(ji)))
	if 1073741823 < sG {
		goto q
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(ji))) = sH
	if sH == 0 {
		sN = ji
		goto bc
	}
	goto q
ex:
	Nd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jj)
	a = m.M
	sK = m.G1
	Ne = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[1])))
	Nf = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[85])))
	Ng = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Nh = m.Env.PyDict_SetItem(m, Ne, Nf, Ng)
	a = m.M
	if !(0 <= Nh) {
		jl = 0
		c = jl
		d = 200
		e = jl
		f = jl
		g = p
		goto a
	}
	jm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	sL = *(*int32)(unsafe.Add(a, uint32(jm)))
	if 1073741823 < sL {
		goto q
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(jm))) = sM
	if sM != 0 {
		goto q
	}
	sN = jm
	goto bc
ew:
	Nm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jo)
	a = m.M
	sO = m.G1
	Nn = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[1])))
	No = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[87])))
	Np = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Nq = m.Env.PyDict_SetItem(m, Nn, No, Np)
	a = m.M
	if !(0 <= Nq) {
		jq = 0
		c = jq
		d = 204
		e = jq
		f = jq
		g = p
		goto a
	}
	jr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	sP = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < sP {
		goto bd
	}
	sQ = sP + -1
	*(*int32)(unsafe.Add(a, uint32(jr))) = sQ
	if sQ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, jr)
	a = m.M
bd:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fL
	Nr = m.G1
	Ns = *(*int32)(unsafe.Add(a, uint32(Nr)+uint32(_consts[52])))
	cQ = Fn1962(m, Ns)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cQ
	js = 209
	if cQ == fL {
		q = js
		r = fL
		s = p
		goto d
	}
	Nt = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(Nt)+uint32(_consts[90])))
	Nu = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	sS = *(*int32)(unsafe.Add(a, uint32(Nu)+72))
	if sS == 0 {
		goto ey
	}
	Nv = m.T0[sS].(func(*base.Module, int32, int32) int32)(m, cQ, sR)
	a = m.M
	bC = Nv
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bC
	if bC == 0 {
		E = js
		F = fL
		G = p
		goto e
	}
	jt = *(*int32)(unsafe.Add(a, uint32(b)+40))
	sT = *(*int32)(unsafe.Add(a, uint32(jt)))
	if 1073741823 < sT {
		goto be
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(jt))) = sU
	if sU != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, jt)
	a = m.M
be:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bC
	sV = 1
	sW = m.Env.PyTuple_FromArray(m, b+64, sV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = sW
	if sW == cR {
		c = cR
		d = js
		e = cR
		f = cR
		g = sV
		goto a
	}
	sX = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < sX {
		goto bf
	}
	sY = sX + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = sY
	if sY != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bf:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bD
	sZ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < sZ {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = sZ + 1
eA:
	s0 = Fn1964(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s0
	if s0 != 0 {
		goto eB
	}
	ub = 209
	uc = 0
eC:
	FQ = ub
	FR = uc
	FS = 1
eD:
	FT = 0
	b8 = FT
	nR = FQ
	b9 = FT
	ca = FR
	nS = FS
	goto V
ey:
	Nw = m.Env.PyObject_GetAttr(m, cQ, sR)
	a = m.M
	bC = Nw
	goto ez
bg:
	c = k
	d = 210
	e = F2
	f = 0
	g = J
	goto a
bh:
	c = k
	d = 224
	e = F1
	f = 0
	g = J
	goto a
bi:
	c = k
	d = 232
	e = F0
	f = 0
	g = J
	goto a
bj:
	c = k
	d = 247
	e = FZ
	f = 0
	g = J
	goto a
bk:
	c = k
	d = 252
	e = FY
	f = 0
	g = J
	goto a
bl:
	c = k
	d = 258
	e = FX
	f = 0
	g = J
	goto a
bm:
	c = k
	d = 261
	e = FW
	f = 0
	g = J
	goto a
bn:
	c = k
	d = 264
	e = FV
	f = 0
	g = J
	goto a
bo:
	c = k
	d = fM
	e = FU
	f = 0
	g = J
	goto a
eE:
	Pg = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(Pg)+uint32(_consts[91])))
	Ph = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	ue = *(*int32)(unsafe.Add(a, uint32(Ph)+72))
	if ue == 0 {
		goto eF
	}
	Pi = m.T0[ue].(func(*base.Module, int32, int32) int32)(m, c7, ud)
	a = m.M
	bF = Pi
eG:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bF
	if bF != 0 {
		goto eH
	}
	q = 277
	r = 0
	s = 1
	goto d
eB:
	s1 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < s1 {
		goto bp
	}
	s2 = s1 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = s2
	if s2 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bp:
	Nx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bE = Fn1965(m, Nx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bE
	J = 1
	fM = 209
	ju = 0
	if bE == ju {
		q = fM
		r = ju
		s = J
		goto d
	}
	s3 = m.G1
	Ny = *(*int32)(unsafe.Add(a, uint32(b)+56))
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[92])))
	Nz = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[70])))
	k = Fn1966(m, bE, Ny, s4, s4, Nz)
	a = m.M
	if k == 0 {
		E = fM
		F = ju
		G = J
		goto e
	}
	NA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if NA == jv {
		fN = jv
		goto bq
	}
	s5 = 0
	NB = m.G1
	NC = m.Env.PyDict_SetItemString(m, k, NB+83216, jv)
	a = m.M
	if s5 <= NC {
		goto eI
	}
	c = k
	d = fM
	e = s5
	f = 0
	g = J
	goto a
bq:
	s6 = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < s6 {
		goto br
	}
	s7 = s6 + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = s7
	if s7 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
br:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cS
	cT = m.G1
	NE = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[93])))
	NF = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[70])))
	NG = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[1])))
	NH = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[94])))
	jw = Fn1963(m, cT+638960, cS, NE, cS, NF, NG, NH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jw
	if jw == cS {
		F2 = cS
		goto bg
	}
	NI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jw)
	a = m.M
	NJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	NK = m.G9
	NL = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(NL)+uint32(_consts[95])))
	s9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if NJ != NK {
		goto eJ
	}
	NM = m.Env.PyDict_SetItem(m, k, s8, s9)
	a = m.M
	ta = NM
eK:
	tb = 0
	if ta < tb {
		F2 = tb
		goto bg
	}
	jx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	tc = *(*int32)(unsafe.Add(a, uint32(jx)))
	if 1073741823 < tc {
		goto bs
	}
	td = tc + -1
	*(*int32)(unsafe.Add(a, uint32(jx))) = td
	if td != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, jx)
	a = m.M
bs:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fO
	cU = m.G1
	NO = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[96])))
	NP = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[70])))
	NQ = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[1])))
	NR = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[97])))
	jy = Fn1963(m, cU+638976, 8, NO, fO, NP, NQ, NR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jy
	if jy == fO {
		F1 = fO
		goto bh
	}
	NS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jy)
	a = m.M
	NT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	NU = m.G9
	NV = m.G1
	te = *(*int32)(unsafe.Add(a, uint32(NV)+uint32(_consts[98])))
	tf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if NT != NU {
		goto eL
	}
	NW = m.Env.PyDict_SetItem(m, k, te, tf)
	a = m.M
	tg = NW
eM:
	th = 0
	if tg < th {
		F1 = th
		goto bh
	}
	jz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ti = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < ti {
		goto bt
	}
	tj = ti + -1
	*(*int32)(unsafe.Add(a, uint32(jz))) = tj
	if tj != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, jz)
	a = m.M
bt:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cV
	cW = m.G1
	NY = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[99])))
	NZ = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[70])))
	N0 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[1])))
	N1 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[100])))
	jA = Fn1963(m, cW+638992, cV, NY, cV, NZ, N0, N1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jA
	if jA == cV {
		F0 = cV
		goto bi
	}
	N2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jA)
	a = m.M
	N3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	N4 = m.G9
	N5 = m.G1
	tk = *(*int32)(unsafe.Add(a, uint32(N5)+uint32(_consts[101])))
	tl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if N3 != N4 {
		goto eN
	}
	N6 = m.Env.PyDict_SetItem(m, k, tk, tl)
	a = m.M
	tm = N6
eO:
	tn = 0
	if tm < tn {
		F0 = tn
		goto bi
	}
	jB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	to = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < to {
		goto bu
	}
	tp = to + -1
	*(*int32)(unsafe.Add(a, uint32(jB))) = tp
	if tp != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, jB)
	a = m.M
bu:
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fP
	cX = m.G1
	N8 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[102])))
	N9 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[70])))
	Oa = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[1])))
	Ob = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[103])))
	jC = Fn1963(m, cX+639008, fP, N8, fP, N9, Oa, Ob)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jC
	if jC != 0 {
		goto eP
	}
	c = k
	d = 236
	e = fP
	f = 0
	g = J
	goto a
eI:
	ND = *(*int32)(unsafe.Add(a, uint32(b)+40))
	fN = ND
	goto bq
eJ:
	NN = m.Env.PyObject_SetItem(m, k, s8, s9)
	a = m.M
	ta = NN
	goto eK
eL:
	NX = m.Env.PyObject_SetItem(m, k, te, tf)
	a = m.M
	tg = NX
	goto eM
eN:
	N7 = m.Env.PyObject_SetItem(m, k, tk, tl)
	a = m.M
	tm = N7
	goto eO
eP:
	Oc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jC)
	a = m.M
	Od = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Oe = m.G9
	Of = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(Of)+uint32(_consts[104])))
	tr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Od != Oe {
		goto eQ
	}
	Og = m.Env.PyDict_SetItem(m, k, tq, tr)
	a = m.M
	ts = Og
eR:
	tt = 0
	if tt <= ts {
		goto eS
	}
	c = k
	d = 236
	e = tt
	f = 0
	g = J
	goto a
eQ:
	Oh = m.Env.PyObject_SetItem(m, k, tq, tr)
	a = m.M
	ts = Oh
	goto eR
eS:
	jD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	tu = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < tu {
		goto bv
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(jD))) = tv
	if tv != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, jD)
	a = m.M
bv:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cY
	cZ = m.G1
	Oi = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[105])))
	Oj = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[70])))
	Ok = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[1])))
	Ol = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[106])))
	jE = Fn1963(m, cZ+639024, cY, Oi, cY, Oj, Ok, Ol)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jE
	if jE == cY {
		FZ = cY
		goto bj
	}
	Om = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jE)
	a = m.M
	On = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Oo = m.G9
	Op = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(Op)+uint32(_consts[107])))
	tx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if On != Oo {
		goto eT
	}
	Oq = m.Env.PyDict_SetItem(m, k, tw, tx)
	a = m.M
	ty = Oq
eU:
	tz = 0
	if ty < tz {
		FZ = tz
		goto bj
	}
	jF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	tA = *(*int32)(unsafe.Add(a, uint32(jF)))
	if 1073741823 < tA {
		goto bw
	}
	tB = tA + -1
	*(*int32)(unsafe.Add(a, uint32(jF))) = tB
	if tB != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, jF)
	a = m.M
bw:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c0
	c1 = m.G1
	Os = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[108])))
	Ot = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[70])))
	Ou = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[1])))
	Ov = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[109])))
	jG = Fn1963(m, c1+639040, c0, Os, c0, Ot, Ou, Ov)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jG
	if jG == c0 {
		FY = c0
		goto bk
	}
	Ow = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jG)
	a = m.M
	Ox = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Oy = m.G9
	Oz = m.G1
	tC = *(*int32)(unsafe.Add(a, uint32(Oz)+uint32(_consts[110])))
	tD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Ox != Oy {
		goto eV
	}
	OA = m.Env.PyDict_SetItem(m, k, tC, tD)
	a = m.M
	tE = OA
eW:
	tF = 0
	if tE < tF {
		FY = tF
		goto bk
	}
	jH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	tG = *(*int32)(unsafe.Add(a, uint32(jH)))
	if 1073741823 < tG {
		goto bx
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(jH))) = tH
	if tH != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, jH)
	a = m.M
bx:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c2
	c3 = m.G1
	OC = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[111])))
	OD = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[70])))
	OE = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[1])))
	OF = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[112])))
	jI = Fn1963(m, c3+639056, c2, OC, c2, OD, OE, OF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jI
	if jI == c2 {
		FX = c2
		goto bl
	}
	OG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jI)
	a = m.M
	OH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	OI = m.G9
	OJ = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(OJ)+uint32(_consts[113])))
	tJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if OH != OI {
		goto eX
	}
	OK = m.Env.PyDict_SetItem(m, k, tI, tJ)
	a = m.M
	tK = OK
eY:
	tL = 0
	if tK < tL {
		FX = tL
		goto bl
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	tM = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < tM {
		goto by
	}
	tN = tM + -1
	*(*int32)(unsafe.Add(a, uint32(jJ))) = tN
	if tN != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, jJ)
	a = m.M
by:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c4
	c5 = m.G1
	OM = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[114])))
	ON = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[70])))
	OO = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[1])))
	OP = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[115])))
	jK = Fn1963(m, c5+639072, c4, OM, c4, ON, OO, OP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jK
	if jK == c4 {
		FW = c4
		goto bm
	}
	OQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jK)
	a = m.M
	OR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	OS = m.G9
	OT = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(OT)+uint32(_consts[116])))
	tP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if OR != OS {
		goto eZ
	}
	OU = m.Env.PyDict_SetItem(m, k, tO, tP)
	a = m.M
	tQ = OU
e0:
	tR = 0
	if tQ < tR {
		FW = tR
		goto bm
	}
	jL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	tS = *(*int32)(unsafe.Add(a, uint32(jL)))
	if 1073741823 < tS {
		goto bz
	}
	tT = tS + -1
	*(*int32)(unsafe.Add(a, uint32(jL))) = tT
	if tT != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, jL)
	a = m.M
bz:
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fQ
	c6 = m.G1
	OW = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[117])))
	OX = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[70])))
	OY = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[1])))
	OZ = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[118])))
	jM = Fn1963(m, c6+639088, 8, OW, fQ, OX, OY, OZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jM
	if jM == fQ {
		FV = fQ
		goto bn
	}
	O0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jM)
	a = m.M
	O1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	O2 = m.G9
	O3 = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(O3)+uint32(_consts[119])))
	tV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if O1 != O2 {
		goto e1
	}
	O4 = m.Env.PyDict_SetItem(m, k, tU, tV)
	a = m.M
	tW = O4
e2:
	tX = 0
	if tW < tX {
		FV = tX
		goto bn
	}
	jN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	tY = *(*int32)(unsafe.Add(a, uint32(jN)))
	if 1073741823 < tY {
		goto bA
	}
	tZ = tY + -1
	*(*int32)(unsafe.Add(a, uint32(jN))) = tZ
	if tZ != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, jN)
	a = m.M
bA:
	jO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jO
	O6 = m.G1
	O7 = *(*int32)(unsafe.Add(a, uint32(O6)+uint32(_consts[92])))
	O8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jP = Fn1967(m, bE, O7, O8, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jP
	if jP == jO {
		FU = jO
		goto bo
	}
	O9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jP)
	a = m.M
	t0 = 0
	t1 = m.G1
	Pa = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[1])))
	Pb = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[92])))
	Pc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Pd = m.Env.PyDict_SetItem(m, Pa, Pb, Pc)
	a = m.M
	if Pd < t0 {
		FU = t0
		goto bo
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	t2 = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if 1073741823 < t2 {
		goto bB
	}
	t3 = t2 + -1
	*(*int32)(unsafe.Add(a, uint32(jQ))) = t3
	if t3 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, jQ)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	t4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < t4 {
		goto bC
	}
	t5 = t4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = t5
	if t5 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bC:
	t6 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < t6 {
		goto bD
	}
	t7 = t6 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = t7
	if t7 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bD:
	t8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t8
	jR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	t9 = *(*int32)(unsafe.Add(a, uint32(jR)))
	if 1073741823 < t9 {
		goto bE
	}
	ua = t9 + -1
	*(*int32)(unsafe.Add(a, uint32(jR))) = ua
	if ua != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, jR)
	a = m.M
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Pe = m.G1
	Pf = *(*int32)(unsafe.Add(a, uint32(Pe)+uint32(_consts[49])))
	c7 = Fn1962(m, Pf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c7
	if c7 != 0 {
		goto eE
	}
	ub = 277
	uc = t8
	goto eC
eT:
	Or = m.Env.PyObject_SetItem(m, k, tw, tx)
	a = m.M
	ty = Or
	goto eU
eV:
	OB = m.Env.PyObject_SetItem(m, k, tC, tD)
	a = m.M
	tE = OB
	goto eW
eX:
	OL = m.Env.PyObject_SetItem(m, k, tI, tJ)
	a = m.M
	tK = OL
	goto eY
eZ:
	OV = m.Env.PyObject_SetItem(m, k, tO, tP)
	a = m.M
	tQ = OV
	goto e0
e1:
	O5 = m.Env.PyObject_SetItem(m, k, tU, tV)
	a = m.M
	tW = O5
	goto e2
eF:
	Pj = m.Env.PyObject_GetAttr(m, c7, ud)
	a = m.M
	bF = Pj
	goto eG
eH:
	jS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uf = *(*int32)(unsafe.Add(a, uint32(jS)))
	if 1073741823 < uf {
		goto bF
	}
	ug = uf + -1
	*(*int32)(unsafe.Add(a, uint32(jS))) = ug
	if ug != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, jS)
	a = m.M
bF:
	uh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uh
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	ui = 1
	uj = m.Env.PyTuple_FromArray(m, b+64, ui)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uj
	if uj == 0 {
		FQ = 277
		FR = uh
		FS = ui
		goto eD
	}
	uk = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < uk {
		goto bG
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = ul
	if ul != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bG:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bG
	um = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < um {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = um + 1
e3:
	fR = 1
	fS = 277
	jT = 0
	l = Fn1964(m, bG)
	a = m.M
	if l == 0 {
		un = 0
		c = un
		d = fS
		e = jT
		f = un
		g = fR
		goto a
	}
	uo = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < uo {
		goto bH
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = up
	if up != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bH:
	bH = Fn1965(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bH
	if bH == 0 {
		gj = fS
		gk = jT
		gl = fR
		goto u
	}
	uq = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[120])))
	Pk = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[70])))
	jU = Fn1966(m, bH, l, ur, ur, Pk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jU
	if jU == 0 {
		gj = fS
		gk = jT
		gl = fR
		goto u
	}
	jV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l == jV {
		fT = jV
		goto e4
	}
	us = 0
	Pl = m.G1
	Pm = m.Env.PyDict_SetItemString(m, jU, Pl+83216, jV)
	a = m.M
	if Pm < us {
		gj = fS
		gk = us
		gl = fR
		goto u
	}
	Pn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fT = Pn
e4:
	ut = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < ut {
		goto bI
	}
	uu = ut + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = uu
	if uu != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
bI:
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fU
	c8 = m.G1
	Po = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[121])))
	Pp = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[70])))
	Pq = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[1])))
	Pr = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[122])))
	jW = Fn1963(m, c8+639104, fU, Po, fU, Pp, Pq, Pr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jW
	if jW != 0 {
		goto e5
	}
	B = l
	C = 279
	D = fU
f:
	b8 = B
	nR = C
	b9 = 0
	ca = D
	nS = 1
	goto V
u:
	c = l
	d = gj
	e = gk
	f = 0
	g = gl
	goto a
e5:
	Ps = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jW)
	a = m.M
	Pt = m.G1
	Pu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jX = *(*int32)(unsafe.Add(a, uint32(Pt)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(Pu)+64)) = jX
	uv = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < uv {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(jX))) = uv + 1
e6:
	jY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Pv = *(*int32)(unsafe.Add(a, uint32(jY)+4))
	Pw = m.G9
	Px = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(Px)+uint32(_consts[95])))
	ux = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Pv != Pw {
		goto e7
	}
	Py = m.Env.PyDict_SetItem(m, jY, uw, ux)
	a = m.M
	uy = Py
e8:
	uz = 0
	if uz <= uy {
		goto e9
	}
	x = l
	y = 279
	z = uz
	A = 1
g:
	c = x
	d = y
	e = z
	f = 0
	g = A
	goto a
e7:
	Pz = m.Env.PyObject_SetItem(m, jY, uw, ux)
	a = m.M
	uy = Pz
	goto e8
e9:
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uA = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if 1073741823 < uA {
		goto bJ
	}
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(jZ))) = uB
	if uB != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, jZ)
	a = m.M
bJ:
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fV
	c9 = m.G1
	PA = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[124])))
	PB = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[70])))
	PC = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[1])))
	PD = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[125])))
	j0 = Fn1963(m, c9+639120, fV, PA, fV, PB, PC, PD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j0
	if j0 == 0 {
		B = l
		C = 296
		D = fV
		goto f
	}
	PE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j0)
	a = m.M
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	PF = *(*int32)(unsafe.Add(a, uint32(j1)+4))
	PG = m.G9
	PH = m.G1
	uC = *(*int32)(unsafe.Add(a, uint32(PH)+uint32(_consts[126])))
	uD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if PF != PG {
		goto fa
	}
	PI = m.Env.PyDict_SetItem(m, j1, uC, uD)
	a = m.M
	uE = PI
fb:
	uF = 0
	if uF <= uE {
		goto fc
	}
	x = l
	y = 296
	z = uF
	A = 1
	goto g
fa:
	PJ = m.Env.PyObject_SetItem(m, j1, uC, uD)
	a = m.M
	uE = PJ
	goto fb
fc:
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uG = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < uG {
		goto bK
	}
	uH = uG + -1
	*(*int32)(unsafe.Add(a, uint32(j2))) = uH
	if uH != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, j2)
	a = m.M
bK:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fW
	da = m.G1
	PK = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[127])))
	PL = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[70])))
	PM = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[1])))
	PN = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[128])))
	j3 = Fn1963(m, da+639136, fW, PK, fW, PL, PM, PN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j3
	if j3 == 0 {
		B = l
		C = 299
		D = fW
		goto f
	}
	PO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j3)
	a = m.M
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	PP = *(*int32)(unsafe.Add(a, uint32(j4)+4))
	PQ = m.G9
	PR = m.G1
	uI = *(*int32)(unsafe.Add(a, uint32(PR)+uint32(_consts[129])))
	uJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if PP != PQ {
		goto fd
	}
	PS = m.Env.PyDict_SetItem(m, j4, uI, uJ)
	a = m.M
	uK = PS
fe:
	uL = 0
	if uL <= uK {
		goto ff
	}
	x = l
	y = 299
	z = uL
	A = 1
	goto g
fd:
	PT = m.Env.PyObject_SetItem(m, j4, uI, uJ)
	a = m.M
	uK = PT
	goto fe
ff:
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uM = *(*int32)(unsafe.Add(a, uint32(j5)))
	if 1073741823 < uM {
		goto bL
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(j5))) = uN
	if uN != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, j5)
	a = m.M
bL:
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fX
	db = m.G1
	PU = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[130])))
	PV = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[70])))
	PW = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[1])))
	PX = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[131])))
	j6 = Fn1963(m, db+639152, fX, PU, fX, PV, PW, PX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j6
	if j6 == 0 {
		B = l
		C = 303
		D = fX
		goto f
	}
	PY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j6)
	a = m.M
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	PZ = *(*int32)(unsafe.Add(a, uint32(j7)+4))
	P0 = m.G9
	P1 = m.G1
	uO = *(*int32)(unsafe.Add(a, uint32(P1)+uint32(_consts[132])))
	uP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if PZ != P0 {
		goto fg
	}
	P2 = m.Env.PyDict_SetItem(m, j7, uO, uP)
	a = m.M
	uQ = P2
fh:
	uR = 0
	if uR <= uQ {
		goto fi
	}
	x = l
	y = 303
	z = uR
	A = 1
	goto g
fg:
	P3 = m.Env.PyObject_SetItem(m, j7, uO, uP)
	a = m.M
	uQ = P3
	goto fh
fi:
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uS = *(*int32)(unsafe.Add(a, uint32(j8)))
	if 1073741823 < uS {
		goto bM
	}
	uT = uS + -1
	*(*int32)(unsafe.Add(a, uint32(j8))) = uT
	if uT != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, j8)
	a = m.M
bM:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fY
	dc = m.G1
	P4 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[133])))
	P5 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[70])))
	P6 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[1])))
	P7 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[134])))
	j9 = Fn1963(m, dc+639168, fY, P4, fY, P5, P6, P7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j9
	if j9 == 0 {
		B = l
		C = 308
		D = fY
		goto f
	}
	P8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j9)
	a = m.M
	ka = *(*int32)(unsafe.Add(a, uint32(b)+40))
	P9 = *(*int32)(unsafe.Add(a, uint32(ka)+4))
	Qa = m.G9
	Qb = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(Qb)+uint32(_consts[135])))
	uV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if P9 != Qa {
		goto fj
	}
	Qc = m.Env.PyDict_SetItem(m, ka, uU, uV)
	a = m.M
	uW = Qc
fk:
	uX = 0
	if uX <= uW {
		goto fl
	}
	x = l
	y = 308
	z = uX
	A = 1
	goto g
fj:
	Qd = m.Env.PyObject_SetItem(m, ka, uU, uV)
	a = m.M
	uW = Qd
	goto fk
fl:
	kb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uY = *(*int32)(unsafe.Add(a, uint32(kb)))
	if 1073741823 < uY {
		goto bN
	}
	uZ = uY + -1
	*(*int32)(unsafe.Add(a, uint32(kb))) = uZ
	if uZ != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, kb)
	a = m.M
bN:
	fZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fZ
	dd = m.G1
	Qe = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[136])))
	Qf = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[70])))
	Qg = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[1])))
	Qh = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[137])))
	kc = Fn1963(m, dd+639184, fZ, Qe, fZ, Qf, Qg, Qh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kc
	if kc == 0 {
		B = l
		C = 315
		D = fZ
		goto f
	}
	Qi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kc)
	a = m.M
	kd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Qj = *(*int32)(unsafe.Add(a, uint32(kd)+4))
	Qk = m.G9
	Ql = m.G1
	u0 = *(*int32)(unsafe.Add(a, uint32(Ql)+uint32(_consts[138])))
	u1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Qj != Qk {
		goto fm
	}
	Qm = m.Env.PyDict_SetItem(m, kd, u0, u1)
	a = m.M
	u2 = Qm
fn:
	u3 = 0
	if u3 <= u2 {
		goto fo
	}
	x = l
	y = 315
	z = u3
	A = 1
	goto g
fm:
	Qn = m.Env.PyObject_SetItem(m, kd, u0, u1)
	a = m.M
	u2 = Qn
	goto fn
fo:
	ke = *(*int32)(unsafe.Add(a, uint32(b)+56))
	u4 = *(*int32)(unsafe.Add(a, uint32(ke)))
	if 1073741823 < u4 {
		goto bO
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(ke))) = u5
	if u5 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, ke)
	a = m.M
bO:
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f0
	de = m.G1
	Qo = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[139])))
	Qp = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[70])))
	Qq = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[1])))
	Qr = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[140])))
	kf = Fn1963(m, de+639200, f0, Qo, f0, Qp, Qq, Qr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kf
	if kf == 0 {
		B = l
		C = 326
		D = f0
		goto f
	}
	Qs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kf)
	a = m.M
	kg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Qt = *(*int32)(unsafe.Add(a, uint32(kg)+4))
	Qu = m.G9
	Qv = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(Qv)+uint32(_consts[141])))
	u7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Qt != Qu {
		goto fp
	}
	Qw = m.Env.PyDict_SetItem(m, kg, u6, u7)
	a = m.M
	u8 = Qw
fq:
	u9 = 0
	if u9 <= u8 {
		goto fr
	}
	x = l
	y = 326
	z = u9
	A = 1
	goto g
fp:
	Qx = m.Env.PyObject_SetItem(m, kg, u6, u7)
	a = m.M
	u8 = Qx
	goto fq
fr:
	kh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	va = *(*int32)(unsafe.Add(a, uint32(kh)))
	if 1073741823 < va {
		goto bP
	}
	vb = va + -1
	*(*int32)(unsafe.Add(a, uint32(kh))) = vb
	if vb != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, kh)
	a = m.M
bP:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f1
	df = m.G1
	Qy = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[142])))
	Qz = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[70])))
	QA = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[1])))
	QB = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[143])))
	ki = Fn1963(m, df+639216, f1, Qy, f1, Qz, QA, QB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ki
	if ki == 0 {
		B = l
		C = 329
		D = f1
		goto f
	}
	QC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ki)
	a = m.M
	kj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	QD = *(*int32)(unsafe.Add(a, uint32(kj)+4))
	QE = m.G9
	QF = m.G1
	vc = *(*int32)(unsafe.Add(a, uint32(QF)+uint32(_consts[144])))
	vd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if QD != QE {
		goto fs
	}
	QG = m.Env.PyDict_SetItem(m, kj, vc, vd)
	a = m.M
	ve = QG
ft:
	vf = 0
	f2 = 1
	if vf <= ve {
		goto fu
	}
	x = l
	y = 329
	z = vf
	A = f2
	goto g
fs:
	QH = m.Env.PyObject_SetItem(m, kj, vc, vd)
	a = m.M
	ve = QH
	goto ft
fu:
	kk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vg = *(*int32)(unsafe.Add(a, uint32(kk)))
	if 1073741823 < vg {
		goto bQ
	}
	vh = vg + -1
	*(*int32)(unsafe.Add(a, uint32(kk))) = vh
	if vh != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, kk)
	a = m.M
bQ:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dg
	kl = 332
	dh = m.G1
	QI = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[145])))
	QJ = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[70])))
	QK = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[1])))
	QL = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[146])))
	b4 = Fn1963(m, dh+639232, dg, QI, dg, QJ, QK, QL)
	a = m.M
	if b4 == dg {
		gj = kl
		gk = dg
		gl = f2
		goto u
	}
	QM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b4
	km = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = km
	QN = m.G1
	QO = *(*int32)(unsafe.Add(a, uint32(QN)+uint32(_consts[147])))
	vi = Fn1968(m, QO, b+68, -2147483647, km)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vi
	vj = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < vj {
		f3 = vi
		goto fv
	}
	vk = vj + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = vk
	if vk != 0 {
		goto fw
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
fw:
	QP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f3 = QP
fv:
	if f3 == 0 {
		gf = l
		gg = kl
		gh = km
		gi = f2
		goto v
	}
	kn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	QQ = *(*int32)(unsafe.Add(a, uint32(kn)+4))
	QR = m.G9
	QS = m.G1
	vl = *(*int32)(unsafe.Add(a, uint32(QS)+uint32(_consts[148])))
	if QQ != QR {
		goto fx
	}
	QT = m.Env.PyDict_SetItem(m, kn, vl, f3)
	a = m.M
	vm = QT
fy:
	vn = 0
	if vm < vn {
		gf = l
		gg = kl
		gh = vn
		gi = f2
		goto v
	}
	ko = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vo = *(*int32)(unsafe.Add(a, uint32(ko)))
	if 1073741823 < vo {
		goto bR
	}
	vp = vo + -1
	*(*int32)(unsafe.Add(a, uint32(ko))) = vp
	if vp != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, ko)
	a = m.M
bR:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f4
	di = m.G1
	QV = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[149])))
	QW = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[70])))
	QX = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[1])))
	QY = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[150])))
	kp = Fn1963(m, di+639248, f4, QV, f4, QW, QX, QY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kp
	if kp != 0 {
		goto fz
	}
	B = l
	C = 338
	D = f4
	goto f
v:
	c = gf
	d = gg
	e = 0
	f = gh
	g = gi
	goto a
fx:
	QU = m.Env.PyObject_SetItem(m, kn, vl, f3)
	a = m.M
	vm = QU
	goto fy
fz:
	QZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kp)
	a = m.M
	kq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Q0 = *(*int32)(unsafe.Add(a, uint32(kq)+4))
	Q1 = m.G9
	Q2 = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(Q2)+uint32(_consts[151])))
	vr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Q0 != Q1 {
		goto fA
	}
	Q3 = m.Env.PyDict_SetItem(m, kq, vq, vr)
	a = m.M
	vs = Q3
fB:
	vt = 0
	if vt <= vs {
		goto fC
	}
	x = l
	y = 338
	z = vt
	A = 1
	goto g
fA:
	Q4 = m.Env.PyObject_SetItem(m, kq, vq, vr)
	a = m.M
	vs = Q4
	goto fB
fC:
	kr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vu = *(*int32)(unsafe.Add(a, uint32(kr)))
	if 1073741823 < vu {
		goto bS
	}
	vv = vu + -1
	*(*int32)(unsafe.Add(a, uint32(kr))) = vv
	if vv != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, kr)
	a = m.M
bS:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f5
	dj = m.G1
	Q5 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[152])))
	Q6 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[70])))
	Q7 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[1])))
	Q8 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[153])))
	ks = Fn1963(m, dj+639264, f5, Q5, f5, Q6, Q7, Q8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ks
	if ks == 0 {
		B = l
		C = 357
		D = f5
		goto f
	}
	Q9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ks)
	a = m.M
	kt = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Ra = *(*int32)(unsafe.Add(a, uint32(kt)+4))
	Rb = m.G9
	Rc = m.G1
	vw = *(*int32)(unsafe.Add(a, uint32(Rc)+uint32(_consts[154])))
	vx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Ra != Rb {
		goto fD
	}
	Rd = m.Env.PyDict_SetItem(m, kt, vw, vx)
	a = m.M
	vy = Rd
fE:
	vz = 0
	if vz <= vy {
		goto fF
	}
	x = l
	y = 357
	z = vz
	A = 1
	goto g
fD:
	Re = m.Env.PyObject_SetItem(m, kt, vw, vx)
	a = m.M
	vy = Re
	goto fE
fF:
	ku = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vA = *(*int32)(unsafe.Add(a, uint32(ku)))
	if 1073741823 < vA {
		goto bT
	}
	vB = vA + -1
	*(*int32)(unsafe.Add(a, uint32(ku))) = vB
	if vB != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, ku)
	a = m.M
bT:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f6
	dk = m.G1
	Rf = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[155])))
	Rg = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[70])))
	Rh = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[1])))
	Ri = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[156])))
	kv = Fn1963(m, dk+639280, f6, Rf, f6, Rg, Rh, Ri)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kv
	if kv == 0 {
		B = l
		C = 361
		D = f6
		goto f
	}
	Rj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kv)
	a = m.M
	kw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Rk = *(*int32)(unsafe.Add(a, uint32(kw)+4))
	Rl = m.G9
	Rm = m.G1
	vC = *(*int32)(unsafe.Add(a, uint32(Rm)+uint32(_consts[157])))
	vD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Rk != Rl {
		goto fG
	}
	Rn = m.Env.PyDict_SetItem(m, kw, vC, vD)
	a = m.M
	vE = Rn
fH:
	vF = 0
	if vF <= vE {
		goto fI
	}
	x = l
	y = 361
	z = vF
	A = 1
	goto g
fG:
	Ro = m.Env.PyObject_SetItem(m, kw, vC, vD)
	a = m.M
	vE = Ro
	goto fH
fI:
	kx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vG = *(*int32)(unsafe.Add(a, uint32(kx)))
	if 1073741823 < vG {
		goto bU
	}
	vH = vG + -1
	*(*int32)(unsafe.Add(a, uint32(kx))) = vH
	if vH != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, kx)
	a = m.M
bU:
	ky = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ky
	dl = m.G1
	Rp = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[158])))
	Rq = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[70])))
	Rr = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[1])))
	Rs = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[159])))
	kz = Fn1963(m, dl+639296, 8, Rp, ky, Rq, Rr, Rs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kz
	if kz == 0 {
		B = l
		C = 365
		D = ky
		goto f
	}
	Rt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kz)
	a = m.M
	kA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Ru = *(*int32)(unsafe.Add(a, uint32(kA)+4))
	Rv = m.G9
	Rw = m.G1
	vI = *(*int32)(unsafe.Add(a, uint32(Rw)+uint32(_consts[160])))
	vJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Ru != Rv {
		goto fJ
	}
	Rx = m.Env.PyDict_SetItem(m, kA, vI, vJ)
	a = m.M
	vK = Rx
fK:
	vL = 0
	if vL <= vK {
		goto fL
	}
	x = l
	y = 365
	z = vL
	A = 1
	goto g
fJ:
	Ry = m.Env.PyObject_SetItem(m, kA, vI, vJ)
	a = m.M
	vK = Ry
	goto fK
fL:
	kB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vM = *(*int32)(unsafe.Add(a, uint32(kB)))
	if 1073741823 < vM {
		goto bV
	}
	vN = vM + -1
	*(*int32)(unsafe.Add(a, uint32(kB))) = vN
	if vN != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, kB)
	a = m.M
bV:
	kC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kC
	dm = m.G1
	Rz = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[161])))
	RA = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[70])))
	RB = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[1])))
	RC = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[162])))
	kD = Fn1963(m, dm+639312, 8, Rz, kC, RA, RB, RC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kD
	if kD == 0 {
		B = l
		C = 371
		D = kC
		goto f
	}
	RD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kD)
	a = m.M
	kE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	RE = *(*int32)(unsafe.Add(a, uint32(kE)+4))
	RF = m.G9
	RG = m.G1
	vO = *(*int32)(unsafe.Add(a, uint32(RG)+uint32(_consts[163])))
	vP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if RE != RF {
		goto fM
	}
	RH = m.Env.PyDict_SetItem(m, kE, vO, vP)
	a = m.M
	vQ = RH
fN:
	vR = 0
	if vR <= vQ {
		goto fO
	}
	x = l
	y = 371
	z = vR
	A = 1
	goto g
fM:
	RI = m.Env.PyObject_SetItem(m, kE, vO, vP)
	a = m.M
	vQ = RI
	goto fN
fO:
	kF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vS = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < vS {
		goto bW
	}
	vT = vS + -1
	*(*int32)(unsafe.Add(a, uint32(kF))) = vT
	if vT != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, kF)
	a = m.M
bW:
	kG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kG
	dn = m.G1
	RJ = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[164])))
	RK = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[70])))
	RL = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[1])))
	RM = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[165])))
	kH = Fn1963(m, dn+639328, 8, RJ, kG, RK, RL, RM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kH
	if kH == 0 {
		B = l
		C = 393
		D = kG
		goto f
	}
	RN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kH)
	a = m.M
	kI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	RO = *(*int32)(unsafe.Add(a, uint32(kI)+4))
	RP = m.G9
	RQ = m.G1
	vU = *(*int32)(unsafe.Add(a, uint32(RQ)+uint32(_consts[166])))
	vV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if RO != RP {
		goto fP
	}
	RR = m.Env.PyDict_SetItem(m, kI, vU, vV)
	a = m.M
	vW = RR
fQ:
	vX = 0
	if vX <= vW {
		goto fR
	}
	x = l
	y = 393
	z = vX
	A = 1
	goto g
fP:
	RS = m.Env.PyObject_SetItem(m, kI, vU, vV)
	a = m.M
	vW = RS
	goto fQ
fR:
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vY = *(*int32)(unsafe.Add(a, uint32(kJ)))
	if 1073741823 < vY {
		goto bX
	}
	vZ = vY + -1
	*(*int32)(unsafe.Add(a, uint32(kJ))) = vZ
	if vZ != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, kJ)
	a = m.M
bX:
	v0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v0
	RT = m.G1
	RU = *(*int32)(unsafe.Add(a, uint32(RT)+uint32(_consts[120])))
	RV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	kK = Fn1967(m, bH, RU, l, RV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kK
	if kK == 0 {
		B = l
		C = 277
		D = v0
		goto f
	}
	RW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kK)
	a = m.M
	v1 = 0
	kL = 1
	v2 = m.G1
	RX = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[1])))
	RY = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[120])))
	RZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	R0 = m.Env.PyDict_SetItem(m, RX, RY, RZ)
	a = m.M
	if !(v1 <= R0) {
		x = l
		y = 277
		z = v1
		A = kL
		goto g
	}
	kM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	v3 = *(*int32)(unsafe.Add(a, uint32(kM)))
	if 1073741823 < v3 {
		goto bY
	}
	v4 = v3 + -1
	*(*int32)(unsafe.Add(a, uint32(kM))) = v4
	if v4 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, kM)
	a = m.M
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	kN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	v5 = *(*int32)(unsafe.Add(a, uint32(kN)))
	if 1073741823 < v5 {
		goto bZ
	}
	v6 = v5 + -1
	*(*int32)(unsafe.Add(a, uint32(kN))) = v6
	if v6 != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, kN)
	a = m.M
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	v7 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < v7 {
		goto b0
	}
	v8 = v7 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = v8
	if v8 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
b0:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = do
	v9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < v9 {
		goto b1
	}
	wa = v9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = wa
	if wa != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
b1:
	f7 = 421
	R1 = m.G1
	R2 = *(*int32)(unsafe.Add(a, uint32(R1)+uint32(_consts[49])))
	av = Fn1962(m, R2)
	a = m.M
	if av == 0 {
		FO = kL
		goto b2
	}
	R3 = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(R3)+uint32(_consts[167])))
	R4 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	wc = *(*int32)(unsafe.Add(a, uint32(R4)+72))
	if wc == 0 {
		goto fS
	}
	R5 = m.T0[wc].(func(*base.Module, int32, int32) int32)(m, av, wb)
	a = m.M
	bI = R5
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bI
	if bI != 0 {
		goto fU
	}
	c = av
	d = f7
	e = 0
	f = do
	g = kL
	goto a
b2:
	FP = 0
	c = FP
	d = f7
	e = FP
	f = do
	g = FO
	goto a
fS:
	R6 = m.Env.PyObject_GetAttr(m, av, wb)
	a = m.M
	bI = R6
	goto fT
fU:
	wd = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < wd {
		goto b3
	}
	we = wd + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = we
	if we != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bI
	f8 = 1
	u = m.Env.PyTuple_FromArray(m, b+64, f8)
	a = m.M
	if u == 0 {
		FO = f8
		goto b2
	}
	wf = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < wf {
		goto b4
	}
	wg = wf + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = wg
	if wg != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	wh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < wh {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = wh + 1
fV:
	wi = Fn1964(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = wi
	if wi == 0 {
		gf = u
		gg = f7
		gh = do
		gi = f8
		goto v
	}
	wj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < wj {
		goto b5
	}
	wk = wj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = wk
	if wk != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
b5:
	R7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	kO = Fn1965(m, R7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kO
	if kO == 0 {
		gf = u
		gg = f7
		gh = do
		gi = f8
		goto v
	}
	wl = m.G1
	R8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	wm = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[168])))
	R9 = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[70])))
	kP = Fn1966(m, kO, R8, wm, wm, R9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kP
	if kP == 0 {
		B = u
		C = 421
		D = 0
		goto f
	}
	Sa = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Sa == u {
		goto fW
	}
	wn = 0
	Sb = m.G1
	Sc = m.Env.PyDict_SetItemString(m, kP, Sb+83216, u)
	a = m.M
	if !(wn <= Sc) {
		x = u
		y = 421
		z = wn
		A = 1
		goto g
	}
fW:
	wo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < wo {
		goto b6
	}
	wp = wo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = wp
	if wp != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
b6:
	h = 1
	wq = 423
	dp = m.G1
	kQ = 0
	Sd = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[169])))
	Se = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[70])))
	Sf = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[1])))
	Sg = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[170])))
	aw = Fn1963(m, dp+639344, kQ, Sd, kQ, Se, Sf, Sg)
	a = m.M
	if aw == kQ {
		i = wq
		j = h
		goto b
	}
	Sh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	kR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Si = *(*int32)(unsafe.Add(a, uint32(kR)+4))
	Sj = m.G9
	Sk = m.G1
	wr = *(*int32)(unsafe.Add(a, uint32(Sk)+uint32(_consts[95])))
	if Si != Sj {
		goto fX
	}
	Sl = m.Env.PyDict_SetItem(m, kR, wr, aw)
	a = m.M
	ws = Sl
fY:
	wt = 0
	if wt <= ws {
		goto fZ
	}
	c = aw
	d = wq
	e = 0
	f = wt
	g = h
	goto a
fX:
	Sm = m.Env.PyObject_SetItem(m, kR, wr, aw)
	a = m.M
	ws = Sm
	goto fY
fZ:
	wu = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < wu {
		goto b7
	}
	wv = wu + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = wv
	if wv != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
b7:
	ww = 455
	dq = m.G1
	kS = 0
	Sn = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[171])))
	So = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[70])))
	Sp = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[1])))
	Sq = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[172])))
	ax = Fn1963(m, dq+639360, kS, Sn, kS, So, Sp, Sq)
	a = m.M
	if ax == kS {
		i = ww
		j = h
		goto b
	}
	Sr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	kT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ss = *(*int32)(unsafe.Add(a, uint32(kT)+4))
	St = m.G9
	Su = m.G1
	wx = *(*int32)(unsafe.Add(a, uint32(Su)+uint32(_consts[126])))
	if Ss != St {
		goto f0
	}
	Sv = m.Env.PyDict_SetItem(m, kT, wx, ax)
	a = m.M
	wy = Sv
f1:
	wz = 0
	if wz <= wy {
		goto f2
	}
	c = ax
	d = ww
	e = 0
	f = wz
	g = h
	goto a
f0:
	Sw = m.Env.PyObject_SetItem(m, kT, wx, ax)
	a = m.M
	wy = Sw
	goto f1
f2:
	wA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < wA {
		goto b8
	}
	wB = wA + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = wB
	if wB != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
b8:
	wC = 461
	dr = m.G1
	kU = 0
	Sx = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[173])))
	Sy = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[70])))
	Sz = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[1])))
	SA = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[174])))
	ay = Fn1963(m, dr+639376, kU, Sx, kU, Sy, Sz, SA)
	a = m.M
	if ay == kU {
		i = wC
		j = h
		goto b
	}
	SB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	kV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	SC = *(*int32)(unsafe.Add(a, uint32(kV)+4))
	SD = m.G9
	SE = m.G1
	wD = *(*int32)(unsafe.Add(a, uint32(SE)+uint32(_consts[175])))
	if SC != SD {
		goto f3
	}
	SF = m.Env.PyDict_SetItem(m, kV, wD, ay)
	a = m.M
	wE = SF
f4:
	wF = 0
	if wF <= wE {
		goto f5
	}
	c = ay
	d = wC
	e = 0
	f = wF
	g = h
	goto a
f3:
	SG = m.Env.PyObject_SetItem(m, kV, wD, ay)
	a = m.M
	wE = SG
	goto f4
f5:
	wG = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < wG {
		goto b9
	}
	wH = wG + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = wH
	if wH != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
b9:
	wI = 465
	ds = m.G1
	kW = 0
	SH = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[176])))
	SI = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[70])))
	SJ = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[1])))
	SK = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[177])))
	az = Fn1963(m, ds+639392, kW, SH, kW, SI, SJ, SK)
	a = m.M
	if az == kW {
		i = wI
		j = h
		goto b
	}
	SL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	kX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	SM = *(*int32)(unsafe.Add(a, uint32(kX)+4))
	SN = m.G9
	SO = m.G1
	wJ = *(*int32)(unsafe.Add(a, uint32(SO)+uint32(_consts[178])))
	if SM != SN {
		goto f6
	}
	SP = m.Env.PyDict_SetItem(m, kX, wJ, az)
	a = m.M
	wK = SP
f7:
	wL = 0
	if wL <= wK {
		goto f8
	}
	c = az
	d = wI
	e = 0
	f = wL
	g = h
	goto a
f6:
	SQ = m.Env.PyObject_SetItem(m, kX, wJ, az)
	a = m.M
	wK = SQ
	goto f7
f8:
	wM = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < wM {
		goto ca
	}
	wN = wM + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = wN
	if wN != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ca:
	wO = 484
	dt = m.G1
	kY = 0
	SR = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[179])))
	SS = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[70])))
	ST = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[1])))
	SU = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[180])))
	aA = Fn1963(m, dt+639408, kY, SR, kY, SS, ST, SU)
	a = m.M
	if aA == kY {
		i = wO
		j = h
		goto b
	}
	SV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	SW = *(*int32)(unsafe.Add(a, uint32(kZ)+4))
	SX = m.G9
	SY = m.G1
	wP = *(*int32)(unsafe.Add(a, uint32(SY)+uint32(_consts[181])))
	if SW != SX {
		goto f9
	}
	SZ = m.Env.PyDict_SetItem(m, kZ, wP, aA)
	a = m.M
	wQ = SZ
ga:
	wR = 0
	if wR <= wQ {
		goto gb
	}
	c = aA
	d = wO
	e = 0
	f = wR
	g = h
	goto a
f9:
	S0 = m.Env.PyObject_SetItem(m, kZ, wP, aA)
	a = m.M
	wQ = S0
	goto ga
gb:
	wS = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < wS {
		goto cb
	}
	wT = wS + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = wT
	if wT != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
cb:
	wU = 499
	du = m.G1
	k0 = 0
	S1 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[182])))
	S2 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[70])))
	S3 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[1])))
	S4 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[183])))
	aB = Fn1963(m, du+639424, k0, S1, k0, S2, S3, S4)
	a = m.M
	if aB == k0 {
		i = wU
		j = h
		goto b
	}
	S5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	S6 = *(*int32)(unsafe.Add(a, uint32(k1)+4))
	S7 = m.G9
	S8 = m.G1
	wV = *(*int32)(unsafe.Add(a, uint32(S8)+uint32(_consts[184])))
	if S6 != S7 {
		goto gc
	}
	S9 = m.Env.PyDict_SetItem(m, k1, wV, aB)
	a = m.M
	wW = S9
gd:
	wX = 0
	if wX <= wW {
		goto ge
	}
	c = aB
	d = wU
	e = 0
	f = wX
	g = h
	goto a
gc:
	Ta = m.Env.PyObject_SetItem(m, k1, wV, aB)
	a = m.M
	wW = Ta
	goto gd
ge:
	wY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < wY {
		goto cc
	}
	wZ = wY + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = wZ
	if wZ != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
cc:
	k2 = 503
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		L = k2
		goto h
	}
	w0 = 0
	Tb = m.G1
	Tc = *(*int32)(unsafe.Add(a, uint32(Tb)+uint32(_consts[185])))
	Td = m.G5
	Te = m.Env.PyDict_SetItem(m, ac, Tc, Td)
	a = m.M
	if Te < w0 {
		nI = w0
		goto E
	}
	w1 = 0
	Tf = m.G1
	Tg = *(*int32)(unsafe.Add(a, uint32(Tf)+uint32(_consts[186])))
	Th = m.G5
	Ti = m.Env.PyDict_SetItem(m, ac, Tg, Th)
	a = m.M
	if Ti < w1 {
		nI = w1
		goto E
	}
	f9 = 0
	dv = m.G1
	Tj = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[187])))
	Tk = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[70])))
	Tl = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[1])))
	Tm = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[188])))
	U = Fn1963(m, dv+639440, f9, Tj, f9, Tk, Tl, Tm)
	a = m.M
	if U == f9 {
		nI = f9
		goto E
	}
	Tn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	To = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(To)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(U)+64)) = k3
	w2 = *(*int32)(unsafe.Add(a, uint32(k3)))
	if 1073741823 < w2 {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(k3))) = w2 + 1
gf:
	*(*int32)(unsafe.Add(a, uint32(U)+68)) = ac
	dw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dw {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dw + 1
	if dw == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dw
	if dw != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
F:
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Tp = *(*int32)(unsafe.Add(a, uint32(k4)+4))
	Tq = m.G9
	Tr = m.G1
	w3 = *(*int32)(unsafe.Add(a, uint32(Tr)+uint32(_consts[189])))
	if Tp != Tq {
		goto gg
	}
	Ts = m.Env.PyDict_SetItem(m, k4, w3, U)
	a = m.M
	w4 = Ts
gh:
	if 0 <= w4 {
		goto gi
	}
	w5 = 0
	c = w5
	d = k2
	e = w5
	f = U
	g = h
	goto a
h:
	q = L
	r = 0
	s = h
	goto d
E:
	c = ac
	d = k2
	e = 0
	f = nI
	g = h
	goto a
gg:
	Tt = m.Env.PyObject_SetItem(m, k4, w3, U)
	a = m.M
	w4 = Tt
	goto gh
gi:
	w6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < w6 {
		goto cd
	}
	w7 = w6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = w7
	if w7 != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
cd:
	k5 = 508
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		L = k5
		goto h
	}
	Tu = m.G1
	Tv = *(*int32)(unsafe.Add(a, uint32(Tu)+uint32(_consts[190])))
	Tw = m.G30
	Tx = m.Env.PyDict_SetItem(m, H, Tv, Tw)
	a = m.M
	if Tx < 0 {
		goto m
	}
	Ty = m.G1
	Tz = *(*int32)(unsafe.Add(a, uint32(Ty)+uint32(_consts[191])))
	TA = m.G5
	TB = m.Env.PyDict_SetItem(m, H, Tz, TA)
	a = m.M
	if TB < 0 {
		goto m
	}
	TC = m.G1
	TD = *(*int32)(unsafe.Add(a, uint32(TC)+uint32(_consts[185])))
	TE = m.G5
	TF = m.Env.PyDict_SetItem(m, H, TD, TE)
	a = m.M
	if TF < 0 {
		goto m
	}
	TG = m.G1
	TH = *(*int32)(unsafe.Add(a, uint32(TG)+uint32(_consts[186])))
	TI = m.G5
	TJ = m.Env.PyDict_SetItem(m, H, TH, TI)
	a = m.M
	if TJ < 0 {
		goto m
	}
	TK = m.G1
	TL = *(*int32)(unsafe.Add(a, uint32(TK)+uint32(_consts[192])))
	TM = m.G5
	TN = m.Env.PyDict_SetItem(m, H, TL, TM)
	a = m.M
	if TN < 0 {
		goto m
	}
	TO = m.G1
	TP = *(*int32)(unsafe.Add(a, uint32(TO)+uint32(_consts[193])))
	TQ = m.G5
	TR = m.Env.PyDict_SetItem(m, H, TP, TQ)
	a = m.M
	if TR < 0 {
		goto m
	}
	TS = m.G1
	TT = *(*int32)(unsafe.Add(a, uint32(TS)+uint32(_consts[194])))
	TU = m.G31
	TV = m.Env.PyDict_SetItem(m, H, TT, TU)
	a = m.M
	if TV < 0 {
		goto m
	}
	TW = m.G1
	TX = *(*int32)(unsafe.Add(a, uint32(TW)+uint32(_consts[195])))
	TY = m.G5
	TZ = m.Env.PyDict_SetItem(m, H, TX, TY)
	a = m.M
	if TZ < 0 {
		goto m
	}
	dx = m.G1
	k6 = 0
	T1 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[196])))
	T2 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[70])))
	T3 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[1])))
	T4 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[197])))
	V = Fn1963(m, dx+639456, k6, T1, k6, T2, T3, T4)
	a = m.M
	if V == k6 {
		goto m
	}
	T5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	T6 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(T6)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(V)+64)) = k7
	w8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	if 1073741823 < w8 {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(k7))) = w8 + 1
gj:
	*(*int32)(unsafe.Add(a, uint32(V)+68)) = H
	dy = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dy {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dy + 1
	if dy == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dy
	if dy != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	T7 = *(*int32)(unsafe.Add(a, uint32(k8)+4))
	T8 = m.G9
	T9 = m.G1
	w9 = *(*int32)(unsafe.Add(a, uint32(T9)+uint32(_consts[198])))
	if T7 != T8 {
		goto gk
	}
	Ua = m.Env.PyDict_SetItem(m, k8, w9, V)
	a = m.M
	xa = Ua
gl:
	xb = 0
	if xb <= xa {
		goto gm
	}
	c = V
	d = k5
	e = 0
	f = xb
	g = h
	goto a
m:
	FN = 0
	c = FN
	d = k5
	e = FN
	f = H
	g = h
	goto a
gk:
	Ub = m.Env.PyObject_SetItem(m, k8, w9, V)
	a = m.M
	xa = Ub
	goto gl
gm:
	xc = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < xc {
		goto ce
	}
	xd = xc + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = xd
	if xd != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ce:
	xe = 519
	dz = m.G1
	k9 = 0
	Uc = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[199])))
	Ud = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[70])))
	Ue = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[1])))
	Uf = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[200])))
	ad = Fn1963(m, dz+639472, k9, Uc, k9, Ud, Ue, Uf)
	a = m.M
	if ad == k9 {
		i = xe
		j = h
		goto b
	}
	Ug = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	Uh = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(Uh)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = la
	xf = *(*int32)(unsafe.Add(a, uint32(la)))
	if 1073741823 < xf {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(la))) = xf + 1
gn:
	lb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ui = *(*int32)(unsafe.Add(a, uint32(lb)+4))
	Uj = m.G9
	Uk = m.G1
	xg = *(*int32)(unsafe.Add(a, uint32(Uk)+uint32(_consts[202])))
	if Ui != Uj {
		goto gp
	}
	Ul = m.Env.PyDict_SetItem(m, lb, xg, ad)
	a = m.M
	xh = Ul
gq:
	xi = 0
	if xi <= xh {
		goto gr
	}
	c = ad
	d = xe
	e = 0
	f = xi
	g = h
	goto a
gp:
	Um = m.Env.PyObject_SetItem(m, lb, xg, ad)
	a = m.M
	xh = Um
	goto gq
gr:
	xj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < xj {
		goto cf
	}
	xk = xj + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = xk
	if xk != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cf:
	xl = 524
	dA = m.G1
	lc = 0
	Un = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[203])))
	Uo = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[70])))
	Up = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[1])))
	Uq = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[204])))
	ae = Fn1963(m, dA+639488, lc, Un, lc, Uo, Up, Uq)
	a = m.M
	if ae == lc {
		i = xl
		j = h
		goto b
	}
	Ur = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	Us = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(Us)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(ae)+64)) = ld
	xm = *(*int32)(unsafe.Add(a, uint32(ld)))
	if 1073741823 < xm {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(ld))) = xm + 1
gs:
	le = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ut = *(*int32)(unsafe.Add(a, uint32(le)+4))
	Uu = m.G9
	Uv = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(Uv)+uint32(_consts[206])))
	if Ut != Uu {
		goto gt
	}
	Uw = m.Env.PyDict_SetItem(m, le, xn, ae)
	a = m.M
	xo = Uw
gu:
	xp = 0
	if xp <= xo {
		goto gv
	}
	c = ae
	d = xl
	e = 0
	f = xp
	g = h
	goto a
gt:
	Ux = m.Env.PyObject_SetItem(m, le, xn, ae)
	a = m.M
	xo = Ux
	goto gu
gv:
	xq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < xq {
		goto cg
	}
	xr = xq + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = xr
	if xr != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cg:
	xs = 529
	dB = m.G1
	lf = 0
	Uy = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[207])))
	Uz = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[70])))
	UA = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[1])))
	UB = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[208])))
	af = Fn1963(m, dB+639504, lf, Uy, lf, Uz, UA, UB)
	a = m.M
	if af == lf {
		i = xs
		j = h
		goto b
	}
	UC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	UD = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(UD)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(af)+64)) = lg
	xt = *(*int32)(unsafe.Add(a, uint32(lg)))
	if 1073741823 < xt {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(lg))) = xt + 1
gw:
	lh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	UE = *(*int32)(unsafe.Add(a, uint32(lh)+4))
	UF = m.G9
	UG = m.G1
	xu = *(*int32)(unsafe.Add(a, uint32(UG)+uint32(_consts[209])))
	if UE != UF {
		goto gx
	}
	UH = m.Env.PyDict_SetItem(m, lh, xu, af)
	a = m.M
	xv = UH
gy:
	xw = 0
	if xw <= xv {
		goto gz
	}
	c = af
	d = xs
	e = 0
	f = xw
	g = h
	goto a
gx:
	UI = m.Env.PyObject_SetItem(m, lh, xu, af)
	a = m.M
	xv = UI
	goto gy
gz:
	xx = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < xx {
		goto ch
	}
	xy = xx + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = xy
	if xy != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ch:
	xz = 534
	dC = m.G1
	UJ = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[210])))
	xA = 0
	UK = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[70])))
	UL = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[1])))
	UM = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[211])))
	ag = Fn1963(m, dC+639520, 8, UJ, xA, UK, UL, UM)
	a = m.M
	if ag == xA {
		i = xz
		j = h
		goto b
	}
	UN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	UO = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(UO)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(ag)+64)) = li
	xB = *(*int32)(unsafe.Add(a, uint32(li)))
	if 1073741823 < xB {
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(li))) = xB + 1
gA:
	lj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	UP = *(*int32)(unsafe.Add(a, uint32(lj)+4))
	UQ = m.G9
	UR = m.G1
	xC = *(*int32)(unsafe.Add(a, uint32(UR)+uint32(_consts[212])))
	if UP != UQ {
		goto gB
	}
	US = m.Env.PyDict_SetItem(m, lj, xC, ag)
	a = m.M
	xD = US
gC:
	xE = 0
	if xE <= xD {
		goto gD
	}
	c = ag
	d = xz
	e = 0
	f = xE
	g = h
	goto a
gB:
	UT = m.Env.PyObject_SetItem(m, lj, xC, ag)
	a = m.M
	xD = UT
	goto gC
gD:
	xF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < xF {
		goto ci
	}
	xG = xF + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = xG
	if xG != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ci:
	xH = 540
	dD = m.G1
	lk = 0
	UU = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[213])))
	UV = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[70])))
	UW = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[1])))
	UX = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[214])))
	aC = Fn1963(m, dD+639536, lk, UU, lk, UV, UW, UX)
	a = m.M
	if aC == lk {
		i = xH
		j = h
		goto b
	}
	UY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	ll = *(*int32)(unsafe.Add(a, uint32(b)+56))
	UZ = *(*int32)(unsafe.Add(a, uint32(ll)+4))
	U0 = m.G9
	U1 = m.G1
	xI = *(*int32)(unsafe.Add(a, uint32(U1)+uint32(_consts[215])))
	if UZ != U0 {
		goto gE
	}
	U2 = m.Env.PyDict_SetItem(m, ll, xI, aC)
	a = m.M
	xJ = U2
gF:
	xK = 0
	if xK <= xJ {
		goto gG
	}
	c = aC
	d = xH
	e = 0
	f = xK
	g = h
	goto a
gE:
	U3 = m.Env.PyObject_SetItem(m, ll, xI, aC)
	a = m.M
	xJ = U3
	goto gF
gG:
	xL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < xL {
		goto cj
	}
	xM = xL + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = xM
	if xM != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
cj:
	xN = 549
	dE = m.G1
	lm = 0
	U4 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[216])))
	U5 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[70])))
	U6 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[1])))
	U7 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[217])))
	aD = Fn1963(m, dE+639552, lm, U4, lm, U5, U6, U7)
	a = m.M
	if aD == lm {
		i = xN
		j = h
		goto b
	}
	U8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	ln = *(*int32)(unsafe.Add(a, uint32(b)+56))
	U9 = *(*int32)(unsafe.Add(a, uint32(ln)+4))
	Va = m.G9
	Vb = m.G1
	xO = *(*int32)(unsafe.Add(a, uint32(Vb)+uint32(_consts[218])))
	if U9 != Va {
		goto gH
	}
	Vc = m.Env.PyDict_SetItem(m, ln, xO, aD)
	a = m.M
	xP = Vc
gI:
	xQ = 0
	if xQ <= xP {
		goto gJ
	}
	c = aD
	d = xN
	e = 0
	f = xQ
	g = h
	goto a
gH:
	Vd = m.Env.PyObject_SetItem(m, ln, xO, aD)
	a = m.M
	xP = Vd
	goto gI
gJ:
	xR = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < xR {
		goto ck
	}
	xS = xR + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = xS
	if xS != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ck:
	xT = 553
	dF = m.G1
	lo = 0
	Ve = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[219])))
	Vf = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[70])))
	Vg = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[1])))
	Vh = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[220])))
	aE = Fn1963(m, dF+639568, lo, Ve, lo, Vf, Vg, Vh)
	a = m.M
	if aE == lo {
		i = xT
		j = h
		goto b
	}
	Vi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	lp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Vj = *(*int32)(unsafe.Add(a, uint32(lp)+4))
	Vk = m.G9
	Vl = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(Vl)+uint32(_consts[221])))
	if Vj != Vk {
		goto gK
	}
	Vm = m.Env.PyDict_SetItem(m, lp, xU, aE)
	a = m.M
	xV = Vm
gL:
	xW = 0
	if xW <= xV {
		goto gM
	}
	c = aE
	d = xT
	e = 0
	f = xW
	g = h
	goto a
gK:
	Vn = m.Env.PyObject_SetItem(m, lp, xU, aE)
	a = m.M
	xV = Vn
	goto gL
gM:
	xX = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < xX {
		goto cl
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = xY
	if xY != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
cl:
	xZ = 557
	dG = m.G1
	lq = 0
	Vo = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[222])))
	Vp = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[70])))
	Vq = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[1])))
	Vr = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[223])))
	aF = Fn1963(m, dG+639584, lq, Vo, lq, Vp, Vq, Vr)
	a = m.M
	if aF == lq {
		i = xZ
		j = h
		goto b
	}
	Vs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	lr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Vt = *(*int32)(unsafe.Add(a, uint32(lr)+4))
	Vu = m.G9
	Vv = m.G1
	x0 = *(*int32)(unsafe.Add(a, uint32(Vv)+uint32(_consts[224])))
	if Vt != Vu {
		goto gN
	}
	Vw = m.Env.PyDict_SetItem(m, lr, x0, aF)
	a = m.M
	x1 = Vw
gO:
	x2 = 0
	if x2 <= x1 {
		goto gP
	}
	c = aF
	d = xZ
	e = 0
	f = x2
	g = h
	goto a
gN:
	Vx = m.Env.PyObject_SetItem(m, lr, x0, aF)
	a = m.M
	x1 = Vx
	goto gO
gP:
	x3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < x3 {
		goto cm
	}
	x4 = x3 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = x4
	if x4 != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
cm:
	x5 = 561
	dH = m.G1
	ls = 0
	Vy = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[225])))
	Vz = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[70])))
	VA = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[1])))
	VB = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[226])))
	aG = Fn1963(m, dH+639600, ls, Vy, ls, Vz, VA, VB)
	a = m.M
	if aG == ls {
		i = x5
		j = h
		goto b
	}
	VC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	lt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	VD = *(*int32)(unsafe.Add(a, uint32(lt)+4))
	VE = m.G9
	VF = m.G1
	x6 = *(*int32)(unsafe.Add(a, uint32(VF)+uint32(_consts[227])))
	if VD != VE {
		goto gQ
	}
	VG = m.Env.PyDict_SetItem(m, lt, x6, aG)
	a = m.M
	x7 = VG
gR:
	x8 = 0
	if x8 <= x7 {
		goto gS
	}
	c = aG
	d = x5
	e = 0
	f = x8
	g = h
	goto a
gQ:
	VH = m.Env.PyObject_SetItem(m, lt, x6, aG)
	a = m.M
	x7 = VH
	goto gR
gS:
	x9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < x9 {
		goto cn
	}
	ya = x9 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ya
	if ya != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
cn:
	yb = 566
	dI = m.G1
	lu = 0
	VI = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[228])))
	VJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[70])))
	VK = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[1])))
	VL = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[229])))
	aH = Fn1963(m, dI+639616, lu, VI, lu, VJ, VK, VL)
	a = m.M
	if aH == lu {
		i = yb
		j = h
		goto b
	}
	VM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	lv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	VN = *(*int32)(unsafe.Add(a, uint32(lv)+4))
	VO = m.G9
	VP = m.G1
	yc = *(*int32)(unsafe.Add(a, uint32(VP)+uint32(_consts[230])))
	if VN != VO {
		goto gT
	}
	VQ = m.Env.PyDict_SetItem(m, lv, yc, aH)
	a = m.M
	yd = VQ
gU:
	ye = 0
	if ye <= yd {
		goto gV
	}
	c = aH
	d = yb
	e = 0
	f = ye
	g = h
	goto a
gT:
	VR = m.Env.PyObject_SetItem(m, lv, yc, aH)
	a = m.M
	yd = VR
	goto gU
gV:
	yf = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < yf {
		goto co
	}
	yg = yf + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = yg
	if yg != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
co:
	yh = 575
	dJ = m.G1
	VS = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[231])))
	yi = 0
	VT = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[70])))
	VU = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[1])))
	VV = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[232])))
	aI = Fn1963(m, dJ+639632, 8, VS, yi, VT, VU, VV)
	a = m.M
	if aI == yi {
		i = yh
		j = h
		goto b
	}
	VW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	lw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	VX = *(*int32)(unsafe.Add(a, uint32(lw)+4))
	VY = m.G9
	VZ = m.G1
	yj = *(*int32)(unsafe.Add(a, uint32(VZ)+uint32(_consts[233])))
	if VX != VY {
		goto gW
	}
	V0 = m.Env.PyDict_SetItem(m, lw, yj, aI)
	a = m.M
	yk = V0
gX:
	yl = 0
	if yl <= yk {
		goto gY
	}
	c = aI
	d = yh
	e = 0
	f = yl
	g = h
	goto a
gW:
	V1 = m.Env.PyObject_SetItem(m, lw, yj, aI)
	a = m.M
	yk = V1
	goto gX
gY:
	ym = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ym {
		goto cp
	}
	yn = ym + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = yn
	if yn != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
cp:
	yo = 600
	dK = m.G1
	V2 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[234])))
	yp = 0
	V3 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[70])))
	V4 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[1])))
	V5 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[235])))
	ah = Fn1963(m, dK+639648, 8, V2, yp, V3, V4, V5)
	a = m.M
	if ah == yp {
		i = yo
		j = h
		goto b
	}
	V6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	V7 = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(V7)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(ah)+64)) = lx
	yq = *(*int32)(unsafe.Add(a, uint32(lx)))
	if 1073741823 < yq {
		goto gZ
	}
	*(*int32)(unsafe.Add(a, uint32(lx))) = yq + 1
gZ:
	ly = *(*int32)(unsafe.Add(a, uint32(b)+56))
	V8 = *(*int32)(unsafe.Add(a, uint32(ly)+4))
	V9 = m.G9
	Wa = m.G1
	yr = *(*int32)(unsafe.Add(a, uint32(Wa)+uint32(_consts[236])))
	if V8 != V9 {
		goto g0
	}
	Wb = m.Env.PyDict_SetItem(m, ly, yr, ah)
	a = m.M
	ys = Wb
g1:
	yt = 0
	if yt <= ys {
		goto g2
	}
	c = ah
	d = yo
	e = 0
	f = yt
	g = h
	goto a
g0:
	Wc = m.Env.PyObject_SetItem(m, ly, yr, ah)
	a = m.M
	ys = Wc
	goto g1
g2:
	yu = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < yu {
		goto cq
	}
	yv = yu + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = yv
	if yv != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
cq:
	yw = 624
	dL = m.G1
	lz = 0
	Wd = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[237])))
	We = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[70])))
	Wf = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[1])))
	Wg = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[238])))
	aJ = Fn1963(m, dL+639664, lz, Wd, lz, We, Wf, Wg)
	a = m.M
	if aJ == lz {
		i = yw
		j = h
		goto b
	}
	Wh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	lA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Wi = *(*int32)(unsafe.Add(a, uint32(lA)+4))
	Wj = m.G9
	Wk = m.G1
	yx = *(*int32)(unsafe.Add(a, uint32(Wk)+uint32(_consts[239])))
	if Wi != Wj {
		goto g3
	}
	Wl = m.Env.PyDict_SetItem(m, lA, yx, aJ)
	a = m.M
	yy = Wl
g4:
	yz = 0
	if yz <= yy {
		goto g5
	}
	c = aJ
	d = yw
	e = 0
	f = yz
	g = h
	goto a
g3:
	Wm = m.Env.PyObject_SetItem(m, lA, yx, aJ)
	a = m.M
	yy = Wm
	goto g4
g5:
	yA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < yA {
		goto cr
	}
	yB = yA + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = yB
	if yB != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
cr:
	yC = 634
	dM = m.G1
	lB = 0
	Wn = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[240])))
	Wo = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[70])))
	Wp = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[1])))
	Wq = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[241])))
	aK = Fn1963(m, dM+639680, lB, Wn, lB, Wo, Wp, Wq)
	a = m.M
	if aK == lB {
		i = yC
		j = h
		goto b
	}
	Wr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	lC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ws = *(*int32)(unsafe.Add(a, uint32(lC)+4))
	Wt = m.G9
	Wu = m.G1
	yD = *(*int32)(unsafe.Add(a, uint32(Wu)+uint32(_consts[242])))
	if Ws != Wt {
		goto g6
	}
	Wv = m.Env.PyDict_SetItem(m, lC, yD, aK)
	a = m.M
	yE = Wv
g7:
	yF = 0
	if yF <= yE {
		goto g8
	}
	c = aK
	d = yC
	e = 0
	f = yF
	g = h
	goto a
g6:
	Ww = m.Env.PyObject_SetItem(m, lC, yD, aK)
	a = m.M
	yE = Ww
	goto g7
g8:
	yG = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < yG {
		goto cs
	}
	yH = yG + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = yH
	if yH != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
cs:
	yI = 641
	dN = m.G1
	lD = 0
	Wx = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[243])))
	Wy = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[70])))
	Wz = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[1])))
	WA = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[244])))
	aL = Fn1963(m, dN+639696, lD, Wx, lD, Wy, Wz, WA)
	a = m.M
	if aL == lD {
		i = yI
		j = h
		goto b
	}
	WB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	lE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	WC = *(*int32)(unsafe.Add(a, uint32(lE)+4))
	WD = m.G9
	WE = m.G1
	yJ = *(*int32)(unsafe.Add(a, uint32(WE)+uint32(_consts[245])))
	if WC != WD {
		goto g9
	}
	WF = m.Env.PyDict_SetItem(m, lE, yJ, aL)
	a = m.M
	yK = WF
ha:
	yL = 0
	if yL <= yK {
		goto hb
	}
	c = aL
	d = yI
	e = 0
	f = yL
	g = h
	goto a
g9:
	WG = m.Env.PyObject_SetItem(m, lE, yJ, aL)
	a = m.M
	yK = WG
	goto ha
hb:
	yM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < yM {
		goto ct
	}
	yN = yM + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = yN
	if yN != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ct:
	yO = 661
	dO = m.G1
	lF = 0
	WH = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[246])))
	WI = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[70])))
	WJ = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[1])))
	WK = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[247])))
	aM = Fn1963(m, dO+639712, lF, WH, lF, WI, WJ, WK)
	a = m.M
	if aM == lF {
		i = yO
		j = h
		goto b
	}
	WL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	lG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	WM = *(*int32)(unsafe.Add(a, uint32(lG)+4))
	WN = m.G9
	WO = m.G1
	yP = *(*int32)(unsafe.Add(a, uint32(WO)+uint32(_consts[248])))
	if WM != WN {
		goto hc
	}
	WP = m.Env.PyDict_SetItem(m, lG, yP, aM)
	a = m.M
	yQ = WP
hd:
	yR = 0
	if yR <= yQ {
		goto he
	}
	c = aM
	d = yO
	e = 0
	f = yR
	g = h
	goto a
hc:
	WQ = m.Env.PyObject_SetItem(m, lG, yP, aM)
	a = m.M
	yQ = WQ
	goto hd
he:
	yS = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < yS {
		goto cu
	}
	yT = yS + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = yT
	if yT != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cu:
	yU = 677
	dP = m.G1
	lH = 0
	WR = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[249])))
	WS = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[70])))
	WT = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[1])))
	WU = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[250])))
	aN = Fn1963(m, dP+639728, lH, WR, lH, WS, WT, WU)
	a = m.M
	if aN == lH {
		i = yU
		j = h
		goto b
	}
	WV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	lI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	WW = *(*int32)(unsafe.Add(a, uint32(lI)+4))
	WX = m.G9
	WY = m.G1
	yV = *(*int32)(unsafe.Add(a, uint32(WY)+uint32(_consts[251])))
	if WW != WX {
		goto hf
	}
	WZ = m.Env.PyDict_SetItem(m, lI, yV, aN)
	a = m.M
	yW = WZ
hg:
	yX = 0
	if yX <= yW {
		goto hh
	}
	c = aN
	d = yU
	e = 0
	f = yX
	g = h
	goto a
hf:
	W0 = m.Env.PyObject_SetItem(m, lI, yV, aN)
	a = m.M
	yW = W0
	goto hg
hh:
	yY = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < yY {
		goto cv
	}
	yZ = yY + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = yZ
	if yZ != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cv:
	y0 = 688
	dQ = m.G1
	lJ = 0
	W1 = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[252])))
	W2 = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[70])))
	W3 = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[1])))
	W4 = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[253])))
	aO = Fn1963(m, dQ+639744, lJ, W1, lJ, W2, W3, W4)
	a = m.M
	if aO == lJ {
		i = y0
		j = h
		goto b
	}
	W5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	lK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	W6 = *(*int32)(unsafe.Add(a, uint32(lK)+4))
	W7 = m.G9
	W8 = m.G1
	y1 = *(*int32)(unsafe.Add(a, uint32(W8)+uint32(_consts[254])))
	if W6 != W7 {
		goto hi
	}
	W9 = m.Env.PyDict_SetItem(m, lK, y1, aO)
	a = m.M
	y2 = W9
hj:
	y3 = 0
	if y3 <= y2 {
		goto hk
	}
	c = aO
	d = y0
	e = 0
	f = y3
	g = h
	goto a
hi:
	Xa = m.Env.PyObject_SetItem(m, lK, y1, aO)
	a = m.M
	y2 = Xa
	goto hj
hk:
	y4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < y4 {
		goto cw
	}
	y5 = y4 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = y5
	if y5 != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cw:
	y6 = 726
	dR = m.G1
	lL = 0
	Xb = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[255])))
	Xc = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[70])))
	Xd = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[1])))
	Xe = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[256])))
	aP = Fn1963(m, dR+639760, lL, Xb, lL, Xc, Xd, Xe)
	a = m.M
	if aP == lL {
		i = y6
		j = h
		goto b
	}
	Xf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	lM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Xg = *(*int32)(unsafe.Add(a, uint32(lM)+4))
	Xh = m.G9
	Xi = m.G1
	y7 = *(*int32)(unsafe.Add(a, uint32(Xi)+uint32(_consts[257])))
	if Xg != Xh {
		goto hl
	}
	Xj = m.Env.PyDict_SetItem(m, lM, y7, aP)
	a = m.M
	y8 = Xj
hm:
	y9 = 0
	if y9 <= y8 {
		goto hn
	}
	c = aP
	d = y6
	e = 0
	f = y9
	g = h
	goto a
hl:
	Xk = m.Env.PyObject_SetItem(m, lM, y7, aP)
	a = m.M
	y8 = Xk
	goto hm
hn:
	za = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < za {
		goto cx
	}
	zb = za + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = zb
	if zb != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
cx:
	zc = 734
	dS = m.G1
	lN = 0
	Xl = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[258])))
	Xm = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[70])))
	Xn = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[1])))
	Xo = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[259])))
	aQ = Fn1963(m, dS+639776, lN, Xl, lN, Xm, Xn, Xo)
	a = m.M
	if aQ == lN {
		i = zc
		j = h
		goto b
	}
	Xp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	lO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Xq = *(*int32)(unsafe.Add(a, uint32(lO)+4))
	Xr = m.G9
	Xs = m.G1
	zd = *(*int32)(unsafe.Add(a, uint32(Xs)+uint32(_consts[151])))
	if Xq != Xr {
		goto ho
	}
	Xt = m.Env.PyDict_SetItem(m, lO, zd, aQ)
	a = m.M
	ze = Xt
hp:
	zf = 0
	if zf <= ze {
		goto hq
	}
	c = aQ
	d = zc
	e = 0
	f = zf
	g = h
	goto a
ho:
	Xu = m.Env.PyObject_SetItem(m, lO, zd, aQ)
	a = m.M
	ze = Xu
	goto hp
hq:
	zg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < zg {
		goto cy
	}
	zh = zg + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = zh
	if zh != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
cy:
	zi = 757
	dT = m.G1
	lP = 0
	Xv = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[260])))
	Xw = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[70])))
	Xx = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[1])))
	Xy = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[261])))
	aR = Fn1963(m, dT+639792, lP, Xv, lP, Xw, Xx, Xy)
	a = m.M
	if aR == lP {
		i = zi
		j = h
		goto b
	}
	Xz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	XA = *(*int32)(unsafe.Add(a, uint32(lQ)+4))
	XB = m.G9
	XC = m.G1
	zj = *(*int32)(unsafe.Add(a, uint32(XC)+uint32(_consts[262])))
	if XA != XB {
		goto hr
	}
	XD = m.Env.PyDict_SetItem(m, lQ, zj, aR)
	a = m.M
	zk = XD
hs:
	zl = 0
	if zl <= zk {
		goto ht
	}
	c = aR
	d = zi
	e = 0
	f = zl
	g = h
	goto a
hr:
	XE = m.Env.PyObject_SetItem(m, lQ, zj, aR)
	a = m.M
	zk = XE
	goto hs
ht:
	zm = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < zm {
		goto cz
	}
	zn = zm + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = zn
	if zn != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
cz:
	lR = 761
	dU = m.G1
	lS = 0
	XF = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[263])))
	XG = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[70])))
	XH = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[1])))
	XI = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[264])))
	P = Fn1963(m, dU+639808, lS, XF, lS, XG, XH, XI)
	a = m.M
	if P == lS {
		i = lR
		j = h
		goto b
	}
	XJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	ga = 0
	XK = m.G1
	XL = *(*int32)(unsafe.Add(a, uint32(XK)+uint32(_consts[265])))
	zo = m.Env.PyObject_CallObject(m, XL, ga)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+56)) = zo
	if zo == ga {
		nH = ga
		goto H
	}
	XM = m.G1
	XN = *(*int32)(unsafe.Add(a, uint32(XM)+uint32(_consts[42])))
	aS = Fn1962(m, XN)
	a = m.M
	if aS == 0 {
		nH = ga
		goto H
	}
	XO = m.G1
	zp = *(*int32)(unsafe.Add(a, uint32(XO)+uint32(_consts[266])))
	XP = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	zq = *(*int32)(unsafe.Add(a, uint32(XP)+72))
	if zq == 0 {
		goto hu
	}
	XQ = m.T0[zq].(func(*base.Module, int32, int32) int32)(m, aS, zp)
	a = m.M
	lT = XQ
hv:
	if lT != 0 {
		goto hw
	}
	c = P
	d = lR
	e = 0
	f = aS
	g = h
	goto a
H:
	c = P
	d = lR
	e = 0
	f = nH
	g = h
	goto a
hu:
	XR = m.Env.PyObject_GetAttr(m, aS, zp)
	a = m.M
	lT = XR
	goto hv
hw:
	zr = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < zr {
		goto cA
	}
	zs = zr + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = zs
	if zs != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
cA:
	XS = *(*int32)(unsafe.Add(a, uint32(P)+56))
	*(*int32)(unsafe.Add(a, uint32(XS)+8)) = lT
	XT = m.G2
	*(*int32)(unsafe.Add(a, uint32(P)+72)) = XT + 969
	lU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	XU = *(*int32)(unsafe.Add(a, uint32(lU)+4))
	XV = m.G9
	XW = m.G1
	zt = *(*int32)(unsafe.Add(a, uint32(XW)+uint32(_consts[267])))
	if XU != XV {
		goto hx
	}
	XX = m.Env.PyDict_SetItem(m, lU, zt, P)
	a = m.M
	zu = XX
hy:
	zv = 0
	if zu < zv {
		nH = zv
		goto H
	}
	zw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < zw {
		goto cB
	}
	zx = zw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = zx
	if zx != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
cB:
	zy = 767
	dV = m.G1
	lV = 0
	XZ = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[268])))
	X0 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[70])))
	X1 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[1])))
	X2 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[269])))
	aT = Fn1963(m, dV+639824, lV, XZ, lV, X0, X1, X2)
	a = m.M
	if aT == lV {
		i = zy
		j = h
		goto b
	}
	X3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	lW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	X4 = *(*int32)(unsafe.Add(a, uint32(lW)+4))
	X5 = m.G9
	X6 = m.G1
	zz = *(*int32)(unsafe.Add(a, uint32(X6)+uint32(_consts[270])))
	if X4 != X5 {
		goto hz
	}
	X7 = m.Env.PyDict_SetItem(m, lW, zz, aT)
	a = m.M
	zA = X7
hA:
	zB = 0
	if zB <= zA {
		goto hB
	}
	c = aT
	d = zy
	e = 0
	f = zB
	g = h
	goto a
hx:
	XY = m.Env.PyObject_SetItem(m, lU, zt, P)
	a = m.M
	zu = XY
	goto hy
hz:
	X8 = m.Env.PyObject_SetItem(m, lW, zz, aT)
	a = m.M
	zA = X8
	goto hA
hB:
	zC = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < zC {
		goto cC
	}
	zD = zC + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = zD
	if zD != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
cC:
	zE = 771
	dW = m.G1
	lX = 0
	X9 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[271])))
	Ya = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[70])))
	Yb = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[1])))
	Yc = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[272])))
	aU = Fn1963(m, dW+639840, lX, X9, lX, Ya, Yb, Yc)
	a = m.M
	if aU == lX {
		i = zE
		j = h
		goto b
	}
	Yd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	lY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ye = *(*int32)(unsafe.Add(a, uint32(lY)+4))
	Yf = m.G9
	Yg = m.G1
	zF = *(*int32)(unsafe.Add(a, uint32(Yg)+uint32(_consts[40])))
	if Ye != Yf {
		goto hC
	}
	Yh = m.Env.PyDict_SetItem(m, lY, zF, aU)
	a = m.M
	zG = Yh
hD:
	zH = 0
	if zH <= zG {
		goto hE
	}
	c = aU
	d = zE
	e = 0
	f = zH
	g = h
	goto a
hC:
	Yi = m.Env.PyObject_SetItem(m, lY, zF, aU)
	a = m.M
	zG = Yi
	goto hD
hE:
	zI = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < zI {
		goto cD
	}
	zJ = zI + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = zJ
	if zJ != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
cD:
	lZ = 780
	aV = m.Env.PyDict_New(m)
	a = m.M
	if aV == 0 {
		L = lZ
		goto h
	}
	zK = 0
	Yj = m.G1
	Yk = *(*int32)(unsafe.Add(a, uint32(Yj)+uint32(_consts[195])))
	Yl = m.G5
	Ym = m.Env.PyDict_SetItem(m, aV, Yk, Yl)
	a = m.M
	if Ym < zK {
		FM = zK
		goto cE
	}
	gb = 0
	dX = m.G1
	Yn = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[273])))
	Yo = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[70])))
	Yp = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[1])))
	Yq = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[274])))
	ai = Fn1963(m, dX+639856, gb, Yn, gb, Yo, Yp, Yq)
	a = m.M
	if ai == gb {
		FM = gb
		goto cE
	}
	Yr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+68)) = aV
	dY = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dY {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = dY + 1
	if dY == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = dY
	if dY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
I:
	l1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ys = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Yt = m.G9
	Yu = m.G1
	zL = *(*int32)(unsafe.Add(a, uint32(Yu)+uint32(_consts[275])))
	if Ys != Yt {
		goto hF
	}
	Yv = m.Env.PyDict_SetItem(m, l1, zL, ai)
	a = m.M
	zM = Yv
hG:
	if 0 <= zM {
		goto hH
	}
	zN = 0
	c = zN
	d = lZ
	e = ai
	f = zN
	g = h
	goto a
cE:
	c = aV
	d = lZ
	e = 0
	f = FM
	g = h
	goto a
hF:
	Yw = m.Env.PyObject_SetItem(m, l1, zL, ai)
	a = m.M
	zM = Yw
	goto hG
hH:
	zO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < zO {
		goto cF
	}
	zP = zO + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = zP
	if zP != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
cF:
	l2 = 804
	aW = m.Env.PyDict_New(m)
	a = m.M
	if aW == 0 {
		L = l2
		goto h
	}
	Yx = m.G1
	Yy = *(*int32)(unsafe.Add(a, uint32(Yx)+uint32(_consts[195])))
	Yz = m.G5
	YA = m.Env.PyDict_SetItem(m, aW, Yy, Yz)
	a = m.M
	if YA < 0 {
		goto cG
	}
	dZ = m.G1
	l3 = 0
	YB = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[276])))
	YC = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[70])))
	YD = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[1])))
	YE = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[277])))
	aj = Fn1963(m, dZ+639872, l3, YB, l3, YC, YD, YE)
	a = m.M
	if aj == l3 {
		goto cG
	}
	YF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+68)) = aW
	d0 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < d0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = d0 + 1
	if d0 == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = d0
	if d0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
J:
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	YG = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	YH = m.G9
	YI = m.G1
	zQ = *(*int32)(unsafe.Add(a, uint32(YI)+uint32(_consts[278])))
	if YG != YH {
		goto hI
	}
	YJ = m.Env.PyDict_SetItem(m, l4, zQ, aj)
	a = m.M
	zR = YJ
hJ:
	zS = 0
	if zS <= zR {
		goto hK
	}
	c = aj
	d = l2
	e = 0
	f = zS
	g = h
	goto a
cG:
	FL = 0
	c = FL
	d = l2
	e = aW
	f = FL
	g = h
	goto a
hI:
	YK = m.Env.PyObject_SetItem(m, l4, zQ, aj)
	a = m.M
	zR = YK
	goto hJ
hK:
	zT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < zT {
		goto cH
	}
	zU = zT + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = zU
	if zU != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
cH:
	l5 = 822
	aX = m.Env.PyDict_New(m)
	a = m.M
	if aX == 0 {
		L = l5
		goto h
	}
	zV = 0
	YL = m.G1
	YM = *(*int32)(unsafe.Add(a, uint32(YL)+uint32(_consts[195])))
	YN = m.G5
	YO = m.Env.PyDict_SetItem(m, aX, YM, YN)
	a = m.M
	if YO < zV {
		FK = zV
		goto cI
	}
	gc = 0
	d1 = m.G1
	YP = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[279])))
	YQ = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[70])))
	YR = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[1])))
	YS = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[280])))
	ak = Fn1963(m, d1+639888, gc, YP, gc, YQ, YR, YS)
	a = m.M
	if ak == gc {
		FK = gc
		goto cI
	}
	YT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+68)) = aX
	d2 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < d2 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = d2 + 1
	if d2 == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = d2
	if d2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
K:
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	YU = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	YV = m.G9
	YW = m.G1
	zW = *(*int32)(unsafe.Add(a, uint32(YW)+uint32(_consts[281])))
	if YU != YV {
		goto hL
	}
	YX = m.Env.PyDict_SetItem(m, l6, zW, ak)
	a = m.M
	zX = YX
hM:
	if 0 <= zX {
		goto hN
	}
	zY = 0
	c = zY
	d = l5
	e = ak
	f = zY
	g = h
	goto a
cI:
	c = aX
	d = l5
	e = 0
	f = FK
	g = h
	goto a
hL:
	YY = m.Env.PyObject_SetItem(m, l6, zW, ak)
	a = m.M
	zX = YY
	goto hM
hN:
	zZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < zZ {
		goto cJ
	}
	z0 = zZ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = z0
	if z0 != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
cJ:
	z1 = 841
	d3 = m.G1
	l7 = 0
	YZ = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[282])))
	Y0 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[70])))
	Y1 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[1])))
	Y2 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[283])))
	aY = Fn1963(m, d3+639904, l7, YZ, l7, Y0, Y1, Y2)
	a = m.M
	if aY == l7 {
		i = z1
		j = h
		goto b
	}
	Y3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Y4 = *(*int32)(unsafe.Add(a, uint32(l8)+4))
	Y5 = m.G9
	Y6 = m.G1
	z2 = *(*int32)(unsafe.Add(a, uint32(Y6)+uint32(_consts[284])))
	if Y4 != Y5 {
		goto hO
	}
	Y7 = m.Env.PyDict_SetItem(m, l8, z2, aY)
	a = m.M
	z3 = Y7
hP:
	if 0 <= z3 {
		goto hQ
	}
	z4 = 0
	c = z4
	d = z1
	e = aY
	f = z4
	g = h
	goto a
hO:
	Y8 = m.Env.PyObject_SetItem(m, l8, z2, aY)
	a = m.M
	z3 = Y8
	goto hP
hQ:
	z5 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < z5 {
		goto cK
	}
	z6 = z5 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = z6
	if z6 != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
cK:
	z7 = 851
	d4 = m.G1
	l9 = 0
	Y9 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[285])))
	Za = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[70])))
	Zb = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[1])))
	Zc = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[286])))
	aZ = Fn1963(m, d4+639920, l9, Y9, l9, Za, Zb, Zc)
	a = m.M
	if aZ == l9 {
		i = z7
		j = h
		goto b
	}
	Zd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	ma = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ze = *(*int32)(unsafe.Add(a, uint32(ma)+4))
	Zf = m.G9
	Zg = m.G1
	z8 = *(*int32)(unsafe.Add(a, uint32(Zg)+uint32(_consts[287])))
	if Ze != Zf {
		goto hR
	}
	Zh = m.Env.PyDict_SetItem(m, ma, z8, aZ)
	a = m.M
	z9 = Zh
hS:
	if 0 <= z9 {
		goto hT
	}
	Aa = 0
	c = Aa
	d = z7
	e = aZ
	f = Aa
	g = h
	goto a
hR:
	Zi = m.Env.PyObject_SetItem(m, ma, z8, aZ)
	a = m.M
	z9 = Zi
	goto hS
hT:
	Ab = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < Ab {
		goto cL
	}
	Ac = Ab + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = Ac
	if Ac != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
cL:
	Ad = 858
	d5 = m.G1
	mb = 0
	Zj = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[288])))
	Zk = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[70])))
	Zl = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[1])))
	Zm = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[289])))
	a0 = Fn1963(m, d5+639936, mb, Zj, mb, Zk, Zl, Zm)
	a = m.M
	if a0 == mb {
		i = Ad
		j = h
		goto b
	}
	Zn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	mc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Zo = *(*int32)(unsafe.Add(a, uint32(mc)+4))
	Zp = m.G9
	Zq = m.G1
	Ae = *(*int32)(unsafe.Add(a, uint32(Zq)+uint32(_consts[290])))
	if Zo != Zp {
		goto hU
	}
	Zr = m.Env.PyDict_SetItem(m, mc, Ae, a0)
	a = m.M
	Af = Zr
hV:
	if 0 <= Af {
		goto hW
	}
	Ag = 0
	c = Ag
	d = Ad
	e = a0
	f = Ag
	g = h
	goto a
hU:
	Zs = m.Env.PyObject_SetItem(m, mc, Ae, a0)
	a = m.M
	Af = Zs
	goto hV
hW:
	Ah = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < Ah {
		goto cM
	}
	Ai = Ah + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = Ai
	if Ai != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
cM:
	md = 875
	a1 = m.Env.PyDict_New(m)
	a = m.M
	if a1 == 0 {
		L = md
		goto h
	}
	Zt = m.G1
	Zu = *(*int32)(unsafe.Add(a, uint32(Zt)+uint32(_consts[195])))
	Zv = m.G5
	Zw = m.Env.PyDict_SetItem(m, a1, Zu, Zv)
	a = m.M
	if Zw < 0 {
		goto cN
	}
	d6 = m.G1
	me = 0
	Zx = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[291])))
	Zy = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[70])))
	Zz = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[1])))
	ZA = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[292])))
	al = Fn1963(m, d6+639952, me, Zx, me, Zy, Zz, ZA)
	a = m.M
	if al == me {
		goto cN
	}
	ZB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+68)) = a1
	d7 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < d7 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = d7 + 1
	if d7 == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = d7
	if d7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
L:
	mf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ZC = *(*int32)(unsafe.Add(a, uint32(mf)+4))
	ZD = m.G9
	ZE = m.G1
	Aj = *(*int32)(unsafe.Add(a, uint32(ZE)+uint32(_consts[293])))
	if ZC != ZD {
		goto hX
	}
	ZF = m.Env.PyDict_SetItem(m, mf, Aj, al)
	a = m.M
	Ak = ZF
hY:
	Al = 0
	if Al <= Ak {
		goto hZ
	}
	c = al
	d = md
	e = 0
	f = Al
	g = h
	goto a
cN:
	FJ = 0
	c = FJ
	d = md
	e = a1
	f = FJ
	g = h
	goto a
hX:
	ZG = m.Env.PyObject_SetItem(m, mf, Aj, al)
	a = m.M
	Ak = ZG
	goto hY
hZ:
	Am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < Am {
		goto cO
	}
	An = Am + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = An
	if An != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
cO:
	Ao = 889
	d8 = m.G1
	mg = 0
	ZH = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[294])))
	ZI = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[70])))
	ZJ = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[1])))
	ZK = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[295])))
	a2 = Fn1963(m, d8+639968, mg, ZH, mg, ZI, ZJ, ZK)
	a = m.M
	if a2 == mg {
		i = Ao
		j = h
		goto b
	}
	ZL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	mh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ZM = *(*int32)(unsafe.Add(a, uint32(mh)+4))
	ZN = m.G9
	ZO = m.G1
	Ap = *(*int32)(unsafe.Add(a, uint32(ZO)+uint32(_consts[296])))
	if ZM != ZN {
		goto h0
	}
	ZP = m.Env.PyDict_SetItem(m, mh, Ap, a2)
	a = m.M
	Aq = ZP
h1:
	Ar = 0
	if Ar <= Aq {
		goto h2
	}
	c = a2
	d = Ao
	e = 0
	f = Ar
	g = h
	goto a
h0:
	ZQ = m.Env.PyObject_SetItem(m, mh, Ap, a2)
	a = m.M
	Aq = ZQ
	goto h1
h2:
	As = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < As {
		goto cP
	}
	At = As + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = At
	if At != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
cP:
	Au = 905
	d9 = m.G1
	mi = 0
	ZR = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[297])))
	ZS = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[70])))
	ZT = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[1])))
	ZU = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[298])))
	a3 = Fn1963(m, d9+639984, mi, ZR, mi, ZS, ZT, ZU)
	a = m.M
	if a3 == mi {
		i = Au
		j = h
		goto b
	}
	ZV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	mj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ZW = *(*int32)(unsafe.Add(a, uint32(mj)+4))
	ZX = m.G9
	ZY = m.G1
	Av = *(*int32)(unsafe.Add(a, uint32(ZY)+uint32(_consts[299])))
	if ZW != ZX {
		goto h3
	}
	ZZ = m.Env.PyDict_SetItem(m, mj, Av, a3)
	a = m.M
	Aw = ZZ
h4:
	Ax = 0
	if Ax <= Aw {
		goto h5
	}
	c = a3
	d = Au
	e = 0
	f = Ax
	g = h
	goto a
h3:
	Z0 = m.Env.PyObject_SetItem(m, mj, Av, a3)
	a = m.M
	Aw = Z0
	goto h4
h5:
	Ay = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < Ay {
		goto cQ
	}
	Az = Ay + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = Az
	if Az != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
cQ:
	AA = 910
	ea = m.G1
	mk = 0
	Z1 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[300])))
	Z2 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[70])))
	Z3 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[1])))
	Z4 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[301])))
	a4 = Fn1963(m, ea+640000, mk, Z1, mk, Z2, Z3, Z4)
	a = m.M
	if a4 == mk {
		i = AA
		j = h
		goto b
	}
	Z5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	ml = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Z6 = *(*int32)(unsafe.Add(a, uint32(ml)+4))
	Z7 = m.G9
	Z8 = m.G1
	AB = *(*int32)(unsafe.Add(a, uint32(Z8)+uint32(_consts[302])))
	if Z6 != Z7 {
		goto h6
	}
	Z9 = m.Env.PyDict_SetItem(m, ml, AB, a4)
	a = m.M
	AC = Z9
h7:
	AD = 0
	if AD <= AC {
		goto h8
	}
	c = a4
	d = AA
	e = 0
	f = AD
	g = h
	goto a
h6:
	aaa = m.Env.PyObject_SetItem(m, ml, AB, a4)
	a = m.M
	AC = aaa
	goto h7
h8:
	AE = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < AE {
		goto cR
	}
	AF = AE + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = AF
	if AF != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
cR:
	mm = 934
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		L = mm
		goto h
	}
	AG = 0
	AH = m.G1
	aab = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[303])))
	aac = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[11])))
	aad = m.Env.PyDict_SetItem(m, S, aab, aac)
	a = m.M
	if aad < AG {
		eR = AG
		goto r
	}
	AI = 0
	AJ = m.G1
	aae = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[304])))
	aaf = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[11])))
	aag = m.Env.PyDict_SetItem(m, S, aae, aaf)
	a = m.M
	if aag < AI {
		eR = AI
		goto r
	}
	AK = 0
	AL = m.G1
	aah = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[305])))
	aai = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[11])))
	aaj = m.Env.PyDict_SetItem(m, S, aah, aai)
	a = m.M
	if aaj < AK {
		eR = AK
		goto r
	}
	AM = 0
	AN = m.G1
	aak = *(*int32)(unsafe.Add(a, uint32(AN)+uint32(_consts[306])))
	aal = *(*int32)(unsafe.Add(a, uint32(AN)+uint32(_consts[11])))
	aam = m.Env.PyDict_SetItem(m, S, aak, aal)
	a = m.M
	if aam < AM {
		eR = AM
		goto r
	}
	mn = 0
	eb = m.G1
	aan = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[307])))
	aao = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[70])))
	aap = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[1])))
	aaq = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[308])))
	am = Fn1963(m, eb+640016, 8, aan, mn, aao, aap, aaq)
	a = m.M
	if am == mn {
		eR = mn
		goto r
	}
	aar = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+68)) = S
	ec = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ec {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ec + 1
	if ec == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ec
	if ec != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
M:
	mo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aas = *(*int32)(unsafe.Add(a, uint32(mo)+4))
	aat = m.G9
	aau = m.G1
	AO = *(*int32)(unsafe.Add(a, uint32(aau)+uint32(_consts[309])))
	if aas != aat {
		goto h9
	}
	aav = m.Env.PyDict_SetItem(m, mo, AO, am)
	a = m.M
	AP = aav
ia:
	if 0 <= AP {
		goto ib
	}
	AQ = 0
	c = AQ
	d = mm
	e = am
	f = AQ
	g = h
	goto a
r:
	c = S
	d = mm
	e = 0
	f = eR
	g = h
	goto a
h9:
	aaw = m.Env.PyObject_SetItem(m, mo, AO, am)
	a = m.M
	AP = aaw
	goto ia
ib:
	AR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < AR {
		goto cS
	}
	AS = AR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = AS
	if AS != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
cS:
	ed = m.G1
	aax = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[310])))
	aay = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[70])))
	aaz = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[1])))
	aaA = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[311])))
	an = Fn1963(m, ed+640032, 8, aax, 0, aay, aaz, aaA)
	a = m.M
	if an == 0 {
		mp = 0
		c = mp
		d = 944
		e = mp
		f = mp
		g = h
		goto a
	}
	aaB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	aaC = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(aaC)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(an)+64)) = mq
	AT = *(*int32)(unsafe.Add(a, uint32(mq)))
	if 1073741823 < AT {
		goto ic
	}
	*(*int32)(unsafe.Add(a, uint32(mq))) = AT + 1
ic:
	mr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aaD = *(*int32)(unsafe.Add(a, uint32(mr)+4))
	aaE = m.G9
	aaF = m.G1
	AU = *(*int32)(unsafe.Add(a, uint32(aaF)+uint32(_consts[313])))
	if aaD != aaE {
		goto id
	}
	aaG = m.Env.PyDict_SetItem(m, mr, AU, an)
	a = m.M
	AV = aaG
ie:
	if 0 <= AV {
		goto ig
	}
	AW = 0
	c = AW
	d = 944
	e = an
	f = AW
	g = h
	goto a
id:
	aaH = m.Env.PyObject_SetItem(m, mr, AU, an)
	a = m.M
	AV = aaH
	goto ie
ig:
	AX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < AX {
		goto cT
	}
	AY = AX + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = AY
	if AY != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
cT:
	ms = 948
	a5 = m.Env.PyDict_New(m)
	a = m.M
	if a5 == 0 {
		L = ms
		goto h
	}
	aaI = m.G1
	aaJ = *(*int32)(unsafe.Add(a, uint32(aaI)+uint32(_consts[314])))
	aaK = m.G31
	aaL = m.Env.PyDict_SetItem(m, a5, aaJ, aaK)
	a = m.M
	if aaL < 0 {
		goto cU
	}
	ee = m.G1
	aaM = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[315])))
	AZ = 0
	aaN = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[70])))
	aaO = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[1])))
	aaP = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[316])))
	W = Fn1963(m, ee+640048, 8, aaM, AZ, aaN, aaO, aaP)
	a = m.M
	if W == AZ {
		goto cU
	}
	aaQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	aaR = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(aaR)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(W)+64)) = mt
	A0 = *(*int32)(unsafe.Add(a, uint32(mt)))
	if 1073741823 < A0 {
		goto ih
	}
	*(*int32)(unsafe.Add(a, uint32(mt))) = A0 + 1
ih:
	*(*int32)(unsafe.Add(a, uint32(W)+68)) = a5
	ef = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ef {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ef + 1
	if ef == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ef
	if ef != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
N:
	mu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aaS = *(*int32)(unsafe.Add(a, uint32(mu)+4))
	aaT = m.G9
	aaU = m.G1
	A1 = *(*int32)(unsafe.Add(a, uint32(aaU)+uint32(_consts[318])))
	if aaS != aaT {
		goto ii
	}
	aaV = m.Env.PyDict_SetItem(m, mu, A1, W)
	a = m.M
	A2 = aaV
ij:
	A3 = 0
	if A3 <= A2 {
		goto ik
	}
	c = W
	d = ms
	e = 0
	f = A3
	g = h
	goto a
cU:
	FI = 0
	c = FI
	d = ms
	e = a5
	f = FI
	g = h
	goto a
ii:
	aaW = m.Env.PyObject_SetItem(m, mu, A1, W)
	a = m.M
	A2 = aaW
	goto ij
ik:
	A4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < A4 {
		goto cV
	}
	A5 = A4 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = A5
	if A5 != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
cV:
	A6 = 963
	eg = m.G1
	aaX = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[319])))
	A7 = 0
	aaY = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[70])))
	aaZ = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[1])))
	aa0 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[320])))
	a6 = Fn1963(m, eg+640064, 8, aaX, A7, aaY, aaZ, aa0)
	a = m.M
	if a6 == A7 {
		i = A6
		j = h
		goto b
	}
	aa1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	mv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aa2 = *(*int32)(unsafe.Add(a, uint32(mv)+4))
	aa3 = m.G9
	aa4 = m.G1
	A8 = *(*int32)(unsafe.Add(a, uint32(aa4)+uint32(_consts[321])))
	if aa2 != aa3 {
		goto il
	}
	aa5 = m.Env.PyDict_SetItem(m, mv, A8, a6)
	a = m.M
	A9 = aa5
im:
	Ba = 0
	if Ba <= A9 {
		goto in
	}
	c = a6
	d = A6
	e = 0
	f = Ba
	g = h
	goto a
il:
	aa6 = m.Env.PyObject_SetItem(m, mv, A8, a6)
	a = m.M
	A9 = aa6
	goto im
in:
	Bb = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < Bb {
		goto cW
	}
	Bc = Bb + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = Bc
	if Bc != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
cW:
	Bd = 970
	eh = m.G1
	aa7 = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[322])))
	Be = 0
	aa8 = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[70])))
	aa9 = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[1])))
	aba = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[323])))
	a7 = Fn1963(m, eh+640080, 8, aa7, Be, aa8, aa9, aba)
	a = m.M
	if a7 == Be {
		i = Bd
		j = h
		goto b
	}
	abb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	mw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	abc = *(*int32)(unsafe.Add(a, uint32(mw)+4))
	abd = m.G9
	abe = m.G1
	Bf = *(*int32)(unsafe.Add(a, uint32(abe)+uint32(_consts[324])))
	if abc != abd {
		goto io
	}
	abf = m.Env.PyDict_SetItem(m, mw, Bf, a7)
	a = m.M
	Bg = abf
ip:
	Bh = 0
	if Bh <= Bg {
		goto iq
	}
	c = a7
	d = Bd
	e = 0
	f = Bh
	g = h
	goto a
io:
	abg = m.Env.PyObject_SetItem(m, mw, Bf, a7)
	a = m.M
	Bg = abg
	goto ip
iq:
	Bi = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < Bi {
		goto cX
	}
	Bj = Bi + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = Bj
	if Bj != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
cX:
	Bk = 996
	ei = m.G1
	mx = 0
	abh = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[325])))
	abi = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[70])))
	abj = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[1])))
	abk = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[326])))
	a8 = Fn1963(m, ei+640096, mx, abh, mx, abi, abj, abk)
	a = m.M
	if a8 == mx {
		i = Bk
		j = h
		goto b
	}
	abl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	my = *(*int32)(unsafe.Add(a, uint32(b)+56))
	abm = *(*int32)(unsafe.Add(a, uint32(my)+4))
	abn = m.G9
	abo = m.G1
	Bl = *(*int32)(unsafe.Add(a, uint32(abo)+uint32(_consts[327])))
	if abm != abn {
		goto ir
	}
	abp = m.Env.PyDict_SetItem(m, my, Bl, a8)
	a = m.M
	Bm = abp
is:
	Bn = 0
	if Bn <= Bm {
		goto it
	}
	c = a8
	d = Bk
	e = 0
	f = Bn
	g = h
	goto a
ir:
	abq = m.Env.PyObject_SetItem(m, my, Bl, a8)
	a = m.M
	Bm = abq
	goto is
it:
	Bo = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < Bo {
		goto cY
	}
	Bp = Bo + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = Bp
	if Bp != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
cY:
	Bq = 1017
	ej = m.G1
	abr = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[328])))
	Br = 0
	abs = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[70])))
	abt = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[1])))
	abu = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[329])))
	ao = Fn1963(m, ej+640112, 8, abr, Br, abs, abt, abu)
	a = m.M
	if ao == Br {
		i = Bq
		j = h
		goto b
	}
	abv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	abw = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(abw)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(ao)+64)) = mz
	Bs = *(*int32)(unsafe.Add(a, uint32(mz)))
	if 1073741823 < Bs {
		goto iu
	}
	*(*int32)(unsafe.Add(a, uint32(mz))) = Bs + 1
iu:
	mA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	abx = *(*int32)(unsafe.Add(a, uint32(mA)+4))
	aby = m.G9
	abz = m.G1
	Bt = *(*int32)(unsafe.Add(a, uint32(abz)+uint32(_consts[330])))
	if abx != aby {
		goto iv
	}
	abA = m.Env.PyDict_SetItem(m, mA, Bt, ao)
	a = m.M
	Bu = abA
iw:
	Bv = 0
	if Bv <= Bu {
		goto ix
	}
	c = ao
	d = Bq
	e = 0
	f = Bv
	g = h
	goto a
iv:
	abB = m.Env.PyObject_SetItem(m, mA, Bt, ao)
	a = m.M
	Bu = abB
	goto iw
ix:
	Bw = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < Bw {
		goto cZ
	}
	Bx = Bw + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = Bx
	if Bx != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cZ:
	mB = 1065
	t = m.Env.X_PyDict_NewPresized(m, int32(12))
	a = m.M
	if t == 0 {
		L = mB
		goto h
	}
	By = 0
	abC = m.G1
	abD = *(*int32)(unsafe.Add(a, uint32(abC)+uint32(_consts[44])))
	abE = m.G5
	abF = m.Env.PyDict_SetItem(m, t, abD, abE)
	a = m.M
	if abF < By {
		O = By
		goto i
	}
	Bz = 0
	BA = m.G1
	abG = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[303])))
	abH = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[11])))
	abI = m.Env.PyDict_SetItem(m, t, abG, abH)
	a = m.M
	if abI < Bz {
		O = Bz
		goto i
	}
	BB = 0
	BC = m.G1
	abJ = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[305])))
	abK = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[11])))
	abL = m.Env.PyDict_SetItem(m, t, abJ, abK)
	a = m.M
	if abL < BB {
		O = BB
		goto i
	}
	BD = 0
	BE = m.G1
	abM = *(*int32)(unsafe.Add(a, uint32(BE)+uint32(_consts[306])))
	abN = *(*int32)(unsafe.Add(a, uint32(BE)+uint32(_consts[11])))
	abO = m.Env.PyDict_SetItem(m, t, abM, abN)
	a = m.M
	if abO < BD {
		O = BD
		goto i
	}
	BF = 0
	abP = m.G1
	abQ = *(*int32)(unsafe.Add(a, uint32(abP)+uint32(_consts[331])))
	abR = m.G5
	abS = m.Env.PyDict_SetItem(m, t, abQ, abR)
	a = m.M
	if abS < BF {
		O = BF
		goto i
	}
	BG = 0
	abT = m.G1
	abU = *(*int32)(unsafe.Add(a, uint32(abT)+uint32(_consts[332])))
	abV = m.G5
	abW = m.Env.PyDict_SetItem(m, t, abU, abV)
	a = m.M
	if abW < BG {
		O = BG
		goto i
	}
	BH = 0
	abX = m.G1
	abY = *(*int32)(unsafe.Add(a, uint32(abX)+uint32(_consts[191])))
	abZ = m.G5
	ab0 = m.Env.PyDict_SetItem(m, t, abY, abZ)
	a = m.M
	if ab0 < BH {
		O = BH
		goto i
	}
	BI = 0
	ab1 = m.G1
	ab2 = *(*int32)(unsafe.Add(a, uint32(ab1)+uint32(_consts[192])))
	ab3 = m.G5
	ab4 = m.Env.PyDict_SetItem(m, t, ab2, ab3)
	a = m.M
	if ab4 < BI {
		O = BI
		goto i
	}
	BJ = 0
	ab5 = m.G1
	ab6 = *(*int32)(unsafe.Add(a, uint32(ab5)+uint32(_consts[193])))
	ab7 = m.G5
	ab8 = m.Env.PyDict_SetItem(m, t, ab6, ab7)
	a = m.M
	if ab8 < BJ {
		O = BJ
		goto i
	}
	BK = 0
	ab9 = m.G1
	aca = *(*int32)(unsafe.Add(a, uint32(ab9)+uint32(_consts[333])))
	acb = m.G5
	acc = m.Env.PyDict_SetItem(m, t, aca, acb)
	a = m.M
	if acc < BK {
		O = BK
		goto i
	}
	BL = 0
	acd = m.G1
	ace = *(*int32)(unsafe.Add(a, uint32(acd)+uint32(_consts[334])))
	acf = m.G5
	acg = m.Env.PyDict_SetItem(m, t, ace, acf)
	a = m.M
	if acg < BL {
		O = BL
		goto i
	}
	BM = 0
	ach = m.G1
	aci = *(*int32)(unsafe.Add(a, uint32(ach)+uint32(_consts[335])))
	acj = m.G30
	ack = m.Env.PyDict_SetItem(m, t, aci, acj)
	a = m.M
	if ack < BM {
		O = BM
		goto i
	}
	mC = 0
	ek = m.G1
	acl = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[336])))
	acm = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[70])))
	acn = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[1])))
	aco = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[337])))
	X = Fn1963(m, ek+640128, 8, acl, mC, acm, acn, aco)
	a = m.M
	if X == mC {
		O = mC
		goto i
	}
	acp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	acq = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(acq)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(X)+64)) = mD
	BN = *(*int32)(unsafe.Add(a, uint32(mD)))
	if 1073741823 < BN {
		goto iy
	}
	*(*int32)(unsafe.Add(a, uint32(mD))) = BN + 1
iy:
	*(*int32)(unsafe.Add(a, uint32(X)+68)) = t
	el = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < el {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = el + 1
	if el == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = el
	if el != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	mE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	acr = *(*int32)(unsafe.Add(a, uint32(mE)+4))
	acs = m.G9
	act = m.G1
	BO = *(*int32)(unsafe.Add(a, uint32(act)+uint32(_consts[338])))
	if acr != acs {
		goto iz
	}
	acu = m.Env.PyDict_SetItem(m, mE, BO, X)
	a = m.M
	BP = acu
iA:
	if 0 <= BP {
		goto iB
	}
	BQ = 0
	c = BQ
	d = mB
	e = X
	f = BQ
	g = h
	goto a
i:
	c = t
	d = mB
	e = 0
	f = O
	g = h
	goto a
iz:
	acv = m.Env.PyObject_SetItem(m, mE, BO, X)
	a = m.M
	BP = acv
	goto iA
iB:
	BR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < BR {
		goto c0
	}
	BS = BR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = BS
	if BS != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
c0:
	em = m.G1
	acw = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[339])))
	acx = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[70])))
	acy = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[1])))
	acz = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[340])))
	ap = Fn1963(m, em+640144, 8, acw, 0, acx, acy, acz)
	a = m.M
	if ap == 0 {
		mF = 0
		c = mF
		d = 1215
		e = mF
		f = mF
		g = h
		goto a
	}
	acA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	acB = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(acB)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(ap)+64)) = mG
	BT = *(*int32)(unsafe.Add(a, uint32(mG)))
	if 1073741823 < BT {
		goto iC
	}
	*(*int32)(unsafe.Add(a, uint32(mG))) = BT + 1
iC:
	mH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	acC = *(*int32)(unsafe.Add(a, uint32(mH)+4))
	acD = m.G9
	acE = m.G1
	BU = *(*int32)(unsafe.Add(a, uint32(acE)+uint32(_consts[342])))
	if acC != acD {
		goto iD
	}
	acF = m.Env.PyDict_SetItem(m, mH, BU, ap)
	a = m.M
	BV = acF
iE:
	if 0 <= BV {
		goto iF
	}
	BW = 0
	c = BW
	d = 1215
	e = ap
	f = BW
	g = h
	goto a
iD:
	acG = m.Env.PyObject_SetItem(m, mH, BU, ap)
	a = m.M
	BV = acG
	goto iE
iF:
	BX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < BX {
		goto c1
	}
	BY = BX + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = BY
	if BY != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
c1:
	mI = 1251
	a9 = m.Env.PyDict_New(m)
	a = m.M
	if a9 == 0 {
		L = mI
		goto h
	}
	acH = m.G1
	acI = *(*int32)(unsafe.Add(a, uint32(acH)+uint32(_consts[314])))
	acJ = m.G31
	acK = m.Env.PyDict_SetItem(m, a9, acI, acJ)
	a = m.M
	if acK < 0 {
		goto c2
	}
	en = m.G1
	acL = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[343])))
	BZ = 0
	acM = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[70])))
	acN = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[1])))
	acO = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[344])))
	Y = Fn1963(m, en+640160, 8, acL, BZ, acM, acN, acO)
	a = m.M
	if Y == BZ {
		goto c2
	}
	acP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	acQ = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(acQ)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(Y)+64)) = mJ
	B0 = *(*int32)(unsafe.Add(a, uint32(mJ)))
	if 1073741823 < B0 {
		goto iG
	}
	*(*int32)(unsafe.Add(a, uint32(mJ))) = B0 + 1
iG:
	*(*int32)(unsafe.Add(a, uint32(Y)+68)) = a9
	eo = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eo {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = eo + 1
	if eo == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = eo
	if eo != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
P:
	mK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	acR = *(*int32)(unsafe.Add(a, uint32(mK)+4))
	acS = m.G9
	acT = m.G1
	B1 = *(*int32)(unsafe.Add(a, uint32(acT)+uint32(_consts[345])))
	if acR != acS {
		goto iH
	}
	acU = m.Env.PyDict_SetItem(m, mK, B1, Y)
	a = m.M
	B2 = acU
iI:
	B3 = 0
	if B3 <= B2 {
		goto iJ
	}
	c = Y
	d = mI
	e = 0
	f = B3
	g = h
	goto a
c2:
	FH = 0
	c = FH
	d = mI
	e = a9
	f = FH
	g = h
	goto a
iH:
	acV = m.Env.PyObject_SetItem(m, mK, B1, Y)
	a = m.M
	B2 = acV
	goto iI
iJ:
	B4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < B4 {
		goto c3
	}
	B5 = B4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = B5
	if B5 != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
c3:
	B6 = 1297
	ep = m.G1
	acW = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[346])))
	B7 = 0
	acX = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[70])))
	acY = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[1])))
	acZ = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[347])))
	ba = Fn1963(m, ep+640176, 8, acW, B7, acX, acY, acZ)
	a = m.M
	if ba == B7 {
		i = B6
		j = h
		goto b
	}
	ac0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ba)
	a = m.M
	mL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ac1 = *(*int32)(unsafe.Add(a, uint32(mL)+4))
	ac2 = m.G9
	ac3 = m.G1
	B8 = *(*int32)(unsafe.Add(a, uint32(ac3)+uint32(_consts[348])))
	if ac1 != ac2 {
		goto iK
	}
	ac4 = m.Env.PyDict_SetItem(m, mL, B8, ba)
	a = m.M
	B9 = ac4
iL:
	Ca = 0
	if Ca <= B9 {
		goto iM
	}
	c = ba
	d = B6
	e = 0
	f = Ca
	g = h
	goto a
iK:
	ac5 = m.Env.PyObject_SetItem(m, mL, B8, ba)
	a = m.M
	B9 = ac5
	goto iL
iM:
	Cb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < Cb {
		goto c4
	}
	Cc = Cb + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = Cc
	if Cc != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
c4:
	Cd = 1301
	eq = m.G1
	ac6 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[349])))
	Ce = 0
	ac7 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[70])))
	ac8 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[1])))
	ac9 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[350])))
	bb = Fn1963(m, eq+640192, 8, ac6, Ce, ac7, ac8, ac9)
	a = m.M
	if bb == Ce {
		i = Cd
		j = h
		goto b
	}
	ada = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	mM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	adb = *(*int32)(unsafe.Add(a, uint32(mM)+4))
	adc = m.G9
	add = m.G1
	Cf = *(*int32)(unsafe.Add(a, uint32(add)+uint32(_consts[351])))
	if adb != adc {
		goto iN
	}
	ade = m.Env.PyDict_SetItem(m, mM, Cf, bb)
	a = m.M
	Cg = ade
iO:
	Ch = 0
	if Ch <= Cg {
		goto iP
	}
	c = bb
	d = Cd
	e = 0
	f = Ch
	g = h
	goto a
iN:
	adf = m.Env.PyObject_SetItem(m, mM, Cf, bb)
	a = m.M
	Cg = adf
	goto iO
iP:
	Ci = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < Ci {
		goto c5
	}
	Cj = Ci + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = Cj
	if Cj != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
c5:
	mN = 1326
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		L = mN
		goto h
	}
	Ck = 0
	adg = m.G1
	adh = *(*int32)(unsafe.Add(a, uint32(adg)+uint32(_consts[190])))
	adi = m.G30
	adj = m.Env.PyDict_SetItem(m, T, adh, adi)
	a = m.M
	if adj < Ck {
		eQ = Ck
		goto s
	}
	Cl = 0
	adk = m.G1
	adl = *(*int32)(unsafe.Add(a, uint32(adk)+uint32(_consts[191])))
	adm = m.G5
	adn = m.Env.PyDict_SetItem(m, T, adl, adm)
	a = m.M
	if adn < Cl {
		eQ = Cl
		goto s
	}
	Cm = 0
	ado = m.G1
	adp = *(*int32)(unsafe.Add(a, uint32(ado)+uint32(_consts[192])))
	adq = m.G5
	adr = m.Env.PyDict_SetItem(m, T, adp, adq)
	a = m.M
	if adr < Cm {
		eQ = Cm
		goto s
	}
	Cn = 0
	ads = m.G1
	adt = *(*int32)(unsafe.Add(a, uint32(ads)+uint32(_consts[193])))
	adu = m.G5
	adv = m.Env.PyDict_SetItem(m, T, adt, adu)
	a = m.M
	if adv < Cn {
		eQ = Cn
		goto s
	}
	mO = 0
	er = m.G1
	adw = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[352])))
	adx = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[70])))
	ady = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[1])))
	adz = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[353])))
	aq = Fn1963(m, er+640208, 8, adw, mO, adx, ady, adz)
	a = m.M
	if aq == mO {
		eQ = mO
		goto s
	}
	adA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+68)) = T
	es = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < es {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = es + 1
	if es == 1073741823 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = es
	if es != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Q:
	mP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	adB = *(*int32)(unsafe.Add(a, uint32(mP)+4))
	adC = m.G9
	adD = m.G1
	Co = *(*int32)(unsafe.Add(a, uint32(adD)+uint32(_consts[354])))
	if adB != adC {
		goto iQ
	}
	adE = m.Env.PyDict_SetItem(m, mP, Co, aq)
	a = m.M
	Cp = adE
iR:
	if 0 <= Cp {
		goto iS
	}
	Cq = 0
	c = Cq
	d = mN
	e = aq
	f = Cq
	g = h
	goto a
s:
	c = T
	d = mN
	e = 0
	f = eQ
	g = h
	goto a
iQ:
	adF = m.Env.PyObject_SetItem(m, mP, Co, aq)
	a = m.M
	Cp = adF
	goto iR
iS:
	Cr = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < Cr {
		goto c6
	}
	Cs = Cr + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = Cs
	if Cs != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
c6:
	gd = 1386
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		L = gd
		goto h
	}
	Ct = m.G1
	adG = *(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[303])))
	adH = *(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[11])))
	adI = m.Env.PyDict_SetItem(m, K, adG, adH)
	a = m.M
	if !(0 <= adI) {
		Cu = 0
		c = Cu
		d = gd
		e = K
		f = Cu
		g = h
		goto a
	}
	Cv = m.G1
	adJ = *(*int32)(unsafe.Add(a, uint32(Cv)+uint32(_consts[305])))
	adK = *(*int32)(unsafe.Add(a, uint32(Cv)+uint32(_consts[11])))
	adL = m.Env.PyDict_SetItem(m, K, adJ, adK)
	a = m.M
	if adL < 0 {
		goto p
	}
	Cw = m.G1
	adM = *(*int32)(unsafe.Add(a, uint32(Cw)+uint32(_consts[306])))
	adN = *(*int32)(unsafe.Add(a, uint32(Cw)+uint32(_consts[11])))
	adO = m.Env.PyDict_SetItem(m, K, adM, adN)
	a = m.M
	if adO < 0 {
		goto p
	}
	adP = m.G1
	adQ = *(*int32)(unsafe.Add(a, uint32(adP)+uint32(_consts[355])))
	adR = m.G5
	adS = m.Env.PyDict_SetItem(m, K, adQ, adR)
	a = m.M
	if adS < 0 {
		goto p
	}
	adT = m.G1
	adU = *(*int32)(unsafe.Add(a, uint32(adT)+uint32(_consts[356])))
	adV = m.G5
	adW = m.Env.PyDict_SetItem(m, K, adU, adV)
	a = m.M
	if adW < 0 {
		goto p
	}
	adX = m.G1
	adY = *(*int32)(unsafe.Add(a, uint32(adX)+uint32(_consts[331])))
	adZ = m.G5
	ad0 = m.Env.PyDict_SetItem(m, K, adY, adZ)
	a = m.M
	if ad0 < 0 {
		goto p
	}
	et = m.G1
	ad1 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[357])))
	Cx = 0
	ad2 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[70])))
	ad3 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[1])))
	ad4 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[358])))
	Z = Fn1963(m, et+640224, 8, ad1, Cx, ad2, ad3, ad4)
	a = m.M
	if Z == Cx {
		goto p
	}
	ad5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	ad6 = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(ad6)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(Z)+64)) = mQ
	Cy = *(*int32)(unsafe.Add(a, uint32(mQ)))
	if 1073741823 < Cy {
		goto iT
	}
	*(*int32)(unsafe.Add(a, uint32(mQ))) = Cy + 1
iT:
	*(*int32)(unsafe.Add(a, uint32(Z)+68)) = K
	eu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eu {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = eu + 1
	if eu == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = eu
	if eu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
R:
	mR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ad7 = *(*int32)(unsafe.Add(a, uint32(mR)+4))
	ad8 = m.G9
	ad9 = m.G1
	Cz = *(*int32)(unsafe.Add(a, uint32(ad9)+uint32(_consts[359])))
	if ad7 != ad8 {
		goto iU
	}
	aea = m.Env.PyDict_SetItem(m, mR, Cz, Z)
	a = m.M
	CA = aea
iV:
	if 0 <= CA {
		goto iW
	}
	b5 = Z
	b6 = gd
	b7 = h
	goto o
p:
	FG = 0
	c = FG
	d = gd
	e = K
	f = FG
	g = h
	goto a
iU:
	aeb = m.Env.PyObject_SetItem(m, mR, Cz, Z)
	a = m.M
	CA = aeb
	goto iV
iW:
	CB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < CB {
		goto c7
	}
	CC = CB + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = CC
	if CC != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
c7:
	CD = 1520
	ev = m.G1
	aec = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[360])))
	CE = 0
	aed = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[70])))
	aee = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[1])))
	aef = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[361])))
	Q = Fn1963(m, ev+640240, 8, aec, CE, aed, aee, aef)
	a = m.M
	if Q == CE {
		i = CD
		j = h
		goto b
	}
	aeg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	aeh = m.G1
	aei = *(*int32)(unsafe.Add(a, uint32(aeh)+uint32(_consts[265])))
	CF = 0
	CG = m.Env.PyObject_CallObject(m, aei, CF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+56)) = CG
	if CG == CF {
		goto c8
	}
	aej = m.G1
	aek = *(*int32)(unsafe.Add(a, uint32(aej)+uint32(_consts[35])))
	bc = Fn1962(m, aek)
	a = m.M
	if bc != 0 {
		goto iX
	}
	FF = 0
iY:
	c = Q
	d = 1521
	e = FF
	f = 0
	g = h
	goto a
c8:
	b5 = Q
	b6 = CD
	b7 = h
	goto o
iX:
	ael = m.G1
	CH = *(*int32)(unsafe.Add(a, uint32(ael)+uint32(_consts[362])))
	aem = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	CI = *(*int32)(unsafe.Add(a, uint32(aem)+72))
	if CI == 0 {
		goto iZ
	}
	aen = m.T0[CI].(func(*base.Module, int32, int32) int32)(m, bc, CH)
	a = m.M
	mS = aen
i0:
	if mS != 0 {
		goto i1
	}
	FF = bc
	goto iY
iZ:
	aeo = m.Env.PyObject_GetAttr(m, bc, CH)
	a = m.M
	mS = aeo
	goto i0
i1:
	CJ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < CJ {
		goto c9
	}
	CK = CJ + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = CK
	if CK != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
c9:
	aep = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	*(*int32)(unsafe.Add(a, uint32(aep)+8)) = mS
	aeq = m.G2
	*(*int32)(unsafe.Add(a, uint32(Q)+72)) = aeq + 970
	mT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aer = *(*int32)(unsafe.Add(a, uint32(mT)+4))
	aes = m.G9
	aet = m.G1
	CL = *(*int32)(unsafe.Add(a, uint32(aet)+uint32(_consts[363])))
	if aer != aes {
		goto i2
	}
	aeu = m.Env.PyDict_SetItem(m, mT, CL, Q)
	a = m.M
	CM = aeu
i3:
	if CM < 0 {
		goto c8
	}
	CN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < CN {
		goto da
	}
	CO = CN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = CO
	if CO != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
da:
	CP = 1532
	ew = m.G1
	aew = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[364])))
	CQ = 0
	aex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[70])))
	aey = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[1])))
	aez = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[365])))
	bd = Fn1963(m, ew+640256, 8, aew, CQ, aex, aey, aez)
	a = m.M
	if bd == CQ {
		i = CP
		j = h
		goto b
	}
	aeA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	mU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aeB = *(*int32)(unsafe.Add(a, uint32(mU)+4))
	aeC = m.G9
	aeD = m.G1
	CR = *(*int32)(unsafe.Add(a, uint32(aeD)+uint32(_consts[366])))
	if aeB != aeC {
		goto i4
	}
	aeE = m.Env.PyDict_SetItem(m, mU, CR, bd)
	a = m.M
	CS = aeE
i5:
	if 0 <= CS {
		goto i6
	}
	b5 = bd
	b6 = CP
	b7 = h
	goto o
i2:
	aev = m.Env.PyObject_SetItem(m, mT, CL, Q)
	a = m.M
	CM = aev
	goto i3
i4:
	aeF = m.Env.PyObject_SetItem(m, mU, CR, bd)
	a = m.M
	CS = aeF
	goto i5
i6:
	CT = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < CT {
		goto db
	}
	CU = CT + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = CU
	if CU != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
db:
	CV = 1540
	ex = m.G1
	aeG = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[367])))
	CW = 0
	aeH = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[70])))
	aeI = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[1])))
	aeJ = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[368])))
	I = Fn1963(m, ex+640272, 8, aeG, CW, aeH, aeI, aeJ)
	a = m.M
	if I == CW {
		i = CV
		j = h
		goto b
	}
	aeK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	aeL = m.G1
	aeM = *(*int32)(unsafe.Add(a, uint32(aeL)+uint32(_consts[369])))
	CX = 0
	CY = m.Env.PyObject_CallObject(m, aeM, CX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+56)) = CY
	if CY == CX {
		goto dc
	}
	aeN = m.G1
	aeO = *(*int32)(unsafe.Add(a, uint32(aeN)+uint32(_consts[35])))
	be = Fn1962(m, aeO)
	a = m.M
	if be != 0 {
		goto i7
	}
	CZ = 0
	c = I
	d = 1543
	e = CZ
	f = CZ
	g = h
	goto a
dc:
	b5 = I
	b6 = CV
	b7 = h
	goto o
i7:
	aeP = m.G1
	C0 = *(*int32)(unsafe.Add(a, uint32(aeP)+uint32(_consts[370])))
	aeQ = *(*int32)(unsafe.Add(a, uint32(be)+4))
	C1 = *(*int32)(unsafe.Add(a, uint32(aeQ)+72))
	if C1 == 0 {
		goto i8
	}
	aeR = m.T0[C1].(func(*base.Module, int32, int32) int32)(m, be, C0)
	a = m.M
	mV = aeR
i9:
	if mV != 0 {
		goto ja
	}
	c = I
	d = 1543
	e = 0
	f = be
	g = h
	goto a
i8:
	aeS = m.Env.PyObject_GetAttr(m, be, C0)
	a = m.M
	mV = aeS
	goto i9
ja:
	C2 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < C2 {
		goto dd
	}
	C3 = C2 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = C3
	if C3 != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
dd:
	aeT = *(*int32)(unsafe.Add(a, uint32(I)+56))
	*(*int32)(unsafe.Add(a, uint32(aeT)+8)) = mV
	aeU = m.G1
	aeV = *(*int32)(unsafe.Add(a, uint32(aeU)+uint32(_consts[35])))
	bf = Fn1962(m, aeV)
	a = m.M
	if bf != 0 {
		goto jb
	}
	FE = 0
jc:
	c = I
	d = 1544
	e = FE
	f = 0
	g = h
	goto a
jb:
	aeW = m.G1
	C4 = *(*int32)(unsafe.Add(a, uint32(aeW)+uint32(_consts[371])))
	aeX = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	C5 = *(*int32)(unsafe.Add(a, uint32(aeX)+72))
	if C5 == 0 {
		goto jd
	}
	aeY = m.T0[C5].(func(*base.Module, int32, int32) int32)(m, bf, C4)
	a = m.M
	mW = aeY
je:
	if mW != 0 {
		goto jf
	}
	FE = bf
	goto jc
jd:
	aeZ = m.Env.PyObject_GetAttr(m, bf, C4)
	a = m.M
	mW = aeZ
	goto je
jf:
	C6 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < C6 {
		goto de
	}
	C7 = C6 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = C7
	if C7 != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
de:
	ae0 = *(*int32)(unsafe.Add(a, uint32(I)+56))
	*(*int32)(unsafe.Add(a, uint32(ae0)+12)) = mW
	ae1 = m.G2
	*(*int32)(unsafe.Add(a, uint32(I)+72)) = ae1 + 971
	mX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae2 = *(*int32)(unsafe.Add(a, uint32(mX)+4))
	ae3 = m.G9
	ae4 = m.G1
	C8 = *(*int32)(unsafe.Add(a, uint32(ae4)+uint32(_consts[372])))
	if ae2 != ae3 {
		goto jg
	}
	ae5 = m.Env.PyDict_SetItem(m, mX, C8, I)
	a = m.M
	C9 = ae5
jh:
	if C9 < 0 {
		goto dc
	}
	Da = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Da {
		goto df
	}
	Db = Da + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = Db
	if Db != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
df:
	mY = 1685
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		L = mY
		goto h
	}
	ae7 = m.G1
	ae8 = *(*int32)(unsafe.Add(a, uint32(ae7)+uint32(_consts[44])))
	ae9 = m.G5
	afa = m.Env.PyDict_SetItem(m, aa, ae8, ae9)
	a = m.M
	if afa < 0 {
		goto w
	}
	afb = m.G1
	afc = *(*int32)(unsafe.Add(a, uint32(afb)+uint32(_consts[192])))
	afd = m.G5
	afe = m.Env.PyDict_SetItem(m, aa, afc, afd)
	a = m.M
	if afe < 0 {
		goto w
	}
	aff = m.G1
	afg = *(*int32)(unsafe.Add(a, uint32(aff)+uint32(_consts[193])))
	afh = m.G5
	afi = m.Env.PyDict_SetItem(m, aa, afg, afh)
	a = m.M
	if afi < 0 {
		goto w
	}
	ey = m.G1
	afj = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[373])))
	Dc = 0
	afk = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[70])))
	afl = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[1])))
	afm = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[374])))
	ar = Fn1963(m, ey+640288, 8, afj, Dc, afk, afl, afm)
	a = m.M
	if ar == Dc {
		goto w
	}
	afn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+68)) = aa
	ez = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ez {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ez + 1
	if ez == 1073741823 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ez
	if ez != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
S:
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	afo = *(*int32)(unsafe.Add(a, uint32(mZ)+4))
	afp = m.G9
	afq = m.G1
	Dd = *(*int32)(unsafe.Add(a, uint32(afq)+uint32(_consts[375])))
	if afo != afp {
		goto ji
	}
	afr = m.Env.PyDict_SetItem(m, mZ, Dd, ar)
	a = m.M
	De = afr
jj:
	if 0 <= De {
		goto jk
	}
	Df = 0
	c = Df
	d = mY
	e = Df
	f = ar
	g = h
	goto a
jg:
	ae6 = m.Env.PyObject_SetItem(m, mX, C8, I)
	a = m.M
	C9 = ae6
	goto jh
w:
	b5 = aa
	b6 = mY
	b7 = h
	goto o
ji:
	afs = m.Env.PyObject_SetItem(m, mZ, Dd, ar)
	a = m.M
	De = afs
	goto jj
jk:
	Dg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < Dg {
		goto dg
	}
	Dh = Dg + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = Dh
	if Dh != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
dg:
	eA = m.G1
	aft = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[376])))
	afu = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[70])))
	afv = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[1])))
	afw = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[377])))
	bg = Fn1963(m, eA+640304, 8, aft, 0, afu, afv, afw)
	a = m.M
	if bg == 0 {
		m0 = 0
		c = m0
		d = 1714
		e = m0
		f = m0
		g = h
		goto a
	}
	afx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bg)
	a = m.M
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	afy = *(*int32)(unsafe.Add(a, uint32(m1)+4))
	afz = m.G9
	afA = m.G1
	Di = *(*int32)(unsafe.Add(a, uint32(afA)+uint32(_consts[378])))
	if afy != afz {
		goto jl
	}
	afB = m.Env.PyDict_SetItem(m, m1, Di, bg)
	a = m.M
	Dj = afB
jm:
	if 0 <= Dj {
		goto jn
	}
	Dk = 0
	c = Dk
	d = 1714
	e = Dk
	f = bg
	g = h
	goto a
jl:
	afC = m.Env.PyObject_SetItem(m, m1, Di, bg)
	a = m.M
	Dj = afC
	goto jm
jn:
	Dl = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < Dl {
		goto dh
	}
	Dm = Dl + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = Dm
	if Dm != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
dh:
	eB = m.G1
	afD = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[379])))
	afE = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[70])))
	afF = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[1])))
	afG = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[380])))
	bh = Fn1963(m, eB+640320, 8, afD, 0, afE, afF, afG)
	a = m.M
	if bh == 0 {
		m2 = 0
		c = m2
		d = 1730
		e = m2
		f = m2
		g = h
		goto a
	}
	afH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bh)
	a = m.M
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	afI = *(*int32)(unsafe.Add(a, uint32(m3)+4))
	afJ = m.G9
	afK = m.G1
	Dn = *(*int32)(unsafe.Add(a, uint32(afK)+uint32(_consts[381])))
	if afI != afJ {
		goto jo
	}
	afL = m.Env.PyDict_SetItem(m, m3, Dn, bh)
	a = m.M
	Do = afL
jp:
	if 0 <= Do {
		goto jq
	}
	Dp = 0
	c = Dp
	d = 1730
	e = Dp
	f = bh
	g = h
	goto a
jo:
	afM = m.Env.PyObject_SetItem(m, m3, Dn, bh)
	a = m.M
	Do = afM
	goto jp
jq:
	Dq = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < Dq {
		goto di
	}
	Dr = Dq + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = Dr
	if Dr != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
di:
	eC = m.G1
	Ds = 0
	afN = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[382])))
	afO = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[70])))
	afP = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[1])))
	afQ = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[383])))
	bi = Fn1963(m, eC+640336, Ds, afN, Ds, afO, afP, afQ)
	a = m.M
	if bi == 0 {
		m4 = 0
		c = m4
		d = 1746
		e = m4
		f = m4
		g = h
		goto a
	}
	afR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	afS = *(*int32)(unsafe.Add(a, uint32(m5)+4))
	afT = m.G9
	afU = m.G1
	Dt = *(*int32)(unsafe.Add(a, uint32(afU)+uint32(_consts[384])))
	if afS != afT {
		goto jr
	}
	afV = m.Env.PyDict_SetItem(m, m5, Dt, bi)
	a = m.M
	Du = afV
js:
	if 0 <= Du {
		goto jt
	}
	Dv = 0
	c = Dv
	d = 1746
	e = Dv
	f = bi
	g = h
	goto a
jr:
	afW = m.Env.PyObject_SetItem(m, m5, Dt, bi)
	a = m.M
	Du = afW
	goto js
jt:
	Dw = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < Dw {
		goto dj
	}
	Dx = Dw + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = Dx
	if Dx != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
dj:
	m6 = 1759
	eD = m.G1
	afX = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[385])))
	Dy = 0
	afY = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[70])))
	afZ = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[1])))
	af0 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[386])))
	v = Fn1963(m, eD+640352, 8, afX, Dy, afY, afZ, af0)
	a = m.M
	if v == Dy {
		i = m6
		j = h
		goto b
	}
	af1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	af2 = m.G1
	af3 = *(*int32)(unsafe.Add(a, uint32(af2)+uint32(_consts[387])))
	Dz = m.Env.PyObject_CallObject(m, af3, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = Dz
	if Dz == 0 {
		DA = 0
		c = DA
		d = m6
		e = DA
		f = v
		g = h
		goto a
	}
	af4 = m.G1
	af5 = *(*int32)(unsafe.Add(a, uint32(af4)+uint32(_consts[37])))
	bj = Fn1962(m, af5)
	a = m.M
	if bj != 0 {
		goto ju
	}
	FD = 0
jv:
	c = FD
	d = 1760
	e = 0
	f = v
	g = h
	goto a
ju:
	af6 = m.G1
	DB = *(*int32)(unsafe.Add(a, uint32(af6)+uint32(_consts[388])))
	af7 = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	DC = *(*int32)(unsafe.Add(a, uint32(af7)+72))
	if DC == 0 {
		goto jw
	}
	af8 = m.T0[DC].(func(*base.Module, int32, int32) int32)(m, bj, DB)
	a = m.M
	m7 = af8
jx:
	if m7 != 0 {
		goto jy
	}
	FD = bj
	goto jv
jw:
	af9 = m.Env.PyObject_GetAttr(m, bj, DB)
	a = m.M
	m7 = af9
	goto jx
jy:
	DD = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < DD {
		goto dk
	}
	DE = DD + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = DE
	if DE != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
dk:
	aga = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(aga)+8)) = m7
	agb = m.G1
	agc = *(*int32)(unsafe.Add(a, uint32(agb)+uint32(_consts[37])))
	bk = Fn1962(m, agc)
	a = m.M
	if bk != 0 {
		goto jz
	}
	DF = 0
	FB = DF
	FC = DF
jA:
	c = FB
	d = 1761
	e = FC
	f = v
	g = h
	goto a
jz:
	agd = m.G1
	DG = *(*int32)(unsafe.Add(a, uint32(agd)+uint32(_consts[388])))
	age = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	DH = *(*int32)(unsafe.Add(a, uint32(age)+72))
	if DH == 0 {
		goto jB
	}
	agf = m.T0[DH].(func(*base.Module, int32, int32) int32)(m, bk, DG)
	a = m.M
	m8 = agf
jC:
	if m8 != 0 {
		goto jD
	}
	FB = 0
	FC = bk
	goto jA
jB:
	agg = m.Env.PyObject_GetAttr(m, bk, DG)
	a = m.M
	m8 = agg
	goto jC
jD:
	DI = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < DI {
		goto dl
	}
	DJ = DI + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = DJ
	if DJ != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
dl:
	agh = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(agh)+12)) = m8
	agi = m.G1
	agj = *(*int32)(unsafe.Add(a, uint32(agi)+uint32(_consts[37])))
	bl = Fn1962(m, agj)
	a = m.M
	if bl != 0 {
		goto jE
	}
	FA = 0
jF:
	c = FA
	d = 1762
	e = 0
	f = v
	g = h
	goto a
jE:
	agk = m.G1
	DK = *(*int32)(unsafe.Add(a, uint32(agk)+uint32(_consts[388])))
	agl = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	DL = *(*int32)(unsafe.Add(a, uint32(agl)+72))
	if DL == 0 {
		goto jG
	}
	agm = m.T0[DL].(func(*base.Module, int32, int32) int32)(m, bl, DK)
	a = m.M
	m9 = agm
jH:
	if m9 != 0 {
		goto jI
	}
	FA = bl
	goto jF
jG:
	agn = m.Env.PyObject_GetAttr(m, bl, DK)
	a = m.M
	m9 = agn
	goto jH
jI:
	DM = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < DM {
		goto dm
	}
	DN = DM + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = DN
	if DN != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
dm:
	ago = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(ago)+16)) = m9
	agp = m.G2
	*(*int32)(unsafe.Add(a, uint32(v)+72)) = agp + 972
	na = *(*int32)(unsafe.Add(a, uint32(b)+56))
	agq = *(*int32)(unsafe.Add(a, uint32(na)+4))
	agr = m.G9
	ags = m.G1
	DO = *(*int32)(unsafe.Add(a, uint32(ags)+uint32(_consts[389])))
	if agq != agr {
		goto jJ
	}
	agt = m.Env.PyDict_SetItem(m, na, DO, v)
	a = m.M
	DP = agt
jK:
	if 0 <= DP {
		goto jL
	}
	DQ = 0
	c = DQ
	d = m6
	e = DQ
	f = v
	g = h
	goto a
jJ:
	agu = m.Env.PyObject_SetItem(m, na, DO, v)
	a = m.M
	DP = agu
	goto jK
jL:
	DR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < DR {
		goto dn
	}
	DS = DR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = DS
	if DS != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
dn:
	nb = 1795
	eE = m.G1
	agv = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[390])))
	DT = 0
	agw = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[70])))
	agx = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[1])))
	agy = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[391])))
	w = Fn1963(m, eE+640368, 8, agv, DT, agw, agx, agy)
	a = m.M
	if w == DT {
		i = nb
		j = h
		goto b
	}
	agz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	agA = m.G1
	agB = *(*int32)(unsafe.Add(a, uint32(agA)+uint32(_consts[387])))
	DU = m.Env.PyObject_CallObject(m, agB, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+56)) = DU
	if DU == 0 {
		DV = 0
		c = DV
		d = nb
		e = DV
		f = w
		g = h
		goto a
	}
	agC = m.G1
	agD = *(*int32)(unsafe.Add(a, uint32(agC)+uint32(_consts[37])))
	bm = Fn1962(m, agD)
	a = m.M
	if bm == 0 {
		goto do
	}
	agE = m.G1
	DW = *(*int32)(unsafe.Add(a, uint32(agE)+uint32(_consts[388])))
	agF = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	DX = *(*int32)(unsafe.Add(a, uint32(agF)+72))
	if DX == 0 {
		goto jM
	}
	agG = m.T0[DX].(func(*base.Module, int32, int32) int32)(m, bm, DW)
	a = m.M
	nc = agG
jN:
	if nc != 0 {
		goto jO
	}
	Fy = 0
	Fz = bm
jP:
	c = Fy
	d = 1796
	e = Fz
	f = w
	g = h
	goto a
dp:
	Fy = Fx
	Fz = 0
	goto jP
do:
	Fx = 0
	goto dp
jM:
	agH = m.Env.PyObject_GetAttr(m, bm, DW)
	a = m.M
	nc = agH
	goto jN
jO:
	DY = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < DY {
		goto dq
	}
	DZ = DY + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = DZ
	if DZ != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
dq:
	agI = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(agI)+8)) = nc
	agJ = m.G1
	agK = *(*int32)(unsafe.Add(a, uint32(agJ)+uint32(_consts[37])))
	bn = Fn1962(m, agK)
	a = m.M
	if bn == 0 {
		goto do
	}
	agL = m.G1
	D0 = *(*int32)(unsafe.Add(a, uint32(agL)+uint32(_consts[388])))
	agM = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	D1 = *(*int32)(unsafe.Add(a, uint32(agM)+72))
	if D1 == 0 {
		goto jQ
	}
	agN = m.T0[D1].(func(*base.Module, int32, int32) int32)(m, bn, D0)
	a = m.M
	nd = agN
jR:
	if nd != 0 {
		goto jS
	}
	Fx = bn
	goto dp
jQ:
	agO = m.Env.PyObject_GetAttr(m, bn, D0)
	a = m.M
	nd = agO
	goto jR
jS:
	D2 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < D2 {
		goto dr
	}
	D3 = D2 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = D3
	if D3 != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
dr:
	agP = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(agP)+12)) = nd
	agQ = m.G1
	agR = *(*int32)(unsafe.Add(a, uint32(agQ)+uint32(_consts[37])))
	bo = Fn1962(m, agR)
	a = m.M
	if bo == 0 {
		D4 = 0
		c = D4
		d = 1797
		e = D4
		f = w
		g = h
		goto a
	}
	agS = m.G1
	D5 = *(*int32)(unsafe.Add(a, uint32(agS)+uint32(_consts[388])))
	agT = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	D6 = *(*int32)(unsafe.Add(a, uint32(agT)+72))
	if D6 == 0 {
		goto jT
	}
	agU = m.T0[D6].(func(*base.Module, int32, int32) int32)(m, bo, D5)
	a = m.M
	ne = agU
jU:
	if ne != 0 {
		goto jV
	}
	c = 0
	d = 1797
	e = bo
	f = w
	g = h
	goto a
jT:
	agV = m.Env.PyObject_GetAttr(m, bo, D5)
	a = m.M
	ne = agV
	goto jU
jV:
	D7 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < D7 {
		goto ds
	}
	D8 = D7 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = D8
	if D8 != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ds:
	agW = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(agW)+16)) = ne
	agX = m.G2
	*(*int32)(unsafe.Add(a, uint32(w)+72)) = agX + 973
	nf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	agY = *(*int32)(unsafe.Add(a, uint32(nf)+4))
	agZ = m.G9
	ag0 = m.G1
	D9 = *(*int32)(unsafe.Add(a, uint32(ag0)+uint32(_consts[392])))
	if agY != agZ {
		goto jW
	}
	ag1 = m.Env.PyDict_SetItem(m, nf, D9, w)
	a = m.M
	Ea = ag1
jX:
	if 0 <= Ea {
		goto jY
	}
	Eb = 0
	c = Eb
	d = nb
	e = Eb
	f = w
	g = h
	goto a
jW:
	ag2 = m.Env.PyObject_SetItem(m, nf, D9, w)
	a = m.M
	Ea = ag2
	goto jX
jY:
	Ec = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Ec {
		goto dt
	}
	Ed = Ec + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = Ed
	if Ed != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
dt:
	eF = m.G1
	Ee = 0
	ag3 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[393])))
	ag4 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[70])))
	ag5 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[1])))
	ag6 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[394])))
	bp = Fn1963(m, eF+640384, Ee, ag3, Ee, ag4, ag5, ag6)
	a = m.M
	if bp == 0 {
		ng = 0
		c = ng
		d = 1829
		e = ng
		f = ng
		g = h
		goto a
	}
	ag7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bp)
	a = m.M
	nh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ag8 = *(*int32)(unsafe.Add(a, uint32(nh)+4))
	ag9 = m.G9
	aha = m.G1
	Ef = *(*int32)(unsafe.Add(a, uint32(aha)+uint32(_consts[395])))
	if ag8 != ag9 {
		goto jZ
	}
	ahb = m.Env.PyDict_SetItem(m, nh, Ef, bp)
	a = m.M
	Eg = ahb
j0:
	if 0 <= Eg {
		goto j1
	}
	Eh = 0
	c = Eh
	d = 1829
	e = Eh
	f = bp
	g = h
	goto a
jZ:
	ahc = m.Env.PyObject_SetItem(m, nh, Ef, bp)
	a = m.M
	Eg = ahc
	goto j0
j1:
	Ei = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < Ei {
		goto du
	}
	Ej = Ei + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = Ej
	if Ej != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
du:
	eG = m.G1
	Ek = 0
	ahd = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[396])))
	ahe = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[70])))
	ahf = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[1])))
	ahg = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[397])))
	bq = Fn1963(m, eG+640400, Ek, ahd, Ek, ahe, ahf, ahg)
	a = m.M
	if bq == 0 {
		ni = 0
		c = ni
		d = 1834
		e = ni
		f = ni
		g = h
		goto a
	}
	ahh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bq)
	a = m.M
	nj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ahi = *(*int32)(unsafe.Add(a, uint32(nj)+4))
	ahj = m.G9
	ahk = m.G1
	El = *(*int32)(unsafe.Add(a, uint32(ahk)+uint32(_consts[398])))
	if ahi != ahj {
		goto j2
	}
	ahl = m.Env.PyDict_SetItem(m, nj, El, bq)
	a = m.M
	Em = ahl
j3:
	if 0 <= Em {
		goto j4
	}
	En = 0
	c = En
	d = 1834
	e = En
	f = bq
	g = h
	goto a
j2:
	ahm = m.Env.PyObject_SetItem(m, nj, El, bq)
	a = m.M
	Em = ahm
	goto j3
j4:
	Eo = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < Eo {
		goto dv
	}
	Ep = Eo + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = Ep
	if Ep != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
dv:
	eH = m.G1
	Eq = 0
	ahn = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[399])))
	aho = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[70])))
	ahp = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[1])))
	ahq = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[400])))
	br = Fn1963(m, eH+640416, Eq, ahn, Eq, aho, ahp, ahq)
	a = m.M
	if br == 0 {
		nk = 0
		c = nk
		d = 1851
		e = nk
		f = nk
		g = h
		goto a
	}
	ahr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, br)
	a = m.M
	nl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ahs = *(*int32)(unsafe.Add(a, uint32(nl)+4))
	aht = m.G9
	ahu = m.G1
	Er = *(*int32)(unsafe.Add(a, uint32(ahu)+uint32(_consts[401])))
	if ahs != aht {
		goto j5
	}
	ahv = m.Env.PyDict_SetItem(m, nl, Er, br)
	a = m.M
	Es = ahv
j6:
	if 0 <= Es {
		goto j7
	}
	Et = 0
	c = Et
	d = 1851
	e = Et
	f = br
	g = h
	goto a
j5:
	ahw = m.Env.PyObject_SetItem(m, nl, Er, br)
	a = m.M
	Es = ahw
	goto j6
j7:
	Eu = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < Eu {
		goto dw
	}
	Ev = Eu + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = Ev
	if Ev != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
dw:
	eI = m.G1
	Ew = 0
	ahx = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[402])))
	ahy = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[70])))
	ahz = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[1])))
	ahA = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[403])))
	bs = Fn1963(m, eI+640432, Ew, ahx, Ew, ahy, ahz, ahA)
	a = m.M
	if bs == 0 {
		nm = 0
		c = nm
		d = 1901
		e = nm
		f = nm
		g = h
		goto a
	}
	ahB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	nn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ahC = *(*int32)(unsafe.Add(a, uint32(nn)+4))
	ahD = m.G9
	ahE = m.G1
	Ex = *(*int32)(unsafe.Add(a, uint32(ahE)+uint32(_consts[404])))
	if ahC != ahD {
		goto j8
	}
	ahF = m.Env.PyDict_SetItem(m, nn, Ex, bs)
	a = m.M
	Ey = ahF
j9:
	if 0 <= Ey {
		goto ka
	}
	Ez = 0
	c = Ez
	d = 1901
	e = Ez
	f = bs
	g = h
	goto a
j8:
	ahG = m.Env.PyObject_SetItem(m, nn, Ex, bs)
	a = m.M
	Ey = ahG
	goto j9
ka:
	EA = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < EA {
		goto dx
	}
	EB = EA + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = EB
	if EB != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
dx:
	eJ = m.G1
	EC = 0
	ahH = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[405])))
	ahI = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[70])))
	ahJ = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[1])))
	ahK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[406])))
	bt = Fn1963(m, eJ+640448, EC, ahH, EC, ahI, ahJ, ahK)
	a = m.M
	if bt == 0 {
		no = 0
		c = no
		d = 1975
		e = no
		f = no
		g = h
		goto a
	}
	ahL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bt)
	a = m.M
	np = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ahM = *(*int32)(unsafe.Add(a, uint32(np)+4))
	ahN = m.G9
	ahO = m.G1
	ED = *(*int32)(unsafe.Add(a, uint32(ahO)+uint32(_consts[407])))
	if ahM != ahN {
		goto kb
	}
	ahP = m.Env.PyDict_SetItem(m, np, ED, bt)
	a = m.M
	EE = ahP
kc:
	if 0 <= EE {
		goto kd
	}
	EF = 0
	c = EF
	d = 1975
	e = EF
	f = bt
	g = h
	goto a
kb:
	ahQ = m.Env.PyObject_SetItem(m, np, ED, bt)
	a = m.M
	EE = ahQ
	goto kc
kd:
	EG = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < EG {
		goto dy
	}
	EH = EG + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = EH
	if EH != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
dy:
	eK = m.G1
	EI = 0
	ahR = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[408])))
	ahS = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[70])))
	ahT = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[1])))
	ahU = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[409])))
	bu = Fn1963(m, eK+640464, EI, ahR, EI, ahS, ahT, ahU)
	a = m.M
	if bu == 0 {
		nq = 0
		c = nq
		d = 1980
		e = nq
		f = nq
		g = h
		goto a
	}
	ahV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bu)
	a = m.M
	nr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ahW = *(*int32)(unsafe.Add(a, uint32(nr)+4))
	ahX = m.G9
	ahY = m.G1
	EJ = *(*int32)(unsafe.Add(a, uint32(ahY)+uint32(_consts[410])))
	if ahW != ahX {
		goto ke
	}
	ahZ = m.Env.PyDict_SetItem(m, nr, EJ, bu)
	a = m.M
	EK = ahZ
kf:
	if 0 <= EK {
		goto kg
	}
	EL = 0
	c = EL
	d = 1980
	e = EL
	f = bu
	g = h
	goto a
ke:
	ah0 = m.Env.PyObject_SetItem(m, nr, EJ, bu)
	a = m.M
	EK = ah0
	goto kf
kg:
	EM = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < EM {
		goto dz
	}
	EN = EM + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = EN
	if EN != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
dz:
	eL = m.G1
	EO = 0
	ah1 = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[411])))
	ah2 = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[70])))
	ah3 = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[1])))
	ah4 = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[412])))
	bv = Fn1963(m, eL+640480, EO, ah1, EO, ah2, ah3, ah4)
	a = m.M
	if bv == 0 {
		ns = 0
		c = ns
		d = 1985
		e = ns
		f = ns
		g = h
		goto a
	}
	ah5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bv)
	a = m.M
	nt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ah6 = *(*int32)(unsafe.Add(a, uint32(nt)+4))
	ah7 = m.G9
	ah8 = m.G1
	EP = *(*int32)(unsafe.Add(a, uint32(ah8)+uint32(_consts[413])))
	if ah6 != ah7 {
		goto kh
	}
	ah9 = m.Env.PyDict_SetItem(m, nt, EP, bv)
	a = m.M
	EQ = ah9
ki:
	if 0 <= EQ {
		goto kj
	}
	ER = 0
	c = ER
	d = 1985
	e = ER
	f = bv
	g = h
	goto a
kh:
	aia = m.Env.PyObject_SetItem(m, nt, EP, bv)
	a = m.M
	EQ = aia
	goto ki
kj:
	ES = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ES {
		goto dA
	}
	ET = ES + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ET
	if ET != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
dA:
	eM = m.G1
	EU = 0
	aib = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[414])))
	aic = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[70])))
	aid = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[1])))
	aie = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[415])))
	bw = Fn1963(m, eM+640496, EU, aib, EU, aic, aid, aie)
	a = m.M
	if bw == 0 {
		nu = 0
		c = nu
		d = 1990
		e = nu
		f = nu
		g = h
		goto a
	}
	aif = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bw)
	a = m.M
	nv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aig = *(*int32)(unsafe.Add(a, uint32(nv)+4))
	aih = m.G9
	aii = m.G1
	EV = *(*int32)(unsafe.Add(a, uint32(aii)+uint32(_consts[416])))
	if aig != aih {
		goto kk
	}
	aij = m.Env.PyDict_SetItem(m, nv, EV, bw)
	a = m.M
	EW = aij
kl:
	if 0 <= EW {
		goto km
	}
	EX = 0
	c = EX
	d = 1990
	e = EX
	f = bw
	g = h
	goto a
kk:
	aik = m.Env.PyObject_SetItem(m, nv, EV, bw)
	a = m.M
	EW = aik
	goto kl
km:
	EY = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < EY {
		goto dB
	}
	EZ = EY + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = EZ
	if EZ != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
dB:
	eN = m.G1
	E0 = 0
	ail = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[417])))
	aim = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[70])))
	ain = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[1])))
	aio = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[418])))
	bx = Fn1963(m, eN+640512, E0, ail, E0, aim, ain, aio)
	a = m.M
	if bx == 0 {
		nw = 0
		c = nw
		d = 2076
		e = nw
		f = nw
		g = h
		goto a
	}
	aip = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bx)
	a = m.M
	nx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aiq = *(*int32)(unsafe.Add(a, uint32(nx)+4))
	air = m.G9
	ais = m.G1
	E1 = *(*int32)(unsafe.Add(a, uint32(ais)+uint32(_consts[419])))
	if aiq != air {
		goto kn
	}
	ait = m.Env.PyDict_SetItem(m, nx, E1, bx)
	a = m.M
	E2 = ait
ko:
	if 0 <= E2 {
		goto kp
	}
	E3 = 0
	c = E3
	d = 2076
	e = E3
	f = bx
	g = h
	goto a
kn:
	aiu = m.Env.PyObject_SetItem(m, nx, E1, bx)
	a = m.M
	E2 = aiu
	goto ko
kp:
	E4 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < E4 {
		goto dC
	}
	E5 = E4 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = E5
	if E5 != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
dC:
	eO = m.G1
	E6 = 0
	aiv = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[420])))
	aiw = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[70])))
	aix = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[1])))
	aiy = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[421])))
	by = Fn1963(m, eO+640528, E6, aiv, E6, aiw, aix, aiy)
	a = m.M
	if by == 0 {
		ny = 0
		c = ny
		d = 2091
		e = ny
		f = ny
		g = h
		goto a
	}
	aiz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, by)
	a = m.M
	nz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aiA = *(*int32)(unsafe.Add(a, uint32(nz)+4))
	aiB = m.G9
	aiC = m.G1
	E7 = *(*int32)(unsafe.Add(a, uint32(aiC)+uint32(_consts[422])))
	if aiA != aiB {
		goto kq
	}
	aiD = m.Env.PyDict_SetItem(m, nz, E7, by)
	a = m.M
	E8 = aiD
kr:
	if 0 <= E8 {
		goto ks
	}
	E9 = 0
	c = E9
	d = 2091
	e = E9
	f = by
	g = h
	goto a
kq:
	aiE = m.Env.PyObject_SetItem(m, nz, E7, by)
	a = m.M
	E8 = aiE
	goto kr
ks:
	Fa = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < Fa {
		goto dD
	}
	Fb = Fa + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = Fb
	if Fb != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
dD:
	eP = m.G1
	Fc = 0
	aiF = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[423])))
	aiG = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[70])))
	aiH = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[1])))
	aiI = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[424])))
	bz = Fn1963(m, eP+640544, Fc, aiF, Fc, aiG, aiH, aiI)
	a = m.M
	if bz == 0 {
		nA = 0
		c = nA
		d = 2094
		e = nA
		f = nA
		g = h
		goto a
	}
	aiJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bz)
	a = m.M
	nB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aiK = *(*int32)(unsafe.Add(a, uint32(nB)+4))
	aiL = m.G9
	aiM = m.G1
	Fd = *(*int32)(unsafe.Add(a, uint32(aiM)+uint32(_consts[425])))
	if aiK != aiL {
		goto kt
	}
	aiN = m.Env.PyDict_SetItem(m, nB, Fd, bz)
	a = m.M
	Fe = aiN
ku:
	if 0 <= Fe {
		goto kv
	}
	Ff = 0
	c = Ff
	d = 2094
	e = Ff
	f = bz
	g = h
	goto a
kt:
	aiO = m.Env.PyObject_SetItem(m, nB, Fd, bz)
	a = m.M
	Fe = aiO
	goto ku
kv:
	Fg = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < Fg {
		goto dE
	}
	Fh = Fg + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = Fh
	if Fh != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
dE:
	aiP = m.G1
	Fi = 421
	ge = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aiQ = *(*int32)(unsafe.Add(a, uint32(aiP)+uint32(_consts[168])))
	aiR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aiS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bJ = Fn1967(m, ge, aiQ, aiR, aiS)
	a = m.M
	if bJ == 0 {
		L = Fi
		goto h
	}
	aiT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	Fj = m.G1
	aiU = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[1])))
	aiV = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[168])))
	aiW = m.Env.PyDict_SetItem(m, aiU, aiV, bJ)
	a = m.M
	if !(0 <= aiW) {
		Fk = 0
		c = Fk
		d = Fi
		e = Fk
		f = bJ
		g = h
		goto a
	}
	Fl = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < Fl {
		goto dF
	}
	Fm = Fl + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = Fm
	if Fm != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
dF:
	nC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn = *(*int32)(unsafe.Add(a, uint32(nC)))
	if 1073741823 < Fn {
		goto dG
	}
	Fo = Fn + -1
	*(*int32)(unsafe.Add(a, uint32(nC))) = Fo
	if Fo != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, nC)
	a = m.M
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Fp = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < Fp {
		goto dH
	}
	Fq = Fp + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = Fq
	if Fq != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	nD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fr = *(*int32)(unsafe.Add(a, uint32(nD)))
	if 1073741823 < Fr {
		goto dI
	}
	Fs = Fr + -1
	*(*int32)(unsafe.Add(a, uint32(nD))) = Fs
	if Fs != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, nD)
	a = m.M
dI:
	nE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nE
	nF = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nF
	if nF == nE {
		ab = nE
		goto k
	}
	Ft = 0
	Fu = m.G1
	aiX = *(*int32)(unsafe.Add(a, uint32(Fu)+uint32(_consts[1])))
	aiY = *(*int32)(unsafe.Add(a, uint32(Fu)+uint32(_consts[426])))
	aiZ = m.Env.PyDict_SetItem(m, aiX, aiY, nF)
	a = m.M
	if aiZ < Ft {
		ab = Ft
		goto k
	}
	nG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fv = *(*int32)(unsafe.Add(a, uint32(nG)))
	if 1073741823 < Fv {
		goto n
	}
	Fw = Fv + -1
	*(*int32)(unsafe.Add(a, uint32(nG))) = Fw
	if Fw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, nG)
	a = m.M
	goto n
dM:
	ai7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai7 != 0 {
		goto n
	}
	ai8 = m.G1
	ai9 = m.G3
	aja = *(*int32)(unsafe.Add(a, uint32(ai9)))
	m.Env.PyErr_SetString(m, aja, ai8+16987)
	a = m.M
	goto n
dO:
	Gt = 0
	goto dP
}
func Fn1996(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn8219(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a9, pI, b, c, pJ, pK, gf, dP, pL, pM, pN, gg, gh, bv, gi, pO int32
	var pP, gj, gk, b3, pQ, gl, u, dQ, aK, b4, gm, gn, pR, pS, dR, gp int32
	var pT, pU, pV, dS, gq, dT, gr, gs, gt, pW, E, pX, pY, gu, b5, gv int32
	var dU, gw, gx, gy, dV, gz, pZ, p0, J, dW, p1, p2, gA, b6, p3, dX int32
	var gB, dY, gC, dZ, gD, d0, p4, gE, ba, gF, p5, p6, p7, d1, gG, gH int32
	var b7, p8, gI, gJ, b8, gK, gL, p9, gM, d2, qa, gN, qb, qc, K, gO int32
	var gP, gQ, gR, qd, qe, U, gS, d3, gT, gU, gV, qf, qg, qh, qi, gW int32
	var gX, gY, gZ, g0, b9, bb, qj, ap, qk, g1, ql, g2, qm, qn, A, g3 int32
	var g4, g5, g6, g7, g8, qo, bw, qp, qq, d4, qr, qs, qt, ai, qu, qv int32
	var qw, qx, qy, d5, g9, ha, hb, qz, bx, hc, hd, d6, bc, qA, aq, qB int32
	var he, qC, hf, qD, qE, L, hg, hh, hi, hj, qF, qG, hk, hl, d7, hm int32
	var hn, ho, ca, cb, hp, hq, by, qH, qI, hr, hs, d8, bd, ht, qJ, qK int32
	var qL, hu, hv, qM, cc, qN, qO, qP, bz, qQ, qR, hw, hx, qS, qT, bA int32
	var v, qU, hy, d9, qV, hz, qW, qX, cd, hA, B, ea, hB, qY, hC, qZ int32
	var q0, hD, ce, hE, q1, hF, q2, q3, q4, hG, cf, hH, hI, hJ, hK, hL int32
	var hM, bB, bC, bD, hN, be, bE, cg, q5, q6, q7, q8, q9, hO, eb, hP int32
	var ra, ec, ed, hQ, rb, hR, ch, ci, bf, cj, ck, ee, ef, e, eg, eh int32
	var cl, hS, hT, cm, rc, hU, hV, cn, hW, rd, ei, re, bF, hX, hY, rf int32
	var rg, rh, hZ, aj, ri, rj, co, ej, h0, h1, h2, h3, h4, bG, h5, h6 int32
	var rk, rl, rm, cp, h7, h8, cq, h9, ia, ek, bH, bI, rn, ro, aL, ib int32
	var rp, rq, el, ic, id, ie, ig, ih, ii, em, ij, ik, cr, rr, bg, il int32
	var en, im, in, io, cs, ip, iq, ir, rs, is, eo, rt, it, ru, rv, ep int32
	var eq, ct, iu, iv, rw, iw, er, rx, ix, ry, rz, N, es, rA, rB, rC int32
	var rD, iy, iz, bJ, iA, iB, iC, iD, iE, iF, iG, iH, rE, iI, et, eu int32
	var rF, bh, cu, V, iJ, iK, rG, iL, iM, rH, rI, rJ, iN, rK, iO, cv int32
	var iP, iQ, ev, rL, iR, bi, aM, cw, ar, iS, iT, rM, iU, rN, iV, rO int32
	var rP, ew, iW, iX, cx, rQ, rR, as, rS, iY, rT, iZ, rU, rV, W, i0 int32
	var i1, rW, rX, cy, cz, i2, i3, i4, i5, ex, bK, i6, i7, rY, rZ, bj int32
	var i8, i9, cA, cB, r0, ja, jb, jc, jd, je, jf, jg, jh, r1, r2, r3 int32
	var r4, r5, r6, r7, ji, ey, jj, jk, cC, jl, cD, jm, jn, r8, ez, jo int32
	var r9, sa, jp, cE, jq, jr, bL, js, sb, sc, jt, ju, jv, cF, sd, jw int32
	var d, jx, eA, cG, ak, se, sf, jy, sg, eB, jz, eC, jA, jB, eD, cH int32
	var eE, jC, sh, si, sj, jD, jE, jF, sk, sl, sm, jG, cI, jH, jI, cJ int32
	var eF, jJ, sn, jK, eG, jL, so, jM, sp, cK, jN, jO, F, cL, jP, sq int32
	var sr, jQ, jR, eH, jS, ss, jT, eI, jU, jV, bM, st, su, sv, sw, eJ int32
	var jW, jX, jY, sx, sy, sz, eK, jZ, eL, j0, j1, j2, sA, G, cM, j3 int32
	var eM, j4, j5, eN, sB, eO, cN, j6, j7, j8, j9, eP, sC, ka, kb, sD int32
	var sE, sF, kc, sG, sH, kd, ke, kf, cO, kg, kh, cP, sI, ki, kj, kk int32
	var aN, sJ, at, sK, kl, sL, sM, sN, cQ, eQ, km, kn, ko, kp, bN, kq int32
	var kr, eR, eS, eT, sO, sP, eU, ks, sQ, sR, eV, sS, sT, eW, kt, ku int32
	var sU, kv, eX, sV, kw, sW, sX, O, au, kx, sY, sZ, s0, s1, ky, kz int32
	var kA, kB, kC, s2, cR, bO, s3, cS, s4, s5, eY, aO, kD, kE, s6, eZ int32
	var s7, bP, kF, kG, s8, s9, ta, e0, e1, aP, tb, kH, tc, kI, td, te int32
	var X, kJ, kK, kL, tf, tg, bk, bl, kM, kN, e2, e3, kO, kP, av, cT int32
	var aQ, cU, th, ti, Y, kQ, kR, kS, kT, e4, Z, tj, tk, kU, cV, kV int32
	var tl, kW, tm, tn, to, e5, cW, kX, kY, kZ, k0, k1, k2, tp, tq, aa int32
	var aR, k3, k4, tr, e6, ts, bQ, k5, k6, tt, tu, tv, e7, e8, aS, tw int32
	var k7, tx, k8, ty, tz, ab, k9, la, lb, tA, tB, bm, bn, lc, ld, e9 int32
	var fa, le, lf, aw, aT, cX, cY, tC, tD, tE, lg, lh, li, lj, fb, al int32
	var tF, tG, lk, cZ, ll, tH, lm, tI, tJ, tK, fc, c0, ln, lo, fd, lp int32
	var lq, lr, ls, ax, lt, tL, tM, bo, fe, lu, lv, lw, tN, tO, tP, tQ int32
	var tR, tS, tT, tU, lx, ly, tV, aU, lz, ff, fg, lA, lB, tW, lC, fh int32
	var tX, lD, tY, tZ, c1, fi, c2, lE, lF, t0, lG, fj, t1, lH, t2, t3 int32
	var P, lI, t4, t5, t6, t7, lJ, lK, lL, lM, lN, lO, t8, fk, aV, t9 int32
	var lP, fl, lQ, fm, lR, ua, aW, C, H, lS, ub, fn, uc, bR, lT, lU int32
	var ud, ue, uf, lV, Q, ug, lW, uh, lX, ui, uj, R, lY, lZ, l3, uk int32
	var ul, um, fo, l4, fp, l5, l6, l7, l8, fq, l9, ma, un, fr, aX, uo int32
	var mb, fs, mc, ft, md, up, aY, am, ac, uq, ur, me, mf, c3, mg, mh int32
	var aZ, mi, us, ut, uu, c4, mj, mk, ml, mm, a0, mn, uv, mo, uw, ux int32
	var mp, mq, mr, fu, ms, mt, mu, mv, mw, mx, my, mz, mA, mB, mC, mD int32
	var c5, c6, c7, mE, mF, c8, mG, uy, w, uz, a1, uA, S, uB, uC, uD int32
	var bS, fv, fw, mH, mI, fx, fy, mJ, fz, uE, fA, mK, uF, mL, fB, mM int32
	var fC, fD, mN, mO, fE, mP, uG, I, c9, uH, uI, mQ, fF, mR, fG, uJ int32
	var mS, uK, uL, an, fH, uM, mT, uN, mU, uO, uP, mV, fI, uQ, uR, uS int32
	var uT, mW, fJ, mX, mY, mZ, fK, m0, m1, m2, da, m3, m4, m5, db, m6 int32
	var m7, m8, dc, m9, na, nb, dd, nc, nd, ne, nf, ng, nh, ni, nj, nk int32
	var uU, fL, uV, bT, nl, nm, uW, uX, uY, nn, fM, no, a2, uZ, np, u0 int32
	var nq, u1, u2, ad, fN, nr, ns, nt, u3, u4, bp, bq, nu, nv, fO, fP int32
	var nw, nx, de, a3, ay, df, u5, ae, ny, nz, nA, nB, nC, u6, u7, u8 int32
	var u9, fQ, nD, nE, nF, nG, nH, va, nI, fR, vb, nJ, vc, vd, af, a4 int32
	var nK, nL, ve, fS, vf, bU, nM, nN, vg, vh, vi, fT, fU, a5, vj, nO int32
	var vk, nP, vl, vm, ag, nQ, nR, nS, vn, vo, br, bs, nT, nU, fV, fW int32
	var nV, nW, az, dg, a6, dh, nX, ah, nY, nZ, n0, n1, n2, vp, vq, n3 int32
	var di, n4, vr, vs, vt, dj, dk, n5, n6, fX, vu, fY, n7, n8, n9, oa int32
	var ob, oc, od, oe, of, og, dl, bt, oh, oi, dm, oj, ok, ol, dn, om int32
	var on, oo, do, op, oq, aA, or, vv, dp, a7, aB, vw, os, vx, vy, vz int32
	var vA, vB, fZ, ot, f0, ou, vC, ov, f1, ow, vD, vE, f2, dq, vF, f3 int32
	var vG, bV, ox, oy, vH, vI, vJ, oz, ao, vK, oA, vL, oB, vM, vN, D int32
	var f4, oC, oD, oE, vO, oF, vP, a8, oG, vQ, vR, f5, oH, oI, oJ, oK int32
	var oL, oM, f6, oN, oO, oP, dr, oQ, oR, oS, ds, oT, oU, oV, dt, oW int32
	var oX, oY, du, oZ, o0, o1, o2, o3, o4, o5, x, y, z, o6, dv, o7 int32
	var o8, o9, pa, pb, pc, dw, bW, pd, dx, pe, vS, vT, pf, pg, f, g int32
	var h, ph, f7, f8, f9, pi, ga, gb, pj, bX, bY, bZ, pk, aC, aD, aE int32
	var aF, aG, i, j, k, pl, l, n, o, p, q, r, s, t, dy, dz int32
	var dA, dB, dC, dD, dE, dF, pm, pn, dG, dH, po, bu, b0, T, b1, aH int32
	var aI, aJ, dI, pp, pq, dJ, pr, ps, dK, pt, pu, dL, pv, pw, px, py int32
	var dM, pz, pA, pB, pC, pD, pE, gc, vU, pF, b2, dN, dO, gd, ge int32
	var vV, vW float64
	var vX, vY, pG, pH int64
	_, _, _, _ = r5, sw, sz, sF
	a9 = 0
	pI = m.G0
	b = pI - 112
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a9
	pJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch pJ {
	case 0:
		goto cF
	case 1:
		goto cG
	default:
		gd = b
		ge = a9
	}
aX:
	m.G0 = gd + 112
	return ge
r:
	*(*int32)(unsafe.Add(a, uint32(b2)+56)) = -1
	Fn7977(m, b2)
	a = m.M
	gd = dN
	ge = dO
	goto aX
m:
	dI = *(*int32)(unsafe.Add(a, uint32(T)+100))
	if dI == 0 {
		goto E
	}
	pp = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < pp {
		goto E
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = pq
	if pq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
E:
	dJ = *(*int32)(unsafe.Add(a, uint32(T)+96))
	if dJ == 0 {
		goto F
	}
	pr = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < pr {
		goto F
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = ps
	if ps != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
F:
	dK = *(*int32)(unsafe.Add(a, uint32(T)+92))
	if dK == 0 {
		goto G
	}
	pt = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < pt {
		goto G
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = pu
	if pu != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
G:
	dL = *(*int32)(unsafe.Add(a, uint32(T)+88))
	if dL == 0 {
		goto H
	}
	pv = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < pv {
		goto H
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = pw
	if pw != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
H:
	if aH == 0 {
		goto I
	}
	px = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < px {
		goto I
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = py
	if py != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
I:
	dM = *(*int32)(unsafe.Add(a, uint32(T)+84))
	if dM == 0 {
		goto J
	}
	pz = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < pz {
		goto J
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = pA
	if pA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
J:
	if aJ == 0 {
		goto K
	}
	pB = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < pB {
		goto K
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = pC
	if pC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
K:
	if aI == 0 {
		goto L
	}
	pD = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < pD {
		goto L
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = pE
	if pE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
L:
	gc = 0
	vU = *(*int32)(unsafe.Add(a, uint32(b0)+88))
	if vU == gc {
		b2 = bu
		dN = T
		dO = gc
		goto r
	}
	pF = m.G1
	Fn8125(m)
	a = m.M
	Fn7966(m, pF+21137, b1, pF+1698)
	a = m.M
	b2 = bu
	dN = T
	dO = gc
	goto r
s:
	po = 0
	bu = l0
	b0 = l1
	T = b
	b1 = dG
	aH = dH
	aI = po
	aJ = po
	goto m
aY:
	pm = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < pm {
		bu = dy
		b0 = dz
		T = dA
		b1 = dB
		aH = dC
		aI = dE
		aJ = dF
		goto m
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = pn
	if pn != 0 {
		bu = dy
		b0 = dz
		T = dA
		b1 = dB
		aH = dC
		aI = dE
		aJ = dF
		goto m
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
	bu = dy
	b0 = dz
	T = dA
	b1 = dB
	aH = dC
	aI = dE
	aJ = dF
	goto m
c:
	if r == 0 {
		bu = l
		b0 = n
		T = o
		b1 = p
		aH = q
		aI = s
		aJ = t
		goto m
	}
	dy = l
	dz = n
	dA = o
	dB = p
	dC = q
	dD = r
	dE = s
	dF = t
	goto aY
a:
	pl = 0
	l = l0
	n = l1
	o = b
	p = i
	q = pl
	r = j
	s = k
	t = pl
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aG
	i = aE
	j = J
	k = gP
	goto a
n:
	pk = 0
	aC = pk
	aD = pk
	aE = bX
	aF = bY
	aG = bZ
	goto f
aZ:
	pj = 0
	bX = gO
	bY = pj
	bZ = pj
	goto n
M:
	bX = ga
	bY = 0
	bZ = gb
	goto n
N:
	pi = 0
	aC = f7
	aD = pi
	aE = f8
	aF = pi
	aG = f9
	goto f
a0:
	i = 773
	j = e
	k = 0
	goto a
a1:
	ph = 0
	l = l0
	n = l1
	o = b
	p = 788
	q = d
	r = e
	s = ph
	t = ph
	goto c
b:
	l = l0
	n = l1
	o = b
	p = f
	q = g
	r = e
	s = h
	t = 0
	goto c
a2:
	i = 827
	j = pf
	k = pg
	goto a
a3:
	iG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iG {
		goto a4
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iH
	if iH != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a4:
	if iF != 0 {
		goto k
	}
	rE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	iI = m.Env.PyObject_Size(m, rE)
	a = m.M
	if iI == -1 {
		i = es
		j = e
		k = eq
		goto a
	}
	if iI < 2 {
		goto k
	}
	et = 0
	eu = 780
	rF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bh = Fn8133(m, rF, 1, et)
	a = m.M
	if bh == et {
		i = eu
		j = e
		k = et
		goto a
	}
	cu = 0
	V = Fn8133(m, bh, cu, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	if V == cu {
		f = eu
		g = bh
		h = cu
		goto b
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < iJ {
		goto a5
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = iK
	if iK != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
a5:
	rG = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[427])))
	if V != iL {
		goto cH
	}
	cv = 1
O:
	iP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iP {
		goto a6
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iQ
	if iQ != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a6:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ev
	if cv == ev {
		goto k
	}
	rL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	iR = 0
	bi = Fn8133(m, rL, 1, iR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi
	aM = 781
	if bi == iR {
		i = aM
		j = e
		k = ev
		goto a
	}
	cw = 0
	ar = Fn8133(m, bi, 1, cw)
	a = m.M
	if ar == cw {
		i = aM
		j = e
		k = cw
		goto a
	}
	iS = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < iS {
		goto a7
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = iT
	if iT != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
a7:
	rM = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[428])))
	rN = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	iV = *(*int32)(unsafe.Add(a, uint32(rN)+72))
	if iV == 0 {
		goto cI
	}
	rO = m.T0[iV].(func(*base.Module, int32, int32) int32)(m, ar, iU)
	a = m.M
	ew = rO
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ew
	if ew == 0 {
		f = aM
		g = ar
		h = cw
		goto b
	}
	iW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iW {
		goto a8
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = iX
	if iX != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a8:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cx
	rQ = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[429])))
	as = Fn7955(m, rR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	if as == cx {
		i = aM
		j = e
		k = cx
		goto a
	}
	rS = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[430])))
	rT = *(*int32)(unsafe.Add(a, uint32(as)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(rT)+72))
	if iZ == 0 {
		goto cK
	}
	rU = m.T0[iZ].(func(*base.Module, int32, int32) int32)(m, as, iY)
	a = m.M
	W = rU
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	if W == 0 {
		i = aM
		j = e
		k = cx
		goto a
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < i0 {
		goto a9
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = i1
	if i1 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	rW = *(*int32)(unsafe.Add(a, uint32(W)+4))
	rX = m.G43
	if rW == rX {
		goto cM
	}
	ex = 0
	bK = W
	i6 = -2147483647
	i7 = b + 76
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ex
	rY = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = rZ
	bj = Fn7958(m, bK, i7, i6)
	a = m.M
	Fn7932(m, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	i8 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < i8 {
		goto ba
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = i9
	if i9 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ba:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cA
	if bj == cA {
		i = aM
		j = e
		k = cA
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	r0 = Fn8211(m, cB, bj)
	a = m.M
	if r0 == -1 {
		f = aM
		g = bj
		h = cA
		goto b
	}
	ja = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < ja {
		goto bb
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = jb
	if jb != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	jc = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < jc {
		goto bc
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = jd
	if jd != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bc:
	je = *(*int32)(unsafe.Add(a, uint32(c)+36))
	jf = *(*int32)(unsafe.Add(a, uint32(je)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+56))
	if jg == 0 {
		goto cO
	}
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+4))
	if jh != 0 {
		goto cP
	}
cO:
	r1 = *(*int32)(unsafe.Add(a, uint32(jf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r1
	r2 = m.G1
	r3 = m.G10
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	r5 = m.Env.PyErr_Format(m, r4, r2+67404, b+64)
	a = m.M
cQ:
	i = 783
	j = e
	k = 0
	goto a
P:
	iA = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < iA {
		goto bd
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = iB
	if iB != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bd:
	iC = m.G5
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < iD {
		b2 = l0
		dN = b
		dO = iC
		goto r
	}
	iE = m.G5
	*(*int32)(unsafe.Add(a, uint32(iE))) = iD + 1
	b2 = l0
	dN = b
	dO = iE
	goto r
Q:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ef
	if cl == 0 {
		goto R
	}
	hS = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < hS {
		goto R
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = hT
	if hT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
R:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	rc = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = rc
	if cm == 0 {
		goto S
	}
	hU = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < hU {
		goto S
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = hV
	if hV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
S:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cn
	hW = m.G1
	rd = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[432])))
	ei = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[433])))
	re = *(*int32)(unsafe.Add(a, uint32(ei)+12))
	bF = m.Env.X_PyDict_GetItem_KnownHash(m, rd, ei, re)
	a = m.M
	if bF == cn {
		goto cR
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hX {
		aj = bF
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = hX + 1
	aj = bF
be:
	ri = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	rj = m.G43
	if ri == rj {
		goto cS
	}
	h4 = 0
	bG = aj
	h5 = b + 76
	h6 = -2147483647
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h4
	rk = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = rl
	rm = Fn7958(m, bG, h5, h6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = rm
	cp = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cp == 0 {
		goto T
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < h7 {
		goto T
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = h8
	if h8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
T:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cq
	h9 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < h9 {
		goto bf
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = ia
	if ia != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bf:
	ek = 773
	bH = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bH == 0 {
		i = ek
		j = e
		k = cq
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bH
	rn = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = rn
	ro = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[434])))
	if aL == 0 {
		i = ek
		j = e
		k = cq
		goto a
	}
	ib = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ib {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = ib + 1
cU:
	rp = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[435])))
	el = m.Env.PyObject_Vectorcall(m, rq, b+76, int32(-2147483647), aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = el
	if bI == 0 {
		goto U
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ic {
		goto U
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = id
	if id != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ie = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ie {
		goto bg
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ig
	if ig != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ih = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ih {
		goto bh
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ii
	if ii != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bh:
	if el == 0 {
		i = ek
		j = e
		k = cq
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = el
	ij = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < ij {
		goto bi
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = ik
	if ik != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
bi:
	cr = 0
	rr = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bg = Fn8133(m, rr, cr, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bg
	il = 774
	if bg == cr {
		i = il
		j = e
		k = cr
		goto a
	}
	en = 0
	im = Fn8133(m, bg, 1, en)
	a = m.M
	if im == en {
		i = il
		j = e
		k = en
		goto a
	}
	in = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < in {
		goto bj
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = io
	if io != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bj:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = im
	ip = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ip
	if cs == ip {
		goto V
	}
	iq = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < iq {
		goto V
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ir
	if ir != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
V:
	rs = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[436])))
	eo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	rt = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	it = *(*int32)(unsafe.Add(a, uint32(rt)+72))
	if it == 0 {
		goto cV
	}
	ru = m.T0[it].(func(*base.Module, int32, int32) int32)(m, eo, is)
	a = m.M
	ep = ru
cW:
	eq = 0
	if ep != 0 {
		goto cX
	}
	i = 775
	j = e
	k = eq
	goto a
t:
	ee = 0
	switch ch + 1 {
	case 0:
		l = l0
		n = l1
		o = b
		p = 772
		q = ee
		r = bf
		s = ee
		t = ee
		goto c
	case 1:
		bJ = bf
		goto P
	default:
		ef = ci
		e = bf
		eg = cj
		eh = ck
		goto Q
	}
bk:
	q5 = m.Env.PyDict_Size(m, be)
	a = m.M
	if bE == q5 {
		goto cY
	}
	q6 = m.G1
	q7 = m.G6
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	m.Env.PyErr_SetString(m, q8, q6+42035)
	a = m.M
	ch = -1
	ci = 0
	bf = be
	cj = bE
	ck = cg
	goto t
o:
	hN = 0
	dy = l0
	dz = l1
	dA = b
	dB = bB
	dC = bC
	dD = bD
	dE = hN
	dF = hN
	goto aY
h:
	if dW != 0 {
		goto cZ
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	p2 = m.G20
	gA = *(*int32)(unsafe.Add(a, uint32(J)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if p1 != p2 {
		goto c0
	}
	if gA <= b6 {
		goto bl
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(p3+b6<<2)))
	gB = *(*int32)(unsafe.Add(a, uint32(dX)))
	if gB < 1073741824 {
		dZ = dX
		gD = gB
		goto bm
	}
	d0 = dX
bn:
	p4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p4 + 1
	gJ = d0
c1:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gJ
	if b8 == 0 {
		goto W
	}
	gK = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < gK {
		goto W
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = gL
	if gL != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
W:
	p9 = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[437])))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	qa = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(qa)+72))
	if gN == 0 {
		goto c2
	}
	qb = m.T0[gN].(func(*base.Module, int32, int32) int32)(m, d2, gM)
	a = m.M
	K = qb
c3:
	gO = 764
	gP = 0
	if K == gP {
		goto aZ
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gQ {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = gQ + 1
c4:
	gR = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = qd
	qe = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	U = m.Env.PyObject_VectorcallMethod(m, qe, b+72, int32(-2147483646), int32(0))
	a = m.M
	gS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gS {
		goto X
	}
	d3 = gS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d3
	if d3 != 0 {
		gU = d3
		goto c5
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	gT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gT {
		goto X
	}
	gU = gT
c5:
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gV
	if gV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
X:
	if U == 0 {
		goto aZ
	}
	qf = m.G31
	if U == qf {
		goto bo
	}
	qg = m.G30
	if U == qg {
		goto bo
	}
	qh = m.G5
	if U != qh {
		goto c6
	}
bo:
	qi = m.G31
	gY = base.B2i32(U == qi)
c7:
	gZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gZ {
		goto bp
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = g0
	if g0 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bp:
	if gY == 0 {
		goto h
	}
	b9 = 766
	bb = 0
	qj = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ap = Fn8133(m, qj, bb, bb)
	a = m.M
	if ap == bb {
		ga = b9
		gb = bb
		goto M
	}
	qk = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[437])))
	ql = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(ql)+72))
	if g2 == 0 {
		goto c8
	}
	qm = m.T0[g2].(func(*base.Module, int32, int32) int32)(m, ap, g1)
	a = m.M
	A = qm
c9:
	if A != 0 {
		goto da
	}
	g3 = ap
	g4 = b9
	g5 = bb
db:
	g6 = 0
	aC = g6
	aD = g3
	aE = g4
	aF = g6
	aG = g5
	goto f
cG:
	u = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dQ
	aK = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	if l2 == dQ {
		pf = u
		pg = dQ
		goto a2
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	gm = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if gm != 0 {
		be = u
		bE = b4
		cg = gm
		goto bk
	}
	gn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	pR = m.G21
	if gn != pR {
		goto dc
	}
	pS = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if pS <= aK {
		bJ = u
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK + 1
	dR = *(*int32)(unsafe.Add(a, uint32(u+aK<<2+16)))
	gp = *(*int32)(unsafe.Add(a, uint32(dR)))
	if gp < 1073741824 {
		dT = dR
		gr = gp
		goto bq
	}
	E = dR
Y:
	pX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(pX)+87)))
	if pY&4 == 0 {
		goto dd
	}
	gu = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if gu != 2 {
		goto de
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	gv = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gv {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = gv + 1
df:
	dU = *(*int32)(unsafe.Add(a, uint32(E)+20))
	gw = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < gw {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = gw + 1
dg:
	gx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gx {
		goto br
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gy
	if gy != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b5
	ef = b5
	e = u
	eg = b4
	eh = 0
	goto Q
cF:
	pK = m.G5
	if l2 == pK {
		goto dh
	}
	gf = 755
	dP = 0
	if l2 == dP {
		dG = gf
		dH = dP
		goto s
	}
	pL = m.G1
	pM = m.G10
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	m.Env.PyErr_SetString(m, pN, pL+30419)
	a = m.M
	dG = gf
	dH = dP
	goto s
dh:
	gg = 0
	gh = m.Env.PyDict_New(m)
	a = m.M
	if gh == 0 {
		dG = 762
		dH = gg
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gh
	bv = *(*int32)(unsafe.Add(a, uint32(c)+44))
	gi = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	pO = m.G20
	if gi == pO {
		goto di
	}
	pP = m.G21
	if gi != pP {
		goto dj
	}
di:
	gj = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gj {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = gj + 1
dk:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gk
	J = bv
	dW = gk
	goto h
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = -1
	b3 = m.Env.PyObject_GetIter(m, bv)
	a = m.M
	if b3 == 0 {
		dG = 763
		dH = gg
		goto s
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(pQ)+112))
	if gl != 0 {
		J = b3
		dW = gl
		goto h
	}
	bB = 763
	bC = 0
	bD = b3
	goto o
dl:
	gs = m.Env.PyIter_Next(m, u)
	a = m.M
	if gs != 0 {
		E = gs
		goto Y
	}
	gt = 0
	pW = Fn8220(m)
	a = m.M
	ch = pW
	ci = gt
	bf = u
	cj = b4
	ck = gt
	goto t
bq:
	*(*int32)(unsafe.Add(a, uint32(dT))) = gr + 1
	E = dT
	goto Y
dc:
	pT = m.G20
	if gn != pT {
		goto dl
	}
	pU = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if pU <= aK {
		bJ = u
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK + 1
	pV = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(pV+aK<<2)))
	gq = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741824 <= gq {
		E = dS
		goto Y
	}
	dT = dS
	gr = gq
	goto bq
dd:
	pZ = Fn8222(m, E, b+100, b+92)
	a = m.M
	if pZ == 0 {
		goto dm
	}
	bB = 772
	bC = 0
	bD = u
	goto o
de:
	dV = 0
	gz = 772
	if gu < dV {
		bB = gz
		bC = dV
		bD = u
		goto o
	}
	Fn8221(m, E)
	a = m.M
	bB = gz
	bC = dV
	bD = u
	goto o
dm:
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ef = p0
	e = u
	eg = b4
	eh = 0
	goto Q
Z:
	gG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gG {
		goto bs
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gH
	if gH != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	p8 = m.Env.PyDict_Size(m, b7)
	a = m.M
	gI = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gI {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = gI + 1
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	be = b7
	bE = p8
	cg = 1
	goto bk
bl:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d1
	goto Z
cZ:
	gE = m.T0[dW].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if gE != 0 {
		gJ = gE
		goto c1
	}
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	gF = m.Env.PyErr_Occurred(m)
	a = m.M
	if gF == ba {
		goto Z
	}
	p5 = m.G22
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	p7 = Fn7990(m, gF, p6)
	a = m.M
	if p7 != 0 {
		goto do
	}
	bB = 763
	bC = ba
	bD = J
	goto o
bm:
	*(*int32)(unsafe.Add(a, uint32(dZ))) = gD + 1
	d0 = dZ
	goto bn
c0:
	if gA <= b6 {
		goto bl
	}
	dY = *(*int32)(unsafe.Add(a, uint32(J+16+b6<<2)))
	gC = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < gC {
		d0 = dY
		goto bn
	}
	dZ = dY
	gD = gC
	goto bm
do:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
c2:
	qc = m.Env.PyObject_GetAttr(m, d2, gM)
	a = m.M
	K = qc
	goto c3
da:
	g7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < g7 {
		goto bt
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = g8
	if g8 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bt:
	qo = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[440])))
	qp = m.G5
	if bw != qp {
		goto dp
	}
	qq = m.G5
	if A != qq {
		goto u
	}
	bx = 0
v:
	hc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hc {
		goto bu
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hd
	if hd != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bu:
	if bx != 0 {
		goto h
	}
	d6 = 768
	bc = 0
	qA = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aq = Fn8133(m, qA, bc, bc)
	a = m.M
	if aq == bc {
		ga = d6
		gb = bc
		goto M
	}
	qB = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[441])))
	qC = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(qC)+72))
	if hf == 0 {
		goto dq
	}
	qD = m.T0[hf].(func(*base.Module, int32, int32) int32)(m, aq, he)
	a = m.M
	L = qD
dr:
	if L == 0 {
		bX = d6
		bY = aq
		bZ = bc
		goto n
	}
	hg = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hg {
		goto bv
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hh
	if hh != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bv:
	hi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hi {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = hi + 1
ds:
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hj
	qF = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	hk = m.Env.PyObject_VectorcallMethod(m, qG, b+72, int32(-2147483647), hj)
	a = m.M
	hl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hl {
		goto aa
	}
	d7 = hl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d7
	if d7 != 0 {
		hn = d7
		goto dt
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	hm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hm {
		goto aa
	}
	hn = hm
dt:
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ho
	if ho != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aa:
	ca = 0
	if hk == ca {
		aC = ca
		aD = ca
		aE = d6
		aF = ca
		aG = bc
		goto f
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = hk
	if cb == 0 {
		goto ab
	}
	hp = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < hp {
		goto ab
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = hq
	if hq != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
ab:
	by = 0
	qH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	qI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hr = m.Env.PyDict_Contains(m, qH, qI)
	a = m.M
	if by <= hr {
		goto du
	}
	bX = 769
	bY = by
	bZ = 0
	goto n
c6:
	gW = 0
	gX = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	if gX < gW {
		g3 = U
		g4 = gO
		g5 = gW
		goto db
	}
	gY = gX
	goto c7
c8:
	qn = m.Env.PyObject_GetAttr(m, ap, g1)
	a = m.M
	A = qn
	goto c9
dv:
	qz = m.Env.PyUnicode_Equal(m, A, bw)
	a = m.M
	bx = base.B2i32(qz == 0)
	goto v
u:
	ai = m.Env.PyObject_RichCompare(m, A, bw, int32(3))
	a = m.M
	if ai == 0 {
		f7 = A
		f8 = b9
		f9 = bb
		goto N
	}
	qu = m.G31
	if ai == qu {
		goto bw
	}
	qv = m.G30
	if ai == qv {
		goto bw
	}
	qw = m.G5
	if ai != qw {
		goto dw
	}
bw:
	qx = m.G31
	d5 = base.B2i32(ai == qx)
dx:
	g9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < g9 {
		goto bx
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ha
	if ha != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bx:
	hb = 0
	if d5 < hb {
		f7 = A
		f8 = b9
		f9 = hb
		goto N
	}
	bx = d5
	goto v
dp:
	d4 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	qr = m.G35
	if d4 == qr {
		goto u
	}
	qs = m.G36
	if d4 != qs {
		goto dy
	}
	if A != bw {
		goto u
	}
	bx = 0
	goto v
dy:
	qt = m.G17
	if d4 != qt {
		goto u
	}
	if A != bw {
		goto dv
	}
	bx = 0
	goto v
dw:
	qy = m.Env.PyObject_IsTrue(m, ai)
	a = m.M
	d5 = qy
	goto dx
dq:
	qE = m.Env.PyObject_GetAttr(m, aq, he)
	a = m.M
	L = qE
	goto dr
du:
	if hr != 0 {
		goto ac
	}
	hs = 770
	d8 = 0
	bd = m.Env.PyList_New(m, d8)
	a = m.M
	if bd == d8 {
		ga = hs
		gb = d8
		goto M
	}
	ht = 0
	qJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	qK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	qL = m.Env.PyDict_SetItem(m, qJ, qK, bd)
	a = m.M
	if qL < ht {
		f7 = bd
		f8 = hs
		f9 = ht
		goto N
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hu {
		goto ac
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hv
	if hv != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ac:
	qM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	qN = m.Env.PyDict_GetItemRef(m, qM, cc, b+72)
	a = m.M
	if qN != 0 {
		goto p
	}
	qO = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(qO)+87)))
	if qP&4 == 0 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cc
	bz = m.Env.PyTuple_Pack(m, int32(1), b)
	a = m.M
	if bz == 0 {
		goto p
	}
	qQ = m.G54
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	m.Env.PyErr_SetObject(m, qR, bz)
	a = m.M
	hw = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hw {
		goto p
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hx
	if hx != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
p:
	bA = 771
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v != 0 {
		goto dA
	}
	bX = bA
	bY = by
	bZ = 0
	goto n
dz:
	qS = m.G54
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	m.Env.PyErr_SetObject(m, qT, cc)
	a = m.M
	goto p
dA:
	qU = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[443])))
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	qV = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(qV)+72))
	if hz == 0 {
		goto dB
	}
	qW = m.T0[hz].(func(*base.Module, int32, int32) int32)(m, d9, hy)
	a = m.M
	cd = qW
dC:
	if cd != 0 {
		goto dD
	}
	hA = 0
	aC = v
	aD = hA
	aE = bA
	aF = by
	aG = hA
	goto f
dB:
	qX = m.Env.PyObject_GetAttr(m, d9, hy)
	a = m.M
	cd = qX
	goto dC
dD:
	B = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if B == 0 {
		aC = v
		aD = 0
		aE = bA
		aF = by
		aG = cd
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = cd
	ea = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hB = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < hB {
		hC = ea
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = hB + 1
	qY = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hC = qY
dE:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = hC
	qZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	q0 = m.G20
	if qZ != q0 {
		goto dF
	}
	hD = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if hD <= ce {
		goto by
	}
	if ce <= hD>>1 {
		goto by
	}
	hE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hE {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = hE + 1
dG:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ce + 1
	q1 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(q1+ce<<2))) = B
w:
	hJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hJ {
		goto bz
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hK
	if hK != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bz:
	hL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hL {
		goto h
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hM
	if hM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto h
dF:
	q3 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	hG = 0
	cf = m.Env.PyObject_VectorcallMethod(m, q4, b+72, int32(-2147483646), hG)
	a = m.M
	if cf != 0 {
		goto dH
	}
	aC = v
	aD = B
	aE = bA
	aF = 0
	aG = hG
	goto f
by:
	hF = 0
	q2 = m.Env.PyList_Append(m, v, B)
	a = m.M
	if hF <= q2 {
		goto w
	}
	aC = v
	aD = B
	aE = bA
	aF = 0
	aG = hF
	goto f
dH:
	hH = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < hH {
		goto w
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = hI
	if hI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	goto w
cY:
	q9 = m.Env.PyDict_Next(m, be, b+104, b+72, b+108)
	a = m.M
	if q9 == 0 {
		hO = 0
		ch = hO
		ci = hO
		bf = be
		cj = bE
		ck = cg
		goto t
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	hP = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < hP {
		ec = eb
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = hP + 1
	ra = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ec = ra
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hQ = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < hQ {
		hR = ed
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = hQ + 1
	rb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hR = rb
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hR
	ch = 1
	ci = ec
	bf = be
	cj = bE
	ck = cg
	goto t
cR:
	hY = m.Env.PyErr_Occurred(m)
	a = m.M
	if hY == 0 {
		goto dK
	}
	rf = m.G11
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	rh = m.Env.PyErr_GivenExceptionMatches(m, hY, rg)
	a = m.M
	if rh == 0 {
		goto a0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dK:
	hZ = Fn7969(m, ei)
	a = m.M
	if hZ == 0 {
		goto a0
	}
	aj = hZ
	goto be
cS:
	co = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = co
	ej = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	h0 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < h0 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = h0 + 1
dL:
	h1 = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < h1 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = h1 + 1
dM:
	h2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < h2 {
		goto bA
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = h3
	if h3 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bA:
	h4 = co
	bG = ej
	h5 = b + 72
	h6 = 2
	goto cT
cV:
	rv = m.Env.PyObject_GetAttr(m, eo, is)
	a = m.M
	ep = rv
	goto cW
cX:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ep
	if ct == 0 {
		goto ad
	}
	iu = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < iu {
		goto ad
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = iv
	if iv != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
ad:
	rw = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[445])))
	er = *(*int32)(unsafe.Add(a, uint32(c)+16))
	rx = *(*int32)(unsafe.Add(a, uint32(er)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(rx)+72))
	if ix == 0 {
		goto dN
	}
	ry = m.T0[ix].(func(*base.Module, int32, int32) int32)(m, er, iw)
	a = m.M
	N = ry
dO:
	es = 779
	if N == 0 {
		i = es
		j = e
		k = eq
		goto a
	}
	rA = m.G31
	if N == rA {
		goto bB
	}
	rB = m.G30
	if N == rB {
		goto bB
	}
	rC = m.G5
	if N != rC {
		goto dP
	}
bB:
	rD = m.G31
	iF = base.B2i32(N == rD)
	goto a3
dN:
	rz = m.Env.PyObject_GetAttr(m, er, iw)
	a = m.M
	N = rz
	goto dO
dP:
	iy = 0
	iz = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if iy <= iz {
		iF = iz
		goto a3
	}
	l = l0
	n = l1
	o = b
	p = es
	q = N
	r = e
	s = 0
	t = iy
	goto c
k:
	cC = 0
	jl = m.Env.PyList_New(m, cC)
	a = m.M
	if jl != 0 {
		goto dQ
	}
	i = 786
	j = e
	k = cC
	goto a
cH:
	iM = *(*int32)(unsafe.Add(a, uint32(V)+4))
	rH = m.G36
	if iM == rH {
		rI = *(*int32)(unsafe.Add(a, uint32(V)+8))
		cv = rI & 1
		goto O
	}
	rJ = m.G35
	if iM == rJ {
		vV = *(*float64)(unsafe.Add(a, uint32(V)+8))
		cv = base.F64_eq(vV, float64(0))
		goto O
	}
	iN = 0
	rK = m.Env.PyObject_RichCompare(m, V, iL, int32(2))
	a = m.M
	iO = Fn8148(m, rK)
	a = m.M
	if iO < iN {
		i = eu
		j = e
		k = iN
		goto a
	}
	cv = iO
	goto O
cI:
	rP = m.Env.PyObject_GetAttr(m, ar, iU)
	a = m.M
	ew = rP
	goto cJ
cK:
	rV = m.Env.PyObject_GetAttr(m, as, iY)
	a = m.M
	W = rV
	goto cL
cM:
	cy = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(W)+8))
	i2 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < i2 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = i2 + 1
dR:
	i3 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < i3 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = i3 + 1
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cz
	i4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < i4 {
		goto bC
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = i5
	if i5 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bC:
	ex = cy
	bK = cz
	i6 = 2
	i7 = b + 72
	goto cN
dT:
	ey = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < jj {
		goto k
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = jk
	if jk != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
	goto k
cP:
	r6 = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[446])))
	ji = m.T0[jh].(func(*base.Module, int32, int32) int32)(m, je, r7)
	a = m.M
	if ji != 0 {
		goto dT
	}
	goto cQ
dQ:
	cD = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = jl
	if cD == 0 {
		goto ae
	}
	jm = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < jm {
		goto ae
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = jn
	if jn != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
ae:
	r8 = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[427])))
	jo = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < jo {
		jp = ez
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = jo + 1
	r9 = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[427])))
	jp = sa
dU:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = jp
	if cE == 0 {
		goto af
	}
	jq = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < jq {
		goto af
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = jr
	if jr != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
af:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	js = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	sb = m.G20
	if js == sb {
		goto dV
	}
	sc = m.G21
	if js != sc {
		goto dW
	}
dV:
	jt = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < jt {
		ju = 0
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = jt + 1
	ju = 0
dX:
	d = bL
	jx = ju
	eA = 0
dY:
	cG = b + 76
	ak = jx
ag:
	if eA != 0 {
		goto dZ
	}
	se = *(*int32)(unsafe.Add(a, uint32(d)+4))
	sf = m.G20
	jy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if se != sf {
		goto d0
	}
	if jy <= ak {
		goto x
	}
	sg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(sg+ak<<2)))
	jz = *(*int32)(unsafe.Add(a, uint32(eB)))
	if jz < 1073741824 {
		jB = jz
		eD = eB
		goto bD
	}
	cH = eB
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cH
	F = cH
	cL = ak + 1
d1:
	jP = *(*int32)(unsafe.Add(a, uint32(F)+4))
	sq = m.G21
	if jP == sq {
		goto d2
	}
	sr = m.G20
	if jP != sr {
		goto d3
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if jQ != 2 {
		bM = jQ
		goto bF
	}
	jR = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(jR)))
	jS = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < jS {
		jT = jR
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = jS + 1
	ss = *(*int32)(unsafe.Add(a, uint32(F)+12))
	jT = ss
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(jT)+4))
	jU = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < jU {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = jU + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eI
bG:
	j1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < j1 {
		goto bH
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = j2
	if j2 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	sA = *(*int32)(unsafe.Add(a, uint32(b)+96))
	kf = sA
d6:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = kf
	if cO == 0 {
		goto ah
	}
	kg = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < kg {
		goto ah
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = kh
	if kh != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
ah:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	sI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = sI
	ki = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ki
	if cP == ki {
		goto ai
	}
	kj = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < kj {
		goto ai
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = kk
	if kk != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	sJ = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aN != sJ {
		goto d7
	}
	sK = m.G5
	if at == sK {
		goto i
	}
d8:
	sS = m.Env.PyObject_RichCompare(m, at, aN, int32(3))
	a = m.M
	sT = Fn8148(m, sS)
	a = m.M
	eW = sT
d9:
	kt = 0
	if kt <= eW {
		ku = eW
		goto bI
	}
	l = l0
	n = l1
	o = b
	p = 789
	q = d
	r = e
	s = kt
	t = 0
	goto c
dW:
	jv = 788
	cF = m.Env.PyObject_GetIter(m, bL)
	a = m.M
	if cF == 0 {
		i = jv
		j = e
		k = cC
		goto a
	}
	sd = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(sd)+112))
	if jw == 0 {
		f = jv
		g = cF
		h = cC
		goto b
	}
	d = cF
	jx = -1
	eA = jw
	goto dY
bJ:
	l = l0
	n = l1
	o = b
	p = 825
	q = d
	r = e
	s = fi
	t = 0
	goto c
x:
	jD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jD {
		goto bK
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jE
	if jE != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bK:
	jF = 0
	sk = m.G1
	sl = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[447])))
	sm = *(*int32)(unsafe.Add(a, uint32(c)+56))
	jG = m.Env.PyUnicode_Join(m, sl, sm)
	a = m.M
	if jG != 0 {
		goto ea
	}
	i = 826
	j = e
	k = jF
	goto a
dZ:
	eE = m.T0[eA].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eE
	if eE != 0 {
		F = eE
		cL = ak
		goto d1
	}
	jC = m.Env.PyErr_Occurred(m)
	a = m.M
	if jC == 0 {
		goto x
	}
	sh = m.G22
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	sj = Fn7990(m, jC, si)
	a = m.M
	if sj == 0 {
		goto a1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
bD:
	*(*int32)(unsafe.Add(a, uint32(eD))) = jB + 1
	cH = eD
	goto bE
d0:
	if jy <= ak {
		goto x
	}
	eC = *(*int32)(unsafe.Add(a, uint32(d+16+ak<<2)))
	jA = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < jA {
		cH = eC
		goto bE
	}
	jB = jA
	eD = eC
	goto bD
ea:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = jG
	if cI == 0 {
		goto aj
	}
	jH = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < jH {
		goto aj
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = jI
	if jI != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
aj:
	cJ = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if cJ == 0 {
		pf = e
		pg = jF
		goto a2
	}
	eF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	jJ = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < jJ {
		jK = eF
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = jJ + 1
	sn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	jK = sn
eb:
	*(*int32)(unsafe.Add(a, uint32(cJ)+16)) = jK
	eG = *(*int32)(unsafe.Add(a, uint32(c)+52))
	jL = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < jL {
		jM = eG
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = jL + 1
	so = *(*int32)(unsafe.Add(a, uint32(c)+52))
	jM = so
ec:
	*(*int32)(unsafe.Add(a, uint32(cJ)+20)) = jM
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = eh
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eg
	sp = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = sp
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cK == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	jN = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < jN {
		goto ak
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = jO
	if jO != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	gd = b
	ge = cJ
	goto aX
d3:
	G = m.Env.PyObject_GetIter(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	cM = 788
	if G != 0 {
		goto ed
	}
	j3 = 0
	l = l0
	n = l1
	o = b
	p = cM
	q = d
	r = e
	s = j3
	t = j3
	goto c
ee:
	eK = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eK
	jZ = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < jZ {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = jZ + 1
ef:
	eL = *(*int32)(unsafe.Add(a, uint32(F)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eL
	j0 = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < j0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = j0 + 1
	goto bG
bF:
	if bM < 3 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	st = m.G1
	su = m.G25
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	sw = m.Env.PyErr_Format(m, sv, st+98363, b+16)
	a = m.M
	goto a1
d2:
	jV = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if jV == 2 {
		goto ee
	}
	bM = jV
	goto bF
eg:
	eJ = 0
	jW = 788
	if bM < eJ {
		f = jW
		g = d
		h = eJ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bM
	jX = m.G1
	if bM == 1 {
		goto eh
	}
	jY = 24710
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jX + jY
	sx = m.G25
	sy = *(*int32)(unsafe.Add(a, uint32(sx)))
	sz = m.Env.PyErr_Format(m, sy, jX+49421, b+32)
	a = m.M
	l = l0
	n = l1
	o = b
	p = jW
	q = d
	r = e
	s = eJ
	t = 0
	goto c
eh:
	jY = 98896
	goto ei
ed:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	j4 = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < j4 {
		goto bL
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = j5
	if j5 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
bL:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eN
	sB = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(sB)+112))
	cN = m.T0[eO].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cN
	if cN == eN {
		j7 = eN
		goto ej
	}
	j6 = m.T0[eO].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j6
	if j6 != 0 {
		goto ek
	}
	j7 = 1
ej:
	j8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < j8 {
		goto bM
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = j9
	if j9 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bM:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eP
	sC = Fn8220(m)
	a = m.M
	if sC != 0 {
		f = cM
		g = d
		h = eP
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j7
	ka = m.G1
	if cN != 0 {
		goto el
	}
	kb = 24710
em:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ka + kb
	sD = m.G25
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	sF = m.Env.PyErr_Format(m, sE, ka+49421, b+48)
	a = m.M
	f = cM
	g = d
	h = eP
	goto b
ek:
	kc = 0
	sG = m.T0[eO].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	sH = Fn8223(m, sG, 2)
	a = m.M
	if sH < kc {
		f = cM
		g = d
		h = kc
		goto b
	}
	kd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < kd {
		goto bN
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ke
	if ke != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	kf = cN
	goto d6
el:
	kb = 98896
	goto em
i:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+20))
	lt = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	tL = m.G36
	tM = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[448])))
	if lt != tL {
		goto en
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if fe&1 == 0 {
		goto eo
	}
	lu = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < lu {
		ff = bo
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = lu + 1
	ff = bo
bO:
	fg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ff
	lA = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < lA {
		goto bP
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = lB
	if lB != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
bP:
	tW = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[449])))
	fh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	tX = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	lD = *(*int32)(unsafe.Add(a, uint32(tX)+72))
	if lD == 0 {
		goto ep
	}
	tY = m.T0[lD].(func(*base.Module, int32, int32) int32)(m, fh, lC)
	a = m.M
	c1 = tY
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c1
	fi = 0
	if c1 != 0 {
		goto er
	}
	l = l0
	n = l1
	o = b
	p = 801
	q = d
	r = e
	s = fi
	t = 0
	goto c
al:
	sU = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[445])))
	eX = *(*int32)(unsafe.Add(a, uint32(c)+28))
	sV = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	kw = *(*int32)(unsafe.Add(a, uint32(sV)+72))
	if kw == 0 {
		goto es
	}
	sW = m.T0[kw].(func(*base.Module, int32, int32) int32)(m, eX, kv)
	a = m.M
	O = sW
et:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	au = 0
	kx = 793
	if O == au {
		f = kx
		g = d
		h = au
		goto b
	}
	sY = m.G31
	if O == sY {
		goto bQ
	}
	sZ = m.G30
	if O == sZ {
		goto bQ
	}
	s0 = m.G5
	if O != s0 {
		goto eu
	}
bQ:
	s1 = m.G31
	kA = base.B2i32(O == s1)
ev:
	kB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < kB {
		goto bR
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = kC
	if kC != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	s2 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[428])))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	s3 = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(s3)+72))
	if kA != 0 {
		goto ew
	}
	if cS == 0 {
		goto ex
	}
	s4 = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, bO, cR)
	a = m.M
	eY = s4
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eY
	aO = 794
	if eY == 0 {
		f = aO
		g = d
		h = au
		goto b
	}
	kD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = kD
	kE = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[432])))
	eZ = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[429])))
	s7 = *(*int32)(unsafe.Add(a, uint32(eZ)+12))
	bP = m.Env.X_PyDict_GetItem_KnownHash(m, s6, eZ, s7)
	a = m.M
	if bP == kD {
		goto ez
	}
	kF = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < kF {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = kF + 1
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bP
	aP = bP
eB:
	tb = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[430])))
	tc = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	kI = *(*int32)(unsafe.Add(a, uint32(tc)+72))
	if kI == 0 {
		goto eC
	}
	td = m.T0[kI].(func(*base.Module, int32, int32) int32)(m, aP, kH)
	a = m.M
	X = td
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	if X == 0 {
		f = aO
		g = d
		h = au
		goto b
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < kJ {
		goto bS
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = kK
	if kK != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bS:
	kL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kL
	tf = *(*int32)(unsafe.Add(a, uint32(X)+4))
	tg = m.G43
	if tf == tg {
		goto eE
	}
	av = kL
	cT = -2147483647
	aQ = X
	cU = cG
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	th = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ti
	Y = Fn7958(m, aQ, cU, cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	if av == 0 {
		goto an
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < kQ {
		goto an
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = kR
	if kR != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	kS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < kS {
		goto bT
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = kT
	if kT != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bT:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e4
	if Y == e4 {
		f = aO
		g = d
		h = e4
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+92))
	tj = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	tk = m.G20
	if tj != tk {
		goto eF
	}
	kU = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if kU <= cV {
		goto bU
	}
	if cV <= kU>>1 {
		goto bU
	}
	kV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < kV {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = kV + 1
eG:
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = cV + 1
	tl = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(tl+cV<<2))) = Y
y:
	kZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kZ {
		goto bV
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = k0
	if k0 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	k1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < k1 {
		goto bW
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = k2
	if k2 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ak = cL
	goto ag
bI:
	if ku == 0 {
		goto i
	}
	goto al
d7:
	if at == aN {
		goto i
	}
	kl = *(*int32)(unsafe.Add(a, uint32(at)+4))
	sL = m.G35
	if kl == sL {
		sM = Fn8224(m, at, aN)
		a = m.M
		eW = sM
		goto d9
	}
	sN = m.G36
	if kl != sN {
		goto d8
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(at)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if cQ != eQ {
		goto eH
	}
	bN = int32(uint32(cQ) >> 3)
eI:
	if bN == 0 {
		goto i
	}
	if bN == 1 {
		goto eJ
	}
	kq = bN << 2
	kr = 8
	eR = at + kq + kr
	eS = bN
	eT = aN + kq + kr
eK:
	sO = *(*int32)(unsafe.Add(a, uint32(eR)))
	sP = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = sO - sP
	if uint32(eS) < 2 {
		eV = eU
		goto bX
	}
	ks = -4
	if eU == 0 {
		eR = eR + ks
		eS = eS + -1
		eT = eT + ks
		goto eK
	}
	eV = eU
bX:
	ku = base.B2i32(eV != 0)
	goto bI
eH:
	km = 3
	kn = cQ & km
	if kn != eQ&km {
		goto al
	}
	ko = 3
	kp = int32(uint32(cQ) >> (uint(ko) % 32))
	if base.B2i32(kp-int32(uint32(eQ)>>(uint(ko)%32)) != 0)&base.B2i32(kn != 1) != 0 {
		goto al
	}
	bN = kp
	goto eI
eJ:
	sQ = *(*int32)(unsafe.Add(a, uint32(at)+12))
	sR = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	eV = sQ - sR
	goto bX
es:
	sX = m.Env.PyObject_GetAttr(m, eX, kv)
	a = m.M
	O = sX
	goto et
eu:
	ky = 0
	kz = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if ky <= kz {
		kA = kz
		goto ev
	}
	l = l0
	n = l1
	o = b
	p = kx
	q = d
	r = e
	s = 0
	t = ky
	goto c
ew:
	if cS == 0 {
		goto eL
	}
	tp = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, bO, cR)
	a = m.M
	aa = tp
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	aR = 798
	if aa == 0 {
		f = aR
		g = d
		h = au
		goto b
	}
	k3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k3
	k4 = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[432])))
	e6 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[429])))
	ts = *(*int32)(unsafe.Add(a, uint32(e6)+12))
	bQ = m.Env.X_PyDict_GetItem_KnownHash(m, tr, e6, ts)
	a = m.M
	if bQ == k3 {
		goto eN
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < k5 {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = k5 + 1
eO:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bQ
	aS = bQ
eP:
	tw = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[430])))
	tx = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	k8 = *(*int32)(unsafe.Add(a, uint32(tx)+72))
	if k8 == 0 {
		goto eQ
	}
	ty = m.T0[k8].(func(*base.Module, int32, int32) int32)(m, aS, k7)
	a = m.M
	ab = ty
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	if ab == 0 {
		f = aR
		g = d
		h = au
		goto b
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < k9 {
		goto bY
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = la
	if la != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bY:
	lb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lb
	tA = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	tB = m.G43
	if tA == tB {
		goto eS
	}
	aw = lb
	aT = ab
	cX = cG
	cY = -2147483647
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	tC = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = tD
	tE = Fn7958(m, aT, cX, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = tE
	if aw == 0 {
		goto ap
	}
	lg = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < lg {
		goto ap
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = lh
	if lh != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	li = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < li {
		goto bZ
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = lj
	if lj != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bZ:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fb
	al = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if al == fb {
		f = aR
		g = d
		h = fb
		goto b
	}
	tF = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	tG = m.G20
	if tF != tG {
		goto eT
	}
	lk = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if lk <= cZ {
		goto b0
	}
	if cZ <= lk>>1 {
		goto b0
	}
	ll = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ll {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ll + 1
eU:
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = cZ + 1
	tH = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(tH+cZ<<2))) = al
z:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+88))
	lp = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < lp {
		goto b1
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = lq
	if lq != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	lr = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < lr {
		goto i
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ls
	if ls != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto i
ex:
	s5 = m.Env.PyObject_GetAttr(m, bO, cR)
	a = m.M
	eY = s5
	goto ey
ez:
	kG = m.Env.PyErr_Occurred(m)
	a = m.M
	if kG == 0 {
		goto b2
	}
	s8 = m.G11
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	ta = m.Env.PyErr_GivenExceptionMatches(m, kG, s9)
	a = m.M
	if ta != 0 {
		goto eV
	}
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e0
	l = l0
	n = l1
	o = b
	p = aO
	q = d
	r = e
	s = e0
	t = e0
	goto c
b2:
	e1 = Fn7969(m, eZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e1
	if e1 == 0 {
		f = aO
		g = d
		h = au
		goto b
	}
	aP = e1
	goto eB
eV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b2
eC:
	te = m.Env.PyObject_GetAttr(m, aP, kH)
	a = m.M
	X = te
	goto eD
eE:
	bk = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(X)+8))
	kM = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < kM {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = kM + 1
eW:
	kN = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < kN {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = kN + 1
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bl
	e2 = 2
	e3 = b + 72
	kO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < kO {
		av = bk
		cT = e2
		aQ = bl
		cU = e3
		goto am
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = kP
	if kP != 0 {
		av = bk
		cT = e2
		aQ = bl
		cU = e3
		goto am
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	av = bk
	cT = e2
	aQ = bl
	cU = e3
	goto am
eF:
	tn = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	e5 = 0
	cW = m.Env.PyObject_VectorcallMethod(m, to, b+72, int32(-2147483646), e5)
	a = m.M
	if cW == e5 {
		f = aO
		g = d
		h = e5
		goto b
	}
	kX = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < kX {
		goto y
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = kY
	if kY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
	goto y
bU:
	kW = 0
	tm = m.Env.PyList_Append(m, Z, Y)
	a = m.M
	if tm < kW {
		f = aO
		g = d
		h = kW
		goto b
	}
	goto y
eL:
	tq = m.Env.PyObject_GetAttr(m, bO, cR)
	a = m.M
	aa = tq
	goto eM
eN:
	k6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k6 == 0 {
		goto b3
	}
	tt = m.G11
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	tv = m.Env.PyErr_GivenExceptionMatches(m, k6, tu)
	a = m.M
	if tv != 0 {
		goto eY
	}
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e7
	l = l0
	n = l1
	o = b
	p = aR
	q = d
	r = e
	s = e7
	t = e7
	goto c
b3:
	e8 = Fn7969(m, e6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e8
	if e8 == 0 {
		f = aR
		g = d
		h = au
		goto b
	}
	aS = e8
	goto eP
eY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b3
eQ:
	tz = m.Env.PyObject_GetAttr(m, aS, k7)
	a = m.M
	ab = tz
	goto eR
eS:
	bm = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	lc = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < lc {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = lc + 1
eZ:
	ld = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ld {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = ld + 1
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bn
	e9 = 2
	fa = b + 72
	le = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < le {
		aw = bm
		aT = bn
		cX = fa
		cY = e9
		goto ao
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = lf
	if lf != 0 {
		aw = bm
		aT = bn
		cX = fa
		cY = e9
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	aw = bm
	aT = bn
	cX = fa
	cY = e9
	goto ao
eT:
	tJ = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	fc = 0
	c0 = m.Env.PyObject_VectorcallMethod(m, tK, b+72, int32(-2147483646), fc)
	a = m.M
	if c0 == fc {
		f = aR
		g = d
		h = fc
		goto b
	}
	ln = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < ln {
		goto z
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = lo
	if lo != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
	goto z
b0:
	lm = 0
	tI = m.Env.PyList_Append(m, aa, al)
	a = m.M
	if tI < lm {
		f = aR
		g = d
		h = lm
		goto b
	}
	goto z
q:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aU
	if aU != 0 {
		ff = aU
		goto bO
	}
	lz = 0
	l = l0
	n = l1
	o = b
	p = 800
	q = d
	r = e
	s = lz
	t = lz
	goto c
e1:
	lx = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	if lv != 0 {
		goto e2
	}
	ly = lx
e3:
	tV = m.Env.PyLong_FromLong(m, ly+1)
	a = m.M
	aU = tV
	goto q
en:
	tS = m.G35
	if lt != tS {
		goto e4
	}
	vW = *(*float64)(unsafe.Add(a, uint32(ax)+8))
	tT = m.Env.PyFloat_FromDouble(m, base.F64_add(vW, float64(1)))
	a = m.M
	aU = tT
	goto q
eo:
	lv = fe & 2
	lw = int32(uint32(fe) >> 3)
	if lw == 1 {
		goto e1
	}
	if lw != 2 {
		goto e5
	}
	vX = int64(*(*uint32)(unsafe.Add(a, uint32(ax)+16)))
	vY = int64(*(*uint32)(unsafe.Add(a, uint32(ax)+12)))
	pG = vX<<30 | vY
	if lv != 0 {
		goto e6
	}
	pH = pG
e7:
	tN = m.Env.PyLong_FromLongLong(m, pH+1)
	a = m.M
	aU = tN
	goto q
e5:
	tO = m.G36
	tP = *(*int32)(unsafe.Add(a, uint32(tO)+48))
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)))
	tR = m.T0[tQ].(func(*base.Module, int32, int32) int32)(m, ax, bo)
	a = m.M
	aU = tR
	goto q
e6:
	pH = 0 - pG
	goto e7
e4:
	tU = m.Env.PyNumber_InPlaceAdd(m, ax, bo)
	a = m.M
	aU = tU
	goto q
e2:
	ly = 0 - lx
	goto e3
ep:
	tZ = m.Env.PyObject_GetAttr(m, fh, lC)
	a = m.M
	c1 = tZ
	goto eq
er:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c1
	if c2 == 0 {
		goto aq
	}
	lE = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < lE {
		goto aq
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = lF
	if lF != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
aq:
	t0 = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[445])))
	fj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	t1 = *(*int32)(unsafe.Add(a, uint32(fj)+4))
	lH = *(*int32)(unsafe.Add(a, uint32(t1)+72))
	if lH == 0 {
		goto e8
	}
	t2 = m.T0[lH].(func(*base.Module, int32, int32) int32)(m, fj, lG)
	a = m.M
	P = t2
e9:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	lI = 802
	if P == 0 {
		f = lI
		g = d
		h = fi
		goto b
	}
	t4 = m.G31
	if P == t4 {
		goto b4
	}
	t5 = m.G30
	if P == t5 {
		goto b4
	}
	t6 = m.G5
	if P != t6 {
		goto fa
	}
b4:
	t7 = m.G31
	lL = base.B2i32(P == t7)
fb:
	lM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < lM {
		goto b5
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = lN
	if lN != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
b5:
	lO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = lO
	if lL == lO {
		goto g
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	fk = t8
fc:
	aV = *(*int32)(unsafe.Add(a, uint32(fk)))
	if aV == 0 {
		goto fd
	}
	t9 = m.G5
	if aV != t9 {
		goto fe
	}
fd:
	lP = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	if lP != 0 {
		fk = lP
		goto fc
	}
	fl = 0
	aW = fl
	C = fl
	H = fl
ff:
	lS = m.G1
	ub = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[432])))
	fn = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[452])))
	uc = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	bR = m.Env.X_PyDict_GetItem_KnownHash(m, ub, fn, uc)
	a = m.M
	if bR == 0 {
		goto fg
	}
	lT = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < lT {
		Q = bR
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = lT + 1
	Q = bR
b6:
	ug = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[453])))
	uh = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	lX = *(*int32)(unsafe.Add(a, uint32(uh)+72))
	if lX == 0 {
		goto fh
	}
	ui = m.T0[lX].(func(*base.Module, int32, int32) int32)(m, Q, lW)
	a = m.M
	R = ui
fi:
	if R == 0 {
		goto fj
	}
	lY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < lY {
		goto b7
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = lZ
	if lZ != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	l3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < l3 {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = l3 + 1
fk:
	uk = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = uk
	ul = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	fo = m.Env.PyObject_VectorcallMethod(m, um, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fo
	l4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if l4 < 1073741824 {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
ar:
	if fo != 0 {
		goto fm
	}
	l8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l8
A:
	ol = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ol
	dn = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dn == ol {
		goto as
	}
	om = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < om {
		goto as
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = on
	if on != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
as:
	oo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = oo
	do = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if do == oo {
		goto at
	}
	op = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < op {
		goto at
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = oq
	if oq != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
at:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aA
	or = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	vv = m.G85
	dp = 804
	if or != 0 {
		goto fn
	}
	x = dp
	y = 0
	z = aA
d:
	o6 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dv = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = aW
	if dv == 0 {
		goto au
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < o7 {
		goto au
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = o8
	if o8 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
au:
	if C == 0 {
		goto av
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < o9 {
		goto av
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = pa
	if pa != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
av:
	if H == 0 {
		goto aw
	}
	pb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < pb {
		goto aw
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = pc
	if pc != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aw:
	l = l0
	n = l1
	o = b
	p = x
	q = d
	r = e
	s = y
	t = z
	goto c
e8:
	t3 = m.Env.PyObject_GetAttr(m, fj, lG)
	a = m.M
	P = t3
	goto e9
fa:
	lJ = 0
	lK = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if lJ <= lK {
		lL = lK
		goto fb
	}
	l = l0
	n = l1
	o = b
	p = lI
	q = d
	r = e
	s = 0
	t = lJ
	goto c
g:
	dw = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+56))
	pd = *(*int32)(unsafe.Add(a, uint32(bW)+16))
	dx = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	if pd <= dx {
		goto b8
	}
	if dx <= pd>>1 {
		goto b8
	}
	pe = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < pe {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = pe + 1
fo:
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = dx + 1
	vS = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	*(*int32)(unsafe.Add(a, uint32(vS+dx<<2))) = dw
	ak = cL
	goto ag
fe:
	lQ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < lQ {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = lQ + 1
fp:
	fm = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	lR = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < lR {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = lR + 1
fq:
	ua = m.Env.PyException_GetTraceback(m, aV)
	a = m.M
	aW = aV
	C = fm
	H = ua
	goto ff
b9:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto g
ca:
	oi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = oi
	dm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dm == oi {
		goto ax
	}
	oj = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < oj {
		goto ax
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = ok
	if ok != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto A
fg:
	lU = m.Env.PyErr_Occurred(m)
	a = m.M
	if lU == 0 {
		goto cb
	}
	ud = m.G11
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	uf = m.Env.PyErr_GivenExceptionMatches(m, lU, ue)
	a = m.M
	if uf != 0 {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto ca
cb:
	lV = Fn7969(m, fn)
	a = m.M
	if lV == 0 {
		goto ca
	}
	Q = lV
	goto b6
fr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cb
fh:
	uj = m.Env.PyObject_GetAttr(m, Q, lW)
	a = m.M
	R = uj
	goto fi
l:
	oh = 0
	x = bt
	y = oh
	z = oh
	goto d
B:
	Fn8225(m, l1, ac, aY, am)
	a = m.M
	bt = dl
	goto l
j:
	nj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nj
	nk = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[432])))
	fL = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[455])))
	uV = *(*int32)(unsafe.Add(a, uint32(fL)+12))
	bT = m.Env.X_PyDict_GetItem_KnownHash(m, uU, fL, uV)
	a = m.M
	if bT == nj {
		goto fs
	}
	nl = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < nl {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = nl + 1
ft:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bT
	a2 = bT
fu:
	uZ = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[456])))
	u0 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	nq = *(*int32)(unsafe.Add(a, uint32(u0)+72))
	if nq == 0 {
		goto fv
	}
	u1 = m.T0[nq].(func(*base.Module, int32, int32) int32)(m, a2, np)
	a = m.M
	ad = u1
fw:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	fN = 823
	if ad == 0 {
		bt = fN
		goto l
	}
	nr = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < nr {
		goto cc
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ns
	if ns != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
cc:
	nt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = nt
	u3 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	u4 = m.G43
	if u3 == u4 {
		goto fx
	}
	de = -2147483647
	a3 = ad
	ay = nt
	df = cG
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	u5 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u5
	ae = Fn7958(m, a3, df, de)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	if ay == 0 {
		goto az
	}
	ny = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ny {
		goto az
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = nz
	if nz != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	nA = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < nA {
		goto cd
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = nB
	if nB != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
cd:
	nC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = nC
	if ae == nC {
		bt = fN
		goto l
	}
	u6 = m.G31
	if ae == u6 {
		goto ce
	}
	u7 = m.G30
	if ae == u7 {
		goto ce
	}
	u8 = m.G5
	if ae != u8 {
		goto fy
	}
ce:
	u9 = m.G31
	nE = base.B2i32(ae == u9)
fz:
	nF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < nF {
		goto cf
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = nG
	if nG != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cf:
	nH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = nH
	if nE == nH {
		goto cg
	}
	va = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[428])))
	fR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	vb = *(*int32)(unsafe.Add(a, uint32(fR)+4))
	nJ = *(*int32)(unsafe.Add(a, uint32(vb)+72))
	if nJ == 0 {
		goto fA
	}
	vc = m.T0[nJ].(func(*base.Module, int32, int32) int32)(m, fR, nI)
	a = m.M
	af = vc
fB:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	a4 = 824
	if af == 0 {
		bt = a4
		goto l
	}
	nK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nK
	nL = m.G1
	ve = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[432])))
	fS = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[429])))
	vf = *(*int32)(unsafe.Add(a, uint32(fS)+12))
	bU = m.Env.X_PyDict_GetItem_KnownHash(m, ve, fS, vf)
	a = m.M
	if bU == nK {
		goto fC
	}
	nM = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < nM {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = nM + 1
fD:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bU
	a5 = bU
fE:
	vj = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[457])))
	vk = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	nP = *(*int32)(unsafe.Add(a, uint32(vk)+72))
	if nP == 0 {
		goto fF
	}
	vl = m.T0[nP].(func(*base.Module, int32, int32) int32)(m, a5, nO)
	a = m.M
	ag = vl
fG:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ag
	if ag == 0 {
		bt = a4
		goto l
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < nQ {
		goto ch
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = nR
	if nR != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ch:
	nS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = nS
	vn = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	vo = m.G43
	if vn == vo {
		goto fH
	}
	az = nS
	dg = -2147483648
	a6 = ag
	dh = cG
aA:
	nX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = nX
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	ah = Fn7958(m, a6, dh, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ah
	if az == nX {
		goto aB
	}
	nY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < nY {
		goto aB
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = nZ
	if nZ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	n0 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < n0 {
		goto ci
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = n1
	if n1 != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ci:
	n2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n2
	if ah != 0 {
		goto fI
	}
	x = a4
	y = n2
	z = 0
	goto d
cj:
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto j
aC:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c7 == c6 {
		goto aD
	}
	mE = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < mE {
		goto aD
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = mF
	if mF != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
aD:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c8
	mG = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if mG == c8 {
		w = c8
		goto fJ
	}
	uy = *(*int32)(unsafe.Add(a, uint32(mG)+4))
	w = uy
fJ:
	uz = m.G48
	a1 = *(*int32)(unsafe.Add(a, uint32(uz)))
	uA = m.G85
	if w == a1 {
		goto aE
	}
	S = *(*int32)(unsafe.Add(a, uint32(uA)))
	if w == S {
		goto aE
	}
	uB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	uC = *(*int32)(unsafe.Add(a, uint32(uB)+84))
	if -1 < uC {
		goto ck
	}
	uD = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if uD&64 == 0 {
		goto ck
	}
	if a1 == 0 {
		goto fK
	}
	bS = 1
	if w == a1 {
		I = bS
		goto e
	}
	if w == S {
		I = bS
		goto e
	}
	fv = *(*int32)(unsafe.Add(a, uint32(w)+172))
	if fv != 0 {
		goto fL
	}
	fw = w
fM:
	if fw == 0 {
		goto fN
	}
	mH = *(*int32)(unsafe.Add(a, uint32(fw)+128))
	if mH != a1 {
		fw = mH
		goto fM
	}
	I = bS
e:
	c9 = I
aF:
	mQ = c9
fO:
	if mQ == 0 {
		dl = c5
		goto B
	}
aE:
	fF = m.G1
	Fn7966(m, fF+20984, c5, fF+1698)
	a = m.M
	Fn8126(m, l1, b+92, b+84, b+88)
	a = m.M
	mR = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[458])))
	fG = *(*int32)(unsafe.Add(a, uint32(c)+52))
	uJ = *(*int32)(unsafe.Add(a, uint32(fG)+4))
	mS = *(*int32)(unsafe.Add(a, uint32(uJ)+72))
	if mS == 0 {
		goto fP
	}
	uK = m.T0[mS].(func(*base.Module, int32, int32) int32)(m, fG, mR)
	a = m.M
	an = uK
fQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = an
	fH = 822
	if an == 0 {
		dl = fH
		goto B
	}
	uM = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[459])))
	uN = *(*int32)(unsafe.Add(a, uint32(an)+4))
	mU = *(*int32)(unsafe.Add(a, uint32(uN)+64))
	if mU == 0 {
		goto fR
	}
	uO = m.G1
	uP = m.Env.Py_EnterRecursiveCall(m, uO+15237)
	a = m.M
	if uP != 0 {
		goto aG
	}
	mV = 0
	fI = m.T0[mU].(func(*base.Module, int32, int32, int32) int32)(m, an, mT, mV)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fI == mV {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fI
	mX = fI
fT:
	mY = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < mY {
		goto cl
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = mZ
	if mZ != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
cl:
	fK = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = mX
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	m0 = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < m0 {
		goto cm
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = m1
	if m1 != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
cm:
	m2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = m2
	da = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if da == m2 {
		goto aH
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < m3 {
		goto aH
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = m4
	if m4 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
aH:
	m5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = m5
	db = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if db == m5 {
		goto aI
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < m6 {
		goto aI
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = m7
	if m7 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
aI:
	m8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = m8
	dc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dc == m8 {
		goto aJ
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < m9 {
		goto aJ
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = na
	if na != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
aJ:
	nb = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dd = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(nb))) = aY
	nc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = nc
	if dd == nc {
		goto aK
	}
	nd = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < nd {
		goto aK
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = ne
	if ne != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
aK:
	if ac == 0 {
		goto aL
	}
	nf = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < nf {
		goto aL
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ng
	if ng != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aL:
	if am == 0 {
		goto j
	}
	nh = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < nh {
		goto j
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ni
	if ni != 0 {
		goto j
	}
	goto cj
fj:
	mB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mB
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mB
	mC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < mC {
		goto A
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = mD
	if mD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto A
fl:
	fp = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fp
	if fp == 0 {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	l6 = fp
fV:
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = l7
	if l7 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto ar
fU:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	l5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < l5 {
		goto ar
	}
	l6 = l5
	goto fV
fm:
	fq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fo
	l9 = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < l9 {
		goto cn
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = ma
	if ma != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
cn:
	un = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	fr = un
fW:
	aX = *(*int32)(unsafe.Add(a, uint32(fr)))
	if aX == 0 {
		goto fX
	}
	uo = m.G5
	if aX != uo {
		goto fY
	}
fX:
	mb = *(*int32)(unsafe.Add(a, uint32(fr)+4))
	if mb != 0 {
		fr = mb
		goto fW
	}
	fs = 0
	aY = fs
	am = fs
	ac = fs
fZ:
	uq = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[460])))
	me = 0
	mf = Fn7953(m, ur, me, me)
	a = m.M
	if mf != 0 {
		goto f0
	}
	c5 = 814
	goto aC
fY:
	mc = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < mc {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = mc + 1
f1:
	ft = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	md = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < md {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = md + 1
f2:
	up = m.Env.PyException_GetTraceback(m, aX)
	a = m.M
	aY = aX
	am = up
	ac = ft
	goto fZ
f0:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = mf
	if c3 == 0 {
		goto aM
	}
	mg = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < mg {
		goto aM
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = mh
	if mh != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aZ
	mi = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < mi {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = mi + 1
f3:
	us = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = us
	ut = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	c4 = m.Env.PyObject_VectorcallMethod(m, uu, b+72, int32(-2147483646), int32(0))
	a = m.M
	mj = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < mj {
		goto co
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = mk
	if mk != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
co:
	if c4 == 0 {
		c5 = 815
		goto aC
	}
	ml = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < ml {
		goto cp
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = mm
	if mm != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	mn = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < mn {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = mn + 1
f4:
	uv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = uv
	mo = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[462])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = uw
	ux = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	mp = m.Env.PyObject_VectorcallMethod(m, ux, b+72, int32(-2147483645), int32(0))
	a = m.M
	mq = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < mq {
		goto cq
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = mr
	if mr != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
cq:
	if mp == 0 {
		c5 = 816
		goto aC
	}
	fu = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = mp
	ms = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < ms {
		goto cr
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = mt
	if mt != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
cr:
	mu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = mu
	if ac == mu {
		goto aN
	}
	mv = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < mv {
		goto aN
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = mw
	if mw != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aN:
	if aY == 0 {
		goto aO
	}
	mx = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < mx {
		goto aO
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = my
	if my != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aO:
	if am == 0 {
		goto j
	}
	mz = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < mz {
		goto j
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = mA
	if mA == 0 {
		goto cj
	}
	goto j
ck:
	uH = m.Env.PyErr_GivenExceptionMatches(m, w, a1)
	a = m.M
	if uH != 0 {
		goto aE
	}
	uI = m.Env.PyErr_GivenExceptionMatches(m, w, S)
	a = m.M
	mQ = uI
	goto fO
fK:
	mL = 1
	if w == S {
		I = mL
		goto e
	}
	fB = *(*int32)(unsafe.Add(a, uint32(w)+172))
	if fB == 0 {
		goto f5
	}
	mM = *(*int32)(unsafe.Add(a, uint32(fB)+8))
	if 1 <= mM {
		goto f6
	}
	c9 = 0
	goto aF
fN:
	uE = m.G14
	if a1 == uE {
		I = bS
		goto e
	}
	fA = w
f7:
	if fA == 0 {
		goto f8
	}
	mK = *(*int32)(unsafe.Add(a, uint32(fA)+128))
	if mK != S {
		fA = mK
		goto f7
	}
	I = bS
	goto e
fL:
	mI = *(*int32)(unsafe.Add(a, uint32(fv)+8))
	if !(1 <= mI) {
		c9 = 0
		goto aF
	}
	fx = fv + 16
	fy = mI + -1
f9:
	mJ = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = base.B2i32(mJ == a1) | base.B2i32(mJ == S)
	if fz != 0 {
		I = fz
		goto e
	}
	if fy != 0 {
		fx = fx + 4
		fy = fy + -1
		goto f9
	}
	I = fz
	goto e
f8:
	uF = m.G14
	c9 = base.B2i32(S == uF)
	goto aF
f5:
	fE = w
ga:
	if fE == 0 {
		goto gb
	}
	mP = *(*int32)(unsafe.Add(a, uint32(fE)+128))
	if mP != S {
		fE = mP
		goto ga
	}
	I = mL
	goto e
f6:
	fC = fB + 16
	fD = mM + -1
gc:
	mN = *(*int32)(unsafe.Add(a, uint32(fC)))
	mO = base.B2i32(mN == S)
	if mN == S {
		I = mO
		goto e
	}
	if fD != 0 {
		fC = fC + 4
		fD = fD + -1
		goto gc
	}
	I = mO
	goto e
gb:
	uG = m.G14
	I = base.B2i32(S == uG)
	goto e
fP:
	uL = m.Env.PyObject_GetAttr(m, fG, mR)
	a = m.M
	an = uL
	goto fQ
fR:
	mW = 0
	fJ = m.Env.PyObject_Call(m, an, mT, mW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fJ
	if fJ == mW {
		dl = fH
		goto B
	}
	mX = fJ
	goto fT
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	dl = fH
	goto B
fS:
	uQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if uQ != 0 {
		goto aG
	}
	uR = m.G1
	uS = m.G12
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	m.Env.PyErr_SetString(m, uT, uR+46857)
	a = m.M
	goto aG
fs:
	nm = m.Env.PyErr_Occurred(m)
	a = m.M
	if nm == 0 {
		goto cs
	}
	uW = m.G11
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	uY = m.Env.PyErr_GivenExceptionMatches(m, nm, uX)
	a = m.M
	if uY != 0 {
		goto gd
	}
	nn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = nn
	no = nn
ge:
	x = 823
	y = no
	z = 0
	goto d
cs:
	fM = Fn7969(m, fL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fM
	if fM != 0 {
		a2 = fM
		goto fu
	}
	no = 0
	goto ge
gd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cs
fv:
	u2 = m.Env.PyObject_GetAttr(m, a2, np)
	a = m.M
	ad = u2
	goto fw
fx:
	bp = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	nu = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < nu {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = nu + 1
gf:
	nv = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < nv {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = nv + 1
gg:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bq
	fO = 2
	fP = b + 72
	nw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < nw {
		de = fO
		a3 = bq
		ay = bp
		df = fP
		goto ay
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = nx
	if nx != 0 {
		de = fO
		a3 = bq
		ay = bp
		df = fP
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	de = fO
	a3 = bq
	ay = bp
	df = fP
	goto ay
fy:
	fQ = 0
	nD = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	if nD < fQ {
		x = fN
		y = fQ
		z = fQ
		goto d
	}
	nE = nD
	goto fz
cg:
	if C == 0 {
		goto aP
	}
	ob = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ob {
		goto aP
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = oc
	if oc != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aP:
	if aW == 0 {
		goto aQ
	}
	od = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < od {
		goto aQ
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = oe
	if oe != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aQ:
	if H == 0 {
		goto g
	}
	of = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < of {
		goto g
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = og
	if og != 0 {
		goto g
	}
	goto b9
fA:
	vd = m.Env.PyObject_GetAttr(m, fR, nI)
	a = m.M
	af = vd
	goto fB
fC:
	nN = m.Env.PyErr_Occurred(m)
	a = m.M
	if nN == 0 {
		goto ct
	}
	vg = m.G11
	vh = *(*int32)(unsafe.Add(a, uint32(vg)))
	vi = m.Env.PyErr_GivenExceptionMatches(m, nN, vh)
	a = m.M
	if vi != 0 {
		goto gh
	}
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fT
	x = a4
	y = fT
	z = fT
	goto d
ct:
	fU = Fn7969(m, fS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fU
	if fU == 0 {
		bt = a4
		goto l
	}
	a5 = fU
	goto fE
gh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ct
fF:
	vm = m.Env.PyObject_GetAttr(m, a5, nO)
	a = m.M
	ag = vm
	goto fG
fH:
	br = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	nT = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < nT {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = nT + 1
gi:
	nU = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < nU {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = nU + 1
gj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bs
	fV = 1
	fW = b + 72
	nV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < nV {
		az = br
		dg = fV
		a6 = bs
		dh = fW
		goto aA
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = nW
	if nW != 0 {
		az = br
		dg = fV
		a6 = bs
		dh = fW
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	az = br
	dg = fV
	a6 = bs
	dh = fW
	goto aA
fI:
	vp = *(*int32)(unsafe.Add(a, uint32(af)+4))
	vq = m.G20
	if vp != vq {
		goto gk
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(af)+16))
	di = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if n3 <= di {
		goto cu
	}
	if di <= n3>>1 {
		goto cu
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < n4 {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = n4 + 1
gl:
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = di + 1
	vr = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(vr+di<<2))) = ah
C:
	fY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	n7 = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < n7 {
		goto cv
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = n8
	if n8 != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	n9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < n9 {
		goto cw
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = oa
	if oa != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	goto cg
cu:
	fX = 0
	vu = m.Env.PyList_Append(m, af, ah)
	a = m.M
	if vu < fX {
		x = a4
		y = fX
		z = fX
		goto d
	}
	goto C
gk:
	vs = m.G1
	vt = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	dj = 0
	dk = m.Env.PyObject_VectorcallMethod(m, vt, b+72, int32(-2147483646), dj)
	a = m.M
	if dk == dj {
		x = a4
		y = dj
		z = dj
		goto d
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < n5 {
		goto C
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = n6
	if n6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
	goto C
fn:
	a7 = *(*int32)(unsafe.Add(a, uint32(or)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(vv)))
	if a7 == aB {
		goto aR
	}
	vw = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	os = *(*int32)(unsafe.Add(a, uint32(vw)+84))
	if os&67108864 == 0 {
		goto gm
	}
	vx = Fn8226(m, a7, aB)
	a = m.M
	f2 = vx
cx:
	if f2 == 0 {
		x = dp
		y = 0
		z = aA
		goto d
	}
aR:
	dq = m.G1
	Fn7966(m, dq+20984, 804, dq+1698)
	a = m.M
	Fn8126(m, l1, b+96, b+88, b+100)
	a = m.M
	vF = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[432])))
	f3 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[452])))
	vG = *(*int32)(unsafe.Add(a, uint32(f3)+12))
	bV = m.Env.X_PyDict_GetItem_KnownHash(m, vF, f3, vG)
	a = m.M
	if bV == 0 {
		goto gn
	}
	ox = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ox {
		ao = bV
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = ox + 1
	ao = bV
cy:
	vK = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[453])))
	vL = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	oB = *(*int32)(unsafe.Add(a, uint32(vL)+72))
	if oB == 0 {
		goto gp
	}
	vM = m.T0[oB].(func(*base.Module, int32, int32) int32)(m, ao, oA)
	a = m.M
	D = vM
gq:
	f4 = 809
	if D != 0 {
		goto gr
	}
	x = f4
	y = 0
	z = ao
	goto d
gm:
	vy = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	vz = *(*int32)(unsafe.Add(a, uint32(vy)+84))
	if -1 < vz {
		goto D
	}
	if -1 < os {
		goto D
	}
	vA = *(*int32)(unsafe.Add(a, uint32(a7)+84))
	if vA&1073741824 == 0 {
		goto D
	}
	vB = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+87)))
	if vB&64 == 0 {
		goto D
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(a7)+172))
	if fZ == 0 {
		goto gs
	}
	ot = *(*int32)(unsafe.Add(a, uint32(fZ)+8))
	if 1 <= ot {
		goto gt
	}
	x = dp
	y = 0
	z = aA
	goto d
D:
	vE = m.Env.PyErr_GivenExceptionMatches(m, a7, aB)
	a = m.M
	f2 = vE
	goto cx
gs:
	f1 = a7
gu:
	if f1 == 0 {
		goto gv
	}
	ow = *(*int32)(unsafe.Add(a, uint32(f1)+128))
	if ow == aB {
		goto aR
	}
	f1 = ow
	goto gu
gt:
	f0 = fZ + 16
	ou = ot
gw:
	vC = *(*int32)(unsafe.Add(a, uint32(f0)))
	if vC == aB {
		goto aR
	}
	ov = ou + -1
	if ov != 0 {
		f0 = f0 + 4
		ou = ov
		goto gw
	}
	x = dp
	y = 0
	z = aA
	goto d
gv:
	vD = m.G14
	f2 = base.B2i32(aB == vD)
	goto cx
cz:
	x = 809
	y = 0
	z = aA
	goto d
gn:
	oy = m.Env.PyErr_Occurred(m)
	a = m.M
	if oy == 0 {
		goto gx
	}
	vH = m.G11
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	vJ = m.Env.PyErr_GivenExceptionMatches(m, oy, vI)
	a = m.M
	if vJ == 0 {
		goto cz
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gx:
	oz = Fn7969(m, f3)
	a = m.M
	if oz == 0 {
		goto cz
	}
	ao = oz
	goto cy
gp:
	vN = m.Env.PyObject_GetAttr(m, ao, oA)
	a = m.M
	D = vN
	goto gq
gr:
	oC = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < oC {
		goto cA
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = oD
	if oD != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	oE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < oE {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = oE + 1
gy:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	vO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = vO
	oF = m.G1
	vP = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = vP
	a8 = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[464])))
	if a8 == 0 {
		x = f4
		y = D
		z = aA
		goto d
	}
	oG = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < oG {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = oG + 1
gz:
	vQ = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[465])))
	f5 = m.Env.PyObject_VectorcallMethod(m, vR, b+72, int32(-2147483646), a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f5
	oH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < oH {
		goto cB
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = oI
	if oI != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	oJ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < oJ {
		goto cC
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = oK
	if oK != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
cC:
	oL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < oL {
		goto cD
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = oM
	if oM != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
cD:
	if f5 == 0 {
		x = f4
		y = 0
		z = aA
		goto d
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = f5
	oN = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < oN {
		goto cE
	}
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = oO
	if oO != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
cE:
	oP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oP
	dr = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dr == oP {
		goto aS
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < oQ {
		goto aS
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = oR
	if oR != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
aS:
	oS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = oS
	ds = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ds == oS {
		goto aT
	}
	oT = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < oT {
		goto aT
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = oU
	if oU != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
aT:
	oV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = oV
	dt = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dt == oV {
		goto aU
	}
	oW = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < oW {
		goto aU
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = oX
	if oX != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
aU:
	oY = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	du = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = aW
	oZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = oZ
	if du == oZ {
		goto aV
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < o0 {
		goto aV
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = o1
	if o1 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
aV:
	if C == 0 {
		goto aW
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < o2 {
		goto aW
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = o3
	if o3 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aW:
	if H == 0 {
		goto g
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < o4 {
		goto g
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = o5
	if o5 == 0 {
		goto b9
	}
	goto g
b8:
	vT = m.Env.PyList_Append(m, bW, dw)
	a = m.M
	if vT != -1 {
		ak = cL
		goto ag
	}
	goto bJ
	goto bJ
}
