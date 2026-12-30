//go:build !arm64 && !amd64

package p15

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p14"
	"unsafe"
)

func Fn709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Ni, b, sB, sC, sD, Nj, sE, Nk, Nl, sF, sG, sH, sI, sJ, Nm, nb int32
	var Nn, gX, sK, sL, No, Np, Nq, sM, bx, Nr, Ns, nc, nd, sN, sO, sP int32
	var sQ, sR, gY, eV, sS, d, sT, sU, sV, sW, sX, sY, sZ, Nt, Nu, s0 int32
	var Nv, s1, Nw, ne, Nx, gZ, s2, s3, Ny, Nz, NA, NB, NC, s4, by, ND int32
	var NE, nf, ng, s5, s6, s7, s8, g0, eW, s9, ta, tb, tc, td, te, tf int32
	var tg, NF, NG, th, NH, ti, NI, c, tj, NJ, NK, nh, i, tk, tl, NL int32
	var NM, NN, NO, tm, tn, to, tp, tq, O, NP, NQ, NR, NS, tr, ts, tt int32
	var NT, NU, NV, NW, tu, tv, NX, tw, NY, tx, NZ, N0, cE, ty, N1, N2 int32
	var tz, tA, tB, tC, ni, N3, N4, bi, N5, N6, N7, N8, tD, tE, tF, tG int32
	var tH, tI, nj, N9, Oa, bj, Ob, Oc, Od, Oe, tJ, tK, Of, Og, Oh, Oi int32
	var tL, tM, tN, tO, Oj, Ok, g1, P, tP, Ol, Om, nk, tQ, tR, tS, tT int32
	var tU, tV, tW, tX, nl, On, Oo, tY, tZ, t0, e, aE, Op, Oq, Or, Os int32
	var t1, t2, t3, Ot, t4, Ou, t5, Ov, Ow, cF, nm, Ox, Oy, t6, t7, t8 int32
	var Oz, OA, bz, g2, OB, OC, nn, no, t9, ua, ub, uc, ud, np, ue, g3 int32
	var uf, OD, OE, ug, uh, ui, uj, uk, ul, OF, OG, eX, kn, nq, um, un int32
	var uo, g4, OH, OI, bk, OJ, OK, OL, OM, up, uq, G, ur, us, ut, ON int32
	var uu, OO, uv, OP, OQ, cG, nr, OR, OS, uw, ux, uy, OT, OU, eY, ko int32
	var ns, uz, uA, OV, OW, bA, g5, OX, OY, nt, nu, uB, uC, uD, uE, uF int32
	var nv, uG, g6, uH, OZ, O0, uI, uJ, uK, uL, uM, nw, Y, O1, O2, eZ int32
	var uN, uO, uP, uQ, uR, g7, O3, O4, bl, O5, O6, O7, O8, uS, uT, uU int32
	var nx, O9, Pa, f, uV, kp, Pb, Pc, bm, Pd, Pe, Pf, Pg, uW, uX, Z int32
	var uY, uZ, u0, Ph, u1, Pi, u2, Pj, Pk, cH, u3, Pl, Pm, cI, u4, u5 int32
	var u6, Pn, Po, e0, u7, u8, u9, va, vb, vc, vd, ve, Pp, Pq, bB, g8 int32
	var Pr, Ps, ny, nz, vf, vg, vh, vi, vj, nA, vk, g9, vl, Pt, Pu, vm int32
	var vn, vo, vp, vq, nB, ay, Pv, Pw, e1, vr, vs, vt, Px, vu, Py, vv int32
	var vw, vx, nC, Pz, PA, cJ, PB, vy, nD, PC, PD, e2, PE, vz, vA, vB int32
	var vC, vD, PF, vE, g, vF, vG, vH, vI, PG, PH, PI, bM, PJ, vJ, PK int32
	var vK, PL, PM, cK, PN, PO, PP, PQ, vL, e3, nE, vM, vN, vO, vP, PR int32
	var az, vQ, vR, vS, vT, PS, vU, PT, vV, PU, PV, aF, PW, PX, PY, vW int32
	var vX, PZ, vY, vZ, P0, nF, kq, v0, bN, v1, P1, v2, v3, P2, e4, v4 int32
	var v5, P3, v6, v7, P4, P5, P6, aL, P7, cL, ha, P8, v8, P9, v9, Qa int32
	var Qb, cM, wa, Qc, wb, wc, wd, we, wf, wg, wh, wi, aA, Qd, Qe, wj int32
	var Qf, hb, aa, wk, wl, Qg, Qh, nG, nH, wm, wn, wo, wp, nI, wq, wr int32
	var hc, Qi, Qj, kr, ws, wt, wu, wv, ww, wx, Qk, Ql, wy, Qm, wz, nJ int32
	var wA, ks, Qn, Qo, aG, Qp, nK, Qq, aM, Qr, Qs, wB, wC, Qt, wD, wE int32
	var Qu, nL, kt, wF, bO, wG, Qv, wH, wI, Qw, e5, wJ, wK, Qx, wL, wM int32
	var wN, T, wO, wP, Qy, Qz, QA, bn, QB, e6, QC, QD, wQ, QE, hd, ab int32
	var QF, QG, nM, nN, wR, wS, wT, wU, nO, wV, wW, he, QH, QI, ku, wX int32
	var wY, wZ, w0, w1, w2, QJ, QK, w3, QL, w4, w5, w6, QM, e7, e8, bo int32
	var QN, h, w7, QO, w8, QP, w9, QQ, QR, cN, QS, QT, QU, xa, QV, hf int32
	var ai, xb, xc, QW, QX, nP, Q, xd, xe, QY, QZ, xf, Q0, xg, Q1, Q2 int32
	var Q3, Q4, bp, Q5, xh, Q6, xi, Q7, Q8, cO, ac, Q9, xj, Ra, xk, Rb int32
	var Rc, e9, ad, Rd, Re, nQ, nR, xl, xm, xn, xo, nS, xp, xq, hg, Rf int32
	var Rg, nT, xr, xs, xt, xu, xv, xw, xx, xy, Rh, xz, xA, bC, Ri, xB int32
	var Rj, xC, Rk, Rl, x, Rm, Rn, Ro, xD, Rp, bP, xE, Rq, Rr, nU, nV int32
	var xF, xG, xH, xI, hh, nW, xJ, xK, w, xL, xM, xN, Rs, nX, Rt, xO int32
	var Ru, xP, Rv, Rw, A, Rx, xQ, Ry, xR, Rz, xS, RA, RB, C, RC, ae int32
	var RD, RE, xT, RF, bQ, nY, RG, RH, nZ, n0, xU, xV, xW, xX, hi, n1 int32
	var xY, xZ, y, x0, x1, x2, RI, n2, RJ, x3, RK, x4, RL, RM, bq, RN int32
	var x5, RO, x6, RP, x7, RQ, RR, F, RS, n3, RT, x8, RU, x9, RV, RW int32
	var cP, RX, ya, RY, RZ, yb, R0, hj, yc, yd, R1, kv, ye, yf, H, R2 int32
	var n4, yg, R3, R4, n5, R5, R6, R7, yh, n6, yi, n7, fa, fb, I, bD int32
	var R8, hk, kw, R9, Sa, n8, n9, yj, yk, yl, ym, oa, yn, yo, hl, U int32
	var yp, yq, yr, ys, yt, yu, Sb, yv, Sc, Sd, yw, yx, kx, yy, Se, yz int32
	var ob, yA, yB, hm, Sf, Sg, Sh, Si, Sj, oc, Sk, yC, yD, yE, Sl, Sm int32
	var Sn, So, ky, yF, od, yG, yH, oe, yI, hn, ho, yJ, yK, Sp, aH, yL int32
	var yM, yN, Sq, of, cQ, hp, yO, Sr, Ss, St, yP, yQ, yR, yS, yT, yU int32
	var R, z, Su, Sv, yV, Sw, yW, cR, yX, Sx, yY, yZ, Sy, fc, Sz, fd int32
	var y0, y1, SA, SB, y2, SC, fe, y3, y4, SD, SE, y5, ff, y6, y7, SF int32
	var SG, SH, fg, y8, y9, SI, br, za, zb, SJ, SK, SL, SM, zc, zd, SN int32
	var hq, ze, zf, zg, SO, SP, zh, SQ, og, zi, zj, SR, SS, ST, zk, SU int32
	var SV, SW, bE, SX, fh, kz, SY, SZ, zl, S0, zm, oh, zn, zo, zp, zq int32
	var zr, oi, fi, S1, S2, oj, ok, zs, zt, zu, zv, ol, zw, zx, hr, hs int32
	var zy, zz, zA, zB, zC, zD, S3, S4, zE, S5, zF, zG, S6, zH, kA, kB int32
	var kC, kD, kE, kF, zI, zJ, zK, S7, S8, zL, zM, S9, Ta, Tb, Tc, zN int32
	var om, zO, zP, zQ, zR, zS, zT, zU, zV, zW, zX, zY, zZ, z0, z1, z2 int32
	var z3, z4, z5, z6, ht, on, oo, op, kG, z7, z8, z9, Aa, Ab, Ac, Ad int32
	var Ae, kH, Af, Ag, oq, k, l, n, o, p, q, r, s, t, u, v int32
	var Ah, kI, Td, Te, bs, Tf, Tg, Th, Ti, Ai, Aj, hu, Ak, Al, Am, Tj int32
	var An, Tk, Ao, Tl, Tm, cS, Ap, Aq, Ar, cT, Tn, As, To, At, Tp, Tq int32
	var cU, Au, Av, Aw, Ax, Ay, Az, Tr, AA, Ts, AB, Tt, Tu, cV, AC, Tv int32
	var Tw, bR, AD, AE, AF, Tx, AG, Ty, AH, Tz, TA, cW, AI, AJ, AK, fj int32
	var AL, aN, AM, AN, AO, AP, TB, TC, aj, TD, AQ, TE, AR, TF, TG, aO int32
	var AS, TH, AT, TI, AU, TJ, TK, bS, or, AV, AW, AX, AY, AZ, A0, A1 int32
	var A2, A3, A4, A5, A6, A7, A8, A9, Ba, Bb, Bc, Bd, Be, TL, TM, fk int32
	var kJ, Bf, cX, os, Bg, Bh, Bi, Bj, TN, Bk, TO, Bl, TP, TQ, cY, Bm int32
	var Bn, kK, hv, ot, Bo, Bp, TR, TS, ou, ov, Bq, Br, Bs, Bt, ow, Bu int32
	var Bv, hw, Bw, Bx, By, Bz, BA, BB, BC, BD, BE, BF, BG, B, af, BH int32
	var ox, TT, TU, j, BI, kL, TV, TW, kM, BJ, BK, TX, TY, aI, BL, TZ int32
	var T1, BM, BN, BO, BP, BQ, kN, T2, BR, BS, T3, kO, oy, kP, kQ, BT int32
	var kR, hx, ak, bF, E, T4, T5, BU, T6, oz, BV, oA, BW, BX, oB, oC int32
	var BY, BZ, T7, T8, T9, oD, B0, B1, B2, Ua, Ub, D, B3, B4, B5, Uc int32
	var Ud, hy, B6, Ue, Uf, kS, B7, B8, B9, Ca, Ug, Cb, Uh, Cc, Ui, Uj int32
	var bT, Cd, Ce, Uk, Ul, fl, Cf, bt, Cg, Ch, Ci, Cj, Um, Un, Uo, Up int32
	var Ck, Cl, Cm, Cn, Co, Cp, Uq, Ur, hz, Us, Ut, kT, Cq, Cr, Cs, Ct int32
	var Uu, Cu, Uv, Cv, Uw, Ux, bU, Cw, Cx, Uy, Uz, fm, Cy, Cz, CA, bu int32
	var CB, CC, CD, CE, UA, UB, UC, UD, CF, CG, CH, CI, CJ, CK, UE, UF int32
	var fn, oE, UG, CL, UH, CM, UI, UJ, fo, kU, CN, UK, UL, kV, CO, CP int32
	var CQ, CR, CS, CT, UM, UN, cZ, CU, UO, UP, fp, UQ, UR, hA, oF, oG int32
	var US, UT, kW, kX, UU, UV, oH, oI, S, CV, hB, oJ, CW, aP, CX, UW int32
	var CY, UX, CZ, UY, UZ, c0, bv, kY, C0, C1, U0, U1, U2, U3, C2, C3 int32
	var C4, C5, C6, C7, C8, U4, U5, kZ, C9, Da, Db, Dc, Dd, De, Df, fq int32
	var k0, c1, U6, Dg, U7, Dh, U8, U9, c2, oK, Di, Va, Vb, Vc, Dj, Dk int32
	var oL, oM, oN, oO, oP, oQ, oR, Dl, k1, k2, k3, k4, k5, k6, k7, k8 int32
	var k9, la, lb, lc, ld, le, lf, lg, lh, oS, oT, Dm, Dn, Do, Dp, Dq int32
	var Dr, Ds, Dt, oU, oV, oW, oX, Du, Dv, Dw, Dx, Dy, fr, Dz, DA, DB int32
	var oY, oZ, o0, o1, o2, o3, o4, o5, o6, o7, o8, hC, hD, hE, hF, hG int32
	var hH, hI, hJ, hK, hL, hM, bG, DC, DD, Vd, Ve, li, DE, DF, DG, fs int32
	var DH, DI, DJ, DK, DL, DM, DN, DO, DP, DQ, DR, DS, DT, DU, DV, DW int32
	var bH, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, DX int32
	var DY, DZ, D0, D1, D2, D3, D4, D5, D6, D7, D8, D9, Ea, Eb, Ec, Ed int32
	var Ee, Ef, Eg, Eh, Ei, Ej, o9, pa, pb, pc, pd, pe, pf, pg, ph, pi int32
	var pj, pk, pl, pm, lj, lk, pn, po, pp, pq, pr, ps, pt, pu, pv, pw int32
	var px, py, pz, pA, Ek, El, pB, Em, En, Eo, Ep, Eq, aJ, Er, Es, Et int32
	var Eu, Ev, Ew, Ex, Ey, Ez, EA, EB, EC, ED, EE, EF, EG, EH, EI, EJ int32
	var pC, pD, pE, EK, EL, EM, EN, EO, EP, EQ, ER, ES, ET, EU, EV, EW int32
	var EX, EY, aB, EZ, E0, E1, E2, E3, E4, E5, pF, pG, pH, E6, E7, E8 int32
	var E9, Fa, Fb, aQ, Fc, Fd, Fe, Ff, Fg, Fh, Fi, Fj, Fk, Fl, Fm, Fn int32
	var Fo, Fp, Fq, Fr, Fs, Ft, Fu, Fv, Fw, Fx, Fy, Fz, FA, FB, FC, FD int32
	var FE, FF, FG, FH, FI, FJ, FK, pI, aC, FL, FM, FN, FO, FP, FQ, FR int32
	var FS, FT, FU, FV, FW, FX, FY, FZ, F0, F1, F2, F3, F4, F5, F6, F7 int32
	var F8, F9, V, fH, fI, fJ, Ga, Gb, Gc, Gd, Vf, Ge, Vg, Gf, Vh, Vi int32
	var c3, Gg, Vj, Vk, Gh, Gi, Gj, Vl, pJ, Gk, Vm, Gl, Vn, Gm, Vo, Vp int32
	var c4, Gn, Go, Gp, Gq, Vq, Gr, Vr, Gs, Vs, Vt, pK, Vu, Vv, Gt, Gu int32
	var Vw, Vx, L, Vy, Gv, Vz, Gw, VA, VB, c5, Gx, bw, Gy, Gz, VC, GA int32
	var VD, GB, VE, VF, c6, VG, VH, fK, N, GC, GD, GE, GF, GG, GH, VI int32
	var GI, VJ, GJ, VK, VL, c7, GK, VM, VN, fL, GL, GM, GN, GO, GP, VO int32
	var VP, hN, VQ, VR, GQ, ll, GR, GS, GT, GU, GV, VS, VT, hO, VU, VV int32
	var GW, lm, GX, GY, GZ, G2, G3, VW, VX, hP, pL, VY, VZ, pM, ln, G4 int32
	var G6, G7, G8, V0, G9, V1, Ha, V2, V3, c8, V4, V5, lo, Hb, Hc, Hd int32
	var He, Hf, Hg, aD, aR, V6, V7, aK, lp, hQ, bV, fM, ag, V8, V9, fN int32
	var W, Hh, Hi, Wa, Wb, hR, ah, Hj, Hk, Hl, Hm, Hn, Ho, Hp, Hq, Hr int32
	var Hs, Ht, Hu, Hv, Hw, Hx, Hy, Hz, HA, HB, HC, HD, HE, HF, pN, HG int32
	var HH, Wc, Wd, pO, pP, HI, HJ, HK, HL, hS, HM, pQ, HN, HO, HP, HQ int32
	var HR, HS, HT, HU, pR, al, HV, HW, HX, HY, HZ, am, H0, pS, pT, H1 int32
	var H2, H3, H4, J, fO, fP, an, H5, H6, H7, H8, H9, Ia, Ib, Ic, Id int32
	var Ie, If, Ig, Ih, Ii, Ij, Ik, Il, Im, In, Io, Ip, Iq, Ir, Is, It int32
	var Iu, Iv, Iw, Ix, Iy, Iz, IA, IB, IC, ID, IE, IF, IG, pU, IH, II int32
	var IJ, IK, IL, IM, IN, IO, IP, IQ, IR, IS, IT, IU, IV, fQ, IW, IX int32
	var IY, IZ, I0, I1, I2, I3, I4, I5, I6, I7, I8, I9, fR, Ja, Jb, Jc int32
	var Jd, Je, Jf, Jg, Jh, Ji, Jj, Jk, Jl, Jm, Jn, Jo, Jp, Jq, Jr, Js int32
	var Jt, Ju, Jv, Jw, Jx, Jy, Jz, JA, JB, JC, JD, JE, JF, JG, JH, JI int32
	var JJ, JK, JL, JM, JN, JO, JP, JQ, pV, pW, pX, pY, pZ, p0, p1, p2 int32
	var p3, p4, p5, p6, p7, p8, p9, qa, qb, qc, qd, qe, qf, qg, qh, JR int32
	var qi, bI, bJ, bK, bL, JS, fS, fT, fU, fV, fW, fX, ao, qj, qk, ql int32
	var qm, qn, qo, qp, qq, qr, qs, qt, qu, qv, qw, qx, qy, qz, qA, qB int32
	var qC, qD, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD int32
	var lE, lF, lG, lH, lI, lJ, lK, lL, JT, JU, JV, JW, JX, JY, JZ, J0 int32
	var J1, J2, J3, J4, J5, J6, J7, J8, J9, Ka, Kb, Kc, Kd, Ke, Kf, Kg int32
	var Kh, Ki, Kj, Kk, Kl, Km, Kn, Ko, Kp, Kq, Kr, Ks, Kt, Ku, Kv, Kw int32
	var Kx, Ky, Kz, KA, KB, KC, KD, lM, lN, lO, lP, lQ, lR, lS, lT, lU int32
	var lV, lW, lX, lY, lZ, l4, l5, l6, l7, l8, l9, ma, mb, mc, md, me int32
	var KE, hT, c9, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6 int32
	var h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, KF, KG, qE, qF int32
	var qG, qH, qI, qJ, qK, qL, qM, qN, qO, qP, qQ, qR, qS, qT, qU, qV int32
	var qW, qX, qY, qZ, q0, q1, q2, q3, q4, q5, q6, KH, KI, We, Wf, ik int32
	var KJ, KK, KL, K, KM, Wg, Wh, q7, KN, KO, KP, KQ, Wi, Wj, KR, mf int32
	var mg, mh, X, il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix int32
	var iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, KS, da, db, dc, dd int32
	var de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt int32
	var du, dv, dw, dx, dy, dz, dA, dB, dC, KT, KU, fY, fZ, f0, f1, f2 int32
	var f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi int32
	var gj, gk, gl, gm, gn, gp, gq, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck int32
	var cl, cm, cn, KV, KW, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT int32
	var iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9 int32
	var ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp int32
	var jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, KX, KY, dD, dE, dF int32
	var dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, dY, dZ, d0, d1, d2, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, KZ, K0, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD int32
	var gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, d3, d4, d5, d6 int32
	var d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em int32
	var en, eo, ep, eq, er, K1, K2, mi, mj, mk, ml, mm, mn, mo, mp, mq int32
	var mr, es, ms, mt, mu, mv, mw, mx, my, mz, mA, mB, mC, mD, mE, K3 int32
	var K4, K5, K6, K7, K8, K9, La, Lb, Lc, Ld, Le, Lf, Lg, Lh, Li, Lj int32
	var Lk, Ll, Lm, Ln, Lo, Lp, Lq, Lr, ap, aq, ar, Ls, jB, jC, jD, jE int32
	var as, at, au, av, aw, ax, q8, q9, ra, rb, rc, rd, re, mF, mG, mH int32
	var mI, mJ, mK, mL, mM, rf, rg, rh, ri, rj, rk, rl, rm, rn, Lt, Lu int32
	var Lv, Lw, Lx, Ly, Lz, LA, LB, LC, ro, rp, rq, rr, rs, rt, ru, rv int32
	var rw, rx, ry, rz, rA, rB, rC, rD, rE, rF, rG, rH, rI, rJ, rK, rL int32
	var rM, rN, rO, rP, rQ, rR, rS, rT, rU, rV, rW, rX, LD, LE, LF, LG int32
	var LH, LI, LJ, LK, LL, LM, LN, LO, LP, LQ, LR, LS, rY, rZ, r0, r1 int32
	var r2, r3, r4, r5, r6, r7, r8, r9, sa, sb, sc, sd, LT, LU, LV, LW int32
	var LX, LY, LZ, L0, L2, L4, L6, Ma, Mb, Mc, Md, Me, Mf, Mg, Mh, Mi int32
	var Mj, Mk, Ml, Mm, Mn, Mo, Mp, Mq, Mr, Ms, Mt, Mu, Mv, Mw, Mx, My int32
	var Mz, MA, mN, mO, mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0 int32
	var m1, m2, m3, m4, m5, m6, MB, se, sf, sg, sh, si, sj, sk, sl, sm int32
	var sn, so, sp, sq, sr, ss, st, su, sv, sw, sx, sy, sz, sA, MC, jF int32
	var jG, jH, jI, jJ, gQ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU int32
	var jV, jW, jX, jY, jZ, j0, Wk, j1, j2, j3, j4, j5, j6, m7, j7, j8 int32
	var j9, m8, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, MD int32
	var et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI int32
	var eJ, eK, eL, eM, eN, eO, ME, MF, gR, gS, gT, gU, gV, co, cp, cq int32
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, MG, MH, MI int32
	var MJ, MK, ML, MM, MN, MO, MP, MQ, MR, MS, MT, MU, MV, MW, MX, MY int32
	var MZ, M0, M1, M2, M3, M4, M5, M6, M7, M8, M9, Na, Nb, eP, eQ, eR int32
	var eS, eT, Nc, Nd, eU, gW, m9, na, Ne, Nf, Ng, Nh int32
	_, _, _ = Si, Sn, Tb
	Ni = m.G0
	b = Ni - 80
	m.G0 = b
	sB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < sB {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = sB + 1
ev:
	sC = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < sC {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = sC + 1
ew:
	sD = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < sD {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = sD + 1
ex:
	Nj = m.G5
	if l2 == Nj {
		goto ey
	}
	sE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < sE {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = sE + 1
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	Nk = m.G1
	Nl = *(*int32)(unsafe.Add(a, uint32(Nk)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	sF = 0
	sG = m.Env.PyObject_VectorcallMethod(m, Nl, b+48, int32(-2147483644), sF)
	a = m.M
	sH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < sH {
		goto aM
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = sI
	if sI != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aM:
	if sG == 0 {
		goto eA
	}
	eP = l0
	eQ = l1
	eR = l3
	eS = b
	eT = sG
q:
	Nc = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < Nc {
		eU = eQ
		gW = eR
		m9 = eS
		na = eT
		goto L
	}
	Nd = Nc + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = Nd
	if Nd != 0 {
		eU = eQ
		gW = eR
		m9 = eS
		na = eT
		goto L
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
	eU = eQ
	gW = eR
	m9 = eS
	na = eT
L:
	if eU == 0 {
		goto M
	}
	Ne = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < Ne {
		goto M
	}
	Nf = Ne + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = Nf
	if Nf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
M:
	Ng = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < Ng {
		goto aN
	}
	Nh = Ng + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = Nh
	if Nh != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
aN:
	m.G0 = m9 + 80
	return na
g:
	if cp == 0 {
		goto N
	}
	MG = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < MG {
		goto N
	}
	MH = MG + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = MH
	if MH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
N:
	if co == 0 {
		goto O
	}
	MI = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < MI {
		goto O
	}
	MJ = MI + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = MJ
	if MJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
O:
	if cq == 0 {
		goto P
	}
	MK = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < MK {
		goto P
	}
	ML = MK + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = ML
	if ML != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
P:
	if cr == 0 {
		goto Q
	}
	MM = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < MM {
		goto Q
	}
	MN = MM + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = MN
	if MN != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
Q:
	if cs == 0 {
		goto R
	}
	MO = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < MO {
		goto R
	}
	MP = MO + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = MP
	if MP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
R:
	if ct == 0 {
		goto S
	}
	MQ = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < MQ {
		goto S
	}
	MR = MQ + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = MR
	if MR != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
S:
	if cu == 0 {
		goto T
	}
	MS = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < MS {
		goto T
	}
	MT = MS + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = MT
	if MT != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
T:
	if cv == 0 {
		goto U
	}
	MU = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < MU {
		goto U
	}
	MV = MU + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = MV
	if MV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
U:
	if cw == 0 {
		goto V
	}
	MW = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < MW {
		goto V
	}
	MX = MW + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = MX
	if MX != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
V:
	if cx == 0 {
		goto W
	}
	MY = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < MY {
		goto W
	}
	MZ = MY + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = MZ
	if MZ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
W:
	if cy == 0 {
		goto X
	}
	M0 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < M0 {
		goto X
	}
	M1 = M0 + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = M1
	if M1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
X:
	if cz == 0 {
		goto Y
	}
	M2 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < M2 {
		goto Y
	}
	M3 = M2 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = M3
	if M3 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
Y:
	if cA == 0 {
		goto Z
	}
	M4 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < M4 {
		goto Z
	}
	M5 = M4 + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = M5
	if M5 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
Z:
	if cB == 0 {
		goto aa
	}
	M6 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < M6 {
		goto aa
	}
	M7 = M6 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = M7
	if M7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
aa:
	if cC == 0 {
		goto ab
	}
	M8 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < M8 {
		goto ab
	}
	M9 = M8 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = M9
	if M9 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
ab:
	if cD == 0 {
		goto ac
	}
	Na = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < Na {
		goto ac
	}
	Nb = Na + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = Nb
	if Nb != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
ac:
	if gR == 0 {
		eU = gS
		gW = gT
		m9 = gU
		na = gV
		goto L
	}
	eP = gR
	eQ = gS
	eR = gT
	eS = gU
	eT = gV
	goto q
r:
	if eu == 0 {
		gR = et
		gS = ev
		gT = ew
		gU = ex
		gV = ey
		co = ez
		cp = eA
		cq = eB
		cr = eC
		cs = eD
		ct = eE
		cu = eF
		cv = eG
		cw = eH
		cx = eI
		cy = eJ
		cz = eK
		cA = eL
		cB = eM
		cC = eN
		cD = eO
		goto g
	}
	ME = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < ME {
		gR = et
		gS = ev
		gT = ew
		gU = ex
		gV = ey
		co = ez
		cp = eA
		cq = eB
		cr = eC
		cs = eD
		ct = eE
		cu = eF
		cv = eG
		cw = eH
		cx = eI
		cy = eJ
		cz = eK
		cA = eL
		cB = eM
		cC = eN
		cD = eO
		goto g
	}
	MF = ME + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = MF
	if MF != 0 {
		gR = et
		gS = ev
		gT = ew
		gU = ex
		gV = ey
		co = ez
		cp = eA
		cq = eB
		cr = eC
		cs = eD
		ct = eE
		cu = eF
		cv = eG
		cw = eH
		cx = eI
		cy = eJ
		cz = eK
		cA = eL
		cB = eM
		cC = eN
		cD = eO
		goto g
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
	gR = et
	gS = ev
	gT = ew
	gU = ex
	gV = ey
	co = ez
	cp = eA
	cq = eB
	cr = eC
	cs = eD
	ct = eE
	cu = eF
	cv = eG
	cw = eH
	cx = eI
	cy = eJ
	cz = eK
	cA = eL
	cB = eM
	cC = eN
	cD = eO
	goto g
ad:
	if 1073741823 < m8 {
		et = j1
		eu = j2
		ev = j3
		ew = j4
		ex = j5
		ey = j6
		ez = j7
		eA = j8
		eB = j9
		eC = ka
		eD = kb
		eE = kc
		eF = kd
		eG = ke
		eH = kf
		eI = kg
		eJ = kh
		eK = ki
		eL = kj
		eM = kk
		eN = kl
		eO = km
		goto r
	}
	MD = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(m7))) = MD
	if MD != 0 {
		et = j1
		eu = j2
		ev = j3
		ew = j4
		ex = j5
		ey = j6
		ez = j7
		eA = j8
		eB = j9
		eC = ka
		eD = kb
		eE = kc
		eF = kd
		eG = ke
		eH = kf
		eI = kg
		eJ = kh
		eK = ki
		eL = kj
		eM = kk
		eN = kl
		eO = km
		goto r
	}
	m.Env.X_Py_Dealloc(m, m7)
	a = m.M
	et = j1
	eu = j2
	ev = j3
	ew = j4
	ex = j5
	ey = j6
	ez = j7
	eA = j8
	eB = j9
	eC = ka
	eD = kb
	eE = kc
	eF = kd
	eG = ke
	eH = kf
	eI = kg
	eJ = kh
	eK = ki
	eL = kj
	eM = kk
	eN = kl
	eO = km
	goto r
s:
	if gQ != 0 {
		goto eB
	}
	et = jF
	eu = jL
	ev = jG
	ew = jH
	ex = jI
	ey = jJ
	ez = j0
	eA = jM
	eB = jK
	eC = jN
	eD = jO
	eE = jP
	eF = jY
	eG = jQ
	eH = jR
	eI = jS
	eJ = jT
	eK = jZ
	eL = jU
	eM = jV
	eN = jX
	eO = jW
	goto r
ae:
	MC = m.G1
	Fn393(m, MC+76442, si, MC+1936)
	a = m.M
	jF = se
	jG = sf
	jH = sg
	jI = sh
	jJ = 0
	gQ = sj
	jK = sk
	jL = sl
	jM = sm
	jN = sn
	jO = so
	jP = sp
	jQ = sq
	jR = sr
	jS = ss
	jT = st
	jU = su
	jV = sv
	jW = sw
	jX = sx
	jY = sy
	jZ = sz
	j0 = sA
	goto s
t:
	MB = 0
	se = mN
	sf = mO
	sg = mP
	sh = b
	si = mQ
	sj = mR
	sk = mS
	sl = mT
	sm = mU
	sn = mV
	so = mW
	sp = mX
	sq = mY
	sr = mZ
	ss = m0
	st = m1
	su = m2
	sv = m3
	sw = MB
	sx = MB
	sy = m4
	sz = m5
	sA = m6
	goto ae
aO:
	mN = Mi
	mO = Mj
	mP = Mk
	mQ = Ml
	mR = Mm
	mS = Mn
	mT = Mo
	mU = Mp
	mV = Mq
	mW = Mr
	mX = Ms
	mY = Mt
	mZ = Mu
	m0 = Mv
	m1 = Mw
	m2 = Mx
	m3 = 0
	m4 = My
	m5 = Mz
	m6 = MA
	goto t
aP:
	Mi = LU
	Mj = LV
	Mk = LW
	Ml = LX
	Mm = LY
	Mn = LZ
	Mo = L0
	Mp = L2
	Mq = L4
	Mr = L6
	Ms = Ma
	Mt = Mb
	Mu = Mc
	Mv = Md
	Mw = Me
	Mx = 0
	My = Mf
	Mz = Mg
	MA = Mh
	goto aO
af:
	LT = 0
	LU = rY
	LV = rZ
	LW = r0
	LX = r1
	LY = r2
	LZ = r3
	L0 = r4
	L2 = r5
	L4 = r6
	L6 = r7
	Ma = r8
	Mb = r9
	Mc = sa
	Md = sb
	Me = LT
	Mf = sc
	Mg = LT
	Mh = sd
	goto aP
aQ:
	rY = LE
	rZ = LF
	r0 = LG
	r1 = LH
	r2 = LI
	r3 = LJ
	r4 = LK
	r5 = LL
	r6 = LM
	r7 = LN
	r8 = LO
	r9 = LP
	sa = LQ
	sb = 0
	sc = LR
	sd = LS
	goto af
ag:
	LD = 0
	LE = rL
	LF = rM
	LG = rN
	LH = rO
	LI = rP
	LJ = rQ
	LK = rR
	LL = rS
	LM = rT
	LN = rU
	LO = rV
	LP = LD
	LQ = LD
	LR = rW
	LS = rX
	goto aQ
ah:
	rL = rz
	rM = rA
	rN = rB
	rO = rC
	rP = rD
	rQ = rE
	rR = rF
	rS = rG
	rT = rH
	rU = rI
	rV = rJ
	rW = 0
	rX = rK
	goto ag
ai:
	rz = ro
	rA = rp
	rB = rq
	rC = rr
	rD = rs
	rE = rt
	rF = ru
	rG = rv
	rH = rw
	rI = rx
	rJ = 0
	rK = ry
	goto ah
aR:
	ro = Lt
	rp = Lu
	rq = Lv
	rr = Lw
	rs = Lx
	rt = Ly
	ru = Lz
	rv = LA
	rw = LB
	rx = 0
	ry = LC
	goto ai
aj:
	Lt = rf
	Lu = rg
	Lv = rh
	Lw = ri
	Lx = rj
	Ly = rk
	Lz = rl
	LA = rm
	LB = 0
	LC = rn
	goto aR
u:
	rf = mF
	rg = mG
	rh = mH
	ri = mI
	rj = mJ
	rk = 0
	rl = mK
	rm = mL
	rn = mM
	goto aj
ak:
	mF = q8
	mG = q9
	mH = ra
	mI = rb
	mJ = rc
	mK = rd
	mL = re
	mM = 0
	goto u
a:
	q8 = as
	q9 = at
	ra = au
	rb = av
	rc = aw
	rd = ax
	re = 0
	goto ak
h:
	as = l0
	at = jB
	au = jC
	av = jD
	aw = jE
	ax = 0
	goto a
ey:
	sJ = m.G1
	Nm = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[1])))
	nb = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[2])))
	Nn = *(*int32)(unsafe.Add(a, uint32(nb)+12))
	gX = m.Env.X_PyDict_GetItem_KnownHash(m, Nm, nb, Nn)
	a = m.M
	if gX == 0 {
		goto eC
	}
	sK = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < sK {
		bx = gX
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(gX))) = sK + 1
	bx = gX
aS:
	Nr = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	Ns = m.G43
	if Nr == Ns {
		goto eD
	}
	sR = b + 52
	gY = bx
	eV = 0
	sS = -2147483647
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eV
	d = Fn404(m, gY, sR, sS)
	a = m.M
	if eV == 0 {
		goto al
	}
	sT = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < sT {
		goto al
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = sU
	if sU != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
al:
	sV = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < sV {
		goto aT
	}
	sW = sV + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = sW
	if sW != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
aT:
	sX = 0
	if d != 0 {
		goto eF
	}
	jB = l1
	jC = l3
	jD = 2379
	jE = sX
	goto h
eA:
	jB = l1
	jC = l3
	jD = 2377
	jE = sF
	goto h
aU:
	jB = l1
	jC = l3
	jD = 2379
	jE = 0
	goto h
eC:
	sL = m.Env.PyErr_Occurred(m)
	a = m.M
	if sL == 0 {
		goto eG
	}
	No = m.G11
	Np = *(*int32)(unsafe.Add(a, uint32(No)))
	Nq = m.Env.PyErr_GivenExceptionMatches(m, sL, Np)
	a = m.M
	if Nq == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eG:
	sM = Fn415(m, nb)
	a = m.M
	if sM == 0 {
		goto aU
	}
	bx = sM
	goto aS
eD:
	nc = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	nd = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	sN = *(*int32)(unsafe.Add(a, uint32(nd)))
	if 1073741823 < sN {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(nd))) = sN + 1
eH:
	sO = *(*int32)(unsafe.Add(a, uint32(nc)))
	if 1073741823 < sO {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(nc))) = sO + 1
eI:
	sP = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < sP {
		goto aV
	}
	sQ = sP + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = sQ
	if sQ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aV:
	sR = b + 48
	gY = nc
	eV = nd
	sS = 2
	goto eE
eF:
	sY = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < sY {
		goto aW
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = sZ
	if sZ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aW:
	Nt = m.G1
	Nu = *(*int32)(unsafe.Add(a, uint32(Nt)+uint32(_consts[3])))
	if d != Nu {
		goto eJ
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if s0 <= 1073741823 {
		goto eK
	}
	eP = l0
	eQ = d
	eR = l3
	eS = b
	eT = d
	goto q
eJ:
	Nv = m.G5
	if l3 != Nv {
		c = l3
		goto aX
	}
	s1 = m.G1
	Nw = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[1])))
	ne = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[4])))
	Nx = *(*int32)(unsafe.Add(a, uint32(ne)+12))
	gZ = m.Env.X_PyDict_GetItem_KnownHash(m, Nw, ne, Nx)
	a = m.M
	if gZ == 0 {
		goto eL
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < s2 {
		by = gZ
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(gZ))) = s2 + 1
	by = gZ
aY:
	ND = *(*int32)(unsafe.Add(a, uint32(by)+4))
	NE = m.G43
	if ND == NE {
		goto eM
	}
	g0 = by
	eW = 0
	s9 = b + 52
	ta = -2147483648
eN:
	tb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = tb
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eW
	tc = Fn404(m, g0, s9, ta)
	a = m.M
	if eW == tb {
		goto am
	}
	td = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < td {
		goto am
	}
	te = td + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = te
	if te != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
am:
	tf = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < tf {
		goto aZ
	}
	tg = tf + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = tg
	if tg != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
aZ:
	NF = m.G5
	if tc != 0 {
		goto eO
	}
	jB = d
	jC = NF
	jD = 2384
	jE = 0
	goto h
eK:
	*(*int32)(unsafe.Add(a, uint32(d))) = s0 + 1
	eP = l0
	eQ = d
	eR = l3
	eS = b
	eT = d
	goto q
a0:
	jB = d
	jC = Ls
	jD = 2384
	jE = sX
	goto h
aX:
	tj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < tj {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = tj + 1
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	NJ = m.G1
	NK = *(*int32)(unsafe.Add(a, uint32(NJ)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	nh = 0
	i = m.Env.PyObject_VectorcallMethod(m, NK, b+48, int32(-2147483645), nh)
	a = m.M
	tk = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < tk {
		goto a1
	}
	tl = tk + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = tl
	if tl != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
a1:
	if i != 0 {
		goto eQ
	}
	as = l0
	at = d
	au = c
	av = 2387
	aw = 0
	ax = nh
	goto a
eL:
	s3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if s3 == 0 {
		goto eR
	}
	Ny = m.G11
	Nz = *(*int32)(unsafe.Add(a, uint32(Ny)))
	NA = m.G5
	NB = m.Env.PyErr_GivenExceptionMatches(m, s3, Nz)
	a = m.M
	if NB == 0 {
		Ls = NA
		goto a0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eR:
	NC = m.G5
	s4 = Fn415(m, ne)
	a = m.M
	if s4 == 0 {
		Ls = NC
		goto a0
	}
	by = s4
	goto aY
eM:
	nf = *(*int32)(unsafe.Add(a, uint32(by)+8))
	ng = *(*int32)(unsafe.Add(a, uint32(by)+12))
	s5 = *(*int32)(unsafe.Add(a, uint32(ng)))
	if 1073741823 < s5 {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(ng))) = s5 + 1
eS:
	s6 = *(*int32)(unsafe.Add(a, uint32(nf)))
	if 1073741823 < s6 {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(nf))) = s6 + 1
eT:
	s7 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < s7 {
		goto a2
	}
	s8 = s7 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = s8
	if s8 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
a2:
	g0 = nf
	eW = ng
	s9 = b + 48
	ta = 1
	goto eN
eO:
	NG = m.G5
	th = *(*int32)(unsafe.Add(a, uint32(NG)))
	if 1073741823 < th {
		goto a3
	}
	NH = m.G5
	ti = th + -1
	*(*int32)(unsafe.Add(a, uint32(NH))) = ti
	if ti != 0 {
		goto a3
	}
	NI = m.G5
	m.Env.X_Py_Dealloc(m, NI)
	a = m.M
a3:
	c = tc
	goto aX
eQ:
	NL = m.G31
	if i == NL {
		goto a4
	}
	NM = m.G30
	if i == NM {
		goto a4
	}
	NN = m.G5
	if i != NN {
		goto eU
	}
a4:
	NO = m.G31
	to = base.B2i32(i == NO)
eV:
	if to == 0 {
		goto eW
	}
	tp = *(*int32)(unsafe.Add(a, uint32(i)))
	if tp <= 1073741823 {
		goto eX
	}
	eP = l0
	eQ = d
	eR = c
	eS = b
	eT = i
	goto q
b:
	q8 = ap
	q9 = d
	ra = c
	rb = aq
	rc = i
	rd = 0
	re = ar
	goto ak
eU:
	tm = 0
	tn = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if tm <= tn {
		to = tn
		goto eV
	}
	ap = l0
	aq = 2388
	ar = tm
	goto b
eW:
	NP = m.G31
	if d == NP {
		goto a5
	}
	NQ = m.G30
	if d == NQ {
		goto a5
	}
	NR = m.G5
	if d != NR {
		goto eY
	}
a5:
	NS = m.G31
	tt = base.B2i32(d == NS)
eZ:
	if tt != 0 {
		goto e0
	}
	NT = m.G31
	if l0 == NT {
		goto a6
	}
	NU = m.G30
	if l0 == NU {
		goto a6
	}
	NV = m.G5
	if l0 != NV {
		goto e1
	}
a6:
	NW = m.G31
	KH = base.B2i32(l0 == NW)
e2:
	if KH != 0 {
		goto e3
	}
	KI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < KI {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = KI + 1
e4:
	We = m.G1
	Wf = *(*int32)(unsafe.Add(a, uint32(We)+uint32(_consts[6])))
	ik = Fn387(m, Wf)
	a = m.M
	if ik != 0 {
		goto e5
	}
	KJ = l0
	KK = 2394
	KL = 0
e6:
	K = 0
	il = KJ
	im = KK
	in = i
	io = K
	ip = K
	iq = KL
	ir = K
	is = K
	it = K
	iu = K
	iv = K
	iw = K
	ix = K
	iy = K
	iz = K
	iA = K
	iB = K
	iC = K
	iD = K
	iE = K
	iF = K
	iG = K
	iH = K
	iI = c
v:
	KS = 0
	da = il
	db = d
	dc = c
	dd = b
	de = im
	df = in
	dg = io
	dh = ip
	di = KS
	dj = KS
	dk = iq
	dl = ir
	dm = is
	dn = it
	do = iu
	dp = iv
	dq = iw
	dr = ix
	ds = iy
	dt = iz
	du = iA
	dv = iB
	dw = iC
	dx = iD
	dy = iE
	dz = iF
	dA = iG
	dB = iH
	dC = iI
w:
	KT = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < KT {
		fY = da
		fZ = db
		f0 = dc
		f1 = dd
		f2 = de
		f3 = df
		f4 = dg
		f5 = dh
		f6 = di
		f7 = dj
		f8 = dk
		f9 = dl
		ga = dm
		gb = dn
		gc = do
		gd = dp
		ge = dq
		gf = dr
		gg = ds
		gh = dt
		gi = du
		gj = dv
		gk = dw
		gl = dx
		gm = dy
		gn = dz
		gp = dA
		gq = dB
		goto x
	}
	KU = KT + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = KU
	if KU != 0 {
		fY = da
		fZ = db
		f0 = dc
		f1 = dd
		f2 = de
		f3 = df
		f4 = dg
		f5 = dh
		f6 = di
		f7 = dj
		f8 = dk
		f9 = dl
		ga = dm
		gb = dn
		gc = do
		gd = dp
		ge = dq
		gf = dr
		gg = ds
		gh = dt
		gi = du
		gj = dv
		gk = dw
		gl = dx
		gm = dy
		gn = dz
		gp = dA
		gq = dB
		goto x
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
	fY = da
	fZ = db
	f0 = dc
	f1 = dd
	f2 = de
	f3 = df
	f4 = dg
	f5 = dh
	f6 = di
	f7 = dj
	f8 = dk
	f9 = dl
	ga = dm
	gb = dn
	gc = do
	gd = dp
	ge = dq
	gf = dr
	gg = ds
	gh = dt
	gi = du
	gj = dv
	gk = dw
	gl = dx
	gm = dy
	gn = dz
	gp = dA
	gq = dB
x:
	if gm == 0 {
		iJ = fY
		iK = fZ
		iL = f0
		iM = f1
		iN = f2
		iO = f3
		iP = f4
		iQ = f5
		iR = f6
		iS = f7
		iT = f8
		iU = f9
		iV = ga
		iW = gb
		iX = gc
		iY = gd
		iZ = ge
		i0 = gf
		i1 = gg
		i2 = gh
		i3 = gi
		i4 = gj
		i5 = gk
		i6 = gl
		i7 = gn
		i8 = gp
		i9 = gq
		goto an
	}
	bW = fY
	bX = fZ
	bY = f0
	bZ = f1
	b0 = f2
	b1 = f3
	b2 = f4
	b3 = f5
	b4 = f6
	b5 = f7
	b6 = f8
	b7 = f9
	b8 = ga
	b9 = gb
	ca = gc
	cb = gd
	cc = ge
	cd = gf
	ce = gg
	cf = gh
	cg = gi
	ch = gj
	ci = gk
	cj = gl
	ck = gm
	cl = gn
	cm = gp
	cn = gq
i:
	KV = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < KV {
		iJ = bW
		iK = bX
		iL = bY
		iM = bZ
		iN = b0
		iO = b1
		iP = b2
		iQ = b3
		iR = b4
		iS = b5
		iT = b6
		iU = b7
		iV = b8
		iW = b9
		iX = ca
		iY = cb
		iZ = cc
		i0 = cd
		i1 = ce
		i2 = cf
		i3 = cg
		i4 = ch
		i5 = ci
		i6 = cj
		i7 = cl
		i8 = cm
		i9 = cn
		goto an
	}
	KW = KV + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = KW
	if KW != 0 {
		iJ = bW
		iK = bX
		iL = bY
		iM = bZ
		iN = b0
		iO = b1
		iP = b2
		iQ = b3
		iR = b4
		iS = b5
		iT = b6
		iU = b7
		iV = b8
		iW = b9
		iX = ca
		iY = cb
		iZ = cc
		i0 = cd
		i1 = ce
		i2 = cf
		i3 = cg
		i4 = ch
		i5 = ci
		i6 = cj
		i7 = cl
		i8 = cm
		i9 = cn
		goto an
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	iJ = bW
	iK = bX
	iL = bY
	iM = bZ
	iN = b0
	iO = b1
	iP = b2
	iQ = b3
	iR = b4
	iS = b5
	iT = b6
	iU = b7
	iV = b8
	iW = b9
	iX = ca
	iY = cb
	iZ = cc
	i0 = cd
	i1 = ce
	i2 = cf
	i3 = cg
	i4 = ch
	i5 = ci
	i6 = cj
	i7 = cl
	i8 = cm
	i9 = cn
an:
	if i9 == 0 {
		dD = iJ
		dE = iK
		dF = iL
		dG = iM
		dH = iN
		dI = iO
		dJ = iP
		dK = iQ
		dL = iR
		dM = iS
		dN = iT
		dO = iU
		dP = iV
		dQ = iW
		dR = iX
		dS = iY
		dT = iZ
		dU = i0
		dV = i1
		dW = i2
		dX = i3
		dY = i4
		dZ = i5
		d0 = i6
		d1 = i7
		d2 = i8
		goto j
	}
	ja = iJ
	jb = iK
	jc = iL
	jd = iM
	je = iN
	jf = iO
	jg = iP
	jh = iQ
	ji = iR
	jj = iS
	jk = iT
	jl = iU
	jm = iV
	jn = iW
	jo = iX
	jp = iY
	jq = iZ
	jr = i0
	js = i1
	jt = i2
	ju = i3
	jv = i4
	jw = i5
	jx = i6
	jy = i7
	jz = i8
	jA = i9
a7:
	KX = *(*int32)(unsafe.Add(a, uint32(jA)))
	if 1073741823 < KX {
		dD = ja
		dE = jb
		dF = jc
		dG = jd
		dH = je
		dI = jf
		dJ = jg
		dK = jh
		dL = ji
		dM = jj
		dN = jk
		dO = jl
		dP = jm
		dQ = jn
		dR = jo
		dS = jp
		dT = jq
		dU = jr
		dV = js
		dW = jt
		dX = ju
		dY = jv
		dZ = jw
		d0 = jx
		d1 = jy
		d2 = jz
		goto j
	}
	KY = KX + -1
	*(*int32)(unsafe.Add(a, uint32(jA))) = KY
	if KY != 0 {
		dD = ja
		dE = jb
		dF = jc
		dG = jd
		dH = je
		dI = jf
		dJ = jg
		dK = jh
		dL = ji
		dM = jj
		dN = jk
		dO = jl
		dP = jm
		dQ = jn
		dR = jo
		dS = jp
		dT = jq
		dU = jr
		dV = js
		dW = jt
		dX = ju
		dY = jv
		dZ = jw
		d0 = jx
		d1 = jy
		d2 = jz
		goto j
	}
	m.Env.X_Py_Dealloc(m, jA)
	a = m.M
	dD = ja
	dE = jb
	dF = jc
	dG = jd
	dH = je
	dI = jf
	dJ = jg
	dK = jh
	dL = ji
	dM = jj
	dN = jk
	dO = jl
	dP = jm
	dQ = jn
	dR = jo
	dS = jp
	dT = jq
	dU = jr
	dV = js
	dW = jt
	dX = ju
	dY = jv
	dZ = jw
	d0 = jx
	d1 = jy
	d2 = jz
j:
	if d2 == 0 {
		gr = dD
		gs = dE
		gt = dF
		gu = dG
		gv = dH
		gw = dI
		gx = dJ
		gy = dK
		gz = dL
		gA = dM
		gB = dN
		gC = dO
		gD = dP
		gE = dQ
		gF = dR
		gG = dS
		gH = dT
		gI = dU
		gJ = dV
		gK = dW
		gL = dX
		gM = dY
		gN = dZ
		gO = d0
		gP = d1
		goto y
	}
	aS = dD
	aT = dE
	aU = dF
	aV = dG
	aW = dH
	aX = dI
	aY = dJ
	aZ = dK
	a0 = dL
	a1 = dM
	a2 = dN
	a3 = dO
	a4 = dP
	a5 = dQ
	a6 = dR
	a7 = dS
	a8 = dT
	a9 = dU
	ba = dV
	bb = dW
	bc = dX
	bd = dY
	be = dZ
	bf = d0
	bg = d1
	bh = d2
c:
	KZ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < KZ {
		gr = aS
		gs = aT
		gt = aU
		gu = aV
		gv = aW
		gw = aX
		gx = aY
		gy = aZ
		gz = a0
		gA = a1
		gB = a2
		gC = a3
		gD = a4
		gE = a5
		gF = a6
		gG = a7
		gH = a8
		gI = a9
		gJ = ba
		gK = bb
		gL = bc
		gM = bd
		gN = be
		gO = bf
		gP = bg
		goto y
	}
	K0 = KZ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = K0
	if K0 != 0 {
		gr = aS
		gs = aT
		gt = aU
		gu = aV
		gv = aW
		gw = aX
		gx = aY
		gy = aZ
		gz = a0
		gA = a1
		gB = a2
		gC = a3
		gD = a4
		gE = a5
		gF = a6
		gG = a7
		gH = a8
		gI = a9
		gJ = ba
		gK = bb
		gL = bc
		gM = bd
		gN = be
		gO = bf
		gP = bg
		goto y
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	gr = aS
	gs = aT
	gt = aU
	gu = aV
	gv = aW
	gw = aX
	gx = aY
	gy = aZ
	gz = a0
	gA = a1
	gB = a2
	gC = a3
	gD = a4
	gE = a5
	gF = a6
	gG = a7
	gH = a8
	gI = a9
	gJ = ba
	gK = bb
	gL = bc
	gM = bd
	gN = be
	gO = bf
	gP = bg
y:
	if gP == 0 {
		mi = gr
		mj = gs
		mk = gt
		ml = gu
		mm = gv
		mn = gw
		mo = gx
		mp = gy
		mq = gz
		mr = gA
		es = gB
		ms = gC
		mt = gD
		mu = gE
		mv = gF
		mw = gG
		mx = gH
		my = gI
		mz = gJ
		mA = gK
		mB = gL
		mC = gM
		mD = gN
		mE = gO
		goto ao
	}
	d3 = gr
	d4 = gs
	d5 = gt
	d6 = gu
	d7 = gv
	d8 = gw
	d9 = gx
	ea = gy
	eb = gz
	ec = gA
	ed = gB
	ee = gC
	ef = gD
	eg = gE
	eh = gF
	ei = gG
	ej = gH
	ek = gI
	el = gJ
	em = gK
	en = gL
	eo = gM
	ep = gN
	eq = gO
	er = gP
z:
	K1 = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < K1 {
		mi = d3
		mj = d4
		mk = d5
		ml = d6
		mm = d7
		mn = d8
		mo = d9
		mp = ea
		mq = eb
		mr = ec
		es = ed
		ms = ee
		mt = ef
		mu = eg
		mv = eh
		mw = ei
		mx = ej
		my = ek
		mz = el
		mA = em
		mB = en
		mC = eo
		mD = ep
		mE = eq
		goto ao
	}
	K2 = K1 + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = K2
	if K2 != 0 {
		mi = d3
		mj = d4
		mk = d5
		ml = d6
		mm = d7
		mn = d8
		mo = d9
		mp = ea
		mq = eb
		mr = ec
		es = ed
		ms = ee
		mt = ef
		mu = eg
		mv = eh
		mw = ei
		mx = ej
		my = ek
		mz = el
		mA = em
		mB = en
		mC = eo
		mD = ep
		mE = eq
		goto ao
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
	mi = d3
	mj = d4
	mk = d5
	ml = d6
	mm = d7
	mn = d8
	mo = d9
	mp = ea
	mq = eb
	mr = ec
	es = ed
	ms = ee
	mt = ef
	mu = eg
	mv = eh
	mw = ei
	mx = ej
	my = ek
	mz = el
	mA = em
	mB = en
	mC = eo
	mD = ep
	mE = eq
ao:
	if es == 0 {
		goto ap
	}
	K3 = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < K3 {
		goto ap
	}
	K4 = K3 + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = K4
	if K4 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
ap:
	K5 = mi
	K6 = mj
	K7 = mk
	K8 = ml
	K9 = mm
	La = mn
	Lb = mp
	Lc = mq
	Ld = mr
	Le = ms
	Lf = mt
	Lg = mu
	Lh = mw
	Li = mx
	Lj = my
	Lk = mz
	Ll = mE
	Lm = mB
	Ln = mC
	Lo = mD
	Lp = mv
	Lq = mA
	Lr = mo
e7:
	se = K5
	sf = K6
	sg = K7
	sh = K8
	si = K9
	sj = La
	sk = Lb
	sl = Lc
	sm = Ld
	sn = Le
	so = Lf
	sp = Lg
	sq = Lh
	sr = Li
	ss = Lj
	st = Lk
	su = Ll
	sv = Lm
	sw = Lo
	sx = Ln
	sy = Lp
	sz = Lq
	sA = Lr
	goto ae
eX:
	tq = tp + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = tq
	O = 0
	j1 = l0
	j2 = O
	j3 = d
	j4 = c
	j5 = b
	j6 = i
	m7 = i
	j7 = O
	j8 = O
	j9 = O
	m8 = tq
	ka = O
	kb = O
	kc = O
	kd = O
	ke = O
	kf = O
	kg = O
	kh = O
	ki = O
	kj = O
	kk = O
	kl = O
	km = O
	goto ad
eY:
	tr = 0
	ts = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if tr <= ts {
		tt = ts
		goto eZ
	}
	ap = l0
	aq = 2392
	ar = tr
	goto b
A:
	X = 0
	jF = mf
	jG = d
	jH = c
	jI = b
	jJ = mg
	gQ = i
	jK = X
	jL = mh
	jM = X
	jN = X
	jO = X
	jP = X
	jQ = X
	jR = X
	jS = X
	jT = X
	jU = X
	jV = X
	jW = X
	jX = X
	jY = X
	jZ = X
	j0 = X
	goto s
e3:
	KQ = 0
	Wi = m.G1
	Wj = *(*int32)(unsafe.Add(a, uint32(Wi)+uint32(_consts[7])))
	KR = Fn387(m, Wj)
	a = m.M
	if KR != 0 {
		mf = l0
		mg = KR
		mh = KQ
		goto A
	}
	as = l0
	at = d
	au = c
	av = 2396
	aw = i
	ax = KQ
	goto a
e5:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	KM = m.G1
	Wg = *(*int32)(unsafe.Add(a, uint32(KM)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Wg
	Wh = *(*int32)(unsafe.Add(a, uint32(KM)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ik
	q7 = 0
	KN = m.Env.PyObject_VectorcallMethod(m, Wh, b+48, int32(-2147483645), q7)
	a = m.M
	Fn373(m, c)
	a = m.M
	KO = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < KO {
		goto a8
	}
	KP = KO + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = KP
	if KP != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
a8:
	if KN != 0 {
		mf = l0
		mg = KN
		mh = q7
		goto A
	}
	as = l0
	at = d
	au = c
	av = 2394
	aw = i
	ax = q7
	goto a
e0:
	NX = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(NX)+uint32(_consts[10])))
	NY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	tx = *(*int32)(unsafe.Add(a, uint32(NY)+72))
	if tx == 0 {
		goto e8
	}
	NZ = m.T0[tx].(func(*base.Module, int32, int32) int32)(m, l0, tw)
	a = m.M
	cE = NZ
e9:
	if cE != 0 {
		goto fa
	}
	as = l0
	at = d
	au = c
	av = 2400
	aw = i
	ax = nh
	goto a
e1:
	tu = 0
	tv = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	if tu <= tv {
		KH = tv
		goto e2
	}
	as = l0
	at = d
	au = c
	av = 2393
	aw = i
	ax = tu
	goto a
e8:
	N0 = m.Env.PyObject_GetAttr(m, l0, tw)
	a = m.M
	cE = N0
	goto e9
fa:
	ty = 0
	N1 = m.G1
	N2 = *(*int32)(unsafe.Add(a, uint32(N1)+uint32(_consts[11])))
	tz = Fn551(m, cE, N2, 1)
	a = m.M
	if ty <= tz {
		goto fb
	}
	bI = l0
	bJ = cE
	bK = 2400
	bL = ty
d:
	JS = 0
	fS = bI
	fT = bJ
	fU = bK
	fV = JS
	fW = JS
	fX = bL
k:
	ao = 0
	qj = fS
	qk = fT
	ql = fU
	qm = i
	qn = fV
	qo = fW
	qp = ao
	qq = fX
	qr = ao
	qs = ao
	qt = ao
	qu = ao
	qv = ao
	qw = ao
	qx = ao
	qy = ao
	qz = ao
	qA = ao
	qB = ao
	qC = ao
	qD = ao
a9:
	lq = qj
	lr = qk
	ls = ql
	lt = qm
	lu = qn
	lv = qo
	lw = qp
	lx = qq
	ly = qr
	lz = qs
	lA = qt
	lB = qu
	lC = qv
	lD = qw
	lE = qx
	lF = qy
	lG = qz
	lH = qA
	lI = qB
	lJ = qC
	lK = 0
	lL = qD
aq:
	JT = lq
	JU = lr
	JV = ls
	JW = lt
	JX = lu
	JY = lv
	JZ = lw
	J0 = lx
	J1 = ly
	J2 = lz
	J3 = lA
	J4 = lB
	J5 = lC
	J6 = lD
	J7 = lE
	J8 = lF
	J9 = lG
	Ka = lH
	Kb = lI
	Kc = lJ
	Kd = 0
	Ke = lK
	Kf = lL
fc:
	Kg = JT
	Kh = JU
	Ki = JV
	Kj = JW
	Kk = JX
	Kl = JY
	Km = JZ
	Kn = J0
	Ko = J1
	Kp = J2
	Kq = J3
	Kr = J4
	Ks = J5
	Kt = J6
	Ku = J7
	Kv = J8
	Kw = J9
	Kx = Ka
	Ky = Kb
	Kz = Kc
	KA = Kd
	KB = 0
	KC = Ke
	KD = Kf
fd:
	lM = Kg
	lN = Kh
	lO = Ki
	lP = Kj
	lQ = Kk
	lR = Kl
	lS = Km
	lT = Kn
	lU = Ko
	lV = Kp
	lW = Kq
	lX = Kr
	lY = Ks
	lZ = Kt
	l4 = Ku
	l5 = Kv
	l6 = Kw
	l7 = Kx
	l8 = Ky
	l9 = Kz
	ma = KA
	mb = 0
	mc = KB
	md = KC
	me = KD
ar:
	KE = 0
	hT = lM
	c9 = lN
	hU = lO
	hV = lP
	hW = lQ
	hX = lR
	hY = lS
	hZ = lT
	h0 = KE
	h1 = lU
	h2 = lV
	h3 = lW
	h4 = lX
	h5 = lY
	h6 = lZ
	h7 = l4
	h8 = l5
	h9 = l6
	ia = l7
	ib = l8
	ic = l9
	id = ma
	ie = KE
	ig = mb
	ih = mc
	ii = md
	ij = me
B:
	KF = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < KF {
		goto ba
	}
	KG = KF + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = KG
	if KG != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
ba:
	qE = hT
	qF = d
	qG = c
	qH = b
	qI = hU
	qJ = hV
	qK = hW
	qL = hY
	qM = hZ
	qN = hX
	qO = h0
	qP = h1
	qQ = h2
	qR = h3
	qS = h4
	qT = h5
	qU = h6
	qV = h7
	qW = h8
	qX = h9
	qY = ib
	qZ = ic
	q0 = ij
	q1 = ia
	q2 = id
	q3 = ie
	q4 = ig
	q5 = ih
	q6 = ii
fe:
	if q6 == 0 {
		fY = qE
		fZ = qF
		f0 = qG
		f1 = qH
		f2 = qI
		f3 = qJ
		f4 = qK
		f5 = qL
		f6 = qM
		f7 = qN
		f8 = qO
		f9 = qP
		ga = qQ
		gb = qR
		gc = qS
		gd = qT
		ge = qU
		gf = qV
		gg = qW
		gh = qX
		gi = qY
		gj = qZ
		gk = q0
		gl = q1
		gm = q2
		gn = q3
		gp = q4
		gq = q5
		goto x
	}
	da = qE
	db = qF
	dc = qG
	dd = qH
	de = qI
	df = qJ
	dg = qK
	dh = qL
	di = qM
	dj = qN
	dk = qO
	dl = qP
	dm = qQ
	dn = qR
	do = qS
	dp = qT
	dq = qU
	dr = qV
	ds = qW
	dt = qX
	du = qY
	dv = qZ
	dw = q0
	dx = q1
	dy = q2
	dz = q3
	dA = q4
	dB = q5
	dC = q6
	goto w
fb:
	tA = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < tA {
		goto bb
	}
	tB = tA + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = tB
	if tB != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
bb:
	if tz != 0 {
		goto ff
	}
	e = l0
	aE = 0
fg:
	Op = m.G31
	if e == Op {
		goto bc
	}
	Oq = m.G30
	if e == Oq {
		goto bc
	}
	Or = m.G5
	if e != Or {
		goto fh
	}
bc:
	Os = m.G31
	t3 = base.B2i32(e == Os)
fi:
	if t3 != 0 {
		goto fj
	}
	Ot = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(Ot)+uint32(_consts[10])))
	Ou = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t5 = *(*int32)(unsafe.Add(a, uint32(Ou)+72))
	if t5 == 0 {
		goto fk
	}
	Ov = m.T0[t5].(func(*base.Module, int32, int32) int32)(m, d, t4)
	a = m.M
	cF = Ov
fl:
	if cF != 0 {
		goto fm
	}
	qi = 2415
bd:
	as = e
	at = d
	au = c
	av = qi
	aw = i
	ax = 0
	goto a
as:
	JR = 0
	bW = pV
	bX = d
	bY = c
	bZ = b
	b0 = pW
	b1 = pX
	b2 = pY
	b3 = pZ
	b4 = p0
	b5 = p1
	b6 = JR
	b7 = p2
	b8 = p3
	b9 = p4
	ca = p5
	cb = p6
	cc = p7
	cd = p8
	ce = p9
	cf = qa
	cg = qb
	ch = qc
	ci = qd
	cj = qe
	ck = qf
	cl = JR
	cm = qg
	cn = qh
	goto i
be:
	pV = Jv
	pW = Jw
	pX = Jx
	pY = Jy
	pZ = Jz
	p0 = JA
	p1 = JB
	p2 = JC
	p3 = JD
	p4 = JE
	p5 = JF
	p6 = JG
	p7 = JH
	p8 = JI
	p9 = JJ
	qa = JK
	qb = JL
	qc = JM
	qd = JN
	qe = JO
	qf = JP
	qg = 0
	qh = JQ
	goto as
bf:
	Jv = Ja
	Jw = Jb
	Jx = Jc
	Jy = Jd
	Jz = Je
	JA = Jf
	JB = Jg
	JC = Jh
	JD = Ji
	JE = Jj
	JF = Jk
	JG = Jl
	JH = Jm
	JI = Jn
	JJ = Jo
	JK = Jp
	JL = Jq
	JM = Jr
	JN = Js
	JO = Jt
	JP = Ju
	JQ = 0
	goto be
ff:
	tC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < tC {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = tC + 1
fn:
	ni = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ni
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	N3 = m.G1
	N4 = *(*int32)(unsafe.Add(a, uint32(N3)+uint32(_consts[12])))
	bi = m.Env.PyObject_VectorcallMethod(m, N4, b+48, int32(-2147483647), ni)
	a = m.M
	Fn373(m, d)
	a = m.M
	if bi == 0 {
		as = l0
		at = d
		au = c
		av = 2401
		aw = i
		ax = ni
		goto a
	}
	N5 = m.G31
	if bi == N5 {
		goto bg
	}
	N6 = m.G30
	if bi == N6 {
		goto bg
	}
	N7 = m.G5
	if bi != N7 {
		goto fo
	}
bg:
	N8 = m.G31
	tF = base.B2i32(bi == N8)
fp:
	tG = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < tG {
		goto bh
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = tH
	if tH != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bh:
	if tF == 0 {
		goto fq
	}
	tI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < tI {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = tI + 1
fr:
	nj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nj
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	N9 = m.G1
	Oa = *(*int32)(unsafe.Add(a, uint32(N9)+uint32(_consts[13])))
	bj = m.Env.PyObject_VectorcallMethod(m, Oa, b+48, int32(-2147483647), nj)
	a = m.M
	Fn373(m, d)
	a = m.M
	if bj != 0 {
		goto fs
	}
	as = l0
	at = d
	au = c
	av = 2402
	aw = i
	ax = nj
	goto a
fo:
	tD = 0
	tE = m.Env.PyObject_IsTrue(m, bi)
	a = m.M
	if tD <= tE {
		tF = tE
		goto fp
	}
	bI = l0
	bJ = bi
	bK = 2401
	bL = tD
	goto d
bi:
	tX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < tX {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = tX + 1
ft:
	nl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nl
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	On = m.G1
	Oo = *(*int32)(unsafe.Add(a, uint32(On)+uint32(_consts[14])))
	tY = m.Env.PyObject_VectorcallMethod(m, Oo, b+48, int32(-2147483647), nl)
	a = m.M
	Fn373(m, l0)
	a = m.M
	if tY != 0 {
		goto fu
	}
	as = l0
	at = d
	au = c
	av = 2411
	aw = i
	ax = nl
	goto a
bj:
	tU = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < tU {
		goto bk
	}
	tV = tU + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = tV
	if tV != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bk:
	tW = base.B2i32(tT == 0)
	goto bi
fq:
	Of = m.G31
	if l0 == Of {
		goto bl
	}
	Og = m.G30
	if l0 == Og {
		goto bl
	}
	Oh = m.G5
	if l0 != Oh {
		goto fv
	}
bl:
	Oi = m.G31
	tN = base.B2i32(l0 == Oi)
fw:
	if tN != 0 {
		goto fx
	}
	tW = 0
	goto bi
fs:
	Ob = m.G31
	if bj == Ob {
		goto bm
	}
	Oc = m.G30
	if bj == Oc {
		goto bm
	}
	Od = m.G5
	if bj != Od {
		goto fy
	}
bm:
	Oe = m.G31
	tT = base.B2i32(bj == Oe)
	goto bj
fy:
	tJ = 0
	tK = m.Env.PyObject_IsTrue(m, bj)
	a = m.M
	if tJ <= tK {
		tT = tK
		goto bj
	}
	bI = l0
	bJ = bj
	bK = 2402
	bL = tJ
	goto d
fv:
	tL = 0
	tM = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	if tL <= tM {
		tN = tM
		goto fw
	}
	as = l0
	at = d
	au = c
	av = 2407
	aw = i
	ax = tL
	goto a
fx:
	tO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < tO {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = tO + 1
fz:
	Oj = m.G1
	Ok = *(*int32)(unsafe.Add(a, uint32(Oj)+uint32(_consts[6])))
	g1 = Fn387(m, Ok)
	a = m.M
	if g1 == 0 {
		P = 0
		Ja = l0
		Jb = 2408
		Jc = i
		Jd = P
		Je = P
		Jf = P
		Jg = P
		Jh = P
		Ji = P
		Jj = P
		Jk = P
		Jl = P
		Jm = P
		Jn = P
		Jo = P
		Jp = P
		Jq = P
		Jr = P
		Js = P
		Jt = P
		Ju = c
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	tP = m.G1
	Ol = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ol
	Om = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g1
	nk = 0
	tQ = m.Env.PyObject_VectorcallMethod(m, Om, b+48, int32(-2147483645), nk)
	a = m.M
	Fn373(m, c)
	a = m.M
	tR = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < tR {
		goto bn
	}
	tS = tR + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = tS
	if tS != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
bn:
	if tQ != 0 {
		mf = l0
		mg = tQ
		mh = nk
		goto A
	}
	as = l0
	at = d
	au = c
	av = 2408
	aw = i
	ax = nk
	goto a
fu:
	tZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < tZ {
		goto bo
	}
	t0 = tZ + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = t0
	if t0 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bo:
	e = tY
	aE = tW
	goto fg
fh:
	t1 = 0
	t2 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if t1 <= t2 {
		t3 = t2
		goto fi
	}
	as = e
	at = d
	au = c
	av = 2414
	aw = i
	ax = t1
	goto a
bp:
	fR = 0
	Ja = e
	Jb = IW
	Jc = IX
	Jd = IY
	Je = IZ
	Jf = I0
	Jg = I1
	Jh = I2
	Ji = I3
	Jj = I4
	Jk = I5
	Jl = I6
	Jm = I7
	Jn = I8
	Jo = fR
	Jp = fR
	Jq = fR
	Jr = fR
	Js = fR
	Jt = fR
	Ju = I9
	goto bf
bq:
	fQ = 0
	IW = IO
	IX = IP
	IY = IQ
	IZ = IR
	I0 = IS
	I1 = IT
	I2 = IU
	I3 = fQ
	I4 = fQ
	I5 = fQ
	I6 = fQ
	I7 = fQ
	I8 = fQ
	I9 = IV
	goto bp
br:
	IO = IH
	IP = II
	IQ = IJ
	IR = IK
	IS = IL
	IT = IM
	IU = 0
	IV = IN
	goto bq
bs:
	pU = 0
	IH = IE
	II = i
	IJ = pU
	IK = pU
	IL = IF
	IM = pU
	IN = IG
	goto br
bt:
	IE = IC
	IF = 0
	IG = ID
	goto bs
bu:
	jF = e
	jG = d
	jH = c
	jI = b
	jJ = Il
	gQ = i
	jK = Im
	jL = 0
	jM = In
	jN = Io
	jO = Ip
	jP = Iq
	jQ = Ir
	jR = Is
	jS = It
	jT = Iu
	jU = Iv
	jV = Iw
	jW = Ix
	jX = Iy
	jY = Iz
	jZ = IA
	j0 = IB
	goto s
bv:
	Il = H5
	Im = H6
	In = 0
	Io = H7
	Ip = H8
	Iq = H9
	Ir = Ia
	Is = Ib
	It = Ic
	Iu = Id
	Iv = Ie
	Iw = If
	Ix = Ig
	Iy = Ih
	Iz = Ii
	IA = Ij
	IB = Ik
	goto bu
e:
	an = 0
	H5 = fO
	H6 = an
	H7 = an
	H8 = an
	H9 = an
	Ia = an
	Ib = an
	Ic = an
	Id = an
	Ie = an
	If = an
	Ig = fP
	Ih = an
	Ii = an
	Ij = an
	Ik = an
	goto bv
fj:
	uo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < uo {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = uo + 1
fA:
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	OH = m.G1
	OI = *(*int32)(unsafe.Add(a, uint32(OH)+uint32(_consts[16])))
	bk = m.Env.PyObject_VectorcallMethod(m, OI, b+48, int32(-2147483647), g4)
	a = m.M
	Fn373(m, e)
	a = m.M
	if bk != 0 {
		goto fB
	}
	ap = e
	aq = 2421
	ar = g4
	goto b
fk:
	Ow = m.Env.PyObject_GetAttr(m, d, t4)
	a = m.M
	cF = Ow
	goto fl
fm:
	nm = 0
	Ox = m.G1
	Oy = *(*int32)(unsafe.Add(a, uint32(Ox)+uint32(_consts[17])))
	t6 = Fn551(m, cF, Oy, nm)
	a = m.M
	if !(nm <= t6) {
		bI = e
		bJ = cF
		bK = 2415
		bL = nm
		goto d
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < t7 {
		goto bw
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = t8
	if t8 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
bw:
	if t6 == 0 {
		goto fC
	}
	Oz = m.G1
	OA = *(*int32)(unsafe.Add(a, uint32(Oz)+uint32(_consts[18])))
	bz = Fn387(m, OA)
	a = m.M
	if bz != 0 {
		goto fD
	}
	qi = 2416
	goto bd
fC:
	OF = m.G1
	OG = *(*int32)(unsafe.Add(a, uint32(OF)+uint32(_consts[19])))
	eX = Fn387(m, OG)
	a = m.M
	if eX != 0 {
		goto fE
	}
	qi = 2418
	goto bd
fD:
	g2 = m.Env.PyLong_FromLong(m, aE)
	a = m.M
	if g2 == 0 {
		IC = 2416
		ID = bz
		goto bt
	}
	OB = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	OC = m.G43
	if OB == OC {
		goto fF
	}
	ud = b + 48 | 4
	np = 0
	ue = -2147483645
	g3 = bz
fG:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = np
	uf = m.G1
	OD = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = OD
	OE = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = OE
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g2
	ug = Fn404(m, g3, ud, ue)
	a = m.M
	Fn373(m, np)
	a = m.M
	uh = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < uh {
		goto bx
	}
	ui = uh + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = ui
	if ui != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
bx:
	uj = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < uj {
		goto by
	}
	uk = uj + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = uk
	if uk != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
by:
	ul = 0
	if ug != 0 {
		mf = e
		mg = ug
		mh = ul
		goto A
	}
	as = e
	at = d
	au = c
	av = 2416
	aw = i
	ax = ul
	goto a
fF:
	nn = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	no = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	t9 = *(*int32)(unsafe.Add(a, uint32(no)))
	if 1073741823 < t9 {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(no))) = t9 + 1
fH:
	ua = *(*int32)(unsafe.Add(a, uint32(nn)))
	if 1073741823 < ua {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(nn))) = ua + 1
fI:
	ub = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ub {
		goto bz
	}
	uc = ub + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = uc
	if uc != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bz:
	ud = b + 48
	np = no
	ue = 4
	g3 = nn
	goto fG
fE:
	kn = Fn543(m, eX, aE, 1)
	a = m.M
	if kn == 0 {
		bI = e
		bJ = eX
		bK = 2418
		bL = 0
		goto d
	}
	nq = 0
	um = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < um {
		fO = kn
		fP = nq
		goto e
	}
	un = um + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = un
	if un != 0 {
		fO = kn
		fP = nq
		goto e
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
	fO = kn
	fP = nq
	goto e
fB:
	OJ = m.G31
	if bk == OJ {
		goto bA
	}
	OK = m.G30
	if bk == OK {
		goto bA
	}
	OL = m.G5
	if bk != OL {
		goto fJ
	}
bA:
	OM = m.G31
	ur = base.B2i32(bk == OM)
fK:
	us = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < us {
		goto bB
	}
	ut = us + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = ut
	if ut != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bB:
	if ur == 0 {
		goto fL
	}
	ON = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(ON)+uint32(_consts[10])))
	OO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	uv = *(*int32)(unsafe.Add(a, uint32(OO)+72))
	if uv == 0 {
		goto fM
	}
	OP = m.T0[uv].(func(*base.Module, int32, int32) int32)(m, d, uu)
	a = m.M
	cG = OP
fN:
	if cG != 0 {
		goto fO
	}
	ap = e
	aq = 2422
	ar = g4
	goto b
fJ:
	up = 0
	uq = m.Env.PyObject_IsTrue(m, bk)
	a = m.M
	if up <= uq {
		ur = uq
		goto fK
	}
	G = 0
	fY = e
	fZ = d
	f0 = c
	f1 = b
	f2 = 2421
	f3 = i
	f4 = G
	f5 = G
	f6 = G
	f7 = G
	f8 = up
	f9 = G
	ga = G
	gb = G
	gc = G
	gd = G
	ge = G
	gf = G
	gg = G
	gh = G
	gi = G
	gj = G
	gk = G
	gl = G
	gm = bk
	gn = G
	gp = G
	gq = G
	goto x
bC:
	J = 0
	ja = e
	jb = d
	jc = c
	jd = b
	je = H2
	jf = i
	jg = J
	jh = J
	ji = J
	jj = J
	jk = H3
	jl = J
	jm = J
	jn = J
	jo = J
	jp = J
	jq = J
	jr = J
	js = J
	jt = J
	ju = J
	jv = J
	jw = J
	jx = J
	jy = J
	jz = J
	jA = H4
	goto a7
fL:
	O1 = m.G1
	O2 = *(*int32)(unsafe.Add(a, uint32(O1)+uint32(_consts[7])))
	eZ = Fn387(m, O2)
	a = m.M
	if eZ != 0 {
		goto fP
	}
	ap = e
	aq = 2430
	ar = g4
	goto b
fM:
	OQ = m.Env.PyObject_GetAttr(m, d, uu)
	a = m.M
	cG = OQ
	goto fN
fO:
	nr = 0
	OR = m.G1
	OS = *(*int32)(unsafe.Add(a, uint32(OR)+uint32(_consts[17])))
	uw = Fn551(m, cG, OS, nr)
	a = m.M
	if !(nr <= uw) {
		IE = 2422
		IF = nr
		IG = cG
		goto bs
	}
	ux = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ux {
		goto bD
	}
	uy = ux + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = uy
	if uy != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
bD:
	if uw == 0 {
		goto fQ
	}
	OT = m.G1
	OU = *(*int32)(unsafe.Add(a, uint32(OT)+uint32(_consts[19])))
	eY = Fn387(m, OU)
	a = m.M
	if eY != 0 {
		goto fR
	}
	ap = e
	aq = 2423
	ar = 0
	goto b
fQ:
	OV = m.G1
	OW = *(*int32)(unsafe.Add(a, uint32(OV)+uint32(_consts[18])))
	bA = Fn387(m, OW)
	a = m.M
	if bA != 0 {
		goto fS
	}
	ap = e
	aq = 2425
	ar = 0
	goto b
fR:
	ko = Fn543(m, eY, aE, 1)
	a = m.M
	if ko == 0 {
		IC = 2423
		ID = eY
		goto bt
	}
	ns = 0
	uz = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < uz {
		fO = ko
		fP = ns
		goto e
	}
	uA = uz + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = uA
	if uA != 0 {
		fO = ko
		fP = ns
		goto e
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
	fO = ko
	fP = ns
	goto e
fS:
	g5 = m.Env.PyLong_FromLong(m, aE)
	a = m.M
	if g5 == 0 {
		H2 = 2425
		H3 = 0
		H4 = bA
		goto bC
	}
	OX = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	OY = m.G43
	if OX == OY {
		goto fT
	}
	uF = b + 48 | 4
	nv = 0
	uG = -2147483645
	g6 = bA
fU:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nv
	uH = m.G1
	OZ = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = OZ
	O0 = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g5
	uI = Fn404(m, g6, uF, uG)
	a = m.M
	Fn373(m, nv)
	a = m.M
	uJ = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < uJ {
		goto bE
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = uK
	if uK != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
bE:
	uL = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < uL {
		goto bF
	}
	uM = uL + -1
	*(*int32)(unsafe.Add(a, uint32(g6))) = uM
	if uM != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, g6)
	a = m.M
bF:
	nw = 0
	if uI == nw {
		goto fV
	}
	Y = 0
	Il = uI
	Im = Y
	In = nw
	Io = Y
	Ip = Y
	Iq = Y
	Ir = Y
	Is = Y
	It = Y
	Iu = Y
	Iv = Y
	Iw = Y
	Ix = Y
	Iy = Y
	Iz = Y
	IA = Y
	IB = Y
	goto bu
fT:
	nt = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	nu = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	uB = *(*int32)(unsafe.Add(a, uint32(nu)))
	if 1073741823 < uB {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(nu))) = uB + 1
fW:
	uC = *(*int32)(unsafe.Add(a, uint32(nt)))
	if 1073741823 < uC {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(nt))) = uC + 1
fX:
	uD = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < uD {
		goto bG
	}
	uE = uD + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = uE
	if uE != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bG:
	uF = b + 48
	nv = nu
	uG = 4
	g6 = nt
	goto fU
fV:
	ap = e
	aq = 2425
	ar = nw
	goto b
fP:
	uN = 0
	uO = Fn397(m, e, eZ)
	a = m.M
	if !(uN <= uO) {
		bI = e
		bJ = eZ
		bK = 2430
		bL = uN
		goto d
	}
	uP = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < uP {
		goto bH
	}
	uQ = uP + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = uQ
	if uQ != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
bH:
	if uO == 0 {
		goto fY
	}
	uR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < uR {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = uR + 1
fZ:
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g7
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	O3 = m.G1
	O4 = *(*int32)(unsafe.Add(a, uint32(O3)+uint32(_consts[12])))
	bl = m.Env.PyObject_VectorcallMethod(m, O4, b+48, int32(-2147483647), g7)
	a = m.M
	Fn373(m, d)
	a = m.M
	if bl != 0 {
		goto f0
	}
	pS = 2431
	pT = g7
bI:
	H1 = 0
	mF = e
	mG = d
	mH = c
	mI = pS
	mJ = i
	mK = H1
	mL = H1
	mM = pT
	goto u
bJ:
	mF = e
	mG = d
	mH = c
	mI = H0
	mJ = i
	mK = L
	mL = bw
	mM = 0
	goto u
bK:
	am = 0
	qj = e
	qk = c
	ql = HW
	qm = i
	qn = HX
	qo = HY
	qp = am
	qq = HZ
	qr = am
	qs = am
	qt = am
	qu = am
	qv = am
	qw = am
	qx = am
	qy = am
	qz = am
	qA = am
	qB = am
	qC = am
	qD = am
	goto a9
bL:
	mF = e
	mG = d
	mH = c
	mI = 2452
	mJ = i
	mK = aR
	mL = aD
	mM = HV
	goto u
f1:
	HG = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < HG {
		goto bM
	}
	HH = HG + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = HH
	if HH != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
bM:
	Wc = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	Wd = m.G43
	if Wc == Wd {
		goto f2
	}
	hS = aK
	HM = b + 48 | 4
	pQ = 0
	HN = -2147483645
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hR
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pQ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bV
	HO = Fn404(m, hS, HM, HN)
	a = m.M
	Fn373(m, pQ)
	a = m.M
	HP = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < HP {
		goto bN
	}
	HQ = HP + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = HQ
	if HQ != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bN:
	HR = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < HR {
		goto bO
	}
	HS = HR + -1
	*(*int32)(unsafe.Add(a, uint32(hR))) = HS
	if HS != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, hR)
	a = m.M
bO:
	HT = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < HT {
		goto bP
	}
	HU = HT + -1
	*(*int32)(unsafe.Add(a, uint32(hS))) = HU
	if HU != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, hS)
	a = m.M
bP:
	pR = 0
	if HO == pR {
		HV = pR
		goto bL
	}
	al = 0
	jF = e
	jG = d
	jH = c
	jI = b
	jJ = HO
	gQ = i
	jK = al
	jL = aR
	jM = aD
	jN = al
	jO = al
	jP = al
	jQ = al
	jR = al
	jS = al
	jT = al
	jU = al
	jV = al
	jW = al
	jX = al
	jY = al
	jZ = al
	j0 = pR
	goto s
bQ:
	pN = 0
	hT = e
	c9 = Hj
	hU = Hk
	hV = Hl
	hW = Hm
	hX = Hn
	hY = Ho
	hZ = Hp
	h0 = pN
	h1 = Hq
	h2 = Hr
	h3 = Hs
	h4 = Ht
	h5 = Hu
	h6 = Hv
	h7 = Hw
	h8 = Hx
	h9 = Hy
	ia = Hz
	ib = HA
	ic = HB
	id = HC
	ie = HD
	ig = pN
	ih = pN
	ii = HE
	ij = HF
	goto B
bR:
	Gc = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < Gc {
		goto bS
	}
	Gd = Gc + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = Gd
	if Gd != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bS:
	if Gb == 0 {
		goto f4
	}
	Vf = m.G1
	Ge = *(*int32)(unsafe.Add(a, uint32(Vf)+uint32(_consts[10])))
	Vg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Gf = *(*int32)(unsafe.Add(a, uint32(Vg)+72))
	if Gf == 0 {
		goto f5
	}
	Vh = m.T0[Gf].(func(*base.Module, int32, int32) int32)(m, d, Ge)
	a = m.M
	c3 = Vh
f6:
	if c3 != 0 {
		goto f7
	}
	pS = 2436
	pT = g7
	goto bI
fY:
	uU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < uU {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = uU + 1
f8:
	nx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nx
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	O9 = m.G1
	Pa = *(*int32)(unsafe.Add(a, uint32(O9)+uint32(_consts[21])))
	f = m.Env.PyObject_VectorcallMethod(m, Pa, b+48, int32(-2147483647), nx)
	a = m.M
	Fn373(m, e)
	a = m.M
	if f != 0 {
		goto f9
	}
	pS = 2455
	pT = nx
	goto bI
f0:
	O5 = m.G31
	if bl == O5 {
		goto bT
	}
	O6 = m.G30
	if bl == O6 {
		goto bT
	}
	O7 = m.G5
	if bl != O7 {
		goto ga
	}
bT:
	O8 = m.G31
	Gb = base.B2i32(bl == O8)
	goto bR
ga:
	uS = 0
	uT = m.Env.PyObject_IsTrue(m, bl)
	a = m.M
	if uS <= uT {
		Gb = uT
		goto bR
	}
	bI = e
	bJ = bl
	bK = 2431
	bL = uS
	goto d
f9:
	uV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < uV {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = uV + 1
gb:
	kp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kp
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	Pb = m.G1
	Pc = *(*int32)(unsafe.Add(a, uint32(Pb)+uint32(_consts[16])))
	bm = m.Env.PyObject_VectorcallMethod(m, Pc, b+48, int32(-2147483647), kp)
	a = m.M
	Fn373(m, d)
	a = m.M
	if bm != 0 {
		goto gc
	}
	fH = 2459
	fI = i
	fJ = kp
l:
	Ga = 0
	rf = e
	rg = d
	rh = c
	ri = fH
	rj = fI
	rk = fJ
	rl = Ga
	rm = Ga
	rn = f
	goto aj
gc:
	Pd = m.G31
	if bm == Pd {
		goto bU
	}
	Pe = m.G30
	if bm == Pe {
		goto bU
	}
	Pf = m.G5
	if bm != Pf {
		goto gd
	}
bU:
	Pg = m.G31
	uY = base.B2i32(bm == Pg)
ge:
	uZ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < uZ {
		goto bV
	}
	u0 = uZ + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = u0
	if u0 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bV:
	if uY == 0 {
		goto gf
	}
	Ph = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(Ph)+uint32(_consts[10])))
	Pi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u2 = *(*int32)(unsafe.Add(a, uint32(Pi)+72))
	if u2 == 0 {
		goto gg
	}
	Pj = m.T0[u2].(func(*base.Module, int32, int32) int32)(m, d, u1)
	a = m.M
	cH = Pj
gh:
	if cH != 0 {
		goto gi
	}
	fH = 2460
	fI = i
	fJ = kp
	goto l
bW:
	V = 0
	il = e
	im = F4
	in = F5
	io = f
	ip = V
	iq = F6
	ir = V
	is = V
	it = V
	iu = V
	iv = V
	iw = V
	ix = V
	iy = V
	iz = V
	iA = V
	iB = V
	iC = V
	iD = V
	iE = V
	iF = F7
	iG = F8
	iH = V
	iI = F9
	goto v
bX:
	F3 = 0
	F4 = F0
	F5 = i
	F6 = F1
	F7 = F3
	F8 = F3
	F9 = F2
	goto bW
bY:
	H5 = FL
	H6 = FM
	H7 = FN
	H8 = FO
	H9 = FP
	Ia = FQ
	Ib = FR
	Ic = FS
	Id = FT
	Ie = FU
	If = FV
	Ig = FW
	Ih = FX
	Ii = FY
	Ij = FZ
	Ik = f
	goto bv
at:
	aC = 0
	FL = vr
	FM = aC
	FN = aC
	FO = aC
	FP = aC
	FQ = aC
	FR = aC
	FS = aC
	FT = aC
	FU = aC
	FV = aC
	FW = 0
	FX = aC
	FY = aC
	FZ = aC
	goto bY
bZ:
	pI = 0
	aS = e
	aT = d
	aU = c
	aV = b
	aW = Ft
	aX = Fu
	aY = f
	aZ = Fv
	a0 = Fw
	a1 = Fx
	a2 = pI
	a3 = Fy
	a4 = Fz
	a5 = FA
	a6 = FB
	a7 = FC
	a8 = FD
	a9 = FE
	ba = FF
	bb = FG
	bc = FH
	bd = FI
	be = pI
	bf = FJ
	bg = pI
	bh = FK
	goto c
b0:
	Ft = Fc
	Fu = Fd
	Fv = Fe
	Fw = Ff
	Fx = Fg
	Fy = Fh
	Fz = Fi
	FA = Fj
	FB = Fk
	FC = Fl
	FD = Fm
	FE = Fn
	FF = Fo
	FG = Fp
	FH = Fq
	FI = 0
	FJ = Fr
	FK = Fs
	goto bZ
b1:
	aQ = 0
	Fc = E6
	Fd = E7
	Fe = E8
	Ff = E9
	Fg = Fa
	Fh = aQ
	Fi = aQ
	Fj = aQ
	Fk = aQ
	Fl = aQ
	Fm = aQ
	Fn = aQ
	Fo = aQ
	Fp = aQ
	Fq = aQ
	Fr = aQ
	Fs = Fb
	goto b0
au:
	pH = 0
	Lt = e
	Lu = d
	Lv = c
	Lw = pF
	Lx = pG
	Ly = g
	Lz = pH
	LA = pH
	LB = pH
	LC = f
	goto aR
b2:
	IH = E2
	II = E3
	IJ = f
	IK = g
	IL = E4
	IM = 0
	IN = E5
	goto br
b3:
	E2 = EZ
	E3 = E0
	E4 = 0
	E5 = E1
	goto b2
b4:
	aB = 0
	il = e
	im = ER
	in = ES
	io = f
	ip = g
	iq = ET
	ir = aB
	is = aB
	it = aB
	iu = aB
	iv = aB
	iw = aB
	ix = aB
	iy = aB
	iz = aB
	iA = aB
	iB = aB
	iC = aB
	iD = aB
	iE = EU
	iF = EV
	iG = EW
	iH = EX
	iI = EY
	goto v
b5:
	pF = 2479
	pG = EQ
	goto au
b6:
	pF = 2480
	pG = EP
	goto au
b7:
	EO = 0
	ro = e
	rp = d
	rq = c
	rr = EK
	rs = EL
	rt = g
	ru = EO
	rv = EO
	rw = EM
	rx = EN
	ry = f
	goto ai
av:
	EK = pC
	EL = pD
	EM = aG
	EN = pE
	goto b7
b8:
	pC = 2486
	pD = EJ
	pE = 0
	goto av
b9:
	EI = 0
	d3 = e
	d4 = d
	d5 = c
	d6 = b
	d7 = Er
	d8 = Es
	d9 = f
	ea = g
	eb = EI
	ec = EI
	ed = Et
	ee = Eu
	ef = Ev
	eg = Ew
	eh = Ex
	ei = Ey
	ej = Ez
	ek = EA
	el = EB
	em = EC
	en = ED
	eo = EE
	ep = EF
	eq = EG
	er = EH
	goto z
ca:
	aJ = 0
	Er = Em
	Es = En
	Et = Eo
	Eu = Ep
	Ev = aJ
	Ew = aJ
	Ex = aJ
	Ey = aJ
	Ez = aJ
	EA = aJ
	EB = aJ
	EC = aJ
	ED = aJ
	EE = aJ
	EF = aJ
	EG = aJ
	EH = Eq
	goto b9
cb:
	pB = 0
	rz = e
	rA = d
	rB = c
	rC = Ek
	rD = El
	rE = g
	rF = pB
	rG = pB
	rH = h
	rI = pB
	rJ = nP
	rK = f
	goto ah
cc:
	EK = 2493
	EL = Q
	EM = h
	EN = 0
	goto b7
aw:
	mN = e
	mO = d
	mP = c
	mQ = pn
	mR = po
	mS = g
	mT = 0
	mU = pp
	mV = pq
	mW = pr
	mX = ps
	mY = pu
	mZ = pv
	m0 = pw
	m1 = px
	m2 = pz
	m3 = pA
	m4 = pt
	m5 = py
	m6 = f
	goto t
C:
	pn = lj
	po = v
	pp = k
	pq = h
	pr = l
	ps = n
	pt = o
	pu = p
	pv = q
	pw = r
	px = s
	py = t
	pz = u
	pA = lk
	goto aw
ax:
	Fc = o9
	Fd = pa
	Fe = g
	Ff = 0
	Fg = pb
	Fh = h
	Fi = pc
	Fj = pd
	Fk = pe
	Fl = pf
	Fm = pg
	Fn = ph
	Fo = pi
	Fp = pj
	Fq = pl
	Fr = pk
	Fs = pm
	goto b0
cd:
	da = e
	db = d
	dc = c
	dd = b
	de = DZ
	df = D0
	dg = f
	dh = g
	di = 0
	dj = D1
	dk = D2
	dl = h
	dm = D3
	dn = D4
	do = D5
	dp = D6
	dq = D7
	dr = D8
	ds = D9
	dt = Ea
	du = Ec
	dv = Ed
	dw = Ee
	dx = Eb
	dy = Ef
	dz = Eg
	dA = Eh
	dB = Ei
	dC = Ej
	goto w
m:
	DX = *(*int32)(unsafe.Add(a, uint32(bH)))
	if DX <= 1073741823 {
		goto gj
	}
	gR = e
	gS = d
	gT = c
	gU = b
	gV = bH
	co = f
	cp = ft
	cq = g
	cr = fu
	cs = fv
	ct = fw
	cu = fx
	cv = fy
	cw = fz
	cx = fA
	cy = fB
	cz = fC
	cA = fD
	cB = fE
	cC = fF
	cD = fG
	goto g
ce:
	m.Env.X_Py_Dealloc(m, DW)
	a = m.M
	bH = DH
	ft = DI
	fu = DJ
	fv = DK
	fw = DL
	fx = DM
	fy = DN
	fz = DO
	fA = DP
	fB = DQ
	fC = DR
	fD = DS
	fE = DT
	fF = DU
	fG = DV
	goto m
cf:
	DC = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < DC {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = DC + 1
gk:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bG
	DD = 0
	Vd = m.G1
	Ve = *(*int32)(unsafe.Add(a, uint32(Vd)+uint32(_consts[22])))
	li = m.Env.PyObject_VectorcallMethod(m, Ve, b+48, int32(-2147483646), DD)
	a = m.M
	Fn373(m, bG)
	a = m.M
	if li != 0 {
		goto gl
	}
	pn = 2564
	po = bG
	pp = hC
	pq = hD
	pr = hE
	ps = hF
	pt = hG
	pu = hH
	pv = hI
	pw = hJ
	px = hK
	py = hL
	pz = hM
	pA = DD
	goto aw
ay:
	hC = oY
	hD = h
	hE = oZ
	hF = o0
	hG = o1
	hH = o2
	hI = o3
	hJ = o4
	hK = o5
	hL = o6
	hM = o7
	bG = o8
	goto cf
cg:
	o9 = DA
	pa = v
	pb = k
	pc = l
	pd = n
	pe = o
	pf = p
	pg = q
	ph = r
	pi = s
	pj = t
	pk = u
	pl = 0
	pm = DB
	goto ax
ch:
	DA = 2533
	DB = Dz
	goto cg
ci:
	fr = 0
	da = e
	db = d
	dc = c
	dd = b
	de = Du
	df = v
	dg = f
	dh = g
	di = fr
	dj = k
	dk = Dv
	dl = h
	dm = l
	dn = n
	do = o
	dp = p
	dq = q
	dr = r
	ds = s
	dt = t
	du = fr
	dv = fr
	dw = fr
	dx = u
	dy = fr
	dz = Dw
	dA = Dx
	dB = fr
	dC = Dy
	goto w
az:
	Du = oU
	Dv = oV
	Dw = 0
	Dx = oW
	Dy = oX
	goto ci
cj:
	DA = 2534
	DB = bR
	goto cg
ck:
	Dt = 0
	se = e
	sf = d
	sg = c
	sh = b
	si = Dp
	sj = Ds
	sk = g
	sl = Dt
	sm = k
	sn = h
	so = l
	sp = n
	sq = p
	sr = q
	ss = r
	st = s
	su = u
	sv = Dq
	sw = Dt
	sx = Dr
	sy = o
	sz = t
	sA = f
	goto ae
cl:
	Dp = 2535
	Dq = aN
	Dr = 0
	Ds = v
	goto ck
cm:
	K5 = e
	K6 = d
	K7 = c
	K8 = b
	K9 = Dm
	La = Dn
	Lb = g
	Lc = 0
	Ld = k
	Le = h
	Lf = l
	Lg = n
	Lh = p
	Li = q
	Lj = r
	Lk = s
	Ll = u
	Lm = B
	Ln = j
	Lo = Do
	Lp = o
	Lq = t
	Lr = f
	goto e7
aA:
	Dm = oS
	Dn = af
	Do = oT
	goto cm
D:
	d3 = e
	d4 = d
	d5 = c
	d6 = b
	d7 = k1
	d8 = k2
	d9 = f
	ea = g
	eb = 0
	ec = k3
	ed = k4
	ee = h
	ef = k5
	eg = k6
	eh = k7
	ei = k8
	ej = k9
	ek = la
	el = lb
	em = lc
	en = le
	eo = lf
	ep = lg
	eq = ld
	er = lh
	goto z
cn:
	BH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < BH {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = BH + 1
gm:
	ox = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ox
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	TT = m.G1
	TU = *(*int32)(unsafe.Add(a, uint32(TT)+uint32(_consts[23])))
	j = m.Env.PyObject_VectorcallMethod(m, TU, b+48, int32(-2147483647), ox)
	a = m.M
	Fn373(m, c)
	a = m.M
	if j != 0 {
		goto gn
	}
	Dp = 2539
	Dq = B
	Dr = ox
	Ds = af
	goto ck
gp:
	TL = m.G1
	TM = *(*int32)(unsafe.Add(a, uint32(TL)+uint32(_consts[20])))
	fk = m.Env.PyNumber_Multiply(m, TM, aN)
	a = m.M
	if fk != 0 {
		goto gq
	}
	kJ = 0
	bW = e
	bX = d
	bY = c
	bZ = b
	b0 = or
	b1 = v
	b2 = f
	b3 = g
	b4 = kJ
	b5 = k
	b6 = kJ
	b7 = h
	b8 = l
	b9 = n
	ca = o
	cb = p
	cc = q
	cd = r
	ce = s
	cf = t
	cg = aN
	ch = AV
	ci = kJ
	cj = u
	ck = aO
	cl = bS
	cm = aj
	cn = kJ
	goto i
co:
	Be = 0
	pV = e
	pW = AW
	pX = AX
	pY = f
	pZ = g
	p0 = AY
	p1 = AZ
	p2 = A0
	p3 = A1
	p4 = A2
	p5 = A3
	p6 = A4
	p7 = A5
	p8 = A6
	p9 = A7
	qa = A8
	qb = A9
	qc = Ba
	qd = Be
	qe = Bb
	qf = Bc
	qg = Bd
	qh = Be
	goto as
aB:
	Ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Ah {
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Ah + 1
gr:
	kI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kI
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	Td = m.G1
	Te = *(*int32)(unsafe.Add(a, uint32(Td)+uint32(_consts[12])))
	bs = m.Env.PyObject_VectorcallMethod(m, Te, b+48, int32(-2147483647), kI)
	a = m.M
	Fn373(m, d)
	a = m.M
	if bs != 0 {
		goto gs
	}
	lj = 2530
	lk = kI
	goto C
cp:
	oq = 0
	LU = e
	LV = d
	LW = c
	LX = Af
	LY = Ag
	LZ = g
	L0 = oq
	L2 = oq
	L4 = h
	L6 = x
	Ma = w
	Mb = C
	Mc = y
	Md = bq
	Me = F
	Mf = A
	Mg = oq
	Mh = f
	goto aP
cq:
	kH = 0
	da = e
	db = d
	dc = c
	dd = b
	de = z7
	df = z8
	dg = f
	dh = g
	di = kH
	dj = fa
	dk = z9
	dl = h
	dm = x
	dn = w
	do = A
	dp = C
	dq = y
	dr = H
	ds = F
	dt = I
	du = kH
	dv = kH
	dw = kH
	dx = fb
	dy = Aa
	dz = Ab
	dA = Ac
	dB = Ad
	dC = Ae
	goto w
aC:
	kG = 0
	d3 = e
	d4 = d
	d5 = c
	d6 = b
	d7 = on
	d8 = oo
	d9 = f
	ea = g
	eb = kG
	ec = fa
	ed = op
	ee = h
	ef = x
	eg = w
	eh = A
	ei = C
	ej = y
	ek = H
	el = F
	em = I
	en = kG
	eo = kG
	ep = kG
	eq = fb
	er = U
	goto z
cr:
	ht = 0
	qE = e
	qF = d
	qG = c
	qH = b
	qI = zO
	qJ = zP
	qK = f
	qL = zQ
	qM = zR
	qN = zS
	qO = ht
	qP = zT
	qQ = zU
	qR = zV
	qS = zW
	qT = zX
	qU = zY
	qV = zZ
	qW = z0
	qX = z1
	qY = z2
	qZ = z3
	q0 = z4
	q1 = z5
	q2 = ht
	q3 = ht
	q4 = ht
	q5 = ht
	q6 = z6
	goto fe
gd:
	uW = 0
	uX = m.Env.PyObject_IsTrue(m, bm)
	a = m.M
	if uW <= uX {
		uY = uX
		goto ge
	}
	Z = 0
	zO = 2459
	zP = i
	zQ = Z
	zR = uW
	zS = Z
	zT = Z
	zU = Z
	zV = Z
	zW = Z
	zX = Z
	zY = Z
	zZ = Z
	z0 = Z
	z1 = Z
	z2 = Z
	z3 = Z
	z4 = Z
	z5 = Z
	z6 = bm
	goto cr
aD:
	w7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w7 {
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w7 + 1
gt:
	QO = m.G1
	w8 = *(*int32)(unsafe.Add(a, uint32(QO)+uint32(_consts[24])))
	QP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w9 = *(*int32)(unsafe.Add(a, uint32(QP)+72))
	if w9 == 0 {
		goto gu
	}
	QQ = m.T0[w9].(func(*base.Module, int32, int32) int32)(m, c, w8)
	a = m.M
	cN = QQ
gv:
	QS = m.G5
	if cN != 0 {
		goto gw
	}
	Em = 2490
	En = QS
	Eo = 0
	Ep = h
	Eq = e
	goto ca
n:
	bo = 0
	QN = m.G5
	if e8 != QN {
		hC = bo
		hD = e7
		hE = bo
		hF = bo
		hG = bo
		hH = bo
		hI = bo
		hJ = bo
		hK = bo
		hL = bo
		hM = bo
		bG = e8
		goto cf
	}
	h = e7
	goto aD
cs:
	QM = m.G5
	m.Env.X_Py_Dealloc(m, QM)
	a = m.M
	e7 = w5
	e8 = w6
	goto n
gx:
	wA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < wA {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = wA + 1
gy:
	ks = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ks
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	Qn = m.G1
	Qo = *(*int32)(unsafe.Add(a, uint32(Qn)+uint32(_consts[25])))
	aG = m.Env.PyObject_VectorcallMethod(m, Qo, b+48, int32(-2147483647), ks)
	a = m.M
	Fn373(m, c)
	a = m.M
	Qp = m.G5
	if aG != 0 {
		goto gz
	}
	nK = 0
	ro = e
	rp = d
	rq = c
	rr = 2484
	rs = Qp
	rt = g
	ru = nK
	rv = nK
	rw = nK
	rx = ks
	ry = f
	goto ai
gA:
	Qd = m.G1
	Qe = *(*int32)(unsafe.Add(a, uint32(Qd)+uint32(_consts[11])))
	wj = 0
	Qf = m.G5
	hb = Fn552(m, cM, Qe, 1, wj)
	a = m.M
	if hb != 0 {
		goto gB
	}
	aa = 0
	Kg = e
	Kh = cL
	Ki = wa
	Kj = Qf
	Kk = f
	Kl = wj
	Km = g
	Kn = aa
	Ko = aa
	Kp = aa
	Kq = aa
	Kr = aa
	Ks = aa
	Kt = aa
	Ku = aa
	Kv = aa
	Kw = aa
	Kx = aa
	Ky = aa
	Kz = aa
	KA = aa
	KB = cM
	KC = aL
	KD = aa
	goto fd
ct:
	aA = 0
	lq = e
	lr = wc
	ls = wd
	lt = we
	lu = f
	lv = wf
	lw = wg
	lx = wh
	ly = aA
	lz = aA
	lA = aA
	lB = aA
	lC = aA
	lD = aA
	lE = aA
	lF = aA
	lG = aA
	lH = aA
	lI = aA
	lJ = aA
	lK = wi
	lL = aA
	goto aq
gC:
	PF = m.G5
	vE = 0
	g = Fn595(m, cJ, e2, vE)
	a = m.M
	if g != 0 {
		goto gD
	}
	F4 = 2475
	F5 = PF
	F6 = vE
	F7 = 0
	F8 = cJ
	F9 = e2
	goto bW
cu:
	vD = 0
	E6 = vz
	E7 = vA
	E8 = vD
	E9 = vB
	Fa = vD
	Fb = vC
	goto b1
gf:
	Px = m.G5
	vu = *(*int32)(unsafe.Add(a, uint32(Px)))
	if 1073741823 < vu {
		goto gE
	}
	Py = m.G5
	*(*int32)(unsafe.Add(a, uint32(Py))) = vu + 1
gE:
	vv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < vv {
		goto cv
	}
	vw = vv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = vw
	if vw != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
cv:
	vx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < vx {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = vx + 1
gF:
	nC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nC
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	Pz = m.G1
	PA = *(*int32)(unsafe.Add(a, uint32(Pz)+uint32(_consts[26])))
	cJ = m.Env.PyObject_VectorcallMethod(m, PA, b+48, int32(-2147483647), nC)
	a = m.M
	Fn373(m, e)
	a = m.M
	PB = m.G5
	if cJ != 0 {
		goto gG
	}
	fH = 2475
	fI = PB
	fJ = nC
	goto l
gg:
	Pk = m.Env.PyObject_GetAttr(m, d, u1)
	a = m.M
	cH = Pk
	goto gh
gi:
	u3 = 0
	Pl = m.G1
	Pm = *(*int32)(unsafe.Add(a, uint32(Pl)+uint32(_consts[17])))
	cI = Fn616(m, cH, Pm, u3)
	a = m.M
	if cI == 0 {
		F0 = 2460
		F1 = u3
		F2 = cH
		goto bX
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < u4 {
		goto cw
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = u5
	if u5 != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
cw:
	u6 = 2460
	Pn = m.G1
	Po = *(*int32)(unsafe.Add(a, uint32(Pn)+uint32(_consts[17])))
	e0 = Fn618(m, f, Po)
	a = m.M
	if e0 == 0 {
		u7 = 0
		fS = e
		fT = cI
		fU = u6
		fV = f
		fW = u7
		fX = u7
		goto k
	}
	u8 = 0
	u9 = Fn397(m, cI, e0)
	a = m.M
	if !(u8 <= u9) {
		va = 0
		wc = cI
		wd = u6
		we = i
		wf = u8
		wg = va
		wh = va
		wi = e0
		goto ct
	}
	vb = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < vb {
		goto cx
	}
	vc = vb + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = vc
	if vc != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
cx:
	vd = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < vd {
		goto cy
	}
	ve = vd + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = ve
	if ve != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
cy:
	if u9 == 0 {
		goto gH
	}
	Pp = m.G1
	Pq = *(*int32)(unsafe.Add(a, uint32(Pp)+uint32(_consts[18])))
	bB = Fn387(m, Pq)
	a = m.M
	if bB != 0 {
		goto gI
	}
	fH = 2461
	fI = i
	fJ = 0
	goto l
gH:
	Pv = m.G1
	Pw = *(*int32)(unsafe.Add(a, uint32(Pv)+uint32(_consts[19])))
	e1 = Fn387(m, Pw)
	a = m.M
	if e1 != 0 {
		goto gJ
	}
	fH = 2463
	fI = i
	fJ = 0
	goto l
gI:
	g8 = m.Env.PyLong_FromLong(m, aE)
	a = m.M
	if g8 == 0 {
		vz = 2461
		vA = i
		vB = 0
		vC = bB
		goto cu
	}
	Pr = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	Ps = m.G43
	if Pr == Ps {
		goto gK
	}
	vj = b + 48 | 4
	nA = 0
	vk = -2147483645
	g9 = bB
gL:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nA
	vl = m.G1
	Pt = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Pt
	Pu = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Pu
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g8
	vm = Fn404(m, g9, vj, vk)
	a = m.M
	Fn373(m, nA)
	a = m.M
	vn = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < vn {
		goto cz
	}
	vo = vn + -1
	*(*int32)(unsafe.Add(a, uint32(g8))) = vo
	if vo != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
cz:
	vp = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < vp {
		goto cA
	}
	vq = vp + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = vq
	if vq != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
cA:
	nB = 0
	if vm == nB {
		goto gM
	}
	ay = 0
	FL = vm
	FM = nB
	FN = ay
	FO = ay
	FP = ay
	FQ = ay
	FR = ay
	FS = ay
	FT = ay
	FU = ay
	FV = ay
	FW = ay
	FX = ay
	FY = ay
	FZ = ay
	goto bY
gK:
	ny = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	nz = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	vf = *(*int32)(unsafe.Add(a, uint32(nz)))
	if 1073741823 < vf {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(nz))) = vf + 1
gN:
	vg = *(*int32)(unsafe.Add(a, uint32(ny)))
	if 1073741823 < vg {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(ny))) = vg + 1
gO:
	vh = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < vh {
		goto cB
	}
	vi = vh + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = vi
	if vi != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
cB:
	vj = b + 48
	nA = nz
	vk = 4
	g9 = ny
	goto gL
gM:
	fH = 2461
	fI = i
	fJ = nB
	goto l
gJ:
	vr = Fn543(m, e1, aE, 1)
	a = m.M
	if vr == 0 {
		F0 = 2463
		F1 = 0
		F2 = e1
		goto bX
	}
	vs = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < vs {
		goto at
	}
	vt = vs + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = vt
	if vt != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
	goto at
gG:
	vy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < vy {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = vy + 1
gP:
	nD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nD
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	PC = m.G1
	PD = *(*int32)(unsafe.Add(a, uint32(PC)+uint32(_consts[21])))
	e2 = m.Env.PyObject_VectorcallMethod(m, PD, b+48, int32(-2147483647), nD)
	a = m.M
	Fn373(m, d)
	a = m.M
	PE = m.G5
	if e2 != 0 {
		goto gC
	}
	vz = 2475
	vA = PE
	vB = nD
	vC = cJ
	goto cu
gD:
	vF = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < vF {
		goto cC
	}
	vG = vF + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = vG
	if vG != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
cC:
	vH = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < vH {
		goto cD
	}
	vI = vH + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = vI
	if vI != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
cD:
	PG = m.G1
	PH = *(*int32)(unsafe.Add(a, uint32(PG)+uint32(_consts[17])))
	PI = m.G5
	bM = Fn594(m, f, PH)
	a = m.M
	if bM == 0 {
		pF = 2476
		pG = PI
		goto au
	}
	PJ = m.G1
	vJ = *(*int32)(unsafe.Add(a, uint32(PJ)+uint32(_consts[10])))
	PK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	vK = *(*int32)(unsafe.Add(a, uint32(PK)+72))
	if vK == 0 {
		goto gQ
	}
	PL = m.T0[vK].(func(*base.Module, int32, int32) int32)(m, d, vJ)
	a = m.M
	cK = PL
gR:
	PN = m.G5
	if cK != 0 {
		goto gS
	}
	EZ = 2476
	E0 = PN
	E1 = bM
	goto b3
gQ:
	PM = m.Env.PyObject_GetAttr(m, d, vJ)
	a = m.M
	cK = PM
	goto gR
gS:
	PO = m.G1
	PP = *(*int32)(unsafe.Add(a, uint32(PO)+uint32(_consts[17])))
	PQ = m.G5
	vL = 0
	e3 = Fn616(m, cK, PP, vL)
	a = m.M
	if e3 == 0 {
		nE = 0
		ER = 2476
		ES = PQ
		ET = vL
		EU = bM
		EV = nE
		EW = nE
		EX = nE
		EY = cK
		goto b4
	}
	vM = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < vM {
		goto cE
	}
	vN = vM + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = vN
	if vN != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
cE:
	vO = 0
	vP = Fn397(m, bM, e3)
	a = m.M
	PR = m.G5
	if !(vO <= vP) {
		az = 0
		AW = 2476
		AX = PR
		AY = vO
		AZ = az
		A0 = az
		A1 = az
		A2 = az
		A3 = az
		A4 = az
		A5 = az
		A6 = az
		A7 = az
		A8 = az
		A9 = az
		Ba = az
		Bb = az
		Bc = bM
		Bd = e3
		goto co
	}
	vQ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < vQ {
		goto cF
	}
	vR = vQ + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = vR
	if vR != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
cF:
	vS = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < vS {
		goto cG
	}
	vT = vS + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = vT
	if vT != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
cG:
	if vP == 0 {
		goto gx
	}
	PS = m.G1
	vU = *(*int32)(unsafe.Add(a, uint32(PS)+uint32(_consts[27])))
	PT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vV = *(*int32)(unsafe.Add(a, uint32(PT)+72))
	if vV == 0 {
		goto gT
	}
	PU = m.T0[vV].(func(*base.Module, int32, int32) int32)(m, c, vU)
	a = m.M
	aF = PU
gU:
	PW = m.G5
	if aF == 0 {
		EQ = PW
		goto b5
	}
	PX = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	PY = m.G17
	if PX != PY {
		goto gV
	}
	vW = *(*int32)(unsafe.Add(a, uint32(aF)))
	if vW <= 1073741823 {
		goto gW
	}
	bN = aF
aE:
	v1 = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	P1 = m.G5
	if v1 != -1 {
		goto gX
	}
	EZ = 2479
	E0 = P1
	E1 = bN
	goto b3
gT:
	PV = m.Env.PyObject_GetAttr(m, c, vU)
	a = m.M
	aF = PV
	goto gU
cH:
	if 1073741823 < nF {
		bN = kq
		goto aE
	}
	v0 = nF + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = v0
	if v0 != 0 {
		bN = kq
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	bN = kq
	goto aE
gV:
	PZ = m.G5
	vY = m.Env.PyObject_Str(m, aF)
	a = m.M
	if vY != 0 {
		goto gY
	}
	vZ = 0
	E6 = 2479
	E7 = PZ
	E8 = g
	E9 = vZ
	Fa = vZ
	Fb = aF
	goto b1
gW:
	vX = vW + 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = vX
	nF = vX
	kq = aF
	goto cH
gY:
	P0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	nF = P0
	kq = vY
	goto cH
gX:
	v2 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < v2 {
		goto cI
	}
	v3 = v2 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = v3
	if v3 != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
cI:
	P2 = m.G5
	e4 = m.Env.PyLong_FromSsize_t(m, v1)
	a = m.M
	if e4 == 0 {
		EQ = P2
		goto b5
	}
	v4 = 0
	v5 = Fn600(m, g, e4)
	a = m.M
	P3 = m.G5
	if !(v4 <= v5) {
		E2 = 2479
		E3 = P3
		E4 = v4
		E5 = e4
		goto b2
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < v6 {
		goto cJ
	}
	v7 = v6 + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = v7
	if v7 != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
cJ:
	if v5 == 0 {
		h = 0
		goto aD
	}
	P4 = m.G1
	P5 = *(*int32)(unsafe.Add(a, uint32(P4)+uint32(_consts[18])))
	P6 = m.G5
	aL = Fn387(m, P5)
	a = m.M
	if aL == 0 {
		EP = P6
		goto b6
	}
	P7 = m.G5
	cL = m.Env.PyLong_FromLong(m, aE)
	a = m.M
	if cL == 0 {
		ha = 0
		ER = 2480
		ES = P7
		ET = ha
		EU = ha
		EV = ha
		EW = ha
		EX = ha
		EY = aL
		goto b4
	}
	P8 = m.G1
	v8 = *(*int32)(unsafe.Add(a, uint32(P8)+uint32(_consts[27])))
	P9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v9 = *(*int32)(unsafe.Add(a, uint32(P9)+72))
	if v9 == 0 {
		goto gZ
	}
	Qa = m.T0[v9].(func(*base.Module, int32, int32) int32)(m, c, v8)
	a = m.M
	cM = Qa
g0:
	wa = 2480
	Qc = m.G5
	if cM != 0 {
		goto gA
	}
	wb = 0
	wc = cL
	wd = wa
	we = Qc
	wf = wb
	wg = g
	wh = wb
	wi = aL
	goto ct
gZ:
	Qb = m.Env.PyObject_GetAttr(m, c, v8)
	a = m.M
	cM = Qb
	goto g0
gB:
	wk = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < wk {
		goto cK
	}
	wl = wk + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = wl
	if wl != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
cK:
	Qg = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	Qh = m.G43
	if Qg == Qh {
		goto g1
	}
	nI = 0
	wq = b + 48 | 4
	wr = -2147483645
	hc = aL
g2:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nI
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hb
	Qi = m.G1
	Qj = *(*int32)(unsafe.Add(a, uint32(Qi)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Qj
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cL
	kr = Fn404(m, hc, wq, wr)
	a = m.M
	Fn373(m, nI)
	a = m.M
	ws = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < ws {
		goto cL
	}
	wt = ws + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = wt
	if wt != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
cL:
	wu = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < wu {
		goto cM
	}
	wv = wu + -1
	*(*int32)(unsafe.Add(a, uint32(hb))) = wv
	if wv != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
cM:
	ww = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < ww {
		goto cN
	}
	wx = ww + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = wx
	if wx != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
cN:
	Qk = m.G5
	if kr == 0 {
		EP = Qk
		goto b6
	}
	Ql = m.G5
	wy = *(*int32)(unsafe.Add(a, uint32(Ql)))
	if 1073741823 < wy {
		e7 = 0
		e8 = kr
		goto n
	}
	Qm = m.G5
	wz = wy + -1
	*(*int32)(unsafe.Add(a, uint32(Qm))) = wz
	nJ = 0
	if wz == nJ {
		w5 = nJ
		w6 = kr
		goto cs
	}
	e7 = nJ
	e8 = kr
	goto n
g1:
	nG = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	nH = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	wm = *(*int32)(unsafe.Add(a, uint32(nH)))
	if 1073741823 < wm {
		goto g3
	}
	*(*int32)(unsafe.Add(a, uint32(nH))) = wm + 1
g3:
	wn = *(*int32)(unsafe.Add(a, uint32(nG)))
	if 1073741823 < wn {
		goto g4
	}
	*(*int32)(unsafe.Add(a, uint32(nG))) = wn + 1
g4:
	wo = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < wo {
		goto cO
	}
	wp = wo + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = wp
	if wp != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
cO:
	nI = nH
	wq = b + 48
	wr = 4
	hc = nG
	goto g2
gz:
	Qq = m.G5
	aM = m.Env.PyNumber_Negative(m, aG)
	a = m.M
	if aM == 0 {
		pC = 2485
		pD = Qq
		pE = ks
		goto av
	}
	Qr = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	Qs = m.G17
	if Qr != Qs {
		goto g5
	}
	wB = *(*int32)(unsafe.Add(a, uint32(aM)))
	if wB <= 1073741823 {
		goto g6
	}
	bO = aM
aF:
	wG = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	Qv = m.G5
	if wG != -1 {
		goto g7
	}
	wL = Qv
	wM = 0
	wN = bO
g8:
	T = 0
	il = e
	im = 2485
	in = wL
	io = f
	ip = g
	iq = wM
	ir = aG
	is = T
	it = T
	iu = T
	iv = T
	iw = T
	ix = T
	iy = T
	iz = T
	iA = T
	iB = T
	iC = T
	iD = T
	iE = T
	iF = T
	iG = T
	iH = T
	iI = wN
	goto v
cP:
	if 1073741823 < nL {
		bO = kt
		goto aF
	}
	wF = nL + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = wF
	if wF != 0 {
		bO = kt
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	bO = kt
	goto aF
g5:
	Qt = m.G5
	wD = m.Env.PyObject_Str(m, aM)
	a = m.M
	if wD != 0 {
		goto g9
	}
	wE = 0
	IO = 2485
	IP = Qt
	IQ = f
	IR = g
	IS = wE
	IT = wE
	IU = aG
	IV = aM
	goto bq
g6:
	wC = wB + 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = wC
	nL = wC
	kt = aM
	goto cP
g9:
	Qu = *(*int32)(unsafe.Add(a, uint32(aM)))
	nL = Qu
	kt = wD
	goto cP
ha:
	wO = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < wO {
		goto cQ
	}
	wP = wO + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = wP
	if wP != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
cQ:
	if wK == 0 {
		h = aG
		goto aD
	}
	Qy = m.G1
	Qz = *(*int32)(unsafe.Add(a, uint32(Qy)+uint32(_consts[18])))
	QA = m.G5
	bn = Fn387(m, Qz)
	a = m.M
	if bn == 0 {
		EJ = QA
		goto b8
	}
	QB = m.G5
	e6 = m.Env.PyLong_FromLong(m, aE)
	a = m.M
	if e6 != 0 {
		goto hb
	}
	Em = 2486
	En = QB
	Eo = 0
	Ep = aG
	Eq = bn
	goto ca
g7:
	wH = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < wH {
		goto cR
	}
	wI = wH + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = wI
	if wI != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
cR:
	Qw = m.G5
	e5 = m.Env.PyLong_FromSsize_t(m, wG)
	a = m.M
	if e5 == 0 {
		pC = 2485
		pD = Qw
		pE = 0
		goto av
	}
	wJ = 0
	wK = Fn600(m, g, e5)
	a = m.M
	Qx = m.G5
	if wJ <= wK {
		goto ha
	}
	wL = Qx
	wM = wJ
	wN = e5
	goto g8
hb:
	QC = m.G1
	QD = *(*int32)(unsafe.Add(a, uint32(QC)+uint32(_consts[11])))
	wQ = 0
	QE = m.G5
	hd = Fn398(m, aG, QD, 1, wQ)
	a = m.M
	if hd == 0 {
		ab = 0
		Hj = e6
		Hk = 2486
		Hl = QE
		Hm = f
		Hn = ab
		Ho = g
		Hp = wQ
		Hq = aG
		Hr = ab
		Hs = ab
		Ht = ab
		Hu = ab
		Hv = ab
		Hw = ab
		Hx = ab
		Hy = ab
		Hz = ab
		HA = ab
		HB = ab
		HC = ab
		HD = bn
		HE = ab
		HF = ab
		goto bQ
	}
	QF = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	QG = m.G43
	if QF == QG {
		goto hc
	}
	nO = 0
	wV = b + 48 | 4
	wW = -2147483645
	he = bn
hd:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nO
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hd
	QH = m.G1
	QI = *(*int32)(unsafe.Add(a, uint32(QH)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = QI
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e6
	ku = Fn404(m, he, wV, wW)
	a = m.M
	Fn373(m, nO)
	a = m.M
	wX = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < wX {
		goto cS
	}
	wY = wX + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = wY
	if wY != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
cS:
	wZ = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < wZ {
		goto cT
	}
	w0 = wZ + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = w0
	if w0 != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
cT:
	w1 = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < w1 {
		goto cU
	}
	w2 = w1 + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = w2
	if w2 != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
cU:
	QJ = m.G5
	if ku == 0 {
		EJ = QJ
		goto b8
	}
	QK = m.G5
	w3 = *(*int32)(unsafe.Add(a, uint32(QK)))
	if 1073741823 < w3 {
		e7 = aG
		e8 = ku
		goto n
	}
	QL = m.G5
	w4 = w3 + -1
	*(*int32)(unsafe.Add(a, uint32(QL))) = w4
	if w4 != 0 {
		e7 = aG
		e8 = ku
		goto n
	}
	w5 = aG
	w6 = ku
	goto cs
hc:
	nM = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	nN = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	wR = *(*int32)(unsafe.Add(a, uint32(nN)))
	if 1073741823 < wR {
		goto he
	}
	*(*int32)(unsafe.Add(a, uint32(nN))) = wR + 1
he:
	wS = *(*int32)(unsafe.Add(a, uint32(nM)))
	if 1073741823 < wS {
		goto hf
	}
	*(*int32)(unsafe.Add(a, uint32(nM))) = wS + 1
hf:
	wT = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < wT {
		goto cV
	}
	wU = wT + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = wU
	if wU != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
cV:
	nO = nN
	wV = b + 48
	wW = 4
	he = nM
	goto hd
gu:
	QR = m.Env.PyObject_GetAttr(m, c, w8)
	a = m.M
	cN = QR
	goto gv
gw:
	QT = m.G1
	QU = *(*int32)(unsafe.Add(a, uint32(QT)+uint32(_consts[11])))
	xa = 0
	QV = m.G5
	hf = Fn552(m, cN, QU, 1, xa)
	a = m.M
	if hf == 0 {
		ai = 0
		aS = e
		aT = d
		aU = c
		aV = b
		aW = 2490
		aX = QV
		aY = f
		aZ = g
		a0 = ai
		a1 = ai
		a2 = ai
		a3 = h
		a4 = xa
		a5 = ai
		a6 = ai
		a7 = ai
		a8 = ai
		a9 = ai
		ba = ai
		bb = ai
		bc = ai
		bd = ai
		be = ai
		bf = ai
		bg = e
		bh = cN
		goto c
	}
	xb = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < xb {
		goto cW
	}
	xc = xb + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = xc
	if xc != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	QW = m.G1
	QX = *(*int32)(unsafe.Add(a, uint32(QW)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hf
	nP = 0
	Q = m.Env.PyObject_VectorcallMethod(m, QX, b+48, int32(-2147483645), nP)
	a = m.M
	Fn373(m, e)
	a = m.M
	xd = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < xd {
		goto cX
	}
	xe = xd + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = xe
	if xe != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
cX:
	QY = m.G5
	if Q == 0 {
		Ek = 2490
		El = QY
		goto cb
	}
	QZ = m.G5
	xf = *(*int32)(unsafe.Add(a, uint32(QZ)))
	if 1073741823 < xf {
		goto cY
	}
	Q0 = m.G5
	xg = xf + -1
	*(*int32)(unsafe.Add(a, uint32(Q0))) = xg
	if xg != 0 {
		goto cY
	}
	Q1 = m.G5
	m.Env.X_Py_Dealloc(m, Q1)
	a = m.M
cY:
	Q2 = m.G5
	if Q == Q2 {
		goto cZ
	}
	if aE != 0 {
		goto hg
	}
	xz = 0
	xA = Q
hh:
	bC = 0
	k = xz
	l = bC
	n = bC
	o = bC
	p = bC
	q = bC
	r = bC
	s = bC
	t = bC
	u = bC
	v = xA
	goto aB
cZ:
	Ri = m.G1
	xB = *(*int32)(unsafe.Add(a, uint32(Ri)+uint32(_consts[24])))
	Rj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xC = *(*int32)(unsafe.Add(a, uint32(Rj)+72))
	if xC == 0 {
		goto hi
	}
	Rk = m.T0[xC].(func(*base.Module, int32, int32) int32)(m, c, xB)
	a = m.M
	x = Rk
hj:
	Rm = m.G5
	if x != 0 {
		goto hk
	}
	Ek = 2498
	El = Rm
	goto cb
hg:
	Q3 = m.G1
	Q4 = *(*int32)(unsafe.Add(a, uint32(Q3)+uint32(_consts[18])))
	bp = Fn387(m, Q4)
	a = m.M
	if bp == 0 {
		goto cc
	}
	Q5 = m.G1
	xh = *(*int32)(unsafe.Add(a, uint32(Q5)+uint32(_consts[30])))
	Q6 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	xi = *(*int32)(unsafe.Add(a, uint32(Q6)+72))
	if xi == 0 {
		goto hl
	}
	Q7 = m.T0[xi].(func(*base.Module, int32, int32) int32)(m, Q, xh)
	a = m.M
	cO = Q7
hm:
	if cO != 0 {
		goto hn
	}
	ac = 0
	d3 = e
	d4 = d
	d5 = c
	d6 = b
	d7 = 2493
	d8 = Q
	d9 = f
	ea = g
	eb = ac
	ec = ac
	ed = ac
	ee = h
	ef = ac
	eg = ac
	eh = ac
	ei = ac
	ej = ac
	ek = ac
	el = ac
	em = ac
	en = ac
	eo = ac
	ep = ac
	eq = ac
	er = bp
	goto z
hl:
	Q8 = m.Env.PyObject_GetAttr(m, Q, xh)
	a = m.M
	cO = Q8
	goto hm
hn:
	Q9 = m.G1
	xj = *(*int32)(unsafe.Add(a, uint32(Q9)+uint32(_consts[31])))
	Ra = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	xk = *(*int32)(unsafe.Add(a, uint32(Ra)+72))
	if xk == 0 {
		goto ho
	}
	Rb = m.T0[xk].(func(*base.Module, int32, int32) int32)(m, Q, xj)
	a = m.M
	e9 = Rb
hp:
	if e9 != 0 {
		goto hq
	}
	ad = 0
	aS = e
	aT = d
	aU = c
	aV = b
	aW = 2493
	aX = Q
	aY = f
	aZ = g
	a0 = ad
	a1 = ad
	a2 = ad
	a3 = h
	a4 = ad
	a5 = ad
	a6 = ad
	a7 = ad
	a8 = ad
	a9 = ad
	ba = ad
	bb = ad
	bc = ad
	bd = ad
	be = ad
	bf = ad
	bg = bp
	bh = cO
	goto c
ho:
	Rc = m.Env.PyObject_GetAttr(m, Q, xj)
	a = m.M
	e9 = Rc
	goto hp
hq:
	Rd = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	Re = m.G43
	if Rd == Re {
		goto hr
	}
	nS = 0
	xp = b + 48 | 4
	xq = -2147483645
	hg = bp
hs:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nS
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e9
	Rf = m.G1
	Rg = *(*int32)(unsafe.Add(a, uint32(Rf)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Rg
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cO
	nT = Fn404(m, hg, xp, xq)
	a = m.M
	Fn373(m, nS)
	a = m.M
	xr = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < xr {
		goto c0
	}
	xs = xr + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = xs
	if xs != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
c0:
	xt = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < xt {
		goto c1
	}
	xu = xt + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = xu
	if xu != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
c1:
	xv = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < xv {
		goto c2
	}
	xw = xv + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = xw
	if xw != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
c2:
	if nT == 0 {
		goto cc
	}
	xx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < xx {
		goto c3
	}
	xy = xx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = xy
	if xy != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
c3:
	Rh = m.G5
	if nT == Rh {
		goto cZ
	}
	xz = 0
	xA = nT
	goto hh
hr:
	nQ = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	nR = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	xl = *(*int32)(unsafe.Add(a, uint32(nR)))
	if 1073741823 < xl {
		goto ht
	}
	*(*int32)(unsafe.Add(a, uint32(nR))) = xl + 1
ht:
	xm = *(*int32)(unsafe.Add(a, uint32(nQ)))
	if 1073741823 < xm {
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(nQ))) = xm + 1
hu:
	xn = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < xn {
		goto c4
	}
	xo = xn + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = xo
	if xo != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
c4:
	nS = nR
	xp = b + 48
	xq = 4
	hg = nQ
	goto hs
hi:
	Rl = m.Env.PyObject_GetAttr(m, c, xB)
	a = m.M
	x = Rl
	goto hj
hk:
	Rn = m.G1
	Ro = *(*int32)(unsafe.Add(a, uint32(Rn)+uint32(_consts[32])))
	xD = 2499
	Rp = m.G5
	bP = Fn387(m, Ro)
	a = m.M
	if bP == 0 {
		xE = 0
		rz = e
		rA = d
		rB = c
		rC = xD
		rD = Rp
		rE = g
		rF = xE
		rG = xE
		rH = h
		rI = x
		rJ = nP
		rK = f
		goto ah
	}
	Rq = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	Rr = m.G43
	if Rq == Rr {
		goto hv
	}
	hh = bP
	nW = 0
	xJ = b + 52
	xK = -2147483647
hw:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nW
	w = Fn404(m, hh, xJ, xK)
	a = m.M
	Fn373(m, nW)
	a = m.M
	xL = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < xL {
		goto c5
	}
	xM = xL + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = xM
	if xM != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
c5:
	xN = 0
	Rs = m.G5
	if w != 0 {
		goto hx
	}
	nX = 0
	rL = e
	rM = d
	rN = c
	rO = xD
	rP = Rs
	rQ = g
	rR = nX
	rS = nX
	rT = h
	rU = x
	rV = nX
	rW = xN
	rX = f
	goto ag
hv:
	nU = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	nV = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	xF = *(*int32)(unsafe.Add(a, uint32(nV)))
	if 1073741823 < xF {
		goto hy
	}
	*(*int32)(unsafe.Add(a, uint32(nV))) = xF + 1
hy:
	xG = *(*int32)(unsafe.Add(a, uint32(nU)))
	if 1073741823 < xG {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(nU))) = xG + 1
hz:
	xH = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < xH {
		goto c6
	}
	xI = xH + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = xI
	if xI != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
c6:
	hh = nU
	nW = nV
	xJ = b + 48
	xK = 2
	goto hw
hx:
	Rt = m.G1
	xO = *(*int32)(unsafe.Add(a, uint32(Rt)+uint32(_consts[33])))
	Ru = *(*int32)(unsafe.Add(a, uint32(w)+4))
	xP = *(*int32)(unsafe.Add(a, uint32(Ru)+72))
	if xP == 0 {
		goto hA
	}
	Rv = m.T0[xP].(func(*base.Module, int32, int32) int32)(m, w, xO)
	a = m.M
	A = Rv
hB:
	Rx = m.G5
	if A != 0 {
		goto hC
	}
	xQ = 0
	rL = e
	rM = d
	rN = c
	rO = 2500
	rP = Rx
	rQ = g
	rR = xQ
	rS = xQ
	rT = h
	rU = x
	rV = w
	rW = xN
	rX = f
	goto ag
hA:
	Rw = m.Env.PyObject_GetAttr(m, w, xO)
	a = m.M
	A = Rw
	goto hB
hC:
	Ry = m.G1
	xR = *(*int32)(unsafe.Add(a, uint32(Ry)+uint32(_consts[34])))
	Rz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	xS = *(*int32)(unsafe.Add(a, uint32(Rz)+72))
	if xS == 0 {
		goto hD
	}
	RA = m.T0[xS].(func(*base.Module, int32, int32) int32)(m, w, xR)
	a = m.M
	C = RA
hE:
	RC = m.G5
	if C != 0 {
		goto hF
	}
	ae = 0
	il = e
	im = 2500
	in = RC
	io = f
	ip = g
	iq = ae
	ir = h
	is = x
	it = w
	iu = ae
	iv = ae
	iw = ae
	ix = ae
	iy = ae
	iz = ae
	iA = ae
	iB = ae
	iC = ae
	iD = ae
	iE = ae
	iF = ae
	iG = ae
	iH = ae
	iI = A
	goto v
hD:
	RB = m.Env.PyObject_GetAttr(m, w, xR)
	a = m.M
	C = RB
	goto hE
hF:
	RD = m.G1
	RE = *(*int32)(unsafe.Add(a, uint32(RD)+uint32(_consts[32])))
	xT = 2501
	RF = m.G5
	bQ = Fn387(m, RE)
	a = m.M
	if bQ == 0 {
		nY = 0
		LE = e
		LF = d
		LG = c
		LH = xT
		LI = RF
		LJ = g
		LK = nY
		LL = nY
		LM = h
		LN = x
		LO = w
		LP = C
		LQ = nY
		LR = A
		LS = f
		goto aQ
	}
	RG = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	RH = m.G43
	if RG == RH {
		goto hG
	}
	hi = bQ
	n1 = 0
	xY = b + 52
	xZ = -2147483647
hH:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n1
	y = Fn404(m, hi, xY, xZ)
	a = m.M
	Fn373(m, n1)
	a = m.M
	x0 = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < x0 {
		goto c7
	}
	x1 = x0 + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = x1
	if x1 != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
c7:
	x2 = 0
	RI = m.G5
	if y != 0 {
		goto hI
	}
	n2 = 0
	rY = e
	rZ = d
	r0 = c
	r1 = xT
	r2 = RI
	r3 = g
	r4 = n2
	r5 = n2
	r6 = h
	r7 = x
	r8 = w
	r9 = C
	sa = n2
	sb = x2
	sc = A
	sd = f
	goto af
hG:
	nZ = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	n0 = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	xU = *(*int32)(unsafe.Add(a, uint32(n0)))
	if 1073741823 < xU {
		goto hJ
	}
	*(*int32)(unsafe.Add(a, uint32(n0))) = xU + 1
hJ:
	xV = *(*int32)(unsafe.Add(a, uint32(nZ)))
	if 1073741823 < xV {
		goto hK
	}
	*(*int32)(unsafe.Add(a, uint32(nZ))) = xV + 1
hK:
	xW = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < xW {
		goto c8
	}
	xX = xW + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = xX
	if xX != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
c8:
	hi = nZ
	n1 = n0
	xY = b + 48
	xZ = 2
	goto hH
hI:
	RJ = m.G1
	x3 = *(*int32)(unsafe.Add(a, uint32(RJ)+uint32(_consts[33])))
	RK = *(*int32)(unsafe.Add(a, uint32(y)+4))
	x4 = *(*int32)(unsafe.Add(a, uint32(RK)+72))
	if x4 == 0 {
		goto hL
	}
	RL = m.T0[x4].(func(*base.Module, int32, int32) int32)(m, y, x3)
	a = m.M
	bq = RL
hM:
	RN = m.G5
	if bq != 0 {
		goto hN
	}
	x5 = 0
	rY = e
	rZ = d
	r0 = c
	r1 = 2502
	r2 = RN
	r3 = g
	r4 = x5
	r5 = x5
	r6 = h
	r7 = x
	r8 = w
	r9 = C
	sa = y
	sb = x2
	sc = A
	sd = f
	goto af
hL:
	RM = m.Env.PyObject_GetAttr(m, y, x3)
	a = m.M
	bq = RM
	goto hM
hN:
	RO = m.G1
	x6 = *(*int32)(unsafe.Add(a, uint32(RO)+uint32(_consts[34])))
	RP = *(*int32)(unsafe.Add(a, uint32(y)+4))
	x7 = *(*int32)(unsafe.Add(a, uint32(RP)+72))
	if x7 == 0 {
		goto hO
	}
	RQ = m.T0[x7].(func(*base.Module, int32, int32) int32)(m, y, x6)
	a = m.M
	F = RQ
hP:
	RS = m.G5
	if F != 0 {
		goto hQ
	}
	n3 = 0
	IW = 2502
	IX = RS
	IY = f
	IZ = g
	I0 = n3
	I1 = n3
	I2 = h
	I3 = x
	I4 = w
	I5 = A
	I6 = C
	I7 = y
	I8 = n3
	I9 = bq
	goto bp
hO:
	RR = m.Env.PyObject_GetAttr(m, y, x6)
	a = m.M
	F = RR
	goto hP
hQ:
	RT = m.G1
	x8 = *(*int32)(unsafe.Add(a, uint32(RT)+uint32(_consts[35])))
	RU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	x9 = *(*int32)(unsafe.Add(a, uint32(RU)+72))
	if x9 == 0 {
		goto hR
	}
	RV = m.T0[x9].(func(*base.Module, int32, int32) int32)(m, y, x8)
	a = m.M
	cP = RV
hS:
	RX = m.G5
	if cP != 0 {
		goto hT
	}
	Af = 2503
	Ag = RX
	goto cp
hR:
	RW = m.Env.PyObject_GetAttr(m, y, x8)
	a = m.M
	cP = RW
	goto hS
hT:
	ya = 0
	RY = m.G1
	RZ = *(*int32)(unsafe.Add(a, uint32(RY)+uint32(_consts[11])))
	yb = Fn551(m, cP, RZ, 1)
	a = m.M
	R0 = m.G5
	if !(ya <= yb) {
		hj = 0
		Er = 2503
		Es = R0
		Et = ya
		Eu = h
		Ev = x
		Ew = w
		Ex = A
		Ey = C
		Ez = y
		EA = bq
		EB = F
		EC = hj
		ED = hj
		EE = hj
		EF = hj
		EG = hj
		EH = cP
		goto b9
	}
	yc = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < yc {
		goto c9
	}
	yd = yc + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = yd
	if yd != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
c9:
	if yb != 0 {
		goto hU
	}
	H = bq
aG:
	R2 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(R2)+uint32(_consts[36])))
	yg = *(*int32)(unsafe.Add(a, uint32(n4)))
	if 1073741823 < yg {
		n5 = n4
		goto hV
	}
	*(*int32)(unsafe.Add(a, uint32(n4))) = yg + 1
	R3 = m.G1
	R4 = *(*int32)(unsafe.Add(a, uint32(R3)+uint32(_consts[36])))
	n5 = R4
hV:
	R5 = m.G1
	R6 = *(*int32)(unsafe.Add(a, uint32(R5)+uint32(_consts[37])))
	R7 = m.G5
	yh = Fn387(m, R6)
	a = m.M
	if yh != 0 {
		goto hW
	}
	n6 = 0
	Mi = e
	Mj = d
	Mk = c
	Ml = 2510
	Mm = R7
	Mn = g
	Mo = n6
	Mp = n6
	Mq = h
	Mr = x
	Ms = w
	Mt = C
	Mu = y
	Mv = H
	Mw = F
	Mx = n6
	My = A
	Mz = n5
	MA = f
	goto aO
hU:
	R1 = m.G5
	kv = m.Env.PyNumber_Negative(m, bq)
	a = m.M
	if kv == 0 {
		Af = 2504
		Ag = R1
		goto cp
	}
	ye = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ye {
		H = kv
		goto aG
	}
	yf = ye + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = yf
	if yf != 0 {
		H = kv
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	H = kv
	goto aG
hW:
	yi = b + 48 | 4
	n7 = 0
	fa = n7
	fb = n7
	I = n5
	bD = yh
hX:
	R8 = m.G5
	hk = Fn630(m, x, I)
	a = m.M
	if hk != 0 {
		goto hY
	}
	kw = 0
	z7 = 2510
	z8 = R8
	z9 = n7
	Aa = kw
	Ab = kw
	Ac = kw
	Ad = kw
	Ae = bD
	goto cq
da:
	zJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < zJ {
		goto db
	}
	zK = zJ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = zK
	if zK != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
db:
	S7 = m.G5
	S8 = Fn558(m)
	a = m.M
	if S8 != 0 {
		zN = S7
		goto hZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = zI
	zL = m.G1
	if cQ != 0 {
		goto h0
	}
	zM = 24710
h1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = zL + zM
	S9 = m.G25
	Ta = *(*int32)(unsafe.Add(a, uint32(S9)))
	Tb = m.Env.PyErr_Format(m, Ta, zL+49421, b+32)
	a = m.M
	Tc = m.G5
	zN = Tc
hZ:
	om = 0
	zO = 2510
	zP = zN
	zQ = g
	zR = om
	zS = fa
	zT = h
	zU = x
	zV = w
	zW = A
	zX = C
	zY = y
	zZ = H
	z0 = F
	z1 = I
	z2 = 0
	z3 = om
	z4 = om
	z5 = fb
	z6 = cQ
	goto cr
E:
	kF = 0
	k1 = 2511
	k2 = kD
	k3 = R
	k4 = kF
	k5 = x
	k6 = w
	k7 = A
	k8 = C
	k9 = y
	la = H
	lb = F
	lc = I
	ld = z
	le = kF
	lf = kF
	lg = kF
	lh = kE
	goto D
F:
	pn = kA
	po = kB
	pp = R
	pq = h
	pr = x
	ps = w
	pt = A
	pu = C
	pv = y
	pw = H
	px = F
	py = I
	pz = z
	pA = kC
	goto aw
h2:
	SU = m.G1
	SV = *(*int32)(unsafe.Add(a, uint32(SU)+uint32(_consts[18])))
	SW = m.G5
	bE = Fn387(m, SV)
	a = m.M
	if bE == 0 {
		zH = SW
		goto dc
	}
	SX = m.G5
	fh = m.Env.PyLong_FromLong(m, aE)
	a = m.M
	if fh != 0 {
		goto h3
	}
	kz = 0
	zn = SX
	zo = kz
	zp = kz
	zq = kz
	zr = kz
h4:
	oi = 0
	DZ = 2515
	D0 = zn
	D1 = R
	D2 = 0
	D3 = x
	D4 = w
	D5 = A
	D6 = C
	D7 = y
	D8 = H
	D9 = F
	Ea = I
	Eb = z
	Ec = oi
	Ed = oi
	Ee = oi
	Ef = zo
	Eg = zp
	Eh = zq
	Ei = zr
	Ej = bE
	goto cd
h5:
	mN = e
	mO = d
	mP = c
	mQ = yt
	mR = ST
	mS = g
	mT = 0
	mU = R
	mV = h
	mW = x
	mX = w
	mY = C
	mZ = y
	m0 = H
	m1 = F
	m2 = z
	m3 = zh
	m4 = A
	m5 = og
	m6 = f
	goto t
hY:
	R9 = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	Sa = m.G43
	if R9 == Sa {
		goto h6
	}
	oa = 0
	yn = -2147483643
	yo = yi
	hl = bD
h7:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oa
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hk
	U = Fn404(m, hl, yo, yn)
	a = m.M
	Fn373(m, oa)
	a = m.M
	yp = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < yp {
		goto dd
	}
	yq = yp + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = yq
	if yq != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
dd:
	yr = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < yr {
		goto de
	}
	ys = yr + -1
	*(*int32)(unsafe.Add(a, uint32(hl))) = ys
	if ys != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
de:
	yt = 2510
	yu = 0
	Sb = m.G5
	if U != 0 {
		goto h8
	}
	mN = e
	mO = d
	mP = c
	mQ = yt
	mR = Sb
	mS = g
	mT = 0
	mU = fa
	mV = h
	mW = x
	mX = w
	mY = C
	mZ = y
	m0 = H
	m1 = F
	m2 = fb
	m3 = yu
	m4 = A
	m5 = I
	m6 = f
	goto t
h6:
	n8 = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	n9 = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	yj = *(*int32)(unsafe.Add(a, uint32(n9)))
	if 1073741823 < yj {
		goto h9
	}
	*(*int32)(unsafe.Add(a, uint32(n9))) = yj + 1
h9:
	yk = *(*int32)(unsafe.Add(a, uint32(n8)))
	if 1073741823 < yk {
		goto ia
	}
	*(*int32)(unsafe.Add(a, uint32(n8))) = yk + 1
ia:
	yl = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < yl {
		goto df
	}
	ym = yl + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ym
	if ym != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
df:
	oa = n9
	yn = 6
	yo = b + 48
	hl = n8
	goto h7
h8:
	yv = *(*int32)(unsafe.Add(a, uint32(U)+4))
	Sc = m.G21
	if yv == Sc {
		goto ib
	}
	Sd = m.G20
	if yv != Sd {
		goto ic
	}
	yw = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if yw != 2 {
		hm = yw
		goto dg
	}
	yx = *(*int32)(unsafe.Add(a, uint32(U)+12))
	kx = *(*int32)(unsafe.Add(a, uint32(yx)))
	yy = *(*int32)(unsafe.Add(a, uint32(kx)))
	if 1073741823 < yy {
		yz = yx
		goto id
	}
	*(*int32)(unsafe.Add(a, uint32(kx))) = yy + 1
	Se = *(*int32)(unsafe.Add(a, uint32(U)+12))
	yz = Se
id:
	ob = *(*int32)(unsafe.Add(a, uint32(yz)+4))
	yA = *(*int32)(unsafe.Add(a, uint32(ob)))
	if yA <= 1073741823 {
		yH = yA
		oe = ob
		yI = kx
		goto dh
	}
	hn = ob
	ho = kx
di:
	yJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < yJ {
		R = hn
		z = ho
		goto G
	}
	yK = yJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = yK
	if yK == 0 {
		yS = hn
		yT = ho
		yU = U
		goto dj
	}
	R = hn
	z = ho
G:
	Fn373(m, fb)
	a = m.M
	Fn373(m, fa)
	a = m.M
	Su = *(*int32)(unsafe.Add(a, uint32(z)+4))
	Sv = m.G17
	if Su != Sv {
		goto ie
	}
	yV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < yV {
		cR = z
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = yV + 1
	cR = z
dk:
	yX = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	Sx = m.G5
	if yX == -1 {
		kD = Sx
		kE = cR
		goto E
	}
	yY = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < yY {
		goto dl
	}
	yZ = yY + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = yZ
	if yZ != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
dl:
	Sy = m.G5
	fc = m.Env.PyLong_FromSsize_t(m, yX)
	a = m.M
	if fc != 0 {
		goto ig
	}
	kA = 2511
	kB = Sy
	kC = 0
	goto F
dj:
	m.Env.X_Py_Dealloc(m, yU)
	a = m.M
	R = yS
	z = yT
	goto G
ih:
	yM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < yM {
		goto dm
	}
	yN = yM + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = yN
	if yN != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
dm:
	Sq = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	of = *(*int32)(unsafe.Add(a, uint32(Sq)+112))
	cQ = m.T0[of].(func(*base.Module, int32) int32)(m, aH)
	a = m.M
	if cQ != 0 {
		goto ii
	}
	zI = 0
	goto da
dn:
	on = 2510
	oo = yL
	op = 0
	goto aC
ic:
	Sp = m.G5
	aH = m.Env.PyObject_GetIter(m, U)
	a = m.M
	if aH != 0 {
		goto ih
	}
	yL = Sp
	goto dn
dh:
	*(*int32)(unsafe.Add(a, uint32(oe))) = yH + 1
	hn = oe
	ho = yI
	goto di
ij:
	ky = *(*int32)(unsafe.Add(a, uint32(U)+16))
	yF = *(*int32)(unsafe.Add(a, uint32(ky)))
	if 1073741823 < yF {
		goto ik
	}
	*(*int32)(unsafe.Add(a, uint32(ky))) = yF + 1
ik:
	od = *(*int32)(unsafe.Add(a, uint32(U)+20))
	yG = *(*int32)(unsafe.Add(a, uint32(od)))
	if 1073741824 <= yG {
		hn = od
		ho = ky
		goto di
	}
	yH = yG
	oe = od
	yI = ky
	goto dh
dg:
	if hm < 3 {
		goto il
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	Sf = m.G1
	Sg = m.G25
	Sh = *(*int32)(unsafe.Add(a, uint32(Sg)))
	Si = m.Env.PyErr_Format(m, Sh, Sf+98363, b)
	a = m.M
	Sj = m.G5
	yL = Sj
	goto dn
ib:
	yB = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if yB == 2 {
		goto ij
	}
	hm = yB
	goto dg
il:
	oc = 0
	Sk = m.G5
	yC = 2510
	if hm < oc {
		on = yC
		oo = Sk
		op = oc
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hm
	yD = m.G1
	if hm == 1 {
		goto im
	}
	yE = 24710
in:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = yD + yE
	Sl = m.G25
	Sm = *(*int32)(unsafe.Add(a, uint32(Sl)))
	Sn = m.Env.PyErr_Format(m, Sm, yD+49421, b+16)
	a = m.M
	So = m.G5
	on = yC
	oo = So
	op = oc
	goto aC
im:
	yE = 98896
	goto in
ii:
	hp = m.T0[of].(func(*base.Module, int32) int32)(m, aH)
	a = m.M
	if hp == 0 {
		zI = 1
		goto da
	}
	yO = 0
	Sr = m.T0[of].(func(*base.Module, int32) int32)(m, aH)
	a = m.M
	Ss = Fn561(m, Sr)
	a = m.M
	St = m.G5
	if !(yO <= Ss) {
		yP = 0
		z7 = 2510
		z8 = St
		z9 = yP
		Aa = aH
		Ab = yO
		Ac = hp
		Ad = yP
		Ae = cQ
		goto cq
	}
	yQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < yQ {
		R = hp
		z = cQ
		goto G
	}
	yR = yQ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = yR
	if yR != 0 {
		R = hp
		z = cQ
		goto G
	}
	yS = hp
	yT = cQ
	yU = aH
	goto dj
ie:
	Sw = m.G5
	yW = m.Env.PyObject_Str(m, z)
	a = m.M
	if yW != 0 {
		cR = yW
		goto dk
	}
	kA = 2511
	kB = Sw
	kC = yu
	goto F
ig:
	Sz = m.G5
	fd = Fn681(m, fc, x)
	a = m.M
	if fd == 0 {
		kD = Sz
		kE = fc
		goto E
	}
	y0 = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < y0 {
		goto do
	}
	y1 = y0 + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = y1
	if y1 != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
do:
	SA = m.G1
	SB = *(*int32)(unsafe.Add(a, uint32(SA)+uint32(_consts[11])))
	y2 = 0
	SC = m.G5
	fe = Fn398(m, fd, SB, 1, y2)
	a = m.M
	if fe == 0 {
		o9 = 2511
		pa = SC
		pb = R
		pc = x
		pd = w
		pe = A
		pf = C
		pg = y
		ph = H
		pi = F
		pj = I
		pk = z
		pl = y2
		pm = fd
		goto ax
	}
	y3 = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < y3 {
		goto dp
	}
	y4 = y3 + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = y4
	if y4 != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
dp:
	SD = m.G1
	SE = *(*int32)(unsafe.Add(a, uint32(SD)+uint32(_consts[38])))
	y5 = m.G5
	ff = m.Env.PyNumber_Power(m, SE, fe, y5)
	a = m.M
	if ff == 0 {
		kD = y5
		kE = fe
		goto E
	}
	y6 = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < y6 {
		goto dq
	}
	y7 = y6 + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = y7
	if y7 != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
dq:
	SF = m.G1
	SG = *(*int32)(unsafe.Add(a, uint32(SF)+uint32(_consts[39])))
	SH = m.G5
	fg = Fn573(m, SG, ff, 5)
	a = m.M
	if fg == 0 {
		o9 = 2511
		pa = SH
		pb = R
		pc = x
		pd = w
		pe = A
		pf = C
		pg = y
		ph = H
		pi = F
		pj = I
		pk = z
		pl = 0
		pm = ff
		goto ax
	}
	y8 = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < y8 {
		goto dr
	}
	y9 = y8 + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = y9
	if y9 != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
dr:
	SI = m.G5
	br = m.Env.PyNumber_Remainder(m, z, fg)
	a = m.M
	if br == 0 {
		kD = SI
		kE = fg
		goto E
	}
	za = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < za {
		goto ds
	}
	zb = za + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = zb
	if zb != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
ds:
	SJ = m.G31
	if br == SJ {
		goto dt
	}
	SK = m.G30
	if br == SK {
		goto dt
	}
	SL = m.G5
	if br != SL {
		goto io
	}
dt:
	SM = m.G31
	ze = base.B2i32(br == SM)
ip:
	zf = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < zf {
		goto du
	}
	zg = zf + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = zg
	if zg != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
du:
	if ze != 0 {
		goto h2
	}
	SO = m.G1
	SP = *(*int32)(unsafe.Add(a, uint32(SO)+uint32(_consts[36])))
	zh = 0
	SQ = m.G5
	og = Fn552(m, I, SP, 3, 1)
	a = m.M
	if og != 0 {
		goto iq
	}
	kA = 2513
	kB = SQ
	kC = zh
	goto F
io:
	zc = 0
	zd = m.Env.PyObject_IsTrue(m, br)
	a = m.M
	SN = m.G5
	if zc <= zd {
		ze = zd
		goto ip
	}
	hq = 0
	dD = e
	dE = d
	dF = c
	dG = b
	dH = 2511
	dI = SN
	dJ = f
	dK = g
	dL = hq
	dM = R
	dN = hq
	dO = h
	dP = x
	dQ = w
	dR = A
	dS = C
	dT = y
	dU = H
	dV = F
	dW = I
	dX = hq
	dY = hq
	dZ = hq
	d0 = z
	d1 = zc
	d2 = br
	goto j
iq:
	zi = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < zi {
		goto dv
	}
	zj = zi + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = zj
	if zj != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
dv:
	SR = m.G1
	SS = *(*int32)(unsafe.Add(a, uint32(SR)+uint32(_consts[37])))
	ST = m.G5
	zk = Fn387(m, SS)
	a = m.M
	if zk != 0 {
		fa = R
		fb = z
		I = og
		bD = zk
		goto hX
	}
	goto h5
dc:
	kA = 2515
	kB = zH
	kC = 0
	goto F
aH:
	S1 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	S2 = m.G43
	if S1 == S2 {
		goto ir
	}
	ol = 0
	zw = -2147483645
	zx = yi
	hr = bE
is:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fi
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ol
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fh
	hs = Fn404(m, hr, zx, zw)
	a = m.M
	Fn373(m, ol)
	a = m.M
	zy = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < zy {
		goto dw
	}
	zz = zy + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = zz
	if zz != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
dw:
	zA = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < zA {
		goto dx
	}
	zB = zA + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = zB
	if zB != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
dx:
	zC = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < zC {
		goto dy
	}
	zD = zC + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = zD
	if zD != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
dy:
	S3 = m.G5
	if hs == 0 {
		zH = S3
		goto dc
	}
	S4 = m.G5
	zE = *(*int32)(unsafe.Add(a, uint32(S4)))
	if 1073741823 < zE {
		goto dz
	}
	S5 = m.G5
	zF = zE + -1
	*(*int32)(unsafe.Add(a, uint32(S5))) = zF
	if zF != 0 {
		goto dz
	}
	zG = m.G5
	m.Env.X_Py_Dealloc(m, zG)
	a = m.M
	if Q != zG {
		k = R
		l = x
		n = w
		o = A
		p = C
		q = y
		r = H
		s = F
		t = I
		u = z
		v = hs
		goto aB
	}
	oY = R
	oZ = x
	o0 = w
	o1 = A
	o2 = C
	o3 = y
	o4 = H
	o5 = F
	o6 = I
	o7 = z
	o8 = hs
	goto ay
h3:
	SY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	SZ = m.G17
	if SY != SZ {
		goto it
	}
	zl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < zl {
		fi = z
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = zl + 1
	fi = z
	goto aH
it:
	S0 = m.G5
	zm = m.Env.PyObject_Str(m, z)
	a = m.M
	if zm != 0 {
		fi = zm
		goto aH
	}
	oh = 0
	zn = S0
	zo = fh
	zp = oh
	zq = oh
	zr = oh
	goto h4
ir:
	oj = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	ok = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	zs = *(*int32)(unsafe.Add(a, uint32(ok)))
	if 1073741823 < zs {
		goto iu
	}
	*(*int32)(unsafe.Add(a, uint32(ok))) = zs + 1
iu:
	zt = *(*int32)(unsafe.Add(a, uint32(oj)))
	if 1073741823 < zt {
		goto iv
	}
	*(*int32)(unsafe.Add(a, uint32(oj))) = zt + 1
iv:
	zu = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < zu {
		goto dA
	}
	zv = zu + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = zv
	if zv != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
dA:
	ol = ok
	zw = 4
	zx = b + 48
	hr = oj
	goto is
dz:
	S6 = m.G5
	if Q != S6 {
		k = R
		l = x
		n = w
		o = A
		p = C
		q = y
		r = H
		s = F
		t = I
		u = z
		v = hs
		goto aB
	}
	oY = R
	oZ = x
	o0 = w
	o1 = A
	o2 = C
	o3 = y
	o4 = H
	o5 = F
	o6 = I
	o7 = z
	o8 = hs
	goto ay
h0:
	zM = 98896
	goto h1
gs:
	Tf = m.G31
	if bs == Tf {
		goto dB
	}
	Tg = m.G30
	if bs == Tg {
		goto dB
	}
	Th = m.G5
	if bs != Th {
		goto iw
	}
dB:
	Ti = m.G31
	Ak = base.B2i32(bs == Ti)
ix:
	Al = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < Al {
		goto dC
	}
	Am = Al + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = Am
	if Am != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
dC:
	if Ak != 0 {
		oY = k
		oZ = l
		o0 = n
		o1 = o
		o2 = p
		o3 = q
		o4 = r
		o5 = s
		o6 = t
		o7 = u
		o8 = v
		goto ay
	}
	Tj = m.G1
	An = *(*int32)(unsafe.Add(a, uint32(Tj)+uint32(_consts[30])))
	Tk = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Ao = *(*int32)(unsafe.Add(a, uint32(Tk)+72))
	if Ao == 0 {
		goto iy
	}
	Tl = m.T0[Ao].(func(*base.Module, int32, int32) int32)(m, v, An)
	a = m.M
	cS = Tl
iz:
	if cS != 0 {
		goto iA
	}
	lj = 2533
	lk = kI
	goto C
iw:
	Ai = 0
	Aj = m.Env.PyObject_IsTrue(m, bs)
	a = m.M
	if Ai <= Aj {
		Ak = Aj
		goto ix
	}
	hu = 0
	dD = e
	dE = d
	dF = c
	dG = b
	dH = 2530
	dI = v
	dJ = f
	dK = g
	dL = hu
	dM = k
	dN = Ai
	dO = h
	dP = l
	dQ = n
	dR = o
	dS = p
	dT = q
	dU = r
	dV = s
	dW = t
	dX = hu
	dY = hu
	dZ = hu
	d0 = u
	d1 = hu
	d2 = bs
	goto j
iy:
	Tm = m.Env.PyObject_GetAttr(m, v, An)
	a = m.M
	cS = Tm
	goto iz
iA:
	Ap = m.Env.PyObject_Size(m, cS)
	a = m.M
	if Ap == -1 {
		Dz = cS
		goto ch
	}
	Aq = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < Aq {
		goto dD
	}
	Ar = Aq + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = Ar
	if Ar != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
dD:
	cT = m.Env.PyLong_FromSsize_t(m, Ap)
	a = m.M
	if cT == 0 {
		lj = 2533
		lk = 0
		goto C
	}
	Tn = m.G1
	As = *(*int32)(unsafe.Add(a, uint32(Tn)+uint32(_consts[24])))
	To = *(*int32)(unsafe.Add(a, uint32(c)+4))
	At = *(*int32)(unsafe.Add(a, uint32(To)+72))
	if At == 0 {
		goto iB
	}
	Tp = m.T0[At].(func(*base.Module, int32, int32) int32)(m, c, As)
	a = m.M
	cU = Tp
iC:
	if cU == 0 {
		Dz = cT
		goto ch
	}
	Au = 0
	Av = Fn603(m, cT, cU)
	a = m.M
	if Au <= Av {
		goto iD
	}
	oU = 2533
	oV = Au
	oW = cT
	oX = cU
	goto az
iB:
	Tq = m.Env.PyObject_GetAttr(m, c, As)
	a = m.M
	cU = Tq
	goto iC
iD:
	Aw = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < Aw {
		goto dE
	}
	Ax = Aw + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = Ax
	if Ax != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
dE:
	Ay = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < Ay {
		goto dF
	}
	Az = Ay + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = Az
	if Az != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
dF:
	if Av == 0 {
		B = 0
		af = v
		goto cn
	}
	Tr = m.G1
	AA = *(*int32)(unsafe.Add(a, uint32(Tr)+uint32(_consts[24])))
	Ts = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AB = *(*int32)(unsafe.Add(a, uint32(Ts)+72))
	if AB == 0 {
		goto iE
	}
	Tt = m.T0[AB].(func(*base.Module, int32, int32) int32)(m, c, AA)
	a = m.M
	cV = Tt
iF:
	if cV != 0 {
		goto iG
	}
	lj = 2534
	lk = 0
	goto C
iE:
	Tu = m.Env.PyObject_GetAttr(m, c, AA)
	a = m.M
	cV = Tu
	goto iF
iG:
	AC = 0
	Tv = m.G1
	Tw = *(*int32)(unsafe.Add(a, uint32(Tv)+uint32(_consts[11])))
	bR = Fn552(m, cV, Tw, 1, AC)
	a = m.M
	if bR == 0 {
		AD = 0
		Du = 2534
		Dv = AC
		Dw = AD
		Dx = AD
		Dy = cV
		goto ci
	}
	AE = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < AE {
		goto dG
	}
	AF = AE + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = AF
	if AF != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
dG:
	Tx = m.G1
	AG = *(*int32)(unsafe.Add(a, uint32(Tx)+uint32(_consts[30])))
	Ty = *(*int32)(unsafe.Add(a, uint32(v)+4))
	AH = *(*int32)(unsafe.Add(a, uint32(Ty)+72))
	if AH == 0 {
		goto iH
	}
	Tz = m.T0[AH].(func(*base.Module, int32, int32) int32)(m, v, AG)
	a = m.M
	cW = Tz
iI:
	if cW == 0 {
		goto cj
	}
	AI = m.Env.PyObject_Size(m, cW)
	a = m.M
	if AI != -1 {
		goto iJ
	}
	oU = 2534
	oV = 0
	oW = bR
	oX = cW
	goto az
iH:
	TA = m.Env.PyObject_GetAttr(m, v, AG)
	a = m.M
	cW = TA
	goto iI
iJ:
	AJ = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < AJ {
		goto dH
	}
	AK = AJ + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = AK
	if AK != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
dH:
	fj = m.Env.PyLong_FromSsize_t(m, AI)
	a = m.M
	if fj == 0 {
		goto cj
	}
	AL = 0
	aN = Fn631(m, bR, fj, AL)
	a = m.M
	if aN == 0 {
		oU = 2534
		oV = AL
		oW = bR
		oX = fj
		goto az
	}
	AM = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < AM {
		goto dI
	}
	AN = AM + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = AN
	if AN != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
dI:
	AO = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < AO {
		goto dJ
	}
	AP = AO + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = AP
	if AP != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
dJ:
	TB = m.G1
	TC = *(*int32)(unsafe.Add(a, uint32(TB)+uint32(_consts[18])))
	aj = Fn387(m, TC)
	a = m.M
	if aj == 0 {
		goto cl
	}
	TD = m.G1
	AQ = *(*int32)(unsafe.Add(a, uint32(TD)+uint32(_consts[10])))
	TE = *(*int32)(unsafe.Add(a, uint32(v)+4))
	AR = *(*int32)(unsafe.Add(a, uint32(TE)+72))
	if AR == 0 {
		goto iK
	}
	TF = m.T0[AR].(func(*base.Module, int32, int32) int32)(m, v, AQ)
	a = m.M
	aO = TF
iL:
	if aO != 0 {
		goto iM
	}
	AS = 0
	Ft = 2535
	Fu = v
	Fv = g
	Fw = AS
	Fx = k
	Fy = h
	Fz = l
	FA = n
	FB = o
	FC = p
	FD = q
	FE = r
	FF = s
	FG = t
	FH = aN
	FI = AS
	FJ = u
	FK = aj
	goto bZ
iK:
	TG = m.Env.PyObject_GetAttr(m, v, AQ)
	a = m.M
	aO = TG
	goto iL
iM:
	TH = m.G1
	AT = *(*int32)(unsafe.Add(a, uint32(TH)+uint32(_consts[30])))
	TI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	AU = *(*int32)(unsafe.Add(a, uint32(TI)+72))
	if AU == 0 {
		goto iN
	}
	TJ = m.T0[AU].(func(*base.Module, int32, int32) int32)(m, v, AT)
	a = m.M
	bS = TJ
iO:
	or = 2535
	AV = 0
	if bS != 0 {
		goto gp
	}
	AW = or
	AX = v
	AY = 0
	AZ = k
	A0 = h
	A1 = l
	A2 = n
	A3 = o
	A4 = p
	A5 = q
	A6 = r
	A7 = s
	A8 = t
	A9 = aN
	Ba = AV
	Bb = u
	Bc = aO
	Bd = aj
	goto co
iN:
	TK = m.Env.PyObject_GetAttr(m, v, AT)
	a = m.M
	bS = TK
	goto iO
gq:
	Bf = 0
	cX = Fn595(m, bS, fk, Bf)
	a = m.M
	if cX == 0 {
		os = 0
		bW = e
		bX = d
		bY = c
		bZ = b
		b0 = or
		b1 = v
		b2 = f
		b3 = g
		b4 = os
		b5 = k
		b6 = os
		b7 = h
		b8 = l
		b9 = n
		ca = o
		cb = p
		cc = q
		cd = r
		ce = s
		cf = t
		cg = aN
		ch = Bf
		ci = os
		cj = u
		ck = aO
		cl = bS
		cm = aj
		cn = fk
		goto i
	}
	Bg = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < Bg {
		goto dK
	}
	Bh = Bg + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = Bh
	if Bh != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
dK:
	Bi = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < Bi {
		goto dL
	}
	Bj = Bi + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = Bj
	if Bj != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
dL:
	TN = m.G1
	Bk = *(*int32)(unsafe.Add(a, uint32(TN)+uint32(_consts[31])))
	TO = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Bl = *(*int32)(unsafe.Add(a, uint32(TO)+72))
	if Bl == 0 {
		goto iP
	}
	TP = m.T0[Bl].(func(*base.Module, int32, int32) int32)(m, v, Bk)
	a = m.M
	cY = TP
iQ:
	Bm = 2536
	Bn = 0
	if cY != 0 {
		goto iR
	}
	kK = 0
	bW = e
	bX = d
	bY = c
	bZ = b
	b0 = Bm
	b1 = v
	b2 = f
	b3 = g
	b4 = kK
	b5 = k
	b6 = cX
	b7 = h
	b8 = l
	b9 = n
	ca = o
	cb = p
	cc = q
	cd = r
	ce = s
	cf = t
	cg = aN
	ch = Bn
	ci = kK
	cj = u
	ck = aO
	cl = kK
	cm = aj
	cn = kK
	goto i
iP:
	TQ = m.Env.PyObject_GetAttr(m, v, Bk)
	a = m.M
	cY = TQ
	goto iQ
iR:
	hv = Fn399(m, cY, aN, 0)
	a = m.M
	if hv == 0 {
		ot = 0
		bW = e
		bX = d
		bY = c
		bZ = b
		b0 = Bm
		b1 = v
		b2 = f
		b3 = g
		b4 = ot
		b5 = k
		b6 = cX
		b7 = h
		b8 = l
		b9 = n
		ca = o
		cb = p
		cc = q
		cd = r
		ce = s
		cf = t
		cg = aN
		ch = Bn
		ci = ot
		cj = u
		ck = aO
		cl = ot
		cm = aj
		cn = cY
		goto i
	}
	Bo = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < Bo {
		goto dM
	}
	Bp = Bo + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = Bp
	if Bp != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
dM:
	TR = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	TS = m.G43
	if TR == TS {
		goto iS
	}
	ow = 0
	Bu = b + 48 | 4
	Bv = -2147483645
	hw = aj
iT:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hv
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ow
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aO
	Bw = Fn404(m, hw, Bu, Bv)
	a = m.M
	Fn373(m, ow)
	a = m.M
	Bx = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < Bx {
		goto dN
	}
	By = Bx + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = By
	if By != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
dN:
	Bz = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < Bz {
		goto dO
	}
	BA = Bz + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = BA
	if BA != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
dO:
	BB = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < BB {
		goto dP
	}
	BC = BB + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = BC
	if BC != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
dP:
	BD = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < BD {
		goto dQ
	}
	BE = BD + -1
	*(*int32)(unsafe.Add(a, uint32(hw))) = BE
	if BE != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, hw)
	a = m.M
dQ:
	if Bw == 0 {
		goto cl
	}
	BF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < BF {
		goto dR
	}
	BG = BF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = BG
	if BG != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
dR:
	B = aN
	af = Bw
	goto cn
iS:
	ou = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ov = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	Bq = *(*int32)(unsafe.Add(a, uint32(ov)))
	if 1073741823 < Bq {
		goto iU
	}
	*(*int32)(unsafe.Add(a, uint32(ov))) = Bq + 1
iU:
	Br = *(*int32)(unsafe.Add(a, uint32(ou)))
	if 1073741823 < Br {
		goto iV
	}
	*(*int32)(unsafe.Add(a, uint32(ou))) = Br + 1
iV:
	Bs = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < Bs {
		goto dS
	}
	Bt = Bs + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = Bt
	if Bt != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
dS:
	ow = ov
	Bu = b + 48
	Bv = 4
	hw = ou
	goto iT
gn:
	BI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < BI {
		goto iW
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = BI + 1
iW:
	kL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kL
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	TV = m.G1
	TW = *(*int32)(unsafe.Add(a, uint32(TV)+uint32(_consts[40])))
	kM = m.Env.PyObject_VectorcallMethod(m, TW, b+48, int32(-2147483647), kL)
	a = m.M
	Fn373(m, j)
	a = m.M
	if kM == 0 {
		oS = 2540
		oT = kL
		goto aA
	}
	BJ = *(*int32)(unsafe.Add(a, uint32(kM)))
	if 1073741823 < BJ {
		goto dT
	}
	BK = BJ + -1
	*(*int32)(unsafe.Add(a, uint32(kM))) = BK
	if BK != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, kM)
	a = m.M
dT:
	TX = m.G1
	TY = *(*int32)(unsafe.Add(a, uint32(TX)+uint32(_consts[41])))
	aI = Fn387(m, TY)
	a = m.M
	if aI == 0 {
		oS = 2541
		oT = kL
		goto aA
	}
	BL = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	TZ = m.G20
	if BL == TZ {
		goto iX
	}
	T1 = m.G21
	if BL != T1 {
		goto iY
	}
iX:
	BM = *(*int32)(unsafe.Add(a, uint32(aI)))
	if BM <= 1073741823 {
		goto iZ
	}
	kR = 0
	hx = 0
	ak = aI
aI:
	bF = kR
	E = 0
aJ:
	if hx != 0 {
		goto i0
	}
	T4 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	T5 = m.G20
	BU = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if T4 != T5 {
		goto i1
	}
	if BU <= bF {
		goto H
	}
	T6 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	oz = *(*int32)(unsafe.Add(a, uint32(T6+bF<<2)))
	BV = *(*int32)(unsafe.Add(a, uint32(oz)))
	if BV < 1073741824 {
		BX = BV
		oB = oz
		goto dU
	}
	oC = oz
dV:
	k0 = bF + 1
	c1 = oC
i2:
	Fn373(m, E)
	a = m.M
	U6 = m.G1
	Dg = *(*int32)(unsafe.Add(a, uint32(U6)+uint32(_consts[42])))
	U7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Dh = *(*int32)(unsafe.Add(a, uint32(U7)+72))
	if Dh == 0 {
		goto i3
	}
	U8 = m.T0[Dh].(func(*base.Module, int32, int32) int32)(m, j, Dg)
	a = m.M
	c2 = U8
i4:
	if c2 != 0 {
		goto i5
	}
	oK = 0
	aS = e
	aT = d
	aU = c
	aV = b
	aW = 2542
	aX = af
	aY = f
	aZ = g
	a0 = oK
	a1 = k
	a2 = oK
	a3 = h
	a4 = l
	a5 = n
	a6 = o
	a7 = p
	a8 = q
	a9 = r
	ba = s
	bb = t
	bc = B
	bd = j
	be = c1
	bf = u
	bg = oK
	bh = ak
	goto c
aK:
	Dl = 0
	lM = e
	lN = oL
	lO = oM
	lP = oN
	lQ = f
	lR = k
	lS = g
	lT = oO
	lU = h
	lV = l
	lW = n
	lX = o
	lY = p
	lZ = q
	l4 = r
	l5 = s
	l6 = t
	l7 = u
	l8 = B
	l9 = j
	ma = Dl
	mb = oP
	mc = Dl
	md = oQ
	me = oR
	goto ar
dW:
	if 1073741823 < oy {
		kR = kO
		hx = kP
		ak = kQ
		goto aI
	}
	BT = oy + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = BT
	if BT != 0 {
		kR = kO
		hx = kP
		ak = kQ
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	kR = kO
	hx = kP
	ak = kQ
	goto aI
iY:
	BP = 2541
	BQ = 0
	kN = m.Env.PyObject_GetIter(m, aI)
	a = m.M
	if kN != 0 {
		goto i6
	}
	qj = e
	qk = aI
	ql = BP
	qm = af
	qn = f
	qo = k
	qp = g
	qq = 0
	qr = h
	qs = l
	qt = n
	qu = o
	qv = p
	qw = q
	qx = r
	qy = s
	qz = t
	qA = u
	qB = B
	qC = j
	qD = BQ
	goto a9
iZ:
	BN = BM + 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = BN
	BO = 0
	kO = BO
	oy = BN
	kP = BO
	kQ = aI
	goto dW
i6:
	T2 = *(*int32)(unsafe.Add(a, uint32(kN)+4))
	BR = *(*int32)(unsafe.Add(a, uint32(T2)+112))
	if BR == 0 {
		BS = 0
		oL = aI
		oM = BP
		oN = af
		oO = BS
		oP = kN
		oQ = BS
		oR = BQ
		goto aK
	}
	T3 = *(*int32)(unsafe.Add(a, uint32(aI)))
	kO = -1
	oy = T3
	kP = BR
	kQ = kN
	goto dW
H:
	B0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < B0 {
		goto dX
	}
	B1 = B0 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = B1
	if B1 != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
dX:
	B2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < B2 {
		goto i7
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = B2 + 1
i7:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af
	Ua = m.G1
	Ub = *(*int32)(unsafe.Add(a, uint32(Ua)+uint32(_consts[22])))
	D = m.Env.PyObject_VectorcallMethod(m, Ub, b+48, int32(-2147483646), int32(0))
	a = m.M
	Fn373(m, af)
	a = m.M
	if D != 0 {
		goto i8
	}
	oS = 2545
	oT = E
	goto aA
i0:
	BY = m.T0[hx].(func(*base.Module, int32) int32)(m, ak)
	a = m.M
	if BY != 0 {
		k0 = bF
		c1 = BY
		goto i2
	}
	BZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if BZ == 0 {
		goto H
	}
	T7 = m.G22
	T8 = *(*int32)(unsafe.Add(a, uint32(T7)))
	T9 = Fn445(m, BZ, T8)
	a = m.M
	if T9 != 0 {
		goto i9
	}
	oD = 0
	aS = e
	aT = d
	aU = c
	aV = b
	aW = 2541
	aX = af
	aY = f
	aZ = g
	a0 = oD
	a1 = k
	a2 = oD
	a3 = h
	a4 = l
	a5 = n
	a6 = o
	a7 = p
	a8 = q
	a9 = r
	ba = s
	bb = t
	bc = B
	bd = j
	be = E
	bf = u
	bg = oD
	bh = ak
	goto c
dU:
	*(*int32)(unsafe.Add(a, uint32(oB))) = BX + 1
	oC = oB
	goto dV
i1:
	if BU <= bF {
		goto H
	}
	oA = *(*int32)(unsafe.Add(a, uint32(ak+16+bF<<2)))
	BW = *(*int32)(unsafe.Add(a, uint32(oA)))
	if 1073741823 < BW {
		oC = oA
		goto dV
	}
	BX = BW
	oB = oA
	goto dU
i9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
i8:
	B3 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < B3 {
		goto dY
	}
	B4 = B3 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = B4
	if B4 != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
dY:
	B5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B5 {
		goto ja
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = B5 + 1
ja:
	Uc = m.G1
	Ud = *(*int32)(unsafe.Add(a, uint32(Uc)+uint32(_consts[43])))
	hy = Fn387(m, Ud)
	a = m.M
	if hy == 0 {
		B6 = 0
		lq = e
		lr = j
		ls = 2548
		lt = D
		lu = f
		lv = k
		lw = g
		lx = B6
		ly = h
		lz = l
		lA = n
		lB = o
		lC = p
		lD = q
		lE = r
		lF = s
		lG = t
		lH = u
		lI = B
		lJ = j
		lK = B6
		lL = E
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	Ue = m.G1
	Uf = *(*int32)(unsafe.Add(a, uint32(Ue)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hy
	kS = m.Env.PyObject_VectorcallMethod(m, Uf, b+48, int32(-2147483646), int32(0))
	a = m.M
	Fn373(m, j)
	a = m.M
	B7 = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < B7 {
		goto dZ
	}
	B8 = B7 + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = B8
	if B8 != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
dZ:
	if kS != 0 {
		goto jb
	}
	fq = 2548
o:
	Dm = fq
	Dn = D
	Do = E
	goto cm
jb:
	B9 = *(*int32)(unsafe.Add(a, uint32(kS)))
	if 1073741823 < B9 {
		goto d0
	}
	Ca = B9 + -1
	*(*int32)(unsafe.Add(a, uint32(kS))) = Ca
	if Ca != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, kS)
	a = m.M
d0:
	Ug = m.G1
	Cb = *(*int32)(unsafe.Add(a, uint32(Ug)+uint32(_consts[44])))
	Uh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Cc = *(*int32)(unsafe.Add(a, uint32(Uh)+72))
	if Cc == 0 {
		goto jc
	}
	Ui = m.T0[Cc].(func(*base.Module, int32, int32) int32)(m, j, Cb)
	a = m.M
	bT = Ui
jd:
	if bT != 0 {
		goto je
	}
	fq = 2549
	goto o
jc:
	Uj = m.Env.PyObject_GetAttr(m, j, Cb)
	a = m.M
	bT = Uj
	goto jd
je:
	Cd = 2549
	Ce = 0
	Uk = m.G1
	Ul = *(*int32)(unsafe.Add(a, uint32(Uk)+uint32(_consts[45])))
	fl = Fn387(m, Ul)
	a = m.M
	if fl == 0 {
		Cf = 0
		aS = e
		aT = d
		aU = c
		aV = b
		aW = Cd
		aX = D
		aY = f
		aZ = g
		a0 = Cf
		a1 = k
		a2 = Ce
		a3 = h
		a4 = l
		a5 = n
		a6 = o
		a7 = p
		a8 = q
		a9 = r
		ba = s
		bb = t
		bc = B
		bd = j
		be = E
		bf = u
		bg = Cf
		bh = bT
		goto c
	}
	bt = Fn541(m, bT, fl)
	a = m.M
	if bt == 0 {
		aS = e
		aT = d
		aU = c
		aV = b
		aW = Cd
		aX = D
		aY = f
		aZ = g
		a0 = 0
		a1 = k
		a2 = Ce
		a3 = h
		a4 = l
		a5 = n
		a6 = o
		a7 = p
		a8 = q
		a9 = r
		ba = s
		bb = t
		bc = B
		bd = j
		be = E
		bf = u
		bg = fl
		bh = bT
		goto c
	}
	Cg = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < Cg {
		goto d1
	}
	Ch = Cg + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = Ch
	if Ch != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
d1:
	Ci = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < Ci {
		goto d2
	}
	Cj = Ci + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = Cj
	if Cj != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
d2:
	Um = m.G31
	if bt == Um {
		goto d3
	}
	Un = m.G30
	if bt == Un {
		goto d3
	}
	Uo = m.G5
	if bt != Uo {
		goto jf
	}
d3:
	Up = m.G31
	Cm = base.B2i32(bt == Up)
jg:
	Cn = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < Cn {
		goto d4
	}
	Co = Cn + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = Co
	if Co != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
d4:
	if Cm == 0 {
		goto I
	}
	Cp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Cp {
		goto jh
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Cp + 1
jh:
	Uq = m.G1
	Ur = *(*int32)(unsafe.Add(a, uint32(Uq)+uint32(_consts[46])))
	hz = Fn387(m, Ur)
	a = m.M
	if hz != 0 {
		goto ji
	}
	k1 = 2550
	k2 = D
	k3 = k
	k4 = 0
	k5 = l
	k6 = n
	k7 = o
	k8 = p
	k9 = q
	la = r
	lb = s
	lc = t
	ld = u
	le = B
	lf = j
	lg = E
	lh = j
	goto D
jj:
	bu = Fn541(m, bU, fm)
	a = m.M
	if bu != 0 {
		goto jk
	}
	oL = bU
	oM = Cw
	oN = D
	oO = 0
	oP = fm
	oQ = Cx
	oR = E
	goto aK
d5:
	lq = e
	lr = Cy
	ls = Cz
	lt = D
	lu = f
	lv = k
	lw = g
	lx = 0
	ly = h
	lz = l
	lA = n
	lB = o
	lC = p
	lD = q
	lE = r
	lF = s
	lG = t
	lH = u
	lI = B
	lJ = j
	lK = CA
	lL = E
	goto aq
jf:
	Ck = 0
	Cl = m.Env.PyObject_IsTrue(m, bt)
	a = m.M
	if Ck <= Cl {
		Cm = Cl
		goto jg
	}
	Cy = bt
	Cz = 2549
	CA = Ck
	goto d5
I:
	Uu = m.G1
	Cu = *(*int32)(unsafe.Add(a, uint32(Uu)+uint32(_consts[44])))
	Uv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Cv = *(*int32)(unsafe.Add(a, uint32(Uv)+72))
	if Cv == 0 {
		goto jl
	}
	Uw = m.T0[Cv].(func(*base.Module, int32, int32) int32)(m, j, Cu)
	a = m.M
	bU = Uw
jm:
	if bU != 0 {
		goto jn
	}
	fq = 2557
	goto o
ji:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	Us = m.G1
	Ut = *(*int32)(unsafe.Add(a, uint32(Us)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hz
	kT = m.Env.PyObject_VectorcallMethod(m, Ut, b+48, int32(-2147483646), int32(0))
	a = m.M
	Fn373(m, j)
	a = m.M
	Cq = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < Cq {
		goto d6
	}
	Cr = Cq + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = Cr
	if Cr != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, hz)
	a = m.M
d6:
	if kT == 0 {
		fq = 2550
		goto o
	}
	Cs = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < Cs {
		goto I
	}
	Ct = Cs + -1
	*(*int32)(unsafe.Add(a, uint32(kT))) = Ct
	if Ct != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, kT)
	a = m.M
	goto I
jl:
	Ux = m.Env.PyObject_GetAttr(m, j, Cu)
	a = m.M
	bU = Ux
	goto jm
jn:
	Cw = 2557
	Cx = 0
	Uy = m.G1
	Uz = *(*int32)(unsafe.Add(a, uint32(Uy)+uint32(_consts[47])))
	fm = Fn387(m, Uz)
	a = m.M
	if fm != 0 {
		goto jj
	}
	Cy = bU
	Cz = Cw
	CA = Cx
	goto d5
jk:
	CB = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < CB {
		goto d7
	}
	CC = CB + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = CC
	if CC != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
d7:
	CD = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < CD {
		goto d8
	}
	CE = CD + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = CE
	if CE != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
d8:
	UA = m.G31
	if bu == UA {
		goto d9
	}
	UB = m.G30
	if bu == UB {
		goto d9
	}
	UC = m.G5
	if bu != UC {
		goto jo
	}
d9:
	UD = m.G31
	CH = base.B2i32(bu == UD)
jp:
	CI = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < CI {
		goto ea
	}
	CJ = CI + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = CJ
	if CJ != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
ea:
	if CH == 0 {
		goto J
	}
	CK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < CK {
		goto jq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = CK + 1
jq:
	UE = m.G1
	UF = *(*int32)(unsafe.Add(a, uint32(UE)+uint32(_consts[47])))
	fn = Fn387(m, UF)
	a = m.M
	if fn != 0 {
		goto jr
	}
	oE = 0
	aS = e
	aT = d
	aU = c
	aV = b
	aW = 2558
	aX = D
	aY = f
	aZ = g
	a0 = oE
	a1 = k
	a2 = oE
	a3 = h
	a4 = l
	a5 = n
	a6 = o
	a7 = p
	a8 = q
	a9 = r
	ba = s
	bb = t
	bc = B
	bd = j
	be = E
	bf = u
	bg = oE
	bh = c
	goto c
jo:
	CF = 0
	CG = m.Env.PyObject_IsTrue(m, bu)
	a = m.M
	if CF <= CG {
		CH = CG
		goto jp
	}
	gr = e
	gs = d
	gt = c
	gu = b
	gv = 2557
	gw = D
	gx = f
	gy = g
	gz = 0
	gA = k
	gB = CF
	gC = h
	gD = l
	gE = n
	gF = o
	gG = p
	gH = q
	gI = r
	gJ = s
	gK = t
	gL = B
	gM = j
	gN = E
	gO = u
	gP = bu
	goto y
J:
	UM = m.G1
	UN = *(*int32)(unsafe.Add(a, uint32(UM)+uint32(_consts[46])))
	cZ = Fn387(m, UN)
	a = m.M
	if cZ != 0 {
		goto js
	}
	fq = 2559
	goto o
jr:
	UG = m.G1
	CL = *(*int32)(unsafe.Add(a, uint32(UG)+uint32(_consts[10])))
	UH = *(*int32)(unsafe.Add(a, uint32(D)+4))
	CM = *(*int32)(unsafe.Add(a, uint32(UH)+72))
	if CM == 0 {
		goto jt
	}
	UI = m.T0[CM].(func(*base.Module, int32, int32) int32)(m, D, CL)
	a = m.M
	fo = UI
ju:
	if fo != 0 {
		goto jv
	}
	kU = 0
	lM = e
	lN = fn
	lO = 2558
	lP = D
	lQ = f
	lR = k
	lS = g
	lT = kU
	lU = h
	lV = l
	lW = n
	lX = o
	lY = p
	lZ = q
	l4 = r
	l5 = s
	l6 = t
	l7 = u
	l8 = B
	l9 = j
	ma = kU
	mb = c
	mc = kU
	md = kU
	me = E
	goto ar
jt:
	UJ = m.Env.PyObject_GetAttr(m, D, CL)
	a = m.M
	fo = UJ
	goto ju
jv:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fo
	CN = m.G1
	UK = *(*int32)(unsafe.Add(a, uint32(CN)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = UK
	UL = *(*int32)(unsafe.Add(a, uint32(CN)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fn
	kV = m.Env.PyObject_VectorcallMethod(m, UL, b+48, int32(-2147483644), int32(0))
	a = m.M
	Fn373(m, c)
	a = m.M
	CO = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < CO {
		goto eb
	}
	CP = CO + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = CP
	if CP != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
eb:
	CQ = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < CQ {
		goto ec
	}
	CR = CQ + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = CR
	if CR != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
ec:
	if kV == 0 {
		fq = 2558
		goto o
	}
	CS = *(*int32)(unsafe.Add(a, uint32(kV)))
	if 1073741823 < CS {
		goto J
	}
	CT = CS + -1
	*(*int32)(unsafe.Add(a, uint32(kV))) = CT
	if CT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, kV)
	a = m.M
	goto J
js:
	CU = 2559
	UO = m.G1
	UP = *(*int32)(unsafe.Add(a, uint32(UO)+uint32(_consts[45])))
	fp = Fn387(m, UP)
	a = m.M
	if fp == 0 {
		k1 = CU
		k2 = D
		k3 = k
		k4 = 0
		k5 = l
		k6 = n
		k7 = o
		k8 = p
		k9 = q
		la = r
		lb = s
		lc = t
		ld = u
		le = B
		lf = j
		lg = E
		lh = cZ
		goto D
	}
	UQ = m.G1
	UR = *(*int32)(unsafe.Add(a, uint32(UQ)+uint32(_consts[43])))
	hA = Fn387(m, UR)
	a = m.M
	if hA == 0 {
		k1 = CU
		k2 = D
		k3 = k
		k4 = fp
		k5 = l
		k6 = n
		k7 = o
		k8 = p
		k9 = q
		la = r
		lb = s
		lc = t
		ld = u
		le = B
		lf = j
		lg = E
		lh = cZ
		goto D
	}
	oF = 2559
	oG = 0
	US = m.G1
	UT = *(*int32)(unsafe.Add(a, uint32(US)+uint32(_consts[49])))
	kW = Fn387(m, UT)
	a = m.M
	if kW == 0 {
		kX = 0
		hT = e
		c9 = hA
		hU = oF
		hV = D
		hW = f
		hX = k
		hY = g
		hZ = kX
		h0 = fp
		h1 = h
		h2 = l
		h3 = n
		h4 = o
		h5 = p
		h6 = q
		h7 = r
		h8 = s
		h9 = t
		ia = u
		ib = B
		ic = j
		id = kX
		ie = cZ
		ig = kX
		ih = kX
		ii = oG
		ij = E
		goto B
	}
	UU = m.G1
	UV = *(*int32)(unsafe.Add(a, uint32(UU)+uint32(_consts[50])))
	oH = Fn387(m, UV)
	a = m.M
	if oH == 0 {
		oI = 0
		hT = e
		c9 = hA
		hU = oF
		hV = D
		hW = f
		hX = k
		hY = g
		hZ = oI
		h0 = fp
		h1 = h
		h2 = l
		h3 = n
		h4 = o
		h5 = p
		h6 = q
		h7 = r
		h8 = s
		h9 = t
		ia = u
		ib = B
		ic = j
		id = oI
		ie = cZ
		ig = kW
		ih = oI
		ii = oG
		ij = E
		goto B
	}
	S = m.Env.PyTuple_New(m, int32(5))
	a = m.M
	if S == 0 {
		CV = 0
		hT = e
		c9 = hA
		hU = oF
		hV = D
		hW = f
		hX = k
		hY = g
		hZ = CV
		h0 = fp
		h1 = h
		h2 = l
		h3 = n
		h4 = o
		h5 = p
		h6 = q
		h7 = r
		h8 = s
		h9 = t
		ia = u
		ib = B
		ic = j
		id = oH
		ie = cZ
		ig = kW
		ih = CV
		ii = oG
		ij = E
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(S)+32)) = oH
	*(*int32)(unsafe.Add(a, uint32(S)+28)) = kW
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = hA
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = fp
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = cZ
	hB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hB {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = hB + 1
	if hB == 1073741823 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = hB
	if hB != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aL:
	oJ = 16
	CW = E
jw:
	aP = *(*int32)(unsafe.Add(a, uint32(S+oJ)))
	CX = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < CX {
		goto jx
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = CX + 1
jx:
	Fn373(m, CW)
	a = m.M
	UW = m.G1
	CY = *(*int32)(unsafe.Add(a, uint32(UW)+uint32(_consts[44])))
	UX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	CZ = *(*int32)(unsafe.Add(a, uint32(UX)+72))
	if CZ == 0 {
		goto jy
	}
	UY = m.T0[CZ].(func(*base.Module, int32, int32) int32)(m, j, CY)
	a = m.M
	c0 = UY
jz:
	if c0 != 0 {
		goto jA
	}
	C9 = 2560
	Da = 0
jB:
	Jv = e
	Jw = C9
	Jx = D
	Jy = f
	Jz = g
	JA = 0
	JB = k
	JC = h
	JD = l
	JE = n
	JF = o
	JG = p
	JH = q
	JI = r
	JJ = s
	JK = t
	JL = B
	JM = j
	JN = aP
	JO = u
	JP = S
	JQ = Da
	goto be
jC:
	De = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < De {
		bH = D
		ft = k
		fu = h
		fv = l
		fw = n
		fx = o
		fy = p
		fz = q
		fA = r
		fB = s
		fC = t
		fD = u
		fE = B
		fF = j
		fG = aP
		goto m
	}
	Df = De + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = Df
	if Df == 0 {
		DH = D
		DI = k
		DJ = h
		DK = l
		DL = n
		DM = o
		DN = p
		DO = q
		DP = r
		DQ = s
		DR = t
		DS = u
		DT = B
		DU = j
		DV = aP
		DW = S
		goto ce
	}
	bH = D
	ft = k
	fu = h
	fv = l
	fw = n
	fx = o
	fy = p
	fz = q
	fA = r
	fB = s
	fC = t
	fD = u
	fE = B
	fF = j
	fG = aP
	goto m
jy:
	UZ = m.Env.PyObject_GetAttr(m, j, CY)
	a = m.M
	c0 = UZ
	goto jz
K:
	Dd = oJ + 4
	if Dd != 36 {
		oJ = Dd
		CW = aP
		goto jw
	}
	goto jC
jD:
	Db = *(*int32)(unsafe.Add(a, uint32(kZ)))
	if 1073741823 < Db {
		goto K
	}
	Dc = Db + -1
	*(*int32)(unsafe.Add(a, uint32(kZ))) = Dc
	if Dc != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, kZ)
	a = m.M
	goto K
jA:
	bv = Fn541(m, c0, aP)
	a = m.M
	if bv == 0 {
		kY = 0
		DZ = 2560
		D0 = D
		D1 = k
		D2 = kY
		D3 = l
		D4 = n
		D5 = o
		D6 = p
		D7 = q
		D8 = r
		D9 = s
		Ea = t
		Eb = u
		Ec = B
		Ed = j
		Ee = aP
		Ef = S
		Eg = kY
		Eh = kY
		Ei = kY
		Ej = c0
		goto cd
	}
	C0 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < C0 {
		goto ed
	}
	C1 = C0 + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = C1
	if C1 != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
ed:
	U0 = m.G31
	if bv == U0 {
		goto ee
	}
	U1 = m.G30
	if bv == U1 {
		goto ee
	}
	U2 = m.G5
	if bv != U2 {
		goto jE
	}
ee:
	U3 = m.G31
	C4 = base.B2i32(bv == U3)
jF:
	C5 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < C5 {
		goto ef
	}
	C6 = C5 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = C6
	if C6 != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ef:
	if C4 == 0 {
		goto K
	}
	C7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C7 {
		goto jG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = C7 + 1
jG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	C8 = 0
	U4 = m.G1
	U5 = *(*int32)(unsafe.Add(a, uint32(U4)+uint32(_consts[9])))
	kZ = m.Env.PyObject_VectorcallMethod(m, U5, b+48, int32(-2147483646), C8)
	a = m.M
	Fn373(m, c)
	a = m.M
	if kZ != 0 {
		goto jD
	}
	C9 = 2561
	Da = C8
	goto jB
jE:
	C2 = 0
	C3 = m.Env.PyObject_IsTrue(m, bv)
	a = m.M
	if C2 <= C3 {
		C4 = C3
		goto jF
	}
	pV = e
	pW = 2560
	pX = D
	pY = f
	pZ = g
	p0 = 0
	p1 = k
	p2 = h
	p3 = l
	p4 = n
	p5 = o
	p6 = p
	p7 = q
	p8 = r
	p9 = s
	qa = t
	qb = B
	qc = j
	qd = aP
	qe = u
	qf = S
	qg = bv
	qh = C2
	goto as
i3:
	U9 = m.Env.PyObject_GetAttr(m, j, Dg)
	a = m.M
	c2 = U9
	goto i4
i5:
	Di = 0
	Va = m.G1
	Vb = *(*int32)(unsafe.Add(a, uint32(Va)+uint32(_consts[17])))
	Vc = m.Env.PyObject_SetItem(m, c2, c1, Vb)
	a = m.M
	if !(Di <= Vc) {
		oL = c2
		oM = 2542
		oN = af
		oO = 0
		oP = ak
		oQ = Di
		oR = c1
		goto aK
	}
	Dj = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < Dj {
		bF = k0
		E = c1
		goto aJ
	}
	Dk = Dj + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = Dk
	if Dk != 0 {
		bF = k0
		E = c1
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
	bF = k0
	E = c1
	goto aJ
gl:
	DE = *(*int32)(unsafe.Add(a, uint32(bG)))
	if !(DE <= 1073741823) {
		DF = 0
		bH = li
		ft = hC
		fu = hD
		fv = hE
		fw = hF
		fx = hG
		fy = hH
		fz = hI
		fA = hJ
		fB = hK
		fC = hL
		fD = hM
		fE = DF
		fF = DF
		fG = 0
		goto m
	}
	DG = DE + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = DG
	fs = 0
	if DG != 0 {
		bH = li
		ft = hC
		fu = hD
		fv = hE
		fw = hF
		fx = hG
		fy = hH
		fz = hI
		fA = hJ
		fB = hK
		fC = hL
		fD = hM
		fE = fs
		fF = fs
		fG = fs
		goto m
	}
	DH = li
	DI = hC
	DJ = hD
	DK = hE
	DL = hF
	DM = hG
	DN = hH
	DO = hI
	DP = hJ
	DQ = hK
	DR = hL
	DS = hM
	DT = fs
	DU = fs
	DV = fs
	DW = bG
	goto ce
gj:
	DY = DX + 1
	*(*int32)(unsafe.Add(a, uint32(bH))) = DY
	j1 = e
	j2 = 0
	j3 = d
	j4 = c
	j5 = b
	j6 = bH
	m7 = bH
	j7 = f
	j8 = ft
	j9 = g
	m8 = DY
	ka = fu
	kb = fv
	kc = fw
	kd = fx
	ke = fy
	kf = fz
	kg = fA
	kh = fB
	ki = fC
	kj = fD
	kk = fE
	kl = fF
	km = fG
	goto ad
f:
	V6 = m.G1
	V7 = *(*int32)(unsafe.Add(a, uint32(V6)+uint32(_consts[18])))
	aK = Fn387(m, V7)
	a = m.M
	if aK == 0 {
		HV = g7
		goto bL
	}
	lp = 2452
	hQ = 0
	bV = m.Env.PyLong_FromLong(m, aE)
	a = m.M
	if bV == hQ {
		fS = e
		fT = aK
		fU = lp
		fV = hQ
		fW = aD
		fX = aR
		goto k
	}
	fM = m.Env.PyNumber_Negative(m, aD)
	a = m.M
	if fM != 0 {
		goto jH
	}
	ag = 0
	JT = e
	JU = aK
	JV = lp
	JW = i
	JX = hQ
	JY = aD
	JZ = ag
	J0 = aR
	J1 = ag
	J2 = ag
	J3 = ag
	J4 = ag
	J5 = ag
	J6 = ag
	J7 = ag
	J8 = ag
	J9 = ag
	Ka = ag
	Kb = ag
	Kc = ag
	Kd = bV
	Ke = ag
	Kf = ag
	goto fc
eg:
	m.Env.X_Py_Dealloc(m, Hg)
	a = m.M
	aD = He
	aR = Hf
	goto f
f4:
	GV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < GV {
		goto jI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = GV + 1
jI:
	VS = m.G1
	VT = *(*int32)(unsafe.Add(a, uint32(VS)+uint32(_consts[43])))
	hO = Fn387(m, VT)
	a = m.M
	if hO != 0 {
		goto jJ
	}
	KJ = e
	KK = 2448
	KL = 0
	goto e6
f5:
	Vi = m.Env.PyObject_GetAttr(m, d, Ge)
	a = m.M
	c3 = Vi
	goto f6
f7:
	Gg = 0
	Vj = m.G1
	Vk = *(*int32)(unsafe.Add(a, uint32(Vj)+uint32(_consts[11])))
	Gh = Fn551(m, c3, Vk, 1)
	a = m.M
	if !(Gg <= Gh) {
		bI = e
		bJ = c3
		bK = 2436
		bL = Gg
		goto d
	}
	Gi = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < Gi {
		goto eh
	}
	Gj = Gi + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = Gj
	if Gj != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
eh:
	if Gh == 0 {
		goto jK
	}
	Vl = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(Vl)+uint32(_consts[17])))
	Gk = *(*int32)(unsafe.Add(a, uint32(pJ)))
	if Gk <= 1073741823 {
		goto jL
	}
	L = pJ
p:
	Vy = m.G1
	Gv = *(*int32)(unsafe.Add(a, uint32(Vy)+uint32(_consts[31])))
	Vz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Gw = *(*int32)(unsafe.Add(a, uint32(Vz)+72))
	if Gw == 0 {
		goto jM
	}
	VA = m.T0[Gw].(func(*base.Module, int32, int32) int32)(m, e, Gv)
	a = m.M
	c5 = VA
jN:
	if c5 != 0 {
		goto jO
	}
	q8 = e
	q9 = d
	ra = c
	rb = 2443
	rc = i
	rd = L
	re = 0
	goto ak
jL:
	*(*int32)(unsafe.Add(a, uint32(pJ))) = Gk + 1
	Vw = m.G1
	Vx = *(*int32)(unsafe.Add(a, uint32(Vw)+uint32(_consts[17])))
	L = Vx
	goto p
jK:
	Vm = m.G1
	Gl = *(*int32)(unsafe.Add(a, uint32(Vm)+uint32(_consts[24])))
	Vn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Gm = *(*int32)(unsafe.Add(a, uint32(Vn)+72))
	if Gm == 0 {
		goto jP
	}
	Vo = m.T0[Gm].(func(*base.Module, int32, int32) int32)(m, c, Gl)
	a = m.M
	c4 = Vo
jQ:
	if c4 != 0 {
		goto jR
	}
	ap = e
	aq = 2438
	ar = 0
	goto b
jP:
	Vp = m.Env.PyObject_GetAttr(m, c, Gl)
	a = m.M
	c4 = Vp
	goto jQ
jR:
	Gn = 0
	Go = Fn564(m, d, c4)
	a = m.M
	if !(Gn <= Go) {
		bI = e
		bJ = c4
		bK = 2438
		bL = Gn
		goto d
	}
	Gp = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < Gp {
		goto ei
	}
	Gq = Gp + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = Gq
	if Gq != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
ei:
	if Go == 0 {
		goto jS
	}
	Vq = m.G1
	Gr = *(*int32)(unsafe.Add(a, uint32(Vq)+uint32(_consts[24])))
	Vr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Gs = *(*int32)(unsafe.Add(a, uint32(Vr)+72))
	if Gs == 0 {
		goto jT
	}
	Vs = m.T0[Gs].(func(*base.Module, int32, int32) int32)(m, c, Gr)
	a = m.M
	pK = Vs
jU:
	if pK != 0 {
		L = pK
		goto p
	}
	ap = e
	aq = 2439
	ar = 0
	goto b
jS:
	Vu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Vv = m.G36
	if Vu != Vv {
		goto jV
	}
	Gt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Gt {
		L = d
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Gt + 1
	L = d
	goto p
jT:
	Vt = m.Env.PyObject_GetAttr(m, c, Gr)
	a = m.M
	pK = Vt
	goto jU
jV:
	Gu = m.Env.PyNumber_Long(m, d)
	a = m.M
	if Gu != 0 {
		L = Gu
		goto p
	}
	ap = e
	aq = 2441
	ar = 0
	goto b
jM:
	VB = m.Env.PyObject_GetAttr(m, e, Gv)
	a = m.M
	c5 = VB
	goto jN
jO:
	Gx = 0
	bw = Fn577(m, c5, L, Gx)
	a = m.M
	if bw == 0 {
		fS = e
		fT = c5
		fU = 2443
		fV = 0
		fW = Gx
		fX = L
		goto k
	}
	Gy = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < Gy {
		goto ej
	}
	Gz = Gy + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = Gz
	if Gz != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
ej:
	VC = m.G1
	GA = *(*int32)(unsafe.Add(a, uint32(VC)+uint32(_consts[24])))
	VD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	GB = *(*int32)(unsafe.Add(a, uint32(VD)+72))
	if GB == 0 {
		goto jW
	}
	VE = m.T0[GB].(func(*base.Module, int32, int32) int32)(m, c, GA)
	a = m.M
	c6 = VE
jX:
	if c6 != 0 {
		goto jY
	}
	H0 = 2444
	goto bJ
jW:
	VF = m.Env.PyObject_GetAttr(m, c, GA)
	a = m.M
	c6 = VF
	goto jX
jY:
	VG = m.G1
	VH = *(*int32)(unsafe.Add(a, uint32(VG)+uint32(_consts[11])))
	fK = Fn574(m, VH, c6, 1)
	a = m.M
	if fK == 0 {
		N = 0
		ja = e
		jb = d
		jc = c
		jd = b
		je = 2444
		jf = i
		jg = N
		jh = N
		ji = L
		jj = bw
		jk = N
		jl = N
		jm = N
		jn = N
		jo = N
		jp = N
		jq = N
		jr = N
		js = N
		jt = N
		ju = N
		jv = N
		jw = N
		jx = N
		jy = N
		jz = N
		jA = c6
		goto a7
	}
	GC = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < GC {
		goto ek
	}
	GD = GC + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = GD
	if GD != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
ek:
	GE = 0
	GF = Fn578(m, bw, fK)
	a = m.M
	if !(GE <= GF) {
		fS = e
		fT = fK
		fU = 2444
		fV = GE
		fW = bw
		fX = L
		goto k
	}
	GG = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < GG {
		goto el
	}
	GH = GG + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = GH
	if GH != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
el:
	if GF == 0 {
		aD = bw
		aR = L
		goto f
	}
	VI = m.G1
	GI = *(*int32)(unsafe.Add(a, uint32(VI)+uint32(_consts[24])))
	VJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	GJ = *(*int32)(unsafe.Add(a, uint32(VJ)+72))
	if GJ == 0 {
		goto jZ
	}
	VK = m.T0[GJ].(func(*base.Module, int32, int32) int32)(m, c, GI)
	a = m.M
	c7 = VK
j0:
	if c7 != 0 {
		goto j1
	}
	H0 = 2445
	goto bJ
jZ:
	VL = m.Env.PyObject_GetAttr(m, c, GI)
	a = m.M
	c7 = VL
	goto j0
j1:
	GK = 0
	VM = m.G1
	VN = *(*int32)(unsafe.Add(a, uint32(VM)+uint32(_consts[11])))
	fL = Fn574(m, VN, c7, 1)
	a = m.M
	if fL == 0 {
		fS = e
		fT = c7
		fU = 2445
		fV = GK
		fW = bw
		fX = L
		goto k
	}
	GL = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < GL {
		goto em
	}
	GM = GL + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = GM
	if GM != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
em:
	GN = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < GN {
		goto en
	}
	GO = GN + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = GO
	if GO != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
en:
	GP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < GP {
		goto j2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = GP + 1
j2:
	VO = m.G1
	VP = *(*int32)(unsafe.Add(a, uint32(VO)+uint32(_consts[49])))
	hN = Fn387(m, VP)
	a = m.M
	if hN == 0 {
		HW = 2446
		HX = GK
		HY = fL
		HZ = L
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	VQ = m.G1
	VR = *(*int32)(unsafe.Add(a, uint32(VQ)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hN
	GQ = 0
	ll = m.Env.PyObject_VectorcallMethod(m, VR, b+48, int32(-2147483646), GQ)
	a = m.M
	Fn373(m, c)
	a = m.M
	GR = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < GR {
		goto eo
	}
	GS = GR + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = GS
	if GS != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
eo:
	if ll == 0 {
		rf = e
		rg = d
		rh = c
		ri = 2446
		rj = i
		rk = GQ
		rl = L
		rm = fL
		rn = 0
		goto aj
	}
	GT = *(*int32)(unsafe.Add(a, uint32(ll)))
	if 1073741823 < GT {
		aD = fL
		aR = L
		goto f
	}
	GU = GT + -1
	*(*int32)(unsafe.Add(a, uint32(ll))) = GU
	if GU == 0 {
		He = fL
		Hf = L
		Hg = ll
		goto eg
	}
	aD = fL
	aR = L
	goto f
jJ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	VU = m.G1
	VV = *(*int32)(unsafe.Add(a, uint32(VU)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hO
	GW = 0
	lm = m.Env.PyObject_VectorcallMethod(m, VV, b+48, int32(-2147483646), GW)
	a = m.M
	Fn373(m, c)
	a = m.M
	GX = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < GX {
		goto ep
	}
	GY = GX + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = GY
	if GY != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
ep:
	if lm == 0 {
		ap = e
		aq = 2448
		ar = GW
		goto b
	}
	GZ = *(*int32)(unsafe.Add(a, uint32(lm)))
	if 1073741823 < GZ {
		goto eq
	}
	G2 = GZ + -1
	*(*int32)(unsafe.Add(a, uint32(lm))) = G2
	if G2 != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, lm)
	a = m.M
eq:
	G3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G3 {
		goto j3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G3 + 1
j3:
	VW = m.G1
	VX = *(*int32)(unsafe.Add(a, uint32(VW)+uint32(_consts[49])))
	hP = Fn387(m, VX)
	a = m.M
	if hP == 0 {
		pL = 0
		HW = 2449
		HX = pL
		HY = pL
		HZ = pL
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	VY = m.G1
	VZ = *(*int32)(unsafe.Add(a, uint32(VY)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hP
	pM = 0
	ln = m.Env.PyObject_VectorcallMethod(m, VZ, b+48, int32(-2147483646), pM)
	a = m.M
	Fn373(m, c)
	a = m.M
	G4 = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < G4 {
		goto er
	}
	G6 = G4 + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = G6
	if G6 != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
er:
	if ln == 0 {
		ap = e
		aq = 2449
		ar = pM
		goto b
	}
	G7 = *(*int32)(unsafe.Add(a, uint32(ln)))
	if 1073741823 < G7 {
		goto es
	}
	G8 = G7 + -1
	*(*int32)(unsafe.Add(a, uint32(ln))) = G8
	if G8 != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, ln)
	a = m.M
es:
	V0 = m.G1
	G9 = *(*int32)(unsafe.Add(a, uint32(V0)+uint32(_consts[24])))
	V1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ha = *(*int32)(unsafe.Add(a, uint32(V1)+72))
	if Ha == 0 {
		goto j4
	}
	V2 = m.T0[Ha].(func(*base.Module, int32, int32) int32)(m, c, G9)
	a = m.M
	c8 = V2
j5:
	if c8 != 0 {
		goto j6
	}
	ap = e
	aq = 2450
	ar = pM
	goto b
j4:
	V3 = m.Env.PyObject_GetAttr(m, c, G9)
	a = m.M
	c8 = V3
	goto j5
j6:
	V4 = m.G1
	V5 = *(*int32)(unsafe.Add(a, uint32(V4)+uint32(_consts[11])))
	lo = Fn574(m, V5, c8, 1)
	a = m.M
	if lo == 0 {
		H2 = 2450
		H3 = 0
		H4 = c8
		goto bC
	}
	Hb = *(*int32)(unsafe.Add(a, uint32(c8)))
	if !(Hb <= 1073741823) {
		aD = lo
		aR = 0
		goto f
	}
	Hc = Hb + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = Hc
	Hd = 0
	if Hc != 0 {
		aD = lo
		aR = Hd
		goto f
	}
	He = lo
	Hf = Hd
	Hg = c8
	goto eg
jH:
	V8 = m.G1
	V9 = *(*int32)(unsafe.Add(a, uint32(V8)+uint32(_consts[20])))
	fN = m.Env.PyNumber_Multiply(m, V9, fM)
	a = m.M
	if fN == 0 {
		W = 0
		lM = e
		lN = aK
		lO = lp
		lP = i
		lQ = hQ
		lR = aD
		lS = W
		lT = aR
		lU = W
		lV = W
		lW = W
		lX = W
		lY = W
		lZ = W
		l4 = W
		l5 = W
		l6 = W
		l7 = W
		l8 = W
		l9 = W
		ma = bV
		mb = fM
		mc = W
		md = W
		me = W
		goto ar
	}
	Hh = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < Hh {
		goto et
	}
	Hi = Hh + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = Hi
	if Hi != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
et:
	Wa = m.G1
	Wb = *(*int32)(unsafe.Add(a, uint32(Wa)+uint32(_consts[28])))
	hR = m.Env.PyNumber_Add(m, Wb, fN)
	a = m.M
	if hR != 0 {
		goto f1
	}
	ah = 0
	Hj = aK
	Hk = lp
	Hl = i
	Hm = hQ
	Hn = aD
	Ho = ah
	Hp = aR
	Hq = ah
	Hr = ah
	Hs = ah
	Ht = ah
	Hu = ah
	Hv = ah
	Hw = ah
	Hx = ah
	Hy = ah
	Hz = ah
	HA = ah
	HB = ah
	HC = bV
	HD = fN
	HE = ah
	HF = ah
	goto bQ
f2:
	pO = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	pP = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	HI = *(*int32)(unsafe.Add(a, uint32(pP)))
	if 1073741823 < HI {
		goto j7
	}
	*(*int32)(unsafe.Add(a, uint32(pP))) = HI + 1
j7:
	HJ = *(*int32)(unsafe.Add(a, uint32(pO)))
	if 1073741823 < HJ {
		goto j8
	}
	*(*int32)(unsafe.Add(a, uint32(pO))) = HJ + 1
j8:
	HK = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < HK {
		goto eu
	}
	HL = HK + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = HL
	if HL != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
eu:
	hS = pO
	HM = b + 48
	pQ = pP
	HN = 4
	goto f3
eB:
	Wk = *(*int32)(unsafe.Add(a, uint32(gQ)))
	j1 = jF
	j2 = jL
	j3 = jG
	j4 = jH
	j5 = jI
	j6 = jJ
	m7 = gQ
	j7 = j0
	j8 = jM
	j9 = jK
	m8 = Wk
	ka = jN
	kb = jO
	kc = jP
	kd = jY
	ke = jQ
	kf = jR
	kg = jS
	kh = jT
	ki = jZ
	kj = jU
	kk = jV
	kl = jX
	km = jW
	goto ad
}
func Fn6420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, eU, b, eV, aT, aU, bs, eW, bt, eX, G, aq, eY, eZ, e0, ar int32
	var bu, c, as, e1, bv, e2, bw, e3, at, e4, e5, e6, bx, by, e7, j int32
	var aV, e8, bz, bA, H, e9, bB, bC, bD, d, bE, fa, bF, bG, I, aW int32
	var bH, bI, aX, fb, aY, C, fc, au, aZ, bJ, bK, bL, bM, bN, ab, bO int32
	var bP, bQ, fd, av, bR, bS, bT, bU, aw, bV, bW, bX, bY, ac, fe, a0 int32
	var J, ff, bZ, a1, b0, a2, b1, fg, ax, g, h, fh, b2, fi, b3, fj int32
	var fk, v, b4, fl, a3, fm, ad, b5, b6, fn, fo, fp, a4, fq, fr, b7 int32
	var b8, fs, ft, b9, ca, cb, ae, cc, cd, ce, cf, cg, ch, ci, cj, fu int32
	var a5, fv, af, ck, cl, fw, fx, fy, cm, a6, fz, cn, fA, co, fB, fC int32
	var w, cp, fD, a7, fE, ag, cq, cr, fF, fG, fH, a8, ah, cs, ct, cu int32
	var cv, cw, cx, ay, cy, fI, a9, fJ, ai, cz, cA, fK, fL, fM, cB, ba int32
	var bb, fN, fO, D, fP, cC, fQ, cD, fR, fS, p, cE, cF, bc, fT, fU int32
	var R, fV, cG, fW, cH, fX, fY, K, fZ, f0, az, bd, cI, cJ, cK, cL int32
	var be, aj, cM, cN, f1, f2, ak, cO, cP, cQ, cR, cS, cT, cU, bf, cV int32
	var cW, aA, f3, f4, f5, f6, S, cX, bg, cY, cZ, T, f7, c0, f8, c1 int32
	var f9, ga, c2, c3, c4, c5, bh, bi, c6, U, gb, c7, gc, c8, gd, ge int32
	var c9, aB, da, db, gf, dc, gg, dd, gh, gi, k, de, df, gj, gk, dg int32
	var dh, di, dj, aC, gl, dk, gm, bj, aD, aE, aF, dl, i, aG, al, q int32
	var x, gn, gp, dm, gq, bk, dn, bl, do, bm, dp, aH, bn, dq, gr, gs int32
	var gt, dr, ds, bo, dt, l, aI, du, dv, dw, gu, gv, am, dx, dy, dz int32
	var dA, dB, bp, dC, V, an, dD, aJ, dE, dF, dG, dH, dI, dJ, gw, dK int32
	var gx, dL, gy, gz, gA, dM, gB, gC, gD, gE, W, dN, dO, gF, dP, dQ int32
	var dR, dS, dT, r, s, t, dU, dV, e, f, L, N, O, aK, dW, dX int32
	var n, y, X, dY, aL, dZ, d0, d1, aM, d2, d3, d4, d5, d6, d7, z int32
	var Y, Z, aa, gG, d8, gH, gI, gJ, d9, gK, gL, gM, gN, o, ea, eb int32
	var ec, ed, gO, gP, gQ, gR, gS, bq, ee, ef, gT, aN, P, eg, aO, eh int32
	var ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, aP, ew int32
	var ex, ey, ez, eA, eB, eC, eD, eE, eF, E, F, eG, eH, eI, eJ, Q int32
	var aQ, eK, eL, aR, eM, eN, eO, A, B, u, eP, eQ, aS, eR, eS, eT int32
	var ao, ap int32
	var gU int64
	_, _ = e0, e6
	br = 0
	eU = m.G0
	b = eU - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = br
	eV = m.G1
	gU = *(*int64)(unsafe.Add(a, uint32(eV)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gU
	if l3 == br {
		goto K
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aT < 0 {
		goto c
	}
	if aT == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto aB
	default:
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = at + 46992
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at + 98896
	e4 = m.G10
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_Format(m, e5, at+98279, b)
	a = m.M
c:
	eT = m.G1
	Fn6214(m, eT+46960, 495, eT+2050)
	a = m.M
	ao = 0
	ap = b
h:
	m.G0 = ap + 96
	return ao
M:
	aV = 0
	if j == aV {
		Q = aV
		goto d
	}
	e8 = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[52])))
	H = m.Env.X_PyType_Lookup(m, bz, bA)
	a = m.M
	if H == 0 {
		goto aD
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(e9)+136))
	if bB != 0 {
		goto aE
	}
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bC {
		d = H
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bC + 1
	d = H
N:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bE
	fa = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[53])))
	I = m.Env.X_PyType_Lookup(m, bF, bG)
	a = m.M
	if I == bE {
		goto aF
	}
	aW = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(aW)+136))
	if bH != 0 {
		goto aG
	}
	bI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bI {
		aY = aW
		C = I
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bI + 1
	aY = aW
	C = I
O:
	fc = m.G43
	if aY == fc {
		goto aH
	}
	bN = 0
	ab = C
	bO = b + 68
	bP = -2147483648
aI:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bN
	fd = Fn6204(m, ab, bO, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fd
	av = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if av == bQ {
		goto k
	}
	bR = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bR {
		goto k
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = bS
	if bS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bT {
		goto P
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bU
	if bU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
P:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aw == 0 {
		goto l
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bV {
		goto Q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bW
	if bW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bX {
		goto R
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bY
	if bY != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	ac = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	a0 = fe
aJ:
	J = *(*int32)(unsafe.Add(a, uint32(a0)))
	if J == 0 {
		goto aK
	}
	ff = m.G5
	if J != ff {
		goto aL
	}
aK:
	bZ = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if bZ != 0 {
		a0 = bZ
		goto aJ
	}
	a1 = 0
	ax = a1
	g = a1
	h = a1
aM:
	fh = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[54])))
	fi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(fi)+72))
	if b3 == 0 {
		goto aN
	}
	fj = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, c, b2)
	a = m.M
	v = fj
aO:
	if v != 0 {
		goto aP
	}
	e = 0
	f = 520
a:
	L = e
	N = 0
	O = f
m:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aK == 0 {
		n = L
		y = N
		X = O
		goto e
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dW {
		n = L
		y = N
		X = O
		goto e
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dX
	if dX != 0 {
		n = L
		y = N
		X = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	n = L
	y = N
	X = O
e:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dY
	aL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aL == dY {
		goto n
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dZ {
		goto n
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d0
	if d0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
n:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d1
	aM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aM == d1 {
		goto o
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d2 {
		goto o
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d3
	if d3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
o:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d4
	if y == d4 {
		goto p
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d5 {
		goto p
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d6
	if d6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	d7 = m.G1
	Fn6214(m, d7+46960, X, d7+2050)
	a = m.M
	Fn6345(m, ac, b+92, b+88, b+84)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if aa == 0 {
		P = z
		goto q
	}
	gG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(gG)+64))
	if d8 != 0 {
		goto aQ
	}
	gH = m.Env.PyObject_Call(m, d, aa, int32(0))
	a = m.M
	o = gH
S:
	ea = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ea {
		goto T
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eb
	if eb != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	ec = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ec {
		goto U
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ed
	if ed != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
U:
	if o == 0 {
		P = z
		goto q
	}
	gO = m.G31
	if o == gO {
		goto V
	}
	gP = m.G30
	if o == gP {
		goto V
	}
	gQ = m.G5
	if o != gQ {
		goto aR
	}
V:
	gR = m.G31
	bq = base.B2i32(o == gR)
aS:
	ee = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ee {
		goto W
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ef
	if ef != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	if bq < 0 {
		P = z
		goto q
	}
	if bq != 0 {
		goto aT
	}
	gT = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn6238(m, gT, z, Y, Z)
	a = m.M
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	P = aN
q:
	eg = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	aO = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ax
	if aO == 0 {
		goto r
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eh {
		goto r
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ei
	if ei != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
r:
	if g == 0 {
		goto s
	}
	ej = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ej {
		goto s
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ek
	if ek != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if h == 0 {
		E = n
		F = P
		goto i
	}
	el = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < el {
		E = n
		F = P
		goto i
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = em
	if em != 0 {
		E = n
		F = P
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	E = n
	F = P
i:
	if F == 0 {
		Q = E
		goto d
	}
	eG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eG {
		Q = E
		goto d
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eH
	if eH != 0 {
		Q = E
		goto d
	}
	eI = E
	eJ = F
aU:
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
	Q = eI
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aQ == 0 {
		goto t
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eK {
		goto t
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eL
	if eL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
t:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aR == 0 {
		goto u
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eM {
		goto u
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eN
	if eN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
u:
	eO = m.G1
	Fn6214(m, eO+46960, 519, eO+2050)
	a = m.M
	A = Q
	B = 0
	u = b
f:
	if A == 0 {
		goto v
	}
	eP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eP {
		goto v
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eQ
	if eQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	aS = *(*int32)(unsafe.Add(a, uint32(u)+60))
	if aS == 0 {
		ao = B
		ap = u
		goto h
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eR {
		ao = B
		ap = u
		goto h
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eS
	if eS != 0 {
		ao = B
		ap = u
		goto h
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	ao = B
	ap = u
	goto h
aV:
	e7 = m.Env.PyObject_GetAttr(m, c, bv)
	a = m.M
	j = e7
	goto M
aW:
	if G == 0 {
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bx {
		goto c
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = by
	if by != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
w:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	e1 = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[55])))
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(e2)+72))
	if bw == as {
		goto aV
	}
	e3 = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, c, bv)
	a = m.M
	j = e3
	goto M
K:
	if l2 != 1 {
		goto aC
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bu {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bu + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	c = ar
	goto w
L:
	eW = m.G1
	bt = 0
	eX = Fn6335(m, l3, l1+l2<<2, b+64, b+60, l2, aT, eW+46992, bt)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if eX < bt {
		goto aW
	}
	if l2 != 0 {
		c = G
		goto w
	}
	if G != 0 {
		c = G
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq + 46992
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq + 98896
	eY = m.G10
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_Format(m, eZ, aq+98279, b+32)
	a = m.M
	goto c
aB:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bs {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bs + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	goto L
b:
	dU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dU {
		e = r
		f = t
		goto a
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dV
	if dV != 0 {
		e = r
		f = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	e = r
	f = t
	goto a
X:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dT
	r = dT
	s = dR
	t = dS
	goto b
Y:
	cc = 0
	cd = Fn6361(m, v, ae)
	a = m.M
	if cc <= cd {
		goto aZ
	}
	r = cc
	s = v
	t = 520
	goto b
g:
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b9 {
		Q = aV
		goto d
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ca
	cb = 0
	if ca != 0 {
		Q = cb
		goto d
	}
	eI = cb
	eJ = j
	goto aU
aD:
	fs = m.G4
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	m.Env.PyErr_SetObject(m, ft, bA)
	a = m.M
	goto g
aE:
	bD = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, H, j, bz)
	a = m.M
	if bD == 0 {
		goto g
	}
	d = bD
	goto N
l:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b7 {
		goto g
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b8
	if b8 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto g
aF:
	fq = m.G4
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	m.Env.PyErr_SetObject(m, fr, bG)
	a = m.M
	goto l
aG:
	aX = m.T0[bH].(func(*base.Module, int32, int32, int32) int32)(m, I, j, bF)
	a = m.M
	if aX == 0 {
		goto l
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	aY = fb
	C = aX
	goto O
aH:
	au = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	aZ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bJ {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bJ + 1
a0:
	bK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bK {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bK + 1
a1:
	bL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bL {
		goto Z
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bM
	if bM != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Z:
	bN = au
	ab = aZ
	bO = b + 64
	bP = 1
	goto aI
aL:
	b0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = b0 + 1
a2:
	a2 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < b1 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = b1 + 1
a3:
	fg = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	ax = J
	g = a2
	h = fg
	goto aM
aN:
	fk = m.Env.PyObject_GetAttr(m, c, b2)
	a = m.M
	v = fk
	goto aO
aP:
	b4 = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[56])))
	a3 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[57])))
	fm = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fl, a3, fm)
	a = m.M
	if ad == 0 {
		goto a4
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b5 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = b5 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	ae = ad
	goto Y
a4:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto aa
	}
	fn = m.G11
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_GivenExceptionMatches(m, b6, fo)
	a = m.M
	if fp != 0 {
		goto a6
	}
	dR = v
	dS = 520
	goto X
aa:
	a4 = Fn6217(m, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a4
	if a4 != 0 {
		ae = a4
		goto Y
	}
	r = 0
	s = v
	t = 520
	goto b
a6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
aZ:
	ce = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ce {
		goto ab
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cf
	if cf != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ab:
	cg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cg {
		goto ac
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ch
	if ch != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ac:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ci
	if cd == ci {
		goto a7
	}
	cj = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[56])))
	a5 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[58])))
	fv = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fu, a5, fv)
	a = m.M
	if af == 0 {
		goto a8
	}
	ck = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ck {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ck + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af
	U = af
ba:
	gb = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[54])))
	gc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(gc)+76))
	if c8 == 0 {
		goto bb
	}
	gd = m.T0[c8].(func(*base.Module, int32, int32, int32) int32)(m, c, c7, U)
	a = m.M
	c9 = gd
bc:
	aB = 0
	if aB <= c9 {
		goto bd
	}
	e = aB
	f = 521
	goto a
x:
	dD = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	aJ = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = ax
	if aJ == 0 {
		goto y
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dE {
		goto y
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dF
	if dF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
y:
	if g == 0 {
		goto z
	}
	dG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dG {
		goto z
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dH
	if dH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	if h == 0 {
		goto A
	}
	dI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dI {
		goto A
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dJ
	if dJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	gw = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[59])))
	gx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(gx)+64))
	if dL != 0 {
		goto be
	}
	gy = m.Env.PyObject_Call(m, d, dK, int32(0))
	a = m.M
	W = gy
ad:
	dN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dN {
		goto ae
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dO
	if dO != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	if W != 0 {
		goto bf
	}
	gF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	E = V
	F = gF
	goto i
af:
	*(*int32)(unsafe.Add(a, uint32(bp))) = dC + 1
	V = dB
	an = bp
	goto x
a7:
	fz = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[54])))
	fA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = *(*int32)(unsafe.Add(a, uint32(fA)+72))
	if co == 0 {
		goto bg
	}
	fB = m.T0[co].(func(*base.Module, int32, int32) int32)(m, c, cn)
	a = m.M
	w = fB
bh:
	if w != 0 {
		goto bi
	}
	e = 0
	f = 527
	goto a
a8:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto ag
	}
	fw = m.G11
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_GivenExceptionMatches(m, cl, fx)
	a = m.M
	if fy != 0 {
		goto bj
	}
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cm
	e = cm
	f = 521
	goto a
ag:
	a6 = Fn6217(m, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a6
	if a6 != 0 {
		U = a6
		goto ba
	}
	e = 0
	f = 521
	goto a
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bg:
	fC = m.Env.PyObject_GetAttr(m, c, cn)
	a = m.M
	w = fC
	goto bh
bi:
	cp = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[56])))
	a7 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[60])))
	fE = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fD, a7, fE)
	a = m.M
	if ag == 0 {
		goto bk
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cq {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cq + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag
	ah = ag
bm:
	cs = 0
	ct = Fn6361(m, w, ah)
	a = m.M
	if cs <= ct {
		goto bn
	}
	r = cs
	s = w
	t = 527
	goto b
bk:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto ah
	}
	fF = m.G11
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_GivenExceptionMatches(m, cr, fG)
	a = m.M
	if fH != 0 {
		goto bo
	}
	dR = w
	dS = 527
	goto X
ah:
	a8 = Fn6217(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a8
	if a8 != 0 {
		ah = a8
		goto bm
	}
	r = 0
	s = w
	t = 527
	goto b
bo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
bn:
	cu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cu {
		goto ai
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cv
	if cv != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ai:
	cw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cw {
		goto aj
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cx
	if cx != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aj:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	if ct == ay {
		goto bp
	}
	cy = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[56])))
	a9 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[61])))
	fJ = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, fI, a9, fJ)
	a = m.M
	if ai == 0 {
		goto bq
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cz {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cz + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	T = ai
bs:
	f7 = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[54])))
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(f8)+76))
	if c1 == 0 {
		goto bt
	}
	f9 = m.T0[c1].(func(*base.Module, int32, int32, int32) int32)(m, c, c0, T)
	a = m.M
	c2 = f9
bu:
	c3 = 0
	if c3 <= c2 {
		goto bv
	}
	e = c3
	f = 528
	goto a
bp:
	bb = 531
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[62])))
	D = Fn6203(m, fO)
	a = m.M
	if D == 0 {
		e = ay
		f = bb
		goto a
	}
	fP = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[63])))
	fQ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(fQ)+72))
	if cD == 0 {
		goto bw
	}
	fR = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, D, cC)
	a = m.M
	p = fR
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	if p == 0 {
		L = ay
		N = D
		O = bb
		goto m
	}
	cE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cE {
		goto ak
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cF
	if cF != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[64])))
	R = Fn6204(m, fU, b+68, -2147483647)
	a = m.M
	if R != 0 {
		goto by
	}
	n = bc
	y = 0
	X = 532
	goto e
bq:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto al
	}
	fK = m.G11
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_GivenExceptionMatches(m, cA, fL)
	a = m.M
	if fM != 0 {
		goto bz
	}
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cB
	e = cB
	f = 528
	goto a
al:
	ba = Fn6217(m, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ba
	if ba != 0 {
		T = ba
		goto bs
	}
	e = 0
	f = 528
	goto a
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
bw:
	fS = m.Env.PyObject_GetAttr(m, D, cC)
	a = m.M
	p = fS
	goto bx
by:
	fV = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[54])))
	fW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if cH == 0 {
		goto bA
	}
	fX = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, c, cG)
	a = m.M
	K = fX
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	if K != 0 {
		goto bC
	}
	n = bc
	y = R
	X = 533
	goto e
bA:
	fY = m.Env.PyObject_GetAttr(m, c, cG)
	a = m.M
	K = fY
	goto bB
bC:
	fZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f0 = m.G43
	if fZ == f0 {
		goto bD
	}
	be = 0
	aj = p
	cM = -2147483645
	cN = b + 64 | 4
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	ak = Fn6204(m, aj, cN, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	Fn6185(m, be)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cO {
		goto am
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cP
	if cP != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
am:
	cQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cQ {
		goto an
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cR
	if cR != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
an:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cT {
		goto ao
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cU
	if cU != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ao:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bf
	if ak == bf {
		L = cS
		N = bf
		O = bb
		goto m
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cV {
		goto ap
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cW
	if cW != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ap:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f4
	f5 = m.G6
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	S = Fn6204(m, f6, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	cX = 534
	if S == aA {
		e = aA
		f = cX
		goto a
	}
	bg = 0
	Fn6248(m, S, bg, bg)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cY {
		goto aq
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cZ
	if cZ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	e = bg
	f = cX
	goto a
bD:
	az = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cI {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cI + 1
bF:
	cJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cJ {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cJ + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = az
	cK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cK {
		goto ar
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cL
	if cL != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ar:
	be = bd
	aj = az
	cM = 4
	cN = b + 64
	goto bE
bt:
	ga = m.Env.PyObject_SetAttr(m, c, c0, T)
	a = m.M
	c2 = ga
	goto bu
bv:
	c4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c4 {
		goto as
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c5
	if c5 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
as:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh
	bi = m.G31
	c6 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if c6 < 1073741824 {
		dB = bh
		bp = bi
		dC = c6
		goto af
	}
	V = bh
	an = bi
	goto x
bb:
	ge = m.Env.PyObject_SetAttr(m, c, c7, U)
	a = m.M
	c9 = ge
	goto bc
bd:
	da = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < da {
		goto at
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = db
	if db != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
at:
	gf = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[67])))
	gg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(gg)+72))
	if dd == 0 {
		goto bH
	}
	gh = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, c, dc)
	a = m.M
	k = gh
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	de = 522
	if k == 0 {
		e = aB
		f = de
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gj = m.G20
	if df == gj {
		goto bJ
	}
	gk = m.G21
	if df != gk {
		goto bK
	}
bJ:
	dg = *(*int32)(unsafe.Add(a, uint32(k)))
	if dg <= 1073741823 {
		goto bL
	}
	i = k
	aG = 0
	al = 0
B:
	q = 0
	x = aG
C:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if al != 0 {
		goto bM
	}
	gn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gp = m.G20
	dm = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if gn != gp {
		goto bN
	}
	if dm <= x {
		goto j
	}
	gq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(gq+x<<2)))
	dn = *(*int32)(unsafe.Add(a, uint32(bk)))
	if dn < 1073741824 {
		bm = bk
		dp = dn
		goto au
	}
	aH = bk
av:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aH
	l = aH
	aI = x + 1
bO:
	if q == 0 {
		goto D
	}
	du = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < du {
		goto D
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dv
	if dv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	dw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dw {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dw + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	am = m.Env.PyObject_VectorcallMethod(m, gv, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	dx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dx {
		goto aw
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dy
	if dy != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aw:
	if am != 0 {
		goto bQ
	}
	r = l
	s = i
	t = 523
	goto b
bH:
	gi = m.Env.PyObject_GetAttr(m, c, dc)
	a = m.M
	k = gi
	goto bI
ax:
	if 1073741823 < bj {
		i = aD
		aG = aE
		al = aF
		goto B
	}
	dl = bj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dl
	if dl != 0 {
		i = aD
		aG = aE
		al = aF
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	i = aD
	aG = aE
	al = aF
	goto B
bK:
	dj = 0
	aC = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if aC == dj {
		L = aB
		N = dj
		O = de
		goto m
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(gl)+112))
	if dk != 0 {
		goto bR
	}
	r = 0
	s = aC
	t = 522
	goto b
bL:
	dh = dg + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = dh
	di = 0
	bj = dh
	aD = k
	aE = di
	aF = di
	goto ax
bR:
	gm = *(*int32)(unsafe.Add(a, uint32(k)))
	bj = gm
	aD = aC
	aE = -1
	aF = dk
	goto ax
j:
	dr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dr {
		goto ay
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ds
	if ds != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ay:
	bo = m.G30
	dt = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741824 <= dt {
		V = q
		an = bo
		goto x
	}
	dB = q
	bp = bo
	dC = dt
	goto af
bM:
	bn = m.T0[al].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bn
	if bn != 0 {
		l = bn
		aI = x
		goto bO
	}
	dq = m.Env.PyErr_Occurred(m)
	a = m.M
	if dq == 0 {
		goto j
	}
	gr = m.G22
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = Fn6237(m, dq, gs)
	a = m.M
	if gt != 0 {
		goto bS
	}
	r = q
	s = i
	t = 522
	goto b
au:
	*(*int32)(unsafe.Add(a, uint32(bm))) = dp + 1
	aH = bm
	goto av
bN:
	if dm <= x {
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(i+16+x<<2)))
	do = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < do {
		aH = bl
		goto av
	}
	bm = bl
	dp = do
	goto au
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
bQ:
	dz = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dz {
		q = l
		x = aI
		goto C
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dA
	if dA != 0 {
		q = l
		x = aI
		goto C
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	q = l
	x = aI
	goto C
be:
	gz = m.G1
	gA = m.Env.Py_EnterRecursiveCall(m, gz+15237)
	a = m.M
	if gA != 0 {
		goto az
	}
	dM = m.T0[dL].(func(*base.Module, int32, int32, int32) int32)(m, d, dK, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dM != 0 {
		W = dM
		goto ad
	}
	gB = m.Env.PyErr_Occurred(m)
	a = m.M
	if gB != 0 {
		goto az
	}
	gC = m.G1
	gD = m.G12
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	m.Env.PyErr_SetString(m, gE, gC+46857)
	a = m.M
az:
	W = 0
	goto ad
bf:
	dP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dP {
		A = V
		B = an
		u = b
		goto f
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dQ
	if dQ != 0 {
		A = V
		B = an
		u = b
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	A = V
	B = an
	u = b
	goto f
aT:
	if z == 0 {
		goto E
	}
	en = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < en {
		goto E
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eo
	if eo != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ep
	if Y == ep {
		goto F
	}
	eq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eq {
		goto F
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = er
	if er != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
F:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = es
	if Z == es {
		goto G
	}
	et = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < et {
		goto G
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eu
	if eu != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
G:
	ev = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ax
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ew
	if aP == ew {
		goto H
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ex {
		goto H
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ey
	if ey != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
H:
	if g == 0 {
		goto I
	}
	ez = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ez {
		goto I
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eA
	if eA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	if h == 0 {
		goto J
	}
	eB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eB {
		goto J
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eC
	if eC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	eD = m.G5
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < eE {
		A = n
		B = eD
		u = b
		goto f
	}
	eF = m.G5
	*(*int32)(unsafe.Add(a, uint32(eF))) = eE + 1
	A = n
	B = eF
	u = b
	goto f
aQ:
	gI = m.G1
	gJ = m.Env.Py_EnterRecursiveCall(m, gI+15237)
	a = m.M
	if gJ != 0 {
		goto aA
	}
	d9 = m.T0[d8].(func(*base.Module, int32, int32, int32) int32)(m, d, aa, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if d9 != 0 {
		o = d9
		goto S
	}
	gK = m.Env.PyErr_Occurred(m)
	a = m.M
	if gK != 0 {
		goto aA
	}
	gL = m.G1
	gM = m.G12
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	m.Env.PyErr_SetString(m, gN, gL+46857)
	a = m.M
aA:
	o = 0
	goto S
aR:
	gS = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	bq = gS
	goto aS
}
func Fn8311(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, yz, b, jP, jQ, jR, yA, fW, yB, cj, jS, jT, yC, yD, yE, jU int32
	var fX, dR, yF, yG, fY, fZ, jV, jW, f0, f1, f2, jX, jY, dS, dT, jZ int32
	var yH, yI, c, dU, j0, j1, f3, j2, j3, j4, f4, ck, yJ, yK, yL, yM int32
	var j5, j6, j7, cl, bw, j8, j9, yN, f5, yO, cm, ka, kb, yP, yQ, yR int32
	var f6, f7, kc, kd, ke, kf, kg, kh, f8, ki, kj, kk, kl, yS, f9, yT int32
	var cn, km, kn, yU, yV, yW, ga, gb, ko, dV, yX, yY, bx, gc, kp, kq int32
	var gd, ge, gf, kr, ks, dW, aG, dX, yZ, y0, kt, ku, dY, gg, kv, kw int32
	var kx, co, ao, ky, y1, y2, kz, kA, gh, kB, y3, kC, dZ, kD, kE, cp int32
	var y4, y5, y6, y7, gi, kF, kG, y8, y9, za, gj, kH, cq, kI, cr, gk int32
	var kJ, K, gl, kK, kL, gm, zb, gn, gp, cs, kM, kN, kO, gq, zc, kP int32
	var kQ, zd, ze, zf, kR, zg, zh, d0, kS, kT, kU, kV, kW, kX, kY, kZ int32
	var Y, ct, k0, U, k1, k2, zi, zj, k3, d1, k4, zk, k5, zl, zm, zn int32
	var gr, d2, k6, k7, g, f, zo, zp, zq, zr, k8, k9, la, d3, o, lb int32
	var zs, lc, gs, ld, zt, zu, zv, cu, gt, le, lf, zw, lg, zx, zy, zz int32
	var zA, zB, lh, zC, li, zD, cv, lj, zE, lk, zF, aH, by, ll, lm, ln int32
	var lo, zG, gu, zH, cw, lp, lq, zI, zJ, zK, lr, gv, ls, zL, gw, zM int32
	var cx, lt, lu, zN, zO, zP, lv, gx, d4, zQ, lw, zR, lx, zS, zT, ly int32
	var gy, zU, zV, zW, zX, lz, gz, gA, ap, gB, lA, lB, lC, zY, zZ, lD int32
	var d5, lE, z0, lF, z1, z2, z3, lG, d6, lH, lI, lJ, lK, gC, lL, lM int32
	var lN, z4, z5, z6, z7, z8, z9, Aa, l, lO, lP, L, aI, Ab, gD, a4 int32
	var Ac, lQ, gE, lR, gF, lS, Ad, a5, E, N, lT, lU, Ae, gG, Af, cy int32
	var lV, lW, Ag, Ah, Ai, lX, gH, lY, d7, Aj, Ak, gI, gJ, lZ, l1, gK int32
	var gL, gM, l2, l3, d8, d9, Al, Am, n, ea, l4, l5, l6, gN, l7, l8 int32
	var l9, ma, An, Ao, mb, mc, gO, md, Ap, me, gP, mf, mg, cz, Aq, Ar int32
	var As, At, mh, mi, Au, Av, Aw, gQ, mj, gR, mk, ml, O, mm, mn, gS int32
	var Ax, gT, gU, mo, mp, mq, mr, ms, Ay, mt, mu, Az, AA, AB, mv, AC int32
	var AD, mw, mx, my, mz, mA, mB, mC, cA, mD, eb, mE, mF, ec, mG, mH int32
	var mI, mJ, mK, mL, mM, mN, mO, Z, ed, mP, mQ, aq, mR, ee, mS, mT int32
	var mU, ef, mV, mW, mX, eg, mY, mZ, m0, m1, m2, eh, cB, bz, m3, ei int32
	var m4, p, m5, AE, gV, AF, cC, m6, m7, AG, AH, AI, m8, gW, a6, AJ int32
	var m9, AK, na, AL, AM, q, nb, nc, AN, AO, AP, AQ, nd, AR, ne, gX int32
	var nf, gY, gZ, ng, nh, g0, ni, AS, cD, nj, g1, g2, nk, AT, nl, g3 int32
	var bA, AU, AV, AW, ej, g4, nm, g5, nn, AX, no, g6, np, AY, nq, cE int32
	var g7, AZ, ek, nr, ns, nt, bB, el, A0, A1, em, nu, nv, nw, nx, ny int32
	var nz, en, nA, a7, A2, g8, a8, A3, nB, g9, nC, ha, nD, A4, nE, nF int32
	var nG, A5, hb, A6, cF, nH, nI, A7, A8, A9, nJ, ar, Ba, Bb, eo, hc int32
	var nK, nL, nM, nN, cG, nO, nP, nQ, Bc, ep, nR, nS, eq, nT, nU, bC int32
	var B, nV, Bd, Be, nW, nX, hd, nY, Bf, nZ, er, n0, n1, cH, Bg, Bh int32
	var Bi, Bj, he, n2, n3, Bk, Bl, Bm, es, n4, cI, n5, cJ, cK, n6, P int32
	var n7, n8, hf, Bn, hg, bD, cL, n9, oa, ob, Bo, oc, od, Bp, Bq, Br int32
	var Bs, Bt, oe, of, og, oh, oi, oj, ok, ol, om, as, at, cM, on, oo int32
	var op, oq, or, os, Bu, ot, Bv, ou, Bw, Bx, a9, et, ov, By, hh, Bz int32
	var cN, ow, ox, BA, BB, BC, oy, hi, ba, BD, oz, BE, oA, BF, BG, aa int32
	var oB, oC, oD, BH, BI, bE, cO, oE, oF, hj, hk, oG, oH, aJ, bb, eu int32
	var ev, BJ, BK, bF, oI, oJ, oK, oL, ew, BL, oM, oN, oO, oP, cP, BM int32
	var BN, BO, ex, oQ, oR, oS, ey, oT, oU, oV, ez, oW, oX, oY, eA, oZ int32
	var o0, o1, o2, o3, o4, o5, bG, V, au, Q, W, eB, o6, o7, o8, eC int32
	var o9, pa, pb, pc, eD, pd, pe, pf, eE, pg, ph, aK, hl, pi, bH, pj int32
	var bI, pk, av, r, pl, BP, hm, BQ, cQ, pm, pn, BR, BS, BT, po, aw int32
	var BU, pp, BV, pq, BW, BX, s, pr, ps, BY, BZ, B0, B1, pt, B2, pu int32
	var hn, pv, ho, hp, pw, px, hq, py, B3, cR, pz, hr, hs, pA, B4, pB int32
	var ht, bJ, B5, B6, B7, eF, hu, pC, hv, pD, B8, pE, hw, pF, B9, pG int32
	var cS, hx, Ca, eG, pH, pI, pJ, Cb, Cc, eH, pK, pL, pM, pN, pO, pP int32
	var bK, eI, Cd, hy, Ce, cT, pQ, pR, Cf, Cg, Ch, pS, ax, Ci, pT, Cj int32
	var pU, Ck, Cl, ab, hz, pV, pW, Cm, bc, pX, Cn, Co, hA, aL, pY, pZ int32
	var p0, Cp, Cq, p1, Cr, Cs, Ct, Cu, Cv, Cw, eJ, hB, p2, p3, p4, p5 int32
	var cU, bL, p6, p7, bM, p8, p9, qa, qb, qc, qd, hC, hD, qe, qf, hE int32
	var hF, ac, ad, ae, qg, eK, Cx, eL, eM, qh, qi, qj, qk, ql, qm, qn int32
	var bN, bO, bP, bQ, bR, qo, eN, qp, qq, qr, qs, qt, qu, qv, qw, qx int32
	var cV, cW, d, e, Cy, Cz, qy, eO, qz, CA, qA, CB, CC, CD, hG, eP int32
	var qB, qC, CE, CF, CG, qD, CH, qE, qF, qG, eQ, t, qH, qI, CI, qJ int32
	var CJ, CK, CL, CM, cX, hH, qK, qL, CN, qM, CO, CP, CQ, CR, CS, qN int32
	var CT, qO, CU, cY, qP, CV, qQ, cZ, qR, qS, CW, qT, CX, qU, CY, CZ int32
	var hI, bd, qV, qW, C0, hJ, C1, c0, qX, qY, C2, C3, C4, qZ, hK, be int32
	var C5, q0, C6, q1, C7, C8, af, q2, q3, C9, Da, hL, bS, q4, q5, hM int32
	var hN, q6, q7, bf, eR, eS, Db, Dc, Dd, De, eT, q8, q9, ra, rb, rc int32
	var rd, bT, ag, Df, Dg, re, eU, rf, Dh, rg, Di, Dj, Dk, hO, eV, rh int32
	var ri, rj, rk, hP, rl, rm, rn, Dl, ro, rp, rq, Dm, hQ, Dn, c1, rr int32
	var rs, Do, Dp, Dq, rt, hR, bg, Dr, ru, Ds, rv, Dt, Du, rw, rx, Dv int32
	var Dw, Dx, Dy, ry, hS, rz, rA, rB, rC, Dz, DA, c2, rD, eW, rE, DB int32
	var rF, DC, DD, DE, rG, eX, rH, rI, hT, rJ, rK, hU, rL, rM, rN, DF int32
	var DG, DH, DI, DJ, DK, DL, u, rO, rP, bh, DM, hV, bi, DN, rQ, hW int32
	var rR, hX, rS, DO, eY, eZ, e0, rT, rU, DP, hY, DQ, c3, rV, rW, DR int32
	var DS, DT, hZ, aM, DU, DV, e1, e2, rX, rY, rZ, r0, c4, bU, r1, r2 int32
	var DW, r3, r4, e3, r5, r6, ay, r7, DX, DY, r8, r9, e4, sa, DZ, sb int32
	var h0, sc, sd, c5, D0, D1, D2, D3, h1, se, sf, D4, D5, D6, c6, sg int32
	var h2, sh, c7, h3, si, sj, h4, sk, sl, h5, sm, D7, h6, az, D8, sn int32
	var so, h7, sp, sq, D9, sr, ss, Ea, Eb, Ec, Ed, Ee, Ef, h8, st, su int32
	var sv, sw, sx, sy, sz, sA, c8, c9, sB, sC, Eg, sD, sE, ah, Eh, C int32
	var Ei, Ej, Ek, El, Em, En, Eo, da, h9, sF, db, sG, sH, ia, Ep, Eq int32
	var dc, Er, sI, Es, sJ, Et, Eu, bj, ib, sK, sL, sM, Ev, Ew, sN, sO int32
	var e5, Ex, ic, bk, dd, Ey, aN, Ez, EA, id, bV, sP, sQ, ie, ig, sR int32
	var sS, e6, bl, e7, EB, v, EC, e8, sT, sU, sV, sW, ED, EE, sX, sY int32
	var e9, sZ, EF, s0, ih, s1, s2, de, EG, EH, EI, EJ, ii, s3, s4, EK int32
	var EL, EM, df, s5, ij, s6, dg, s7, R, s8, s9, ik, EN, il, aO, ta int32
	var tb, tc, td, te, EO, tf, tg, EP, EQ, ER, th, ES, ET, ti, tj, tk int32
	var tl, tm, tn, to, tp, dh, di, tq, tr, EU, ts, tt, fa, EV, EW, EX int32
	var fb, dj, dk, dl, EY, aP, fc, tu, bW, tv, bX, tw, dm, fd, EZ, E0 int32
	var aQ, tx, E1, ty, E2, tz, E3, E4, bm, tA, tB, tC, E5, tD, tE, fe int32
	var E6, im, bY, E7, aR, E8, E9, dn, do, tF, tG, in, io, tH, tI, bn int32
	var ff, dp, fg, w, tJ, tK, fh, tL, Fa, Fb, tM, tN, ip, tO, Fc, tP int32
	var iq, tQ, tR, dq, Fd, Fe, Ff, Fg, ir, tS, tT, Fh, Fi, Fj, fi, tU int32
	var is, tV, it, tW, tX, S, tY, tZ, iu, Fk, iv, bo, t0, t1, t2, t3 int32
	var iw, Fl, Fm, Fn, t4, t5, bZ, t6, t7, ix, t8, t9, ua, Fo, ub, Fp int32
	var uc, Fq, Fr, bp, fj, ud, Fs, Ft, aS, Fu, ue, Fv, uf, Fw, Fx, ai int32
	var ug, uh, Fy, Fz, fk, iy, ui, uj, uk, ul, dr, iz, um, un, FA, FB int32
	var b0, uo, up, fl, FC, uq, ur, us, ut, bq, FD, FE, FF, FG, FH, FI int32
	var FJ, FK, FL, uu, uv, FM, FN, FO, fm, uw, b1, iA, iB, fn, iC, iD int32
	var iE, fo, FP, FQ, FR, ds, iF, ux, b2, uy, b3, uz, dt, fp, iG, uA int32
	var FS, FT, aT, FU, uB, FV, uC, FW, FX, b4, uD, uE, FY, uF, uG, du int32
	var iH, FZ, aU, F0, uH, F1, uI, F2, F3, X, uJ, uK, F4, fq, uL, iI int32
	var F5, F6, aV, uM, uN, F7, F8, uO, F9, Ga, Gb, Gc, Gd, Ge, iJ, iK int32
	var uP, uQ, uR, uS, dv, uT, iL, uU, dw, uV, uW, uX, uY, uZ, u0, u1 int32
	var u2, u3, u4, u5, u6, u7, b5, b6, b7, b8, Gf, Gg, Gh, u8, u9, va int32
	var vb, vc, vd, ve, vf, vg, Gi, Gj, Gk, vh, vi, Gl, iM, Gm, Gn, D int32
	var aW, iN, Go, Gp, Gq, Gr, Gs, vj, vk, vl, fr, x, vm, Gt, vn, vo int32
	var Gu, Gv, Gw, dx, iO, vp, vq, Gx, vr, Gy, Gz, GA, GB, GC, vs, GD int32
	var vt, GE, dy, vu, vv, GF, vw, GG, b9, fs, vx, vy, vz, vA, vB, vC int32
	var GH, GI, GJ, GK, GL, iP, GM, GN, iQ, vD, vE, vF, GO, vG, GP, vH int32
	var GQ, GR, iR, dz, ft, GS, GT, aX, GU, vI, GV, vJ, GW, GX, iS, vK int32
	var vL, vM, iT, GY, GZ, ca, iU, vN, vO, iV, iW, iX, vP, vQ, fu, dA int32
	var fv, G2, G3, G4, cb, iY, vR, vS, fw, G6, G7, iZ, vT, vU, vV, vW int32
	var F, G8, G9, cc, i0, i1, Ha, Hb, vX, vY, vZ, v0, Hc, Hd, i2, v1 int32
	var v2, He, Hf, Hg, Hh, v3, v4, v5, dB, v6, i3, Hi, Hj, cd, v7, Hk int32
	var v8, i4, v9, wa, wb, wc, i5, Hl, Hm, dC, aA, Hn, Ho, i6, i7, wd int32
	var we, i8, i9, ja, wf, wg, fx, fy, Hp, Hq, y, Hr, fz, jb, wh, wi int32
	var wj, wk, Hs, Ht, wl, wm, jc, wn, Hu, wo, jd, wp, wq, dD, Hv, Hw int32
	var Hx, Hy, je, wr, ws, Hz, HA, HB, jf, wt, jg, wu, wv, T, ww, wx int32
	var jh, HC, ji, jj, wy, wz, wA, wB, jk, HD, wC, wD, HE, HF, HG, wE int32
	var HH, HI, wF, wG, wH, wI, wJ, wK, wL, dE, jl, wM, wN, wO, wP, wQ int32
	var wR, HJ, ce, jm, fA, wS, wT, HK, jn, br, bs, aB, aC, wU, wV, wW int32
	var wX, bt, bu, dF, dG, dH, wY, wZ, w0, w1, w2, w3, w4, w5, w6, w7 int32
	var jo, w8, fB, z, w9, HL, xa, xb, HM, HN, HO, dI, jp, xc, xd, HP int32
	var xe, HQ, HR, HS, HT, HU, xf, HV, xg, HW, dJ, xh, xi, HX, xj, HY int32
	var cf, fC, xk, xl, jq, HZ, H0, jr, js, jt, H1, H2, cg, ju, xm, xn int32
	var xo, H3, xp, xq, jv, xr, xs, xt, H4, H5, H6, H7, H8, H9, Ia, jw int32
	var xu, xv, aY, fD, xw, xx, Ib, fE, xy, jx, fF, Ic, xz, Id, xA, Ie int32
	var If, aj, jy, fG, fH, fI, jz, xB, xC, Ig, ch, xD, Ih, Ii, xE, xF int32
	var xG, Ij, fJ, jA, xH, Ik, Il, xI, Im, In, Io, Ip, Iq, Ir, fK, fL int32
	var xJ, xK, xL, xM, xN, ci, xO, xP, Is, It, xQ, xR, jB, xS, xT, jC int32
	var xU, xV, jD, xW, jE, jF, xX, xY, G, H, I, J, xZ, x0, h, i int32
	var j, k, x1, jG, jH, jI, jJ, jK, jL, fM, jM, aD, aE, aF, jN, aZ int32
	var a0, ak, a1, bv, al, am, an, fN, x2, x3, fO, x4, x5, fP, x6, x7 int32
	var fQ, x8, x9, fR, ya, yb, yc, yd, fS, ye, yf, fT, yg, yh, yi, yj int32
	var fU, yk, yl, fV, ym, yn, yo, yp, yq, yr, ys, jO, dK, dL, dM, dN int32
	var dO, yt, yu, dP, dQ, a2, a3, yv, yw, yx, yy int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = y7, za, zf, z8, At, Aw, AB, A1, Bj, Bm, Br, Cc, Cu, DJ, D3, D6
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = Ec, EJ, EM, ER, Fg, Fj, FO, Gc, GL, Hy, HB, HG, H8, Ip
	A = 0
	yz = m.G0
	b = yz - 512
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = A
	jP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jP {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jP + 1
ed:
	jQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = jQ
	jR = m.G1
	yA = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[69])))
	fW = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[70])))
	yB = *(*int32)(unsafe.Add(a, uint32(fW)+12))
	cj = m.Env.X_PyDict_GetItem_KnownHash(m, yA, fW, yB)
	a = m.M
	if cj == jQ {
		goto ee
	}
	jS = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < jS {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = jS + 1
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = cj
	dR = cj
eg:
	yF = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	yG = m.G43
	if yF == yG {
		goto eh
	}
	dS = b + 508
	dT = -2147483648
U:
	jZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = jZ
	yH = *(*int32)(unsafe.Add(a, uint32(b)+496))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = yH
	yI = *(*int32)(unsafe.Add(a, uint32(b)+492))
	c = Fn7958(m, yI, dS, dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = c
	dU = *(*int32)(unsafe.Add(a, uint32(b)+496))
	if dU == jZ {
		goto V
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < j0 {
		goto V
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = j1
	if j1 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	j2 = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < j2 {
		goto bp
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = j3
	if j3 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
bp:
	j4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = j4
	if c != 0 {
		goto ei
	}
	f4 = j4
bq:
	ck = 0
	aZ = l0
	a0 = ck
	ak = f4
	a1 = ck
	bv = 2115
	al = ck
	am = ck
	an = ck
j:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+500))
	if fN == 0 {
		goto W
	}
	x2 = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < x2 {
		goto W
	}
	x3 = x2 + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = x3
	if x3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
W:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+496))
	if fO == 0 {
		goto X
	}
	x4 = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < x4 {
		goto X
	}
	x5 = x4 + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = x5
	if x5 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
X:
	fP = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if fP == 0 {
		goto Y
	}
	x6 = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < x6 {
		goto Y
	}
	x7 = x6 + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = x7
	if x7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
Y:
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if fQ == 0 {
		goto Z
	}
	x8 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < x8 {
		goto Z
	}
	x9 = x8 + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = x9
	if x9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
Z:
	fR = *(*int32)(unsafe.Add(a, uint32(b)+484))
	if fR == 0 {
		goto aa
	}
	ya = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < ya {
		goto aa
	}
	yb = ya + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = yb
	if yb != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
aa:
	if an == 0 {
		goto ab
	}
	yc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < yc {
		goto ab
	}
	yd = yc + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = yd
	if yd != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ab:
	fS = *(*int32)(unsafe.Add(a, uint32(b)+468))
	if fS == 0 {
		goto ac
	}
	ye = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < ye {
		goto ac
	}
	yf = ye + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = yf
	if yf != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
ac:
	fT = *(*int32)(unsafe.Add(a, uint32(b)+464))
	if fT == 0 {
		goto ad
	}
	yg = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < yg {
		goto ad
	}
	yh = yg + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = yh
	if yh != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
ad:
	if am == 0 {
		goto ae
	}
	yi = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < yi {
		goto ae
	}
	yj = yi + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = yj
	if yj != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ae:
	fU = *(*int32)(unsafe.Add(a, uint32(b)+460))
	if fU == 0 {
		goto af
	}
	yk = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < yk {
		goto af
	}
	yl = yk + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = yl
	if yl != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
af:
	fV = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if fV == 0 {
		goto ag
	}
	ym = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < ym {
		goto ag
	}
	yn = ym + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = yn
	if yn != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
ag:
	if al == 0 {
		goto ah
	}
	yo = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < yo {
		goto ah
	}
	yp = yo + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = yp
	if yp != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ah:
	if ak == 0 {
		goto ai
	}
	yq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < yq {
		goto ai
	}
	yr = yq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = yr
	if yr != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ai:
	ys = m.G1
	Fn7966(m, ys+71162, bv, ys+1698)
	a = m.M
	jO = 0
	if a0 == jO {
		dP = jO
		dQ = b
		a2 = aZ
		a3 = a1
		goto y
	}
	dK = jO
	dL = b
	dM = aZ
	dN = a0
	dO = a1
br:
	yt = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < yt {
		dP = dK
		dQ = dL
		a2 = dM
		a3 = dO
		goto y
	}
	yu = yt + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = yu
	if yu != 0 {
		dP = dK
		dQ = dL
		a2 = dM
		a3 = dO
		goto y
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
	dP = dK
	dQ = dL
	a2 = dM
	a3 = dO
y:
	if a3 == 0 {
		goto aj
	}
	yv = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < yv {
		goto aj
	}
	yw = yv + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = yw
	if yw != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aj:
	if a2 == 0 {
		goto ak
	}
	yx = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < yx {
		goto ak
	}
	yy = yx + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = yy
	if yy != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ak:
	m.G0 = dQ + 512
	return dP
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = 0
	yJ = m.G31
	if l0 == yJ {
		goto bs
	}
	yK = m.G30
	if l0 == yK {
		goto bs
	}
	yL = m.G5
	if l0 != yL {
		goto ej
	}
bs:
	yM = m.G31
	j7 = base.B2i32(l0 == yM)
ek:
	if j7 != 0 {
		goto el
	}
	g = l0
	f = 0
k:
	zo = m.G31
	if g == zo {
		goto bt
	}
	zp = m.G30
	if g == zp {
		goto bt
	}
	zq = m.G5
	if g != zq {
		goto em
	}
bt:
	zr = m.G31
	la = base.B2i32(g == zr)
en:
	if la == 0 {
		goto eo
	}
	d3 = 0
	o = Fn8133(m, g, d3, d3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = o
	lb = 2119
	if o == d3 {
		G = g
		H = f
		I = lb
		J = d3
		goto b
	}
	zs = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[71])))
	if o != lc {
		goto ep
	}
	aH = o
	by = 1
o:
	ll = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ll {
		goto bu
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = lm
	if lm != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	if by != 0 {
		goto eq
	}
eo:
	ln = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = ln
	lo = m.G1
	zG = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[69])))
	gu = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[72])))
	zH = *(*int32)(unsafe.Add(a, uint32(gu)+12))
	cw = m.Env.X_PyDict_GetItem_KnownHash(m, zG, gu, zH)
	a = m.M
	if cw == ln {
		goto er
	}
	lp = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < lp {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = lp + 1
es:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = cw
	fF = cw
et:
	Ic = m.G1
	xz = *(*int32)(unsafe.Add(a, uint32(Ic)+uint32(_consts[73])))
	Id = *(*int32)(unsafe.Add(a, uint32(fF)+4))
	xA = *(*int32)(unsafe.Add(a, uint32(Id)+72))
	if xA == 0 {
		goto eu
	}
	Ie = m.T0[xA].(func(*base.Module, int32, int32) int32)(m, fF, xz)
	a = m.M
	aj = Ie
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = aj
	jy = 2120
	if aj != 0 {
		goto ew
	}
	fG = g
	fH = f
	fI = jy
al:
	h = fG
	i = 0
	j = fH
	k = fI
a:
	x1 = 0
	jG = h
	jH = i
	jI = j
	jJ = k
	jK = x1
	jL = x1
bv:
	aZ = jG
	a0 = c
	ak = jH
	a1 = jI
	bv = jJ
	al = jK
	am = jL
	an = 0
	goto j
ee:
	jT = m.Env.PyErr_Occurred(m)
	a = m.M
	if jT == 0 {
		goto bw
	}
	yC = m.G11
	yD = *(*int32)(unsafe.Add(a, uint32(yC)))
	yE = m.Env.PyErr_GivenExceptionMatches(m, jT, yD)
	a = m.M
	if yE != 0 {
		goto ex
	}
	jU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = jU
	f4 = jU
	goto bq
bw:
	fX = Fn7969(m, fW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = fX
	if fX != 0 {
		dR = fX
		goto eg
	}
	f4 = 0
	goto bq
ex:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bw
eh:
	fY = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(dR)+8))
	jV = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < jV {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(fY))) = jV + 1
ey:
	jW = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < jW {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = jW + 1
ez:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = fZ
	f1 = 1
	f2 = b + 504
	jX = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < jX {
		dS = f2
		dT = f1
		goto U
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = jY
	if jY != 0 {
		dS = f2
		dT = f1
		goto U
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
	dS = f2
	dT = f1
	goto U
d:
	jN = 0
	aZ = l0
	a0 = c
	ak = aD
	a1 = jN
	bv = aE
	al = aF
	am = jN
	an = jN
	goto j
ej:
	j5 = 0
	j6 = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	if j5 <= j6 {
		j7 = j6
		goto ek
	}
	aD = j5
	aE = 2116
	aF = 0
	goto d
am:
	aD = 0
	aE = j8
	aF = jM
	goto d
z:
	aD = fM
	aE = co
	aF = 0
	goto d
bx:
	h = Y
	i = x0
	j = U
	k = 2118
	goto a
el:
	cl = 0
	bw = Fn8133(m, l0, cl, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = bw
	j8 = 2116
	if bw == cl {
		jM = cl
		goto am
	}
	j9 = m.G1
	yN = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[69])))
	f5 = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[74])))
	yO = *(*int32)(unsafe.Add(a, uint32(f5)+12))
	cm = m.Env.X_PyDict_GetItem_KnownHash(m, yN, f5, yO)
	a = m.M
	if cm == 0 {
		goto eA
	}
	ka = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ka {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = ka + 1
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = cm
	kc = cm
eC:
	kd = 0
	ke = m.Env.PySequence_Contains(m, kc, bw)
	a = m.M
	if ke < kd {
		jM = kd
		goto am
	}
	kf = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < kf {
		goto by
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = kg
	if kg != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
by:
	kh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = kh
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	ki = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < ki {
		goto bz
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = kj
	if kj != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	if ke == 1 {
		goto eD
	}
	g = l0
	f = kh
	goto k
eA:
	kb = m.Env.PyErr_Occurred(m)
	a = m.M
	if kb == 0 {
		goto bA
	}
	yP = m.G11
	yQ = *(*int32)(unsafe.Add(a, uint32(yP)))
	yR = m.Env.PyErr_GivenExceptionMatches(m, kb, yQ)
	a = m.M
	if yR != 0 {
		goto eE
	}
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = f6
	aD = f6
	aE = j8
	aF = f6
	goto d
bA:
	f7 = Fn7969(m, f5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = f7
	if f7 == 0 {
		jM = cl
		goto am
	}
	kc = f7
	goto eC
eE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bA
eD:
	kk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = kk
	kl = m.G1
	yS = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[69])))
	f9 = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[75])))
	yT = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	cn = m.Env.X_PyDict_GetItem_KnownHash(m, yS, f9, yT)
	a = m.M
	if cn == kk {
		goto eF
	}
	km = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < km {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = km + 1
eG:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = cn
	dV = cn
eH:
	yX = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	yY = m.G43
	if yX == yY {
		goto eI
	}
	dW = b + 508
	aG = 0
	dX = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = aG
	yZ = *(*int32)(unsafe.Add(a, uint32(b)+496))
	y0 = Fn7958(m, yZ, dW, dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = y0
	if aG == 0 {
		goto ao
	}
	kt = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < kt {
		goto ao
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ku
	if ku != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ao:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = dY
	gg = *(*int32)(unsafe.Add(a, uint32(b)+496))
	kv = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < kv {
		goto bB
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = kw
	if kw != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
bB:
	kx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = kx
	co = 2117
	ao = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if ao == kx {
		fM = dY
		goto z
	}
	ky = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	y1 = m.G21
	if ky == y1 {
		goto eJ
	}
	y2 = m.G20
	if ky != y2 {
		goto eK
	}
	kz = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if kz != 2 {
		cp = kz
		goto bC
	}
	kA = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	gh = *(*int32)(unsafe.Add(a, uint32(kA)))
	kB = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < kB {
		kC = kA
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(gh))) = kB + 1
	y3 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	kC = y3
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gh
	dZ = *(*int32)(unsafe.Add(a, uint32(kC)+4))
	kD = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < kD {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = kD + 1
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = dZ
	cr = dZ
bD:
	gk = *(*int32)(unsafe.Add(a, uint32(b)+492))
	kJ = *(*int32)(unsafe.Add(a, uint32(gk)))
	if kJ <= 1073741823 {
		goto eN
	}
	Y = cr
	ct = b + 492
A:
	k0 = 0
	*(*int32)(unsafe.Add(a, uint32(ct))) = k0
	U = *(*int32)(unsafe.Add(a, uint32(b)+496))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = k0
	k1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < k1 {
		goto bE
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = k2
	if k2 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = 0
	zi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zj = m.G20
	if zi != zj {
		goto eO
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k3 <= d1 {
		goto bF
	}
	if d1 <= k3>>1 {
		goto bF
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < k4 {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = k4 + 1
eP:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d1 + 1
	zk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(zk+d1<<2))) = U
	g = Y
	f = U
	goto k
eF:
	kn = m.Env.PyErr_Occurred(m)
	a = m.M
	if kn == 0 {
		goto bG
	}
	yU = m.G11
	yV = *(*int32)(unsafe.Add(a, uint32(yU)))
	yW = m.Env.PyErr_GivenExceptionMatches(m, kn, yV)
	a = m.M
	if yW != 0 {
		goto eQ
	}
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ga
	aD = ga
	aE = 2117
	aF = ga
	goto d
bG:
	gb = Fn7969(m, f9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gb
	if gb != 0 {
		dV = gb
		goto eH
	}
	ko = 0
	aD = ko
	aE = 2117
	aF = ko
	goto d
eQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bG
eI:
	bx = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = bx
	gc = *(*int32)(unsafe.Add(a, uint32(dV)+8))
	kp = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < kp {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = kp + 1
eR:
	kq = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < kq {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(gc))) = kq + 1
eS:
	gd = *(*int32)(unsafe.Add(a, uint32(b)+496))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gc
	ge = 2
	gf = b + 504
	kr = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < kr {
		dW = gf
		aG = bx
		dX = ge
		goto an
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = ks
	if ks != 0 {
		dW = gf
		aG = bx
		dX = ge
		goto an
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
	dW = gf
	aG = bx
	dX = ge
	goto an
bH:
	m.Env.X_Py_Dealloc(m, kZ)
	a = m.M
	Y = kX
	ct = kY
	goto A
eN:
	kV = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = kV
	kW = b + 492
	if kV != 0 {
		Y = cr
		ct = kW
		goto A
	}
	kX = cr
	kY = kW
	kZ = gk
	goto bH
eK:
	K = m.Env.PyObject_GetIter(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = K
	if K == 0 {
		fM = dY
		goto z
	}
	gl = *(*int32)(unsafe.Add(a, uint32(b)+492))
	kK = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < kK {
		goto bI
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = kL
	if kL != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
bI:
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = gm
	zb = *(*int32)(unsafe.Add(a, uint32(K)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(zb)+112))
	gp = m.T0[gn].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gp
	if gp == gm {
		kM = gm
		goto eT
	}
	cs = m.T0[gn].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = cs
	if cs != 0 {
		goto eU
	}
	kM = 1
eT:
	kN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kN {
		goto bJ
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kO
	if kO != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bJ:
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = gq
	zc = Fn8220(m)
	a = m.M
	if zc != 0 {
		fM = gq
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = kM
	kP = m.G1
	if gp != 0 {
		goto eV
	}
	kQ = 24710
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = kP + kQ
	zd = m.G25
	ze = *(*int32)(unsafe.Add(a, uint32(zd)))
	zf = m.Env.PyErr_Format(m, ze, kP+49421, b+432)
	a = m.M
	aD = gq
	aE = co
	aF = 0
	goto d
eX:
	gj = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gj
	kH = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < kH {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(gj))) = kH + 1
eY:
	cq = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = cq
	kI = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < kI {
		cr = cq
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = kI + 1
	cr = cq
	goto bD
bC:
	if cp < 3 {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = 2
	y4 = m.G1
	y5 = m.G25
	y6 = *(*int32)(unsafe.Add(a, uint32(y5)))
	y7 = m.Env.PyErr_Format(m, y6, y4+98363, b+400)
	a = m.M
	aD = dY
	aE = co
	aF = 0
	goto d
eJ:
	kE = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if kE == 2 {
		goto eX
	}
	cp = kE
	goto bC
eZ:
	gi = 0
	if cp < gi {
		fM = gi
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cp
	kF = m.G1
	if cp == 1 {
		goto e0
	}
	kG = 24710
e1:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = kF + kG
	y8 = m.G25
	y9 = *(*int32)(unsafe.Add(a, uint32(y8)))
	za = m.Env.PyErr_Format(m, y9, kF+49421, b+416)
	a = m.M
	aD = gi
	aE = co
	aF = 0
	goto d
e0:
	kG = 98896
	goto e1
eU:
	kR = 0
	zg = m.T0[gn].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	zh = Fn8223(m, zg, 2)
	a = m.M
	if kR <= zh {
		goto e2
	}
	d0 = 0
	aZ = l0
	a0 = c
	ak = d0
	a1 = kR
	bv = co
	al = d0
	am = d0
	an = d0
	goto j
eV:
	kQ = 98896
	goto eW
e2:
	kS = *(*int32)(unsafe.Add(a, uint32(K)))
	if !(kS <= 1073741823) {
		Y = cs
		ct = b + 488
		goto A
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kT
	kU = b + 488
	if kT == 0 {
		kX = cs
		kY = kU
		kZ = K
		goto bH
	}
	Y = cs
	ct = kU
	goto A
eO:
	zm = m.G1
	zn = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = c
	gr = 0
	d2 = m.Env.PyObject_VectorcallMethod(m, zn, b+504, int32(-2147483646), gr)
	a = m.M
	if d2 == gr {
		x0 = gr
		goto bx
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < k6 {
		g = Y
		f = U
		goto k
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = k7
	if k7 != 0 {
		g = Y
		f = U
		goto k
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
	g = Y
	f = U
	goto k
bF:
	k5 = 0
	zl = m.Env.PyList_Append(m, c, U)
	a = m.M
	if k5 <= zl {
		g = Y
		f = U
		goto k
	}
	x0 = k5
	goto bx
em:
	k8 = 0
	k9 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if k8 <= k9 {
		la = k9
		goto en
	}
	h = g
	i = k8
	j = f
	k = 2119
	goto a
b:
	xZ = 0
	jG = G
	jH = xZ
	jI = H
	jJ = I
	jK = J
	jL = xZ
	goto bv
ew:
	jz = *(*int32)(unsafe.Add(a, uint32(b)+496))
	xB = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < xB {
		goto bK
	}
	xC = xB + -1
	*(*int32)(unsafe.Add(a, uint32(jz))) = xC
	if xC != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, jz)
	a = m.M
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = 0
	Ig = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(Ig)+uint32(_consts[77])))
	xD = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < xD {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = xD + 1
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = g
	Ih = m.G1
	Ii = *(*int32)(unsafe.Add(a, uint32(Ih)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ch
	xE = m.Env.PyObject_VectorcallMethod(m, Ii, b+504, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = xE
	xF = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < xF {
		fJ = xE
		goto e4
	}
	xG = xF + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = xG
	if xG != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
e5:
	Ij = *(*int32)(unsafe.Add(a, uint32(b)+496))
	fJ = Ij
e4:
	jA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = jA
	if fJ != 0 {
		goto e6
	}
	h = g
	i = jA
	j = f
	k = 2121
	goto a
eq:
	ls = m.G1
	zL = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[69])))
	gw = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[79])))
	zM = *(*int32)(unsafe.Add(a, uint32(gw)+12))
	cx = m.Env.X_PyDict_GetItem_KnownHash(m, zL, gw, zM)
	a = m.M
	if cx == 0 {
		goto e7
	}
	lt = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < lt {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = lt + 1
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = cx
	d4 = cx
e9:
	zQ = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[80])))
	zR = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	lx = *(*int32)(unsafe.Add(a, uint32(zR)+64))
	if lx == 0 {
		goto fa
	}
	zS = m.G1
	zT = m.Env.Py_EnterRecursiveCall(m, zS+15237)
	a = m.M
	if zT != 0 {
		goto ap
	}
	ly = 0
	gy = m.T0[lx].(func(*base.Module, int32, int32, int32) int32)(m, d4, lw, ly)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gy == ly {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = gy
	ap = gy
fc:
	gB = *(*int32)(unsafe.Add(a, uint32(b)+492))
	lA = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < lA {
		goto bL
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = lB
	if lB != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
bL:
	lC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = lC
	zY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zZ = m.G20
	if zY != zZ {
		goto fd
	}
	lD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if lD <= d5 {
		goto bM
	}
	if d5 <= lD>>1 {
		goto bM
	}
	lE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < lE {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = lE + 1
fe:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d5 + 1
	z0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(z0+d5<<2))) = ap
B:
	lJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < lJ {
		goto bN
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = lK
	if lK != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bN:
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = gC
	lL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+56))
	if lM == gC {
		goto ff
	}
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+4))
	if lN != 0 {
		goto fg
	}
ff:
	z4 = *(*int32)(unsafe.Add(a, uint32(lL)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z4
	z5 = m.G1
	z6 = m.G10
	z7 = *(*int32)(unsafe.Add(a, uint32(z6)))
	z8 = m.Env.PyErr_Format(m, z7, z5+67404, b+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	h = g
	i = gC
	j = f
	k = 2123
	goto a
ep:
	gs = 0
	ld = m.G5
	if o == ld {
		aH = ld
		by = gs
		goto o
	}
	zt = *(*int32)(unsafe.Add(a, uint32(o)+4))
	zu = m.G17
	if zt != zu {
		goto fh
	}
	zv = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if zv != 1 {
		aH = o
		by = gs
		goto o
	}
	cu = *(*int32)(unsafe.Add(a, uint32(o)+16))
	gt = cu & 32
	le = int32(uint32(cu)>>2) & 7
	if le == 1 {
		goto fi
	}
	if le != 2 {
		goto fj
	}
	if gt == 0 {
		goto fk
	}
	if cu&64 != 0 {
		goto fl
	}
	lf = 28
fm:
	zw = int32(*(*uint16)(unsafe.Add(a, uint32(o+lf))))
	cv = zw
C:
	if cv != 60 {
		aH = o
		by = gs
		goto o
	}
	aH = o
	by = 1
	goto o
fh:
	lj = 0
	zE = m.Env.PyObject_RichCompare(m, o, lc, int32(3))
	a = m.M
	lk = Fn8148(m, zE)
	a = m.M
	if lk < lj {
		G = g
		H = f
		I = lb
		J = lj
		goto b
	}
	zF = *(*int32)(unsafe.Add(a, uint32(b)+492))
	aH = zF
	by = base.B2i32(lk == 0)
	goto o
fj:
	if gt == 0 {
		goto fn
	}
	if cu&64 != 0 {
		goto fo
	}
	lh = 28
fp:
	li = o + lh
fq:
	zD = *(*int32)(unsafe.Add(a, uint32(li)))
	cv = zD
	goto C
fk:
	zA = *(*int32)(unsafe.Add(a, uint32(o)+28))
	zB = int32(*(*uint16)(unsafe.Add(a, uint32(zA))))
	cv = zB
	goto C
fi:
	if gt == 0 {
		goto fr
	}
	if cu&64 != 0 {
		goto fs
	}
	lg = 28
ft:
	zx = int32(*(*uint8)(unsafe.Add(a, uint32(o+lg))))
	cv = zx
	goto C
fl:
	lf = 20
	goto fm
fr:
	zy = *(*int32)(unsafe.Add(a, uint32(o)+28))
	zz = int32(*(*uint8)(unsafe.Add(a, uint32(zy))))
	cv = zz
	goto C
fs:
	lg = 20
	goto ft
fn:
	zC = *(*int32)(unsafe.Add(a, uint32(o)+28))
	li = zC
	goto fq
fo:
	lh = 20
	goto fp
er:
	lq = m.Env.PyErr_Occurred(m)
	a = m.M
	if lq == 0 {
		goto bO
	}
	zI = m.G11
	zJ = *(*int32)(unsafe.Add(a, uint32(zI)))
	zK = m.Env.PyErr_GivenExceptionMatches(m, lq, zJ)
	a = m.M
	if zK != 0 {
		goto fu
	}
	lr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = lr
	h = g
	i = lr
	j = f
	k = 2120
	goto a
bO:
	gv = Fn7969(m, gu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gv
	if gv != 0 {
		fF = gv
		goto et
	}
	h = g
	i = 0
	j = f
	k = 2120
	goto a
fu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bO
e7:
	lu = m.Env.PyErr_Occurred(m)
	a = m.M
	if lu == 0 {
		goto bP
	}
	zN = m.G11
	zO = *(*int32)(unsafe.Add(a, uint32(zN)))
	zP = m.Env.PyErr_GivenExceptionMatches(m, lu, zO)
	a = m.M
	if zP != 0 {
		goto fv
	}
	lv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = lv
	h = g
	i = lv
	j = f
	k = 2122
	goto a
bP:
	gx = Fn7969(m, gw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = gx
	if gx != 0 {
		d4 = gx
		goto e9
	}
	h = g
	i = 0
	j = f
	k = 2122
	goto a
fv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bP
aq:
	h = g
	i = jx
	j = f
	k = 2122
	goto a
fa:
	gz = 0
	gA = m.Env.PyObject_Call(m, d4, lw, gz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = gA
	if gA == gz {
		jx = gz
		goto aq
	}
	ap = gA
	goto fc
ap:
	lz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = lz
	h = g
	i = lz
	j = f
	k = 2122
	goto a
fb:
	zU = m.Env.PyErr_Occurred(m)
	a = m.M
	if zU != 0 {
		goto ap
	}
	zV = m.G1
	zW = m.G12
	zX = *(*int32)(unsafe.Add(a, uint32(zW)))
	m.Env.PyErr_SetString(m, zX, zV+46857)
	a = m.M
	goto ap
fd:
	z2 = m.G1
	z3 = *(*int32)(unsafe.Add(a, uint32(z2)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = c
	lG = 0
	d6 = m.Env.PyObject_VectorcallMethod(m, z3, b+504, int32(-2147483646), lG)
	a = m.M
	if d6 == lG {
		jx = lC
		goto aq
	}
	lH = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < lH {
		goto B
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = lI
	if lI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
	goto B
bM:
	lF = 0
	z1 = m.Env.PyList_Append(m, c, ap)
	a = m.M
	if z1 < lF {
		jx = lF
		goto aq
	}
	goto B
fg:
	z9 = m.G1
	Aa = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[81])))
	l = m.T0[lN].(func(*base.Module, int32, int32) int32)(m, g, Aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = l
	if l == 0 {
		h = g
		i = 0
		j = f
		k = 2123
		goto a
	}
	lO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < lO {
		goto bQ
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = lP
	if lP != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bQ:
	L = b + 508
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	aI = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Ab = *(*int32)(unsafe.Add(a, uint32(aI)+92))
	gD = Ab
fw:
	a4 = *(*int32)(unsafe.Add(a, uint32(gD)))
	if a4 == 0 {
		goto fx
	}
	Ac = m.G5
	if a4 != Ac {
		goto fy
	}
fx:
	lQ = *(*int32)(unsafe.Add(a, uint32(gD)+4))
	if lQ != 0 {
		gD = lQ
		goto fw
	}
	gE = 0
	a5 = gE
	E = gE
	N = gE
fz:
	lT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = lT
	lU = m.G1
	Ae = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[69])))
	gG = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[82])))
	Af = *(*int32)(unsafe.Add(a, uint32(gG)+12))
	cy = m.Env.X_PyDict_GetItem_KnownHash(m, Ae, gG, Af)
	a = m.M
	if cy == lT {
		goto fA
	}
	lV = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < lV {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = lV + 1
fB:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = cy
	d7 = cy
fC:
	Aj = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	Ak = m.G43
	if Aj != Ak {
		d8 = -2147483647
		d9 = L
		goto ar
	}
	gI = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(d7)+8))
	lZ = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < lZ {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(gI))) = lZ + 1
fD:
	l1 = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < l1 {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(gJ))) = l1 + 1
fE:
	gK = *(*int32)(unsafe.Add(a, uint32(b)+496))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gJ
	gL = 2
	gM = b + 504
	l2 = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < l2 {
		d8 = gL
		d9 = gM
		goto ar
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = l3
	if l3 != 0 {
		d8 = gL
		d9 = gM
		goto ar
	}
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
	d8 = gL
	d9 = gM
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = l
	Al = *(*int32)(unsafe.Add(a, uint32(b)+492))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = Al
	Am = *(*int32)(unsafe.Add(a, uint32(b)+496))
	n = Fn7958(m, Am, d9, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = n
	ea = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if ea == 0 {
		goto as
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < l4 {
		goto as
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = l5
	if l5 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
as:
	l6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = l6
	gN = *(*int32)(unsafe.Add(a, uint32(b)+496))
	l7 = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < l7 {
		goto bR
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(gN))) = l8
	if l8 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
bR:
	l9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = l9
	if n == l9 {
		Z = l6
		goto g
	}
	ma = *(*int32)(unsafe.Add(a, uint32(n)+4))
	An = m.G21
	if ma == An {
		goto fF
	}
	Ao = m.G20
	if ma != Ao {
		goto fG
	}
	mb = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if mb != 2 {
		cz = mb
		goto bS
	}
	mc = *(*int32)(unsafe.Add(a, uint32(n)+12))
	gO = *(*int32)(unsafe.Add(a, uint32(mc)))
	md = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < md {
		me = mc
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(gO))) = md + 1
	Ap = *(*int32)(unsafe.Add(a, uint32(n)+12))
	me = Ap
fH:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(me)+4))
	mf = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < mf {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(gP))) = mf + 1
fI:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = gP
bT:
	ml = *(*int32)(unsafe.Add(a, uint32(n)))
	if ml <= 1073741823 {
		goto fJ
	}
	cA = b + 488
D:
	mD = 0
	*(*int32)(unsafe.Add(a, uint32(cA))) = mD
	eb = *(*int32)(unsafe.Add(a, uint32(b)+496))
	if f == mD {
		goto at
	}
	mE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < mE {
		goto at
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = mF
	if mF != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = 0
	ec = *(*int32)(unsafe.Add(a, uint32(b)+492))
	mG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < mG {
		goto bU
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = mH
	if mH != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bU:
	mI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = mI
	if E == mI {
		goto au
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < mJ {
		goto au
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = mK
	if mK != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
au:
	if a5 == 0 {
		goto av
	}
	mL = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < mL {
		goto av
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = mM
	if mM != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
av:
	if N == 0 {
		cV = ec
		cW = eb
		goto E
	}
	mN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < mN {
		cV = ec
		cW = eb
		goto E
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = mO
	if mO != 0 {
		d = ec
		e = eb
		goto bV
	}
	qw = ec
	qx = eb
fK:
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	cV = qw
	cW = qx
E:
	d = cV
	e = cW
bV:
	Cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Cz = m.G20
	if Cy != Cz {
		goto fL
	}
	qy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if qy <= eO {
		goto bW
	}
	if eO <= qy>>1 {
		goto bW
	}
	qz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < qz {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = qz + 1
fM:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eO + 1
	CA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(CA+eO<<2))) = e
F:
	CE = m.G5
	CF = m.G30
	CG = m.G31
	qD = base.B2i32(d == CG) | (base.B2i32(d == CF) | base.B2i32(d == CE))
	if qD != 1 {
		goto fN
	}
	CH = m.G31
	qG = base.B2i32(d == CH)
fO:
	if qG == 0 {
		goto fP
	}
	eQ = 0
	t = Fn8133(m, d, eQ, eQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = t
	qH = 2138
	if t == eQ {
		G = d
		H = e
		I = qH
		J = eQ
		goto b
	}
	qI = 0
	CI = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(CI)+uint32(_consts[83])))
	if t == qJ {
		cZ = qI
		goto G
	}
	CJ = m.G5
	if t != CJ {
		goto fQ
	}
	cZ = 1
G:
	qR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < qR {
		goto bX
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = qS
	if qS != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bX:
	if cZ == 0 {
		goto fR
	}
fP:
	CW = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(CW)+uint32(_consts[84])))
	CX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qU = *(*int32)(unsafe.Add(a, uint32(CX)+72))
	if qU == 0 {
		goto fS
	}
	CY = m.T0[qU].(func(*base.Module, int32, int32) int32)(m, c, qT)
	a = m.M
	hI = CY
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = hI
	bd = 2139
	if hI == 0 {
		fG = d
		fH = e
		fI = bd
		goto al
	}
	qV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = qV
	qW = m.G1
	C0 = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[69])))
	hJ = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[72])))
	C1 = *(*int32)(unsafe.Add(a, uint32(hJ)+12))
	c0 = m.Env.X_PyDict_GetItem_KnownHash(m, C0, hJ, C1)
	a = m.M
	if c0 == qV {
		goto fU
	}
	qX = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < qX {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = qX + 1
fV:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = c0
	be = c0
fW:
	C5 = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[85])))
	C6 = *(*int32)(unsafe.Add(a, uint32(be)+4))
	q1 = *(*int32)(unsafe.Add(a, uint32(C6)+72))
	if q1 == 0 {
		goto fX
	}
	C7 = m.T0[q1].(func(*base.Module, int32, int32) int32)(m, be, q0)
	a = m.M
	af = C7
fY:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = af
	if af == 0 {
		fG = d
		fH = e
		fI = bd
		goto al
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < q2 {
		goto bY
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = q3
	if q3 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = 0
	C9 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	Da = m.G43
	if C9 == Da {
		goto fZ
	}
	bf = af
	eR = -2147483647
	eS = L
aw:
	Db = *(*int32)(unsafe.Add(a, uint32(b)+496))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = Db
	Dc = m.G1
	Dd = *(*int32)(unsafe.Add(a, uint32(Dc)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = Dd
	De = Fn7958(m, bf, eS, eR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = De
	eT = *(*int32)(unsafe.Add(a, uint32(b)+496))
	if eT == 0 {
		goto ax
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < q8 {
		goto ax
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = q9
	if q9 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
ax:
	ra = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ra
	rb = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < rb {
		goto bZ
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = rc
	if rc != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bZ:
	rd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = rd
	bT = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if bT == rd {
		G = d
		H = e
		I = bd
		J = ra
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+488))
	Df = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	Dg = m.G20
	if Df != Dg {
		goto f0
	}
	re = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	eU = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if re <= eU {
		goto b0
	}
	if eU <= re>>1 {
		goto b0
	}
	rf = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < rf {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = rf + 1
f1:
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = eU + 1
	Dh = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	*(*int32)(unsafe.Add(a, uint32(Dh+eU<<2))) = bT
H:
	rj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < rj {
		goto b1
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = rk
	if rk != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	hP = *(*int32)(unsafe.Add(a, uint32(b)+492))
	rl = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < rl {
		goto b2
	}
	rm = rl + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = rm
	if rm != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
b2:
	rn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = rn
	if qD == rn {
		goto f2
	}
	Dl = m.G31
	w8 = base.B2i32(d == Dl)
f3:
	if w8 == 0 {
		aY = d
		goto ay
	}
	fB = 0
	z = Fn8133(m, d, fB, fB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = z
	w9 = 2144
	if z == fB {
		G = d
		H = e
		I = w9
		J = fB
		goto b
	}
	HL = m.G1
	xa = *(*int32)(unsafe.Add(a, uint32(HL)+uint32(_consts[87])))
	if z != xa {
		goto f4
	}
	cf = z
	fC = 1
az:
	xk = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < xk {
		goto b3
	}
	xl = xk + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = xl
	if xl != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
b3:
	jq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = jq
	if fC == jq {
		aY = d
		goto ay
	}
	HZ = m.G1
	H0 = *(*int32)(unsafe.Add(a, uint32(HZ)+uint32(_consts[79])))
	jr = Fn7955(m, H0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = jr
	js = 2145
	if jr == 0 {
		G = d
		H = e
		I = js
		J = jq
		goto b
	}
	jt = 0
	H1 = m.G1
	H2 = *(*int32)(unsafe.Add(a, uint32(H1)+uint32(_consts[88])))
	cg = Fn7965(m, jr, H2, jt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = cg
	if cg == jt {
		G = d
		H = e
		I = js
		J = jt
		goto b
	}
	ju = *(*int32)(unsafe.Add(a, uint32(b)+492))
	xm = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < xm {
		goto b4
	}
	xn = xm + -1
	*(*int32)(unsafe.Add(a, uint32(ju))) = xn
	if xn != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, ju)
	a = m.M
b4:
	xo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = xo
	H3 = Fn8211(m, c, cg)
	a = m.M
	if H3 == -1 {
		G = d
		H = e
		I = js
		J = xo
		goto b
	}
	xp = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < xp {
		goto b5
	}
	xq = xp + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = xq
	if xq != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
b5:
	jv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = jv
	xr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	xs = *(*int32)(unsafe.Add(a, uint32(xr)+56))
	if xs == jv {
		goto f5
	}
	xt = *(*int32)(unsafe.Add(a, uint32(xs)+4))
	if xt != 0 {
		goto f6
	}
f5:
	H4 = *(*int32)(unsafe.Add(a, uint32(xr)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H4
	H5 = m.G1
	H6 = m.G10
	H7 = *(*int32)(unsafe.Add(a, uint32(H6)))
	H8 = m.Env.PyErr_Format(m, H7, H5+67404, b+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	h = d
	i = jv
	j = e
	k = 2146
	goto a
fy:
	lR = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < lR {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = lR + 1
f7:
	gF = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	lS = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < lS {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(gF))) = lS + 1
f8:
	Ad = m.Env.PyException_GetTraceback(m, a4)
	a = m.M
	a5 = a4
	E = gF
	N = Ad
	goto fz
l:
	mR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = mR
	ee = *(*int32)(unsafe.Add(a, uint32(b)+484))
	if ee == mR {
		goto aA
	}
	mS = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < mS {
		goto aA
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = mT
	if mT != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
aA:
	mU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = mU
	ef = *(*int32)(unsafe.Add(a, uint32(b)+496))
	if ef == mU {
		goto aB
	}
	mV = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < mV {
		goto aB
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = mW
	if mW != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
aB:
	mX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = mX
	eg = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if eg == mX {
		goto aC
	}
	mY = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < mY {
		goto aC
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = mZ
	if mZ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
aC:
	m0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = m0
	if aq == m0 {
		goto aD
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < m1 {
		goto aD
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = m2
	if m2 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aD:
	eh = *(*int32)(unsafe.Add(a, uint32(aI)+88))
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(aI)+88)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = eh
	if eh == cB {
		p = cB
		goto aE
	}
	bz = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = bz
	m3 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < m3 {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = m3 + 1
f9:
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ei
	if ei == 0 {
		p = bz
		goto aE
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < m4 {
		p = bz
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ei))) = m4 + 1
	p = bz
aE:
	m5 = m.G1
	AE = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[69])))
	gV = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[72])))
	AF = *(*int32)(unsafe.Add(a, uint32(gV)+12))
	cC = m.Env.X_PyDict_GetItem_KnownHash(m, AE, gV, AF)
	a = m.M
	if cC == 0 {
		goto ga
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < m6 {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = m6 + 1
gb:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = cC
	a6 = cC
gc:
	AJ = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[73])))
	AK = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	na = *(*int32)(unsafe.Add(a, uint32(AK)+72))
	if na == 0 {
		goto gd
	}
	AL = m.T0[na].(func(*base.Module, int32, int32) int32)(m, a6, m9)
	a = m.M
	q = AL
ge:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = q
	if q == 0 {
		goto b6
	}
	nb = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < nb {
		goto b7
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = nc
	if nc != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = 0
	if p == q {
		ek = 1
		goto aF
	}
	AN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	AO = *(*int32)(unsafe.Add(a, uint32(AN)+84))
	if -1 < AO {
		goto aG
	}
	AP = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if AP&64 == 0 {
		goto aG
	}
	AQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	nd = *(*int32)(unsafe.Add(a, uint32(AQ)+84))
	if -1 < nd {
		goto b8
	}
	AR = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if AR&64 == 0 {
		goto b8
	}
	ne = 1
	if p == q {
		cD = ne
		goto p
	}
	gX = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if gX == 0 {
		goto gf
	}
	nf = *(*int32)(unsafe.Add(a, uint32(gX)+8))
	if 1 <= nf {
		goto gg
	}
	nj = 0
gh:
	ek = nj
aF:
	nr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < nr {
		goto b9
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ns
	if ns != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
b9:
	nt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = nt
	bB = *(*int32)(unsafe.Add(a, uint32(b)+496))
	el = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if el == nt {
		goto ca
	}
	A0 = *(*int32)(unsafe.Add(a, uint32(el)+20))
	if A0 == bB {
		goto ca
	}
	A1 = m.Env.PyException_SetTraceback(m, el, bB)
	a = m.M
ca:
	em = *(*int32)(unsafe.Add(a, uint32(aI)+88))
	*(*int32)(unsafe.Add(a, uint32(aI)+88)) = el
	if em == 0 {
		goto aH
	}
	nu = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < nu {
		goto aH
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = nv
	if nv != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
aH:
	if p == 0 {
		goto aI
	}
	nw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < nw {
		goto aI
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = nx
	if nx != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aI:
	if bB == 0 {
		goto aJ
	}
	ny = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ny {
		goto aJ
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = nz
	if nz != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aJ:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = en
	if ek != 0 {
		goto gi
	}
	bN = f
	bO = 2126
	bP = en
	bQ = 0
	bR = l
q:
	qo = *(*int32)(unsafe.Add(a, uint32(aI)+92))
	eN = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(qo))) = a5
	if eN == 0 {
		goto aK
	}
	qp = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < qp {
		goto aK
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = qq
	if qq != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
aK:
	if E == 0 {
		goto aL
	}
	qr = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < qr {
		goto aL
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = qs
	if qs != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aL:
	qt = 0
	if N == qt {
		goto aM
	}
	qu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < qu {
		goto aM
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = qv
	if qv != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aM:
	aZ = bR
	a0 = c
	ak = qt
	a1 = bN
	bv = bO
	al = 0
	am = bP
	an = bQ
	goto j
g:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+500))
	if ed == 0 {
		aq = Z
		goto l
	}
	mP = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < mP {
		aq = Z
		goto l
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = mQ
	if mQ != 0 {
		aq = Z
		goto l
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
	aq = Z
	goto l
fA:
	lW = m.Env.PyErr_Occurred(m)
	a = m.M
	if lW == 0 {
		goto cb
	}
	Ag = m.G11
	Ah = *(*int32)(unsafe.Add(a, uint32(Ag)))
	Ai = m.Env.PyErr_GivenExceptionMatches(m, lW, Ah)
	a = m.M
	if Ai != 0 {
		goto gj
	}
	lX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = lX
	Z = lX
	goto g
cb:
	gH = Fn7969(m, gG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gH
	lY = 0
	if gH == lY {
		Z = lY
		goto g
	}
	d7 = gH
	goto fC
gj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cb
cc:
	m.Env.X_Py_Dealloc(m, mB)
	a = m.M
	cA = mC
	goto D
fJ:
	mz = ml + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = mz
	mA = b + 488
	if mz != 0 {
		cA = mA
		goto D
	}
	mB = n
	mC = mA
	goto cc
fG:
	O = m.Env.PyObject_GetIter(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = O
	if O != 0 {
		goto gk
	}
	aq = n
	goto l
gl:
	gQ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gQ
	mj = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < mj {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(gQ))) = mj + 1
gm:
	gR = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = gR
	mk = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < mk {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(gR))) = mk + 1
	goto bT
bS:
	if cz < 3 {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 2
	Aq = m.G1
	Ar = m.G25
	As = *(*int32)(unsafe.Add(a, uint32(Ar)))
	At = m.Env.PyErr_Format(m, As, Aq+98363, b+352)
	a = m.M
	Z = n
	goto g
fF:
	mg = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if mg == 2 {
		goto gl
	}
	cz = mg
	goto bS
gn:
	if cz < 0 {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = cz
	mh = m.G1
	if cz == 1 {
		goto gq
	}
	mi = 24710
gr:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = mh + mi
	Au = m.G25
	Av = *(*int32)(unsafe.Add(a, uint32(Au)))
	Aw = m.Env.PyErr_Format(m, Av, mh+49421, b+368)
	a = m.M
gp:
	Z = n
	goto g
gq:
	mi = 98896
	goto gr
gk:
	mm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < mm {
		goto cd
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = mn
	if mn != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
cd:
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = gS
	Ax = *(*int32)(unsafe.Add(a, uint32(O)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(Ax)+112))
	gU = m.T0[gT].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gU
	if gU == gS {
		mp = gS
		goto gs
	}
	mo = m.T0[gT].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = mo
	if mo != 0 {
		goto gt
	}
	mp = 1
gs:
	mq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < mq {
		goto ce
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = mr
	if mr != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ce:
	ms = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = ms
	Ay = Fn8220(m)
	a = m.M
	if Ay != 0 {
		aq = ms
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = mp
	mt = m.G1
	if gU != 0 {
		goto gu
	}
	mu = 24710
gv:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = mt + mu
	Az = m.G25
	AA = *(*int32)(unsafe.Add(a, uint32(Az)))
	AB = m.Env.PyErr_Format(m, AA, mt+49421, b+384)
	a = m.M
	Z = 0
	goto g
gt:
	mv = 0
	AC = m.T0[gT].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	AD = Fn8223(m, AC, 2)
	a = m.M
	if AD < mv {
		Z = mv
		goto g
	}
	mw = *(*int32)(unsafe.Add(a, uint32(O)))
	if mw <= 1073741823 {
		goto gw
	}
	cA = b + 500
	goto D
gu:
	mu = 98896
	goto gv
gw:
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = mx
	my = b + 500
	if mx == 0 {
		mB = O
		mC = my
		goto cc
	}
	cA = my
	goto D
cf:
	bN = f
	bO = 2127
	bP = qn
	bQ = 0
	bR = l
	goto q
b6:
	qn = 0
	goto cf
ga:
	m7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m7 == 0 {
		goto cg
	}
	AG = m.G11
	AH = *(*int32)(unsafe.Add(a, uint32(AG)))
	AI = m.Env.PyErr_GivenExceptionMatches(m, m7, AH)
	a = m.M
	if AI != 0 {
		goto gx
	}
	m8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = m8
	qn = m8
	goto cf
cg:
	gW = Fn7969(m, gV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = gW
	if gW == 0 {
		goto b6
	}
	a6 = gW
	goto gc
gx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cg
gd:
	AM = m.Env.PyObject_GetAttr(m, a6, m9)
	a = m.M
	q = AM
	goto ge
aG:
	AZ = m.Env.PyErr_GivenExceptionMatches(m, p, q)
	a = m.M
	ek = AZ
	goto aF
b8:
	if nd&67108864 == 0 {
		goto aG
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 1 <= g1 {
		goto gy
	}
	g7 = 0
ch:
	ek = g7
	goto aF
p:
	nj = cD
	goto gh
gf:
	g0 = p
gz:
	if g0 == 0 {
		goto gA
	}
	ni = *(*int32)(unsafe.Add(a, uint32(g0)+128))
	if ni != q {
		g0 = ni
		goto gz
	}
	cD = ne
	goto p
gg:
	gY = gX + 16
	gZ = nf + -1
gB:
	ng = *(*int32)(unsafe.Add(a, uint32(gY)))
	nh = base.B2i32(ng == q)
	if ng == q {
		cD = nh
		goto p
	}
	if gZ != 0 {
		gY = gY + 4
		gZ = gZ + -1
		goto gB
	}
	cD = nh
	goto p
gA:
	AS = m.G14
	cD = base.B2i32(q == AS)
	goto p
gy:
	g2 = q + 16
	nk = g1
gC:
	AT = *(*int32)(unsafe.Add(a, uint32(g2)))
	if p == AT {
		goto gD
	}
	nl = nk + -1
	if nl != 0 {
		g2 = g2 + 4
		nk = nl
		goto gC
	}
	g3 = 0
gE:
	bA = *(*int32)(unsafe.Add(a, uint32(q+16+g3<<2)))
	AU = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	AV = *(*int32)(unsafe.Add(a, uint32(AU)+84))
	if -1 < AV {
		goto r
	}
	AW = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+87)))
	if AW&64 == 0 {
		goto r
	}
	ej = 1
	if p == bA {
		cE = ej
		goto s
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if g4 == 0 {
		goto gF
	}
	nm = *(*int32)(unsafe.Add(a, uint32(g4)+8))
	if nm < 1 {
		goto r
	}
	g5 = g4 + 16
	nn = nm
gG:
	AX = *(*int32)(unsafe.Add(a, uint32(g5)))
	if AX == bA {
		cE = ej
		goto s
	}
	no = nn + -1
	if no == 0 {
		goto r
	}
	g5 = g5 + 4
	nn = no
	goto gG
gD:
	g7 = 1
	goto ch
s:
	g7 = cE
	goto ch
gH:
	cE = 0
	goto s
r:
	nq = g3 + 1
	if nq != g1 {
		g3 = nq
		goto gE
	}
	goto gH
gF:
	g6 = p
gI:
	if g6 == 0 {
		goto gJ
	}
	np = *(*int32)(unsafe.Add(a, uint32(g6)+128))
	if np != bA {
		g6 = np
		goto gI
	}
	cE = ej
	goto s
gJ:
	AY = m.G14
	if bA == AY {
		cE = ej
		goto s
	}
	goto r
gi:
	nA = m.G1
	Fn7966(m, nA+71162, 2126, nA+1698)
	a = m.M
	Fn8126(m, aI, b+496, b+492, b+488)
	a = m.M
	a7 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	A2 = *(*int32)(unsafe.Add(a, uint32(a7)+92))
	g8 = A2
gK:
	a8 = *(*int32)(unsafe.Add(a, uint32(g8)))
	if a8 == 0 {
		goto gL
	}
	A3 = m.G5
	if a8 != A3 {
		goto gM
	}
gL:
	nB = *(*int32)(unsafe.Add(a, uint32(g8)+4))
	if nB != 0 {
		g8 = nB
		goto gK
	}
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = g9
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = g9
	nE = g9
gN:
	nF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = nF
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = nE
	nG = m.G1
	A5 = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[69])))
	hb = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[89])))
	A6 = *(*int32)(unsafe.Add(a, uint32(hb)+12))
	cF = m.Env.X_PyDict_GetItem_KnownHash(m, A5, hb, A6)
	a = m.M
	if cF == nF {
		goto gO
	}
	nH = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < nH {
		ar = cF
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = nH + 1
	ar = cF
ci:
	Ba = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	Bb = m.G43
	if Ba == Bb {
		goto gP
	}
	cG = ar
	nO = 0
	nP = -2147483647
	nQ = L
gQ:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = nO
	Bc = Fn7958(m, cG, nQ, nP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = Bc
	ep = *(*int32)(unsafe.Add(a, uint32(b)+500))
	if ep == 0 {
		goto aN
	}
	nR = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < nR {
		goto aN
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = nS
	if nS != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
aN:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = eq
	nT = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < nT {
		goto cj
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = nU
	if nU != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
cj:
	bC = 2130
	B = *(*int32)(unsafe.Add(a, uint32(b)+484))
	if B == 0 {
		V = f
		au = bC
		Q = l
		W = eq
		goto f
	}
	nV = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Bd = m.G21
	if nV == Bd {
		goto gR
	}
	Be = m.G20
	if nV != Be {
		goto gS
	}
	nW = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if nW != 2 {
		cH = nW
		goto ck
	}
	nX = *(*int32)(unsafe.Add(a, uint32(B)+12))
	hd = *(*int32)(unsafe.Add(a, uint32(nX)))
	nY = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < nY {
		nZ = nX
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(hd))) = nY + 1
	Bf = *(*int32)(unsafe.Add(a, uint32(B)+12))
	nZ = Bf
gT:
	er = *(*int32)(unsafe.Add(a, uint32(nZ)+4))
	n0 = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < n0 {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = n0 + 1
gU:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = er
	cJ = er
	cK = hd
cl:
	n6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if n6 <= 1073741823 {
		goto gV
	}
	as = cJ
	at = cK
	cM = b + 484
I:
	on = 0
	*(*int32)(unsafe.Add(a, uint32(cM))) = on
	if f == on {
		goto aO
	}
	oo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < oo {
		goto aO
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = op
	if op != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aO:
	oq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < oq {
		goto cm
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = or
	if or != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
cm:
	os = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = os
	Bu = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[84])))
	Bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ou = *(*int32)(unsafe.Add(a, uint32(Bv)+72))
	if ou == os {
		goto gW
	}
	Bw = m.T0[ou].(func(*base.Module, int32, int32) int32)(m, c, ot)
	a = m.M
	a9 = Bw
gX:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = a9
	et = 0
	if a9 == et {
		bG = et
		goto m
	}
	ov = m.G1
	By = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[69])))
	hh = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[72])))
	Bz = *(*int32)(unsafe.Add(a, uint32(hh)+12))
	cN = m.Env.X_PyDict_GetItem_KnownHash(m, By, hh, Bz)
	a = m.M
	if cN == 0 {
		goto gY
	}
	ow = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < ow {
		goto gZ
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = ow + 1
gZ:
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = cN
	ba = cN
g0:
	BD = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[90])))
	BE = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	oA = *(*int32)(unsafe.Add(a, uint32(BE)+72))
	if oA == 0 {
		goto g1
	}
	BF = m.T0[oA].(func(*base.Module, int32, int32) int32)(m, ba, oz)
	a = m.M
	aa = BF
g2:
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = aa
	if aa == 0 {
		bG = et
		goto m
	}
	oB = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < oB {
		goto cn
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = oC
	if oC != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
cn:
	oD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = oD
	BH = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	BI = m.G43
	if BH == BI {
		goto g3
	}
	aJ = oD
	bb = aa
	eu = L
	ev = -2147483647
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = aJ
	BJ = m.G1
	BK = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = BK
	bF = Fn7958(m, bb, eu, ev)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = bF
	if aJ == 0 {
		goto aQ
	}
	oI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < oI {
		goto aQ
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = oJ
	if oJ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aQ:
	oK = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < oK {
		goto co
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = oL
	if oL != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
co:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ew
	if bF == ew {
		bG = ew
		goto m
	}
	BL = Fn8211(m, a9, bF)
	a = m.M
	if BL == -1 {
		bG = ew
		goto m
	}
	oM = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < oM {
		goto cp
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = oN
	if oN != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = 0
	oO = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < oO {
		goto cq
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = oP
	if oP != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
cq:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = cP
	BM = *(*int32)(unsafe.Add(a, uint32(b)+480))
	Fn7932(m, BM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cP
	BN = *(*int32)(unsafe.Add(a, uint32(b)+476))
	Fn7932(m, BN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = cP
	BO = *(*int32)(unsafe.Add(a, uint32(b)+472))
	Fn7932(m, BO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = cP
	ex = *(*int32)(unsafe.Add(a, uint32(b)+496))
	if ex == cP {
		goto aR
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < oQ {
		goto aR
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = oR
	if oR != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
aR:
	oS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = oS
	ey = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if ey == oS {
		goto aS
	}
	oT = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < oT {
		goto aS
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = oU
	if oU != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
aS:
	oV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = oV
	ez = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if ez == oV {
		goto aT
	}
	oW = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < oW {
		goto aT
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = oX
	if oX != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
aT:
	oY = *(*int32)(unsafe.Add(a, uint32(aI)+92))
	eA = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = a5
	oZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = oZ
	if eA == oZ {
		goto aU
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < o0 {
		goto aU
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = o1
	if o1 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
aU:
	if E == 0 {
		goto aV
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < o2 {
		goto aV
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = o3
	if o3 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aV:
	if N == 0 {
		cV = as
		cW = at
		goto E
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < o4 {
		cV = as
		cW = at
		goto E
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = o5
	if o5 == 0 {
		qw = as
		qx = at
		goto fK
	}
	d = as
	e = at
	goto bV
gM:
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = a8
	nC = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < nC {
		goto g4
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = nC + 1
g4:
	ha = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = ha
	nD = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < nD {
		goto g5
	}
	*(*int32)(unsafe.Add(a, uint32(ha))) = nD + 1
g5:
	A4 = m.Env.PyException_GetTraceback(m, a8)
	a = m.M
	nE = A4
	goto gN
f:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+500))
	if eB == 0 {
		goto aW
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < o6 {
		goto aW
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = o7
	if o7 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
aW:
	o8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = o8
	eC = *(*int32)(unsafe.Add(a, uint32(b)+484))
	if eC == o8 {
		goto aX
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < o9 {
		goto aX
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = pa
	if pa != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
aX:
	if W == 0 {
		goto aY
	}
	pb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < pb {
		goto aY
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = pc
	if pc != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aY:
	eD = *(*int32)(unsafe.Add(a, uint32(b)+468))
	if eD == 0 {
		goto aZ
	}
	pd = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < pd {
		goto aZ
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = pe
	if pe != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
aZ:
	pf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = pf
	eE = *(*int32)(unsafe.Add(a, uint32(b)+464))
	if eE == pf {
		goto a0
	}
	pg = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < pg {
		goto a0
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = ph
	if ph != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
a0:
	aK = *(*int32)(unsafe.Add(a, uint32(a7)+88))
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(a7)+88)) = hl
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = hl
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = hl
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = aK
	if aK != 0 {
		goto g6
	}
	pi = 0
	av = pi
	r = pi
a1:
	pl = m.G1
	BP = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[69])))
	hm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[72])))
	BQ = *(*int32)(unsafe.Add(a, uint32(hm)+12))
	cQ = m.Env.X_PyDict_GetItem_KnownHash(m, BP, hm, BQ)
	a = m.M
	if cQ == 0 {
		goto g7
	}
	pm = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < pm {
		aw = cQ
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = pm + 1
	aw = cQ
cr:
	BU = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[73])))
	BV = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	pq = *(*int32)(unsafe.Add(a, uint32(BV)+72))
	if pq == 0 {
		goto g8
	}
	BW = m.T0[pq].(func(*base.Module, int32, int32) int32)(m, aw, pp)
	a = m.M
	s = BW
g9:
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = s
	if s != 0 {
		goto ha
	}
	ac = 2133
	ad = 0
	ae = aw
n:
	qg = *(*int32)(unsafe.Add(a, uint32(a7)+92))
	eK = *(*int32)(unsafe.Add(a, uint32(qg)))
	Cx = *(*int32)(unsafe.Add(a, uint32(b)+476))
	*(*int32)(unsafe.Add(a, uint32(qg))) = Cx
	eL = *(*int32)(unsafe.Add(a, uint32(b)+472))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if eK == 0 {
		goto a2
	}
	qh = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < qh {
		goto a2
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = qi
	if qi != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
a2:
	if eM == 0 {
		goto a3
	}
	qj = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < qj {
		goto a3
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = qk
	if qk != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
a3:
	if eL == 0 {
		bN = V
		bO = ac
		bP = ad
		bQ = ae
		bR = Q
		goto q
	}
	ql = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < ql {
		bN = V
		bO = ac
		bP = ad
		bQ = ae
		bR = Q
		goto q
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = qm
	if qm != 0 {
		bN = V
		bO = ac
		bP = ad
		bQ = ae
		bR = Q
		goto q
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
	bN = V
	bO = ac
	bP = ad
	bQ = ae
	bR = Q
	goto q
cs:
	V = f
	au = 2130
	Q = l
	W = 0
	goto f
gO:
	nI = m.Env.PyErr_Occurred(m)
	a = m.M
	if nI == 0 {
		goto hb
	}
	A7 = m.G11
	A8 = *(*int32)(unsafe.Add(a, uint32(A7)))
	A9 = m.Env.PyErr_GivenExceptionMatches(m, nI, A8)
	a = m.M
	if A9 == 0 {
		goto cs
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hb:
	nJ = Fn7969(m, hb)
	a = m.M
	if nJ == 0 {
		goto cs
	}
	ar = nJ
	goto ci
gP:
	eo = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = eo
	hc = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	nK = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < nK {
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = nK + 1
hc:
	nL = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < nL {
		goto hd
	}
	*(*int32)(unsafe.Add(a, uint32(hc))) = nL + 1
hd:
	nM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < nM {
		goto ct
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = nN
	if nN != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ct:
	cG = hc
	nO = eo
	nP = 2
	nQ = b + 504
	goto gQ
a4:
	V = f
	au = bC
	Q = l
	W = bD
	goto f
cu:
	m.Env.X_Py_Dealloc(m, om)
	a = m.M
	as = oj
	at = ok
	cM = ol
	goto I
gV:
	oh = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = oh
	oi = b + 484
	if oh != 0 {
		as = cJ
		at = cK
		cM = oi
		goto I
	}
	oj = cJ
	ok = cK
	ol = oi
	om = B
	goto cu
gS:
	P = m.Env.PyObject_GetIter(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = P
	if P == 0 {
		V = f
		au = bC
		Q = l
		W = eq
		goto f
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < n7 {
		goto cv
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = n8
	if n8 != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
cv:
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = hf
	Bn = *(*int32)(unsafe.Add(a, uint32(P)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(Bn)+112))
	bD = m.T0[hg].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	if bD == hf {
		n9 = hf
		goto he
	}
	cL = m.T0[hg].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = cL
	if cL != 0 {
		goto hf
	}
	n9 = 1
he:
	oa = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < oa {
		goto cw
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ob
	if ob != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = 0
	Bo = Fn8220(m)
	a = m.M
	if Bo != 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = n9
	oc = m.G1
	if bD != 0 {
		goto hg
	}
	od = 24710
hh:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = oc + od
	Bp = m.G25
	Bq = *(*int32)(unsafe.Add(a, uint32(Bp)))
	Br = m.Env.PyErr_Format(m, Bq, oc+49421, b+336)
	a = m.M
	goto a4
hi:
	es = *(*int32)(unsafe.Add(a, uint32(B)+16))
	n4 = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < n4 {
		goto hj
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = n4 + 1
hj:
	cI = *(*int32)(unsafe.Add(a, uint32(B)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = cI
	n5 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < n5 {
		cJ = cI
		cK = es
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = n5 + 1
	cJ = cI
	cK = es
	goto cl
ck:
	if cH < 3 {
		goto hk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 2
	Bg = m.G1
	Bh = m.G25
	Bi = *(*int32)(unsafe.Add(a, uint32(Bh)))
	Bj = m.Env.PyErr_Format(m, Bi, Bg+98363, b+304)
	a = m.M
	V = f
	au = bC
	Q = l
	W = eq
	goto f
gR:
	n1 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if n1 == 2 {
		goto hi
	}
	cH = n1
	goto ck
hk:
	he = 0
	if cH < he {
		V = f
		au = bC
		Q = l
		W = he
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cH
	n2 = m.G1
	if cH == 1 {
		goto hl
	}
	n3 = 24710
hm:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = n2 + n3
	Bk = m.G25
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)))
	Bm = m.Env.PyErr_Format(m, Bl, n2+49421, b+320)
	a = m.M
	V = f
	au = bC
	Q = l
	W = he
	goto f
hl:
	n3 = 98896
	goto hm
hf:
	Bs = m.T0[hg].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	Bt = Fn8223(m, Bs, 2)
	a = m.M
	if Bt < 0 {
		goto a4
	}
	oe = *(*int32)(unsafe.Add(a, uint32(P)))
	if oe <= 1073741823 {
		goto hn
	}
	as = cL
	at = bD
	cM = b + 468
	goto I
hg:
	od = 98896
	goto hh
hn:
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = of
	og = b + 468
	if of == 0 {
		oj = cL
		ok = bD
		ol = og
		om = P
		goto cu
	}
	as = cL
	at = bD
	cM = og
	goto I
gW:
	Bx = m.Env.PyObject_GetAttr(m, c, ot)
	a = m.M
	a9 = Bx
	goto gX
m:
	V = at
	au = 2131
	Q = as
	W = bG
	goto f
gY:
	ox = m.Env.PyErr_Occurred(m)
	a = m.M
	if ox == 0 {
		goto cx
	}
	BA = m.G11
	BB = *(*int32)(unsafe.Add(a, uint32(BA)))
	BC = m.Env.PyErr_GivenExceptionMatches(m, ox, BB)
	a = m.M
	if BC != 0 {
		goto ho
	}
	oy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = oy
	bG = oy
	goto m
cx:
	hi = Fn7969(m, hh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = hi
	if hi == 0 {
		bG = et
		goto m
	}
	ba = hi
	goto g0
ho:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cx
g1:
	BG = m.Env.PyObject_GetAttr(m, ba, oz)
	a = m.M
	aa = BG
	goto g2
g3:
	bE = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	oE = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < oE {
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = oE + 1
hp:
	oF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < oF {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = oF + 1
hq:
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = bE
	hj = 2
	hk = b + 504
	oG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < oG {
		aJ = cO
		bb = bE
		eu = hk
		ev = hj
		goto aP
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = oH
	if oH != 0 {
		aJ = cO
		bb = bE
		eu = hk
		ev = hj
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	aJ = cO
	bb = bE
	eu = hk
	ev = hj
	goto aP
g6:
	bH = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = bH
	pj = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < pj {
		goto hr
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = pj + 1
hr:
	bI = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = bI
	if bI == 0 {
		av = 0
		r = bH
		goto a1
	}
	pk = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < pk {
		av = bI
		r = bH
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = pk + 1
	av = bI
	r = bH
	goto a1
a5:
	ac = hE
	ad = hF
	ae = 0
	goto n
cy:
	hE = 2133
	hF = 0
	goto a5
g7:
	pn = m.Env.PyErr_Occurred(m)
	a = m.M
	if pn == 0 {
		goto hs
	}
	BR = m.G11
	BS = *(*int32)(unsafe.Add(a, uint32(BR)))
	BT = m.Env.PyErr_GivenExceptionMatches(m, pn, BS)
	a = m.M
	if BT == 0 {
		goto cy
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hs:
	po = Fn7969(m, hm)
	a = m.M
	if po == 0 {
		goto cy
	}
	aw = po
	goto cr
g8:
	BX = m.Env.PyObject_GetAttr(m, aw, pp)
	a = m.M
	s = BX
	goto g9
ha:
	pr = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < pr {
		goto cz
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ps
	if ps != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
cz:
	if r == s {
		eG = 1
		goto a6
	}
	BY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	BZ = *(*int32)(unsafe.Add(a, uint32(BY)+84))
	if -1 < BZ {
		goto a7
	}
	B0 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if B0&64 == 0 {
		goto a7
	}
	B1 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	pt = *(*int32)(unsafe.Add(a, uint32(B1)+84))
	if -1 < pt {
		goto cA
	}
	B2 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if B2&64 == 0 {
		goto cA
	}
	pu = 1
	if r == s {
		cR = pu
		goto t
	}
	hn = *(*int32)(unsafe.Add(a, uint32(r)+172))
	if hn == 0 {
		goto ht
	}
	pv = *(*int32)(unsafe.Add(a, uint32(hn)+8))
	if 1 <= pv {
		goto hu
	}
	pz = 0
hv:
	eG = pz
a6:
	pH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < pH {
		goto cB
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = pI
	if pI != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
cB:
	pJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = pJ
	if aK == pJ {
		goto cC
	}
	Cb = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	if Cb == av {
		goto cC
	}
	Cc = m.Env.PyException_SetTraceback(m, aK, av)
	a = m.M
cC:
	eH = *(*int32)(unsafe.Add(a, uint32(a7)+88))
	*(*int32)(unsafe.Add(a, uint32(a7)+88)) = aK
	if eH == 0 {
		goto a8
	}
	pK = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < pK {
		goto a8
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = pL
	if pL != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
a8:
	if r == 0 {
		goto a9
	}
	pM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < pM {
		goto a9
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = pN
	if pN != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a9:
	if av == 0 {
		goto ba
	}
	pO = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < pO {
		goto ba
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = pP
	if pP != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ba:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = bK
	if eG != 0 {
		goto hw
	}
	ac = au
	ad = 0
	ae = bK
	goto n
a7:
	Ca = m.Env.PyErr_GivenExceptionMatches(m, r, s)
	a = m.M
	eG = Ca
	goto a6
cA:
	if pt&67108864 == 0 {
		goto a7
	}
	hr = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if 1 <= hr {
		goto hx
	}
	hx = 0
cD:
	eG = hx
	goto a6
t:
	pz = cR
	goto hv
ht:
	hq = r
hy:
	if hq == 0 {
		goto hz
	}
	py = *(*int32)(unsafe.Add(a, uint32(hq)+128))
	if py != s {
		hq = py
		goto hy
	}
	cR = pu
	goto t
hu:
	ho = hn + 16
	hp = pv + -1
hA:
	pw = *(*int32)(unsafe.Add(a, uint32(ho)))
	px = base.B2i32(pw == s)
	if pw == s {
		cR = px
		goto t
	}
	if hp != 0 {
		ho = ho + 4
		hp = hp + -1
		goto hA
	}
	cR = px
	goto t
hz:
	B3 = m.G14
	cR = base.B2i32(s == B3)
	goto t
hx:
	hs = s + 16
	pA = hr
hB:
	B4 = *(*int32)(unsafe.Add(a, uint32(hs)))
	if r == B4 {
		goto hC
	}
	pB = pA + -1
	if pB != 0 {
		hs = hs + 4
		pA = pB
		goto hB
	}
	ht = 0
hD:
	bJ = *(*int32)(unsafe.Add(a, uint32(s+16+ht<<2)))
	B5 = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	B6 = *(*int32)(unsafe.Add(a, uint32(B5)+84))
	if -1 < B6 {
		goto u
	}
	B7 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+87)))
	if B7&64 == 0 {
		goto u
	}
	eF = 1
	if r == bJ {
		cS = eF
		goto v
	}
	hu = *(*int32)(unsafe.Add(a, uint32(r)+172))
	if hu == 0 {
		goto hE
	}
	pC = *(*int32)(unsafe.Add(a, uint32(hu)+8))
	if pC < 1 {
		goto u
	}
	hv = hu + 16
	pD = pC
hF:
	B8 = *(*int32)(unsafe.Add(a, uint32(hv)))
	if B8 == bJ {
		cS = eF
		goto v
	}
	pE = pD + -1
	if pE == 0 {
		goto u
	}
	hv = hv + 4
	pD = pE
	goto hF
hC:
	hx = 1
	goto cD
v:
	hx = cS
	goto cD
hG:
	cS = 0
	goto v
u:
	pG = ht + 1
	if pG != hr {
		ht = pG
		goto hD
	}
	goto hG
hE:
	hw = r
hH:
	if hw == 0 {
		goto hI
	}
	pF = *(*int32)(unsafe.Add(a, uint32(hw)+128))
	if pF != bJ {
		hw = pF
		goto hH
	}
	cS = eF
	goto v
hI:
	B9 = m.G14
	if bJ == B9 {
		cS = eF
		goto v
	}
	goto u
hw:
	eI = m.G1
	Fn7966(m, eI+71162, au, eI+1698)
	a = m.M
	Fn8126(m, a7, b+464, b+484, b+500)
	a = m.M
	Cd = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[69])))
	hy = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[72])))
	Ce = *(*int32)(unsafe.Add(a, uint32(hy)+12))
	cT = m.Env.X_PyDict_GetItem_KnownHash(m, Cd, hy, Ce)
	a = m.M
	if cT == 0 {
		goto hJ
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < pQ {
		ax = cT
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = pQ + 1
	ax = cT
cE:
	Ci = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[73])))
	Cj = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	pU = *(*int32)(unsafe.Add(a, uint32(Cj)+72))
	if pU == 0 {
		goto hK
	}
	Ck = m.T0[pU].(func(*base.Module, int32, int32) int32)(m, ax, pT)
	a = m.M
	ab = Ck
hL:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = ab
	hz = 2134
	if ab == 0 {
		ac = hz
		ad = ax
		ae = bK
		goto n
	}
	pV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < pV {
		goto cF
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = pW
	if pW != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
cF:
	Cm = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = bc
	pX = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < pX {
		goto hM
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = pX + 1
hM:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = Q
	Cn = m.G1
	Co = *(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = bc
	hA = 0
	aL = m.Env.PyObject_VectorcallMethod(m, Co, b+504, int32(-2147483646), hA)
	a = m.M
	pY = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < pY {
		goto cG
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = pZ
	if pZ != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = 0
	if aL != 0 {
		goto hN
	}
	ac = 2136
	ad = 0
	ae = hA
	goto n
cH:
	ac = 2134
	ad = 0
	ae = bK
	goto n
hJ:
	pR = m.Env.PyErr_Occurred(m)
	a = m.M
	if pR == 0 {
		goto hO
	}
	Cf = m.G11
	Cg = *(*int32)(unsafe.Add(a, uint32(Cf)))
	Ch = m.Env.PyErr_GivenExceptionMatches(m, pR, Cg)
	a = m.M
	if Ch == 0 {
		goto cH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hO:
	pS = Fn7969(m, hy)
	a = m.M
	if pS == 0 {
		goto cH
	}
	ax = pS
	goto cE
hK:
	Cl = m.Env.PyObject_GetAttr(m, ax, pT)
	a = m.M
	ab = Cl
	goto hL
hN:
	p0 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	Cp = m.G17
	if p0 == Cp {
		goto hP
	}
	Cq = m.G5
	if aL != Cq {
		p1 = m.G1
		Cr = *(*int32)(unsafe.Add(a, uint32(p0)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = p1 + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = Cr
		Cs = m.G10
		Ct = *(*int32)(unsafe.Add(a, uint32(Cs)))
		Cu = m.Env.PyErr_Format(m, Ct, p1+24481, b+32)
		a = m.M
		ac = 2136
		ad = aL
		ae = hA
		goto n
	}
hP:
	Cv = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	Cw = m.G43
	if Cv == Cw {
		goto hQ
	}
	cU = ab
	bL = 0
	p6 = -2147483647
	p7 = L
hR:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = bL
	bM = Fn7958(m, cU, p7, p6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = bM
	if bL == 0 {
		goto bb
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < p8 {
		goto bb
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = p9
	if p9 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bb:
	qa = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < qa {
		goto cI
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = qb
	if qb != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
cI:
	qc = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < qc {
		goto cJ
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = qd
	if qd != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
cJ:
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = hC
	if bM == hC {
		hE = hz
		hF = hC
		goto a5
	}
	hD = 0
	Fn8001(m, bM, hD, hD)
	a = m.M
	qe = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < qe {
		goto cK
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = qf
	if qf != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = 0
	hE = hz
	hF = hD
	goto a5
hQ:
	eJ = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	hB = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	p2 = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < p2 {
		goto hS
	}
	*(*int32)(unsafe.Add(a, uint32(hB))) = p2 + 1
hS:
	p3 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < p3 {
		goto hT
	}
	*(*int32)(unsafe.Add(a, uint32(eJ))) = p3 + 1
hT:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = eJ
	p4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < p4 {
		goto cL
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = p5
	if p5 != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cL:
	cU = eJ
	bL = hB
	p6 = 2
	p7 = b + 504
	goto hR
cM:
	h = d
	i = xy
	j = e
	k = 2137
	goto a
fL:
	CC = m.G1
	CD = *(*int32)(unsafe.Add(a, uint32(CC)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = c
	hG = 0
	eP = m.Env.PyObject_VectorcallMethod(m, CD, b+504, int32(-2147483646), hG)
	a = m.M
	if eP == hG {
		xy = hG
		goto cM
	}
	qB = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < qB {
		goto F
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = qC
	if qC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
	goto F
bW:
	qA = 0
	CB = m.Env.PyList_Append(m, c, e)
	a = m.M
	if qA <= CB {
		goto F
	}
	xy = qA
	goto cM
fN:
	qE = 0
	qF = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if qE <= qF {
		qG = qF
		goto fO
	}
	h = d
	i = qE
	j = e
	k = 2138
	goto a
fR:
	rq = m.G1
	Dm = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[69])))
	hQ = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[79])))
	Dn = *(*int32)(unsafe.Add(a, uint32(hQ)+12))
	c1 = m.Env.X_PyDict_GetItem_KnownHash(m, Dm, hQ, Dn)
	a = m.M
	if c1 == 0 {
		goto hU
	}
	rr = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < rr {
		goto hV
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = rr + 1
hV:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = c1
	bg = c1
hW:
	Dr = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(Dr)+uint32(_consts[93])))
	Ds = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	rv = *(*int32)(unsafe.Add(a, uint32(Ds)+64))
	if rv == 0 {
		goto hX
	}
	Dt = m.G1
	Du = m.Env.Py_EnterRecursiveCall(m, Dt+15237)
	a = m.M
	if Du != 0 {
		goto bc
	}
	rw = 0
	rx = m.T0[rv].(func(*base.Module, int32, int32, int32) int32)(m, bg, ru, rw)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if rx == rw {
		goto hY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = rx
hZ:
	rA = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < rA {
		goto cN
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = rB
	if rB != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
cN:
	rC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = rC
	Dz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	DA = m.G20
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if Dz != DA {
		goto h0
	}
	rD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if rD <= eW {
		goto cO
	}
	if eW <= rD>>1 {
		goto cO
	}
	rE = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < rE {
		goto h1
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = rE + 1
h1:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eW + 1
	DB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(DB+eW<<2))) = c2
J:
	hT = *(*int32)(unsafe.Add(a, uint32(b)+492))
	rJ = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < rJ {
		goto cP
	}
	rK = rJ + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = rK
	if rK != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
cP:
	hU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = hU
	rL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rM = *(*int32)(unsafe.Add(a, uint32(rL)+56))
	if rM == hU {
		goto h2
	}
	rN = *(*int32)(unsafe.Add(a, uint32(rM)+4))
	if rN != 0 {
		goto h3
	}
h2:
	DF = *(*int32)(unsafe.Add(a, uint32(rL)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = DF
	DG = m.G1
	DH = m.G10
	DI = *(*int32)(unsafe.Add(a, uint32(DH)))
	DJ = m.Env.PyErr_Format(m, DI, DG+67404, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	h = d
	i = hU
	j = e
	k = 2149
	goto a
fQ:
	CK = *(*int32)(unsafe.Add(a, uint32(t)+4))
	CL = m.G17
	if CK != CL {
		goto h4
	}
	CM = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if CM != 1 {
		goto h5
	}
	cX = *(*int32)(unsafe.Add(a, uint32(t)+16))
	hH = cX & 32
	qK = int32(uint32(cX)>>2) & 7
	if qK == 1 {
		goto h6
	}
	if qK != 2 {
		goto h7
	}
	if hH == 0 {
		goto h8
	}
	if cX&64 != 0 {
		goto h9
	}
	qL = 28
ia:
	CN = int32(*(*uint16)(unsafe.Add(a, uint32(t+qL))))
	cY = CN
K:
	if cY == 64 {
		cZ = qI
		goto G
	}
h5:
	cZ = 1
	goto G
h4:
	qP = 0
	CV = m.Env.PyObject_RichCompare(m, t, qJ, int32(3))
	a = m.M
	qQ = Fn8148(m, CV)
	a = m.M
	if qQ < qP {
		G = d
		H = e
		I = qH
		J = qP
		goto b
	}
	cZ = qQ
	goto G
h7:
	if hH == 0 {
		goto ib
	}
	if cX&64 != 0 {
		goto ic
	}
	qN = 28
id:
	qO = t + qN
ie:
	CU = *(*int32)(unsafe.Add(a, uint32(qO)))
	cY = CU
	goto K
h8:
	CR = *(*int32)(unsafe.Add(a, uint32(t)+28))
	CS = int32(*(*uint16)(unsafe.Add(a, uint32(CR))))
	cY = CS
	goto K
h6:
	if hH == 0 {
		goto ig
	}
	if cX&64 != 0 {
		goto ih
	}
	qM = 28
ii:
	CO = int32(*(*uint8)(unsafe.Add(a, uint32(t+qM))))
	cY = CO
	goto K
h9:
	qL = 20
	goto ia
ig:
	CP = *(*int32)(unsafe.Add(a, uint32(t)+28))
	CQ = int32(*(*uint8)(unsafe.Add(a, uint32(CP))))
	cY = CQ
	goto K
ih:
	qM = 20
	goto ii
ib:
	CT = *(*int32)(unsafe.Add(a, uint32(t)+28))
	qO = CT
	goto ie
ic:
	qN = 20
	goto id
fS:
	CZ = m.Env.PyObject_GetAttr(m, c, qT)
	a = m.M
	hI = CZ
	goto fT
fU:
	qY = m.Env.PyErr_Occurred(m)
	a = m.M
	if qY == 0 {
		goto cQ
	}
	C2 = m.G11
	C3 = *(*int32)(unsafe.Add(a, uint32(C2)))
	C4 = m.Env.PyErr_GivenExceptionMatches(m, qY, C3)
	a = m.M
	if C4 != 0 {
		goto ij
	}
	qZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = qZ
	h = d
	i = qZ
	j = e
	k = bd
	goto a
cQ:
	hK = Fn7969(m, hJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = hK
	if hK == 0 {
		fG = d
		fH = e
		fI = bd
		goto al
	}
	be = hK
	goto fW
ij:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cQ
fX:
	C8 = m.Env.PyObject_GetAttr(m, be, q0)
	a = m.M
	af = C8
	goto fY
fZ:
	hL = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = hL
	bS = *(*int32)(unsafe.Add(a, uint32(af)+8))
	q4 = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < q4 {
		goto ik
	}
	*(*int32)(unsafe.Add(a, uint32(hL))) = q4 + 1
ik:
	q5 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < q5 {
		goto il
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = q5 + 1
il:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = bS
	hM = 2
	hN = b + 504
	q6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < q6 {
		bf = bS
		eR = hM
		eS = hN
		goto aw
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = q7
	if q7 != 0 {
		bf = bS
		eR = hM
		eS = hN
		goto aw
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	bf = bS
	eR = hM
	eS = hN
	goto aw
f0:
	Dj = m.G1
	Dk = *(*int32)(unsafe.Add(a, uint32(Dj)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ag
	hO = 0
	eV = m.Env.PyObject_VectorcallMethod(m, Dk, b+504, int32(-2147483646), hO)
	a = m.M
	if eV == hO {
		G = d
		H = e
		I = bd
		J = hO
		goto b
	}
	rh = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < rh {
		goto H
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = ri
	if ri != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
	goto H
b0:
	rg = 0
	Di = m.Env.PyList_Append(m, ag, bT)
	a = m.M
	if Di < rg {
		G = d
		H = e
		I = bd
		J = rg
		goto b
	}
	goto H
f2:
	ro = 0
	rp = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ro <= rp {
		w8 = rp
		goto f3
	}
	h = d
	i = ro
	j = e
	k = 2144
	goto a
hU:
	rs = m.Env.PyErr_Occurred(m)
	a = m.M
	if rs == 0 {
		goto cR
	}
	Do = m.G11
	Dp = *(*int32)(unsafe.Add(a, uint32(Do)))
	Dq = m.Env.PyErr_GivenExceptionMatches(m, rs, Dp)
	a = m.M
	if Dq != 0 {
		goto im
	}
	rt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = rt
	h = d
	i = rt
	j = e
	k = 2148
	goto a
cR:
	hR = Fn7969(m, hQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = hR
	if hR != 0 {
		bg = hR
		goto hW
	}
	h = d
	i = 0
	j = e
	k = 2148
	goto a
im:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cR
bd:
	h = d
	i = jo
	j = e
	k = 2148
	goto a
hX:
	hS = 0
	rz = m.Env.PyObject_Call(m, bg, ru, hS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = rz
	if rz == hS {
		jo = hS
		goto bd
	}
	goto hZ
bc:
	ry = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = ry
	h = d
	i = ry
	j = e
	k = 2148
	goto a
hY:
	Dv = m.Env.PyErr_Occurred(m)
	a = m.M
	if Dv != 0 {
		goto bc
	}
	Dw = m.G1
	Dx = m.G12
	Dy = *(*int32)(unsafe.Add(a, uint32(Dx)))
	m.Env.PyErr_SetString(m, Dy, Dw+46857)
	a = m.M
	goto bc
h0:
	DD = m.G1
	DE = *(*int32)(unsafe.Add(a, uint32(DD)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = c
	rG = 0
	eX = m.Env.PyObject_VectorcallMethod(m, DE, b+504, int32(-2147483646), rG)
	a = m.M
	if eX == rG {
		jo = rC
		goto bd
	}
	rH = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < rH {
		goto J
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = rI
	if rI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
	goto J
cO:
	rF = 0
	DC = m.Env.PyList_Append(m, c, c2)
	a = m.M
	if DC < rF {
		jo = rF
		goto bd
	}
	goto J
h3:
	DK = m.G1
	DL = *(*int32)(unsafe.Add(a, uint32(DK)+uint32(_consts[81])))
	u = m.T0[rN].(func(*base.Module, int32, int32) int32)(m, d, DL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = u
	if u == 0 {
		h = d
		i = 0
		j = e
		k = 2149
		goto a
	}
	rO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < rO {
		goto cS
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = rP
	if rP != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	bh = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	DM = *(*int32)(unsafe.Add(a, uint32(bh)+92))
	hV = DM
in:
	bi = *(*int32)(unsafe.Add(a, uint32(hV)))
	if bi == 0 {
		goto io
	}
	DN = m.G5
	if bi != DN {
		goto ip
	}
io:
	rQ = *(*int32)(unsafe.Add(a, uint32(hV)+4))
	if rQ != 0 {
		hV = rQ
		goto in
	}
	hW = 0
	eY = hW
	eZ = hW
	e0 = hW
iq:
	rT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = rT
	rU = m.G1
	DP = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[69])))
	hY = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[82])))
	DQ = *(*int32)(unsafe.Add(a, uint32(hY)+12))
	c3 = m.Env.X_PyDict_GetItem_KnownHash(m, DP, hY, DQ)
	a = m.M
	if c3 == rT {
		goto ir
	}
	rV = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < rV {
		goto is
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = rV + 1
is:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = c3
	aM = c3
it:
	DU = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	DV = m.G43
	if DU == DV {
		goto iu
	}
	c4 = aM
	bU = 0
	r1 = -2147483647
	r2 = L
iv:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = bU
	DW = Fn7958(m, c4, r2, r1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = DW
	if bU == 0 {
		goto be
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < r3 {
		goto be
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = r4
	if r4 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
be:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = e3
	r5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < r5 {
		goto cT
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = r6
	if r6 != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
cT:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if ay == 0 {
		ah = e3
		goto c
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	DX = m.G21
	if r7 == DX {
		goto iw
	}
	DY = m.G20
	if r7 != DY {
		goto ix
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if r8 != 2 {
		c5 = r8
		goto cU
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(r9)))
	sa = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < sa {
		sb = r9
		goto iy
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = sa + 1
	DZ = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	sb = DZ
iy:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = e4
	h0 = *(*int32)(unsafe.Add(a, uint32(sb)+4))
	sc = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < sc {
		goto iz
	}
	*(*int32)(unsafe.Add(a, uint32(h0))) = sc + 1
iz:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = h0
	c7 = e4
cV:
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	si = *(*int32)(unsafe.Add(a, uint32(h3)))
	if si <= 1073741823 {
		goto iA
	}
	c8 = b + 492
	c9 = c7
L:
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	sB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < sB {
		goto cW
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = sC
	if sC != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = 0
	Eg = *(*int32)(unsafe.Add(a, uint32(b)+488))
	sD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < sD {
		goto cX
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = sE
	if sE != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	Fn7932(m, e0)
	a = m.M
	Fn7932(m, eY)
	a = m.M
	Fn7932(m, eZ)
	a = m.M
	D = Eg
	aW = c9
iB:
	iN = 0
	Go = Fn8211(m, c, aW)
	a = m.M
	if Go != -1 {
		goto iC
	}
	dF = iN
	dG = 2165
	dH = 0
M:
	wY = 0
	aZ = D
	a0 = c
	ak = dF
	a1 = aW
	bv = dG
	al = dH
	am = wY
	an = wY
	goto j
ip:
	rR = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < rR {
		goto iD
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = rR + 1
iD:
	hX = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	rS = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < rS {
		goto iE
	}
	*(*int32)(unsafe.Add(a, uint32(hX))) = rS + 1
iE:
	DO = m.Env.PyException_GetTraceback(m, bi)
	a = m.M
	eY = bi
	eZ = DO
	e0 = hX
	goto iq
cY:
	Fn8225(m, bh, e0, eY, eZ)
	a = m.M
	jG = w2
	jH = w3
	jI = w4
	jJ = w5
	jK = w6
	jL = w7
	goto bv
cZ:
	w2 = u
	w3 = wZ
	w4 = e
	w5 = w0
	w6 = w1
	w7 = 0
	goto cY
c0:
	wZ = 0
	w0 = 2153
	w1 = C
	goto cZ
c:
	Eh = *(*int32)(unsafe.Add(a, uint32(b)+500))
	Fn7932(m, Eh)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = C
	Fn7932(m, ah)
	a = m.M
	Fn7932(m, C)
	a = m.M
	Ei = *(*int32)(unsafe.Add(a, uint32(b)+496))
	Fn7932(m, Ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = C
	Ej = *(*int32)(unsafe.Add(a, uint32(b)+468))
	Fn7932(m, Ej)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = C
	Ek = *(*int32)(unsafe.Add(a, uint32(b)+464))
	Fn7932(m, Ek)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = C
	Fn7932(m, C)
	a = m.M
	El = *(*int32)(unsafe.Add(a, uint32(b)+460))
	Fn7932(m, El)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = C
	Em = *(*int32)(unsafe.Add(a, uint32(b)+456))
	Fn7932(m, Em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = C
	En = *(*int32)(unsafe.Add(a, uint32(b)+492))
	Fn7932(m, En)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = C
	Eo = *(*int32)(unsafe.Add(a, uint32(b)+488))
	Fn7932(m, Eo)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(bh)+88))
	*(*int32)(unsafe.Add(a, uint32(bh)+88)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = da
	if da == C {
		ia = C
		goto c1
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(da)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = h9
	sF = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < sF {
		goto iF
	}
	*(*int32)(unsafe.Add(a, uint32(h9))) = sF + 1
iF:
	db = *(*int32)(unsafe.Add(a, uint32(da)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = db
	sG = 0
	if db == sG {
		ia = sG
		goto c1
	}
	sH = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < sH {
		goto iG
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = sH + 1
iG:
	ia = db
c1:
	Ep = m.G1
	Eq = *(*int32)(unsafe.Add(a, uint32(Ep)+uint32(_consts[72])))
	dc = Fn7955(m, Eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dc
	if dc == 0 {
		goto c0
	}
	Er = m.G1
	sI = *(*int32)(unsafe.Add(a, uint32(Er)+uint32(_consts[73])))
	Es = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	sJ = *(*int32)(unsafe.Add(a, uint32(Es)+72))
	if sJ == 0 {
		goto iH
	}
	Et = m.T0[sJ].(func(*base.Module, int32, int32) int32)(m, dc, sI)
	a = m.M
	bj = Et
iI:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = bj
	if bj == 0 {
		goto c0
	}
	ib = *(*int32)(unsafe.Add(a, uint32(b)+496))
	sK = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < sK {
		goto c2
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = sL
	if sL != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
c2:
	sM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = sM
	Ev = *(*int32)(unsafe.Add(a, uint32(b)+492))
	Ew = Fn7990(m, Ev, bj)
	a = m.M
	sN = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < sN {
		goto c3
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = sO
	if sO != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
c3:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = e5
	Ex = *(*int32)(unsafe.Add(a, uint32(b)+492))
	Fn7991(m, bh, Ex, da, ia)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = e5
	if Ew != 0 {
		goto iJ
	}
	wZ = sM
	w0 = 2152
	w1 = 0
	goto cZ
ir:
	rW = m.Env.PyErr_Occurred(m)
	a = m.M
	if rW == 0 {
		goto c4
	}
	DR = m.G11
	DS = *(*int32)(unsafe.Add(a, uint32(DR)))
	DT = m.Env.PyErr_GivenExceptionMatches(m, rW, DS)
	a = m.M
	if DT != 0 {
		goto iK
	}
	ah = 0
	goto c
c4:
	hZ = Fn7969(m, hY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = hZ
	if hZ != 0 {
		aM = hZ
		goto it
	}
	ah = 0
	goto c
iK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c4
iu:
	e1 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	rX = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < rX {
		goto iL
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = rX + 1
iL:
	rY = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < rY {
		goto iM
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = rY + 1
iM:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = e2
	rZ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < rZ {
		goto c5
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = r0
	if r0 != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
c5:
	c4 = e2
	bU = e1
	r1 = 2
	r2 = b + 504
	goto iv
c6:
	m.Env.X_Py_Dealloc(m, sz)
	a = m.M
	c8 = sy
	c9 = sA
	goto L
iA:
	sw = si + -1
	*(*int32)(unsafe.Add(a, uint32(h3))) = sw
	sx = b + 492
	if sw != 0 {
		c8 = sx
		c9 = c7
		goto L
	}
	sy = sx
	sz = h3
	sA = c7
	goto c6
ix:
	sj = m.Env.PyObject_GetIter(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = sj
	if sj == 0 {
		ah = e3
		goto c
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	sk = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < sk {
		goto c7
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(h4))) = sl
	if sl != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, h4)
	a = m.M
c7:
	h5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = h5
	sm = *(*int32)(unsafe.Add(a, uint32(b)+496))
	D7 = *(*int32)(unsafe.Add(a, uint32(sm)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(D7)+112))
	az = m.T0[h6].(func(*base.Module, int32) int32)(m, sm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = az
	if az == h5 {
		so = h5
		goto iN
	}
	D8 = *(*int32)(unsafe.Add(a, uint32(b)+496))
	sn = m.T0[h6].(func(*base.Module, int32) int32)(m, D8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = sn
	if sn != 0 {
		goto iO
	}
	so = 1
iN:
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+496))
	sp = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < sp {
		goto c8
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(h7))) = sq
	if sq != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, h7)
	a = m.M
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = 0
	D9 = Fn8220(m)
	a = m.M
	if D9 != 0 {
		ah = az
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = so
	sr = m.G1
	if az != 0 {
		goto iP
	}
	ss = 24710
iQ:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = sr + ss
	Ea = m.G25
	Eb = *(*int32)(unsafe.Add(a, uint32(Ea)))
	Ec = m.Env.PyErr_Format(m, Eb, sr+49421, b+288)
	a = m.M
	ah = az
	goto c
iR:
	c6 = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = c6
	sg = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < sg {
		goto iS
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = sg + 1
iS:
	h2 = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = h2
	sh = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < sh {
		c7 = c6
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(h2))) = sh + 1
	c7 = c6
	goto cV
cU:
	if c5 < 3 {
		goto iT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 2
	D0 = m.G1
	D1 = m.G25
	D2 = *(*int32)(unsafe.Add(a, uint32(D1)))
	D3 = m.Env.PyErr_Format(m, D2, D0+98363, b+256)
	a = m.M
	ah = e3
	goto c
iw:
	sd = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if sd == 2 {
		goto iR
	}
	c5 = sd
	goto cU
iT:
	h1 = 0
	if c5 < h1 {
		ah = h1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = c5
	se = m.G1
	if c5 == 1 {
		goto iU
	}
	sf = 24710
iV:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = se + sf
	D4 = m.G25
	D5 = *(*int32)(unsafe.Add(a, uint32(D4)))
	D6 = m.Env.PyErr_Format(m, D5, se+49421, b+272)
	a = m.M
	ah = h1
	goto c
iU:
	sf = 98896
	goto iV
iO:
	Ed = *(*int32)(unsafe.Add(a, uint32(b)+496))
	Ee = m.T0[h6].(func(*base.Module, int32) int32)(m, Ed)
	a = m.M
	Ef = Fn8223(m, Ee, 2)
	a = m.M
	if Ef < 0 {
		ah = az
		goto c
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+496))
	st = *(*int32)(unsafe.Add(a, uint32(h8)))
	if st <= 1073741823 {
		goto iW
	}
	c8 = b + 496
	c9 = az
	goto L
iP:
	ss = 98896
	goto iQ
iW:
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(h8))) = su
	sv = b + 496
	if su == 0 {
		sy = sv
		sz = h8
		sA = az
		goto c6
	}
	c8 = sv
	c9 = az
	goto L
iH:
	Eu = m.Env.PyObject_GetAttr(m, dc, sI)
	a = m.M
	bj = Eu
	goto iI
iJ:
	ic = m.G1
	Fn7966(m, ic+71162, 2152, ic+1698)
	a = m.M
	Fn8126(m, bh, b+484, b+488, b+492)
	a = m.M
	bk = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn8229(m, bk, b+472, b+476, b+480)
	a = m.M
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dd
	Ey = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[94])))
	aN = Fn7955(m, Ey)
	a = m.M
	if aN == dd {
		dj = dd
		dk = dd
		dl = dd
		goto N
	}
	Ez = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	EA = m.G43
	if Ez == EA {
		goto iX
	}
	e6 = -2147483647
	bl = aN
	e7 = L
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = u
	EB = *(*int32)(unsafe.Add(a, uint32(b)+496))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = EB
	v = Fn7958(m, bl, e7, e6)
	a = m.M
	EC = *(*int32)(unsafe.Add(a, uint32(b)+496))
	Fn7932(m, EC)
	a = m.M
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = e8
	sT = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < sT {
		goto c9
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = sU
	if sU != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
c9:
	if v != 0 {
		goto iY
	}
	sV = 0
	dj = sV
	dk = sV
	dl = e8
N:
	Fn7932(m, dj)
	a = m.M
	EY = *(*int32)(unsafe.Add(a, uint32(b)+496))
	Fn7932(m, EY)
	a = m.M
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = aP
	Fn7932(m, dk)
	a = m.M
	Fn7932(m, dl)
	a = m.M
	Fn7932(m, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = aP
	Fn7932(m, aP)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(bk)+88))
	*(*int32)(unsafe.Add(a, uint32(bk)+88)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fc
	if fc != 0 {
		goto iZ
	}
	tu = 0
	dm = tu
	fd = tu
bg:
	EZ = m.G1
	E0 = *(*int32)(unsafe.Add(a, uint32(EZ)+uint32(_consts[72])))
	aQ = Fn7955(m, E0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = aQ
	tx = 0
	if aQ == tx {
		goto da
	}
	E1 = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(E1)+uint32(_consts[73])))
	E2 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	tz = *(*int32)(unsafe.Add(a, uint32(E2)+72))
	if tz == 0 {
		goto i0
	}
	E3 = m.T0[tz].(func(*base.Module, int32, int32) int32)(m, aQ, ty)
	a = m.M
	bm = E3
i1:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = bm
	if bm == 0 {
		goto da
	}
	tA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < tA {
		goto db
	}
	tB = tA + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = tB
	if tB != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
db:
	tC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = tC
	E5 = Fn7990(m, dm, bm)
	a = m.M
	tD = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < tD {
		goto dc
	}
	tE = tD + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = tE
	if tE != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
dc:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = fe
	E6 = *(*int32)(unsafe.Add(a, uint32(b)+496))
	Fn7991(m, bk, dm, E6, fd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fe
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = fe
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fe
	if E5 != 0 {
		goto i2
	}
	u8 = tC
	u9 = 2155
	va = 0
i3:
	vb = u
	vc = u8
	vd = e
	ve = u9
	vf = va
	vg = 0
i4:
	Gi = *(*int32)(unsafe.Add(a, uint32(b)+472))
	Gj = *(*int32)(unsafe.Add(a, uint32(b)+476))
	Gk = *(*int32)(unsafe.Add(a, uint32(b)+480))
	Fn8225(m, bk, Gi, Gj, Gk)
	a = m.M
	w2 = vb
	w3 = vc
	w4 = vd
	w5 = ve
	w6 = vf
	w7 = vg
	goto cY
dd:
	Gl = *(*int32)(unsafe.Add(a, uint32(b)+484))
	Fn7932(m, Gl)
	a = m.M
	iM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = iM
	Gm = *(*int32)(unsafe.Add(a, uint32(b)+488))
	Fn7932(m, Gm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = iM
	Gn = *(*int32)(unsafe.Add(a, uint32(b)+492))
	Fn7932(m, Gn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = iM
	Fn8225(m, bh, e0, eY, eZ)
	a = m.M
	D = vh
	aW = vi
	goto iB
iX:
	id = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = id
	bV = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	sP = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < sP {
		goto i5
	}
	*(*int32)(unsafe.Add(a, uint32(id))) = sP + 1
i5:
	sQ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < sQ {
		goto i6
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = sQ + 1
i6:
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = bV
	ie = 2
	ig = b + 504
	sR = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < sR {
		e6 = ie
		bl = bV
		e7 = ig
		goto bf
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = sS
	if sS != 0 {
		e6 = ie
		bl = bV
		e7 = ig
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	e6 = ie
	bl = bV
	e7 = ig
	goto bf
iY:
	sW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ED = m.G21
	if sW == ED {
		goto i7
	}
	EE = m.G20
	if sW != EE {
		goto i8
	}
	sX = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if sX != 2 {
		de = sX
		goto de
	}
	sY = *(*int32)(unsafe.Add(a, uint32(v)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(sY)))
	sZ = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < sZ {
		s0 = sY
		goto i9
	}
	*(*int32)(unsafe.Add(a, uint32(e9))) = sZ + 1
	EF = *(*int32)(unsafe.Add(a, uint32(v)+12))
	s0 = EF
i9:
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = e9
	ih = *(*int32)(unsafe.Add(a, uint32(s0)+4))
	s1 = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < s1 {
		goto ja
	}
	*(*int32)(unsafe.Add(a, uint32(ih))) = s1 + 1
ja:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ih
	dg = e9
df:
	s7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if s7 <= 1073741823 {
		goto jb
	}
	dh = b + 500
	di = dg
O:
	*(*int32)(unsafe.Add(a, uint32(dh))) = 0
	tq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < tq {
		goto dg
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = tr
	if tr != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = 0
	EU = *(*int32)(unsafe.Add(a, uint32(b)+496))
	ts = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ts {
		goto dh
	}
	tt = ts + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = tt
	if tt != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
dh:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fa
	EV = *(*int32)(unsafe.Add(a, uint32(b)+472))
	Fn7932(m, EV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = fa
	EW = *(*int32)(unsafe.Add(a, uint32(b)+476))
	Fn7932(m, EW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = fa
	EX = *(*int32)(unsafe.Add(a, uint32(b)+480))
	Fn7932(m, EX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = fa
	vh = EU
	vi = di
	goto dd
P:
	dj = v
	dk = 0
	dl = fb
	goto N
di:
	m.Env.X_Py_Dealloc(m, tn)
	a = m.M
	dh = to
	di = tp
	goto O
jb:
	tl = s7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = tl
	tm = b + 500
	if tl != 0 {
		dh = tm
		di = dg
		goto O
	}
	tn = v
	to = tm
	tp = dg
	goto di
i8:
	R = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if R == 0 {
		fb = e8
		goto P
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < s8 {
		goto dj
	}
	s9 = s8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = s9
	if s9 != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
dj:
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = ik
	EN = *(*int32)(unsafe.Add(a, uint32(R)+4))
	il = *(*int32)(unsafe.Add(a, uint32(EN)+112))
	aO = m.T0[il].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = aO
	if aO == ik {
		tb = ik
		goto jc
	}
	ta = m.T0[il].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ta
	if ta != 0 {
		goto jd
	}
	tb = 1
jc:
	tc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < tc {
		goto dk
	}
	td = tc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = td
	if td != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
dk:
	te = 0
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = te
	EO = Fn8220(m)
	a = m.M
	if EO != 0 {
		goto je
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = tb
	tf = m.G1
	if aO != 0 {
		goto jf
	}
	tg = 24710
jg:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = tf + tg
	EP = m.G25
	EQ = *(*int32)(unsafe.Add(a, uint32(EP)))
	ER = m.Env.PyErr_Format(m, EQ, tf+49421, b+240)
	a = m.M
je:
	dj = 0
	dk = te
	dl = aO
	goto N
jh:
	df = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = df
	s5 = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < s5 {
		goto ji
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = s5 + 1
ji:
	ij = *(*int32)(unsafe.Add(a, uint32(v)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ij
	s6 = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < s6 {
		dg = df
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(ij))) = s6 + 1
	dg = df
	goto df
de:
	if de < 3 {
		goto jj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 2
	EG = m.G1
	EH = m.G25
	EI = *(*int32)(unsafe.Add(a, uint32(EH)))
	EJ = m.Env.PyErr_Format(m, EI, EG+98363, b+208)
	a = m.M
	fb = e8
	goto P
i7:
	s2 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if s2 == 2 {
		goto jh
	}
	de = s2
	goto de
jj:
	ii = 0
	if de < ii {
		fb = ii
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = de
	s3 = m.G1
	if de == 1 {
		goto jk
	}
	s4 = 24710
jl:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = s3 + s4
	EK = m.G25
	EL = *(*int32)(unsafe.Add(a, uint32(EK)))
	EM = m.Env.PyErr_Format(m, EL, s3+49421, b+224)
	a = m.M
	fb = ii
	goto P
jk:
	s4 = 98896
	goto jl
jd:
	th = 0
	ES = m.T0[il].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	ET = Fn8223(m, ES, 2)
	a = m.M
	if ET < th {
		dj = th
		dk = R
		dl = aO
		goto N
	}
	ti = *(*int32)(unsafe.Add(a, uint32(R)))
	if ti <= 1073741823 {
		goto jm
	}
	dh = b + 468
	di = aO
	goto O
jf:
	tg = 98896
	goto jg
jm:
	tj = ti + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = tj
	tk = b + 468
	if tj == 0 {
		tn = R
		to = tk
		tp = aO
		goto di
	}
	dh = tk
	di = aO
	goto O
iZ:
	bW = *(*int32)(unsafe.Add(a, uint32(fc)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = bW
	tv = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < tv {
		goto jn
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = tv + 1
jn:
	bX = *(*int32)(unsafe.Add(a, uint32(fc)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = bX
	if bX == 0 {
		dm = bW
		fd = 0
		goto bg
	}
	tw = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < tw {
		dm = bW
		fd = bX
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = tw + 1
	dm = bW
	fd = bX
	goto bg
da:
	u8 = 0
	u9 = 2156
	va = tx
	goto i3
i0:
	E4 = m.Env.PyObject_GetAttr(m, aQ, ty)
	a = m.M
	bm = E4
	goto i1
i2:
	im = m.G1
	Fn7966(m, im+71162, 2155, im+1698)
	a = m.M
	Fn8126(m, bk, b+464, b+496, b+500)
	a = m.M
	bY = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn8229(m, bY, b+452, b+448, b+444)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = 0
	E7 = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[95])))
	aR = Fn7955(m, E7)
	a = m.M
	if aR != 0 {
		goto jo
	}
	b1 = 0
w:
	iA = b1
	iB = 0
dl:
	fn = u
	iC = e
	iD = iA
	iE = iB
	fo = 2158
dm:
	Fn7932(m, iE)
	a = m.M
	FP = *(*int32)(unsafe.Add(a, uint32(b)+468))
	Fn7932(m, FP)
	a = m.M
	Fn7932(m, iD)
	a = m.M
	FQ = *(*int32)(unsafe.Add(a, uint32(b)+460))
	Fn7932(m, FQ)
	a = m.M
	FR = *(*int32)(unsafe.Add(a, uint32(b)+456))
	Fn7932(m, FR)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(bY)+88))
	iF = 0
	*(*int32)(unsafe.Add(a, uint32(bY)+88)) = iF
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = iF
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = iF
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = ds
	if ds != 0 {
		goto jp
	}
	ux = 0
	dt = ux
	fp = ux
bh:
	iG = 0
	uA = 2161
	FS = m.G1
	FT = *(*int32)(unsafe.Add(a, uint32(FS)+uint32(_consts[72])))
	aT = Fn7955(m, FT)
	a = m.M
	if aT == iG {
		u3 = iG
		u4 = uA
		goto dn
	}
	FU = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(FU)+uint32(_consts[73])))
	FV = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	uC = *(*int32)(unsafe.Add(a, uint32(FV)+72))
	if uC == 0 {
		goto jq
	}
	FW = m.T0[uC].(func(*base.Module, int32, int32) int32)(m, aT, uB)
	a = m.M
	b4 = FW
jr:
	if b4 != 0 {
		goto js
	}
	b5 = iG
	b6 = uA
	b7 = 0
	b8 = aT
x:
	Gf = *(*int32)(unsafe.Add(a, uint32(b)+452))
	Gg = *(*int32)(unsafe.Add(a, uint32(b)+448))
	Gh = *(*int32)(unsafe.Add(a, uint32(b)+444))
	Fn8225(m, bY, Gf, Gg, Gh)
	a = m.M
	vb = fn
	vc = b5
	vd = iC
	ve = b6
	vf = b7
	vg = b8
	goto i4
jo:
	E8 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	E9 = m.G43
	if E8 == E9 {
		goto jt
	}
	bn = aR
	ff = -2147483647
	dp = 0
	fg = L
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = dp
	w = Fn7958(m, bn, fg, ff)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = w
	Fn7932(m, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = 0
	tJ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < tJ {
		goto do
	}
	tK = tJ + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = tK
	if tK != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
do:
	fh = 0
	if w == fh {
		b1 = fh
		goto w
	}
	tL = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Fa = m.G21
	if tL == Fa {
		goto ju
	}
	Fb = m.G20
	if tL != Fb {
		goto jv
	}
	tM = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if tM != 2 {
		dq = tM
		goto dp
	}
	tN = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ip = *(*int32)(unsafe.Add(a, uint32(tN)))
	tO = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < tO {
		tP = tN
		goto jw
	}
	*(*int32)(unsafe.Add(a, uint32(ip))) = tO + 1
	Fc = *(*int32)(unsafe.Add(a, uint32(w)+12))
	tP = Fc
jw:
	iq = *(*int32)(unsafe.Add(a, uint32(tP)+4))
	tQ = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < tQ {
		goto jx
	}
	*(*int32)(unsafe.Add(a, uint32(iq))) = tQ + 1
jx:
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = iq
	it = ip
dq:
	tW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < tW {
		goto dr
	}
	tX = tW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = tX
	if tX != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 0
	bZ = it
bj:
	t6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t6 {
		goto ds
	}
	t7 = t6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t7
	if t7 != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ds:
	ix = *(*int32)(unsafe.Add(a, uint32(b)+468))
	t8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < t8 {
		goto dt
	}
	t9 = t8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = t9
	if t9 != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
dt:
	ua = 0
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = ua
	Fo = m.G1
	ub = *(*int32)(unsafe.Add(a, uint32(Fo)+uint32(_consts[84])))
	Fp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uc = *(*int32)(unsafe.Add(a, uint32(Fp)+72))
	if uc == ua {
		goto jy
	}
	Fq = m.T0[uc].(func(*base.Module, int32, int32) int32)(m, c, ub)
	a = m.M
	bp = Fq
jz:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = bp
	fj = 0
	ud = 2159
	if bp == fj {
		fm = fj
		goto Q
	}
	Fs = m.G1
	Ft = *(*int32)(unsafe.Add(a, uint32(Fs)+uint32(_consts[72])))
	aS = Fn7955(m, Ft)
	a = m.M
	if aS == 0 {
		fm = fj
		goto Q
	}
	Fu = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(Fu)+uint32(_consts[90])))
	Fv = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	uf = *(*int32)(unsafe.Add(a, uint32(Fv)+72))
	if uf == 0 {
		goto jA
	}
	Fw = m.T0[uf].(func(*base.Module, int32, int32) int32)(m, aS, ue)
	a = m.M
	ai = Fw
jB:
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = ai
	if ai != 0 {
		goto jC
	}
	fn = ix
	iC = bZ
	iD = fj
	iE = aS
	fo = ud
	goto dm
jt:
	dn = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	do = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	tF = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < tF {
		goto jD
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = tF + 1
jD:
	tG = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < tG {
		goto jE
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = tG + 1
jE:
	in = 2
	io = b + 504
	tH = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < tH {
		bn = dn
		ff = in
		dp = do
		fg = io
		goto bi
	}
	tI = tH + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = tI
	if tI != 0 {
		bn = dn
		ff = in
		dp = do
		fg = io
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	bn = dn
	ff = in
	dp = do
	fg = io
	goto bi
du:
	iA = bo
	iB = uw
	goto dl
Q:
	fn = ix
	iC = bZ
	iD = fm
	iE = 0
	fo = ud
	goto dm
jF:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = t1
	uu = m.G1
	if bo != 0 {
		goto jG
	}
	uv = 24710
jH:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = uu + uv
	FM = m.G25
	FN = *(*int32)(unsafe.Add(a, uint32(FM)))
	FO = m.Env.PyErr_Format(m, FN, uu+49421, b+192)
	a = m.M
	iA = bo
	iB = iw
	goto dl
jv:
	S = m.Env.PyObject_GetIter(m, w)
	a = m.M
	if S == 0 {
		b1 = fh
		goto w
	}
	tY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < tY {
		goto dv
	}
	tZ = tY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = tZ
	if tZ != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
dv:
	iu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = iu
	Fk = *(*int32)(unsafe.Add(a, uint32(S)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(Fk)+112))
	bo = m.T0[iv].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	if bo == iu {
		t1 = iu
		goto jI
	}
	t0 = m.T0[iv].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = t0
	if t0 != 0 {
		goto jJ
	}
	t1 = 1
jI:
	t2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < t2 {
		goto dw
	}
	t3 = t2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = t3
	if t3 != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
dw:
	iw = 0
	Fl = Fn8220(m)
	a = m.M
	if Fl == iw {
		goto jF
	}
	uw = iw
	goto du
jK:
	fi = *(*int32)(unsafe.Add(a, uint32(w)+16))
	tU = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < tU {
		goto jL
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = tU + 1
jL:
	is = *(*int32)(unsafe.Add(a, uint32(w)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = is
	tV = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < tV {
		it = fi
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(is))) = tV + 1
	it = fi
	goto dq
dp:
	if dq < 3 {
		goto jM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 2
	Fd = m.G1
	Fe = m.G25
	Ff = *(*int32)(unsafe.Add(a, uint32(Fe)))
	Fg = m.Env.PyErr_Format(m, Ff, Fd+98363, b+160)
	a = m.M
	b1 = fh
	goto w
ju:
	tR = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if tR == 2 {
		goto jK
	}
	dq = tR
	goto dp
jM:
	ir = 0
	if dq < ir {
		b1 = ir
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dq
	tS = m.G1
	if dq == 1 {
		goto jN
	}
	tT = 24710
jO:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = tS + tT
	Fh = m.G25
	Fi = *(*int32)(unsafe.Add(a, uint32(Fh)))
	Fj = m.Env.PyErr_Format(m, Fi, tS+49421, b+176)
	a = m.M
	b1 = ir
	goto w
jN:
	tT = 98896
	goto jO
jJ:
	Fm = m.T0[iv].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	Fn = Fn8223(m, Fm, 2)
	a = m.M
	if Fn < 0 {
		uw = S
		goto du
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < t4 {
		bZ = bo
		goto bj
	}
	t5 = t4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = t5
	if t5 != 0 {
		bZ = bo
		goto bj
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	bZ = bo
	goto bj
jy:
	Fr = m.Env.PyObject_GetAttr(m, c, ub)
	a = m.M
	bp = Fr
	goto jz
jA:
	Fx = m.Env.PyObject_GetAttr(m, aS, ue)
	a = m.M
	ai = Fx
	goto jB
jC:
	ug = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ug {
		goto dx
	}
	uh = ug + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = uh
	if uh != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
dx:
	Fy = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	Fz = m.G43
	if Fy == Fz {
		goto jP
	}
	dr = ai
	iz = 0
	um = -2147483647
	un = L
jQ:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = iz
	FA = m.G1
	FB = *(*int32)(unsafe.Add(a, uint32(FA)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = FB
	b0 = Fn7958(m, dr, un, um)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = b0
	Fn7932(m, iz)
	a = m.M
	uo = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < uo {
		goto dy
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = up
	if up != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
dy:
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = fl
	if b0 == fl {
		fm = fl
		goto Q
	}
	FC = Fn8211(m, bp, b0)
	a = m.M
	if FC == -1 {
		fm = fl
		goto Q
	}
	uq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < uq {
		goto dz
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ur
	if ur != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 0
	us = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < us {
		goto dA
	}
	ut = us + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = ut
	if ut != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
dA:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = bq
	FD = *(*int32)(unsafe.Add(a, uint32(b)+452))
	Fn7932(m, FD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = bq
	FE = *(*int32)(unsafe.Add(a, uint32(b)+448))
	Fn7932(m, FE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = bq
	FF = *(*int32)(unsafe.Add(a, uint32(b)+444))
	Fn7932(m, FF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = bq
	FG = *(*int32)(unsafe.Add(a, uint32(b)+464))
	Fn7932(m, FG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = bq
	FH = *(*int32)(unsafe.Add(a, uint32(b)+496))
	Fn7932(m, FH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = bq
	FI = *(*int32)(unsafe.Add(a, uint32(b)+500))
	Fn7932(m, FI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = bq
	FJ = *(*int32)(unsafe.Add(a, uint32(b)+472))
	FK = *(*int32)(unsafe.Add(a, uint32(b)+476))
	FL = *(*int32)(unsafe.Add(a, uint32(b)+480))
	Fn8225(m, bk, FJ, FK, FL)
	a = m.M
	vh = ix
	vi = bZ
	goto dd
jP:
	fk = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	iy = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	ui = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < ui {
		goto jR
	}
	*(*int32)(unsafe.Add(a, uint32(iy))) = ui + 1
jR:
	uj = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < uj {
		goto jS
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = uj + 1
jS:
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = fk
	uk = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < uk {
		goto dB
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ul
	if ul != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
dB:
	dr = fk
	iz = iy
	um = 2
	un = b + 504
	goto jQ
jG:
	uv = 98896
	goto jH
jp:
	b2 = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = b2
	uy = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < uy {
		goto jT
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = uy + 1
jT:
	b3 = *(*int32)(unsafe.Add(a, uint32(ds)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = b3
	if b3 == 0 {
		dt = b2
		fp = 0
		goto bh
	}
	uz = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < uz {
		dt = b2
		fp = b3
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = uz + 1
	dt = b2
	fp = b3
	goto bh
dC:
	u7 = 0
	b5 = u7
	b6 = u6
	b7 = u7
	b8 = du
	goto x
dn:
	u5 = 0
	b5 = u3
	b6 = u4
	b7 = u5
	b8 = u5
	goto x
jq:
	FX = m.Env.PyObject_GetAttr(m, aT, uB)
	a = m.M
	b4 = FX
	goto jr
js:
	uD = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < uD {
		goto dD
	}
	uE = uD + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = uE
	if uE != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
dD:
	FY = Fn7990(m, dt, b4)
	a = m.M
	uF = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < uF {
		goto dE
	}
	uG = uF + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = uG
	if uG != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
dE:
	Fn7991(m, bY, dt, ds, fp)
	a = m.M
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = du
	if FY == 0 {
		u6 = fo
		goto dC
	}
	iH = m.G1
	Fn7966(m, iH+71162, fo, iH+1698)
	a = m.M
	Fn8126(m, bY, b+456, b+460, b+468)
	a = m.M
	FZ = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[72])))
	aU = Fn7955(m, FZ)
	a = m.M
	if aU == 0 {
		u6 = 2162
		goto dC
	}
	F0 = m.G1
	uH = *(*int32)(unsafe.Add(a, uint32(F0)+uint32(_consts[73])))
	F1 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	uI = *(*int32)(unsafe.Add(a, uint32(F1)+72))
	if uI == 0 {
		goto jU
	}
	F2 = m.T0[uI].(func(*base.Module, int32, int32) int32)(m, aU, uH)
	a = m.M
	X = F2
jV:
	if X != 0 {
		goto jW
	}
	b5 = 0
	b6 = 2162
	b7 = aU
	b8 = du
	goto x
jU:
	F3 = m.Env.PyObject_GetAttr(m, aU, uH)
	a = m.M
	X = F3
	goto jV
jW:
	uJ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < uJ {
		goto dF
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = uK
	if uK != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
dF:
	F4 = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(F4)+uint32(_consts[97])))
	uL = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < uL {
		goto jX
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = uL + 1
jX:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = fn
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = fq
	iI = 0
	F5 = m.G1
	F6 = *(*int32)(unsafe.Add(a, uint32(F5)+uint32(_consts[78])))
	aV = m.Env.PyObject_VectorcallMethod(m, F6, b+504, int32(-2147483646), iI)
	a = m.M
	Fn7932(m, fq)
	a = m.M
	uM = 2164
	if aV == 0 {
		b5 = X
		b6 = uM
		b7 = 0
		b8 = iI
		goto x
	}
	uN = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	F7 = m.G17
	if uN == F7 {
		goto jY
	}
	F8 = m.G5
	if aV != F8 {
		uO = m.G1
		F9 = *(*int32)(unsafe.Add(a, uint32(uN)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = uO + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = F9
		Ga = m.G10
		Gb = *(*int32)(unsafe.Add(a, uint32(Ga)))
		Gc = m.Env.PyErr_Format(m, Gb, uO+24481, b+80)
		a = m.M
		b5 = X
		b6 = uM
		b7 = aV
		b8 = iI
		goto x
	}
jY:
	Gd = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Ge = m.G43
	if Gd == Ge {
		goto jZ
	}
	dv = X
	uT = -2147483647
	iL = 0
	uU = L
j0:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = iL
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = aV
	dw = Fn7958(m, dv, uU, uT)
	a = m.M
	Fn7932(m, iL)
	a = m.M
	uV = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < uV {
		goto dG
	}
	uW = uV + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = uW
	if uW != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
dG:
	uX = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < uX {
		goto dH
	}
	uY = uX + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = uY
	if uY != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
dH:
	uZ = 0
	if dw == uZ {
		goto bk
	}
	u0 = 0
	Fn8001(m, dw, u0, u0)
	a = m.M
	u1 = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < u1 {
		goto bk
	}
	u2 = u1 + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = u2
	if u2 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
bk:
	u3 = uZ
	u4 = 2162
	goto dn
jZ:
	iJ = *(*int32)(unsafe.Add(a, uint32(X)+8))
	iK = *(*int32)(unsafe.Add(a, uint32(X)+12))
	uP = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < uP {
		goto j1
	}
	*(*int32)(unsafe.Add(a, uint32(iK))) = uP + 1
j1:
	uQ = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < uQ {
		goto j2
	}
	*(*int32)(unsafe.Add(a, uint32(iJ))) = uQ + 1
j2:
	uR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < uR {
		goto dI
	}
	uS = uR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = uS
	if uS != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
dI:
	dv = iJ
	uT = 2
	iL = iK
	uU = b + 504
	goto j0
iC:
	Gp = m.G31
	if D == Gp {
		goto dJ
	}
	Gq = m.G30
	if D == Gq {
		goto dJ
	}
	Gr = m.G5
	if D != Gr {
		goto j3
	}
dJ:
	Gs = m.G31
	vl = base.B2i32(D == Gs)
j4:
	if vl == 0 {
		goto dK
	}
	fr = 0
	x = Fn8133(m, D, fr, fr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = x
	vm = 2166
	if x == fr {
		bt = vm
		bu = fr
		goto h
	}
	Gt = m.G1
	vn = *(*int32)(unsafe.Add(a, uint32(Gt)+uint32(_consts[87])))
	if x != vn {
		goto j5
	}
	b9 = x
	fs = 1
bl:
	vx = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < vx {
		goto dL
	}
	vy = vx + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = vy
	if vy != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
dL:
	vz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = vz
	if fs == vz {
		goto dK
	}
	vA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	vB = *(*int32)(unsafe.Add(a, uint32(vA)+56))
	if vB == 0 {
		goto j6
	}
	vC = *(*int32)(unsafe.Add(a, uint32(vB)+4))
	if vC != 0 {
		goto j7
	}
j6:
	GH = *(*int32)(unsafe.Add(a, uint32(vA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = GH
	GI = m.G1
	GJ = m.G10
	GK = *(*int32)(unsafe.Add(a, uint32(GJ)))
	GL = m.Env.PyErr_Format(m, GK, GI+67404, b+144)
	a = m.M
	iP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = iP
	dF = iP
	dG = 2167
	dH = iP
	goto M
h:
	dF = 0
	dG = bt
	dH = bu
	goto M
j3:
	vj = 0
	vk = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if vj <= vk {
		vl = vk
		goto j4
	}
	bt = 2166
	bu = vj
	goto h
dM:
	G8 = m.G1
	G9 = *(*int32)(unsafe.Add(a, uint32(G8)+uint32(_consts[79])))
	cc = Fn7955(m, G9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = cc
	i0 = 2171
	if cc == 0 {
		aB = iN
		aC = i0
		goto e
	}
	i1 = 0
	Ha = m.G1
	Hb = *(*int32)(unsafe.Add(a, uint32(Ha)+uint32(_consts[88])))
	vX = Fn7965(m, cc, Hb, i1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = vX
	if vX == i1 {
		br = i0
		bs = i1
		goto i
	}
	vY = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < vY {
		goto dN
	}
	vZ = vY + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = vZ
	if vZ != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
dN:
	v0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = v0
	Hc = *(*int32)(unsafe.Add(a, uint32(b)+492))
	Hd = Fn8211(m, c, Hc)
	a = m.M
	if Hd == -1 {
		br = i0
		bs = v0
		goto i
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	v1 = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < v1 {
		goto dO
	}
	v2 = v1 + -1
	*(*int32)(unsafe.Add(a, uint32(i2))) = v2
	if v2 != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	He = m.G31
	if F == He {
		goto dP
	}
	Hf = m.G30
	if F == Hf {
		goto dP
	}
	Hg = m.G5
	if F != Hg {
		goto j8
	}
dP:
	Hh = m.G31
	v5 = base.B2i32(F == Hh)
j9:
	if v5 == 0 {
		goto dQ
	}
	dB = 0
	v6 = Fn8133(m, F, dB, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = v6
	i3 = 2172
	if v6 == dB {
		br = i3
		bs = dB
		goto i
	}
	Hi = m.G1
	Hj = *(*int32)(unsafe.Add(a, uint32(Hi)+uint32(_consts[74])))
	cd = Fn7955(m, Hj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = cd
	if cd == 0 {
		br = i3
		bs = dB
		goto i
	}
	v7 = 0
	Hk = *(*int32)(unsafe.Add(a, uint32(b)+492))
	v8 = m.Env.PySequence_Contains(m, cd, Hk)
	a = m.M
	if v8 < v7 {
		br = i3
		bs = v7
		goto i
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	v9 = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < v9 {
		goto dR
	}
	wa = v9 + -1
	*(*int32)(unsafe.Add(a, uint32(i4))) = wa
	if wa != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, i4)
	a = m.M
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	wb = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < wb {
		goto dS
	}
	wc = wb + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = wc
	if wc != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	if v8 != 1 {
		goto dQ
	}
	i5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = i5
	Hl = m.G1
	Hm = *(*int32)(unsafe.Add(a, uint32(Hl)+uint32(_consts[75])))
	dC = Fn7955(m, Hm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dC
	aA = 2173
	if dC == i5 {
		br = aA
		bs = i5
		goto i
	}
	Hn = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	Ho = m.G43
	if Hn != Ho {
		fx = -2147483647
		fy = L
		goto bm
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	wd = *(*int32)(unsafe.Add(a, uint32(i6)))
	if 1073741823 < wd {
		goto ka
	}
	*(*int32)(unsafe.Add(a, uint32(i6))) = wd + 1
ka:
	we = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < we {
		goto kb
	}
	*(*int32)(unsafe.Add(a, uint32(i7))) = we + 1
kb:
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+496))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = i7
	i9 = 2
	ja = b + 504
	wf = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < wf {
		fx = i9
		fy = ja
		goto bm
	}
	wg = wf + -1
	*(*int32)(unsafe.Add(a, uint32(i8))) = wg
	if wg != 0 {
		fx = i9
		fy = ja
		goto bm
	}
	m.Env.X_Py_Dealloc(m, i8)
	a = m.M
	fx = i9
	fy = ja
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = F
	Hp = *(*int32)(unsafe.Add(a, uint32(b)+492))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = Hp
	Hq = *(*int32)(unsafe.Add(a, uint32(b)+496))
	y = Fn7958(m, Hq, fy, fx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = y
	Hr = *(*int32)(unsafe.Add(a, uint32(b)+492))
	Fn7932(m, Hr)
	a = m.M
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = fz
	jb = *(*int32)(unsafe.Add(a, uint32(b)+496))
	wh = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < wh {
		goto dT
	}
	wi = wh + -1
	*(*int32)(unsafe.Add(a, uint32(jb))) = wi
	if wi != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, jb)
	a = m.M
dT:
	wj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = wj
	if y == wj {
		aB = fz
		aC = aA
		goto e
	}
	wk = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Hs = m.G21
	if wk == Hs {
		goto kc
	}
	Ht = m.G20
	if wk != Ht {
		goto kd
	}
	wl = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if wl != 2 {
		dD = wl
		goto dU
	}
	wm = *(*int32)(unsafe.Add(a, uint32(y)+12))
	jc = *(*int32)(unsafe.Add(a, uint32(wm)))
	wn = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < wn {
		wo = wm
		goto ke
	}
	*(*int32)(unsafe.Add(a, uint32(jc))) = wn + 1
	Hu = *(*int32)(unsafe.Add(a, uint32(y)+12))
	wo = Hu
ke:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(wo)+4))
	wp = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < wp {
		goto kf
	}
	*(*int32)(unsafe.Add(a, uint32(jd))) = wp + 1
kf:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = jd
dV:
	wv = *(*int32)(unsafe.Add(a, uint32(y)))
	if wv <= 1073741823 {
		goto kg
	}
	dE = b + 488
R:
	*(*int32)(unsafe.Add(a, uint32(dE))) = 0
	jl = *(*int32)(unsafe.Add(a, uint32(b)+496))
	wM = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < wM {
		goto dW
	}
	wN = wM + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = wN
	if wN != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = 0
	wO = *(*int32)(unsafe.Add(a, uint32(b)+492))
	wP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < wP {
		goto dX
	}
	wQ = wP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = wQ
	if wQ != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
dX:
	wR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = wR
	HJ = Fn8211(m, c, jl)
	a = m.M
	if HJ != -1 {
		ce = wO
		jm = jl
		goto dY
	}
	h = wO
	i = wR
	j = jl
	k = 2174
	goto a
dK:
	GO = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(GO)+uint32(_consts[84])))
	GP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vH = *(*int32)(unsafe.Add(a, uint32(GP)+72))
	if vH == 0 {
		goto kh
	}
	GQ = m.T0[vH].(func(*base.Module, int32, int32) int32)(m, c, vG)
	a = m.M
	iR = GQ
ki:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = iR
	dz = 2169
	if iR != 0 {
		goto kj
	}
	dF = iN
	dG = dz
	dH = 0
	goto M
j5:
	vo = m.G5
	if x == vo {
		b9 = vo
		fs = 0
		goto bl
	}
	Gu = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Gv = m.G17
	if Gu != Gv {
		goto kk
	}
	Gw = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if Gw != 1 {
		goto kl
	}
	dx = *(*int32)(unsafe.Add(a, uint32(x)+16))
	iO = dx & 32
	vp = int32(uint32(dx)>>2) & 7
	if vp == 1 {
		goto km
	}
	if vp != 2 {
		goto kn
	}
	if iO == 0 {
		goto ko
	}
	if dx&64 != 0 {
		goto kp
	}
	vq = 28
kq:
	Gx = int32(*(*uint16)(unsafe.Add(a, uint32(x+vq))))
	dy = Gx
S:
	if dy == 62 {
		vu = 2
		goto kr
	}
kl:
	vu = 3
kr:
	b9 = x
	fs = base.B2i32(2 == vu)
	goto bl
kk:
	vv = 0
	GF = m.Env.PyObject_RichCompare(m, x, vn, int32(2))
	a = m.M
	vw = Fn8148(m, GF)
	a = m.M
	if vw < vv {
		bt = vm
		bu = vv
		goto h
	}
	GG = *(*int32)(unsafe.Add(a, uint32(b)+492))
	b9 = GG
	fs = vw
	goto bl
kn:
	if iO == 0 {
		goto ks
	}
	if dx&64 != 0 {
		goto kt
	}
	vs = 28
ku:
	vt = x + vs
kv:
	GE = *(*int32)(unsafe.Add(a, uint32(vt)))
	dy = GE
	goto S
ko:
	GB = *(*int32)(unsafe.Add(a, uint32(x)+28))
	GC = int32(*(*uint16)(unsafe.Add(a, uint32(GB))))
	dy = GC
	goto S
km:
	if iO == 0 {
		goto kw
	}
	if dx&64 != 0 {
		goto kx
	}
	vr = 28
ky:
	Gy = int32(*(*uint8)(unsafe.Add(a, uint32(x+vr))))
	dy = Gy
	goto S
kp:
	vq = 20
	goto kq
kw:
	Gz = *(*int32)(unsafe.Add(a, uint32(x)+28))
	GA = int32(*(*uint8)(unsafe.Add(a, uint32(Gz))))
	dy = GA
	goto S
kx:
	vr = 20
	goto ky
ks:
	GD = *(*int32)(unsafe.Add(a, uint32(x)+28))
	vt = GD
	goto kv
kt:
	vs = 20
	goto ku
j7:
	GM = m.G1
	GN = *(*int32)(unsafe.Add(a, uint32(GM)+uint32(_consts[81])))
	iQ = m.T0[vC].(func(*base.Module, int32, int32) int32)(m, D, GN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = iQ
	if iQ == 0 {
		vD = 0
		dF = vD
		dG = 2167
		dH = vD
		goto M
	}
	vE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < vE {
		goto dZ
	}
	vF = vE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = vF
	if vF != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	F = iQ
	goto dM
kh:
	GR = m.Env.PyObject_GetAttr(m, c, vG)
	a = m.M
	iR = GR
	goto ki
kj:
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = ft
	GS = m.G1
	GT = *(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[72])))
	aX = Fn7955(m, GT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = aX
	if aX == ft {
		bt = dz
		bu = ft
		goto h
	}
	GU = m.G1
	vI = *(*int32)(unsafe.Add(a, uint32(GU)+uint32(_consts[85])))
	GV = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	vJ = *(*int32)(unsafe.Add(a, uint32(GV)+72))
	if vJ == 0 {
		goto kz
	}
	GW = m.T0[vJ].(func(*base.Module, int32, int32) int32)(m, aX, vI)
	a = m.M
	iS = GW
kA:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = iS
	if iS == 0 {
		bt = dz
		bu = ft
		goto h
	}
	vK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < vK {
		goto d0
	}
	vL = vK + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = vL
	if vL != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
d0:
	vM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = vM
	iT = *(*int32)(unsafe.Add(a, uint32(b)+496))
	GY = *(*int32)(unsafe.Add(a, uint32(iT)+4))
	GZ = m.G43
	if GY != GZ {
		fu = -2147483647
		dA = vM
		fv = L
		goto bn
	}
	ca = *(*int32)(unsafe.Add(a, uint32(iT)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = ca
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+8))
	vN = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < vN {
		goto kB
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = vN + 1
kB:
	vO = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < vO {
		goto kC
	}
	*(*int32)(unsafe.Add(a, uint32(iU))) = vO + 1
kC:
	iV = *(*int32)(unsafe.Add(a, uint32(b)+496))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = iU
	iW = 2
	iX = b + 504
	vP = *(*int32)(unsafe.Add(a, uint32(iV)))
	if 1073741823 < vP {
		fu = iW
		dA = ca
		fv = iX
		goto bn
	}
	vQ = vP + -1
	*(*int32)(unsafe.Add(a, uint32(iV))) = vQ
	if vQ != 0 {
		fu = iW
		dA = ca
		fv = iX
		goto bn
	}
	m.Env.X_Py_Dealloc(m, iV)
	a = m.M
	fu = iW
	dA = ca
	fv = iX
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = dA
	G2 = m.G1
	G3 = *(*int32)(unsafe.Add(a, uint32(G2)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = G3
	G4 = *(*int32)(unsafe.Add(a, uint32(b)+496))
	cb = Fn7958(m, G4, fv, fu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = cb
	Fn7932(m, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = 0
	iY = *(*int32)(unsafe.Add(a, uint32(b)+496))
	vR = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < vR {
		goto d1
	}
	vS = vR + -1
	*(*int32)(unsafe.Add(a, uint32(iY))) = vS
	if vS != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, iY)
	a = m.M
d1:
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fw
	if cb == fw {
		bt = dz
		bu = fw
		goto h
	}
	G6 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	G7 = Fn8211(m, G6, cb)
	a = m.M
	if G7 == -1 {
		bt = dz
		bu = fw
		goto h
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+492))
	vT = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < vT {
		goto d2
	}
	vU = vT + -1
	*(*int32)(unsafe.Add(a, uint32(iZ))) = vU
	if vU != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	vV = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < vV {
		goto d3
	}
	vW = vV + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = vW
	if vW != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
d3:
	F = D
	goto dM
kz:
	GX = m.Env.PyObject_GetAttr(m, aX, vI)
	a = m.M
	iS = GX
	goto kA
d4:
	wX = 0
	aZ = F
	a0 = c
	ak = wU
	a1 = aW
	bv = wV
	al = wW
	am = wX
	an = wX
	goto j
e:
	wU = aB
	wV = aC
	wW = 0
	goto d4
i:
	wU = 0
	wV = br
	wW = bs
	goto d4
j8:
	v3 = 0
	v4 = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if v3 <= v4 {
		v5 = v4
		goto j9
	}
	aB = v3
	aC = 2172
	goto e
dY:
	fA = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = fA
	if fA != 0 {
		goto kD
	}
	h = ce
	i = 0
	j = jm
	k = 2175
	goto a
dQ:
	ce = F
	jm = aW
	goto dY
d5:
	m.Env.X_Py_Dealloc(m, wK)
	a = m.M
	dE = wL
	goto R
kg:
	wI = wv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = wI
	wJ = b + 488
	if wI != 0 {
		dE = wJ
		goto R
	}
	wK = y
	wL = wJ
	goto d5
kd:
	T = m.Env.PyObject_GetIter(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = T
	if T == 0 {
		aB = fz
		aC = aA
		goto e
	}
	ww = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ww {
		goto d6
	}
	wx = ww + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = wx
	if wx != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
d6:
	jh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = jh
	HC = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ji = *(*int32)(unsafe.Add(a, uint32(HC)+112))
	jj = m.T0[ji].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = jj
	if jj == jh {
		wz = jh
		goto kE
	}
	wy = m.T0[ji].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = wy
	if wy != 0 {
		goto kF
	}
	wz = 1
kE:
	wA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < wA {
		goto d7
	}
	wB = wA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = wB
	if wB != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
d7:
	jk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = jk
	HD = Fn8220(m)
	a = m.M
	if HD != 0 {
		aB = jk
		aC = aA
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = wz
	wC = m.G1
	if jj != 0 {
		goto kG
	}
	wD = 24710
kH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = wC + wD
	HE = m.G25
	HF = *(*int32)(unsafe.Add(a, uint32(HE)))
	HG = m.Env.PyErr_Format(m, HF, wC+49421, b+128)
	a = m.M
	aB = jk
	aC = aA
	goto e
kI:
	jf = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = jf
	wt = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < wt {
		goto kJ
	}
	*(*int32)(unsafe.Add(a, uint32(jf))) = wt + 1
kJ:
	jg = *(*int32)(unsafe.Add(a, uint32(y)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = jg
	wu = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < wu {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(jg))) = wu + 1
	goto dV
dU:
	if dD < 3 {
		goto kK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	Hv = m.G1
	Hw = m.G25
	Hx = *(*int32)(unsafe.Add(a, uint32(Hw)))
	Hy = m.Env.PyErr_Format(m, Hx, Hv+98363, b+96)
	a = m.M
	aB = fz
	aC = aA
	goto e
kc:
	wq = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if wq == 2 {
		goto kI
	}
	dD = wq
	goto dU
kK:
	je = 0
	if dD < je {
		aB = je
		aC = aA
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dD
	wr = m.G1
	if dD == 1 {
		goto kL
	}
	ws = 24710
kM:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = wr + ws
	Hz = m.G25
	HA = *(*int32)(unsafe.Add(a, uint32(Hz)))
	HB = m.Env.PyErr_Format(m, HA, wr+49421, b+112)
	a = m.M
	aB = je
	aC = aA
	goto e
kL:
	ws = 98896
	goto kM
kF:
	wE = 0
	HH = m.T0[ji].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	HI = Fn8223(m, HH, 2)
	a = m.M
	if HI < wE {
		br = aA
		bs = wE
		goto i
	}
	wF = *(*int32)(unsafe.Add(a, uint32(T)))
	if wF <= 1073741823 {
		goto kN
	}
	dE = b + 484
	goto R
kG:
	wD = 98896
	goto kH
kN:
	wG = wF + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = wG
	wH = b + 484
	if wG == 0 {
		wK = T
		wL = wH
		goto d5
	}
	dE = wH
	goto R
kD:
	wS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < wS {
		goto kO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = wS + 1
kO:
	*(*int32)(unsafe.Add(a, uint32(fA)+16)) = c
	wT = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < wT {
		jn = fA
		goto kP
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = wT + 1
	HK = *(*int32)(unsafe.Add(a, uint32(b)+488))
	jn = HK
kP:
	*(*int32)(unsafe.Add(a, uint32(jn)+20)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	dK = jn
	dL = b
	dM = ce
	dN = c
	dO = jm
	goto br
ay:
	fD = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = fD
	if fD != 0 {
		goto kQ
	}
	h = aY
	i = 0
	j = e
	k = 2147
	goto a
f4:
	xb = m.G5
	if z == xb {
		cf = xb
		fC = 0
		goto az
	}
	HM = *(*int32)(unsafe.Add(a, uint32(z)+4))
	HN = m.G17
	if HM != HN {
		goto kR
	}
	HO = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if HO != 1 {
		goto kS
	}
	dI = *(*int32)(unsafe.Add(a, uint32(z)+16))
	jp = dI & 32
	xc = int32(uint32(dI)>>2) & 7
	if xc == 1 {
		goto kT
	}
	if xc != 2 {
		goto kU
	}
	if jp == 0 {
		goto kV
	}
	if dI&64 != 0 {
		goto kW
	}
	xd = 28
kX:
	HP = int32(*(*uint16)(unsafe.Add(a, uint32(z+xd))))
	dJ = HP
T:
	if dJ == 62 {
		xh = 2
		goto kY
	}
kS:
	xh = 3
kY:
	cf = z
	fC = base.B2i32(2 == xh)
	goto az
kR:
	xi = 0
	HX = m.Env.PyObject_RichCompare(m, z, xa, int32(2))
	a = m.M
	xj = Fn8148(m, HX)
	a = m.M
	if xj < xi {
		G = d
		H = e
		I = w9
		J = xi
		goto b
	}
	HY = *(*int32)(unsafe.Add(a, uint32(b)+492))
	cf = HY
	fC = xj
	goto az
kU:
	if jp == 0 {
		goto kZ
	}
	if dI&64 != 0 {
		goto k0
	}
	xf = 28
k1:
	xg = z + xf
k2:
	HW = *(*int32)(unsafe.Add(a, uint32(xg)))
	dJ = HW
	goto T
kV:
	HT = *(*int32)(unsafe.Add(a, uint32(z)+28))
	HU = int32(*(*uint16)(unsafe.Add(a, uint32(HT))))
	dJ = HU
	goto T
kT:
	if jp == 0 {
		goto k3
	}
	if dI&64 != 0 {
		goto k4
	}
	xe = 28
k5:
	HQ = int32(*(*uint8)(unsafe.Add(a, uint32(z+xe))))
	dJ = HQ
	goto T
kW:
	xd = 20
	goto kX
k3:
	HR = *(*int32)(unsafe.Add(a, uint32(z)+28))
	HS = int32(*(*uint8)(unsafe.Add(a, uint32(HR))))
	dJ = HS
	goto T
k4:
	xe = 20
	goto k5
kZ:
	HV = *(*int32)(unsafe.Add(a, uint32(z)+28))
	xg = HV
	goto k2
k0:
	xf = 20
	goto k1
f6:
	H9 = m.G1
	Ia = *(*int32)(unsafe.Add(a, uint32(H9)+uint32(_consts[81])))
	jw = m.T0[xt].(func(*base.Module, int32, int32) int32)(m, d, Ia)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = jw
	if jw == 0 {
		h = d
		i = 0
		j = e
		k = 2146
		goto a
	}
	xu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < xu {
		goto d8
	}
	xv = xu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = xv
	if xv != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d8:
	aY = jw
	goto ay
kQ:
	xw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < xw {
		goto k6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = xw + 1
k6:
	*(*int32)(unsafe.Add(a, uint32(fD)+16)) = c
	xx = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < xx {
		fE = fD
		goto k7
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = xx + 1
	Ib = *(*int32)(unsafe.Add(a, uint32(b)+488))
	fE = Ib
k7:
	*(*int32)(unsafe.Add(a, uint32(fE)+20)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	if c != 0 {
		dK = fE
		dL = b
		dM = aY
		dN = c
		dO = e
		goto br
	}
	dP = fE
	dQ = b
	a2 = aY
	a3 = e
	goto y
eu:
	If = m.Env.PyObject_GetAttr(m, fF, xz)
	a = m.M
	aj = If
	goto ev
e6:
	xH = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	Ik = m.G17
	if xH == Ik {
		goto k8
	}
	Il = m.G5
	if fJ != Il {
		xI = m.G1
		Im = *(*int32)(unsafe.Add(a, uint32(xH)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = xI + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = Im
		In = m.G10
		Io = *(*int32)(unsafe.Add(a, uint32(In)))
		Ip = m.Env.PyErr_Format(m, Io, xI+24481, b)
		a = m.M
		h = g
		i = jA
		j = f
		k = 2121
		goto a
	}
k8:
	Iq = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	Ir = m.G43
	if Iq == Ir {
		goto k9
	}
	xN = aj
	ci = 0
	xO = b + 508
	xP = -2147483647
la:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ci
	Is = *(*int32)(unsafe.Add(a, uint32(b)+496))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = Is
	It = Fn7958(m, xN, xO, xP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = It
	if ci == 0 {
		goto bo
	}
	xQ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < xQ {
		goto bo
	}
	xR = xQ + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = xR
	if xR != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = 0
	jB = *(*int32)(unsafe.Add(a, uint32(b)+496))
	xS = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < xS {
		goto d9
	}
	xT = xS + -1
	*(*int32)(unsafe.Add(a, uint32(jB))) = xT
	if xT != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, jB)
	a = m.M
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = 0
	jC = *(*int32)(unsafe.Add(a, uint32(b)+488))
	xU = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < xU {
		goto ea
	}
	xV = xU + -1
	*(*int32)(unsafe.Add(a, uint32(jC))) = xV
	if xV != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, jC)
	a = m.M
ea:
	jD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = jD
	xW = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if xW == jD {
		G = g
		H = f
		I = jy
		J = jD
		goto b
	}
	jE = 0
	Fn8001(m, xW, jE, jE)
	a = m.M
	jF = *(*int32)(unsafe.Add(a, uint32(b)+492))
	xX = *(*int32)(unsafe.Add(a, uint32(jF)))
	if 1073741823 < xX {
		goto eb
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, uint32(jF))) = xY
	if xY != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, jF)
	a = m.M
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	h = g
	i = jE
	j = f
	k = jy
	goto a
k9:
	fK = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	xJ = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < xJ {
		goto lb
	}
	*(*int32)(unsafe.Add(a, uint32(fK))) = xJ + 1
lb:
	xK = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < xK {
		goto lc
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = xK + 1
lc:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = fL
	xL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < xL {
		goto ec
	}
	xM = xL + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = xM
	if xM != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ec:
	xN = fL
	ci = fK
	xO = b + 504
	xP = 2
	goto la
}
