//go:build !arm64 && !amd64

package p24

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p23"
	"unsafe"
)

func Fn1370(m *base.Module, l0 int32) int32 {
	a := m.M
	var CY, c, CZ, j6, C0, C1, C2, j7, j8, gb, gc, j9, ka, kb, kc, kd int32
	var ke, hP, C3, C4, C5, C6, hQ, kf, hR, kg, C7, kh, hS, C8, hT, C9 int32
	var ki, hU, kj, kk, hV, kl, km, hW, aC, dQ, kn, ko, hX, Da, Db, c5 int32
	var gd, bX, Dc, Dd, kp, kq, De, kr, ks, hY, dR, Df, Dg, hZ, ge, h0 int32
	var h1, gf, gg, h2, h3, h4, gh, Dh, Di, kt, ku, gi, Dj, gj, kv, kw int32
	var Dk, kx, ky, h5, gk, kz, kA, kB, h6, h7, kC, kD, kE, kF, kG, h8 int32
	var kH, Dl, Dm, Dn, kI, Do, h9, ia, Dp, Dq, kJ, kK, Dr, kL, dS, kM int32
	var kN, kO, kP, Ds, Dt, kQ, Du, Dv, Dw, Dx, ib, Dy, Dz, DA, DB, ic int32
	var DC, DD, kR, DE, DF, DG, DH, DI, DJ, DK, kS, DL, c6, DM, bY, kT int32
	var DN, kU, c7, kV, DO, DP, DQ, kW, kX, kY, kZ, k0, DR, DS, bZ, k1 int32
	var DT, k2, c8, k3, DU, DV, DW, k4, k5, k6, k7, k8, DX, DY, b0, k9 int32
	var DZ, la, c9, lb, D0, D1, D2, lc, ld, le, lf, lg, D3, D4, b1, lh int32
	var D5, li, da, lj, D6, D7, D8, lk, ll, lm, ln, lo, D9, Ea, b2, lp int32
	var Eb, lq, db, lr, Ec, Ed, Ee, ls, lt, lu, lv, id, Ef, Eg, Eh, a7 int32
	var lw, lx, gl, ly, dc, lz, Ei, Ej, Ek, lA, lB, dd, lC, El, Em, En int32
	var lD, lE, lF, lG, lH, Eo, Ep, b3, lI, Eq, lJ, de, lK, Er, Es, Et int32
	var lL, lM, lN, lO, lP, Eu, Ev, b4, lQ, Ew, lR, df, lS, Ex, Ey, Ez int32
	var lT, lU, lV, lW, lX, EA, EB, b5, lY, EC, lZ, dg, l1, ED, EE, EF int32
	var l2, l3, l4, l5, l6, EG, EH, b6, l7, EI, l8, dh, l9, EJ, EK, EL int32
	var ma, mb, mc, md, me, EM, EN, b7, mf, EO, mg, di, mh, EP, EQ, ER int32
	var mi, mj, mk, ml, mm, ES, ET, b8, mn, EU, mo, dj, mp, EV, EW, EX int32
	var mq, mr, ms, mt, mu, EY, EZ, b9, mv, E0, mw, dk, mx, E1, E2, E3 int32
	var my, mz, mA, mB, mC, E4, E5, ca, mD, E6, mE, dl, mF, E7, E8, E9 int32
	var mG, mH, mI, mJ, mK, Fa, a8, mL, mM, gm, mN, dm, mO, Fb, Fc, Fd int32
	var mP, mQ, dn, mR, Fe, Ff, Fg, mS, mT, mU, mV, Fh, Fi, do, Fj, Fk int32
	var dT, cb, dp, mW, mX, mY, mZ, gn, m0, Fl, Fm, Fn, m1, m2, Fo, Fp int32
	var dq, ie, aa, m3, m4, m5, t, cc, m6, m7, v, m8, gp, ig, m9, Fq int32
	var Fr, b, cd, na, Fs, Ft, nb, nc, nd, Fu, Fv, ne, nf, ng, Fw, Fx int32
	var nh, ni, Fy, Fz, nj, nk, nl, FA, FB, nm, nn, FC, FD, no, np, nq int32
	var FE, FF, nr, ns, FG, FH, nt, nu, nv, FI, FJ, nw, nx, FK, FL, ny int32
	var nz, nA, FM, FN, nB, nC, FO, FP, nD, nE, nF, FQ, FR, nG, nH, FS int32
	var FT, nI, nJ, nK, FU, FV, nL, nM, FW, FX, nN, nO, nP, FY, FZ, nQ int32
	var nR, F0, F1, nS, nT, nU, F2, F3, nV, nW, F4, F5, nX, nY, nZ, F6 int32
	var F7, n0, n1, F8, F9, n2, n3, n4, Ga, Gb, n5, n6, Gc, Gd, n7, n8 int32
	var n9, Ge, Gf, oa, ob, Gg, Gh, oc, od, oe, Gi, Gj, of, og, Gk, Gl int32
	var oh, oi, oj, Gm, Gn, ok, ol, Go, Gp, om, on, oo, Gq, Gr, op, oq int32
	var Gs, Gt, or, os, ot, Gu, Gv, ou, ov, Gw, Gx, ow, ox, oy, Gy, Gz int32
	var oz, oA, GA, GB, oB, oC, oD, GC, GD, oE, oF, GE, GF, oG, oH, oI int32
	var GG, GH, oJ, oK, GI, GJ, oL, oM, oN, GK, GL, oO, oP, GM, GN, oQ int32
	var oR, oS, GO, GP, oT, oU, GQ, GR, oV, oW, oX, GS, GT, oY, oZ, GU int32
	var GV, o0, o1, o2, GW, GX, o3, o4, GY, GZ, o5, o6, o7, G2, G4, o8 int32
	var o9, G9, Ha, pa, pb, pc, Hb, Hc, pd, ih, Hd, He, ce, Hf, pe, Hg int32
	var Hh, Hi, dr, pf, pg, ph, pi, pj, pk, pl, pm, gq, Hj, pn, Hk, Hl int32
	var x, Hm, Hn, po, pp, pq, Ho, Hp, pr, ii, w, ps, Q, Hq, Hr, Hs int32
	var Ht, pt, Hu, Hv, Hw, Hx, pu, Hy, Hz, HA, HB, pv, HC, HD, HE, HF int32
	var pw, HG, HH, HI, HJ, px, HK, HL, HM, HN, py, HO, HP, HQ, HR, pz int32
	var HS, HT, HU, HV, ij, HW, HX, HY, HZ, D, pA, pB, H0, H1, H2, pC int32
	var pD, H3, H4, H5, pE, pF, H6, H7, H8, pG, pH, H9, Ia, Ib, pI, pJ int32
	var Ic, Id, Ie, pK, pL, If, Ig, Ih, pM, pN, Ii, Ij, Ik, pO, pP, Il int32
	var Im, In, pQ, pR, Io, Ip, Iq, pS, pT, Ir, Is, It, dU, Iu, pU, Iv int32
	var Iw, Ix, a9, Iy, pV, pW, pX, pY, pZ, p0, Iz, IA, IB, p1, IC, ID int32
	var p2, p3, p4, p5, p6, IE, IF, IG, cf, IH, p7, p8, II, IJ, IK, p9 int32
	var qa, qb, qc, IL, IM, ds, ab, qd, qe, qf, E, dt, qg, qh, qi, F int32
	var ik, qj, IN, IO, u, qk, IP, IQ, ql, qm, il, J, im, aN, qn, qo int32
	var IR, IS, IT, qp, qq, IU, IV, IW, qr, qs, IX, IY, IZ, qt, qu, I0 int32
	var I1, I2, qv, qw, I3, I4, I5, in, dV, I6, I7, I8, I9, aT, Ja, Jb int32
	var Jc, io, qx, dW, Jd, Je, Jf, qy, Jg, Jh, qz, qA, qB, qC, dX, Ji int32
	var Jj, cg, dY, ac, gr, qD, Jk, Jl, Jm, Jn, qE, Jo, Jp, Jq, Jr, qF int32
	var Js, Jt, Ju, Jv, qG, Jw, Jx, Jy, Jz, qH, JA, JB, JC, JD, qI, JE int32
	var JF, JG, JH, qJ, JI, JJ, JK, JL, qK, JM, JN, JO, JP, ip, JQ, JR int32
	var JS, JT, R, qL, qM, JU, JV, JW, qN, qO, JX, JY, JZ, qP, qQ, J0 int32
	var J1, J2, qR, qS, J3, J4, J5, qT, qU, J6, J7, J8, qV, qW, J9, Ka int32
	var Kb, qX, qY, Kc, Kd, Ke, qZ, q0, Kf, Kg, Kh, q1, q2, Ki, Kj, Kk int32
	var q3, q4, Kl, Km, Kn, q5, q6, Ko, Kp, Kq, iq, dZ, Kr, Ks, Kt, Ku int32
	var bB, Kv, q7, q8, q9, ra, rb, rc, ch, rd, re, rf, rg, Kw, Kx, Ky int32
	var rh, Kz, KA, ri, rj, rk, ir, d0, KB, KC, ci, ba, rl, rm, KD, KE int32
	var KF, rn, ro, KG, KH, KI, rp, rq, KJ, KK, KL, is, d1, KM, KN, KO int32
	var KP, cj, KQ, d2, ck, rr, rs, rt, ru, KR, KS, KT, rv, KU, KV, rw int32
	var rx, ry, it, cl, KW, KX, bo, S, rz, rA, KY, KZ, K0, K1, rB, K2 int32
	var K3, K4, K5, rC, K6, K7, K8, K9, rD, La, Lb, Lc, Ld, rE, Le, Lf int32
	var Lg, Lh, rF, Li, Lj, Lk, Ll, rG, Lm, Ln, Lo, Lp, rH, Lq, Lr, Ls int32
	var Lt, iu, Lu, Lv, Lw, Lx, L, iv, rI, rJ, Ly, Lz, LA, rK, rL, LB int32
	var LC, LD, rM, rN, LE, LF, LG, rO, rP, LH, LI, LJ, rQ, rR, LK, LL int32
	var LM, rS, rT, LN, LO, LP, rU, rV, LQ, LR, LS, rW, rX, LT, LU, LV int32
	var rY, rZ, LW, LX, LY, r0, r1, LZ, L0, L3, r2, r3, L5, L7, Ma, r4 int32
	var r5, Mb, Mc, Md, iw, d3, Me, Mf, Mg, Mh, bp, Mi, Mj, ix, r6, r7 int32
	var r8, r9, sa, sb, sc, cm, sd, se, sf, sg, Mk, Ml, Mm, sh, Mn, Mo int32
	var si, sj, sk, sl, d4, Mp, Mq, cn, iy, aO, sm, Mr, Ms, Mt, Mu, sn int32
	var Mv, Mw, Mx, My, iz, Mz, MA, MB, MC, aD, so, sp, MD, ME, MF, sq int32
	var sr, MG, MH, MI, ss, st, MJ, MK, ML, su, sv, MM, MN, MO, sw, sx int32
	var MP, MQ, MR, iA, d5, MS, MT, MU, MV, bC, MW, sy, sz, sA, sB, sC int32
	var sD, co, sE, sF, sG, sH, MX, MY, MZ, sI, M0, M1, sJ, sK, sL, M2 int32
	var M3, bD, M4, sM, sN, sO, M5, M6, M7, sP, sQ, sR, sS, sT, sU, sV int32
	var sW, M8, M9, du, sX, ad, sY, sZ, s0, s1, y, s2, s3, s4, A, gs int32
	var iB, s5, Na, Nb, s, gt, s6, Nc, Nd, iC, s7, s8, gu, Ne, Nf, cp int32
	var iD, ae, s9, ta, Ng, Nh, Ni, Nj, tb, Nk, Nl, Nm, Nn, tc, No, Np int32
	var Nq, Nr, td, Ns, Nt, Nu, Nv, te, Nw, Nx, Ny, Nz, tf, NA, NB, NC int32
	var ND, tg, NE, NF, NG, NH, th, NI, NJ, NK, NL, iE, NM, NN, NO, NP int32
	var T, ti, tj, NQ, NR, NS, tk, tl, NT, NU, NV, tm, tn, NW, NX, NY int32
	var to, tp, NZ, N0, N1, tq, tr, N2, N3, N4, ts, tt, N5, N6, N7, tu int32
	var tv, N8, N9, Oa, tw, tx, Ob, Oc, Od, ty, tz, Oe, Of, Og, tA, tB int32
	var Oh, Oi, Oj, tC, tD, Ok, Ol, Om, iF, d6, On, Oo, Op, Oq, bE, Or int32
	var tE, tF, tG, tH, tI, tJ, cq, tK, tL, tM, tN, Os, Ot, Ou, tO, Ov int32
	var Ow, tP, tQ, tR, tS, d7, Ox, Oy, cr, tT, bb, tU, tV, Oz, OA, OB int32
	var tW, tX, OC, OD, OE, tY, tZ, OF, OG, OH, iG, d8, OI, OJ, OK, OL int32
	var cs, OM, d9, ct, t0, t1, t2, t3, ON, OO, OP, t4, OQ, OR, t5, t6 int32
	var t7, aE, C, t8, OS, OT, OU, OV, t9, OW, OX, OY, OZ, ua, O0, O1 int32
	var O2, O3, ub, O4, O5, O6, O7, uc, O8, O9, Pa, Pb, ud, Pc, Pd, Pe int32
	var Pf, ue, Pg, Ph, Pi, Pj, uf, Pk, Pl, Pm, Pn, iH, Po, Pp, Pq, Pr int32
	var N, ug, uh, Ps, Pt, Pu, ui, uj, Pv, Pw, Px, uk, ul, Py, Pz, PA int32
	var um, un, PB, PC, PD, uo, up, PE, PF, PG, uq, ur, PH, PI, PJ, us int32
	var ut, PK, PL, PM, uu, uv, PN, PO, PP, uw, ux, PQ, PR, PS, uy, uz int32
	var PT, PU, PV, uA, uB, PW, PX, PY, uC, uD, PZ, P0, P1, iI, ea, P2 int32
	var P3, P4, P5, aU, P6, P7, iJ, uE, uF, uG, uH, uI, uJ, uK, P8, P9 int32
	var Qa, uL, Qb, Qc, uM, uN, uO, uP, gv, aP, uQ, Qd, Qe, Qf, Qg, uR int32
	var Qh, Qi, Qj, Qk, iK, Ql, Qm, Qn, Qo, aF, uS, uT, Qp, Qq, Qr, uU int32
	var uV, Qs, Qt, Qu, uW, uX, Qv, Qw, Qx, uY, uZ, Qy, Qz, QA, u0, u1 int32
	var QB, QC, QD, iL, eb, QE, QF, QG, QH, bc, QI, u2, u3, u4, u5, u6 int32
	var u7, QJ, QK, QL, u8, QM, QN, u9, dv, va, vb, QO, QP, cu, QQ, vc int32
	var QR, QS, QT, vd, ve, vf, vg, vh, vi, vj, vk, QU, QV, dw, vl, vm int32
	var af, ec, vn, vo, vp, z, cv, vq, vr, B, iM, vs, vt, vu, QW, f int32
	var dx, vv, QX, QY, vw, vx, cw, av, vy, vz, QZ, Q0, Q1, vA, vB, Q2 int32
	var Q3, Q4, vC, vD, Q5, Q6, Q7, vE, vF, Q8, Q9, Ra, iN, ed, Rb, Rc int32
	var Rd, Re, bd, Rf, Rg, iO, vG, ee, Rh, Ri, Rj, vH, Rk, Rl, vI, vJ int32
	var ef, vK, vL, gw, bF, vM, vN, Rm, Rn, Ro, iP, eg, Rp, Rq, Rr, Rs int32
	var cx, Rt, eh, vO, Ru, Rv, cy, vP, vQ, Rw, Rx, Ry, vR, Rz, RA, vS int32
	var vT, ei, vU, vV, iQ, dy, RB, RC, bG, X, vW, RD, RE, RF, RG, vX int32
	var RH, RI, RJ, RK, vY, RL, RM, RN, RO, vZ, RP, RQ, RR, RS, v0, RT int32
	var RU, RV, RW, v1, RX, RY, RZ, R0, v2, R1, R2, R3, R4, v3, R5, R6 int32
	var R7, R8, iR, R9, Sa, Sb, Sc, U, v4, Sd, Se, Sf, v5, Sg, Sh, Si int32
	var v6, Sj, Sk, Sl, v7, Sm, Sn, So, v8, Sp, Sq, Sr, v9, Ss, St, Su int32
	var wa, Sv, Sw, Sx, wb, Sy, Sz, SA, wc, SB, SC, SD, wd, SE, SF, SG int32
	var we, SH, SI, SJ, ej, SK, wf, SL, SM, SN, bH, SO, wg, wh, wi, wj int32
	var wk, wl, cz, wm, wn, wo, wp, SP, SQ, SR, wq, SS, ST, wr, ws, ek int32
	var wt, wu, iS, gx, SU, SV, dz, be, iT, wv, ww, SW, SX, SY, wx, wy int32
	var SZ, S0, S1, wz, wA, S2, S3, S4, iU, el, S5, S6, S7, S8, cA, S9 int32
	var em, cB, wB, wC, wD, wE, Ta, Tb, Tc, wF, Td, Te, wG, wH, en, wI int32
	var wJ, gy, Y, wK, Tf, Tg, Th, Ti, wL, Tj, Tk, Tl, Tm, wM, Tn, To int32
	var Tp, Tq, wN, Tr, Ts, Tt, Tu, wO, Tv, Tw, Tx, Ty, wP, Tz, TA, TB int32
	var TC, wQ, TD, TE, TF, TG, wR, TH, TI, TJ, TK, iV, TL, TM, TN, TO int32
	var H, wS, wT, TP, TQ, TR, wU, wV, TS, TT, TU, wW, wX, TV, TW, TX int32
	var wY, wZ, TY, TZ, T0, w0, w1, T1, T2, T3, w2, w3, T4, T5, T6, w4 int32
	var w5, T7, T8, T9, w6, w7, Ua, Ub, Uc, w8, w9, Ud, Ue, Uf, xa, xb int32
	var Ug, Uh, Ui, xc, xd, Uj, Uk, Ul, xe, xf, Um, Un, Uo, iW, eo, Up int32
	var Uq, Ur, Us, aV, Ut, Uu, iX, xg, xh, xi, xj, xk, xl, xm, Uv, Uw int32
	var Ux, xn, Uy, Uz, xo, xp, ep, xq, xr, iY, aW, xs, UA, UB, UC, UD int32
	var xt, UE, UF, UG, UH, iZ, UI, UJ, UK, UL, aG, xu, xv, UM, UN, UO int32
	var xw, xx, UP, UQ, UR, xy, xz, US, UT, UU, xA, xB, UV, UW, UX, xC int32
	var xD, UY, UZ, U0, i0, eq, U1, U2, U3, U4, bf, U5, xE, xF, xG, xH int32
	var xI, xJ, U6, U7, U8, xK, U9, Va, xL, xM, er, xN, xO, Vb, Vc, cC int32
	var Vd, xP, xQ, Ve, Vf, Vg, es, xR, xS, xT, xU, xV, xW, xX, xY, Vh int32
	var Vi, dA, ag, gz, xZ, x0, x1, gA, G, gB, x2, x3, i1, O, i2, x4 int32
	var Vj, Vk, I, x5, Vl, Vm, x6, x7, Vn, Vo, aH, V, gC, cD, x8, Vp int32
	var Vq, Vr, x9, Vs, Vt, Vu, ya, Vv, Vw, Vx, yb, Vy, Vz, VA, yc, VB int32
	var VC, VD, yd, VE, VF, VG, et, VH, ye, VI, VJ, VK, bI, VL, VM, i3 int32
	var yf, eu, cE, yg, yh, yi, yj, VN, VO, VP, yk, VQ, VR, yl, ym, yn int32
	var yo, VS, VT, cF, VU, yp, yq, VV, VW, VX, yr, ys, yt, yu, yv, yw int32
	var yx, yy, VY, VZ, dB, yz, ah, yA, yB, yC, K, yD, yE, Z, gD, i4 int32
	var yF, V0, V1, P, yG, V2, V3, yH, yI, bq, W, yJ, yK, V4, V5, V6 int32
	var yL, yM, V7, V8, V9, yN, yO, Wa, Wb, Wc, yP, yQ, Wd, We, Wf, yR int32
	var yS, Wg, Wh, Wi, yT, yU, Wj, Wk, Wl, i5, ev, Wm, Wn, Wo, Wp, bg int32
	var Wq, Wr, i6, yV, ew, Ws, Wt, Wu, yW, Wv, Ww, yX, yY, ex, yZ, y0 int32
	var y1, Wx, Wy, cG, Wz, y2, y3, WA, WB, WC, ey, y4, y5, y6, y7, y8 int32
	var y9, za, zb, WD, WE, dC, ai, zc, zd, ze, aI, zf, zg, ez, bh, zh int32
	var zi, zj, WF, aQ, gE, zk, WG, WH, zl, zm, aJ, zn, zo, WI, WJ, WK int32
	var zp, zq, WL, WM, WN, zr, zs, WO, WP, WQ, zt, zu, WR, WS, WT, zv int32
	var zw, WU, WV, WW, zx, zy, WX, WY, WZ, i7, eA, W0, W1, W2, W3, bi int32
	var W4, W5, i8, zz, eB, W6, W7, W8, zA, W9, Xa, zB, zC, eC, zD, zE int32
	var Xb, Xc, cH, zF, zG, dD, Xd, zH, zI, Xe, Xf, Xg, zJ, zK, zL, zM int32
	var zN, zO, zP, zQ, zR, Xh, Xi, eD, dE, zS, zT, zU, zV, Xj, Xk, Xl int32
	var zW, zX, zY, Xm, Xn, Xo, Xp, zZ, Xq, Xr, eE, dF, z0, z1, z2, z3 int32
	var Xs, Xt, Xu, z4, z5, br, z6, z7, z8, Xv, Xw, Xx, i9, eF, Xy, Xz int32
	var XA, XB, bJ, XC, eG, z9, Aa, XD, XE, XF, Ab, Ac, bj, Ad, XG, XH int32
	var XI, Ae, XJ, XK, XL, Af, XM, XN, XO, eH, XP, Ag, XQ, XR, XS, bK int32
	var XT, eI, Ah, Ai, XU, XV, XW, Aj, Ak, aX, Al, ja, Am, XX, XY, XZ int32
	var An, Ao, X0, X1, X2, jb, eJ, X3, X4, X5, X6, bL, X7, eK, Ap, Aq int32
	var X8, X9, Ya, Ar, As, aK, At, Yb, Yc, Yd, Au, Ye, Yf, Yg, Av, Yh int32
	var Yi, Yj, Aw, Yk, Yl, Ym, Ax, Yn, Yo, Yp, Ay, Yq, Yr, Ys, eL, Yt int32
	var Az, Yu, Yv, Yw, bs, Yx, Yy, jc, AA, eM, AB, AC, Yz, YA, YB, AD int32
	var AE, dG, AF, AG, YC, YD, YE, AH, AI, eN, eO, jd, je, jf, gF, AJ int32
	var AK, AL, eP, jg, jh, ji, gG, eQ, eR, eS, AM, cI, jj, jk, jl, eT int32
	var AN, eU, jm, jn, jo, jp, jq, jr, js, bM, bN, bO, bP, bQ, bR, eV int32
	var dH, jt, gH, gI, AO, AP, AQ, AR, AS, AT, gJ, gK, ju, cJ, jv, bk int32
	var gL, jw, jx, jy, jz, jA, gM, AU, AV, AW, AX, AY, gN, bl, jB, jC int32
	var AZ, A0, A1, A2, A3, A4, A5, A6, A7, A8, A9, Ba, Bb, Bc, dI, Bd int32
	var Be, jD, dJ, gO, gP, aL, gQ, aw, ax, ay, az, aA, aB, Bf, gR, gS int32
	var gT, gU, gV, eW, eX, eY, eZ, e0, e1, Bg, gW, gX, gY, gZ, g0, g1 int32
	var g2, Bh, g3, Bi, Bj, g4, aR, bm, Bk, Bl, Bm, Bn, Bo, Bp, Bq, dK int32
	var Br, g5, Bs, Bt, aM, Bu, bt, jE, g6, g7, aS, bn, Bv, Bw, Bx, By int32
	var e2, e3, Bz, jF, jG, jH, jI, jJ, jK, jL, jM, jN, dL, BA, BB, BC int32
	var BD, jO, jP, jQ, BE, BF, BG, BH, BI, BJ, BK, BL, BM, BN, BO, BP int32
	var BQ, BR, BS, BT, BU, BV, e4, e5, e6, e7, e8, e9, fa, fb, fc, BW int32
	var g8, g9, ha, hb, BX, bu, bv, bw, bx, by, bz, hc, BY, BZ, B0, B1 int32
	var B2, B3, B4, B5, hd, bS, bT, bU, bV, bW, he, jR, B6, aY, aZ, a0 int32
	var a1, hf, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, dM, dN, dO int32
	var dP, hg, B7, B8, B9, Ca, fo, hh, hi, hj, hk, hl, hm, hn, ho, hp int32
	var Cb, aj, ak, al, am, a2, a3, a4, a5, a6, an, ao, ap, aq, ar, as int32
	var Cc, Cd, Ce, Cf, Cg, Ch, Ci, Cj, fp, fq, fr, fs, ft, fu, fv, fw int32
	var fx, Ck, at, au, jS, jT, jU, Cl, Cm, Cn, Co, Cp, Cq, Cr, jV, jW int32
	var jX, jY, jZ, j0, j1, Cs, fy, fz, fA, fB, fC, fD, fE, fF, fG, Ct int32
	var g, h, i, j, k, l, n, o, p, q, r, Cu, Cv, hq, hr, hs int32
	var ht, hu, hv, hw, hx, hy, hz, Cw, Cx, fH, fI, fJ, fK, fL, fM, fN int32
	var fO, fP, cK, cL, cM, cN, cO, cP, cQ, cR, cS, Cy, Cz, fQ, fR, fS int32
	var fT, fU, fV, fW, fX, hA, hB, hC, hD, hE, hF, hG, hH, CA, CB, fY int32
	var fZ, f0, f1, f2, f3, f4, cT, cU, cV, cW, cX, cY, cZ, CC, CD, f5 int32
	var f6, f7, f8, f9, ga, hI, hJ, hK, hL, hM, hN, CE, CF, c0, c1, c2 int32
	var c3, c4, CG, CH, CI, CJ, CK, CL, CM, CN, CO, YF, YG, YH, j2, j3 int32
	var CP, CQ, CR, CS, bA, d, e, YI, CT, YJ, YK, j4, CU, hO, YL, CV int32
	var CW, YM, YN, YO, YP, YQ, YR, CX, j5 int32
	var YS int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = C7, Hf, Iy, IH, Ja, Jb, Kv, KQ, Mi, MW, M4, Or, OM, P6, QI, QQ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Rf, Rt, SO, S9, Ut, U5, Vd, VL, VU, Wq, Wz, W4, Xd, XC, XT, X7
	_ = Yx
	CY = m.G0
	c = CY - 256
	m.G0 = c
	CZ = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[0])))
	if j6 == 0 {
		goto dM
	}
	if j6 != l0 {
		goto dN
	}
	j5 = 0
aJ:
	m.G0 = c + 256
	return j5
dM:
	j7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < j7 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = j7 + 1
dO:
	j8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[0]))) = l0
	gb = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[1]))) = gb
	gc = 0
	if gb == gc {
		bA = gc
		goto s
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < j9 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(gb))) = j9 + 1
dP:
	ka = m.G1
	kb = m.Env.PyImport_AddModuleRef(m, ka+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[2]))) = kb
	if kb == 0 {
		bA = gc
		goto s
	}
	kc = m.G1
	kd = m.Env.PyImport_AddModuleRef(m, kc+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[3]))) = kd
	if kd == 0 {
		bA = gc
		goto s
	}
	ke = 0
	hP = m.G1
	C3 = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[0])))
	C4 = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[2])))
	C5 = m.Env.PyObject_SetAttrString(m, C3, hP+95811, C4)
	a = m.M
	if C5 < ke {
		bA = ke
		goto s
	}
	C6 = m.G7
	hQ = *(*int32)(unsafe.Add(a, uint32(C6)))
	if hQ&-65536 == 51314688 {
		goto dQ
	}
	kf = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(hQ) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(hQ)>>(uint(kf)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	hR = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = hR + 52079
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = hR + 54375
	kg = c + 48
	C7 = m.Env.PyOS_snprintf(m, kg, int32(200), hR+72655, c+kf)
	a = m.M
	kh = 1
	hS = 0
	C8 = m.Env.PyErr_WarnEx(m, hS, kg, kh)
	a = m.M
	if C8 < hS {
		d = hS
		e = kh
		goto a
	}
dQ:
	hT = 0
	C9 = m.G1
	ki = m.Env.PyTuple_New(m, hT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C9)+uint32(_consts[4]))) = ki
	if ki == hT {
		bA = hT
		goto s
	}
	hU = 0
	kj = m.G1
	kk = m.Env.PyBytes_FromStringAndSize(m, kj+125320, hU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[5]))) = kk
	if kk == hU {
		bA = hU
		goto s
	}
	hV = 0
	kl = m.G1
	km = m.Env.PyUnicode_FromStringAndSize(m, kl+125320, hV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[6]))) = km
	if km == hV {
		bA = hV
		goto s
	}
	hW = 0
	aC = m.Env.PyBytes_FromStringAndSize(m, hW, int32(4148))
	a = m.M
	if aC == hW {
		d = hW
		e = 1
		goto a
	}
	dQ = aC + 16
	kn = 0
	ko = kn
	hX = kn
dR:
	Da = m.G1
	Db = int32(*(*uint8)(unsafe.Add(a, uint32(Da+189264+hX))))
	c5 = ko
	gd = Db | 65280
	bX = hX + 1
dS:
	if gd&1 == 0 {
		goto dT
	}
	Dc = m.G1
	Dd = int32(*(*uint8)(unsafe.Add(a, uint32(Dc+189264+bX))))
	*(*uint8)(unsafe.Add(a, uint32(dQ+c5))) = uint8(Dd)
	kp = 1
	gf = c5 + kp
	gg = bX + kp
dU:
	if 4148 <= uint32(gf) {
		goto dV
	}
	if gd&512 == 0 {
		ko = gf
		hX = gg
		goto dR
	}
	c5 = gf
	gd = int32(uint32(gd) >> 1)
	bX = gg
	goto dS
dN:
	C0 = m.G1
	C1 = m.G6
	C2 = *(*int32)(unsafe.Add(a, uint32(C1)))
	m.Env.PyErr_SetString(m, C2, C0+122903)
	a = m.M
	j5 = -1
	goto aJ
t:
	YQ = m.G1
	YR = *(*int32)(unsafe.Add(a, uint32(YQ)+uint32(_consts[0])))
	if YR != 0 {
		goto dW
	}
	CX = -1
dX:
	j5 = CX
	goto aJ
a:
	YI = m.G1
	CT = *(*int32)(unsafe.Add(a, uint32(YI)+uint32(_consts[0])))
	if CT == 0 {
		goto dY
	}
	YJ = m.G1
	YK = *(*int32)(unsafe.Add(a, uint32(YJ)+uint32(_consts[1])))
	if d^1|base.B2i32(YK == 0) != 0 {
		hO = CT
		goto dZ
	}
	j4 = m.G1
	Fn1387(m, j4+52074, e, j4+4222)
	a = m.M
	CU = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[0])))
	if CU == 0 {
		goto t
	}
	hO = CU
dZ:
	YL = m.G1
	*(*int32)(unsafe.Add(a, uint32(YL)+uint32(_consts[0]))) = 0
	CV = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < CV {
		goto t
	}
	CW = CV + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = CW
	if CW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
	goto t
s:
	d = bA
	e = 1
	goto a
dV:
	if gg != 2530 {
		goto d0
	}
	h2 = 0
	h3 = h2
	h4 = h2
	gh = h2
d1:
	Dh = m.G1
	Di = int32(*(*uint16)(unsafe.Add(a, uint32(Dh+188496+gh))))
	kt = Di & 511
	ku = 0
	gi = m.Env.PyUnicode_DecodeUTF8(m, dQ+h3, kt, ku)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gi
	if gi == ku {
		gj = gi
		goto aK
	}
	if uint32(h4) < 22 {
		gj = gi
		goto aK
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	Dj = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gj = Dj
aK:
	if gj != 0 {
		goto d2
	}
	kv = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kv {
		goto aL
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kw
	if kw != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aL:
	bA = 0
	goto s
dT:
	kq = bX + 2
	De = m.G1
	kr = De + 189264 + bX
	ks = int32(*(*int8)(unsafe.Add(a, uint32(kr))))
	hY = ks & 255
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(kr+1))))
	if ks <= -1 {
		goto d3
	}
	hZ = kq
	ge = dR
	h0 = hY
aM:
	h1 = ge + 3
	if h1 == 0 {
		goto d4
	}
	base.MemoryCopy(m, dQ+c5, dQ+(c5-(h0+ge))+-3, h1)
d4:
	gf = h1 + c5
	gg = hZ
	goto dU
d3:
	if !(base.I32_extend8_s(dR) < 0) {
		hZ = kq
		ge = dR & 31
		h0 = dR<<2&384 + hY
		goto aM
	}
	Df = m.G1
	Dg = int32(*(*uint8)(unsafe.Add(a, uint32(Df+189264+bX+2))))
	hZ = bX + 3
	ge = Dg
	h0 = dR<<7&16256 + hY
	goto aM
aN:
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	d = CR
	e = CS
	goto a
d0:
	YF = m.G1
	YG = m.G6
	YH = *(*int32)(unsafe.Add(a, uint32(YG)))
	m.Env.PyErr_SetString(m, YH, YF+71636)
	a = m.M
	j2 = 0
	j3 = 1
	CP = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < CP {
		d = j2
		e = j3
		goto a
	}
	CQ = CP + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = CQ
	if CQ != 0 {
		d = j2
		e = j3
		goto a
	}
	CR = j2
	CS = j3
	goto aN
d5:
	h5 = kx
	gk = -80
d6:
	kz = m.G1
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(kz+189184+gk+80))))
	kB = m.Env.PyBytes_FromStringAndSize(m, dQ+h5, kA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kz+962068+gk+984))) = kB
	if kB != 0 {
		goto d7
	}
	h6 = 0
	h7 = 1
	kC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kC {
		d = h6
		e = h7
		goto a
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kD
	if kD == 0 {
		CR = h6
		CS = h7
		goto aN
	}
	d = h6
	e = h7
	goto a
d2:
	Dk = m.G1
	*(*int32)(unsafe.Add(a, uint32(Dk+962068+gh+220))) = gj
	kx = h3 + kt
	ky = h4 + 1
	if ky != 171 {
		h3 = kx
		h4 = ky
		gh = gh + 4
		goto d1
	}
	goto d5
d8:
	kF = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kF {
		goto aO
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kG
	if kG != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aO:
	h8 = 220
d9:
	kH = 0
	Dl = m.G1
	Dm = *(*int32)(unsafe.Add(a, uint32(Dl+962068+h8)))
	Dn = m.Env.PyObject_Hash(m, Dm)
	a = m.M
	if Dn == -1 {
		bA = kH
		goto s
	}
	kI = h8 + 4
	if kI != 984 {
		h8 = kI
		goto d9
	}
	Do = m.G1
	h9 = Do + 963052
	ia = -25
ea:
	Dp = m.G1
	Dq = int32(*(*int8)(unsafe.Add(a, uint32(Dp+191808+ia+25))))
	kJ = m.Env.PyLong_FromLong(m, Dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h9))) = kJ
	if kJ == 0 {
		d = kH
		e = 1
		goto a
	}
	kK = ia + 1
	if kK != 0 {
		h9 = h9 + 4
		ia = kK
		goto ea
	}
	Dr = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = Dr
	kL = 1
	dS = m.Env.PyTuple_Pack(m, kL, c)
	a = m.M
	if dS == 0 {
		goto eb
	}
	kM = m.G1
	kN = Fn1371(m, 0, kM+787920, dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[7]))) = kN
	kO = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < kO {
		kQ = kN
		goto ec
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = kP
	if kP != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
ed:
	Ds = m.G1
	Dt = *(*int32)(unsafe.Add(a, uint32(Ds)+uint32(_consts[7])))
	kQ = Dt
ec:
	if kQ != 0 {
		goto aP
	}
eb:
	Du = m.Env.PyErr_Occurred(m)
	a = m.M
	if Du == 0 {
		goto aP
	}
	d = 1
	e = kL
	goto a
d7:
	kE = gk + 4
	if kE != 0 {
		h5 = h5 + kA
		gk = kE
		goto d6
	}
	goto d8
aP:
	Dv = m.Env.PyErr_Occurred(m)
	a = m.M
	if Dv != 0 {
		goto n
	}
	Dw = m.G1
	Dx = *(*int32)(unsafe.Add(a, uint32(Dw)+uint32(_consts[8])))
	if Dx == 0 {
		goto ee
	}
	ib = m.G1
	Dy = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[0])))
	Dz = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[9])))
	DA = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[10])))
	DB = m.Env.PyObject_SetAttr(m, Dy, Dz, DA)
	a = m.M
	if DB < 0 {
		goto n
	}
ee:
	ic = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ic == 0 {
		goto n
	}
	DC = m.G1
	DD = m.Env.PyDict_GetItemString(m, ic, DC+52079)
	a = m.M
	if DD != 0 {
		goto ef
	}
	kR = m.G1
	DE = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[0])))
	DF = m.Env.PyDict_SetItemString(m, ic, kR+52079, DE)
	a = m.M
	if DF < 0 {
		goto n
	}
ef:
	DG = Fn1372(m)
	a = m.M
	if DG < 0 {
		goto n
	}
	DH = Fn1373(m)
	a = m.M
	if DH < 0 {
		goto n
	}
	DI = Fn1374(m)
	a = m.M
	if DI < 0 {
		goto n
	}
	DJ = Fn1375(m)
	a = m.M
	if DJ < 0 {
		goto n
	}
	DK = Fn1376(m)
	a = m.M
	if DK < 0 {
		goto n
	}
	kS = m.G1
	DL = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = DL
	c6 = 1
	DM = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[12])))
	bY = Fn1377(m, DM, c+48, c6)
	a = m.M
	if bY != 0 {
		goto eg
	}
	d = c6
	e = 27
	goto a
n:
	CO = 1
	d = CO
	e = CO
	goto a
eg:
	kT = 27
	DN = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(DN)+uint32(_consts[11])))
	c7 = Fn1378(m, bY, kU)
	a = m.M
	if c7 == 0 {
		at = bY
		au = kT
		goto c
	}
	kV = 0
	DO = m.G1
	DP = *(*int32)(unsafe.Add(a, uint32(DO)+uint32(_consts[1])))
	DQ = m.Env.PyDict_SetItem(m, DP, kU, c7)
	a = m.M
	if DQ < kV {
		aj = bY
		ak = c7
		al = kT
		am = kV
		goto d
	}
	kW = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < kW {
		goto aQ
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = kX
	if kX != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
aQ:
	kY = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < kY {
		goto aR
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = kZ
	if kZ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aR:
	k0 = m.G1
	DR = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = DR
	DS = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[14])))
	bZ = Fn1377(m, DS, c+48, 1)
	a = m.M
	if bZ != 0 {
		goto eh
	}
	d = 1
	e = 28
	goto a
P:
	if c4 == 0 {
		goto aj
	}
	CG = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < CG {
		goto aj
	}
	CH = CG + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = CH
	if CH != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
aj:
	if c2 == 0 {
		goto ak
	}
	CI = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < CI {
		goto ak
	}
	CJ = CI + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = CJ
	if CJ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
ak:
	if c3 == 0 {
		goto al
	}
	CK = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < CK {
		goto al
	}
	CL = CK + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = CL
	if CL != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
al:
	if c1 == 0 {
		d = c6
		e = c0
		goto a
	}
	CM = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < CM {
		d = c6
		e = c0
		goto a
	}
	CN = CM + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = CN
	if CN != 0 {
		d = c6
		e = c0
		goto a
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	d = c6
	e = c0
	goto a
aS:
	CE = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < CE {
		c0 = hI
		c1 = hJ
		c2 = hK
		c3 = hL
		c4 = hM
		goto P
	}
	CF = CE + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = CF
	if CF != 0 {
		c0 = hI
		c1 = hJ
		c2 = hK
		c3 = hL
		c4 = hM
		goto P
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
	c0 = hI
	c1 = hJ
	c2 = hK
	c3 = hL
	c4 = hM
	goto P
Q:
	if ga == 0 {
		c0 = f5
		c1 = f6
		c2 = f7
		c3 = f8
		c4 = f9
		goto P
	}
	hI = f5
	hJ = f6
	hK = f7
	hL = f8
	hM = f9
	hN = ga
	goto aS
H:
	CC = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < CC {
		f5 = cT
		f6 = cV
		f7 = cW
		f8 = cX
		f9 = cY
		ga = cZ
		goto Q
	}
	CD = CC + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = CD
	if CD != 0 {
		f5 = cT
		f6 = cV
		f7 = cW
		f8 = cX
		f9 = cY
		ga = cZ
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
	f5 = cT
	f6 = cV
	f7 = cW
	f8 = cX
	f9 = cY
	ga = cZ
	goto Q
R:
	if fZ == 0 {
		f5 = fY
		f6 = f0
		f7 = f1
		f8 = f2
		f9 = f3
		ga = f4
		goto Q
	}
	cT = fY
	cU = fZ
	cV = f0
	cW = f1
	cX = f2
	cY = f3
	cZ = f4
	goto H
aT:
	CA = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < CA {
		fY = hA
		fZ = hB
		f0 = hD
		f1 = hE
		f2 = hF
		f3 = hG
		f4 = hH
		goto R
	}
	CB = CA + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = CB
	if CB != 0 {
		fY = hA
		fZ = hB
		f0 = hD
		f1 = hE
		f2 = hF
		f3 = hG
		f4 = hH
		goto R
	}
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
	fY = hA
	fZ = hB
	f0 = hD
	f1 = hE
	f2 = hF
	f3 = hG
	f4 = hH
	goto R
S:
	if fS == 0 {
		fY = fQ
		fZ = fR
		f0 = fT
		f1 = fU
		f2 = fV
		f3 = fW
		f4 = fX
		goto R
	}
	hA = fQ
	hB = fR
	hC = fS
	hD = fT
	hE = fU
	hF = fV
	hG = fW
	hH = fX
	goto aT
I:
	Cy = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < Cy {
		fQ = cK
		fR = cL
		fS = cM
		fT = cN
		fU = cO
		fV = cQ
		fW = cR
		fX = cS
		goto S
	}
	Cz = Cy + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = Cz
	if Cz != 0 {
		fQ = cK
		fR = cL
		fS = cM
		fT = cN
		fU = cO
		fV = cQ
		fW = cR
		fX = cS
		goto S
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
	fQ = cK
	fR = cL
	fS = cM
	fT = cN
	fU = cO
	fV = cQ
	fW = cR
	fX = cS
	goto S
T:
	if fM == 0 {
		fQ = fH
		fR = fI
		fS = fJ
		fT = fK
		fU = fL
		fV = fN
		fW = fO
		fX = fP
		goto S
	}
	cK = fH
	cL = fI
	cM = fJ
	cN = fK
	cO = fL
	cP = fM
	cQ = fN
	cR = fO
	cS = fP
	goto I
aU:
	Cw = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < Cw {
		fH = hr
		fI = hs
		fJ = ht
		fK = hu
		fL = hv
		fM = hw
		fN = hx
		fO = hy
		fP = hz
		goto T
	}
	Cx = Cw + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = Cx
	if Cx != 0 {
		fH = hr
		fI = hs
		fJ = ht
		fK = hu
		fL = hv
		fM = hw
		fN = hx
		fO = hy
		fP = hz
		goto T
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
	fH = hr
	fI = hs
	fJ = ht
	fK = hu
	fL = hv
	fM = hw
	fN = hx
	fO = hy
	fP = hz
	goto T
b:
	Cu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Cu {
		goto aV
	}
	Cv = Cu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Cv
	if Cv != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aV:
	if h == 0 {
		fH = i
		fI = j
		fJ = k
		fK = l
		fL = n
		fM = o
		fN = p
		fO = q
		fP = r
		goto T
	}
	hq = h
	hr = i
	hs = j
	ht = k
	hu = l
	hv = n
	hw = o
	hx = p
	hy = q
	hz = r
	goto aU
J:
	Ct = 0
	g = fy
	h = Ct
	i = fz
	j = fA
	k = fB
	l = fC
	n = fD
	o = Ct
	p = fE
	q = fF
	r = fG
	goto b
am:
	Cs = 0
	fy = jV
	fz = jW
	fA = Cs
	fB = Cs
	fC = jX
	fD = jY
	fE = jZ
	fF = j0
	fG = j1
	goto J
aW:
	Cr = 0
	jV = Cm
	jW = Cn
	jX = Co
	jY = Cp
	jZ = Cq
	j0 = Cr
	j1 = Cr
	goto am
an:
	Cl = 0
	Cm = jS
	Cn = jT
	Co = jU
	Cp = Cl
	Cq = Cl
	goto aW
c:
	jS = at
	jT = au
	jU = 0
	goto an
K:
	Ck = 0
	g = fp
	h = fq
	i = fr
	j = Ck
	k = fs
	l = ft
	n = fu
	o = Ck
	p = fv
	q = fw
	r = fx
	goto b
aX:
	Cj = 0
	fp = Cc
	fq = Cd
	fr = Ce
	fs = Cf
	ft = Cg
	fu = Ch
	fv = Ci
	fw = Cj
	fx = Cj
	goto K
e:
	Cc = an
	Cd = ao
	Ce = ap
	Cf = aq
	Cg = ar
	Ch = 0
	Ci = as
	goto aX
l:
	an = a2
	ao = a3
	ap = a4
	aq = a5
	ar = a6
	as = 0
	goto e
d:
	a2 = aj
	a3 = ak
	a4 = al
	a5 = am
	a6 = 0
	goto l
eh:
	k1 = 28
	DT = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(DT)+uint32(_consts[13])))
	c8 = Fn1378(m, bZ, k2)
	a = m.M
	if c8 == 0 {
		at = bZ
		au = k1
		goto c
	}
	k3 = 0
	DU = m.G1
	DV = *(*int32)(unsafe.Add(a, uint32(DU)+uint32(_consts[1])))
	DW = m.Env.PyDict_SetItem(m, DV, k2, c8)
	a = m.M
	if DW < k3 {
		aj = bZ
		ak = c8
		al = k1
		am = k3
		goto d
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < k4 {
		goto aY
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = k5
	if k5 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
aY:
	k6 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < k6 {
		goto aZ
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = k7
	if k7 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aZ:
	k8 = m.G1
	DX = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = DX
	DY = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[16])))
	b0 = Fn1377(m, DY, c+48, 1)
	a = m.M
	if b0 == 0 {
		d = 1
		e = 29
		goto a
	}
	k9 = 29
	DZ = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(DZ)+uint32(_consts[15])))
	c9 = Fn1378(m, b0, la)
	a = m.M
	if c9 == 0 {
		at = b0
		au = k9
		goto c
	}
	lb = 0
	D0 = m.G1
	D1 = *(*int32)(unsafe.Add(a, uint32(D0)+uint32(_consts[1])))
	D2 = m.Env.PyDict_SetItem(m, D1, la, c9)
	a = m.M
	if D2 < lb {
		aj = b0
		ak = c9
		al = k9
		am = lb
		goto d
	}
	lc = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < lc {
		goto a0
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = ld
	if ld != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
a0:
	le = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < le {
		goto a1
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = lf
	if lf != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
a1:
	lg = m.G1
	D3 = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = D3
	D4 = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[18])))
	b1 = Fn1377(m, D4, c+48, 1)
	a = m.M
	if b1 == 0 {
		d = 1
		e = 30
		goto a
	}
	lh = 30
	D5 = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(D5)+uint32(_consts[17])))
	da = Fn1378(m, b1, li)
	a = m.M
	if da == 0 {
		at = b1
		au = lh
		goto c
	}
	lj = 0
	D6 = m.G1
	D7 = *(*int32)(unsafe.Add(a, uint32(D6)+uint32(_consts[1])))
	D8 = m.Env.PyDict_SetItem(m, D7, li, da)
	a = m.M
	if D8 < lj {
		aj = b1
		ak = da
		al = lh
		am = lj
		goto d
	}
	lk = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < lk {
		goto a2
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = ll
	if ll != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
a2:
	lm = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < lm {
		goto a3
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ln
	if ln != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
a3:
	lo = m.G1
	D9 = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = D9
	Ea = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[20])))
	b2 = Fn1377(m, Ea, c+48, 1)
	a = m.M
	if b2 == 0 {
		d = 1
		e = 31
		goto a
	}
	lp = 31
	Eb = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(Eb)+uint32(_consts[19])))
	db = Fn1378(m, b2, lq)
	a = m.M
	if db == 0 {
		at = b2
		au = lp
		goto c
	}
	lr = 0
	Ec = m.G1
	Ed = *(*int32)(unsafe.Add(a, uint32(Ec)+uint32(_consts[1])))
	Ee = m.Env.PyDict_SetItem(m, Ed, lq, db)
	a = m.M
	if Ee < lr {
		aj = b2
		ak = db
		al = lp
		am = lr
		goto d
	}
	ls = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < ls {
		goto a4
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = lt
	if lt != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
a4:
	lu = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < lu {
		goto a5
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = lv
	if lv != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
a5:
	id = m.G1
	Ef = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Ef
	Eg = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Eg
	Eh = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[23])))
	a7 = Fn1377(m, Eh, c+48, 2)
	a = m.M
	if a7 == 0 {
		d = 1
		e = 32
		goto a
	}
	lw = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[22])))
	gl = 32
	ly = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[21])))
	dc = Fn1378(m, a7, ly)
	a = m.M
	if dc == 0 {
		at = a7
		au = gl
		goto c
	}
	lz = 0
	Ei = m.G1
	Ej = *(*int32)(unsafe.Add(a, uint32(Ei)+uint32(_consts[1])))
	Ek = m.Env.PyDict_SetItem(m, Ej, ly, dc)
	a = m.M
	if Ek < lz {
		B7 = a7
		B8 = dc
		B9 = gl
		Ca = lz
		goto a6
	}
	lA = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < lA {
		goto a7
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = lB
	if lB != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
a7:
	dd = Fn1378(m, a7, lx)
	a = m.M
	if dd == 0 {
		at = a7
		au = gl
		goto c
	}
	lC = 0
	El = m.G1
	Em = *(*int32)(unsafe.Add(a, uint32(El)+uint32(_consts[1])))
	En = m.Env.PyDict_SetItem(m, Em, lx, dd)
	a = m.M
	if En < lC {
		aj = a7
		ak = dd
		al = gl
		am = lC
		goto d
	}
	lD = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < lD {
		goto a8
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = lE
	if lE != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
a8:
	lF = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < lF {
		goto a9
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = lG
	if lG != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
a9:
	lH = m.G1
	Eo = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Eo
	Ep = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[25])))
	b3 = Fn1377(m, Ep, c+48, 1)
	a = m.M
	if b3 != 0 {
		goto ei
	}
	d = 1
	e = 34
	goto a
U:
	Cb = 0
	g = hh
	h = hi
	i = hj
	j = hk
	k = Cb
	l = hl
	n = hm
	o = Cb
	p = hn
	q = ho
	r = hp
	goto b
a6:
	fo = 0
	hh = B7
	hi = B8
	hj = B9
	hk = fo
	hl = fo
	hm = Ca
	hn = fo
	ho = fo
	hp = fo
	goto U
ei:
	lI = 34
	Eq = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(Eq)+uint32(_consts[24])))
	de = Fn1378(m, b3, lJ)
	a = m.M
	if de == 0 {
		at = b3
		au = lI
		goto c
	}
	lK = 0
	Er = m.G1
	Es = *(*int32)(unsafe.Add(a, uint32(Er)+uint32(_consts[1])))
	Et = m.Env.PyDict_SetItem(m, Es, lJ, de)
	a = m.M
	if Et < lK {
		aj = b3
		ak = de
		al = lI
		am = lK
		goto d
	}
	lL = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < lL {
		goto ba
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = lM
	if lM != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
ba:
	lN = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < lN {
		goto bb
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = lO
	if lO != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
bb:
	lP = m.G1
	Eu = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Eu
	Ev = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[27])))
	b4 = Fn1377(m, Ev, c+48, 1)
	a = m.M
	if b4 == 0 {
		d = 1
		e = 36
		goto a
	}
	lQ = 36
	Ew = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(Ew)+uint32(_consts[26])))
	df = Fn1378(m, b4, lR)
	a = m.M
	if df == 0 {
		at = b4
		au = lQ
		goto c
	}
	lS = 0
	Ex = m.G1
	Ey = *(*int32)(unsafe.Add(a, uint32(Ex)+uint32(_consts[1])))
	Ez = m.Env.PyDict_SetItem(m, Ey, lR, df)
	a = m.M
	if Ez < lS {
		aj = b4
		ak = df
		al = lQ
		am = lS
		goto d
	}
	lT = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < lT {
		goto bc
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = lU
	if lU != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
bc:
	lV = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < lV {
		goto bd
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = lW
	if lW != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bd:
	lX = m.G1
	EA = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = EA
	EB = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[29])))
	b5 = Fn1377(m, EB, c+48, 1)
	a = m.M
	if b5 == 0 {
		d = 1
		e = 37
		goto a
	}
	lY = 37
	EC = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(EC)+uint32(_consts[28])))
	dg = Fn1378(m, b5, lZ)
	a = m.M
	if dg == 0 {
		at = b5
		au = lY
		goto c
	}
	l1 = 0
	ED = m.G1
	EE = *(*int32)(unsafe.Add(a, uint32(ED)+uint32(_consts[1])))
	EF = m.Env.PyDict_SetItem(m, EE, lZ, dg)
	a = m.M
	if EF < l1 {
		aj = b5
		ak = dg
		al = lY
		am = l1
		goto d
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < l2 {
		goto be
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = l3
	if l3 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
be:
	l4 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < l4 {
		goto bf
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = l5
	if l5 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
bf:
	l6 = m.G1
	EG = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = EG
	EH = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[31])))
	b6 = Fn1377(m, EH, c+48, 1)
	a = m.M
	if b6 == 0 {
		d = 1
		e = 38
		goto a
	}
	l7 = 38
	EI = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(EI)+uint32(_consts[30])))
	dh = Fn1378(m, b6, l8)
	a = m.M
	if dh == 0 {
		at = b6
		au = l7
		goto c
	}
	l9 = 0
	EJ = m.G1
	EK = *(*int32)(unsafe.Add(a, uint32(EJ)+uint32(_consts[1])))
	EL = m.Env.PyDict_SetItem(m, EK, l8, dh)
	a = m.M
	if EL < l9 {
		aj = b6
		ak = dh
		al = l7
		am = l9
		goto d
	}
	ma = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < ma {
		goto bg
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = mb
	if mb != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
bg:
	mc = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < mc {
		goto bh
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = md
	if md != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
bh:
	me = m.G1
	EM = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = EM
	EN = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[33])))
	b7 = Fn1377(m, EN, c+48, 1)
	a = m.M
	if b7 == 0 {
		d = 1
		e = 39
		goto a
	}
	mf = 39
	EO = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(EO)+uint32(_consts[32])))
	di = Fn1378(m, b7, mg)
	a = m.M
	if di == 0 {
		at = b7
		au = mf
		goto c
	}
	mh = 0
	EP = m.G1
	EQ = *(*int32)(unsafe.Add(a, uint32(EP)+uint32(_consts[1])))
	ER = m.Env.PyDict_SetItem(m, EQ, mg, di)
	a = m.M
	if ER < mh {
		aj = b7
		ak = di
		al = mf
		am = mh
		goto d
	}
	mi = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < mi {
		goto bi
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = mj
	if mj != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
bi:
	mk = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < mk {
		goto bj
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = ml
	if ml != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
bj:
	mm = m.G1
	ES = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ES
	ET = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[35])))
	b8 = Fn1377(m, ET, c+48, 1)
	a = m.M
	if b8 == 0 {
		d = 1
		e = 40
		goto a
	}
	mn = 40
	EU = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(EU)+uint32(_consts[34])))
	dj = Fn1378(m, b8, mo)
	a = m.M
	if dj == 0 {
		at = b8
		au = mn
		goto c
	}
	mp = 0
	EV = m.G1
	EW = *(*int32)(unsafe.Add(a, uint32(EV)+uint32(_consts[1])))
	EX = m.Env.PyDict_SetItem(m, EW, mo, dj)
	a = m.M
	if EX < mp {
		aj = b8
		ak = dj
		al = mn
		am = mp
		goto d
	}
	mq = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < mq {
		goto bk
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = mr
	if mr != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
bk:
	ms = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ms {
		goto bl
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = mt
	if mt != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
bl:
	mu = m.G1
	EY = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = EY
	EZ = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[37])))
	b9 = Fn1377(m, EZ, c+48, 1)
	a = m.M
	if b9 == 0 {
		d = 1
		e = 41
		goto a
	}
	mv = 41
	E0 = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(E0)+uint32(_consts[36])))
	dk = Fn1378(m, b9, mw)
	a = m.M
	if dk == 0 {
		at = b9
		au = mv
		goto c
	}
	mx = 0
	E1 = m.G1
	E2 = *(*int32)(unsafe.Add(a, uint32(E1)+uint32(_consts[1])))
	E3 = m.Env.PyDict_SetItem(m, E2, mw, dk)
	a = m.M
	if E3 < mx {
		aj = b9
		ak = dk
		al = mv
		am = mx
		goto d
	}
	my = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < my {
		goto bm
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = mz
	if mz != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
bm:
	mA = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < mA {
		goto bn
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = mB
	if mB != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
bn:
	mC = m.G1
	E4 = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = E4
	E5 = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[39])))
	ca = Fn1377(m, E5, c+48, 1)
	a = m.M
	if ca == 0 {
		d = 1
		e = 42
		goto a
	}
	mD = 42
	E6 = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(E6)+uint32(_consts[38])))
	dl = Fn1378(m, ca, mE)
	a = m.M
	if dl == 0 {
		at = ca
		au = mD
		goto c
	}
	mF = 0
	E7 = m.G1
	E8 = *(*int32)(unsafe.Add(a, uint32(E7)+uint32(_consts[1])))
	E9 = m.Env.PyDict_SetItem(m, E8, mE, dl)
	a = m.M
	if E9 < mF {
		aj = ca
		ak = dl
		al = mD
		am = mF
		goto d
	}
	mG = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < mG {
		goto bo
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = mH
	if mH != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
bo:
	mI = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < mI {
		goto bp
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = mJ
	if mJ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
bp:
	mK = m.G1
	YS = *(*int64)(unsafe.Add(a, uint32(mK)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = YS
	Fa = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[41])))
	a8 = Fn1377(m, Fa, c+48, 2)
	a = m.M
	if a8 == 0 {
		d = 1
		e = 43
		goto a
	}
	mL = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[42])))
	gm = 43
	mN = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[40])))
	dm = Fn1378(m, a8, mN)
	a = m.M
	if dm == 0 {
		at = a8
		au = gm
		goto c
	}
	mO = 0
	Fb = m.G1
	Fc = *(*int32)(unsafe.Add(a, uint32(Fb)+uint32(_consts[1])))
	Fd = m.Env.PyDict_SetItem(m, Fc, mN, dm)
	a = m.M
	if Fd < mO {
		B7 = a8
		B8 = dm
		B9 = gm
		Ca = mO
		goto a6
	}
	mP = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < mP {
		goto bq
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = mQ
	if mQ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
bq:
	dn = Fn1378(m, a8, mM)
	a = m.M
	if dn == 0 {
		at = a8
		au = gm
		goto c
	}
	mR = 0
	Fe = m.G1
	Ff = *(*int32)(unsafe.Add(a, uint32(Fe)+uint32(_consts[1])))
	Fg = m.Env.PyDict_SetItem(m, Ff, mM, dn)
	a = m.M
	if Fg < mR {
		aj = a8
		ak = dn
		al = gm
		am = mR
		goto d
	}
	mS = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < mS {
		goto br
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = mT
	if mT != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
br:
	mU = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < mU {
		goto bs
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = mV
	if mV != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bs:
	Fh = m.G1
	Fi = *(*int32)(unsafe.Add(a, uint32(Fh)+uint32(_consts[15])))
	do = Fn1379(m, Fi)
	a = m.M
	if do == 0 {
		goto bt
	}
	Fj = m.G1
	Fk = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[9])))
	dT = Fn1379(m, Fk)
	a = m.M
	if dT != 0 {
		goto ej
	}
	cb = 0
	cK = 45
	cL = cb
	cM = cb
	cN = cb
	cO = cb
	cP = do
	cQ = cb
	cR = cb
	cS = cb
	goto I
bt:
	d = 1
	e = 45
	goto a
ej:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = dT
	dp = Fn1380(m, do, c+52, -2147483647)
	a = m.M
	mW = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < mW {
		goto bu
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = mX
	if mX != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
bu:
	mY = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < mY {
		goto bv
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = mZ
	if mZ != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
bv:
	if dp == 0 {
		goto bt
	}
	gn = 0
	m0 = m.G1
	Fl = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[1])))
	Fm = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[43])))
	Fn = m.Env.PyDict_SetItem(m, Fl, Fm, dp)
	a = m.M
	if !(gn <= Fn) {
		jS = dp
		jT = 45
		jU = gn
		goto an
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < m1 {
		goto bw
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = m2
	if m2 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
bw:
	Fo = m.G1
	Fp = *(*int32)(unsafe.Add(a, uint32(Fo)+uint32(_consts[13])))
	dq = Fn1379(m, Fp)
	a = m.M
	if dq == 0 {
		d = 1
		e = 48
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dq
	ie = 48
	aa = m.Env.PyTuple_FromArray(m, c+ie, int32(1))
	a = m.M
	if aa == 0 {
		jS = dq
		jT = ie
		jU = gn
		goto an
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < m3 {
		goto bx
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = m4
	if m4 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
bx:
	m5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < m5 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = m5 + 1
ek:
	t = Fn1381(m, aa)
	a = m.M
	if t == 0 {
		cc = 0
		g = aa
		h = cc
		i = ie
		j = cc
		k = cc
		l = gn
		n = cc
		o = aa
		p = cc
		q = cc
		r = cc
		goto b
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < m6 {
		goto by
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = m7
	if m7 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
by:
	v = Fn1382(m, t)
	a = m.M
	if v != 0 {
		goto el
	}
	m8 = 0
	B1 = 48
	B2 = t
	B3 = m8
	B4 = aa
	B5 = m8
em:
	hd = 0
	cK = B1
	cL = hd
	cM = B2
	cN = B3
	cO = hd
	cP = B4
	cQ = B5
	cR = hd
	cS = hd
	goto I
B:
	hg = 0
	hA = dM
	hB = dN
	hC = dO
	hD = hg
	hE = hg
	hF = hg
	hG = hg
	hH = dP
	goto aT
L:
	dM = fl
	dN = fm
	dO = fn
	dP = 0
	goto B
M:
	fy = fd
	fz = fe
	fA = 0
	fB = ff
	fC = fg
	fD = fh
	fE = fi
	fF = fj
	fG = fk
	goto J
m:
	hf = 0
	fd = aY
	fe = aZ
	ff = a0
	fg = hf
	fh = a1
	fi = hf
	fj = hf
	fk = hf
	goto M
ao:
	B6 = 0
	Cc = w
	Cd = D
	Ce = Q
	Cf = x
	Cg = B6
	Ch = jR
	Ci = B6
	goto aX
w:
	he = 0
	fp = bS
	fq = bT
	fr = bU
	fs = bV
	ft = he
	fu = he
	fv = he
	fw = bW
	fx = he
	goto K
el:
	gp = 48
	ig = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[44])))
	Fq = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[45])))
	Fr = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[46])))
	b = Fn1383(m, v, t, m9, m9, Fq, Fr)
	a = m.M
	if b == 0 {
		cd = 0
		g = v
		h = cd
		i = gp
		j = cd
		k = t
		l = cd
		n = cd
		o = aa
		p = cd
		q = cd
		r = cd
		goto b
	}
	if t == aa {
		goto bz
	}
	na = 0
	Fs = m.G1
	Ft = m.Env.PyDict_SetItemString(m, b, Fs+96764, aa)
	a = m.M
	if na <= Ft {
		goto bz
	}
	nb = 0
	BO = v
	BP = b
	BQ = gp
	BR = t
	BS = nb
	BT = na
	BU = aa
	BV = nb
en:
	e4 = BO
	e5 = BP
	e6 = BQ
	e7 = BR
	e8 = BS
	e9 = BT
	fa = BU
	fb = BV
	fc = 0
V:
	BW = 0
	g = e4
	h = e5
	i = e6
	j = BW
	k = e7
	l = e8
	n = e9
	o = fa
	p = fb
	q = fc
	r = BW
	goto b
bA:
	B1 = BY
	B2 = x
	B3 = 0
	B4 = BZ
	B5 = B0
	goto em
u:
	hc = 0
	hq = bu
	hr = bv
	hs = bw
	ht = bx
	hu = hc
	hv = hc
	hw = by
	hx = hc
	hy = hc
	hz = bz
	goto aU
W:
	BX = 0
	bu = g8
	bv = g9
	bw = BX
	bx = ha
	by = hb
	bz = BX
	goto u
bz:
	nc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < nc {
		goto bB
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = nd
	if nd != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bB:
	Fu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fv = m.G16
	ne = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[47])))
	ng = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[48])))
	if Fu != Fv {
		goto eo
	}
	Fw = m.Env.PyDict_SetItem(m, b, ng, nf)
	a = m.M
	nh = Fw
ep:
	ni = 0
	if ni <= nh {
		goto eq
	}
	a2 = v
	a3 = b
	a4 = 61
	a5 = t
	a6 = ni
	goto l
eo:
	Fx = m.Env.PyObject_SetItem(m, b, ng, nf)
	a = m.M
	nh = Fx
	goto ep
eq:
	Fy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fz = m.G16
	nj = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[49])))
	nl = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[50])))
	if Fy != Fz {
		goto er
	}
	FA = m.Env.PyDict_SetItem(m, b, nl, nk)
	a = m.M
	nm = FA
es:
	nn = 0
	if nn <= nm {
		goto et
	}
	a2 = v
	a3 = b
	a4 = 62
	a5 = t
	a6 = nn
	goto l
er:
	FB = m.Env.PyObject_SetItem(m, b, nl, nk)
	a = m.M
	nm = FB
	goto es
et:
	FC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	FD = m.G16
	no = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[51])))
	nq = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[52])))
	if FC != FD {
		goto eu
	}
	FE = m.Env.PyDict_SetItem(m, b, nq, np)
	a = m.M
	nr = FE
ev:
	ns = 0
	if ns <= nr {
		goto ew
	}
	a2 = v
	a3 = b
	a4 = 63
	a5 = t
	a6 = ns
	goto l
eu:
	FF = m.Env.PyObject_SetItem(m, b, nq, np)
	a = m.M
	nr = FF
	goto ev
ew:
	FG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	FH = m.G16
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[53])))
	nv = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[54])))
	if FG != FH {
		goto ex
	}
	FI = m.Env.PyDict_SetItem(m, b, nv, nu)
	a = m.M
	nw = FI
ey:
	nx = 0
	if nx <= nw {
		goto ez
	}
	a2 = v
	a3 = b
	a4 = 64
	a5 = t
	a6 = nx
	goto l
ex:
	FJ = m.Env.PyObject_SetItem(m, b, nv, nu)
	a = m.M
	nw = FJ
	goto ey
ez:
	FK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	FL = m.G16
	ny = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[55])))
	nA = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[56])))
	if FK != FL {
		goto eA
	}
	FM = m.Env.PyDict_SetItem(m, b, nA, nz)
	a = m.M
	nB = FM
eB:
	nC = 0
	if nC <= nB {
		goto eC
	}
	a2 = v
	a3 = b
	a4 = 65
	a5 = t
	a6 = nC
	goto l
eA:
	FN = m.Env.PyObject_SetItem(m, b, nA, nz)
	a = m.M
	nB = FN
	goto eB
eC:
	FO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	FP = m.G16
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[57])))
	nF = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[58])))
	if FO != FP {
		goto eD
	}
	FQ = m.Env.PyDict_SetItem(m, b, nF, nE)
	a = m.M
	nG = FQ
eE:
	nH = 0
	if nH <= nG {
		goto eF
	}
	a2 = v
	a3 = b
	a4 = 66
	a5 = t
	a6 = nH
	goto l
eD:
	FR = m.Env.PyObject_SetItem(m, b, nF, nE)
	a = m.M
	nG = FR
	goto eE
eF:
	FS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	FT = m.G16
	nI = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[59])))
	nK = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[60])))
	if FS != FT {
		goto eG
	}
	FU = m.Env.PyDict_SetItem(m, b, nK, nJ)
	a = m.M
	nL = FU
eH:
	nM = 0
	if nM <= nL {
		goto eI
	}
	a2 = v
	a3 = b
	a4 = 67
	a5 = t
	a6 = nM
	goto l
eG:
	FV = m.Env.PyObject_SetItem(m, b, nK, nJ)
	a = m.M
	nL = FV
	goto eH
eI:
	FW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	FX = m.G16
	nN = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[61])))
	nP = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[62])))
	if FW != FX {
		goto eJ
	}
	FY = m.Env.PyDict_SetItem(m, b, nP, nO)
	a = m.M
	nQ = FY
eK:
	nR = 0
	if nR <= nQ {
		goto eL
	}
	a2 = v
	a3 = b
	a4 = 68
	a5 = t
	a6 = nR
	goto l
eJ:
	FZ = m.Env.PyObject_SetItem(m, b, nP, nO)
	a = m.M
	nQ = FZ
	goto eK
eL:
	F0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F1 = m.G16
	nS = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[63])))
	nU = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[64])))
	if F0 != F1 {
		goto eM
	}
	F2 = m.Env.PyDict_SetItem(m, b, nU, nT)
	a = m.M
	nV = F2
eN:
	nW = 0
	if nW <= nV {
		goto eO
	}
	a2 = v
	a3 = b
	a4 = 69
	a5 = t
	a6 = nW
	goto l
eM:
	F3 = m.Env.PyObject_SetItem(m, b, nU, nT)
	a = m.M
	nV = F3
	goto eN
eO:
	F4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F5 = m.G16
	nX = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[65])))
	nZ = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[66])))
	if F4 != F5 {
		goto eP
	}
	F6 = m.Env.PyDict_SetItem(m, b, nZ, nY)
	a = m.M
	n0 = F6
eQ:
	n1 = 0
	if n1 <= n0 {
		goto eR
	}
	a2 = v
	a3 = b
	a4 = 70
	a5 = t
	a6 = n1
	goto l
eP:
	F7 = m.Env.PyObject_SetItem(m, b, nZ, nY)
	a = m.M
	n0 = F7
	goto eQ
eR:
	F8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F9 = m.G16
	n2 = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[67])))
	n4 = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[68])))
	if F8 != F9 {
		goto eS
	}
	Ga = m.Env.PyDict_SetItem(m, b, n4, n3)
	a = m.M
	n5 = Ga
eT:
	n6 = 0
	if n6 <= n5 {
		goto eU
	}
	an = v
	ao = b
	ap = 71
	aq = t
	ar = 0
	as = n6
	goto e
eS:
	Gb = m.Env.PyObject_SetItem(m, b, n4, n3)
	a = m.M
	n5 = Gb
	goto eT
eU:
	Gc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Gd = m.G16
	n7 = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[69])))
	n9 = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[70])))
	if Gc != Gd {
		goto eV
	}
	Ge = m.Env.PyDict_SetItem(m, b, n9, n8)
	a = m.M
	oa = Ge
eW:
	ob = 0
	if ob <= oa {
		goto eX
	}
	an = v
	ao = b
	ap = 72
	aq = t
	ar = 0
	as = ob
	goto e
eV:
	Gf = m.Env.PyObject_SetItem(m, b, n9, n8)
	a = m.M
	oa = Gf
	goto eW
eX:
	Gg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Gh = m.G16
	oc = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[71])))
	oe = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[72])))
	if Gg != Gh {
		goto eY
	}
	Gi = m.Env.PyDict_SetItem(m, b, oe, od)
	a = m.M
	of = Gi
eZ:
	og = 0
	if og <= of {
		goto e0
	}
	an = v
	ao = b
	ap = 73
	aq = t
	ar = 0
	as = og
	goto e
eY:
	Gj = m.Env.PyObject_SetItem(m, b, oe, od)
	a = m.M
	of = Gj
	goto eZ
e0:
	Gk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Gl = m.G16
	oh = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[73])))
	oj = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[74])))
	if Gk != Gl {
		goto e1
	}
	Gm = m.Env.PyDict_SetItem(m, b, oj, oi)
	a = m.M
	ok = Gm
e2:
	ol = 0
	if ol <= ok {
		goto e3
	}
	an = v
	ao = b
	ap = 74
	aq = t
	ar = 0
	as = ol
	goto e
e1:
	Gn = m.Env.PyObject_SetItem(m, b, oj, oi)
	a = m.M
	ok = Gn
	goto e2
e3:
	Go = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Gp = m.G16
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[75])))
	oo = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[76])))
	if Go != Gp {
		goto e4
	}
	Gq = m.Env.PyDict_SetItem(m, b, oo, on)
	a = m.M
	op = Gq
e5:
	oq = 0
	if oq <= op {
		goto e6
	}
	an = v
	ao = b
	ap = 75
	aq = t
	ar = 0
	as = oq
	goto e
e4:
	Gr = m.Env.PyObject_SetItem(m, b, oo, on)
	a = m.M
	op = Gr
	goto e5
e6:
	Gs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Gt = m.G16
	or = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[77])))
	ot = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[78])))
	if Gs != Gt {
		goto e7
	}
	Gu = m.Env.PyDict_SetItem(m, b, ot, os)
	a = m.M
	ou = Gu
e8:
	ov = 0
	if ov <= ou {
		goto e9
	}
	an = v
	ao = b
	ap = 76
	aq = t
	ar = 0
	as = ov
	goto e
e7:
	Gv = m.Env.PyObject_SetItem(m, b, ot, os)
	a = m.M
	ou = Gv
	goto e8
e9:
	Gw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Gx = m.G16
	ow = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[79])))
	oy = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[80])))
	if Gw != Gx {
		goto fa
	}
	Gy = m.Env.PyDict_SetItem(m, b, oy, ox)
	a = m.M
	oz = Gy
fb:
	oA = 0
	if oA <= oz {
		goto fc
	}
	an = v
	ao = b
	ap = 77
	aq = t
	ar = 0
	as = oA
	goto e
fa:
	Gz = m.Env.PyObject_SetItem(m, b, oy, ox)
	a = m.M
	oz = Gz
	goto fb
fc:
	GA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	GB = m.G16
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[81])))
	oD = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[82])))
	if GA != GB {
		goto fd
	}
	GC = m.Env.PyDict_SetItem(m, b, oD, oC)
	a = m.M
	oE = GC
fe:
	oF = 0
	if oF <= oE {
		goto ff
	}
	an = v
	ao = b
	ap = 78
	aq = t
	ar = 0
	as = oF
	goto e
fd:
	GD = m.Env.PyObject_SetItem(m, b, oD, oC)
	a = m.M
	oE = GD
	goto fe
ff:
	GE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	GF = m.G16
	oG = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[83])))
	oI = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[84])))
	if GE != GF {
		goto fg
	}
	GG = m.Env.PyDict_SetItem(m, b, oI, oH)
	a = m.M
	oJ = GG
fh:
	oK = 0
	if oK <= oJ {
		goto fi
	}
	an = v
	ao = b
	ap = 79
	aq = t
	ar = 0
	as = oK
	goto e
fg:
	GH = m.Env.PyObject_SetItem(m, b, oI, oH)
	a = m.M
	oJ = GH
	goto fh
fi:
	GI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	GJ = m.G16
	oL = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[85])))
	oN = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[86])))
	if GI != GJ {
		goto fj
	}
	GK = m.Env.PyDict_SetItem(m, b, oN, oM)
	a = m.M
	oO = GK
fk:
	oP = 0
	if oP <= oO {
		goto fl
	}
	an = v
	ao = b
	ap = 80
	aq = t
	ar = 0
	as = oP
	goto e
fj:
	GL = m.Env.PyObject_SetItem(m, b, oN, oM)
	a = m.M
	oO = GL
	goto fk
fl:
	GM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	GN = m.G16
	oQ = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[87])))
	oS = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[88])))
	if GM != GN {
		goto fm
	}
	GO = m.Env.PyDict_SetItem(m, b, oS, oR)
	a = m.M
	oT = GO
fn:
	oU = 0
	if oU <= oT {
		goto fo
	}
	an = v
	ao = b
	ap = 81
	aq = t
	ar = 0
	as = oU
	goto e
fm:
	GP = m.Env.PyObject_SetItem(m, b, oS, oR)
	a = m.M
	oT = GP
	goto fn
fo:
	GQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	GR = m.G16
	oV = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[89])))
	oX = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[90])))
	if GQ != GR {
		goto fp
	}
	GS = m.Env.PyDict_SetItem(m, b, oX, oW)
	a = m.M
	oY = GS
fq:
	oZ = 0
	if oZ <= oY {
		goto fr
	}
	an = v
	ao = b
	ap = 82
	aq = t
	ar = 0
	as = oZ
	goto e
fp:
	GT = m.Env.PyObject_SetItem(m, b, oX, oW)
	a = m.M
	oY = GT
	goto fq
fr:
	GU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	GV = m.G16
	o0 = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[91])))
	o2 = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[92])))
	if GU != GV {
		goto fs
	}
	GW = m.Env.PyDict_SetItem(m, b, o2, o1)
	a = m.M
	o3 = GW
ft:
	o4 = 0
	if o4 <= o3 {
		goto fu
	}
	an = v
	ao = b
	ap = 83
	aq = t
	ar = 0
	as = o4
	goto e
fs:
	GX = m.Env.PyObject_SetItem(m, b, o2, o1)
	a = m.M
	o3 = GX
	goto ft
fu:
	GY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	GZ = m.G16
	o5 = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[93])))
	o7 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[94])))
	if GY != GZ {
		goto fv
	}
	G2 = m.Env.PyDict_SetItem(m, b, o7, o6)
	a = m.M
	o8 = G2
fw:
	o9 = 0
	if o9 <= o8 {
		goto fx
	}
	an = v
	ao = b
	ap = 84
	aq = t
	ar = 0
	as = o9
	goto e
fv:
	G4 = m.Env.PyObject_SetItem(m, b, o7, o6)
	a = m.M
	o8 = G4
	goto fw
fx:
	G9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Ha = m.G16
	pa = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[95])))
	pc = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[96])))
	if G9 != Ha {
		goto fy
	}
	Hb = m.Env.PyDict_SetItem(m, b, pc, pb)
	a = m.M
	pd = Hb
fz:
	ih = 0
	if ih <= pd {
		goto fA
	}
	an = v
	ao = b
	ap = 85
	aq = t
	ar = 0
	as = ih
	goto e
fy:
	Hc = m.Env.PyObject_SetItem(m, b, pc, pb)
	a = m.M
	pd = Hc
	goto fz
fA:
	Hd = m.G1
	He = *(*int32)(unsafe.Add(a, uint32(Hd)+uint32(_consts[44])))
	ce = Fn1384(m, v, He, t, b)
	a = m.M
	if ce == 0 {
		an = v
		ao = b
		ap = gp
		aq = t
		ar = 0
		as = ih
		goto e
	}
	Hf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ce)
	a = m.M
	pe = m.G1
	Hg = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[1])))
	Hh = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[44])))
	Hi = m.Env.PyDict_SetItem(m, Hg, Hh, ce)
	a = m.M
	if !(0 <= Hi) {
		dr = 0
		g = v
		h = b
		i = gp
		j = dr
		k = t
		l = dr
		n = dr
		o = ce
		p = dr
		q = dr
		r = dr
		goto b
	}
	pf = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < pf {
		goto bC
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = pg
	if pg != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
bC:
	ph = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ph {
		goto bD
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = pi
	if pi != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
bD:
	pj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < pj {
		goto bE
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = pk
	if pk != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bE:
	pl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < pl {
		goto bF
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = pm
	if pm != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bF:
	gq = m.G1
	Hj = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[4])))
	pn = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[97])))
	Hk = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[45])))
	Hl = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[98])))
	x = Fn1383(m, 0, Hj, pn, pn, Hk, Hl)
	a = m.M
	if x == 0 {
		d = 1
		e = 88
		goto a
	}
	Hm = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Hn = m.G16
	po = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[99])))
	pq = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[100])))
	if Hm != Hn {
		goto fB
	}
	Ho = m.Env.PyDict_SetItem(m, x, pq, pp)
	a = m.M
	pr = Ho
fC:
	ii = 0
	if ii <= pr {
		goto fD
	}
	fl = 96
	fm = ii
	fn = x
	goto L
fB:
	Hp = m.Env.PyObject_SetItem(m, x, pq, pp)
	a = m.M
	pr = Hp
	goto fC
fD:
	w = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if w == 0 {
		fl = 111
		fm = ii
		fn = x
		goto L
	}
	ps = 0
	Q = 111
	Hq = m.G1
	Hr = *(*int32)(unsafe.Add(a, uint32(Hq)+uint32(_consts[101])))
	Hs = m.G5
	Ht = m.Env.PyDict_SetItem(m, w, Hr, Hs)
	a = m.M
	if Ht < ps {
		aY = w
		aZ = Q
		a0 = x
		a1 = ps
		goto m
	}
	pt = 0
	Hu = m.G1
	Hv = *(*int32)(unsafe.Add(a, uint32(Hu)+uint32(_consts[102])))
	Hw = m.G5
	Hx = m.Env.PyDict_SetItem(m, w, Hv, Hw)
	a = m.M
	if Hx < pt {
		aY = w
		aZ = Q
		a0 = x
		a1 = pt
		goto m
	}
	pu = 0
	Hy = m.G1
	Hz = *(*int32)(unsafe.Add(a, uint32(Hy)+uint32(_consts[103])))
	HA = m.G5
	HB = m.Env.PyDict_SetItem(m, w, Hz, HA)
	a = m.M
	if HB < pu {
		aY = w
		aZ = Q
		a0 = x
		a1 = pu
		goto m
	}
	pv = 0
	HC = m.G1
	HD = *(*int32)(unsafe.Add(a, uint32(HC)+uint32(_consts[104])))
	HE = m.G5
	HF = m.Env.PyDict_SetItem(m, w, HD, HE)
	a = m.M
	if HF < pv {
		aY = w
		aZ = Q
		a0 = x
		a1 = pv
		goto m
	}
	pw = 0
	HG = m.G1
	HH = *(*int32)(unsafe.Add(a, uint32(HG)+uint32(_consts[105])))
	HI = m.G5
	HJ = m.Env.PyDict_SetItem(m, w, HH, HI)
	a = m.M
	if HJ < pw {
		aY = w
		aZ = Q
		a0 = x
		a1 = pw
		goto m
	}
	px = 0
	HK = m.G1
	HL = *(*int32)(unsafe.Add(a, uint32(HK)+uint32(_consts[106])))
	HM = m.G5
	HN = m.Env.PyDict_SetItem(m, w, HL, HM)
	a = m.M
	if HN < px {
		aY = w
		aZ = Q
		a0 = x
		a1 = px
		goto m
	}
	py = 0
	HO = m.G1
	HP = *(*int32)(unsafe.Add(a, uint32(HO)+uint32(_consts[107])))
	HQ = m.G5
	HR = m.Env.PyDict_SetItem(m, w, HP, HQ)
	a = m.M
	if HR < py {
		aY = w
		aZ = Q
		a0 = x
		a1 = py
		goto m
	}
	pz = 0
	HS = m.G1
	HT = *(*int32)(unsafe.Add(a, uint32(HS)+uint32(_consts[108])))
	HU = m.G5
	HV = m.Env.PyDict_SetItem(m, w, HT, HU)
	a = m.M
	if HV < pz {
		aY = w
		aZ = Q
		a0 = x
		a1 = pz
		goto m
	}
	ij = 0
	HW = m.G1
	HX = *(*int32)(unsafe.Add(a, uint32(HW)+uint32(_consts[109])))
	HY = m.G5
	HZ = m.Env.PyDict_SetItem(m, w, HX, HY)
	a = m.M
	if HZ < ij {
		aY = w
		aZ = Q
		a0 = x
		a1 = ij
		goto m
	}
	D = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if D == 0 {
		aY = w
		aZ = Q
		a0 = x
		a1 = ij
		goto m
	}
	pA = 0
	pB = m.G1
	H0 = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[101])))
	H1 = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[110])))
	H2 = m.Env.PyDict_SetItem(m, D, H0, H1)
	a = m.M
	if H2 < pA {
		jR = pA
		goto ao
	}
	pC = 0
	pD = m.G1
	H3 = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[102])))
	H4 = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[110])))
	H5 = m.Env.PyDict_SetItem(m, D, H3, H4)
	a = m.M
	if H5 < pC {
		jR = pC
		goto ao
	}
	pE = 0
	pF = m.G1
	H6 = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[103])))
	H7 = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[111])))
	H8 = m.Env.PyDict_SetItem(m, D, H6, H7)
	a = m.M
	if H8 < pE {
		jR = pE
		goto ao
	}
	pG = 0
	pH = m.G1
	H9 = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[104])))
	Ia = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[112])))
	Ib = m.Env.PyDict_SetItem(m, D, H9, Ia)
	a = m.M
	if Ib < pG {
		bS = w
		bT = D
		bU = Q
		bV = x
		bW = pG
		goto w
	}
	pI = 0
	pJ = m.G1
	Ic = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[105])))
	Id = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[113])))
	Ie = m.Env.PyDict_SetItem(m, D, Ic, Id)
	a = m.M
	if Ie < pI {
		bS = w
		bT = D
		bU = Q
		bV = x
		bW = pI
		goto w
	}
	pK = 0
	pL = m.G1
	If = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[106])))
	Ig = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[40])))
	Ih = m.Env.PyDict_SetItem(m, D, If, Ig)
	a = m.M
	if Ih < pK {
		bS = w
		bT = D
		bU = Q
		bV = x
		bW = pK
		goto w
	}
	pM = 0
	pN = m.G1
	Ii = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[107])))
	Ij = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[42])))
	Ik = m.Env.PyDict_SetItem(m, D, Ii, Ij)
	a = m.M
	if Ik < pM {
		bS = w
		bT = D
		bU = Q
		bV = x
		bW = pM
		goto w
	}
	pO = 0
	pP = m.G1
	Il = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[108])))
	Im = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[112])))
	In = m.Env.PyDict_SetItem(m, D, Il, Im)
	a = m.M
	if In < pO {
		bS = w
		bT = D
		bU = Q
		bV = x
		bW = pO
		goto w
	}
	pQ = 0
	pR = m.G1
	Io = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[109])))
	Ip = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[114])))
	Iq = m.Env.PyDict_SetItem(m, D, Io, Ip)
	a = m.M
	if Iq < pQ {
		bS = w
		bT = D
		bU = Q
		bV = x
		bW = pQ
		goto w
	}
	pS = 0
	pT = m.G1
	Ir = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[115])))
	Is = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[116])))
	It = m.Env.PyDict_SetItem(m, D, Ir, Is)
	a = m.M
	if It < pS {
		bS = w
		bT = D
		bU = Q
		bV = x
		bW = pS
		goto w
	}
	dU = m.G1
	Iu = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[117])))
	pU = 0
	Iv = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[45])))
	Iw = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[1])))
	Ix = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[118])))
	a9 = Fn1385(m, dU+787552, Iu, pU, Iv, Iw, Ix)
	a = m.M
	if a9 == pU {
		aj = w
		ak = D
		al = Q
		am = x
		goto d
	}
	Iy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+68)) = w
	pV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < pV {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = pV + 1
fE:
	*(*int32)(unsafe.Add(a, uint32(a9)+76)) = D
	pW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < pW {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = pW + 1
fF:
	pX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < pX {
		goto bG
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = pY
	if pY != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bG:
	pZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < pZ {
		goto bH
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = p0
	if p0 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bH:
	Iz = *(*int32)(unsafe.Add(a, uint32(x)+4))
	IA = m.G16
	IB = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(IB)+uint32(_consts[119])))
	if Iz != IA {
		goto fG
	}
	IC = m.Env.PyDict_SetItem(m, x, p1, a9)
	a = m.M
	p2 = IC
fH:
	p3 = 0
	if p3 <= p2 {
		goto fI
	}
	BY = 111
	BZ = a9
	B0 = p3
	goto bA
fG:
	ID = m.Env.PyObject_SetItem(m, x, p1, a9)
	a = m.M
	p2 = ID
	goto fH
fI:
	p4 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < p4 {
		goto bI
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = p5
	if p5 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bI:
	p6 = m.G1
	IE = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[4])))
	IF = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[97])))
	IG = m.G8
	cf = Fn1384(m, IG, IF, IE, x)
	a = m.M
	if cf == 0 {
		fl = 88
		fm = 0
		fn = x
		goto L
	}
	IH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cf)
	a = m.M
	p7 = 0
	p8 = m.G1
	II = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[1])))
	IJ = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[97])))
	IK = m.Env.PyDict_SetItem(m, II, IJ, cf)
	a = m.M
	if !(p7 <= IK) {
		BY = 88
		BZ = cf
		B0 = p7
		goto bA
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < p9 {
		goto bJ
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = qa
	if qa != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
bJ:
	qb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < qb {
		goto bK
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = qc
	if qc != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bK:
	IL = m.G1
	IM = *(*int32)(unsafe.Add(a, uint32(IL)+uint32(_consts[34])))
	ds = Fn1379(m, IM)
	a = m.M
	if ds == 0 {
		d = 1
		e = 143
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ds
	ab = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if ab == 0 {
		fl = 143
		fm = 0
		fn = ds
		goto L
	}
	qd = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < qd {
		goto bL
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = qe
	if qe != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
bL:
	qf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < qf {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = qf + 1
fJ:
	E = Fn1381(m, ab)
	a = m.M
	if E == 0 {
		dt = 0
		cK = 143
		cL = dt
		cM = ab
		cN = dt
		cO = dt
		cP = ab
		cQ = dt
		cR = dt
		cS = dt
		goto I
	}
	qg = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < qg {
		goto bM
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = qh
	if qh != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bM:
	qi = 143
	F = Fn1382(m, E)
	a = m.M
	if F == 0 {
		g8 = E
		g9 = qi
		ha = 0
		hb = ab
		goto W
	}
	ik = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[120])))
	IN = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[45])))
	IO = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[121])))
	u = Fn1383(m, F, E, qj, qj, IN, IO)
	a = m.M
	if u == 0 {
		g8 = E
		g9 = qi
		ha = F
		hb = ab
		goto W
	}
	if E == ab {
		goto fK
	}
	qk = 0
	IP = m.G1
	IQ = m.Env.PyDict_SetItemString(m, u, IP+96764, ab)
	a = m.M
	if IQ < qk {
		BI = ab
		BJ = qk
		goto bN
	}
fK:
	ql = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ql {
		goto bO
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = qm
	if qm != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bO:
	il = 0
	J = m.Env.PyList_New(m, il)
	a = m.M
	if J != 0 {
		goto fL
	}
	bS = u
	bT = E
	bU = 143
	bV = F
	bW = il
	goto w
bP:
	BN = 0
	BO = u
	BP = E
	BQ = BK
	BR = F
	BS = BN
	BT = BN
	BU = BL
	BV = BM
	goto en
bN:
	BK = 143
	BL = BI
	BM = BJ
	goto bP
fL:
	im = 146
	aN = m.Env.PyDict_New(m)
	a = m.M
	if aN == 0 {
		jP = im
		jQ = il
		goto ap
	}
	qn = 0
	qo = m.G1
	IR = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[122])))
	IS = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[123])))
	IT = m.Env.PyDict_SetItem(m, aN, IR, IS)
	a = m.M
	if IT < qn {
		dL = qn
		goto C
	}
	qp = 0
	qq = m.G1
	IU = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[124])))
	IV = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[112])))
	IW = m.Env.PyDict_SetItem(m, aN, IU, IV)
	a = m.M
	if IW < qp {
		dL = qp
		goto C
	}
	qr = 0
	qs = m.G1
	IX = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[125])))
	IY = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[112])))
	IZ = m.Env.PyDict_SetItem(m, aN, IX, IY)
	a = m.M
	if IZ < qr {
		dL = qr
		goto C
	}
	qt = 0
	qu = m.G1
	I0 = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[107])))
	I1 = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[42])))
	I2 = m.Env.PyDict_SetItem(m, aN, I0, I1)
	a = m.M
	if I2 < qt {
		dL = qt
		goto C
	}
	qv = 0
	qw = m.G1
	I3 = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[115])))
	I4 = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[116])))
	I5 = m.Env.PyDict_SetItem(m, aN, I3, I4)
	a = m.M
	if I5 < qv {
		dL = qv
		goto C
	}
	in = 0
	dV = m.G1
	I6 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[126])))
	I7 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[45])))
	I8 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[1])))
	I9 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[127])))
	aT = Fn1385(m, dV+787568, I6, in, I7, I8, I9)
	a = m.M
	if aT == in {
		dL = in
		goto C
	}
	Ja = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	Jb = m.Env.PyList_Append(m, J, aT)
	a = m.M
	Jc = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(Jc)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(aT)+64)) = io
	qx = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < qx {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(io))) = qx + 1
fM:
	*(*int32)(unsafe.Add(a, uint32(aT)+76)) = aN
	dW = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dW {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dW + 1
	if dW == 1073741823 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dW
	if dW != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aq:
	Jd = *(*int32)(unsafe.Add(a, uint32(u)+4))
	Je = m.G16
	Jf = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[119])))
	if Jd != Je {
		goto fN
	}
	Jg = m.Env.PyDict_SetItem(m, u, qy, aT)
	a = m.M
	qz = Jg
fO:
	if qz < 0 {
		e2 = im
		e3 = aT
		goto N
	}
	qA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < qA {
		goto bQ
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = qB
	if qB != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bQ:
	qC = 0
	dX = 159
	Ji = m.G1
	Jj = *(*int32)(unsafe.Add(a, uint32(Ji)+uint32(_consts[22])))
	cg = Fn1379(m, Jj)
	a = m.M
	if cg != 0 {
		goto fP
	}
	dY = 0
	g = u
	h = E
	i = dX
	j = dY
	k = F
	l = dY
	n = dY
	o = J
	p = dY
	q = dY
	r = qC
	goto b
bR:
	BH = 0
	e4 = u
	e5 = E
	e6 = BE
	e7 = F
	e8 = BF
	e9 = BH
	fa = J
	fb = BH
	fc = BG
	goto V
ap:
	BE = jP
	BF = 0
	BG = jQ
	goto bR
bS:
	jO = 0
	g = u
	h = E
	i = BA
	j = BB
	k = F
	l = BC
	n = jO
	o = J
	p = jO
	q = BD
	r = jO
	goto b
C:
	BA = im
	BB = aN
	BC = 0
	BD = dL
	goto bS
fN:
	Jh = m.Env.PyObject_SetItem(m, u, qy, aT)
	a = m.M
	qz = Jh
	goto fO
ar:
	jN = 0
	g = jF
	h = jG
	i = jH
	j = jN
	k = jI
	l = jJ
	n = jN
	o = jK
	p = jL
	q = jN
	r = jM
	goto b
N:
	Bz = 0
	jF = u
	jG = E
	jH = e2
	jI = F
	jJ = Bz
	jK = J
	jL = Bz
	jM = e3
	goto ar
fP:
	ac = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if ac == 0 {
		gr = 0
		g = u
		h = E
		i = dX
		j = gr
		k = F
		l = gr
		n = gr
		o = J
		p = gr
		q = cg
		r = qC
		goto b
	}
	qD = 0
	Jk = m.G1
	Jl = *(*int32)(unsafe.Add(a, uint32(Jk)+uint32(_consts[101])))
	Jm = m.G5
	Jn = m.Env.PyDict_SetItem(m, ac, Jl, Jm)
	a = m.M
	if Jn < qD {
		bn = qD
		goto o
	}
	qE = 0
	Jo = m.G1
	Jp = *(*int32)(unsafe.Add(a, uint32(Jo)+uint32(_consts[102])))
	Jq = m.G5
	Jr = m.Env.PyDict_SetItem(m, ac, Jp, Jq)
	a = m.M
	if Jr < qE {
		bn = qE
		goto o
	}
	qF = 0
	Js = m.G1
	Jt = *(*int32)(unsafe.Add(a, uint32(Js)+uint32(_consts[103])))
	Ju = m.G5
	Jv = m.Env.PyDict_SetItem(m, ac, Jt, Ju)
	a = m.M
	if Jv < qF {
		bn = qF
		goto o
	}
	qG = 0
	Jw = m.G1
	Jx = *(*int32)(unsafe.Add(a, uint32(Jw)+uint32(_consts[105])))
	Jy = m.G5
	Jz = m.Env.PyDict_SetItem(m, ac, Jx, Jy)
	a = m.M
	if Jz < qG {
		bn = qG
		goto o
	}
	qH = 0
	JA = m.G1
	JB = *(*int32)(unsafe.Add(a, uint32(JA)+uint32(_consts[104])))
	JC = m.G5
	JD = m.Env.PyDict_SetItem(m, ac, JB, JC)
	a = m.M
	if JD < qH {
		bn = qH
		goto o
	}
	qI = 0
	JE = m.G1
	JF = *(*int32)(unsafe.Add(a, uint32(JE)+uint32(_consts[106])))
	JG = m.G5
	JH = m.Env.PyDict_SetItem(m, ac, JF, JG)
	a = m.M
	if JH < qI {
		bn = qI
		goto o
	}
	qJ = 0
	JI = m.G1
	JJ = *(*int32)(unsafe.Add(a, uint32(JI)+uint32(_consts[107])))
	JK = m.G5
	JL = m.Env.PyDict_SetItem(m, ac, JJ, JK)
	a = m.M
	if JL < qJ {
		bn = qJ
		goto o
	}
	qK = 0
	JM = m.G1
	JN = *(*int32)(unsafe.Add(a, uint32(JM)+uint32(_consts[108])))
	JO = m.G5
	JP = m.Env.PyDict_SetItem(m, ac, JN, JO)
	a = m.M
	if JP < qK {
		bn = qK
		goto o
	}
	ip = 0
	JQ = m.G1
	JR = *(*int32)(unsafe.Add(a, uint32(JQ)+uint32(_consts[109])))
	JS = m.G5
	JT = m.Env.PyDict_SetItem(m, ac, JR, JS)
	a = m.M
	if JT < ip {
		bn = ip
		goto o
	}
	R = m.Env.X_PyDict_NewPresized(m, int32(11))
	a = m.M
	if R == 0 {
		bn = ip
		goto o
	}
	qL = 0
	qM = m.G1
	JU = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[101])))
	JV = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[110])))
	JW = m.Env.PyDict_SetItem(m, R, JU, JV)
	a = m.M
	if JW < qL {
		aS = qL
		goto i
	}
	qN = 0
	qO = m.G1
	JX = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[102])))
	JY = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[110])))
	JZ = m.Env.PyDict_SetItem(m, R, JX, JY)
	a = m.M
	if JZ < qN {
		aS = qN
		goto i
	}
	qP = 0
	qQ = m.G1
	J0 = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[103])))
	J1 = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[111])))
	J2 = m.Env.PyDict_SetItem(m, R, J0, J1)
	a = m.M
	if J2 < qP {
		aS = qP
		goto i
	}
	qR = 0
	qS = m.G1
	J3 = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[105])))
	J4 = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[113])))
	J5 = m.Env.PyDict_SetItem(m, R, J3, J4)
	a = m.M
	if J5 < qR {
		aS = qR
		goto i
	}
	qT = 0
	qU = m.G1
	J6 = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[104])))
	J7 = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[112])))
	J8 = m.Env.PyDict_SetItem(m, R, J6, J7)
	a = m.M
	if J8 < qT {
		aS = qT
		goto i
	}
	qV = 0
	qW = m.G1
	J9 = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[106])))
	Ka = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[129])))
	Kb = m.Env.PyDict_SetItem(m, R, J9, Ka)
	a = m.M
	if Kb < qV {
		aS = qV
		goto i
	}
	qX = 0
	qY = m.G1
	Kc = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[107])))
	Kd = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[42])))
	Ke = m.Env.PyDict_SetItem(m, R, Kc, Kd)
	a = m.M
	if Ke < qX {
		aS = qX
		goto i
	}
	qZ = 0
	q0 = m.G1
	Kf = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[108])))
	Kg = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[112])))
	Kh = m.Env.PyDict_SetItem(m, R, Kf, Kg)
	a = m.M
	if Kh < qZ {
		aS = qZ
		goto i
	}
	q1 = 0
	q2 = m.G1
	Ki = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[109])))
	Kj = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[114])))
	Kk = m.Env.PyDict_SetItem(m, R, Ki, Kj)
	a = m.M
	if Kk < q1 {
		aS = q1
		goto i
	}
	q3 = 0
	q4 = m.G1
	Kl = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[130])))
	Km = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[24])))
	Kn = m.Env.PyDict_SetItem(m, R, Kl, Km)
	a = m.M
	if Kn < q3 {
		aS = q3
		goto i
	}
	q5 = 0
	q6 = m.G1
	Ko = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[115])))
	Kp = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[116])))
	Kq = m.Env.PyDict_SetItem(m, R, Ko, Kp)
	a = m.M
	if Kq < q5 {
		aS = q5
		goto i
	}
	iq = 0
	dZ = m.G1
	Kr = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[131])))
	Ks = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[45])))
	Kt = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[1])))
	Ku = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[132])))
	bB = Fn1385(m, dZ+787584, Kr, iq, Ks, Kt, Ku)
	a = m.M
	if bB == iq {
		aS = iq
		goto i
	}
	Kv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+68)) = ac
	q7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < q7 {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = q7 + 1
fQ:
	*(*int32)(unsafe.Add(a, uint32(bB)+76)) = R
	q8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < q8 {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = q8 + 1
fR:
	q9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < q9 {
		goto bT
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ra
	if ra != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bT:
	rb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < rb {
		goto bU
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = rc
	if rc != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bU:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bB
	ch = Fn1380(m, cg, c+52, -2147483647)
	a = m.M
	rd = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < rd {
		goto bV
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = re
	if re != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bV:
	rf = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < rf {
		goto bW
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = rg
	if rg != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
bW:
	if ch == 0 {
		g7 = dX
		goto X
	}
	Kw = *(*int32)(unsafe.Add(a, uint32(u)+4))
	Kx = m.G16
	Ky = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(Ky)+uint32(_consts[133])))
	if Kw != Kx {
		goto fS
	}
	Kz = m.Env.PyDict_SetItem(m, u, rh, ch)
	a = m.M
	ri = Kz
fT:
	if ri < 0 {
		e2 = dX
		e3 = ch
		goto N
	}
	rj = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < rj {
		goto bX
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = rk
	if rk != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
bX:
	ir = 0
	d0 = 175
	KB = m.G1
	KC = *(*int32)(unsafe.Add(a, uint32(KB)+uint32(_consts[22])))
	ci = Fn1379(m, KC)
	a = m.M
	if ci == ir {
		jP = d0
		jQ = ir
		goto ap
	}
	ba = m.Env.PyDict_New(m)
	a = m.M
	if ba != 0 {
		goto fU
	}
	BE = d0
	BF = ci
	BG = ir
	goto bR
bY:
	g = u
	h = E
	i = dX
	j = 0
	k = F
	l = Bw
	n = ac
	o = J
	p = Bx
	q = cg
	r = By
	goto b
o:
	Bv = 0
	Bw = Bv
	Bx = Bv
	By = bn
	goto bY
i:
	Bw = 0
	Bx = R
	By = aS
	goto bY
X:
	BK = g7
	BL = J
	BM = 0
	goto bP
fS:
	KA = m.Env.PyObject_SetItem(m, u, rh, ch)
	a = m.M
	ri = KA
	goto fT
fU:
	rl = 0
	rm = m.G1
	KD = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[134])))
	KE = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[97])))
	KF = m.Env.PyDict_SetItem(m, ba, KD, KE)
	a = m.M
	if KF < rl {
		g6 = rl
		goto Y
	}
	rn = 0
	ro = m.G1
	KG = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[130])))
	KH = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[24])))
	KI = m.Env.PyDict_SetItem(m, ba, KG, KH)
	a = m.M
	if KI < rn {
		g6 = rn
		goto Y
	}
	rp = 0
	rq = m.G1
	KJ = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[115])))
	KK = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[116])))
	KL = m.Env.PyDict_SetItem(m, ba, KJ, KK)
	a = m.M
	if KL < rp {
		g6 = rp
		goto Y
	}
	is = 0
	d1 = m.G1
	KM = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[131])))
	KN = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[45])))
	KO = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[1])))
	KP = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[135])))
	cj = Fn1385(m, d1+787600, KM, is, KN, KO, KP)
	a = m.M
	if cj == is {
		g6 = is
		goto Y
	}
	KQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj)+76)) = ba
	d2 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < d2 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = d2 + 1
	if d2 == 1073741823 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = d2
	if d2 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cj
	ck = Fn1380(m, ci, c+52, -2147483647)
	a = m.M
	rr = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < rr {
		goto bZ
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = rs
	if rs != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
bZ:
	rt = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < rt {
		goto b0
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = ru
	if ru != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
b0:
	if ck == 0 {
		g7 = d0
		goto X
	}
	KR = *(*int32)(unsafe.Add(a, uint32(u)+4))
	KS = m.G16
	KT = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(KT)+uint32(_consts[133])))
	if KR != KS {
		goto fV
	}
	KU = m.Env.PyDict_SetItem(m, u, rv, ck)
	a = m.M
	rw = KU
fW:
	if rw < 0 {
		e2 = d0
		e3 = ck
		goto N
	}
	rx = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < rx {
		goto b1
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = ry
	if ry != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
b1:
	it = 0
	cl = 182
	KW = m.G1
	KX = *(*int32)(unsafe.Add(a, uint32(KW)+uint32(_consts[11])))
	bo = Fn1379(m, KX)
	a = m.M
	if bo == it {
		jP = cl
		jQ = it
		goto ap
	}
	S = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if S != 0 {
		goto fX
	}
	rz = 0
	e4 = u
	e5 = E
	e6 = cl
	e7 = F
	e8 = rz
	e9 = rz
	fa = J
	fb = bo
	fc = it
	goto V
Y:
	BA = d0
	BB = ba
	BC = ci
	BD = g6
	goto bS
fV:
	KV = m.Env.PyObject_SetItem(m, u, rv, ck)
	a = m.M
	rw = KV
	goto fW
fX:
	rA = 0
	KY = m.G1
	KZ = *(*int32)(unsafe.Add(a, uint32(KY)+uint32(_consts[101])))
	K0 = m.G5
	K1 = m.Env.PyDict_SetItem(m, S, KZ, K0)
	a = m.M
	if K1 < rA {
		bt = rA
		goto v
	}
	rB = 0
	K2 = m.G1
	K3 = *(*int32)(unsafe.Add(a, uint32(K2)+uint32(_consts[102])))
	K4 = m.G5
	K5 = m.Env.PyDict_SetItem(m, S, K3, K4)
	a = m.M
	if K5 < rB {
		bt = rB
		goto v
	}
	rC = 0
	K6 = m.G1
	K7 = *(*int32)(unsafe.Add(a, uint32(K6)+uint32(_consts[103])))
	K8 = m.G5
	K9 = m.Env.PyDict_SetItem(m, S, K7, K8)
	a = m.M
	if K9 < rC {
		bt = rC
		goto v
	}
	rD = 0
	La = m.G1
	Lb = *(*int32)(unsafe.Add(a, uint32(La)+uint32(_consts[105])))
	Lc = m.G5
	Ld = m.Env.PyDict_SetItem(m, S, Lb, Lc)
	a = m.M
	if Ld < rD {
		bt = rD
		goto v
	}
	rE = 0
	Le = m.G1
	Lf = *(*int32)(unsafe.Add(a, uint32(Le)+uint32(_consts[104])))
	Lg = m.G5
	Lh = m.Env.PyDict_SetItem(m, S, Lf, Lg)
	a = m.M
	if Lh < rE {
		bt = rE
		goto v
	}
	rF = 0
	Li = m.G1
	Lj = *(*int32)(unsafe.Add(a, uint32(Li)+uint32(_consts[106])))
	Lk = m.G5
	Ll = m.Env.PyDict_SetItem(m, S, Lj, Lk)
	a = m.M
	if Ll < rF {
		bt = rF
		goto v
	}
	rG = 0
	Lm = m.G1
	Ln = *(*int32)(unsafe.Add(a, uint32(Lm)+uint32(_consts[107])))
	Lo = m.G5
	Lp = m.Env.PyDict_SetItem(m, S, Ln, Lo)
	a = m.M
	if Lp < rG {
		bt = rG
		goto v
	}
	rH = 0
	Lq = m.G1
	Lr = *(*int32)(unsafe.Add(a, uint32(Lq)+uint32(_consts[108])))
	Ls = m.G5
	Lt = m.Env.PyDict_SetItem(m, S, Lr, Ls)
	a = m.M
	if Lt < rH {
		bt = rH
		goto v
	}
	iu = 0
	Lu = m.G1
	Lv = *(*int32)(unsafe.Add(a, uint32(Lu)+uint32(_consts[109])))
	Lw = m.G5
	Lx = m.Env.PyDict_SetItem(m, S, Lv, Lw)
	a = m.M
	if Lx < iu {
		bt = iu
		goto v
	}
	L = m.Env.X_PyDict_NewPresized(m, int32(12))
	a = m.M
	if L != 0 {
		goto fY
	}
	iv = 0
	g = u
	h = E
	i = cl
	j = iv
	k = F
	l = iv
	n = iv
	o = J
	p = bo
	q = S
	r = iu
	goto b
v:
	jE = 0
	g = u
	h = E
	i = cl
	j = jE
	k = F
	l = jE
	n = jE
	o = J
	p = bo
	q = S
	r = bt
	goto b
fY:
	rI = 0
	rJ = m.G1
	Ly = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[134])))
	Lz = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[136])))
	LA = m.Env.PyDict_SetItem(m, L, Ly, Lz)
	a = m.M
	if LA < rI {
		aM = rI
		goto g
	}
	rK = 0
	rL = m.G1
	LB = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[101])))
	LC = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[110])))
	LD = m.Env.PyDict_SetItem(m, L, LB, LC)
	a = m.M
	if LD < rK {
		aM = rK
		goto g
	}
	rM = 0
	rN = m.G1
	LE = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[102])))
	LF = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[110])))
	LG = m.Env.PyDict_SetItem(m, L, LE, LF)
	a = m.M
	if LG < rM {
		aM = rM
		goto g
	}
	rO = 0
	rP = m.G1
	LH = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[103])))
	LI = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[111])))
	LJ = m.Env.PyDict_SetItem(m, L, LH, LI)
	a = m.M
	if LJ < rO {
		aM = rO
		goto g
	}
	rQ = 0
	rR = m.G1
	LK = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[105])))
	LL = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[113])))
	LM = m.Env.PyDict_SetItem(m, L, LK, LL)
	a = m.M
	if LM < rQ {
		aM = rQ
		goto g
	}
	rS = 0
	rT = m.G1
	LN = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[104])))
	LO = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[112])))
	LP = m.Env.PyDict_SetItem(m, L, LN, LO)
	a = m.M
	if LP < rS {
		aM = rS
		goto g
	}
	rU = 0
	rV = m.G1
	LQ = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[106])))
	LR = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[129])))
	LS = m.Env.PyDict_SetItem(m, L, LQ, LR)
	a = m.M
	if LS < rU {
		aM = rU
		goto g
	}
	rW = 0
	rX = m.G1
	LT = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[107])))
	LU = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[42])))
	LV = m.Env.PyDict_SetItem(m, L, LT, LU)
	a = m.M
	if LV < rW {
		aM = rW
		goto g
	}
	rY = 0
	rZ = m.G1
	LW = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[108])))
	LX = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[112])))
	LY = m.Env.PyDict_SetItem(m, L, LW, LX)
	a = m.M
	if LY < rY {
		aM = rY
		goto g
	}
	r0 = 0
	r1 = m.G1
	LZ = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[109])))
	L0 = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[114])))
	L3 = m.Env.PyDict_SetItem(m, L, LZ, L0)
	a = m.M
	if L3 < r0 {
		aM = r0
		goto g
	}
	r2 = 0
	r3 = m.G1
	L5 = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[130])))
	L7 = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[24])))
	Ma = m.Env.PyDict_SetItem(m, L, L5, L7)
	a = m.M
	if Ma < r2 {
		aM = r2
		goto g
	}
	r4 = 0
	r5 = m.G1
	Mb = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[115])))
	Mc = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[116])))
	Md = m.Env.PyDict_SetItem(m, L, Mb, Mc)
	a = m.M
	if Md < r4 {
		aM = r4
		goto g
	}
	iw = 0
	d3 = m.G1
	Me = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[131])))
	Mf = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[45])))
	Mg = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[1])))
	Mh = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[137])))
	bp = Fn1385(m, d3+787616, Me, iw, Mf, Mg, Mh)
	a = m.M
	if bp == iw {
		aM = iw
		goto g
	}
	Mi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bp)
	a = m.M
	Mj = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(Mj)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(bp)+64)) = ix
	r6 = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < r6 {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(ix))) = r6 + 1
fZ:
	*(*int32)(unsafe.Add(a, uint32(bp)+68)) = S
	r7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < r7 {
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = r7 + 1
f0:
	*(*int32)(unsafe.Add(a, uint32(bp)+76)) = L
	r8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < r8 {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = r8 + 1
f1:
	r9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < r9 {
		goto b2
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = sa
	if sa != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
b2:
	sb = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < sb {
		goto b3
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = sc
	if sc != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bp
	cm = Fn1380(m, bo, c+52, -2147483647)
	a = m.M
	sd = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < sd {
		goto b4
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = se
	if se != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
b4:
	sf = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < sf {
		goto b5
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = sg
	if sg != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
b5:
	if cm == 0 {
		g7 = cl
		goto X
	}
	Mk = *(*int32)(unsafe.Add(a, uint32(u)+4))
	Ml = m.G16
	Mm = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(Mm)+uint32(_consts[133])))
	if Mk != Ml {
		goto f2
	}
	Mn = m.Env.PyDict_SetItem(m, u, sh, cm)
	a = m.M
	si = Mn
f3:
	if si < 0 {
		e2 = cl
		e3 = cm
		goto N
	}
	sj = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < sj {
		goto b6
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = sk
	if sk != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
b6:
	sl = 0
	d4 = 200
	Mp = m.G1
	Mq = *(*int32)(unsafe.Add(a, uint32(Mp)+uint32(_consts[11])))
	cn = Fn1379(m, Mq)
	a = m.M
	if cn != 0 {
		goto f4
	}
	iy = 0
	e4 = u
	e5 = E
	e6 = d4
	e7 = F
	e8 = iy
	e9 = iy
	fa = J
	fb = iy
	fc = sl
	goto V
g:
	Bu = 0
	g = u
	h = E
	i = cl
	j = L
	k = F
	l = Bu
	n = Bu
	o = J
	p = bo
	q = S
	r = aM
	goto b
f2:
	Mo = m.Env.PyObject_SetItem(m, u, sh, cm)
	a = m.M
	si = Mo
	goto f3
f4:
	aO = m.Env.PyDict_New(m)
	a = m.M
	if aO != 0 {
		goto f5
	}
	Bs = 0
	Bt = sl
f6:
	e4 = u
	e5 = E
	e6 = d4
	e7 = F
	e8 = Bs
	e9 = cn
	fa = J
	fb = 0
	fc = Bt
	goto V
f5:
	sm = 0
	Mr = m.G1
	Ms = *(*int32)(unsafe.Add(a, uint32(Mr)+uint32(_consts[103])))
	Mt = m.G5
	Mu = m.Env.PyDict_SetItem(m, aO, Ms, Mt)
	a = m.M
	if Mu < sm {
		g5 = sm
		goto Z
	}
	sn = 0
	Mv = m.G1
	Mw = *(*int32)(unsafe.Add(a, uint32(Mv)+uint32(_consts[105])))
	Mx = m.G5
	My = m.Env.PyDict_SetItem(m, aO, Mw, Mx)
	a = m.M
	if My < sn {
		g5 = sn
		goto Z
	}
	iz = 0
	Mz = m.G1
	MA = *(*int32)(unsafe.Add(a, uint32(Mz)+uint32(_consts[108])))
	MB = m.G5
	MC = m.Env.PyDict_SetItem(m, aO, MA, MB)
	a = m.M
	if MC < iz {
		g5 = iz
		goto Z
	}
	aD = m.Env.PyDict_New(m)
	a = m.M
	if aD == 0 {
		g5 = iz
		goto Z
	}
	so = 0
	sp = m.G1
	MD = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[103])))
	ME = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[111])))
	MF = m.Env.PyDict_SetItem(m, aD, MD, ME)
	a = m.M
	if MF < so {
		dK = so
		goto D
	}
	sq = 0
	sr = m.G1
	MG = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[105])))
	MH = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[113])))
	MI = m.Env.PyDict_SetItem(m, aD, MG, MH)
	a = m.M
	if MI < sq {
		dK = sq
		goto D
	}
	ss = 0
	st = m.G1
	MJ = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[108])))
	MK = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[112])))
	ML = m.Env.PyDict_SetItem(m, aD, MJ, MK)
	a = m.M
	if ML < ss {
		dK = ss
		goto D
	}
	su = 0
	sv = m.G1
	MM = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[130])))
	MN = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[24])))
	MO = m.Env.PyDict_SetItem(m, aD, MM, MN)
	a = m.M
	if MO < su {
		dK = su
		goto D
	}
	sw = 0
	sx = m.G1
	MP = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[115])))
	MQ = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[139])))
	MR = m.Env.PyDict_SetItem(m, aD, MP, MQ)
	a = m.M
	if MR < sw {
		dK = sw
		goto D
	}
	iA = 0
	d5 = m.G1
	MS = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[140])))
	MT = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[45])))
	MU = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[1])))
	MV = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[141])))
	bC = Fn1385(m, d5+787632, MS, iA, MT, MU, MV)
	a = m.M
	if bC == iA {
		dK = iA
		goto D
	}
	MW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC)+68)) = aO
	sy = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < sy {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = sy + 1
f7:
	*(*int32)(unsafe.Add(a, uint32(bC)+76)) = aD
	sz = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < sz {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = sz + 1
f8:
	sA = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < sA {
		goto b7
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = sB
	if sB != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
b7:
	sC = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < sC {
		goto b8
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = sD
	if sD != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
b8:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bC
	co = Fn1380(m, cn, c+52, -2147483647)
	a = m.M
	sE = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < sE {
		goto b9
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = sF
	if sF != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
b9:
	sG = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < sG {
		goto ca
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = sH
	if sH != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
ca:
	if co == 0 {
		g7 = d4
		goto X
	}
	MX = *(*int32)(unsafe.Add(a, uint32(u)+4))
	MY = m.G16
	MZ = m.G1
	sI = *(*int32)(unsafe.Add(a, uint32(MZ)+uint32(_consts[142])))
	if MX != MY {
		goto f9
	}
	M0 = m.Env.PyDict_SetItem(m, u, sI, co)
	a = m.M
	sJ = M0
ga:
	if sJ < 0 {
		e2 = d4
		e3 = co
		goto N
	}
	sK = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < sK {
		goto cb
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = sL
	if sL != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
cb:
	M2 = m.G1
	M3 = *(*int32)(unsafe.Add(a, uint32(M2)+uint32(_consts[120])))
	bD = Fn1384(m, F, M3, E, u)
	a = m.M
	if bD != 0 {
		goto gb
	}
	BI = J
	BJ = 0
	goto bN
Z:
	Bs = aO
	Bt = g5
	goto f6
D:
	Br = 0
	g = u
	h = E
	i = d4
	j = aD
	k = F
	l = aO
	n = cn
	o = J
	p = Br
	q = dK
	r = Br
	goto b
f9:
	M1 = m.Env.PyObject_SetItem(m, u, sI, co)
	a = m.M
	sJ = M1
	goto ga
gb:
	M4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	Fn1386(m, J, bD)
	a = m.M
	sM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < sM {
		goto cc
	}
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = sN
	if sN != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
cc:
	sO = m.G1
	M5 = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[1])))
	M6 = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[120])))
	M7 = m.Env.PyDict_SetItem(m, M5, M6, bD)
	a = m.M
	if 0 <= M7 {
		goto gc
	}
	eX = u
	eY = E
	eZ = 143
	e0 = F
	e1 = bD
aa:
	Bg = 0
	gW = eX
	gX = eY
	gY = eZ
	gZ = e0
	g0 = Bg
	g1 = Bg
	g2 = e1
at:
	Bh = 0
	fp = gW
	fq = gX
	fr = gY
	fs = gZ
	ft = g0
	fu = Bh
	fv = g1
	fw = Bh
	fx = g2
	goto K
cd:
	hh = y
	hi = A
	hj = gu
	hk = 0
	hl = Bo
	hm = Bp
	hn = Bq
	ho = 0
	hp = s
	goto U
ce:
	hh = y
	hi = A
	hj = gu
	hk = Bl
	hl = Bm
	hm = cp
	hn = Bn
	ho = ae
	hp = s
	goto U
p:
	Bk = 0
	Bl = bm
	Bm = Bk
	Bn = Bk
	goto ce
j:
	Bl = aR
	Bm = 0
	Bn = T
	goto ce
cf:
	g4 = 0
	hh = y
	hi = A
	hj = Bi
	hk = g4
	hl = g4
	hm = g4
	hn = Bj
	ho = g4
	hp = s
	goto U
ab:
	Bi = g3
	Bj = 0
	goto cf
gc:
	sP = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < sP {
		goto cg
	}
	sQ = sP + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = sQ
	if sQ != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
cg:
	sR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < sR {
		goto ch
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = sS
	if sS != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ch:
	sT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < sT {
		goto ci
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = sU
	if sU != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ci:
	sV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < sV {
		goto cj
	}
	sW = sV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = sW
	if sW != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
cj:
	M8 = m.G1
	M9 = *(*int32)(unsafe.Add(a, uint32(M8)+uint32(_consts[120])))
	du = Fn1379(m, M9)
	a = m.M
	if du == 0 {
		d = 1
		e = 219
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = du
	sX = 219
	ad = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if ad == 0 {
		sY = 0
		g8 = du
		g9 = sX
		ha = sY
		hb = sY
		goto W
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < sZ {
		goto ck
	}
	s0 = sZ + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = s0
	if s0 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
ck:
	s1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < s1 {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = s1 + 1
gd:
	y = Fn1381(m, ad)
	a = m.M
	if y == 0 {
		g8 = ad
		g9 = sX
		ha = ad
		hb = 0
		goto W
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < s2 {
		goto cl
	}
	s3 = s2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = s3
	if s3 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cl:
	s4 = 0
	A = Fn1382(m, y)
	a = m.M
	if A == 0 {
		gs = 0
		fd = y
		fe = 219
		ff = ad
		fg = gs
		fh = gs
		fi = gs
		fj = s4
		fk = gs
		goto M
	}
	iB = m.G1
	s5 = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[143])))
	Na = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[45])))
	Nb = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[144])))
	s = Fn1383(m, A, y, s5, s5, Na, Nb)
	a = m.M
	if s == 0 {
		gt = 0
		fp = y
		fq = A
		fr = 219
		fs = ad
		ft = gt
		fu = gt
		fv = gt
		fw = s4
		fx = gt
		goto K
	}
	if y == ad {
		goto ge
	}
	s6 = 0
	Nc = m.G1
	Nd = m.Env.PyDict_SetItemString(m, s, Nc+96764, ad)
	a = m.M
	if !(s6 <= Nd) {
		iC = 0
		fp = y
		fq = A
		fr = 219
		fs = ad
		ft = iC
		fu = iC
		fv = iC
		fw = s6
		fx = s
		goto K
	}
ge:
	s7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < s7 {
		goto cm
	}
	s8 = s7 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = s8
	if s8 != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cm:
	gu = 225
	Ne = m.G1
	Nf = *(*int32)(unsafe.Add(a, uint32(Ne)+uint32(_consts[22])))
	cp = Fn1379(m, Nf)
	a = m.M
	if cp == 0 {
		iD = 0
		Bo = iD
		Bp = iD
		Bq = iD
		goto cd
	}
	ae = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if ae == 0 {
		s9 = 0
		Bo = s9
		Bp = cp
		Bq = s9
		goto cd
	}
	ta = 0
	Ng = m.G1
	Nh = *(*int32)(unsafe.Add(a, uint32(Ng)+uint32(_consts[101])))
	Ni = m.G5
	Nj = m.Env.PyDict_SetItem(m, ae, Nh, Ni)
	a = m.M
	if Nj < ta {
		bm = ta
		goto p
	}
	tb = 0
	Nk = m.G1
	Nl = *(*int32)(unsafe.Add(a, uint32(Nk)+uint32(_consts[102])))
	Nm = m.G5
	Nn = m.Env.PyDict_SetItem(m, ae, Nl, Nm)
	a = m.M
	if Nn < tb {
		bm = tb
		goto p
	}
	tc = 0
	No = m.G1
	Np = *(*int32)(unsafe.Add(a, uint32(No)+uint32(_consts[103])))
	Nq = m.G5
	Nr = m.Env.PyDict_SetItem(m, ae, Np, Nq)
	a = m.M
	if Nr < tc {
		bm = tc
		goto p
	}
	td = 0
	Ns = m.G1
	Nt = *(*int32)(unsafe.Add(a, uint32(Ns)+uint32(_consts[105])))
	Nu = m.G5
	Nv = m.Env.PyDict_SetItem(m, ae, Nt, Nu)
	a = m.M
	if Nv < td {
		bm = td
		goto p
	}
	te = 0
	Nw = m.G1
	Nx = *(*int32)(unsafe.Add(a, uint32(Nw)+uint32(_consts[104])))
	Ny = m.G5
	Nz = m.Env.PyDict_SetItem(m, ae, Nx, Ny)
	a = m.M
	if Nz < te {
		bm = te
		goto p
	}
	tf = 0
	NA = m.G1
	NB = *(*int32)(unsafe.Add(a, uint32(NA)+uint32(_consts[106])))
	NC = m.G5
	ND = m.Env.PyDict_SetItem(m, ae, NB, NC)
	a = m.M
	if ND < tf {
		bm = tf
		goto p
	}
	tg = 0
	NE = m.G1
	NF = *(*int32)(unsafe.Add(a, uint32(NE)+uint32(_consts[107])))
	NG = m.G5
	NH = m.Env.PyDict_SetItem(m, ae, NF, NG)
	a = m.M
	if NH < tg {
		bm = tg
		goto p
	}
	th = 0
	NI = m.G1
	NJ = *(*int32)(unsafe.Add(a, uint32(NI)+uint32(_consts[108])))
	NK = m.G5
	NL = m.Env.PyDict_SetItem(m, ae, NJ, NK)
	a = m.M
	if NL < th {
		bm = th
		goto p
	}
	iE = 0
	NM = m.G1
	NN = *(*int32)(unsafe.Add(a, uint32(NM)+uint32(_consts[109])))
	NO = m.G5
	NP = m.Env.PyDict_SetItem(m, ae, NN, NO)
	a = m.M
	if NP < iE {
		bm = iE
		goto p
	}
	T = m.Env.X_PyDict_NewPresized(m, int32(11))
	a = m.M
	if T == 0 {
		bm = iE
		goto p
	}
	ti = 0
	tj = m.G1
	NQ = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[101])))
	NR = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[110])))
	NS = m.Env.PyDict_SetItem(m, T, NQ, NR)
	a = m.M
	if NS < ti {
		aR = ti
		goto j
	}
	tk = 0
	tl = m.G1
	NT = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[102])))
	NU = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[110])))
	NV = m.Env.PyDict_SetItem(m, T, NT, NU)
	a = m.M
	if NV < tk {
		aR = tk
		goto j
	}
	tm = 0
	tn = m.G1
	NW = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[103])))
	NX = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[111])))
	NY = m.Env.PyDict_SetItem(m, T, NW, NX)
	a = m.M
	if NY < tm {
		aR = tm
		goto j
	}
	to = 0
	tp = m.G1
	NZ = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[105])))
	N0 = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[113])))
	N1 = m.Env.PyDict_SetItem(m, T, NZ, N0)
	a = m.M
	if N1 < to {
		aR = to
		goto j
	}
	tq = 0
	tr = m.G1
	N2 = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[104])))
	N3 = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[112])))
	N4 = m.Env.PyDict_SetItem(m, T, N2, N3)
	a = m.M
	if N4 < tq {
		aR = tq
		goto j
	}
	ts = 0
	tt = m.G1
	N5 = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[106])))
	N6 = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[129])))
	N7 = m.Env.PyDict_SetItem(m, T, N5, N6)
	a = m.M
	if N7 < ts {
		aR = ts
		goto j
	}
	tu = 0
	tv = m.G1
	N8 = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[107])))
	N9 = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[42])))
	Oa = m.Env.PyDict_SetItem(m, T, N8, N9)
	a = m.M
	if Oa < tu {
		aR = tu
		goto j
	}
	tw = 0
	tx = m.G1
	Ob = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[108])))
	Oc = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[112])))
	Od = m.Env.PyDict_SetItem(m, T, Ob, Oc)
	a = m.M
	if Od < tw {
		aR = tw
		goto j
	}
	ty = 0
	tz = m.G1
	Oe = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[109])))
	Of = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[114])))
	Og = m.Env.PyDict_SetItem(m, T, Oe, Of)
	a = m.M
	if Og < ty {
		aR = ty
		goto j
	}
	tA = 0
	tB = m.G1
	Oh = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[130])))
	Oi = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[24])))
	Oj = m.Env.PyDict_SetItem(m, T, Oh, Oi)
	a = m.M
	if Oj < tA {
		aR = tA
		goto j
	}
	tC = 0
	tD = m.G1
	Ok = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[115])))
	Ol = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[116])))
	Om = m.Env.PyDict_SetItem(m, T, Ok, Ol)
	a = m.M
	if Om < tC {
		aR = tC
		goto j
	}
	iF = 0
	d6 = m.G1
	On = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[145])))
	Oo = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[45])))
	Op = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[1])))
	Oq = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[146])))
	bE = Fn1385(m, d6+787648, On, iF, Oo, Op, Oq)
	a = m.M
	if bE == iF {
		aR = iF
		goto j
	}
	Or = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+68)) = ae
	tE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < tE {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = tE + 1
gf:
	*(*int32)(unsafe.Add(a, uint32(bE)+76)) = T
	tF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < tF {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = tF + 1
gg:
	tG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < tG {
		goto cn
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = tH
	if tH != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cn:
	tI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < tI {
		goto co
	}
	tJ = tI + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = tJ
	if tJ != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
co:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bE
	cq = Fn1380(m, cp, c+52, -2147483647)
	a = m.M
	tK = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < tK {
		goto cp
	}
	tL = tK + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = tL
	if tL != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
cp:
	tM = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < tM {
		goto cq
	}
	tN = tM + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = tN
	if tN != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
cq:
	if cq == 0 {
		g3 = gu
		goto ab
	}
	Os = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Ot = m.G16
	Ou = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(Ou)+uint32(_consts[133])))
	if Os != Ot {
		goto gh
	}
	Ov = m.Env.PyDict_SetItem(m, s, tO, cq)
	a = m.M
	tP = Ov
gi:
	if tP < 0 {
		eX = y
		eY = A
		eZ = gu
		e0 = cq
		e1 = s
		goto aa
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < tQ {
		goto cr
	}
	tR = tQ + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = tR
	if tR != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
cr:
	tS = 0
	d7 = 241
	Ox = m.G1
	Oy = *(*int32)(unsafe.Add(a, uint32(Ox)+uint32(_consts[22])))
	cr = Fn1379(m, Oy)
	a = m.M
	if cr != 0 {
		goto gj
	}
	tT = 0
	gW = y
	gX = A
	gY = d7
	gZ = tS
	g0 = tT
	g1 = tT
	g2 = s
	goto at
gh:
	Ow = m.Env.PyObject_SetItem(m, s, tO, cq)
	a = m.M
	tP = Ow
	goto gi
gj:
	bb = m.Env.PyDict_New(m)
	a = m.M
	if bb == 0 {
		gT = d7
		gU = cr
		gV = tS
		goto ac
	}
	tU = 0
	tV = m.G1
	Oz = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[134])))
	OA = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[97])))
	OB = m.Env.PyDict_SetItem(m, bb, Oz, OA)
	a = m.M
	if OB < tU {
		gR = tU
		goto ad
	}
	tW = 0
	tX = m.G1
	OC = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[130])))
	OD = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[24])))
	OE = m.Env.PyDict_SetItem(m, bb, OC, OD)
	a = m.M
	if OE < tW {
		gR = tW
		goto ad
	}
	tY = 0
	tZ = m.G1
	OF = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[115])))
	OG = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[116])))
	OH = m.Env.PyDict_SetItem(m, bb, OF, OG)
	a = m.M
	if OH < tY {
		gR = tY
		goto ad
	}
	iG = 0
	d8 = m.G1
	OI = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[145])))
	OJ = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[45])))
	OK = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[1])))
	OL = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[147])))
	cs = Fn1385(m, d8+787664, OI, iG, OJ, OK, OL)
	a = m.M
	if cs == iG {
		gR = iG
		goto ad
	}
	OM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cs)+76)) = bb
	d9 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < d9 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = d9 + 1
	if d9 == 1073741823 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = d9
	if d9 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cs
	ct = Fn1380(m, cr, c+52, -2147483647)
	a = m.M
	t0 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < t0 {
		goto cs
	}
	t1 = t0 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = t1
	if t1 != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
cs:
	t2 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < t2 {
		goto ct
	}
	t3 = t2 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = t3
	if t3 != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
ct:
	if ct == 0 {
		g3 = d7
		goto ab
	}
	ON = *(*int32)(unsafe.Add(a, uint32(s)+4))
	OO = m.G16
	OP = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(OP)+uint32(_consts[133])))
	if ON != OO {
		goto gk
	}
	OQ = m.Env.PyDict_SetItem(m, s, t4, ct)
	a = m.M
	t5 = OQ
gl:
	if t5 < 0 {
		eX = y
		eY = A
		eZ = d7
		e0 = ct
		e1 = s
		goto aa
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < t6 {
		goto cu
	}
	t7 = t6 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = t7
	if t7 != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
cu:
	aE = 248
	C = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if C == 0 {
		g3 = aE
		goto ab
	}
	t8 = 0
	OS = m.G1
	OT = *(*int32)(unsafe.Add(a, uint32(OS)+uint32(_consts[101])))
	OU = m.G5
	OV = m.Env.PyDict_SetItem(m, C, OT, OU)
	a = m.M
	if OV < t8 {
		gT = aE
		gU = t8
		gV = C
		goto ac
	}
	t9 = 0
	OW = m.G1
	OX = *(*int32)(unsafe.Add(a, uint32(OW)+uint32(_consts[102])))
	OY = m.G5
	OZ = m.Env.PyDict_SetItem(m, C, OX, OY)
	a = m.M
	if OZ < t9 {
		gT = aE
		gU = t9
		gV = C
		goto ac
	}
	ua = 0
	O0 = m.G1
	O1 = *(*int32)(unsafe.Add(a, uint32(O0)+uint32(_consts[103])))
	O2 = m.G5
	O3 = m.Env.PyDict_SetItem(m, C, O1, O2)
	a = m.M
	if O3 < ua {
		gT = aE
		gU = ua
		gV = C
		goto ac
	}
	ub = 0
	O4 = m.G1
	O5 = *(*int32)(unsafe.Add(a, uint32(O4)+uint32(_consts[105])))
	O6 = m.G5
	O7 = m.Env.PyDict_SetItem(m, C, O5, O6)
	a = m.M
	if O7 < ub {
		aw = y
		ax = A
		ay = aE
		az = C
		aA = ub
		aB = s
		goto f
	}
	uc = 0
	O8 = m.G1
	O9 = *(*int32)(unsafe.Add(a, uint32(O8)+uint32(_consts[104])))
	Pa = m.G5
	Pb = m.Env.PyDict_SetItem(m, C, O9, Pa)
	a = m.M
	if Pb < uc {
		aw = y
		ax = A
		ay = aE
		az = C
		aA = uc
		aB = s
		goto f
	}
	ud = 0
	Pc = m.G1
	Pd = *(*int32)(unsafe.Add(a, uint32(Pc)+uint32(_consts[106])))
	Pe = m.G5
	Pf = m.Env.PyDict_SetItem(m, C, Pd, Pe)
	a = m.M
	if Pf < ud {
		aw = y
		ax = A
		ay = aE
		az = C
		aA = ud
		aB = s
		goto f
	}
	ue = 0
	Pg = m.G1
	Ph = *(*int32)(unsafe.Add(a, uint32(Pg)+uint32(_consts[107])))
	Pi = m.G5
	Pj = m.Env.PyDict_SetItem(m, C, Ph, Pi)
	a = m.M
	if Pj < ue {
		aw = y
		ax = A
		ay = aE
		az = C
		aA = ue
		aB = s
		goto f
	}
	uf = 0
	Pk = m.G1
	Pl = *(*int32)(unsafe.Add(a, uint32(Pk)+uint32(_consts[108])))
	Pm = m.G5
	Pn = m.Env.PyDict_SetItem(m, C, Pl, Pm)
	a = m.M
	if Pn < uf {
		aw = y
		ax = A
		ay = aE
		az = C
		aA = uf
		aB = s
		goto f
	}
	iH = 0
	Po = m.G1
	Pp = *(*int32)(unsafe.Add(a, uint32(Po)+uint32(_consts[109])))
	Pq = m.G5
	Pr = m.Env.PyDict_SetItem(m, C, Pp, Pq)
	a = m.M
	if Pr < iH {
		aw = y
		ax = A
		ay = aE
		az = C
		aA = iH
		aB = s
		goto f
	}
	N = m.Env.X_PyDict_NewPresized(m, int32(12))
	a = m.M
	if N == 0 {
		aw = y
		ax = A
		ay = aE
		az = C
		aA = iH
		aB = s
		goto f
	}
	ug = 0
	uh = m.G1
	Ps = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[134])))
	Pt = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[136])))
	Pu = m.Env.PyDict_SetItem(m, N, Ps, Pt)
	a = m.M
	if Pu < ug {
		aL = ug
		goto h
	}
	ui = 0
	uj = m.G1
	Pv = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[101])))
	Pw = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[110])))
	Px = m.Env.PyDict_SetItem(m, N, Pv, Pw)
	a = m.M
	if Px < ui {
		aL = ui
		goto h
	}
	uk = 0
	ul = m.G1
	Py = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[102])))
	Pz = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[110])))
	PA = m.Env.PyDict_SetItem(m, N, Py, Pz)
	a = m.M
	if PA < uk {
		aL = uk
		goto h
	}
	um = 0
	un = m.G1
	PB = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[103])))
	PC = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[111])))
	PD = m.Env.PyDict_SetItem(m, N, PB, PC)
	a = m.M
	if PD < um {
		aL = um
		goto h
	}
	uo = 0
	up = m.G1
	PE = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[105])))
	PF = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[113])))
	PG = m.Env.PyDict_SetItem(m, N, PE, PF)
	a = m.M
	if PG < uo {
		aL = uo
		goto h
	}
	uq = 0
	ur = m.G1
	PH = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[104])))
	PI = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[112])))
	PJ = m.Env.PyDict_SetItem(m, N, PH, PI)
	a = m.M
	if PJ < uq {
		aL = uq
		goto h
	}
	us = 0
	ut = m.G1
	PK = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[106])))
	PL = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[129])))
	PM = m.Env.PyDict_SetItem(m, N, PK, PL)
	a = m.M
	if PM < us {
		aL = us
		goto h
	}
	uu = 0
	uv = m.G1
	PN = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[107])))
	PO = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[42])))
	PP = m.Env.PyDict_SetItem(m, N, PN, PO)
	a = m.M
	if PP < uu {
		aL = uu
		goto h
	}
	uw = 0
	ux = m.G1
	PQ = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[108])))
	PR = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[112])))
	PS = m.Env.PyDict_SetItem(m, N, PQ, PR)
	a = m.M
	if PS < uw {
		aL = uw
		goto h
	}
	uy = 0
	uz = m.G1
	PT = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[109])))
	PU = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[114])))
	PV = m.Env.PyDict_SetItem(m, N, PT, PU)
	a = m.M
	if PV < uy {
		aL = uy
		goto h
	}
	uA = 0
	uB = m.G1
	PW = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[130])))
	PX = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[24])))
	PY = m.Env.PyDict_SetItem(m, N, PW, PX)
	a = m.M
	if PY < uA {
		aL = uA
		goto h
	}
	uC = 0
	uD = m.G1
	PZ = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[115])))
	P0 = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[116])))
	P1 = m.Env.PyDict_SetItem(m, N, PZ, P0)
	a = m.M
	if P1 < uC {
		aL = uC
		goto h
	}
	iI = 0
	ea = m.G1
	P2 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[145])))
	P3 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[45])))
	P4 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[1])))
	P5 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[148])))
	aU = Fn1385(m, ea+787680, P2, iI, P3, P4, P5)
	a = m.M
	if aU == iI {
		aL = iI
		goto h
	}
	P6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	P7 = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(P7)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(aU)+64)) = iJ
	uE = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < uE {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(iJ))) = uE + 1
gm:
	*(*int32)(unsafe.Add(a, uint32(aU)+68)) = C
	uF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < uF {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = uF + 1
gn:
	*(*int32)(unsafe.Add(a, uint32(aU)+76)) = N
	uG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < uG {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = uG + 1
gp:
	uH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < uH {
		goto cv
	}
	uI = uH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = uI
	if uI != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
cv:
	uJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < uJ {
		goto cw
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = uK
	if uK != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
cw:
	P8 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	P9 = m.G16
	Qa = m.G1
	uL = *(*int32)(unsafe.Add(a, uint32(Qa)+uint32(_consts[133])))
	if P8 != P9 {
		goto gq
	}
	Qb = m.Env.PyDict_SetItem(m, s, uL, aU)
	a = m.M
	uM = Qb
gr:
	uN = 0
	if uN <= uM {
		goto gs
	}
	gW = y
	gX = A
	gY = aE
	gZ = uN
	g0 = 0
	g1 = aU
	g2 = s
	goto at
ac:
	eW = 0
	g = y
	h = A
	i = gT
	j = gU
	k = gV
	l = eW
	n = eW
	o = eW
	p = eW
	q = eW
	r = s
	goto b
ad:
	gS = 0
	g = y
	h = A
	i = d7
	j = cr
	k = gR
	l = gS
	n = gS
	o = bb
	p = gS
	q = gS
	r = s
	goto b
gk:
	OR = m.Env.PyObject_SetItem(m, s, t4, ct)
	a = m.M
	t5 = OR
	goto gl
f:
	Bf = 0
	jF = aw
	jG = ax
	jH = ay
	jI = az
	jJ = Bf
	jK = aA
	jL = Bf
	jM = aB
	goto ar
h:
	gQ = 0
	g = y
	h = A
	i = aE
	j = N
	k = C
	l = gQ
	n = gQ
	o = aL
	p = gQ
	q = gQ
	r = s
	goto b
gq:
	Qc = m.Env.PyObject_SetItem(m, s, uL, aU)
	a = m.M
	uM = Qc
	goto gr
gs:
	uO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < uO {
		goto cx
	}
	uP = uO + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = uP
	if uP != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
cx:
	gv = 265
	aP = m.Env.PyDict_New(m)
	a = m.M
	if aP == 0 {
		g3 = gv
		goto ab
	}
	uQ = 0
	Qd = m.G1
	Qe = *(*int32)(unsafe.Add(a, uint32(Qd)+uint32(_consts[103])))
	Qf = m.G5
	Qg = m.Env.PyDict_SetItem(m, aP, Qe, Qf)
	a = m.M
	if Qg < uQ {
		gP = uQ
		goto ae
	}
	uR = 0
	Qh = m.G1
	Qi = *(*int32)(unsafe.Add(a, uint32(Qh)+uint32(_consts[105])))
	Qj = m.G5
	Qk = m.Env.PyDict_SetItem(m, aP, Qi, Qj)
	a = m.M
	if Qk < uR {
		gP = uR
		goto ae
	}
	iK = 0
	Ql = m.G1
	Qm = *(*int32)(unsafe.Add(a, uint32(Ql)+uint32(_consts[108])))
	Qn = m.G5
	Qo = m.Env.PyDict_SetItem(m, aP, Qm, Qn)
	a = m.M
	if Qo < iK {
		gP = iK
		goto ae
	}
	aF = m.Env.PyDict_New(m)
	a = m.M
	if aF == 0 {
		gP = iK
		goto ae
	}
	uS = 0
	uT = m.G1
	Qp = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[103])))
	Qq = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[111])))
	Qr = m.Env.PyDict_SetItem(m, aF, Qp, Qq)
	a = m.M
	if Qr < uS {
		dJ = uS
		goto E
	}
	uU = 0
	uV = m.G1
	Qs = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[105])))
	Qt = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[113])))
	Qu = m.Env.PyDict_SetItem(m, aF, Qs, Qt)
	a = m.M
	if Qu < uU {
		dJ = uU
		goto E
	}
	uW = 0
	uX = m.G1
	Qv = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[108])))
	Qw = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[112])))
	Qx = m.Env.PyDict_SetItem(m, aF, Qv, Qw)
	a = m.M
	if Qx < uW {
		dJ = uW
		goto E
	}
	uY = 0
	uZ = m.G1
	Qy = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[130])))
	Qz = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[24])))
	QA = m.Env.PyDict_SetItem(m, aF, Qy, Qz)
	a = m.M
	if QA < uY {
		dJ = uY
		goto E
	}
	u0 = 0
	u1 = m.G1
	QB = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[115])))
	QC = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[139])))
	QD = m.Env.PyDict_SetItem(m, aF, QB, QC)
	a = m.M
	if QD < u0 {
		dJ = u0
		goto E
	}
	iL = 0
	eb = m.G1
	QE = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[149])))
	QF = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[45])))
	QG = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[1])))
	QH = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[150])))
	bc = Fn1385(m, eb+787696, QE, iL, QF, QG, QH)
	a = m.M
	if bc == iL {
		dJ = iL
		goto E
	}
	QI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+68)) = aP
	u2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < u2 {
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = u2 + 1
gt:
	*(*int32)(unsafe.Add(a, uint32(bc)+76)) = aF
	u3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < u3 {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = u3 + 1
gu:
	u4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < u4 {
		goto cy
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = u5
	if u5 != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
cy:
	u6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < u6 {
		goto cz
	}
	u7 = u6 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = u7
	if u7 != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
cz:
	QJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	QK = m.G16
	QL = m.G1
	u8 = *(*int32)(unsafe.Add(a, uint32(QL)+uint32(_consts[142])))
	if QJ != QK {
		goto gv
	}
	QM = m.Env.PyDict_SetItem(m, s, u8, bc)
	a = m.M
	u9 = QM
gw:
	if 0 <= u9 {
		goto gx
	}
	dv = 0
	g = y
	h = A
	i = gv
	j = dv
	k = bc
	l = dv
	n = dv
	o = dv
	p = dv
	q = dv
	r = s
	goto b
ae:
	gW = y
	gX = A
	gY = gv
	gZ = gP
	g0 = 0
	g1 = aP
	g2 = s
	goto at
E:
	gO = 0
	g = y
	h = A
	i = gv
	j = aF
	k = dJ
	l = gO
	n = gO
	o = gO
	p = aP
	q = gO
	r = s
	goto b
gv:
	QN = m.Env.PyObject_SetItem(m, s, u8, bc)
	a = m.M
	u9 = QN
	goto gw
gx:
	va = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < va {
		goto cA
	}
	vb = va + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = vb
	if vb != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
cA:
	QO = m.G1
	QP = *(*int32)(unsafe.Add(a, uint32(QO)+uint32(_consts[143])))
	cu = Fn1384(m, A, QP, y, s)
	a = m.M
	if cu == 0 {
		Bi = 219
		Bj = 0
		goto cf
	}
	QQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cu)
	a = m.M
	vc = m.G1
	QR = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[1])))
	QS = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[143])))
	QT = m.Env.PyDict_SetItem(m, QR, QS, cu)
	a = m.M
	if !(0 <= QT) {
		eX = y
		eY = A
		eZ = 219
		e0 = cu
		e1 = s
		goto aa
	}
	vd = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < vd {
		goto cB
	}
	ve = vd + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = ve
	if ve != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
cB:
	vf = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < vf {
		goto cC
	}
	vg = vf + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = vg
	if vg != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
cC:
	vh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < vh {
		goto cD
	}
	vi = vh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = vi
	if vi != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
cD:
	vj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < vj {
		goto cE
	}
	vk = vj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = vk
	if vk != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
cE:
	QU = m.G1
	QV = *(*int32)(unsafe.Add(a, uint32(QU)+uint32(_consts[120])))
	dw = Fn1379(m, QV)
	a = m.M
	if dw == 0 {
		d = 1
		e = 276
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dw
	vl = 0
	vm = 276
	af = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if af == 0 {
		ec = 0
		fd = dw
		fe = vm
		ff = vl
		fg = ec
		fh = ec
		fi = ec
		fj = ec
		fk = ec
		goto M
	}
	vn = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < vn {
		goto cF
	}
	vo = vn + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = vo
	if vo != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
cF:
	vp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < vp {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = vp + 1
gy:
	z = Fn1381(m, af)
	a = m.M
	if z == 0 {
		cv = 0
		g = af
		h = af
		i = vm
		j = cv
		k = vl
		l = cv
		n = cv
		o = cv
		p = cv
		q = cv
		r = cv
		goto b
	}
	vq = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < vq {
		goto cG
	}
	vr = vq + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = vr
	if vr != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
cG:
	B = Fn1382(m, z)
	a = m.M
	if B == 0 {
		iM = 0
		bu = af
		bv = 276
		bw = iM
		bx = iM
		by = iM
		bz = z
		goto u
	}
	vs = 0
	vt = m.G1
	vu = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[151])))
	QW = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[45])))
	f = Fn1383(m, B, z, vu, vu, QW, vs)
	a = m.M
	if f == 0 {
		dx = 0
		g = B
		h = af
		i = 276
		j = dx
		k = dx
		l = dx
		n = dx
		o = vs
		p = dx
		q = dx
		r = z
		goto b
	}
	if z == af {
		goto gz
	}
	vv = 0
	QX = m.G1
	QY = m.Env.PyDict_SetItemString(m, f, QX+96764, af)
	a = m.M
	if !(vv <= QY) {
		aw = B
		ax = af
		ay = 276
		az = f
		aA = vv
		aB = z
		goto f
	}
gz:
	vw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < vw {
		goto cH
	}
	vx = vw + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = vx
	if vx != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
cH:
	cw = 277
	av = m.Env.PyDict_New(m)
	a = m.M
	if av == 0 {
		dI = cw
		goto F
	}
	vy = 0
	vz = m.G1
	QZ = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[122])))
	Q0 = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[123])))
	Q1 = m.Env.PyDict_SetItem(m, av, QZ, Q0)
	a = m.M
	if Q1 < vy {
		aw = B
		ax = av
		ay = cw
		az = f
		aA = vy
		aB = z
		goto f
	}
	vA = 0
	vB = m.G1
	Q2 = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[124])))
	Q3 = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[112])))
	Q4 = m.Env.PyDict_SetItem(m, av, Q2, Q3)
	a = m.M
	if Q4 < vA {
		aw = B
		ax = av
		ay = cw
		az = f
		aA = vA
		aB = z
		goto f
	}
	vC = 0
	vD = m.G1
	Q5 = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[125])))
	Q6 = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[112])))
	Q7 = m.Env.PyDict_SetItem(m, av, Q5, Q6)
	a = m.M
	if Q7 < vC {
		aw = B
		ax = av
		ay = cw
		az = f
		aA = vC
		aB = z
		goto f
	}
	vE = 0
	vF = m.G1
	Q8 = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[107])))
	Q9 = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[42])))
	Ra = m.Env.PyDict_SetItem(m, av, Q8, Q9)
	a = m.M
	if Ra < vE {
		aw = B
		ax = av
		ay = cw
		az = f
		aA = vE
		aB = z
		goto f
	}
	iN = 0
	ed = m.G1
	Rb = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[152])))
	Rc = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[45])))
	Rd = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[1])))
	Re = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[153])))
	bd = Fn1385(m, ed+787712, Rb, iN, Rc, Rd, Re)
	a = m.M
	if bd == iN {
		aw = B
		ax = av
		ay = cw
		az = f
		aA = iN
		aB = z
		goto f
	}
	Rf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	Rg = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(Rg)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(bd)+64)) = iO
	vG = *(*int32)(unsafe.Add(a, uint32(iO)))
	if 1073741823 < vG {
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(iO))) = vG + 1
gA:
	*(*int32)(unsafe.Add(a, uint32(bd)+76)) = av
	ee = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ee {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = ee + 1
	if ee == 1073741823 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = ee
	if ee != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
av:
	Rh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Ri = m.G16
	Rj = m.G1
	vH = *(*int32)(unsafe.Add(a, uint32(Rj)+uint32(_consts[119])))
	if Rh != Ri {
		goto gB
	}
	Rk = m.Env.PyDict_SetItem(m, f, vH, bd)
	a = m.M
	vI = Rk
gC:
	vJ = 0
	if vJ <= vI {
		goto gD
	}
	ef = 0
	g = B
	h = vJ
	i = cw
	j = bd
	k = f
	l = ef
	n = ef
	o = ef
	p = ef
	q = ef
	r = z
	goto b
cI:
	jD = 0
	fd = B
	fe = Bd
	ff = f
	fg = jD
	fh = jD
	fi = Be
	fj = jD
	fk = z
	goto M
F:
	Bd = dI
	Be = 0
	goto cI
gB:
	Rl = m.Env.PyObject_SetItem(m, f, vH, bd)
	a = m.M
	vI = Rl
	goto gC
gD:
	vK = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < vK {
		goto cJ
	}
	vL = vK + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = vL
	if vL != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
cJ:
	gw = 291
	bF = m.Env.PyDict_New(m)
	a = m.M
	if bF == 0 {
		dI = gw
		goto F
	}
	vM = 0
	vN = m.G1
	Rm = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[115])))
	Rn = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[120])))
	Ro = m.Env.PyDict_SetItem(m, bF, Rm, Rn)
	a = m.M
	if Ro < vM {
		A0 = vM
		goto cK
	}
	iP = 0
	eg = m.G1
	Rp = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[154])))
	Rq = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[45])))
	Rr = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[1])))
	Rs = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[155])))
	cx = Fn1385(m, eg+787728, Rp, iP, Rq, Rr, Rs)
	a = m.M
	if cx == iP {
		A0 = iP
		goto cK
	}
	Rt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cx)+76)) = bF
	eh = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eh {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = eh + 1
	if eh == 1073741823 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = eh
	if eh != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aw:
	vO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = vO
	Ru = m.G1
	Rv = *(*int32)(unsafe.Add(a, uint32(Ru)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cx
	cy = Fn1380(m, Rv, c+52, -2147483647)
	a = m.M
	vP = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < vP {
		goto cL
	}
	vQ = vP + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = vQ
	if vQ != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
cL:
	if cy == 0 {
		jB = gw
		jC = vO
		goto ax
	}
	Rw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Rx = m.G16
	Ry = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(Ry)+uint32(_consts[43])))
	if Rw != Rx {
		goto gE
	}
	Rz = m.Env.PyDict_SetItem(m, f, vR, cy)
	a = m.M
	vS = Rz
gF:
	vT = 0
	if vT <= vS {
		goto gG
	}
	ei = 0
	g = B
	h = vT
	i = gw
	j = cy
	k = f
	l = ei
	n = ei
	o = ei
	p = ei
	q = ei
	r = z
	goto b
cM:
	Bc = 0
	g = B
	h = Bc
	i = A6
	j = Bc
	k = f
	l = A7
	n = A8
	o = A9
	p = Ba
	q = Bb
	r = z
	goto b
cN:
	A5 = 0
	A6 = A1
	A7 = A2
	A8 = A5
	A9 = A3
	Ba = A4
	Bb = A5
	goto cM
cK:
	A1 = gw
	A2 = 0
	A3 = A0
	A4 = bF
	goto cN
ax:
	AZ = 0
	A1 = jB
	A2 = AZ
	A3 = jC
	A4 = AZ
	goto cN
gE:
	RA = m.Env.PyObject_SetItem(m, f, vR, cy)
	a = m.M
	vS = RA
	goto gF
gG:
	vU = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < vU {
		goto cO
	}
	vV = vU + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = vV
	if vV != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
cO:
	iQ = 0
	dy = 306
	RB = m.G1
	RC = *(*int32)(unsafe.Add(a, uint32(RB)+uint32(_consts[22])))
	bG = Fn1379(m, RC)
	a = m.M
	if bG == iQ {
		jB = dy
		jC = iQ
		goto ax
	}
	X = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if X == 0 {
		aw = B
		ax = bG
		ay = dy
		az = f
		aA = iQ
		aB = z
		goto f
	}
	vW = 0
	RD = m.G1
	RE = *(*int32)(unsafe.Add(a, uint32(RD)+uint32(_consts[101])))
	RF = m.G5
	RG = m.Env.PyDict_SetItem(m, X, RE, RF)
	a = m.M
	if RG < vW {
		bl = vW
		goto q
	}
	vX = 0
	RH = m.G1
	RI = *(*int32)(unsafe.Add(a, uint32(RH)+uint32(_consts[102])))
	RJ = m.G5
	RK = m.Env.PyDict_SetItem(m, X, RI, RJ)
	a = m.M
	if RK < vX {
		bl = vX
		goto q
	}
	vY = 0
	RL = m.G1
	RM = *(*int32)(unsafe.Add(a, uint32(RL)+uint32(_consts[103])))
	RN = m.G5
	RO = m.Env.PyDict_SetItem(m, X, RM, RN)
	a = m.M
	if RO < vY {
		bl = vY
		goto q
	}
	vZ = 0
	RP = m.G1
	RQ = *(*int32)(unsafe.Add(a, uint32(RP)+uint32(_consts[105])))
	RR = m.G5
	RS = m.Env.PyDict_SetItem(m, X, RQ, RR)
	a = m.M
	if RS < vZ {
		bl = vZ
		goto q
	}
	v0 = 0
	RT = m.G1
	RU = *(*int32)(unsafe.Add(a, uint32(RT)+uint32(_consts[104])))
	RV = m.G5
	RW = m.Env.PyDict_SetItem(m, X, RU, RV)
	a = m.M
	if RW < v0 {
		bl = v0
		goto q
	}
	v1 = 0
	RX = m.G1
	RY = *(*int32)(unsafe.Add(a, uint32(RX)+uint32(_consts[106])))
	RZ = m.G5
	R0 = m.Env.PyDict_SetItem(m, X, RY, RZ)
	a = m.M
	if R0 < v1 {
		bl = v1
		goto q
	}
	v2 = 0
	R1 = m.G1
	R2 = *(*int32)(unsafe.Add(a, uint32(R1)+uint32(_consts[107])))
	R3 = m.G5
	R4 = m.Env.PyDict_SetItem(m, X, R2, R3)
	a = m.M
	if R4 < v2 {
		bl = v2
		goto q
	}
	v3 = 0
	R5 = m.G1
	R6 = *(*int32)(unsafe.Add(a, uint32(R5)+uint32(_consts[108])))
	R7 = m.G5
	R8 = m.Env.PyDict_SetItem(m, X, R6, R7)
	a = m.M
	if R8 < v3 {
		bl = v3
		goto q
	}
	iR = 0
	R9 = m.G1
	Sa = *(*int32)(unsafe.Add(a, uint32(R9)+uint32(_consts[109])))
	Sb = m.G5
	Sc = m.Env.PyDict_SetItem(m, X, Sa, Sb)
	a = m.M
	if Sc < iR {
		bl = iR
		goto q
	}
	U = m.Env.X_PyDict_NewPresized(m, int32(11))
	a = m.M
	if U == 0 {
		bl = iR
		goto q
	}
	v4 = m.G1
	Sd = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[101])))
	Se = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[110])))
	Sf = m.Env.PyDict_SetItem(m, U, Sd, Se)
	a = m.M
	if Sf < 0 {
		goto k
	}
	v5 = m.G1
	Sg = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[102])))
	Sh = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[110])))
	Si = m.Env.PyDict_SetItem(m, U, Sg, Sh)
	a = m.M
	if Si < 0 {
		goto k
	}
	v6 = m.G1
	Sj = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[103])))
	Sk = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[111])))
	Sl = m.Env.PyDict_SetItem(m, U, Sj, Sk)
	a = m.M
	if Sl < 0 {
		goto k
	}
	v7 = m.G1
	Sm = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[105])))
	Sn = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[113])))
	So = m.Env.PyDict_SetItem(m, U, Sm, Sn)
	a = m.M
	if So < 0 {
		goto k
	}
	v8 = m.G1
	Sp = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[104])))
	Sq = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[112])))
	Sr = m.Env.PyDict_SetItem(m, U, Sp, Sq)
	a = m.M
	if Sr < 0 {
		goto k
	}
	v9 = m.G1
	Ss = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[106])))
	St = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[129])))
	Su = m.Env.PyDict_SetItem(m, U, Ss, St)
	a = m.M
	if Su < 0 {
		goto k
	}
	wa = m.G1
	Sv = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[107])))
	Sw = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[42])))
	Sx = m.Env.PyDict_SetItem(m, U, Sv, Sw)
	a = m.M
	if Sx < 0 {
		goto k
	}
	wb = m.G1
	Sy = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[108])))
	Sz = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[112])))
	SA = m.Env.PyDict_SetItem(m, U, Sy, Sz)
	a = m.M
	if SA < 0 {
		goto k
	}
	wc = m.G1
	SB = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[109])))
	SC = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[114])))
	SD = m.Env.PyDict_SetItem(m, U, SB, SC)
	a = m.M
	if SD < 0 {
		goto k
	}
	wd = m.G1
	SE = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[130])))
	SF = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[24])))
	SG = m.Env.PyDict_SetItem(m, U, SE, SF)
	a = m.M
	if SG < 0 {
		goto k
	}
	we = m.G1
	SH = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[115])))
	SI = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[116])))
	SJ = m.Env.PyDict_SetItem(m, U, SH, SI)
	a = m.M
	if SJ < 0 {
		goto k
	}
	ej = m.G1
	SK = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[157])))
	wf = 0
	SL = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[45])))
	SM = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[1])))
	SN = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[158])))
	bH = Fn1385(m, ej+787744, SK, wf, SL, SM, SN)
	a = m.M
	if bH == wf {
		goto k
	}
	SO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+68)) = X
	wg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < wg {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = wg + 1
gH:
	*(*int32)(unsafe.Add(a, uint32(bH)+76)) = U
	wh = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < wh {
		goto gI
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = wh + 1
gI:
	wi = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < wi {
		goto cP
	}
	wj = wi + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = wj
	if wj != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
cP:
	wk = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < wk {
		goto cQ
	}
	wl = wk + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = wl
	if wl != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
cQ:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bH
	cz = Fn1380(m, bG, c+52, -2147483647)
	a = m.M
	wm = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < wm {
		goto cR
	}
	wn = wm + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = wn
	if wn != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
cR:
	wo = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < wo {
		goto cS
	}
	wp = wo + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = wp
	if wp != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
cS:
	if cz == 0 {
		dI = dy
		goto F
	}
	SP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	SQ = m.G16
	SR = m.G1
	wq = *(*int32)(unsafe.Add(a, uint32(SR)+uint32(_consts[133])))
	if SP != SQ {
		goto gJ
	}
	SS = m.Env.PyDict_SetItem(m, f, wq, cz)
	a = m.M
	wr = SS
gK:
	ws = 0
	if ws <= wr {
		goto gL
	}
	ek = 0
	g = B
	h = ws
	i = dy
	j = cz
	k = f
	l = ek
	n = ek
	o = ek
	p = ek
	q = ek
	r = z
	goto b
q:
	jF = B
	jG = bG
	jH = dy
	jI = f
	jJ = 0
	jK = bl
	jL = X
	jM = z
	goto ar
k:
	gN = 0
	g = B
	h = bG
	i = dy
	j = gN
	k = f
	l = gN
	n = gN
	o = U
	p = X
	q = gN
	r = z
	goto b
gJ:
	ST = m.Env.PyObject_SetItem(m, f, wq, cz)
	a = m.M
	wr = ST
	goto gK
gL:
	wt = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < wt {
		goto cT
	}
	wu = wt + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = wu
	if wu != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
cT:
	iS = 0
	gx = 322
	SU = m.G1
	SV = *(*int32)(unsafe.Add(a, uint32(SU)+uint32(_consts[22])))
	dz = Fn1379(m, SV)
	a = m.M
	if dz == iS {
		jB = gx
		jC = iS
		goto ax
	}
	be = m.Env.PyDict_New(m)
	a = m.M
	if be != 0 {
		goto gM
	}
	iT = 0
	AV = iT
	AW = iT
	AX = iS
	AY = iT
gN:
	A6 = gx
	A7 = AV
	A8 = AW
	A9 = AX
	Ba = AY
	Bb = dz
	goto cM
gM:
	wv = 0
	ww = m.G1
	SW = *(*int32)(unsafe.Add(a, uint32(ww)+uint32(_consts[134])))
	SX = *(*int32)(unsafe.Add(a, uint32(ww)+uint32(_consts[97])))
	SY = m.Env.PyDict_SetItem(m, be, SW, SX)
	a = m.M
	if SY < wv {
		gM = wv
		goto af
	}
	wx = 0
	wy = m.G1
	SZ = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[130])))
	S0 = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[24])))
	S1 = m.Env.PyDict_SetItem(m, be, SZ, S0)
	a = m.M
	if S1 < wx {
		gM = wx
		goto af
	}
	wz = 0
	wA = m.G1
	S2 = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[115])))
	S3 = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[116])))
	S4 = m.Env.PyDict_SetItem(m, be, S2, S3)
	a = m.M
	if S4 < wz {
		gM = wz
		goto af
	}
	iU = 0
	el = m.G1
	S5 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[157])))
	S6 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[45])))
	S7 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[1])))
	S8 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[159])))
	cA = Fn1385(m, el+787760, S5, iU, S6, S7, S8)
	a = m.M
	if cA == iU {
		gM = iU
		goto af
	}
	S9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cA)+76)) = be
	em = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < em {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = em + 1
	if em == 1073741823 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = em
	if em != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cA
	cB = Fn1380(m, dz, c+52, -2147483647)
	a = m.M
	wB = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < wB {
		goto cU
	}
	wC = wB + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = wC
	if wC != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
cU:
	wD = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < wD {
		goto cV
	}
	wE = wD + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = wE
	if wE != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
cV:
	if cB == 0 {
		dI = gx
		goto F
	}
	Ta = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Tb = m.G16
	Tc = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(Tc)+uint32(_consts[133])))
	if Ta != Tb {
		goto gO
	}
	Td = m.Env.PyDict_SetItem(m, f, wF, cB)
	a = m.M
	wG = Td
gP:
	wH = 0
	if wH <= wG {
		goto gQ
	}
	en = 0
	g = B
	h = wH
	i = gx
	j = cB
	k = f
	l = en
	n = en
	o = en
	p = en
	q = en
	r = z
	goto b
af:
	AU = 0
	AV = AU
	AW = be
	AX = gM
	AY = AU
	goto gN
gO:
	Te = m.Env.PyObject_SetItem(m, f, wF, cB)
	a = m.M
	wG = Te
	goto gP
gQ:
	wI = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < wI {
		goto cW
	}
	wJ = wI + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = wJ
	if wJ != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
cW:
	gy = 329
	Y = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if Y == 0 {
		dI = gy
		goto F
	}
	wK = 0
	Tf = m.G1
	Tg = *(*int32)(unsafe.Add(a, uint32(Tf)+uint32(_consts[101])))
	Th = m.G5
	Ti = m.Env.PyDict_SetItem(m, Y, Tg, Th)
	a = m.M
	if Ti < wK {
		bk = wK
		goto r
	}
	wL = 0
	Tj = m.G1
	Tk = *(*int32)(unsafe.Add(a, uint32(Tj)+uint32(_consts[102])))
	Tl = m.G5
	Tm = m.Env.PyDict_SetItem(m, Y, Tk, Tl)
	a = m.M
	if Tm < wL {
		bk = wL
		goto r
	}
	wM = 0
	Tn = m.G1
	To = *(*int32)(unsafe.Add(a, uint32(Tn)+uint32(_consts[103])))
	Tp = m.G5
	Tq = m.Env.PyDict_SetItem(m, Y, To, Tp)
	a = m.M
	if Tq < wM {
		bk = wM
		goto r
	}
	wN = 0
	Tr = m.G1
	Ts = *(*int32)(unsafe.Add(a, uint32(Tr)+uint32(_consts[105])))
	Tt = m.G5
	Tu = m.Env.PyDict_SetItem(m, Y, Ts, Tt)
	a = m.M
	if Tu < wN {
		bk = wN
		goto r
	}
	wO = 0
	Tv = m.G1
	Tw = *(*int32)(unsafe.Add(a, uint32(Tv)+uint32(_consts[104])))
	Tx = m.G5
	Ty = m.Env.PyDict_SetItem(m, Y, Tw, Tx)
	a = m.M
	if Ty < wO {
		bk = wO
		goto r
	}
	wP = 0
	Tz = m.G1
	TA = *(*int32)(unsafe.Add(a, uint32(Tz)+uint32(_consts[106])))
	TB = m.G5
	TC = m.Env.PyDict_SetItem(m, Y, TA, TB)
	a = m.M
	if TC < wP {
		bk = wP
		goto r
	}
	wQ = 0
	TD = m.G1
	TE = *(*int32)(unsafe.Add(a, uint32(TD)+uint32(_consts[107])))
	TF = m.G5
	TG = m.Env.PyDict_SetItem(m, Y, TE, TF)
	a = m.M
	if TG < wQ {
		bk = wQ
		goto r
	}
	wR = 0
	TH = m.G1
	TI = *(*int32)(unsafe.Add(a, uint32(TH)+uint32(_consts[108])))
	TJ = m.G5
	TK = m.Env.PyDict_SetItem(m, Y, TI, TJ)
	a = m.M
	if TK < wR {
		bk = wR
		goto r
	}
	iV = 0
	TL = m.G1
	TM = *(*int32)(unsafe.Add(a, uint32(TL)+uint32(_consts[109])))
	TN = m.G5
	TO = m.Env.PyDict_SetItem(m, Y, TM, TN)
	a = m.M
	if TO < iV {
		bk = iV
		goto r
	}
	H = m.Env.X_PyDict_NewPresized(m, int32(12))
	a = m.M
	if H == 0 {
		bk = iV
		goto r
	}
	wS = 0
	wT = m.G1
	TP = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[134])))
	TQ = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[136])))
	TR = m.Env.PyDict_SetItem(m, H, TP, TQ)
	a = m.M
	if TR < wS {
		cJ = wS
		goto y
	}
	wU = 0
	wV = m.G1
	TS = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[101])))
	TT = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[110])))
	TU = m.Env.PyDict_SetItem(m, H, TS, TT)
	a = m.M
	if TU < wU {
		cJ = wU
		goto y
	}
	wW = 0
	wX = m.G1
	TV = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[102])))
	TW = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[110])))
	TX = m.Env.PyDict_SetItem(m, H, TV, TW)
	a = m.M
	if TX < wW {
		cJ = wW
		goto y
	}
	wY = 0
	wZ = m.G1
	TY = *(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[103])))
	TZ = *(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[111])))
	T0 = m.Env.PyDict_SetItem(m, H, TY, TZ)
	a = m.M
	if T0 < wY {
		cJ = wY
		goto y
	}
	w0 = 0
	w1 = m.G1
	T1 = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[105])))
	T2 = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[113])))
	T3 = m.Env.PyDict_SetItem(m, H, T1, T2)
	a = m.M
	if T3 < w0 {
		cJ = w0
		goto y
	}
	w2 = 0
	w3 = m.G1
	T4 = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[104])))
	T5 = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[112])))
	T6 = m.Env.PyDict_SetItem(m, H, T4, T5)
	a = m.M
	if T6 < w2 {
		cJ = w2
		goto y
	}
	w4 = 0
	w5 = m.G1
	T7 = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[106])))
	T8 = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[129])))
	T9 = m.Env.PyDict_SetItem(m, H, T7, T8)
	a = m.M
	if T9 < w4 {
		cJ = w4
		goto y
	}
	w6 = 0
	w7 = m.G1
	Ua = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[107])))
	Ub = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[42])))
	Uc = m.Env.PyDict_SetItem(m, H, Ua, Ub)
	a = m.M
	if Uc < w6 {
		gK = w6
		goto ag
	}
	w8 = 0
	w9 = m.G1
	Ud = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[108])))
	Ue = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[112])))
	Uf = m.Env.PyDict_SetItem(m, H, Ud, Ue)
	a = m.M
	if Uf < w8 {
		gK = w8
		goto ag
	}
	xa = 0
	xb = m.G1
	Ug = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[109])))
	Uh = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[114])))
	Ui = m.Env.PyDict_SetItem(m, H, Ug, Uh)
	a = m.M
	if Ui < xa {
		gK = xa
		goto ag
	}
	xc = 0
	xd = m.G1
	Uj = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[130])))
	Uk = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[24])))
	Ul = m.Env.PyDict_SetItem(m, H, Uj, Uk)
	a = m.M
	if Ul < xc {
		gK = xc
		goto ag
	}
	xe = 0
	xf = m.G1
	Um = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[115])))
	Un = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[116])))
	Uo = m.Env.PyDict_SetItem(m, H, Um, Un)
	a = m.M
	if Uo < xe {
		AT = xe
		goto cX
	}
	iW = 0
	eo = m.G1
	Up = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[157])))
	Uq = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[45])))
	Ur = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[1])))
	Us = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[160])))
	aV = Fn1385(m, eo+787776, Up, iW, Uq, Ur, Us)
	a = m.M
	if aV == iW {
		AT = iW
		goto cX
	}
	Ut = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	Uu = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(Uu)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(aV)+64)) = iX
	xg = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < xg {
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(iX))) = xg + 1
gR:
	*(*int32)(unsafe.Add(a, uint32(aV)+68)) = Y
	xh = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < xh {
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = xh + 1
gS:
	*(*int32)(unsafe.Add(a, uint32(aV)+76)) = H
	xi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < xi {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = xi + 1
gT:
	xj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < xj {
		goto cY
	}
	xk = xj + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = xk
	if xk != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
cY:
	xl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < xl {
		goto cZ
	}
	xm = xl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = xm
	if xm != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
cZ:
	Uv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Uw = m.G16
	Ux = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(Ux)+uint32(_consts[133])))
	if Uv != Uw {
		goto gU
	}
	Uy = m.Env.PyDict_SetItem(m, f, xn, aV)
	a = m.M
	xo = Uy
gV:
	xp = 0
	if xp <= xo {
		goto gW
	}
	ep = 0
	g = B
	h = xp
	i = gy
	j = ep
	k = f
	l = ep
	n = ep
	o = aV
	p = ep
	q = ep
	r = z
	goto b
az:
	g = B
	h = 0
	i = gy
	j = Y
	k = f
	l = jw
	n = jx
	o = jy
	p = jz
	q = jA
	r = z
	goto b
r:
	gL = 0
	jw = gL
	jx = gL
	jy = bk
	jz = gL
	jA = gL
	goto az
y:
	jv = 0
	jw = jv
	jx = jv
	jy = cJ
	jz = jv
	jA = H
	goto az
ag:
	ju = 0
	jw = ju
	jx = ju
	jy = gK
	jz = ju
	jA = H
	goto az
cX:
	gJ = 0
	g = B
	h = AT
	i = gy
	j = Y
	k = f
	l = gJ
	n = gJ
	o = gJ
	p = gJ
	q = H
	r = z
	goto b
gU:
	Uz = m.Env.PyObject_SetItem(m, f, xn, aV)
	a = m.M
	xo = Uz
	goto gV
gW:
	xq = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < xq {
		goto c0
	}
	xr = xq + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = xr
	if xr != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
c0:
	iY = 359
	aW = m.Env.PyDict_New(m)
	a = m.M
	if aW == 0 {
		dI = iY
		goto F
	}
	xs = 0
	UA = m.G1
	UB = *(*int32)(unsafe.Add(a, uint32(UA)+uint32(_consts[103])))
	UC = m.G5
	UD = m.Env.PyDict_SetItem(m, aW, UB, UC)
	a = m.M
	if UD < xs {
		gH = xs
		goto ah
	}
	xt = 0
	UE = m.G1
	UF = *(*int32)(unsafe.Add(a, uint32(UE)+uint32(_consts[105])))
	UG = m.G5
	UH = m.Env.PyDict_SetItem(m, aW, UF, UG)
	a = m.M
	if UH < xt {
		gH = xt
		goto ah
	}
	iZ = 0
	UI = m.G1
	UJ = *(*int32)(unsafe.Add(a, uint32(UI)+uint32(_consts[108])))
	UK = m.G5
	UL = m.Env.PyDict_SetItem(m, aW, UJ, UK)
	a = m.M
	if UL < iZ {
		gH = iZ
		goto ah
	}
	aG = m.Env.PyDict_New(m)
	a = m.M
	if aG == 0 {
		gH = iZ
		goto ah
	}
	xu = 0
	xv = m.G1
	UM = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[103])))
	UN = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[111])))
	UO = m.Env.PyDict_SetItem(m, aG, UM, UN)
	a = m.M
	if UO < xu {
		dH = xu
		goto G
	}
	xw = 0
	xx = m.G1
	UP = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[105])))
	UQ = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[113])))
	UR = m.Env.PyDict_SetItem(m, aG, UP, UQ)
	a = m.M
	if UR < xw {
		dH = xw
		goto G
	}
	xy = 0
	xz = m.G1
	US = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[108])))
	UT = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[112])))
	UU = m.Env.PyDict_SetItem(m, aG, US, UT)
	a = m.M
	if UU < xy {
		dH = xy
		goto G
	}
	xA = 0
	xB = m.G1
	UV = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[130])))
	UW = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[24])))
	UX = m.Env.PyDict_SetItem(m, aG, UV, UW)
	a = m.M
	if UX < xA {
		dH = xA
		goto G
	}
	xC = 0
	xD = m.G1
	UY = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[115])))
	UZ = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[139])))
	U0 = m.Env.PyDict_SetItem(m, aG, UY, UZ)
	a = m.M
	if U0 < xC {
		dH = xC
		goto G
	}
	i0 = 0
	eq = m.G1
	U1 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[161])))
	U2 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[45])))
	U3 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[1])))
	U4 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[162])))
	bf = Fn1385(m, eq+787792, U1, i0, U2, U3, U4)
	a = m.M
	if bf == i0 {
		dH = i0
		goto G
	}
	U5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf)+68)) = aW
	xE = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < xE {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = xE + 1
gX:
	*(*int32)(unsafe.Add(a, uint32(bf)+76)) = aG
	xF = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < xF {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = xF + 1
gY:
	xG = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < xG {
		goto c1
	}
	xH = xG + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = xH
	if xH != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
c1:
	xI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < xI {
		goto c2
	}
	xJ = xI + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = xJ
	if xJ != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
c2:
	U6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U7 = m.G16
	U8 = m.G1
	xK = *(*int32)(unsafe.Add(a, uint32(U8)+uint32(_consts[142])))
	if U6 != U7 {
		goto gZ
	}
	U9 = m.Env.PyDict_SetItem(m, f, xK, bf)
	a = m.M
	xL = U9
g0:
	xM = 0
	if xM <= xL {
		goto g1
	}
	er = 0
	g = B
	h = xM
	i = iY
	j = bf
	k = f
	l = er
	n = er
	o = er
	p = er
	q = er
	r = z
	goto b
c3:
	g = B
	h = AO
	i = iY
	j = 0
	k = f
	l = AP
	n = AQ
	o = aW
	p = AR
	q = AS
	r = z
	goto b
ah:
	gI = 0
	AO = gH
	AP = gI
	AQ = gI
	AR = gI
	AS = gI
	goto c3
G:
	jt = 0
	AO = dH
	AP = jt
	AQ = jt
	AR = jt
	AS = aG
	goto c3
gZ:
	Va = m.Env.PyObject_SetItem(m, f, xK, bf)
	a = m.M
	xL = Va
	goto g0
g1:
	xN = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < xN {
		goto c4
	}
	xO = xN + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = xO
	if xO != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
c4:
	Vb = m.G1
	Vc = *(*int32)(unsafe.Add(a, uint32(Vb)+uint32(_consts[151])))
	cC = Fn1384(m, B, Vc, z, f)
	a = m.M
	if cC == 0 {
		Bd = 276
		Be = 0
		goto cI
	}
	Vd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cC)
	a = m.M
	xP = 0
	xQ = m.G1
	Ve = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[1])))
	Vf = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[151])))
	Vg = m.Env.PyDict_SetItem(m, Ve, Vf, cC)
	a = m.M
	if !(xP <= Vg) {
		es = 0
		g = B
		h = xP
		i = 276
		j = cC
		k = f
		l = es
		n = es
		o = es
		p = es
		q = es
		r = z
		goto b
	}
	xR = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < xR {
		goto c5
	}
	xS = xR + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = xS
	if xS != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
c5:
	xT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < xT {
		goto c6
	}
	xU = xT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = xU
	if xU != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c6:
	xV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < xV {
		goto c7
	}
	xW = xV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = xW
	if xW != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
c7:
	xX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < xX {
		goto c8
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = xY
	if xY != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
c8:
	Vh = m.G1
	Vi = *(*int32)(unsafe.Add(a, uint32(Vh)+uint32(_consts[34])))
	dA = Fn1379(m, Vi)
	a = m.M
	if dA == 0 {
		d = 1
		e = 374
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dA
	ag = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if ag == 0 {
		gz = 0
		hI = 374
		hJ = gz
		hK = gz
		hL = gz
		hM = gz
		hN = dA
		goto aS
	}
	xZ = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < xZ {
		goto c9
	}
	x0 = xZ + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = x0
	if x0 != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
c9:
	x1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < x1 {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = x1 + 1
g2:
	gA = 374
	G = Fn1381(m, ag)
	a = m.M
	if G == 0 {
		gB = 0
		jV = ag
		jW = gA
		jX = gB
		jY = gB
		jZ = gB
		j0 = gB
		j1 = ag
		goto am
	}
	x2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < x2 {
		goto da
	}
	x3 = x2 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = x3
	if x3 != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
da:
	i1 = 0
	O = Fn1382(m, G)
	a = m.M
	if O == i1 {
		aj = ag
		ak = i1
		al = gA
		am = G
		goto d
	}
	i2 = m.G1
	x4 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[163])))
	Vj = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[45])))
	Vk = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[164])))
	I = Fn1383(m, O, G, x4, x4, Vj, Vk)
	a = m.M
	if I == 0 {
		eX = ag
		eY = i1
		eZ = gA
		e0 = G
		e1 = O
		goto aa
	}
	if G == ag {
		goto g3
	}
	x5 = 0
	Vl = m.G1
	Vm = m.Env.PyDict_SetItemString(m, I, Vl+96764, ag)
	a = m.M
	if Vm < x5 {
		bM = ag
		bN = x5
		bO = gA
		bP = I
		bQ = G
		bR = O
		goto x
	}
g3:
	x6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < x6 {
		goto db
	}
	x7 = x6 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = x7
	if x7 != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
db:
	Vn = m.G1
	Vo = *(*int32)(unsafe.Add(a, uint32(Vn)+uint32(_consts[11])))
	aH = Fn1379(m, Vo)
	a = m.M
	if aH == 0 {
		goto dc
	}
	V = m.Env.PyDict_New(m)
	a = m.M
	if V != 0 {
		goto g4
	}
	gC = 0
	cK = 379
	cL = I
	cM = G
	cN = gC
	cO = gC
	cP = aH
	cQ = gC
	cR = gC
	cS = O
	goto I
x:
	eV = 0
	g = bM
	h = bN
	i = bO
	j = bP
	k = bQ
	l = eV
	n = eV
	o = eV
	p = eV
	q = eV
	r = bR
	goto b
dc:
	dM = 379
	dN = I
	dO = G
	dP = O
	goto B
g4:
	cD = 379
	x8 = m.G1
	Vp = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[122])))
	Vq = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[123])))
	Vr = m.Env.PyDict_SetItem(m, V, Vp, Vq)
	a = m.M
	if Vr < 0 {
		bu = V
		bv = cD
		bw = I
		bx = G
		by = aH
		bz = O
		goto u
	}
	x9 = m.G1
	Vs = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[124])))
	Vt = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[112])))
	Vu = m.Env.PyDict_SetItem(m, V, Vs, Vt)
	a = m.M
	if Vu < 0 {
		bu = V
		bv = cD
		bw = I
		bx = G
		by = aH
		bz = O
		goto u
	}
	ya = m.G1
	Vv = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[125])))
	Vw = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[112])))
	Vx = m.Env.PyDict_SetItem(m, V, Vv, Vw)
	a = m.M
	if Vx < 0 {
		bu = V
		bv = cD
		bw = I
		bx = G
		by = aH
		bz = O
		goto u
	}
	yb = m.G1
	Vy = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[107])))
	Vz = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[42])))
	VA = m.Env.PyDict_SetItem(m, V, Vy, Vz)
	a = m.M
	if VA < 0 {
		bu = V
		bv = cD
		bw = I
		bx = G
		by = aH
		bz = O
		goto u
	}
	yc = m.G1
	VB = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[130])))
	VC = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[24])))
	VD = m.Env.PyDict_SetItem(m, V, VB, VC)
	a = m.M
	if VD < 0 {
		bu = V
		bv = cD
		bw = I
		bx = G
		by = aH
		bz = O
		goto u
	}
	yd = m.G1
	VE = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[115])))
	VF = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[120])))
	VG = m.Env.PyDict_SetItem(m, V, VE, VF)
	a = m.M
	if VG < 0 {
		bu = V
		bv = cD
		bw = I
		bx = G
		by = aH
		bz = O
		goto u
	}
	et = m.G1
	VH = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[165])))
	ye = 0
	VI = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[45])))
	VJ = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[1])))
	VK = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[166])))
	bI = Fn1385(m, et+787808, VH, ye, VI, VJ, VK)
	a = m.M
	if bI == ye {
		bu = V
		bv = cD
		bw = I
		bx = G
		by = aH
		bz = O
		goto u
	}
	VL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bI)
	a = m.M
	VM = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(VM)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(bI)+64)) = i3
	yf = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < yf {
		goto g5
	}
	*(*int32)(unsafe.Add(a, uint32(i3))) = yf + 1
g5:
	*(*int32)(unsafe.Add(a, uint32(bI)+76)) = V
	eu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eu {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = eu + 1
	if eu == 1073741823 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = eu
	if eu != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bI
	cE = Fn1380(m, aH, c+52, -2147483647)
	a = m.M
	yg = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < yg {
		goto dd
	}
	yh = yg + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = yh
	if yh != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
dd:
	yi = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < yi {
		goto de
	}
	yj = yi + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = yj
	if yj != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
de:
	if cE == 0 {
		goto dc
	}
	VN = *(*int32)(unsafe.Add(a, uint32(I)+4))
	VO = m.G16
	VP = m.G1
	yk = *(*int32)(unsafe.Add(a, uint32(VP)+uint32(_consts[167])))
	if VN != VO {
		goto g6
	}
	VQ = m.Env.PyDict_SetItem(m, I, yk, cE)
	a = m.M
	yl = VQ
g7:
	ym = 0
	if ym <= yl {
		goto g8
	}
	jm = cE
	jn = 379
	jo = I
	jp = G
	jq = ym
	jr = O
df:
	js = 0
	fy = jm
	fz = jn
	fA = jo
	fB = jp
	fC = js
	fD = jq
	fE = js
	fF = js
	fG = jr
	goto J
g6:
	VR = m.Env.PyObject_SetItem(m, I, yk, cE)
	a = m.M
	yl = VR
	goto g7
g8:
	yn = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < yn {
		goto dg
	}
	yo = yn + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = yo
	if yo != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
dg:
	VS = m.G1
	VT = *(*int32)(unsafe.Add(a, uint32(VS)+uint32(_consts[163])))
	cF = Fn1384(m, O, VT, G, I)
	a = m.M
	if cF == 0 {
		dM = 374
		dN = I
		dO = G
		dP = O
		goto B
	}
	VU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cF)
	a = m.M
	yp = 0
	yq = m.G1
	VV = *(*int32)(unsafe.Add(a, uint32(yq)+uint32(_consts[1])))
	VW = *(*int32)(unsafe.Add(a, uint32(yq)+uint32(_consts[163])))
	VX = m.Env.PyDict_SetItem(m, VV, VW, cF)
	a = m.M
	if !(yp <= VX) {
		jm = cF
		jn = 374
		jo = I
		jp = G
		jq = yp
		jr = O
		goto df
	}
	yr = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < yr {
		goto dh
	}
	ys = yr + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = ys
	if ys != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
dh:
	yt = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < yt {
		goto di
	}
	yu = yt + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = yu
	if yu != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
di:
	yv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < yv {
		goto dj
	}
	yw = yv + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = yw
	if yw != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
dj:
	yx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < yx {
		goto dk
	}
	yy = yx + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = yy
	if yy != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
dk:
	VY = m.G1
	VZ = *(*int32)(unsafe.Add(a, uint32(VY)+uint32(_consts[163])))
	dB = Fn1379(m, VZ)
	a = m.M
	if dB == 0 {
		d = 1
		e = 417
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dB
	yz = 417
	ah = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if ah == 0 {
		fl = yz
		fm = 0
		fn = dB
		goto L
	}
	yA = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < yA {
		goto dl
	}
	yB = yA + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = yB
	if yB != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
dl:
	yC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < yC {
		goto g9
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = yC + 1
g9:
	K = Fn1381(m, ah)
	a = m.M
	if K == 0 {
		dM = yz
		dN = 0
		dO = ah
		dP = ah
		goto B
	}
	yD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < yD {
		goto dm
	}
	yE = yD + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = yE
	if yE != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
dm:
	Z = Fn1382(m, K)
	a = m.M
	if Z == 0 {
		gD = 0
		cT = 417
		cU = K
		cV = gD
		cW = gD
		cX = gD
		cY = gD
		cZ = ah
		goto H
	}
	i4 = m.G1
	yF = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[168])))
	V0 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[45])))
	V1 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[169])))
	P = Fn1383(m, Z, K, yF, yF, V0, V1)
	a = m.M
	if P == 0 {
		dM = 417
		dN = K
		dO = Z
		dP = ah
		goto B
	}
	if K == ah {
		goto ha
	}
	yG = 0
	V2 = m.G1
	V3 = m.Env.PyDict_SetItemString(m, P, V2+96764, ah)
	a = m.M
	if !(yG <= V3) {
		jm = P
		jn = 417
		jo = K
		jp = Z
		jq = yG
		jr = ah
		goto df
	}
ha:
	yH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < yH {
		goto dn
	}
	yI = yH + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = yI
	if yI != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
dn:
	bq = 420
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		AN = bq
		goto do
	}
	yJ = 0
	yK = m.G1
	V4 = *(*int32)(unsafe.Add(a, uint32(yK)+uint32(_consts[122])))
	V5 = *(*int32)(unsafe.Add(a, uint32(yK)+uint32(_consts[123])))
	V6 = m.Env.PyDict_SetItem(m, W, V4, V5)
	a = m.M
	if V6 < yJ {
		bM = P
		bN = yJ
		bO = bq
		bP = K
		bQ = Z
		bR = W
		goto x
	}
	yL = 0
	yM = m.G1
	V7 = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[124])))
	V8 = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[112])))
	V9 = m.Env.PyDict_SetItem(m, W, V7, V8)
	a = m.M
	if V9 < yL {
		bM = P
		bN = yL
		bO = bq
		bP = K
		bQ = Z
		bR = W
		goto x
	}
	yN = 0
	yO = m.G1
	Wa = *(*int32)(unsafe.Add(a, uint32(yO)+uint32(_consts[125])))
	Wb = *(*int32)(unsafe.Add(a, uint32(yO)+uint32(_consts[112])))
	Wc = m.Env.PyDict_SetItem(m, W, Wa, Wb)
	a = m.M
	if Wc < yN {
		bM = P
		bN = yN
		bO = bq
		bP = K
		bQ = Z
		bR = W
		goto x
	}
	yP = 0
	yQ = m.G1
	Wd = *(*int32)(unsafe.Add(a, uint32(yQ)+uint32(_consts[107])))
	We = *(*int32)(unsafe.Add(a, uint32(yQ)+uint32(_consts[42])))
	Wf = m.Env.PyDict_SetItem(m, W, Wd, We)
	a = m.M
	if Wf < yP {
		bM = P
		bN = yP
		bO = bq
		bP = K
		bQ = Z
		bR = W
		goto x
	}
	yR = 0
	yS = m.G1
	Wg = *(*int32)(unsafe.Add(a, uint32(yS)+uint32(_consts[130])))
	Wh = *(*int32)(unsafe.Add(a, uint32(yS)+uint32(_consts[24])))
	Wi = m.Env.PyDict_SetItem(m, W, Wg, Wh)
	a = m.M
	if Wi < yR {
		bM = P
		bN = yR
		bO = bq
		bP = K
		bQ = Z
		bR = W
		goto x
	}
	yT = 0
	yU = m.G1
	Wj = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[115])))
	Wk = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[120])))
	Wl = m.Env.PyDict_SetItem(m, W, Wj, Wk)
	a = m.M
	if Wl < yT {
		bM = P
		bN = yT
		bO = bq
		bP = K
		bQ = Z
		bR = W
		goto x
	}
	i5 = 0
	ev = m.G1
	Wm = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[170])))
	Wn = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[45])))
	Wo = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[1])))
	Wp = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[171])))
	bg = Fn1385(m, ev+787824, Wm, i5, Wn, Wo, Wp)
	a = m.M
	if bg == i5 {
		bM = P
		bN = i5
		bO = bq
		bP = K
		bQ = Z
		bR = W
		goto x
	}
	Wq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bg)
	a = m.M
	Wr = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(Wr)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(bg)+64)) = i6
	yV = *(*int32)(unsafe.Add(a, uint32(i6)))
	if 1073741823 < yV {
		goto hb
	}
	*(*int32)(unsafe.Add(a, uint32(i6))) = yV + 1
hb:
	*(*int32)(unsafe.Add(a, uint32(bg)+76)) = W
	ew = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ew {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ew + 1
	if ew == 1073741823 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ew
	if ew != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aB:
	Ws = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Wt = m.G16
	Wu = m.G1
	yW = *(*int32)(unsafe.Add(a, uint32(Wu)+uint32(_consts[167])))
	if Ws != Wt {
		goto hc
	}
	Wv = m.Env.PyDict_SetItem(m, P, yW, bg)
	a = m.M
	yX = Wv
hd:
	yY = 0
	if yY <= yX {
		goto he
	}
	ex = 0
	g = P
	h = ex
	i = bq
	j = K
	k = Z
	l = ex
	n = ex
	o = bg
	p = ex
	q = ex
	r = yY
	goto b
do:
	eU = 0
	fy = P
	fz = AN
	fA = K
	fB = Z
	fC = eU
	fD = eU
	fE = eU
	fF = eU
	fG = eU
	goto J
hc:
	Ww = m.Env.PyObject_SetItem(m, P, yW, bg)
	a = m.M
	yX = Ww
	goto hd
he:
	yZ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < yZ {
		goto dp
	}
	y0 = yZ + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = y0
	if y0 != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
dp:
	y1 = 417
	Wx = m.G1
	Wy = *(*int32)(unsafe.Add(a, uint32(Wx)+uint32(_consts[168])))
	cG = Fn1384(m, Z, Wy, K, P)
	a = m.M
	if cG == 0 {
		AN = y1
		goto do
	}
	Wz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cG)
	a = m.M
	y2 = 0
	y3 = m.G1
	WA = *(*int32)(unsafe.Add(a, uint32(y3)+uint32(_consts[1])))
	WB = *(*int32)(unsafe.Add(a, uint32(y3)+uint32(_consts[168])))
	WC = m.Env.PyDict_SetItem(m, WA, WB, cG)
	a = m.M
	if !(y2 <= WC) {
		ey = 0
		g = P
		h = ey
		i = y1
		j = K
		k = Z
		l = ey
		n = ey
		o = cG
		p = ey
		q = ey
		r = y2
		goto b
	}
	y4 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < y4 {
		goto dq
	}
	y5 = y4 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = y5
	if y5 != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
dq:
	y6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < y6 {
		goto dr
	}
	y7 = y6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = y7
	if y7 != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
dr:
	y8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < y8 {
		goto ds
	}
	y9 = y8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = y9
	if y9 != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ds:
	za = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < za {
		goto dt
	}
	zb = za + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = zb
	if zb != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
dt:
	WD = m.G1
	WE = *(*int32)(unsafe.Add(a, uint32(WD)+uint32(_consts[163])))
	dC = Fn1379(m, WE)
	a = m.M
	if dC == 0 {
		d = 1
		e = 432
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dC
	ai = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if ai != 0 {
		goto hf
	}
	jd = 432
	je = dC
	jf = 0
du:
	gF = 0
	cT = jd
	cU = je
	cV = gF
	cW = jf
	cX = gF
	cY = gF
	cZ = gF
	goto H
aC:
	eT = 0
	g = aI
	h = eT
	i = jj
	j = bh
	k = jk
	l = eT
	n = eT
	o = aQ
	p = eT
	q = eT
	r = jl
	goto b
z:
	jj = 433
	jk = aJ
	jl = cI
	goto aC
O:
	AM = 0
	Cm = eQ
	Cn = eR
	Co = AM
	Cp = eS
	Cq = AM
	goto aW
aD:
	gG = 0
	jV = jg
	jW = jh
	jX = gG
	jY = gG
	jZ = gG
	j0 = gG
	j1 = ji
	goto am
dv:
	eP = 0
	fd = AJ
	fe = AK
	ff = AL
	fg = eP
	fh = eP
	fi = eP
	fj = eP
	fk = eP
	goto M
hf:
	zc = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < zc {
		goto dw
	}
	zd = zc + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = zd
	if zd != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
dw:
	ze = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ze {
		goto hg
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ze + 1
hg:
	aI = Fn1381(m, ai)
	a = m.M
	if aI == 0 {
		dM = 432
		dN = ai
		dO = ai
		dP = 0
		goto B
	}
	zf = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < zf {
		goto dx
	}
	zg = zf + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = zg
	if zg != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
dx:
	ez = 432
	bh = Fn1382(m, aI)
	a = m.M
	if bh == 0 {
		aY = aI
		aZ = ez
		a0 = ai
		a1 = 0
		goto m
	}
	zh = 0
	zi = m.G1
	zj = *(*int32)(unsafe.Add(a, uint32(zi)+uint32(_consts[172])))
	WF = *(*int32)(unsafe.Add(a, uint32(zi)+uint32(_consts[45])))
	aQ = Fn1383(m, bh, aI, zj, zj, WF, zh)
	a = m.M
	if aQ == 0 {
		gE = 0
		fy = aI
		fz = ez
		fA = bh
		fB = ai
		fC = gE
		fD = gE
		fE = gE
		fF = gE
		fG = zh
		goto J
	}
	if aI == ai {
		goto hh
	}
	zk = 0
	WG = m.G1
	WH = m.Env.PyDict_SetItemString(m, aQ, WG+96764, ai)
	a = m.M
	if WH < zk {
		jj = ez
		jk = ai
		jl = zk
		goto aC
	}
hh:
	zl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < zl {
		goto dy
	}
	zm = zl + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = zm
	if zm != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
dy:
	aJ = m.Env.PyDict_New(m)
	a = m.M
	if aJ != 0 {
		goto hi
	}
	zF = 433
	zG = 0
hj:
	dD = 0
	g = aI
	h = dD
	i = zF
	j = bh
	k = dD
	l = dD
	n = zG
	o = aQ
	p = dD
	q = dD
	r = dD
	goto b
hk:
	Xd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cH)
	a = m.M
	zH = 0
	zI = m.G1
	Xe = *(*int32)(unsafe.Add(a, uint32(zI)+uint32(_consts[1])))
	Xf = *(*int32)(unsafe.Add(a, uint32(zI)+uint32(_consts[172])))
	Xg = m.Env.PyDict_SetItem(m, Xe, Xf, cH)
	a = m.M
	if Xg < zH {
		jj = ez
		jk = zH
		jl = cH
		goto aC
	}
	zJ = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < zJ {
		goto dz
	}
	zK = zJ + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = zK
	if zK != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
dz:
	zL = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < zL {
		goto dA
	}
	zM = zL + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = zM
	if zM != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
dA:
	zN = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < zN {
		goto dB
	}
	zO = zN + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = zO
	if zO != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
dB:
	zP = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < zP {
		goto dC
	}
	zQ = zP + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = zQ
	if zQ != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
dC:
	zR = 456
	Xh = m.G1
	Xi = *(*int32)(unsafe.Add(a, uint32(Xh)+uint32(_consts[36])))
	eD = Fn1379(m, Xi)
	a = m.M
	if eD != 0 {
		goto hl
	}
	d = 1
	e = zR
	goto a
hi:
	zn = 0
	zo = m.G1
	WI = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[122])))
	WJ = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[123])))
	WK = m.Env.PyDict_SetItem(m, aJ, WI, WJ)
	a = m.M
	if WK < zn {
		cI = zn
		goto z
	}
	zp = 0
	zq = m.G1
	WL = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[124])))
	WM = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[112])))
	WN = m.Env.PyDict_SetItem(m, aJ, WL, WM)
	a = m.M
	if WN < zp {
		cI = zp
		goto z
	}
	zr = 0
	zs = m.G1
	WO = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[125])))
	WP = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[112])))
	WQ = m.Env.PyDict_SetItem(m, aJ, WO, WP)
	a = m.M
	if WQ < zr {
		cI = zr
		goto z
	}
	zt = 0
	zu = m.G1
	WR = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[107])))
	WS = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[42])))
	WT = m.Env.PyDict_SetItem(m, aJ, WR, WS)
	a = m.M
	if WT < zt {
		cI = zt
		goto z
	}
	zv = 0
	zw = m.G1
	WU = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[130])))
	WV = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[24])))
	WW = m.Env.PyDict_SetItem(m, aJ, WU, WV)
	a = m.M
	if WW < zv {
		cI = zv
		goto z
	}
	zx = 0
	zy = m.G1
	WX = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[115])))
	WY = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[120])))
	WZ = m.Env.PyDict_SetItem(m, aJ, WX, WY)
	a = m.M
	if WZ < zx {
		cI = zx
		goto z
	}
	i7 = 0
	eA = m.G1
	W0 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[173])))
	W1 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[45])))
	W2 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[1])))
	W3 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[174])))
	bi = Fn1385(m, eA+787840, W0, i7, W1, W2, W3)
	a = m.M
	if bi == i7 {
		cI = i7
		goto z
	}
	W4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	W5 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(W5)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(bi)+64)) = i8
	zz = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < zz {
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(i8))) = zz + 1
hm:
	*(*int32)(unsafe.Add(a, uint32(bi)+76)) = aJ
	eB = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eB {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eB + 1
	if eB == 1073741823 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eB
	if eB != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aE:
	W6 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	W7 = m.G16
	W8 = m.G1
	zA = *(*int32)(unsafe.Add(a, uint32(W8)+uint32(_consts[167])))
	if W6 != W7 {
		goto hn
	}
	W9 = m.Env.PyDict_SetItem(m, aQ, zA, bi)
	a = m.M
	zB = W9
ho:
	zC = 0
	if zC <= zB {
		goto hp
	}
	eC = 0
	g = aI
	h = eC
	i = 433
	j = bh
	k = zC
	l = eC
	n = eC
	o = aQ
	p = eC
	q = eC
	r = bi
	goto b
hn:
	Xa = m.Env.PyObject_SetItem(m, aQ, zA, bi)
	a = m.M
	zB = Xa
	goto ho
hp:
	zD = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < zD {
		goto dD
	}
	zE = zD + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = zE
	if zE != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
dD:
	Xb = m.G1
	Xc = *(*int32)(unsafe.Add(a, uint32(Xb)+uint32(_consts[172])))
	cH = Fn1384(m, bh, Xc, aI, aQ)
	a = m.M
	if cH != 0 {
		goto hk
	}
	zF = ez
	zG = 0
	goto hj
hl:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	dE = Fn1380(m, eD, c+52, -2147483648)
	a = m.M
	zS = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < zS {
		goto dE
	}
	zT = zS + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = zT
	if zT != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
dE:
	if dE == 0 {
		d = 1
		e = zR
		goto a
	}
	zU = 0
	zV = m.G1
	Xj = *(*int32)(unsafe.Add(a, uint32(zV)+uint32(_consts[1])))
	Xk = *(*int32)(unsafe.Add(a, uint32(zV)+uint32(_consts[175])))
	Xl = m.Env.PyDict_SetItem(m, Xj, Xk, dE)
	a = m.M
	if !(zU <= Xl) {
		eQ = dE
		eR = 456
		eS = zU
		goto O
	}
	zW = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < zW {
		goto dF
	}
	zX = zW + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = zX
	if zX != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
dF:
	zY = m.G1
	Xm = *(*int32)(unsafe.Add(a, uint32(zY)+uint32(_consts[1])))
	Xn = *(*int32)(unsafe.Add(a, uint32(zY)+uint32(_consts[176])))
	Xo = m.G5
	Xp = m.Env.PyDict_SetItem(m, Xm, Xn, Xo)
	a = m.M
	if !(0 <= Xp) {
		d = 1
		e = 457
		goto a
	}
	zZ = 458
	Xq = m.G1
	Xr = *(*int32)(unsafe.Add(a, uint32(Xq)+uint32(_consts[172])))
	eE = Fn1379(m, Xr)
	a = m.M
	if eE == 0 {
		d = 1
		e = zZ
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	dF = Fn1380(m, eE, c+52, -2147483648)
	a = m.M
	z0 = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < z0 {
		goto dG
	}
	z1 = z0 + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = z1
	if z1 != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
dG:
	if dF == 0 {
		d = 1
		e = zZ
		goto a
	}
	z2 = 0
	z3 = m.G1
	Xs = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[1])))
	Xt = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[177])))
	Xu = m.Env.PyDict_SetItem(m, Xs, Xt, dF)
	a = m.M
	if !(z2 <= Xu) {
		eQ = dF
		eR = 458
		eS = z2
		goto O
	}
	z4 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < z4 {
		goto dH
	}
	z5 = z4 + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = z5
	if z5 != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
dH:
	br = m.Env.PyDict_New(m)
	a = m.M
	if br == 0 {
		d = 1
		e = 461
		goto a
	}
	z6 = 0
	z7 = 461
	z8 = m.G1
	Xv = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[115])))
	Xw = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[163])))
	Xx = m.Env.PyDict_SetItem(m, br, Xv, Xw)
	a = m.M
	if Xx < z6 {
		jg = br
		jh = z7
		ji = z6
		goto aD
	}
	i9 = 0
	eF = m.G1
	Xy = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[178])))
	Xz = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[45])))
	XA = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[1])))
	XB = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[179])))
	bJ = Fn1385(m, eF+787856, Xy, i9, Xz, XA, XB)
	a = m.M
	if bJ == i9 {
		AJ = br
		AK = z7
		AL = i9
		goto dv
	}
	XC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bJ)+76)) = br
	eG = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < eG {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = eG + 1
	if eG == 1073741823 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = eG
	if eG != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aF:
	z9 = 0
	Aa = m.G1
	XD = *(*int32)(unsafe.Add(a, uint32(Aa)+uint32(_consts[1])))
	XE = *(*int32)(unsafe.Add(a, uint32(Aa)+uint32(_consts[178])))
	XF = m.Env.PyDict_SetItem(m, XD, XE, bJ)
	a = m.M
	if !(z9 <= XF) {
		jd = 461
		je = bJ
		jf = z9
		goto du
	}
	Ab = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < Ab {
		goto dI
	}
	Ac = Ab + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = Ac
	if Ac != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
dI:
	bj = m.Env.PyDict_New(m)
	a = m.M
	if bj == 0 {
		d = 1
		e = 477
		goto a
	}
	Ad = m.G1
	XG = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[180])))
	XH = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[163])))
	XI = m.Env.PyDict_SetItem(m, bj, XG, XH)
	a = m.M
	if XI < 0 {
		goto ai
	}
	Ae = m.G1
	XJ = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[181])))
	XK = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[139])))
	XL = m.Env.PyDict_SetItem(m, bj, XJ, XK)
	a = m.M
	if XL < 0 {
		goto ai
	}
	Af = m.G1
	XM = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[115])))
	XN = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[116])))
	XO = m.Env.PyDict_SetItem(m, bj, XM, XN)
	a = m.M
	if XO < 0 {
		goto ai
	}
	eH = m.G1
	XP = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[182])))
	Ag = 0
	XQ = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[45])))
	XR = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[1])))
	XS = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[183])))
	bK = Fn1385(m, eH+787872, XP, Ag, XQ, XR, XS)
	a = m.M
	if bK == Ag {
		goto ai
	}
	XT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+76)) = bj
	eI = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eI {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = eI + 1
	if eI == 1073741823 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = eI
	if eI != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aG:
	Ah = 0
	Ai = m.G1
	XU = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[1])))
	XV = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[182])))
	XW = m.Env.PyDict_SetItem(m, XU, XV, bK)
	a = m.M
	if Ah <= XW {
		goto hq
	}
	eQ = bK
	eR = 477
	eS = Ah
	goto O
ai:
	eO = 0
	cT = 477
	cU = bj
	cV = eO
	cW = eO
	cX = eO
	cY = eO
	cZ = eO
	goto H
hq:
	Aj = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < Aj {
		goto dJ
	}
	Ak = Aj + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = Ak
	if Ak != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
dJ:
	aX = m.Env.PyDict_New(m)
	a = m.M
	if aX == 0 {
		d = 1
		e = 488
		goto a
	}
	Al = 0
	ja = 488
	Am = m.G1
	XX = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[180])))
	XY = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[163])))
	XZ = m.Env.PyDict_SetItem(m, aX, XX, XY)
	a = m.M
	if XZ < Al {
		jg = aX
		jh = ja
		ji = Al
		goto aD
	}
	An = 0
	Ao = m.G1
	X0 = *(*int32)(unsafe.Add(a, uint32(Ao)+uint32(_consts[115])))
	X1 = *(*int32)(unsafe.Add(a, uint32(Ao)+uint32(_consts[116])))
	X2 = m.Env.PyDict_SetItem(m, aX, X0, X1)
	a = m.M
	if X2 < An {
		jg = aX
		jh = ja
		ji = An
		goto aD
	}
	jb = 0
	eJ = m.G1
	X3 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[184])))
	X4 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[45])))
	X5 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[1])))
	X6 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[185])))
	bL = Fn1385(m, eJ+787888, X3, jb, X4, X5, X6)
	a = m.M
	if bL == jb {
		AJ = aX
		AK = ja
		AL = jb
		goto dv
	}
	X7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+76)) = aX
	eK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eK {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = eK + 1
	if eK == 1073741823 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = eK
	if eK != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aH:
	Ap = 0
	Aq = m.G1
	X8 = *(*int32)(unsafe.Add(a, uint32(Aq)+uint32(_consts[1])))
	X9 = *(*int32)(unsafe.Add(a, uint32(Aq)+uint32(_consts[184])))
	Ya = m.Env.PyDict_SetItem(m, X8, X9, bL)
	a = m.M
	if !(Ap <= Ya) {
		jd = 488
		je = bL
		jf = Ap
		goto du
	}
	Ar = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < Ar {
		goto dK
	}
	As = Ar + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = As
	if As != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
dK:
	aK = m.Env.PyDict_New(m)
	a = m.M
	if aK == 0 {
		d = 1
		e = 497
		goto a
	}
	At = m.G1
	Yb = *(*int32)(unsafe.Add(a, uint32(At)+uint32(_consts[122])))
	Yc = *(*int32)(unsafe.Add(a, uint32(At)+uint32(_consts[123])))
	Yd = m.Env.PyDict_SetItem(m, aK, Yb, Yc)
	a = m.M
	if Yd < 0 {
		goto A
	}
	Au = m.G1
	Ye = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[124])))
	Yf = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[112])))
	Yg = m.Env.PyDict_SetItem(m, aK, Ye, Yf)
	a = m.M
	if Yg < 0 {
		goto A
	}
	Av = m.G1
	Yh = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[180])))
	Yi = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[186])))
	Yj = m.Env.PyDict_SetItem(m, aK, Yh, Yi)
	a = m.M
	if Yj < 0 {
		goto A
	}
	Aw = m.G1
	Yk = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[125])))
	Yl = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[112])))
	Ym = m.Env.PyDict_SetItem(m, aK, Yk, Yl)
	a = m.M
	if Ym < 0 {
		goto A
	}
	Ax = m.G1
	Yn = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[107])))
	Yo = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[42])))
	Yp = m.Env.PyDict_SetItem(m, aK, Yn, Yo)
	a = m.M
	if Yp < 0 {
		goto A
	}
	Ay = m.G1
	Yq = *(*int32)(unsafe.Add(a, uint32(Ay)+uint32(_consts[115])))
	Yr = *(*int32)(unsafe.Add(a, uint32(Ay)+uint32(_consts[120])))
	Ys = m.Env.PyDict_SetItem(m, aK, Yq, Yr)
	a = m.M
	if Ys < 0 {
		goto A
	}
	eL = m.G1
	Yt = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[167])))
	Az = 0
	Yu = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[45])))
	Yv = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[1])))
	Yw = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[187])))
	bs = Fn1385(m, eL+787904, Yt, Az, Yu, Yv, Yw)
	a = m.M
	if bs == Az {
		goto A
	}
	Yx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	Yy = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(Yy)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(bs)+64)) = jc
	AA = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < AA {
		goto hr
	}
	*(*int32)(unsafe.Add(a, uint32(jc))) = AA + 1
hr:
	*(*int32)(unsafe.Add(a, uint32(bs)+76)) = aK
	eM = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eM {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = eM + 1
	if eM == 1073741823 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = eM
	if eM != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aI:
	AB = 0
	AC = m.G1
	Yz = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[1])))
	YA = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[167])))
	YB = m.Env.PyDict_SetItem(m, Yz, YA, bs)
	a = m.M
	if AB <= YB {
		goto hs
	}
	eQ = bs
	eR = 497
	eS = AB
	goto O
A:
	eN = 0
	cT = 497
	cU = aK
	cV = eN
	cW = eN
	cX = eN
	cY = eN
	cZ = eN
	goto H
hs:
	AD = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < AD {
		goto dL
	}
	AE = AD + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = AE
	if AE != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
dL:
	dG = m.Env.PyDict_New(m)
	a = m.M
	if dG == 0 {
		goto n
	}
	AF = 0
	AG = m.G1
	YC = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[1])))
	YD = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[189])))
	YE = m.Env.PyDict_SetItem(m, YC, YD, dG)
	a = m.M
	if !(AF <= YE) {
		eQ = dG
		eR = 1
		eS = AF
		goto O
	}
	AH = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < AH {
		goto t
	}
	AI = AH + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = AI
	if AI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
	goto t
dY:
	YM = m.Env.PyErr_Occurred(m)
	a = m.M
	if YM != 0 {
		goto t
	}
	YN = m.G1
	YO = m.G3
	YP = *(*int32)(unsafe.Add(a, uint32(YO)))
	m.Env.PyErr_SetString(m, YP, YN+52074)
	a = m.M
	goto t
dW:
	CX = 0
	goto dX
}
func Fn7471(m *base.Module, l0 int32) int32 {
	a := m.M
	var sp, l, sq, fu, sr, ss, st, fv, fw, dV, eq, fx, fy, fz, fA, fB int32
	var fC, er, su, sv, sw, sx, es, fD, et, fE, sy, fF, eu, sz, fG, sA int32
	var fH, fI, fJ, fK, fL, fM, fN, ev, z, cN, fO, fP, ew, sB, sC, bV int32
	var dW, bl, sD, sE, fQ, fR, sF, fS, fT, ex, cO, sG, sH, ey, dX, ez int32
	var eA, dY, dZ, eB, eC, d0, eD, sI, sJ, fU, fV, d1, sK, d2, fW, fX int32
	var sL, fY, fZ, eE, d3, f0, f1, f2, eF, eG, f3, f4, f5, f6, f7, eH int32
	var f8, sM, sN, sO, f9, bW, sP, ga, d4, sQ, gb, sR, gc, sS, gd, sT int32
	var ge, sU, cP, cQ, gf, gg, gh, gi, gj, sV, gk, sW, sX, sY, gl, cR int32
	var gm, gn, gp, gq, sZ, s0, gr, s1, s2, eI, s3, gs, s4, s5, s6, eJ int32
	var s7, s8, s9, ta, eK, tb, tc, gt, td, te, tf, tg, th, ti, tj, tk int32
	var L, tl, tm, tn, gu, bX, gv, gw, to, tp, tq, gx, gy, eL, tr, ts int32
	var bY, gz, tt, tu, tv, gA, gB, eM, tw, tx, bZ, gC, ty, tz, tA, gD int32
	var gE, eN, tB, tC, b0, gF, tD, tE, tF, gG, gH, d5, tG, tH, b1, gI int32
	var tI, tJ, tK, gJ, gK, eO, tL, tM, tN, ae, gL, gM, d6, gN, b2, gO int32
	var tO, tP, tQ, gP, gQ, b3, gR, tR, tS, tT, gS, gT, gU, gV, gW, tU int32
	var tV, bm, gX, tW, gY, b4, gZ, tX, tY, tZ, g0, g1, g2, g3, d7, t0 int32
	var b5, eP, eQ, g4, b6, t1, t2, t3, g5, g6, g7, g8, g9, d8, t4, t5 int32
	var t6, w, d9, ha, hb, hc, ay, hd, b7, he, t7, t8, t9, hf, hg, b8 int32
	var hh, ua, ub, uc, hi, hj, b9, hk, ud, ue, uf, hl, hm, ca, hn, ug int32
	var uh, ui, ho, hp, hq, hr, hs, uj, af, ht, hu, ea, hv, cb, hw, uk int32
	var ul, um, hx, hy, cc, hz, un, uo, up, hA, hB, hC, hD, eR, uq, ur int32
	var A, eS, hE, hF, cd, hG, ce, hH, us, ut, uu, hI, hJ, cf, hK, uv int32
	var uw, ux, hL, hM, cg, hN, uy, uz, uA, hO, hP, hQ, hR, eT, uB, uC int32
	var uD, ag, hS, hT, eb, hU, ch, hV, uE, uF, uG, hW, hX, ci, hY, uH int32
	var uI, uJ, hZ, h0, h1, h2, h3, uK, uL, bn, h4, uM, h5, cj, h6, uN int32
	var uO, uP, h7, h8, h9, ia, ib, uQ, uR, bo, ic, uS, id, ck, ie, uT int32
	var uU, uV, ig, ih, ii, ij, ik, uW, uX, bp, il, uY, im, cl, in, uZ int32
	var u0, u1, io, ip, iq, ir, is, u2, u3, bq, it, u4, iu, cm, iv, u5 int32
	var u6, u7, iw, ix, iy, iz, B, iA, ec, iB, u8, u9, va, iC, iD, vb int32
	var vc, vd, iE, iF, ve, vf, vg, iG, cS, vh, vi, vj, vk, az, vl, cT int32
	var iH, iI, vm, vn, vo, iJ, iK, N, iL, eU, iM, vp, vq, vr, iN, iO int32
	var vs, vt, vu, iP, cU, vv, vw, vx, vy, aA, vz, cV, iQ, iR, vA, vB int32
	var vC, iS, iT, O, iU, eV, iV, vD, vE, vF, iW, iX, vG, vH, vI, iY int32
	var cW, vJ, vK, vL, vM, aB, vN, cX, iZ, i0, vO, vP, vQ, i1, i2, P int32
	var i3, eW, i4, vR, vS, vT, i5, i6, vU, vV, vW, i7, cY, vX, vY, vZ int32
	var v0, aC, v1, cZ, i8, i9, v2, v3, v4, ja, jb, Q, jc, eX, jd, v5 int32
	var v6, v7, je, jf, v8, v9, wa, jg, c0, wb, wc, wd, we, aD, wf, c1 int32
	var jh, ji, wg, wh, wi, jj, jk, R, jl, eY, jm, wj, wk, wl, jn, jo int32
	var wm, wn, wo, jp, c2, wp, wq, wr, ws, aE, wt, c3, jq, jr, wu, wv int32
	var ww, js, jt, ju, wx, wy, c4, wz, wA, wB, wC, cn, jv, jw, jx, jy int32
	var wD, wE, wF, jz, jA, S, jB, eZ, jC, wG, wH, wI, jD, jE, wJ, wK int32
	var wL, jF, c5, wM, wN, wO, wP, aF, wQ, c6, jG, jH, wR, wS, wT, jI int32
	var jJ, T, jK, e0, jL, wU, wV, wW, jM, jN, wX, wY, wZ, jO, c7, w0 int32
	var w1, w2, w3, aG, w4, c8, jP, jQ, w5, w6, w7, jR, jS, U, jT, e1 int32
	var jU, w8, w9, xa, jV, jW, xb, xc, xd, jX, c9, xe, xf, xg, xh, aH int32
	var xi, da, jY, jZ, xj, xk, xl, j0, j1, V, j2, e2, j3, xm, xn, xo int32
	var j4, j5, xp, xq, xr, j6, db, xs, xt, xu, xv, aI, xw, dc, j7, j8 int32
	var xx, xy, xz, j9, ka, W, kb, e3, kc, xA, xB, xC, kd, ke, xD, xE int32
	var xF, kf, dd, xG, xH, xI, xJ, aJ, xK, de, kg, kh, xL, xM, xN, ki int32
	var kj, X, kk, e4, kl, xO, xP, xQ, km, kn, xR, xS, xT, ko, df, xU int32
	var xV, xW, xX, aK, xY, dg, kp, kq, xZ, x0, x1, kr, ks, Y, kt, e5 int32
	var ku, x2, x3, x4, kv, kw, x5, x6, x7, kx, dh, x8, x9, ya, yb, aL int32
	var yc, di, ky, kz, yd, ye, yf, kA, kB, Z, kC, e6, kD, yg, yh, yi int32
	var kE, kF, yj, yk, yl, kG, dj, ym, yn, yo, yp, aM, yq, dk, kH, kI int32
	var yr, ys, yt, kJ, kK, aa, kL, e7, kM, yu, yv, yw, kN, kO, yx, yy int32
	var yz, kP, dl, yA, yB, yC, yD, aN, yE, dm, kQ, kR, yF, yG, yH, kS int32
	var kT, C, kU, ed, kV, yI, yJ, yK, kW, kX, yL, yM, yN, kY, kZ, yO int32
	var yP, yQ, k0, dn, yR, yS, yT, yU, aO, yV, do, k1, k2, yW, yX, yY int32
	var k3, k4, D, k5, ee, k6, yZ, y0, y1, k7, k8, y2, y3, y4, k9, la int32
	var y5, y6, y7, lb, dp, y8, y9, za, zb, aP, zc, dq, lc, ld, zd, ze int32
	var zf, le, lf, E, lg, ef, lh, zg, zh, zi, li, lj, zj, zk, zl, lk int32
	var ll, zm, zn, zo, lm, dr, zp, zq, zr, zs, aQ, zt, ds, ln, lo, zu int32
	var zv, zw, lp, lq, F, lr, eg, ls, zx, zy, zz, lt, lu, zA, zB, zC int32
	var lv, lw, zD, zE, zF, lx, dt, zG, zH, zI, zJ, aR, zK, du, ly, lz int32
	var zL, zM, zN, lA, lB, G, lC, eh, lD, zO, zP, zQ, lE, lF, zR, zS int32
	var zT, lG, lH, zU, zV, zW, lI, dv, zX, zY, zZ, z0, aS, z1, dw, lJ int32
	var lK, z2, z3, z4, lL, lM, H, lN, ei, lO, z5, z6, z7, lP, lQ, z8 int32
	var z9, Aa, lR, lS, Ab, Ac, Ad, lT, dx, Ae, Af, Ag, Ah, aT, Ai, dy int32
	var lU, lV, Aj, Ak, Al, lW, lX, I, lY, ej, lZ, Am, An, Ao, l1, l2 int32
	var Ap, Aq, Ar, l3, l4, As, At, Au, l5, dz, Av, Aw, Ax, Ay, aU, Az int32
	var dA, l6, l7, AA, AB, AC, l8, l9, J, ma, ek, mb, AD, AE, AF, mc int32
	var md, AG, AH, AI, me, mf, AJ, AK, AL, mg, dB, AM, AN, AO, AP, aV int32
	var AQ, dC, mh, mi, AR, AS, AT, mj, mk, ab, ml, e8, mm, AU, AV, AW int32
	var mn, mo, AX, AY, AZ, mp, dD, A0, A1, A2, A3, aW, A4, dE, mq, mr int32
	var A5, A6, A7, ms, mt, K, mu, el, mv, A8, A9, Ba, mw, mx, Bb, Bc int32
	var Bd, my, mz, Be, Bf, Bg, mA, dF, Bh, Bi, Bj, Bk, aX, Bl, dG, mB int32
	var mC, Bm, Bn, Bo, mD, mE, x, mF, dH, mG, Bp, Bq, Br, mH, mI, Bs int32
	var Bt, Bu, mJ, mK, Bv, Bw, Bx, mL, mM, By, Bz, BA, mN, dI, BB, BC int32
	var BD, BE, ah, BF, BG, e9, mO, dJ, mP, mQ, BH, BI, BJ, mR, mS, y int32
	var mT, dK, mU, BK, BL, BM, mV, mW, BN, BO, BP, mX, mY, BQ, BR, BS int32
	var mZ, m0, BT, BU, BV, m1, dL, BW, BX, BY, BZ, aY, B0, dM, m2, m3 int32
	var B1, B2, B3, m4, m5, k, m6, dN, m7, B4, m8, m9, B5, na, nb, B6 int32
	var nc, nd, B7, fa, ne, B8, B9, Ca, aZ, Cb, nf, Cc, ng, Cd, Ce, ai int32
	var nh, ni, Cf, nj, Cg, nk, Ch, Ci, br, nl, nm, nn, no, Cj, Ck, np int32
	var nq, Cl, Cm, a0, Cn, nr, Co, ns, Cp, Cq, aj, nt, nu, Cr, nv, Cs int32
	var nw, Ct, Cu, bs, nx, ny, nz, Cv, Cw, nA, nB, nC, nD, nE, Cx, fb int32
	var nF, Cy, Cz, CA, a1, CB, nG, CC, nH, CD, CE, ak, nI, nJ, CF, nK int32
	var CG, nL, CH, CI, bt, nM, nN, nO, CJ, CK, nP, nQ, fc, nR, CL, CM int32
	var CN, a2, CO, nS, CP, nT, CQ, CR, al, nU, nV, CS, nW, CT, nX, CU int32
	var CV, bu, nY, nZ, n0, CW, CX, n1, n2, fd, n3, CY, CZ, C0, a3, C1 int32
	var n4, C2, n5, C3, C4, am, n6, n7, C5, n8, C6, n9, C7, C8, bv, oa int32
	var ob, oc, od, C9, Da, oe, of, Db, Dc, a4, Dd, og, De, oh, Df, Dg int32
	var an, oi, oj, Dh, ok, Di, ol, Dj, Dk, bw, om, on, oo, Dl, Dm, op int32
	var oq, Dn, Do, a5, Dp, or, Dq, os, Dr, Ds, ao, ot, ou, Dt, Du, a6 int32
	var Dv, ov, Dw, ow, Dx, Dy, bx, ox, oy, Dz, oz, oA, oB, oC, oD, DA int32
	var DB, a7, DC, oE, DD, oF, DE, DF, ap, oG, oH, oI, DG, DH, a8, DI int32
	var oJ, DJ, oK, DK, DL, by, oL, oM, DM, oN, oO, oP, oQ, fe, oR, DN int32
	var DO, DP, oS, oT, DQ, DR, a9, DS, oU, DT, oV, DU, DV, bz, oW, oX int32
	var em, DW, DX, DY, oY, oZ, o0, DZ, D0, aq, en, D1, D2, ba, D3, o1 int32
	var D4, o2, D5, D6, ar, o3, o4, D7, o5, D8, o6, D9, Ea, bA, o7, o8 int32
	var o9, Eb, Ec, pa, pb, pc, pd, Ed, Ee, co, pe, pf, Ef, pg, ph, ac int32
	var pi, ff, pj, Eg, Eh, Ei, pk, pl, Ej, Ek, El, pm, dO, Em, En, Eo int32
	var Ep, bb, Eq, dP, pn, po, Er, Es, Et, pp, pq, ad, pr, fg, ps, Eu int32
	var Ev, Ew, pt, pu, Ex, Ey, Ez, pv, dQ, EA, EB, EC, ED, bc, EE, dR int32
	var fh, pw, EF, EG, EH, px, py, s, EI, EJ, cp, pz, as, EK, EL, EM int32
	var pA, pB, EN, EO, cq, pC, EP, EQ, ER, pD, pE, ES, ET, cr, pF, EU int32
	var EV, EW, pG, pH, EX, EY, cs, pI, EZ, E0, E1, pJ, pK, E2, E3, ct int32
	var pL, E4, E5, E6, pM, pN, E7, E8, cu, pO, E9, Fa, Fb, pP, pQ, Fc int32
	var Fd, cv, pR, Fe, Ff, Fg, pS, pT, Fh, Fi, cw, pU, Fj, Fk, Fl, pV int32
	var pW, Fm, Fn, cx, pX, Fo, Fp, Fq, pY, pZ, fi, p0, Fr, Fs, Ft, p1 int32
	var p2, Fu, Fv, bB, Fw, Fx, cy, bC, p3, p4, p5, p6, Fy, Fz, cz, bD int32
	var p7, p8, p9, qa, FA, FB, cA, bE, qb, qc, qd, qe, FC, FD, cB, bF int32
	var qf, qg, qh, qi, FE, FF, cC, cD, qj, qk, ql, qm, fj, qn, FG, FH int32
	var FI, qo, qp, t, FJ, FK, bG, bH, FL, FM, cE, FN, qq, qr, qs, qt int32
	var qu, FO, FP, bI, FQ, FR, cF, FS, qv, qw, qx, qy, FT, FU, bJ, FV int32
	var FW, cG, FX, qz, qA, qB, qC, qD, FY, FZ, bK, F0, F1, cH, F2, qE int32
	var qF, qG, qH, F3, F4, bL, F5, F6, cI, F7, qI, qJ, qK, qL, qM, F8 int32
	var F9, bM, Ga, Gb, cJ, Gc, qN, qO, qP, qQ, fk, qR, Gd, Ge, Gf, qS int32
	var qT, r, Gg, Gh, bd, Gi, qU, Gj, qV, Gk, Gl, at, qW, qX, Gm, Gn int32
	var be, Go, qY, Gp, qZ, Gq, Gr, bN, q0, q1, Gs, q2, q3, q4, q5, eo int32
	var q6, Gt, Gu, bf, Gv, q7, Gw, q8, Gx, Gy, au, q9, ra, Gz, GA, bg int32
	var GB, rb, GC, rc, GD, GE, bO, rd, re, GF, rf, rg, rh, ri, GG, GH int32
	var bh, GI, rj, GJ, rk, GK, GL, bP, rl, rm, rn, GM, GN, ro, rp, rq int32
	var rr, GO, GP, bi, GQ, rs, GR, rt, GS, GT, bQ, ru, rv, rw, fl, GU int32
	var GV, rx, ry, GW, GX, bj, GY, rz, GZ, rA, G2, G4, av, rB, rC, G5 int32
	var rD, G9, rE, Ha, Hb, bR, rF, rG, rH, Hc, Hd, rI, rJ, He, Hf, bk int32
	var Hg, rK, Hh, rL, Hi, Hj, aw, rM, rN, Hk, rO, Hl, rP, Hm, Hn, bS int32
	var rQ, rR, Ho, Hp, rS, rT, rU, rV, Hq, Hr, Hs, rW, rX, cK, rY, rZ int32
	var Ht, Hu, Hv, r0, r1, r2, r3, r4, r5, r6, cL, cM, r7, fm, fn, u int32
	var v, r8, c, b, d, e, r9, sa, fo, n, o, p, q, sb, sc, dS int32
	var dT, dU, f, g, h, sd, se, bT, bU, sf, sg, sh, Hw, Hx, Hy, fp int32
	var fq, si, sj, i, j, Hz, sk, HA, HB, fr, sl, ep, HC, sm, sn, HD int32
	var HE, HF, HG, ax, HH, HI, so, fs, ft int32
	var HJ, HK, HL, HM, HN, HO, HP, HQ, HR int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sy, vl, vz, vN, v1, wf, wt, wQ, w4, xi, xw, xK, xY, yc, yq, yE
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = yV, zc, zt, zK, z1, Ai, Az, AQ, A4, Bl, BF, B0, Eq, EE
	sp = m.G0
	l = sp - 256
	m.G0 = l
	sq = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[190])))
	if fu == 0 {
		goto cG
	}
	if fu != l0 {
		goto cH
	}
	fs = 0
	ft = l
Q:
	m.G0 = ft + 256
	return fs
cG:
	fv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fv {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fv + 1
cI:
	fw = m.G1
	*(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[190]))) = l0
	dV = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[191]))) = dV
	eq = 0
	if dV != 0 {
		goto cJ
	}
	i = eq
	j = 1
c:
	Hz = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(Hz)+uint32(_consts[190])))
	if sk == 0 {
		goto cK
	}
	HA = m.G1
	HB = *(*int32)(unsafe.Add(a, uint32(HA)+uint32(_consts[191])))
	if i^1|base.B2i32(HB == 0) != 0 {
		ep = sk
		goto cL
	}
	fr = m.G1
	Fn7487(m, fr+17743, j, fr+1676)
	a = m.M
	sl = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[190])))
	if sl == 0 {
		ax = l
		goto g
	}
	ep = sl
cL:
	HC = m.G1
	*(*int32)(unsafe.Add(a, uint32(HC)+uint32(_consts[190]))) = 0
	sm = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < sm {
		ax = l
		goto g
	}
	sn = sm + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = sn
	if sn != 0 {
		ax = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
	ax = l
g:
	HH = m.G1
	HI = *(*int32)(unsafe.Add(a, uint32(HH)+uint32(_consts[190])))
	if HI != 0 {
		goto cM
	}
	so = -1
cN:
	fs = so
	ft = ax
	goto Q
cH:
	sr = m.G1
	ss = m.G6
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	m.Env.PyErr_SetString(m, st, sr+119083)
	a = m.M
	fs = -1
	ft = l
	goto Q
cJ:
	fx = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < fx {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = fx + 1
cO:
	fy = m.G1
	fz = m.Env.PyImport_AddModuleRef(m, fy+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[192]))) = fz
	if fz == 0 {
		i = eq
		j = 1
		goto c
	}
	fA = m.G1
	fB = m.Env.PyImport_AddModuleRef(m, fA+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[193]))) = fB
	if fB == 0 {
		i = eq
		j = 1
		goto c
	}
	fC = 0
	er = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[190])))
	sv = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[192])))
	sw = m.Env.PyObject_SetAttrString(m, su, er+95811, sv)
	a = m.M
	if !(fC <= sw) {
		i = fC
		j = 1
		goto c
	}
	sx = m.G7
	es = *(*int32)(unsafe.Add(a, uint32(sx)))
	if es&-65536 == 51314688 {
		goto cP
	}
	fD = 16
	*(*int32)(unsafe.Add(a, uint32(l+32))) = int32(uint32(es) >> 24)
	*(*int32)(unsafe.Add(a, uint32(l+36))) = int32(uint32(es)>>(uint(fD)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = 64424509443
	et = m.G1
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = et + 17748
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = et + 54375
	fE = l + 48
	sy = m.Env.PyOS_snprintf(m, fE, int32(200), et+72655, l+fD)
	a = m.M
	fF = 1
	eu = 0
	sz = m.Env.PyErr_WarnEx(m, eu, fE, fF)
	a = m.M
	if sz < eu {
		i = eu
		j = fF
		goto c
	}
cP:
	fG = 0
	sA = m.G1
	fH = m.Env.PyTuple_New(m, fG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[194]))) = fH
	if fH == 0 {
		i = fG
		j = 1
		goto c
	}
	fI = 0
	fJ = m.G1
	fK = m.Env.PyBytes_FromStringAndSize(m, fJ+125320, fI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[195]))) = fK
	if fK == 0 {
		i = fI
		j = 1
		goto c
	}
	fL = 0
	fM = m.G1
	fN = m.Env.PyUnicode_FromStringAndSize(m, fM+125320, fL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[196]))) = fN
	if fN == 0 {
		i = fL
		j = 1
		goto c
	}
	ev = 0
	z = m.Env.PyBytes_FromStringAndSize(m, ev, int32(6884))
	a = m.M
	if z == ev {
		i = ev
		j = 1
		goto c
	}
	cN = z + 16
	fO = 0
	fP = fO
	ew = fO
cQ:
	sB = m.G1
	sC = int32(*(*uint8)(unsafe.Add(a, uint32(sB+493024+ew))))
	bV = fP
	dW = sC | 65280
	bl = ew + 1
cR:
	if dW&1 == 0 {
		goto cS
	}
	sD = m.G1
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(sD+493024+bl))))
	*(*uint8)(unsafe.Add(a, uint32(cN+bV))) = uint8(sE)
	fQ = 1
	dY = bV + fQ
	dZ = bl + fQ
cT:
	if 6884 <= uint32(dY) {
		goto cU
	}
	if dW&512 == 0 {
		fP = dY
		ew = dZ
		goto cQ
	}
	bV = dY
	dW = int32(uint32(dW) >> 1)
	bl = dZ
	goto cR
cU:
	if dZ != 3977 {
		goto cV
	}
	eB = 0
	eC = eB
	d0 = eB
	eD = eB
cW:
	sI = m.G1
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(sI+491856+d0))))
	fU = sJ & 127
	fV = 0
	d1 = m.Env.PyUnicode_DecodeUTF8(m, cN+eC, fU, fV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = d1
	if d1 == fV {
		d2 = d1
		goto R
	}
	if uint32(eD) < 53 {
		d2 = d1
		goto R
	}
	m.Env.PyUnicode_InternInPlace(m, l+48)
	a = m.M
	sK = *(*int32)(unsafe.Add(a, uint32(l)+48))
	d2 = sK
R:
	if d2 != 0 {
		goto cX
	}
	fW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fW {
		goto S
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fX
	if fX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
S:
	i = 0
	j = 1
	goto c
cS:
	fR = bl + 2
	sF = m.G1
	fS = sF + 493024 + bl
	fT = int32(*(*int8)(unsafe.Add(a, uint32(fS))))
	ex = fT & 255
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(fS+1))))
	if fT <= -1 {
		goto cY
	}
	ey = fR
	dX = cO
	ez = ex
T:
	eA = dX + 3
	if eA == 0 {
		goto cZ
	}
	base.MemoryCopy(m, cN+bV, cN+(bV-(ez+dX))+-3, eA)
cZ:
	dY = eA + bV
	dZ = ey
	goto cT
cY:
	if !(base.I32_extend8_s(cO) < 0) {
		ey = fR
		dX = cO & 31
		ez = cO<<2&384 + ex
		goto T
	}
	sG = m.G1
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(sG+493024+bl+2))))
	ey = bl + 3
	dX = sH
	ez = cO<<7&16256 + ex
	goto T
cV:
	Hw = m.G1
	Hx = m.G6
	Hy = *(*int32)(unsafe.Add(a, uint32(Hx)))
	m.Env.PyErr_SetString(m, Hy, Hw+71636)
	a = m.M
	fp = 0
	fq = 1
	si = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < si {
		i = fp
		j = fq
		goto c
	}
	sj = si + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = sj
	if sj != 0 {
		i = fp
		j = fq
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	i = fp
	j = fq
	goto c
c0:
	eE = fY
	d3 = -116
c1:
	f0 = m.G1
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(f0+492896+d3+116))))
	f2 = m.Env.PyBytes_FromStringAndSize(m, cN+eE, f1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f0+1019092+d3+1444))) = f2
	if f2 != 0 {
		goto c2
	}
	eF = 0
	eG = 1
	f3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < f3 {
		i = eF
		j = eG
		goto c
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = f4
	if f4 != 0 {
		i = eF
		j = eG
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	i = eF
	j = eG
	goto c
cX:
	sL = m.G1
	*(*int32)(unsafe.Add(a, uint32(sL+1019092+d0+292))) = d2
	fY = eC + fU
	fZ = eD + 1
	if fZ != 259 {
		eC = fY
		d0 = d0 + 4
		eD = fZ
		goto cW
	}
	goto c0
c3:
	f6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < f6 {
		goto U
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = f7
	if f7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
U:
	eH = 292
c4:
	f8 = 1
	sM = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(sM+1019092+eH)))
	sO = m.Env.PyObject_Hash(m, sN)
	a = m.M
	if sO == -1 {
		goto c5
	}
	f9 = eH + 4
	if f9 != 1444 {
		eH = f9
		goto c4
	}
	bW = 0
	sP = m.G1
	ga = m.Env.PyLong_FromLong(m, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[197]))) = ga
	if ga == bW {
		i = bW
		j = f8
		goto c
	}
	d4 = 1
	sQ = m.G1
	gb = m.Env.PyLong_FromLong(m, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[198]))) = gb
	if gb == 0 {
		i = bW
		j = d4
		goto c
	}
	sR = m.G1
	gc = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[199]))) = gc
	if gc == 0 {
		i = bW
		j = d4
		goto c
	}
	sS = m.G1
	gd = m.Env.PyLong_FromLong(m, int32(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[200]))) = gd
	if gd == 0 {
		i = bW
		j = d4
		goto c
	}
	sT = m.Env.PyErr_Occurred(m)
	a = m.M
	if sT != 0 {
		goto f
	}
	ge = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if ge == 0 {
		goto i
	}
	sU = m.G1
	cP = m.Env.PyUnicode_FromStringAndSize(m, sU+105021, int32(9))
	a = m.M
	if cP == 0 {
		goto i
	}
	cQ = m.Env.PyObject_GetItem(m, ge, cP)
	a = m.M
	gf = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < gf {
		goto V
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = gg
	if gg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
V:
	if cQ == 0 {
		goto i
	}
	gh = m.Env.PyObject_IsTrue(m, cQ)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < gi {
		goto W
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = gj
	if gj != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
W:
	if gh == -1 {
		goto i
	}
	sV = m.G1
	*(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[201]))) = gh
c6:
	sY = m.G8
	*(*int32)(unsafe.Add(a, uint32(l))) = sY
	gl = 1
	cR = m.Env.PyTuple_Pack(m, gl, l)
	a = m.M
	if cR == 0 {
		goto c7
	}
	gm = m.G1
	gn = Fn7472(m, 0, gm+877952, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[202]))) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < gp {
		gr = gn
		goto c8
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = gq
	if gq != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
c9:
	sZ = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[202])))
	gr = s0
c8:
	if gr != 0 {
		goto X
	}
c7:
	s1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if s1 == 0 {
		goto X
	}
	i = 1
	j = gl
	goto c
c2:
	f5 = d3 + 4
	if f5 != 0 {
		eE = eE + f1
		d3 = f5
		goto c1
	}
	goto c3
f:
	sh = 1
	i = sh
	j = sh
	goto c
c5:
	i = 0
	j = f8
	goto c
i:
	gk = 1
	sW = m.G1
	*(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[201]))) = gk
	sX = m.Env.PyErr_Occurred(m)
	a = m.M
	if sX == 0 {
		goto c6
	}
	i = 1
	j = gk
	goto c
X:
	s2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if s2 != 0 {
		goto f
	}
	eI = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[202])))
	gs = Fn7472(m, s3, eI+878040, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[203]))) = gs
	if gs != 0 {
		goto da
	}
	s4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if s4 != 0 {
		goto f
	}
da:
	s5 = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[204])))
	if s6 == 0 {
		goto db
	}
	eJ = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[190])))
	s8 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[205])))
	s9 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[206])))
	ta = m.Env.PyObject_SetAttr(m, s7, s8, s9)
	a = m.M
	if ta < 0 {
		goto f
	}
db:
	eK = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if eK == 0 {
		goto f
	}
	tb = m.G1
	tc = m.Env.PyDict_GetItemString(m, eK, tb+17748)
	a = m.M
	if tc != 0 {
		goto dc
	}
	gt = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[190])))
	te = m.Env.PyDict_SetItemString(m, eK, gt+17748, td)
	a = m.M
	if te < 0 {
		goto f
	}
dc:
	tf = Fn7473(m)
	a = m.M
	if tf < 0 {
		goto f
	}
	tg = Fn7474(m)
	a = m.M
	if tg < 0 {
		goto f
	}
	th = Fn7475(m)
	a = m.M
	if th < 0 {
		goto f
	}
	ti = Fn7476(m)
	a = m.M
	if ti < 0 {
		goto f
	}
	tj = Fn7477(m)
	a = m.M
	if tj < 0 {
		goto f
	}
	tk = Fn7478(m)
	a = m.M
	if tk < 0 {
		goto f
	}
	L = 1
	tl = Fn7479(m)
	a = m.M
	if !(0 <= tl) {
		i = L
		j = 1
		goto c
	}
	tm = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[207])))
	gu = 0
	bX = Fn7480(m, tn, gu, gu)
	a = m.M
	if bX == 0 {
		i = L
		j = 8
		goto c
	}
	gv = 0
	gw = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[191])))
	tp = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[208])))
	tq = m.Env.PyDict_SetItem(m, to, tp, bX)
	a = m.M
	if gv <= tq {
		goto dd
	}
	c = 8
	b = bX
	d = gv
	e = 0
a:
	r9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r9 {
		goto Y
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = sa
	if sa != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
Y:
	fo = 0
	if e == fo {
		dS = c
		dT = d
		dU = fo
		goto k
	}
	n = c
	o = d
	p = e
	q = fo
d:
	sb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < sb {
		dS = n
		dT = o
		dU = q
		goto k
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = sc
	if sc != 0 {
		dS = n
		dT = o
		dU = q
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	dS = n
	dT = o
	dU = q
k:
	if dT == 0 {
		bT = dS
		bU = dU
		goto l
	}
	f = dS
	g = dT
	h = dU
b:
	sd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < sd {
		bT = f
		bU = h
		goto l
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = se
	if se != 0 {
		bT = f
		bU = h
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bT = f
	bU = h
l:
	if bU == 0 {
		i = L
		j = bT
		goto c
	}
	sf = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < sf {
		i = L
		j = bT
		goto c
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = sg
	if sg != 0 {
		i = L
		j = bT
		goto c
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	i = L
	j = bT
	goto c
dd:
	gx = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gx {
		goto Z
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = gy
	if gy != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
Z:
	eL = 0
	tr = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[209])))
	bY = Fn7480(m, ts, eL, eL)
	a = m.M
	if bY == 0 {
		i = L
		j = 9
		goto c
	}
	gz = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[191])))
	tu = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[209])))
	tv = m.Env.PyDict_SetItem(m, tt, tu, bY)
	a = m.M
	if !(0 <= tv) {
		c = 9
		b = bY
		d = eL
		e = 0
		goto a
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gA {
		goto aa
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gB
	if gB != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aa:
	eM = 0
	tw = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[210])))
	bZ = Fn7480(m, tx, eM, eM)
	a = m.M
	if bZ == 0 {
		i = L
		j = 10
		goto c
	}
	gC = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[191])))
	tz = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[210])))
	tA = m.Env.PyDict_SetItem(m, ty, tz, bZ)
	a = m.M
	if !(0 <= tA) {
		c = 10
		b = bZ
		d = eM
		e = 0
		goto a
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gD {
		goto ab
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gE
	if gE != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
ab:
	eN = 0
	tB = m.G1
	tC = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[211])))
	b0 = Fn7480(m, tC, eN, eN)
	a = m.M
	if b0 == 0 {
		i = L
		j = 11
		goto c
	}
	gF = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[191])))
	tE = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[211])))
	tF = m.Env.PyDict_SetItem(m, tD, tE, b0)
	a = m.M
	if !(0 <= tF) {
		c = 11
		b = b0
		d = eN
		e = 0
		goto a
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gG {
		goto ac
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = gH
	if gH != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
ac:
	d5 = 0
	tG = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[212])))
	b1 = Fn7480(m, tH, d5, d5)
	a = m.M
	if b1 == 0 {
		i = L
		j = 12
		goto c
	}
	gI = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[191])))
	tJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[212])))
	tK = m.Env.PyDict_SetItem(m, tI, tJ, b1)
	a = m.M
	if !(0 <= tK) {
		c = 12
		b = b1
		d = d5
		e = 0
		goto a
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < gJ {
		goto ad
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = gK
	if gK != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
ad:
	eO = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = tL
	tM = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = tM
	tN = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[207])))
	ae = Fn7480(m, tN, l+48, 2)
	a = m.M
	if ae == 0 {
		i = L
		j = 13
		goto c
	}
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[214])))
	d6 = 13
	gN = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[213])))
	b2 = Fn7481(m, ae, gN)
	a = m.M
	if b2 == 0 {
		c = d6
		b = ae
		d = d5
		e = 0
		goto a
	}
	gO = 0
	tO = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[191])))
	tQ = m.Env.PyDict_SetItem(m, tP, gN, b2)
	a = m.M
	if tQ < gO {
		c = d6
		b = ae
		d = gO
		e = b2
		goto a
	}
	gP = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gP {
		goto ae
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = gQ
	if gQ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
ae:
	b3 = Fn7481(m, ae, gM)
	a = m.M
	if b3 == 0 {
		u = d6
		v = ae
		goto e
	}
	gR = 0
	tR = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[191])))
	tT = m.Env.PyDict_SetItem(m, tS, gM, b3)
	a = m.M
	if tT < gR {
		c = d6
		b = ae
		d = gR
		e = b3
		goto a
	}
	gS = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gS {
		goto af
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = gT
	if gT != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
af:
	gU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gU {
		goto ag
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gV
	if gV != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ag:
	gW = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = tU
	tV = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[216])))
	bm = Fn7480(m, tV, l+48, 1)
	a = m.M
	if bm != 0 {
		goto de
	}
	i = 1
	j = 14
	goto c
e:
	r8 = 0
	c = u
	b = v
	d = r8
	e = r8
	goto a
de:
	gX = 14
	tW = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[215])))
	b4 = Fn7481(m, bm, gY)
	a = m.M
	if b4 == 0 {
		u = gX
		v = bm
		goto e
	}
	gZ = 0
	tX = m.G1
	tY = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[191])))
	tZ = m.Env.PyDict_SetItem(m, tY, gY, b4)
	a = m.M
	if tZ < gZ {
		c = gX
		b = bm
		d = gZ
		e = b4
		goto a
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < g0 {
		goto ah
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = g1
	if g1 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
ah:
	g2 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < g2 {
		goto ai
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = g3
	if g3 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ai:
	d7 = m.G1
	HJ = *(*int64)(unsafe.Add(a, uint32(d7)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = HJ
	HK = *(*int64)(unsafe.Add(a, uint32(d7)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(l)+56)) = HK
	HL = *(*int64)(unsafe.Add(a, uint32(d7)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(l)+64)) = HL
	t0 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[220])))
	b5 = Fn7480(m, t0, l+48, 6)
	a = m.M
	if b5 == 0 {
		i = 1
		j = 15
		goto c
	}
	eP = m.G1
	HM = *(*int64)(unsafe.Add(a, uint32(eP)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = HM
	HN = *(*int64)(unsafe.Add(a, uint32(eP)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(l)+56)) = HN
	HO = *(*int64)(unsafe.Add(a, uint32(eP)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(l)+64)) = HO
	eQ = 0
df:
	g4 = *(*int32)(unsafe.Add(a, uint32(l+48+eQ)))
	b6 = Fn7481(m, b5, g4)
	a = m.M
	if b6 == 0 {
		goto aj
	}
	t1 = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[191])))
	t3 = m.Env.PyDict_SetItem(m, t2, g4, b6)
	a = m.M
	if t3 < 0 {
		goto aj
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < g5 {
		goto ak
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = g6
	if g6 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
ak:
	g7 = eQ + 4
	if g7 != 24 {
		eQ = g7
		goto df
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < g8 {
		goto al
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = g9
	if g9 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
al:
	d8 = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = t4
	HP = *(*int64)(unsafe.Add(a, uint32(d8)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(l)+52)) = HP
	t5 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = t5
	t6 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[212])))
	w = Fn7480(m, t6, l+48, 4)
	a = m.M
	if w != 0 {
		goto dg
	}
	i = 1
	j = 16
	goto c
m:
	c = 521
	b = fm
	d = fn
	e = 0
	goto a
h:
	r7 = 0
	n = cL
	o = r7
	p = cM
	q = r7
	goto d
am:
	cL = 521
	cM = r6
	goto h
an:
	c = 521
	b = r4
	d = 0
	e = r5
	goto a
ao:
	f = 521
	g = r3
	h = 0
	goto b
ap:
	n = 533
	o = r2
	p = r
	q = 0
	goto d
aj:
	c = 15
	b = b5
	d = 0
	e = b6
	goto a
dg:
	d9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[223])))
	hb = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[224])))
	hc = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[222])))
	ay = 16
	hd = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[221])))
	b7 = Fn7481(m, w, hd)
	a = m.M
	if b7 == 0 {
		u = ay
		v = w
		goto e
	}
	he = 0
	t7 = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[191])))
	t9 = m.Env.PyDict_SetItem(m, t8, hd, b7)
	a = m.M
	if t9 < he {
		c = ay
		b = w
		d = he
		e = b7
		goto a
	}
	hf = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hf {
		goto aq
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = hg
	if hg != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aq:
	b8 = Fn7481(m, w, hc)
	a = m.M
	if b8 == 0 {
		u = ay
		v = w
		goto e
	}
	hh = 0
	ua = m.G1
	ub = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[191])))
	uc = m.Env.PyDict_SetItem(m, ub, hc, b8)
	a = m.M
	if uc < hh {
		c = ay
		b = w
		d = hh
		e = b8
		goto a
	}
	hi = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hi {
		goto ar
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = hj
	if hj != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
ar:
	b9 = Fn7481(m, w, hb)
	a = m.M
	if b9 == 0 {
		u = ay
		v = w
		goto e
	}
	hk = 0
	ud = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[191])))
	uf = m.Env.PyDict_SetItem(m, ue, hb, b9)
	a = m.M
	if uf < hk {
		c = ay
		b = w
		d = hk
		e = b9
		goto a
	}
	hl = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hl {
		goto as
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = hm
	if hm != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
as:
	ca = Fn7481(m, w, ha)
	a = m.M
	if ca == 0 {
		u = ay
		v = w
		goto e
	}
	hn = 0
	ug = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[191])))
	ui = m.Env.PyDict_SetItem(m, uh, ha, ca)
	a = m.M
	if ui < hn {
		c = ay
		b = w
		d = hn
		e = ca
		goto a
	}
	ho = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ho {
		goto at
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = hp
	if hp != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
at:
	hq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hq {
		goto au
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hr
	if hr != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
au:
	hs = m.G1
	HQ = *(*int64)(unsafe.Add(a, uint32(hs)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = HQ
	uj = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[226])))
	af = Fn7480(m, uj, l+48, 2)
	a = m.M
	if af == 0 {
		i = 1
		j = 17
		goto c
	}
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[227])))
	ea = 17
	hv = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[225])))
	cb = Fn7481(m, af, hv)
	a = m.M
	if cb == 0 {
		u = ea
		v = af
		goto e
	}
	hw = 0
	uk = m.G1
	ul = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[191])))
	um = m.Env.PyDict_SetItem(m, ul, hv, cb)
	a = m.M
	if um < hw {
		c = ea
		b = af
		d = hw
		e = cb
		goto a
	}
	hx = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < hx {
		goto av
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = hy
	if hy != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
av:
	cc = Fn7481(m, af, hu)
	a = m.M
	if cc == 0 {
		u = ea
		v = af
		goto e
	}
	hz = 0
	un = m.G1
	uo = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[191])))
	up = m.Env.PyDict_SetItem(m, uo, hu, cc)
	a = m.M
	if up < hz {
		c = ea
		b = af
		d = hz
		e = cc
		goto a
	}
	hA = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < hA {
		goto aw
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = hB
	if hB != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aw:
	hC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hC {
		goto ax
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hD
	if hD != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ax:
	eR = m.G1
	HR = *(*int64)(unsafe.Add(a, uint32(eR)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = HR
	uq = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = uq
	ur = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[230])))
	A = Fn7480(m, ur, l+48, 3)
	a = m.M
	if A == 0 {
		i = 1
		j = 19
		goto c
	}
	eS = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[229])))
	hF = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[231])))
	cd = 19
	hG = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[228])))
	ce = Fn7481(m, A, hG)
	a = m.M
	if ce == 0 {
		u = cd
		v = A
		goto e
	}
	hH = 0
	us = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[191])))
	uu = m.Env.PyDict_SetItem(m, ut, hG, ce)
	a = m.M
	if uu < hH {
		c = cd
		b = A
		d = hH
		e = ce
		goto a
	}
	hI = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < hI {
		goto ay
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = hJ
	if hJ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
ay:
	cf = Fn7481(m, A, hF)
	a = m.M
	if cf == 0 {
		u = cd
		v = A
		goto e
	}
	hK = 0
	uv = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[191])))
	ux = m.Env.PyDict_SetItem(m, uw, hF, cf)
	a = m.M
	if ux < hK {
		c = cd
		b = A
		d = hK
		e = cf
		goto a
	}
	hL = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < hL {
		goto az
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = hM
	if hM != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
az:
	cg = Fn7481(m, A, hE)
	a = m.M
	if cg == 0 {
		u = cd
		v = A
		goto e
	}
	hN = 0
	uy = m.G1
	uz = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[191])))
	uA = m.Env.PyDict_SetItem(m, uz, hE, cg)
	a = m.M
	if uA < hN {
		c = cd
		b = A
		d = hN
		e = cg
		goto a
	}
	hO = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < hO {
		goto aA
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = hP
	if hP != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
aA:
	hQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hQ {
		goto aB
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hR
	if hR != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aB:
	eT = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = uB
	uC = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = uC
	uD = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[234])))
	ag = Fn7480(m, uD, l+48, 2)
	a = m.M
	if ag == 0 {
		i = 1
		j = 20
		goto c
	}
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[233])))
	eb = 20
	hU = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[232])))
	ch = Fn7481(m, ag, hU)
	a = m.M
	if ch == 0 {
		u = eb
		v = ag
		goto e
	}
	hV = 0
	uE = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[191])))
	uG = m.Env.PyDict_SetItem(m, uF, hU, ch)
	a = m.M
	if uG < hV {
		c = eb
		b = ag
		d = hV
		e = ch
		goto a
	}
	hW = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < hW {
		goto aC
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = hX
	if hX != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aC:
	ci = Fn7481(m, ag, hT)
	a = m.M
	if ci == 0 {
		u = eb
		v = ag
		goto e
	}
	hY = 0
	uH = m.G1
	uI = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[191])))
	uJ = m.Env.PyDict_SetItem(m, uI, hT, ci)
	a = m.M
	if uJ < hY {
		c = eb
		b = ag
		d = hY
		e = ci
		goto a
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < hZ {
		goto aD
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = h0
	if h0 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
aD:
	h1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < h1 {
		goto aE
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = h2
	if h2 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aE:
	h3 = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = uK
	uL = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[236])))
	bn = Fn7480(m, uL, l+48, 1)
	a = m.M
	if bn == 0 {
		i = 1
		j = 21
		goto c
	}
	h4 = 21
	uM = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[235])))
	cj = Fn7481(m, bn, h5)
	a = m.M
	if cj == 0 {
		u = h4
		v = bn
		goto e
	}
	h6 = 0
	uN = m.G1
	uO = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[191])))
	uP = m.Env.PyDict_SetItem(m, uO, h5, cj)
	a = m.M
	if uP < h6 {
		c = h4
		b = bn
		d = h6
		e = cj
		goto a
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < h7 {
		goto aF
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = h8
	if h8 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aF:
	h9 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < h9 {
		goto aG
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ia
	if ia != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aG:
	ib = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = uQ
	uR = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[238])))
	bo = Fn7480(m, uR, l+48, 1)
	a = m.M
	if bo == 0 {
		i = 1
		j = 23
		goto c
	}
	ic = 23
	uS = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[237])))
	ck = Fn7481(m, bo, id)
	a = m.M
	if ck == 0 {
		u = ic
		v = bo
		goto e
	}
	ie = 0
	uT = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[191])))
	uV = m.Env.PyDict_SetItem(m, uU, id, ck)
	a = m.M
	if uV < ie {
		c = ic
		b = bo
		d = ie
		e = ck
		goto a
	}
	ig = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ig {
		goto aH
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = ih
	if ih != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aH:
	ii = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ii {
		goto aI
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ij
	if ij != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aI:
	ik = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = uW
	uX = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[240])))
	bp = Fn7480(m, uX, l+48, 1)
	a = m.M
	if bp == 0 {
		i = 1
		j = 24
		goto c
	}
	il = 24
	uY = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[239])))
	cl = Fn7481(m, bp, im)
	a = m.M
	if cl == 0 {
		u = il
		v = bp
		goto e
	}
	in = 0
	uZ = m.G1
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[191])))
	u1 = m.Env.PyDict_SetItem(m, u0, im, cl)
	a = m.M
	if u1 < in {
		c = il
		b = bp
		d = in
		e = cl
		goto a
	}
	io = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < io {
		goto aJ
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = ip
	if ip != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
aJ:
	iq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < iq {
		goto aK
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ir
	if ir != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aK:
	is = m.G1
	u2 = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = u2
	u3 = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[242])))
	bq = Fn7480(m, u3, l+48, 1)
	a = m.M
	if bq == 0 {
		i = 1
		j = 25
		goto c
	}
	it = 25
	u4 = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[241])))
	cm = Fn7481(m, bq, iu)
	a = m.M
	if cm == 0 {
		u = it
		v = bq
		goto e
	}
	iv = 0
	u5 = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[191])))
	u7 = m.Env.PyDict_SetItem(m, u6, iu, cm)
	a = m.M
	if u7 < iv {
		c = it
		b = bq
		d = iv
		e = cm
		goto a
	}
	iw = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < iw {
		goto aL
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = ix
	if ix != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
aL:
	iy = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < iy {
		goto aM
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = iz
	if iz != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aM:
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		i = 1
		j = 28
		goto c
	}
	iA = 0
	ec = 28
	iB = m.G1
	u8 = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[243])))
	u9 = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[244])))
	va = m.Env.PyDict_SetItem(m, B, u8, u9)
	a = m.M
	if !(iA <= va) {
		c = ec
		b = B
		d = iA
		e = 0
		goto a
	}
	iC = 0
	iD = m.G1
	vb = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[245])))
	vc = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[246])))
	vd = m.Env.PyDict_SetItem(m, B, vb, vc)
	a = m.M
	if !(iC <= vd) {
		c = ec
		b = B
		d = iC
		e = 0
		goto a
	}
	iE = 0
	iF = m.G1
	ve = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[247])))
	vf = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[244])))
	vg = m.Env.PyDict_SetItem(m, B, ve, vf)
	a = m.M
	if !(iE <= vg) {
		c = ec
		b = B
		d = iE
		e = 0
		goto a
	}
	iG = 0
	cS = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[248])))
	vi = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[249])))
	vj = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[191])))
	vk = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[250])))
	az = Fn7482(m, cS+877488, vh, iG, vi, vj, vk)
	a = m.M
	if az == 0 {
		c = ec
		b = B
		d = iG
		e = 0
		goto a
	}
	vl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+76)) = B
	cT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cT {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cT + 1
	if cT == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cT
	if cT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	iH = 0
	iI = m.G1
	vm = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[191])))
	vn = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[248])))
	vo = m.Env.PyDict_SetItem(m, vm, vn, az)
	a = m.M
	if !(iH <= vo) {
		n = 28
		o = iH
		p = az
		q = 0
		goto d
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iJ {
		goto aN
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iK
	if iK != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aN:
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		i = 1
		j = 70
		goto c
	}
	iL = 0
	eU = 70
	iM = m.G1
	vp = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[251])))
	vq = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[221])))
	vr = m.Env.PyDict_SetItem(m, N, vp, vq)
	a = m.M
	if !(iL <= vr) {
		n = eU
		o = 0
		p = N
		q = iL
		goto d
	}
	iN = 0
	iO = m.G1
	vs = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[247])))
	vt = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[221])))
	vu = m.Env.PyDict_SetItem(m, N, vs, vt)
	a = m.M
	if !(iN <= vu) {
		n = eU
		o = 0
		p = N
		q = iN
		goto d
	}
	iP = 0
	cU = m.G1
	vv = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[252])))
	vw = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[249])))
	vx = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[191])))
	vy = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[253])))
	aA = Fn7482(m, cU+877504, vv, iP, vw, vx, vy)
	a = m.M
	if aA == 0 {
		n = eU
		o = 0
		p = N
		q = iP
		goto d
	}
	vz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+76)) = N
	cV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cV {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cV + 1
	if cV == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cV
	if cV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	iQ = 0
	iR = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[191])))
	vB = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[252])))
	vC = m.Env.PyDict_SetItem(m, vA, vB, aA)
	a = m.M
	if !(iQ <= vC) {
		c = 70
		b = aA
		d = iQ
		e = 0
		goto a
	}
	iS = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < iS {
		goto aO
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = iT
	if iT != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aO:
	O = m.Env.PyDict_New(m)
	a = m.M
	if O == 0 {
		i = 1
		j = 81
		goto c
	}
	iU = 0
	eV = 81
	iV = m.G1
	vD = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[254])))
	vE = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[255])))
	vF = m.Env.PyDict_SetItem(m, O, vD, vE)
	a = m.M
	if !(iU <= vF) {
		c = eV
		b = O
		d = iU
		e = 0
		goto a
	}
	iW = 0
	iX = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[247])))
	vH = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[221])))
	vI = m.Env.PyDict_SetItem(m, O, vG, vH)
	a = m.M
	if !(iW <= vI) {
		c = eV
		b = O
		d = iW
		e = 0
		goto a
	}
	iY = 0
	cW = m.G1
	vJ = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[256])))
	vK = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[249])))
	vL = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[191])))
	vM = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[257])))
	aB = Fn7482(m, cW+877520, vJ, iY, vK, vL, vM)
	a = m.M
	if aB == 0 {
		c = eV
		b = O
		d = iY
		e = 0
		goto a
	}
	vN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+76)) = O
	cX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cX {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cX + 1
	if cX == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cX
	if cX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	iZ = 0
	i0 = m.G1
	vO = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[191])))
	vP = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[256])))
	vQ = m.Env.PyDict_SetItem(m, vO, vP, aB)
	a = m.M
	if !(iZ <= vQ) {
		n = 81
		o = iZ
		p = aB
		q = 0
		goto d
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < i1 {
		goto aP
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = i2
	if i2 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aP:
	P = m.Env.PyDict_New(m)
	a = m.M
	if P == 0 {
		i = 1
		j = 133
		goto c
	}
	i3 = 0
	eW = 133
	i4 = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[243])))
	vS = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[221])))
	vT = m.Env.PyDict_SetItem(m, P, vR, vS)
	a = m.M
	if !(i3 <= vT) {
		n = eW
		o = 0
		p = P
		q = i3
		goto d
	}
	i5 = 0
	i6 = m.G1
	vU = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[247])))
	vV = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[258])))
	vW = m.Env.PyDict_SetItem(m, P, vU, vV)
	a = m.M
	if !(i5 <= vW) {
		n = eW
		o = 0
		p = P
		q = i5
		goto d
	}
	i7 = 0
	cY = m.G1
	vX = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[259])))
	vY = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[249])))
	vZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[191])))
	v0 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[260])))
	aC = Fn7482(m, cY+877536, vX, i7, vY, vZ, v0)
	a = m.M
	if aC == 0 {
		n = eW
		o = 0
		p = P
		q = i7
		goto d
	}
	v1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+76)) = P
	cZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cZ {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cZ + 1
	if cZ == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cZ
	if cZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
q:
	i8 = 0
	i9 = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[191])))
	v3 = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[259])))
	v4 = m.Env.PyDict_SetItem(m, v2, v3, aC)
	a = m.M
	if !(i8 <= v4) {
		c = 133
		b = aC
		d = i8
		e = 0
		goto a
	}
	ja = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ja {
		goto aQ
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jb
	if jb != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aQ:
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q == 0 {
		i = 1
		j = 143
		goto c
	}
	jc = 0
	eX = 143
	jd = m.G1
	v5 = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[243])))
	v6 = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[221])))
	v7 = m.Env.PyDict_SetItem(m, Q, v5, v6)
	a = m.M
	if !(jc <= v7) {
		c = eX
		b = Q
		d = jc
		e = 0
		goto a
	}
	je = 0
	jf = m.G1
	v8 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[247])))
	v9 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[261])))
	wa = m.Env.PyDict_SetItem(m, Q, v8, v9)
	a = m.M
	if !(je <= wa) {
		c = eX
		b = Q
		d = je
		e = 0
		goto a
	}
	jg = 0
	c0 = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[262])))
	wc = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[249])))
	wd = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[191])))
	we = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[263])))
	aD = Fn7482(m, c0+877552, wb, jg, wc, wd, we)
	a = m.M
	if aD == 0 {
		c = eX
		b = Q
		d = jg
		e = 0
		goto a
	}
	wf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+76)) = Q
	c1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c1 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = c1 + 1
	if c1 == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = c1
	if c1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
r:
	jh = 0
	ji = m.G1
	wg = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[191])))
	wh = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[262])))
	wi = m.Env.PyDict_SetItem(m, wg, wh, aD)
	a = m.M
	if !(jh <= wi) {
		n = 143
		o = jh
		p = aD
		q = 0
		goto d
	}
	jj = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jj {
		goto aR
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jk
	if jk != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aR:
	R = m.Env.PyDict_New(m)
	a = m.M
	if R == 0 {
		i = 1
		j = 157
		goto c
	}
	jl = 0
	eY = 157
	jm = m.G1
	wj = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[243])))
	wk = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[221])))
	wl = m.Env.PyDict_SetItem(m, R, wj, wk)
	a = m.M
	if !(jl <= wl) {
		n = eY
		o = 0
		p = R
		q = jl
		goto d
	}
	jn = 0
	jo = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[247])))
	wn = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[264])))
	wo = m.Env.PyDict_SetItem(m, R, wm, wn)
	a = m.M
	if !(jn <= wo) {
		n = eY
		o = 0
		p = R
		q = jn
		goto d
	}
	jp = 0
	c2 = m.G1
	wp = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[265])))
	wq = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[249])))
	wr = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[191])))
	ws = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[266])))
	aE = Fn7482(m, c2+877568, wp, jp, wq, wr, ws)
	a = m.M
	if aE == 0 {
		n = eY
		o = 0
		p = R
		q = jp
		goto d
	}
	wt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+76)) = R
	c3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c3 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = c3 + 1
	if c3 == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = c3
	if c3 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
s:
	jq = 0
	jr = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[191])))
	wv = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[265])))
	ww = m.Env.PyDict_SetItem(m, wu, wv, aE)
	a = m.M
	if !(jq <= ww) {
		c = 157
		b = aE
		d = jq
		e = 0
		goto a
	}
	js = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < js {
		goto aS
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jt
	if jt != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aS:
	ju = 171
	wx = m.G1
	wy = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[224])))
	c4 = Fn7483(m, wy)
	a = m.M
	if c4 == 0 {
		i = 1
		j = ju
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = 0
	wz = m.G31
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = wz
	wA = m.G27
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = wA
	wB = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = wC
	cn = Fn7484(m, c4, l+48|4, -2147483645)
	a = m.M
	jv = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < jv {
		goto aT
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = jw
	if jw != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
aT:
	if cn == 0 {
		i = 1
		j = ju
		goto c
	}
	jx = 0
	jy = m.G1
	wD = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[191])))
	wE = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[267])))
	wF = m.Env.PyDict_SetItem(m, wD, wE, cn)
	a = m.M
	if !(jx <= wF) {
		c = 171
		b = cn
		d = jx
		e = 0
		goto a
	}
	jz = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < jz {
		goto aU
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = jA
	if jA != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
aU:
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		i = 1
		j = 174
		goto c
	}
	jB = 0
	eZ = 174
	jC = m.G1
	wG = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[268])))
	wH = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[267])))
	wI = m.Env.PyDict_SetItem(m, S, wG, wH)
	a = m.M
	if !(jB <= wI) {
		c = eZ
		b = S
		d = jB
		e = 0
		goto a
	}
	jD = 0
	jE = m.G1
	wJ = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[247])))
	wK = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[269])))
	wL = m.Env.PyDict_SetItem(m, S, wJ, wK)
	a = m.M
	if !(jD <= wL) {
		c = eZ
		b = S
		d = jD
		e = 0
		goto a
	}
	jF = 0
	c5 = m.G1
	wM = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[270])))
	wN = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[249])))
	wO = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[191])))
	wP = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[271])))
	aF = Fn7482(m, c5+877584, wM, jF, wN, wO, wP)
	a = m.M
	if aF == 0 {
		c = eZ
		b = S
		d = 0
		e = jF
		goto a
	}
	wQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+76)) = S
	c6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c6 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = c6 + 1
	if c6 == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = c6
	if c6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
t:
	jG = 0
	jH = m.G1
	wR = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[191])))
	wS = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[270])))
	wT = m.Env.PyDict_SetItem(m, wR, wS, aF)
	a = m.M
	if !(jG <= wT) {
		f = 174
		g = aF
		h = jG
		goto b
	}
	jI = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jI {
		goto aV
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jJ
	if jJ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aV:
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		i = 1
		j = 181
		goto c
	}
	jK = 0
	e0 = 181
	jL = m.G1
	wU = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[243])))
	wV = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[221])))
	wW = m.Env.PyDict_SetItem(m, T, wU, wV)
	a = m.M
	if !(jK <= wW) {
		f = e0
		g = T
		h = jK
		goto b
	}
	jM = 0
	jN = m.G1
	wX = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[247])))
	wY = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[217])))
	wZ = m.Env.PyDict_SetItem(m, T, wX, wY)
	a = m.M
	if !(jM <= wZ) {
		f = e0
		g = T
		h = jM
		goto b
	}
	jO = 0
	c7 = m.G1
	w0 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[272])))
	w1 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[249])))
	w2 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[191])))
	w3 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[273])))
	aG = Fn7482(m, c7+877600, w0, jO, w1, w2, w3)
	a = m.M
	if aG == 0 {
		f = e0
		g = T
		h = jO
		goto b
	}
	w4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+76)) = T
	c8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c8 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = c8 + 1
	if c8 == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = c8
	if c8 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
u:
	jP = 0
	jQ = m.G1
	w5 = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[191])))
	w6 = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[272])))
	w7 = m.Env.PyDict_SetItem(m, w5, w6, aG)
	a = m.M
	if !(jP <= w7) {
		c = 181
		b = aG
		d = jP
		e = 0
		goto a
	}
	jR = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jR {
		goto aW
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jS
	if jS != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aW:
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		i = 1
		j = 191
		goto c
	}
	jT = 0
	e1 = 191
	jU = m.G1
	w8 = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[243])))
	w9 = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[221])))
	xa = m.Env.PyDict_SetItem(m, U, w8, w9)
	a = m.M
	if !(jT <= xa) {
		c = e1
		b = U
		d = jT
		e = 0
		goto a
	}
	jV = 0
	jW = m.G1
	xb = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[247])))
	xc = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[274])))
	xd = m.Env.PyDict_SetItem(m, U, xb, xc)
	a = m.M
	if !(jV <= xd) {
		c = e1
		b = U
		d = jV
		e = 0
		goto a
	}
	jX = 0
	c9 = m.G1
	xe = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[275])))
	xf = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[249])))
	xg = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[191])))
	xh = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[276])))
	aH = Fn7482(m, c9+877616, xe, jX, xf, xg, xh)
	a = m.M
	if aH == 0 {
		c = e1
		b = U
		d = 0
		e = jX
		goto a
	}
	xi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+76)) = U
	da = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < da {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = da + 1
	if da == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = da
	if da != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
v:
	jY = 0
	jZ = m.G1
	xj = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[191])))
	xk = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[275])))
	xl = m.Env.PyDict_SetItem(m, xj, xk, aH)
	a = m.M
	if !(jY <= xl) {
		f = 191
		g = aH
		h = jY
		goto b
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < j0 {
		goto aX
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = j1
	if j1 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aX:
	V = m.Env.PyDict_New(m)
	a = m.M
	if V == 0 {
		i = 1
		j = 201
		goto c
	}
	j2 = 0
	e2 = 201
	j3 = m.G1
	xm = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[243])))
	xn = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[221])))
	xo = m.Env.PyDict_SetItem(m, V, xm, xn)
	a = m.M
	if !(j2 <= xo) {
		f = e2
		g = V
		h = j2
		goto b
	}
	j4 = 0
	j5 = m.G1
	xp = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[247])))
	xq = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[218])))
	xr = m.Env.PyDict_SetItem(m, V, xp, xq)
	a = m.M
	if !(j4 <= xr) {
		f = e2
		g = V
		h = j4
		goto b
	}
	j6 = 0
	db = m.G1
	xs = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[277])))
	xt = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[249])))
	xu = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[191])))
	xv = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[278])))
	aI = Fn7482(m, db+877632, xs, j6, xt, xu, xv)
	a = m.M
	if aI == 0 {
		f = e2
		g = V
		h = j6
		goto b
	}
	xw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+76)) = V
	dc = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dc {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = dc + 1
	if dc == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = dc
	if dc != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
w:
	j7 = 0
	j8 = m.G1
	xx = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[191])))
	xy = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[277])))
	xz = m.Env.PyDict_SetItem(m, xx, xy, aI)
	a = m.M
	if !(j7 <= xz) {
		c = 201
		b = aI
		d = j7
		e = 0
		goto a
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < j9 {
		goto aY
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ka
	if ka != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aY:
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		i = 1
		j = 216
		goto c
	}
	kb = 0
	e3 = 216
	kc = m.G1
	xA = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[243])))
	xB = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[221])))
	xC = m.Env.PyDict_SetItem(m, W, xA, xB)
	a = m.M
	if !(kb <= xC) {
		c = e3
		b = W
		d = kb
		e = 0
		goto a
	}
	kd = 0
	ke = m.G1
	xD = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[247])))
	xE = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[279])))
	xF = m.Env.PyDict_SetItem(m, W, xD, xE)
	a = m.M
	if !(kd <= xF) {
		c = e3
		b = W
		d = kd
		e = 0
		goto a
	}
	kf = 0
	dd = m.G1
	xG = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[280])))
	xH = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[249])))
	xI = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[191])))
	xJ = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[281])))
	aJ = Fn7482(m, dd+877648, xG, kf, xH, xI, xJ)
	a = m.M
	if aJ == 0 {
		c = e3
		b = W
		d = 0
		e = kf
		goto a
	}
	xK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+76)) = W
	de = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < de {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = de + 1
	if de == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = de
	if de != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
x:
	kg = 0
	kh = m.G1
	xL = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[191])))
	xM = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[280])))
	xN = m.Env.PyDict_SetItem(m, xL, xM, aJ)
	a = m.M
	if !(kg <= xN) {
		f = 216
		g = aJ
		h = kg
		goto b
	}
	ki = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ki {
		goto aZ
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kj
	if kj != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aZ:
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		i = 1
		j = 231
		goto c
	}
	kk = 0
	e4 = 231
	kl = m.G1
	xO = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[243])))
	xP = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[221])))
	xQ = m.Env.PyDict_SetItem(m, X, xO, xP)
	a = m.M
	if !(kk <= xQ) {
		f = e4
		g = X
		h = kk
		goto b
	}
	km = 0
	kn = m.G1
	xR = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[247])))
	xS = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[282])))
	xT = m.Env.PyDict_SetItem(m, X, xR, xS)
	a = m.M
	if !(km <= xT) {
		f = e4
		g = X
		h = km
		goto b
	}
	ko = 0
	df = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[283])))
	xV = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[249])))
	xW = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[191])))
	xX = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[284])))
	aK = Fn7482(m, df+877664, xU, ko, xV, xW, xX)
	a = m.M
	if aK == 0 {
		f = e4
		g = X
		h = ko
		goto b
	}
	xY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+76)) = X
	dg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dg {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dg + 1
	if dg == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dg
	if dg != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
y:
	kp = 0
	kq = m.G1
	xZ = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[191])))
	x0 = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[283])))
	x1 = m.Env.PyDict_SetItem(m, xZ, x0, aK)
	a = m.M
	if !(kp <= x1) {
		c = 231
		b = aK
		d = kp
		e = 0
		goto a
	}
	kr = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < kr {
		goto a0
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ks
	if ks != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
a0:
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		i = 1
		j = 241
		goto c
	}
	kt = 0
	e5 = 241
	ku = m.G1
	x2 = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[243])))
	x3 = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[221])))
	x4 = m.Env.PyDict_SetItem(m, Y, x2, x3)
	a = m.M
	if !(kt <= x4) {
		c = e5
		b = Y
		d = kt
		e = 0
		goto a
	}
	kv = 0
	kw = m.G1
	x5 = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[247])))
	x6 = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[219])))
	x7 = m.Env.PyDict_SetItem(m, Y, x5, x6)
	a = m.M
	if !(kv <= x7) {
		c = e5
		b = Y
		d = kv
		e = 0
		goto a
	}
	kx = 0
	dh = m.G1
	x8 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[285])))
	x9 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[249])))
	ya = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[191])))
	yb = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[286])))
	aL = Fn7482(m, dh+877680, x8, kx, x9, ya, yb)
	a = m.M
	if aL == 0 {
		c = e5
		b = Y
		d = 0
		e = kx
		goto a
	}
	yc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+76)) = Y
	di = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < di {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = di + 1
	if di == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = di
	if di != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
z:
	ky = 0
	kz = m.G1
	yd = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[191])))
	ye = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[285])))
	yf = m.Env.PyDict_SetItem(m, yd, ye, aL)
	a = m.M
	if !(ky <= yf) {
		f = 241
		g = aL
		h = ky
		goto b
	}
	kA = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kA {
		goto a1
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kB
	if kB != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a1:
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		i = 1
		j = 251
		goto c
	}
	kC = 0
	e6 = 251
	kD = m.G1
	yg = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[287])))
	yh = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[221])))
	yi = m.Env.PyDict_SetItem(m, Z, yg, yh)
	a = m.M
	if !(kC <= yi) {
		f = e6
		g = Z
		h = kC
		goto b
	}
	kE = 0
	kF = m.G1
	yj = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[247])))
	yk = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[221])))
	yl = m.Env.PyDict_SetItem(m, Z, yj, yk)
	a = m.M
	if !(kE <= yl) {
		f = e6
		g = Z
		h = kE
		goto b
	}
	kG = 0
	dj = m.G1
	ym = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[288])))
	yn = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[249])))
	yo = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[191])))
	yp = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[289])))
	aM = Fn7482(m, dj+877696, ym, kG, yn, yo, yp)
	a = m.M
	if aM == 0 {
		f = e6
		g = Z
		h = kG
		goto b
	}
	yq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+76)) = Z
	dk = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dk {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dk + 1
	if dk == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dk
	if dk != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
A:
	kH = 0
	kI = m.G1
	yr = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[191])))
	ys = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[288])))
	yt = m.Env.PyDict_SetItem(m, yr, ys, aM)
	a = m.M
	if !(kH <= yt) {
		c = 251
		b = aM
		d = kH
		e = 0
		goto a
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < kJ {
		goto a2
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = kK
	if kK != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
a2:
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		i = 1
		j = 257
		goto c
	}
	kL = 0
	e7 = 257
	kM = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[290])))
	yv = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[221])))
	yw = m.Env.PyDict_SetItem(m, aa, yu, yv)
	a = m.M
	if !(kL <= yw) {
		c = e7
		b = aa
		d = kL
		e = 0
		goto a
	}
	kN = 0
	kO = m.G1
	yx = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[247])))
	yy = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[291])))
	yz = m.Env.PyDict_SetItem(m, aa, yx, yy)
	a = m.M
	if !(kN <= yz) {
		c = e7
		b = aa
		d = kN
		e = 0
		goto a
	}
	kP = 0
	dl = m.G1
	yA = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[292])))
	yB = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[249])))
	yC = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[191])))
	yD = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[293])))
	aN = Fn7482(m, dl+877712, yA, kP, yB, yC, yD)
	a = m.M
	if aN == 0 {
		c = e7
		b = aa
		d = 0
		e = kP
		goto a
	}
	yE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+76)) = aa
	dm = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dm {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dm + 1
	if dm == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dm
	if dm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
B:
	kQ = 0
	kR = m.G1
	yF = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[191])))
	yG = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[292])))
	yH = m.Env.PyDict_SetItem(m, yF, yG, aN)
	a = m.M
	if !(kQ <= yH) {
		f = 257
		g = aN
		h = kQ
		goto b
	}
	kS = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < kS {
		goto a3
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = kT
	if kT != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a3:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		i = 1
		j = 267
		goto c
	}
	kU = 0
	ed = 267
	kV = m.G1
	yI = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[287])))
	yJ = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[221])))
	yK = m.Env.PyDict_SetItem(m, C, yI, yJ)
	a = m.M
	if !(kU <= yK) {
		f = ed
		g = C
		h = kU
		goto b
	}
	kW = 0
	kX = m.G1
	yL = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[294])))
	yM = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[221])))
	yN = m.Env.PyDict_SetItem(m, C, yL, yM)
	a = m.M
	if !(kW <= yN) {
		f = ed
		g = C
		h = kW
		goto b
	}
	kY = 0
	kZ = m.G1
	yO = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[247])))
	yP = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[221])))
	yQ = m.Env.PyDict_SetItem(m, C, yO, yP)
	a = m.M
	if !(kY <= yQ) {
		f = ed
		g = C
		h = kY
		goto b
	}
	k0 = 0
	dn = m.G1
	yR = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[295])))
	yS = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[249])))
	yT = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[191])))
	yU = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[296])))
	aO = Fn7482(m, dn+877728, yR, k0, yS, yT, yU)
	a = m.M
	if aO == 0 {
		f = ed
		g = C
		h = k0
		goto b
	}
	yV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+76)) = C
	do = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < do {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = do + 1
	if do == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = do
	if do != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
C:
	k1 = 0
	k2 = m.G1
	yW = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[191])))
	yX = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[295])))
	yY = m.Env.PyDict_SetItem(m, yW, yX, aO)
	a = m.M
	if !(k1 <= yY) {
		c = 267
		b = aO
		d = k1
		e = 0
		goto a
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < k3 {
		goto a4
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = k4
	if k4 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a4:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		i = 1
		j = 276
		goto c
	}
	k5 = 0
	ee = 276
	k6 = m.G1
	yZ = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[287])))
	y0 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[221])))
	y1 = m.Env.PyDict_SetItem(m, D, yZ, y0)
	a = m.M
	if !(k5 <= y1) {
		c = ee
		b = D
		d = k5
		e = 0
		goto a
	}
	k7 = 0
	k8 = m.G1
	y2 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[297])))
	y3 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[221])))
	y4 = m.Env.PyDict_SetItem(m, D, y2, y3)
	a = m.M
	if !(k7 <= y4) {
		c = ee
		b = D
		d = k7
		e = 0
		goto a
	}
	k9 = 0
	la = m.G1
	y5 = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[247])))
	y6 = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[221])))
	y7 = m.Env.PyDict_SetItem(m, D, y5, y6)
	a = m.M
	if !(k9 <= y7) {
		c = ee
		b = D
		d = k9
		e = 0
		goto a
	}
	lb = 0
	dp = m.G1
	y8 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[298])))
	y9 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[249])))
	za = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[191])))
	zb = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[299])))
	aP = Fn7482(m, dp+877744, y8, lb, y9, za, zb)
	a = m.M
	if aP == 0 {
		c = ee
		b = D
		d = 0
		e = lb
		goto a
	}
	zc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+76)) = D
	dq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dq {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = dq + 1
	if dq == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = dq
	if dq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
D:
	lc = 0
	ld = m.G1
	zd = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[191])))
	ze = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[298])))
	zf = m.Env.PyDict_SetItem(m, zd, ze, aP)
	a = m.M
	if !(lc <= zf) {
		f = 276
		g = aP
		h = lc
		goto b
	}
	le = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < le {
		goto a5
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = lf
	if lf != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
a5:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		i = 1
		j = 285
		goto c
	}
	lg = 0
	ef = 285
	lh = m.G1
	zg = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[287])))
	zh = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[221])))
	zi = m.Env.PyDict_SetItem(m, E, zg, zh)
	a = m.M
	if !(lg <= zi) {
		f = ef
		g = E
		h = lg
		goto b
	}
	li = 0
	lj = m.G1
	zj = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[300])))
	zk = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[221])))
	zl = m.Env.PyDict_SetItem(m, E, zj, zk)
	a = m.M
	if !(li <= zl) {
		f = ef
		g = E
		h = li
		goto b
	}
	lk = 0
	ll = m.G1
	zm = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[247])))
	zn = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[221])))
	zo = m.Env.PyDict_SetItem(m, E, zm, zn)
	a = m.M
	if !(lk <= zo) {
		f = ef
		g = E
		h = lk
		goto b
	}
	lm = 0
	dr = m.G1
	zp = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[301])))
	zq = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[249])))
	zr = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[191])))
	zs = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[302])))
	aQ = Fn7482(m, dr+877760, zp, lm, zq, zr, zs)
	a = m.M
	if aQ == 0 {
		f = ef
		g = E
		h = lm
		goto b
	}
	zt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+76)) = E
	ds = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ds {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ds + 1
	if ds == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ds
	if ds != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
E:
	ln = 0
	lo = m.G1
	zu = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[191])))
	zv = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[301])))
	zw = m.Env.PyDict_SetItem(m, zu, zv, aQ)
	a = m.M
	if !(ln <= zw) {
		c = 285
		b = aQ
		d = ln
		e = 0
		goto a
	}
	lp = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < lp {
		goto a6
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = lq
	if lq != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a6:
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		i = 1
		j = 294
		goto c
	}
	lr = 0
	eg = 294
	ls = m.G1
	zx = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[287])))
	zy = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[221])))
	zz = m.Env.PyDict_SetItem(m, F, zx, zy)
	a = m.M
	if !(lr <= zz) {
		c = eg
		b = F
		d = lr
		e = 0
		goto a
	}
	lt = 0
	lu = m.G1
	zA = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[303])))
	zB = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[221])))
	zC = m.Env.PyDict_SetItem(m, F, zA, zB)
	a = m.M
	if !(lt <= zC) {
		c = eg
		b = F
		d = lt
		e = 0
		goto a
	}
	lv = 0
	lw = m.G1
	zD = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[247])))
	zE = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[221])))
	zF = m.Env.PyDict_SetItem(m, F, zD, zE)
	a = m.M
	if !(lv <= zF) {
		c = eg
		b = F
		d = lv
		e = 0
		goto a
	}
	lx = 0
	dt = m.G1
	zG = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[304])))
	zH = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[249])))
	zI = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[191])))
	zJ = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[305])))
	aR = Fn7482(m, dt+877776, zG, lx, zH, zI, zJ)
	a = m.M
	if aR == 0 {
		c = eg
		b = F
		d = 0
		e = lx
		goto a
	}
	zK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+76)) = F
	du = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < du {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = du + 1
	if du == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = du
	if du != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
F:
	ly = 0
	lz = m.G1
	zL = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[191])))
	zM = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[304])))
	zN = m.Env.PyDict_SetItem(m, zL, zM, aR)
	a = m.M
	if !(ly <= zN) {
		f = 294
		g = aR
		h = ly
		goto b
	}
	lA = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < lA {
		goto a7
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = lB
	if lB != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
a7:
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		i = 1
		j = 303
		goto c
	}
	lC = 0
	eh = 303
	lD = m.G1
	zO = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[287])))
	zP = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[221])))
	zQ = m.Env.PyDict_SetItem(m, G, zO, zP)
	a = m.M
	if !(lC <= zQ) {
		f = eh
		g = G
		h = lC
		goto b
	}
	lE = 0
	lF = m.G1
	zR = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[306])))
	zS = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[221])))
	zT = m.Env.PyDict_SetItem(m, G, zR, zS)
	a = m.M
	if !(lE <= zT) {
		f = eh
		g = G
		h = lE
		goto b
	}
	lG = 0
	lH = m.G1
	zU = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[247])))
	zV = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[221])))
	zW = m.Env.PyDict_SetItem(m, G, zU, zV)
	a = m.M
	if !(lG <= zW) {
		f = eh
		g = G
		h = lG
		goto b
	}
	lI = 0
	dv = m.G1
	zX = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[307])))
	zY = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[249])))
	zZ = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[191])))
	z0 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[308])))
	aS = Fn7482(m, dv+877792, zX, lI, zY, zZ, z0)
	a = m.M
	if aS == 0 {
		f = eh
		g = G
		h = lI
		goto b
	}
	z1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+76)) = G
	dw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dw {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dw + 1
	if dw == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dw
	if dw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
G:
	lJ = 0
	lK = m.G1
	z2 = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[191])))
	z3 = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[307])))
	z4 = m.Env.PyDict_SetItem(m, z2, z3, aS)
	a = m.M
	if !(lJ <= z4) {
		c = 303
		b = aS
		d = lJ
		e = 0
		goto a
	}
	lL = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < lL {
		goto a8
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = lM
	if lM != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
a8:
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		i = 1
		j = 312
		goto c
	}
	lN = 0
	ei = 312
	lO = m.G1
	z5 = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[287])))
	z6 = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[221])))
	z7 = m.Env.PyDict_SetItem(m, H, z5, z6)
	a = m.M
	if !(lN <= z7) {
		c = ei
		b = H
		d = lN
		e = 0
		goto a
	}
	lP = 0
	lQ = m.G1
	z8 = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[309])))
	z9 = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[221])))
	Aa = m.Env.PyDict_SetItem(m, H, z8, z9)
	a = m.M
	if !(lP <= Aa) {
		c = ei
		b = H
		d = lP
		e = 0
		goto a
	}
	lR = 0
	lS = m.G1
	Ab = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[247])))
	Ac = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[221])))
	Ad = m.Env.PyDict_SetItem(m, H, Ab, Ac)
	a = m.M
	if !(lR <= Ad) {
		c = ei
		b = H
		d = lR
		e = 0
		goto a
	}
	lT = 0
	dx = m.G1
	Ae = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[310])))
	Af = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[249])))
	Ag = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[191])))
	Ah = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[311])))
	aT = Fn7482(m, dx+877808, Ae, lT, Af, Ag, Ah)
	a = m.M
	if aT == 0 {
		c = ei
		b = H
		d = 0
		e = lT
		goto a
	}
	Ai = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+76)) = H
	dy = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dy {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dy + 1
	if dy == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dy
	if dy != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
H:
	lU = 0
	lV = m.G1
	Aj = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[191])))
	Ak = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[310])))
	Al = m.Env.PyDict_SetItem(m, Aj, Ak, aT)
	a = m.M
	if !(lU <= Al) {
		f = 312
		g = aT
		h = lU
		goto b
	}
	lW = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < lW {
		goto a9
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = lX
	if lX != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
a9:
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		i = 1
		j = 323
		goto c
	}
	lY = 0
	ej = 323
	lZ = m.G1
	Am = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[287])))
	An = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[221])))
	Ao = m.Env.PyDict_SetItem(m, I, Am, An)
	a = m.M
	if !(lY <= Ao) {
		f = ej
		g = I
		h = lY
		goto b
	}
	l1 = 0
	l2 = m.G1
	Ap = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[312])))
	Aq = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[221])))
	Ar = m.Env.PyDict_SetItem(m, I, Ap, Aq)
	a = m.M
	if !(l1 <= Ar) {
		f = ej
		g = I
		h = l1
		goto b
	}
	l3 = 0
	l4 = m.G1
	As = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[247])))
	At = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[221])))
	Au = m.Env.PyDict_SetItem(m, I, As, At)
	a = m.M
	if !(l3 <= Au) {
		f = ej
		g = I
		h = l3
		goto b
	}
	l5 = 0
	dz = m.G1
	Av = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[313])))
	Aw = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[249])))
	Ax = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[191])))
	Ay = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[314])))
	aU = Fn7482(m, dz+877824, Av, l5, Aw, Ax, Ay)
	a = m.M
	if aU == 0 {
		f = ej
		g = I
		h = l5
		goto b
	}
	Az = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+76)) = I
	dA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dA {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dA + 1
	if dA == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dA
	if dA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
I:
	l6 = 0
	l7 = m.G1
	AA = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[191])))
	AB = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[313])))
	AC = m.Env.PyDict_SetItem(m, AA, AB, aU)
	a = m.M
	if !(l6 <= AC) {
		c = 323
		b = aU
		d = l6
		e = 0
		goto a
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < l8 {
		goto ba
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = l9
	if l9 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ba:
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		i = 1
		j = 335
		goto c
	}
	ma = 0
	ek = 335
	mb = m.G1
	AD = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[315])))
	AE = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[316])))
	AF = m.Env.PyDict_SetItem(m, J, AD, AE)
	a = m.M
	if !(ma <= AF) {
		c = ek
		b = J
		d = ma
		e = 0
		goto a
	}
	mc = 0
	md = m.G1
	AG = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[317])))
	AH = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[316])))
	AI = m.Env.PyDict_SetItem(m, J, AG, AH)
	a = m.M
	if !(mc <= AI) {
		c = ek
		b = J
		d = mc
		e = 0
		goto a
	}
	me = 0
	mf = m.G1
	AJ = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[247])))
	AK = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[318])))
	AL = m.Env.PyDict_SetItem(m, J, AJ, AK)
	a = m.M
	if !(me <= AL) {
		c = ek
		b = J
		d = me
		e = 0
		goto a
	}
	mg = 0
	dB = m.G1
	AM = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[319])))
	AN = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[249])))
	AO = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[191])))
	AP = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[320])))
	aV = Fn7482(m, dB+877840, AM, mg, AN, AO, AP)
	a = m.M
	if aV == 0 {
		c = ek
		b = J
		d = 0
		e = mg
		goto a
	}
	AQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+76)) = J
	dC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dC {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = dC + 1
	if dC == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = dC
	if dC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
J:
	mh = 0
	mi = m.G1
	AR = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[191])))
	AS = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[319])))
	AT = m.Env.PyDict_SetItem(m, AR, AS, aV)
	a = m.M
	if !(mh <= AT) {
		f = 335
		g = aV
		h = mh
		goto b
	}
	mj = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < mj {
		goto bb
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = mk
	if mk != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bb:
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		i = 1
		j = 351
		goto c
	}
	ml = 0
	e8 = 351
	mm = m.G1
	AU = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[216])))
	AV = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[215])))
	AW = m.Env.PyDict_SetItem(m, ab, AU, AV)
	a = m.M
	if !(ml <= AW) {
		f = e8
		g = ab
		h = ml
		goto b
	}
	mn = 0
	mo = m.G1
	AX = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[247])))
	AY = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[321])))
	AZ = m.Env.PyDict_SetItem(m, ab, AX, AY)
	a = m.M
	if !(mn <= AZ) {
		f = e8
		g = ab
		h = mn
		goto b
	}
	mp = 0
	dD = m.G1
	A0 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[322])))
	A1 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[249])))
	A2 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[191])))
	A3 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[323])))
	aW = Fn7482(m, dD+877856, A0, mp, A1, A2, A3)
	a = m.M
	if aW == 0 {
		f = e8
		g = ab
		h = mp
		goto b
	}
	A4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+76)) = ab
	dE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dE {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dE + 1
	if dE == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dE
	if dE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
K:
	mq = 0
	mr = m.G1
	A5 = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[191])))
	A6 = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[322])))
	A7 = m.Env.PyDict_SetItem(m, A5, A6, aW)
	a = m.M
	if !(mq <= A7) {
		c = 351
		b = aW
		d = mq
		e = 0
		goto a
	}
	ms = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ms {
		goto bc
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = mt
	if mt != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bc:
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		i = 1
		j = 388
		goto c
	}
	mu = 0
	el = 388
	mv = m.G1
	A8 = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[287])))
	A9 = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[221])))
	Ba = m.Env.PyDict_SetItem(m, K, A8, A9)
	a = m.M
	if !(mu <= Ba) {
		c = el
		b = K
		d = mu
		e = 0
		goto a
	}
	mw = 0
	mx = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[324])))
	Bc = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[221])))
	Bd = m.Env.PyDict_SetItem(m, K, Bb, Bc)
	a = m.M
	if !(mw <= Bd) {
		c = el
		b = K
		d = mw
		e = 0
		goto a
	}
	my = 0
	mz = m.G1
	Be = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[247])))
	Bf = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[221])))
	Bg = m.Env.PyDict_SetItem(m, K, Be, Bf)
	a = m.M
	if !(my <= Bg) {
		c = el
		b = K
		d = my
		e = 0
		goto a
	}
	mA = 0
	dF = m.G1
	Bh = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[325])))
	Bi = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[249])))
	Bj = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[191])))
	Bk = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[326])))
	aX = Fn7482(m, dF+877872, Bh, mA, Bi, Bj, Bk)
	a = m.M
	if aX == 0 {
		c = el
		b = K
		d = 0
		e = mA
		goto a
	}
	Bl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+76)) = K
	dG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dG {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = dG + 1
	if dG == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = dG
	if dG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
L:
	mB = 0
	mC = m.G1
	Bm = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[191])))
	Bn = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[325])))
	Bo = m.Env.PyDict_SetItem(m, Bm, Bn, aX)
	a = m.M
	if !(mB <= Bo) {
		f = 388
		g = aX
		h = mB
		goto b
	}
	mD = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < mD {
		goto bd
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = mE
	if mE != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bd:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		i = 1
		j = 401
		goto c
	}
	mF = 0
	dH = 401
	mG = m.G1
	Bp = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[287])))
	Bq = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[221])))
	Br = m.Env.PyDict_SetItem(m, x, Bp, Bq)
	a = m.M
	if !(mF <= Br) {
		f = dH
		g = x
		h = mF
		goto b
	}
	mH = 0
	mI = m.G1
	Bs = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[327])))
	Bt = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[221])))
	Bu = m.Env.PyDict_SetItem(m, x, Bs, Bt)
	a = m.M
	if !(mH <= Bu) {
		f = dH
		g = x
		h = mH
		goto b
	}
	mJ = 0
	mK = m.G1
	Bv = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[324])))
	Bw = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[221])))
	Bx = m.Env.PyDict_SetItem(m, x, Bv, Bw)
	a = m.M
	if !(mJ <= Bx) {
		f = dH
		g = x
		h = mJ
		goto b
	}
	mL = 0
	mM = m.G1
	By = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[247])))
	Bz = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[221])))
	BA = m.Env.PyDict_SetItem(m, x, By, Bz)
	a = m.M
	if !(mL <= BA) {
		f = dH
		g = x
		h = mL
		goto b
	}
	mN = 0
	dI = m.G1
	BB = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[328])))
	BC = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[249])))
	BD = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[191])))
	BE = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[329])))
	ah = Fn7482(m, dI+877888, BB, mN, BC, BD, BE)
	a = m.M
	if ah == 0 {
		f = dH
		g = x
		h = mN
		goto b
	}
	BF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	BG = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(BG)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(ah)+64)) = e9
	mO = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < mO {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(e9))) = mO + 1
dh:
	*(*int32)(unsafe.Add(a, uint32(ah)+76)) = x
	dJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dJ {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dJ + 1
	if dJ == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dJ
	if dJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	mP = 0
	mQ = m.G1
	BH = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[191])))
	BI = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[328])))
	BJ = m.Env.PyDict_SetItem(m, BH, BI, ah)
	a = m.M
	if !(mP <= BJ) {
		c = 401
		b = ah
		d = mP
		e = 0
		goto a
	}
	mR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < mR {
		goto be
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = mS
	if mS != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
be:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		i = 1
		j = 425
		goto c
	}
	mT = 0
	dK = 425
	mU = m.G1
	BK = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[243])))
	BL = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[221])))
	BM = m.Env.PyDict_SetItem(m, y, BK, BL)
	a = m.M
	if !(mT <= BM) {
		c = dK
		b = y
		d = mT
		e = 0
		goto a
	}
	mV = 0
	mW = m.G1
	BN = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[331])))
	BO = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[246])))
	BP = m.Env.PyDict_SetItem(m, y, BN, BO)
	a = m.M
	if !(mV <= BP) {
		c = dK
		b = y
		d = mV
		e = 0
		goto a
	}
	mX = 0
	mY = m.G1
	BQ = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[332])))
	BR = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[333])))
	BS = m.Env.PyDict_SetItem(m, y, BQ, BR)
	a = m.M
	if !(mX <= BS) {
		c = dK
		b = y
		d = mX
		e = 0
		goto a
	}
	mZ = 0
	m0 = m.G1
	BT = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[247])))
	BU = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[334])))
	BV = m.Env.PyDict_SetItem(m, y, BT, BU)
	a = m.M
	if !(mZ <= BV) {
		c = dK
		b = y
		d = mZ
		e = 0
		goto a
	}
	m1 = 0
	dL = m.G1
	BW = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[335])))
	BX = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[249])))
	BY = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[191])))
	BZ = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[336])))
	aY = Fn7482(m, dL+877904, BW, m1, BX, BY, BZ)
	a = m.M
	if aY == 0 {
		c = dK
		b = y
		d = 0
		e = m1
		goto a
	}
	B0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+76)) = y
	dM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dM {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = dM + 1
	if dM == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = dM
	if dM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
N:
	m2 = 0
	m3 = m.G1
	B1 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[191])))
	B2 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[335])))
	B3 = m.Env.PyDict_SetItem(m, B1, B2, aY)
	a = m.M
	if !(m2 <= B3) {
		f = 425
		g = aY
		h = m2
		goto b
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < m4 {
		goto bf
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = m5
	if m5 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bf:
	k = m.Env.X_PyDict_NewPresized(m, int32(17))
	a = m.M
	if k == 0 {
		i = 1
		j = 436
		goto c
	}
	m6 = 0
	dN = 436
	m7 = m.G10
	B4 = m.Env.PyDict_SetItem(m, k, m7, m7)
	a = m.M
	if B4 < m6 {
		f = dN
		g = k
		h = m6
		goto b
	}
	m8 = 0
	m9 = m.G26
	B5 = m.Env.PyDict_SetItem(m, k, m9, m9)
	a = m.M
	if B5 < m8 {
		f = dN
		g = k
		h = m8
		goto b
	}
	na = 0
	nb = m.G27
	B6 = m.Env.PyDict_SetItem(m, k, nb, nb)
	a = m.M
	if B6 < na {
		f = dN
		g = k
		h = na
		goto b
	}
	nc = 0
	nd = m.G47
	B7 = m.Env.PyDict_SetItem(m, k, nd, nd)
	a = m.M
	if B7 < nc {
		f = dN
		g = k
		h = nc
		goto b
	}
	fa = 0
	ne = m.G13
	B8 = m.Env.PyDict_SetItem(m, k, ne, ne)
	a = m.M
	if B8 < fa {
		f = dN
		g = k
		h = fa
		goto b
	}
	B9 = m.G1
	Ca = *(*int32)(unsafe.Add(a, uint32(B9)+uint32(_consts[208])))
	aZ = Fn7483(m, Ca)
	a = m.M
	if aZ == 0 {
		f = 441
		g = k
		h = fa
		goto b
	}
	Cb = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(Cb)+uint32(_consts[337])))
	Cc = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	ng = *(*int32)(unsafe.Add(a, uint32(Cc)+72))
	if ng == 0 {
		goto di
	}
	Cd = m.T0[ng].(func(*base.Module, int32, int32) int32)(m, aZ, nf)
	a = m.M
	ai = Cd
dj:
	if ai != 0 {
		goto dk
	}
	c = 441
	b = aZ
	d = k
	e = 0
	goto a
di:
	Ce = m.Env.PyObject_GetAttr(m, aZ, nf)
	a = m.M
	ai = Ce
	goto dj
dk:
	nh = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < nh {
		goto bg
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ni
	if ni != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bg:
	Cf = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(Cf)+uint32(_consts[214])))
	Cg = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	nk = *(*int32)(unsafe.Add(a, uint32(Cg)+72))
	if nk == 0 {
		goto dl
	}
	Ch = m.T0[nk].(func(*base.Module, int32, int32) int32)(m, ai, nj)
	a = m.M
	br = Ch
dm:
	if br != 0 {
		goto dn
	}
	n = 441
	o = k
	p = ai
	q = 0
	goto d
dl:
	Ci = m.Env.PyObject_GetAttr(m, ai, nj)
	a = m.M
	br = Ci
	goto dm
dn:
	nl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < nl {
		goto bh
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = nm
	if nm != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bh:
	nn = 0
	no = 436
	Cj = m.G13
	Ck = m.Env.PyDict_SetItem(m, k, br, Cj)
	a = m.M
	if Ck < nn {
		c = no
		b = br
		d = k
		e = nn
		goto a
	}
	np = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < np {
		goto bi
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = nq
	if nq != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bi:
	Cl = m.G1
	Cm = *(*int32)(unsafe.Add(a, uint32(Cl)+uint32(_consts[208])))
	a0 = Fn7483(m, Cm)
	a = m.M
	if a0 == 0 {
		f = 442
		g = k
		h = 0
		goto b
	}
	Cn = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[337])))
	Co = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	ns = *(*int32)(unsafe.Add(a, uint32(Co)+72))
	if ns == 0 {
		goto do
	}
	Cp = m.T0[ns].(func(*base.Module, int32, int32) int32)(m, a0, nr)
	a = m.M
	aj = Cp
dp:
	if aj != 0 {
		goto dq
	}
	c = 442
	b = a0
	d = k
	e = 0
	goto a
do:
	Cq = m.Env.PyObject_GetAttr(m, a0, nr)
	a = m.M
	aj = Cq
	goto dp
dq:
	nt = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < nt {
		goto bj
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = nu
	if nu != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bj:
	Cr = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[338])))
	Cs = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	nw = *(*int32)(unsafe.Add(a, uint32(Cs)+72))
	if nw == 0 {
		goto dr
	}
	Ct = m.T0[nw].(func(*base.Module, int32, int32) int32)(m, aj, nv)
	a = m.M
	bs = Ct
ds:
	if bs != 0 {
		goto dt
	}
	n = 442
	o = k
	p = aj
	q = 0
	goto d
dr:
	Cu = m.Env.PyObject_GetAttr(m, aj, nv)
	a = m.M
	bs = Cu
	goto ds
dt:
	nx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < nx {
		goto bk
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ny
	if ny != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bk:
	nz = 0
	Cv = m.G14
	Cw = m.Env.PyDict_SetItem(m, k, bs, Cv)
	a = m.M
	if Cw < nz {
		c = no
		b = bs
		d = k
		e = nz
		goto a
	}
	nA = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < nA {
		goto bl
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = nB
	if nB != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bl:
	nC = 0
	nD = 436
	nE = m.G14
	Cx = m.Env.PyDict_SetItem(m, k, nE, nE)
	a = m.M
	if Cx < nC {
		f = nD
		g = k
		h = nC
		goto b
	}
	fb = 0
	nF = m.G55
	Cy = m.Env.PyDict_SetItem(m, k, nF, nF)
	a = m.M
	if Cy < fb {
		f = nD
		g = k
		h = fb
		goto b
	}
	Cz = m.G1
	CA = *(*int32)(unsafe.Add(a, uint32(Cz)+uint32(_consts[208])))
	a1 = Fn7483(m, CA)
	a = m.M
	if a1 == 0 {
		f = 445
		g = k
		h = fb
		goto b
	}
	CB = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(CB)+uint32(_consts[337])))
	CC = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	nH = *(*int32)(unsafe.Add(a, uint32(CC)+72))
	if nH == 0 {
		goto du
	}
	CD = m.T0[nH].(func(*base.Module, int32, int32) int32)(m, a1, nG)
	a = m.M
	ak = CD
dv:
	if ak != 0 {
		goto dw
	}
	c = 445
	b = a1
	d = k
	e = 0
	goto a
du:
	CE = m.Env.PyObject_GetAttr(m, a1, nG)
	a = m.M
	ak = CE
	goto dv
dw:
	nI = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < nI {
		goto bm
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = nJ
	if nJ != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bm:
	CF = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(CF)+uint32(_consts[339])))
	CG = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	nL = *(*int32)(unsafe.Add(a, uint32(CG)+72))
	if nL == 0 {
		goto dx
	}
	CH = m.T0[nL].(func(*base.Module, int32, int32) int32)(m, ak, nK)
	a = m.M
	bt = CH
dy:
	if bt != 0 {
		goto dz
	}
	n = 445
	o = k
	p = ak
	q = 0
	goto d
dx:
	CI = m.Env.PyObject_GetAttr(m, ak, nK)
	a = m.M
	bt = CI
	goto dy
dz:
	nM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < nM {
		goto bn
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = nN
	if nN != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bn:
	nO = 0
	CJ = m.G55
	CK = m.Env.PyDict_SetItem(m, k, bt, CJ)
	a = m.M
	if !(nO <= CK) {
		c = 436
		b = bt
		d = k
		e = nO
		goto a
	}
	nP = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < nP {
		goto bo
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = nQ
	if nQ != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bo:
	fc = 0
	nR = m.G48
	CL = m.Env.PyDict_SetItem(m, k, nR, nR)
	a = m.M
	if !(fc <= CL) {
		f = 436
		g = k
		h = fc
		goto b
	}
	CM = m.G1
	CN = *(*int32)(unsafe.Add(a, uint32(CM)+uint32(_consts[208])))
	a2 = Fn7483(m, CN)
	a = m.M
	if a2 == 0 {
		f = 447
		g = k
		h = fc
		goto b
	}
	CO = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(CO)+uint32(_consts[337])))
	CP = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	nT = *(*int32)(unsafe.Add(a, uint32(CP)+72))
	if nT == 0 {
		goto dA
	}
	CQ = m.T0[nT].(func(*base.Module, int32, int32) int32)(m, a2, nS)
	a = m.M
	al = CQ
dB:
	if al != 0 {
		goto dC
	}
	c = 447
	b = a2
	d = k
	e = 0
	goto a
dA:
	CR = m.Env.PyObject_GetAttr(m, a2, nS)
	a = m.M
	al = CR
	goto dB
dC:
	nU = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < nU {
		goto bp
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = nV
	if nV != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bp:
	CS = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(CS)+uint32(_consts[340])))
	CT = *(*int32)(unsafe.Add(a, uint32(al)+4))
	nX = *(*int32)(unsafe.Add(a, uint32(CT)+72))
	if nX == 0 {
		goto dD
	}
	CU = m.T0[nX].(func(*base.Module, int32, int32) int32)(m, al, nW)
	a = m.M
	bu = CU
dE:
	if bu != 0 {
		goto dF
	}
	n = 447
	o = k
	p = al
	q = 0
	goto d
dD:
	CV = m.Env.PyObject_GetAttr(m, al, nW)
	a = m.M
	bu = CV
	goto dE
dF:
	nY = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < nY {
		goto bq
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = nZ
	if nZ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bq:
	n0 = 0
	CW = m.G48
	CX = m.Env.PyDict_SetItem(m, k, bu, CW)
	a = m.M
	if !(n0 <= CX) {
		c = 436
		b = bu
		d = k
		e = n0
		goto a
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < n1 {
		goto br
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = n2
	if n2 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
br:
	fd = 0
	n3 = m.G16
	CY = m.Env.PyDict_SetItem(m, k, n3, n3)
	a = m.M
	if !(fd <= CY) {
		f = 436
		g = k
		h = fd
		goto b
	}
	CZ = m.G1
	C0 = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[208])))
	a3 = Fn7483(m, C0)
	a = m.M
	if a3 == 0 {
		f = 449
		g = k
		h = fd
		goto b
	}
	C1 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(C1)+uint32(_consts[337])))
	C2 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	n5 = *(*int32)(unsafe.Add(a, uint32(C2)+72))
	if n5 == 0 {
		goto dG
	}
	C3 = m.T0[n5].(func(*base.Module, int32, int32) int32)(m, a3, n4)
	a = m.M
	am = C3
dH:
	if am != 0 {
		goto dI
	}
	c = 449
	b = a3
	d = k
	e = 0
	goto a
dG:
	C4 = m.Env.PyObject_GetAttr(m, a3, n4)
	a = m.M
	am = C4
	goto dH
dI:
	n6 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < n6 {
		goto bs
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = n7
	if n7 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bs:
	C5 = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[341])))
	C6 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	n9 = *(*int32)(unsafe.Add(a, uint32(C6)+72))
	if n9 == 0 {
		goto dJ
	}
	C7 = m.T0[n9].(func(*base.Module, int32, int32) int32)(m, am, n8)
	a = m.M
	bv = C7
dK:
	if bv != 0 {
		goto dL
	}
	n = 449
	o = k
	p = am
	q = 0
	goto d
dJ:
	C8 = m.Env.PyObject_GetAttr(m, am, n8)
	a = m.M
	bv = C8
	goto dK
dL:
	oa = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < oa {
		goto bt
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ob
	if ob != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bt:
	oc = 0
	od = 436
	C9 = m.G16
	Da = m.Env.PyDict_SetItem(m, k, bv, C9)
	a = m.M
	if Da < oc {
		c = od
		b = bv
		d = k
		e = oc
		goto a
	}
	oe = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < oe {
		goto bu
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = of
	if of != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bu:
	Db = m.G1
	Dc = *(*int32)(unsafe.Add(a, uint32(Db)+uint32(_consts[208])))
	a4 = Fn7483(m, Dc)
	a = m.M
	if a4 == 0 {
		f = 450
		g = k
		h = 0
		goto b
	}
	Dd = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[337])))
	De = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	oh = *(*int32)(unsafe.Add(a, uint32(De)+72))
	if oh == 0 {
		goto dM
	}
	Df = m.T0[oh].(func(*base.Module, int32, int32) int32)(m, a4, og)
	a = m.M
	an = Df
dN:
	if an != 0 {
		goto dO
	}
	c = 450
	b = a4
	d = k
	e = 0
	goto a
dM:
	Dg = m.Env.PyObject_GetAttr(m, a4, og)
	a = m.M
	an = Dg
	goto dN
dO:
	oi = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < oi {
		goto bv
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = oj
	if oj != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bv:
	Dh = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(Dh)+uint32(_consts[342])))
	Di = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ol = *(*int32)(unsafe.Add(a, uint32(Di)+72))
	if ol == 0 {
		goto dP
	}
	Dj = m.T0[ol].(func(*base.Module, int32, int32) int32)(m, an, ok)
	a = m.M
	bw = Dj
dQ:
	if bw != 0 {
		goto dR
	}
	n = 450
	o = k
	p = an
	q = 0
	goto d
dP:
	Dk = m.Env.PyObject_GetAttr(m, an, ok)
	a = m.M
	bw = Dk
	goto dQ
dR:
	om = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < om {
		goto bw
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = on
	if on != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bw:
	oo = 0
	Dl = m.G16
	Dm = m.Env.PyDict_SetItem(m, k, bw, Dl)
	a = m.M
	if Dm < oo {
		c = od
		b = bw
		d = k
		e = oo
		goto a
	}
	op = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < op {
		goto bx
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = oq
	if oq != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bx:
	Dn = m.G1
	Do = *(*int32)(unsafe.Add(a, uint32(Dn)+uint32(_consts[208])))
	a5 = Fn7483(m, Do)
	a = m.M
	if a5 == 0 {
		f = 451
		g = k
		h = 0
		goto b
	}
	Dp = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(Dp)+uint32(_consts[343])))
	Dq = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	os = *(*int32)(unsafe.Add(a, uint32(Dq)+72))
	if os == 0 {
		goto dS
	}
	Dr = m.T0[os].(func(*base.Module, int32, int32) int32)(m, a5, or)
	a = m.M
	ao = Dr
dT:
	if ao != 0 {
		goto dU
	}
	c = 451
	b = a5
	d = k
	e = 0
	goto a
dS:
	Ds = m.Env.PyObject_GetAttr(m, a5, or)
	a = m.M
	ao = Ds
	goto dT
dU:
	ot = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ot {
		goto by
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ou
	if ou != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
by:
	Dt = m.G1
	Du = *(*int32)(unsafe.Add(a, uint32(Dt)+uint32(_consts[208])))
	a6 = Fn7483(m, Du)
	a = m.M
	if a6 == 0 {
		n = 451
		o = k
		p = ao
		q = 0
		goto d
	}
	Dv = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(Dv)+uint32(_consts[343])))
	Dw = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	ow = *(*int32)(unsafe.Add(a, uint32(Dw)+72))
	if ow == 0 {
		goto dV
	}
	Dx = m.T0[ow].(func(*base.Module, int32, int32) int32)(m, a6, ov)
	a = m.M
	bx = Dx
dW:
	if bx != 0 {
		goto dX
	}
	c = 451
	b = a6
	d = k
	e = ao
	goto a
dV:
	Dy = m.Env.PyObject_GetAttr(m, a6, ov)
	a = m.M
	bx = Dy
	goto dW
dX:
	ox = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ox {
		goto bz
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = oy
	if oy != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bz:
	Dz = m.Env.PyDict_SetItem(m, k, ao, bx)
	a = m.M
	if !(0 <= Dz) {
		n = 436
		o = k
		p = ao
		q = bx
		goto d
	}
	oz = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < oz {
		goto bA
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = oA
	if oA != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bA:
	oB = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < oB {
		goto bB
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = oC
	if oC != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bB:
	oD = 452
	DA = m.G1
	DB = *(*int32)(unsafe.Add(a, uint32(DA)+uint32(_consts[208])))
	a7 = Fn7483(m, DB)
	a = m.M
	if a7 == 0 {
		f = oD
		g = k
		h = 0
		goto b
	}
	DC = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(DC)+uint32(_consts[344])))
	DD = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	oF = *(*int32)(unsafe.Add(a, uint32(DD)+72))
	if oF == 0 {
		goto dY
	}
	DE = m.T0[oF].(func(*base.Module, int32, int32) int32)(m, a7, oE)
	a = m.M
	ap = DE
dZ:
	if ap == 0 {
		f = oD
		g = k
		h = a7
		goto b
	}
	oG = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < oG {
		goto bC
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = oH
	if oH != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bC:
	oI = 452
	DG = m.G1
	DH = *(*int32)(unsafe.Add(a, uint32(DG)+uint32(_consts[208])))
	a8 = Fn7483(m, DH)
	a = m.M
	if a8 != 0 {
		goto d0
	}
	n = oI
	o = k
	p = ap
	q = 0
	goto d
dY:
	DF = m.Env.PyObject_GetAttr(m, a7, oE)
	a = m.M
	ap = DF
	goto dZ
d0:
	DI = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(DI)+uint32(_consts[344])))
	DJ = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	oK = *(*int32)(unsafe.Add(a, uint32(DJ)+72))
	if oK == 0 {
		goto d1
	}
	DK = m.T0[oK].(func(*base.Module, int32, int32) int32)(m, a8, oJ)
	a = m.M
	by = DK
d2:
	if by == 0 {
		n = oI
		o = k
		p = ap
		q = a8
		goto d
	}
	oL = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < oL {
		goto bD
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = oM
	if oM != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bD:
	DM = m.Env.PyDict_SetItem(m, k, ap, by)
	a = m.M
	if 0 <= DM {
		goto d3
	}
	c = 436
	b = by
	d = k
	e = ap
	goto a
d1:
	DL = m.Env.PyObject_GetAttr(m, a8, oJ)
	a = m.M
	by = DL
	goto d2
d3:
	oN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < oN {
		goto bE
	}
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = oO
	if oO != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bE:
	oP = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < oP {
		goto bF
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = oQ
	if oQ != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bF:
	fe = 0
	oR = m.G1
	DN = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[191])))
	DO = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[345])))
	DP = m.Env.PyDict_SetItem(m, DN, DO, k)
	a = m.M
	if !(fe <= DP) {
		f = 435
		g = k
		h = fe
		goto b
	}
	oS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < oS {
		goto bG
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = oT
	if oT != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bG:
	DQ = m.G1
	DR = *(*int32)(unsafe.Add(a, uint32(DQ)+uint32(_consts[211])))
	a9 = Fn7483(m, DR)
	a = m.M
	if a9 == 0 {
		i = 1
		j = 455
		goto c
	}
	DS = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(DS)+uint32(_consts[346])))
	DT = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	oV = *(*int32)(unsafe.Add(a, uint32(DT)+72))
	if oV == 0 {
		goto d4
	}
	DU = m.T0[oV].(func(*base.Module, int32, int32) int32)(m, a9, oU)
	a = m.M
	bz = DU
d5:
	if bz != 0 {
		goto d6
	}
	f = 455
	g = a9
	h = fe
	goto b
d4:
	DV = m.Env.PyObject_GetAttr(m, a9, oU)
	a = m.M
	bz = DV
	goto d5
d6:
	oW = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < oW {
		goto bH
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = oX
	if oX != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bH:
	em = 0
	DW = m.G1
	DX = *(*int32)(unsafe.Add(a, uint32(DW)+uint32(_consts[347])))
	DY = m.Env.PyObject_RichCompare(m, bz, DX, int32(5))
	a = m.M
	oY = Fn7485(m, DY)
	a = m.M
	if !(em <= oY) {
		c = 455
		b = bz
		d = 0
		e = em
		goto a
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < oZ {
		goto bI
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = o0
	if o0 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bI:
	if oY == 0 {
		goto j
	}
	DZ = m.G1
	D0 = *(*int32)(unsafe.Add(a, uint32(DZ)+uint32(_consts[345])))
	aq = Fn7483(m, D0)
	a = m.M
	if aq != 0 {
		goto d7
	}
	i = 1
	j = 456
	goto c
j:
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac != 0 {
		goto d8
	}
	i = 1
	j = 460
	goto c
d7:
	en = 456
	D1 = m.G1
	D2 = *(*int32)(unsafe.Add(a, uint32(D1)+uint32(_consts[208])))
	ba = Fn7483(m, D2)
	a = m.M
	if ba == 0 {
		c = en
		b = aq
		d = 0
		e = em
		goto a
	}
	D3 = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(D3)+uint32(_consts[337])))
	D4 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	o2 = *(*int32)(unsafe.Add(a, uint32(D4)+72))
	if o2 == 0 {
		goto d9
	}
	D5 = m.T0[o2].(func(*base.Module, int32, int32) int32)(m, ba, o1)
	a = m.M
	ar = D5
ea:
	if ar == 0 {
		c = en
		b = aq
		d = ba
		e = em
		goto a
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < o3 {
		goto bJ
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = o4
	if o4 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bJ:
	D7 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(D7)+uint32(_consts[341])))
	D8 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	o6 = *(*int32)(unsafe.Add(a, uint32(D8)+72))
	if o6 == 0 {
		goto eb
	}
	D9 = m.T0[o6].(func(*base.Module, int32, int32) int32)(m, ar, o5)
	a = m.M
	bA = D9
ec:
	if bA != 0 {
		goto ed
	}
	c = en
	b = aq
	d = 0
	e = ar
	goto a
d9:
	D6 = m.Env.PyObject_GetAttr(m, ba, o1)
	a = m.M
	ar = D6
	goto ea
eb:
	Ea = m.Env.PyObject_GetAttr(m, ar, o5)
	a = m.M
	bA = Ea
	goto ec
ed:
	o7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < o7 {
		goto bK
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = o8
	if o8 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bK:
	o9 = 0
	Eb = m.G35
	Ec = m.Env.PyObject_SetItem(m, aq, bA, Eb)
	a = m.M
	if !(o9 <= Ec) {
		c = en
		b = aq
		d = bA
		e = o9
		goto a
	}
	pa = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < pa {
		goto bL
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = pb
	if pb != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bL:
	pc = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < pc {
		goto bM
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = pd
	if pd != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bM:
	Ed = m.G1
	Ee = *(*int32)(unsafe.Add(a, uint32(Ed)+uint32(_consts[345])))
	co = Fn7483(m, Ee)
	a = m.M
	if co == 0 {
		i = 1
		j = 457
		goto c
	}
	pe = 0
	pf = m.G35
	Ef = m.Env.PyObject_SetItem(m, co, pf, pf)
	a = m.M
	if !(pe <= Ef) {
		f = 457
		g = co
		h = pe
		goto b
	}
	pg = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < pg {
		goto j
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = ph
	if ph != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	goto j
d8:
	pi = 0
	ff = 460
	pj = m.G1
	Eg = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[348])))
	Eh = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[221])))
	Ei = m.Env.PyDict_SetItem(m, ac, Eg, Eh)
	a = m.M
	if !(pi <= Ei) {
		f = ff
		g = ac
		h = pi
		goto b
	}
	pk = 0
	pl = m.G1
	Ej = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[247])))
	Ek = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[333])))
	El = m.Env.PyDict_SetItem(m, ac, Ej, Ek)
	a = m.M
	if !(pk <= El) {
		f = ff
		g = ac
		h = pk
		goto b
	}
	pm = 0
	dO = m.G1
	Em = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[349])))
	En = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[249])))
	Eo = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[191])))
	Ep = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[350])))
	bb = Fn7482(m, dO+877920, Em, pm, En, Eo, Ep)
	a = m.M
	if bb == 0 {
		f = ff
		g = ac
		h = pm
		goto b
	}
	Eq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+76)) = ac
	dP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dP {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dP + 1
	if dP == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dP
	if dP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
O:
	pn = 0
	po = m.G1
	Er = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[191])))
	Es = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[349])))
	Et = m.Env.PyDict_SetItem(m, Er, Es, bb)
	a = m.M
	if !(pn <= Et) {
		c = 460
		b = bb
		d = pn
		e = 0
		goto a
	}
	pp = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < pp {
		goto bN
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = pq
	if pq != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bN:
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		i = 1
		j = 500
		goto c
	}
	pr = 0
	fg = 500
	ps = m.G1
	Eu = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[251])))
	Ev = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[221])))
	Ew = m.Env.PyDict_SetItem(m, ad, Eu, Ev)
	a = m.M
	if !(pr <= Ew) {
		c = fg
		b = ad
		d = pr
		e = 0
		goto a
	}
	pt = 0
	pu = m.G1
	Ex = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[247])))
	Ey = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[225])))
	Ez = m.Env.PyDict_SetItem(m, ad, Ex, Ey)
	a = m.M
	if !(pt <= Ez) {
		c = fg
		b = ad
		d = pt
		e = 0
		goto a
	}
	pv = 0
	dQ = m.G1
	EA = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[351])))
	EB = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[249])))
	EC = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[191])))
	ED = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[352])))
	bc = Fn7482(m, dQ+877936, EA, pv, EB, EC, ED)
	a = m.M
	if bc == 0 {
		c = fg
		b = ad
		d = 0
		e = pv
		goto a
	}
	EE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+76)) = ad
	dR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dR {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dR + 1
	if dR == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dR
	if dR != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
P:
	fh = 0
	pw = m.G1
	EF = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[191])))
	EG = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[351])))
	EH = m.Env.PyDict_SetItem(m, EF, EG, bc)
	a = m.M
	if !(fh <= EH) {
		f = 500
		g = bc
		h = fh
		goto b
	}
	px = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < px {
		goto bO
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = py
	if py != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bO:
	s = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if s == 0 {
		i = 1
		j = 510
		goto c
	}
	EI = m.G1
	EJ = *(*int32)(unsafe.Add(a, uint32(EI)+uint32(_consts[295])))
	cp = Fn7483(m, EJ)
	a = m.M
	if cp == 0 {
		f = 510
		g = s
		h = fh
		goto b
	}
	pz = 0
	as = 510
	EK = m.G1
	EL = *(*int32)(unsafe.Add(a, uint32(EK)+uint32(_consts[294])))
	EM = m.Env.PyDict_SetItem(m, s, EL, cp)
	a = m.M
	if EM < pz {
		c = as
		b = cp
		d = s
		e = pz
		goto a
	}
	pA = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < pA {
		goto bP
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = pB
	if pB != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
bP:
	EN = m.G1
	EO = *(*int32)(unsafe.Add(a, uint32(EN)+uint32(_consts[298])))
	cq = Fn7483(m, EO)
	a = m.M
	if cq == 0 {
		f = 511
		g = s
		h = 0
		goto b
	}
	pC = 0
	EP = m.G1
	EQ = *(*int32)(unsafe.Add(a, uint32(EP)+uint32(_consts[297])))
	ER = m.Env.PyDict_SetItem(m, s, EQ, cq)
	a = m.M
	if ER < pC {
		c = as
		b = cq
		d = s
		e = pC
		goto a
	}
	pD = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < pD {
		goto bQ
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = pE
	if pE != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
bQ:
	ES = m.G1
	ET = *(*int32)(unsafe.Add(a, uint32(ES)+uint32(_consts[301])))
	cr = Fn7483(m, ET)
	a = m.M
	if cr == 0 {
		f = 512
		g = s
		h = 0
		goto b
	}
	pF = 0
	EU = m.G1
	EV = *(*int32)(unsafe.Add(a, uint32(EU)+uint32(_consts[300])))
	EW = m.Env.PyDict_SetItem(m, s, EV, cr)
	a = m.M
	if EW < pF {
		c = as
		b = cr
		d = s
		e = pF
		goto a
	}
	pG = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < pG {
		goto bR
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = pH
	if pH != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
bR:
	EX = m.G1
	EY = *(*int32)(unsafe.Add(a, uint32(EX)+uint32(_consts[304])))
	cs = Fn7483(m, EY)
	a = m.M
	if cs == 0 {
		f = 513
		g = s
		h = 0
		goto b
	}
	pI = 0
	EZ = m.G1
	E0 = *(*int32)(unsafe.Add(a, uint32(EZ)+uint32(_consts[303])))
	E1 = m.Env.PyDict_SetItem(m, s, E0, cs)
	a = m.M
	if E1 < pI {
		c = as
		b = cs
		d = s
		e = pI
		goto a
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < pJ {
		goto bS
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = pK
	if pK != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
bS:
	E2 = m.G1
	E3 = *(*int32)(unsafe.Add(a, uint32(E2)+uint32(_consts[307])))
	ct = Fn7483(m, E3)
	a = m.M
	if ct == 0 {
		f = 514
		g = s
		h = 0
		goto b
	}
	pL = 0
	E4 = m.G1
	E5 = *(*int32)(unsafe.Add(a, uint32(E4)+uint32(_consts[306])))
	E6 = m.Env.PyDict_SetItem(m, s, E5, ct)
	a = m.M
	if E6 < pL {
		c = as
		b = ct
		d = s
		e = pL
		goto a
	}
	pM = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < pM {
		goto bT
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = pN
	if pN != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
bT:
	E7 = m.G1
	E8 = *(*int32)(unsafe.Add(a, uint32(E7)+uint32(_consts[310])))
	cu = Fn7483(m, E8)
	a = m.M
	if cu == 0 {
		f = 515
		g = s
		h = 0
		goto b
	}
	pO = 0
	E9 = m.G1
	Fa = *(*int32)(unsafe.Add(a, uint32(E9)+uint32(_consts[309])))
	Fb = m.Env.PyDict_SetItem(m, s, Fa, cu)
	a = m.M
	if Fb < pO {
		c = as
		b = cu
		d = s
		e = pO
		goto a
	}
	pP = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < pP {
		goto bU
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = pQ
	if pQ != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
bU:
	Fc = m.G1
	Fd = *(*int32)(unsafe.Add(a, uint32(Fc)+uint32(_consts[313])))
	cv = Fn7483(m, Fd)
	a = m.M
	if cv == 0 {
		f = 516
		g = s
		h = 0
		goto b
	}
	pR = 0
	Fe = m.G1
	Ff = *(*int32)(unsafe.Add(a, uint32(Fe)+uint32(_consts[312])))
	Fg = m.Env.PyDict_SetItem(m, s, Ff, cv)
	a = m.M
	if Fg < pR {
		c = as
		b = cv
		d = s
		e = pR
		goto a
	}
	pS = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < pS {
		goto bV
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = pT
	if pT != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
bV:
	Fh = m.G1
	Fi = *(*int32)(unsafe.Add(a, uint32(Fh)+uint32(_consts[325])))
	cw = Fn7483(m, Fi)
	a = m.M
	if cw == 0 {
		f = 517
		g = s
		h = 0
		goto b
	}
	pU = 0
	Fj = m.G1
	Fk = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[324])))
	Fl = m.Env.PyDict_SetItem(m, s, Fk, cw)
	a = m.M
	if Fl < pU {
		c = as
		b = cw
		d = s
		e = pU
		goto a
	}
	pV = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < pV {
		goto bW
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = pW
	if pW != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
bW:
	Fm = m.G1
	Fn = *(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[328])))
	cx = Fn7483(m, Fn)
	a = m.M
	if cx == 0 {
		f = 518
		g = s
		h = 0
		goto b
	}
	pX = 0
	Fo = m.G1
	Fp = *(*int32)(unsafe.Add(a, uint32(Fo)+uint32(_consts[327])))
	Fq = m.Env.PyDict_SetItem(m, s, Fp, cx)
	a = m.M
	if Fq < pX {
		c = as
		b = cx
		d = s
		e = pX
		goto a
	}
	pY = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < pY {
		goto bX
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = pZ
	if pZ != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
bX:
	fi = 0
	p0 = m.G1
	Fr = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[191])))
	Fs = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[353])))
	Ft = m.Env.PyDict_SetItem(m, Fr, Fs, s)
	a = m.M
	if !(fi <= Ft) {
		f = 509
		g = s
		h = fi
		goto b
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < p1 {
		goto bY
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = p2
	if p2 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bY:
	Fu = m.G1
	Fv = *(*int32)(unsafe.Add(a, uint32(Fu)+uint32(_consts[217])))
	bB = Fn7483(m, Fv)
	a = m.M
	if bB == 0 {
		i = 1
		j = 521
		goto c
	}
	Fw = m.G1
	Fx = *(*int32)(unsafe.Add(a, uint32(Fw)+uint32(_consts[274])))
	cy = Fn7483(m, Fx)
	a = m.M
	if cy == 0 {
		f = 521
		g = bB
		h = fi
		goto b
	}
	bC = Fn7486(m, bB, cy)
	a = m.M
	if bC == 0 {
		fm = cy
		fn = bB
		goto m
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < p3 {
		goto bZ
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = p4
	if p4 != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bZ:
	p5 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < p5 {
		goto b0
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = p6
	if p6 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
b0:
	Fy = m.G1
	Fz = *(*int32)(unsafe.Add(a, uint32(Fy)+uint32(_consts[218])))
	cz = Fn7483(m, Fz)
	a = m.M
	if cz == 0 {
		r6 = bC
		goto am
	}
	bD = Fn7486(m, bC, cz)
	a = m.M
	if bD == 0 {
		r4 = cz
		r5 = bC
		goto an
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < p7 {
		goto b1
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = p8
	if p8 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
b1:
	p9 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < p9 {
		goto b2
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = qa
	if qa != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
b2:
	FA = m.G1
	FB = *(*int32)(unsafe.Add(a, uint32(FA)+uint32(_consts[279])))
	cA = Fn7483(m, FB)
	a = m.M
	if cA == 0 {
		r3 = bD
		goto ao
	}
	bE = Fn7486(m, bD, cA)
	a = m.M
	if bE == 0 {
		fm = cA
		fn = bD
		goto m
	}
	qb = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < qb {
		goto b3
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = qc
	if qc != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
b3:
	qd = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < qd {
		goto b4
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = qe
	if qe != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
b4:
	FC = m.G1
	FD = *(*int32)(unsafe.Add(a, uint32(FC)+uint32(_consts[282])))
	cB = Fn7483(m, FD)
	a = m.M
	if cB == 0 {
		r6 = bE
		goto am
	}
	bF = Fn7486(m, bE, cB)
	a = m.M
	if bF == 0 {
		r4 = cB
		r5 = bE
		goto an
	}
	qf = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < qf {
		goto b5
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = qg
	if qg != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
b5:
	qh = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < qh {
		goto b6
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = qi
	if qi != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
b6:
	FE = m.G1
	FF = *(*int32)(unsafe.Add(a, uint32(FE)+uint32(_consts[219])))
	cC = Fn7483(m, FF)
	a = m.M
	if cC == 0 {
		r3 = bF
		goto ao
	}
	cD = Fn7486(m, bF, cC)
	a = m.M
	if cD == 0 {
		fm = cC
		fn = bF
		goto m
	}
	qj = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < qj {
		goto b7
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = qk
	if qk != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
b7:
	ql = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ql {
		goto b8
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = qm
	if qm != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
b8:
	fj = 0
	qn = m.G1
	FG = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[191])))
	FH = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[354])))
	FI = m.Env.PyDict_SetItem(m, FG, FH, cD)
	a = m.M
	if !(fj <= FI) {
		n = 521
		o = fj
		p = cD
		q = 0
		goto d
	}
	qo = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < qo {
		goto b9
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = qp
	if qp != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
b9:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		i = 1
		j = 524
		goto c
	}
	FJ = m.G1
	FK = *(*int32)(unsafe.Add(a, uint32(FJ)+uint32(_consts[217])))
	bG = Fn7483(m, FK)
	a = m.M
	if bG == 0 {
		n = 524
		o = fj
		p = t
		q = 0
		goto d
	}
	bH = 524
	FL = m.G1
	FM = *(*int32)(unsafe.Add(a, uint32(FL)+uint32(_consts[272])))
	cE = Fn7483(m, FM)
	a = m.M
	if cE == 0 {
		c = bH
		b = bG
		d = 0
		e = t
		goto a
	}
	FN = m.Env.PyDict_SetItem(m, t, bG, cE)
	a = m.M
	if FN < 0 {
		c = bH
		b = bG
		d = cE
		e = t
		goto a
	}
	qq = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < qq {
		goto ca
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = qr
	if qr != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
ca:
	qs = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < qs {
		goto cb
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = qt
	if qt != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
cb:
	qu = 0
	FO = m.G1
	FP = *(*int32)(unsafe.Add(a, uint32(FO)+uint32(_consts[274])))
	bI = Fn7483(m, FP)
	a = m.M
	if bI == 0 {
		n = 525
		o = 0
		p = t
		q = qu
		goto d
	}
	FQ = m.G1
	FR = *(*int32)(unsafe.Add(a, uint32(FQ)+uint32(_consts[275])))
	cF = Fn7483(m, FR)
	a = m.M
	if cF == 0 {
		n = 525
		o = bI
		p = t
		q = qu
		goto d
	}
	FS = m.Env.PyDict_SetItem(m, t, bI, cF)
	a = m.M
	if FS < 0 {
		c = bH
		b = cF
		d = bI
		e = t
		goto a
	}
	qv = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < qv {
		goto cc
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = qw
	if qw != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
cc:
	qx = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < qx {
		goto cd
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = qy
	if qy != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
cd:
	FT = m.G1
	FU = *(*int32)(unsafe.Add(a, uint32(FT)+uint32(_consts[218])))
	bJ = Fn7483(m, FU)
	a = m.M
	if bJ == 0 {
		cL = 526
		cM = t
		goto h
	}
	FV = m.G1
	FW = *(*int32)(unsafe.Add(a, uint32(FV)+uint32(_consts[277])))
	cG = Fn7483(m, FW)
	a = m.M
	if cG == 0 {
		c = 526
		b = bJ
		d = 0
		e = t
		goto a
	}
	FX = m.Env.PyDict_SetItem(m, t, bJ, cG)
	a = m.M
	if FX < 0 {
		c = bH
		b = bJ
		d = cG
		e = t
		goto a
	}
	qz = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < qz {
		goto ce
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = qA
	if qA != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
ce:
	qB = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < qB {
		goto cf
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = qC
	if qC != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
cf:
	qD = 0
	FY = m.G1
	FZ = *(*int32)(unsafe.Add(a, uint32(FY)+uint32(_consts[279])))
	bK = Fn7483(m, FZ)
	a = m.M
	if bK == 0 {
		n = 527
		o = 0
		p = t
		q = qD
		goto d
	}
	F0 = m.G1
	F1 = *(*int32)(unsafe.Add(a, uint32(F0)+uint32(_consts[280])))
	cH = Fn7483(m, F1)
	a = m.M
	if cH == 0 {
		n = 527
		o = bK
		p = t
		q = qD
		goto d
	}
	F2 = m.Env.PyDict_SetItem(m, t, bK, cH)
	a = m.M
	if F2 < 0 {
		c = bH
		b = cH
		d = bK
		e = t
		goto a
	}
	qE = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < qE {
		goto cg
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = qF
	if qF != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
cg:
	qG = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < qG {
		goto ch
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = qH
	if qH != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
ch:
	F3 = m.G1
	F4 = *(*int32)(unsafe.Add(a, uint32(F3)+uint32(_consts[282])))
	bL = Fn7483(m, F4)
	a = m.M
	if bL == 0 {
		cL = 528
		cM = t
		goto h
	}
	F5 = m.G1
	F6 = *(*int32)(unsafe.Add(a, uint32(F5)+uint32(_consts[283])))
	cI = Fn7483(m, F6)
	a = m.M
	if cI == 0 {
		c = 528
		b = bL
		d = 0
		e = t
		goto a
	}
	F7 = m.Env.PyDict_SetItem(m, t, bL, cI)
	a = m.M
	if F7 < 0 {
		c = bH
		b = bL
		d = cI
		e = t
		goto a
	}
	qI = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < qI {
		goto ci
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = qJ
	if qJ != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ci:
	qK = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < qK {
		goto cj
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = qL
	if qL != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
cj:
	qM = 0
	F8 = m.G1
	F9 = *(*int32)(unsafe.Add(a, uint32(F8)+uint32(_consts[219])))
	bM = Fn7483(m, F9)
	a = m.M
	if bM == 0 {
		n = 529
		o = 0
		p = t
		q = qM
		goto d
	}
	Ga = m.G1
	Gb = *(*int32)(unsafe.Add(a, uint32(Ga)+uint32(_consts[285])))
	cJ = Fn7483(m, Gb)
	a = m.M
	if cJ == 0 {
		n = 529
		o = bM
		p = t
		q = qM
		goto d
	}
	Gc = m.Env.PyDict_SetItem(m, t, bM, cJ)
	a = m.M
	if !(0 <= Gc) {
		c = bH
		b = cJ
		d = bM
		e = t
		goto a
	}
	qN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < qN {
		goto ck
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = qO
	if qO != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ck:
	qP = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < qP {
		goto cl
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = qQ
	if qQ != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
cl:
	fk = 0
	qR = m.G1
	Gd = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[191])))
	Ge = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[355])))
	Gf = m.Env.PyDict_SetItem(m, Gd, Ge, t)
	a = m.M
	if !(fk <= Gf) {
		n = 523
		o = fk
		p = t
		q = 0
		goto d
	}
	qS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < qS {
		goto cm
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = qT
	if qT != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
cm:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		i = 1
		j = 533
		goto c
	}
	Gg = m.G1
	Gh = *(*int32)(unsafe.Add(a, uint32(Gg)+uint32(_consts[212])))
	bd = Fn7483(m, Gh)
	a = m.M
	if bd == 0 {
		r2 = fk
		goto ap
	}
	Gi = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(Gi)+uint32(_consts[356])))
	Gj = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	qV = *(*int32)(unsafe.Add(a, uint32(Gj)+72))
	if qV == 0 {
		goto ee
	}
	Gk = m.T0[qV].(func(*base.Module, int32, int32) int32)(m, bd, qU)
	a = m.M
	at = Gk
ef:
	if at != 0 {
		goto eg
	}
	c = 533
	b = bd
	d = 0
	e = r
	goto a
ee:
	Gl = m.Env.PyObject_GetAttr(m, bd, qU)
	a = m.M
	at = Gl
	goto ef
eg:
	qW = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < qW {
		goto cn
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = qX
	if qX != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
cn:
	Gm = m.G1
	Gn = *(*int32)(unsafe.Add(a, uint32(Gm)+uint32(_consts[208])))
	be = Fn7483(m, Gn)
	a = m.M
	if be == 0 {
		r2 = at
		goto ap
	}
	Go = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[357])))
	Gp = *(*int32)(unsafe.Add(a, uint32(be)+4))
	qZ = *(*int32)(unsafe.Add(a, uint32(Gp)+72))
	if qZ == 0 {
		goto eh
	}
	Gq = m.T0[qZ].(func(*base.Module, int32, int32) int32)(m, be, qY)
	a = m.M
	bN = Gq
ei:
	if bN != 0 {
		goto ej
	}
	c = 533
	b = be
	d = at
	e = r
	goto a
eh:
	Gr = m.Env.PyObject_GetAttr(m, be, qY)
	a = m.M
	bN = Gr
	goto ei
ej:
	q0 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < q0 {
		goto co
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = q1
	if q1 != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
co:
	Gs = m.Env.PyDict_SetItem(m, r, at, bN)
	a = m.M
	if !(0 <= Gs) {
		n = 533
		o = at
		p = r
		q = bN
		goto d
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < q2 {
		goto cp
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = q3
	if q3 != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
cp:
	q4 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < q4 {
		goto cq
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = q5
	if q5 != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
cq:
	eo = 534
	q6 = 0
	Gt = m.G1
	Gu = *(*int32)(unsafe.Add(a, uint32(Gt)+uint32(_consts[208])))
	bf = Fn7483(m, Gu)
	a = m.M
	if bf == 0 {
		n = eo
		o = 0
		p = r
		q = q6
		goto d
	}
	Gv = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[357])))
	Gw = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	q8 = *(*int32)(unsafe.Add(a, uint32(Gw)+72))
	if q8 == 0 {
		goto ek
	}
	Gx = m.T0[q8].(func(*base.Module, int32, int32) int32)(m, bf, q7)
	a = m.M
	au = Gx
el:
	if au != 0 {
		goto em
	}
	n = eo
	o = 0
	p = r
	q = bf
	goto d
ek:
	Gy = m.Env.PyObject_GetAttr(m, bf, q7)
	a = m.M
	au = Gy
	goto el
em:
	q9 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < q9 {
		goto cr
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = ra
	if ra != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
cr:
	Gz = m.G1
	GA = *(*int32)(unsafe.Add(a, uint32(Gz)+uint32(_consts[208])))
	bg = Fn7483(m, GA)
	a = m.M
	if bg == 0 {
		n = eo
		o = au
		p = r
		q = q6
		goto d
	}
	GB = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(GB)+uint32(_consts[357])))
	GC = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	rc = *(*int32)(unsafe.Add(a, uint32(GC)+72))
	if rc == 0 {
		goto en
	}
	GD = m.T0[rc].(func(*base.Module, int32, int32) int32)(m, bg, rb)
	a = m.M
	bO = GD
eo:
	if bO != 0 {
		goto ep
	}
	n = eo
	o = au
	p = r
	q = bg
	goto d
en:
	GE = m.Env.PyObject_GetAttr(m, bg, rb)
	a = m.M
	bO = GE
	goto eo
ep:
	rd = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < rd {
		goto cs
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = re
	if re != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
cs:
	GF = m.Env.PyDict_SetItem(m, r, au, bO)
	a = m.M
	if !(0 <= GF) {
		c = 533
		b = bO
		d = au
		e = r
		goto a
	}
	rf = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < rf {
		goto ct
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = rg
	if rg != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ct:
	rh = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < rh {
		goto cu
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ri
	if ri != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
cu:
	GG = m.G1
	GH = *(*int32)(unsafe.Add(a, uint32(GG)+uint32(_consts[212])))
	bh = Fn7483(m, GH)
	a = m.M
	if bh == 0 {
		cL = 536
		cM = r
		goto h
	}
	GI = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(GI)+uint32(_consts[341])))
	GJ = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	rk = *(*int32)(unsafe.Add(a, uint32(GJ)+72))
	if rk == 0 {
		goto eq
	}
	GK = m.T0[rk].(func(*base.Module, int32, int32) int32)(m, bh, rj)
	a = m.M
	bP = GK
er:
	if bP != 0 {
		goto es
	}
	c = 536
	b = bh
	d = 0
	e = r
	goto a
eq:
	GL = m.Env.PyObject_GetAttr(m, bh, rj)
	a = m.M
	bP = GL
	goto er
es:
	rl = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < rl {
		goto cv
	}
	rm = rl + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = rm
	if rm != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
cv:
	rn = 0
	GM = m.G16
	GN = m.Env.PyDict_SetItem(m, r, bP, GM)
	a = m.M
	if !(rn <= GN) {
		n = 533
		o = bP
		p = r
		q = rn
		goto d
	}
	ro = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ro {
		goto cw
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = rp
	if rp != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
cw:
	rq = 537
	rr = 0
	GO = m.G1
	GP = *(*int32)(unsafe.Add(a, uint32(GO)+uint32(_consts[212])))
	bi = Fn7483(m, GP)
	a = m.M
	if bi == 0 {
		n = rq
		o = 0
		p = r
		q = rr
		goto d
	}
	GQ = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(GQ)+uint32(_consts[342])))
	GR = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	rt = *(*int32)(unsafe.Add(a, uint32(GR)+72))
	if rt == 0 {
		goto et
	}
	GS = m.T0[rt].(func(*base.Module, int32, int32) int32)(m, bi, rs)
	a = m.M
	bQ = GS
eu:
	if bQ != 0 {
		goto ev
	}
	n = rq
	o = bi
	p = r
	q = rr
	goto d
et:
	GT = m.Env.PyObject_GetAttr(m, bi, rs)
	a = m.M
	bQ = GT
	goto eu
ev:
	ru = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ru {
		goto cx
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = rv
	if rv != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
cx:
	rw = 0
	fl = 533
	GU = m.G16
	GV = m.Env.PyDict_SetItem(m, r, bQ, GU)
	a = m.M
	if GV < rw {
		c = fl
		b = bQ
		d = rw
		e = r
		goto a
	}
	rx = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < rx {
		goto cy
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ry
	if ry != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
cy:
	GW = m.G1
	GX = *(*int32)(unsafe.Add(a, uint32(GW)+uint32(_consts[208])))
	bj = Fn7483(m, GX)
	a = m.M
	if bj == 0 {
		cL = 539
		cM = r
		goto h
	}
	GY = m.G1
	rz = *(*int32)(unsafe.Add(a, uint32(GY)+uint32(_consts[337])))
	GZ = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	rA = *(*int32)(unsafe.Add(a, uint32(GZ)+72))
	if rA == 0 {
		goto ew
	}
	G2 = m.T0[rA].(func(*base.Module, int32, int32) int32)(m, bj, rz)
	a = m.M
	av = G2
ex:
	if av != 0 {
		goto ey
	}
	c = 539
	b = bj
	d = 0
	e = r
	goto a
ew:
	G4 = m.Env.PyObject_GetAttr(m, bj, rz)
	a = m.M
	av = G4
	goto ex
ey:
	rB = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < rB {
		goto cz
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = rC
	if rC != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
cz:
	G5 = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(G5)+uint32(_consts[341])))
	G9 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	rE = *(*int32)(unsafe.Add(a, uint32(G9)+72))
	if rE == 0 {
		goto ez
	}
	Ha = m.T0[rE].(func(*base.Module, int32, int32) int32)(m, av, rD)
	a = m.M
	bR = Ha
eA:
	if bR != 0 {
		goto eB
	}
	n = 539
	o = av
	p = r
	q = 0
	goto d
ez:
	Hb = m.Env.PyObject_GetAttr(m, av, rD)
	a = m.M
	bR = Hb
	goto eA
eB:
	rF = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < rF {
		goto cA
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = rG
	if rG != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cA:
	rH = 0
	Hc = m.G16
	Hd = m.Env.PyDict_SetItem(m, r, bR, Hc)
	a = m.M
	if Hd < rH {
		c = fl
		b = bR
		d = rH
		e = r
		goto a
	}
	rI = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < rI {
		goto cB
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = rJ
	if rJ != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
cB:
	He = m.G1
	Hf = *(*int32)(unsafe.Add(a, uint32(He)+uint32(_consts[208])))
	bk = Fn7483(m, Hf)
	a = m.M
	if bk == 0 {
		cL = 540
		cM = r
		goto h
	}
	Hg = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(Hg)+uint32(_consts[337])))
	Hh = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	rL = *(*int32)(unsafe.Add(a, uint32(Hh)+72))
	if rL == 0 {
		goto eC
	}
	Hi = m.T0[rL].(func(*base.Module, int32, int32) int32)(m, bk, rK)
	a = m.M
	aw = Hi
eD:
	if aw != 0 {
		goto eE
	}
	c = 540
	b = bk
	d = 0
	e = r
	goto a
eC:
	Hj = m.Env.PyObject_GetAttr(m, bk, rK)
	a = m.M
	aw = Hj
	goto eD
eE:
	rM = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < rM {
		goto cC
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = rN
	if rN != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
cC:
	Hk = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(Hk)+uint32(_consts[342])))
	Hl = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	rP = *(*int32)(unsafe.Add(a, uint32(Hl)+72))
	if rP == 0 {
		goto eF
	}
	Hm = m.T0[rP].(func(*base.Module, int32, int32) int32)(m, aw, rO)
	a = m.M
	bS = Hm
eG:
	if bS != 0 {
		goto eH
	}
	n = 540
	o = aw
	p = r
	q = 0
	goto d
eF:
	Hn = m.Env.PyObject_GetAttr(m, aw, rO)
	a = m.M
	bS = Hn
	goto eG
eH:
	rQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < rQ {
		goto cD
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = rR
	if rR != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
cD:
	Ho = m.G16
	Hp = m.Env.PyDict_SetItem(m, r, bS, Ho)
	a = m.M
	if !(0 <= Hp) {
		c = fl
		b = bS
		d = 0
		e = r
		goto a
	}
	rS = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < rS {
		goto cE
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = rT
	if rT != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
cE:
	rU = 0
	rV = m.G1
	Hq = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[191])))
	Hr = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[358])))
	Hs = m.Env.PyDict_SetItem(m, Hq, Hr, r)
	a = m.M
	if !(rU <= Hs) {
		n = 532
		o = rU
		p = r
		q = 0
		goto d
	}
	rW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < rW {
		goto cF
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = rX
	if rX != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
cF:
	cK = m.Env.PyDict_New(m)
	a = m.M
	if cK == 0 {
		goto f
	}
	rY = 0
	rZ = m.G1
	Ht = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[191])))
	Hu = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[359])))
	Hv = m.Env.PyDict_SetItem(m, Ht, Hu, cK)
	a = m.M
	if !(rY <= Hv) {
		n = 1
		o = rY
		p = cK
		q = 0
		goto d
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < r0 {
		ax = l
		goto g
	}
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = r1
	if r1 != 0 {
		ax = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
	ax = l
	goto g
cK:
	HD = m.Env.PyErr_Occurred(m)
	a = m.M
	if HD != 0 {
		ax = l
		goto g
	}
	HE = m.G1
	HF = m.G3
	HG = *(*int32)(unsafe.Add(a, uint32(HF)))
	m.Env.PyErr_SetString(m, HG, HE+17743)
	a = m.M
	ax = l
	goto g
cM:
	so = 0
	goto cN
}
func Fn8728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, ab, b, ac, n, o, v, p, w, q, x, ad, ae, af, h, ag int32
	var ah, ai, i, y, z, r, A, s, B, t, C, aj, D, d, e, c int32
	var ak, E, al, j, am, an, ao, k, F, G, l, H, I, J, ap, K int32
	var L, aq, N, ar, O, as, at, P, Q, R, S, T, U, f, V, W int32
	var X, Y, Z, aa, g int32
	var au int64
	_, _ = ai, ao
	u = 0
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ac = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[360])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	if l3 == u {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto h
	}
	switch l2 + -2 {
	case 0:
		goto i
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27635
	am = m.G15
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, j+124861, b)
	a = m.M
a:
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if k == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < H {
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	if I != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	J = m.G1
	Fn8573(m, J+88764, 895, J+1635)
	a = m.M
	g = 0
b:
	m.G0 = b + 80
	return g
j:
	L = 0
	if L <= K {
		goto o
	}
	T = 896
p:
	U = m.G1
	Fn8573(m, U+88764, T, U+1635)
	a = m.M
	f = L
k:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto l
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if e == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if d == 0 {
		g = f
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		g = f
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		g = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = f
	goto b
q:
	ap = m.Env.PyObject_SetAttr(m, c, D, e)
	a = m.M
	K = ap
	goto j
g:
	aj = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[361])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ak)+76))
	if E == 0 {
		goto q
	}
	al = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, c, D, e)
	a = m.M
	K = al
	goto j
h:
	if l2 != 3 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	goto g
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if i == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < w {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = w + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < x {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = x + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	ad = m.G1
	ae = Fn8678(m, l3, l1+l2<<2, b+56, b+72, l2+-2, n, ad+94045)
	a = m.M
	if ae < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if af != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 27635
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, h+124861, b+32)
	a = m.M
	goto c
m:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < v {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = v + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	goto i
o:
	aq = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[362])))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(ar)+76))
	if O == 0 {
		goto x
	}
	as = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, c, N, d)
	a = m.M
	P = as
y:
	if 0 <= P {
		goto z
	}
	T = 897
	goto p
x:
	at = m.Env.PyObject_SetAttr(m, c, N, d)
	a = m.M
	P = at
	goto y
z:
	Q = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		f = Q
		goto k
	}
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
	f = S
	goto k
}
