//go:build !arm64 && !amd64

package p16

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p15"
	"unsafe"
)

func Fn224(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+633936)
	return b
}
func Fn704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn388(m, MC+93386, si, MC+2351)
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
	d = Fn399(m, gY, sR, sS)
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
	sM = Fn410(m, nb)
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
	tc = Fn399(m, g0, s9, ta)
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
	s4 = Fn410(m, ne)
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
	ik = Fn382(m, Wf)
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
	KR = Fn382(m, Wj)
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
	Fn368(m, c)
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
	tz = Fn546(m, cE, N2, 1)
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
	Fn368(m, d)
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
	Fn368(m, d)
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
	Fn368(m, l0)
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
	g1 = Fn382(m, Ok)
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
	Fn368(m, c)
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
	Fn368(m, e)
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
	t6 = Fn546(m, cF, Oy, nm)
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
	bz = Fn382(m, OA)
	a = m.M
	if bz != 0 {
		goto fD
	}
	qi = 2416
	goto bd
fC:
	OF = m.G1
	OG = *(*int32)(unsafe.Add(a, uint32(OF)+uint32(_consts[19])))
	eX = Fn382(m, OG)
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
	ug = Fn399(m, g3, ud, ue)
	a = m.M
	Fn368(m, np)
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
	kn = Fn538(m, eX, aE, 1)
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
	eZ = Fn382(m, O2)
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
	uw = Fn546(m, cG, OS, nr)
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
	eY = Fn382(m, OU)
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
	bA = Fn382(m, OW)
	a = m.M
	if bA != 0 {
		goto fS
	}
	ap = e
	aq = 2425
	ar = 0
	goto b
fR:
	ko = Fn538(m, eY, aE, 1)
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
	uI = Fn399(m, g6, uF, uG)
	a = m.M
	Fn368(m, nv)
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
	uO = Fn392(m, e, eZ)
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
	Fn368(m, d)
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
	HO = Fn399(m, hS, HM, HN)
	a = m.M
	Fn368(m, pQ)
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
	Fn368(m, e)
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
	Fn368(m, d)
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
	Fn368(m, bG)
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
	Fn368(m, c)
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
	Fn368(m, d)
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
	Fn368(m, c)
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
	hb = Fn547(m, cM, Qe, 1, wj)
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
	g = Fn590(m, cJ, e2, vE)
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
	Fn368(m, e)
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
	cI = Fn611(m, cH, Pm, u3)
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
	e0 = Fn613(m, f, Po)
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
	u9 = Fn392(m, cI, e0)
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
	bB = Fn382(m, Pq)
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
	e1 = Fn382(m, Pw)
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
	vm = Fn399(m, g9, vj, vk)
	a = m.M
	Fn368(m, nA)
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
	vr = Fn538(m, e1, aE, 1)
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
	Fn368(m, d)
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
	bM = Fn589(m, f, PH)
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
	e3 = Fn611(m, cK, PP, vL)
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
	vP = Fn392(m, bM, e3)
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
	v5 = Fn595(m, g, e4)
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
	aL = Fn382(m, P5)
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
	kr = Fn399(m, hc, wq, wr)
	a = m.M
	Fn368(m, nI)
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
	bn = Fn382(m, Qz)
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
	wK = Fn595(m, g, e5)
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
	hd = Fn393(m, aG, QD, 1, wQ)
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
	ku = Fn399(m, he, wV, wW)
	a = m.M
	Fn368(m, nO)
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
	hf = Fn547(m, cN, QU, 1, xa)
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
	Fn368(m, e)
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
	bp = Fn382(m, Q4)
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
	nT = Fn399(m, hg, xp, xq)
	a = m.M
	Fn368(m, nS)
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
	bP = Fn382(m, Ro)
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
	w = Fn399(m, hh, xJ, xK)
	a = m.M
	Fn368(m, nW)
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
	bQ = Fn382(m, RE)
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
	y = Fn399(m, hi, xY, xZ)
	a = m.M
	Fn368(m, n1)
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
	yb = Fn546(m, cP, RZ, 1)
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
	yh = Fn382(m, R6)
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
	hk = Fn625(m, x, I)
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
	S8 = Fn553(m)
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
	zM = 30144
h1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = zL + zM
	S9 = m.G25
	Ta = *(*int32)(unsafe.Add(a, uint32(S9)))
	Tb = m.Env.PyErr_Format(m, Ta, zL+59132, b+32)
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
	bE = Fn382(m, SV)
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
	U = Fn399(m, hl, yo, yn)
	a = m.M
	Fn368(m, oa)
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
	Fn368(m, fb)
	a = m.M
	Fn368(m, fa)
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
	Si = m.Env.PyErr_Format(m, Sh, Sf+122481, b)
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
	yE = 30144
in:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = yD + yE
	Sl = m.G25
	Sm = *(*int32)(unsafe.Add(a, uint32(Sl)))
	Sn = m.Env.PyErr_Format(m, Sm, yD+59132, b+16)
	a = m.M
	So = m.G5
	on = yC
	oo = So
	op = oc
	goto aC
im:
	yE = 122975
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
	Ss = Fn556(m, Sr)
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
	fd = Fn676(m, fc, x)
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
	fe = Fn393(m, fd, SB, 1, y2)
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
	fg = Fn568(m, SG, ff, 5)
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
	og = Fn547(m, I, SP, 3, 1)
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
	zk = Fn382(m, SS)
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
	hs = Fn399(m, hr, zx, zw)
	a = m.M
	Fn368(m, ol)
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
	zM = 122975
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
	Av = Fn598(m, cT, cU)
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
	bR = Fn547(m, cV, Tw, 1, AC)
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
	aN = Fn626(m, bR, fj, AL)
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
	aj = Fn382(m, TC)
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
	cX = Fn590(m, bS, fk, Bf)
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
	hv = Fn394(m, cY, aN, 0)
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
	Bw = Fn399(m, hw, Bu, Bv)
	a = m.M
	Fn368(m, ow)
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
	Fn368(m, j)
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
	aI = Fn382(m, TY)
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
	Fn368(m, E)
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
	Fn368(m, af)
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
	T9 = Fn440(m, BZ, T8)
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
	hy = Fn382(m, Ud)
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
	Fn368(m, j)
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
	fl = Fn382(m, Ul)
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
	bt = Fn536(m, bT, fl)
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
	hz = Fn382(m, Ur)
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
	bu = Fn536(m, bU, fm)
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
	Fn368(m, j)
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
	fm = Fn382(m, Uz)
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
	fn = Fn382(m, UF)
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
	cZ = Fn382(m, UN)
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
	Fn368(m, c)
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
	fp = Fn382(m, UP)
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
	hA = Fn382(m, UR)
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
	kW = Fn382(m, UT)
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
	oH = Fn382(m, UV)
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
	Fn368(m, CW)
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
	bv = Fn536(m, c0, aP)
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
	Fn368(m, c)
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
	aK = Fn382(m, V7)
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
	hO = Fn382(m, VT)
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
	Gh = Fn546(m, c3, Vk, 1)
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
	Go = Fn559(m, d, c4)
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
	bw = Fn572(m, c5, L, Gx)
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
	fK = Fn569(m, VH, c6, 1)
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
	GF = Fn573(m, bw, fK)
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
	fL = Fn569(m, VN, c7, 1)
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
	hN = Fn382(m, VP)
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
	Fn368(m, c)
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
	Fn368(m, c)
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
	hP = Fn382(m, VX)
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
	Fn368(m, c)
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
	lo = Fn569(m, V5, c8, 1)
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
func Fn6788(m *base.Module, l0 int32) int32 {
	a := m.M
	var yy, b, yz, jX, yA, yB, yC, jY, jZ, fN, hr, j0, j1, j2, j3, j4 int32
	var j5, hs, yD, yE, yF, yG, ht, j6, hu, j7, yH, j8, hv, yI, j9, yJ int32
	var ka, kb, kc, kd, ke, kf, kg, hw, J, dJ, kh, ki, hx, yK, yL, cp int32
	var fO, bP, yM, yN, kj, kk, yO, kl, km, hy, dK, yP, yQ, hz, fP, hA int32
	var hB, fQ, fR, hC, hD, fS, hE, yR, yS, kn, ko, fT, yT, fU, kp, kq int32
	var yU, kr, ks, hF, fV, kt, yV, ku, kv, hG, hH, kw, kx, ky, kz, kA int32
	var hI, kB, yW, yX, yY, kC, bQ, yZ, kD, dL, y0, kE, y1, kF, y2, kG int32
	var y3, kH, y4, kI, dM, kJ, kK, kL, kM, y5, y6, hJ, y7, y8, y9, kN int32
	var kO, kP, kQ, kR, kS, kT, za, zb, kU, zc, dN, dO, kV, kW, kX, kY int32
	var kZ, zd, k0, ze, zf, zg, zh, hK, zi, k1, k2, k3, hL, k4, k5, hM int32
	var k6, k7, k8, k9, zj, hN, zk, la, zl, zm, zn, hO, zo, zp, zq, zr int32
	var hP, zs, zt, lb, zu, zv, zw, zx, zy, zz, zA, zB, zC, zD, zE, zF int32
	var zG, zH, zI, zJ, zK, zL, zM, zN, zO, zP, zQ, zR, zS, zT, zU, zV int32
	var zW, zX, zY, K, zZ, hQ, z0, z1, z2, z3, z4, z5, fW, cq, lc, ld int32
	var z6, z7, z8, le, lf, dP, z9, Aa, cr, lg, Ab, Ac, Ad, lh, li, dQ int32
	var Ae, Af, cs, lj, Ag, Ah, Ai, lk, ll, dR, Aj, Ak, lm, ct, fX, Al int32
	var hR, ln, cu, Am, An, Ao, lo, lp, lq, lr, ls, hS, Ap, Aq, hT, Ar int32
	var aH, lt, lu, fY, lv, cv, lw, As, At, Au, lx, ly, cw, lz, Av, Aw int32
	var Ax, lA, lB, lC, lD, cx, Ay, Az, AA, AB, AC, hU, AD, n, dS, lE int32
	var lF, lG, lH, aI, lI, cy, lJ, AE, AF, AG, lK, lL, cz, lM, AH, AI int32
	var AJ, lN, lO, cA, lP, AK, AL, AM, lQ, lR, cB, lS, AN, AO, AP, lT int32
	var lU, cC, lV, AQ, AR, AS, lW, lX, lY, lZ, hV, AT, AU, l1, AV, bR int32
	var l2, AW, l3, cD, l4, AX, AY, AZ, l5, l6, l7, l8, hW, A0, A1, l9 int32
	var A2, bS, ma, A3, mb, cE, mc, A4, A5, A6, md, me, mf, mg, fZ, A7 int32
	var A8, A9, P, hX, mh, mi, cF, mj, cG, mk, Ba, Bb, Bc, ml, mm, cH int32
	var mn, Bd, Be, Bf, mo, mp, cI, mq, Bg, Bh, Bi, mr, ms, mt, mu, Bj int32
	var Bk, bw, Bl, mv, Bm, mw, Bn, Bo, bT, mx, my, mz, hY, Bp, Bq, Br int32
	var mA, mB, mC, mD, Bs, hZ, Bt, bU, Bu, mE, cJ, mF, Bv, Bw, Bx, mG int32
	var mH, mI, mJ, mK, By, Bz, dT, BA, BB, cK, mL, mM, mN, mO, BC, BD int32
	var BE, mP, mQ, mR, BF, BG, dU, BH, BI, cL, mS, mT, mU, mV, BJ, BK int32
	var BL, mW, mX, mY, BM, BN, dV, BO, BP, cM, mZ, m0, f0, m1, BQ, BR int32
	var BS, m2, m3, BT, BU, bV, m4, BV, BW, cN, cO, m5, m6, m7, m8, h0 int32
	var m9, x, na, nb, nc, o, bW, nd, ne, E, nf, ng, BX, l, bX, nh int32
	var BY, BZ, ni, nj, aW, nk, nl, B0, B1, B2, B3, B4, B5, nm, B6, B7 int32
	var nn, no, np, nq, f1, aX, nr, ns, nt, h1, nu, B8, B9, Ca, dW, Cb int32
	var Cc, Cd, Ce, aY, Cf, dX, Cg, Ch, Ci, nv, Cj, Ck, nw, nx, ny, nz int32
	var nA, Cl, Cm, al, Cn, f2, Co, Cp, cP, Cq, f3, Cr, bY, nB, dY, nC int32
	var nD, nE, nF, nG, cQ, nH, nI, nJ, nK, Cs, Ct, Cu, nL, nM, nN, nO int32
	var nP, nQ, nR, nS, nT, nU, am, nV, h2, nW, Cv, Cw, Cx, nX, nY, Cy int32
	var Cz, CA, h3, dZ, CB, CC, CD, CE, bx, CF, d0, f4, nZ, CG, CH, CI int32
	var n0, n1, CJ, CK, bZ, n2, CL, CM, cR, cS, n3, n4, n5, n6, y, n7 int32
	var n8, n9, oa, z, ob, oc, od, L, oe, of, og, CN, h, oh, CO, CP int32
	var oi, oj, Q, ok, ol, CQ, CR, CS, om, on, CT, CU, CV, oo, op, CW int32
	var CX, CY, CZ, C0, C1, oq, C2, C3, or, os, ot, ou, C4, C5, C6, ov int32
	var C7, C8, C9, Da, ow, ox, Db, Dc, Dd, oy, De, Df, Dg, Dh, oz, oA int32
	var Di, Dj, Dk, oB, Dl, Dm, Dn, Do, oC, f5, Dp, Dq, an, Dr, f6, Ds int32
	var Dt, cT, Du, h4, Dv, b0, oD, d1, oE, oF, oG, oH, oI, cU, oJ, oK int32
	var oL, oM, Dw, Dx, Dy, oN, oO, oP, oQ, oR, oS, oT, oU, oV, oW, Dz int32
	var DA, b1, h5, oX, DB, DC, cV, cW, oY, oZ, o0, o1, A, o2, o3, o4 int32
	var o5, i, o6, o7, o8, j, o9, pa, DD, f, pb, pc, DE, DF, pd, pe int32
	var ao, pf, pg, DG, DH, DI, ph, pi, DJ, DK, DL, DM, DN, DO, pj, DP int32
	var DQ, pk, pl, pm, pn, h6, d2, DR, DS, b2, DT, DU, cX, f7, DV, b3 int32
	var po, b4, pp, pq, pr, ps, pt, pu, pv, DW, DX, DY, pw, DZ, D0, px int32
	var py, pz, pA, d3, ap, pB, pC, pD, pE, pF, D1, D2, D3, h7, pG, D4 int32
	var D5, D6, d4, D7, D8, D9, Ea, aZ, Eb, d5, Ec, Ed, Ee, pH, Ef, Eg int32
	var pI, pJ, pK, pL, pM, Eh, Ei, aq, h8, Ej, f8, Ek, El, cY, Em, f9 int32
	var En, b5, pN, d6, pO, pP, pQ, pR, pS, cZ, pT, pU, pV, pW, Eo, Ep int32
	var Eq, ga, pX, pY, pZ, p0, p1, p2, p3, p4, p5, p6, Er, Es, b6, h9 int32
	var p7, Et, Eu, c0, c1, p8, p9, qa, qb, qc, ia, B, qd, qe, qf, k int32
	var qg, qh, qi, aJ, p, qj, qk, ql, qm, qn, qo, qp, Ev, g, qq, Ew int32
	var Ex, qr, qs, R, c2, c3, c4, c5, qt, qu, qv, Ey, Ez, EA, qw, qx int32
	var EB, EC, ED, qy, qz, EE, EF, EG, EH, EI, EJ, qA, EK, EL, qB, qC int32
	var qD, qE, a0, qF, qG, EM, EN, EO, qH, qI, EP, EQ, ER, ib, d7, ES int32
	var ET, EU, EV, a1, EW, d8, EX, EY, EZ, qJ, E0, E1, qK, qL, qM, qN int32
	var by, qO, qP, E2, E3, E4, d9, E5, E6, E7, E8, a2, E9, ea, Fa, Fb int32
	var Fc, qQ, Fd, Fe, qR, qS, qT, qU, Ff, Fg, b7, ic, id, qV, qW, qX int32
	var qY, qZ, q0, ie, Fh, q1, q2, Fi, Fj, Fk, q3, q4, q5, q6, q7, q8 int32
	var q9, ra, S, rb, gb, rc, Fl, Fm, Fn, rd, re, Fo, Fp, Fq, ig, rf int32
	var Fr, Fs, Ft, eb, Fu, Fv, Fw, Fx, bz, Fy, ec, rg, rh, Fz, FA, FB int32
	var ri, rj, C, rk, ed, rl, FC, FD, FE, rm, rn, FF, FG, FH, ro, rp int32
	var FI, FJ, FK, ih, rq, FL, FM, FN, ee, FO, FP, FQ, FR, T, FS, gc int32
	var FT, FU, rr, rs, FV, FW, rt, FX, FY, ef, ru, rv, FZ, F0, F1, rw int32
	var rx, ai, ii, gd, F2, F3, F4, F5, U, ry, rz, F6, F7, F8, rA, rB int32
	var F9, Ga, Gb, rC, rD, Gc, Gd, Ge, ij, rE, Gf, Gg, Gh, eg, Gi, Gj int32
	var Gk, Gl, a3, eh, Gm, rF, rG, rH, rI, rJ, rK, rL, rM, Gn, Go, Gp int32
	var rN, rO, rP, ik, Gq, rQ, Gr, D, a4, rR, rS, Gs, Gt, Gu, rT, rU int32
	var Gv, Gw, Gx, il, ei, Gy, Gz, GA, GB, a5, GC, ej, GD, GE, GF, rV int32
	var GG, GH, rW, rX, rY, rZ, a6, r0, r1, GI, GJ, GK, im, r2, GL, GM int32
	var GN, ek, GO, GP, GQ, GR, a7, GS, el, GT, GU, GV, r3, GW, GX, r4 int32
	var r5, r6, r7, r8, GY, GZ, G4, b8, Ha, r9, sa, Hb, Hc, Hd, sb, sc int32
	var sd, se, sf, He, Hf, em, c6, sg, sh, si, sj, Hg, Hh, Hi, sk, sl int32
	var V, ge, sm, Hj, Hk, Hl, sn, Hm, Hn, Ho, so, Hp, Hq, Hr, en, Hs int32
	var Ht, Hu, Hv, bA, Hw, eo, sp, sq, Hx, Hy, Hz, sr, ss, W, st, gf int32
	var su, HA, HB, HC, sv, sw, HD, HE, HF, in, sx, HG, HH, HI, ep, HJ int32
	var HK, HL, HM, bB, io, HN, eq, sy, sz, HO, HP, HQ, sA, sB, aK, sC int32
	var HR, HS, HT, sD, HU, HV, HW, sE, HX, HY, HZ, er, H0, H1, H2, H3 int32
	var bC, H4, es, sF, sG, H5, H6, H7, sH, sI, X, sJ, gg, sK, H8, H9 int32
	var Ia, sL, sM, Ib, Ic, Id, ip, sN, Ie, If, Ig, et, Ih, Ii, Ij, Ik int32
	var a8, Il, Im, iq, sO, eu, sP, sQ, In, Io, Ip, sR, sS, a9, sT, Iq int32
	var Ir, Is, sU, It, Iu, Iv, ev, Iw, Ix, Iy, Iz, bD, IA, ew, sV, sW int32
	var IB, IC, ID, sX, sY, Y, sZ, gh, s0, IE, IF, IG, s1, s2, IH, II int32
	var IJ, ir, s3, IK, IL, IM, ex, IN, IO, IP, IQ, bE, IR, ey, s4, s5 int32
	var IS, IT, IU, s6, s7, aL, s8, IV, IW, IX, s9, IY, IZ, I0, ta, I1 int32
	var I2, I3, ez, I4, I5, I6, I7, bF, I8, eA, tb, tc, I9, Ja, Jb, td int32
	var te, Jc, Jd, ba, gi, ar, tf, tg, th, Je, Jf, Jg, ti, tj, Jh, Ji int32
	var Jj, is, eB, Jk, Jl, Jm, Jn, b9, Jo, eC, c7, tk, tl, tm, tn, to int32
	var tp, Jp, Jq, Jr, tq, tr, Js, Jt, aM, eD, Z, ts, tt, tu, Ju, Jv int32
	var Jw, tv, tw, Jx, Jy, Jz, tx, ty, JA, JB, JC, it, eE, JD, JE, JF int32
	var JG, ca, JH, eF, c8, tz, tA, tB, tC, tD, tE, JI, JJ, JK, tF, tG int32
	var aa, tH, gj, tI, JL, JM, JN, tJ, tK, JO, JP, JQ, iu, tL, JR, JS int32
	var JT, eG, JU, JV, JW, JX, bb, tM, JY, JZ, iv, tN, eH, tO, tP, J0 int32
	var J1, J2, tQ, tR, J3, J4, aN, ab, tS, tT, gk, tU, J5, J6, J7, tV int32
	var tW, J8, J9, Ka, tX, tY, Kb, Kc, Kd, iw, eI, Ke, Kf, Kg, Kh, cb int32
	var Ki, eJ, c9, tZ, t0, t1, t2, t3, t4, Kj, Kk, Kl, t5, t6, Km, Kn int32
	var cc, aj, t7, t8, Ko, Kp, Kq, t9, ua, Kr, Ks, Kt, ub, uc, Ku, Kv int32
	var Kw, ud, ue, Kx, Ky, Kz, uf, ug, KA, KB, KC, ix, eK, KD, KE, KF int32
	var KG, bG, KH, KI, iy, uh, eL, da, ui, uj, uk, ul, um, un, KJ, KK int32
	var KL, uo, up, ac, uq, gl, ur, KM, KN, KO, us, ut, KP, KQ, KR, iz int32
	var uu, KS, KT, KU, eM, KV, KW, KX, KY, bH, KZ, eN, uv, uw, K0, K1 int32
	var K2, ux, uy, bc, uz, K3, K4, K5, uA, K6, K7, K8, eO, K9, La, Lb int32
	var Lc, bI, Ld, eP, uB, uC, Le, Lf, Lg, uD, uE, ad, uF, gm, uG, Lh int32
	var Li, Lj, uH, uI, Lk, Ll, Lm, iA, uJ, Ln, Lo, Lp, eQ, Lq, Lr, Ls int32
	var Lt, bd, Lu, Lv, iB, uK, eR, uL, uM, Lw, Lx, Ly, uN, uO, N, uP int32
	var uQ, Lz, LA, LB, O, uR, gn, uS, LC, LD, LE, uT, uU, LF, LG, LH int32
	var iC, uV, LI, LJ, LK, eS, LL, LM, LN, LO, be, LP, uW, uX, uY, uZ int32
	var u0, u1, u2, u3, LQ, LR, LS, u4, u5, ae, u6, gp, u7, LT, LU, LV int32
	var u8, u9, LW, LX, LY, iD, va, LZ, L0, L3, eT, L5, L7, Ma, Mb, bf int32
	var Mc, Md, iE, vb, eU, vc, vd, Me, Mf, Mg, ve, vf, af, vg, gq, vh int32
	var Mh, Mi, Mj, vi, vj, Mk, Ml, Mm, iF, vk, Mn, Mo, Mp, eV, Mq, Mr int32
	var Ms, Mt, bJ, Mu, eW, vl, vm, Mv, Mw, Mx, vn, vo, ag, vp, gr, vq int32
	var My, Mz, MA, vr, vs, MB, MC, MD, vt, vu, ME, MF, MG, iG, eX, MH int32
	var MI, MJ, MK, bg, ML, MM, iH, vv, eY, vw, vx, MN, MO, MP, vy, vz int32
	var ah, vA, gs, vB, MQ, MR, MS, vC, vD, MT, MU, MV, iI, vE, MW, MX int32
	var MY, eZ, MZ, M0, M1, M2, bK, M3, e0, vF, vG, M4, M5, M6, vH, vI int32
	var as, iJ, iK, M7, M8, M9, Na, at, vJ, vK, Nb, Nc, Nd, vL, vM, Ne int32
	var Nf, Ng, iL, vN, Nh, Ni, Nj, e1, Nk, Nl, Nm, Nn, bh, No, vO, vP int32
	var vQ, vR, vS, vT, vU, vV, Np, Nq, Nr, vW, vX, db, vY, vZ, Ns, Nt int32
	var Nu, v0, v1, v2, gt, v3, dc, dd, de, iM, iN, iO, aO, aP, aQ, df int32
	var gu, q, r, s, t, gv, cd, ce, cf, cg, v4, dg, dh, di, v5, v6 int32
	var v7, v8, iP, v9, wa, wb, iQ, dj, dk, wc, wd, we, iR, iS, iT, iU int32
	var iV, iW, iX, wf, iY, wg, wh, wi, wj, u, v, w, iZ, gw, i0, aR int32
	var aS, aT, i1, i2, i3, i4, i5, i6, i7, i8, i9, wk, wl, wm, wn, wo int32
	var wp, bi, bj, bk, bl, bm, bn, e2, ja, jb, jc, jd, wq, dl, dm, dn int32
	var do, dp, dq, gx, gy, gz, gA, gB, gC, gD, wr, ws, wt, wu, wv, ww int32
	var wx, wy, wz, wA, wB, wC, wD, wE, wF, wG, wH, wI, wJ, wK, wL, wM int32
	var gE, gF, wN, wO, wP, wQ, je, wR, wS, wT, wU, e3, jf, jg, jh, wV int32
	var e4, e5, wW, wX, wY, wZ, w0, w1, w2, w3, w4, e6, e7, dr, ds, dt int32
	var w5, w6, w7, w8, w9, xa, xb, gG, e8, e9, fa, fb, fc, fd, fe, du int32
	var dv, dw, dx, dy, dz, xc, xd, xe, xf, xg, xh, xi, xj, xk, ji, xl int32
	var xm, xn, xo, xp, xq, xr, xs, xt, xu, xv, xw, xx, xy, xz, xA, xB int32
	var xC, xD, xE, xF, xG, xH, xI, jj, jk, jl, jm, jn, ff, au, av, aw int32
	var F, G, H, I, xJ, fg, fh, fi, fj, fk, fl, gH, aU, aV, xK, bo int32
	var bp, bq, br, gI, gJ, gK, gL, gM, xL, xM, xN, xO, xP, xQ, xR, xS int32
	var xT, xU, xV, xW, xX, xY, dA, dB, dC, dD, dE, dF, dG, dH, dI, xZ int32
	var bs, bt, bu, bL, bM, bN, bO, x0, x1, x2, x3, x4, jo, jp, jq, jr int32
	var js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH int32
	var jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, x5, ax, ay, az, ak, aA int32
	var aB, aC, aD, aE, aF, aG, x6, x7, gN, gO, gP, gQ, gR, gS, gT, gU int32
	var gV, gW, gX, gY, x8, x9, fm, fn, fo, fp, ch, fq, fr, fs, ft, fu int32
	var fv, ya, yb, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, yc, yd, fw int32
	var fx, fy, fz, fA, fB, fC, fD, fE, g9, ha, hb, hc, hd, he, hf, hg int32
	var hh, ye, yf, fF, fG, fH, fI, fJ, fK, fL, fM, hi, hj, hk, hl, hm int32
	var hn, ho, hp, yg, yh, ci, cj, ck, cl, cm, cn, co, yi, yj, yk, yl int32
	var ym, yn, yo, yp, yq, Nv, Nw, Nx, jS, jT, yr, ys, d, c, e, Ny int32
	var yt, Nz, NA, jU, yu, hq, NB, yv, yw, NC, ND, NE, NF, bv, NG, NH int32
	var yx, jV, jW int32
	var NI, NJ, NK, NL, NM, NN, NO int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = yH, Cf, Cn, CF, Dr, Eb, Ej, EW, E9, Fh, Fy, FS, Gm, GC, GS, Ha
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Hw, HN, H4, Il, IA, IR, I8, Jo, JH, JY, Ki, KH, KZ, Ld, Lu, LP
	_, _, _, _, _ = Mc, Mu, ML, M3, No
	yy = m.G0
	b = yy - 256
	m.G0 = b
	yz = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[51])))
	if jX == 0 {
		goto dA
	}
	if jX != l0 {
		goto dB
	}
	jV = 0
	jW = b
aJ:
	m.G0 = jW + 256
	return jV
dA:
	jY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jY {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jY + 1
dC:
	jZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[51]))) = l0
	fN = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[52]))) = fN
	hr = 0
	if fN != 0 {
		goto dD
	}
	d = hr
	c = b
	e = 1
a:
	Ny = m.G1
	yt = *(*int32)(unsafe.Add(a, uint32(Ny)+uint32(_consts[51])))
	if yt == 0 {
		goto dE
	}
	Nz = m.G1
	NA = *(*int32)(unsafe.Add(a, uint32(Nz)+uint32(_consts[52])))
	if d^1|base.B2i32(NA == 0) != 0 {
		hq = yt
		goto dF
	}
	jU = m.G1
	Fn6832(m, jU+25330, e, jU+1435)
	a = m.M
	yu = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[51])))
	if yu == 0 {
		bv = c
		goto n
	}
	hq = yu
dF:
	NB = m.G1
	*(*int32)(unsafe.Add(a, uint32(NB)+uint32(_consts[51]))) = 0
	yv = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < yv {
		bv = c
		goto n
	}
	yw = yv + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = yw
	if yw != 0 {
		bv = c
		goto n
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
	bv = c
n:
	NG = m.G1
	NH = *(*int32)(unsafe.Add(a, uint32(NG)+uint32(_consts[51])))
	if NH != 0 {
		goto dG
	}
	yx = -1
dH:
	jV = yx
	jW = bv
	goto aJ
dB:
	yA = m.G1
	yB = m.G6
	yC = *(*int32)(unsafe.Add(a, uint32(yB)))
	m.Env.PyErr_SetString(m, yC, yA+118567)
	a = m.M
	jV = -1
	jW = b
	goto aJ
dD:
	j0 = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < j0 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(fN))) = j0 + 1
dI:
	j1 = m.G1
	j2 = m.Env.PyImport_AddModuleRef(m, j1+24444)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[53]))) = j2
	if j2 == 0 {
		d = hr
		c = b
		e = 1
		goto a
	}
	j3 = m.G1
	j4 = m.Env.PyImport_AddModuleRef(m, j3+78359)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[54]))) = j4
	if j4 == 0 {
		d = hr
		c = b
		e = 1
		goto a
	}
	j5 = 0
	hs = m.G1
	yD = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[51])))
	yE = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[53])))
	yF = m.Env.PyObject_SetAttrString(m, yD, hs+104043, yE)
	a = m.M
	if !(j5 <= yF) {
		d = j5
		c = b
		e = 1
		goto a
	}
	yG = m.G7
	ht = *(*int32)(unsafe.Add(a, uint32(yG)))
	if ht&-65536 == 51314688 {
		goto dJ
	}
	j6 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(ht) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(ht)>>(uint(j6)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	hu = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hu + 25335
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hu + 60639
	j7 = b + 48
	yH = m.Env.PyOS_snprintf(m, j7, int32(200), hu+90976, b+j6)
	a = m.M
	j8 = 1
	hv = 0
	yI = m.Env.PyErr_WarnEx(m, hv, j7, j8)
	a = m.M
	if yI < hv {
		d = hv
		c = b
		e = j8
		goto a
	}
dJ:
	j9 = 0
	yJ = m.G1
	ka = m.Env.PyTuple_New(m, j9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[55]))) = ka
	if ka == 0 {
		d = j9
		c = b
		e = 1
		goto a
	}
	kb = 0
	kc = m.G1
	kd = m.Env.PyBytes_FromStringAndSize(m, kc+122975, kb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[56]))) = kd
	if kd == 0 {
		d = kb
		c = b
		e = 1
		goto a
	}
	ke = 0
	kf = m.G1
	kg = m.Env.PyUnicode_FromStringAndSize(m, kf+122975, ke)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[57]))) = kg
	if kg == 0 {
		d = ke
		c = b
		e = 1
		goto a
	}
	hw = 0
	J = m.Env.PyBytes_FromStringAndSize(m, hw, int32(3735))
	a = m.M
	if J == hw {
		d = hw
		c = b
		e = 1
		goto a
	}
	dJ = J + 16
	kh = 0
	ki = kh
	hx = kh
dK:
	yK = m.G1
	yL = int32(*(*uint8)(unsafe.Add(a, uint32(yK+393936+hx))))
	cp = ki
	fO = yL | 65280
	bP = hx + 1
dL:
	if fO&1 == 0 {
		goto dM
	}
	yM = m.G1
	yN = int32(*(*uint8)(unsafe.Add(a, uint32(yM+393936+bP))))
	*(*uint8)(unsafe.Add(a, uint32(dJ+cp))) = uint8(yN)
	kj = 1
	fQ = cp + kj
	fR = bP + kj
dN:
	if 3735 <= uint32(fQ) {
		goto dO
	}
	if fO&512 == 0 {
		ki = fQ
		hx = fR
		goto dK
	}
	cp = fQ
	fO = int32(uint32(fO) >> 1)
	bP = fR
	goto dL
dO:
	if fR != 2196 {
		goto dP
	}
	hC = 0
	hD = hC
	fS = hC
	hE = hC
dQ:
	yR = m.G1
	yS = int32(*(*uint8)(unsafe.Add(a, uint32(yR+392864+fS))))
	kn = yS & 127
	ko = 0
	fT = m.Env.PyUnicode_DecodeUTF8(m, dJ+hD, kn, ko)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fT
	if fT == ko {
		fU = fT
		goto aK
	}
	if uint32(hE) < 49 {
		fU = fT
		goto aK
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	yT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	fU = yT
aK:
	if fU != 0 {
		goto dR
	}
	kp = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kp {
		goto aL
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kq
	if kq != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aL:
	d = 0
	c = b
	e = 1
	goto a
dM:
	kk = bP + 2
	yO = m.G1
	kl = yO + 393936 + bP
	km = int32(*(*int8)(unsafe.Add(a, uint32(kl))))
	hy = km & 255
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(kl+1))))
	if km <= -1 {
		goto dS
	}
	hz = kk
	fP = dK
	hA = hy
aM:
	hB = fP + 3
	if hB == 0 {
		goto dT
	}
	base.MemoryCopy(m, dJ+cp, dJ+(cp-(hA+fP))+-3, hB)
dT:
	fQ = hB + cp
	fR = hz
	goto dN
dS:
	if !(base.I32_extend8_s(dK) < 0) {
		hz = kk
		fP = dK & 31
		hA = dK<<2&384 + hy
		goto aM
	}
	yP = m.G1
	yQ = int32(*(*uint8)(unsafe.Add(a, uint32(yP+393936+bP+2))))
	hz = bP + 3
	fP = yQ
	hA = dK<<7&16256 + hy
	goto aM
dP:
	Nv = m.G1
	Nw = m.G6
	Nx = *(*int32)(unsafe.Add(a, uint32(Nw)))
	m.Env.PyErr_SetString(m, Nx, Nv+89267)
	a = m.M
	jS = 0
	jT = 1
	yr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < yr {
		d = jS
		c = b
		e = jT
		goto a
	}
	ys = yr + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ys
	if ys != 0 {
		d = jS
		c = b
		e = jT
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	d = jS
	c = b
	e = jT
	goto a
dU:
	hF = kr
	fV = -112
dV:
	kt = m.G1
	yV = int32(*(*uint8)(unsafe.Add(a, uint32(kt+393824+fV+112))))
	ku = yV & 127
	kv = m.Env.PyBytes_FromStringAndSize(m, dJ+hF, ku)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kt+937076+fV+1524))) = kv
	if kv != 0 {
		goto dW
	}
	hG = 0
	hH = 1
	kw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kw {
		d = hG
		c = b
		e = hH
		goto a
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kx
	if kx != 0 {
		d = hG
		c = b
		e = hH
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	d = hG
	c = b
	e = hH
	goto a
dR:
	yU = m.G1
	*(*int32)(unsafe.Add(a, uint32(yU+937076+fS+464))) = fU
	kr = hD + kn
	ks = hE + 1
	if ks != 237 {
		hD = kr
		fS = fS + 4
		hE = ks
		goto dQ
	}
	goto dU
dX:
	kz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kz {
		goto aN
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kA
	if kA != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aN:
	hI = 464
dY:
	kB = 1
	yW = m.G1
	yX = *(*int32)(unsafe.Add(a, uint32(yW+937076+hI)))
	yY = m.Env.PyObject_Hash(m, yX)
	a = m.M
	if yY == -1 {
		goto dZ
	}
	kC = hI + 4
	if kC != 1524 {
		hI = kC
		goto dY
	}
	bQ = 0
	yZ = m.G1
	kD = m.Env.PyLong_FromLong(m, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[58]))) = kD
	if kD == bQ {
		d = bQ
		c = b
		e = kB
		goto a
	}
	dL = 1
	y0 = m.G1
	kE = m.Env.PyLong_FromLong(m, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y0)+uint32(_consts[59]))) = kE
	if kE == 0 {
		d = bQ
		c = b
		e = dL
		goto a
	}
	y1 = m.G1
	kF = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[60]))) = kF
	if kF == 0 {
		d = bQ
		c = b
		e = dL
		goto a
	}
	y2 = m.G1
	kG = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y2)+uint32(_consts[61]))) = kG
	if kG == 0 {
		d = bQ
		c = b
		e = dL
		goto a
	}
	y3 = m.G1
	kH = m.Env.PyLong_FromLong(m, int32(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y3)+uint32(_consts[62]))) = kH
	if kH == 0 {
		d = bQ
		c = b
		e = dL
		goto a
	}
	y4 = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = y4
	kI = 1
	dM = m.Env.PyTuple_Pack(m, kI, b)
	a = m.M
	if dM == 0 {
		goto d0
	}
	kJ = m.G1
	kK = Fn6789(m, 0, kJ+759600, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[63]))) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < kL {
		hJ = kK
		goto d1
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = kM
	if kM != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
d2:
	y5 = m.G1
	y6 = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[63])))
	hJ = y6
d1:
	if hJ != 0 {
		kN = hJ
		goto aO
	}
d0:
	y7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if y7 == 0 {
		goto d3
	}
	d = 1
	c = b
	e = kI
	goto a
dW:
	ky = fV + 4
	if ky != 0 {
		hF = hF + ku
		fV = ky
		goto dV
	}
	goto dX
b:
	yq = 1
	d = yq
	c = b
	e = yq
	goto a
aP:
	zg = m.Env.PyErr_Occurred(m)
	a = m.M
	if zg != 0 {
		goto b
	}
	zh = m.Env.PyErr_Occurred(m)
	a = m.M
	if zh != 0 {
		goto b
	}
	hK = m.G1
	zi = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[63])))
	k1 = 0
	k2 = Fn6789(m, zi, hK+760272, k1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[64]))) = k2
	if k2 == k1 {
		goto M
	}
	k3 = m.G1
	hL = 0
	k4 = Fn6789(m, hL, k3+760292, hL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[65]))) = k4
	if k4 == hL {
		goto M
	}
	k5 = m.G1
	hM = 0
	k6 = Fn6789(m, hM, k5+760312, hM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[66]))) = k6
	if k6 == hM {
		goto M
	}
	k7 = m.G1
	k8 = 0
	k9 = Fn6789(m, k8, k7+760332, k8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[67]))) = k9
	if k9 != 0 {
		goto d4
	}
M:
	zj = m.Env.PyErr_Occurred(m)
	a = m.M
	if zj != 0 {
		goto b
	}
d4:
	hN = m.G1
	zk = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[63])))
	la = Fn6789(m, zk, hN+761024, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[68]))) = la
	if la != 0 {
		goto d5
	}
	zl = m.Env.PyErr_Occurred(m)
	a = m.M
	if zl != 0 {
		goto b
	}
d5:
	zm = m.G1
	zn = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[69])))
	if zn == 0 {
		goto d6
	}
	hO = m.G1
	zo = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[51])))
	zp = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[70])))
	zq = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[71])))
	zr = m.Env.PyObject_SetAttr(m, zo, zp, zq)
	a = m.M
	if zr < 0 {
		goto b
	}
d6:
	hP = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if hP == 0 {
		goto b
	}
	zs = m.G1
	zt = m.Env.PyDict_GetItemString(m, hP, zs+25335)
	a = m.M
	if zt != 0 {
		goto d7
	}
	lb = m.G1
	zu = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[51])))
	zv = m.Env.PyDict_SetItemString(m, hP, lb+25335, zu)
	a = m.M
	if zv < 0 {
		goto b
	}
d7:
	zw = Fn6790(m)
	a = m.M
	if zw < 0 {
		goto b
	}
	zx = Fn6791(m)
	a = m.M
	if zx < 0 {
		goto b
	}
	zy = Fn6792(m)
	a = m.M
	if zy < 0 {
		goto b
	}
	zz = Fn6793(m)
	a = m.M
	if zz < 0 {
		goto b
	}
	zA = Fn6794(m)
	a = m.M
	if zA < 0 {
		goto b
	}
	zB = Fn6795(m)
	a = m.M
	if zB < 0 {
		goto b
	}
	zC = Fn6796(m)
	a = m.M
	if zC < 0 {
		goto b
	}
	zD = Fn6797(m)
	a = m.M
	if zD < 0 {
		goto b
	}
	zE = Fn6798(m)
	a = m.M
	if zE < 0 {
		goto b
	}
	zF = Fn6799(m)
	a = m.M
	if zF < 0 {
		goto b
	}
	zG = Fn6800(m)
	a = m.M
	if zG < 0 {
		goto b
	}
	zH = Fn6801(m)
	a = m.M
	if zH < 0 {
		goto b
	}
	zI = Fn6802(m)
	a = m.M
	if zI < 0 {
		goto b
	}
	zJ = Fn6803(m)
	a = m.M
	if zJ < 0 {
		goto b
	}
	zK = Fn6804(m)
	a = m.M
	if zK < 0 {
		goto b
	}
	zL = Fn6805(m)
	a = m.M
	if zL < 0 {
		goto b
	}
	zM = Fn6806(m)
	a = m.M
	if zM < 0 {
		goto b
	}
	zN = Fn6807(m)
	a = m.M
	if zN < 0 {
		goto b
	}
	zO = Fn6808(m)
	a = m.M
	if zO < 0 {
		goto b
	}
	zP = Fn6809(m)
	a = m.M
	if zP < 0 {
		goto b
	}
	zQ = Fn6810(m)
	a = m.M
	if zQ < 0 {
		goto b
	}
	zR = Fn6811(m)
	a = m.M
	if zR < 0 {
		goto b
	}
	zS = Fn6812(m)
	a = m.M
	if zS < 0 {
		goto b
	}
	zT = Fn6813(m)
	a = m.M
	if zT < 0 {
		goto b
	}
	zU = Fn6814(m)
	a = m.M
	if zU < 0 {
		goto b
	}
	zV = Fn6815(m)
	a = m.M
	if zV < 0 {
		goto b
	}
	zW = Fn6816(m)
	a = m.M
	if zW < 0 {
		goto b
	}
	zX = Fn6817(m)
	a = m.M
	if zX < 0 {
		goto b
	}
	zY = Fn6818(m)
	a = m.M
	if zY < 0 {
		goto b
	}
	K = 1
	zZ = Fn6819(m)
	a = m.M
	if 0 <= zZ {
		goto d8
	}
	d = K
	c = b
	e = 1
	goto a
dZ:
	d = 0
	c = b
	e = kB
	goto a
aO:
	kO = m.G1
	kP = 0
	kQ = Fn6789(m, kN, kO+759688, kP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[72]))) = kQ
	if kQ == kP {
		goto d9
	}
	kR = m.G1
	kS = 0
	kT = Fn6789(m, kS, kR+759708, kS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[73]))) = kT
	if kT != 0 {
		goto ea
	}
d9:
	za = m.Env.PyErr_Occurred(m)
	a = m.M
	if za != 0 {
		goto b
	}
ea:
	zb = m.Env.PyErr_Occurred(m)
	a = m.M
	if zb != 0 {
		goto b
	}
	kU = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if kU == 0 {
		goto D
	}
	zc = m.G1
	dN = m.Env.PyUnicode_FromStringAndSize(m, zc+112165, int32(9))
	a = m.M
	if dN == 0 {
		goto D
	}
	dO = m.Env.PyObject_GetItem(m, kU, dN)
	a = m.M
	kV = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < kV {
		goto aQ
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = kW
	if kW != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
aQ:
	if dO == 0 {
		goto D
	}
	kX = m.Env.PyObject_IsTrue(m, dO)
	a = m.M
	kY = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < kY {
		goto aR
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = kZ
	if kZ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
aR:
	if kX == -1 {
		goto D
	}
	zd = m.G1
	*(*int32)(unsafe.Add(a, uint32(zd)+uint32(_consts[74]))) = kX
	goto aP
d3:
	y8 = m.G1
	y9 = *(*int32)(unsafe.Add(a, uint32(y8)+uint32(_consts[63])))
	kN = y9
	goto aO
D:
	k0 = 1
	ze = m.G1
	*(*int32)(unsafe.Add(a, uint32(ze)+uint32(_consts[74]))) = k0
	zf = m.Env.PyErr_Occurred(m)
	a = m.M
	if zf == 0 {
		goto aP
	}
	d = 1
	c = b
	e = k0
	goto a
d8:
	hQ = m.G1
	z0 = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[52])))
	z1 = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[75])))
	z2 = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[76])))
	z3 = m.Env.PyDict_SetItem(m, z0, z1, z2)
	a = m.M
	if !(0 <= z3) {
		d = K
		c = b
		e = 3
		goto a
	}
	z4 = m.G1
	z5 = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[77])))
	fW = 0
	cq = Fn6820(m, z5, fW, fW, fW, fW)
	a = m.M
	if cq == 0 {
		d = K
		c = b
		e = 26
		goto a
	}
	lc = 0
	ld = m.G1
	z6 = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[52])))
	z7 = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[77])))
	z8 = m.Env.PyDict_SetItem(m, z6, z7, cq)
	a = m.M
	if lc <= z8 {
		goto eb
	}
	bL = 26
	bM = cq
	bN = lc
	bO = 0
o:
	x0 = bL
	x1 = bM
	x2 = bN
	x3 = bO
	x4 = 0
ec:
	jo = x0
	jp = x1
	jq = x2
	jr = x3
	js = x4
	jt = 0
aS:
	ju = jo
	jv = jp
	jw = jq
	jx = jr
	jy = 0
	jz = js
	jA = jt
aT:
	jB = ju
	jC = jv
	jD = jw
	jE = jx
	jF = jy
	jG = 0
	jH = jz
	jI = jA
aU:
	jJ = jB
	jK = 0
	jL = jC
	jM = jD
	jN = jE
	jO = jF
	jP = jG
	jQ = jH
	jR = jI
aV:
	x5 = 0
	ax = jJ
	ay = x5
	az = jK
	ak = jL
	aA = x5
	aB = jM
	aC = jN
	aD = jO
	aE = jP
	aF = jQ
	aG = jR
j:
	x6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < x6 {
		goto aW
	}
	x7 = x6 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = x7
	if x7 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aW:
	if ay == 0 {
		fm = K
		fn = b
		fo = ax
		fp = az
		ch = aA
		fq = aB
		fr = aC
		fs = aD
		ft = aE
		fu = aF
		fv = aG
		goto N
	}
	gN = K
	gO = b
	gP = ax
	gQ = ay
	gR = az
	gS = aA
	gT = aB
	gU = aC
	gV = aD
	gW = aE
	gX = aF
	gY = aG
ed:
	x8 = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < x8 {
		fm = gN
		fn = gO
		fo = gP
		fp = gR
		ch = gS
		fq = gT
		fr = gU
		fs = gV
		ft = gW
		fu = gX
		fv = gY
		goto N
	}
	x9 = x8 + -1
	*(*int32)(unsafe.Add(a, uint32(gQ))) = x9
	if x9 != 0 {
		fm = gN
		fn = gO
		fo = gP
		fp = gR
		ch = gS
		fq = gT
		fr = gU
		fs = gV
		ft = gW
		fu = gX
		fv = gY
		goto N
	}
	m.Env.X_Py_Dealloc(m, gQ)
	a = m.M
	fm = gN
	fn = gO
	fo = gP
	fp = gR
	ch = gS
	fq = gT
	fr = gU
	fs = gV
	ft = gW
	fu = gX
	fv = gY
N:
	if ch == 0 {
		goto O
	}
	ya = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ya {
		goto O
	}
	yb = ya + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = yb
	if yb != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
O:
	if fp == 0 {
		fw = fm
		fx = fn
		fy = fo
		fz = fq
		fA = fr
		fB = fs
		fC = ft
		fD = fu
		fE = fv
		goto P
	}
	gZ = fm
	g0 = fn
	g1 = fo
	g2 = fp
	g3 = fq
	g4 = fr
	g5 = fs
	g6 = ft
	g7 = fu
	g8 = fv
ee:
	yc = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < yc {
		fw = gZ
		fx = g0
		fy = g1
		fz = g3
		fA = g4
		fB = g5
		fC = g6
		fD = g7
		fE = g8
		goto P
	}
	yd = yc + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = yd
	if yd != 0 {
		fw = gZ
		fx = g0
		fy = g1
		fz = g3
		fA = g4
		fB = g5
		fC = g6
		fD = g7
		fE = g8
		goto P
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
	fw = gZ
	fx = g0
	fy = g1
	fz = g3
	fA = g4
	fB = g5
	fC = g6
	fD = g7
	fE = g8
P:
	if fC == 0 {
		fF = fw
		fG = fx
		fH = fy
		fI = fz
		fJ = fA
		fK = fB
		fL = fD
		fM = fE
		goto Q
	}
	g9 = fw
	ha = fx
	hb = fy
	hc = fz
	hd = fA
	he = fB
	hf = fC
	hg = fD
	hh = fE
ef:
	ye = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < ye {
		fF = g9
		fG = ha
		fH = hb
		fI = hc
		fJ = hd
		fK = he
		fL = hg
		fM = hh
		goto Q
	}
	yf = ye + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = yf
	if yf != 0 {
		fF = g9
		fG = ha
		fH = hb
		fI = hc
		fJ = hd
		fK = he
		fL = hg
		fM = hh
		goto Q
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
	fF = g9
	fG = ha
	fH = hb
	fI = hc
	fJ = hd
	fK = he
	fL = hg
	fM = hh
Q:
	if fK == 0 {
		ci = fF
		cj = fG
		ck = fH
		cl = fI
		cm = fJ
		cn = fL
		co = fM
		goto R
	}
	hi = fF
	hj = fG
	hk = fH
	hl = fI
	hm = fJ
	hn = fK
	ho = fL
	hp = fM
eg:
	yg = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < yg {
		ci = hi
		cj = hj
		ck = hk
		cl = hl
		cm = hm
		cn = ho
		co = hp
		goto R
	}
	yh = yg + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = yh
	if yh != 0 {
		ci = hi
		cj = hj
		ck = hk
		cl = hl
		cm = hm
		cn = ho
		co = hp
		goto R
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
	ci = hi
	cj = hj
	ck = hk
	cl = hl
	cm = hm
	cn = ho
	co = hp
R:
	if co == 0 {
		goto S
	}
	yi = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < yi {
		goto S
	}
	yj = yi + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = yj
	if yj != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
S:
	if cn == 0 {
		goto T
	}
	yk = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < yk {
		goto T
	}
	yl = yk + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = yl
	if yl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
T:
	if cm == 0 {
		goto U
	}
	ym = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ym {
		goto U
	}
	yn = ym + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = yn
	if yn != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
U:
	if cl == 0 {
		d = ci
		c = cj
		e = ck
		goto a
	}
	yo = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < yo {
		d = ci
		c = cj
		e = ck
		goto a
	}
	yp = yo + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = yp
	if yp != 0 {
		d = ci
		c = cj
		e = ck
		goto a
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	d = ci
	c = cj
	e = ck
	goto a
eb:
	le = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < le {
		goto aX
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = lf
	if lf != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
aX:
	dP = 0
	z9 = m.G1
	Aa = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[78])))
	cr = Fn6820(m, Aa, dP, dP, dP, dP)
	a = m.M
	if cr == 0 {
		d = K
		c = b
		e = 27
		goto a
	}
	lg = m.G1
	Ab = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[52])))
	Ac = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[78])))
	Ad = m.Env.PyDict_SetItem(m, Ab, Ac, cr)
	a = m.M
	if !(0 <= Ad) {
		bL = 27
		bM = cr
		bN = dP
		bO = 0
		goto o
	}
	lh = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < lh {
		goto aY
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = li
	if li != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
aY:
	dQ = 0
	Ae = m.G1
	Af = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[79])))
	cs = Fn6820(m, Af, dQ, dQ, dQ, dQ)
	a = m.M
	if cs == 0 {
		d = K
		c = b
		e = 28
		goto a
	}
	lj = m.G1
	Ag = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[52])))
	Ah = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[79])))
	Ai = m.Env.PyDict_SetItem(m, Ag, Ah, cs)
	a = m.M
	if !(0 <= Ai) {
		bL = 28
		bM = cs
		bN = dQ
		bO = 0
		goto o
	}
	lk = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < lk {
		goto aZ
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ll
	if ll != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
aZ:
	dR = m.G1
	Aj = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Aj
	NI = *(*int64)(unsafe.Add(a, uint32(dR)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = NI
	NJ = *(*int64)(unsafe.Add(a, uint32(dR)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = NJ
	NK = *(*int64)(unsafe.Add(a, uint32(dR)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = NK
	Ak = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[84])))
	lm = 0
	ct = Fn6820(m, Ak, b+48, 7, lm, lm)
	a = m.M
	if ct == 0 {
		d = K
		c = b
		e = 29
		goto a
	}
	fX = m.G1
	Al = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Al
	NL = *(*int64)(unsafe.Add(a, uint32(fX)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = NL
	NM = *(*int64)(unsafe.Add(a, uint32(fX)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = NM
	NN = *(*int64)(unsafe.Add(a, uint32(fX)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = NN
	hR = 0
eh:
	ln = *(*int32)(unsafe.Add(a, uint32(b+48+hR)))
	cu = Fn6821(m, ct, ln)
	a = m.M
	if cu == 0 {
		goto a0
	}
	Am = m.G1
	An = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[52])))
	Ao = m.Env.PyDict_SetItem(m, An, ln, cu)
	a = m.M
	if Ao < 0 {
		goto a0
	}
	lo = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < lo {
		goto a1
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = lp
	if lp != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
a1:
	lq = hR + 4
	if lq != 28 {
		hR = lq
		goto eh
	}
	lr = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < lr {
		goto a2
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = ls
	if ls != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
a2:
	hS = m.G1
	Ap = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ap
	Aq = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Aq
	hT = 0
	Ar = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[87])))
	aH = Fn6820(m, Ar, b+48, 2, hT, hT)
	a = m.M
	if aH != 0 {
		goto ei
	}
	d = K
	c = b
	e = 38
	goto a
k:
	bL = bs
	bM = bt
	bN = 0
	bO = bu
	goto o
q:
	xZ = 0
	ax = dA
	ay = dB
	az = xZ
	ak = dC
	aA = xZ
	aB = dD
	aC = dE
	aD = dF
	aE = dG
	aF = dH
	aG = dI
	goto j
a3:
	xY = 0
	dA = xR
	dB = xS
	dC = xT
	dD = xU
	dE = xV
	dF = xY
	dG = xY
	dH = xW
	dI = xX
	goto q
a4:
	xR = xL
	xS = xM
	xT = xN
	xU = xO
	xV = xP
	xW = xQ
	xX = 0
	goto a3
E:
	xL = gI
	xM = gJ
	xN = gK
	xO = gL
	xP = gM
	xQ = 0
	goto a4
l:
	gI = bo
	gJ = bp
	gK = bq
	gL = 0
	gM = br
	goto E
g:
	xK = 0
	bL = aU
	bM = aV
	bN = xK
	bO = xK
	goto o
z:
	gH = 0
	gN = K
	gO = b
	gP = fg
	gQ = fh
	gR = fi
	gS = fj
	gT = gH
	gU = gH
	gV = fk
	gW = fl
	gX = gH
	gY = gH
	goto ed
e:
	xJ = 0
	fg = F
	fh = G
	fi = H
	fj = I
	fk = xJ
	fl = xJ
	goto z
f:
	F = au
	G = av
	H = aw
	I = 0
	goto e
V:
	ff = 0
	ax = jl
	ay = o
	az = l
	ak = E
	aA = jm
	aB = ff
	aC = jn
	aD = ff
	aE = ff
	aF = ff
	aG = ff
	goto j
W:
	jl = 54
	jm = jj
	jn = jk
	goto V
a5:
	xI = 0
	ax = xz
	ay = xA
	az = xB
	ak = xC
	aA = xI
	aB = xD
	aC = xE
	aD = xF
	aE = xI
	aF = xG
	aG = xH
	goto j
a6:
	xy = 0
	xz = xr
	xA = xs
	xB = xt
	xC = xu
	xD = xv
	xE = xw
	xF = xy
	xG = xx
	xH = xy
	goto a5
a7:
	xq = 0
	xr = xl
	xs = xm
	xt = xn
	xu = xo
	xv = xq
	xw = xq
	xx = xp
	goto a6
a8:
	ji = 0
	ax = xd
	ay = xe
	az = xf
	ak = xg
	aA = ji
	aB = xh
	aC = xi
	aD = ji
	aE = xj
	aF = xk
	aG = ji
	goto j
r:
	xc = 0
	xd = du
	xe = dv
	xf = dw
	xg = dx
	xh = xc
	xi = xc
	xj = dy
	xk = dz
	goto a8
A:
	xd = e8
	xe = e9
	xf = fa
	xg = fb
	xh = fc
	xi = fd
	xj = fe
	xk = 0
	goto a8
a9:
	gG = 0
	ax = w5
	ay = w6
	az = w7
	ak = w8
	aA = w9
	aB = gG
	aC = gG
	aD = xa
	aE = xb
	aF = gG
	aG = gG
	goto j
s:
	F = dr
	G = ds
	H = 0
	I = dt
	goto e
B:
	du = 80
	dv = e6
	dw = L
	dx = z
	dy = h
	dz = e7
	goto r
ba:
	w4 = 0
	jJ = wX
	jK = wY
	jL = wZ
	jM = w0
	jN = w1
	jO = w4
	jP = w2
	jQ = w3
	jR = w4
	goto aV
C:
	wW = 0
	wX = e4
	wY = L
	wZ = z
	w0 = e5
	w1 = wW
	w2 = h
	w3 = wW
	goto ba
X:
	wV = 0
	x0 = jf
	x1 = jg
	x2 = wV
	x3 = wV
	x4 = jh
	goto ec
bb:
	e3 = 0
	jJ = wR
	jK = wS
	jL = wT
	jM = e3
	jN = e3
	jO = e3
	jP = e3
	jQ = wU
	jR = e3
	goto aV
bc:
	je = 0
	g9 = K
	ha = b
	hb = wN
	hc = wO
	hd = wP
	he = je
	hf = wQ
	hg = je
	hh = je
	goto ef
F:
	du = 87
	dv = f
	dw = gE
	dx = i
	dy = j
	dz = gF
	goto r
bd:
	dA = wF
	dB = wG
	dC = wH
	dD = wI
	dE = wJ
	dF = 0
	dG = wK
	dH = wL
	dI = wM
	goto q
be:
	wF = wy
	wG = wz
	wH = wA
	wI = wB
	wJ = wC
	wK = wD
	wL = wE
	wM = 0
	goto bd
bf:
	wx = 0
	wy = ws
	wz = wt
	wA = wu
	wB = wx
	wC = wx
	wD = wv
	wE = ww
	goto be
G:
	wr = 0
	dA = gx
	dB = gy
	dC = gz
	dD = gA
	dE = wr
	dF = gB
	dG = gC
	dH = gD
	dI = wr
	goto q
t:
	gx = dl
	gy = dm
	gz = dn
	gA = 0
	gB = do
	gC = dp
	gD = dq
	goto G
Y:
	wq = 0
	dA = ja
	dB = f
	dC = i
	dD = jb
	dE = wq
	dF = jc
	dG = j
	dH = wq
	dI = jd
	goto q
m:
	e2 = 0
	ax = bi
	ay = bj
	az = bk
	ak = bl
	aA = e2
	aB = e2
	aC = e2
	aD = bm
	aE = bn
	aF = e2
	aG = e2
	goto j
bg:
	wp = 0
	fg = wl
	fh = wm
	fi = wp
	fj = wn
	fk = wp
	fl = wo
	goto z
Z:
	wk = 0
	jB = i4
	jC = i5
	jD = i6
	jE = i7
	jF = wk
	jG = i8
	jH = i9
	jI = wk
	goto aU
aa:
	gx = 112
	gy = p
	gz = k
	gA = 0
	gB = g
	gC = a0
	gD = i3
	goto G
bh:
	i2 = 0
	xz = 124
	xA = p
	xB = by
	xC = k
	xD = i2
	xE = i2
	xF = g
	xG = qO
	xH = i2
	goto a5
h:
	i1 = 0
	jo = aR
	jp = aS
	jq = i1
	jr = i1
	js = i1
	jt = aT
	goto aS
H:
	i0 = 0
	xR = gd
	xS = U
	xT = ai
	xU = i0
	xV = i0
	xW = i0
	xX = gw
	goto a3
d:
	iZ = 0
	hi = K
	hj = b
	hk = u
	hl = iZ
	hm = iZ
	hn = v
	ho = iZ
	hp = w
	goto eg
bi:
	fg = wg
	fh = wh
	fi = wi
	fj = wj
	fk = D
	fl = 0
	goto z
ab:
	wg = 202
	wh = a4
	wi = iY
	wj = 0
	goto bi
ac:
	wf = 0
	ju = iT
	jv = iU
	jw = iV
	jx = iW
	jy = iX
	jz = wf
	jA = wf
	goto aT
ad:
	iS = 0
	ju = 207
	jv = a6
	jw = iS
	jx = iS
	jy = D
	jz = iS
	jA = iR
	goto aT
bj:
	wg = wc
	wh = wd
	wi = 0
	wj = we
	goto bi
u:
	u = dj
	v = dk
	w = 0
	goto d
I:
	u = 251
	v = aK
	w = 0
	goto d
bk:
	iQ = 0
	i4 = v9
	i5 = wa
	i6 = iQ
	i7 = iQ
	i8 = wb
	i9 = iQ
	goto Z
bl:
	iP = 0
	i4 = v6
	i5 = v7
	i6 = iP
	i7 = iP
	i8 = v8
	i9 = iP
	goto Z
ae:
	u = 284
	v = a9
	w = 0
	goto d
v:
	v5 = 0
	iT = dg
	iU = dh
	iV = v5
	iW = v5
	iX = di
	goto ac
J:
	u = 321
	v = aL
	w = 0
	goto d
bm:
	d = 1
	c = b
	e = 336
	goto a
p:
	v4 = 0
	fg = cd
	fh = ce
	fi = cf
	fj = v4
	fk = v4
	fl = cg
	goto z
bn:
	d = 1
	c = b
	e = 342
	goto a
c:
	gv = 0
	gZ = K
	g0 = b
	g1 = q
	g2 = r
	g3 = gv
	g4 = gv
	g5 = s
	g6 = t
	g7 = gv
	g8 = gv
	goto ee
bo:
	d = 1
	c = b
	e = 376
	goto a
bp:
	d = 1
	c = b
	e = 384
	goto a
w:
	gu = 0
	jB = 384
	jC = aj
	jD = gu
	jE = gu
	jF = cc
	jG = df
	jH = gu
	jI = gu
	goto aU
i:
	q = aO
	r = aP
	s = 0
	t = aQ
	goto c
af:
	u = 469
	v = bc
	w = 0
	goto d
ag:
	wl = iM
	wm = iN
	wn = 0
	wo = iO
	goto bg
x:
	q = dc
	r = dd
	s = de
	t = 0
	goto c
K:
	v3 = 0
	fg = iK
	fh = as
	fi = at
	fj = v3
	fk = v3
	fl = gt
	goto z
a0:
	v2 = 0
	gI = 29
	gJ = cu
	gK = ct
	gL = v2
	gM = v2
	goto E
ei:
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[86])))
	fY = 38
	lv = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[85])))
	cv = Fn6821(m, aH, lv)
	a = m.M
	if cv == 0 {
		bs = fY
		bt = aH
		bu = hT
		goto k
	}
	lw = 0
	As = m.G1
	At = *(*int32)(unsafe.Add(a, uint32(As)+uint32(_consts[52])))
	Au = m.Env.PyDict_SetItem(m, At, lv, cv)
	a = m.M
	if Au < lw {
		bo = fY
		bp = cv
		bq = aH
		br = lw
		goto l
	}
	lx = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < lx {
		goto bq
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = ly
	if ly != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
bq:
	cw = Fn6821(m, aH, lu)
	a = m.M
	if cw == 0 {
		aU = fY
		aV = aH
		goto g
	}
	lz = 0
	Av = m.G1
	Aw = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[52])))
	Ax = m.Env.PyDict_SetItem(m, Aw, lu, cw)
	a = m.M
	if Ax < lz {
		c2 = fY
		c3 = cw
		c4 = aH
		c5 = lz
		goto y
	}
	lA = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < lA {
		goto br
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = lB
	if lB != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
br:
	lC = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < lC {
		goto bs
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = lD
	if lD != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bs:
	cx = m.G1
	Ay = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ay
	Az = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Az
	AA = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = AA
	AB = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = AB
	AC = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = AC
	hU = 0
	AD = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[93])))
	n = Fn6820(m, AD, b+48, 5, hU, hU)
	a = m.M
	if n != 0 {
		goto ej
	}
	d = K
	c = b
	e = 39
	goto a
ek:
	Fh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b7)
	a = m.M
	q1 = 0
	q2 = m.G1
	Fi = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[52])))
	Fj = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[94])))
	Fk = m.Env.PyDict_SetItem(m, Fi, Fj, b7)
	a = m.M
	if Fk < q1 {
		bi = aJ
		bj = p
		bk = q1
		bl = k
		bm = g
		bn = b7
		goto m
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < q3 {
		goto bt
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = q4
	if q4 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
bt:
	q5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q5 {
		goto bu
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = q6
	if q6 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bu:
	q7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < q7 {
		goto bv
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = q8
	if q8 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bv:
	q9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < q9 {
		goto bw
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ra
	if ra != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bw:
	S = m.Env.PyDict_New(m)
	a = m.M
	if S != 0 {
		goto el
	}
	d = 1
	c = b
	e = 146
	goto a
bx:
	ie = 0
	dA = qV
	dB = qW
	dC = qX
	dD = qY
	dE = qZ
	dF = q0
	dG = ie
	dH = ie
	dI = ie
	goto q
em:
	qu = 0
	qv = m.G1
	Ey = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[95])))
	Ez = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[96])))
	EA = m.Env.PyDict_SetItem(m, R, Ey, Ez)
	a = m.M
	if EA < qu {
		dl = aJ
		dm = p
		dn = k
		do = g
		dp = R
		dq = qu
		goto t
	}
	qw = 0
	qx = m.G1
	EB = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[97])))
	EC = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[98])))
	ED = m.Env.PyDict_SetItem(m, R, EB, EC)
	a = m.M
	if ED < qw {
		dl = aJ
		dm = p
		dn = k
		do = g
		dp = R
		dq = qw
		goto t
	}
	qy = 0
	qz = m.G1
	EE = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[99])))
	EF = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[100])))
	EG = m.Env.PyDict_SetItem(m, R, EE, EF)
	a = m.M
	if EG < qy {
		dl = aJ
		dm = p
		dn = k
		do = g
		dp = R
		dq = qy
		goto t
	}
	EH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	EI = m.G9
	EJ = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(EJ)+uint32(_consts[101])))
	if EH != EI {
		goto en
	}
	EK = m.Env.PyDict_SetItem(m, g, qA, R)
	a = m.M
	qB = EK
eo:
	qC = 0
	if qB < qC {
		dl = aJ
		dm = p
		dn = k
		do = g
		dp = R
		dq = qC
		goto t
	}
	qD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < qD {
		goto by
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = qE
	if qE != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
by:
	a0 = m.Env.PyDict_New(m)
	a = m.M
	if a0 != 0 {
		goto ep
	}
	ic = 112
	id = 0
bz:
	qV = ic
	qW = p
	qX = k
	qY = 0
	qZ = id
	q0 = g
	goto bx
y:
	qt = 0
	qV = c2
	qW = c3
	qX = c4
	qY = qt
	qZ = qt
	q0 = c5
	goto bx
ej:
	dS = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[92])))
	lF = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[91])))
	lG = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[90])))
	lH = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[89])))
	aI = 39
	lI = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[88])))
	cy = Fn6821(m, n, lI)
	a = m.M
	if cy == 0 {
		bs = aI
		bt = n
		bu = hU
		goto k
	}
	lJ = 0
	AE = m.G1
	AF = *(*int32)(unsafe.Add(a, uint32(AE)+uint32(_consts[52])))
	AG = m.Env.PyDict_SetItem(m, AF, lI, cy)
	a = m.M
	if AG < lJ {
		bo = aI
		bp = cy
		bq = n
		br = lJ
		goto l
	}
	lK = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < lK {
		goto bA
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = lL
	if lL != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
bA:
	cz = Fn6821(m, n, lH)
	a = m.M
	if cz == 0 {
		aU = aI
		aV = n
		goto g
	}
	lM = 0
	AH = m.G1
	AI = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[52])))
	AJ = m.Env.PyDict_SetItem(m, AI, lH, cz)
	a = m.M
	if AJ < lM {
		bo = aI
		bp = cz
		bq = n
		br = lM
		goto l
	}
	lN = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < lN {
		goto bB
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = lO
	if lO != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
bB:
	cA = Fn6821(m, n, lG)
	a = m.M
	if cA == 0 {
		aU = aI
		aV = n
		goto g
	}
	lP = 0
	AK = m.G1
	AL = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[52])))
	AM = m.Env.PyDict_SetItem(m, AL, lG, cA)
	a = m.M
	if AM < lP {
		bo = aI
		bp = cA
		bq = n
		br = lP
		goto l
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < lQ {
		goto bC
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = lR
	if lR != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
bC:
	cB = Fn6821(m, n, lF)
	a = m.M
	if cB == 0 {
		aU = aI
		aV = n
		goto g
	}
	lS = 0
	AN = m.G1
	AO = *(*int32)(unsafe.Add(a, uint32(AN)+uint32(_consts[52])))
	AP = m.Env.PyDict_SetItem(m, AO, lF, cB)
	a = m.M
	if AP < lS {
		bo = aI
		bp = cB
		bq = n
		br = lS
		goto l
	}
	lT = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < lT {
		goto bD
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = lU
	if lU != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
bD:
	cC = Fn6821(m, n, lE)
	a = m.M
	if cC == 0 {
		aU = aI
		aV = n
		goto g
	}
	lV = 0
	AQ = m.G1
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[52])))
	AS = m.Env.PyDict_SetItem(m, AR, lE, cC)
	a = m.M
	if AS < lV {
		c2 = aI
		c3 = cC
		c4 = n
		c5 = lV
		goto y
	}
	lW = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < lW {
		goto bE
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = lX
	if lX != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
bE:
	lY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < lY {
		goto bF
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = lZ
	if lZ != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bF:
	hV = m.G1
	AT = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = AT
	AU = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[103])))
	l1 = 1
	AV = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[104])))
	bR = Fn6820(m, AU, b+48, l1, AV, l1)
	a = m.M
	if bR == 0 {
		d = 1
		c = b
		e = 41
		goto a
	}
	l2 = 41
	AW = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[102])))
	cD = Fn6821(m, bR, l3)
	a = m.M
	if cD == 0 {
		aU = l2
		aV = bR
		goto g
	}
	l4 = 0
	AX = m.G1
	AY = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[52])))
	AZ = m.Env.PyDict_SetItem(m, AY, l3, cD)
	a = m.M
	if AZ < l4 {
		c2 = l2
		c3 = cD
		c4 = bR
		c5 = l4
		goto y
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < l5 {
		goto bG
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = l6
	if l6 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
bG:
	l7 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < l7 {
		goto bH
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = l8
	if l8 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bH:
	hW = m.G1
	A0 = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A0
	A1 = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[106])))
	l9 = 1
	A2 = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[107])))
	bS = Fn6820(m, A1, b+48, l9, A2, l9)
	a = m.M
	if bS == 0 {
		d = 1
		c = b
		e = 42
		goto a
	}
	ma = 42
	A3 = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[105])))
	cE = Fn6821(m, bS, mb)
	a = m.M
	if cE == 0 {
		aU = ma
		aV = bS
		goto g
	}
	mc = 0
	A4 = m.G1
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[52])))
	A6 = m.Env.PyDict_SetItem(m, A5, mb, cE)
	a = m.M
	if A6 < mc {
		c2 = ma
		c3 = cE
		c4 = bS
		c5 = mc
		goto y
	}
	md = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < md {
		goto bI
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = me
	if me != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
bI:
	mf = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < mf {
		goto bJ
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = mg
	if mg != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
bJ:
	fZ = m.G1
	A7 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A7
	NO = *(*int64)(unsafe.Add(a, uint32(fZ)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = NO
	A8 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[110])))
	A9 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[111])))
	P = Fn6820(m, A8, b+48, 3, A9, 1)
	a = m.M
	if P == 0 {
		d = 1
		c = b
		e = 43
		goto a
	}
	hX = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[112])))
	mi = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[109])))
	cF = 43
	mj = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[108])))
	cG = Fn6821(m, P, mj)
	a = m.M
	if cG == 0 {
		aU = cF
		aV = P
		goto g
	}
	mk = 0
	Ba = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[52])))
	Bc = m.Env.PyDict_SetItem(m, Bb, mj, cG)
	a = m.M
	if Bc < mk {
		bo = cF
		bp = cG
		bq = P
		br = mk
		goto l
	}
	ml = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ml {
		goto bK
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = mm
	if mm != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
bK:
	cH = Fn6821(m, P, mi)
	a = m.M
	if cH == 0 {
		aU = cF
		aV = P
		goto g
	}
	mn = 0
	Bd = m.G1
	Be = *(*int32)(unsafe.Add(a, uint32(Bd)+uint32(_consts[52])))
	Bf = m.Env.PyDict_SetItem(m, Be, mi, cH)
	a = m.M
	if Bf < mn {
		bo = cF
		bp = cH
		bq = P
		br = mn
		goto l
	}
	mo = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < mo {
		goto bL
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = mp
	if mp != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
bL:
	cI = Fn6821(m, P, mh)
	a = m.M
	if cI == 0 {
		aU = cF
		aV = P
		goto g
	}
	mq = 0
	Bg = m.G1
	Bh = *(*int32)(unsafe.Add(a, uint32(Bg)+uint32(_consts[52])))
	Bi = m.Env.PyDict_SetItem(m, Bh, mh, cI)
	a = m.M
	if Bi < mq {
		c2 = cF
		c3 = cI
		c4 = P
		c5 = mq
		goto y
	}
	mr = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < mr {
		goto bM
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = ms
	if ms != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
bM:
	mt = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < mt {
		goto bN
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = mu
	if mu != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bN:
	Bj = m.G1
	Bk = *(*int32)(unsafe.Add(a, uint32(Bj)+uint32(_consts[79])))
	bw = Fn6822(m, Bk)
	a = m.M
	if bw == 0 {
		d = 1
		c = b
		e = 45
		goto a
	}
	Bl = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(Bl)+uint32(_consts[113])))
	Bm = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	mw = *(*int32)(unsafe.Add(a, uint32(Bm)+72))
	if mw == 0 {
		goto eq
	}
	Bn = m.T0[mw].(func(*base.Module, int32, int32) int32)(m, bw, mv)
	a = m.M
	bT = Bn
er:
	if bT != 0 {
		goto es
	}
	mx = 0
	bL = 45
	bM = bw
	bN = mx
	bO = mx
	goto o
eq:
	Bo = m.Env.PyObject_GetAttr(m, bw, mv)
	a = m.M
	bT = Bo
	goto er
es:
	my = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < my {
		goto bO
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = mz
	if mz != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bO:
	hY = 0
	Bp = m.G1
	Bq = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[114])))
	Br = m.Env.PyObject_RichCompare(m, bT, Bq, hY)
	a = m.M
	mA = Fn6823(m, Br)
	a = m.M
	if !(hY <= mA) {
		F = 45
		G = bT
		H = 0
		I = hY
		goto e
	}
	mB = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < mB {
		goto bP
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = mC
	if mC != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bP:
	if mA == 0 {
		goto L
	}
	mD = m.G1
	Bs = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Bs
	hZ = 0
	Bt = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[116])))
	bU = Fn6820(m, Bt, b+48, 1, hZ, hZ)
	a = m.M
	if bU != 0 {
		goto et
	}
	d = 1
	c = b
	e = 46
	goto a
L:
	mK = 48
	By = m.G1
	Bz = *(*int32)(unsafe.Add(a, uint32(By)+uint32(_consts[90])))
	dT = Fn6822(m, Bz)
	a = m.M
	if dT != 0 {
		goto eu
	}
	d = 1
	c = b
	e = mK
	goto a
et:
	Bu = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[115])))
	cJ = Fn6821(m, bU, mE)
	a = m.M
	if cJ == 0 {
		F = 46
		G = bU
		H = 0
		I = hZ
		goto e
	}
	mF = 0
	Bv = m.G1
	Bw = *(*int32)(unsafe.Add(a, uint32(Bv)+uint32(_consts[52])))
	Bx = m.Env.PyDict_SetItem(m, Bw, mE, cJ)
	a = m.M
	if !(mF <= Bx) {
		gI = 46
		gJ = bU
		gK = cJ
		gL = mF
		gM = 0
		goto E
	}
	mG = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < mG {
		goto bQ
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = mH
	if mH != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
bQ:
	mI = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < mI {
		goto L
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = mJ
	if mJ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	goto L
eu:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	BA = m.G1
	BB = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = BB
	cK = Fn6824(m, dT, b+52, -2147483647)
	a = m.M
	mL = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < mL {
		goto bR
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = mM
	if mM != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
bR:
	if cK == 0 {
		d = 1
		c = b
		e = mK
		goto a
	}
	mN = 0
	mO = m.G1
	BC = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[52])))
	BD = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[117])))
	BE = m.Env.PyDict_SetItem(m, BC, BD, cK)
	a = m.M
	if !(mN <= BE) {
		F = 48
		G = cK
		H = 0
		I = mN
		goto e
	}
	mP = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < mP {
		goto bS
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = mQ
	if mQ != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
bS:
	mR = 49
	BF = m.G1
	BG = *(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[90])))
	dU = Fn6822(m, BG)
	a = m.M
	if dU == 0 {
		d = 1
		c = b
		e = mR
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	BH = m.G1
	BI = *(*int32)(unsafe.Add(a, uint32(BH)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = BI
	cL = Fn6824(m, dU, b+52, -2147483647)
	a = m.M
	mS = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < mS {
		goto bT
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = mT
	if mT != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
bT:
	if cL == 0 {
		d = 1
		c = b
		e = mR
		goto a
	}
	mU = 0
	mV = m.G1
	BJ = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[52])))
	BK = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[118])))
	BL = m.Env.PyDict_SetItem(m, BJ, BK, cL)
	a = m.M
	if !(mU <= BL) {
		F = 49
		G = cL
		H = 0
		I = mU
		goto e
	}
	mW = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < mW {
		goto bU
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = mX
	if mX != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
bU:
	mY = 50
	BM = m.G1
	BN = *(*int32)(unsafe.Add(a, uint32(BM)+uint32(_consts[115])))
	dV = Fn6822(m, BN)
	a = m.M
	if dV == 0 {
		d = 1
		c = b
		e = mY
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	BO = m.G1
	BP = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = BP
	cM = Fn6824(m, dV, b+52, -2147483647)
	a = m.M
	mZ = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < mZ {
		goto bV
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = m0
	if m0 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
bV:
	if cM == 0 {
		d = 1
		c = b
		e = mY
		goto a
	}
	f0 = 0
	m1 = m.G1
	BQ = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[52])))
	BR = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[119])))
	BS = m.Env.PyDict_SetItem(m, BQ, BR, cM)
	a = m.M
	if !(f0 <= BS) {
		F = 50
		G = cM
		H = f0
		I = 0
		goto e
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < m2 {
		goto bW
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = m3
	if m3 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
bW:
	BT = m.G1
	BU = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[120])))
	bV = Fn6822(m, BU)
	a = m.M
	if bV == 0 {
		d = 1
		c = b
		e = 54
		goto a
	}
	m4 = 54
	BV = m.G1
	BW = *(*int32)(unsafe.Add(a, uint32(BV)+uint32(_consts[117])))
	cN = Fn6822(m, BW)
	a = m.M
	if cN == 0 {
		au = m4
		av = bV
		aw = f0
		goto f
	}
	cO = Fn6825(m, bV, cN)
	a = m.M
	if cO == 0 {
		F = m4
		G = bV
		H = f0
		I = cN
		goto e
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < m5 {
		goto bX
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = m6
	if m6 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bX:
	m7 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < m7 {
		goto bY
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = m8
	if m8 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cO
	h0 = 0
	m9 = 54
	x = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if x == h0 {
		bs = m9
		bt = cO
		bu = h0
		goto k
	}
	na = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < na {
		goto bZ
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = nb
	if nb != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
bZ:
	nc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < nc {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = nc + 1
ev:
	o = Fn6826(m, x)
	a = m.M
	if o == 0 {
		bW = 0
		ax = m9
		ay = bW
		az = bW
		ak = x
		aA = x
		aB = bW
		aC = h0
		aD = bW
		aE = bW
		aF = bW
		aG = bW
		goto j
	}
	nd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < nd {
		goto b0
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ne
	if ne != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
b0:
	E = Fn6827(m, o)
	a = m.M
	if E == 0 {
		F = 54
		G = o
		H = 0
		I = x
		goto e
	}
	nf = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[121])))
	BX = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[122])))
	l = Fn6828(m, E, o, ng, ng, BX)
	a = m.M
	if l == 0 {
		bX = 0
		ax = 54
		ay = o
		az = bX
		ak = E
		aA = x
		aB = bX
		aC = bX
		aD = bX
		aE = bX
		aF = bX
		aG = bX
		goto j
	}
	if o == x {
		goto ew
	}
	nh = 0
	BY = m.G1
	BZ = m.Env.PyDict_SetItemString(m, l, BY+104136, x)
	a = m.M
	if BZ < nh {
		jj = x
		jk = nh
		goto W
	}
ew:
	ni = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ni {
		goto b1
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = nj
	if nj != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
b1:
	aW = m.Env.PyDict_New(m)
	a = m.M
	if aW != 0 {
		goto ex
	}
	nr = 54
	ns = 0
ey:
	nt = 0
	xr = nr
	xs = o
	xt = l
	xu = E
	xv = ns
	xw = nt
	xx = nt
	goto a6
ez:
	h1 = 0
	nu = m.G1
	B8 = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[123])))
	B9 = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[117])))
	Ca = m.Env.PyDict_SetItem(m, aX, B8, B9)
	a = m.M
	if Ca < h1 {
		jl = f1
		jm = aX
		jn = h1
		goto V
	}
	dW = m.G1
	Cb = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[124])))
	Cc = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[122])))
	Cd = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[52])))
	Ce = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[125])))
	aY = Fn6829(m, dW+759104, 8, Cb, Cc, Cd, Ce)
	a = m.M
	if aY == 0 {
		jl = f1
		jm = aX
		jn = h1
		goto V
	}
	Cf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+76)) = aX
	dX = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dX {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = dX + 1
	if dX == 1073741823 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = dX
	if dX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ah:
	Cg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Ch = m.G9
	Ci = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[126])))
	if Cg != Ch {
		goto eA
	}
	Cj = m.Env.PyDict_SetItem(m, l, nv, aY)
	a = m.M
	nw = Cj
eB:
	nx = 0
	if nw < nx {
		bi = f1
		bj = o
		bk = l
		bl = E
		bm = nx
		bn = aY
		goto m
	}
	ny = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ny {
		goto b2
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = nz
	if nz != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
b2:
	nA = 0
	Cl = m.G1
	Cm = *(*int32)(unsafe.Add(a, uint32(Cl)+uint32(_consts[121])))
	al = Fn6830(m, E, Cm, o, l)
	a = m.M
	if al != 0 {
		goto eC
	}
	xl = 54
	xm = o
	xn = l
	xo = E
	xp = nA
	goto a7
ex:
	nk = 0
	nl = m.G1
	B0 = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[127])))
	B1 = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[128])))
	B2 = m.Env.PyDict_SetItem(m, aW, B0, B1)
	a = m.M
	if B2 < nk {
		jj = aW
		jk = nk
		goto W
	}
	B3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	B4 = m.G9
	B5 = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(B5)+uint32(_consts[101])))
	if B3 != B4 {
		goto eD
	}
	B6 = m.Env.PyDict_SetItem(m, l, nm, aW)
	a = m.M
	nn = B6
eE:
	no = 0
	if nn < no {
		jj = aW
		jk = no
		goto W
	}
	np = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < np {
		goto b3
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = nq
	if nq != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
b3:
	f1 = 57
	aX = m.Env.PyDict_New(m)
	a = m.M
	if aX != 0 {
		goto ez
	}
	nr = f1
	ns = 0
	goto ey
eD:
	B7 = m.Env.PyObject_SetItem(m, l, nm, aW)
	a = m.M
	nn = B7
	goto eE
eA:
	Ck = m.Env.PyObject_SetItem(m, l, nv, aY)
	a = m.M
	nw = Ck
	goto eB
eC:
	Cn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	f2 = 53
	Co = m.G1
	Cp = *(*int32)(unsafe.Add(a, uint32(Co)+uint32(_consts[85])))
	cP = Fn6822(m, Cp)
	a = m.M
	if cP == 0 {
		du = f2
		dv = o
		dw = l
		dx = E
		dy = al
		dz = nA
		goto r
	}
	Cq = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Cq
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f3
	Cr = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[129])))
	if bY == f3 {
		e8 = f2
		e9 = o
		fa = l
		fb = E
		fc = f3
		fd = cP
		fe = al
		goto A
	}
	nB = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < nB {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = nB + 1
eF:
	dY = m.Env.PyObject_Vectorcall(m, cP, b+52, int32(-2147483648), bY)
	a = m.M
	nC = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < nC {
		goto b4
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = nD
	if nD != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
b4:
	nE = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < nE {
		goto b5
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = nF
	if nF != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
b5:
	if dY == 0 {
		e8 = f2
		e9 = o
		fa = l
		fb = E
		fc = f3
		fd = 0
		fe = al
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	nG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nG
	cQ = Fn6824(m, dY, b+52, -2147483647)
	a = m.M
	nH = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < nH {
		goto b6
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = nI
	if nI != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
b6:
	if cQ == 0 {
		bi = f2
		bj = o
		bk = l
		bl = E
		bm = nG
		bn = al
		goto m
	}
	nJ = 0
	nK = m.G1
	Cs = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[52])))
	Ct = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[121])))
	Cu = m.Env.PyDict_SetItem(m, Cs, Ct, cQ)
	a = m.M
	if !(nJ <= Cu) {
		w5 = 54
		w6 = o
		w7 = l
		w8 = E
		w9 = cQ
		xa = nJ
		xb = al
		goto a9
	}
	nL = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < nL {
		goto b7
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = nM
	if nM != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
b7:
	nN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < nN {
		goto b8
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = nO
	if nO != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
b8:
	nP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < nP {
		goto b9
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = nQ
	if nQ != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
b9:
	nR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < nR {
		goto ca
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = nS
	if nS != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ca:
	nT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < nT {
		goto cb
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = nU
	if nU != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
cb:
	am = m.Env.PyDict_New(m)
	a = m.M
	if am == 0 {
		d = 1
		c = b
		e = 69
		goto a
	}
	nV = 0
	h2 = 69
	nW = m.G1
	Cv = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[130])))
	Cw = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[131])))
	Cx = m.Env.PyDict_SetItem(m, am, Cv, Cw)
	a = m.M
	if Cx < nV {
		dr = h2
		ds = am
		dt = nV
		goto s
	}
	nX = 0
	nY = m.G1
	Cy = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[123])))
	Cz = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[132])))
	CA = m.Env.PyDict_SetItem(m, am, Cy, Cz)
	a = m.M
	if CA < nX {
		dr = h2
		ds = am
		dt = nX
		goto s
	}
	h3 = 0
	dZ = m.G1
	CB = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[133])))
	CC = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[122])))
	CD = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[52])))
	CE = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[134])))
	bx = Fn6829(m, dZ+759120, h3, CB, CC, CD, CE)
	a = m.M
	if bx == h3 {
		dr = h2
		ds = am
		dt = h3
		goto s
	}
	CF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+76)) = am
	d0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < d0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = d0 + 1
	if d0 == 1073741823 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = d0
	if d0 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ai:
	f4 = 0
	nZ = m.G1
	CG = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[52])))
	CH = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[133])))
	CI = m.Env.PyDict_SetItem(m, CG, CH, bx)
	a = m.M
	if !(f4 <= CI) {
		bL = 69
		bM = bx
		bN = f4
		bO = 0
		goto o
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < n0 {
		goto cc
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = n1
	if n1 != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
cc:
	CJ = m.G1
	CK = *(*int32)(unsafe.Add(a, uint32(CJ)+uint32(_consts[89])))
	bZ = Fn6822(m, CK)
	a = m.M
	if bZ == 0 {
		d = 1
		c = b
		e = 80
		goto a
	}
	n2 = 80
	CL = m.G1
	CM = *(*int32)(unsafe.Add(a, uint32(CL)+uint32(_consts[117])))
	cR = Fn6822(m, CM)
	a = m.M
	if cR == 0 {
		bL = n2
		bM = bZ
		bN = f4
		bO = 0
		goto o
	}
	cS = Fn6825(m, bZ, cR)
	a = m.M
	if cS == 0 {
		gI = n2
		gJ = cR
		gK = bZ
		gL = f4
		gM = 0
		goto E
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < n3 {
		goto cd
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = n4
	if n4 != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
cd:
	n5 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < n5 {
		goto ce
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = n6
	if n6 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cS
	y = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if y == 0 {
		n7 = 0
		q = 80
		r = cS
		s = n7
		t = n7
		goto c
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < n8 {
		goto cf
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = n9
	if n9 != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
cf:
	oa = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < oa {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = oa + 1
eG:
	z = Fn6826(m, y)
	a = m.M
	if z == 0 {
		F = 80
		G = y
		H = y
		I = 0
		goto e
	}
	ob = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ob {
		goto cg
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = oc
	if oc != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
cg:
	od = 0
	L = Fn6827(m, z)
	a = m.M
	if L == 0 {
		oe = 0
		xL = 80
		xM = y
		xN = z
		xO = oe
		xP = oe
		xQ = od
		goto a4
	}
	of = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[135])))
	CN = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[122])))
	h = Fn6828(m, L, z, og, og, CN)
	a = m.M
	if h == 0 {
		xl = 80
		xm = y
		xn = L
		xo = z
		xp = od
		goto a7
	}
	if z == y {
		goto eH
	}
	oh = 0
	CO = m.G1
	CP = m.Env.PyDict_SetItemString(m, h, CO+104136, y)
	a = m.M
	if CP < oh {
		e6 = y
		e7 = oh
		goto B
	}
eH:
	oi = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < oi {
		goto ch
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = oj
	if oj != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ch:
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q == 0 {
		e4 = 80
		e5 = 0
		goto C
	}
	ok = 0
	ol = m.G1
	CQ = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[136])))
	CR = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[137])))
	CS = m.Env.PyDict_SetItem(m, Q, CQ, CR)
	a = m.M
	if CS < ok {
		e6 = Q
		e7 = ok
		goto B
	}
	om = 0
	on = m.G1
	CT = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[138])))
	CU = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[139])))
	CV = m.Env.PyDict_SetItem(m, Q, CT, CU)
	a = m.M
	if CV < om {
		e6 = Q
		e7 = om
		goto B
	}
	oo = 0
	op = m.G1
	CW = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[140])))
	CX = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[100])))
	CY = m.Env.PyDict_SetItem(m, Q, CW, CX)
	a = m.M
	if CY < oo {
		e6 = Q
		e7 = oo
		goto B
	}
	CZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	C0 = m.G9
	C1 = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(C1)+uint32(_consts[101])))
	if CZ != C0 {
		goto eI
	}
	C2 = m.Env.PyDict_SetItem(m, h, oq, Q)
	a = m.M
	or = C2
eJ:
	os = 0
	if or < os {
		e6 = Q
		e7 = os
		goto B
	}
	ot = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ot {
		goto ci
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ou
	if ou != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ci:
	C4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	C5 = m.G9
	C6 = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(C6)+uint32(_consts[136])))
	if C4 != C5 {
		goto eK
	}
	C7 = m.G5
	C8 = m.Env.PyDict_SetItem(m, h, ov, C7)
	a = m.M
	ow = C8
eL:
	ox = 0
	if ox <= ow {
		goto eM
	}
	e4 = 81
	e5 = ox
	goto C
eI:
	C3 = m.Env.PyObject_SetItem(m, h, oq, Q)
	a = m.M
	or = C3
	goto eJ
eK:
	C9 = m.G5
	Da = m.Env.PyObject_SetItem(m, h, ov, C9)
	a = m.M
	ow = Da
	goto eL
eM:
	Db = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Dc = m.G9
	Dd = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[138])))
	if Db != Dc {
		goto eN
	}
	De = m.G5
	Df = m.Env.PyDict_SetItem(m, h, oy, De)
	a = m.M
	oz = Df
eO:
	oA = 0
	if oA <= oz {
		goto eP
	}
	e4 = 82
	e5 = oA
	goto C
eN:
	Dg = m.G5
	Dh = m.Env.PyObject_SetItem(m, h, oy, Dg)
	a = m.M
	oz = Dh
	goto eO
eP:
	Di = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Dj = m.G9
	Dk = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(Dk)+uint32(_consts[140])))
	if Di != Dj {
		goto eQ
	}
	Dl = m.G30
	Dm = m.Env.PyDict_SetItem(m, h, oB, Dl)
	a = m.M
	oC = Dm
eR:
	f5 = 0
	if f5 <= oC {
		goto eS
	}
	e4 = 83
	e5 = f5
	goto C
eQ:
	Dn = m.G30
	Do = m.Env.PyObject_SetItem(m, h, oB, Dn)
	a = m.M
	oC = Do
	goto eR
eS:
	Dp = m.G1
	Dq = *(*int32)(unsafe.Add(a, uint32(Dp)+uint32(_consts[135])))
	an = Fn6830(m, L, Dq, z, h)
	a = m.M
	if an == 0 {
		e4 = 80
		e5 = f5
		goto C
	}
	Dr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	f6 = 79
	Ds = m.G1
	Dt = *(*int32)(unsafe.Add(a, uint32(Ds)+uint32(_consts[85])))
	cT = Fn6822(m, Dt)
	a = m.M
	if cT == 0 {
		e8 = f6
		e9 = an
		fa = L
		fb = z
		fc = f5
		fd = 0
		fe = h
		goto A
	}
	Du = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Du
	h4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h4
	Dv = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(Dv)+uint32(_consts[129])))
	if b0 == 0 {
		e8 = f6
		e9 = an
		fa = L
		fb = z
		fc = cT
		fd = h4
		fe = h
		goto A
	}
	oD = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < oD {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = oD + 1
eT:
	d1 = m.Env.PyObject_Vectorcall(m, cT, b+52, int32(-2147483648), b0)
	a = m.M
	oE = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < oE {
		goto cj
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = oF
	if oF != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
cj:
	oG = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < oG {
		goto ck
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = oH
	if oH != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
ck:
	if d1 == 0 {
		e8 = f6
		e9 = an
		fa = L
		fb = z
		fc = 0
		fd = h4
		fe = h
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	oI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oI
	cU = Fn6824(m, d1, b+52, -2147483647)
	a = m.M
	oJ = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < oJ {
		goto cl
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = oK
	if oK != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
cl:
	if cU == 0 {
		bi = f6
		bj = an
		bk = L
		bl = z
		bm = oI
		bn = h
		goto m
	}
	oL = 0
	oM = m.G1
	Dw = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[52])))
	Dx = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[135])))
	Dy = m.Env.PyDict_SetItem(m, Dw, Dx, cU)
	a = m.M
	if !(oL <= Dy) {
		w5 = 80
		w6 = an
		w7 = L
		w8 = z
		w9 = cU
		xa = oL
		xb = h
		goto a9
	}
	oN = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < oN {
		goto cm
	}
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = oO
	if oO != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
cm:
	oP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < oP {
		goto cn
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = oQ
	if oQ != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
cn:
	oR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < oR {
		goto co
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = oS
	if oS != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
co:
	oT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < oT {
		goto cp
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = oU
	if oU != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
cp:
	oV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < oV {
		goto cq
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = oW
	if oW != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
cq:
	Dz = m.G1
	DA = *(*int32)(unsafe.Add(a, uint32(Dz)+uint32(_consts[89])))
	b1 = Fn6822(m, DA)
	a = m.M
	if b1 == 0 {
		d = 1
		c = b
		e = 87
		goto a
	}
	h5 = 0
	oX = 87
	DB = m.G1
	DC = *(*int32)(unsafe.Add(a, uint32(DB)+uint32(_consts[117])))
	cV = Fn6822(m, DC)
	a = m.M
	if cV == h5 {
		jf = oX
		jg = b1
		jh = h5
		goto X
	}
	cW = Fn6825(m, b1, cV)
	a = m.M
	if cW == 0 {
		wR = oX
		wS = cV
		wT = b1
		wU = h5
		goto bb
	}
	oY = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < oY {
		goto cr
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = oZ
	if oZ != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
cr:
	o0 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < o0 {
		goto cs
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = o1
	if o1 != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cW
	A = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if A == 0 {
		o2 = 0
		wN = 87
		wO = o2
		wP = o2
		wQ = cW
		goto bc
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < o3 {
		goto ct
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = o4
	if o4 != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
ct:
	o5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < o5 {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = o5 + 1
eU:
	i = Fn6826(m, A)
	a = m.M
	if i == 0 {
		q = 87
		r = A
		s = 0
		t = A
		goto c
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < o6 {
		goto cu
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = o7
	if o7 != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
cu:
	o8 = 0
	j = Fn6827(m, i)
	a = m.M
	if j == 0 {
		wR = 87
		wS = A
		wT = i
		wU = o8
		goto bb
	}
	o9 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[141])))
	DD = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[122])))
	f = Fn6828(m, j, i, pa, pa, DD)
	a = m.M
	if f == 0 {
		pb = 0
		wX = 87
		wY = A
		wZ = i
		w0 = pb
		w1 = pb
		w2 = j
		w3 = o8
		goto ba
	}
	if i == A {
		goto eV
	}
	pc = 0
	DE = m.G1
	DF = m.Env.PyDict_SetItemString(m, f, DE+104136, A)
	a = m.M
	if DF < pc {
		gE = A
		gF = pc
		goto F
	}
eV:
	pd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < pd {
		goto cv
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = pe
	if pe != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
cv:
	ao = m.Env.PyDict_New(m)
	a = m.M
	if ao != 0 {
		goto eW
	}
	pB = 87
	pC = 0
eX:
	pD = 0
	wy = pB
	wz = f
	wA = i
	wB = pC
	wC = pD
	wD = j
	wE = pD
	goto be
eY:
	pE = 0
	pF = m.G1
	D1 = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[142])))
	D2 = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[98])))
	D3 = m.Env.PyDict_SetItem(m, ap, D1, D2)
	a = m.M
	if D3 < pE {
		du = d3
		dv = f
		dw = ap
		dx = i
		dy = j
		dz = pE
		goto r
	}
	h7 = 0
	pG = m.G1
	D4 = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[123])))
	D5 = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[100])))
	D6 = m.Env.PyDict_SetItem(m, ap, D4, D5)
	a = m.M
	if D6 < h7 {
		du = d3
		dv = f
		dw = ap
		dx = i
		dy = j
		dz = h7
		goto r
	}
	d4 = m.G1
	D7 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[143])))
	D8 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[122])))
	D9 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[52])))
	Ea = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[144])))
	aZ = Fn6829(m, d4+759136, 8, D7, D8, D9, Ea)
	a = m.M
	if aZ == 0 {
		du = d3
		dv = f
		dw = ap
		dx = i
		dy = j
		dz = h7
		goto r
	}
	Eb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+76)) = ap
	d5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d5 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = d5 + 1
	if d5 == 1073741823 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = d5
	if d5 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aj:
	Ec = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Ed = m.G9
	Ee = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(Ee)+uint32(_consts[145])))
	if Ec != Ed {
		goto eZ
	}
	Ef = m.Env.PyDict_SetItem(m, f, pH, aZ)
	a = m.M
	pI = Ef
e0:
	pJ = 0
	if pI < pJ {
		bi = d3
		bj = f
		bk = pJ
		bl = i
		bm = aZ
		bn = j
		goto m
	}
	pK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < pK {
		goto cw
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = pL
	if pL != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
cw:
	pM = 0
	Eh = m.G1
	Ei = *(*int32)(unsafe.Add(a, uint32(Eh)+uint32(_consts[141])))
	aq = Fn6830(m, j, Ei, i, f)
	a = m.M
	if aq != 0 {
		goto e1
	}
	h8 = 0
	wF = 87
	wG = f
	wH = i
	wI = h8
	wJ = h8
	wK = j
	wL = h8
	wM = pM
	goto bd
eW:
	pf = 0
	pg = m.G1
	DG = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[127])))
	DH = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[132])))
	DI = m.Env.PyDict_SetItem(m, ao, DG, DH)
	a = m.M
	if DI < pf {
		gE = ao
		gF = pf
		goto F
	}
	ph = 0
	pi = m.G1
	DJ = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[146])))
	DK = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[102])))
	DL = m.Env.PyDict_SetItem(m, ao, DJ, DK)
	a = m.M
	if DL < ph {
		gE = ao
		gF = ph
		goto F
	}
	DM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	DN = m.G9
	DO = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(DO)+uint32(_consts[101])))
	if DM != DN {
		goto e2
	}
	DP = m.Env.PyDict_SetItem(m, f, pj, ao)
	a = m.M
	pk = DP
e3:
	pl = 0
	if pk < pl {
		gE = ao
		gF = pl
		goto F
	}
	pm = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < pm {
		goto cx
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = pn
	if pn != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cx:
	h6 = 0
	d2 = 89
	DR = m.G1
	DS = *(*int32)(unsafe.Add(a, uint32(DR)+uint32(_consts[86])))
	b2 = Fn6822(m, DS)
	a = m.M
	if b2 == h6 {
		ws = d2
		wt = f
		wu = i
		wv = j
		ww = h6
		goto bf
	}
	DT = m.G1
	DU = *(*int32)(unsafe.Add(a, uint32(DT)+uint32(_consts[102])))
	cX = Fn6822(m, DU)
	a = m.M
	if cX == 0 {
		dl = d2
		dm = f
		dn = i
		do = b2
		dp = j
		dq = h6
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cX
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f7
	DV = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(DV)+uint32(_consts[147])))
	if b3 == f7 {
		ja = d2
		jb = f7
		jc = b2
		jd = cX
		goto Y
	}
	po = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < po {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = po + 1
e4:
	b4 = m.Env.PyObject_Vectorcall(m, b2, b+52, int32(-2147483648), b3)
	a = m.M
	pp = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < pp {
		goto cy
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = pq
	if pq != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
cy:
	pr = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < pr {
		goto cz
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = ps
	if ps != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
cz:
	pt = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < pt {
		goto cA
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = pu
	if pu != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
cA:
	if b4 != 0 {
		goto e5
	}
	pv = 0
	ja = d2
	jb = f7
	jc = pv
	jd = pv
	goto Y
e2:
	DQ = m.Env.PyObject_SetItem(m, f, pj, ao)
	a = m.M
	pk = DQ
	goto e3
e5:
	DW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	DX = m.G9
	DY = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(DY)+uint32(_consts[146])))
	if DW != DX {
		goto e6
	}
	DZ = m.Env.PyDict_SetItem(m, f, pw, b4)
	a = m.M
	px = DZ
e7:
	py = 0
	if px < py {
		bi = d2
		bj = f
		bk = b4
		bl = i
		bm = py
		bn = j
		goto m
	}
	pz = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < pz {
		goto cB
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = pA
	if pA != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
cB:
	d3 = 91
	ap = m.Env.PyDict_New(m)
	a = m.M
	if ap != 0 {
		goto eY
	}
	pB = d3
	pC = 0
	goto eX
e6:
	D0 = m.Env.PyObject_SetItem(m, f, pw, b4)
	a = m.M
	px = D0
	goto e7
eZ:
	Eg = m.Env.PyObject_SetItem(m, f, pH, aZ)
	a = m.M
	pI = Eg
	goto e0
e1:
	Ej = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	f8 = 86
	Ek = m.G1
	El = *(*int32)(unsafe.Add(a, uint32(Ek)+uint32(_consts[85])))
	cY = Fn6822(m, El)
	a = m.M
	if cY == 0 {
		ja = f8
		jb = 0
		jc = aq
		jd = pM
		goto Y
	}
	Em = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Em
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f9
	En = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(En)+uint32(_consts[129])))
	if b5 == f9 {
		gx = f8
		gy = f
		gz = i
		gA = f9
		gB = aq
		gC = j
		gD = cY
		goto G
	}
	pN = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < pN {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = pN + 1
e8:
	d6 = m.Env.PyObject_Vectorcall(m, cY, b+52, int32(-2147483648), b5)
	a = m.M
	pO = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < pO {
		goto cC
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = pP
	if pP != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
cC:
	pQ = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < pQ {
		goto cD
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = pR
	if pR != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
cD:
	if d6 == 0 {
		gx = f8
		gy = f
		gz = i
		gA = f9
		gB = aq
		gC = j
		gD = 0
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq
	pS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pS
	cZ = Fn6824(m, d6, b+52, -2147483647)
	a = m.M
	pT = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < pT {
		goto cE
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = pU
	if pU != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
cE:
	if cZ == 0 {
		bi = f8
		bj = f
		bk = pS
		bl = i
		bm = aq
		bn = j
		goto m
	}
	pV = 0
	pW = m.G1
	Eo = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[52])))
	Ep = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[141])))
	Eq = m.Env.PyDict_SetItem(m, Eo, Ep, cZ)
	a = m.M
	if !(pV <= Eq) {
		ga = 0
		ax = 87
		ay = f
		az = cZ
		ak = i
		aA = pV
		aB = ga
		aC = ga
		aD = aq
		aE = j
		aF = ga
		aG = ga
		goto j
	}
	pX = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < pX {
		goto cF
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = pY
	if pY != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
cF:
	pZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < pZ {
		goto cG
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = p0
	if p0 != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
cG:
	p1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p1 {
		goto cH
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = p2
	if p2 != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
cH:
	p3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < p3 {
		goto cI
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = p4
	if p4 != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
cI:
	p5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p5 {
		goto cJ
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = p6
	if p6 != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
cJ:
	Er = m.G1
	Es = *(*int32)(unsafe.Add(a, uint32(Er)+uint32(_consts[120])))
	b6 = Fn6822(m, Es)
	a = m.M
	if b6 == 0 {
		d = 1
		c = b
		e = 107
		goto a
	}
	h9 = 0
	p7 = 107
	Et = m.G1
	Eu = *(*int32)(unsafe.Add(a, uint32(Et)+uint32(_consts[117])))
	c0 = Fn6822(m, Eu)
	a = m.M
	if c0 == h9 {
		jf = p7
		jg = b6
		jh = h9
		goto X
	}
	c1 = Fn6825(m, b6, c0)
	a = m.M
	if c1 == 0 {
		qj = p7
		qk = b6
		ql = c0
		qm = h9
		goto cK
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < p8 {
		goto cL
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = p9
	if p9 != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
cL:
	qa = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < qa {
		goto cM
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = qb
	if qb != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c1
	qc = 107
	ia = 0
	B = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if B == ia {
		dr = qc
		ds = c1
		dt = ia
		goto s
	}
	qd = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < qd {
		goto cN
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = qe
	if qe != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
cN:
	qf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < qf {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = qf + 1
e9:
	k = Fn6826(m, B)
	a = m.M
	if k != 0 {
		goto fa
	}
	wl = qc
	wm = B
	wn = ia
	wo = B
	goto bg
fb:
	qo = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[94])))
	Ev = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[122])))
	g = Fn6828(m, p, k, qp, qp, Ev)
	a = m.M
	if g == 0 {
		ws = aJ
		wt = p
		wu = k
		wv = B
		ww = qi
		goto bf
	}
	if k == B {
		goto fc
	}
	qq = 0
	Ew = m.G1
	Ex = m.Env.PyDict_SetItemString(m, g, Ew+104136, B)
	a = m.M
	if Ex < qq {
		dl = aJ
		dm = p
		dn = k
		do = g
		dp = B
		dq = qq
		goto t
	}
fc:
	qr = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < qr {
		goto cO
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = qs
	if qs != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
cO:
	R = m.Env.PyDict_New(m)
	a = m.M
	if R != 0 {
		goto em
	}
	c2 = aJ
	c3 = p
	c4 = k
	c5 = g
	goto y
cK:
	qn = 0
	i4 = qj
	i5 = qk
	i6 = qn
	i7 = qn
	i8 = ql
	i9 = qm
	goto Z
fa:
	qg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < qg {
		goto cP
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = qh
	if qh != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
cP:
	qi = 0
	aJ = 107
	p = Fn6827(m, k)
	a = m.M
	if p != 0 {
		goto fb
	}
	qj = aJ
	qk = k
	ql = B
	qm = qi
	goto cK
en:
	EL = m.Env.PyObject_SetItem(m, g, qA, R)
	a = m.M
	qB = EL
	goto eo
ep:
	qF = 0
	qG = m.G1
	EM = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[130])))
	EN = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[148])))
	EO = m.Env.PyDict_SetItem(m, a0, EM, EN)
	a = m.M
	if EO < qF {
		i3 = qF
		goto aa
	}
	qH = 0
	qI = m.G1
	EP = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[123])))
	EQ = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[149])))
	ER = m.Env.PyDict_SetItem(m, a0, EP, EQ)
	a = m.M
	if ER < qH {
		i3 = qH
		goto aa
	}
	ib = 0
	d7 = m.G1
	ES = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[150])))
	ET = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[122])))
	EU = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[52])))
	EV = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[151])))
	a1 = Fn6829(m, d7+759152, ib, ES, ET, EU, EV)
	a = m.M
	if a1 == ib {
		i3 = ib
		goto aa
	}
	EW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+76)) = a0
	d8 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < d8 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = d8 + 1
	if d8 == 1073741823 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = d8
	if d8 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ak:
	EX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	EY = m.G9
	EZ = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(EZ)+uint32(_consts[152])))
	if EX != EY {
		goto fd
	}
	E0 = m.Env.PyDict_SetItem(m, g, qJ, a1)
	a = m.M
	qK = E0
fe:
	qL = 0
	if qL <= qK {
		goto ff
	}
	bi = 112
	bj = p
	bk = a1
	bl = k
	bm = g
	bn = qL
	goto m
fd:
	E1 = m.Env.PyObject_SetItem(m, g, qJ, a1)
	a = m.M
	qK = E1
	goto fe
ff:
	qM = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < qM {
		goto cQ
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = qN
	if qN != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
cQ:
	by = m.Env.PyDict_New(m)
	a = m.M
	if by == 0 {
		ic = 124
		id = 0
		goto bz
	}
	qO = 0
	qP = m.G1
	E2 = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[123])))
	E3 = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[117])))
	E4 = m.Env.PyDict_SetItem(m, by, E2, E3)
	a = m.M
	if E4 < qO {
		goto bh
	}
	d9 = m.G1
	E5 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[153])))
	E6 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[122])))
	E7 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[52])))
	E8 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[154])))
	a2 = Fn6829(m, d9+759168, 8, E5, E6, E7, E8)
	a = m.M
	if a2 == 0 {
		goto bh
	}
	E9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+76)) = by
	ea = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ea {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ea + 1
	if ea == 1073741823 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ea
	if ea != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
al:
	Fa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Fb = m.G9
	Fc = m.G1
	qQ = *(*int32)(unsafe.Add(a, uint32(Fc)+uint32(_consts[126])))
	if Fa != Fb {
		goto fg
	}
	Fd = m.Env.PyDict_SetItem(m, g, qQ, a2)
	a = m.M
	qR = Fd
fh:
	qS = 0
	if qS <= qR {
		goto fi
	}
	bi = 124
	bj = p
	bk = qS
	bl = k
	bm = g
	bn = a2
	goto m
fg:
	Fe = m.Env.PyObject_SetItem(m, g, qQ, a2)
	a = m.M
	qR = Fe
	goto fh
fi:
	qT = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < qT {
		goto cR
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = qU
	if qU != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
cR:
	Ff = m.G1
	Fg = *(*int32)(unsafe.Add(a, uint32(Ff)+uint32(_consts[94])))
	b7 = Fn6830(m, p, Fg, k, g)
	a = m.M
	if b7 != 0 {
		goto ek
	}
	ic = aJ
	id = 0
	goto bz
el:
	rb = 0
	gb = 146
	rc = m.G1
	Fl = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[155])))
	Fm = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[117])))
	Fn = m.Env.PyDict_SetItem(m, S, Fl, Fm)
	a = m.M
	if Fn < rb {
		jf = gb
		jg = S
		jh = rb
		goto X
	}
	rd = 0
	re = m.G1
	Fo = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[156])))
	Fp = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[117])))
	Fq = m.Env.PyDict_SetItem(m, S, Fo, Fp)
	a = m.M
	if Fq < rd {
		aR = gb
		aS = S
		aT = rd
		goto h
	}
	ig = 0
	rf = m.G1
	Fr = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[123])))
	Fs = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[117])))
	Ft = m.Env.PyDict_SetItem(m, S, Fr, Fs)
	a = m.M
	if Ft < ig {
		aR = gb
		aS = S
		aT = ig
		goto h
	}
	eb = m.G1
	Fu = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[157])))
	Fv = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[122])))
	Fw = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[52])))
	Fx = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[158])))
	bz = Fn6829(m, eb+759184, 8, Fu, Fv, Fw, Fx)
	a = m.M
	if bz == 0 {
		aR = gb
		aS = S
		aT = ig
		goto h
	}
	Fy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bz)+76)) = S
	ec = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ec {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ec + 1
	if ec == 1073741823 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ec
	if ec != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
am:
	rg = 0
	rh = m.G1
	Fz = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[52])))
	FA = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[157])))
	FB = m.Env.PyDict_SetItem(m, Fz, FA, bz)
	a = m.M
	if !(rg <= FB) {
		F = 146
		G = bz
		H = 0
		I = rg
		goto e
	}
	ri = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ri {
		goto cS
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = rj
	if rj != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
cS:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		d = 1
		c = b
		e = 150
		goto a
	}
	rk = 0
	ed = 150
	rl = m.G1
	FC = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[130])))
	FD = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[131])))
	FE = m.Env.PyDict_SetItem(m, C, FC, FD)
	a = m.M
	if FE < rk {
		dr = ed
		ds = C
		dt = rk
		goto s
	}
	rm = 0
	rn = m.G1
	FF = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[159])))
	FG = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[160])))
	FH = m.Env.PyDict_SetItem(m, C, FF, FG)
	a = m.M
	if FH < rm {
		dr = ed
		ds = C
		dt = rm
		goto s
	}
	ro = 0
	rp = m.G1
	FI = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[161])))
	FJ = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[162])))
	FK = m.Env.PyDict_SetItem(m, C, FI, FJ)
	a = m.M
	if FK < ro {
		au = ed
		av = C
		aw = ro
		goto f
	}
	ih = 0
	rq = m.G1
	FL = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[123])))
	FM = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[163])))
	FN = m.Env.PyDict_SetItem(m, C, FL, FM)
	a = m.M
	if FN < ih {
		au = ed
		av = C
		aw = ih
		goto f
	}
	ee = m.G1
	FO = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[164])))
	FP = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[122])))
	FQ = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[52])))
	FR = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[165])))
	T = Fn6829(m, ee+759200, 8, FO, FP, FQ, FR)
	a = m.M
	if T == 0 {
		au = ed
		av = C
		aw = ih
		goto f
	}
	FS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	gc = 0
	FT = m.G1
	FU = *(*int32)(unsafe.Add(a, uint32(FT)+uint32(_consts[166])))
	rr = m.Env.PyObject_CallObject(m, FU, gc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+56)) = rr
	rs = 150
	if rr == gc {
		bo = rs
		bp = C
		bq = T
		br = gc
		goto l
	}
	FV = m.G1
	FW = *(*int32)(unsafe.Add(a, uint32(FV)+uint32(_consts[157])))
	rt = Fn6822(m, FW)
	a = m.M
	if rt == 0 {
		bo = 152
		bp = C
		bq = T
		br = gc
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(T)+76)) = C
	FX = *(*int32)(unsafe.Add(a, uint32(T)+56))
	*(*int32)(unsafe.Add(a, uint32(FX)+8)) = rt
	FY = m.G2
	*(*int32)(unsafe.Add(a, uint32(T)+72)) = FY + 4266
	ef = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ef {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ef + 1
	if ef == 1073741823 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ef
	if ef != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
an:
	ru = 0
	rv = m.G1
	FZ = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[52])))
	F0 = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[164])))
	F1 = m.Env.PyDict_SetItem(m, FZ, F0, T)
	a = m.M
	if F1 < ru {
		dg = rs
		dh = T
		di = ru
		goto v
	}
	rw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < rw {
		goto cT
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = rx
	if rx != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
cT:
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai == 0 {
		d = 1
		c = b
		e = 175
		goto a
	}
	ii = 0
	gd = 175
	F2 = m.G1
	F3 = *(*int32)(unsafe.Add(a, uint32(F2)+uint32(_consts[167])))
	F4 = m.G30
	F5 = m.Env.PyDict_SetItem(m, ai, F3, F4)
	a = m.M
	if F5 < ii {
		aR = gd
		aS = ai
		aT = ii
		goto h
	}
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		aR = gd
		aS = ai
		aT = ii
		goto h
	}
	ry = 0
	rz = m.G1
	F6 = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[130])))
	F7 = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[131])))
	F8 = m.Env.PyDict_SetItem(m, U, F6, F7)
	a = m.M
	if F8 < ry {
		gw = ry
		goto H
	}
	rA = 0
	rB = m.G1
	F9 = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[168])))
	Ga = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[169])))
	Gb = m.Env.PyDict_SetItem(m, U, F9, Ga)
	a = m.M
	if Gb < rA {
		gw = rA
		goto H
	}
	rC = 0
	rD = m.G1
	Gc = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[167])))
	Gd = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[100])))
	Ge = m.Env.PyDict_SetItem(m, U, Gc, Gd)
	a = m.M
	if Ge < rC {
		gw = rC
		goto H
	}
	ij = 0
	rE = m.G1
	Gf = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[123])))
	Gg = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[170])))
	Gh = m.Env.PyDict_SetItem(m, U, Gf, Gg)
	a = m.M
	if Gh < ij {
		gw = ij
		goto H
	}
	eg = m.G1
	Gi = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[171])))
	Gj = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[122])))
	Gk = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[52])))
	Gl = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[172])))
	a3 = Fn6829(m, eg+759216, 8, Gi, Gj, Gk, Gl)
	a = m.M
	if a3 == 0 {
		eh = 0
		dA = gd
		dB = U
		dC = ai
		dD = eh
		dE = eh
		dF = eh
		dG = eh
		dH = eh
		dI = ij
		goto q
	}
	Gm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+68)) = ai
	rF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < rF {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = rF + 1
fj:
	*(*int32)(unsafe.Add(a, uint32(a3)+76)) = U
	rG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < rG {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = rG + 1
fk:
	rH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < rH {
		goto cU
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = rI
	if rI != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
cU:
	rJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < rJ {
		goto cV
	}
	rK = rJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = rK
	if rK != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
cV:
	rL = 0
	rM = m.G1
	Gn = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[52])))
	Go = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[171])))
	Gp = m.Env.PyDict_SetItem(m, Gn, Go, a3)
	a = m.M
	if !(rL <= Gp) {
		u = 175
		v = a3
		w = rL
		goto d
	}
	rN = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < rN {
		goto cW
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = rO
	if rO != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
cW:
	rP = 0
	ik = m.G1
	Gq = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[55])))
	rQ = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[173])))
	Gr = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[122])))
	D = Fn6828(m, rP, Gq, rQ, rQ, Gr)
	a = m.M
	if D == 0 {
		d = 1
		c = b
		e = 201
		goto a
	}
	a4 = m.Env.PyDict_New(m)
	a = m.M
	if a4 == 0 {
		u = 202
		v = D
		w = rP
		goto d
	}
	rR = 0
	rS = m.G1
	Gs = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[174])))
	Gt = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[131])))
	Gu = m.Env.PyDict_SetItem(m, a4, Gs, Gt)
	a = m.M
	if Gu < rR {
		iY = rR
		goto ab
	}
	rT = 0
	rU = m.G1
	Gv = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[123])))
	Gw = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[163])))
	Gx = m.Env.PyDict_SetItem(m, a4, Gv, Gw)
	a = m.M
	if Gx < rT {
		iY = rT
		goto ab
	}
	il = 0
	ei = m.G1
	Gy = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[175])))
	Gz = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[122])))
	GA = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[52])))
	GB = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[176])))
	a5 = Fn6829(m, ei+759232, il, Gy, Gz, GA, GB)
	a = m.M
	if a5 == il {
		iY = il
		goto ab
	}
	GC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+76)) = a4
	ej = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ej {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = ej + 1
	if ej == 1073741823 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = ej
	if ej != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ao:
	GD = *(*int32)(unsafe.Add(a, uint32(D)+4))
	GE = m.G9
	GF = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(GF)+uint32(_consts[177])))
	if GD != GE {
		goto fl
	}
	GG = m.Env.PyDict_SetItem(m, D, rV, a5)
	a = m.M
	rW = GG
fm:
	rX = 0
	if rX <= rW {
		goto fn
	}
	iT = 202
	iU = a5
	iV = 0
	iW = rX
	iX = D
	goto ac
fl:
	GH = m.Env.PyObject_SetItem(m, D, rV, a5)
	a = m.M
	rW = GH
	goto fm
fn:
	rY = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < rY {
		goto cX
	}
	rZ = rY + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = rZ
	if rZ != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
cX:
	a6 = m.Env.PyDict_New(m)
	a = m.M
	if a6 == 0 {
		u = 207
		v = D
		w = 0
		goto d
	}
	r0 = 0
	r1 = m.G1
	GI = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[174])))
	GJ = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[178])))
	GK = m.Env.PyDict_SetItem(m, a6, GI, GJ)
	a = m.M
	if GK < r0 {
		iR = r0
		goto ad
	}
	im = 0
	r2 = m.G1
	GL = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[123])))
	GM = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[163])))
	GN = m.Env.PyDict_SetItem(m, a6, GL, GM)
	a = m.M
	if GN < im {
		iR = im
		goto ad
	}
	ek = m.G1
	GO = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[179])))
	GP = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[122])))
	GQ = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[52])))
	GR = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[180])))
	a7 = Fn6829(m, ek+759248, 8, GO, GP, GQ, GR)
	a = m.M
	if a7 == 0 {
		iR = im
		goto ad
	}
	GS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+76)) = a6
	el = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < el {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = el + 1
	if el == 1073741823 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = el
	if el != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ap:
	GT = *(*int32)(unsafe.Add(a, uint32(D)+4))
	GU = m.G9
	GV = m.G1
	r3 = *(*int32)(unsafe.Add(a, uint32(GV)+uint32(_consts[181])))
	if GT != GU {
		goto fo
	}
	GW = m.Env.PyDict_SetItem(m, D, r3, a7)
	a = m.M
	r4 = GW
fp:
	r5 = 0
	if r5 <= r4 {
		goto fq
	}
	wc = 207
	wd = a7
	we = r5
	goto bj
fo:
	GX = m.Env.PyObject_SetItem(m, D, r3, a7)
	a = m.M
	r4 = GX
	goto fp
fq:
	r6 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < r6 {
		goto cY
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = r7
	if r7 != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
cY:
	r8 = m.G1
	GY = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[55])))
	GZ = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[173])))
	G4 = m.G8
	b8 = Fn6830(m, G4, GZ, GY, D)
	a = m.M
	if b8 == 0 {
		u = 201
		v = D
		w = 0
		goto d
	}
	Ha = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b8)
	a = m.M
	r9 = 0
	sa = m.G1
	Hb = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[52])))
	Hc = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[173])))
	Hd = m.Env.PyDict_SetItem(m, Hb, Hc, b8)
	a = m.M
	if !(r9 <= Hd) {
		wc = 201
		wd = b8
		we = r9
		goto bj
	}
	sb = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < sb {
		goto cZ
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = sc
	if sc != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
cZ:
	sd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < sd {
		goto c0
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = se
	if se != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
c0:
	sf = 232
	He = m.G1
	Hf = *(*int32)(unsafe.Add(a, uint32(He)+uint32(_consts[173])))
	em = Fn6822(m, Hf)
	a = m.M
	if em == 0 {
		d = 1
		c = b
		e = sf
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	c6 = Fn6824(m, em, b+52, -2147483648)
	a = m.M
	sg = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < sg {
		goto c1
	}
	sh = sg + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = sh
	if sh != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
c1:
	if c6 == 0 {
		d = 1
		c = b
		e = sf
		goto a
	}
	si = 0
	sj = m.G1
	Hg = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[52])))
	Hh = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[182])))
	Hi = m.Env.PyDict_SetItem(m, Hg, Hh, c6)
	a = m.M
	if !(si <= Hi) {
		u = 232
		v = c6
		w = si
		goto d
	}
	sk = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < sk {
		goto c2
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = sl
	if sl != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
c2:
	V = m.Env.PyDict_New(m)
	a = m.M
	if V == 0 {
		d = 1
		c = b
		e = 235
		goto a
	}
	ge = 235
	sm = m.G1
	Hj = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[130])))
	Hk = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[131])))
	Hl = m.Env.PyDict_SetItem(m, V, Hj, Hk)
	a = m.M
	if Hl < 0 {
		dj = ge
		dk = V
		goto u
	}
	sn = m.G1
	Hm = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[183])))
	Hn = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[169])))
	Ho = m.Env.PyDict_SetItem(m, V, Hm, Hn)
	a = m.M
	if Ho < 0 {
		dj = ge
		dk = V
		goto u
	}
	so = m.G1
	Hp = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[123])))
	Hq = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[170])))
	Hr = m.Env.PyDict_SetItem(m, V, Hp, Hq)
	a = m.M
	if Hr < 0 {
		dj = ge
		dk = V
		goto u
	}
	en = m.G1
	Hs = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[184])))
	Ht = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[122])))
	Hu = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[52])))
	Hv = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[185])))
	bA = Fn6829(m, en+759264, 8, Hs, Ht, Hu, Hv)
	a = m.M
	if bA == 0 {
		dj = ge
		dk = V
		goto u
	}
	Hw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bA)+76)) = V
	eo = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eo {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = eo + 1
	if eo == 1073741823 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = eo
	if eo != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aq:
	sp = 0
	sq = m.G1
	Hx = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[52])))
	Hy = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[184])))
	Hz = m.Env.PyDict_SetItem(m, Hx, Hy, bA)
	a = m.M
	if !(sp <= Hz) {
		bs = 235
		bt = bA
		bu = sp
		goto k
	}
	sr = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < sr {
		goto c3
	}
	ss = sr + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = ss
	if ss != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
c3:
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		d = 1
		c = b
		e = 243
		goto a
	}
	st = 0
	gf = 243
	su = m.G1
	HA = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[130])))
	HB = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[131])))
	HC = m.Env.PyDict_SetItem(m, W, HA, HB)
	a = m.M
	if HC < st {
		aR = gf
		aS = W
		aT = st
		goto h
	}
	sv = 0
	sw = m.G1
	HD = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[183])))
	HE = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[169])))
	HF = m.Env.PyDict_SetItem(m, W, HD, HE)
	a = m.M
	if HF < sv {
		aR = gf
		aS = W
		aT = sv
		goto h
	}
	in = 0
	sx = m.G1
	HG = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[123])))
	HH = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[170])))
	HI = m.Env.PyDict_SetItem(m, W, HG, HH)
	a = m.M
	if HI < in {
		aR = gf
		aS = W
		aT = in
		goto h
	}
	ep = m.G1
	HJ = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[186])))
	HK = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[122])))
	HL = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[52])))
	HM = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[187])))
	bB = Fn6829(m, ep+759280, 8, HJ, HK, HL, HM)
	a = m.M
	if bB == 0 {
		io = 0
		jo = gf
		jp = W
		jq = io
		jr = io
		js = io
		jt = in
		goto aS
	}
	HN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+76)) = W
	eq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eq {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = eq + 1
	if eq == 1073741823 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = eq
	if eq != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ar:
	sy = 0
	sz = m.G1
	HO = *(*int32)(unsafe.Add(a, uint32(sz)+uint32(_consts[52])))
	HP = *(*int32)(unsafe.Add(a, uint32(sz)+uint32(_consts[186])))
	HQ = m.Env.PyDict_SetItem(m, HO, HP, bB)
	a = m.M
	if !(sy <= HQ) {
		u = 243
		v = bB
		w = sy
		goto d
	}
	sA = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < sA {
		goto c4
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = sB
	if sB != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
c4:
	aK = m.Env.PyDict_New(m)
	a = m.M
	if aK == 0 {
		d = 1
		c = b
		e = 251
		goto a
	}
	sC = m.G1
	HR = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[188])))
	HS = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[131])))
	HT = m.Env.PyDict_SetItem(m, aK, HR, HS)
	a = m.M
	if HT < 0 {
		goto I
	}
	sD = m.G1
	HU = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[189])))
	HV = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[190])))
	HW = m.Env.PyDict_SetItem(m, aK, HU, HV)
	a = m.M
	if HW < 0 {
		goto I
	}
	sE = m.G1
	HX = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[123])))
	HY = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[163])))
	HZ = m.Env.PyDict_SetItem(m, aK, HX, HY)
	a = m.M
	if HZ < 0 {
		goto I
	}
	er = m.G1
	H0 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[191])))
	H1 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[122])))
	H2 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[52])))
	H3 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[192])))
	bC = Fn6829(m, er+759296, 8, H0, H1, H2, H3)
	a = m.M
	if bC == 0 {
		goto I
	}
	H4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC)+76)) = aK
	es = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < es {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = es + 1
	if es == 1073741823 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = es
	if es != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
as:
	sF = 0
	sG = m.G1
	H5 = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[52])))
	H6 = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[191])))
	H7 = m.Env.PyDict_SetItem(m, H5, H6, bC)
	a = m.M
	if !(sF <= H7) {
		bs = 251
		bt = bC
		bu = sF
		goto k
	}
	sH = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < sH {
		goto c5
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = sI
	if sI != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
c5:
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		d = 1
		c = b
		e = 274
		goto a
	}
	sJ = 0
	gg = 274
	sK = m.G1
	H8 = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[193])))
	H9 = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[169])))
	Ia = m.Env.PyDict_SetItem(m, X, H8, H9)
	a = m.M
	if Ia < sJ {
		aR = gg
		aS = X
		aT = sJ
		goto h
	}
	sL = 0
	sM = m.G1
	Ib = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[194])))
	Ic = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[169])))
	Id = m.Env.PyDict_SetItem(m, X, Ib, Ic)
	a = m.M
	if Id < sL {
		aR = gg
		aS = X
		aT = sL
		goto h
	}
	ip = 0
	sN = m.G1
	Ie = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[123])))
	If = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[195])))
	Ig = m.Env.PyDict_SetItem(m, X, Ie, If)
	a = m.M
	if Ig < ip {
		v9 = gg
		wa = X
		wb = ip
		goto bk
	}
	et = m.G1
	Ih = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[196])))
	Ii = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[122])))
	Ij = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[52])))
	Ik = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[197])))
	a8 = Fn6829(m, et+759312, 8, Ih, Ii, Ij, Ik)
	a = m.M
	if a8 == 0 {
		v6 = gg
		v7 = X
		v8 = ip
		goto bl
	}
	Il = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	Im = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(Im)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(a8)+64)) = iq
	sO = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < sO {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(iq))) = sO + 1
fr:
	*(*int32)(unsafe.Add(a, uint32(a8)+76)) = X
	eu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eu {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = eu + 1
	if eu == 1073741823 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = eu
	if eu != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
at:
	sP = 0
	sQ = m.G1
	In = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[52])))
	Io = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[196])))
	Ip = m.Env.PyDict_SetItem(m, In, Io, a8)
	a = m.M
	if !(sP <= Ip) {
		u = 274
		v = a8
		w = sP
		goto d
	}
	sR = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < sR {
		goto c6
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = sS
	if sS != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
c6:
	a9 = m.Env.PyDict_New(m)
	a = m.M
	if a9 == 0 {
		d = 1
		c = b
		e = 284
		goto a
	}
	sT = m.G1
	Iq = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[130])))
	Ir = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[131])))
	Is = m.Env.PyDict_SetItem(m, a9, Iq, Ir)
	a = m.M
	if Is < 0 {
		goto ae
	}
	sU = m.G1
	It = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[123])))
	Iu = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[163])))
	Iv = m.Env.PyDict_SetItem(m, a9, It, Iu)
	a = m.M
	if Iv < 0 {
		goto ae
	}
	ev = m.G1
	Iw = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[199])))
	Ix = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[122])))
	Iy = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[52])))
	Iz = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[200])))
	bD = Fn6829(m, ev+759328, 8, Iw, Ix, Iy, Iz)
	a = m.M
	if bD == 0 {
		goto ae
	}
	IA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bD)+76)) = a9
	ew = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ew {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = ew + 1
	if ew == 1073741823 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = ew
	if ew != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
au:
	sV = 0
	sW = m.G1
	IB = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[52])))
	IC = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[199])))
	ID = m.Env.PyDict_SetItem(m, IB, IC, bD)
	a = m.M
	if !(sV <= ID) {
		bs = 284
		bt = bD
		bu = sV
		goto k
	}
	sX = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < sX {
		goto c7
	}
	sY = sX + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = sY
	if sY != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
c7:
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		d = 1
		c = b
		e = 302
		goto a
	}
	sZ = 0
	gh = 302
	s0 = m.G1
	IE = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[201])))
	IF = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[202])))
	IG = m.Env.PyDict_SetItem(m, Y, IE, IF)
	a = m.M
	if IG < sZ {
		dg = gh
		dh = Y
		di = sZ
		goto v
	}
	s1 = 0
	s2 = m.G1
	IH = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[130])))
	II = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[131])))
	IJ = m.Env.PyDict_SetItem(m, Y, IH, II)
	a = m.M
	if IJ < s1 {
		dg = gh
		dh = Y
		di = s1
		goto v
	}
	ir = 0
	s3 = m.G1
	IK = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[123])))
	IL = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[163])))
	IM = m.Env.PyDict_SetItem(m, Y, IK, IL)
	a = m.M
	if IM < ir {
		v9 = gh
		wa = Y
		wb = ir
		goto bk
	}
	ex = m.G1
	IN = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[203])))
	IO = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[122])))
	IP = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[52])))
	IQ = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[204])))
	bE = Fn6829(m, ex+759344, 8, IN, IO, IP, IQ)
	a = m.M
	if bE == 0 {
		v6 = gh
		v7 = Y
		v8 = ir
		goto bl
	}
	IR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+76)) = Y
	ey = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ey {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ey + 1
	if ey == 1073741823 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ey
	if ey != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
av:
	s4 = 0
	s5 = m.G1
	IS = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[52])))
	IT = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[203])))
	IU = m.Env.PyDict_SetItem(m, IS, IT, bE)
	a = m.M
	if !(s4 <= IU) {
		u = 302
		v = bE
		w = s4
		goto d
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < s6 {
		goto c8
	}
	s7 = s6 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = s7
	if s7 != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
c8:
	aL = m.Env.PyDict_New(m)
	a = m.M
	if aL == 0 {
		d = 1
		c = b
		e = 321
		goto a
	}
	s8 = m.G1
	IV = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[201])))
	IW = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[202])))
	IX = m.Env.PyDict_SetItem(m, aL, IV, IW)
	a = m.M
	if IX < 0 {
		goto J
	}
	s9 = m.G1
	IY = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[130])))
	IZ = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[131])))
	I0 = m.Env.PyDict_SetItem(m, aL, IY, IZ)
	a = m.M
	if I0 < 0 {
		goto J
	}
	ta = m.G1
	I1 = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[123])))
	I2 = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[163])))
	I3 = m.Env.PyDict_SetItem(m, aL, I1, I2)
	a = m.M
	if I3 < 0 {
		goto J
	}
	ez = m.G1
	I4 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[205])))
	I5 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[122])))
	I6 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[52])))
	I7 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[206])))
	bF = Fn6829(m, ez+759360, 8, I4, I5, I6, I7)
	a = m.M
	if bF == 0 {
		goto J
	}
	I8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+76)) = aL
	eA = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eA {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = eA + 1
	if eA == 1073741823 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = eA
	if eA != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aw:
	tb = 0
	tc = m.G1
	I9 = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[52])))
	Ja = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[205])))
	Jb = m.Env.PyDict_SetItem(m, I9, Ja, bF)
	a = m.M
	if !(tb <= Jb) {
		bs = 321
		bt = bF
		bu = tb
		goto k
	}
	td = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < td {
		goto c9
	}
	te = td + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = te
	if te != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
c9:
	Jc = m.G1
	Jd = *(*int32)(unsafe.Add(a, uint32(Jc)+uint32(_consts[92])))
	ba = Fn6822(m, Jd)
	a = m.M
	if ba == 0 {
		goto bm
	}
	gi = 336
	ar = m.Env.PyDict_New(m)
	a = m.M
	if ar == 0 {
		tf = 0
		F = gi
		G = ba
		H = tf
		I = tf
		goto e
	}
	tg = 0
	th = m.G1
	Je = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[130])))
	Jf = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[131])))
	Jg = m.Env.PyDict_SetItem(m, ar, Je, Jf)
	a = m.M
	if Jg < tg {
		cd = gi
		ce = ba
		cf = tg
		cg = ar
		goto p
	}
	ti = 0
	tj = m.G1
	Jh = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[123])))
	Ji = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[207])))
	Jj = m.Env.PyDict_SetItem(m, ar, Jh, Ji)
	a = m.M
	if Jj < ti {
		cd = gi
		ce = ba
		cf = ti
		cg = ar
		goto p
	}
	is = 0
	eB = m.G1
	Jk = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[208])))
	Jl = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[122])))
	Jm = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[52])))
	Jn = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[209])))
	b9 = Fn6829(m, eB+759376, is, Jk, Jl, Jm, Jn)
	a = m.M
	if b9 == is {
		cd = gi
		ce = ba
		cf = is
		cg = ar
		goto p
	}
	Jo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b9)+76)) = ar
	eC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eC {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = eC + 1
	if eC == 1073741823 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = eC
	if eC != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b9
	c7 = Fn6824(m, ba, b+52, -2147483647)
	a = m.M
	tk = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < tk {
		goto da
	}
	tl = tk + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = tl
	if tl != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
da:
	tm = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < tm {
		goto db
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = tn
	if tn != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
db:
	if c7 == 0 {
		goto bm
	}
	to = 0
	tp = m.G1
	Jp = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[52])))
	Jq = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[208])))
	Jr = m.Env.PyDict_SetItem(m, Jp, Jq, c7)
	a = m.M
	if !(to <= Jr) {
		bs = 336
		bt = c7
		bu = to
		goto k
	}
	tq = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < tq {
		goto dc
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = tr
	if tr != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
dc:
	Js = m.G1
	Jt = *(*int32)(unsafe.Add(a, uint32(Js)+uint32(_consts[92])))
	aM = Fn6822(m, Jt)
	a = m.M
	if aM == 0 {
		goto bn
	}
	eD = 342
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		ts = 0
		q = eD
		r = aM
		s = ts
		t = ts
		goto c
	}
	tt = 0
	tu = m.G1
	Ju = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[130])))
	Jv = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[131])))
	Jw = m.Env.PyDict_SetItem(m, Z, Ju, Jv)
	a = m.M
	if Jw < tt {
		q = eD
		r = aM
		s = Z
		t = tt
		goto c
	}
	tv = 0
	tw = m.G1
	Jx = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[210])))
	Jy = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[211])))
	Jz = m.Env.PyDict_SetItem(m, Z, Jx, Jy)
	a = m.M
	if Jz < tv {
		q = eD
		r = aM
		s = Z
		t = tv
		goto c
	}
	tx = 0
	ty = m.G1
	JA = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[123])))
	JB = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[212])))
	JC = m.Env.PyDict_SetItem(m, Z, JA, JB)
	a = m.M
	if JC < tx {
		q = eD
		r = aM
		s = Z
		t = tx
		goto c
	}
	it = 0
	eE = m.G1
	JD = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[208])))
	JE = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[122])))
	JF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[52])))
	JG = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[213])))
	ca = Fn6829(m, eE+759392, it, JD, JE, JF, JG)
	a = m.M
	if ca == it {
		q = eD
		r = aM
		s = Z
		t = it
		goto c
	}
	JH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ca)+76)) = Z
	eF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eF {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = eF + 1
	if eF == 1073741823 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = eF
	if eF != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ca
	c8 = Fn6824(m, aM, b+52, -2147483647)
	a = m.M
	tz = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < tz {
		goto dd
	}
	tA = tz + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = tA
	if tA != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
dd:
	tB = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < tB {
		goto de
	}
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = tC
	if tC != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
de:
	if c8 == 0 {
		goto bn
	}
	tD = 0
	tE = m.G1
	JI = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[52])))
	JJ = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[208])))
	JK = m.Env.PyDict_SetItem(m, JI, JJ, c8)
	a = m.M
	if !(tD <= JK) {
		bs = 342
		bt = c8
		bu = tD
		goto k
	}
	tF = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < tF {
		goto df
	}
	tG = tF + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = tG
	if tG != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
df:
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		d = 1
		c = b
		e = 349
		goto a
	}
	tH = 0
	gj = 349
	tI = m.G1
	JL = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[130])))
	JM = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[131])))
	JN = m.Env.PyDict_SetItem(m, aa, JL, JM)
	a = m.M
	if JN < tH {
		dg = gj
		dh = aa
		di = tH
		goto v
	}
	tJ = 0
	tK = m.G1
	JO = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[210])))
	JP = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[214])))
	JQ = m.Env.PyDict_SetItem(m, aa, JO, JP)
	a = m.M
	if JQ < tJ {
		dg = gj
		dh = aa
		di = tJ
		goto v
	}
	iu = 0
	tL = m.G1
	JR = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[123])))
	JS = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[215])))
	JT = m.Env.PyDict_SetItem(m, aa, JR, JS)
	a = m.M
	if JT < iu {
		dg = gj
		dh = aa
		di = iu
		goto v
	}
	eG = m.G1
	JU = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[208])))
	JV = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[122])))
	JW = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[52])))
	JX = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[216])))
	bb = Fn6829(m, eG+759408, 8, JU, JV, JW, JX)
	a = m.M
	if bb == 0 {
		tM = 0
		iT = gj
		iU = aa
		iV = tM
		iW = tM
		iX = iu
		goto ac
	}
	JY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	JZ = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(JZ)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(bb)+64)) = iv
	tN = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < tN {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(iv))) = tN + 1
fs:
	*(*int32)(unsafe.Add(a, uint32(bb)+76)) = aa
	eH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eH {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = eH + 1
	if eH == 1073741823 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = eH
	if eH != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
az:
	tO = 0
	tP = m.G1
	J0 = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[52])))
	J1 = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[208])))
	J2 = m.Env.PyDict_SetItem(m, J0, J1, bb)
	a = m.M
	if !(tO <= J2) {
		q = 349
		r = bb
		s = 0
		t = tO
		goto c
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < tQ {
		goto dg
	}
	tR = tQ + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = tR
	if tR != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
dg:
	J3 = m.G1
	J4 = *(*int32)(unsafe.Add(a, uint32(J3)+uint32(_consts[92])))
	aN = Fn6822(m, J4)
	a = m.M
	if aN == 0 {
		goto bo
	}
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		tS = 0
		wN = 376
		wO = tS
		wP = tS
		wQ = aN
		goto bc
	}
	tT = 0
	gk = 376
	tU = m.G1
	J5 = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[130])))
	J6 = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[131])))
	J7 = m.Env.PyDict_SetItem(m, ab, J5, J6)
	a = m.M
	if J7 < tT {
		cd = gk
		ce = ab
		cf = tT
		cg = aN
		goto p
	}
	tV = 0
	tW = m.G1
	J8 = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[218])))
	J9 = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[219])))
	Ka = m.Env.PyDict_SetItem(m, ab, J8, J9)
	a = m.M
	if Ka < tV {
		cd = gk
		ce = ab
		cf = tV
		cg = aN
		goto p
	}
	tX = 0
	tY = m.G1
	Kb = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[123])))
	Kc = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[163])))
	Kd = m.Env.PyDict_SetItem(m, ab, Kb, Kc)
	a = m.M
	if Kd < tX {
		cd = gk
		ce = ab
		cf = tX
		cg = aN
		goto p
	}
	iw = 0
	eI = m.G1
	Ke = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[220])))
	Kf = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[122])))
	Kg = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[52])))
	Kh = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[221])))
	cb = Fn6829(m, eI+759424, iw, Ke, Kf, Kg, Kh)
	a = m.M
	if cb == iw {
		cd = gk
		ce = ab
		cf = iw
		cg = aN
		goto p
	}
	Ki = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cb)+76)) = ab
	eJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eJ {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = eJ + 1
	if eJ == 1073741823 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = eJ
	if eJ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cb
	c9 = Fn6824(m, aN, b+52, -2147483647)
	a = m.M
	tZ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < tZ {
		goto dh
	}
	t0 = tZ + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = t0
	if t0 != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
dh:
	t1 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < t1 {
		goto di
	}
	t2 = t1 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = t2
	if t2 != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
di:
	if c9 == 0 {
		goto bo
	}
	t3 = 0
	t4 = m.G1
	Kj = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[52])))
	Kk = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[220])))
	Kl = m.Env.PyDict_SetItem(m, Kj, Kk, c9)
	a = m.M
	if !(t3 <= Kl) {
		q = 376
		r = c9
		s = 0
		t = t3
		goto c
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < t5 {
		goto dj
	}
	t6 = t5 + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = t6
	if t6 != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
dj:
	Km = m.G1
	Kn = *(*int32)(unsafe.Add(a, uint32(Km)+uint32(_consts[92])))
	cc = Fn6822(m, Kn)
	a = m.M
	if cc == 0 {
		goto bp
	}
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		u = 384
		v = cc
		w = 0
		goto d
	}
	t7 = 0
	t8 = m.G1
	Ko = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[130])))
	Kp = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[131])))
	Kq = m.Env.PyDict_SetItem(m, aj, Ko, Kp)
	a = m.M
	if Kq < t7 {
		df = t7
		goto w
	}
	t9 = 0
	ua = m.G1
	Kr = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[193])))
	Ks = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[219])))
	Kt = m.Env.PyDict_SetItem(m, aj, Kr, Ks)
	a = m.M
	if Kt < t9 {
		df = t9
		goto w
	}
	ub = 0
	uc = m.G1
	Ku = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[218])))
	Kv = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[219])))
	Kw = m.Env.PyDict_SetItem(m, aj, Ku, Kv)
	a = m.M
	if Kw < ub {
		df = ub
		goto w
	}
	ud = 0
	ue = m.G1
	Kx = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[194])))
	Ky = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[219])))
	Kz = m.Env.PyDict_SetItem(m, aj, Kx, Ky)
	a = m.M
	if Kz < ud {
		df = ud
		goto w
	}
	uf = 0
	ug = m.G1
	KA = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[123])))
	KB = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[163])))
	KC = m.Env.PyDict_SetItem(m, aj, KA, KB)
	a = m.M
	if KC < uf {
		df = uf
		goto w
	}
	ix = 0
	eK = m.G1
	KD = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[220])))
	KE = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[122])))
	KF = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[52])))
	KG = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[222])))
	bG = Fn6829(m, eK+759440, ix, KD, KE, KF, KG)
	a = m.M
	if bG == ix {
		df = ix
		goto w
	}
	KH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	KI = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(KI)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(bG)+64)) = iy
	uh = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < uh {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(iy))) = uh + 1
ft:
	*(*int32)(unsafe.Add(a, uint32(bG)+76)) = aj
	eL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eL {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = eL + 1
	if eL == 1073741823 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = eL
	if eL != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bG
	da = Fn6824(m, cc, b+52, -2147483647)
	a = m.M
	ui = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ui {
		goto dk
	}
	uj = ui + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = uj
	if uj != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
dk:
	uk = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < uk {
		goto dl
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = ul
	if ul != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
dl:
	if da == 0 {
		goto bp
	}
	um = 0
	un = m.G1
	KJ = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[52])))
	KK = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[220])))
	KL = m.Env.PyDict_SetItem(m, KJ, KK, da)
	a = m.M
	if !(um <= KL) {
		q = 384
		r = da
		s = 0
		t = um
		goto c
	}
	uo = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < uo {
		goto dm
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = up
	if up != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
dm:
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		d = 1
		c = b
		e = 394
		goto a
	}
	uq = 0
	gl = 394
	ur = m.G1
	KM = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[130])))
	KN = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[131])))
	KO = m.Env.PyDict_SetItem(m, ac, KM, KN)
	a = m.M
	if KO < uq {
		aO = gl
		aP = ac
		aQ = uq
		goto i
	}
	us = 0
	ut = m.G1
	KP = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[224])))
	KQ = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[219])))
	KR = m.Env.PyDict_SetItem(m, ac, KP, KQ)
	a = m.M
	if KR < us {
		aO = gl
		aP = ac
		aQ = us
		goto i
	}
	iz = 0
	uu = m.G1
	KS = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[123])))
	KT = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[163])))
	KU = m.Env.PyDict_SetItem(m, ac, KS, KT)
	a = m.M
	if KU < iz {
		aO = gl
		aP = ac
		aQ = iz
		goto i
	}
	eM = m.G1
	KV = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[220])))
	KW = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[122])))
	KX = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[52])))
	KY = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[225])))
	bH = Fn6829(m, eM+759456, 8, KV, KW, KX, KY)
	a = m.M
	if bH == 0 {
		aO = gl
		aP = ac
		aQ = iz
		goto i
	}
	KZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+76)) = ac
	eN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eN {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = eN + 1
	if eN == 1073741823 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = eN
	if eN != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aC:
	uv = 0
	uw = m.G1
	K0 = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[52])))
	K1 = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[220])))
	K2 = m.Env.PyDict_SetItem(m, K0, K1, bH)
	a = m.M
	if !(uv <= K2) {
		u = 394
		v = bH
		w = uv
		goto d
	}
	ux = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ux {
		goto dn
	}
	uy = ux + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = uy
	if uy != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
dn:
	bc = m.Env.PyDict_New(m)
	a = m.M
	if bc == 0 {
		d = 1
		c = b
		e = 469
		goto a
	}
	uz = m.G1
	K3 = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[130])))
	K4 = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[131])))
	K5 = m.Env.PyDict_SetItem(m, bc, K3, K4)
	a = m.M
	if K5 < 0 {
		goto af
	}
	uA = m.G1
	K6 = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[123])))
	K7 = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[226])))
	K8 = m.Env.PyDict_SetItem(m, bc, K6, K7)
	a = m.M
	if K8 < 0 {
		goto af
	}
	eO = m.G1
	K9 = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[227])))
	La = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[122])))
	Lb = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[52])))
	Lc = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[228])))
	bI = Fn6829(m, eO+759472, 8, K9, La, Lb, Lc)
	a = m.M
	if bI == 0 {
		goto af
	}
	Ld = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+76)) = bc
	eP = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eP {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = eP + 1
	if eP == 1073741823 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = eP
	if eP != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aD:
	uB = 0
	uC = m.G1
	Le = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[52])))
	Lf = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[227])))
	Lg = m.Env.PyDict_SetItem(m, Le, Lf, bI)
	a = m.M
	if !(uB <= Lg) {
		q = 469
		r = bI
		s = 0
		t = uB
		goto c
	}
	uD = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < uD {
		goto do
	}
	uE = uD + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = uE
	if uE != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
do:
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		d = 1
		c = b
		e = 490
		goto a
	}
	uF = 0
	gm = 490
	uG = m.G1
	Lh = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[130])))
	Li = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[131])))
	Lj = m.Env.PyDict_SetItem(m, ad, Lh, Li)
	a = m.M
	if Lj < uF {
		aO = gm
		aP = ad
		aQ = uF
		goto i
	}
	uH = 0
	uI = m.G1
	Lk = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[183])))
	Ll = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[219])))
	Lm = m.Env.PyDict_SetItem(m, ad, Lk, Ll)
	a = m.M
	if Lm < uH {
		aO = gm
		aP = ad
		aQ = uH
		goto i
	}
	iA = 0
	uJ = m.G1
	Ln = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[123])))
	Lo = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[170])))
	Lp = m.Env.PyDict_SetItem(m, ad, Ln, Lo)
	a = m.M
	if Lp < iA {
		aO = gm
		aP = ad
		aQ = iA
		goto i
	}
	eQ = m.G1
	Lq = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[229])))
	Lr = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[122])))
	Ls = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[52])))
	Lt = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[230])))
	bd = Fn6829(m, eQ+759488, 8, Lq, Lr, Ls, Lt)
	a = m.M
	if bd == 0 {
		aO = gm
		aP = ad
		aQ = iA
		goto i
	}
	Lu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	Lv = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(Lv)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(bd)+64)) = iB
	uK = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < uK {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(iB))) = uK + 1
fu:
	*(*int32)(unsafe.Add(a, uint32(bd)+76)) = ad
	eR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eR {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = eR + 1
	if eR == 1073741823 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = eR
	if eR != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aE:
	uL = 0
	uM = m.G1
	Lw = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[52])))
	Lx = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[229])))
	Ly = m.Env.PyDict_SetItem(m, Lw, Lx, bd)
	a = m.M
	if !(uL <= Ly) {
		u = 490
		v = bd
		w = uL
		goto d
	}
	uN = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < uN {
		goto dp
	}
	uO = uN + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = uO
	if uO != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
dp:
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		d = 1
		c = b
		e = 506
		goto a
	}
	uP = 506
	uQ = m.G1
	Lz = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[231])))
	LA = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[59])))
	LB = m.Env.PyDict_SetItem(m, N, Lz, LA)
	a = m.M
	if LB < 0 {
		dj = uP
		dk = N
		goto u
	}
	O = m.Env.PyDict_New(m)
	a = m.M
	if O == 0 {
		dj = uP
		dk = N
		goto u
	}
	uR = 0
	gn = 506
	uS = m.G1
	LC = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[231])))
	LD = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[169])))
	LE = m.Env.PyDict_SetItem(m, O, LC, LD)
	a = m.M
	if LE < uR {
		q = gn
		r = O
		s = N
		t = uR
		goto c
	}
	uT = 0
	uU = m.G1
	LF = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[174])))
	LG = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[131])))
	LH = m.Env.PyDict_SetItem(m, O, LF, LG)
	a = m.M
	if LH < uT {
		q = gn
		r = O
		s = N
		t = uT
		goto c
	}
	iC = 0
	uV = m.G1
	LI = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[123])))
	LJ = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[170])))
	LK = m.Env.PyDict_SetItem(m, O, LI, LJ)
	a = m.M
	if LK < iC {
		q = gn
		r = O
		s = N
		t = iC
		goto c
	}
	eS = m.G1
	LL = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[232])))
	LM = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[122])))
	LN = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[52])))
	LO = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[233])))
	be = Fn6829(m, eS+759504, 8, LL, LM, LN, LO)
	a = m.M
	if be == 0 {
		q = gn
		r = O
		s = N
		t = iC
		goto c
	}
	LP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+68)) = N
	uW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < uW {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = uW + 1
fv:
	*(*int32)(unsafe.Add(a, uint32(be)+76)) = O
	uX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < uX {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = uX + 1
fw:
	uY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < uY {
		goto dq
	}
	uZ = uY + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = uZ
	if uZ != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
dq:
	u0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < u0 {
		goto dr
	}
	u1 = u0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = u1
	if u1 != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
dr:
	u2 = 0
	u3 = m.G1
	LQ = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[52])))
	LR = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[232])))
	LS = m.Env.PyDict_SetItem(m, LQ, LR, be)
	a = m.M
	if !(u2 <= LS) {
		F = 506
		G = be
		H = 0
		I = u2
		goto e
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < u4 {
		goto ds
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = u5
	if u5 != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ds:
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae == 0 {
		d = 1
		c = b
		e = 525
		goto a
	}
	u6 = 0
	gp = 525
	u7 = m.G1
	LT = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[234])))
	LU = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[117])))
	LV = m.Env.PyDict_SetItem(m, ae, LT, LU)
	a = m.M
	if LV < u6 {
		au = gp
		av = ae
		aw = u6
		goto f
	}
	u8 = 0
	u9 = m.G1
	LW = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[235])))
	LX = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[219])))
	LY = m.Env.PyDict_SetItem(m, ae, LW, LX)
	a = m.M
	if LY < u8 {
		au = gp
		av = ae
		aw = u8
		goto f
	}
	iD = 0
	va = m.G1
	LZ = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[123])))
	L0 = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[163])))
	L3 = m.Env.PyDict_SetItem(m, ae, LZ, L0)
	a = m.M
	if L3 < iD {
		iM = gp
		iN = ae
		iO = iD
		goto ag
	}
	eT = m.G1
	L5 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[231])))
	L7 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[122])))
	Ma = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[52])))
	Mb = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[236])))
	bf = Fn6829(m, eT+759520, 8, L5, L7, Ma, Mb)
	a = m.M
	if bf == 0 {
		iM = gp
		iN = ae
		iO = iD
		goto ag
	}
	Mc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bf)
	a = m.M
	Md = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(Md)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(bf)+64)) = iE
	vb = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < vb {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(iE))) = vb + 1
fx:
	*(*int32)(unsafe.Add(a, uint32(bf)+76)) = ae
	eU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eU {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = eU + 1
	if eU == 1073741823 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = eU
	if eU != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aF:
	vc = 0
	vd = m.G1
	Me = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[52])))
	Mf = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[231])))
	Mg = m.Env.PyDict_SetItem(m, Me, Mf, bf)
	a = m.M
	if !(vc <= Mg) {
		q = 525
		r = bf
		s = 0
		t = vc
		goto c
	}
	ve = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ve {
		goto dt
	}
	vf = ve + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = vf
	if vf != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
dt:
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		d = 1
		c = b
		e = 543
		goto a
	}
	vg = 0
	gq = 543
	vh = m.G1
	Mh = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[159])))
	Mi = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[237])))
	Mj = m.Env.PyDict_SetItem(m, af, Mh, Mi)
	a = m.M
	if Mj < vg {
		aO = gq
		aP = af
		aQ = vg
		goto i
	}
	vi = 0
	vj = m.G1
	Mk = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[130])))
	Ml = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[238])))
	Mm = m.Env.PyDict_SetItem(m, af, Mk, Ml)
	a = m.M
	if Mm < vi {
		aO = gq
		aP = af
		aQ = vi
		goto i
	}
	iF = 0
	vk = m.G1
	Mn = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[123])))
	Mo = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[239])))
	Mp = m.Env.PyDict_SetItem(m, af, Mn, Mo)
	a = m.M
	if Mp < iF {
		dc = gq
		dd = af
		de = iF
		goto x
	}
	eV = m.G1
	Mq = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[240])))
	Mr = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[122])))
	Ms = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[52])))
	Mt = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[241])))
	bJ = Fn6829(m, eV+759536, 8, Mq, Mr, Ms, Mt)
	a = m.M
	if bJ == 0 {
		dc = gq
		dd = af
		de = iF
		goto x
	}
	Mu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bJ)+76)) = af
	eW = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eW {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = eW + 1
	if eW == 1073741823 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = eW
	if eW != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aG:
	vl = 0
	vm = m.G1
	Mv = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[52])))
	Mw = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[240])))
	Mx = m.Env.PyDict_SetItem(m, Mv, Mw, bJ)
	a = m.M
	if !(vl <= Mx) {
		F = 543
		G = bJ
		H = 0
		I = vl
		goto e
	}
	vn = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < vn {
		goto du
	}
	vo = vn + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = vo
	if vo != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
du:
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag == 0 {
		d = 1
		c = b
		e = 561
		goto a
	}
	vp = 0
	gr = 561
	vq = m.G1
	My = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[130])))
	Mz = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[131])))
	MA = m.Env.PyDict_SetItem(m, ag, My, Mz)
	a = m.M
	if MA < vp {
		au = gr
		av = ag
		aw = vp
		goto f
	}
	vr = 0
	vs = m.G1
	MB = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[168])))
	MC = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[169])))
	MD = m.Env.PyDict_SetItem(m, ag, MB, MC)
	a = m.M
	if MD < vr {
		au = gr
		av = ag
		aw = vr
		goto f
	}
	vt = 0
	vu = m.G1
	ME = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[123])))
	MF = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[242])))
	MG = m.Env.PyDict_SetItem(m, ag, ME, MF)
	a = m.M
	if MG < vt {
		au = gr
		av = ag
		aw = vt
		goto f
	}
	iG = 0
	eX = m.G1
	MH = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[243])))
	MI = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[122])))
	MJ = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[52])))
	MK = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[244])))
	bg = Fn6829(m, eX+759552, iG, MH, MI, MJ, MK)
	a = m.M
	if bg == iG {
		iM = gr
		iN = ag
		iO = iG
		goto ag
	}
	ML = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bg)
	a = m.M
	MM = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(MM)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(bg)+64)) = iH
	vv = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < vv {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(iH))) = vv + 1
fy:
	*(*int32)(unsafe.Add(a, uint32(bg)+76)) = ag
	eY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eY {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = eY + 1
	if eY == 1073741823 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = eY
	if eY != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aH:
	vw = 0
	vx = m.G1
	MN = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[52])))
	MO = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[243])))
	MP = m.Env.PyDict_SetItem(m, MN, MO, bg)
	a = m.M
	if !(vw <= MP) {
		q = 561
		r = bg
		s = 0
		t = vw
		goto c
	}
	vy = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < vy {
		goto dv
	}
	vz = vy + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = vz
	if vz != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
dv:
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		d = 1
		c = b
		e = 576
		goto a
	}
	vA = 0
	gs = 576
	vB = m.G1
	MQ = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[201])))
	MR = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[202])))
	MS = m.Env.PyDict_SetItem(m, ah, MQ, MR)
	a = m.M
	if MS < vA {
		dc = gs
		dd = ah
		de = vA
		goto x
	}
	vC = 0
	vD = m.G1
	MT = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[130])))
	MU = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[131])))
	MV = m.Env.PyDict_SetItem(m, ah, MT, MU)
	a = m.M
	if MV < vC {
		dc = gs
		dd = ah
		de = vC
		goto x
	}
	iI = 0
	vE = m.G1
	MW = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[123])))
	MX = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[163])))
	MY = m.Env.PyDict_SetItem(m, ah, MW, MX)
	a = m.M
	if MY < iI {
		dc = gs
		dd = ah
		de = iI
		goto x
	}
	eZ = m.G1
	MZ = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[246])))
	M0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[122])))
	M1 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[52])))
	M2 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[247])))
	bK = Fn6829(m, eZ+759568, 8, MZ, M0, M1, M2)
	a = m.M
	if bK == 0 {
		dc = gs
		dd = ah
		de = iI
		goto x
	}
	M3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+76)) = ah
	e0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < e0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = e0 + 1
	if e0 == 1073741823 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = e0
	if e0 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aI:
	vF = 0
	vG = m.G1
	M4 = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[52])))
	M5 = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[246])))
	M6 = m.Env.PyDict_SetItem(m, M4, M5, bK)
	a = m.M
	if !(vF <= M6) {
		F = 576
		G = bK
		H = 0
		I = vF
		goto e
	}
	vH = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < vH {
		goto dw
	}
	vI = vH + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = vI
	if vI != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
dw:
	as = m.Env.PyDict_New(m)
	a = m.M
	if as == 0 {
		d = 1
		c = b
		e = 596
		goto a
	}
	iJ = 0
	iK = 596
	M7 = m.G1
	M8 = *(*int32)(unsafe.Add(a, uint32(M7)+uint32(_consts[248])))
	M9 = m.G5
	Na = m.Env.PyDict_SetItem(m, as, M8, M9)
	a = m.M
	if Na < iJ {
		au = iK
		av = as
		aw = iJ
		goto f
	}
	at = m.Env.PyDict_New(m)
	a = m.M
	if at == 0 {
		au = iK
		av = as
		aw = iJ
		goto f
	}
	vJ = 0
	vK = m.G1
	Nb = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[248])))
	Nc = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[249])))
	Nd = m.Env.PyDict_SetItem(m, at, Nb, Nc)
	a = m.M
	if Nd < vJ {
		gt = vJ
		goto K
	}
	vL = 0
	vM = m.G1
	Ne = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[174])))
	Nf = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[190])))
	Ng = m.Env.PyDict_SetItem(m, at, Ne, Nf)
	a = m.M
	if Ng < vL {
		gt = vL
		goto K
	}
	iL = 0
	vN = m.G1
	Nh = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[123])))
	Ni = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[250])))
	Nj = m.Env.PyDict_SetItem(m, at, Nh, Ni)
	a = m.M
	if Nj < iL {
		gt = iL
		goto K
	}
	e1 = m.G1
	Nk = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[251])))
	Nl = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[122])))
	Nm = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[52])))
	Nn = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[252])))
	bh = Fn6829(m, e1+759584, 8, Nk, Nl, Nm, Nn)
	a = m.M
	if bh == 0 {
		gt = iL
		goto K
	}
	No = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bh)+68)) = as
	vO = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < vO {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = vO + 1
fz:
	*(*int32)(unsafe.Add(a, uint32(bh)+76)) = at
	vP = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < vP {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = vP + 1
fA:
	vQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < vQ {
		goto dx
	}
	vR = vQ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = vR
	if vR != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
dx:
	vS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < vS {
		goto dy
	}
	vT = vS + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = vT
	if vT != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
dy:
	vU = 0
	vV = m.G1
	Np = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[52])))
	Nq = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[251])))
	Nr = m.Env.PyDict_SetItem(m, Np, Nq, bh)
	a = m.M
	if !(vU <= Nr) {
		u = 596
		v = bh
		w = vU
		goto d
	}
	vW = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < vW {
		goto dz
	}
	vX = vW + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = vX
	if vX != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
dz:
	db = m.Env.PyDict_New(m)
	a = m.M
	if db == 0 {
		goto b
	}
	vY = 0
	vZ = m.G1
	Ns = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[52])))
	Nt = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[253])))
	Nu = m.Env.PyDict_SetItem(m, Ns, Nt, db)
	a = m.M
	if !(vY <= Nu) {
		u = 1
		v = db
		w = vY
		goto d
	}
	v0 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < v0 {
		bv = b
		goto n
	}
	v1 = v0 + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = v1
	if v1 != 0 {
		bv = b
		goto n
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
	bv = b
	goto n
dE:
	NC = m.Env.PyErr_Occurred(m)
	a = m.M
	if NC != 0 {
		bv = c
		goto n
	}
	ND = m.G1
	NE = m.G3
	NF = *(*int32)(unsafe.Add(a, uint32(NE)))
	m.Env.PyErr_SetString(m, NF, ND+25330)
	a = m.M
	bv = c
	goto n
dG:
	yx = 0
	goto dH
}
func Fn11028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ci, gh, b, cj, aQ, ck, bh, cl, bi, cm, bj, cn, gi, gj, bk, co int32
	var bl, cp, bm, cq, aR, gk, gl, gm, gn, gp, cr, cs, bn, bo, gq, bp int32
	var bq, N, O, gr, gs, gt, gu, ct, g, d, c, z, cu, cv, gv, gw int32
	var s, cw, cx, br, cy, gx, gy, gz, gA, t, cz, cA, cB, cC, cD, cE int32
	var cF, cG, bs, gB, gC, A, cH, cI, w, gD, bt, D, gE, cJ, bu, cK int32
	var bv, cL, gF, aS, E, F, cM, cN, gG, gH, f, cO, cP, ai, cQ, gI int32
	var gJ, cR, cS, aT, cT, gK, cU, aU, cV, cW, aj, gL, gM, gN, gO, cX int32
	var cY, cZ, gP, gQ, gR, ak, c0, al, c1, bw, bx, c2, c3, j, c4, c5 int32
	var c6, by, gS, bz, P, am, c7, c8, c9, da, gT, db, gU, gV, dc, dd int32
	var e, p, de, gW, gX, gY, an, df, dg, dh, di, dj, dk, B, dl, dm int32
	var dn, gZ, g0, ao, do, dp, dq, dr, bA, ds, dt, du, dv, dw, ap, aq int32
	var ar, as, bB, dx, dy, dz, dA, g1, g2, g3, dB, at, au, av, aw, dC int32
	var ax, dD, dE, ay, dF, aV, dG, dH, dI, dJ, dK, dL, dM, dN, k, az int32
	var l, dO, g4, h, g5, G, g6, q, g7, g8, g9, aA, bC, bD, dP, dQ int32
	var bE, bF, dR, bG, ha, bH, dS, hb, dT, bI, dU, bJ, bK, dV, dW, bL int32
	var dX, hc, n, aW, hd, he, dY, dZ, d0, hf, hg, bM, aX, d1, d2, d3 int32
	var d4, d5, d6, hh, d7, hi, d8, hj, hk, Q, d9, hl, hm, H, ea, eb int32
	var ec, ed, aB, ee, ef, hn, bN, ho, aC, eg, eh, hp, hq, hr, ei, x int32
	var hs, ej, ht, ek, hu, hv, u, bO, el, em, en, hw, eo, hx, ep, hy int32
	var hz, I, eq, hA, hB, bP, bQ, er, es, et, eu, ev, J, R, ew, hC int32
	var K, ex, aD, ey, ez, eA, eB, eC, eD, eE, eF, bR, eG, eH, eI, hD int32
	var hE, aY, eJ, eK, eL, eM, eN, eO, eP, hF, hG, eQ, hH, i, hI, L int32
	var hJ, r, hK, hL, hM, aE, bS, bT, eR, eS, bU, bV, eT, bW, hN, bX int32
	var eU, hO, eV, bY, eW, bZ, b0, eX, eY, b1, eZ, hP, o, aZ, hQ, hR int32
	var e0, e1, e2, S, a0, a1, hS, hT, a2, e3, e4, e5, e6, e7, e8, a3 int32
	var hU, hV, hW, e9, v, fa, fb, hX, hY, a4, fc, fd, fe, ff, fg, fh int32
	var hZ, fi, fj, fk, fl, h0, fm, a5, fn, fo, h1, h2, h3, h4, h5, h6 int32
	var T, U, V, W, X, fp, b2, b3, b4, b5, b6, b7, b8, fq, fr, fs int32
	var b9, aF, aG, aH, aI, aJ, aK, aL, aM, aN, ft, a6, fu, fv, fw, fx int32
	var fy, fz, ca, cb, cc, fA, fB, fC, fD, fE, C, Y, cd, Z, ce, cf int32
	var aa, ab, ac, cg, ch, a7, fF, fG, a8, fH, fI, a9, fJ, fK, fL, fM int32
	var fN, fO, fP, fQ, fR, fS, fT, fU, fV, ad, ae, af, ag, ah, fW, fX int32
	var fY, fZ, f0, f1, f2, f3, y, ba, f4, f5, bb, f6, f7, bc, f8, f9 int32
	var aO, bd, h7, h8, h9, be, ga, gb, bf, gc, gd, bg, ge, gf, gg, aP int32
	var ia, ib int64
	_, _, _, _, _, _ = gm, gO, gR, g3, hT, h9
	ci = 0
	gh = m.G0
	b = gh - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	cj = m.G1
	ia = *(*int64)(unsafe.Add(a, uint32(cj)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(cj)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ib
	if l3 == ci {
		goto S
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ < 0 {
		goto g
	}
	if aQ == 0 {
		goto S
	}
	ck = l1 + l2<<2
	switch l2 {
	case 0:
		goto aO
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto aP
	default:
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aR + 9658
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR + 30144
	gk = m.G10
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_Format(m, gl, aR+122397, b+48)
	a = m.M
h:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bf == 0 {
		goto l
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gc {
		goto l
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gd
	if gd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
l:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bg == 0 {
		goto m
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ge {
		goto m
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gf
	if gf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
m:
	gg = m.G1
	Fn10781(m, gg+9612, 715, gg+884)
	a = m.M
	aP = 0
i:
	m.G0 = b + 192
	return aP
g:
	be = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if be == 0 {
		goto h
	}
	ga = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ga {
		goto h
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gb
	if gb != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bd + 9658
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bd + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bd + 30144
	h7 = m.G10
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_Format(m, h8, bd+122397, b+80)
	a = m.M
	goto g
aR:
	aO = O + 2
	goto d
aS:
	aO = O + 3
	goto d
aT:
	aO = l2 + bo
	goto d
j:
	g = *(*int32)(unsafe.Add(a, uint32(b)+120))
	d = *(*int32)(unsafe.Add(a, uint32(b)+112))
	c = *(*int32)(unsafe.Add(a, uint32(b)+116))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = z
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cu + 1
aU:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cv
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	s = m.Env.PyObject_VectorcallMethod(m, gw, b+128, int32(-2147483647), cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = s
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cw {
		goto V
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cx
	if cx != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = br
	cy = 717
	if s == br {
		fD = br
		fE = cy
		goto W
	}
	gx = m.G31
	if s == gx {
		goto X
	}
	gy = m.G30
	if s == gy {
		goto X
	}
	gz = m.G5
	if s != gz {
		goto aV
	}
X:
	gA = m.G31
	cA = base.B2i32(s == gA)
aW:
	cB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cB {
		goto Y
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cC
	if cC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Y:
	if cA == 0 {
		goto aX
	}
	cD = m.G5
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < cE {
		y = cD
		goto e
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = cE + 1
	y = cF
e:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ba == 0 {
		goto n
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < f4 {
		goto n
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = f5
	if f5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
n:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bb == 0 {
		goto o
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < f6 {
		goto o
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = f7
	if f7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
o:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bc == 0 {
		aP = y
		goto i
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < f8 {
		aP = y
		goto i
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = f9
	if f9 != 0 {
		aP = y
		goto i
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	aP = y
	goto i
Z:
	cr = 3
	cs = l2 & cr
	if cs == cr {
		bq = l2
		goto aY
	}
	bn = b + 112 + l2<<2
	bo = 0
aZ:
	gq = *(*int32)(unsafe.Add(a, uint32(bn)))
	if gq == 0 {
		goto aT
	}
	bp = bo + 1
	if cs^bp != 3 {
		bn = bn + 4
		bo = bp
		goto aZ
	}
	bq = l2 + bp
aY:
	if uint32(l2) < 3 {
		goto j
	}
	N = b + 112 + bq<<2
	O = bq
a0:
	gr = *(*int32)(unsafe.Add(a, uint32(N)))
	if gr == 0 {
		aO = O
		goto d
	}
	gs = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if gs != 0 {
		goto a1
	}
	aO = O + 1
	goto d
aO:
	gn = m.G1
	gp = Fn10947(m, l3, ck, b+128, b+112, l2, aQ, gn+9658)
	a = m.M
	if gp < 0 {
		goto g
	}
	goto Z
S:
	if l2 != 3 {
		goto aQ
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	co = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < co {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = co + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cp {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cp + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cq {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cq + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bm
	goto j
T:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	cn = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cn {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cn + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bj
	gi = m.G1
	gj = Fn10947(m, l3, ck, b+128, b+112, l2, aQ, gi+9658)
	a = m.M
	if gj < 0 {
		goto g
	}
	if 2 < uint32(l2) {
		goto j
	}
	goto Z
U:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cm {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cm + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bi
	goto T
aP:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cl {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cl + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bh
	goto U
a1:
	gt = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if gt == 0 {
		goto aR
	}
	gu = *(*int32)(unsafe.Add(a, uint32(N+12)))
	if gu == 0 {
		goto aS
	}
	ct = O + 4
	if ct != 3 {
		N = N + 16
		O = ct
		goto a0
	}
	goto j
p:
	if af == 0 {
		goto q
	}
	fW = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fW {
		goto q
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fX
	if fX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
q:
	if ae == 0 {
		goto r
	}
	fY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fY {
		goto r
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fZ
	if fZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
r:
	if ah == 0 {
		goto s
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < f0 {
		goto s
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = f1
	if f1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
s:
	if ag == 0 {
		y = ad
		goto e
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f2 {
		y = ad
		goto e
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = f3
	if f3 != 0 {
		y = ad
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	y = ad
	goto e
t:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if a7 == 0 {
		goto u
	}
	fF = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fF {
		goto u
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fG
	if fG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
u:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if a8 == 0 {
		goto v
	}
	fH = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fH {
		goto v
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fI
	if fI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
v:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if a9 == 0 {
		goto w
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fJ {
		goto w
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fK
	if fK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
w:
	if Z == 0 {
		goto x
	}
	fL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fL {
		goto x
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fM
	if fM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
x:
	if Y == 0 {
		goto y
	}
	fN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fN {
		goto y
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fO
	if fO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
y:
	if aa == 0 {
		goto z
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fP {
		goto z
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fQ
	if fQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
z:
	if ab == 0 {
		goto A
	}
	fR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fR {
		goto A
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fS
	if fS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
A:
	if ac == 0 {
		goto B
	}
	fT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fT {
		goto B
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fU
	if fU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
B:
	fV = m.G1
	Fn10781(m, fV+9612, cf, fV+884)
	a = m.M
	ad = 0
	ae = cd
	af = ce
	ag = cg
	ah = ch
	goto p
W:
	C = 0
	Y = C
	cd = C
	Z = fD
	ce = C
	cf = fE
	aa = C
	ab = C
	ac = C
	cg = C
	ch = C
	goto t
aV:
	t = 0
	cz = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if cz < t {
		Y = t
		cd = t
		Z = t
		ce = t
		cf = cy
		aa = t
		ab = t
		ac = t
		cg = t
		ch = t
		goto t
	}
	cA = cz
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g
	cG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cG {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cG + 1
a8:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bs
	gB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	A = m.Env.PyObject_VectorcallMethod(m, gC, b+128, int32(-2147483647), bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = A
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cH {
		goto aa
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cI
	if cI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	if A == 0 {
		fD = bs
		fE = 719
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gD = *(*int32)(unsafe.Add(a, uint32(w)+92))
	bt = gD
a9:
	D = *(*int32)(unsafe.Add(a, uint32(bt)))
	if D == 0 {
		goto ba
	}
	gE = m.G5
	if D != gE {
		goto bb
	}
ba:
	cJ = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if cJ != 0 {
		bt = cJ
		goto a9
	}
	bu = 0
	aS = bu
	E = bu
	F = bu
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g
	cM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cM {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cM + 1
bd:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cN
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	f = m.Env.PyObject_VectorcallMethod(m, gH, b+128, int32(-2147483647), cN)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cO {
		goto ab
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cP
	if cP != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	if f != 0 {
		goto be
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ai
	k = ai
	az = 721
	l = ai
bf:
	dO = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if dO != 0 {
		goto bg
	}
	h = 0
bh:
	g5 = m.G80
	G = *(*int32)(unsafe.Add(a, uint32(g5)))
	g6 = m.G79
	if h == G {
		goto C
	}
	q = *(*int32)(unsafe.Add(a, uint32(g6)))
	if h == q {
		goto C
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+84))
	if -1 < g8 {
		goto ac
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if g9&64 == 0 {
		goto ac
	}
	if G == 0 {
		goto bi
	}
	aA = 1
	if h == G {
		n = aA
		goto a
	}
	if h == q {
		n = aA
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if bC != 0 {
		goto bj
	}
	bD = h
bk:
	if bD == 0 {
		goto bl
	}
	dP = *(*int32)(unsafe.Add(a, uint32(bD)+128))
	if dP != G {
		bD = dP
		goto bk
	}
	n = aA
a:
	aW = n
D:
	dY = aW
bm:
	if dY == 0 {
		goto bn
	}
C:
	dZ = m.G1
	Fn10781(m, dZ+9612, az, dZ+884)
	a = m.M
	Fn10782(m, w, b+188, b+184, b+180)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = d0 + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	bM = 0
	aX = m.Env.PyObject_VectorcallMethod(m, hg, b+128, int32(-2147483646), bM)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d1 {
		goto ad
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d2
	if d2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ad:
	if aX != 0 {
		goto bp
	}
	d3 = 0
	b2 = d3
	b3 = k
	b4 = d3
	b5 = 724
	b6 = bM
	b7 = l
ae:
	b8 = 0
	aF = b2
	aG = b3
	aH = b4
	aI = b5
	aJ = b6
	aK = b8
	aL = b8
	aM = b8
	aN = b7
k:
	ft = *(*int32)(unsafe.Add(a, uint32(w)+92))
	a6 = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = aS
	if a6 == 0 {
		goto E
	}
	fu = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fu {
		goto E
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fv
	if fv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
E:
	if E == 0 {
		goto F
	}
	fw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fw {
		goto F
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fx
	if fx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
F:
	if F == 0 {
		goto G
	}
	fy = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fy {
		goto G
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fz
	if fz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
G:
	Y = aF
	cd = aG
	Z = aH
	ce = A
	cf = aI
	aa = aJ
	ab = aK
	ac = aL
	cg = aM
	ch = aN
	goto t
bb:
	cK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cK {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cK + 1
bq:
	bv = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cL {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cL + 1
br:
	gF = m.Env.PyException_GetTraceback(m, D)
	a = m.M
	aS = D
	E = bv
	F = gF
	goto bc
af:
	fA = m.G5
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < fB {
		ad = fA
		ae = ca
		af = A
		ag = cb
		ah = cc
		goto p
	}
	fC = m.G5
	*(*int32)(unsafe.Add(a, uint32(fC))) = fB + 1
	ad = fC
	ae = ca
	af = A
	ag = cb
	ah = cc
	goto p
ag:
	b9 = 0
	aF = fq
	aG = k
	aH = fr
	aI = fs
	aJ = b9
	aK = b9
	aL = b9
	aM = H
	aN = l
	goto k
ah:
	fq = c
	fr = aB
	fs = 727
	goto ag
c:
	fp = 0
	b2 = fp
	b3 = U
	b4 = V
	b5 = W
	b6 = fp
	b7 = X
	goto ae
be:
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gI = m.G21
	if cQ == gI {
		goto bs
	}
	gJ = m.G20
	if cQ != gJ {
		goto bt
	}
	cR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cR != 2 {
		aj = cR
		goto ai
	}
	cS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cT {
		cU = cS
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cT + 1
	gK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cU = gK
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cV {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cV + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aU
	bw = aT
	bx = aU
aj:
	c2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c2 {
		goto ak
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c3
	if c3 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	e = bw
	p = bx
H:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	de = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < de {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = de + 1
bw:
	gW = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gW
	gX = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	an = m.Env.PyObject_VectorcallMethod(m, gY, b+128, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = an
	df = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < df {
		goto al
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dg
	if dg != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
al:
	if an == 0 {
		goto bx
	}
	dh = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dh {
		goto am
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = di
	if di != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
am:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dk {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dk + 1
by:
	B = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = B
	dl = 733
	if B == 0 {
		U = e
		V = dj
		W = dl
		X = p
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dm {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dm + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = e
	dn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dn {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dn + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = B
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	ao = m.Env.PyObject_VectorcallMethod(m, g0, b+128, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ao
	do = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < do {
		goto an
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dp
	if dp != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	dq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dq {
		goto ao
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dr
	if dr != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ao:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bA
	if ao == bA {
		U = e
		V = bA
		W = dl
		X = p
		goto c
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ds {
		goto ap
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dt
	if dt != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ap:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = du
	Fn10759(m, E)
	a = m.M
	Fn10759(m, aS)
	a = m.M
	Fn10759(m, F)
	a = m.M
	ca = e
	cb = du
	cc = p
	goto af
aq:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dF
	aV = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if aV == dF {
		goto I
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dG {
		goto I
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dH
	if dH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
I:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dI
	if ay == dI {
		goto J
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dJ {
		goto J
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dK
	if dK != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
J:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dL
	if ax == dL {
		goto K
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dM {
		goto K
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dN
	if dN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
K:
	k = dE
	az = dD
	l = dC
	goto bf
f:
	dC = at
	ax = au
	dD = av
	dE = aw
	ay = 0
	goto aq
ar:
	dB = 0
	at = dB
	au = dB
	av = 721
	aw = da
	goto f
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c7
	dz = m.G1
	if P != 0 {
		goto bC
	}
	dA = 30144
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dz + dA
	g1 = m.G25
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, dz+59132, b+32)
	a = m.M
	goto ar
bE:
	at = p
	au = 0
	av = dv
	aw = e
	goto f
L:
	bB = 0
	dx = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dx {
		at = aq
		au = bB
		av = ar
		aw = as
		goto f
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dy
	if dy != 0 {
		at = aq
		au = bB
		av = ar
		aw = as
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	at = aq
	au = bB
	av = ar
	aw = as
	goto f
bF:
	c5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c5 {
		goto as
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c6
	if c6 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
as:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = by
	gS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(gS)+112))
	P = m.T0[bz].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = P
	if P == by {
		c7 = by
		goto bG
	}
	am = m.T0[bz].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if am != 0 {
		goto bH
	}
	c7 = 1
bG:
	c8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c8 {
		goto at
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c9
	if c9 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
at:
	da = 0
	gT = Fn10962(m)
	a = m.M
	if gT == da {
		goto bB
	}
	goto ar
au:
	c4 = 0
	ap = f
	aq = c4
	ar = 721
	as = c4
	goto L
bt:
	j = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if j != 0 {
		goto bF
	}
	goto au
bI:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ak
	c0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c0 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = c0 + 1
bJ:
	al = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = al
	c1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c1 {
		bw = ak
		bx = al
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = c1 + 1
	bw = ak
	bx = al
	goto aj
ai:
	if aj < 3 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	gL = m.G1
	gM = m.G25
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = m.Env.PyErr_Format(m, gN, gL+122481, b)
	a = m.M
	goto au
bs:
	cW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cW == 2 {
		goto bI
	}
	aj = cW
	goto ai
bK:
	cX = 0
	if aj < cX {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	cY = m.G1
	if aj == 1 {
		goto bM
	}
	cZ = 30144
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cY + cZ
	gP = m.G25
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = m.Env.PyErr_Format(m, gQ, cY+59132, b+16)
	a = m.M
bL:
	ap = f
	aq = 0
	ar = 721
	as = cX
	goto L
bM:
	cZ = 122975
	goto bN
bH:
	db = 0
	gU = m.T0[bz].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	gV = Fn10961(m, gU, 2)
	a = m.M
	if !(db <= gV) {
		dC = 0
		ax = j
		dD = 721
		dE = db
		ay = am
		goto aq
	}
	dc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dc {
		e = P
		p = am
		goto H
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dd
	if dd != 0 {
		e = P
		p = am
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = P
	p = am
	goto H
bx:
	dv = 722
	dw = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if dw == 0 {
		goto bE
	}
	ap = dw
	aq = p
	ar = dv
	as = e
	goto L
bC:
	dA = 122975
	goto bD
bg:
	g4 = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	h = g4
	goto bh
bO:
	fm = 0
	a5 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fm
	Fn10976(m, a5, b+164, b+160, b+156)
	a = m.M
	Fn10782(m, a5, b+176, b+172, b+168)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fn {
		goto av
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fo
	if fo != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
av:
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn10783(m, a5, h1, h2, h3)
	a = m.M
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn10827(m, a5, h4, h5, h6)
	a = m.M
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = T
	U = k
	V = fm
	W = 731
	X = l
	goto c
aw:
	Fn10759(m, fj)
	a = m.M
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fl
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn10759(m, h0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fl
	Fn10783(m, w, E, aS, F)
	a = m.M
	ca = k
	cb = fk
	cc = l
	goto af
bn:
	eQ = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if eQ != 0 {
		goto bP
	}
	i = 0
bQ:
	hI = m.G74
	L = *(*int32)(unsafe.Add(a, uint32(hI)))
	hJ = m.G75
	if i == L {
		goto M
	}
	r = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if i == r {
		goto M
	}
	hK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+84))
	if -1 < hL {
		goto ax
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if hM&64 == 0 {
		goto ax
	}
	if L == 0 {
		goto bR
	}
	aE = 1
	if i == L {
		o = aE
		goto b
	}
	if i == r {
		o = aE
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if bS != 0 {
		goto bS
	}
	bT = i
bT:
	if bT == 0 {
		goto bU
	}
	eR = *(*int32)(unsafe.Add(a, uint32(bT)+128))
	if eR != L {
		bT = eR
		goto bT
	}
	o = aE
b:
	aZ = o
N:
	e0 = aZ
bV:
	if e0 == 0 {
		goto bW
	}
M:
	e1 = m.G1
	Fn10781(m, e1+9612, az, e1+884)
	a = m.M
	Fn10782(m, w, b+180, b+184, b+188)
	a = m.M
	e2 = m.Env.PyThreadState_Get(m)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+188))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if a1 == 0 {
		goto ay
	}
	hS = *(*int32)(unsafe.Add(a, uint32(a1)+20))
	if hS == S {
		goto ay
	}
	hT = m.Env.PyException_SetTraceback(m, a1, S)
	a = m.M
ay:
	a2 = *(*int32)(unsafe.Add(a, uint32(e2)+88))
	*(*int32)(unsafe.Add(a, uint32(e2)+88)) = a1
	if a2 == 0 {
		goto O
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < e3 {
		goto O
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = e4
	if e4 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
O:
	if a0 == 0 {
		goto P
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e5 {
		goto P
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = e6
	if e6 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
P:
	if S == 0 {
		goto Q
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e7 {
		goto Q
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = e8
	if e8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Q:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a3
	U = k
	V = a3
	W = 729
	X = l
	goto c
ac:
	hd = m.Env.PyErr_GivenExceptionMatches(m, h, G)
	a = m.M
	if hd != 0 {
		goto C
	}
	he = m.Env.PyErr_GivenExceptionMatches(m, h, q)
	a = m.M
	dY = he
	goto bm
bi:
	dT = 1
	if h == q {
		n = dT
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if bI == 0 {
		goto bX
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if 1 <= dU {
		goto bY
	}
	aW = 0
	goto D
bl:
	ha = m.G14
	if G == ha {
		n = aA
		goto a
	}
	bH = h
bZ:
	if bH == 0 {
		goto b0
	}
	dS = *(*int32)(unsafe.Add(a, uint32(bH)+128))
	if dS != q {
		bH = dS
		goto bZ
	}
	n = aA
	goto a
bj:
	dQ = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	if !(1 <= dQ) {
		aW = 0
		goto D
	}
	bE = bC + 16
	bF = dQ + -1
b1:
	dR = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = base.B2i32(dR == G) | base.B2i32(dR == q)
	if bG != 0 {
		n = bG
		goto a
	}
	if bF != 0 {
		bE = bE + 4
		bF = bF + -1
		goto b1
	}
	n = bG
	goto a
b0:
	hb = m.G14
	aW = base.B2i32(q == hb)
	goto D
bX:
	bL = h
b2:
	if bL == 0 {
		goto b3
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bL)+128))
	if dX != q {
		bL = dX
		goto b2
	}
	n = dT
	goto a
bY:
	bJ = bI + 16
	bK = dU + -1
b4:
	dV = *(*int32)(unsafe.Add(a, uint32(bJ)))
	dW = base.B2i32(dV == q)
	if dV == q {
		n = dW
		goto a
	}
	if bK != 0 {
		bJ = bJ + 4
		bK = bK + -1
		goto b4
	}
	n = dW
	goto a
b3:
	hc = m.G14
	n = base.B2i32(q == hc)
	goto a
bp:
	d4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < d4 {
		goto az
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = d5
	if d5 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
az:
	d6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d6 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = d6 + 1
b5:
	hh = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[262])))
	hi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(hi)+72))
	if d8 == 0 {
		goto b6
	}
	hj = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, d, d7)
	a = m.M
	Q = hj
b7:
	d9 = 725
	if Q != 0 {
		goto b8
	}
	b2 = 0
	b3 = k
	b4 = d
	b5 = d9
	b6 = bM
	b7 = l
	goto ae
b6:
	hk = m.Env.PyObject_GetAttr(m, d, d7)
	a = m.M
	Q = hk
	goto b7
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	hl = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	H = m.Env.PyObject_VectorcallMethod(m, hm, b+128, int32(-2147483643), int32(0))
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ea {
		goto aA
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eb
	if eb != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aA:
	ec = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ec {
		goto aB
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ed
	if ed != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aB:
	aB = 0
	if H == aB {
		U = k
		V = aB
		W = d9
		X = l
		goto c
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ee {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ee + 1
b9:
	ef = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[264])))
	bN = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[265])))
	ho = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, hn, bN, ho)
	a = m.M
	if aC == 0 {
		goto ca
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eg {
		x = aC
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = eg + 1
	x = aC
aC:
	hs = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[266])))
	ht = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(ht)+72))
	if ek == 0 {
		goto cb
	}
	hu = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, x, ej)
	a = m.M
	u = hu
cc:
	bO = 727
	if u != 0 {
		goto cd
	}
	el = 0
	aF = c
	aG = k
	aH = aB
	aI = bO
	aJ = el
	aK = x
	aL = el
	aM = H
	aN = l
	goto k
ca:
	eh = m.Env.PyErr_Occurred(m)
	a = m.M
	if eh == 0 {
		goto ce
	}
	hp = m.G11
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = m.Env.PyErr_GivenExceptionMatches(m, eh, hq)
	a = m.M
	if hr == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	ei = Fn10802(m, bN)
	a = m.M
	if ei == 0 {
		goto ah
	}
	x = ei
	goto aC
cb:
	hv = m.Env.PyObject_GetAttr(m, x, ej)
	a = m.M
	u = hv
	goto cc
cd:
	em = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < em {
		goto aD
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = en
	if en != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aD:
	hw = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[267])))
	hx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(hx)+72))
	if ep == 0 {
		goto cf
	}
	hy = m.T0[ep].(func(*base.Module, int32, int32) int32)(m, d, eo)
	a = m.M
	I = hy
cg:
	if I != 0 {
		goto ch
	}
	eq = 0
	aF = c
	aG = k
	aH = aB
	aI = bO
	aJ = eq
	aK = eq
	aL = u
	aM = H
	aN = l
	goto k
cf:
	hz = m.Env.PyObject_GetAttr(m, d, eo)
	a = m.M
	I = hz
	goto cg
ch:
	hA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hB = m.G43
	if hA == hB {
		goto ci
	}
	ev = -2147483646
	J = 0
	R = u
	ew = b + 128 | 4
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = J
	hC = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[268])))
	if K == 0 {
		eG = J
		eH = I
		eI = R
		goto ck
	}
	ex = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ex {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ex + 1
cl:
	aD = m.Env.PyObject_Vectorcall(m, R, ew, ev, K)
	a = m.M
	if J == 0 {
		goto R
	}
	ey = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ey {
		goto R
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ez
	if ez != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
R:
	eA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eA {
		goto aE
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eB
	if eB != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aE:
	eC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eC {
		goto aF
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eD
	if eD != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aF:
	eE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eE {
		goto aG
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eF
	if eF != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aG:
	if aD != 0 {
		goto cm
	}
	bR = 0
	eG = bR
	eH = bR
	eI = bR
ck:
	aF = c
	aG = k
	aH = 0
	aI = bO
	aJ = eG
	aK = eH
	aL = eI
	aM = H
	aN = l
	goto k
ci:
	bP = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	er = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < er {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = er + 1
cn:
	es = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < es {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = es + 1
co:
	et = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < et {
		goto aH
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eu
	if eu != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aH:
	ev = 3
	J = bQ
	R = bP
	ew = b + 128
	goto cj
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aD
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	aY = m.Env.PyObject_VectorcallMethod(m, hE, b+128, int32(-2147483646), int32(0))
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eJ {
		goto aI
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eK
	if eK != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aI:
	eL = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eL {
		goto aJ
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eM
	if eM != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aJ:
	if aY == 0 {
		eN = 0
		fq = eN
		fr = eN
		fs = 726
		goto ag
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eO {
		goto aK
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eP
	if eP != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aK:
	hF = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn10759(m, hF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	hG = *(*int32)(unsafe.Add(a, uint32(b)+184))
	fj = hG
	fk = H
	goto aw
bP:
	hH = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	i = hH
	goto bQ
bW:
	hU = m.G70
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = Fn10780(m, w, hV)
	a = m.M
	if hW != 0 {
		goto cp
	}
	U = k
	V = 0
	W = az
	X = l
	goto c
ax:
	hQ = m.Env.PyErr_GivenExceptionMatches(m, i, L)
	a = m.M
	if hQ != 0 {
		goto M
	}
	hR = m.Env.PyErr_GivenExceptionMatches(m, i, r)
	a = m.M
	e0 = hR
	goto bV
bR:
	eV = 1
	if i == r {
		o = eV
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if bY == 0 {
		goto cq
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	if 1 <= eW {
		goto cr
	}
	aZ = 0
	goto N
bU:
	hN = m.G14
	if L == hN {
		o = aE
		goto b
	}
	bX = i
cs:
	if bX == 0 {
		goto ct
	}
	eU = *(*int32)(unsafe.Add(a, uint32(bX)+128))
	if eU != r {
		bX = eU
		goto cs
	}
	o = aE
	goto b
bS:
	eS = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	if !(1 <= eS) {
		aZ = 0
		goto N
	}
	bU = bS + 16
	bV = eS + -1
cu:
	eT = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = base.B2i32(eT == L) | base.B2i32(eT == r)
	if bW != 0 {
		o = bW
		goto b
	}
	if bV != 0 {
		bU = bU + 4
		bV = bV + -1
		goto cu
	}
	o = bW
	goto b
ct:
	hO = m.G14
	aZ = base.B2i32(r == hO)
	goto N
cq:
	b1 = i
cv:
	if b1 == 0 {
		goto cw
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(b1)+128))
	if eZ != r {
		b1 = eZ
		goto cv
	}
	o = eV
	goto b
cr:
	bZ = bY + 16
	b0 = eW + -1
cx:
	eX = *(*int32)(unsafe.Add(a, uint32(bZ)))
	eY = base.B2i32(eX == r)
	if eX == r {
		o = eY
		goto b
	}
	if b0 != 0 {
		bZ = bZ + 4
		b0 = b0 + -1
		goto cx
	}
	o = eY
	goto b
cw:
	hP = m.G14
	o = base.B2i32(r == hP)
	goto b
cp:
	e9 = m.G1
	Fn10781(m, e9+9612, az, e9+884)
	a = m.M
	Fn10782(m, w, b+188, b+184, b+180)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+184))
	fa = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fa {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = fa + 1
cy:
	fb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fb {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fb + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = v
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	a4 = m.Env.PyObject_VectorcallMethod(m, hY, b+128, int32(-2147483646), int32(0))
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fc {
		goto aL
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fd
	if fd != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aL:
	if a4 == 0 {
		goto bO
	}
	fe = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fe {
		goto aM
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ff
	if ff != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aM:
	fg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fg {
		goto aN
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fh
	if fh != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aN:
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn10759(m, hZ)
	a = m.M
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fi
	fj = v
	fk = fi
	goto aw
}
