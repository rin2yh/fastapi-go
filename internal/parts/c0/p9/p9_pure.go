//go:build !arm64 && !amd64

package p9

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p8"
	"unsafe"
)

func Fn4355(m *base.Module, l0 int32) int32 {
	a := m.M
	var EI, c, EJ, lw, EK, EL, EM, lx, ly, hC, iV, lz, lA, lB, lC, lD int32
	var lE, iW, EN, EO, EP, EQ, iX, lF, iY, lG, ER, lH, iZ, ES, lI, ET int32
	var lJ, lK, lL, lM, lN, lO, lP, i0, ag, eM, lQ, lR, i1, EU, EV, dB int32
	var hD, cz, EW, EX, lS, lT, EY, lU, lV, i2, eN, EZ, E0, i3, hE, i4 int32
	var i5, hF, hG, i6, i7, hH, i8, E1, E2, lW, lX, hI, E3, hJ, lY, lZ int32
	var E4, l1, l2, i9, hK, l3, l4, l5, ja, jb, l6, l7, l8, l9, ma, jc int32
	var eO, E5, E6, E7, mb, dC, E8, mc, E9, md, Fa, me, Fb, mf, Fc, mg int32
	var eP, mh, mi, mj, mk, Fd, Fe, ml, Ff, Fg, jd, Fh, mm, mn, mo, mp int32
	var mq, Fi, Fj, Fk, Fl, Fm, je, Fn, Fo, Fp, Fq, jf, Fr, Fs, mr, Ft int32
	var Fu, Fv, Fw, Fx, Fy, Fz, FA, FB, FC, FD, FE, FF, FG, FH, FI, FJ int32
	var FK, FL, FM, FN, FO, FP, FQ, FR, FS, FT, FU, FV, FW, FX, FY, FZ int32
	var F0, F1, F2, F3, F4, F5, bY, F6, eQ, F7, F8, dD, ms, F9, Ga, Gb int32
	var mt, mu, eR, Gc, Gd, dE, mv, Ge, Gf, Gg, mw, mx, eS, Gh, Gi, dF int32
	var my, Gj, Gk, Gl, mz, mA, mB, Gm, jg, Gn, cA, mC, Go, mD, dG, mE int32
	var Gp, Gq, Gr, cB, mF, mG, mH, mI, jh, Gs, Gt, ji, Gu, aX, mJ, mK int32
	var hL, mL, dH, mM, Gv, Gw, Gx, mN, mO, mP, dI, mQ, Gy, Gz, GA, cC int32
	var mR, mS, mT, mU, mV, GB, jj, GC, cD, mW, GD, mX, dJ, mY, GE, GF int32
	var GG, cE, mZ, m0, m1, m2, eT, GH, GI, GJ, jk, GK, J, eU, m3, m4 int32
	var m5, m6, aY, m7, dK, m8, GL, GM, GN, m9, na, dL, nb, GO, GP, GQ int32
	var nc, nd, dM, ne, GR, GS, GT, nf, ng, dN, nh, GU, GV, GW, ni, nj int32
	var dO, nk, GX, GY, GZ, cF, nl, nm, nn, no, jl, G4, Ha, Hb, cG, np int32
	var Hc, nq, dP, nr, Hd, He, Hf, cH, ns, nt, nu, nv, jm, Hg, Hh, Hi int32
	var cI, nw, Hj, nx, dQ, ny, Hk, Hl, Hm, cJ, nz, nA, nB, nC, jn, Hn int32
	var Ho, Hp, cK, nD, Hq, nE, dR, nF, Hr, Hs, Ht, cL, nG, nH, nI, nJ int32
	var jo, Hu, Hv, nK, Hw, cM, nL, Hx, nM, dS, nN, Hy, Hz, HA, cN, nO int32
	var nP, nQ, nR, HB, HC, aZ, HD, HE, HF, HG, nS, nT, nU, nV, nW, hM int32
	var HH, HI, jp, HJ, Z, hN, nX, nY, nZ, bZ, n0, dT, n1, HK, HL, HM int32
	var n2, n3, dU, n4, HN, HO, HP, n5, n6, dV, n7, HQ, HR, HS, n8, n9 int32
	var dW, oa, HT, HU, HV, cO, ob, oc, od, oe, HW, HX, cP, jq, of, HY int32
	var HZ, dX, dY, cQ, og, oh, oi, oj, U, cR, ok, ol, om, K, cS, on int32
	var oo, jr, cT, aa, js, op, H0, H1, v, dZ, oq, H2, H3, or, os, bn int32
	var ot, ou, H4, H5, H6, H7, H8, H9, ov, Ia, Ib, ow, ox, oy, oz, oA int32
	var Ic, Id, b0, a0, jt, oB, Ie, If, Ig, Ih, V, oC, oD, Ii, Ij, Ik int32
	var oE, oF, Il, Im, In, oG, oH, Io, Ip, Iq, oI, oJ, Ir, Is, It, oK int32
	var oL, Iu, Iv, Iw, oM, oN, Ix, Iy, Iz, oO, oP, IA, IB, IC, oQ, oR int32
	var ID, IE, IF, oS, oT, IG, IH, II, hO, eV, IJ, IK, IL, IM, bo, IN int32
	var IO, ju, oU, oV, oW, oX, oY, oZ, o0, cU, o1, o2, o3, o4, IP, IQ int32
	var IR, o5, IS, IT, o6, o7, eW, o8, o9, pa, IU, IV, cV, bp, pb, IW int32
	var IX, IY, IZ, W, pc, pd, I0, I1, I2, pe, pf, I3, I4, I5, pg, ph int32
	var I6, I7, I8, pi, pj, I9, Ja, Jb, pk, pl, Jc, Jd, Je, pm, pn, Jf int32
	var Jg, Jh, po, pp, Ji, Jj, Jk, pq, pr, Jl, Jm, Jn, ps, pt, Jo, Jp int32
	var Jq, hP, eX, Jr, Js, Jt, Ju, bq, Jv, Jw, jv, pu, pv, pw, px, py int32
	var pz, pA, cW, pB, pC, pD, pE, Jx, Jy, Jz, pF, JA, JB, pG, pH, eY int32
	var pI, pJ, aE, pK, JC, JD, JE, JF, Q, pL, pM, JG, JH, JI, pN, pO int32
	var JJ, JK, JL, pP, pQ, JM, JN, JO, pR, pS, JP, JQ, JR, pT, pU, JS int32
	var JT, JU, pV, pW, JV, JW, JX, pX, pY, JY, JZ, J0, pZ, p0, J1, J2 int32
	var J3, p1, p2, J4, J5, J6, jw, eZ, J7, J8, J9, Ka, aF, p3, Kb, Kc int32
	var jx, p4, p5, p6, p7, p8, p9, qa, Kd, Ke, Kf, qb, Kg, Kh, qc, jy int32
	var qd, qe, b1, qf, qg, Ki, Kj, Kk, jz, e0, Kl, Km, Kn, Ko, br, Kp int32
	var e1, Kq, Kr, Ks, qh, Kt, Ku, qi, qj, qk, ql, qm, aG, qn, qo, Kv int32
	var Kw, Kx, qp, qq, Ky, Kz, KA, qr, qs, KB, KC, KD, qt, qu, KE, KF int32
	var KG, jA, e2, KH, KI, KJ, KK, bs, KL, e3, KM, KN, KO, qv, KP, KQ int32
	var qw, jB, qx, qy, KR, KS, cX, KT, qz, KU, KV, KW, jC, qA, qB, qC int32
	var qD, qE, qF, qG, qH, KX, KY, cY, qI, qJ, KZ, K0, d0, jD, d1, cZ int32
	var qK, qL, qM, qN, X, qO, qP, qQ, w, d2, qR, qS, qT, b2, x, c0 int32
	var jE, qU, K1, K2, i, hQ, qV, K3, K4, qW, qX, bt, qY, qZ, K5, K6 int32
	var K7, K8, K9, La, q0, Lb, Lc, q1, q2, q3, q4, q5, Ld, Le, c1, q6 int32
	var a1, e4, q7, Lf, Lg, Lh, Li, jF, Lj, Lk, Ll, Lm, L, q8, q9, Ln int32
	var Lo, Lp, ra, rb, Lq, Lr, Ls, rc, rd, Lt, Lu, Lv, re, rf, Lw, Lx int32
	var Ly, rg, rh, Lz, LA, LB, ri, rj, LC, LD, LE, rk, rl, LF, LG, LH int32
	var rm, rn, LI, LJ, LK, ro, rp, LL, LM, LN, rq, rr, LO, LP, LQ, rs int32
	var rt, LR, LS, LT, hR, e5, LU, LV, LW, LX, bu, LY, LZ, jG, ru, rv int32
	var rw, rx, ry, rz, rA, c2, rB, rC, rD, rE, L0, L3, L5, rF, L7, Ma int32
	var rG, d3, rH, rI, rJ, Mb, Mc, b3, rK, aH, rL, Md, Me, Mf, Mg, jH int32
	var Mh, Mi, Mj, Mk, N, rM, rN, Ml, Mm, Mn, rO, rP, Mo, Mp, Mq, rQ int32
	var rR, Mr, Ms, Mt, rS, rT, Mu, Mv, Mw, rU, rV, Mx, My, Mz, rW, rX int32
	var MA, MB, MC, rY, rZ, MD, ME, MF, r0, r1, MG, MH, MI, r2, r3, MJ int32
	var MK, ML, r4, r5, MM, MN, MO, r6, r7, MP, MQ, MR, hS, e6, MS, MT int32
	var MU, MV, bv, MW, MX, jI, r8, r9, sa, sb, sc, sd, se, c3, sf, sg int32
	var sh, si, MY, MZ, M0, sj, M1, M2, sk, d4, sl, sm, aI, sn, M3, M4 int32
	var M5, M6, jJ, M7, M8, M9, Na, O, so, sp, Nb, Nc, Nd, sq, sr, Ne int32
	var Nf, Ng, ss, st, Nh, Ni, Nj, su, sv, Nk, Nl, Nm, sw, sx, Nn, No int32
	var Np, sy, sz, Nq, Nr, Ns, sA, sB, Nt, Nu, Nv, sC, sD, Nw, Nx, Ny int32
	var sE, sF, Nz, NA, NB, sG, sH, NC, ND, NE, sI, sJ, NF, NG, NH, hT int32
	var e7, NI, NJ, NK, NL, aJ, NM, NN, jK, sK, sL, sM, sN, sO, sP, sQ int32
	var NO, NP, NQ, sR, NR, NS, sS, hU, sT, sU, b4, sV, sW, NT, NU, NV int32
	var jL, e8, NW, NX, NY, NZ, bw, N0, e9, N1, N2, N3, sX, N4, N5, sY int32
	var hV, sZ, s0, aK, s1, s2, N6, N7, N8, s3, s4, N9, Oa, Ob, s5, s6 int32
	var Oc, Od, Oe, s7, s8, Of, Og, Oh, jM, fa, Oi, Oj, Ok, Ol, bx, Om int32
	var fb, On, Oo, Op, s9, Oq, Or, ta, hW, tb, tc, Os, Ot, c4, td, Ou int32
	var te, Ov, Ow, Ox, hX, tf, tg, th, ti, tj, tk, tl, tm, Oy, Oz, c5 int32
	var tn, to, OA, OB, d5, d6, d7, fc, tp, tq, tr, ts, ab, jN, tt, tu int32
	var tv, e, tw, tx, ty, f, hY, jO, tz, OC, OD, b, jP, tA, tB, tC int32
	var tD, tE, tF, OE, OF, tG, tH, jQ, d, hZ, b5, tI, tJ, OG, OH, OI int32
	var OJ, OK, OL, tK, OM, ON, tL, tM, tN, tO, OO, OP, OQ, tP, OR, OS int32
	var OT, OU, tQ, h0, fd, OV, OW, c6, tR, tS, tT, tU, tV, tW, tX, tY int32
	var by, tZ, OX, OY, OZ, O0, R, t0, t1, O1, O2, O3, t2, t3, O4, O5 int32
	var O6, t4, t5, O7, O8, O9, t6, t7, Pa, Pb, Pc, t8, t9, Pd, Pe, Pf int32
	var ua, ub, Pg, Ph, Pi, uc, ud, Pj, Pk, Pl, ue, uf, Pm, Pn, Po, ug int32
	var uh, Pp, Pq, Pr, ui, uj, Ps, Pt, Pu, h1, fe, Pv, Pw, Px, Py, bz int32
	var Pz, PA, jR, uk, ul, um, un, uo, up, uq, c7, ur, us, ut, uu, PB int32
	var PC, PD, uv, PE, PF, uw, jS, ux, uy, jT, c8, PG, PH, bA, aL, uz int32
	var PI, PJ, PK, PL, P, uA, uB, PM, PN, PO, uC, uD, PP, PQ, PR, uE int32
	var uF, PS, PT, PU, uG, uH, PV, PW, PX, uI, uJ, PY, PZ, P0, uK, uL int32
	var P1, P2, P3, uM, uN, P4, P5, P6, uO, uP, P7, P8, P9, uQ, uR, Qa int32
	var Qb, Qc, uS, uT, Qd, Qe, Qf, h2, ff, Qg, Qh, Qi, Qj, bB, Qk, Ql int32
	var jU, uU, uV, uW, uX, uY, uZ, u0, c9, u1, u2, u3, u4, Qm, Qn, Qo int32
	var u5, Qp, Qq, u6, jV, u7, u8, jW, bC, u9, Qr, Qs, Qt, Qu, S, va int32
	var vb, Qv, Qw, Qx, vc, vd, Qy, Qz, QA, ve, vf, QB, QC, QD, vg, vh int32
	var QE, QF, QG, vi, vj, QH, QI, QJ, vk, vl, QK, QL, QM, vm, vn, QN int32
	var QO, QP, vo, vp, QQ, QR, QS, vq, vr, QT, QU, QV, vs, vt, QW, QX int32
	var QY, h3, fg, QZ, Q0, Q1, Q2, al, Q3, Q4, Q5, jX, vu, vv, vw, vx int32
	var vy, vz, vA, Q6, Q7, Q8, vB, Q9, Ra, vC, jY, vD, vE, jZ, b6, vF int32
	var vG, Rb, Rc, Rd, j0, fh, Re, Rf, Rg, Rh, a2, Ri, Rj, fi, Rk, Rl int32
	var Rm, vH, Rn, Ro, vI, vJ, vK, j1, b7, vL, vM, Rp, Rq, Rr, j2, fj int32
	var Rs, Rt, Ru, Rv, bD, Rw, fk, Rx, Ry, Rz, vN, RA, RB, vO, j3, vP int32
	var vQ, j4, b8, vR, vS, RC, RD, RE, j5, fl, RF, RG, RH, RI, bE, RJ int32
	var fm, RK, RL, RM, vT, RN, RO, vU, vV, vW, h4, b9, vX, vY, RP, RQ int32
	var RR, h5, fn, RS, RT, RU, RV, da, RW, fo, vZ, RX, RY, db, v0, v1 int32
	var RZ, R0, R1, v2, R2, R3, v3, v4, v5, j6, bF, v6, v7, R4, R5, R6 int32
	var v8, v9, R7, R8, R9, j7, fp, Sa, Sb, Sc, Sd, aM, Se, Sf, Sg, j8 int32
	var wa, fq, Sh, Si, Sj, wb, Sk, Sl, wc, fr, wd, we, d8, ai, wf, wg int32
	var Sm, Sn, So, wh, wi, Sp, Sq, Sr, wj, wk, Ss, St, Su, j9, fs, Sv int32
	var Sw, Sx, Sy, aN, Sz, SA, SB, ka, wl, ft, SC, SD, SE, wm, SF, SG int32
	var wn, wo, wp, kb, ca, wq, wr, SH, SI, SJ, kc, fu, SK, SL, SM, SN int32
	var a3, SO, SP, fv, SQ, SR, SS, ws, ST, SU, wt, fw, wu, wv, h6, bG int32
	var ww, wx, SV, SW, SX, kd, fx, SY, SZ, S0, S1, a4, S2, S3, fy, S4 int32
	var S5, S6, wy, S7, S8, wz, wA, wB, ke, a5, wC, wD, S9, Ta, Tb, wE int32
	var wF, Tc, Td, Te, wG, wH, Tf, Tg, Th, kf, fz, Ti, Tj, Tk, Tl, a6 int32
	var Tm, Tn, fA, To, Tp, Tq, wI, Tr, Ts, wJ, fB, wK, wL, d9, aj, wM int32
	var wN, Tt, Tu, Tv, wO, wP, Tw, Tx, Ty, wQ, wR, Tz, TA, TB, kg, fC int32
	var TC, TD, TE, TF, a7, TG, TH, fD, TI, TJ, TK, wS, TL, TM, wT, wU int32
	var wV, fE, am, wW, wX, TN, TO, TP, wY, wZ, TQ, TR, TS, w0, w1, TT int32
	var TU, TV, kh, fF, TW, TX, TY, TZ, ac, T1, T2, h7, T3, T4, w2, T5 int32
	var T6, cb, T7, w3, T8, w4, T9, Ua, ki, w5, w6, w7, Ub, Uc, fG, Ud int32
	var Ue, Uf, w8, Ug, Uh, w9, xa, xb, h8, bH, xc, xd, Ui, Uj, Uk, kj int32
	var fH, Ul, Um, Un, Uo, a8, Up, Uq, fI, Ur, Us, Ut, xe, Uu, Uv, xf int32
	var xg, xh, kk, bI, xi, xj, Uw, Ux, Uy, xk, xl, Uz, UA, UB, kl, fJ int32
	var UC, UD, UE, UF, aO, UG, UH, UI, km, xm, fK, UJ, UK, UL, xn, UM int32
	var UN, xo, fL, xp, xq, kn, h9, UO, UP, ea, a9, ko, xr, xs, UQ, UR int32
	var US, xt, xu, UT, UU, UV, xv, xw, UW, UX, UY, kp, fM, UZ, U0, U1 int32
	var U2, dc, U3, fN, dd, xx, xy, xz, xA, U4, U5, U6, xB, U7, U8, xC int32
	var fO, xD, xE, kq, ia, U9, Va, eb, ba, xF, xG, Vb, Vc, Vd, xH, xI int32
	var Ve, Vf, Vg, xJ, xK, Vh, Vi, Vj, kr, fP, Vk, Vl, Vm, Vn, de, Vo int32
	var fQ, df, xL, xM, xN, xO, Vp, Vq, Vr, xP, Vs, Vt, xQ, fR, xR, xS int32
	var fS, aP, xT, Vu, Vv, Vw, xU, Vx, Vy, Vz, fT, VA, xV, VB, VC, VD int32
	var bb, VE, VF, fU, VG, VH, VI, xW, VJ, VK, xX, xY, xZ, ks, ec, VL int32
	var VM, cc, aQ, x0, x1, x2, VN, VO, VP, x3, x4, VQ, VR, VS, x5, x6 int32
	var VT, VU, VV, x7, fV, VW, VX, VY, VZ, dg, kt, V0, fW, dh, x8, x9 int32
	var ya, yb, V1, V2, V3, yc, V4, V5, yd, ye, yf, ku, fX, V6, V7, di int32
	var bc, yg, V8, V9, Wa, yh, Wb, Wc, Wd, yi, We, Wf, Wg, fY, Wh, yj int32
	var Wi, Wj, Wk, dj, Wl, fZ, dk, yk, yl, ym, yn, Wm, Wn, Wo, yo, Wp int32
	var Wq, yp, yq, yr, ib, bd, ys, yt, Wr, Ws, Wt, yu, yv, Wu, Wv, Ww int32
	var f0, Wx, Wy, Wz, WA, be, WB, WC, f1, WD, WE, WF, yw, WG, WH, yx int32
	var yy, yz, WI, WJ, cd, WK, yA, yB, yC, yD, WL, WM, WN, yE, yF, yG int32
	var yH, yI, yJ, yK, yL, WO, WP, dl, yM, yN, WQ, WR, ed, yO, ee, yP int32
	var yQ, yR, yS, yT, Y, yU, yV, yW, T, yX, yY, yZ, ad, f2, kv, y0 int32
	var WS, WT, y, y1, WU, WV, y2, y3, ef, ak, y4, WW, WX, WY, WZ, kw int32
	var W0, W1, W2, W3, ah, y5, W4, W5, W6, y6, W7, W8, W9, y7, Xa, Xb int32
	var Xc, y8, Xd, Xe, Xf, y9, Xg, Xh, Xi, za, Xj, Xk, Xl, f3, kx, Xm int32
	var Xn, Xo, Xp, aR, Xq, Xr, ky, zb, zc, zd, ze, zf, zg, zh, Xs, Xt int32
	var Xu, zi, Xv, Xw, zj, zk, zl, zm, kz, ce, zn, zo, Xx, Xy, Xz, kA int32
	var f4, XA, XB, XC, XD, bJ, XE, f5, XF, XG, XH, zp, XI, XJ, zq, zr int32
	var zs, zt, dm, ae, zu, zv, XK, XL, XM, zw, zx, XN, XO, XP, zy, zz int32
	var XQ, XR, XS, zA, zB, XT, XU, XV, kB, f6, XW, XX, XY, XZ, bK, X0 int32
	var f7, X1, X2, X3, zC, X4, X5, zD, zE, zF, zG, kC, cf, zH, zI, X6 int32
	var X7, X8, kD, f8, X9, Ya, Yb, Yc, bL, Yd, f9, Ye, Yf, Yg, zJ, Yh int32
	var Yi, zK, zL, zM, zN, Yj, Yk, dn, Yl, zO, zP, Ym, Yn, Yo, zQ, zR int32
	var zS, zT, zU, zV, zW, zX, Yp, Yq, do, an, zY, zZ, Yr, Ys, Yt, z0 int32
	var z1, Yu, Yv, Yw, z2, z3, Yx, Yy, Yz, z4, z5, YA, YB, YC, z6, z7 int32
	var YD, YE, YF, kE, ga, YG, YH, YI, YJ, cg, YK, YL, kF, z8, gb, eg int32
	var z9, Aa, Ab, Ac, Ad, Ae, YM, YN, YO, Af, Ag, YP, YQ, dp, ao, Ah int32
	var Ai, YR, YS, YT, Aj, Ak, YU, YV, YW, Al, Am, YX, YY, YZ, An, Ao int32
	var Y0, Y1, Y2, Ap, Aq, Y3, Y4, Y5, kG, gc, Y6, Y7, Y8, Y9, ch, Za int32
	var Zb, kH, Ar, gd, eh, As, At, Au, Av, Aw, Ax, Zc, Zd, Ze, Ay, Az int32
	var ap, AA, AB, Zf, Zg, Zh, AC, AD, Zi, Zj, Zk, AE, AF, Zl, Zm, Zn int32
	var AG, AH, Zo, Zp, Zq, AI, AJ, Zr, Zs, Zt, kI, ge, Zu, Zv, Zw, Zx int32
	var bM, Zy, Zz, kJ, AK, gf, AL, ZA, ZB, ZC, AM, AN, ZD, ZE, dq, AO int32
	var aS, AP, AQ, kK, AR, AS, AT, AU, AV, kL, AW, AX, ZF, ZG, ZH, AY int32
	var AZ, ZI, ZJ, ZK, A0, A1, ZL, ZM, ZN, A2, A3, ZO, ZP, ZQ, kM, gg int32
	var ZR, ZS, ZT, ZU, ci, ZV, ZW, kN, A4, gh, ei, A5, A6, A7, A8, A9 int32
	var ZX, ZY, ZZ, Ba, Bb, Z0, Z1, aT, af, Bc, Bd, Be, gi, Bf, Z2, Z3 int32
	var Z4, Bg, Bh, Z5, Z6, Z7, Bi, Bj, Z8, Z9, aaa, Bk, Bl, aab, aac, aad int32
	var kO, gj, aae, aaf, aag, aah, cj, aai, aaj, kP, Bm, gk, ej, Bn, Bo, Bp int32
	var Bq, Br, aak, aal, aam, Bs, Bt, aU, Bu, aan, aao, aap, Bv, aaq, aar, aas int32
	var Bw, aat, aau, aav, Bx, aaw, aax, aay, gl, aaz, By, aaA, aaB, aaC, bN, aaD int32
	var aaE, kQ, Bz, gm, BA, BB, aaF, aaG, aaH, BC, BD, ck, BE, BF, aaI, aaJ int32
	var aaK, kR, gn, aaL, aaM, aaN, aaO, cl, aaP, gp, BG, aaQ, aaR, aaS, BH, BI int32
	var cm, BJ, aaT, aaU, aaV, gq, aaW, BK, aaX, aaY, aaZ, cn, aa0, gr, BL, BM int32
	var aa1, aa2, aa3, BN, BO, ek, BP, BQ, aa4, aa5, aa6, BR, BS, BT, el, em int32
	var en, kS, gs, ic, eo, kT, ep, BU, eq, id, BV, BW, kU, bf, bg, bh int32
	var ie, BX, BY, BZ, B0, B1, B2, B3, B4, B5, B6, er, es, et, eu, kV int32
	var B7, ig, kW, kX, ih, ii, B8, ij, B9, Ca, ik, Cb, Cc, Cd, Ce, Cf int32
	var kY, Cg, Ch, Ci, il, im, Cj, aq, ar, as, Ck, Cl, Cm, Cn, kZ, k0 int32
	var k1, Co, in, Cp, Cq, Cr, at, au, av, aw, ax, ay, gt, gu, gv, gw int32
	var gx, gy, gz, Cs, Ct, Cu, aV, Cv, Cw, k2, dr, Cx, Cy, Cz, CA, CB int32
	var CC, io, z, aW, CD, CE, CF, CG, gA, gB, gC, gD, CH, CI, CJ, CK int32
	var CL, CM, k3, k4, CN, CO, CP, CQ, CR, CS, CT, CU, CV, ip, CW, CX int32
	var gE, CY, gF, gG, gH, gI, gJ, gK, CZ, C0, C1, C2, C3, C4, C5, C6 int32
	var az, C7, C8, C9, Da, Db, Dc, Dd, De, Df, Dg, Dh, Di, Dj, Dk, Dl int32
	var Dm, Dn, Do, k5, co, cp, cq, cr, cs, ct, cu, Dp, aA, k6, Dq, aB int32
	var Dr, k7, k8, Ds, Dt, Du, Dv, Dw, ev, ew, Dx, Dy, Dz, k9, gL, DA int32
	var DB, iq, ir, is, it, iu, iv, la, bO, bi, DC, DD, DE, DF, DG, DH int32
	var bj, lb, DI, DJ, DK, DL, ex, ey, DM, lc, ld, le, lf, ez, eA, eB int32
	var eC, eD, bP, bQ, bR, bS, bT, bU, bV, bW, bX, DN, iw, ix, iy, DO int32
	var DP, DQ, DR, DS, DT, DU, DV, DW, DX, DY, DZ, D0, cv, cw, cx, cy int32
	var D1, lg, lh, li, D2, aC, aD, D3, D4, D5, D6, D7, D8, gM, lj, lk int32
	var ll, gN, gO, gP, iz, iA, iB, iC, D9, Ea, Eb, Ec, Ed, lm, ln, lo int32
	var lp, lq, lr, ds, dt, du, dv, dw, dx, dy, Ee, A, B, C, D, E int32
	var F, G, H, I, Ef, k, j, l, n, o, p, q, r, s, t, u int32
	var Eg, Eh, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, Ei, Ej, gQ, gR int32
	var gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7 int32
	var Ek, El, g8, g9, ha, hb, hc, hd, he, hf, eE, eF, eG, eH, eI, eJ int32
	var eK, eL, Em, En, hg, hh, hi, hj, hk, hl, dz, Eo, Ep, hm, hn, ho int32
	var hp, hq, hr, Eq, Er, hs, ht, hu, hv, hw, iN, iO, iP, iQ, iR, Es int32
	var Et, hx, hy, dA, hz, Eu, Ev, bk, bl, bm, Ew, Ex, hA, hB, iS, iT int32
	var Ey, Ez, EA, aa7, aa8, aa9, ls, lt, EB, EC, g, h, aba, ED, abb, abc int32
	var lu, EE, iU, abd, EF, EG, abe, abf, abg, abh, abi, abj, EH, lv int32
	var abk, abl int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ER, IN, Jv, Kb, Kp, KL, KT, LY, MW, NM, N0, Om, Ou, Pz, Qk, Q3
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Q4, Ri, Rj, Rw, RJ, RW, Se, Sf, Sz, SA, SO, SP, S2, S3, Tm, Tn
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = TG, TH, T1, T2, Up, Uq, UG, UH, U3, Vo, VE, VF, V0, Wl, WB, WC
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = WK, Xq, XE, X0, Yd, Yl, YK, Za, Zy, ZV, aai, aaD, aaP, aa0
	EI = m.G0
	c = EI - 256
	m.G0 = c
	EJ = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(EJ)+uint32(_consts[0])))
	if lw == 0 {
		goto eI
	}
	if lw != l0 {
		goto eJ
	}
	lv = 0
a5:
	m.G0 = c + 256
	return lv
eI:
	lx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < lx {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = lx + 1
eK:
	ly = m.G1
	*(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[0]))) = l0
	hC = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[1]))) = hC
	iV = 0
	if hC != 0 {
		goto eL
	}
	g = iV
	h = 1
a:
	aba = m.G1
	ED = *(*int32)(unsafe.Add(a, uint32(aba)+uint32(_consts[0])))
	if ED == 0 {
		goto eM
	}
	abb = m.G1
	abc = *(*int32)(unsafe.Add(a, uint32(abb)+uint32(_consts[1])))
	if g^1|base.B2i32(abc == 0) != 0 {
		iU = ED
		goto eN
	}
	lu = m.G1
	Fn4407(m, lu+79905, h, lu+2647)
	a = m.M
	EE = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[0])))
	if EE == 0 {
		goto r
	}
	iU = EE
eN:
	abd = m.G1
	*(*int32)(unsafe.Add(a, uint32(abd)+uint32(_consts[0]))) = 0
	EF = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < EF {
		goto r
	}
	EG = EF + -1
	*(*int32)(unsafe.Add(a, uint32(iU))) = EG
	if EG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, iU)
	a = m.M
r:
	abi = m.G1
	abj = *(*int32)(unsafe.Add(a, uint32(abi)+uint32(_consts[0])))
	if abj != 0 {
		goto eO
	}
	EH = -1
eP:
	lv = EH
	goto a5
eJ:
	EK = m.G1
	EL = m.G6
	EM = *(*int32)(unsafe.Add(a, uint32(EL)))
	m.Env.PyErr_SetString(m, EM, EK+122385)
	a = m.M
	lv = -1
	goto a5
eL:
	lz = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < lz {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(hC))) = lz + 1
eQ:
	lA = m.G1
	lB = m.Env.PyImport_AddModuleRef(m, lA+24715)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[2]))) = lB
	if lB == 0 {
		g = iV
		h = 1
		goto a
	}
	lC = m.G1
	lD = m.Env.PyImport_AddModuleRef(m, lC+78811)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[3]))) = lD
	if lD == 0 {
		g = iV
		h = 1
		goto a
	}
	lE = 0
	iW = m.G1
	EN = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[0])))
	EO = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[2])))
	EP = m.Env.PyObject_SetAttrString(m, EN, iW+104650, EO)
	a = m.M
	if !(lE <= EP) {
		g = lE
		h = 1
		goto a
	}
	EQ = m.G7
	iX = *(*int32)(unsafe.Add(a, uint32(EQ)))
	if iX&-65536 == 51314688 {
		goto eR
	}
	lF = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(iX) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(iX)>>(uint(lF)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	iY = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = iY + 79910
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = iY + 61061
	lG = c + 48
	ER = m.Env.PyOS_snprintf(m, lG, int32(200), iY+91543, c+lF)
	a = m.M
	lH = 1
	iZ = 0
	ES = m.Env.PyErr_WarnEx(m, iZ, lG, lH)
	a = m.M
	if ES < iZ {
		g = iZ
		h = lH
		goto a
	}
eR:
	lI = 0
	ET = m.G1
	lJ = m.Env.PyTuple_New(m, lI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ET)+uint32(_consts[4]))) = lJ
	if lJ == 0 {
		g = lI
		h = 1
		goto a
	}
	lK = 0
	lL = m.G1
	lM = m.Env.PyBytes_FromStringAndSize(m, lL+123923, lK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[5]))) = lM
	if lM == 0 {
		g = lK
		h = 1
		goto a
	}
	lN = 0
	lO = m.G1
	lP = m.Env.PyUnicode_FromStringAndSize(m, lO+123923, lN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[6]))) = lP
	if lP == 0 {
		g = lN
		h = 1
		goto a
	}
	i0 = 0
	ag = m.Env.PyBytes_FromStringAndSize(m, i0, int32(7649))
	a = m.M
	if ag == i0 {
		g = i0
		h = 1
		goto a
	}
	eM = ag + 16
	lQ = 0
	lR = lQ
	i1 = lQ
eS:
	EU = m.G1
	EV = int32(*(*uint8)(unsafe.Add(a, uint32(EU+341840+i1))))
	dB = lR
	hD = EV | 65280
	cz = i1 + 1
eT:
	if hD&1 == 0 {
		goto eU
	}
	EW = m.G1
	EX = int32(*(*uint8)(unsafe.Add(a, uint32(EW+341840+cz))))
	*(*uint8)(unsafe.Add(a, uint32(eM+dB))) = uint8(EX)
	lS = 1
	hF = dB + lS
	hG = cz + lS
eV:
	if 7649 <= uint32(hF) {
		goto eW
	}
	if hD&512 == 0 {
		lR = hF
		i1 = hG
		goto eS
	}
	dB = hF
	hD = int32(uint32(hD) >> 1)
	cz = hG
	goto eT
eW:
	if hG != 3136 {
		goto eX
	}
	i6 = 0
	i7 = i6
	hH = i6
	i8 = i6
eY:
	E1 = m.G1
	E2 = int32(*(*uint16)(unsafe.Add(a, uint32(E1+340848+hH))))
	lW = E2 & 2047
	lX = 0
	hI = m.Env.PyUnicode_DecodeUTF8(m, eM+i7, lW, lX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hI
	if hI == lX {
		hJ = hI
		goto a6
	}
	if uint32(i8) < 41 {
		hJ = hI
		goto a6
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	E3 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hJ = E3
a6:
	if hJ != 0 {
		goto eZ
	}
	lY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < lY {
		goto a7
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = lZ
	if lZ != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a7:
	g = 0
	h = 1
	goto a
eU:
	lT = cz + 2
	EY = m.G1
	lU = EY + 341840 + cz
	lV = int32(*(*int8)(unsafe.Add(a, uint32(lU))))
	i2 = lV & 255
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(lU+1))))
	if lV <= -1 {
		goto e0
	}
	i3 = lT
	hE = eN
	i4 = i2
a8:
	i5 = hE + 3
	if i5 == 0 {
		goto e1
	}
	base.MemoryCopy(m, eM+dB, eM+(dB-(i4+hE))+-3, i5)
e1:
	hF = i5 + dB
	hG = i3
	goto eV
e0:
	if !(base.I32_extend8_s(eN) < 0) {
		i3 = lT
		hE = eN & 31
		i4 = eN<<2&384 + i2
		goto a8
	}
	EZ = m.G1
	E0 = int32(*(*uint8)(unsafe.Add(a, uint32(EZ+341840+cz+2))))
	i3 = cz + 3
	hE = E0
	i4 = eN<<7&16256 + i2
	goto a8
eX:
	aa7 = m.G1
	aa8 = m.G6
	aa9 = *(*int32)(unsafe.Add(a, uint32(aa8)))
	m.Env.PyErr_SetString(m, aa9, aa7+89834)
	a = m.M
	ls = 0
	lt = 1
	EB = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < EB {
		g = ls
		h = lt
		goto a
	}
	EC = EB + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = EC
	if EC != 0 {
		g = ls
		h = lt
		goto a
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	g = ls
	h = lt
	goto a
e2:
	i9 = l1
	hK = -156
e3:
	l3 = m.G1
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+341680+hK+156))))
	l5 = m.Env.PyBytes_FromStringAndSize(m, eM+i9, l4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3+932916+hK+1584))) = l5
	if l5 != 0 {
		goto e4
	}
	ja = 0
	jb = 1
	l6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < l6 {
		g = ja
		h = jb
		goto a
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = l7
	if l7 != 0 {
		g = ja
		h = jb
		goto a
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	g = ja
	h = jb
	goto a
eZ:
	E4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(E4+932916+hH+604))) = hJ
	l1 = i7 + lW
	l2 = i8 + 1
	if l2 != 206 {
		i7 = l1
		hH = hH + 4
		i8 = l2
		goto eY
	}
	goto e2
e5:
	l9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < l9 {
		goto a9
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ma
	if ma != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a9:
	jc = 604
e6:
	eO = 1
	E5 = m.G1
	E6 = *(*int32)(unsafe.Add(a, uint32(E5+932916+jc)))
	E7 = m.Env.PyObject_Hash(m, E6)
	a = m.M
	if E7 == -1 {
		goto e7
	}
	mb = jc + 4
	if mb != 1584 {
		jc = mb
		goto e6
	}
	dC = 0
	E8 = m.G1
	mc = m.Env.PyLong_FromLong(m, dC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E8)+uint32(_consts[7]))) = mc
	if mc == dC {
		g = dC
		h = eO
		goto a
	}
	E9 = m.G1
	md = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E9)+uint32(_consts[8]))) = md
	if md == 0 {
		g = dC
		h = eO
		goto a
	}
	Fa = m.G1
	me = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Fa)+uint32(_consts[9]))) = me
	if me == 0 {
		g = dC
		h = eO
		goto a
	}
	Fb = m.G1
	mf = m.Env.PyLong_FromLong(m, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Fb)+uint32(_consts[10]))) = mf
	if mf == 0 {
		g = dC
		h = eO
		goto a
	}
	Fc = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = Fc
	mg = 1
	eP = m.Env.PyTuple_Pack(m, mg, c)
	a = m.M
	if eP == 0 {
		goto e8
	}
	mh = m.G1
	mi = Fn4356(m, 0, mh+722176, eP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[11]))) = mi
	mj = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < mj {
		ml = mi
		goto e9
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = mk
	if mk != 0 {
		goto fa
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
fa:
	Fd = m.G1
	Fe = *(*int32)(unsafe.Add(a, uint32(Fd)+uint32(_consts[11])))
	ml = Fe
e9:
	if ml != 0 {
		goto ba
	}
e8:
	Ff = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ff == 0 {
		goto ba
	}
	g = 1
	h = mg
	goto a
e4:
	l8 = hK + 4
	if l8 != 0 {
		i9 = i9 + l4
		hK = l8
		goto e3
	}
	goto e5
b:
	EA = 1
	g = EA
	h = EA
	goto a
bb:
	Ey = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < Ey {
		g = bY
		h = iS
		goto a
	}
	Ez = Ey + -1
	*(*int32)(unsafe.Add(a, uint32(iT))) = Ez
	if Ez != 0 {
		g = bY
		h = iS
		goto a
	}
	m.Env.X_Py_Dealloc(m, iT)
	a = m.M
	g = bY
	h = iS
	goto a
P:
	if hB == 0 {
		g = bY
		h = hA
		goto a
	}
	iS = hA
	iT = hB
	goto bb
s:
	Ew = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < Ew {
		hA = bk
		hB = bl
		goto P
	}
	Ex = Ew + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = Ex
	if Ex != 0 {
		hA = bk
		hB = bl
		goto P
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	hA = bk
	hB = bl
	goto P
Q:
	if dA == 0 {
		goto ai
	}
	Eu = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < Eu {
		goto ai
	}
	Ev = Eu + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = Ev
	if Ev != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
ai:
	if hz == 0 {
		hA = hx
		hB = hy
		goto P
	}
	bk = hx
	bl = hy
	bm = hz
	goto s
bc:
	Es = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < Es {
		hx = iN
		hy = iO
		dA = iP
		hz = iQ
		goto Q
	}
	Et = Es + -1
	*(*int32)(unsafe.Add(a, uint32(iR))) = Et
	if Et != 0 {
		hx = iN
		hy = iO
		dA = iP
		hz = iQ
		goto Q
	}
	m.Env.X_Py_Dealloc(m, iR)
	a = m.M
	hx = iN
	hy = iO
	dA = iP
	hz = iQ
	goto Q
R:
	if hw == 0 {
		hx = hs
		hy = ht
		dA = hu
		hz = hv
		goto Q
	}
	iN = hs
	iO = ht
	iP = hu
	iQ = hv
	iR = hw
	goto bc
aj:
	Eq = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < Eq {
		hs = hm
		ht = hn
		hu = ho
		hv = hp
		hw = hq
		goto R
	}
	Er = Eq + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = Er
	if Er != 0 {
		hs = hm
		ht = hn
		hu = ho
		hv = hp
		hw = hq
		goto R
	}
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
	hs = hm
	ht = hn
	hu = ho
	hv = hp
	hw = hq
	goto R
S:
	if dz == 0 {
		goto ak
	}
	Eo = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < Eo {
		goto ak
	}
	Ep = Eo + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = Ep
	if Ep != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
ak:
	if hl == 0 {
		hs = hg
		ht = hh
		hu = hi
		hv = hj
		hw = hk
		goto R
	}
	hm = hg
	hn = hh
	ho = hi
	hp = hj
	hq = hk
	hr = hl
	goto aj
T:
	Em = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < Em {
		hg = eE
		hh = eF
		hi = eG
		hj = eH
		hk = eI
		hl = eJ
		dz = eK
		goto S
	}
	En = Em + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = En
	if En != 0 {
		hg = eE
		hh = eF
		hi = eG
		hj = eH
		hk = eI
		hl = eJ
		dz = eK
		goto S
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
	hg = eE
	hh = eF
	hi = eG
	hj = eH
	hk = eI
	hl = eJ
	dz = eK
	goto S
U:
	if hf == 0 {
		hg = g8
		hh = g9
		hi = ha
		hj = hb
		hk = hc
		hl = hd
		dz = he
		goto S
	}
	eE = g8
	eF = g9
	eG = ha
	eH = hb
	eI = hc
	eJ = hd
	eK = he
	eL = hf
	goto T
al:
	Ek = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < Ek {
		g8 = gZ
		g9 = g1
		ha = g2
		hb = g3
		hc = g4
		hd = g5
		he = g6
		hf = g7
		goto U
	}
	El = Ek + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = El
	if El != 0 {
		g8 = gZ
		g9 = g1
		ha = g2
		hb = g3
		hc = g4
		hd = g5
		he = g6
		hf = g7
		goto U
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
	g8 = gZ
	g9 = g1
	ha = g2
	hb = g3
	hc = g4
	hd = g5
	he = g6
	hf = g7
	goto U
V:
	if gR == 0 {
		g8 = gQ
		g9 = gS
		ha = gT
		hb = gU
		hc = gV
		hd = gW
		he = gX
		hf = gY
		goto U
	}
	gZ = gQ
	g0 = gR
	g1 = gS
	g2 = gT
	g3 = gU
	g4 = gV
	g5 = gW
	g6 = gX
	g7 = gY
	goto al
bd:
	Ei = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < Ei {
		gQ = iD
		gR = iE
		gS = iF
		gT = iG
		gU = iH
		gV = iJ
		gW = iK
		gX = iL
		gY = iM
		goto V
	}
	Ej = Ei + -1
	*(*int32)(unsafe.Add(a, uint32(iI))) = Ej
	if Ej != 0 {
		gQ = iD
		gR = iE
		gS = iF
		gT = iG
		gU = iH
		gV = iJ
		gW = iK
		gX = iL
		gY = iM
		goto V
	}
	m.Env.X_Py_Dealloc(m, iI)
	a = m.M
	gQ = iD
	gR = iE
	gS = iF
	gT = iG
	gU = iH
	gV = iJ
	gW = iK
	gX = iL
	gY = iM
	goto V
c:
	Eg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Eg {
		goto be
	}
	Eh = Eg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Eh
	if Eh != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
be:
	if q == 0 {
		gQ = k
		gR = l
		gS = n
		gT = o
		gU = p
		gV = r
		gW = s
		gX = t
		gY = u
		goto V
	}
	iD = k
	iE = l
	iF = n
	iG = o
	iH = p
	iI = q
	iJ = r
	iK = s
	iL = t
	iM = u
	goto bd
d:
	Ef = 0
	k = A
	j = B
	l = Ef
	n = C
	o = D
	p = E
	q = Ef
	r = F
	s = G
	t = H
	u = I
	goto c
w:
	Ee = 0
	A = ds
	B = dt
	C = du
	D = dv
	E = dw
	F = dx
	G = dy
	H = Ee
	I = Ee
	goto d
am:
	ds = lm
	dt = ln
	du = lo
	dv = lp
	dw = lq
	dx = lr
	dy = 0
	goto w
bf:
	lm = D9
	ln = Ea
	lo = Eb
	lp = Ec
	lq = Ed
	lr = 0
	goto am
W:
	D9 = iz
	Ea = iA
	Eb = iB
	Ec = 0
	Ed = iC
	goto bf
G:
	iz = gN
	iA = gO
	iB = gP
	iC = 0
	goto W
an:
	iz = lj
	iA = lk
	iB = 0
	iC = ll
	goto W
bg:
	gM = 0
	k = D3
	j = D4
	l = gM
	n = D5
	o = D6
	p = D7
	q = D8
	r = gM
	s = gM
	t = gM
	u = gM
	goto c
f:
	gN = aC
	gO = aD
	gP = 0
	goto G
ao:
	D2 = 0
	D9 = lg
	Ea = lh
	Eb = D2
	Ec = li
	Ed = D2
	goto bf
t:
	D1 = 0
	D3 = cv
	D4 = cw
	D5 = D1
	D6 = cx
	D7 = D1
	D8 = cy
	goto bg
bh:
	nV = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < nV {
		goto bi
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = nW
	if nW != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bi:
	if nU == 0 {
		goto X
	}
	hM = m.G1
	HH = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = HH
	abl = *(*int64)(unsafe.Add(a, uint32(hM)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = abl
	HI = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = HI
	jp = 0
	HJ = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[15])))
	Z = Fn4395(m, HJ, c+48, 4, jp, jp)
	a = m.M
	if Z != 0 {
		goto fb
	}
	g = 1
	h = 23
	goto a
e7:
	g = 0
	h = eO
	goto a
ba:
	Fg = m.Env.PyErr_Occurred(m)
	a = m.M
	if Fg != 0 {
		goto b
	}
	jd = m.G1
	Fh = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[11])))
	mm = 0
	mn = Fn4356(m, Fh, jd+722264, mm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[16]))) = mn
	if mn == mm {
		goto fc
	}
	mo = m.G1
	mp = 0
	mq = Fn4356(m, mp, mo+722284, mp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[17]))) = mq
	if mq != 0 {
		goto fd
	}
fc:
	Fi = m.Env.PyErr_Occurred(m)
	a = m.M
	if Fi != 0 {
		goto b
	}
fd:
	Fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if Fj != 0 {
		goto b
	}
	Fk = m.Env.PyErr_Occurred(m)
	a = m.M
	if Fk != 0 {
		goto b
	}
	Fl = m.G1
	Fm = *(*int32)(unsafe.Add(a, uint32(Fl)+uint32(_consts[18])))
	if Fm == 0 {
		goto fe
	}
	je = m.G1
	Fn = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[0])))
	Fo = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[19])))
	Fp = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[20])))
	Fq = m.Env.PyObject_SetAttr(m, Fn, Fo, Fp)
	a = m.M
	if Fq < 0 {
		goto b
	}
fe:
	jf = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if jf == 0 {
		goto b
	}
	Fr = m.G1
	Fs = m.Env.PyDict_GetItemString(m, jf, Fr+79910)
	a = m.M
	if Fs != 0 {
		goto ff
	}
	mr = m.G1
	Ft = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[0])))
	Fu = m.Env.PyDict_SetItemString(m, jf, mr+79910, Ft)
	a = m.M
	if Fu < 0 {
		goto b
	}
ff:
	Fv = Fn4357(m)
	a = m.M
	if Fv < 0 {
		goto b
	}
	Fw = Fn4358(m)
	a = m.M
	if Fw < 0 {
		goto b
	}
	Fx = Fn4359(m)
	a = m.M
	if Fx < 0 {
		goto b
	}
	Fy = Fn4360(m)
	a = m.M
	if Fy < 0 {
		goto b
	}
	Fz = Fn4361(m)
	a = m.M
	if Fz < 0 {
		goto b
	}
	FA = Fn4362(m)
	a = m.M
	if FA < 0 {
		goto b
	}
	FB = Fn4363(m)
	a = m.M
	if FB < 0 {
		goto b
	}
	FC = Fn4364(m)
	a = m.M
	if FC < 0 {
		goto b
	}
	FD = Fn4365(m)
	a = m.M
	if FD < 0 {
		goto b
	}
	FE = Fn4366(m)
	a = m.M
	if FE < 0 {
		goto b
	}
	FF = Fn4367(m)
	a = m.M
	if FF < 0 {
		goto b
	}
	FG = Fn4368(m)
	a = m.M
	if FG < 0 {
		goto b
	}
	FH = Fn4369(m)
	a = m.M
	if FH < 0 {
		goto b
	}
	FI = Fn4370(m)
	a = m.M
	if FI < 0 {
		goto b
	}
	FJ = Fn4371(m)
	a = m.M
	if FJ < 0 {
		goto b
	}
	FK = Fn4372(m)
	a = m.M
	if FK < 0 {
		goto b
	}
	FL = Fn4373(m)
	a = m.M
	if FL < 0 {
		goto b
	}
	FM = Fn4374(m)
	a = m.M
	if FM < 0 {
		goto b
	}
	FN = Fn4375(m)
	a = m.M
	if FN < 0 {
		goto b
	}
	FO = Fn4376(m)
	a = m.M
	if FO < 0 {
		goto b
	}
	FP = Fn4377(m)
	a = m.M
	if FP < 0 {
		goto b
	}
	FQ = Fn4378(m)
	a = m.M
	if FQ < 0 {
		goto b
	}
	FR = Fn4379(m)
	a = m.M
	if FR < 0 {
		goto b
	}
	FS = Fn4380(m)
	a = m.M
	if FS < 0 {
		goto b
	}
	FT = Fn4381(m)
	a = m.M
	if FT < 0 {
		goto b
	}
	FU = Fn4382(m)
	a = m.M
	if FU < 0 {
		goto b
	}
	FV = Fn4383(m)
	a = m.M
	if FV < 0 {
		goto b
	}
	FW = Fn4384(m)
	a = m.M
	if FW < 0 {
		goto b
	}
	FX = Fn4385(m)
	a = m.M
	if FX < 0 {
		goto b
	}
	FY = Fn4386(m)
	a = m.M
	if FY < 0 {
		goto b
	}
	FZ = Fn4387(m)
	a = m.M
	if FZ < 0 {
		goto b
	}
	F0 = Fn4388(m)
	a = m.M
	if F0 < 0 {
		goto b
	}
	F1 = Fn4389(m)
	a = m.M
	if F1 < 0 {
		goto b
	}
	F2 = Fn4390(m)
	a = m.M
	if F2 < 0 {
		goto b
	}
	F3 = Fn4391(m)
	a = m.M
	if F3 < 0 {
		goto b
	}
	F4 = Fn4392(m)
	a = m.M
	if F4 < 0 {
		goto b
	}
	F5 = Fn4393(m)
	a = m.M
	if F5 < 0 {
		goto b
	}
	bY = 1
	F6 = Fn4394(m)
	a = m.M
	if !(0 <= F6) {
		g = bY
		h = 1
		goto a
	}
	eQ = 0
	F7 = m.G1
	F8 = *(*int32)(unsafe.Add(a, uint32(F7)+uint32(_consts[21])))
	dD = Fn4395(m, F8, eQ, eQ, eQ, eQ)
	a = m.M
	if dD == 0 {
		g = bY
		h = 3
		goto a
	}
	ms = m.G1
	F9 = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[1])))
	Ga = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[21])))
	Gb = m.Env.PyDict_SetItem(m, F9, Ga, dD)
	a = m.M
	if !(0 <= Gb) {
		gN = 3
		gO = dD
		gP = eQ
		goto G
	}
	mt = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < mt {
		goto bj
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = mu
	if mu != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
bj:
	eR = 0
	Gc = m.G1
	Gd = *(*int32)(unsafe.Add(a, uint32(Gc)+uint32(_consts[22])))
	dE = Fn4395(m, Gd, eR, eR, eR, eR)
	a = m.M
	if dE == 0 {
		g = bY
		h = 4
		goto a
	}
	mv = m.G1
	Ge = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[1])))
	Gf = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[22])))
	Gg = m.Env.PyDict_SetItem(m, Ge, Gf, dE)
	a = m.M
	if !(0 <= Gg) {
		gN = 4
		gO = dE
		gP = eR
		goto G
	}
	mw = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < mw {
		goto bk
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = mx
	if mx != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
bk:
	eS = 0
	Gh = m.G1
	Gi = *(*int32)(unsafe.Add(a, uint32(Gh)+uint32(_consts[23])))
	dF = Fn4395(m, Gi, eS, eS, eS, eS)
	a = m.M
	if dF == 0 {
		g = bY
		h = 5
		goto a
	}
	my = m.G1
	Gj = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[1])))
	Gk = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[23])))
	Gl = m.Env.PyDict_SetItem(m, Gj, Gk, dF)
	a = m.M
	if !(0 <= Gl) {
		gN = 5
		gO = dF
		gP = eS
		goto G
	}
	mz = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < mz {
		goto bl
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = mA
	if mA != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
bl:
	mB = m.G1
	Gm = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Gm
	jg = 0
	Gn = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[25])))
	cA = Fn4395(m, Gn, c+48, 1, jg, jg)
	a = m.M
	if cA == 0 {
		g = 1
		h = 6
		goto a
	}
	mC = 6
	Go = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[24])))
	dG = Fn4396(m, cA, mD)
	a = m.M
	if dG == 0 {
		lj = mC
		lk = cA
		ll = jg
		goto an
	}
	mE = 0
	Gp = m.G1
	Gq = *(*int32)(unsafe.Add(a, uint32(Gp)+uint32(_consts[1])))
	Gr = m.Env.PyDict_SetItem(m, Gq, mD, dG)
	a = m.M
	if !(mE <= Gr) {
		cB = 0
		k = mC
		j = cA
		l = cB
		n = cB
		o = cB
		p = cB
		q = dG
		r = mE
		s = cB
		t = cB
		u = cB
		goto c
	}
	mF = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < mF {
		goto bm
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = mG
	if mG != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
bm:
	mH = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < mH {
		goto bn
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = mI
	if mI != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
bn:
	jh = m.G1
	Gs = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Gs
	Gt = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Gt
	ji = 0
	Gu = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[28])))
	aX = Fn4395(m, Gu, c+48, 2, ji, ji)
	a = m.M
	if aX == 0 {
		g = 1
		h = 7
		goto a
	}
	mJ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[27])))
	hL = 7
	mL = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[26])))
	dH = Fn4396(m, aX, mL)
	a = m.M
	if dH == 0 {
		lj = hL
		lk = aX
		ll = ji
		goto an
	}
	mM = 0
	Gv = m.G1
	Gw = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[1])))
	Gx = m.Env.PyDict_SetItem(m, Gw, mL, dH)
	a = m.M
	if !(mM <= Gx) {
		mN = 0
		D3 = hL
		D4 = aX
		D5 = mN
		D6 = mN
		D7 = mM
		D8 = dH
		goto bg
	}
	mO = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < mO {
		goto bo
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = mP
	if mP != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
bo:
	dI = Fn4396(m, aX, mK)
	a = m.M
	if dI == 0 {
		aC = hL
		aD = aX
		goto f
	}
	mQ = 0
	Gy = m.G1
	Gz = *(*int32)(unsafe.Add(a, uint32(Gy)+uint32(_consts[1])))
	GA = m.Env.PyDict_SetItem(m, Gz, mK, dI)
	a = m.M
	if !(mQ <= GA) {
		cC = 0
		k = hL
		j = aX
		l = cC
		n = cC
		o = cC
		p = cC
		q = dI
		r = mQ
		s = cC
		t = cC
		u = cC
		goto c
	}
	mR = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < mR {
		goto bp
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = mS
	if mS != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
bp:
	mT = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < mT {
		goto bq
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = mU
	if mU != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bq:
	mV = m.G1
	GB = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = GB
	jj = 0
	GC = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[30])))
	cD = Fn4395(m, GC, c+48, 1, jj, jj)
	a = m.M
	if cD == 0 {
		g = 1
		h = 8
		goto a
	}
	mW = 8
	GD = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(GD)+uint32(_consts[29])))
	dJ = Fn4396(m, cD, mX)
	a = m.M
	if dJ == 0 {
		lj = mW
		lk = cD
		ll = jj
		goto an
	}
	mY = 0
	GE = m.G1
	GF = *(*int32)(unsafe.Add(a, uint32(GE)+uint32(_consts[1])))
	GG = m.Env.PyDict_SetItem(m, GF, mX, dJ)
	a = m.M
	if !(mY <= GG) {
		cE = 0
		k = mW
		j = cD
		l = cE
		n = cE
		o = cE
		p = cE
		q = dJ
		r = mY
		s = cE
		t = cE
		u = cE
		goto c
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < mZ {
		goto br
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = m0
	if m0 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
br:
	m1 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < m1 {
		goto bs
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = m2
	if m2 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
bs:
	eT = m.G1
	GH = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = GH
	abk = *(*int64)(unsafe.Add(a, uint32(eT)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = abk
	GI = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = GI
	GJ = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = GJ
	jk = 0
	GK = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[35])))
	J = Fn4395(m, GK, c+48, 5, jk, jk)
	a = m.M
	if J == 0 {
		g = 1
		h = 9
		goto a
	}
	eU = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[34])))
	m4 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[33])))
	m5 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[36])))
	m6 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[32])))
	aY = 9
	m7 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[31])))
	dK = Fn4396(m, J, m7)
	a = m.M
	if dK == 0 {
		lg = aY
		lh = J
		li = jk
		goto ao
	}
	m8 = 0
	GL = m.G1
	GM = *(*int32)(unsafe.Add(a, uint32(GL)+uint32(_consts[1])))
	GN = m.Env.PyDict_SetItem(m, GM, m7, dK)
	a = m.M
	if GN < m8 {
		cv = aY
		cw = J
		cx = m8
		cy = dK
		goto t
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < m9 {
		goto bt
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = na
	if na != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
bt:
	dL = Fn4396(m, J, m6)
	a = m.M
	if dL == 0 {
		aC = aY
		aD = J
		goto f
	}
	nb = 0
	GO = m.G1
	GP = *(*int32)(unsafe.Add(a, uint32(GO)+uint32(_consts[1])))
	GQ = m.Env.PyDict_SetItem(m, GP, m6, dL)
	a = m.M
	if GQ < nb {
		cv = aY
		cw = J
		cx = nb
		cy = dL
		goto t
	}
	nc = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < nc {
		goto bu
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = nd
	if nd != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
bu:
	dM = Fn4396(m, J, m5)
	a = m.M
	if dM == 0 {
		aC = aY
		aD = J
		goto f
	}
	ne = 0
	GR = m.G1
	GS = *(*int32)(unsafe.Add(a, uint32(GR)+uint32(_consts[1])))
	GT = m.Env.PyDict_SetItem(m, GS, m5, dM)
	a = m.M
	if GT < ne {
		cv = aY
		cw = J
		cx = ne
		cy = dM
		goto t
	}
	nf = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < nf {
		goto bv
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = ng
	if ng != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
bv:
	dN = Fn4396(m, J, m4)
	a = m.M
	if dN == 0 {
		aC = aY
		aD = J
		goto f
	}
	nh = 0
	GU = m.G1
	GV = *(*int32)(unsafe.Add(a, uint32(GU)+uint32(_consts[1])))
	GW = m.Env.PyDict_SetItem(m, GV, m4, dN)
	a = m.M
	if GW < nh {
		cv = aY
		cw = J
		cx = nh
		cy = dN
		goto t
	}
	ni = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < ni {
		goto bw
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = nj
	if nj != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
bw:
	dO = Fn4396(m, J, m3)
	a = m.M
	if dO == 0 {
		aC = aY
		aD = J
		goto f
	}
	nk = 0
	GX = m.G1
	GY = *(*int32)(unsafe.Add(a, uint32(GX)+uint32(_consts[1])))
	GZ = m.Env.PyDict_SetItem(m, GY, m3, dO)
	a = m.M
	if !(nk <= GZ) {
		cF = 0
		k = aY
		j = J
		l = cF
		n = cF
		o = cF
		p = cF
		q = dO
		r = nk
		s = cF
		t = cF
		u = cF
		goto c
	}
	nl = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < nl {
		goto bx
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = nm
	if nm != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
bx:
	nn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < nn {
		goto by
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = no
	if no != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
by:
	jl = m.G1
	G4 = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = G4
	Ha = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[38])))
	Hb = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[39])))
	cG = Fn4395(m, Ha, c+48, 1, Hb, 2)
	a = m.M
	if cG == 0 {
		g = 1
		h = 17
		goto a
	}
	np = 17
	Hc = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(Hc)+uint32(_consts[37])))
	dP = Fn4396(m, cG, nq)
	a = m.M
	if dP == 0 {
		aC = np
		aD = cG
		goto f
	}
	nr = 0
	Hd = m.G1
	He = *(*int32)(unsafe.Add(a, uint32(Hd)+uint32(_consts[1])))
	Hf = m.Env.PyDict_SetItem(m, He, nq, dP)
	a = m.M
	if !(nr <= Hf) {
		cH = 0
		k = np
		j = cG
		l = cH
		n = cH
		o = cH
		p = cH
		q = dP
		r = nr
		s = cH
		t = cH
		u = cH
		goto c
	}
	ns = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < ns {
		goto bz
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = nt
	if nt != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
bz:
	nu = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < nu {
		goto bA
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = nv
	if nv != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
bA:
	jm = m.G1
	Hg = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Hg
	Hh = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[41])))
	Hi = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[42])))
	cI = Fn4395(m, Hh, c+48, 1, Hi, 2)
	a = m.M
	if cI == 0 {
		g = 1
		h = 18
		goto a
	}
	nw = 18
	Hj = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(Hj)+uint32(_consts[40])))
	dQ = Fn4396(m, cI, nx)
	a = m.M
	if dQ == 0 {
		aC = nw
		aD = cI
		goto f
	}
	ny = 0
	Hk = m.G1
	Hl = *(*int32)(unsafe.Add(a, uint32(Hk)+uint32(_consts[1])))
	Hm = m.Env.PyDict_SetItem(m, Hl, nx, dQ)
	a = m.M
	if !(ny <= Hm) {
		cJ = 0
		k = nw
		j = cI
		l = cJ
		n = cJ
		o = cJ
		p = cJ
		q = dQ
		r = ny
		s = cJ
		t = cJ
		u = cJ
		goto c
	}
	nz = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < nz {
		goto bB
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = nA
	if nA != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
bB:
	nB = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < nB {
		goto bC
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = nC
	if nC != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
bC:
	jn = m.G1
	Hn = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Hn
	Ho = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[44])))
	Hp = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[45])))
	cK = Fn4395(m, Ho, c+48, 1, Hp, 2)
	a = m.M
	if cK == 0 {
		g = 1
		h = 19
		goto a
	}
	nD = 19
	Hq = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(Hq)+uint32(_consts[43])))
	dR = Fn4396(m, cK, nE)
	a = m.M
	if dR == 0 {
		aC = nD
		aD = cK
		goto f
	}
	nF = 0
	Hr = m.G1
	Hs = *(*int32)(unsafe.Add(a, uint32(Hr)+uint32(_consts[1])))
	Ht = m.Env.PyDict_SetItem(m, Hs, nE, dR)
	a = m.M
	if !(nF <= Ht) {
		cL = 0
		k = nD
		j = cK
		l = cL
		n = cL
		o = cL
		p = cL
		q = dR
		r = nF
		s = cL
		t = cL
		u = cL
		goto c
	}
	nG = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < nG {
		goto bD
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = nH
	if nH != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
bD:
	nI = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < nI {
		goto bE
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = nJ
	if nJ != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
bE:
	jo = m.G1
	Hu = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Hu
	Hv = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[47])))
	nK = 1
	Hw = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[48])))
	cM = Fn4395(m, Hv, c+48, nK, Hw, nK)
	a = m.M
	if cM == 0 {
		g = 1
		h = 20
		goto a
	}
	nL = 20
	Hx = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(Hx)+uint32(_consts[46])))
	dS = Fn4396(m, cM, nM)
	a = m.M
	if dS == 0 {
		aC = nL
		aD = cM
		goto f
	}
	nN = 0
	Hy = m.G1
	Hz = *(*int32)(unsafe.Add(a, uint32(Hy)+uint32(_consts[1])))
	HA = m.Env.PyDict_SetItem(m, Hz, nM, dS)
	a = m.M
	if !(nN <= HA) {
		cN = 0
		k = nL
		j = cM
		l = cN
		n = cN
		o = cN
		p = cN
		q = dS
		r = nN
		s = cN
		t = cN
		u = cN
		goto c
	}
	nO = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < nO {
		goto bF
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = nP
	if nP != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
bF:
	nQ = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < nQ {
		goto bG
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = nR
	if nR != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
bG:
	HB = m.G1
	HC = *(*int32)(unsafe.Add(a, uint32(HB)+uint32(_consts[31])))
	aZ = Fn4397(m, HC)
	a = m.M
	if aZ == 0 {
		g = 1
		h = 22
		goto a
	}
	HD = m.G31
	if aZ == HD {
		goto bH
	}
	HE = m.G30
	if aZ == HE {
		goto bH
	}
	HF = m.G5
	if aZ != HF {
		goto fg
	}
bH:
	HG = m.G31
	nU = base.B2i32(aZ == HG)
	goto bh
fg:
	nS = 0
	nT = m.Env.PyObject_IsTrue(m, aZ)
	a = m.M
	if nS <= nT {
		nU = nT
		goto bh
	}
	gN = 22
	gO = aZ
	gP = nS
	goto G
X:
	HW = m.G1
	HX = *(*int32)(unsafe.Add(a, uint32(HW)+uint32(_consts[33])))
	cP = Fn4397(m, HX)
	a = m.M
	if cP != 0 {
		goto fh
	}
	g = 1
	h = 26
	goto a
fb:
	hN = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[14])))
	nY = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[49])))
	nZ = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[13])))
	bZ = 23
	n0 = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[12])))
	dT = Fn4396(m, Z, n0)
	a = m.M
	if dT == 0 {
		lg = bZ
		lh = Z
		li = jp
		goto ao
	}
	n1 = 0
	HK = m.G1
	HL = *(*int32)(unsafe.Add(a, uint32(HK)+uint32(_consts[1])))
	HM = m.Env.PyDict_SetItem(m, HL, n0, dT)
	a = m.M
	if HM < n1 {
		cv = bZ
		cw = Z
		cx = n1
		cy = dT
		goto t
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < n2 {
		goto bI
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = n3
	if n3 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
bI:
	dU = Fn4396(m, Z, nZ)
	a = m.M
	if dU == 0 {
		aC = bZ
		aD = Z
		goto f
	}
	n4 = 0
	HN = m.G1
	HO = *(*int32)(unsafe.Add(a, uint32(HN)+uint32(_consts[1])))
	HP = m.Env.PyDict_SetItem(m, HO, nZ, dU)
	a = m.M
	if HP < n4 {
		cv = bZ
		cw = Z
		cx = n4
		cy = dU
		goto t
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < n5 {
		goto bJ
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = n6
	if n6 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
bJ:
	dV = Fn4396(m, Z, nY)
	a = m.M
	if dV == 0 {
		aC = bZ
		aD = Z
		goto f
	}
	n7 = 0
	HQ = m.G1
	HR = *(*int32)(unsafe.Add(a, uint32(HQ)+uint32(_consts[1])))
	HS = m.Env.PyDict_SetItem(m, HR, nY, dV)
	a = m.M
	if HS < n7 {
		cv = bZ
		cw = Z
		cx = n7
		cy = dV
		goto t
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < n8 {
		goto bK
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = n9
	if n9 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
bK:
	dW = Fn4396(m, Z, nX)
	a = m.M
	if dW == 0 {
		aC = bZ
		aD = Z
		goto f
	}
	oa = 0
	HT = m.G1
	HU = *(*int32)(unsafe.Add(a, uint32(HT)+uint32(_consts[1])))
	HV = m.Env.PyDict_SetItem(m, HU, nX, dW)
	a = m.M
	if !(oa <= HV) {
		cO = 0
		k = bZ
		j = Z
		l = cO
		n = cO
		o = cO
		p = cO
		q = dW
		r = oa
		s = cO
		t = cO
		u = cO
		goto c
	}
	ob = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < ob {
		goto bL
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = oc
	if oc != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
bL:
	od = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < od {
		goto X
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = oe
	if oe != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto X
fh:
	jq = 0
	of = 26
	HY = m.G1
	HZ = *(*int32)(unsafe.Add(a, uint32(HY)+uint32(_consts[36])))
	dX = Fn4397(m, HZ)
	a = m.M
	if dX == jq {
		lg = of
		lh = cP
		li = jq
		goto ao
	}
	dY = Fn4398(m, cP, dX)
	a = m.M
	if dY == 0 {
		cQ = 0
		k = of
		j = cP
		l = cQ
		n = cQ
		o = jq
		p = cQ
		q = dX
		r = cQ
		s = cQ
		t = cQ
		u = cQ
		goto c
	}
	og = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < og {
		goto bM
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = oh
	if oh != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
bM:
	oi = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < oi {
		goto bN
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = oj
	if oj != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
bN:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dY
	U = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if U == 0 {
		cR = 0
		gZ = 26
		g0 = dY
		g1 = cR
		g2 = cR
		g3 = cR
		g4 = cR
		g5 = cR
		g6 = cR
		g7 = cR
		goto al
	}
	ok = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < ok {
		goto bO
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = ol
	if ol != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
bO:
	om = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < om {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = om + 1
fi:
	K = Fn4399(m, U)
	a = m.M
	if K == 0 {
		cS = 0
		iD = 26
		iE = U
		iF = cS
		iG = cS
		iH = cS
		iI = U
		iJ = cS
		iK = cS
		iL = cS
		iM = cS
		goto bd
	}
	on = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < on {
		goto bP
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = oo
	if oo != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bP:
	jr = 0
	cT = 26
	aa = Fn4400(m, K)
	a = m.M
	if aa == jr {
		cv = cT
		cw = K
		cx = jr
		cy = U
		goto t
	}
	js = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[50])))
	H0 = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[51])))
	H1 = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[52])))
	v = Fn4401(m, aa, K, op, op, H0, H1)
	a = m.M
	if v == 0 {
		dZ = 0
		k = cT
		j = K
		l = aa
		n = dZ
		o = jr
		p = dZ
		q = U
		r = dZ
		s = dZ
		t = dZ
		u = dZ
		goto c
	}
	if K == U {
		goto fj
	}
	oq = 0
	H2 = m.G1
	H3 = m.Env.PyDict_SetItemString(m, v, H2+104743, U)
	a = m.M
	if H3 < oq {
		iw = cT
		ix = oq
		iy = U
		goto Y
	}
fj:
	or = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < or {
		goto bQ
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = os
	if os != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bQ:
	bn = m.Env.PyDict_New(m)
	a = m.M
	if bn == 0 {
		goto bR
	}
	ot = 0
	ou = m.G1
	H4 = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[53])))
	H5 = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[54])))
	H6 = m.Env.PyDict_SetItem(m, bn, H4, H5)
	a = m.M
	if H6 < ot {
		iw = cT
		ix = ot
		iy = bn
		goto Y
	}
	H7 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	H8 = m.G9
	H9 = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(H9)+uint32(_consts[55])))
	if H7 != H8 {
		goto fk
	}
	Ia = m.Env.PyDict_SetItem(m, v, ov, bn)
	a = m.M
	ow = Ia
fl:
	ox = 0
	if ow < ox {
		iw = cT
		ix = ox
		iy = bn
		goto Y
	}
	oy = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < oy {
		goto bS
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = oz
	if oz != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bS:
	oA = 0
	Ic = m.G1
	Id = *(*int32)(unsafe.Add(a, uint32(Ic)+uint32(_consts[34])))
	b0 = Fn4397(m, Id)
	a = m.M
	if b0 != 0 {
		goto fm
	}
	DJ = 48
	DK = oA
fn:
	DL = 0
	lc = DJ
	ld = DL
	le = DK
	lf = DL
bT:
	ez = lc
	eA = ld
	eB = le
	eC = lf
	eD = 0
H:
	bP = ez
	bQ = K
	bR = aa
	bS = eA
	bT = eB
	bU = eC
	bV = eD
	bW = 0
	bX = v
u:
	DN = 0
	k = bP
	j = bQ
	l = bR
	n = bS
	o = bT
	p = bU
	q = DN
	r = bV
	s = bW
	t = DN
	u = bX
	goto c
bU:
	D0 = 0
	k = DU
	j = K
	l = aa
	n = DV
	o = DW
	p = DX
	q = DY
	r = DZ
	s = D0
	t = D0
	u = v
	goto c
bV:
	DU = DP
	DV = DQ
	DW = DR
	DX = DS
	DY = DT
	DZ = 0
	goto bU
Y:
	DO = 0
	DP = iw
	DQ = DO
	DR = ix
	DS = DO
	DT = iy
	goto bV
z:
	DM = 0
	lc = ex
	ld = ey
	le = DM
	lf = DM
	goto bT
bR:
	ex = cT
	ey = 0
	goto z
fk:
	Ib = m.Env.PyObject_SetItem(m, v, ov, bn)
	a = m.M
	ow = Ib
	goto fl
fm:
	a0 = m.Env.PyDict_New(m)
	a = m.M
	if a0 == 0 {
		jt = 0
		bP = 48
		bQ = K
		bR = aa
		bS = jt
		bT = oA
		bU = jt
		bV = jt
		bW = b0
		bX = v
		goto u
	}
	oB = 0
	Ie = m.G1
	If = *(*int32)(unsafe.Add(a, uint32(Ie)+uint32(_consts[56])))
	Ig = m.G61
	Ih = m.Env.PyDict_SetItem(m, a0, If, Ig)
	a = m.M
	if Ih < oB {
		goto bW
	}
	V = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if V == 0 {
		goto bW
	}
	oC = 0
	oD = m.G1
	Ii = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[57])))
	Ij = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[58])))
	Ik = m.Env.PyDict_SetItem(m, V, Ii, Ij)
	a = m.M
	if Ik < oC {
		bj = oC
		goto n
	}
	oE = 0
	oF = m.G1
	Il = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[59])))
	Im = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[12])))
	In = m.Env.PyDict_SetItem(m, V, Il, Im)
	a = m.M
	if In < oE {
		bj = oE
		goto n
	}
	oG = 0
	oH = m.G1
	Io = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[60])))
	Ip = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[61])))
	Iq = m.Env.PyDict_SetItem(m, V, Io, Ip)
	a = m.M
	if Iq < oG {
		bj = oG
		goto n
	}
	oI = 0
	oJ = m.G1
	Ir = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[62])))
	Is = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[63])))
	It = m.Env.PyDict_SetItem(m, V, Ir, Is)
	a = m.M
	if It < oI {
		bj = oI
		goto n
	}
	oK = 0
	oL = m.G1
	Iu = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[64])))
	Iv = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[63])))
	Iw = m.Env.PyDict_SetItem(m, V, Iu, Iv)
	a = m.M
	if Iw < oK {
		bj = oK
		goto n
	}
	oM = 0
	oN = m.G1
	Ix = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[65])))
	Iy = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[63])))
	Iz = m.Env.PyDict_SetItem(m, V, Ix, Iy)
	a = m.M
	if Iz < oM {
		bj = oM
		goto n
	}
	oO = 0
	oP = m.G1
	IA = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[66])))
	IB = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[63])))
	IC = m.Env.PyDict_SetItem(m, V, IA, IB)
	a = m.M
	if IC < oO {
		bj = oO
		goto n
	}
	oQ = 0
	oR = m.G1
	ID = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[67])))
	IE = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[63])))
	IF = m.Env.PyDict_SetItem(m, V, ID, IE)
	a = m.M
	if IF < oQ {
		bj = oQ
		goto n
	}
	oS = 0
	oT = m.G1
	IG = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[56])))
	IH = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[63])))
	II = m.Env.PyDict_SetItem(m, V, IG, IH)
	a = m.M
	if II < oS {
		bj = oS
		goto n
	}
	hO = 0
	eV = m.G1
	IJ = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[68])))
	IK = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[51])))
	IL = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[1])))
	IM = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[69])))
	bo = Fn4402(m, eV+721472, hO, IJ, hO, IK, IL, IM)
	a = m.M
	if bo == hO {
		bj = hO
		goto n
	}
	IN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bo)
	a = m.M
	IO = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(IO)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(bo)+64)) = ju
	oU = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < oU {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(ju))) = oU + 1
fo:
	*(*int32)(unsafe.Add(a, uint32(bo)+68)) = a0
	oV = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < oV {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = oV + 1
fp:
	*(*int32)(unsafe.Add(a, uint32(bo)+76)) = V
	oW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < oW {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = oW + 1
fq:
	oX = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < oX {
		goto bX
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = oY
	if oY != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bX:
	oZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < oZ {
		goto bY
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = o0
	if o0 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bY:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bo
	cU = Fn4403(m, b0, c+52, -2147483647)
	a = m.M
	o1 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < o1 {
		goto bZ
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = o2
	if o2 != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bZ:
	o3 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < o3 {
		goto b0
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = o4
	if o4 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
b0:
	if cU != 0 {
		goto fr
	}
	ex = 48
	ey = 0
	goto z
bW:
	DI = 0
	bP = 48
	bQ = K
	bR = aa
	bS = DI
	bT = oB
	bU = DI
	bV = a0
	bW = b0
	bX = v
	goto u
n:
	lb = 0
	k = 48
	j = K
	l = aa
	n = lb
	o = V
	p = lb
	q = lb
	r = a0
	s = b0
	t = bj
	u = v
	goto c
fr:
	IP = *(*int32)(unsafe.Add(a, uint32(v)+4))
	IQ = m.G9
	IR = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(IR)+uint32(_consts[71])))
	if IP != IQ {
		goto fs
	}
	IS = m.Env.PyDict_SetItem(m, v, o5, cU)
	a = m.M
	o6 = IS
ft:
	o7 = 0
	if o7 <= o6 {
		goto fu
	}
	eW = 0
	k = 48
	j = K
	l = aa
	n = eW
	o = eW
	p = eW
	q = cU
	r = o7
	s = eW
	t = eW
	u = v
	goto c
fs:
	IT = m.Env.PyObject_SetItem(m, v, o5, cU)
	a = m.M
	o6 = IT
	goto ft
fu:
	o8 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < o8 {
		goto b1
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = o9
	if o9 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
b1:
	pa = 0
	IU = m.G1
	IV = *(*int32)(unsafe.Add(a, uint32(IU)+uint32(_consts[34])))
	cV = Fn4397(m, IV)
	a = m.M
	if cV == 0 {
		DJ = 61
		DK = pa
		goto fn
	}
	bp = m.Env.PyDict_New(m)
	a = m.M
	if bp == 0 {
		lc = 61
		ld = 0
		le = pa
		lf = cV
		goto bT
	}
	pb = 0
	IW = m.G1
	IX = *(*int32)(unsafe.Add(a, uint32(IW)+uint32(_consts[56])))
	IY = m.G61
	IZ = m.Env.PyDict_SetItem(m, bp, IX, IY)
	a = m.M
	if IZ < pb {
		goto b2
	}
	W = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if W == 0 {
		goto b2
	}
	pc = 0
	pd = m.G1
	I0 = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[57])))
	I1 = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[72])))
	I2 = m.Env.PyDict_SetItem(m, W, I0, I1)
	a = m.M
	if I2 < pc {
		bi = pc
		goto o
	}
	pe = 0
	pf = m.G1
	I3 = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[59])))
	I4 = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[13])))
	I5 = m.Env.PyDict_SetItem(m, W, I3, I4)
	a = m.M
	if I5 < pe {
		bi = pe
		goto o
	}
	pg = 0
	ph = m.G1
	I6 = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[60])))
	I7 = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[61])))
	I8 = m.Env.PyDict_SetItem(m, W, I6, I7)
	a = m.M
	if I8 < pg {
		bi = pg
		goto o
	}
	pi = 0
	pj = m.G1
	I9 = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[62])))
	Ja = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[63])))
	Jb = m.Env.PyDict_SetItem(m, W, I9, Ja)
	a = m.M
	if Jb < pi {
		bi = pi
		goto o
	}
	pk = 0
	pl = m.G1
	Jc = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[64])))
	Jd = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[63])))
	Je = m.Env.PyDict_SetItem(m, W, Jc, Jd)
	a = m.M
	if Je < pk {
		bi = pk
		goto o
	}
	pm = 0
	pn = m.G1
	Jf = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[65])))
	Jg = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[63])))
	Jh = m.Env.PyDict_SetItem(m, W, Jf, Jg)
	a = m.M
	if Jh < pm {
		bi = pm
		goto o
	}
	po = 0
	pp = m.G1
	Ji = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[66])))
	Jj = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[63])))
	Jk = m.Env.PyDict_SetItem(m, W, Ji, Jj)
	a = m.M
	if Jk < po {
		bi = po
		goto o
	}
	pq = 0
	pr = m.G1
	Jl = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[67])))
	Jm = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[63])))
	Jn = m.Env.PyDict_SetItem(m, W, Jl, Jm)
	a = m.M
	if Jn < pq {
		bi = pq
		goto o
	}
	ps = 0
	pt = m.G1
	Jo = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[56])))
	Jp = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[63])))
	Jq = m.Env.PyDict_SetItem(m, W, Jo, Jp)
	a = m.M
	if Jq < ps {
		bi = ps
		goto o
	}
	hP = 0
	eX = m.G1
	Jr = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[68])))
	Js = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[51])))
	Jt = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[1])))
	Ju = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[73])))
	bq = Fn4402(m, eX+721488, hP, Jr, hP, Js, Jt, Ju)
	a = m.M
	if bq == hP {
		bi = hP
		goto o
	}
	Jv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bq)
	a = m.M
	Jw = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(Jw)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(bq)+64)) = jv
	pu = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < pu {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(jv))) = pu + 1
fv:
	*(*int32)(unsafe.Add(a, uint32(bq)+68)) = bp
	pv = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < pv {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = pv + 1
fw:
	*(*int32)(unsafe.Add(a, uint32(bq)+76)) = W
	pw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < pw {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = pw + 1
fx:
	px = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < px {
		goto b3
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = py
	if py != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
b3:
	pz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < pz {
		goto b4
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = pA
	if pA != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
b4:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bq
	cW = Fn4403(m, cV, c+52, -2147483647)
	a = m.M
	pB = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < pB {
		goto b5
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = pC
	if pC != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
b5:
	pD = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < pD {
		goto b6
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = pE
	if pE != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
b6:
	if cW != 0 {
		goto fy
	}
	ex = 61
	ey = 0
	goto z
b7:
	DH = 0
	k = DD
	j = K
	l = aa
	n = DE
	o = DF
	p = cV
	q = DH
	r = DG
	s = DH
	t = bp
	u = v
	goto c
b2:
	DC = 0
	DD = 61
	DE = DC
	DF = pb
	DG = DC
	goto b7
o:
	DD = 61
	DE = 0
	DF = W
	DG = bi
	goto b7
fy:
	Jx = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Jy = m.G9
	Jz = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(Jz)+uint32(_consts[71])))
	if Jx != Jy {
		goto fz
	}
	JA = m.Env.PyDict_SetItem(m, v, pF, cW)
	a = m.M
	pG = JA
fA:
	pH = 0
	if pH <= pG {
		goto fB
	}
	eY = 0
	k = 61
	j = K
	l = aa
	n = eY
	o = eY
	p = eY
	q = cW
	r = pH
	s = eY
	t = eY
	u = v
	goto c
fz:
	JB = m.Env.PyObject_SetItem(m, v, pF, cW)
	a = m.M
	pG = JB
	goto fA
fB:
	pI = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < pI {
		goto b8
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = pJ
	if pJ != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
b8:
	aE = m.Env.PyDict_New(m)
	a = m.M
	if aE == 0 {
		ex = 75
		ey = 0
		goto z
	}
	pK = 0
	JC = m.G1
	JD = *(*int32)(unsafe.Add(a, uint32(JC)+uint32(_consts[56])))
	JE = m.G5
	JF = m.Env.PyDict_SetItem(m, aE, JD, JE)
	a = m.M
	if JF < pK {
		goto b9
	}
	Q = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if Q == 0 {
		goto b9
	}
	pL = 0
	pM = m.G1
	JG = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[59])))
	JH = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[75])))
	JI = m.Env.PyDict_SetItem(m, Q, JG, JH)
	a = m.M
	if JI < pL {
		bO = pL
		goto q
	}
	pN = 0
	pO = m.G1
	JJ = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[60])))
	JK = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[61])))
	JL = m.Env.PyDict_SetItem(m, Q, JJ, JK)
	a = m.M
	if JL < pN {
		bO = pN
		goto q
	}
	pP = 0
	pQ = m.G1
	JM = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[62])))
	JN = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[63])))
	JO = m.Env.PyDict_SetItem(m, Q, JM, JN)
	a = m.M
	if JO < pP {
		bO = pP
		goto q
	}
	pR = 0
	pS = m.G1
	JP = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[64])))
	JQ = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[63])))
	JR = m.Env.PyDict_SetItem(m, Q, JP, JQ)
	a = m.M
	if JR < pR {
		bO = pR
		goto q
	}
	pT = 0
	pU = m.G1
	JS = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[65])))
	JT = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[63])))
	JU = m.Env.PyDict_SetItem(m, Q, JS, JT)
	a = m.M
	if JU < pT {
		bO = pT
		goto q
	}
	pV = 0
	pW = m.G1
	JV = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[66])))
	JW = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[63])))
	JX = m.Env.PyDict_SetItem(m, Q, JV, JW)
	a = m.M
	if JX < pV {
		bO = pV
		goto q
	}
	pX = 0
	pY = m.G1
	JY = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[67])))
	JZ = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[63])))
	J0 = m.Env.PyDict_SetItem(m, Q, JY, JZ)
	a = m.M
	if J0 < pX {
		bO = pX
		goto q
	}
	pZ = 0
	p0 = m.G1
	J1 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[56])))
	J2 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[63])))
	J3 = m.Env.PyDict_SetItem(m, Q, J1, J2)
	a = m.M
	if J3 < pZ {
		bO = pZ
		goto q
	}
	p1 = 0
	p2 = m.G1
	J4 = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[76])))
	J5 = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[77])))
	J6 = m.Env.PyDict_SetItem(m, Q, J4, J5)
	a = m.M
	if J6 < p1 {
		bO = p1
		goto q
	}
	jw = 0
	eZ = m.G1
	J7 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[68])))
	J8 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[51])))
	J9 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[1])))
	Ka = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[78])))
	aF = Fn4402(m, eZ+721504, jw, J7, jw, J8, J9, Ka)
	a = m.M
	if aF != 0 {
		goto fC
	}
	p3 = 0
	DU = 75
	DV = p3
	DW = p3
	DX = Q
	DY = aE
	DZ = jw
	goto bU
b9:
	iw = 75
	ix = pK
	iy = aE
	goto Y
q:
	DP = 75
	DQ = 0
	DR = bO
	DS = Q
	DT = aE
	goto bV
fC:
	Kb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	Kc = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(Kc)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(aF)+64)) = jx
	p4 = *(*int32)(unsafe.Add(a, uint32(jx)))
	if 1073741823 < p4 {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(jx))) = p4 + 1
fD:
	*(*int32)(unsafe.Add(a, uint32(aF)+68)) = aE
	p5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < p5 {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = p5 + 1
fE:
	*(*int32)(unsafe.Add(a, uint32(aF)+76)) = Q
	p6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < p6 {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = p6 + 1
fF:
	p7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < p7 {
		goto ca
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = p8
	if p8 != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ca:
	p9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < p9 {
		goto cb
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = qa
	if qa != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
cb:
	Kd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Ke = m.G9
	Kf = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(Kf)+uint32(_consts[71])))
	if Kd != Ke {
		goto fG
	}
	Kg = m.Env.PyDict_SetItem(m, v, qb, aF)
	a = m.M
	qc = Kg
fH:
	if 0 <= qc {
		goto fI
	}
	jy = 0
	ez = 75
	eA = jy
	eB = jy
	eC = jy
	eD = aF
	goto H
fG:
	Kh = m.Env.PyObject_SetItem(m, v, qb, aF)
	a = m.M
	qc = Kh
	goto fH
fI:
	qd = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < qd {
		goto cc
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = qe
	if qe != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
cc:
	b1 = m.Env.PyDict_New(m)
	a = m.M
	if b1 == 0 {
		ex = 96
		ey = 0
		goto z
	}
	qf = 0
	qg = m.G1
	Ki = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[76])))
	Kj = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[54])))
	Kk = m.Env.PyDict_SetItem(m, b1, Ki, Kj)
	a = m.M
	if Kk < qf {
		DB = qf
		goto cd
	}
	jz = 0
	e0 = m.G1
	Kl = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[80])))
	Km = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[51])))
	Kn = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[1])))
	Ko = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[81])))
	br = Fn4402(m, e0+721520, 8, Kl, jz, Km, Kn, Ko)
	a = m.M
	if br == jz {
		DB = jz
		goto cd
	}
	Kp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(br)+76)) = b1
	e1 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < e1 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = e1 + 1
	if e1 == 1073741823 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = e1
	if e1 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
ap:
	Kq = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Kr = m.G9
	Ks = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(Ks)+uint32(_consts[82])))
	if Kq != Kr {
		goto fJ
	}
	Kt = m.Env.PyDict_SetItem(m, v, qh, br)
	a = m.M
	qi = Kt
fK:
	qj = 0
	if qj <= qi {
		goto fL
	}
	qk = 0
	ez = 96
	eA = qk
	eB = qk
	eC = br
	eD = qj
	goto H
Z:
	la = 0
	bP = iq
	bQ = ir
	bR = is
	bS = la
	bT = la
	bU = la
	bV = it
	bW = iu
	bX = iv
	goto u
cd:
	iq = 96
	ir = K
	is = aa
	it = b1
	iu = DB
	iv = v
	goto Z
fJ:
	Ku = m.Env.PyObject_SetItem(m, v, qh, br)
	a = m.M
	qi = Ku
	goto fK
fL:
	ql = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ql {
		goto ce
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = qm
	if qm != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ce:
	aG = m.Env.PyDict_New(m)
	a = m.M
	if aG == 0 {
		ex = 112
		ey = 0
		goto z
	}
	qn = 0
	qo = m.G1
	Kv = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[83])))
	Kw = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[84])))
	Kx = m.Env.PyDict_SetItem(m, aG, Kv, Kw)
	a = m.M
	if Kx < qn {
		gL = qn
		goto I
	}
	qp = 0
	qq = m.G1
	Ky = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[85])))
	Kz = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[86])))
	KA = m.Env.PyDict_SetItem(m, aG, Ky, Kz)
	a = m.M
	if KA < qp {
		gL = qp
		goto I
	}
	qr = 0
	qs = m.G1
	KB = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[87])))
	KC = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[88])))
	KD = m.Env.PyDict_SetItem(m, aG, KB, KC)
	a = m.M
	if KD < qr {
		gL = qr
		goto I
	}
	qt = 0
	qu = m.G1
	KE = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[76])))
	KF = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[77])))
	KG = m.Env.PyDict_SetItem(m, aG, KE, KF)
	a = m.M
	if KG < qt {
		gL = qt
		goto I
	}
	jA = 0
	e2 = m.G1
	KH = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[89])))
	KI = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[51])))
	KJ = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[1])))
	KK = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[90])))
	bs = Fn4402(m, e2+721536, 8, KH, jA, KI, KJ, KK)
	a = m.M
	if bs == jA {
		gL = jA
		goto I
	}
	KL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+76)) = aG
	e3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < e3 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = e3 + 1
	if e3 == 1073741823 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = e3
	if e3 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aq:
	KM = *(*int32)(unsafe.Add(a, uint32(v)+4))
	KN = m.G9
	KO = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(KO)+uint32(_consts[91])))
	if KM != KN {
		goto fM
	}
	KP = m.Env.PyDict_SetItem(m, v, qv, bs)
	a = m.M
	qw = KP
fN:
	if 0 <= qw {
		goto fO
	}
	jB = 0
	ez = 112
	eA = jB
	eB = jB
	eC = jB
	eD = bs
	goto H
I:
	DA = 0
	ez = 112
	eA = DA
	eB = DA
	eC = aG
	eD = gL
	goto H
fM:
	KQ = m.Env.PyObject_SetItem(m, v, qv, bs)
	a = m.M
	qw = KQ
	goto fN
fO:
	qx = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < qx {
		goto cf
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = qy
	if qy != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
cf:
	KR = m.G1
	KS = *(*int32)(unsafe.Add(a, uint32(KR)+uint32(_consts[50])))
	cX = Fn4404(m, aa, KS, K, v)
	a = m.M
	if cX == 0 {
		goto bR
	}
	KT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cX)
	a = m.M
	qz = m.G1
	KU = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[1])))
	KV = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[50])))
	KW = m.Env.PyDict_SetItem(m, KU, KV, cX)
	a = m.M
	if !(0 <= KW) {
		jC = 0
		ez = cT
		eA = jC
		eB = jC
		eC = jC
		eD = cX
		goto H
	}
	qA = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < qA {
		goto cg
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = qB
	if qB != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
cg:
	qC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < qC {
		goto ch
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = qD
	if qD != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ch:
	qE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < qE {
		goto ci
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = qF
	if qF != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ci:
	qG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < qG {
		goto cj
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = qH
	if qH != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
cj:
	KX = m.G1
	KY = *(*int32)(unsafe.Add(a, uint32(KX)+uint32(_consts[33])))
	cY = Fn4397(m, KY)
	a = m.M
	if cY == 0 {
		g = 1
		h = 121
		goto a
	}
	qI = 0
	qJ = 121
	KZ = m.G1
	K0 = *(*int32)(unsafe.Add(a, uint32(KZ)+uint32(_consts[36])))
	d0 = Fn4397(m, K0)
	a = m.M
	if d0 == 0 {
		jD = 0
		lm = qJ
		ln = cY
		lo = jD
		lp = jD
		lq = jD
		lr = qI
		goto am
	}
	d1 = Fn4398(m, cY, d0)
	a = m.M
	if d1 == 0 {
		cZ = 0
		k = qJ
		j = cY
		l = d0
		n = cZ
		o = cZ
		p = cZ
		q = cZ
		r = qI
		s = cZ
		t = cZ
		u = cZ
		goto c
	}
	qK = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < qK {
		goto ck
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = qL
	if qL != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
ck:
	qM = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < qM {
		goto cl
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = qN
	if qN != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
cl:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d1
	X = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if X != 0 {
		goto fP
	}
	AP = 121
	AQ = d1
fQ:
	kK = 0
	AR = AP
	AS = kK
	AT = kK
	AU = kK
	AV = AQ
fR:
	kL = 0
	eE = AR
	eF = kL
	eG = kL
	eH = kL
	eI = AS
	eJ = AT
	eK = AU
	eL = AV
	goto T
cm:
	k9 = 0
	A = Dx
	B = w
	C = Dy
	D = k9
	E = Dz
	F = i
	G = k9
	H = k9
	I = x
	goto d
A:
	Dx = ev
	Dy = ew
	Dz = 0
	goto cm
cn:
	k = Ds
	j = w
	l = 0
	n = Dt
	o = Du
	p = Dv
	q = c1
	r = i
	s = a1
	t = Dw
	u = x
	goto c
ar:
	k8 = 0
	Ds = 146
	Dt = k8
	Du = k8
	Dv = k8
	Dw = k7
	goto cn
g:
	Dr = 0
	Ds = 146
	Dt = Dr
	Du = L
	Dv = Dr
	Dw = aB
	goto cn
as:
	Dq = 0
	A = 161
	B = w
	C = Dq
	D = Dq
	E = aH
	F = i
	G = k6
	H = b3
	I = x
	goto d
h:
	A = 161
	B = w
	C = 0
	D = N
	E = aH
	F = i
	G = aA
	H = b3
	I = x
	goto d
v:
	Dp = 0
	bP = co
	bQ = cp
	bR = cq
	bS = cr
	bT = Dp
	bU = Dp
	bV = cs
	bW = ct
	bX = cu
	goto u
at:
	co = 177
	cp = w
	cq = aI
	cr = 0
	cs = i
	ct = k5
	cu = x
	goto v
co:
	Do = 0
	k = Df
	j = Dg
	l = Dh
	n = Di
	o = Do
	p = Dj
	q = Do
	r = Dk
	s = Dl
	t = Dm
	u = Dn
	goto c
cp:
	Df = C7
	Dg = C8
	Dh = C9
	Di = Da
	Dj = 0
	Dk = Db
	Dl = Dc
	Dm = Dd
	Dn = De
	goto co
i:
	C7 = 177
	C8 = w
	C9 = aI
	Da = 0
	Db = i
	Dc = az
	Dd = O
	De = x
	goto cp
cq:
	C6 = 0
	A = CZ
	B = C0
	C = C1
	D = C6
	E = C6
	F = C2
	G = C3
	H = C4
	I = C5
	goto d
J:
	CZ = gF
	C0 = gG
	C1 = 0
	C2 = gH
	C3 = gI
	C4 = gJ
	C5 = gK
	goto cq
cr:
	gF = 205
	gG = w
	gH = i
	gI = b4
	gJ = CY
	gK = x
	goto J
K:
	gF = 212
	gG = w
	gH = i
	gI = gE
	gJ = aK
	gK = x
	goto J
cs:
	gF = 221
	gG = e
	gH = f
	gI = b
	gJ = CW
	gK = CX
	goto J
ct:
	ip = 0
	k = 221
	j = e
	l = CV
	n = ip
	o = ip
	p = ip
	q = ip
	r = f
	s = b
	t = b5
	u = d
	goto c
cu:
	CU = 0
	A = CN
	B = CO
	C = CP
	D = CU
	E = CQ
	F = CR
	G = CS
	H = CU
	I = CT
	goto d
au:
	CN = k3
	CO = e
	CP = 0
	CQ = k4
	CR = f
	CS = b
	CT = d
	goto cu
cv:
	CM = 0
	k = CH
	j = e
	l = CM
	n = CI
	o = CJ
	p = CK
	q = CL
	r = f
	s = b
	t = CM
	u = d
	goto c
L:
	CH = gA
	CI = gB
	CJ = 0
	CK = gC
	CL = gD
	goto cv
cw:
	k = fd
	j = e
	l = 0
	n = CE
	o = by
	p = CF
	q = c6
	r = f
	s = b
	t = CG
	u = d
	goto c
cx:
	CD = 0
	CE = CD
	CF = CD
	CG = tZ
	goto cw
l:
	CE = 0
	CF = R
	CG = aW
	goto cw
e:
	k3 = z
	k4 = 0
	goto au
cy:
	C7 = c8
	C8 = e
	C9 = aL
	Da = bA
	Db = f
	Dc = b
	Dd = uz
	De = d
	goto cp
aa:
	Df = c8
	Dg = e
	Dh = aL
	Di = bA
	Dj = P
	Dk = f
	Dl = b
	Dm = io
	Dn = d
	goto co
cz:
	CC = 0
	k = Cx
	j = e
	l = Cy
	n = Cz
	o = CC
	p = CA
	q = CB
	r = f
	s = b
	t = CC
	u = d
	goto c
x:
	Cx = c8
	Cy = aL
	Cz = bA
	CA = P
	CB = dr
	goto cz
cA:
	k2 = 0
	k = jW
	j = e
	l = Cv
	n = Cw
	o = k2
	p = k2
	q = k2
	r = f
	s = b
	t = bC
	u = d
	goto c
cB:
	Cv = u9
	Cw = 0
	goto cA
m:
	Cv = aV
	Cw = S
	goto cA
cC:
	Cu = 0
	bP = jZ
	bQ = e
	bR = Ct
	bS = Cu
	bT = b6
	bU = Cu
	bV = f
	bW = b
	bX = d
	goto u
M:
	Cs = 0
	A = gt
	B = gu
	C = gv
	D = Cs
	E = gw
	F = gx
	G = gy
	H = Cs
	I = gz
	goto d
j:
	gt = at
	gu = au
	gv = av
	gw = 0
	gx = aw
	gy = ax
	gz = ay
	goto M
cD:
	co = j1
	cp = e
	cq = Cr
	cr = b7
	cs = f
	ct = b
	cu = d
	goto v
cE:
	Cq = 0
	bP = j4
	bQ = e
	bR = Cp
	bS = Cq
	bT = b8
	bU = Cq
	bV = f
	bW = b
	bX = d
	goto u
cF:
	in = 0
	k = h4
	j = e
	l = Co
	n = in
	o = in
	p = in
	q = in
	r = f
	s = b
	t = b9
	u = d
	goto c
av:
	co = k0
	cp = e
	cq = k1
	cr = 0
	cs = f
	ct = b
	cu = d
	goto v
aw:
	co = j6
	cp = e
	cq = kZ
	cr = bF
	cs = f
	ct = b
	cu = d
	goto v
cG:
	Cx = Ck
	Cy = Cl
	Cz = Cm
	CA = 0
	CB = Cn
	goto cz
k:
	Ck = aq
	Cl = ar
	Cm = 0
	Cn = as
	goto cG
cH:
	co = kb
	cp = e
	cq = Cj
	cr = ca
	cs = f
	ct = b
	cu = d
	goto v
ab:
	co = ke
	cp = e
	cq = im
	cr = a5
	cs = f
	ct = b
	cu = d
	goto v
ac:
	co = fE
	cp = e
	cq = il
	cr = am
	cs = f
	ct = b
	cu = d
	goto v
cI:
	Ck = fE
	Cl = h7
	Cm = am
	Cn = ac
	goto cG
cJ:
	Ci = 0
	gA = Cg
	gB = Ci
	gC = Ci
	gD = Ch
	goto L
ax:
	co = kk
	cp = e
	cq = kY
	cr = bI
	cs = f
	ct = b
	cu = d
	goto v
cK:
	k = h9
	j = e
	l = Cc
	n = Cd
	o = Ce
	p = Cf
	q = 0
	r = f
	s = b
	t = ea
	u = d
	goto c
ad:
	Cb = 0
	Cc = ik
	Cd = Cb
	Ce = a9
	Cf = Cb
	goto cK
cL:
	bP = ia
	bQ = e
	bR = B9
	bS = Ca
	bT = 0
	bU = eb
	bV = f
	bW = b
	bX = d
	goto u
ae:
	B9 = ij
	Ca = ba
	goto cL
af:
	B8 = 0
	gA = ih
	gB = B8
	gC = B8
	gD = ii
	goto L
ay:
	kX = 0
	k = ec
	j = e
	l = kX
	n = kX
	o = cc
	p = kX
	q = kW
	r = f
	s = b
	t = aQ
	u = d
	goto c
ag:
	ig = 0
	k = fX
	j = e
	l = ig
	n = di
	o = ig
	p = ig
	q = bc
	r = f
	s = b
	t = ig
	u = d
	goto c
cM:
	gA = ib
	gB = 0
	gC = bd
	gD = B7
	goto L
B:
	kV = 0
	ds = er
	dt = es
	du = kV
	dv = kV
	dw = kV
	dx = et
	dy = eu
	goto w
cN:
	at = 460
	au = T
	av = y
	aw = B5
	ax = ad
	ay = B6
	goto j
cO:
	B4 = 0
	ds = BZ
	dt = B0
	du = B1
	dv = B4
	dw = B2
	dx = B4
	dy = B3
	goto w
cP:
	BZ = BX
	B0 = T
	B1 = y
	B2 = BY
	B3 = ad
	goto cO
ah:
	BX = ie
	BY = 0
	goto cP
p:
	at = bf
	au = T
	av = y
	aw = bg
	ax = ad
	ay = bh
	goto j
y:
	kU = 0
	A = ef
	B = T
	C = y
	D = kU
	E = kU
	F = ak
	G = ad
	H = kU
	I = ah
	goto d
cQ:
	ds = kz
	dt = T
	du = y
	dv = 0
	dw = ce
	dx = BW
	dy = ad
	goto w
cR:
	ds = kC
	dt = T
	du = y
	dv = 0
	dw = cf
	dx = BV
	dy = ad
	goto w
cS:
	g = 1
	h = 527
	goto a
C:
	id = 0
	eE = 527
	eF = do
	eG = id
	eH = id
	eI = eq
	eJ = id
	eK = id
	eL = an
	goto T
cT:
	g = 1
	h = 536
	goto a
D:
	BU = 0
	hm = 536
	hn = BU
	ho = BU
	hp = dp
	hq = ep
	hr = ao
	goto aj
E:
	kT = 0
	lm = 545
	ln = ap
	lo = kT
	lp = kT
	lq = kT
	lr = eo
	goto am
cU:
	g = 1
	h = 567
	goto a
N:
	ic = 0
	eE = AO
	eF = aS
	eG = ic
	eH = ic
	eI = gs
	eJ = ic
	eK = ic
	eL = dq
	goto T
cV:
	g = 1
	h = 575
	goto a
F:
	kS = 0
	hm = el
	hn = kS
	ho = kS
	hp = kS
	hq = em
	hr = en
	goto aj
fS:
	Be = 0
	gi = 575
	Bf = m.G1
	Z2 = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[65])))
	Z3 = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[92])))
	Z4 = m.Env.PyDict_SetItem(m, af, Z2, Z3)
	a = m.M
	if Z4 < Be {
		er = gi
		es = af
		et = Be
		eu = aT
		goto B
	}
	Bg = 0
	Bh = m.G1
	Z5 = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[66])))
	Z6 = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[92])))
	Z7 = m.Env.PyDict_SetItem(m, af, Z5, Z6)
	a = m.M
	if Z7 < Bg {
		er = gi
		es = af
		et = Bg
		eu = aT
		goto B
	}
	Bi = 0
	Bj = m.G1
	Z8 = *(*int32)(unsafe.Add(a, uint32(Bj)+uint32(_consts[67])))
	Z9 = *(*int32)(unsafe.Add(a, uint32(Bj)+uint32(_consts[92])))
	aaa = m.Env.PyDict_SetItem(m, af, Z8, Z9)
	a = m.M
	if aaa < Bi {
		er = gi
		es = af
		et = Bi
		eu = aT
		goto B
	}
	Bk = 0
	Bl = m.G1
	aab = *(*int32)(unsafe.Add(a, uint32(Bl)+uint32(_consts[76])))
	aac = *(*int32)(unsafe.Add(a, uint32(Bl)+uint32(_consts[93])))
	aad = m.Env.PyDict_SetItem(m, af, aab, aac)
	a = m.M
	if aad < Bk {
		er = gi
		es = af
		et = Bk
		eu = aT
		goto B
	}
	kO = 0
	gj = m.G1
	aae = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[94])))
	aaf = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[51])))
	aag = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[1])))
	aah = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[95])))
	cj = Fn4402(m, gj+722112, 8, aae, kO, aaf, aag, aah)
	a = m.M
	if cj == kO {
		er = gi
		es = af
		et = kO
		eu = aT
		goto B
	}
	aai = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cj)
	a = m.M
	aaj = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(aaj)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(cj)+64)) = kP
	Bm = *(*int32)(unsafe.Add(a, uint32(kP)))
	if 1073741823 < Bm {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(kP))) = Bm + 1
fT:
	*(*int32)(unsafe.Add(a, uint32(cj)+76)) = af
	gk = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gk {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = gk + 1
	if gk == 1073741823 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = gk
	if gk != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cj
	ej = Fn4403(m, aT, c+52, -2147483647)
	a = m.M
	Bn = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < Bn {
		goto cW
	}
	Bo = Bn + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = Bo
	if Bo != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
cW:
	Bp = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < Bp {
		goto cX
	}
	Bq = Bp + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = Bq
	if Bq != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
cX:
	if ej == 0 {
		goto cV
	}
	Br = m.G1
	aak = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[1])))
	aal = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[94])))
	aam = m.Env.PyDict_SetItem(m, aak, aal, ej)
	a = m.M
	if 0 <= aam {
		goto fU
	}
	bk = 575
	bl = 0
	bm = ej
	goto s
cY:
	el = Bc
	em = 0
	en = Bd
	goto F
fV:
	AW = 0
	AX = m.G1
	ZF = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[65])))
	ZG = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[63])))
	ZH = m.Env.PyDict_SetItem(m, aS, ZF, ZG)
	a = m.M
	if ZH < AW {
		gs = AW
		goto N
	}
	AY = 0
	AZ = m.G1
	ZI = *(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[66])))
	ZJ = *(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[63])))
	ZK = m.Env.PyDict_SetItem(m, aS, ZI, ZJ)
	a = m.M
	if ZK < AY {
		gs = AY
		goto N
	}
	A0 = 0
	A1 = m.G1
	ZL = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[67])))
	ZM = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[63])))
	ZN = m.Env.PyDict_SetItem(m, aS, ZL, ZM)
	a = m.M
	if ZN < A0 {
		gs = A0
		goto N
	}
	A2 = 0
	A3 = m.G1
	ZO = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[76])))
	ZP = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[97])))
	ZQ = m.Env.PyDict_SetItem(m, aS, ZO, ZP)
	a = m.M
	if ZQ < A2 {
		gs = A2
		goto N
	}
	kM = 0
	gg = m.G1
	ZR = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[94])))
	ZS = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[51])))
	ZT = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[1])))
	ZU = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[98])))
	ci = Fn4402(m, gg+722096, 8, ZR, kM, ZS, ZT, ZU)
	a = m.M
	if ci == kM {
		gs = kM
		goto N
	}
	ZV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ci)
	a = m.M
	ZW = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(ZW)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(ci)+64)) = kN
	A4 = *(*int32)(unsafe.Add(a, uint32(kN)))
	if 1073741823 < A4 {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(kN))) = A4 + 1
fW:
	*(*int32)(unsafe.Add(a, uint32(ci)+76)) = aS
	gh = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gh {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = gh + 1
	if gh == 1073741823 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = gh
	if gh != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ci
	ei = Fn4403(m, dq, c+52, -2147483647)
	a = m.M
	A5 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < A5 {
		goto cZ
	}
	A6 = A5 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = A6
	if A6 != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
cZ:
	A7 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < A7 {
		goto c0
	}
	A8 = A7 + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = A8
	if A8 != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
c0:
	if ei == 0 {
		goto cU
	}
	A9 = m.G1
	ZX = *(*int32)(unsafe.Add(a, uint32(A9)+uint32(_consts[1])))
	ZY = *(*int32)(unsafe.Add(a, uint32(A9)+uint32(_consts[94])))
	ZZ = m.Env.PyDict_SetItem(m, ZX, ZY, ei)
	a = m.M
	if 0 <= ZZ {
		goto fX
	}
	bk = 567
	bl = 0
	bm = ei
	goto s
fP:
	qO = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < qO {
		goto c1
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = qP
	if qP != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
c1:
	qQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < qQ {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = qQ + 1
fY:
	w = Fn4399(m, X)
	a = m.M
	if w == 0 {
		d2 = 0
		gZ = 121
		g0 = X
		g1 = d2
		g2 = d2
		g3 = d2
		g4 = d2
		g5 = d2
		g6 = d2
		g7 = X
		goto al
	}
	qR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < qR {
		goto c2
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = qS
	if qS != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
c2:
	qT = 0
	b2 = 121
	x = Fn4400(m, w)
	a = m.M
	if x == 0 {
		c0 = 0
		k = b2
		j = w
		l = X
		n = c0
		o = c0
		p = c0
		q = c0
		r = c0
		s = qT
		t = c0
		u = c0
		goto c
	}
	jE = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[99])))
	K1 = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[51])))
	K2 = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[100])))
	i = Fn4401(m, x, w, qU, qU, K1, K2)
	a = m.M
	if i == 0 {
		hQ = 0
		bP = b2
		bQ = w
		bR = X
		bS = hQ
		bT = hQ
		bU = hQ
		bV = hQ
		bW = qT
		bX = x
		goto u
	}
	if w == X {
		goto fZ
	}
	qV = 0
	K3 = m.G1
	K4 = m.Env.PyDict_SetItemString(m, i, K3+104743, X)
	a = m.M
	if K4 < qV {
		iq = b2
		ir = w
		is = X
		it = i
		iu = qV
		iv = x
		goto Z
	}
fZ:
	qW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < qW {
		goto c3
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = qX
	if qX != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
c3:
	bt = m.Env.PyDict_New(m)
	a = m.M
	if bt == 0 {
		ev = b2
		ew = 0
		goto A
	}
	qY = 0
	qZ = m.G1
	K5 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[53])))
	K6 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[54])))
	K7 = m.Env.PyDict_SetItem(m, bt, K5, K6)
	a = m.M
	if K7 < qY {
		iq = b2
		ir = w
		is = bt
		it = i
		iu = qY
		iv = x
		goto Z
	}
	K8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	K9 = m.G9
	La = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(La)+uint32(_consts[55])))
	if K8 != K9 {
		goto f0
	}
	Lb = m.Env.PyDict_SetItem(m, i, q0, bt)
	a = m.M
	q1 = Lb
f1:
	q2 = 0
	if q1 < q2 {
		iq = b2
		ir = w
		is = bt
		it = i
		iu = q2
		iv = x
		goto Z
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < q3 {
		goto c4
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = q4
	if q4 != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
c4:
	q5 = 0
	Ld = m.G1
	Le = *(*int32)(unsafe.Add(a, uint32(Ld)+uint32(_consts[34])))
	c1 = Fn4397(m, Le)
	a = m.M
	if c1 != 0 {
		goto f2
	}
	q6 = 0
	CN = 146
	CO = w
	CP = q6
	CQ = q6
	CR = i
	CS = q5
	CT = x
	goto cu
f0:
	Lc = m.Env.PyObject_SetItem(m, i, q0, bt)
	a = m.M
	q1 = Lc
	goto f1
f2:
	a1 = m.Env.PyDict_New(m)
	a = m.M
	if a1 == 0 {
		e4 = 0
		k = 146
		j = w
		l = e4
		n = e4
		o = e4
		p = e4
		q = c1
		r = i
		s = q5
		t = e4
		u = x
		goto c
	}
	q7 = 0
	Lf = m.G1
	Lg = *(*int32)(unsafe.Add(a, uint32(Lf)+uint32(_consts[56])))
	Lh = m.G61
	Li = m.Env.PyDict_SetItem(m, a1, Lg, Lh)
	a = m.M
	if Li < q7 {
		k7 = q7
		goto ar
	}
	jF = 0
	Lj = m.G1
	Lk = *(*int32)(unsafe.Add(a, uint32(Lj)+uint32(_consts[101])))
	Ll = m.G61
	Lm = m.Env.PyDict_SetItem(m, a1, Lk, Ll)
	a = m.M
	if Lm < jF {
		k7 = jF
		goto ar
	}
	L = m.Env.X_PyDict_NewPresized(m, int32(11))
	a = m.M
	if L == 0 {
		k7 = jF
		goto ar
	}
	q8 = 0
	q9 = m.G1
	Ln = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[57])))
	Lo = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[102])))
	Lp = m.Env.PyDict_SetItem(m, L, Ln, Lo)
	a = m.M
	if Lp < q8 {
		aB = q8
		goto g
	}
	ra = 0
	rb = m.G1
	Lq = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[59])))
	Lr = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[12])))
	Ls = m.Env.PyDict_SetItem(m, L, Lq, Lr)
	a = m.M
	if Ls < ra {
		aB = ra
		goto g
	}
	rc = 0
	rd = m.G1
	Lt = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[60])))
	Lu = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[61])))
	Lv = m.Env.PyDict_SetItem(m, L, Lt, Lu)
	a = m.M
	if Lv < rc {
		aB = rc
		goto g
	}
	re = 0
	rf = m.G1
	Lw = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[62])))
	Lx = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[63])))
	Ly = m.Env.PyDict_SetItem(m, L, Lw, Lx)
	a = m.M
	if Ly < re {
		aB = re
		goto g
	}
	rg = 0
	rh = m.G1
	Lz = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[64])))
	LA = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[63])))
	LB = m.Env.PyDict_SetItem(m, L, Lz, LA)
	a = m.M
	if LB < rg {
		aB = rg
		goto g
	}
	ri = 0
	rj = m.G1
	LC = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[65])))
	LD = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[63])))
	LE = m.Env.PyDict_SetItem(m, L, LC, LD)
	a = m.M
	if LE < ri {
		aB = ri
		goto g
	}
	rk = 0
	rl = m.G1
	LF = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[66])))
	LG = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[63])))
	LH = m.Env.PyDict_SetItem(m, L, LF, LG)
	a = m.M
	if LH < rk {
		aB = rk
		goto g
	}
	rm = 0
	rn = m.G1
	LI = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[67])))
	LJ = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[63])))
	LK = m.Env.PyDict_SetItem(m, L, LI, LJ)
	a = m.M
	if LK < rm {
		aB = rm
		goto g
	}
	ro = 0
	rp = m.G1
	LL = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[103])))
	LM = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[104])))
	LN = m.Env.PyDict_SetItem(m, L, LL, LM)
	a = m.M
	if LN < ro {
		aB = ro
		goto g
	}
	rq = 0
	rr = m.G1
	LO = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[56])))
	LP = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[63])))
	LQ = m.Env.PyDict_SetItem(m, L, LO, LP)
	a = m.M
	if LQ < rq {
		aB = rq
		goto g
	}
	rs = 0
	rt = m.G1
	LR = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[101])))
	LS = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[104])))
	LT = m.Env.PyDict_SetItem(m, L, LR, LS)
	a = m.M
	if LT < rs {
		aB = rs
		goto g
	}
	hR = 0
	e5 = m.G1
	LU = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[105])))
	LV = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[51])))
	LW = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[1])))
	LX = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[106])))
	bu = Fn4402(m, e5+721552, hR, LU, hR, LV, LW, LX)
	a = m.M
	if bu == hR {
		aB = hR
		goto g
	}
	LY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bu)
	a = m.M
	LZ = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(LZ)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(bu)+64)) = jG
	ru = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < ru {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(jG))) = ru + 1
f3:
	*(*int32)(unsafe.Add(a, uint32(bu)+68)) = a1
	rv = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < rv {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = rv + 1
f4:
	*(*int32)(unsafe.Add(a, uint32(bu)+76)) = L
	rw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < rw {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = rw + 1
f5:
	rx = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < rx {
		goto c5
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ry
	if ry != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
c5:
	rz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < rz {
		goto c6
	}
	rA = rz + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = rA
	if rA != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
c6:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bu
	c2 = Fn4403(m, c1, c+52, -2147483647)
	a = m.M
	rB = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < rB {
		goto c7
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = rC
	if rC != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
c7:
	rD = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < rD {
		goto c8
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = rE
	if rE != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
c8:
	if c2 == 0 {
		ev = 146
		ew = 0
		goto A
	}
	L0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	L3 = m.G9
	L5 = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(L5)+uint32(_consts[71])))
	if L0 != L3 {
		goto f6
	}
	L7 = m.Env.PyDict_SetItem(m, i, rF, c2)
	a = m.M
	rG = L7
f7:
	if 0 <= rG {
		goto f8
	}
	d3 = 0
	k = 146
	j = w
	l = c2
	n = d3
	o = d3
	p = d3
	q = d3
	r = i
	s = d3
	t = d3
	u = x
	goto c
f6:
	Ma = m.Env.PyObject_SetItem(m, i, rF, c2)
	a = m.M
	rG = Ma
	goto f7
f8:
	rH = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < rH {
		goto c9
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = rI
	if rI != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
c9:
	rJ = 0
	Mb = m.G1
	Mc = *(*int32)(unsafe.Add(a, uint32(Mb)+uint32(_consts[34])))
	b3 = Fn4397(m, Mc)
	a = m.M
	if b3 != 0 {
		goto f9
	}
	rK = 0
	tR = 161
	tS = w
	tT = rK
	tU = rK
	tV = i
	tW = rJ
	tX = x
ga:
	tY = 0
	A = tR
	B = tS
	C = tT
	D = tY
	E = tU
	F = tV
	G = tW
	H = tY
	I = tX
	goto d
gb:
	by = m.Env.PyDict_New(m)
	a = m.M
	if by != 0 {
		goto gc
	}
	gA = fd
	gB = 0
	gC = h0
	gD = c6
	goto L
f9:
	aH = m.Env.PyDict_New(m)
	a = m.M
	if aH == 0 {
		gF = 161
		gG = w
		gH = i
		gI = rJ
		gJ = b3
		gK = x
		goto J
	}
	rL = 0
	Md = m.G1
	Me = *(*int32)(unsafe.Add(a, uint32(Md)+uint32(_consts[56])))
	Mf = m.G61
	Mg = m.Env.PyDict_SetItem(m, aH, Me, Mf)
	a = m.M
	if Mg < rL {
		k6 = rL
		goto as
	}
	jH = 0
	Mh = m.G1
	Mi = *(*int32)(unsafe.Add(a, uint32(Mh)+uint32(_consts[101])))
	Mj = m.G61
	Mk = m.Env.PyDict_SetItem(m, aH, Mi, Mj)
	a = m.M
	if Mk < jH {
		k6 = jH
		goto as
	}
	N = m.Env.X_PyDict_NewPresized(m, int32(11))
	a = m.M
	if N == 0 {
		k6 = jH
		goto as
	}
	rM = 0
	rN = m.G1
	Ml = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[57])))
	Mm = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[108])))
	Mn = m.Env.PyDict_SetItem(m, N, Ml, Mm)
	a = m.M
	if Mn < rM {
		aA = rM
		goto h
	}
	rO = 0
	rP = m.G1
	Mo = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[59])))
	Mp = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[13])))
	Mq = m.Env.PyDict_SetItem(m, N, Mo, Mp)
	a = m.M
	if Mq < rO {
		aA = rO
		goto h
	}
	rQ = 0
	rR = m.G1
	Mr = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[60])))
	Ms = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[61])))
	Mt = m.Env.PyDict_SetItem(m, N, Mr, Ms)
	a = m.M
	if Mt < rQ {
		aA = rQ
		goto h
	}
	rS = 0
	rT = m.G1
	Mu = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[62])))
	Mv = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[63])))
	Mw = m.Env.PyDict_SetItem(m, N, Mu, Mv)
	a = m.M
	if Mw < rS {
		aA = rS
		goto h
	}
	rU = 0
	rV = m.G1
	Mx = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[64])))
	My = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[63])))
	Mz = m.Env.PyDict_SetItem(m, N, Mx, My)
	a = m.M
	if Mz < rU {
		aA = rU
		goto h
	}
	rW = 0
	rX = m.G1
	MA = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[65])))
	MB = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[63])))
	MC = m.Env.PyDict_SetItem(m, N, MA, MB)
	a = m.M
	if MC < rW {
		aA = rW
		goto h
	}
	rY = 0
	rZ = m.G1
	MD = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[66])))
	ME = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[63])))
	MF = m.Env.PyDict_SetItem(m, N, MD, ME)
	a = m.M
	if MF < rY {
		aA = rY
		goto h
	}
	r0 = 0
	r1 = m.G1
	MG = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[67])))
	MH = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[63])))
	MI = m.Env.PyDict_SetItem(m, N, MG, MH)
	a = m.M
	if MI < r0 {
		aA = r0
		goto h
	}
	r2 = 0
	r3 = m.G1
	MJ = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[103])))
	MK = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[104])))
	ML = m.Env.PyDict_SetItem(m, N, MJ, MK)
	a = m.M
	if ML < r2 {
		aA = r2
		goto h
	}
	r4 = 0
	r5 = m.G1
	MM = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[56])))
	MN = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[63])))
	MO = m.Env.PyDict_SetItem(m, N, MM, MN)
	a = m.M
	if MO < r4 {
		aA = r4
		goto h
	}
	r6 = 0
	r7 = m.G1
	MP = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[101])))
	MQ = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[104])))
	MR = m.Env.PyDict_SetItem(m, N, MP, MQ)
	a = m.M
	if MR < r6 {
		aA = r6
		goto h
	}
	hS = 0
	e6 = m.G1
	MS = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[105])))
	MT = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[51])))
	MU = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[1])))
	MV = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[109])))
	bv = Fn4402(m, e6+721568, hS, MS, hS, MT, MU, MV)
	a = m.M
	if bv == hS {
		aA = hS
		goto h
	}
	MW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bv)
	a = m.M
	MX = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(MX)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(bv)+64)) = jI
	r8 = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < r8 {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(jI))) = r8 + 1
gd:
	*(*int32)(unsafe.Add(a, uint32(bv)+68)) = aH
	r9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < r9 {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = r9 + 1
ge:
	*(*int32)(unsafe.Add(a, uint32(bv)+76)) = N
	sa = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < sa {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = sa + 1
gf:
	sb = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < sb {
		goto da
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = sc
	if sc != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
da:
	sd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < sd {
		goto db
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = se
	if se != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
db:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bv
	c3 = Fn4403(m, b3, c+52, -2147483647)
	a = m.M
	sf = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < sf {
		goto dc
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = sg
	if sg != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
dc:
	sh = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < sh {
		goto dd
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = si
	if si != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
dd:
	if c3 == 0 {
		ev = 161
		ew = 0
		goto A
	}
	MY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	MZ = m.G9
	M0 = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(M0)+uint32(_consts[71])))
	if MY != MZ {
		goto gg
	}
	M1 = m.Env.PyDict_SetItem(m, i, sj, c3)
	a = m.M
	sk = M1
gh:
	if 0 <= sk {
		goto gi
	}
	d4 = 0
	k = 161
	j = w
	l = c3
	n = d4
	o = d4
	p = d4
	q = d4
	r = i
	s = d4
	t = d4
	u = x
	goto c
gg:
	M2 = m.Env.PyObject_SetItem(m, i, sj, c3)
	a = m.M
	sk = M2
	goto gh
gi:
	sl = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < sl {
		goto de
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = sm
	if sm != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
de:
	aI = m.Env.PyDict_New(m)
	a = m.M
	if aI == 0 {
		ev = 177
		ew = 0
		goto A
	}
	sn = 0
	M3 = m.G1
	M4 = *(*int32)(unsafe.Add(a, uint32(M3)+uint32(_consts[56])))
	M5 = m.G5
	M6 = m.Env.PyDict_SetItem(m, aI, M4, M5)
	a = m.M
	if M6 < sn {
		k5 = sn
		goto at
	}
	jJ = 0
	M7 = m.G1
	M8 = *(*int32)(unsafe.Add(a, uint32(M7)+uint32(_consts[101])))
	M9 = m.G31
	Na = m.Env.PyDict_SetItem(m, aI, M8, M9)
	a = m.M
	if Na < jJ {
		k5 = jJ
		goto at
	}
	O = m.Env.X_PyDict_NewPresized(m, int32(11))
	a = m.M
	if O == 0 {
		k5 = jJ
		goto at
	}
	so = 0
	sp = m.G1
	Nb = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[59])))
	Nc = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[110])))
	Nd = m.Env.PyDict_SetItem(m, O, Nb, Nc)
	a = m.M
	if Nd < so {
		az = so
		goto i
	}
	sq = 0
	sr = m.G1
	Ne = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[60])))
	Nf = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[61])))
	Ng = m.Env.PyDict_SetItem(m, O, Ne, Nf)
	a = m.M
	if Ng < sq {
		az = sq
		goto i
	}
	ss = 0
	st = m.G1
	Nh = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[62])))
	Ni = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[63])))
	Nj = m.Env.PyDict_SetItem(m, O, Nh, Ni)
	a = m.M
	if Nj < ss {
		az = ss
		goto i
	}
	su = 0
	sv = m.G1
	Nk = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[64])))
	Nl = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[63])))
	Nm = m.Env.PyDict_SetItem(m, O, Nk, Nl)
	a = m.M
	if Nm < su {
		az = su
		goto i
	}
	sw = 0
	sx = m.G1
	Nn = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[65])))
	No = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[63])))
	Np = m.Env.PyDict_SetItem(m, O, Nn, No)
	a = m.M
	if Np < sw {
		az = sw
		goto i
	}
	sy = 0
	sz = m.G1
	Nq = *(*int32)(unsafe.Add(a, uint32(sz)+uint32(_consts[66])))
	Nr = *(*int32)(unsafe.Add(a, uint32(sz)+uint32(_consts[63])))
	Ns = m.Env.PyDict_SetItem(m, O, Nq, Nr)
	a = m.M
	if Ns < sy {
		az = sy
		goto i
	}
	sA = 0
	sB = m.G1
	Nt = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[67])))
	Nu = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[63])))
	Nv = m.Env.PyDict_SetItem(m, O, Nt, Nu)
	a = m.M
	if Nv < sA {
		az = sA
		goto i
	}
	sC = 0
	sD = m.G1
	Nw = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[103])))
	Nx = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[104])))
	Ny = m.Env.PyDict_SetItem(m, O, Nw, Nx)
	a = m.M
	if Ny < sC {
		az = sC
		goto i
	}
	sE = 0
	sF = m.G1
	Nz = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[56])))
	NA = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[63])))
	NB = m.Env.PyDict_SetItem(m, O, Nz, NA)
	a = m.M
	if NB < sE {
		az = sE
		goto i
	}
	sG = 0
	sH = m.G1
	NC = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[101])))
	ND = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[104])))
	NE = m.Env.PyDict_SetItem(m, O, NC, ND)
	a = m.M
	if NE < sG {
		az = sG
		goto i
	}
	sI = 0
	sJ = m.G1
	NF = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[76])))
	NG = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[77])))
	NH = m.Env.PyDict_SetItem(m, O, NF, NG)
	a = m.M
	if NH < sI {
		az = sI
		goto i
	}
	hT = 0
	e7 = m.G1
	NI = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[105])))
	NJ = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[51])))
	NK = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[1])))
	NL = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[111])))
	aJ = Fn4402(m, e7+721584, hT, NI, hT, NJ, NK, NL)
	a = m.M
	if aJ == hT {
		az = hT
		goto i
	}
	NM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	NN = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(NN)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(aJ)+64)) = jK
	sK = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < sK {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(jK))) = sK + 1
gj:
	*(*int32)(unsafe.Add(a, uint32(aJ)+68)) = aI
	sL = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < sL {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = sL + 1
gk:
	*(*int32)(unsafe.Add(a, uint32(aJ)+76)) = O
	sM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < sM {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = sM + 1
gl:
	sN = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < sN {
		goto df
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = sO
	if sO != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
df:
	sP = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < sP {
		goto dg
	}
	sQ = sP + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = sQ
	if sQ != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
dg:
	NO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	NP = m.G9
	NQ = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(NQ)+uint32(_consts[71])))
	if NO != NP {
		goto gm
	}
	NR = m.Env.PyDict_SetItem(m, i, sR, aJ)
	a = m.M
	sS = NR
gn:
	if 0 <= sS {
		goto gp
	}
	hU = 0
	A = 177
	B = w
	C = hU
	D = hU
	E = hU
	F = i
	G = aJ
	H = hU
	I = x
	goto d
gm:
	NS = m.Env.PyObject_SetItem(m, i, sR, aJ)
	a = m.M
	sS = NS
	goto gn
gp:
	sT = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < sT {
		goto dh
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = sU
	if sU != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
dh:
	b4 = m.Env.PyDict_New(m)
	a = m.M
	if b4 == 0 {
		ev = 205
		ew = 0
		goto A
	}
	sV = 0
	sW = m.G1
	NT = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[76])))
	NU = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[54])))
	NV = m.Env.PyDict_SetItem(m, b4, NT, NU)
	a = m.M
	if NV < sV {
		CY = sV
		goto cr
	}
	jL = 0
	e8 = m.G1
	NW = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[113])))
	NX = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[51])))
	NY = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[1])))
	NZ = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[114])))
	bw = Fn4402(m, e8+721600, 8, NW, jL, NX, NY, NZ)
	a = m.M
	if bw == jL {
		CY = jL
		goto cr
	}
	N0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bw)+76)) = b4
	e9 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < e9 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = e9 + 1
	if e9 == 1073741823 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = e9
	if e9 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
aB:
	N1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	N2 = m.G9
	N3 = m.G1
	sX = *(*int32)(unsafe.Add(a, uint32(N3)+uint32(_consts[82])))
	if N1 != N2 {
		goto gq
	}
	N4 = m.Env.PyDict_SetItem(m, i, sX, bw)
	a = m.M
	sY = N4
gr:
	if 0 <= sY {
		goto gs
	}
	hV = 0
	A = 205
	B = w
	C = hV
	D = hV
	E = hV
	F = i
	G = hV
	H = bw
	I = x
	goto d
gq:
	N5 = m.Env.PyObject_SetItem(m, i, sX, bw)
	a = m.M
	sY = N5
	goto gr
gs:
	sZ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < sZ {
		goto di
	}
	s0 = sZ + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = s0
	if s0 != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
di:
	aK = m.Env.PyDict_New(m)
	a = m.M
	if aK == 0 {
		ev = 212
		ew = 0
		goto A
	}
	s1 = 0
	s2 = m.G1
	N6 = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[83])))
	N7 = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[84])))
	N8 = m.Env.PyDict_SetItem(m, aK, N6, N7)
	a = m.M
	if N8 < s1 {
		gE = s1
		goto K
	}
	s3 = 0
	s4 = m.G1
	N9 = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[85])))
	Oa = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[86])))
	Ob = m.Env.PyDict_SetItem(m, aK, N9, Oa)
	a = m.M
	if Ob < s3 {
		gE = s3
		goto K
	}
	s5 = 0
	s6 = m.G1
	Oc = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[87])))
	Od = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[88])))
	Oe = m.Env.PyDict_SetItem(m, aK, Oc, Od)
	a = m.M
	if Oe < s5 {
		gE = s5
		goto K
	}
	s7 = 0
	s8 = m.G1
	Of = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[76])))
	Og = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[77])))
	Oh = m.Env.PyDict_SetItem(m, aK, Of, Og)
	a = m.M
	if Oh < s7 {
		gE = s7
		goto K
	}
	jM = 0
	fa = m.G1
	Oi = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[115])))
	Oj = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[51])))
	Ok = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[1])))
	Ol = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[116])))
	bx = Fn4402(m, fa+721616, 8, Oi, jM, Oj, Ok, Ol)
	a = m.M
	if bx == jM {
		gE = jM
		goto K
	}
	Om = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+76)) = aK
	fb = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fb {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = fb + 1
	if fb == 1073741823 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = fb
	if fb != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aC:
	On = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Oo = m.G9
	Op = m.G1
	s9 = *(*int32)(unsafe.Add(a, uint32(Op)+uint32(_consts[91])))
	if On != Oo {
		goto gt
	}
	Oq = m.Env.PyDict_SetItem(m, i, s9, bx)
	a = m.M
	ta = Oq
gu:
	if 0 <= ta {
		goto gv
	}
	hW = 0
	A = 212
	B = w
	C = hW
	D = hW
	E = hW
	F = i
	G = bx
	H = hW
	I = x
	goto d
gt:
	Or = m.Env.PyObject_SetItem(m, i, s9, bx)
	a = m.M
	ta = Or
	goto gu
gv:
	tb = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < tb {
		goto dj
	}
	tc = tb + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = tc
	if tc != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
dj:
	Os = m.G1
	Ot = *(*int32)(unsafe.Add(a, uint32(Os)+uint32(_consts[99])))
	c4 = Fn4404(m, x, Ot, w, i)
	a = m.M
	if c4 == 0 {
		td = 0
		Dx = b2
		Dy = td
		Dz = td
		goto cm
	}
	Ou = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c4)
	a = m.M
	te = m.G1
	Ov = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[1])))
	Ow = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[99])))
	Ox = m.Env.PyDict_SetItem(m, Ov, Ow, c4)
	a = m.M
	if !(0 <= Ox) {
		hX = 0
		A = b2
		B = w
		C = hX
		D = hX
		E = hX
		F = i
		G = c4
		H = hX
		I = x
		goto d
	}
	tf = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < tf {
		goto dk
	}
	tg = tf + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = tg
	if tg != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
dk:
	th = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < th {
		goto dl
	}
	ti = th + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ti
	if ti != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
dl:
	tj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < tj {
		goto dm
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = tk
	if tk != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
dm:
	tl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < tl {
		goto dn
	}
	tm = tl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = tm
	if tm != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
dn:
	Oy = m.G1
	Oz = *(*int32)(unsafe.Add(a, uint32(Oy)+uint32(_consts[40])))
	c5 = Fn4397(m, Oz)
	a = m.M
	if c5 == 0 {
		g = 1
		h = 221
		goto a
	}
	tn = 0
	to = 221
	OA = m.G1
	OB = *(*int32)(unsafe.Add(a, uint32(OA)+uint32(_consts[36])))
	d5 = Fn4397(m, OB)
	a = m.M
	if d5 == 0 {
		d6 = 0
		A = to
		B = c5
		C = d6
		D = d6
		E = d6
		F = d6
		G = tn
		H = d6
		I = d6
		goto d
	}
	d7 = Fn4398(m, c5, d5)
	a = m.M
	if d7 == 0 {
		fc = 0
		A = to
		B = c5
		C = fc
		D = fc
		E = fc
		F = fc
		G = tn
		H = fc
		I = d5
		goto d
	}
	tp = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < tp {
		goto do
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = tq
	if tq != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
do:
	tr = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < tr {
		goto dp
	}
	ts = tr + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = ts
	if ts != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
dp:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d7
	ab = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if ab == 0 {
		jN = 0
		iN = 221
		iO = jN
		iP = jN
		iQ = jN
		iR = d7
		goto bc
	}
	tt = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < tt {
		goto dq
	}
	tu = tt + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = tu
	if tu != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
dq:
	tv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < tv {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = tv + 1
gw:
	e = Fn4399(m, ab)
	a = m.M
	if e == 0 {
		tw = 0
		AR = 221
		AS = ab
		AT = tw
		AU = tw
		AV = ab
		goto fR
	}
	tx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < tx {
		goto dr
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ty
	if ty != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
dr:
	f = Fn4400(m, e)
	a = m.M
	if f != 0 {
		goto gx
	}
	hY = 0
	tA = 221
	tB = hY
	tC = hY
	tD = hY
	tE = hY
gy:
	A = tA
	B = e
	C = tB
	D = tC
	E = tD
	F = tE
	G = 0
	H = 0
	I = ab
	goto d
gz:
	if e == ab {
		goto gA
	}
	tF = 0
	OE = m.G1
	OF = m.Env.PyDict_SetItemString(m, b, OE+104743, ab)
	a = m.M
	if OF < tF {
		CW = tF
		CX = ab
		goto cs
	}
gA:
	tG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < tG {
		goto ds
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = tH
	if tH != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ds:
	jQ = 0
	d = m.Env.PyList_New(m, jQ)
	a = m.M
	if d != 0 {
		goto gB
	}
	hZ = 0
	A = 221
	B = e
	C = hZ
	D = hZ
	E = hZ
	F = f
	G = b
	H = jQ
	I = hZ
	goto d
gx:
	jO = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[117])))
	OC = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[51])))
	OD = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[118])))
	b = Fn4401(m, f, e, tz, tz, OC, OD)
	a = m.M
	if b != 0 {
		goto gz
	}
	jP = 0
	tA = 221
	tB = jP
	tC = jP
	tD = jP
	tE = f
	goto gy
gB:
	b5 = m.Env.PyDict_New(m)
	a = m.M
	if b5 == 0 {
		CW = jQ
		CX = d
		goto cs
	}
	tI = 0
	tJ = m.G1
	OG = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[119])))
	OH = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[104])))
	OI = m.Env.PyDict_SetItem(m, b5, OG, OH)
	a = m.M
	if OI < tI {
		CV = tI
		goto ct
	}
	OJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	OK = m.G9
	OL = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(OL)+uint32(_consts[55])))
	if OJ != OK {
		goto gC
	}
	OM = m.Env.PyDict_SetItem(m, b, tK, b5)
	a = m.M
	tL = OM
gD:
	tM = 0
	if tL < tM {
		CV = tM
		goto ct
	}
	tN = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < tN {
		goto dt
	}
	tO = tN + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = tO
	if tO != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
dt:
	OO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	OP = m.G9
	OQ = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(OQ)+uint32(_consts[119])))
	if OO != OP {
		goto gE
	}
	OR = m.G30
	OS = m.Env.PyDict_SetItem(m, b, tP, OR)
	a = m.M
	tQ = OS
gF:
	h0 = 0
	if h0 <= tQ {
		goto gG
	}
	k3 = 241
	k4 = h0
	goto au
gC:
	ON = m.Env.PyObject_SetItem(m, b, tK, b5)
	a = m.M
	tL = ON
	goto gD
gE:
	OT = m.G30
	OU = m.Env.PyObject_SetItem(m, b, tP, OT)
	a = m.M
	tQ = OU
	goto gF
gG:
	fd = 243
	OV = m.G1
	OW = *(*int32)(unsafe.Add(a, uint32(OV)+uint32(_consts[34])))
	c6 = Fn4397(m, OW)
	a = m.M
	if c6 != 0 {
		goto gb
	}
	tR = fd
	tS = e
	tT = 0
	tU = h0
	tV = f
	tW = b
	tX = d
	goto ga
gc:
	tZ = 0
	OX = m.G1
	OY = *(*int32)(unsafe.Add(a, uint32(OX)+uint32(_consts[56])))
	OZ = m.G61
	O0 = m.Env.PyDict_SetItem(m, by, OY, OZ)
	a = m.M
	if O0 < tZ {
		goto cx
	}
	R = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if R == 0 {
		goto cx
	}
	t0 = 0
	t1 = m.G1
	O1 = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[57])))
	O2 = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[120])))
	O3 = m.Env.PyDict_SetItem(m, R, O1, O2)
	a = m.M
	if O3 < t0 {
		aW = t0
		goto l
	}
	t2 = 0
	t3 = m.G1
	O4 = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[121])))
	O5 = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[61])))
	O6 = m.Env.PyDict_SetItem(m, R, O4, O5)
	a = m.M
	if O6 < t2 {
		aW = t2
		goto l
	}
	t4 = 0
	t5 = m.G1
	O7 = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[59])))
	O8 = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[12])))
	O9 = m.Env.PyDict_SetItem(m, R, O7, O8)
	a = m.M
	if O9 < t4 {
		aW = t4
		goto l
	}
	t6 = 0
	t7 = m.G1
	Pa = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[60])))
	Pb = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[61])))
	Pc = m.Env.PyDict_SetItem(m, R, Pa, Pb)
	a = m.M
	if Pc < t6 {
		aW = t6
		goto l
	}
	t8 = 0
	t9 = m.G1
	Pd = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[62])))
	Pe = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[63])))
	Pf = m.Env.PyDict_SetItem(m, R, Pd, Pe)
	a = m.M
	if Pf < t8 {
		aW = t8
		goto l
	}
	ua = 0
	ub = m.G1
	Pg = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[64])))
	Ph = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[63])))
	Pi = m.Env.PyDict_SetItem(m, R, Pg, Ph)
	a = m.M
	if Pi < ua {
		aW = ua
		goto l
	}
	uc = 0
	ud = m.G1
	Pj = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[65])))
	Pk = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[63])))
	Pl = m.Env.PyDict_SetItem(m, R, Pj, Pk)
	a = m.M
	if Pl < uc {
		aW = uc
		goto l
	}
	ue = 0
	uf = m.G1
	Pm = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[66])))
	Pn = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[63])))
	Po = m.Env.PyDict_SetItem(m, R, Pm, Pn)
	a = m.M
	if Po < ue {
		aW = ue
		goto l
	}
	ug = 0
	uh = m.G1
	Pp = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[67])))
	Pq = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[63])))
	Pr = m.Env.PyDict_SetItem(m, R, Pp, Pq)
	a = m.M
	if Pr < ug {
		aW = ug
		goto l
	}
	ui = 0
	uj = m.G1
	Ps = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[56])))
	Pt = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[63])))
	Pu = m.Env.PyDict_SetItem(m, R, Ps, Pt)
	a = m.M
	if Pu < ui {
		aW = ui
		goto l
	}
	h1 = 0
	fe = m.G1
	Pv = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[122])))
	Pw = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[51])))
	Px = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[1])))
	Py = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[123])))
	bz = Fn4402(m, fe+721632, h1, Pv, h1, Pw, Px, Py)
	a = m.M
	if bz == h1 {
		aW = h1
		goto l
	}
	Pz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bz)
	a = m.M
	PA = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(PA)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(bz)+64)) = jR
	uk = *(*int32)(unsafe.Add(a, uint32(jR)))
	if 1073741823 < uk {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(jR))) = uk + 1
gH:
	*(*int32)(unsafe.Add(a, uint32(bz)+68)) = by
	ul = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ul {
		goto gI
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ul + 1
gI:
	*(*int32)(unsafe.Add(a, uint32(bz)+76)) = R
	um = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < um {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = um + 1
gJ:
	un = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < un {
		goto du
	}
	uo = un + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = uo
	if uo != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
du:
	up = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < up {
		goto dv
	}
	uq = up + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = uq
	if uq != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
dv:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bz
	c7 = Fn4403(m, c6, c+52, -2147483647)
	a = m.M
	ur = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ur {
		goto dw
	}
	us = ur + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = us
	if us != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
dw:
	ut = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < ut {
		goto dx
	}
	uu = ut + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = uu
	if uu != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
dx:
	if c7 == 0 {
		z = fd
		goto e
	}
	PB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	PC = m.G9
	PD = m.G1
	uv = *(*int32)(unsafe.Add(a, uint32(PD)+uint32(_consts[71])))
	if PB != PC {
		goto gK
	}
	PE = m.Env.PyDict_SetItem(m, b, uv, c7)
	a = m.M
	uw = PE
gL:
	if 0 <= uw {
		goto gM
	}
	jS = 0
	A = fd
	B = e
	C = jS
	D = jS
	E = jS
	F = f
	G = b
	H = c7
	I = d
	goto d
gK:
	PF = m.Env.PyObject_SetItem(m, b, uv, c7)
	a = m.M
	uw = PF
	goto gL
gM:
	ux = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < ux {
		goto dy
	}
	uy = ux + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = uy
	if uy != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
dy:
	jT = 0
	c8 = 257
	PG = m.G1
	PH = *(*int32)(unsafe.Add(a, uint32(PG)+uint32(_consts[34])))
	bA = Fn4397(m, PH)
	a = m.M
	if bA == jT {
		gF = c8
		gG = e
		gH = f
		gI = b
		gJ = jT
		gK = d
		goto J
	}
	aL = m.Env.PyDict_New(m)
	a = m.M
	if aL == 0 {
		CZ = c8
		C0 = e
		C1 = bA
		C2 = f
		C3 = b
		C4 = jT
		C5 = d
		goto cq
	}
	uz = 0
	PI = m.G1
	PJ = *(*int32)(unsafe.Add(a, uint32(PI)+uint32(_consts[56])))
	PK = m.G61
	PL = m.Env.PyDict_SetItem(m, aL, PJ, PK)
	a = m.M
	if PL < uz {
		goto cy
	}
	P = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if P == 0 {
		goto cy
	}
	uA = 0
	uB = m.G1
	PM = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[57])))
	PN = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[124])))
	PO = m.Env.PyDict_SetItem(m, P, PM, PN)
	a = m.M
	if PO < uA {
		io = uA
		goto aa
	}
	uC = 0
	uD = m.G1
	PP = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[121])))
	PQ = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[61])))
	PR = m.Env.PyDict_SetItem(m, P, PP, PQ)
	a = m.M
	if PR < uC {
		io = uC
		goto aa
	}
	uE = 0
	uF = m.G1
	PS = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[59])))
	PT = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[13])))
	PU = m.Env.PyDict_SetItem(m, P, PS, PT)
	a = m.M
	if PU < uE {
		io = uE
		goto aa
	}
	uG = 0
	uH = m.G1
	PV = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[60])))
	PW = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[61])))
	PX = m.Env.PyDict_SetItem(m, P, PV, PW)
	a = m.M
	if PX < uG {
		io = uG
		goto aa
	}
	uI = 0
	uJ = m.G1
	PY = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[62])))
	PZ = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[63])))
	P0 = m.Env.PyDict_SetItem(m, P, PY, PZ)
	a = m.M
	if P0 < uI {
		dr = uI
		goto x
	}
	uK = 0
	uL = m.G1
	P1 = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[64])))
	P2 = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[63])))
	P3 = m.Env.PyDict_SetItem(m, P, P1, P2)
	a = m.M
	if P3 < uK {
		dr = uK
		goto x
	}
	uM = 0
	uN = m.G1
	P4 = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[65])))
	P5 = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[63])))
	P6 = m.Env.PyDict_SetItem(m, P, P4, P5)
	a = m.M
	if P6 < uM {
		dr = uM
		goto x
	}
	uO = 0
	uP = m.G1
	P7 = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[66])))
	P8 = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[63])))
	P9 = m.Env.PyDict_SetItem(m, P, P7, P8)
	a = m.M
	if P9 < uO {
		dr = uO
		goto x
	}
	uQ = 0
	uR = m.G1
	Qa = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[67])))
	Qb = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[63])))
	Qc = m.Env.PyDict_SetItem(m, P, Qa, Qb)
	a = m.M
	if Qc < uQ {
		dr = uQ
		goto x
	}
	uS = 0
	uT = m.G1
	Qd = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[56])))
	Qe = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[63])))
	Qf = m.Env.PyDict_SetItem(m, P, Qd, Qe)
	a = m.M
	if Qf < uS {
		dr = uS
		goto x
	}
	h2 = 0
	ff = m.G1
	Qg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[122])))
	Qh = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[51])))
	Qi = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[1])))
	Qj = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[125])))
	bB = Fn4402(m, ff+721648, h2, Qg, h2, Qh, Qi, Qj)
	a = m.M
	if bB == h2 {
		dr = h2
		goto x
	}
	Qk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bB)
	a = m.M
	Ql = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(Ql)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(bB)+64)) = jU
	uU = *(*int32)(unsafe.Add(a, uint32(jU)))
	if 1073741823 < uU {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(jU))) = uU + 1
gN:
	*(*int32)(unsafe.Add(a, uint32(bB)+68)) = aL
	uV = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < uV {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = uV + 1
gO:
	*(*int32)(unsafe.Add(a, uint32(bB)+76)) = P
	uW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < uW {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = uW + 1
gP:
	uX = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < uX {
		goto dz
	}
	uY = uX + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = uY
	if uY != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
dz:
	uZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < uZ {
		goto dA
	}
	u0 = uZ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = u0
	if u0 != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
dA:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bB
	c9 = Fn4403(m, bA, c+52, -2147483647)
	a = m.M
	u1 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < u1 {
		goto dB
	}
	u2 = u1 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = u2
	if u2 != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
dB:
	u3 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < u3 {
		goto dC
	}
	u4 = u3 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = u4
	if u4 != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
dC:
	if c9 == 0 {
		z = c8
		goto e
	}
	Qm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Qn = m.G9
	Qo = m.G1
	u5 = *(*int32)(unsafe.Add(a, uint32(Qo)+uint32(_consts[71])))
	if Qm != Qn {
		goto gQ
	}
	Qp = m.Env.PyDict_SetItem(m, b, u5, c9)
	a = m.M
	u6 = Qp
gR:
	if 0 <= u6 {
		goto gS
	}
	jV = 0
	A = c8
	B = e
	C = jV
	D = jV
	E = jV
	F = f
	G = b
	H = c9
	I = d
	goto d
gQ:
	Qq = m.Env.PyObject_SetItem(m, b, u5, c9)
	a = m.M
	u6 = Qq
	goto gR
gS:
	u7 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < u7 {
		goto dD
	}
	u8 = u7 + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = u8
	if u8 != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
dD:
	jW = 272
	bC = m.Env.PyDict_New(m)
	a = m.M
	if bC == 0 {
		z = jW
		goto e
	}
	u9 = 0
	Qr = m.G1
	Qs = *(*int32)(unsafe.Add(a, uint32(Qr)+uint32(_consts[56])))
	Qt = m.G5
	Qu = m.Env.PyDict_SetItem(m, bC, Qs, Qt)
	a = m.M
	if Qu < u9 {
		goto cB
	}
	S = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if S == 0 {
		goto cB
	}
	va = 0
	vb = m.G1
	Qv = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[121])))
	Qw = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[61])))
	Qx = m.Env.PyDict_SetItem(m, S, Qv, Qw)
	a = m.M
	if Qx < va {
		aV = va
		goto m
	}
	vc = 0
	vd = m.G1
	Qy = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[59])))
	Qz = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[110])))
	QA = m.Env.PyDict_SetItem(m, S, Qy, Qz)
	a = m.M
	if QA < vc {
		aV = vc
		goto m
	}
	ve = 0
	vf = m.G1
	QB = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[60])))
	QC = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[61])))
	QD = m.Env.PyDict_SetItem(m, S, QB, QC)
	a = m.M
	if QD < ve {
		aV = ve
		goto m
	}
	vg = 0
	vh = m.G1
	QE = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[62])))
	QF = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[63])))
	QG = m.Env.PyDict_SetItem(m, S, QE, QF)
	a = m.M
	if QG < vg {
		aV = vg
		goto m
	}
	vi = 0
	vj = m.G1
	QH = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[64])))
	QI = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[63])))
	QJ = m.Env.PyDict_SetItem(m, S, QH, QI)
	a = m.M
	if QJ < vi {
		aV = vi
		goto m
	}
	vk = 0
	vl = m.G1
	QK = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[65])))
	QL = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[63])))
	QM = m.Env.PyDict_SetItem(m, S, QK, QL)
	a = m.M
	if QM < vk {
		aV = vk
		goto m
	}
	vm = 0
	vn = m.G1
	QN = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[66])))
	QO = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[63])))
	QP = m.Env.PyDict_SetItem(m, S, QN, QO)
	a = m.M
	if QP < vm {
		aV = vm
		goto m
	}
	vo = 0
	vp = m.G1
	QQ = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[67])))
	QR = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[63])))
	QS = m.Env.PyDict_SetItem(m, S, QQ, QR)
	a = m.M
	if QS < vo {
		aV = vo
		goto m
	}
	vq = 0
	vr = m.G1
	QT = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[56])))
	QU = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[63])))
	QV = m.Env.PyDict_SetItem(m, S, QT, QU)
	a = m.M
	if QV < vq {
		aV = vq
		goto m
	}
	vs = 0
	vt = m.G1
	QW = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[76])))
	QX = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[77])))
	QY = m.Env.PyDict_SetItem(m, S, QW, QX)
	a = m.M
	if QY < vs {
		aV = vs
		goto m
	}
	h3 = 0
	fg = m.G1
	QZ = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[122])))
	Q0 = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[51])))
	Q1 = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[1])))
	Q2 = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[126])))
	al = Fn4402(m, fg+721664, h3, QZ, h3, Q0, Q1, Q2)
	a = m.M
	if al == h3 {
		aV = h3
		goto m
	}
	Q3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	Q4 = m.Env.PyList_Append(m, d, al)
	a = m.M
	Q5 = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(Q5)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(al)+64)) = jX
	vu = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < vu {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(jX))) = vu + 1
gT:
	*(*int32)(unsafe.Add(a, uint32(al)+68)) = bC
	vv = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < vv {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = vv + 1
gU:
	*(*int32)(unsafe.Add(a, uint32(al)+76)) = S
	vw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < vw {
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = vw + 1
gV:
	vx = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < vx {
		goto dE
	}
	vy = vx + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = vy
	if vy != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
dE:
	vz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < vz {
		goto dF
	}
	vA = vz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = vA
	if vA != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
dF:
	Q6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q7 = m.G9
	Q8 = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(Q8)+uint32(_consts[71])))
	if Q6 != Q7 {
		goto gW
	}
	Q9 = m.Env.PyDict_SetItem(m, b, vB, al)
	a = m.M
	vC = Q9
gX:
	if 0 <= vC {
		goto gY
	}
	jY = 0
	A = jW
	B = e
	C = jY
	D = al
	E = jY
	F = f
	G = b
	H = jY
	I = d
	goto d
gW:
	Ra = m.Env.PyObject_SetItem(m, b, vB, al)
	a = m.M
	vC = Ra
	goto gX
gY:
	vD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < vD {
		goto dG
	}
	vE = vD + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = vE
	if vE != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
dG:
	jZ = 309
	b6 = m.Env.PyDict_New(m)
	a = m.M
	if b6 == 0 {
		z = jZ
		goto e
	}
	vF = 0
	vG = m.G1
	Rb = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[76])))
	Rc = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[77])))
	Rd = m.Env.PyDict_SetItem(m, b6, Rb, Rc)
	a = m.M
	if Rd < vF {
		Ct = vF
		goto cC
	}
	j0 = 0
	fh = m.G1
	Re = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[128])))
	Rf = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[51])))
	Rg = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[1])))
	Rh = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[129])))
	a2 = Fn4402(m, fh+721680, 8, Re, j0, Rf, Rg, Rh)
	a = m.M
	if a2 == j0 {
		Ct = j0
		goto cC
	}
	Ri = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	Rj = m.Env.PyList_Append(m, d, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+76)) = b6
	fi = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fi {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = fi + 1
	if fi == 1073741823 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = fi
	if fi != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aD:
	Rk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Rl = m.G9
	Rm = m.G1
	vH = *(*int32)(unsafe.Add(a, uint32(Rm)+uint32(_consts[130])))
	if Rk != Rl {
		goto gZ
	}
	Rn = m.Env.PyDict_SetItem(m, b, vH, a2)
	a = m.M
	vI = Rn
g0:
	if 0 <= vI {
		goto g1
	}
	at = jZ
	au = e
	av = a2
	aw = f
	ax = b
	ay = d
	goto j
gZ:
	Ro = m.Env.PyObject_SetItem(m, b, vH, a2)
	a = m.M
	vI = Ro
	goto g0
g1:
	vJ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < vJ {
		goto dH
	}
	vK = vJ + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = vK
	if vK != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
dH:
	j1 = 316
	b7 = m.Env.PyDict_New(m)
	a = m.M
	if b7 == 0 {
		z = j1
		goto e
	}
	vL = 0
	vM = m.G1
	Rp = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[76])))
	Rq = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[77])))
	Rr = m.Env.PyDict_SetItem(m, b7, Rp, Rq)
	a = m.M
	if Rr < vL {
		Cr = vL
		goto cD
	}
	j2 = 0
	fj = m.G1
	Rs = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[131])))
	Rt = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[51])))
	Ru = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[1])))
	Rv = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[132])))
	bD = Fn4402(m, fj+721696, 8, Rs, j2, Rt, Ru, Rv)
	a = m.M
	if bD == j2 {
		Cr = j2
		goto cD
	}
	Rw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bD)+76)) = b7
	fk = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < fk {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = fk + 1
	if fk == 1073741823 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = fk
	if fk != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aE:
	Rx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Ry = m.G9
	Rz = m.G1
	vN = *(*int32)(unsafe.Add(a, uint32(Rz)+uint32(_consts[133])))
	if Rx != Ry {
		goto g2
	}
	RA = m.Env.PyDict_SetItem(m, b, vN, bD)
	a = m.M
	vO = RA
g3:
	if 0 <= vO {
		goto g4
	}
	j3 = 0
	A = j1
	B = e
	C = j3
	D = bD
	E = j3
	F = f
	G = b
	H = j3
	I = d
	goto d
g2:
	RB = m.Env.PyObject_SetItem(m, b, vN, bD)
	a = m.M
	vO = RB
	goto g3
g4:
	vP = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < vP {
		goto dI
	}
	vQ = vP + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = vQ
	if vQ != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
dI:
	j4 = 322
	b8 = m.Env.PyDict_New(m)
	a = m.M
	if b8 == 0 {
		z = j4
		goto e
	}
	vR = 0
	vS = m.G1
	RC = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[76])))
	RD = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[77])))
	RE = m.Env.PyDict_SetItem(m, b8, RC, RD)
	a = m.M
	if RE < vR {
		Cp = vR
		goto cE
	}
	j5 = 0
	fl = m.G1
	RF = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[134])))
	RG = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[51])))
	RH = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[1])))
	RI = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[135])))
	bE = Fn4402(m, fl+721712, 8, RF, j5, RG, RH, RI)
	a = m.M
	if bE == j5 {
		Cp = j5
		goto cE
	}
	RJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+76)) = b8
	fm = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < fm {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = fm + 1
	if fm == 1073741823 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = fm
	if fm != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aF:
	RK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	RL = m.G9
	RM = m.G1
	vT = *(*int32)(unsafe.Add(a, uint32(RM)+uint32(_consts[136])))
	if RK != RL {
		goto g5
	}
	RN = m.Env.PyDict_SetItem(m, b, vT, bE)
	a = m.M
	vU = RN
g6:
	if 0 <= vU {
		goto g7
	}
	at = j4
	au = e
	av = bE
	aw = f
	ax = b
	ay = d
	goto j
g5:
	RO = m.Env.PyObject_SetItem(m, b, vT, bE)
	a = m.M
	vU = RO
	goto g6
g7:
	vV = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < vV {
		goto dJ
	}
	vW = vV + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = vW
	if vW != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
dJ:
	h4 = 339
	b9 = m.Env.PyDict_New(m)
	a = m.M
	if b9 == 0 {
		z = h4
		goto e
	}
	vX = 0
	vY = m.G1
	RP = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[76])))
	RQ = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[104])))
	RR = m.Env.PyDict_SetItem(m, b9, RP, RQ)
	a = m.M
	if RR < vX {
		Co = vX
		goto cF
	}
	h5 = 0
	fn = m.G1
	RS = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[137])))
	RT = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[51])))
	RU = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[1])))
	RV = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[138])))
	da = Fn4402(m, fn+721728, h5, RS, h5, RT, RU, RV)
	a = m.M
	if da == h5 {
		Co = h5
		goto cF
	}
	RW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(da)+76)) = b9
	fo = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fo {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = fo + 1
	if fo == 1073741823 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = fo
	if fo != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aG:
	vZ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = vZ
	RX = m.G1
	RY = *(*int32)(unsafe.Add(a, uint32(RX)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = da
	db = Fn4403(m, RY, c+52, -2147483647)
	a = m.M
	v0 = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < v0 {
		goto dK
	}
	v1 = v0 + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = v1
	if v1 != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
dK:
	if db == 0 {
		k0 = h4
		k1 = vZ
		goto av
	}
	RZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R0 = m.G9
	R1 = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(R1)+uint32(_consts[140])))
	if RZ != R0 {
		goto g8
	}
	R2 = m.Env.PyDict_SetItem(m, b, v2, db)
	a = m.M
	v3 = R2
g9:
	if 0 <= v3 {
		goto ha
	}
	at = h4
	au = e
	av = db
	aw = f
	ax = b
	ay = d
	goto j
g8:
	R3 = m.Env.PyObject_SetItem(m, b, v2, db)
	a = m.M
	v3 = R3
	goto g9
ha:
	v4 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < v4 {
		goto dL
	}
	v5 = v4 + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = v5
	if v5 != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
dL:
	j6 = 343
	bF = m.Env.PyDict_New(m)
	a = m.M
	if bF == 0 {
		z = j6
		goto e
	}
	v6 = 0
	v7 = m.G1
	R4 = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[141])))
	R5 = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[61])))
	R6 = m.Env.PyDict_SetItem(m, bF, R4, R5)
	a = m.M
	if R6 < v6 {
		kZ = v6
		goto aw
	}
	v8 = 0
	v9 = m.G1
	R7 = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[76])))
	R8 = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[36])))
	R9 = m.Env.PyDict_SetItem(m, bF, R7, R8)
	a = m.M
	if R9 < v8 {
		kZ = v8
		goto aw
	}
	j7 = 0
	fp = m.G1
	Sa = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[142])))
	Sb = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[51])))
	Sc = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[1])))
	Sd = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[143])))
	aM = Fn4402(m, fp+721744, 8, Sa, j7, Sb, Sc, Sd)
	a = m.M
	if aM == j7 {
		kZ = j7
		goto aw
	}
	Se = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	Sf = m.Env.PyList_Append(m, d, aM)
	a = m.M
	Sg = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(Sg)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(aM)+64)) = j8
	wa = *(*int32)(unsafe.Add(a, uint32(j8)))
	if 1073741823 < wa {
		goto hb
	}
	*(*int32)(unsafe.Add(a, uint32(j8))) = wa + 1
hb:
	*(*int32)(unsafe.Add(a, uint32(aM)+76)) = bF
	fq = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < fq {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = fq + 1
	if fq == 1073741823 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = fq
	if fq != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aH:
	Sh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Si = m.G9
	Sj = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(Sj)+uint32(_consts[145])))
	if Sh != Si {
		goto hc
	}
	Sk = m.Env.PyDict_SetItem(m, b, wb, aM)
	a = m.M
	wc = Sk
hd:
	if 0 <= wc {
		goto he
	}
	fr = 0
	k = j6
	j = e
	l = fr
	n = fr
	o = fr
	p = fr
	q = aM
	r = f
	s = b
	t = fr
	u = d
	goto c
hc:
	Sl = m.Env.PyObject_SetItem(m, b, wb, aM)
	a = m.M
	wc = Sl
	goto hd
he:
	wd = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < wd {
		goto dM
	}
	we = wd + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = we
	if we != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
dM:
	d8 = 350
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai == 0 {
		z = d8
		goto e
	}
	wf = 0
	wg = m.G1
	Sm = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[57])))
	Sn = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[120])))
	So = m.Env.PyDict_SetItem(m, ai, Sm, Sn)
	a = m.M
	if So < wf {
		aq = d8
		ar = wf
		as = ai
		goto k
	}
	wh = 0
	wi = m.G1
	Sp = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[141])))
	Sq = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[61])))
	Sr = m.Env.PyDict_SetItem(m, ai, Sp, Sq)
	a = m.M
	if Sr < wh {
		aq = d8
		ar = wh
		as = ai
		goto k
	}
	wj = 0
	wk = m.G1
	Ss = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[76])))
	St = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[93])))
	Su = m.Env.PyDict_SetItem(m, ai, Ss, St)
	a = m.M
	if Su < wj {
		aq = d8
		ar = wj
		as = ai
		goto k
	}
	j9 = 0
	fs = m.G1
	Sv = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[146])))
	Sw = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[51])))
	Sx = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[1])))
	Sy = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[147])))
	aN = Fn4402(m, fs+721760, 8, Sv, j9, Sw, Sx, Sy)
	a = m.M
	if aN == j9 {
		aq = d8
		ar = j9
		as = ai
		goto k
	}
	Sz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	SA = m.Env.PyList_Append(m, d, aN)
	a = m.M
	SB = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(SB)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(aN)+64)) = ka
	wl = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < wl {
		goto hf
	}
	*(*int32)(unsafe.Add(a, uint32(ka))) = wl + 1
hf:
	*(*int32)(unsafe.Add(a, uint32(aN)+76)) = ai
	ft = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ft {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ft + 1
	if ft == 1073741823 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ft
	if ft != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aI:
	SC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	SD = m.G9
	SE = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(SE)+uint32(_consts[148])))
	if SC != SD {
		goto hg
	}
	SF = m.Env.PyDict_SetItem(m, b, wm, aN)
	a = m.M
	wn = SF
hh:
	if 0 <= wn {
		goto hi
	}
	at = d8
	au = e
	av = aN
	aw = f
	ax = b
	ay = d
	goto j
hg:
	SG = m.Env.PyObject_SetItem(m, b, wm, aN)
	a = m.M
	wn = SG
	goto hh
hi:
	wo = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < wo {
		goto dN
	}
	wp = wo + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = wp
	if wp != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
dN:
	kb = 357
	ca = m.Env.PyDict_New(m)
	a = m.M
	if ca == 0 {
		z = kb
		goto e
	}
	wq = 0
	wr = m.G1
	SH = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[76])))
	SI = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[36])))
	SJ = m.Env.PyDict_SetItem(m, ca, SH, SI)
	a = m.M
	if SJ < wq {
		Cj = wq
		goto cH
	}
	kc = 0
	fu = m.G1
	SK = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[149])))
	SL = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[51])))
	SM = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[1])))
	SN = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[150])))
	a3 = Fn4402(m, fu+721776, 8, SK, kc, SL, SM, SN)
	a = m.M
	if a3 == kc {
		Cj = kc
		goto cH
	}
	SO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	SP = m.Env.PyList_Append(m, d, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+76)) = ca
	fv = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < fv {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = fv + 1
	if fv == 1073741823 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = fv
	if fv != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
aJ:
	SQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	SR = m.G9
	SS = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(SS)+uint32(_consts[151])))
	if SQ != SR {
		goto hj
	}
	ST = m.Env.PyDict_SetItem(m, b, ws, a3)
	a = m.M
	wt = ST
hk:
	if 0 <= wt {
		goto hl
	}
	fw = 0
	k = kb
	j = e
	l = fw
	n = fw
	o = fw
	p = fw
	q = a3
	r = f
	s = b
	t = fw
	u = d
	goto c
hj:
	SU = m.Env.PyObject_SetItem(m, b, ws, a3)
	a = m.M
	wt = SU
	goto hk
hl:
	wu = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < wu {
		goto dO
	}
	wv = wu + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = wv
	if wv != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
dO:
	h6 = 364
	bG = m.Env.PyDict_New(m)
	a = m.M
	if bG == 0 {
		z = h6
		goto e
	}
	ww = 0
	wx = m.G1
	SV = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[76])))
	SW = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[152])))
	SX = m.Env.PyDict_SetItem(m, bG, SV, SW)
	a = m.M
	if SX < ww {
		aq = h6
		ar = ww
		as = bG
		goto k
	}
	kd = 0
	fx = m.G1
	SY = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[153])))
	SZ = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[51])))
	S0 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[1])))
	S1 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[154])))
	a4 = Fn4402(m, fx+721792, 8, SY, kd, SZ, S0, S1)
	a = m.M
	if a4 == kd {
		aq = h6
		ar = kd
		as = bG
		goto k
	}
	S2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	S3 = m.Env.PyList_Append(m, d, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+76)) = bG
	fy = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fy {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = fy + 1
	if fy == 1073741823 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = fy
	if fy != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aK:
	S4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S5 = m.G9
	S6 = m.G1
	wy = *(*int32)(unsafe.Add(a, uint32(S6)+uint32(_consts[155])))
	if S4 != S5 {
		goto hm
	}
	S7 = m.Env.PyDict_SetItem(m, b, wy, a4)
	a = m.M
	wz = S7
hn:
	if 0 <= wz {
		goto ho
	}
	at = h6
	au = e
	av = a4
	aw = f
	ax = b
	ay = d
	goto j
hm:
	S8 = m.Env.PyObject_SetItem(m, b, wy, a4)
	a = m.M
	wz = S8
	goto hn
ho:
	wA = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < wA {
		goto dP
	}
	wB = wA + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = wB
	if wB != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
dP:
	ke = 371
	a5 = m.Env.PyDict_New(m)
	a = m.M
	if a5 == 0 {
		z = ke
		goto e
	}
	wC = 0
	wD = m.G1
	S9 = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[57])))
	Ta = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[120])))
	Tb = m.Env.PyDict_SetItem(m, a5, S9, Ta)
	a = m.M
	if Tb < wC {
		im = wC
		goto ab
	}
	wE = 0
	wF = m.G1
	Tc = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[156])))
	Td = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[14])))
	Te = m.Env.PyDict_SetItem(m, a5, Tc, Td)
	a = m.M
	if Te < wE {
		im = wE
		goto ab
	}
	wG = 0
	wH = m.G1
	Tf = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[76])))
	Tg = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[61])))
	Th = m.Env.PyDict_SetItem(m, a5, Tf, Tg)
	a = m.M
	if Th < wG {
		im = wG
		goto ab
	}
	kf = 0
	fz = m.G1
	Ti = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[157])))
	Tj = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[51])))
	Tk = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[1])))
	Tl = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[158])))
	a6 = Fn4402(m, fz+721808, 8, Ti, kf, Tj, Tk, Tl)
	a = m.M
	if a6 == kf {
		im = kf
		goto ab
	}
	Tm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	Tn = m.Env.PyList_Append(m, d, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+76)) = a5
	fA = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fA {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = fA + 1
	if fA == 1073741823 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = fA
	if fA != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aL:
	To = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Tp = m.G9
	Tq = m.G1
	wI = *(*int32)(unsafe.Add(a, uint32(Tq)+uint32(_consts[159])))
	if To != Tp {
		goto hp
	}
	Tr = m.Env.PyDict_SetItem(m, b, wI, a6)
	a = m.M
	wJ = Tr
hq:
	if 0 <= wJ {
		goto hr
	}
	fB = 0
	k = ke
	j = e
	l = fB
	n = fB
	o = fB
	p = fB
	q = a6
	r = f
	s = b
	t = fB
	u = d
	goto c
hp:
	Ts = m.Env.PyObject_SetItem(m, b, wI, a6)
	a = m.M
	wJ = Ts
	goto hq
hr:
	wK = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < wK {
		goto dQ
	}
	wL = wK + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = wL
	if wL != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
dQ:
	d9 = 378
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		z = d9
		goto e
	}
	wM = 0
	wN = m.G1
	Tt = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[57])))
	Tu = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[120])))
	Tv = m.Env.PyDict_SetItem(m, aj, Tt, Tu)
	a = m.M
	if Tv < wM {
		aq = d9
		ar = wM
		as = aj
		goto k
	}
	wO = 0
	wP = m.G1
	Tw = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[156])))
	Tx = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[14])))
	Ty = m.Env.PyDict_SetItem(m, aj, Tw, Tx)
	a = m.M
	if Ty < wO {
		aq = d9
		ar = wO
		as = aj
		goto k
	}
	wQ = 0
	wR = m.G1
	Tz = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[76])))
	TA = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[61])))
	TB = m.Env.PyDict_SetItem(m, aj, Tz, TA)
	a = m.M
	if TB < wQ {
		aq = d9
		ar = wQ
		as = aj
		goto k
	}
	kg = 0
	fC = m.G1
	TC = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[160])))
	TD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[51])))
	TE = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[1])))
	TF = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[161])))
	a7 = Fn4402(m, fC+721824, 8, TC, kg, TD, TE, TF)
	a = m.M
	if a7 == kg {
		aq = d9
		ar = kg
		as = aj
		goto k
	}
	TG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	TH = m.Env.PyList_Append(m, d, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+76)) = aj
	fD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fD {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = fD + 1
	if fD == 1073741823 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = fD
	if fD != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aM:
	TI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	TJ = m.G9
	TK = m.G1
	wS = *(*int32)(unsafe.Add(a, uint32(TK)+uint32(_consts[162])))
	if TI != TJ {
		goto hs
	}
	TL = m.Env.PyDict_SetItem(m, b, wS, a7)
	a = m.M
	wT = TL
ht:
	if 0 <= wT {
		goto hu
	}
	at = d9
	au = e
	av = a7
	aw = f
	ax = b
	ay = d
	goto j
hs:
	TM = m.Env.PyObject_SetItem(m, b, wS, a7)
	a = m.M
	wT = TM
	goto ht
hu:
	wU = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < wU {
		goto dR
	}
	wV = wU + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = wV
	if wV != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
dR:
	fE = 385
	am = m.Env.PyDict_New(m)
	a = m.M
	if am == 0 {
		z = fE
		goto e
	}
	wW = 0
	wX = m.G1
	TN = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[163])))
	TO = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[61])))
	TP = m.Env.PyDict_SetItem(m, am, TN, TO)
	a = m.M
	if TP < wW {
		il = wW
		goto ac
	}
	wY = 0
	wZ = m.G1
	TQ = *(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[164])))
	TR = *(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[165])))
	TS = m.Env.PyDict_SetItem(m, am, TQ, TR)
	a = m.M
	if TS < wY {
		il = wY
		goto ac
	}
	w0 = 0
	w1 = m.G1
	TT = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[76])))
	TU = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[61])))
	TV = m.Env.PyDict_SetItem(m, am, TT, TU)
	a = m.M
	if TV < w0 {
		il = w0
		goto ac
	}
	kh = 0
	fF = m.G1
	TW = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[166])))
	TX = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[51])))
	TY = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[1])))
	TZ = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[167])))
	ac = Fn4402(m, fF+721840, 8, TW, kh, TX, TY, TZ)
	a = m.M
	if ac == kh {
		il = kh
		goto ac
	}
	T1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	T2 = m.Env.PyList_Append(m, d, ac)
	a = m.M
	h7 = 0
	T3 = m.G1
	T4 = *(*int32)(unsafe.Add(a, uint32(T3)+uint32(_consts[168])))
	w2 = m.Env.PyObject_CallObject(m, T4, h7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+56)) = w2
	if w2 == h7 {
		goto cI
	}
	T5 = m.G1
	T6 = *(*int32)(unsafe.Add(a, uint32(T5)+uint32(_consts[21])))
	cb = Fn4397(m, T6)
	a = m.M
	if cb == 0 {
		goto cI
	}
	T7 = m.G1
	w3 = *(*int32)(unsafe.Add(a, uint32(T7)+uint32(_consts[169])))
	T8 = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	w4 = *(*int32)(unsafe.Add(a, uint32(T8)+72))
	if w4 == 0 {
		goto hv
	}
	T9 = m.T0[w4].(func(*base.Module, int32, int32) int32)(m, cb, w3)
	a = m.M
	ki = T9
hw:
	if ki != 0 {
		goto hx
	}
	w5 = 0
	k = fE
	j = e
	l = h7
	n = am
	o = cb
	p = w5
	q = ac
	r = f
	s = b
	t = w5
	u = d
	goto c
hv:
	Ua = m.Env.PyObject_GetAttr(m, cb, w3)
	a = m.M
	ki = Ua
	goto hw
hx:
	w6 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < w6 {
		goto dS
	}
	w7 = w6 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = w7
	if w7 != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
dS:
	*(*int32)(unsafe.Add(a, uint32(ac)+76)) = am
	Ub = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(Ub)+8)) = ki
	Uc = m.G2
	*(*int32)(unsafe.Add(a, uint32(ac)+72)) = Uc + 2685
	fG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fG {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = fG + 1
	if fG == 1073741823 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = fG
	if fG != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aN:
	Ud = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Ue = m.G9
	Uf = m.G1
	w8 = *(*int32)(unsafe.Add(a, uint32(Uf)+uint32(_consts[170])))
	if Ud != Ue {
		goto hy
	}
	Ug = m.Env.PyDict_SetItem(m, b, w8, ac)
	a = m.M
	w9 = Ug
hz:
	if w9 < 0 {
		Cg = fE
		Ch = ac
		goto cJ
	}
	xa = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < xa {
		goto dT
	}
	xb = xa + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = xb
	if xb != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
dT:
	h8 = 392
	bH = m.Env.PyDict_New(m)
	a = m.M
	if bH == 0 {
		z = h8
		goto e
	}
	xc = 0
	xd = m.G1
	Ui = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[76])))
	Uj = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[61])))
	Uk = m.Env.PyDict_SetItem(m, bH, Ui, Uj)
	a = m.M
	if Uk < xc {
		aq = h8
		ar = xc
		as = bH
		goto k
	}
	kj = 0
	fH = m.G1
	Ul = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[171])))
	Um = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[51])))
	Un = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[1])))
	Uo = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[172])))
	a8 = Fn4402(m, fH+721856, 8, Ul, kj, Um, Un, Uo)
	a = m.M
	if a8 == kj {
		aq = h8
		ar = kj
		as = bH
		goto k
	}
	Up = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	Uq = m.Env.PyList_Append(m, d, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+76)) = bH
	fI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fI {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = fI + 1
	if fI == 1073741823 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = fI
	if fI != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
aO:
	Ur = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Us = m.G9
	Ut = m.G1
	xe = *(*int32)(unsafe.Add(a, uint32(Ut)+uint32(_consts[173])))
	if Ur != Us {
		goto hA
	}
	Uu = m.Env.PyDict_SetItem(m, b, xe, a8)
	a = m.M
	xf = Uu
hB:
	if 0 <= xf {
		goto hC
	}
	at = h8
	au = e
	av = a8
	aw = f
	ax = b
	ay = d
	goto j
hy:
	Uh = m.Env.PyObject_SetItem(m, b, w8, ac)
	a = m.M
	w9 = Uh
	goto hz
hA:
	Uv = m.Env.PyObject_SetItem(m, b, xe, a8)
	a = m.M
	xf = Uv
	goto hB
hC:
	xg = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < xg {
		goto dU
	}
	xh = xg + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = xh
	if xh != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
dU:
	kk = 399
	bI = m.Env.PyDict_New(m)
	a = m.M
	if bI == 0 {
		z = kk
		goto e
	}
	xi = 0
	xj = m.G1
	Uw = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[141])))
	Ux = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[165])))
	Uy = m.Env.PyDict_SetItem(m, bI, Uw, Ux)
	a = m.M
	if Uy < xi {
		kY = xi
		goto ax
	}
	xk = 0
	xl = m.G1
	Uz = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[76])))
	UA = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[61])))
	UB = m.Env.PyDict_SetItem(m, bI, Uz, UA)
	a = m.M
	if UB < xk {
		kY = xk
		goto ax
	}
	kl = 0
	fJ = m.G1
	UC = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[174])))
	UD = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[51])))
	UE = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[1])))
	UF = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[175])))
	aO = Fn4402(m, fJ+721872, 8, UC, kl, UD, UE, UF)
	a = m.M
	if aO == kl {
		kY = kl
		goto ax
	}
	UG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	UH = m.Env.PyList_Append(m, d, aO)
	a = m.M
	UI = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(UI)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(aO)+64)) = km
	xm = *(*int32)(unsafe.Add(a, uint32(km)))
	if 1073741823 < xm {
		goto hD
	}
	*(*int32)(unsafe.Add(a, uint32(km))) = xm + 1
hD:
	*(*int32)(unsafe.Add(a, uint32(aO)+76)) = bI
	fK = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fK {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = fK + 1
	if fK == 1073741823 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = fK
	if fK != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aP:
	UJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	UK = m.G9
	UL = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(UL)+uint32(_consts[177])))
	if UJ != UK {
		goto hE
	}
	UM = m.Env.PyDict_SetItem(m, b, xn, aO)
	a = m.M
	xo = UM
hF:
	if 0 <= xo {
		goto hG
	}
	fL = 0
	k = kk
	j = e
	l = fL
	n = fL
	o = fL
	p = fL
	q = aO
	r = f
	s = b
	t = fL
	u = d
	goto c
hE:
	UN = m.Env.PyObject_SetItem(m, b, xn, aO)
	a = m.M
	xo = UN
	goto hF
hG:
	xp = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < xp {
		goto dV
	}
	xq = xp + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = xq
	if xq != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
dV:
	kn = 0
	h9 = 406
	UO = m.G1
	UP = *(*int32)(unsafe.Add(a, uint32(UO)+uint32(_consts[34])))
	ea = Fn4397(m, UP)
	a = m.M
	if ea == kn {
		k0 = h9
		k1 = kn
		goto av
	}
	a9 = m.Env.PyDict_New(m)
	a = m.M
	if a9 == 0 {
		ko = 0
		Cc = kn
		Cd = ko
		Ce = ko
		Cf = ko
		goto cK
	}
	xr = 0
	xs = m.G1
	UQ = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[57])))
	UR = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[120])))
	US = m.Env.PyDict_SetItem(m, a9, UQ, UR)
	a = m.M
	if US < xr {
		ik = xr
		goto ad
	}
	xt = 0
	xu = m.G1
	UT = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[156])))
	UU = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[49])))
	UV = m.Env.PyDict_SetItem(m, a9, UT, UU)
	a = m.M
	if UV < xt {
		ik = xt
		goto ad
	}
	xv = 0
	xw = m.G1
	UW = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[76])))
	UX = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[61])))
	UY = m.Env.PyDict_SetItem(m, a9, UW, UX)
	a = m.M
	if UY < xv {
		ik = xv
		goto ad
	}
	kp = 0
	fM = m.G1
	UZ = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[178])))
	U0 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[51])))
	U1 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[1])))
	U2 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[179])))
	dc = Fn4402(m, fM+721888, 8, UZ, kp, U0, U1, U2)
	a = m.M
	if dc == kp {
		ik = kp
		goto ad
	}
	U3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dc)+76)) = a9
	fN = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fN {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fN + 1
	if fN == 1073741823 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fN
	if fN != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = dc
	dd = Fn4403(m, ea, c+52, -2147483647)
	a = m.M
	xx = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < xx {
		goto dW
	}
	xy = xx + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = xy
	if xy != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
dW:
	xz = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < xz {
		goto dX
	}
	xA = xz + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = xA
	if xA != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
dX:
	if dd == 0 {
		z = h9
		goto e
	}
	U4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	U5 = m.G9
	U6 = m.G1
	xB = *(*int32)(unsafe.Add(a, uint32(U6)+uint32(_consts[180])))
	if U4 != U5 {
		goto hH
	}
	U7 = m.Env.PyDict_SetItem(m, b, xB, dd)
	a = m.M
	xC = U7
hI:
	if 0 <= xC {
		goto hJ
	}
	fO = 0
	k = h9
	j = e
	l = fO
	n = fO
	o = fO
	p = fO
	q = dd
	r = f
	s = b
	t = fO
	u = d
	goto c
hH:
	U8 = m.Env.PyObject_SetItem(m, b, xB, dd)
	a = m.M
	xC = U8
	goto hI
hJ:
	xD = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < xD {
		goto dY
	}
	xE = xD + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = xE
	if xE != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
dY:
	kq = 0
	ia = 408
	U9 = m.G1
	Va = *(*int32)(unsafe.Add(a, uint32(U9)+uint32(_consts[34])))
	eb = Fn4397(m, Va)
	a = m.M
	if eb == kq {
		k0 = ia
		k1 = kq
		goto av
	}
	ba = m.Env.PyDict_New(m)
	a = m.M
	if ba == 0 {
		B9 = kq
		Ca = 0
		goto cL
	}
	xF = 0
	xG = m.G1
	Vb = *(*int32)(unsafe.Add(a, uint32(xG)+uint32(_consts[57])))
	Vc = *(*int32)(unsafe.Add(a, uint32(xG)+uint32(_consts[124])))
	Vd = m.Env.PyDict_SetItem(m, ba, Vb, Vc)
	a = m.M
	if Vd < xF {
		ij = xF
		goto ae
	}
	xH = 0
	xI = m.G1
	Ve = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[156])))
	Vf = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[97])))
	Vg = m.Env.PyDict_SetItem(m, ba, Ve, Vf)
	a = m.M
	if Vg < xH {
		ij = xH
		goto ae
	}
	xJ = 0
	xK = m.G1
	Vh = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[76])))
	Vi = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[61])))
	Vj = m.Env.PyDict_SetItem(m, ba, Vh, Vi)
	a = m.M
	if Vj < xJ {
		ij = xJ
		goto ae
	}
	kr = 0
	fP = m.G1
	Vk = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[178])))
	Vl = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[51])))
	Vm = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[1])))
	Vn = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[181])))
	de = Fn4402(m, fP+721904, 8, Vk, kr, Vl, Vm, Vn)
	a = m.M
	if de == kr {
		ij = kr
		goto ae
	}
	Vo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, de)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(de)+76)) = ba
	fQ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fQ {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = fQ + 1
	if fQ == 1073741823 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = fQ
	if fQ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = de
	df = Fn4403(m, eb, c+52, -2147483647)
	a = m.M
	xL = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < xL {
		goto dZ
	}
	xM = xL + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = xM
	if xM != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
dZ:
	xN = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < xN {
		goto d0
	}
	xO = xN + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = xO
	if xO != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
d0:
	if df == 0 {
		z = ia
		goto e
	}
	Vp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Vq = m.G9
	Vr = m.G1
	xP = *(*int32)(unsafe.Add(a, uint32(Vr)+uint32(_consts[180])))
	if Vp != Vq {
		goto hK
	}
	Vs = m.Env.PyDict_SetItem(m, b, xP, df)
	a = m.M
	xQ = Vs
hL:
	if 0 <= xQ {
		goto hM
	}
	fR = 0
	k = ia
	j = e
	l = fR
	n = fR
	o = fR
	p = fR
	q = df
	r = f
	s = b
	t = fR
	u = d
	goto c
hK:
	Vt = m.Env.PyObject_SetItem(m, b, xP, df)
	a = m.M
	xQ = Vt
	goto hL
hM:
	xR = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < xR {
		goto d1
	}
	xS = xR + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = xS
	if xS != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
d1:
	fS = 411
	aP = m.Env.PyDict_New(m)
	a = m.M
	if aP == 0 {
		z = fS
		goto e
	}
	xT = m.G1
	Vu = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[156])))
	Vv = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[182])))
	Vw = m.Env.PyDict_SetItem(m, aP, Vu, Vv)
	a = m.M
	if Vw < 0 {
		ih = fS
		ii = aP
		goto af
	}
	xU = m.G1
	Vx = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[76])))
	Vy = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[61])))
	Vz = m.Env.PyDict_SetItem(m, aP, Vx, Vy)
	a = m.M
	if Vz < 0 {
		ih = fS
		ii = aP
		goto af
	}
	fT = m.G1
	VA = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[178])))
	xV = 0
	VB = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[51])))
	VC = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[1])))
	VD = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[183])))
	bb = Fn4402(m, fT+721920, 8, VA, xV, VB, VC, VD)
	a = m.M
	if bb == xV {
		ih = fS
		ii = aP
		goto af
	}
	VE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	VF = m.Env.PyList_Append(m, d, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+76)) = aP
	fU = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fU {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = fU + 1
	if fU == 1073741823 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = fU
	if fU != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aS:
	VG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	VH = m.G9
	VI = m.G1
	xW = *(*int32)(unsafe.Add(a, uint32(VI)+uint32(_consts[180])))
	if VG != VH {
		goto hN
	}
	VJ = m.Env.PyDict_SetItem(m, b, xW, bb)
	a = m.M
	xX = VJ
hO:
	if 0 <= xX {
		goto hP
	}
	gt = fS
	gu = e
	gv = 0
	gw = bb
	gx = f
	gy = b
	gz = d
	goto M
hN:
	VK = m.Env.PyObject_SetItem(m, b, xW, bb)
	a = m.M
	xX = VK
	goto hO
hP:
	xY = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < xY {
		goto d2
	}
	xZ = xY + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = xZ
	if xZ != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
d2:
	ks = 0
	ec = 431
	VL = m.G1
	VM = *(*int32)(unsafe.Add(a, uint32(VL)+uint32(_consts[34])))
	cc = Fn4397(m, VM)
	a = m.M
	if cc == ks {
		ih = ec
		ii = ks
		goto af
	}
	aQ = m.Env.PyDict_New(m)
	a = m.M
	if aQ == 0 {
		x0 = 0
		CH = ec
		CI = x0
		CJ = cc
		CK = x0
		CL = ks
		goto cv
	}
	x1 = 0
	x2 = m.G1
	VN = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[57])))
	VO = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[120])))
	VP = m.Env.PyDict_SetItem(m, aQ, VN, VO)
	a = m.M
	if VP < x1 {
		kW = x1
		goto ay
	}
	x3 = 0
	x4 = m.G1
	VQ = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[184])))
	VR = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[185])))
	VS = m.Env.PyDict_SetItem(m, aQ, VQ, VR)
	a = m.M
	if VS < x3 {
		kW = x3
		goto ay
	}
	x5 = 0
	x6 = m.G1
	VT = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[76])))
	VU = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[77])))
	VV = m.Env.PyDict_SetItem(m, aQ, VT, VU)
	a = m.M
	if VV < x5 {
		kW = x5
		goto ay
	}
	x7 = 0
	fV = m.G1
	VW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[186])))
	VX = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[51])))
	VY = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[1])))
	VZ = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[187])))
	dg = Fn4402(m, fV+721936, 8, VW, x7, VX, VY, VZ)
	a = m.M
	if dg == 0 {
		kt = 0
		k = ec
		j = e
		l = kt
		n = kt
		o = cc
		p = kt
		q = x7
		r = f
		s = b
		t = aQ
		u = d
		goto c
	}
	V0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dg)+76)) = aQ
	fW = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fW {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fW + 1
	if fW == 1073741823 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fW
	if fW != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = dg
	dh = Fn4403(m, cc, c+52, -2147483647)
	a = m.M
	x8 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < x8 {
		goto d3
	}
	x9 = x8 + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = x9
	if x9 != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
d3:
	ya = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ya {
		goto d4
	}
	yb = ya + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = yb
	if yb != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
d4:
	if dh == 0 {
		z = ec
		goto e
	}
	V1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V2 = m.G9
	V3 = m.G1
	yc = *(*int32)(unsafe.Add(a, uint32(V3)+uint32(_consts[188])))
	if V1 != V2 {
		goto hQ
	}
	V4 = m.Env.PyDict_SetItem(m, b, yc, dh)
	a = m.M
	yd = V4
hR:
	if 0 <= yd {
		goto hS
	}
	gt = ec
	gu = e
	gv = 0
	gw = dh
	gx = f
	gy = b
	gz = d
	goto M
hQ:
	V5 = m.Env.PyObject_SetItem(m, b, yc, dh)
	a = m.M
	yd = V5
	goto hR
hS:
	ye = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < ye {
		goto d5
	}
	yf = ye + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = yf
	if yf != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
d5:
	ku = 0
	fX = 435
	V6 = m.G1
	V7 = *(*int32)(unsafe.Add(a, uint32(V6)+uint32(_consts[34])))
	di = Fn4397(m, V7)
	a = m.M
	if di == ku {
		Cg = fX
		Ch = ku
		goto cJ
	}
	bc = m.Env.PyDict_New(m)
	a = m.M
	if bc == 0 {
		gA = fX
		gB = di
		gC = 0
		gD = ku
		goto L
	}
	yg = m.G1
	V8 = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[57])))
	V9 = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[124])))
	Wa = m.Env.PyDict_SetItem(m, bc, V8, V9)
	a = m.M
	if Wa < 0 {
		goto ag
	}
	yh = m.G1
	Wb = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[184])))
	Wc = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[189])))
	Wd = m.Env.PyDict_SetItem(m, bc, Wb, Wc)
	a = m.M
	if Wd < 0 {
		goto ag
	}
	yi = m.G1
	We = *(*int32)(unsafe.Add(a, uint32(yi)+uint32(_consts[76])))
	Wf = *(*int32)(unsafe.Add(a, uint32(yi)+uint32(_consts[77])))
	Wg = m.Env.PyDict_SetItem(m, bc, We, Wf)
	a = m.M
	if Wg < 0 {
		goto ag
	}
	fY = m.G1
	Wh = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[186])))
	yj = 0
	Wi = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[51])))
	Wj = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[1])))
	Wk = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[190])))
	dj = Fn4402(m, fY+721952, 8, Wh, yj, Wi, Wj, Wk)
	a = m.M
	if dj == yj {
		goto ag
	}
	Wl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dj)+76)) = bc
	fZ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fZ {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = fZ + 1
	if fZ == 1073741823 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = fZ
	if fZ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = dj
	dk = Fn4403(m, di, c+52, -2147483647)
	a = m.M
	yk = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < yk {
		goto d6
	}
	yl = yk + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = yl
	if yl != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
d6:
	ym = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < ym {
		goto d7
	}
	yn = ym + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = yn
	if yn != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
d7:
	if dk == 0 {
		z = fX
		goto e
	}
	Wm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Wn = m.G9
	Wo = m.G1
	yo = *(*int32)(unsafe.Add(a, uint32(Wo)+uint32(_consts[188])))
	if Wm != Wn {
		goto hT
	}
	Wp = m.Env.PyDict_SetItem(m, b, yo, dk)
	a = m.M
	yp = Wp
hU:
	if 0 <= yp {
		goto hV
	}
	gt = fX
	gu = e
	gv = 0
	gw = dk
	gx = f
	gy = b
	gz = d
	goto M
hT:
	Wq = m.Env.PyObject_SetItem(m, b, yo, dk)
	a = m.M
	yp = Wq
	goto hU
hV:
	yq = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < yq {
		goto d8
	}
	yr = yq + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = yr
	if yr != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
d8:
	ib = 440
	bd = m.Env.PyDict_New(m)
	a = m.M
	if bd == 0 {
		z = ib
		goto e
	}
	ys = 0
	yt = m.G1
	Wr = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[184])))
	Ws = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[191])))
	Wt = m.Env.PyDict_SetItem(m, bd, Wr, Ws)
	a = m.M
	if Wt < ys {
		B7 = ys
		goto cM
	}
	yu = 0
	yv = m.G1
	Wu = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[76])))
	Wv = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[77])))
	Ww = m.Env.PyDict_SetItem(m, bd, Wu, Wv)
	a = m.M
	if Ww < yu {
		B7 = yu
		goto cM
	}
	f0 = m.G1
	Wx = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[186])))
	Wy = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[51])))
	Wz = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[1])))
	WA = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[192])))
	be = Fn4402(m, f0+721968, 8, Wx, 0, Wy, Wz, WA)
	a = m.M
	if be == 0 {
		gt = ib
		gu = e
		gv = 0
		gw = bd
		gx = f
		gy = b
		gz = d
		goto M
	}
	WB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, be)
	a = m.M
	WC = m.Env.PyList_Append(m, d, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+76)) = bd
	f1 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < f1 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = f1 + 1
	if f1 == 1073741823 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = f1
	if f1 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aV:
	WD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	WE = m.G9
	WF = m.G1
	yw = *(*int32)(unsafe.Add(a, uint32(WF)+uint32(_consts[188])))
	if WD != WE {
		goto hW
	}
	WG = m.Env.PyDict_SetItem(m, b, yw, be)
	a = m.M
	yx = WG
hX:
	if 0 <= yx {
		goto hY
	}
	at = ib
	au = e
	av = be
	aw = f
	ax = b
	ay = d
	goto j
hW:
	WH = m.Env.PyObject_SetItem(m, b, yw, be)
	a = m.M
	yx = WH
	goto hX
hY:
	yy = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < yy {
		goto d9
	}
	yz = yy + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = yz
	if yz != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
d9:
	WI = m.G1
	WJ = *(*int32)(unsafe.Add(a, uint32(WI)+uint32(_consts[117])))
	cd = Fn4404(m, f, WJ, e, b)
	a = m.M
	if cd == 0 {
		k3 = 221
		k4 = 0
		goto au
	}
	WK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cd)
	a = m.M
	Fn4406(m, d, cd)
	a = m.M
	yA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < yA {
		goto ea
	}
	yB = yA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = yB
	if yB != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ea:
	yC = 0
	yD = m.G1
	WL = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[1])))
	WM = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[117])))
	WN = m.Env.PyDict_SetItem(m, WL, WM, cd)
	a = m.M
	if !(yC <= WN) {
		at = 221
		au = e
		av = cd
		aw = f
		ax = b
		ay = yC
		goto j
	}
	yE = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < yE {
		goto eb
	}
	yF = yE + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = yF
	if yF != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
eb:
	yG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < yG {
		goto ec
	}
	yH = yG + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = yH
	if yH != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ec:
	yI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < yI {
		goto ed
	}
	yJ = yI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = yJ
	if yJ != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ed:
	yK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < yK {
		goto ee
	}
	yL = yK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = yL
	if yL != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ee:
	WO = m.G1
	WP = *(*int32)(unsafe.Add(a, uint32(WO)+uint32(_consts[33])))
	dl = Fn4397(m, WP)
	a = m.M
	if dl == 0 {
		g = 1
		h = 460
		goto a
	}
	yM = 0
	yN = 460
	WQ = m.G1
	WR = *(*int32)(unsafe.Add(a, uint32(WQ)+uint32(_consts[36])))
	ed = Fn4397(m, WR)
	a = m.M
	if ed == 0 {
		yO = 0
		BZ = yN
		B0 = dl
		B1 = yO
		B2 = yO
		B3 = yM
		goto cO
	}
	ee = Fn4398(m, dl, ed)
	a = m.M
	if ee == 0 {
		er = yN
		es = dl
		et = ed
		eu = yM
		goto B
	}
	yP = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < yP {
		goto ef
	}
	yQ = yP + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = yQ
	if yQ != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
ef:
	yR = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < yR {
		goto eg
	}
	yS = yR + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = yS
	if yS != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
eg:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ee
	yT = 460
	Y = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if Y == 0 {
		Bc = yT
		Bd = ee
		goto cY
	}
	yU = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < yU {
		goto eh
	}
	yV = yU + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = yV
	if yV != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
eh:
	yW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < yW {
		goto hZ
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = yW + 1
hZ:
	T = Fn4399(m, Y)
	a = m.M
	if T == 0 {
		el = yT
		em = Y
		en = Y
		goto F
	}
	yX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < yX {
		goto ei
	}
	yY = yX + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = yY
	if yY != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ei:
	yZ = 0
	ad = Fn4400(m, T)
	a = m.M
	if ad == 0 {
		f2 = 0
		A = 460
		B = T
		C = f2
		D = f2
		E = f2
		F = Y
		G = f2
		H = f2
		I = yZ
		goto d
	}
	kv = m.G1
	y0 = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[193])))
	WS = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[51])))
	WT = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[194])))
	y = Fn4401(m, ad, T, y0, y0, WS, WT)
	a = m.M
	if y == 0 {
		at = 460
		au = T
		av = 0
		aw = Y
		ax = ad
		ay = yZ
		goto j
	}
	if T == Y {
		goto h0
	}
	y1 = 0
	WU = m.G1
	WV = m.Env.PyDict_SetItemString(m, y, WU+104743, Y)
	a = m.M
	if WV < y1 {
		B5 = Y
		B6 = y1
		goto cN
	}
h0:
	y2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < y2 {
		goto ej
	}
	y3 = y2 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = y3
	if y3 != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ej:
	ef = 475
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak == 0 {
		ie = ef
		goto ah
	}
	y4 = 0
	WW = m.G1
	WX = *(*int32)(unsafe.Add(a, uint32(WW)+uint32(_consts[195])))
	WY = m.G30
	WZ = m.Env.PyDict_SetItem(m, ak, WX, WY)
	a = m.M
	if WZ < y4 {
		bf = ef
		bg = ak
		bh = y4
		goto p
	}
	kw = 0
	W0 = m.G1
	W1 = *(*int32)(unsafe.Add(a, uint32(W0)+uint32(_consts[103])))
	W2 = m.G31
	W3 = m.Env.PyDict_SetItem(m, ak, W1, W2)
	a = m.M
	if W3 < kw {
		bf = ef
		bg = ak
		bh = kw
		goto p
	}
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		bf = ef
		bg = ak
		bh = kw
		goto p
	}
	y5 = m.G1
	W4 = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[65])))
	W5 = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[196])))
	W6 = m.Env.PyDict_SetItem(m, ah, W4, W5)
	a = m.M
	if W6 < 0 {
		goto y
	}
	y6 = m.G1
	W7 = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[66])))
	W8 = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[196])))
	W9 = m.Env.PyDict_SetItem(m, ah, W7, W8)
	a = m.M
	if W9 < 0 {
		goto y
	}
	y7 = m.G1
	Xa = *(*int32)(unsafe.Add(a, uint32(y7)+uint32(_consts[67])))
	Xb = *(*int32)(unsafe.Add(a, uint32(y7)+uint32(_consts[196])))
	Xc = m.Env.PyDict_SetItem(m, ah, Xa, Xb)
	a = m.M
	if Xc < 0 {
		goto y
	}
	y8 = m.G1
	Xd = *(*int32)(unsafe.Add(a, uint32(y8)+uint32(_consts[195])))
	Xe = *(*int32)(unsafe.Add(a, uint32(y8)+uint32(_consts[104])))
	Xf = m.Env.PyDict_SetItem(m, ah, Xd, Xe)
	a = m.M
	if Xf < 0 {
		goto y
	}
	y9 = m.G1
	Xg = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[103])))
	Xh = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[104])))
	Xi = m.Env.PyDict_SetItem(m, ah, Xg, Xh)
	a = m.M
	if Xi < 0 {
		goto y
	}
	za = m.G1
	Xj = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[76])))
	Xk = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[77])))
	Xl = m.Env.PyDict_SetItem(m, ah, Xj, Xk)
	a = m.M
	if Xl < 0 {
		goto y
	}
	f3 = m.G1
	kx = 0
	Xm = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[197])))
	Xn = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[51])))
	Xo = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[1])))
	Xp = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[198])))
	aR = Fn4402(m, f3+721984, kx, Xm, kx, Xn, Xo, Xp)
	a = m.M
	if aR == kx {
		goto y
	}
	Xq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	Xr = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(Xr)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(aR)+64)) = ky
	zb = *(*int32)(unsafe.Add(a, uint32(ky)))
	if 1073741823 < zb {
		goto h1
	}
	*(*int32)(unsafe.Add(a, uint32(ky))) = zb + 1
h1:
	*(*int32)(unsafe.Add(a, uint32(aR)+68)) = ak
	zc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < zc {
		goto h2
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = zc + 1
h2:
	*(*int32)(unsafe.Add(a, uint32(aR)+76)) = ah
	zd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < zd {
		goto h3
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = zd + 1
h3:
	ze = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ze {
		goto ek
	}
	zf = ze + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = zf
	if zf != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ek:
	zg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < zg {
		goto el
	}
	zh = zg + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = zh
	if zh != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
el:
	Xs = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Xt = m.G9
	Xu = m.G1
	zi = *(*int32)(unsafe.Add(a, uint32(Xu)+uint32(_consts[71])))
	if Xs != Xt {
		goto h4
	}
	Xv = m.Env.PyDict_SetItem(m, y, zi, aR)
	a = m.M
	zj = Xv
h5:
	zk = 0
	if zk <= zj {
		goto h6
	}
	ds = ef
	dt = T
	du = y
	dv = 0
	dw = aR
	dx = zk
	dy = ad
	goto w
h4:
	Xw = m.Env.PyObject_SetItem(m, y, zi, aR)
	a = m.M
	zj = Xw
	goto h5
h6:
	zl = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < zl {
		goto em
	}
	zm = zl + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = zm
	if zm != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
em:
	kz = 492
	ce = m.Env.PyDict_New(m)
	a = m.M
	if ce == 0 {
		ie = kz
		goto ah
	}
	zn = 0
	zo = m.G1
	Xx = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[76])))
	Xy = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[97])))
	Xz = m.Env.PyDict_SetItem(m, ce, Xx, Xy)
	a = m.M
	if Xz < zn {
		BW = zn
		goto cQ
	}
	kA = 0
	f4 = m.G1
	XA = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[199])))
	XB = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[51])))
	XC = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[1])))
	XD = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[200])))
	bJ = Fn4402(m, f4+722000, 8, XA, kA, XB, XC, XD)
	a = m.M
	if bJ == kA {
		BW = kA
		goto cQ
	}
	XE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bJ)+76)) = ce
	f5 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < f5 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = f5 + 1
	if f5 == 1073741823 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = f5
	if f5 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aW:
	XF = *(*int32)(unsafe.Add(a, uint32(y)+4))
	XG = m.G9
	XH = m.G1
	zp = *(*int32)(unsafe.Add(a, uint32(XH)+uint32(_consts[82])))
	if XF != XG {
		goto h7
	}
	XI = m.Env.PyDict_SetItem(m, y, zp, bJ)
	a = m.M
	zq = XI
h8:
	zr = 0
	if zq < zr {
		bf = kz
		bg = zr
		bh = bJ
		goto p
	}
	zs = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < zs {
		goto en
	}
	zt = zs + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = zt
	if zt != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
en:
	dm = 507
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae == 0 {
		ie = dm
		goto ah
	}
	zu = 0
	zv = m.G1
	XK = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[83])))
	XL = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[84])))
	XM = m.Env.PyDict_SetItem(m, ae, XK, XL)
	a = m.M
	if XM < zu {
		bf = dm
		bg = zu
		bh = ae
		goto p
	}
	zw = 0
	zx = m.G1
	XN = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[85])))
	XO = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[86])))
	XP = m.Env.PyDict_SetItem(m, ae, XN, XO)
	a = m.M
	if XP < zw {
		bf = dm
		bg = zw
		bh = ae
		goto p
	}
	zy = 0
	zz = m.G1
	XQ = *(*int32)(unsafe.Add(a, uint32(zz)+uint32(_consts[87])))
	XR = *(*int32)(unsafe.Add(a, uint32(zz)+uint32(_consts[88])))
	XS = m.Env.PyDict_SetItem(m, ae, XQ, XR)
	a = m.M
	if XS < zy {
		bf = dm
		bg = zy
		bh = ae
		goto p
	}
	zA = 0
	zB = m.G1
	XT = *(*int32)(unsafe.Add(a, uint32(zB)+uint32(_consts[76])))
	XU = *(*int32)(unsafe.Add(a, uint32(zB)+uint32(_consts[77])))
	XV = m.Env.PyDict_SetItem(m, ae, XT, XU)
	a = m.M
	if XV < zA {
		bf = dm
		bg = zA
		bh = ae
		goto p
	}
	kB = 0
	f6 = m.G1
	XW = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[201])))
	XX = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[51])))
	XY = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[1])))
	XZ = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[202])))
	bK = Fn4402(m, f6+722016, 8, XW, kB, XX, XY, XZ)
	a = m.M
	if bK == kB {
		bf = dm
		bg = kB
		bh = ae
		goto p
	}
	X0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+76)) = ae
	f7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < f7 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = f7 + 1
	if f7 == 1073741823 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = f7
	if f7 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aX:
	X1 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	X2 = m.G9
	X3 = m.G1
	zC = *(*int32)(unsafe.Add(a, uint32(X3)+uint32(_consts[91])))
	if X1 != X2 {
		goto h9
	}
	X4 = m.Env.PyDict_SetItem(m, y, zC, bK)
	a = m.M
	zD = X4
ia:
	zE = 0
	if zE <= zD {
		goto ib
	}
	ds = dm
	dt = T
	du = y
	dv = 0
	dw = bK
	dx = zE
	dy = ad
	goto w
h7:
	XJ = m.Env.PyObject_SetItem(m, y, zp, bJ)
	a = m.M
	zq = XJ
	goto h8
h9:
	X5 = m.Env.PyObject_SetItem(m, y, zC, bK)
	a = m.M
	zD = X5
	goto ia
ib:
	zF = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < zF {
		goto eo
	}
	zG = zF + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = zG
	if zG != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
eo:
	kC = 519
	cf = m.Env.PyDict_New(m)
	a = m.M
	if cf == 0 {
		ie = kC
		goto ah
	}
	zH = 0
	zI = m.G1
	X6 = *(*int32)(unsafe.Add(a, uint32(zI)+uint32(_consts[76])))
	X7 = *(*int32)(unsafe.Add(a, uint32(zI)+uint32(_consts[77])))
	X8 = m.Env.PyDict_SetItem(m, cf, X6, X7)
	a = m.M
	if X8 < zH {
		BV = zH
		goto cR
	}
	kD = 0
	f8 = m.G1
	X9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[203])))
	Ya = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[51])))
	Yb = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[1])))
	Yc = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[204])))
	bL = Fn4402(m, f8+722032, 8, X9, kD, Ya, Yb, Yc)
	a = m.M
	if bL == kD {
		BV = kD
		goto cR
	}
	Yd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+76)) = cf
	f9 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < f9 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = f9 + 1
	if f9 == 1073741823 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = f9
	if f9 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aY:
	Ye = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Yf = m.G9
	Yg = m.G1
	zJ = *(*int32)(unsafe.Add(a, uint32(Yg)+uint32(_consts[205])))
	if Ye != Yf {
		goto ic
	}
	Yh = m.Env.PyDict_SetItem(m, y, zJ, bL)
	a = m.M
	zK = Yh
id:
	zL = 0
	if zK < zL {
		bf = kC
		bg = zL
		bh = bL
		goto p
	}
	zM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < zM {
		goto ep
	}
	zN = zM + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = zN
	if zN != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ep:
	Yj = m.G1
	Yk = *(*int32)(unsafe.Add(a, uint32(Yj)+uint32(_consts[193])))
	dn = Fn4404(m, ad, Yk, T, y)
	a = m.M
	if dn != 0 {
		goto ie
	}
	BX = 460
	BY = 0
	goto cP
ic:
	Yi = m.Env.PyObject_SetItem(m, y, zJ, bL)
	a = m.M
	zK = Yi
	goto id
ie:
	Yl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dn)
	a = m.M
	zO = 0
	zP = m.G1
	Ym = *(*int32)(unsafe.Add(a, uint32(zP)+uint32(_consts[1])))
	Yn = *(*int32)(unsafe.Add(a, uint32(zP)+uint32(_consts[193])))
	Yo = m.Env.PyDict_SetItem(m, Ym, Yn, dn)
	a = m.M
	if Yo < zO {
		B5 = zO
		B6 = dn
		goto cN
	}
	zQ = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < zQ {
		goto eq
	}
	zR = zQ + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = zR
	if zR != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
eq:
	zS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < zS {
		goto er
	}
	zT = zS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = zT
	if zT != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
er:
	zU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < zU {
		goto es
	}
	zV = zU + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = zV
	if zV != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
es:
	zW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < zW {
		goto et
	}
	zX = zW + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = zX
	if zX != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
et:
	Yp = m.G1
	Yq = *(*int32)(unsafe.Add(a, uint32(Yp)+uint32(_consts[34])))
	do = Fn4397(m, Yq)
	a = m.M
	if do == 0 {
		goto cS
	}
	an = m.Env.PyDict_New(m)
	a = m.M
	if an == 0 {
		iS = 527
		iT = do
		goto bb
	}
	zY = 0
	zZ = m.G1
	Yr = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[65])))
	Ys = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[63])))
	Yt = m.Env.PyDict_SetItem(m, an, Yr, Ys)
	a = m.M
	if Yt < zY {
		eq = zY
		goto C
	}
	z0 = 0
	z1 = m.G1
	Yu = *(*int32)(unsafe.Add(a, uint32(z1)+uint32(_consts[66])))
	Yv = *(*int32)(unsafe.Add(a, uint32(z1)+uint32(_consts[63])))
	Yw = m.Env.PyDict_SetItem(m, an, Yu, Yv)
	a = m.M
	if Yw < z0 {
		eq = z0
		goto C
	}
	z2 = 0
	z3 = m.G1
	Yx = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[67])))
	Yy = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[63])))
	Yz = m.Env.PyDict_SetItem(m, an, Yx, Yy)
	a = m.M
	if Yz < z2 {
		eq = z2
		goto C
	}
	z4 = 0
	z5 = m.G1
	YA = *(*int32)(unsafe.Add(a, uint32(z5)+uint32(_consts[206])))
	YB = *(*int32)(unsafe.Add(a, uint32(z5)+uint32(_consts[104])))
	YC = m.Env.PyDict_SetItem(m, an, YA, YB)
	a = m.M
	if YC < z4 {
		eq = z4
		goto C
	}
	z6 = 0
	z7 = m.G1
	YD = *(*int32)(unsafe.Add(a, uint32(z7)+uint32(_consts[76])))
	YE = *(*int32)(unsafe.Add(a, uint32(z7)+uint32(_consts[207])))
	YF = m.Env.PyDict_SetItem(m, an, YD, YE)
	a = m.M
	if YF < z6 {
		eq = z6
		goto C
	}
	kE = 0
	ga = m.G1
	YG = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[208])))
	YH = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[51])))
	YI = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[1])))
	YJ = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[209])))
	cg = Fn4402(m, ga+722048, 8, YG, kE, YH, YI, YJ)
	a = m.M
	if cg == kE {
		eq = kE
		goto C
	}
	YK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cg)
	a = m.M
	YL = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(YL)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(cg)+64)) = kF
	z8 = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < z8 {
		goto ig
	}
	*(*int32)(unsafe.Add(a, uint32(kF))) = z8 + 1
ig:
	*(*int32)(unsafe.Add(a, uint32(cg)+76)) = an
	gb = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gb {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = gb + 1
	if gb == 1073741823 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = gb
	if gb != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cg
	eg = Fn4403(m, do, c+52, -2147483647)
	a = m.M
	z9 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < z9 {
		goto eu
	}
	Aa = z9 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = Aa
	if Aa != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
eu:
	Ab = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < Ab {
		goto ev
	}
	Ac = Ab + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = Ac
	if Ac != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
ev:
	if eg == 0 {
		goto cS
	}
	Ad = 0
	Ae = m.G1
	YM = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[1])))
	YN = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[208])))
	YO = m.Env.PyDict_SetItem(m, YM, YN, eg)
	a = m.M
	if !(Ad <= YO) {
		iz = 527
		iA = eg
		iB = 0
		iC = Ad
		goto W
	}
	Af = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < Af {
		goto ew
	}
	Ag = Af + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = Ag
	if Ag != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
ew:
	YP = m.G1
	YQ = *(*int32)(unsafe.Add(a, uint32(YP)+uint32(_consts[34])))
	dp = Fn4397(m, YQ)
	a = m.M
	if dp == 0 {
		goto cT
	}
	ao = m.Env.PyDict_New(m)
	a = m.M
	if ao == 0 {
		bk = 536
		bl = 0
		bm = dp
		goto s
	}
	Ah = 0
	Ai = m.G1
	YR = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[65])))
	YS = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[92])))
	YT = m.Env.PyDict_SetItem(m, ao, YR, YS)
	a = m.M
	if YT < Ah {
		ep = Ah
		goto D
	}
	Aj = 0
	Ak = m.G1
	YU = *(*int32)(unsafe.Add(a, uint32(Ak)+uint32(_consts[66])))
	YV = *(*int32)(unsafe.Add(a, uint32(Ak)+uint32(_consts[92])))
	YW = m.Env.PyDict_SetItem(m, ao, YU, YV)
	a = m.M
	if YW < Aj {
		ep = Aj
		goto D
	}
	Al = 0
	Am = m.G1
	YX = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[67])))
	YY = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[92])))
	YZ = m.Env.PyDict_SetItem(m, ao, YX, YY)
	a = m.M
	if YZ < Al {
		ep = Al
		goto D
	}
	An = 0
	Ao = m.G1
	Y0 = *(*int32)(unsafe.Add(a, uint32(Ao)+uint32(_consts[206])))
	Y1 = *(*int32)(unsafe.Add(a, uint32(Ao)+uint32(_consts[104])))
	Y2 = m.Env.PyDict_SetItem(m, ao, Y0, Y1)
	a = m.M
	if Y2 < An {
		ep = An
		goto D
	}
	Ap = 0
	Aq = m.G1
	Y3 = *(*int32)(unsafe.Add(a, uint32(Aq)+uint32(_consts[76])))
	Y4 = *(*int32)(unsafe.Add(a, uint32(Aq)+uint32(_consts[211])))
	Y5 = m.Env.PyDict_SetItem(m, ao, Y3, Y4)
	a = m.M
	if Y5 < Ap {
		ep = Ap
		goto D
	}
	kG = 0
	gc = m.G1
	Y6 = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[208])))
	Y7 = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[51])))
	Y8 = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[1])))
	Y9 = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[212])))
	ch = Fn4402(m, gc+722064, 8, Y6, kG, Y7, Y8, Y9)
	a = m.M
	if ch == kG {
		ep = kG
		goto D
	}
	Za = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ch)
	a = m.M
	Zb = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(Zb)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(ch)+64)) = kH
	Ar = *(*int32)(unsafe.Add(a, uint32(kH)))
	if 1073741823 < Ar {
		goto ih
	}
	*(*int32)(unsafe.Add(a, uint32(kH))) = Ar + 1
ih:
	*(*int32)(unsafe.Add(a, uint32(ch)+76)) = ao
	gd = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gd {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = gd + 1
	if gd == 1073741823 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = gd
	if gd != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ch
	eh = Fn4403(m, dp, c+52, -2147483647)
	a = m.M
	As = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < As {
		goto ex
	}
	At = As + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = At
	if At != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
ex:
	Au = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < Au {
		goto ey
	}
	Av = Au + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = Av
	if Av != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
ey:
	if eh == 0 {
		goto cT
	}
	Aw = 0
	Ax = m.G1
	Zc = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[1])))
	Zd = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[208])))
	Ze = m.Env.PyDict_SetItem(m, Zc, Zd, eh)
	a = m.M
	if !(Aw <= Ze) {
		iz = 536
		iA = eh
		iB = 0
		iC = Aw
		goto W
	}
	Ay = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < Ay {
		goto ez
	}
	Az = Ay + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = Az
	if Az != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
ez:
	ap = m.Env.PyDict_New(m)
	a = m.M
	if ap == 0 {
		g = 1
		h = 545
		goto a
	}
	AA = 0
	AB = m.G1
	Zf = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[65])))
	Zg = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[196])))
	Zh = m.Env.PyDict_SetItem(m, ap, Zf, Zg)
	a = m.M
	if Zh < AA {
		eo = AA
		goto E
	}
	AC = 0
	AD = m.G1
	Zi = *(*int32)(unsafe.Add(a, uint32(AD)+uint32(_consts[66])))
	Zj = *(*int32)(unsafe.Add(a, uint32(AD)+uint32(_consts[196])))
	Zk = m.Env.PyDict_SetItem(m, ap, Zi, Zj)
	a = m.M
	if Zk < AC {
		eo = AC
		goto E
	}
	AE = 0
	AF = m.G1
	Zl = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[67])))
	Zm = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[196])))
	Zn = m.Env.PyDict_SetItem(m, ap, Zl, Zm)
	a = m.M
	if Zn < AE {
		eo = AE
		goto E
	}
	AG = 0
	AH = m.G1
	Zo = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[206])))
	Zp = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[104])))
	Zq = m.Env.PyDict_SetItem(m, ap, Zo, Zp)
	a = m.M
	if Zq < AG {
		eo = AG
		goto E
	}
	AI = 0
	AJ = m.G1
	Zr = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[76])))
	Zs = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[213])))
	Zt = m.Env.PyDict_SetItem(m, ap, Zr, Zs)
	a = m.M
	if Zt < AI {
		eo = AI
		goto E
	}
	kI = 0
	ge = m.G1
	Zu = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[208])))
	Zv = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[51])))
	Zw = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[1])))
	Zx = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[214])))
	bM = Fn4402(m, ge+722080, 8, Zu, kI, Zv, Zw, Zx)
	a = m.M
	if bM == kI {
		eo = kI
		goto E
	}
	Zy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bM)
	a = m.M
	Zz = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(Zz)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(bM)+64)) = kJ
	AK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	if 1073741823 < AK {
		goto ii
	}
	*(*int32)(unsafe.Add(a, uint32(kJ))) = AK + 1
ii:
	*(*int32)(unsafe.Add(a, uint32(bM)+76)) = ap
	gf = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gf {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = gf + 1
	if gf == 1073741823 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = gf
	if gf != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
a1:
	AL = m.G1
	ZA = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[1])))
	ZB = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[208])))
	ZC = m.Env.PyDict_SetItem(m, ZA, ZB, bM)
	a = m.M
	if !(0 <= ZC) {
		bk = 545
		bl = 0
		bm = bM
		goto s
	}
	AM = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < AM {
		goto eA
	}
	AN = AM + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = AN
	if AN != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
eA:
	ZD = m.G1
	ZE = *(*int32)(unsafe.Add(a, uint32(ZD)+uint32(_consts[34])))
	dq = Fn4397(m, ZE)
	a = m.M
	if dq == 0 {
		goto cU
	}
	AO = 567
	aS = m.Env.PyDict_New(m)
	a = m.M
	if aS != 0 {
		goto fV
	}
	AP = AO
	AQ = dq
	goto fQ
fX:
	Ba = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < Ba {
		goto eB
	}
	Bb = Ba + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = Bb
	if Bb != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
eB:
	Z0 = m.G1
	Z1 = *(*int32)(unsafe.Add(a, uint32(Z0)+uint32(_consts[34])))
	aT = Fn4397(m, Z1)
	a = m.M
	if aT == 0 {
		goto cV
	}
	af = m.Env.PyDict_New(m)
	a = m.M
	if af != 0 {
		goto fS
	}
	Bc = 575
	Bd = aT
	goto cY
fU:
	Bs = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < Bs {
		goto eC
	}
	Bt = Bs + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = Bt
	if Bt != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
eC:
	aU = m.Env.PyDict_New(m)
	a = m.M
	if aU == 0 {
		g = 1
		h = 583
		goto a
	}
	Bu = m.G1
	aan = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[65])))
	aao = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[196])))
	aap = m.Env.PyDict_SetItem(m, aU, aan, aao)
	a = m.M
	if aap < 0 {
		goto O
	}
	Bv = m.G1
	aaq = *(*int32)(unsafe.Add(a, uint32(Bv)+uint32(_consts[66])))
	aar = *(*int32)(unsafe.Add(a, uint32(Bv)+uint32(_consts[196])))
	aas = m.Env.PyDict_SetItem(m, aU, aaq, aar)
	a = m.M
	if aas < 0 {
		goto O
	}
	Bw = m.G1
	aat = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[67])))
	aau = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[196])))
	aav = m.Env.PyDict_SetItem(m, aU, aat, aau)
	a = m.M
	if aav < 0 {
		goto O
	}
	Bx = m.G1
	aaw = *(*int32)(unsafe.Add(a, uint32(Bx)+uint32(_consts[76])))
	aax = *(*int32)(unsafe.Add(a, uint32(Bx)+uint32(_consts[215])))
	aay = m.Env.PyDict_SetItem(m, aU, aaw, aax)
	a = m.M
	if aay < 0 {
		goto O
	}
	gl = m.G1
	aaz = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[94])))
	By = 0
	aaA = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[51])))
	aaB = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[1])))
	aaC = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[216])))
	bN = Fn4402(m, gl+722128, 8, aaz, By, aaA, aaB, aaC)
	a = m.M
	if bN == By {
		goto O
	}
	aaD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bN)
	a = m.M
	aaE = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(aaE)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(bN)+64)) = kQ
	Bz = *(*int32)(unsafe.Add(a, uint32(kQ)))
	if 1073741823 < Bz {
		goto ij
	}
	*(*int32)(unsafe.Add(a, uint32(kQ))) = Bz + 1
ij:
	*(*int32)(unsafe.Add(a, uint32(bN)+76)) = aU
	gm = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gm {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = gm + 1
	if gm == 1073741823 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = gm
	if gm != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
a2:
	BA = 0
	BB = m.G1
	aaF = *(*int32)(unsafe.Add(a, uint32(BB)+uint32(_consts[1])))
	aaG = *(*int32)(unsafe.Add(a, uint32(BB)+uint32(_consts[94])))
	aaH = m.Env.PyDict_SetItem(m, aaF, aaG, bN)
	a = m.M
	if BA <= aaH {
		goto ik
	}
	el = 583
	em = BA
	en = bN
	goto F
O:
	bk = 583
	bl = 0
	bm = aU
	goto s
ik:
	BC = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < BC {
		goto eD
	}
	BD = BC + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = BD
	if BD != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
eD:
	ck = m.Env.PyDict_New(m)
	a = m.M
	if ck == 0 {
		g = 1
		h = 602
		goto a
	}
	BE = 0
	BF = m.G1
	aaI = *(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[76])))
	aaJ = *(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[97])))
	aaK = m.Env.PyDict_SetItem(m, ck, aaI, aaJ)
	a = m.M
	if aaK < BE {
		BT = BE
		goto eE
	}
	kR = 0
	gn = m.G1
	aaL = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[217])))
	aaM = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[51])))
	aaN = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[1])))
	aaO = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[218])))
	cl = Fn4402(m, gn+722144, 8, aaL, kR, aaM, aaN, aaO)
	a = m.M
	if cl == kR {
		BT = kR
		goto eE
	}
	aaP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+76)) = ck
	gp = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < gp {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = gp + 1
	if gp == 1073741823 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = gp
	if gp != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
a3:
	BG = m.G1
	aaQ = *(*int32)(unsafe.Add(a, uint32(BG)+uint32(_consts[1])))
	aaR = *(*int32)(unsafe.Add(a, uint32(BG)+uint32(_consts[217])))
	aaS = m.Env.PyDict_SetItem(m, aaQ, aaR, cl)
	a = m.M
	if 0 <= aaS {
		goto il
	}
	bk = 602
	bl = 0
	bm = cl
	goto s
eE:
	el = 602
	em = BT
	en = ck
	goto F
il:
	BH = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < BH {
		goto eF
	}
	BI = BH + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = BI
	if BI != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
eF:
	cm = m.Env.PyDict_New(m)
	a = m.M
	if cm == 0 {
		g = 1
		h = 614
		goto a
	}
	BJ = m.G1
	aaT = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[76])))
	aaU = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[93])))
	aaV = m.Env.PyDict_SetItem(m, cm, aaT, aaU)
	a = m.M
	if aaV < 0 {
		goto eG
	}
	gq = m.G1
	aaW = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[219])))
	BK = 0
	aaX = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[51])))
	aaY = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[1])))
	aaZ = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[220])))
	cn = Fn4402(m, gq+722160, 8, aaW, BK, aaX, aaY, aaZ)
	a = m.M
	if cn == BK {
		goto eG
	}
	aa0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cn)+76)) = cm
	gr = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < gr {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = gr + 1
	if gr == 1073741823 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = gr
	if gr != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
a4:
	BL = 0
	BM = m.G1
	aa1 = *(*int32)(unsafe.Add(a, uint32(BM)+uint32(_consts[1])))
	aa2 = *(*int32)(unsafe.Add(a, uint32(BM)+uint32(_consts[219])))
	aa3 = m.Env.PyDict_SetItem(m, aa1, aa2, cn)
	a = m.M
	if BL <= aa3 {
		goto im
	}
	el = 614
	em = BL
	en = cn
	goto F
eG:
	bk = 614
	bl = 0
	bm = cm
	goto s
im:
	BN = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < BN {
		goto eH
	}
	BO = BN + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = BO
	if BO != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
eH:
	ek = m.Env.PyDict_New(m)
	a = m.M
	if ek == 0 {
		goto b
	}
	BP = 0
	BQ = m.G1
	aa4 = *(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[1])))
	aa5 = *(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[221])))
	aa6 = m.Env.PyDict_SetItem(m, aa4, aa5, ek)
	a = m.M
	if !(BP <= aa6) {
		el = 1
		em = BP
		en = ek
		goto F
	}
	BR = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < BR {
		goto r
	}
	BS = BR + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = BS
	if BS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
	goto r
eM:
	abe = m.Env.PyErr_Occurred(m)
	a = m.M
	if abe != 0 {
		goto r
	}
	abf = m.G1
	abg = m.G3
	abh = *(*int32)(unsafe.Add(a, uint32(abg)))
	m.Env.PyErr_SetString(m, abh, abf+79905)
	a = m.M
	goto r
eO:
	EH = 0
	goto eP
}
func Fn7924(m *base.Module, l0 int32) int32 {
	a := m.M
	var vn, b, vo, iy, vp, vq, vr, iz, iA, e3, gz, iB, iC, iD, iE, iF int32
	var iG, gA, vs, vt, vu, vv, gB, iH, gC, iI, vw, iJ, gD, vx, iK, vy int32
	var iL, iM, iN, iO, iP, iQ, iR, gE, af, dz, iS, iT, gF, vz, vA, cf int32
	var e4, bt, vB, vC, iU, iV, vD, iW, iX, gG, dA, vE, vF, gH, e5, gI int32
	var gJ, e6, e7, gK, gL, e8, gM, vG, vH, iY, iZ, e9, vI, fa, i0, i1 int32
	var vJ, i2, i3, gN, fb, i4, vK, i5, i6, gO, gP, i7, i8, i9, ja, jb int32
	var gQ, a6, vL, vM, vN, jc, a7, vO, jd, vP, je, vQ, jf, vR, jg, vS int32
	var jh, vT, ji, vU, jj, vV, jk, dB, jl, jm, jn, jo, vW, vX, gR, vY int32
	var vZ, v0, jp, jq, jr, js, jt, ju, jv, v1, v2, v3, v4, v5, v6, gS int32
	var v7, v8, v9, wa, gT, wb, wc, jw, wd, we, wf, wg, wh, wi, wj, wk int32
	var wl, wm, wn, wo, wp, wq, wr, ws, wt, wu, wv, ww, wx, Q, gU, wy int32
	var wz, wA, wB, dC, wC, wD, cg, jx, wE, wF, wG, jy, jz, dD, wH, wI int32
	var ch, jA, wJ, wK, wL, jB, jC, dE, wM, wN, ci, jD, wO, wP, wQ, jE int32
	var jF, dF, wR, wS, cj, jG, wT, wU, wV, jH, jI, gV, wW, wX, gW, wY int32
	var au, jJ, jK, fc, jL, ck, jM, wZ, w0, w1, jN, jO, cl, jP, w2, w3 int32
	var w4, jQ, jR, jS, jT, gX, w5, w6, gY, w7, av, jU, jV, fd, jW, cm int32
	var jX, w8, w9, xa, jY, jZ, cn, j0, xb, xc, xd, j1, j2, j3, j4, j5 int32
	var xe, gZ, xf, bu, j6, xg, j7, co, j8, xh, xi, xj, j9, ka, kb, kc int32
	var kd, xk, g0, xl, bv, ke, xm, kf, cp, kg, xn, xo, xp, kh, ki, kj int32
	var kk, g1, xq, g2, xr, ag, g3, kl, km, cq, kn, cr, ko, xs, xt, xu int32
	var kp, kq, cs, kr, xv, xw, xx, ks, kt, ct, ku, xy, xz, xA, kv, kw int32
	var kx, ky, bw, xB, xC, xD, xE, xF, xG, xH, P, dG, kz, kA, kB, kC int32
	var aw, kD, cu, kE, xI, xJ, xK, kF, kG, cv, kH, xL, xM, xN, kI, kJ int32
	var cw, kK, xO, xP, xQ, kL, kM, cx, kN, xR, xS, xT, kO, kP, cy, kQ int32
	var xU, xV, xW, kR, kS, kT, kU, fe, xX, xY, xZ, kV, x0, ax, kW, kX int32
	var ff, kY, cz, kZ, x1, x2, x3, k0, k1, cA, k2, x4, x5, x6, k3, k4 int32
	var k5, k6, cB, x7, x8, x9, ya, cC, fg, yb, yc, g4, k7, cD, yd, ye int32
	var yf, k8, k9, la, lb, lc, yg, yh, a8, yi, ld, yj, le, yk, yl, bx int32
	var lf, lg, g5, ym, yn, yo, lh, li, lj, g6, yp, yq, g7, yr, aM, lk int32
	var ll, lm, cE, ln, ys, yt, yu, lo, lp, cF, lq, yv, yw, yx, lr, ls int32
	var lt, lu, g8, yy, yz, g9, yA, aN, lv, lw, lx, cG, ly, yB, yC, yD int32
	var lz, lA, cH, lB, yE, yF, yG, lC, lD, lE, lF, lG, yH, yI, a9, yJ int32
	var lH, yK, lI, yL, yM, by, lJ, lK, lL, yN, yO, yP, lM, lN, lO, lP int32
	var yQ, ha, yR, bz, lQ, yS, lR, cI, lS, yT, yU, yV, lT, lU, lV, lW int32
	var lX, yW, hb, yX, bA, lY, yY, lZ, cJ, l1, yZ, y0, y1, l2, l3, l4 int32
	var l5, l6, l7, y2, y3, dH, y4, y5, cK, l8, l9, ma, mb, y6, y7, y8 int32
	var mc, md, me, y9, za, dI, zb, zc, cL, mf, mg, hc, mh, zd, ze, zf int32
	var mi, mj, zg, cM, zh, cN, mk, ml, zi, cO, mm, mn, zj, cP, mo, mp int32
	var hd, mq, zk, zl, zm, mr, ms, zn, zo, cQ, zp, cR, mt, mu, zq, cS int32
	var mv, mw, he, mx, zr, zs, zt, my, mz, zu, zv, cT, T, mA, mB, mC int32
	var fh, i, bB, mD, mE, mF, k, cU, hf, mG, zw, zx, d, dJ, mH, zy int32
	var zz, mI, mJ, t, mK, an, mL, zA, zB, zC, mM, mN, zD, zE, zF, mO int32
	var mP, zG, zH, zI, mQ, mR, zJ, zK, zL, mS, mT, zM, zN, zO, mU, mV int32
	var zP, zQ, zR, mW, mX, zS, zT, zU, mY, mZ, zV, zW, zX, m0, m1, zY int32
	var zZ, z0, m2, m3, z1, z2, z3, z4, z5, z6, m4, z7, z8, m5, m6, m7 int32
	var m8, m9, z9, Aa, dK, bC, na, nb, Ab, Ac, Ad, nc, Ae, Af, nd, ne int32
	var nf, ng, nh, Ag, Ah, dL, bD, ni, nj, Ai, Aj, Ak, nk, Al, Am, nl int32
	var nm, nn, no, np, An, Ao, dM, bE, nq, nr, Ap, Aq, Ar, ns, As, At int32
	var nt, nu, nv, nw, nx, Au, Av, dN, bF, ny, nz, Aw, Ax, Ay, nA, Az int32
	var AA, nB, nC, nD, nE, nF, AB, AC, dO, bG, nG, nH, AD, AE, AF, nI int32
	var AG, AH, nJ, nK, nL, nM, nN, AI, AJ, dP, bH, nO, nP, AK, AL, AM int32
	var nQ, AN, AO, nR, nS, nT, nU, nV, AP, AQ, dQ, bI, nW, nX, AR, AS int32
	var AT, nY, AU, AV, nZ, n0, n1, n2, n3, AW, AX, dR, bJ, n4, n5, AY int32
	var AZ, A0, n6, A1, A2, n7, n8, n9, oa, ob, A3, A4, dS, bK, oc, od int32
	var A5, A6, A7, oe, A8, A9, of, og, oh, oi, oj, Ba, Bb, dT, bL, ok int32
	var ol, Bc, Bd, Be, om, Bf, Bg, on, oo, op, oq, Bh, Bi, bM, Bj, or int32
	var os, Bk, Bl, Bm, ot, ou, ov, ow, ox, oy, oz, oA, Bn, Bo, cV, U int32
	var cW, oB, oC, oD, hg, h, oE, oF, j, hh, oG, Bp, Bq, c, oH, Br int32
	var Bs, oI, oJ, ah, oK, oL, Bt, Bu, Bv, oM, oN, Bw, Bx, By, oO, oP int32
	var Bz, BA, BB, oQ, oR, BC, BD, BE, oS, oT, BF, BG, BH, oU, oV, BI int32
	var BJ, BK, BL, BM, BN, oW, BO, BP, oX, oY, oZ, o0, fi, BQ, BR, cX int32
	var o1, fj, BS, bN, o2, bO, o3, o4, o5, o6, BT, BU, BV, o7, BW, BX int32
	var o8, o9, pa, ay, R, pb, BY, BZ, B0, B1, pc, B2, B3, B4, B5, pd int32
	var B6, B7, B8, B9, hi, Ca, Cb, Cc, Cd, ad, pe, pf, Ce, Cf, Cg, pg int32
	var ph, Ch, Ci, Cj, pi, pj, Ck, Cl, Cm, pk, pl, Cn, Co, Cp, pm, pn int32
	var Cq, Cr, Cs, po, pp, Ct, Cu, Cv, pq, dU, Cw, Cx, Cy, Cz, aO, hj int32
	var CA, pr, ps, pt, pu, pv, pw, bP, px, py, CB, CC, CD, pz, CE, CF int32
	var pA, pB, fk, pC, pD, fl, aP, pE, pF, CG, CH, CI, hk, dV, CJ, CK int32
	var CL, CM, aQ, CN, dW, CO, CP, CQ, pG, CR, CS, pH, pI, pJ, pK, pL int32
	var cY, ai, pM, pN, CT, CU, CV, pO, pP, CW, CX, CY, pQ, pR, CZ, C0 int32
	var C1, hl, dX, C2, C3, C4, C5, aR, C6, dY, C7, C8, C9, pS, Da, Db int32
	var pT, pU, fm, pV, pW, fn, aS, pX, pY, Dc, Dd, De, hm, dZ, Df, Dg int32
	var Dh, Di, aT, Dj, d0, Dk, Dl, Dm, pZ, Dn, Do, p0, p1, p2, p3, p4 int32
	var fo, aU, p5, p6, Dp, Dq, Dr, hn, d1, Ds, Dt, Du, Dv, aV, Dw, d2 int32
	var Dx, Dy, Dz, p7, DA, DB, p8, p9, fp, qa, qb, d3, ao, qc, qd, DC int32
	var DD, DE, qe, qf, DF, DG, DH, ho, d4, DI, DJ, DK, DL, az, DM, DN int32
	var hp, qg, d5, DO, DP, DQ, qh, DR, DS, qi, qj, qk, ql, qm, d6, ap int32
	var qn, qo, DT, DU, DV, qp, qq, DW, DX, DY, hq, d7, DZ, D0, D1, D2 int32
	var aW, D3, d8, D4, D5, D6, qr, D7, D8, qs, qt, fq, qu, qv, hr, ba int32
	var qw, qx, D9, Ea, Eb, hs, d9, Ec, Ed, Ee, Ef, aX, Eg, ea, Eh, Ei int32
	var Ej, qy, Ek, El, qz, qA, qB, qC, qD, fr, bb, qE, qF, Em, En, Eo int32
	var fs, eb, Ep, Eq, Er, Es, bQ, Et, ec, qG, Eu, Ev, bR, qH, qI, Ew int32
	var Ex, Ey, qJ, Ez, EA, qK, qL, qM, qN, qO, qP, EB, EC, aq, ED, ft int32
	var EE, EF, cZ, EG, fu, EH, bS, qQ, ed, qR, qS, qT, qU, qV, c0, qW int32
	var qX, qY, qZ, EI, EJ, EK, ht, q0, q1, q2, q3, q4, q5, q6, q7, q8 int32
	var q9, EL, EM, bT, EN, EO, c1, c2, ra, rb, rc, rd, re, rf, V, hu int32
	var rg, rh, ri, r, c3, rj, rk, u, hv, rl, EP, EQ, l, rm, ER, ES int32
	var rn, ro, ae, rp, rq, ET, EU, EV, rr, rs, EW, EX, EY, rt, ru, EZ int32
	var E0, E1, rv, rw, E2, E3, E4, E5, E6, E7, rx, E8, E9, ry, rz, rA int32
	var rB, Fa, Fb, Fc, rC, Fd, Fe, Ff, Fg, rD, rE, Fh, Fi, rF, rG, rH int32
	var Fj, Fk, rI, hw, fv, aA, rJ, rK, Fl, Fm, Fn, rL, rM, Fo, Fp, Fq int32
	var rN, rO, Fr, Fs, Ft, hx, ee, Fu, Fv, Fw, Fx, bU, Fy, ef, rP, Fz int32
	var FA, bV, rQ, rR, rS, FB, FC, FD, rT, FE, FF, rU, rV, rW, rX, c4 int32
	var aj, rY, rZ, FG, FH, FI, r0, r1, FJ, FK, FL, r2, r3, FM, FN, FO int32
	var hy, eg, FP, FQ, FR, FS, aB, FT, FU, hz, r4, eh, FV, FW, FX, r5 int32
	var FY, FZ, r6, r7, r8, r9, sa, fw, aY, sb, sc, F0, F1, F2, hA, ei int32
	var F3, F4, F5, F6, aZ, F7, ej, F8, F9, Ga, sd, Gb, Gc, se, sf, sg int32
	var sh, ek, a0, si, sj, Gd, Ge, Gf, fx, el, Gg, Gh, Gi, Gj, bW, Gk int32
	var em, sk, Gl, Gm, bX, sl, sm, Gn, Go, Gp, sn, Gq, Gr, so, sp, sq int32
	var sr, ss, Gs, Gt, ar, Gu, fy, Gv, Gw, c5, Gx, hB, Gy, bY, st, en int32
	var su, sv, sw, sx, sy, c6, sz, sA, sB, sC, Gz, GA, GB, sD, sE, sF int32
	var sG, sH, sI, sJ, sK, sL, sM, GC, GD, c7, W, sN, sO, sP, fz, v int32
	var eo, sQ, sR, sS, x, sT, hC, sU, GE, GF, s, sV, GG, GH, sW, sX int32
	var O, sY, aC, GI, GJ, GK, GL, sZ, GM, GN, GO, GP, hD, GQ, GR, GS int32
	var GT, S, s0, s1, GU, GV, GW, s2, s3, GX, GY, GZ, s4, s5, G2, G4 int32
	var Ha, s6, s7, Hb, Hc, Hd, s8, s9, He, Hf, Hg, ep, ta, Hh, Hi, Hj int32
	var Hk, aD, tb, Hl, tc, td, te, tf, tg, th, Hm, Hn, Ho, ti, Hp, Hq int32
	var tj, tk, tl, tm, tn, Hr, Hs, bZ, to, bc, tp, tq, Ht, Hu, Hv, hE int32
	var eq, Hw, Hx, Hy, Hz, b0, HA, er, b1, tr, ts, tt, tu, tv, HB, HC int32
	var HD, tw, HE, HF, tx, hF, ty, tz, tA, HG, HH, b2, HI, tB, HJ, HK int32
	var HL, hG, tC, tD, tE, tF, tG, tH, tI, tJ, c8, tK, tL, HM, HN, HO int32
	var tM, tN, tO, hH, hI, tP, hJ, c9, da, db, dc, dd, de, df, hK, hL int32
	var hM, hN, hO, hP, tQ, fA, fB, fC, tR, fD, fE, fF, fG, fH, fI, tS int32
	var hQ, fJ, fK, es, et, tT, hR, hS, hT, hU, hV, hW, hX, dg, dh, tU int32
	var tV, hY, tW, tX, tY, tZ, t0, t1, t2, t3, t4, eu, bd, be, bf, bg int32
	var bh, bi, t5, di, dj, dk, dl, dm, dn, do, dp, t6, t7, fL, t8, fM int32
	var H, I, J, K, L, N, t9, ua, ub, uc, ud, ue, uf, dq, hZ, fN int32
	var fO, fP, ug, aE, h0, h1, h2, h3, h4, uh, dr, ds, dt, du, dv, dw int32
	var dx, fQ, fR, fS, fT, fU, fV, fW, fX, ui, b3, fY, fZ, f0, f1, f2 int32
	var f3, aF, aG, aH, aI, aJ, aK, aL, X, Y, Z, aa, ab, ac, uj, h5 int32
	var h6, h7, h8, h9, ia, ib, ic, uk, ul, um, un, f4, uo, up, uq, ur int32
	var id, ie, us, n, o, p, q, ev, ut, uu, ig, ih, ii, ij, b4, b5 int32
	var b6, b7, uv, f5, f6, f7, uw, a1, a2, a3, a4, dy, as, at, ux, uy int32
	var uz, uA, uB, uC, uD, uE, uF, uG, uH, uI, uJ, uK, uL, f8, ik, il int32
	var im, ak, al, am, uM, uN, uO, uP, uQ, uR, uS, uT, uU, in, io, ip int32
	var iq, ir, is, uV, ew, ex, ey, ez, eA, eB, eC, eD, uW, y, w, z int32
	var A, B, C, D, E, F, G, uX, uY, f9, ga, gb, gc, gd, ge, gf int32
	var gg, gh, uZ, u0, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, bj, bk int32
	var bl, bm, bn, bo, bp, bq, br, bs, u1, u2, eO, eP, eQ, eR, eS, eT int32
	var eU, eV, eW, gi, gj, gk, gl, gm, gn, gp, gq, gr, u3, u4, eX, eY int32
	var eZ, e0, e1, e2, b8, b9, u5, u6, u7, u8, gs, gt, gu, gv, gw, gx int32
	var u9, va, ca, cb, cc, cd, ce, vb, vc, vd, ve, vf, HP, HQ, HR, it int32
	var iu, vg, vh, f, e, g, HS, vi, HT, HU, iv, vj, gy, HV, vk, vl int32
	var HW, HX, HY, HZ, a5, H0, H1, vm, iw, ix int32
	var H2, H3, H4, H5, H6, H7 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = vw, Bj, CA, CN, C6, Dj, Dw, DM, D3, Eg, Et, ED, Fy, FT, F7, Gk
	_, _, _, _ = Gu, Hl, HA, HI
	vn = m.G0
	b = vn - 256
	m.G0 = b
	vo = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[222])))
	if iy == 0 {
		goto cZ
	}
	if iy != l0 {
		goto c0
	}
	iw = 0
	ix = b
aj:
	m.G0 = ix + 256
	return iw
cZ:
	iz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iz {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = iz + 1
c1:
	iA = m.G1
	*(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[222]))) = l0
	e3 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[223]))) = e3
	gz = 0
	if e3 != 0 {
		goto c2
	}
	f = 1
	e = b
	g = gz
a:
	HS = m.G1
	vi = *(*int32)(unsafe.Add(a, uint32(HS)+uint32(_consts[222])))
	if vi == 0 {
		goto c3
	}
	HT = m.G1
	HU = *(*int32)(unsafe.Add(a, uint32(HT)+uint32(_consts[223])))
	if g^1|base.B2i32(HU == 0) != 0 {
		gy = vi
		goto c4
	}
	iv = m.G1
	Fn7957(m, iv+25578, f, iv+1478)
	a = m.M
	vj = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[222])))
	if vj == 0 {
		a5 = e
		goto l
	}
	gy = vj
c4:
	HV = m.G1
	*(*int32)(unsafe.Add(a, uint32(HV)+uint32(_consts[222]))) = 0
	vk = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < vk {
		a5 = e
		goto l
	}
	vl = vk + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = vl
	if vl != 0 {
		a5 = e
		goto l
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
	a5 = e
l:
	H0 = m.G1
	H1 = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[222])))
	if H1 != 0 {
		goto c5
	}
	vm = -1
c6:
	iw = vm
	ix = a5
	goto aj
c0:
	vp = m.G1
	vq = m.G6
	vr = *(*int32)(unsafe.Add(a, uint32(vq)))
	m.Env.PyErr_SetString(m, vr, vp+119278)
	a = m.M
	iw = -1
	ix = b
	goto aj
c2:
	iB = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < iB {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = iB + 1
c7:
	iC = m.G1
	iD = m.Env.PyImport_AddModuleRef(m, iC+24715)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[224]))) = iD
	if iD == 0 {
		f = 1
		e = b
		g = gz
		goto a
	}
	iE = m.G1
	iF = m.Env.PyImport_AddModuleRef(m, iE+78811)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[225]))) = iF
	if iF == 0 {
		f = 1
		e = b
		g = gz
		goto a
	}
	iG = 0
	gA = m.G1
	vs = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[222])))
	vt = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[224])))
	vu = m.Env.PyObject_SetAttrString(m, vs, gA+104650, vt)
	a = m.M
	if !(iG <= vu) {
		f = 1
		e = b
		g = iG
		goto a
	}
	vv = m.G7
	gB = *(*int32)(unsafe.Add(a, uint32(vv)))
	if gB&-65536 == 51314688 {
		goto c8
	}
	iH = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(gB) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(gB)>>(uint(iH)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	gC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gC + 25583
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gC + 61061
	iI = b + 48
	vw = m.Env.PyOS_snprintf(m, iI, int32(200), gC+91543, b+iH)
	a = m.M
	iJ = 1
	gD = 0
	vx = m.Env.PyErr_WarnEx(m, gD, iI, iJ)
	a = m.M
	if vx < gD {
		f = iJ
		e = b
		g = gD
		goto a
	}
c8:
	iK = 0
	vy = m.G1
	iL = m.Env.PyTuple_New(m, iK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[226]))) = iL
	if iL == 0 {
		f = 1
		e = b
		g = iK
		goto a
	}
	iM = 0
	iN = m.G1
	iO = m.Env.PyBytes_FromStringAndSize(m, iN+123923, iM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[227]))) = iO
	if iO == 0 {
		f = 1
		e = b
		g = iM
		goto a
	}
	iP = 0
	iQ = m.G1
	iR = m.Env.PyUnicode_FromStringAndSize(m, iQ+123923, iP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[228]))) = iR
	if iR == 0 {
		f = 1
		e = b
		g = iP
		goto a
	}
	gE = 0
	af = m.Env.PyBytes_FromStringAndSize(m, gE, int32(4861))
	a = m.M
	if af == gE {
		f = 1
		e = b
		g = gE
		goto a
	}
	dz = af + 16
	iS = 0
	iT = iS
	gF = iS
c9:
	vz = m.G1
	vA = int32(*(*uint8)(unsafe.Add(a, uint32(vz+414528+gF))))
	cf = iT
	e4 = vA | 65280
	bt = gF + 1
da:
	if e4&1 == 0 {
		goto db
	}
	vB = m.G1
	vC = int32(*(*uint8)(unsafe.Add(a, uint32(vB+414528+bt))))
	*(*uint8)(unsafe.Add(a, uint32(dz+cf))) = uint8(vC)
	iU = 1
	e6 = cf + iU
	e7 = bt + iU
dc:
	if 4861 <= uint32(e6) {
		goto dd
	}
	if e4&512 == 0 {
		iT = e6
		gF = e7
		goto c9
	}
	cf = e6
	e4 = int32(uint32(e4) >> 1)
	bt = e7
	goto da
dd:
	if e7 != 3164 {
		goto de
	}
	gK = 0
	gL = gK
	e8 = gK
	gM = gK
df:
	vG = m.G1
	vH = int32(*(*uint16)(unsafe.Add(a, uint32(vG+413504+e8))))
	iY = vH & 1023
	iZ = 0
	e9 = m.Env.PyUnicode_DecodeUTF8(m, dz+gL, iY, iZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e9
	if e9 == iZ {
		fa = e9
		goto ak
	}
	if uint32(gM) < 38 {
		fa = e9
		goto ak
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	vI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	fa = vI
ak:
	if fa != 0 {
		goto dg
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < i0 {
		goto al
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = i1
	if i1 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
al:
	f = 1
	e = b
	g = 0
	goto a
db:
	iV = bt + 2
	vD = m.G1
	iW = vD + 414528 + bt
	iX = int32(*(*int8)(unsafe.Add(a, uint32(iW))))
	gG = iX & 255
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(iW+1))))
	if iX <= -1 {
		goto dh
	}
	gH = iV
	e5 = dA
	gI = gG
am:
	gJ = e5 + 3
	if gJ == 0 {
		goto di
	}
	base.MemoryCopy(m, dz+cf, dz+(cf-(gI+e5))+-3, gJ)
di:
	e6 = gJ + cf
	e7 = gH
	goto dc
dh:
	if !(base.I32_extend8_s(dA) < 0) {
		gH = iV
		e5 = dA & 31
		gI = dA<<2&384 + gG
		goto am
	}
	vE = m.G1
	vF = int32(*(*uint8)(unsafe.Add(a, uint32(vE+414528+bt+2))))
	gH = bt + 3
	e5 = vF
	gI = dA<<7&16256 + gG
	goto am
de:
	HP = m.G1
	HQ = m.G6
	HR = *(*int32)(unsafe.Add(a, uint32(HQ)))
	m.Env.PyErr_SetString(m, HR, HP+89834)
	a = m.M
	it = 1
	iu = 0
	vg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < vg {
		f = it
		e = b
		g = iu
		goto a
	}
	vh = vg + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = vh
	if vh != 0 {
		f = it
		e = b
		g = iu
		goto a
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	f = it
	e = b
	g = iu
	goto a
dj:
	gN = i2
	fb = -80
dk:
	i4 = m.G1
	vK = int32(*(*uint8)(unsafe.Add(a, uint32(i4+414448+fb+80))))
	i5 = vK & 127
	i6 = m.Env.PyBytes_FromStringAndSize(m, dz+gN, i5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i4+956708+fb+1368))) = i6
	if i6 != 0 {
		goto dl
	}
	gO = 1
	gP = 0
	i7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < i7 {
		f = gO
		e = b
		g = gP
		goto a
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = i8
	if i8 != 0 {
		f = gO
		e = b
		g = gP
		goto a
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	f = gO
	e = b
	g = gP
	goto a
dg:
	vJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(vJ+956708+e8+352))) = fa
	i2 = gL + iY
	i3 = gM + 1
	if i3 != 234 {
		gL = i2
		e8 = e8 + 4
		gM = i3
		goto df
	}
	goto dj
dm:
	ja = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ja {
		goto an
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jb
	if jb != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
an:
	gQ = 352
dn:
	a6 = 0
	vL = m.G1
	vM = *(*int32)(unsafe.Add(a, uint32(vL+956708+gQ)))
	vN = m.Env.PyObject_Hash(m, vM)
	a = m.M
	if vN == -1 {
		goto do
	}
	jc = gQ + 4
	if jc == 1368 {
		goto dp
	}
	gQ = jc
	goto dn
dl:
	i9 = fb + 4
	if i9 != 0 {
		gN = gN + i5
		fb = i9
		goto dk
	}
	goto dm
dp:
	a7 = 1
	vO = m.G1
	jd = m.Env.PyLong_FromLong(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[229]))) = jd
	if jd == 0 {
		f = a7
		e = b
		g = a6
		goto a
	}
	vP = m.G1
	je = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[230]))) = je
	if je == 0 {
		f = a7
		e = b
		g = a6
		goto a
	}
	vQ = m.G1
	jf = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[231]))) = jf
	if jf == 0 {
		f = a7
		e = b
		g = a6
		goto a
	}
	vR = m.G1
	jg = m.Env.PyLong_FromLong(m, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[232]))) = jg
	if jg == 0 {
		f = a7
		e = b
		g = a6
		goto a
	}
	vS = m.G1
	jh = m.Env.PyLong_FromLong(m, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[233]))) = jh
	if jh == 0 {
		f = a7
		e = b
		g = a6
		goto a
	}
	vT = m.G1
	ji = m.Env.PyLong_FromLong(m, int32(30))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[234]))) = ji
	if ji == 0 {
		f = a7
		e = b
		g = a6
		goto a
	}
	vU = m.G1
	jj = m.Env.PyLong_FromLong(m, int32(65536))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[235]))) = jj
	if jj == 0 {
		f = a7
		e = b
		g = a6
		goto a
	}
	vV = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = vV
	jk = 1
	dB = m.Env.PyTuple_Pack(m, jk, b)
	a = m.M
	if dB == 0 {
		goto dq
	}
	jl = m.G1
	jm = Fn7925(m, 0, jl+789688, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[236]))) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < jn {
		gR = jm
		goto dr
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = jo
	if jo != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
ds:
	vW = m.G1
	vX = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[236])))
	gR = vX
dr:
	if gR != 0 {
		jp = gR
		goto ao
	}
dq:
	vY = m.Env.PyErr_Occurred(m)
	a = m.M
	if vY == 0 {
		goto dt
	}
	f = 1
	e = b
	g = jk
	goto a
do:
	f = 1
	e = b
	g = a6
	goto a
ao:
	jq = m.G1
	jr = 0
	js = Fn7925(m, jp, jq+789768, jr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[237]))) = js
	if js == jr {
		goto du
	}
	jt = m.G1
	ju = 0
	jv = Fn7925(m, ju, jt+789788, ju)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[238]))) = jv
	if jv != 0 {
		goto dv
	}
du:
	v1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if v1 != 0 {
		goto c
	}
dv:
	v2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if v2 != 0 {
		goto c
	}
	v3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if v3 != 0 {
		goto c
	}
	v4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if v4 != 0 {
		goto c
	}
	v5 = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[239])))
	if v6 == 0 {
		goto dw
	}
	gS = m.G1
	v7 = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[222])))
	v8 = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[240])))
	v9 = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[241])))
	wa = m.Env.PyObject_SetAttr(m, v7, v8, v9)
	a = m.M
	if wa < 0 {
		goto c
	}
dw:
	gT = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if gT == 0 {
		goto c
	}
	wb = m.G1
	wc = m.Env.PyDict_GetItemString(m, gT, wb+25583)
	a = m.M
	if wc != 0 {
		goto dx
	}
	jw = m.G1
	wd = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[222])))
	we = m.Env.PyDict_SetItemString(m, gT, jw+25583, wd)
	a = m.M
	if we < 0 {
		goto c
	}
dx:
	wf = Fn7926(m)
	a = m.M
	if wf < 0 {
		goto c
	}
	wg = Fn7927(m)
	a = m.M
	if wg < 0 {
		goto c
	}
	wh = Fn7928(m)
	a = m.M
	if wh < 0 {
		goto c
	}
	wi = Fn7929(m)
	a = m.M
	if wi < 0 {
		goto c
	}
	wj = Fn7930(m)
	a = m.M
	if wj < 0 {
		goto c
	}
	wk = Fn7931(m)
	a = m.M
	if wk < 0 {
		goto c
	}
	wl = Fn7932(m)
	a = m.M
	if wl < 0 {
		goto c
	}
	wm = Fn7933(m)
	a = m.M
	if wm < 0 {
		goto c
	}
	wn = Fn7934(m)
	a = m.M
	if wn < 0 {
		goto c
	}
	wo = Fn7935(m)
	a = m.M
	if wo < 0 {
		goto c
	}
	wp = Fn7936(m)
	a = m.M
	if wp < 0 {
		goto c
	}
	wq = Fn7937(m)
	a = m.M
	if wq < 0 {
		goto c
	}
	wr = Fn7938(m)
	a = m.M
	if wr < 0 {
		goto c
	}
	ws = Fn7939(m)
	a = m.M
	if ws < 0 {
		goto c
	}
	wt = Fn7940(m)
	a = m.M
	if wt < 0 {
		goto c
	}
	wu = Fn7941(m)
	a = m.M
	if wu < 0 {
		goto c
	}
	wv = Fn7942(m)
	a = m.M
	if wv < 0 {
		goto c
	}
	ww = Fn7943(m)
	a = m.M
	if ww < 0 {
		goto c
	}
	wx = Fn7944(m)
	a = m.M
	if wx < 0 {
		goto c
	}
	Q = 1
	gU = m.G1
	wy = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[223])))
	wz = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[242])))
	wA = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[243])))
	wB = m.Env.PyDict_SetItem(m, wy, wz, wA)
	a = m.M
	if 0 <= wB {
		goto dy
	}
	f = 3
	e = b
	g = Q
	goto a
dt:
	vZ = m.G1
	v0 = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[236])))
	jp = v0
	goto ao
c:
	vf = 1
	f = vf
	e = b
	g = vf
	goto a
dy:
	dC = 0
	wC = m.G1
	wD = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[244])))
	cg = Fn7945(m, wD, dC, dC, dC, dC)
	a = m.M
	if cg == 0 {
		f = 10
		e = b
		g = Q
		goto a
	}
	jx = m.G1
	wE = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[223])))
	wF = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[244])))
	wG = m.Env.PyDict_SetItem(m, wE, wF, cg)
	a = m.M
	if 0 <= wG {
		goto dz
	}
	ak = 10
	al = cg
	am = dC
g:
	uM = ak
	uN = al
	uO = am
	uP = 0
dA:
	uQ = uM
	uR = uN
	uS = uO
	uT = 0
	uU = uP
dB:
	in = uQ
	io = uR
	ip = uS
	iq = uT
	ir = uU
	is = 0
ap:
	uV = 0
	ew = in
	ex = io
	ey = ip
	ez = iq
	eA = ir
	eB = uV
	eC = is
	eD = uV
y:
	uW = 0
	y = ew
	w = ex
	z = uW
	A = ey
	B = ez
	C = uW
	D = eA
	E = eB
	F = eC
	G = eD
d:
	uX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < uX {
		goto aq
	}
	uY = uX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = uY
	if uY != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aq:
	if C == 0 {
		eE = y
		eF = b
		eG = Q
		eH = z
		eI = A
		eJ = B
		eK = D
		eL = E
		eM = F
		eN = G
		goto G
	}
	f9 = y
	ga = z
	gb = A
	gc = B
	gd = C
	ge = D
	gf = E
	gg = F
	gh = G
dC:
	uZ = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < uZ {
		eE = f9
		eF = b
		eG = Q
		eH = ga
		eI = gb
		eJ = gc
		eK = ge
		eL = gf
		eM = gg
		eN = gh
		goto G
	}
	u0 = uZ + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = u0
	if u0 != 0 {
		eE = f9
		eF = b
		eG = Q
		eH = ga
		eI = gb
		eJ = gc
		eK = ge
		eL = gf
		eM = gg
		eN = gh
		goto G
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
	eE = f9
	eF = b
	eG = Q
	eH = ga
	eI = gb
	eJ = gc
	eK = ge
	eL = gf
	eM = gg
	eN = gh
G:
	if eH == 0 {
		eO = eE
		eP = eF
		eQ = eG
		eR = eI
		eS = eJ
		eT = eK
		eU = eL
		eV = eM
		eW = eN
		goto H
	}
	bj = eE
	bk = eF
	bl = eG
	bm = eH
	bn = eI
	bo = eJ
	bp = eK
	bq = eL
	br = eM
	bs = eN
u:
	u1 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < u1 {
		eO = bj
		eP = bk
		eQ = bl
		eR = bn
		eS = bo
		eT = bp
		eU = bq
		eV = br
		eW = bs
		goto H
	}
	u2 = u1 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = u2
	if u2 != 0 {
		eO = bj
		eP = bk
		eQ = bl
		eR = bn
		eS = bo
		eT = bp
		eU = bq
		eV = br
		eW = bs
		goto H
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	eO = bj
	eP = bk
	eQ = bl
	eR = bn
	eS = bo
	eT = bp
	eU = bq
	eV = br
	eW = bs
H:
	if eU == 0 {
		eX = eO
		eY = eP
		eZ = eQ
		e0 = eR
		e1 = eS
		e2 = eT
		b8 = eV
		b9 = eW
		goto I
	}
	gi = eO
	gj = eP
	gk = eQ
	gl = eR
	gm = eS
	gn = eT
	gp = eU
	gq = eV
	gr = eW
dD:
	u3 = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < u3 {
		eX = gi
		eY = gj
		eZ = gk
		e0 = gl
		e1 = gm
		e2 = gn
		b8 = gq
		b9 = gr
		goto I
	}
	u4 = u3 + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = u4
	if u4 != 0 {
		eX = gi
		eY = gj
		eZ = gk
		e0 = gl
		e1 = gm
		e2 = gn
		b8 = gq
		b9 = gr
		goto I
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
	eX = gi
	eY = gj
	eZ = gk
	e0 = gl
	e1 = gm
	e2 = gn
	b8 = gq
	b9 = gr
I:
	if b9 == 0 {
		goto J
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < u5 {
		goto J
	}
	u6 = u5 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = u6
	if u6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
J:
	if b8 == 0 {
		goto K
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < u7 {
		goto K
	}
	u8 = u7 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = u8
	if u8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
K:
	if e1 == 0 {
		ca = eX
		cb = eY
		cc = eZ
		cd = e0
		ce = e2
		goto L
	}
	gs = eX
	gt = eY
	gu = eZ
	gv = e0
	gw = e1
	gx = e2
dE:
	u9 = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < u9 {
		ca = gs
		cb = gt
		cc = gu
		cd = gv
		ce = gx
		goto L
	}
	va = u9 + -1
	*(*int32)(unsafe.Add(a, uint32(gw))) = va
	if va != 0 {
		ca = gs
		cb = gt
		cc = gu
		cd = gv
		ce = gx
		goto L
	}
	m.Env.X_Py_Dealloc(m, gw)
	a = m.M
	ca = gs
	cb = gt
	cc = gu
	cd = gv
	ce = gx
L:
	if ce == 0 {
		goto M
	}
	vb = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < vb {
		goto M
	}
	vc = vb + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = vc
	if vc != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
M:
	if cd == 0 {
		f = ca
		e = cb
		g = cc
		goto a
	}
	vd = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < vd {
		f = ca
		e = cb
		g = cc
		goto a
	}
	ve = vd + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = ve
	if ve != 0 {
		f = ca
		e = cb
		g = cc
		goto a
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	f = ca
	e = cb
	g = cc
	goto a
dz:
	jy = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jy {
		goto ar
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = jz
	if jz != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
ar:
	dD = 0
	wH = m.G1
	wI = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[245])))
	ch = Fn7945(m, wI, dD, dD, dD, dD)
	a = m.M
	if ch == 0 {
		f = 11
		e = b
		g = Q
		goto a
	}
	jA = m.G1
	wJ = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[223])))
	wK = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[245])))
	wL = m.Env.PyDict_SetItem(m, wJ, wK, ch)
	a = m.M
	if !(0 <= wL) {
		ak = 11
		al = ch
		am = dD
		goto g
	}
	jB = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < jB {
		goto as
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = jC
	if jC != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
as:
	dE = 0
	wM = m.G1
	wN = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[246])))
	ci = Fn7945(m, wN, dE, dE, dE, dE)
	a = m.M
	if ci == 0 {
		f = 12
		e = b
		g = Q
		goto a
	}
	jD = m.G1
	wO = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[223])))
	wP = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[246])))
	wQ = m.Env.PyDict_SetItem(m, wO, wP, ci)
	a = m.M
	if !(0 <= wQ) {
		ak = 12
		al = ci
		am = dE
		goto g
	}
	jE = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < jE {
		goto at
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = jF
	if jF != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
at:
	dF = 0
	wR = m.G1
	wS = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[247])))
	cj = Fn7945(m, wS, dF, dF, dF, dF)
	a = m.M
	if cj == 0 {
		f = 13
		e = b
		g = Q
		goto a
	}
	jG = m.G1
	wT = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[223])))
	wU = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[247])))
	wV = m.Env.PyDict_SetItem(m, wT, wU, cj)
	a = m.M
	if !(0 <= wV) {
		ak = 13
		al = cj
		am = dF
		goto g
	}
	jH = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < jH {
		goto au
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = jI
	if jI != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
au:
	gV = m.G1
	wW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = wW
	wX = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = wX
	gW = 0
	wY = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[250])))
	au = Fn7945(m, wY, b+48, 2, gW, gW)
	a = m.M
	if au == 0 {
		f = 14
		e = b
		g = Q
		goto a
	}
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[249])))
	fc = 14
	jL = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[248])))
	ck = Fn7946(m, au, jL)
	a = m.M
	if ck == 0 {
		ik = fc
		il = au
		im = gW
		goto N
	}
	jM = 0
	wZ = m.G1
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[223])))
	w1 = m.Env.PyDict_SetItem(m, w0, jL, ck)
	a = m.M
	if w1 < jM {
		ux = fc
		uy = au
		uz = ck
		uA = jM
		goto av
	}
	jN = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jN {
		goto aw
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = jO
	if jO != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aw:
	cl = Fn7946(m, au, jK)
	a = m.M
	if cl == 0 {
		as = fc
		at = au
		goto h
	}
	jP = 0
	w2 = m.G1
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[223])))
	w4 = m.Env.PyDict_SetItem(m, w3, jK, cl)
	a = m.M
	if w4 < jP {
		a1 = fc
		a2 = au
		a3 = cl
		a4 = jP
		goto k
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < jQ {
		goto ax
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = jR
	if jR != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
ax:
	jS = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jS {
		goto ay
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jT
	if jT != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ay:
	gX = m.G1
	w5 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w5
	w6 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w6
	gY = 0
	w7 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[253])))
	av = Fn7945(m, w7, b+48, 2, gY, gY)
	a = m.M
	if av != 0 {
		goto dF
	}
	f = 15
	e = b
	g = Q
	goto a
N:
	uM = ik
	uN = il
	uO = 0
	uP = im
	goto dA
az:
	f8 = 0
	y = uG
	w = uH
	z = f8
	A = uI
	B = uJ
	C = uK
	D = uL
	E = f8
	F = f8
	G = f8
	goto d
aA:
	uG = uB
	uH = uC
	uI = uD
	uJ = 0
	uK = uE
	uL = uF
	goto az
av:
	uB = ux
	uC = uy
	uD = 0
	uE = uz
	uF = uA
	goto aA
h:
	ak = as
	al = at
	am = 0
	goto g
k:
	dy = 0
	y = a1
	w = a2
	z = dy
	A = dy
	B = dy
	C = a3
	D = dy
	E = a4
	F = dy
	G = dy
	goto d
dF:
	jU = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[252])))
	fd = 15
	jW = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[251])))
	cm = Fn7946(m, av, jW)
	a = m.M
	if cm == 0 {
		ik = fd
		il = av
		im = gY
		goto N
	}
	jX = 0
	w8 = m.G1
	w9 = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[223])))
	xa = m.Env.PyDict_SetItem(m, w9, jW, cm)
	a = m.M
	if xa < jX {
		ux = fd
		uy = av
		uz = cm
		uA = jX
		goto av
	}
	jY = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < jY {
		goto aB
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = jZ
	if jZ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
aB:
	cn = Fn7946(m, av, jV)
	a = m.M
	if cn == 0 {
		as = fd
		at = av
		goto h
	}
	j0 = 0
	xb = m.G1
	xc = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[223])))
	xd = m.Env.PyDict_SetItem(m, xc, jV, cn)
	a = m.M
	if xd < j0 {
		a1 = fd
		a2 = av
		a3 = cn
		a4 = j0
		goto k
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < j1 {
		goto aC
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = j2
	if j2 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
aC:
	j3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < j3 {
		goto aD
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = j4
	if j4 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aD:
	j5 = m.G1
	xe = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = xe
	gZ = 0
	xf = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[255])))
	bu = Fn7945(m, xf, b+48, 1, gZ, gZ)
	a = m.M
	if bu == 0 {
		f = 16
		e = b
		g = 1
		goto a
	}
	j6 = 16
	xg = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[254])))
	co = Fn7946(m, bu, j7)
	a = m.M
	if co == 0 {
		ik = j6
		il = bu
		im = gZ
		goto N
	}
	j8 = 0
	xh = m.G1
	xi = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[223])))
	xj = m.Env.PyDict_SetItem(m, xi, j7, co)
	a = m.M
	if xj < j8 {
		a1 = j6
		a2 = bu
		a3 = co
		a4 = j8
		goto k
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < j9 {
		goto aE
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = ka
	if ka != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
aE:
	kb = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < kb {
		goto aF
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = kc
	if kc != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aF:
	kd = m.G1
	xk = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = xk
	g0 = 0
	xl = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[246])))
	bv = Fn7945(m, xl, b+48, 1, g0, g0)
	a = m.M
	if bv == 0 {
		f = 17
		e = b
		g = 1
		goto a
	}
	ke = 17
	xm = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[256])))
	cp = Fn7946(m, bv, kf)
	a = m.M
	if cp == 0 {
		f5 = ke
		f6 = bv
		f7 = g0
		goto z
	}
	kg = 0
	xn = m.G1
	xo = *(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[223])))
	xp = m.Env.PyDict_SetItem(m, xo, kf, cp)
	a = m.M
	if xp < kg {
		a1 = ke
		a2 = bv
		a3 = cp
		a4 = kg
		goto k
	}
	kh = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < kh {
		goto aG
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = ki
	if ki != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
aG:
	kj = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < kj {
		goto aH
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = kk
	if kk != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aH:
	g1 = m.G1
	xq = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = xq
	H2 = *(*int64)(unsafe.Add(a, uint32(g1)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = H2
	g2 = 0
	xr = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[259])))
	ag = Fn7945(m, xr, b+48, 3, g2, g2)
	a = m.M
	if ag != 0 {
		goto dG
	}
	f = 18
	e = b
	g = 1
	goto a
z:
	uw = 0
	uQ = f5
	uR = f6
	uS = uw
	uT = f7
	uU = uw
	goto dB
dG:
	g3 = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[260])))
	km = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[258])))
	cq = 18
	kn = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[257])))
	cr = Fn7946(m, ag, kn)
	a = m.M
	if cr == 0 {
		f5 = cq
		f6 = ag
		f7 = g2
		goto z
	}
	ko = 0
	xs = m.G1
	xt = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[223])))
	xu = m.Env.PyDict_SetItem(m, xt, kn, cr)
	a = m.M
	if xu < ko {
		b4 = cq
		b5 = ag
		b6 = ko
		b7 = cr
		goto n
	}
	kp = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < kp {
		goto aI
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = kq
	if kq != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
aI:
	cs = Fn7946(m, ag, km)
	a = m.M
	if cs == 0 {
		as = cq
		at = ag
		goto h
	}
	kr = 0
	xv = m.G1
	xw = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[223])))
	xx = m.Env.PyDict_SetItem(m, xw, km, cs)
	a = m.M
	if xx < kr {
		b4 = cq
		b5 = ag
		b6 = kr
		b7 = cs
		goto n
	}
	ks = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ks {
		goto aJ
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = kt
	if kt != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
aJ:
	ct = Fn7946(m, ag, kl)
	a = m.M
	if ct == 0 {
		as = cq
		at = ag
		goto h
	}
	ku = 0
	xy = m.G1
	xz = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[223])))
	xA = m.Env.PyDict_SetItem(m, xz, kl, ct)
	a = m.M
	if xA < ku {
		a1 = cq
		a2 = ag
		a3 = ct
		a4 = ku
		goto k
	}
	kv = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < kv {
		goto aK
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = kw
	if kw != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
aK:
	kx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < kx {
		goto aL
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ky
	if ky != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aL:
	bw = m.G1
	xB = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = xB
	xC = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = xC
	xD = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = xD
	xE = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = xE
	xF = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = xF
	xG = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[266])))
	xH = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[267])))
	P = Fn7945(m, xG, b+48, 5, xH, 2)
	a = m.M
	if P != 0 {
		goto dH
	}
	f = 20
	e = b
	g = 1
	goto a
n:
	uv = 0
	uG = b4
	uH = b5
	uI = uv
	uJ = b6
	uK = b7
	uL = uv
	goto az
dH:
	dG = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[265])))
	kA = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[264])))
	kB = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[263])))
	kC = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[262])))
	aw = 20
	kD = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[261])))
	cu = Fn7946(m, P, kD)
	a = m.M
	if cu == 0 {
		as = aw
		at = P
		goto h
	}
	kE = 0
	xI = m.G1
	xJ = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[223])))
	xK = m.Env.PyDict_SetItem(m, xJ, kD, cu)
	a = m.M
	if xK < kE {
		b4 = aw
		b5 = P
		b6 = kE
		b7 = cu
		goto n
	}
	kF = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < kF {
		goto aM
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = kG
	if kG != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
aM:
	cv = Fn7946(m, P, kC)
	a = m.M
	if cv == 0 {
		as = aw
		at = P
		goto h
	}
	kH = 0
	xL = m.G1
	xM = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[223])))
	xN = m.Env.PyDict_SetItem(m, xM, kC, cv)
	a = m.M
	if xN < kH {
		b4 = aw
		b5 = P
		b6 = kH
		b7 = cv
		goto n
	}
	kI = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < kI {
		goto aN
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = kJ
	if kJ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
aN:
	cw = Fn7946(m, P, kB)
	a = m.M
	if cw == 0 {
		as = aw
		at = P
		goto h
	}
	kK = 0
	xO = m.G1
	xP = *(*int32)(unsafe.Add(a, uint32(xO)+uint32(_consts[223])))
	xQ = m.Env.PyDict_SetItem(m, xP, kB, cw)
	a = m.M
	if xQ < kK {
		b4 = aw
		b5 = P
		b6 = kK
		b7 = cw
		goto n
	}
	kL = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < kL {
		goto aO
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = kM
	if kM != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
aO:
	cx = Fn7946(m, P, kA)
	a = m.M
	if cx == 0 {
		as = aw
		at = P
		goto h
	}
	kN = 0
	xR = m.G1
	xS = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[223])))
	xT = m.Env.PyDict_SetItem(m, xS, kA, cx)
	a = m.M
	if xT < kN {
		b4 = aw
		b5 = P
		b6 = kN
		b7 = cx
		goto n
	}
	kO = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < kO {
		goto aP
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = kP
	if kP != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
aP:
	cy = Fn7946(m, P, kz)
	a = m.M
	if cy == 0 {
		as = aw
		at = P
		goto h
	}
	kQ = 0
	xU = m.G1
	xV = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[223])))
	xW = m.Env.PyDict_SetItem(m, xV, kz, cy)
	a = m.M
	if xW < kQ {
		a1 = aw
		a2 = P
		a3 = cy
		a4 = kQ
		goto k
	}
	kR = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < kR {
		goto aQ
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = kS
	if kS != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
aQ:
	kT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < kT {
		goto aR
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = kU
	if kU != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aR:
	fe = m.G1
	xX = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = xX
	xY = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = xY
	xZ = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[270])))
	kV = 2
	x0 = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[271])))
	ax = Fn7945(m, xZ, b+48, kV, x0, kV)
	a = m.M
	if ax == 0 {
		f = 27
		e = b
		g = 1
		goto a
	}
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[269])))
	ff = 27
	kY = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[268])))
	cz = Fn7946(m, ax, kY)
	a = m.M
	if cz == 0 {
		as = ff
		at = ax
		goto h
	}
	kZ = 0
	x1 = m.G1
	x2 = *(*int32)(unsafe.Add(a, uint32(x1)+uint32(_consts[223])))
	x3 = m.Env.PyDict_SetItem(m, x2, kY, cz)
	a = m.M
	if x3 < kZ {
		b4 = ff
		b5 = ax
		b6 = kZ
		b7 = cz
		goto n
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < k0 {
		goto aS
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = k1
	if k1 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
aS:
	cA = Fn7946(m, ax, kX)
	a = m.M
	if cA == 0 {
		as = ff
		at = ax
		goto h
	}
	k2 = 0
	x4 = m.G1
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[223])))
	x6 = m.Env.PyDict_SetItem(m, x5, kX, cA)
	a = m.M
	if x6 < k2 {
		a1 = ff
		a2 = ax
		a3 = cA
		a4 = k2
		goto k
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < k3 {
		goto aT
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = k4
	if k4 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
aT:
	k5 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < k5 {
		goto aU
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = k6
	if k6 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aU:
	cB = m.G1
	H3 = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H3
	H4 = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H4
	x7 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x7
	x8 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x8
	x9 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[276])))
	ya = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[277])))
	cC = Fn7945(m, x9, b+48, 6, ya, 2)
	a = m.M
	if cC == 0 {
		f = 28
		e = b
		g = 1
		goto a
	}
	fg = m.G1
	H5 = *(*int64)(unsafe.Add(a, uint32(fg)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H5
	H6 = *(*int64)(unsafe.Add(a, uint32(fg)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H6
	yb = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = yb
	yc = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = yc
	g4 = 0
dI:
	k7 = *(*int32)(unsafe.Add(a, uint32(b+48+g4)))
	cD = Fn7946(m, cC, k7)
	a = m.M
	if cD == 0 {
		goto aV
	}
	yd = m.G1
	ye = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[223])))
	yf = m.Env.PyDict_SetItem(m, ye, k7, cD)
	a = m.M
	if yf < 0 {
		goto aV
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < k8 {
		goto aW
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = k9
	if k9 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
aW:
	la = g4 + 4
	if la != 24 {
		g4 = la
		goto dI
	}
	lb = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < lb {
		goto aX
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = lc
	if lc != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
aX:
	yg = m.G1
	yh = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[247])))
	a8 = Fn7947(m, yh)
	a = m.M
	if a8 != 0 {
		goto dJ
	}
	f = 37
	e = b
	g = 1
	goto a
O:
	uB = ig
	uC = ih
	uD = ii
	uE = ij
	uF = 0
	goto aA
aY:
	ig = 38
	ih = ut
	ii = uu
	ij = aM
	goto O
b:
	ev = 0
	f9 = n
	ga = o
	gb = ev
	gc = ev
	gd = p
	ge = ev
	gf = q
	gg = ev
	gh = ev
	goto dC
P:
	us = 0
	n = id
	o = us
	p = ie
	q = us
	goto b
aZ:
	ig = 40
	ih = uq
	ii = ur
	ij = aN
	goto O
a0:
	n = 50
	o = uo
	p = up
	q = 0
	goto b
a1:
	f4 = 0
	y = ul
	w = um
	z = i
	A = f4
	B = f4
	C = k
	D = f4
	E = d
	F = f4
	G = un
	goto d
a2:
	n = 53
	o = i
	p = k
	q = d
	goto b
Q:
	uk = 0
	y = h5
	w = h6
	z = h7
	A = h8
	B = h9
	C = ia
	D = ib
	E = ic
	F = uk
	G = uk
	goto d
f:
	uj = 0
	h5 = X
	h6 = Y
	h7 = Z
	h8 = uj
	h9 = aa
	ia = ab
	ib = uj
	ic = ac
	goto Q
i:
	h5 = aF
	h6 = aG
	h7 = aH
	h8 = aI
	h9 = 0
	ia = aJ
	ib = aK
	ic = aL
	goto Q
A:
	aF = fY
	aG = fZ
	aH = f0
	aI = f1
	aJ = f2
	aK = 0
	aL = f3
	goto i
o:
	X = 82
	Y = c
	Z = j
	aa = b3
	ab = ah
	ac = h
	goto f
B:
	ui = 0
	y = fQ
	w = fR
	z = fS
	A = fT
	B = fU
	C = ui
	D = fV
	E = fW
	F = fX
	G = ui
	goto d
p:
	fQ = dr
	fR = ds
	fS = dt
	fT = du
	fU = dv
	fV = dw
	fW = dx
	fX = 0
	goto B
R:
	uh = 0
	dr = h0
	ds = h1
	dt = h2
	du = uh
	dv = uh
	dw = h3
	dx = h4
	goto p
j:
	h0 = aE
	h1 = c
	h2 = j
	h3 = 0
	h4 = h
	goto R
C:
	ug = 0
	fQ = fN
	fR = c
	fS = j
	fT = fO
	fU = ug
	fV = ug
	fW = h
	fX = fP
	goto B
q:
	hZ = 0
	y = ay
	w = c
	z = j
	A = hZ
	B = dq
	C = R
	D = hZ
	E = h
	F = ad
	G = hZ
	goto d
a3:
	uf = 0
	dr = ua
	ds = ub
	dt = uc
	du = uf
	dv = ud
	dw = uf
	dx = ue
	goto p
e:
	t9 = 0
	fQ = H
	fR = I
	fS = J
	fT = t9
	fU = K
	fV = t9
	fW = L
	fX = N
	goto B
a4:
	fM = 0
	y = hr
	w = c
	z = j
	A = fM
	B = fM
	C = fM
	D = fM
	E = h
	F = ba
	G = t8
	goto d
a5:
	fL = 0
	y = fr
	w = c
	z = j
	A = fL
	B = fL
	C = bb
	D = fL
	E = h
	F = t7
	G = fL
	goto d
r:
	t6 = 0
	y = di
	w = dj
	z = dk
	A = dl
	B = dm
	C = t6
	D = dn
	E = do
	F = t6
	G = dp
	goto d
m:
	t5 = 0
	di = bd
	dj = be
	dk = bf
	dl = t5
	dm = bg
	dn = t5
	do = bh
	dp = bi
	goto r
a6:
	eu = 0
	gi = t3
	gj = b
	gk = Q
	gl = eu
	gm = eu
	gn = eu
	gp = t4
	gq = eu
	gr = eu
	goto dD
a7:
	t2 = 0
	bj = tW
	bk = b
	bl = Q
	bm = tX
	bn = tY
	bo = tZ
	bp = t0
	bq = t1
	br = t2
	bs = t2
	goto u
a8:
	hY = 0
	tW = 318
	tX = tU
	tY = hY
	tZ = hY
	t0 = hY
	t1 = tV
	goto a7
s:
	H = 318
	I = u
	J = dg
	K = l
	L = r
	N = dh
	goto e
S:
	ew = hR
	ex = hS
	ey = hT
	ez = hU
	eA = hV
	eB = hW
	eC = hX
	eD = 0
	goto y
v:
	tT = 0
	hR = es
	hS = u
	hT = tT
	hU = l
	hV = et
	hW = r
	hX = tT
	goto S
D:
	fK = 0
	y = fv
	w = u
	z = fK
	A = fK
	B = l
	C = aA
	D = fK
	E = r
	F = fJ
	G = fK
	goto d
T:
	es = hQ
	et = 0
	goto v
E:
	tS = 0
	fQ = fD
	fR = fE
	fS = fF
	fT = tS
	fU = fG
	fV = tS
	fW = fH
	fX = fI
	goto B
F:
	tR = 0
	ew = fA
	ex = u
	ey = tR
	ez = l
	eA = tR
	eB = r
	eC = fB
	eD = fC
	goto y
U:
	tQ = 0
	hR = hL
	hS = hM
	hT = tQ
	hU = hN
	hV = tQ
	hW = hO
	hX = hP
	goto S
t:
	hK = 0
	y = c9
	w = da
	z = db
	A = hK
	B = dc
	C = dd
	D = hK
	E = de
	F = hK
	G = df
	goto d
a9:
	hJ = 0
	y = to
	w = bZ
	z = s
	A = hJ
	B = v
	C = hJ
	D = hJ
	E = x
	F = bc
	G = tP
	goto d
V:
	tW = hH
	tX = s
	tY = 0
	tZ = v
	t0 = hI
	t1 = x
	goto a7
ba:
	hH = tO
	hI = 0
	goto V
aV:
	ig = 28
	ih = cC
	ii = 0
	ij = cD
	goto O
dJ:
	yi = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(yi)+uint32(_consts[278])))
	yj = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	le = *(*int32)(unsafe.Add(a, uint32(yj)+72))
	if le == 0 {
		goto dK
	}
	yk = m.T0[le].(func(*base.Module, int32, int32) int32)(m, a8, ld)
	a = m.M
	bx = yk
dL:
	if bx != 0 {
		goto dM
	}
	ak = 37
	al = a8
	am = 0
	goto g
dK:
	yl = m.Env.PyObject_GetAttr(m, a8, ld)
	a = m.M
	bx = yl
	goto dL
dM:
	lf = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < lf {
		goto bb
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = lg
	if lg != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bb:
	g5 = 0
	ym = m.G1
	yn = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[279])))
	yo = m.Env.PyObject_RichCompare(m, bx, yn, int32(5))
	a = m.M
	lh = Fn7948(m, yo)
	a = m.M
	if !(g5 <= lh) {
		n = 37
		o = g5
		p = bx
		q = 0
		goto b
	}
	li = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < li {
		goto bc
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = lj
	if lj != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bc:
	if lh == 0 {
		goto dN
	}
	g6 = m.G1
	yp = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = yp
	yq = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = yq
	g7 = 0
	yr = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[259])))
	aM = Fn7945(m, yr, b+48, 2, g7, g7)
	a = m.M
	if aM != 0 {
		goto dO
	}
	f = 38
	e = b
	g = 1
	goto a
w:
	yH = m.G1
	yI = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[247])))
	a9 = Fn7947(m, yI)
	a = m.M
	if a9 != 0 {
		goto dP
	}
	f = 42
	e = b
	g = 1
	goto a
bd:
	m.Env.X_Py_Dealloc(m, lG)
	a = m.M
	goto w
dN:
	g8 = m.G1
	yy = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = yy
	yz = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = yz
	g9 = 0
	yA = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[282])))
	aN = Fn7945(m, yA, b+48, 2, g9, g9)
	a = m.M
	if aN != 0 {
		goto dQ
	}
	f = 40
	e = b
	g = 1
	goto a
dO:
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[281])))
	lm = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[280])))
	cE = Fn7946(m, aM, lm)
	a = m.M
	if cE == 0 {
		n = 38
		o = 0
		p = aM
		q = g7
		goto b
	}
	ln = 0
	ys = m.G1
	yt = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[223])))
	yu = m.Env.PyDict_SetItem(m, yt, lm, cE)
	a = m.M
	if yu < ln {
		ut = cE
		uu = ln
		goto aY
	}
	lo = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < lo {
		goto be
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = lp
	if lp != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
be:
	cF = Fn7946(m, aM, ll)
	a = m.M
	if cF == 0 {
		id = 38
		ie = aM
		goto P
	}
	lq = 0
	yv = m.G1
	yw = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[223])))
	yx = m.Env.PyDict_SetItem(m, yw, ll, cF)
	a = m.M
	if yx < lq {
		ut = cF
		uu = lq
		goto aY
	}
	lr = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < lr {
		goto bf
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = ls
	if ls != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
bf:
	lt = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < lt {
		goto w
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = lu
	if lu == 0 {
		lG = aM
		goto bd
	}
	goto w
dQ:
	lv = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[281])))
	lx = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[280])))
	cG = Fn7946(m, aN, lx)
	a = m.M
	if cG == 0 {
		n = 40
		o = 0
		p = aN
		q = g9
		goto b
	}
	ly = 0
	yB = m.G1
	yC = *(*int32)(unsafe.Add(a, uint32(yB)+uint32(_consts[223])))
	yD = m.Env.PyDict_SetItem(m, yC, lx, cG)
	a = m.M
	if yD < ly {
		uq = cG
		ur = ly
		goto aZ
	}
	lz = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < lz {
		goto bg
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = lA
	if lA != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
bg:
	cH = Fn7946(m, aN, lw)
	a = m.M
	if cH == 0 {
		id = 40
		ie = aN
		goto P
	}
	lB = 0
	yE = m.G1
	yF = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[223])))
	yG = m.Env.PyDict_SetItem(m, yF, lw, cH)
	a = m.M
	if yG < lB {
		uq = cH
		ur = lB
		goto aZ
	}
	lC = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < lC {
		goto bh
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = lD
	if lD != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
bh:
	lE = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < lE {
		goto w
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = lF
	if lF != 0 {
		goto w
	}
	lG = aN
	goto bd
dP:
	yJ = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[278])))
	yK = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	lI = *(*int32)(unsafe.Add(a, uint32(yK)+72))
	if lI == 0 {
		goto dR
	}
	yL = m.T0[lI].(func(*base.Module, int32, int32) int32)(m, a9, lH)
	a = m.M
	by = yL
dS:
	if by != 0 {
		goto dT
	}
	n = 42
	o = g5
	p = a9
	q = 0
	goto b
dR:
	yM = m.Env.PyObject_GetAttr(m, a9, lH)
	a = m.M
	by = yM
	goto dS
dT:
	lJ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < lJ {
		goto bi
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = lK
	if lK != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bi:
	lL = 0
	yN = m.G1
	yO = *(*int32)(unsafe.Add(a, uint32(yN)+uint32(_consts[283])))
	yP = m.Env.PyObject_RichCompare(m, by, yO, int32(5))
	a = m.M
	lM = Fn7948(m, yP)
	a = m.M
	if !(lL <= lM) {
		ak = 42
		al = by
		am = lL
		goto g
	}
	lN = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < lN {
		goto bj
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = lO
	if lO != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bj:
	if lM == 0 {
		goto dU
	}
	lP = m.G1
	yQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = yQ
	ha = 0
	yR = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[259])))
	bz = Fn7945(m, yR, b+48, 1, ha, ha)
	a = m.M
	if bz != 0 {
		goto dV
	}
	f = 43
	e = b
	g = 1
	goto a
x:
	l7 = 47
	y2 = m.G1
	y3 = *(*int32)(unsafe.Add(a, uint32(y2)+uint32(_consts[260])))
	dH = Fn7947(m, y3)
	a = m.M
	if dH != 0 {
		goto dW
	}
	f = l7
	e = b
	g = 1
	goto a
bk:
	m.Env.X_Py_Dealloc(m, l6)
	a = m.M
	goto x
dU:
	lX = m.G1
	yW = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = yW
	hb = 0
	yX = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[282])))
	bA = Fn7945(m, yX, b+48, 1, hb, hb)
	a = m.M
	if bA != 0 {
		goto dX
	}
	f = 45
	e = b
	g = 1
	goto a
dV:
	lQ = 43
	yS = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(yS)+uint32(_consts[284])))
	cI = Fn7946(m, bz, lR)
	a = m.M
	if cI == 0 {
		f5 = lQ
		f6 = bz
		f7 = ha
		goto z
	}
	lS = 0
	yT = m.G1
	yU = *(*int32)(unsafe.Add(a, uint32(yT)+uint32(_consts[223])))
	yV = m.Env.PyDict_SetItem(m, yU, lR, cI)
	a = m.M
	if yV < lS {
		a1 = lQ
		a2 = bz
		a3 = cI
		a4 = lS
		goto k
	}
	lT = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < lT {
		goto bl
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = lU
	if lU != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
bl:
	lV = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < lV {
		goto x
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = lW
	if lW == 0 {
		l6 = bz
		goto bk
	}
	goto x
dX:
	lY = 45
	yY = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[284])))
	cJ = Fn7946(m, bA, lZ)
	a = m.M
	if cJ == 0 {
		f5 = lY
		f6 = bA
		f7 = hb
		goto z
	}
	l1 = 0
	yZ = m.G1
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[223])))
	y1 = m.Env.PyDict_SetItem(m, y0, lZ, cJ)
	a = m.M
	if y1 < l1 {
		a1 = lY
		a2 = bA
		a3 = cJ
		a4 = l1
		goto k
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < l2 {
		goto bm
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = l3
	if l3 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
bm:
	l4 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < l4 {
		goto x
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = l5
	if l5 != 0 {
		goto x
	}
	l6 = bA
	goto bk
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	y4 = m.G1
	y5 = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y5
	cK = Fn7949(m, dH, b+52, -2147483647)
	a = m.M
	l8 = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < l8 {
		goto bn
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = l9
	if l9 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
bn:
	if cK == 0 {
		f = l7
		e = b
		g = 1
		goto a
	}
	ma = 0
	mb = m.G1
	y6 = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[223])))
	y7 = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[285])))
	y8 = m.Env.PyDict_SetItem(m, y6, y7, cK)
	a = m.M
	if !(ma <= y8) {
		ak = 47
		al = cK
		am = ma
		goto g
	}
	mc = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < mc {
		goto bo
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = md
	if md != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
bo:
	me = 48
	y9 = m.G1
	za = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[280])))
	dI = Fn7947(m, za)
	a = m.M
	if dI == 0 {
		f = me
		e = b
		g = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	zb = m.G1
	zc = *(*int32)(unsafe.Add(a, uint32(zb)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = zc
	cL = Fn7949(m, dI, b+52, -2147483647)
	a = m.M
	mf = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < mf {
		goto bp
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = mg
	if mg != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
bp:
	if cL == 0 {
		f = me
		e = b
		g = 1
		goto a
	}
	hc = 0
	mh = m.G1
	zd = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[223])))
	ze = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[286])))
	zf = m.Env.PyDict_SetItem(m, zd, ze, cL)
	a = m.M
	if !(hc <= zf) {
		ak = 48
		al = cL
		am = hc
		goto g
	}
	mi = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < mi {
		goto bq
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = mj
	if mj != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
bq:
	zg = m.G1
	H7 = *(*int64)(unsafe.Add(a, uint32(zg)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H7
	cM = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if cM == 0 {
		f = 49
		e = b
		g = 1
		goto a
	}
	zh = m.G21
	cN = Fn7950(m, zh, cM)
	a = m.M
	if cN == 0 {
		ak = 49
		al = cM
		am = hc
		goto g
	}
	mk = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < mk {
		goto br
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = ml
	if ml != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
br:
	zi = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = zi
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cN
	cO = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if cO == 0 {
		id = 49
		ie = cN
		goto P
	}
	mm = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < mm {
		goto bs
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = mn
	if mn != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
bs:
	zj = m.G21
	cP = Fn7950(m, zj, cO)
	a = m.M
	if cP == 0 {
		ak = 49
		al = cO
		am = 0
		goto g
	}
	mo = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < mo {
		goto bt
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = mp
	if mp != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
bt:
	hd = 0
	mq = m.G1
	zk = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[223])))
	zl = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[288])))
	zm = m.Env.PyDict_SetItem(m, zk, zl, cP)
	a = m.M
	if !(hd <= zm) {
		n = 49
		o = hd
		p = cP
		q = 0
		goto b
	}
	mr = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < mr {
		goto bu
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = ms
	if ms != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
bu:
	zn = m.G1
	zo = *(*int32)(unsafe.Add(a, uint32(zn)+uint32(_consts[288])))
	cQ = Fn7947(m, zo)
	a = m.M
	if cQ == 0 {
		f = 50
		e = b
		g = 1
		goto a
	}
	zp = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = zp
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cQ
	cR = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if cR == 0 {
		uo = hd
		up = cQ
		goto a0
	}
	mt = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < mt {
		goto bv
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = mu
	if mu != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
bv:
	zq = m.G21
	cS = Fn7950(m, zq, cR)
	a = m.M
	if cS == 0 {
		ak = 50
		al = cR
		am = 0
		goto g
	}
	mv = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < mv {
		goto bw
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = mw
	if mw != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
bw:
	he = 0
	mx = m.G1
	zr = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[223])))
	zs = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[289])))
	zt = m.Env.PyDict_SetItem(m, zr, zs, cS)
	a = m.M
	if zt < he {
		uo = he
		up = cS
		goto a0
	}
	my = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < my {
		goto bx
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = mz
	if mz != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
bx:
	zu = m.G1
	zv = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[268])))
	cT = Fn7947(m, zv)
	a = m.M
	if cT == 0 {
		f = 53
		e = b
		g = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cT
	T = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if T == 0 {
		n = 53
		o = he
		p = cT
		q = 0
		goto b
	}
	mA = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < mA {
		goto by
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = mB
	if mB != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
by:
	mC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < mC {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = mC + 1
dY:
	fh = 53
	i = Fn7951(m, T)
	a = m.M
	if i == 0 {
		bB = 0
		y = fh
		w = T
		z = bB
		A = bB
		B = bB
		C = T
		D = bB
		E = bB
		F = bB
		G = bB
		goto d
	}
	mD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < mD {
		goto bz
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = mE
	if mE != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bz:
	mF = 0
	k = Fn7952(m, i)
	a = m.M
	if k == 0 {
		cU = 0
		y = fh
		w = T
		z = i
		A = cU
		B = mF
		C = cU
		D = cU
		E = cU
		F = cU
		G = cU
		goto d
	}
	hf = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[290])))
	zw = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[291])))
	zx = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[292])))
	d = Fn7953(m, k, i, mG, mG, zw, zx)
	a = m.M
	if d == 0 {
		dJ = 0
		y = fh
		w = T
		z = i
		A = dJ
		B = mF
		C = k
		D = dJ
		E = dJ
		F = dJ
		G = dJ
		goto d
	}
	if i == T {
		goto dZ
	}
	mH = 0
	zy = m.G1
	zz = m.Env.PyDict_SetItemString(m, d, zy+104743, T)
	a = m.M
	if zz < mH {
		ul = fh
		um = T
		un = mH
		goto a1
	}
dZ:
	mI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < mI {
		goto bA
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = mJ
	if mJ != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bA:
	t = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if t == 0 {
		goto a2
	}
	mK = 0
	an = 53
	mL = m.G1
	zA = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[293])))
	zB = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[294])))
	zC = m.Env.PyDict_SetItem(m, t, zA, zB)
	a = m.M
	if zC < mK {
		X = an
		Y = t
		Z = i
		aa = mK
		ab = k
		ac = d
		goto f
	}
	mM = 0
	mN = m.G1
	zD = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[295])))
	zE = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[296])))
	zF = m.Env.PyDict_SetItem(m, t, zD, zE)
	a = m.M
	if zF < mM {
		X = an
		Y = t
		Z = i
		aa = mM
		ab = k
		ac = d
		goto f
	}
	mO = 0
	mP = m.G1
	zG = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[297])))
	zH = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[298])))
	zI = m.Env.PyDict_SetItem(m, t, zG, zH)
	a = m.M
	if zI < mO {
		X = an
		Y = t
		Z = i
		aa = mO
		ab = k
		ac = d
		goto f
	}
	mQ = 0
	mR = m.G1
	zJ = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[299])))
	zK = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[300])))
	zL = m.Env.PyDict_SetItem(m, t, zJ, zK)
	a = m.M
	if zL < mQ {
		X = an
		Y = t
		Z = i
		aa = mQ
		ab = k
		ac = d
		goto f
	}
	mS = 0
	mT = m.G1
	zM = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[301])))
	zN = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[302])))
	zO = m.Env.PyDict_SetItem(m, t, zM, zN)
	a = m.M
	if zO < mS {
		X = an
		Y = t
		Z = i
		aa = mS
		ab = k
		ac = d
		goto f
	}
	mU = 0
	mV = m.G1
	zP = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[303])))
	zQ = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[304])))
	zR = m.Env.PyDict_SetItem(m, t, zP, zQ)
	a = m.M
	if zR < mU {
		X = an
		Y = t
		Z = i
		aa = mU
		ab = k
		ac = d
		goto f
	}
	mW = 0
	mX = m.G1
	zS = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[305])))
	zT = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[306])))
	zU = m.Env.PyDict_SetItem(m, t, zS, zT)
	a = m.M
	if zU < mW {
		X = an
		Y = t
		Z = i
		aa = mW
		ab = k
		ac = d
		goto f
	}
	mY = 0
	mZ = m.G1
	zV = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[307])))
	zW = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[308])))
	zX = m.Env.PyDict_SetItem(m, t, zV, zW)
	a = m.M
	if zX < mY {
		X = an
		Y = t
		Z = i
		aa = mY
		ab = k
		ac = d
		goto f
	}
	m0 = 0
	m1 = m.G1
	zY = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[309])))
	zZ = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[304])))
	z0 = m.Env.PyDict_SetItem(m, t, zY, zZ)
	a = m.M
	if z0 < m0 {
		X = an
		Y = t
		Z = i
		aa = m0
		ab = k
		ac = d
		goto f
	}
	m2 = 0
	m3 = m.G1
	z1 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[310])))
	z2 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[311])))
	z3 = m.Env.PyDict_SetItem(m, t, z1, z2)
	a = m.M
	if z3 < m2 {
		X = an
		Y = t
		Z = i
		aa = m2
		ab = k
		ac = d
		goto f
	}
	z4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z5 = m.G9
	z6 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[312])))
	if z4 != z5 {
		goto d0
	}
	z7 = m.Env.PyDict_SetItem(m, d, m4, t)
	a = m.M
	m5 = z7
d1:
	m6 = 0
	if m5 < m6 {
		ul = an
		um = t
		un = m6
		goto a1
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < m7 {
		goto bB
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = m8
	if m8 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bB:
	m9 = 57
	z9 = m.G1
	Aa = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[269])))
	dK = Fn7947(m, Aa)
	a = m.M
	if dK == 0 {
		n = m9
		o = i
		p = k
		q = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	bC = Fn7949(m, dK, b+52, -2147483648)
	a = m.M
	na = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < na {
		goto bC
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = nb
	if nb != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
bC:
	if bC == 0 {
		n = m9
		o = i
		p = k
		q = d
		goto b
	}
	Ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Ac = m.G9
	Ad = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[293])))
	if Ab != Ac {
		goto d2
	}
	Ae = m.Env.PyDict_SetItem(m, d, nc, bC)
	a = m.M
	nd = Ae
d3:
	ne = 0
	if ne <= nd {
		goto d4
	}
	fY = 57
	fZ = bC
	f0 = i
	f1 = ne
	f2 = k
	f3 = d
	goto A
d0:
	z8 = m.Env.PyObject_SetItem(m, d, m4, t)
	a = m.M
	m5 = z8
	goto d1
d2:
	Af = m.Env.PyObject_SetItem(m, d, nc, bC)
	a = m.M
	nd = Af
	goto d3
d4:
	nf = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < nf {
		goto bD
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = ng
	if ng != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bD:
	nh = 59
	Ag = m.G1
	Ah = *(*int32)(unsafe.Add(a, uint32(Ag)+uint32(_consts[269])))
	dL = Fn7947(m, Ah)
	a = m.M
	if dL == 0 {
		n = nh
		o = i
		p = k
		q = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	bD = Fn7949(m, dL, b+52, -2147483648)
	a = m.M
	ni = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < ni {
		goto bE
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = nj
	if nj != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
bE:
	if bD == 0 {
		n = nh
		o = i
		p = k
		q = d
		goto b
	}
	Ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Aj = m.G9
	Ak = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(Ak)+uint32(_consts[295])))
	if Ai != Aj {
		goto d5
	}
	Al = m.Env.PyDict_SetItem(m, d, nk, bD)
	a = m.M
	nl = Al
d6:
	nm = 0
	if nm <= nl {
		goto d7
	}
	fY = 59
	fZ = bD
	f0 = i
	f1 = nm
	f2 = k
	f3 = d
	goto A
d5:
	Am = m.Env.PyObject_SetItem(m, d, nk, bD)
	a = m.M
	nl = Am
	goto d6
d7:
	nn = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < nn {
		goto bF
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = no
	if no != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bF:
	np = 61
	An = m.G1
	Ao = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[269])))
	dM = Fn7947(m, Ao)
	a = m.M
	if dM == 0 {
		n = np
		o = i
		p = k
		q = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	bE = Fn7949(m, dM, b+52, -2147483648)
	a = m.M
	nq = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < nq {
		goto bG
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = nr
	if nr != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
bG:
	if bE == 0 {
		n = np
		o = i
		p = k
		q = d
		goto b
	}
	Ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Aq = m.G9
	Ar = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[297])))
	if Ap != Aq {
		goto d8
	}
	As = m.Env.PyDict_SetItem(m, d, ns, bE)
	a = m.M
	nt = As
d9:
	nu = 0
	if nu <= nt {
		goto ea
	}
	fY = 61
	fZ = bE
	f0 = i
	f1 = nu
	f2 = k
	f3 = d
	goto A
d8:
	At = m.Env.PyObject_SetItem(m, d, ns, bE)
	a = m.M
	nt = At
	goto d9
ea:
	nv = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < nv {
		goto bH
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = nw
	if nw != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bH:
	nx = 64
	Au = m.G1
	Av = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[269])))
	dN = Fn7947(m, Av)
	a = m.M
	if dN == 0 {
		n = nx
		o = i
		p = k
		q = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	bF = Fn7949(m, dN, b+52, -2147483648)
	a = m.M
	ny = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < ny {
		goto bI
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = nz
	if nz != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
bI:
	if bF == 0 {
		n = nx
		o = i
		p = k
		q = d
		goto b
	}
	Aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Ax = m.G9
	Ay = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(Ay)+uint32(_consts[299])))
	if Aw != Ax {
		goto eb
	}
	Az = m.Env.PyDict_SetItem(m, d, nA, bF)
	a = m.M
	nB = Az
ec:
	nC = 0
	if nC <= nB {
		goto ed
	}
	aF = 64
	aG = bF
	aH = i
	aI = 0
	aJ = k
	aK = nC
	aL = d
	goto i
eb:
	AA = m.Env.PyObject_SetItem(m, d, nA, bF)
	a = m.M
	nB = AA
	goto ec
ed:
	nD = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < nD {
		goto bJ
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = nE
	if nE != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bJ:
	nF = 66
	AB = m.G1
	AC = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[269])))
	dO = Fn7947(m, AC)
	a = m.M
	if dO == 0 {
		n = nF
		o = i
		p = k
		q = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	bG = Fn7949(m, dO, b+52, -2147483648)
	a = m.M
	nG = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < nG {
		goto bK
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = nH
	if nH != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
bK:
	if bG == 0 {
		n = nF
		o = i
		p = k
		q = d
		goto b
	}
	AD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	AE = m.G9
	AF = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[301])))
	if AD != AE {
		goto ee
	}
	AG = m.Env.PyDict_SetItem(m, d, nI, bG)
	a = m.M
	nJ = AG
ef:
	nK = 0
	if nK <= nJ {
		goto eg
	}
	aF = 66
	aG = bG
	aH = i
	aI = 0
	aJ = k
	aK = nK
	aL = d
	goto i
ee:
	AH = m.Env.PyObject_SetItem(m, d, nI, bG)
	a = m.M
	nJ = AH
	goto ef
eg:
	nL = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < nL {
		goto bL
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = nM
	if nM != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bL:
	nN = 68
	AI = m.G1
	AJ = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[269])))
	dP = Fn7947(m, AJ)
	a = m.M
	if dP == 0 {
		n = nN
		o = i
		p = k
		q = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	bH = Fn7949(m, dP, b+52, -2147483648)
	a = m.M
	nO = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < nO {
		goto bM
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = nP
	if nP != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
bM:
	if bH == 0 {
		n = nN
		o = i
		p = k
		q = d
		goto b
	}
	AK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	AL = m.G9
	AM = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[303])))
	if AK != AL {
		goto eh
	}
	AN = m.Env.PyDict_SetItem(m, d, nQ, bH)
	a = m.M
	nR = AN
ei:
	nS = 0
	if nS <= nR {
		goto ej
	}
	aF = 68
	aG = bH
	aH = i
	aI = 0
	aJ = k
	aK = nS
	aL = d
	goto i
eh:
	AO = m.Env.PyObject_SetItem(m, d, nQ, bH)
	a = m.M
	nR = AO
	goto ei
ej:
	nT = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < nT {
		goto bN
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = nU
	if nU != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bN:
	nV = 71
	AP = m.G1
	AQ = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[269])))
	dQ = Fn7947(m, AQ)
	a = m.M
	if dQ == 0 {
		n = nV
		o = i
		p = k
		q = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	bI = Fn7949(m, dQ, b+52, -2147483648)
	a = m.M
	nW = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < nW {
		goto bO
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = nX
	if nX != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
bO:
	if bI == 0 {
		n = nV
		o = i
		p = k
		q = d
		goto b
	}
	AR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	AS = m.G9
	AT = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[305])))
	if AR != AS {
		goto ek
	}
	AU = m.Env.PyDict_SetItem(m, d, nY, bI)
	a = m.M
	nZ = AU
el:
	n0 = 0
	if n0 <= nZ {
		goto em
	}
	aF = 71
	aG = bI
	aH = i
	aI = 0
	aJ = k
	aK = n0
	aL = d
	goto i
ek:
	AV = m.Env.PyObject_SetItem(m, d, nY, bI)
	a = m.M
	nZ = AV
	goto el
em:
	n1 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < n1 {
		goto bP
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = n2
	if n2 != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bP:
	n3 = 73
	AW = m.G1
	AX = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[269])))
	dR = Fn7947(m, AX)
	a = m.M
	if dR == 0 {
		n = n3
		o = i
		p = k
		q = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	bJ = Fn7949(m, dR, b+52, -2147483648)
	a = m.M
	n4 = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < n4 {
		goto bQ
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = n5
	if n5 != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
bQ:
	if bJ == 0 {
		n = n3
		o = i
		p = k
		q = d
		goto b
	}
	AY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	AZ = m.G9
	A0 = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[307])))
	if AY != AZ {
		goto en
	}
	A1 = m.Env.PyDict_SetItem(m, d, n6, bJ)
	a = m.M
	n7 = A1
eo:
	n8 = 0
	if n8 <= n7 {
		goto ep
	}
	aF = 73
	aG = bJ
	aH = i
	aI = 0
	aJ = k
	aK = n8
	aL = d
	goto i
en:
	A2 = m.Env.PyObject_SetItem(m, d, n6, bJ)
	a = m.M
	n7 = A2
	goto eo
ep:
	n9 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < n9 {
		goto bR
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = oa
	if oa != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bR:
	ob = 76
	A3 = m.G1
	A4 = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[269])))
	dS = Fn7947(m, A4)
	a = m.M
	if dS == 0 {
		n = ob
		o = i
		p = k
		q = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	bK = Fn7949(m, dS, b+52, -2147483648)
	a = m.M
	oc = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < oc {
		goto bS
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = od
	if od != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
bS:
	if bK == 0 {
		n = ob
		o = i
		p = k
		q = d
		goto b
	}
	A5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A6 = m.G9
	A7 = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[309])))
	if A5 != A6 {
		goto eq
	}
	A8 = m.Env.PyDict_SetItem(m, d, oe, bK)
	a = m.M
	of = A8
er:
	og = 0
	if og <= of {
		goto es
	}
	aF = 76
	aG = bK
	aH = i
	aI = 0
	aJ = k
	aK = og
	aL = d
	goto i
eq:
	A9 = m.Env.PyObject_SetItem(m, d, oe, bK)
	a = m.M
	of = A9
	goto er
es:
	oh = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < oh {
		goto bT
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = oi
	if oi != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
bT:
	oj = 78
	Ba = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[269])))
	dT = Fn7947(m, Bb)
	a = m.M
	if dT == 0 {
		n = oj
		o = i
		p = k
		q = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	bL = Fn7949(m, dT, b+52, -2147483648)
	a = m.M
	ok = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < ok {
		goto bU
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = ol
	if ol != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
bU:
	if bL == 0 {
		n = oj
		o = i
		p = k
		q = d
		goto b
	}
	Bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Bd = m.G9
	Be = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(Be)+uint32(_consts[310])))
	if Bc != Bd {
		goto et
	}
	Bf = m.Env.PyDict_SetItem(m, d, om, bL)
	a = m.M
	on = Bf
eu:
	oo = 0
	if oo <= on {
		goto ev
	}
	aF = 78
	aG = bL
	aH = i
	aI = 0
	aJ = k
	aK = oo
	aL = d
	goto i
et:
	Bg = m.Env.PyObject_SetItem(m, d, om, bL)
	a = m.M
	on = Bg
	goto eu
ev:
	op = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < op {
		goto bV
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = oq
	if oq != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bV:
	Bh = m.G1
	Bi = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[290])))
	bM = Fn7954(m, k, Bi, i, d)
	a = m.M
	if bM == 0 {
		goto a2
	}
	Bj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bM)
	a = m.M
	or = 0
	os = m.G1
	Bk = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[223])))
	Bl = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[290])))
	Bm = m.Env.PyDict_SetItem(m, Bk, Bl, bM)
	a = m.M
	if !(or <= Bm) {
		aF = 53
		aG = bM
		aH = i
		aI = 0
		aJ = k
		aK = or
		aL = d
		goto i
	}
	ot = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ot {
		goto bW
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = ou
	if ou != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bW:
	ov = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ov {
		goto bX
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ow
	if ow != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bX:
	ox = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ox {
		goto bY
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = oy
	if oy != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bY:
	oz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < oz {
		goto bZ
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = oA
	if oA != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bZ:
	Bn = m.G1
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)+uint32(_consts[273])))
	cV = Fn7947(m, Bo)
	a = m.M
	if cV == 0 {
		f = 82
		e = b
		g = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cV
	U = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if U == 0 {
		cW = 0
		bj = 82
		bk = b
		bl = Q
		bm = cV
		bn = cW
		bo = cW
		bp = cW
		bq = cW
		br = cW
		bs = cW
		goto u
	}
	oB = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < oB {
		goto b0
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = oC
	if oC != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
b0:
	oD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < oD {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = oD + 1
ew:
	hg = 82
	h = Fn7951(m, U)
	a = m.M
	if h == 0 {
		n = hg
		o = U
		p = U
		q = 0
		goto b
	}
	oE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < oE {
		goto b1
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = oF
	if oF != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
b1:
	j = Fn7952(m, h)
	a = m.M
	if j == 0 {
		n = hg
		o = 0
		p = U
		q = h
		goto b
	}
	hh = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[313])))
	Bp = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[291])))
	Bq = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[314])))
	c = Fn7953(m, j, h, oG, oG, Bp, Bq)
	a = m.M
	if c == 0 {
		n = hg
		o = j
		p = U
		q = h
		goto b
	}
	if h == U {
		goto ex
	}
	oH = 0
	Br = m.G1
	Bs = m.Env.PyDict_SetItemString(m, c, Br+104743, U)
	a = m.M
	if !(oH <= Bs) {
		aF = 82
		aG = c
		aH = j
		aI = 0
		aJ = U
		aK = oH
		aL = h
		goto i
	}
ex:
	oI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < oI {
		goto b2
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = oJ
	if oJ != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
b2:
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		h0 = 82
		h1 = c
		h2 = j
		h3 = 0
		h4 = h
		goto R
	}
	oK = 0
	oL = m.G1
	Bt = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[315])))
	Bu = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[272])))
	Bv = m.Env.PyDict_SetItem(m, ah, Bt, Bu)
	a = m.M
	if Bv < oK {
		b3 = oK
		goto o
	}
	oM = 0
	oN = m.G1
	Bw = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[309])))
	Bx = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[304])))
	By = m.Env.PyDict_SetItem(m, ah, Bw, Bx)
	a = m.M
	if By < oM {
		b3 = oM
		goto o
	}
	oO = 0
	oP = m.G1
	Bz = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[316])))
	BA = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[308])))
	BB = m.Env.PyDict_SetItem(m, ah, Bz, BA)
	a = m.M
	if BB < oO {
		b3 = oO
		goto o
	}
	oQ = 0
	oR = m.G1
	BC = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[317])))
	BD = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[318])))
	BE = m.Env.PyDict_SetItem(m, ah, BC, BD)
	a = m.M
	if BE < oQ {
		b3 = oQ
		goto o
	}
	oS = 0
	oT = m.G1
	BF = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[319])))
	BG = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[318])))
	BH = m.Env.PyDict_SetItem(m, ah, BF, BG)
	a = m.M
	if BH < oS {
		b3 = oS
		goto o
	}
	oU = 0
	oV = m.G1
	BI = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[320])))
	BJ = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[304])))
	BK = m.Env.PyDict_SetItem(m, ah, BI, BJ)
	a = m.M
	if BK < oU {
		b3 = oU
		goto o
	}
	BL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BM = m.G9
	BN = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(BN)+uint32(_consts[312])))
	if BL != BM {
		goto ey
	}
	BO = m.Env.PyDict_SetItem(m, c, oW, ah)
	a = m.M
	oX = BO
ez:
	oY = 0
	if oX < oY {
		b3 = oY
		goto o
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < oZ {
		goto b3
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = o0
	if o0 != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
b3:
	fi = 98
	BQ = m.G1
	BR = *(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[252])))
	cX = Fn7947(m, BR)
	a = m.M
	if cX == 0 {
		aE = fi
		goto j
	}
	o1 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o1
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fj
	BS = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[321])))
	if bN == fj {
		fN = fi
		fO = fj
		fP = cX
		goto C
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < o2 {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = o2 + 1
eA:
	bO = m.Env.PyObject_Vectorcall(m, cX, b+52, int32(-2147483648), bN)
	a = m.M
	o3 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < o3 {
		goto b4
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = o4
	if o4 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
b4:
	o5 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < o5 {
		goto b5
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = o6
	if o6 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
b5:
	if bO != 0 {
		goto eB
	}
	fN = fi
	fO = fj
	fP = 0
	goto C
ey:
	BP = m.Env.PyObject_SetItem(m, c, oW, ah)
	a = m.M
	oX = BP
	goto ez
eB:
	BT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BU = m.G9
	BV = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(BV)+uint32(_consts[320])))
	if BT != BU {
		goto eC
	}
	BW = m.Env.PyDict_SetItem(m, c, o7, bO)
	a = m.M
	o8 = BW
eD:
	if 0 <= o8 {
		goto eE
	}
	fY = fi
	fZ = c
	f0 = j
	f1 = 0
	f2 = bO
	f3 = h
	goto A
eC:
	BX = m.Env.PyObject_SetItem(m, c, o7, bO)
	a = m.M
	o8 = BX
	goto eD
eE:
	o9 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < o9 {
		goto b6
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = pa
	if pa != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
b6:
	ay = 100
	R = m.Env.PyDict_New(m)
	a = m.M
	if R == 0 {
		aE = ay
		goto j
	}
	pb = 0
	BY = m.G1
	BZ = *(*int32)(unsafe.Add(a, uint32(BY)+uint32(_consts[303])))
	B0 = m.G5
	B1 = m.Env.PyDict_SetItem(m, R, BZ, B0)
	a = m.M
	if B1 < pb {
		X = ay
		Y = c
		Z = j
		aa = pb
		ab = R
		ac = h
		goto f
	}
	pc = 0
	B2 = m.G1
	B3 = *(*int32)(unsafe.Add(a, uint32(B2)+uint32(_consts[322])))
	B4 = m.G5
	B5 = m.Env.PyDict_SetItem(m, R, B3, B4)
	a = m.M
	if B5 < pc {
		X = ay
		Y = c
		Z = j
		aa = pc
		ab = R
		ac = h
		goto f
	}
	pd = 0
	B6 = m.G1
	B7 = *(*int32)(unsafe.Add(a, uint32(B6)+uint32(_consts[323])))
	B8 = m.G5
	B9 = m.Env.PyDict_SetItem(m, R, B7, B8)
	a = m.M
	if B9 < pd {
		X = ay
		Y = c
		Z = j
		aa = pd
		ab = R
		ac = h
		goto f
	}
	hi = 0
	Ca = m.G1
	Cb = *(*int32)(unsafe.Add(a, uint32(Ca)+uint32(_consts[309])))
	Cc = m.G31
	Cd = m.Env.PyDict_SetItem(m, R, Cb, Cc)
	a = m.M
	if Cd < hi {
		X = ay
		Y = c
		Z = j
		aa = hi
		ab = R
		ac = h
		goto f
	}
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		X = ay
		Y = c
		Z = j
		aa = hi
		ab = R
		ac = h
		goto f
	}
	pe = 0
	pf = m.G1
	Ce = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[315])))
	Cf = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[272])))
	Cg = m.Env.PyDict_SetItem(m, ad, Ce, Cf)
	a = m.M
	if Cg < pe {
		dq = pe
		goto q
	}
	pg = 0
	ph = m.G1
	Ch = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[303])))
	Ci = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[324])))
	Cj = m.Env.PyDict_SetItem(m, ad, Ch, Ci)
	a = m.M
	if Cj < pg {
		dq = pg
		goto q
	}
	pi = 0
	pj = m.G1
	Ck = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[322])))
	Cl = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[294])))
	Cm = m.Env.PyDict_SetItem(m, ad, Ck, Cl)
	a = m.M
	if Cm < pi {
		dq = pi
		goto q
	}
	pk = 0
	pl = m.G1
	Cn = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[323])))
	Co = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[325])))
	Cp = m.Env.PyDict_SetItem(m, ad, Cn, Co)
	a = m.M
	if Cp < pk {
		dq = pk
		goto q
	}
	pm = 0
	pn = m.G1
	Cq = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[309])))
	Cr = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[304])))
	Cs = m.Env.PyDict_SetItem(m, ad, Cq, Cr)
	a = m.M
	if Cs < pm {
		dq = pm
		goto q
	}
	po = 0
	pp = m.G1
	Ct = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[326])))
	Cu = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[313])))
	Cv = m.Env.PyDict_SetItem(m, ad, Ct, Cu)
	a = m.M
	if Cv < po {
		dq = po
		goto q
	}
	pq = 0
	dU = m.G1
	Cw = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[327])))
	Cx = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[291])))
	Cy = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[223])))
	Cz = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[328])))
	aO = Fn7955(m, dU+789448, 10, Cw, pq, Cx, Cy, Cz)
	a = m.M
	if aO == 0 {
		hj = 0
		y = ay
		w = c
		z = j
		A = hj
		B = hj
		C = R
		D = hj
		E = h
		F = ad
		G = pq
		goto d
	}
	CA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+68)) = R
	pr = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < pr {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = pr + 1
eF:
	*(*int32)(unsafe.Add(a, uint32(aO)+76)) = ad
	ps = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ps {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ps + 1
eG:
	pt = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < pt {
		goto b7
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = pu
	if pu != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
b7:
	pv = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < pv {
		goto b8
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = pw
	if pw != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
b8:
	bP = Fn7956(m, aO)
	a = m.M
	if bP == 0 {
		ua = ay
		ub = c
		uc = j
		ud = aO
		ue = h
		goto a3
	}
	px = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < px {
		goto b9
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = py
	if py != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
b9:
	CB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CC = m.G9
	CD = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(CD)+uint32(_consts[329])))
	if CB != CC {
		goto eH
	}
	CE = m.Env.PyDict_SetItem(m, c, pz, bP)
	a = m.M
	pA = CE
eI:
	pB = 0
	if pB <= pA {
		goto eJ
	}
	fk = 0
	y = ay
	w = c
	z = j
	A = fk
	B = fk
	C = fk
	D = fk
	E = h
	F = bP
	G = pB
	goto d
eH:
	CF = m.Env.PyObject_SetItem(m, c, pz, bP)
	a = m.M
	pA = CF
	goto eI
eJ:
	pC = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < pC {
		goto ca
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = pD
	if pD != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
ca:
	fl = 183
	aP = m.Env.PyDict_New(m)
	a = m.M
	if aP == 0 {
		aE = fl
		goto j
	}
	pE = 0
	pF = m.G1
	CG = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[326])))
	CH = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[330])))
	CI = m.Env.PyDict_SetItem(m, aP, CG, CH)
	a = m.M
	if CI < pE {
		H = fl
		I = c
		J = j
		K = pE
		L = h
		N = aP
		goto e
	}
	hk = 0
	dV = m.G1
	CJ = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[331])))
	CK = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[291])))
	CL = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[223])))
	CM = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[332])))
	aQ = Fn7955(m, dV+789464, 8, CJ, hk, CK, CL, CM)
	a = m.M
	if aQ == hk {
		H = fl
		I = c
		J = j
		K = hk
		L = h
		N = aP
		goto e
	}
	CN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+76)) = aP
	dW = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dW {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = dW + 1
	if dW == 1073741823 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = dW
	if dW != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
W:
	CO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CP = m.G9
	CQ = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(CQ)+uint32(_consts[333])))
	if CO != CP {
		goto eK
	}
	CR = m.Env.PyDict_SetItem(m, c, pG, aQ)
	a = m.M
	pH = CR
eL:
	pI = 0
	if pI <= pH {
		goto eM
	}
	pJ = 0
	di = fl
	dj = c
	dk = j
	dl = pJ
	dm = aQ
	dn = pJ
	do = h
	dp = pI
	goto r
eK:
	CS = m.Env.PyObject_SetItem(m, c, pG, aQ)
	a = m.M
	pH = CS
	goto eL
eM:
	pK = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < pK {
		goto cb
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = pL
	if pL != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
cb:
	cY = 195
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai == 0 {
		aE = cY
		goto j
	}
	pM = 0
	pN = m.G1
	CT = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[334])))
	CU = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[335])))
	CV = m.Env.PyDict_SetItem(m, ai, CT, CU)
	a = m.M
	if CV < pM {
		H = cY
		I = c
		J = j
		K = ai
		L = h
		N = pM
		goto e
	}
	pO = 0
	pP = m.G1
	CW = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[336])))
	CX = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[337])))
	CY = m.Env.PyDict_SetItem(m, ai, CW, CX)
	a = m.M
	if CY < pO {
		H = cY
		I = c
		J = j
		K = ai
		L = h
		N = pO
		goto e
	}
	pQ = 0
	pR = m.G1
	CZ = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[326])))
	C0 = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[285])))
	C1 = m.Env.PyDict_SetItem(m, ai, CZ, C0)
	a = m.M
	if C1 < pQ {
		H = cY
		I = c
		J = j
		K = ai
		L = h
		N = pQ
		goto e
	}
	hl = 0
	dX = m.G1
	C2 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[338])))
	C3 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[291])))
	C4 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[223])))
	C5 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[339])))
	aR = Fn7955(m, dX+789480, 8, C2, hl, C3, C4, C5)
	a = m.M
	if aR == hl {
		H = cY
		I = c
		J = j
		K = ai
		L = h
		N = hl
		goto e
	}
	C6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+76)) = ai
	dY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dY {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dY + 1
	if dY == 1073741823 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dY
	if dY != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
X:
	C7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C8 = m.G9
	C9 = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(C9)+uint32(_consts[340])))
	if C7 != C8 {
		goto eN
	}
	Da = m.Env.PyDict_SetItem(m, c, pS, aR)
	a = m.M
	pT = Da
eO:
	pU = 0
	if pU <= pT {
		goto eP
	}
	fm = 0
	y = cY
	w = c
	z = j
	A = fm
	B = fm
	C = fm
	D = fm
	E = h
	F = aR
	G = pU
	goto d
eN:
	Db = m.Env.PyObject_SetItem(m, c, pS, aR)
	a = m.M
	pT = Db
	goto eO
eP:
	pV = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < pV {
		goto cc
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = pW
	if pW != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
cc:
	fn = 242
	aS = m.Env.PyDict_New(m)
	a = m.M
	if aS == 0 {
		aE = fn
		goto j
	}
	pX = 0
	pY = m.G1
	Dc = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[326])))
	Dd = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[341])))
	De = m.Env.PyDict_SetItem(m, aS, Dc, Dd)
	a = m.M
	if De < pX {
		H = fn
		I = c
		J = j
		K = pX
		L = h
		N = aS
		goto e
	}
	hm = 0
	dZ = m.G1
	Df = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[342])))
	Dg = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[291])))
	Dh = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[223])))
	Di = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[343])))
	aT = Fn7955(m, dZ+789496, 8, Df, hm, Dg, Dh, Di)
	a = m.M
	if aT == hm {
		H = fn
		I = c
		J = j
		K = hm
		L = h
		N = aS
		goto e
	}
	Dj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+76)) = aS
	d0 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < d0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = d0 + 1
	if d0 == 1073741823 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = d0
	if d0 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
Y:
	Dk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Dl = m.G9
	Dm = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(Dm)+uint32(_consts[344])))
	if Dk != Dl {
		goto eQ
	}
	Dn = m.Env.PyDict_SetItem(m, c, pZ, aT)
	a = m.M
	p0 = Dn
eR:
	p1 = 0
	if p1 <= p0 {
		goto eS
	}
	p2 = 0
	di = fn
	dj = c
	dk = j
	dl = p2
	dm = aT
	dn = p2
	do = h
	dp = p1
	goto r
eQ:
	Do = m.Env.PyObject_SetItem(m, c, pZ, aT)
	a = m.M
	p0 = Do
	goto eR
eS:
	p3 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < p3 {
		goto cd
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = p4
	if p4 != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
cd:
	fo = 254
	aU = m.Env.PyDict_New(m)
	a = m.M
	if aU == 0 {
		aE = fo
		goto j
	}
	p5 = 0
	p6 = m.G1
	Dp = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[326])))
	Dq = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[330])))
	Dr = m.Env.PyDict_SetItem(m, aU, Dp, Dq)
	a = m.M
	if Dr < p5 {
		H = fo
		I = c
		J = j
		K = aU
		L = h
		N = p5
		goto e
	}
	hn = 0
	d1 = m.G1
	Ds = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[345])))
	Dt = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[291])))
	Du = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[223])))
	Dv = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[346])))
	aV = Fn7955(m, d1+789512, 8, Ds, hn, Dt, Du, Dv)
	a = m.M
	if aV == hn {
		H = fo
		I = c
		J = j
		K = aU
		L = h
		N = hn
		goto e
	}
	Dw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+76)) = aU
	d2 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < d2 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = d2 + 1
	if d2 == 1073741823 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = d2
	if d2 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
Z:
	Dx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Dy = m.G9
	Dz = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(Dz)+uint32(_consts[347])))
	if Dx != Dy {
		goto eT
	}
	DA = m.Env.PyDict_SetItem(m, c, p7, aV)
	a = m.M
	p8 = DA
eU:
	p9 = 0
	if p9 <= p8 {
		goto eV
	}
	fp = 0
	y = fo
	w = c
	z = j
	A = fp
	B = fp
	C = fp
	D = fp
	E = h
	F = aV
	G = p9
	goto d
eT:
	DB = m.Env.PyObject_SetItem(m, c, p7, aV)
	a = m.M
	p8 = DB
	goto eU
eV:
	qa = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < qa {
		goto ce
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = qb
	if qb != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ce:
	d3 = 264
	ao = m.Env.PyDict_New(m)
	a = m.M
	if ao == 0 {
		aE = d3
		goto j
	}
	qc = 0
	qd = m.G1
	DC = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[348])))
	DD = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[349])))
	DE = m.Env.PyDict_SetItem(m, ao, DC, DD)
	a = m.M
	if DE < qc {
		H = d3
		I = c
		J = j
		K = qc
		L = h
		N = ao
		goto e
	}
	qe = 0
	qf = m.G1
	DF = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[326])))
	DG = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[296])))
	DH = m.Env.PyDict_SetItem(m, ao, DF, DG)
	a = m.M
	if DH < qe {
		H = d3
		I = c
		J = j
		K = qe
		L = h
		N = ao
		goto e
	}
	ho = 0
	d4 = m.G1
	DI = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[350])))
	DJ = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[291])))
	DK = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[223])))
	DL = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[351])))
	az = Fn7955(m, d4+789528, 8, DI, ho, DJ, DK, DL)
	a = m.M
	if az == ho {
		H = d3
		I = c
		J = j
		K = ho
		L = h
		N = ao
		goto e
	}
	DM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	DN = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(DN)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(az)+64)) = hp
	qg = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < qg {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(hp))) = qg + 1
eW:
	*(*int32)(unsafe.Add(a, uint32(az)+76)) = ao
	d5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d5 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = d5 + 1
	if d5 == 1073741823 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = d5
	if d5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aa:
	DO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	DP = m.G9
	DQ = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(DQ)+uint32(_consts[353])))
	if DO != DP {
		goto eX
	}
	DR = m.Env.PyDict_SetItem(m, c, qh, az)
	a = m.M
	qi = DR
eY:
	qj = 0
	if qj <= qi {
		goto eZ
	}
	qk = 0
	di = d3
	dj = c
	dk = j
	dl = qk
	dm = az
	dn = qk
	do = h
	dp = qj
	goto r
eX:
	DS = m.Env.PyObject_SetItem(m, c, qh, az)
	a = m.M
	qi = DS
	goto eY
eZ:
	ql = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ql {
		goto cf
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = qm
	if qm != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
cf:
	d6 = 274
	ap = m.Env.PyDict_New(m)
	a = m.M
	if ap == 0 {
		aE = d6
		goto j
	}
	qn = 0
	qo = m.G1
	DT = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[354])))
	DU = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[296])))
	DV = m.Env.PyDict_SetItem(m, ap, DT, DU)
	a = m.M
	if DV < qn {
		H = d6
		I = c
		J = j
		K = ap
		L = h
		N = qn
		goto e
	}
	qp = 0
	qq = m.G1
	DW = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[326])))
	DX = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[330])))
	DY = m.Env.PyDict_SetItem(m, ap, DW, DX)
	a = m.M
	if DY < qp {
		H = d6
		I = c
		J = j
		K = ap
		L = h
		N = qp
		goto e
	}
	hq = 0
	d7 = m.G1
	DZ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[355])))
	D0 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[291])))
	D1 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[223])))
	D2 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[356])))
	aW = Fn7955(m, d7+789544, 8, DZ, hq, D0, D1, D2)
	a = m.M
	if aW == hq {
		H = d6
		I = c
		J = j
		K = ap
		L = h
		N = hq
		goto e
	}
	D3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+76)) = ap
	d8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d8 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = d8 + 1
	if d8 == 1073741823 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = d8
	if d8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ab:
	D4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D5 = m.G9
	D6 = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(D6)+uint32(_consts[357])))
	if D4 != D5 {
		goto e0
	}
	D7 = m.Env.PyDict_SetItem(m, c, qr, aW)
	a = m.M
	qs = D7
e1:
	qt = 0
	if qt <= qs {
		goto e2
	}
	fq = 0
	y = d6
	w = c
	z = j
	A = fq
	B = fq
	C = fq
	D = fq
	E = h
	F = aW
	G = qt
	goto d
e0:
	D8 = m.Env.PyObject_SetItem(m, c, qr, aW)
	a = m.M
	qs = D8
	goto e1
e2:
	qu = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < qu {
		goto cg
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = qv
	if qv != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
cg:
	hr = 277
	ba = m.Env.PyDict_New(m)
	a = m.M
	if ba == 0 {
		aE = hr
		goto j
	}
	qw = 0
	qx = m.G1
	D9 = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[326])))
	Ea = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[330])))
	Eb = m.Env.PyDict_SetItem(m, ba, D9, Ea)
	a = m.M
	if Eb < qw {
		t8 = qw
		goto a4
	}
	hs = 0
	d9 = m.G1
	Ec = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[358])))
	Ed = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[291])))
	Ee = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[223])))
	Ef = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[359])))
	aX = Fn7955(m, d9+789560, 8, Ec, hs, Ed, Ee, Ef)
	a = m.M
	if aX == hs {
		t8 = hs
		goto a4
	}
	Eg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+76)) = ba
	ea = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ea {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ea + 1
	if ea == 1073741823 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ea
	if ea != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ac:
	Eh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ei = m.G9
	Ej = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(Ej)+uint32(_consts[360])))
	if Eh != Ei {
		goto e3
	}
	Ek = m.Env.PyDict_SetItem(m, c, qy, aX)
	a = m.M
	qz = Ek
e4:
	qA = 0
	if qA <= qz {
		goto e5
	}
	qB = 0
	di = hr
	dj = c
	dk = j
	dl = qB
	dm = aX
	dn = qB
	do = h
	dp = qA
	goto r
e3:
	El = m.Env.PyObject_SetItem(m, c, qy, aX)
	a = m.M
	qz = El
	goto e4
e5:
	qC = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < qC {
		goto ch
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = qD
	if qD != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ch:
	fr = 292
	bb = m.Env.PyDict_New(m)
	a = m.M
	if bb == 0 {
		aE = fr
		goto j
	}
	qE = 0
	qF = m.G1
	Em = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[326])))
	En = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[361])))
	Eo = m.Env.PyDict_SetItem(m, bb, Em, En)
	a = m.M
	if Eo < qE {
		t7 = qE
		goto a5
	}
	fs = 0
	eb = m.G1
	Ep = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[362])))
	Eq = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[291])))
	Er = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[223])))
	Es = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[363])))
	bQ = Fn7955(m, eb+789576, fs, Ep, fs, Eq, Er, Es)
	a = m.M
	if bQ == fs {
		t7 = fs
		goto a5
	}
	Et = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+76)) = bb
	ec = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ec {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = ec + 1
	if ec == 1073741823 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = ec
	if ec != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ad:
	qG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qG
	Eu = m.G1
	Ev = *(*int32)(unsafe.Add(a, uint32(Eu)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bQ
	bR = Fn7949(m, Ev, b+52, -2147483647)
	a = m.M
	qH = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < qH {
		goto ci
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = qI
	if qI != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ci:
	if bR == 0 {
		fN = fr
		fO = 0
		fP = qG
		goto C
	}
	Ew = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ex = m.G9
	Ey = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(Ey)+uint32(_consts[365])))
	if Ew != Ex {
		goto e6
	}
	Ez = m.Env.PyDict_SetItem(m, c, qJ, bR)
	a = m.M
	qK = Ez
e7:
	qL = 0
	if qL <= qK {
		goto e8
	}
	qM = 0
	di = fr
	dj = c
	dk = j
	dl = qM
	dm = bR
	dn = qM
	do = h
	dp = qL
	goto r
e6:
	EA = m.Env.PyObject_SetItem(m, c, qJ, bR)
	a = m.M
	qK = EA
	goto e7
e8:
	qN = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < qN {
		goto cj
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = qO
	if qO != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
cj:
	qP = 0
	EB = m.G1
	EC = *(*int32)(unsafe.Add(a, uint32(EB)+uint32(_consts[313])))
	aq = Fn7954(m, j, EC, h, c)
	a = m.M
	if aq == 0 {
		fN = 82
		fO = 0
		fP = qP
		goto C
	}
	ED = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	ft = 81
	EE = m.G1
	EF = *(*int32)(unsafe.Add(a, uint32(EE)+uint32(_consts[251])))
	cZ = Fn7947(m, EF)
	a = m.M
	if cZ == 0 {
		H = ft
		I = c
		J = j
		K = aq
		L = h
		N = qP
		goto e
	}
	EG = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = EG
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fu
	EH = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(EH)+uint32(_consts[366])))
	if bS == fu {
		dr = ft
		ds = c
		dt = j
		du = fu
		dv = aq
		dw = cZ
		dx = h
		goto p
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < qQ {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = qQ + 1
e9:
	ed = m.Env.PyObject_Vectorcall(m, cZ, b+52, int32(-2147483648), bS)
	a = m.M
	qR = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < qR {
		goto ck
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = qS
	if qS != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ck:
	qT = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < qT {
		goto cl
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = qU
	if qU != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
cl:
	if ed == 0 {
		dr = ft
		ds = c
		dt = j
		du = fu
		dv = aq
		dw = 0
		dx = h
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq
	qV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qV
	c0 = Fn7949(m, ed, b+52, -2147483647)
	a = m.M
	qW = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < qW {
		goto cm
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = qX
	if qX != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
cm:
	if c0 == 0 {
		bd = ft
		be = c
		bf = j
		bg = aq
		bh = h
		bi = qV
		goto m
	}
	qY = 0
	qZ = m.G1
	EI = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[223])))
	EJ = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[313])))
	EK = m.Env.PyDict_SetItem(m, EI, EJ, c0)
	a = m.M
	if !(qY <= EK) {
		ht = 0
		y = 82
		w = c
		z = j
		A = ht
		B = aq
		C = qY
		D = ht
		E = h
		F = ht
		G = c0
		goto d
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < q0 {
		goto cn
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = q1
	if q1 != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
cn:
	q2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < q2 {
		goto co
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = q3
	if q3 != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
co:
	q4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q4 {
		goto cp
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q5
	if q5 != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
cp:
	q6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < q6 {
		goto cq
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = q7
	if q7 != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
cq:
	q8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < q8 {
		goto cr
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = q9
	if q9 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
cr:
	EL = m.G1
	EM = *(*int32)(unsafe.Add(a, uint32(EL)+uint32(_consts[274])))
	bT = Fn7947(m, EM)
	a = m.M
	if bT == 0 {
		f = 318
		e = b
		g = 1
		goto a
	}
	EN = m.G1
	EO = *(*int32)(unsafe.Add(a, uint32(EN)+uint32(_consts[313])))
	c1 = Fn7947(m, EO)
	a = m.M
	if c1 == 0 {
		t3 = 318
		t4 = bT
		goto a6
	}
	c2 = Fn7950(m, bT, c1)
	a = m.M
	if c2 == 0 {
		tU = c1
		tV = bT
		goto a8
	}
	ra = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ra {
		goto cs
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = rb
	if rb != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
cs:
	rc = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < rc {
		goto ct
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = rd
	if rd != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c2
	re = 0
	rf = 318
	V = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if V == 0 {
		hu = 0
		in = rf
		io = c2
		ip = hu
		iq = hu
		ir = hu
		is = re
		goto ap
	}
	rg = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < rg {
		goto cu
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = rh
	if rh != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
cu:
	ri = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ri {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ri + 1
fa:
	r = Fn7951(m, V)
	a = m.M
	if r == 0 {
		c3 = 0
		y = rf
		w = V
		z = V
		A = c3
		B = c3
		C = c3
		D = c3
		E = c3
		F = re
		G = c3
		goto d
	}
	rj = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < rj {
		goto cv
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = rk
	if rk != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
cv:
	u = Fn7952(m, r)
	a = m.M
	if u == 0 {
		tU = V
		tV = r
		goto a8
	}
	hv = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[367])))
	EP = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[291])))
	EQ = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[368])))
	l = Fn7953(m, u, r, rl, rl, EP, EQ)
	a = m.M
	if l == 0 {
		h0 = 318
		h1 = u
		h2 = V
		h3 = 0
		h4 = r
		goto R
	}
	if r == V {
		goto fb
	}
	rm = 0
	ER = m.G1
	ES = m.Env.PyDict_SetItemString(m, l, ER+104743, V)
	a = m.M
	if ES < rm {
		dg = V
		dh = rm
		goto s
	}
fb:
	rn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < rn {
		goto cw
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ro
	if ro != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
cw:
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae == 0 {
		es = 318
		et = 0
		goto v
	}
	rp = 0
	rq = m.G1
	ET = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[369])))
	EU = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[370])))
	EV = m.Env.PyDict_SetItem(m, ae, ET, EU)
	a = m.M
	if EV < rp {
		dg = ae
		dh = rp
		goto s
	}
	rr = 0
	rs = m.G1
	EW = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[323])))
	EX = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[371])))
	EY = m.Env.PyDict_SetItem(m, ae, EW, EX)
	a = m.M
	if EY < rr {
		dg = ae
		dh = rr
		goto s
	}
	rt = 0
	ru = m.G1
	EZ = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[309])))
	E0 = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[304])))
	E1 = m.Env.PyDict_SetItem(m, ae, EZ, E0)
	a = m.M
	if E1 < rt {
		dg = ae
		dh = rt
		goto s
	}
	rv = 0
	rw = m.G1
	E2 = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[372])))
	E3 = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[373])))
	E4 = m.Env.PyDict_SetItem(m, ae, E2, E3)
	a = m.M
	if E4 < rv {
		dg = ae
		dh = rv
		goto s
	}
	E5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	E6 = m.G9
	E7 = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(E7)+uint32(_consts[312])))
	if E5 != E6 {
		goto fc
	}
	E8 = m.Env.PyDict_SetItem(m, l, rx, ae)
	a = m.M
	ry = E8
fd:
	rz = 0
	if ry < rz {
		dg = ae
		dh = rz
		goto s
	}
	rA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < rA {
		goto cx
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = rB
	if rB != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cx:
	Fa = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fb = m.G9
	Fc = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(Fc)+uint32(_consts[309])))
	if Fa != Fb {
		goto fe
	}
	Fd = m.G31
	Fe = m.Env.PyDict_SetItem(m, l, rC, Fd)
	a = m.M
	rD = Fe
ff:
	rE = 0
	if rE <= rD {
		goto fg
	}
	es = 338
	et = rE
	goto v
fc:
	E9 = m.Env.PyObject_SetItem(m, l, rx, ae)
	a = m.M
	ry = E9
	goto fd
fe:
	Ff = m.G31
	Fg = m.Env.PyObject_SetItem(m, l, rC, Ff)
	a = m.M
	rD = Fg
	goto ff
fg:
	Fh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fi = m.G9
	rF = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[234])))
	rH = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[372])))
	if Fh != Fi {
		goto fh
	}
	Fj = m.Env.PyDict_SetItem(m, l, rH, rG)
	a = m.M
	rI = Fj
fi:
	hw = 0
	if hw <= rI {
		goto fj
	}
	es = 339
	et = hw
	goto v
fh:
	Fk = m.Env.PyObject_SetItem(m, l, rH, rG)
	a = m.M
	rI = Fk
	goto fi
fj:
	fv = 341
	aA = m.Env.PyDict_New(m)
	a = m.M
	if aA == 0 {
		es = fv
		et = hw
		goto v
	}
	rJ = 0
	rK = m.G1
	Fl = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[374])))
	Fm = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[375])))
	Fn = m.Env.PyDict_SetItem(m, aA, Fl, Fm)
	a = m.M
	if Fn < rJ {
		fJ = rJ
		goto D
	}
	rL = 0
	rM = m.G1
	Fo = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[376])))
	Fp = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[272])))
	Fq = m.Env.PyDict_SetItem(m, aA, Fo, Fp)
	a = m.M
	if Fq < rL {
		fJ = rL
		goto D
	}
	rN = 0
	rO = m.G1
	Fr = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[326])))
	Fs = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[330])))
	Ft = m.Env.PyDict_SetItem(m, aA, Fr, Fs)
	a = m.M
	if Ft < rN {
		fJ = rN
		goto D
	}
	hx = 0
	ee = m.G1
	Fu = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[377])))
	Fv = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[291])))
	Fw = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[223])))
	Fx = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[378])))
	bU = Fn7955(m, ee+789592, 9, Fu, hx, Fv, Fw, Fx)
	a = m.M
	if bU == hx {
		fJ = hx
		goto D
	}
	Fy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bU)+76)) = aA
	ef = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ef {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ef + 1
	if ef == 1073741823 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ef
	if ef != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ae:
	rP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rP
	Fz = m.G1
	FA = *(*int32)(unsafe.Add(a, uint32(Fz)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bU
	bV = Fn7949(m, FA, b+52, -2147483647)
	a = m.M
	rQ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < rQ {
		goto cy
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = rR
	if rR != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
cy:
	if bV == 0 {
		rS = 0
		hR = fv
		hS = u
		hT = rS
		hU = l
		hV = rS
		hW = r
		hX = rP
		goto S
	}
	FB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	FC = m.G9
	FD = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(FD)+uint32(_consts[380])))
	if FB != FC {
		goto fk
	}
	FE = m.Env.PyDict_SetItem(m, l, rT, bV)
	a = m.M
	rU = FE
fl:
	rV = 0
	if rU < rV {
		bd = fv
		be = u
		bf = bV
		bg = l
		bh = r
		bi = rV
		goto m
	}
	rW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < rW {
		goto cz
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = rX
	if rX != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
cz:
	c4 = 373
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		hQ = c4
		goto T
	}
	rY = 0
	rZ = m.G1
	FG = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[381])))
	FH = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[382])))
	FI = m.Env.PyDict_SetItem(m, aj, FG, FH)
	a = m.M
	if FI < rY {
		H = c4
		I = u
		J = aj
		K = l
		L = r
		N = rY
		goto e
	}
	r0 = 0
	r1 = m.G1
	FJ = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[383])))
	FK = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[384])))
	FL = m.Env.PyDict_SetItem(m, aj, FJ, FK)
	a = m.M
	if FL < r0 {
		H = c4
		I = u
		J = aj
		K = l
		L = r
		N = r0
		goto e
	}
	r2 = 0
	r3 = m.G1
	FM = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[326])))
	FN = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[330])))
	FO = m.Env.PyDict_SetItem(m, aj, FM, FN)
	a = m.M
	if FO < r2 {
		H = c4
		I = u
		J = aj
		K = l
		L = r
		N = r2
		goto e
	}
	hy = 0
	eg = m.G1
	FP = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[385])))
	FQ = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[291])))
	FR = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[223])))
	FS = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[386])))
	aB = Fn7955(m, eg+789608, 8, FP, hy, FQ, FR, FS)
	a = m.M
	if aB == hy {
		fD = c4
		fE = u
		fF = aj
		fG = l
		fH = r
		fI = hy
		goto E
	}
	FT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	FU = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(FU)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(aB)+64)) = hz
	r4 = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < r4 {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(hz))) = r4 + 1
fm:
	*(*int32)(unsafe.Add(a, uint32(aB)+76)) = aj
	eh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eh {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = eh + 1
	if eh == 1073741823 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = eh
	if eh != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
af:
	FV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	FW = m.G9
	FX = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(FX)+uint32(_consts[388])))
	if FV != FW {
		goto fn
	}
	FY = m.Env.PyDict_SetItem(m, l, r5, aB)
	a = m.M
	r6 = FY
fo:
	r7 = 0
	if r7 <= r6 {
		goto fp
	}
	r8 = 0
	ew = c4
	ex = u
	ey = r8
	ez = l
	eA = r8
	eB = r
	eC = aB
	eD = r7
	goto y
fk:
	FF = m.Env.PyObject_SetItem(m, l, rT, bV)
	a = m.M
	rU = FF
	goto fl
fn:
	FZ = m.Env.PyObject_SetItem(m, l, r5, aB)
	a = m.M
	r6 = FZ
	goto fo
fp:
	r9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < r9 {
		goto cA
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = sa
	if sa != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
cA:
	fw = 396
	aY = m.Env.PyDict_New(m)
	a = m.M
	if aY == 0 {
		hQ = fw
		goto T
	}
	sb = 0
	sc = m.G1
	F0 = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[326])))
	F1 = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[330])))
	F2 = m.Env.PyDict_SetItem(m, aY, F0, F1)
	a = m.M
	if F2 < sb {
		fA = fw
		fB = aY
		fC = sb
		goto F
	}
	hA = 0
	ei = m.G1
	F3 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[389])))
	F4 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[291])))
	F5 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[223])))
	F6 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[390])))
	aZ = Fn7955(m, ei+789624, 8, F3, hA, F4, F5, F6)
	a = m.M
	if aZ == hA {
		fA = fw
		fB = aY
		fC = hA
		goto F
	}
	F7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+76)) = aY
	ej = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ej {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = ej + 1
	if ej == 1073741823 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = ej
	if ej != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ag:
	F8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F9 = m.G9
	Ga = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(Ga)+uint32(_consts[347])))
	if F8 != F9 {
		goto fq
	}
	Gb = m.Env.PyDict_SetItem(m, l, sd, aZ)
	a = m.M
	se = Gb
fr:
	sf = 0
	if se < sf {
		bd = fw
		be = u
		bf = aZ
		bg = l
		bh = r
		bi = sf
		goto m
	}
	sg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < sg {
		goto cB
	}
	sh = sg + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = sh
	if sh != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
cB:
	ek = 399
	a0 = m.Env.PyDict_New(m)
	a = m.M
	if a0 == 0 {
		hQ = ek
		goto T
	}
	si = 0
	sj = m.G1
	Gd = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[326])))
	Ge = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[361])))
	Gf = m.Env.PyDict_SetItem(m, a0, Gd, Ge)
	a = m.M
	if Gf < si {
		fA = ek
		fB = si
		fC = a0
		goto F
	}
	fx = 0
	el = m.G1
	Gg = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[391])))
	Gh = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[291])))
	Gi = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[223])))
	Gj = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[392])))
	bW = Fn7955(m, el+789640, fx, Gg, fx, Gh, Gi, Gj)
	a = m.M
	if bW == fx {
		fA = ek
		fB = fx
		fC = a0
		goto F
	}
	Gk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bW)+76)) = a0
	em = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < em {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = em + 1
	if em == 1073741823 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = em
	if em != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ah:
	sk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sk
	Gl = m.G1
	Gm = *(*int32)(unsafe.Add(a, uint32(Gl)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bW
	bX = Fn7949(m, Gm, b+52, -2147483647)
	a = m.M
	sl = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < sl {
		goto cC
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = sm
	if sm != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
cC:
	if bX == 0 {
		hL = ek
		hM = u
		hN = l
		hO = r
		hP = sk
		goto U
	}
	Gn = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Go = m.G9
	Gp = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(Gp)+uint32(_consts[365])))
	if Gn != Go {
		goto fs
	}
	Gq = m.Env.PyDict_SetItem(m, l, sn, bX)
	a = m.M
	so = Gq
ft:
	sp = 0
	if so < sp {
		bd = ek
		be = u
		bf = bX
		bg = l
		bh = r
		bi = sp
		goto m
	}
	sq = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < sq {
		goto cD
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = sr
	if sr != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
cD:
	ss = 0
	Gs = m.G1
	Gt = *(*int32)(unsafe.Add(a, uint32(Gs)+uint32(_consts[367])))
	ar = Fn7954(m, u, Gt, r, l)
	a = m.M
	if ar != 0 {
		goto fu
	}
	hL = 318
	hM = u
	hN = l
	hO = r
	hP = ss
	goto U
fq:
	Gc = m.Env.PyObject_SetItem(m, l, sd, aZ)
	a = m.M
	se = Gc
	goto fr
fs:
	Gr = m.Env.PyObject_SetItem(m, l, sn, bX)
	a = m.M
	so = Gr
	goto ft
fu:
	Gu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	fy = 317
	Gv = m.G1
	Gw = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[251])))
	c5 = Fn7947(m, Gw)
	a = m.M
	if c5 == 0 {
		fD = fy
		fE = u
		fF = ar
		fG = l
		fH = r
		fI = ss
		goto E
	}
	Gx = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Gx
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hB
	Gy = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(Gy)+uint32(_consts[366])))
	if bY == 0 {
		dr = fy
		ds = u
		dt = ar
		du = c5
		dv = l
		dw = hB
		dx = r
		goto p
	}
	st = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < st {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = st + 1
fv:
	en = m.Env.PyObject_Vectorcall(m, c5, b+52, int32(-2147483648), bY)
	a = m.M
	su = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < su {
		goto cE
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = sv
	if sv != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
cE:
	sw = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < sw {
		goto cF
	}
	sx = sw + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = sx
	if sx != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
cF:
	if en == 0 {
		dr = fy
		ds = u
		dt = ar
		du = 0
		dv = l
		dw = hB
		dx = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar
	sy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sy
	c6 = Fn7949(m, en, b+52, -2147483647)
	a = m.M
	sz = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < sz {
		goto cG
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = sA
	if sA != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
cG:
	if c6 == 0 {
		bd = fy
		be = u
		bf = ar
		bg = l
		bh = r
		bi = sy
		goto m
	}
	sB = 0
	sC = m.G1
	Gz = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[223])))
	GA = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[367])))
	GB = m.Env.PyDict_SetItem(m, Gz, GA, c6)
	a = m.M
	if !(sB <= GB) {
		c9 = 318
		da = u
		db = ar
		dc = l
		dd = c6
		de = r
		df = sB
		goto t
	}
	sD = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < sD {
		goto cH
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = sE
	if sE != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
cH:
	sF = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < sF {
		goto cI
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = sG
	if sG != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
cI:
	sH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < sH {
		goto cJ
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = sI
	if sI != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
cJ:
	sJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < sJ {
		goto cK
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = sK
	if sK != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
cK:
	sL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < sL {
		goto cL
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = sM
	if sM != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
cL:
	GC = m.G1
	GD = *(*int32)(unsafe.Add(a, uint32(GC)+uint32(_consts[393])))
	c7 = Fn7947(m, GD)
	a = m.M
	if c7 == 0 {
		f = 406
		e = b
		g = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c7
	W = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if W == 0 {
		t3 = 406
		t4 = c7
		goto a6
	}
	sN = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < sN {
		goto cM
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = sO
	if sO != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
cM:
	sP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < sP {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = sP + 1
fw:
	fz = 406
	v = Fn7951(m, W)
	a = m.M
	if v == 0 {
		eo = 0
		ew = fz
		ex = W
		ey = eo
		ez = eo
		eA = eo
		eB = W
		eC = eo
		eD = eo
		goto y
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < sQ {
		goto cN
	}
	sR = sQ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = sR
	if sR != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
cN:
	sS = 0
	x = Fn7952(m, v)
	a = m.M
	if x == 0 {
		sT = 0
		in = fz
		io = W
		ip = sT
		iq = v
		ir = sT
		is = sS
		goto ap
	}
	hC = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[394])))
	GE = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[291])))
	GF = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[395])))
	s = Fn7953(m, x, v, sU, sU, GE, GF)
	a = m.M
	if s == 0 {
		hL = fz
		hM = W
		hN = v
		hO = x
		hP = sS
		goto U
	}
	if v == W {
		goto fx
	}
	sV = 0
	GG = m.G1
	GH = m.Env.PyDict_SetItemString(m, s, GG+104743, W)
	a = m.M
	if GH < sV {
		bd = fz
		be = W
		bf = s
		bg = v
		bh = x
		bi = sV
		goto m
	}
fx:
	sW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < sW {
		goto cO
	}
	sX = sW + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = sX
	if sX != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
cO:
	O = m.Env.PyDict_New(m)
	a = m.M
	if O == 0 {
		hH = 418
		hI = 0
		goto V
	}
	sY = 0
	aC = 418
	GI = m.G1
	GJ = *(*int32)(unsafe.Add(a, uint32(GI)+uint32(_consts[322])))
	GK = m.G5
	GL = m.Env.PyDict_SetItem(m, O, GJ, GK)
	a = m.M
	if GL < sY {
		fD = aC
		fE = O
		fF = s
		fG = v
		fH = x
		fI = sY
		goto E
	}
	sZ = 0
	GM = m.G1
	GN = *(*int32)(unsafe.Add(a, uint32(GM)+uint32(_consts[323])))
	GO = m.G5
	GP = m.Env.PyDict_SetItem(m, O, GN, GO)
	a = m.M
	if GP < sZ {
		fD = aC
		fE = O
		fF = s
		fG = v
		fH = x
		fI = sZ
		goto E
	}
	hD = 0
	GQ = m.G1
	GR = *(*int32)(unsafe.Add(a, uint32(GQ)+uint32(_consts[309])))
	GS = m.G31
	GT = m.Env.PyDict_SetItem(m, O, GR, GS)
	a = m.M
	if GT < hD {
		bd = aC
		be = O
		bf = s
		bg = v
		bh = x
		bi = hD
		goto m
	}
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		bd = aC
		be = O
		bf = s
		bg = v
		bh = x
		bi = hD
		goto m
	}
	s0 = 0
	s1 = m.G1
	GU = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[396])))
	GV = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[397])))
	GW = m.Env.PyDict_SetItem(m, S, GU, GV)
	a = m.M
	if GW < s0 {
		c9 = aC
		da = O
		db = s
		dc = v
		dd = S
		de = x
		df = s0
		goto t
	}
	s2 = 0
	s3 = m.G1
	GX = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[322])))
	GY = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[294])))
	GZ = m.Env.PyDict_SetItem(m, S, GX, GY)
	a = m.M
	if GZ < s2 {
		c9 = aC
		da = O
		db = s
		dc = v
		dd = S
		de = x
		df = s2
		goto t
	}
	s4 = 0
	s5 = m.G1
	G2 = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[323])))
	G4 = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[325])))
	Ha = m.Env.PyDict_SetItem(m, S, G2, G4)
	a = m.M
	if Ha < s4 {
		c9 = aC
		da = O
		db = s
		dc = v
		dd = S
		de = x
		df = s4
		goto t
	}
	s6 = 0
	s7 = m.G1
	Hb = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[309])))
	Hc = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[304])))
	Hd = m.Env.PyDict_SetItem(m, S, Hb, Hc)
	a = m.M
	if Hd < s6 {
		c9 = aC
		da = O
		db = s
		dc = v
		dd = S
		de = x
		df = s6
		goto t
	}
	s8 = 0
	s9 = m.G1
	He = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[326])))
	Hf = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[330])))
	Hg = m.Env.PyDict_SetItem(m, S, He, Hf)
	a = m.M
	if Hg < s8 {
		c9 = aC
		da = O
		db = s
		dc = v
		dd = S
		de = x
		df = s8
		goto t
	}
	ep = m.G1
	ta = 0
	Hh = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[398])))
	Hi = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[291])))
	Hj = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[223])))
	Hk = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[399])))
	aD = Fn7955(m, ep+789656, ta, Hh, ta, Hi, Hj, Hk)
	a = m.M
	if aD == 0 {
		tb = 0
		h5 = aC
		h6 = O
		h7 = s
		h8 = tb
		h9 = v
		ia = S
		ib = tb
		ic = x
		goto Q
	}
	Hl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+68)) = O
	tc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < tc {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = tc + 1
fy:
	*(*int32)(unsafe.Add(a, uint32(aD)+76)) = S
	td = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < td {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = td + 1
fz:
	te = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < te {
		goto cP
	}
	tf = te + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = tf
	if tf != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
cP:
	tg = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < tg {
		goto cQ
	}
	th = tg + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = th
	if th != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
cQ:
	Hm = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Hn = m.G9
	Ho = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(Ho)+uint32(_consts[400])))
	if Hm != Hn {
		goto fA
	}
	Hp = m.Env.PyDict_SetItem(m, s, ti, aD)
	a = m.M
	tj = Hp
fB:
	tk = 0
	if tk <= tj {
		goto fC
	}
	tl = 0
	bj = 418
	bk = b
	bl = Q
	bm = s
	bn = tl
	bo = v
	bp = tk
	bq = x
	br = tl
	bs = aD
	goto u
fA:
	Hq = m.Env.PyObject_SetItem(m, s, ti, aD)
	a = m.M
	tj = Hq
	goto fB
fC:
	tm = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < tm {
		goto cR
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = tn
	if tn != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
cR:
	Hr = m.G1
	Hs = *(*int32)(unsafe.Add(a, uint32(Hr)+uint32(_consts[284])))
	bZ = Fn7947(m, Hs)
	a = m.M
	if bZ == 0 {
		hH = 438
		hI = 0
		goto V
	}
	to = 438
	bc = m.Env.PyDict_New(m)
	a = m.M
	if bc == 0 {
		ua = to
		ub = bZ
		uc = s
		ud = v
		ue = x
		goto a3
	}
	tp = 0
	tq = m.G1
	Ht = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[326])))
	Hu = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[313])))
	Hv = m.Env.PyDict_SetItem(m, bc, Ht, Hu)
	a = m.M
	if Hv < tp {
		tP = tp
		goto a9
	}
	hE = 0
	eq = m.G1
	Hw = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[401])))
	Hx = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[291])))
	Hy = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[223])))
	Hz = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[402])))
	b0 = Fn7955(m, eq+789672, 8, Hw, hE, Hx, Hy, Hz)
	a = m.M
	if b0 == hE {
		tP = hE
		goto a9
	}
	HA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+76)) = bc
	er = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < er {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = er + 1
	if er == 1073741823 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = er
	if er != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b0
	b1 = Fn7949(m, bZ, b+52, -2147483647)
	a = m.M
	tr = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < tr {
		goto cS
	}
	ts = tr + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = ts
	if ts != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
cS:
	tt = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < tt {
		goto cT
	}
	tu = tt + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = tu
	if tu != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
cT:
	tv = 438
	if b1 == 0 {
		tO = tv
		goto ba
	}
	HB = *(*int32)(unsafe.Add(a, uint32(s)+4))
	HC = m.G9
	HD = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(HD)+uint32(_consts[403])))
	if HB != HC {
		goto fD
	}
	HE = m.Env.PyDict_SetItem(m, s, tw, b1)
	a = m.M
	tx = HE
fE:
	if 0 <= tx {
		goto fF
	}
	hF = 0
	bj = tv
	bk = b
	bl = Q
	bm = s
	bn = hF
	bo = v
	bp = hF
	bq = x
	br = hF
	bs = b1
	goto u
fD:
	HF = m.Env.PyObject_SetItem(m, s, tw, b1)
	a = m.M
	tx = HF
	goto fE
fF:
	ty = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ty {
		goto cU
	}
	tz = ty + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = tz
	if tz != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
cU:
	tA = 406
	HG = m.G1
	HH = *(*int32)(unsafe.Add(a, uint32(HG)+uint32(_consts[394])))
	b2 = Fn7954(m, x, HH, v, s)
	a = m.M
	if b2 == 0 {
		tO = tA
		goto ba
	}
	HI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b2)
	a = m.M
	tB = m.G1
	HJ = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[223])))
	HK = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[394])))
	HL = m.Env.PyDict_SetItem(m, HJ, HK, b2)
	a = m.M
	if !(0 <= HL) {
		hG = 0
		bj = tA
		bk = b
		bl = Q
		bm = s
		bn = hG
		bo = v
		bp = hG
		bq = x
		br = hG
		bs = b2
		goto u
	}
	tC = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < tC {
		goto cV
	}
	tD = tC + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = tD
	if tD != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
cV:
	tE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < tE {
		goto cW
	}
	tF = tE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = tF
	if tF != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
cW:
	tG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < tG {
		goto cX
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = tH
	if tH != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
cX:
	tI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < tI {
		goto cY
	}
	tJ = tI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = tJ
	if tJ != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
cY:
	c8 = m.Env.PyDict_New(m)
	a = m.M
	if c8 == 0 {
		goto c
	}
	tK = 0
	tL = m.G1
	HM = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[223])))
	HN = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[404])))
	HO = m.Env.PyDict_SetItem(m, HM, HN, c8)
	a = m.M
	if !(tK <= HO) {
		gs = 1
		gt = b
		gu = Q
		gv = 0
		gw = c8
		gx = tK
		goto dE
	}
	tM = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < tM {
		a5 = b
		goto l
	}
	tN = tM + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = tN
	if tN != 0 {
		a5 = b
		goto l
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	a5 = b
	goto l
c3:
	HW = m.Env.PyErr_Occurred(m)
	a = m.M
	if HW != 0 {
		a5 = e
		goto l
	}
	HX = m.G1
	HY = m.G3
	HZ = *(*int32)(unsafe.Add(a, uint32(HY)))
	m.Env.PyErr_SetString(m, HZ, HX+25578)
	a = m.M
	a5 = e
	goto l
c5:
	vm = 0
	goto c6
}
func Fn9360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, C, b, D, j, k, o, l, E, F, d, f, G, H, I, g int32
	var p, c, J, q, K, r, L, N, h, O, P, Q, s, t, R, S int32
	var u, v, w, x, y, e, z, A, B, i int32
	var T int64
	_, _ = I, Q
	n = 0
	C = m.G0
	b = C - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	D = m.G1
	T = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[405])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	if l3 == n {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 42940
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 123923
	O = m.G10
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, h+123345, b)
	a = m.M
a:
	B = m.G1
	Fn8947(m, B+42868, 726, B+967)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if -1 < u {
		goto j
	}
	v = m.G1
	Fn8947(m, v+42868, 732, v+967)
	a = m.M
	e = 0
g:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		i = e
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
k:
	R = m.G31
	S = m.Env.PyObject_SetAttr(m, c, q, R)
	a = m.M
	u = S
	goto f
l:
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	J = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[406])))
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(K)+76))
	if r == 0 {
		goto k
	}
	L = m.G31
	N = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, c, q, L)
	a = m.M
	u = N
	goto f
d:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	c = g
	goto b
e:
	l = 0
	E = m.G1
	F = Fn9245(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, E+42940, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F < l {
		goto l
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 42940
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 123923
	G = m.G10
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = m.Env.PyErr_Format(m, H, f+123345, b+32)
	a = m.M
	goto a
h:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
j:
	w = m.G5
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < x {
		e = w
		goto g
	}
	y = m.G5
	*(*int32)(unsafe.Add(a, uint32(y))) = x + 1
	e = y
	goto g
}
