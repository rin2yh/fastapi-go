//go:build !arm64 && !amd64

package p17

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p16"
	"unsafe"
)

func Fn1685(m *base.Module, l0 int32) int32 {
	a := m.M
	var CU, b, CV, l7, CW, CX, CY, l8, l9, hy, iE, ma, mb, mc, md, me int32
	var mf, iF, CZ, C0, C1, C2, iG, mg, iH, mh, C3, mi, iI, C4, mj, C5 int32
	var mk, ml, mm, mn, mo, mp, mq, iJ, ar, eL, mr, ms, iK, C6, C7, d5 int32
	var hz, c6, C8, C9, mt, mu, Da, mv, mw, iL, eM, Db, Dc, iM, hA, iN int32
	var iO, hB, hC, iP, iQ, hD, iR, Dd, De, mx, my, hE, Df, hF, mz, mA int32
	var Dg, mB, mC, iS, hG, mD, mE, mF, iT, iU, mG, mH, mI, mJ, mK, iV int32
	var mL, Dh, Di, Dj, mM, bu, Dk, mN, d6, Dl, mO, Dm, mP, Dn, mQ, Do int32
	var mR, mS, mT, Dp, mU, Dq, mV, Dr, Ds, mW, eN, mX, mY, mZ, m0, Dt int32
	var Du, m1, Dv, Dw, iW, Dx, m2, Dy, Dz, DA, iX, DB, DC, DD, DE, iY int32
	var DF, DG, m3, DH, DI, DJ, DK, DL, DM, DN, as, DO, iZ, DP, DQ, d7 int32
	var m4, DR, DS, DT, m5, m6, i0, DU, DV, d8, m7, DW, DX, DY, m8, m9 int32
	var i1, DZ, D0, d9, na, D1, D2, D3, nb, nc, i2, D4, D5, ea, nd, D6 int32
	var D7, D8, ne, nf, i3, D9, Ea, eb, ng, Eb, Ec, Ed, nh, ni, hH, Ee int32
	var Ef, ec, nj, Eg, Eh, Ei, nk, nl, i4, Ej, Ek, at, i5, nm, nn, ed int32
	var no, ee, np, El, Em, En, nq, nr, ef, ns, Eo, Ep, Eq, nt, nu, eg int32
	var nv, Er, Es, Et, eO, nw, nx, ny, nz, nA, Eu, a0, nB, nC, hI, nD int32
	var eh, nE, Ev, Ew, Ex, nF, nG, ei, nH, Ey, Ez, EA, eP, nI, nJ, nK int32
	var nL, nM, EB, EC, c7, nN, ED, nO, ej, nP, EE, EF, EG, eQ, nQ, nR int32
	var nS, nT, i6, EH, EI, EJ, EK, EL, EM, cg, EN, nU, EO, nV, EP, EQ int32
	var c8, nW, nX, ER, ES, eR, ek, nY, nZ, n0, n1, n2, n3, ET, EU, EV int32
	var n4, n5, i7, EW, EX, EY, EZ, E0, E1, ch, E2, n6, E3, n7, E4, E5 int32
	var c9, n8, n9, E6, E7, eS, el, oa, ob, oc, od, oe, of, E8, E9, Fa int32
	var og, oh, i8, Fb, Fc, Fd, Fe, i9, Ff, Fg, Fh, Fi, Fj, Fk, ci, Fl int32
	var oi, Fm, oj, Fn, Fo, a1, ok, ol, om, on, Fp, Fq, au, ja, Fr, oo int32
	var op, Fs, Ft, Fu, Fv, Fw, Fx, Fy, Fz, FA, FB, FC, hJ, FD, jb, hK int32
	var oq, aG, FE, FF, av, or, os, jc, FG, ot, ou, FH, FI, FJ, FK, FL int32
	var FM, FN, FO, FP, FQ, FR, hL, jd, FS, hM, je, ov, a2, jf, FT, FU int32
	var FV, ow, ox, FW, FX, oy, oz, oA, oB, oC, eT, oD, oE, oF, oG, em int32
	var oH, oI, oJ, oK, oL, oM, FY, FZ, F0, oN, oO, F1, F2, cj, F3, oP int32
	var F4, oQ, F5, F6, da, oR, oS, F7, F8, eU, en, oT, oU, oV, oW, oX int32
	var oY, F9, Ga, Gb, oZ, o0, aw, o1, hN, o2, Gc, Gd, Ge, o3, o4, Gf int32
	var Gg, Gh, o5, o6, Gi, Gj, Gk, o7, eV, Gl, Gm, Gn, Go, ck, o8, Gp int32
	var eW, jg, o9, Gq, Gr, Gs, pa, pb, Gt, Gu, cl, Gv, pc, Gw, pd, Gx int32
	var Gy, db, pe, pf, jh, pg, O, ph, pi, pj, f, eX, pk, pl, i, hO int32
	var ji, pm, Gz, GA, d, eY, pn, GB, GC, po, pp, jj, GD, GE, cm, GF int32
	var pq, GG, pr, GH, GI, cn, ps, pt, bv, pu, pv, GJ, GK, GL, pw, px int32
	var GM, GN, GO, jk, eZ, GP, GQ, GR, GS, co, GT, GU, jl, py, e0, dc int32
	var pz, pA, pB, pC, GV, GW, GX, pD, GY, GZ, pE, pF, jm, pG, pH, jn int32
	var G4, G5, cp, Ha, pI, Hb, pJ, Hc, Hd, cq, pK, pL, cr, pM, pN, He int32
	var Hf, Hg, jo, e1, Hh, Hi, Hj, Hk, dd, Hl, e2, de, pO, pP, pQ, pR int32
	var Hm, Hn, Ho, pS, Hp, Hq, pT, pU, jp, pV, pW, jq, Hr, Hs, cs, Ht int32
	var pX, Hu, pY, Hv, Hw, ct, pZ, p0, bw, p1, p2, Hx, Hy, Hz, p3, p4 int32
	var HA, HB, HC, jr, e3, HD, HE, HF, HG, df, HH, e4, dg, p5, p6, p7 int32
	var p8, HI, HJ, HK, p9, HL, HM, qa, qb, js, qc, qd, jt, HN, HO, cu int32
	var HP, qe, HQ, qf, HR, HS, cv, qg, qh, a3, qi, qj, HT, HU, HV, qk int32
	var ql, HW, HX, HY, qm, qn, HZ, H0, H1, ju, e5, H2, H3, H4, H5, dh int32
	var H6, e6, di, qo, qp, qq, qr, H7, H8, H9, qs, Ia, Ib, qt, qu, jv int32
	var qv, qw, jw, Ic, Id, cw, Ie, qx, If, qy, Ig, Ih, cx, qz, qA, aL int32
	var qB, qC, Ii, Ij, Ik, qD, qE, Il, Im, In, qF, qG, Io, Ip, Iq, qH int32
	var qI, Ir, Is, It, jx, e7, Iu, Iv, Iw, Ix, cy, Iy, Iz, jy, qJ, e8 int32
	var dj, qK, qL, qM, qN, IA, IB, IC, qO, ID, IE, qP, qQ, jz, qR, qS int32
	var a4, qT, qU, IF, IG, IH, qV, qW, II, IJ, IK, qX, qY, IL, IM, IN int32
	var jA, e9, IO, IP, IQ, IR, a5, IS, IT, jB, qZ, fa, IU, IV, IW, q0 int32
	var IX, IY, q1, q2, q3, jC, IZ, I0, cz, I1, q4, I2, q5, I3, I4, cA int32
	var q6, q7, bx, q8, q9, I5, I6, I7, ra, rb, I8, I9, Ja, jD, fb, Jb int32
	var Jc, Jd, Je, dk, Jf, fc, dl, rc, rd, re, rf, Jg, Jh, Ji, rg, Jj int32
	var Jk, rh, ri, rj, jE, Jl, Jm, cB, Jn, rk, Jo, rl, Jp, Jq, cC, rm int32
	var rn, cD, ro, rp, Jr, Js, Jt, jF, fd, Ju, Jv, Jw, Jx, dm, Jy, fe int32
	var dn, rq, rr, rs, rt, Jz, JA, JB, ru, JC, JD, rv, rw, rx, jG, JE int32
	var JF, cE, JG, ry, JH, rz, JI, JJ, cF, rA, rB, a6, rC, rD, JK, JL int32
	var JM, rE, rF, JN, JO, JP, rG, rH, JQ, JR, JS, jH, ff, JT, JU, JV int32
	var JW, cG, JX, JY, jI, rI, fg, do, rJ, rK, rL, rM, JZ, J0, J1, rN int32
	var J2, J3, rO, rP, rQ, jJ, J4, J5, cH, J6, rR, J7, rS, J8, J9, by int32
	var rT, rU, ax, rV, rW, Ka, Kb, Kc, rX, rY, Kd, Ke, Kf, rZ, r0, Kg int32
	var Kh, Ki, r1, r2, Kj, Kk, Kl, r3, r4, Km, Kn, Ko, jK, fh, Kp, Kq int32
	var Kr, Ks, cI, Kt, Ku, jL, r5, fi, dp, r6, r7, r8, r9, Kv, Kw, Kx int32
	var sa, Ky, Kz, sb, sc, sd, cJ, se, sf, KA, KB, KC, jM, fj, KD, KE int32
	var KF, KG, bz, KH, fk, KI, KJ, KK, sg, KL, KM, sh, si, jN, sj, sk int32
	var aM, sl, sm, KN, KO, KP, sn, so, KQ, KR, KS, sp, sq, KT, KU, KV int32
	var sr, ss, KW, KX, KY, jO, fl, KZ, K0, K1, K2, bA, K3, fm, K4, K5 int32
	var K6, st, K7, K8, su, sv, sw, K9, La, dq, Lb, sx, Lc, Ld, Le, sy int32
	var sz, sA, sB, sC, sD, sE, sF, Lf, P, sG, H, jP, sH, sI, I, hP int32
	var jQ, sJ, Lg, Lh, C, sK, Li, Lj, sL, sM, Lk, Ll, sN, sO, sP, Lm int32
	var Ln, sQ, sR, Lo, Lp, sS, sT, sU, Lq, Lr, sV, sW, Ls, Lt, sX, sY int32
	var sZ, Lu, Lv, s0, jR, cK, s1, s2, Lw, Lx, Ly, fn, Lz, LA, LB, LC int32
	var cL, LD, fo, dr, hQ, s3, s4, LE, LF, LG, s5, LH, LI, s6, s7, s8 int32
	var cM, s9, ta, LJ, LK, LL, jS, fp, LM, LN, LO, LP, ds, LQ, fq, tb int32
	var LR, LS, dt, tc, td, LT, LU, LV, te, LW, LX, tf, tg, th, cN, ti int32
	var tj, LY, LZ, L0, jT, fr, L3, L5, L7, Ma, du, Mb, fs, tk, Mc, Md int32
	var dv, tl, tm, Me, Mf, Mg, tn, Mh, Mi, to, tp, tq, Mj, Mk, dw, Ml int32
	var tr, Mm, Mn, Mo, ts, tt, tu, tv, tw, tx, ty, tz, Mp, Mq, cO, Mr int32
	var tA, Ms, tB, Mt, Mu, eo, tC, tD, ep, tE, tF, jU, tG, Mv, Mw, Mx int32
	var tH, tI, My, Mz, dx, MA, eq, er, tJ, tK, tL, tM, tN, tO, Q, hR int32
	var tP, tQ, tR, j, tS, tT, tU, l, hS, jV, tV, MB, MC, c, tW, MD int32
	var ME, tX, tY, bB, tZ, t0, MF, MG, MH, t1, t2, MI, MJ, MK, jW, ft int32
	var ML, MM, MN, MO, a7, MP, MQ, jX, t3, fu, MR, MS, MT, t4, MU, MV int32
	var t5, t6, t7, t8, bC, t9, ua, MW, MX, MY, ub, uc, MZ, M0, M1, jY int32
	var fv, M2, M3, M4, M5, bD, M6, fw, M7, M8, M9, ud, Na, Nb, ue, uf int32
	var ug, bE, uh, ui, Nc, Nd, Ne, uj, uk, Nf, Ng, Nh, jZ, fx, Ni, Nj int32
	var Nk, Nl, bF, Nm, fy, Nn, No, Np, ul, Nq, Nr, um, un, uo, up, cP int32
	var uq, ur, Ns, Nt, Nu, j0, fz, Nv, Nw, Nx, Ny, bG, Nz, fA, NA, NB int32
	var NC, us, ND, NE, ut, uu, uv, cQ, uw, ux, NF, NG, NH, j1, fB, NI int32
	var NJ, NK, NL, bH, NM, fC, NN, NO, NP, uy, NQ, NR, uz, uA, uB, uC int32
	var cR, uD, uE, NS, NT, NU, j2, fD, NV, NW, NX, NY, bI, NZ, fE, N0 int32
	var N1, N2, uF, N3, N4, uG, uH, uI, a8, uJ, uK, uL, N5, N6, N7, uM int32
	var uN, N8, N9, Oa, uO, uP, Ob, Oc, Od, j3, fF, Oe, Of, Og, Oh, bJ int32
	var Oi, fG, Oj, Ok, Ol, uQ, Om, On, uR, uS, uT, uU, a9, uV, uW, uX int32
	var Oo, Op, Oq, uY, uZ, Or, Os, Ot, u0, u1, Ou, Ov, Ow, j4, fH, Ox int32
	var Oy, Oz, OA, bK, OB, fI, OC, OD, OE, u2, OF, OG, u3, u4, u5, bL int32
	var u6, u7, u8, OH, OI, OJ, u9, va, OK, OL, OM, j5, fJ, ON, OO, OP int32
	var OQ, bM, OR, fK, OS, OT, OU, vb, OV, OW, vc, vd, ve, vf, cS, vg int32
	var vh, vi, OX, OY, OZ, j6, fL, O0, O1, O2, O3, bN, O4, fM, O5, O6 int32
	var O7, vj, O8, O9, vk, vl, vm, bO, vn, vo, vp, Pa, Pb, Pc, j7, vq int32
	var Pd, Pe, Pf, fN, Pg, Ph, Pi, Pj, cT, Pk, fO, dy, vr, vs, Pl, Pm int32
	var Pn, vt, Po, Pp, vu, vv, vw, cU, vx, vy, vz, Pq, Pr, Ps, fP, Pt int32
	var Pu, Pv, Pw, cV, Px, fQ, dz, vA, vB, Py, Pz, PA, vC, PB, PC, vD int32
	var vE, vF, cW, vG, vH, vI, PD, PE, PF, j8, fR, PG, PH, PI, PJ, bP int32
	var PK, fS, PL, PM, PN, vJ, PO, PP, vK, vL, vM, vN, cX, vO, vP, vQ int32
	var PQ, PR, PS, j9, fT, PT, PU, PV, PW, bQ, PX, fU, PY, PZ, P0, vR int32
	var P1, P2, vS, hT, vT, vU, cY, vV, vW, vX, P3, P4, P5, ka, fV, P6 int32
	var P7, P8, P9, bR, Qa, fW, Qb, Qc, Qd, vY, Qe, Qf, vZ, v0, v1, v2 int32
	var Qg, Qh, dA, v3, Qi, v4, v5, Qj, Qk, Ql, v6, v7, v8, v9, wa, wb int32
	var wc, wd, Qm, Qn, cZ, Qo, we, Qp, wf, Qq, Qr, es, wg, wh, et, wi int32
	var wj, wk, wl, Qs, Qt, Qu, wm, wn, kb, Qv, Qw, Qx, Qy, kc, Qz, QA int32
	var QB, QC, wo, wp, wq, QD, QE, eu, wr, QF, ev, ws, wt, R, wu, wv int32
	var ww, F, wx, wy, wz, wA, G, kd, wB, QG, QH, k, wC, QI, QJ, wD int32
	var wE, ba, J, wF, wG, QK, QL, QM, wH, wI, QN, QO, QP, wJ, wK, QQ int32
	var QR, QS, wL, wM, QT, QU, QV, wN, wO, QW, QX, QY, ke, wP, QZ, Q0 int32
	var Q1, fX, Q2, Q3, Q4, Q5, af, Q6, hU, Q7, Q8, wQ, Q9, Ra, wR, Rb int32
	var Rc, Rd, wS, Re, Rf, fY, wT, Rg, Rh, Ri, wU, wV, hV, bS, wW, wX int32
	var Rj, Rk, Rl, kf, fZ, Rm, Rn, Ro, Rp, bT, Rq, f0, Rr, Rs, Rt, wY int32
	var Ru, Rv, wZ, w0, kg, w1, w2, hW, c0, w3, w4, Rw, Rx, Ry, kh, f1 int32
	var Rz, RA, RB, RC, dB, RD, f2, w5, RE, RF, dC, w6, w7, RG, RH, RI int32
	var w8, RJ, RK, w9, xa, ki, xb, xc, f3, bU, xd, xe, RL, RM, RN, kj int32
	var f4, RO, RP, RQ, RR, dD, RS, f5, xf, RT, RU, dE, xg, xh, RV, RW int32
	var RX, xi, RY, RZ, xj, xk, kk, xl, xm, f6, bV, xn, xo, R0, R1, R2 int32
	var kl, f7, R3, R4, R5, R6, dF, R7, f8, xp, R8, R9, dG, xq, xr, Sa int32
	var Sb, Sc, xs, Sd, Se, xt, xu, km, xv, xw, hX, c1, xx, xy, Sf, Sg int32
	var Sh, kn, f9, Si, Sj, Sk, Sl, dH, Sm, ga, xz, Sn, So, dI, xA, xB int32
	var Sp, Sq, Sr, xC, Ss, St, xD, xE, ko, xF, xG, gb, bW, xH, xI, Su int32
	var Sv, Sw, kp, gc, Sx, Sy, Sz, SA, dJ, SB, gd, xJ, SC, SD, dK, xK int32
	var xL, SE, SF, SG, xM, SH, SI, xN, xO, kq, xP, xQ, ge, bX, xR, xS int32
	var SJ, SK, SL, kr, gf, SM, SN, SO, SP, dL, SQ, gg, xT, SR, SS, dM int32
	var xU, xV, ST, SU, SV, xW, SW, SX, xX, xY, ks, xZ, x0, gh, aN, x1 int32
	var x2, SY, SZ, S0, x3, x4, S1, S2, S3, kt, gi, S4, S5, S6, S7, bY int32
	var S8, gj, S9, Ta, Tb, x5, Tc, Td, x6, x7, ku, x8, x9, gk, aO, ya int32
	var yb, Te, Tf, Tg, yc, yd, Th, Ti, Tj, kv, gl, Tk, Tl, Tm, Tn, bZ int32
	var To, gm, Tp, Tq, Tr, ye, Ts, Tt, yf, yg, kw, yh, yi, hY, b0, yj int32
	var yk, Tu, Tv, Tw, kx, gn, Tx, Ty, Tz, TA, b1, TB, gp, TC, TD, TE int32
	var yl, TF, TG, ym, yn, ky, yo, yp, TH, TI, dN, TJ, yq, yr, TK, TL int32
	var TM, ys, yt, yu, yv, yw, yx, yy, yz, TN, TO, ew, hZ, yA, S, yB int32
	var yC, yD, yE, D, yF, yG, E, kz, yH, TP, TQ, e, yI, TR, TS, kA int32
	var yJ, yK, kB, b2, yL, yM, TT, TU, TV, yN, yO, TW, TX, TY, kC, gq int32
	var TZ, T1, T2, T3, b3, T4, gr, T5, T6, T7, yP, T8, T9, yQ, h0, yR int32
	var yS, h1, b4, yT, yU, Ua, Ub, Uc, kD, gs, Ud, Ue, Uf, Ug, b5, Uh int32
	var gt, Ui, Uj, Uk, yV, Ul, Um, yW, yX, yY, yZ, kE, c2, y0, y1, Un int32
	var Uo, Up, kF, gu, Uq, Ur, Us, Ut, b6, Uu, gv, Uv, Uw, Ux, y2, Uy int32
	var Uz, y3, h2, y4, y5, gw, aP, y6, y7, UA, UB, UC, y8, y9, UD, UE int32
	var UF, kG, gx, UG, UH, UI, UJ, bb, UK, UL, kH, za, gy, UM, UN, UO int32
	var zb, UP, UQ, zc, zd, ze, zf, kI, b7, zg, zh, UR, US, UT, zi, zj int32
	var UU, UV, UW, kJ, gz, UX, UY, UZ, U0, b8, U1, gA, U2, U3, U4, zk int32
	var U5, U6, zl, h3, zm, zn, ex, ay, zo, zp, U7, U8, U9, zq, zr, Va int32
	var Vb, Vc, zs, Vd, Ve, Vf, gB, zt, Vg, Vh, Vi, Vj, b9, Vk, gC, Vl int32
	var Vm, Vn, zu, Vo, Vp, zv, zw, zx, zy, kK, aQ, zz, zA, Vq, Vr, Vs int32
	var zB, zC, Vt, Vu, Vv, zD, zE, Vw, Vx, Vy, zF, zG, Vz, VA, VB, kL int32
	var gD, VC, VD, VE, VF, bc, VG, VH, kM, zH, gE, VI, VJ, VK, zI, VL int32
	var VM, zJ, h4, zK, zL, ey, az, zM, VN, VO, VP, zN, VQ, VR, VS, zO int32
	var VT, VU, VV, gF, zP, VW, VX, VY, VZ, bd, V0, V1, kN, zQ, gG, V2 int32
	var V3, V4, zR, V5, V6, zS, zT, zU, zV, kO, ca, zW, zX, V7, V8, V9 int32
	var zY, zZ, Wa, Wb, Wc, kP, gH, Wd, We, Wf, Wg, cb, Wh, gI, Wi, Wj int32
	var Wk, z0, Wl, Wm, z1, h5, z2, z3, ez, aA, z4, Wn, Wo, Wp, z5, Wq int32
	var Wr, Ws, z6, Wt, Wu, Wv, gJ, z7, Ww, Wx, Wy, Wz, be, WA, WB, kQ int32
	var z8, gK, WC, WD, WE, z9, WF, WG, Aa, Ab, Ac, Ad, kR, aH, Ae, Af int32
	var WH, WI, WJ, Ag, Ah, WK, WL, WM, Ai, Aj, WN, WO, WP, Ak, Al, WQ int32
	var WR, WS, Am, An, WT, WU, WV, kS, gL, WW, WX, WY, WZ, bf, W0, W1 int32
	var kT, Ao, gM, W2, W3, W4, Ap, W5, W6, Aq, h6, Ar, As, h7, cc, At int32
	var W7, W8, W9, gN, Au, Xa, Xb, Xc, Xd, cd, Xe, gO, Xf, Xg, Xh, Av int32
	var Xi, Xj, Aw, Ax, Ay, Az, Xk, Xl, dO, Xm, AA, AB, Xn, Xo, Xp, AC int32
	var AD, AE, AF, AG, AH, AI, AJ, kU, Xq, Xr, Xs, Xt, kV, Xu, Xv, Xw int32
	var Xx, Xy, Xz, bg, h8, XA, XB, ce, XC, XD, c3, XE, XF, dP, XG, XH int32
	var eA, XI, kW, XJ, dQ, AK, eB, AL, AM, AN, AO, AP, AQ, AR, AS, AT int32
	var AU, AV, AW, gP, AX, AY, AZ, A0, A1, A2, A3, XK, XL, XM, A4, A5 int32
	var XN, XO, eC, XP, XQ, gQ, eD, A6, A7, A8, A9, Ba, Bb, XR, XS, XT int32
	var Bc, Bd, aR, Be, kX, Bf, XU, XV, XW, Bg, Bh, XX, XY, XZ, kY, gR int32
	var X0, X1, X2, X3, c4, X4, gS, Bi, Bj, X5, X6, X7, Bk, Bl, Bm, Bn int32
	var Bo, Bp, cf, Bq, Br, X8, X9, Ya, Bs, Bt, Yb, Yc, Yd, kZ, gT, Ye int32
	var Yf, Yg, Yh, c5, Yi, gU, Bu, Bv, Yj, Yk, Yl, Bw, Bx, eE, By, Bz int32
	var Ym, Yn, Yo, BA, BB, k0, BC, eF, k1, gV, k2, BD, aS, BE, BF, k3 int32
	var k4, k5, k6, k7, k8, k9, la, aB, aC, BG, eG, eH, BH, eI, eJ, eK int32
	var lb, K, L, N, aT, BI, BJ, BK, BL, BM, lc, BN, ld, h9, ia, BO int32
	var BP, BQ, le, lf, lg, BR, BS, gW, gX, gY, lh, BT, li, BU, BV, BW int32
	var BX, T, U, V, W, X, ag, ah, ai, aj, ak, al, BY, BZ, B0, B1 int32
	var B2, lj, lk, ll, lm, am, an, ao, ap, aq, n, o, p, q, r, s int32
	var gZ, aU, aV, aW, aX, aY, aZ, ln, B3, bh, bi, bj, bk, bl, bm, lo int32
	var g0, B4, ib, B5, B6, B7, B8, lp, lq, ic, g1, lr, ls, lt, lu, B9 int32
	var id, lv, Ca, lw, Cb, Cc, Cd, Ce, Cf, lx, ly, lz, lA, lB, lC, Cg int32
	var Y, Z, aa, ab, ac, ad, ae, Ch, ie, ig, ih, lD, Ci, Cj, ii, ij int32
	var ik, Ck, lE, lF, lG, lH, Cl, Cm, Cn, Co, Cp, Cq, Cr, Cs, lI, lJ int32
	var lK, g2, il, im, in, lL, lM, lN, lO, lP, g3, g4, lQ, lR, lS, lT int32
	var g5, aI, aJ, aK, Ct, io, ip, iq, ir, is, Cu, bn, bo, bp, bq, br int32
	var bs, bt, Cv, u, t, v, w, x, y, z, A, B, Cw, Cx, lU, lV int32
	var lW, lX, lY, lZ, l1, l2, it, iu, iv, iw, ix, iy, iz, iA, Cy, Cz int32
	var g6, g7, g8, g9, ha, hb, hc, dR, dS, dT, dU, dV, dW, dX, CA, CB int32
	var hd, he, hf, hg, hh, hi, dY, dZ, d0, d1, d2, d3, CC, CD, hj, hk int32
	var hl, hm, hn, ho, hp, hq, hr, hs, CE, CF, ht, hu, d4, hv, CG, CH int32
	var aD, aE, aF, CI, CJ, hw, hx, iB, iC, CK, CL, CM, Yp, Yq, Yr, l3 int32
	var l4, CN, CO, g, h, Ys, CP, Yt, Yu, l5, CQ, iD, Yv, CR, CS, Yw int32
	var Yx, Yy, Yz, YA, YB, CT, l6 int32
	var YC, YD, YE int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = C3, Gp, GT, Hl, HH, H6, Iy, IS, Jf, Jy, JX, Kt, KH, K3, Lb, LD
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = LQ, Mb, Ml, MP, M6, Nm, Nz, NM, NZ, Oi, OB, OR, O4, Pk, Px, PK
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = PX, Qa, Qi, Q6, Rq, RD, RS, R7, Sm, SB, SQ, S8, To, TB, TJ, T4
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = Uh, Uu, UK, U1, Vk, VG, V0, Wh, WA, W0, Xe, Xm, X4, Yi
	CU = m.G0
	b = CU - 288
	m.G0 = b
	CV = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(CV)+uint32(_consts[0])))
	if l7 == 0 {
		goto eY
	}
	if l7 != l0 {
		goto eZ
	}
	l6 = 0
bh:
	m.G0 = b + 288
	return l6
eY:
	l8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < l8 {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l8 + 1
e0:
	l9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[0]))) = l0
	hy = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[1]))) = hy
	iE = 0
	if hy != 0 {
		goto e1
	}
	g = iE
	h = 1
a:
	Ys = m.G1
	CP = *(*int32)(unsafe.Add(a, uint32(Ys)+uint32(_consts[0])))
	if CP == 0 {
		goto e2
	}
	Yt = m.G1
	Yu = *(*int32)(unsafe.Add(a, uint32(Yt)+uint32(_consts[1])))
	if g^1|base.B2i32(Yu == 0) != 0 {
		iD = CP
		goto e3
	}
	l5 = m.G1
	Fn1707(m, l5+49995, h, l5+3009)
	a = m.M
	CQ = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[0])))
	if CQ == 0 {
		goto r
	}
	iD = CQ
e3:
	Yv = m.G1
	*(*int32)(unsafe.Add(a, uint32(Yv)+uint32(_consts[0]))) = 0
	CR = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < CR {
		goto r
	}
	CS = CR + -1
	*(*int32)(unsafe.Add(a, uint32(iD))) = CS
	if CS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, iD)
	a = m.M
r:
	YA = m.G1
	YB = *(*int32)(unsafe.Add(a, uint32(YA)+uint32(_consts[0])))
	if YB != 0 {
		goto e4
	}
	CT = -1
e5:
	l6 = CT
	goto bh
eZ:
	CW = m.G1
	CX = m.G6
	CY = *(*int32)(unsafe.Add(a, uint32(CX)))
	m.Env.PyErr_SetString(m, CY, CW+120448)
	a = m.M
	l6 = -1
	goto bh
e1:
	ma = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < ma {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(hy))) = ma + 1
e6:
	mb = m.G1
	mc = m.Env.PyImport_AddModuleRef(m, mb+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[2]))) = mc
	if mc == 0 {
		g = iE
		h = 1
		goto a
	}
	md = m.G1
	me = m.Env.PyImport_AddModuleRef(m, md+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[3]))) = me
	if me == 0 {
		g = iE
		h = 1
		goto a
	}
	mf = 0
	iF = m.G1
	CZ = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[0])))
	C0 = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[2])))
	C1 = m.Env.PyObject_SetAttrString(m, CZ, iF+93996, C0)
	a = m.M
	if !(mf <= C1) {
		g = mf
		h = 1
		goto a
	}
	C2 = m.G7
	iG = *(*int32)(unsafe.Add(a, uint32(C2)))
	if iG&-65536 == 51314688 {
		goto e7
	}
	mg = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(iG) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(iG)>>(uint(mg)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	iH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iH + 50000
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = iH + 53884
	mh = b + 80
	C3 = m.Env.PyOS_snprintf(m, mh, int32(200), iH+71310, b+mg)
	a = m.M
	mi = 1
	iI = 0
	C4 = m.Env.PyErr_WarnEx(m, iI, mh, mi)
	a = m.M
	if C4 < iI {
		g = iI
		h = mi
		goto a
	}
e7:
	mj = 0
	C5 = m.G1
	mk = m.Env.PyTuple_New(m, mj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[4]))) = mk
	if mk == 0 {
		g = mj
		h = 1
		goto a
	}
	ml = 0
	mm = m.G1
	mn = m.Env.PyBytes_FromStringAndSize(m, mm+122704, ml)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[5]))) = mn
	if mn == 0 {
		g = ml
		h = 1
		goto a
	}
	mo = 0
	mp = m.G1
	mq = m.Env.PyUnicode_FromStringAndSize(m, mp+122704, mo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[6]))) = mq
	if mq == 0 {
		g = mo
		h = 1
		goto a
	}
	iJ = 0
	ar = m.Env.PyBytes_FromStringAndSize(m, iJ, int32(7024))
	a = m.M
	if ar == iJ {
		g = iJ
		h = 1
		goto a
	}
	eL = ar + 16
	mr = 0
	ms = mr
	iK = mr
e8:
	C6 = m.G1
	C7 = int32(*(*uint8)(unsafe.Add(a, uint32(C6+197664+iK))))
	d5 = ms
	hz = C7 | 65280
	c6 = iK + 1
e9:
	if hz&1 == 0 {
		goto fa
	}
	C8 = m.G1
	C9 = int32(*(*uint8)(unsafe.Add(a, uint32(C8+197664+c6))))
	*(*uint8)(unsafe.Add(a, uint32(eL+d5))) = uint8(C9)
	mt = 1
	hB = d5 + mt
	hC = c6 + mt
fb:
	if 7024 <= uint32(hB) {
		goto fc
	}
	if hz&512 == 0 {
		ms = hB
		iK = hC
		goto e8
	}
	d5 = hB
	hz = int32(uint32(hz) >> 1)
	c6 = hC
	goto e9
fc:
	if hC != 4304 {
		goto fd
	}
	iP = 0
	iQ = iP
	hD = iP
	iR = iP
fe:
	Dd = m.G1
	De = int32(*(*uint16)(unsafe.Add(a, uint32(Dd+196368+hD))))
	mx = De & 511
	my = 0
	hE = m.Env.PyUnicode_DecodeUTF8(m, eL+iQ, mx, my)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hE
	if hE == my {
		hF = hE
		goto bi
	}
	if uint32(iR) < 60 {
		hF = hE
		goto bi
	}
	m.Env.PyUnicode_InternInPlace(m, b+80)
	a = m.M
	Df = *(*int32)(unsafe.Add(a, uint32(b)+80))
	hF = Df
bi:
	if hF != 0 {
		goto ff
	}
	mz = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < mz {
		goto bj
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = mA
	if mA != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bj:
	g = 0
	h = 1
	goto a
fa:
	mu = c6 + 2
	Da = m.G1
	mv = Da + 197664 + c6
	mw = int32(*(*int8)(unsafe.Add(a, uint32(mv))))
	iL = mw & 255
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(mv+1))))
	if mw <= -1 {
		goto fg
	}
	iM = mu
	hA = eM
	iN = iL
bk:
	iO = hA + 3
	if iO == 0 {
		goto fh
	}
	base.MemoryCopy(m, eL+d5, eL+(d5-(iN+hA))+-3, iO)
fh:
	hB = iO + d5
	hC = iM
	goto fb
fg:
	if !(base.I32_extend8_s(eM) < 0) {
		iM = mu
		hA = eM & 31
		iN = eM<<2&384 + iL
		goto bk
	}
	Db = m.G1
	Dc = int32(*(*uint8)(unsafe.Add(a, uint32(Db+197664+c6+2))))
	iM = c6 + 3
	hA = Dc
	iN = eM<<7&16256 + iL
	goto bk
fd:
	Yp = m.G1
	Yq = m.G6
	Yr = *(*int32)(unsafe.Add(a, uint32(Yq)))
	m.Env.PyErr_SetString(m, Yr, Yp+70322)
	a = m.M
	l3 = 0
	l4 = 1
	CN = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < CN {
		g = l3
		h = l4
		goto a
	}
	CO = CN + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = CO
	if CO != 0 {
		g = l3
		h = l4
		goto a
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	g = l3
	h = l4
	goto a
fi:
	iS = mB
	hG = -220
fj:
	mD = m.G1
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(mD+197440+hG+220))))
	mF = m.Env.PyBytes_FromStringAndSize(m, eL+iS, mE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mD+911060+hG+1640))) = mF
	if mF != 0 {
		goto fk
	}
	iT = 0
	iU = 1
	mG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < mG {
		g = iT
		h = iU
		goto a
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = mH
	if mH != 0 {
		g = iT
		h = iU
		goto a
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	g = iT
	h = iU
	goto a
ff:
	Dg = m.G1
	*(*int32)(unsafe.Add(a, uint32(Dg+911060+hD+348))) = hF
	mB = iQ + mx
	mC = iR + 1
	if mC != 268 {
		iQ = mB
		hD = hD + 4
		iR = mC
		goto fe
	}
	goto fi
fl:
	mJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < mJ {
		goto bl
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = mK
	if mK != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bl:
	iV = 348
fm:
	mL = 1
	Dh = m.G1
	Di = *(*int32)(unsafe.Add(a, uint32(Dh+911060+iV)))
	Dj = m.Env.PyObject_Hash(m, Di)
	a = m.M
	if Dj == -1 {
		goto fn
	}
	mM = iV + 4
	if mM == 1640 {
		goto fo
	}
	iV = mM
	goto fm
fk:
	mI = hG + 4
	if mI != 0 {
		iS = iS + mE
		hG = mI
		goto fj
	}
	goto fl
fo:
	bu = 0
	Dk = m.G1
	mN = m.Env.PyLong_FromLong(m, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Dk)+uint32(_consts[7]))) = mN
	if mN == bu {
		g = bu
		h = mL
		goto a
	}
	d6 = 1
	Dl = m.G1
	mO = m.Env.PyLong_FromLong(m, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Dl)+uint32(_consts[8]))) = mO
	if mO == 0 {
		g = bu
		h = d6
		goto a
	}
	Dm = m.G1
	mP = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Dm)+uint32(_consts[9]))) = mP
	if mP == 0 {
		g = bu
		h = d6
		goto a
	}
	Dn = m.G1
	mQ = m.Env.PyLong_FromLong(m, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Dn)+uint32(_consts[10]))) = mQ
	if mQ == 0 {
		g = bu
		h = d6
		goto a
	}
	Do = m.G1
	mR = m.Env.PyLong_FromLong(m, int32(8192))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Do)+uint32(_consts[11]))) = mR
	if mR == 0 {
		g = bu
		h = d6
		goto a
	}
	mS = m.G1
	mT = m.Env.PyLong_FromString(m, mS+201969, b+80, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[12]))) = mT
	if mT == 0 {
		g = bu
		h = d6
		goto a
	}
	Dp = *(*int32)(unsafe.Add(a, uint32(b)+80))
	mU = 1
	Dq = m.G1
	mV = m.Env.PyLong_FromString(m, Dp+mU, b+80, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Dq)+uint32(_consts[13]))) = mV
	if mV == 0 {
		g = bu
		h = mU
		goto a
	}
	Dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if Dr != 0 {
		goto j
	}
	Ds = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = Ds
	mW = 1
	eN = m.Env.PyTuple_Pack(m, mW, b)
	a = m.M
	if eN == 0 {
		goto fp
	}
	mX = m.G1
	mY = Fn1686(m, 0, mX+755544, eN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[14]))) = mY
	mZ = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < mZ {
		m1 = mY
		goto fq
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = m0
	if m0 != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
fr:
	Dt = m.G1
	Du = *(*int32)(unsafe.Add(a, uint32(Dt)+uint32(_consts[14])))
	m1 = Du
fq:
	if m1 != 0 {
		goto bm
	}
fp:
	Dv = m.Env.PyErr_Occurred(m)
	a = m.M
	if Dv == 0 {
		goto bm
	}
	g = 1
	h = mW
	goto a
fn:
	g = 0
	h = mL
	goto a
j:
	CM = 1
	g = CM
	h = CM
	goto a
bm:
	Dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if Dw != 0 {
		goto j
	}
	iW = m.G1
	Dx = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[14])))
	m2 = Fn1686(m, Dx, iW+755624, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[15]))) = m2
	if m2 != 0 {
		goto fs
	}
	Dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if Dy != 0 {
		goto j
	}
fs:
	Dz = m.G1
	DA = *(*int32)(unsafe.Add(a, uint32(Dz)+uint32(_consts[16])))
	if DA == 0 {
		goto ft
	}
	iX = m.G1
	DB = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[0])))
	DC = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[17])))
	DD = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[18])))
	DE = m.Env.PyObject_SetAttr(m, DB, DC, DD)
	a = m.M
	if DE < 0 {
		goto j
	}
ft:
	iY = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if iY == 0 {
		goto j
	}
	DF = m.G1
	DG = m.Env.PyDict_GetItemString(m, iY, DF+50000)
	a = m.M
	if DG != 0 {
		goto fu
	}
	m3 = m.G1
	DH = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[0])))
	DI = m.Env.PyDict_SetItemString(m, iY, m3+50000, DH)
	a = m.M
	if DI < 0 {
		goto j
	}
fu:
	DJ = Fn1687(m)
	a = m.M
	if DJ < 0 {
		goto j
	}
	DK = Fn1688(m)
	a = m.M
	if DK < 0 {
		goto j
	}
	DL = Fn1689(m)
	a = m.M
	if DL < 0 {
		goto j
	}
	DM = Fn1690(m)
	a = m.M
	if DM < 0 {
		goto j
	}
	DN = Fn1691(m)
	a = m.M
	if DN < 0 {
		goto j
	}
	as = 1
	DO = Fn1692(m)
	a = m.M
	if !(0 <= DO) {
		g = as
		h = 1
		goto a
	}
	iZ = 0
	DP = m.G1
	DQ = *(*int32)(unsafe.Add(a, uint32(DP)+uint32(_consts[19])))
	d7 = Fn1693(m, DQ, iZ, iZ)
	a = m.M
	if d7 == 0 {
		g = as
		h = 6
		goto a
	}
	m4 = m.G1
	DR = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[1])))
	DS = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[19])))
	DT = m.Env.PyDict_SetItem(m, DR, DS, d7)
	a = m.M
	if 0 <= DT {
		goto fv
	}
	aI = 6
	aJ = d7
	aK = iZ
k:
	Ct = 0
	io = aI
	ip = aJ
	iq = aK
	ir = Ct
	is = Ct
K:
	Cu = 0
	bn = io
	bo = ip
	bp = Cu
	bq = iq
	br = Cu
	bs = ir
	bt = is
q:
	Cv = 0
	u = bn
	t = bo
	v = bp
	w = bq
	x = br
	y = Cv
	z = bs
	A = Cv
	B = bt
c:
	Cw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Cw {
		goto bn
	}
	Cx = Cw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = Cx
	if Cx != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bn:
	lU = u
	lV = v
	lW = x
	lX = y
	lY = z
	lZ = A
	l1 = B
	l2 = w
fw:
	if lX == 0 {
		g6 = lU
		g7 = lV
		g8 = lW
		g9 = lY
		ha = lZ
		hb = l1
		hc = l2
		goto L
	}
	it = lU
	iu = lV
	iv = lW
	iw = lX
	ix = lY
	iy = lZ
	iz = l1
	iA = l2
fx:
	Cy = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < Cy {
		g6 = it
		g7 = iu
		g8 = iv
		g9 = ix
		ha = iy
		hb = iz
		hc = iA
		goto L
	}
	Cz = Cy + -1
	*(*int32)(unsafe.Add(a, uint32(iw))) = Cz
	if Cz != 0 {
		g6 = it
		g7 = iu
		g8 = iv
		g9 = ix
		ha = iy
		hb = iz
		hc = iA
		goto L
	}
	m.Env.X_Py_Dealloc(m, iw)
	a = m.M
	g6 = it
	g7 = iu
	g8 = iv
	g9 = ix
	ha = iy
	hb = iz
	hc = iA
L:
	if ha == 0 {
		hd = g6
		he = g7
		hf = g8
		hg = g9
		hh = hb
		hi = hc
		goto M
	}
	dR = g6
	dS = g7
	dT = g8
	dU = g9
	dV = ha
	dW = hb
	dX = hc
A:
	CA = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < CA {
		hd = dR
		he = dS
		hf = dT
		hg = dU
		hh = dW
		hi = dX
		goto M
	}
	CB = CA + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = CB
	if CB != 0 {
		hd = dR
		he = dS
		hf = dT
		hg = dU
		hh = dW
		hi = dX
		goto M
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
	hd = dR
	he = dS
	hf = dT
	hg = dU
	hh = dW
	hi = dX
M:
	if hf == 0 {
		hj = hd
		hk = he
		hl = hg
		hm = hh
		hn = hi
		goto N
	}
	dY = hd
	dZ = he
	d0 = hf
	d1 = hg
	d2 = hh
	d3 = hi
B:
	CC = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < CC {
		hj = dY
		hk = dZ
		hl = d1
		hm = d2
		hn = d3
		goto N
	}
	CD = CC + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = CD
	if CD != 0 {
		hj = dY
		hk = dZ
		hl = d1
		hm = d2
		hn = d3
		goto N
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
	hj = dY
	hk = dZ
	hl = d1
	hm = d2
	hn = d3
N:
	if hk == 0 {
		ht = hj
		hu = hl
		d4 = hm
		hv = hn
		goto O
	}
	ho = hj
	hp = hk
	hq = hl
	hr = hm
	hs = hn
bo:
	CE = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < CE {
		ht = ho
		hu = hq
		d4 = hr
		hv = hs
		goto O
	}
	CF = CE + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = CF
	if CF != 0 {
		ht = ho
		hu = hq
		d4 = hr
		hv = hs
		goto O
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
	ht = ho
	hu = hq
	d4 = hr
	hv = hs
O:
	if d4 == 0 {
		goto P
	}
	CG = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < CG {
		goto P
	}
	CH = CG + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = CH
	if CH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
P:
	if hu == 0 {
		hw = ht
		hx = hv
		goto Q
	}
	aD = ht
	aE = hu
	aF = hv
o:
	CI = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < CI {
		hw = aD
		hx = aF
		goto Q
	}
	CJ = CI + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = CJ
	if CJ != 0 {
		hw = aD
		hx = aF
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	hw = aD
	hx = aF
Q:
	if hx == 0 {
		g = as
		h = hw
		goto a
	}
	iB = hw
	iC = hx
fy:
	CK = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < CK {
		g = as
		h = iB
		goto a
	}
	CL = CK + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = CL
	if CL != 0 {
		g = as
		h = iB
		goto a
	}
	m.Env.X_Py_Dealloc(m, iC)
	a = m.M
	g = as
	h = iB
	goto a
fv:
	m5 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < m5 {
		goto bp
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = m6
	if m6 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
bp:
	i0 = 0
	DU = m.G1
	DV = *(*int32)(unsafe.Add(a, uint32(DU)+uint32(_consts[20])))
	d8 = Fn1693(m, DV, i0, i0)
	a = m.M
	if d8 == 0 {
		g = as
		h = 7
		goto a
	}
	m7 = m.G1
	DW = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[1])))
	DX = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[20])))
	DY = m.Env.PyDict_SetItem(m, DW, DX, d8)
	a = m.M
	if !(0 <= DY) {
		aI = 7
		aJ = d8
		aK = i0
		goto k
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < m8 {
		goto bq
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = m9
	if m9 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
bq:
	i1 = 0
	DZ = m.G1
	D0 = *(*int32)(unsafe.Add(a, uint32(DZ)+uint32(_consts[21])))
	d9 = Fn1693(m, D0, i1, i1)
	a = m.M
	if d9 == 0 {
		g = as
		h = 8
		goto a
	}
	na = m.G1
	D1 = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[1])))
	D2 = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[21])))
	D3 = m.Env.PyDict_SetItem(m, D1, D2, d9)
	a = m.M
	if !(0 <= D3) {
		aI = 8
		aJ = d9
		aK = i1
		goto k
	}
	nb = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < nb {
		goto br
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = nc
	if nc != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
br:
	i2 = 0
	D4 = m.G1
	D5 = *(*int32)(unsafe.Add(a, uint32(D4)+uint32(_consts[22])))
	ea = Fn1693(m, D5, i2, i2)
	a = m.M
	if ea == 0 {
		g = as
		h = 9
		goto a
	}
	nd = m.G1
	D6 = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[1])))
	D7 = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[23])))
	D8 = m.Env.PyDict_SetItem(m, D6, D7, ea)
	a = m.M
	if !(0 <= D8) {
		aI = 9
		aJ = ea
		aK = i2
		goto k
	}
	ne = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < ne {
		goto bs
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = nf
	if nf != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
bs:
	i3 = 0
	D9 = m.G1
	Ea = *(*int32)(unsafe.Add(a, uint32(D9)+uint32(_consts[24])))
	eb = Fn1693(m, Ea, i3, i3)
	a = m.M
	if eb == 0 {
		g = as
		h = 10
		goto a
	}
	ng = m.G1
	Eb = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[1])))
	Ec = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[24])))
	Ed = m.Env.PyDict_SetItem(m, Eb, Ec, eb)
	a = m.M
	if !(0 <= Ed) {
		aI = 10
		aJ = eb
		aK = i3
		goto k
	}
	nh = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < nh {
		goto bt
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = ni
	if ni != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
bt:
	hH = 0
	Ee = m.G1
	Ef = *(*int32)(unsafe.Add(a, uint32(Ee)+uint32(_consts[25])))
	ec = Fn1693(m, Ef, hH, hH)
	a = m.M
	if ec == 0 {
		g = as
		h = 11
		goto a
	}
	nj = m.G1
	Eg = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[1])))
	Eh = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[25])))
	Ei = m.Env.PyDict_SetItem(m, Eg, Eh, ec)
	a = m.M
	if !(0 <= Ei) {
		aI = 11
		aJ = ec
		aK = hH
		goto k
	}
	nk = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < nk {
		goto bu
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = nl
	if nl != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
bu:
	i4 = m.G1
	YC = *(*int64)(unsafe.Add(a, uint32(i4)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = YC
	Ej = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Ej
	Ek = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[28])))
	at = Fn1693(m, Ek, b+80, 3)
	a = m.M
	if at == 0 {
		g = as
		h = 12
		goto a
	}
	i5 = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[27])))
	nn = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[29])))
	ed = 12
	no = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[26])))
	ee = Fn1694(m, at, no)
	a = m.M
	if ee == 0 {
		aI = ed
		aJ = at
		aK = hH
		goto k
	}
	np = 0
	El = m.G1
	Em = *(*int32)(unsafe.Add(a, uint32(El)+uint32(_consts[1])))
	En = m.Env.PyDict_SetItem(m, Em, no, ee)
	a = m.M
	if En < np {
		lQ = ed
		lR = at
		lS = ee
		lT = np
		goto R
	}
	nq = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < nq {
		goto bv
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = nr
	if nr != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
bv:
	ef = Fn1694(m, at, nn)
	a = m.M
	if ef == 0 {
		g3 = ed
		g4 = at
		goto v
	}
	ns = 0
	Eo = m.G1
	Ep = *(*int32)(unsafe.Add(a, uint32(Eo)+uint32(_consts[1])))
	Eq = m.Env.PyDict_SetItem(m, Ep, nn, ef)
	a = m.M
	if Eq < ns {
		lQ = ed
		lR = at
		lS = ef
		lT = ns
		goto R
	}
	nt = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < nt {
		goto bw
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = nu
	if nu != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
bw:
	eg = Fn1694(m, at, nm)
	a = m.M
	if eg == 0 {
		g3 = ed
		g4 = at
		goto v
	}
	nv = 0
	Er = m.G1
	Es = *(*int32)(unsafe.Add(a, uint32(Er)+uint32(_consts[1])))
	Et = m.Env.PyDict_SetItem(m, Es, nm, eg)
	a = m.M
	if nv <= Et {
		goto fz
	}
	eO = 0
	u = ed
	t = at
	v = eO
	w = eO
	x = eO
	y = eg
	z = nv
	A = eO
	B = eO
	goto c
R:
	g5 = 0
	u = lQ
	t = lR
	v = g5
	w = g5
	x = g5
	y = lS
	z = lT
	A = g5
	B = g5
	goto c
v:
	aI = g3
	aJ = g4
	aK = 0
	goto k
fz:
	nw = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < nw {
		goto bx
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = nx
	if nx != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
bx:
	ny = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ny {
		goto by
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = nz
	if nz != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
by:
	nA = m.G1
	YD = *(*int64)(unsafe.Add(a, uint32(nA)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = YD
	Eu = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[31])))
	a0 = Fn1693(m, Eu, b+80, 2)
	a = m.M
	if a0 == 0 {
		g = as
		h = 14
		goto a
	}
	nB = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[32])))
	hI = 14
	nD = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[30])))
	eh = Fn1694(m, a0, nD)
	a = m.M
	if eh == 0 {
		g3 = hI
		g4 = a0
		goto v
	}
	nE = 0
	Ev = m.G1
	Ew = *(*int32)(unsafe.Add(a, uint32(Ev)+uint32(_consts[1])))
	Ex = m.Env.PyDict_SetItem(m, Ew, nD, eh)
	a = m.M
	if Ex < nE {
		lQ = hI
		lR = a0
		lS = eh
		lT = nE
		goto R
	}
	nF = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < nF {
		goto bz
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = nG
	if nG != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
bz:
	ei = Fn1694(m, a0, nC)
	a = m.M
	if ei == 0 {
		g3 = hI
		g4 = a0
		goto v
	}
	nH = 0
	Ey = m.G1
	Ez = *(*int32)(unsafe.Add(a, uint32(Ey)+uint32(_consts[1])))
	EA = m.Env.PyDict_SetItem(m, Ez, nC, ei)
	a = m.M
	if !(nH <= EA) {
		eP = 0
		u = hI
		t = a0
		v = eP
		w = eP
		x = eP
		y = ei
		z = nH
		A = eP
		B = eP
		goto c
	}
	nI = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < nI {
		goto bA
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = nJ
	if nJ != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
bA:
	nK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < nK {
		goto bB
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = nL
	if nL != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bB:
	nM = m.G1
	EB = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = EB
	EC = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[33])))
	c7 = Fn1693(m, EC, b+80, 1)
	a = m.M
	if c7 == 0 {
		g = 1
		h = 15
		goto a
	}
	nN = 15
	ED = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(ED)+uint32(_consts[22])))
	ej = Fn1694(m, c7, nO)
	a = m.M
	if ej == 0 {
		g3 = nN
		g4 = c7
		goto v
	}
	nP = 0
	EE = m.G1
	EF = *(*int32)(unsafe.Add(a, uint32(EE)+uint32(_consts[1])))
	EG = m.Env.PyDict_SetItem(m, EF, nO, ej)
	a = m.M
	if !(nP <= EG) {
		eQ = 0
		u = nN
		t = c7
		v = eQ
		w = eQ
		x = eQ
		y = ej
		z = nP
		A = eQ
		B = eQ
		goto c
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < nQ {
		goto bC
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = nR
	if nR != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
bC:
	nS = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < nS {
		goto bD
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = nT
	if nT != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
bD:
	i6 = m.G1
	EH = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[1])))
	EI = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[34])))
	EJ = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[35])))
	EK = m.Env.PyDict_SetItem(m, EH, EI, EJ)
	a = m.M
	if !(0 <= EK) {
		g = 1
		h = 28
		goto a
	}
	EL = m.G1
	EM = *(*int32)(unsafe.Add(a, uint32(EL)+uint32(_consts[21])))
	cg = Fn1695(m, EM)
	a = m.M
	if cg == 0 {
		goto bE
	}
	EN = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(EN)+uint32(_consts[36])))
	EO = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	nV = *(*int32)(unsafe.Add(a, uint32(EO)+72))
	if nV == 0 {
		goto fA
	}
	EP = m.T0[nV].(func(*base.Module, int32, int32) int32)(m, cg, nU)
	a = m.M
	c8 = EP
fB:
	if c8 != 0 {
		goto fC
	}
	il = 32
	im = cg
	in = 0
S:
	lL = il
	lM = 0
	lN = im
	lO = in
bF:
	lP = 0
	dR = lL
	dS = lP
	dT = lP
	dU = lM
	dV = lN
	dW = lP
	dX = lO
	goto A
bE:
	g = 1
	h = 32
	goto a
fA:
	EQ = m.Env.PyObject_GetAttr(m, cg, nU)
	a = m.M
	c8 = EQ
	goto fB
fC:
	nW = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < nW {
		goto bG
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = nX
	if nX != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
bG:
	ER = m.G1
	ES = *(*int32)(unsafe.Add(a, uint32(ER)+uint32(_consts[34])))
	eR = Fn1695(m, ES)
	a = m.M
	if eR != 0 {
		goto fD
	}
	gW = 32
	gX = 0
	gY = c8
C:
	lh = 0
	dY = gW
	dZ = gX
	d0 = gY
	d1 = lh
	d2 = lh
	d3 = lh
	goto B
bH:
	g = 1
	h = 42
	goto a
T:
	g2 = 0
	it = lI
	iu = g2
	iv = g2
	iw = lJ
	ix = g2
	iy = lK
	iz = g2
	iA = g2
	goto fx
bI:
	lI = Cr
	lJ = Cs
	lK = 0
	goto T
bJ:
	g = 1
	h = 47
	goto a
bK:
	Cq = 0
	dR = Cl
	dS = Cq
	dT = Cm
	dU = Cn
	dV = Co
	dW = Cq
	dX = Cp
	goto A
U:
	Cl = lE
	Cm = lF
	Cn = 0
	Co = lG
	Cp = lH
	goto bK
bL:
	g = 1
	h = 48
	goto a
D:
	Ck = 0
	io = ii
	ip = ij
	iq = Ck
	ir = ik
	is = Ck
	goto K
bM:
	lI = 60
	lJ = Ci
	lK = Cj
	goto T
E:
	lD = 0
	u = ie
	t = i
	v = lD
	w = lD
	x = d
	y = ig
	z = ih
	A = f
	B = lD
	goto c
f:
	Ch = 0
	u = Y
	t = Z
	v = Ch
	w = aa
	x = ab
	y = Ch
	z = ac
	A = ad
	B = ae
	goto c
V:
	Cg = 0
	Y = lB
	Z = i
	aa = Cg
	ab = d
	ac = Cg
	ad = f
	ae = lC
	goto f
W:
	lA = 0
	u = lx
	t = i
	v = ly
	w = lA
	x = d
	y = lA
	z = lA
	A = f
	B = lz
	goto c
bN:
	Cf = 0
	u = Cb
	t = i
	v = Cc
	w = Cf
	x = d
	y = Cf
	z = Cd
	A = f
	B = Ce
	goto c
X:
	Cb = 63
	Cc = bv
	Cd = cn
	Ce = lw
	goto bN
bO:
	Y = 73
	Z = i
	aa = cr
	ab = d
	ac = Ca
	ad = f
	ae = cq
	goto f
Y:
	Cb = 84
	Cc = bw
	Cd = ct
	Ce = lv
	goto bN
F:
	Y = 96
	Z = i
	aa = a3
	ab = d
	ac = id
	ad = f
	ae = cv
	goto f
Z:
	B9 = 0
	u = lr
	t = i
	v = ls
	w = B9
	x = d
	y = lt
	z = lu
	A = f
	B = B9
	goto c
w:
	lr = 108
	ls = aL
	lt = g1
	lu = cx
	goto Z
G:
	ie = 122
	ig = a4
	ih = ic
	goto E
aa:
	Y = 143
	Z = i
	aa = bx
	ab = d
	ac = lq
	ad = f
	ae = cA
	goto f
bP:
	lp = 0
	u = B6
	t = i
	v = B7
	w = lp
	x = d
	y = lp
	z = B8
	A = f
	B = lp
	goto c
bQ:
	lr = 153
	ls = cD
	lt = cC
	lu = B5
	goto Z
H:
	Y = 161
	Z = i
	aa = a6
	ab = d
	ac = ib
	ad = f
	ae = cF
	goto f
x:
	B4 = 0
	u = 171
	t = i
	v = ax
	w = B4
	x = d
	y = by
	z = g0
	A = f
	B = B4
	goto c
p:
	lo = 0
	u = bh
	t = bi
	v = bj
	w = lo
	x = bk
	y = lo
	z = bl
	A = bm
	B = lo
	goto c
bR:
	bh = 181
	bi = i
	bj = B3
	bk = d
	bl = cJ
	bm = f
	goto p
l:
	ln = 0
	u = aU
	t = aV
	v = ln
	w = ln
	x = aW
	y = aX
	z = aY
	A = aZ
	B = ln
	goto c
y:
	aU = 188
	aV = i
	aW = d
	aX = aM
	aY = gZ
	aZ = f
	goto l
b:
	Y = n
	Z = o
	aa = p
	ab = q
	ac = r
	ad = s
	ae = 0
	goto f
g:
	n = am
	o = an
	p = ao
	q = ap
	r = 0
	s = aq
	goto b
ab:
	am = lj
	an = lk
	ao = 0
	ap = ll
	aq = lm
	goto g
bS:
	n = BY
	o = BZ
	p = 0
	q = B0
	r = B1
	s = B2
	goto b
h:
	bn = ag
	bo = ah
	bp = 0
	bq = ai
	br = aj
	bs = ak
	bt = al
	goto q
e:
	ag = T
	ah = U
	ai = V
	aj = W
	ak = X
	al = 0
	goto h
bT:
	bh = 218
	bi = I
	bj = s1
	bk = H
	bl = C
	bm = cK
	goto p
bU:
	bn = 222
	bo = I
	bp = BX
	bq = cM
	br = H
	bs = C
	bt = 0
	goto q
bV:
	BW = 0
	bn = BU
	bo = I
	bp = BV
	bq = BW
	br = H
	bs = C
	bt = BW
	goto q
bW:
	li = 0
	u = 226
	t = I
	v = BT
	w = li
	x = H
	y = cN
	z = C
	A = li
	B = li
	goto c
bX:
	g = 1
	h = 231
	goto a
fD:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eR
	ek = Fn1696(m, c8, b+84, -2147483647)
	a = m.M
	nY = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < nY {
		goto bY
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = nZ
	if nZ != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
bY:
	n0 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < n0 {
		goto bZ
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = n1
	if n1 != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
bZ:
	if ek == 0 {
		goto bE
	}
	n2 = 0
	n3 = m.G1
	ET = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[1])))
	EU = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[37])))
	EV = m.Env.PyDict_SetItem(m, ET, EU, ek)
	a = m.M
	if !(n2 <= EV) {
		aI = 32
		aJ = ek
		aK = n2
		goto k
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < n4 {
		goto b0
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = n5
	if n5 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
b0:
	i7 = m.G1
	EW = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[1])))
	EX = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[38])))
	EY = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[39])))
	EZ = m.Env.PyDict_SetItem(m, EW, EX, EY)
	a = m.M
	if !(0 <= EZ) {
		g = 1
		h = 41
		goto a
	}
	E0 = m.G1
	E1 = *(*int32)(unsafe.Add(a, uint32(E0)+uint32(_consts[21])))
	ch = Fn1695(m, E1)
	a = m.M
	if ch == 0 {
		goto bH
	}
	E2 = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(E2)+uint32(_consts[36])))
	E3 = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	n7 = *(*int32)(unsafe.Add(a, uint32(E3)+72))
	if n7 == 0 {
		goto fE
	}
	E4 = m.T0[n7].(func(*base.Module, int32, int32) int32)(m, ch, n6)
	a = m.M
	c9 = E4
fF:
	if c9 != 0 {
		goto fG
	}
	il = 42
	im = ch
	in = 0
	goto S
fE:
	E5 = m.Env.PyObject_GetAttr(m, ch, n6)
	a = m.M
	c9 = E5
	goto fF
fG:
	n8 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < n8 {
		goto b1
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = n9
	if n9 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
b1:
	E6 = m.G1
	E7 = *(*int32)(unsafe.Add(a, uint32(E6)+uint32(_consts[38])))
	eS = Fn1695(m, E7)
	a = m.M
	if eS == 0 {
		Cr = 42
		Cs = c9
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eS
	el = Fn1696(m, c9, b+84, -2147483647)
	a = m.M
	oa = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < oa {
		goto b2
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = ob
	if ob != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
b2:
	oc = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < oc {
		goto b3
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = od
	if od != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
b3:
	if el == 0 {
		goto bH
	}
	oe = 0
	of = m.G1
	E8 = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[1])))
	E9 = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[40])))
	Fa = m.Env.PyDict_SetItem(m, E8, E9, el)
	a = m.M
	if !(oe <= Fa) {
		aI = 42
		aJ = el
		aK = oe
		goto k
	}
	og = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < og {
		goto b4
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = oh
	if oh != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
b4:
	i8 = m.G1
	Fb = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[1])))
	Fc = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[41])))
	Fd = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[10])))
	Fe = m.Env.PyDict_SetItem(m, Fb, Fc, Fd)
	a = m.M
	if !(0 <= Fe) {
		g = 1
		h = 45
		goto a
	}
	i9 = m.G1
	Ff = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[1])))
	Fg = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[42])))
	Fh = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[11])))
	Fi = m.Env.PyDict_SetItem(m, Ff, Fg, Fh)
	a = m.M
	if !(0 <= Fi) {
		g = 1
		h = 46
		goto a
	}
	Fj = m.G1
	Fk = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[21])))
	ci = Fn1695(m, Fk)
	a = m.M
	if ci == 0 {
		goto bJ
	}
	Fl = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(Fl)+uint32(_consts[36])))
	Fm = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	oj = *(*int32)(unsafe.Add(a, uint32(Fm)+72))
	if oj == 0 {
		goto fH
	}
	Fn = m.T0[oj].(func(*base.Module, int32, int32) int32)(m, ci, oi)
	a = m.M
	a1 = Fn
fI:
	if a1 != 0 {
		goto fJ
	}
	il = 47
	im = ci
	in = 0
	goto S
fH:
	Fo = m.Env.PyObject_GetAttr(m, ci, oi)
	a = m.M
	a1 = Fo
	goto fI
fJ:
	ok = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ok {
		goto b5
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = ol
	if ol != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
b5:
	om = 47
	on = 0
	Fp = m.G1
	Fq = *(*int32)(unsafe.Add(a, uint32(Fp)+uint32(_consts[34])))
	au = Fn1695(m, Fq)
	a = m.M
	if au != 0 {
		goto fK
	}
	or = 0
fL:
	os = 0
	dY = om
	dZ = or
	d0 = a1
	d1 = on
	d2 = os
	d3 = os
	goto B
fM:
	jc = *(*int32)(unsafe.Add(a, uint32(av)+4))
	FG = m.G26
	if jc != FG {
		goto fN
	}
	ot = *(*int32)(unsafe.Add(a, uint32(av)))
	if ot <= 1073741823 {
		goto fO
	}
	a2 = av
ac:
	jf = m.G1
	FT = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = FT
	FU = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = FU
	FV = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = FV
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	ow = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	ox = 5
	FW = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	FX = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	oy = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	oz = 25
	oA = 31
	oB = 2
	oC = 7
	eT = Fn1697(m, b+48, ox, FW+FX+ox, oy<<(uint(oz)%32)>>(uint(oA)%32)+int32(uint32(oy)>>(uint(oB)%32))&oC|(ow<<(uint(oz)%32)>>(uint(oA)%32)+int32(uint32(ow)>>(uint(oB)%32))&oC))
	a = m.M
	if eT != 0 {
		goto fP
	}
	dY = om
	dZ = aG
	d0 = a1
	d1 = on
	d2 = a2
	d3 = 0
	goto B
fK:
	ja = *(*int32)(unsafe.Add(a, uint32(au)+4))
	Fr = m.G26
	if ja != Fr {
		goto fQ
	}
	oo = *(*int32)(unsafe.Add(a, uint32(au)))
	if oo <= 1073741823 {
		goto fR
	}
	aG = au
ad:
	FE = m.G1
	FF = *(*int32)(unsafe.Add(a, uint32(FE)+uint32(_consts[38])))
	av = Fn1695(m, FF)
	a = m.M
	if av != 0 {
		goto fM
	}
	or = aG
	goto fL
b6:
	if 1073741823 < jb {
		aG = hK
		goto ad
	}
	oq = jb + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = oq
	if oq != 0 {
		aG = hK
		goto ad
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	aG = hK
	goto ad
fQ:
	Fs = m.G24
	if ja != Fs {
		goto fS
	}
	Ft = m.G24
	Fu = *(*int32)(unsafe.Add(a, uint32(Ft)+44))
	Fv = m.T0[Fu].(func(*base.Module, int32) int32)(m, au)
	a = m.M
	hJ = Fv
b7:
	if hJ != 0 {
		goto fT
	}
	lE = 47
	lF = a1
	lG = au
	lH = 0
	goto U
fR:
	op = oo + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = op
	jb = op
	hK = au
	goto b6
fS:
	Fw = m.G25
	if ja == Fw {
		Fx = m.G25
		Fy = *(*int32)(unsafe.Add(a, uint32(Fx)+44))
		Fz = m.T0[Fy].(func(*base.Module, int32) int32)(m, au)
		a = m.M
		hJ = Fz
		goto b7
	}
	FA = m.G1
	FB = *(*int32)(unsafe.Add(a, uint32(FA)+uint32(_consts[6])))
	FC = m.Env.PyObject_Format(m, au, FB)
	a = m.M
	hJ = FC
	goto b7
fT:
	FD = *(*int32)(unsafe.Add(a, uint32(au)))
	jb = FD
	hK = hJ
	goto b6
b8:
	if 1073741823 < je {
		a2 = hM
		goto ac
	}
	ov = je + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ov
	if ov != 0 {
		a2 = hM
		goto ac
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	a2 = hM
	goto ac
fN:
	FH = m.G24
	if jc != FH {
		goto fU
	}
	FI = m.G24
	FJ = *(*int32)(unsafe.Add(a, uint32(FI)+44))
	FK = m.T0[FJ].(func(*base.Module, int32) int32)(m, av)
	a = m.M
	hL = FK
b9:
	if hL != 0 {
		goto fV
	}
	jd = 0
	dR = 47
	dS = aG
	dT = a1
	dU = jd
	dV = av
	dW = jd
	dX = jd
	goto A
fO:
	ou = ot + 1
	*(*int32)(unsafe.Add(a, uint32(av))) = ou
	hM = av
	je = ou
	goto b8
fU:
	FL = m.G25
	if jc == FL {
		FM = m.G25
		FN = *(*int32)(unsafe.Add(a, uint32(FM)+44))
		FO = m.T0[FN].(func(*base.Module, int32) int32)(m, av)
		a = m.M
		hL = FO
		goto b9
	}
	FP = m.G1
	FQ = *(*int32)(unsafe.Add(a, uint32(FP)+uint32(_consts[6])))
	FR = m.Env.PyObject_Format(m, av, FQ)
	a = m.M
	hL = FR
	goto b9
fV:
	FS = *(*int32)(unsafe.Add(a, uint32(av)))
	hM = hL
	je = FS
	goto b8
fP:
	oD = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < oD {
		goto ca
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = oE
	if oE != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ca:
	oF = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < oF {
		goto cb
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = oG
	if oG != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eT
	em = Fn1696(m, a1, b+84, -2147483647)
	a = m.M
	oH = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < oH {
		goto cc
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = oI
	if oI != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
cc:
	oJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < oJ {
		goto cd
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = oK
	if oK != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
cd:
	if em == 0 {
		goto bJ
	}
	oL = 0
	oM = m.G1
	FY = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[1])))
	FZ = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[46])))
	F0 = m.Env.PyDict_SetItem(m, FY, FZ, em)
	a = m.M
	if !(oL <= F0) {
		aI = 47
		aJ = em
		aK = oL
		goto k
	}
	oN = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < oN {
		goto ce
	}
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = oO
	if oO != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
ce:
	F1 = m.G1
	F2 = *(*int32)(unsafe.Add(a, uint32(F1)+uint32(_consts[20])))
	cj = Fn1695(m, F2)
	a = m.M
	if cj == 0 {
		goto bL
	}
	F3 = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(F3)+uint32(_consts[47])))
	F4 = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	oQ = *(*int32)(unsafe.Add(a, uint32(F4)+72))
	if oQ == 0 {
		goto fW
	}
	F5 = m.T0[oQ].(func(*base.Module, int32, int32) int32)(m, cj, oP)
	a = m.M
	da = F5
fX:
	if da != 0 {
		goto fY
	}
	il = 48
	im = cj
	in = 0
	goto S
fW:
	F6 = m.Env.PyObject_GetAttr(m, cj, oP)
	a = m.M
	da = F6
	goto fX
fY:
	oR = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < oR {
		goto cf
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = oS
	if oS != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
cf:
	F7 = m.G1
	F8 = *(*int32)(unsafe.Add(a, uint32(F7)+uint32(_consts[17])))
	eU = Fn1695(m, F8)
	a = m.M
	if eU == 0 {
		Cr = 48
		Cs = da
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eU
	en = Fn1696(m, da, b+84, -2147483647)
	a = m.M
	oT = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < oT {
		goto cg
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = oU
	if oU != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
cg:
	oV = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < oV {
		goto ch
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = oW
	if oW != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
ch:
	if en == 0 {
		goto bL
	}
	oX = 0
	oY = m.G1
	F9 = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[1])))
	Ga = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[48])))
	Gb = m.Env.PyDict_SetItem(m, F9, Ga, en)
	a = m.M
	if !(oX <= Gb) {
		aI = 48
		aJ = en
		aK = oX
		goto k
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < oZ {
		goto ci
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = o0
	if o0 != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
ci:
	aw = m.Env.PyDict_New(m)
	a = m.M
	if aw == 0 {
		g = 1
		h = 51
		goto a
	}
	o1 = 0
	hN = 51
	o2 = m.G1
	Gc = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[49])))
	Gd = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[50])))
	Ge = m.Env.PyDict_SetItem(m, aw, Gc, Gd)
	a = m.M
	if Ge < o1 {
		ii = hN
		ij = aw
		ik = o1
		goto D
	}
	o3 = 0
	o4 = m.G1
	Gf = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[51])))
	Gg = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[50])))
	Gh = m.Env.PyDict_SetItem(m, aw, Gf, Gg)
	a = m.M
	if Gh < o3 {
		ii = hN
		ij = aw
		ik = o3
		goto D
	}
	o5 = 0
	o6 = m.G1
	Gi = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[52])))
	Gj = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[53])))
	Gk = m.Env.PyDict_SetItem(m, aw, Gi, Gj)
	a = m.M
	if Gk < o5 {
		ii = hN
		ij = aw
		ik = o5
		goto D
	}
	o7 = 0
	eV = m.G1
	Gl = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[54])))
	Gm = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[55])))
	Gn = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[1])))
	Go = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[56])))
	ck = Fn1698(m, eV+754640, o7, Gl, Gm, Gn, Go)
	a = m.M
	if ck == 0 {
		o8 = 0
		io = hN
		ip = aw
		iq = o8
		ir = o7
		is = o8
		goto K
	}
	Gp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ck)+76)) = aw
	eW = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eW {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = eW + 1
	if eW == 1073741823 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = eW
	if eW != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ae:
	jg = 0
	o9 = m.G1
	Gq = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[1])))
	Gr = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[54])))
	Gs = m.Env.PyDict_SetItem(m, Gq, Gr, ck)
	a = m.M
	if !(jg <= Gs) {
		lI = 51
		lJ = ck
		lK = jg
		goto T
	}
	pa = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < pa {
		goto cj
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = pb
	if pb != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
cj:
	Gt = m.G1
	Gu = *(*int32)(unsafe.Add(a, uint32(Gt)+uint32(_consts[19])))
	cl = Fn1695(m, Gu)
	a = m.M
	if cl == 0 {
		g = 1
		h = 60
		goto a
	}
	Gv = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[57])))
	Gw = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	pd = *(*int32)(unsafe.Add(a, uint32(Gw)+72))
	if pd == 0 {
		goto fZ
	}
	Gx = m.T0[pd].(func(*base.Module, int32, int32) int32)(m, cl, pc)
	a = m.M
	db = Gx
f0:
	if db == 0 {
		Ci = cl
		Cj = jg
		goto bM
	}
	pe = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < pe {
		goto ck
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = pf
	if pf != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = db
	jh = 0
	pg = 60
	O = m.Env.PyTuple_FromArray(m, b+80, int32(1))
	a = m.M
	if O == jh {
		ii = pg
		ij = db
		ik = jh
		goto D
	}
	ph = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < ph {
		goto cl
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = pi
	if pi != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
cl:
	pj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < pj {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = pj + 1
f1:
	f = Fn1699(m, O)
	a = m.M
	if f != 0 {
		goto f2
	}
	eX = 0
	u = pg
	t = O
	v = eX
	w = eX
	x = eX
	y = O
	z = jh
	A = eX
	B = eX
	goto c
fZ:
	Gy = m.Env.PyObject_GetAttr(m, cl, pc)
	a = m.M
	db = Gy
	goto f0
f2:
	pk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < pk {
		goto cm
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = pl
	if pl != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
cm:
	i = Fn1700(m, f)
	a = m.M
	if i == 0 {
		Ci = O
		Cj = f
		goto bM
	}
	hO = 60
	ji = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[58])))
	Gz = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[55])))
	GA = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[59])))
	d = Fn1701(m, i, f, pm, pm, Gz, GA)
	a = m.M
	if d == 0 {
		eY = 0
		u = hO
		t = i
		v = eY
		w = eY
		x = eY
		y = O
		z = eY
		A = f
		B = eY
		goto c
	}
	if f == O {
		goto f3
	}
	pn = 0
	GB = m.G1
	GC = m.Env.PyDict_SetItemString(m, d, GB+95045, O)
	a = m.M
	if GC < pn {
		ie = hO
		ig = O
		ih = pn
		goto E
	}
f3:
	po = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < po {
		goto cn
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = pp
	if pp != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
cn:
	jj = 0
	GD = m.G1
	GE = *(*int32)(unsafe.Add(a, uint32(GD)+uint32(_consts[19])))
	cm = Fn1695(m, GE)
	a = m.M
	if cm == 0 {
		lB = 63
		lC = jj
		goto V
	}
	GF = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(GF)+uint32(_consts[60])))
	GG = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	pr = *(*int32)(unsafe.Add(a, uint32(GG)+72))
	if pr == 0 {
		goto f4
	}
	GH = m.T0[pr].(func(*base.Module, int32, int32) int32)(m, cm, pq)
	a = m.M
	cn = GH
f5:
	if cn != 0 {
		goto f6
	}
	lx = 63
	ly = cm
	lz = jj
	goto W
f4:
	GI = m.Env.PyObject_GetAttr(m, cm, pq)
	a = m.M
	cn = GI
	goto f5
f6:
	ps = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ps {
		goto co
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = pt
	if pt != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
co:
	bv = m.Env.PyDict_New(m)
	a = m.M
	if bv == 0 {
		Y = 63
		Z = i
		aa = 0
		ab = d
		ac = cn
		ad = f
		ae = jj
		goto f
	}
	pu = 0
	pv = m.G1
	GJ = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[61])))
	GK = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[62])))
	GL = m.Env.PyDict_SetItem(m, bv, GJ, GK)
	a = m.M
	if GL < pu {
		lw = pu
		goto X
	}
	pw = 0
	px = m.G1
	GM = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[52])))
	GN = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[63])))
	GO = m.Env.PyDict_SetItem(m, bv, GM, GN)
	a = m.M
	if GO < pw {
		lw = pw
		goto X
	}
	jk = 0
	eZ = m.G1
	GP = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[64])))
	GQ = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[55])))
	GR = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[1])))
	GS = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[65])))
	co = Fn1698(m, eZ+754656, jk, GP, GQ, GR, GS)
	a = m.M
	if co == jk {
		lw = jk
		goto X
	}
	GT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, co)
	a = m.M
	GU = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(GU)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(co)+64)) = jl
	py = *(*int32)(unsafe.Add(a, uint32(jl)))
	if 1073741823 < py {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(jl))) = py + 1
f7:
	*(*int32)(unsafe.Add(a, uint32(co)+76)) = bv
	e0 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < e0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = e0 + 1
	if e0 == 1073741823 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = e0
	if e0 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = co
	dc = Fn1696(m, cn, b+84, -2147483647)
	a = m.M
	pz = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < pz {
		goto cp
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = pA
	if pA != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
cp:
	pB = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < pB {
		goto cq
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = pC
	if pC != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
cq:
	if dc == 0 {
		am = 63
		an = i
		ao = 0
		ap = d
		aq = f
		goto g
	}
	GV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	GW = m.G9
	GX = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(GX)+uint32(_consts[67])))
	if GV != GW {
		goto f8
	}
	GY = m.Env.PyDict_SetItem(m, d, pD, dc)
	a = m.M
	pE = GY
f9:
	pF = 0
	if pF <= pE {
		goto ga
	}
	jm = 0
	u = 63
	t = i
	v = jm
	w = jm
	x = d
	y = dc
	z = pF
	A = f
	B = jm
	goto c
f8:
	GZ = m.Env.PyObject_SetItem(m, d, pD, dc)
	a = m.M
	pE = GZ
	goto f9
ga:
	pG = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < pG {
		goto cr
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = pH
	if pH != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
cr:
	jn = 0
	G4 = m.G1
	G5 = *(*int32)(unsafe.Add(a, uint32(G4)+uint32(_consts[19])))
	cp = Fn1695(m, G5)
	a = m.M
	if cp == 0 {
		n = 73
		o = i
		p = 0
		q = d
		r = jn
		s = f
		goto b
	}
	Ha = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(Ha)+uint32(_consts[60])))
	Hb = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	pJ = *(*int32)(unsafe.Add(a, uint32(Hb)+72))
	if pJ == 0 {
		goto gb
	}
	Hc = m.T0[pJ].(func(*base.Module, int32, int32) int32)(m, cp, pI)
	a = m.M
	cq = Hc
gc:
	if cq != 0 {
		goto gd
	}
	n = 73
	o = i
	p = cp
	q = d
	r = jn
	s = f
	goto b
gb:
	Hd = m.Env.PyObject_GetAttr(m, cp, pI)
	a = m.M
	cq = Hd
	goto gc
gd:
	pK = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < pK {
		goto cs
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = pL
	if pL != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
cs:
	cr = m.Env.PyDict_New(m)
	a = m.M
	if cr == 0 {
		Y = 73
		Z = i
		aa = 0
		ab = d
		ac = jn
		ad = f
		ae = cq
		goto f
	}
	pM = 0
	pN = m.G1
	He = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[52])))
	Hf = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[68])))
	Hg = m.Env.PyDict_SetItem(m, cr, He, Hf)
	a = m.M
	if Hg < pM {
		Ca = pM
		goto bO
	}
	jo = 0
	e1 = m.G1
	Hh = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[69])))
	Hi = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[55])))
	Hj = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[1])))
	Hk = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[70])))
	dd = Fn1698(m, e1+754672, jo, Hh, Hi, Hj, Hk)
	a = m.M
	if dd == jo {
		Ca = jo
		goto bO
	}
	Hl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dd)+76)) = cr
	e2 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < e2 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = e2 + 1
	if e2 == 1073741823 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = e2
	if e2 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dd
	de = Fn1696(m, cq, b+84, -2147483647)
	a = m.M
	pO = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < pO {
		goto ct
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = pP
	if pP != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
ct:
	pQ = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < pQ {
		goto cu
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = pR
	if pR != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
cu:
	if de == 0 {
		am = 73
		an = i
		ao = 0
		ap = d
		aq = f
		goto g
	}
	Hm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Hn = m.G9
	Ho = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(Ho)+uint32(_consts[71])))
	if Hm != Hn {
		goto ge
	}
	Hp = m.Env.PyDict_SetItem(m, d, pS, de)
	a = m.M
	pT = Hp
gf:
	pU = 0
	if pU <= pT {
		goto gg
	}
	jp = 0
	u = 73
	t = i
	v = jp
	w = jp
	x = d
	y = de
	z = pU
	A = f
	B = jp
	goto c
ge:
	Hq = m.Env.PyObject_SetItem(m, d, pS, de)
	a = m.M
	pT = Hq
	goto gf
gg:
	pV = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < pV {
		goto cv
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = pW
	if pW != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
cv:
	jq = 0
	Hr = m.G1
	Hs = *(*int32)(unsafe.Add(a, uint32(Hr)+uint32(_consts[19])))
	cs = Fn1695(m, Hs)
	a = m.M
	if cs == 0 {
		lB = 84
		lC = jq
		goto V
	}
	Ht = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(Ht)+uint32(_consts[60])))
	Hu = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	pY = *(*int32)(unsafe.Add(a, uint32(Hu)+72))
	if pY == 0 {
		goto gh
	}
	Hv = m.T0[pY].(func(*base.Module, int32, int32) int32)(m, cs, pX)
	a = m.M
	ct = Hv
gi:
	if ct != 0 {
		goto gj
	}
	lx = 84
	ly = cs
	lz = jq
	goto W
gh:
	Hw = m.Env.PyObject_GetAttr(m, cs, pX)
	a = m.M
	ct = Hw
	goto gi
gj:
	pZ = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < pZ {
		goto cw
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = p0
	if p0 != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
cw:
	bw = m.Env.PyDict_New(m)
	a = m.M
	if bw == 0 {
		Y = 84
		Z = i
		aa = 0
		ab = d
		ac = ct
		ad = f
		ae = jq
		goto f
	}
	p1 = 0
	p2 = m.G1
	Hx = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[72])))
	Hy = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[73])))
	Hz = m.Env.PyDict_SetItem(m, bw, Hx, Hy)
	a = m.M
	if Hz < p1 {
		lv = p1
		goto Y
	}
	p3 = 0
	p4 = m.G1
	HA = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[52])))
	HB = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[63])))
	HC = m.Env.PyDict_SetItem(m, bw, HA, HB)
	a = m.M
	if HC < p3 {
		lv = p3
		goto Y
	}
	jr = 0
	e3 = m.G1
	HD = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[74])))
	HE = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[55])))
	HF = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[1])))
	HG = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[75])))
	df = Fn1698(m, e3+754688, jr, HD, HE, HF, HG)
	a = m.M
	if df == jr {
		lv = jr
		goto Y
	}
	HH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(df)+76)) = bw
	e4 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < e4 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = e4 + 1
	if e4 == 1073741823 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = e4
	if e4 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = df
	dg = Fn1696(m, ct, b+84, -2147483647)
	a = m.M
	p5 = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < p5 {
		goto cx
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = p6
	if p6 != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
cx:
	p7 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < p7 {
		goto cy
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = p8
	if p8 != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
cy:
	if dg == 0 {
		am = 84
		an = i
		ao = 0
		ap = d
		aq = f
		goto g
	}
	HI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	HJ = m.G9
	HK = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(HK)+uint32(_consts[76])))
	if HI != HJ {
		goto gk
	}
	HL = m.Env.PyDict_SetItem(m, d, p9, dg)
	a = m.M
	qa = HL
gl:
	qb = 0
	if qb <= qa {
		goto gm
	}
	js = 0
	u = 84
	t = i
	v = js
	w = js
	x = d
	y = dg
	z = qb
	A = f
	B = js
	goto c
gk:
	HM = m.Env.PyObject_SetItem(m, d, p9, dg)
	a = m.M
	qa = HM
	goto gl
gm:
	qc = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < qc {
		goto cz
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = qd
	if qd != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
cz:
	jt = 0
	HN = m.G1
	HO = *(*int32)(unsafe.Add(a, uint32(HN)+uint32(_consts[19])))
	cu = Fn1695(m, HO)
	a = m.M
	if cu == 0 {
		n = 96
		o = i
		p = 0
		q = d
		r = jt
		s = f
		goto b
	}
	HP = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(HP)+uint32(_consts[60])))
	HQ = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	qf = *(*int32)(unsafe.Add(a, uint32(HQ)+72))
	if qf == 0 {
		goto gn
	}
	HR = m.T0[qf].(func(*base.Module, int32, int32) int32)(m, cu, qe)
	a = m.M
	cv = HR
gp:
	if cv != 0 {
		goto gq
	}
	n = 96
	o = i
	p = cu
	q = d
	r = jt
	s = f
	goto b
gn:
	HS = m.Env.PyObject_GetAttr(m, cu, qe)
	a = m.M
	cv = HS
	goto gp
gq:
	qg = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < qg {
		goto cA
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = qh
	if qh != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
cA:
	a3 = m.Env.PyDict_New(m)
	a = m.M
	if a3 == 0 {
		Y = 96
		Z = i
		aa = 0
		ab = d
		ac = jt
		ad = f
		ae = cv
		goto f
	}
	qi = 0
	qj = m.G1
	HT = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[49])))
	HU = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[50])))
	HV = m.Env.PyDict_SetItem(m, a3, HT, HU)
	a = m.M
	if HV < qi {
		id = qi
		goto F
	}
	qk = 0
	ql = m.G1
	HW = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[51])))
	HX = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[77])))
	HY = m.Env.PyDict_SetItem(m, a3, HW, HX)
	a = m.M
	if HY < qk {
		id = qk
		goto F
	}
	qm = 0
	qn = m.G1
	HZ = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[52])))
	H0 = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[63])))
	H1 = m.Env.PyDict_SetItem(m, a3, HZ, H0)
	a = m.M
	if H1 < qm {
		id = qm
		goto F
	}
	ju = 0
	e5 = m.G1
	H2 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[78])))
	H3 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[55])))
	H4 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[1])))
	H5 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[79])))
	dh = Fn1698(m, e5+754704, ju, H2, H3, H4, H5)
	a = m.M
	if dh == ju {
		id = ju
		goto F
	}
	H6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dh)+76)) = a3
	e6 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < e6 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = e6 + 1
	if e6 == 1073741823 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = e6
	if e6 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dh
	di = Fn1696(m, cv, b+84, -2147483647)
	a = m.M
	qo = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < qo {
		goto cB
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = qp
	if qp != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
cB:
	qq = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < qq {
		goto cC
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = qr
	if qr != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
cC:
	if di == 0 {
		am = 96
		an = i
		ao = 0
		ap = d
		aq = f
		goto g
	}
	H7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H8 = m.G9
	H9 = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(H9)+uint32(_consts[80])))
	if H7 != H8 {
		goto gr
	}
	Ia = m.Env.PyDict_SetItem(m, d, qs, di)
	a = m.M
	qt = Ia
gs:
	qu = 0
	if qu <= qt {
		goto gt
	}
	jv = 0
	u = 96
	t = i
	v = jv
	w = jv
	x = d
	y = di
	z = qu
	A = f
	B = jv
	goto c
gr:
	Ib = m.Env.PyObject_SetItem(m, d, qs, di)
	a = m.M
	qt = Ib
	goto gs
gt:
	qv = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < qv {
		goto cD
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = qw
	if qw != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
cD:
	jw = 0
	Ic = m.G1
	Id = *(*int32)(unsafe.Add(a, uint32(Ic)+uint32(_consts[19])))
	cw = Fn1695(m, Id)
	a = m.M
	if cw == 0 {
		lB = 108
		lC = jw
		goto V
	}
	Ie = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(Ie)+uint32(_consts[60])))
	If = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	qy = *(*int32)(unsafe.Add(a, uint32(If)+72))
	if qy == 0 {
		goto gu
	}
	Ig = m.T0[qy].(func(*base.Module, int32, int32) int32)(m, cw, qx)
	a = m.M
	cx = Ig
gv:
	if cx != 0 {
		goto gw
	}
	lx = 108
	ly = cw
	lz = jw
	goto W
gu:
	Ih = m.Env.PyObject_GetAttr(m, cw, qx)
	a = m.M
	cx = Ih
	goto gv
gw:
	qz = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < qz {
		goto cE
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = qA
	if qA != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
cE:
	aL = m.Env.PyDict_New(m)
	a = m.M
	if aL == 0 {
		Y = 108
		Z = i
		aa = 0
		ab = d
		ac = cx
		ad = f
		ae = jw
		goto f
	}
	qB = 0
	qC = m.G1
	Ii = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[81])))
	Ij = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[50])))
	Ik = m.Env.PyDict_SetItem(m, aL, Ii, Ij)
	a = m.M
	if Ik < qB {
		g1 = qB
		goto w
	}
	qD = 0
	qE = m.G1
	Il = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[72])))
	Im = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[82])))
	In = m.Env.PyDict_SetItem(m, aL, Il, Im)
	a = m.M
	if In < qD {
		g1 = qD
		goto w
	}
	qF = 0
	qG = m.G1
	Io = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[83])))
	Ip = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[62])))
	Iq = m.Env.PyDict_SetItem(m, aL, Io, Ip)
	a = m.M
	if Iq < qF {
		g1 = qF
		goto w
	}
	qH = 0
	qI = m.G1
	Ir = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[52])))
	Is = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[63])))
	It = m.Env.PyDict_SetItem(m, aL, Ir, Is)
	a = m.M
	if It < qH {
		g1 = qH
		goto w
	}
	jx = 0
	e7 = m.G1
	Iu = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[84])))
	Iv = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[55])))
	Iw = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[1])))
	Ix = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[85])))
	cy = Fn1698(m, e7+754720, jx, Iu, Iv, Iw, Ix)
	a = m.M
	if cy == jx {
		g1 = jx
		goto w
	}
	Iy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cy)
	a = m.M
	Iz = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(Iz)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(cy)+64)) = jy
	qJ = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < qJ {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(jy))) = qJ + 1
gx:
	*(*int32)(unsafe.Add(a, uint32(cy)+76)) = aL
	e8 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e8 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = e8 + 1
	if e8 == 1073741823 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = e8
	if e8 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cy
	dj = Fn1696(m, cx, b+84, -2147483647)
	a = m.M
	qK = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < qK {
		goto cF
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = qL
	if qL != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
cF:
	qM = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < qM {
		goto cG
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = qN
	if qN != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
cG:
	if dj == 0 {
		am = 108
		an = i
		ao = 0
		ap = d
		aq = f
		goto g
	}
	IA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	IB = m.G9
	IC = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(IC)+uint32(_consts[87])))
	if IA != IB {
		goto gy
	}
	ID = m.Env.PyDict_SetItem(m, d, qO, dj)
	a = m.M
	qP = ID
gz:
	qQ = 0
	if qQ <= qP {
		goto gA
	}
	jz = 0
	u = 108
	t = i
	v = jz
	w = jz
	x = d
	y = dj
	z = qQ
	A = f
	B = jz
	goto c
gy:
	IE = m.Env.PyObject_SetItem(m, d, qO, dj)
	a = m.M
	qP = IE
	goto gz
gA:
	qR = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < qR {
		goto cH
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = qS
	if qS != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
cH:
	a4 = m.Env.PyDict_New(m)
	a = m.M
	if a4 == 0 {
		am = 122
		an = i
		ao = 0
		ap = d
		aq = f
		goto g
	}
	qT = 0
	qU = m.G1
	IF = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[88])))
	IG = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[68])))
	IH = m.Env.PyDict_SetItem(m, a4, IF, IG)
	a = m.M
	if IH < qT {
		ic = qT
		goto G
	}
	qV = 0
	qW = m.G1
	II = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[72])))
	IJ = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[82])))
	IK = m.Env.PyDict_SetItem(m, a4, II, IJ)
	a = m.M
	if IK < qV {
		ic = qV
		goto G
	}
	qX = 0
	qY = m.G1
	IL = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[52])))
	IM = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[63])))
	IN = m.Env.PyDict_SetItem(m, a4, IL, IM)
	a = m.M
	if IN < qX {
		ic = qX
		goto G
	}
	jA = 0
	e9 = m.G1
	IO = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[89])))
	IP = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[55])))
	IQ = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[1])))
	IR = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[90])))
	a5 = Fn1698(m, e9+754736, jA, IO, IP, IQ, IR)
	a = m.M
	if a5 == jA {
		ic = jA
		goto G
	}
	IS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	IT = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(IT)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(a5)+64)) = jB
	qZ = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < qZ {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(jB))) = qZ + 1
gB:
	*(*int32)(unsafe.Add(a, uint32(a5)+76)) = a4
	fa = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fa {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = fa + 1
	if fa == 1073741823 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = fa
	if fa != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ak:
	IU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	IV = m.G9
	IW = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(IW)+uint32(_consts[91])))
	if IU != IV {
		goto gC
	}
	IX = m.Env.PyDict_SetItem(m, d, q0, a5)
	a = m.M
	q1 = IX
gD:
	if 0 <= q1 {
		goto gE
	}
	n = 122
	o = i
	p = 0
	q = d
	r = a5
	s = f
	goto b
gC:
	IY = m.Env.PyObject_SetItem(m, d, q0, a5)
	a = m.M
	q1 = IY
	goto gD
gE:
	q2 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < q2 {
		goto cI
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = q3
	if q3 != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
cI:
	jC = 0
	IZ = m.G1
	I0 = *(*int32)(unsafe.Add(a, uint32(IZ)+uint32(_consts[19])))
	cz = Fn1695(m, I0)
	a = m.M
	if cz == 0 {
		n = 143
		o = i
		p = 0
		q = d
		r = jC
		s = f
		goto b
	}
	I1 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(I1)+uint32(_consts[60])))
	I2 = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	q5 = *(*int32)(unsafe.Add(a, uint32(I2)+72))
	if q5 == 0 {
		goto gF
	}
	I3 = m.T0[q5].(func(*base.Module, int32, int32) int32)(m, cz, q4)
	a = m.M
	cA = I3
gG:
	if cA != 0 {
		goto gH
	}
	n = 143
	o = i
	p = cz
	q = d
	r = jC
	s = f
	goto b
gF:
	I4 = m.Env.PyObject_GetAttr(m, cz, q4)
	a = m.M
	cA = I4
	goto gG
gH:
	q6 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < q6 {
		goto cJ
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = q7
	if q7 != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
cJ:
	bx = m.Env.PyDict_New(m)
	a = m.M
	if bx == 0 {
		Y = 143
		Z = i
		aa = 0
		ab = d
		ac = jC
		ad = f
		ae = cA
		goto f
	}
	q8 = 0
	q9 = m.G1
	I5 = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[81])))
	I6 = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[50])))
	I7 = m.Env.PyDict_SetItem(m, bx, I5, I6)
	a = m.M
	if I7 < q8 {
		lq = q8
		goto aa
	}
	ra = 0
	rb = m.G1
	I8 = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[52])))
	I9 = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[63])))
	Ja = m.Env.PyDict_SetItem(m, bx, I8, I9)
	a = m.M
	if Ja < ra {
		lq = ra
		goto aa
	}
	jD = 0
	fb = m.G1
	Jb = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[92])))
	Jc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[55])))
	Jd = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[1])))
	Je = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[93])))
	dk = Fn1698(m, fb+754752, jD, Jb, Jc, Jd, Je)
	a = m.M
	if dk == jD {
		lq = jD
		goto aa
	}
	Jf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dk)+76)) = bx
	fc = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fc {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = fc + 1
	if fc == 1073741823 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = fc
	if fc != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dk
	dl = Fn1696(m, cA, b+84, -2147483647)
	a = m.M
	rc = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < rc {
		goto cK
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = rd
	if rd != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
cK:
	re = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < re {
		goto cL
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = rf
	if rf != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
cL:
	if dl == 0 {
		am = 143
		an = i
		ao = 0
		ap = d
		aq = f
		goto g
	}
	Jg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Jh = m.G9
	Ji = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(Ji)+uint32(_consts[94])))
	if Jg != Jh {
		goto gI
	}
	Jj = m.Env.PyDict_SetItem(m, d, rg, dl)
	a = m.M
	rh = Jj
gJ:
	if 0 <= rh {
		goto gK
	}
	n = 143
	o = i
	p = 0
	q = d
	r = dl
	s = f
	goto b
gI:
	Jk = m.Env.PyObject_SetItem(m, d, rg, dl)
	a = m.M
	rh = Jk
	goto gJ
gK:
	ri = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < ri {
		goto cM
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = rj
	if rj != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
cM:
	jE = 0
	Jl = m.G1
	Jm = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[19])))
	cB = Fn1695(m, Jm)
	a = m.M
	if cB == 0 {
		n = 153
		o = i
		p = 0
		q = d
		r = jE
		s = f
		goto b
	}
	Jn = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[60])))
	Jo = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	rl = *(*int32)(unsafe.Add(a, uint32(Jo)+72))
	if rl == 0 {
		goto gL
	}
	Jp = m.T0[rl].(func(*base.Module, int32, int32) int32)(m, cB, rk)
	a = m.M
	cC = Jp
gM:
	if cC != 0 {
		goto gN
	}
	B6 = 153
	B7 = cB
	B8 = jE
	goto bP
gL:
	Jq = m.Env.PyObject_GetAttr(m, cB, rk)
	a = m.M
	cC = Jq
	goto gM
gN:
	rm = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < rm {
		goto cN
	}
	rn = rm + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = rn
	if rn != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
cN:
	cD = m.Env.PyDict_New(m)
	a = m.M
	if cD == 0 {
		ie = 153
		ig = cC
		ih = jE
		goto E
	}
	ro = 0
	rp = m.G1
	Jr = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[52])))
	Js = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[53])))
	Jt = m.Env.PyDict_SetItem(m, cD, Jr, Js)
	a = m.M
	if Jt < ro {
		B5 = ro
		goto bQ
	}
	jF = 0
	fd = m.G1
	Ju = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[95])))
	Jv = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[55])))
	Jw = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[1])))
	Jx = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[96])))
	dm = Fn1698(m, fd+754768, jF, Ju, Jv, Jw, Jx)
	a = m.M
	if dm == jF {
		B5 = jF
		goto bQ
	}
	Jy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dm)+76)) = cD
	fe = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < fe {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = fe + 1
	if fe == 1073741823 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = fe
	if fe != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dm
	dn = Fn1696(m, cC, b+84, -2147483647)
	a = m.M
	rq = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < rq {
		goto cO
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = rr
	if rr != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
cO:
	rs = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < rs {
		goto cP
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = rt
	if rt != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
cP:
	if dn == 0 {
		am = 153
		an = i
		ao = 0
		ap = d
		aq = f
		goto g
	}
	Jz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	JA = m.G9
	JB = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(JB)+uint32(_consts[97])))
	if Jz != JA {
		goto gO
	}
	JC = m.Env.PyDict_SetItem(m, d, ru, dn)
	a = m.M
	rv = JC
gP:
	if 0 <= rv {
		goto gQ
	}
	n = 153
	o = i
	p = 0
	q = d
	r = dn
	s = f
	goto b
gO:
	JD = m.Env.PyObject_SetItem(m, d, ru, dn)
	a = m.M
	rv = JD
	goto gP
gQ:
	rw = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < rw {
		goto cQ
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = rx
	if rx != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
cQ:
	jG = 0
	JE = m.G1
	JF = *(*int32)(unsafe.Add(a, uint32(JE)+uint32(_consts[19])))
	cE = Fn1695(m, JF)
	a = m.M
	if cE == 0 {
		n = 161
		o = i
		p = 0
		q = d
		r = jG
		s = f
		goto b
	}
	JG = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(JG)+uint32(_consts[60])))
	JH = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	rz = *(*int32)(unsafe.Add(a, uint32(JH)+72))
	if rz == 0 {
		goto gR
	}
	JI = m.T0[rz].(func(*base.Module, int32, int32) int32)(m, cE, ry)
	a = m.M
	cF = JI
gS:
	if cF != 0 {
		goto gT
	}
	n = 161
	o = i
	p = cE
	q = d
	r = jG
	s = f
	goto b
gR:
	JJ = m.Env.PyObject_GetAttr(m, cE, ry)
	a = m.M
	cF = JJ
	goto gS
gT:
	rA = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < rA {
		goto cR
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = rB
	if rB != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
cR:
	a6 = m.Env.PyDict_New(m)
	a = m.M
	if a6 == 0 {
		Y = 161
		Z = i
		aa = 0
		ab = d
		ac = jG
		ad = f
		ae = cF
		goto f
	}
	rC = 0
	rD = m.G1
	JK = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[98])))
	JL = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[99])))
	JM = m.Env.PyDict_SetItem(m, a6, JK, JL)
	a = m.M
	if JM < rC {
		ib = rC
		goto H
	}
	rE = 0
	rF = m.G1
	JN = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[100])))
	JO = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[101])))
	JP = m.Env.PyDict_SetItem(m, a6, JN, JO)
	a = m.M
	if JP < rE {
		ib = rE
		goto H
	}
	rG = 0
	rH = m.G1
	JQ = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[52])))
	JR = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[63])))
	JS = m.Env.PyDict_SetItem(m, a6, JQ, JR)
	a = m.M
	if JS < rG {
		ib = rG
		goto H
	}
	jH = 0
	ff = m.G1
	JT = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[102])))
	JU = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[55])))
	JV = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[1])))
	JW = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[103])))
	cG = Fn1698(m, ff+754784, jH, JT, JU, JV, JW)
	a = m.M
	if cG == jH {
		ib = jH
		goto H
	}
	JX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cG)
	a = m.M
	JY = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(JY)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(cG)+64)) = jI
	rI = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < rI {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(jI))) = rI + 1
gU:
	*(*int32)(unsafe.Add(a, uint32(cG)+76)) = a6
	fg = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fg {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = fg + 1
	if fg == 1073741823 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = fg
	if fg != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cG
	do = Fn1696(m, cF, b+84, -2147483647)
	a = m.M
	rJ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < rJ {
		goto cS
	}
	rK = rJ + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = rK
	if rK != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
cS:
	rL = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < rL {
		goto cT
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = rM
	if rM != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
cT:
	if do == 0 {
		am = 161
		an = i
		ao = 0
		ap = d
		aq = f
		goto g
	}
	JZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J0 = m.G9
	J1 = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(J1)+uint32(_consts[104])))
	if JZ != J0 {
		goto gV
	}
	J2 = m.Env.PyDict_SetItem(m, d, rN, do)
	a = m.M
	rO = J2
gW:
	if 0 <= rO {
		goto gX
	}
	n = 161
	o = i
	p = 0
	q = d
	r = do
	s = f
	goto b
gV:
	J3 = m.Env.PyObject_SetItem(m, d, rN, do)
	a = m.M
	rO = J3
	goto gW
gX:
	rP = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < rP {
		goto cU
	}
	rQ = rP + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = rQ
	if rQ != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
cU:
	jJ = 0
	J4 = m.G1
	J5 = *(*int32)(unsafe.Add(a, uint32(J4)+uint32(_consts[19])))
	cH = Fn1695(m, J5)
	a = m.M
	if cH == 0 {
		n = 171
		o = i
		p = 0
		q = d
		r = jJ
		s = f
		goto b
	}
	J6 = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(J6)+uint32(_consts[60])))
	J7 = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	rS = *(*int32)(unsafe.Add(a, uint32(J7)+72))
	if rS == 0 {
		goto gY
	}
	J8 = m.T0[rS].(func(*base.Module, int32, int32) int32)(m, cH, rR)
	a = m.M
	by = J8
gZ:
	if by != 0 {
		goto g0
	}
	B6 = 171
	B7 = cH
	B8 = jJ
	goto bP
gY:
	J9 = m.Env.PyObject_GetAttr(m, cH, rR)
	a = m.M
	by = J9
	goto gZ
g0:
	rT = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < rT {
		goto cV
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = rU
	if rU != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
cV:
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax == 0 {
		ie = 171
		ig = by
		ih = jJ
		goto E
	}
	rV = 0
	rW = m.G1
	Ka = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[105])))
	Kb = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[106])))
	Kc = m.Env.PyDict_SetItem(m, ax, Ka, Kb)
	a = m.M
	if !(rV <= Kc) {
		lr = 171
		ls = ax
		lt = by
		lu = rV
		goto Z
	}
	rX = 0
	rY = m.G1
	Kd = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[72])))
	Ke = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[82])))
	Kf = m.Env.PyDict_SetItem(m, ax, Kd, Ke)
	a = m.M
	if Kf < rX {
		g0 = rX
		goto x
	}
	rZ = 0
	r0 = m.G1
	Kg = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[83])))
	Kh = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[62])))
	Ki = m.Env.PyDict_SetItem(m, ax, Kg, Kh)
	a = m.M
	if Ki < rZ {
		g0 = rZ
		goto x
	}
	r1 = 0
	r2 = m.G1
	Kj = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[107])))
	Kk = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[53])))
	Kl = m.Env.PyDict_SetItem(m, ax, Kj, Kk)
	a = m.M
	if Kl < r1 {
		g0 = r1
		goto x
	}
	r3 = 0
	r4 = m.G1
	Km = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[52])))
	Kn = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[63])))
	Ko = m.Env.PyDict_SetItem(m, ax, Km, Kn)
	a = m.M
	if Ko < r3 {
		g0 = r3
		goto x
	}
	jK = 0
	fh = m.G1
	Kp = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[108])))
	Kq = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[55])))
	Kr = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[1])))
	Ks = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[109])))
	cI = Fn1698(m, fh+754800, jK, Kp, Kq, Kr, Ks)
	a = m.M
	if cI == jK {
		g0 = jK
		goto x
	}
	Kt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cI)
	a = m.M
	Ku = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(Ku)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(cI)+64)) = jL
	r5 = *(*int32)(unsafe.Add(a, uint32(jL)))
	if 1073741823 < r5 {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(jL))) = r5 + 1
g1:
	*(*int32)(unsafe.Add(a, uint32(cI)+76)) = ax
	fi = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fi {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = fi + 1
	if fi == 1073741823 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = fi
	if fi != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cI
	dp = Fn1696(m, by, b+84, -2147483647)
	a = m.M
	r6 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < r6 {
		goto cW
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = r7
	if r7 != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
cW:
	r8 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < r8 {
		goto cX
	}
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = r9
	if r9 != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
cX:
	if dp == 0 {
		am = 171
		an = i
		ao = 0
		ap = d
		aq = f
		goto g
	}
	Kv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Kw = m.G9
	Kx = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(Kx)+uint32(_consts[111])))
	if Kv != Kw {
		goto g2
	}
	Ky = m.Env.PyDict_SetItem(m, d, sa, dp)
	a = m.M
	sb = Ky
g3:
	if 0 <= sb {
		goto g4
	}
	n = 171
	o = i
	p = 0
	q = d
	r = dp
	s = f
	goto b
g2:
	Kz = m.Env.PyObject_SetItem(m, d, sa, dp)
	a = m.M
	sb = Kz
	goto g3
g4:
	sc = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < sc {
		goto cY
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = sd
	if sd != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
cY:
	cJ = m.Env.PyDict_New(m)
	a = m.M
	if cJ == 0 {
		am = 181
		an = i
		ao = 0
		ap = d
		aq = f
		goto g
	}
	se = 0
	sf = m.G1
	KA = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[52])))
	KB = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[58])))
	KC = m.Env.PyDict_SetItem(m, cJ, KA, KB)
	a = m.M
	if KC < se {
		B3 = se
		goto bR
	}
	jM = 0
	fj = m.G1
	KD = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[112])))
	KE = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[55])))
	KF = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[1])))
	KG = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[113])))
	bz = Fn1698(m, fj+754816, jM, KD, KE, KF, KG)
	a = m.M
	if bz == jM {
		B3 = jM
		goto bR
	}
	KH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bz)+76)) = cJ
	fk = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < fk {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = fk + 1
	if fk == 1073741823 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = fk
	if fk != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
ap:
	KI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	KJ = m.G9
	KK = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(KK)+uint32(_consts[114])))
	if KI != KJ {
		goto g5
	}
	KL = m.Env.PyDict_SetItem(m, d, sg, bz)
	a = m.M
	sh = KL
g6:
	si = 0
	if si <= sh {
		goto g7
	}
	jN = 0
	u = 181
	t = i
	v = jN
	w = jN
	x = d
	y = bz
	z = si
	A = f
	B = jN
	goto c
g5:
	KM = m.Env.PyObject_SetItem(m, d, sg, bz)
	a = m.M
	sh = KM
	goto g6
g7:
	sj = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < sj {
		goto cZ
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = sk
	if sk != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
cZ:
	aM = m.Env.PyDict_New(m)
	a = m.M
	if aM == 0 {
		am = 188
		an = i
		ao = 0
		ap = d
		aq = f
		goto g
	}
	sl = 0
	sm = m.G1
	KN = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[115])))
	KO = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[116])))
	KP = m.Env.PyDict_SetItem(m, aM, KN, KO)
	a = m.M
	if KP < sl {
		gZ = sl
		goto y
	}
	sn = 0
	so = m.G1
	KQ = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[117])))
	KR = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[118])))
	KS = m.Env.PyDict_SetItem(m, aM, KQ, KR)
	a = m.M
	if KS < sn {
		gZ = sn
		goto y
	}
	sp = 0
	sq = m.G1
	KT = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[119])))
	KU = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[120])))
	KV = m.Env.PyDict_SetItem(m, aM, KT, KU)
	a = m.M
	if KV < sp {
		gZ = sp
		goto y
	}
	sr = 0
	ss = m.G1
	KW = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[52])))
	KX = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[63])))
	KY = m.Env.PyDict_SetItem(m, aM, KW, KX)
	a = m.M
	if KY < sr {
		gZ = sr
		goto y
	}
	jO = 0
	fl = m.G1
	KZ = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[121])))
	K0 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[55])))
	K1 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[1])))
	K2 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[122])))
	bA = Fn1698(m, fl+754832, jO, KZ, K0, K1, K2)
	a = m.M
	if bA == jO {
		gZ = jO
		goto y
	}
	K3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bA)+76)) = aM
	fm = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fm {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = fm + 1
	if fm == 1073741823 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = fm
	if fm != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aq:
	K4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K5 = m.G9
	K6 = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(K6)+uint32(_consts[123])))
	if K4 != K5 {
		goto g8
	}
	K7 = m.Env.PyDict_SetItem(m, d, st, bA)
	a = m.M
	su = K7
g9:
	if 0 <= su {
		goto ha
	}
	n = 188
	o = i
	p = 0
	q = d
	r = bA
	s = f
	goto b
g8:
	K8 = m.Env.PyObject_SetItem(m, d, st, bA)
	a = m.M
	su = K8
	goto g9
ha:
	sv = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < sv {
		goto c0
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = sw
	if sw != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
c0:
	K9 = m.G1
	La = *(*int32)(unsafe.Add(a, uint32(K9)+uint32(_consts[58])))
	dq = Fn1702(m, i, La, f, d)
	a = m.M
	if dq == 0 {
		lj = hO
		lk = i
		ll = d
		lm = f
		goto ab
	}
	Lb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dq)
	a = m.M
	sx = m.G1
	Lc = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[1])))
	Ld = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[58])))
	Le = m.Env.PyDict_SetItem(m, Lc, Ld, dq)
	a = m.M
	if Le < 0 {
		BY = hO
		BZ = i
		B0 = d
		B1 = dq
		B2 = f
		goto bS
	}
	sy = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < sy {
		goto c1
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = sz
	if sz != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
c1:
	sA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < sA {
		goto c2
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = sB
	if sB != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c2:
	sC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < sC {
		goto c3
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = sD
	if sD != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
c3:
	sE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < sE {
		goto c4
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = sF
	if sF != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c4:
	Lf = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Lf
	P = m.Env.PyTuple_FromArray(m, b+80, int32(1))
	a = m.M
	if P == 0 {
		g = 1
		h = 199
		goto a
	}
	sG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < sG {
		goto hb
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = sG + 1
hb:
	H = Fn1699(m, P)
	a = m.M
	if H != 0 {
		goto hc
	}
	jP = 0
	k3 = 199
	k4 = P
	k5 = jP
	k6 = jP
	k7 = P
	k8 = jP
c5:
	k9 = 0
	u = k3
	t = k4
	v = k9
	w = k5
	x = k9
	y = k9
	z = k6
	A = k7
	B = k8
	goto c
c6:
	lE = 234
	lF = BR
	lG = BS
	lH = 0
	goto U
ar:
	bh = 245
	bi = l
	bj = lg
	bk = j
	bl = c
	bm = bB
	goto p
as:
	bn = 268
	bo = l
	bp = lf
	bq = bC
	br = j
	bs = c
	bt = 0
	goto q
at:
	bh = 271
	bi = l
	bj = le
	bk = j
	bl = c
	bm = bE
	goto p
c7:
	bn = 274
	bo = l
	bp = BQ
	bq = cP
	br = j
	bs = c
	bt = 0
	goto q
c8:
	bh = 277
	bi = l
	bj = BP
	bk = j
	bl = c
	bm = cQ
	goto p
c9:
	bn = 280
	bo = l
	bp = BO
	bq = cR
	br = j
	bs = c
	bt = 0
	goto q
I:
	bh = 284
	bi = l
	bj = ia
	bk = j
	bl = c
	bm = a8
	goto p
J:
	bn = 313
	bo = l
	bp = h9
	bq = a9
	br = j
	bs = c
	bt = 0
	goto q
au:
	bh = 351
	bi = l
	bj = ld
	bk = j
	bl = c
	bm = bL
	goto p
da:
	bn = 372
	bo = l
	bp = BN
	bq = cS
	br = j
	bs = c
	bt = 0
	goto q
av:
	bh = 381
	bi = l
	bj = lc
	bk = j
	bl = c
	bm = bO
	goto p
db:
	aU = 420
	aV = l
	aW = j
	aX = vy
	aY = c
	aZ = cU
	goto l
dc:
	aU = 424
	aV = l
	aW = j
	aX = BM
	aY = c
	aZ = cW
	goto l
dd:
	n = 427
	o = l
	p = cX
	q = j
	r = c
	s = BL
	goto b
de:
	aU = 430
	aV = l
	aW = j
	aX = BK
	aY = c
	aZ = cY
	goto l
df:
	g = 1
	h = 434
	goto a
dg:
	io = BI
	ip = F
	iq = G
	ir = k
	is = BJ
	goto K
m:
	BI = aT
	BJ = 0
	goto dg
d:
	n = K
	o = F
	p = G
	q = L
	r = k
	s = N
	goto b
s:
	lb = 0
	u = eI
	t = F
	v = lb
	w = G
	x = eJ
	y = eK
	z = k
	A = lb
	B = lb
	goto c
dh:
	ag = hW
	ah = F
	ai = G
	aj = BH
	ak = k
	al = c0
	goto h
t:
	T = eG
	U = F
	V = G
	W = eH
	X = k
	goto e
di:
	ag = hX
	ah = F
	ai = G
	aj = BG
	ak = k
	al = c1
	goto h
i:
	n = aB
	o = E
	p = 0
	q = aC
	r = D
	s = e
	goto b
aw:
	n = kB
	o = E
	p = b2
	q = la
	r = D
	s = e
	goto b
hc:
	sH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < sH {
		goto dj
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = sI
	if sI != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
dj:
	I = Fn1700(m, H)
	a = m.M
	if I == 0 {
		lE = 199
		lF = H
		lG = P
		lH = 0
		goto U
	}
	hP = 199
	jQ = m.G1
	sJ = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[124])))
	Lg = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[55])))
	Lh = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[125])))
	C = Fn1701(m, I, H, sJ, sJ, Lg, Lh)
	a = m.M
	if C == 0 {
		lj = hP
		lk = I
		ll = H
		lm = P
		goto ab
	}
	if H == P {
		goto hd
	}
	sK = 0
	Li = m.G1
	Lj = m.Env.PyDict_SetItemString(m, C, Li+95045, P)
	a = m.M
	if Lj < sK {
		bh = hP
		bi = I
		bj = sK
		bk = H
		bl = C
		bm = P
		goto p
	}
hd:
	sL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < sL {
		goto dk
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = sM
	if sM != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
dk:
	Lk = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Ll = m.G9
	sN = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[7])))
	sP = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[126])))
	if Lk != Ll {
		goto he
	}
	Lm = m.Env.PyDict_SetItem(m, C, sP, sO)
	a = m.M
	sQ = Lm
hf:
	sR = 0
	if sR <= sQ {
		goto hg
	}
	T = 214
	U = I
	V = sR
	W = H
	X = C
	goto e
he:
	Ln = m.Env.PyObject_SetItem(m, C, sP, sO)
	a = m.M
	sQ = Ln
	goto hf
hg:
	Lo = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Lp = m.G9
	sS = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[8])))
	sU = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[127])))
	if Lo != Lp {
		goto hh
	}
	Lq = m.Env.PyDict_SetItem(m, C, sU, sT)
	a = m.M
	sV = Lq
hi:
	sW = 0
	if sW <= sV {
		goto hj
	}
	T = 215
	U = I
	V = sW
	W = H
	X = C
	goto e
hh:
	Lr = m.Env.PyObject_SetItem(m, C, sU, sT)
	a = m.M
	sV = Lr
	goto hi
hj:
	Ls = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Lt = m.G9
	sX = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[9])))
	sZ = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[128])))
	if Ls != Lt {
		goto hk
	}
	Lu = m.Env.PyDict_SetItem(m, C, sZ, sY)
	a = m.M
	s0 = Lu
hl:
	jR = 0
	if jR <= s0 {
		goto hm
	}
	T = 216
	U = I
	V = jR
	W = H
	X = C
	goto e
hk:
	Lv = m.Env.PyObject_SetItem(m, C, sZ, sY)
	a = m.M
	s0 = Lv
	goto hl
hm:
	cK = m.Env.PyDict_New(m)
	a = m.M
	if cK == 0 {
		T = 218
		U = I
		V = jR
		W = H
		X = C
		goto e
	}
	s1 = 0
	s2 = m.G1
	Lw = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[52])))
	Lx = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[124])))
	Ly = m.Env.PyDict_SetItem(m, cK, Lw, Lx)
	a = m.M
	if Ly < s1 {
		goto bT
	}
	fn = m.G1
	Lz = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[129])))
	LA = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[55])))
	LB = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[1])))
	LC = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[130])))
	cL = Fn1698(m, fn+754848, 2, Lz, LA, LB, LC)
	a = m.M
	if cL == 0 {
		goto bT
	}
	LD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cL)+76)) = cK
	fo = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < fo {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = fo + 1
	if fo == 1073741823 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = fo
	if fo != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
ax:
	dr = Fn1703(m, cL)
	a = m.M
	if dr == 0 {
		hQ = 0
		u = 218
		t = I
		v = hQ
		w = hQ
		x = H
		y = cL
		z = C
		A = hQ
		B = hQ
		goto c
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < s3 {
		goto dl
	}
	s4 = s3 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = s4
	if s4 != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
dl:
	LE = *(*int32)(unsafe.Add(a, uint32(C)+4))
	LF = m.G9
	LG = m.G1
	s5 = *(*int32)(unsafe.Add(a, uint32(LG)+uint32(_consts[131])))
	if LE != LF {
		goto hn
	}
	LH = m.Env.PyDict_SetItem(m, C, s5, dr)
	a = m.M
	s6 = LH
ho:
	if 0 <= s6 {
		goto hp
	}
	n = 218
	o = I
	p = 0
	q = H
	r = C
	s = dr
	goto b
hn:
	LI = m.Env.PyObject_SetItem(m, C, s5, dr)
	a = m.M
	s6 = LI
	goto ho
hp:
	s7 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < s7 {
		goto dm
	}
	s8 = s7 + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = s8
	if s8 != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
dm:
	cM = m.Env.PyDict_New(m)
	a = m.M
	if cM == 0 {
		T = 222
		U = I
		V = 0
		W = H
		X = C
		goto e
	}
	s9 = 0
	ta = m.G1
	LJ = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[52])))
	LK = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[53])))
	LL = m.Env.PyDict_SetItem(m, cM, LJ, LK)
	a = m.M
	if LL < s9 {
		BX = s9
		goto bU
	}
	jS = 0
	fp = m.G1
	LM = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[132])))
	LN = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[55])))
	LO = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[1])))
	LP = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[133])))
	ds = Fn1698(m, fp+754864, jS, LM, LN, LO, LP)
	a = m.M
	if ds == jS {
		BX = jS
		goto bU
	}
	LQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ds)+76)) = cM
	fq = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < fq {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = fq + 1
	if fq == 1073741823 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = fq
	if fq != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
ay:
	tb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = tb
	LR = m.G1
	LS = *(*int32)(unsafe.Add(a, uint32(LR)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ds
	dt = Fn1696(m, LS, b+84, -2147483647)
	a = m.M
	tc = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < tc {
		goto dn
	}
	td = tc + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = td
	if td != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
dn:
	if dt == 0 {
		BU = 222
		BV = tb
		goto bV
	}
	LT = *(*int32)(unsafe.Add(a, uint32(C)+4))
	LU = m.G9
	LV = m.G1
	te = *(*int32)(unsafe.Add(a, uint32(LV)+uint32(_consts[135])))
	if LT != LU {
		goto hq
	}
	LW = m.Env.PyDict_SetItem(m, C, te, dt)
	a = m.M
	tf = LW
hr:
	if 0 <= tf {
		goto hs
	}
	n = 222
	o = I
	p = 0
	q = H
	r = C
	s = dt
	goto b
hq:
	LX = m.Env.PyObject_SetItem(m, C, te, dt)
	a = m.M
	tf = LX
	goto hr
hs:
	tg = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < tg {
		goto do
	}
	th = tg + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = th
	if th != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
do:
	cN = m.Env.PyDict_New(m)
	a = m.M
	if cN == 0 {
		T = 226
		U = I
		V = 0
		W = H
		X = C
		goto e
	}
	ti = 0
	tj = m.G1
	LY = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[52])))
	LZ = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[53])))
	L0 = m.Env.PyDict_SetItem(m, cN, LY, LZ)
	a = m.M
	if L0 < ti {
		BT = ti
		goto bW
	}
	jT = 0
	fr = m.G1
	L3 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[136])))
	L5 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[55])))
	L7 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[1])))
	Ma = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[137])))
	du = Fn1698(m, fr+754880, jT, L3, L5, L7, Ma)
	a = m.M
	if du == jT {
		BT = jT
		goto bW
	}
	Mb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(du)+76)) = cN
	fs = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < fs {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = fs + 1
	if fs == 1073741823 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = fs
	if fs != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
az:
	tk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = tk
	Mc = m.G1
	Md = *(*int32)(unsafe.Add(a, uint32(Mc)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = du
	dv = Fn1696(m, Md, b+84, -2147483647)
	a = m.M
	tl = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < tl {
		goto dp
	}
	tm = tl + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = tm
	if tm != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
dp:
	if dv == 0 {
		BU = 226
		BV = tk
		goto bV
	}
	Me = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Mf = m.G9
	Mg = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(Mg)+uint32(_consts[138])))
	if Me != Mf {
		goto ht
	}
	Mh = m.Env.PyDict_SetItem(m, C, tn, dv)
	a = m.M
	to = Mh
hu:
	if 0 <= to {
		goto hv
	}
	n = 226
	o = I
	p = 0
	q = H
	r = C
	s = dv
	goto b
ht:
	Mi = m.Env.PyObject_SetItem(m, C, tn, dv)
	a = m.M
	to = Mi
	goto hu
hv:
	tp = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < tp {
		goto dq
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = tq
	if tq != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
dq:
	Mj = m.G1
	Mk = *(*int32)(unsafe.Add(a, uint32(Mj)+uint32(_consts[124])))
	dw = Fn1702(m, I, Mk, H, C)
	a = m.M
	if dw == 0 {
		T = hP
		U = I
		V = 0
		W = H
		X = C
		goto e
	}
	Ml = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dw)
	a = m.M
	tr = m.G1
	Mm = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[1])))
	Mn = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[124])))
	Mo = m.Env.PyDict_SetItem(m, Mm, Mn, dw)
	a = m.M
	if Mo < 0 {
		BY = hP
		BZ = I
		B0 = H
		B1 = C
		B2 = dw
		goto bS
	}
	ts = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < ts {
		goto dr
	}
	tt = ts + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = tt
	if tt != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
dr:
	tu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < tu {
		goto ds
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = tv
	if tv != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ds:
	tw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < tw {
		goto dt
	}
	tx = tw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = tx
	if tx != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
dt:
	ty = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ty {
		goto du
	}
	tz = ty + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = tz
	if tz != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
du:
	Mp = m.G1
	Mq = *(*int32)(unsafe.Add(a, uint32(Mp)+uint32(_consts[124])))
	cO = Fn1695(m, Mq)
	a = m.M
	if cO == 0 {
		goto bX
	}
	Mr = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(Mr)+uint32(_consts[131])))
	Ms = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	tB = *(*int32)(unsafe.Add(a, uint32(Ms)+72))
	if tB == 0 {
		goto hw
	}
	Mt = m.T0[tB].(func(*base.Module, int32, int32) int32)(m, cO, tA)
	a = m.M
	eo = Mt
hx:
	if eo != 0 {
		goto hy
	}
	aD = 231
	aE = cO
	aF = 0
	goto o
hw:
	Mu = m.Env.PyObject_GetAttr(m, cO, tA)
	a = m.M
	eo = Mu
	goto hx
hy:
	tC = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < tC {
		goto dv
	}
	tD = tC + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = tD
	if tD != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
dv:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ep = Fn1696(m, eo, b+84, -2147483648)
	a = m.M
	tE = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < tE {
		goto dw
	}
	tF = tE + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = tF
	if tF != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
dw:
	if ep == 0 {
		goto bX
	}
	jU = 0
	tG = m.G1
	Mv = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[1])))
	Mw = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[139])))
	Mx = m.Env.PyDict_SetItem(m, Mv, Mw, ep)
	a = m.M
	if !(jU <= Mx) {
		gW = 231
		gX = jU
		gY = ep
		goto C
	}
	tH = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < tH {
		goto dx
	}
	tI = tH + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = tI
	if tI != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
dx:
	My = m.G1
	Mz = *(*int32)(unsafe.Add(a, uint32(My)+uint32(_consts[29])))
	dx = Fn1695(m, Mz)
	a = m.M
	if dx == 0 {
		g = 1
		h = 234
		goto a
	}
	MA = m.G1
	YE = *(*int64)(unsafe.Add(a, uint32(MA)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = YE
	eq = m.Env.PyTuple_FromArray(m, b+80, int32(2))
	a = m.M
	if eq == 0 {
		gW = 234
		gX = jU
		gY = dx
		goto C
	}
	er = Fn1704(m, dx, eq)
	a = m.M
	if er == 0 {
		BR = dx
		BS = eq
		goto c6
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < tJ {
		goto dy
	}
	tK = tJ + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = tK
	if tK != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
dy:
	tL = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < tL {
		goto dz
	}
	tM = tL + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = tM
	if tM != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = er
	tN = 0
	tO = 234
	Q = m.Env.PyTuple_FromArray(m, b+80, int32(1))
	a = m.M
	if Q == 0 {
		hR = 0
		bn = tO
		bo = er
		bp = hR
		bq = hR
		br = hR
		bs = tN
		bt = hR
		goto q
	}
	tP = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < tP {
		goto dA
	}
	tQ = tP + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = tQ
	if tQ != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
dA:
	tR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < tR {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = tR + 1
hz:
	j = Fn1699(m, Q)
	a = m.M
	if j == 0 {
		tS = 0
		k3 = tO
		k4 = Q
		k5 = tS
		k6 = tN
		k7 = Q
		k8 = tS
		goto c5
	}
	tT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < tT {
		goto dB
	}
	tU = tT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = tU
	if tU != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
dB:
	l = Fn1700(m, j)
	a = m.M
	if l == 0 {
		BR = j
		BS = Q
		goto c6
	}
	hS = 234
	jV = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[141])))
	MB = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[55])))
	MC = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[142])))
	c = Fn1701(m, l, j, tV, tV, MB, MC)
	a = m.M
	if c == 0 {
		lj = hS
		lk = l
		ll = j
		lm = Q
		goto ab
	}
	if j == Q {
		goto hA
	}
	tW = 0
	MD = m.G1
	ME = m.Env.PyDict_SetItemString(m, c, MD+95045, Q)
	a = m.M
	if ME < tW {
		bh = hS
		bi = l
		bj = tW
		bk = j
		bl = c
		bm = Q
		goto p
	}
hA:
	tX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < tX {
		goto dC
	}
	tY = tX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = tY
	if tY != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
dC:
	bB = m.Env.PyDict_New(m)
	a = m.M
	if bB == 0 {
		T = 245
		U = l
		V = 0
		W = j
		X = c
		goto e
	}
	tZ = 0
	t0 = m.G1
	MF = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[143])))
	MG = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[144])))
	MH = m.Env.PyDict_SetItem(m, bB, MF, MG)
	a = m.M
	if MH < tZ {
		lg = tZ
		goto ar
	}
	t1 = 0
	t2 = m.G1
	MI = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[52])))
	MJ = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[63])))
	MK = m.Env.PyDict_SetItem(m, bB, MI, MJ)
	a = m.M
	if MK < t1 {
		lg = t1
		goto ar
	}
	jW = 0
	ft = m.G1
	ML = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[145])))
	MM = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[55])))
	MN = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[1])))
	MO = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[146])))
	a7 = Fn1698(m, ft+754904, jW, ML, MM, MN, MO)
	a = m.M
	if a7 == jW {
		lg = jW
		goto ar
	}
	MP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	MQ = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(MQ)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(a7)+64)) = jX
	t3 = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < t3 {
		goto hB
	}
	*(*int32)(unsafe.Add(a, uint32(jX))) = t3 + 1
hB:
	*(*int32)(unsafe.Add(a, uint32(a7)+76)) = bB
	fu = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fu {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = fu + 1
	if fu == 1073741823 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = fu
	if fu != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aA:
	MR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	MS = m.G9
	MT = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(MT)+uint32(_consts[147])))
	if MR != MS {
		goto hC
	}
	MU = m.Env.PyDict_SetItem(m, c, t4, a7)
	a = m.M
	t5 = MU
hD:
	t6 = 0
	if t6 <= t5 {
		goto hE
	}
	n = 245
	o = l
	p = a7
	q = j
	r = c
	s = t6
	goto b
hC:
	MV = m.Env.PyObject_SetItem(m, c, t4, a7)
	a = m.M
	t5 = MV
	goto hD
hE:
	t7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < t7 {
		goto dD
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = t8
	if t8 != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
dD:
	bC = m.Env.PyDict_New(m)
	a = m.M
	if bC == 0 {
		T = 268
		U = l
		V = 0
		W = j
		X = c
		goto e
	}
	t9 = 0
	ua = m.G1
	MW = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[148])))
	MX = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[149])))
	MY = m.Env.PyDict_SetItem(m, bC, MW, MX)
	a = m.M
	if MY < t9 {
		lf = t9
		goto as
	}
	ub = 0
	uc = m.G1
	MZ = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[52])))
	M0 = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[53])))
	M1 = m.Env.PyDict_SetItem(m, bC, MZ, M0)
	a = m.M
	if M1 < ub {
		lf = ub
		goto as
	}
	jY = 0
	fv = m.G1
	M2 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[150])))
	M3 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[55])))
	M4 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[1])))
	M5 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[151])))
	bD = Fn1698(m, fv+754920, jY, M2, M3, M4, M5)
	a = m.M
	if bD == jY {
		lf = jY
		goto as
	}
	M6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bD)+76)) = bC
	fw = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fw {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = fw + 1
	if fw == 1073741823 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = fw
	if fw != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aB:
	M7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	M8 = m.G9
	M9 = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(M9)+uint32(_consts[152])))
	if M7 != M8 {
		goto hF
	}
	Na = m.Env.PyDict_SetItem(m, c, ud, bD)
	a = m.M
	ue = Na
hG:
	if 0 <= ue {
		goto hH
	}
	n = 268
	o = l
	p = 0
	q = j
	r = c
	s = bD
	goto b
hF:
	Nb = m.Env.PyObject_SetItem(m, c, ud, bD)
	a = m.M
	ue = Nb
	goto hG
hH:
	uf = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < uf {
		goto dE
	}
	ug = uf + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ug
	if ug != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
dE:
	bE = m.Env.PyDict_New(m)
	a = m.M
	if bE == 0 {
		T = 271
		U = l
		V = 0
		W = j
		X = c
		goto e
	}
	uh = 0
	ui = m.G1
	Nc = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[49])))
	Nd = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[50])))
	Ne = m.Env.PyDict_SetItem(m, bE, Nc, Nd)
	a = m.M
	if Ne < uh {
		le = uh
		goto at
	}
	uj = 0
	uk = m.G1
	Nf = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[52])))
	Ng = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[50])))
	Nh = m.Env.PyDict_SetItem(m, bE, Nf, Ng)
	a = m.M
	if Nh < uj {
		le = uj
		goto at
	}
	jZ = 0
	fx = m.G1
	Ni = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[153])))
	Nj = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[55])))
	Nk = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[1])))
	Nl = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[154])))
	bF = Fn1698(m, fx+754936, jZ, Ni, Nj, Nk, Nl)
	a = m.M
	if bF == jZ {
		le = jZ
		goto at
	}
	Nm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+76)) = bE
	fy = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fy {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = fy + 1
	if fy == 1073741823 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = fy
	if fy != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aC:
	Nn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	No = m.G9
	Np = m.G1
	ul = *(*int32)(unsafe.Add(a, uint32(Np)+uint32(_consts[155])))
	if Nn != No {
		goto hI
	}
	Nq = m.Env.PyDict_SetItem(m, c, ul, bF)
	a = m.M
	um = Nq
hJ:
	un = 0
	if un <= um {
		goto hK
	}
	n = 271
	o = l
	p = bF
	q = j
	r = c
	s = un
	goto b
hI:
	Nr = m.Env.PyObject_SetItem(m, c, ul, bF)
	a = m.M
	um = Nr
	goto hJ
hK:
	uo = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < uo {
		goto dF
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = up
	if up != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
dF:
	cP = m.Env.PyDict_New(m)
	a = m.M
	if cP == 0 {
		T = 274
		U = l
		V = 0
		W = j
		X = c
		goto e
	}
	uq = 0
	ur = m.G1
	Ns = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[52])))
	Nt = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[156])))
	Nu = m.Env.PyDict_SetItem(m, cP, Ns, Nt)
	a = m.M
	if Nu < uq {
		BQ = uq
		goto c7
	}
	j0 = 0
	fz = m.G1
	Nv = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[157])))
	Nw = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[55])))
	Nx = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[1])))
	Ny = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[158])))
	bG = Fn1698(m, fz+754952, j0, Nv, Nw, Nx, Ny)
	a = m.M
	if bG == j0 {
		BQ = j0
		goto c7
	}
	Nz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bG)+76)) = cP
	fA = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < fA {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = fA + 1
	if fA == 1073741823 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = fA
	if fA != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
aD:
	NA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	NB = m.G9
	NC = m.G1
	us = *(*int32)(unsafe.Add(a, uint32(NC)+uint32(_consts[159])))
	if NA != NB {
		goto hL
	}
	ND = m.Env.PyDict_SetItem(m, c, us, bG)
	a = m.M
	ut = ND
hM:
	if 0 <= ut {
		goto hN
	}
	n = 274
	o = l
	p = 0
	q = j
	r = c
	s = bG
	goto b
hL:
	NE = m.Env.PyObject_SetItem(m, c, us, bG)
	a = m.M
	ut = NE
	goto hM
hN:
	uu = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < uu {
		goto dG
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = uv
	if uv != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
dG:
	cQ = m.Env.PyDict_New(m)
	a = m.M
	if cQ == 0 {
		T = 277
		U = l
		V = 0
		W = j
		X = c
		goto e
	}
	uw = 0
	ux = m.G1
	NF = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[52])))
	NG = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[160])))
	NH = m.Env.PyDict_SetItem(m, cQ, NF, NG)
	a = m.M
	if NH < uw {
		BP = uw
		goto c8
	}
	j1 = 0
	fB = m.G1
	NI = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[161])))
	NJ = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[55])))
	NK = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[1])))
	NL = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[162])))
	bH = Fn1698(m, fB+754968, j1, NI, NJ, NK, NL)
	a = m.M
	if bH == j1 {
		BP = j1
		goto c8
	}
	NM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+76)) = cQ
	fC = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < fC {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fC + 1
	if fC == 1073741823 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fC
	if fC != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
aE:
	NN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	NO = m.G9
	NP = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(NP)+uint32(_consts[163])))
	if NN != NO {
		goto hO
	}
	NQ = m.Env.PyDict_SetItem(m, c, uy, bH)
	a = m.M
	uz = NQ
hP:
	uA = 0
	if uA <= uz {
		goto hQ
	}
	n = 277
	o = l
	p = bH
	q = j
	r = c
	s = uA
	goto b
hO:
	NR = m.Env.PyObject_SetItem(m, c, uy, bH)
	a = m.M
	uz = NR
	goto hP
hQ:
	uB = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < uB {
		goto dH
	}
	uC = uB + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = uC
	if uC != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
dH:
	cR = m.Env.PyDict_New(m)
	a = m.M
	if cR == 0 {
		T = 280
		U = l
		V = 0
		W = j
		X = c
		goto e
	}
	uD = 0
	uE = m.G1
	NS = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[52])))
	NT = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[50])))
	NU = m.Env.PyDict_SetItem(m, cR, NS, NT)
	a = m.M
	if NU < uD {
		BO = uD
		goto c9
	}
	j2 = 0
	fD = m.G1
	NV = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[164])))
	NW = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[55])))
	NX = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[1])))
	NY = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[165])))
	bI = Fn1698(m, fD+754984, j2, NV, NW, NX, NY)
	a = m.M
	if bI == j2 {
		BO = j2
		goto c9
	}
	NZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+76)) = cR
	fE = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < fE {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = fE + 1
	if fE == 1073741823 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = fE
	if fE != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
aF:
	N0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N1 = m.G9
	N2 = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(N2)+uint32(_consts[166])))
	if N0 != N1 {
		goto hR
	}
	N3 = m.Env.PyDict_SetItem(m, c, uF, bI)
	a = m.M
	uG = N3
hS:
	if 0 <= uG {
		goto hT
	}
	n = 280
	o = l
	p = 0
	q = j
	r = c
	s = bI
	goto b
hR:
	N4 = m.Env.PyObject_SetItem(m, c, uF, bI)
	a = m.M
	uG = N4
	goto hS
hT:
	uH = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < uH {
		goto dI
	}
	uI = uH + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = uI
	if uI != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
dI:
	a8 = m.Env.PyDict_New(m)
	a = m.M
	if a8 == 0 {
		uJ = 0
		ag = 284
		ah = l
		ai = uJ
		aj = j
		ak = c
		al = uJ
		goto h
	}
	uK = 0
	uL = m.G1
	N5 = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[49])))
	N6 = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[50])))
	N7 = m.Env.PyDict_SetItem(m, a8, N5, N6)
	a = m.M
	if N7 < uK {
		ia = uK
		goto I
	}
	uM = 0
	uN = m.G1
	N8 = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[51])))
	N9 = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[50])))
	Oa = m.Env.PyDict_SetItem(m, a8, N8, N9)
	a = m.M
	if Oa < uM {
		ia = uM
		goto I
	}
	uO = 0
	uP = m.G1
	Ob = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[52])))
	Oc = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[141])))
	Od = m.Env.PyDict_SetItem(m, a8, Ob, Oc)
	a = m.M
	if Od < uO {
		ia = uO
		goto I
	}
	j3 = 0
	fF = m.G1
	Oe = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[167])))
	Of = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[55])))
	Og = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[1])))
	Oh = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[168])))
	bJ = Fn1698(m, fF+755000, j3, Oe, Of, Og, Oh)
	a = m.M
	if bJ == j3 {
		ia = j3
		goto I
	}
	Oi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bJ)+76)) = a8
	fG = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fG {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = fG + 1
	if fG == 1073741823 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = fG
	if fG != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aG:
	Oj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ok = m.G9
	Ol = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(Ol)+uint32(_consts[169])))
	if Oj != Ok {
		goto hU
	}
	Om = m.Env.PyDict_SetItem(m, c, uQ, bJ)
	a = m.M
	uR = Om
hV:
	uS = 0
	if uS <= uR {
		goto hW
	}
	n = 284
	o = l
	p = bJ
	q = j
	r = c
	s = uS
	goto b
hU:
	On = m.Env.PyObject_SetItem(m, c, uQ, bJ)
	a = m.M
	uR = On
	goto hV
hW:
	uT = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < uT {
		goto dJ
	}
	uU = uT + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = uU
	if uU != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
dJ:
	a9 = m.Env.PyDict_New(m)
	a = m.M
	if a9 == 0 {
		uV = 0
		ag = 313
		ah = l
		ai = uV
		aj = j
		ak = c
		al = uV
		goto h
	}
	uW = 0
	uX = m.G1
	Oo = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[49])))
	Op = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[50])))
	Oq = m.Env.PyDict_SetItem(m, a9, Oo, Op)
	a = m.M
	if Oq < uW {
		h9 = uW
		goto J
	}
	uY = 0
	uZ = m.G1
	Or = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[51])))
	Os = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[50])))
	Ot = m.Env.PyDict_SetItem(m, a9, Or, Os)
	a = m.M
	if Ot < uY {
		h9 = uY
		goto J
	}
	u0 = 0
	u1 = m.G1
	Ou = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[52])))
	Ov = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[141])))
	Ow = m.Env.PyDict_SetItem(m, a9, Ou, Ov)
	a = m.M
	if Ow < u0 {
		h9 = u0
		goto J
	}
	j4 = 0
	fH = m.G1
	Ox = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[170])))
	Oy = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[55])))
	Oz = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[1])))
	OA = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[171])))
	bK = Fn1698(m, fH+755016, j4, Ox, Oy, Oz, OA)
	a = m.M
	if bK == j4 {
		h9 = j4
		goto J
	}
	OB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+76)) = a9
	fI = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fI {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fI + 1
	if fI == 1073741823 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fI
	if fI != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aH:
	OC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	OD = m.G9
	OE = m.G1
	u2 = *(*int32)(unsafe.Add(a, uint32(OE)+uint32(_consts[172])))
	if OC != OD {
		goto hX
	}
	OF = m.Env.PyDict_SetItem(m, c, u2, bK)
	a = m.M
	u3 = OF
hY:
	if 0 <= u3 {
		goto hZ
	}
	n = 313
	o = l
	p = 0
	q = j
	r = c
	s = bK
	goto b
hX:
	OG = m.Env.PyObject_SetItem(m, c, u2, bK)
	a = m.M
	u3 = OG
	goto hY
hZ:
	u4 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < u4 {
		goto dK
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = u5
	if u5 != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
dK:
	bL = m.Env.PyDict_New(m)
	a = m.M
	if bL == 0 {
		u6 = 0
		ag = 351
		ah = l
		ai = u6
		aj = j
		ak = c
		al = u6
		goto h
	}
	u7 = 0
	u8 = m.G1
	OH = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[49])))
	OI = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[50])))
	OJ = m.Env.PyDict_SetItem(m, bL, OH, OI)
	a = m.M
	if OJ < u7 {
		ld = u7
		goto au
	}
	u9 = 0
	va = m.G1
	OK = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[52])))
	OL = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[141])))
	OM = m.Env.PyDict_SetItem(m, bL, OK, OL)
	a = m.M
	if OM < u9 {
		ld = u9
		goto au
	}
	j5 = 0
	fJ = m.G1
	ON = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[173])))
	OO = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[55])))
	OP = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[1])))
	OQ = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[174])))
	bM = Fn1698(m, fJ+755032, j5, ON, OO, OP, OQ)
	a = m.M
	if bM == j5 {
		ld = j5
		goto au
	}
	OR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM)+76)) = bL
	fK = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fK {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = fK + 1
	if fK == 1073741823 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = fK
	if fK != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aI:
	OS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	OT = m.G9
	OU = m.G1
	vb = *(*int32)(unsafe.Add(a, uint32(OU)+uint32(_consts[175])))
	if OS != OT {
		goto h0
	}
	OV = m.Env.PyDict_SetItem(m, c, vb, bM)
	a = m.M
	vc = OV
h1:
	vd = 0
	if vd <= vc {
		goto h2
	}
	n = 351
	o = l
	p = bM
	q = j
	r = c
	s = vd
	goto b
h0:
	OW = m.Env.PyObject_SetItem(m, c, vb, bM)
	a = m.M
	vc = OW
	goto h1
h2:
	ve = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ve {
		goto dL
	}
	vf = ve + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = vf
	if vf != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
dL:
	cS = m.Env.PyDict_New(m)
	a = m.M
	if cS == 0 {
		vg = 0
		ag = 372
		ah = l
		ai = vg
		aj = j
		ak = c
		al = vg
		goto h
	}
	vh = 0
	vi = m.G1
	OX = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[52])))
	OY = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[50])))
	OZ = m.Env.PyDict_SetItem(m, cS, OX, OY)
	a = m.M
	if OZ < vh {
		BN = vh
		goto da
	}
	j6 = 0
	fL = m.G1
	O0 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[176])))
	O1 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[55])))
	O2 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[1])))
	O3 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[177])))
	bN = Fn1698(m, fL+755048, j6, O0, O1, O2, O3)
	a = m.M
	if bN == j6 {
		BN = j6
		goto da
	}
	O4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+76)) = cS
	fM = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < fM {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = fM + 1
	if fM == 1073741823 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = fM
	if fM != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
aJ:
	O5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O6 = m.G9
	O7 = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(O7)+uint32(_consts[178])))
	if O5 != O6 {
		goto h3
	}
	O8 = m.Env.PyDict_SetItem(m, c, vj, bN)
	a = m.M
	vk = O8
h4:
	if 0 <= vk {
		goto h5
	}
	n = 372
	o = l
	p = 0
	q = j
	r = c
	s = bN
	goto b
h3:
	O9 = m.Env.PyObject_SetItem(m, c, vj, bN)
	a = m.M
	vk = O9
	goto h4
h5:
	vl = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < vl {
		goto dM
	}
	vm = vl + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = vm
	if vm != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
dM:
	bO = m.Env.PyDict_New(m)
	a = m.M
	if bO == 0 {
		vn = 0
		ag = 381
		ah = l
		ai = vn
		aj = j
		ak = c
		al = vn
		goto h
	}
	vo = 0
	vp = m.G1
	Pa = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[179])))
	Pb = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[180])))
	Pc = m.Env.PyDict_SetItem(m, bO, Pa, Pb)
	a = m.M
	if Pc < vo {
		lc = vo
		goto av
	}
	j7 = 0
	vq = m.G1
	Pd = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[52])))
	Pe = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[141])))
	Pf = m.Env.PyDict_SetItem(m, bO, Pd, Pe)
	a = m.M
	if Pf < j7 {
		lc = j7
		goto av
	}
	fN = m.G1
	Pg = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[181])))
	Ph = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[55])))
	Pi = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[1])))
	Pj = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[182])))
	cT = Fn1698(m, fN+755064, 2, Pg, Ph, Pi, Pj)
	a = m.M
	if cT == 0 {
		lc = j7
		goto av
	}
	Pk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cT)+76)) = bO
	fO = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fO {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = fO + 1
	if fO == 1073741823 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = fO
	if fO != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aK:
	dy = Fn1703(m, cT)
	a = m.M
	if dy == 0 {
		ag = 381
		ah = l
		ai = cT
		aj = j
		ak = c
		al = 0
		goto h
	}
	vr = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < vr {
		goto dN
	}
	vs = vr + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = vs
	if vs != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
dN:
	Pl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Pm = m.G9
	Pn = m.G1
	vt = *(*int32)(unsafe.Add(a, uint32(Pn)+uint32(_consts[183])))
	if Pl != Pm {
		goto h6
	}
	Po = m.Env.PyDict_SetItem(m, c, vt, dy)
	a = m.M
	vu = Po
h7:
	if 0 <= vu {
		goto h8
	}
	n = 381
	o = l
	p = 0
	q = j
	r = c
	s = dy
	goto b
h6:
	Pp = m.Env.PyObject_SetItem(m, c, vt, dy)
	a = m.M
	vu = Pp
	goto h7
h8:
	vv = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < vv {
		goto dO
	}
	vw = vv + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = vw
	if vw != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
dO:
	cU = m.Env.PyDict_New(m)
	a = m.M
	if cU == 0 {
		vx = 0
		ag = 420
		ah = l
		ai = vx
		aj = j
		ak = c
		al = vx
		goto h
	}
	vy = 0
	vz = m.G1
	Pq = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[52])))
	Pr = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[141])))
	Ps = m.Env.PyDict_SetItem(m, cU, Pq, Pr)
	a = m.M
	if Ps < vy {
		goto db
	}
	fP = m.G1
	Pt = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[184])))
	Pu = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[55])))
	Pv = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[1])))
	Pw = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[185])))
	cV = Fn1698(m, fP+755080, 2, Pt, Pu, Pv, Pw)
	a = m.M
	if cV == 0 {
		goto db
	}
	Px = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cV)+76)) = cU
	fQ = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < fQ {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = fQ + 1
	if fQ == 1073741823 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = fQ
	if fQ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
aL:
	dz = Fn1703(m, cV)
	a = m.M
	if dz == 0 {
		ag = 420
		ah = l
		ai = cV
		aj = j
		ak = c
		al = 0
		goto h
	}
	vA = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < vA {
		goto dP
	}
	vB = vA + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = vB
	if vB != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
dP:
	Py = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Pz = m.G9
	PA = m.G1
	vC = *(*int32)(unsafe.Add(a, uint32(PA)+uint32(_consts[131])))
	if Py != Pz {
		goto h9
	}
	PB = m.Env.PyDict_SetItem(m, c, vC, dz)
	a = m.M
	vD = PB
ia:
	if 0 <= vD {
		goto ib
	}
	n = 420
	o = l
	p = 0
	q = j
	r = c
	s = dz
	goto b
h9:
	PC = m.Env.PyObject_SetItem(m, c, vC, dz)
	a = m.M
	vD = PC
	goto ia
ib:
	vE = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < vE {
		goto dQ
	}
	vF = vE + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = vF
	if vF != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
dQ:
	cW = m.Env.PyDict_New(m)
	a = m.M
	if cW == 0 {
		vG = 0
		ag = 424
		ah = l
		ai = vG
		aj = j
		ak = c
		al = vG
		goto h
	}
	vH = 0
	vI = m.G1
	PD = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[52])))
	PE = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[186])))
	PF = m.Env.PyDict_SetItem(m, cW, PD, PE)
	a = m.M
	if PF < vH {
		BM = vH
		goto dc
	}
	j8 = 0
	fR = m.G1
	PG = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[187])))
	PH = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[55])))
	PI = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[1])))
	PJ = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[188])))
	bP = Fn1698(m, fR+755096, j8, PG, PH, PI, PJ)
	a = m.M
	if bP == j8 {
		BM = j8
		goto dc
	}
	PK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+76)) = cW
	fS = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < fS {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = fS + 1
	if fS == 1073741823 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = fS
	if fS != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
aM:
	PL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	PM = m.G9
	PN = m.G1
	vJ = *(*int32)(unsafe.Add(a, uint32(PN)+uint32(_consts[189])))
	if PL != PM {
		goto ic
	}
	PO = m.Env.PyDict_SetItem(m, c, vJ, bP)
	a = m.M
	vK = PO
id:
	vL = 0
	if vL <= vK {
		goto ie
	}
	n = 424
	o = l
	p = bP
	q = j
	r = c
	s = vL
	goto b
ic:
	PP = m.Env.PyObject_SetItem(m, c, vJ, bP)
	a = m.M
	vK = PP
	goto id
ie:
	vM = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < vM {
		goto dR
	}
	vN = vM + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = vN
	if vN != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
dR:
	cX = m.Env.PyDict_New(m)
	a = m.M
	if cX == 0 {
		vO = 0
		ag = 427
		ah = l
		ai = vO
		aj = j
		ak = c
		al = vO
		goto h
	}
	vP = 0
	vQ = m.G1
	PQ = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[52])))
	PR = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[190])))
	PS = m.Env.PyDict_SetItem(m, cX, PQ, PR)
	a = m.M
	if PS < vP {
		BL = vP
		goto dd
	}
	j9 = 0
	fT = m.G1
	PT = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[191])))
	PU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[55])))
	PV = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[1])))
	PW = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[192])))
	bQ = Fn1698(m, fT+755112, j9, PT, PU, PV, PW)
	a = m.M
	if bQ == j9 {
		BL = j9
		goto dd
	}
	PX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+76)) = cX
	fU = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < fU {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = fU + 1
	if fU == 1073741823 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = fU
	if fU != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
aN:
	PY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	PZ = m.G9
	P0 = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(P0)+uint32(_consts[193])))
	if PY != PZ {
		goto ig
	}
	P1 = m.Env.PyDict_SetItem(m, c, vR, bQ)
	a = m.M
	vS = P1
ih:
	if 0 <= vS {
		goto ii
	}
	hT = 0
	u = 427
	t = l
	v = hT
	w = hT
	x = j
	y = hT
	z = c
	A = bQ
	B = hT
	goto c
ig:
	P2 = m.Env.PyObject_SetItem(m, c, vR, bQ)
	a = m.M
	vS = P2
	goto ih
ii:
	vT = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < vT {
		goto dS
	}
	vU = vT + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = vU
	if vU != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
dS:
	cY = m.Env.PyDict_New(m)
	a = m.M
	if cY == 0 {
		vV = 0
		ag = 430
		ah = l
		ai = vV
		aj = j
		ak = c
		al = vV
		goto h
	}
	vW = 0
	vX = m.G1
	P3 = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[52])))
	P4 = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[194])))
	P5 = m.Env.PyDict_SetItem(m, cY, P3, P4)
	a = m.M
	if P5 < vW {
		BK = vW
		goto de
	}
	ka = 0
	fV = m.G1
	P6 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[195])))
	P7 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[55])))
	P8 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[1])))
	P9 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[196])))
	bR = Fn1698(m, fV+755128, ka, P6, P7, P8, P9)
	a = m.M
	if bR == ka {
		BK = ka
		goto de
	}
	Qa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+76)) = cY
	fW = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < fW {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = fW + 1
	if fW == 1073741823 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = fW
	if fW != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
aO:
	Qb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Qc = m.G9
	Qd = m.G1
	vY = *(*int32)(unsafe.Add(a, uint32(Qd)+uint32(_consts[197])))
	if Qb != Qc {
		goto ij
	}
	Qe = m.Env.PyDict_SetItem(m, c, vY, bR)
	a = m.M
	vZ = Qe
ik:
	v0 = 0
	if v0 <= vZ {
		goto il
	}
	n = 430
	o = l
	p = bR
	q = j
	r = c
	s = v0
	goto b
ij:
	Qf = m.Env.PyObject_SetItem(m, c, vY, bR)
	a = m.M
	vZ = Qf
	goto ik
il:
	v1 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < v1 {
		goto dT
	}
	v2 = v1 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = v2
	if v2 != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
dT:
	Qg = m.G1
	Qh = *(*int32)(unsafe.Add(a, uint32(Qg)+uint32(_consts[141])))
	dA = Fn1702(m, l, Qh, j, c)
	a = m.M
	if dA == 0 {
		v3 = 0
		ag = hS
		ah = l
		ai = v3
		aj = j
		ak = c
		al = v3
		goto h
	}
	Qi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dA)
	a = m.M
	v4 = 0
	v5 = m.G1
	Qj = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[1])))
	Qk = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[141])))
	Ql = m.Env.PyDict_SetItem(m, Qj, Qk, dA)
	a = m.M
	if !(v4 <= Ql) {
		n = hS
		o = l
		p = dA
		q = j
		r = c
		s = v4
		goto b
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < v6 {
		goto dU
	}
	v7 = v6 + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = v7
	if v7 != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
dU:
	v8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v8 {
		goto dV
	}
	v9 = v8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v9
	if v9 != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
dV:
	wa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < wa {
		goto dW
	}
	wb = wa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = wb
	if wb != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
dW:
	wc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < wc {
		goto dX
	}
	wd = wc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = wd
	if wd != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
dX:
	Qm = m.G1
	Qn = *(*int32)(unsafe.Add(a, uint32(Qm)+uint32(_consts[141])))
	cZ = Fn1695(m, Qn)
	a = m.M
	if cZ == 0 {
		goto df
	}
	Qo = m.G1
	we = *(*int32)(unsafe.Add(a, uint32(Qo)+uint32(_consts[131])))
	Qp = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	wf = *(*int32)(unsafe.Add(a, uint32(Qp)+72))
	if wf == 0 {
		goto im
	}
	Qq = m.T0[wf].(func(*base.Module, int32, int32) int32)(m, cZ, we)
	a = m.M
	es = Qq
in:
	if es != 0 {
		goto io
	}
	aD = 434
	aE = cZ
	aF = 0
	goto o
im:
	Qr = m.Env.PyObject_GetAttr(m, cZ, we)
	a = m.M
	es = Qr
	goto in
io:
	wg = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < wg {
		goto dY
	}
	wh = wg + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = wh
	if wh != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
dY:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	et = Fn1696(m, es, b+84, -2147483648)
	a = m.M
	wi = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < wi {
		goto dZ
	}
	wj = wi + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = wj
	if wj != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
dZ:
	if et == 0 {
		goto df
	}
	wk = 0
	wl = m.G1
	Qs = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[1])))
	Qt = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[198])))
	Qu = m.Env.PyDict_SetItem(m, Qs, Qt, et)
	a = m.M
	if !(wk <= Qu) {
		gW = 434
		gX = wk
		gY = et
		goto C
	}
	wm = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < wm {
		goto d0
	}
	wn = wm + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = wn
	if wn != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
d0:
	kb = m.G1
	Qv = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[1])))
	Qw = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[199])))
	Qx = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[13])))
	Qy = m.Env.PyDict_SetItem(m, Qv, Qw, Qx)
	a = m.M
	if !(0 <= Qy) {
		g = 1
		h = 435
		goto a
	}
	kc = m.G1
	Qz = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[1])))
	QA = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[200])))
	QB = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[12])))
	QC = m.Env.PyDict_SetItem(m, Qz, QA, QB)
	a = m.M
	if !(0 <= QC) {
		g = 1
		h = 436
		goto a
	}
	wo = m.G42
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = wo
	wp = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = wp
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = wp
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = wo
	wq = m.G1
	QD = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = QD
	QE = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = QE
	eu = m.Env.PyTuple_FromArray(m, b+80, int32(6))
	a = m.M
	if eu == 0 {
		g = 1
		h = 439
		goto a
	}
	wr = 0
	QF = m.G29
	ev = Fn1704(m, QF, eu)
	a = m.M
	if ev == 0 {
		gW = 439
		gX = wr
		gY = eu
		goto C
	}
	ws = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < ws {
		goto d1
	}
	wt = ws + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = wt
	if wt != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ev
	R = m.Env.PyTuple_FromArray(m, b+80, int32(1))
	a = m.M
	if R == 0 {
		iB = 439
		iC = ev
		goto fy
	}
	wu = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < wu {
		goto d2
	}
	wv = wu + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = wv
	if wv != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
d2:
	ww = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ww {
		goto ip
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ww + 1
ip:
	F = Fn1699(m, R)
	a = m.M
	if F == 0 {
		wx = 0
		dY = 439
		dZ = wr
		d0 = R
		d1 = wx
		d2 = wx
		d3 = R
		goto B
	}
	wy = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < wy {
		goto d3
	}
	wz = wy + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = wz
	if wz != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
d3:
	wA = 0
	G = Fn1700(m, F)
	a = m.M
	if G == 0 {
		am = 439
		an = F
		ao = 0
		ap = R
		aq = wA
		goto g
	}
	kd = m.G1
	wB = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[68])))
	QG = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[55])))
	QH = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[201])))
	k = Fn1701(m, G, F, wB, wB, QG, QH)
	a = m.M
	if k == 0 {
		am = 439
		an = F
		ao = G
		ap = R
		aq = wA
		goto g
	}
	if F == R {
		goto iq
	}
	wC = 0
	QI = m.G1
	QJ = m.Env.PyDict_SetItemString(m, k, QI+95045, R)
	a = m.M
	if !(wC <= QJ) {
		n = 439
		o = F
		p = G
		q = R
		r = k
		s = wC
		goto b
	}
iq:
	wD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < wD {
		goto d4
	}
	wE = wD + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = wE
	if wE != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
d4:
	ba = 453
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		aT = ba
		goto m
	}
	wF = 0
	wG = m.G1
	QK = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[202])))
	QL = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[160])))
	QM = m.Env.PyDict_SetItem(m, J, QK, QL)
	a = m.M
	if QM < wF {
		K = ba
		L = J
		N = wF
		goto d
	}
	wH = 0
	wI = m.G1
	QN = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[203])))
	QO = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[160])))
	QP = m.Env.PyDict_SetItem(m, J, QN, QO)
	a = m.M
	if QP < wH {
		K = ba
		L = J
		N = wH
		goto d
	}
	wJ = 0
	wK = m.G1
	QQ = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[204])))
	QR = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[53])))
	QS = m.Env.PyDict_SetItem(m, J, QQ, QR)
	a = m.M
	if QS < wJ {
		K = ba
		L = J
		N = wJ
		goto d
	}
	wL = 0
	wM = m.G1
	QT = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[205])))
	QU = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[206])))
	QV = m.Env.PyDict_SetItem(m, J, QT, QU)
	a = m.M
	if QV < wL {
		K = ba
		L = J
		N = wL
		goto d
	}
	wN = 0
	wO = m.G1
	QW = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[207])))
	QX = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[208])))
	QY = m.Env.PyDict_SetItem(m, J, QW, QX)
	a = m.M
	if QY < wN {
		K = ba
		L = J
		N = wN
		goto d
	}
	ke = 0
	wP = m.G1
	QZ = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[52])))
	Q0 = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[68])))
	Q1 = m.Env.PyDict_SetItem(m, J, QZ, Q0)
	a = m.M
	if Q1 < ke {
		eI = ba
		eJ = J
		eK = ke
		goto s
	}
	fX = m.G1
	Q2 = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[209])))
	Q3 = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[55])))
	Q4 = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[1])))
	Q5 = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[210])))
	af = Fn1698(m, fX+755144, 1, Q2, Q3, Q4, Q5)
	a = m.M
	if af == 0 {
		eI = ba
		eJ = J
		eK = ke
		goto s
	}
	Q6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	hU = 0
	Q7 = m.G1
	Q8 = *(*int32)(unsafe.Add(a, uint32(Q7)+uint32(_consts[211])))
	wQ = m.Env.PyObject_CallObject(m, Q8, hU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+56)) = wQ
	if wQ == 0 {
		Y = ba
		Z = F
		aa = G
		ab = J
		ac = k
		ad = af
		ae = hU
		goto f
	}
	Q9 = m.G1
	Ra = *(*int32)(unsafe.Add(a, uint32(Q9)+uint32(_consts[139])))
	wR = Fn1695(m, Ra)
	a = m.M
	if wR == 0 {
		Y = 458
		Z = F
		aa = G
		ab = J
		ac = k
		ad = af
		ae = hU
		goto f
	}
	Rb = *(*int32)(unsafe.Add(a, uint32(af)+56))
	*(*int32)(unsafe.Add(a, uint32(Rb)+8)) = wR
	Rc = m.G1
	Rd = *(*int32)(unsafe.Add(a, uint32(Rc)+uint32(_consts[198])))
	wS = Fn1695(m, Rd)
	a = m.M
	if wS == 0 {
		Y = 459
		Z = F
		aa = G
		ab = J
		ac = k
		ad = af
		ae = hU
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = J
	Re = *(*int32)(unsafe.Add(a, uint32(af)+56))
	*(*int32)(unsafe.Add(a, uint32(Re)+12)) = wS
	Rf = m.G2
	*(*int32)(unsafe.Add(a, uint32(af)+72)) = Rf + 825
	fY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fY {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = fY + 1
	if fY == 1073741823 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = fY
	if fY != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aP:
	wT = 0
	Rg = m.G1
	Rh = *(*int32)(unsafe.Add(a, uint32(Rg)+uint32(_consts[212])))
	Ri = Fn1706(m, k, Rh, af)
	a = m.M
	if !(wT <= Ri) {
		n = ba
		o = F
		p = G
		q = wT
		r = k
		s = af
		goto b
	}
	wU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < wU {
		goto d5
	}
	wV = wU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = wV
	if wV != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
d5:
	hV = 475
	bS = m.Env.PyDict_New(m)
	a = m.M
	if bS == 0 {
		aT = hV
		goto m
	}
	wW = 0
	wX = m.G1
	Rj = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[52])))
	Rk = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[213])))
	Rl = m.Env.PyDict_SetItem(m, bS, Rj, Rk)
	a = m.M
	if Rl < wW {
		K = hV
		L = wW
		N = bS
		goto d
	}
	kf = 0
	fZ = m.G1
	Rm = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[214])))
	Rn = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[55])))
	Ro = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[1])))
	Rp = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[215])))
	bT = Fn1698(m, fZ+755160, kf, Rm, Rn, Ro, Rp)
	a = m.M
	if bT == kf {
		K = hV
		L = kf
		N = bS
		goto d
	}
	Rq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+76)) = bS
	f0 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < f0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = f0 + 1
	if f0 == 1073741823 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = f0
	if f0 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
aQ:
	Rr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Rs = m.G9
	Rt = m.G1
	wY = *(*int32)(unsafe.Add(a, uint32(Rt)+uint32(_consts[216])))
	if Rr != Rs {
		goto ir
	}
	Ru = m.Env.PyDict_SetItem(m, k, wY, bT)
	a = m.M
	wZ = Ru
is:
	w0 = 0
	if w0 <= wZ {
		goto it
	}
	kg = 0
	u = hV
	t = F
	v = kg
	w = G
	x = bT
	y = kg
	z = k
	A = w0
	B = kg
	goto c
ir:
	Rv = m.Env.PyObject_SetItem(m, k, wY, bT)
	a = m.M
	wZ = Rv
	goto is
it:
	w1 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < w1 {
		goto d6
	}
	w2 = w1 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = w2
	if w2 != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
d6:
	hW = 486
	c0 = m.Env.PyDict_New(m)
	a = m.M
	if c0 == 0 {
		aT = hW
		goto m
	}
	w3 = 0
	w4 = m.G1
	Rw = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[52])))
	Rx = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[160])))
	Ry = m.Env.PyDict_SetItem(m, c0, Rw, Rx)
	a = m.M
	if Ry < w3 {
		BH = w3
		goto dh
	}
	kh = 0
	f1 = m.G1
	Rz = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[217])))
	RA = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[55])))
	RB = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[1])))
	RC = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[218])))
	dB = Fn1698(m, f1+755176, kh, Rz, RA, RB, RC)
	a = m.M
	if dB == kh {
		BH = kh
		goto dh
	}
	RD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+76)) = c0
	f2 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < f2 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = f2 + 1
	if f2 == 1073741823 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = f2
	if f2 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
aR:
	w5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w5
	RE = m.G1
	RF = *(*int32)(unsafe.Add(a, uint32(RE)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dB
	dC = Fn1696(m, RF, b+84, -2147483647)
	a = m.M
	w6 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < w6 {
		goto d7
	}
	w7 = w6 + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = w7
	if w7 != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
d7:
	if dC == 0 {
		eG = hW
		eH = w5
		goto t
	}
	RG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	RH = m.G9
	RI = m.G1
	w8 = *(*int32)(unsafe.Add(a, uint32(RI)+uint32(_consts[202])))
	if RG != RH {
		goto iu
	}
	RJ = m.Env.PyDict_SetItem(m, k, w8, dC)
	a = m.M
	w9 = RJ
iv:
	xa = 0
	if xa <= w9 {
		goto iw
	}
	ki = 0
	u = hW
	t = F
	v = ki
	w = G
	x = dC
	y = ki
	z = k
	A = xa
	B = ki
	goto c
iu:
	RK = m.Env.PyObject_SetItem(m, k, w8, dC)
	a = m.M
	w9 = RK
	goto iv
iw:
	xb = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < xb {
		goto d8
	}
	xc = xb + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = xc
	if xc != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
d8:
	f3 = 490
	bU = m.Env.PyDict_New(m)
	a = m.M
	if bU == 0 {
		aT = f3
		goto m
	}
	xd = 0
	xe = m.G1
	RL = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[52])))
	RM = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[160])))
	RN = m.Env.PyDict_SetItem(m, bU, RL, RM)
	a = m.M
	if RN < xd {
		K = f3
		L = xd
		N = bU
		goto d
	}
	kj = 0
	f4 = m.G1
	RO = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[219])))
	RP = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[55])))
	RQ = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[1])))
	RR = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[220])))
	dD = Fn1698(m, f4+755192, kj, RO, RP, RQ, RR)
	a = m.M
	if dD == kj {
		K = f3
		L = kj
		N = bU
		goto d
	}
	RS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dD)+76)) = bU
	f5 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < f5 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = f5 + 1
	if f5 == 1073741823 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = f5
	if f5 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aS:
	xf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = xf
	RT = m.G1
	RU = *(*int32)(unsafe.Add(a, uint32(RT)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dD
	dE = Fn1696(m, RU, b+84, -2147483647)
	a = m.M
	xg = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < xg {
		goto d9
	}
	xh = xg + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = xh
	if xh != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
d9:
	if dE == 0 {
		eG = f3
		eH = xf
		goto t
	}
	RV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	RW = m.G9
	RX = m.G1
	xi = *(*int32)(unsafe.Add(a, uint32(RX)+uint32(_consts[203])))
	if RV != RW {
		goto ix
	}
	RY = m.Env.PyDict_SetItem(m, k, xi, dE)
	a = m.M
	xj = RY
iy:
	xk = 0
	if xk <= xj {
		goto iz
	}
	kk = 0
	u = f3
	t = F
	v = kk
	w = G
	x = dE
	y = kk
	z = k
	A = xk
	B = kk
	goto c
ix:
	RZ = m.Env.PyObject_SetItem(m, k, xi, dE)
	a = m.M
	xj = RZ
	goto iy
iz:
	xl = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < xl {
		goto ea
	}
	xm = xl + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = xm
	if xm != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
ea:
	f6 = 494
	bV = m.Env.PyDict_New(m)
	a = m.M
	if bV == 0 {
		aT = f6
		goto m
	}
	xn = 0
	xo = m.G1
	R0 = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[52])))
	R1 = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[53])))
	R2 = m.Env.PyDict_SetItem(m, bV, R0, R1)
	a = m.M
	if R2 < xn {
		eI = f6
		eJ = xn
		eK = bV
		goto s
	}
	kl = 0
	f7 = m.G1
	R3 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[221])))
	R4 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[55])))
	R5 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[1])))
	R6 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[222])))
	dF = Fn1698(m, f7+755208, kl, R3, R4, R5, R6)
	a = m.M
	if dF == kl {
		eI = f6
		eJ = kl
		eK = bV
		goto s
	}
	R7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dF)+76)) = bV
	f8 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < f8 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = f8 + 1
	if f8 == 1073741823 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = f8
	if f8 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aT:
	xp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = xp
	R8 = m.G1
	R9 = *(*int32)(unsafe.Add(a, uint32(R8)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dF
	dG = Fn1696(m, R9, b+84, -2147483647)
	a = m.M
	xq = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < xq {
		goto eb
	}
	xr = xq + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = xr
	if xr != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
eb:
	if dG == 0 {
		eG = f6
		eH = xp
		goto t
	}
	Sa = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Sb = m.G9
	Sc = m.G1
	xs = *(*int32)(unsafe.Add(a, uint32(Sc)+uint32(_consts[204])))
	if Sa != Sb {
		goto iA
	}
	Sd = m.Env.PyDict_SetItem(m, k, xs, dG)
	a = m.M
	xt = Sd
iB:
	xu = 0
	if xu <= xt {
		goto iC
	}
	km = 0
	u = f6
	t = F
	v = km
	w = G
	x = dG
	y = km
	z = k
	A = xu
	B = km
	goto c
iA:
	Se = m.Env.PyObject_SetItem(m, k, xs, dG)
	a = m.M
	xt = Se
	goto iB
iC:
	xv = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < xv {
		goto ec
	}
	xw = xv + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = xw
	if xw != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
ec:
	hX = 498
	c1 = m.Env.PyDict_New(m)
	a = m.M
	if c1 == 0 {
		aT = hX
		goto m
	}
	xx = 0
	xy = m.G1
	Sf = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[52])))
	Sg = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[124])))
	Sh = m.Env.PyDict_SetItem(m, c1, Sf, Sg)
	a = m.M
	if Sh < xx {
		BG = xx
		goto di
	}
	kn = 0
	f9 = m.G1
	Si = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[223])))
	Sj = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[55])))
	Sk = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[1])))
	Sl = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[224])))
	dH = Fn1698(m, f9+755224, kn, Si, Sj, Sk, Sl)
	a = m.M
	if dH == kn {
		BG = kn
		goto di
	}
	Sm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dH)+76)) = c1
	ga = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < ga {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = ga + 1
	if ga == 1073741823 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = ga
	if ga != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
aU:
	xz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = xz
	Sn = m.G1
	So = *(*int32)(unsafe.Add(a, uint32(Sn)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dH
	dI = Fn1696(m, So, b+84, -2147483647)
	a = m.M
	xA = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < xA {
		goto ed
	}
	xB = xA + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = xB
	if xB != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
ed:
	if dI == 0 {
		eG = hX
		eH = xz
		goto t
	}
	Sp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Sq = m.G9
	Sr = m.G1
	xC = *(*int32)(unsafe.Add(a, uint32(Sr)+uint32(_consts[205])))
	if Sp != Sq {
		goto iD
	}
	Ss = m.Env.PyDict_SetItem(m, k, xC, dI)
	a = m.M
	xD = Ss
iE:
	xE = 0
	if xE <= xD {
		goto iF
	}
	ko = 0
	u = hX
	t = F
	v = ko
	w = G
	x = dI
	y = ko
	z = k
	A = xE
	B = ko
	goto c
iD:
	St = m.Env.PyObject_SetItem(m, k, xC, dI)
	a = m.M
	xD = St
	goto iE
iF:
	xF = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < xF {
		goto ee
	}
	xG = xF + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = xG
	if xG != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
ee:
	gb = 502
	bW = m.Env.PyDict_New(m)
	a = m.M
	if bW == 0 {
		aT = gb
		goto m
	}
	xH = 0
	xI = m.G1
	Su = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[52])))
	Sv = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[141])))
	Sw = m.Env.PyDict_SetItem(m, bW, Su, Sv)
	a = m.M
	if Sw < xH {
		K = gb
		L = xH
		N = bW
		goto d
	}
	kp = 0
	gc = m.G1
	Sx = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[225])))
	Sy = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[55])))
	Sz = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[1])))
	SA = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[226])))
	dJ = Fn1698(m, gc+755240, kp, Sx, Sy, Sz, SA)
	a = m.M
	if dJ == kp {
		K = gb
		L = kp
		N = bW
		goto d
	}
	SB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dJ)+76)) = bW
	gd = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gd {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = gd + 1
	if gd == 1073741823 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = gd
	if gd != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aV:
	xJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = xJ
	SC = m.G1
	SD = *(*int32)(unsafe.Add(a, uint32(SC)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dJ
	dK = Fn1696(m, SD, b+84, -2147483647)
	a = m.M
	xK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < xK {
		goto ef
	}
	xL = xK + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = xL
	if xL != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
ef:
	if dK == 0 {
		eG = gb
		eH = xJ
		goto t
	}
	SE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	SF = m.G9
	SG = m.G1
	xM = *(*int32)(unsafe.Add(a, uint32(SG)+uint32(_consts[207])))
	if SE != SF {
		goto iG
	}
	SH = m.Env.PyDict_SetItem(m, k, xM, dK)
	a = m.M
	xN = SH
iH:
	xO = 0
	if xO <= xN {
		goto iI
	}
	kq = 0
	u = gb
	t = F
	v = kq
	w = G
	x = dK
	y = kq
	z = k
	A = xO
	B = kq
	goto c
iG:
	SI = m.Env.PyObject_SetItem(m, k, xM, dK)
	a = m.M
	xN = SI
	goto iH
iI:
	xP = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < xP {
		goto eg
	}
	xQ = xP + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = xQ
	if xQ != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
eg:
	ge = 506
	bX = m.Env.PyDict_New(m)
	a = m.M
	if bX == 0 {
		aT = ge
		goto m
	}
	xR = 0
	xS = m.G1
	SJ = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[52])))
	SK = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[53])))
	SL = m.Env.PyDict_SetItem(m, bX, SJ, SK)
	a = m.M
	if SL < xR {
		eI = ge
		eJ = xR
		eK = bX
		goto s
	}
	kr = 0
	gf = m.G1
	SM = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[227])))
	SN = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[55])))
	SO = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[1])))
	SP = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[228])))
	dL = Fn1698(m, gf+755256, kr, SM, SN, SO, SP)
	a = m.M
	if dL == kr {
		eI = ge
		eJ = kr
		eK = bX
		goto s
	}
	SQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dL)+76)) = bX
	gg = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gg {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = gg + 1
	if gg == 1073741823 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = gg
	if gg != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aW:
	xT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = xT
	SR = m.G1
	SS = *(*int32)(unsafe.Add(a, uint32(SR)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dL
	dM = Fn1696(m, SS, b+84, -2147483647)
	a = m.M
	xU = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < xU {
		goto eh
	}
	xV = xU + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = xV
	if xV != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
eh:
	if dM == 0 {
		eG = ge
		eH = xT
		goto t
	}
	ST = *(*int32)(unsafe.Add(a, uint32(k)+4))
	SU = m.G9
	SV = m.G1
	xW = *(*int32)(unsafe.Add(a, uint32(SV)+uint32(_consts[229])))
	if ST != SU {
		goto iJ
	}
	SW = m.Env.PyDict_SetItem(m, k, xW, dM)
	a = m.M
	xX = SW
iK:
	xY = 0
	if xY <= xX {
		goto iL
	}
	ks = 0
	u = ge
	t = F
	v = ks
	w = G
	x = dM
	y = ks
	z = k
	A = xY
	B = ks
	goto c
iJ:
	SX = m.Env.PyObject_SetItem(m, k, xW, dM)
	a = m.M
	xX = SX
	goto iK
iL:
	xZ = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < xZ {
		goto ei
	}
	x0 = xZ + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = x0
	if x0 != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
ei:
	gh = 510
	aN = m.Env.PyDict_New(m)
	a = m.M
	if aN == 0 {
		aT = gh
		goto m
	}
	x1 = 0
	x2 = m.G1
	SY = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[230])))
	SZ = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[50])))
	S0 = m.Env.PyDict_SetItem(m, aN, SY, SZ)
	a = m.M
	if S0 < x1 {
		K = gh
		L = aN
		N = x1
		goto d
	}
	x3 = 0
	x4 = m.G1
	S1 = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[52])))
	S2 = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[63])))
	S3 = m.Env.PyDict_SetItem(m, aN, S1, S2)
	a = m.M
	if S3 < x3 {
		K = gh
		L = aN
		N = x3
		goto d
	}
	kt = 0
	gi = m.G1
	S4 = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[231])))
	S5 = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[55])))
	S6 = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[1])))
	S7 = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[232])))
	bY = Fn1698(m, gi+755272, kt, S4, S5, S6, S7)
	a = m.M
	if bY == kt {
		K = gh
		L = aN
		N = kt
		goto d
	}
	S8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bY)+76)) = aN
	gj = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gj {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = gj + 1
	if gj == 1073741823 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = gj
	if gj != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aX:
	S9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Ta = m.G9
	Tb = m.G1
	x5 = *(*int32)(unsafe.Add(a, uint32(Tb)+uint32(_consts[233])))
	if S9 != Ta {
		goto iM
	}
	Tc = m.Env.PyDict_SetItem(m, k, x5, bY)
	a = m.M
	x6 = Tc
iN:
	x7 = 0
	if x7 <= x6 {
		goto iO
	}
	ku = 0
	u = gh
	t = F
	v = ku
	w = G
	x = x7
	y = ku
	z = k
	A = bY
	B = ku
	goto c
iM:
	Td = m.Env.PyObject_SetItem(m, k, x5, bY)
	a = m.M
	x6 = Td
	goto iN
iO:
	x8 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < x8 {
		goto ej
	}
	x9 = x8 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = x9
	if x9 != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
ej:
	gk = 513
	aO = m.Env.PyDict_New(m)
	a = m.M
	if aO == 0 {
		aT = gk
		goto m
	}
	ya = 0
	yb = m.G1
	Te = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[230])))
	Tf = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[50])))
	Tg = m.Env.PyDict_SetItem(m, aO, Te, Tf)
	a = m.M
	if Tg < ya {
		K = gk
		L = ya
		N = aO
		goto d
	}
	yc = 0
	yd = m.G1
	Th = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[52])))
	Ti = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[63])))
	Tj = m.Env.PyDict_SetItem(m, aO, Th, Ti)
	a = m.M
	if Tj < yc {
		K = gk
		L = yc
		N = aO
		goto d
	}
	kv = 0
	gl = m.G1
	Tk = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[234])))
	Tl = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[55])))
	Tm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[1])))
	Tn = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[235])))
	bZ = Fn1698(m, gl+755288, kv, Tk, Tl, Tm, Tn)
	a = m.M
	if bZ == kv {
		K = gk
		L = kv
		N = aO
		goto d
	}
	To = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+76)) = aO
	gm = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gm {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = gm + 1
	if gm == 1073741823 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = gm
	if gm != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aY:
	Tp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Tq = m.G9
	Tr = m.G1
	ye = *(*int32)(unsafe.Add(a, uint32(Tr)+uint32(_consts[236])))
	if Tp != Tq {
		goto iP
	}
	Ts = m.Env.PyDict_SetItem(m, k, ye, bZ)
	a = m.M
	yf = Ts
iQ:
	yg = 0
	if yg <= yf {
		goto iR
	}
	kw = 0
	u = gk
	t = F
	v = kw
	w = G
	x = bZ
	y = kw
	z = k
	A = yg
	B = kw
	goto c
iP:
	Tt = m.Env.PyObject_SetItem(m, k, ye, bZ)
	a = m.M
	yf = Tt
	goto iQ
iR:
	yh = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < yh {
		goto ek
	}
	yi = yh + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = yi
	if yi != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
ek:
	hY = 519
	b0 = m.Env.PyDict_New(m)
	a = m.M
	if b0 == 0 {
		aT = hY
		goto m
	}
	yj = 0
	yk = m.G1
	Tu = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[52])))
	Tv = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[50])))
	Tw = m.Env.PyDict_SetItem(m, b0, Tu, Tv)
	a = m.M
	if Tw < yj {
		K = hY
		L = b0
		N = yj
		goto d
	}
	kx = 0
	gn = m.G1
	Tx = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[237])))
	Ty = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[55])))
	Tz = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[1])))
	TA = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[238])))
	b1 = Fn1698(m, gn+755304, kx, Tx, Ty, Tz, TA)
	a = m.M
	if b1 == kx {
		K = hY
		L = b0
		N = kx
		goto d
	}
	TB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b1)+76)) = b0
	gp = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gp {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = gp + 1
	if gp == 1073741823 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = gp
	if gp != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
aZ:
	TC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	TD = m.G9
	TE = m.G1
	yl = *(*int32)(unsafe.Add(a, uint32(TE)+uint32(_consts[166])))
	if TC != TD {
		goto iS
	}
	TF = m.Env.PyDict_SetItem(m, k, yl, b1)
	a = m.M
	ym = TF
iT:
	yn = 0
	if yn <= ym {
		goto iU
	}
	ky = 0
	u = hY
	t = F
	v = ky
	w = G
	x = yn
	y = ky
	z = k
	A = b1
	B = ky
	goto c
iS:
	TG = m.Env.PyObject_SetItem(m, k, yl, b1)
	a = m.M
	ym = TG
	goto iT
iU:
	yo = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < yo {
		goto el
	}
	yp = yo + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = yp
	if yp != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
el:
	TH = m.G1
	TI = *(*int32)(unsafe.Add(a, uint32(TH)+uint32(_consts[68])))
	dN = Fn1702(m, G, TI, F, k)
	a = m.M
	if dN == 0 {
		BI = 439
		BJ = 0
		goto dg
	}
	TJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dN)
	a = m.M
	yq = 0
	yr = m.G1
	TK = *(*int32)(unsafe.Add(a, uint32(yr)+uint32(_consts[1])))
	TL = *(*int32)(unsafe.Add(a, uint32(yr)+uint32(_consts[68])))
	TM = m.Env.PyDict_SetItem(m, TK, TL, dN)
	a = m.M
	if !(yq <= TM) {
		n = 439
		o = F
		p = G
		q = yq
		r = k
		s = dN
		goto b
	}
	ys = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < ys {
		goto em
	}
	yt = ys + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = yt
	if yt != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
em:
	yu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < yu {
		goto en
	}
	yv = yu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = yv
	if yv != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
en:
	yw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < yw {
		goto eo
	}
	yx = yw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = yx
	if yx != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
eo:
	yy = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < yy {
		goto ep
	}
	yz = yy + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = yz
	if yz != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ep:
	TN = m.G1
	TO = *(*int32)(unsafe.Add(a, uint32(TN)+uint32(_consts[58])))
	ew = Fn1695(m, TO)
	a = m.M
	if ew == 0 {
		g = 1
		h = 523
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ew
	hZ = 0
	yA = 523
	S = m.Env.PyTuple_FromArray(m, b+80, int32(1))
	a = m.M
	if S == 0 {
		yB = 0
		T = yA
		U = ew
		V = yB
		W = hZ
		X = yB
		goto e
	}
	yC = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < yC {
		goto eq
	}
	yD = yC + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = yD
	if yD != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
eq:
	yE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < yE {
		goto iV
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = yE + 1
iV:
	D = Fn1699(m, S)
	a = m.M
	if D == 0 {
		T = yA
		U = S
		V = S
		W = hZ
		X = 0
		goto e
	}
	yF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < yF {
		goto er
	}
	yG = yF + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = yG
	if yG != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
er:
	E = Fn1700(m, D)
	a = m.M
	if E == 0 {
		aD = 523
		aE = D
		aF = S
		goto o
	}
	kz = m.G1
	yH = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[239])))
	TP = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[55])))
	TQ = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[240])))
	e = Fn1701(m, E, D, yH, yH, TP, TQ)
	a = m.M
	if e == 0 {
		T = 523
		U = E
		V = S
		W = hZ
		X = D
		goto e
	}
	if D == S {
		goto iW
	}
	yI = 0
	TR = m.G1
	TS = m.Env.PyDict_SetItemString(m, e, TR+95045, S)
	a = m.M
	if !(yI <= TS) {
		kA = 0
		u = 523
		t = E
		v = kA
		w = S
		x = kA
		y = yI
		z = D
		A = e
		B = kA
		goto c
	}
iW:
	yJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < yJ {
		goto es
	}
	yK = yJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = yK
	if yK != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
es:
	kB = 529
	b2 = m.Env.PyDict_New(m)
	a = m.M
	if b2 == 0 {
		aB = kB
		aC = hZ
		goto i
	}
	yL = 0
	yM = m.G1
	TT = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[88])))
	TU = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[68])))
	TV = m.Env.PyDict_SetItem(m, b2, TT, TU)
	a = m.M
	if TV < yL {
		la = yL
		goto aw
	}
	yN = 0
	yO = m.G1
	TW = *(*int32)(unsafe.Add(a, uint32(yO)+uint32(_consts[52])))
	TX = *(*int32)(unsafe.Add(a, uint32(yO)+uint32(_consts[63])))
	TY = m.Env.PyDict_SetItem(m, b2, TW, TX)
	a = m.M
	if TY < yN {
		la = yN
		goto aw
	}
	kC = 0
	gq = m.G1
	TZ = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[241])))
	T1 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[55])))
	T2 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[1])))
	T3 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[242])))
	b3 = Fn1698(m, gq+755320, kC, TZ, T1, T2, T3)
	a = m.M
	if b3 == kC {
		la = kC
		goto aw
	}
	T4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3)+76)) = b2
	gr = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gr {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = gr + 1
	if gr == 1073741823 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = gr
	if gr != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
a0:
	T5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T6 = m.G9
	T7 = m.G1
	yP = *(*int32)(unsafe.Add(a, uint32(T7)+uint32(_consts[147])))
	if T5 != T6 {
		goto iX
	}
	T8 = m.Env.PyDict_SetItem(m, e, yP, b3)
	a = m.M
	yQ = T8
iY:
	if 0 <= yQ {
		goto iZ
	}
	h0 = 0
	u = kB
	t = E
	v = h0
	w = h0
	x = b3
	y = h0
	z = D
	A = e
	B = h0
	goto c
iX:
	T9 = m.Env.PyObject_SetItem(m, e, yP, b3)
	a = m.M
	yQ = T9
	goto iY
iZ:
	yR = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < yR {
		goto et
	}
	yS = yR + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = yS
	if yS != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
et:
	h1 = 532
	b4 = m.Env.PyDict_New(m)
	a = m.M
	if b4 == 0 {
		aS = h1
		goto n
	}
	yT = 0
	yU = m.G1
	Ua = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[52])))
	Ub = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[68])))
	Uc = m.Env.PyDict_SetItem(m, b4, Ua, Ub)
	a = m.M
	if Uc < yT {
		aU = h1
		aV = E
		aW = b4
		aX = yT
		aY = D
		aZ = e
		goto l
	}
	kD = 0
	gs = m.G1
	Ud = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[243])))
	Ue = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[55])))
	Uf = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[1])))
	Ug = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[244])))
	b5 = Fn1698(m, gs+755336, kD, Ud, Ue, Uf, Ug)
	a = m.M
	if b5 == kD {
		aU = h1
		aV = E
		aW = b4
		aX = kD
		aY = D
		aZ = e
		goto l
	}
	Uh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5)+76)) = b4
	gt = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < gt {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = gt + 1
	if gt == 1073741823 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = gt
	if gt != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
a1:
	Ui = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Uj = m.G9
	Uk = m.G1
	yV = *(*int32)(unsafe.Add(a, uint32(Uk)+uint32(_consts[71])))
	if Ui != Uj {
		goto i0
	}
	Ul = m.Env.PyDict_SetItem(m, e, yV, b5)
	a = m.M
	yW = Ul
i1:
	yX = 0
	if yX <= yW {
		goto i2
	}
	n = h1
	o = E
	p = b5
	q = yX
	r = D
	s = e
	goto b
eu:
	k3 = BE
	k4 = E
	k5 = 0
	k6 = D
	k7 = e
	k8 = BF
	goto c5
n:
	BE = aS
	BF = 0
	goto eu
i0:
	Um = m.Env.PyObject_SetItem(m, e, yV, b5)
	a = m.M
	yW = Um
	goto i1
i2:
	yY = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < yY {
		goto ev
	}
	yZ = yY + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = yZ
	if yZ != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
ev:
	kE = 535
	c2 = m.Env.PyDict_New(m)
	a = m.M
	if c2 == 0 {
		aS = kE
		goto n
	}
	y0 = 0
	y1 = m.G1
	Un = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[52])))
	Uo = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[53])))
	Up = m.Env.PyDict_SetItem(m, c2, Un, Uo)
	a = m.M
	if Up < y0 {
		BD = y0
		goto ew
	}
	kF = 0
	gu = m.G1
	Uq = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[245])))
	Ur = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[55])))
	Us = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[1])))
	Ut = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[246])))
	b6 = Fn1698(m, gu+755352, kF, Uq, Ur, Us, Ut)
	a = m.M
	if b6 == kF {
		BD = kF
		goto ew
	}
	Uu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b6)+76)) = c2
	gv = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < gv {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = gv + 1
	if gv == 1073741823 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = gv
	if gv != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
a2:
	Uv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Uw = m.G9
	Ux = m.G1
	y2 = *(*int32)(unsafe.Add(a, uint32(Ux)+uint32(_consts[97])))
	if Uv != Uw {
		goto i3
	}
	Uy = m.Env.PyDict_SetItem(m, e, y2, b6)
	a = m.M
	y3 = Uy
i4:
	if 0 <= y3 {
		goto i5
	}
	h2 = 0
	u = kE
	t = E
	v = h2
	w = h2
	x = b6
	y = h2
	z = D
	A = e
	B = h2
	goto c
ew:
	n = kE
	o = E
	p = c2
	q = BD
	r = D
	s = e
	goto b
i3:
	Uz = m.Env.PyObject_SetItem(m, e, y2, b6)
	a = m.M
	y3 = Uz
	goto i4
i5:
	y4 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < y4 {
		goto ex
	}
	y5 = y4 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = y5
	if y5 != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
ex:
	gw = 538
	aP = m.Env.PyDict_New(m)
	a = m.M
	if aP == 0 {
		aS = gw
		goto n
	}
	y6 = 0
	y7 = m.G1
	UA = *(*int32)(unsafe.Add(a, uint32(y7)+uint32(_consts[61])))
	UB = *(*int32)(unsafe.Add(a, uint32(y7)+uint32(_consts[62])))
	UC = m.Env.PyDict_SetItem(m, aP, UA, UB)
	a = m.M
	if UC < y6 {
		aU = gw
		aV = E
		aW = aP
		aX = y6
		aY = D
		aZ = e
		goto l
	}
	y8 = 0
	y9 = m.G1
	UD = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[52])))
	UE = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[63])))
	UF = m.Env.PyDict_SetItem(m, aP, UD, UE)
	a = m.M
	if UF < y8 {
		aU = gw
		aV = E
		aW = aP
		aX = y8
		aY = D
		aZ = e
		goto l
	}
	kG = 0
	gx = m.G1
	UG = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[247])))
	UH = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[55])))
	UI = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[1])))
	UJ = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[248])))
	bb = Fn1698(m, gx+755368, kG, UG, UH, UI, UJ)
	a = m.M
	if bb == kG {
		aU = gw
		aV = E
		aW = aP
		aX = kG
		aY = D
		aZ = e
		goto l
	}
	UK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	UL = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(UL)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(bb)+64)) = kH
	za = *(*int32)(unsafe.Add(a, uint32(kH)))
	if 1073741823 < za {
		goto i6
	}
	*(*int32)(unsafe.Add(a, uint32(kH))) = za + 1
i6:
	*(*int32)(unsafe.Add(a, uint32(bb)+76)) = aP
	gy = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gy {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = gy + 1
	if gy == 1073741823 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = gy
	if gy != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
a3:
	UM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	UN = m.G9
	UO = m.G1
	zb = *(*int32)(unsafe.Add(a, uint32(UO)+uint32(_consts[67])))
	if UM != UN {
		goto i7
	}
	UP = m.Env.PyDict_SetItem(m, e, zb, bb)
	a = m.M
	zc = UP
i8:
	zd = 0
	if zd <= zc {
		goto i9
	}
	n = gw
	o = E
	p = bb
	q = zd
	r = D
	s = e
	goto b
i7:
	UQ = m.Env.PyObject_SetItem(m, e, zb, bb)
	a = m.M
	zc = UQ
	goto i8
i9:
	ze = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ze {
		goto ey
	}
	zf = ze + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = zf
	if zf != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ey:
	kI = 541
	b7 = m.Env.PyDict_New(m)
	a = m.M
	if b7 == 0 {
		aS = kI
		goto n
	}
	zg = 0
	zh = m.G1
	UR = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[72])))
	US = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[73])))
	UT = m.Env.PyDict_SetItem(m, b7, UR, US)
	a = m.M
	if UT < zg {
		k2 = zg
		goto a4
	}
	zi = 0
	zj = m.G1
	UU = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[52])))
	UV = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[63])))
	UW = m.Env.PyDict_SetItem(m, b7, UU, UV)
	a = m.M
	if UW < zi {
		k2 = zi
		goto a4
	}
	kJ = 0
	gz = m.G1
	UX = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[249])))
	UY = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[55])))
	UZ = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[1])))
	U0 = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[250])))
	b8 = Fn1698(m, gz+755384, kJ, UX, UY, UZ, U0)
	a = m.M
	if b8 == kJ {
		k2 = kJ
		goto a4
	}
	U1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b8)+76)) = b7
	gA = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gA {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = gA + 1
	if gA == 1073741823 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = gA
	if gA != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
a5:
	U2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	U3 = m.G9
	U4 = m.G1
	zk = *(*int32)(unsafe.Add(a, uint32(U4)+uint32(_consts[76])))
	if U2 != U3 {
		goto ja
	}
	U5 = m.Env.PyDict_SetItem(m, e, zk, b8)
	a = m.M
	zl = U5
jb:
	if 0 <= zl {
		goto jc
	}
	h3 = 0
	u = kI
	t = E
	v = h3
	w = h3
	x = b8
	y = h3
	z = D
	A = e
	B = h3
	goto c
a4:
	n = kI
	o = E
	p = b7
	q = k2
	r = D
	s = e
	goto b
ja:
	U6 = m.Env.PyObject_SetItem(m, e, zk, b8)
	a = m.M
	zl = U6
	goto jb
jc:
	zm = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < zm {
		goto ez
	}
	zn = zm + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = zn
	if zn != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
ez:
	ex = 544
	ay = m.Env.PyDict_New(m)
	a = m.M
	if ay == 0 {
		aS = ex
		goto n
	}
	zo = 0
	zp = m.G1
	U7 = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[49])))
	U8 = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[50])))
	U9 = m.Env.PyDict_SetItem(m, ay, U7, U8)
	a = m.M
	if U9 < zo {
		aU = ex
		aV = E
		aW = ay
		aX = zo
		aY = D
		aZ = e
		goto l
	}
	zq = 0
	zr = m.G1
	Va = *(*int32)(unsafe.Add(a, uint32(zr)+uint32(_consts[51])))
	Vb = *(*int32)(unsafe.Add(a, uint32(zr)+uint32(_consts[77])))
	Vc = m.Env.PyDict_SetItem(m, ay, Va, Vb)
	a = m.M
	if Vc < zq {
		aU = ex
		aV = E
		aW = ay
		aX = zq
		aY = D
		aZ = e
		goto l
	}
	zs = m.G1
	Vd = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[52])))
	Ve = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[63])))
	Vf = m.Env.PyDict_SetItem(m, ay, Vd, Ve)
	a = m.M
	if Vf < 0 {
		aB = ex
		aC = ay
		goto i
	}
	gB = m.G1
	zt = 0
	Vg = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[251])))
	Vh = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[55])))
	Vi = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[1])))
	Vj = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[252])))
	b9 = Fn1698(m, gB+755400, zt, Vg, Vh, Vi, Vj)
	a = m.M
	if b9 == zt {
		aB = ex
		aC = ay
		goto i
	}
	Vk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b9)+76)) = ay
	gC = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gC {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = gC + 1
	if gC == 1073741823 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = gC
	if gC != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a6:
	Vl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Vm = m.G9
	Vn = m.G1
	zu = *(*int32)(unsafe.Add(a, uint32(Vn)+uint32(_consts[80])))
	if Vl != Vm {
		goto jd
	}
	Vo = m.Env.PyDict_SetItem(m, e, zu, b9)
	a = m.M
	zv = Vo
je:
	zw = 0
	if zw <= zv {
		goto jf
	}
	n = ex
	o = E
	p = b9
	q = zw
	r = D
	s = e
	goto b
jd:
	Vp = m.Env.PyObject_SetItem(m, e, zu, b9)
	a = m.M
	zv = Vp
	goto je
jf:
	zx = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < zx {
		goto eA
	}
	zy = zx + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = zy
	if zy != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
eA:
	kK = 547
	aQ = m.Env.PyDict_New(m)
	a = m.M
	if aQ == 0 {
		aS = kK
		goto n
	}
	zz = 0
	zA = m.G1
	Vq = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[81])))
	Vr = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[50])))
	Vs = m.Env.PyDict_SetItem(m, aQ, Vq, Vr)
	a = m.M
	if Vs < zz {
		gV = zz
		goto z
	}
	zB = 0
	zC = m.G1
	Vt = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[72])))
	Vu = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[82])))
	Vv = m.Env.PyDict_SetItem(m, aQ, Vt, Vu)
	a = m.M
	if Vv < zB {
		gV = zB
		goto z
	}
	zD = 0
	zE = m.G1
	Vw = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[83])))
	Vx = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[62])))
	Vy = m.Env.PyDict_SetItem(m, aQ, Vw, Vx)
	a = m.M
	if Vy < zD {
		gV = zD
		goto z
	}
	zF = 0
	zG = m.G1
	Vz = *(*int32)(unsafe.Add(a, uint32(zG)+uint32(_consts[52])))
	VA = *(*int32)(unsafe.Add(a, uint32(zG)+uint32(_consts[63])))
	VB = m.Env.PyDict_SetItem(m, aQ, Vz, VA)
	a = m.M
	if VB < zF {
		gV = zF
		goto z
	}
	kL = 0
	gD = m.G1
	VC = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[253])))
	VD = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[55])))
	VE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[1])))
	VF = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[254])))
	bc = Fn1698(m, gD+755416, kL, VC, VD, VE, VF)
	a = m.M
	if bc == kL {
		gV = kL
		goto z
	}
	VG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bc)
	a = m.M
	VH = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(VH)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(bc)+64)) = kM
	zH = *(*int32)(unsafe.Add(a, uint32(kM)))
	if 1073741823 < zH {
		goto jg
	}
	*(*int32)(unsafe.Add(a, uint32(kM))) = zH + 1
jg:
	*(*int32)(unsafe.Add(a, uint32(bc)+76)) = aQ
	gE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gE {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gE + 1
	if gE == 1073741823 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gE
	if gE != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a7:
	VI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	VJ = m.G9
	VK = m.G1
	zI = *(*int32)(unsafe.Add(a, uint32(VK)+uint32(_consts[87])))
	if VI != VJ {
		goto jh
	}
	VL = m.Env.PyDict_SetItem(m, e, zI, bc)
	a = m.M
	zJ = VL
ji:
	if 0 <= zJ {
		goto jj
	}
	h4 = 0
	u = kK
	t = E
	v = h4
	w = h4
	x = bc
	y = h4
	z = D
	A = e
	B = h4
	goto c
z:
	n = kK
	o = E
	p = aQ
	q = gV
	r = D
	s = e
	goto b
jh:
	VM = m.Env.PyObject_SetItem(m, e, zI, bc)
	a = m.M
	zJ = VM
	goto ji
jj:
	zK = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < zK {
		goto eB
	}
	zL = zK + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = zL
	if zL != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
eB:
	ey = 555
	az = m.Env.PyDict_New(m)
	a = m.M
	if az == 0 {
		aS = ey
		goto n
	}
	zM = m.G1
	VN = *(*int32)(unsafe.Add(a, uint32(zM)+uint32(_consts[88])))
	VO = *(*int32)(unsafe.Add(a, uint32(zM)+uint32(_consts[68])))
	VP = m.Env.PyDict_SetItem(m, az, VN, VO)
	a = m.M
	if VP < 0 {
		aB = ey
		aC = az
		goto i
	}
	zN = m.G1
	VQ = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[72])))
	VR = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[82])))
	VS = m.Env.PyDict_SetItem(m, az, VQ, VR)
	a = m.M
	if VS < 0 {
		aB = ey
		aC = az
		goto i
	}
	zO = m.G1
	VT = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[52])))
	VU = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[63])))
	VV = m.Env.PyDict_SetItem(m, az, VT, VU)
	a = m.M
	if VV < 0 {
		aB = ey
		aC = az
		goto i
	}
	gF = m.G1
	zP = 0
	VW = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[255])))
	VX = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[55])))
	VY = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[1])))
	VZ = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[256])))
	bd = Fn1698(m, gF+755432, zP, VW, VX, VY, VZ)
	a = m.M
	if bd == zP {
		aB = ey
		aC = az
		goto i
	}
	V0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	V1 = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(V1)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(bd)+64)) = kN
	zQ = *(*int32)(unsafe.Add(a, uint32(kN)))
	if 1073741823 < zQ {
		goto jk
	}
	*(*int32)(unsafe.Add(a, uint32(kN))) = zQ + 1
jk:
	*(*int32)(unsafe.Add(a, uint32(bd)+76)) = az
	gG = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gG {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = gG + 1
	if gG == 1073741823 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = gG
	if gG != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a8:
	V2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V3 = m.G9
	V4 = m.G1
	zR = *(*int32)(unsafe.Add(a, uint32(V4)+uint32(_consts[91])))
	if V2 != V3 {
		goto jl
	}
	V5 = m.Env.PyDict_SetItem(m, e, zR, bd)
	a = m.M
	zS = V5
jm:
	zT = 0
	if zT <= zS {
		goto jn
	}
	n = ey
	o = E
	p = bd
	q = zT
	r = D
	s = e
	goto b
jl:
	V6 = m.Env.PyObject_SetItem(m, e, zR, bd)
	a = m.M
	zS = V6
	goto jm
jn:
	zU = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < zU {
		goto eC
	}
	zV = zU + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = zV
	if zV != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
eC:
	kO = 562
	ca = m.Env.PyDict_New(m)
	a = m.M
	if ca == 0 {
		aS = kO
		goto n
	}
	zW = 0
	zX = m.G1
	V7 = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[81])))
	V8 = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[50])))
	V9 = m.Env.PyDict_SetItem(m, ca, V7, V8)
	a = m.M
	if V9 < zW {
		k1 = zW
		goto a9
	}
	zY = 0
	zZ = m.G1
	Wa = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[52])))
	Wb = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[63])))
	Wc = m.Env.PyDict_SetItem(m, ca, Wa, Wb)
	a = m.M
	if Wc < zY {
		k1 = zY
		goto a9
	}
	kP = 0
	gH = m.G1
	Wd = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[257])))
	We = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[55])))
	Wf = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[1])))
	Wg = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[258])))
	cb = Fn1698(m, gH+755448, kP, Wd, We, Wf, Wg)
	a = m.M
	if cb == kP {
		k1 = kP
		goto a9
	}
	Wh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cb)+76)) = ca
	gI = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < gI {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = gI + 1
	if gI == 1073741823 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = gI
	if gI != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
ba:
	Wi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Wj = m.G9
	Wk = m.G1
	z0 = *(*int32)(unsafe.Add(a, uint32(Wk)+uint32(_consts[94])))
	if Wi != Wj {
		goto jo
	}
	Wl = m.Env.PyDict_SetItem(m, e, z0, cb)
	a = m.M
	z1 = Wl
jp:
	if 0 <= z1 {
		goto jq
	}
	h5 = 0
	u = kO
	t = E
	v = h5
	w = h5
	x = cb
	y = h5
	z = D
	A = e
	B = h5
	goto c
a9:
	n = kO
	o = E
	p = ca
	q = k1
	r = D
	s = e
	goto b
jo:
	Wm = m.Env.PyObject_SetItem(m, e, z0, cb)
	a = m.M
	z1 = Wm
	goto jp
jq:
	z2 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < z2 {
		goto eD
	}
	z3 = z2 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = z3
	if z3 != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
eD:
	ez = 565
	aA = m.Env.PyDict_New(m)
	a = m.M
	if aA == 0 {
		aS = ez
		goto n
	}
	z4 = m.G1
	Wn = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[98])))
	Wo = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[99])))
	Wp = m.Env.PyDict_SetItem(m, aA, Wn, Wo)
	a = m.M
	if Wp < 0 {
		aB = ez
		aC = aA
		goto i
	}
	z5 = m.G1
	Wq = *(*int32)(unsafe.Add(a, uint32(z5)+uint32(_consts[100])))
	Wr = *(*int32)(unsafe.Add(a, uint32(z5)+uint32(_consts[101])))
	Ws = m.Env.PyDict_SetItem(m, aA, Wq, Wr)
	a = m.M
	if Ws < 0 {
		aB = ez
		aC = aA
		goto i
	}
	z6 = m.G1
	Wt = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[52])))
	Wu = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[63])))
	Wv = m.Env.PyDict_SetItem(m, aA, Wt, Wu)
	a = m.M
	if Wv < 0 {
		aB = ez
		aC = aA
		goto i
	}
	gJ = m.G1
	z7 = 0
	Ww = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[259])))
	Wx = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[55])))
	Wy = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[1])))
	Wz = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[260])))
	be = Fn1698(m, gJ+755464, z7, Ww, Wx, Wy, Wz)
	a = m.M
	if be == z7 {
		aB = ez
		aC = aA
		goto i
	}
	WA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, be)
	a = m.M
	WB = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(WB)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(be)+64)) = kQ
	z8 = *(*int32)(unsafe.Add(a, uint32(kQ)))
	if 1073741823 < z8 {
		goto jr
	}
	*(*int32)(unsafe.Add(a, uint32(kQ))) = z8 + 1
jr:
	*(*int32)(unsafe.Add(a, uint32(be)+76)) = aA
	gK = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gK {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = gK + 1
	if gK == 1073741823 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = gK
	if gK != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bb:
	WC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	WD = m.G9
	WE = m.G1
	z9 = *(*int32)(unsafe.Add(a, uint32(WE)+uint32(_consts[104])))
	if WC != WD {
		goto js
	}
	WF = m.Env.PyDict_SetItem(m, e, z9, be)
	a = m.M
	Aa = WF
jt:
	Ab = 0
	if Ab <= Aa {
		goto ju
	}
	n = ez
	o = E
	p = be
	q = Ab
	r = D
	s = e
	goto b
js:
	WG = m.Env.PyObject_SetItem(m, e, z9, be)
	a = m.M
	Aa = WG
	goto jt
ju:
	Ac = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < Ac {
		goto eE
	}
	Ad = Ac + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = Ad
	if Ad != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
eE:
	kR = 572
	aH = m.Env.PyDict_New(m)
	a = m.M
	if aH == 0 {
		aS = kR
		goto n
	}
	Ae = 0
	Af = m.G1
	WH = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[105])))
	WI = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[106])))
	WJ = m.Env.PyDict_SetItem(m, aH, WH, WI)
	a = m.M
	if WJ < Ae {
		eF = Ae
		goto u
	}
	Ag = 0
	Ah = m.G1
	WK = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[72])))
	WL = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[82])))
	WM = m.Env.PyDict_SetItem(m, aH, WK, WL)
	a = m.M
	if WM < Ag {
		eF = Ag
		goto u
	}
	Ai = 0
	Aj = m.G1
	WN = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[83])))
	WO = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[62])))
	WP = m.Env.PyDict_SetItem(m, aH, WN, WO)
	a = m.M
	if WP < Ai {
		eF = Ai
		goto u
	}
	Ak = 0
	Al = m.G1
	WQ = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[107])))
	WR = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[53])))
	WS = m.Env.PyDict_SetItem(m, aH, WQ, WR)
	a = m.M
	if WS < Ak {
		eF = Ak
		goto u
	}
	Am = 0
	An = m.G1
	WT = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[52])))
	WU = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[63])))
	WV = m.Env.PyDict_SetItem(m, aH, WT, WU)
	a = m.M
	if WV < Am {
		eF = Am
		goto u
	}
	kS = 0
	gL = m.G1
	WW = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[261])))
	WX = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[55])))
	WY = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[1])))
	WZ = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[262])))
	bf = Fn1698(m, gL+755480, kS, WW, WX, WY, WZ)
	a = m.M
	if bf == kS {
		eF = kS
		goto u
	}
	W0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bf)
	a = m.M
	W1 = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(W1)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(bf)+64)) = kT
	Ao = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < Ao {
		goto jv
	}
	*(*int32)(unsafe.Add(a, uint32(kT))) = Ao + 1
jv:
	*(*int32)(unsafe.Add(a, uint32(bf)+76)) = aH
	gM = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gM {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = gM + 1
	if gM == 1073741823 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = gM
	if gM != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bc:
	W2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W3 = m.G9
	W4 = m.G1
	Ap = *(*int32)(unsafe.Add(a, uint32(W4)+uint32(_consts[111])))
	if W2 != W3 {
		goto jw
	}
	W5 = m.Env.PyDict_SetItem(m, e, Ap, bf)
	a = m.M
	Aq = W5
jx:
	if 0 <= Aq {
		goto jy
	}
	h6 = 0
	u = kR
	t = E
	v = h6
	w = h6
	x = bf
	y = h6
	z = D
	A = e
	B = h6
	goto c
u:
	n = kR
	o = E
	p = aH
	q = eF
	r = D
	s = e
	goto b
jw:
	W6 = m.Env.PyObject_SetItem(m, e, Ap, bf)
	a = m.M
	Aq = W6
	goto jx
jy:
	Ar = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < Ar {
		goto eF
	}
	As = Ar + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = As
	if As != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
eF:
	h7 = 581
	cc = m.Env.PyDict_New(m)
	a = m.M
	if cc == 0 {
		aS = h7
		goto n
	}
	At = m.G1
	W7 = *(*int32)(unsafe.Add(a, uint32(At)+uint32(_consts[52])))
	W8 = *(*int32)(unsafe.Add(a, uint32(At)+uint32(_consts[50])))
	W9 = m.Env.PyDict_SetItem(m, cc, W7, W8)
	a = m.M
	if W9 < 0 {
		aB = h7
		aC = cc
		goto i
	}
	gN = m.G1
	Au = 0
	Xa = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[263])))
	Xb = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[55])))
	Xc = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[1])))
	Xd = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[264])))
	cd = Fn1698(m, gN+755496, Au, Xa, Xb, Xc, Xd)
	a = m.M
	if cd == Au {
		aB = h7
		aC = cc
		goto i
	}
	Xe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd)+76)) = cc
	gO = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < gO {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = gO + 1
	if gO == 1073741823 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = gO
	if gO != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
bd:
	Xf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Xg = m.G9
	Xh = m.G1
	Av = *(*int32)(unsafe.Add(a, uint32(Xh)+uint32(_consts[166])))
	if Xf != Xg {
		goto jz
	}
	Xi = m.Env.PyDict_SetItem(m, e, Av, cd)
	a = m.M
	Aw = Xi
jA:
	Ax = 0
	if Ax <= Aw {
		goto jB
	}
	n = h7
	o = E
	p = cd
	q = Ax
	r = D
	s = e
	goto b
jz:
	Xj = m.Env.PyObject_SetItem(m, e, Av, cd)
	a = m.M
	Aw = Xj
	goto jA
jB:
	Ay = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < Ay {
		goto eG
	}
	Az = Ay + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = Az
	if Az != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
eG:
	Xk = m.G1
	Xl = *(*int32)(unsafe.Add(a, uint32(Xk)+uint32(_consts[239])))
	dO = Fn1702(m, E, Xl, D, e)
	a = m.M
	if dO == 0 {
		BE = 523
		BF = 0
		goto eu
	}
	Xm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dO)
	a = m.M
	AA = 0
	AB = m.G1
	Xn = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[1])))
	Xo = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[239])))
	Xp = m.Env.PyDict_SetItem(m, Xn, Xo, dO)
	a = m.M
	if !(AA <= Xp) {
		n = 523
		o = E
		p = dO
		q = AA
		r = D
		s = e
		goto b
	}
	AC = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < AC {
		goto eH
	}
	AD = AC + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = AD
	if AD != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
eH:
	AE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < AE {
		goto eI
	}
	AF = AE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = AF
	if AF != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
eI:
	AG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < AG {
		goto eJ
	}
	AH = AG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = AH
	if AH != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
eJ:
	AI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < AI {
		goto eK
	}
	AJ = AI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = AJ
	if AJ != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
eK:
	kU = m.G1
	Xq = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[1])))
	Xr = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[265])))
	Xs = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[7])))
	Xt = m.Env.PyDict_SetItem(m, Xq, Xr, Xs)
	a = m.M
	if !(0 <= Xt) {
		g = 1
		h = 585
		goto a
	}
	kV = m.G1
	Xu = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[1])))
	Xv = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[266])))
	Xw = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[7])))
	Xx = m.Env.PyDict_SetItem(m, Xu, Xv, Xw)
	a = m.M
	if !(0 <= Xx) {
		g = 1
		h = 586
		goto a
	}
	Xy = m.G1
	Xz = *(*int32)(unsafe.Add(a, uint32(Xy)+uint32(_consts[68])))
	bg = Fn1695(m, Xz)
	a = m.M
	if bg == 0 {
		g = 1
		h = 587
		goto a
	}
	h8 = 0
	XA = m.G1
	XB = *(*int32)(unsafe.Add(a, uint32(XA)+uint32(_consts[266])))
	ce = Fn1695(m, XB)
	a = m.M
	if ce == 0 {
		lL = 588
		lM = h8
		lN = bg
		lO = 0
		goto bF
	}
	XC = m.G1
	XD = *(*int32)(unsafe.Add(a, uint32(XC)+uint32(_consts[265])))
	c3 = Fn1695(m, XD)
	a = m.M
	if c3 == 0 {
		lL = 589
		lM = h8
		lN = bg
		lO = ce
		goto bF
	}
	XE = m.G1
	XF = *(*int32)(unsafe.Add(a, uint32(XE)+uint32(_consts[139])))
	dP = Fn1695(m, XF)
	a = m.M
	if dP == 0 {
		Cl = 591
		Cm = c3
		Cn = h8
		Co = bg
		Cp = ce
		goto bK
	}
	XG = m.G1
	XH = *(*int32)(unsafe.Add(a, uint32(XG)+uint32(_consts[198])))
	eA = Fn1695(m, XH)
	a = m.M
	if eA == 0 {
		dR = 592
		dS = 0
		dT = c3
		dU = h8
		dV = bg
		dW = dP
		dX = ce
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dP
	XI = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = XI
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ce
	kW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kW
	XJ = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(XJ)+uint32(_consts[267])))
	if dQ == kW {
		AX = c3
		AY = eA
		AZ = bg
		A0 = dP
		A1 = ce
		goto jC
	}
	AK = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < AK {
		goto jD
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = AK + 1
jD:
	eB = m.Env.PyObject_Vectorcall(m, bg, b+80|4, int32(-2147483648), dQ)
	a = m.M
	AL = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < AL {
		goto eL
	}
	AM = AL + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = AM
	if AM != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
eL:
	AN = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < AN {
		goto eM
	}
	AO = AN + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = AO
	if AO != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
eM:
	AP = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < AP {
		goto eN
	}
	AQ = AP + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = AQ
	if AQ != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
eN:
	AR = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < AR {
		goto eO
	}
	AS = AR + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = AS
	if AS != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
eO:
	AT = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < AT {
		goto eP
	}
	AU = AT + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = AU
	if AU != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
eP:
	AV = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < AV {
		goto eQ
	}
	AW = AV + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = AW
	if AW != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
eQ:
	if eB != 0 {
		goto jE
	}
	gP = 0
	AX = gP
	AY = gP
	AZ = gP
	A0 = gP
	A1 = gP
jC:
	lU = 587
	lV = 0
	lW = AX
	lX = AY
	lY = kW
	lZ = AZ
	l1 = A0
	l2 = A1
	goto fw
jE:
	A2 = 0
	A3 = m.G1
	XK = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[1])))
	XL = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[268])))
	XM = m.Env.PyDict_SetItem(m, XK, XL, eB)
	a = m.M
	if !(A2 <= XM) {
		aD = 587
		aE = eB
		aF = A2
		goto o
	}
	A4 = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < A4 {
		goto eR
	}
	A5 = A4 + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = A5
	if A5 != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
eR:
	XN = m.G1
	XO = *(*int32)(unsafe.Add(a, uint32(XN)+uint32(_consts[239])))
	eC = Fn1695(m, XO)
	a = m.M
	if eC == 0 {
		goto eS
	}
	XP = m.G1
	XQ = *(*int32)(unsafe.Add(a, uint32(XP)+uint32(_consts[268])))
	gQ = Fn1695(m, XQ)
	a = m.M
	if gQ != 0 {
		goto jF
	}
	Bk = 594
	Bl = eC
	Bm = 0
jG:
	Bn = 0
	ho = Bk
	hp = Bl
	hq = Bn
	hr = Bn
	hs = Bm
	goto bo
eS:
	g = 1
	h = 594
	goto a
jH:
	Bo = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < Bo {
		goto eT
	}
	Bp = Bo + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = Bp
	if Bp != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
eT:
	cf = m.Env.PyDict_New(m)
	a = m.M
	if cf != 0 {
		goto jI
	}
	g = 1
	h = 608
	goto a
jF:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gQ
	eD = Fn1696(m, eC, b+84, -2147483647)
	a = m.M
	A6 = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < A6 {
		goto eU
	}
	A7 = A6 + -1
	*(*int32)(unsafe.Add(a, uint32(gQ))) = A7
	if A7 != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, gQ)
	a = m.M
eU:
	A8 = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < A8 {
		goto eV
	}
	A9 = A8 + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = A9
	if A9 != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
eV:
	if eD == 0 {
		goto eS
	}
	Ba = 0
	Bb = m.G1
	XR = *(*int32)(unsafe.Add(a, uint32(Bb)+uint32(_consts[1])))
	XS = *(*int32)(unsafe.Add(a, uint32(Bb)+uint32(_consts[269])))
	XT = m.Env.PyDict_SetItem(m, XR, XS, eD)
	a = m.M
	if !(Ba <= XT) {
		aD = 594
		aE = eD
		aF = Ba
		goto o
	}
	Bc = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < Bc {
		goto eW
	}
	Bd = Bc + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = Bd
	if Bd != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
eW:
	aR = m.Env.PyDict_New(m)
	a = m.M
	if aR == 0 {
		g = 1
		h = 597
		goto a
	}
	Be = 0
	kX = 597
	Bf = m.G1
	XU = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[202])))
	XV = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[160])))
	XW = m.Env.PyDict_SetItem(m, aR, XU, XV)
	a = m.M
	if XW < Be {
		aD = kX
		aE = aR
		aF = Be
		goto o
	}
	Bg = 0
	Bh = m.G1
	XX = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[52])))
	XY = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[50])))
	XZ = m.Env.PyDict_SetItem(m, aR, XX, XY)
	a = m.M
	if XZ < Bg {
		aD = kX
		aE = aR
		aF = Bg
		goto o
	}
	kY = 0
	gR = m.G1
	X0 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[270])))
	X1 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[55])))
	X2 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[1])))
	X3 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[271])))
	c4 = Fn1698(m, gR+755512, kY, X0, X1, X2, X3)
	a = m.M
	if c4 == kY {
		aD = kX
		aE = aR
		aF = kY
		goto o
	}
	X4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4)+76)) = aR
	gS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gS {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = gS + 1
	if gS == 1073741823 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = gS
	if gS != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
be:
	Bi = 0
	Bj = m.G1
	X5 = *(*int32)(unsafe.Add(a, uint32(Bj)+uint32(_consts[1])))
	X6 = *(*int32)(unsafe.Add(a, uint32(Bj)+uint32(_consts[270])))
	X7 = m.Env.PyDict_SetItem(m, X5, X6, c4)
	a = m.M
	if Bi <= X7 {
		goto jH
	}
	Bk = 597
	Bl = c4
	Bm = Bi
	goto jG
jI:
	Bq = 0
	Br = m.G1
	X8 = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[203])))
	X9 = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[160])))
	Ya = m.Env.PyDict_SetItem(m, cf, X8, X9)
	a = m.M
	if Ya < Bq {
		k0 = Bq
		goto bf
	}
	Bs = 0
	Bt = m.G1
	Yb = *(*int32)(unsafe.Add(a, uint32(Bt)+uint32(_consts[52])))
	Yc = *(*int32)(unsafe.Add(a, uint32(Bt)+uint32(_consts[50])))
	Yd = m.Env.PyDict_SetItem(m, cf, Yb, Yc)
	a = m.M
	if Yd < Bs {
		k0 = Bs
		goto bf
	}
	kZ = 0
	gT = m.G1
	Ye = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[272])))
	Yf = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[55])))
	Yg = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[1])))
	Yh = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[273])))
	c5 = Fn1698(m, gT+755528, kZ, Ye, Yf, Yg, Yh)
	a = m.M
	if c5 == kZ {
		k0 = kZ
		goto bf
	}
	Yi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c5)+76)) = cf
	gU = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < gU {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = gU + 1
	if gU == 1073741823 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = gU
	if gU != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
bg:
	Bu = 0
	Bv = m.G1
	Yj = *(*int32)(unsafe.Add(a, uint32(Bv)+uint32(_consts[1])))
	Yk = *(*int32)(unsafe.Add(a, uint32(Bv)+uint32(_consts[272])))
	Yl = m.Env.PyDict_SetItem(m, Yj, Yk, c5)
	a = m.M
	if Bu <= Yl {
		goto jJ
	}
	aD = 608
	aE = c5
	aF = Bu
	goto o
bf:
	BC = 0
	ho = 608
	hp = cf
	hq = BC
	hr = BC
	hs = k0
	goto bo
jJ:
	Bw = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < Bw {
		goto eX
	}
	Bx = Bw + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = Bx
	if Bx != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
eX:
	eE = m.Env.PyDict_New(m)
	a = m.M
	if eE == 0 {
		goto j
	}
	By = 0
	Bz = m.G1
	Ym = *(*int32)(unsafe.Add(a, uint32(Bz)+uint32(_consts[1])))
	Yn = *(*int32)(unsafe.Add(a, uint32(Bz)+uint32(_consts[274])))
	Yo = m.Env.PyDict_SetItem(m, Ym, Yn, eE)
	a = m.M
	if !(By <= Yo) {
		aD = 1
		aE = eE
		aF = By
		goto o
	}
	BA = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < BA {
		goto r
	}
	BB = BA + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = BB
	if BB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
	goto r
e2:
	Yw = m.Env.PyErr_Occurred(m)
	a = m.M
	if Yw != 0 {
		goto r
	}
	Yx = m.G1
	Yy = m.G3
	Yz = *(*int32)(unsafe.Add(a, uint32(Yy)))
	m.Env.PyErr_SetString(m, Yz, Yx+49995)
	a = m.M
	goto r
e4:
	CT = 0
	goto e5
}
func Fn4794(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var at, d, b, au, av, aw, ax, ay, i, E, az, aA, aB, F, aC, aD int32
	var G, H, n, aE, I, J, u, aF, aG, v, c, j, g, aH, aI, K int32
	var aJ, w, L, x, N, O, y, z, P, Q, aK, aL, aM, R, S, T int32
	var U, V, A, W, o, X, Y, aN, e, Z, aO, aP, aQ, aa, aR, aS int32
	var aT, ab, aU, aV, ac, f, ad, ae, af, ag, p, ah, ai, aj, ak, aW int32
	var B, aX, aY, aZ, a0, al, q, am, an, k, l, r, s, ao, ap, h int32
	var aq, ar, C, a1, as, t, D int32
	_, _ = aB, aQ
	at = m.G0
	d = at - 32
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch au {
	case 0:
		goto q
	case 1:
		goto r
	default:
		D = 0
	}
j:
	m.G0 = d + 32
	return D
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4666(m, l0)
	a = m.M
	D = t
	goto j
a:
	C = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a1 == C {
		t = C
		goto b
	}
	as = m.G1
	Fn4797(m)
	a = m.M
	Fn4655(m, as+35496, 266, as+2246)
	a = m.M
	t = C
	goto b
c:
	if h == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
k:
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		h = s
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		h = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	h = s
	goto c
d:
	if k == 0 {
		h = l
		goto c
	}
	r = k
	s = l
	goto k
f:
	g = v
s:
	if j != 0 {
		goto t
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = m.G28
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aH != aI {
		goto u
	}
	if K <= g {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = *(*int32)(unsafe.Add(a, uint32(aJ+g<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if L < 1073741824 {
		O = L
		y = w
		goto l
	}
	z = w
m:
	A = g + 1
	W = z
v:
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W
	if o == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if e != 0 {
		goto w
	}
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Z + 84747
	aO = m.G11
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, Z+61685, d+16)
	a = m.M
x:
	k = c
	l = 0
	goto d
r:
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	if l2 == u {
		k = J
		l = u
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	v = aG
	c = J
	j = aF
	goto f
q:
	av = m.G5
	if l2 == av {
		goto y
	}
	if l2 == 0 {
		goto a
	}
	aw = m.G1
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	m.Env.PyErr_SetString(m, ay, aw+36199)
	a = m.M
	goto a
y:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i == 0 {
		E = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = E + 115234
		az = m.G41
		aA = *(*int32)(unsafe.Add(a, uint32(az)))
		aB = m.Env.PyErr_Format(m, aA, E+8717, d)
		a = m.M
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aC = m.G28
	if F == aC {
		goto z
	}
	aD = m.G29
	if F != aD {
		goto A
	}
z:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		H = 0
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = G + 1
	H = 0
B:
	v = 0
	c = i
	j = H
	goto f
A:
	n = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if n == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aE)+112))
	if I != 0 {
		v = -1
		c = n
		j = I
		goto f
	}
	r = n
	s = 0
	goto k
C:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = B
	aX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aY
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[275])))
	al = Fn4652(m, a0, d+28, -2147483647)
	a = m.M
	if al == B {
		k = c
		l = B
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	D = al
	goto j
w:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
D:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aS = m.Env.PyObject_GetOptionalAttr(m, e, aR, d+24)
	a = m.M
	if aS != 0 {
		goto E
	}
	aT = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ab {
		goto F
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = ab + 1
F:
	aV = m.G5
	f = aV
G:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = af + 1
H:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = f
	if p == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	aW = m.G5
	if f == aW {
		g = A
		goto s
	}
	goto C
e:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto p
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	T = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		t = T
		goto b
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	t = V
	goto b
t:
	P = m.T0[j].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if P != 0 {
		A = g
		W = P
		goto v
	}
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto e
	}
	aK = m.G18
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = Fn4677(m, Q, aL)
	a = m.M
	if aM == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
	z = y
	goto m
u:
	if K <= g {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+16+g<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		z = x
		goto m
	}
	O = N
	y = x
	goto l
E:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ac == 0 {
		k = c
		l = e
		goto d
	}
	f = ac
	goto G
}
func Fn11309(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, rX, b, gV, rY, gW, rZ, gX, r0, r1, aP, ch, gY, gZ, g0, g1 int32
	var g2, r2, ej, r3, ci, g3, g4, r4, r5, r6, ek, cj, g5, g6, g7, g8 int32
	var g9, ha, r7, el, r8, ck, hb, hc, r9, sa, sb, hd, em, sc, he, sd int32
	var hf, se, sf, ah, cl, aQ, sg, hg, sh, hh, si, sj, en, hi, hj, hk int32
	var sk, eo, sl, cm, hl, hm, sm, sn, so, ep, aR, sp, hn, sq, ho, sr int32
	var ss, eq, hp, hq, st, df, hr, hs, er, ht, hu, su, hv, sv, hw, sw int32
	var sx, aS, hx, hy, hz, hA, hB, sy, hC, sz, hD, sA, sB, ai, bx, aj int32
	var sC, hE, sD, hF, sE, sF, y, hG, hH, es, sG, et, hI, hJ, sH, sI int32
	var sJ, sK, sL, sM, sN, sO, sP, sQ, sR, cn, sS, aT, eu, hK, ev, sT int32
	var hL, sU, sV, sW, sX, sY, sZ, s0, s1, s2, s3, s4, co, aU, hM, hN int32
	var s5, s6, s7, ew, hO, hP, hQ, hR, hS, hT, by, hU, hV, hW, hX, ex int32
	var s8, s9, ta, tb, tc, hY, hZ, ey, h0, bz, ez, h1, h2, td, h3, te int32
	var h4, tf, tg, ak, eA, bA, th, h5, ti, h6, tj, tk, S, h7, h8, tl int32
	var tm, tn, to, h9, ia, ib, ic, id, tp, ie, tq, ig, tr, ts, al, eB int32
	var tt, ih, tu, ii, tv, tw, eC, ij, ik, tx, ay, ty, tz, tA, il, im int32
	var in, io, ip, iq, ir, tB, is, tC, it, tD, tE, am, eD, az, tF, iu int32
	var tG, iv, tH, tI, B, iw, ix, eE, tJ, iy, tK, tL, tM, tN, tO, tP int32
	var tQ, tR, tS, tT, tU, dg, iz, iA, eF, iB, tV, tW, tX, iC, iD, bB int32
	var eG, iE, iF, cp, tY, tZ, iG, iH, iI, t0, eH, iJ, bC, eI, iK, iL int32
	var t1, iM, t2, iN, t3, t4, aV, bD, aW, iO, iP, iQ, t5, iR, t6, iS int32
	var t7, t8, Y, iT, iU, iV, iW, t9, ua, ub, uc, Z, iX, iY, ud, iZ int32
	var ue, i0, uf, ug, eJ, i1, i2, uh, aA, ui, uj, uk, i3, i4, i5, i6 int32
	var i7, i8, i9, ul, ja, um, jb, un, uo, an, bE, cq, up, jc, uq, jd int32
	var ur, us, eK, je, jf, T, eL, ut, jg, jh, uu, uv, uw, ux, uy, uz int32
	var uA, uB, uC, uD, uE, bF, bG, ji, jj, aX, eM, uF, jk, uG, uH, uI int32
	var uJ, uK, uL, uM, uN, uO, uP, uQ, cr, dh, eN, uR, uS, uT, uU, uV int32
	var jl, jm, jn, jo, jp, jq, jr, bH, js, jt, eO, ju, jv, cs, uW, uX int32
	var uY, jw, jx, eP, di, jy, bI, eQ, jz, jA, uZ, jB, u0, jC, u1, u2 int32
	var ao, eR, u3, jD, u4, jE, u5, u6, U, jF, jG, u7, u8, u9, va, jH int32
	var jI, jJ, jK, jL, jM, vb, dj, vc, dk, vd, ve, C, dl, ct, vf, vg int32
	var vh, vi, vj, vk, vl, cu, jN, jO, dm, vm, cv, eS, jP, jQ, aY, dn int32
	var vn, vo, jR, jS, vp, jT, vq, vr, V, jU, jV, vs, vt, jW, jX, eT int32
	var vu, jY, eU, jZ, j0, aZ, j1, o, n, cw, vv, vw, j2, do, vx, eV int32
	var j3, eW, j4, j5, eX, dp, vy, eY, j6, vz, vA, vB, eZ, j7, j8, j9 int32
	var vC, ka, vD, kb, vE, vF, a0, kc, kd, vG, e0, vH, vI, vJ, e1, ke int32
	var kf, kg, e, vK, vL, vM, vN, kh, ki, kj, kk, vO, kl, vP, km, vQ int32
	var vR, bJ, e2, e3, vS, kn, vT, ko, vU, vV, e4, e5, kp, kq, vW, bK int32
	var vX, vY, vZ, kr, ks, v0, dq, kt, ku, kv, e6, kw, v1, kx, v2, ky int32
	var v3, v4, z, dr, cx, e7, v5, e8, kz, kA, v6, v7, v8, v9, wa, wb int32
	var wc, wd, we, wf, wg, cy, wh, e9, a1, kB, kC, wi, wj, wk, kD, kE int32
	var kF, bL, kG, kH, ds, wl, wm, wn, wo, wp, kI, kJ, kK, kL, dt, fa int32
	var kM, kN, kO, kP, kQ, wq, kR, wr, kS, ws, wt, cz, kT, wu, kU, wv int32
	var ww, wx, du, wy, wz, a2, fb, kV, kW, cA, wA, wB, aB, aC, wC, bM int32
	var kX, kY, kZ, cB, k0, k1, k2, k3, wD, wE, a3, a4, k4, k5, dv, k6 int32
	var wF, k7, wG, k8, wH, wI, dw, dx, wJ, aD, k9, wK, wL, wM, fc, la int32
	var lb, lc, ld, le, ap, lf, wN, wO, lg, lh, dy, li, wP, lj, fd, lk int32
	var ll, cC, wQ, wR, wS, wT, fe, lm, ln, wU, wV, wW, cD, lo, ff, lp int32
	var cE, fg, lq, O, fh, lr, ls, fi, wX, fj, bN, lt, lu, lv, lw, fk int32
	var wY, lx, ly, wZ, w0, w1, lz, w2, w3, lA, lB, lC, lD, lE, lF, lG int32
	var lH, cF, a5, lI, lJ, lK, aa, w4, w5, w6, w7, lL, lM, lN, cG, w8 int32
	var w9, aq, cH, a6, lO, xa, xb, lP, xc, lQ, xd, xe, a7, xf, xg, fl int32
	var bO, lR, lS, fm, fn, lT, lU, a8, dz, dA, xh, lV, xi, xj, lW, lX int32
	var lY, lZ, l3, l4, l5, l6, l7, dB, fo, l8, l9, ma, xk, h, i, j int32
	var f, mb, mc, xl, md, xm, me, xn, xo, aE, dC, W, mf, xp, xq, mg int32
	var mh, fp, xr, mi, fq, fr, mj, mk, ml, mm, g, mn, mo, mp, k, l int32
	var aF, xs, xt, mq, cI, xu, fs, mr, ft, ms, fu, mt, dD, fv, mu, xv int32
	var xw, xx, mv, mw, mx, xy, my, xz, xA, ar, dE, xB, mz, xC, mA, xD int32
	var xE, fw, xF, xG, fx, bP, mB, mC, fy, fz, mD, mE, a9, dF, dG, xH int32
	var xI, mF, bQ, xJ, fA, mG, mH, mI, mJ, mK, fB, mL, mM, mN, xK, xL int32
	var cJ, mO, xM, xN, fC, cK, mP, mQ, fD, fE, fF, mR, mS, cL, dH, dI int32
	var xO, xP, xQ, mT, cM, fG, mU, mV, mW, mX, mY, as, mZ, xR, xS, m0 int32
	var m1, dJ, m2, xT, m3, fH, m4, m5, cN, xU, xV, xW, xX, m6, m7, xY int32
	var xZ, x0, cO, m8, fI, m9, cP, fJ, na, nb, fK, nc, nd, fL, ne, x1 int32
	var fM, bR, x2, nf, ng, fN, nh, ni, x3, nj, nk, x4, x5, x6, x7, x8 int32
	var x9, fO, nl, nm, nn, no, np, nq, nr, ns, cQ, D, nt, nu, nv, nw int32
	var A, nx, ny, ya, yb, yc, yd, nz, nA, ye, aG, yf, fP, ba, yg, nB int32
	var fQ, nC, fR, nD, yh, cR, cS, cT, nE, yi, nF, yj, nG, yk, yl, fS int32
	var ym, yn, bS, bT, nH, nI, fT, fU, nJ, nK, aH, bb, dK, dL, yo, nL int32
	var yp, nM, nN, fV, nO, nP, nQ, nR, fW, nS, nT, nU, nV, P, yq, yr int32
	var ys, yt, yu, yv, yw, yx, yy, yz, nW, nX, ab, nY, yA, yB, at, yC int32
	var yD, bU, fX, yE, yF, fY, fZ, nZ, n0, n1, n2, n3, dM, bV, n4, yG int32
	var bc, n5, bd, n6, n7, n8, n9, oa, ob, f0, oc, od, oe, yH, of, f1 int32
	var og, oh, oi, oj, yI, f2, yJ, f3, f4, f5, f6, dN, aI, ok, ol, om int32
	var yK, yL, yM, yN, yO, yP, bW, f7, be, bf, ac, on, ad, ae, f8, oo int32
	var op, oq, dO, au, or, os, bX, yQ, f9, bg, yR, ot, ga, ou, gb, ov int32
	var yS, bY, av, aw, ow, yT, ox, yU, oy, yV, yW, bZ, gc, yX, yY, yZ int32
	var b0, gd, oz, oA, ge, gf, gg, oB, oC, dP, aJ, dQ, y0, oD, b1, oE int32
	var oF, oG, oH, gh, oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS, oT int32
	var oU, dR, oV, oW, oX, dS, oY, oZ, o0, dT, o1, o2, o3, o4, y1, dU int32
	var bh, aK, y2, o5, y3, y4, y5, y6, y7, gi, o6, o7, gj, y8, o8, gk int32
	var o9, y9, za, gl, zb, pa, bi, aL, zc, pb, zd, ze, zf, zg, zh, gm int32
	var pc, pd, gn, zi, pe, gp, pf, zj, zk, gq, zl, pg, aM, af, zm, ph int32
	var zn, zo, zp, zq, zr, pi, gr, pj, gs, gt, pk, pl, gu, pm, zs, cU int32
	var pn, zt, gv, po, gw, pp, zu, cV, pq, zv, gx, zw, cW, pr, ps, zx int32
	var zy, zz, pt, Q, pu, zA, gy, zB, cX, pv, pw, zC, zD, zE, px, X int32
	var py, zF, gz, zG, cY, pz, pA, zH, zI, zJ, pB, bj, zK, zL, gA, gB int32
	var pC, pD, pE, pF, b2, pG, bk, pH, zM, bl, pI, gC, pJ, pK, pL, pM int32
	var pN, pO, pP, pQ, gD, pR, pS, pT, bm, gE, zN, zO, pU, zP, pV, zQ int32
	var zR, b3, zS, zT, cZ, c0, pW, pX, gF, gG, pY, pZ, aN, dV, bn, dW int32
	var p0, zU, p1, p2, p3, p4, p5, p6, p7, p8, c1, dX, p9, qa, zV, zW int32
	var bo, qb, qc, zX, qd, qe, b4, b5, b6, b7, b8, b9, ca, cb, cc, qf int32
	var zY, qg, zZ, qh, z0, z1, ag, qi, qj, z2, qk, z3, z4, ql, c2, dY int32
	var qm, qn, qo, qp, qq, qr, qs, qt, qu, qv, qw, p, q, r, s, t int32
	var u, v, w, x, gH, qx, qy, qz, qA, qB, dZ, bp, bq, br, bs, bt int32
	var c3, bu, qC, qD, qE, qF, qG, qH, qI, qJ, qK, qL, d0, qM, qN, qO int32
	var ax, z5, gI, z6, qP, qQ, gJ, qR, c4, qS, gK, qT, cd, gL, ce, qU int32
	var qV, qW, d1, qX, qY, qZ, q0, q1, q2, cf, d2, d3, z7, z8, d4, q3 int32
	var q4, q5, q6, q7, q8, cg, c5, q9, d5, ra, rb, rc, rd, re, rf, rg int32
	var d6, c6, aO, bv, d7, z9, Aa, gM, gN, rh, ri, gO, gP, gQ, rj, rk int32
	var d8, d9, Ab, Ac, rl, gR, ea, rm, rn, gS, ro, rp, rq, rr, rs, bw int32
	var c, d, rt, ru, rv, c7, E, F, G, H, I, J, K, L, N, eb int32
	var rw, rx, ec, ry, rz, ed, rA, rB, ee, rC, rD, ef, rE, rF, rG, gT int32
	var gU, c8, c9, da, db, dc, dd, de, rH, rI, rJ, rK, rL, rM, rN, rO int32
	var rP, rQ, rR, rS, rT, rU, eg, eh, rV, rW, ei int32
	_, _, _, _, _, _, _, _ = wx, wT, wW, w1, xX, x0, x6, z8
	R = 0
	rX = m.G0
	b = rX - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = R
	gV = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < gV {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = gV + 1
cL:
	rY = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[276])))
	rZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(rZ)+72))
	if gX == 0 {
		goto cM
	}
	r0 = m.T0[gX].(func(*base.Module, int32, int32) int32)(m, l0, gW)
	a = m.M
	aP = r0
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aP
	ch = 376
	if aP == 0 {
		bw = ch
		goto g
	}
	gY = 0
	gZ = m.Env.PySequence_Contains(m, aP, l1)
	a = m.M
	if gZ < gY {
		c = gY
		d = ch
		goto a
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < g0 {
		goto aD
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = g1
	if g1 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	if gZ == 1 {
		goto cO
	}
	g2 = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[277])))
	ej = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[278])))
	r3 = *(*int32)(unsafe.Add(a, uint32(ej)+12))
	ci = m.Env.X_PyDict_GetItem_KnownHash(m, r2, ej, r3)
	a = m.M
	if ci == 0 {
		goto cP
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < g3 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = g3 + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ci
	cj = ci
cR:
	g5 = 0
	g6 = m.Env.PySequence_Contains(m, cj, l1)
	a = m.M
	if g6 < g5 {
		c = g5
		d = ch
		goto a
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < g7 {
		goto aE
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = g8
	if g8 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	if g6 != 1 {
		goto cS
	}
cO:
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g9
	ha = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[277])))
	el = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[279])))
	r8 = *(*int32)(unsafe.Add(a, uint32(el)+12))
	ck = m.Env.X_PyDict_GetItem_KnownHash(m, r7, el, r8)
	a = m.M
	if ck == g9 {
		goto cT
	}
	hb = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < hb {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = hb + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ck
	d7 = ck
cV:
	z9 = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	Aa = m.G27
	if z9 == Aa {
		goto cW
	}
	d8 = b + 160 | 4
	d9 = -2147483645
z:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l0
	Ab = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = Ab
	Ac = *(*int32)(unsafe.Add(a, uint32(b)+196))
	rl = 0
	gR = Fn11107(m, Ac, d8, d9, rl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gR
	ea = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ea == rl {
		goto A
	}
	rm = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < rm {
		goto A
	}
	rn = rm + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = rn
	if rn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	gS = *(*int32)(unsafe.Add(a, uint32(b)+196))
	ro = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < ro {
		goto aF
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = rp
	if rp != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
aF:
	rq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = rq
	if gR != 0 {
		goto cX
	}
	c = rq
	d = 377
a:
	rt = c
	ru = d
	rv = 0
cY:
	c7 = 0
	E = l2
	F = rt
	G = c7
	H = ru
	I = c7
	J = rv
	K = c7
	L = c7
	N = c7
c:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if eb == 0 {
		goto B
	}
	rw = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < rw {
		goto B
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = rx
	if rx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
B:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ec == 0 {
		goto C
	}
	ry = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < ry {
		goto C
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = rz
	if rz != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
C:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if ed == 0 {
		goto D
	}
	rA = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < rA {
		goto D
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = rB
	if rB != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
D:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if ee == 0 {
		goto E
	}
	rC = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < rC {
		goto E
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = rD
	if rD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
E:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ef == 0 {
		goto F
	}
	rE = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < rE {
		goto F
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = rF
	if rF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
F:
	rG = m.G1
	Fn11121(m, rG+95225, H, rG+2982)
	a = m.M
	gT = 0
	gU = E
	c8 = F
	c9 = G
	da = I
	db = J
	dc = K
	dd = L
	de = N
cZ:
	if da == 0 {
		goto G
	}
	rH = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < rH {
		goto G
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = rI
	if rI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
G:
	if c9 == 0 {
		goto H
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < rJ {
		goto H
	}
	rK = rJ + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = rK
	if rK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
H:
	if dc == 0 {
		goto I
	}
	rL = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < rL {
		goto I
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = rM
	if rM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
I:
	if de == 0 {
		goto J
	}
	rN = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < rN {
		goto J
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = rO
	if rO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
J:
	if dd == 0 {
		goto K
	}
	rP = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < rP {
		goto K
	}
	rQ = rP + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = rQ
	if rQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
K:
	if db == 0 {
		goto L
	}
	rR = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < rR {
		goto L
	}
	rS = rR + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = rS
	if rS != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
L:
	if c8 == 0 {
		goto M
	}
	rT = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < rT {
		goto M
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = rU
	if rU != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
M:
	if gU == 0 {
		ei = gT
		goto N
	}
	eg = gT
	eh = gU
c0:
	rV = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < rV {
		ei = eg
		goto N
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = rW
	if rW != 0 {
		ei = eg
		goto N
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
	ei = eg
N:
	m.G0 = b + 208
	return ei
cM:
	r1 = m.Env.PyObject_GetAttr(m, l0, gW)
	a = m.M
	aP = r1
	goto cN
g:
	c = 0
	d = bw
	goto a
aG:
	rs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = rs
	c = rs
	d = rr
	goto a
cS:
	sc = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[280])))
	sd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(sd)+72))
	if hf == 0 {
		goto c1
	}
	se = m.T0[hf].(func(*base.Module, int32, int32) int32)(m, l0, he)
	a = m.M
	ah = se
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ah
	cl = 0
	aQ = 379
	if ah == cl {
		c = cl
		d = aQ
		goto a
	}
	sg = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[281])))
	sh = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(sh)+72))
	if hh == 0 {
		goto c3
	}
	si = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, ah, hg)
	a = m.M
	en = si
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = en
	if en == 0 {
		c = cl
		d = aQ
		goto a
	}
	hi = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hi {
		goto aH
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hj
	if hj != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aH:
	hk = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[277])))
	eo = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[282])))
	sl = *(*int32)(unsafe.Add(a, uint32(eo)+12))
	cm = m.Env.X_PyDict_GetItem_KnownHash(m, sk, eo, sl)
	a = m.M
	if cm == 0 {
		goto c5
	}
	hl = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < hl {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = hl + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cm
	aR = cm
c7:
	sp = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[283])))
	sq = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(sq)+72))
	if ho == 0 {
		goto c8
	}
	sr = m.T0[ho].(func(*base.Module, int32, int32) int32)(m, aR, hn)
	a = m.M
	eq = sr
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eq
	if eq == 0 {
		c = cl
		d = aQ
		goto a
	}
	hp = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hp {
		goto aI
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hq
	if hq != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	st = *(*int32)(unsafe.Add(a, uint32(b)+200))
	df = *(*int32)(unsafe.Add(a, uint32(b)+196))
	hr = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < hr {
		goto aJ
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = hs
	if hs != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(b)+200))
	ht = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < ht {
		goto aK
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = hu
	if hu != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
aK:
	if df == st {
		goto aL
	}
	su = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[284])))
	sv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(sv)+72))
	if hw == 0 {
		goto da
	}
	sw = m.T0[hw].(func(*base.Module, int32, int32) int32)(m, l0, hv)
	a = m.M
	aS = sw
db:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aS
	if aS == 0 {
		bw = aQ
		goto g
	}
	hx = 0
	hy = m.Env.PySequence_Contains(m, aS, l1)
	a = m.M
	if hy < hx {
		c = hx
		d = aQ
		goto a
	}
	hz = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hz {
		goto aM
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hA
	if hA != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	if hy != 0 {
		goto aL
	}
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = hB
	sy = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[285])))
	sz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(sz)+72))
	if hD == hB {
		goto dc
	}
	sA = m.T0[hD].(func(*base.Module, int32, int32) int32)(m, l0, hC)
	a = m.M
	ai = sA
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ai
	bx = 0
	aj = 380
	if ai == bx {
		c = bx
		d = aj
		goto a
	}
	sC = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[286])))
	sD = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(sD)+72))
	if hF == 0 {
		goto de
	}
	sE = m.T0[hF].(func(*base.Module, int32, int32) int32)(m, ai, hE)
	a = m.M
	y = sE
df:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = y
	if y == 0 {
		c = bx
		d = aj
		goto a
	}
	hG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hG {
		goto aN
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hH
	if hH != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aN:
	es = *(*int32)(unsafe.Add(a, uint32(y)+4))
	sG = m.G26
	if es != sG {
		goto dg
	}
	et = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < et {
		hJ = et
		goto dh
	}
	hI = et + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = hI
	hJ = hI
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = y
	aT = y
	eu = hJ
di:
	if 1073741823 < eu {
		goto aO
	}
	hK = eu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hK
	if hK != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aO:
	ev = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sT = m.G26
	if ev != sT {
		goto dj
	}
	hL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hL {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = hL + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l1
	aU = l1
dl:
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = hN
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hN
	s5 = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = s5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aU
	s6 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aT
	s7 = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	ew = 25
	hO = s6 + s7 + ew
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	hQ = 31
	hR = 2
	hS = 7
	hT = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	by = Fn11274(m, b+160, 5, hO, hP<<(uint(ew)%32)>>(uint(hQ)%32)+int32(uint32(hP)>>(uint(hR)%32))&hS|(hT<<(uint(ew)%32)>>(uint(hQ)%32)+int32(uint32(hT)>>(uint(hR)%32))&hS))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = by
	if by == 0 {
		c = bx
		d = aj
		goto a
	}
	hU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hU {
		goto aP
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hV
	if hV != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	hW = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hW {
		goto aQ
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hX
	if hX != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aQ:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ex
	s8 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s8
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = by
	s9 = m.G17
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	tb = Fn11107(m, ta, b+120, -2147483647, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = tb
	tc = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn11087(m, tc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ex
	hY = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hY {
		goto aR
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hZ
	if hZ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aR:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ey
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if h0 == ey {
		c = ey
		d = aj
		goto a
	}
	bz = 0
	Fn11156(m, h0, bz, bz, bz)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(b)+200))
	h1 = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < h1 {
		aO = bz
		bv = aj
		goto i
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = h2
	if h2 != 0 {
		aO = bz
		bv = aj
		goto i
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
	aO = bz
	bv = aj
i:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aO
	c = aO
	d = bv
	goto a
cP:
	g4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g4 == 0 {
		goto dm
	}
	r4 = m.G13
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	r6 = m.Env.PyErr_GivenExceptionMatches(m, g4, r5)
	a = m.M
	if r6 == 0 {
		rr = ch
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dm:
	ek = Fn11124(m, ej)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ek
	if ek == 0 {
		bw = ch
		goto g
	}
	cj = ek
	goto cR
cT:
	hc = m.Env.PyErr_Occurred(m)
	a = m.M
	if hc == 0 {
		goto aS
	}
	r9 = m.G13
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	sb = m.Env.PyErr_GivenExceptionMatches(m, hc, sa)
	a = m.M
	if sb != 0 {
		goto dn
	}
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = hd
	c = hd
	d = 377
	goto a
aS:
	em = Fn11124(m, el)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = em
	if em != 0 {
		d7 = em
		goto cV
	}
	c = 0
	d = 377
	goto a
dn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aS
c1:
	sf = m.Env.PyObject_GetAttr(m, l0, he)
	a = m.M
	ah = sf
	goto c2
c3:
	sj = m.Env.PyObject_GetAttr(m, ah, hg)
	a = m.M
	en = sj
	goto c4
c5:
	hm = m.Env.PyErr_Occurred(m)
	a = m.M
	if hm == 0 {
		goto do
	}
	sm = m.G13
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	so = m.Env.PyErr_GivenExceptionMatches(m, hm, sn)
	a = m.M
	if so == 0 {
		rr = aQ
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
do:
	ep = Fn11124(m, eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ep
	if ep == 0 {
		c = cl
		d = aQ
		goto a
	}
	aR = ep
	goto c7
c8:
	ss = m.Env.PyObject_GetAttr(m, aR, hn)
	a = m.M
	eq = ss
	goto c9
aL:
	td = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[280])))
	te = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(te)+72))
	if h4 == 0 {
		goto dp
	}
	tf = m.T0[h4].(func(*base.Module, int32, int32) int32)(m, l0, h3)
	a = m.M
	ak = tf
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ak
	eA = 0
	bA = 381
	if ak == eA {
		c = eA
		d = bA
		goto a
	}
	th = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[289])))
	ti = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(ti)+72))
	if h6 == 0 {
		goto dr
	}
	tj = m.T0[h6].(func(*base.Module, int32, int32) int32)(m, ak, h5)
	a = m.M
	S = tj
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = S
	if S == 0 {
		c = eA
		d = bA
		goto a
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < h7 {
		goto aT
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = h8
	if h8 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	tl = m.G22
	if S == tl {
		goto aU
	}
	tm = m.G21
	if S == tm {
		goto aU
	}
	tn = m.G5
	if S != tn {
		goto dt
	}
aU:
	to = m.G22
	ib = base.B2i32(S == to)
du:
	ic = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ic {
		goto aV
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = id
	if id != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aV:
	if ib == 0 {
		goto dv
	}
	tp = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[280])))
	tq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(tq)+72))
	if ig == 0 {
		goto dw
	}
	tr = m.T0[ig].(func(*base.Module, int32, int32) int32)(m, l0, ie)
	a = m.M
	al = tr
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = al
	eB = 0
	if al == eB {
		c = eB
		d = bA
		goto a
	}
	tt = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[290])))
	tu = *(*int32)(unsafe.Add(a, uint32(al)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(tu)+72))
	if ii == 0 {
		goto dy
	}
	tv = m.T0[ii].(func(*base.Module, int32, int32) int32)(m, al, ih)
	a = m.M
	eC = tv
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eC
	if eC == 0 {
		c = eB
		d = bA
		goto a
	}
	ij = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ij {
		goto aW
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ik
	if ik != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	tx = m.G22
	ay = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if tx == ay {
		goto aX
	}
	ty = m.G21
	if ay == ty {
		goto aX
	}
	tz = m.G5
	if ay != tz {
		goto dA
	}
aX:
	tA = m.G22
	in = base.B2i32(ay == tA)
dB:
	io = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < io {
		goto aY
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ip
	if ip != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aY:
	iq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = iq
	if in == iq {
		goto dC
	}
dv:
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ir
	tB = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[285])))
	tC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	it = *(*int32)(unsafe.Add(a, uint32(tC)+72))
	if it == ir {
		goto dD
	}
	tD = m.T0[it].(func(*base.Module, int32, int32) int32)(m, l0, is)
	a = m.M
	am = tD
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = am
	eD = 0
	az = 382
	if am == eD {
		c = eD
		d = az
		goto a
	}
	tF = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[286])))
	tG = *(*int32)(unsafe.Add(a, uint32(am)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(tG)+72))
	if iv == 0 {
		goto dF
	}
	tH = m.T0[iv].(func(*base.Module, int32, int32) int32)(m, am, iu)
	a = m.M
	B = tH
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = B
	if B == 0 {
		c = eD
		d = az
		goto a
	}
	iw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < iw {
		goto aZ
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ix
	if ix != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	eE = *(*int32)(unsafe.Add(a, uint32(B)+4))
	tJ = m.G26
	if eE != tJ {
		goto dH
	}
	iy = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iy {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = iy + 1
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = B
dJ:
	iz = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iz {
		goto a0
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iA
	if iA != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a0:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eF
	iB = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = tV
	tW = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = tW
	tX = *(*int32)(unsafe.Add(a, uint32(eF)+8))
	iC = tX + 52
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(eF)+16))
	bB = Fn11274(m, b+160, 3, iC, iD<<25>>31+int32(uint32(iD)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bB
	if bB == 0 {
		bw = az
		goto g
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+196))
	iE = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < iE {
		goto a1
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = iF
	if iF != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
a1:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bB
	tY = m.G10
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	iG = Fn11107(m, tZ, b+120, -2147483647, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = iG
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cp
	iH = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iH {
		eH = iG
		goto dK
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = iI
	if iI != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
dL:
	t0 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	eH = t0
dK:
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = iJ
	if eH == iJ {
		c = cp
		d = az
		goto a
	}
	bC = 0
	Fn11156(m, eH, bC, bC, bC)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(b)+200))
	iK = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < iK {
		aO = bC
		bv = az
		goto i
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = iL
	if iL != 0 {
		aO = bC
		bv = az
		goto i
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	c = bC
	d = az
	goto a
da:
	sx = m.Env.PyObject_GetAttr(m, l0, hv)
	a = m.M
	aS = sx
	goto db
dc:
	sB = m.Env.PyObject_GetAttr(m, l0, hC)
	a = m.M
	ai = sB
	goto dd
de:
	sF = m.Env.PyObject_GetAttr(m, ai, hE)
	a = m.M
	y = sF
	goto df
dg:
	sH = m.G24
	if es != sH {
		goto dM
	}
	sI = m.G24
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)+44))
	sK = m.T0[sJ].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	cn = sK
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cn
	if cn == 0 {
		c = bx
		d = aj
		goto a
	}
	sS = *(*int32)(unsafe.Add(a, uint32(y)))
	aT = cn
	eu = sS
	goto di
dM:
	sL = m.G25
	if es == sL {
		sM = m.G25
		sN = *(*int32)(unsafe.Add(a, uint32(sM)+44))
		sO = m.T0[sN].(func(*base.Module, int32) int32)(m, y)
		a = m.M
		cn = sO
		goto a2
	}
	sP = m.G1
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[292])))
	sR = m.Env.PyObject_Format(m, y, sQ)
	a = m.M
	cn = sR
	goto a2
dj:
	sU = m.G24
	if ev != sU {
		goto dN
	}
	sV = m.G24
	sW = *(*int32)(unsafe.Add(a, uint32(sV)+44))
	sX = m.T0[sW].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	co = sX
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = co
	if co == 0 {
		c = bx
		d = aj
		goto a
	}
	aU = co
	goto dl
dN:
	sY = m.G25
	if ev == sY {
		sZ = m.G25
		s0 = *(*int32)(unsafe.Add(a, uint32(sZ)+44))
		s1 = m.T0[s0].(func(*base.Module, int32) int32)(m, l1)
		a = m.M
		co = s1
		goto a3
	}
	s2 = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[292])))
	s4 = m.Env.PyObject_Format(m, l1, s3)
	a = m.M
	co = s4
	goto a3
dp:
	tg = m.Env.PyObject_GetAttr(m, l0, h3)
	a = m.M
	ak = tg
	goto dq
dr:
	tk = m.Env.PyObject_GetAttr(m, ak, h5)
	a = m.M
	S = tk
	goto ds
dt:
	h9 = 0
	ia = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if ia < h9 {
		c = h9
		d = bA
		goto a
	}
	ib = ia
	goto du
dC:
	t1 = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[284])))
	t2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(t2)+72))
	if iN == 0 {
		goto dO
	}
	t3 = m.T0[iN].(func(*base.Module, int32, int32) int32)(m, l0, iM)
	a = m.M
	aV = t3
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aV
	bD = 383
	if aV == 0 {
		bw = bD
		goto g
	}
	aW = 0
	iO = m.Env.PySequence_Contains(m, aV, l1)
	a = m.M
	if iO < aW {
		c = aW
		d = bD
		goto a
	}
	iP = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iP {
		goto a4
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = iQ
	if iQ != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
a4:
	if iO != 1 {
		goto a5
	}
	t5 = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[284])))
	t6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(t6)+72))
	if iS == 0 {
		goto dQ
	}
	t7 = m.T0[iS].(func(*base.Module, int32, int32) int32)(m, l0, iR)
	a = m.M
	Y = t7
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Y
	if Y == 0 {
		c = aW
		d = bD
		goto a
	}
	iT = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+52))
	iV = *(*int32)(unsafe.Add(a, uint32(iT)+56))
	if iV == 0 {
		goto a6
	}
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+4))
	if iW == 0 {
		goto a6
	}
	t9 = m.T0[iW].(func(*base.Module, int32, int32) int32)(m, Y, l1)
	a = m.M
	Z = t9
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Z
	if Z == 0 {
		c = aW
		d = bD
		goto a
	}
	iX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iX {
		goto a8
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = iY
	if iY != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a8:
	ud = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[293])))
	ue = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(ue)+72))
	if i0 == 0 {
		goto dS
	}
	uf = m.T0[i0].(func(*base.Module, int32, int32) int32)(m, Z, iZ)
	a = m.M
	eJ = uf
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eJ
	if eJ == 0 {
		c = aW
		d = bD
		goto a
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < i1 {
		goto a9
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = i2
	if i2 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	uh = m.G22
	aA = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if uh == aA {
		goto ba
	}
	ui = m.G21
	if aA == ui {
		goto ba
	}
	uj = m.G5
	if aA != uj {
		goto dU
	}
ba:
	uk = m.G22
	i5 = base.B2i32(aA == uk)
dV:
	i6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < i6 {
		goto bb
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = i7
	if i7 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bb:
	i8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = i8
	if i5 == i8 {
		goto a5
	}
	i9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = i9
	ul = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[285])))
	um = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(um)+72))
	if jb == i9 {
		goto dW
	}
	un = m.T0[jb].(func(*base.Module, int32, int32) int32)(m, l0, ja)
	a = m.M
	an = un
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = an
	bE = 0
	cq = 385
	if an == bE {
		c = bE
		d = cq
		goto a
	}
	up = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[286])))
	uq = *(*int32)(unsafe.Add(a, uint32(an)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(uq)+72))
	if jd == 0 {
		goto dY
	}
	ur = m.T0[jd].(func(*base.Module, int32, int32) int32)(m, an, jc)
	a = m.M
	eK = ur
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eK
	if eK == 0 {
		c = bE
		d = cq
		goto a
	}
	je = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < je {
		goto bc
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jf
	if jf != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bc:
	T = *(*int32)(unsafe.Add(a, uint32(b)+196))
	eL = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ut = m.G26
	if eL != ut {
		goto d0
	}
	jg = *(*int32)(unsafe.Add(a, uint32(T)))
	if jg < 1073741824 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = T
	aX = T
d2:
	eM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	uF = m.G26
	if eM != uF {
		goto d3
	}
	jk = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < jk {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = jk + 1
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l1
	dh = l1
d5:
	eN = m.G1
	uR = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = uR
	uS = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = uS
	uT = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = uT
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dh
	uU = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aX
	uV = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	jl = uU + uV + 61
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(dh)+16))
	jn = 25
	jo = 31
	jp = 2
	jq = 7
	jr = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	bH = Fn11274(m, b+160, 5, jl, jm<<(uint(jn)%32)>>(uint(jo)%32)+int32(uint32(jm)>>(uint(jp)%32))&jq|(jr<<(uint(jn)%32)>>(uint(jo)%32)+int32(uint32(jr)>>(uint(jp)%32))&jq))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bH
	if bH == 0 {
		c = bE
		d = cq
		goto a
	}
	js = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < js {
		goto bd
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jt
	if jt != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	eO = *(*int32)(unsafe.Add(a, uint32(b)+196))
	ju = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < ju {
		goto be
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = jv
	if jv != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
be:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bH
	uW = m.G10
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	uY = Fn11107(m, uX, b+120, -2147483647, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = uY
	Fn11087(m, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cs
	jw = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jw {
		goto bf
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = jx
	if jx != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bf:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eP
	di = 384
	jy = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if jy == eP {
		c = eP
		d = di
		goto a
	}
	bI = 0
	Fn11156(m, jy, bI, bI, bI)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	jz = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < jz {
		aO = bI
		bv = di
		goto i
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = jA
	if jA != 0 {
		aO = bI
		bv = di
		goto i
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	c = bI
	d = di
	goto a
dw:
	ts = m.Env.PyObject_GetAttr(m, l0, ie)
	a = m.M
	al = ts
	goto dx
dy:
	tw = m.Env.PyObject_GetAttr(m, al, ih)
	a = m.M
	eC = tw
	goto dz
dA:
	il = 0
	im = m.Env.PyObject_IsTrue(m, ay)
	a = m.M
	if im < il {
		c = il
		d = bA
		goto a
	}
	in = im
	goto dB
dD:
	tE = m.Env.PyObject_GetAttr(m, l0, is)
	a = m.M
	am = tE
	goto dE
dF:
	tI = m.Env.PyObject_GetAttr(m, am, iu)
	a = m.M
	B = tI
	goto dG
dH:
	tK = m.G24
	if eE != tK {
		goto d6
	}
	tL = m.G24
	tM = *(*int32)(unsafe.Add(a, uint32(tL)+44))
	tN = m.T0[tM].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	dg = tN
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dg
	if dg == 0 {
		bw = az
		goto g
	}
	goto dJ
d6:
	tO = m.G25
	if eE == tO {
		tP = m.G25
		tQ = *(*int32)(unsafe.Add(a, uint32(tP)+44))
		tR = m.T0[tQ].(func(*base.Module, int32) int32)(m, B)
		a = m.M
		dg = tR
		goto bg
	}
	tS = m.G1
	tT = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[292])))
	tU = m.Env.PyObject_Format(m, B, tT)
	a = m.M
	dg = tU
	goto bg
dO:
	t4 = m.Env.PyObject_GetAttr(m, l0, iM)
	a = m.M
	aV = t4
	goto dP
a5:
	uZ = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[280])))
	u0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jC = *(*int32)(unsafe.Add(a, uint32(u0)+72))
	if jC == 0 {
		goto d7
	}
	u1 = m.T0[jC].(func(*base.Module, int32, int32) int32)(m, l0, jB)
	a = m.M
	ao = u1
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ao
	eR = 387
	if ao == 0 {
		c = aW
		d = eR
		goto a
	}
	u3 = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[296])))
	u4 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	jE = *(*int32)(unsafe.Add(a, uint32(u4)+72))
	if jE == 0 {
		goto d9
	}
	u5 = m.T0[jE].(func(*base.Module, int32, int32) int32)(m, ao, jD)
	a = m.M
	U = u5
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = U
	if U == 0 {
		c = aW
		d = eR
		goto a
	}
	jF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jF {
		goto bh
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jG
	if jG != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	u7 = m.G22
	if U == u7 {
		goto bi
	}
	u8 = m.G21
	if U == u8 {
		goto bi
	}
	u9 = m.G5
	if U != u9 {
		goto eb
	}
bi:
	va = m.G22
	jJ = base.B2i32(U == va)
ec:
	jK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jK {
		goto bj
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jL
	if jL != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bj:
	jM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = jM
	vb = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[297])))
	vc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(vc)+72))
	if jJ == jM {
		goto ed
	}
	if dk == 0 {
		goto ee
	}
	vd = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, l0, dj)
	a = m.M
	C = vd
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = C
	dl = 0
	ct = 388
	if C == dl {
		c = dl
		d = ct
		goto a
	}
	vf = m.G5
	if C != vf {
		goto eg
	}
	vg = m.G1
	vh = m.G10
	vi = *(*int32)(unsafe.Add(a, uint32(vh)))
	m.Env.PyErr_SetString(m, vi, vg+61584)
	a = m.M
	c = dl
	d = ct
	goto a
dQ:
	t8 = m.Env.PyObject_GetAttr(m, l0, iR)
	a = m.M
	Y = t8
	goto dR
a6:
	if iU == 0 {
		goto eh
	}
	ua = *(*int32)(unsafe.Add(a, uint32(iU)+12))
	if ua != 0 {
		ub = Fn11310(m, Y, l1)
		a = m.M
		Z = ub
		goto a7
	}
eh:
	uc = Fn11311(m, Y, l1)
	a = m.M
	Z = uc
	goto a7
dS:
	ug = m.Env.PyObject_GetAttr(m, Z, iZ)
	a = m.M
	eJ = ug
	goto dT
dU:
	i3 = 0
	i4 = m.Env.PyObject_IsTrue(m, aA)
	a = m.M
	if i3 <= i4 {
		i5 = i4
		goto dV
	}
	rt = 0
	ru = bD
	rv = i3
	goto cY
dW:
	uo = m.Env.PyObject_GetAttr(m, l0, ja)
	a = m.M
	an = uo
	goto dX
dY:
	us = m.Env.PyObject_GetAttr(m, an, jc)
	a = m.M
	eK = us
	goto dZ
n:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bF
	if bF == 0 {
		c = bE
		d = cq
		goto a
	}
	ji = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ji {
		goto bk
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = jj
	if jj != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bk:
	aX = bF
	goto d2
d0:
	uu = m.G24
	if eL != uu {
		goto ei
	}
	uv = m.G24
	uw = *(*int32)(unsafe.Add(a, uint32(uv)+44))
	ux = m.T0[uw].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	bF = ux
	bG = T
	goto n
d1:
	*(*int32)(unsafe.Add(a, uint32(T))) = jg + 1
	jh = *(*int32)(unsafe.Add(a, uint32(b)+196))
	bF = jh
	bG = jh
	goto n
ei:
	uy = m.G25
	if eL == uy {
		uz = m.G25
		uA = *(*int32)(unsafe.Add(a, uint32(uz)+44))
		uB = m.T0[uA].(func(*base.Module, int32) int32)(m, T)
		a = m.M
		bF = uB
		bG = T
		goto n
	}
	uC = m.G1
	uD = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[292])))
	uE = m.Env.PyObject_Format(m, T, uD)
	a = m.M
	bF = uE
	bG = T
	goto n
d3:
	uG = m.G24
	if eM != uG {
		goto ej
	}
	uH = m.G24
	uI = *(*int32)(unsafe.Add(a, uint32(uH)+44))
	uJ = m.T0[uI].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	cr = uJ
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cr
	if cr == 0 {
		c = bE
		d = cq
		goto a
	}
	dh = cr
	goto d5
ej:
	uK = m.G25
	if eM == uK {
		uL = m.G25
		uM = *(*int32)(unsafe.Add(a, uint32(uL)+44))
		uN = m.T0[uM].(func(*base.Module, int32) int32)(m, l1)
		a = m.M
		cr = uN
		goto bl
	}
	uO = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[292])))
	uQ = m.Env.PyObject_Format(m, l1, uP)
	a = m.M
	cr = uQ
	goto bl
d7:
	u2 = m.Env.PyObject_GetAttr(m, l0, jB)
	a = m.M
	ao = u2
	goto d8
d9:
	u6 = m.Env.PyObject_GetAttr(m, ao, jD)
	a = m.M
	U = u6
	goto ea
eb:
	jH = 0
	jI = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	if jI < jH {
		c = jH
		d = eR
		goto a
	}
	jJ = jI
	goto ec
O:
	c6 = 0
	E = l2
	F = dn
	G = c6
	H = jU
	I = jS
	J = c6
	K = c6
	L = c6
	N = c6
	goto c
l:
	q9 = *(*int32)(unsafe.Add(a, uint32(bX)+92))
	d5 = *(*int32)(unsafe.Add(a, uint32(q9)))
	*(*int32)(unsafe.Add(a, uint32(q9))) = bY
	if d5 == 0 {
		goto P
	}
	ra = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < ra {
		goto P
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = rb
	if rb != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
P:
	if av == 0 {
		goto Q
	}
	rc = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < rc {
		goto Q
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = rd
	if rd != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
Q:
	re = 0
	if aw == re {
		goto R
	}
	rf = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < rf {
		goto R
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = rg
	if rg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
R:
	d6 = 0
	E = l2
	F = re
	G = au
	H = c5
	I = n
	J = d6
	K = d6
	L = d6
	N = d6
	goto c
o:
	c3 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bu
	if bt == bu {
		goto S
	}
	qC = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < qC {
		goto S
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = qD
	if qD != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
S:
	if br == 0 {
		goto T
	}
	qE = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < qE {
		goto T
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = qF
	if qF != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
T:
	if bs == 0 {
		goto U
	}
	qG = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < qG {
		goto U
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = qH
	if qH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
U:
	if bq == 0 {
		goto V
	}
	qI = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < qI {
		goto V
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = qJ
	if qJ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
V:
	if bp == 0 {
		goto W
	}
	qK = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < qK {
		goto W
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = qL
	if qL != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
W:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if d0 == 0 {
		goto X
	}
	qM = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < qM {
		goto X
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = qN
	if qN != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
X:
	qO = *(*int32)(unsafe.Add(a, uint32(c3)+92))
	ax = *(*int32)(unsafe.Add(a, uint32(qO)))
	z5 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(qO))) = z5
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gI
	if ax == gI {
		goto ek
	}
	z6 = m.G5
	if ax != z6 {
		goto el
	}
ek:
	if ax == 0 {
		goto Y
	}
	qP = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < qP {
		goto Y
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = qQ
	if qQ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
Y:
	qT = 0
	cd = qT
	gL = gI
	ce = qT
em:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gL
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cd
	Fn11293(m, c3, b+144, b+140, b+136)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	qU = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < qU {
		goto bm
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = qV
	if qV != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
bm:
	qW = *(*int32)(unsafe.Add(a, uint32(c3)+92))
	d1 = *(*int32)(unsafe.Add(a, uint32(qW)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = gL
	if d1 == 0 {
		goto Z
	}
	qX = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < qX {
		goto Z
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = qY
	if qY != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
Z:
	if ce == 0 {
		goto aa
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < qZ {
		goto aa
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = q0
	if q0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aa:
	if cd == 0 {
		goto ab
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < q1 {
		goto ab
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = q2
	if q2 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
ab:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+136))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if d3 == 0 {
		goto bn
	}
	z7 = *(*int32)(unsafe.Add(a, uint32(d3)+20))
	if z7 == cf {
		goto bn
	}
	z8 = m.Env.PyException_SetTraceback(m, d3, cf)
	a = m.M
bn:
	d4 = *(*int32)(unsafe.Add(a, uint32(c3)+88))
	*(*int32)(unsafe.Add(a, uint32(c3)+88)) = d3
	if d4 == 0 {
		goto ac
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < q3 {
		goto ac
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = q4
	if q4 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
ac:
	if d2 == 0 {
		goto ad
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < q5 {
		goto ad
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = q6
	if q6 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
ad:
	if cf == 0 {
		goto ae
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < q7 {
		goto ae
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = q8
	if q8 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
ae:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cg
	c5 = 394
	goto l
bo:
	dZ = 0
	bp = qB
	bq = dZ
	br = dZ
	bs = dZ
	bt = dZ
	goto o
af:
	qB = 0
	goto bo
bp:
	qA = 0
	bp = qy
	bq = qz
	br = qA
	bs = qA
	bt = Q
	goto o
bq:
	qx = 0
	qy = qx
	qz = qx
	goto bp
ag:
	qy = 0
	qz = gH
	goto bp
b:
	E = p
	F = q
	G = w
	H = r
	I = x
	J = s
	K = t
	L = u
	N = v
	goto c
p:
	qf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = qf
	zY = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(zY)+uint32(_consts[298])))
	zZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qh = *(*int32)(unsafe.Add(a, uint32(zZ)+72))
	if qh == qf {
		goto en
	}
	z0 = m.T0[qh].(func(*base.Module, int32, int32) int32)(m, l0, qg)
	a = m.M
	ag = z0
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ag
	qi = 428
	if ag == 0 {
		p = b5
		q = b6
		r = qi
		s = b7
		t = b8
		u = b9
		v = ca
		w = cb
		x = cc
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ag
	qj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < qj {
		qk = ag
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = qj + 1
	z2 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	qk = z2
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = qk
	z3 = m.G1
	z4 = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[299])))
	ql = 0
	c2 = m.Env.PyObject_VectorcallMethod(m, z4, b+160, int32(-2147483646), ql)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c2
	dY = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if dY == ql {
		goto ah
	}
	qm = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < qm {
		goto ah
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = qn
	if qn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	qo = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < qo {
		goto br
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = qp
	if qp != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
br:
	qq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = qq
	if c2 == qq {
		p = b5
		q = b6
		r = qi
		s = b7
		t = b8
		u = b9
		v = ca
		w = cb
		x = cc
		goto b
	}
	qr = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < qr {
		goto bs
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = qs
	if qs != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	qt = m.G5
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	if 1073741823 < qu {
		qw = qt
		goto eq
	}
	qv = m.G5
	*(*int32)(unsafe.Add(a, uint32(qv))) = qu + 1
	qw = qv
eq:
	gT = qw
	gU = b5
	c8 = b6
	c9 = cb
	da = cc
	db = b7
	dc = b8
	dd = b9
	de = ca
	goto cZ
ed:
	if dk == 0 {
		goto er
	}
	zV = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, l0, dj)
	a = m.M
	bo = zV
es:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bo
	qb = 426
	if bo == 0 {
		bw = qb
		goto g
	}
	qc = 0
	zX = m.Env.PyObject_SetItem(m, bo, l1, l2)
	a = m.M
	if zX < qc {
		c = qc
		d = qb
		goto a
	}
	qd = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < qd {
		goto bt
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = qe
	if qe != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bt:
	b4 = 0
	b5 = l2
	b6 = 0
	b7 = b4
	b8 = b4
	b9 = b4
	ca = b4
	cb = b4
	cc = b4
	goto p
ee:
	ve = m.Env.PyObject_GetAttr(m, l0, dj)
	a = m.M
	C = ve
	goto ef
eg:
	vj = *(*int32)(unsafe.Add(a, uint32(C)+4))
	vk = m.G9
	if vj != vk {
		goto et
	}
	vl = *(*int32)(unsafe.Add(a, uint32(C)))
	if vl != 1 {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = C
	aY = C
j:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dn
	vn = m.Env.PyDict_SetItem(m, aY, l1, l2)
	a = m.M
	if vn < dn {
		c = dn
		d = ct
		goto a
	}
	vo = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[300])))
	jS = *(*int32)(unsafe.Add(a, uint32(b)+204))
	vp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(vp)+72))
	if jT == 0 {
		goto ev
	}
	vq = m.T0[jT].(func(*base.Module, int32, int32) int32)(m, l0, jR)
	a = m.M
	V = vq
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = V
	jU = 390
	if V == 0 {
		goto O
	}
	jV = *(*int32)(unsafe.Add(a, uint32(V)+4))
	vs = m.G28
	if jV == vs {
		goto ex
	}
	vt = m.G29
	if jV != vt {
		goto ey
	}
ex:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = V
	jW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jW {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = jW + 1
ez:
	jX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = jX
	eU = jX
eA:
	jZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jZ {
		goto bu
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = j0
	if j0 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bu:
	aZ = b + 164
	j1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j1
	o = j1
	n = jS
q:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if eU != 0 {
		goto eB
	}
	vv = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	vw = m.G28
	j2 = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	do = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if vv != vw {
		goto eC
	}
	if j2 <= do {
		goto r
	}
	vx = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(vx+do<<2)))
	j3 = *(*int32)(unsafe.Add(a, uint32(eV)))
	if j3 < 1073741824 {
		j5 = j3
		eX = eV
		goto bv
	}
	dp = eV
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dp
	vy = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = vy + 1
	au = dp
eD:
	if o == 0 {
		goto ai
	}
	or = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < or {
		goto ai
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = os
	if os != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	bX = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	yQ = *(*int32)(unsafe.Add(a, uint32(bX)+92))
	f9 = yQ
eE:
	bg = *(*int32)(unsafe.Add(a, uint32(f9)))
	if bg == 0 {
		goto eF
	}
	yR = m.G5
	if bg != yR {
		goto eG
	}
eF:
	ot = *(*int32)(unsafe.Add(a, uint32(f9)+4))
	if ot != 0 {
		f9 = ot
		goto eE
	}
	ga = 0
	bY = ga
	av = ga
	aw = ga
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	ow = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ow {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = ow + 1
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = au
	yT = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(yT)+uint32(_consts[285])))
	yU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oy = *(*int32)(unsafe.Add(a, uint32(yU)+72))
	if oy == 0 {
		goto eJ
	}
	yV = m.T0[oy].(func(*base.Module, int32, int32) int32)(m, l0, ox)
	a = m.M
	bZ = yV
eK:
	if bZ == 0 {
		goto eL
	}
	gc = *(*int32)(unsafe.Add(a, uint32(b)+196))
	yX = *(*int32)(unsafe.Add(a, uint32(gc)+4))
	yY = m.G27
	if yX == yY {
		goto eM
	}
	yZ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	dP = -2147483646
	aJ = yZ
	dQ = aZ
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aJ
	y0 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	oD = 0
	b1 = Fn11107(m, y0, dQ, dP, oD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b1
	if aJ == oD {
		goto ak
	}
	oE = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < oE {
		goto ak
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = oF
	if oF != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	oG = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < oG {
		goto bx
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = oH
	if oH != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	gh = *(*int32)(unsafe.Add(a, uint32(b)+196))
	oI = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < oI {
		goto by
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = oJ
	if oJ != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	if b1 != 0 {
		goto eN
	}
	oK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = oK
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = oK
s:
	o0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = o0
	dT = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if dT == o0 {
		goto al
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < o1 {
		goto al
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = o2
	if o2 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
al:
	o3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = o3
	o4 = *(*int32)(unsafe.Add(a, uint32(bX)+88))
	y1 = m.G17
	dU = 392
	if o4 == o3 {
		c5 = dU
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(o4)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(y1)))
	if bh == aK {
		goto f
	}
	y2 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	o5 = *(*int32)(unsafe.Add(a, uint32(y2)+84))
	if o5&67108864 == 0 {
		goto eO
	}
	y3 = Fn11303(m, bh, aK)
	a = m.M
	gl = y3
bz:
	if gl != 0 {
		goto f
	}
bA:
	zb = m.G10
	pa = *(*int32)(unsafe.Add(a, uint32(bX)+88))
	if pa == 0 {
		c5 = dU
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(pa)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(zb)))
	if bi == aL {
		goto f
	}
	zc = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	pb = *(*int32)(unsafe.Add(a, uint32(zc)+84))
	if pb&67108864 == 0 {
		goto eP
	}
	zd = Fn11303(m, bi, aL)
	a = m.M
	gq = zd
bB:
	if gq != 0 {
		goto f
	}
bC:
	zl = m.G55
	pg = *(*int32)(unsafe.Add(a, uint32(bX)+88))
	if pg == 0 {
		c5 = dU
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(pg)+4))
	af = *(*int32)(unsafe.Add(a, uint32(zl)))
	if aM == af {
		goto f
	}
	zm = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ph = *(*int32)(unsafe.Add(a, uint32(zm)+84))
	if ph&67108864 == 0 {
		goto eQ
	}
	zn = Fn11303(m, aM, af)
	a = m.M
	gv = zn
bD:
	if gv == 0 {
		c5 = dU
		goto l
	}
f:
	po = m.G1
	Fn11121(m, po+95225, 392, po+2982)
	a = m.M
	Fn11293(m, bX, b+204, b+196, b+152)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(b)+196))
	pp = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < pp {
		cV = gw
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(gw))) = pp + 1
	zu = *(*int32)(unsafe.Add(a, uint32(b)+196))
	cV = zu
eR:
	pq = m.G1
	zv = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[277])))
	gx = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[301])))
	zw = *(*int32)(unsafe.Add(a, uint32(gx)+12))
	cW = m.Env.X_PyDict_GetItem_KnownHash(m, zv, gx, zw)
	a = m.M
	if cW == 0 {
		goto eS
	}
	pr = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < pr {
		Q = cW
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = pr + 1
	Q = cW
bE:
	pu = m.G1
	zA = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[277])))
	gy = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[302])))
	zB = *(*int32)(unsafe.Add(a, uint32(gy)+12))
	cX = m.Env.X_PyDict_GetItem_KnownHash(m, zA, gy, zB)
	a = m.M
	if cX == 0 {
		goto eT
	}
	pv = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < pv {
		X = cX
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = pv + 1
	X = cX
bF:
	py = m.G1
	zF = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[277])))
	gz = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[303])))
	zG = *(*int32)(unsafe.Add(a, uint32(gz)+12))
	cY = m.Env.X_PyDict_GetItem_KnownHash(m, zF, gz, zG)
	a = m.M
	if cY == 0 {
		goto eU
	}
	pz = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < pz {
		bj = cY
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = pz + 1
	bj = cY
bG:
	zK = *(*int32)(unsafe.Add(a, uint32(X)+4))
	zL = m.G27
	if zK == zL {
		goto eV
	}
	b2 = X
	pG = -2147483647
	bk = 0
	pH = aZ
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bk
	zM = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(zM)+uint32(_consts[304])))
	if bl == 0 {
		pR = bj
		pS = b2
		pT = bk
		goto eX
	}
	pI = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < pI {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = pI + 1
eY:
	gC = m.Env.PyObject_Vectorcall(m, b2, pH, pG, bl)
	a = m.M
	if bk == 0 {
		goto am
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < pJ {
		goto am
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = pK
	if pK != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
am:
	pL = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < pL {
		goto bH
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = pM
	if pM != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bH:
	pN = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < pN {
		goto bI
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = pO
	if pO != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bI:
	pP = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < pP {
		goto bJ
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = pQ
	if pQ != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
bJ:
	if gC != 0 {
		goto eZ
	}
	gD = 0
	pR = gD
	pS = gD
	pT = gD
eX:
	bp = pR
	bq = pS
	br = 0
	bs = pT
	bt = Q
	goto o
et:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = C
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dm
	vm = m.G9
	cv = Fn11107(m, vm, b+164, -2147483647, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cv
	if cv == dm {
		c = dm
		d = ct
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+200))
	jP = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < jP {
		aY = cv
		goto j
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = jQ
	if jQ != 0 {
		aY = cv
		goto j
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
	aY = cv
	goto j
eu:
	cu = m.Env.PyDict_Copy(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cu
	if cu == 0 {
		c = dl
		d = ct
		goto a
	}
	jN = *(*int32)(unsafe.Add(a, uint32(C)))
	if !(jN <= 1073741823) {
		aY = cu
		goto j
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jO
	if jO != 0 {
		aY = cu
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	aY = cu
	goto j
ev:
	vr = m.Env.PyObject_GetAttr(m, l0, jR)
	a = m.M
	V = vr
	goto ew
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = -1
	eT = m.Env.PyObject_GetIter(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eT
	if eT == 0 {
		goto O
	}
	vu = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(vu)+112))
	if jY == 0 {
		goto O
	}
	eU = jY
	goto eA
eL:
	oU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = oU
	dR = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if dR == oU {
		goto an
	}
	oV = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < oV {
		goto an
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = oW
	if oW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
an:
	oX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = oX
	dS = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if dS == oX {
		goto s
	}
	oY = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < oY {
		goto s
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = oZ
	if oZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
	goto s
bK:
	dO = 0
	E = l2
	F = op
	G = o
	H = oq
	I = n
	J = dO
	K = dO
	L = dO
	N = dO
	goto c
bL:
	op = 0
	oq = oo
	goto bK
r:
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	j7 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < j7 {
		goto bM
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = j8
	if j8 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
bM:
	j9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = j9
	vC = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[284])))
	vD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kb = *(*int32)(unsafe.Add(a, uint32(vD)+72))
	if kb == j9 {
		goto e0
	}
	vE = m.T0[kb].(func(*base.Module, int32, int32) int32)(m, l0, ka)
	a = m.M
	a0 = vE
e1:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a0
	kc = 396
	if a0 == 0 {
		oo = kc
		goto bL
	}
	kd = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kd {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = kd + 1
e2:
	vG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = vG
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a0
	e0 = 0
	vH = m.G1
	vI = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[305])))
	vJ = m.Env.PyObject_VectorcallMethod(m, vI, b+160, int32(-2147483645), e0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = vJ
	Fn11087(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	ke = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < ke {
		goto bN
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = kf
	if kf != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
bN:
	kg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = kg
	e = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if e == kg {
		op = e0
		oq = kc
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	vK = m.G22
	if e == vK {
		goto bO
	}
	vL = m.G21
	if e == vL {
		goto bO
	}
	vM = m.G5
	if e != vM {
		goto e3
	}
bO:
	vN = m.G22
	kj = base.B2i32(e == vN)
e4:
	if kj != 0 {
		goto e5
	}
	kk = 0
	h = l2
	i = kk
	j = kk
e6:
	f = m.Env.PyList_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f
	if f != 0 {
		goto e7
	}
	mb = 0
	E = h
	F = mb
	G = o
	H = 411
	I = n
	J = mb
	K = e
	L = i
	N = j
	goto c
eB:
	eY = m.T0[eU].(func(*base.Module, int32) int32)(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eY
	if eY != 0 {
		au = eY
		goto eD
	}
	j6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j6 == 0 {
		goto r
	}
	vz = m.G18
	vA = *(*int32)(unsafe.Add(a, uint32(vz)))
	vB = Fn11145(m, j6, vA)
	a = m.M
	if vB == 0 {
		oo = jU
		goto bL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
bv:
	*(*int32)(unsafe.Add(a, uint32(eX))) = j5 + 1
	dp = eX
	goto bw
eC:
	if j2 <= do {
		goto r
	}
	eW = *(*int32)(unsafe.Add(a, uint32(cw+do<<2+16)))
	j4 = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < j4 {
		dp = eW
		goto bw
	}
	j5 = j4
	eX = eW
	goto bv
e0:
	vF = m.Env.PyObject_GetAttr(m, l0, ka)
	a = m.M
	a0 = vF
	goto e1
d:
	f8 = 0
	E = l2
	F = ad
	G = o
	H = ae
	I = n
	J = f8
	K = e
	L = f8
	N = f8
	goto c
e3:
	kh = 0
	ki = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if kh <= ki {
		kj = ki
		goto e4
	}
	ad = kh
	ae = 397
	goto d
e:
	on = 0
	E = l2
	F = ac
	G = o
	H = 405
	I = n
	J = on
	K = e
	L = on
	N = dv
	goto c
h:
	E = a5
	F = be
	G = o
	H = bf
	I = n
	J = 0
	K = e
	L = aa
	N = dv
	goto c
ao:
	E = h
	F = D
	G = A
	H = f7
	I = g
	J = f
	K = e
	L = i
	N = j
	goto c
ap:
	dN = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aI
	Fn11087(m, f3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aI
	Fn11087(m, aI)
	a = m.M
	Fn11087(m, f5)
	a = m.M
	Fn11087(m, f6)
	a = m.M
	Fn11087(m, f4)
	a = m.M
	Fn11306(m, dN, b+136, b+140, b+144)
	a = m.M
	Fn11293(m, dN, b+124, b+128, b+132)
	a = m.M
	ok = 418
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ok
	ol = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ol {
		goto bP
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = om
	if om != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bP:
	yK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	yL = *(*int32)(unsafe.Add(a, uint32(b)+140))
	yM = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn11307(m, dN, yK, yL, yM)
	a = m.M
	yN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	yO = *(*int32)(unsafe.Add(a, uint32(b)+128))
	yP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn11146(m, dN, yN, yO, yP)
	a = m.M
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bW
	Fn11307(m, aG, cS, cR, cT)
	a = m.M
	f7 = ok
	goto ao
e8:
	be = ma
	bf = 409
	goto h
e5:
	vO = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[306])))
	vP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	km = *(*int32)(unsafe.Add(a, uint32(vP)+72))
	if km == 0 {
		goto e9
	}
	vQ = m.T0[km].(func(*base.Module, int32, int32) int32)(m, e, kl)
	a = m.M
	bJ = vQ
fa:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bJ
	e2 = 0
	e3 = 402
	if bJ == e2 {
		ad = e2
		ae = e3
		goto d
	}
	vS = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[289])))
	vT = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	ko = *(*int32)(unsafe.Add(a, uint32(vT)+72))
	if ko == 0 {
		goto fb
	}
	vU = m.T0[ko].(func(*base.Module, int32, int32) int32)(m, bJ, kn)
	a = m.M
	e4 = vU
fc:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e4
	if e4 == 0 {
		ad = e2
		ae = e3
		goto d
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	kp = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < kp {
		goto bQ
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = kq
	if kq != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	vW = m.G22
	bK = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if vW == bK {
		goto bR
	}
	vX = m.G21
	if bK == vX {
		goto bR
	}
	vY = m.G5
	if bK != vY {
		goto fd
	}
bR:
	vZ = m.G22
	dq = bK
	kt = base.B2i32(bK != vZ)
fe:
	ku = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < ku {
		goto bS
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = kv
	if kv != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
bS:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e6
	if kt == e6 {
		goto ff
	}
	kw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = kw
	v1 = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[307])))
	v2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(v2)+72))
	if ky == kw {
		goto fg
	}
	v3 = m.T0[ky].(func(*base.Module, int32, int32) int32)(m, e, kx)
	a = m.M
	z = v3
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = z
	dr = 0
	cx = 403
	if z == dr {
		ad = dr
		ae = cx
		goto d
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	v5 = m.G26
	if e7 != v5 {
		goto fi
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < e8 {
		kA = e8
		goto fj
	}
	kz = e8 + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = kz
	kA = kz
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = z
	e9 = kA
	a1 = z
fk:
	if 1073741823 < e9 {
		goto bT
	}
	kB = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = kB
	if kB != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bT:
	kC = m.G1
	wi = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = wi
	wj = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = wj
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a1
	wk = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	kD = wk + 57
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = kD
	kE = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	kF = kE<<25>>31 + int32(uint32(kE)>>2)&7
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kF
	bL = Fn11274(m, b+160, 3, kD, kF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bL
	if bL == 0 {
		ad = dr
		ae = cx
		goto d
	}
	kG = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kG {
		goto bU
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = kH
	if kH != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bU:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ds
	wl = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = wl
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bL
	wm = m.G10
	wn = *(*int32)(unsafe.Add(a, uint32(wm)))
	wo = Fn11107(m, wn, b+120, -2147483647, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = wo
	wp = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn11087(m, wp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ds
	kI = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < kI {
		goto bV
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = kJ
	if kJ != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bV:
	kK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if kL == kK {
		ad = ds
		ae = cx
		goto d
	}
	dt = 0
	Fn11156(m, kL, dt, dt, dt)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(b)+196))
	kM = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < kM {
		goto bW
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = kN
	if kN != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	ad = dt
	ae = cx
	goto d
e9:
	vR = m.Env.PyObject_GetAttr(m, e, kl)
	a = m.M
	bJ = vR
	goto fa
fb:
	vV = m.Env.PyObject_GetAttr(m, bJ, kn)
	a = m.M
	e4 = vV
	goto fc
fd:
	kr = 0
	ks = m.Env.PyObject_IsTrue(m, bK)
	a = m.M
	if ks < kr {
		ad = kr
		ae = e3
		goto d
	}
	v0 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	dq = v0
	kt = base.B2i32(ks == 0)
	goto fe
ff:
	kO = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = kO
	kP = 0
	if kO == kP {
		a3 = e6
		a4 = kP
		goto k
	}
	kQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = kQ
	wq = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[297])))
	wr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kS = *(*int32)(unsafe.Add(a, uint32(wr)+72))
	if kS == kQ {
		goto fl
	}
	ws = m.T0[kS].(func(*base.Module, int32, int32) int32)(m, l0, kR)
	a = m.M
	cz = ws
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cz
	kT = 0
	if cz != 0 {
		goto fn
	}
	a3 = kT
	a4 = 0
k:
	Fn11087(m, a4)
	a = m.M
	Fn11087(m, a3)
	a = m.M
	ad = 0
	ae = 404
	goto d
fg:
	v4 = m.Env.PyObject_GetAttr(m, e, kx)
	a = m.M
	z = v4
	goto fh
fi:
	v6 = m.G24
	if e7 != v6 {
		goto fo
	}
	v7 = m.G24
	v8 = *(*int32)(unsafe.Add(a, uint32(v7)+44))
	v9 = m.T0[v8].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	cy = v9
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cy
	if cy == 0 {
		ad = dr
		ae = cx
		goto d
	}
	wh = *(*int32)(unsafe.Add(a, uint32(z)))
	e9 = wh
	a1 = cy
	goto fk
fo:
	wa = m.G25
	if e7 == wa {
		wb = m.G25
		wc = *(*int32)(unsafe.Add(a, uint32(wb)+44))
		wd = m.T0[wc].(func(*base.Module, int32) int32)(m, z)
		a = m.M
		cy = wd
		goto bX
	}
	we = m.G1
	wf = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[292])))
	wg = m.Env.PyObject_Format(m, z, wf)
	a = m.M
	cy = wg
	goto bX
fp:
	k4 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < k4 {
		goto bY
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = k5
	if k5 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bY:
	Fn11087(m, aC)
	a = m.M
	Fn11087(m, aB)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e
	k6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k6 {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k6 + 1
fq:
	wF = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[285])))
	wG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k8 = *(*int32)(unsafe.Add(a, uint32(wG)+72))
	if k8 == 0 {
		goto fr
	}
	wH = m.T0[k8].(func(*base.Module, int32, int32) int32)(m, l0, k7)
	a = m.M
	dw = wH
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dw
	dx = 0
	if dw == dx {
		ac = dx
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e
	wJ = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aD
	if aD == 0 {
		ac = dx
		goto e
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < k9 {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = k9 + 1
ft:
	wK = m.G1
	wL = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[310])))
	wM = m.Env.PyObject_VectorcallMethod(m, wL, b+160, int32(-2147483645), aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = wM
	Fn11087(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	fc = *(*int32)(unsafe.Add(a, uint32(b)+200))
	la = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < la {
		goto bZ
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = lb
	if lb != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	lc = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < lc {
		goto b0
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ld
	if ld != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
b0:
	le = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = le
	ap = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if ap == le {
		ac = dx
		goto e
	}
	lf = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	wN = m.G29
	if lf == wN {
		goto fu
	}
	wO = m.G28
	if lf != wO {
		goto fv
	}
	lg = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if lg != 2 {
		cC = lg
		goto b1
	}
	lh = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(lh)))
	li = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < li {
		lj = lh
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = li + 1
	wP = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	lj = wP
fw:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dy
	fd = *(*int32)(unsafe.Add(a, uint32(lj)+4))
	lk = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < lk {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(fd))) = lk + 1
fx:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fd
	cE = dy
b2:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+196))
	lq = *(*int32)(unsafe.Add(a, uint32(fg)))
	if lq <= 1073741823 {
		goto fy
	}
	cF = b + 196
	a5 = cE
t:
	*(*int32)(unsafe.Add(a, uint32(cF))) = 0
	lI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < lI {
		goto b3
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = lJ
	if lJ != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
b3:
	lK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = lK
	aa = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = lK
	w4 = m.G22
	if aa == w4 {
		goto b4
	}
	w5 = m.G21
	if aa == w5 {
		goto b4
	}
	w6 = m.G5
	if aa != w6 {
		goto fz
	}
b4:
	w7 = m.G22
	lN = base.B2i32(aa == w7)
fA:
	if lN == 0 {
		goto fB
	}
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cG
	w8 = m.G1
	w9 = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[301])))
	aq = Fn11106(m, w9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aq
	cH = 407
	if aq == cG {
		be = cG
		bf = cH
		goto h
	}
	a6 = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a6
	if a6 == 0 {
		be = cG
		bf = cH
		goto h
	}
	lO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < lO {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = lO + 1
fC:
	xa = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	*(*int32)(unsafe.Add(a, uint32(xa))) = aa
	xb = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[285])))
	xc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lQ = *(*int32)(unsafe.Add(a, uint32(xc)+72))
	if lQ == 0 {
		goto fD
	}
	xd = m.T0[lQ].(func(*base.Module, int32, int32) int32)(m, l0, lP)
	a = m.M
	a7 = xd
fE:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a7
	if a7 == 0 {
		be = cG
		bf = cH
		goto h
	}
	xf = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	xg = m.G27
	if xf == xg {
		goto fF
	}
	a8 = aq
	dz = -2147483646
	dA = aZ
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a7
	xh = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = xh
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a6
	lV = 0
	xi = Fn11107(m, a8, dA, dz, lV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = xi
	xj = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn11087(m, xj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = lV
	lW = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < lW {
		goto b5
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = lX
	if lX != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	lY = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < lY {
		goto b6
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = lZ
	if lZ != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
b6:
	l3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l3
	l4 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < l4 {
		goto b7
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = l5
	if l5 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
b7:
	l6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l6
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if l7 == l6 {
		be = l3
		bf = cH
		goto h
	}
	dB = 0
	Fn11156(m, l7, dB, dB, dB)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(b)+196))
	l8 = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < l8 {
		goto b8
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = l9
	if l9 != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	be = dB
	bf = cH
	goto h
fl:
	wt = m.Env.PyObject_GetAttr(m, l0, kR)
	a = m.M
	cz = wt
	goto fm
fn:
	wu = m.G5
	if cz == wu {
		kU = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = kU + 19817
		wv = m.G4
		ww = *(*int32)(unsafe.Add(a, uint32(wv)))
		wx = m.Env.PyErr_Format(m, ww, kU+122409, b+48)
		a = m.M
		a3 = kT
		a4 = 0
		goto k
	}
	du = 0
	wy = m.G1
	wz = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[311])))
	a2 = Fn11267(m, cz, du, wz, b+116, b+148)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a2
	if a2 == du {
		a3 = du
		a4 = du
		goto k
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b)+200))
	kV = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < kV {
		goto b9
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = kW
	if kW != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
b9:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cA
	Fn11087(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a2
	wA = *(*int32)(unsafe.Add(a, uint32(b)+148))
	wB = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aB = cA
	aC = cA
ca:
	wC = Fn11264(m, a2, wB, b+156, b+204, b+200, wA)
	a = m.M
	switch wC + 1 {
	case 0:
		a3 = aB
		a4 = aC
		goto k
	case 1:
		goto fp
	default:
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if aC == 0 {
		goto ar
	}
	kX = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kX {
		goto ar
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kY
	if kY != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ar:
	kZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = kZ
	cB = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if aB == kZ {
		goto as
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < k0 {
		goto as
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = k1
	if k1 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
as:
	k2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = k2
	k3 = Fn11269(m, bM, l1)
	a = m.M
	if k2 <= k3 {
		goto fG
	}
	a3 = cB
	a4 = bM
	goto k
fH:
	a3 = cB
	a4 = bM
	goto k
fG:
	if k3 == 0 {
		aB = cB
		aC = bM
		goto ca
	}
	wD = *(*int32)(unsafe.Add(a, uint32(b)+196))
	wE = m.Env.PyDict_SetItem(m, wD, bM, cB)
	a = m.M
	if wE == 0 {
		aB = cB
		aC = bM
		goto ca
	}
	goto fH
fr:
	wI = m.Env.PyObject_GetAttr(m, l0, k7)
	a = m.M
	dw = wI
	goto fs
cb:
	m.Env.X_Py_Dealloc(m, lG)
	a = m.M
	cF = lF
	a5 = lH
	goto t
fy:
	lD = lq + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = lD
	lE = b + 196
	if lD != 0 {
		cF = lE
		a5 = cE
		goto t
	}
	lF = lE
	lG = fg
	lH = cE
	goto cb
fv:
	O = m.Env.PyObject_GetIter(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = O
	if O != 0 {
		goto fI
	}
	ac = 0
	goto e
fJ:
	cD = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cD
	lo = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < lo {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = lo + 1
fK:
	ff = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ff
	lp = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < lp {
		cE = cD
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(ff))) = lp + 1
	cE = cD
	goto b2
b1:
	if cC < 3 {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	wQ = m.G1
	wR = m.G17
	wS = *(*int32)(unsafe.Add(a, uint32(wR)))
	wT = m.Env.PyErr_Format(m, wS, wQ+122329, b+64)
	a = m.M
	ac = 0
	goto e
fu:
	ll = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if ll == 2 {
		goto fJ
	}
	cC = ll
	goto b1
fL:
	fe = 0
	if cC < fe {
		ac = fe
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cC
	lm = m.G1
	if cC == 1 {
		goto fM
	}
	ln = 27185
fN:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lm + ln
	wU = m.G17
	wV = *(*int32)(unsafe.Add(a, uint32(wU)))
	wW = m.Env.PyErr_Format(m, wV, lm+52540, b+80)
	a = m.M
	ac = fe
	goto e
fM:
	ln = 122704
	goto fN
fI:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+196))
	lr = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < lr {
		goto cc
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = ls
	if ls != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
cc:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fi
	wX = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(wX)+112))
	bN = m.T0[fj].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bN
	if bN == fi {
		lu = fi
		goto fO
	}
	lt = m.T0[fj].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = lt
	if lt != 0 {
		goto fP
	}
	lu = 1
fO:
	lv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < lv {
		goto cd
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = lw
	if lw != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
cd:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fk
	wY = Fn11275(m)
	a = m.M
	if wY != 0 {
		ac = fk
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lu
	lx = m.G1
	if bN != 0 {
		goto fQ
	}
	ly = 27185
fR:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lx + ly
	wZ = m.G17
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)))
	w1 = m.Env.PyErr_Format(m, w0, lx+52540, b+96)
	a = m.M
	ac = fk
	goto e
fP:
	lz = 0
	w2 = m.T0[fj].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	w3 = Fn11276(m, w2, 2)
	a = m.M
	if w3 < lz {
		ac = lz
		goto e
	}
	lA = *(*int32)(unsafe.Add(a, uint32(O)))
	if lA <= 1073741823 {
		goto fS
	}
	cF = b + 152
	a5 = bN
	goto t
fQ:
	ly = 122704
	goto fR
fS:
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = lB
	lC = b + 152
	if lB == 0 {
		lF = lC
		lG = O
		lH = bN
		goto cb
	}
	cF = lC
	a5 = bN
	goto t
fz:
	lL = 0
	lM = m.Env.PyObject_IsTrue(m, aa)
	a = m.M
	if lL <= lM {
		lN = lM
		goto fA
	}
	be = lL
	bf = 406
	goto h
fB:
	ma = 0
	xk = m.Env.PyObject_SetItem(m, n, l1, a5)
	a = m.M
	if xk < ma {
		goto e8
	}
	h = a5
	i = aa
	j = dv
	goto e6
fD:
	xe = m.Env.PyObject_GetAttr(m, l0, lP)
	a = m.M
	a7 = xe
	goto fE
fF:
	fl = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fl
	bO = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	lR = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < lR {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = lR + 1
fT:
	lS = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < lS {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = lS + 1
fU:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bO
	fm = 3
	fn = b + 160
	lT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < lT {
		a8 = bO
		dz = fm
		dA = fn
		goto aq
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = lU
	if lU != 0 {
		a8 = bO
		dz = fm
		dA = fn
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	a8 = bO
	dz = fm
	dA = fn
	goto aq
e7:
	mc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = mc
	xl = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[312])))
	xm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	me = *(*int32)(unsafe.Add(a, uint32(xm)+72))
	if me == mc {
		goto fV
	}
	xn = m.T0[me].(func(*base.Module, int32, int32) int32)(m, l0, md)
	a = m.M
	aE = xn
fW:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aE
	dC = 0
	W = 412
	if aE == dC {
		E = h
		F = dC
		G = o
		H = W
		I = n
		J = f
		K = e
		L = i
		N = j
		goto c
	}
	mf = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	xp = m.G28
	if mf == xp {
		goto fX
	}
	xq = m.G29
	if mf != xq {
		goto fY
	}
fX:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aE
	mg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < mg {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = mg + 1
fZ:
	mh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = mh
	fq = mh
f0:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+196))
	mj = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < mj {
		goto ce
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = mk
	if mk != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
ce:
	ml = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ml
	mm = o
	g = n
	mn = ml
f1:
	mo = mm
	mp = mn
f2:
	k = mp
	l = mo
f3:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if fq != 0 {
		goto f4
	}
	xs = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	xt = m.G28
	mq = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if xs != xt {
		goto f5
	}
	if mq <= cI {
		goto u
	}
	xu = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(xu+cI<<2)))
	mr = *(*int32)(unsafe.Add(a, uint32(fs)))
	if mr < 1073741824 {
		fu = fs
		mt = mr
		goto cf
	}
	dD = fs
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cI + 1
	as = dD
f6:
	mZ = *(*int32)(unsafe.Add(a, uint32(as)+4))
	xR = m.G29
	if mZ == xR {
		goto f7
	}
	xS = m.G28
	if mZ != xS {
		goto f8
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if m0 != 2 {
		cN = m0
		goto ch
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(m1)))
	m2 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < m2 {
		m3 = m1
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = m2 + 1
	xT = *(*int32)(unsafe.Add(a, uint32(as)+12))
	m3 = xT
f9:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dJ
	fH = *(*int32)(unsafe.Add(a, uint32(m3)+4))
	m4 = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < m4 {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(fH))) = m4 + 1
ga:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fH
	cP = dJ
ci:
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+196))
	na = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if na <= 1073741823 {
		goto gb
	}
	cQ = b + 196
	D = cP
v:
	nt = 0
	*(*int32)(unsafe.Add(a, uint32(cQ))) = nt
	if k == nt {
		goto at
	}
	nu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < nu {
		goto at
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = nv
	if nv != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
at:
	nw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = nw
	A = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if l == nw {
		goto au
	}
	nx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < nx {
		goto au
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ny
	if ny != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	ya = m.G22
	if D == ya {
		goto cj
	}
	yb = m.G21
	if D == yb {
		goto cj
	}
	yc = m.G5
	if D != yc {
		goto gc
	}
cj:
	yd = m.G22
	nA = base.B2i32(D == yd)
gd:
	if nA == 0 {
		goto ge
	}
	ye = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ye != 0 {
		k = D
		l = A
		goto f3
	}
ge:
	aG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	yf = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	fP = yf
gf:
	ba = *(*int32)(unsafe.Add(a, uint32(fP)))
	if ba == 0 {
		goto gg
	}
	yg = m.G5
	if ba != yg {
		goto gh
	}
gg:
	nB = *(*int32)(unsafe.Add(a, uint32(fP)+4))
	if nB != 0 {
		fP = nB
		goto gf
	}
	fQ = 0
	cR = fQ
	cS = fQ
	cT = fQ
gi:
	nE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < nE {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = nE + 1
gj:
	yi = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(yi)+uint32(_consts[285])))
	yj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nG = *(*int32)(unsafe.Add(a, uint32(yj)+72))
	if nG == 0 {
		goto gk
	}
	yk = m.T0[nG].(func(*base.Module, int32, int32) int32)(m, l0, nF)
	a = m.M
	fS = yk
gl:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fS
	if fS == 0 {
		nV = A
		goto ck
	}
	ym = *(*int32)(unsafe.Add(a, uint32(A)+4))
	yn = m.G27
	if ym == yn {
		goto gm
	}
	aH = 0
	bb = A
	dK = aZ
	dL = -2147483646
av:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g
	yo = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = yo
	nL = 0
	yp = Fn11107(m, bb, dK, dL, nL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = yp
	if aH == nL {
		goto aw
	}
	nM = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < nM {
		goto aw
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = nN
	if nN != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	fV = *(*int32)(unsafe.Add(a, uint32(b)+200))
	nO = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < nO {
		goto cl
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = nP
	if nP != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	nQ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < nQ {
		goto cm
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = nR
	if nR != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
cm:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fW
	nS = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if nS == fW {
		nV = fW
		goto ck
	}
	nT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < nT {
		goto cn
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = nU
	if nU != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	Fn11087(m, cS)
	a = m.M
	Fn11087(m, cR)
	a = m.M
	Fn11087(m, cT)
	a = m.M
	mm = A
	g = nS
	mn = D
	goto f1
fV:
	xo = m.Env.PyObject_GetAttr(m, l0, md)
	a = m.M
	aE = xo
	goto fW
fY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = -1
	fp = m.Env.PyObject_GetIter(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fp
	if fp == 0 {
		E = h
		F = dC
		G = o
		H = W
		I = n
		J = f
		K = e
		L = i
		N = j
		goto c
	}
	xr = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	mi = *(*int32)(unsafe.Add(a, uint32(xr)+112))
	if mi == 0 {
		E = h
		F = dC
		G = o
		H = W
		I = n
		J = f
		K = e
		L = i
		N = j
		goto c
	}
	fq = mi
	goto f0
u:
	mv = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < mv {
		goto co
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = mw
	if mw != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
co:
	mx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = mx
	xy = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if xy == mx {
		goto gn
	}
	my = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = my
	xz = m.G1
	xA = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[301])))
	ar = Fn11106(m, xA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ar
	dE = 420
	if ar == my {
		p = h
		q = k
		r = dE
		s = f
		t = e
		u = i
		v = j
		w = l
		x = g
		goto b
	}
	xB = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[285])))
	xC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mA = *(*int32)(unsafe.Add(a, uint32(xC)+72))
	if mA == 0 {
		goto gp
	}
	xD = m.T0[mA].(func(*base.Module, int32, int32) int32)(m, l0, mz)
	a = m.M
	fw = xD
gq:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fw
	if fw == 0 {
		p = h
		q = k
		r = dE
		s = f
		t = e
		u = i
		v = j
		w = l
		x = g
		goto b
	}
	xF = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	xG = m.G27
	if xF == xG {
		goto gr
	}
	a9 = ar
	dF = -2147483646
	dG = aZ
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	xH = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = xH
	xI = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = xI
	mF = 0
	bQ = Fn11107(m, a9, dG, dF, mF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bQ
	xJ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn11087(m, xJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mF
	fA = *(*int32)(unsafe.Add(a, uint32(b)+196))
	mG = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < mG {
		goto cp
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = mH
	if mH != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	mI = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < mI {
		goto cq
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = mJ
	if mJ != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
cq:
	mK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mK
	if bQ == mK {
		p = h
		q = k
		r = dE
		s = f
		t = e
		u = i
		v = j
		w = l
		x = g
		goto b
	}
	fB = 0
	Fn11156(m, bQ, fB, fB, fB)
	a = m.M
	mL = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < mL {
		goto cr
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = mM
	if mM != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	p = h
	q = k
	r = dE
	s = f
	t = e
	u = i
	v = j
	w = l
	x = g
	goto b
f4:
	fv = m.T0[fq].(func(*base.Module, int32) int32)(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fv
	if fv != 0 {
		as = fv
		goto f6
	}
	mu = m.Env.PyErr_Occurred(m)
	a = m.M
	if mu == 0 {
		goto u
	}
	xv = m.G18
	xw = *(*int32)(unsafe.Add(a, uint32(xv)))
	xx = Fn11145(m, mu, xw)
	a = m.M
	if xx == 0 {
		p = h
		q = k
		r = W
		s = f
		t = e
		u = i
		v = j
		w = l
		x = g
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
cf:
	*(*int32)(unsafe.Add(a, uint32(fu))) = mt + 1
	dD = fu
	goto cg
f5:
	if mq <= cI {
		goto u
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aF+cI<<2+16)))
	ms = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < ms {
		dD = ft
		goto cg
	}
	fu = ft
	mt = ms
	goto cf
gn:
	mN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mN
	xK = m.G1
	xL = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[279])))
	cJ = Fn11106(m, xL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cJ
	mO = 424
	if cJ == mN {
		p = h
		q = k
		r = mO
		s = f
		t = e
		u = i
		v = j
		w = l
		x = g
		goto b
	}
	xM = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	xN = m.G27
	if xM != xN {
		cL = 0
		dH = -2147483645
		dI = b + 160 | 4
		goto ay
	}
	fC = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	mP = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < mP {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = mP + 1
gs:
	mQ = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < mQ {
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(fC))) = mQ + 1
gt:
	fD = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fC
	fE = 4
	fF = b + 160
	mR = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < mR {
		cL = cK
		dH = fE
		dI = fF
		goto ay
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = mS
	if mS != 0 {
		cL = cK
		dH = fE
		dI = fF
		goto ay
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
	cL = cK
	dH = fE
	dI = fF
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g
	xO = m.G1
	xP = *(*int32)(unsafe.Add(a, uint32(xO)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = xP
	xQ = *(*int32)(unsafe.Add(a, uint32(b)+196))
	mT = 0
	cM = Fn11107(m, xQ, dI, dH, mT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cM
	Fn11087(m, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mT
	fG = *(*int32)(unsafe.Add(a, uint32(b)+196))
	mU = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < mU {
		goto cs
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = mV
	if mV != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
cs:
	mW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = mW
	if cM == mW {
		p = h
		q = k
		r = mO
		s = f
		t = e
		u = i
		v = j
		w = l
		x = g
		goto b
	}
	mX = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < mX {
		b5 = h
		b6 = k
		b7 = f
		b8 = e
		b9 = i
		ca = j
		cb = l
		cc = g
		goto p
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = mY
	if mY != 0 {
		b5 = h
		b6 = k
		b7 = f
		b8 = e
		b9 = i
		ca = j
		cb = l
		cc = g
		goto p
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
	b5 = h
	b6 = k
	b7 = f
	b8 = e
	b9 = i
	ca = j
	cb = l
	cc = g
	goto p
gp:
	xE = m.Env.PyObject_GetAttr(m, l0, mz)
	a = m.M
	fw = xE
	goto gq
gr:
	fx = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fx
	bP = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	mB = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < mB {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(fx))) = mB + 1
gu:
	mC = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < mC {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = mC + 1
gv:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bP
	fy = 3
	fz = b + 160
	mD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < mD {
		a9 = bP
		dF = fy
		dG = fz
		goto ax
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = mE
	if mE != 0 {
		a9 = bP
		dF = fy
		dG = fz
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	a9 = bP
	dF = fy
	dG = fz
	goto ax
ct:
	m.Env.X_Py_Dealloc(m, nr)
	a = m.M
	cQ = nq
	D = ns
	goto v
gb:
	no = na + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = no
	np = b + 196
	if no != 0 {
		cQ = np
		D = cP
		goto v
	}
	nq = np
	nr = fJ
	ns = cP
	goto ct
f8:
	nb = m.Env.PyObject_GetIter(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = nb
	if nb == 0 {
		p = h
		q = k
		r = W
		s = f
		t = e
		u = i
		v = j
		w = l
		x = g
		goto b
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+196))
	nc = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < nc {
		goto cu
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = nd
	if nd != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
cu:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fL
	ne = *(*int32)(unsafe.Add(a, uint32(b)+200))
	x1 = *(*int32)(unsafe.Add(a, uint32(ne)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(x1)+112))
	bR = m.T0[fM].(func(*base.Module, int32) int32)(m, ne)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bR
	if bR == fL {
		ng = fL
		goto gw
	}
	x2 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	nf = m.T0[fM].(func(*base.Module, int32) int32)(m, x2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = nf
	if nf != 0 {
		goto gx
	}
	ng = 1
gw:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+200))
	nh = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < nh {
		goto cv
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = ni
	if ni != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	x3 = Fn11275(m)
	a = m.M
	if x3 != 0 {
		p = h
		q = k
		r = W
		s = f
		t = e
		u = i
		v = j
		w = l
		x = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ng
	nj = m.G1
	if bR != 0 {
		goto gy
	}
	nk = 27185
gz:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = nj + nk
	x4 = m.G17
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)))
	x6 = m.Env.PyErr_Format(m, x5, nj+52540, b+32)
	a = m.M
	p = h
	q = k
	r = W
	s = f
	t = e
	u = i
	v = j
	w = l
	x = g
	goto b
gA:
	cO = *(*int32)(unsafe.Add(a, uint32(as)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cO
	m8 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < m8 {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = m8 + 1
gB:
	fI = *(*int32)(unsafe.Add(a, uint32(as)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fI
	m9 = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < m9 {
		cP = cO
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(fI))) = m9 + 1
	cP = cO
	goto ci
ch:
	if cN < 3 {
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	xU = m.G1
	xV = m.G17
	xW = *(*int32)(unsafe.Add(a, uint32(xV)))
	xX = m.Env.PyErr_Format(m, xW, xU+122329, b)
	a = m.M
	p = h
	q = k
	r = W
	s = f
	t = e
	u = i
	v = j
	w = l
	x = g
	goto b
f7:
	m5 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if m5 == 2 {
		goto gA
	}
	cN = m5
	goto ch
gC:
	if cN < 0 {
		p = h
		q = k
		r = W
		s = f
		t = e
		u = i
		v = j
		w = l
		x = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cN
	m6 = m.G1
	if cN == 1 {
		goto gD
	}
	m7 = 27185
gE:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = m6 + m7
	xY = m.G17
	xZ = *(*int32)(unsafe.Add(a, uint32(xY)))
	x0 = m.Env.PyErr_Format(m, xZ, m6+52540, b+16)
	a = m.M
	p = h
	q = k
	r = W
	s = f
	t = e
	u = i
	v = j
	w = l
	x = g
	goto b
gD:
	m7 = 122704
	goto gE
gx:
	x7 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	x8 = m.T0[fM].(func(*base.Module, int32) int32)(m, x7)
	a = m.M
	x9 = Fn11276(m, x8, 2)
	a = m.M
	if x9 < 0 {
		p = h
		q = k
		r = W
		s = f
		t = e
		u = i
		v = j
		w = l
		x = g
		goto b
	}
	fO = *(*int32)(unsafe.Add(a, uint32(b)+200))
	nl = *(*int32)(unsafe.Add(a, uint32(fO)))
	if nl <= 1073741823 {
		goto gF
	}
	cQ = b + 200
	D = bR
	goto v
gy:
	nk = 122704
	goto gz
gF:
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = nm
	nn = b + 200
	if nm == 0 {
		nq = nn
		nr = fO
		ns = bR
		goto ct
	}
	cQ = nn
	D = bR
	goto v
gc:
	nz = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if 0 <= nz {
		nA = nz
		goto gd
	}
	f7 = 413
	goto ao
gh:
	nC = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < nC {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = nC + 1
gG:
	fR = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	nD = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < nD {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(fR))) = nD + 1
gH:
	yh = m.Env.PyException_GetTraceback(m, ba)
	a = m.M
	cR = ba
	cS = fR
	cT = yh
	goto gi
gk:
	yl = m.Env.PyObject_GetAttr(m, l0, nF)
	a = m.M
	fS = yl
	goto gl
ck:
	P = 0
	Fn11087(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = P
	Fn11087(m, P)
	a = m.M
	Fn11087(m, P)
	a = m.M
	Fn11087(m, P)
	a = m.M
	Fn11087(m, P)
	a = m.M
	Fn11087(m, P)
	a = m.M
	Fn11087(m, P)
	a = m.M
	Fn11087(m, P)
	a = m.M
	yq = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn11087(m, yq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = P
	yr = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn11087(m, yr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = P
	Fn11087(m, nV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = P
	ys = m.G17
	yt = *(*int32)(unsafe.Add(a, uint32(ys)))
	yu = Fn11305(m, aG, yt)
	a = m.M
	if yu != 0 {
		goto cw
	}
	yv = m.G10
	yw = *(*int32)(unsafe.Add(a, uint32(yv)))
	yx = Fn11305(m, aG, yw)
	a = m.M
	if yx != 0 {
		goto cw
	}
	yy = m.G55
	yz = *(*int32)(unsafe.Add(a, uint32(yy)))
	nW = Fn11305(m, aG, yz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = base.B2i32(nW != 0)
	if nW != 0 {
		goto cx
	}
	Fn11307(m, aG, cS, cR, cT)
	a = m.M
	f7 = 416
	goto ao
gm:
	bS = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(A)+8))
	nH = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < nH {
		goto gI
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = nH + 1
gI:
	nI = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < nI {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = nI + 1
gJ:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bT
	fT = 3
	fU = b + 160
	nJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < nJ {
		aH = bS
		bb = bT
		dK = fU
		dL = fT
		goto av
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = nK
	if nK != 0 {
		aH = bS
		bb = bT
		dK = fU
		dL = fT
		goto av
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	aH = bS
	bb = bT
	dK = fU
	dL = fT
	goto av
cx:
	nX = m.G1
	Fn11121(m, nX+95225, 416, nX+2982)
	a = m.M
	Fn11293(m, aG, b+196, b+192, b+200)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+192))
	nY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < nY {
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = nY + 1
gK:
	yA = m.G1
	yB = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[302])))
	at = Fn11106(m, yB)
	a = m.M
	if at != 0 {
		goto gL
	}
	of = 0
gM:
	f1 = 0
	f3 = of
	f4 = f1
	f5 = f1
	f6 = f1
	goto ap
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 1
	goto cx
gN:
	og = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < og {
		goto cy
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = oh
	if oh != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	oi = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < oi {
		goto cz
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = oj
	if oj != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cz:
	yI = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn11087(m, yI)
	a = m.M
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f2
	Fn11087(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = f2
	yJ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn11087(m, yJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f2
	Fn11307(m, aG, cS, cR, cT)
	a = m.M
	mo = A
	mp = D
	goto f2
gL:
	yC = m.G1
	yD = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[303])))
	bU = Fn11106(m, yD)
	a = m.M
	if bU == 0 {
		fX = 0
		f3 = fX
		f4 = fX
		f5 = fX
		f6 = at
		goto ap
	}
	yE = *(*int32)(unsafe.Add(a, uint32(at)+4))
	yF = m.G27
	if yE == yF {
		goto gO
	}
	n3 = -2147483647
	dM = 0
	bV = at
	n4 = aZ
gP:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dM
	yG = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[304])))
	if bc == 0 {
		oc = bU
		od = dM
		oe = bV
		goto gQ
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < n5 {
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = n5 + 1
gR:
	bd = m.Env.PyObject_Vectorcall(m, bV, n4, n3, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bd
	Fn11087(m, dM)
	a = m.M
	n6 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < n6 {
		goto cA
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = n7
	if n7 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
cA:
	n8 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < n8 {
		goto cB
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = n9
	if n9 != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
cB:
	oa = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < oa {
		goto cC
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = ob
	if ob != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
cC:
	if bd != 0 {
		goto gS
	}
	f0 = 0
	oc = f0
	od = f0
	oe = f0
gQ:
	f3 = 0
	f4 = oc
	f5 = od
	f6 = oe
	goto ap
gO:
	fY = *(*int32)(unsafe.Add(a, uint32(at)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(at)+12))
	nZ = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < nZ {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = nZ + 1
gT:
	n0 = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < n0 {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(fY))) = n0 + 1
gU:
	n1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < n1 {
		goto cD
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = n2
	if n2 != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
cD:
	n3 = 2
	dM = fZ
	bV = fY
	n4 = b + 160
	goto gP
gS:
	yH = Fn11312(m, f, bd)
	a = m.M
	if yH != -1 {
		goto gN
	}
	of = bd
	goto gM
eG:
	ou = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ou {
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = ou + 1
gV:
	gb = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	ov = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < ov {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(gb))) = ov + 1
gW:
	yS = m.Env.PyException_GetTraceback(m, bg)
	a = m.M
	bY = bg
	av = gb
	aw = yS
	goto eH
eJ:
	yW = m.Env.PyObject_GetAttr(m, l0, ox)
	a = m.M
	bZ = yW
	goto eK
eM:
	b0 = *(*int32)(unsafe.Add(a, uint32(gc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b0
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+8))
	oz = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < oz {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = oz + 1
gX:
	oA = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < oA {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(gd))) = oA + 1
gY:
	ge = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gd
	gf = 3
	gg = b + 160
	oB = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < oB {
		dP = gf
		aJ = b0
		dQ = gg
		goto aj
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = oC
	if oC != 0 {
		dP = gf
		aJ = b0
		dQ = gg
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
	dP = gf
	aJ = b0
	dQ = gg
	goto aj
eN:
	oL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < oL {
		goto cE
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = oM
	if oM != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
cE:
	oN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = oN
	if av == oN {
		goto az
	}
	oO = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < oO {
		goto az
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = oP
	if oP != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
az:
	if bY == 0 {
		goto aA
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < oQ {
		goto aA
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = oR
	if oR != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aA:
	if aw == 0 {
		o = au
		n = b1
		goto q
	}
	oS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < oS {
		o = au
		n = b1
		goto q
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = oT
	if oT != 0 {
		o = au
		n = b1
		goto q
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	o = au
	n = b1
	goto q
eO:
	y4 = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	y5 = *(*int32)(unsafe.Add(a, uint32(y4)+84))
	if -1 < y5 {
		goto w
	}
	if -1 < o5 {
		goto w
	}
	y6 = *(*int32)(unsafe.Add(a, uint32(bh)+84))
	if y6&1073741824 == 0 {
		goto w
	}
	y7 = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+87)))
	if y7&64 == 0 {
		goto w
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bh)+172))
	if gi == 0 {
		goto gZ
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(gi)+8))
	if o6 < 1 {
		goto bA
	}
	o7 = o6
	gj = gi + 16
g0:
	y8 = *(*int32)(unsafe.Add(a, uint32(gj)))
	if y8 == aK {
		goto f
	}
	o8 = o7 + -1
	if o8 == 0 {
		goto bA
	}
	o7 = o8
	gj = gj + 4
	goto g0
w:
	za = m.Env.PyErr_GivenExceptionMatches(m, bh, aK)
	a = m.M
	gl = za
	goto bz
gZ:
	gk = bh
g1:
	if gk == 0 {
		goto g2
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(gk)+128))
	if o9 != aK {
		gk = o9
		goto g1
	}
	goto f
g2:
	y9 = m.G15
	gl = base.B2i32(aK == y9)
	goto bz
eP:
	ze = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	zf = *(*int32)(unsafe.Add(a, uint32(ze)+84))
	if -1 < zf {
		goto x
	}
	if -1 < pb {
		goto x
	}
	zg = *(*int32)(unsafe.Add(a, uint32(bi)+84))
	if zg&1073741824 == 0 {
		goto x
	}
	zh = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+87)))
	if zh&64 == 0 {
		goto x
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bi)+172))
	if gm == 0 {
		goto g3
	}
	pc = *(*int32)(unsafe.Add(a, uint32(gm)+8))
	if pc < 1 {
		goto bC
	}
	pd = pc
	gn = gm + 16
g4:
	zi = *(*int32)(unsafe.Add(a, uint32(gn)))
	if zi == aL {
		goto f
	}
	pe = pd + -1
	if pe == 0 {
		goto bC
	}
	pd = pe
	gn = gn + 4
	goto g4
x:
	zk = m.Env.PyErr_GivenExceptionMatches(m, bi, aL)
	a = m.M
	gq = zk
	goto bB
g3:
	gp = bi
g5:
	if gp == 0 {
		goto g6
	}
	pf = *(*int32)(unsafe.Add(a, uint32(gp)+128))
	if pf != aL {
		gp = pf
		goto g5
	}
	goto f
g6:
	zj = m.G15
	gq = base.B2i32(aL == zj)
	goto bB
eQ:
	zo = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	zp = *(*int32)(unsafe.Add(a, uint32(zo)+84))
	if -1 < zp {
		goto y
	}
	if -1 < ph {
		goto y
	}
	zq = *(*int32)(unsafe.Add(a, uint32(aM)+84))
	if zq&1073741824 == 0 {
		goto y
	}
	zr = int32(*(*uint8)(unsafe.Add(a, uint32(af)+87)))
	if zr&64 == 0 {
		goto y
	}
	pi = 1
	if aM == af {
		cU = pi
		goto m
	}
	gr = *(*int32)(unsafe.Add(a, uint32(aM)+172))
	if gr == 0 {
		goto g7
	}
	pj = *(*int32)(unsafe.Add(a, uint32(gr)+8))
	if 1 <= pj {
		goto g8
	}
	pn = 0
g9:
	gv = pn
	goto bD
y:
	zt = m.Env.PyErr_GivenExceptionMatches(m, aM, af)
	a = m.M
	gv = zt
	goto bD
m:
	pn = cU
	goto g9
g7:
	gu = aM
ha:
	if gu == 0 {
		goto hb
	}
	pm = *(*int32)(unsafe.Add(a, uint32(gu)+128))
	if pm != af {
		gu = pm
		goto ha
	}
	cU = pi
	goto m
g8:
	gs = gr + 16
	gt = pj + -1
hc:
	pk = *(*int32)(unsafe.Add(a, uint32(gs)))
	pl = base.B2i32(pk == af)
	if pk == af {
		cU = pl
		goto m
	}
	if gt != 0 {
		gs = gs + 4
		gt = gt + -1
		goto hc
	}
	cU = pl
	goto m
hb:
	zs = m.G15
	cU = base.B2i32(af == zs)
	goto m
eS:
	ps = m.Env.PyErr_Occurred(m)
	a = m.M
	if ps == 0 {
		goto hd
	}
	zx = m.G13
	zy = *(*int32)(unsafe.Add(a, uint32(zx)))
	zz = m.Env.PyErr_GivenExceptionMatches(m, ps, zy)
	a = m.M
	if zz == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hd:
	pt = Fn11124(m, gx)
	a = m.M
	if pt == 0 {
		goto af
	}
	Q = pt
	goto bE
eT:
	pw = m.Env.PyErr_Occurred(m)
	a = m.M
	if pw == 0 {
		goto he
	}
	zC = m.G13
	zD = *(*int32)(unsafe.Add(a, uint32(zC)))
	zE = m.Env.PyErr_GivenExceptionMatches(m, pw, zD)
	a = m.M
	if zE == 0 {
		goto bq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
he:
	px = Fn11124(m, gy)
	a = m.M
	if px == 0 {
		goto bq
	}
	X = px
	goto bF
eU:
	pA = m.Env.PyErr_Occurred(m)
	a = m.M
	if pA == 0 {
		goto hf
	}
	zH = m.G13
	zI = *(*int32)(unsafe.Add(a, uint32(zH)))
	zJ = m.Env.PyErr_GivenExceptionMatches(m, pA, zI)
	a = m.M
	if zJ == 0 {
		gH = X
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hf:
	pB = Fn11124(m, gz)
	a = m.M
	if pB == 0 {
		gH = X
		goto ag
	}
	bj = pB
	goto bG
eV:
	gA = *(*int32)(unsafe.Add(a, uint32(X)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(X)+12))
	pC = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < pC {
		goto hg
	}
	*(*int32)(unsafe.Add(a, uint32(gB))) = pC + 1
hg:
	pD = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < pD {
		goto hh
	}
	*(*int32)(unsafe.Add(a, uint32(gA))) = pD + 1
hh:
	pE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < pE {
		goto cF
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = pF
	if pF != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
cF:
	b2 = gA
	pG = 2
	bk = gB
	pH = b + 160
	goto eW
eZ:
	bm = m.Env.PyList_New(m, int32(1))
	a = m.M
	if bm == 0 {
		gE = 0
		bp = gE
		bq = gE
		br = gC
		bs = gE
		bt = Q
		goto o
	}
	zN = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	*(*int32)(unsafe.Add(a, uint32(zN))) = gC
	zO = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[285])))
	zP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pV = *(*int32)(unsafe.Add(a, uint32(zP)+72))
	if pV == 0 {
		goto hi
	}
	zQ = m.T0[pV].(func(*base.Module, int32, int32) int32)(m, l0, pU)
	a = m.M
	b3 = zQ
hj:
	if b3 == 0 {
		gH = bm
		goto ag
	}
	zS = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	zT = m.G27
	if zS == zT {
		goto hk
	}
	aN = 0
	dV = -2147483646
	bn = Q
	dW = aZ
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aN
	p0 = 0
	zU = Fn11107(m, bn, dW, dV, p0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = zU
	if aN == p0 {
		goto aC
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < p1 {
		goto aC
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = p2
	if p2 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aC:
	p3 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < p3 {
		goto cG
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = p4
	if p4 != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
cG:
	p5 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < p5 {
		goto cH
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = p6
	if p6 != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
cH:
	p7 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < p7 {
		goto cI
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = p8
	if p8 != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
cI:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if c1 == 0 {
		goto af
	}
	dX = 0
	Fn11156(m, c1, dX, dX, dX)
	a = m.M
	p9 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < p9 {
		goto cJ
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = qa
	if qa != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	qB = dX
	goto bo
hi:
	zR = m.Env.PyObject_GetAttr(m, l0, pU)
	a = m.M
	b3 = zR
	goto hj
hk:
	cZ = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	pW = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < pW {
		goto hl
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = pW + 1
hl:
	pX = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < pX {
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = pX + 1
hm:
	gF = 3
	gG = b + 160
	pY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < pY {
		aN = c0
		dV = gF
		bn = cZ
		dW = gG
		goto aB
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = pZ
	if pZ != 0 {
		aN = c0
		dV = gF
		bn = cZ
		dW = gG
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	aN = c0
	dV = gF
	bn = cZ
	dW = gG
	goto aB
er:
	zW = m.Env.PyObject_GetAttr(m, l0, dj)
	a = m.M
	bo = zW
	goto es
en:
	z1 = m.Env.PyObject_GetAttr(m, l0, qg)
	a = m.M
	ag = z1
	goto eo
el:
	gJ = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	qR = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < qR {
		goto hn
	}
	*(*int32)(unsafe.Add(a, uint32(gJ))) = qR + 1
hn:
	c4 = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	if c4 != 0 {
		goto ho
	}
	gK = 0
cK:
	cd = gK
	gL = ax
	ce = gJ
	goto em
ho:
	qS = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < qS {
		gK = c4
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = qS + 1
	gK = c4
	goto cK
cW:
	gM = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(d7)+8))
	rh = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < rh {
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(gM))) = rh + 1
hp:
	ri = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < ri {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(gN))) = ri + 1
hq:
	gO = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gN
	gP = 4
	gQ = b + 160
	rj = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < rj {
		d8 = gQ
		d9 = gP
		goto z
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = rk
	if rk != 0 {
		d8 = gQ
		d9 = gP
		goto z
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
	d8 = gQ
	d9 = gP
	goto z
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	eg = gR
	eh = l2
	goto c0
}
