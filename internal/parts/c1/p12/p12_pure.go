//go:build !arm64 && !amd64

package p12

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p11"
	"unsafe"
)

func Fn237(m *base.Module, l0 int32) int32 {
	a := m.M
	var cA, Gi, b, Gj, lG, Gk, Gl, Gm, lH, lI, eu, cg, lJ, lK, lL, lM int32
	var lN, lO, fD, Gn, Go, Gp, Gq, fE, fF, lP, Gr, fG, Gs, fH, Gt, lQ int32
	var fI, lR, lS, fJ, lT, lU, fK, K, cB, lV, lW, fL, Gu, Gv, ch, ev int32
	var bj, Gw, Gx, lX, lY, Gy, lZ, l1, fM, cC, Gz, GA, fN, ew, fO, fP int32
	var ex, ey, fQ, fR, ez, fS, GB, GC, l2, l3, eA, GD, eB, l4, l5, GE int32
	var l6, l7, fT, eC, l8, GF, l9, ma, fU, mb, mc, md, me, mf, mg, fV int32
	var GG, GH, GI, mh, GJ, cD, eD, fW, GK, GL, GM, GN, GO, fX, GP, mi int32
	var mj, eE, GQ, mk, GR, cE, cF, ml, mm, mn, mo, mp, GS, mq, GT, GU int32
	var GV, mr, cG, ms, mt, mu, mv, GW, GX, mw, GY, GZ, fY, mx, G2, my int32
	var Ha, Hb, Hc, mz, fZ, Hd, He, Hf, Hg, f0, Hh, Hi, mA, mB, Hj, Hk int32
	var mC, Hl, mD, Hm, mE, Hn, Ho, mF, ci, Hp, Hq, Hr, mG, Hs, Ht, Hu int32
	var mH, Hv, mI, Hw, mJ, Hx, mK, Hy, mL, Hz, mM, HA, mN, HB, mO, HC int32
	var mP, HD, mQ, HE, mR, HF, mS, HG, mT, ae, HH, eF, mU, HI, HJ, f1 int32
	var mV, HK, HL, HM, f2, mW, mX, cH, mY, HN, HO, f3, mZ, HP, HQ, HR int32
	var f4, m0, m1, cI, m2, HS, HT, f5, m3, HU, HV, HW, f6, m4, m5, cJ int32
	var m6, HX, HY, f7, eG, m7, HZ, H0, H1, f8, m8, m9, f9, na, H2, eH int32
	var nb, H3, ga, H4, gb, nc, nd, ne, af, H5, H6, H7, H8, H9, Ia, Ib int32
	var nf, aE, Ic, Id, Ie, If, Ig, Ih, ng, nh, ni, Ii, Ij, bk, Ik, nj int32
	var nk, Il, Im, In, Io, Ip, nl, nm, nn, no, np, gc, nq, nr, ns, nt int32
	var Iq, eI, gd, Ir, ge, gf, Is, nu, cj, eJ, It, Iu, Iv, nv, nw, nx int32
	var gg, ny, nz, ab, Iw, Ix, Iy, Iz, IA, IB, IC, ID, IE, nA, IF, IG int32
	var ck, bl, gh, nB, IH, nC, gi, nD, nE, nF, nG, nH, nI, nJ, II, IJ int32
	var IK, IL, gj, nK, nL, nM, nN, nO, gk, IM, nP, IN, IO, nQ, eK, IP int32
	var IQ, cK, gl, IR, nR, IS, nS, IT, IU, bm, gm, nT, nU, cL, IV, IW int32
	var cM, IX, nV, IY, nW, IZ, I0, gn, gp, nX, nY, eL, I1, I2, cN, h int32
	var eM, I3, nZ, I4, n0, I5, I6, bn, gq, n1, n2, n3, I7, n4, I8, I9 int32
	var Ja, n5, n6, n7, gr, n8, n9, oa, ob, oc, Jb, Jc, Jd, Je, gs, od int32
	var oe, eN, Jf, Jg, cO, gt, of, Jh, Ji, og, Jj, Jk, Jl, bo, gu, oh int32
	var oi, oj, ok, Jm, Jn, Jo, ol, om, on, gv, gw, Jp, Jq, aF, oo, Jr int32
	var Js, op, Jt, Ju, Jv, gx, oq, or, os, Jw, Jx, Jy, Jz, gy, ot, ou int32
	var cP, gz, JA, JB, JC, JD, JE, JF, cQ, gA, ov, JG, JH, ow, JI, JJ int32
	var JK, bp, gB, ox, oy, oz, oA, JL, JM, JN, oB, oC, oD, gC, gD, JO int32
	var JP, aG, oE, JQ, JR, oF, JS, JT, JU, gE, oG, oH, oI, JV, JW, JX int32
	var JY, gF, oJ, oK, eO, JZ, J0, cR, gG, oL, J1, J2, oM, J3, J4, J5 int32
	var bq, gH, oN, oO, oP, oQ, J6, J7, J8, oR, oS, oT, gI, gJ, J9, Ka int32
	var aH, oU, Kb, Kc, oV, Kd, Ke, Kf, gK, oW, oX, oY, Kg, Kh, Ki, Kj int32
	var gL, oZ, o0, eP, Kk, Kl, cS, gM, o1, Km, Kn, o2, Ko, Kp, Kq, br int32
	var gN, o3, o4, o5, o6, Kr, Ks, Kt, o7, o8, o9, gO, gP, Ku, Kv, aI int32
	var pa, Kw, Kx, pb, Ky, Kz, KA, gQ, pc, pd, pe, KB, KC, KD, KE, gR int32
	var pf, pg, eQ, KF, KG, cT, gS, ph, KH, KI, pi, KJ, KK, KL, bs, gT int32
	var pj, pk, pl, pm, KM, KN, KO, pn, po, pp, gU, gV, KP, KQ, aJ, pq int32
	var KR, KS, pr, KT, KU, KV, gW, ps, pt, pu, KW, KX, KY, KZ, gX, pv int32
	var pw, eR, K0, K1, cU, gY, px, K2, K3, py, K4, K5, K6, bt, gZ, pz int32
	var pA, pB, pC, K7, K8, K9, pD, pE, pF, g0, g1, La, Lb, aK, pG, Lc int32
	var Ld, pH, Le, Lf, Lg, g2, pI, pJ, pK, Lh, Li, Lj, Lk, g3, pL, pM int32
	var eS, Ll, Lm, cV, g4, pN, Ln, Lo, pO, Lp, Lq, Lr, bu, g5, pP, pQ int32
	var pR, pS, Ls, Lt, Lu, pT, pU, pV, g6, g7, Lv, Lw, aL, pW, Lx, Ly int32
	var pX, Lz, LA, LB, g8, pY, pZ, p0, LC, LD, LE, LF, g9, p1, p2, eT int32
	var LG, LH, cW, ha, p3, LI, LJ, p4, LK, LL, LM, bv, hb, p5, p6, p7 int32
	var p8, LN, LO, LP, p9, qa, qb, hc, hd, LQ, LR, aM, qc, LS, LT, qd int32
	var LU, LV, LW, he, qe, qf, qg, LX, LY, LZ, L0, hf, qh, qi, eU, L3 int32
	var L4, cX, hg, qj, L6, Ma, qk, Mb, Mc, Md, bw, hh, ql, qm, qn, qo int32
	var Me, Mf, Mg, qp, qq, qr, hi, hj, Mh, Mi, aN, qs, Mj, Mk, qt, Ml int32
	var Mm, Mn, hk, qu, qv, qw, Mo, Mp, Mq, Mr, hl, qx, qy, eV, Ms, Mt int32
	var cY, hm, qz, Mu, Mv, qA, Mw, Mx, My, bx, hn, qB, qC, qD, qE, Mz int32
	var MA, MB, qF, qG, qH, ho, hp, MC, MD, aO, qI, ME, MF, qJ, MG, MH int32
	var MI, hq, qK, qL, qM, MJ, MK, ML, MM, hr, qN, qO, eW, MN, MO, cZ int32
	var hs, qP, MP, MQ, qQ, MR, MS, MT, by, ht, qR, qS, qT, qU, MU, MV int32
	var MW, qV, qW, qX, hu, hv, MX, MY, aP, qY, MZ, M0, qZ, M1, M2, M3 int32
	var hw, q0, q1, q2, M4, M5, M6, M7, hx, q3, q4, eX, M8, M9, c0, hy int32
	var q5, Na, Nb, q6, Nc, Nd, Ne, bz, hz, q7, q8, q9, ra, Nf, Ng, Nh int32
	var rb, rc, rd, hA, hB, Ni, Nj, aQ, re, Nk, Nl, rf, Nm, Nn, No, hC int32
	var rg, rh, ri, Np, Nq, Nr, Ns, hD, rj, rk, eY, Nt, Nu, c1, hE, Nv int32
	var Nw, Nx, c2, rl, rm, rn, bA, hF, ro, rp, rq, rr, Ny, Nz, NA, rs int32
	var rt, ru, hG, NB, NC, hH, rv, rw, ND, hI, NE, cl, NF, hJ, rx, ry int32
	var eZ, rz, rA, NG, NH, NI, rB, rC, rD, NJ, NK, e0, NL, rE, NM, NN int32
	var NO, NP, NQ, rF, hK, rG, rH, NR, NS, bB, H, hL, NT, NU, rI, NV int32
	var NW, NX, NY, hM, rJ, rK, rL, NZ, N0, rM, N1, N2, hN, rN, rO, rP int32
	var N3, N4, N5, N6, rQ, N7, N8, hO, e1, rR, hP, rS, rT, rU, hQ, N9 int32
	var rV, hR, rW, rX, hS, rY, rZ, c3, Oa, Ob, Oc, Od, r0, Oe, Of, r1 int32
	var r2, Og, Oh, cm, Oi, Oj, Ok, hT, r3, r4, r5, r6, hU, r7, r8, e2 int32
	var Ol, Om, r9, sa, On, Oo, bC, Op, Oq, hV, Or, Os, sb, sc, hW, sd int32
	var se, e3, hX, sf, sg, sh, si, V, sj, Ot, Ou, e4, aR, Ov, sk, Ow int32
	var Ox, Oy, Oz, OA, e5, hY, sl, sm, sn, OB, OC, so, OD, OE, sp, hZ int32
	var OF, sq, sr, ss, h0, h1, st, su, OG, OH, bD, sv, OI, OJ, sw, e6 int32
	var OK, OL, sx, h2, sy, h3, OM, h4, ON, sz, OO, h5, sA, sB, h6, sC int32
	var sD, sE, sF, c4, h7, h8, h9, sG, ia, sH, sI, OP, OQ, ib, OR, OS int32
	var OT, bE, c5, OU, OV, sJ, OW, ic, sK, id, sL, ie, sM, ig, sN, e7 int32
	var sO, sP, ih, sQ, sR, OX, OY, ii, OZ, O0, O1, ij, sS, sT, sU, ik int32
	var O2, sV, sW, sX, il, O3, sY, sZ, s0, im, O4, s1, s2, s3, n, s4 int32
	var O5, O6, O7, s5, s6, in, s7, c6, O8, O9, Pa, Pb, bF, Pc, s8, Pd int32
	var Pe, Pf, s9, ta, tb, ag, F, tc, Pg, Ph, Pi, Pj, td, Pk, Pl, Pm int32
	var Pn, te, Po, Pp, Pq, Pr, tf, Ps, Pt, Pu, Pv, tg, Pw, Px, Py, Pz int32
	var th, PA, PB, PC, PD, ti, e8, tj, PE, PF, io, PG, PH, tk, ip, tl int32
	var PI, tm, c7, tn, PJ, PK, PL, PM, iq, to, tp, ir, is, aS, tq, PN int32
	var PO, PP, PQ, PR, tr, PS, PT, PU, PV, PW, ts, PX, PY, PZ, P0, P1 int32
	var tt, P2, P3, P4, P5, P6, tu, P7, P8, P9, Qa, it, c8, Qb, Qc, Qd int32
	var Qe, ah, Qf, Qg, iu, tv, iv, tw, iw, tx, ty, tz, tA, Qh, Qi, Qj int32
	var tB, tC, tD, L, y, tE, tF, Qk, Ql, Qm, tG, tH, Qn, Qo, Qp, tI int32
	var Qq, Qr, Qs, tJ, Qt, Qu, Qv, tK, Qw, Qx, Qy, tL, Qz, QA, QB, tM int32
	var QC, QD, QE, tN, QF, QG, QH, tO, QI, QJ, QK, tP, QL, QM, QN, tQ int32
	var QO, QP, QQ, tR, QR, QS, QT, tS, tT, QU, QV, QW, tU, tV, ix, tW int32
	var c9, QX, QY, QZ, Q0, bG, Q1, tX, Q2, Q3, Q4, tY, tZ, t0, e9, iy int32
	var iz, Q5, t1, Q6, ac, da, Q7, Q8, Q9, Ra, iA, Rb, Rc, Rd, Re, t2 int32
	var t3, Rf, Rg, t4, iB, t5, t6, t7, Rh, Ri, Rj, iC, t8, t9, Rk, ua int32
	var Rl, Rm, Rn, Ro, ub, uc, iD, ud, ue, uf, ug, uh, ui, Rp, Rq, iE int32
	var uj, uk, fa, Rr, cn, Rs, iF, ul, um, fb, un, N, uo, Rt, Ru, Rv int32
	var up, uq, iG, ur, db, Rw, Rx, Ry, Rz, bH, RA, us, RB, RC, RD, ut int32
	var uu, uv, iH, uw, dc, RE, RF, RG, RH, bI, RI, ux, RJ, RK, RL, uy int32
	var uz, uA, iI, uB, dd, RM, RN, RO, RP, bJ, RQ, uC, RR, RS, RT, uD int32
	var uE, uF, iJ, uG, de, RU, RV, RW, RX, bK, RY, uH, RZ, R0, R1, uI int32
	var uJ, uK, iK, uL, df, R2, R3, R4, R5, bL, R6, uM, R7, R8, R9, uN int32
	var uO, uP, uQ, ai, Sa, Sb, Sc, Sd, uR, dg, Se, Sf, Sg, Sh, iL, Si int32
	var Sj, dh, uS, I, uT, Sk, Sl, Sm, Sn, iM, uU, uV, fc, So, Sp, di int32
	var fd, Sq, uW, Sr, uX, Ss, St, bM, iN, uY, uZ, iO, fe, Su, Sv, Sw int32
	var Sx, u0, bN, Sy, u1, Sz, co, u2, cp, SA, u3, SB, u4, SC, SD, iP int32
	var u5, SE, SF, bO, u6, SG, iQ, u7, u8, u9, va, vb, vc, vd, ve, vf int32
	var vg, vh, vi, SH, SI, SJ, iR, vj, vk, bP, dj, SK, SL, aT, SM, vl int32
	var SN, vm, SO, SP, aj, vn, vo, W, SQ, SR, SS, ST, SU, SV, SW, SX int32
	var SY, SZ, bQ, S0, iS, ff, vp, S1, bR, vq, S2, vr, vs, vt, iT, vu int32
	var vv, vw, vx, vy, vz, vA, fg, vB, S3, S4, S5, iU, vC, vD, vE, S6 int32
	var S7, dk, S8, vF, S9, vG, Ta, Tb, ak, iV, vH, iW, vI, vJ, vK, vL int32
	var vM, vN, Tc, vO, Td, Te, vP, vQ, vR, vS, Tf, Tg, aU, Th, vT, Ti int32
	var vU, Tj, Tk, iX, vV, vW, vX, vY, vZ, iY, Tl, v0, Tm, Tn, v1, v2 int32
	var iZ, v3, v4, v5, To, Tp, dl, Tq, v6, Tr, v7, Ts, Tt, al, i0, v8 int32
	var i1, v9, wa, wb, wc, wd, we, Tu, wf, Tv, Tw, wg, wh, wi, wj, Tx int32
	var Ty, aV, Tz, wk, TA, wl, TB, TC, i2, wm, wn, wo, wp, wq, i3, TD int32
	var wr, TE, TF, ws, wt, i4, wu, wv, ww, TG, TH, dm, TI, wx, TJ, wy int32
	var TK, TL, am, i5, wz, i6, wA, wB, wC, wD, wE, wF, TM, wG, TN, TO int32
	var wH, wI, wJ, wK, TP, TQ, aW, TR, wL, TS, wM, TT, TU, i7, wN, wO int32
	var wP, wQ, wR, i8, TV, wS, TW, TX, wT, wU, i9, wV, wW, wX, TY, TZ int32
	var dn, T1, wY, T2, wZ, T3, T4, an, ja, w0, jb, w1, w2, w3, w4, w5 int32
	var w6, T5, w7, T6, T7, w8, w9, xa, xb, T8, T9, aX, Ua, xc, Ub, xd int32
	var Uc, Ud, jc, xe, xf, xg, xh, xi, jd, Ue, xj, Uf, Ug, xk, xl, je int32
	var xm, xn, xo, Uh, Ui, do, Uj, xp, Uk, xq, Ul, Um, ao, jf, xr, jg int32
	var xs, xt, xu, xv, xw, xx, Un, xy, Uo, Up, xz, xA, xB, xC, Uq, Ur int32
	var aY, Us, xD, Ut, xE, Uu, Uv, jh, xF, xG, xH, xI, xJ, ji, Uw, xK int32
	var Ux, Uy, xL, xM, jj, xN, xO, xP, Uz, UA, dp, UB, xQ, UC, xR, UD int32
	var UE, ap, jk, xS, jl, xT, xU, xV, xW, xX, xY, UF, xZ, UG, UH, x0 int32
	var x1, x2, x3, UI, UJ, aZ, UK, x4, UL, x5, UM, UN, jm, x6, x7, x8 int32
	var x9, ya, jn, UO, yb, UP, UQ, yc, yd, jo, ye, yf, yg, UR, US, dq int32
	var UT, yh, UU, yi, UV, UW, bS, jp, yj, yk, jq, UX, UY, yl, ym, yn int32
	var yo, yp, UZ, U0, U1, U2, jr, yq, yr, ys, U3, U4, js, jt, yt, J int32
	var ju, yu, yv, yw, U5, yx, O, jv, yy, yz, yA, jw, yB, yC, U6, jx int32
	var X, fh, U7, U8, yD, yE, U9, Va, Vb, Vc, bT, Vd, yF, Ve, Vf, Vg int32
	var yG, yH, jy, yI, yJ, jz, yK, yL, yM, yN, yO, jA, Vh, Vi, Vj, Vk int32
	var yP, jB, Vl, Vm, Vn, Vo, jC, yQ, dr, Vp, Vq, Vr, Vs, bU, Vt, yR int32
	var Vu, Vv, Vw, yS, yT, yU, jD, yV, ds, Vx, Vy, Vz, VA, bV, VB, yW int32
	var VC, VD, VE, yX, yY, yZ, VF, VG, cq, y0, y1, y2, y3, bW, y4, y5 int32
	var fi, fj, y6, y7, VH, x, jE, VI, y8, VJ, VK, j, VL, jF, VM, VN int32
	var VO, fk, y9, za, dt, du, VP, VQ, VR, VS, a0, jG, VT, VU, jH, zb int32
	var zc, VV, VW, zd, ze, zf, VX, fl, VY, VZ, V0, zg, V1, V2, zh, jI int32
	var zi, zj, fm, dv, V3, V4, V5, V6, cr, V7, dw, V8, V9, Wa, zk, zl int32
	var jJ, Wb, Wc, Wd, zm, We, Wf, zn, dx, jK, zo, zp, zq, dy, Wg, Wh int32
	var Wi, Wj, bX, jL, Wk, zr, Wl, Wm, zs, zt, zu, Wn, fn, Wo, Wp, Wq int32
	var zv, Wr, Ws, zw, jM, zx, zy, fo, dz, Wt, Wu, Wv, Ww, cs, Wx, dA int32
	var Wy, Wz, WA, zz, zA, jN, WB, WC, WD, zB, WE, WF, zC, dB, jO, zD int32
	var zE, zF, dC, WG, WH, WI, WJ, bY, jP, WK, zG, WL, WM, zH, zI, zJ int32
	var WN, fp, WO, WP, WQ, zK, WR, WS, zL, jQ, zM, zN, fq, dD, WT, WU int32
	var WV, WW, ct, WX, dE, WY, WZ, W0, zO, zP, jR, W1, W2, W3, zQ, W4 int32
	var W5, zR, dF, jS, zS, zT, zU, dG, W6, W7, W8, W9, bZ, jT, Xa, zV int32
	var Xb, Xc, zW, zX, zY, Xd, fr, Xe, Xf, Xg, zZ, Xh, Xi, z0, jU, z1 int32
	var z2, fs, dH, Xj, Xk, Xl, Xm, cu, Xn, dI, Xo, Xp, Xq, z3, z4, jV int32
	var Xr, Xs, Xt, z5, Xu, Xv, z6, jW, z7, z8, jX, dJ, Xw, Xx, Xy, Xz int32
	var jY, XA, XB, XC, XD, z9, Aa, XE, XF, Ab, jZ, Ac, Ad, Ae, XG, XH int32
	var XI, j0, XJ, i, Af, XK, XL, XM, XN, j1, Ag, Ah, Ai, Aj, Ak, Al int32
	var j2, Am, An, cv, j3, XO, Ao, XP, Ap, j4, a1, XQ, XR, XS, XT, dK int32
	var Aq, XU, XV, XW, XX, ad, XY, XZ, j5, Ar, dL, j6, X0, X1, X2, As int32
	var X3, X4, At, Au, Av, Aw, Ax, dM, X5, X6, X7, X8, aq, X9, Ya, j7 int32
	var Ay, j8, Yb, Yc, Yd, Az, Ye, Yf, AA, AB, AC, AD, AE, dN, Yg, Yh int32
	var Yi, Yj, a2, Yk, j9, Yl, Ym, Yn, AF, Yo, Yp, AG, AH, AI, AJ, AK int32
	var dO, Yq, Yr, Ys, Yt, a3, Yu, ka, Yv, Yw, Yx, AL, Yy, Yz, AM, AN int32
	var AO, AP, AQ, YA, YB, YC, YD, b0, YE, AR, YF, YG, YH, AS, AT, AU int32
	var kb, AV, AW, dP, kc, YI, AX, YJ, AY, kd, AZ, dQ, YK, YL, YM, YN int32
	var ar, YO, YP, ke, A0, kf, YQ, YR, YS, A1, YT, YU, A2, A3, A4, A5 int32
	var A6, dR, YV, YW, YX, YY, a4, YZ, kg, Y0, Y1, Y2, A7, Y3, Y4, A8 int32
	var A9, Ba, Bb, Bc, dS, Y5, Y6, Y7, Y8, a5, Y9, kh, Za, Zb, Zc, Bd int32
	var Zd, Ze, Be, Bf, Bg, Bh, Bi, dT, Zf, Zg, Zh, Zi, a6, Zj, ki, Zk int32
	var Zl, Zm, Bj, Zn, Zo, Bk, Bl, Bm, Bn, Bo, Zp, Zq, Zr, Zs, b1, Zt int32
	var Bp, Zu, Zv, Zw, Bq, Br, Bs, kj, Bt, Bu, kk, kl, cw, Bv, Zx, Zy int32
	var Zz, ZA, ZB, Bw, ZC, ZD, ZE, ZF, ZG, Bx, ZH, ZI, ZJ, ZK, dU, By int32
	var ZL, ZM, ZN, ZO, a7, ZP, km, Bz, kn, BA, BB, BC, BD, ZQ, ZR, ZS int32
	var BE, BF, BG, BH, dV, BI, ZT, ZU, ZV, ZW, b2, ZX, BJ, ZY, ZZ, Z0 int32
	var BK, BL, BM, BN, dW, BO, Z1, Z2, Z3, Z4, b3, Z5, BP, Z6, Z7, Z8 int32
	var BQ, BR, BS, BT, dX, BU, Z9, aaa, aab, aac, b4, aad, BV, aae, aaf, aag int32
	var BW, BX, BY, BZ, dY, B0, aah, aai, aaj, aak, b5, aal, B1, aam, aan, aao int32
	var B2, B3, B4, B5, dZ, B6, aap, aaq, aar, aas, b6, aat, B7, aau, aav, aaw int32
	var B8, B9, Ca, Cb, d0, Cc, aax, aay, aaz, aaA, b7, aaB, Cd, aaC, aaD, aaE int32
	var Ce, Cf, Cg, Ch, d1, Ci, aaF, aaG, aaH, aaI, a8, aaJ, aaK, ko, Cj, Ck int32
	var aaL, aaM, aaN, Cl, Cm, Cn, kp, T, aaO, aaP, aaQ, aaR, aaS, aaT, aaU, aaV int32
	var aaW, aaX, aaY, aaZ, aa0, aa1, aa2, aa3, aa4, aa5, aa6, aa7, d2, Co, aa8, aa9 int32
	var aba, abb, kq, abc, abd, Cp, kr, Cq, abe, Cr, d3, Cs, abf, abg, abh, abi int32
	var ks, Ct, Cu, Cv, kt, as, abj, abk, abl, abm, abn, abo, abp, abq, abr, abs int32
	var abt, abu, abv, abw, abx, aby, abz, abA, abB, abC, abD, abE, abF, abG, abH, abI int32
	var abJ, abK, abL, d4, Cw, abM, abN, abO, abP, a9, abQ, ku, Cx, kv, Cy, Cz int32
	var CA, CB, abR, abS, abT, CC, CD, CE, CF, d5, CG, abU, abV, abW, abX, ba int32
	var abY, abZ, kw, CH, CI, ab0, ab1, ab2, CJ, CK, CL, CM, kx, ab3, ab4, ab5 int32
	var ab6, CN, d6, CO, ab7, ab8, ab9, aca, b8, acb, CP, acc, acd, ace, CQ, CR int32
	var CS, CT, d7, CU, acf, acg, ach, aci, b9, acj, CV, ack, acl, acm, CW, CX int32
	var CY, ky, P, CZ, acn, aco, acp, C0, acq, acr, acs, act, acu, acv, acw, acx int32
	var acy, acz, acA, acB, acC, acD, acE, acF, acG, acH, acI, d8, C1, acJ, acK, acL int32
	var acM, kz, acN, acO, C2, kA, C3, acP, C4, d9, C5, acQ, acR, acS, acT, kB int32
	var C6, C7, kC, ea, acU, acV, acW, acX, kD, C8, acY, acZ, C9, kE, Da, ac0 int32
	var Db, Dc, ac1, ac2, ac3, kF, Dd, De, kG, eb, ac4, ac5, ac6, ac7, kH, Df int32
	var ac8, Dg, ac9, ada, adb, adc, kI, Dh, Di, Dj, add, ade, kJ, Dk, Dl, adf int32
	var adg, adh, kK, Dm, Dn, ft, kL, adi, adj, adk, adl, adm, adn, kM, fu, o int32
	var ado, adp, Do, cx, kN, Dp, Dq, adq, adr, Dr, Ds, Dt, Du, Dv, ads, adt int32
	var adu, adv, kO, Dw, Dx, kP, ec, adw, adx, ady, adz, kQ, Dy, adA, Dz, adB int32
	var adC, adD, adE, kR, DA, DB, kS, ed, adF, adG, adH, adI, kT, DC, adJ, DD int32
	var adK, adL, adM, adN, kU, DE, DF, kV, ee, adO, adP, adQ, adR, kW, DG, adS int32
	var DH, adT, adU, adV, adW, kX, DI, DJ, kY, ef, adX, adY, adZ, ad0, kZ, DK int32
	var ad1, DL, ad2, ad3, ad4, ad5, k0, DM, DN, k1, eg, ad6, ad7, ad8, ad9, k2 int32
	var DO, aea, DP, aeb, aec, aed, aee, k3, DQ, DR, DS, fv, aef, DT, aeg, aeh int32
	var DU, k4, Q, aei, aej, aek, ael, aem, aen, aeo, aep, aeq, aer, aes, aet, aeu int32
	var aev, aew, aex, aey, aez, aeA, aeB, aeC, aeD, aeE, aeF, eh, DV, aeG, aeH, aeI int32
	var aeJ, at, aeK, ei, k5, aeL, aeM, aeN, DW, aeO, aeP, DX, DY, DZ, D0, D1 int32
	var ej, D2, aeQ, aeR, aeS, aeT, bb, aeU, k6, aeV, aeW, aeX, D3, aeY, aeZ, D4 int32
	var D5, D6, D7, D8, ek, D9, ae0, ae1, ae2, ae3, bc, ae4, k7, ae5, ae6, ae7 int32
	var Ea, ae8, ae9, Eb, Ec, Ed, Ee, fw, au, afa, afb, afc, afd, afe, aff, afg int32
	var afh, el, afi, afj, afk, afl, bd, afm, em, ca, Ef, Eg, Eh, k8, afn, afo int32
	var afp, Ei, afq, afr, Ej, Ek, El, Em, En, en, Eo, afs, aft, afu, afv, be int32
	var afw, k9, afx, afy, afz, Ep, afA, afB, Eq, Er, Es, Et, Eu, eo, Ev, afC int32
	var afD, afE, afF, bf, afG, la, afH, afI, afJ, Ew, afK, afL, Ex, Ey, Ez, EA int32
	var EB, afM, afN, afO, afP, cb, afQ, EC, afR, afS, afT, ED, EE, EF, lb, EG int32
	var EH, lc, ep, afU, afV, afW, afX, ld, EI, afY, afZ, EJ, le, EK, af0, EL int32
	var EM, af1, af2, af3, lf, EN, EO, EP, af4, af5, lg, EQ, af6, af7, ER, lh int32
	var ES, ET, EU, EV, af8, af9, eq, EW, EX, EY, EZ, aga, er, li, E0, E1 int32
	var lj, E2, E3, agb, agc, agd, lk, E4, E5, E6, E7, E8, E9, es, et, Fa int32
	var Fb, Fc, Fd, Fe, Ff, Fg, Fh, Fi, cc, cd, ce, cf, s, t, ll, bg int32
	var bh, bi, age, lm, ln, lo, Fj, p, q, r, Fk, av, aw, Fl, Fm, agf int32
	var agg, agh, lp, Fn, Fo, agi, lq, lr, ls, lt, lu, agj, Y, Fp, lv, agk int32
	var Fq, Fr, Fs, lw, agl, Ft, Fu, Fv, lx, agm, ly, lz, Fw, Fx, R, S int32
	var Fy, lA, fx, Fz, FA, FB, FC, FD, agn, z, A, B, FE, FF, FG, FH int32
	var FI, Z, aa, FJ, FK, FL, FM, ago, lB, C, D, E, FN, u, v, w int32
	var FO, G, fy, fz, FP, FQ, FR, k, l, lC, agp, agq, agr, FS, FT, FU int32
	var FV, FW, ax, ay, FX, FY, FZ, F0, c, d, e, f, g, fA, F1, F2 int32
	var ags, az, U, aA, aB, cy, aC, cz, F3, F4, fB, F5, F6, F7, F8, F9 int32
	var Ga, Gb, Gc, agt, Gd, agu, agv, lD, Ge, fC, agw, Gf, Gg, agx, agy, agz int32
	var agA, aD, agB, agC, Gh, lE, lF int32
	var agD, agE, agF, agG, agH, agI int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Gr, NO, Oy, Pc, PG, Qf, Q1, Rb, Rk, RA, RI, RQ, RY, R6, Si, Vd
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Vt, VB, VT, V7, Wk, Wx, WK, WX, Xa, Xn, XA, XJ, XY, X9, Yk, Yu
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = YE, YO, YZ, Y9, Zj, Zt, ZP, ZX, Z5, aad, aal, aat, aaB, aaJ, abc, abQ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = abY, acb, acj, acN, acY, ac8, adA, adJ, adS, ad1, aea, aeK, aeU, ae4, afm, afw
	_, _, _ = afG, afQ, afY
	cA = 0
	Gi = m.G0
	b = Gi - 304
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cA
	Gj = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(Gj)+uint32(_consts[0])))
	if lG == cA {
		goto ek
	}
	if lG == l0 {
		lE = b
		lF = cA
		goto W
	}
	Gk = m.G1
	Gl = m.G6
	Gm = *(*int32)(unsafe.Add(a, uint32(Gl)))
	m.Env.PyErr_SetString(m, Gm, Gk+103105)
	a = m.M
	lE = b
	lF = -1
W:
	m.G0 = lE + 304
	return lF
ek:
	lH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < lH {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = lH + 1
el:
	lI = m.G1
	*(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[0]))) = l0
	eu = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[1]))) = eu
	cg = 1
	if eu == 0 {
		goto z
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < lJ {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = lJ + 1
em:
	lK = m.G1
	lL = m.Env.PyImport_AddModuleRef(m, lK+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[2]))) = lL
	if lL == 0 {
		goto z
	}
	lM = m.G1
	lN = m.Env.PyImport_AddModuleRef(m, lM+69227)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[3]))) = lN
	if lN == 0 {
		goto z
	}
	lO = 0
	fD = m.G1
	Gn = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[0])))
	Go = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[2])))
	Gp = m.Env.PyObject_SetAttrString(m, Gn, fD+88977, Go)
	a = m.M
	if Gp < lO {
		ax = lO
		ay = cg
		goto m
	}
	Gq = m.G7
	fE = *(*int32)(unsafe.Add(a, uint32(Gq)))
	if fE&-65536 == 51314688 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = int32(uint32(fE) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+68))) = int32(uint32(fE)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 64424509443
	fF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fF + 22683
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fF + 58431
	lP = b + 96
	Gr = m.Env.PyOS_snprintf(m, lP, int32(200), fF+79963, b+48)
	a = m.M
	fG = 0
	Gs = m.Env.PyErr_WarnEx(m, fG, lP, int32(1))
	a = m.M
	if fG <= Gs {
		goto X
	}
	ax = fG
	ay = 1
m:
	FX = ax
	FY = 0
	FZ = ay
en:
	F0 = 0
	c = FX
	d = FY
	e = F0
	f = FZ
	g = F0
a:
	fA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if fA == 0 {
		goto A
	}
	F1 = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < F1 {
		goto A
	}
	F2 = F1 + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = F2
	if F2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
A:
	ags = *(*int32)(unsafe.Add(a, uint32(b)+84))
	az = c
	U = b
	aA = d
	aB = e
	cy = f
	aC = ags
	cz = g
t:
	if aC == 0 {
		goto B
	}
	F3 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < F3 {
		goto B
	}
	F4 = F3 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = F4
	if F4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
B:
	fB = *(*int32)(unsafe.Add(a, uint32(U)+80))
	if fB == 0 {
		goto C
	}
	F5 = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < F5 {
		goto C
	}
	F6 = F5 + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = F6
	if F6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
C:
	if aB == 0 {
		goto D
	}
	F7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < F7 {
		goto D
	}
	F8 = F7 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = F8
	if F8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
D:
	if aA == 0 {
		goto E
	}
	F9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < F9 {
		goto E
	}
	Ga = F9 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = Ga
	if Ga != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
E:
	if az == 0 {
		goto F
	}
	Gb = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < Gb {
		goto F
	}
	Gc = Gb + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = Gc
	if Gc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
F:
	agt = m.G1
	Gd = *(*int32)(unsafe.Add(a, uint32(agt)+uint32(_consts[0])))
	if Gd == 0 {
		goto eo
	}
	agu = m.G1
	agv = *(*int32)(unsafe.Add(a, uint32(agu)+uint32(_consts[1])))
	if cz^1|base.B2i32(agv == 0) != 0 {
		fC = Gd
		goto ep
	}
	lD = m.G1
	Fn277(m, lD+22678, cy, lD+2009)
	a = m.M
	Ge = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[0])))
	if Ge == 0 {
		aD = U
		goto n
	}
	fC = Ge
ep:
	agw = m.G1
	*(*int32)(unsafe.Add(a, uint32(agw)+uint32(_consts[0]))) = 0
	Gf = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < Gf {
		aD = U
		goto n
	}
	Gg = Gf + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = Gg
	if Gg != 0 {
		aD = U
		goto n
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
	aD = U
n:
	agB = m.G1
	agC = *(*int32)(unsafe.Add(a, uint32(agB)+uint32(_consts[0])))
	if agC != 0 {
		goto eq
	}
	Gh = -1
er:
	lE = aD
	lF = Gh
	goto W
z:
	ax = 0
	ay = cg
	goto m
X:
	fH = 0
	Gt = m.G1
	lQ = m.Env.PyTuple_New(m, fH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Gt)+uint32(_consts[4]))) = lQ
	if lQ == fH {
		ax = fH
		ay = cg
		goto m
	}
	fI = 0
	lR = m.G1
	lS = m.Env.PyBytes_FromStringAndSize(m, lR+107829, fI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[5]))) = lS
	if lS == fI {
		ax = fI
		ay = cg
		goto m
	}
	fJ = 0
	lT = m.G1
	lU = m.Env.PyUnicode_FromStringAndSize(m, lT+107829, fJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[6]))) = lU
	if lU == fJ {
		ax = fJ
		ay = cg
		goto m
	}
	fK = 0
	K = m.Env.PyBytes_FromStringAndSize(m, fK, int32(13381))
	a = m.M
	if K == fK {
		ax = fK
		ay = cg
		goto m
	}
	cB = K + 16
	lV = 0
	lW = lV
	fL = lV
es:
	Gu = m.G1
	Gv = int32(*(*uint8)(unsafe.Add(a, uint32(Gu+110192+fL))))
	ch = lW
	ev = Gv | 65280
	bj = fL + 1
et:
	if ev&1 == 0 {
		goto eu
	}
	Gw = m.G1
	Gx = int32(*(*uint8)(unsafe.Add(a, uint32(Gw+110192+bj))))
	*(*uint8)(unsafe.Add(a, uint32(cB+ch))) = uint8(Gx)
	lX = 1
	ex = ch + lX
	ey = bj + lX
ev:
	if 13381 <= uint32(ex) {
		goto ew
	}
	if ev&512 == 0 {
		lW = ex
		fL = ey
		goto es
	}
	ch = ex
	ev = int32(uint32(ev) >> 1)
	bj = ey
	goto et
ew:
	if ey != 8727 {
		goto ex
	}
	fQ = 0
	fR = fQ
	ez = fQ
	fS = fQ
ey:
	GB = m.G1
	GC = int32(*(*uint16)(unsafe.Add(a, uint32(GB+107904+ez))))
	l2 = GC & 2047
	l3 = 0
	eA = m.Env.PyUnicode_DecodeUTF8(m, cB+fR, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eA
	if eA == l3 {
		eB = eA
		goto Y
	}
	if uint32(fS) < 91 {
		eB = eA
		goto Y
	}
	m.Env.PyUnicode_InternInPlace(m, b+96)
	a = m.M
	GD = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eB = GD
Y:
	if eB != 0 {
		goto ez
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < l4 {
		goto v
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = l5
	if l5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
v:
	ax = 0
	ay = 1
	goto m
eu:
	lY = bj + 2
	Gy = m.G1
	lZ = Gy + 110192 + bj
	l1 = int32(*(*int8)(unsafe.Add(a, uint32(lZ))))
	fM = l1 & 255
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(lZ+1))))
	if l1 <= -1 {
		goto eA
	}
	fN = lY
	ew = cC
	fO = fM
Z:
	fP = ew + 3
	if fP == 0 {
		goto eB
	}
	base.MemoryCopy(m, cB+ch, cB+(ch-(fO+ew))+-3, fP)
eB:
	ex = fP + ch
	ey = fN
	goto ev
eA:
	if !(base.I32_extend8_s(cC) < 0) {
		fN = lY
		ew = cC & 31
		fO = cC<<2&384 + fM
		goto Z
	}
	Gz = m.G1
	GA = int32(*(*uint8)(unsafe.Add(a, uint32(Gz+110192+bj+2))))
	fN = bj + 3
	ew = GA
	fO = cC<<7&16256 + fM
	goto Z
aa:
	FX = 0
	FY = FW
	FZ = FS
	goto en
ab:
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	ax = 0
	ay = FV
	goto m
ex:
	agp = m.G1
	agq = m.G6
	agr = *(*int32)(unsafe.Add(a, uint32(agq)))
	m.Env.PyErr_SetString(m, agr, agp+78467)
	a = m.M
	FS = 1
	FT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < FT {
		FW = 0
		goto aa
	}
	FU = FT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = FU
	if FU != 0 {
		FW = 0
		goto aa
	}
	FV = FS
	goto ab
eC:
	fT = l6
	eC = -240
eD:
	l8 = m.G1
	GF = int32(*(*uint16)(unsafe.Add(a, uint32(l8+109952+eC+240))))
	l9 = GF & 1023
	ma = m.Env.PyBytes_FromStringAndSize(m, cB+fT, l9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l8+909892+eC+2856))) = ma
	if ma != 0 {
		goto eE
	}
	fU = 1
	mb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < mb {
		k = fU
		l = 0
		goto b
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = mc
	md = 0
	if mc == md {
		FV = fU
		goto ab
	}
	k = fU
	l = md
b:
	lC = 0
	c = lC
	d = lC
	e = lC
	f = k
	g = l
	goto a
ez:
	GE = m.G1
	*(*int32)(unsafe.Add(a, uint32(GE+909892+ez+568))) = eB
	l6 = fR + l2
	l7 = fS + 1
	if l7 != 512 {
		fR = l6
		ez = ez + 4
		fS = l7
		goto ey
	}
	goto eC
eF:
	mf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < mf {
		goto ac
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = mg
	if mg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ac:
	fV = 568
eG:
	GG = m.G1
	GH = *(*int32)(unsafe.Add(a, uint32(GG+909892+fV)))
	GI = m.Env.PyObject_Hash(m, GH)
	a = m.M
	if GI == -1 {
		goto v
	}
	mh = fV + 4
	if mh != 2856 {
		fV = mh
		goto eG
	}
	GJ = m.G1
	cD = 0
	eD = -88
	fW = GJ + 118912
eH:
	if 16 < uint32(cD) {
		goto eI
	}
	GK = m.G1
	GL = int32(*(*int8)(unsafe.Add(a, uint32(GK+118928+cD))))
	fX = GL
ad:
	GP = m.G1
	mi = m.Env.PyLong_FromLong(m, fX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(GP+909892+eD+2944))) = mi
	if mi == 0 {
		goto v
	}
	mj = eD + 4
	if mj != 0 {
		cD = cD + 1
		eD = mj
		fW = fW + 2
		goto eH
	}
	eE = 0
	GQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if GQ != 0 {
		G = eE
		goto h
	}
	mk = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if mk == 0 {
		goto w
	}
	GR = m.G1
	cE = m.Env.PyUnicode_FromStringAndSize(m, GR+95778, int32(9))
	a = m.M
	if cE == 0 {
		goto w
	}
	cF = m.Env.PyObject_GetItem(m, mk, cE)
	a = m.M
	ml = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ml {
		goto ae
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = mm
	if mm != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
ae:
	if cF == 0 {
		goto w
	}
	mn = m.Env.PyObject_IsTrue(m, cF)
	a = m.M
	mo = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < mo {
		goto af
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = mp
	if mp != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
af:
	if mn == -1 {
		goto w
	}
	GS = m.G1
	*(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[7]))) = mn
eJ:
	GV = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = GV
	mr = 1
	cG = m.Env.PyTuple_Pack(m, mr, b+32)
	a = m.M
	if cG == 0 {
		goto eK
	}
	ms = m.G1
	mt = Fn238(m, 0, ms+708736, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[8]))) = mt
	mu = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < mu {
		mw = mt
		goto eL
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = mv
	if mv != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
eM:
	GW = m.G1
	GX = *(*int32)(unsafe.Add(a, uint32(GW)+uint32(_consts[8])))
	mw = GX
eL:
	if mw != 0 {
		goto eN
	}
eK:
	GY = m.Env.PyErr_Occurred(m)
	a = m.M
	if GY != 0 {
		fy = eE
		fz = mr
		goto x
	}
eN:
	GZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if GZ != 0 {
		G = eE
		goto h
	}
	fY = m.G1
	mx = 0
	G2 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[8])))
	my = Fn238(m, G2, fY+708824, mx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[9]))) = my
	if my != 0 {
		goto eO
	}
	Ha = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ha != 0 {
		G = mx
		goto h
	}
eO:
	Hb = m.G1
	Hc = *(*int32)(unsafe.Add(a, uint32(Hb)+uint32(_consts[10])))
	if Hc == 0 {
		goto eP
	}
	mz = 0
	fZ = m.G1
	Hd = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[0])))
	He = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[11])))
	Hf = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[12])))
	Hg = m.Env.PyObject_SetAttr(m, Hd, He, Hf)
	a = m.M
	if Hg < mz {
		G = mz
		goto h
	}
eP:
	f0 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if f0 == 0 {
		goto ag
	}
	Hh = m.G1
	Hi = m.Env.PyDict_GetItemString(m, f0, Hh+22683)
	a = m.M
	if Hi != 0 {
		goto eQ
	}
	mA = 0
	mB = m.G1
	Hj = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[0])))
	Hk = m.Env.PyDict_SetItemString(m, f0, mB+22683, Hj)
	a = m.M
	if Hk < mA {
		G = mA
		goto h
	}
eQ:
	mC = 0
	Hl = Fn239(m)
	a = m.M
	if Hl < mC {
		G = mC
		goto h
	}
	mD = 0
	Hm = Fn240(m)
	a = m.M
	if Hm < mD {
		G = mD
		goto h
	}
	mE = 0
	Hn = Fn241(m)
	a = m.M
	if Hn < mE {
		G = mE
		goto h
	}
	Ho = m.G1
	mF = m.G5
	*(*int32)(unsafe.Add(a, uint32(Ho)+uint32(_consts[13]))) = mF
	ci = *(*int32)(unsafe.Add(a, uint32(mF)))
	if ci < 1073741824 {
		goto eR
	}
	Hp = m.G1
	Hq = m.G5
	*(*int32)(unsafe.Add(a, uint32(Hp)+uint32(_consts[14]))) = Hq
eS:
	Hs = m.G1
	Ht = m.G5
	*(*int32)(unsafe.Add(a, uint32(Hs)+uint32(_consts[15]))) = Ht
eT:
	mI = 0
	Hw = Fn243(m)
	a = m.M
	if Hw < mI {
		G = mI
		goto h
	}
	mJ = 0
	Hx = Fn244(m)
	a = m.M
	if Hx < mJ {
		G = mJ
		goto h
	}
	mK = 0
	Hy = Fn245(m)
	a = m.M
	if Hy < mK {
		G = mK
		goto h
	}
	mL = 0
	Hz = Fn246(m)
	a = m.M
	if Hz < mL {
		G = mL
		goto h
	}
	mM = 0
	HA = Fn247(m)
	a = m.M
	if HA < mM {
		G = mM
		goto h
	}
	mN = 0
	HB = Fn248(m)
	a = m.M
	if HB < mN {
		G = mN
		goto h
	}
	mO = 0
	HC = Fn249(m)
	a = m.M
	if HC < mO {
		G = mO
		goto h
	}
	mP = 0
	HD = Fn250(m)
	a = m.M
	if HD < mP {
		G = mP
		goto h
	}
	mQ = 0
	HE = Fn251(m)
	a = m.M
	if HE < mQ {
		G = mQ
		goto h
	}
	mR = 0
	HF = Fn252(m)
	a = m.M
	if HF < mR {
		G = mR
		goto h
	}
	mS = 0
	HG = Fn253(m)
	a = m.M
	if HG < mS {
		G = mS
		goto h
	}
	mT = 0
	ae = 1
	HH = Fn254(m)
	a = m.M
	if mT <= HH {
		goto eU
	}
	C = mT
	D = 1
	E = ae
g:
	FN = 0
	c = C
	d = FN
	e = FN
	f = D
	g = E
	goto a
eE:
	me = eC + 4
	if me != 0 {
		fT = fT + l9
		eC = me
		goto eD
	}
	goto eF
eI:
	if !(19 < uint32(cD)) {
		GM = int32(*(*int16)(unsafe.Add(a, uint32(fW))))
		fX = GM
		goto ad
	}
	GN = m.G1
	GO = *(*int32)(unsafe.Add(a, uint32(GN+118952+eD+8)))
	fX = GO
	goto ad
ah:
	c = FP
	d = FQ
	e = 0
	f = FR
	g = 1
	goto a
x:
	FP = fy
	FQ = 0
	FR = fz
	goto ah
h:
	fy = G
	fz = 1
	goto x
w:
	mq = 1
	GT = m.G1
	*(*int32)(unsafe.Add(a, uint32(GT)+uint32(_consts[7]))) = mq
	GU = m.Env.PyErr_Occurred(m)
	a = m.M
	if GU != 0 {
		fy = eE
		fz = mq
		goto x
	}
	goto eJ
ag:
	fy = 0
	fz = 1
	goto x
eV:
	Hu = m.G1
	mH = m.G5
	*(*int32)(unsafe.Add(a, uint32(Hu)+uint32(_consts[15]))) = mH
	*(*int32)(unsafe.Add(a, uint32(mH))) = ci + 2
	if 1073741821 < ci {
		goto eW
	}
	Hv = m.G5
	*(*int32)(unsafe.Add(a, uint32(Hv))) = ci + 3
eW:
	goto eT
eR:
	Hr = m.G1
	mG = m.G5
	*(*int32)(unsafe.Add(a, uint32(Hr)+uint32(_consts[14]))) = mG
	*(*int32)(unsafe.Add(a, uint32(mG))) = ci + 1
	if ci != 1073741823 {
		goto eV
	}
	goto eS
d:
	FO = 0
	c = FO
	d = u
	e = FO
	f = v
	g = w
	goto a
eU:
	eF = 0
	mU = 3
	HI = m.G1
	HJ = *(*int32)(unsafe.Add(a, uint32(HI)+uint32(_consts[16])))
	f1 = Fn255(m, HJ, eF, eF)
	a = m.M
	if f1 == eF {
		u = eF
		v = mU
		w = ae
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f1
	mV = m.G1
	HK = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[1])))
	HL = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[16])))
	HM = m.Env.PyDict_SetItem(m, HK, HL, f1)
	a = m.M
	if HM < 0 {
		k = mU
		l = ae
		goto b
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	mW = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < mW {
		goto ai
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = mX
	if mX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
ai:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cH
	mY = 4
	HN = m.G1
	HO = *(*int32)(unsafe.Add(a, uint32(HN)+uint32(_consts[17])))
	f3 = Fn255(m, HO, cH, cH)
	a = m.M
	if f3 == cH {
		u = cH
		v = mY
		w = ae
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f3
	mZ = m.G1
	HP = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[1])))
	HQ = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[17])))
	HR = m.Env.PyDict_SetItem(m, HP, HQ, f3)
	a = m.M
	if HR < 0 {
		k = mY
		l = ae
		goto b
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	m0 = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < m0 {
		goto aj
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = m1
	if m1 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
aj:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cI
	m2 = 5
	HS = m.G1
	HT = *(*int32)(unsafe.Add(a, uint32(HS)+uint32(_consts[18])))
	f5 = Fn255(m, HT, cI, cI)
	a = m.M
	if f5 == cI {
		u = cI
		v = m2
		w = ae
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f5
	m3 = m.G1
	HU = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[1])))
	HV = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[18])))
	HW = m.Env.PyDict_SetItem(m, HU, HV, f5)
	a = m.M
	if HW < 0 {
		k = m2
		l = ae
		goto b
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	m4 = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < m4 {
		goto ak
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = m5
	if m5 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
ak:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cJ
	m6 = 6
	HX = m.G1
	HY = *(*int32)(unsafe.Add(a, uint32(HX)+uint32(_consts[19])))
	f7 = Fn255(m, HY, cJ, cJ)
	a = m.M
	if f7 == cJ {
		u = cJ
		v = m6
		w = ae
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f7
	eG = 0
	m7 = m.G1
	HZ = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[1])))
	H0 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[19])))
	H1 = m.Env.PyDict_SetItem(m, HZ, H0, f7)
	a = m.M
	if H1 < eG {
		c = eG
		d = eG
		e = eG
		f = m6
		g = ae
		goto a
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	m8 = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < m8 {
		goto al
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = m9
	if m9 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
al:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f9
	na = m.G1
	H2 = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H2
	eH = 1
	nb = 8
	H3 = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[21])))
	ga = Fn255(m, H3, b+96, eH)
	a = m.M
	if ga == f9 {
		u = f9
		v = nb
		w = eH
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ga
	H4 = Fn256(m, ga)
	a = m.M
	if H4 < 0 {
		k = nb
		l = eH
		goto b
	}
	gb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	nc = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < nc {
		goto am
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = nd
	if nd != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
am:
	ne = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ne
	af = m.G1
	H5 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H5
	H6 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H6
	H7 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H7
	H8 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H8
	H9 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = H9
	agD = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = agD
	agE = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = agE
	Ia = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Ia
	Ib = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[21])))
	nf = Fn255(m, Ib, b+96, 10)
	a = m.M
	if nf == 0 {
		C = ne
		D = 9
		E = eH
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = nf
	aE = m.G1
	Ic = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Ic
	Id = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Id
	Ie = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Ie
	If = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = If
	Ig = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Ig
	agF = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = agF
	agG = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = agG
	Ih = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Ih
	ng = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ng
	nh = 9
	ni = ng
eX:
	Ii = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Ij = *(*int32)(unsafe.Add(a, uint32(b+96+ni<<2)))
	bk = Fn257(m, Ii, Ij)
	a = m.M
	if bk == 0 {
		lB = nh
		goto an
	}
	Ik = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(Ik)+uint32(_consts[1])))
	nk = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if nk != 0 {
		goto eY
	}
	Il = m.G1
	Im = *(*int32)(unsafe.Add(a, uint32(Il)+uint32(_consts[30])))
	In = m.Env.PyDict_SetItem(m, nj, Im, bk)
	a = m.M
	if 0 <= In {
		goto ao
	}
	lB = 10
an:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk
	C = 0
	D = lB
	E = 1
	goto g
eZ:
	np = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = np
	gc = *(*int32)(unsafe.Add(a, uint32(b)+92))
	nq = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < nq {
		goto ap
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = nr
	if nr != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
ap:
	ns = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ns
	nt = m.G1
	Iq = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Iq
	eI = 1
	gd = 22
	Ir = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[32])))
	ge = Fn255(m, Ir, b+96, eI)
	a = m.M
	if ge == ns {
		u = np
		v = gd
		w = eI
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ge
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gf
	Is = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(Is)+uint32(_consts[31])))
	cj = Fn257(m, ge, nu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cj
	if cj == gf {
		u = gf
		v = gd
		w = eI
		goto d
	}
	eJ = 0
	It = m.G1
	Iu = *(*int32)(unsafe.Add(a, uint32(It)+uint32(_consts[1])))
	Iv = m.Env.PyDict_SetItem(m, Iu, nu, cj)
	a = m.M
	if Iv < eJ {
		c = eJ
		d = eJ
		e = eJ
		f = gd
		g = eI
		goto a
	}
	nv = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < nv {
		goto aq
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = nw
	if nw != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aq:
	nx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nx
	gg = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ny = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < ny {
		goto ar
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = nz
	if nz != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ab = m.G1
	Iw = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Iw
	agH = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = agH
	Ix = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Ix
	Iy = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Iy
	Iz = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Iz
	IA = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = IA
	IB = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = IB
	IC = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = IC
	ID = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ID
	IE = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = IE
	nA = Fn258(m, b+96, 11)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = nA
	if nA != 0 {
		goto e0
	}
	Z = nx
	aa = 24
j:
	FJ = Z
	FK = aa
	FL = 1
e1:
	FM = 0
	ago = *(*int32)(unsafe.Add(a, uint32(b)+84))
	az = FM
	U = b
	aA = FM
	aB = FJ
	cy = FK
	aC = ago
	cz = FL
	goto t
ao:
	nl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < nl {
		goto as
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = nm
	if nm != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
as:
	nn = *(*int32)(unsafe.Add(a, uint32(b)+88))
	no = nn + 1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = no
	if nn < 9 {
		ni = no
		goto eX
	}
	goto eZ
eY:
	Io = *(*int32)(unsafe.Add(a, uint32(b+96+nk<<2)))
	Ip = m.Env.PyDict_SetItem(m, nj, Io, bk)
	a = m.M
	if Ip < 0 {
		lB = nh
		goto an
	}
	goto ao
e0:
	IF = m.G1
	IG = *(*int32)(unsafe.Add(a, uint32(IF)+uint32(_consts[30])))
	ck = Fn259(m, IG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ck
	bl = 1
	gh = 0
	nB = 26
	if ck == gh {
		u = gh
		v = nB
		w = bl
		goto d
	}
	IH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	nC = m.Env.PyNumber_Add(m, IH, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = nC
	if nC == 0 {
		FF = gh
		FG = nB
		FH = bl
		goto at
	}
	gi = *(*int32)(unsafe.Add(a, uint32(b)+92))
	nD = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < nD {
		goto au
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = nE
	if nE != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
au:
	nF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = nF
	nG = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < nG {
		goto av
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = nH
	if nH != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
av:
	nI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nI
	nJ = m.G1
	II = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[1])))
	IJ = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[22])))
	IK = *(*int32)(unsafe.Add(a, uint32(b)+80))
	IL = m.Env.PyDict_SetItem(m, II, IJ, IK)
	a = m.M
	if nI <= IL {
		goto e2
	}
	C = nF
	D = 24
	E = bl
	goto g
at:
	FI = 0
	c = FI
	d = FF
	e = FI
	f = FG
	g = FH
	goto a
e2:
	gj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	nK = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < nK {
		goto aw
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = nL
	if nL != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
aw:
	nM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = nM
	nN = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[30])))
	gk = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[0])))
	IM = *(*int32)(unsafe.Add(a, uint32(gk)+4))
	nP = *(*int32)(unsafe.Add(a, uint32(IM)+76))
	if nP == nM {
		goto e3
	}
	IN = m.T0[nP].(func(*base.Module, int32, int32, int32) int32)(m, gk, nO, 0)
	a = m.M
	nQ = IN
e4:
	eK = 0
	if eK <= nQ {
		goto e5
	}
	C = eK
	D = 27
	E = bl
	goto g
e3:
	IO = m.Env.PyObject_SetAttr(m, gk, nO, int32(0))
	a = m.M
	nQ = IO
	goto e4
e5:
	IP = m.G1
	IQ = *(*int32)(unsafe.Add(a, uint32(IP)+uint32(_consts[17])))
	cK = Fn259(m, IQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cK
	gl = 29
	if cK == 0 {
		C = eK
		D = gl
		E = bl
		goto g
	}
	IR = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(IR)+uint32(_consts[43])))
	IS = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	nS = *(*int32)(unsafe.Add(a, uint32(IS)+72))
	if nS == 0 {
		goto e6
	}
	IT = m.T0[nS].(func(*base.Module, int32, int32) int32)(m, cK, nR)
	a = m.M
	bm = IT
e7:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bm
	if bm == 0 {
		C = eK
		D = gl
		E = bl
		goto g
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b)+80))
	nT = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < nT {
		goto ax
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = nU
	if nU != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
ax:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cL
	IV = m.G1
	IW = *(*int32)(unsafe.Add(a, uint32(IV)+uint32(_consts[17])))
	cM = Fn259(m, IW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cM
	if cM == cL {
		c = cL
		d = cL
		e = cL
		f = gl
		g = bl
		goto a
	}
	IX = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(IX)+uint32(_consts[44])))
	IY = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	nW = *(*int32)(unsafe.Add(a, uint32(IY)+72))
	if nW == 0 {
		goto e8
	}
	IZ = m.T0[nW].(func(*base.Module, int32, int32) int32)(m, cM, nV)
	a = m.M
	gn = IZ
e9:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gn
	if gn != 0 {
		goto fa
	}
	Z = 0
	aa = 29
	goto j
e6:
	IU = m.Env.PyObject_GetAttr(m, cK, nR)
	a = m.M
	bm = IU
	goto e7
e8:
	I0 = m.Env.PyObject_GetAttr(m, cM, nV)
	a = m.M
	gn = I0
	goto e9
fa:
	gp = *(*int32)(unsafe.Add(a, uint32(b)+80))
	nX = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < nX {
		goto ay
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = nY
	if nY != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
ay:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eL
	I1 = m.G1
	I2 = *(*int32)(unsafe.Add(a, uint32(I1)+uint32(_consts[17])))
	cN = Fn259(m, I2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cN
	h = 1
	eM = 29
	if cN == eL {
		u = eL
		v = eM
		w = h
		goto d
	}
	I3 = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(I3)+uint32(_consts[45])))
	I4 = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	n0 = *(*int32)(unsafe.Add(a, uint32(I4)+72))
	if n0 == 0 {
		goto fb
	}
	I5 = m.T0[n0].(func(*base.Module, int32, int32) int32)(m, cN, nZ)
	a = m.M
	bn = I5
fc:
	if bn == 0 {
		u = eL
		v = eM
		w = h
		goto d
	}
	gq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	n1 = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < n1 {
		goto az
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = n2
	if n2 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
az:
	n3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n3
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bn
	I7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I7
	n4 = m.G1
	I8 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I8
	I9 = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I9
	Ja = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Ja
	n5 = m.Env.PyTuple_FromArray(m, b+96, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n5
	if n5 != 0 {
		goto fd
	}
	c = 0
	d = n3
	e = bn
	f = eM
	g = h
	goto a
fb:
	I6 = m.Env.PyObject_GetAttr(m, cN, nZ)
	a = m.M
	bn = I6
	goto fc
fd:
	n6 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < n6 {
		goto aA
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = n7
	if n7 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	gr = *(*int32)(unsafe.Add(a, uint32(b)+92))
	n8 = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < n8 {
		goto aB
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = n9
	if n9 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	oa = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < oa {
		goto aC
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ob
	if ob != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aC:
	oc = m.G1
	Jb = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[1])))
	Jc = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[48])))
	Jd = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Je = m.Env.PyDict_SetItem(m, Jb, Jc, Jd)
	a = m.M
	if Je < 0 {
		k = eM
		l = h
		goto b
	}
	gs = *(*int32)(unsafe.Add(a, uint32(b)+80))
	od = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < od {
		goto aD
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = oe
	if oe != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
aD:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eN
	Jf = m.G1
	Jg = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[49])))
	cO = Fn259(m, Jg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cO
	gt = 32
	if cO == eN {
		u = eN
		v = gt
		w = h
		goto d
	}
	of = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	Jh = m.G9
	Ji = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(Ji)+uint32(_consts[50])))
	if of == Jh {
		goto fe
	}
	Jj = m.G10
	if of != Jj {
		goto ff
	}
fe:
	Jk = Fn260(m, cO, og)
	a = m.M
	bo = Jk
fg:
	if bo == 0 {
		u = eN
		v = gt
		w = h
		goto d
	}
	gu = *(*int32)(unsafe.Add(a, uint32(b)+80))
	oh = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < oh {
		goto aE
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = oi
	if oi != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
aE:
	oj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = oj
	ok = m.G1
	Jm = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[1])))
	Jn = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[50])))
	Jo = m.Env.PyDict_SetItem(m, Jm, Jn, bo)
	a = m.M
	if oj <= Jo {
		goto fh
	}
	ol = 0
	c = ol
	d = ol
	e = bo
	f = gt
	g = h
	goto a
ff:
	Jl = m.Env.PyObject_GetItem(m, cO, og)
	a = m.M
	bo = Jl
	goto fg
fh:
	om = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < om {
		goto aF
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = on
	if on != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aF:
	gv = 0
	gw = 34
	Jp = m.G1
	Jq = *(*int32)(unsafe.Add(a, uint32(Jp)+uint32(_consts[49])))
	aF = Fn259(m, Jq)
	a = m.M
	if aF == gv {
		u = gv
		v = gw
		w = h
		goto d
	}
	oo = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	Jr = m.G9
	Js = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(Js)+uint32(_consts[51])))
	if oo == Jr {
		goto fi
	}
	Jt = m.G10
	if oo != Jt {
		goto fj
	}
fi:
	Ju = Fn260(m, aF, op)
	a = m.M
	gx = Ju
fk:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gx
	if gx != 0 {
		goto fl
	}
	c = 0
	d = gv
	e = aF
	f = gw
	g = h
	goto a
fj:
	Jv = m.Env.PyObject_GetItem(m, aF, op)
	a = m.M
	gx = Jv
	goto fk
fl:
	oq = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < oq {
		goto aG
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = or
	if or != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aG:
	os = m.G1
	Jw = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[1])))
	Jx = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[51])))
	Jy = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Jz = m.Env.PyDict_SetItem(m, Jw, Jx, Jy)
	a = m.M
	if Jz < 0 {
		k = gw
		l = h
		goto b
	}
	gy = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ot = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < ot {
		goto aH
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = ou
	if ou != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
aH:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cP
	gz = m.G1
	JA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[1])))
	JB = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[52])))
	JC = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[53])))
	JD = m.Env.PyDict_SetItem(m, JA, JB, JC)
	a = m.M
	if !(cP <= JD) {
		C = cP
		D = 35
		E = h
		goto g
	}
	JE = m.G1
	JF = *(*int32)(unsafe.Add(a, uint32(JE)+uint32(_consts[49])))
	cQ = Fn259(m, JF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cQ
	gA = 37
	if cQ == 0 {
		C = cP
		D = gA
		E = h
		goto g
	}
	ov = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	JG = m.G9
	JH = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(JH)+uint32(_consts[54])))
	if ov == JG {
		goto fm
	}
	JI = m.G10
	if ov != JI {
		goto fn
	}
fm:
	JJ = Fn260(m, cQ, ow)
	a = m.M
	bp = JJ
fo:
	if bp == 0 {
		C = cP
		D = gA
		E = h
		goto g
	}
	gB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ox = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < ox {
		goto aI
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = oy
	if oy != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
aI:
	oz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = oz
	oA = m.G1
	JL = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[1])))
	JM = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[54])))
	JN = m.Env.PyDict_SetItem(m, JL, JM, bp)
	a = m.M
	if oz <= JN {
		goto fp
	}
	oB = 0
	c = oB
	d = oB
	e = bp
	f = gA
	g = h
	goto a
fn:
	JK = m.Env.PyObject_GetItem(m, cQ, ow)
	a = m.M
	bp = JK
	goto fo
fp:
	oC = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < oC {
		goto aJ
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = oD
	if oD != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aJ:
	gC = 0
	gD = 38
	JO = m.G1
	JP = *(*int32)(unsafe.Add(a, uint32(JO)+uint32(_consts[49])))
	aG = Fn259(m, JP)
	a = m.M
	if aG == gC {
		u = gC
		v = gD
		w = h
		goto d
	}
	oE = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	JQ = m.G9
	JR = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(JR)+uint32(_consts[55])))
	if oE == JQ {
		goto fq
	}
	JS = m.G10
	if oE != JS {
		goto fr
	}
fq:
	JT = Fn260(m, aG, oF)
	a = m.M
	gE = JT
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gE
	if gE != 0 {
		goto ft
	}
	c = 0
	d = gC
	e = aG
	f = gD
	g = h
	goto a
fr:
	JU = m.Env.PyObject_GetItem(m, aG, oF)
	a = m.M
	gE = JU
	goto fs
ft:
	oG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < oG {
		goto aK
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = oH
	if oH != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aK:
	oI = m.G1
	JV = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[1])))
	JW = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[55])))
	JX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	JY = m.Env.PyDict_SetItem(m, JV, JW, JX)
	a = m.M
	if JY < 0 {
		k = gD
		l = h
		goto b
	}
	gF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	oJ = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < oJ {
		goto aL
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = oK
	if oK != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
aL:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eO
	JZ = m.G1
	J0 = *(*int32)(unsafe.Add(a, uint32(JZ)+uint32(_consts[49])))
	cR = Fn259(m, J0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cR
	gG = 39
	if cR == eO {
		u = eO
		v = gG
		w = h
		goto d
	}
	oL = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	J1 = m.G9
	J2 = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(J2)+uint32(_consts[56])))
	if oL == J1 {
		goto fu
	}
	J3 = m.G10
	if oL != J3 {
		goto fv
	}
fu:
	J4 = Fn260(m, cR, oM)
	a = m.M
	bq = J4
fw:
	if bq == 0 {
		u = eO
		v = gG
		w = h
		goto d
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	oN = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < oN {
		goto aM
	}
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = oO
	if oO != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
aM:
	oP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = oP
	oQ = m.G1
	J6 = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[1])))
	J7 = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[56])))
	J8 = m.Env.PyDict_SetItem(m, J6, J7, bq)
	a = m.M
	if oP <= J8 {
		goto fx
	}
	oR = 0
	c = oR
	d = oR
	e = bq
	f = gG
	g = h
	goto a
fv:
	J5 = m.Env.PyObject_GetItem(m, cR, oM)
	a = m.M
	bq = J5
	goto fw
fx:
	oS = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < oS {
		goto aN
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = oT
	if oT != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aN:
	gI = 0
	gJ = 40
	J9 = m.G1
	Ka = *(*int32)(unsafe.Add(a, uint32(J9)+uint32(_consts[49])))
	aH = Fn259(m, Ka)
	a = m.M
	if aH == gI {
		u = gI
		v = gJ
		w = h
		goto d
	}
	oU = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	Kb = m.G9
	Kc = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(Kc)+uint32(_consts[57])))
	if oU == Kb {
		goto fy
	}
	Kd = m.G10
	if oU != Kd {
		goto fz
	}
fy:
	Ke = Fn260(m, aH, oV)
	a = m.M
	gK = Ke
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gK
	if gK != 0 {
		goto fB
	}
	c = 0
	d = gI
	e = aH
	f = gJ
	g = h
	goto a
fz:
	Kf = m.Env.PyObject_GetItem(m, aH, oV)
	a = m.M
	gK = Kf
	goto fA
fB:
	oW = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < oW {
		goto aO
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = oX
	if oX != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aO:
	oY = m.G1
	Kg = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[1])))
	Kh = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[57])))
	Ki = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Kj = m.Env.PyDict_SetItem(m, Kg, Kh, Ki)
	a = m.M
	if Kj < 0 {
		k = gJ
		l = h
		goto b
	}
	gL = *(*int32)(unsafe.Add(a, uint32(b)+80))
	oZ = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < oZ {
		goto aP
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(gL))) = o0
	if o0 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
aP:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eP
	Kk = m.G1
	Kl = *(*int32)(unsafe.Add(a, uint32(Kk)+uint32(_consts[49])))
	cS = Fn259(m, Kl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cS
	gM = 41
	if cS == eP {
		u = eP
		v = gM
		w = h
		goto d
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	Km = m.G9
	Kn = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(Kn)+uint32(_consts[58])))
	if o1 == Km {
		goto fC
	}
	Ko = m.G10
	if o1 != Ko {
		goto fD
	}
fC:
	Kp = Fn260(m, cS, o2)
	a = m.M
	br = Kp
fE:
	if br == 0 {
		u = eP
		v = gM
		w = h
		goto d
	}
	gN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	o3 = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < o3 {
		goto aQ
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(gN))) = o4
	if o4 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
aQ:
	o5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o5
	o6 = m.G1
	Kr = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[1])))
	Ks = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[58])))
	Kt = m.Env.PyDict_SetItem(m, Kr, Ks, br)
	a = m.M
	if o5 <= Kt {
		goto fF
	}
	o7 = 0
	c = o7
	d = o7
	e = br
	f = gM
	g = h
	goto a
fD:
	Kq = m.Env.PyObject_GetItem(m, cS, o2)
	a = m.M
	br = Kq
	goto fE
fF:
	o8 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < o8 {
		goto aR
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = o9
	if o9 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aR:
	gO = 0
	gP = 42
	Ku = m.G1
	Kv = *(*int32)(unsafe.Add(a, uint32(Ku)+uint32(_consts[49])))
	aI = Fn259(m, Kv)
	a = m.M
	if aI == gO {
		u = gO
		v = gP
		w = h
		goto d
	}
	pa = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	Kw = m.G9
	Kx = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(Kx)+uint32(_consts[59])))
	if pa == Kw {
		goto fG
	}
	Ky = m.G10
	if pa != Ky {
		goto fH
	}
fG:
	Kz = Fn260(m, aI, pb)
	a = m.M
	gQ = Kz
fI:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gQ
	if gQ != 0 {
		goto fJ
	}
	c = 0
	d = gO
	e = aI
	f = gP
	g = h
	goto a
fH:
	KA = m.Env.PyObject_GetItem(m, aI, pb)
	a = m.M
	gQ = KA
	goto fI
fJ:
	pc = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < pc {
		goto aS
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = pd
	if pd != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aS:
	pe = m.G1
	KB = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[1])))
	KC = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[59])))
	KD = *(*int32)(unsafe.Add(a, uint32(b)+80))
	KE = m.Env.PyDict_SetItem(m, KB, KC, KD)
	a = m.M
	if KE < 0 {
		k = gP
		l = h
		goto b
	}
	gR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	pf = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < pf {
		goto aT
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = pg
	if pg != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, gR)
	a = m.M
aT:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eQ
	KF = m.G1
	KG = *(*int32)(unsafe.Add(a, uint32(KF)+uint32(_consts[49])))
	cT = Fn259(m, KG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cT
	gS = 43
	if cT == eQ {
		u = eQ
		v = gS
		w = h
		goto d
	}
	ph = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	KH = m.G9
	KI = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(KI)+uint32(_consts[60])))
	if ph == KH {
		goto fK
	}
	KJ = m.G10
	if ph != KJ {
		goto fL
	}
fK:
	KK = Fn260(m, cT, pi)
	a = m.M
	bs = KK
fM:
	if bs == 0 {
		u = eQ
		v = gS
		w = h
		goto d
	}
	gT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	pj = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < pj {
		goto aU
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = pk
	if pk != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
aU:
	pl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = pl
	pm = m.G1
	KM = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[1])))
	KN = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[60])))
	KO = m.Env.PyDict_SetItem(m, KM, KN, bs)
	a = m.M
	if pl <= KO {
		goto fN
	}
	pn = 0
	c = pn
	d = pn
	e = bs
	f = gS
	g = h
	goto a
fL:
	KL = m.Env.PyObject_GetItem(m, cT, pi)
	a = m.M
	bs = KL
	goto fM
fN:
	po = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < po {
		goto aV
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = pp
	if pp != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aV:
	gU = 0
	gV = 44
	KP = m.G1
	KQ = *(*int32)(unsafe.Add(a, uint32(KP)+uint32(_consts[49])))
	aJ = Fn259(m, KQ)
	a = m.M
	if aJ == gU {
		u = gU
		v = gV
		w = h
		goto d
	}
	pq = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	KR = m.G9
	KS = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(KS)+uint32(_consts[61])))
	if pq == KR {
		goto fO
	}
	KT = m.G10
	if pq != KT {
		goto fP
	}
fO:
	KU = Fn260(m, aJ, pr)
	a = m.M
	gW = KU
fQ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gW
	if gW != 0 {
		goto fR
	}
	c = 0
	d = gU
	e = aJ
	f = gV
	g = h
	goto a
fP:
	KV = m.Env.PyObject_GetItem(m, aJ, pr)
	a = m.M
	gW = KV
	goto fQ
fR:
	ps = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ps {
		goto aW
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = pt
	if pt != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aW:
	pu = m.G1
	KW = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[1])))
	KX = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[61])))
	KY = *(*int32)(unsafe.Add(a, uint32(b)+80))
	KZ = m.Env.PyDict_SetItem(m, KW, KX, KY)
	a = m.M
	if KZ < 0 {
		k = gV
		l = h
		goto b
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	pv = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < pv {
		goto aX
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = pw
	if pw != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
aX:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eR
	K0 = m.G1
	K1 = *(*int32)(unsafe.Add(a, uint32(K0)+uint32(_consts[49])))
	cU = Fn259(m, K1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cU
	gY = 45
	if cU == eR {
		u = eR
		v = gY
		w = h
		goto d
	}
	px = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	K2 = m.G9
	K3 = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(K3)+uint32(_consts[62])))
	if px == K2 {
		goto fS
	}
	K4 = m.G10
	if px != K4 {
		goto fT
	}
fS:
	K5 = Fn260(m, cU, py)
	a = m.M
	bt = K5
fU:
	if bt == 0 {
		u = eR
		v = gY
		w = h
		goto d
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	pz = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < pz {
		goto aY
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(gZ))) = pA
	if pA != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, gZ)
	a = m.M
aY:
	pB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = pB
	pC = m.G1
	K7 = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[1])))
	K8 = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[62])))
	K9 = m.Env.PyDict_SetItem(m, K7, K8, bt)
	a = m.M
	if pB <= K9 {
		goto fV
	}
	pD = 0
	c = pD
	d = pD
	e = bt
	f = gY
	g = h
	goto a
fT:
	K6 = m.Env.PyObject_GetItem(m, cU, py)
	a = m.M
	bt = K6
	goto fU
fV:
	pE = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < pE {
		goto aZ
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = pF
	if pF != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aZ:
	g0 = 0
	g1 = 46
	La = m.G1
	Lb = *(*int32)(unsafe.Add(a, uint32(La)+uint32(_consts[49])))
	aK = Fn259(m, Lb)
	a = m.M
	if aK == g0 {
		u = g0
		v = g1
		w = h
		goto d
	}
	pG = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	Lc = m.G9
	Ld = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(Ld)+uint32(_consts[63])))
	if pG == Lc {
		goto fW
	}
	Le = m.G10
	if pG != Le {
		goto fX
	}
fW:
	Lf = Fn260(m, aK, pH)
	a = m.M
	g2 = Lf
fY:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g2
	if g2 != 0 {
		goto fZ
	}
	c = 0
	d = g0
	e = aK
	f = g1
	g = h
	goto a
fX:
	Lg = m.Env.PyObject_GetItem(m, aK, pH)
	a = m.M
	g2 = Lg
	goto fY
fZ:
	pI = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < pI {
		goto a0
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = pJ
	if pJ != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
a0:
	pK = m.G1
	Lh = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[1])))
	Li = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[63])))
	Lj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Lk = m.Env.PyDict_SetItem(m, Lh, Li, Lj)
	a = m.M
	if Lk < 0 {
		k = g1
		l = h
		goto b
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	pL = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < pL {
		goto a1
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = pM
	if pM != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
a1:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eS
	Ll = m.G1
	Lm = *(*int32)(unsafe.Add(a, uint32(Ll)+uint32(_consts[49])))
	cV = Fn259(m, Lm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cV
	g4 = 47
	if cV == eS {
		z = eS
		A = g4
		B = h
		goto f
	}
	pN = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	Ln = m.G9
	Lo = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(Lo)+uint32(_consts[64])))
	if pN == Ln {
		goto f0
	}
	Lp = m.G10
	if pN != Lp {
		goto f1
	}
f0:
	Lq = Fn260(m, cV, pO)
	a = m.M
	bu = Lq
f2:
	if bu == 0 {
		z = eS
		A = g4
		B = h
		goto f
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	pP = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < pP {
		goto a2
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = pQ
	if pQ != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
a2:
	pR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = pR
	pS = m.G1
	Ls = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[1])))
	Lt = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[64])))
	Lu = m.Env.PyDict_SetItem(m, Ls, Lt, bu)
	a = m.M
	if pR <= Lu {
		goto f3
	}
	pT = 0
	c = pT
	d = pT
	e = bu
	f = g4
	g = h
	goto a
f:
	FE = 0
	c = FE
	d = z
	e = FE
	f = A
	g = B
	goto a
f1:
	Lr = m.Env.PyObject_GetItem(m, cV, pO)
	a = m.M
	bu = Lr
	goto f2
f3:
	pU = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < pU {
		goto a3
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = pV
	if pV != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
a3:
	g6 = 0
	g7 = 48
	Lv = m.G1
	Lw = *(*int32)(unsafe.Add(a, uint32(Lv)+uint32(_consts[49])))
	aL = Fn259(m, Lw)
	a = m.M
	if aL == g6 {
		z = g6
		A = g7
		B = h
		goto f
	}
	pW = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	Lx = m.G9
	Ly = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(Ly)+uint32(_consts[65])))
	if pW == Lx {
		goto f4
	}
	Lz = m.G10
	if pW != Lz {
		goto f5
	}
f4:
	LA = Fn260(m, aL, pX)
	a = m.M
	g8 = LA
f6:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g8
	if g8 != 0 {
		goto f7
	}
	c = 0
	d = g6
	e = aL
	f = g7
	g = h
	goto a
f5:
	LB = m.Env.PyObject_GetItem(m, aL, pX)
	a = m.M
	g8 = LB
	goto f6
f7:
	pY = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < pY {
		goto a4
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = pZ
	if pZ != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a4:
	p0 = m.G1
	LC = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[1])))
	LD = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[65])))
	LE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	LF = m.Env.PyDict_SetItem(m, LC, LD, LE)
	a = m.M
	if LF < 0 {
		k = g7
		l = h
		goto b
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	p1 = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < p1 {
		goto a5
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = p2
	if p2 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
a5:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eT
	LG = m.G1
	LH = *(*int32)(unsafe.Add(a, uint32(LG)+uint32(_consts[49])))
	cW = Fn259(m, LH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cW
	ha = 49
	if cW == eT {
		z = eT
		A = ha
		B = h
		goto f
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	LI = m.G9
	LJ = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(LJ)+uint32(_consts[66])))
	if p3 == LI {
		goto f8
	}
	LK = m.G10
	if p3 != LK {
		goto f9
	}
f8:
	LL = Fn260(m, cW, p4)
	a = m.M
	bv = LL
ga:
	if bv == 0 {
		z = eT
		A = ha
		B = h
		goto f
	}
	hb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	p5 = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < p5 {
		goto a6
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(hb))) = p6
	if p6 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
a6:
	p7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p7
	p8 = m.G1
	LN = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[1])))
	LO = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[66])))
	LP = m.Env.PyDict_SetItem(m, LN, LO, bv)
	a = m.M
	if p7 <= LP {
		goto gb
	}
	p9 = 0
	c = p9
	d = p9
	e = bv
	f = ha
	g = h
	goto a
f9:
	LM = m.Env.PyObject_GetItem(m, cW, p4)
	a = m.M
	bv = LM
	goto ga
gb:
	qa = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < qa {
		goto a7
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = qb
	if qb != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
a7:
	hc = 0
	hd = 50
	LQ = m.G1
	LR = *(*int32)(unsafe.Add(a, uint32(LQ)+uint32(_consts[49])))
	aM = Fn259(m, LR)
	a = m.M
	if aM == hc {
		z = hc
		A = hd
		B = h
		goto f
	}
	qc = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	LS = m.G9
	LT = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(LT)+uint32(_consts[67])))
	if qc == LS {
		goto gc
	}
	LU = m.G10
	if qc != LU {
		goto gd
	}
gc:
	LV = Fn260(m, aM, qd)
	a = m.M
	he = LV
ge:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = he
	if he != 0 {
		goto gf
	}
	c = 0
	d = hc
	e = aM
	f = hd
	g = h
	goto a
gd:
	LW = m.Env.PyObject_GetItem(m, aM, qd)
	a = m.M
	he = LW
	goto ge
gf:
	qe = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < qe {
		goto a8
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = qf
	if qf != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
a8:
	qg = m.G1
	LX = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[1])))
	LY = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[67])))
	LZ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	L0 = m.Env.PyDict_SetItem(m, LX, LY, LZ)
	a = m.M
	if L0 < 0 {
		k = hd
		l = h
		goto b
	}
	hf = *(*int32)(unsafe.Add(a, uint32(b)+80))
	qh = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < qh {
		goto a9
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = qi
	if qi != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
a9:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eU
	L3 = m.G1
	L4 = *(*int32)(unsafe.Add(a, uint32(L3)+uint32(_consts[49])))
	cX = Fn259(m, L4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cX
	hg = 51
	if cX == eU {
		z = eU
		A = hg
		B = h
		goto f
	}
	qj = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	L6 = m.G9
	Ma = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(Ma)+uint32(_consts[68])))
	if qj == L6 {
		goto gg
	}
	Mb = m.G10
	if qj != Mb {
		goto gh
	}
gg:
	Mc = Fn260(m, cX, qk)
	a = m.M
	bw = Mc
gi:
	if bw == 0 {
		z = eU
		A = hg
		B = h
		goto f
	}
	hh = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ql = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < ql {
		goto ba
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = qm
	if qm != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
ba:
	qn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = qn
	qo = m.G1
	Me = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[1])))
	Mf = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[68])))
	Mg = m.Env.PyDict_SetItem(m, Me, Mf, bw)
	a = m.M
	if qn <= Mg {
		goto gj
	}
	qp = 0
	c = qp
	d = qp
	e = bw
	f = hg
	g = h
	goto a
gh:
	Md = m.Env.PyObject_GetItem(m, cX, qk)
	a = m.M
	bw = Md
	goto gi
gj:
	qq = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < qq {
		goto bb
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = qr
	if qr != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bb:
	hi = 0
	hj = 52
	Mh = m.G1
	Mi = *(*int32)(unsafe.Add(a, uint32(Mh)+uint32(_consts[49])))
	aN = Fn259(m, Mi)
	a = m.M
	if aN == hi {
		z = hi
		A = hj
		B = h
		goto f
	}
	qs = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	Mj = m.G9
	Mk = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(Mk)+uint32(_consts[69])))
	if qs == Mj {
		goto gk
	}
	Ml = m.G10
	if qs != Ml {
		goto gl
	}
gk:
	Mm = Fn260(m, aN, qt)
	a = m.M
	hk = Mm
gm:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hk
	if hk != 0 {
		goto gn
	}
	c = 0
	d = hi
	e = aN
	f = hj
	g = h
	goto a
gl:
	Mn = m.Env.PyObject_GetItem(m, aN, qt)
	a = m.M
	hk = Mn
	goto gm
gn:
	qu = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < qu {
		goto bc
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = qv
	if qv != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bc:
	qw = m.G1
	Mo = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[1])))
	Mp = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[69])))
	Mq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Mr = m.Env.PyDict_SetItem(m, Mo, Mp, Mq)
	a = m.M
	if Mr < 0 {
		k = hj
		l = h
		goto b
	}
	hl = *(*int32)(unsafe.Add(a, uint32(b)+80))
	qx = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < qx {
		goto bd
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(hl))) = qy
	if qy != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
bd:
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eV
	Ms = m.G1
	Mt = *(*int32)(unsafe.Add(a, uint32(Ms)+uint32(_consts[49])))
	cY = Fn259(m, Mt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cY
	hm = 53
	if cY == eV {
		z = eV
		A = hm
		B = h
		goto f
	}
	qz = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	Mu = m.G9
	Mv = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(Mv)+uint32(_consts[70])))
	if qz == Mu {
		goto gp
	}
	Mw = m.G10
	if qz != Mw {
		goto gq
	}
gp:
	Mx = Fn260(m, cY, qA)
	a = m.M
	bx = Mx
gr:
	if bx == 0 {
		z = eV
		A = hm
		B = h
		goto f
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b)+80))
	qB = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < qB {
		goto be
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = qC
	if qC != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
be:
	qD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = qD
	qE = m.G1
	Mz = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[1])))
	MA = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[70])))
	MB = m.Env.PyDict_SetItem(m, Mz, MA, bx)
	a = m.M
	if qD <= MB {
		goto gs
	}
	qF = 0
	c = qF
	d = qF
	e = bx
	f = hm
	g = h
	goto a
gq:
	My = m.Env.PyObject_GetItem(m, cY, qA)
	a = m.M
	bx = My
	goto gr
gs:
	qG = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < qG {
		goto bf
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = qH
	if qH != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bf:
	ho = 0
	hp = 54
	MC = m.G1
	MD = *(*int32)(unsafe.Add(a, uint32(MC)+uint32(_consts[49])))
	aO = Fn259(m, MD)
	a = m.M
	if aO == ho {
		z = ho
		A = hp
		B = h
		goto f
	}
	qI = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	ME = m.G9
	MF = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(MF)+uint32(_consts[71])))
	if qI == ME {
		goto gt
	}
	MG = m.G10
	if qI != MG {
		goto gu
	}
gt:
	MH = Fn260(m, aO, qJ)
	a = m.M
	hq = MH
gv:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hq
	if hq != 0 {
		goto gw
	}
	c = 0
	d = ho
	e = aO
	f = hp
	g = h
	goto a
gu:
	MI = m.Env.PyObject_GetItem(m, aO, qJ)
	a = m.M
	hq = MI
	goto gv
gw:
	qK = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < qK {
		goto bg
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = qL
	if qL != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bg:
	qM = m.G1
	MJ = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[1])))
	MK = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[71])))
	ML = *(*int32)(unsafe.Add(a, uint32(b)+80))
	MM = m.Env.PyDict_SetItem(m, MJ, MK, ML)
	a = m.M
	if MM < 0 {
		k = hp
		l = h
		goto b
	}
	hr = *(*int32)(unsafe.Add(a, uint32(b)+80))
	qN = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < qN {
		goto bh
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = qO
	if qO != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
bh:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eW
	MN = m.G1
	MO = *(*int32)(unsafe.Add(a, uint32(MN)+uint32(_consts[49])))
	cZ = Fn259(m, MO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cZ
	hs = 55
	if cZ == eW {
		z = eW
		A = hs
		B = h
		goto f
	}
	qP = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	MP = m.G9
	MQ = m.G1
	qQ = *(*int32)(unsafe.Add(a, uint32(MQ)+uint32(_consts[72])))
	if qP == MP {
		goto gx
	}
	MR = m.G10
	if qP != MR {
		goto gy
	}
gx:
	MS = Fn260(m, cZ, qQ)
	a = m.M
	by = MS
gz:
	if by == 0 {
		z = eW
		A = hs
		B = h
		goto f
	}
	ht = *(*int32)(unsafe.Add(a, uint32(b)+80))
	qR = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < qR {
		goto bi
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(ht))) = qS
	if qS != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ht)
	a = m.M
bi:
	qT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = qT
	qU = m.G1
	MU = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[1])))
	MV = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[72])))
	MW = m.Env.PyDict_SetItem(m, MU, MV, by)
	a = m.M
	if qT <= MW {
		goto gA
	}
	qV = 0
	c = qV
	d = qV
	e = by
	f = hs
	g = h
	goto a
gy:
	MT = m.Env.PyObject_GetItem(m, cZ, qQ)
	a = m.M
	by = MT
	goto gz
gA:
	qW = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < qW {
		goto bj
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = qX
	if qX != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bj:
	hu = 0
	hv = 56
	MX = m.G1
	MY = *(*int32)(unsafe.Add(a, uint32(MX)+uint32(_consts[49])))
	aP = Fn259(m, MY)
	a = m.M
	if aP == hu {
		z = hu
		A = hv
		B = h
		goto f
	}
	qY = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	MZ = m.G9
	M0 = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(M0)+uint32(_consts[73])))
	if qY == MZ {
		goto gB
	}
	M1 = m.G10
	if qY != M1 {
		goto gC
	}
gB:
	M2 = Fn260(m, aP, qZ)
	a = m.M
	hw = M2
gD:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hw
	if hw != 0 {
		goto gE
	}
	c = 0
	d = hu
	e = aP
	f = hv
	g = h
	goto a
gC:
	M3 = m.Env.PyObject_GetItem(m, aP, qZ)
	a = m.M
	hw = M3
	goto gD
gE:
	q0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < q0 {
		goto bk
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = q1
	if q1 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bk:
	q2 = m.G1
	M4 = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[1])))
	M5 = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[73])))
	M6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	M7 = m.Env.PyDict_SetItem(m, M4, M5, M6)
	a = m.M
	if M7 < 0 {
		k = hv
		l = h
		goto b
	}
	hx = *(*int32)(unsafe.Add(a, uint32(b)+80))
	q3 = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < q3 {
		goto bl
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = q4
	if q4 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
bl:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eX
	M8 = m.G1
	M9 = *(*int32)(unsafe.Add(a, uint32(M8)+uint32(_consts[49])))
	c0 = Fn259(m, M9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c0
	hy = 57
	if c0 == eX {
		z = eX
		A = hy
		B = h
		goto f
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	Na = m.G9
	Nb = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(Nb)+uint32(_consts[74])))
	if q5 == Na {
		goto gF
	}
	Nc = m.G10
	if q5 != Nc {
		goto gG
	}
gF:
	Nd = Fn260(m, c0, q6)
	a = m.M
	bz = Nd
gH:
	if bz == 0 {
		z = eX
		A = hy
		B = h
		goto f
	}
	hz = *(*int32)(unsafe.Add(a, uint32(b)+80))
	q7 = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < q7 {
		goto bm
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = q8
	if q8 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, hz)
	a = m.M
bm:
	q9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q9
	ra = m.G1
	Nf = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[1])))
	Ng = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[74])))
	Nh = m.Env.PyDict_SetItem(m, Nf, Ng, bz)
	a = m.M
	if q9 <= Nh {
		goto gI
	}
	rb = 0
	c = rb
	d = rb
	e = bz
	f = hy
	g = h
	goto a
gG:
	Ne = m.Env.PyObject_GetItem(m, c0, q6)
	a = m.M
	bz = Ne
	goto gH
gI:
	rc = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < rc {
		goto bn
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = rd
	if rd != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bn:
	hA = 0
	hB = 59
	Ni = m.G1
	Nj = *(*int32)(unsafe.Add(a, uint32(Ni)+uint32(_consts[49])))
	aQ = Fn259(m, Nj)
	a = m.M
	if aQ == hA {
		z = hA
		A = hB
		B = h
		goto f
	}
	re = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	Nk = m.G9
	Nl = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(Nl)+uint32(_consts[75])))
	if re == Nk {
		goto gJ
	}
	Nm = m.G10
	if re != Nm {
		goto gK
	}
gJ:
	Nn = Fn260(m, aQ, rf)
	a = m.M
	hC = Nn
gL:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hC
	if hC != 0 {
		goto gM
	}
	c = 0
	d = hA
	e = aQ
	f = hB
	g = h
	goto a
gK:
	No = m.Env.PyObject_GetItem(m, aQ, rf)
	a = m.M
	hC = No
	goto gL
gM:
	rg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < rg {
		goto bo
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = rh
	if rh != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bo:
	ri = m.G1
	Np = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[1])))
	Nq = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[75])))
	Nr = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Ns = m.Env.PyDict_SetItem(m, Np, Nq, Nr)
	a = m.M
	if Ns < 0 {
		k = hB
		l = h
		goto b
	}
	hD = *(*int32)(unsafe.Add(a, uint32(b)+80))
	rj = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < rj {
		goto bp
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(hD))) = rk
	if rk != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, hD)
	a = m.M
bp:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eY
	Nt = m.G1
	Nu = *(*int32)(unsafe.Add(a, uint32(Nt)+uint32(_consts[76])))
	c1 = Fn259(m, Nu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c1
	hE = 61
	if c1 == eY {
		z = eY
		A = hE
		B = h
		goto f
	}
	Nv = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	Nw = m.G11
	if Nv != Nw {
		rm = c1
		goto bq
	}
	Nx = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, c1)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Nx == 0 {
		rm = c2
		goto bq
	}
	rl = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < rl {
		bA = c2
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = rl + 1
	bA = c2
br:
	hF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ro = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < ro {
		goto bs
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = rp
	if rp != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
bs:
	rq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = rq
	rr = m.G1
	Ny = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[1])))
	Nz = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[77])))
	NA = m.Env.PyDict_SetItem(m, Ny, Nz, bA)
	a = m.M
	if rq <= NA {
		goto gN
	}
	rs = 0
	c = rs
	d = rs
	e = bA
	f = hE
	g = h
	goto a
bq:
	rn = m.Env.PySequence_List(m, rm)
	a = m.M
	if rn == 0 {
		z = eY
		A = hE
		B = h
		goto f
	}
	bA = rn
	goto br
gN:
	rt = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < rt {
		goto bt
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = ru
	if ru != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bt:
	hG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hG
	NB = m.G1
	NC = *(*int32)(unsafe.Add(a, uint32(NB)+uint32(_consts[49])))
	hH = Fn259(m, NC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hH
	rv = 62
	rw = 1
	if hH == hG {
		FA = hG
		FB = rv
		FC = rw
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hH
	ND = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ND
	hI = 0
	NE = m.G9
	cl = Fn261(m, NE, b+100, -2147483647, hI)
	a = m.M
	NF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn236(m, NF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	rx = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < rx {
		goto bv
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(hJ))) = ry
	if ry != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, hJ)
	a = m.M
bv:
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eZ
	if cl == eZ {
		lq = eZ
		lr = eZ
		ls = hI
		lt = rv
		lu = rw
		goto G
	}
	rz = 0
	rA = m.G1
	NG = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[1])))
	NH = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[78])))
	NI = m.Env.PyDict_SetItem(m, NG, NH, cl)
	a = m.M
	if rz <= NI {
		goto gO
	}
	c = rz
	d = 0
	e = cl
	f = 62
	g = 1
	goto a
bu:
	FD = 0
	agn = *(*int32)(unsafe.Add(a, uint32(b)+84))
	az = FA
	U = b
	aA = FD
	aB = FD
	cy = FB
	aC = agn
	cz = FC
	goto t
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fx
	Fz = 0
	az = Fz
	U = b
	aA = Fz
	aB = bB
	cy = lA
	aC = fx
	cz = 1
	goto t
i:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	Fy = 0
	c = Fy
	d = Fy
	e = bB
	f = R
	g = 1
	goto a
k:
	Fp = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(Fp)+uint32(_consts[13])))
	agk = m.G5
	*(*int32)(unsafe.Add(a, uint32(Fp)+uint32(_consts[13]))) = agk
	Fq = *(*int32)(unsafe.Add(a, uint32(lv)))
	if 1073741823 < Fq {
		goto bw
	}
	Fr = Fq + -1
	*(*int32)(unsafe.Add(a, uint32(lv))) = Fr
	if Fr != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, lv)
	a = m.M
bw:
	Fs = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(Fs)+uint32(_consts[14])))
	agl = m.G5
	*(*int32)(unsafe.Add(a, uint32(Fs)+uint32(_consts[14]))) = agl
	Ft = *(*int32)(unsafe.Add(a, uint32(lw)))
	if 1073741823 < Ft {
		goto bx
	}
	Fu = Ft + -1
	*(*int32)(unsafe.Add(a, uint32(lw))) = Fu
	if Fu != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, lw)
	a = m.M
bx:
	Fv = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(Fv)+uint32(_consts[15])))
	agm = m.G5
	*(*int32)(unsafe.Add(a, uint32(Fv)+uint32(_consts[15]))) = agm
	ly = 1
	lz = 0
	Fw = *(*int32)(unsafe.Add(a, uint32(lx)))
	if Fw <= 1073741823 {
		goto gP
	}
	c = lz
	d = 0
	e = V
	f = Y
	g = ly
	goto a
G:
	agj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	az = lq
	U = b
	aA = lr
	aB = ls
	cy = lt
	aC = agj
	cz = lu
	goto t
gO:
	rB = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < rB {
		goto by
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = rC
	if rC != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
by:
	rD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = rD
	NJ = m.G1
	NK = *(*int32)(unsafe.Add(a, uint32(NJ)+uint32(_consts[29])))
	e0 = Fn259(m, NK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e0
	if e0 == 0 {
		Z = rD
		aa = 63
		goto j
	}
	NL = m.G5
	if e0 != NL {
		goto gQ
	}
	rE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = rE + 21364
	NM = m.G4
	NN = *(*int32)(unsafe.Add(a, uint32(NM)))
	NO = m.Env.PyErr_Format(m, NN, rE+107469, b)
	a = m.M
gR:
	C = 0
	D = 63
	E = 1
	goto g
gS:
	hK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	rG = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < rG {
		goto bz
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(hK))) = rH
	if rH != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, hK)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	NR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	NS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	H = NS
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	hL = 63
	NT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	NU = Fn263(m, bB, NT, b+88, b+80, b+92, NR)
	a = m.M
	switch NU + 1 {
	case 0:
		R = hL
		S = H
		goto i
	case 1:
		goto gT
	default:
	}
	rI = m.G1
	NV = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[1])))
	NW = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[79])))
	NX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	NY = m.Env.PyDict_SetItem(m, NV, NW, NX)
	a = m.M
	if NY < 0 {
		R = hL
		S = H
		goto i
	}
	hM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	rJ = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < rJ {
		goto bA
	}
	rK = rJ + -1
	*(*int32)(unsafe.Add(a, uint32(hM))) = rK
	if rK != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
bA:
	rL = m.G1
	NZ = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[1])))
	N0 = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[80])))
	rM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = rM
	N1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	N2 = m.Env.PyDict_SetItem(m, NZ, N0, N1)
	a = m.M
	if N2 < rM {
		R = hL
		S = H
		goto i
	}
	hN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	rN = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < rN {
		goto bB
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = rO
	if rO != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
bB:
	rP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = rP
	N3 = m.G1
	N4 = *(*int32)(unsafe.Add(a, uint32(N3)+uint32(_consts[7])))
	if N4 == rP {
		goto bC
	}
	N5 = m.G1
	N6 = *(*int32)(unsafe.Add(a, uint32(N5)+uint32(_consts[80])))
	rQ = Fn259(m, N6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = rQ
	if rQ != 0 {
		goto gU
	}
	lA = 65
	fx = H
	goto H
gQ:
	NP = m.G1
	NQ = *(*int32)(unsafe.Add(a, uint32(NP)+uint32(_consts[81])))
	rF = Fn262(m, e0, NQ, b+76, b+72)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = rF
	if rF != 0 {
		goto gS
	}
	goto gR
gT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	sh = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < sh {
		goto bD
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = si
	if si != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bD:
	V = m.Env.PyDict_New(m)
	a = m.M
	if V != 0 {
		goto gV
	}
	Y = 69
	goto k
bC:
	Oc = m.G1
	Od = *(*int32)(unsafe.Add(a, uint32(Oc)+uint32(_consts[79])))
	r0 = Fn259(m, Od)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r0
	if r0 != 0 {
		goto gW
	}
	R = 66
	S = H
	goto i
gU:
	N7 = m.G1
	N8 = *(*int32)(unsafe.Add(a, uint32(N7)+uint32(_consts[77])))
	hO = Fn259(m, N8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hO
	e1 = 65
	if hO == 0 {
		R = e1
		S = H
		goto i
	}
	rR = m.Env.PyObject_Size(m, hO)
	a = m.M
	if rR == -1 {
		R = e1
		S = H
		goto i
	}
	hP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	rS = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < rS {
		goto bE
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = rT
	if rT != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
bE:
	rU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = rU
	hQ = m.Env.PyLong_FromSsize_t(m, rR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hQ
	if hQ == rU {
		R = e1
		S = H
		goto i
	}
	N9 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	rV = Fn264(m, N9, hQ)
	a = m.M
	if rV < 0 {
		R = e1
		S = H
		goto i
	}
	hR = *(*int32)(unsafe.Add(a, uint32(b)+92))
	rW = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < rW {
		goto bF
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(hR))) = rX
	if rX != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, hR)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	hS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	rY = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < rY {
		goto bG
	}
	rZ = rY + -1
	*(*int32)(unsafe.Add(a, uint32(hS))) = rZ
	if rZ != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, hS)
	a = m.M
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	if rV != 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	c3 = 0
	Oa = m.G12
	Ob = *(*int32)(unsafe.Add(a, uint32(Oa)))
	Fn265(m, Ob, c3, c3, c3)
	a = m.M
	c = c3
	d = c3
	e = bB
	f = 65
	g = 1
	goto a
gW:
	Oe = m.G1
	Of = *(*int32)(unsafe.Add(a, uint32(Oe)+uint32(_consts[77])))
	r1 = Fn259(m, Of)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r1
	if r1 == 0 {
		lA = 66
		fx = H
		goto H
	}
	r2 = 66
	Og = m.G1
	Oh = *(*int32)(unsafe.Add(a, uint32(Og)+uint32(_consts[80])))
	cm = Fn259(m, Oh)
	a = m.M
	if cm == 0 {
		R = r2
		S = 0
		goto i
	}
	Oi = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Oj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Ok = m.Env.PyObject_SetItem(m, Oi, cm, Oj)
	a = m.M
	if Ok < 0 {
		R = r2
		S = cm
		goto i
	}
	hT = *(*int32)(unsafe.Add(a, uint32(b)+92))
	r3 = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < r3 {
		goto bH
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = r4
	if r4 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	r5 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < r5 {
		goto bI
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = r6
	if r6 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
bI:
	hU = *(*int32)(unsafe.Add(a, uint32(b)+80))
	r7 = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < r7 {
		goto bJ
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = r8
	if r8 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, hU)
	a = m.M
bJ:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e2
	Ol = m.G1
	Om = *(*int32)(unsafe.Add(a, uint32(Ol)+uint32(_consts[80])))
	r9 = Fn259(m, Om)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r9
	sa = 67
	if r9 == e2 {
		R = sa
		S = e2
		goto i
	}
	On = m.G1
	Oo = *(*int32)(unsafe.Add(a, uint32(On)+uint32(_consts[78])))
	bC = Fn259(m, Oo)
	a = m.M
	if bC == 0 {
		R = sa
		S = e2
		goto i
	}
	Op = m.G1
	Oq = *(*int32)(unsafe.Add(a, uint32(Op)+uint32(_consts[79])))
	hV = Fn259(m, Oq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hV
	if hV == 0 {
		lA = 67
		fx = bC
		goto H
	}
	Or = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Os = m.Env.PyObject_SetItem(m, bC, hV, Or)
	a = m.M
	if !(0 <= Os) {
		R = 67
		S = bC
		goto i
	}
	sb = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < sb {
		goto bK
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = sc
	if sc != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bK:
	hW = *(*int32)(unsafe.Add(a, uint32(b)+92))
	sd = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < sd {
		goto bL
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = se
	if se != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
bL:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e3
	hX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	sf = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < sf {
		H = e3
		goto I
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = sg
	if sg != 0 {
		H = e3
		goto I
	}
	m.Env.X_Py_Dealloc(m, hX)
	a = m.M
	H = e3
	goto I
gV:
	sj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = sj
	Ot = m.G1
	Ou = *(*int32)(unsafe.Add(a, uint32(Ot)+uint32(_consts[82])))
	e4 = Fn259(m, Ou)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e4
	aR = 70
	if e4 == sj {
		Y = aR
		goto k
	}
	Ov = m.G5
	if e4 == Ov {
		sk = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = sk + 21364
		Ow = m.G4
		Ox = *(*int32)(unsafe.Add(a, uint32(Ow)))
		Oy = m.Env.PyErr_Format(m, Ox, sk+107469, b+16)
		a = m.M
		Y = aR
		goto k
	}
	Oz = m.G1
	OA = *(*int32)(unsafe.Add(a, uint32(Oz)+uint32(_consts[81])))
	e5 = Fn262(m, e4, OA, b+88, b+72)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e5
	if e5 == 0 {
		Y = aR
		goto k
	}
	hY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	sl = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < sl {
		goto bM
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(hY))) = sm
	if sm != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, hY)
	a = m.M
bM:
	sn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = sn
	OB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn236(m, OB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = sn
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e5
	OC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	so = e5
gX:
	OD = *(*int32)(unsafe.Add(a, uint32(b)+88))
	OE = Fn263(m, so, OD, b+76, b+84, b+92, OC)
	a = m.M
	switch OE + 1 {
	case 0:
		Y = aR
		goto k
	case 1:
		goto gY
	default:
	}
	sp = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[13])))
	OF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[13]))) = OF
	sq = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < sq {
		goto bN
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = sr
	if sr != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, hZ)
	a = m.M
bN:
	ss = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[14])))
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[14]))) = h1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	st = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < st {
		bD = h1
		goto bO
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = su
	if su != 0 {
		bD = h1
		goto bO
	}
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
	OG = m.G1
	OH = *(*int32)(unsafe.Add(a, uint32(OG)+uint32(_consts[14])))
	bD = OH
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	sv = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	OI = m.G11
	if sv == OI {
		goto gZ
	}
	OJ = m.G13
	if sv != OJ {
		goto g0
	}
gZ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bD
	sw = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < sw {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = sw + 1
g1:
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	OK = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	OL = m.G11
	sx = *(*int32)(unsafe.Add(a, uint32(e6)+8))
	if OK == OL {
		goto g2
	}
	if sx < 1 {
		goto y
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(e6)+16))
	sy = *(*int32)(unsafe.Add(a, uint32(h2)))
	if sy < 1073741824 {
		h6 = h2
		sC = sy
		goto bP
	}
	sE = h2
	sF = 1
g3:
	c4 = sE
	h7 = 1
	h8 = sF
	h9 = 0
bQ:
	sG = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[15]))) = c4
	sH = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < sH {
		ib = c4
		goto bR
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(ia))) = sI
	if sI != 0 {
		ib = c4
		goto bR
	}
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
	OP = m.G1
	OQ = *(*int32)(unsafe.Add(a, uint32(OP)+uint32(_consts[15])))
	ib = OQ
bR:
	OR = m.G1
	OS = *(*int32)(unsafe.Add(a, uint32(OR)+uint32(_consts[13])))
	OT = m.Env.PyDict_SetItem(m, V, ib, OS)
	a = m.M
	if OT != 0 {
		goto g4
	}
	bE = h7
g5:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if h8 == 0 {
		goto g6
	}
	OU = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	OV = m.G11
	sJ = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	if OU != OV {
		goto g7
	}
	if sJ <= bE {
		goto y
	}
	OW = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	ic = *(*int32)(unsafe.Add(a, uint32(OW+bE<<2)))
	sK = *(*int32)(unsafe.Add(a, uint32(ic)))
	if sK < 1073741824 {
		ie = ic
		sM = sK
		goto bS
	}
	ig = ic
bT:
	e7 = ig
	sO = bE + 1
g8:
	sP = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[15]))) = e7
	sQ = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < sQ {
		ii = e7
		goto bU
	}
	sR = sQ + -1
	*(*int32)(unsafe.Add(a, uint32(ih))) = sR
	if sR != 0 {
		ii = e7
		goto bU
	}
	m.Env.X_Py_Dealloc(m, ih)
	a = m.M
	OX = m.G1
	OY = *(*int32)(unsafe.Add(a, uint32(OX)+uint32(_consts[15])))
	ii = OY
bU:
	OZ = m.G1
	O0 = *(*int32)(unsafe.Add(a, uint32(OZ)+uint32(_consts[13])))
	O1 = m.Env.PyDict_SetItem(m, V, ii, O0)
	a = m.M
	if O1 == 0 {
		bE = sO
		goto g5
	}
g4:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	Y = aR
	goto k
J:
	lp = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn = *(*int32)(unsafe.Add(a, uint32(lp)))
	if 1073741823 < Fn {
		goto bV
	}
	Fo = Fn + -1
	*(*int32)(unsafe.Add(a, uint32(lp))) = Fo
	if Fo != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, lp)
	a = m.M
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	agi = *(*int32)(unsafe.Add(a, uint32(b)+80))
	so = agi
	goto gX
bW:
	Fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Fl
	Fm = m.Env.PyErr_Occurred(m)
	a = m.M
	if Fm == Fl {
		goto J
	}
	agf = m.G15
	agg = *(*int32)(unsafe.Add(a, uint32(agf)))
	agh = Fn276(m, Fm, agg)
	a = m.M
	if agh == 0 {
		Y = aR
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto J
gY:
	ij = *(*int32)(unsafe.Add(a, uint32(b)+80))
	sS = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < sS {
		goto bX
	}
	sT = sS + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = sT
	if sT != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
bX:
	sU = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[13])))
	O2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[13]))) = O2
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	sV = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < sV {
		goto bY
	}
	sW = sV + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = sW
	if sW != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
bY:
	sX = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[14])))
	O3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[14]))) = O3
	sY = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < sY {
		goto bZ
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(il))) = sZ
	if sZ != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, il)
	a = m.M
bZ:
	s0 = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[15])))
	O4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[15]))) = O4
	s1 = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < s1 {
		goto b0
	}
	s2 = s1 + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = s2
	if s2 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
b0:
	s3 = 0
	n = 1
	s4 = m.G1
	O5 = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[1])))
	O6 = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[83])))
	O7 = m.Env.PyDict_SetItem(m, O5, O6, V)
	a = m.M
	if s3 <= O7 {
		goto g9
	}
	c = s3
	d = 0
	e = V
	f = 69
	g = n
	goto a
bP:
	sD = 1
	*(*int32)(unsafe.Add(a, uint32(h6))) = sC + sD
	sE = h6
	sF = sD
	goto g3
g2:
	if sx < 1 {
		goto y
	}
	OO = *(*int32)(unsafe.Add(a, uint32(e6)+12))
	h5 = *(*int32)(unsafe.Add(a, uint32(OO)))
	sA = *(*int32)(unsafe.Add(a, uint32(h5)))
	if sA <= 1073741823 {
		h6 = h5
		sC = sA
		goto bP
	}
	sB = 1
	c4 = h5
	h7 = sB
	h8 = sB
	h9 = 0
	goto bQ
g0:
	h3 = m.Env.PyObject_GetIter(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h3
	if h3 == 0 {
		Y = aR
		goto k
	}
	OM = *(*int32)(unsafe.Add(a, uint32(h3)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(OM)+112))
	if h4 == 0 {
		Y = aR
		goto k
	}
	ON = *(*int32)(unsafe.Add(a, uint32(b)+92))
	sz = m.T0[h4].(func(*base.Module, int32) int32)(m, ON)
	a = m.M
	if sz == 0 {
		goto bW
	}
	c4 = sz
	h7 = -1
	h8 = 0
	h9 = h4
	goto bQ
g6:
	sN = m.T0[h9].(func(*base.Module, int32) int32)(m, c5)
	a = m.M
	if sN == 0 {
		goto bW
	}
	e7 = sN
	sO = bE
	goto g8
bS:
	*(*int32)(unsafe.Add(a, uint32(ie))) = sM + 1
	ig = ie
	goto bT
g7:
	if sJ <= bE {
		goto y
	}
	id = *(*int32)(unsafe.Add(a, uint32(c5+bE<<2+16)))
	sL = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < sL {
		ig = id
		goto bT
	}
	ie = id
	sM = sL
	goto bS
g9:
	s5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < s5 {
		goto b1
	}
	s6 = s5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = s6
	if s6 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
b1:
	in = 0
	s7 = 73
	c6 = m.G1
	O8 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[84])))
	O9 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[34])))
	Pa = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[1])))
	Pb = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[85])))
	bF = Fn266(m, c6+707808, in, O8, O9, Pa, Pb)
	a = m.M
	if bF == in {
		z = in
		A = s7
		B = n
		goto f
	}
	Pc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bF)
	a = m.M
	s8 = m.G1
	Pd = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[1])))
	Pe = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[84])))
	Pf = m.Env.PyDict_SetItem(m, Pd, Pe, bF)
	a = m.M
	if !(0 <= Pf) {
		s9 = 0
		c = s9
		d = s9
		e = bF
		f = s7
		g = n
		goto a
	}
	ta = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ta {
		goto b2
	}
	tb = ta + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = tb
	if tb != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
b2:
	ag = 86
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		av = ag
		aw = n
		goto l
	}
	tc = 0
	Pg = m.G1
	Ph = *(*int32)(unsafe.Add(a, uint32(Pg)+uint32(_consts[86])))
	Pi = m.G5
	Pj = m.Env.PyDict_SetItem(m, F, Ph, Pi)
	a = m.M
	if tc <= Pj {
		goto ha
	}
	c = 0
	d = tc
	e = F
	f = ag
	g = n
	goto a
l:
	C = 0
	D = av
	E = aw
	goto g
ha:
	td = 0
	Pk = m.G1
	Pl = *(*int32)(unsafe.Add(a, uint32(Pk)+uint32(_consts[87])))
	Pm = m.G5
	Pn = m.Env.PyDict_SetItem(m, F, Pl, Pm)
	a = m.M
	if !(td <= Pn) {
		c = 0
		d = td
		e = F
		f = ag
		g = n
		goto a
	}
	te = 0
	Po = m.G1
	Pp = *(*int32)(unsafe.Add(a, uint32(Po)+uint32(_consts[88])))
	Pq = m.G14
	Pr = m.Env.PyDict_SetItem(m, F, Pp, Pq)
	a = m.M
	if !(te <= Pr) {
		c = 0
		d = te
		e = F
		f = ag
		g = n
		goto a
	}
	tf = 0
	Ps = m.G1
	Pt = *(*int32)(unsafe.Add(a, uint32(Ps)+uint32(_consts[89])))
	Pu = m.G14
	Pv = m.Env.PyDict_SetItem(m, F, Pt, Pu)
	a = m.M
	if !(tf <= Pv) {
		c = 0
		d = tf
		e = F
		f = ag
		g = n
		goto a
	}
	tg = 0
	Pw = m.G1
	Px = *(*int32)(unsafe.Add(a, uint32(Pw)+uint32(_consts[90])))
	Py = m.G14
	Pz = m.Env.PyDict_SetItem(m, F, Px, Py)
	a = m.M
	if !(tg <= Pz) {
		c = 0
		d = tg
		e = F
		f = ag
		g = n
		goto a
	}
	th = 0
	PA = m.G1
	PB = *(*int32)(unsafe.Add(a, uint32(PA)+uint32(_consts[91])))
	PC = m.G14
	PD = m.Env.PyDict_SetItem(m, F, PB, PC)
	a = m.M
	if !(th <= PD) {
		c = 0
		d = th
		e = F
		f = ag
		g = n
		goto a
	}
	ti = 0
	e8 = m.G1
	tj = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[34])))
	PE = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[1])))
	PF = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[92])))
	io = Fn266(m, e8+707824, ti, tj, tj, PE, PF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = io
	if io == 0 {
		c = 0
		d = ti
		e = F
		f = ag
		g = n
		goto a
	}
	PG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, io)
	a = m.M
	PH = m.G1
	tk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ip = *(*int32)(unsafe.Add(a, uint32(PH)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(tk)+64)) = ip
	tl = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < tl {
		tm = tk
		goto hb
	}
	*(*int32)(unsafe.Add(a, uint32(ip))) = tl + 1
	PI = *(*int32)(unsafe.Add(a, uint32(b)+80))
	tm = PI
hb:
	*(*int32)(unsafe.Add(a, uint32(tm)+68)) = F
	c7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c7 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = c7 + 1
	if c7 == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = c7
	if c7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	tn = m.G1
	PJ = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[1])))
	PK = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[34])))
	PL = *(*int32)(unsafe.Add(a, uint32(b)+80))
	PM = m.Env.PyDict_SetItem(m, PJ, PK, PL)
	a = m.M
	if PM < 0 {
		k = ag
		l = n
		goto b
	}
	iq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	to = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < to {
		goto b3
	}
	tp = to + -1
	*(*int32)(unsafe.Add(a, uint32(iq))) = tp
	if tp != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, iq)
	a = m.M
b3:
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ir
	is = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = is
	aS = 140
	if is == ir {
		z = ir
		A = aS
		B = n
		goto f
	}
	tq = 0
	PN = m.G1
	PO = *(*int32)(unsafe.Add(a, uint32(PN)+uint32(_consts[86])))
	PP = m.G5
	PQ = m.Env.PyDict_SetItem(m, is, PO, PP)
	a = m.M
	if PQ < tq {
		z = tq
		A = aS
		B = n
		goto f
	}
	PR = m.G1
	tr = 0
	PS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	PT = *(*int32)(unsafe.Add(a, uint32(PR)+uint32(_consts[88])))
	PU = m.G14
	PV = m.Env.PyDict_SetItem(m, PS, PT, PU)
	a = m.M
	if PV < tr {
		z = tr
		A = aS
		B = n
		goto f
	}
	PW = m.G1
	ts = 0
	PX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	PY = *(*int32)(unsafe.Add(a, uint32(PW)+uint32(_consts[89])))
	PZ = m.G14
	P0 = m.Env.PyDict_SetItem(m, PX, PY, PZ)
	a = m.M
	if P0 < ts {
		z = ts
		A = aS
		B = n
		goto f
	}
	P1 = m.G1
	tt = 0
	P2 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	P3 = *(*int32)(unsafe.Add(a, uint32(P1)+uint32(_consts[90])))
	P4 = m.G14
	P5 = m.Env.PyDict_SetItem(m, P2, P3, P4)
	a = m.M
	if P5 < tt {
		z = tt
		A = aS
		B = n
		goto f
	}
	P6 = m.G1
	tu = 0
	P7 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	P8 = *(*int32)(unsafe.Add(a, uint32(P6)+uint32(_consts[91])))
	P9 = m.G14
	Qa = m.Env.PyDict_SetItem(m, P7, P8, P9)
	a = m.M
	if Qa < tu {
		z = tu
		A = aS
		B = n
		goto f
	}
	it = 0
	c8 = m.G1
	Qb = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[35])))
	Qc = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[34])))
	Qd = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[1])))
	Qe = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[94])))
	ah = Fn266(m, c8+707840, it, Qb, Qc, Qd, Qe)
	a = m.M
	if ah == it {
		z = it
		A = aS
		B = n
		goto f
	}
	Qf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	Qg = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(Qg)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(ah)+64)) = iu
	tv = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < tv {
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(iu))) = tv + 1
hc:
	iv = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(ah)+68)) = iv
	tw = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < tw {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(iv))) = tw + 1
	iw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	tx = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < tx {
		goto L
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(iw))) = ty
	if ty != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, iw)
	a = m.M
L:
	tz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = tz
	tA = m.G1
	Qh = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[1])))
	Qi = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[35])))
	Qj = m.Env.PyDict_SetItem(m, Qh, Qi, ah)
	a = m.M
	if !(tz <= Qj) {
		tB = 0
		c = tB
		d = tB
		e = ah
		f = aS
		g = n
		goto a
	}
	tC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < tC {
		goto b4
	}
	tD = tC + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = tD
	if tD != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
b4:
	L = 157
	y = m.Env.X_PyDict_NewPresized(m, int32(12))
	a = m.M
	if y == 0 {
		av = L
		aw = n
		goto l
	}
	tE = 0
	tF = m.G1
	Qk = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[95])))
	Ql = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[96])))
	Qm = m.Env.PyDict_SetItem(m, y, Qk, Ql)
	a = m.M
	if !(tE <= Qm) {
		c = 0
		d = tE
		e = y
		f = L
		g = n
		goto a
	}
	tG = 0
	tH = m.G1
	Qn = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[97])))
	Qo = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[98])))
	Qp = m.Env.PyDict_SetItem(m, y, Qn, Qo)
	a = m.M
	if !(tG <= Qp) {
		c = 0
		d = tG
		e = y
		f = L
		g = n
		goto a
	}
	tI = m.G1
	Qq = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[99])))
	Qr = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[100])))
	Qs = m.Env.PyDict_SetItem(m, y, Qq, Qr)
	a = m.M
	if Qs < 0 {
		p = y
		q = L
		r = n
		goto c
	}
	tJ = m.G1
	Qt = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[101])))
	Qu = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[102])))
	Qv = m.Env.PyDict_SetItem(m, y, Qt, Qu)
	a = m.M
	if Qv < 0 {
		p = y
		q = L
		r = n
		goto c
	}
	tK = m.G1
	Qw = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[103])))
	Qx = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[104])))
	Qy = m.Env.PyDict_SetItem(m, y, Qw, Qx)
	a = m.M
	if Qy < 0 {
		p = y
		q = L
		r = n
		goto c
	}
	tL = m.G1
	Qz = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[105])))
	QA = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[106])))
	QB = m.Env.PyDict_SetItem(m, y, Qz, QA)
	a = m.M
	if QB < 0 {
		p = y
		q = L
		r = n
		goto c
	}
	tM = m.G1
	QC = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[107])))
	QD = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[108])))
	QE = m.Env.PyDict_SetItem(m, y, QC, QD)
	a = m.M
	if QE < 0 {
		p = y
		q = L
		r = n
		goto c
	}
	tN = m.G1
	QF = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[109])))
	QG = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[110])))
	QH = m.Env.PyDict_SetItem(m, y, QF, QG)
	a = m.M
	if QH < 0 {
		p = y
		q = L
		r = n
		goto c
	}
	tO = m.G1
	QI = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[111])))
	QJ = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[112])))
	QK = m.Env.PyDict_SetItem(m, y, QI, QJ)
	a = m.M
	if QK < 0 {
		p = y
		q = L
		r = n
		goto c
	}
	tP = m.G1
	QL = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[113])))
	QM = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[114])))
	QN = m.Env.PyDict_SetItem(m, y, QL, QM)
	a = m.M
	if QN < 0 {
		p = y
		q = L
		r = n
		goto c
	}
	tQ = m.G1
	QO = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[115])))
	QP = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[116])))
	QQ = m.Env.PyDict_SetItem(m, y, QO, QP)
	a = m.M
	if QQ < 0 {
		p = y
		q = L
		r = n
		goto c
	}
	tR = m.G1
	QR = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[117])))
	QS = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[118])))
	QT = m.Env.PyDict_SetItem(m, y, QR, QS)
	a = m.M
	if QT < 0 {
		lm = y
		ln = L
		lo = n
		goto M
	}
	tS = 0
	tT = m.G1
	QU = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[1])))
	QV = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[119])))
	QW = m.Env.PyDict_SetItem(m, QU, QV, y)
	a = m.M
	if tS <= QW {
		goto hd
	}
	c = tS
	d = 0
	e = y
	f = 156
	g = n
	goto a
c:
	Fk = 0
	c = Fk
	d = Fk
	e = p
	f = q
	g = r
	goto a
M:
	Fj = 0
	c = Fj
	d = Fj
	e = lm
	f = ln
	g = lo
	goto a
hd:
	tU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < tU {
		goto b5
	}
	tV = tU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = tV
	if tV != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
b5:
	ix = 0
	tW = 171
	c9 = m.G1
	QX = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[120])))
	QY = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[34])))
	QZ = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[1])))
	Q0 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[121])))
	bG = Fn266(m, c9+707856, ix, QX, QY, QZ, Q0)
	a = m.M
	if bG == ix {
		p = ix
		q = tW
		r = n
		goto c
	}
	Q1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	tX = m.G1
	Q2 = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[1])))
	Q3 = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[120])))
	Q4 = m.Env.PyDict_SetItem(m, Q2, Q3, bG)
	a = m.M
	if !(0 <= Q4) {
		tY = 0
		c = tY
		d = tY
		e = bG
		f = tW
		g = n
		goto a
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < tZ {
		goto b6
	}
	t0 = tZ + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = t0
	if t0 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
b6:
	e9 = 0
	iy = 185
	iz = m.G1
	Q5 = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[4])))
	t1 = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[122])))
	Q6 = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[34])))
	ac = Fn267(m, e9, Q5, t1, t1, Q6, e9)
	a = m.M
	if ac == e9 {
		p = e9
		q = iy
		r = n
		goto c
	}
	da = m.G1
	Q7 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[123])))
	Q8 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[34])))
	Q9 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[1])))
	Ra = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[124])))
	iA = Fn266(m, da+707872, 0, Q7, Q8, Q9, Ra)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iA
	if iA != 0 {
		goto he
	}
	t8 = 186
hf:
	t9 = 0
	c = t9
	d = t9
	e = ac
	f = t8
	g = n
	goto a
hg:
	iD = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ud = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < ud {
		goto b7
	}
	ue = ud + -1
	*(*int32)(unsafe.Add(a, uint32(iD))) = ue
	if ue != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, iD)
	a = m.M
b7:
	uf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = uf
	ug = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ug {
		goto b8
	}
	uh = ug + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = uh
	if uh != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
b8:
	ui = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ui
	Rp = m.G1
	Rq = *(*int32)(unsafe.Add(a, uint32(Rp)+uint32(_consts[122])))
	iE = Fn259(m, Rq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = iE
	uj = 190
	uk = 1
	if iE == ui {
		FA = uf
		FB = uj
		FC = uk
		goto bu
	}
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fa
	Rr = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Rr
	cn = Fn261(m, iE, b+100, -2147483648, fa)
	a = m.M
	Rs = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn236(m, Rs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fa
	iF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ul = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < ul {
		goto b9
	}
	um = ul + -1
	*(*int32)(unsafe.Add(a, uint32(iF))) = um
	if um != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, iF)
	a = m.M
b9:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fb
	if cn == fb {
		lq = fb
		lr = fb
		ls = fa
		lt = uj
		lu = uk
		goto G
	}
	un = 0
	N = 1
	uo = m.G1
	Rt = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[1])))
	Ru = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[125])))
	Rv = m.Env.PyDict_SetItem(m, Rt, Ru, cn)
	a = m.M
	if un <= Rv {
		goto hh
	}
	c = un
	d = 0
	e = cn
	f = 190
	g = N
	goto a
ca:
	uc = 0
	c = uc
	d = uc
	e = ac
	f = ub
	g = n
	goto a
hi:
	Rk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iC)
	a = m.M
	ua = m.G1
	Rl = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[1])))
	Rm = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[122])))
	Rn = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Ro = m.Env.PyDict_SetItem(m, Rl, Rm, Rn)
	a = m.M
	if 0 <= Ro {
		goto hg
	}
	ub = iy
	goto ca
he:
	Rb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iA)
	a = m.M
	Rc = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	Rd = m.G9
	Re = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(Re)+uint32(_consts[126])))
	t3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Rc != Rd {
		goto hj
	}
	Rf = m.Env.PyDict_SetItem(m, ac, t2, t3)
	a = m.M
	t4 = Rf
hk:
	if 0 <= t4 {
		goto hl
	}
	ub = 186
	goto ca
hj:
	Rg = m.Env.PyObject_SetItem(m, ac, t2, t3)
	a = m.M
	t4 = Rg
	goto hk
hl:
	iB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	t5 = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < t5 {
		goto cb
	}
	t6 = t5 + -1
	*(*int32)(unsafe.Add(a, uint32(iB))) = t6
	if t6 != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, iB)
	a = m.M
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	t7 = m.G1
	Rh = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[122])))
	Ri = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[4])))
	Rj = m.G8
	iC = Fn268(m, Rj, Rh, Ri, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iC
	if iC != 0 {
		goto hi
	}
	t8 = iy
	goto hf
hh:
	up = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < up {
		goto cc
	}
	uq = up + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = uq
	if uq != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
cc:
	iG = 0
	ur = 192
	db = m.G1
	Rw = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[127])))
	Rx = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[34])))
	Ry = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[1])))
	Rz = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[128])))
	bH = Fn266(m, db+707888, iG, Rw, Rx, Ry, Rz)
	a = m.M
	if bH == iG {
		p = iG
		q = ur
		r = N
		goto c
	}
	RA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bH)
	a = m.M
	us = m.G1
	RB = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[1])))
	RC = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[127])))
	RD = m.Env.PyDict_SetItem(m, RB, RC, bH)
	a = m.M
	if !(0 <= RD) {
		ut = 0
		c = ut
		d = ut
		e = bH
		f = ur
		g = N
		goto a
	}
	uu = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < uu {
		goto cd
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = uv
	if uv != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
cd:
	iH = 0
	uw = 215
	dc = m.G1
	RE = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[129])))
	RF = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[34])))
	RG = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[1])))
	RH = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[130])))
	bI = Fn266(m, dc+707904, iH, RE, RF, RG, RH)
	a = m.M
	if bI == iH {
		p = iH
		q = uw
		r = N
		goto c
	}
	RI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bI)
	a = m.M
	ux = m.G1
	RJ = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[1])))
	RK = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[129])))
	RL = m.Env.PyDict_SetItem(m, RJ, RK, bI)
	a = m.M
	if !(0 <= RL) {
		uy = 0
		c = uy
		d = uy
		e = bI
		f = uw
		g = N
		goto a
	}
	uz = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < uz {
		goto ce
	}
	uA = uz + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = uA
	if uA != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
ce:
	iI = 0
	uB = 219
	dd = m.G1
	RM = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[131])))
	RN = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[34])))
	RO = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[1])))
	RP = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[132])))
	bJ = Fn266(m, dd+707920, iI, RM, RN, RO, RP)
	a = m.M
	if bJ == iI {
		p = iI
		q = uB
		r = N
		goto c
	}
	RQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	uC = m.G1
	RR = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[1])))
	RS = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[131])))
	RT = m.Env.PyDict_SetItem(m, RR, RS, bJ)
	a = m.M
	if !(0 <= RT) {
		uD = 0
		c = uD
		d = uD
		e = bJ
		f = uB
		g = N
		goto a
	}
	uE = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < uE {
		goto cf
	}
	uF = uE + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = uF
	if uF != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
cf:
	iJ = 0
	uG = 242
	de = m.G1
	RU = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[33])))
	RV = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[34])))
	RW = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[1])))
	RX = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[133])))
	bK = Fn266(m, de+707936, iJ, RU, RV, RW, RX)
	a = m.M
	if bK == iJ {
		p = iJ
		q = uG
		r = N
		goto c
	}
	RY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bK)
	a = m.M
	uH = m.G1
	RZ = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[1])))
	R0 = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[33])))
	R1 = m.Env.PyDict_SetItem(m, RZ, R0, bK)
	a = m.M
	if !(0 <= R1) {
		uI = 0
		c = uI
		d = uI
		e = bK
		f = uG
		g = N
		goto a
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < uJ {
		goto cg
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = uK
	if uK != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
cg:
	iK = 0
	uL = 246
	df = m.G1
	R2 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[134])))
	R3 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[34])))
	R4 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[1])))
	R5 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[135])))
	bL = Fn266(m, df+707952, iK, R2, R3, R4, R5)
	a = m.M
	if bL == iK {
		p = iK
		q = uL
		r = N
		goto c
	}
	R6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bL)
	a = m.M
	uM = m.G1
	R7 = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[1])))
	R8 = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[134])))
	R9 = m.Env.PyDict_SetItem(m, R7, R8, bL)
	a = m.M
	if !(0 <= R9) {
		uN = 0
		c = uN
		d = uN
		e = bL
		f = uL
		g = N
		goto a
	}
	uO = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < uO {
		goto ch
	}
	uP = uO + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = uP
	if uP != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ch:
	uQ = 278
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai == 0 {
		av = uQ
		aw = N
		goto l
	}
	Sa = m.G1
	Sb = *(*int32)(unsafe.Add(a, uint32(Sa)+uint32(_consts[86])))
	Sc = m.G5
	Sd = m.Env.PyDict_SetItem(m, ai, Sb, Sc)
	a = m.M
	if Sd < 0 {
		lm = ai
		ln = uQ
		lo = N
		goto M
	}
	uR = 0
	dg = m.G1
	Se = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[39])))
	Sf = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[34])))
	Sg = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[1])))
	Sh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[136])))
	iL = Fn266(m, dg+707968, uR, Se, Sf, Sg, Sh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = iL
	if iL != 0 {
		goto hm
	}
	bg = uR
	bh = ai
	bi = 278
o:
	age = *(*int32)(unsafe.Add(a, uint32(b)+84))
	az = 0
	U = b
	aA = bg
	aB = bh
	cy = bi
	aC = age
	cz = 1
	goto t
hm:
	Si = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iL)
	a = m.M
	Sj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(Sj)+68)) = ai
	dh = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dh {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dh + 1
	if dh == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dh
	if dh != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
N:
	uS = 0
	I = 1
	uT = m.G1
	Sk = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[1])))
	Sl = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[39])))
	Sm = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Sn = m.Env.PyDict_SetItem(m, Sk, Sl, Sm)
	a = m.M
	if !(uS <= Sn) {
		C = uS
		D = 278
		E = I
		goto g
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	uU = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < uU {
		goto ci
	}
	uV = uU + -1
	*(*int32)(unsafe.Add(a, uint32(iM))) = uV
	if uV != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, iM)
	a = m.M
ci:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fc
	So = m.G1
	Sp = *(*int32)(unsafe.Add(a, uint32(So)+uint32(_consts[18])))
	di = Fn259(m, Sp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = di
	fd = 285
	if di == fc {
		p = fc
		q = fd
		r = I
		goto c
	}
	Sq = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(Sq)+uint32(_consts[137])))
	Sr = *(*int32)(unsafe.Add(a, uint32(di)+4))
	uX = *(*int32)(unsafe.Add(a, uint32(Sr)+72))
	if uX == 0 {
		goto hn
	}
	Ss = m.T0[uX].(func(*base.Module, int32, int32) int32)(m, di, uW)
	a = m.M
	bM = Ss
ho:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bM
	if bM == 0 {
		p = fc
		q = fd
		r = I
		goto c
	}
	iN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	uY = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < uY {
		goto cj
	}
	uZ = uY + -1
	*(*int32)(unsafe.Add(a, uint32(iN))) = uZ
	if uZ != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, iN)
	a = m.M
cj:
	iO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iO
	fe = m.G1
	Su = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Su
	Sv = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Sv
	Sw = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Sw
	Sx = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Sx
	u0 = Fn258(m, b+96, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u0
	if u0 != 0 {
		goto hp
	}
	C = iO
	D = 287
	E = I
	goto g
hn:
	St = m.Env.PyObject_GetAttr(m, di, uW)
	a = m.M
	bM = St
	goto ho
hp:
	bN = m.Env.PyList_New(m, int32(4))
	a = m.M
	if bN == 0 {
		C = iO
		D = 293
		E = I
		goto g
	}
	Sy = m.G5
	u1 = *(*int32)(unsafe.Add(a, uint32(Sy)))
	if 1073741823 < u1 {
		goto hq
	}
	Sz = m.G5
	*(*int32)(unsafe.Add(a, uint32(Sz))) = u1 + 1
hq:
	co = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	u2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = u2
	cp = *(*int32)(unsafe.Add(a, uint32(u2)))
	if cp < 1073741824 {
		goto hr
	}
	SA = m.G5
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = SA
hs:
	SB = m.G5
	*(*int32)(unsafe.Add(a, uint32(co)+8)) = SB
ck:
	SD = m.G5
	*(*int32)(unsafe.Add(a, uint32(co)+12)) = SD
	iP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = iP
	u5 = m.G1
	SE = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = SE
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bN
	SF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = SF
	bO = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[143])))
	if bO == iP {
		vh = bN
		goto ht
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < u6 {
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = u6 + 1
hu:
	SG = m.Env.PyObject_Vectorcall(m, bM, b+96|4, int32(-2147483646), bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = SG
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	u7 = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < u7 {
		goto cl
	}
	u8 = u7 + -1
	*(*int32)(unsafe.Add(a, uint32(iQ))) = u8
	if u8 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, iQ)
	a = m.M
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	u9 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < u9 {
		goto cm
	}
	va = u9 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = va
	if va != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
cm:
	vb = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < vb {
		goto cn
	}
	vc = vb + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = vc
	if vc != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
cn:
	vd = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < vd {
		goto co
	}
	ve = vd + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = ve
	if ve != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
co:
	vf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = vf
	vg = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if vg != 0 {
		goto hv
	}
	vh = vf
ht:
	c = iP
	d = vh
	e = 0
	f = fd
	g = I
	goto a
hw:
	u4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(co)+8)) = u4
	*(*int32)(unsafe.Add(a, uint32(u4))) = cp + 2
	if 1073741821 < cp {
		goto ck
	}
	SC = m.G5
	*(*int32)(unsafe.Add(a, uint32(SC))) = cp + 3
	goto ck
hr:
	u3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = u3
	*(*int32)(unsafe.Add(a, uint32(u3))) = cp + 1
	if cp != 1073741823 {
		goto hw
	}
	goto hs
hv:
	vi = m.G1
	SH = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[1])))
	SI = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[142])))
	SJ = m.Env.PyDict_SetItem(m, SH, SI, vg)
	a = m.M
	if SJ < 0 {
		k = fd
		l = I
		goto b
	}
	iR = *(*int32)(unsafe.Add(a, uint32(b)+92))
	vj = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < vj {
		goto cp
	}
	vk = vj + -1
	*(*int32)(unsafe.Add(a, uint32(iR))) = vk
	if vk != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, iR)
	a = m.M
cp:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bP
	dj = 296
	SK = m.G1
	SL = *(*int32)(unsafe.Add(a, uint32(SK)+uint32(_consts[18])))
	aT = Fn259(m, SL)
	a = m.M
	if aT == bP {
		p = bP
		q = dj
		r = I
		goto c
	}
	SM = m.G1
	vl = *(*int32)(unsafe.Add(a, uint32(SM)+uint32(_consts[137])))
	SN = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	vm = *(*int32)(unsafe.Add(a, uint32(SN)+72))
	if vm == 0 {
		goto hx
	}
	SO = m.T0[vm].(func(*base.Module, int32, int32) int32)(m, aT, vl)
	a = m.M
	aj = SO
hy:
	if aj != 0 {
		goto hz
	}
	c = aT
	d = 0
	e = bP
	f = dj
	g = I
	goto a
hx:
	SP = m.Env.PyObject_GetAttr(m, aT, vl)
	a = m.M
	aj = SP
	goto hy
hz:
	vn = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < vn {
		goto cq
	}
	vo = vn + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = vo
	if vo != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
cq:
	W = m.G1
	SQ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = SQ
	SR = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = SR
	SS = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = SS
	ST = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ST
	SU = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = SU
	SV = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = SV
	agI = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = agI
	SW = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = SW
	SX = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = SX
	SY = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = SY
	SZ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = SZ
	bQ = Fn258(m, b+96, 12)
	a = m.M
	if bQ == 0 {
		c = 0
		d = aj
		e = bP
		f = 298
		g = I
		goto a
	}
	S0 = m.G1
	iS = Fn258(m, S0+709240, 3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iS
	if iS == 0 {
		c = bQ
		d = aj
		e = bP
		f = 312
		g = I
		goto a
	}
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ff
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iS
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bQ
	vp = m.G1
	S1 = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S1
	bR = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[143])))
	if bR == ff {
		c = bQ
		d = aj
		e = ff
		f = dj
		g = I
		goto a
	}
	vq = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < vq {
		goto hA
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = vq + 1
hA:
	S2 = m.Env.PyObject_Vectorcall(m, aj, b+96|4, int32(-2147483646), bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S2
	vr = 0
	Fn236(m, vr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = vr
	vs = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < vs {
		goto cr
	}
	vt = vs + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = vt
	if vt != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
cr:
	iT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	vu = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < vu {
		goto cs
	}
	vv = vu + -1
	*(*int32)(unsafe.Add(a, uint32(iT))) = vv
	if vv != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, iT)
	a = m.M
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	vw = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < vw {
		goto ct
	}
	vx = vw + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = vx
	if vx != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
ct:
	vy = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < vy {
		goto cu
	}
	vz = vy + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = vz
	if vz != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
cu:
	vA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if vA == 0 {
		lm = ff
		ln = dj
		lo = I
		goto M
	}
	fg = 0
	vB = m.G1
	S3 = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[1])))
	S4 = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[153])))
	S5 = m.Env.PyDict_SetItem(m, S3, S4, vA)
	a = m.M
	if S5 < fg {
		c = fg
		d = fg
		e = fg
		f = dj
		g = I
		goto a
	}
	iU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	vC = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < vC {
		goto cv
	}
	vD = vC + -1
	*(*int32)(unsafe.Add(a, uint32(iU))) = vD
	if vD != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, iU)
	a = m.M
cv:
	vE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = vE
	S6 = m.G1
	S7 = *(*int32)(unsafe.Add(a, uint32(S6)+uint32(_consts[153])))
	dk = Fn259(m, S7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dk
	if dk == 0 {
		Z = vE
		aa = 315
		goto j
	}
	S8 = m.G1
	vF = *(*int32)(unsafe.Add(a, uint32(S8)+uint32(_consts[76])))
	S9 = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	vG = *(*int32)(unsafe.Add(a, uint32(S9)+72))
	if vG == 0 {
		goto hB
	}
	Ta = m.T0[vG].(func(*base.Module, int32, int32) int32)(m, dk, vF)
	a = m.M
	ak = Ta
hC:
	iV = 1
	vH = 315
	if ak == 0 {
		av = vH
		aw = iV
		goto l
	}
	iW = *(*int32)(unsafe.Add(a, uint32(b)+92))
	vI = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < vI {
		goto cw
	}
	vJ = vI + -1
	*(*int32)(unsafe.Add(a, uint32(iW))) = vJ
	if vJ != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
cw:
	vK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = vK
	vL = m.G1
	vM = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[154])))
	vN = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[155])))
	Tc = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	vO = *(*int32)(unsafe.Add(a, uint32(Tc)+76))
	if vO == vK {
		goto hD
	}
	Td = m.T0[vO].(func(*base.Module, int32, int32, int32) int32)(m, ak, vN, vM)
	a = m.M
	vP = Td
hE:
	if 0 <= vP {
		goto hF
	}
	vQ = 0
	c = vQ
	d = ak
	e = vQ
	f = vH
	g = iV
	goto a
hB:
	Tb = m.Env.PyObject_GetAttr(m, dk, vF)
	a = m.M
	ak = Tb
	goto hC
hD:
	Te = m.Env.PyObject_SetAttr(m, ak, vN, vM)
	a = m.M
	vP = Te
	goto hE
hF:
	vR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < vR {
		goto cx
	}
	vS = vR + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = vS
	if vS != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
cx:
	Tf = m.G1
	Tg = *(*int32)(unsafe.Add(a, uint32(Tf)+uint32(_consts[153])))
	aU = Fn259(m, Tg)
	a = m.M
	if aU == 0 {
		C = 0
		D = 316
		E = iV
		goto g
	}
	Th = m.G1
	vT = *(*int32)(unsafe.Add(a, uint32(Th)+uint32(_consts[21])))
	Ti = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	vU = *(*int32)(unsafe.Add(a, uint32(Ti)+72))
	if vU == 0 {
		goto hG
	}
	Tj = m.T0[vU].(func(*base.Module, int32, int32) int32)(m, aU, vT)
	a = m.M
	iX = Tj
hH:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = iX
	if iX != 0 {
		goto hI
	}
	bg = aU
	bh = 0
	bi = 316
	goto o
hG:
	Tk = m.Env.PyObject_GetAttr(m, aU, vT)
	a = m.M
	iX = Tk
	goto hH
hI:
	vV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < vV {
		goto cy
	}
	vW = vV + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = vW
	if vW != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
cy:
	vX = m.G1
	vY = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[156])))
	vZ = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[155])))
	iY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Tl = *(*int32)(unsafe.Add(a, uint32(iY)+4))
	v0 = *(*int32)(unsafe.Add(a, uint32(Tl)+76))
	if v0 == 0 {
		goto hJ
	}
	Tm = m.T0[v0].(func(*base.Module, int32, int32, int32) int32)(m, iY, vZ, vY)
	a = m.M
	v1 = Tm
hK:
	v2 = 0
	if v2 <= v1 {
		goto hL
	}
	C = v2
	D = 316
	E = 1
	goto g
hJ:
	Tn = m.Env.PyObject_SetAttr(m, iY, vZ, vY)
	a = m.M
	v1 = Tn
	goto hK
hL:
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	v3 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < v3 {
		goto cz
	}
	v4 = v3 + -1
	*(*int32)(unsafe.Add(a, uint32(iZ))) = v4
	if v4 != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
cz:
	v5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v5
	To = m.G1
	Tp = *(*int32)(unsafe.Add(a, uint32(To)+uint32(_consts[153])))
	dl = Fn259(m, Tp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dl
	if dl == 0 {
		Z = v5
		aa = 317
		goto j
	}
	Tq = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(Tq)+uint32(_consts[144])))
	Tr = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	v7 = *(*int32)(unsafe.Add(a, uint32(Tr)+72))
	if v7 == 0 {
		goto hM
	}
	Ts = m.T0[v7].(func(*base.Module, int32, int32) int32)(m, dl, v6)
	a = m.M
	al = Ts
hN:
	i0 = 1
	v8 = 317
	if al == 0 {
		av = v8
		aw = i0
		goto l
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	v9 = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < v9 {
		goto cA
	}
	wa = v9 + -1
	*(*int32)(unsafe.Add(a, uint32(i1))) = wa
	if wa != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, i1)
	a = m.M
cA:
	wb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = wb
	wc = m.G1
	wd = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[157])))
	we = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[155])))
	Tu = *(*int32)(unsafe.Add(a, uint32(al)+4))
	wf = *(*int32)(unsafe.Add(a, uint32(Tu)+76))
	if wf == wb {
		goto hO
	}
	Tv = m.T0[wf].(func(*base.Module, int32, int32, int32) int32)(m, al, we, wd)
	a = m.M
	wg = Tv
hP:
	if 0 <= wg {
		goto hQ
	}
	wh = 0
	c = wh
	d = al
	e = wh
	f = v8
	g = i0
	goto a
hM:
	Tt = m.Env.PyObject_GetAttr(m, dl, v6)
	a = m.M
	al = Tt
	goto hN
hO:
	Tw = m.Env.PyObject_SetAttr(m, al, we, wd)
	a = m.M
	wg = Tw
	goto hP
hQ:
	wi = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < wi {
		goto cB
	}
	wj = wi + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = wj
	if wj != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
cB:
	Tx = m.G1
	Ty = *(*int32)(unsafe.Add(a, uint32(Tx)+uint32(_consts[153])))
	aV = Fn259(m, Ty)
	a = m.M
	if aV == 0 {
		C = 0
		D = 318
		E = i0
		goto g
	}
	Tz = m.G1
	wk = *(*int32)(unsafe.Add(a, uint32(Tz)+uint32(_consts[145])))
	TA = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	wl = *(*int32)(unsafe.Add(a, uint32(TA)+72))
	if wl == 0 {
		goto hR
	}
	TB = m.T0[wl].(func(*base.Module, int32, int32) int32)(m, aV, wk)
	a = m.M
	i2 = TB
hS:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i2
	if i2 != 0 {
		goto hT
	}
	bg = aV
	bh = 0
	bi = 318
	goto o
hR:
	TC = m.Env.PyObject_GetAttr(m, aV, wk)
	a = m.M
	i2 = TC
	goto hS
hT:
	wm = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < wm {
		goto cC
	}
	wn = wm + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = wn
	if wn != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
cC:
	wo = m.G1
	wp = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[158])))
	wq = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[155])))
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	TD = *(*int32)(unsafe.Add(a, uint32(i3)+4))
	wr = *(*int32)(unsafe.Add(a, uint32(TD)+76))
	if wr == 0 {
		goto hU
	}
	TE = m.T0[wr].(func(*base.Module, int32, int32, int32) int32)(m, i3, wq, wp)
	a = m.M
	ws = TE
hV:
	wt = 0
	if wt <= ws {
		goto hW
	}
	C = wt
	D = 318
	E = 1
	goto g
hU:
	TF = m.Env.PyObject_SetAttr(m, i3, wq, wp)
	a = m.M
	ws = TF
	goto hV
hW:
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	wu = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < wu {
		goto cD
	}
	wv = wu + -1
	*(*int32)(unsafe.Add(a, uint32(i4))) = wv
	if wv != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, i4)
	a = m.M
cD:
	ww = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ww
	TG = m.G1
	TH = *(*int32)(unsafe.Add(a, uint32(TG)+uint32(_consts[153])))
	dm = Fn259(m, TH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dm
	if dm == 0 {
		Z = ww
		aa = 319
		goto j
	}
	TI = m.G1
	wx = *(*int32)(unsafe.Add(a, uint32(TI)+uint32(_consts[146])))
	TJ = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	wy = *(*int32)(unsafe.Add(a, uint32(TJ)+72))
	if wy == 0 {
		goto hX
	}
	TK = m.T0[wy].(func(*base.Module, int32, int32) int32)(m, dm, wx)
	a = m.M
	am = TK
hY:
	i5 = 1
	wz = 319
	if am == 0 {
		av = wz
		aw = i5
		goto l
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	wA = *(*int32)(unsafe.Add(a, uint32(i6)))
	if 1073741823 < wA {
		goto cE
	}
	wB = wA + -1
	*(*int32)(unsafe.Add(a, uint32(i6))) = wB
	if wB != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, i6)
	a = m.M
cE:
	wC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = wC
	wD = m.G1
	wE = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[159])))
	wF = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[155])))
	TM = *(*int32)(unsafe.Add(a, uint32(am)+4))
	wG = *(*int32)(unsafe.Add(a, uint32(TM)+76))
	if wG == wC {
		goto hZ
	}
	TN = m.T0[wG].(func(*base.Module, int32, int32, int32) int32)(m, am, wF, wE)
	a = m.M
	wH = TN
h0:
	if 0 <= wH {
		goto h1
	}
	wI = 0
	c = wI
	d = am
	e = wI
	f = wz
	g = i5
	goto a
hX:
	TL = m.Env.PyObject_GetAttr(m, dm, wx)
	a = m.M
	am = TL
	goto hY
hZ:
	TO = m.Env.PyObject_SetAttr(m, am, wF, wE)
	a = m.M
	wH = TO
	goto h0
h1:
	wJ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < wJ {
		goto cF
	}
	wK = wJ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = wK
	if wK != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
cF:
	TP = m.G1
	TQ = *(*int32)(unsafe.Add(a, uint32(TP)+uint32(_consts[153])))
	aW = Fn259(m, TQ)
	a = m.M
	if aW == 0 {
		C = 0
		D = 320
		E = i5
		goto g
	}
	TR = m.G1
	wL = *(*int32)(unsafe.Add(a, uint32(TR)+uint32(_consts[147])))
	TS = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	wM = *(*int32)(unsafe.Add(a, uint32(TS)+72))
	if wM == 0 {
		goto h2
	}
	TT = m.T0[wM].(func(*base.Module, int32, int32) int32)(m, aW, wL)
	a = m.M
	i7 = TT
h3:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i7
	if i7 != 0 {
		goto h4
	}
	bg = aW
	bh = 0
	bi = 320
	goto o
h2:
	TU = m.Env.PyObject_GetAttr(m, aW, wL)
	a = m.M
	i7 = TU
	goto h3
h4:
	wN = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < wN {
		goto cG
	}
	wO = wN + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = wO
	if wO != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
cG:
	wP = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[160])))
	wR = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[155])))
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	TV = *(*int32)(unsafe.Add(a, uint32(i8)+4))
	wS = *(*int32)(unsafe.Add(a, uint32(TV)+76))
	if wS == 0 {
		goto h5
	}
	TW = m.T0[wS].(func(*base.Module, int32, int32, int32) int32)(m, i8, wR, wQ)
	a = m.M
	wT = TW
h6:
	wU = 0
	if wU <= wT {
		goto h7
	}
	C = wU
	D = 320
	E = 1
	goto g
h5:
	TX = m.Env.PyObject_SetAttr(m, i8, wR, wQ)
	a = m.M
	wT = TX
	goto h6
h7:
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	wV = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < wV {
		goto cH
	}
	wW = wV + -1
	*(*int32)(unsafe.Add(a, uint32(i9))) = wW
	if wW != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, i9)
	a = m.M
cH:
	wX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = wX
	TY = m.G1
	TZ = *(*int32)(unsafe.Add(a, uint32(TY)+uint32(_consts[153])))
	dn = Fn259(m, TZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dn
	if dn == 0 {
		Z = wX
		aa = 321
		goto j
	}
	T1 = m.G1
	wY = *(*int32)(unsafe.Add(a, uint32(T1)+uint32(_consts[148])))
	T2 = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	wZ = *(*int32)(unsafe.Add(a, uint32(T2)+72))
	if wZ == 0 {
		goto h8
	}
	T3 = m.T0[wZ].(func(*base.Module, int32, int32) int32)(m, dn, wY)
	a = m.M
	an = T3
h9:
	ja = 1
	w0 = 321
	if an == 0 {
		av = w0
		aw = ja
		goto l
	}
	jb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	w1 = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < w1 {
		goto cI
	}
	w2 = w1 + -1
	*(*int32)(unsafe.Add(a, uint32(jb))) = w2
	if w2 != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, jb)
	a = m.M
cI:
	w3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w3
	w4 = m.G1
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[161])))
	w6 = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[155])))
	T5 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	w7 = *(*int32)(unsafe.Add(a, uint32(T5)+76))
	if w7 == w3 {
		goto ia
	}
	T6 = m.T0[w7].(func(*base.Module, int32, int32, int32) int32)(m, an, w6, w5)
	a = m.M
	w8 = T6
ib:
	if 0 <= w8 {
		goto ic
	}
	w9 = 0
	c = w9
	d = an
	e = w9
	f = w0
	g = ja
	goto a
h8:
	T4 = m.Env.PyObject_GetAttr(m, dn, wY)
	a = m.M
	an = T4
	goto h9
ia:
	T7 = m.Env.PyObject_SetAttr(m, an, w6, w5)
	a = m.M
	w8 = T7
	goto ib
ic:
	xa = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < xa {
		goto cJ
	}
	xb = xa + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = xb
	if xb != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
cJ:
	T8 = m.G1
	T9 = *(*int32)(unsafe.Add(a, uint32(T8)+uint32(_consts[153])))
	aX = Fn259(m, T9)
	a = m.M
	if aX == 0 {
		C = 0
		D = 325
		E = ja
		goto g
	}
	Ua = m.G1
	xc = *(*int32)(unsafe.Add(a, uint32(Ua)+uint32(_consts[162])))
	Ub = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	xd = *(*int32)(unsafe.Add(a, uint32(Ub)+72))
	if xd == 0 {
		goto id
	}
	Uc = m.T0[xd].(func(*base.Module, int32, int32) int32)(m, aX, xc)
	a = m.M
	jc = Uc
ie:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = jc
	if jc != 0 {
		goto ig
	}
	bg = aX
	bh = 0
	bi = 325
	goto o
id:
	Ud = m.Env.PyObject_GetAttr(m, aX, xc)
	a = m.M
	jc = Ud
	goto ie
ig:
	xe = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < xe {
		goto cK
	}
	xf = xe + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = xf
	if xf != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
cK:
	xg = m.G1
	xh = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[163])))
	xi = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[155])))
	jd = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Ue = *(*int32)(unsafe.Add(a, uint32(jd)+4))
	xj = *(*int32)(unsafe.Add(a, uint32(Ue)+76))
	if xj == 0 {
		goto ih
	}
	Uf = m.T0[xj].(func(*base.Module, int32, int32, int32) int32)(m, jd, xi, xh)
	a = m.M
	xk = Uf
ii:
	xl = 0
	if xl <= xk {
		goto ij
	}
	C = xl
	D = 325
	E = 1
	goto g
ih:
	Ug = m.Env.PyObject_SetAttr(m, jd, xi, xh)
	a = m.M
	xk = Ug
	goto ii
ij:
	je = *(*int32)(unsafe.Add(a, uint32(b)+92))
	xm = *(*int32)(unsafe.Add(a, uint32(je)))
	if 1073741823 < xm {
		goto cL
	}
	xn = xm + -1
	*(*int32)(unsafe.Add(a, uint32(je))) = xn
	if xn != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, je)
	a = m.M
cL:
	xo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = xo
	Uh = m.G1
	Ui = *(*int32)(unsafe.Add(a, uint32(Uh)+uint32(_consts[153])))
	do = Fn259(m, Ui)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = do
	if do == 0 {
		Z = xo
		aa = 326
		goto j
	}
	Uj = m.G1
	xp = *(*int32)(unsafe.Add(a, uint32(Uj)+uint32(_consts[149])))
	Uk = *(*int32)(unsafe.Add(a, uint32(do)+4))
	xq = *(*int32)(unsafe.Add(a, uint32(Uk)+72))
	if xq == 0 {
		goto ik
	}
	Ul = m.T0[xq].(func(*base.Module, int32, int32) int32)(m, do, xp)
	a = m.M
	ao = Ul
il:
	jf = 1
	xr = 326
	if ao == 0 {
		av = xr
		aw = jf
		goto l
	}
	jg = *(*int32)(unsafe.Add(a, uint32(b)+92))
	xs = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < xs {
		goto cM
	}
	xt = xs + -1
	*(*int32)(unsafe.Add(a, uint32(jg))) = xt
	if xt != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, jg)
	a = m.M
cM:
	xu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = xu
	xv = m.G1
	xw = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[164])))
	xx = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[155])))
	Un = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	xy = *(*int32)(unsafe.Add(a, uint32(Un)+76))
	if xy == xu {
		goto im
	}
	Uo = m.T0[xy].(func(*base.Module, int32, int32, int32) int32)(m, ao, xx, xw)
	a = m.M
	xz = Uo
in:
	if 0 <= xz {
		goto io
	}
	xA = 0
	c = xA
	d = ao
	e = xA
	f = xr
	g = jf
	goto a
ik:
	Um = m.Env.PyObject_GetAttr(m, do, xp)
	a = m.M
	ao = Um
	goto il
im:
	Up = m.Env.PyObject_SetAttr(m, ao, xx, xw)
	a = m.M
	xz = Up
	goto in
io:
	xB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < xB {
		goto cN
	}
	xC = xB + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = xC
	if xC != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cN:
	Uq = m.G1
	Ur = *(*int32)(unsafe.Add(a, uint32(Uq)+uint32(_consts[153])))
	aY = Fn259(m, Ur)
	a = m.M
	if aY == 0 {
		C = 0
		D = 327
		E = jf
		goto g
	}
	Us = m.G1
	xD = *(*int32)(unsafe.Add(a, uint32(Us)+uint32(_consts[150])))
	Ut = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	xE = *(*int32)(unsafe.Add(a, uint32(Ut)+72))
	if xE == 0 {
		goto ip
	}
	Uu = m.T0[xE].(func(*base.Module, int32, int32) int32)(m, aY, xD)
	a = m.M
	jh = Uu
iq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = jh
	if jh != 0 {
		goto ir
	}
	bg = aY
	bh = 0
	bi = 327
	goto o
ip:
	Uv = m.Env.PyObject_GetAttr(m, aY, xD)
	a = m.M
	jh = Uv
	goto iq
ir:
	xF = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < xF {
		goto cO
	}
	xG = xF + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = xG
	if xG != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
cO:
	xH = m.G1
	xI = *(*int32)(unsafe.Add(a, uint32(xH)+uint32(_consts[165])))
	xJ = *(*int32)(unsafe.Add(a, uint32(xH)+uint32(_consts[155])))
	ji = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Uw = *(*int32)(unsafe.Add(a, uint32(ji)+4))
	xK = *(*int32)(unsafe.Add(a, uint32(Uw)+76))
	if xK == 0 {
		goto is
	}
	Ux = m.T0[xK].(func(*base.Module, int32, int32, int32) int32)(m, ji, xJ, xI)
	a = m.M
	xL = Ux
it:
	xM = 0
	if xM <= xL {
		goto iu
	}
	C = xM
	D = 327
	E = 1
	goto g
is:
	Uy = m.Env.PyObject_SetAttr(m, ji, xJ, xI)
	a = m.M
	xL = Uy
	goto it
iu:
	jj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	xN = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < xN {
		goto cP
	}
	xO = xN + -1
	*(*int32)(unsafe.Add(a, uint32(jj))) = xO
	if xO != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, jj)
	a = m.M
cP:
	xP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = xP
	Uz = m.G1
	UA = *(*int32)(unsafe.Add(a, uint32(Uz)+uint32(_consts[153])))
	dp = Fn259(m, UA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dp
	if dp == 0 {
		Z = xP
		aa = 328
		goto j
	}
	UB = m.G1
	xQ = *(*int32)(unsafe.Add(a, uint32(UB)+uint32(_consts[151])))
	UC = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	xR = *(*int32)(unsafe.Add(a, uint32(UC)+72))
	if xR == 0 {
		goto iv
	}
	UD = m.T0[xR].(func(*base.Module, int32, int32) int32)(m, dp, xQ)
	a = m.M
	ap = UD
iw:
	jk = 1
	xS = 328
	if ap == 0 {
		av = xS
		aw = jk
		goto l
	}
	jl = *(*int32)(unsafe.Add(a, uint32(b)+92))
	xT = *(*int32)(unsafe.Add(a, uint32(jl)))
	if 1073741823 < xT {
		goto cQ
	}
	xU = xT + -1
	*(*int32)(unsafe.Add(a, uint32(jl))) = xU
	if xU != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, jl)
	a = m.M
cQ:
	xV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = xV
	xW = m.G1
	xX = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[166])))
	xY = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[155])))
	UF = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	xZ = *(*int32)(unsafe.Add(a, uint32(UF)+76))
	if xZ == xV {
		goto ix
	}
	UG = m.T0[xZ].(func(*base.Module, int32, int32, int32) int32)(m, ap, xY, xX)
	a = m.M
	x0 = UG
iy:
	if 0 <= x0 {
		goto iz
	}
	x1 = 0
	c = x1
	d = ap
	e = x1
	f = xS
	g = jk
	goto a
iv:
	UE = m.Env.PyObject_GetAttr(m, dp, xQ)
	a = m.M
	ap = UE
	goto iw
ix:
	UH = m.Env.PyObject_SetAttr(m, ap, xY, xX)
	a = m.M
	x0 = UH
	goto iy
iz:
	x2 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < x2 {
		goto cR
	}
	x3 = x2 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = x3
	if x3 != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
cR:
	UI = m.G1
	UJ = *(*int32)(unsafe.Add(a, uint32(UI)+uint32(_consts[153])))
	aZ = Fn259(m, UJ)
	a = m.M
	if aZ == 0 {
		C = 0
		D = 329
		E = jk
		goto g
	}
	UK = m.G1
	x4 = *(*int32)(unsafe.Add(a, uint32(UK)+uint32(_consts[152])))
	UL = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	x5 = *(*int32)(unsafe.Add(a, uint32(UL)+72))
	if x5 == 0 {
		goto iA
	}
	UM = m.T0[x5].(func(*base.Module, int32, int32) int32)(m, aZ, x4)
	a = m.M
	jm = UM
iB:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = jm
	if jm != 0 {
		goto iC
	}
	bg = aZ
	bh = 0
	bi = 329
	goto o
iA:
	UN = m.Env.PyObject_GetAttr(m, aZ, x4)
	a = m.M
	jm = UN
	goto iB
iC:
	x6 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < x6 {
		goto cS
	}
	x7 = x6 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = x7
	if x7 != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
cS:
	x8 = m.G1
	x9 = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[167])))
	ya = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[155])))
	jn = *(*int32)(unsafe.Add(a, uint32(b)+92))
	UO = *(*int32)(unsafe.Add(a, uint32(jn)+4))
	yb = *(*int32)(unsafe.Add(a, uint32(UO)+76))
	if yb == 0 {
		goto iD
	}
	UP = m.T0[yb].(func(*base.Module, int32, int32, int32) int32)(m, jn, ya, x9)
	a = m.M
	yc = UP
iE:
	yd = 0
	if yd <= yc {
		goto iF
	}
	C = yd
	D = 329
	E = 1
	goto g
iD:
	UQ = m.Env.PyObject_SetAttr(m, jn, ya, x9)
	a = m.M
	yc = UQ
	goto iE
iF:
	jo = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ye = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < ye {
		goto cT
	}
	yf = ye + -1
	*(*int32)(unsafe.Add(a, uint32(jo))) = yf
	if yf != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, jo)
	a = m.M
cT:
	yg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = yg
	UR = m.G1
	US = *(*int32)(unsafe.Add(a, uint32(UR)+uint32(_consts[18])))
	dq = Fn259(m, US)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dq
	if dq == 0 {
		Z = yg
		aa = 331
		goto j
	}
	UT = m.G1
	yh = *(*int32)(unsafe.Add(a, uint32(UT)+uint32(_consts[137])))
	UU = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	yi = *(*int32)(unsafe.Add(a, uint32(UU)+72))
	if yi == 0 {
		goto iG
	}
	UV = m.T0[yi].(func(*base.Module, int32, int32) int32)(m, dq, yh)
	a = m.M
	bS = UV
iH:
	if bS != 0 {
		goto iI
	}
	C = 0
	D = 331
	E = 1
	goto g
iG:
	UW = m.Env.PyObject_GetAttr(m, dq, yh)
	a = m.M
	bS = UW
	goto iH
iI:
	jp = *(*int32)(unsafe.Add(a, uint32(b)+92))
	yj = *(*int32)(unsafe.Add(a, uint32(jp)))
	if 1073741823 < yj {
		goto cU
	}
	yk = yj + -1
	*(*int32)(unsafe.Add(a, uint32(jp))) = yk
	if yk != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, jp)
	a = m.M
cU:
	jq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = jq
	UX = m.G1
	UY = *(*int32)(unsafe.Add(a, uint32(UX)+uint32(_consts[168])))
	yl = Fn269(m, bS, UY, jq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = yl
	if yl == 0 {
		bg = bS
		bh = jq
		bi = 331
		goto o
	}
	ym = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ym {
		goto cV
	}
	yn = ym + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = yn
	if yn != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
cV:
	yo = 0
	yp = m.G1
	UZ = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[1])))
	U0 = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[169])))
	U1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	U2 = m.Env.PyDict_SetItem(m, UZ, U0, U1)
	a = m.M
	if !(yo <= U2) {
		C = yo
		D = 331
		E = 1
		goto g
	}
	jr = *(*int32)(unsafe.Add(a, uint32(b)+92))
	yq = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < yq {
		goto cW
	}
	yr = yq + -1
	*(*int32)(unsafe.Add(a, uint32(jr))) = yr
	if yr != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, jr)
	a = m.M
cW:
	ys = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ys
	U3 = m.G1
	U4 = *(*int32)(unsafe.Add(a, uint32(U3)+uint32(_consts[169])))
	js = Fn259(m, U4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = js
	if js == 0 {
		Z = ys
		aa = 334
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = js
	jt = 1
	yt = 334
	J = m.Env.PyTuple_FromArray(m, b+96, jt)
	a = m.M
	if J == 0 {
		s = yt
		t = jt
		goto e
	}
	ju = *(*int32)(unsafe.Add(a, uint32(b)+92))
	yu = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < yu {
		goto cX
	}
	yv = yu + -1
	*(*int32)(unsafe.Add(a, uint32(ju))) = yv
	if yv != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, ju)
	a = m.M
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	yw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < yw {
		yx = J
		goto iJ
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = yw + 1
	U5 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	yx = U5
iJ:
	O = Fn270(m, yx)
	a = m.M
	if O == 0 {
		FF = J
		FG = yt
		FH = jt
		goto at
	}
	jv = *(*int32)(unsafe.Add(a, uint32(b)+92))
	yy = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < yy {
		goto cY
	}
	yz = yy + -1
	*(*int32)(unsafe.Add(a, uint32(jv))) = yz
	if yz != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, jv)
	a = m.M
cY:
	yA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = yA
	jw = Fn271(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = jw
	if jw != 0 {
		goto iK
	}
	cc = yA
	cd = J
	ce = O
	cf = 334
r:
	lq = cc
	lr = cd
	ls = ce
	lt = cf
	lu = 1
	goto G
e:
	ll = 0
	c = ll
	d = ll
	e = ll
	f = s
	g = t
	goto a
iK:
	yB = m.G1
	yC = *(*int32)(unsafe.Add(a, uint32(yB)+uint32(_consts[170])))
	U6 = *(*int32)(unsafe.Add(a, uint32(yB)+uint32(_consts[34])))
	jx = Fn267(m, jw, O, yC, yC, U6, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = jx
	X = 1
	fh = 334
	if jx == 0 {
		c = 0
		d = J
		e = O
		f = fh
		g = X
		goto a
	}
	if O == J {
		goto iL
	}
	U7 = m.G1
	U8 = m.Env.PyDict_SetItemString(m, jx, U7+89309, J)
	a = m.M
	if !(0 <= U8) {
		c = 0
		d = J
		e = O
		f = fh
		g = X
		goto a
	}
iL:
	yD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < yD {
		goto cZ
	}
	yE = yD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = yE
	if yE != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
cZ:
	U9 = m.G1
	Va = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Vb = *(*int32)(unsafe.Add(a, uint32(U9)+uint32(_consts[170])))
	Vc = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bT = Fn268(m, Va, Vb, O, Vc)
	a = m.M
	if bT == 0 {
		Ff = O
		Fg = fh
		Fh = X
		goto c0
	}
	Vd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bT)
	a = m.M
	yF = m.G1
	Ve = *(*int32)(unsafe.Add(a, uint32(yF)+uint32(_consts[1])))
	Vf = *(*int32)(unsafe.Add(a, uint32(yF)+uint32(_consts[170])))
	Vg = m.Env.PyDict_SetItem(m, Ve, Vf, bT)
	a = m.M
	if 0 <= Vg {
		goto iM
	}
	c = 0
	d = bT
	e = O
	f = fh
	g = X
	goto a
c0:
	Fi = 0
	c = Fi
	d = Fi
	e = Ff
	f = Fg
	g = Fh
	goto a
iM:
	yG = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < yG {
		goto c1
	}
	yH = yG + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = yH
	if yH != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
c1:
	jy = *(*int32)(unsafe.Add(a, uint32(b)+80))
	yI = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < yI {
		goto c2
	}
	yJ = yI + -1
	*(*int32)(unsafe.Add(a, uint32(jy))) = yJ
	if yJ != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, jy)
	a = m.M
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	jz = *(*int32)(unsafe.Add(a, uint32(b)+92))
	yK = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < yK {
		goto c3
	}
	yL = yK + -1
	*(*int32)(unsafe.Add(a, uint32(jz))) = yL
	if yL != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, jz)
	a = m.M
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	yM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < yM {
		goto c4
	}
	yN = yM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = yN
	if yN != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
c4:
	yO = 0
	jA = m.G1
	Vh = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[1])))
	Vi = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[171])))
	Vj = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[172])))
	Vk = m.Env.PyDict_SetItem(m, Vh, Vi, Vj)
	a = m.M
	if !(yO <= Vk) {
		u = yO
		v = 337
		w = X
		goto d
	}
	yP = 0
	jB = m.G1
	Vl = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[1])))
	Vm = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[173])))
	Vn = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[174])))
	Vo = m.Env.PyDict_SetItem(m, Vl, Vm, Vn)
	a = m.M
	if !(yP <= Vo) {
		u = yP
		v = 338
		w = X
		goto d
	}
	jC = 0
	yQ = 340
	dr = m.G1
	Vp = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[175])))
	Vq = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[34])))
	Vr = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[1])))
	Vs = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[176])))
	bU = Fn266(m, dr+707984, jC, Vp, Vq, Vr, Vs)
	a = m.M
	if bU == jC {
		p = jC
		q = yQ
		r = X
		goto c
	}
	Vt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bU)
	a = m.M
	yR = m.G1
	Vu = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[1])))
	Vv = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[175])))
	Vw = m.Env.PyDict_SetItem(m, Vu, Vv, bU)
	a = m.M
	if !(0 <= Vw) {
		yS = 0
		c = yS
		d = yS
		e = bU
		f = yQ
		g = X
		goto a
	}
	yT = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < yT {
		goto c5
	}
	yU = yT + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = yU
	if yU != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
c5:
	jD = 0
	yV = 343
	ds = m.G1
	Vx = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[177])))
	Vy = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[34])))
	Vz = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[1])))
	VA = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[178])))
	bV = Fn266(m, ds+708000, jD, Vx, Vy, Vz, VA)
	a = m.M
	if bV == jD {
		p = jD
		q = yV
		r = X
		goto c
	}
	VB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bV)
	a = m.M
	yW = m.G1
	VC = *(*int32)(unsafe.Add(a, uint32(yW)+uint32(_consts[1])))
	VD = *(*int32)(unsafe.Add(a, uint32(yW)+uint32(_consts[177])))
	VE = m.Env.PyDict_SetItem(m, VC, VD, bV)
	a = m.M
	if !(0 <= VE) {
		yX = 0
		c = yX
		d = yX
		e = bV
		f = yV
		g = X
		goto a
	}
	yY = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < yY {
		goto c6
	}
	yZ = yY + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = yZ
	if yZ != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
c6:
	VF = m.G1
	VG = *(*int32)(unsafe.Add(a, uint32(VF)+uint32(_consts[153])))
	cq = Fn259(m, VG)
	a = m.M
	if cq == 0 {
		u = 0
		v = 361
		w = X
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cq
	y0 = 1
	y1 = m.Env.PyTuple_FromArray(m, b+96, y0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y1
	if y1 == 0 {
		FJ = cq
		FK = 361
		FL = y0
		goto e1
	}
	y2 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < y2 {
		goto c7
	}
	y3 = y2 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = y3
	if y3 != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
c7:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+92))
	y4 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < y4 {
		goto iN
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = y4 + 1
iN:
	y5 = Fn270(m, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y5
	fi = 1
	fj = 361
	if y5 == 0 {
		Ff = bW
		Fg = fj
		Fh = fi
		goto c0
	}
	y6 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < y6 {
		goto c8
	}
	y7 = y6 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = y7
	if y7 != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
c8:
	VH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	x = Fn271(m, VH)
	a = m.M
	if x == 0 {
		s = fj
		t = fi
		goto e
	}
	jE = m.G1
	VI = *(*int32)(unsafe.Add(a, uint32(b)+80))
	y8 = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[41])))
	VJ = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[34])))
	VK = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[179])))
	j = Fn267(m, x, VI, y8, y8, VJ, VK)
	a = m.M
	if j == 0 {
		p = x
		q = fj
		r = fi
		goto c
	}
	VL = *(*int32)(unsafe.Add(a, uint32(b)+80))
	jF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if VL == jF {
		fk = jF
		goto c9
	}
	VM = m.G1
	VN = m.Env.PyDict_SetItemString(m, j, VM+89309, jF)
	a = m.M
	if 0 <= VN {
		goto iO
	}
	c = 0
	d = j
	e = x
	f = fj
	g = fi
	goto a
c9:
	y9 = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < y9 {
		goto da
	}
	za = y9 + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = za
	if za != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
da:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	dt = 1
	du = m.G1
	VP = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[180])))
	VQ = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[34])))
	VR = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[1])))
	VS = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[181])))
	a0 = Fn266(m, du+708016, dt, VP, VQ, VR, VS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	jG = 382
	if a0 != 0 {
		goto iP
	}
	c = 0
	d = j
	e = x
	f = jG
	g = dt
	goto a
iO:
	VO = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fk = VO
	goto c9
iP:
	VT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	VU = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(VU)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(a0)+64)) = jH
	zb = *(*int32)(unsafe.Add(a, uint32(jH)))
	if 1073741823 < zb {
		goto iQ
	}
	*(*int32)(unsafe.Add(a, uint32(jH))) = zb + 1
iQ:
	zc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = zc
	VV = m.G1
	VW = *(*int32)(unsafe.Add(a, uint32(VV)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a0
	zd = Fn261(m, VW, b+100, -2147483647, zc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = zd
	ze = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ze {
		fl = zd
		goto iR
	}
	zf = ze + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = zf
	if zf != 0 {
		goto iS
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
iS:
	VX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fl = VX
iR:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if fl == 0 {
		c = 0
		d = j
		e = x
		f = jG
		g = dt
		goto a
	}
	VY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	VZ = m.G9
	V0 = m.G1
	zg = *(*int32)(unsafe.Add(a, uint32(V0)+uint32(_consts[183])))
	if VY != VZ {
		goto iT
	}
	V1 = m.Env.PyDict_SetItem(m, j, zg, fl)
	a = m.M
	zh = V1
iU:
	if 0 <= zh {
		goto iV
	}
	c = 0
	d = j
	e = x
	f = jG
	g = dt
	goto a
iT:
	V2 = m.Env.PyObject_SetItem(m, j, zg, fl)
	a = m.M
	zh = V2
	goto iU
iV:
	jI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	zi = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < zi {
		goto db
	}
	zj = zi + -1
	*(*int32)(unsafe.Add(a, uint32(jI))) = zj
	if zj != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, jI)
	a = m.M
db:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fm
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fm
	dv = m.G1
	V3 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[184])))
	V4 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[34])))
	V5 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[1])))
	V6 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[185])))
	cr = Fn266(m, dv+708032, fm, V3, V4, V5, V6)
	a = m.M
	if cr == fm {
		Fe = dt
		goto dc
	}
	V7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cr
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dw
	V8 = m.G1
	V9 = *(*int32)(unsafe.Add(a, uint32(V8)+uint32(_consts[186])))
	Wa = Fn261(m, V9, b+100, -2147483647, dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Wa
	Fn236(m, dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dw
	zk = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < zk {
		goto dd
	}
	zl = zk + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = zl
	if zl != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
dd:
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if jJ != 0 {
		goto iW
	}
	cc = dw
	cd = j
	ce = x
	cf = 390
	goto r
dc:
	c = 0
	d = j
	e = x
	f = 390
	g = Fe
	goto a
iW:
	Wb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Wc = m.G9
	Wd = m.G1
	zm = *(*int32)(unsafe.Add(a, uint32(Wd)+uint32(_consts[187])))
	if Wb != Wc {
		goto iX
	}
	We = m.Env.PyDict_SetItem(m, j, zm, jJ)
	a = m.M
	zn = We
iY:
	dx = 1
	if zn < 0 {
		Fe = dx
		goto dc
	}
	jK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	zo = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < zo {
		goto de
	}
	zp = zo + -1
	*(*int32)(unsafe.Add(a, uint32(jK))) = zp
	if zp != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, jK)
	a = m.M
de:
	zq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = zq
	dy = m.G1
	Wg = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[188])))
	Wh = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[34])))
	Wi = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[1])))
	Wj = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[189])))
	bX = Fn266(m, dy+708048, zq, Wg, Wh, Wi, Wj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bX
	jL = 395
	if bX != 0 {
		goto iZ
	}
	c = 0
	d = j
	e = x
	f = jL
	g = dx
	goto a
iX:
	Wf = m.Env.PyObject_SetItem(m, j, zm, jJ)
	a = m.M
	zn = Wf
	goto iY
iZ:
	Wk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bX
	zr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = zr
	Wl = m.G1
	Wm = *(*int32)(unsafe.Add(a, uint32(Wl)+uint32(_consts[186])))
	zs = Fn261(m, Wm, b+100, -2147483647, zr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = zs
	zt = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < zt {
		fn = zs
		goto i0
	}
	zu = zt + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = zu
	if zu != 0 {
		goto i1
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
i1:
	Wn = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fn = Wn
i0:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if fn == 0 {
		c = 0
		d = j
		e = x
		f = jL
		g = dx
		goto a
	}
	Wo = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Wp = m.G9
	Wq = m.G1
	zv = *(*int32)(unsafe.Add(a, uint32(Wq)+uint32(_consts[190])))
	if Wo != Wp {
		goto i2
	}
	Wr = m.Env.PyDict_SetItem(m, j, zv, fn)
	a = m.M
	zw = Wr
i3:
	if 0 <= zw {
		goto i4
	}
	c = 0
	d = j
	e = x
	f = jL
	g = dx
	goto a
i2:
	Ws = m.Env.PyObject_SetItem(m, j, zv, fn)
	a = m.M
	zw = Ws
	goto i3
i4:
	jM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	zx = *(*int32)(unsafe.Add(a, uint32(jM)))
	if 1073741823 < zx {
		goto df
	}
	zy = zx + -1
	*(*int32)(unsafe.Add(a, uint32(jM))) = zy
	if zy != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, jM)
	a = m.M
df:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fo
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fo
	dz = m.G1
	Wt = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[191])))
	Wu = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[34])))
	Wv = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[1])))
	Ww = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[192])))
	cs = Fn266(m, dz+708064, fo, Wt, Wu, Wv, Ww)
	a = m.M
	if cs == fo {
		Fd = dx
		goto dg
	}
	Wx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cs
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dA
	Wy = m.G1
	Wz = *(*int32)(unsafe.Add(a, uint32(Wy)+uint32(_consts[186])))
	WA = Fn261(m, Wz, b+100, -2147483647, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = WA
	Fn236(m, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dA
	zz = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < zz {
		goto dh
	}
	zA = zz + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = zA
	if zA != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
dh:
	jN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if jN != 0 {
		goto i5
	}
	cc = dA
	cd = j
	ce = x
	cf = 403
	goto r
dg:
	c = 0
	d = j
	e = x
	f = 403
	g = Fd
	goto a
i5:
	WB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	WC = m.G9
	WD = m.G1
	zB = *(*int32)(unsafe.Add(a, uint32(WD)+uint32(_consts[193])))
	if WB != WC {
		goto i6
	}
	WE = m.Env.PyDict_SetItem(m, j, zB, jN)
	a = m.M
	zC = WE
i7:
	dB = 1
	if zC < 0 {
		Fd = dB
		goto dg
	}
	jO = *(*int32)(unsafe.Add(a, uint32(b)+92))
	zD = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < zD {
		goto di
	}
	zE = zD + -1
	*(*int32)(unsafe.Add(a, uint32(jO))) = zE
	if zE != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, jO)
	a = m.M
di:
	zF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = zF
	dC = m.G1
	WG = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[194])))
	WH = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[34])))
	WI = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[1])))
	WJ = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[195])))
	bY = Fn266(m, dC+708080, zF, WG, WH, WI, WJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bY
	jP = 411
	if bY != 0 {
		goto i8
	}
	c = 0
	d = j
	e = x
	f = jP
	g = dB
	goto a
i6:
	WF = m.Env.PyObject_SetItem(m, j, zB, jN)
	a = m.M
	zC = WF
	goto i7
i8:
	WK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bY
	zG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = zG
	WL = m.G1
	WM = *(*int32)(unsafe.Add(a, uint32(WL)+uint32(_consts[186])))
	zH = Fn261(m, WM, b+100, -2147483647, zG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = zH
	zI = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < zI {
		fp = zH
		goto i9
	}
	zJ = zI + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = zJ
	if zJ != 0 {
		goto ja
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
ja:
	WN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fp = WN
i9:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if fp == 0 {
		c = 0
		d = j
		e = x
		f = jP
		g = dB
		goto a
	}
	WO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	WP = m.G9
	WQ = m.G1
	zK = *(*int32)(unsafe.Add(a, uint32(WQ)+uint32(_consts[196])))
	if WO != WP {
		goto jb
	}
	WR = m.Env.PyDict_SetItem(m, j, zK, fp)
	a = m.M
	zL = WR
jc:
	if 0 <= zL {
		goto jd
	}
	c = 0
	d = j
	e = x
	f = jP
	g = dB
	goto a
jb:
	WS = m.Env.PyObject_SetItem(m, j, zK, fp)
	a = m.M
	zL = WS
	goto jc
jd:
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	zM = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if 1073741823 < zM {
		goto dj
	}
	zN = zM + -1
	*(*int32)(unsafe.Add(a, uint32(jQ))) = zN
	if zN != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, jQ)
	a = m.M
dj:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fq
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fq
	dD = m.G1
	WT = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[197])))
	WU = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[34])))
	WV = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[1])))
	WW = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[198])))
	ct = Fn266(m, dD+708096, fq, WT, WU, WV, WW)
	a = m.M
	if ct == fq {
		Fc = dB
		goto dk
	}
	WX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ct
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dE
	WY = m.G1
	WZ = *(*int32)(unsafe.Add(a, uint32(WY)+uint32(_consts[186])))
	W0 = Fn261(m, WZ, b+100, -2147483647, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = W0
	Fn236(m, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dE
	zO = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < zO {
		goto dl
	}
	zP = zO + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = zP
	if zP != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
dl:
	jR = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if jR != 0 {
		goto je
	}
	cc = dE
	cd = j
	ce = x
	cf = 416
	goto r
dk:
	c = 0
	d = j
	e = x
	f = 416
	g = Fc
	goto a
je:
	W1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	W2 = m.G9
	W3 = m.G1
	zQ = *(*int32)(unsafe.Add(a, uint32(W3)+uint32(_consts[199])))
	if W1 != W2 {
		goto jf
	}
	W4 = m.Env.PyDict_SetItem(m, j, zQ, jR)
	a = m.M
	zR = W4
jg:
	dF = 1
	if zR < 0 {
		Fc = dF
		goto dk
	}
	jS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	zS = *(*int32)(unsafe.Add(a, uint32(jS)))
	if 1073741823 < zS {
		goto dm
	}
	zT = zS + -1
	*(*int32)(unsafe.Add(a, uint32(jS))) = zT
	if zT != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, jS)
	a = m.M
dm:
	zU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = zU
	dG = m.G1
	W6 = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[200])))
	W7 = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[34])))
	W8 = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[1])))
	W9 = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[201])))
	bZ = Fn266(m, dG+708112, zU, W6, W7, W8, W9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bZ
	jT = 421
	if bZ != 0 {
		goto jh
	}
	c = 0
	d = j
	e = x
	f = jT
	g = dF
	goto a
jf:
	W5 = m.Env.PyObject_SetItem(m, j, zQ, jR)
	a = m.M
	zR = W5
	goto jg
jh:
	Xa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bZ
	zV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = zV
	Xb = m.G1
	Xc = *(*int32)(unsafe.Add(a, uint32(Xb)+uint32(_consts[186])))
	zW = Fn261(m, Xc, b+100, -2147483647, zV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = zW
	zX = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < zX {
		fr = zW
		goto ji
	}
	zY = zX + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = zY
	if zY != 0 {
		goto jj
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
jj:
	Xd = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fr = Xd
ji:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if fr == 0 {
		c = 0
		d = j
		e = x
		f = jT
		g = dF
		goto a
	}
	Xe = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Xf = m.G9
	Xg = m.G1
	zZ = *(*int32)(unsafe.Add(a, uint32(Xg)+uint32(_consts[202])))
	if Xe != Xf {
		goto jk
	}
	Xh = m.Env.PyDict_SetItem(m, j, zZ, fr)
	a = m.M
	z0 = Xh
jl:
	if 0 <= z0 {
		goto jm
	}
	c = 0
	d = j
	e = x
	f = jT
	g = dF
	goto a
jk:
	Xi = m.Env.PyObject_SetItem(m, j, zZ, fr)
	a = m.M
	z0 = Xi
	goto jl
jm:
	jU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	z1 = *(*int32)(unsafe.Add(a, uint32(jU)))
	if 1073741823 < z1 {
		goto dn
	}
	z2 = z1 + -1
	*(*int32)(unsafe.Add(a, uint32(jU))) = z2
	if z2 != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, jU)
	a = m.M
dn:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fs
	dH = m.G1
	Xj = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[203])))
	Xk = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[34])))
	Xl = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[1])))
	Xm = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[204])))
	cu = Fn266(m, dH+708128, fs, Xj, Xk, Xl, Xm)
	a = m.M
	if cu == fs {
		Fb = dF
		goto do
	}
	Xn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cu
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dI
	Xo = m.G1
	Xp = *(*int32)(unsafe.Add(a, uint32(Xo)+uint32(_consts[186])))
	Xq = Fn261(m, Xp, b+100, -2147483647, dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Xq
	Fn236(m, dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dI
	z3 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < z3 {
		goto dp
	}
	z4 = z3 + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = z4
	if z4 != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
dp:
	jV = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if jV != 0 {
		goto jn
	}
	cc = dI
	cd = j
	ce = x
	cf = 429
	goto r
do:
	c = 0
	d = j
	e = x
	f = 429
	g = Fb
	goto a
jn:
	Xr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Xs = m.G9
	Xt = m.G1
	z5 = *(*int32)(unsafe.Add(a, uint32(Xt)+uint32(_consts[205])))
	if Xr != Xs {
		goto jo
	}
	Xu = m.Env.PyDict_SetItem(m, j, z5, jV)
	a = m.M
	z6 = Xu
jp:
	if 0 <= z6 {
		goto jq
	}
	Fb = 1
	goto do
jo:
	Xv = m.Env.PyObject_SetItem(m, j, z5, jV)
	a = m.M
	z6 = Xv
	goto jp
jq:
	jW = *(*int32)(unsafe.Add(a, uint32(b)+92))
	z7 = *(*int32)(unsafe.Add(a, uint32(jW)))
	if 1073741823 < z7 {
		goto dq
	}
	z8 = z7 + -1
	*(*int32)(unsafe.Add(a, uint32(jW))) = z8
	if z8 != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, jW)
	a = m.M
dq:
	jX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = jX
	dJ = m.G1
	Xw = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[206])))
	Xx = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[34])))
	Xy = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[1])))
	Xz = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[207])))
	jY = Fn266(m, dJ+708144, jX, Xw, Xx, Xy, Xz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = jY
	if jY == 0 {
		cc = jX
		cd = j
		ce = x
		cf = 434
		goto r
	}
	XA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jY)
	a = m.M
	XB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	XC = m.G9
	XD = m.G1
	z9 = *(*int32)(unsafe.Add(a, uint32(XD)+uint32(_consts[208])))
	Aa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if XB != XC {
		goto jr
	}
	XE = m.Env.PyDict_SetItem(m, j, z9, Aa)
	a = m.M
	Ab = XE
js:
	if 0 <= Ab {
		goto jt
	}
	c = 0
	d = j
	e = x
	f = 434
	g = 1
	goto a
jr:
	XF = m.Env.PyObject_SetItem(m, j, z9, Aa)
	a = m.M
	Ab = XF
	goto js
jt:
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Ac = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if 1073741823 < Ac {
		goto dr
	}
	Ad = Ac + -1
	*(*int32)(unsafe.Add(a, uint32(jZ))) = Ad
	if Ad != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, jZ)
	a = m.M
dr:
	Ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Ae
	XG = m.G1
	XH = *(*int32)(unsafe.Add(a, uint32(XG)+uint32(_consts[41])))
	XI = *(*int32)(unsafe.Add(a, uint32(b)+80))
	j0 = Fn268(m, x, XH, XI, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j0
	if j0 == 0 {
		cc = Ae
		cd = j
		ce = x
		cf = 361
		goto r
	}
	XJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j0)
	a = m.M
	i = 1
	Af = m.G1
	XK = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[1])))
	XL = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[41])))
	XM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	XN = m.Env.PyDict_SetItem(m, XK, XL, XM)
	a = m.M
	if !(0 <= XN) {
		c = 0
		d = j
		e = x
		f = 361
		g = i
		goto a
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Ag = *(*int32)(unsafe.Add(a, uint32(j1)))
	if 1073741823 < Ag {
		goto ds
	}
	Ah = Ag + -1
	*(*int32)(unsafe.Add(a, uint32(j1))) = Ah
	if Ah != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, j1)
	a = m.M
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	Ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Ai {
		goto dt
	}
	Aj = Ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Aj
	if Aj != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
dt:
	Ak = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Ak {
		goto du
	}
	Al = Ak + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = Al
	if Al != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
du:
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Am = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < Am {
		goto dv
	}
	An = Am + -1
	*(*int32)(unsafe.Add(a, uint32(j2))) = An
	if An != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, j2)
	a = m.M
dv:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cv
	j3 = m.G1
	XO = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[4])))
	Ao = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[209])))
	XP = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[34])))
	Ap = Fn267(m, cv, XO, Ao, Ao, XP, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Ap
	j4 = 441
	if Ap == cv {
		p = cv
		q = j4
		r = i
		goto c
	}
	a1 = m.Env.PyDict_New(m)
	a = m.M
	if a1 == 0 {
		p = cv
		q = 443
		r = i
		goto c
	}
	XQ = m.G1
	XR = *(*int32)(unsafe.Add(a, uint32(XQ)+uint32(_consts[91])))
	XS = m.G14
	XT = m.Env.PyDict_SetItem(m, a1, XR, XS)
	a = m.M
	if XT < 0 {
		goto dw
	}
	dK = m.G1
	Aq = 0
	XU = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[210])))
	XV = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[34])))
	XW = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[1])))
	XX = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[211])))
	ad = Fn266(m, dK+708160, Aq, XU, XV, XW, XX)
	a = m.M
	if ad == Aq {
		goto dw
	}
	XY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	XZ = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(XZ)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = j5
	Ar = *(*int32)(unsafe.Add(a, uint32(j5)))
	if 1073741823 < Ar {
		goto ju
	}
	*(*int32)(unsafe.Add(a, uint32(j5))) = Ar + 1
ju:
	*(*int32)(unsafe.Add(a, uint32(ad)+68)) = a1
	dL = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dL {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dL + 1
	if dL == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dL
	if dL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
O:
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	X0 = *(*int32)(unsafe.Add(a, uint32(j6)+4))
	X1 = m.G9
	X2 = m.G1
	As = *(*int32)(unsafe.Add(a, uint32(X2)+uint32(_consts[213])))
	if X0 != X1 {
		goto jv
	}
	X3 = m.Env.PyDict_SetItem(m, j6, As, ad)
	a = m.M
	At = X3
jw:
	if 0 <= At {
		goto jx
	}
	Au = 0
	c = Au
	d = ad
	e = Au
	f = 443
	g = i
	goto a
dw:
	Fa = 0
	c = Fa
	d = Fa
	e = a1
	f = 443
	g = i
	goto a
jv:
	X4 = m.Env.PyObject_SetItem(m, j6, As, ad)
	a = m.M
	At = X4
	goto jw
jx:
	Av = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < Av {
		goto dx
	}
	Aw = Av + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = Aw
	if Aw != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
dx:
	Ax = 0
	dM = m.G1
	X5 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[214])))
	X6 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[34])))
	X7 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[1])))
	X8 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[215])))
	aq = Fn266(m, dM+708176, Ax, X5, X6, X7, X8)
	a = m.M
	if aq == 0 {
		p = Ax
		q = 464
		r = i
		goto c
	}
	X9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	Ya = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(Ya)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(aq)+64)) = j7
	Ay = *(*int32)(unsafe.Add(a, uint32(j7)))
	if 1073741823 < Ay {
		goto jy
	}
	*(*int32)(unsafe.Add(a, uint32(j7))) = Ay + 1
jy:
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Yb = *(*int32)(unsafe.Add(a, uint32(j8)+4))
	Yc = m.G9
	Yd = m.G1
	Az = *(*int32)(unsafe.Add(a, uint32(Yd)+uint32(_consts[217])))
	if Yb != Yc {
		goto jz
	}
	Ye = m.Env.PyDict_SetItem(m, j8, Az, aq)
	a = m.M
	AA = Ye
jA:
	if 0 <= AA {
		goto jB
	}
	AB = 0
	c = AB
	d = aq
	e = AB
	f = 464
	g = i
	goto a
jz:
	Yf = m.Env.PyObject_SetItem(m, j8, Az, aq)
	a = m.M
	AA = Yf
	goto jA
jB:
	AC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < AC {
		goto dy
	}
	AD = AC + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = AD
	if AD != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
dy:
	AE = 0
	dN = m.G1
	Yg = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[218])))
	Yh = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[34])))
	Yi = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[1])))
	Yj = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[219])))
	a2 = Fn266(m, dN+708192, AE, Yg, Yh, Yi, Yj)
	a = m.M
	if a2 == 0 {
		p = AE
		q = 482
		r = i
		goto c
	}
	Yk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Yl = *(*int32)(unsafe.Add(a, uint32(j9)+4))
	Ym = m.G9
	Yn = m.G1
	AF = *(*int32)(unsafe.Add(a, uint32(Yn)+uint32(_consts[220])))
	if Yl != Ym {
		goto jC
	}
	Yo = m.Env.PyDict_SetItem(m, j9, AF, a2)
	a = m.M
	AG = Yo
jD:
	if 0 <= AG {
		goto jE
	}
	AH = 0
	c = AH
	d = a2
	e = AH
	f = 482
	g = i
	goto a
jC:
	Yp = m.Env.PyObject_SetItem(m, j9, AF, a2)
	a = m.M
	AG = Yp
	goto jD
jE:
	AI = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < AI {
		goto dz
	}
	AJ = AI + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = AJ
	if AJ != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
dz:
	AK = 0
	dO = m.G1
	Yq = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[221])))
	Yr = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[34])))
	Ys = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[1])))
	Yt = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[222])))
	a3 = Fn266(m, dO+708208, AK, Yq, Yr, Ys, Yt)
	a = m.M
	if a3 == 0 {
		p = AK
		q = 544
		r = i
		goto c
	}
	Yu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	ka = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Yv = *(*int32)(unsafe.Add(a, uint32(ka)+4))
	Yw = m.G9
	Yx = m.G1
	AL = *(*int32)(unsafe.Add(a, uint32(Yx)+uint32(_consts[223])))
	if Yv != Yw {
		goto jF
	}
	Yy = m.Env.PyDict_SetItem(m, ka, AL, a3)
	a = m.M
	AM = Yy
jG:
	if 0 <= AM {
		goto jH
	}
	AN = 0
	c = AN
	d = a3
	e = AN
	f = 544
	g = i
	goto a
jF:
	Yz = m.Env.PyObject_SetItem(m, ka, AL, a3)
	a = m.M
	AM = Yz
	goto jG
jH:
	AO = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < AO {
		goto dA
	}
	AP = AO + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = AP
	if AP != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
dA:
	AQ = m.G1
	YA = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[4])))
	YB = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[209])))
	YC = *(*int32)(unsafe.Add(a, uint32(b)+80))
	YD = m.G8
	b0 = Fn268(m, YD, YB, YA, YC)
	a = m.M
	if b0 == 0 {
		es = j4
		et = i
		goto u
	}
	YE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b0)
	a = m.M
	AR = m.G1
	YF = *(*int32)(unsafe.Add(a, uint32(AR)+uint32(_consts[1])))
	YG = *(*int32)(unsafe.Add(a, uint32(AR)+uint32(_consts[209])))
	YH = m.Env.PyDict_SetItem(m, YF, YG, b0)
	a = m.M
	if 0 <= YH {
		goto jI
	}
	AS = 0
	c = AS
	d = b0
	e = AS
	f = j4
	g = i
	goto a
u:
	u = 0
	v = es
	w = et
	goto d
jI:
	AT = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < AT {
		goto dB
	}
	AU = AT + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = AU
	if AU != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
dB:
	kb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	AV = *(*int32)(unsafe.Add(a, uint32(kb)))
	if 1073741823 < AV {
		goto dC
	}
	AW = AV + -1
	*(*int32)(unsafe.Add(a, uint32(kb))) = AW
	if AW != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, kb)
	a = m.M
dC:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dP
	kc = m.G1
	YI = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[4])))
	AX = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[224])))
	YJ = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[34])))
	AY = Fn267(m, dP, YI, AX, AX, YJ, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = AY
	kd = 556
	if AY == dP {
		p = dP
		q = kd
		r = i
		goto c
	}
	AZ = 0
	dQ = m.G1
	YK = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[225])))
	YL = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[34])))
	YM = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[1])))
	YN = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[226])))
	ar = Fn266(m, dQ+708224, AZ, YK, YL, YM, YN)
	a = m.M
	if ar == 0 {
		p = AZ
		q = 557
		r = i
		goto c
	}
	YO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	YP = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(YP)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(ar)+64)) = ke
	A0 = *(*int32)(unsafe.Add(a, uint32(ke)))
	if 1073741823 < A0 {
		goto jJ
	}
	*(*int32)(unsafe.Add(a, uint32(ke))) = A0 + 1
jJ:
	kf = *(*int32)(unsafe.Add(a, uint32(b)+80))
	YQ = *(*int32)(unsafe.Add(a, uint32(kf)+4))
	YR = m.G9
	YS = m.G1
	A1 = *(*int32)(unsafe.Add(a, uint32(YS)+uint32(_consts[213])))
	if YQ != YR {
		goto jK
	}
	YT = m.Env.PyDict_SetItem(m, kf, A1, ar)
	a = m.M
	A2 = YT
jL:
	if 0 <= A2 {
		goto jM
	}
	A3 = 0
	c = A3
	d = ar
	e = A3
	f = 557
	g = i
	goto a
jK:
	YU = m.Env.PyObject_SetItem(m, kf, A1, ar)
	a = m.M
	A2 = YU
	goto jL
jM:
	A4 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < A4 {
		goto dD
	}
	A5 = A4 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = A5
	if A5 != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
dD:
	A6 = 0
	dR = m.G1
	YV = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[228])))
	YW = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[34])))
	YX = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[1])))
	YY = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[229])))
	a4 = Fn266(m, dR+708240, A6, YV, YW, YX, YY)
	a = m.M
	if a4 == 0 {
		p = A6
		q = 563
		r = i
		goto c
	}
	YZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	kg = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y0 = *(*int32)(unsafe.Add(a, uint32(kg)+4))
	Y1 = m.G9
	Y2 = m.G1
	A7 = *(*int32)(unsafe.Add(a, uint32(Y2)+uint32(_consts[230])))
	if Y0 != Y1 {
		goto jN
	}
	Y3 = m.Env.PyDict_SetItem(m, kg, A7, a4)
	a = m.M
	A8 = Y3
jO:
	if 0 <= A8 {
		goto jP
	}
	A9 = 0
	c = A9
	d = a4
	e = A9
	f = 563
	g = i
	goto a
jN:
	Y4 = m.Env.PyObject_SetItem(m, kg, A7, a4)
	a = m.M
	A8 = Y4
	goto jO
jP:
	Ba = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < Ba {
		goto dE
	}
	Bb = Ba + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = Bb
	if Bb != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
dE:
	Bc = 0
	dS = m.G1
	Y5 = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[231])))
	Y6 = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[34])))
	Y7 = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[1])))
	Y8 = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[232])))
	a5 = Fn266(m, dS+708256, Bc, Y5, Y6, Y7, Y8)
	a = m.M
	if a5 == 0 {
		p = Bc
		q = 575
		r = i
		goto c
	}
	Y9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	kh = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Za = *(*int32)(unsafe.Add(a, uint32(kh)+4))
	Zb = m.G9
	Zc = m.G1
	Bd = *(*int32)(unsafe.Add(a, uint32(Zc)+uint32(_consts[233])))
	if Za != Zb {
		goto jQ
	}
	Zd = m.Env.PyDict_SetItem(m, kh, Bd, a5)
	a = m.M
	Be = Zd
jR:
	if 0 <= Be {
		goto jS
	}
	Bf = 0
	c = Bf
	d = a5
	e = Bf
	f = 575
	g = i
	goto a
jQ:
	Ze = m.Env.PyObject_SetItem(m, kh, Bd, a5)
	a = m.M
	Be = Ze
	goto jR
jS:
	Bg = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < Bg {
		goto dF
	}
	Bh = Bg + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = Bh
	if Bh != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
dF:
	Bi = 0
	dT = m.G1
	Zf = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[234])))
	Zg = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[34])))
	Zh = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[1])))
	Zi = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[235])))
	a6 = Fn266(m, dT+708272, Bi, Zf, Zg, Zh, Zi)
	a = m.M
	if a6 == 0 {
		p = Bi
		q = 578
		r = i
		goto c
	}
	Zj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	ki = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Zk = *(*int32)(unsafe.Add(a, uint32(ki)+4))
	Zl = m.G9
	Zm = m.G1
	Bj = *(*int32)(unsafe.Add(a, uint32(Zm)+uint32(_consts[236])))
	if Zk != Zl {
		goto jT
	}
	Zn = m.Env.PyDict_SetItem(m, ki, Bj, a6)
	a = m.M
	Bk = Zn
jU:
	if 0 <= Bk {
		goto jV
	}
	Bl = 0
	c = Bl
	d = a6
	e = Bl
	f = 578
	g = i
	goto a
jT:
	Zo = m.Env.PyObject_SetItem(m, ki, Bj, a6)
	a = m.M
	Bk = Zo
	goto jU
jV:
	Bm = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < Bm {
		goto dG
	}
	Bn = Bm + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = Bn
	if Bn != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
dG:
	Bo = m.G1
	Zp = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[4])))
	Zq = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[224])))
	Zr = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Zs = m.G8
	b1 = Fn268(m, Zs, Zq, Zp, Zr)
	a = m.M
	if b1 == 0 {
		es = kd
		et = i
		goto u
	}
	Zt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b1)
	a = m.M
	Bp = m.G1
	Zu = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[1])))
	Zv = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[224])))
	Zw = m.Env.PyDict_SetItem(m, Zu, Zv, b1)
	a = m.M
	if !(0 <= Zw) {
		Bq = 0
		c = Bq
		d = b1
		e = Bq
		f = kd
		g = i
		goto a
	}
	Br = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < Br {
		goto dH
	}
	Bs = Br + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = Bs
	if Bs != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
dH:
	kj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Bt = *(*int32)(unsafe.Add(a, uint32(kj)))
	if 1073741823 < Bt {
		goto dI
	}
	Bu = Bt + -1
	*(*int32)(unsafe.Add(a, uint32(kj))) = Bu
	if Bu != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, kj)
	a = m.M
dI:
	kk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kk
	kl = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kl
	cw = 659
	if kl == kk {
		p = kk
		q = cw
		r = i
		goto c
	}
	Bv = 0
	Zx = m.G1
	Zy = *(*int32)(unsafe.Add(a, uint32(Zx)+uint32(_consts[237])))
	Zz = m.G5
	ZA = m.Env.PyDict_SetItem(m, kl, Zy, Zz)
	a = m.M
	if ZA < Bv {
		p = Bv
		q = cw
		r = i
		goto c
	}
	ZB = m.G1
	Bw = 0
	ZC = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ZD = *(*int32)(unsafe.Add(a, uint32(ZB)+uint32(_consts[88])))
	ZE = m.G5
	ZF = m.Env.PyDict_SetItem(m, ZC, ZD, ZE)
	a = m.M
	if ZF < Bw {
		p = Bw
		q = cw
		r = i
		goto c
	}
	ZG = m.G1
	Bx = 0
	ZH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ZI = *(*int32)(unsafe.Add(a, uint32(ZG)+uint32(_consts[89])))
	ZJ = m.G14
	ZK = m.Env.PyDict_SetItem(m, ZH, ZI, ZJ)
	a = m.M
	if ZK < Bx {
		p = Bx
		q = cw
		r = i
		goto c
	}
	dU = m.G1
	By = 0
	ZL = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[40])))
	ZM = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[34])))
	ZN = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[1])))
	ZO = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[238])))
	a7 = Fn266(m, dU+708288, By, ZL, ZM, ZN, ZO)
	a = m.M
	if a7 == By {
		s = cw
		t = i
		goto e
	}
	ZP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	km = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(a7)+68)) = km
	Bz = *(*int32)(unsafe.Add(a, uint32(km)))
	if 1073741823 < Bz {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(km))) = Bz + 1
	kn = *(*int32)(unsafe.Add(a, uint32(b)+80))
	BA = *(*int32)(unsafe.Add(a, uint32(kn)))
	if 1073741823 < BA {
		goto P
	}
	BB = BA + -1
	*(*int32)(unsafe.Add(a, uint32(kn))) = BB
	if BB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, kn)
	a = m.M
P:
	BC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = BC
	BD = m.G1
	ZQ = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[1])))
	ZR = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[40])))
	ZS = m.Env.PyDict_SetItem(m, ZQ, ZR, a7)
	a = m.M
	if !(BC <= ZS) {
		BE = 0
		c = BE
		d = a7
		e = BE
		f = cw
		g = i
		goto a
	}
	BF = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < BF {
		goto dJ
	}
	BG = BF + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = BG
	if BG != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
dJ:
	BH = 689
	dV = m.G1
	BI = 0
	ZT = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[239])))
	ZU = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[34])))
	ZV = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[1])))
	ZW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[240])))
	b2 = Fn266(m, dV+708304, BI, ZT, ZU, ZV, ZW)
	a = m.M
	if b2 == BI {
		s = BH
		t = i
		goto e
	}
	ZX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b2)
	a = m.M
	BJ = m.G1
	ZY = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[1])))
	ZZ = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[239])))
	Z0 = m.Env.PyDict_SetItem(m, ZY, ZZ, b2)
	a = m.M
	if !(0 <= Z0) {
		BK = 0
		c = BK
		d = b2
		e = BK
		f = BH
		g = i
		goto a
	}
	BL = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < BL {
		goto dK
	}
	BM = BL + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = BM
	if BM != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
dK:
	BN = 710
	dW = m.G1
	BO = 0
	Z1 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[241])))
	Z2 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[34])))
	Z3 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[1])))
	Z4 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[242])))
	b3 = Fn266(m, dW+708320, BO, Z1, Z2, Z3, Z4)
	a = m.M
	if b3 == BO {
		s = BN
		t = i
		goto e
	}
	Z5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b3)
	a = m.M
	BP = m.G1
	Z6 = *(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[1])))
	Z7 = *(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[241])))
	Z8 = m.Env.PyDict_SetItem(m, Z6, Z7, b3)
	a = m.M
	if !(0 <= Z8) {
		BQ = 0
		c = BQ
		d = b3
		e = BQ
		f = BN
		g = i
		goto a
	}
	BR = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < BR {
		goto dL
	}
	BS = BR + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = BS
	if BS != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
dL:
	BT = 722
	dX = m.G1
	BU = 0
	Z9 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[243])))
	aaa = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[34])))
	aab = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[1])))
	aac = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[244])))
	b4 = Fn266(m, dX+708336, BU, Z9, aaa, aab, aac)
	a = m.M
	if b4 == BU {
		s = BT
		t = i
		goto e
	}
	aad = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b4)
	a = m.M
	BV = m.G1
	aae = *(*int32)(unsafe.Add(a, uint32(BV)+uint32(_consts[1])))
	aaf = *(*int32)(unsafe.Add(a, uint32(BV)+uint32(_consts[243])))
	aag = m.Env.PyDict_SetItem(m, aae, aaf, b4)
	a = m.M
	if !(0 <= aag) {
		BW = 0
		c = BW
		d = b4
		e = BW
		f = BT
		g = i
		goto a
	}
	BX = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < BX {
		goto dM
	}
	BY = BX + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = BY
	if BY != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
dM:
	BZ = 736
	dY = m.G1
	B0 = 0
	aah = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[245])))
	aai = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[34])))
	aaj = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[1])))
	aak = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[246])))
	b5 = Fn266(m, dY+708352, B0, aah, aai, aaj, aak)
	a = m.M
	if b5 == B0 {
		s = BZ
		t = i
		goto e
	}
	aal = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b5)
	a = m.M
	B1 = m.G1
	aam = *(*int32)(unsafe.Add(a, uint32(B1)+uint32(_consts[1])))
	aan = *(*int32)(unsafe.Add(a, uint32(B1)+uint32(_consts[245])))
	aao = m.Env.PyDict_SetItem(m, aam, aan, b5)
	a = m.M
	if !(0 <= aao) {
		B2 = 0
		c = B2
		d = b5
		e = B2
		f = BZ
		g = i
		goto a
	}
	B3 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < B3 {
		goto dN
	}
	B4 = B3 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = B4
	if B4 != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
dN:
	B5 = 745
	dZ = m.G1
	B6 = 0
	aap = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[247])))
	aaq = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[34])))
	aar = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[1])))
	aas = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[248])))
	b6 = Fn266(m, dZ+708368, B6, aap, aaq, aar, aas)
	a = m.M
	if b6 == B6 {
		s = B5
		t = i
		goto e
	}
	aat = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b6)
	a = m.M
	B7 = m.G1
	aau = *(*int32)(unsafe.Add(a, uint32(B7)+uint32(_consts[1])))
	aav = *(*int32)(unsafe.Add(a, uint32(B7)+uint32(_consts[247])))
	aaw = m.Env.PyDict_SetItem(m, aau, aav, b6)
	a = m.M
	if !(0 <= aaw) {
		B8 = 0
		c = B8
		d = b6
		e = B8
		f = B5
		g = i
		goto a
	}
	B9 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < B9 {
		goto dO
	}
	Ca = B9 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = Ca
	if Ca != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
dO:
	Cb = 761
	d0 = m.G1
	Cc = 0
	aax = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[249])))
	aay = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[34])))
	aaz = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[1])))
	aaA = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[250])))
	b7 = Fn266(m, d0+708384, Cc, aax, aay, aaz, aaA)
	a = m.M
	if b7 == Cc {
		s = Cb
		t = i
		goto e
	}
	aaB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b7)
	a = m.M
	Cd = m.G1
	aaC = *(*int32)(unsafe.Add(a, uint32(Cd)+uint32(_consts[1])))
	aaD = *(*int32)(unsafe.Add(a, uint32(Cd)+uint32(_consts[249])))
	aaE = m.Env.PyDict_SetItem(m, aaC, aaD, b7)
	a = m.M
	if !(0 <= aaE) {
		Ce = 0
		c = Ce
		d = b7
		e = Ce
		f = Cb
		g = i
		goto a
	}
	Cf = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < Cf {
		goto dP
	}
	Cg = Cf + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = Cg
	if Cg != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
dP:
	Ch = 766
	d1 = m.G1
	Ci = 0
	aaF = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[251])))
	aaG = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[34])))
	aaH = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[1])))
	aaI = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[252])))
	a8 = Fn266(m, d1+708400, Ci, aaF, aaG, aaH, aaI)
	a = m.M
	if a8 == Ci {
		s = Ch
		t = i
		goto e
	}
	aaJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	aaK = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(aaK)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(a8)+64)) = ko
	Cj = *(*int32)(unsafe.Add(a, uint32(ko)))
	if 1073741823 < Cj {
		goto jW
	}
	*(*int32)(unsafe.Add(a, uint32(ko))) = Cj + 1
jW:
	Ck = m.G1
	aaL = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[1])))
	aaM = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[251])))
	aaN = m.Env.PyDict_SetItem(m, aaL, aaM, a8)
	a = m.M
	if !(0 <= aaN) {
		Cl = 0
		c = Cl
		d = a8
		e = Cl
		f = Ch
		g = i
		goto a
	}
	Cm = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < Cm {
		goto dQ
	}
	Cn = Cm + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = Cn
	if Cn != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
dQ:
	kp = 822
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		es = kp
		et = i
		goto u
	}
	aaO = m.G1
	aaP = *(*int32)(unsafe.Add(a, uint32(aaO)+uint32(_consts[86])))
	aaQ = m.G5
	aaR = m.Env.PyDict_SetItem(m, T, aaP, aaQ)
	a = m.M
	if aaR < 0 {
		goto s
	}
	aaS = m.G1
	aaT = *(*int32)(unsafe.Add(a, uint32(aaS)+uint32(_consts[88])))
	aaU = m.G14
	aaV = m.Env.PyDict_SetItem(m, T, aaT, aaU)
	a = m.M
	if aaV < 0 {
		goto s
	}
	aaW = m.G1
	aaX = *(*int32)(unsafe.Add(a, uint32(aaW)+uint32(_consts[89])))
	aaY = m.G14
	aaZ = m.Env.PyDict_SetItem(m, T, aaX, aaY)
	a = m.M
	if aaZ < 0 {
		goto s
	}
	aa0 = m.G1
	aa1 = *(*int32)(unsafe.Add(a, uint32(aa0)+uint32(_consts[90])))
	aa2 = m.G14
	aa3 = m.Env.PyDict_SetItem(m, T, aa1, aa2)
	a = m.M
	if aa3 < 0 {
		goto s
	}
	aa4 = m.G1
	aa5 = *(*int32)(unsafe.Add(a, uint32(aa4)+uint32(_consts[91])))
	aa6 = m.G14
	aa7 = m.Env.PyDict_SetItem(m, T, aa5, aa6)
	a = m.M
	if aa7 < 0 {
		goto s
	}
	d2 = m.G1
	Co = 0
	aa8 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[254])))
	aa9 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[34])))
	aba = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[1])))
	abb = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[255])))
	kq = Fn266(m, d2+708416, Co, aa8, aa9, aba, abb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kq
	if kq == Co {
		goto s
	}
	abc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kq)
	a = m.M
	abd = m.G1
	Cp = *(*int32)(unsafe.Add(a, uint32(b)+80))
	kr = *(*int32)(unsafe.Add(a, uint32(abd)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(Cp)+64)) = kr
	Cq = *(*int32)(unsafe.Add(a, uint32(kr)))
	if 1073741823 < Cq {
		Cr = Cp
		goto jX
	}
	*(*int32)(unsafe.Add(a, uint32(kr))) = Cq + 1
	abe = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Cr = abe
jX:
	*(*int32)(unsafe.Add(a, uint32(Cr)+68)) = T
	d3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d3 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = d3 + 1
	if d3 == 1073741823 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = d3
	if d3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Q:
	Cs = m.G1
	abf = *(*int32)(unsafe.Add(a, uint32(Cs)+uint32(_consts[1])))
	abg = *(*int32)(unsafe.Add(a, uint32(Cs)+uint32(_consts[254])))
	abh = *(*int32)(unsafe.Add(a, uint32(b)+80))
	abi = m.Env.PyDict_SetItem(m, abf, abg, abh)
	a = m.M
	if abi < 0 {
		k = kp
		l = i
		goto b
	}
	ks = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Ct = *(*int32)(unsafe.Add(a, uint32(ks)))
	if 1073741823 < Ct {
		goto dR
	}
	Cu = Ct + -1
	*(*int32)(unsafe.Add(a, uint32(ks))) = Cu
	if Cu != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, ks)
	a = m.M
dR:
	Cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Cv
	kt = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kt
	as = 847
	if kt == Cv {
		s = as
		t = i
		goto e
	}
	abj = m.G1
	abk = *(*int32)(unsafe.Add(a, uint32(abj)+uint32(_consts[86])))
	abl = m.G5
	abm = m.Env.PyDict_SetItem(m, kt, abk, abl)
	a = m.M
	if abm < 0 {
		s = as
		t = i
		goto e
	}
	abn = m.G1
	abo = *(*int32)(unsafe.Add(a, uint32(b)+80))
	abp = *(*int32)(unsafe.Add(a, uint32(abn)+uint32(_consts[87])))
	abq = m.G5
	abr = m.Env.PyDict_SetItem(m, abo, abp, abq)
	a = m.M
	if abr < 0 {
		s = as
		t = i
		goto e
	}
	abs = m.G1
	abt = *(*int32)(unsafe.Add(a, uint32(b)+80))
	abu = *(*int32)(unsafe.Add(a, uint32(abs)+uint32(_consts[88])))
	abv = m.G14
	abw = m.Env.PyDict_SetItem(m, abt, abu, abv)
	a = m.M
	if abw < 0 {
		s = as
		t = i
		goto e
	}
	abx = m.G1
	aby = *(*int32)(unsafe.Add(a, uint32(b)+80))
	abz = *(*int32)(unsafe.Add(a, uint32(abx)+uint32(_consts[89])))
	abA = m.G14
	abB = m.Env.PyDict_SetItem(m, aby, abz, abA)
	a = m.M
	if abB < 0 {
		s = as
		t = i
		goto e
	}
	abC = m.G1
	abD = *(*int32)(unsafe.Add(a, uint32(b)+80))
	abE = *(*int32)(unsafe.Add(a, uint32(abC)+uint32(_consts[90])))
	abF = m.G14
	abG = m.Env.PyDict_SetItem(m, abD, abE, abF)
	a = m.M
	if abG < 0 {
		s = as
		t = i
		goto e
	}
	abH = m.G1
	abI = *(*int32)(unsafe.Add(a, uint32(b)+80))
	abJ = *(*int32)(unsafe.Add(a, uint32(abH)+uint32(_consts[91])))
	abK = m.G14
	abL = m.Env.PyDict_SetItem(m, abI, abJ, abK)
	a = m.M
	if abL < 0 {
		s = as
		t = i
		goto e
	}
	d4 = m.G1
	Cw = 0
	abM = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[257])))
	abN = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[34])))
	abO = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[1])))
	abP = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[258])))
	a9 = Fn266(m, d4+708432, Cw, abM, abN, abO, abP)
	a = m.M
	if a9 == Cw {
		s = as
		t = i
		goto e
	}
	abQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a9)
	a = m.M
	ku = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(a9)+68)) = ku
	Cx = *(*int32)(unsafe.Add(a, uint32(ku)))
	if 1073741823 < Cx {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ku))) = Cx + 1
	kv = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Cy = *(*int32)(unsafe.Add(a, uint32(kv)))
	if 1073741823 < Cy {
		goto R
	}
	Cz = Cy + -1
	*(*int32)(unsafe.Add(a, uint32(kv))) = Cz
	if Cz != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, kv)
	a = m.M
R:
	CA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = CA
	CB = m.G1
	abR = *(*int32)(unsafe.Add(a, uint32(CB)+uint32(_consts[1])))
	abS = *(*int32)(unsafe.Add(a, uint32(CB)+uint32(_consts[257])))
	abT = m.Env.PyDict_SetItem(m, abR, abS, a9)
	a = m.M
	if CA <= abT {
		goto jY
	}
	CC = 0
	c = CC
	d = a9
	e = CC
	f = as
	g = i
	goto a
s:
	E9 = 0
	c = E9
	d = T
	e = E9
	f = kp
	g = i
	goto a
jY:
	CD = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < CD {
		goto dS
	}
	CE = CD + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = CE
	if CE != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
dS:
	CF = 862
	d5 = m.G1
	CG = 0
	abU = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[259])))
	abV = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[34])))
	abW = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[1])))
	abX = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[260])))
	ba = Fn266(m, d5+708448, CG, abU, abV, abW, abX)
	a = m.M
	if ba == CG {
		s = CF
		t = i
		goto e
	}
	abY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ba)
	a = m.M
	abZ = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(abZ)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(ba)+64)) = kw
	CH = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < CH {
		goto jZ
	}
	*(*int32)(unsafe.Add(a, uint32(kw))) = CH + 1
jZ:
	CI = m.G1
	ab0 = *(*int32)(unsafe.Add(a, uint32(CI)+uint32(_consts[1])))
	ab1 = *(*int32)(unsafe.Add(a, uint32(CI)+uint32(_consts[259])))
	ab2 = m.Env.PyDict_SetItem(m, ab0, ab1, ba)
	a = m.M
	if !(0 <= ab2) {
		CJ = 0
		c = CJ
		d = ba
		e = CJ
		f = CF
		g = i
		goto a
	}
	CK = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < CK {
		goto dT
	}
	CL = CK + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = CL
	if CL != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
dT:
	CM = 0
	kx = m.G1
	ab3 = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[1])))
	ab4 = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[262])))
	ab5 = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[263])))
	ab6 = m.Env.PyDict_SetItem(m, ab3, ab4, ab5)
	a = m.M
	if !(CM <= ab6) {
		u = CM
		v = 877
		w = i
		goto d
	}
	CN = 879
	d6 = m.G1
	CO = 0
	ab7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[264])))
	ab8 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[34])))
	ab9 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[1])))
	aca = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[265])))
	b8 = Fn266(m, d6+708464, CO, ab7, ab8, ab9, aca)
	a = m.M
	if b8 == CO {
		s = CN
		t = i
		goto e
	}
	acb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b8)
	a = m.M
	CP = m.G1
	acc = *(*int32)(unsafe.Add(a, uint32(CP)+uint32(_consts[1])))
	acd = *(*int32)(unsafe.Add(a, uint32(CP)+uint32(_consts[264])))
	ace = m.Env.PyDict_SetItem(m, acc, acd, b8)
	a = m.M
	if !(0 <= ace) {
		CQ = 0
		c = CQ
		d = b8
		e = CQ
		f = CN
		g = i
		goto a
	}
	CR = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < CR {
		goto dU
	}
	CS = CR + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = CS
	if CS != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
dU:
	CT = 891
	d7 = m.G1
	CU = 0
	acf = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[266])))
	acg = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[34])))
	ach = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[1])))
	aci = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[267])))
	b9 = Fn266(m, d7+708480, CU, acf, acg, ach, aci)
	a = m.M
	if b9 == CU {
		s = CT
		t = i
		goto e
	}
	acj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b9)
	a = m.M
	CV = m.G1
	ack = *(*int32)(unsafe.Add(a, uint32(CV)+uint32(_consts[1])))
	acl = *(*int32)(unsafe.Add(a, uint32(CV)+uint32(_consts[266])))
	acm = m.Env.PyDict_SetItem(m, ack, acl, b9)
	a = m.M
	if !(0 <= acm) {
		CW = 0
		c = CW
		d = b9
		e = CW
		f = CT
		g = i
		goto a
	}
	CX = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < CX {
		goto dV
	}
	CY = CX + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = CY
	if CY != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
dV:
	ky = 908
	P = m.Env.PyDict_New(m)
	a = m.M
	if P == 0 {
		es = ky
		et = i
		goto u
	}
	CZ = m.G1
	acn = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[268])))
	aco = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[269])))
	acp = m.Env.PyDict_SetItem(m, P, acn, aco)
	a = m.M
	if acp < 0 {
		goto p
	}
	C0 = m.G1
	acq = *(*int32)(unsafe.Add(a, uint32(C0)+uint32(_consts[270])))
	acr = *(*int32)(unsafe.Add(a, uint32(C0)+uint32(_consts[4])))
	acs = m.Env.PyDict_SetItem(m, P, acq, acr)
	a = m.M
	if acs < 0 {
		goto p
	}
	act = m.G1
	acu = *(*int32)(unsafe.Add(a, uint32(act)+uint32(_consts[271])))
	acv = m.G5
	acw = m.Env.PyDict_SetItem(m, P, acu, acv)
	a = m.M
	if acw < 0 {
		goto p
	}
	acx = m.G1
	acy = *(*int32)(unsafe.Add(a, uint32(acx)+uint32(_consts[272])))
	acz = m.G5
	acA = m.Env.PyDict_SetItem(m, P, acy, acz)
	a = m.M
	if acA < 0 {
		goto p
	}
	acB = m.G1
	acC = *(*int32)(unsafe.Add(a, uint32(acB)+uint32(_consts[273])))
	acD = m.G5
	acE = m.Env.PyDict_SetItem(m, P, acC, acD)
	a = m.M
	if acE < 0 {
		goto p
	}
	acF = m.G1
	acG = *(*int32)(unsafe.Add(a, uint32(acF)+uint32(_consts[274])))
	acH = m.G5
	acI = m.Env.PyDict_SetItem(m, P, acG, acH)
	a = m.M
	if acI < 0 {
		goto p
	}
	d8 = m.G1
	C1 = 0
	acJ = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[275])))
	acK = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[34])))
	acL = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[1])))
	acM = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[276])))
	kz = Fn266(m, d8+708496, C1, acJ, acK, acL, acM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kz
	if kz == C1 {
		goto p
	}
	acN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kz)
	a = m.M
	acO = m.G1
	C2 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	kA = *(*int32)(unsafe.Add(a, uint32(acO)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(C2)+64)) = kA
	C3 = *(*int32)(unsafe.Add(a, uint32(kA)))
	if 1073741823 < C3 {
		C4 = C2
		goto j0
	}
	*(*int32)(unsafe.Add(a, uint32(kA))) = C3 + 1
	acP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	C4 = acP
j0:
	*(*int32)(unsafe.Add(a, uint32(C4)+68)) = P
	d9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d9 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = d9 + 1
	if d9 == 1073741823 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = d9
	if d9 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
S:
	C5 = m.G1
	acQ = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[1])))
	acR = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[275])))
	acS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	acT = m.Env.PyDict_SetItem(m, acQ, acR, acS)
	a = m.M
	if acT < 0 {
		k = ky
		l = i
		goto b
	}
	kB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	C6 = *(*int32)(unsafe.Add(a, uint32(kB)))
	if 1073741823 < C6 {
		goto dW
	}
	C7 = C6 + -1
	*(*int32)(unsafe.Add(a, uint32(kB))) = C7
	if C7 != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, kB)
	a = m.M
dW:
	kC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kC
	ea = m.G1
	acU = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[278])))
	acV = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[34])))
	acW = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[1])))
	acX = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[279])))
	kD = Fn266(m, ea+708512, kC, acU, acV, acW, acX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kD
	C8 = 925
	if kD == kC {
		s = C8
		t = i
		goto e
	}
	acY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kD)
	a = m.M
	acZ = m.G1
	C9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	kE = *(*int32)(unsafe.Add(a, uint32(acZ)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(C9)+64)) = kE
	Da = *(*int32)(unsafe.Add(a, uint32(kE)))
	if 1073741823 < Da {
		Db = C9
		goto j1
	}
	*(*int32)(unsafe.Add(a, uint32(kE))) = Da + 1
	ac0 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Db = ac0
j1:
	Dc = m.G1
	ac1 = *(*int32)(unsafe.Add(a, uint32(Dc)+uint32(_consts[1])))
	ac2 = *(*int32)(unsafe.Add(a, uint32(Dc)+uint32(_consts[278])))
	ac3 = m.Env.PyDict_SetItem(m, ac1, ac2, Db)
	a = m.M
	if ac3 < 0 {
		k = C8
		l = i
		goto b
	}
	kF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Dd = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < Dd {
		goto dX
	}
	De = Dd + -1
	*(*int32)(unsafe.Add(a, uint32(kF))) = De
	if De != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, kF)
	a = m.M
dX:
	kG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kG
	eb = m.G1
	ac4 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[280])))
	ac5 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[34])))
	ac6 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[1])))
	ac7 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[281])))
	kH = Fn266(m, eb+708528, kG, ac4, ac5, ac6, ac7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kH
	Df = 934
	if kH == kG {
		s = Df
		t = i
		goto e
	}
	ac8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kH)
	a = m.M
	Dg = m.G1
	ac9 = *(*int32)(unsafe.Add(a, uint32(Dg)+uint32(_consts[1])))
	ada = *(*int32)(unsafe.Add(a, uint32(Dg)+uint32(_consts[280])))
	adb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	adc = m.Env.PyDict_SetItem(m, ac9, ada, adb)
	a = m.M
	if adc < 0 {
		k = Df
		l = i
		goto b
	}
	kI = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Dh = *(*int32)(unsafe.Add(a, uint32(kI)))
	if 1073741823 < Dh {
		goto dY
	}
	Di = Dh + -1
	*(*int32)(unsafe.Add(a, uint32(kI))) = Di
	if Di != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, kI)
	a = m.M
dY:
	Dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Dj
	add = m.G1
	ade = *(*int32)(unsafe.Add(a, uint32(add)+uint32(_consts[254])))
	kJ = Fn259(m, ade)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kJ
	Dk = 938
	if kJ == Dj {
		s = Dk
		t = i
		goto e
	}
	Dl = m.G1
	adf = *(*int32)(unsafe.Add(a, uint32(Dl)+uint32(_consts[1])))
	adg = *(*int32)(unsafe.Add(a, uint32(Dl)+uint32(_consts[36])))
	adh = m.Env.PyDict_SetItem(m, adf, adg, kJ)
	a = m.M
	if adh < 0 {
		k = Dk
		l = i
		goto b
	}
	kK = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Dm = *(*int32)(unsafe.Add(a, uint32(kK)))
	if 1073741823 < Dm {
		goto dZ
	}
	Dn = Dm + -1
	*(*int32)(unsafe.Add(a, uint32(kK))) = Dn
	if Dn != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, kK)
	a = m.M
dZ:
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ft
	kL = m.G1
	adi = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[1])))
	adj = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[282])))
	adk = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[105])))
	adl = m.Env.PyDict_SetItem(m, adi, adj, adk)
	a = m.M
	if ft <= adl {
		goto j2
	}
	u = ft
	v = 942
	w = i
	goto d
p:
	E8 = 0
	c = E8
	d = P
	e = E8
	f = ky
	g = i
	goto a
j2:
	adm = m.G1
	adn = *(*int32)(unsafe.Add(a, uint32(adm)+uint32(_consts[282])))
	kM = Fn259(m, adn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kM
	fu = 944
	if kM == 0 {
		z = ft
		A = fu
		B = i
		goto f
	}
	o = 1
	ado = m.G1
	adp = *(*int32)(unsafe.Add(a, uint32(ado)+uint32(_consts[95])))
	Do = 0
	cx = Fn272(m, kM, adp, o, Do)
	a = m.M
	if cx == Do {
		s = fu
		t = o
		goto e
	}
	kN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Dp = *(*int32)(unsafe.Add(a, uint32(kN)))
	if 1073741823 < Dp {
		goto d0
	}
	Dq = Dp + -1
	*(*int32)(unsafe.Add(a, uint32(kN))) = Dq
	if Dq != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, kN)
	a = m.M
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	adq = m.G1
	adr = *(*int32)(unsafe.Add(a, uint32(adq)+uint32(_consts[97])))
	Dr = Fn273(m, adr, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Dr
	if Dr == 0 {
		Ds = 0
		c = Ds
		d = cx
		e = Ds
		f = fu
		g = o
		goto a
	}
	Dt = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < Dt {
		goto d1
	}
	Du = Dt + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = Du
	if Du != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
d1:
	Dv = m.G1
	ads = *(*int32)(unsafe.Add(a, uint32(Dv)+uint32(_consts[1])))
	adt = *(*int32)(unsafe.Add(a, uint32(Dv)+uint32(_consts[283])))
	adu = *(*int32)(unsafe.Add(a, uint32(b)+80))
	adv = m.Env.PyDict_SetItem(m, ads, adt, adu)
	a = m.M
	if adv < 0 {
		k = fu
		l = o
		goto b
	}
	kO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Dw = *(*int32)(unsafe.Add(a, uint32(kO)))
	if 1073741823 < Dw {
		goto d2
	}
	Dx = Dw + -1
	*(*int32)(unsafe.Add(a, uint32(kO))) = Dx
	if Dx != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, kO)
	a = m.M
d2:
	kP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kP
	ec = m.G1
	adw = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[284])))
	adx = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[34])))
	ady = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[1])))
	adz = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[285])))
	kQ = Fn266(m, ec+708544, kP, adw, adx, ady, adz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kQ
	Dy = 946
	if kQ == kP {
		s = Dy
		t = o
		goto e
	}
	adA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kQ)
	a = m.M
	Dz = m.G1
	adB = *(*int32)(unsafe.Add(a, uint32(Dz)+uint32(_consts[1])))
	adC = *(*int32)(unsafe.Add(a, uint32(Dz)+uint32(_consts[284])))
	adD = *(*int32)(unsafe.Add(a, uint32(b)+80))
	adE = m.Env.PyDict_SetItem(m, adB, adC, adD)
	a = m.M
	if adE < 0 {
		k = Dy
		l = o
		goto b
	}
	kR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	DA = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < DA {
		goto d3
	}
	DB = DA + -1
	*(*int32)(unsafe.Add(a, uint32(kR))) = DB
	if DB != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, kR)
	a = m.M
d3:
	kS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kS
	ed = m.G1
	adF = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[38])))
	adG = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[34])))
	adH = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[1])))
	adI = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[286])))
	kT = Fn266(m, ed+708560, kS, adF, adG, adH, adI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kT
	DC = 977
	if kT == kS {
		s = DC
		t = o
		goto e
	}
	adJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kT)
	a = m.M
	DD = m.G1
	adK = *(*int32)(unsafe.Add(a, uint32(DD)+uint32(_consts[1])))
	adL = *(*int32)(unsafe.Add(a, uint32(DD)+uint32(_consts[38])))
	adM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	adN = m.Env.PyDict_SetItem(m, adK, adL, adM)
	a = m.M
	if adN < 0 {
		k = DC
		l = o
		goto b
	}
	kU = *(*int32)(unsafe.Add(a, uint32(b)+80))
	DE = *(*int32)(unsafe.Add(a, uint32(kU)))
	if 1073741823 < DE {
		goto d4
	}
	DF = DE + -1
	*(*int32)(unsafe.Add(a, uint32(kU))) = DF
	if DF != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, kU)
	a = m.M
d4:
	kV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kV
	ee = m.G1
	adO = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[37])))
	adP = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[34])))
	adQ = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[1])))
	adR = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[287])))
	kW = Fn266(m, ee+708576, kV, adO, adP, adQ, adR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kW
	DG = 993
	if kW == kV {
		s = DG
		t = o
		goto e
	}
	adS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kW)
	a = m.M
	DH = m.G1
	adT = *(*int32)(unsafe.Add(a, uint32(DH)+uint32(_consts[1])))
	adU = *(*int32)(unsafe.Add(a, uint32(DH)+uint32(_consts[37])))
	adV = *(*int32)(unsafe.Add(a, uint32(b)+80))
	adW = m.Env.PyDict_SetItem(m, adT, adU, adV)
	a = m.M
	if adW < 0 {
		k = DG
		l = o
		goto b
	}
	kX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	DI = *(*int32)(unsafe.Add(a, uint32(kX)))
	if 1073741823 < DI {
		goto d5
	}
	DJ = DI + -1
	*(*int32)(unsafe.Add(a, uint32(kX))) = DJ
	if DJ != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, kX)
	a = m.M
d5:
	kY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kY
	ef = m.G1
	adX = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[288])))
	adY = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[34])))
	adZ = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[1])))
	ad0 = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[289])))
	kZ = Fn266(m, ef+708592, kY, adX, adY, adZ, ad0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kZ
	DK = 1007
	if kZ == kY {
		s = DK
		t = o
		goto e
	}
	ad1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kZ)
	a = m.M
	DL = m.G1
	ad2 = *(*int32)(unsafe.Add(a, uint32(DL)+uint32(_consts[1])))
	ad3 = *(*int32)(unsafe.Add(a, uint32(DL)+uint32(_consts[288])))
	ad4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ad5 = m.Env.PyDict_SetItem(m, ad2, ad3, ad4)
	a = m.M
	if ad5 < 0 {
		k = DK
		l = o
		goto b
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	DM = *(*int32)(unsafe.Add(a, uint32(k0)))
	if 1073741823 < DM {
		goto d6
	}
	DN = DM + -1
	*(*int32)(unsafe.Add(a, uint32(k0))) = DN
	if DN != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, k0)
	a = m.M
d6:
	k1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k1
	eg = m.G1
	ad6 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[290])))
	ad7 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[34])))
	ad8 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[1])))
	ad9 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[291])))
	k2 = Fn266(m, eg+708608, k1, ad6, ad7, ad8, ad9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k2
	DO = 1033
	if k2 == k1 {
		s = DO
		t = o
		goto e
	}
	aea = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k2)
	a = m.M
	DP = m.G1
	aeb = *(*int32)(unsafe.Add(a, uint32(DP)+uint32(_consts[1])))
	aec = *(*int32)(unsafe.Add(a, uint32(DP)+uint32(_consts[290])))
	aed = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aee = m.Env.PyDict_SetItem(m, aeb, aec, aed)
	a = m.M
	if aee < 0 {
		k = DO
		l = o
		goto b
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	DQ = *(*int32)(unsafe.Add(a, uint32(k3)))
	if 1073741823 < DQ {
		goto d7
	}
	DR = DQ + -1
	*(*int32)(unsafe.Add(a, uint32(k3))) = DR
	if DR != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, k3)
	a = m.M
d7:
	DS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = DS
	fv = m.G1
	aef = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[4])))
	DT = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[42])))
	aeg = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[34])))
	aeh = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[292])))
	DU = Fn267(m, DS, aef, DT, DT, aeg, aeh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = DU
	if DU == 0 {
		s = 1049
		t = o
		goto e
	}
	k4 = 1057
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q == 0 {
		s = k4
		t = o
		goto e
	}
	aei = m.G1
	aej = *(*int32)(unsafe.Add(a, uint32(aei)+uint32(_consts[237])))
	aek = m.G5
	ael = m.Env.PyDict_SetItem(m, Q, aej, aek)
	a = m.M
	if ael < 0 {
		goto q
	}
	aem = m.G1
	aen = *(*int32)(unsafe.Add(a, uint32(aem)+uint32(_consts[293])))
	aeo = m.G5
	aep = m.Env.PyDict_SetItem(m, Q, aen, aeo)
	a = m.M
	if aep < 0 {
		goto q
	}
	aeq = m.G1
	aer = *(*int32)(unsafe.Add(a, uint32(aeq)+uint32(_consts[88])))
	aes = m.G14
	aet = m.Env.PyDict_SetItem(m, Q, aer, aes)
	a = m.M
	if aet < 0 {
		goto q
	}
	aeu = m.G1
	aev = *(*int32)(unsafe.Add(a, uint32(aeu)+uint32(_consts[89])))
	aew = m.G14
	aex = m.Env.PyDict_SetItem(m, Q, aev, aew)
	a = m.M
	if aex < 0 {
		goto q
	}
	aey = m.G1
	aez = *(*int32)(unsafe.Add(a, uint32(aey)+uint32(_consts[90])))
	aeA = m.G14
	aeB = m.Env.PyDict_SetItem(m, Q, aez, aeA)
	a = m.M
	if aeB < 0 {
		goto q
	}
	aeC = m.G1
	aeD = *(*int32)(unsafe.Add(a, uint32(aeC)+uint32(_consts[91])))
	aeE = m.G14
	aeF = m.Env.PyDict_SetItem(m, Q, aeD, aeE)
	a = m.M
	if aeF < 0 {
		goto q
	}
	eh = m.G1
	DV = 0
	aeG = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[294])))
	aeH = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[34])))
	aeI = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[1])))
	aeJ = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[295])))
	at = Fn266(m, eh+708624, DV, aeG, aeH, aeI, aeJ)
	a = m.M
	if at == DV {
		goto q
	}
	aeK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+68)) = Q
	ei = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ei {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ei + 1
	if ei == 1073741823 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ei
	if ei != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
T:
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aeL = *(*int32)(unsafe.Add(a, uint32(k5)+4))
	aeM = m.G9
	aeN = m.G1
	DW = *(*int32)(unsafe.Add(a, uint32(aeN)+uint32(_consts[213])))
	if aeL != aeM {
		goto j3
	}
	aeO = m.Env.PyDict_SetItem(m, k5, DW, at)
	a = m.M
	DX = aeO
j4:
	if 0 <= DX {
		goto j5
	}
	DY = 0
	c = DY
	d = DY
	e = at
	f = k4
	g = o
	goto a
q:
	E7 = 0
	c = E7
	d = Q
	e = E7
	f = k4
	g = o
	goto a
j3:
	aeP = m.Env.PyObject_SetItem(m, k5, DW, at)
	a = m.M
	DX = aeP
	goto j4
j5:
	DZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < DZ {
		goto d8
	}
	D0 = DZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = D0
	if D0 != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
d8:
	D1 = 1074
	ej = m.G1
	D2 = 0
	aeQ = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[296])))
	aeR = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[34])))
	aeS = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[1])))
	aeT = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[297])))
	bb = Fn266(m, ej+708640, D2, aeQ, aeR, aeS, aeT)
	a = m.M
	if bb == D2 {
		s = D1
		t = o
		goto e
	}
	aeU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aeV = *(*int32)(unsafe.Add(a, uint32(k6)+4))
	aeW = m.G9
	aeX = m.G1
	D3 = *(*int32)(unsafe.Add(a, uint32(aeX)+uint32(_consts[298])))
	if aeV != aeW {
		goto j6
	}
	aeY = m.Env.PyDict_SetItem(m, k6, D3, bb)
	a = m.M
	D4 = aeY
j7:
	if 0 <= D4 {
		goto j8
	}
	D5 = 0
	c = D5
	d = D5
	e = bb
	f = D1
	g = o
	goto a
j6:
	aeZ = m.Env.PyObject_SetItem(m, k6, D3, bb)
	a = m.M
	D4 = aeZ
	goto j7
j8:
	D6 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < D6 {
		goto d9
	}
	D7 = D6 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = D7
	if D7 != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
d9:
	D8 = 1089
	ek = m.G1
	D9 = 0
	ae0 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[299])))
	ae1 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[34])))
	ae2 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[1])))
	ae3 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[300])))
	bc = Fn266(m, ek+708656, D9, ae0, ae1, ae2, ae3)
	a = m.M
	if bc == D9 {
		k = D8
		l = o
		goto b
	}
	ae4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bc)
	a = m.M
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ae5 = *(*int32)(unsafe.Add(a, uint32(k7)+4))
	ae6 = m.G9
	ae7 = m.G1
	Ea = *(*int32)(unsafe.Add(a, uint32(ae7)+uint32(_consts[126])))
	if ae5 != ae6 {
		goto j9
	}
	ae8 = m.Env.PyDict_SetItem(m, k7, Ea, bc)
	a = m.M
	Eb = ae8
ka:
	if 0 <= Eb {
		goto kb
	}
	Ec = 0
	c = Ec
	d = Ec
	e = bc
	f = D8
	g = o
	goto a
j9:
	ae9 = m.Env.PyObject_SetItem(m, k7, Ea, bc)
	a = m.M
	Eb = ae9
	goto ka
kb:
	Ed = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < Ed {
		goto ea
	}
	Ee = Ed + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = Ee
	if Ee != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ea:
	fw = 1093
	au = m.Env.PyDict_New(m)
	a = m.M
	if au == 0 {
		es = fw
		et = o
		goto u
	}
	afa = m.G1
	afb = *(*int32)(unsafe.Add(a, uint32(afa)+uint32(_consts[88])))
	afc = m.G14
	afd = m.Env.PyDict_SetItem(m, au, afb, afc)
	a = m.M
	if afd < 0 {
		goto U
	}
	afe = m.G1
	aff = *(*int32)(unsafe.Add(a, uint32(afe)+uint32(_consts[89])))
	afg = m.G14
	afh = m.Env.PyDict_SetItem(m, au, aff, afg)
	a = m.M
	if afh < 0 {
		goto U
	}
	el = m.G1
	afi = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[301])))
	afj = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[34])))
	afk = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[1])))
	afl = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[302])))
	bd = Fn266(m, el+708672, 2, afi, afj, afk, afl)
	a = m.M
	if bd == 0 {
		goto U
	}
	afm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+68)) = au
	em = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < em {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = em + 1
	if em == 1073741823 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = em
	if em != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
V:
	ca = Fn274(m, bd)
	a = m.M
	if ca != 0 {
		goto kc
	}
	Ef = 0
	c = Ef
	d = bd
	e = Ef
	f = fw
	g = o
	goto a
U:
	E6 = 0
	c = E6
	d = E6
	e = au
	f = fw
	g = o
	goto a
kc:
	Eg = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < Eg {
		goto eb
	}
	Eh = Eg + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = Eh
	if Eh != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
eb:
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	afn = *(*int32)(unsafe.Add(a, uint32(k8)+4))
	afo = m.G9
	afp = m.G1
	Ei = *(*int32)(unsafe.Add(a, uint32(afp)+uint32(_consts[303])))
	if afn != afo {
		goto kd
	}
	afq = m.Env.PyDict_SetItem(m, k8, Ei, ca)
	a = m.M
	Ej = afq
ke:
	if 0 <= Ej {
		goto kf
	}
	Ek = 0
	c = Ek
	d = Ek
	e = ca
	f = fw
	g = o
	goto a
kd:
	afr = m.Env.PyObject_SetItem(m, k8, Ei, ca)
	a = m.M
	Ej = afr
	goto ke
kf:
	El = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < El {
		goto ec
	}
	Em = El + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = Em
	if Em != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
ec:
	En = 1102
	en = m.G1
	Eo = 0
	afs = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[304])))
	aft = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[34])))
	afu = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[1])))
	afv = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[305])))
	be = Fn266(m, en+708688, Eo, afs, aft, afu, afv)
	a = m.M
	if be == Eo {
		k = En
		l = o
		goto b
	}
	afw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, be)
	a = m.M
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	afx = *(*int32)(unsafe.Add(a, uint32(k9)+4))
	afy = m.G9
	afz = m.G1
	Ep = *(*int32)(unsafe.Add(a, uint32(afz)+uint32(_consts[306])))
	if afx != afy {
		goto kg
	}
	afA = m.Env.PyDict_SetItem(m, k9, Ep, be)
	a = m.M
	Eq = afA
kh:
	if 0 <= Eq {
		goto ki
	}
	Er = 0
	c = Er
	d = Er
	e = be
	f = En
	g = o
	goto a
kg:
	afB = m.Env.PyObject_SetItem(m, k9, Ep, be)
	a = m.M
	Eq = afB
	goto kh
ki:
	Es = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < Es {
		goto ed
	}
	Et = Es + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = Et
	if Et != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ed:
	Eu = 1106
	eo = m.G1
	Ev = 0
	afC = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[307])))
	afD = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[34])))
	afE = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[1])))
	afF = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[308])))
	bf = Fn266(m, eo+708704, Ev, afC, afD, afE, afF)
	a = m.M
	if bf == Ev {
		k = Eu
		l = o
		goto b
	}
	afG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bf)
	a = m.M
	la = *(*int32)(unsafe.Add(a, uint32(b)+80))
	afH = *(*int32)(unsafe.Add(a, uint32(la)+4))
	afI = m.G9
	afJ = m.G1
	Ew = *(*int32)(unsafe.Add(a, uint32(afJ)+uint32(_consts[34])))
	if afH != afI {
		goto kj
	}
	afK = m.Env.PyDict_SetItem(m, la, Ew, bf)
	a = m.M
	Ex = afK
kk:
	if 0 <= Ex {
		goto kl
	}
	Ey = 0
	c = Ey
	d = Ey
	e = bf
	f = Eu
	g = o
	goto a
kj:
	afL = m.Env.PyObject_SetItem(m, la, Ew, bf)
	a = m.M
	Ex = afL
	goto kk
kl:
	Ez = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < Ez {
		goto ee
	}
	EA = Ez + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = EA
	if EA != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ee:
	EB = m.G1
	afM = *(*int32)(unsafe.Add(a, uint32(EB)+uint32(_consts[4])))
	afN = *(*int32)(unsafe.Add(a, uint32(EB)+uint32(_consts[42])))
	afO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	afP = m.G8
	cb = Fn268(m, afP, afN, afM, afO)
	a = m.M
	if cb == 0 {
		u = 0
		v = 1049
		w = o
		goto d
	}
	afQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cb)
	a = m.M
	EC = m.G1
	afR = *(*int32)(unsafe.Add(a, uint32(EC)+uint32(_consts[1])))
	afS = *(*int32)(unsafe.Add(a, uint32(EC)+uint32(_consts[42])))
	afT = m.Env.PyDict_SetItem(m, afR, afS, cb)
	a = m.M
	if !(0 <= afT) {
		ED = 0
		c = ED
		d = ED
		e = cb
		f = 1049
		g = o
		goto a
	}
	EE = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < EE {
		goto ef
	}
	EF = EE + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = EF
	if EF != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
ef:
	lb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	EG = *(*int32)(unsafe.Add(a, uint32(lb)))
	if 1073741823 < EG {
		goto eg
	}
	EH = EG + -1
	*(*int32)(unsafe.Add(a, uint32(lb))) = EH
	if EH != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, lb)
	a = m.M
eg:
	lc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lc
	ep = m.G1
	afU = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[309])))
	afV = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[34])))
	afW = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[1])))
	afX = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[310])))
	ld = Fn266(m, ep+708720, lc, afU, afV, afW, afX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ld
	EI = 1146
	if ld == lc {
		k = EI
		l = o
		goto b
	}
	afY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ld)
	a = m.M
	afZ = m.G1
	EJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	le = *(*int32)(unsafe.Add(a, uint32(afZ)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(EJ)+64)) = le
	EK = *(*int32)(unsafe.Add(a, uint32(le)))
	if 1073741823 < EK {
		EL = EJ
		goto km
	}
	*(*int32)(unsafe.Add(a, uint32(le))) = EK + 1
	af0 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	EL = af0
km:
	EM = m.G1
	af1 = *(*int32)(unsafe.Add(a, uint32(EM)+uint32(_consts[1])))
	af2 = *(*int32)(unsafe.Add(a, uint32(EM)+uint32(_consts[309])))
	af3 = m.Env.PyDict_SetItem(m, af1, af2, EL)
	a = m.M
	if af3 < 0 {
		k = EI
		l = o
		goto b
	}
	lf = *(*int32)(unsafe.Add(a, uint32(b)+80))
	EN = *(*int32)(unsafe.Add(a, uint32(lf)))
	if 1073741823 < EN {
		goto eh
	}
	EO = EN + -1
	*(*int32)(unsafe.Add(a, uint32(lf))) = EO
	if EO != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, lf)
	a = m.M
eh:
	EP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = EP
	af4 = m.G1
	af5 = *(*int32)(unsafe.Add(a, uint32(af4)+uint32(_consts[11])))
	lg = Fn259(m, af5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lg
	EQ = 1171
	if lg == EP {
		k = EQ
		l = o
		goto b
	}
	af6 = m.G1
	af7 = *(*int32)(unsafe.Add(a, uint32(af6)+uint32(_consts[12])))
	ER = Fn275(m, lg, af7)
	a = m.M
	if ER < 0 {
		k = EQ
		l = o
		goto b
	}
	lh = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ES = *(*int32)(unsafe.Add(a, uint32(lh)))
	if 1073741823 < ES {
		goto ei
	}
	ET = ES + -1
	*(*int32)(unsafe.Add(a, uint32(lh))) = ET
	if ET != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, lh)
	a = m.M
ei:
	EU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = EU
	if ER == EU {
		goto kn
	}
	EV = 1172
	af8 = m.G1
	af9 = *(*int32)(unsafe.Add(a, uint32(af8)+uint32(_consts[309])))
	eq = Fn259(m, af9)
	a = m.M
	if eq == 0 {
		k = EV
		l = o
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	EW = 0
	EX = Fn261(m, eq, b+100, -2147483648, EW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = EX
	EY = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < EY {
		er = EX
		goto ko
	}
	EZ = EY + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = EZ
	if EZ != 0 {
		goto kp
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
kp:
	aga = *(*int32)(unsafe.Add(a, uint32(b)+80))
	er = aga
ko:
	li = 0
	if er == li {
		c = EW
		d = li
		e = li
		f = EV
		g = o
		goto a
	}
	E0 = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < E0 {
		goto ej
	}
	E1 = E0 + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = E1
	if E1 != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
kn:
	lj = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lj
	if lj == 0 {
		goto ag
	}
	E2 = 0
	E3 = m.G1
	agb = *(*int32)(unsafe.Add(a, uint32(E3)+uint32(_consts[1])))
	agc = *(*int32)(unsafe.Add(a, uint32(E3)+uint32(_consts[311])))
	agd = m.Env.PyDict_SetItem(m, agb, agc, lj)
	a = m.M
	if !(E2 <= agd) {
		FP = 0
		FQ = E2
		FR = 1
		goto ah
	}
	lk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	E4 = *(*int32)(unsafe.Add(a, uint32(lk)))
	if 1073741823 < E4 {
		aD = b
		goto n
	}
	E5 = E4 + -1
	*(*int32)(unsafe.Add(a, uint32(lk))) = E5
	if E5 != 0 {
		aD = b
		goto n
	}
	m.Env.X_Py_Dealloc(m, lk)
	a = m.M
	aD = b
	goto n
gP:
	Fx = Fw + -1
	*(*int32)(unsafe.Add(a, uint32(lx))) = Fx
	if Fx != 0 {
		c = lz
		d = 0
		e = V
		f = Y
		g = ly
		goto a
	}
	m.Env.X_Py_Dealloc(m, lx)
	a = m.M
	c = lz
	d = 0
	e = V
	f = Y
	g = ly
	goto a
eo:
	agx = m.Env.PyErr_Occurred(m)
	a = m.M
	if agx != 0 {
		aD = U
		goto n
	}
	agy = m.G1
	agz = m.G3
	agA = *(*int32)(unsafe.Add(a, uint32(agz)))
	m.Env.PyErr_SetString(m, agA, agy+22678)
	a = m.M
	aD = U
	goto n
eq:
	Gh = 0
	goto er
}
func Fn3282(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn3283(m, b)
	a = m.M
	return c
}
func Fn5702(m *base.Module, l0 int32) int32 {
	a := m.M
	var p8, b, p9, fx, qa, qb, qc, fy, fz, dd, de, fA, fB, fC, fD, fE int32
	var fF, d8, qd, qe, qf, qg, d9, fG, ea, fH, qh, fI, eb, qi, ec, qj int32
	var fJ, ed, fK, fL, ee, fM, fN, ef, O, cw, fO, fP, eg, qk, ql, bA int32
	var df, a6, qm, qn, fQ, fR, qo, fS, fT, eh, cx, qp, qq, ei, dg, ej int32
	var ek, dh, di, el, em, dj, en, qr, qs, fU, fV, dk, qt, dl, fW, fX int32
	var qu, fY, fZ, eo, dm, f0, qv, f1, f2, ep, eq, f3, f4, f5, f6, f7 int32
	var er, es, qw, qx, qy, f8, et, qz, f9, qA, ga, qB, gb, qC, cy, cz int32
	var gc, gd, ge, gf, gg, qD, gh, qE, qF, qG, gi, cA, gj, gk, gl, gm int32
	var qH, qI, gn, qJ, qK, eu, qL, gp, qM, qN, qO, ev, qP, qQ, qR, qS int32
	var ew, qT, qU, gq, qV, qW, qX, qY, qZ, q0, q1, q2, q3, q4, dn, q5 int32
	var q6, bB, gr, q7, q8, q9, gs, gt, ex, ey, ra, rb, bC, gu, rc, rd int32
	var re, gv, gw, ez, rf, rg, bD, gx, rh, ri, rj, gy, gz, do, rk, rl int32
	var bE, gA, rm, rn, ro, gB, gC, gD, rp, dp, rq, a7, gE, rr, gF, bF int32
	var gG, rs, rt, ru, gH, gI, gJ, gK, eA, rv, rw, rx, aq, gL, gM, dq int32
	var gN, bG, gO, ry, rz, rA, gP, gQ, bH, gR, rB, rC, rD, gS, gT, gU int32
	var gV, dr, rE, rF, rG, rH, P, eB, gW, gX, bI, gY, bJ, gZ, rI, rJ int32
	var rK, g0, g1, bK, g2, rL, rM, rN, g3, g4, bL, g5, rO, rP, rQ, g6 int32
	var g7, g8, g9, ha, rR, bM, rS, a8, hb, rT, hc, bN, hd, rU, rV, rW int32
	var he, hf, hg, hh, a9, rX, rY, rZ, r0, r1, r2, r3, bO, bP, r4, r5 int32
	var r6, r7, r8, r9, eC, hi, bQ, sa, sb, sc, hj, hk, hl, hm, hn, eD int32
	var sd, se, sf, ar, ho, hp, ds, hq, bR, hr, sg, sh, si, hs, ht, bS int32
	var hu, sj, sk, sl, hv, hw, hx, hy, ba, sm, sn, so, sp, sq, sr, ss int32
	var bT, bU, st, su, sv, sw, sx, sy, eE, hz, bV, sz, sA, sB, hA, hB int32
	var hC, hD, hE, dt, sC, sD, sE, F, du, hF, hG, hH, aP, hI, bW, hJ int32
	var sF, sG, sH, hK, hL, bX, hM, sI, sJ, sK, hN, hO, bY, hP, sL, sM int32
	var sN, hQ, hR, bZ, hS, sO, sP, sQ, hT, hU, hV, hW, hX, sR, hY, sS int32
	var bb, hZ, sT, h0, b0, h1, sU, sV, sW, h2, h3, h4, h5, h6, sX, eF int32
	var sY, bc, h7, sZ, h8, b1, h9, s0, s1, s2, ia, ib, ic, id, eG, s3 int32
	var s4, s5, as, ie, ig, dv, ih, b2, ii, s6, s7, s8, ij, ik, b3, il int32
	var s9, ta, tb, im, in, io, ip, iq, tc, eH, td, bd, ir, te, is, b4 int32
	var it, tf, tg, th, iu, iv, iw, ix, eI, ti, tj, tk, at, iy, iz, dw int32
	var iA, b5, iB, tl, tm, tn, iC, iD, b6, iE, to, tp, tq, iF, iG, iH int32
	var iI, iJ, tr, iK, ts, be, iL, tt, iM, b7, iN, tu, tv, tw, iO, iP int32
	var iQ, iR, iS, tx, dx, ty, bf, iT, tz, iU, b8, iV, tA, tB, tC, iW int32
	var iX, iY, iZ, eJ, tD, tE, tF, au, i0, i1, dy, i2, b9, i3, tG, tH int32
	var tI, i4, i5, ca, i6, tJ, tK, tL, i7, i8, i9, ja, dz, tM, tN, tO int32
	var tP, Q, eK, jb, jc, cb, jd, cc, je, tQ, tR, tS, jf, jg, cd, jh int32
	var tT, tU, tV, ji, jj, ce, jk, tW, tX, tY, jl, jm, jn, jo, jp, tZ int32
	var jq, t0, bg, jr, t1, js, cf, jt, t2, t3, t4, ju, jv, jw, jx, jy int32
	var t5, C, t6, bh, jz, t7, jA, cg, jB, t8, t9, ua, jC, jD, jE, jF int32
	var g, jG, jH, ub, uc, ud, dA, jI, ue, uf, ug, h, dB, D, jJ, jK int32
	var uh, ui, uj, dC, jL, uk, ul, um, al, aQ, jM, jN, un, uo, up, bi int32
	var jO, uq, ur, us, ch, jP, jQ, jR, jS, ut, uu, uv, jT, jU, uw, ux int32
	var uy, jV, jW, jX, uz, uA, uB, jY, jZ, eL, av, j0, j1, uC, uD, uE int32
	var j2, j3, uF, uG, uH, j4, uI, uJ, uK, j5, j6, eM, aw, j7, j8, uL int32
	var uM, uN, j9, ka, uO, uP, uQ, kb, uR, uS, uT, kc, kd, ke, aR, kf int32
	var kg, uU, uV, uW, kh, uX, uY, uZ, ki, kj, eN, ax, kk, kl, u0, u1 int32
	var u2, km, kn, u3, u4, u5, ko, u6, u7, u8, kp, kq, kr, u9, va, vb int32
	var ks, kt, eO, vc, vd, ve, ci, ku, kv, vf, vg, vh, kw, kx, ky, kz int32
	var vi, vj, vk, kA, kB, v, kC, eP, kD, vl, vm, vn, dD, kE, vo, vp int32
	var vq, H, I, kF, kG, vr, vs, vt, cB, kH, vu, vv, vw, ay, vx, vy int32
	var cj, vz, vA, ck, kI, kJ, vB, vC, vD, kK, kL, kM, vE, vF, vG, kN int32
	var kO, kP, vH, vI, vJ, kQ, kR, kS, vK, vL, vM, kT, kU, kV, kW, vN int32
	var vO, vP, kX, kY, x, kZ, cl, k0, vQ, vR, vS, k1, k2, vT, vU, vV int32
	var k3, k4, vW, vX, vY, k5, k6, vZ, v0, v1, k7, k8, v2, v3, v4, k9 int32
	var la, v5, v6, v7, lb, eQ, lc, v8, v9, wa, ld, le, lf, wb, wc, f int32
	var ad, lg, lh, wd, we, wf, li, lj, wg, wh, wi, lk, ll, wj, wk, wl int32
	var lm, ln, wm, wn, wo, lo, lp, wp, wq, wr, ws, wt, wu, lq, wv, ww int32
	var lr, ls, lt, lu, dE, wx, wy, cm, wz, dF, wA, bj, lv, bk, lw, lx int32
	var ly, lz, wB, wC, wD, lA, wE, wF, lB, lC, lD, lE, dG, wG, wH, cn int32
	var wI, dH, wJ, bl, lF, bm, lG, lH, lI, lJ, wK, wL, wM, lK, wN, wO int32
	var lL, lM, lN, lO, eR, wP, wQ, co, wR, eS, wS, bn, lP, bo, lQ, lR int32
	var lS, lT, lU, dI, wT, wU, wV, lV, wW, wX, lW, lX, lY, lZ, dJ, wY int32
	var wZ, cp, w0, dK, w1, bp, l1, bq, l2, l3, l4, l5, w2, w3, w4, l6 int32
	var w5, w6, l7, l8, l9, ma, dL, w7, w8, cq, w9, dM, xa, br, mb, bs int32
	var mc, md, me, mf, xb, xc, xd, mg, xe, xf, mh, mi, mj, mk, ml, mm int32
	var xg, xh, aA, xi, mn, xj, xk, cC, mo, cr, mp, mq, mr, ms, xl, xm int32
	var xn, mt, mu, mv, mw, mx, my, am, mz, eT, mA, xo, xp, xq, eU, mB int32
	var xr, xs, xt, cD, xu, xv, xw, xx, aS, xy, cE, mC, mD, xz, xA, xB int32
	var mE, mF, an, mG, eV, mH, xC, xD, xE, eW, mI, xF, xG, xH, cF, xI int32
	var xJ, xK, xL, aT, xM, cG, mJ, mK, xN, xO, xP, mL, mM, G, eX, aU int32
	var xQ, xR, xS, xT, y, mN, mO, xU, xV, xW, mP, mQ, xX, xY, xZ, mR int32
	var mS, x0, x1, x2, mT, mU, x3, x4, x5, eY, mV, x6, x7, x8, cH, x9 int32
	var ya, yb, yc, aB, yd, mW, mX, mY, mZ, m0, m1, m2, ye, yf, yg, m3 int32
	var m4, az, yh, yi, yj, yk, R, m5, m6, yl, ym, yn, m7, m8, yo, yp int32
	var yq, m9, na, yr, ys, yt, nb, nc, yu, yv, yw, eZ, nd, yx, yy, yz int32
	var cI, yA, yB, yC, yD, aC, yE, ne, nf, ng, nh, ni, nj, nk, nl, yF int32
	var yG, yH, nm, nn, S, no, dN, np, yI, yJ, yK, nq, nr, yL, yM, yN int32
	var e0, ns, yO, yP, yQ, cJ, yR, yS, yT, yU, aV, yV, cK, nt, nu, yW int32
	var yX, yY, nv, nw, T, nx, dO, ny, yZ, y0, y1, nz, nA, y2, y3, y4 int32
	var e1, nB, y5, y6, y7, cL, y8, y9, za, zb, aW, zc, cM, nC, nD, zd int32
	var ze, zf, nE, nF, J, nG, cN, nH, zg, zh, zi, nI, nJ, zj, zk, zl int32
	var nK, nL, zm, zn, zo, e2, nM, zp, zq, zr, cO, zs, zt, zu, zv, aX int32
	var zw, cP, nN, nO, zx, zy, zz, nP, nQ, E, e3, nR, zA, zB, zC, zD int32
	var w, nS, bt, nT, zE, zF, zG, nU, nV, zH, zI, zJ, nW, nX, zK, zL int32
	var zM, nY, nZ, zN, zO, zP, n0, n1, zQ, zR, zS, e4, n2, zT, zU, zV int32
	var cQ, zW, zX, zY, zZ, aD, z0, n3, n4, n5, n6, n7, n8, n9, z1, z2 int32
	var z3, oa, ob, aE, oc, z4, z5, z6, od, z7, z8, z9, cR, Aa, Ab, Ac int32
	var Ad, aY, Ae, cS, oe, of, Af, Ag, Ah, og, oh, ao, oi, e5, oj, Ai int32
	var Aj, Ak, e6, ok, Al, Am, An, cT, Ao, Ap, Aq, Ar, aZ, As, cU, ol int32
	var At, Au, Av, om, on, u, oo, Aw, Ax, Ay, Az, AA, AB, AC, AD, AE int32
	var AF, AG, AH, AI, AJ, AK, AL, AM, AN, AO, AP, AQ, AR, AS, AT, AU int32
	var AV, AW, AX, AY, AZ, A0, A1, A2, A3, A4, A5, A6, A7, A8, A9, Ba int32
	var Bb, Bc, k, op, e7, oq, Bd, Be, Bf, or, os, Bg, Bh, Bi, ot, ou int32
	var Bj, Bk, Bl, ov, ow, Bm, Bn, Bo, ox, oy, Bp, Bq, Br, oz, oA, Bs int32
	var Bt, Bu, oB, oC, Bv, Bw, Bx, oD, oE, By, Bz, BA, oF, oG, BB, BC int32
	var BD, oH, oI, BE, BF, BG, oJ, oK, BH, BI, BJ, oL, oM, BK, BL, BM int32
	var oN, oO, BN, BO, BP, oP, oQ, BQ, BR, BS, oR, oS, BT, BU, BV, cV int32
	var BW, BX, BY, BZ, aF, B0, oT, oU, oV, oW, oX, oY, oZ, o0, B1, B2 int32
	var B3, o1, o2, cs, o3, o4, B4, B5, B6, o5, o6, ct, a0, o7, cu, e8 int32
	var o8, o9, pa, pb, pc, K, L, N, dP, dQ, dR, dS, e9, pd, pe, pf int32
	var pg, fa, fb, fc, dT, dU, dV, dW, dX, cW, ph, cv, U, V, W, X int32
	var pi, z, A, B, fd, pj, fe, ff, fg, dY, fh, fi, fj, fk, dZ, d0 int32
	var a1, a2, a3, a4, a5, pk, pl, pm, pn, po, pp, pq, pr, ps, pt, pu int32
	var pv, pw, px, aG, aH, aI, aJ, aK, fl, py, Y, Z, aa, ab, d1, d2 int32
	var d3, d4, d5, fm, fn, fo, fp, fq, fr, pz, i, j, pA, q, r, s int32
	var t, pB, cX, cY, cZ, c0, c1, c2, pC, l, n, o, p, pD, pE, pF int32
	var pG, pH, pI, pJ, pK, ae, ac, af, ag, ah, ai, aj, ak, pL, pM, c3 int32
	var c4, c5, c6, c7, c8, c9, pN, pO, da, bu, db, bv, bw, dc, pP, pQ int32
	var pR, pS, pT, pU, aL, aM, aN, pV, pW, bx, by, bz, d6, pX, pY, ap int32
	var B7, B8, B9, fs, ft, pZ, p0, p1, p2, d, c, e, Ca, p3, Cb, Cc int32
	var fu, p4, d7, Cd, p5, p6, Ce, Cf, Cg, Ch, aO, Ci, Cj, p7, fv, fw int32
	var Ck int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = qh, xi, xy, xM, yd, yE, yV, zc, zw, z0, Ae, As, B0
	p8 = m.G0
	b = p8 - 256
	m.G0 = b
	p9 = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[312])))
	if fx == 0 {
		goto cf
	}
	if fx != l0 {
		goto cg
	}
	fv = 0
	fw = b
T:
	m.G0 = fw + 256
	return fv
cf:
	fy = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fy {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fy + 1
ch:
	fz = m.G1
	*(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[312]))) = l0
	dd = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[313]))) = dd
	de = 0
	if dd == de {
		ap = de
		goto k
	}
	fA = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < fA {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = fA + 1
ci:
	fB = m.G1
	fC = m.Env.PyImport_AddModuleRef(m, fB+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[314]))) = fC
	if fC == 0 {
		ap = de
		goto k
	}
	fD = m.G1
	fE = m.Env.PyImport_AddModuleRef(m, fD+69227)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[315]))) = fE
	if fE == 0 {
		ap = de
		goto k
	}
	fF = 0
	d8 = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[312])))
	qe = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[314])))
	qf = m.Env.PyObject_SetAttrString(m, qd, d8+88977, qe)
	a = m.M
	if qf < fF {
		ap = fF
		goto k
	}
	qg = m.G7
	d9 = *(*int32)(unsafe.Add(a, uint32(qg)))
	if d9&-65536 == 51314688 {
		goto cj
	}
	fG = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(d9) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(d9)>>(uint(fG)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	ea = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ea + 22206
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ea + 58431
	fH = b + 48
	qh = m.Env.PyOS_snprintf(m, fH, int32(200), ea+79963, b+fG)
	a = m.M
	fI = 1
	eb = 0
	qi = m.Env.PyErr_WarnEx(m, eb, fH, fI)
	a = m.M
	if qi < eb {
		d = fI
		c = b
		e = eb
		goto a
	}
cj:
	ec = 0
	qj = m.G1
	fJ = m.Env.PyTuple_New(m, ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[316]))) = fJ
	if fJ == ec {
		ap = ec
		goto k
	}
	ed = 0
	fK = m.G1
	fL = m.Env.PyBytes_FromStringAndSize(m, fK+107829, ed)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[317]))) = fL
	if fL == ed {
		ap = ed
		goto k
	}
	ee = 0
	fM = m.G1
	fN = m.Env.PyUnicode_FromStringAndSize(m, fM+107829, ee)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[318]))) = fN
	if fN == ee {
		ap = ee
		goto k
	}
	ef = 0
	O = m.Env.PyBytes_FromStringAndSize(m, ef, int32(8960))
	a = m.M
	if O == ef {
		d = 1
		c = b
		e = ef
		goto a
	}
	cw = O + 16
	fO = 0
	fP = fO
	eg = fO
ck:
	qk = m.G1
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(qk+359824+eg))))
	bA = fP
	df = ql | 65280
	a6 = eg + 1
cl:
	if df&1 == 0 {
		goto cm
	}
	qm = m.G1
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(qm+359824+a6))))
	*(*uint8)(unsafe.Add(a, uint32(cw+bA))) = uint8(qn)
	fQ = 1
	dh = bA + fQ
	di = a6 + fQ
cn:
	if 8960 <= uint32(dh) {
		goto co
	}
	if df&512 == 0 {
		fP = dh
		eg = di
		goto ck
	}
	bA = dh
	df = int32(uint32(df) >> 1)
	a6 = di
	goto cl
cg:
	qa = m.G1
	qb = m.G6
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	m.Env.PyErr_SetString(m, qc, qa+102948)
	a = m.M
	fv = -1
	fw = b
	goto T
m:
	Ci = m.G1
	Cj = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[312])))
	if Cj != 0 {
		goto cp
	}
	p7 = -1
cq:
	fv = p7
	fw = aO
	goto T
a:
	Ca = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(Ca)+uint32(_consts[312])))
	if p3 == 0 {
		goto cr
	}
	Cb = m.G1
	Cc = *(*int32)(unsafe.Add(a, uint32(Cb)+uint32(_consts[313])))
	if e^1|base.B2i32(Cc == 0) != 0 {
		d7 = p3
		goto cs
	}
	fu = m.G1
	Fn5720(m, fu+22201, d, fu+1906)
	a = m.M
	p4 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[312])))
	if p4 == 0 {
		aO = c
		goto m
	}
	d7 = p4
cs:
	Cd = m.G1
	*(*int32)(unsafe.Add(a, uint32(Cd)+uint32(_consts[312]))) = 0
	p5 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < p5 {
		aO = c
		goto m
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = p6
	if p6 != 0 {
		aO = c
		goto m
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
	aO = c
	goto m
U:
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	d = p1
	c = b
	e = p2
	goto a
ct:
	B7 = m.G1
	B8 = m.G6
	B9 = *(*int32)(unsafe.Add(a, uint32(B8)))
	m.Env.PyErr_SetString(m, B9, B7+78467)
	a = m.M
	fs = 1
	ft = 0
	pZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < pZ {
		d = fs
		c = b
		e = ft
		goto a
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = p0
	if p0 != 0 {
		d = fs
		c = b
		e = ft
		goto a
	}
	p1 = fs
	p2 = ft
	goto U
k:
	d = 1
	c = b
	e = ap
	goto a
co:
	if di != 5948 {
		goto ct
	}
	el = 0
	em = el
	dj = el
	en = el
cu:
	qr = m.G1
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(qr+358240+dj))))
	fU = qs & 127
	fV = 0
	dk = m.Env.PyUnicode_DecodeUTF8(m, cw+em, fU, fV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dk
	if dk == fV {
		dl = dk
		goto V
	}
	if uint32(en) < 53 {
		dl = dk
		goto V
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	qt = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dl = qt
V:
	if dl != 0 {
		goto cv
	}
	fW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fW {
		goto W
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fX
	if fX != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
W:
	d = 1
	c = b
	e = 0
	goto a
cm:
	fR = a6 + 2
	qo = m.G1
	fS = qo + 359824 + a6
	fT = int32(*(*int8)(unsafe.Add(a, uint32(fS))))
	eh = fT & 255
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(fS+1))))
	if fT <= -1 {
		goto cw
	}
	ei = fR
	dg = cx
	ej = eh
X:
	ek = dg + 3
	if ek == 0 {
		goto cx
	}
	base.MemoryCopy(m, cw+bA, cw+(bA-(ej+dg))+-3, ek)
cx:
	dh = ek + bA
	di = ei
	goto cn
cw:
	if !(base.I32_extend8_s(cx) < 0) {
		ei = fR
		dg = cx & 31
		ej = cx<<2&384 + eh
		goto X
	}
	qp = m.G1
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(qp+359824+a6+2))))
	ei = a6 + 3
	dg = qq
	ej = cx<<7&16256 + eh
	goto X
cy:
	eo = fY
	dm = -52
cz:
	f0 = m.G1
	qv = int32(*(*uint16)(unsafe.Add(a, uint32(f0+359760+dm+52))))
	f1 = qv & 2047
	f2 = m.Env.PyBytes_FromStringAndSize(m, cw+eo, f1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f0+958964+dm+1860))) = f2
	if f2 != 0 {
		goto cA
	}
	ep = 1
	eq = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f3 {
		d = ep
		c = b
		e = eq
		goto a
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = f4
	if f4 == 0 {
		p1 = ep
		p2 = eq
		goto U
	}
	d = ep
	c = b
	e = eq
	goto a
cv:
	qu = m.G1
	*(*int32)(unsafe.Add(a, uint32(qu+958964+dj+288))) = dl
	fY = em + fU
	fZ = en + 1
	if fZ != 380 {
		em = fY
		dj = dj + 4
		en = fZ
		goto cu
	}
	goto cy
cB:
	f6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f6 {
		goto Y
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = f7
	if f7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Y:
	er = 288
cC:
	es = 0
	qw = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(qw+958964+er)))
	qy = m.Env.PyObject_Hash(m, qx)
	a = m.M
	if qy == -1 {
		ap = es
		goto k
	}
	f8 = er + 4
	if f8 != 1860 {
		er = f8
		goto cC
	}
	et = 1
	qz = m.G1
	f9 = m.Env.PyLong_FromLong(m, et)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[319]))) = f9
	if f9 == 0 {
		d = et
		c = b
		e = es
		goto a
	}
	qA = m.G1
	ga = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[320]))) = ga
	if ga == 0 {
		d = et
		c = b
		e = es
		goto a
	}
	qB = m.Env.PyErr_Occurred(m)
	a = m.M
	if qB != 0 {
		goto f
	}
	gb = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if gb == 0 {
		goto v
	}
	qC = m.G1
	cy = m.Env.PyUnicode_FromStringAndSize(m, qC+95778, int32(9))
	a = m.M
	if cy == 0 {
		goto v
	}
	cz = m.Env.PyObject_GetItem(m, gb, cy)
	a = m.M
	gc = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < gc {
		goto Z
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = gd
	if gd != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
Z:
	if cz == 0 {
		goto v
	}
	ge = m.Env.PyObject_IsTrue(m, cz)
	a = m.M
	gf = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < gf {
		goto aa
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = gg
	if gg != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
aa:
	if ge == -1 {
		goto v
	}
	qD = m.G1
	*(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[321]))) = ge
cD:
	qG = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = qG
	gi = 1
	cA = m.Env.PyTuple_Pack(m, gi, b)
	a = m.M
	if cA == 0 {
		goto cE
	}
	gj = m.G1
	gk = Fn5703(m, 0, gj+794368, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[322]))) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < gl {
		gn = gk
		goto cF
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = gm
	if gm != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
cG:
	qH = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[322])))
	gn = qI
cF:
	if gn != 0 {
		goto cH
	}
cE:
	qJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if qJ != 0 {
		ap = gi
		goto k
	}
cH:
	qK = m.Env.PyErr_Occurred(m)
	a = m.M
	if qK != 0 {
		goto f
	}
	eu = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[322])))
	gp = Fn5703(m, qL, eu+794456, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[323]))) = gp
	if gp != 0 {
		goto cI
	}
	qM = m.Env.PyErr_Occurred(m)
	a = m.M
	if qM != 0 {
		goto f
	}
cI:
	qN = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[324])))
	if qO == 0 {
		goto cJ
	}
	ev = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[312])))
	qQ = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[325])))
	qR = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[326])))
	qS = m.Env.PyObject_SetAttr(m, qP, qQ, qR)
	a = m.M
	if qS < 0 {
		goto f
	}
cJ:
	ew = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ew == 0 {
		goto f
	}
	qT = m.G1
	qU = m.Env.PyDict_GetItemString(m, ew, qT+22206)
	a = m.M
	if qU != 0 {
		goto cK
	}
	gq = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[312])))
	qW = m.Env.PyDict_SetItemString(m, ew, gq+22206, qV)
	a = m.M
	if qW < 0 {
		goto f
	}
cK:
	qX = Fn5704(m)
	a = m.M
	if qX < 0 {
		goto f
	}
	qY = Fn5705(m)
	a = m.M
	if qY < 0 {
		goto f
	}
	qZ = Fn5706(m)
	a = m.M
	if qZ < 0 {
		goto f
	}
	q0 = Fn5707(m)
	a = m.M
	if q0 < 0 {
		goto f
	}
	q1 = Fn5708(m)
	a = m.M
	if q1 < 0 {
		goto f
	}
	q2 = Fn5709(m)
	a = m.M
	if q2 < 0 {
		goto f
	}
	q3 = Fn5710(m)
	a = m.M
	if q3 < 0 {
		goto f
	}
	q4 = Fn5711(m)
	a = m.M
	if q4 < 0 {
		goto f
	}
	dn = 0
	q5 = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[327])))
	bB = Fn5712(m, q6, dn, dn)
	a = m.M
	if bB == dn {
		goto f
	}
	gr = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[313])))
	q8 = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[327])))
	q9 = m.Env.PyDict_SetItem(m, q7, q8, bB)
	a = m.M
	if 0 <= q9 {
		goto cL
	}
	q = 1
	r = bB
	s = dn
	t = 0
d:
	pB = 0
	cX = q
	cY = r
	cZ = s
	c0 = pB
	c1 = pB
	c2 = t
w:
	pC = 0
	ae = cX
	ac = cY
	af = pC
	ag = cZ
	ah = c0
	ai = pC
	aj = c1
	ak = c2
l:
	pL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < pL {
		goto ab
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = pM
	if pM != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ab:
	if ai == 0 {
		da = ae
		bu = af
		db = ag
		bv = ah
		bw = aj
		dc = ak
		goto C
	}
	c3 = ae
	c4 = af
	c5 = ag
	c6 = ah
	c7 = ai
	c8 = aj
	c9 = ak
ac:
	pN = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < pN {
		da = c3
		bu = c4
		db = c5
		bv = c6
		bw = c8
		dc = c9
		goto C
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = pO
	if pO != 0 {
		da = c3
		bu = c4
		db = c5
		bv = c6
		bw = c8
		dc = c9
		goto C
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
	da = c3
	bu = c4
	db = c5
	bv = c6
	bw = c8
	dc = c9
C:
	if bu == 0 {
		goto D
	}
	pP = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < pP {
		goto D
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = pQ
	if pQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
D:
	if bw == 0 {
		goto E
	}
	pR = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < pR {
		goto E
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = pS
	if pS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
E:
	if bv == 0 {
		goto F
	}
	pT = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < pT {
		goto F
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = pU
	if pU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
F:
	if dc == 0 {
		bx = da
		by = b
		bz = db
		goto G
	}
	aL = da
	aM = db
	aN = dc
q:
	pV = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < pV {
		bx = aL
		by = b
		bz = aM
		goto G
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = pW
	if pW != 0 {
		bx = aL
		by = b
		bz = aM
		goto G
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	bx = aL
	by = b
	bz = aM
G:
	d6 = 1
	if bz == 0 {
		d = bx
		c = by
		e = d6
		goto a
	}
	pX = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < pX {
		d = bx
		c = by
		e = d6
		goto a
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = pY
	if pY != 0 {
		d = bx
		c = by
		e = d6
		goto a
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	d = bx
	c = by
	e = d6
	goto a
cA:
	f5 = dm + 4
	if f5 != 0 {
		eo = eo + f1
		dm = f5
		goto cz
	}
	goto cB
f:
	ap = 1
	goto k
v:
	gh = 1
	qE = m.G1
	*(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[321]))) = gh
	qF = m.Env.PyErr_Occurred(m)
	a = m.M
	if qF != 0 {
		ap = gh
		goto k
	}
	goto cD
ad:
	pK = 0
	ae = pE
	ac = pF
	af = pK
	ag = pG
	ah = pK
	ai = pH
	aj = pI
	ak = pJ
	goto l
c:
	pD = 0
	pE = l
	pF = n
	pG = pD
	pH = o
	pI = p
	pJ = pD
	goto ad
cL:
	gs = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gs {
		goto ae
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gt
	if gt != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ae:
	ex = 1
	ey = 0
	ra = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[328])))
	bC = Fn5712(m, rb, ey, ey)
	a = m.M
	if bC == 0 {
		d = 2
		c = b
		e = ex
		goto a
	}
	gu = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[313])))
	rd = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[329])))
	re = m.Env.PyDict_SetItem(m, rc, rd, bC)
	a = m.M
	if !(0 <= re) {
		q = 2
		r = bC
		s = ey
		t = 0
		goto d
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gv {
		goto af
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gw
	if gw != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
af:
	ez = 0
	rf = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[330])))
	bD = Fn5712(m, rg, ez, ez)
	a = m.M
	if bD == 0 {
		d = 3
		c = b
		e = ex
		goto a
	}
	gx = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[313])))
	ri = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[330])))
	rj = m.Env.PyDict_SetItem(m, rh, ri, bD)
	a = m.M
	if !(0 <= rj) {
		q = 3
		r = bD
		s = ez
		t = 0
		goto d
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gy {
		goto ag
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gz
	if gz != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
ag:
	do = 0
	rk = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[331])))
	bE = Fn5712(m, rl, do, do)
	a = m.M
	if bE == 0 {
		d = 4
		c = b
		e = ex
		goto a
	}
	gA = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[313])))
	rn = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[331])))
	ro = m.Env.PyDict_SetItem(m, rm, rn, bE)
	a = m.M
	if !(0 <= ro) {
		q = 4
		r = bE
		s = do
		t = 0
		goto d
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gB {
		goto ah
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gC
	if gC != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ah:
	gD = m.G1
	rp = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rp
	dp = 1
	rq = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[333])))
	a7 = Fn5712(m, rq, b+48, dp)
	a = m.M
	if a7 == 0 {
		d = 5
		c = b
		e = dp
		goto a
	}
	gE = 5
	rr = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[332])))
	bF = Fn5713(m, a7, gF)
	a = m.M
	if bF == 0 {
		q = gE
		r = a7
		s = do
		t = 0
		goto d
	}
	gG = 0
	rs = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[313])))
	ru = m.Env.PyDict_SetItem(m, rt, gF, bF)
	a = m.M
	if ru < gG {
		l = gE
		n = a7
		o = bF
		p = gG
		goto c
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gH {
		goto ai
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gI
	if gI != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
ai:
	gJ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gJ {
		goto aj
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gK
	if gK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aj:
	eA = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rv
	rw = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = rw
	rx = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[336])))
	aq = Fn5712(m, rx, b+48, 2)
	a = m.M
	if aq == 0 {
		d = 6
		c = b
		e = dp
		goto a
	}
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[335])))
	dq = 6
	gN = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[334])))
	bG = Fn5713(m, aq, gN)
	a = m.M
	if bG == 0 {
		i = dq
		j = aq
		goto b
	}
	gO = 0
	ry = m.G1
	rz = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[313])))
	rA = m.Env.PyDict_SetItem(m, rz, gN, bG)
	a = m.M
	if rA < gO {
		Y = dq
		Z = aq
		aa = bG
		ab = gO
		goto h
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gP {
		goto ak
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gQ
	if gQ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
ak:
	bH = Fn5713(m, aq, gM)
	a = m.M
	if bH == 0 {
		i = dq
		j = aq
		goto b
	}
	gR = 0
	rB = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[313])))
	rD = m.Env.PyDict_SetItem(m, rC, gM, bH)
	a = m.M
	if rD < gR {
		l = dq
		n = aq
		o = bH
		p = gR
		goto c
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gS {
		goto al
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gT
	if gT != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
al:
	gU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gU {
		goto am
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gV
	if gV != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
am:
	dr = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rE
	rF = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = rF
	rG = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rG
	rH = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[340])))
	P = Fn5712(m, rH, b+48, 3)
	a = m.M
	if P != 0 {
		goto cM
	}
	d = 7
	c = b
	e = dp
	goto a
b:
	pA = 0
	q = i
	r = j
	s = pA
	t = pA
	goto d
H:
	pz = 0
	ae = fm
	ac = fn
	af = pz
	ag = fo
	ah = fp
	ai = fq
	aj = pz
	ak = fr
	goto l
x:
	fm = d1
	fn = d2
	fo = d3
	fp = 0
	fq = d4
	fr = d5
	goto H
h:
	d1 = Y
	d2 = Z
	d3 = 0
	d4 = aa
	d5 = ab
	goto x
cM:
	eB = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[339])))
	gX = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[338])))
	bI = 7
	gY = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[337])))
	bJ = Fn5713(m, P, gY)
	a = m.M
	if bJ == 0 {
		i = bI
		j = P
		goto b
	}
	gZ = 0
	rI = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[313])))
	rK = m.Env.PyDict_SetItem(m, rJ, gY, bJ)
	a = m.M
	if rK < gZ {
		Y = bI
		Z = P
		aa = bJ
		ab = gZ
		goto h
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < g0 {
		goto an
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = g1
	if g1 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
an:
	bK = Fn5713(m, P, gX)
	a = m.M
	if bK == 0 {
		i = bI
		j = P
		goto b
	}
	g2 = 0
	rL = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[313])))
	rN = m.Env.PyDict_SetItem(m, rM, gX, bK)
	a = m.M
	if rN < g2 {
		Y = bI
		Z = P
		aa = bK
		ab = g2
		goto h
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < g3 {
		goto ao
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = g4
	if g4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ao:
	bL = Fn5713(m, P, gW)
	a = m.M
	if bL == 0 {
		i = bI
		j = P
		goto b
	}
	g5 = 0
	rO = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[313])))
	rQ = m.Env.PyDict_SetItem(m, rP, gW, bL)
	a = m.M
	if rQ < g5 {
		l = bI
		n = P
		o = bL
		p = g5
		goto c
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < g6 {
		goto ap
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = g7
	if g7 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ap:
	g8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < g8 {
		goto aq
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = g9
	if g9 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aq:
	ha = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rR
	bM = 1
	rS = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[342])))
	a8 = Fn5712(m, rS, b+48, bM)
	a = m.M
	if a8 == 0 {
		d = 9
		c = b
		e = bM
		goto a
	}
	hb = 9
	rT = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[341])))
	bN = Fn5713(m, a8, hc)
	a = m.M
	if bN == 0 {
		i = hb
		j = a8
		goto b
	}
	hd = 0
	rU = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[313])))
	rW = m.Env.PyDict_SetItem(m, rV, hc, bN)
	a = m.M
	if rW < hd {
		l = hb
		n = a8
		o = bN
		p = hd
		goto c
	}
	he = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < he {
		goto ar
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hf
	if hf != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
ar:
	hg = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hg {
		goto as
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hh
	if hh != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
as:
	a9 = m.G1
	rX = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rX
	rY = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = rY
	rZ = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rZ
	r0 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r0
	r1 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r1
	r2 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r2
	r3 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[349])))
	bO = Fn5712(m, r3, b+48, 6)
	a = m.M
	if bO == 0 {
		d = 10
		c = b
		e = bM
		goto a
	}
	bP = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r4
	r5 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r5
	r6 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r6
	r7 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r7
	r8 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r8
	r9 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r9
	eC = 0
cN:
	hi = *(*int32)(unsafe.Add(a, uint32(b+48+eC)))
	bQ = Fn5713(m, bO, hi)
	a = m.M
	if bQ == 0 {
		goto at
	}
	sa = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[313])))
	sc = m.Env.PyDict_SetItem(m, sb, hi, bQ)
	a = m.M
	if sc < 0 {
		goto at
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hj {
		goto au
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hk
	if hk != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
au:
	hl = eC + 4
	if hl != 24 {
		eC = hl
		goto cN
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hm {
		goto av
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hn
	if hn != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
av:
	eD = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sd
	se = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = se
	sf = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[352])))
	ar = Fn5712(m, sf, b+48, 2)
	a = m.M
	if ar != 0 {
		goto cO
	}
	d = 18
	c = b
	e = bM
	goto a
aw:
	q = 50
	r = g
	s = 0
	t = py
	goto d
n:
	fl = 0
	ae = aG
	ac = aH
	af = aI
	ag = fl
	ah = fl
	ai = aJ
	aj = fl
	ak = aK
	goto l
ax:
	px = 0
	ae = pr
	ac = ps
	af = pt
	ag = px
	ah = px
	ai = pu
	aj = pv
	ak = pw
	goto l
ay:
	ae = 56
	ac = g
	af = D
	ag = 0
	ah = aQ
	ai = h
	aj = al
	ak = jM
	goto l
az:
	ae = 56
	ac = g
	af = D
	ag = 0
	ah = aQ
	ai = h
	aj = al
	ak = bi
	goto l
aA:
	pq = 0
	ae = pk
	ac = pl
	af = pm
	ag = pn
	ah = pq
	ai = po
	aj = pp
	ak = pq
	goto l
o:
	pk = a1
	pl = a2
	pm = a3
	pn = 0
	po = a4
	pp = a5
	goto aA
y:
	aG = 53
	aH = g
	aI = dZ
	aJ = h
	aK = d0
	goto n
I:
	d1 = fh
	d2 = fi
	d3 = fj
	d4 = fk
	d5 = 0
	goto x
z:
	fh = dY
	fi = g
	fj = 0
	fk = h
	goto I
J:
	q = fe
	r = ff
	s = 0
	t = fg
	goto d
aB:
	aG = 71
	aH = v
	aI = I
	aJ = H
	aK = pj
	goto n
e:
	fd = 0
	cX = z
	cY = A
	cZ = fd
	c0 = B
	c1 = fd
	c2 = fd
	goto w
i:
	pi = 0
	fm = U
	fn = V
	fo = pi
	fp = W
	fq = X
	fr = pi
	goto H
r:
	U = 89
	V = f
	W = cv
	X = ad
	goto i
u:
	ph = 0
	q = cW
	r = f
	s = ph
	t = ph
	goto d
A:
	cX = dT
	cY = dU
	cZ = dV
	c0 = 0
	c1 = dW
	c2 = dX
	goto w
K:
	dT = fa
	dU = f
	dV = fb
	dW = fc
	dX = 0
	goto A
aC:
	fa = pf
	fb = pg
	fc = 0
	goto K
aD:
	q = pd
	r = f
	s = pe
	t = 0
	goto d
B:
	e9 = 0
	cX = dQ
	cY = dR
	cZ = e9
	c0 = dS
	c1 = e9
	c2 = e9
	goto w
g:
	dP = 0
	c3 = K
	c4 = L
	c5 = dP
	c6 = dP
	c7 = N
	c8 = dP
	c9 = dP
	goto ac
aE:
	pc = 0
	fm = o8
	fn = o9
	fo = pc
	fp = pa
	fq = pb
	fr = pc
	goto H
aF:
	aL = 223
	aM = 0
	aN = az
	goto q
s:
	e8 = 0
	c3 = 223
	c4 = cu
	c5 = e8
	c6 = e8
	c7 = R
	c8 = e8
	c9 = az
	goto ac
L:
	aL = 535
	aM = 0
	aN = aE
	goto q
j:
	aL = 577
	aM = 0
	aN = u
	goto q
p:
	o7 = 0
	cX = e7
	cY = k
	cZ = o7
	c0 = a0
	c1 = o7
	c2 = u
	goto w
t:
	dT = e7
	dU = k
	dV = 0
	dW = ct
	dX = u
	goto A
aG:
	dT = e7
	dU = k
	dV = 0
	dW = oR
	dX = u
	goto A
aH:
	fh = 19
	fi = bT
	fj = 0
	fk = bV
	goto I
at:
	fh = 10
	fi = bO
	fj = 0
	fk = bQ
	goto I
cO:
	ho = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[351])))
	ds = 18
	hq = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[350])))
	bR = Fn5713(m, ar, hq)
	a = m.M
	if bR == 0 {
		i = ds
		j = ar
		goto b
	}
	hr = 0
	sg = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[313])))
	si = m.Env.PyDict_SetItem(m, sh, hq, bR)
	a = m.M
	if si < hr {
		Y = ds
		Z = ar
		aa = bR
		ab = hr
		goto h
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hs {
		goto aI
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = ht
	if ht != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aI:
	bS = Fn5713(m, ar, hp)
	a = m.M
	if bS == 0 {
		i = ds
		j = ar
		goto b
	}
	hu = 0
	sj = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[313])))
	sl = m.Env.PyDict_SetItem(m, sk, hp, bS)
	a = m.M
	if sl < hu {
		l = ds
		n = ar
		o = bS
		p = hu
		goto c
	}
	hv = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hv {
		goto aJ
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hw
	if hw != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
aJ:
	hx = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hx {
		goto aK
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hy
	if hy != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aK:
	ba = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sm
	sn = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sn
	so = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = so
	sp = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = sp
	sq = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = sq
	sr = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = sr
	ss = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[359])))
	bT = Fn5712(m, ss, b+48, 6)
	a = m.M
	if bT == 0 {
		d = 19
		c = b
		e = bM
		goto a
	}
	bU = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = st
	su = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = su
	sv = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sv
	sw = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = sw
	sx = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = sx
	sy = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = sy
	eE = 0
cP:
	hz = *(*int32)(unsafe.Add(a, uint32(b+48+eE)))
	bV = Fn5713(m, bT, hz)
	a = m.M
	if bV == 0 {
		goto aH
	}
	sz = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(sz)+uint32(_consts[313])))
	sB = m.Env.PyDict_SetItem(m, sA, hz, bV)
	a = m.M
	if sB < 0 {
		goto aH
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hA {
		goto aL
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hB
	if hB != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aL:
	hC = eE + 4
	if hC != 24 {
		eE = hC
		goto cP
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hD {
		goto aM
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hE
	if hE != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aM:
	dt = m.G1
	sC = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sC
	Ck = *(*int64)(unsafe.Add(a, uint32(dt)+uint32(_consts[361])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = Ck
	sD = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = sD
	sE = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[363])))
	F = Fn5712(m, sE, b+48, 4)
	a = m.M
	if F == 0 {
		d = 27
		c = b
		e = bM
		goto a
	}
	du = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[362])))
	hG = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[364])))
	hH = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[361])))
	aP = 27
	hI = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[360])))
	bW = Fn5713(m, F, hI)
	a = m.M
	if bW == 0 {
		i = aP
		j = F
		goto b
	}
	hJ = 0
	sF = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[313])))
	sH = m.Env.PyDict_SetItem(m, sG, hI, bW)
	a = m.M
	if sH < hJ {
		Y = aP
		Z = F
		aa = bW
		ab = hJ
		goto h
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hK {
		goto aN
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hL
	if hL != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aN:
	bX = Fn5713(m, F, hH)
	a = m.M
	if bX == 0 {
		i = aP
		j = F
		goto b
	}
	hM = 0
	sI = m.G1
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[313])))
	sK = m.Env.PyDict_SetItem(m, sJ, hH, bX)
	a = m.M
	if sK < hM {
		Y = aP
		Z = F
		aa = bX
		ab = hM
		goto h
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hN {
		goto aO
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = hO
	if hO != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aO:
	bY = Fn5713(m, F, hG)
	a = m.M
	if bY == 0 {
		i = aP
		j = F
		goto b
	}
	hP = 0
	sL = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[313])))
	sN = m.Env.PyDict_SetItem(m, sM, hG, bY)
	a = m.M
	if sN < hP {
		Y = aP
		Z = F
		aa = bY
		ab = hP
		goto h
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hQ {
		goto aP
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hR
	if hR != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aP:
	bZ = Fn5713(m, F, hF)
	a = m.M
	if bZ == 0 {
		i = aP
		j = F
		goto b
	}
	hS = 0
	sO = m.G1
	sP = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[313])))
	sQ = m.Env.PyDict_SetItem(m, sP, hF, bZ)
	a = m.M
	if sQ < hS {
		l = aP
		n = F
		o = bZ
		p = hS
		goto c
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hT {
		goto aQ
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hU
	if hU != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aQ:
	hV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hV {
		goto aR
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hW
	if hW != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aR:
	hX = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sR
	hY = 1
	sS = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[366])))
	bb = Fn5712(m, sS, b+48, hY)
	a = m.M
	if bb == 0 {
		d = 33
		c = b
		e = hY
		goto a
	}
	hZ = 33
	sT = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[365])))
	b0 = Fn5713(m, bb, h0)
	a = m.M
	if b0 == 0 {
		i = hZ
		j = bb
		goto b
	}
	h1 = 0
	sU = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[313])))
	sW = m.Env.PyDict_SetItem(m, sV, h0, b0)
	a = m.M
	if sW < h1 {
		l = hZ
		n = bb
		o = b0
		p = h1
		goto c
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < h2 {
		goto aS
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = h3
	if h3 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
aS:
	h4 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < h4 {
		goto aT
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = h5
	if h5 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aT:
	h6 = m.G1
	sX = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sX
	eF = 1
	sY = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[368])))
	bc = Fn5712(m, sY, b+48, eF)
	a = m.M
	if bc == 0 {
		d = 34
		c = b
		e = eF
		goto a
	}
	h7 = 34
	sZ = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[367])))
	b1 = Fn5713(m, bc, h8)
	a = m.M
	if b1 == 0 {
		i = h7
		j = bc
		goto b
	}
	h9 = 0
	s0 = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[313])))
	s2 = m.Env.PyDict_SetItem(m, s1, h8, b1)
	a = m.M
	if s2 < h9 {
		l = h7
		n = bc
		o = b1
		p = h9
		goto c
	}
	ia = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ia {
		goto aU
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ib
	if ib != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aU:
	ic = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ic {
		goto aV
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = id
	if id != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aV:
	eG = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s3
	s4 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s4
	s5 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[371])))
	as = Fn5712(m, s5, b+48, 2)
	a = m.M
	if as == 0 {
		d = 35
		c = b
		e = eF
		goto a
	}
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[370])))
	dv = 35
	ih = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[369])))
	b2 = Fn5713(m, as, ih)
	a = m.M
	if b2 == 0 {
		i = dv
		j = as
		goto b
	}
	ii = 0
	s6 = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[313])))
	s8 = m.Env.PyDict_SetItem(m, s7, ih, b2)
	a = m.M
	if s8 < ii {
		Y = dv
		Z = as
		aa = b2
		ab = ii
		goto h
	}
	ij = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ij {
		goto aW
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = ik
	if ik != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aW:
	b3 = Fn5713(m, as, ig)
	a = m.M
	if b3 == 0 {
		i = dv
		j = as
		goto b
	}
	il = 0
	s9 = m.G1
	ta = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[313])))
	tb = m.Env.PyDict_SetItem(m, ta, ig, b3)
	a = m.M
	if tb < il {
		l = dv
		n = as
		o = b3
		p = il
		goto c
	}
	im = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < im {
		goto aX
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = in
	if in != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aX:
	io = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < io {
		goto aY
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ip
	if ip != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aY:
	iq = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tc
	eH = 1
	td = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[373])))
	bd = Fn5712(m, td, b+48, eH)
	a = m.M
	if bd == 0 {
		d = 36
		c = b
		e = eH
		goto a
	}
	ir = 36
	te = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[372])))
	b4 = Fn5713(m, bd, is)
	a = m.M
	if b4 == 0 {
		i = ir
		j = bd
		goto b
	}
	it = 0
	tf = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[313])))
	th = m.Env.PyDict_SetItem(m, tg, is, b4)
	a = m.M
	if th < it {
		l = ir
		n = bd
		o = b4
		p = it
		goto c
	}
	iu = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < iu {
		goto aZ
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = iv
	if iv != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
aZ:
	iw = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < iw {
		goto a0
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ix
	if ix != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
a0:
	eI = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ti
	tj = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = tj
	tk = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[376])))
	at = Fn5712(m, tk, b+48, 2)
	a = m.M
	if at == 0 {
		d = 37
		c = b
		e = eH
		goto a
	}
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[375])))
	dw = 37
	iA = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[374])))
	b5 = Fn5713(m, at, iA)
	a = m.M
	if b5 == 0 {
		i = dw
		j = at
		goto b
	}
	iB = 0
	tl = m.G1
	tm = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[313])))
	tn = m.Env.PyDict_SetItem(m, tm, iA, b5)
	a = m.M
	if tn < iB {
		Y = dw
		Z = at
		aa = b5
		ab = iB
		goto h
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < iC {
		goto a1
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = iD
	if iD != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
a1:
	b6 = Fn5713(m, at, iz)
	a = m.M
	if b6 == 0 {
		i = dw
		j = at
		goto b
	}
	iE = 0
	to = m.G1
	tp = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[313])))
	tq = m.Env.PyDict_SetItem(m, tp, iz, b6)
	a = m.M
	if tq < iE {
		l = dw
		n = at
		o = b6
		p = iE
		goto c
	}
	iF = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < iF {
		goto a2
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = iG
	if iG != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
a2:
	iH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iH {
		goto a3
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = iI
	if iI != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
a3:
	iJ = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tr
	iK = 1
	ts = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[378])))
	be = Fn5712(m, ts, b+48, iK)
	a = m.M
	if be == 0 {
		d = 38
		c = b
		e = iK
		goto a
	}
	iL = 38
	tt = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[377])))
	b7 = Fn5713(m, be, iM)
	a = m.M
	if b7 == 0 {
		i = iL
		j = be
		goto b
	}
	iN = 0
	tu = m.G1
	tv = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[313])))
	tw = m.Env.PyDict_SetItem(m, tv, iM, b7)
	a = m.M
	if tw < iN {
		l = iL
		n = be
		o = b7
		p = iN
		goto c
	}
	iO = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < iO {
		goto a4
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = iP
	if iP != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
a4:
	iQ = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < iQ {
		goto a5
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = iR
	if iR != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
a5:
	iS = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tx
	dx = 1
	ty = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[380])))
	bf = Fn5712(m, ty, b+48, dx)
	a = m.M
	if bf == 0 {
		d = 39
		c = b
		e = dx
		goto a
	}
	iT = 39
	tz = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[379])))
	b8 = Fn5713(m, bf, iU)
	a = m.M
	if b8 == 0 {
		i = iT
		j = bf
		goto b
	}
	iV = 0
	tA = m.G1
	tB = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[313])))
	tC = m.Env.PyDict_SetItem(m, tB, iU, b8)
	a = m.M
	if tC < iV {
		l = iT
		n = bf
		o = b8
		p = iV
		goto c
	}
	iW = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < iW {
		goto a6
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = iX
	if iX != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
a6:
	iY = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < iY {
		goto a7
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = iZ
	if iZ != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
a7:
	eJ = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tD
	tE = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = tE
	tF = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[383])))
	au = Fn5712(m, tF, b+48, 2)
	a = m.M
	if au == 0 {
		d = 40
		c = b
		e = dx
		goto a
	}
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[382])))
	dy = 40
	i2 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[381])))
	b9 = Fn5713(m, au, i2)
	a = m.M
	if b9 == 0 {
		i = dy
		j = au
		goto b
	}
	i3 = 0
	tG = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[313])))
	tI = m.Env.PyDict_SetItem(m, tH, i2, b9)
	a = m.M
	if tI < i3 {
		Y = dy
		Z = au
		aa = b9
		ab = i3
		goto h
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < i4 {
		goto a8
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = i5
	if i5 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
a8:
	ca = Fn5713(m, au, i1)
	a = m.M
	if ca == 0 {
		i = dy
		j = au
		goto b
	}
	i6 = 0
	tJ = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[313])))
	tL = m.Env.PyDict_SetItem(m, tK, i1, ca)
	a = m.M
	if tL < i6 {
		l = dy
		n = au
		o = ca
		p = i6
		goto c
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < i7 {
		goto a9
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = i8
	if i8 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
a9:
	i9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < i9 {
		goto ba
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ja
	if ja != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ba:
	dz = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tM
	tN = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = tN
	tO = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tO
	tP = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[387])))
	Q = Fn5712(m, tP, b+48, 3)
	a = m.M
	if Q == 0 {
		d = 41
		c = b
		e = dx
		goto a
	}
	eK = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[386])))
	jc = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[385])))
	cb = 41
	jd = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[384])))
	cc = Fn5713(m, Q, jd)
	a = m.M
	if cc == 0 {
		i = cb
		j = Q
		goto b
	}
	je = 0
	tQ = m.G1
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[313])))
	tS = m.Env.PyDict_SetItem(m, tR, jd, cc)
	a = m.M
	if tS < je {
		Y = cb
		Z = Q
		aa = cc
		ab = je
		goto h
	}
	jf = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jf {
		goto bb
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jg
	if jg != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
bb:
	cd = Fn5713(m, Q, jc)
	a = m.M
	if cd == 0 {
		i = cb
		j = Q
		goto b
	}
	jh = 0
	tT = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[313])))
	tV = m.Env.PyDict_SetItem(m, tU, jc, cd)
	a = m.M
	if tV < jh {
		Y = cb
		Z = Q
		aa = cd
		ab = jh
		goto h
	}
	ji = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ji {
		goto bc
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = jj
	if jj != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
bc:
	ce = Fn5713(m, Q, jb)
	a = m.M
	if ce == 0 {
		i = cb
		j = Q
		goto b
	}
	jk = 0
	tW = m.G1
	tX = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[313])))
	tY = m.Env.PyDict_SetItem(m, tX, jb, ce)
	a = m.M
	if tY < jk {
		l = cb
		n = Q
		o = ce
		p = jk
		goto c
	}
	jl = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jl {
		goto bd
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jm
	if jm != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
bd:
	jn = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jn {
		goto be
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jo
	if jo != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
be:
	jp = m.G1
	tZ = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tZ
	jq = 1
	t0 = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[389])))
	bg = Fn5712(m, t0, b+48, jq)
	a = m.M
	if bg == 0 {
		d = 46
		c = b
		e = jq
		goto a
	}
	jr = 46
	t1 = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[388])))
	cf = Fn5713(m, bg, js)
	a = m.M
	if cf == 0 {
		i = jr
		j = bg
		goto b
	}
	jt = 0
	t2 = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[313])))
	t4 = m.Env.PyDict_SetItem(m, t3, js, cf)
	a = m.M
	if t4 < jt {
		l = jr
		n = bg
		o = cf
		p = jt
		goto c
	}
	ju = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ju {
		goto bf
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jv
	if jv != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
bf:
	jw = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < jw {
		goto bg
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = jx
	if jx != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bg:
	jy = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t5
	C = 1
	t6 = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[391])))
	bh = Fn5712(m, t6, b+48, C)
	a = m.M
	if bh == 0 {
		d = 47
		c = b
		e = C
		goto a
	}
	jz = 47
	t7 = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[390])))
	cg = Fn5713(m, bh, jA)
	a = m.M
	if cg == 0 {
		i = jz
		j = bh
		goto b
	}
	jB = 0
	t8 = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[313])))
	ua = m.Env.PyDict_SetItem(m, t9, jA, cg)
	a = m.M
	if ua < jB {
		l = jz
		n = bh
		o = cg
		p = jB
		goto c
	}
	jC = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jC {
		goto bh
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = jD
	if jD != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
bh:
	jE = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < jE {
		goto bi
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = jF
	if jF != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bi:
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		d = 50
		c = b
		e = C
		goto a
	}
	jG = 0
	jH = m.G1
	ub = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[392])))
	uc = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[393])))
	ud = m.Env.PyDict_SetItem(m, g, ub, uc)
	a = m.M
	if ud < jG {
		py = jG
		goto aw
	}
	dA = 0
	jI = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[394])))
	uf = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[395])))
	ug = m.Env.PyDict_SetItem(m, g, ue, uf)
	a = m.M
	if ug < dA {
		py = dA
		goto aw
	}
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		q = 53
		r = g
		s = 0
		t = dA
		goto d
	}
	dB = 54
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		Y = dB
		Z = g
		aa = h
		ab = dA
		goto h
	}
	jJ = 0
	jK = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[392])))
	ui = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[396])))
	uj = m.Env.PyDict_SetItem(m, D, uh, ui)
	a = m.M
	if uj < jJ {
		aG = dB
		aH = g
		aI = D
		aJ = h
		aK = jJ
		goto n
	}
	dC = 0
	jL = m.G1
	uk = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[394])))
	ul = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[397])))
	um = m.Env.PyDict_SetItem(m, D, uk, ul)
	a = m.M
	if um < dC {
		aG = dB
		aH = g
		aI = D
		aJ = h
		aK = dC
		goto n
	}
	al = m.Env.PyDict_New(m)
	a = m.M
	if al == 0 {
		aG = 56
		aH = g
		aI = D
		aJ = h
		aK = dC
		goto n
	}
	aQ = m.Env.PyDict_New(m)
	a = m.M
	if aQ == 0 {
		pr = 56
		ps = g
		pt = D
		pu = h
		pv = al
		pw = dC
		goto ax
	}
	jM = 0
	jN = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[394])))
	uo = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[398])))
	up = m.Env.PyDict_SetItem(m, aQ, un, uo)
	a = m.M
	if up < jM {
		goto ay
	}
	bi = m.Env.PyDict_New(m)
	a = m.M
	if bi == 0 {
		goto ay
	}
	jO = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[394])))
	ur = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[399])))
	us = m.Env.PyDict_SetItem(m, bi, uq, ur)
	a = m.M
	if us < 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ
	ch = Fn5714(m, b+48, 2)
	a = m.M
	if ch == 0 {
		goto az
	}
	jP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jP {
		goto bj
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jQ
	if jQ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bj:
	jR = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < jR {
		goto bk
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = jS
	if jS != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bk:
	ut = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[400])))
	uv = m.Env.PyDict_SetItem(m, al, uu, ch)
	a = m.M
	if !(0 <= uv) {
		pk = 56
		pl = g
		pm = D
		pn = ch
		po = h
		pp = al
		goto aA
	}
	jT = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < jT {
		goto bl
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = jU
	if jU != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
bl:
	uw = m.G1
	ux = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[401])))
	uy = m.Env.PyDict_SetItem(m, D, ux, al)
	a = m.M
	if uy < 0 {
		a1 = dB
		a2 = g
		a3 = D
		a4 = h
		a5 = al
		goto o
	}
	jV = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < jV {
		goto bm
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = jW
	if jW != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bm:
	jX = 0
	uz = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[402])))
	uB = m.Env.PyDict_SetItem(m, h, uA, D)
	a = m.M
	if uB < jX {
		dZ = D
		d0 = jX
		goto y
	}
	jY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jY {
		goto bn
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jZ
	if jZ != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bn:
	eL = 58
	av = m.Env.PyDict_New(m)
	a = m.M
	if av == 0 {
		dY = eL
		goto z
	}
	j0 = 0
	j1 = m.G1
	uC = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[392])))
	uD = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[403])))
	uE = m.Env.PyDict_SetItem(m, av, uC, uD)
	a = m.M
	if uE < j0 {
		aG = eL
		aH = g
		aI = av
		aJ = h
		aK = j0
		goto n
	}
	j2 = 0
	j3 = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[394])))
	uG = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[398])))
	uH = m.Env.PyDict_SetItem(m, av, uF, uG)
	a = m.M
	if uH < j2 {
		a1 = eL
		a2 = g
		a3 = av
		a4 = h
		a5 = j2
		goto o
	}
	j4 = 0
	uI = m.G1
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[404])))
	uK = m.Env.PyDict_SetItem(m, h, uJ, av)
	a = m.M
	if uK < j4 {
		dZ = av
		d0 = j4
		goto y
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < j5 {
		goto bo
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = j6
	if j6 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bo:
	eM = 59
	aw = m.Env.PyDict_New(m)
	a = m.M
	if aw == 0 {
		dY = eM
		goto z
	}
	j7 = 0
	j8 = m.G1
	uL = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[392])))
	uM = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[405])))
	uN = m.Env.PyDict_SetItem(m, aw, uL, uM)
	a = m.M
	if uN < j7 {
		aG = eM
		aH = g
		aI = aw
		aJ = h
		aK = j7
		goto n
	}
	j9 = 0
	ka = m.G1
	uO = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[394])))
	uP = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[398])))
	uQ = m.Env.PyDict_SetItem(m, aw, uO, uP)
	a = m.M
	if uQ < j9 {
		a1 = eM
		a2 = g
		a3 = aw
		a4 = h
		a5 = j9
		goto o
	}
	kb = 0
	uR = m.G1
	uS = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[394])))
	uT = m.Env.PyDict_SetItem(m, h, uS, aw)
	a = m.M
	if uT < kb {
		dZ = aw
		d0 = kb
		goto y
	}
	kc = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < kc {
		goto bp
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = kd
	if kd != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bp:
	ke = 60
	aR = m.Env.PyDict_New(m)
	a = m.M
	if aR == 0 {
		dY = ke
		goto z
	}
	kf = 0
	kg = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[392])))
	uV = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[406])))
	uW = m.Env.PyDict_SetItem(m, aR, uU, uV)
	a = m.M
	if uW < kf {
		a1 = ke
		a2 = g
		a3 = aR
		a4 = h
		a5 = kf
		goto o
	}
	kh = 0
	uX = m.G1
	uY = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[407])))
	uZ = m.Env.PyDict_SetItem(m, h, uY, aR)
	a = m.M
	if uZ < kh {
		dZ = aR
		d0 = kh
		goto y
	}
	ki = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ki {
		goto bq
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = kj
	if kj != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bq:
	eN = 61
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax == 0 {
		dY = eN
		goto z
	}
	kk = 0
	kl = m.G1
	u0 = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[392])))
	u1 = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[408])))
	u2 = m.Env.PyDict_SetItem(m, ax, u0, u1)
	a = m.M
	if u2 < kk {
		aG = eN
		aH = g
		aI = ax
		aJ = h
		aK = kk
		goto n
	}
	km = 0
	kn = m.G1
	u3 = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[394])))
	u4 = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[395])))
	u5 = m.Env.PyDict_SetItem(m, ax, u3, u4)
	a = m.M
	if u5 < km {
		a1 = eN
		a2 = g
		a3 = ax
		a4 = h
		a5 = km
		goto o
	}
	ko = 0
	u6 = m.G1
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[409])))
	u8 = m.Env.PyDict_SetItem(m, h, u7, ax)
	a = m.M
	if !(ko <= u8) {
		a1 = 53
		a2 = g
		a3 = ax
		a4 = h
		a5 = ko
		goto o
	}
	kp = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < kp {
		goto br
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = kq
	if kq != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
br:
	kr = 0
	u9 = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[410])))
	vb = m.Env.PyDict_SetItem(m, g, va, h)
	a = m.M
	if !(kr <= vb) {
		d1 = 50
		d2 = g
		d3 = 0
		d4 = h
		d5 = kr
		goto x
	}
	ks = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ks {
		goto bs
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = kt
	if kt != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bs:
	eO = m.G1
	vc = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vc
	vd = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = vd
	ve = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ve
	ci = Fn5714(m, b+48, 3)
	a = m.M
	if ci == 0 {
		ku = 0
		q = 63
		r = g
		s = ku
		t = ku
		goto d
	}
	kv = 0
	vf = m.G1
	vg = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[411])))
	vh = m.Env.PyDict_SetItem(m, g, vg, ci)
	a = m.M
	if !(kv <= vh) {
		l = 50
		n = g
		o = ci
		p = kv
		goto c
	}
	kw = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < kw {
		goto bt
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = kx
	if kx != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
bt:
	ky = 0
	kz = m.G1
	vi = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[313])))
	vj = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[412])))
	vk = m.Env.PyDict_SetItem(m, vi, vj, g)
	a = m.M
	if !(ky <= vk) {
		q = 49
		r = g
		s = 0
		t = ky
		goto d
	}
	kA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < kA {
		goto bu
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = kB
	if kB != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bu:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		d = 67
		c = b
		e = C
		goto a
	}
	kC = 0
	eP = 67
	kD = m.G1
	vl = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[392])))
	vm = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[413])))
	vn = m.Env.PyDict_SetItem(m, v, vl, vm)
	a = m.M
	if vn < kC {
		fe = eP
		ff = v
		fg = kC
		goto J
	}
	dD = 0
	kE = m.G1
	vo = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[394])))
	vp = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[395])))
	vq = m.Env.PyDict_SetItem(m, v, vo, vp)
	a = m.M
	if vq < dD {
		fe = eP
		ff = v
		fg = dD
		goto J
	}
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		q = 70
		r = v
		s = 0
		t = dD
		goto d
	}
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		d1 = 71
		d2 = v
		d3 = 0
		d4 = H
		d5 = dD
		goto x
	}
	kF = 0
	kG = m.G1
	vr = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[392])))
	vs = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[414])))
	vt = m.Env.PyDict_SetItem(m, I, vr, vs)
	a = m.M
	if vt < kF {
		pj = kF
		goto aB
	}
	cB = 0
	kH = m.G1
	vu = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[394])))
	vv = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[397])))
	vw = m.Env.PyDict_SetItem(m, I, vu, vv)
	a = m.M
	if vw < cB {
		pj = cB
		goto aB
	}
	ay = m.Env.PyDict_New(m)
	a = m.M
	if ay == 0 {
		aG = 73
		aH = v
		aI = I
		aJ = H
		aK = cB
		goto n
	}
	vx = m.G1
	vy = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[370])))
	cj = Fn5715(m, vy)
	a = m.M
	if cj == 0 {
		pr = 73
		ps = v
		pt = I
		pu = H
		pv = ay
		pw = cB
		goto ax
	}
	vz = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[393])))
	ck = m.Env.PyNumber_Add(m, cj, vA)
	a = m.M
	if ck == 0 {
		ae = 73
		ac = v
		af = I
		ag = cj
		ah = 0
		ai = H
		aj = ay
		ak = cB
		goto l
	}
	kI = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < kI {
		goto bv
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = kJ
	if kJ != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
bv:
	vB = m.G1
	vC = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[415])))
	vD = m.Env.PyDict_SetItem(m, ay, vC, ck)
	a = m.M
	if !(0 <= vD) {
		kK = 0
		ae = 73
		ac = v
		af = I
		ag = kK
		ah = kK
		ai = H
		aj = ay
		ak = ck
		goto l
	}
	kL = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < kL {
		goto bw
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = kM
	if kM != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
bw:
	vE = m.G1
	vF = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[401])))
	vG = m.Env.PyDict_SetItem(m, I, vF, ay)
	a = m.M
	if !(0 <= vG) {
		a1 = 71
		a2 = v
		a3 = I
		a4 = H
		a5 = ay
		goto o
	}
	kN = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < kN {
		goto bx
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = kO
	if kO != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bx:
	kP = 0
	vH = m.G1
	vI = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[416])))
	vJ = m.Env.PyDict_SetItem(m, H, vI, I)
	a = m.M
	if !(kP <= vJ) {
		a1 = 70
		a2 = v
		a3 = I
		a4 = H
		a5 = kP
		goto o
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kQ {
		goto by
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kR
	if kR != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
by:
	kS = 0
	vK = m.G1
	vL = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[410])))
	vM = m.Env.PyDict_SetItem(m, v, vL, H)
	a = m.M
	if vM < kS {
		l = eP
		n = v
		o = H
		p = kS
		goto c
	}
	kT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < kT {
		goto bz
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = kU
	if kU != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bz:
	kV = 0
	kW = m.G1
	vN = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[313])))
	vO = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[417])))
	vP = m.Env.PyDict_SetItem(m, vN, vO, v)
	a = m.M
	if !(kV <= vP) {
		q = 66
		r = v
		s = 0
		t = kV
		goto d
	}
	kX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kX {
		goto bA
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kY
	if kY != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bA:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		d = 79
		c = b
		e = C
		goto a
	}
	kZ = 0
	cl = 79
	k0 = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[418])))
	vR = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[419])))
	vS = m.Env.PyDict_SetItem(m, x, vQ, vR)
	a = m.M
	if vS < kZ {
		fe = cl
		ff = x
		fg = kZ
		goto J
	}
	k1 = 0
	k2 = m.G1
	vT = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[420])))
	vU = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[421])))
	vV = m.Env.PyDict_SetItem(m, x, vT, vU)
	a = m.M
	if vV < k1 {
		z = cl
		A = x
		B = k1
		goto e
	}
	k3 = 0
	k4 = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[422])))
	vX = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[423])))
	vY = m.Env.PyDict_SetItem(m, x, vW, vX)
	a = m.M
	if vY < k3 {
		z = cl
		A = x
		B = k3
		goto e
	}
	k5 = 0
	k6 = m.G1
	vZ = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[424])))
	v0 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[425])))
	v1 = m.Env.PyDict_SetItem(m, x, vZ, v0)
	a = m.M
	if v1 < k5 {
		z = cl
		A = x
		B = k5
		goto e
	}
	k7 = 0
	k8 = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[426])))
	v3 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[427])))
	v4 = m.Env.PyDict_SetItem(m, x, v2, v3)
	a = m.M
	if v4 < k7 {
		z = cl
		A = x
		B = k7
		goto e
	}
	k9 = 0
	la = m.G1
	v5 = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[428])))
	v6 = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[429])))
	v7 = m.Env.PyDict_SetItem(m, x, v5, v6)
	a = m.M
	if !(k9 <= v7) {
		lb = 0
		dT = cl
		dU = x
		dV = lb
		dW = k9
		dX = lb
		goto A
	}
	eQ = 0
	lc = m.G1
	v8 = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[313])))
	v9 = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[430])))
	wa = m.Env.PyDict_SetItem(m, v8, v9, x)
	a = m.M
	if !(eQ <= wa) {
		q = 78
		r = x
		s = 0
		t = eQ
		goto d
	}
	ld = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ld {
		goto bB
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = le
	if le != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bB:
	lf = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[431])))
	wc = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[432])))
	f = Fn5716(m, wb, wc)
	a = m.M
	if f == 0 {
		d = 89
		c = b
		e = C
		goto a
	}
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		q = 89
		r = f
		s = 0
		t = eQ
		goto d
	}
	lg = 0
	lh = m.G1
	wd = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[433])))
	we = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[434])))
	wf = m.Env.PyDict_SetItem(m, ad, wd, we)
	a = m.M
	if wf < lg {
		cv = lg
		goto r
	}
	li = 0
	lj = m.G1
	wg = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[435])))
	wh = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[434])))
	wi = m.Env.PyDict_SetItem(m, ad, wg, wh)
	a = m.M
	if wi < li {
		cv = li
		goto r
	}
	lk = 0
	ll = m.G1
	wj = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[436])))
	wk = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[434])))
	wl = m.Env.PyDict_SetItem(m, ad, wj, wk)
	a = m.M
	if wl < lk {
		cv = lk
		goto r
	}
	lm = 0
	ln = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[437])))
	wn = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[434])))
	wo = m.Env.PyDict_SetItem(m, ad, wm, wn)
	a = m.M
	if wo < lm {
		cv = lm
		goto r
	}
	lo = 0
	lp = m.G1
	wp = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[438])))
	wq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[439])))
	wr = m.Env.PyDict_SetItem(m, ad, wp, wq)
	a = m.M
	if wr < lo {
		cv = lo
		goto r
	}
	ws = *(*int32)(unsafe.Add(a, uint32(f)+4))
	wt = m.G9
	wu = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[440])))
	if ws != wt {
		goto cQ
	}
	wv = m.Env.PyDict_SetItem(m, f, lq, ad)
	a = m.M
	lr = wv
cR:
	ls = 0
	if lr < ls {
		cv = ls
		goto r
	}
	lt = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < lt {
		goto bC
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = lu
	if lu != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bC:
	dE = 90
	wx = m.G1
	wy = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[335])))
	cm = Fn5715(m, wy)
	a = m.M
	if cm == 0 {
		cW = dE
		goto u
	}
	wz = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = wz
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dF
	wA = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[441])))
	if bj == dF {
		fa = dE
		fb = dF
		fc = cm
		goto K
	}
	lv = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < lv {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = lv + 1
cS:
	bk = m.Env.PyObject_Vectorcall(m, cm, b+52, int32(-2147483648), bj)
	a = m.M
	lw = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < lw {
		goto bD
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = lx
	if lx != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bD:
	ly = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ly {
		goto bE
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = lz
	if lz != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
bE:
	if bk == 0 {
		pf = dE
		pg = dF
		goto aC
	}
	wB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	wC = m.G9
	wD = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[433])))
	if wB != wC {
		goto cT
	}
	wE = m.Env.PyDict_SetItem(m, f, lA, bk)
	a = m.M
	lB = wE
cU:
	lC = 0
	if lB < lC {
		l = dE
		n = f
		o = bk
		p = lC
		goto c
	}
	lD = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < lD {
		goto bF
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = lE
	if lE != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bF:
	dG = 91
	wG = m.G1
	wH = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[335])))
	cn = Fn5715(m, wH)
	a = m.M
	if cn == 0 {
		cW = dG
		goto u
	}
	wI = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = wI
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dH
	wJ = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[441])))
	if bl == dH {
		q = dG
		r = f
		s = dH
		t = cn
		goto d
	}
	lF = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < lF {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = lF + 1
cV:
	bm = m.Env.PyObject_Vectorcall(m, cn, b+52, int32(-2147483648), bl)
	a = m.M
	lG = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < lG {
		goto bG
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = lH
	if lH != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bG:
	lI = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < lI {
		goto bH
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = lJ
	if lJ != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
bH:
	if bm == 0 {
		pd = dG
		pe = dH
		goto aD
	}
	wK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	wL = m.G9
	wM = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[435])))
	if wK != wL {
		goto cW
	}
	wN = m.Env.PyDict_SetItem(m, f, lK, bm)
	a = m.M
	lL = wN
cX:
	lM = 0
	if lL < lM {
		l = dG
		n = f
		o = bm
		p = lM
		goto c
	}
	lN = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < lN {
		goto bI
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = lO
	if lO != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bI:
	eR = 92
	wP = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[335])))
	co = Fn5715(m, wQ)
	a = m.M
	if co == 0 {
		cW = eR
		goto u
	}
	wR = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = wR
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eS
	wS = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(wS)+uint32(_consts[441])))
	if bn == eS {
		lU = co
		goto cY
	}
	lP = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < lP {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = lP + 1
cZ:
	bo = m.Env.PyObject_Vectorcall(m, co, b+52, int32(-2147483648), bn)
	a = m.M
	lQ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < lQ {
		goto bJ
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = lR
	if lR != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bJ:
	lS = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < lS {
		goto bK
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = lT
	if lT != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
bK:
	if bo != 0 {
		goto c0
	}
	lU = 0
cY:
	dI = 0
	ae = eR
	ac = f
	af = lU
	ag = eS
	ah = dI
	ai = dI
	aj = dI
	ak = dI
	goto l
cQ:
	ww = m.Env.PyObject_SetItem(m, f, lq, ad)
	a = m.M
	lr = ww
	goto cR
cT:
	wF = m.Env.PyObject_SetItem(m, f, lA, bk)
	a = m.M
	lB = wF
	goto cU
cW:
	wO = m.Env.PyObject_SetItem(m, f, lK, bm)
	a = m.M
	lL = wO
	goto cX
c0:
	wT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	wU = m.G9
	wV = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[436])))
	if wT != wU {
		goto c1
	}
	wW = m.Env.PyDict_SetItem(m, f, lV, bo)
	a = m.M
	lW = wW
c2:
	lX = 0
	if lW < lX {
		l = eR
		n = f
		o = bo
		p = lX
		goto c
	}
	lY = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < lY {
		goto bL
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = lZ
	if lZ != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bL:
	dJ = 93
	wY = m.G1
	wZ = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[335])))
	cp = Fn5715(m, wZ)
	a = m.M
	if cp == 0 {
		cW = dJ
		goto u
	}
	w0 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w0
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dK
	w1 = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[441])))
	if bp == dK {
		fa = dJ
		fb = dK
		fc = cp
		goto K
	}
	l1 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < l1 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = l1 + 1
c3:
	bq = m.Env.PyObject_Vectorcall(m, cp, b+52, int32(-2147483648), bp)
	a = m.M
	l2 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < l2 {
		goto bM
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = l3
	if l3 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bM:
	l4 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < l4 {
		goto bN
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = l5
	if l5 != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
bN:
	if bq == 0 {
		pf = dJ
		pg = dK
		goto aC
	}
	w2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	w3 = m.G9
	w4 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[437])))
	if w2 != w3 {
		goto c4
	}
	w5 = m.Env.PyDict_SetItem(m, f, l6, bq)
	a = m.M
	l7 = w5
c5:
	l8 = 0
	if l7 < l8 {
		l = dJ
		n = f
		o = bq
		p = l8
		goto c
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < l9 {
		goto bO
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = ma
	if ma != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bO:
	dL = 94
	w7 = m.G1
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[335])))
	cq = Fn5715(m, w8)
	a = m.M
	if cq == 0 {
		cW = dL
		goto u
	}
	w9 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w9
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dM
	xa = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[441])))
	if br == dM {
		q = dL
		r = f
		s = dM
		t = cq
		goto d
	}
	mb = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < mb {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = mb + 1
c6:
	bs = m.Env.PyObject_Vectorcall(m, cq, b+52, int32(-2147483648), br)
	a = m.M
	mc = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < mc {
		goto bP
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = md
	if md != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bP:
	me = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < me {
		goto bQ
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = mf
	if mf != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
bQ:
	if bs == 0 {
		pd = dL
		pe = dM
		goto aD
	}
	xb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	xc = m.G9
	xd = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[438])))
	if xb != xc {
		goto c7
	}
	xe = m.Env.PyDict_SetItem(m, f, mg, bs)
	a = m.M
	mh = xe
c8:
	mi = 0
	if mh < mi {
		l = dL
		n = f
		o = bs
		p = mi
		goto c
	}
	mj = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < mj {
		goto bR
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = mk
	if mk != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bR:
	ml = 0
	mm = m.G1
	xg = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[431])))
	xh = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[316])))
	aA = Fn5717(m, xg, xh, f)
	a = m.M
	if aA != 0 {
		goto c9
	}
	z = 89
	A = f
	B = ml
	goto e
c1:
	wX = m.Env.PyObject_SetItem(m, f, lV, bo)
	a = m.M
	lW = wX
	goto c2
c4:
	w6 = m.Env.PyObject_SetItem(m, f, l6, bq)
	a = m.M
	l7 = w6
	goto c5
c7:
	xf = m.Env.PyObject_SetItem(m, f, mg, bs)
	a = m.M
	mh = xf
	goto c8
c9:
	xi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	mn = 88
	xj = m.G1
	xk = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[334])))
	cC = Fn5715(m, xk)
	a = m.M
	if cC == 0 {
		U = mn
		V = f
		W = ml
		X = aA
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aA
	mo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mo
	cr = Fn5718(m, cC, b+52, -2147483647)
	a = m.M
	mp = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < mp {
		goto bS
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = mq
	if mq != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
bS:
	if cr == 0 {
		l = mn
		n = f
		o = aA
		p = mo
		goto c
	}
	mr = 0
	ms = m.G1
	xl = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[313])))
	xm = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[431])))
	xn = m.Env.PyDict_SetItem(m, xl, xm, cr)
	a = m.M
	if !(mr <= xn) {
		pE = 89
		pF = f
		pG = 0
		pH = aA
		pI = mr
		pJ = cr
		goto ad
	}
	mt = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < mt {
		goto bT
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = mu
	if mu != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
bT:
	mv = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < mv {
		goto bU
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = mw
	if mw != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bU:
	mx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < mx {
		goto bV
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = my
	if my != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bV:
	am = m.Env.PyDict_New(m)
	a = m.M
	if am == 0 {
		d = 99
		c = b
		e = C
		goto a
	}
	mz = 0
	eT = 99
	mA = m.G1
	xo = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[442])))
	xp = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[353])))
	xq = m.Env.PyDict_SetItem(m, am, xo, xp)
	a = m.M
	if xq < mz {
		z = eT
		A = am
		B = mz
		goto e
	}
	eU = 0
	mB = m.G1
	xr = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[443])))
	xs = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[431])))
	xt = m.Env.PyDict_SetItem(m, am, xr, xs)
	a = m.M
	if xt < eU {
		z = eT
		A = am
		B = eU
		goto e
	}
	cD = m.G1
	xu = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[444])))
	xv = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[432])))
	xw = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[313])))
	xx = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[445])))
	aS = Fn5719(m, cD+794192, xu, xv, xw, xx)
	a = m.M
	if aS == 0 {
		dQ = eT
		dR = am
		dS = eU
		goto B
	}
	xy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+76)) = am
	cE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cE {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cE + 1
	if cE == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cE
	if cE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
M:
	mC = 0
	mD = m.G1
	xz = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[313])))
	xA = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[444])))
	xB = m.Env.PyDict_SetItem(m, xz, xA, aS)
	a = m.M
	if !(mC <= xB) {
		K = 99
		L = mC
		N = aS
		goto g
	}
	mE = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < mE {
		goto bW
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = mF
	if mF != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bW:
	an = m.Env.PyDict_New(m)
	a = m.M
	if an == 0 {
		d = 132
		c = b
		e = C
		goto a
	}
	mG = 0
	eV = 132
	mH = m.G1
	xC = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[438])))
	xD = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[439])))
	xE = m.Env.PyDict_SetItem(m, an, xC, xD)
	a = m.M
	if xE < mG {
		K = eV
		L = mG
		N = an
		goto g
	}
	eW = 0
	mI = m.G1
	xF = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[443])))
	xG = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[446])))
	xH = m.Env.PyDict_SetItem(m, an, xF, xG)
	a = m.M
	if xH < eW {
		K = eV
		L = eW
		N = an
		goto g
	}
	cF = m.G1
	xI = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[447])))
	xJ = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[432])))
	xK = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[313])))
	xL = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[448])))
	aT = Fn5719(m, cF+794208, xI, xJ, xK, xL)
	a = m.M
	if aT == 0 {
		K = eV
		L = eW
		N = an
		goto g
	}
	xM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+76)) = an
	cG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cG {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cG + 1
	if cG == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cG
	if cG != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
N:
	mJ = 0
	mK = m.G1
	xN = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[313])))
	xO = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[447])))
	xP = m.Env.PyDict_SetItem(m, xN, xO, aT)
	a = m.M
	if !(mJ <= xP) {
		q = 132
		r = aT
		s = 0
		t = mJ
		goto d
	}
	mL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < mL {
		goto bX
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = mM
	if mM != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bX:
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		d = 159
		c = b
		e = C
		goto a
	}
	eX = 0
	aU = 159
	xQ = m.G1
	xR = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[449])))
	xS = m.G26
	xT = m.Env.PyDict_SetItem(m, G, xR, xS)
	a = m.M
	if xT < eX {
		z = aU
		A = G
		B = eX
		goto e
	}
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		z = aU
		A = G
		B = eX
		goto e
	}
	mN = 0
	mO = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[450])))
	xV = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[431])))
	xW = m.Env.PyDict_SetItem(m, y, xU, xV)
	a = m.M
	if xW < mN {
		U = aU
		V = G
		W = mN
		X = y
		goto i
	}
	mP = 0
	mQ = m.G1
	xX = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[451])))
	xY = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[382])))
	xZ = m.Env.PyDict_SetItem(m, y, xX, xY)
	a = m.M
	if xZ < mP {
		U = aU
		V = G
		W = mP
		X = y
		goto i
	}
	mR = 0
	mS = m.G1
	x0 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[452])))
	x1 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[453])))
	x2 = m.Env.PyDict_SetItem(m, y, x0, x1)
	a = m.M
	if x2 < mR {
		U = aU
		V = G
		W = mR
		X = y
		goto i
	}
	mT = 0
	mU = m.G1
	x3 = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[449])))
	x4 = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[454])))
	x5 = m.Env.PyDict_SetItem(m, y, x3, x4)
	a = m.M
	if x5 < mT {
		U = aU
		V = G
		W = mT
		X = y
		goto i
	}
	eY = 0
	mV = m.G1
	x6 = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[443])))
	x7 = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[455])))
	x8 = m.Env.PyDict_SetItem(m, y, x6, x7)
	a = m.M
	if x8 < eY {
		U = aU
		V = G
		W = eY
		X = y
		goto i
	}
	cH = m.G1
	x9 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[456])))
	ya = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[432])))
	yb = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[313])))
	yc = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[457])))
	aB = Fn5719(m, cH+794224, x9, ya, yb, yc)
	a = m.M
	if aB == 0 {
		o8 = aU
		o9 = G
		pa = eY
		pb = y
		goto aE
	}
	yd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+68)) = G
	mW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < mW {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = mW + 1
da:
	*(*int32)(unsafe.Add(a, uint32(aB)+76)) = y
	mX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < mX {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = mX + 1
db:
	mY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < mY {
		goto bY
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = mZ
	if mZ != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bY:
	m0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < m0 {
		goto bZ
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = m1
	if m1 != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bZ:
	m2 = m.G1
	ye = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[313])))
	yf = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[456])))
	yg = m.Env.PyDict_SetItem(m, ye, yf, aB)
	a = m.M
	if !(0 <= yg) {
		aL = 159
		aM = 0
		aN = aB
		goto q
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < m3 {
		goto b0
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = m4
	if m4 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
b0:
	az = m.Env.PyDict_New(m)
	a = m.M
	if az == 0 {
		d = 223
		c = b
		e = C
		goto a
	}
	yh = m.G1
	yi = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[449])))
	yj = m.G26
	yk = m.Env.PyDict_SetItem(m, az, yi, yj)
	a = m.M
	if yk < 0 {
		goto aF
	}
	R = m.Env.PyDict_New(m)
	a = m.M
	if R == 0 {
		goto aF
	}
	m5 = 0
	m6 = m.G1
	yl = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[458])))
	ym = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[459])))
	yn = m.Env.PyDict_SetItem(m, R, yl, ym)
	a = m.M
	if yn < m5 {
		cu = m5
		goto s
	}
	m7 = 0
	m8 = m.G1
	yo = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[451])))
	yp = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[382])))
	yq = m.Env.PyDict_SetItem(m, R, yo, yp)
	a = m.M
	if yq < m7 {
		cu = m7
		goto s
	}
	m9 = 0
	na = m.G1
	yr = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[452])))
	ys = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[453])))
	yt = m.Env.PyDict_SetItem(m, R, yr, ys)
	a = m.M
	if yt < m9 {
		cu = m9
		goto s
	}
	nb = 0
	nc = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[449])))
	yv = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[454])))
	yw = m.Env.PyDict_SetItem(m, R, yu, yv)
	a = m.M
	if yw < nb {
		cu = nb
		goto s
	}
	eZ = 0
	nd = m.G1
	yx = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[443])))
	yy = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[460])))
	yz = m.Env.PyDict_SetItem(m, R, yx, yy)
	a = m.M
	if yz < eZ {
		cu = eZ
		goto s
	}
	cI = m.G1
	yA = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[461])))
	yB = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[432])))
	yC = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[313])))
	yD = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[462])))
	aC = Fn5719(m, cI+794240, yA, yB, yC, yD)
	a = m.M
	if aC == 0 {
		cu = eZ
		goto s
	}
	yE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+68)) = az
	ne = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ne {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ne + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(aC)+76)) = R
	nf = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < nf {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = nf + 1
dd:
	ng = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ng {
		goto b1
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = nh
	if nh != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
b1:
	ni = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ni {
		goto b2
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = nj
	if nj != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
b2:
	nk = 0
	nl = m.G1
	yF = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[313])))
	yG = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[461])))
	yH = m.Env.PyDict_SetItem(m, yF, yG, aC)
	a = m.M
	if !(nk <= yH) {
		q = 223
		r = aC
		s = 0
		t = nk
		goto d
	}
	nm = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < nm {
		goto b3
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = nn
	if nn != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
b3:
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		d = 258
		c = b
		e = C
		goto a
	}
	no = 0
	dN = 258
	np = m.G1
	yI = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[463])))
	yJ = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[464])))
	yK = m.Env.PyDict_SetItem(m, S, yI, yJ)
	a = m.M
	if yK < no {
		z = dN
		A = S
		B = no
		goto e
	}
	nq = 0
	nr = m.G1
	yL = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[465])))
	yM = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[466])))
	yN = m.Env.PyDict_SetItem(m, S, yL, yM)
	a = m.M
	if yN < nq {
		z = dN
		A = S
		B = nq
		goto e
	}
	e0 = 0
	ns = m.G1
	yO = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[443])))
	yP = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[466])))
	yQ = m.Env.PyDict_SetItem(m, S, yO, yP)
	a = m.M
	if yQ < e0 {
		z = dN
		A = S
		B = e0
		goto e
	}
	cJ = m.G1
	yR = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[467])))
	yS = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[432])))
	yT = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[313])))
	yU = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[468])))
	aV = Fn5719(m, cJ+794256, yR, yS, yT, yU)
	a = m.M
	if aV == 0 {
		dQ = dN
		dR = S
		dS = e0
		goto B
	}
	yV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+76)) = S
	cK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cK {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cK + 1
	if cK == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cK
	if cK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
O:
	nt = 0
	nu = m.G1
	yW = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[313])))
	yX = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[467])))
	yY = m.Env.PyDict_SetItem(m, yW, yX, aV)
	a = m.M
	if !(nt <= yY) {
		K = 258
		L = nt
		N = aV
		goto g
	}
	nv = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < nv {
		goto b4
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = nw
	if nw != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
b4:
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		d = 273
		c = b
		e = C
		goto a
	}
	nx = 0
	dO = 273
	ny = m.G1
	yZ = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[463])))
	y0 = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[464])))
	y1 = m.Env.PyDict_SetItem(m, T, yZ, y0)
	a = m.M
	if y1 < nx {
		K = dO
		L = nx
		N = T
		goto g
	}
	nz = 0
	nA = m.G1
	y2 = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[465])))
	y3 = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[466])))
	y4 = m.Env.PyDict_SetItem(m, T, y2, y3)
	a = m.M
	if y4 < nz {
		K = dO
		L = nz
		N = T
		goto g
	}
	e1 = 0
	nB = m.G1
	y5 = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[443])))
	y6 = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[466])))
	y7 = m.Env.PyDict_SetItem(m, T, y5, y6)
	a = m.M
	if y7 < e1 {
		K = dO
		L = e1
		N = T
		goto g
	}
	cL = m.G1
	y8 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[469])))
	y9 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[432])))
	za = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[313])))
	zb = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[470])))
	aW = Fn5719(m, cL+794272, y8, y9, za, zb)
	a = m.M
	if aW == 0 {
		K = dO
		L = e1
		N = T
		goto g
	}
	zc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+76)) = T
	cM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cM {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cM + 1
	if cM == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cM
	if cM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
P:
	nC = 0
	nD = m.G1
	zd = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[313])))
	ze = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[469])))
	zf = m.Env.PyDict_SetItem(m, zd, ze, aW)
	a = m.M
	if !(nC <= zf) {
		q = 273
		r = aW
		s = 0
		t = nC
		goto d
	}
	nE = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < nE {
		goto b5
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = nF
	if nF != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
b5:
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		d = 279
		c = b
		e = C
		goto a
	}
	nG = 0
	cN = 279
	nH = m.G1
	zg = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[463])))
	zh = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[464])))
	zi = m.Env.PyDict_SetItem(m, J, zg, zh)
	a = m.M
	if zi < nG {
		z = cN
		A = J
		B = nG
		goto e
	}
	nI = 0
	nJ = m.G1
	zj = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[465])))
	zk = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[466])))
	zl = m.Env.PyDict_SetItem(m, J, zj, zk)
	a = m.M
	if zl < nI {
		z = cN
		A = J
		B = nI
		goto e
	}
	nK = 0
	nL = m.G1
	zm = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[471])))
	zn = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[472])))
	zo = m.Env.PyDict_SetItem(m, J, zm, zn)
	a = m.M
	if zo < nK {
		z = cN
		A = J
		B = nK
		goto e
	}
	e2 = 0
	nM = m.G1
	zp = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[443])))
	zq = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[473])))
	zr = m.Env.PyDict_SetItem(m, J, zp, zq)
	a = m.M
	if zr < e2 {
		z = cN
		A = J
		B = e2
		goto e
	}
	cO = m.G1
	zs = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[474])))
	zt = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[432])))
	zu = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[313])))
	zv = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[475])))
	aX = Fn5719(m, cO+794288, zs, zt, zu, zv)
	a = m.M
	if aX == 0 {
		dQ = cN
		dR = J
		dS = e2
		goto B
	}
	zw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+76)) = J
	cP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cP {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cP + 1
	if cP == 1073741823 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cP
	if cP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Q:
	nN = 0
	nO = m.G1
	zx = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[313])))
	zy = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[474])))
	zz = m.Env.PyDict_SetItem(m, zx, zy, aX)
	a = m.M
	if !(nN <= zz) {
		K = 279
		L = nN
		N = aX
		goto g
	}
	nP = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < nP {
		goto b6
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = nQ
	if nQ != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
b6:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		d = 303
		c = b
		e = C
		goto a
	}
	e3 = 0
	nR = 303
	zA = m.G1
	zB = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[449])))
	zC = m.G26
	zD = m.Env.PyDict_SetItem(m, E, zB, zC)
	a = m.M
	if zD < e3 {
		K = nR
		L = e3
		N = E
		goto g
	}
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		K = nR
		L = e3
		N = E
		goto g
	}
	nS = 0
	bt = 303
	nT = m.G1
	zE = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[463])))
	zF = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[464])))
	zG = m.Env.PyDict_SetItem(m, w, zE, zF)
	a = m.M
	if zG < nS {
		U = bt
		V = w
		W = nS
		X = E
		goto i
	}
	nU = 0
	nV = m.G1
	zH = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[471])))
	zI = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[472])))
	zJ = m.Env.PyDict_SetItem(m, w, zH, zI)
	a = m.M
	if zJ < nU {
		U = bt
		V = w
		W = nU
		X = E
		goto i
	}
	nW = 0
	nX = m.G1
	zK = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[451])))
	zL = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[382])))
	zM = m.Env.PyDict_SetItem(m, w, zK, zL)
	a = m.M
	if zM < nW {
		U = bt
		V = w
		W = nW
		X = E
		goto i
	}
	nY = 0
	nZ = m.G1
	zN = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[452])))
	zO = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[453])))
	zP = m.Env.PyDict_SetItem(m, w, zN, zO)
	a = m.M
	if zP < nY {
		U = bt
		V = w
		W = nY
		X = E
		goto i
	}
	n0 = 0
	n1 = m.G1
	zQ = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[449])))
	zR = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[454])))
	zS = m.Env.PyDict_SetItem(m, w, zQ, zR)
	a = m.M
	if zS < n0 {
		U = bt
		V = w
		W = n0
		X = E
		goto i
	}
	e4 = 0
	n2 = m.G1
	zT = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[443])))
	zU = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[476])))
	zV = m.Env.PyDict_SetItem(m, w, zT, zU)
	a = m.M
	if zV < e4 {
		U = bt
		V = w
		W = e4
		X = E
		goto i
	}
	cQ = m.G1
	zW = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[477])))
	zX = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[432])))
	zY = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[313])))
	zZ = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[478])))
	aD = Fn5719(m, cQ+794304, zW, zX, zY, zZ)
	a = m.M
	if aD == 0 {
		o8 = bt
		o9 = w
		pa = e4
		pb = E
		goto aE
	}
	z0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+68)) = E
	n3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < n3 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = n3 + 1
de:
	*(*int32)(unsafe.Add(a, uint32(aD)+76)) = w
	n4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < n4 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = n4 + 1
df:
	n5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < n5 {
		goto b7
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = n6
	if n6 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
b7:
	n7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < n7 {
		goto b8
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = n8
	if n8 != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
b8:
	n9 = m.G1
	z1 = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[313])))
	z2 = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[477])))
	z3 = m.Env.PyDict_SetItem(m, z1, z2, aD)
	a = m.M
	if !(0 <= z3) {
		aL = 303
		aM = 0
		aN = aD
		goto q
	}
	oa = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < oa {
		goto b9
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ob
	if ob != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
b9:
	aE = m.Env.PyDict_New(m)
	a = m.M
	if aE == 0 {
		d = 535
		c = b
		e = C
		goto a
	}
	oc = m.G1
	z4 = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[479])))
	z5 = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[480])))
	z6 = m.Env.PyDict_SetItem(m, aE, z4, z5)
	a = m.M
	if z6 < 0 {
		goto L
	}
	od = m.G1
	z7 = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[443])))
	z8 = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[481])))
	z9 = m.Env.PyDict_SetItem(m, aE, z7, z8)
	a = m.M
	if z9 < 0 {
		goto L
	}
	cR = m.G1
	Aa = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[482])))
	Ab = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[432])))
	Ac = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[313])))
	Ad = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[483])))
	aY = Fn5719(m, cR+794320, Aa, Ab, Ac, Ad)
	a = m.M
	if aY == 0 {
		goto L
	}
	Ae = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+76)) = aE
	cS = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cS {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cS + 1
	if cS == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cS
	if cS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
R:
	oe = 0
	of = m.G1
	Af = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[313])))
	Ag = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[482])))
	Ah = m.Env.PyDict_SetItem(m, Af, Ag, aY)
	a = m.M
	if !(oe <= Ah) {
		q = 535
		r = aY
		s = 0
		t = oe
		goto d
	}
	og = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < og {
		goto ca
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = oh
	if oh != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ca:
	ao = m.Env.PyDict_New(m)
	a = m.M
	if ao == 0 {
		d = 543
		c = b
		e = C
		goto a
	}
	oi = 0
	e5 = 543
	oj = m.G1
	Ai = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[484])))
	Aj = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[485])))
	Ak = m.Env.PyDict_SetItem(m, ao, Ai, Aj)
	a = m.M
	if Ak < oi {
		z = e5
		A = ao
		B = oi
		goto e
	}
	e6 = 0
	ok = m.G1
	Al = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[443])))
	Am = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[434])))
	An = m.Env.PyDict_SetItem(m, ao, Al, Am)
	a = m.M
	if An < e6 {
		z = e5
		A = ao
		B = e6
		goto e
	}
	cT = m.G1
	Ao = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[486])))
	Ap = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[432])))
	Aq = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[313])))
	Ar = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[487])))
	aZ = Fn5719(m, cT+794336, Ao, Ap, Aq, Ar)
	a = m.M
	if aZ == 0 {
		dQ = e5
		dR = ao
		dS = e6
		goto B
	}
	As = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+76)) = ao
	cU = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cU {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cU + 1
	if cU == 1073741823 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cU
	if cU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
S:
	ol = m.G1
	At = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[313])))
	Au = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[486])))
	Av = m.Env.PyDict_SetItem(m, At, Au, aZ)
	a = m.M
	if !(0 <= Av) {
		aL = 543
		aM = 0
		aN = aZ
		goto q
	}
	om = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < om {
		goto cb
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = on
	if on != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
cb:
	u = m.Env.X_PyDict_NewPresized(m, int32(11))
	a = m.M
	if u == 0 {
		d = 577
		c = b
		e = C
		goto a
	}
	oo = m.G1
	Aw = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[488])))
	Ax = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[489])))
	Ay = m.Env.PyDict_SetItem(m, u, Aw, Ax)
	a = m.M
	if Ay < 0 {
		goto j
	}
	Az = m.G1
	AA = *(*int32)(unsafe.Add(a, uint32(Az)+uint32(_consts[490])))
	AB = m.G5
	AC = m.Env.PyDict_SetItem(m, u, AA, AB)
	a = m.M
	if AC < 0 {
		goto j
	}
	AD = m.G1
	AE = *(*int32)(unsafe.Add(a, uint32(AD)+uint32(_consts[491])))
	AF = m.G5
	AG = m.Env.PyDict_SetItem(m, u, AE, AF)
	a = m.M
	if AG < 0 {
		goto j
	}
	AH = m.G1
	AI = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[492])))
	AJ = m.G5
	AK = m.Env.PyDict_SetItem(m, u, AI, AJ)
	a = m.M
	if AK < 0 {
		goto j
	}
	AL = m.G1
	AM = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[493])))
	AN = m.G5
	AO = m.Env.PyDict_SetItem(m, u, AM, AN)
	a = m.M
	if AO < 0 {
		goto j
	}
	AP = m.G1
	AQ = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[494])))
	AR = m.G5
	AS = m.Env.PyDict_SetItem(m, u, AQ, AR)
	a = m.M
	if AS < 0 {
		goto j
	}
	AT = m.G1
	AU = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[495])))
	AV = m.G5
	AW = m.Env.PyDict_SetItem(m, u, AU, AV)
	a = m.M
	if AW < 0 {
		goto j
	}
	AX = m.G1
	AY = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[496])))
	AZ = m.G5
	A0 = m.Env.PyDict_SetItem(m, u, AY, AZ)
	a = m.M
	if A0 < 0 {
		goto j
	}
	A1 = m.G1
	A2 = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[497])))
	A3 = m.G5
	A4 = m.Env.PyDict_SetItem(m, u, A2, A3)
	a = m.M
	if A4 < 0 {
		goto j
	}
	A5 = m.G1
	A6 = *(*int32)(unsafe.Add(a, uint32(A5)+uint32(_consts[449])))
	A7 = m.G26
	A8 = m.Env.PyDict_SetItem(m, u, A6, A7)
	a = m.M
	if A8 < 0 {
		goto j
	}
	A9 = m.G1
	Ba = *(*int32)(unsafe.Add(a, uint32(A9)+uint32(_consts[498])))
	Bb = m.G5
	Bc = m.Env.PyDict_SetItem(m, u, Ba, Bb)
	a = m.M
	if Bc < 0 {
		goto j
	}
	k = m.Env.X_PyDict_NewPresized(m, int32(15))
	a = m.M
	if k == 0 {
		goto j
	}
	op = 0
	e7 = 577
	oq = m.G1
	Bd = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[392])))
	Be = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[466])))
	Bf = m.Env.PyDict_SetItem(m, k, Bd, Be)
	a = m.M
	if Bf < op {
		a0 = op
		goto p
	}
	or = 0
	os = m.G1
	Bg = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[499])))
	Bh = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[466])))
	Bi = m.Env.PyDict_SetItem(m, k, Bg, Bh)
	a = m.M
	if Bi < or {
		a0 = or
		goto p
	}
	ot = 0
	ou = m.G1
	Bj = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[488])))
	Bk = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[466])))
	Bl = m.Env.PyDict_SetItem(m, k, Bj, Bk)
	a = m.M
	if Bl < ot {
		a0 = ot
		goto p
	}
	ov = 0
	ow = m.G1
	Bm = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[490])))
	Bn = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[500])))
	Bo = m.Env.PyDict_SetItem(m, k, Bm, Bn)
	a = m.M
	if Bo < ov {
		a0 = ov
		goto p
	}
	ox = 0
	oy = m.G1
	Bp = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[491])))
	Bq = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[500])))
	Br = m.Env.PyDict_SetItem(m, k, Bp, Bq)
	a = m.M
	if Br < ox {
		a0 = ox
		goto p
	}
	oz = 0
	oA = m.G1
	Bs = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[484])))
	Bt = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[485])))
	Bu = m.Env.PyDict_SetItem(m, k, Bs, Bt)
	a = m.M
	if Bu < oz {
		a0 = oz
		goto p
	}
	oB = 0
	oC = m.G1
	Bv = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[492])))
	Bw = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[501])))
	Bx = m.Env.PyDict_SetItem(m, k, Bv, Bw)
	a = m.M
	if Bx < oB {
		a0 = oB
		goto p
	}
	oD = 0
	oE = m.G1
	By = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[493])))
	Bz = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[502])))
	BA = m.Env.PyDict_SetItem(m, k, By, Bz)
	a = m.M
	if BA < oD {
		a0 = oD
		goto p
	}
	oF = 0
	oG = m.G1
	BB = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[494])))
	BC = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[503])))
	BD = m.Env.PyDict_SetItem(m, k, BB, BC)
	a = m.M
	if BD < oF {
		ct = oF
		goto t
	}
	oH = 0
	oI = m.G1
	BE = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[495])))
	BF = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[500])))
	BG = m.Env.PyDict_SetItem(m, k, BE, BF)
	a = m.M
	if BG < oH {
		ct = oH
		goto t
	}
	oJ = 0
	oK = m.G1
	BH = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[496])))
	BI = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[504])))
	BJ = m.Env.PyDict_SetItem(m, k, BH, BI)
	a = m.M
	if BJ < oJ {
		ct = oJ
		goto t
	}
	oL = 0
	oM = m.G1
	BK = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[497])))
	BL = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[504])))
	BM = m.Env.PyDict_SetItem(m, k, BK, BL)
	a = m.M
	if BM < oL {
		ct = oL
		goto t
	}
	oN = 0
	oO = m.G1
	BN = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[449])))
	BO = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[454])))
	BP = m.Env.PyDict_SetItem(m, k, BN, BO)
	a = m.M
	if BP < oN {
		ct = oN
		goto t
	}
	oP = 0
	oQ = m.G1
	BQ = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[498])))
	BR = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[460])))
	BS = m.Env.PyDict_SetItem(m, k, BQ, BR)
	a = m.M
	if BS < oP {
		ct = oP
		goto t
	}
	oR = 0
	oS = m.G1
	BT = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[443])))
	BU = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[473])))
	BV = m.Env.PyDict_SetItem(m, k, BT, BU)
	a = m.M
	if BV < oR {
		goto aG
	}
	cV = m.G1
	BW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[505])))
	BX = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[432])))
	BY = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[313])))
	BZ = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[506])))
	aF = Fn5719(m, cV+794352, BW, BX, BY, BZ)
	a = m.M
	if aF == 0 {
		goto aG
	}
	B0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+68)) = u
	oT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < oT {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = oT + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(aF)+76)) = k
	oU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < oU {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = oU + 1
dh:
	oV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < oV {
		goto cc
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = oW
	if oW != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
cc:
	oX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < oX {
		goto cd
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = oY
	if oY != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
cd:
	oZ = 0
	o0 = m.G1
	B1 = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[313])))
	B2 = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[505])))
	B3 = m.Env.PyDict_SetItem(m, B1, B2, aF)
	a = m.M
	if !(oZ <= B3) {
		K = 577
		L = oZ
		N = aF
		goto g
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < o1 {
		goto ce
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = o2
	if o2 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ce:
	cs = m.Env.PyDict_New(m)
	a = m.M
	if cs == 0 {
		goto f
	}
	o3 = 0
	o4 = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[313])))
	B5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[507])))
	B6 = m.Env.PyDict_SetItem(m, B4, B5, cs)
	a = m.M
	if !(o3 <= B6) {
		K = 1
		L = o3
		N = cs
		goto g
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < o5 {
		aO = b
		goto m
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = o6
	if o6 != 0 {
		aO = b
		goto m
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
	aO = b
	goto m
cr:
	Ce = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ce != 0 {
		aO = c
		goto m
	}
	Cf = m.G1
	Cg = m.G3
	Ch = *(*int32)(unsafe.Add(a, uint32(Cg)))
	m.Env.PyErr_SetString(m, Ch, Cf+22201)
	a = m.M
	aO = c
	goto m
cp:
	p7 = 0
	goto cq
}
