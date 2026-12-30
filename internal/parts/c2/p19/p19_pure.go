//go:build !arm64 && !amd64

package p19

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p18"
	"unsafe"
)

func Fn1761(m *base.Module, l0 int32) int32 {
	a := m.M
	var EK, b, EL, ma, EM, EN, EO, mb, mc, hY, j3, md, me, mf, mg, mh int32
	var mi, j4, EP, EQ, ER, ES, j5, mj, j6, mk, ET, ml, j7, EU, mm, EV int32
	var mn, mo, mp, mq, mr, ms, mt, j8, ap, fm, mu, mv, j9, EW, EX, dC int32
	var hZ, cq, EY, EZ, mw, mx, E0, my, mz, ka, fn, E1, E2, kb, h0, kc int32
	var kd, h1, h2, ke, kf, h3, kg, E3, E4, mA, mB, h4, E5, h5, mC, mD int32
	var E6, mE, mF, kh, h6, mG, E7, mH, mI, ki, kj, mJ, mK, mL, mM, mN int32
	var kk, fo, mO, E8, E9, Fa, mP, Fb, mQ, h7, Fc, mR, Fd, mS, Fe, mT int32
	var Ff, Fg, mU, fp, mV, mW, mX, mY, Fh, Fi, mZ, Fj, Fk, m0, Fl, fq int32
	var fr, m1, m2, m3, m4, m5, Fm, m6, Fn, Fo, kl, Fp, m7, Fq, Fr, Fs int32
	var km, Ft, Fu, Fv, Fw, kn, Fx, Fy, m8, Fz, FA, FB, FC, FD, FE, FF int32
	var FG, FH, g, FI, fs, FJ, FK, dD, m9, FL, FM, FN, na, nb, nc, FO int32
	var ko, FP, cr, nd, FQ, ne, dE, nf, FR, FS, FT, ng, nh, ni, nj, kp int32
	var FU, FV, kq, FW, bc, nk, nl, h8, nm, dF, nn, FX, FY, FZ, no, np int32
	var dG, nq, F0, F1, F2, nr, ns, nt, nu, F3, nv, kr, cs, nw, F4, nx int32
	var dH, ny, F5, F6, F7, nz, nA, nB, nC, ks, F8, F9, kt, Ga, bd, nD int32
	var nE, h9, nF, dI, nG, Gb, Gc, Gd, nH, nI, dJ, nJ, Ge, Gf, Gg, nK int32
	var nL, nM, nN, ku, Gh, kv, Gi, aq, kw, nO, nP, dK, nQ, dL, nR, Gj int32
	var Gk, Gl, nS, nT, dM, nU, Gm, Gn, Go, nV, nW, dN, nX, Gp, Gq, Gr int32
	var nY, nZ, n0, n1, ft, Gs, Gt, Gu, Gv, kx, Gw, Z, ia, n2, n3, n4 int32
	var bV, n5, dO, n6, Gx, Gy, Gz, n7, n8, dP, n9, GA, GB, GC, oa, ob int32
	var dQ, oc, GD, GE, GF, od, oe, dR, of, GG, GH, GI, og, oh, oi, oj int32
	var ok, GJ, ky, GK, ct, ol, GL, om, dS, on, GM, GN, GO, oo, op, oq int32
	var or, bW, GP, GQ, GR, GS, GT, GU, GV, GW, os, dT, cu, GX, GY, GZ int32
	var G2, G4, G9, Ha, kz, ot, dU, Hb, Hc, Hd, ou, ov, ow, ox, oy, kA int32
	var He, kB, Hf, ar, kC, oz, oA, dV, oB, dW, oC, Hg, Hh, Hi, oD, oE int32
	var dX, oF, Hj, Hk, Hl, oG, oH, dY, oI, Hm, Hn, Ho, oJ, oK, oL, oM int32
	var ib, Hp, Hq, Hr, kD, Hs, as, kE, oN, oO, dZ, oP, d0, oQ, Ht, Hu int32
	var Hv, oR, oS, d1, oT, Hw, Hx, Hy, oU, oV, d2, oW, Hz, HA, HB, oX int32
	var oY, oZ, o0, kF, HC, HD, HE, cv, o1, HF, o2, d3, o3, HG, HH, HI int32
	var o4, o5, o6, o7, kG, HJ, HK, o8, HL, cw, o9, HM, pa, d4, pb, HN int32
	var HO, HP, pc, pd, pe, pf, ic, HQ, HR, HS, HT, be, pg, ph, id, pi int32
	var d5, pj, HU, HV, HW, pk, pl, d6, pm, HX, HY, HZ, pn, po, pp, pq int32
	var ie, H0, H1, H2, H3, bf, pr, ps, ig, pt, d7, pu, H4, H5, H6, pv int32
	var pw, d8, px, H7, H8, H9, py, pz, pA, pB, kH, Ia, Ib, pC, Ic, cx int32
	var pD, Id, pE, d9, pF, Ie, If, Ig, pG, pH, pI, pJ, Ih, Ii, bg, Ij int32
	var Ik, Il, Im, pK, pL, kI, pM, pN, pO, kJ, In, Io, Ip, cy, pP, Iq int32
	var pQ, ea, pR, Ir, Is, It, pS, pT, pU, pV, kK, Iu, Iv, Iw, cz, pW int32
	var Ix, pX, eb, pY, Iy, Iz, IA, pZ, p0, p1, p2, kL, IB, IC, p3, ID int32
	var cA, p4, IE, p5, ec, p6, IF, IG, IH, p7, p8, p9, qa, qb, ih, II int32
	var qc, IJ, IK, G, at, qd, qe, IL, IM, IN, qf, qg, IO, IP, IQ, qh int32
	var qi, IR, IS, IT, qj, qk, IU, IV, IW, ql, qm, IX, IY, IZ, qn, qo int32
	var I0, I1, I2, I3, I4, I5, qp, I6, I7, qq, qr, qs, qt, I8, I9, qu int32
	var qv, qw, Ja, Jb, qx, ii, qy, Jc, Jd, Je, aK, Jf, ij, Jg, Jh, ed int32
	var qz, Ji, ik, Jj, cB, qA, fu, qB, qC, qD, qE, ee, qF, qG, qH, Jk int32
	var Jl, Jm, qI, qJ, qK, qL, qM, qN, qO, il, Jn, qP, Jo, Jp, H, aJ int32
	var qQ, qR, Jq, Jr, Js, qS, qT, Jt, Ju, Jv, qU, qV, Jw, Jx, Jy, qW int32
	var qX, Jz, JA, JB, qY, qZ, JC, JD, JE, JF, JG, JH, q0, JI, JJ, q1 int32
	var q2, q3, q4, JK, JL, q5, q6, q7, JM, JN, q8, im, q9, JO, JP, JQ int32
	var aL, JR, in, JS, JT, ef, JU, kM, JV, cC, ra, fv, rb, rc, rd, re int32
	var eg, rf, rg, rh, JW, JX, JY, ri, rj, rk, rl, rm, rn, ro, io, JZ int32
	var rp, J0, J1, I, bu, rq, rr, J2, J3, J4, rs, rt, J5, J6, J7, J8 int32
	var J9, Ka, ru, Kb, Kc, rv, rw, rx, ry, Kd, Ke, rz, rA, rB, Kf, Kg int32
	var rC, ip, rD, Kh, Ki, Kj, aM, Kk, iq, Kl, Km, eh, Kn, ir, Ko, cD int32
	var rE, fw, rF, rG, rH, rI, ei, rJ, rK, rL, Kp, Kq, Kr, rM, rN, rO int32
	var rP, rQ, rR, rS, is, Ks, rT, Kt, Ku, J, au, rU, rV, Kv, Kw, Kx int32
	var rW, rX, Ky, Kz, KA, rY, rZ, KB, KC, KD, r0, r1, KE, KF, KG, r2 int32
	var r3, KH, KI, KJ, r4, r5, KK, KL, KM, KN, KO, KP, r6, KQ, KR, r7 int32
	var r8, r9, sa, KS, KT, sb, sc, sd, KU, KV, se, it, sf, KW, KX, KY int32
	var aN, KZ, iu, K0, K1, ej, K2, iv, K3, cE, sg, fx, sh, si, sj, sk int32
	var ek, sl, sm, sn, K4, K5, K6, so, sp, sq, sr, ss, st, su, iw, K7 int32
	var sv, K8, K9, K, aO, sw, sx, La, Lb, Lc, sy, sz, Ld, Le, Lf, sA int32
	var sB, Lg, Lh, Li, sC, sD, Lj, Lk, Ll, Lm, Ln, Lo, sE, Lp, Lq, sF int32
	var sG, sH, sI, Lr, Ls, sJ, sK, sL, Lt, Lu, sM, ix, sN, Lv, Lw, Lx int32
	var aP, Ly, iy, Lz, LA, el, LB, kN, LC, cF, sO, fy, sP, sQ, sR, sS int32
	var em, sT, sU, sV, LD, LE, LF, sW, sX, sY, sZ, s0, s1, s2, iz, LG int32
	var s3, LH, LI, L, bv, s4, s5, LJ, LK, LL, s6, s7, LM, LN, LO, LP int32
	var LQ, LR, s8, LS, LT, s9, ta, tb, tc, LU, LV, td, te, tf, LW, LX int32
	var tg, iA, th, LY, LZ, L0, aQ, L3, iB, L5, L7, en, Ma, iC, Mb, cG int32
	var ti, fz, tj, tk, tl, tm, eo, tn, to, tp, Mc, Md, Me, tq, tr, ts int32
	var tt, tu, tv, kO, Mf, Mg, Mh, Mi, tw, Mj, Mk, fA, Ml, Mm, ep, tx int32
	var ty, tz, tA, Mn, Mo, Mp, tB, tC, kP, Mq, Mr, Ms, Mt, Mu, Mv, cH int32
	var tD, tE, Mw, Mx, eq, kQ, kR, kS, tF, er, tG, tH, tI, tJ, R, tK int32
	var tL, tM, i, tN, tO, tP, bh, k, kT, kU, tQ, My, Mz, h, fB, tR int32
	var MA, MB, iD, tS, tT, av, tU, tV, MC, MD, ME, tW, tX, MF, MG, MH int32
	var tY, tZ, MI, MJ, MK, ML, MM, MN, t0, MO, MP, t1, t2, t3, t4, MQ int32
	var MR, MS, t5, MT, MU, MV, MW, t6, t7, kV, fC, MX, MY, MZ, M0, bX int32
	var M1, M2, M3, M4, t8, M5, M6, t9, ua, ub, bi, uc, ud, M7, M8, M9 int32
	var ue, uf, Na, Nb, Nc, ug, uh, Nd, Ne, Nf, iE, fD, Ng, Nh, Ni, Nj int32
	var bw, Nk, fE, Nl, Nm, Nn, ui, No, Np, uj, uk, iF, ul, um, bj, un int32
	var uo, Nq, Nr, Ns, up, uq, Nt, Nu, Nv, ur, us, Nw, Nx, Ny, iG, fF int32
	var Nz, NA, NB, NC, bk, ND, NE, kW, ut, fG, NF, NG, NH, uu, NI, NJ int32
	var uv, fH, uw, ux, bl, uy, uz, NK, NL, NM, uA, uB, NN, NO, NP, uC int32
	var uD, NQ, NR, NS, iH, fI, NT, NU, NV, NW, bx, NX, fJ, NY, NZ, N0 int32
	var uE, N1, N2, uF, uG, iI, uH, uI, by, uJ, uK, N3, N4, N5, uL, uM int32
	var N6, N7, N8, iJ, fK, N9, Oa, Ob, Oc, bz, Od, fL, Oe, Of, Og, uN int32
	var Oh, Oi, uO, fM, uP, uQ, kX, Oj, Ok, bA, Ol, Om, On, fN, es, uR int32
	var uS, uT, Oo, Op, Oq, iK, uU, uV, uW, uX, uY, uZ, u0, u1, u2, u3 int32
	var Or, Os, cI, Ot, Ou, et, u4, kY, u5, Ov, cJ, u6, eu, u7, u8, u9 int32
	var va, vb, vc, vd, ve, vf, iL, vg, Ow, Ox, Oy, vh, vi, Oz, OA, cK int32
	var vj, OB, OC, ev, iM, ew, iN, vk, vl, vm, vn, S, vo, vp, vq, y int32
	var vr, vs, vt, N, vu, kZ, vv, OD, OE, j, vw, OF, OG, vx, vy, T int32
	var vz, vA, OH, OI, OJ, vB, vC, OK, OL, OM, vD, vE, ON, OO, OP, vF int32
	var vG, OQ, OR, OS, vH, vI, OT, OU, OV, OW, OX, OY, vJ, OZ, O0, vK int32
	var vL, vM, vN, fO, bm, vO, O1, O2, O3, O4, ae, vP, vQ, O5, O6, O7 int32
	var vR, vS, O8, O9, Pa, vT, vU, Pb, Pc, Pd, vV, vW, Pe, Pf, Pg, vX int32
	var vY, Ph, Pi, Pj, vZ, v0, Pk, Pl, Pm, k0, fP, Pn, Po, Pp, Pq, bY int32
	var Pr, v1, v2, v3, v4, v5, v6, v7, Ps, Pt, cL, v8, v9, Pu, Pv, Pw int32
	var wa, Px, Py, wb, wc, iO, wd, we, ex, aw, wf, wg, Pz, PA, PB, wh int32
	var wi, PC, PD, PE, wj, wk, PF, PG, PH, iP, fQ, PI, PJ, PK, PL, bB int32
	var PM, fR, PN, PO, PP, wl, PQ, PR, wm, wn, wo, wp, wq, PS, PT, aR int32
	var PU, iQ, PV, PW, ey, PX, k1, PY, cM, wr, fS, ws, wt, wu, wv, ww int32
	var ez, wx, wy, wz, wA, wB, wC, k2, wD, wE, PZ, P0, P1, k3, wF, wG int32
	var wH, wI, wJ, wK, wL, wM, wN, wO, aS, wP, k4, wQ, P2, P3, P4, wR int32
	var wS, P5, P6, P7, iR, fT, P8, P9, Qa, Qb, bZ, Qc, fU, wT, wU, Qd int32
	var Qe, Qf, wV, wW, bC, wX, wY, Qg, Qh, Qi, wZ, w0, Qj, Qk, Ql, iS int32
	var fV, Qm, Qn, Qo, Qp, b0, Qq, fW, w1, w2, Qr, Qs, Qt, w3, w4, aT int32
	var w5, k5, w6, Qu, Qv, Qw, w7, w8, Qx, Qy, Qz, iT, fX, QA, QB, QC int32
	var QD, b1, QE, fY, w9, xa, QF, QG, QH, xb, xc, QI, QJ, eA, xd, xe int32
	var QK, QL, QM, xf, xg, bn, xh, xi, QN, QO, QP, xj, xk, QQ, QR, QS int32
	var xl, xm, QT, QU, QV, iU, fZ, QW, QX, QY, QZ, b2, Q0, f0, xn, xo int32
	var Q1, Q2, Q3, xp, xq, ax, xr, iV, xs, Q4, Q5, Q6, xt, xu, Q7, Q8 int32
	var Q9, xv, xw, Ra, Rb, Rc, iW, f1, Rd, Re, Rf, Rg, b3, Rh, f2, xx int32
	var xy, Ri, Rj, Rk, xz, xA, xB, iX, Rl, xC, Rm, Rn, f, D, xD, b4 int32
	var xE, Ro, Rp, Rq, xF, xG, Rr, Rs, Rt, xH, xI, Ru, Rv, Rw, xJ, xK int32
	var Rx, Ry, Rz, xL, xM, RA, RB, RC, xN, xO, RD, RE, RF, xP, xQ, RG int32
	var RH, RI, RJ, RK, RL, xR, RM, RN, xS, xT, xU, xV, k6, RO, RP, eB int32
	var RQ, k7, RR, cN, xW, cO, xX, xY, xZ, x0, RS, RT, RU, x1, RV, RW int32
	var x2, x3, x4, x5, RX, RY, eC, RZ, k8, R0, cP, x6, cQ, x7, x8, x9 int32
	var ya, yb, R1, R2, R3, yc, R4, R5, yd, ye, yf, yg, R6, R7, eD, R8 int32
	var k9, R9, cR, yh, cS, yi, yj, yk, yl, ym, Sa, Sb, Sc, yn, Sd, Se int32
	var yo, yp, yq, yr, la, Sf, Sg, eE, Sh, lb, Si, cT, ys, cU, yt, yu int32
	var yv, yw, Sj, Sk, Sl, yx, Sm, Sn, yy, yz, yA, yB, So, Sp, eF, Sq int32
	var lc, Sr, cV, yC, cW, yD, yE, yF, yG, yH, Ss, St, Su, yI, Sv, Sw int32
	var yJ, yK, yL, yM, Sx, Sy, eG, Sz, ld, SA, cX, yN, cY, yO, yP, yQ int32
	var yR, yS, SB, SC, SD, yT, SE, SF, yU, yV, yW, yX, le, SG, SH, eH int32
	var SI, lf, SJ, cZ, yY, c0, yZ, y0, y1, y2, SK, SL, SM, y3, SN, SO int32
	var y4, y5, y6, y7, ay, y8, iY, y9, SP, SQ, SR, za, zb, SS, ST, SU int32
	var zc, zd, SV, SW, SX, lg, f3, SY, SZ, S0, S1, bD, S2, S3, lh, ze int32
	var f4, c1, zf, zg, S4, S5, S6, zh, S7, S8, zi, zj, zk, zl, bE, zm int32
	var zn, zo, S9, Ta, Tb, iZ, f5, Tc, Td, Te, Tf, bF, Tg, f6, Th, Ti int32
	var Tj, zp, Tk, Tl, zq, zr, zs, zt, zu, bG, zv, zw, Tm, Tn, To, zx int32
	var zy, Tp, Tq, Tr, i0, f7, Ts, Tt, Tu, Tv, bH, Tw, f8, Tx, Ty, Tz int32
	var zz, TA, TB, zA, zB, zC, zD, zE, TC, TD, TE, aU, TF, i1, TG, TH int32
	var eI, TI, i2, TJ, c2, zF, f9, zG, zH, zI, zJ, zK, eJ, zL, zM, zN int32
	var zO, TK, TL, TM, zP, zQ, zR, zS, zT, zU, zV, aV, zW, zX, TN, TO int32
	var TP, zY, zZ, TQ, TR, TS, z0, z1, TT, TU, TV, z2, z3, TW, TX, TY int32
	var i3, ga, TZ, T1, T2, T3, b5, T4, gb, z4, z5, T5, T6, T7, z6, z7 int32
	var ab, z8, gc, z9, T8, T9, Ua, Aa, Ab, Ub, Uc, Ud, Ac, Ad, Ue, Uf int32
	var Ug, Ae, Af, Uh, Ui, Uj, i4, gd, Uk, Ul, Um, Un, b6, Uo, ge, Ag int32
	var Ah, Up, Uq, Ur, Ai, Aj, bo, Ak, Al, Us, Ut, Uu, Am, An, Uv, Uw int32
	var Ux, Ao, Ap, Uy, Uz, UA, i5, gf, UB, UC, UD, UE, b7, UF, gg, Aq int32
	var Ar, UG, UH, UI, As, At, az, Au, i6, Av, UJ, UK, UL, Aw, Ax, UM int32
	var UN, UO, Ay, Az, UP, UQ, UR, i7, gh, US, UT, UU, UV, b8, UW, gi int32
	var AA, AB, UX, UY, UZ, AC, AD, bp, AE, AF, U0, U1, U2, AG, AH, U3 int32
	var U4, U5, AI, AJ, U6, U7, U8, i8, gj, U9, Va, Vb, Vc, b9, Vd, gk int32
	var AK, AL, Ve, Vf, Vg, AM, AN, aA, AO, i9, AP, Vh, Vi, Vj, AQ, AR int32
	var Vk, Vl, Vm, AS, AT, Vn, Vo, Vp, ja, gl, Vq, Vr, Vs, Vt, ca, Vu int32
	var gm, AU, AV, Vv, Vw, Vx, AW, AX, li, Vy, Vz, VA, VB, bI, AY, AZ int32
	var VC, VD, VE, A0, A1, VF, VG, VH, jb, gn, VI, VJ, VK, VL, cb, VM int32
	var gp, A2, A3, VN, VO, VP, A4, A5, aW, A6, lj, A7, VQ, VR, VS, A8 int32
	var A9, VT, VU, VV, jc, gq, VW, VX, VY, VZ, cc, V0, gr, Ba, Bb, V1 int32
	var V2, V3, Bc, Bd, bJ, Be, Bf, V4, V5, V6, Bg, Bh, V7, V8, V9, jd int32
	var gs, Wa, Wb, Wc, Wd, cd, We, gt, Bi, Bj, Wf, Wg, Wh, Bk, Bl, af int32
	var Bm, gu, Wi, Wj, Wk, Wl, lk, Wm, Wn, Wo, Wp, aB, Bn, Bo, Wq, Wr int32
	var Ws, je, Bp, Bq, Wt, Wu, Wv, Br, Bs, Ww, Wx, Wy, Bt, Bu, Wz, WA int32
	var WB, jf, gv, WC, WD, WE, WF, bK, WG, Bv, Bw, Bx, By, Bz, BA, ll int32
	var BB, WH, WI, WJ, BC, BD, WK, WL, U, WM, WN, aa, WO, WP, ce, BE int32
	var WQ, BF, WR, BG, WS, WT, ac, lm, BH, BI, WU, WV, cf, gw, WW, BJ int32
	var WX, BK, WY, WZ, aC, BL, BM, BN, W0, W1, cg, jg, W2, BO, W3, BP int32
	var W4, W5, aX, jh, BQ, BR, W6, W7, ch, ji, W8, BS, W9, BT, Xa, Xb int32
	var bq, BU, BV, BW, Xc, Xd, ci, Xe, BX, Xf, BY, Xg, Xh, bL, BZ, B0 int32
	var Xi, Xj, cj, B1, B2, B3, Xk, B4, Xl, B5, Xm, Xn, c3, B6, B7, eK int32
	var B8, B9, Ca, Cb, Cc, Cd, Ce, Cf, Cg, Ch, Ci, Cj, Ck, Cl, Cm, Cn int32
	var Co, Cp, Xo, Xp, Xq, Cq, Cr, ad, Cs, gx, Ct, Xr, Xs, Xt, Cu, Cv int32
	var Xu, Xv, Xw, Cw, Cx, Xx, Xy, Xz, Cy, Cz, XA, XB, XC, jj, gy, XD int32
	var XE, XF, XG, bM, XH, XI, ln, CA, gz, CB, XJ, XK, XL, CC, CD, aY int32
	var lo, CE, XM, XN, XO, CF, XP, XQ, XR, gA, lp, XS, XT, XU, XV, ck int32
	var XW, gB, CG, CH, XX, XY, XZ, CI, CJ, aZ, CK, lq, CL, X0, X1, X2 int32
	var CM, CN, X3, X4, X5, jk, gC, X6, X7, X8, X9, cl, Ya, gD, CO, Yb int32
	var Yc, Yd, CP, CQ, eL, CR, Ye, Yf, Yg, CS, CT, CU, CV, CW, CX, jl int32
	var jm, lr, jn, ls, jo, jp, jq, bN, bO, bP, gE, jr, js, gF, jt, lt int32
	var CY, CZ, C0, ju, br, bs, bt, C1, C2, C3, C4, C5, C6, lu, lv, eM int32
	var eN, eO, jv, a0, a1, a2, jw, jx, jy, lw, jz, O, P, Q, C7, jA int32
	var jB, jC, jD, jE, C8, c4, c5, c6, gG, aD, aE, aF, jF, C9, Da, Db int32
	var Dc, Dd, De, Df, c7, lx, Dg, Dh, Di, Dj, Dk, Dl, Dm, Dn, Do, Dp int32
	var Dq, gH, gI, gJ, gK, gL, gM, gN, ly, c8, c9, lz, lA, lB, lC, gO int32
	var Dr, Ds, Dt, Du, jG, lD, lE, lF, lG, lH, gP, lI, jH, jI, jJ, Dv int32
	var Dw, gQ, ag, ah, ai, aj, ak, al, jK, eP, eQ, Dx, Dy, Dz, DA, DB int32
	var DC, jL, DD, DE, eR, gR, gS, gT, gU, jM, lJ, lK, lL, lM, lN, lO int32
	var lP, lQ, DF, lR, gV, da, gW, gX, gY, gZ, g0, lS, DG, DH, DI, DJ int32
	var lT, DK, DL, DM, DN, DO, g1, g2, g3, g4, DP, eS, am, an, ao, g5 int32
	var DQ, DR, DS, DT, db, g6, g7, g8, lU, g9, ha, hb, hc, dc, dd, de int32
	var df, dg, DU, E, F, cm, cn, co, cp, jN, jO, jP, jQ, jR, dh, di int32
	var dj, dk, dl, dm, DV, DW, DX, DY, DZ, D0, D1, lV, lW, lX, lY, lZ int32
	var l1, l2, l3, D2, z, A, B, C, eT, aG, aH, aI, D3, hd, he, hf int32
	var V, W, X, Y, D4, D5, D6, D7, D8, D9, Ea, Eb, Ec, Ed, Ee, eU int32
	var eV, eW, eX, eY, eZ, e0, hg, hh, hi, hj, hk, hl, hm, hn, Ef, l int32
	var n, o, p, q, r, s, t, u, v, w, x, Eg, Eh, l4, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, Ei, Ej, e1, e2, e3, e4 int32
	var e5, e6, e7, e8, e9, fa, fb, ho, hp, hq, hr, hs, ht, hu, hv, hw int32
	var hx, hy, Ek, El, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, jS, jT int32
	var jU, jV, jW, jX, jY, jZ, j0, j1, Em, En, hz, hA, hB, hC, hD, hE int32
	var hF, hG, hH, a3, a4, a5, a6, a7, a8, a9, ba, bb, Eo, Ep, hI, hJ int32
	var hK, hL, dz, dA, hM, hN, Eq, Er, Es, Et, hO, hP, hQ, hR, hS, hT int32
	var Eu, Ev, hU, hV, hW, dB, hX, Ew, Ex, bQ, bR, bS, bT, Ey, Ez, EA int32
	var Yh, Yi, Yj, l5, l6, EB, EC, ED, EE, c, d, e, Yk, EF, Yl, Ym int32
	var l7, EG, j2, Yn, EH, EI, Yo, Yp, Yq, Yr, bU, Ys, Yt, EJ, l8, l9 int32
	var Yu, Yv int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ET, Jf, JR, Kk, KZ, Ly, L3, M1, Nk, ND, NX, Od, Ol, Pr, PM, PU
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Qc, Qq, QE, Q0, Rh, S2, Tg, Tw, TF, T4, Uo, UF, UW, Vd, Vu, VM
	_, _, _, _, _, _ = V0, We, WG, XH, XW, Ya
	EK = m.G0
	b = EK - 256
	m.G0 = b
	EL = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(EL)+uint32(_consts[0])))
	if ma == 0 {
		goto eD
	}
	if ma != l0 {
		goto eE
	}
	l8 = 0
	l9 = b
aT:
	m.G0 = l9 + 256
	return l8
eD:
	mb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < mb {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = mb + 1
eF:
	mc = m.G1
	*(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[0]))) = l0
	hY = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[1]))) = hY
	j3 = 0
	if hY != 0 {
		goto eG
	}
	c = b
	d = j3
	e = 1
a:
	Yk = m.G1
	EF = *(*int32)(unsafe.Add(a, uint32(Yk)+uint32(_consts[0])))
	if EF == 0 {
		goto eH
	}
	Yl = m.G1
	Ym = *(*int32)(unsafe.Add(a, uint32(Yl)+uint32(_consts[1])))
	if d^1|base.B2i32(Ym == 0) != 0 {
		j2 = EF
		goto eI
	}
	l7 = m.G1
	Fn1782(m, l7+12132, e, l7+798)
	a = m.M
	EG = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[0])))
	if EG == 0 {
		bU = c
		goto o
	}
	j2 = EG
eI:
	Yn = m.G1
	*(*int32)(unsafe.Add(a, uint32(Yn)+uint32(_consts[0]))) = 0
	EH = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < EH {
		bU = c
		goto o
	}
	EI = EH + -1
	*(*int32)(unsafe.Add(a, uint32(j2))) = EI
	if EI != 0 {
		bU = c
		goto o
	}
	m.Env.X_Py_Dealloc(m, j2)
	a = m.M
	bU = c
o:
	Ys = m.G1
	Yt = *(*int32)(unsafe.Add(a, uint32(Ys)+uint32(_consts[0])))
	if Yt != 0 {
		goto eJ
	}
	EJ = -1
eK:
	l8 = EJ
	l9 = bU
	goto aT
eE:
	EM = m.G1
	EN = m.G6
	EO = *(*int32)(unsafe.Add(a, uint32(EN)))
	m.Env.PyErr_SetString(m, EO, EM+99896)
	a = m.M
	l8 = -1
	l9 = b
	goto aT
eG:
	md = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < md {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(hY))) = md + 1
eL:
	me = m.G1
	mf = m.Env.PyImport_AddModuleRef(m, me+14628)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[2]))) = mf
	if mf == 0 {
		c = b
		d = j3
		e = 1
		goto a
	}
	mg = m.G1
	mh = m.Env.PyImport_AddModuleRef(m, mg+50455)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[3]))) = mh
	if mh == 0 {
		c = b
		d = j3
		e = 1
		goto a
	}
	mi = 0
	j4 = m.G1
	EP = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[0])))
	EQ = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[2])))
	ER = m.Env.PyObject_SetAttrString(m, EP, j4+79008, EQ)
	a = m.M
	if !(mi <= ER) {
		c = b
		d = mi
		e = 1
		goto a
	}
	ES = m.G7
	j5 = *(*int32)(unsafe.Add(a, uint32(ES)))
	if j5&-65536 == 51314688 {
		goto eM
	}
	mj = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(j5) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(j5)>>(uint(mj)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	j6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j6 + 12137
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j6 + 43003
	mk = b + 48
	ET = m.Env.PyOS_snprintf(m, mk, int32(200), j6+57353, b+mj)
	a = m.M
	ml = 1
	j7 = 0
	EU = m.Env.PyErr_WarnEx(m, j7, mk, ml)
	a = m.M
	if EU < j7 {
		c = b
		d = j7
		e = ml
		goto a
	}
eM:
	mm = 0
	EV = m.G1
	mn = m.Env.PyTuple_New(m, mm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(EV)+uint32(_consts[4]))) = mn
	if mn == 0 {
		c = b
		d = mm
		e = 1
		goto a
	}
	mo = 0
	mp = m.G1
	mq = m.Env.PyBytes_FromStringAndSize(m, mp+104795, mo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[5]))) = mq
	if mq == 0 {
		c = b
		d = mo
		e = 1
		goto a
	}
	mr = 0
	ms = m.G1
	mt = m.Env.PyUnicode_FromStringAndSize(m, ms+104795, mr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[6]))) = mt
	if mt == 0 {
		c = b
		d = mr
		e = 1
		goto a
	}
	j8 = 0
	ap = m.Env.PyBytes_FromStringAndSize(m, j8, int32(13048))
	a = m.M
	if ap == j8 {
		c = b
		d = j8
		e = 1
		goto a
	}
	fm = ap + 16
	mu = 0
	mv = mu
	j9 = mu
eN:
	EW = m.G1
	EX = int32(*(*uint8)(unsafe.Add(a, uint32(EW+187904+j9))))
	dC = mv
	hZ = EX | 65280
	cq = j9 + 1
eO:
	if hZ&1 == 0 {
		goto eP
	}
	EY = m.G1
	EZ = int32(*(*uint8)(unsafe.Add(a, uint32(EY+187904+cq))))
	*(*uint8)(unsafe.Add(a, uint32(fm+dC))) = uint8(EZ)
	mw = 1
	h1 = dC + mw
	h2 = cq + mw
eQ:
	if 13048 <= uint32(h1) {
		goto eR
	}
	if hZ&512 == 0 {
		mv = h1
		j9 = h2
		goto eN
	}
	dC = h1
	hZ = int32(uint32(hZ) >> 1)
	cq = h2
	goto eO
eR:
	if h2 != 6376 {
		goto eS
	}
	ke = 0
	kf = ke
	h3 = ke
	kg = ke
eT:
	E3 = m.G1
	E4 = int32(*(*uint16)(unsafe.Add(a, uint32(E3+186352+h3))))
	mA = E4 & 1023
	mB = 0
	h4 = m.Env.PyUnicode_DecodeUTF8(m, fm+kf, mA, mB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h4
	if h4 == mB {
		h5 = h4
		goto aU
	}
	if uint32(kg) < 91 {
		h5 = h4
		goto aU
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	E5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	h5 = E5
aU:
	if h5 != 0 {
		goto eU
	}
	mC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < mC {
		goto aV
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = mD
	if mD != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aV:
	c = b
	d = 0
	e = 1
	goto a
eP:
	mx = cq + 2
	E0 = m.G1
	my = E0 + 187904 + cq
	mz = int32(*(*int8)(unsafe.Add(a, uint32(my))))
	ka = mz & 255
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(my+1))))
	if mz <= -1 {
		goto eV
	}
	kb = mx
	h0 = fn
	kc = ka
aW:
	kd = h0 + 3
	if kd == 0 {
		goto eW
	}
	base.MemoryCopy(m, fm+dC, fm+(dC-(kc+h0))+-3, kd)
eW:
	h1 = kd + dC
	h2 = kb
	goto eQ
eV:
	if !(base.I32_extend8_s(fn) < 0) {
		kb = mx
		h0 = fn & 31
		kc = fn<<2&384 + ka
		goto aW
	}
	E1 = m.G1
	E2 = int32(*(*uint8)(unsafe.Add(a, uint32(E1+187904+cq+2))))
	kb = cq + 3
	h0 = E2
	kc = fn<<7&16256 + ka
	goto aW
aX:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	c = b
	d = ED
	e = EE
	goto a
eS:
	Yh = m.G1
	Yi = m.G6
	Yj = *(*int32)(unsafe.Add(a, uint32(Yi)))
	m.Env.PyErr_SetString(m, Yj, Yh+56996)
	a = m.M
	l5 = 0
	l6 = 1
	EB = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < EB {
		c = b
		d = l5
		e = l6
		goto a
	}
	EC = EB + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = EC
	if EC != 0 {
		c = b
		d = l5
		e = l6
		goto a
	}
	ED = l5
	EE = l6
	goto aX
eX:
	kh = mE
	h6 = -128
eY:
	mG = m.G1
	E7 = int32(*(*uint16)(unsafe.Add(a, uint32(mG+187776+h6+128))))
	mH = E7 & 1023
	mI = m.Env.PyBytes_FromStringAndSize(m, fm+kh, mH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mG+799444+h6+1868))) = mI
	if mI != 0 {
		goto eZ
	}
	ki = 0
	kj = 1
	mJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < mJ {
		c = b
		d = ki
		e = kj
		goto a
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = mK
	if mK == 0 {
		ED = ki
		EE = kj
		goto aX
	}
	c = b
	d = ki
	e = kj
	goto a
eU:
	E6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(E6+799444+h3+316))) = h5
	mE = kf + mA
	mF = kg + 1
	if mF != 356 {
		kf = mE
		h3 = h3 + 4
		kg = mF
		goto eT
	}
	goto eX
e0:
	mM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < mM {
		goto aY
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = mN
	if mN != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aY:
	kk = 316
e1:
	fo = 0
	mO = 1
	E8 = m.G1
	E9 = *(*int32)(unsafe.Add(a, uint32(E8+799444+kk)))
	Fa = m.Env.PyObject_Hash(m, E9)
	a = m.M
	if Fa == -1 {
		c = b
		d = fo
		e = mO
		goto a
	}
	mP = kk + 4
	if mP != 1868 {
		kk = mP
		goto e1
	}
	Fb = m.G1
	mQ = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Fb)+uint32(_consts[7]))) = mQ
	if mQ == 0 {
		c = b
		d = fo
		e = mO
		goto a
	}
	h7 = 1
	Fc = m.G1
	mR = m.Env.PyLong_FromLong(m, h7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Fc)+uint32(_consts[8]))) = mR
	if mR == 0 {
		c = b
		d = fo
		e = h7
		goto a
	}
	Fd = m.G1
	mS = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Fd)+uint32(_consts[9]))) = mS
	if mS == 0 {
		c = b
		d = fo
		e = h7
		goto a
	}
	Fe = m.G1
	mT = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Fe)+uint32(_consts[10]))) = mT
	if mT == 0 {
		c = b
		d = fo
		e = h7
		goto a
	}
	Ff = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ff != 0 {
		goto g
	}
	Fg = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = Fg
	mU = 1
	fp = m.Env.PyTuple_Pack(m, mU, b)
	a = m.M
	if fp == 0 {
		goto e2
	}
	mV = m.G1
	mW = Fn1762(m, 0, mV+664912, fp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[11]))) = mW
	mX = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < mX {
		mZ = mW
		goto e3
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = mY
	if mY != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
e4:
	Fh = m.G1
	Fi = *(*int32)(unsafe.Add(a, uint32(Fh)+uint32(_consts[11])))
	mZ = Fi
e3:
	if mZ != 0 {
		goto aZ
	}
e2:
	Fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if Fj == 0 {
		goto aZ
	}
	c = b
	d = 1
	e = mU
	goto a
eZ:
	mL = h6 + 4
	if mL != 0 {
		kh = kh + mH
		h6 = mL
		goto eY
	}
	goto e0
g:
	EA = 1
	c = b
	d = EA
	e = EA
	goto a
aZ:
	Fk = m.Env.PyErr_Occurred(m)
	a = m.M
	if Fk != 0 {
		goto g
	}
	m0 = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if m0 == 0 {
		goto L
	}
	Fl = m.G1
	fq = m.Env.PyUnicode_FromStringAndSize(m, Fl+86943, int32(9))
	a = m.M
	if fq == 0 {
		goto L
	}
	fr = m.Env.PyObject_GetItem(m, m0, fq)
	a = m.M
	m1 = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < m1 {
		goto a0
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = m2
	if m2 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
a0:
	if fr == 0 {
		goto L
	}
	m3 = m.Env.PyObject_IsTrue(m, fr)
	a = m.M
	m4 = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < m4 {
		goto a1
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = m5
	if m5 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
a1:
	if m3 == -1 {
		goto L
	}
	Fm = m.G1
	*(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[12]))) = m3
e5:
	kl = m.G1
	Fp = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[11])))
	m7 = Fn1762(m, Fp, kl+665000, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[13]))) = m7
	if m7 != 0 {
		goto e6
	}
	Fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if Fq != 0 {
		goto g
	}
e6:
	Fr = m.G1
	Fs = *(*int32)(unsafe.Add(a, uint32(Fr)+uint32(_consts[14])))
	if Fs == 0 {
		goto e7
	}
	km = m.G1
	Ft = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[0])))
	Fu = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[15])))
	Fv = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[16])))
	Fw = m.Env.PyObject_SetAttr(m, Ft, Fu, Fv)
	a = m.M
	if Fw < 0 {
		goto g
	}
e7:
	kn = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if kn == 0 {
		goto g
	}
	Fx = m.G1
	Fy = m.Env.PyDict_GetItemString(m, kn, Fx+12137)
	a = m.M
	if Fy != 0 {
		goto e8
	}
	m8 = m.G1
	Fz = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[0])))
	FA = m.Env.PyDict_SetItemString(m, kn, m8+12137, Fz)
	a = m.M
	if FA < 0 {
		goto g
	}
e8:
	FB = Fn1763(m)
	a = m.M
	if FB < 0 {
		goto g
	}
	FC = Fn1764(m)
	a = m.M
	if FC < 0 {
		goto g
	}
	FD = Fn1765(m)
	a = m.M
	if FD < 0 {
		goto g
	}
	FE = Fn1766(m)
	a = m.M
	if FE < 0 {
		goto g
	}
	FF = Fn1767(m)
	a = m.M
	if FF < 0 {
		goto g
	}
	FG = Fn1768(m)
	a = m.M
	if FG < 0 {
		goto g
	}
	FH = Fn1769(m)
	a = m.M
	if FH < 0 {
		goto g
	}
	g = 1
	FI = Fn1770(m)
	a = m.M
	if 0 <= FI {
		goto e9
	}
	c = b
	d = g
	e = 1
	goto a
L:
	m6 = 1
	Fn = m.G1
	*(*int32)(unsafe.Add(a, uint32(Fn)+uint32(_consts[12]))) = m6
	Fo = m.Env.PyErr_Occurred(m)
	a = m.M
	if Fo == 0 {
		goto e5
	}
	c = b
	d = 1
	e = m6
	goto a
e9:
	fs = 0
	FJ = m.G1
	FK = *(*int32)(unsafe.Add(a, uint32(FJ)+uint32(_consts[17])))
	dD = Fn1771(m, FK, fs, fs, fs, fs)
	a = m.M
	if dD == 0 {
		c = b
		d = g
		e = 5
		goto a
	}
	m9 = m.G1
	FL = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[1])))
	FM = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[17])))
	FN = m.Env.PyDict_SetItem(m, FL, FM, dD)
	a = m.M
	if 0 <= FN {
		goto fa
	}
	hd = dD
	he = 5
	hf = fs
M:
	V = hd
	W = he
	X = 0
	Y = hf
f:
	D4 = V
	D5 = W
	D6 = X
	D7 = 0
	D8 = Y
fb:
	D9 = D4
	Ea = D5
	Eb = D6
	Ec = 0
	Ed = D7
	Ee = D8
fc:
	eU = D9
	eV = Ea
	eW = Eb
	eX = Ec
	eY = Ed
	eZ = Ee
	e0 = 0
C:
	hg = eU
	hh = eV
	hi = eW
	hj = eX
	hk = eY
	hl = eZ
	hm = e0
	hn = 0
N:
	Ef = 0
	l = hg
	n = b
	o = g
	p = hh
	q = hi
	r = Ef
	s = hj
	t = hk
	u = hl
	v = Ef
	w = hm
	x = hn
b:
	Eg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Eg {
		goto a2
	}
	Eh = Eg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Eh
	if Eh != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a2:
	l4 = 0
	if r == l4 {
		e1 = n
		e2 = o
		e3 = p
		e4 = q
		e5 = s
		e6 = t
		e7 = u
		e8 = v
		e9 = w
		fa = l4
		fb = x
		goto O
	}
	dn = n
	do = o
	dp = p
	dq = q
	dr = r
	ds = s
	dt = t
	du = u
	dv = v
	dw = w
	dx = l4
	dy = x
P:
	Ei = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < Ei {
		e1 = dn
		e2 = do
		e3 = dp
		e4 = dq
		e5 = ds
		e6 = dt
		e7 = du
		e8 = dv
		e9 = dw
		fa = dx
		fb = dy
		goto O
	}
	Ej = Ei + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = Ej
	if Ej != 0 {
		e1 = dn
		e2 = do
		e3 = dp
		e4 = dq
		e5 = ds
		e6 = dt
		e7 = du
		e8 = dv
		e9 = dw
		fa = dx
		fb = dy
		goto O
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
	e1 = dn
	e2 = do
	e3 = dp
	e4 = dq
	e5 = ds
	e6 = dt
	e7 = du
	e8 = dv
	e9 = dw
	fa = dx
	fb = dy
O:
	if e8 == 0 {
		fc = e1
		fd = e2
		fe = e3
		ff = e4
		fg = e5
		fh = e6
		fi = e7
		fj = e9
		fk = fa
		fl = fb
		goto Q
	}
	ho = e1
	hp = e2
	hq = e3
	hr = e4
	hs = e5
	ht = e6
	hu = e7
	hv = e8
	hw = e9
	hx = fa
	hy = fb
a3:
	Ek = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < Ek {
		fc = ho
		fd = hp
		fe = hq
		ff = hr
		fg = hs
		fh = ht
		fi = hu
		fj = hw
		fk = hx
		fl = hy
		goto Q
	}
	El = Ek + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = El
	if El != 0 {
		fc = ho
		fd = hp
		fe = hq
		ff = hr
		fg = hs
		fh = ht
		fi = hu
		fj = hw
		fk = hx
		fl = hy
		goto Q
	}
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
	fc = ho
	fd = hp
	fe = hq
	ff = hr
	fg = hs
	fh = ht
	fi = hu
	fj = hw
	fk = hx
	fl = hy
Q:
	if fl == 0 {
		hz = fc
		hA = fd
		hB = fe
		hC = ff
		hD = fg
		hE = fh
		hF = fi
		hG = fj
		hH = fk
		goto ac
	}
	jS = fc
	jT = fd
	jU = fe
	jV = ff
	jW = fg
	jX = fh
	jY = fi
	jZ = fj
	j0 = fk
	j1 = fl
fd:
	Em = *(*int32)(unsafe.Add(a, uint32(j1)))
	if 1073741823 < Em {
		hz = jS
		hA = jT
		hB = jU
		hC = jV
		hD = jW
		hE = jX
		hF = jY
		hG = jZ
		hH = j0
		goto ac
	}
	En = Em + -1
	*(*int32)(unsafe.Add(a, uint32(j1))) = En
	if En != 0 {
		hz = jS
		hA = jT
		hB = jU
		hC = jV
		hD = jW
		hE = jX
		hF = jY
		hG = jZ
		hH = j0
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j1)
	a = m.M
	hz = jS
	hA = jT
	hB = jU
	hC = jV
	hD = jW
	hE = jX
	hF = jY
	hG = jZ
	hH = j0
ac:
	if hG == 0 {
		hI = hz
		hJ = hA
		hK = hB
		hL = hC
		dz = hD
		dA = hE
		hM = hF
		hN = hH
		goto ad
	}
	a3 = hz
	a4 = hA
	a5 = hB
	a6 = hC
	a7 = hD
	a8 = hE
	a9 = hF
	ba = hG
	bb = hH
p:
	Eo = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < Eo {
		hI = a3
		hJ = a4
		hK = a5
		hL = a6
		dz = a7
		dA = a8
		hM = a9
		hN = bb
		goto ad
	}
	Ep = Eo + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = Ep
	if Ep != 0 {
		hI = a3
		hJ = a4
		hK = a5
		hL = a6
		dz = a7
		dA = a8
		hM = a9
		hN = bb
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	hI = a3
	hJ = a4
	hK = a5
	hL = a6
	dz = a7
	dA = a8
	hM = a9
	hN = bb
ad:
	if dz == 0 {
		goto ae
	}
	Eq = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < Eq {
		goto ae
	}
	Er = Eq + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = Er
	if Er != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
ae:
	if dA == 0 {
		goto af
	}
	Es = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < Es {
		goto af
	}
	Et = Es + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = Et
	if Et != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
af:
	if hL == 0 {
		hU = hI
		hV = hJ
		hW = hK
		dB = hM
		hX = hN
		goto ag
	}
	hO = hI
	hP = hJ
	hQ = hK
	hR = hL
	hS = hM
	hT = hN
a4:
	Eu = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < Eu {
		hU = hO
		hV = hP
		hW = hQ
		dB = hS
		hX = hT
		goto ag
	}
	Ev = Eu + -1
	*(*int32)(unsafe.Add(a, uint32(hR))) = Ev
	if Ev != 0 {
		hU = hO
		hV = hP
		hW = hQ
		dB = hS
		hX = hT
		goto ag
	}
	m.Env.X_Py_Dealloc(m, hR)
	a = m.M
	hU = hO
	hV = hP
	hW = hQ
	dB = hS
	hX = hT
ag:
	if dB == 0 {
		goto ah
	}
	Ew = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < Ew {
		goto ah
	}
	Ex = Ew + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = Ex
	if Ex != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
ah:
	if hX == 0 {
		c = hU
		d = hV
		e = hW
		goto a
	}
	bQ = hU
	bR = hV
	bS = hW
	bT = hX
y:
	Ey = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < Ey {
		c = bQ
		d = bR
		e = bS
		goto a
	}
	Ez = Ey + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = Ez
	if Ez != 0 {
		c = bQ
		d = bR
		e = bS
		goto a
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	c = bQ
	d = bR
	e = bS
	goto a
fa:
	na = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < na {
		goto a5
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = nb
	if nb != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
a5:
	nc = m.G1
	FO = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = FO
	ko = 0
	FP = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[19])))
	cr = Fn1771(m, FP, b+48, 1, ko, ko)
	a = m.M
	if cr == 0 {
		c = b
		d = 1
		e = 6
		goto a
	}
	nd = 6
	FQ = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(FQ)+uint32(_consts[18])))
	dE = Fn1772(m, cr, ne)
	a = m.M
	if dE == 0 {
		aG = cr
		aH = nd
		aI = ko
		goto j
	}
	nf = 0
	FR = m.G1
	FS = *(*int32)(unsafe.Add(a, uint32(FR)+uint32(_consts[1])))
	FT = m.Env.PyDict_SetItem(m, FS, ne, dE)
	a = m.M
	if FT < nf {
		z = cr
		A = nd
		B = dE
		C = nf
		goto c
	}
	ng = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < ng {
		goto a6
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = nh
	if nh != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
a6:
	ni = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ni {
		goto a7
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = nj
	if nj != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
a7:
	kp = m.G1
	FU = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = FU
	FV = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = FV
	kq = 0
	FW = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[22])))
	bc = Fn1771(m, FW, b+48, 2, kq, kq)
	a = m.M
	if bc != 0 {
		goto fe
	}
	c = b
	d = 1
	e = 7
	goto a
j:
	D3 = 0
	D4 = aG
	D5 = aH
	D6 = D3
	D7 = aI
	D8 = D3
	goto fb
c:
	eT = 0
	l = z
	n = b
	o = g
	p = A
	q = eT
	r = B
	s = eT
	t = eT
	u = eT
	v = C
	w = eT
	x = eT
	goto b
fe:
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[21])))
	h8 = 7
	nm = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[20])))
	dF = Fn1772(m, bc, nm)
	a = m.M
	if dF == 0 {
		aG = bc
		aH = h8
		aI = kq
		goto j
	}
	nn = 0
	FX = m.G1
	FY = *(*int32)(unsafe.Add(a, uint32(FX)+uint32(_consts[1])))
	FZ = m.Env.PyDict_SetItem(m, FY, nm, dF)
	a = m.M
	if FZ < nn {
		cm = bc
		cn = h8
		co = dF
		cp = nn
		goto q
	}
	no = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < no {
		goto a8
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = np
	if np != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
a8:
	dG = Fn1772(m, bc, nl)
	a = m.M
	if dG == 0 {
		E = bc
		F = h8
		goto d
	}
	nq = 0
	F0 = m.G1
	F1 = *(*int32)(unsafe.Add(a, uint32(F0)+uint32(_consts[1])))
	F2 = m.Env.PyDict_SetItem(m, F1, nl, dG)
	a = m.M
	if F2 < nq {
		z = bc
		A = h8
		B = dG
		C = nq
		goto c
	}
	nr = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < nr {
		goto a9
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = ns
	if ns != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
a9:
	nt = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < nt {
		goto ba
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = nu
	if nu != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ba:
	F3 = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(F3)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nv
	kr = 0
	cs = Fn1771(m, nv, b+48, 1, kr, kr)
	a = m.M
	if cs != 0 {
		goto ff
	}
	c = b
	d = 1
	e = 8
	goto a
ai:
	D2 = 0
	l = lV
	n = b
	o = g
	p = lW
	q = lX
	r = lY
	s = lZ
	t = l1
	u = l2
	v = D2
	w = l3
	x = D2
	goto b
bb:
	lV = DV
	lW = DW
	lX = DX
	lY = DY
	lZ = DZ
	l1 = D0
	l2 = D1
	l3 = 0
	goto ai
r:
	DV = dh
	DW = di
	DX = dj
	DY = dk
	DZ = 0
	D0 = dl
	D1 = dm
	goto bb
R:
	dh = jN
	di = jO
	dj = 0
	dk = jP
	dl = jQ
	dm = jR
	goto r
q:
	jN = cm
	jO = cn
	jP = co
	jQ = cp
	jR = 0
	goto R
d:
	hd = E
	he = F
	hf = 0
	goto M
ff:
	nw = 8
	F4 = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(F4)+uint32(_consts[23])))
	dH = Fn1772(m, cs, nx)
	a = m.M
	if dH == 0 {
		aG = cs
		aH = nw
		aI = kr
		goto j
	}
	ny = 0
	F5 = m.G1
	F6 = *(*int32)(unsafe.Add(a, uint32(F5)+uint32(_consts[1])))
	F7 = m.Env.PyDict_SetItem(m, F6, nx, dH)
	a = m.M
	if F7 < ny {
		z = cs
		A = nw
		B = dH
		C = ny
		goto c
	}
	nz = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < nz {
		goto bc
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = nA
	if nA != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
bc:
	nB = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < nB {
		goto bd
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = nC
	if nC != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
bd:
	ks = m.G1
	F8 = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F8
	F9 = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F9
	kt = 0
	Ga = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[26])))
	bd = Fn1771(m, Ga, b+48, 2, kt, kt)
	a = m.M
	if bd == 0 {
		c = b
		d = 1
		e = 9
		goto a
	}
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[25])))
	h9 = 9
	nF = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[24])))
	dI = Fn1772(m, bd, nF)
	a = m.M
	if dI == 0 {
		aG = bd
		aH = h9
		aI = kt
		goto j
	}
	nG = 0
	Gb = m.G1
	Gc = *(*int32)(unsafe.Add(a, uint32(Gb)+uint32(_consts[1])))
	Gd = m.Env.PyDict_SetItem(m, Gc, nF, dI)
	a = m.M
	if Gd < nG {
		cm = bd
		cn = h9
		co = dI
		cp = nG
		goto q
	}
	nH = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < nH {
		goto be
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = nI
	if nI != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
be:
	dJ = Fn1772(m, bd, nE)
	a = m.M
	if dJ == 0 {
		E = bd
		F = h9
		goto d
	}
	nJ = 0
	Ge = m.G1
	Gf = *(*int32)(unsafe.Add(a, uint32(Ge)+uint32(_consts[1])))
	Gg = m.Env.PyDict_SetItem(m, Gf, nE, dJ)
	a = m.M
	if Gg < nJ {
		z = bd
		A = h9
		B = dJ
		C = nJ
		goto c
	}
	nK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < nK {
		goto bf
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = nL
	if nL != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
bf:
	nM = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < nM {
		goto bg
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = nN
	if nN != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bg:
	ku = m.G1
	Gh = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Gh
	Yu = *(*int64)(unsafe.Add(a, uint32(ku)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = Yu
	kv = 0
	Gi = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[29])))
	aq = Fn1771(m, Gi, b+48, 3, kv, kv)
	a = m.M
	if aq == 0 {
		c = b
		d = 1
		e = 10
		goto a
	}
	kw = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[30])))
	nP = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[28])))
	dK = 10
	nQ = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[27])))
	dL = Fn1772(m, aq, nQ)
	a = m.M
	if dL == 0 {
		aG = aq
		aH = dK
		aI = kv
		goto j
	}
	nR = 0
	Gj = m.G1
	Gk = *(*int32)(unsafe.Add(a, uint32(Gj)+uint32(_consts[1])))
	Gl = m.Env.PyDict_SetItem(m, Gk, nQ, dL)
	a = m.M
	if Gl < nR {
		cm = aq
		cn = dK
		co = dL
		cp = nR
		goto q
	}
	nS = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < nS {
		goto bh
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = nT
	if nT != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
bh:
	dM = Fn1772(m, aq, nP)
	a = m.M
	if dM == 0 {
		E = aq
		F = dK
		goto d
	}
	nU = 0
	Gm = m.G1
	Gn = *(*int32)(unsafe.Add(a, uint32(Gm)+uint32(_consts[1])))
	Go = m.Env.PyDict_SetItem(m, Gn, nP, dM)
	a = m.M
	if Go < nU {
		cm = aq
		cn = dK
		co = dM
		cp = nU
		goto q
	}
	nV = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < nV {
		goto bi
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = nW
	if nW != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
bi:
	dN = Fn1772(m, aq, nO)
	a = m.M
	if dN == 0 {
		E = aq
		F = dK
		goto d
	}
	nX = 0
	Gp = m.G1
	Gq = *(*int32)(unsafe.Add(a, uint32(Gp)+uint32(_consts[1])))
	Gr = m.Env.PyDict_SetItem(m, Gq, nO, dN)
	a = m.M
	if Gr < nX {
		z = aq
		A = dK
		B = dN
		C = nX
		goto c
	}
	nY = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < nY {
		goto bj
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = nZ
	if nZ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
bj:
	n0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < n0 {
		goto bk
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = n1
	if n1 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bk:
	ft = m.G1
	Gs = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Gs
	Gt = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Gt
	Gu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Gu
	Gv = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Gv
	kx = 0
	Gw = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[35])))
	Z = Fn1771(m, Gw, b+48, 4, kx, kx)
	a = m.M
	if Z == 0 {
		c = b
		d = 1
		e = 11
		goto a
	}
	ia = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[34])))
	n3 = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[33])))
	n4 = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[32])))
	bV = 11
	n5 = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[31])))
	dO = Fn1772(m, Z, n5)
	a = m.M
	if dO == 0 {
		aG = Z
		aH = bV
		aI = kx
		goto j
	}
	n6 = 0
	Gx = m.G1
	Gy = *(*int32)(unsafe.Add(a, uint32(Gx)+uint32(_consts[1])))
	Gz = m.Env.PyDict_SetItem(m, Gy, n5, dO)
	a = m.M
	if Gz < n6 {
		cm = Z
		cn = bV
		co = dO
		cp = n6
		goto q
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < n7 {
		goto bl
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = n8
	if n8 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
bl:
	dP = Fn1772(m, Z, n4)
	a = m.M
	if dP == 0 {
		E = Z
		F = bV
		goto d
	}
	n9 = 0
	GA = m.G1
	GB = *(*int32)(unsafe.Add(a, uint32(GA)+uint32(_consts[1])))
	GC = m.Env.PyDict_SetItem(m, GB, n4, dP)
	a = m.M
	if GC < n9 {
		cm = Z
		cn = bV
		co = dP
		cp = n9
		goto q
	}
	oa = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < oa {
		goto bm
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = ob
	if ob != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
bm:
	dQ = Fn1772(m, Z, n3)
	a = m.M
	if dQ == 0 {
		E = Z
		F = bV
		goto d
	}
	oc = 0
	GD = m.G1
	GE = *(*int32)(unsafe.Add(a, uint32(GD)+uint32(_consts[1])))
	GF = m.Env.PyDict_SetItem(m, GE, n3, dQ)
	a = m.M
	if GF < oc {
		cm = Z
		cn = bV
		co = dQ
		cp = oc
		goto q
	}
	od = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < od {
		goto bn
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = oe
	if oe != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
bn:
	dR = Fn1772(m, Z, n2)
	a = m.M
	if dR == 0 {
		E = Z
		F = bV
		goto d
	}
	of = 0
	GG = m.G1
	GH = *(*int32)(unsafe.Add(a, uint32(GG)+uint32(_consts[1])))
	GI = m.Env.PyDict_SetItem(m, GH, n2, dR)
	a = m.M
	if GI < of {
		z = Z
		A = bV
		B = dR
		C = of
		goto c
	}
	og = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < og {
		goto bo
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = oh
	if oh != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
bo:
	oi = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < oi {
		goto bp
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = oj
	if oj != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bp:
	ok = m.G1
	GJ = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = GJ
	ky = 0
	GK = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[37])))
	ct = Fn1771(m, GK, b+48, 1, ky, ky)
	a = m.M
	if ct == 0 {
		c = b
		d = 1
		e = 12
		goto a
	}
	ol = 12
	GL = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(GL)+uint32(_consts[36])))
	dS = Fn1772(m, ct, om)
	a = m.M
	if dS == 0 {
		aG = ct
		aH = ol
		aI = ky
		goto j
	}
	on = 0
	GM = m.G1
	GN = *(*int32)(unsafe.Add(a, uint32(GM)+uint32(_consts[1])))
	GO = m.Env.PyDict_SetItem(m, GN, om, dS)
	a = m.M
	if GO < on {
		z = ct
		A = ol
		B = dS
		C = on
		goto c
	}
	oo = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < oo {
		goto bq
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = op
	if op != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
bq:
	oq = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < oq {
		goto br
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = or
	if or != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
br:
	bW = m.G1
	GP = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = GP
	GQ = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = GQ
	GR = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = GR
	GS = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = GS
	GT = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = GT
	GU = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = GU
	GV = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = GV
	GW = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[45])))
	os = 0
	dT = Fn1771(m, GW, b+48, 7, os, os)
	a = m.M
	if dT == 0 {
		c = b
		d = 1
		e = 13
		goto a
	}
	cu = m.G1
	GX = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = GX
	GY = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = GY
	GZ = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = GZ
	G2 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G2
	G4 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G4
	G9 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G9
	Ha = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Ha
	kz = 0
fg:
	ot = *(*int32)(unsafe.Add(a, uint32(b+48+kz)))
	dU = Fn1772(m, dT, ot)
	a = m.M
	if dU == 0 {
		goto bs
	}
	Hb = m.G1
	Hc = *(*int32)(unsafe.Add(a, uint32(Hb)+uint32(_consts[1])))
	Hd = m.Env.PyDict_SetItem(m, Hc, ot, dU)
	a = m.M
	if Hd < 0 {
		goto bs
	}
	ou = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < ou {
		goto bt
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = ov
	if ov != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
bt:
	ow = kz + 4
	if ow != 28 {
		kz = ow
		goto fg
	}
	ox = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < ox {
		goto bu
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = oy
	if oy != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
bu:
	kA = m.G1
	Yv = *(*int64)(unsafe.Add(a, uint32(kA)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Yv
	He = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = He
	kB = 0
	Hf = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[48])))
	ar = Fn1771(m, Hf, b+48, 3, kB, kB)
	a = m.M
	if ar != 0 {
		goto fh
	}
	c = b
	d = 1
	e = 15
	goto a
s:
	DU = 0
	DV = dc
	DW = dd
	DX = DU
	DY = de
	DZ = df
	D0 = DU
	D1 = dg
	goto bb
D:
	dc = g9
	dd = ha
	de = hb
	df = hc
	dg = 0
	goto s
E:
	lU = 0
	D9 = g6
	Ea = g7
	Eb = lU
	Ec = g8
	Ed = lU
	Ee = lU
	goto fc
bv:
	pN = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < pN {
		goto bw
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = pO
	if pO != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bw:
	if pM == 0 {
		goto S
	}
	kJ = m.G1
	In = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = In
	Io = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[50])))
	Ip = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[51])))
	cy = Fn1771(m, Io, b+48, 1, Ip, 2)
	a = m.M
	if cy != 0 {
		goto fi
	}
	c = b
	d = 1
	e = 25
	goto a
bs:
	kI = 0
	dh = dT
	di = 13
	dj = kI
	dk = dU
	dl = kI
	dm = kI
	goto r
fh:
	kC = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[47])))
	oA = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[52])))
	dV = 15
	oB = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[46])))
	dW = Fn1772(m, ar, oB)
	a = m.M
	if dW == 0 {
		aG = ar
		aH = dV
		aI = kB
		goto j
	}
	oC = 0
	Hg = m.G1
	Hh = *(*int32)(unsafe.Add(a, uint32(Hg)+uint32(_consts[1])))
	Hi = m.Env.PyDict_SetItem(m, Hh, oB, dW)
	a = m.M
	if Hi < oC {
		cm = ar
		cn = dV
		co = dW
		cp = oC
		goto q
	}
	oD = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < oD {
		goto bx
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = oE
	if oE != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
bx:
	dX = Fn1772(m, ar, oA)
	a = m.M
	if dX == 0 {
		E = ar
		F = dV
		goto d
	}
	oF = 0
	Hj = m.G1
	Hk = *(*int32)(unsafe.Add(a, uint32(Hj)+uint32(_consts[1])))
	Hl = m.Env.PyDict_SetItem(m, Hk, oA, dX)
	a = m.M
	if Hl < oF {
		g9 = ar
		ha = dV
		hb = dX
		hc = oF
		goto D
	}
	oG = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < oG {
		goto by
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = oH
	if oH != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
by:
	dY = Fn1772(m, ar, oz)
	a = m.M
	if dY == 0 {
		E = ar
		F = dV
		goto d
	}
	oI = 0
	Hm = m.G1
	Hn = *(*int32)(unsafe.Add(a, uint32(Hm)+uint32(_consts[1])))
	Ho = m.Env.PyDict_SetItem(m, Hn, oz, dY)
	a = m.M
	if Ho < oI {
		z = ar
		A = dV
		B = dY
		C = oI
		goto c
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < oJ {
		goto bz
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = oK
	if oK != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
bz:
	oL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < oL {
		goto bA
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = oM
	if oM != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bA:
	ib = m.G1
	Hp = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Hp
	Hq = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Hq
	Hr = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Hr
	kD = 0
	Hs = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[56])))
	as = Fn1771(m, Hs, b+48, 3, kD, kD)
	a = m.M
	if as == 0 {
		c = b
		d = 1
		e = 16
		goto a
	}
	kE = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[55])))
	oO = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[54])))
	dZ = 16
	oP = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[53])))
	d0 = Fn1772(m, as, oP)
	a = m.M
	if d0 == 0 {
		g6 = as
		g7 = dZ
		g8 = kD
		goto E
	}
	oQ = 0
	Ht = m.G1
	Hu = *(*int32)(unsafe.Add(a, uint32(Ht)+uint32(_consts[1])))
	Hv = m.Env.PyDict_SetItem(m, Hu, oP, d0)
	a = m.M
	if Hv < oQ {
		g9 = as
		ha = dZ
		hb = d0
		hc = oQ
		goto D
	}
	oR = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < oR {
		goto bB
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = oS
	if oS != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
bB:
	d1 = Fn1772(m, as, oO)
	a = m.M
	if d1 == 0 {
		E = as
		F = dZ
		goto d
	}
	oT = 0
	Hw = m.G1
	Hx = *(*int32)(unsafe.Add(a, uint32(Hw)+uint32(_consts[1])))
	Hy = m.Env.PyDict_SetItem(m, Hx, oO, d1)
	a = m.M
	if Hy < oT {
		g9 = as
		ha = dZ
		hb = d1
		hc = oT
		goto D
	}
	oU = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < oU {
		goto bC
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = oV
	if oV != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
bC:
	d2 = Fn1772(m, as, oN)
	a = m.M
	if d2 == 0 {
		E = as
		F = dZ
		goto d
	}
	oW = 0
	Hz = m.G1
	HA = *(*int32)(unsafe.Add(a, uint32(Hz)+uint32(_consts[1])))
	HB = m.Env.PyDict_SetItem(m, HA, oN, d2)
	a = m.M
	if HB < oW {
		z = as
		A = dZ
		B = d2
		C = oW
		goto c
	}
	oX = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < oX {
		goto bD
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = oY
	if oY != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
bD:
	oZ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < oZ {
		goto bE
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = o0
	if o0 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bE:
	kF = m.G1
	HC = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HC
	HD = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[58])))
	HE = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[59])))
	cv = Fn1771(m, HD, b+48, 1, HE, 2)
	a = m.M
	if cv == 0 {
		c = b
		d = 1
		e = 18
		goto a
	}
	o1 = 18
	HF = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(HF)+uint32(_consts[57])))
	d3 = Fn1772(m, cv, o2)
	a = m.M
	if d3 == 0 {
		E = cv
		F = o1
		goto d
	}
	o3 = 0
	HG = m.G1
	HH = *(*int32)(unsafe.Add(a, uint32(HG)+uint32(_consts[1])))
	HI = m.Env.PyDict_SetItem(m, HH, o2, d3)
	a = m.M
	if HI < o3 {
		z = cv
		A = o1
		B = d3
		C = o3
		goto c
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < o4 {
		goto bF
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = o5
	if o5 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
bF:
	o6 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < o6 {
		goto bG
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = o7
	if o7 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
bG:
	kG = m.G1
	HJ = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HJ
	HK = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[61])))
	o8 = 1
	HL = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[62])))
	cw = Fn1771(m, HK, b+48, o8, HL, o8)
	a = m.M
	if cw == 0 {
		c = b
		d = 1
		e = 19
		goto a
	}
	o9 = 19
	HM = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(HM)+uint32(_consts[60])))
	d4 = Fn1772(m, cw, pa)
	a = m.M
	if d4 == 0 {
		E = cw
		F = o9
		goto d
	}
	pb = 0
	HN = m.G1
	HO = *(*int32)(unsafe.Add(a, uint32(HN)+uint32(_consts[1])))
	HP = m.Env.PyDict_SetItem(m, HO, pa, d4)
	a = m.M
	if HP < pb {
		z = cw
		A = o9
		B = d4
		C = pb
		goto c
	}
	pc = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < pc {
		goto bH
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = pd
	if pd != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
bH:
	pe = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < pe {
		goto bI
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = pf
	if pf != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
bI:
	ic = m.G1
	HQ = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HQ
	HR = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = HR
	HS = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[65])))
	HT = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[66])))
	be = Fn1771(m, HS, b+48, 2, HT, 1)
	a = m.M
	if be == 0 {
		c = b
		d = 1
		e = 20
		goto a
	}
	pg = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[64])))
	id = 20
	pi = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[63])))
	d5 = Fn1772(m, be, pi)
	a = m.M
	if d5 == 0 {
		E = be
		F = id
		goto d
	}
	pj = 0
	HU = m.G1
	HV = *(*int32)(unsafe.Add(a, uint32(HU)+uint32(_consts[1])))
	HW = m.Env.PyDict_SetItem(m, HV, pi, d5)
	a = m.M
	if HW < pj {
		g9 = be
		ha = id
		hb = d5
		hc = pj
		goto D
	}
	pk = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < pk {
		goto bJ
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = pl
	if pl != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
bJ:
	d6 = Fn1772(m, be, ph)
	a = m.M
	if d6 == 0 {
		E = be
		F = id
		goto d
	}
	pm = 0
	HX = m.G1
	HY = *(*int32)(unsafe.Add(a, uint32(HX)+uint32(_consts[1])))
	HZ = m.Env.PyDict_SetItem(m, HY, ph, d6)
	a = m.M
	if HZ < pm {
		z = be
		A = id
		B = d6
		C = pm
		goto c
	}
	pn = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < pn {
		goto bK
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = po
	if po != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
bK:
	pp = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < pp {
		goto bL
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = pq
	if pq != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bL:
	ie = m.G1
	H0 = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H0
	H1 = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H1
	H2 = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[69])))
	H3 = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[70])))
	bf = Fn1771(m, H2, b+48, 2, H3, 1)
	a = m.M
	if bf == 0 {
		c = b
		d = 1
		e = 21
		goto a
	}
	pr = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[68])))
	ig = 21
	pt = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[67])))
	d7 = Fn1772(m, bf, pt)
	a = m.M
	if d7 == 0 {
		E = bf
		F = ig
		goto d
	}
	pu = 0
	H4 = m.G1
	H5 = *(*int32)(unsafe.Add(a, uint32(H4)+uint32(_consts[1])))
	H6 = m.Env.PyDict_SetItem(m, H5, pt, d7)
	a = m.M
	if H6 < pu {
		g9 = bf
		ha = ig
		hb = d7
		hc = pu
		goto D
	}
	pv = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < pv {
		goto bM
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = pw
	if pw != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
bM:
	d8 = Fn1772(m, bf, ps)
	a = m.M
	if d8 == 0 {
		E = bf
		F = ig
		goto d
	}
	px = 0
	H7 = m.G1
	H8 = *(*int32)(unsafe.Add(a, uint32(H7)+uint32(_consts[1])))
	H9 = m.Env.PyDict_SetItem(m, H8, ps, d8)
	a = m.M
	if H9 < px {
		z = bf
		A = ig
		B = d8
		C = px
		goto c
	}
	py = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < py {
		goto bN
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = pz
	if pz != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
bN:
	pA = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < pA {
		goto bO
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = pB
	if pB != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bO:
	kH = m.G1
	Ia = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ia
	Ib = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[72])))
	pC = 1
	Ic = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[73])))
	cx = Fn1771(m, Ib, b+48, pC, Ic, pC)
	a = m.M
	if cx == 0 {
		c = b
		d = 1
		e = 22
		goto a
	}
	pD = 22
	Id = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(Id)+uint32(_consts[71])))
	d9 = Fn1772(m, cx, pE)
	a = m.M
	if d9 == 0 {
		E = cx
		F = pD
		goto d
	}
	pF = 0
	Ie = m.G1
	If = *(*int32)(unsafe.Add(a, uint32(Ie)+uint32(_consts[1])))
	Ig = m.Env.PyDict_SetItem(m, If, pE, d9)
	a = m.M
	if Ig < pF {
		z = cx
		A = pD
		B = d9
		C = pF
		goto c
	}
	pG = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < pG {
		goto bP
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = pH
	if pH != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
bP:
	pI = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < pI {
		goto bQ
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = pJ
	if pJ != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
bQ:
	Ih = m.G1
	Ii = *(*int32)(unsafe.Add(a, uint32(Ih)+uint32(_consts[38])))
	bg = Fn1773(m, Ii)
	a = m.M
	if bg == 0 {
		c = b
		d = 1
		e = 24
		goto a
	}
	Ij = m.G12
	if bg == Ij {
		goto bR
	}
	Ik = m.G11
	if bg == Ik {
		goto bR
	}
	Il = m.G5
	if bg != Il {
		goto fj
	}
bR:
	Im = m.G12
	pM = base.B2i32(bg == Im)
	goto bv
fj:
	pK = 0
	pL = m.Env.PyObject_IsTrue(m, bg)
	a = m.M
	if pK <= pL {
		pM = pL
		goto bv
	}
	hd = bg
	he = 24
	hf = pK
	goto M
S:
	qb = 0
	ih = m.G1
	II = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[4])))
	qc = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[74])))
	IJ = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[75])))
	IK = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[76])))
	G = Fn1774(m, qb, II, qc, qc, IJ, IK)
	a = m.M
	if G != 0 {
		goto fk
	}
	c = b
	d = 1
	e = 31
	goto a
fi:
	pP = 25
	Iq = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[49])))
	ea = Fn1772(m, cy, pQ)
	a = m.M
	if ea == 0 {
		E = cy
		F = pP
		goto d
	}
	pR = 0
	Ir = m.G1
	Is = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[1])))
	It = m.Env.PyDict_SetItem(m, Is, pQ, ea)
	a = m.M
	if It < pR {
		z = cy
		A = pP
		B = ea
		C = pR
		goto c
	}
	pS = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < pS {
		goto bS
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = pT
	if pT != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
bS:
	pU = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < pU {
		goto bT
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = pV
	if pV != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
bT:
	kK = m.G1
	Iu = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Iu
	Iv = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[78])))
	Iw = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[79])))
	cz = Fn1771(m, Iv, b+48, 1, Iw, 2)
	a = m.M
	if cz == 0 {
		c = b
		d = 1
		e = 26
		goto a
	}
	pW = 26
	Ix = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(Ix)+uint32(_consts[77])))
	eb = Fn1772(m, cz, pX)
	a = m.M
	if eb == 0 {
		E = cz
		F = pW
		goto d
	}
	pY = 0
	Iy = m.G1
	Iz = *(*int32)(unsafe.Add(a, uint32(Iy)+uint32(_consts[1])))
	IA = m.Env.PyDict_SetItem(m, Iz, pX, eb)
	a = m.M
	if IA < pY {
		z = cz
		A = pW
		B = eb
		C = pY
		goto c
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < pZ {
		goto bU
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = p0
	if p0 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
bU:
	p1 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < p1 {
		goto bV
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = p2
	if p2 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
bV:
	kL = m.G1
	IB = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = IB
	IC = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[81])))
	p3 = 1
	ID = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[82])))
	cA = Fn1771(m, IC, b+48, p3, ID, p3)
	a = m.M
	if cA == 0 {
		c = b
		d = 1
		e = 27
		goto a
	}
	p4 = 27
	IE = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(IE)+uint32(_consts[80])))
	ec = Fn1772(m, cA, p5)
	a = m.M
	if ec == 0 {
		E = cA
		F = p4
		goto d
	}
	p6 = 0
	IF = m.G1
	IG = *(*int32)(unsafe.Add(a, uint32(IF)+uint32(_consts[1])))
	IH = m.Env.PyDict_SetItem(m, IG, p5, ec)
	a = m.M
	if IH < p6 {
		z = cA
		A = p4
		B = ec
		C = p6
		goto c
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < p7 {
		goto bW
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = p8
	if p8 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
bW:
	p9 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < p9 {
		goto S
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = qa
	if qa != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	goto S
fk:
	at = m.Env.PyDict_New(m)
	a = m.M
	if at == 0 {
		g6 = G
		g7 = 31
		g8 = qb
		goto E
	}
	qd = 0
	qe = m.G1
	IL = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[83])))
	IM = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[84])))
	IN = m.Env.PyDict_SetItem(m, at, IL, IM)
	a = m.M
	if IN < qd {
		db = qd
		goto t
	}
	qf = 0
	qg = m.G1
	IO = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[50])))
	IP = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[85])))
	IQ = m.Env.PyDict_SetItem(m, at, IO, IP)
	a = m.M
	if IQ < qf {
		db = qf
		goto t
	}
	qh = 0
	qi = m.G1
	IR = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[86])))
	IS = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[87])))
	IT = m.Env.PyDict_SetItem(m, at, IR, IS)
	a = m.M
	if IT < qh {
		db = qh
		goto t
	}
	qj = 0
	qk = m.G1
	IU = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[88])))
	IV = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[89])))
	IW = m.Env.PyDict_SetItem(m, at, IU, IV)
	a = m.M
	if IW < qj {
		db = qj
		goto t
	}
	ql = 0
	qm = m.G1
	IX = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[90])))
	IY = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[89])))
	IZ = m.Env.PyDict_SetItem(m, at, IX, IY)
	a = m.M
	if IZ < ql {
		db = ql
		goto t
	}
	qn = 0
	qo = m.G1
	I0 = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[91])))
	I1 = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[92])))
	I2 = m.Env.PyDict_SetItem(m, at, I0, I1)
	a = m.M
	if I2 < qn {
		db = qn
		goto t
	}
	I3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	I4 = m.G10
	I5 = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(I5)+uint32(_consts[93])))
	if I3 != I4 {
		goto fl
	}
	I6 = m.Env.PyDict_SetItem(m, G, qp, at)
	a = m.M
	qq = I6
fm:
	qr = 0
	if qq < qr {
		db = qr
		goto t
	}
	qs = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < qs {
		goto bX
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = qt
	if qt != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bX:
	I8 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	I9 = m.G10
	qu = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[94])))
	qw = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[83])))
	if I8 != I9 {
		goto fn
	}
	Ja = m.Env.PyDict_SetItem(m, G, qw, qv)
	a = m.M
	qx = Ja
fo:
	ii = 0
	if ii <= qx {
		goto fp
	}
	hd = G
	he = 45
	hf = ii
	goto M
t:
	dc = G
	dd = 31
	de = at
	df = db
	dg = 0
	goto s
fl:
	I7 = m.Env.PyObject_SetItem(m, G, qp, at)
	a = m.M
	qq = I7
	goto fm
fn:
	Jb = m.Env.PyObject_SetItem(m, G, qw, qv)
	a = m.M
	qx = Jb
	goto fo
fp:
	qy = m.G1
	Jc = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[4])))
	Jd = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[74])))
	Je = m.G8
	aK = Fn1775(m, Je, Jd, Jc, G)
	a = m.M
	if aK == 0 {
		hd = G
		he = 31
		hf = ii
		goto M
	}
	Jf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	ij = 30
	Jg = m.G1
	Jh = *(*int32)(unsafe.Add(a, uint32(Jg)+uint32(_consts[24])))
	ed = Fn1773(m, Jh)
	a = m.M
	if ed == 0 {
		qz = 0
		dh = G
		di = ij
		dj = qz
		dk = aK
		dl = qz
		dm = ii
		goto r
	}
	Ji = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ji
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ik
	Jj = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[95])))
	if cB == ik {
		jN = G
		jO = ij
		jP = aK
		jQ = ed
		jR = ik
		goto R
	}
	qA = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < qA {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = qA + 1
fq:
	fu = m.Env.PyObject_Vectorcall(m, ed, b+52, int32(-2147483648), cB)
	a = m.M
	qB = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < qB {
		goto bY
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = qC
	if qC != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
bY:
	qD = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < qD {
		goto bZ
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = qE
	if qE != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
bZ:
	if fu == 0 {
		DQ = G
		DR = ij
		DS = aK
		DT = ik
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ee = Fn1776(m, fu, b+52, -2147483647)
	a = m.M
	qF = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < qF {
		goto b1
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = qG
	if qG != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
b1:
	if ee == 0 {
		am = G
		an = ij
		ao = aK
		goto h
	}
	qH = m.G1
	Jk = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[1])))
	Jl = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[74])))
	Jm = m.Env.PyDict_SetItem(m, Jk, Jl, ee)
	a = m.M
	if 0 <= Jm {
		goto fr
	}
	z = G
	A = 31
	B = aK
	C = ee
	goto c
b0:
	jN = DQ
	jO = DR
	jP = DS
	jQ = 0
	jR = DT
	goto R
h:
	g5 = 0
	lV = am
	lW = an
	lX = g5
	lY = ao
	lZ = g5
	l1 = g5
	l2 = g5
	l3 = g5
	goto ai
fr:
	qI = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < qI {
		goto b2
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = qJ
	if qJ != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
b2:
	qK = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < qK {
		goto b3
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = qL
	if qL != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
b3:
	qM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < qM {
		goto b4
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = qN
	if qN != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b4:
	qO = 0
	il = m.G1
	Jn = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[4])))
	qP = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[96])))
	Jo = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[75])))
	Jp = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[97])))
	H = Fn1774(m, qO, Jn, qP, qP, Jo, Jp)
	a = m.M
	if H == 0 {
		c = b
		d = 1
		e = 55
		goto a
	}
	aJ = m.Env.PyDict_New(m)
	a = m.M
	if aJ == 0 {
		g6 = H
		g7 = 55
		g8 = qO
		goto E
	}
	qQ = 0
	qR = m.G1
	Jq = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[83])))
	Jr = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[84])))
	Js = m.Env.PyDict_SetItem(m, aJ, Jq, Jr)
	a = m.M
	if Js < qQ {
		eS = qQ
		goto z
	}
	qS = 0
	qT = m.G1
	Jt = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[50])))
	Ju = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[85])))
	Jv = m.Env.PyDict_SetItem(m, aJ, Jt, Ju)
	a = m.M
	if Jv < qS {
		eS = qS
		goto z
	}
	qU = 0
	qV = m.G1
	Jw = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[86])))
	Jx = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[77])))
	Jy = m.Env.PyDict_SetItem(m, aJ, Jw, Jx)
	a = m.M
	if Jy < qU {
		eS = qU
		goto z
	}
	qW = 0
	qX = m.G1
	Jz = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[91])))
	JA = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[92])))
	JB = m.Env.PyDict_SetItem(m, aJ, Jz, JA)
	a = m.M
	if JB < qW {
		eS = qW
		goto z
	}
	qY = 0
	qZ = m.G1
	JC = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[98])))
	JD = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[39])))
	JE = m.Env.PyDict_SetItem(m, aJ, JC, JD)
	a = m.M
	if JE < qY {
		eS = qY
		goto z
	}
	JF = *(*int32)(unsafe.Add(a, uint32(H)+4))
	JG = m.G10
	JH = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(JH)+uint32(_consts[93])))
	if JF != JG {
		goto fs
	}
	JI = m.Env.PyDict_SetItem(m, H, q0, aJ)
	a = m.M
	q1 = JI
ft:
	q2 = 0
	if q1 < q2 {
		eS = q2
		goto z
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < q3 {
		goto b5
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = q4
	if q4 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
b5:
	JK = *(*int32)(unsafe.Add(a, uint32(H)+4))
	JL = m.G10
	q5 = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[99])))
	q7 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[83])))
	if JK != JL {
		goto fu
	}
	JM = m.Env.PyDict_SetItem(m, H, q7, q6)
	a = m.M
	q8 = JM
fv:
	im = 0
	if im <= q8 {
		goto fw
	}
	V = H
	W = 69
	X = im
	Y = 0
	goto f
z:
	dc = H
	dd = 55
	de = aJ
	df = eS
	dg = 0
	goto s
fs:
	JJ = m.Env.PyObject_SetItem(m, H, q0, aJ)
	a = m.M
	q1 = JJ
	goto ft
fu:
	JN = m.Env.PyObject_SetItem(m, H, q7, q6)
	a = m.M
	q8 = JN
	goto fv
fw:
	q9 = m.G1
	JO = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[4])))
	JP = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[96])))
	JQ = m.G8
	aL = Fn1775(m, JQ, JP, JO, H)
	a = m.M
	if aL == 0 {
		V = H
		W = 55
		X = im
		Y = 0
		goto f
	}
	JR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	in = 54
	JS = m.G1
	JT = *(*int32)(unsafe.Add(a, uint32(JS)+uint32(_consts[24])))
	ef = Fn1773(m, JT)
	a = m.M
	if ef == 0 {
		g1 = H
		g2 = in
		g3 = im
		g4 = aL
		goto F
	}
	JU = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = JU
	kM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kM
	JV = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(JV)+uint32(_consts[95])))
	if cC != 0 {
		goto fx
	}
	dh = H
	di = in
	dj = ef
	dk = aL
	dl = 0
	dm = kM
	goto r
F:
	DP = 0
	dh = g1
	di = g2
	dj = g3
	dk = g4
	dl = DP
	dm = DP
	goto r
fx:
	ra = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ra {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = ra + 1
fy:
	fv = m.Env.PyObject_Vectorcall(m, ef, b+52, int32(-2147483648), cC)
	a = m.M
	rb = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < rb {
		goto b6
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = rc
	if rc != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
b6:
	rd = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < rd {
		goto b7
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = re
	if re != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
b7:
	if fv == 0 {
		DK = H
		DL = in
		DM = aL
		DN = kM
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	eg = Fn1776(m, fv, b+52, -2147483647)
	a = m.M
	rf = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < rf {
		goto b9
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = rg
	if rg != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
b9:
	if eg == 0 {
		am = H
		an = in
		ao = aL
		goto h
	}
	rh = m.G1
	JW = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[1])))
	JX = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[96])))
	JY = m.Env.PyDict_SetItem(m, JW, JX, eg)
	a = m.M
	if 0 <= JY {
		goto fz
	}
	z = H
	A = 55
	B = aL
	C = eg
	goto c
b8:
	DO = 0
	dh = DK
	di = DL
	dj = DO
	dk = DM
	dl = DO
	dm = DN
	goto r
fz:
	ri = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < ri {
		goto ca
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = rj
	if rj != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
ca:
	rk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < rk {
		goto cb
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = rl
	if rl != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
cb:
	rm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < rm {
		goto cc
	}
	rn = rm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = rn
	if rn != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
cc:
	ro = 0
	io = m.G1
	JZ = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[4])))
	rp = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[100])))
	J0 = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[75])))
	J1 = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[101])))
	I = Fn1774(m, ro, JZ, rp, rp, J0, J1)
	a = m.M
	if I == 0 {
		c = b
		d = 1
		e = 78
		goto a
	}
	bu = m.Env.PyDict_New(m)
	a = m.M
	if bu == 0 {
		g6 = I
		g7 = 78
		g8 = ro
		goto E
	}
	rq = 0
	rr = m.G1
	J2 = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[83])))
	J3 = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[84])))
	J4 = m.Env.PyDict_SetItem(m, bu, J2, J3)
	a = m.M
	if J4 < rq {
		lT = rq
		goto aj
	}
	rs = 0
	rt = m.G1
	J5 = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[86])))
	J6 = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[87])))
	J7 = m.Env.PyDict_SetItem(m, bu, J5, J6)
	a = m.M
	if J7 < rs {
		lT = rs
		goto aj
	}
	J8 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J9 = m.G10
	Ka = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(Ka)+uint32(_consts[93])))
	if J8 != J9 {
		goto fA
	}
	Kb = m.Env.PyDict_SetItem(m, I, ru, bu)
	a = m.M
	rv = Kb
fB:
	rw = 0
	if rv < rw {
		lT = rw
		goto aj
	}
	rx = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < rx {
		goto cd
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = ry
	if ry != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
cd:
	Kd = *(*int32)(unsafe.Add(a, uint32(I)+4))
	Ke = m.G10
	rz = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[102])))
	rB = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[83])))
	if Kd != Ke {
		goto fC
	}
	Kf = m.Env.PyDict_SetItem(m, I, rB, rA)
	a = m.M
	rC = Kf
fD:
	ip = 0
	if ip <= rC {
		goto fE
	}
	V = I
	W = 87
	X = ip
	Y = 0
	goto f
aj:
	dc = I
	dd = 78
	de = bu
	df = lT
	dg = 0
	goto s
fA:
	Kc = m.Env.PyObject_SetItem(m, I, ru, bu)
	a = m.M
	rv = Kc
	goto fB
fC:
	Kg = m.Env.PyObject_SetItem(m, I, rB, rA)
	a = m.M
	rC = Kg
	goto fD
fE:
	rD = m.G1
	Kh = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[4])))
	Ki = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[100])))
	Kj = m.G8
	aM = Fn1775(m, Kj, Ki, Kh, I)
	a = m.M
	if aM == 0 {
		V = I
		W = 78
		X = ip
		Y = 0
		goto f
	}
	Kk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	iq = 77
	Kl = m.G1
	Km = *(*int32)(unsafe.Add(a, uint32(Kl)+uint32(_consts[24])))
	eh = Fn1773(m, Km)
	a = m.M
	if eh == 0 {
		g1 = I
		g2 = iq
		g3 = ip
		g4 = aM
		goto F
	}
	Kn = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Kn
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ir
	Ko = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(Ko)+uint32(_consts[95])))
	if cD == ir {
		dc = I
		dd = iq
		de = aM
		df = eh
		dg = ir
		goto s
	}
	rE = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < rE {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = rE + 1
fF:
	fw = m.Env.PyObject_Vectorcall(m, eh, b+52, int32(-2147483648), cD)
	a = m.M
	rF = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < rF {
		goto ce
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = rG
	if rG != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
ce:
	rH = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < rH {
		goto cf
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = rI
	if rI != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
cf:
	if fw == 0 {
		DG = I
		DH = iq
		DI = aM
		DJ = ir
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ei = Fn1776(m, fw, b+52, -2147483647)
	a = m.M
	rJ = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < rJ {
		goto ch
	}
	rK = rJ + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = rK
	if rK != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
ch:
	if ei == 0 {
		am = I
		an = iq
		ao = aM
		goto h
	}
	rL = m.G1
	Kp = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[1])))
	Kq = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[100])))
	Kr = m.Env.PyDict_SetItem(m, Kp, Kq, ei)
	a = m.M
	if 0 <= Kr {
		goto fG
	}
	z = I
	A = 78
	B = aM
	C = ei
	goto c
cg:
	dc = DG
	dd = DH
	de = DI
	df = 0
	dg = DJ
	goto s
fG:
	rM = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < rM {
		goto ci
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = rN
	if rN != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
ci:
	rO = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < rO {
		goto cj
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = rP
	if rP != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cj:
	rQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < rQ {
		goto ck
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = rR
	if rR != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ck:
	rS = 0
	is = m.G1
	Ks = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[4])))
	rT = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[103])))
	Kt = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[75])))
	Ku = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[104])))
	J = Fn1774(m, rS, Ks, rT, rT, Kt, Ku)
	a = m.M
	if J == 0 {
		c = b
		d = 1
		e = 92
		goto a
	}
	au = m.Env.PyDict_New(m)
	a = m.M
	if au == 0 {
		g6 = J
		g7 = 92
		g8 = rS
		goto E
	}
	rU = 0
	rV = m.G1
	Kv = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[83])))
	Kw = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[84])))
	Kx = m.Env.PyDict_SetItem(m, au, Kv, Kw)
	a = m.M
	if Kx < rU {
		da = rU
		goto u
	}
	rW = 0
	rX = m.G1
	Ky = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[50])))
	Kz = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[85])))
	KA = m.Env.PyDict_SetItem(m, au, Ky, Kz)
	a = m.M
	if KA < rW {
		da = rW
		goto u
	}
	rY = 0
	rZ = m.G1
	KB = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[86])))
	KC = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[105])))
	KD = m.Env.PyDict_SetItem(m, au, KB, KC)
	a = m.M
	if KD < rY {
		da = rY
		goto u
	}
	r0 = 0
	r1 = m.G1
	KE = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[106])))
	KF = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[107])))
	KG = m.Env.PyDict_SetItem(m, au, KE, KF)
	a = m.M
	if KG < r0 {
		da = r0
		goto u
	}
	r2 = 0
	r3 = m.G1
	KH = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[108])))
	KI = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[109])))
	KJ = m.Env.PyDict_SetItem(m, au, KH, KI)
	a = m.M
	if KJ < r2 {
		da = r2
		goto u
	}
	r4 = 0
	r5 = m.G1
	KK = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[91])))
	KL = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[92])))
	KM = m.Env.PyDict_SetItem(m, au, KK, KL)
	a = m.M
	if KM < r4 {
		da = r4
		goto u
	}
	KN = *(*int32)(unsafe.Add(a, uint32(J)+4))
	KO = m.G10
	KP = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(KP)+uint32(_consts[93])))
	if KN != KO {
		goto fH
	}
	KQ = m.Env.PyDict_SetItem(m, J, r6, au)
	a = m.M
	r7 = KQ
fI:
	r8 = 0
	if r7 < r8 {
		da = r8
		goto u
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < r9 {
		goto cl
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = sa
	if sa != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
cl:
	KS = *(*int32)(unsafe.Add(a, uint32(J)+4))
	KT = m.G10
	sb = m.G1
	sc = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[110])))
	sd = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[83])))
	if KS != KT {
		goto fJ
	}
	KU = m.Env.PyDict_SetItem(m, J, sd, sc)
	a = m.M
	se = KU
fK:
	it = 0
	if it <= se {
		goto fL
	}
	V = J
	W = 106
	X = it
	Y = 0
	goto f
G:
	lS = 0
	lV = gW
	lW = gX
	lX = lS
	lY = gY
	lZ = lS
	l1 = lS
	l2 = gZ
	l3 = g0
	goto ai
u:
	gW = J
	gX = 92
	gY = au
	gZ = 0
	g0 = da
	goto G
fH:
	KR = m.Env.PyObject_SetItem(m, J, r6, au)
	a = m.M
	r7 = KR
	goto fI
fJ:
	KV = m.Env.PyObject_SetItem(m, J, sd, sc)
	a = m.M
	se = KV
	goto fK
fL:
	sf = m.G1
	KW = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[4])))
	KX = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[103])))
	KY = m.G8
	aN = Fn1775(m, KY, KX, KW, J)
	a = m.M
	if aN == 0 {
		V = J
		W = 92
		X = it
		Y = 0
		goto f
	}
	KZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	iu = 91
	K0 = m.G1
	K1 = *(*int32)(unsafe.Add(a, uint32(K0)+uint32(_consts[24])))
	ej = Fn1773(m, K1)
	a = m.M
	if ej == 0 {
		g1 = J
		g2 = iu
		g3 = it
		g4 = aN
		goto F
	}
	K2 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K2
	iv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iv
	K3 = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(K3)+uint32(_consts[95])))
	if cE == iv {
		jN = J
		jO = iu
		jP = aN
		jQ = ej
		jR = iv
		goto R
	}
	sg = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < sg {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = sg + 1
fM:
	fx = m.Env.PyObject_Vectorcall(m, ej, b+52, int32(-2147483648), cE)
	a = m.M
	sh = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < sh {
		goto cm
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = si
	if si != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
cm:
	sj = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < sj {
		goto cn
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = sk
	if sk != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
cn:
	if fx == 0 {
		DQ = J
		DR = iu
		DS = aN
		DT = iv
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ek = Fn1776(m, fx, b+52, -2147483647)
	a = m.M
	sl = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < sl {
		goto co
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = sm
	if sm != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
co:
	if ek == 0 {
		am = J
		an = iu
		ao = aN
		goto h
	}
	sn = m.G1
	K4 = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[1])))
	K5 = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[103])))
	K6 = m.Env.PyDict_SetItem(m, K4, K5, ek)
	a = m.M
	if !(0 <= K6) {
		z = J
		A = 92
		B = aN
		C = ek
		goto c
	}
	so = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < so {
		goto cp
	}
	sp = so + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = sp
	if sp != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
cp:
	sq = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < sq {
		goto cq
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = sr
	if sr != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cq:
	ss = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ss {
		goto cr
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = st
	if st != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
cr:
	su = 0
	iw = m.G1
	K7 = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[4])))
	sv = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[111])))
	K8 = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[75])))
	K9 = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[112])))
	K = Fn1774(m, su, K7, sv, sv, K8, K9)
	a = m.M
	if K == 0 {
		c = b
		d = 1
		e = 115
		goto a
	}
	aO = m.Env.PyDict_New(m)
	a = m.M
	if aO != 0 {
		goto fN
	}
	kQ = K
	kR = 115
	kS = su
cs:
	tF = 0
	C1 = kQ
	C2 = kR
	C3 = tF
	C4 = tF
	C5 = kS
fO:
	C6 = 0
	eU = C1
	eV = C2
	eW = C3
	eX = C6
	eY = C6
	eZ = C4
	e0 = C5
	goto C
H:
	gW = K
	gX = 115
	gY = aO
	gZ = 0
	g0 = gV
	goto G
ak:
	gW = L
	gX = 134
	gY = bv
	gZ = 0
	g0 = lR
	goto G
al:
	DF = 0
	l = lJ
	n = b
	o = g
	p = lK
	q = lL
	r = DF
	s = lM
	t = lN
	u = lO
	v = lP
	w = lQ
	x = DF
	goto b
I:
	jM = 0
	lJ = gR
	lK = gS
	lL = jM
	lM = jM
	lN = jM
	lO = jM
	lP = gT
	lQ = gU
	goto al
ct:
	eR = 0
	dn = b
	do = g
	dp = 156
	dq = eR
	dr = DD
	ds = eR
	dt = eR
	du = eR
	dv = DE
	dw = eR
	dx = 0
	dy = eR
	goto P
cu:
	jL = 0
	l = Dx
	n = b
	o = g
	p = Dy
	q = Dz
	r = DA
	s = jL
	t = jL
	u = DB
	v = jL
	w = jL
	x = DC
	goto b
A:
	Dx = i
	Dy = eP
	Dz = eQ
	DA = k
	DB = 0
	DC = h
	goto cu
i:
	jK = 0
	l = ag
	n = b
	o = g
	p = ah
	q = jK
	r = ai
	s = jK
	t = jK
	u = jK
	v = aj
	w = ak
	x = al
	goto b
cv:
	gQ = 0
	l = i
	n = b
	o = g
	p = Dv
	q = gQ
	r = k
	s = gQ
	t = gQ
	u = gQ
	v = Dw
	w = gQ
	x = h
	goto b
T:
	ag = i
	ah = 180
	ai = k
	aj = bi
	ak = jJ
	al = h
	goto i
U:
	ag = i
	ah = 190
	ai = k
	aj = jI
	ak = bj
	al = h
	goto i
V:
	ag = i
	ah = 197
	ai = k
	aj = bl
	ak = jH
	al = h
	goto i
am:
	ag = i
	ah = 201
	ai = k
	aj = lI
	ak = by
	al = h
	goto i
an:
	gP = 0
	l = lD
	n = b
	o = g
	p = lE
	q = gP
	r = lF
	s = gP
	t = gP
	u = gP
	v = gP
	w = lG
	x = lH
	goto b
cw:
	jG = 0
	jS = b
	jT = g
	jU = Dr
	jV = jG
	jW = Ds
	jX = jG
	jY = jG
	jZ = Dt
	j0 = jG
	j1 = Du
	goto fd
ao:
	gO = 0
	e1 = b
	e2 = g
	e3 = lz
	e4 = gO
	e5 = gO
	e6 = gO
	e7 = gO
	e8 = lA
	e9 = lB
	fa = gO
	fb = lC
	goto O
v:
	ag = y
	ah = 210
	ai = c8
	aj = j
	ak = N
	al = c9
	goto i
J:
	ly = 0
	l = gH
	n = b
	o = g
	p = gI
	q = gJ
	r = ly
	s = ly
	t = gK
	u = gL
	v = gM
	w = gN
	x = ly
	goto b
cx:
	Dq = 0
	gH = y
	gI = Do
	gJ = Dp
	gK = Dq
	gL = Dq
	gM = j
	gN = N
	goto J
cy:
	Do = Dn
	Dp = 0
	goto cx
cz:
	Dm = 0
	l = y
	n = b
	o = g
	p = Dh
	q = Di
	r = Dm
	s = Dm
	t = Dj
	u = Dk
	v = j
	w = N
	x = Dl
	goto b
cA:
	Dg = 0
	Dh = fO
	Di = Dg
	Dj = bm
	Dk = Dg
	Dl = vO
	goto cz
w:
	lx = 0
	l = y
	n = b
	o = g
	p = fO
	q = lx
	r = lx
	s = ae
	t = bm
	u = lx
	v = j
	w = N
	x = c7
	goto b
cB:
	Dh = Dc
	Di = Dd
	Dj = 0
	Dk = De
	Dl = Df
	goto cz
cC:
	Db = 0
	Dc = C9
	Dd = Db
	De = Db
	Df = Da
	goto cB
k:
	jF = 0
	eU = aD
	eV = aE
	eW = jF
	eX = jF
	eY = jF
	eZ = jF
	e0 = aF
	goto C
x:
	gG = 0
	lJ = c4
	lK = c5
	lL = gG
	lM = gG
	lN = gG
	lO = gG
	lP = c6
	lQ = gG
	goto al
W:
	C8 = 0
	a3 = b
	a4 = g
	a5 = jA
	a6 = jB
	a7 = C8
	a8 = C8
	a9 = jC
	ba = jD
	bb = jE
	goto p
e:
	C7 = 0
	jA = O
	jB = C7
	jC = C7
	jD = P
	jE = Q
	goto W
ap:
	jz = 0
	a3 = b
	a4 = g
	a5 = 308
	a6 = jz
	a7 = jz
	a8 = jz
	a9 = jz
	ba = bC
	bb = lw
	goto p
X:
	jy = 0
	a3 = b
	a4 = g
	a5 = 357
	a6 = jy
	a7 = jy
	a8 = jy
	a9 = jy
	ba = bn
	bb = jx
	goto p
l:
	jw = 0
	hg = a0
	hh = a1
	hi = jw
	hj = jw
	hk = jw
	hl = jw
	hm = f
	hn = a2
	goto N
Y:
	O = jv
	P = f
	Q = 0
	goto e
B:
	jA = eM
	jB = eN
	jC = 0
	jD = f
	jE = eO
	goto W
aq:
	eM = lu
	eN = 0
	eO = lv
	goto B
fP:
	er = Fn1777(m, cH, eq)
	a = m.M
	if er == 0 {
		gR = cH
		gS = tE
		gT = eq
		gU = tD
		goto I
	}
	tG = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < tG {
		goto cD
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = tH
	if tH != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
cD:
	tI = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < tI {
		goto cE
	}
	tJ = tI + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = tJ
	if tJ != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = er
	R = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if R != 0 {
		goto fQ
	}
	DD = er
	DE = 0
	goto ct
fN:
	sw = 0
	sx = m.G1
	La = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[83])))
	Lb = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[84])))
	Lc = m.Env.PyDict_SetItem(m, aO, La, Lb)
	a = m.M
	if Lc < sw {
		gV = sw
		goto H
	}
	sy = 0
	sz = m.G1
	Ld = *(*int32)(unsafe.Add(a, uint32(sz)+uint32(_consts[86])))
	Le = *(*int32)(unsafe.Add(a, uint32(sz)+uint32(_consts[105])))
	Lf = m.Env.PyDict_SetItem(m, aO, Ld, Le)
	a = m.M
	if Lf < sy {
		gV = sy
		goto H
	}
	sA = 0
	sB = m.G1
	Lg = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[106])))
	Lh = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[107])))
	Li = m.Env.PyDict_SetItem(m, aO, Lg, Lh)
	a = m.M
	if Li < sA {
		gV = sA
		goto H
	}
	sC = 0
	sD = m.G1
	Lj = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[108])))
	Lk = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[109])))
	Ll = m.Env.PyDict_SetItem(m, aO, Lj, Lk)
	a = m.M
	if Ll < sC {
		gV = sC
		goto H
	}
	Lm = *(*int32)(unsafe.Add(a, uint32(K)+4))
	Ln = m.G10
	Lo = m.G1
	sE = *(*int32)(unsafe.Add(a, uint32(Lo)+uint32(_consts[93])))
	if Lm != Ln {
		goto fR
	}
	Lp = m.Env.PyDict_SetItem(m, K, sE, aO)
	a = m.M
	sF = Lp
fS:
	sG = 0
	if sF < sG {
		gV = sG
		goto H
	}
	sH = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < sH {
		goto cF
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = sI
	if sI != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cF:
	Lr = *(*int32)(unsafe.Add(a, uint32(K)+4))
	Ls = m.G10
	sJ = m.G1
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[113])))
	sL = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[83])))
	if Lr != Ls {
		goto fT
	}
	Lt = m.Env.PyDict_SetItem(m, K, sL, sK)
	a = m.M
	sM = Lt
fU:
	ix = 0
	if ix <= sM {
		goto fV
	}
	V = K
	W = 127
	X = ix
	Y = 0
	goto f
fR:
	Lq = m.Env.PyObject_SetItem(m, K, sE, aO)
	a = m.M
	sF = Lq
	goto fS
fT:
	Lu = m.Env.PyObject_SetItem(m, K, sL, sK)
	a = m.M
	sM = Lu
	goto fU
fV:
	sN = m.G1
	Lv = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[4])))
	Lw = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[111])))
	Lx = m.G8
	aP = Fn1775(m, Lx, Lw, Lv, K)
	a = m.M
	if aP == 0 {
		V = K
		W = 115
		X = ix
		Y = 0
		goto f
	}
	Ly = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	iy = 114
	Lz = m.G1
	LA = *(*int32)(unsafe.Add(a, uint32(Lz)+uint32(_consts[24])))
	el = Fn1773(m, LA)
	a = m.M
	if el == 0 {
		g1 = K
		g2 = iy
		g3 = ix
		g4 = aP
		goto F
	}
	LB = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = LB
	kN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kN
	LC = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(LC)+uint32(_consts[95])))
	if cF == 0 {
		dh = K
		di = iy
		dj = el
		dk = aP
		dl = 0
		dm = kN
		goto r
	}
	sO = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < sO {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = sO + 1
fW:
	fy = m.Env.PyObject_Vectorcall(m, el, b+52, int32(-2147483648), cF)
	a = m.M
	sP = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < sP {
		goto cG
	}
	sQ = sP + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = sQ
	if sQ != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
cG:
	sR = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < sR {
		goto cH
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = sS
	if sS != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
cH:
	if fy == 0 {
		DK = K
		DL = iy
		DM = aP
		DN = kN
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	em = Fn1776(m, fy, b+52, -2147483647)
	a = m.M
	sT = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < sT {
		goto cI
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = sU
	if sU != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
cI:
	if em == 0 {
		am = K
		an = iy
		ao = aP
		goto h
	}
	sV = m.G1
	LD = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[1])))
	LE = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[111])))
	LF = m.Env.PyDict_SetItem(m, LD, LE, em)
	a = m.M
	if !(0 <= LF) {
		z = K
		A = 115
		B = aP
		C = em
		goto c
	}
	sW = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < sW {
		goto cJ
	}
	sX = sW + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = sX
	if sX != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
cJ:
	sY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < sY {
		goto cK
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = sZ
	if sZ != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
cK:
	s0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < s0 {
		goto cL
	}
	s1 = s0 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = s1
	if s1 != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
cL:
	s2 = 0
	iz = m.G1
	LG = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[4])))
	s3 = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[114])))
	LH = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[75])))
	LI = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[115])))
	L = Fn1774(m, s2, LG, s3, s3, LH, LI)
	a = m.M
	if L == 0 {
		c = b
		d = 1
		e = 134
		goto a
	}
	bv = m.Env.PyDict_New(m)
	a = m.M
	if bv == 0 {
		kQ = L
		kR = 134
		kS = s2
		goto cs
	}
	s4 = 0
	s5 = m.G1
	LJ = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[83])))
	LK = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[84])))
	LL = m.Env.PyDict_SetItem(m, bv, LJ, LK)
	a = m.M
	if LL < s4 {
		lR = s4
		goto ak
	}
	s6 = 0
	s7 = m.G1
	LM = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[86])))
	LN = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[116])))
	LO = m.Env.PyDict_SetItem(m, bv, LM, LN)
	a = m.M
	if LO < s6 {
		lR = s6
		goto ak
	}
	LP = *(*int32)(unsafe.Add(a, uint32(L)+4))
	LQ = m.G10
	LR = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(LR)+uint32(_consts[93])))
	if LP != LQ {
		goto fX
	}
	LS = m.Env.PyDict_SetItem(m, L, s8, bv)
	a = m.M
	s9 = LS
fY:
	ta = 0
	if s9 < ta {
		lR = ta
		goto ak
	}
	tb = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < tb {
		goto cM
	}
	tc = tb + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = tc
	if tc != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cM:
	LU = *(*int32)(unsafe.Add(a, uint32(L)+4))
	LV = m.G10
	td = m.G1
	te = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[117])))
	tf = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[83])))
	if LU != LV {
		goto fZ
	}
	LW = m.Env.PyDict_SetItem(m, L, tf, te)
	a = m.M
	tg = LW
f0:
	iA = 0
	if iA <= tg {
		goto f1
	}
	V = L
	W = 143
	X = iA
	Y = 0
	goto f
fX:
	LT = m.Env.PyObject_SetItem(m, L, s8, bv)
	a = m.M
	s9 = LT
	goto fY
fZ:
	LX = m.Env.PyObject_SetItem(m, L, tf, te)
	a = m.M
	tg = LX
	goto f0
f1:
	th = m.G1
	LY = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[4])))
	LZ = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[114])))
	L0 = m.G8
	aQ = Fn1775(m, L0, LZ, LY, L)
	a = m.M
	if aQ == 0 {
		V = L
		W = 134
		X = iA
		Y = 0
		goto f
	}
	L3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	iB = 133
	L5 = m.G1
	L7 = *(*int32)(unsafe.Add(a, uint32(L5)+uint32(_consts[24])))
	en = Fn1773(m, L7)
	a = m.M
	if en == 0 {
		g1 = L
		g2 = iB
		g3 = iA
		g4 = aQ
		goto F
	}
	Ma = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ma
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iC
	Mb = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(Mb)+uint32(_consts[95])))
	if cG == iC {
		dc = L
		dd = iB
		de = aQ
		df = en
		dg = iC
		goto s
	}
	ti = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ti {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = ti + 1
f2:
	fz = m.Env.PyObject_Vectorcall(m, en, b+52, int32(-2147483648), cG)
	a = m.M
	tj = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < tj {
		goto cN
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = tk
	if tk != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
cN:
	tl = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < tl {
		goto cO
	}
	tm = tl + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = tm
	if tm != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
cO:
	if fz == 0 {
		DG = L
		DH = iB
		DI = aQ
		DJ = iC
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	eo = Fn1776(m, fz, b+52, -2147483647)
	a = m.M
	tn = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < tn {
		goto cP
	}
	to = tn + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = to
	if to != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
cP:
	if eo == 0 {
		am = L
		an = iB
		ao = aQ
		goto h
	}
	tp = m.G1
	Mc = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[1])))
	Md = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[114])))
	Me = m.Env.PyDict_SetItem(m, Mc, Md, eo)
	a = m.M
	if !(0 <= Me) {
		z = L
		A = 134
		B = aQ
		C = eo
		goto c
	}
	tq = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < tq {
		goto cQ
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = tr
	if tr != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
cQ:
	ts = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ts {
		goto cR
	}
	tt = ts + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = tt
	if tt != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
cR:
	tu = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < tu {
		goto cS
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = tv
	if tv != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
cS:
	kO = m.G1
	Mf = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[1])))
	Mg = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[118])))
	Mh = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[119])))
	Mi = m.Env.PyDict_SetItem(m, Mf, Mg, Mh)
	a = m.M
	if !(0 <= Mi) {
		c = b
		d = 1
		e = 147
		goto a
	}
	tw = 149
	Mj = m.G1
	Mk = *(*int32)(unsafe.Add(a, uint32(Mj)+uint32(_consts[44])))
	fA = Fn1773(m, Mk)
	a = m.M
	if fA == 0 {
		c = b
		d = 1
		e = tw
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	Ml = m.G1
	Mm = *(*int32)(unsafe.Add(a, uint32(Ml)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Mm
	ep = Fn1776(m, fA, b+52, -2147483647)
	a = m.M
	tx = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < tx {
		goto cT
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = ty
	if ty != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
cT:
	if ep == 0 {
		c = b
		d = 1
		e = tw
		goto a
	}
	tz = 0
	tA = m.G1
	Mn = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[1])))
	Mo = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[120])))
	Mp = m.Env.PyDict_SetItem(m, Mn, Mo, ep)
	a = m.M
	if !(tz <= Mp) {
		V = ep
		W = 149
		X = tz
		Y = 0
		goto f
	}
	tB = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < tB {
		goto cU
	}
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = tC
	if tC != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
cU:
	kP = m.G1
	Mq = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[1])))
	Mr = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[121])))
	Ms = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[122])))
	Mt = m.Env.PyDict_SetItem(m, Mq, Mr, Ms)
	a = m.M
	if !(0 <= Mt) {
		c = b
		d = 1
		e = 150
		goto a
	}
	Mu = m.G1
	Mv = *(*int32)(unsafe.Add(a, uint32(Mu)+uint32(_consts[41])))
	cH = Fn1773(m, Mv)
	a = m.M
	if cH == 0 {
		c = b
		d = 1
		e = 156
		goto a
	}
	tD = 0
	tE = 156
	Mw = m.G1
	Mx = *(*int32)(unsafe.Add(a, uint32(Mw)+uint32(_consts[120])))
	eq = Fn1773(m, Mx)
	a = m.M
	if eq != 0 {
		goto fP
	}
	kQ = cH
	kR = tE
	kS = tD
	goto cs
fQ:
	tK = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < tK {
		goto cV
	}
	tL = tK + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = tL
	if tL != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
cV:
	tM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < tM {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = tM + 1
f3:
	i = Fn1778(m, R)
	a = m.M
	if i == 0 {
		DD = R
		DE = R
		goto ct
	}
	tN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < tN {
		goto cW
	}
	tO = tN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = tO
	if tO != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
cW:
	tP = 0
	bh = 156
	k = Fn1779(m, i)
	a = m.M
	if k == 0 {
		kT = 0
		gH = i
		gI = bh
		gJ = kT
		gK = kT
		gL = kT
		gM = R
		gN = tP
		goto J
	}
	kU = m.G1
	tQ = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[123])))
	My = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[75])))
	Mz = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[124])))
	h = Fn1774(m, k, i, tQ, tQ, My, Mz)
	a = m.M
	if h == 0 {
		fB = 0
		l = i
		n = b
		o = g
		p = bh
		q = fB
		r = k
		s = fB
		t = fB
		u = fB
		v = R
		w = tP
		x = fB
		goto b
	}
	if i == R {
		goto f4
	}
	tR = 0
	MA = m.G1
	MB = m.Env.PyDict_SetItemString(m, h, MA+79956, R)
	a = m.M
	if !(tR <= MB) {
		iD = 0
		l = i
		n = b
		o = g
		p = bh
		q = iD
		r = k
		s = iD
		t = iD
		u = iD
		v = R
		w = tR
		x = h
		goto b
	}
f4:
	tS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < tS {
		goto cX
	}
	tT = tS + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = tT
	if tT != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
cX:
	av = m.Env.PyDict_New(m)
	a = m.M
	if av == 0 {
		eP = bh
		eQ = 0
		goto A
	}
	tU = 0
	tV = m.G1
	MC = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[125])))
	MD = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[126])))
	ME = m.Env.PyDict_SetItem(m, av, MC, MD)
	a = m.M
	if ME < tU {
		ag = i
		ah = bh
		ai = k
		aj = av
		ak = tU
		al = h
		goto i
	}
	tW = 0
	tX = m.G1
	MF = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[127])))
	MG = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[118])))
	MH = m.Env.PyDict_SetItem(m, av, MF, MG)
	a = m.M
	if MH < tW {
		ag = i
		ah = bh
		ai = k
		aj = av
		ak = tW
		al = h
		goto i
	}
	tY = 0
	tZ = m.G1
	MI = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[128])))
	MJ = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[129])))
	MK = m.Env.PyDict_SetItem(m, av, MI, MJ)
	a = m.M
	if MK < tY {
		ag = i
		ah = bh
		ai = k
		aj = av
		ak = tY
		al = h
		goto i
	}
	ML = *(*int32)(unsafe.Add(a, uint32(h)+4))
	MM = m.G10
	MN = m.G1
	t0 = *(*int32)(unsafe.Add(a, uint32(MN)+uint32(_consts[93])))
	if ML != MM {
		goto f5
	}
	MO = m.Env.PyDict_SetItem(m, h, t0, av)
	a = m.M
	t1 = MO
f6:
	t2 = 0
	if t1 < t2 {
		ag = i
		ah = bh
		ai = k
		aj = av
		ak = t2
		al = h
		goto i
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < t3 {
		goto cY
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = t4
	if t4 != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cY:
	MQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	MR = m.G10
	MS = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(MS)+uint32(_consts[128])))
	if MQ != MR {
		goto f7
	}
	MT = m.G5
	MU = m.Env.PyDict_SetItem(m, h, t5, MT)
	a = m.M
	t6 = MU
f8:
	t7 = 0
	if t7 <= t6 {
		goto f9
	}
	eP = 172
	eQ = t7
	goto A
f5:
	MP = m.Env.PyObject_SetItem(m, h, t0, av)
	a = m.M
	t1 = MP
	goto f6
f7:
	MV = m.G5
	MW = m.Env.PyObject_SetItem(m, h, t5, MV)
	a = m.M
	t6 = MW
	goto f8
f9:
	kV = 0
	fC = m.G1
	MX = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[130])))
	MY = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[75])))
	MZ = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[1])))
	M0 = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[131])))
	bX = Fn1780(m, fC+664464, kV, MX, kV, MY, MZ, M0)
	a = m.M
	if bX == 0 {
		lD = i
		lE = 174
		lF = k
		lG = kV
		lH = h
		goto an
	}
	M1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bX)
	a = m.M
	M2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	M3 = m.G10
	M4 = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(M4)+uint32(_consts[132])))
	if M2 != M3 {
		goto ga
	}
	M5 = m.Env.PyDict_SetItem(m, h, t8, bX)
	a = m.M
	t9 = M5
gb:
	if 0 <= t9 {
		goto gc
	}
	Dv = 174
	Dw = bX
	goto cv
ga:
	M6 = m.Env.PyObject_SetItem(m, h, t8, bX)
	a = m.M
	t9 = M6
	goto gb
gc:
	ua = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ua {
		goto cZ
	}
	ub = ua + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ub
	if ub != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
cZ:
	bi = m.Env.PyDict_New(m)
	a = m.M
	if bi == 0 {
		eP = 180
		eQ = 0
		goto A
	}
	uc = 0
	ud = m.G1
	M7 = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[133])))
	M8 = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[134])))
	M9 = m.Env.PyDict_SetItem(m, bi, M7, M8)
	a = m.M
	if M9 < uc {
		jJ = uc
		goto T
	}
	ue = 0
	uf = m.G1
	Na = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[135])))
	Nb = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[136])))
	Nc = m.Env.PyDict_SetItem(m, bi, Na, Nb)
	a = m.M
	if Nc < ue {
		jJ = ue
		goto T
	}
	ug = 0
	uh = m.G1
	Nd = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[137])))
	Ne = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[138])))
	Nf = m.Env.PyDict_SetItem(m, bi, Nd, Ne)
	a = m.M
	if Nf < ug {
		jJ = ug
		goto T
	}
	iE = 0
	fD = m.G1
	Ng = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[139])))
	Nh = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[75])))
	Ni = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[1])))
	Nj = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[140])))
	bw = Fn1780(m, fD+664480, iE, Ng, iE, Nh, Ni, Nj)
	a = m.M
	if bw == iE {
		jJ = iE
		goto T
	}
	Nk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bw)+76)) = bi
	fE = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fE {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fE + 1
	if fE == 1073741823 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fE
	if fE != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ar:
	Nl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Nm = m.G10
	Nn = m.G1
	ui = *(*int32)(unsafe.Add(a, uint32(Nn)+uint32(_consts[141])))
	if Nl != Nm {
		goto gd
	}
	No = m.Env.PyDict_SetItem(m, h, ui, bw)
	a = m.M
	uj = No
ge:
	uk = 0
	if uk <= uj {
		goto gf
	}
	iF = 0
	l = i
	n = b
	o = g
	p = 180
	q = iF
	r = k
	s = iF
	t = iF
	u = iF
	v = uk
	w = bw
	x = h
	goto b
gd:
	Np = m.Env.PyObject_SetItem(m, h, ui, bw)
	a = m.M
	uj = Np
	goto ge
gf:
	ul = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ul {
		goto c0
	}
	um = ul + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = um
	if um != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
c0:
	bj = m.Env.PyDict_New(m)
	a = m.M
	if bj == 0 {
		eP = 190
		eQ = 0
		goto A
	}
	un = 0
	uo = m.G1
	Nq = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[142])))
	Nr = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[143])))
	Ns = m.Env.PyDict_SetItem(m, bj, Nq, Nr)
	a = m.M
	if Ns < un {
		jI = un
		goto U
	}
	up = 0
	uq = m.G1
	Nt = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[144])))
	Nu = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[145])))
	Nv = m.Env.PyDict_SetItem(m, bj, Nt, Nu)
	a = m.M
	if Nv < up {
		jI = up
		goto U
	}
	ur = 0
	us = m.G1
	Nw = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[137])))
	Nx = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[138])))
	Ny = m.Env.PyDict_SetItem(m, bj, Nw, Nx)
	a = m.M
	if Ny < ur {
		jI = ur
		goto U
	}
	iG = 0
	fF = m.G1
	Nz = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[146])))
	NA = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[75])))
	NB = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[1])))
	NC = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[147])))
	bk = Fn1780(m, fF+664496, iG, Nz, iG, NA, NB, NC)
	a = m.M
	if bk == iG {
		jI = iG
		goto U
	}
	ND = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bk)
	a = m.M
	NE = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(NE)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(bk)+64)) = kW
	ut = *(*int32)(unsafe.Add(a, uint32(kW)))
	if 1073741823 < ut {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(kW))) = ut + 1
gg:
	*(*int32)(unsafe.Add(a, uint32(bk)+76)) = bj
	fG = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fG {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fG + 1
	if fG == 1073741823 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fG
	if fG != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
as:
	NF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	NG = m.G10
	NH = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(NH)+uint32(_consts[149])))
	if NF != NG {
		goto gh
	}
	NI = m.Env.PyDict_SetItem(m, h, uu, bk)
	a = m.M
	uv = NI
gi:
	if 0 <= uv {
		goto gj
	}
	fH = 0
	l = i
	n = b
	o = g
	p = 190
	q = fH
	r = k
	s = fH
	t = fH
	u = fH
	v = bk
	w = fH
	x = h
	goto b
gh:
	NJ = m.Env.PyObject_SetItem(m, h, uu, bk)
	a = m.M
	uv = NJ
	goto gi
gj:
	uw = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < uw {
		goto c1
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = ux
	if ux != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
c1:
	bl = m.Env.PyDict_New(m)
	a = m.M
	if bl == 0 {
		eP = 197
		eQ = 0
		goto A
	}
	uy = 0
	uz = m.G1
	NK = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[150])))
	NL = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[39])))
	NM = m.Env.PyDict_SetItem(m, bl, NK, NL)
	a = m.M
	if NM < uy {
		jH = uy
		goto V
	}
	uA = 0
	uB = m.G1
	NN = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[135])))
	NO = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[136])))
	NP = m.Env.PyDict_SetItem(m, bl, NN, NO)
	a = m.M
	if NP < uA {
		jH = uA
		goto V
	}
	uC = 0
	uD = m.G1
	NQ = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[137])))
	NR = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[151])))
	NS = m.Env.PyDict_SetItem(m, bl, NQ, NR)
	a = m.M
	if NS < uC {
		jH = uC
		goto V
	}
	iH = 0
	fI = m.G1
	NT = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[152])))
	NU = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[75])))
	NV = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[1])))
	NW = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[153])))
	bx = Fn1780(m, fI+664512, iH, NT, iH, NU, NV, NW)
	a = m.M
	if bx == iH {
		jH = iH
		goto V
	}
	NX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+76)) = bl
	fJ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fJ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = fJ + 1
	if fJ == 1073741823 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = fJ
	if fJ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
at:
	NY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	NZ = m.G10
	N0 = m.G1
	uE = *(*int32)(unsafe.Add(a, uint32(N0)+uint32(_consts[154])))
	if NY != NZ {
		goto gk
	}
	N1 = m.Env.PyDict_SetItem(m, h, uE, bx)
	a = m.M
	uF = N1
gl:
	uG = 0
	if uG <= uF {
		goto gm
	}
	iI = 0
	l = i
	n = b
	o = g
	p = 197
	q = iI
	r = k
	s = iI
	t = iI
	u = iI
	v = uG
	w = bx
	x = h
	goto b
gk:
	N2 = m.Env.PyObject_SetItem(m, h, uE, bx)
	a = m.M
	uF = N2
	goto gl
gm:
	uH = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < uH {
		goto c2
	}
	uI = uH + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = uI
	if uI != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
c2:
	by = m.Env.PyDict_New(m)
	a = m.M
	if by == 0 {
		eP = 201
		eQ = 0
		goto A
	}
	uJ = 0
	uK = m.G1
	N3 = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[135])))
	N4 = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[136])))
	N5 = m.Env.PyDict_SetItem(m, by, N3, N4)
	a = m.M
	if N5 < uJ {
		lI = uJ
		goto am
	}
	uL = 0
	uM = m.G1
	N6 = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[137])))
	N7 = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[39])))
	N8 = m.Env.PyDict_SetItem(m, by, N6, N7)
	a = m.M
	if N8 < uL {
		lI = uL
		goto am
	}
	iJ = 0
	fK = m.G1
	N9 = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[155])))
	Oa = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[75])))
	Ob = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[1])))
	Oc = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[156])))
	bz = Fn1780(m, fK+664528, iJ, N9, iJ, Oa, Ob, Oc)
	a = m.M
	if bz == iJ {
		lI = iJ
		goto am
	}
	Od = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bz)+76)) = by
	fL = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fL {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = fL + 1
	if fL == 1073741823 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = fL
	if fL != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
au:
	Oe = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Of = m.G10
	Og = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(Og)+uint32(_consts[157])))
	if Oe != Of {
		goto gn
	}
	Oh = m.Env.PyDict_SetItem(m, h, uN, bz)
	a = m.M
	uO = Oh
gp:
	if 0 <= uO {
		goto gq
	}
	fM = 0
	l = i
	n = b
	o = g
	p = 201
	q = fM
	r = k
	s = fM
	t = fM
	u = fM
	v = bz
	w = fM
	x = h
	goto b
gn:
	Oi = m.Env.PyObject_SetItem(m, h, uN, bz)
	a = m.M
	uO = Oi
	goto gp
gq:
	uP = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < uP {
		goto c3
	}
	uQ = uP + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = uQ
	if uQ != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
c3:
	kX = 0
	Oj = m.G1
	Ok = *(*int32)(unsafe.Add(a, uint32(Oj)+uint32(_consts[123])))
	bA = Fn1775(m, k, Ok, i, h)
	a = m.M
	if bA == kX {
		lD = i
		lE = bh
		lF = k
		lG = kX
		lH = h
		goto an
	}
	Ol = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bA)
	a = m.M
	Om = m.G1
	On = *(*int32)(unsafe.Add(a, uint32(Om)+uint32(_consts[24])))
	fN = Fn1773(m, On)
	a = m.M
	if fN == 0 {
		ag = i
		ah = 155
		ai = k
		aj = bA
		ak = kX
		al = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	es = Fn1776(m, fN, b+52, -2147483647)
	a = m.M
	uR = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < uR {
		goto c4
	}
	uS = uR + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = uS
	if uS != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
c4:
	if es == 0 {
		Dv = 155
		Dw = bA
		goto cv
	}
	uT = m.G1
	Oo = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[1])))
	Op = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[123])))
	Oq = m.Env.PyDict_SetItem(m, Oo, Op, es)
	a = m.M
	if !(0 <= Oq) {
		iK = 0
		l = i
		n = b
		o = g
		p = bh
		q = iK
		r = k
		s = iK
		t = iK
		u = iK
		v = bA
		w = es
		x = h
		goto b
	}
	uU = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < uU {
		goto c5
	}
	uV = uU + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = uV
	if uV != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
c5:
	uW = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < uW {
		goto c6
	}
	uX = uW + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = uX
	if uX != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
c6:
	uY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < uY {
		goto c7
	}
	uZ = uY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = uZ
	if uZ != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
c7:
	u0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u0 {
		goto c8
	}
	u1 = u0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = u1
	if u1 != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
c8:
	u2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u2 {
		goto c9
	}
	u3 = u2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u3
	if u3 != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
c9:
	Or = m.G1
	Os = *(*int32)(unsafe.Add(a, uint32(Or)+uint32(_consts[44])))
	cI = Fn1773(m, Os)
	a = m.M
	if cI == 0 {
		c = b
		d = 1
		e = 206
		goto a
	}
	Ot = m.G1
	Ou = *(*int32)(unsafe.Add(a, uint32(Ot)+uint32(_consts[118])))
	et = Fn1773(m, Ou)
	a = m.M
	if et == 0 {
		u4 = 0
		Dr = 206
		Ds = u4
		Dt = u4
		Du = cI
		goto cw
	}
	kY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kY
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = et
	u5 = m.G1
	Ov = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ov
	cJ = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[159])))
	if cJ == kY {
		ve = et
		vf = cI
		goto gr
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < u6 {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = u6 + 1
gs:
	eu = m.Env.PyObject_Vectorcall(m, cI, b+52, int32(-2147483647), cJ)
	a = m.M
	u7 = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < u7 {
		goto da
	}
	u8 = u7 + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = u8
	if u8 != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
da:
	u9 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < u9 {
		goto db
	}
	va = u9 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = va
	if va != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
db:
	vb = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < vb {
		goto dc
	}
	vc = vb + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = vc
	if vc != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
dc:
	if eu != 0 {
		goto gt
	}
	vd = 0
	ve = vd
	vf = vd
gr:
	lz = 206
	lA = ve
	lB = kY
	lC = vf
	goto ao
gt:
	iL = 0
	vg = m.G1
	Ow = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[1])))
	Ox = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[158])))
	Oy = m.Env.PyDict_SetItem(m, Ow, Ox, eu)
	a = m.M
	if !(iL <= Oy) {
		V = eu
		W = 206
		X = iL
		Y = 0
		goto f
	}
	vh = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < vh {
		goto dd
	}
	vi = vh + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = vi
	if vi != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
dd:
	Oz = m.G1
	OA = *(*int32)(unsafe.Add(a, uint32(Oz)+uint32(_consts[41])))
	cK = Fn1773(m, OA)
	a = m.M
	if cK == 0 {
		c = b
		d = 1
		e = 210
		goto a
	}
	vj = 210
	OB = m.G1
	OC = *(*int32)(unsafe.Add(a, uint32(OB)+uint32(_consts[158])))
	ev = Fn1773(m, OC)
	a = m.M
	if ev == 0 {
		iM = 0
		eU = cK
		eV = vj
		eW = iL
		eX = iM
		eY = iM
		eZ = iM
		e0 = iM
		goto C
	}
	ew = Fn1777(m, cK, ev)
	a = m.M
	if ew == 0 {
		iN = 0
		hg = cK
		hh = vj
		hi = iL
		hj = iN
		hk = iN
		hl = iN
		hm = iN
		hn = ev
		goto N
	}
	vk = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < vk {
		goto de
	}
	vl = vk + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = vl
	if vl != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
de:
	vm = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < vm {
		goto df
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = vn
	if vn != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
df:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ew
	S = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if S == 0 {
		O = 210
		P = ew
		Q = 0
		goto e
	}
	vo = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < vo {
		goto dg
	}
	vp = vo + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = vp
	if vp != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
dg:
	vq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < vq {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = vq + 1
gu:
	y = Fn1778(m, S)
	a = m.M
	if y == 0 {
		Dr = 210
		Ds = 0
		Dt = S
		Du = S
		goto cw
	}
	vr = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < vr {
		goto dh
	}
	vs = vr + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = vs
	if vs != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
dh:
	vt = 0
	N = Fn1779(m, y)
	a = m.M
	if N == 0 {
		vu = 0
		Dx = y
		Dy = 210
		Dz = vu
		DA = vt
		DB = vu
		DC = S
		goto cu
	}
	kZ = m.G1
	vv = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[160])))
	OD = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[75])))
	OE = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[161])))
	j = Fn1774(m, N, y, vv, vv, OD, OE)
	a = m.M
	if j == 0 {
		lD = y
		lE = 210
		lF = vt
		lG = N
		lH = S
		goto an
	}
	if y == S {
		goto gv
	}
	vw = 0
	OF = m.G1
	OG = m.Env.PyDict_SetItemString(m, j, OF+79956, S)
	a = m.M
	if OG < vw {
		c8 = vw
		c9 = S
		goto v
	}
gv:
	vx = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < vx {
		goto di
	}
	vy = vx + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = vy
	if vy != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
di:
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		Do = 210
		Dp = 0
		goto cx
	}
	vz = 0
	vA = m.G1
	OH = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[162])))
	OI = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[136])))
	OJ = m.Env.PyDict_SetItem(m, T, OH, OI)
	a = m.M
	if OJ < vz {
		c8 = vz
		c9 = T
		goto v
	}
	vB = 0
	vC = m.G1
	OK = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[163])))
	OL = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[136])))
	OM = m.Env.PyDict_SetItem(m, T, OK, OL)
	a = m.M
	if OM < vB {
		c8 = vB
		c9 = T
		goto v
	}
	vD = 0
	vE = m.G1
	ON = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[133])))
	OO = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[164])))
	OP = m.Env.PyDict_SetItem(m, T, ON, OO)
	a = m.M
	if OP < vD {
		c8 = vD
		c9 = T
		goto v
	}
	vF = 0
	vG = m.G1
	OQ = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[128])))
	OR = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[165])))
	OS = m.Env.PyDict_SetItem(m, T, OQ, OR)
	a = m.M
	if OS < vF {
		c8 = vF
		c9 = T
		goto v
	}
	vH = 0
	vI = m.G1
	OT = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[166])))
	OU = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[158])))
	OV = m.Env.PyDict_SetItem(m, T, OT, OU)
	a = m.M
	if OV < vH {
		c8 = vH
		c9 = T
		goto v
	}
	OW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	OX = m.G10
	OY = m.G1
	vJ = *(*int32)(unsafe.Add(a, uint32(OY)+uint32(_consts[93])))
	if OW != OX {
		goto gw
	}
	OZ = m.Env.PyDict_SetItem(m, j, vJ, T)
	a = m.M
	vK = OZ
gx:
	vL = 0
	if vK < vL {
		c8 = vL
		c9 = T
		goto v
	}
	vM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < vM {
		goto dj
	}
	vN = vM + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = vN
	if vN != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
dj:
	fO = 230
	bm = m.Env.PyDict_New(m)
	a = m.M
	if bm == 0 {
		Dn = fO
		goto cy
	}
	vO = 0
	O1 = m.G1
	O2 = *(*int32)(unsafe.Add(a, uint32(O1)+uint32(_consts[162])))
	O3 = m.G5
	O4 = m.Env.PyDict_SetItem(m, bm, O2, O3)
	a = m.M
	if O4 < vO {
		goto cA
	}
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae == 0 {
		goto cA
	}
	vP = 0
	vQ = m.G1
	O5 = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[167])))
	O6 = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[39])))
	O7 = m.Env.PyDict_SetItem(m, ae, O5, O6)
	a = m.M
	if O7 < vP {
		c7 = vP
		goto w
	}
	vR = 0
	vS = m.G1
	O8 = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[163])))
	O9 = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[136])))
	Pa = m.Env.PyDict_SetItem(m, ae, O8, O9)
	a = m.M
	if Pa < vR {
		c7 = vR
		goto w
	}
	vT = 0
	vU = m.G1
	Pb = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[162])))
	Pc = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[168])))
	Pd = m.Env.PyDict_SetItem(m, ae, Pb, Pc)
	a = m.M
	if Pd < vT {
		c7 = vT
		goto w
	}
	vV = 0
	vW = m.G1
	Pe = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[128])))
	Pf = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[165])))
	Pg = m.Env.PyDict_SetItem(m, ae, Pe, Pf)
	a = m.M
	if Pg < vV {
		c7 = vV
		goto w
	}
	vX = 0
	vY = m.G1
	Ph = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[166])))
	Pi = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[158])))
	Pj = m.Env.PyDict_SetItem(m, ae, Ph, Pi)
	a = m.M
	if Pj < vX {
		c7 = vX
		goto w
	}
	vZ = 0
	v0 = m.G1
	Pk = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[137])))
	Pl = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[169])))
	Pm = m.Env.PyDict_SetItem(m, ae, Pk, Pl)
	a = m.M
	if Pm < vZ {
		c7 = vZ
		goto w
	}
	k0 = 0
	fP = m.G1
	Pn = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[170])))
	Po = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[75])))
	Pp = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[1])))
	Pq = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[171])))
	bY = Fn1780(m, fP+664544, 1, Pn, k0, Po, Pp, Pq)
	a = m.M
	if bY == k0 {
		c7 = k0
		goto w
	}
	Pr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bY)+68)) = bm
	v1 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < v1 {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = v1 + 1
gy:
	*(*int32)(unsafe.Add(a, uint32(bY)+76)) = ae
	v2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < v2 {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = v2 + 1
gz:
	v3 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < v3 {
		goto dk
	}
	v4 = v3 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = v4
	if v4 != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
dk:
	v5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < v5 {
		goto dl
	}
	v6 = v5 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = v6
	if v6 != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
dl:
	v7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v7
	Ps = m.G1
	Pt = *(*int32)(unsafe.Add(a, uint32(Ps)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bY
	cL = Fn1776(m, Pt, b+52, -2147483647)
	a = m.M
	v8 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < v8 {
		goto dm
	}
	v9 = v8 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = v9
	if v9 != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
dm:
	if cL == 0 {
		C9 = fO
		Da = v7
		goto cC
	}
	Pu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Pv = m.G10
	Pw = m.G1
	wa = *(*int32)(unsafe.Add(a, uint32(Pw)+uint32(_consts[173])))
	if Pu != Pv {
		goto gA
	}
	Px = m.Env.PyDict_SetItem(m, j, wa, cL)
	a = m.M
	wb = Px
gB:
	wc = 0
	if wc <= wb {
		goto gC
	}
	iO = 0
	l = y
	n = b
	o = g
	p = fO
	q = iO
	r = wc
	s = iO
	t = iO
	u = iO
	v = j
	w = N
	x = cL
	goto b
gw:
	O0 = m.Env.PyObject_SetItem(m, j, vJ, T)
	a = m.M
	vK = O0
	goto gx
gA:
	Py = m.Env.PyObject_SetItem(m, j, wa, cL)
	a = m.M
	wb = Py
	goto gB
gC:
	wd = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < wd {
		goto dn
	}
	we = wd + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = we
	if we != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
dn:
	ex = 272
	aw = m.Env.PyDict_New(m)
	a = m.M
	if aw == 0 {
		Dn = ex
		goto cy
	}
	wf = 0
	wg = m.G1
	Pz = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[174])))
	PA = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[39])))
	PB = m.Env.PyDict_SetItem(m, aw, Pz, PA)
	a = m.M
	if PB < wf {
		ag = y
		ah = ex
		ai = wf
		aj = j
		ak = N
		al = aw
		goto i
	}
	wh = 0
	wi = m.G1
	PC = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[162])))
	PD = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[136])))
	PE = m.Env.PyDict_SetItem(m, aw, PC, PD)
	a = m.M
	if PE < wh {
		ag = y
		ah = ex
		ai = wh
		aj = j
		ak = N
		al = aw
		goto i
	}
	wj = 0
	wk = m.G1
	PF = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[137])))
	PG = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[169])))
	PH = m.Env.PyDict_SetItem(m, aw, PF, PG)
	a = m.M
	if PH < wj {
		ag = y
		ah = ex
		ai = wj
		aj = j
		ak = N
		al = aw
		goto i
	}
	iP = 0
	fQ = m.G1
	PI = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[175])))
	PJ = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[75])))
	PK = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[1])))
	PL = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[176])))
	bB = Fn1780(m, fQ+664560, iP, PI, iP, PJ, PK, PL)
	a = m.M
	if bB == iP {
		ag = y
		ah = ex
		ai = iP
		aj = j
		ak = N
		al = aw
		goto i
	}
	PM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+76)) = aw
	fR = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fR {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = fR + 1
	if fR == 1073741823 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = fR
	if fR != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
av:
	PN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	PO = m.G10
	PP = m.G1
	wl = *(*int32)(unsafe.Add(a, uint32(PP)+uint32(_consts[177])))
	if PN != PO {
		goto gD
	}
	PQ = m.Env.PyDict_SetItem(m, j, wl, bB)
	a = m.M
	wm = PQ
gE:
	wn = 0
	if wn <= wm {
		goto gF
	}
	wz = ex
	wA = bB
	wB = wn
	wC = 0
gG:
	k2 = 0
	l = y
	n = b
	o = g
	p = wz
	q = wA
	r = wB
	s = k2
	t = k2
	u = wC
	v = j
	w = N
	x = k2
	goto b
gD:
	PR = m.Env.PyObject_SetItem(m, j, wl, bB)
	a = m.M
	wm = PR
	goto gE
gH:
	wD = 0
	wE = m.G1
	PZ = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[1])))
	P0 = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[160])))
	P1 = m.Env.PyDict_SetItem(m, PZ, P0, ez)
	a = m.M
	if wD <= P1 {
		goto gI
	}
	k3 = 0
	l = y
	n = b
	o = g
	p = 210
	q = aR
	r = wD
	s = k3
	t = k3
	u = k3
	v = j
	w = N
	x = ez
	goto b
gF:
	wo = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < wo {
		goto do
	}
	wp = wo + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = wp
	if wp != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
do:
	wq = 0
	PS = m.G1
	PT = *(*int32)(unsafe.Add(a, uint32(PS)+uint32(_consts[160])))
	aR = Fn1775(m, N, PT, y, j)
	a = m.M
	if aR == 0 {
		C9 = 210
		Da = wq
		goto cC
	}
	PU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	iQ = 209
	PV = m.G1
	PW = *(*int32)(unsafe.Add(a, uint32(PV)+uint32(_consts[24])))
	ey = Fn1773(m, PW)
	a = m.M
	if ey == 0 {
		Dc = iQ
		Dd = aR
		De = 0
		Df = wq
		goto cB
	}
	PX = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = PX
	k1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k1
	PY = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(PY)+uint32(_consts[95])))
	if cM == 0 {
		gH = y
		gI = iQ
		gJ = aR
		gK = k1
		gL = ey
		gM = j
		gN = N
		goto J
	}
	wr = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < wr {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = wr + 1
gJ:
	fS = m.Env.PyObject_Vectorcall(m, ey, b+52, int32(-2147483648), cM)
	a = m.M
	ws = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < ws {
		goto dp
	}
	wt = ws + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = wt
	if wt != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
dp:
	wu = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < wu {
		goto dq
	}
	wv = wu + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = wv
	if wv != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
dq:
	if fS == 0 {
		gH = y
		gI = iQ
		gJ = aR
		gK = k1
		gL = 0
		gM = j
		gN = N
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR
	ww = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ww
	ez = Fn1776(m, fS, b+52, -2147483647)
	a = m.M
	wx = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < wx {
		goto dr
	}
	wy = wx + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = wy
	if wy != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
dr:
	if ez != 0 {
		goto gH
	}
	wz = iQ
	wA = aR
	wB = ww
	wC = 0
	goto gG
gI:
	wF = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < wF {
		goto ds
	}
	wG = wF + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = wG
	if wG != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
ds:
	wH = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < wH {
		goto dt
	}
	wI = wH + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = wI
	if wI != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
dt:
	wJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < wJ {
		goto du
	}
	wK = wJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = wK
	if wK != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
du:
	wL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < wL {
		goto dv
	}
	wM = wL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = wM
	if wM != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
dv:
	wN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < wN {
		goto dw
	}
	wO = wN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = wO
	if wO != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
dw:
	aS = m.Env.PyDict_New(m)
	a = m.M
	if aS == 0 {
		c = b
		d = 1
		e = 291
		goto a
	}
	wP = 0
	k4 = 291
	wQ = m.G1
	P2 = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[178])))
	P3 = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[179])))
	P4 = m.Env.PyDict_SetItem(m, aS, P2, P3)
	a = m.M
	if P4 < wP {
		aD = aS
		aE = k4
		aF = wP
		goto k
	}
	wR = 0
	wS = m.G1
	P5 = *(*int32)(unsafe.Add(a, uint32(wS)+uint32(_consts[137])))
	P6 = *(*int32)(unsafe.Add(a, uint32(wS)+uint32(_consts[180])))
	P7 = m.Env.PyDict_SetItem(m, aS, P5, P6)
	a = m.M
	if P7 < wR {
		aD = aS
		aE = k4
		aF = wR
		goto k
	}
	iR = 0
	fT = m.G1
	P8 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[181])))
	P9 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[75])))
	Qa = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[1])))
	Qb = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[182])))
	bZ = Fn1780(m, fT+664576, iR, P8, iR, P9, Qa, Qb)
	a = m.M
	if bZ == iR {
		c4 = aS
		c5 = k4
		c6 = iR
		goto x
	}
	Qc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+76)) = aS
	fU = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fU {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = fU + 1
	if fU == 1073741823 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = fU
	if fU != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aw:
	wT = 0
	wU = m.G1
	Qd = *(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[1])))
	Qe = *(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[181])))
	Qf = m.Env.PyDict_SetItem(m, Qd, Qe, bZ)
	a = m.M
	if !(wT <= Qf) {
		O = 291
		P = bZ
		Q = wT
		goto e
	}
	wV = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < wV {
		goto dx
	}
	wW = wV + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = wW
	if wW != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
dx:
	bC = m.Env.PyDict_New(m)
	a = m.M
	if bC == 0 {
		c = b
		d = 1
		e = 308
		goto a
	}
	wX = 0
	wY = m.G1
	Qg = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[178])))
	Qh = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[179])))
	Qi = m.Env.PyDict_SetItem(m, bC, Qg, Qh)
	a = m.M
	if Qi < wX {
		lw = wX
		goto ap
	}
	wZ = 0
	w0 = m.G1
	Qj = *(*int32)(unsafe.Add(a, uint32(w0)+uint32(_consts[137])))
	Qk = *(*int32)(unsafe.Add(a, uint32(w0)+uint32(_consts[180])))
	Ql = m.Env.PyDict_SetItem(m, bC, Qj, Qk)
	a = m.M
	if Ql < wZ {
		lw = wZ
		goto ap
	}
	iS = 0
	fV = m.G1
	Qm = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[183])))
	Qn = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[75])))
	Qo = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[1])))
	Qp = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[184])))
	b0 = Fn1780(m, fV+664592, iS, Qm, iS, Qn, Qo, Qp)
	a = m.M
	if b0 == iS {
		lw = iS
		goto ap
	}
	Qq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+76)) = bC
	fW = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fW {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = fW + 1
	if fW == 1073741823 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = fW
	if fW != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
ax:
	w1 = 0
	w2 = m.G1
	Qr = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[1])))
	Qs = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[183])))
	Qt = m.Env.PyDict_SetItem(m, Qr, Qs, b0)
	a = m.M
	if !(w1 <= Qt) {
		V = b0
		W = 308
		X = w1
		Y = 0
		goto f
	}
	w3 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < w3 {
		goto dy
	}
	w4 = w3 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = w4
	if w4 != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
dy:
	aT = m.Env.PyDict_New(m)
	a = m.M
	if aT == 0 {
		c = b
		d = 1
		e = 326
		goto a
	}
	w5 = 0
	k5 = 326
	w6 = m.G1
	Qu = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[185])))
	Qv = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[180])))
	Qw = m.Env.PyDict_SetItem(m, aT, Qu, Qv)
	a = m.M
	if Qw < w5 {
		aD = aT
		aE = k5
		aF = w5
		goto k
	}
	w7 = 0
	w8 = m.G1
	Qx = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[137])))
	Qy = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[180])))
	Qz = m.Env.PyDict_SetItem(m, aT, Qx, Qy)
	a = m.M
	if Qz < w7 {
		aD = aT
		aE = k5
		aF = w7
		goto k
	}
	iT = 0
	fX = m.G1
	QA = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[186])))
	QB = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[75])))
	QC = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[1])))
	QD = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[187])))
	b1 = Fn1780(m, fX+664608, iT, QA, iT, QB, QC, QD)
	a = m.M
	if b1 == iT {
		am = aT
		an = k5
		ao = iT
		goto h
	}
	QE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b1)+76)) = aT
	fY = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fY {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = fY + 1
	if fY == 1073741823 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = fY
	if fY != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ay:
	w9 = 0
	xa = m.G1
	QF = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[1])))
	QG = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[186])))
	QH = m.Env.PyDict_SetItem(m, QF, QG, b1)
	a = m.M
	if !(w9 <= QH) {
		O = 326
		P = b1
		Q = w9
		goto e
	}
	xb = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < xb {
		goto dz
	}
	xc = xb + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = xc
	if xc != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
dz:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	QI = m.G1
	QJ = *(*int32)(unsafe.Add(a, uint32(QI)+uint32(_consts[188])))
	eA = Fn1776(m, QJ, b+52, -2147483648)
	a = m.M
	if eA == 0 {
		c = b
		d = 1
		e = 354
		goto a
	}
	xd = 0
	xe = m.G1
	QK = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[1])))
	QL = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[189])))
	QM = m.Env.PyDict_SetItem(m, QK, QL, eA)
	a = m.M
	if !(xd <= QM) {
		O = 354
		P = eA
		Q = xd
		goto e
	}
	xf = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < xf {
		goto dA
	}
	xg = xf + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = xg
	if xg != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
dA:
	bn = m.Env.PyDict_New(m)
	a = m.M
	if bn == 0 {
		c = b
		d = 1
		e = 357
		goto a
	}
	xh = 0
	xi = m.G1
	QN = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[178])))
	QO = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[190])))
	QP = m.Env.PyDict_SetItem(m, bn, QN, QO)
	a = m.M
	if QP < xh {
		jx = xh
		goto X
	}
	xj = 0
	xk = m.G1
	QQ = *(*int32)(unsafe.Add(a, uint32(xk)+uint32(_consts[135])))
	QR = *(*int32)(unsafe.Add(a, uint32(xk)+uint32(_consts[136])))
	QS = m.Env.PyDict_SetItem(m, bn, QQ, QR)
	a = m.M
	if QS < xj {
		jx = xj
		goto X
	}
	xl = 0
	xm = m.G1
	QT = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[137])))
	QU = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[39])))
	QV = m.Env.PyDict_SetItem(m, bn, QT, QU)
	a = m.M
	if QV < xl {
		jx = xl
		goto X
	}
	iU = 0
	fZ = m.G1
	QW = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[191])))
	QX = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[75])))
	QY = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[1])))
	QZ = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[192])))
	b2 = Fn1780(m, fZ+664624, iU, QW, iU, QX, QY, QZ)
	a = m.M
	if b2 == iU {
		jx = iU
		goto X
	}
	Q0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b2)+76)) = bn
	f0 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < f0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = f0 + 1
	if f0 == 1073741823 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = f0
	if f0 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
az:
	xn = 0
	xo = m.G1
	Q1 = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[1])))
	Q2 = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[191])))
	Q3 = m.Env.PyDict_SetItem(m, Q1, Q2, b2)
	a = m.M
	if !(xn <= Q3) {
		V = b2
		W = 357
		X = xn
		Y = 0
		goto f
	}
	xp = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < xp {
		goto dB
	}
	xq = xp + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = xq
	if xq != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
dB:
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax == 0 {
		c = b
		d = 1
		e = 392
		goto a
	}
	xr = 0
	iV = 392
	xs = m.G1
	Q4 = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[178])))
	Q5 = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[179])))
	Q6 = m.Env.PyDict_SetItem(m, ax, Q4, Q5)
	a = m.M
	if Q6 < xr {
		aD = ax
		aE = iV
		aF = xr
		goto k
	}
	xt = 0
	xu = m.G1
	Q7 = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[135])))
	Q8 = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[136])))
	Q9 = m.Env.PyDict_SetItem(m, ax, Q7, Q8)
	a = m.M
	if Q9 < xt {
		aD = ax
		aE = iV
		aF = xt
		goto k
	}
	xv = 0
	xw = m.G1
	Ra = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[137])))
	Rb = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[39])))
	Rc = m.Env.PyDict_SetItem(m, ax, Ra, Rb)
	a = m.M
	if Rc < xv {
		aD = ax
		aE = iV
		aF = xv
		goto k
	}
	iW = 0
	f1 = m.G1
	Rd = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[193])))
	Re = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[75])))
	Rf = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[1])))
	Rg = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[194])))
	b3 = Fn1780(m, f1+664640, iW, Rd, iW, Re, Rf, Rg)
	a = m.M
	if b3 == iW {
		am = ax
		an = iV
		ao = iW
		goto h
	}
	Rh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3)+76)) = ax
	f2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < f2 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = f2 + 1
	if f2 == 1073741823 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = f2
	if f2 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aA:
	xx = 0
	xy = m.G1
	Ri = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[1])))
	Rj = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[193])))
	Rk = m.Env.PyDict_SetItem(m, Ri, Rj, b3)
	a = m.M
	if !(xx <= Rk) {
		O = 392
		P = b3
		Q = xx
		goto e
	}
	xz = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < xz {
		goto dC
	}
	xA = xz + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = xA
	if xA != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
dC:
	xB = 0
	iX = m.G1
	Rl = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[4])))
	xC = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[195])))
	Rm = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[75])))
	Rn = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[196])))
	f = Fn1774(m, xB, Rl, xC, xC, Rm, Rn)
	a = m.M
	if f == 0 {
		c = b
		d = 1
		e = 414
		goto a
	}
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		O = 414
		P = f
		Q = xB
		goto e
	}
	xD = 0
	b4 = 414
	xE = m.G1
	Ro = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[197])))
	Rp = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[198])))
	Rq = m.Env.PyDict_SetItem(m, D, Ro, Rp)
	a = m.M
	if Rq < xD {
		a0 = D
		a1 = b4
		a2 = xD
		goto l
	}
	xF = 0
	xG = m.G1
	Rr = *(*int32)(unsafe.Add(a, uint32(xG)+uint32(_consts[199])))
	Rs = *(*int32)(unsafe.Add(a, uint32(xG)+uint32(_consts[200])))
	Rt = m.Env.PyDict_SetItem(m, D, Rr, Rs)
	a = m.M
	if Rt < xF {
		a0 = D
		a1 = b4
		a2 = xF
		goto l
	}
	xH = 0
	xI = m.G1
	Ru = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[201])))
	Rv = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[202])))
	Rw = m.Env.PyDict_SetItem(m, D, Ru, Rv)
	a = m.M
	if Rw < xH {
		a0 = D
		a1 = b4
		a2 = xH
		goto l
	}
	xJ = 0
	xK = m.G1
	Rx = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[203])))
	Ry = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[204])))
	Rz = m.Env.PyDict_SetItem(m, D, Rx, Ry)
	a = m.M
	if Rz < xJ {
		a0 = D
		a1 = b4
		a2 = xJ
		goto l
	}
	xL = 0
	xM = m.G1
	RA = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[205])))
	RB = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[206])))
	RC = m.Env.PyDict_SetItem(m, D, RA, RB)
	a = m.M
	if RC < xL {
		a0 = D
		a1 = b4
		a2 = xL
		goto l
	}
	xN = 0
	xO = m.G1
	RD = *(*int32)(unsafe.Add(a, uint32(xO)+uint32(_consts[207])))
	RE = *(*int32)(unsafe.Add(a, uint32(xO)+uint32(_consts[208])))
	RF = m.Env.PyDict_SetItem(m, D, RD, RE)
	a = m.M
	if RF < xN {
		a0 = D
		a1 = b4
		a2 = xN
		goto l
	}
	xP = 0
	xQ = m.G1
	RG = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[209])))
	RH = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[210])))
	RI = m.Env.PyDict_SetItem(m, D, RG, RH)
	a = m.M
	if RI < xP {
		a0 = D
		a1 = b4
		a2 = xP
		goto l
	}
	RJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	RK = m.G10
	RL = m.G1
	xR = *(*int32)(unsafe.Add(a, uint32(RL)+uint32(_consts[93])))
	if RJ != RK {
		goto gK
	}
	RM = m.Env.PyDict_SetItem(m, f, xR, D)
	a = m.M
	xS = RM
gL:
	xT = 0
	if xS < xT {
		gR = D
		gS = b4
		gT = xT
		gU = f
		goto I
	}
	xU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < xU {
		goto dD
	}
	xV = xU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = xV
	if xV != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
dD:
	k6 = 421
	RO = m.G1
	RP = *(*int32)(unsafe.Add(a, uint32(RO)+uint32(_consts[25])))
	eB = Fn1773(m, RP)
	a = m.M
	if eB == 0 {
		jv = k6
		goto Y
	}
	RQ = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = RQ
	k7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k7
	RR = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(RR)+uint32(_consts[211])))
	if cN != 0 {
		goto gM
	}
	eM = k6
	eN = eB
	eO = k7
	goto B
gK:
	RN = m.Env.PyObject_SetItem(m, f, xR, D)
	a = m.M
	xS = RN
	goto gL
gM:
	xW = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < xW {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = xW + 1
gN:
	cO = m.Env.PyObject_Vectorcall(m, eB, b+52, int32(-2147483648), cN)
	a = m.M
	xX = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < xX {
		goto dE
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = xY
	if xY != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
dE:
	xZ = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < xZ {
		goto dF
	}
	x0 = xZ + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = x0
	if x0 != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
dF:
	if cO == 0 {
		lu = k6
		lv = k7
		goto aq
	}
	RS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	RT = m.G10
	RU = m.G1
	x1 = *(*int32)(unsafe.Add(a, uint32(RU)+uint32(_consts[197])))
	if RS != RT {
		goto gO
	}
	RV = m.Env.PyDict_SetItem(m, f, x1, cO)
	a = m.M
	x2 = RV
gP:
	x3 = 0
	if x3 <= x2 {
		goto gQ
	}
	br = cO
	bs = 421
	bt = x3
m:
	C1 = br
	C2 = bs
	C3 = bt
	C4 = 0
	C5 = f
	goto fO
gO:
	RW = m.Env.PyObject_SetItem(m, f, x1, cO)
	a = m.M
	x2 = RW
	goto gP
gQ:
	x4 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < x4 {
		goto dG
	}
	x5 = x4 + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = x5
	if x5 != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
dG:
	RX = m.G1
	RY = *(*int32)(unsafe.Add(a, uint32(RX)+uint32(_consts[25])))
	eC = Fn1773(m, RY)
	a = m.M
	if eC == 0 {
		O = 422
		P = f
		Q = 0
		goto e
	}
	RZ = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = RZ
	k8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k8
	R0 = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(R0)+uint32(_consts[211])))
	if cP == k8 {
		yb = eC
		goto gR
	}
	x6 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < x6 {
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = x6 + 1
gS:
	cQ = m.Env.PyObject_Vectorcall(m, eC, b+52, int32(-2147483648), cP)
	a = m.M
	x7 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < x7 {
		goto dH
	}
	x8 = x7 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = x8
	if x8 != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
dH:
	x9 = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < x9 {
		goto dI
	}
	ya = x9 + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = ya
	if ya != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
dI:
	if cQ != 0 {
		goto gT
	}
	yb = 0
gR:
	CY = 422
	CZ = k8
	C0 = yb
gU:
	ju = 0
	fc = b
	fd = g
	fe = CY
	ff = ju
	fg = ju
	fh = ju
	fi = ju
	fj = f
	fk = CZ
	fl = C0
	goto Q
gT:
	R1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R2 = m.G10
	R3 = m.G1
	yc = *(*int32)(unsafe.Add(a, uint32(R3)+uint32(_consts[199])))
	if R1 != R2 {
		goto gV
	}
	R4 = m.Env.PyDict_SetItem(m, f, yc, cQ)
	a = m.M
	yd = R4
gW:
	ye = 0
	if ye <= yd {
		goto gX
	}
	br = cQ
	bs = 422
	bt = ye
	goto m
gV:
	R5 = m.Env.PyObject_SetItem(m, f, yc, cQ)
	a = m.M
	yd = R5
	goto gW
gX:
	yf = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < yf {
		goto dJ
	}
	yg = yf + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = yg
	if yg != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
dJ:
	R6 = m.G1
	R7 = *(*int32)(unsafe.Add(a, uint32(R6)+uint32(_consts[25])))
	eD = Fn1773(m, R7)
	a = m.M
	if eD == 0 {
		O = 423
		P = f
		Q = 0
		goto e
	}
	R8 = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R8
	k9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k9
	R9 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(R9)+uint32(_consts[211])))
	if cR == k9 {
		ym = eD
		goto gY
	}
	yh = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < yh {
		goto gZ
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = yh + 1
gZ:
	cS = m.Env.PyObject_Vectorcall(m, eD, b+52, int32(-2147483648), cR)
	a = m.M
	yi = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < yi {
		goto dK
	}
	yj = yi + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = yj
	if yj != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
dK:
	yk = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < yk {
		goto dL
	}
	yl = yk + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = yl
	if yl != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
dL:
	if cS != 0 {
		goto g0
	}
	ym = 0
gY:
	lz = 423
	lA = ym
	lB = f
	lC = k9
	goto ao
g0:
	Sa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Sb = m.G10
	Sc = m.G1
	yn = *(*int32)(unsafe.Add(a, uint32(Sc)+uint32(_consts[201])))
	if Sa != Sb {
		goto g1
	}
	Sd = m.Env.PyDict_SetItem(m, f, yn, cS)
	a = m.M
	yo = Sd
g2:
	yp = 0
	if yp <= yo {
		goto g3
	}
	br = cS
	bs = 423
	bt = yp
	goto m
g1:
	Se = m.Env.PyObject_SetItem(m, f, yn, cS)
	a = m.M
	yo = Se
	goto g2
g3:
	yq = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < yq {
		goto dM
	}
	yr = yq + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = yr
	if yr != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
dM:
	la = 424
	Sf = m.G1
	Sg = *(*int32)(unsafe.Add(a, uint32(Sf)+uint32(_consts[25])))
	eE = Fn1773(m, Sg)
	a = m.M
	if eE == 0 {
		jv = la
		goto Y
	}
	Sh = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Sh
	lb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lb
	Si = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(Si)+uint32(_consts[211])))
	if cT == 0 {
		eM = la
		eN = eE
		eO = lb
		goto B
	}
	ys = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ys {
		goto g4
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = ys + 1
g4:
	cU = m.Env.PyObject_Vectorcall(m, eE, b+52, int32(-2147483648), cT)
	a = m.M
	yt = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < yt {
		goto dN
	}
	yu = yt + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = yu
	if yu != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
dN:
	yv = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < yv {
		goto dO
	}
	yw = yv + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = yw
	if yw != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
dO:
	if cU == 0 {
		lu = la
		lv = lb
		goto aq
	}
	Sj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Sk = m.G10
	Sl = m.G1
	yx = *(*int32)(unsafe.Add(a, uint32(Sl)+uint32(_consts[203])))
	if Sj != Sk {
		goto g5
	}
	Sm = m.Env.PyDict_SetItem(m, f, yx, cU)
	a = m.M
	yy = Sm
g6:
	yz = 0
	if yz <= yy {
		goto g7
	}
	br = cU
	bs = 424
	bt = yz
	goto m
g5:
	Sn = m.Env.PyObject_SetItem(m, f, yx, cU)
	a = m.M
	yy = Sn
	goto g6
g7:
	yA = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < yA {
		goto dP
	}
	yB = yA + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = yB
	if yB != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
dP:
	So = m.G1
	Sp = *(*int32)(unsafe.Add(a, uint32(So)+uint32(_consts[25])))
	eF = Fn1773(m, Sp)
	a = m.M
	if eF == 0 {
		O = 425
		P = f
		Q = 0
		goto e
	}
	Sq = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Sq
	lc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lc
	Sr = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(Sr)+uint32(_consts[211])))
	if cV == lc {
		yH = eF
		goto g8
	}
	yC = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < yC {
		goto g9
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = yC + 1
g9:
	cW = m.Env.PyObject_Vectorcall(m, eF, b+52, int32(-2147483648), cV)
	a = m.M
	yD = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < yD {
		goto dQ
	}
	yE = yD + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = yE
	if yE != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
dQ:
	yF = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < yF {
		goto dR
	}
	yG = yF + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = yG
	if yG != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
dR:
	if cW != 0 {
		goto ha
	}
	yH = 0
g8:
	CY = 425
	CZ = lc
	C0 = yH
	goto gU
ha:
	Ss = *(*int32)(unsafe.Add(a, uint32(f)+4))
	St = m.G10
	Su = m.G1
	yI = *(*int32)(unsafe.Add(a, uint32(Su)+uint32(_consts[205])))
	if Ss != St {
		goto hb
	}
	Sv = m.Env.PyDict_SetItem(m, f, yI, cW)
	a = m.M
	yJ = Sv
hc:
	yK = 0
	if yK <= yJ {
		goto hd
	}
	br = cW
	bs = 425
	bt = yK
	goto m
hb:
	Sw = m.Env.PyObject_SetItem(m, f, yI, cW)
	a = m.M
	yJ = Sw
	goto hc
hd:
	yL = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < yL {
		goto dS
	}
	yM = yL + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = yM
	if yM != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
dS:
	Sx = m.G1
	Sy = *(*int32)(unsafe.Add(a, uint32(Sx)+uint32(_consts[25])))
	eG = Fn1773(m, Sy)
	a = m.M
	if eG == 0 {
		O = 426
		P = f
		Q = 0
		goto e
	}
	Sz = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Sz
	ld = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ld
	SA = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(SA)+uint32(_consts[211])))
	if cX == ld {
		yS = eG
		goto he
	}
	yN = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < yN {
		goto hf
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = yN + 1
hf:
	cY = m.Env.PyObject_Vectorcall(m, eG, b+52, int32(-2147483648), cX)
	a = m.M
	yO = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < yO {
		goto dT
	}
	yP = yO + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = yP
	if yP != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
dT:
	yQ = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < yQ {
		goto dU
	}
	yR = yQ + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = yR
	if yR != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
dU:
	if cY != 0 {
		goto hg
	}
	yS = 0
he:
	lz = 426
	lA = yS
	lB = f
	lC = ld
	goto ao
hg:
	SB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	SC = m.G10
	SD = m.G1
	yT = *(*int32)(unsafe.Add(a, uint32(SD)+uint32(_consts[207])))
	if SB != SC {
		goto hh
	}
	SE = m.Env.PyDict_SetItem(m, f, yT, cY)
	a = m.M
	yU = SE
hi:
	yV = 0
	if yV <= yU {
		goto hj
	}
	br = cY
	bs = 426
	bt = yV
	goto m
hh:
	SF = m.Env.PyObject_SetItem(m, f, yT, cY)
	a = m.M
	yU = SF
	goto hi
hj:
	yW = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < yW {
		goto dV
	}
	yX = yW + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = yX
	if yX != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
dV:
	le = 427
	SG = m.G1
	SH = *(*int32)(unsafe.Add(a, uint32(SG)+uint32(_consts[25])))
	eH = Fn1773(m, SH)
	a = m.M
	if eH == 0 {
		jv = le
		goto Y
	}
	SI = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = SI
	lf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lf
	SJ = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(SJ)+uint32(_consts[211])))
	if cZ == 0 {
		eM = le
		eN = eH
		eO = lf
		goto B
	}
	yY = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < yY {
		goto hk
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = yY + 1
hk:
	c0 = m.Env.PyObject_Vectorcall(m, eH, b+52, int32(-2147483648), cZ)
	a = m.M
	yZ = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < yZ {
		goto dW
	}
	y0 = yZ + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = y0
	if y0 != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
dW:
	y1 = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < y1 {
		goto dX
	}
	y2 = y1 + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = y2
	if y2 != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
dX:
	if c0 == 0 {
		lu = le
		lv = lf
		goto aq
	}
	SK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	SL = m.G10
	SM = m.G1
	y3 = *(*int32)(unsafe.Add(a, uint32(SM)+uint32(_consts[209])))
	if SK != SL {
		goto hl
	}
	SN = m.Env.PyDict_SetItem(m, f, y3, c0)
	a = m.M
	y4 = SN
hm:
	y5 = 0
	if y5 <= y4 {
		goto hn
	}
	br = c0
	bs = 427
	bt = y5
	goto m
hl:
	SO = m.Env.PyObject_SetItem(m, f, y3, c0)
	a = m.M
	y4 = SO
	goto hm
hn:
	y6 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < y6 {
		goto dY
	}
	y7 = y6 + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = y7
	if y7 != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
dY:
	ay = m.Env.PyDict_New(m)
	a = m.M
	if ay == 0 {
		O = 429
		P = f
		Q = 0
		goto e
	}
	y8 = 0
	iY = 429
	y9 = m.G1
	SP = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[212])))
	SQ = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[179])))
	SR = m.Env.PyDict_SetItem(m, ay, SP, SQ)
	a = m.M
	if SR < y8 {
		a0 = ay
		a1 = iY
		a2 = y8
		goto l
	}
	za = 0
	zb = m.G1
	SS = *(*int32)(unsafe.Add(a, uint32(zb)+uint32(_consts[213])))
	ST = *(*int32)(unsafe.Add(a, uint32(zb)+uint32(_consts[89])))
	SU = m.Env.PyDict_SetItem(m, ay, SS, ST)
	a = m.M
	if SU < za {
		a0 = ay
		a1 = iY
		a2 = za
		goto l
	}
	zc = 0
	zd = m.G1
	SV = *(*int32)(unsafe.Add(a, uint32(zd)+uint32(_consts[137])))
	SW = *(*int32)(unsafe.Add(a, uint32(zd)+uint32(_consts[53])))
	SX = m.Env.PyDict_SetItem(m, ay, SV, SW)
	a = m.M
	if SX < zc {
		a0 = ay
		a1 = iY
		a2 = zc
		goto l
	}
	lg = 0
	f3 = m.G1
	SY = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[214])))
	SZ = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[75])))
	S0 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[1])))
	S1 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[215])))
	bD = Fn1780(m, f3+664656, 2, SY, lg, SZ, S0, S1)
	a = m.M
	if bD == lg {
		gR = ay
		gS = iY
		gT = lg
		gU = f
		goto I
	}
	S2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	S3 = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(S3)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(bD)+64)) = lh
	ze = *(*int32)(unsafe.Add(a, uint32(lh)))
	if 1073741823 < ze {
		goto ho
	}
	*(*int32)(unsafe.Add(a, uint32(lh))) = ze + 1
ho:
	*(*int32)(unsafe.Add(a, uint32(bD)+76)) = ay
	f4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < f4 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = f4 + 1
	if f4 == 1073741823 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = f4
	if f4 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aB:
	c1 = Fn1781(m, bD)
	a = m.M
	if c1 == 0 {
		eM = 429
		eN = bD
		eO = 0
		goto B
	}
	zf = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < zf {
		goto dZ
	}
	zg = zf + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = zg
	if zg != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
dZ:
	S4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S5 = m.G10
	S6 = m.G1
	zh = *(*int32)(unsafe.Add(a, uint32(S6)+uint32(_consts[173])))
	if S4 != S5 {
		goto hp
	}
	S7 = m.Env.PyDict_SetItem(m, f, zh, c1)
	a = m.M
	zi = S7
hq:
	zj = 0
	if zj <= zi {
		goto hr
	}
	br = c1
	bs = 429
	bt = zj
	goto m
hp:
	S8 = m.Env.PyObject_SetItem(m, f, zh, c1)
	a = m.M
	zi = S8
	goto hq
hr:
	zk = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < zk {
		goto d0
	}
	zl = zk + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = zl
	if zl != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
d0:
	bE = m.Env.PyDict_New(m)
	a = m.M
	if bE == 0 {
		O = 511
		P = f
		Q = 0
		goto e
	}
	zm = 0
	zn = 511
	zo = m.G1
	S9 = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[137])))
	Ta = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[151])))
	Tb = m.Env.PyDict_SetItem(m, bE, S9, Ta)
	a = m.M
	if Tb < zm {
		a0 = bE
		a1 = zn
		a2 = zm
		goto l
	}
	iZ = 0
	f5 = m.G1
	Tc = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[217])))
	Td = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[75])))
	Te = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[1])))
	Tf = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[218])))
	bF = Fn1780(m, f5+664672, iZ, Tc, iZ, Td, Te, Tf)
	a = m.M
	if bF == iZ {
		gR = bE
		gS = zn
		gT = iZ
		gU = f
		goto I
	}
	Tg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+76)) = bE
	f6 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < f6 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = f6 + 1
	if f6 == 1073741823 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = f6
	if f6 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aC:
	Th = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Ti = m.G10
	Tj = m.G1
	zp = *(*int32)(unsafe.Add(a, uint32(Tj)+uint32(_consts[219])))
	if Th != Ti {
		goto hs
	}
	Tk = m.Env.PyDict_SetItem(m, f, zp, bF)
	a = m.M
	zq = Tk
ht:
	zr = 0
	if zr <= zq {
		goto hu
	}
	eM = 511
	eN = bF
	eO = zr
	goto B
hs:
	Tl = m.Env.PyObject_SetItem(m, f, zp, bF)
	a = m.M
	zq = Tl
	goto ht
hu:
	zs = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < zs {
		goto d1
	}
	zt = zs + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = zt
	if zt != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
d1:
	zu = 522
	bG = m.Env.PyDict_New(m)
	a = m.M
	if bG == 0 {
		jv = zu
		goto Y
	}
	zv = 0
	zw = m.G1
	Tm = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[220])))
	Tn = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[80])))
	To = m.Env.PyDict_SetItem(m, bG, Tm, Tn)
	a = m.M
	if To < zv {
		lt = zv
		goto aD
	}
	zx = 0
	zy = m.G1
	Tp = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[137])))
	Tq = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[151])))
	Tr = m.Env.PyDict_SetItem(m, bG, Tp, Tq)
	a = m.M
	if Tr < zx {
		lt = zx
		goto aD
	}
	i0 = 0
	f7 = m.G1
	Ts = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[221])))
	Tt = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[75])))
	Tu = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[1])))
	Tv = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[222])))
	bH = Fn1780(m, f7+664688, i0, Ts, i0, Tt, Tu, Tv)
	a = m.M
	if bH == i0 {
		lt = i0
		goto aD
	}
	Tw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+76)) = bG
	f8 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < f8 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = f8 + 1
	if f8 == 1073741823 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = f8
	if f8 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aE:
	Tx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Ty = m.G10
	Tz = m.G1
	zz = *(*int32)(unsafe.Add(a, uint32(Tz)+uint32(_consts[223])))
	if Tx != Ty {
		goto hv
	}
	TA = m.Env.PyDict_SetItem(m, f, zz, bH)
	a = m.M
	zA = TA
hw:
	zB = 0
	if zB <= zA {
		goto hx
	}
	br = bH
	bs = 522
	bt = zB
	goto m
aD:
	jA = zu
	jB = bG
	jC = 0
	jD = f
	jE = lt
	goto W
hv:
	TB = m.Env.PyObject_SetItem(m, f, zz, bH)
	a = m.M
	zA = TB
	goto hw
hx:
	zC = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < zC {
		goto d2
	}
	zD = zC + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = zD
	if zD != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
d2:
	zE = m.G1
	TC = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[4])))
	TD = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[195])))
	TE = m.G8
	aU = Fn1775(m, TE, TD, TC, f)
	a = m.M
	if aU == 0 {
		O = 414
		P = f
		Q = 0
		goto e
	}
	TF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	i1 = 413
	TG = m.G1
	TH = *(*int32)(unsafe.Add(a, uint32(TG)+uint32(_consts[24])))
	eI = Fn1773(m, TH)
	a = m.M
	if eI == 0 {
		br = aU
		bs = i1
		bt = 0
		goto m
	}
	TI = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = TI
	i2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i2
	TJ = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(TJ)+uint32(_consts[95])))
	if c2 == i2 {
		gW = aU
		gX = i1
		gY = eI
		gZ = i2
		g0 = f
		goto G
	}
	zF = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < zF {
		goto hy
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = zF + 1
hy:
	f9 = m.Env.PyObject_Vectorcall(m, eI, b+52, int32(-2147483648), c2)
	a = m.M
	zG = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < zG {
		goto d3
	}
	zH = zG + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = zH
	if zH != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
d3:
	zI = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < zI {
		goto d4
	}
	zJ = zI + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = zJ
	if zJ != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
d4:
	if f9 == 0 {
		gW = aU
		gX = i1
		gY = 0
		gZ = i2
		g0 = f
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU
	zK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zK
	eJ = Fn1776(m, f9, b+52, -2147483647)
	a = m.M
	zL = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < zL {
		goto d5
	}
	zM = zL + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = zM
	if zM != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
d5:
	if eJ == 0 {
		gR = aU
		gS = i1
		gT = zK
		gU = f
		goto I
	}
	zN = 0
	zO = m.G1
	TK = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[1])))
	TL = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[195])))
	TM = m.Env.PyDict_SetItem(m, TK, TL, eJ)
	a = m.M
	if !(zN <= TM) {
		zP = 0
		eU = aU
		eV = 414
		eW = eJ
		eX = zP
		eY = zN
		eZ = zP
		e0 = f
		goto C
	}
	zQ = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < zQ {
		goto d6
	}
	zR = zQ + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = zR
	if zR != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
d6:
	zS = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < zS {
		goto d7
	}
	zT = zS + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = zT
	if zT != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
d7:
	zU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < zU {
		goto d8
	}
	zV = zU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = zV
	if zV != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d8:
	aV = m.Env.PyDict_New(m)
	a = m.M
	if aV == 0 {
		c = b
		d = 1
		e = 528
		goto a
	}
	zW = 0
	zX = m.G1
	TN = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[212])))
	TO = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[179])))
	TP = m.Env.PyDict_SetItem(m, aV, TN, TO)
	a = m.M
	if TP < zW {
		gF = zW
		goto K
	}
	zY = 0
	zZ = m.G1
	TQ = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[162])))
	TR = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[224])))
	TS = m.Env.PyDict_SetItem(m, aV, TQ, TR)
	a = m.M
	if TS < zY {
		gF = zY
		goto K
	}
	z0 = 0
	z1 = m.G1
	TT = *(*int32)(unsafe.Add(a, uint32(z1)+uint32(_consts[225])))
	TU = *(*int32)(unsafe.Add(a, uint32(z1)+uint32(_consts[89])))
	TV = m.Env.PyDict_SetItem(m, aV, TT, TU)
	a = m.M
	if TV < z0 {
		gF = z0
		goto K
	}
	z2 = 0
	z3 = m.G1
	TW = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[137])))
	TX = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[226])))
	TY = m.Env.PyDict_SetItem(m, aV, TW, TX)
	a = m.M
	if TY < z2 {
		gF = z2
		goto K
	}
	i3 = 0
	ga = m.G1
	TZ = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[227])))
	T1 = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[75])))
	T2 = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[1])))
	T3 = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[228])))
	b5 = Fn1780(m, ga+664704, i3, TZ, i3, T1, T2, T3)
	a = m.M
	if b5 == i3 {
		gF = i3
		goto K
	}
	T4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5)+76)) = aV
	gb = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gb {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = gb + 1
	if gb == 1073741823 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = gb
	if gb != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aF:
	z4 = 0
	z5 = m.G1
	T5 = *(*int32)(unsafe.Add(a, uint32(z5)+uint32(_consts[1])))
	T6 = *(*int32)(unsafe.Add(a, uint32(z5)+uint32(_consts[227])))
	T7 = m.Env.PyDict_SetItem(m, T5, T6, b5)
	a = m.M
	if z4 <= T7 {
		goto hz
	}
	V = b5
	W = 528
	X = z4
	Y = 0
	goto f
K:
	jt = 0
	a3 = b
	a4 = g
	a5 = 528
	a6 = jt
	a7 = jt
	a8 = jt
	a9 = jt
	ba = aV
	bb = gF
	goto p
hz:
	z6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < z6 {
		goto d9
	}
	z7 = z6 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = z7
	if z7 != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
d9:
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		c = b
		d = 1
		e = 583
		goto a
	}
	z8 = 0
	gc = 583
	z9 = m.G1
	T8 = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[229])))
	T9 = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[164])))
	Ua = m.Env.PyDict_SetItem(m, ab, T8, T9)
	a = m.M
	if Ua < z8 {
		aD = ab
		aE = gc
		aF = z8
		goto k
	}
	Aa = 0
	Ab = m.G1
	Ub = *(*int32)(unsafe.Add(a, uint32(Ab)+uint32(_consts[86])))
	Uc = *(*int32)(unsafe.Add(a, uint32(Ab)+uint32(_consts[77])))
	Ud = m.Env.PyDict_SetItem(m, ab, Ub, Uc)
	a = m.M
	if Ud < Aa {
		aD = ab
		aE = gc
		aF = Aa
		goto k
	}
	Ac = 0
	Ad = m.G1
	Ue = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[230])))
	Uf = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[231])))
	Ug = m.Env.PyDict_SetItem(m, ab, Ue, Uf)
	a = m.M
	if Ug < Ac {
		aD = ab
		aE = gc
		aF = Ac
		goto k
	}
	Ae = 0
	Af = m.G1
	Uh = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[137])))
	Ui = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[89])))
	Uj = m.Env.PyDict_SetItem(m, ab, Uh, Ui)
	a = m.M
	if Uj < Ae {
		aD = ab
		aE = gc
		aF = Ae
		goto k
	}
	i4 = 0
	gd = m.G1
	Uk = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[232])))
	Ul = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[75])))
	Um = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[1])))
	Un = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[233])))
	b6 = Fn1780(m, gd+664720, i4, Uk, i4, Ul, Um, Un)
	a = m.M
	if b6 == i4 {
		am = ab
		an = gc
		ao = i4
		goto h
	}
	Uo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b6)+76)) = ab
	ge = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ge {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ge + 1
	if ge == 1073741823 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ge
	if ge != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aG:
	Ag = 0
	Ah = m.G1
	Up = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[1])))
	Uq = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[232])))
	Ur = m.Env.PyDict_SetItem(m, Up, Uq, b6)
	a = m.M
	if !(Ag <= Ur) {
		O = 583
		P = b6
		Q = Ag
		goto e
	}
	Ai = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < Ai {
		goto ea
	}
	Aj = Ai + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = Aj
	if Aj != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
ea:
	bo = m.Env.PyDict_New(m)
	a = m.M
	if bo == 0 {
		c = b
		d = 1
		e = 623
		goto a
	}
	Ak = 0
	Al = m.G1
	Us = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[234])))
	Ut = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[164])))
	Uu = m.Env.PyDict_SetItem(m, bo, Us, Ut)
	a = m.M
	if Uu < Ak {
		jr = Ak
		goto Z
	}
	Am = 0
	An = m.G1
	Uv = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[86])))
	Uw = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[105])))
	Ux = m.Env.PyDict_SetItem(m, bo, Uv, Uw)
	a = m.M
	if Ux < Am {
		jr = Am
		goto Z
	}
	Ao = 0
	Ap = m.G1
	Uy = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[137])))
	Uz = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[235])))
	UA = m.Env.PyDict_SetItem(m, bo, Uy, Uz)
	a = m.M
	if UA < Ao {
		jr = Ao
		goto Z
	}
	i5 = 0
	gf = m.G1
	UB = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[236])))
	UC = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[75])))
	UD = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[1])))
	UE = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[237])))
	b7 = Fn1780(m, gf+664736, i5, UB, i5, UC, UD, UE)
	a = m.M
	if b7 == i5 {
		jr = i5
		goto Z
	}
	UF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b7)+76)) = bo
	gg = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gg {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = gg + 1
	if gg == 1073741823 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = gg
	if gg != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aH:
	Aq = 0
	Ar = m.G1
	UG = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[1])))
	UH = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[236])))
	UI = m.Env.PyDict_SetItem(m, UG, UH, b7)
	a = m.M
	if Aq <= UI {
		goto hA
	}
	V = b7
	W = 623
	X = Aq
	Y = 0
	goto f
Z:
	js = 0
	a3 = b
	a4 = g
	a5 = 623
	a6 = js
	a7 = js
	a8 = js
	a9 = js
	ba = bo
	bb = jr
	goto p
hA:
	As = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < As {
		goto eb
	}
	At = As + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = At
	if At != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
eb:
	az = m.Env.PyDict_New(m)
	a = m.M
	if az == 0 {
		c = b
		d = 1
		e = 662
		goto a
	}
	Au = 0
	i6 = 662
	Av = m.G1
	UJ = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[234])))
	UK = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[164])))
	UL = m.Env.PyDict_SetItem(m, az, UJ, UK)
	a = m.M
	if UL < Au {
		aD = az
		aE = i6
		aF = Au
		goto k
	}
	Aw = 0
	Ax = m.G1
	UM = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[86])))
	UN = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[105])))
	UO = m.Env.PyDict_SetItem(m, az, UM, UN)
	a = m.M
	if UO < Aw {
		aD = az
		aE = i6
		aF = Aw
		goto k
	}
	Ay = 0
	Az = m.G1
	UP = *(*int32)(unsafe.Add(a, uint32(Az)+uint32(_consts[137])))
	UQ = *(*int32)(unsafe.Add(a, uint32(Az)+uint32(_consts[89])))
	UR = m.Env.PyDict_SetItem(m, az, UP, UQ)
	a = m.M
	if UR < Ay {
		bN = az
		bO = i6
		bP = Ay
		goto n
	}
	i7 = 0
	gh = m.G1
	US = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[238])))
	UT = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[75])))
	UU = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[1])))
	UV = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[239])))
	b8 = Fn1780(m, gh+664752, i7, US, i7, UT, UU, UV)
	a = m.M
	if b8 == i7 {
		am = az
		an = i6
		ao = i7
		goto h
	}
	UW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b8)+76)) = az
	gi = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gi {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = gi + 1
	if gi == 1073741823 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = gi
	if gi != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aI:
	AA = 0
	AB = m.G1
	UX = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[1])))
	UY = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[238])))
	UZ = m.Env.PyDict_SetItem(m, UX, UY, b8)
	a = m.M
	if AA <= UZ {
		goto hB
	}
	O = 662
	P = b8
	Q = AA
	goto e
n:
	gE = 0
	hg = bN
	hh = bO
	hi = gE
	hj = gE
	hk = gE
	hl = gE
	hm = gE
	hn = bP
	goto N
hB:
	AC = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < AC {
		goto ec
	}
	AD = AC + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = AD
	if AD != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
ec:
	bp = m.Env.PyDict_New(m)
	a = m.M
	if bp == 0 {
		c = b
		d = 1
		e = 690
		goto a
	}
	AE = 0
	AF = m.G1
	U0 = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[234])))
	U1 = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[164])))
	U2 = m.Env.PyDict_SetItem(m, bp, U0, U1)
	a = m.M
	if U2 < AE {
		jp = AE
		goto aa
	}
	AG = 0
	AH = m.G1
	U3 = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[86])))
	U4 = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[105])))
	U5 = m.Env.PyDict_SetItem(m, bp, U3, U4)
	a = m.M
	if U5 < AG {
		jp = AG
		goto aa
	}
	AI = 0
	AJ = m.G1
	U6 = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[137])))
	U7 = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[89])))
	U8 = m.Env.PyDict_SetItem(m, bp, U6, U7)
	a = m.M
	if U8 < AI {
		jp = AI
		goto aa
	}
	i8 = 0
	gj = m.G1
	U9 = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[240])))
	Va = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[75])))
	Vb = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[1])))
	Vc = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[241])))
	b9 = Fn1780(m, gj+664768, i8, U9, i8, Va, Vb, Vc)
	a = m.M
	if b9 == i8 {
		jp = i8
		goto aa
	}
	Vd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b9)+76)) = bp
	gk = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gk {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = gk + 1
	if gk == 1073741823 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = gk
	if gk != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aJ:
	AK = 0
	AL = m.G1
	Ve = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[1])))
	Vf = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[240])))
	Vg = m.Env.PyDict_SetItem(m, Ve, Vf, b9)
	a = m.M
	if AK <= Vg {
		goto hC
	}
	aG = b9
	aH = 690
	aI = AK
	goto j
aa:
	jq = 0
	a3 = b
	a4 = g
	a5 = 690
	a6 = jq
	a7 = jq
	a8 = jq
	a9 = jq
	ba = bp
	bb = jp
	goto p
hC:
	AM = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < AM {
		goto ed
	}
	AN = AM + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = AN
	if AN != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
ed:
	aA = m.Env.PyDict_New(m)
	a = m.M
	if aA == 0 {
		c = b
		d = 1
		e = 718
		goto a
	}
	AO = 0
	i9 = 718
	AP = m.G1
	Vh = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[86])))
	Vi = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[105])))
	Vj = m.Env.PyDict_SetItem(m, aA, Vh, Vi)
	a = m.M
	if Vj < AO {
		bN = aA
		bO = i9
		bP = AO
		goto n
	}
	AQ = 0
	AR = m.G1
	Vk = *(*int32)(unsafe.Add(a, uint32(AR)+uint32(_consts[242])))
	Vl = *(*int32)(unsafe.Add(a, uint32(AR)+uint32(_consts[243])))
	Vm = m.Env.PyDict_SetItem(m, aA, Vk, Vl)
	a = m.M
	if Vm < AQ {
		bN = aA
		bO = i9
		bP = AQ
		goto n
	}
	AS = 0
	AT = m.G1
	Vn = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[137])))
	Vo = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[92])))
	Vp = m.Env.PyDict_SetItem(m, aA, Vn, Vo)
	a = m.M
	if Vp < AS {
		bN = aA
		bO = i9
		bP = AS
		goto n
	}
	ja = 0
	gl = m.G1
	Vq = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[244])))
	Vr = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[75])))
	Vs = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[1])))
	Vt = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[245])))
	ca = Fn1780(m, gl+664784, ja, Vq, ja, Vr, Vs, Vt)
	a = m.M
	if ca == ja {
		am = aA
		an = i9
		ao = ja
		goto h
	}
	Vu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ca)+76)) = aA
	gm = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gm {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = gm + 1
	if gm == 1073741823 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = gm
	if gm != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aK:
	AU = 0
	AV = m.G1
	Vv = *(*int32)(unsafe.Add(a, uint32(AV)+uint32(_consts[1])))
	Vw = *(*int32)(unsafe.Add(a, uint32(AV)+uint32(_consts[244])))
	Vx = m.Env.PyDict_SetItem(m, Vv, Vw, ca)
	a = m.M
	if !(AU <= Vx) {
		O = 718
		P = ca
		Q = AU
		goto e
	}
	AW = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < AW {
		goto ee
	}
	AX = AW + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = AX
	if AX != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
ee:
	li = m.G1
	Vy = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[1])))
	Vz = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[246])))
	VA = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[247])))
	VB = m.Env.PyDict_SetItem(m, Vy, Vz, VA)
	a = m.M
	if !(0 <= VB) {
		c = b
		d = 1
		e = 738
		goto a
	}
	bI = m.Env.PyDict_New(m)
	a = m.M
	if bI == 0 {
		c = b
		d = 1
		e = 743
		goto a
	}
	AY = 0
	AZ = m.G1
	VC = *(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[248])))
	VD = *(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[246])))
	VE = m.Env.PyDict_SetItem(m, bI, VC, VD)
	a = m.M
	if VE < AY {
		ls = AY
		goto aL
	}
	A0 = 0
	A1 = m.G1
	VF = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[137])))
	VG = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[89])))
	VH = m.Env.PyDict_SetItem(m, bI, VF, VG)
	a = m.M
	if VH < A0 {
		ls = A0
		goto aL
	}
	jb = 0
	gn = m.G1
	VI = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[249])))
	VJ = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[75])))
	VK = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[1])))
	VL = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[250])))
	cb = Fn1780(m, gn+664800, jb, VI, jb, VJ, VK, VL)
	a = m.M
	if cb == jb {
		ls = jb
		goto aL
	}
	VM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cb)+76)) = bI
	gp = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gp {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = gp + 1
	if gp == 1073741823 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = gp
	if gp != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aM:
	A2 = 0
	A3 = m.G1
	VN = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[1])))
	VO = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[249])))
	VP = m.Env.PyDict_SetItem(m, VN, VO, cb)
	a = m.M
	if A2 <= VP {
		goto hD
	}
	aG = cb
	aH = 743
	aI = A2
	goto j
aL:
	jo = 0
	a3 = b
	a4 = g
	a5 = 743
	a6 = jo
	a7 = jo
	a8 = jo
	a9 = jo
	ba = bI
	bb = ls
	goto p
hD:
	A4 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < A4 {
		goto ef
	}
	A5 = A4 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = A5
	if A5 != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
ef:
	aW = m.Env.PyDict_New(m)
	a = m.M
	if aW == 0 {
		c = b
		d = 1
		e = 762
		goto a
	}
	A6 = 0
	lj = 762
	A7 = m.G1
	VQ = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[248])))
	VR = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[246])))
	VS = m.Env.PyDict_SetItem(m, aW, VQ, VR)
	a = m.M
	if VS < A6 {
		bN = aW
		bO = lj
		bP = A6
		goto n
	}
	A8 = 0
	A9 = m.G1
	VT = *(*int32)(unsafe.Add(a, uint32(A9)+uint32(_consts[137])))
	VU = *(*int32)(unsafe.Add(a, uint32(A9)+uint32(_consts[39])))
	VV = m.Env.PyDict_SetItem(m, aW, VT, VU)
	a = m.M
	if VV < A8 {
		bN = aW
		bO = lj
		bP = A8
		goto n
	}
	jc = 0
	gq = m.G1
	VW = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[251])))
	VX = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[75])))
	VY = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[1])))
	VZ = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[252])))
	cc = Fn1780(m, gq+664816, jc, VW, jc, VX, VY, VZ)
	a = m.M
	if cc == jc {
		am = aW
		an = lj
		ao = jc
		goto h
	}
	V0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+76)) = aW
	gr = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gr {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = gr + 1
	if gr == 1073741823 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = gr
	if gr != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aN:
	Ba = 0
	Bb = m.G1
	V1 = *(*int32)(unsafe.Add(a, uint32(Bb)+uint32(_consts[1])))
	V2 = *(*int32)(unsafe.Add(a, uint32(Bb)+uint32(_consts[251])))
	V3 = m.Env.PyDict_SetItem(m, V1, V2, cc)
	a = m.M
	if !(Ba <= V3) {
		O = 762
		P = cc
		Q = Ba
		goto e
	}
	Bc = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < Bc {
		goto eg
	}
	Bd = Bc + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = Bd
	if Bd != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
eg:
	bJ = m.Env.PyDict_New(m)
	a = m.M
	if bJ == 0 {
		c = b
		d = 1
		e = 778
		goto a
	}
	Be = 0
	Bf = m.G1
	V4 = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[248])))
	V5 = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[246])))
	V6 = m.Env.PyDict_SetItem(m, bJ, V4, V5)
	a = m.M
	if V6 < Be {
		lr = Be
		goto aO
	}
	Bg = 0
	Bh = m.G1
	V7 = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[137])))
	V8 = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[89])))
	V9 = m.Env.PyDict_SetItem(m, bJ, V7, V8)
	a = m.M
	if V9 < Bg {
		lr = Bg
		goto aO
	}
	jd = 0
	gs = m.G1
	Wa = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[253])))
	Wb = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[75])))
	Wc = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[1])))
	Wd = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[254])))
	cd = Fn1780(m, gs+664832, jd, Wa, jd, Wb, Wc, Wd)
	a = m.M
	if cd == jd {
		lr = jd
		goto aO
	}
	We = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd)+76)) = bJ
	gt = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gt {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gt + 1
	if gt == 1073741823 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gt
	if gt != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aP:
	Bi = 0
	Bj = m.G1
	Wf = *(*int32)(unsafe.Add(a, uint32(Bj)+uint32(_consts[1])))
	Wg = *(*int32)(unsafe.Add(a, uint32(Bj)+uint32(_consts[253])))
	Wh = m.Env.PyDict_SetItem(m, Wf, Wg, cd)
	a = m.M
	if Bi <= Wh {
		goto hE
	}
	aG = cd
	aH = 778
	aI = Bi
	goto j
aO:
	jn = 0
	a3 = b
	a4 = g
	a5 = 778
	a6 = jn
	a7 = jn
	a8 = jn
	a9 = jn
	ba = bJ
	bb = lr
	goto p
hE:
	Bk = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < Bk {
		goto eh
	}
	Bl = Bk + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = Bl
	if Bl != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
eh:
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		c = b
		d = 1
		e = 786
		goto a
	}
	Bm = 0
	gu = 786
	Wi = m.G1
	Wj = *(*int32)(unsafe.Add(a, uint32(Wi)+uint32(_consts[255])))
	Wk = m.G12
	Wl = m.Env.PyDict_SetItem(m, af, Wj, Wk)
	a = m.M
	if Wl < Bm {
		bN = af
		bO = gu
		bP = Bm
		goto n
	}
	lk = 0
	Wm = m.G1
	Wn = *(*int32)(unsafe.Add(a, uint32(Wm)+uint32(_consts[256])))
	Wo = m.G12
	Wp = m.Env.PyDict_SetItem(m, af, Wn, Wo)
	a = m.M
	if Wp < lk {
		bN = af
		bO = gu
		bP = lk
		goto n
	}
	aB = m.Env.PyDict_New(m)
	a = m.M
	if aB == 0 {
		bN = af
		bO = gu
		bP = lk
		goto n
	}
	Bn = 0
	Bo = m.G1
	Wq = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[133])))
	Wr = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[39])))
	Ws = m.Env.PyDict_SetItem(m, aB, Wq, Wr)
	a = m.M
	if !(Bn <= Ws) {
		je = 0
		hg = af
		hh = gu
		hi = je
		hj = je
		hk = je
		hl = je
		hm = aB
		hn = Bn
		goto N
	}
	Bp = 0
	Bq = m.G1
	Wt = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[255])))
	Wu = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[89])))
	Wv = m.Env.PyDict_SetItem(m, aB, Wt, Wu)
	a = m.M
	if Wv < Bp {
		jl = Bp
		goto ab
	}
	Br = 0
	Bs = m.G1
	Ww = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[256])))
	Wx = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[89])))
	Wy = m.Env.PyDict_SetItem(m, aB, Ww, Wx)
	a = m.M
	if Wy < Br {
		jl = Br
		goto ab
	}
	Bt = 0
	Bu = m.G1
	Wz = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[137])))
	WA = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[39])))
	WB = m.Env.PyDict_SetItem(m, aB, Wz, WA)
	a = m.M
	if WB < Bt {
		jl = Bt
		goto ab
	}
	jf = 0
	gv = m.G1
	WC = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[257])))
	WD = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[75])))
	WE = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[1])))
	WF = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[258])))
	bK = Fn1780(m, gv+664848, jf, WC, jf, WD, WE, WF)
	a = m.M
	if bK == jf {
		jl = jf
		goto ab
	}
	WG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+68)) = af
	Bv = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < Bv {
		goto hF
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = Bv + 1
hF:
	*(*int32)(unsafe.Add(a, uint32(bK)+76)) = aB
	Bw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < Bw {
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = Bw + 1
hG:
	Bx = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < Bx {
		goto ei
	}
	By = Bx + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = By
	if By != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ei:
	Bz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < Bz {
		goto ej
	}
	BA = Bz + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = BA
	if BA != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ej:
	ll = 0
	BB = m.G1
	WH = *(*int32)(unsafe.Add(a, uint32(BB)+uint32(_consts[1])))
	WI = *(*int32)(unsafe.Add(a, uint32(BB)+uint32(_consts[257])))
	WJ = m.Env.PyDict_SetItem(m, WH, WI, bK)
	a = m.M
	if ll <= WJ {
		goto hH
	}
	hO = b
	hP = g
	hQ = 786
	hR = bK
	hS = 0
	hT = ll
	goto a4
ab:
	jm = 0
	lJ = af
	lK = gu
	lL = jm
	lM = jm
	lN = jm
	lO = jm
	lP = jl
	lQ = aB
	goto al
hH:
	BC = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < BC {
		goto ek
	}
	BD = BC + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = BD
	if BD != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ek:
	WK = m.G1
	WL = *(*int32)(unsafe.Add(a, uint32(WK)+uint32(_consts[28])))
	U = Fn1773(m, WL)
	a = m.M
	if U == 0 {
		c = b
		d = 1
		e = 827
		goto a
	}
	WM = m.G1
	WN = *(*int32)(unsafe.Add(a, uint32(WM)+uint32(_consts[30])))
	aa = Fn1773(m, WN)
	a = m.M
	if aa == 0 {
		hO = b
		hP = g
		hQ = 828
		hR = U
		hS = 0
		hT = ll
		goto a4
	}
	WO = m.G1
	WP = *(*int32)(unsafe.Add(a, uint32(WO)+uint32(_consts[17])))
	ce = Fn1773(m, WP)
	a = m.M
	if ce == 0 {
		BE = 0
		jA = 829
		jB = U
		jC = BE
		jD = aa
		jE = BE
		goto W
	}
	WQ = m.G1
	BF = *(*int32)(unsafe.Add(a, uint32(WQ)+uint32(_consts[259])))
	WR = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	BG = *(*int32)(unsafe.Add(a, uint32(WR)+72))
	if BG == 0 {
		goto hI
	}
	WS = m.T0[BG].(func(*base.Module, int32, int32) int32)(m, ce, BF)
	a = m.M
	ac = WS
hJ:
	if ac != 0 {
		goto hK
	}
	lm = 0
	eU = ce
	eV = 829
	eW = U
	eX = lm
	eY = lm
	eZ = lm
	e0 = aa
	goto C
hI:
	WT = m.Env.PyObject_GetAttr(m, ce, BF)
	a = m.M
	ac = WT
	goto hJ
hK:
	BH = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < BH {
		goto el
	}
	BI = BH + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = BI
	if BI != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
el:
	WU = m.G1
	WV = *(*int32)(unsafe.Add(a, uint32(WU)+uint32(_consts[17])))
	cf = Fn1773(m, WV)
	a = m.M
	if cf == 0 {
		gw = 0
		ho = b
		hp = g
		hq = 830
		hr = U
		hs = gw
		ht = gw
		hu = gw
		hv = ac
		hw = aa
		hx = gw
		hy = gw
		goto a3
	}
	WW = m.G1
	BJ = *(*int32)(unsafe.Add(a, uint32(WW)+uint32(_consts[260])))
	WX = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	BK = *(*int32)(unsafe.Add(a, uint32(WX)+72))
	if BK == 0 {
		goto hL
	}
	WY = m.T0[BK].(func(*base.Module, int32, int32) int32)(m, cf, BJ)
	a = m.M
	aC = WY
hM:
	if aC != 0 {
		goto hN
	}
	BL = 0
	gH = cf
	gI = 830
	gJ = U
	gK = BL
	gL = BL
	gM = ac
	gN = aa
	goto J
hL:
	WZ = m.Env.PyObject_GetAttr(m, cf, BJ)
	a = m.M
	aC = WZ
	goto hM
hN:
	BM = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < BM {
		goto em
	}
	BN = BM + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = BN
	if BN != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
em:
	W0 = m.G1
	W1 = *(*int32)(unsafe.Add(a, uint32(W0)+uint32(_consts[17])))
	cg = Fn1773(m, W1)
	a = m.M
	if cg == 0 {
		jg = 0
		ho = b
		hp = g
		hq = 831
		hr = U
		hs = jg
		ht = jg
		hu = jg
		hv = ac
		hw = aa
		hx = jg
		hy = aC
		goto a3
	}
	W2 = m.G1
	BO = *(*int32)(unsafe.Add(a, uint32(W2)+uint32(_consts[261])))
	W3 = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	BP = *(*int32)(unsafe.Add(a, uint32(W3)+72))
	if BP == 0 {
		goto hO
	}
	W4 = m.T0[BP].(func(*base.Module, int32, int32) int32)(m, cg, BO)
	a = m.M
	aX = W4
hP:
	if aX != 0 {
		goto hQ
	}
	jh = 0
	l = cg
	n = b
	o = g
	p = 831
	q = U
	r = jh
	s = jh
	t = jh
	u = jh
	v = ac
	w = aa
	x = aC
	goto b
hO:
	W5 = m.Env.PyObject_GetAttr(m, cg, BO)
	a = m.M
	aX = W5
	goto hP
hQ:
	BQ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < BQ {
		goto en
	}
	BR = BQ + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = BR
	if BR != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
en:
	W6 = m.G1
	W7 = *(*int32)(unsafe.Add(a, uint32(W6)+uint32(_consts[17])))
	ch = Fn1773(m, W7)
	a = m.M
	if ch == 0 {
		ji = 0
		dn = b
		do = g
		dp = 832
		dq = U
		dr = aX
		ds = ji
		dt = ji
		du = ji
		dv = ac
		dw = aa
		dx = ji
		dy = aC
		goto P
	}
	W8 = m.G1
	BS = *(*int32)(unsafe.Add(a, uint32(W8)+uint32(_consts[262])))
	W9 = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	BT = *(*int32)(unsafe.Add(a, uint32(W9)+72))
	if BT == 0 {
		goto hR
	}
	Xa = m.T0[BT].(func(*base.Module, int32, int32) int32)(m, ch, BS)
	a = m.M
	bq = Xa
hS:
	if bq != 0 {
		goto hT
	}
	BU = 0
	CU = ch
	CV = 832
	CW = BU
	CX = BU
hU:
	l = CU
	n = b
	o = g
	p = CV
	q = U
	r = aX
	s = 0
	t = CW
	u = CX
	v = ac
	w = aa
	x = aC
	goto b
hR:
	Xb = m.Env.PyObject_GetAttr(m, ch, BS)
	a = m.M
	bq = Xb
	goto hS
hT:
	BV = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < BV {
		goto eo
	}
	BW = BV + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = BW
	if BW != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
eo:
	Xc = m.G1
	Xd = *(*int32)(unsafe.Add(a, uint32(Xc)+uint32(_consts[17])))
	ci = Fn1773(m, Xd)
	a = m.M
	if ci != 0 {
		goto hV
	}
	B1 = 833
	B2 = 0
hW:
	B3 = 0
	dn = b
	do = g
	dp = B1
	dq = U
	dr = aX
	ds = B2
	dt = B3
	du = bq
	dv = ac
	dw = aa
	dx = B3
	dy = aC
	goto P
hX:
	Xk = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(Xk)+uint32(_consts[263])))
	Xl = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	B5 = *(*int32)(unsafe.Add(a, uint32(Xl)+72))
	if B5 == 0 {
		goto hY
	}
	Xm = m.T0[B5].(func(*base.Module, int32, int32) int32)(m, cj, B4)
	a = m.M
	c3 = Xm
hZ:
	if c3 != 0 {
		goto h0
	}
	l = cj
	n = b
	o = g
	p = 834
	q = U
	r = aX
	s = bL
	t = 0
	u = bq
	v = ac
	w = aa
	x = aC
	goto b
hV:
	Xe = m.G1
	BX = *(*int32)(unsafe.Add(a, uint32(Xe)+uint32(_consts[264])))
	Xf = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	BY = *(*int32)(unsafe.Add(a, uint32(Xf)+72))
	if BY == 0 {
		goto h1
	}
	Xg = m.T0[BY].(func(*base.Module, int32, int32) int32)(m, ci, BX)
	a = m.M
	bL = Xg
h2:
	if bL != 0 {
		goto h3
	}
	CU = ci
	CV = 833
	CW = 0
	CX = bq
	goto hU
h1:
	Xh = m.Env.PyObject_GetAttr(m, ci, BX)
	a = m.M
	bL = Xh
	goto h2
h3:
	BZ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < BZ {
		goto ep
	}
	B0 = BZ + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = B0
	if B0 != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
ep:
	Xi = m.G1
	Xj = *(*int32)(unsafe.Add(a, uint32(Xi)+uint32(_consts[17])))
	cj = Fn1773(m, Xj)
	a = m.M
	if cj != 0 {
		goto hX
	}
	B1 = 834
	B2 = bL
	goto hW
hY:
	Xn = m.Env.PyObject_GetAttr(m, cj, B4)
	a = m.M
	c3 = Xn
	goto hZ
h0:
	B6 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < B6 {
		goto eq
	}
	B7 = B6 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = B7
	if B7 != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	eK = m.Env.PyTuple_FromArray(m, b+48, int32(8))
	a = m.M
	if eK == 0 {
		dn = b
		do = g
		dp = 827
		dq = U
		dr = aX
		ds = bL
		dt = 0
		du = bq
		dv = ac
		dw = aa
		dx = c3
		dy = aC
		goto P
	}
	B8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < B8 {
		goto er
	}
	B9 = B8 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = B9
	if B9 != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
er:
	Ca = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < Ca {
		goto es
	}
	Cb = Ca + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = Cb
	if Cb != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
es:
	Cc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < Cc {
		goto et
	}
	Cd = Cc + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = Cd
	if Cd != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
et:
	Ce = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < Ce {
		goto eu
	}
	Cf = Ce + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = Cf
	if Cf != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
eu:
	Cg = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < Cg {
		goto ev
	}
	Ch = Cg + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = Ch
	if Ch != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ev:
	Ci = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < Ci {
		goto ew
	}
	Cj = Ci + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = Cj
	if Cj != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ew:
	Ck = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < Ck {
		goto ex
	}
	Cl = Ck + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = Cl
	if Cl != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ex:
	Cm = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < Cm {
		goto ey
	}
	Cn = Cm + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = Cn
	if Cn != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
ey:
	Co = 0
	Cp = m.G1
	Xo = *(*int32)(unsafe.Add(a, uint32(Cp)+uint32(_consts[1])))
	Xp = *(*int32)(unsafe.Add(a, uint32(Cp)+uint32(_consts[265])))
	Xq = m.Env.PyDict_SetItem(m, Xo, Xp, eK)
	a = m.M
	if !(Co <= Xq) {
		aG = eK
		aH = 826
		aI = Co
		goto j
	}
	Cq = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < Cq {
		goto ez
	}
	Cr = Cq + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = Cr
	if Cr != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
ez:
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		c = b
		d = 1
		e = 838
		goto a
	}
	Cs = 0
	gx = 838
	Ct = m.G1
	Xr = *(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[266])))
	Xs = *(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[39])))
	Xt = m.Env.PyDict_SetItem(m, ad, Xr, Xs)
	a = m.M
	if Xt < Cs {
		c4 = ad
		c5 = gx
		c6 = Cs
		goto x
	}
	Cu = 0
	Cv = m.G1
	Xu = *(*int32)(unsafe.Add(a, uint32(Cv)+uint32(_consts[267])))
	Xv = *(*int32)(unsafe.Add(a, uint32(Cv)+uint32(_consts[268])))
	Xw = m.Env.PyDict_SetItem(m, ad, Xu, Xv)
	a = m.M
	if Xw < Cu {
		c4 = ad
		c5 = gx
		c6 = Cu
		goto x
	}
	Cw = 0
	Cx = m.G1
	Xx = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[269])))
	Xy = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[270])))
	Xz = m.Env.PyDict_SetItem(m, ad, Xx, Xy)
	a = m.M
	if Xz < Cw {
		c4 = ad
		c5 = gx
		c6 = Cw
		goto x
	}
	Cy = 0
	Cz = m.G1
	XA = *(*int32)(unsafe.Add(a, uint32(Cz)+uint32(_consts[137])))
	XB = *(*int32)(unsafe.Add(a, uint32(Cz)+uint32(_consts[271])))
	XC = m.Env.PyDict_SetItem(m, ad, XA, XB)
	a = m.M
	if XC < Cy {
		c4 = ad
		c5 = gx
		c6 = Cy
		goto x
	}
	jj = 0
	gy = m.G1
	XD = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[272])))
	XE = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[75])))
	XF = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[1])))
	XG = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[273])))
	bM = Fn1780(m, gy+664864, jj, XD, jj, XE, XF, XG)
	a = m.M
	if bM == jj {
		am = ad
		an = gx
		ao = jj
		goto h
	}
	XH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bM)
	a = m.M
	XI = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(XI)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(bM)+64)) = ln
	CA = *(*int32)(unsafe.Add(a, uint32(ln)))
	if 1073741823 < CA {
		goto h4
	}
	*(*int32)(unsafe.Add(a, uint32(ln))) = CA + 1
h4:
	*(*int32)(unsafe.Add(a, uint32(bM)+76)) = ad
	gz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gz {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = gz + 1
	if gz == 1073741823 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = gz
	if gz != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aQ:
	CB = m.G1
	XJ = *(*int32)(unsafe.Add(a, uint32(CB)+uint32(_consts[1])))
	XK = *(*int32)(unsafe.Add(a, uint32(CB)+uint32(_consts[272])))
	XL = m.Env.PyDict_SetItem(m, XJ, XK, bM)
	a = m.M
	if !(0 <= XL) {
		bQ = b
		bR = g
		bS = 838
		bT = bM
		goto y
	}
	CC = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < CC {
		goto eA
	}
	CD = CC + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = CD
	if CD != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
eA:
	aY = m.Env.PyDict_New(m)
	a = m.M
	if aY == 0 {
		c = b
		d = 1
		e = 872
		goto a
	}
	lo = 872
	CE = m.G1
	XM = *(*int32)(unsafe.Add(a, uint32(CE)+uint32(_consts[275])))
	XN = *(*int32)(unsafe.Add(a, uint32(CE)+uint32(_consts[32])))
	XO = m.Env.PyDict_SetItem(m, aY, XM, XN)
	a = m.M
	if XO < 0 {
		bQ = b
		bR = g
		bS = lo
		bT = aY
		goto y
	}
	CF = m.G1
	XP = *(*int32)(unsafe.Add(a, uint32(CF)+uint32(_consts[137])))
	XQ = *(*int32)(unsafe.Add(a, uint32(CF)+uint32(_consts[243])))
	XR = m.Env.PyDict_SetItem(m, aY, XP, XQ)
	a = m.M
	if XR < 0 {
		bQ = b
		bR = g
		bS = lo
		bT = aY
		goto y
	}
	gA = m.G1
	lp = 0
	XS = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[276])))
	XT = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[75])))
	XU = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[1])))
	XV = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[277])))
	ck = Fn1780(m, gA+664880, lp, XS, lp, XT, XU, XV)
	a = m.M
	if ck == lp {
		bQ = b
		bR = g
		bS = lo
		bT = aY
		goto y
	}
	XW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ck)+76)) = aY
	gB = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gB {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = gB + 1
	if gB == 1073741823 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = gB
	if gB != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aR:
	CG = 0
	CH = m.G1
	XX = *(*int32)(unsafe.Add(a, uint32(CH)+uint32(_consts[1])))
	XY = *(*int32)(unsafe.Add(a, uint32(CH)+uint32(_consts[276])))
	XZ = m.Env.PyDict_SetItem(m, XX, XY, ck)
	a = m.M
	if !(CG <= XZ) {
		aG = ck
		aH = 872
		aI = CG
		goto j
	}
	CI = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < CI {
		goto eB
	}
	CJ = CI + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = CJ
	if CJ != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
eB:
	aZ = m.Env.PyDict_New(m)
	a = m.M
	if aZ == 0 {
		c = b
		d = 1
		e = 894
		goto a
	}
	CK = 0
	lq = 894
	CL = m.G1
	X0 = *(*int32)(unsafe.Add(a, uint32(CL)+uint32(_consts[278])))
	X1 = *(*int32)(unsafe.Add(a, uint32(CL)+uint32(_consts[39])))
	X2 = m.Env.PyDict_SetItem(m, aZ, X0, X1)
	a = m.M
	if X2 < CK {
		c4 = aZ
		c5 = lq
		c6 = CK
		goto x
	}
	CM = 0
	CN = m.G1
	X3 = *(*int32)(unsafe.Add(a, uint32(CN)+uint32(_consts[137])))
	X4 = *(*int32)(unsafe.Add(a, uint32(CN)+uint32(_consts[39])))
	X5 = m.Env.PyDict_SetItem(m, aZ, X3, X4)
	a = m.M
	if X5 < CM {
		c4 = aZ
		c5 = lq
		c6 = CM
		goto x
	}
	jk = 0
	gC = m.G1
	X6 = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[279])))
	X7 = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[75])))
	X8 = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[1])))
	X9 = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[280])))
	cl = Fn1780(m, gC+664896, jk, X6, jk, X7, X8, X9)
	a = m.M
	if cl == jk {
		am = aZ
		an = lq
		ao = jk
		goto h
	}
	Ya = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+76)) = aZ
	gD = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gD {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gD + 1
	if gD == 1073741823 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gD
	if gD != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aS:
	CO = m.G1
	Yb = *(*int32)(unsafe.Add(a, uint32(CO)+uint32(_consts[1])))
	Yc = *(*int32)(unsafe.Add(a, uint32(CO)+uint32(_consts[279])))
	Yd = m.Env.PyDict_SetItem(m, Yb, Yc, cl)
	a = m.M
	if !(0 <= Yd) {
		bQ = b
		bR = g
		bS = 894
		bT = cl
		goto y
	}
	CP = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < CP {
		goto eC
	}
	CQ = CP + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = CQ
	if CQ != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
eC:
	eL = m.Env.PyDict_New(m)
	a = m.M
	if eL == 0 {
		goto g
	}
	CR = m.G1
	Ye = *(*int32)(unsafe.Add(a, uint32(CR)+uint32(_consts[1])))
	Yf = *(*int32)(unsafe.Add(a, uint32(CR)+uint32(_consts[281])))
	Yg = m.Env.PyDict_SetItem(m, Ye, Yf, eL)
	a = m.M
	if !(0 <= Yg) {
		bQ = b
		bR = g
		bS = 1
		bT = eL
		goto y
	}
	CS = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < CS {
		bU = b
		goto o
	}
	CT = CS + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = CT
	if CT != 0 {
		bU = b
		goto o
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
	bU = b
	goto o
eH:
	Yo = m.Env.PyErr_Occurred(m)
	a = m.M
	if Yo != 0 {
		bU = c
		goto o
	}
	Yp = m.G1
	Yq = m.G3
	Yr = *(*int32)(unsafe.Add(a, uint32(Yq)))
	m.Env.PyErr_SetString(m, Yr, Yp+12132)
	a = m.M
	bU = c
	goto o
eJ:
	EJ = 0
	goto eK
}
func Fn3112(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var hs, CM, b, mQ, ei, mR, CN, mS, mT, cm, CO, CP, mU, mV, mW, mX int32
	var mY, mZ, c, m0, m1, cn, CQ, CR, f, ht, hu, hv, o, ej, CS, CT int32
	var CU, CV, co, s, R, ek, m2, CW, CX, m3, cQ, cR, CY, aX, el, m4 int32
	var m5, m6, m7, hw, m8, m9, na, CZ, hx, hy, hz, nb, nc, k, g, nd int32
	var ne, nf, cS, C0, C1, Y, ng, nh, y, ni, nj, nk, C2, hA, C3, em int32
	var nl, nm, C4, C5, C6, nn, no, np, hB, nq, hC, nr, C7, C8, ns, nt int32
	var C9, hD, Da, Db, hE, cT, nu, nv, hF, hG, hH, nw, nx, bv, en, eo int32
	var Dc, Dd, ny, K, nz, nA, hI, nB, nC, nD, hJ, nE, nF, nG, nH, De int32
	var Df, nI, nJ, hK, nK, Dg, nL, hL, nM, nN, cU, Dh, Di, Dj, Dk, hM int32
	var nO, nP, nQ, Dl, Dm, Dn, hN, nR, hO, nS, nT, nU, Z, nV, nW, Do int32
	var hP, hQ, nX, nY, Dp, Dq, z, nZ, n0, n1, i, n2, l, n3, Dr, Ds int32
	var n4, Dt, Du, Dv, hR, n5, j, n6, n7, E, n8, Dw, Dx, Dy, n9, Dz int32
	var DA, DB, oa, DC, DD, DE, ob, DF, DG, DH, oc, DI, DJ, DK, od, DL int32
	var DM, DN, oe, p, F, of, DO, og, DP, DQ, DR, DS, DT, DU, S, oh int32
	var G, aR, D, A, d, oi, oj, ok, ol, B, t, u, h, q, hS, hT int32
	var H, I, ai, DV, DW, DX, DY, DZ, ep, L, D0, D1, hU, om, eq, D2 int32
	var on, hV, oo, op, bI, hW, D3, oq, D4, D5, D6, D7, D8, D9, Ea, Eb int32
	var Ec, Ed, Ee, Ef, cV, cp, hX, Eg, Eh, cW, cq, or, os, Ei, hY, Ej int32
	var Ek, El, Em, ot, ou, ov, hZ, h0, h1, ow, ox, En, Eo, h2, oy, Ep int32
	var aj, h3, oz, oA, h4, oB, Eq, W, oC, er, Er, Es, oD, oE, Et, Eu int32
	var oF, oG, Ev, Ew, oH, oI, oJ, oK, oL, Ex, oM, Ey, Ez, oN, es, EA int32
	var EB, oO, et, oP, EC, ED, oQ, EE, EF, EG, cr, h5, EH, EI, h6, h7 int32
	var oR, oS, h8, h9, ia, oT, oU, eu, ev, EJ, EK, EL, oV, cs, EM, oW int32
	var oX, ib, oY, oZ, ic, o0, EN, EO, EP, id, o1, o2, o3, o4, o5, o6 int32
	var o7, o8, EQ, ER, o9, pa, ew, aS, ES, pb, pc, J, ie, ex, r, aY int32
	var bw, N, e, ET, EU, pd, cX, EV, ig, pe, ih, pf, ii, pg, ey, ij int32
	var ph, EW, EX, EY, bJ, pi, pj, EZ, bK, ct, pk, E0, pl, pm, pn, ik int32
	var po, pp, ez, E1, E2, bx, E3, pq, E4, pr, E5, E6, il, eA, ps, pt int32
	var im, E7, E8, in, cY, pu, pv, io, ip, iq, pw, px, cZ, eB, eC, E9 int32
	var Fa, ir, py, pz, is, pA, pB, pC, c0, pD, pE, pF, pG, pH, pI, pJ int32
	var it, pK, pL, Fb, iu, pM, Fc, Fd, by, iv, Fe, Ff, c1, pN, Fg, Fh int32
	var iw, ix, pO, pP, iy, iz, iA, pQ, pR, eD, eE, iB, Fi, Fj, Fk, Fl int32
	var iC, pS, pT, iD, eF, pU, Fm, bL, T, Fn, Fo, Fp, pV, iE, pW, pX int32
	var iF, Fq, pY, Fr, pZ, Fs, eG, Ft, Fu, Fv, Fw, bM, Fx, bz, iG, Fy int32
	var p0, Fz, FA, FB, FC, FD, FE, FF, FG, FH, FI, FJ, FK, cu, FL, FM int32
	var FN, c2, FO, p1, FP, p2, FQ, FR, iH, iI, p3, p4, eH, c3, FS, FT int32
	var ak, c4, bA, eI, bN, p5, bO, p6, cv, p7, p8, p9, qa, qb, FU, FV int32
	var qc, qd, FW, FX, iJ, iK, qe, qf, qg, qh, iL, qi, c5, qj, FY, qk int32
	var ql, qm, qn, FZ, iM, F0, F1, iN, c6, qo, qp, iO, iP, iQ, qq, qr int32
	var c7, eJ, eK, F2, F3, F4, iR, qs, qt, iS, qu, qv, qw, eL, iT, qx int32
	var iU, qy, F5, qz, F6, qA, F7, F8, iV, qB, F9, qC, Ga, qD, Gb, Gc int32
	var iW, Gd, Ge, Gf, Gg, Gh, Gi, iX, qE, qF, iY, qG, qH, iZ, qI, qJ int32
	var Gj, qK, Gk, qL, Gl, i0, qM, qN, i1, qO, qP, i2, qQ, qR, Gm, qS int32
	var i3, Gn, qT, Go, Gp, eM, bP, Gq, Gr, qU, i4, qV, qW, qX, Gs, qY int32
	var i5, Gt, qZ, Gu, Gv, cw, Gw, q0, Gx, q1, Gy, Gz, i6, i7, q2, q3 int32
	var GA, GB, eN, q4, GC, GD, GE, q5, i8, q6, q7, q8, GF, GG, q9, i9 int32
	var ja, ra, rb, rc, GH, GI, jb, rd, GJ, GK, eO, GL, jc, re, GM, rf int32
	var GN, rg, GO, GP, eP, rh, GQ, ri, jd, rj, rk, je, rl, rm, rn, cx int32
	var eQ, ro, rp, GR, GS, GT, rq, jf, GU, GV, GW, GX, c8, GY, GZ, G2 int32
	var G3, jg, jh, rr, ji, rs, rt, G7, eR, ru, rv, G8, G9, Ha, rw, jj int32
	var Hb, Hc, Hd, He, c9, Hf, Hg, Hh, Hi, jk, jl, rx, jm, ry, rz, rA int32
	var Hj, cy, jn, Hk, Hl, da, Hm, rB, Hn, rC, Ho, Hp, aZ, jo, rD, rE int32
	var Hq, Hr, jp, db, rF, rG, jq, jr, rH, rI, bQ, eS, eT, Hs, rJ, Ht int32
	var Hu, rK, rL, eU, rM, rN, rO, rP, Hv, Hw, rQ, rR, rS, rT, rU, rV int32
	var rW, rX, rY, rZ, eV, eW, eX, eY, cz, js, r0, r1, jt, r2, r3, r4 int32
	var r5, r6, r7, r8, r9, sa, sb, sc, eZ, e0, e1, e2, e3, e4, e5, sd int32
	var Hx, Hy, Hz, ju, dc, jv, se, sf, e6, HA, HB, HC, HD, HE, sg, sh int32
	var si, HF, sj, jw, jx, sk, sl, sm, HG, v, w, x, sn, so, sp, sq int32
	var sr, ss, st, su, sv, sw, sx, sy, sz, sA, sB, jy, sC, cA, jz, sD int32
	var HH, sE, sF, sG, sH, HI, HJ, sI, HK, sJ, HL, HM, sK, dd, sL, HN int32
	var HO, HP, sM, HQ, HR, jA, sN, de, X, sO, sP, HS, HT, HU, sQ, sR int32
	var HV, HW, HX, jB, sS, HY, HZ, H0, df, H1, H2, H3, H4, jC, dg, dh int32
	var e7, H5, H6, bB, H7, sT, H8, sU, H9, Ia, jD, di, sV, sW, e8, Ib int32
	var Ic, bC, sX, jE, Id, sY, Ie, sZ, If, Ig, aT, jF, s0, s1, aU, s2 int32
	var s3, s4, s5, s6, jG, s7, Ih, s8, Ii, Ij, jH, jI, s9, ta, tb, tc int32
	var td, cB, e9, te, tf, Ik, jJ, Il, Im, In, Io, Ip, Iq, dj, tg, th int32
	var jK, ti, tj, tk, tl, jL, tm, tn, to, tp, jM, Ir, Is, jN, dk, tq int32
	var tr, jO, jP, jQ, ts, tt, dl, fa, fb, It, Iu, tu, tv, jR, tw, tx int32
	var ty, tz, Iv, tA, fc, jS, tB, jT, Iw, tC, Ix, Iy, jU, tD, a0, Iz int32
	var tE, jV, tF, tG, tH, n, tI, IA, IB, tJ, IC, ID, IE, aV, bR, IF int32
	var dm, IG, tK, jW, IH, II, IJ, IK, a1, IL, IM, IN, IO, IP, jX, tL int32
	var tM, tN, tO, a2, IQ, dn, IR, tP, jY, IS, IT, IU, IV, a3, IW, IX int32
	var IY, IZ, I0, jZ, tQ, tR, tS, tT, bS, I1, do, I2, I3, j0, I4, I5 int32
	var I6, a4, I7, I8, I9, Ja, Jb, j1, tU, tV, tW, Jc, dp, j2, tX, tY int32
	var tZ, Jd, Je, t0, Jf, Jg, Jh, bT, j3, Ji, Jj, t1, t2, t3, Jk, Jl int32
	var t4, t5, Jm, Jn, t6, Jo, Jp, Jq, cC, t7, Jr, Js, t8, Jt, Ju, Jv int32
	var j4, j5, t9, ua, j6, Jw, Jx, Jy, ub, fd, j7, uc, ud, ue, Jz, uf int32
	var JA, JB, ug, uh, ui, uj, uk, ul, um, un, uo, up, uq, ur, j8, JC int32
	var JD, us, JE, JF, ut, uu, uv, uw, ux, uy, uz, uA, uB, uC, uD, uE int32
	var j9, JG, ka, uF, kb, kc, uG, uH, uI, uJ, uK, uL, uM, uN, uO, uP int32
	var uQ, uR, cD, a5, uS, uT, uU, JH, JI, uV, JJ, JK, JL, fe, uW, uX int32
	var uY, uZ, JM, ff, JN, JO, u0, JP, JQ, JR, JS, bD, kd, JT, u1, JU int32
	var u2, JV, JW, ke, JX, fg, u3, u4, kf, JY, JZ, kg, dq, u5, u6, kh int32
	var ki, kj, u7, u8, dr, fh, fi, J0, J1, kk, u9, va, vb, fj, J2, kl int32
	var vc, vd, ve, bU, km, J3, vf, J4, J5, J6, J7, J8, J9, Ka, Kb, Kc int32
	var Kd, Ke, Kf, ds, vg, a6, bV, kn, Kg, vh, Kh, Ki, Kj, Kk, Kl, Km int32
	var Kn, Ko, Kp, Kq, Kr, Ks, dt, cE, bE, ko, Kt, Ku, Kv, vi, Kw, Kx int32
	var vj, vk, vl, vm, vn, vo, kp, du, vp, vq, vr, vs, Ky, Kz, kq, KA int32
	var KB, KC, KD, kr, vt, vu, vv, vw, ks, kt, vx, vy, vz, vA, vB, vC int32
	var vD, vE, vF, ku, kv, kw, vG, vH, vI, vJ, vK, vL, vM, vN, vO, vP int32
	var vQ, vR, vS, dv, kx, vT, KE, vU, fk, fl, cF, ky, fm, vV, KF, KG int32
	var fn, dw, kz, KH, vW, KI, KJ, vX, kA, vY, KK, vZ, v0, KL, dx, KM int32
	var KN, KO, dy, v1, v2, KP, v3, KQ, KR, v4, KS, KT, KU, fo, v5, v6 int32
	var KV, KW, KX, kB, v7, v8, dz, kC, KY, KZ, bF, v9, wa, fp, K0, wb int32
	var K1, wc, K2, K3, aa, dA, wd, we, K4, K5, wf, K6, cG, dB, kD, kE int32
	var K7, K8, kF, dC, wg, wh, kG, kH, kI, wi, wj, fq, fr, dD, K9, dE int32
	var wk, wl, wm, wn, kJ, wo, wp, wq, fs, La, Lb, kK, dF, wr, ws, kL int32
	var kM, wt, wu, bW, ft, fu, Lc, wv, Ld, Le, ww, wx, wy, wz, kN, a7 int32
	var wA, wB, wC, dG, fv, wD, Lf, Lg, Lh, wE, wF, aW, dH, wG, wH, Li int32
	var dI, Lj, Lk, fw, wI, Ll, bX, fx, wJ, wK, Lm, Ln, Lo, Lp, Lq, Lr int32
	var Ls, Lt, wL, kO, Lu, wM, Lv, Lw, dJ, kP, Lx, Ly, kQ, dK, wN, wO int32
	var kR, kS, kT, wP, wQ, dL, fy, fz, Lz, cH, kU, wR, wS, kV, wT, LA int32
	var LB, wU, wV, wW, LC, LD, LE, LF, kW, wX, wY, wZ, dM, fA, LG, LH int32
	var bG, LI, LJ, kX, dN, w0, w1, kY, kZ, w2, w3, bY, fB, fC, LK, w4 int32
	var cI, LL, w5, w6, w7, LM, LN, w8, w9, xa, dO, xb, xc, xd, LO, LP int32
	var LQ, LR, fD, k0, xe, xf, xg, k1, LS, LT, LU, k2, k3, k4, dP, dQ int32
	var xh, xi, xj, xk, xl, xm, xn, xo, xp, xq, xr, xs, xt, xu, xv, xw int32
	var xx, xy, xz, xA, xB, xC, xD, xE, xF, xG, xH, bH, xI, xJ, xK, xL int32
	var xM, xN, xO, xP, xQ, xR, xS, xT, xU, xV, xW, xX, xY, dR, xZ, x0 int32
	var x1, x2, x3, x4, x5, x6, x7, x8, x9, ya, yb, yc, fE, k5, k6, k7 int32
	var yd, ye, yf, yg, yh, yi, yj, yk, yl, ym, yn, fF, fG, fH, fI, fJ int32
	var fK, fL, yo, yp, yq, yr, ys, yt, yu, yv, fM, yw, yx, yy, yz, yA int32
	var cJ, yB, yC, yD, yE, yF, yG, yH, yI, yJ, yK, yL, yM, yN, yO, yP int32
	var yQ, yR, yS, yT, yU, yV, yW, yX, yY, yZ, y0, y1, y2, y3, fN, fO int32
	var fP, fQ, fR, fS, y4, y5, y6, y7, y8, y9, za, zb, zc, fT, O, P int32
	var Q, zd, ze, zf, zg, k8, k9, la, lb, cK, cL, cM, zh, zi, zj, zk int32
	var zl, zm, zn, zo, zp, zq, zr, zs, zt, bZ, b0, b1, lc, zu, zv, zw int32
	var zx, zy, zz, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp int32
	var lq, lr, ls, lt, fU, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE int32
	var lF, lG, lH, lI, lJ, lK, zA, zB, zC, fV, fW, zD, zE, zF, zG, zH int32
	var zI, zJ, zK, zL, zM, lL, zN, zO, zP, zQ, zR, zS, zT, zU, fX, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, cN int32
	var U, zV, zW, zX, zY, zZ, LV, z0, z1, LW, LX, LY, lM, lN, z2, z3 int32
	var z4, z5, z6, z7, V, z8, z9, Aa, Ab, Ac, Ad, Ae, Af, Ag, Ah, Ai int32
	var Aj, Ak, Al, Am, An, Ao, Ap, Aq, Ar, As, At, Au, Av, Aw, Ax, Ay int32
	var Az, AA, AB, AC, AD, AE, AF, AG, AH, AI, AJ, AK, AL, AM, AN, AO int32
	var AP, AQ, AR, AS, AT, AU, AV, AW, AX, AY, AZ, A0, A1, A2, A3, A4 int32
	var A5, A6, A7, A8, A9, Ba, Bb, cO, Bc, Bd, Be, Bf, fY, Bg, Bh, Bi int32
	var Bj, Bk, Bl, Bm, Bn, Bo, Bp, Bq, Br, Bs, Bt, Bu, Bv, Bw, Bx, By int32
	var Bz, BA, BB, BC, BD, BE, BF, BG, BH, BI, lO, lP, lQ, lR, lS, lT int32
	var lU, lV, lW, lX, lY, lZ, l2, l3, l4, l5, l6, l7, l8, l9, ma, mb int32
	var mc, md, me, mf, mg, mh, mi, mj, mk, fZ, f0, f1, f2, f3, f4, f5 int32
	var f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl int32
	var gm, gn, gp, gq, gr, gs, gt, gu, BJ, BK, gv, gw, gx, gy, gz, gA int32
	var gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ int32
	var gR, gS, gT, gU, gV, gW, gX, gY, ml, mm, mn, mo, mp, mq, mr, ms int32
	var mt, mu, mv, mw, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, mH, mI int32
	var mJ, mK, mL, mM, mN, mO, dS, dT, C, ab, a8, ac, ad, a9, ba, bb int32
	var bc, ae, af, ag, ah, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, bs, bt, bu, gZ, BL, BM, g0, BN, BO, BP, BQ, BR int32
	var BS, BT, BU, BV, BW, g1, BX, BY, BZ, B0, B1, B2, B3, dU, dV, dW int32
	var dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec int32
	var ed, ee, ef, eg, eh, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc int32
	var hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, B4, B5, b2 int32
	var hq, hr, b3, cP, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, ck, cl, B6, B7, B8, B9, Ca, Cb, Cc, Cd, Ce, Cf int32
	var Cg, Ch, Ci, Cj, Ck, Cl, Cm, Cn, Co, Cp, Cq, Cr, Cs, Ct, Cu, Cv int32
	var Cw, Cx, Cy, Cz, CA, CB, CC, CD, CE, CF, CG, CH, CI, CJ, CK, CL int32
	var mP int64
	_, _, _, _, _ = CO, Dk, Dn, DR, LY
	hs = 0
	CM = m.G0
	b = CM - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hs
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hs
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hs
	mQ = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[282])))
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[283])))
	if mR < 1 {
		goto aL
	}
	CN = *(*int32)(unsafe.Add(a, uint32(ei)+16))
	if CN != 24 {
		goto aL
	}
	mS = m.G1
	mT = mR + -1
	*(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[283]))) = mT
	cm = *(*int32)(unsafe.Add(a, uint32(mS+814244+mT<<2)+1348))
	mP = 0
	*(*int64)(unsafe.Add(a, uint32(cm)+16)) = mP
	*(*int64)(unsafe.Add(a, uint32(cm)+8)) = mP
	*(*int64)(unsafe.Add(a, uint32(cm))) = mP
	CO = m.Env.PyObject_Init(m, cm, ei)
	a = m.M
	m.Env.PyObject_GC_Track(m, cm)
	a = m.M
	c = cm
du:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	m0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < m0 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = m0 + 1
dv:
	m1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < m1 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = m1 + 1
dw:
	cn = 0
	CQ = m.G1
	CR = *(*int32)(unsafe.Add(a, uint32(CQ)+uint32(_consts[284])))
	f = Fn2993(m, CR, cn, cn, cn, cn)
	a = m.M
	if f != 0 {
		goto dx
	}
	ht = cn
	hu = c
	hv = 194
aM:
	o = 0
	ab = ht
	a8 = l1
	ac = b
	ad = o
	a9 = o
	ba = hu
	bb = hv
	bc = o
	ae = o
	af = o
	ag = o
	ah = o
	bd = o
	be = o
	bf = o
	bg = o
	bh = o
	bi = o
	bj = o
	bk = o
	bl = o
	bm = o
	bn = o
	bo = o
	bp = o
	bq = o
	br = o
	bs = o
	bt = o
	bu = o
d:
	gZ = *(*int32)(unsafe.Add(a, uint32(ac)+104))
	if gZ == 0 {
		goto x
	}
	BL = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < BL {
		goto x
	}
	BM = BL + -1
	*(*int32)(unsafe.Add(a, uint32(gZ))) = BM
	if BM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, gZ)
	a = m.M
x:
	g0 = *(*int32)(unsafe.Add(a, uint32(ac)+100))
	if g0 == 0 {
		goto y
	}
	BN = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < BN {
		goto y
	}
	BO = BN + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = BO
	if BO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
y:
	if ah == 0 {
		goto z
	}
	BP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < BP {
		goto z
	}
	BQ = BP + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = BQ
	if BQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
z:
	if ag == 0 {
		goto A
	}
	BR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < BR {
		goto A
	}
	BS = BR + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = BS
	if BS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
A:
	if af == 0 {
		goto B
	}
	BT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < BT {
		goto B
	}
	BU = BT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = BU
	if BU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
B:
	if ae == 0 {
		goto C
	}
	BV = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < BV {
		goto C
	}
	BW = BV + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = BW
	if BW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
C:
	g1 = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	if g1 == 0 {
		goto D
	}
	BX = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < BX {
		goto D
	}
	BY = BX + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = BY
	if BY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
D:
	if ad == 0 {
		goto E
	}
	BZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < BZ {
		goto E
	}
	B0 = BZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = B0
	if B0 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
E:
	if ab == 0 {
		goto F
	}
	B1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < B1 {
		goto F
	}
	B2 = B1 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = B2
	if B2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
F:
	B3 = m.G1
	Fn3004(m, B3+58952, bb, B3+2604)
	a = m.M
	dU = a8
	dV = ac
	dW = 0
	dX = a9
	dY = ba
	dZ = bc
	d0 = bd
	d1 = be
	d2 = bf
	d3 = bg
	d4 = bh
	d5 = bi
	d6 = bj
	d7 = bk
	d8 = bl
	d9 = bm
	ea = bn
	eb = bo
	ec = bp
	ed = bq
	ee = br
	ef = bs
	eg = bt
	eh = bu
G:
	if dZ == 0 {
		b2 = dU
		hq = dV
		hr = dW
		b3 = dX
		cP = dY
		b4 = d0
		b5 = d1
		b6 = d2
		b7 = d3
		b8 = d4
		b9 = d5
		ca = d6
		cb = d7
		cc = d8
		cd = d9
		ce = ea
		cf = eb
		cg = ec
		ch = ed
		ci = ee
		cj = ef
		ck = eg
		cl = eh
		goto H
	}
	g2 = dU
	g3 = dV
	g4 = dW
	g5 = dX
	g6 = dY
	g7 = dZ
	g8 = d0
	g9 = d1
	ha = d2
	hb = d3
	hc = d4
	hd = d5
	he = d6
	hf = d7
	hg = d8
	hh = d9
	hi = ea
	hj = eb
	hk = ec
	hl = ed
	hm = ee
	hn = ef
	ho = eg
	hp = eh
dy:
	B4 = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < B4 {
		b2 = g2
		hq = g3
		hr = g4
		b3 = g5
		cP = g6
		b4 = g8
		b5 = g9
		b6 = ha
		b7 = hb
		b8 = hc
		b9 = hd
		ca = he
		cb = hf
		cc = hg
		cd = hh
		ce = hi
		cf = hj
		cg = hk
		ch = hl
		ci = hm
		cj = hn
		ck = ho
		cl = hp
		goto H
	}
	B5 = B4 + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = B5
	if B5 != 0 {
		b2 = g2
		hq = g3
		hr = g4
		b3 = g5
		cP = g6
		b4 = g8
		b5 = g9
		b6 = ha
		b7 = hb
		b8 = hc
		b9 = hd
		ca = he
		cb = hf
		cc = hg
		cd = hh
		ce = hi
		cf = hj
		cg = hk
		ch = hl
		ci = hm
		cj = hn
		ck = ho
		cl = hp
		goto H
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
	b2 = g2
	hq = g3
	hr = g4
	b3 = g5
	cP = g6
	b4 = g8
	b5 = g9
	b6 = ha
	b7 = hb
	b8 = hc
	b9 = hd
	ca = he
	cb = hf
	cc = hg
	cd = hh
	ce = hi
	cf = hj
	cg = hk
	ch = hl
	ci = hm
	cj = hn
	ck = ho
	cl = hp
H:
	if cl == 0 {
		goto I
	}
	B6 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < B6 {
		goto I
	}
	B7 = B6 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = B7
	if B7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
I:
	if ck == 0 {
		goto J
	}
	B8 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < B8 {
		goto J
	}
	B9 = B8 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = B9
	if B9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
J:
	if cj == 0 {
		goto K
	}
	Ca = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < Ca {
		goto K
	}
	Cb = Ca + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = Cb
	if Cb != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
K:
	if ci == 0 {
		goto L
	}
	Cc = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < Cc {
		goto L
	}
	Cd = Cc + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = Cd
	if Cd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
L:
	if b3 == 0 {
		goto M
	}
	Ce = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < Ce {
		goto M
	}
	Cf = Ce + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = Cf
	if Cf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
M:
	if ch == 0 {
		goto N
	}
	Cg = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < Cg {
		goto N
	}
	Ch = Cg + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = Ch
	if Ch != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
N:
	if cg == 0 {
		goto O
	}
	Ci = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < Ci {
		goto O
	}
	Cj = Ci + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = Cj
	if Cj != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
O:
	if cf == 0 {
		goto P
	}
	Ck = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < Ck {
		goto P
	}
	Cl = Ck + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = Cl
	if Cl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
P:
	if ce == 0 {
		goto Q
	}
	Cm = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < Cm {
		goto Q
	}
	Cn = Cm + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = Cn
	if Cn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
Q:
	if cd == 0 {
		goto R
	}
	Co = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < Co {
		goto R
	}
	Cp = Co + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = Cp
	if Cp != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
R:
	if cc == 0 {
		goto S
	}
	Cq = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < Cq {
		goto S
	}
	Cr = Cq + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = Cr
	if Cr != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
S:
	if cb == 0 {
		goto T
	}
	Cs = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < Cs {
		goto T
	}
	Ct = Cs + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = Ct
	if Ct != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
T:
	if ca == 0 {
		goto U
	}
	Cu = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < Cu {
		goto U
	}
	Cv = Cu + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = Cv
	if Cv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
U:
	if b9 == 0 {
		goto V
	}
	Cw = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < Cw {
		goto V
	}
	Cx = Cw + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = Cx
	if Cx != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
V:
	if b8 == 0 {
		goto W
	}
	Cy = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < Cy {
		goto W
	}
	Cz = Cy + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = Cz
	if Cz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
W:
	if b7 == 0 {
		goto X
	}
	CA = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < CA {
		goto X
	}
	CB = CA + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = CB
	if CB != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
X:
	if b6 == 0 {
		goto Y
	}
	CC = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < CC {
		goto Y
	}
	CD = CC + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = CD
	if CD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
Y:
	if b5 == 0 {
		goto Z
	}
	CE = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < CE {
		goto Z
	}
	CF = CE + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = CF
	if CF != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
Z:
	if b4 == 0 {
		goto aa
	}
	CG = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < CG {
		goto aa
	}
	CH = CG + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = CH
	if CH != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
aa:
	if b2 == 0 {
		goto ab
	}
	CI = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < CI {
		goto ab
	}
	CJ = CI + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = CJ
	if CJ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
ab:
	CK = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < CK {
		goto aN
	}
	CL = CK + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = CL
	if CL != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
aN:
	m.G0 = hq + 112
	return hr
dx:
	ej = m.G1
	CS = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = CS
	CT = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = CT
	CU = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[287])))
	CV = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[288])))
	co = Fn2993(m, CU, b+64, 2, CV, 1)
	a = m.M
	if co != 0 {
		goto dz
	}
	s = 0
	ab = cn
	a8 = l1
	ac = b
	ad = s
	a9 = s
	ba = c
	bb = 196
	bc = f
	ae = s
	af = s
	ag = s
	ah = s
	bd = s
	be = s
	bf = s
	bg = s
	bh = s
	bi = s
	bj = s
	bk = s
	bl = s
	bm = s
	bn = s
	bo = s
	bp = s
	bq = s
	br = s
	bs = s
	bt = s
	bu = s
	goto d
aL:
	CP = *(*int32)(unsafe.Add(a, uint32(ei)+152))
	mU = m.T0[CP].(func(*base.Module, int32, int32) int32)(m, ei, 0)
	a = m.M
	if mU != 0 {
		c = mU
		goto du
	}
	mV = 0
	mW = 174
	mX = m.G5
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	if 1073741823 < mY {
		ht = mV
		hu = mX
		hv = mW
		goto aM
	}
	mZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(mZ))) = mY + 1
	ht = mV
	hu = mZ
	hv = mW
	goto aM
dz:
	R = b + 68
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ek
	m2 = m.G1
	CW = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = CW
	CX = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = CX
	m3 = ek
	cQ = ek
	cR = ek
dA:
	CY = *(*int32)(unsafe.Add(a, uint32(b+64+m3<<2)))
	aX = Fn2994(m, co, CY)
	a = m.M
	if aX == 0 {
		goto dB
	}
	el = *(*int32)(unsafe.Add(a, uint32(aX)))
	m4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	switch m4 {
	case 0:
		goto dC
	case 1:
		goto dD
	default:
		hw = el
		m8 = cQ
		m9 = cR
	}
dE:
	if 1073741823 < hw {
		goto aO
	}
	na = hw + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = na
	if na != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aO:
	CZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hx = CZ
	hy = m8
	hz = m9
dF:
	nb = 1
	nc = hx + nb
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = nc
	if hx < nb {
		m3 = nc
		cQ = hy
		cR = hz
		goto dA
	}
	k = hy
	g = hz
dG:
	nd = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < nd {
		goto aP
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = ne
	if ne != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
aP:
	nf = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < nf {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = nf + 1
dH:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cS
	C0 = m.G1
	C1 = *(*int32)(unsafe.Add(a, uint32(C0)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1
	Y = m.Env.PyObject_VectorcallMethod(m, C1, b+64, int32(-2147483647), cS)
	a = m.M
	ng = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ng {
		goto aQ
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = nh
	if nh != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aQ:
	if Y != 0 {
		goto dI
	}
	y = 0
	ab = cS
	a8 = l1
	ac = b
	ad = y
	a9 = y
	ba = c
	bb = 198
	bc = f
	ae = y
	af = y
	ag = y
	ah = y
	bd = y
	be = y
	bf = y
	bg = y
	bh = y
	bi = y
	bj = y
	bk = y
	bl = y
	bm = y
	bn = y
	bo = y
	bp = y
	bq = y
	br = y
	bs = y
	bt = k
	bu = g
	goto d
i:
	C = 0
	ab = dS
	a8 = Y
	ac = b
	ad = C
	a9 = C
	ba = c
	bb = dT
	bc = f
	ae = C
	af = C
	ag = C
	ah = C
	bd = C
	be = C
	bf = C
	bg = C
	bh = C
	bi = C
	bj = C
	bk = C
	bl = C
	bm = C
	bn = C
	bo = C
	bp = C
	bq = C
	br = C
	bs = C
	bt = k
	bu = g
	goto d
ac:
	ab = ml
	a8 = mm
	ac = mn
	ad = mo
	a9 = mp
	ba = mq
	bb = mr
	bc = ms
	ae = mt
	af = mu
	ag = mv
	ah = mw
	bd = mx
	be = my
	bf = mz
	bg = mA
	bh = mB
	bi = mC
	bj = mD
	bk = mE
	bl = mF
	bm = mG
	bn = mH
	bo = mN
	bp = mO
	bq = mI
	br = mJ
	bs = mK
	bt = mL
	bu = mM
	goto d
l:
	ml = gW
	mm = gv
	mn = gw
	mo = gx
	mp = gy
	mq = gz
	mr = gA
	ms = gB
	mt = gC
	mu = gD
	mv = gE
	mw = gF
	mx = gG
	my = gH
	mz = gI
	mA = gJ
	mB = gK
	mC = gL
	mD = gM
	mE = gN
	mF = gO
	mG = gP
	mH = gQ
	mI = gR
	mJ = gS
	mK = gT
	mL = gU
	mM = gV
	mN = gX
	mO = gY
	goto ac
aR:
	BJ = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < BJ {
		gv = fZ
		gw = f0
		gx = f1
		gy = f2
		gz = f3
		gA = f4
		gB = f5
		gC = f6
		gD = f7
		gE = f8
		gF = f9
		gG = ga
		gH = gb
		gI = gc
		gJ = gd
		gK = ge
		gL = gf
		gM = gg
		gN = gh
		gO = gi
		gP = gj
		gQ = gk
		gR = gl
		gS = gm
		gT = gn
		gU = gp
		gV = gq
		gW = gs
		gX = gt
		gY = gu
		goto l
	}
	BK = BJ + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = BK
	if BK != 0 {
		gv = fZ
		gw = f0
		gx = f1
		gy = f2
		gz = f3
		gA = f4
		gB = f5
		gC = f6
		gD = f7
		gE = f8
		gF = f9
		gG = ga
		gH = gb
		gI = gc
		gJ = gd
		gK = ge
		gL = gf
		gM = gg
		gN = gh
		gO = gi
		gP = gj
		gQ = gk
		gR = gl
		gS = gm
		gT = gn
		gU = gp
		gV = gq
		gW = gs
		gX = gt
		gY = gu
		goto l
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
	gv = fZ
	gw = f0
	gx = f1
	gy = f2
	gz = f3
	gA = f4
	gB = f5
	gC = f6
	gD = f7
	gE = f8
	gF = f9
	gG = ga
	gH = gb
	gI = gc
	gJ = gd
	gK = ge
	gL = gf
	gM = gg
	gN = gh
	gO = gi
	gP = gj
	gQ = gk
	gR = gl
	gS = gm
	gT = gn
	gU = gp
	gV = gq
	gW = gs
	gX = gt
	gY = gu
	goto l
aS:
	if mh == 0 {
		gv = lO
		gw = lP
		gx = lQ
		gy = lR
		gz = lS
		gA = lT
		gB = lU
		gC = lV
		gD = lW
		gE = lX
		gF = lY
		gG = lZ
		gH = l2
		gI = l3
		gJ = l4
		gK = l5
		gL = l6
		gM = l7
		gN = l8
		gO = l9
		gP = ma
		gQ = mb
		gR = mc
		gS = md
		gT = me
		gU = mf
		gV = mg
		gW = mi
		gX = mj
		gY = mk
		goto l
	}
	fZ = lO
	f0 = lP
	f1 = lQ
	f2 = lR
	f3 = lS
	f4 = lT
	f5 = lU
	f6 = lV
	f7 = lW
	f8 = lX
	f9 = lY
	ga = lZ
	gb = l2
	gc = l3
	gd = l4
	ge = l5
	gf = l6
	gg = l7
	gh = l8
	gi = l9
	gj = ma
	gk = mb
	gl = mc
	gm = md
	gn = me
	gp = mf
	gq = mg
	gr = mh
	gs = mi
	gt = mj
	gu = mk
	goto aR
aT:
	BH = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < BH {
		goto aU
	}
	BI = BH + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = BI
	if BI != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
aU:
	lO = Bd
	lP = Be
	lQ = Bf
	lR = Bc
	lS = Bg
	lT = Bh
	lU = Bi
	lV = Bj
	lW = Bk
	lX = Bl
	lY = Bm
	lZ = Bn
	l2 = Bo
	l3 = Bp
	l4 = Bq
	l5 = Br
	l6 = Bs
	l7 = Bt
	l8 = Bu
	l9 = Bv
	ma = Bw
	mb = Bx
	mc = By
	md = Bz
	me = BA
	mf = BB
	mg = BC
	mh = BD
	mi = BE
	mj = BF
	mk = BG
	goto aS
aV:
	cO = 0
	Bc = AP
	Bd = AQ
	Be = b
	Bf = cO
	fY = AR
	Bg = c
	Bh = AS
	Bi = f
	Bj = cO
	Bk = cO
	Bl = cO
	Bm = cO
	Bn = AT
	Bo = AU
	Bp = AV
	Bq = AW
	Br = AX
	Bs = AY
	Bt = AZ
	Bu = A0
	Bv = A1
	Bw = A2
	Bx = A3
	By = A4
	Bz = A5
	BA = A6
	BB = A7
	BC = A8
	BD = A9
	BE = cO
	BF = Ba
	BG = Bb
	goto aT
aW:
	AP = At
	AQ = Au
	AR = Av
	AS = Aw
	AT = Ax
	AU = Ay
	AV = Az
	AW = AA
	AX = AB
	AY = AC
	AZ = AD
	A0 = AE
	A1 = AF
	A2 = AG
	A3 = AH
	A4 = AI
	A5 = AJ
	A6 = AK
	A7 = AL
	A8 = AM
	A9 = 0
	Ba = AN
	Bb = AO
	goto aV
aX:
	As = 0
	At = z8
	Au = z9
	Av = Aa
	Aw = Ab
	Ax = As
	Ay = As
	Az = Ac
	AA = Ad
	AB = Ae
	AC = Af
	AD = Ag
	AE = Ah
	AF = Ai
	AG = Aj
	AH = Ak
	AI = Al
	AJ = Am
	AK = An
	AL = Ao
	AM = Ap
	AN = Aq
	AO = Ar
	goto aW
aY:
	V = 0
	z8 = V
	z9 = z2
	Aa = z3
	Ab = z4
	Ac = V
	Ad = V
	Ae = V
	Af = V
	Ag = V
	Ah = V
	Ai = V
	Aj = V
	Ak = V
	Al = V
	Am = V
	An = z5
	Ao = z6
	Ap = z7
	Aq = V
	Ar = V
	goto aX
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = m4 + 1
	k = aX
	g = cR
	goto dG
dB:
	z2 = l1
	z3 = co
	z4 = 196
	z5 = 0
	z6 = cQ
	z7 = cR
	goto aY
aZ:
	m7 = el + 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = m7
	hw = m7
	m8 = m5
	m9 = m6
	goto dE
dD:
	if 1073741824 <= el {
		goto dJ
	}
	m5 = aX
	m6 = cR
	goto aZ
dC:
	if el < 1073741824 {
		m5 = cQ
		m6 = aX
		goto aZ
	}
	hx = 0
	hy = cQ
	hz = aX
	goto dF
dI:
	ni = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ni {
		goto a0
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = nj
	if nj != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
a0:
	nk = m.G1
	C2 = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[290])))
	hA = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[291])))
	C3 = *(*int32)(unsafe.Add(a, uint32(hA)+12))
	em = m.Env.X_PyDict_GetItem_KnownHash(m, C2, hA, C3)
	a = m.M
	if em == 0 {
		goto dK
	}
	nl = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < nl {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = nl + 1
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = em
dM:
	hB = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hB
	nq = 199
	if hB == 0 {
		dS = cS
		dT = nq
		goto i
	}
	hC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	nr = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < nr {
		ns = hC
		nt = hB
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(hC))) = nr + 1
	C7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ns = C7
	nt = C8
dN:
	C9 = *(*int32)(unsafe.Add(a, uint32(nt)+12))
	*(*int32)(unsafe.Add(a, uint32(C9))) = ns
	hD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Da = *(*int32)(unsafe.Add(a, uint32(hD)+4))
	Db = m.G22
	if Da != Db {
		bv = 0
		en = -2147483647
		eo = R
		goto ad
	}
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(hD)+12))
	nu = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < nu {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = nu + 1
dO:
	nv = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < nv {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(hE))) = nv + 1
dP:
	hF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hE
	hG = 2
	hH = b + 64
	nw = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < nw {
		bv = cT
		en = hG
		eo = hH
		goto ad
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = nx
	if nx != 0 {
		bv = cT
		en = hG
		eo = hH
		goto ad
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
	bv = cT
	en = hG
	eo = hH
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bv
	Dc = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Dc
	Dd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ny = 0
	K = Fn2997(m, Dd, eo, en, ny)
	a = m.M
	if bv == ny {
		goto ae
	}
	nz = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < nz {
		goto ae
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = nA
	if nA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ae:
	hI = *(*int32)(unsafe.Add(a, uint32(b)+100))
	nB = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < nB {
		goto a1
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(hI))) = nC
	if nC != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
a1:
	nD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = nD
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	nE = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < nE {
		goto a2
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(hJ))) = nF
	if nF != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, hJ)
	a = m.M
a2:
	nG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = nG
	if K == nG {
		dS = nD
		dT = nq
		goto i
	}
	nH = *(*int32)(unsafe.Add(a, uint32(K)+4))
	De = m.G32
	if nH == De {
		goto dQ
	}
	Df = m.G37
	if nH != Df {
		goto dR
	}
	nI = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if nI != 2 {
		cU = nI
		goto a3
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	hK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nK = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < nK {
		nL = nJ
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(hK))) = nK + 1
	Dg = *(*int32)(unsafe.Add(a, uint32(K)+12))
	nL = Dg
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(nL)+4))
	nM = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < nM {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(hL))) = nM + 1
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hL
a4:
	nT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < nT {
		goto m
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = nU
	if nU == 0 {
		n1 = K
		goto a5
	}
m:
	i = *(*int32)(unsafe.Add(a, uint32(b)+104))
	n2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n2
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n2
	n3 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	Dr = m.G10
	Ds = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(Ds)+uint32(_consts[292])))
	if n3 == Dr {
		goto dU
	}
	Dt = m.G38
	if n3 != Dt {
		goto dV
	}
dU:
	Du = Fn3113(m, Y, n4)
	a = m.M
	hR = Du
dW:
	if hR != 0 {
		goto dX
	}
	n6 = 0
	n7 = 200
dY:
	E = 0
	ab = n6
	a8 = Y
	ac = b
	ad = E
	a9 = E
	ba = c
	bb = n7
	bc = f
	ae = E
	af = E
	ag = E
	ah = E
	bd = E
	be = E
	bf = E
	bg = E
	bh = E
	bi = E
	bj = E
	bk = E
	bl = E
	bm = E
	bn = E
	bo = E
	bp = E
	bq = E
	br = l
	bs = i
	bt = k
	bu = g
	goto d
dK:
	nm = m.Env.PyErr_Occurred(m)
	a = m.M
	if nm == 0 {
		goto a6
	}
	C4 = m.G17
	C5 = *(*int32)(unsafe.Add(a, uint32(C4)))
	C6 = m.Env.PyErr_GivenExceptionMatches(m, nm, C5)
	a = m.M
	if C6 != 0 {
		goto dZ
	}
	nn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = nn
	np = nn
d0:
	dS = np
	dT = 199
	goto i
a6:
	no = Fn3007(m, hA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = no
	if no != 0 {
		goto dM
	}
	np = cS
	goto d0
dZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a6
af:
	z2 = Y
	z3 = K
	z4 = lM
	z5 = lN
	z6 = k
	z7 = g
	goto aY
a7:
	zW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < zW {
		goto a8
	}
	zX = zW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = zX
	if zX != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a8:
	zY = 0
	zZ = 199
	LV = Fn3003(m)
	a = m.M
	if LV != 0 {
		dS = zY
		dT = zZ
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zV
	z0 = m.G1
	if hQ != 0 {
		goto d1
	}
	z1 = 21106
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z0 + z1
	LW = m.G26
	LX = *(*int32)(unsafe.Add(a, uint32(LW)))
	LY = m.Env.PyErr_Format(m, LX, z0+41674, b+48)
	a = m.M
	dS = zY
	dT = zZ
	goto i
a5:
	m.Env.X_Py_Dealloc(m, n1)
	a = m.M
	goto m
d3:
	nV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < nV {
		goto a9
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = nW
	if nW != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a9:
	Do = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(Do)+112))
	hQ = m.T0[hP].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hQ
	if hQ != 0 {
		goto d4
	}
	zV = 0
	goto a7
ba:
	lM = 199
	lN = 0
	goto af
dR:
	Z = m.Env.PyObject_GetIter(m, K)
	a = m.M
	if Z != 0 {
		goto d3
	}
	goto ba
d5:
	hN = *(*int32)(unsafe.Add(a, uint32(K)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hN
	nR = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < nR {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(hN))) = nR + 1
d6:
	hO = *(*int32)(unsafe.Add(a, uint32(K)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hO
	nS = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < nS {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(hO))) = nS + 1
	goto a4
a3:
	if cU < 3 {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	Dh = m.G1
	Di = m.G26
	Dj = *(*int32)(unsafe.Add(a, uint32(Di)))
	Dk = m.Env.PyErr_Format(m, Dj, Dh+104471, b+16)
	a = m.M
	goto ba
dQ:
	nN = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if nN == 2 {
		goto d5
	}
	cU = nN
	goto a3
d7:
	hM = 0
	nO = 199
	if cU < hM {
		lM = nO
		lN = hM
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cU
	nP = m.G1
	if cU == 1 {
		goto d8
	}
	nQ = 21106
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = nP + nQ
	Dl = m.G26
	Dm = *(*int32)(unsafe.Add(a, uint32(Dl)))
	Dn = m.Env.PyErr_Format(m, Dm, nP+41674, b+32)
	a = m.M
	lM = nO
	lN = hM
	goto af
d8:
	nQ = 104795
	goto d9
d4:
	nX = m.T0[hP].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = nX
	if nX == 0 {
		zV = 1
		goto a7
	}
	nY = 0
	Dp = m.T0[hP].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	Dq = Fn3001(m, Dp)
	a = m.M
	if !(nY <= Dq) {
		z = 0
		fZ = Y
		f0 = b
		f1 = z
		f2 = z
		f3 = c
		f4 = 199
		f5 = f
		f6 = z
		f7 = z
		f8 = z
		f9 = z
		ga = z
		gb = z
		gc = z
		gd = z
		ge = z
		gf = z
		gg = z
		gh = z
		gi = z
		gj = z
		gk = z
		gl = z
		gm = z
		gn = z
		gp = k
		gq = g
		gr = Z
		gs = nY
		gt = z
		gu = z
		goto aR
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < nZ {
		goto m
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = n0
	if n0 != 0 {
		goto m
	}
	n1 = Z
	goto a5
dV:
	Dv = m.Env.PyObject_GetItem(m, Y, n4)
	a = m.M
	hR = Dv
	goto dW
ea:
	n8 = 0
	Dw = m.G1
	Dx = *(*int32)(unsafe.Add(a, uint32(Dw)+uint32(_consts[293])))
	Dy = m.Env.PySet_Add(m, j, Dx)
	a = m.M
	if Dy < n8 {
		cN = n8
		goto f
	}
	n9 = 0
	Dz = m.G1
	DA = *(*int32)(unsafe.Add(a, uint32(Dz)+uint32(_consts[294])))
	DB = m.Env.PySet_Add(m, j, DA)
	a = m.M
	if DB < n9 {
		cN = n9
		goto f
	}
	oa = 0
	DC = m.G1
	DD = *(*int32)(unsafe.Add(a, uint32(DC)+uint32(_consts[295])))
	DE = m.Env.PySet_Add(m, j, DD)
	a = m.M
	if DE < oa {
		cN = oa
		goto f
	}
	ob = 0
	DF = m.G1
	DG = *(*int32)(unsafe.Add(a, uint32(DF)+uint32(_consts[296])))
	DH = m.Env.PySet_Add(m, j, DG)
	a = m.M
	if DH < ob {
		cN = ob
		goto f
	}
	oc = 0
	DI = m.G1
	DJ = *(*int32)(unsafe.Add(a, uint32(DI)+uint32(_consts[297])))
	DK = m.Env.PySet_Add(m, j, DJ)
	a = m.M
	if DK < oc {
		cN = oc
		goto f
	}
	od = 0
	DL = m.G1
	DM = *(*int32)(unsafe.Add(a, uint32(DL)+uint32(_consts[298])))
	DN = m.Env.PySet_Add(m, j, DM)
	a = m.M
	if DN < od {
		cN = od
		goto f
	}
	oe = 0
	p = m.Env.PyList_New(m, oe)
	a = m.M
	if p != 0 {
		goto eb
	}
	F = 0
	ab = oe
	a8 = Y
	ac = b
	ad = F
	a9 = j
	ba = c
	bb = 210
	bc = f
	ae = F
	af = F
	ag = F
	ah = F
	bd = F
	be = F
	bf = F
	bg = F
	bh = F
	bi = F
	bj = F
	bk = F
	bl = F
	bm = F
	bn = F
	bo = F
	bp = F
	bq = F
	br = l
	bs = i
	bt = k
	bu = g
	goto d
dX:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hR
	n5 = 0
	j = m.Env.PySet_New(m, n5)
	a = m.M
	if j != 0 {
		goto ea
	}
	n6 = n5
	n7 = 203
	goto dY
f:
	U = 0
	At = cN
	Au = Y
	Av = j
	Aw = 203
	Ax = U
	Ay = U
	Az = U
	AA = U
	AB = U
	AC = U
	AD = U
	AE = U
	AF = U
	AG = U
	AH = U
	AI = U
	AJ = l
	AK = i
	AL = k
	AM = g
	AN = U
	AO = U
	goto aW
eb:
	of = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = of
	DO = m.G5
	if i != DO {
		goto ec
	}
	og = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = og + 14935
	DP = m.G4
	DQ = *(*int32)(unsafe.Add(a, uint32(DP)))
	DR = m.Env.PyErr_Format(m, DQ, og+104551, b)
	a = m.M
	DS = m.G5
	oh = DS
ed:
	G = 0
	ab = of
	a8 = Y
	ac = b
	ad = G
	a9 = j
	ba = c
	bb = 212
	bc = f
	ae = G
	af = G
	ag = G
	ah = G
	bd = G
	be = G
	bf = G
	bg = G
	bh = G
	bi = G
	bj = G
	bk = G
	bl = G
	bm = G
	bn = G
	bo = G
	bp = G
	bq = p
	br = l
	bs = oh
	bt = k
	bu = g
	goto d
ee:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	D = aR
	A = aR
	d = aR
	oi = aR
	oj = aR
	ok = aR
	ol = Y
	B = aR
	t = aR
	u = aR
ef:
	h = ol
	q = oi
	hS = oj
	hT = ok
bb:
	H = hS
	I = hT
bc:
	ai = 0
	DV = *(*int32)(unsafe.Add(a, uint32(b)+96))
	DW = *(*int32)(unsafe.Add(a, uint32(b)+92))
	DX = Fn3115(m, S, DV, b+108, b+100, b+104, DW)
	a = m.M
	switch DX + 1 {
	case 0:
		al = h
		am = b
		an = ai
		ao = j
		ap = S
		aq = c
		ar = 212
		as = f
		at = ai
		au = ai
		av = ai
		aw = ai
		ax = ai
		ay = ai
		az = A
		aA = ai
		aB = ai
		aC = D
		aD = u
		aE = t
		aF = B
		aG = d
		aH = q
		aI = p
		aJ = l
		aK = i
		aL = k
		aM = g
		aN = ai
		aO = ai
		aP = H
		aQ = I
		goto c
	case 1:
		goto eg
	default:
	}
	DY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	DZ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = DZ
	Fn2984(m, DY)
	a = m.M
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ep
	L = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn2984(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ep
	D0 = m.G1
	D1 = *(*int32)(unsafe.Add(a, uint32(D0)+uint32(_consts[299])))
	hU = Fn2995(m, D1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hU
	om = 213
	if hU == ep {
		fV = om
		fW = ep
		goto n
	}
	eq = 0
	D2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	on = m.Env.PySequence_Contains(m, hU, D2)
	a = m.M
	if on < eq {
		fV = om
		fW = eq
		goto n
	}
	hV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	oo = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < oo {
		goto bd
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(hV))) = op
	if op != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, hV)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if on != 0 {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hW = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	D3 = m.G25
	if hW != D3 {
		goto ei
	}
	oq = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < oq {
		cp = bI
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = oq + 1
	D4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cV = D4
ag:
	if cV != 0 {
		cp = cV
		goto be
	}
	zA = 214
	zB = 0
ej:
	zC = 0
	zE = zC
	zF = zA
	zG = zC
	zH = zB
ek:
	zI = zE
	zJ = zF
	zK = zG
	zL = 0
	zM = zH
el:
	lL = 0
	zN = zI
	zO = zJ
	zP = zK
	zQ = zL
	zR = lL
	zS = lL
	zT = lL
	zU = zM
em:
	fX = 0
	al = h
	am = b
	an = zN
	ao = j
	ap = S
	aq = c
	ar = zO
	as = f
	at = zP
	au = zQ
	av = zR
	aw = zS
	ax = fX
	ay = fX
	az = A
	aA = fX
	aB = fX
	aC = D
	aD = u
	aE = t
	aF = B
	aG = d
	aH = q
	aI = p
	aJ = l
	aK = i
	aL = k
	aM = g
	aN = zT
	aO = zU
	aP = H
	aQ = L
c:
	if ap == 0 {
		lO = al
		lP = am
		lQ = an
		lR = ao
		lS = aq
		lT = ar
		lU = as
		lV = at
		lW = au
		lX = av
		lY = aw
		lZ = ax
		l2 = ay
		l3 = az
		l4 = aA
		l5 = aB
		l6 = aC
		l7 = aD
		l8 = aE
		l9 = aF
		ma = aG
		mb = aH
		mc = aI
		md = aJ
		me = aK
		mf = aL
		mg = aM
		mh = aN
		mi = aO
		mj = aP
		mk = aQ
		goto aS
	}
	Bc = ao
	Bd = al
	Be = am
	Bf = an
	fY = ap
	Bg = aq
	Bh = ar
	Bi = as
	Bj = at
	Bk = au
	Bl = av
	Bm = aw
	Bn = ax
	Bo = ay
	Bp = az
	Bq = aA
	Br = aB
	Bs = aC
	Bt = aD
	Bu = aE
	Bv = aF
	Bw = aG
	Bx = aH
	By = aI
	Bz = aJ
	BA = aK
	BB = aL
	BC = aM
	BD = aN
	BE = aO
	BF = aP
	BG = aQ
	goto aT
ec:
	DT = m.G1
	DU = *(*int32)(unsafe.Add(a, uint32(DT)+uint32(_consts[300])))
	S = Fn3114(m, i, 0, DU, b+96, b+92)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	if S != 0 {
		goto ee
	}
	oh = i
	goto ed
n:
	zD = 0
	zE = zD
	zF = fV
	zG = fW
	zH = zD
	goto ek
ah:
	al = h
	am = b
	an = lu
	ao = j
	ap = S
	aq = c
	ar = lv
	as = f
	at = lw
	au = lx
	av = ly
	aw = lz
	ax = lA
	ay = lB
	az = A
	aA = lC
	aB = lD
	aC = D
	aD = lE
	aE = lF
	aF = lG
	aG = lH
	aH = lI
	aI = p
	aJ = l
	aK = i
	aL = k
	aM = g
	aN = lJ
	aO = lK
	aP = aj
	aQ = L
	goto c
ai:
	fU = 0
	lu = ll
	lv = lm
	lw = ln
	lx = lo
	ly = lp
	lz = lq
	lA = fU
	lB = fU
	lC = fU
	lD = fU
	lE = u
	lF = t
	lG = B
	lH = lr
	lI = q
	lJ = ls
	lK = lt
	goto ah
aj:
	ll = ld
	lm = le
	ln = lf
	lo = lg
	lp = lh
	lq = li
	lr = lj
	ls = 0
	lt = lk
	goto ai
bf:
	ld = zu
	le = zv
	lf = zw
	lg = zx
	lh = 0
	li = zy
	lj = d
	lk = zz
	goto aj
e:
	lc = 0
	zu = lc
	zv = bZ
	zw = b0
	zx = lc
	zy = b1
	zz = lc
	goto bf
bg:
	zt = 0
	ld = zn
	le = zo
	lf = zp
	lg = zq
	lh = zt
	li = zt
	lj = zr
	lk = zs
	goto aj
bh:
	zn = zi
	zo = zj
	zp = zk
	zq = 0
	zr = zl
	zs = zm
	goto bg
g:
	zh = 0
	zi = zh
	zj = cK
	zk = cL
	zl = cM
	zm = zh
	goto bh
ak:
	lb = 0
	zn = lb
	zo = k8
	zp = lb
	zq = k9
	zr = la
	zs = lb
	goto bg
bi:
	zi = zd
	zj = ze
	zk = 0
	zl = zf
	zm = zg
	goto bh
b:
	zd = 0
	ze = O
	zf = P
	zg = Q
	goto bi
bj:
	fT = 0
	lu = y5
	lv = y6
	lw = y7
	lx = y8
	ly = y9
	lz = za
	lA = fT
	lB = fT
	lC = fT
	lD = fT
	lE = u
	lF = t
	lG = B
	lH = d
	lI = dh
	lJ = zb
	lK = zc
	goto ah
o:
	y4 = 0
	y5 = fN
	y6 = fO
	y7 = fP
	y8 = fQ
	y9 = fR
	za = y4
	zb = y4
	zc = fS
	goto bj
bk:
	lu = yO
	lv = yP
	lw = yQ
	lx = yR
	ly = yS
	lz = yT
	lA = yU
	lB = yV
	lC = yW
	lD = yX
	lE = yY
	lF = yZ
	lG = y3
	lH = y0
	lI = q
	lJ = y1
	lK = y2
	goto ah
bl:
	yO = yB
	yP = yC
	yQ = yD
	yR = yE
	yS = yF
	yT = yG
	yU = yH
	yV = yI
	yW = yJ
	yX = yK
	yY = yL
	yZ = cF
	y0 = fk
	y1 = yM
	y2 = yN
	y3 = fl
	goto bk
bm:
	cJ = 0
	yB = yw
	yC = 274
	yD = yx
	yE = yy
	yF = yz
	yG = cJ
	yH = cJ
	yI = cJ
	yJ = cJ
	yK = cJ
	yL = u
	yM = cJ
	yN = yA
	goto bl
bn:
	fM = 0
	yB = yo
	yC = yp
	yD = yq
	yE = yr
	yF = ys
	yG = yt
	yH = fM
	yI = fM
	yJ = fM
	yK = fM
	yL = dw
	yM = yu
	yN = yv
	goto bl
p:
	yo = fF
	yp = fG
	yq = fH
	yr = fI
	ys = fJ
	yt = fK
	yu = 0
	yv = fL
	goto bn
bo:
	fF = yi
	fG = yj
	fH = yk
	fI = yl
	fJ = ym
	fK = 0
	fL = yn
	goto p
bp:
	yi = yd
	yj = ye
	yk = yf
	yl = yg
	ym = 0
	yn = yh
	goto bo
al:
	k7 = 0
	yd = k7
	ye = k5
	yf = k7
	yg = k6
	yh = k7
	goto bp
bq:
	fE = 0
	fF = fE
	fG = 279
	fH = fE
	fI = fE
	fJ = dz
	fK = aa
	fL = fE
	goto p
br:
	al = a7
	am = b
	an = xZ
	ao = j
	ap = S
	aq = c
	ar = x0
	as = f
	at = x1
	au = x2
	av = x3
	aw = x4
	ax = x5
	ay = x6
	az = x7
	aA = x8
	aB = x9
	aC = ya
	aD = dw
	aE = cF
	aF = fl
	aG = fk
	aH = q
	aI = p
	aJ = l
	aK = i
	aL = k
	aM = g
	aN = yb
	aO = yc
	aP = aj
	aQ = L
	goto c
bs:
	dR = 0
	xZ = xU
	x0 = 281
	x1 = xV
	x2 = kN
	x3 = xW
	x4 = xX
	x5 = dR
	x6 = dR
	x7 = A
	x8 = dR
	x9 = dR
	ya = D
	yb = dR
	yc = xY
	goto br
bt:
	xT = 0
	xZ = xI
	x0 = xJ
	x1 = xK
	x2 = xL
	x3 = xM
	x4 = xN
	x5 = xO
	x6 = xP
	x7 = xQ
	x8 = xT
	x9 = xT
	ya = aW
	yb = xR
	yc = xS
	goto br
bu:
	bH = 0
	xI = bH
	xJ = xG
	xK = bH
	xL = bH
	xM = bH
	xN = bH
	xO = bH
	xP = bH
	xQ = xH
	xR = bH
	xS = dI
	goto bt
bv:
	xF = 0
	xI = xx
	xJ = xy
	xK = xz
	xL = xA
	xM = xB
	xN = xC
	xO = xF
	xP = xF
	xQ = bX
	xR = xD
	xS = xE
	goto bt
bw:
	xw = 0
	xx = xq
	xy = xr
	xz = xs
	xA = xt
	xB = xu
	xC = xw
	xD = xw
	xE = xv
	goto bv
bx:
	xq = xl
	xr = xm
	xs = xn
	xt = xo
	xu = 0
	xv = xp
	goto bw
by:
	xk = 0
	xl = xh
	xm = xi
	xn = xk
	xo = xk
	xp = xj
	goto bx
j:
	xh = 0
	xi = dP
	xj = dQ
	goto by
am:
	k4 = 0
	xl = k4
	xm = k2
	xn = k4
	xo = k3
	xp = k4
	goto bx
en:
	dP = 289
	dQ = k1
	goto j
bz:
	ky = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ky
	if ky != 0 {
		goto eo
	}
	fm = 0
	yw = fm
	yx = fm
	yy = fm
	yz = fm
	yA = a0
	goto bm
ep:
	kx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	vT = *(*int32)(unsafe.Add(a, uint32(kx)))
	if 1073741823 < vT {
		vU = kx
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(kx))) = vT + 1
	KE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	vU = KE
eq:
	Fn2984(m, t)
	a = m.M
	fk = d
	fl = B
	cF = vU
	goto bz
bA:
	dv = 0
	al = h
	am = b
	an = vM
	ao = j
	ap = S
	aq = c
	ar = 291
	as = f
	at = vN
	au = vO
	av = vP
	aw = vQ
	ax = dv
	ay = dv
	az = A
	aA = dv
	aB = dv
	aC = D
	aD = u
	aE = t
	aF = B
	aG = d
	aH = q
	aI = p
	aJ = l
	aK = i
	aL = k
	aM = g
	aN = dv
	aO = vR
	aP = aj
	aQ = vS
	goto c
er:
	vL = 0
	vM = vG
	vN = vH
	vO = vI
	vP = vL
	vQ = vL
	vR = vJ
	vS = vK
	goto bA
es:
	jA = 0
	sN = Fn3120(m, sF, j)
	a = m.M
	if jA <= sN {
		goto et
	}
	O = 234
	P = d
	Q = jA
	goto b
eu:
	O = 230
	P = d
	Q = sM
	goto b
bB:
	sD = 0
	HH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	sE = m.Env.PySequence_Contains(m, aj, HH)
	a = m.M
	if sD <= sE {
		goto ev
	}
	O = 226
	P = d
	Q = sD
	goto b
an:
	jz = 0
	dU = h
	dV = b
	dW = h
	dX = j
	dY = c
	dZ = f
	d0 = 0
	d1 = jz
	d2 = A
	d3 = jz
	d4 = jz
	d5 = D
	d6 = u
	d7 = t
	d8 = B
	d9 = d
	ea = q
	eb = aj
	ec = L
	ed = p
	ee = l
	ef = i
	eg = k
	eh = g
	goto G
eg:
	o6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < o6 {
		goto bC
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = o7
	if o7 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bC:
	o8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	EQ = m.G37
	if o8 == EQ {
		goto ew
	}
	ER = m.G32
	if o8 != ER {
		goto ex
	}
ew:
	o9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < o9 {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = o9 + 1
ey:
	pa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = pa
	J = l
	ie = pa
ez:
	ex = 0
	r = h
	aY = ex
	bw = ex
	N = ex
	e = ex
eA:
	if ie != 0 {
		goto eB
	}
	ET = *(*int32)(unsafe.Add(a, uint32(J)+4))
	EU = m.G37
	pd = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ET != EU {
		goto eC
	}
	if pd <= cX {
		goto q
	}
	EV = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ig = *(*int32)(unsafe.Add(a, uint32(EV+cX<<2)))
	pe = *(*int32)(unsafe.Add(a, uint32(ig)))
	if pe < 1073741824 {
		ii = ig
		pg = pe
		goto bD
	}
	ey = ig
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cX + 1
	pJ = ey
eD:
	it = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = pJ
	pK = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < pK {
		goto bF
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(it))) = pL
	if pL != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, it)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	Fb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iu = *(*int32)(unsafe.Add(a, uint32(Fb)+4))
	pM = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < pM {
		by = iu
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(iu))) = pM + 1
	Fc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fd = *(*int32)(unsafe.Add(a, uint32(Fc)+4))
	by = Fd
eE:
	Fn2984(m, bw)
	a = m.M
	iv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = iv
	Fe = m.G1
	Ff = *(*int32)(unsafe.Add(a, uint32(Fe)+uint32(_consts[301])))
	c1 = Fn2995(m, Ff)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c1
	pN = 301
	if c1 == iv {
		sC = iv
		goto bG
	}
	Fg = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	Fh = m.G22
	if Fg != Fh {
		eD = -2147483648
		eE = R
		goto ao
	}
	iw = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	pO = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < pO {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(iw))) = pO + 1
eF:
	pP = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < pP {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(ix))) = pP + 1
eG:
	iy = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ix
	iz = 1
	iA = b + 64
	pQ = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < pQ {
		eD = iz
		eE = iA
		goto ao
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = pR
	if pR != 0 {
		eD = iz
		eE = iA
		goto ao
	}
	m.Env.X_Py_Dealloc(m, iy)
	a = m.M
	eD = iz
	eE = iA
ao:
	iB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iB
	Fi = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Fi
	Fj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fk = Fn2997(m, Fj, eE, eD, iB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Fk
	Fl = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn2984(m, Fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	pS = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < pS {
		goto bH
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = pT
	if pT != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, iC)
	a = m.M
bH:
	iD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iD
	eF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if eF == iD {
		sC = iD
		goto bG
	}
	pU = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < pU {
		bL = eF
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = pU + 1
	Fm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bL = Fm
eH:
	Fn2984(m, aY)
	a = m.M
	T = 0
	Fn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fp = *(*int32)(unsafe.Add(a, uint32(Fo)+4))
	pV = m.Env.PySequence_Contains(m, Fn, Fp)
	a = m.M
	if pV < T {
		v = T
		w = pN
		x = e
		goto a
	}
	iE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	pW = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < pW {
		goto bI
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(iE))) = pX
	if pX != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, iE)
	a = m.M
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if pV != 1 {
		goto eI
	}
	iF = Fn3002(m, bL, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = iF
	if iF != 0 {
		goto eJ
	}
	v = T
	w = 302
	x = e
a:
	sn = v
	so = w
	sp = x
	sq = 0
eK:
	sr = sn
	ss = so
	st = 0
	su = sp
	sv = sq
eL:
	sw = sr
	sx = ss
	sy = st
	sz = 0
	sA = su
	sB = sv
eM:
	jy = 0
	al = r
	am = b
	an = sw
	ao = j
	ap = J
	aq = c
	ar = sx
	as = f
	at = sy
	au = sz
	av = jy
	aw = jy
	ax = bL
	ay = by
	az = A
	aA = N
	aB = sA
	aC = D
	aD = u
	aE = t
	aF = B
	aG = d
	aH = q
	aI = p
	aJ = l
	aK = i
	aL = k
	aM = g
	aN = jy
	aO = sB
	aP = H
	aQ = I
	goto c
eh:
	En = m.G1
	Eo = *(*int32)(unsafe.Add(a, uint32(En)+uint32(_consts[299])))
	h2 = Fn2995(m, Eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h2
	oy = 215
	if h2 == 0 {
		fV = oy
		fW = eq
		goto n
	}
	Ep = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aj = Fn3002(m, h2, Ep)
	a = m.M
	if aj == 0 {
		fV = oy
		fW = eq
		goto n
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	oz = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < oz {
		goto bJ
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(h3))) = oA
	if oA != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, h3)
	a = m.M
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	Fn2984(m, H)
	a = m.M
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	oB = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < oB {
		W = h4
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(h4))) = oB + 1
	Eq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	W = Eq
eN:
	oC = 0
	er = 221
	Er = m.G1
	Es = *(*int32)(unsafe.Add(a, uint32(Er)+uint32(_consts[302])))
	oD = Fn3116(m, W, Es)
	a = m.M
	if oD < oC {
		bZ = er
		b0 = oC
		b1 = W
		goto e
	}
	if oD != 0 {
		goto bK
	}
	oE = 0
	Et = m.G1
	Eu = *(*int32)(unsafe.Add(a, uint32(Et)+uint32(_consts[303])))
	oF = Fn3116(m, W, Eu)
	a = m.M
	if oF < oE {
		bZ = er
		b0 = oE
		b1 = W
		goto e
	}
	if oF != 0 {
		goto bK
	}
	oG = 0
	Ev = m.G1
	Ew = *(*int32)(unsafe.Add(a, uint32(Ev)+uint32(_consts[304])))
	oH = Fn3116(m, W, Ew)
	a = m.M
	if oH < oG {
		bZ = er
		b0 = oG
		b1 = W
		goto e
	}
	oI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < oI {
		goto bL
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = oJ
	if oJ != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bL:
	if oH != 0 {
		goto r
	}
	goto bB
be:
	hX = 214
	Eg = m.G1
	Eh = *(*int32)(unsafe.Add(a, uint32(Eg)+uint32(_consts[305])))
	cW = m.Env.PyUnicode_Concat(m, Eh, cp)
	a = m.M
	if cW != 0 {
		goto eO
	}
	cq = 0
	zN = cq
	zO = hX
	zP = cq
	zQ = cq
	zR = cq
	zS = cq
	zT = cp
	zU = cq
	goto em
ei:
	D5 = m.G24
	if hW == D5 {
		D6 = m.G24
		D7 = *(*int32)(unsafe.Add(a, uint32(D6)+44))
		D8 = m.T0[D7].(func(*base.Module, int32) int32)(m, bI)
		a = m.M
		cV = D8
		goto ag
	}
	D9 = m.G23
	if hW == D9 {
		Ea = m.G23
		Eb = *(*int32)(unsafe.Add(a, uint32(Ea)+44))
		Ec = m.T0[Eb].(func(*base.Module, int32) int32)(m, bI)
		a = m.M
		cV = Ec
		goto ag
	}
	Ed = m.G1
	Ee = *(*int32)(unsafe.Add(a, uint32(Ed)+uint32(_consts[306])))
	Ef = m.Env.PyObject_Format(m, bI, Ee)
	a = m.M
	cV = Ef
	goto ag
eO:
	or = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < or {
		goto bM
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = os
	if os != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
bM:
	Ei = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ei
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cW
	hY = 0
	Ej = m.G26
	Ek = *(*int32)(unsafe.Add(a, uint32(Ej)))
	El = Fn2997(m, Ek, b+68, -2147483647, hY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = El
	Em = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn2984(m, Em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hY
	ot = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < ot {
		goto bN
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = ou
	if ou != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
bN:
	ov = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ov == 0 {
		hZ = 0
		zI = hZ
		zJ = hX
		zK = hZ
		zL = hY
		zM = hZ
		goto el
	}
	h0 = 0
	Fn3041(m, ov, h0, h0)
	a = m.M
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ow = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < ow {
		goto bO
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(h1))) = ox
	if ox != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	zA = hX
	zB = h0
	goto ej
r:
	Ex = m.G1
	oM = 0
	Ey = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Ez = *(*int32)(unsafe.Add(a, uint32(Ex)+uint32(_consts[307])))
	oN = Fn3116(m, Ey, Ez)
	a = m.M
	if oN < oM {
		k8 = er
		k9 = oM
		la = d
		goto ak
	}
	if oN == 0 {
		goto bB
	}
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = es
	EA = m.G1
	EB = *(*int32)(unsafe.Add(a, uint32(EA)+uint32(_consts[308])))
	oO = Fn2995(m, EB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = oO
	et = 222
	if oO == es {
		cK = et
		cL = es
		cM = d
		goto g
	}
	oP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	EC = m.G10
	ED = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(ED)+uint32(_consts[309])))
	if oP == EC {
		goto eP
	}
	EE = m.G38
	if oP != EE {
		goto eQ
	}
eP:
	EF = Fn3113(m, h, oQ)
	a = m.M
	cr = EF
eR:
	if cr == 0 {
		cK = et
		cL = es
		cM = d
		goto g
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	EH = *(*int32)(unsafe.Add(a, uint32(h5)+4))
	EI = m.G22
	if EH != EI {
		eu = -2147483646
		ev = R
		goto ap
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(h5)+8))
	oR = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < oR {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(h6))) = oR + 1
eS:
	oS = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < oS {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(h7))) = oS + 1
eT:
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h7
	h9 = 3
	ia = b + 64
	oT = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < oT {
		eu = h9
		ev = ia
		goto ap
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(h8))) = oU
	if oU != 0 {
		eu = h9
		ev = ia
		goto ap
	}
	m.Env.X_Py_Dealloc(m, h8)
	a = m.M
	eu = h9
	ev = ia
ap:
	EJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = EJ
	EK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = EK
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cr
	EL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	oV = 0
	cs = Fn2997(m, EL, ev, eu, oV)
	a = m.M
	EM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn2984(m, EM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = oV
	oW = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < oW {
		goto bP
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = oX
	if oX != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
bP:
	ib = *(*int32)(unsafe.Add(a, uint32(b)+100))
	oY = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < oY {
		goto bQ
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = oZ
	if oZ != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
bQ:
	ic = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ic
	if cs == ic {
		cK = et
		cL = ic
		cM = d
		goto g
	}
	o0 = 0
	EN = m.G1
	EO = *(*int32)(unsafe.Add(a, uint32(EN)+uint32(_consts[309])))
	EP = m.Env.PyObject_SetItem(m, h, EO, cs)
	a = m.M
	if o0 <= EP {
		goto eU
	}
	id = 0
	zu = id
	zv = et
	zw = id
	zx = o0
	zy = cs
	zz = id
	goto bf
bK:
	oK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < oK {
		goto r
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = oL
	if oL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto r
eQ:
	EG = m.Env.PyObject_GetItem(m, h, oQ)
	a = m.M
	cr = EG
	goto eR
eU:
	o1 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < o1 {
		goto bR
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = o2
	if o2 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
bR:
	o3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o3 {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o3 + 1
eV:
	o4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < o4 {
		goto an
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = o5
	if o5 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto an
ex:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = -1
	ew = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if ew == 0 {
		aS = 0
		ml = aS
		mm = h
		mn = b
		mo = aS
		mp = j
		mq = c
		mr = 300
		ms = f
		mt = aS
		mu = aS
		mv = aS
		mw = aS
		mx = aS
		my = aS
		mz = A
		mA = aS
		mB = aS
		mC = D
		mD = u
		mE = t
		mF = B
		mG = d
		mH = q
		mI = p
		mJ = l
		mK = i
		mL = k
		mM = g
		mN = H
		mO = I
		goto ac
	}
	ES = *(*int32)(unsafe.Add(a, uint32(ew)+4))
	pb = *(*int32)(unsafe.Add(a, uint32(ES)+112))
	if pb != 0 {
		J = ew
		ie = pb
		goto ez
	}
	pc = 0
	z8 = j
	z9 = h
	Aa = ew
	Ab = 300
	Ac = A
	Ad = pc
	Ae = pc
	Af = D
	Ag = u
	Ah = t
	Ai = B
	Aj = d
	Ak = q
	Al = p
	Am = l
	An = i
	Ao = k
	Ap = g
	Aq = H
	Ar = I
	goto aX
bG:
	cA = 0
	al = r
	am = b
	an = sC
	ao = j
	ap = J
	aq = c
	ar = pN
	as = f
	at = cA
	au = cA
	av = cA
	aw = cA
	ax = aY
	ay = by
	az = A
	aA = N
	aB = e
	aC = D
	aD = u
	aE = t
	aF = B
	aG = d
	aH = q
	aI = p
	aJ = l
	aK = i
	aL = k
	aM = g
	aN = cA
	aO = cA
	aP = H
	aQ = I
	goto c
bS:
	Hx = m.G1
	Hy = *(*int32)(unsafe.Add(a, uint32(Hx)+uint32(_consts[305])))
	Hz = m.G5
	ju = 305
	dc = m.Env.PyUnicode_Concat(m, Hy, sd)
	a = m.M
	if dc != 0 {
		goto eW
	}
	v = 0
	w = ju
	x = Hz
	goto a
s:
	al = r
	am = b
	an = eZ
	ao = j
	ap = J
	aq = c
	ar = e0
	as = f
	at = e1
	au = e2
	av = e3
	aw = e4
	ax = bL
	ay = by
	az = A
	aA = N
	aB = bM
	aC = D
	aD = u
	aE = t
	aF = B
	aG = d
	aH = q
	aI = p
	aJ = l
	aK = i
	aL = k
	aM = g
	aN = 0
	aO = e5
	aP = H
	aQ = I
	goto c
bT:
	eZ = r7
	e0 = r8
	e1 = r9
	e2 = sa
	e3 = sb
	e4 = 0
	e5 = sc
	goto s
bU:
	r7 = r2
	r8 = r3
	r9 = r4
	sa = r5
	sb = 0
	sc = r6
	goto bT
bV:
	jt = 0
	r2 = r0
	r3 = r1
	r4 = jt
	r5 = jt
	r6 = jt
	goto bU
bW:
	r0 = eG
	r1 = 306
	goto bV
aq:
	g2 = r
	g3 = b
	g4 = js
	g5 = j
	g6 = c
	g7 = f
	g8 = bL
	g9 = by
	ha = A
	hb = N
	hc = e
	hd = D
	he = u
	hf = t
	hg = B
	hh = d
	hi = q
	hj = H
	hk = I
	hl = p
	hm = l
	hn = i
	ho = k
	hp = g
	goto dy
eX:
	cz = 0
	al = r
	am = b
	an = jn
	ao = j
	ap = J
	aq = c
	ar = 339
	as = f
	at = cz
	au = cz
	av = cz
	aw = cz
	ax = bL
	ay = by
	az = A
	aA = cy
	aB = e
	aC = D
	aD = u
	aE = t
	aF = B
	aG = d
	aH = q
	aI = p
	aJ = l
	aK = i
	aL = k
	aM = g
	aN = cz
	aO = cz
	aP = H
	aQ = I
	goto c
q:
	pi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < pi {
		goto bX
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = pj
	if pj != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bX:
	EZ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if EZ == 0 {
		goto eY
	}
	bK = m.Env.PyList_New(m, int32(1))
	a = m.M
	if bK != 0 {
		goto eZ
	}
	ct = 0
	ml = ct
	mm = r
	mn = b
	mo = ct
	mp = j
	mq = c
	mr = 345
	ms = f
	mt = ct
	mu = ct
	mv = ct
	mw = ct
	mx = aY
	my = bw
	mz = A
	mA = N
	mB = e
	mC = D
	mD = u
	mE = t
	mF = B
	mG = d
	mH = q
	mI = p
	mJ = l
	mK = i
	mL = k
	mM = g
	mN = H
	mO = I
	goto ac
eB:
	ij = m.T0[ie].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ij
	if ij != 0 {
		pJ = ij
		goto eD
	}
	ph = m.Env.PyErr_Occurred(m)
	a = m.M
	if ph == 0 {
		goto q
	}
	EW = m.G27
	EX = *(*int32)(unsafe.Add(a, uint32(EW)))
	EY = Fn2999(m, ph, EX)
	a = m.M
	if EY != 0 {
		goto e0
	}
	bJ = 0
	al = r
	am = b
	an = bJ
	ao = j
	ap = J
	aq = c
	ar = 300
	as = f
	at = bJ
	au = bJ
	av = bJ
	aw = bJ
	ax = aY
	ay = bw
	az = A
	aA = N
	aB = e
	aC = D
	aD = u
	aE = t
	aF = B
	aG = d
	aH = q
	aI = p
	aJ = l
	aK = i
	aL = k
	aM = g
	aN = bJ
	aO = bJ
	aP = H
	aQ = I
	goto c
bD:
	*(*int32)(unsafe.Add(a, uint32(ii))) = pg + 1
	ey = ii
	goto bE
eC:
	if pd <= cX {
		goto q
	}
	ih = *(*int32)(unsafe.Add(a, uint32(J+16+cX<<2)))
	pf = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < pf {
		ey = ih
		goto bE
	}
	ii = ih
	pg = pf
	goto bD
e0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
bY:
	ab = pD
	a8 = r
	ac = b
	ad = pE
	a9 = j
	ba = c
	bb = 346
	bc = f
	ae = pF
	af = pG
	ag = pH
	ah = pI
	bd = aY
	be = bw
	bf = A
	bg = N
	bh = e
	bi = D
	bj = u
	bk = t
	bl = B
	bm = d
	bn = q
	bo = H
	bp = I
	bq = ik
	br = l
	bs = i
	bt = k
	bu = g
	goto d
bZ:
	c0 = 0
	pD = pC
	pE = c0
	pF = c0
	pG = c0
	pH = c0
	pI = c0
	goto bY
eY:
	pB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < pB {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = pB + 1
e1:
	dU = r
	dV = b
	dW = r
	dX = j
	dY = c
	dZ = f
	d0 = aY
	d1 = bw
	d2 = A
	d3 = N
	d4 = e
	d5 = D
	d6 = u
	d7 = t
	d8 = B
	d9 = d
	ea = q
	eb = H
	ec = I
	ed = p
	ee = l
	ef = i
	eg = k
	eh = g
	goto G
eZ:
	pk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < pk {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = pk + 1
e2:
	E0 = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	*(*int32)(unsafe.Add(a, uint32(E0))) = r
	pl = m.Env.PyNumber_Add(m, bK, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = pl
	if pl == 0 {
		AP = j
		AQ = r
		AR = bK
		AS = 345
		AT = aY
		AU = bw
		AV = A
		AW = N
		AX = e
		AY = D
		AZ = u
		A0 = t
		A1 = B
		A2 = d
		A3 = q
		A4 = p
		A5 = l
		A6 = i
		A7 = k
		A8 = g
		A9 = 0
		Ba = H
		Bb = I
		goto aV
	}
	pm = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < pm {
		goto b0
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = pn
	if pn != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
b0:
	ik = *(*int32)(unsafe.Add(a, uint32(b)+100))
	po = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < po {
		goto b1
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = pp
	if pp != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
b1:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ez
	E1 = m.G1
	E2 = *(*int32)(unsafe.Add(a, uint32(E1)+uint32(_consts[310])))
	bx = Fn2995(m, E2)
	a = m.M
	if bx == ez {
		pC = ez
		goto bZ
	}
	E3 = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(E3)+uint32(_consts[311])))
	E4 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	pr = *(*int32)(unsafe.Add(a, uint32(E4)+72))
	if pr == 0 {
		goto e3
	}
	E5 = m.T0[pr].(func(*base.Module, int32, int32) int32)(m, bx, pq)
	a = m.M
	il = E5
e4:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = il
	if il != 0 {
		goto e5
	}
	eA = 0
	pD = ez
	pE = eA
	pF = eA
	pG = eA
	pH = eA
	pI = bx
	goto bY
e3:
	E6 = m.Env.PyObject_GetAttr(m, bx, pq)
	a = m.M
	il = E6
	goto e4
e5:
	ps = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ps {
		goto b2
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = pt
	if pt != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
b2:
	im = *(*int32)(unsafe.Add(a, uint32(b)+104))
	E7 = *(*int32)(unsafe.Add(a, uint32(im)+4))
	E8 = m.G22
	if E7 != E8 {
		cZ = 0
		eB = -2147483647
		eC = R
		goto ar
	}
	in = *(*int32)(unsafe.Add(a, uint32(im)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(im)+12))
	pu = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < pu {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = pu + 1
e6:
	pv = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < pv {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(in))) = pv + 1
e7:
	io = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = in
	ip = 2
	iq = b + 64
	pw = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < pw {
		cZ = cY
		eB = ip
		eC = iq
		goto ar
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(io))) = px
	if px != 0 {
		cZ = cY
		eB = ip
		eC = iq
		goto ar
	}
	m.Env.X_Py_Dealloc(m, io)
	a = m.M
	cZ = cY
	eB = ip
	eC = iq
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ik
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cZ
	E9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fa = Fn2997(m, E9, eC, eB, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Fa
	Fn2984(m, cZ)
	a = m.M
	ir = *(*int32)(unsafe.Add(a, uint32(b)+104))
	py = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < py {
		goto b3
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(ir))) = pz
	if pz != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, ir)
	a = m.M
b3:
	is = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = is
	pA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if pA == is {
		pC = is
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	dU = r
	dV = b
	dW = pA
	dX = j
	dY = c
	dZ = f
	d0 = aY
	d1 = bw
	d2 = A
	d3 = N
	d4 = e
	d5 = D
	d6 = u
	d7 = t
	d8 = B
	d9 = d
	ea = q
	eb = H
	ec = I
	ed = ik
	ee = l
	ef = i
	eg = k
	eh = g
	goto G
as:
	goto eX
t:
	*(*int32)(unsafe.Add(a, uint32(eV))) = 0
	r = eW
	aY = bL
	bw = by
	N = eX
	e = eY
	goto eA
b4:
	eV = rX
	eW = rY
	eX = rZ
	eY = rW
	goto t
b5:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	rW = rS
	rX = rT
	rY = rU
	rZ = rV
	goto b4
e8:
	rQ = qx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = rQ
	rR = b + 104
	if rQ != 0 {
		eV = rR
		eW = eL
		eX = N
		eY = bM
		goto t
	}
	rS = bM
	rT = rR
	rU = eL
	rV = N
	goto b5
eI:
	iU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = iU
	qy = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < qy {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(iU))) = qy + 1
e9:
	F5 = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(F5)+uint32(_consts[312])))
	F6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	qA = *(*int32)(unsafe.Add(a, uint32(F6)+72))
	if qA == 0 {
		goto fa
	}
	F7 = m.T0[qA].(func(*base.Module, int32, int32) int32)(m, f, qz)
	a = m.M
	iV = F7
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = iV
	qB = 310
	if iV == 0 {
		v = T
		w = qB
		x = e
		goto a
	}
	F9 = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(F9)+uint32(_consts[313])))
	Ga = *(*int32)(unsafe.Add(a, uint32(f)+4))
	qD = *(*int32)(unsafe.Add(a, uint32(Ga)+72))
	if qD == 0 {
		goto fc
	}
	Gb = m.T0[qD].(func(*base.Module, int32, int32) int32)(m, f, qC)
	a = m.M
	iW = Gb
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iW
	if iW == 0 {
		v = T
		w = qB
		x = e
		goto a
	}
	Gd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Ge = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Gf = m.Env.PyObject_IsInstance(m, Gd, Ge)
	a = m.M
	if Gf != 0 {
		goto fe
	}
	Gg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Gh = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Gi = m.Env.PyObject_IsInstance(m, Gg, Gh)
	a = m.M
	iX = *(*int32)(unsafe.Add(a, uint32(b)+100))
	qE = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < qE {
		goto b6
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(iX))) = qF
	if qF != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, iX)
	a = m.M
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	iY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	qG = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < qG {
		goto b7
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(iY))) = qH
	if qH != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, iY)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	qI = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < qI {
		goto b8
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(iZ))) = qJ
	if qJ != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if Gi != 0 {
		goto b9
	}
	Gj = m.G5
	qK = *(*int32)(unsafe.Add(a, uint32(Gj)))
	if 1073741823 < qK {
		goto ff
	}
	Gk = m.G5
	*(*int32)(unsafe.Add(a, uint32(Gk))) = qK + 1
ff:
	qL = *(*int32)(unsafe.Add(a, uint32(J)))
	Gl = m.G5
	if qL <= 1073741823 {
		goto fg
	}
	js = Gl
	goto aq
eJ:
	Fq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = iF
	Fn2984(m, Fq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	pY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < pY {
		pZ = g
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = pY + 1
	Fr = *(*int32)(unsafe.Add(a, uint32(b)+100))
	pZ = Fr
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pZ
	Fs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Fs
	eG = 0
	Ft = m.G1
	Fu = *(*int32)(unsafe.Add(a, uint32(Ft)+uint32(_consts[314])))
	Fv = m.Env.PyObject_VectorcallMethod(m, Fu, b+64, int32(-2147483646), eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Fv
	Fw = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn2984(m, Fw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eG
	bM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bM == 0 {
		v = eG
		w = 303
		x = e
		goto a
	}
	Fn2984(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	Fx = m.G5
	if bM != Fx {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iG = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	Fy = m.G25
	if iG != Fy {
		goto fj
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if p0 < 1073741824 {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bz
	sd = bz
	goto bS
fi:
	FM = m.G1
	FN = *(*int32)(unsafe.Add(a, uint32(FM)+uint32(_consts[310])))
	c2 = Fn2995(m, FN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c2
	if c2 == 0 {
		goto bW
	}
	FO = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(FO)+uint32(_consts[315])))
	FP = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	p2 = *(*int32)(unsafe.Add(a, uint32(FP)+72))
	if p2 == 0 {
		goto fl
	}
	FQ = m.T0[p2].(func(*base.Module, int32, int32) int32)(m, c2, p1)
	a = m.M
	iH = FQ
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = iH
	if iH == 0 {
		goto bW
	}
	iI = *(*int32)(unsafe.Add(a, uint32(b)+100))
	p3 = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < p3 {
		goto ca
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(iI))) = p4
	if p4 != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, iI)
	a = m.M
ca:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eH
	c3 = 307
	FS = m.G1
	FT = *(*int32)(unsafe.Add(a, uint32(FS)+uint32(_consts[316])))
	ak = Fn2995(m, FT)
	a = m.M
	if ak != 0 {
		goto fn
	}
	c4 = 0
	eZ = c4
	e0 = c3
	e1 = c4
	e2 = c4
	e3 = c4
	e4 = eH
	e5 = c4
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cu
	FL = m.G5
	if cu != 0 {
		sd = cu
		goto bS
	}
	v = 0
	w = 305
	x = FL
	goto a
fj:
	FA = m.G24
	if iG != FA {
		goto fo
	}
	FB = m.G24
	FC = *(*int32)(unsafe.Add(a, uint32(FB)+44))
	FD = m.T0[FC].(func(*base.Module, int32) int32)(m, bz)
	a = m.M
	cu = FD
	goto u
fk:
	*(*int32)(unsafe.Add(a, uint32(bz))) = p0 + 1
	Fz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cu = Fz
	goto u
fo:
	FE = m.G23
	if iG == FE {
		FF = m.G23
		FG = *(*int32)(unsafe.Add(a, uint32(FF)+44))
		FH = m.T0[FG].(func(*base.Module, int32) int32)(m, bz)
		a = m.M
		cu = FH
		goto u
	}
	FI = m.G1
	FJ = *(*int32)(unsafe.Add(a, uint32(FI)+uint32(_consts[306])))
	FK = m.Env.PyObject_Format(m, bz, FJ)
	a = m.M
	cu = FK
	goto u
fl:
	FR = m.Env.PyObject_GetAttr(m, c2, p1)
	a = m.M
	iH = FR
	goto fm
fn:
	bA = m.Env.PyDict_New(m)
	a = m.M
	if bA == 0 {
		eI = 0
		eZ = eI
		e0 = c3
		e1 = eI
		e2 = eI
		e3 = ak
		e4 = eH
		e5 = eI
		goto s
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p5 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < p5 {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = p5 + 1
fp:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p6 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < p6 {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = p6 + 1
fq:
	cv = Fn3117(m, bN, bO)
	a = m.M
	if cv == 0 {
		eZ = bO
		e0 = c3
		e1 = bN
		e2 = bA
		e3 = ak
		e4 = eH
		e5 = 0
		goto s
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < p7 {
		goto cb
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = p8
	if p8 != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
cb:
	p9 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < p9 {
		goto cc
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = qa
	if qa != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
cc:
	qb = 0
	FU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	FV = m.Env.PyDict_SetItem(m, bA, FU, cv)
	a = m.M
	if !(qb <= FV) {
		r7 = 0
		r8 = c3
		r9 = qb
		sa = bA
		sb = ak
		sc = cv
		goto bT
	}
	qc = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < qc {
		goto cd
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = qd
	if qd != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
cd:
	FW = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	FX = m.G22
	if FW == FX {
		goto fr
	}
	iL = 0
	qi = -2147483646
	c5 = ak
	qj = R
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iL
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bA
	FY = Fn2997(m, c5, qj, qi, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = FY
	Fn2984(m, iL)
	a = m.M
	qk = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < qk {
		goto ce
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = ql
	if ql != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
ce:
	qm = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < qm {
		goto cf
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = qn
	if qn != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
cf:
	FZ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if FZ != 0 {
		goto ft
	}
	r0 = 0
	r1 = c3
	goto bV
fr:
	iJ = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	iK = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	qe = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < qe {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(iK))) = qe + 1
fu:
	qf = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < qf {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(iJ))) = qf + 1
fv:
	qg = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < qg {
		goto cg
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = qh
	if qh != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
cg:
	iL = iK
	qi = 3
	c5 = iJ
	qj = b + 64
	goto fs
ft:
	iM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	F0 = *(*int32)(unsafe.Add(a, uint32(iM)+4))
	F1 = m.G22
	if F0 == F1 {
		goto fw
	}
	c7 = 0
	eJ = -2147483646
	eK = R
at:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	F2 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F2
	F3 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	F4 = Fn2997(m, F3, eK, eJ, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F4
	Fn2984(m, c7)
	a = m.M
	iR = *(*int32)(unsafe.Add(a, uint32(b)+100))
	qs = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < qs {
		goto ch
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(iR))) = qt
	if qt != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, iR)
	a = m.M
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	iS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	qu = *(*int32)(unsafe.Add(a, uint32(iS)))
	if 1073741823 < qu {
		goto ci
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(iS))) = qv
	if qv != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, iS)
	a = m.M
ci:
	qw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = qw
	eL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if eL != 0 {
		goto fx
	}
	iT = 0
	r2 = iT
	r3 = 306
	r4 = iT
	r5 = qw
	r6 = iT
	goto bU
fw:
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(iM)+12))
	qo = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < qo {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = qo + 1
fy:
	qp = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < qp {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(iN))) = qp + 1
fz:
	iO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = iN
	iP = 3
	iQ = b + 64
	qq = *(*int32)(unsafe.Add(a, uint32(iO)))
	if 1073741823 < qq {
		c7 = c6
		eJ = iP
		eK = iQ
		goto at
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(iO))) = qr
	if qr != 0 {
		c7 = c6
		eJ = iP
		eK = iQ
		goto at
	}
	m.Env.X_Py_Dealloc(m, iO)
	a = m.M
	c7 = c6
	eJ = iP
	eK = iQ
	goto at
fx:
	qx = *(*int32)(unsafe.Add(a, uint32(r)))
	if qx <= 1073741823 {
		goto e8
	}
	rW = bM
	rX = b + 104
	rY = eL
	rZ = N
	goto b4
fa:
	F8 = m.Env.PyObject_GetAttr(m, f, qz)
	a = m.M
	iV = F8
	goto fb
fc:
	Gc = m.Env.PyObject_GetAttr(m, f, qC)
	a = m.M
	iW = Gc
	goto fd
fg:
	rP = qL + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = rP
	Hv = m.G5
	if rP != 0 {
		js = Hv
		goto aq
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	Hw = m.G5
	js = Hw
	goto aq
b9:
	Gm = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(Gm)+uint32(_consts[317])))
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Gn = *(*int32)(unsafe.Add(a, uint32(i3)+4))
	qT = *(*int32)(unsafe.Add(a, uint32(Gn)+72))
	if qT == 0 {
		goto fA
	}
	Go = m.T0[qT].(func(*base.Module, int32, int32) int32)(m, i3, qS)
	a = m.M
	eM = Go
fB:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eM
	bP = 311
	if eM == 0 {
		v = T
		w = bP
		x = e
		goto a
	}
	Gq = m.G1
	Gr = *(*int32)(unsafe.Add(a, uint32(Gq)+uint32(_consts[318])))
	qU = m.Env.PyObject_HasAttrWithError(m, eM, Gr)
	a = m.M
	if qU == -1 {
		v = T
		w = bP
		x = e
		goto a
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	qV = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < qV {
		goto cj
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(i4))) = qW
	if qW != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, i4)
	a = m.M
cj:
	qX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = qX
	if qU == qX {
		goto fC
	}
	Gs = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(Gs)+uint32(_consts[317])))
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Gt = *(*int32)(unsafe.Add(a, uint32(i5)+4))
	qZ = *(*int32)(unsafe.Add(a, uint32(Gt)+72))
	if qZ == 0 {
		goto fD
	}
	Gu = m.T0[qZ].(func(*base.Module, int32, int32) int32)(m, i5, qY)
	a = m.M
	cw = Gu
fE:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cw
	if cw == 0 {
		v = T
		w = bP
		x = e
		goto a
	}
	Gw = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(Gw)+uint32(_consts[318])))
	Gx = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	q1 = *(*int32)(unsafe.Add(a, uint32(Gx)+72))
	if q1 == 0 {
		goto fF
	}
	Gy = m.T0[q1].(func(*base.Module, int32, int32) int32)(m, cw, q0)
	a = m.M
	i6 = Gy
fG:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i6
	if i6 == 0 {
		v = T
		w = bP
		x = e
		goto a
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	q2 = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < q2 {
		goto ck
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(i7))) = q3
	if q3 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	GA = m.G1
	GB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eN = m.Env.PyObject_Repr(m, GB)
	a = m.M
	if eN != 0 {
		goto fH
	}
	q4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q4
	v = q4
	w = bP
	x = e
	goto a
fe:
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	qM = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < qM {
		goto cl
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(i0))) = qN
	if qN != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, i0)
	a = m.M
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	qO = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < qO {
		goto cm
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(i1))) = qP
	if qP != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, i1)
	a = m.M
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	qQ = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < qQ {
		goto cn
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(i2))) = qR
	if qR != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto b9
fA:
	Gp = m.Env.PyObject_GetAttr(m, i3, qS)
	a = m.M
	eM = Gp
	goto fB
au:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eO
	GL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eO
	Fn2984(m, GL)
	a = m.M
	jc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jc
	re = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < re {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(jc))) = re + 1
fI:
	GM = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(GM)+uint32(_consts[312])))
	GN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	rg = *(*int32)(unsafe.Add(a, uint32(GN)+72))
	if rg == 0 {
		goto fJ
	}
	GO = m.T0[rg].(func(*base.Module, int32, int32) int32)(m, f, rf)
	a = m.M
	eP = GO
fK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eP
	rh = 317
	if eP == 0 {
		v = T
		w = rh
		x = e
		goto a
	}
	GQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ri = m.Env.PyObject_IsInstance(m, GQ, eP)
	a = m.M
	if ri == -1 {
		v = T
		w = rh
		x = e
		goto a
	}
	jd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	rj = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < rj {
		goto co
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(jd))) = rk
	if rk != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, jd)
	a = m.M
co:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	je = *(*int32)(unsafe.Add(a, uint32(b)+100))
	rl = *(*int32)(unsafe.Add(a, uint32(je)))
	if 1073741823 < rl {
		goto cp
	}
	rm = rl + -1
	*(*int32)(unsafe.Add(a, uint32(je))) = rm
	if rm != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, je)
	a = m.M
cp:
	rn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = rn
	cx = m.Env.PyDict_New(m)
	a = m.M
	if ri == rn {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cx
	eQ = 319
	if cx == 0 {
		v = T
		w = eQ
		x = e
		goto a
	}
	ro = 0
	rp = m.G1
	GR = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[319])))
	GS = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[320])))
	GT = m.Env.PyDict_SetItem(m, cx, GR, GS)
	a = m.M
	if GT < ro {
		v = ro
		w = eQ
		x = e
		goto a
	}
	rq = m.G1
	jf = 0
	GU = *(*int32)(unsafe.Add(a, uint32(b)+100))
	GV = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[321])))
	GW = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[320])))
	GX = m.Env.PyDict_SetItem(m, GU, GV, GW)
	a = m.M
	if GX < jf {
		v = jf
		w = eQ
		x = e
		goto a
	}
	c8 = m.G1
	GY = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[322])))
	GZ = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[323])))
	G2 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[290])))
	G3 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[324])))
	jg = Fn3000(m, c8+686052, GY, c, GZ, G2, G3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jg
	if jg == 0 {
		v = jf
		w = eQ
		x = e
		goto a
	}
	jh = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(jg)+76)) = jh
	rr = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < rr {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(jh))) = rr + 1
	ji = *(*int32)(unsafe.Add(a, uint32(b)+100))
	rs = *(*int32)(unsafe.Add(a, uint32(ji)))
	if 1073741823 < rs {
		goto av
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(ji))) = rt
	if rt != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ji)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	G7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn2984(m, N)
	a = m.M
	cy = G7
fM:
	jn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jn
	Hk = m.G1
	Hl = *(*int32)(unsafe.Add(a, uint32(Hk)+uint32(_consts[310])))
	da = Fn2995(m, Hl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = da
	if da == jn {
		goto as
	}
	Hm = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(Hm)+uint32(_consts[315])))
	Hn = *(*int32)(unsafe.Add(a, uint32(da)+4))
	rC = *(*int32)(unsafe.Add(a, uint32(Hn)+72))
	if rC == 0 {
		goto fN
	}
	Ho = m.T0[rC].(func(*base.Module, int32, int32) int32)(m, da, rB)
	a = m.M
	aZ = Ho
fO:
	if aZ == 0 {
		goto as
	}
	jo = *(*int32)(unsafe.Add(a, uint32(b)+88))
	rD = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < rD {
		goto cq
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(jo))) = rE
	if rE != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, jo)
	a = m.M
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	Hq = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	Hr = m.G22
	if Hq == Hr {
		goto fP
	}
	bQ = aZ
	eS = -2147483646
	eT = R
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cy
	Hs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Hs
	rJ = 0
	Ht = Fn2997(m, bQ, eT, eS, rJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Ht
	Hu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn2984(m, Hu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = rJ
	rK = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < rK {
		goto cr
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = rL
	if rL != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
cr:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if eU == 0 {
		goto as
	}
	rM = *(*int32)(unsafe.Add(a, uint32(r)))
	if rM <= 1073741823 {
		goto fQ
	}
	eV = b + 100
	eW = eU
	eX = cy
	eY = e
	goto t
fC:
	GI = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(GI)+uint32(_consts[325])))
	rd = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < rd {
		eO = jb
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(jb))) = rd + 1
	GJ = m.G1
	GK = *(*int32)(unsafe.Add(a, uint32(GJ)+uint32(_consts[325])))
	eO = GK
	goto au
fD:
	Gv = m.Env.PyObject_GetAttr(m, i5, qY)
	a = m.M
	cw = Gv
	goto fE
fF:
	Gz = m.Env.PyObject_GetAttr(m, cw, q0)
	a = m.M
	i6 = Gz
	goto fG
fH:
	GC = *(*int32)(unsafe.Add(a, uint32(GA)+uint32(_consts[306])))
	GD = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	GE = m.G25
	if GD != GE {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eN
fS:
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	q6 = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < q6 {
		goto cs
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(i8))) = q7
	if q7 != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, i8)
	a = m.M
cs:
	q8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q8
	GF = m.G1
	GG = *(*int32)(unsafe.Add(a, uint32(GF)+uint32(_consts[326])))
	q9 = Fn3119(m, b+88, GG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q9
	if q9 != 0 {
		goto fT
	}
	i9 = 0
	sw = i9
	sx = bP
	sy = i9
	sz = q8
	sA = e
	sB = i9
	goto eM
fR:
	q5 = Fn3118(m, eN, GC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q5
	if q5 == 0 {
		v = T
		w = bP
		x = e
		goto a
	}
	goto fS
fT:
	ja = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ra = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < ra {
		goto ct
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(ja))) = rb
	if rb != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, ja)
	a = m.M
ct:
	rc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = rc
	GH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = rc
	eO = GH
	goto au
fJ:
	GP = m.Env.PyObject_GetAttr(m, f, rf)
	a = m.M
	eP = GP
	goto fK
fL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cx
	eR = 330
	if cx == 0 {
		v = T
		w = eR
		x = e
		goto a
	}
	ru = 0
	rv = m.G1
	G8 = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[319])))
	G9 = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[320])))
	Ha = m.Env.PyDict_SetItem(m, cx, G8, G9)
	a = m.M
	if Ha < ru {
		v = ru
		w = eR
		x = e
		goto a
	}
	rw = m.G1
	jj = 0
	Hb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Hc = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[321])))
	Hd = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[320])))
	He = m.Env.PyDict_SetItem(m, Hb, Hc, Hd)
	a = m.M
	if He < jj {
		v = jj
		w = eR
		x = e
		goto a
	}
	c9 = m.G1
	Hf = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[322])))
	Hg = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[323])))
	Hh = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[290])))
	Hi = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[327])))
	jk = Fn3000(m, c9+686068, Hf, c, Hg, Hh, Hi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jk
	if jk == 0 {
		v = jj
		w = eR
		x = e
		goto a
	}
	jl = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(jk)+76)) = jl
	rx = *(*int32)(unsafe.Add(a, uint32(jl)))
	if 1073741823 < rx {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(jl))) = rx + 1
	jm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ry = *(*int32)(unsafe.Add(a, uint32(jm)))
	if 1073741823 < ry {
		goto ax
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(jm))) = rz
	if rz != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, jm)
	a = m.M
ax:
	rA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = rA
	Hj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn2984(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = rA
	cy = Hj
	goto fM
fN:
	Hp = m.Env.PyObject_GetAttr(m, da, rB)
	a = m.M
	aZ = Hp
	goto fO
fP:
	jp = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jp
	db = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	rF = *(*int32)(unsafe.Add(a, uint32(jp)))
	if 1073741823 < rF {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(jp))) = rF + 1
fU:
	rG = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < rG {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = rG + 1
fV:
	jq = 3
	jr = b + 64
	rH = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < rH {
		bQ = db
		eS = jq
		eT = jr
		goto aw
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = rI
	if rI != 0 {
		bQ = db
		eS = jq
		eT = jr
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	bQ = db
	eS = jq
	eT = jr
	goto aw
fQ:
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = rN
	rO = b + 100
	if rN == 0 {
		rS = e
		rT = rO
		rU = eU
		rV = cy
		goto b5
	}
	eV = rO
	eW = eU
	eX = cy
	eY = e
	goto t
eW:
	jv = *(*int32)(unsafe.Add(a, uint32(b)+88))
	se = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < se {
		goto cu
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(jv))) = sf
	if sf != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, jv)
	a = m.M
cu:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e6
	HA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = HA
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dc
	HB = m.G26
	HC = *(*int32)(unsafe.Add(a, uint32(HB)))
	HD = Fn2997(m, HC, b+68, -2147483647, e6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = HD
	HE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn2984(m, HE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e6
	sg = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < sg {
		goto cv
	}
	sh = sg + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = sh
	if sh != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
cv:
	si = *(*int32)(unsafe.Add(a, uint32(b)+104))
	HF = m.G5
	if si == 0 {
		sj = 0
		sr = sj
		ss = ju
		st = e6
		su = HF
		sv = sj
		goto eL
	}
	jw = 0
	Fn3041(m, si, jw, jw)
	a = m.M
	jx = *(*int32)(unsafe.Add(a, uint32(b)+104))
	sk = *(*int32)(unsafe.Add(a, uint32(jx)))
	if 1073741823 < sk {
		goto cw
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(jx))) = sl
	if sl != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, jx)
	a = m.M
cw:
	sm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = sm
	HG = m.G5
	sn = sm
	so = ju
	sp = HG
	sq = jw
	goto eK
ev:
	sF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if sE != 1 {
		goto es
	}
	sG = 0
	sH = 227
	HI = m.G1
	HJ = *(*int32)(unsafe.Add(a, uint32(HI)+uint32(_consts[328])))
	sI = Fn3116(m, sF, HJ)
	a = m.M
	if sI < sG {
		k8 = sH
		k9 = sG
		la = d
		goto ak
	}
	if sI == 0 {
		goto cx
	}
	HK = m.G1
	sJ = 0
	HL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	HM = *(*int32)(unsafe.Add(a, uint32(HK)+uint32(_consts[329])))
	sK = Fn3116(m, HL, HM)
	a = m.M
	if sJ <= sK {
		goto fW
	}
	dd = 0
	ld = dd
	le = sH
	lf = dd
	lg = dd
	lh = sJ
	li = dd
	lj = d
	lk = dd
	goto aj
cx:
	sM = 0
	HQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	HR = m.Env.PyObject_SetItem(m, h, HQ, L)
	a = m.M
	if sM <= HR {
		H = aj
		I = L
		goto bc
	}
	goto eu
fW:
	if sK == 0 {
		goto cx
	}
	sL = 0
	HN = m.G1
	HO = *(*int32)(unsafe.Add(a, uint32(HN)+uint32(_consts[330])))
	HP = m.Env.PyObject_SetItem(m, h, HO, L)
	a = m.M
	if sL <= HP {
		H = aj
		I = L
		goto bc
	}
	O = 228
	P = d
	Q = sL
	goto b
et:
	if sN == 0 {
		goto fX
	}
	de = 236
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		O = de
		P = d
		Q = jA
		goto b
	}
	sO = 0
	sP = m.G1
	HS = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[331])))
	HT = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[320])))
	HU = m.Env.PyDict_SetItem(m, X, HS, HT)
	a = m.M
	if HU < sO {
		bZ = de
		b0 = sO
		b1 = X
		goto e
	}
	sQ = 0
	sR = m.G1
	HV = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[332])))
	HW = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[333])))
	HX = m.Env.PyDict_SetItem(m, X, HV, HW)
	a = m.M
	if HX < sQ {
		bZ = de
		b0 = sQ
		b1 = X
		goto e
	}
	jB = 0
	sS = m.G1
	HY = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[321])))
	HZ = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[320])))
	H0 = m.Env.PyDict_SetItem(m, X, HY, HZ)
	a = m.M
	if H0 < jB {
		bZ = de
		b0 = jB
		b1 = X
		goto e
	}
	df = m.G1
	H1 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[334])))
	H2 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[323])))
	H3 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[290])))
	H4 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[335])))
	jC = Fn3000(m, df+686036, H1, c, H2, H3, H4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jC
	if jC == 0 {
		bZ = de
		b0 = jB
		b1 = X
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(jC)+76)) = X
	dg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dg {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dg + 1
	if dg == 1073741823 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dg
	if dg != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ay:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn2984(m, q)
	a = m.M
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e7
	H5 = m.G1
	H6 = *(*int32)(unsafe.Add(a, uint32(H5)+uint32(_consts[310])))
	bB = Fn2995(m, H6)
	a = m.M
	if bB != 0 {
		goto fY
	}
	sX = 255
fZ:
	jE = 0
	s3 = jE
	s4 = sX
	s5 = jE
	s6 = jE
f0:
	fN = s3
	fO = s4
	fP = s5
	fQ = 0
	fR = e7
	fS = s6
	goto o
cy:
	goto er
az:
	*(*int32)(unsafe.Add(a, uint32(ku))) = 0
	h = kv
	q = kw
	hS = aj
	hT = L
	goto bb
cz:
	ku = vD
	kv = vE
	kw = vF
	goto az
cA:
	m.Env.X_Py_Dealloc(m, vB)
	a = m.M
	vD = vz
	vE = vA
	vF = vC
	goto cz
f1:
	JM = m.G1
	ff = 0
	JN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	JO = *(*int32)(unsafe.Add(a, uint32(JM)+uint32(_consts[336])))
	u0 = Fn3116(m, JN, JO)
	a = m.M
	if ff <= u0 {
		goto f2
	}
	O = 290
	P = d
	Q = ff
	goto b
f3:
	uY = tB + -1
	*(*int32)(unsafe.Add(a, uint32(jS))) = uY
	uZ = b + 100
	if uY != 0 {
		ku = uZ
		kv = h
		kw = dh
		goto az
	}
	vz = uZ
	vA = h
	vB = jS
	vC = dh
	goto cA
fX:
	jT = 0
	Iw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	tC = m.Env.PySequence_Contains(m, g, Iw)
	a = m.M
	if jT <= tC {
		goto f4
	}
	O = 259
	P = d
	Q = jT
	goto b
f5:
	jG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s7 = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < s7 {
		s8 = jG
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(jG))) = s7 + 1
	Ih = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s8 = Ih
f6:
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = s8
	Ii = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	Ij = m.G22
	if Ii == Ij {
		goto f7
	}
	td = -2147483648
	cB = aT
	e9 = 0
	te = R
f8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e9
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	tf = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < tf {
		jJ = aU
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = tf + 1
	Ik = *(*int32)(unsafe.Add(a, uint32(b)+88))
	jJ = Ik
f9:
	Il = *(*int32)(unsafe.Add(a, uint32(jJ)+16))
	Im = *(*int32)(unsafe.Add(a, uint32(Il)+4))
	In = int32(*(*uint8)(unsafe.Add(a, uint32(Im)+87)))
	if In&16 != 0 {
		goto ga
	}
	Io = m.G1
	Ip = m.G13
	Iq = *(*int32)(unsafe.Add(a, uint32(Ip)))
	m.Env.PyErr_SetString(m, Iq, Io+16788)
	a = m.M
	tm = cB
	tn = aU
	to = e9
gb:
	tp = 0
	fN = tp
	fO = e8
	fP = tm
	fQ = tn
	fR = to
	fS = tp
	goto o
gc:
	Id = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(Id)+uint32(_consts[337])))
	Ie = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	sZ = *(*int32)(unsafe.Add(a, uint32(Ie)+72))
	if sZ == 0 {
		goto gd
	}
	If = m.T0[sZ].(func(*base.Module, int32, int32) int32)(m, bC, sY)
	a = m.M
	aT = If
ge:
	if aT != 0 {
		goto gf
	}
	jF = 0
	fN = jF
	fO = e8
	fP = jF
	fQ = bC
	fR = e7
	fS = jF
	goto o
fY:
	H7 = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(H7)+uint32(_consts[338])))
	H8 = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	sU = *(*int32)(unsafe.Add(a, uint32(H8)+72))
	if sU == 0 {
		goto gg
	}
	H9 = m.T0[sU].(func(*base.Module, int32, int32) int32)(m, bB, sT)
	a = m.M
	jD = H9
gh:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jD
	if jD != 0 {
		goto gi
	}
	di = 0
	y5 = di
	y6 = 255
	y7 = di
	y8 = di
	y9 = e7
	za = di
	zb = bB
	zc = di
	goto bj
gg:
	Ia = m.Env.PyObject_GetAttr(m, bB, sT)
	a = m.M
	jD = Ia
	goto gh
gi:
	sV = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < sV {
		goto cB
	}
	sW = sV + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = sW
	if sW != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
cB:
	e8 = 256
	Ib = m.G1
	Ic = *(*int32)(unsafe.Add(a, uint32(Ib)+uint32(_consts[310])))
	bC = Fn2995(m, Ic)
	a = m.M
	if bC != 0 {
		goto gc
	}
	sX = e8
	goto fZ
gd:
	Ig = m.Env.PyObject_GetAttr(m, bC, sY)
	a = m.M
	aT = Ig
	goto ge
gf:
	s0 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < s0 {
		goto cC
	}
	s1 = s0 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = s1
	if s1 != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
cC:
	aU = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if aU != 0 {
		goto f5
	}
	s2 = 0
	s3 = s2
	s4 = e8
	s5 = aT
	s6 = s2
	goto f0
f7:
	jH = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	jI = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	s9 = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < s9 {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(jI))) = s9 + 1
gj:
	ta = *(*int32)(unsafe.Add(a, uint32(jH)))
	if 1073741823 < ta {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(jH))) = ta + 1
gk:
	tb = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < tb {
		goto cD
	}
	tc = tb + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = tc
	if tc != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
cD:
	td = 1
	cB = jH
	e9 = jI
	te = b + 64
	goto f8
gl:
	jM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Ir = *(*int32)(unsafe.Add(a, uint32(jM)+4))
	Is = m.G22
	if Ir == Is {
		goto gm
	}
	dl = 0
	fa = R
	fb = -2147483646
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dj
	It = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Iu = Fn2997(m, It, fa, fb, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Iu
	Fn2984(m, dl)
	a = m.M
	tu = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < tu {
		goto cE
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = tv
	if tv != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
cE:
	jR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	tw = *(*int32)(unsafe.Add(a, uint32(jR)))
	if 1073741823 < tw {
		goto cF
	}
	tx = tw + -1
	*(*int32)(unsafe.Add(a, uint32(jR))) = tx
	if tx != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, jR)
	a = m.M
cF:
	ty = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ty
	tz = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if tz != 0 {
		goto gn
	}
	tA = 255
gp:
	fc = 0
	fN = fc
	fO = tA
	fP = fc
	fQ = fc
	fR = fc
	fS = ty
	goto o
ga:
	dj = m.Env.PyObject_Vectorcall(m, cB, te, td, jJ)
	a = m.M
	Fn2984(m, e9)
	a = m.M
	tg = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < tg {
		goto cG
	}
	th = tg + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = th
	if th != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
cG:
	jK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ti = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < ti {
		goto cH
	}
	tj = ti + -1
	*(*int32)(unsafe.Add(a, uint32(jK))) = tj
	if tj != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, jK)
	a = m.M
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	tk = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < tk {
		goto cI
	}
	tl = tk + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = tl
	if tl != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
cI:
	if dj != 0 {
		goto gl
	}
	jL = 0
	tm = jL
	tn = jL
	to = jL
	goto gb
gm:
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(jM)+12))
	tq = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < tq {
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = tq + 1
gq:
	tr = *(*int32)(unsafe.Add(a, uint32(jN)))
	if 1073741823 < tr {
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(jN))) = tr + 1
gr:
	jO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jN
	jP = 3
	jQ = b + 64
	ts = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < ts {
		dl = dk
		fa = jQ
		fb = jP
		goto aA
	}
	tt = ts + -1
	*(*int32)(unsafe.Add(a, uint32(jO))) = tt
	if tt != 0 {
		dl = dk
		fa = jQ
		fb = jP
		goto aA
	}
	m.Env.X_Py_Dealloc(m, jO)
	a = m.M
	dl = dk
	fa = jQ
	fb = jP
	goto aA
gs:
	jS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	tB = *(*int32)(unsafe.Add(a, uint32(jS)))
	if tB <= 1073741823 {
		goto f3
	}
	vD = b + 100
	vE = h
	vF = dh
	goto cz
gn:
	Iv = Fn3121(m, p, tz)
	a = m.M
	if Iv != -1 {
		goto gs
	}
	tA = 254
	goto gp
f4:
	if tC != 1 {
		goto f1
	}
	Ix = m.G1
	Iy = *(*int32)(unsafe.Add(a, uint32(Ix)+uint32(_consts[339])))
	jU = Fn2995(m, Iy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jU
	tD = 260
	if jU == 0 {
		O = tD
		P = d
		Q = jT
		goto b
	}
	a0 = 0
	Iz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	tE = m.Env.PySequence_Contains(m, jU, Iz)
	a = m.M
	if tE < a0 {
		O = tD
		P = d
		Q = a0
		goto b
	}
	jV = *(*int32)(unsafe.Add(a, uint32(b)+100))
	tF = *(*int32)(unsafe.Add(a, uint32(jV)))
	if 1073741823 < tF {
		goto cJ
	}
	tG = tF + -1
	*(*int32)(unsafe.Add(a, uint32(jV))) = tG
	if tG != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, jV)
	a = m.M
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if tE != 1 {
		goto ep
	}
	tH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < tH {
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = tH + 1
gt:
	Fn2984(m, d)
	a = m.M
	n = h
gu:
	tI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	IA = m.G10
	IB = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(IB)+uint32(_consts[292])))
	if tI == IA {
		goto gv
	}
	IC = m.G38
	if tI != IC {
		goto gw
	}
gv:
	ID = Fn3113(m, n, tJ)
	a = m.M
	aV = ID
gx:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	bR = 262
	if aV == 0 {
		O = bR
		P = n
		Q = a0
		goto b
	}
	IF = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(IF)+uint32(_consts[302])))
	IG = m.G5
	if dm != IG {
		goto gy
	}
	tK = m.G5
	if aV == tK {
		a5 = tK
		goto h
	}
aB:
	a1 = m.Env.PyObject_RichCompare(m, aV, dm, int32(2))
	a = m.M
	if a1 == 0 {
		O = bR
		P = n
		Q = a0
		goto b
	}
	IL = m.G12
	if a1 == IL {
		goto cK
	}
	IM = m.G11
	if a1 == IM {
		goto cK
	}
	IN = m.G5
	if a1 != IN {
		goto gz
	}
cK:
	IO = m.G12
	jX = base.B2i32(a1 == IO)
gA:
	tL = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < tL {
		goto cL
	}
	tM = tL + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = tM
	if tM != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
cL:
	tN = 0
	if jX < tN {
		cK = bR
		cL = tN
		cM = n
		goto g
	}
	tO = jX
gB:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if tO == 0 {
		goto gC
	}
	a5 = a2
h:
	uS = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < uS {
		goto cM
	}
	uT = uS + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = uT
	if uT != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
gD:
	uU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	JH = m.G10
	JI = m.G1
	uV = *(*int32)(unsafe.Add(a, uint32(JI)+uint32(_consts[309])))
	if uU == JH {
		goto gE
	}
	JJ = m.G38
	if uU != JJ {
		goto gF
	}
gE:
	JK = Fn3113(m, n, uV)
	a = m.M
	fe = JK
gG:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fe
	if fe != 0 {
		goto gH
	}
	O = 263
	P = n
	Q = a0
	goto b
gw:
	IE = m.Env.PyObject_GetItem(m, n, tJ)
	a = m.M
	aV = IE
	goto gx
gy:
	jW = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	IH = m.G23
	if jW == IH {
		goto aB
	}
	II = m.G24
	if jW != II {
		goto gI
	}
	if aV != dm {
		goto aB
	}
gJ:
	a5 = aV
	goto h
gK:
	IK = m.Env.PyUnicode_Equal(m, aV, dm)
	a = m.M
	tO = base.B2i32(IK != 0)
	goto gB
gI:
	IJ = m.G25
	if jW != IJ {
		goto aB
	}
	if aV != dm {
		goto gK
	}
	goto gJ
gz:
	IP = m.Env.PyObject_IsTrue(m, a1)
	a = m.M
	jX = IP
	goto gA
gC:
	IQ = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(IQ)+uint32(_consts[303])))
	IR = m.G5
	if dn != IR {
		goto gL
	}
	tP = m.G5
	if a2 == tP {
		a5 = tP
		goto h
	}
aC:
	a3 = m.Env.PyObject_RichCompare(m, a2, dn, int32(2))
	a = m.M
	if a3 == 0 {
		O = bR
		P = n
		Q = a0
		goto b
	}
	IW = m.G12
	if a3 == IW {
		goto cN
	}
	IX = m.G11
	if a3 == IX {
		goto cN
	}
	IY = m.G5
	if a3 != IY {
		goto gM
	}
cN:
	IZ = m.G12
	jZ = base.B2i32(a3 == IZ)
gN:
	tQ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < tQ {
		goto cO
	}
	tR = tQ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = tR
	if tR != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
cO:
	tS = 0
	if jZ < tS {
		cK = bR
		cL = tS
		cM = n
		goto g
	}
	tT = jZ
gO:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if tT != 0 {
		a5 = bS
		goto h
	}
	I1 = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(I1)+uint32(_consts[304])))
	I2 = m.G5
	if do != I2 {
		goto gP
	}
	I3 = m.G5
	if bS != I3 {
		goto v
	}
	dp = 1
w:
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	tX = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < tX {
		goto cP
	}
	tY = tX + -1
	*(*int32)(unsafe.Add(a, uint32(j2))) = tY
	if tY != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, j2)
	a = m.M
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if dp != 0 {
		goto gD
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Jd = m.G10
	Je = m.G1
	t0 = *(*int32)(unsafe.Add(a, uint32(Je)+uint32(_consts[292])))
	if tZ == Jd {
		goto gQ
	}
	Jf = m.G38
	if tZ != Jf {
		goto gR
	}
gQ:
	Jg = Fn3113(m, n, t0)
	a = m.M
	bT = Jg
gS:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bT
	if bT != 0 {
		goto gT
	}
	O = 264
	P = n
	Q = a0
	goto b
gL:
	jY = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	IS = m.G23
	if jY == IS {
		goto aC
	}
	IT = m.G24
	if jY != IT {
		goto gU
	}
	if a2 != dn {
		goto aC
	}
	a5 = a2
	goto h
gU:
	IU = m.G25
	if jY != IU {
		goto aC
	}
	if a2 == dn {
		a5 = a2
		goto h
	}
	IV = m.Env.PyUnicode_Equal(m, a2, dn)
	a = m.M
	tT = base.B2i32(IV != 0)
	goto gO
gM:
	I0 = m.Env.PyObject_IsTrue(m, a3)
	a = m.M
	jZ = I0
	goto gN
gV:
	Jc = m.Env.PyUnicode_Equal(m, bS, do)
	a = m.M
	dp = base.B2i32(Jc != 0)
	goto w
v:
	a4 = m.Env.PyObject_RichCompare(m, bS, do, int32(2))
	a = m.M
	if a4 == 0 {
		O = bR
		P = n
		Q = a0
		goto b
	}
	I7 = m.G12
	if a4 == I7 {
		goto cQ
	}
	I8 = m.G11
	if a4 == I8 {
		goto cQ
	}
	I9 = m.G5
	if a4 != I9 {
		goto gW
	}
cQ:
	Ja = m.G12
	j1 = base.B2i32(a4 == Ja)
gX:
	tU = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < tU {
		goto cR
	}
	tV = tU + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = tV
	if tV != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
cR:
	tW = 0
	if j1 < tW {
		k8 = bR
		k9 = tW
		la = n
		goto ak
	}
	dp = j1
	goto w
gP:
	j0 = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	I4 = m.G23
	if j0 == I4 {
		goto v
	}
	I5 = m.G24
	if j0 != I5 {
		goto gY
	}
	if bS != do {
		goto v
	}
	dp = 1
	goto w
gY:
	I6 = m.G25
	if j0 != I6 {
		goto v
	}
	if bS != do {
		goto gV
	}
	dp = 1
	goto w
gW:
	Jb = m.Env.PyObject_IsTrue(m, a4)
	a = m.M
	j1 = Jb
	goto gX
gR:
	Jh = m.Env.PyObject_GetItem(m, n, t0)
	a = m.M
	bT = Jh
	goto gS
gT:
	Fn2984(m, B)
	a = m.M
	j3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j3
	Ji = m.G1
	Jj = *(*int32)(unsafe.Add(a, uint32(Ji)+uint32(_consts[340])))
	t1 = Fn3116(m, bT, Jj)
	a = m.M
	if j3 <= t1 {
		goto gZ
	}
	kb = j3
	kc = 265
cS:
	uG = 0
	uH = kb
	uI = kc
	uJ = uG
	uK = uG
g0:
	uL = 0
	uM = uH
	uN = uI
	uO = uJ
	uP = uL
	uQ = uL
	uR = uK
g1:
	cD = 0
	yO = uM
	yP = uN
	yQ = uO
	yR = uP
	yS = uQ
	yT = cD
	yU = cD
	yV = cD
	yW = cD
	yX = cD
	yY = u
	yZ = t
	y0 = n
	y1 = cD
	y2 = uR
	y3 = bT
	goto bk
gZ:
	if t1 != 0 {
		goto cT
	}
	t2 = 0
	t3 = 266
	Jk = m.G1
	Jl = *(*int32)(unsafe.Add(a, uint32(Jk)+uint32(_consts[341])))
	t4 = Fn3116(m, bT, Jl)
	a = m.M
	if t4 < t2 {
		goto aD
	}
	if t4 == 0 {
		goto cU
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Jm = m.G10
	Jn = m.G1
	t6 = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[342])))
	if t5 == Jm {
		goto g2
	}
	Jo = m.G38
	if t5 != Jo {
		goto g3
	}
g2:
	Jp = Fn3113(m, n, t6)
	a = m.M
	cC = Jp
g4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cC
	if cC == 0 {
		goto aD
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	Jr = m.G10
	Js = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(Js)+uint32(_consts[292])))
	if t7 == Jr {
		goto g5
	}
	Jt = m.G38
	if t7 != Jt {
		goto g6
	}
g5:
	Ju = Fn3113(m, cC, t8)
	a = m.M
	j4 = Ju
g7:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j4
	if j4 == 0 {
		goto aD
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	t9 = *(*int32)(unsafe.Add(a, uint32(j5)))
	if 1073741823 < t9 {
		goto cV
	}
	ua = t9 + -1
	*(*int32)(unsafe.Add(a, uint32(j5))) = ua
	if ua != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, j5)
	a = m.M
cV:
	j6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j6
	Jw = m.G1
	Jx = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Jy = *(*int32)(unsafe.Add(a, uint32(Jw)+uint32(_consts[340])))
	ub = Fn3116(m, Jx, Jy)
	a = m.M
	if j6 <= ub {
		goto g8
	}
	fd = 0
	uM = fd
	uN = t3
	uO = fd
	uP = fd
	uQ = j6
	uR = fd
	goto g1
aD:
	uF = 0
	uH = uF
	uI = t3
	uJ = t2
	uK = uF
	goto g0
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ka
	Fn2984(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fk = n
	fl = bT
	cF = ka
	goto bz
cU:
	JD = m.G1
	us = 0
	JE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	JF = *(*int32)(unsafe.Add(a, uint32(JD)+uint32(_consts[343])))
	ut = Fn3116(m, JE, JF)
	a = m.M
	if us <= ut {
		goto g9
	}
	kb = us
	kc = 270
	goto cS
cT:
	Jz = m.G1
	uf = 0
	JA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	JB = *(*int32)(unsafe.Add(a, uint32(Jz)+uint32(_consts[343])))
	ug = Fn3116(m, JA, JB)
	a = m.M
	if uf <= ug {
		goto ha
	}
	kb = uf
	kc = 268
	goto cS
g3:
	Jq = m.Env.PyObject_GetItem(m, n, t6)
	a = m.M
	cC = Jq
	goto g4
g6:
	Jv = m.Env.PyObject_GetItem(m, cC, t8)
	a = m.M
	j4 = Jv
	goto g7
g8:
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	uc = *(*int32)(unsafe.Add(a, uint32(j7)))
	if 1073741823 < uc {
		goto cX
	}
	ud = uc + -1
	*(*int32)(unsafe.Add(a, uint32(j7))) = ud
	if ud != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, j7)
	a = m.M
cX:
	ue = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ue
	if ub == ue {
		goto cU
	}
	goto cT
ha:
	if ug == 0 {
		goto hb
	}
	uh = m.G1
	ui = uh + 815264
	uj = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[344])))
	uk = *(*int32)(unsafe.Add(a, uint32(uj)))
	if uk < 1073741824 {
		up = ui
		uq = uj
		ur = uk
		goto cY
	}
	j8 = ui
cZ:
	JC = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = JC
	goto cW
cY:
	*(*int32)(unsafe.Add(a, uint32(uq))) = ur + 1
	j8 = up
	goto cZ
hb:
	ul = m.G1
	um = ul + 815244
	un = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[345])))
	uo = *(*int32)(unsafe.Add(a, uint32(un)))
	if 1073741823 < uo {
		j8 = um
		goto cZ
	}
	up = um
	uq = un
	ur = uo
	goto cY
g9:
	if ut == 0 {
		goto hc
	}
	uu = m.G1
	uv = uu + 815268
	uw = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[346])))
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	if ux < 1073741824 {
		uC = uv
		uD = uw
		uE = ux
		goto c0
	}
	j9 = uv
c1:
	JG = *(*int32)(unsafe.Add(a, uint32(j9)))
	ka = JG
	goto cW
c0:
	*(*int32)(unsafe.Add(a, uint32(uD))) = uE + 1
	j9 = uC
	goto c1
hc:
	uy = m.G1
	uz = uy + 815248
	uA = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[347])))
	uB = *(*int32)(unsafe.Add(a, uint32(uA)))
	if 1073741823 < uB {
		j9 = uz
		goto c1
	}
	uC = uz
	uD = uA
	uE = uB
	goto c0
gF:
	JL = m.Env.PyObject_GetItem(m, n, uV)
	a = m.M
	fe = JL
	goto gG
gH:
	uW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < uW {
		goto c2
	}
	uX = uW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = uX
	if uX != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	n = fe
	goto gu
f2:
	if u0 == 0 {
		goto c3
	}
	JP = m.G11
	if L != JP {
		goto c3
	}
	JQ = m.G1
	JR = *(*int32)(unsafe.Add(a, uint32(JQ)+uint32(_consts[310])))
	JS = m.G11
	bD = Fn2995(m, JR)
	a = m.M
	if bD != 0 {
		goto hd
	}
	kd = 0
	vG = kd
	vH = kd
	vI = kd
	vJ = ff
	vK = JS
	goto cy
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	km = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	J3 = m.G25
	if km != J3 {
		goto he
	}
	vf = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < vf {
		a6 = bU
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = vf + 1
	J4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ds = J4
aE:
	if ds != 0 {
		a6 = ds
		goto c4
	}
	vg = 0
	zd = vg
	ze = 298
	zf = d
	zg = vg
	goto bi
hd:
	JT = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(JT)+uint32(_consts[315])))
	JU = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	u2 = *(*int32)(unsafe.Add(a, uint32(JU)+72))
	if u2 == 0 {
		goto hf
	}
	JV = m.T0[u2].(func(*base.Module, int32, int32) int32)(m, bD, u1)
	a = m.M
	ke = JV
hg:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ke
	JX = m.G11
	if ke != 0 {
		goto hh
	}
	fg = 0
	vM = fg
	vN = fg
	vO = fg
	vP = fg
	vQ = bD
	vR = ff
	vS = JX
	goto bA
hf:
	JW = m.Env.PyObject_GetAttr(m, bD, u1)
	a = m.M
	ke = JW
	goto hg
hh:
	u3 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < u3 {
		goto c5
	}
	u4 = u3 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = u4
	if u4 != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
c5:
	kf = *(*int32)(unsafe.Add(a, uint32(b)+100))
	JY = *(*int32)(unsafe.Add(a, uint32(kf)+4))
	JZ = m.G22
	if JY == JZ {
		goto hi
	}
	dr = 0
	fh = -2147483646
	fi = R
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dr
	J0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	J1 = Fn2997(m, J0, fi, fh, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J1
	Fn2984(m, dr)
	a = m.M
	kk = *(*int32)(unsafe.Add(a, uint32(b)+100))
	u9 = *(*int32)(unsafe.Add(a, uint32(kk)))
	if 1073741823 < u9 {
		goto c6
	}
	va = u9 + -1
	*(*int32)(unsafe.Add(a, uint32(kk))) = va
	if va != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, kk)
	a = m.M
c6:
	vb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = vb
	fj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	J2 = m.G11
	if fj != 0 {
		goto hj
	}
	kl = 0
	vG = kl
	vH = kl
	vI = vb
	vJ = kl
	vK = J2
	goto cy
hi:
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(kf)+12))
	u5 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < u5 {
		goto hk
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = u5 + 1
hk:
	u6 = *(*int32)(unsafe.Add(a, uint32(kg)))
	if 1073741823 < u6 {
		goto hl
	}
	*(*int32)(unsafe.Add(a, uint32(kg))) = u6 + 1
hl:
	kh = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kg
	ki = 3
	kj = b + 64
	u7 = *(*int32)(unsafe.Add(a, uint32(kh)))
	if 1073741823 < u7 {
		dr = dq
		fh = ki
		fi = kj
		goto aF
	}
	u8 = u7 + -1
	*(*int32)(unsafe.Add(a, uint32(kh))) = u8
	if u8 != 0 {
		dr = dq
		fh = ki
		fi = kj
		goto aF
	}
	m.Env.X_Py_Dealloc(m, kh)
	a = m.M
	dr = dq
	fh = ki
	fi = kj
	goto aF
hj:
	vc = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(vc <= 1073741823) {
		*(*int32)(unsafe.Add(a, uint32(b+104))) = 0
		h = fj
		hS = aj
		hT = L
		goto bb
	}
	vd = vc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = vd
	ve = b + 104
	if vd == 0 {
		vz = ve
		vA = fj
		vB = h
		vC = q
		goto cA
	}
	ku = ve
	kv = fj
	kw = q
	goto az
c4:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kn = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	Kg = m.G25
	if kn != Kg {
		goto hm
	}
	vh = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < vh {
		bE = bV
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = vh + 1
	Kh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dt = Kh
aG:
	if dt != 0 {
		bE = dt
		goto c7
	}
	cE = 0
	ll = cE
	lm = 298
	ln = cE
	lo = cE
	lp = cE
	lq = cE
	lr = d
	ls = a6
	lt = cE
	goto ai
he:
	J5 = m.G24
	if km == J5 {
		J6 = m.G24
		J7 = *(*int32)(unsafe.Add(a, uint32(J6)+44))
		J8 = m.T0[J7].(func(*base.Module, int32) int32)(m, bU)
		a = m.M
		ds = J8
		goto aE
	}
	J9 = m.G23
	if km == J9 {
		Ka = m.G23
		Kb = *(*int32)(unsafe.Add(a, uint32(Ka)+44))
		Kc = m.T0[Kb].(func(*base.Module, int32) int32)(m, bU)
		a = m.M
		ds = Kc
		goto aE
	}
	Kd = m.G1
	Ke = *(*int32)(unsafe.Add(a, uint32(Kd)+uint32(_consts[306])))
	Kf = m.Env.PyObject_Format(m, bU, Ke)
	a = m.M
	ds = Kf
	goto aE
c7:
	ko = m.G1
	Kt = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Kt
	Ku = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ku
	Kv = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Kv
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	vi = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bE
	Kw = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	Kx = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	vj = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	vk = 25
	vl = 31
	vm = 2
	vn = 7
	vo = Fn3122(m, b+64, 5, Kw+Kx+50, vj<<(uint(vk)%32)>>(uint(vl)%32)+int32(uint32(vj)>>(uint(vm)%32))&vn|(vi<<(uint(vk)%32)>>(uint(vl)%32)+int32(uint32(vi)>>(uint(vm)%32))&vn))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = vo
	kp = 298
	if vo != 0 {
		goto hn
	}
	du = 0
	ll = du
	lm = kp
	ln = du
	lo = du
	lp = du
	lq = bE
	lr = d
	ls = a6
	lt = du
	goto ai
hm:
	Ki = m.G24
	if kn == Ki {
		Kj = m.G24
		Kk = *(*int32)(unsafe.Add(a, uint32(Kj)+44))
		Kl = m.T0[Kk].(func(*base.Module, int32) int32)(m, bV)
		a = m.M
		dt = Kl
		goto aG
	}
	Km = m.G23
	if kn == Km {
		Kn = m.G23
		Ko = *(*int32)(unsafe.Add(a, uint32(Kn)+44))
		Kp = m.T0[Ko].(func(*base.Module, int32) int32)(m, bV)
		a = m.M
		dt = Kp
		goto aG
	}
	Kq = m.G1
	Kr = *(*int32)(unsafe.Add(a, uint32(Kq)+uint32(_consts[306])))
	Ks = m.Env.PyObject_Format(m, bV, Kr)
	a = m.M
	dt = Ks
	goto aG
hn:
	vp = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < vp {
		goto c8
	}
	vq = vp + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = vq
	if vq != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
c8:
	vr = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < vr {
		goto c9
	}
	vs = vr + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = vs
	if vs != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
c9:
	Ky = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ky
	Kz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Kz
	kq = 0
	KA = m.G6
	KB = *(*int32)(unsafe.Add(a, uint32(KA)))
	KC = Fn2997(m, KB, b+60, -2147483647, kq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = KC
	KD = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn2984(m, KD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(b)+88))
	vt = *(*int32)(unsafe.Add(a, uint32(kr)))
	if 1073741823 < vt {
		goto da
	}
	vu = vt + -1
	*(*int32)(unsafe.Add(a, uint32(kr))) = vu
	if vu != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, kr)
	a = m.M
da:
	vv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = vv
	vw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if vw == vv {
		cK = kp
		cL = kq
		cM = d
		goto g
	}
	ks = 0
	Fn3041(m, vw, ks, ks)
	a = m.M
	kt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	vx = *(*int32)(unsafe.Add(a, uint32(kt)))
	if 1073741823 < vx {
		goto db
	}
	vy = vx + -1
	*(*int32)(unsafe.Add(a, uint32(kt))) = vy
	if vy != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, kt)
	a = m.M
db:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	O = kp
	P = d
	Q = ks
	goto b
eo:
	vV = 0
	KF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	KG = m.Env.PyDict_SetItem(m, ky, KF, L)
	a = m.M
	if !(vV <= KG) {
		fn = 0
		yw = fn
		yx = fn
		yy = fn
		yz = vV
		yA = fn
		goto bm
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn2984(m, u)
	a = m.M
	kz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = kz
	KH = m.G1
	vW = 275
	KI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	KJ = *(*int32)(unsafe.Add(a, uint32(KH)+uint32(_consts[351])))
	vX = Fn3116(m, KI, KJ)
	a = m.M
	if !(kz <= vX) {
		kA = 0
		yd = kA
		ye = vW
		yf = kz
		yg = kA
		yh = kA
		goto bp
	}
	if vX == 0 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	vY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < vY {
		vZ = i
		goto ho
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = vY + 1
	KK = *(*int32)(unsafe.Add(a, uint32(b)+100))
	vZ = KK
ho:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = vZ
	v0 = m.G1
	KL = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = KL
	dx = 0
	KM = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[314])))
	KN = m.Env.PyObject_VectorcallMethod(m, KM, b+64, int32(-2147483646), dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = KN
	KO = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn2984(m, KO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dy == dx {
		k5 = vW
		k6 = dx
		goto al
	}
	v1 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < v1 {
		goto dd
	}
	v2 = v1 + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = v2
	if v2 != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	KP = m.G5
	if dy == KP {
		goto dc
	}
	v3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	KQ = m.G10
	KR = m.G1
	v4 = *(*int32)(unsafe.Add(a, uint32(KR)+uint32(_consts[352])))
	if v3 == KQ {
		goto hp
	}
	KS = m.G38
	if v3 != KS {
		goto hq
	}
hp:
	KT = Fn3113(m, i, v4)
	a = m.M
	fo = KT
hr:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fo
	v5 = 277
	if fo == 0 {
		k5 = v5
		k6 = dx
		goto al
	}
	v6 = 0
	KV = m.G1
	KW = *(*int32)(unsafe.Add(a, uint32(KV)+uint32(_consts[352])))
	KX = m.Env.PyDict_SetItem(m, dw, KW, fo)
	a = m.M
	if KX < v6 {
		v9 = v5
		wa = v6
		goto hs
	}
	kB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	v7 = *(*int32)(unsafe.Add(a, uint32(kB)))
	if 1073741823 < v7 {
		goto de
	}
	v8 = v7 + -1
	*(*int32)(unsafe.Add(a, uint32(kB))) = v8
	if v8 != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, kB)
	a = m.M
de:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
dc:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dz
	kC = 278
	KY = m.G1
	KZ = *(*int32)(unsafe.Add(a, uint32(KY)+uint32(_consts[310])))
	bF = Fn2995(m, KZ)
	a = m.M
	if bF != 0 {
		goto ht
	}
	v9 = kC
	wa = dz
hs:
	fp = 0
	yi = fp
	yj = v9
	yk = fp
	yl = fp
	ym = wa
	yn = fp
	goto bo
ht:
	K0 = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(K0)+uint32(_consts[315])))
	K1 = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	wc = *(*int32)(unsafe.Add(a, uint32(K1)+72))
	if wc == 0 {
		goto hu
	}
	K2 = m.T0[wc].(func(*base.Module, int32, int32) int32)(m, bF, wb)
	a = m.M
	aa = K2
hv:
	if aa != 0 {
		goto hw
	}
	dA = 0
	yo = dA
	yp = kC
	yq = dA
	yr = dA
	ys = dz
	yt = dA
	yu = bF
	yv = dA
	goto bn
hq:
	KU = m.Env.PyObject_GetItem(m, i, v4)
	a = m.M
	fo = KU
	goto hr
hu:
	K3 = m.Env.PyObject_GetAttr(m, bF, wb)
	a = m.M
	aa = K3
	goto hv
hw:
	wd = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < wd {
		goto df
	}
	we = wd + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = we
	if we != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
df:
	K4 = m.G1
	K5 = *(*int32)(unsafe.Add(a, uint32(K4)+uint32(_consts[316])))
	wf = Fn2995(m, K5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = wf
	if wf == 0 {
		goto bq
	}
	K6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cG = Fn3002(m, g, K6)
	a = m.M
	if cG == 0 {
		goto bq
	}
	dB = m.Env.PyDict_Copy(m, dw)
	a = m.M
	if dB == 0 {
		kD = 0
		fF = kD
		fG = 279
		fH = kD
		fI = cG
		fJ = dz
		fK = aa
		fL = kD
		goto p
	}
	kE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	K7 = *(*int32)(unsafe.Add(a, uint32(kE)+4))
	K8 = m.G22
	if K7 == K8 {
		goto hx
	}
	fq = -2147483647
	fr = R
	dD = 0
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cG
	K9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	dE = Fn2997(m, K9, fr, fq, dB)
	a = m.M
	Fn2984(m, dD)
	a = m.M
	wk = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < wk {
		goto dg
	}
	wl = wk + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = wl
	if wl != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
dg:
	wm = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < wm {
		goto dh
	}
	wn = wm + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = wn
	if wn != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
dh:
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	wo = *(*int32)(unsafe.Add(a, uint32(kJ)))
	if 1073741823 < wo {
		goto di
	}
	wp = wo + -1
	*(*int32)(unsafe.Add(a, uint32(kJ))) = wp
	if wp != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, kJ)
	a = m.M
di:
	wq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = wq
	if dE != 0 {
		goto hy
	}
	fs = 0
	fF = fs
	fG = 279
	fH = fs
	fI = wq
	fJ = fs
	fK = aa
	fL = fs
	goto p
hx:
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(kE)+12))
	wg = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < wg {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = wg + 1
hz:
	wh = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < wh {
		goto hA
	}
	*(*int32)(unsafe.Add(a, uint32(kF))) = wh + 1
hA:
	kG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kF
	kH = 2
	kI = b + 64
	wi = *(*int32)(unsafe.Add(a, uint32(kG)))
	if 1073741823 < wi {
		fq = kH
		fr = kI
		dD = dC
		goto aH
	}
	wj = wi + -1
	*(*int32)(unsafe.Add(a, uint32(kG))) = wj
	if wj != 0 {
		fq = kH
		fr = kI
		dD = dC
		goto aH
	}
	m.Env.X_Py_Dealloc(m, kG)
	a = m.M
	fq = kH
	fr = kI
	dD = dC
	goto aH
hy:
	La = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	Lb = m.G22
	if La == Lb {
		goto hB
	}
	bW = aa
	ft = R
	fu = -2147483646
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	Lc = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Lc
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dE
	wv = 0
	Ld = Fn2997(m, bW, ft, fu, wv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Ld
	Le = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn2984(m, Le)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = wv
	ww = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < ww {
		goto dj
	}
	wx = ww + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = wx
	if wx != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
dj:
	wy = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < wy {
		goto dk
	}
	wz = wy + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = wz
	if wz != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
dk:
	kN = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a7 == kN {
		k5 = kC
		k6 = kN
		goto al
	}
	wA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < wA {
		goto dl
	}
	wB = wA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = wB
	if wB != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	wC = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < wC {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = wC + 1
hC:
	dG = m.Env.PyDict_New(m)
	a = m.M
	if dG != 0 {
		goto hD
	}
	fv = 0
	xU = fv
	xV = fv
	xW = fv
	xX = a7
	xY = fv
	goto bs
hB:
	kK = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kK
	dF = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	wr = *(*int32)(unsafe.Add(a, uint32(kK)))
	if 1073741823 < wr {
		goto hE
	}
	*(*int32)(unsafe.Add(a, uint32(kK))) = wr + 1
hE:
	ws = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < ws {
		goto hF
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = ws + 1
hF:
	kL = 3
	kM = b + 64
	wt = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < wt {
		bW = dF
		ft = kM
		fu = kL
		goto aI
	}
	wu = wt + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = wu
	if wu != 0 {
		bW = dF
		ft = kM
		fu = kL
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	bW = dF
	ft = kM
	fu = kL
	goto aI
hD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	wD = m.G1
	Lf = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Lf
	Lg = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dG
	Lh = m.Env.PyObject_VectorcallMethod(m, Lg, b+64, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Lh
	Fn2984(m, a7)
	a = m.M
	wE = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < wE {
		goto dm
	}
	wF = wE + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = wF
	if wF != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
dm:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aW == 0 {
		dH = 0
		xU = dH
		xV = dH
		xW = dH
		xX = dH
		xY = dH
		goto bs
	}
	Fn2984(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	wG = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < wG {
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = wG + 1
hG:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	wH = m.G1
	Li = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Li
	dI = 0
	Lj = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[314])))
	Lk = m.Env.PyObject_VectorcallMethod(m, Lj, b+64, int32(-2147483646), dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Lk
	Fn2984(m, aW)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if fw == 0 {
		xG = 282
		xH = A
		goto bu
	}
	wI = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < wI {
		bX = fw
		goto hH
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = wI + 1
	Ll = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bX = Ll
hH:
	Fn2984(m, A)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(b)+104))
	wJ = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < wJ {
		goto dn
	}
	wK = wJ + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = wK
	if wK != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	Lm = m.G5
	if fx == Lm {
		goto hI
	}
	Ln = m.G5
	if bX != Ln {
		goto hJ
	}
	Lo = m.G1
	Lp = m.G13
	Lq = *(*int32)(unsafe.Add(a, uint32(Lp)))
	m.Env.PyErr_SetString(m, Lq, Lo+49899)
	a = m.M
	Lr = m.G5
	xG = 284
	xH = Lr
	goto bu
k:
	k1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k1
	LS = m.G1
	LT = *(*int32)(unsafe.Add(a, uint32(LS)+uint32(_consts[353])))
	LU = m.Env.PyObject_SetItem(m, a7, LT, aW)
	a = m.M
	if k1 <= LU {
		D = aW
		A = bX
		d = fk
		oi = q
		oj = aj
		ok = L
		ol = a7
		B = fl
		t = cF
		u = dw
		goto ef
	}
	goto en
do:
	m.Env.X_Py_Dealloc(m, xg)
	a = m.M
	goto k
hK:
	xb = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < xb {
		goto dp
	}
	xc = xb + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = xc
	if xc != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
dp:
	xd = 0
	LO = m.G1
	LP = *(*int32)(unsafe.Add(a, uint32(LO)+uint32(_consts[354])))
	LQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	LR = m.Env.PyObject_SetItem(m, aW, LP, LQ)
	a = m.M
	if xd <= LR {
		goto hL
	}
	fD = 0
	xq = fD
	xr = dM
	xs = fD
	xt = fD
	xu = xd
	xv = fD
	goto bw
dq:
	dO = 0
	xx = dO
	xy = w8
	xz = dO
	xA = w9
	xB = dO
	xC = dO
	xD = xa
	xE = dO
	goto bv
hI:
	wZ = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = wZ
	dM = 288
	if wZ == 0 {
		dP = dM
		dQ = dI
		goto j
	}
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fA
	LG = m.G1
	LH = *(*int32)(unsafe.Add(a, uint32(LG)+uint32(_consts[355])))
	bG = Fn2995(m, LH)
	a = m.M
	if bG == fA {
		k2 = dM
		k3 = fA
		goto am
	}
	LI = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	LJ = m.G22
	if LI == LJ {
		goto hM
	}
	bY = bG
	fB = -2147483647
	fC = R
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	LK = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = LK
	w4 = 0
	cI = Fn2997(m, bY, fC, fB, w4)
	a = m.M
	LL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn2984(m, LL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w4
	w5 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < w5 {
		goto dr
	}
	w6 = w5 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = w6
	if w6 != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
dr:
	if cI == 0 {
		k2 = dM
		k3 = fA
		goto am
	}
	w7 = 0
	LM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	LN = m.Env.PyDict_SetItem(m, LM, cF, cI)
	a = m.M
	if w7 <= LN {
		goto hK
	}
	w8 = dM
	w9 = w7
	xa = cI
	goto dq
hJ:
	Ls = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	Lt = m.G10
	if Ls != Lt {
		goto hN
	}
	wL = m.Env.PyDict_Copy(m, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = wL
	if wL == 0 {
		dP = 284
		dQ = dI
		goto j
	}
hO:
	Lv = m.G1
	Lw = *(*int32)(unsafe.Add(a, uint32(Lv)+uint32(_consts[355])))
	dJ = Fn2995(m, Lw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dJ
	kP = 285
	if dJ == 0 {
		dP = kP
		dQ = dI
		goto j
	}
	Lx = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	Ly = m.G22
	if Lx == Ly {
		goto hP
	}
	dL = 0
	fy = R
	fz = -2147483647
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dL
	Lz = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cH = Fn2997(m, Lz, fy, fz, 0)
	a = m.M
	Fn2984(m, dL)
	a = m.M
	kU = *(*int32)(unsafe.Add(a, uint32(b)+100))
	wR = *(*int32)(unsafe.Add(a, uint32(kU)))
	if 1073741823 < wR {
		goto ds
	}
	wS = wR + -1
	*(*int32)(unsafe.Add(a, uint32(kU))) = wS
	if wS != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, kU)
	a = m.M
ds:
	kV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kV
	if cH == kV {
		k2 = kP
		k3 = kV
		goto am
	}
	wT = 0
	LA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	LB = m.Env.PyDict_SetItem(m, LA, cF, cH)
	a = m.M
	if LB < wT {
		w8 = kP
		w9 = wT
		xa = cH
		goto dq
	}
	wU = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < wU {
		goto dt
	}
	wV = wU + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = wV
	if wV != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
dt:
	wW = 0
	LC = m.G1
	LD = *(*int32)(unsafe.Add(a, uint32(LC)+uint32(_consts[354])))
	LE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	LF = m.Env.PyObject_SetItem(m, aW, LD, LE)
	a = m.M
	if wW <= LF {
		goto hQ
	}
	dP = 283
	dQ = wW
	goto j
hN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX
	kO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kO
	Lu = m.G10
	wM = Fn2997(m, Lu, b+68, -2147483647, kO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = wM
	if wM != 0 {
		goto hO
	}
	xh = kO
	xi = 283
	xj = 0
	goto by
hP:
	kQ = *(*int32)(unsafe.Add(a, uint32(dJ)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	wN = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < wN {
		goto hR
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = wN + 1
hR:
	wO = *(*int32)(unsafe.Add(a, uint32(kQ)))
	if 1073741823 < wO {
		goto hS
	}
	*(*int32)(unsafe.Add(a, uint32(kQ))) = wO + 1
hS:
	kR = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kQ
	kS = 2
	kT = b + 64
	wP = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < wP {
		dL = dK
		fy = kT
		fz = kS
		goto aK
	}
	wQ = wP + -1
	*(*int32)(unsafe.Add(a, uint32(kR))) = wQ
	if wQ != 0 {
		dL = dK
		fy = kT
		fz = kS
		goto aK
	}
	m.Env.X_Py_Dealloc(m, kR)
	a = m.M
	dL = dK
	fy = kT
	fz = kS
	goto aK
hQ:
	kW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	wX = *(*int32)(unsafe.Add(a, uint32(kW)))
	if 1073741823 < wX {
		goto k
	}
	wY = wX + -1
	*(*int32)(unsafe.Add(a, uint32(kW))) = wY
	if wY == 0 {
		xg = kW
		goto do
	}
	goto k
hM:
	kX = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kX
	dN = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	w0 = *(*int32)(unsafe.Add(a, uint32(kX)))
	if 1073741823 < w0 {
		goto hT
	}
	*(*int32)(unsafe.Add(a, uint32(kX))) = w0 + 1
hT:
	w1 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < w1 {
		goto hU
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = w1 + 1
hU:
	kY = 2
	kZ = b + 64
	w2 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < w2 {
		bY = dN
		fB = kY
		fC = kZ
		goto aJ
	}
	w3 = w2 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = w3
	if w3 != 0 {
		bY = dN
		fB = kY
		fC = kZ
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	bY = dN
	fB = kY
	fC = kZ
	goto aJ
hL:
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	xe = *(*int32)(unsafe.Add(a, uint32(k0)))
	if 1073741823 < xe {
		goto k
	}
	xf = xe + -1
	*(*int32)(unsafe.Add(a, uint32(k0))) = xf
	if xf != 0 {
		goto k
	}
	xg = k0
	goto do
d1:
	z1 = 104795
	goto d2
}
func Fn9082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bk, b, ae, bl, y, af, P, ag, Q, ah, R, bm, bn, S, ai, T int32
	var aj, z, bo, bp, bq, U, br, bs, ak, V, W, al, bt, am, an, X int32
	var l, n, bu, bv, bw, bx, ao, e, i, ap, by, bz, c, aq, ar, r int32
	var as, bA, at, bB, bC, bD, au, bE, bF, av, bG, aw, ax, ay, az, j int32
	var aA, Y, aB, bH, bI, Z, aa, aC, aD, bJ, A, B, s, ab, ac, aE int32
	var h, aF, aG, aH, aI, C, f, g, bK, k, aJ, aK, aL, D, aM, aN int32
	var aO, aP, aQ, aR, bL, bM, bN, bO, d, aS, bP, bQ, bR, bS, aT, aU int32
	var aV, aW, bT, aX, aY, aZ, ad, E, F, G, a0, a1, t, u, v, H int32
	var a2, a3, I, a4, a5, a6, o, p, q, a7, a8, a9, ba, J, bb, bc int32
	var K, bd, be, w, L, bU, bV, bW, N, bf, bg, O, bh, bi, bj, x int32
	var bX int64
	_, _, _ = bq, bD, bW
	bk = m.G0
	b = bk - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	ae = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bl
	bX = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[357])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bX
	if l3 == 0 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
		goto q
	}
	af = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto r
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z + 9438
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z + 21106
	bo = m.G13
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, z+104387, b+16)
	a = m.M
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if O == 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bh {
		goto h
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bi
	if bi != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
h:
	bj = m.G1
	Fn8910(m, bj+9410, 387, bj+1306)
	a = m.M
	x = 0
d:
	m.G0 = b + 112
	return x
b:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N == 0 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bf {
		goto c
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bg
	if bg != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L + 9438
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L + 21106
	bU = m.G13
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, L+104387, b+48)
	a = m.M
	goto b
J:
	w = l + 2
	goto a
K:
	w = l + 3
	goto a
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+92))
	i = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ap + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	c = m.Env.PyObject_VectorcallMethod(m, bz, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	as = 389
	if c == r {
		Y = r
		goto t
	}
	bA = m.G5
	if c != bA {
		goto M
	}
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = at + 14935
	bB = m.G4
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, at+104551, b)
	a = m.M
	Y = r
t:
	t = 0
	u = Y
	v = as
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a2 {
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a3
	if a3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if I == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	a6 = m.G1
	Fn8910(m, a6+9410, v, a6+1306)
	a = m.M
	o = 0
	p = t
	q = u
u:
	if q == 0 {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a7 {
		goto k
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a8
	if a8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	if p == 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a9 {
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ba
	if ba != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J == 0 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bb {
		goto m
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bc
	if bc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if K == 0 {
		x = o
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bd {
		x = o
		goto d
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = be
	if be != 0 {
		x = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	x = o
	goto d
v:
	ak = (2 - l2) & 3
	if ak == 0 {
		X = l2
		goto N
	}
	V = l2
	W = b + 88 + l2<<2
	al = ak
O:
	bt = *(*int32)(unsafe.Add(a, uint32(W)))
	if bt == 0 {
		w = V
		goto a
	}
	am = V + 1
	an = al + -1
	if an != 0 {
		V = am
		W = W + 4
		al = an
		goto O
	}
	X = am
N:
	if uint32(l2+1) < 3 {
		goto e
	}
	l = X
	n = b + 88 + X<<2
P:
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	if bu == 0 {
		w = l
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bv != 0 {
		goto Q
	}
	w = l + 1
	goto a
G:
	U = 0
	br = m.G1
	bs = Fn9038(m, l3, af, b+72, U, b+88, l2, y, br+9438, U)
	a = m.M
	if bs < U {
		goto b
	}
	goto v
q:
	if l2 != 2 {
		goto I
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aj {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aj + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	goto e
r:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	R = 0
	bm = m.G1
	bn = Fn9038(m, l3, af, b+72, R, b+88, l2, y, bm+9438, R)
	a = m.M
	if bn < R {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto v
H:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	goto r
Q:
	bw = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bw == 0 {
		goto J
	}
	bx = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bx == 0 {
		goto K
	}
	ao = l + 4
	if ao != 2 {
		l = ao
		n = n + 16
		goto P
	}
	goto e
w:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto x
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	f = C
	g = C
y:
	bK = Fn9055(m, h, aG, b+108, b+100, b+104, aF)
	a = m.M
	switch bK + 1 {
	case 0:
		E = f
		F = g
		G = 389
		goto V
	case 1:
		goto W
	default:
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if g == 0 {
		goto n
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto n
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aL
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if f == aL {
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto o
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	aO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+52))
	aQ = *(*int32)(unsafe.Add(a, uint32(aO)+56))
	if aQ == 0 {
		goto z
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if aR == 0 {
		goto z
	}
	bL = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, e, k)
	a = m.M
	d = bL
A:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	aS = 390
	if d == 0 {
		ad = aS
		goto B
	}
	bP = m.G12
	if d == bP {
		goto C
	}
	bQ = m.G11
	if d == bQ {
		goto C
	}
	bR = m.G5
	if d != bR {
		goto X
	}
C:
	bS = m.G12
	aU = base.B2i32(d == bS)
Y:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if aU != 0 {
		f = D
		g = k
		goto y
	}
	bT = m.Env.PyObject_SetItem(m, e, k, D)
	a = m.M
	if 0 <= bT {
		f = D
		g = k
		goto y
	}
	ad = 391
B:
	E = D
	F = k
	G = ad
V:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a0 {
		t = E
		u = F
		v = G
		goto f
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a1
	if a1 != 0 {
		t = E
		u = F
		v = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = E
	u = F
	v = G
	goto f
E:
	h = j
	aF = az
	aG = 0
	goto w
p:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	aE = 0
	if s == aE {
		t = aE
		u = r
		v = as
		goto f
	}
	h = s
	aF = ab
	aG = ac
	goto w
g:
	s = A
	ab = 0
	ac = B
	goto p
Z:
	bJ = m.Env.PyObject_GetIter(m, c)
	a = m.M
	A = bJ
	B = 0
	goto g
aa:
	aB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bH = m.G32
	if aB == bH {
		goto E
	}
	bI = m.G37
	if aB == bI {
		goto E
	}
	Z = m.Env.PyObject_GetIter(m, j)
	a = m.M
	aa = 0
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		A = Z
		B = aa
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		A = Z
		B = aa
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	A = Z
	B = aa
	goto g
M:
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = m.G10
	bF = m.G1
	if au == bE {
		goto ab
	}
	av = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[359])))
	bG = m.G38
	if au != bG {
		goto ac
	}
ab:
	aw = m.Env.PyDict_Size(m, c)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if ax <= 1073741823 {
		goto ad
	}
	s = c
	ab = 1
	ac = aw
	goto p
ac:
	if av == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	az = 0
	j = m.Env.PyObject_VectorcallMethod(m, av, b+72, int32(-2147483647), az)
	a = m.M
	if j != 0 {
		goto aa
	}
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	Y = aA
	goto t
ad:
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax + ay
	s = c
	ab = ay
	ac = aw
	goto p
W:
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		goto F
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		o = e
		p = f
		q = g
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ + 1
	o = e
	p = f
	q = g
	goto u
z:
	if aP == 0 {
		goto ae
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	if bM != 0 {
		bN = Fn8914(m, e, k)
		a = m.M
		d = bN
		goto A
	}
ae:
	bO = Fn8915(m, e, k)
	a = m.M
	d = bO
	goto A
X:
	aT = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aT < 0 {
		ad = aS
		goto B
	}
	aU = aT
	goto Y
}
