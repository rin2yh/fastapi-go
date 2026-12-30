//go:build !arm64 && !amd64

package p16

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p15"
	"unsafe"
)

func Fn4565(m *base.Module, l0 int32) int32 {
	a := m.M
	var v8, b, v9, iE, wa, wb, wc, iF, iG, fQ, gW, iH, iI, iJ, iK, iL int32
	var iM, gX, wd, we, wf, wg, gY, iN, gZ, iO, wh, iP, g0, wi, iQ, wj int32
	var iR, iS, iT, iU, iV, iW, iX, g1, aa, dA, iY, iZ, g2, wk, wl, cA int32
	var fR, ce, wm, wn, i0, i1, wo, i2, i3, g3, dB, wp, wq, g4, fS, g5 int32
	var g6, fT, fU, g7, g8, fV, g9, wr, i4, i5, fW, ws, fX, i6, i7, wt int32
	var i8, i9, ha, fY, ja, wu, jb, jc, hb, hc, jd, je, jf, jg, jh, hd int32
	var ji, wv, ww, wx, jj, cf, wy, jk, dC, wz, jl, wA, jm, wB, jn, wC int32
	var jo, jp, wD, dD, dE, jq, jr, js, jt, ju, wE, jv, wF, wG, wH, wI int32
	var jw, dF, jx, jy, jz, jA, wJ, wK, jB, wL, wM, he, wN, jC, jD, jE int32
	var jF, jG, wO, wP, hf, wQ, jH, wR, hg, wS, jI, jJ, jK, hh, jL, jM int32
	var hi, jN, jO, jP, jQ, wT, wU, wV, hj, wW, wX, wY, wZ, hk, w0, w1 int32
	var jR, w2, w3, w4, w5, w6, w7, w8, w9, xa, xb, xc, xd, xe, xf, xg int32
	var xh, xi, xj, xk, xl, xm, xn, xo, xp, xq, xr, xs, xt, xu, xv, xw int32
	var xx, xy, xz, fZ, xA, xB, cB, jS, xC, xD, xE, jT, jU, dG, hl, xF int32
	var xG, cC, jV, xH, xI, xJ, jW, jX, hm, xK, xL, cD, jY, xM, xN, xO int32
	var jZ, j0, bj, xP, xQ, xR, xS, xT, xU, cE, cg, xV, xW, xX, xY, xZ int32
	var hn, j1, cF, x0, x1, x2, j2, j3, j4, j5, j6, f0, x3, x4, x5, L int32
	var f1, j7, j8, j9, bk, ka, cG, kb, x6, x7, x8, kc, kd, cH, ke, x9 int32
	var ya, yb, kf, kg, cI, kh, yc, yd, ye, ki, kj, cJ, kk, yf, yg, yh int32
	var kl, km, kn, ko, kp, kq, yi, aX, kr, ks, f2, kt, cK, ku, yj, yk int32
	var yl, kv, kw, cL, kx, ym, yn, yo, ky, kz, kA, kB, kC, yp, kD, yq int32
	var ch, kE, yr, kF, cM, kG, ys, yt, yu, kH, kI, kJ, kK, kL, yv, ho int32
	var yw, ci, kM, yx, kN, cN, kO, yy, yz, yA, kP, kQ, kR, kS, bl, yB int32
	var yC, yD, yE, yF, yG, yH, cO, cj, yI, yJ, yK, yL, yM, yN, hp, kT int32
	var cP, yO, yP, yQ, kU, kV, kW, kX, kY, kZ, yR, k0, yS, ck, k1, yT int32
	var k2, cQ, k3, yU, yV, yW, k4, k5, k6, k7, k8, yX, k9, yY, cl, la int32
	var yZ, lb, cR, lc, y0, y1, y2, ld, le, lf, lg, lh, y3, hq, y4, cm int32
	var li, y5, lj, cS, lk, y6, y7, y8, ll, lm, ln, lo, D, y9, za, zb int32
	var zc, zd, ze, zf, zg, zh, zi, zj, zk, zl, zm, zn, cT, E, zo, zp int32
	var zq, zr, zs, zt, zu, zv, zw, zx, zy, zz, zA, zB, hr, lp, cU, zC int32
	var zD, zE, lq, lr, ls, lt, lu, lv, zF, f3, zG, cn, lw, zH, lx, cV int32
	var ly, zI, zJ, zK, lz, lA, lB, lC, cW, zL, zM, zN, zO, zP, zQ, B int32
	var dH, lD, lE, lF, lG, aY, lH, cX, lI, zR, zS, zT, lJ, lK, cY, lL int32
	var zU, zV, zW, lM, lN, cZ, lO, zX, zY, zZ, lP, lQ, c0, lR, z0, z1 int32
	var z2, lS, lT, c1, lU, z3, z4, z5, lV, lW, lX, lY, bm, z6, z7, z8 int32
	var z9, Aa, Ab, Ac, c2, co, Ad, Ae, Af, Ag, Ah, Ai, hs, lZ, c3, Aj int32
	var Ak, Al, l1, l2, l3, l4, l5, l6, Am, l7, An, cp, l8, Ao, l9, c4 int32
	var ma, Ap, Aq, Ar, mb, mc, md, me, mf, As, mg, At, cq, mh, Au, mi int32
	var c5, mj, Av, Aw, Ax, mk, ml, mm, mn, mo, Ay, dI, Az, cr, mp, AA int32
	var mq, c6, mr, AB, AC, AD, ms, mt, mu, mv, ht, AE, AF, AG, aZ, mw int32
	var mx, f4, my, c7, mz, AH, AI, AJ, mA, mB, c8, mC, AK, AL, AM, mD int32
	var mE, mF, mG, hu, AN, AO, AP, a0, mH, mI, f5, mJ, c9, mK, AQ, AR int32
	var AS, mL, mM, da, mN, AT, AU, AV, mO, mP, mQ, mR, cs, AW, AX, AY int32
	var AZ, db, dc, A0, A1, A2, hv, mS, dd, A3, A4, A5, mT, mU, mV, mW int32
	var mX, mY, A6, mZ, A7, ct, m0, A8, m1, de, m2, A9, Ba, Bb, m3, m4 int32
	var m5, m6, m7, Bc, m8, Bd, cu, m9, Be, na, df, nb, Bf, Bg, Bh, nc int32
	var nd, ne, nf, ng, Bi, nh, Bj, cv, ni, Bk, Bl, dg, nj, nk, Bm, Bn int32
	var Bo, nl, nm, nn, no, np, Bp, f6, Bq, cw, nq, Br, nr, dh, ns, Bs int32
	var Bt, Bu, nt, nu, nv, nw, dJ, Bv, Bw, Bx, By, C, dK, nx, ny, nz int32
	var nA, a1, nB, di, nC, Bz, BA, BB, nD, nE, dj, nF, BC, BD, BE, nG int32
	var nH, dk, nI, BF, BG, BH, nJ, nK, dl, nL, BI, BJ, BK, nM, nN, dm int32
	var nO, BL, BM, BN, nP, nQ, nR, nS, hw, BO, BP, BQ, a2, nT, nU, f7 int32
	var nV, dn, nW, BR, BS, BT, nX, nY, do, nZ, BU, BV, BW, n0, n1, n2 int32
	var n3, n4, BX, n5, BY, cx, n6, BZ, n7, dp, n8, B0, B1, B2, n9, oa int32
	var ob, oc, od, B3, oe, B4, cy, of, B5, og, dq, oh, B6, B7, B8, oi int32
	var oj, ok, ol, om, B9, k, Ca, cz, on, Cb, oo, dr, op, Cc, Cd, Ce int32
	var oq, or, os, ot, hx, Cf, Cg, Ch, Ci, hy, Cj, Ck, Cl, Cm, hz, Cn int32
	var Co, Cp, Cq, hA, Cr, Cs, Ct, Cu, a4, ou, ov, ow, Cv, Cw, Cx, f8 int32
	var dL, Cy, Cz, CA, CB, bn, CC, dM, ox, oy, CD, CE, CF, oz, oA, au int32
	var oB, hB, oC, CG, CH, CI, oD, oE, CJ, CK, CL, f9, dN, CM, CN, CO int32
	var CP, bo, CQ, dO, oF, oG, CR, CS, CT, oH, oI, ab, oJ, ga, oK, CU int32
	var CV, CW, oL, oM, CX, CY, CZ, oN, oO, C0, C1, C2, gb, dP, C3, C4 int32
	var C5, C6, bp, C7, dQ, oP, oQ, C8, C9, Da, oR, oS, ac, oT, gc, oU int32
	var Db, Dc, Dd, oV, oW, De, Df, Dg, oX, oY, Dh, Di, Dj, gd, dR, Dk int32
	var Dl, Dm, Dn, bq, Do, dS, oZ, o0, Dp, Dq, Dr, o1, o2, av, o3, hC int32
	var o4, Ds, Dt, Du, o5, o6, Dv, Dw, Dx, ge, dT, Dy, Dz, DA, DB, br int32
	var DC, dU, o7, o8, DD, DE, DF, o9, pa, aw, pb, hD, pc, DG, DH, DI int32
	var pd, pe, DJ, DK, DL, gf, dV, DM, DN, DO, DP, bs, DQ, dW, pf, pg int32
	var DR, DS, DT, ph, pi, ax, pj, hE, pk, DU, DV, DW, pl, pm, DX, DY int32
	var DZ, gg, dX, D0, D1, D2, D3, bt, D4, dY, pn, po, D5, D6, D7, pp int32
	var pq, ay, pr, hF, ps, D8, D9, Ea, pt, pu, Eb, Ec, Ed, gh, dZ, Ee int32
	var Ef, Eg, Eh, bu, Ei, d0, pv, pw, Ej, Ek, El, px, py, az, pz, hG int32
	var pA, Em, En, Eo, pB, pC, Ep, Eq, Er, gi, d1, Es, Et, Eu, Ev, bv int32
	var Ew, d2, pD, pE, Ex, Ey, Ez, pF, pG, aA, pH, hH, pI, EA, EB, EC int32
	var pJ, pK, ED, EE, EF, gj, d3, EG, EH, EI, EJ, bw, EK, d4, pL, pM int32
	var EL, EM, EN, pN, pO, aB, pP, hI, pQ, EO, EP, EQ, pR, pS, ER, ES int32
	var ET, gk, d5, EU, EV, EW, EX, bx, EY, d6, pT, pU, EZ, E0, E1, pV int32
	var pW, ad, pX, gl, pY, E2, E3, E4, pZ, p0, E5, E6, E7, p1, p2, E8 int32
	var E9, Fa, hJ, d7, Fb, Fc, Fd, Fe, by, p3, Ff, d8, p4, p5, Fg, Fh int32
	var Fi, p6, p7, aC, p8, hK, p9, Fj, Fk, Fl, qa, qb, Fm, Fn, Fo, gm int32
	var d9, Fp, Fq, Fr, Fs, bz, Ft, ea, hL, qc, Fu, Fv, Fw, qd, qe, Fx int32
	var Fy, ao, Fz, FA, aD, gn, FB, FC, aE, FD, FE, aF, hM, FF, FG, aG int32
	var qf, FH, FI, aH, qg, F, FJ, qh, qi, qj, FK, qk, ql, FL, qm, qn int32
	var FM, qo, qp, FN, qq, qr, FO, qs, qt, qu, FP, FQ, FR, qv, qw, aI int32
	var hN, qx, FS, FT, FU, qy, FV, FW, FX, eb, hO, FY, FZ, F0, F1, bA int32
	var F2, ec, qz, F3, F4, F5, qA, qB, qC, F6, F7, ed, ds, qD, qE, qF int32
	var F8, F9, Ga, qG, qH, a5, qI, Gb, Gc, Gd, qJ, Ge, Gf, Gg, ee, hP int32
	var Gh, Gi, Gj, Gk, bB, Gl, ef, qK, qL, Gm, Gn, Go, qM, qN, N, eg int32
	var qO, Gp, Gq, Gr, qP, Gs, Gt, Gu, qQ, Gv, Gw, Gx, qR, Gy, Gz, GA int32
	var eh, hQ, GB, GC, GD, GE, bC, GF, ei, qS, GG, GH, GI, qT, qU, O int32
	var GJ, GK, GL, GM, GN, GO, GP, GQ, GR, GS, GT, GU, GV, GW, GX, GY int32
	var GZ, G4, G8, G9, Ha, Hb, Hc, Hd, G, qV, He, Hf, Hg, qW, Hh, Hi int32
	var Hj, qX, Hk, Hl, Hm, qY, Hn, Ho, Hp, qZ, Hq, Hr, Hs, q0, Ht, Hu int32
	var Hv, q1, Hw, Hx, Hy, q2, Hz, HA, HB, q3, HC, HD, HE, ej, hR, HF int32
	var HG, HH, HI, a6, HJ, q4, q5, q6, q7, q8, q9, ra, HK, HL, HM, rb int32
	var rc, P, ek, rd, HN, HO, HP, re, HQ, HR, HS, rf, HT, HU, HV, rg int32
	var HW, HX, HY, el, hS, HZ, H0, H1, H2, bD, H3, em, hT, rh, H4, H5 int32
	var H6, ri, rj, rk, H7, H8, ae, gp, a3, rl, H9, Ia, Ib, rm, Ic, Id int32
	var Ie, rn, If, Ig, Ih, Ii, Ij, Ik, ro, Il, Im, rp, rq, rr, rs, In int32
	var Io, bE, Ip, Iq, Ir, en, rt, dt, ru, rv, rw, Is, It, Iu, rx, ry int32
	var rz, rA, rB, rC, H, du, rD, Iv, Iw, Ix, rE, Iy, Iz, IA, rF, IB int32
	var IC, ID, rG, IE, IF, IG, rH, IH, II, IJ, eo, hU, IK, IL, IM, IN int32
	var bF, IO, ep, rI, IP, IQ, IR, rJ, rK, af, gq, rL, IS, IT, IU, rM int32
	var IV, IW, IX, rN, IY, IZ, I0, eq, hV, I1, I2, I3, I4, bG, I5, er int32
	var rO, rP, I6, I7, I8, rQ, rR, I, dv, rS, I9, Ja, Jb, rT, Jc, Jd int32
	var Je, rU, Jf, Jg, Jh, rV, Ji, Jj, Jk, rW, Jl, Jm, Jn, es, Jo, rX int32
	var Jp, Jq, Jr, bH, Js, et, rY, Jt, Ju, Jv, rZ, r0, r1, Jw, Jx, ap int32
	var J, dw, r2, Jy, Jz, JA, r3, JB, JC, JD, r4, JE, JF, JG, r5, JH int32
	var JI, JJ, r6, JK, JL, JM, JN, JO, JP, r7, JQ, JR, r8, r9, sa, sb int32
	var JS, JT, a7, JU, sc, JV, JW, eu, sd, dx, se, sf, sg, JX, JY, JZ int32
	var sh, si, sj, sk, sl, sm, o, aq, sn, J0, J1, J2, so, J3, J4, J5 int32
	var sp, J6, J7, J8, sq, J9, Ka, Kb, sr, Kc, Kd, Ke, ss, Kf, Kg, Kh int32
	var st, Ki, Kj, Kk, su, Kl, Km, Kn, sv, Ko, Kp, Kq, sw, Kr, Ks, Kt int32
	var sx, Ku, Kv, Kw, ev, Kx, sy, Ky, Kz, KA, ag, KB, hW, KC, KD, sz int32
	var sA, KE, KF, sB, KG, KH, ew, sC, KI, KJ, KK, sD, sE, K, dy, sF int32
	var KL, KM, KN, sG, KO, KP, KQ, sH, KR, KS, KT, sI, KU, KV, KW, sJ int32
	var KX, KY, KZ, ex, hX, K0, K1, K2, K3, bI, K4, ey, sK, K5, K6, K7 int32
	var sL, sM, aJ, hY, sN, K8, K9, La, sO, Lb, Lc, Ld, ez, hZ, Le, Lf int32
	var Lg, Lh, bJ, Li, eA, sP, sQ, Lj, Lk, Ll, sR, sS, aK, h0, sT, Lm int32
	var Ln, Lo, sU, Lp, Lq, Lr, eB, h1, Ls, Lt, Lu, Lv, bK, Lw, eC, sV int32
	var Lx, Ly, Lz, sW, sX, Q, eD, sY, LA, LB, LC, sZ, LD, LE, LF, s0 int32
	var LG, LH, LI, s1, LJ, LK, LL, eE, h2, LM, LN, LO, LP, bL, LQ, eF int32
	var s2, s3, LR, LS, LT, s4, s5, ah, gr, s6, LU, LV, LW, s7, LX, LY int32
	var LZ, s8, L0, L3, L5, eG, h3, L7, Ma, Mb, Mc, bM, Md, eH, s9, Me int32
	var Mf, Mg, ta, tb, R, eI, tc, Mh, Mi, Mj, td, Mk, Ml, Mm, te, Mn int32
	var Mo, Mp, tf, Mq, Mr, Ms, eJ, h4, Mt, Mu, Mv, Mw, bN, Mx, eK, tg int32
	var th, My, Mz, MA, ti, tj, ai, gs, tk, MB, MC, MD, tl, ME, MF, MG int32
	var tm, MH, MI, MJ, eL, h5, MK, ML, MM, MN, bO, MO, eM, tn, MP, MQ int32
	var MR, to, tp, aL, h6, tq, MS, MT, MU, tr, MV, MW, MX, eN, h7, MY int32
	var MZ, M0, M1, bP, M2, eO, ts, tt, M3, M4, M5, tu, tv, aM, h8, tw int32
	var M6, M7, M8, tx, M9, Na, Nb, eP, h9, Nc, Nd, Ne, Nf, bQ, Ng, eQ int32
	var ty, Nh, Ni, Nj, tz, tA, aj, gt, tB, Nk, Nl, Nm, tC, Nn, No, Np int32
	var tD, Nq, Nr, Ns, eR, ia, Nt, Nu, Nv, Nw, bR, Nx, eS, tE, tF, Ny int32
	var Nz, NA, tG, tH, aN, ib, tI, NB, NC, ND, tJ, NE, NF, NG, eT, ic int32
	var NH, NI, NJ, NK, bS, NL, eU, tK, NM, NN, NO, tL, tM, aO, id, tN int32
	var NP, NQ, NR, tO, NS, NT, NU, eV, ie, NV, NW, NX, NY, bT, NZ, eW int32
	var tP, tQ, N0, N1, N2, tR, tS, aP, ig, tT, N3, N4, N5, tU, N6, N7 int32
	var N8, eX, ih, N9, Oa, Ob, Oc, bU, Od, eY, tV, Oe, Of, Og, tW, tX int32
	var ak, gu, tY, Oh, Oi, Oj, tZ, Ok, Ol, Om, t0, On, Oo, Op, eZ, ii int32
	var Oq, Or, Os, Ot, bV, Ou, e0, t1, t2, Ov, Ow, Ox, t3, t4, aQ, ij int32
	var t5, Oy, Oz, OA, t6, OB, OC, OD, e1, OE, t7, OF, OG, OH, bW, OI int32
	var e2, t8, OJ, OK, OL, t9, ua, al, gv, ub, OM, ON, OO, uc, OP, OQ int32
	var OR, ud, OS, OT, OU, e3, OV, ue, OW, OX, OY, bX, OZ, e4, uf, ug int32
	var O0, O1, O2, uh, ui, am, gw, uj, O3, O4, O5, uk, O6, O7, O8, ul int32
	var O9, Pa, Pb, e5, ik, Pc, Pd, Pe, Pf, bY, Pg, e6, um, Ph, Pi, Pj int32
	var un, uo, S, e7, up, Pk, Pl, Pm, uq, Pn, Po, Pp, ur, Pq, Pr, Ps int32
	var us, Pt, Pu, Pv, e8, Pw, ut, Px, Py, Pz, bZ, PA, e9, uu, uv, PB int32
	var PC, PD, uw, ux, T, fa, uy, PE, PF, PG, uz, PH, PI, PJ, uA, PK int32
	var PL, PM, uB, PN, PO, PP, fb, PQ, uC, PR, PS, PT, b0, PU, fc, uD int32
	var PV, PW, PX, uE, uF, U, fd, uG, PY, PZ, P0, uH, P1, P2, P3, uI int32
	var P4, P5, P6, uJ, P7, P8, P9, fe, il, Qa, Qb, Qc, Qd, b1, Qe, ff int32
	var uK, uL, Qf, Qg, Qh, uM, uN, an, gx, uO, Qi, Qj, Qk, uP, Ql, Qm int32
	var Qn, uQ, Qo, Qp, Qq, fg, im, Qr, Qs, Qt, Qu, b2, Qv, fh, uR, Qw int32
	var Qx, Qy, uS, uT, V, fi, uU, Qz, QA, QB, uV, QC, QD, QE, uW, QF int32
	var QG, QH, uX, QI, QJ, QK, fj, in, QL, QM, QN, QO, b3, QP, fk, uY int32
	var uZ, QQ, QR, QS, u0, u1, a8, u2, QT, QU, QV, u3, QW, QX, QY, fl int32
	var io, QZ, Q0, Q1, Q2, b4, Q3, fm, u4, Q4, Q5, Q6, u5, u6, aR, u7 int32
	var Q7, Q8, Q9, Ra, aS, u8, Rb, Rc, Rd, u9, Re, Rf, Rg, va, Rh, Ri int32
	var Rj, fn, ip, Rk, Rl, Rm, Rn, a9, Ro, vb, vc, vd, ve, vf, vg, vh int32
	var Rp, Rq, Rr, vi, vj, dz, vk, Rs, Rt, Ru, vl, vm, vn, b5, b6, i int32
	var j, vo, vp, ba, bb, bc, vq, u, v, w, vr, vs, vt, vu, vv, vw int32
	var vx, ar, as, at, iq, ir, vy, x, y, z, A, vz, W, X, Y, Z int32
	var l, n, fo, fp, fq, fr, is, it, iu, iv, iw, vA, vB, vC, vD, vE int32
	var vF, vG, gy, gz, gA, bd, be, bf, bg, vH, vI, vJ, vK, vL, ix, b7 int32
	var b8, b9, bh, ca, cb, cc, cd, vM, vN, gB, gC, gD, gE, gF, gG, gH int32
	var vO, vP, fs, ft, fu, fv, fw, fx, gI, gJ, gK, gL, gM, gN, gO, vQ int32
	var vR, fy, fz, fA, fB, fC, fD, gP, gQ, gR, gS, gT, gU, vS, vT, fE int32
	var fF, fG, fH, fI, p, q, r, s, t, vU, vV, fJ, fK, fL, fM, aT int32
	var aU, aV, aW, vW, vX, fN, fO, fP, f, g, h, iy, vY, vZ, v0, Rv int32
	var Rw, Rx, iz, iA, v1, v2, d, c, e, Ry, v3, Rz, RA, iB, v4, gV int32
	var RB, v5, v6, RC, RD, RE, RF, bi, RG, RH, v7, iC, iD int32
	var RI, RJ, RK, RL, RM, RN, RO, RP, RQ, RR, RS, RT, RU, RV, RW, RX int64
	var RY, RZ, R0, R1, R2, R3 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = wh, CC, CQ, C7, Do, DC, DQ, D4, Ei, Ew, EK, EY, Ff, Ft, F2, Gl
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = GF, HJ, H3, Ip, IO, I5, Js, JU, KB, K4, Li, Lw, LQ, Md, Mx, MO
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = M2, Ng, Nx, NL, NZ, Od, Ou, OI, OZ, Pg, PA, PU, Qe, Qv, QP, Q3
	_ = Ro
	v8 = m.G0
	b = v8 - 256
	m.G0 = b
	v9 = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[0])))
	if iE == 0 {
		goto da
	}
	if iE != l0 {
		goto db
	}
	iC = 0
	iD = b
az:
	m.G0 = iD + 256
	return iC
da:
	iF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iF {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = iF + 1
dc:
	iG = m.G1
	*(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[0]))) = l0
	fQ = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[1]))) = fQ
	gW = 0
	if fQ != 0 {
		goto dd
	}
	d = gW
	c = b
	e = 1
a:
	Ry = m.G1
	v3 = *(*int32)(unsafe.Add(a, uint32(Ry)+uint32(_consts[0])))
	if v3 == 0 {
		goto de
	}
	Rz = m.G1
	RA = *(*int32)(unsafe.Add(a, uint32(Rz)+uint32(_consts[1])))
	if d^1|base.B2i32(RA == 0) != 0 {
		gV = v3
		goto df
	}
	iB = m.G1
	Fn4607(m, iB+19984, e, iB+1913)
	a = m.M
	v4 = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[0])))
	if v4 == 0 {
		bi = c
		goto m
	}
	gV = v4
df:
	RB = m.G1
	*(*int32)(unsafe.Add(a, uint32(RB)+uint32(_consts[0]))) = 0
	v5 = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < v5 {
		bi = c
		goto m
	}
	v6 = v5 + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = v6
	if v6 != 0 {
		bi = c
		goto m
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
	bi = c
m:
	RG = m.G1
	RH = *(*int32)(unsafe.Add(a, uint32(RG)+uint32(_consts[0])))
	if RH != 0 {
		goto dg
	}
	v7 = -1
dh:
	iC = v7
	iD = bi
	goto az
db:
	wa = m.G1
	wb = m.G6
	wc = *(*int32)(unsafe.Add(a, uint32(wb)))
	m.Env.PyErr_SetString(m, wc, wa+93652)
	a = m.M
	iC = -1
	iD = b
	goto az
dd:
	iH = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < iH {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(fQ))) = iH + 1
di:
	iI = m.G1
	iJ = m.Env.PyImport_AddModuleRef(m, iI+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[2]))) = iJ
	if iJ == 0 {
		d = gW
		c = b
		e = 1
		goto a
	}
	iK = m.G1
	iL = m.Env.PyImport_AddModuleRef(m, iK+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[3]))) = iL
	if iL == 0 {
		d = gW
		c = b
		e = 1
		goto a
	}
	iM = 0
	gX = m.G1
	wd = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[0])))
	we = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[2])))
	wf = m.Env.PyObject_SetAttrString(m, wd, gX+79331, we)
	a = m.M
	if !(iM <= wf) {
		d = iM
		c = b
		e = 1
		goto a
	}
	wg = m.G7
	gY = *(*int32)(unsafe.Add(a, uint32(wg)))
	if gY&-65536 == 51314688 {
		goto dj
	}
	iN = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(gY) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(gY)>>(uint(iN)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	gZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gZ + 19989
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gZ + 50919
	iO = b + 48
	wh = m.Env.PyOS_snprintf(m, iO, int32(200), gZ+70480, b+iN)
	a = m.M
	iP = 1
	g0 = 0
	wi = m.Env.PyErr_WarnEx(m, g0, iO, iP)
	a = m.M
	if wi < g0 {
		d = g0
		c = b
		e = iP
		goto a
	}
dj:
	iQ = 0
	wj = m.G1
	iR = m.Env.PyTuple_New(m, iQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[4]))) = iR
	if iR == 0 {
		d = iQ
		c = b
		e = 1
		goto a
	}
	iS = 0
	iT = m.G1
	iU = m.Env.PyBytes_FromStringAndSize(m, iT+99017, iS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[5]))) = iU
	if iU == 0 {
		d = iS
		c = b
		e = 1
		goto a
	}
	iV = 0
	iW = m.G1
	iX = m.Env.PyUnicode_FromStringAndSize(m, iW+99017, iV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[6]))) = iX
	if iX == 0 {
		d = iV
		c = b
		e = 1
		goto a
	}
	g1 = 0
	aa = m.Env.PyBytes_FromStringAndSize(m, g1, int32(16845))
	a = m.M
	if aa == g1 {
		d = g1
		c = b
		e = 1
		goto a
	}
	dA = aa + 16
	iY = 0
	iZ = iY
	g2 = iY
dk:
	wk = m.G1
	wl = int32(*(*uint8)(unsafe.Add(a, uint32(wk+298048+g2))))
	cA = iZ
	fR = wl | 65280
	ce = g2 + 1
dl:
	if fR&1 == 0 {
		goto dm
	}
	wm = m.G1
	wn = int32(*(*uint8)(unsafe.Add(a, uint32(wm+298048+ce))))
	*(*uint8)(unsafe.Add(a, uint32(dA+cA))) = uint8(wn)
	i0 = 1
	fT = cA + i0
	fU = ce + i0
dn:
	if 16845 <= uint32(fT) {
		goto do
	}
	if fR&512 == 0 {
		iZ = fT
		g2 = fU
		goto dk
	}
	cA = fT
	fR = int32(uint32(fR) >> 1)
	ce = fU
	goto dl
do:
	if fU != 10947 {
		goto dp
	}
	g7 = 0
	g8 = g7
	fV = g7
	g9 = g7
dq:
	wr = m.G1
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(wr+295408+fV))))
	i5 = 0
	fW = m.Env.PyUnicode_DecodeUTF8(m, dA+g8, i4, i5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fW
	if fW == i5 {
		fX = fW
		goto aA
	}
	if uint32(g9) < 81 {
		fX = fW
		goto aA
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	ws = *(*int32)(unsafe.Add(a, uint32(b)+48))
	fX = ws
aA:
	if fX != 0 {
		goto dr
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < i6 {
		goto aB
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = i7
	if i7 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aB:
	d = 0
	c = b
	e = 1
	goto a
dm:
	i1 = ce + 2
	wo = m.G1
	i2 = wo + 298048 + ce
	i3 = int32(*(*int8)(unsafe.Add(a, uint32(i2))))
	g3 = i3 & 255
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(i2+1))))
	if i3 <= -1 {
		goto ds
	}
	g4 = i1
	fS = dB
	g5 = g3
aC:
	g6 = fS + 3
	if g6 == 0 {
		goto dt
	}
	base.MemoryCopy(m, dA+cA, dA+(cA-(g5+fS))+-3, g6)
dt:
	fT = g6 + cA
	fU = g4
	goto dn
ds:
	if !(base.I32_extend8_s(dB) < 0) {
		g4 = i1
		fS = dB & 31
		g5 = dB<<2&384 + g3
		goto aC
	}
	wp = m.G1
	wq = int32(*(*uint8)(unsafe.Add(a, uint32(wp+298048+ce+2))))
	g4 = ce + 3
	fS = wq
	g5 = dB<<7&16256 + g3
	goto aC
dp:
	Rv = m.G1
	Rw = m.G6
	Rx = *(*int32)(unsafe.Add(a, uint32(Rw)))
	m.Env.PyErr_SetString(m, Rx, Rv+69012)
	a = m.M
	iz = 1
	iA = 0
	v1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < v1 {
		d = iA
		c = b
		e = iz
		goto a
	}
	v2 = v1 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = v2
	if v2 != 0 {
		d = iA
		c = b
		e = iz
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	d = iA
	c = b
	e = iz
	goto a
du:
	ha = i8
	fY = -252
dv:
	ja = m.G1
	wu = int32(*(*uint16)(unsafe.Add(a, uint32(ja+297792+fY+252))))
	jb = wu & 1023
	jc = m.Env.PyBytes_FromStringAndSize(m, dA+ha, jb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ja+914436+fY+3500))) = jc
	if jc != 0 {
		goto dw
	}
	hb = 1
	hc = 0
	jd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < jd {
		d = hc
		c = b
		e = hb
		goto a
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = je
	if je != 0 {
		d = hc
		c = b
		e = hb
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	d = hc
	c = b
	e = hb
	goto a
dr:
	wt = m.G1
	*(*int32)(unsafe.Add(a, uint32(wt+914436+fV+864))) = fX
	i8 = g8 + i4
	i9 = g9 + 1
	if i9 != 596 {
		g8 = i8
		fV = fV + 4
		g9 = i9
		goto dq
	}
	goto du
dx:
	jg = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < jg {
		goto aD
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = jh
	if jh != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aD:
	hd = 864
dy:
	ji = 1
	wv = m.G1
	ww = *(*int32)(unsafe.Add(a, uint32(wv+914436+hd)))
	wx = m.Env.PyObject_Hash(m, ww)
	a = m.M
	if wx == -1 {
		goto dz
	}
	jj = hd + 4
	if jj != 3500 {
		hd = jj
		goto dy
	}
	cf = 0
	wy = m.G1
	jk = m.Env.PyLong_FromLong(m, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[7]))) = jk
	if jk == cf {
		d = cf
		c = b
		e = ji
		goto a
	}
	dC = 1
	wz = m.G1
	jl = m.Env.PyLong_FromLong(m, dC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[8]))) = jl
	if jl == 0 {
		d = cf
		c = b
		e = dC
		goto a
	}
	wA = m.G1
	jm = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[9]))) = jm
	if jm == 0 {
		d = cf
		c = b
		e = dC
		goto a
	}
	wB = m.G1
	jn = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[10]))) = jn
	if jn == 0 {
		d = cf
		c = b
		e = dC
		goto a
	}
	wC = m.G1
	jo = m.Env.PyLong_FromLong(m, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[11]))) = jo
	if jo == 0 {
		d = cf
		c = b
		e = dC
		goto a
	}
	jp = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if jp == 0 {
		goto t
	}
	wD = m.G1
	dD = m.Env.PyUnicode_FromStringAndSize(m, wD+86372, int32(9))
	a = m.M
	if dD == 0 {
		goto t
	}
	dE = m.Env.PyObject_GetItem(m, jp, dD)
	a = m.M
	jq = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < jq {
		goto aE
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = jr
	if jr != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
aE:
	if dE == 0 {
		goto t
	}
	js = m.Env.PyObject_IsTrue(m, dE)
	a = m.M
	jt = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < jt {
		goto aF
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = ju
	if ju != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
aF:
	if js == -1 {
		goto t
	}
	wE = m.G1
	*(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[12]))) = js
dA:
	wH = m.Env.PyErr_Occurred(m)
	a = m.M
	if wH != 0 {
		goto d
	}
	wI = m.G10
	*(*int32)(unsafe.Add(a, uint32(b))) = wI
	jw = 1
	dF = m.Env.PyTuple_Pack(m, jw, b)
	a = m.M
	if dF == 0 {
		goto dB
	}
	jx = m.G1
	jy = Fn4566(m, 0, jx+756320, dF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[13]))) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < jz {
		jB = jy
		goto dC
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = jA
	if jA != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
dD:
	wJ = m.G1
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[13])))
	jB = wK
dC:
	if jB != 0 {
		goto aG
	}
dB:
	wL = m.Env.PyErr_Occurred(m)
	a = m.M
	if wL == 0 {
		goto aG
	}
	d = jw
	c = b
	e = 1
	goto a
dw:
	jf = fY + 4
	if jf != 0 {
		ha = ha + jb
		fY = jf
		goto dv
	}
	goto dx
dz:
	d = 0
	c = b
	e = ji
	goto a
t:
	jv = 1
	wF = m.G1
	*(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[12]))) = jv
	wG = m.Env.PyErr_Occurred(m)
	a = m.M
	if wG == 0 {
		goto dA
	}
	d = jv
	c = b
	e = 1
	goto a
d:
	v0 = 1
	d = v0
	c = b
	e = v0
	goto a
aG:
	wM = m.Env.PyErr_Occurred(m)
	a = m.M
	if wM != 0 {
		goto d
	}
	he = m.G1
	wN = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[13])))
	jC = 0
	jD = Fn4566(m, wN, he+756408, jC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[14]))) = jD
	if jD == jC {
		goto dE
	}
	jE = m.G1
	jF = 0
	jG = Fn4566(m, jF, jE+756428, jF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[15]))) = jG
	if jG != 0 {
		goto dF
	}
dE:
	wO = m.Env.PyErr_Occurred(m)
	a = m.M
	if wO != 0 {
		goto d
	}
dF:
	wP = m.Env.PyErr_Occurred(m)
	a = m.M
	if wP != 0 {
		goto d
	}
	hf = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[13])))
	jH = Fn4566(m, wQ, hf+756992, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[16]))) = jH
	if jH != 0 {
		goto dG
	}
	wR = m.Env.PyErr_Occurred(m)
	a = m.M
	if wR != 0 {
		goto d
	}
dG:
	hg = m.G1
	wS = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[13])))
	jI = 0
	jJ = Fn4566(m, wS, hg+757396, jI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[17]))) = jJ
	if jJ == jI {
		goto w
	}
	jK = m.G1
	hh = 0
	jL = Fn4566(m, hh, jK+757416, hh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[18]))) = jL
	if jL == hh {
		goto w
	}
	jM = m.G1
	hi = 0
	jN = Fn4566(m, hi, jM+757436, hi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[19]))) = jN
	if jN == hi {
		goto w
	}
	jO = m.G1
	jP = 0
	jQ = Fn4566(m, jP, jO+757456, jP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[20]))) = jQ
	if jQ != 0 {
		goto dH
	}
w:
	wT = m.Env.PyErr_Occurred(m)
	a = m.M
	if wT != 0 {
		goto d
	}
dH:
	wU = m.G1
	wV = *(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[21])))
	if wV == 0 {
		goto dI
	}
	hj = m.G1
	wW = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[0])))
	wX = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[22])))
	wY = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[23])))
	wZ = m.Env.PyObject_SetAttr(m, wW, wX, wY)
	a = m.M
	if wZ < 0 {
		goto d
	}
dI:
	hk = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if hk == 0 {
		goto d
	}
	w0 = m.G1
	w1 = m.Env.PyDict_GetItemString(m, hk, w0+19989)
	a = m.M
	if w1 != 0 {
		goto dJ
	}
	jR = m.G1
	w2 = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[0])))
	w3 = m.Env.PyDict_SetItemString(m, hk, jR+19989, w2)
	a = m.M
	if w3 < 0 {
		goto d
	}
dJ:
	w4 = Fn4567(m)
	a = m.M
	if w4 < 0 {
		goto d
	}
	w5 = Fn4568(m)
	a = m.M
	if w5 < 0 {
		goto d
	}
	w6 = Fn4569(m)
	a = m.M
	if w6 < 0 {
		goto d
	}
	w7 = Fn4570(m)
	a = m.M
	if w7 < 0 {
		goto d
	}
	w8 = Fn4571(m)
	a = m.M
	if w8 < 0 {
		goto d
	}
	w9 = Fn4572(m)
	a = m.M
	if w9 < 0 {
		goto d
	}
	xa = Fn4573(m)
	a = m.M
	if xa < 0 {
		goto d
	}
	xb = Fn4574(m)
	a = m.M
	if xb < 0 {
		goto d
	}
	xc = Fn4575(m)
	a = m.M
	if xc < 0 {
		goto d
	}
	xd = Fn4576(m)
	a = m.M
	if xd < 0 {
		goto d
	}
	xe = Fn4577(m)
	a = m.M
	if xe < 0 {
		goto d
	}
	xf = Fn4578(m)
	a = m.M
	if xf < 0 {
		goto d
	}
	xg = Fn4579(m)
	a = m.M
	if xg < 0 {
		goto d
	}
	xh = Fn4580(m)
	a = m.M
	if xh < 0 {
		goto d
	}
	xi = Fn4581(m)
	a = m.M
	if xi < 0 {
		goto d
	}
	xj = Fn4582(m)
	a = m.M
	if xj < 0 {
		goto d
	}
	xk = Fn4583(m)
	a = m.M
	if xk < 0 {
		goto d
	}
	xl = Fn4584(m)
	a = m.M
	if xl < 0 {
		goto d
	}
	xm = Fn4585(m)
	a = m.M
	if xm < 0 {
		goto d
	}
	xn = Fn4586(m)
	a = m.M
	if xn < 0 {
		goto d
	}
	xo = Fn4587(m)
	a = m.M
	if xo < 0 {
		goto d
	}
	xp = Fn4588(m)
	a = m.M
	if xp < 0 {
		goto d
	}
	xq = Fn4589(m)
	a = m.M
	if xq < 0 {
		goto d
	}
	xr = Fn4590(m)
	a = m.M
	if xr < 0 {
		goto d
	}
	xs = Fn4591(m)
	a = m.M
	if xs < 0 {
		goto d
	}
	xt = Fn4592(m)
	a = m.M
	if xt < 0 {
		goto d
	}
	xu = Fn4593(m)
	a = m.M
	if xu < 0 {
		goto d
	}
	xv = Fn4594(m)
	a = m.M
	if xv < 0 {
		goto d
	}
	xw = Fn4595(m)
	a = m.M
	if xw < 0 {
		goto d
	}
	xx = Fn4596(m)
	a = m.M
	if xx < 0 {
		goto d
	}
	xy = Fn4597(m)
	a = m.M
	if xy < 0 {
		goto d
	}
	xz = Fn4598(m)
	a = m.M
	if xz < 0 {
		goto d
	}
	fZ = 0
	xA = m.G1
	xB = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[24])))
	cB = Fn4599(m, xB, fZ, fZ)
	a = m.M
	if cB == fZ {
		goto d
	}
	jS = m.G1
	xC = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[1])))
	xD = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[24])))
	xE = m.Env.PyDict_SetItem(m, xC, xD, cB)
	a = m.M
	if 0 <= xE {
		goto dK
	}
	gy = 1
	gz = cB
	gA = fZ
x:
	bd = gy
	be = gz
	bf = gA
	bg = 0
n:
	vH = bd
	vI = be
	vJ = bf
	vK = bg
	vL = 0
dL:
	ix = 0
	b7 = vH
	b8 = ix
	b9 = ix
	bh = vI
	ca = ix
	cb = vJ
	cc = vK
	cd = vL
r:
	vM = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < vM {
		goto aH
	}
	vN = vM + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = vN
	if vN != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aH:
	if b8 == 0 {
		fs = b7
		ft = b9
		fu = ca
		fv = cb
		fw = cc
		fx = cd
		goto y
	}
	gB = b7
	gC = b8
	gD = b9
	gE = ca
	gF = cb
	gG = cc
	gH = cd
dM:
	vO = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < vO {
		fs = gB
		ft = gD
		fu = gE
		fv = gF
		fw = gG
		fx = gH
		goto y
	}
	vP = vO + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = vP
	if vP != 0 {
		fs = gB
		ft = gD
		fu = gE
		fv = gF
		fw = gG
		fx = gH
		goto y
	}
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
	fs = gB
	ft = gD
	fu = gE
	fv = gF
	fw = gG
	fx = gH
y:
	if ft == 0 {
		fy = b
		fz = fs
		fA = fu
		fB = fv
		fC = fw
		fD = fx
		goto z
	}
	gI = b
	gJ = fs
	gK = ft
	gL = fu
	gM = fv
	gN = fw
	gO = fx
dN:
	vQ = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < vQ {
		fy = gI
		fz = gJ
		fA = gL
		fB = gM
		fC = gN
		fD = gO
		goto z
	}
	vR = vQ + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = vR
	if vR != 0 {
		fy = gI
		fz = gJ
		fA = gL
		fB = gM
		fC = gN
		fD = gO
		goto z
	}
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
	fy = gI
	fz = gJ
	fA = gL
	fB = gM
	fC = gN
	fD = gO
z:
	if fA == 0 {
		fE = fy
		fF = fz
		fG = fB
		fH = fC
		fI = fD
		goto A
	}
	gP = fy
	gQ = fz
	gR = fA
	gS = fB
	gT = fC
	gU = fD
dO:
	vS = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < vS {
		fE = gP
		fF = gQ
		fG = gS
		fH = gT
		fI = gU
		goto A
	}
	vT = vS + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = vT
	if vT != 0 {
		fE = gP
		fF = gQ
		fG = gS
		fH = gT
		fI = gU
		goto A
	}
	m.Env.X_Py_Dealloc(m, gR)
	a = m.M
	fE = gP
	fF = gQ
	fG = gS
	fH = gT
	fI = gU
A:
	if fI == 0 {
		fJ = fE
		fK = fF
		fL = fG
		fM = fH
		goto B
	}
	p = fE
	q = fF
	r = fG
	s = fH
	t = fI
f:
	vU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < vU {
		fJ = p
		fK = q
		fL = r
		fM = s
		goto B
	}
	vV = vU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = vV
	if vV != 0 {
		fJ = p
		fK = q
		fL = r
		fM = s
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	fJ = p
	fK = q
	fL = r
	fM = s
B:
	if fM == 0 {
		fN = fJ
		fO = fK
		fP = fL
		goto C
	}
	aT = fJ
	aU = fK
	aV = fL
	aW = fM
o:
	vW = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < vW {
		fN = aT
		fO = aU
		fP = aV
		goto C
	}
	vX = vW + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = vX
	if vX != 0 {
		fN = aT
		fO = aU
		fP = aV
		goto C
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	fN = aT
	fO = aU
	fP = aV
C:
	if fP == 0 {
		goto dP
	}
	f = fN
	g = fO
	h = fP
b:
	iy = 1
	vY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < vY {
		d = iy
		c = f
		e = g
		goto a
	}
	vZ = vY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = vZ
	if vZ != 0 {
		d = iy
		c = f
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = iy
	c = f
	e = g
	goto a
dP:
	d = 1
	c = fN
	e = fO
	goto a
dK:
	jT = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < jT {
		goto aI
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = jU
	if jU != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
aI:
	dG = 1
	hl = 0
	xF = m.G1
	xG = *(*int32)(unsafe.Add(a, uint32(xF)+uint32(_consts[25])))
	cC = Fn4599(m, xG, hl, hl)
	a = m.M
	if cC == 0 {
		d = dG
		c = b
		e = 2
		goto a
	}
	jV = m.G1
	xH = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[1])))
	xI = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[25])))
	xJ = m.Env.PyDict_SetItem(m, xH, xI, cC)
	a = m.M
	if !(0 <= xJ) {
		gy = 2
		gz = cC
		gA = hl
		goto x
	}
	jW = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < jW {
		goto aJ
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = jX
	if jX != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
aJ:
	hm = 0
	xK = m.G1
	xL = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[26])))
	cD = Fn4599(m, xL, hm, hm)
	a = m.M
	if cD == 0 {
		d = dG
		c = b
		e = 3
		goto a
	}
	jY = m.G1
	xM = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[1])))
	xN = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[26])))
	xO = m.Env.PyDict_SetItem(m, xM, xN, cD)
	a = m.M
	if !(0 <= xO) {
		gy = 3
		gz = cD
		gA = hm
		goto x
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < jZ {
		goto aK
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = j0
	if j0 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
aK:
	bj = m.G1
	xP = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = xP
	RI = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = RI
	xQ = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = xQ
	xR = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = xR
	RJ = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = RJ
	xS = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = xS
	xT = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = xT
	xU = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[34])))
	cE = Fn4599(m, xU, b+48, 9)
	a = m.M
	if cE == 0 {
		d = dG
		c = b
		e = 4
		goto a
	}
	cg = m.G1
	xV = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = xV
	RK = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = RK
	xW = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = xW
	xX = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = xX
	RL = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = RL
	xY = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = xY
	xZ = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = xZ
	hn = 0
dQ:
	j1 = *(*int32)(unsafe.Add(a, uint32(b+48+hn)))
	cF = Fn4600(m, cE, j1)
	a = m.M
	if cF == 0 {
		goto aL
	}
	x0 = m.G1
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[1])))
	x2 = m.Env.PyDict_SetItem(m, x1, j1, cF)
	a = m.M
	if x2 < 0 {
		goto aL
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < j2 {
		goto aM
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = j3
	if j3 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
aM:
	j4 = hn + 4
	if j4 != 36 {
		hn = j4
		goto dQ
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < j5 {
		goto aN
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = j6
	if j6 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
aN:
	f0 = m.G1
	RM = *(*int64)(unsafe.Add(a, uint32(f0)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = RM
	x3 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x3
	x4 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x4
	x5 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[38])))
	L = Fn4599(m, x5, b+48, 4)
	a = m.M
	if L != 0 {
		goto dR
	}
	d = dG
	c = b
	e = 15
	goto a
aO:
	vG = 0
	b7 = vA
	b8 = vB
	b9 = vG
	bh = vC
	ca = vG
	cb = vD
	cc = vE
	cd = vF
	goto r
D:
	vA = is
	vB = it
	vC = iu
	vD = iv
	vE = iw
	vF = 0
	goto aO
s:
	is = fo
	it = fp
	iu = fq
	iv = fr
	iw = 0
	goto D
dR:
	f1 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[37])))
	j8 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[36])))
	j9 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[39])))
	bk = 15
	ka = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[35])))
	cG = Fn4600(m, L, ka)
	a = m.M
	if cG == 0 {
		l = bk
		n = L
		goto e
	}
	kb = 0
	x6 = m.G1
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[1])))
	x8 = m.Env.PyDict_SetItem(m, x7, ka, cG)
	a = m.M
	if x8 < kb {
		W = bk
		X = cG
		Y = L
		Z = kb
		goto i
	}
	kc = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < kc {
		goto aP
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = kd
	if kd != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
aP:
	cH = Fn4600(m, L, j9)
	a = m.M
	if cH == 0 {
		l = bk
		n = L
		goto e
	}
	ke = 0
	x9 = m.G1
	ya = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[1])))
	yb = m.Env.PyDict_SetItem(m, ya, j9, cH)
	a = m.M
	if yb < ke {
		W = bk
		X = cH
		Y = L
		Z = ke
		goto i
	}
	kf = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < kf {
		goto aQ
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = kg
	if kg != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
aQ:
	cI = Fn4600(m, L, j8)
	a = m.M
	if cI == 0 {
		l = bk
		n = L
		goto e
	}
	kh = 0
	yc = m.G1
	yd = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[1])))
	ye = m.Env.PyDict_SetItem(m, yd, j8, cI)
	a = m.M
	if ye < kh {
		W = bk
		X = cI
		Y = L
		Z = kh
		goto i
	}
	ki = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ki {
		goto aR
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = kj
	if kj != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
aR:
	cJ = Fn4600(m, L, j7)
	a = m.M
	if cJ == 0 {
		l = bk
		n = L
		goto e
	}
	kk = 0
	yf = m.G1
	yg = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[1])))
	yh = m.Env.PyDict_SetItem(m, yg, j7, cJ)
	a = m.M
	if yh < kk {
		x = bk
		y = cJ
		z = L
		A = kk
		goto h
	}
	kl = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < kl {
		goto aS
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = km
	if km != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
aS:
	kn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < kn {
		goto aT
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ko
	if ko != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aT:
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kq
	yi = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = yi
	aX = Fn4599(m, kq, b+48, 2)
	a = m.M
	if aX != 0 {
		goto dS
	}
	d = dG
	c = b
	e = 21
	goto a
aL:
	fo = 4
	fp = cF
	fq = cE
	fr = 0
	goto s
e:
	gy = l
	gz = n
	gA = 0
	goto x
i:
	is = W
	it = X
	iu = Y
	iv = 0
	iw = Z
	goto D
h:
	vz = 0
	vA = x
	vB = y
	vC = z
	vD = vz
	vE = vz
	vF = A
	goto aO
dS:
	kr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[41])))
	f2 = 21
	kt = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[40])))
	cK = Fn4600(m, aX, kt)
	a = m.M
	if cK == 0 {
		l = f2
		n = aX
		goto e
	}
	ku = 0
	yj = m.G1
	yk = *(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[1])))
	yl = m.Env.PyDict_SetItem(m, yk, kt, cK)
	a = m.M
	if yl < ku {
		W = f2
		X = cK
		Y = aX
		Z = ku
		goto i
	}
	kv = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < kv {
		goto aU
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = kw
	if kw != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
aU:
	cL = Fn4600(m, aX, ks)
	a = m.M
	if cL == 0 {
		l = f2
		n = aX
		goto e
	}
	kx = 0
	ym = m.G1
	yn = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[1])))
	yo = m.Env.PyDict_SetItem(m, yn, ks, cL)
	a = m.M
	if yo < kx {
		x = f2
		y = cL
		z = aX
		A = kx
		goto h
	}
	ky = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < ky {
		goto aV
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = kz
	if kz != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
aV:
	kA = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < kA {
		goto aW
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = kB
	if kB != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aW:
	kC = m.G1
	yp = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = yp
	kD = 1
	yq = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[24])))
	ch = Fn4599(m, yq, b+48, kD)
	a = m.M
	if ch == 0 {
		d = kD
		c = b
		e = 22
		goto a
	}
	kE = 22
	yr = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(yr)+uint32(_consts[42])))
	cM = Fn4600(m, ch, kF)
	a = m.M
	if cM == 0 {
		l = kE
		n = ch
		goto e
	}
	kG = 0
	ys = m.G1
	yt = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[1])))
	yu = m.Env.PyDict_SetItem(m, yt, kF, cM)
	a = m.M
	if yu < kG {
		x = kE
		y = cM
		z = ch
		A = kG
		goto h
	}
	kH = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < kH {
		goto aX
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = kI
	if kI != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
aX:
	kJ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < kJ {
		goto aY
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = kK
	if kK != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aY:
	kL = m.G1
	yv = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = yv
	ho = 1
	yw = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[44])))
	ci = Fn4599(m, yw, b+48, ho)
	a = m.M
	if ci == 0 {
		d = ho
		c = b
		e = 23
		goto a
	}
	kM = 23
	yx = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[43])))
	cN = Fn4600(m, ci, kN)
	a = m.M
	if cN == 0 {
		l = kM
		n = ci
		goto e
	}
	kO = 0
	yy = m.G1
	yz = *(*int32)(unsafe.Add(a, uint32(yy)+uint32(_consts[1])))
	yA = m.Env.PyDict_SetItem(m, yz, kN, cN)
	a = m.M
	if yA < kO {
		x = kM
		y = cN
		z = ci
		A = kO
		goto h
	}
	kP = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < kP {
		goto aZ
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = kQ
	if kQ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
aZ:
	kR = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < kR {
		goto a0
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = kS
	if kS != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
a0:
	bl = m.G1
	RN = *(*int64)(unsafe.Add(a, uint32(bl)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = RN
	yB = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = yB
	yC = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = yC
	yD = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = yD
	yE = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = yE
	yF = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = yF
	yG = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = yG
	yH = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[52])))
	cO = Fn4599(m, yH, b+48, 8)
	a = m.M
	if cO == 0 {
		d = ho
		c = b
		e = 24
		goto a
	}
	cj = m.G1
	RO = *(*int64)(unsafe.Add(a, uint32(cj)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = RO
	yI = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = yI
	yJ = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = yJ
	yK = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = yK
	yL = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = yL
	yM = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = yM
	yN = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = yN
	hp = 0
dT:
	kT = *(*int32)(unsafe.Add(a, uint32(b+48+hp)))
	cP = Fn4600(m, cO, kT)
	a = m.M
	if cP == 0 {
		goto a1
	}
	yO = m.G1
	yP = *(*int32)(unsafe.Add(a, uint32(yO)+uint32(_consts[1])))
	yQ = m.Env.PyDict_SetItem(m, yP, kT, cP)
	a = m.M
	if yQ < 0 {
		goto a1
	}
	kU = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < kU {
		goto a2
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = kV
	if kV != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
a2:
	kW = hp + 4
	if kW != 32 {
		hp = kW
		goto dT
	}
	kX = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < kX {
		goto a3
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = kY
	if kY != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
a3:
	kZ = m.G1
	yR = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = yR
	k0 = 1
	yS = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[54])))
	ck = Fn4599(m, yS, b+48, k0)
	a = m.M
	if ck != 0 {
		goto dU
	}
	d = k0
	c = b
	e = 34
	goto a
E:
	vy = 0
	bd = iq
	be = ir
	bf = vy
	bg = vy
	goto n
j:
	bd = ar
	be = as
	bf = 0
	bg = at
	goto n
a4:
	vx = 0
	gB = vs
	gC = vt
	gD = vu
	gE = vv
	gF = vx
	gG = vx
	gH = vw
	goto dM
g:
	vr = 0
	vs = u
	vt = v
	vu = w
	vv = vr
	vw = vr
	goto a4
l:
	vq = 0
	vH = ba
	vI = bb
	vJ = vq
	vK = vq
	vL = bc
	goto dL
a5:
	b7 = qg
	b8 = vp
	b9 = aE
	bh = aD
	ca = aF
	cb = F
	cc = aH
	cd = aG
	goto r
F:
	aT = b
	aU = 348
	aV = 0
	aW = a5
	goto o
c:
	vo = 0
	p = b
	q = i
	r = vo
	s = vo
	t = j
	goto f
q:
	aT = b
	aU = 389
	aV = 0
	aW = O
	goto o
k:
	p = b
	q = 389
	r = 0
	s = O
	t = G
	goto f
u:
	p = b
	q = gp
	r = a3
	s = 0
	t = ae
	goto f
a6:
	p = b
	q = 505
	r = bE
	s = 0
	t = ae
	goto f
p:
	p = b
	q = b5
	r = ap
	s = 0
	t = b6
	goto f
G:
	vn = 0
	p = b
	q = 1572
	r = vn
	s = vn
	t = a8
	goto f
v:
	p = b
	q = 1577
	r = aR
	s = 0
	t = aS
	goto f
a7:
	fo = 83
	fp = dd
	fq = db
	fr = 0
	goto s
a8:
	fo = 68
	fp = c3
	fq = c2
	fr = 0
	goto s
a9:
	fo = 38
	fp = cU
	fq = cT
	fr = 0
	goto s
a1:
	fo = 24
	fp = cP
	fq = cO
	fr = 0
	goto s
dU:
	k1 = 34
	yT = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(yT)+uint32(_consts[53])))
	cQ = Fn4600(m, ck, k2)
	a = m.M
	if cQ == 0 {
		l = k1
		n = ck
		goto e
	}
	k3 = 0
	yU = m.G1
	yV = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[1])))
	yW = m.Env.PyDict_SetItem(m, yV, k2, cQ)
	a = m.M
	if yW < k3 {
		x = k1
		y = cQ
		z = ck
		A = k3
		goto h
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < k4 {
		goto ba
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = k5
	if k5 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
ba:
	k6 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < k6 {
		goto bb
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = k7
	if k7 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
bb:
	k8 = m.G1
	yX = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = yX
	k9 = 1
	yY = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[56])))
	cl = Fn4599(m, yY, b+48, k9)
	a = m.M
	if cl == 0 {
		d = k9
		c = b
		e = 36
		goto a
	}
	la = 36
	yZ = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[55])))
	cR = Fn4600(m, cl, lb)
	a = m.M
	if cR == 0 {
		l = la
		n = cl
		goto e
	}
	lc = 0
	y0 = m.G1
	y1 = *(*int32)(unsafe.Add(a, uint32(y0)+uint32(_consts[1])))
	y2 = m.Env.PyDict_SetItem(m, y1, lb, cR)
	a = m.M
	if y2 < lc {
		x = la
		y = cR
		z = cl
		A = lc
		goto h
	}
	ld = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < ld {
		goto bc
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = le
	if le != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
bc:
	lf = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < lf {
		goto bd
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = lg
	if lg != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
bd:
	lh = m.G1
	y3 = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y3
	hq = 1
	y4 = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[58])))
	cm = Fn4599(m, y4, b+48, hq)
	a = m.M
	if cm == 0 {
		d = hq
		c = b
		e = 37
		goto a
	}
	li = 37
	y5 = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[57])))
	cS = Fn4600(m, cm, lj)
	a = m.M
	if cS == 0 {
		l = li
		n = cm
		goto e
	}
	lk = 0
	y6 = m.G1
	y7 = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[1])))
	y8 = m.Env.PyDict_SetItem(m, y7, lj, cS)
	a = m.M
	if y8 < lk {
		x = li
		y = cS
		z = cm
		A = lk
		goto h
	}
	ll = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ll {
		goto be
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = lm
	if lm != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
be:
	ln = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ln {
		goto bf
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = lo
	if lo != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
bf:
	D = m.G1
	y9 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y9
	za = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = za
	zb = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zb
	zc = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = zc
	zd = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = zd
	ze = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ze
	zf = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = zf
	RP = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = RP
	zg = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = zg
	zh = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = zh
	RQ = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = RQ
	zi = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = zi
	RR = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = RR
	zj = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = zj
	zk = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = zk
	zl = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = zl
	zm = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = zm
	zn = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[76])))
	cT = Fn4599(m, zn, b+48, 20)
	a = m.M
	if cT == 0 {
		d = hq
		c = b
		e = 38
		goto a
	}
	E = m.G1
	zo = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zo
	zp = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = zp
	zq = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zq
	zr = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = zr
	zs = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = zs
	zt = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = zt
	zu = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = zu
	RS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = RS
	zv = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = zv
	zw = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = zw
	RT = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = RT
	zx = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = zx
	RU = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = RU
	zy = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = zy
	zz = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = zz
	zA = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = zA
	zB = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = zB
	hr = 0
dV:
	lp = *(*int32)(unsafe.Add(a, uint32(b+48+hr)))
	cU = Fn4600(m, cT, lp)
	a = m.M
	if cU == 0 {
		goto a9
	}
	zC = m.G1
	zD = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[1])))
	zE = m.Env.PyDict_SetItem(m, zD, lp, cU)
	a = m.M
	if zE < 0 {
		goto a9
	}
	lq = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < lq {
		goto bg
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = lr
	if lr != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
bg:
	ls = hr + 4
	if ls != 80 {
		hr = ls
		goto dV
	}
	lt = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < lt {
		goto bh
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = lu
	if lu != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
bh:
	lv = m.G1
	zF = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zF
	f3 = 1
	zG = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[78])))
	cn = Fn4599(m, zG, b+48, f3)
	a = m.M
	if cn == 0 {
		d = f3
		c = b
		e = 60
		goto a
	}
	lw = 60
	zH = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(zH)+uint32(_consts[77])))
	cV = Fn4600(m, cn, lx)
	a = m.M
	if cV == 0 {
		l = lw
		n = cn
		goto e
	}
	ly = 0
	zI = m.G1
	zJ = *(*int32)(unsafe.Add(a, uint32(zI)+uint32(_consts[1])))
	zK = m.Env.PyDict_SetItem(m, zJ, lx, cV)
	a = m.M
	if zK < ly {
		x = lw
		y = cV
		z = cn
		A = ly
		goto h
	}
	lz = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < lz {
		goto bi
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = lA
	if lA != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
bi:
	lB = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < lB {
		goto bj
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = lC
	if lC != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
bj:
	cW = m.G1
	zL = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zL
	zM = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = zM
	zN = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zN
	zO = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = zO
	zP = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = zP
	zQ = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[84])))
	B = Fn4599(m, zQ, b+48, 5)
	a = m.M
	if B == 0 {
		d = f3
		c = b
		e = 61
		goto a
	}
	dH = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[83])))
	lE = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[82])))
	lF = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[81])))
	lG = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[80])))
	aY = 61
	lH = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[79])))
	cX = Fn4600(m, B, lH)
	a = m.M
	if cX == 0 {
		l = aY
		n = B
		goto e
	}
	lI = 0
	zR = m.G1
	zS = *(*int32)(unsafe.Add(a, uint32(zR)+uint32(_consts[1])))
	zT = m.Env.PyDict_SetItem(m, zS, lH, cX)
	a = m.M
	if zT < lI {
		W = aY
		X = cX
		Y = B
		Z = lI
		goto i
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < lJ {
		goto bk
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = lK
	if lK != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
bk:
	cY = Fn4600(m, B, lG)
	a = m.M
	if cY == 0 {
		l = aY
		n = B
		goto e
	}
	lL = 0
	zU = m.G1
	zV = *(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[1])))
	zW = m.Env.PyDict_SetItem(m, zV, lG, cY)
	a = m.M
	if zW < lL {
		W = aY
		X = cY
		Y = B
		Z = lL
		goto i
	}
	lM = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < lM {
		goto bl
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = lN
	if lN != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
bl:
	cZ = Fn4600(m, B, lF)
	a = m.M
	if cZ == 0 {
		l = aY
		n = B
		goto e
	}
	lO = 0
	zX = m.G1
	zY = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[1])))
	zZ = m.Env.PyDict_SetItem(m, zY, lF, cZ)
	a = m.M
	if zZ < lO {
		W = aY
		X = cZ
		Y = B
		Z = lO
		goto i
	}
	lP = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < lP {
		goto bm
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = lQ
	if lQ != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
bm:
	c0 = Fn4600(m, B, lE)
	a = m.M
	if c0 == 0 {
		l = aY
		n = B
		goto e
	}
	lR = 0
	z0 = m.G1
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[1])))
	z2 = m.Env.PyDict_SetItem(m, z1, lE, c0)
	a = m.M
	if z2 < lR {
		W = aY
		X = c0
		Y = B
		Z = lR
		goto i
	}
	lS = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < lS {
		goto bn
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = lT
	if lT != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
bn:
	c1 = Fn4600(m, B, lD)
	a = m.M
	if c1 == 0 {
		l = aY
		n = B
		goto e
	}
	lU = 0
	z3 = m.G1
	z4 = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[1])))
	z5 = m.Env.PyDict_SetItem(m, z4, lD, c1)
	a = m.M
	if z5 < lU {
		x = aY
		y = c1
		z = B
		A = lU
		goto h
	}
	lV = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < lV {
		goto bo
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = lW
	if lW != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
bo:
	lX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < lX {
		goto bp
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = lY
	if lY != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bp:
	bm = m.G1
	z6 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z6
	RV = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = RV
	z7 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z7
	z8 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z8
	z9 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z9
	Aa = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Aa
	Ab = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Ab
	Ac = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[92])))
	c2 = Fn4599(m, Ac, b+48, 8)
	a = m.M
	if c2 == 0 {
		d = f3
		c = b
		e = 68
		goto a
	}
	co = m.G1
	Ad = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ad
	RW = *(*int64)(unsafe.Add(a, uint32(co)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = RW
	Ae = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Ae
	Af = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Af
	Ag = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Ag
	Ah = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Ah
	Ai = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Ai
	hs = 0
dW:
	lZ = *(*int32)(unsafe.Add(a, uint32(b+48+hs)))
	c3 = Fn4600(m, c2, lZ)
	a = m.M
	if c3 == 0 {
		goto a8
	}
	Aj = m.G1
	Ak = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[1])))
	Al = m.Env.PyDict_SetItem(m, Ak, lZ, c3)
	a = m.M
	if Al < 0 {
		goto a8
	}
	l1 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < l1 {
		goto bq
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = l2
	if l2 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
bq:
	l3 = hs + 4
	if l3 != 32 {
		hs = l3
		goto dW
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < l4 {
		goto br
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = l5
	if l5 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
br:
	l6 = m.G1
	Am = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Am
	l7 = 1
	An = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[94])))
	cp = Fn4599(m, An, b+48, l7)
	a = m.M
	if cp == 0 {
		d = l7
		c = b
		e = 78
		goto a
	}
	l8 = 78
	Ao = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(Ao)+uint32(_consts[93])))
	c4 = Fn4600(m, cp, l9)
	a = m.M
	if c4 == 0 {
		l = l8
		n = cp
		goto e
	}
	ma = 0
	Ap = m.G1
	Aq = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[1])))
	Ar = m.Env.PyDict_SetItem(m, Aq, l9, c4)
	a = m.M
	if Ar < ma {
		x = l8
		y = c4
		z = cp
		A = ma
		goto h
	}
	mb = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < mb {
		goto bs
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = mc
	if mc != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
bs:
	md = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < md {
		goto bt
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = me
	if me != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
bt:
	mf = m.G1
	As = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = As
	mg = 1
	At = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[96])))
	cq = Fn4599(m, At, b+48, mg)
	a = m.M
	if cq == 0 {
		d = mg
		c = b
		e = 79
		goto a
	}
	mh = 79
	Au = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[95])))
	c5 = Fn4600(m, cq, mi)
	a = m.M
	if c5 == 0 {
		l = mh
		n = cq
		goto e
	}
	mj = 0
	Av = m.G1
	Aw = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[1])))
	Ax = m.Env.PyDict_SetItem(m, Aw, mi, c5)
	a = m.M
	if Ax < mj {
		x = mh
		y = c5
		z = cq
		A = mj
		goto h
	}
	mk = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < mk {
		goto bu
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = ml
	if ml != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
bu:
	mm = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < mm {
		goto bv
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = mn
	if mn != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
bv:
	mo = m.G1
	Ay = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ay
	dI = 1
	Az = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[98])))
	cr = Fn4599(m, Az, b+48, dI)
	a = m.M
	if cr == 0 {
		d = dI
		c = b
		e = 80
		goto a
	}
	mp = 80
	AA = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(AA)+uint32(_consts[97])))
	c6 = Fn4600(m, cr, mq)
	a = m.M
	if c6 == 0 {
		l = mp
		n = cr
		goto e
	}
	mr = 0
	AB = m.G1
	AC = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[1])))
	AD = m.Env.PyDict_SetItem(m, AC, mq, c6)
	a = m.M
	if AD < mr {
		x = mp
		y = c6
		z = cr
		A = mr
		goto h
	}
	ms = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < ms {
		goto bw
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = mt
	if mt != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
bw:
	mu = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < mu {
		goto bx
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = mv
	if mv != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
bx:
	ht = m.G1
	AE = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = AE
	AF = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = AF
	AG = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[101])))
	aZ = Fn4599(m, AG, b+48, 2)
	a = m.M
	if aZ == 0 {
		d = dI
		c = b
		e = 81
		goto a
	}
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[100])))
	f4 = 81
	my = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[99])))
	c7 = Fn4600(m, aZ, my)
	a = m.M
	if c7 == 0 {
		l = f4
		n = aZ
		goto e
	}
	mz = 0
	AH = m.G1
	AI = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[1])))
	AJ = m.Env.PyDict_SetItem(m, AI, my, c7)
	a = m.M
	if AJ < mz {
		W = f4
		X = c7
		Y = aZ
		Z = mz
		goto i
	}
	mA = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < mA {
		goto by
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = mB
	if mB != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
by:
	c8 = Fn4600(m, aZ, mx)
	a = m.M
	if c8 == 0 {
		l = f4
		n = aZ
		goto e
	}
	mC = 0
	AK = m.G1
	AL = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[1])))
	AM = m.Env.PyDict_SetItem(m, AL, mx, c8)
	a = m.M
	if AM < mC {
		x = f4
		y = c8
		z = aZ
		A = mC
		goto h
	}
	mD = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < mD {
		goto bz
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = mE
	if mE != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
bz:
	mF = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < mF {
		goto bA
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = mG
	if mG != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bA:
	hu = m.G1
	AN = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = AN
	AO = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = AO
	AP = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[104])))
	a0 = Fn4599(m, AP, b+48, 2)
	a = m.M
	if a0 == 0 {
		d = dI
		c = b
		e = 82
		goto a
	}
	mH = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[103])))
	f5 = 82
	mJ = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[102])))
	c9 = Fn4600(m, a0, mJ)
	a = m.M
	if c9 == 0 {
		l = f5
		n = a0
		goto e
	}
	mK = 0
	AQ = m.G1
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[1])))
	AS = m.Env.PyDict_SetItem(m, AR, mJ, c9)
	a = m.M
	if AS < mK {
		W = f5
		X = c9
		Y = a0
		Z = mK
		goto i
	}
	mL = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < mL {
		goto bB
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = mM
	if mM != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
bB:
	da = Fn4600(m, a0, mI)
	a = m.M
	if da == 0 {
		l = f5
		n = a0
		goto e
	}
	mN = 0
	AT = m.G1
	AU = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[1])))
	AV = m.Env.PyDict_SetItem(m, AU, mI, da)
	a = m.M
	if AV < mN {
		x = f5
		y = da
		z = a0
		A = mN
		goto h
	}
	mO = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < mO {
		goto bC
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = mP
	if mP != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
bC:
	mQ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < mQ {
		goto bD
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = mR
	if mR != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bD:
	cs = m.G1
	RX = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = RX
	RY = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = RY
	AW = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = AW
	RZ = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = RZ
	AX = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = AX
	AY = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = AY
	AZ = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[111])))
	db = Fn4599(m, AZ, b+48, 9)
	a = m.M
	if db == 0 {
		d = dI
		c = b
		e = 83
		goto a
	}
	dc = m.G1
	R0 = *(*int64)(unsafe.Add(a, uint32(dc)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R0
	R1 = *(*int64)(unsafe.Add(a, uint32(dc)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R1
	A0 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A0
	R2 = *(*int64)(unsafe.Add(a, uint32(dc)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = R2
	A1 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A1
	A2 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A2
	hv = 0
dX:
	mS = *(*int32)(unsafe.Add(a, uint32(b+48+hv)))
	dd = Fn4600(m, db, mS)
	a = m.M
	if dd == 0 {
		goto a7
	}
	A3 = m.G1
	A4 = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[1])))
	A5 = m.Env.PyDict_SetItem(m, A4, mS, dd)
	a = m.M
	if A5 < 0 {
		goto a7
	}
	mT = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < mT {
		goto bE
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = mU
	if mU != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
bE:
	mV = hv + 4
	if mV != 36 {
		hv = mV
		goto dX
	}
	mW = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < mW {
		goto bF
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = mX
	if mX != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
bF:
	mY = m.G1
	A6 = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A6
	mZ = 1
	A7 = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[113])))
	ct = Fn4599(m, A7, b+48, mZ)
	a = m.M
	if ct == 0 {
		d = mZ
		c = b
		e = 94
		goto a
	}
	m0 = 94
	A8 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(A8)+uint32(_consts[112])))
	de = Fn4600(m, ct, m1)
	a = m.M
	if de == 0 {
		l = m0
		n = ct
		goto e
	}
	m2 = 0
	A9 = m.G1
	Ba = *(*int32)(unsafe.Add(a, uint32(A9)+uint32(_consts[1])))
	Bb = m.Env.PyDict_SetItem(m, Ba, m1, de)
	a = m.M
	if Bb < m2 {
		x = m0
		y = de
		z = ct
		A = m2
		goto h
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < m3 {
		goto bG
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = m4
	if m4 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
bG:
	m5 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < m5 {
		goto bH
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = m6
	if m6 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
bH:
	m7 = m.G1
	Bc = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Bc
	m8 = 1
	Bd = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[115])))
	cu = Fn4599(m, Bd, b+48, m8)
	a = m.M
	if cu == 0 {
		d = m8
		c = b
		e = 95
		goto a
	}
	m9 = 95
	Be = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(Be)+uint32(_consts[114])))
	df = Fn4600(m, cu, na)
	a = m.M
	if df == 0 {
		l = m9
		n = cu
		goto e
	}
	nb = 0
	Bf = m.G1
	Bg = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[1])))
	Bh = m.Env.PyDict_SetItem(m, Bg, na, df)
	a = m.M
	if Bh < nb {
		x = m9
		y = df
		z = cu
		A = nb
		goto h
	}
	nc = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < nc {
		goto bI
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = nd
	if nd != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
bI:
	ne = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ne {
		goto bJ
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = nf
	if nf != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
bJ:
	ng = m.G1
	Bi = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Bi
	nh = 1
	Bj = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[116])))
	cv = Fn4599(m, Bj, b+48, nh)
	a = m.M
	if cv == 0 {
		d = nh
		c = b
		e = 96
		goto a
	}
	ni = 96
	Bk = m.G1
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[77])))
	dg = Fn4600(m, cv, Bl)
	a = m.M
	if dg == 0 {
		l = ni
		n = cv
		goto e
	}
	nj = 0
	nk = m.G1
	Bm = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[1])))
	Bn = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[117])))
	Bo = m.Env.PyDict_SetItem(m, Bm, Bn, dg)
	a = m.M
	if Bo < nj {
		x = ni
		y = dg
		z = cv
		A = nj
		goto h
	}
	nl = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < nl {
		goto bK
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = nm
	if nm != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
bK:
	nn = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < nn {
		goto bL
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = no
	if no != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
bL:
	np = m.G1
	Bp = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Bp
	f6 = 1
	Bq = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[119])))
	cw = Fn4599(m, Bq, b+48, f6)
	a = m.M
	if cw == 0 {
		d = f6
		c = b
		e = 97
		goto a
	}
	nq = 97
	Br = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[118])))
	dh = Fn4600(m, cw, nr)
	a = m.M
	if dh == 0 {
		l = nq
		n = cw
		goto e
	}
	ns = 0
	Bs = m.G1
	Bt = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[1])))
	Bu = m.Env.PyDict_SetItem(m, Bt, nr, dh)
	a = m.M
	if Bu < ns {
		x = nq
		y = dh
		z = cw
		A = ns
		goto h
	}
	nt = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < nt {
		goto bM
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = nu
	if nu != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
bM:
	nv = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < nv {
		goto bN
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = nw
	if nw != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
bN:
	dJ = m.G1
	Bv = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Bv
	R3 = *(*int64)(unsafe.Add(a, uint32(dJ)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = R3
	Bw = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Bw
	Bx = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Bx
	By = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[124])))
	C = Fn4599(m, By, b+48, 5)
	a = m.M
	if C == 0 {
		d = f6
		c = b
		e = 98
		goto a
	}
	dK = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[123])))
	ny = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[122])))
	nz = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[125])))
	nA = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[121])))
	a1 = 98
	nB = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[120])))
	di = Fn4600(m, C, nB)
	a = m.M
	if di == 0 {
		l = a1
		n = C
		goto e
	}
	nC = 0
	Bz = m.G1
	BA = *(*int32)(unsafe.Add(a, uint32(Bz)+uint32(_consts[1])))
	BB = m.Env.PyDict_SetItem(m, BA, nB, di)
	a = m.M
	if BB < nC {
		W = a1
		X = di
		Y = C
		Z = nC
		goto i
	}
	nD = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < nD {
		goto bO
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = nE
	if nE != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
bO:
	dj = Fn4600(m, C, nA)
	a = m.M
	if dj == 0 {
		l = a1
		n = C
		goto e
	}
	nF = 0
	BC = m.G1
	BD = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[1])))
	BE = m.Env.PyDict_SetItem(m, BD, nA, dj)
	a = m.M
	if BE < nF {
		W = a1
		X = dj
		Y = C
		Z = nF
		goto i
	}
	nG = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < nG {
		goto bP
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = nH
	if nH != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
bP:
	dk = Fn4600(m, C, nz)
	a = m.M
	if dk == 0 {
		l = a1
		n = C
		goto e
	}
	nI = 0
	BF = m.G1
	BG = *(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[1])))
	BH = m.Env.PyDict_SetItem(m, BG, nz, dk)
	a = m.M
	if BH < nI {
		W = a1
		X = dk
		Y = C
		Z = nI
		goto i
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < nJ {
		goto bQ
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = nK
	if nK != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
bQ:
	dl = Fn4600(m, C, ny)
	a = m.M
	if dl == 0 {
		l = a1
		n = C
		goto e
	}
	nL = 0
	BI = m.G1
	BJ = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[1])))
	BK = m.Env.PyDict_SetItem(m, BJ, ny, dl)
	a = m.M
	if BK < nL {
		W = a1
		X = dl
		Y = C
		Z = nL
		goto i
	}
	nM = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < nM {
		goto bR
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = nN
	if nN != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
bR:
	dm = Fn4600(m, C, nx)
	a = m.M
	if dm == 0 {
		l = a1
		n = C
		goto e
	}
	nO = 0
	BL = m.G1
	BM = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[1])))
	BN = m.Env.PyDict_SetItem(m, BM, nx, dm)
	a = m.M
	if BN < nO {
		x = a1
		y = dm
		z = C
		A = nO
		goto h
	}
	nP = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < nP {
		goto bS
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = nQ
	if nQ != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
bS:
	nR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < nR {
		goto bT
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = nS
	if nS != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bT:
	hw = m.G1
	BO = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = BO
	BP = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = BP
	BQ = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[128])))
	a2 = Fn4599(m, BQ, b+48, 2)
	a = m.M
	if a2 == 0 {
		d = f6
		c = b
		e = 105
		goto a
	}
	nT = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[127])))
	f7 = 105
	nV = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[126])))
	dn = Fn4600(m, a2, nV)
	a = m.M
	if dn == 0 {
		l = f7
		n = a2
		goto e
	}
	nW = 0
	BR = m.G1
	BS = *(*int32)(unsafe.Add(a, uint32(BR)+uint32(_consts[1])))
	BT = m.Env.PyDict_SetItem(m, BS, nV, dn)
	a = m.M
	if BT < nW {
		W = f7
		X = dn
		Y = a2
		Z = nW
		goto i
	}
	nX = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < nX {
		goto bU
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = nY
	if nY != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
bU:
	do = Fn4600(m, a2, nU)
	a = m.M
	if do == 0 {
		l = f7
		n = a2
		goto e
	}
	nZ = 0
	BU = m.G1
	BV = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[1])))
	BW = m.Env.PyDict_SetItem(m, BV, nU, do)
	a = m.M
	if BW < nZ {
		x = f7
		y = do
		z = a2
		A = nZ
		goto h
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < n0 {
		goto bV
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = n1
	if n1 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
bV:
	n2 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < n2 {
		goto bW
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = n3
	if n3 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bW:
	n4 = m.G1
	BX = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = BX
	n5 = 1
	BY = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[130])))
	cx = Fn4599(m, BY, b+48, n5)
	a = m.M
	if cx == 0 {
		d = n5
		c = b
		e = 106
		goto a
	}
	n6 = 106
	BZ = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(BZ)+uint32(_consts[129])))
	dp = Fn4600(m, cx, n7)
	a = m.M
	if dp == 0 {
		iq = n6
		ir = cx
		goto E
	}
	n8 = 0
	B0 = m.G1
	B1 = *(*int32)(unsafe.Add(a, uint32(B0)+uint32(_consts[1])))
	B2 = m.Env.PyDict_SetItem(m, B1, n7, dp)
	a = m.M
	if B2 < n8 {
		x = n6
		y = dp
		z = cx
		A = n8
		goto h
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < n9 {
		goto bX
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = oa
	if oa != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
bX:
	ob = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < ob {
		goto bY
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = oc
	if oc != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
bY:
	od = m.G1
	B3 = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B3
	oe = 1
	B4 = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[132])))
	cy = Fn4599(m, B4, b+48, oe)
	a = m.M
	if cy == 0 {
		d = oe
		c = b
		e = 107
		goto a
	}
	of = 107
	B5 = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(B5)+uint32(_consts[131])))
	dq = Fn4600(m, cy, og)
	a = m.M
	if dq == 0 {
		iq = of
		ir = cy
		goto E
	}
	oh = 0
	B6 = m.G1
	B7 = *(*int32)(unsafe.Add(a, uint32(B6)+uint32(_consts[1])))
	B8 = m.Env.PyDict_SetItem(m, B7, og, dq)
	a = m.M
	if B8 < oh {
		x = of
		y = dq
		z = cy
		A = oh
		goto h
	}
	oi = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < oi {
		goto bZ
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = oj
	if oj != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
bZ:
	ok = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < ok {
		goto b0
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = ol
	if ol != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
b0:
	om = m.G1
	B9 = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B9
	k = 1
	Ca = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[134])))
	cz = Fn4599(m, Ca, b+48, k)
	a = m.M
	if cz == 0 {
		d = k
		c = b
		e = 108
		goto a
	}
	on = 108
	Cb = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(Cb)+uint32(_consts[133])))
	dr = Fn4600(m, cz, oo)
	a = m.M
	if dr == 0 {
		iq = on
		ir = cz
		goto E
	}
	op = 0
	Cc = m.G1
	Cd = *(*int32)(unsafe.Add(a, uint32(Cc)+uint32(_consts[1])))
	Ce = m.Env.PyDict_SetItem(m, Cd, oo, dr)
	a = m.M
	if Ce < op {
		x = on
		y = dr
		z = cz
		A = op
		goto h
	}
	oq = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < oq {
		goto b1
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = or
	if or != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
b1:
	os = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < os {
		goto b2
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = ot
	if ot != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
b2:
	hx = m.G1
	Cf = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[1])))
	Cg = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[135])))
	Ch = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[58])))
	Ci = m.Env.PyDict_SetItem(m, Cf, Cg, Ch)
	a = m.M
	if !(0 <= Ci) {
		d = k
		c = b
		e = 110
		goto a
	}
	hy = m.G1
	Cj = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[1])))
	Ck = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[136])))
	Cl = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[137])))
	Cm = m.Env.PyDict_SetItem(m, Cj, Ck, Cl)
	a = m.M
	if !(0 <= Cm) {
		d = k
		c = b
		e = 111
		goto a
	}
	hz = m.G1
	Cn = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[1])))
	Co = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[138])))
	Cp = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[139])))
	Cq = m.Env.PyDict_SetItem(m, Cn, Co, Cp)
	a = m.M
	if !(0 <= Cq) {
		d = k
		c = b
		e = 113
		goto a
	}
	hA = m.G1
	Cr = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[1])))
	Cs = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[140])))
	Ct = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[141])))
	Cu = m.Env.PyDict_SetItem(m, Cr, Cs, Ct)
	a = m.M
	if !(0 <= Cu) {
		d = k
		c = b
		e = 118
		goto a
	}
	a4 = m.Env.PyDict_New(m)
	a = m.M
	if a4 == 0 {
		d = k
		c = b
		e = 128
		goto a
	}
	ou = 0
	ov = 128
	ow = m.G1
	Cv = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[142])))
	Cw = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[143])))
	Cx = m.Env.PyDict_SetItem(m, a4, Cv, Cw)
	a = m.M
	if Cx < ou {
		ar = ov
		as = a4
		at = ou
		goto j
	}
	f8 = 0
	dL = m.G1
	Cy = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[144])))
	Cz = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[145])))
	CA = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[1])))
	CB = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[146])))
	bn = Fn4601(m, dL+755584, f8, Cy, f8, Cz, CA, CB)
	a = m.M
	if bn == f8 {
		ba = ov
		bb = a4
		bc = f8
		goto l
	}
	CC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn)+76)) = a4
	dM = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dM {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dM + 1
	if dM == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dM
	if dM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
H:
	ox = 0
	oy = m.G1
	CD = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[1])))
	CE = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[144])))
	CF = m.Env.PyDict_SetItem(m, CD, CE, bn)
	a = m.M
	if !(ox <= CF) {
		u = 128
		v = bn
		w = ox
		goto g
	}
	oz = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < oz {
		goto b3
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = oA
	if oA != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
b3:
	au = m.Env.PyDict_New(m)
	a = m.M
	if au == 0 {
		d = k
		c = b
		e = 154
		goto a
	}
	oB = 0
	hB = 154
	oC = m.G1
	CG = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[147])))
	CH = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[148])))
	CI = m.Env.PyDict_SetItem(m, au, CG, CH)
	a = m.M
	if CI < oB {
		u = hB
		v = au
		w = oB
		goto g
	}
	oD = 0
	oE = m.G1
	CJ = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[142])))
	CK = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[149])))
	CL = m.Env.PyDict_SetItem(m, au, CJ, CK)
	a = m.M
	if CL < oD {
		u = hB
		v = au
		w = oD
		goto g
	}
	f9 = 0
	dN = m.G1
	CM = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[150])))
	CN = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[145])))
	CO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[1])))
	CP = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[151])))
	bo = Fn4601(m, dN+755600, f9, CM, f9, CN, CO, CP)
	a = m.M
	if bo == f9 {
		u = hB
		v = au
		w = f9
		goto g
	}
	CQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bo)+76)) = au
	dO = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dO {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dO + 1
	if dO == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dO
	if dO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
I:
	oF = 0
	oG = m.G1
	CR = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[1])))
	CS = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[150])))
	CT = m.Env.PyDict_SetItem(m, CR, CS, bo)
	a = m.M
	if !(oF <= CT) {
		bd = 154
		be = bo
		bf = 0
		bg = oF
		goto n
	}
	oH = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < oH {
		goto b4
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = oI
	if oI != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
b4:
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		d = k
		c = b
		e = 165
		goto a
	}
	oJ = 0
	ga = 165
	oK = m.G1
	CU = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[152])))
	CV = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[153])))
	CW = m.Env.PyDict_SetItem(m, ab, CU, CV)
	a = m.M
	if CW < oJ {
		ar = ga
		as = ab
		at = oJ
		goto j
	}
	oL = 0
	oM = m.G1
	CX = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[147])))
	CY = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[148])))
	CZ = m.Env.PyDict_SetItem(m, ab, CX, CY)
	a = m.M
	if CZ < oL {
		ar = ga
		as = ab
		at = oL
		goto j
	}
	oN = 0
	oO = m.G1
	C0 = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[142])))
	C1 = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[153])))
	C2 = m.Env.PyDict_SetItem(m, ab, C0, C1)
	a = m.M
	if C2 < oN {
		ar = ga
		as = ab
		at = oN
		goto j
	}
	gb = 0
	dP = m.G1
	C3 = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[154])))
	C4 = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[145])))
	C5 = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[1])))
	C6 = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[155])))
	bp = Fn4601(m, dP+755616, gb, C3, gb, C4, C5, C6)
	a = m.M
	if bp == gb {
		ba = ga
		bb = ab
		bc = gb
		goto l
	}
	C7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bp)+76)) = ab
	dQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dQ {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dQ + 1
	if dQ == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dQ
	if dQ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
J:
	oP = 0
	oQ = m.G1
	C8 = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[1])))
	C9 = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[154])))
	Da = m.Env.PyDict_SetItem(m, C8, C9, bp)
	a = m.M
	if !(oP <= Da) {
		u = 165
		v = bp
		w = oP
		goto g
	}
	oR = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < oR {
		goto b5
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = oS
	if oS != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
b5:
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		d = k
		c = b
		e = 171
		goto a
	}
	oT = 0
	gc = 171
	oU = m.G1
	Db = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[152])))
	Dc = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[156])))
	Dd = m.Env.PyDict_SetItem(m, ac, Db, Dc)
	a = m.M
	if Dd < oT {
		u = gc
		v = ac
		w = oT
		goto g
	}
	oV = 0
	oW = m.G1
	De = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[157])))
	Df = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[158])))
	Dg = m.Env.PyDict_SetItem(m, ac, De, Df)
	a = m.M
	if Dg < oV {
		u = gc
		v = ac
		w = oV
		goto g
	}
	oX = 0
	oY = m.G1
	Dh = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[142])))
	Di = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[85])))
	Dj = m.Env.PyDict_SetItem(m, ac, Dh, Di)
	a = m.M
	if Dj < oX {
		u = gc
		v = ac
		w = oX
		goto g
	}
	gd = 0
	dR = m.G1
	Dk = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[159])))
	Dl = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[145])))
	Dm = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[1])))
	Dn = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[160])))
	bq = Fn4601(m, dR+755632, gd, Dk, gd, Dl, Dm, Dn)
	a = m.M
	if bq == gd {
		u = gc
		v = ac
		w = gd
		goto g
	}
	Do = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bq)+76)) = ac
	dS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dS {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dS + 1
	if dS == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dS
	if dS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
K:
	oZ = 0
	o0 = m.G1
	Dp = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[1])))
	Dq = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[159])))
	Dr = m.Env.PyDict_SetItem(m, Dp, Dq, bq)
	a = m.M
	if !(oZ <= Dr) {
		bd = 171
		be = bq
		bf = 0
		bg = oZ
		goto n
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < o1 {
		goto b6
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = o2
	if o2 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
b6:
	av = m.Env.PyDict_New(m)
	a = m.M
	if av == 0 {
		d = k
		c = b
		e = 198
		goto a
	}
	o3 = 0
	hC = 198
	o4 = m.G1
	Ds = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[161])))
	Dt = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[85])))
	Du = m.Env.PyDict_SetItem(m, av, Ds, Dt)
	a = m.M
	if Du < o3 {
		ar = hC
		as = av
		at = o3
		goto j
	}
	o5 = 0
	o6 = m.G1
	Dv = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[142])))
	Dw = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[162])))
	Dx = m.Env.PyDict_SetItem(m, av, Dv, Dw)
	a = m.M
	if Dx < o5 {
		ar = hC
		as = av
		at = o5
		goto j
	}
	ge = 0
	dT = m.G1
	Dy = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[163])))
	Dz = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[145])))
	DA = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[1])))
	DB = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[164])))
	br = Fn4601(m, dT+755648, ge, Dy, ge, Dz, DA, DB)
	a = m.M
	if br == ge {
		ba = hC
		bb = av
		bc = ge
		goto l
	}
	DC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(br)+76)) = av
	dU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dU {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dU + 1
	if dU == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dU
	if dU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
L:
	o7 = 0
	o8 = m.G1
	DD = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[1])))
	DE = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[163])))
	DF = m.Env.PyDict_SetItem(m, DD, DE, br)
	a = m.M
	if !(o7 <= DF) {
		u = 198
		v = br
		w = o7
		goto g
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < o9 {
		goto b7
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = pa
	if pa != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
b7:
	aw = m.Env.PyDict_New(m)
	a = m.M
	if aw == 0 {
		d = k
		c = b
		e = 208
		goto a
	}
	pb = 0
	hD = 208
	pc = m.G1
	DG = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[147])))
	DH = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[148])))
	DI = m.Env.PyDict_SetItem(m, aw, DG, DH)
	a = m.M
	if DI < pb {
		u = hD
		v = aw
		w = pb
		goto g
	}
	pd = 0
	pe = m.G1
	DJ = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[142])))
	DK = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[165])))
	DL = m.Env.PyDict_SetItem(m, aw, DJ, DK)
	a = m.M
	if DL < pd {
		u = hD
		v = aw
		w = pd
		goto g
	}
	gf = 0
	dV = m.G1
	DM = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[166])))
	DN = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[145])))
	DO = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[1])))
	DP = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[167])))
	bs = Fn4601(m, dV+755664, gf, DM, gf, DN, DO, DP)
	a = m.M
	if bs == gf {
		u = hD
		v = aw
		w = gf
		goto g
	}
	DQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+76)) = aw
	dW = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dW {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dW + 1
	if dW == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dW
	if dW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
M:
	pf = 0
	pg = m.G1
	DR = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[1])))
	DS = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[166])))
	DT = m.Env.PyDict_SetItem(m, DR, DS, bs)
	a = m.M
	if !(pf <= DT) {
		bd = 208
		be = bs
		bf = 0
		bg = pf
		goto n
	}
	ph = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ph {
		goto b8
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = pi
	if pi != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
b8:
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax == 0 {
		d = k
		c = b
		e = 218
		goto a
	}
	pj = 0
	hE = 218
	pk = m.G1
	DU = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[168])))
	DV = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[59])))
	DW = m.Env.PyDict_SetItem(m, ax, DU, DV)
	a = m.M
	if DW < pj {
		ar = hE
		as = ax
		at = pj
		goto j
	}
	pl = 0
	pm = m.G1
	DX = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[142])))
	DY = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[165])))
	DZ = m.Env.PyDict_SetItem(m, ax, DX, DY)
	a = m.M
	if DZ < pl {
		ar = hE
		as = ax
		at = pl
		goto j
	}
	gg = 0
	dX = m.G1
	D0 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[169])))
	D1 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[145])))
	D2 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[1])))
	D3 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[170])))
	bt = Fn4601(m, dX+755680, gg, D0, gg, D1, D2, D3)
	a = m.M
	if bt == gg {
		ba = hE
		bb = ax
		bc = gg
		goto l
	}
	D4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+76)) = ax
	dY = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dY {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dY + 1
	if dY == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dY
	if dY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
N:
	pn = 0
	po = m.G1
	D5 = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[1])))
	D6 = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[169])))
	D7 = m.Env.PyDict_SetItem(m, D5, D6, bt)
	a = m.M
	if !(pn <= D7) {
		u = 218
		v = bt
		w = pn
		goto g
	}
	pp = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < pp {
		goto b9
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = pq
	if pq != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
b9:
	ay = m.Env.PyDict_New(m)
	a = m.M
	if ay == 0 {
		d = k
		c = b
		e = 227
		goto a
	}
	pr = 0
	hF = 227
	ps = m.G1
	D8 = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[171])))
	D9 = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[172])))
	Ea = m.Env.PyDict_SetItem(m, ay, D8, D9)
	a = m.M
	if Ea < pr {
		u = hF
		v = ay
		w = pr
		goto g
	}
	pt = 0
	pu = m.G1
	Eb = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[142])))
	Ec = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[162])))
	Ed = m.Env.PyDict_SetItem(m, ay, Eb, Ec)
	a = m.M
	if Ed < pt {
		u = hF
		v = ay
		w = pt
		goto g
	}
	gh = 0
	dZ = m.G1
	Ee = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[173])))
	Ef = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[145])))
	Eg = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[1])))
	Eh = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[174])))
	bu = Fn4601(m, dZ+755696, gh, Ee, gh, Ef, Eg, Eh)
	a = m.M
	if bu == gh {
		u = hF
		v = ay
		w = gh
		goto g
	}
	Ei = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+76)) = ay
	d0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = d0 + 1
	if d0 == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = d0
	if d0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
O:
	pv = 0
	pw = m.G1
	Ej = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[1])))
	Ek = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[173])))
	El = m.Env.PyDict_SetItem(m, Ej, Ek, bu)
	a = m.M
	if !(pv <= El) {
		bd = 227
		be = bu
		bf = 0
		bg = pv
		goto n
	}
	px = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < px {
		goto ca
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = py
	if py != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
ca:
	az = m.Env.PyDict_New(m)
	a = m.M
	if az == 0 {
		d = k
		c = b
		e = 237
		goto a
	}
	pz = 0
	hG = 237
	pA = m.G1
	Em = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[161])))
	En = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[85])))
	Eo = m.Env.PyDict_SetItem(m, az, Em, En)
	a = m.M
	if Eo < pz {
		ar = hG
		as = az
		at = pz
		goto j
	}
	pB = 0
	pC = m.G1
	Ep = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[142])))
	Eq = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[162])))
	Er = m.Env.PyDict_SetItem(m, az, Ep, Eq)
	a = m.M
	if Er < pB {
		ar = hG
		as = az
		at = pB
		goto j
	}
	gi = 0
	d1 = m.G1
	Es = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[175])))
	Et = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[145])))
	Eu = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[1])))
	Ev = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[176])))
	bv = Fn4601(m, d1+755712, gi, Es, gi, Et, Eu, Ev)
	a = m.M
	if bv == gi {
		ba = hG
		bb = az
		bc = gi
		goto l
	}
	Ew = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv)+76)) = az
	d2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d2 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = d2 + 1
	if d2 == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = d2
	if d2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
P:
	pD = 0
	pE = m.G1
	Ex = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[1])))
	Ey = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[175])))
	Ez = m.Env.PyDict_SetItem(m, Ex, Ey, bv)
	a = m.M
	if !(pD <= Ez) {
		u = 237
		v = bv
		w = pD
		goto g
	}
	pF = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < pF {
		goto cb
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = pG
	if pG != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cb:
	aA = m.Env.PyDict_New(m)
	a = m.M
	if aA == 0 {
		d = k
		c = b
		e = 266
		goto a
	}
	pH = 0
	hH = 266
	pI = m.G1
	EA = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[177])))
	EB = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[178])))
	EC = m.Env.PyDict_SetItem(m, aA, EA, EB)
	a = m.M
	if EC < pH {
		u = hH
		v = aA
		w = pH
		goto g
	}
	pJ = 0
	pK = m.G1
	ED = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[142])))
	EE = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[179])))
	EF = m.Env.PyDict_SetItem(m, aA, ED, EE)
	a = m.M
	if EF < pJ {
		u = hH
		v = aA
		w = pJ
		goto g
	}
	gj = 0
	d3 = m.G1
	EG = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[180])))
	EH = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[145])))
	EI = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[1])))
	EJ = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[181])))
	bw = Fn4601(m, d3+755728, gj, EG, gj, EH, EI, EJ)
	a = m.M
	if bw == gj {
		u = hH
		v = aA
		w = gj
		goto g
	}
	EK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bw)+76)) = aA
	d4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d4 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = d4 + 1
	if d4 == 1073741823 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = d4
	if d4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
Q:
	pL = 0
	pM = m.G1
	EL = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[1])))
	EM = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[180])))
	EN = m.Env.PyDict_SetItem(m, EL, EM, bw)
	a = m.M
	if !(pL <= EN) {
		bd = 266
		be = bw
		bf = 0
		bg = pL
		goto n
	}
	pN = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < pN {
		goto cc
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = pO
	if pO != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
cc:
	aB = m.Env.PyDict_New(m)
	a = m.M
	if aB == 0 {
		d = k
		c = b
		e = 281
		goto a
	}
	pP = 0
	hI = 281
	pQ = m.G1
	EO = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[177])))
	EP = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[178])))
	EQ = m.Env.PyDict_SetItem(m, aB, EO, EP)
	a = m.M
	if EQ < pP {
		ar = hI
		as = aB
		at = pP
		goto j
	}
	pR = 0
	pS = m.G1
	ER = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[142])))
	ES = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[179])))
	ET = m.Env.PyDict_SetItem(m, aB, ER, ES)
	a = m.M
	if ET < pR {
		ar = hI
		as = aB
		at = pR
		goto j
	}
	gk = 0
	d5 = m.G1
	EU = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[182])))
	EV = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[145])))
	EW = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[1])))
	EX = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[183])))
	bx = Fn4601(m, d5+755744, gk, EU, gk, EV, EW, EX)
	a = m.M
	if bx == gk {
		ba = hI
		bb = aB
		bc = gk
		goto l
	}
	EY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+76)) = aB
	d6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d6 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = d6 + 1
	if d6 == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = d6
	if d6 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
R:
	pT = 0
	pU = m.G1
	EZ = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[1])))
	E0 = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[182])))
	E1 = m.Env.PyDict_SetItem(m, EZ, E0, bx)
	a = m.M
	if !(pT <= E1) {
		u = 281
		v = bx
		w = pT
		goto g
	}
	pV = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < pV {
		goto cd
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = pW
	if pW != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
cd:
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		d = k
		c = b
		e = 298
		goto a
	}
	pX = 0
	gl = 298
	pY = m.G1
	E2 = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[147])))
	E3 = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[148])))
	E4 = m.Env.PyDict_SetItem(m, ad, E2, E3)
	a = m.M
	if E4 < pX {
		u = gl
		v = ad
		w = pX
		goto g
	}
	pZ = 0
	p0 = m.G1
	E5 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[184])))
	E6 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[185])))
	E7 = m.Env.PyDict_SetItem(m, ad, E5, E6)
	a = m.M
	if E7 < pZ {
		u = gl
		v = ad
		w = pZ
		goto g
	}
	p1 = 0
	p2 = m.G1
	E8 = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[142])))
	E9 = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[148])))
	Fa = m.Env.PyDict_SetItem(m, ad, E8, E9)
	a = m.M
	if Fa < p1 {
		u = gl
		v = ad
		w = p1
		goto g
	}
	hJ = 0
	d7 = m.G1
	Fb = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[186])))
	Fc = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[145])))
	Fd = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[1])))
	Fe = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[187])))
	by = Fn4601(m, d7+755760, hJ, Fb, hJ, Fc, Fd, Fe)
	a = m.M
	if by == 0 {
		p3 = 0
		vs = gl
		vt = ad
		vu = p3
		vv = p3
		vw = hJ
		goto a4
	}
	Ff = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(by)+76)) = ad
	d8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d8 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = d8 + 1
	if d8 == 1073741823 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = d8
	if d8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
S:
	p4 = 0
	p5 = m.G1
	Fg = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[1])))
	Fh = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[186])))
	Fi = m.Env.PyDict_SetItem(m, Fg, Fh, by)
	a = m.M
	if !(p4 <= Fi) {
		bd = 298
		be = by
		bf = 0
		bg = p4
		goto n
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < p6 {
		goto ce
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = p7
	if p7 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
ce:
	aC = m.Env.PyDict_New(m)
	a = m.M
	if aC == 0 {
		d = k
		c = b
		e = 307
		goto a
	}
	p8 = 0
	hK = 307
	p9 = m.G1
	Fj = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[177])))
	Fk = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[178])))
	Fl = m.Env.PyDict_SetItem(m, aC, Fj, Fk)
	a = m.M
	if Fl < p8 {
		ba = hK
		bb = aC
		bc = p8
		goto l
	}
	qa = 0
	qb = m.G1
	Fm = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[142])))
	Fn = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[148])))
	Fo = m.Env.PyDict_SetItem(m, aC, Fm, Fn)
	a = m.M
	if Fo < qa {
		ba = hK
		bb = aC
		bc = qa
		goto l
	}
	gm = 0
	d9 = m.G1
	Fp = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[188])))
	Fq = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[145])))
	Fr = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[1])))
	Fs = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[189])))
	bz = Fn4601(m, d9+755776, gm, Fp, gm, Fq, Fr, Fs)
	a = m.M
	if bz == gm {
		ba = hK
		bb = aC
		bc = gm
		goto l
	}
	Ft = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bz)+76)) = aC
	ea = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ea {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ea + 1
	if ea == 1073741823 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ea
	if ea != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
T:
	hL = 0
	qc = m.G1
	Fu = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[1])))
	Fv = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[188])))
	Fw = m.Env.PyDict_SetItem(m, Fu, Fv, bz)
	a = m.M
	if !(hL <= Fw) {
		u = 307
		v = bz
		w = hL
		goto g
	}
	qd = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < qd {
		goto cf
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = qe
	if qe != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
cf:
	Fx = m.G1
	Fy = *(*int32)(unsafe.Add(a, uint32(Fx)+uint32(_consts[28])))
	ao = Fn4602(m, Fy)
	a = m.M
	if ao == 0 {
		d = k
		c = b
		e = 320
		goto a
	}
	Fz = m.G1
	FA = *(*int32)(unsafe.Add(a, uint32(Fz)+uint32(_consts[190])))
	aD = Fn4602(m, FA)
	a = m.M
	if aD == 0 {
		u = 321
		v = ao
		w = hL
		goto g
	}
	gn = 0
	FB = m.G1
	FC = *(*int32)(unsafe.Add(a, uint32(FB)+uint32(_consts[27])))
	aE = Fn4602(m, FC)
	a = m.M
	if aE == 0 {
		is = 322
		it = ao
		iu = aD
		iv = 0
		iw = gn
		goto D
	}
	FD = m.G1
	FE = *(*int32)(unsafe.Add(a, uint32(FD)+uint32(_consts[31])))
	aF = Fn4602(m, FE)
	a = m.M
	if aF == 0 {
		hM = 0
		b7 = 323
		b8 = ao
		b9 = aE
		bh = aD
		ca = hM
		cb = hM
		cc = gn
		cd = hM
		goto r
	}
	FF = m.G1
	FG = *(*int32)(unsafe.Add(a, uint32(FF)+uint32(_consts[191])))
	aG = Fn4602(m, FG)
	a = m.M
	if aG == 0 {
		qf = 0
		b7 = 324
		b8 = ao
		b9 = aE
		bh = aD
		ca = aF
		cb = qf
		cc = gn
		cd = qf
		goto r
	}
	FH = m.G1
	FI = *(*int32)(unsafe.Add(a, uint32(FH)+uint32(_consts[30])))
	aH = Fn4602(m, FI)
	a = m.M
	if aH == 0 {
		b7 = 325
		b8 = ao
		b9 = aE
		bh = aD
		ca = aF
		cb = 0
		cc = gn
		cd = aG
		goto r
	}
	qg = 320
	F = m.Env.PySet_New(m, int32(0))
	a = m.M
	if F == 0 {
		b7 = qg
		b8 = ao
		b9 = aE
		bh = aD
		ca = aF
		cb = 0
		cc = aH
		cd = aG
		goto r
	}
	FJ = m.Env.PySet_Add(m, F, ao)
	a = m.M
	if FJ < 0 {
		vp = ao
		goto a5
	}
	qh = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < qh {
		goto cg
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = qi
	if qi != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cg:
	qj = 0
	FK = m.Env.PySet_Add(m, F, aD)
	a = m.M
	if FK < qj {
		vp = qj
		goto a5
	}
	qk = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < qk {
		goto ch
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ql
	if ql != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ch:
	FL = m.Env.PySet_Add(m, F, aE)
	a = m.M
	if !(0 <= FL) {
		gI = b
		gJ = 320
		gK = aE
		gL = aF
		gM = F
		gN = aH
		gO = aG
		goto dN
	}
	qm = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < qm {
		goto ci
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = qn
	if qn != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ci:
	FM = m.Env.PySet_Add(m, F, aF)
	a = m.M
	if !(0 <= FM) {
		gP = b
		gQ = 320
		gR = aF
		gS = F
		gT = aH
		gU = aG
		goto dO
	}
	qo = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < qo {
		goto cj
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = qp
	if qp != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
cj:
	FN = m.Env.PySet_Add(m, F, aG)
	a = m.M
	if !(0 <= FN) {
		p = b
		q = 320
		r = F
		s = aH
		t = aG
		goto f
	}
	qq = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < qq {
		goto ck
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = qr
	if qr != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ck:
	FO = m.Env.PySet_Add(m, F, aH)
	a = m.M
	if !(0 <= FO) {
		aT = b
		aU = 320
		aV = F
		aW = aH
		goto o
	}
	qs = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < qs {
		goto cl
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = qt
	if qt != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
cl:
	qu = m.G1
	FP = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[1])))
	FQ = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[192])))
	FR = m.Env.PyDict_SetItem(m, FP, FQ, F)
	a = m.M
	if !(0 <= FR) {
		f = b
		g = 319
		h = F
		goto b
	}
	qv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < qv {
		goto cm
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = qw
	if qw != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
cm:
	aI = m.Env.PyDict_New(m)
	a = m.M
	if aI == 0 {
		d = k
		c = b
		e = 329
		goto a
	}
	hN = 329
	qx = m.G1
	FS = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[147])))
	FT = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[148])))
	FU = m.Env.PyDict_SetItem(m, aI, FS, FT)
	a = m.M
	if FU < 0 {
		f = b
		g = hN
		h = aI
		goto b
	}
	qy = m.G1
	FV = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[142])))
	FW = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[193])))
	FX = m.Env.PyDict_SetItem(m, aI, FV, FW)
	a = m.M
	if FX < 0 {
		f = b
		g = hN
		h = aI
		goto b
	}
	eb = m.G1
	hO = 0
	FY = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[194])))
	FZ = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[145])))
	F0 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[1])))
	F1 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[195])))
	bA = Fn4601(m, eb+755792, hO, FY, hO, FZ, F0, F1)
	a = m.M
	if bA == hO {
		f = b
		g = hN
		h = aI
		goto b
	}
	F2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bA)+76)) = aI
	ec = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ec {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ec + 1
	if ec == 1073741823 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ec
	if ec != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
U:
	qz = m.G1
	F3 = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[1])))
	F4 = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[194])))
	F5 = m.Env.PyDict_SetItem(m, F3, F4, bA)
	a = m.M
	if !(0 <= F5) {
		aT = b
		aU = 329
		aV = 0
		aW = bA
		goto o
	}
	qA = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < qA {
		goto cn
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = qB
	if qB != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
cn:
	qC = 345
	F6 = m.G1
	F7 = *(*int32)(unsafe.Add(a, uint32(F6)+uint32(_consts[53])))
	ed = Fn4602(m, F7)
	a = m.M
	if ed == 0 {
		d = k
		c = b
		e = qC
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	ds = Fn4603(m, ed, b+52, -2147483648, 0)
	a = m.M
	qD = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < qD {
		goto co
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = qE
	if qE != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
co:
	if ds == 0 {
		d = k
		c = b
		e = qC
		goto a
	}
	qF = m.G1
	F8 = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[1])))
	F9 = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[196])))
	Ga = m.Env.PyDict_SetItem(m, F8, F9, ds)
	a = m.M
	if !(0 <= Ga) {
		aT = b
		aU = 343
		aV = 0
		aW = ds
		goto o
	}
	qG = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < qG {
		goto cp
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = qH
	if qH != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
cp:
	a5 = m.Env.PyDict_New(m)
	a = m.M
	if a5 == 0 {
		d = k
		c = b
		e = 348
		goto a
	}
	qI = m.G1
	Gb = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[177])))
	Gc = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[178])))
	Gd = m.Env.PyDict_SetItem(m, a5, Gb, Gc)
	a = m.M
	if Gd < 0 {
		goto F
	}
	qJ = m.G1
	Ge = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[142])))
	Gf = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[178])))
	Gg = m.Env.PyDict_SetItem(m, a5, Ge, Gf)
	a = m.M
	if Gg < 0 {
		goto F
	}
	ee = m.G1
	hP = 0
	Gh = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[197])))
	Gi = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[145])))
	Gj = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[1])))
	Gk = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[198])))
	bB = Fn4601(m, ee+755808, hP, Gh, hP, Gi, Gj, Gk)
	a = m.M
	if bB == hP {
		goto F
	}
	Gl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+76)) = a5
	ef = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ef {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ef + 1
	if ef == 1073741823 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ef
	if ef != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
V:
	qK = 0
	qL = m.G1
	Gm = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[1])))
	Gn = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[197])))
	Go = m.Env.PyDict_SetItem(m, Gm, Gn, bB)
	a = m.M
	if !(qK <= Go) {
		p = b
		q = 348
		r = 0
		s = qK
		t = bB
		goto f
	}
	qM = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < qM {
		goto cq
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = qN
	if qN != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
cq:
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		d = k
		c = b
		e = 368
		goto a
	}
	eg = 368
	qO = m.G1
	Gp = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[177])))
	Gq = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[178])))
	Gr = m.Env.PyDict_SetItem(m, N, Gp, Gq)
	a = m.M
	if Gr < 0 {
		i = eg
		j = N
		goto c
	}
	qP = m.G1
	Gs = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[199])))
	Gt = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[158])))
	Gu = m.Env.PyDict_SetItem(m, N, Gs, Gt)
	a = m.M
	if Gu < 0 {
		i = eg
		j = N
		goto c
	}
	qQ = m.G1
	Gv = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[200])))
	Gw = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[81])))
	Gx = m.Env.PyDict_SetItem(m, N, Gv, Gw)
	a = m.M
	if Gx < 0 {
		i = eg
		j = N
		goto c
	}
	qR = m.G1
	Gy = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[142])))
	Gz = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[81])))
	GA = m.Env.PyDict_SetItem(m, N, Gy, Gz)
	a = m.M
	if GA < 0 {
		i = eg
		j = N
		goto c
	}
	eh = m.G1
	hQ = 0
	GB = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[201])))
	GC = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[145])))
	GD = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[1])))
	GE = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[202])))
	bC = Fn4601(m, eh+755824, hQ, GB, hQ, GC, GD, GE)
	a = m.M
	if bC == hQ {
		i = eg
		j = N
		goto c
	}
	GF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC)+76)) = N
	ei = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ei {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ei + 1
	if ei == 1073741823 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ei
	if ei != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
W:
	qS = m.G1
	GG = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[1])))
	GH = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[201])))
	GI = m.Env.PyDict_SetItem(m, GG, GH, bC)
	a = m.M
	if !(0 <= GI) {
		aT = b
		aU = 368
		aV = 0
		aW = bC
		goto o
	}
	qT = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < qT {
		goto cr
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = qU
	if qU != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
cr:
	O = m.Env.PyDict_New(m)
	a = m.M
	if O == 0 {
		d = k
		c = b
		e = 389
		goto a
	}
	GJ = m.G1
	GK = *(*int32)(unsafe.Add(a, uint32(GJ)+uint32(_consts[199])))
	GL = m.G5
	GM = m.Env.PyDict_SetItem(m, O, GK, GL)
	a = m.M
	if GM < 0 {
		goto q
	}
	GN = m.G1
	GO = *(*int32)(unsafe.Add(a, uint32(GN)+uint32(_consts[203])))
	GP = m.G5
	GQ = m.Env.PyDict_SetItem(m, O, GO, GP)
	a = m.M
	if GQ < 0 {
		goto q
	}
	GR = m.G1
	GS = *(*int32)(unsafe.Add(a, uint32(GR)+uint32(_consts[204])))
	GT = m.G5
	GU = m.Env.PyDict_SetItem(m, O, GS, GT)
	a = m.M
	if GU < 0 {
		goto q
	}
	GV = m.G1
	GW = *(*int32)(unsafe.Add(a, uint32(GV)+uint32(_consts[205])))
	GX = m.G33
	GY = m.Env.PyDict_SetItem(m, O, GW, GX)
	a = m.M
	if GY < 0 {
		goto q
	}
	GZ = m.G1
	G4 = *(*int32)(unsafe.Add(a, uint32(GZ)+uint32(_consts[206])))
	G8 = m.G5
	G9 = m.Env.PyDict_SetItem(m, O, G4, G8)
	a = m.M
	if G9 < 0 {
		goto q
	}
	Ha = m.G1
	Hb = *(*int32)(unsafe.Add(a, uint32(Ha)+uint32(_consts[207])))
	Hc = m.G5
	Hd = m.Env.PyDict_SetItem(m, O, Hb, Hc)
	a = m.M
	if Hd < 0 {
		goto q
	}
	G = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if G == 0 {
		goto q
	}
	qV = m.G1
	He = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[157])))
	Hf = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[158])))
	Hg = m.Env.PyDict_SetItem(m, G, He, Hf)
	a = m.M
	if Hg < 0 {
		goto k
	}
	qW = m.G1
	Hh = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[177])))
	Hi = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[178])))
	Hj = m.Env.PyDict_SetItem(m, G, Hh, Hi)
	a = m.M
	if Hj < 0 {
		goto k
	}
	qX = m.G1
	Hk = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[199])))
	Hl = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[208])))
	Hm = m.Env.PyDict_SetItem(m, G, Hk, Hl)
	a = m.M
	if Hm < 0 {
		goto k
	}
	qY = m.G1
	Hn = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[203])))
	Ho = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[209])))
	Hp = m.Env.PyDict_SetItem(m, G, Hn, Ho)
	a = m.M
	if Hp < 0 {
		goto k
	}
	qZ = m.G1
	Hq = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[204])))
	Hr = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[209])))
	Hs = m.Env.PyDict_SetItem(m, G, Hq, Hr)
	a = m.M
	if Hs < 0 {
		goto k
	}
	q0 = m.G1
	Ht = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[205])))
	Hu = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[210])))
	Hv = m.Env.PyDict_SetItem(m, G, Ht, Hu)
	a = m.M
	if Hv < 0 {
		goto k
	}
	q1 = m.G1
	Hw = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[206])))
	Hx = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[211])))
	Hy = m.Env.PyDict_SetItem(m, G, Hw, Hx)
	a = m.M
	if Hy < 0 {
		goto k
	}
	q2 = m.G1
	Hz = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[207])))
	HA = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[212])))
	HB = m.Env.PyDict_SetItem(m, G, Hz, HA)
	a = m.M
	if HB < 0 {
		goto k
	}
	q3 = m.G1
	HC = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[142])))
	HD = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[85])))
	HE = m.Env.PyDict_SetItem(m, G, HC, HD)
	a = m.M
	if HE < 0 {
		goto k
	}
	ej = m.G1
	hR = 0
	HF = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[213])))
	HG = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[145])))
	HH = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[1])))
	HI = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[214])))
	a6 = Fn4601(m, ej+755840, hR, HF, hR, HG, HH, HI)
	a = m.M
	if a6 == hR {
		goto k
	}
	HJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+68)) = O
	q4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < q4 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = q4 + 1
dY:
	*(*int32)(unsafe.Add(a, uint32(a6)+76)) = G
	q5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < q5 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = q5 + 1
dZ:
	q6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < q6 {
		goto cs
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = q7
	if q7 != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
cs:
	q8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < q8 {
		goto ct
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = q9
	if q9 != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ct:
	ra = m.G1
	HK = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[1])))
	HL = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[213])))
	HM = m.Env.PyDict_SetItem(m, HK, HL, a6)
	a = m.M
	if !(0 <= HM) {
		f = b
		g = 389
		h = a6
		goto b
	}
	rb = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < rb {
		goto cu
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = rc
	if rc != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
cu:
	P = m.Env.PyDict_New(m)
	a = m.M
	if P == 0 {
		d = k
		c = b
		e = 481
		goto a
	}
	ek = 481
	rd = m.G1
	HN = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[215])))
	HO = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[158])))
	HP = m.Env.PyDict_SetItem(m, P, HN, HO)
	a = m.M
	if HP < 0 {
		f = b
		g = ek
		h = P
		goto b
	}
	re = m.G1
	HQ = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[216])))
	HR = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[148])))
	HS = m.Env.PyDict_SetItem(m, P, HQ, HR)
	a = m.M
	if HS < 0 {
		f = b
		g = ek
		h = P
		goto b
	}
	rf = m.G1
	HT = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[161])))
	HU = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[85])))
	HV = m.Env.PyDict_SetItem(m, P, HT, HU)
	a = m.M
	if HV < 0 {
		f = b
		g = ek
		h = P
		goto b
	}
	rg = m.G1
	HW = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[142])))
	HX = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[217])))
	HY = m.Env.PyDict_SetItem(m, P, HW, HX)
	a = m.M
	if HY < 0 {
		f = b
		g = ek
		h = P
		goto b
	}
	el = m.G1
	hS = 0
	HZ = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[218])))
	H0 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[145])))
	H1 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[1])))
	H2 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[219])))
	bD = Fn4601(m, el+755856, hS, HZ, hS, H0, H1, H2)
	a = m.M
	if bD == hS {
		f = b
		g = ek
		h = P
		goto b
	}
	H3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bD)+76)) = P
	em = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < em {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = em + 1
	if em == 1073741823 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = em
	if em != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
X:
	hT = 0
	rh = m.G1
	H4 = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[1])))
	H5 = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[218])))
	H6 = m.Env.PyDict_SetItem(m, H4, H5, bD)
	a = m.M
	if !(hT <= H6) {
		p = b
		q = 481
		r = 0
		s = hT
		t = bD
		goto f
	}
	ri = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ri {
		goto cv
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = rj
	if rj != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
cv:
	rk = m.G1
	H7 = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[220])))
	H8 = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[145])))
	ae = Fn4604(m, H7, H8)
	a = m.M
	if ae == 0 {
		d = k
		c = b
		e = 506
		goto a
	}
	gp = 506
	a3 = m.Env.PyDict_New(m)
	a = m.M
	if a3 == 0 {
		p = b
		q = gp
		r = 0
		s = hT
		t = ae
		goto f
	}
	rl = m.G1
	H9 = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[216])))
	Ia = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[148])))
	Ib = m.Env.PyDict_SetItem(m, a3, H9, Ia)
	a = m.M
	if Ib < 0 {
		goto u
	}
	rm = m.G1
	Ic = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[152])))
	Id = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[221])))
	Ie = m.Env.PyDict_SetItem(m, a3, Ic, Id)
	a = m.M
	if Ie < 0 {
		goto u
	}
	rn = m.G1
	If = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[168])))
	Ig = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[222])))
	Ih = m.Env.PyDict_SetItem(m, a3, If, Ig)
	a = m.M
	if Ih < 0 {
		goto u
	}
	Ii = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	Ij = m.G23
	Ik = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(Ik)+uint32(_consts[223])))
	if Ii != Ij {
		goto d0
	}
	Il = m.Env.PyDict_SetItem(m, ae, ro, a3)
	a = m.M
	rp = Il
d1:
	if rp < 0 {
		goto u
	}
	rq = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < rq {
		goto cw
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = rr
	if rr != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
cw:
	rs = m.G1
	In = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[220])))
	Io = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[4])))
	bE = Fn4605(m, In, Io, ae)
	a = m.M
	if bE == 0 {
		i = gp
		j = ae
		goto c
	}
	Ip = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	Iq = m.G1
	Ir = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[42])))
	en = Fn4602(m, Ir)
	a = m.M
	if en == 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bE
	rt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rt
	dt = Fn4603(m, en, b+52, -2147483647, rt)
	a = m.M
	ru = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < ru {
		goto cx
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = rv
	if rv != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
cx:
	if dt == 0 {
		goto a6
	}
	rw = m.G1
	Is = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[1])))
	It = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[220])))
	Iu = m.Env.PyDict_SetItem(m, Is, It, dt)
	a = m.M
	if 0 <= Iu {
		goto d2
	}
	p = b
	q = gp
	r = bE
	s = dt
	t = ae
	goto f
d0:
	Im = m.Env.PyObject_SetItem(m, ae, ro, a3)
	a = m.M
	rp = Im
	goto d1
d2:
	rx = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < rx {
		goto cy
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = ry
	if ry != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
cy:
	rz = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < rz {
		goto cz
	}
	rA = rz + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = rA
	if rA != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
cz:
	rB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < rB {
		goto cA
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = rC
	if rC != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cA:
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		d = k
		c = b
		e = 512
		goto a
	}
	du = 512
	rD = m.G1
	Iv = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[215])))
	Iw = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[158])))
	Ix = m.Env.PyDict_SetItem(m, H, Iv, Iw)
	a = m.M
	if Ix < 0 {
		i = du
		j = H
		goto c
	}
	rE = m.G1
	Iy = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[147])))
	Iz = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[148])))
	IA = m.Env.PyDict_SetItem(m, H, Iy, Iz)
	a = m.M
	if IA < 0 {
		i = du
		j = H
		goto c
	}
	rF = m.G1
	IB = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[224])))
	IC = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[148])))
	ID = m.Env.PyDict_SetItem(m, H, IB, IC)
	a = m.M
	if ID < 0 {
		i = du
		j = H
		goto c
	}
	rG = m.G1
	IE = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[225])))
	IF = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[226])))
	IG = m.Env.PyDict_SetItem(m, H, IE, IF)
	a = m.M
	if IG < 0 {
		i = du
		j = H
		goto c
	}
	rH = m.G1
	IH = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[142])))
	II = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[220])))
	IJ = m.Env.PyDict_SetItem(m, H, IH, II)
	a = m.M
	if IJ < 0 {
		i = du
		j = H
		goto c
	}
	eo = m.G1
	hU = 0
	IK = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[227])))
	IL = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[145])))
	IM = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[1])))
	IN = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[228])))
	bF = Fn4601(m, eo+755872, hU, IK, hU, IL, IM, IN)
	a = m.M
	if bF == hU {
		i = du
		j = H
		goto c
	}
	IO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+76)) = H
	ep = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ep {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ep + 1
	if ep == 1073741823 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ep
	if ep != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Y:
	rI = m.G1
	IP = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[1])))
	IQ = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[227])))
	IR = m.Env.PyDict_SetItem(m, IP, IQ, bF)
	a = m.M
	if !(0 <= IR) {
		f = b
		g = 512
		h = bF
		goto b
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < rJ {
		goto cB
	}
	rK = rJ + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = rK
	if rK != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
cB:
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		d = k
		c = b
		e = 677
		goto a
	}
	gq = 677
	rL = m.G1
	IS = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[168])))
	IT = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[59])))
	IU = m.Env.PyDict_SetItem(m, af, IS, IT)
	a = m.M
	if IU < 0 {
		f = b
		g = gq
		h = af
		goto b
	}
	rM = m.G1
	IV = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[161])))
	IW = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[85])))
	IX = m.Env.PyDict_SetItem(m, af, IV, IW)
	a = m.M
	if IX < 0 {
		f = b
		g = gq
		h = af
		goto b
	}
	rN = m.G1
	IY = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[142])))
	IZ = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[143])))
	I0 = m.Env.PyDict_SetItem(m, af, IY, IZ)
	a = m.M
	if I0 < 0 {
		f = b
		g = gq
		h = af
		goto b
	}
	eq = m.G1
	hV = 0
	I1 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[229])))
	I2 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[145])))
	I3 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[1])))
	I4 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[230])))
	bG = Fn4601(m, eq+755888, hV, I1, hV, I2, I3, I4)
	a = m.M
	if bG == hV {
		f = b
		g = gq
		h = af
		goto b
	}
	I5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bG)+76)) = af
	er = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < er {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = er + 1
	if er == 1073741823 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = er
	if er != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
Z:
	rO = 0
	rP = m.G1
	I6 = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[1])))
	I7 = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[229])))
	I8 = m.Env.PyDict_SetItem(m, I6, I7, bG)
	a = m.M
	if !(rO <= I8) {
		p = b
		q = 677
		r = 0
		s = rO
		t = bG
		goto f
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < rQ {
		goto cC
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = rR
	if rR != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
cC:
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		d = k
		c = b
		e = 693
		goto a
	}
	dv = 693
	rS = m.G1
	I9 = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[161])))
	Ja = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[85])))
	Jb = m.Env.PyDict_SetItem(m, I, I9, Ja)
	a = m.M
	if Jb < 0 {
		i = dv
		j = I
		goto c
	}
	rT = m.G1
	Jc = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[231])))
	Jd = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[36])))
	Je = m.Env.PyDict_SetItem(m, I, Jc, Jd)
	a = m.M
	if Je < 0 {
		i = dv
		j = I
		goto c
	}
	rU = m.G1
	Jf = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[232])))
	Jg = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[185])))
	Jh = m.Env.PyDict_SetItem(m, I, Jf, Jg)
	a = m.M
	if Jh < 0 {
		i = dv
		j = I
		goto c
	}
	rV = m.G1
	Ji = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[233])))
	Jj = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[234])))
	Jk = m.Env.PyDict_SetItem(m, I, Ji, Jj)
	a = m.M
	if Jk < 0 {
		i = dv
		j = I
		goto c
	}
	rW = m.G1
	Jl = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[142])))
	Jm = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[148])))
	Jn = m.Env.PyDict_SetItem(m, I, Jl, Jm)
	a = m.M
	if Jn < 0 {
		i = dv
		j = I
		goto c
	}
	es = m.G1
	Jo = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[235])))
	rX = 0
	Jp = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[145])))
	Jq = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[1])))
	Jr = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[236])))
	bH = Fn4601(m, es+755904, 8, Jo, rX, Jp, Jq, Jr)
	a = m.M
	if bH == rX {
		i = dv
		j = I
		goto c
	}
	Js = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+76)) = I
	et = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < et {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = et + 1
	if et == 1073741823 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = et
	if et != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aa:
	rY = m.G1
	Jt = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[1])))
	Ju = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[235])))
	Jv = m.Env.PyDict_SetItem(m, Jt, Ju, bH)
	a = m.M
	if !(0 <= Jv) {
		f = b
		g = 693
		h = bH
		goto b
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < rZ {
		goto cD
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = r0
	if r0 != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
cD:
	r1 = m.G1
	Jw = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[237])))
	Jx = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[145])))
	ap = Fn4604(m, Jw, Jx)
	a = m.M
	if ap == 0 {
		d = k
		c = b
		e = 734
		goto a
	}
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		f = b
		g = 734
		h = ap
		goto b
	}
	dw = 734
	r2 = m.G1
	Jy = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[238])))
	Jz = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[185])))
	JA = m.Env.PyDict_SetItem(m, J, Jy, Jz)
	a = m.M
	if JA < 0 {
		b5 = dw
		b6 = J
		goto p
	}
	r3 = m.G1
	JB = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[239])))
	JC = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[240])))
	JD = m.Env.PyDict_SetItem(m, J, JB, JC)
	a = m.M
	if JD < 0 {
		b5 = dw
		b6 = J
		goto p
	}
	r4 = m.G1
	JE = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[241])))
	JF = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[242])))
	JG = m.Env.PyDict_SetItem(m, J, JE, JF)
	a = m.M
	if JG < 0 {
		b5 = dw
		b6 = J
		goto p
	}
	r5 = m.G1
	JH = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[243])))
	JI = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[129])))
	JJ = m.Env.PyDict_SetItem(m, J, JH, JI)
	a = m.M
	if JJ < 0 {
		b5 = dw
		b6 = J
		goto p
	}
	r6 = m.G1
	JK = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[244])))
	JL = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[245])))
	JM = m.Env.PyDict_SetItem(m, J, JK, JL)
	a = m.M
	if JM < 0 {
		b5 = dw
		b6 = J
		goto p
	}
	JN = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	JO = m.G23
	JP = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(JP)+uint32(_consts[223])))
	if JN != JO {
		goto d3
	}
	JQ = m.Env.PyDict_SetItem(m, ap, r7, J)
	a = m.M
	r8 = JQ
d4:
	if r8 < 0 {
		b5 = dw
		b6 = J
		goto p
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < r9 {
		goto cE
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = sa
	if sa != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
cE:
	sb = m.G1
	JS = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[237])))
	JT = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[4])))
	a7 = Fn4605(m, JS, JT, ap)
	a = m.M
	if a7 != 0 {
		goto d5
	}
	f = b
	g = 734
	h = ap
	goto b
d3:
	JR = m.Env.PyObject_SetItem(m, ap, r7, J)
	a = m.M
	r8 = JR
	goto d4
d5:
	JU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	sc = 733
	JV = m.G1
	JW = *(*int32)(unsafe.Add(a, uint32(JV)+uint32(_consts[42])))
	eu = Fn4602(m, JW)
	a = m.M
	if eu == 0 {
		b5 = sc
		b6 = a7
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a7
	sd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sd
	dx = Fn4603(m, eu, b+52, -2147483647, sd)
	a = m.M
	se = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < se {
		goto cF
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = sf
	if sf != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
cF:
	if dx == 0 {
		b5 = sc
		b6 = a7
		goto p
	}
	sg = m.G1
	JX = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[1])))
	JY = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[237])))
	JZ = m.Env.PyDict_SetItem(m, JX, JY, dx)
	a = m.M
	if !(0 <= JZ) {
		p = b
		q = 734
		r = ap
		s = dx
		t = a7
		goto f
	}
	sh = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < sh {
		goto cG
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = si
	if si != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
cG:
	sj = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < sj {
		goto cH
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = sk
	if sk != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
cH:
	sl = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < sl {
		goto cI
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = sm
	if sm != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
cI:
	o = m.Env.X_PyDict_NewPresized(m, int32(11))
	a = m.M
	if o == 0 {
		d = k
		c = b
		e = 742
		goto a
	}
	aq = 742
	sn = m.G1
	J0 = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[233])))
	J1 = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[234])))
	J2 = m.Env.PyDict_SetItem(m, o, J0, J1)
	a = m.M
	if J2 < 0 {
		f = b
		g = aq
		h = o
		goto b
	}
	so = m.G1
	J3 = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[161])))
	J4 = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[85])))
	J5 = m.Env.PyDict_SetItem(m, o, J3, J4)
	a = m.M
	if J5 < 0 {
		f = b
		g = aq
		h = o
		goto b
	}
	sp = m.G1
	J6 = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[246])))
	J7 = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[148])))
	J8 = m.Env.PyDict_SetItem(m, o, J6, J7)
	a = m.M
	if J8 < 0 {
		f = b
		g = aq
		h = o
		goto b
	}
	sq = m.G1
	J9 = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[241])))
	Ka = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[242])))
	Kb = m.Env.PyDict_SetItem(m, o, J9, Ka)
	a = m.M
	if Kb < 0 {
		f = b
		g = aq
		h = o
		goto b
	}
	sr = m.G1
	Kc = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[243])))
	Kd = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[247])))
	Ke = m.Env.PyDict_SetItem(m, o, Kc, Kd)
	a = m.M
	if Ke < 0 {
		f = b
		g = aq
		h = o
		goto b
	}
	ss = m.G1
	Kf = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[248])))
	Kg = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[193])))
	Kh = m.Env.PyDict_SetItem(m, o, Kf, Kg)
	a = m.M
	if Kh < 0 {
		f = b
		g = aq
		h = o
		goto b
	}
	st = m.G1
	Ki = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[244])))
	Kj = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[249])))
	Kk = m.Env.PyDict_SetItem(m, o, Ki, Kj)
	a = m.M
	if Kk < 0 {
		f = b
		g = aq
		h = o
		goto b
	}
	su = m.G1
	Kl = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[250])))
	Km = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[36])))
	Kn = m.Env.PyDict_SetItem(m, o, Kl, Km)
	a = m.M
	if Kn < 0 {
		f = b
		g = aq
		h = o
		goto b
	}
	sv = m.G1
	Ko = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[251])))
	Kp = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[210])))
	Kq = m.Env.PyDict_SetItem(m, o, Ko, Kp)
	a = m.M
	if Kq < 0 {
		f = b
		g = aq
		h = o
		goto b
	}
	sw = m.G1
	Kr = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[252])))
	Ks = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[253])))
	Kt = m.Env.PyDict_SetItem(m, o, Kr, Ks)
	a = m.M
	if Kt < 0 {
		f = b
		g = aq
		h = o
		goto b
	}
	sx = m.G1
	Ku = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[142])))
	Kv = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[237])))
	Kw = m.Env.PyDict_SetItem(m, o, Ku, Kv)
	a = m.M
	if Kw < 0 {
		f = b
		g = aq
		h = o
		goto b
	}
	ev = m.G1
	Kx = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[254])))
	sy = 0
	Ky = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[145])))
	Kz = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[1])))
	KA = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[255])))
	ag = Fn4601(m, ev+755920, 8, Kx, sy, Ky, Kz, KA)
	a = m.M
	if ag == sy {
		f = b
		g = aq
		h = o
		goto b
	}
	KB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	hW = 0
	KC = m.G1
	KD = *(*int32)(unsafe.Add(a, uint32(KC)+uint32(_consts[256])))
	sz = m.Env.PyObject_CallObject(m, KD, hW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+56)) = sz
	sA = 742
	if sz == 0 {
		p = b
		q = sA
		r = o
		s = hW
		t = ag
		goto f
	}
	KE = m.G1
	KF = *(*int32)(unsafe.Add(a, uint32(KE)+uint32(_consts[61])))
	sB = Fn4602(m, KF)
	a = m.M
	if sB == 0 {
		p = b
		q = 746
		r = o
		s = hW
		t = ag
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = o
	KG = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(KG)+8)) = sB
	KH = m.G2
	*(*int32)(unsafe.Add(a, uint32(ag)+72)) = KH + 2391
	ew = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ew {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ew + 1
	if ew == 1073741823 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ew
	if ew != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ab:
	sC = m.G1
	KI = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[1])))
	KJ = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[254])))
	KK = m.Env.PyDict_SetItem(m, KI, KJ, ag)
	a = m.M
	if KK < 0 {
		i = sA
		j = ag
		goto c
	}
	sD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < sD {
		goto cJ
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = sE
	if sE != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
cJ:
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		d = k
		c = b
		e = 925
		goto a
	}
	dy = 925
	sF = m.G1
	KL = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[168])))
	KM = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[59])))
	KN = m.Env.PyDict_SetItem(m, K, KL, KM)
	a = m.M
	if KN < 0 {
		i = dy
		j = K
		goto c
	}
	sG = m.G1
	KO = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[224])))
	KP = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[148])))
	KQ = m.Env.PyDict_SetItem(m, K, KO, KP)
	a = m.M
	if KQ < 0 {
		i = dy
		j = K
		goto c
	}
	sH = m.G1
	KR = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[238])))
	KS = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[185])))
	KT = m.Env.PyDict_SetItem(m, K, KR, KS)
	a = m.M
	if KT < 0 {
		i = dy
		j = K
		goto c
	}
	sI = m.G1
	KU = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[257])))
	KV = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[258])))
	KW = m.Env.PyDict_SetItem(m, K, KU, KV)
	a = m.M
	if KW < 0 {
		i = dy
		j = K
		goto c
	}
	sJ = m.G1
	KX = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[142])))
	KY = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[259])))
	KZ = m.Env.PyDict_SetItem(m, K, KX, KY)
	a = m.M
	if KZ < 0 {
		i = dy
		j = K
		goto c
	}
	ex = m.G1
	hX = 0
	K0 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[260])))
	K1 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[145])))
	K2 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[1])))
	K3 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[261])))
	bI = Fn4601(m, ex+755936, hX, K0, hX, K1, K2, K3)
	a = m.M
	if bI == hX {
		i = dy
		j = K
		goto c
	}
	K4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+76)) = K
	ey = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ey {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ey + 1
	if ey == 1073741823 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ey
	if ey != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ac:
	sK = m.G1
	K5 = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[1])))
	K6 = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[260])))
	K7 = m.Env.PyDict_SetItem(m, K5, K6, bI)
	a = m.M
	if !(0 <= K7) {
		f = b
		g = 925
		h = bI
		goto b
	}
	sL = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < sL {
		goto cK
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = sM
	if sM != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
cK:
	aJ = m.Env.PyDict_New(m)
	a = m.M
	if aJ == 0 {
		d = k
		c = b
		e = 940
		goto a
	}
	hY = 940
	sN = m.G1
	K8 = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[168])))
	K9 = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[59])))
	La = m.Env.PyDict_SetItem(m, aJ, K8, K9)
	a = m.M
	if La < 0 {
		f = b
		g = hY
		h = aJ
		goto b
	}
	sO = m.G1
	Lb = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[142])))
	Lc = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[210])))
	Ld = m.Env.PyDict_SetItem(m, aJ, Lb, Lc)
	a = m.M
	if Ld < 0 {
		f = b
		g = hY
		h = aJ
		goto b
	}
	ez = m.G1
	hZ = 0
	Le = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[262])))
	Lf = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[145])))
	Lg = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[1])))
	Lh = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[263])))
	bJ = Fn4601(m, ez+755952, hZ, Le, hZ, Lf, Lg, Lh)
	a = m.M
	if bJ == hZ {
		f = b
		g = hY
		h = aJ
		goto b
	}
	Li = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bJ)+76)) = aJ
	eA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eA {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eA + 1
	if eA == 1073741823 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eA
	if eA != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ad:
	sP = 0
	sQ = m.G1
	Lj = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[1])))
	Lk = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[262])))
	Ll = m.Env.PyDict_SetItem(m, Lj, Lk, bJ)
	a = m.M
	if !(sP <= Ll) {
		p = b
		q = 940
		r = 0
		s = sP
		t = bJ
		goto f
	}
	sR = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < sR {
		goto cL
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = sS
	if sS != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
cL:
	aK = m.Env.PyDict_New(m)
	a = m.M
	if aK == 0 {
		d = k
		c = b
		e = 944
		goto a
	}
	h0 = 944
	sT = m.G1
	Lm = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[224])))
	Ln = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[148])))
	Lo = m.Env.PyDict_SetItem(m, aK, Lm, Ln)
	a = m.M
	if Lo < 0 {
		i = h0
		j = aK
		goto c
	}
	sU = m.G1
	Lp = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[142])))
	Lq = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[210])))
	Lr = m.Env.PyDict_SetItem(m, aK, Lp, Lq)
	a = m.M
	if Lr < 0 {
		i = h0
		j = aK
		goto c
	}
	eB = m.G1
	h1 = 0
	Ls = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[264])))
	Lt = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[145])))
	Lu = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[1])))
	Lv = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[265])))
	bK = Fn4601(m, eB+755968, h1, Ls, h1, Lt, Lu, Lv)
	a = m.M
	if bK == h1 {
		i = h0
		j = aK
		goto c
	}
	Lw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+76)) = aK
	eC = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eC {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = eC + 1
	if eC == 1073741823 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = eC
	if eC != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ae:
	sV = m.G1
	Lx = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[1])))
	Ly = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[264])))
	Lz = m.Env.PyDict_SetItem(m, Lx, Ly, bK)
	a = m.M
	if !(0 <= Lz) {
		f = b
		g = 944
		h = bK
		goto b
	}
	sW = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < sW {
		goto cM
	}
	sX = sW + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = sX
	if sX != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
cM:
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q == 0 {
		d = k
		c = b
		e = 949
		goto a
	}
	eD = 949
	sY = m.G1
	LA = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[168])))
	LB = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[59])))
	LC = m.Env.PyDict_SetItem(m, Q, LA, LB)
	a = m.M
	if LC < 0 {
		f = b
		g = eD
		h = Q
		goto b
	}
	sZ = m.G1
	LD = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[238])))
	LE = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[266])))
	LF = m.Env.PyDict_SetItem(m, Q, LD, LE)
	a = m.M
	if LF < 0 {
		f = b
		g = eD
		h = Q
		goto b
	}
	s0 = m.G1
	LG = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[267])))
	LH = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[158])))
	LI = m.Env.PyDict_SetItem(m, Q, LG, LH)
	a = m.M
	if LI < 0 {
		f = b
		g = eD
		h = Q
		goto b
	}
	s1 = m.G1
	LJ = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[142])))
	LK = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[148])))
	LL = m.Env.PyDict_SetItem(m, Q, LJ, LK)
	a = m.M
	if LL < 0 {
		f = b
		g = eD
		h = Q
		goto b
	}
	eE = m.G1
	h2 = 0
	LM = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[268])))
	LN = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[145])))
	LO = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[1])))
	LP = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[269])))
	bL = Fn4601(m, eE+755984, h2, LM, h2, LN, LO, LP)
	a = m.M
	if bL == h2 {
		f = b
		g = eD
		h = Q
		goto b
	}
	LQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+76)) = Q
	eF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eF {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = eF + 1
	if eF == 1073741823 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = eF
	if eF != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
af:
	s2 = 0
	s3 = m.G1
	LR = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[1])))
	LS = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[268])))
	LT = m.Env.PyDict_SetItem(m, LR, LS, bL)
	a = m.M
	if !(s2 <= LT) {
		p = b
		q = 949
		r = 0
		s = s2
		t = bL
		goto f
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < s4 {
		goto cN
	}
	s5 = s4 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = s5
	if s5 != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
cN:
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		d = k
		c = b
		e = 980
		goto a
	}
	gr = 980
	s6 = m.G1
	LU = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[270])))
	LV = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[266])))
	LW = m.Env.PyDict_SetItem(m, ah, LU, LV)
	a = m.M
	if LW < 0 {
		i = gr
		j = ah
		goto c
	}
	s7 = m.G1
	LX = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[271])))
	LY = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[226])))
	LZ = m.Env.PyDict_SetItem(m, ah, LX, LY)
	a = m.M
	if LZ < 0 {
		i = gr
		j = ah
		goto c
	}
	s8 = m.G1
	L0 = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[142])))
	L3 = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[272])))
	L5 = m.Env.PyDict_SetItem(m, ah, L0, L3)
	a = m.M
	if L5 < 0 {
		i = gr
		j = ah
		goto c
	}
	eG = m.G1
	h3 = 0
	L7 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[273])))
	Ma = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[145])))
	Mb = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[1])))
	Mc = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[274])))
	bM = Fn4601(m, eG+756000, h3, L7, h3, Ma, Mb, Mc)
	a = m.M
	if bM == h3 {
		i = gr
		j = ah
		goto c
	}
	Md = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM)+76)) = ah
	eH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eH {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = eH + 1
	if eH == 1073741823 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = eH
	if eH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ag:
	s9 = m.G1
	Me = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[1])))
	Mf = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[273])))
	Mg = m.Env.PyDict_SetItem(m, Me, Mf, bM)
	a = m.M
	if !(0 <= Mg) {
		f = b
		g = 980
		h = bM
		goto b
	}
	ta = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ta {
		goto cO
	}
	tb = ta + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = tb
	if tb != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
cO:
	R = m.Env.PyDict_New(m)
	a = m.M
	if R == 0 {
		d = k
		c = b
		e = 1004
		goto a
	}
	eI = 1004
	tc = m.G1
	Mh = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[275])))
	Mi = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[59])))
	Mj = m.Env.PyDict_SetItem(m, R, Mh, Mi)
	a = m.M
	if Mj < 0 {
		f = b
		g = eI
		h = R
		goto b
	}
	td = m.G1
	Mk = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[276])))
	Ml = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[277])))
	Mm = m.Env.PyDict_SetItem(m, R, Mk, Ml)
	a = m.M
	if Mm < 0 {
		f = b
		g = eI
		h = R
		goto b
	}
	te = m.G1
	Mn = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[270])))
	Mo = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[266])))
	Mp = m.Env.PyDict_SetItem(m, R, Mn, Mo)
	a = m.M
	if Mp < 0 {
		f = b
		g = eI
		h = R
		goto b
	}
	tf = m.G1
	Mq = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[142])))
	Mr = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[259])))
	Ms = m.Env.PyDict_SetItem(m, R, Mq, Mr)
	a = m.M
	if Ms < 0 {
		f = b
		g = eI
		h = R
		goto b
	}
	eJ = m.G1
	h4 = 0
	Mt = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[278])))
	Mu = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[145])))
	Mv = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[1])))
	Mw = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[279])))
	bN = Fn4601(m, eJ+756016, h4, Mt, h4, Mu, Mv, Mw)
	a = m.M
	if bN == h4 {
		f = b
		g = eI
		h = R
		goto b
	}
	Mx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+76)) = R
	eK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eK {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = eK + 1
	if eK == 1073741823 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = eK
	if eK != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ah:
	tg = 0
	th = m.G1
	My = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[1])))
	Mz = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[278])))
	MA = m.Env.PyDict_SetItem(m, My, Mz, bN)
	a = m.M
	if !(tg <= MA) {
		p = b
		q = 1004
		r = 0
		s = tg
		t = bN
		goto f
	}
	ti = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ti {
		goto cP
	}
	tj = ti + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = tj
	if tj != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
cP:
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai == 0 {
		d = k
		c = b
		e = 1075
		goto a
	}
	gs = 1075
	tk = m.G1
	MB = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[171])))
	MC = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[172])))
	MD = m.Env.PyDict_SetItem(m, ai, MB, MC)
	a = m.M
	if MD < 0 {
		i = gs
		j = ai
		goto c
	}
	tl = m.G1
	ME = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[270])))
	MF = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[280])))
	MG = m.Env.PyDict_SetItem(m, ai, ME, MF)
	a = m.M
	if MG < 0 {
		i = gs
		j = ai
		goto c
	}
	tm = m.G1
	MH = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[142])))
	MI = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[281])))
	MJ = m.Env.PyDict_SetItem(m, ai, MH, MI)
	a = m.M
	if MJ < 0 {
		i = gs
		j = ai
		goto c
	}
	eL = m.G1
	h5 = 0
	MK = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[282])))
	ML = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[145])))
	MM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[1])))
	MN = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[283])))
	bO = Fn4601(m, eL+756032, h5, MK, h5, ML, MM, MN)
	a = m.M
	if bO == h5 {
		i = gs
		j = ai
		goto c
	}
	MO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+76)) = ai
	eM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eM {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = eM + 1
	if eM == 1073741823 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = eM
	if eM != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ai:
	tn = m.G1
	MP = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[1])))
	MQ = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[282])))
	MR = m.Env.PyDict_SetItem(m, MP, MQ, bO)
	a = m.M
	if !(0 <= MR) {
		f = b
		g = 1075
		h = bO
		goto b
	}
	to = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < to {
		goto cQ
	}
	tp = to + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = tp
	if tp != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
cQ:
	aL = m.Env.PyDict_New(m)
	a = m.M
	if aL == 0 {
		d = k
		c = b
		e = 1107
		goto a
	}
	h6 = 1107
	tq = m.G1
	MS = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[147])))
	MT = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[148])))
	MU = m.Env.PyDict_SetItem(m, aL, MS, MT)
	a = m.M
	if MU < 0 {
		f = b
		g = h6
		h = aL
		goto b
	}
	tr = m.G1
	MV = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[142])))
	MW = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[284])))
	MX = m.Env.PyDict_SetItem(m, aL, MV, MW)
	a = m.M
	if MX < 0 {
		f = b
		g = h6
		h = aL
		goto b
	}
	eN = m.G1
	h7 = 0
	MY = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[285])))
	MZ = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[145])))
	M0 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[1])))
	M1 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[286])))
	bP = Fn4601(m, eN+756048, h7, MY, h7, MZ, M0, M1)
	a = m.M
	if bP == h7 {
		f = b
		g = h6
		h = aL
		goto b
	}
	M2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+76)) = aL
	eO = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eO {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = eO + 1
	if eO == 1073741823 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = eO
	if eO != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aj:
	ts = 0
	tt = m.G1
	M3 = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[1])))
	M4 = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[285])))
	M5 = m.Env.PyDict_SetItem(m, M3, M4, bP)
	a = m.M
	if !(ts <= M5) {
		p = b
		q = 1107
		r = 0
		s = ts
		t = bP
		goto f
	}
	tu = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < tu {
		goto cR
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = tv
	if tv != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
cR:
	aM = m.Env.PyDict_New(m)
	a = m.M
	if aM == 0 {
		d = k
		c = b
		e = 1123
		goto a
	}
	h8 = 1123
	tw = m.G1
	M6 = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[147])))
	M7 = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[148])))
	M8 = m.Env.PyDict_SetItem(m, aM, M6, M7)
	a = m.M
	if M8 < 0 {
		i = h8
		j = aM
		goto c
	}
	tx = m.G1
	M9 = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[142])))
	Na = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[148])))
	Nb = m.Env.PyDict_SetItem(m, aM, M9, Na)
	a = m.M
	if Nb < 0 {
		i = h8
		j = aM
		goto c
	}
	eP = m.G1
	h9 = 0
	Nc = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[287])))
	Nd = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[145])))
	Ne = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[1])))
	Nf = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[288])))
	bQ = Fn4601(m, eP+756064, h9, Nc, h9, Nd, Ne, Nf)
	a = m.M
	if bQ == h9 {
		i = h8
		j = aM
		goto c
	}
	Ng = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+76)) = aM
	eQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eQ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = eQ + 1
	if eQ == 1073741823 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = eQ
	if eQ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ak:
	ty = m.G1
	Nh = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[1])))
	Ni = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[287])))
	Nj = m.Env.PyDict_SetItem(m, Nh, Ni, bQ)
	a = m.M
	if !(0 <= Nj) {
		f = b
		g = 1123
		h = bQ
		goto b
	}
	tz = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < tz {
		goto cS
	}
	tA = tz + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = tA
	if tA != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
cS:
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		d = k
		c = b
		e = 1143
		goto a
	}
	gt = 1143
	tB = m.G1
	Nk = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[224])))
	Nl = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[148])))
	Nm = m.Env.PyDict_SetItem(m, aj, Nk, Nl)
	a = m.M
	if Nm < 0 {
		f = b
		g = gt
		h = aj
		goto b
	}
	tC = m.G1
	Nn = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[276])))
	No = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[277])))
	Np = m.Env.PyDict_SetItem(m, aj, Nn, No)
	a = m.M
	if Np < 0 {
		f = b
		g = gt
		h = aj
		goto b
	}
	tD = m.G1
	Nq = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[142])))
	Nr = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[148])))
	Ns = m.Env.PyDict_SetItem(m, aj, Nq, Nr)
	a = m.M
	if Ns < 0 {
		f = b
		g = gt
		h = aj
		goto b
	}
	eR = m.G1
	ia = 0
	Nt = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[289])))
	Nu = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[145])))
	Nv = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[1])))
	Nw = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[290])))
	bR = Fn4601(m, eR+756080, ia, Nt, ia, Nu, Nv, Nw)
	a = m.M
	if bR == ia {
		f = b
		g = gt
		h = aj
		goto b
	}
	Nx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+76)) = aj
	eS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eS {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = eS + 1
	if eS == 1073741823 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = eS
	if eS != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
al:
	tE = 0
	tF = m.G1
	Ny = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[1])))
	Nz = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[289])))
	NA = m.Env.PyDict_SetItem(m, Ny, Nz, bR)
	a = m.M
	if !(tE <= NA) {
		p = b
		q = 1143
		r = 0
		s = tE
		t = bR
		goto f
	}
	tG = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < tG {
		goto cT
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = tH
	if tH != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
cT:
	aN = m.Env.PyDict_New(m)
	a = m.M
	if aN == 0 {
		d = k
		c = b
		e = 1167
		goto a
	}
	ib = 1167
	tI = m.G1
	NB = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[168])))
	NC = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[59])))
	ND = m.Env.PyDict_SetItem(m, aN, NB, NC)
	a = m.M
	if ND < 0 {
		i = ib
		j = aN
		goto c
	}
	tJ = m.G1
	NE = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[142])))
	NF = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[284])))
	NG = m.Env.PyDict_SetItem(m, aN, NE, NF)
	a = m.M
	if NG < 0 {
		i = ib
		j = aN
		goto c
	}
	eT = m.G1
	ic = 0
	NH = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[291])))
	NI = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[145])))
	NJ = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[1])))
	NK = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[292])))
	bS = Fn4601(m, eT+756096, ic, NH, ic, NI, NJ, NK)
	a = m.M
	if bS == ic {
		i = ib
		j = aN
		goto c
	}
	NL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bS)+76)) = aN
	eU = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eU {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = eU + 1
	if eU == 1073741823 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = eU
	if eU != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
am:
	tK = m.G1
	NM = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[1])))
	NN = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[291])))
	NO = m.Env.PyDict_SetItem(m, NM, NN, bS)
	a = m.M
	if !(0 <= NO) {
		f = b
		g = 1167
		h = bS
		goto b
	}
	tL = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < tL {
		goto cU
	}
	tM = tL + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = tM
	if tM != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
cU:
	aO = m.Env.PyDict_New(m)
	a = m.M
	if aO == 0 {
		d = k
		c = b
		e = 1180
		goto a
	}
	id = 1180
	tN = m.G1
	NP = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[168])))
	NQ = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[59])))
	NR = m.Env.PyDict_SetItem(m, aO, NP, NQ)
	a = m.M
	if NR < 0 {
		f = b
		g = id
		h = aO
		goto b
	}
	tO = m.G1
	NS = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[142])))
	NT = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[165])))
	NU = m.Env.PyDict_SetItem(m, aO, NS, NT)
	a = m.M
	if NU < 0 {
		f = b
		g = id
		h = aO
		goto b
	}
	eV = m.G1
	ie = 0
	NV = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[293])))
	NW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[145])))
	NX = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[1])))
	NY = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[294])))
	bT = Fn4601(m, eV+756112, ie, NV, ie, NW, NX, NY)
	a = m.M
	if bT == ie {
		f = b
		g = id
		h = aO
		goto b
	}
	NZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+76)) = aO
	eW = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eW {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = eW + 1
	if eW == 1073741823 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = eW
	if eW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
an:
	tP = 0
	tQ = m.G1
	N0 = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[1])))
	N1 = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[293])))
	N2 = m.Env.PyDict_SetItem(m, N0, N1, bT)
	a = m.M
	if !(tP <= N2) {
		p = b
		q = 1180
		r = 0
		s = tP
		t = bT
		goto f
	}
	tR = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < tR {
		goto cV
	}
	tS = tR + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = tS
	if tS != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
cV:
	aP = m.Env.PyDict_New(m)
	a = m.M
	if aP == 0 {
		d = k
		c = b
		e = 1185
		goto a
	}
	ig = 1185
	tT = m.G1
	N3 = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[171])))
	N4 = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[162])))
	N5 = m.Env.PyDict_SetItem(m, aP, N3, N4)
	a = m.M
	if N5 < 0 {
		i = ig
		j = aP
		goto c
	}
	tU = m.G1
	N6 = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[142])))
	N7 = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[210])))
	N8 = m.Env.PyDict_SetItem(m, aP, N6, N7)
	a = m.M
	if N8 < 0 {
		i = ig
		j = aP
		goto c
	}
	eX = m.G1
	ih = 0
	N9 = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[295])))
	Oa = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[145])))
	Ob = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[1])))
	Oc = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[296])))
	bU = Fn4601(m, eX+756128, ih, N9, ih, Oa, Ob, Oc)
	a = m.M
	if bU == ih {
		i = ig
		j = aP
		goto c
	}
	Od = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bU)+76)) = aP
	eY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eY {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = eY + 1
	if eY == 1073741823 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = eY
	if eY != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ao:
	tV = m.G1
	Oe = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[1])))
	Of = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[295])))
	Og = m.Env.PyDict_SetItem(m, Oe, Of, bU)
	a = m.M
	if !(0 <= Og) {
		f = b
		g = 1185
		h = bU
		goto b
	}
	tW = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < tW {
		goto cW
	}
	tX = tW + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = tX
	if tX != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
cW:
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak == 0 {
		d = k
		c = b
		e = 1216
		goto a
	}
	gu = 1216
	tY = m.G1
	Oh = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[297])))
	Oi = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[162])))
	Oj = m.Env.PyDict_SetItem(m, ak, Oh, Oi)
	a = m.M
	if Oj < 0 {
		f = b
		g = gu
		h = ak
		goto b
	}
	tZ = m.G1
	Ok = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[298])))
	Ol = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[120])))
	Om = m.Env.PyDict_SetItem(m, ak, Ok, Ol)
	a = m.M
	if Om < 0 {
		f = b
		g = gu
		h = ak
		goto b
	}
	t0 = m.G1
	On = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[142])))
	Oo = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[299])))
	Op = m.Env.PyDict_SetItem(m, ak, On, Oo)
	a = m.M
	if Op < 0 {
		f = b
		g = gu
		h = ak
		goto b
	}
	eZ = m.G1
	ii = 0
	Oq = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[300])))
	Or = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[145])))
	Os = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[1])))
	Ot = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[301])))
	bV = Fn4601(m, eZ+756144, ii, Oq, ii, Or, Os, Ot)
	a = m.M
	if bV == ii {
		f = b
		g = gu
		h = ak
		goto b
	}
	Ou = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV)+76)) = ak
	e0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < e0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = e0 + 1
	if e0 == 1073741823 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = e0
	if e0 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ap:
	t1 = 0
	t2 = m.G1
	Ov = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[1])))
	Ow = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[300])))
	Ox = m.Env.PyDict_SetItem(m, Ov, Ow, bV)
	a = m.M
	if !(t1 <= Ox) {
		p = b
		q = 1216
		r = 0
		s = t1
		t = bV
		goto f
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < t3 {
		goto cX
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = t4
	if t4 != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
cX:
	aQ = m.Env.PyDict_New(m)
	a = m.M
	if aQ == 0 {
		d = k
		c = b
		e = 1234
		goto a
	}
	ij = 1234
	t5 = m.G1
	Oy = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[302])))
	Oz = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[123])))
	OA = m.Env.PyDict_SetItem(m, aQ, Oy, Oz)
	a = m.M
	if OA < 0 {
		i = ij
		j = aQ
		goto c
	}
	t6 = m.G1
	OB = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[142])))
	OC = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[303])))
	OD = m.Env.PyDict_SetItem(m, aQ, OB, OC)
	a = m.M
	if OD < 0 {
		i = ij
		j = aQ
		goto c
	}
	e1 = m.G1
	OE = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[304])))
	t7 = 0
	OF = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[145])))
	OG = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[1])))
	OH = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[305])))
	bW = Fn4601(m, e1+756160, 8, OE, t7, OF, OG, OH)
	a = m.M
	if bW == t7 {
		i = ij
		j = aQ
		goto c
	}
	OI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bW)+76)) = aQ
	e2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < e2 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e2 + 1
	if e2 == 1073741823 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e2
	if e2 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aq:
	t8 = m.G1
	OJ = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[1])))
	OK = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[304])))
	OL = m.Env.PyDict_SetItem(m, OJ, OK, bW)
	a = m.M
	if !(0 <= OL) {
		f = b
		g = 1234
		h = bW
		goto b
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < t9 {
		goto cY
	}
	ua = t9 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = ua
	if ua != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
cY:
	al = m.Env.PyDict_New(m)
	a = m.M
	if al == 0 {
		d = k
		c = b
		e = 1243
		goto a
	}
	gv = 1243
	ub = m.G1
	OM = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[297])))
	ON = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[162])))
	OO = m.Env.PyDict_SetItem(m, al, OM, ON)
	a = m.M
	if OO < 0 {
		f = b
		g = gv
		h = al
		goto b
	}
	uc = m.G1
	OP = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[298])))
	OQ = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[120])))
	OR = m.Env.PyDict_SetItem(m, al, OP, OQ)
	a = m.M
	if OR < 0 {
		f = b
		g = gv
		h = al
		goto b
	}
	ud = m.G1
	OS = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[142])))
	OT = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[306])))
	OU = m.Env.PyDict_SetItem(m, al, OS, OT)
	a = m.M
	if OU < 0 {
		f = b
		g = gv
		h = al
		goto b
	}
	e3 = m.G1
	OV = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[307])))
	ue = 0
	OW = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[145])))
	OX = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[1])))
	OY = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[308])))
	bX = Fn4601(m, e3+756176, 8, OV, ue, OW, OX, OY)
	a = m.M
	if bX == ue {
		f = b
		g = gv
		h = al
		goto b
	}
	OZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bX)+76)) = al
	e4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e4 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = e4 + 1
	if e4 == 1073741823 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = e4
	if e4 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ar:
	uf = 0
	ug = m.G1
	O0 = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[1])))
	O1 = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[307])))
	O2 = m.Env.PyDict_SetItem(m, O0, O1, bX)
	a = m.M
	if !(uf <= O2) {
		p = b
		q = 1243
		r = 0
		s = uf
		t = bX
		goto f
	}
	uh = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < uh {
		goto cZ
	}
	ui = uh + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ui
	if ui != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
cZ:
	am = m.Env.PyDict_New(m)
	a = m.M
	if am == 0 {
		d = k
		c = b
		e = 1267
		goto a
	}
	gw = 1267
	uj = m.G1
	O3 = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[276])))
	O4 = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[277])))
	O5 = m.Env.PyDict_SetItem(m, am, O3, O4)
	a = m.M
	if O5 < 0 {
		i = gw
		j = am
		goto c
	}
	uk = m.G1
	O6 = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[298])))
	O7 = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[120])))
	O8 = m.Env.PyDict_SetItem(m, am, O6, O7)
	a = m.M
	if O8 < 0 {
		i = gw
		j = am
		goto c
	}
	ul = m.G1
	O9 = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[142])))
	Pa = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[210])))
	Pb = m.Env.PyDict_SetItem(m, am, O9, Pa)
	a = m.M
	if Pb < 0 {
		i = gw
		j = am
		goto c
	}
	e5 = m.G1
	ik = 0
	Pc = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[309])))
	Pd = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[145])))
	Pe = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[1])))
	Pf = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[310])))
	bY = Fn4601(m, e5+756192, ik, Pc, ik, Pd, Pe, Pf)
	a = m.M
	if bY == ik {
		i = gw
		j = am
		goto c
	}
	Pg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bY)+76)) = am
	e6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e6 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = e6 + 1
	if e6 == 1073741823 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = e6
	if e6 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
as:
	um = m.G1
	Ph = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[1])))
	Pi = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[309])))
	Pj = m.Env.PyDict_SetItem(m, Ph, Pi, bY)
	a = m.M
	if !(0 <= Pj) {
		f = b
		g = 1267
		h = bY
		goto b
	}
	un = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < un {
		goto c0
	}
	uo = un + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = uo
	if uo != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
c0:
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		d = k
		c = b
		e = 1283
		goto a
	}
	e7 = 1283
	up = m.G1
	Pk = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[168])))
	Pl = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[59])))
	Pm = m.Env.PyDict_SetItem(m, S, Pk, Pl)
	a = m.M
	if Pm < 0 {
		f = b
		g = e7
		h = S
		goto b
	}
	uq = m.G1
	Pn = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[311])))
	Po = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[284])))
	Pp = m.Env.PyDict_SetItem(m, S, Pn, Po)
	a = m.M
	if Pp < 0 {
		f = b
		g = e7
		h = S
		goto b
	}
	ur = m.G1
	Pq = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[298])))
	Pr = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[120])))
	Ps = m.Env.PyDict_SetItem(m, S, Pq, Pr)
	a = m.M
	if Ps < 0 {
		f = b
		g = e7
		h = S
		goto b
	}
	us = m.G1
	Pt = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[142])))
	Pu = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[148])))
	Pv = m.Env.PyDict_SetItem(m, S, Pt, Pu)
	a = m.M
	if Pv < 0 {
		f = b
		g = e7
		h = S
		goto b
	}
	e8 = m.G1
	Pw = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[312])))
	ut = 0
	Px = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[145])))
	Py = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[1])))
	Pz = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[313])))
	bZ = Fn4601(m, e8+756208, 8, Pw, ut, Px, Py, Pz)
	a = m.M
	if bZ == ut {
		f = b
		g = e7
		h = S
		goto b
	}
	PA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+76)) = S
	e9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e9 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = e9 + 1
	if e9 == 1073741823 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = e9
	if e9 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
at:
	uu = 0
	uv = m.G1
	PB = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[1])))
	PC = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[312])))
	PD = m.Env.PyDict_SetItem(m, PB, PC, bZ)
	a = m.M
	if !(uu <= PD) {
		p = b
		q = 1283
		r = 0
		s = uu
		t = bZ
		goto f
	}
	uw = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < uw {
		goto c1
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ux
	if ux != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
c1:
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		d = k
		c = b
		e = 1300
		goto a
	}
	fa = 1300
	uy = m.G1
	PE = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[297])))
	PF = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[162])))
	PG = m.Env.PyDict_SetItem(m, T, PE, PF)
	a = m.M
	if PG < 0 {
		i = fa
		j = T
		goto c
	}
	uz = m.G1
	PH = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[298])))
	PI = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[148])))
	PJ = m.Env.PyDict_SetItem(m, T, PH, PI)
	a = m.M
	if PJ < 0 {
		i = fa
		j = T
		goto c
	}
	uA = m.G1
	PK = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[251])))
	PL = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[210])))
	PM = m.Env.PyDict_SetItem(m, T, PK, PL)
	a = m.M
	if PM < 0 {
		i = fa
		j = T
		goto c
	}
	uB = m.G1
	PN = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[142])))
	PO = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[314])))
	PP = m.Env.PyDict_SetItem(m, T, PN, PO)
	a = m.M
	if PP < 0 {
		i = fa
		j = T
		goto c
	}
	fb = m.G1
	PQ = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[315])))
	uC = 0
	PR = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[145])))
	PS = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[1])))
	PT = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[316])))
	b0 = Fn4601(m, fb+756224, 8, PQ, uC, PR, PS, PT)
	a = m.M
	if b0 == uC {
		i = fa
		j = T
		goto c
	}
	PU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+76)) = T
	fc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fc {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = fc + 1
	if fc == 1073741823 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = fc
	if fc != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
au:
	uD = m.G1
	PV = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[1])))
	PW = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[315])))
	PX = m.Env.PyDict_SetItem(m, PV, PW, b0)
	a = m.M
	if !(0 <= PX) {
		f = b
		g = 1300
		h = b0
		goto b
	}
	uE = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < uE {
		goto c2
	}
	uF = uE + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = uF
	if uF != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
c2:
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		d = k
		c = b
		e = 1376
		goto a
	}
	fd = 1376
	uG = m.G1
	PY = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[276])))
	PZ = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[277])))
	P0 = m.Env.PyDict_SetItem(m, U, PY, PZ)
	a = m.M
	if P0 < 0 {
		f = b
		g = fd
		h = U
		goto b
	}
	uH = m.G1
	P1 = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[317])))
	P2 = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[114])))
	P3 = m.Env.PyDict_SetItem(m, U, P1, P2)
	a = m.M
	if P3 < 0 {
		f = b
		g = fd
		h = U
		goto b
	}
	uI = m.G1
	P4 = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[318])))
	P5 = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[108])))
	P6 = m.Env.PyDict_SetItem(m, U, P4, P5)
	a = m.M
	if P6 < 0 {
		f = b
		g = fd
		h = U
		goto b
	}
	uJ = m.G1
	P7 = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[142])))
	P8 = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[185])))
	P9 = m.Env.PyDict_SetItem(m, U, P7, P8)
	a = m.M
	if P9 < 0 {
		f = b
		g = fd
		h = U
		goto b
	}
	fe = m.G1
	il = 0
	Qa = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[319])))
	Qb = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[145])))
	Qc = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[1])))
	Qd = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[320])))
	b1 = Fn4601(m, fe+756240, il, Qa, il, Qb, Qc, Qd)
	a = m.M
	if b1 == il {
		f = b
		g = fd
		h = U
		goto b
	}
	Qe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b1)+76)) = U
	ff = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ff {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ff + 1
	if ff == 1073741823 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ff
	if ff != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
av:
	uK = 0
	uL = m.G1
	Qf = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[1])))
	Qg = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[319])))
	Qh = m.Env.PyDict_SetItem(m, Qf, Qg, b1)
	a = m.M
	if !(uK <= Qh) {
		p = b
		q = 1376
		r = 0
		s = uK
		t = b1
		goto f
	}
	uM = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < uM {
		goto c3
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = uN
	if uN != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
c3:
	an = m.Env.PyDict_New(m)
	a = m.M
	if an == 0 {
		d = k
		c = b
		e = 1420
		goto a
	}
	gx = 1420
	uO = m.G1
	Qi = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[321])))
	Qj = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[162])))
	Qk = m.Env.PyDict_SetItem(m, an, Qi, Qj)
	a = m.M
	if Qk < 0 {
		i = gx
		j = an
		goto c
	}
	uP = m.G1
	Ql = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[322])))
	Qm = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[185])))
	Qn = m.Env.PyDict_SetItem(m, an, Ql, Qm)
	a = m.M
	if Qn < 0 {
		i = gx
		j = an
		goto c
	}
	uQ = m.G1
	Qo = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[142])))
	Qp = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[143])))
	Qq = m.Env.PyDict_SetItem(m, an, Qo, Qp)
	a = m.M
	if Qq < 0 {
		i = gx
		j = an
		goto c
	}
	fg = m.G1
	im = 0
	Qr = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[323])))
	Qs = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[145])))
	Qt = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[1])))
	Qu = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[324])))
	b2 = Fn4601(m, fg+756256, im, Qr, im, Qs, Qt, Qu)
	a = m.M
	if b2 == im {
		i = gx
		j = an
		goto c
	}
	Qv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b2)+76)) = an
	fh = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fh {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = fh + 1
	if fh == 1073741823 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = fh
	if fh != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aw:
	uR = m.G1
	Qw = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[1])))
	Qx = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[323])))
	Qy = m.Env.PyDict_SetItem(m, Qw, Qx, b2)
	a = m.M
	if !(0 <= Qy) {
		f = b
		g = 1420
		h = b2
		goto b
	}
	uS = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < uS {
		goto c4
	}
	uT = uS + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = uT
	if uT != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
c4:
	V = m.Env.PyDict_New(m)
	a = m.M
	if V == 0 {
		d = k
		c = b
		e = 1480
		goto a
	}
	fi = 1480
	uU = m.G1
	Qz = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[321])))
	QA = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[162])))
	QB = m.Env.PyDict_SetItem(m, V, Qz, QA)
	a = m.M
	if QB < 0 {
		f = b
		g = fi
		h = V
		goto b
	}
	uV = m.G1
	QC = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[199])))
	QD = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[158])))
	QE = m.Env.PyDict_SetItem(m, V, QC, QD)
	a = m.M
	if QE < 0 {
		f = b
		g = fi
		h = V
		goto b
	}
	uW = m.G1
	QF = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[251])))
	QG = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[210])))
	QH = m.Env.PyDict_SetItem(m, V, QF, QG)
	a = m.M
	if QH < 0 {
		f = b
		g = fi
		h = V
		goto b
	}
	uX = m.G1
	QI = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[142])))
	QJ = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[222])))
	QK = m.Env.PyDict_SetItem(m, V, QI, QJ)
	a = m.M
	if QK < 0 {
		f = b
		g = fi
		h = V
		goto b
	}
	fj = m.G1
	in = 0
	QL = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[325])))
	QM = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[145])))
	QN = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[1])))
	QO = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[326])))
	b3 = Fn4601(m, fj+756272, in, QL, in, QM, QN, QO)
	a = m.M
	if b3 == in {
		f = b
		g = fi
		h = V
		goto b
	}
	QP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3)+76)) = V
	fk = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fk {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = fk + 1
	if fk == 1073741823 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = fk
	if fk != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ax:
	uY = 0
	uZ = m.G1
	QQ = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[1])))
	QR = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[325])))
	QS = m.Env.PyDict_SetItem(m, QQ, QR, b3)
	a = m.M
	if !(uY <= QS) {
		p = b
		q = 1480
		r = 0
		s = uY
		t = b3
		goto f
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < u0 {
		goto c5
	}
	u1 = u0 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = u1
	if u1 != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
c5:
	a8 = m.Env.PyDict_New(m)
	a = m.M
	if a8 == 0 {
		d = k
		c = b
		e = 1572
		goto a
	}
	u2 = m.G1
	QT = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[168])))
	QU = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[59])))
	QV = m.Env.PyDict_SetItem(m, a8, QT, QU)
	a = m.M
	if QV < 0 {
		goto G
	}
	u3 = m.G1
	QW = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[142])))
	QX = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[158])))
	QY = m.Env.PyDict_SetItem(m, a8, QW, QX)
	a = m.M
	if QY < 0 {
		goto G
	}
	fl = m.G1
	io = 0
	QZ = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[327])))
	Q0 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[145])))
	Q1 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[1])))
	Q2 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[328])))
	b4 = Fn4601(m, fl+756288, io, QZ, io, Q0, Q1, Q2)
	a = m.M
	if b4 == io {
		goto G
	}
	Q3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b4)+76)) = a8
	fm = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fm {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = fm + 1
	if fm == 1073741823 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = fm
	if fm != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
ay:
	u4 = m.G1
	Q4 = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[1])))
	Q5 = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[327])))
	Q6 = m.Env.PyDict_SetItem(m, Q4, Q5, b4)
	a = m.M
	if !(0 <= Q6) {
		f = b
		g = 1572
		h = b4
		goto b
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < u5 {
		goto c6
	}
	u6 = u5 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = u6
	if u6 != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
c6:
	aR = m.Env.PyDict_New(m)
	a = m.M
	if aR == 0 {
		d = k
		c = b
		e = 1577
		goto a
	}
	u7 = 1577
	Q7 = m.G1
	Q8 = *(*int32)(unsafe.Add(a, uint32(Q7)+uint32(_consts[329])))
	Q9 = m.G34
	Ra = m.Env.PyDict_SetItem(m, aR, Q8, Q9)
	a = m.M
	if Ra < 0 {
		f = b
		g = u7
		h = aR
		goto b
	}
	aS = m.Env.PyDict_New(m)
	a = m.M
	if aS == 0 {
		f = b
		g = u7
		h = aR
		goto b
	}
	u8 = m.G1
	Rb = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[168])))
	Rc = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[59])))
	Rd = m.Env.PyDict_SetItem(m, aS, Rb, Rc)
	a = m.M
	if Rd < 0 {
		goto v
	}
	u9 = m.G1
	Re = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[329])))
	Rf = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[210])))
	Rg = m.Env.PyDict_SetItem(m, aS, Re, Rf)
	a = m.M
	if Rg < 0 {
		goto v
	}
	va = m.G1
	Rh = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[142])))
	Ri = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[330])))
	Rj = m.Env.PyDict_SetItem(m, aS, Rh, Ri)
	a = m.M
	if Rj < 0 {
		goto v
	}
	fn = m.G1
	ip = 0
	Rk = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[331])))
	Rl = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[145])))
	Rm = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[1])))
	Rn = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[332])))
	a9 = Fn4601(m, fn+756304, ip, Rk, ip, Rl, Rm, Rn)
	a = m.M
	if a9 == ip {
		goto v
	}
	Ro = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+68)) = aR
	vb = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < vb {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = vb + 1
d6:
	*(*int32)(unsafe.Add(a, uint32(a9)+76)) = aS
	vc = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < vc {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = vc + 1
d7:
	vd = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < vd {
		goto c7
	}
	ve = vd + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ve
	if ve != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
c7:
	vf = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < vf {
		goto c8
	}
	vg = vf + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = vg
	if vg != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
c8:
	vh = m.G1
	Rp = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[1])))
	Rq = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[331])))
	Rr = m.Env.PyDict_SetItem(m, Rp, Rq, a9)
	a = m.M
	if !(0 <= Rr) {
		aT = b
		aU = 1577
		aV = 0
		aW = a9
		goto o
	}
	vi = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < vi {
		goto c9
	}
	vj = vi + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = vj
	if vj != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
c9:
	dz = m.Env.PyDict_New(m)
	a = m.M
	if dz == 0 {
		goto d
	}
	vk = m.G1
	Rs = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[1])))
	Rt = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[333])))
	Ru = m.Env.PyDict_SetItem(m, Rs, Rt, dz)
	a = m.M
	if !(0 <= Ru) {
		aT = b
		aU = 1
		aV = 0
		aW = dz
		goto o
	}
	vl = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < vl {
		bi = b
		goto m
	}
	vm = vl + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = vm
	if vm != 0 {
		bi = b
		goto m
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	bi = b
	goto m
de:
	RC = m.Env.PyErr_Occurred(m)
	a = m.M
	if RC != 0 {
		bi = c
		goto m
	}
	RD = m.G1
	RE = m.G3
	RF = *(*int32)(unsafe.Add(a, uint32(RE)))
	m.Env.PyErr_SetString(m, RF, RD+19984)
	a = m.M
	bi = c
	goto m
dg:
	v7 = 0
	goto dh
}
func Fn4918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, k, l, o, A, B, d, h, C, D, E, i, p int32
	var c, F, G, q, H, I, f, r, j, J, K, L, s, t, u, e int32
	var v, w, x, g int32
	var N int64
	_, _ = E, L
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	if l3 == n {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 89493
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 99017
	J = m.G26
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = m.Env.PyErr_Format(m, K, j+98397, b)
	a = m.M
a:
	x = m.G1
	Fn4607(m, x+89416, 350, x+1913)
	a = m.M
	g = 0
b:
	m.G0 = b + 80
	return g
d:
	if c == 0 {
		g = e
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		g = e
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		g = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = e
	goto b
i:
	u = m.G1
	Fn4607(m, u+89416, 350, u+1913)
	a = m.M
	e = 0
	goto d
j:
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
c:
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[335])))
	q = m.Env.PyObject_HasAttrWithError(m, c, G)
	a = m.M
	if q == -1 {
		goto i
	}
	H = m.G34
	I = m.G33
	if q != 0 {
		goto k
	}
	f = H
l:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		e = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = r + 1
	e = f
	goto d
e:
	if l2 != 1 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		c = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
	c = i
	goto c
f:
	A = m.G1
	B = Fn4873(m, l3, l1+l2<<2, b+64, b+76, l2, k, A+89493)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < 0 {
		goto j
	}
	if l2 != 0 {
		c = d
		goto c
	}
	if d != 0 {
		c = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 89493
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 99017
	C = m.G26
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, h+98397, b+32)
	a = m.M
	goto a
g:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < o {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = o + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto f
k:
	f = I
	goto l
}
func Fn7632(m *base.Module, l0 int32) int32 {
	a := m.M
	var xI, c, xJ, hP, xK, xL, xM, hQ, hR, eL, ge, hS, hT, hU, hV, hW int32
	var hX, gf, xN, xO, xP, xQ, gg, gh, hY, xR, hZ, gi, xS, h0, xT, h1 int32
	var h2, h3, h4, h5, h6, h7, gj, J, c5, h8, h9, gk, xU, xV, cG, eM int32
	var b7, xW, xX, ia, ib, xY, ic, id, gl, c6, xZ, x0, gm, eN, gn, gp int32
	var eO, eP, gq, gr, eQ, gs, x1, x2, ie, ig, eR, x3, eS, ih, ii, x4 int32
	var ij, ik, gt, eT, il, x5, im, in, gu, gv, io, ip, iq, ir, is, gw int32
	var it, iu, x6, x7, x8, iv, x9, iw, ya, c7, gx, yb, yc, ix, iy, iz int32
	var iA, yd, ye, iB, c8, iC, iD, iE, iF, yf, yg, iG, yh, yi, gy, yj int32
	var iH, yk, yl, ym, gz, yn, yo, yp, yq, gA, yr, ys, iI, yt, yu, yv int32
	var yw, yx, yy, yz, yA, yB, yC, yD, ao, yE, yF, iJ, cH, iK, iL, yG int32
	var yH, yI, iM, iN, gB, yJ, yK, cI, iO, yL, yM, yN, iP, iQ, gC, yO int32
	var yP, cJ, iR, yQ, yR, yS, iS, iT, gD, yT, yU, cK, iU, yV, yW, yX int32
	var iV, iW, gE, yY, yZ, cL, iX, y0, y1, y2, iY, iZ, gF, y3, y4, cM int32
	var i0, y5, y6, y7, i1, i2, y8, gG, b8, y9, i3, gH, i4, za, zb, zc int32
	var i5, i6, zd, ze, aY, zf, i7, zg, i8, zh, zi, aH, i9, ja, zj, jb int32
	var zk, jc, zl, zm, b9, jd, je, gI, jf, zn, zo, zp, jg, jh, zq, zr int32
	var aZ, zs, ji, zt, jj, zu, zv, aI, jk, jl, zw, jm, zx, jn, zy, zz int32
	var ca, jo, jp, jq, jr, zA, zB, zC, js, jt, zD, zE, a0, zF, ju, zG int32
	var jv, zH, zI, cb, jw, jx, jy, gJ, jz, zJ, cc, jA, cN, jB, jC, jD int32
	var jE, jF, gK, c9, zK, zL, zM, zN, cO, zO, cP, jG, jH, jI, jJ, jK int32
	var jL, zP, zQ, zR, jM, jN, zS, zT, a1, zU, jO, zV, jP, zW, zX, ap int32
	var jQ, jR, da, eU, zY, zZ, a2, z0, jS, z1, jT, z2, z3, a3, jU, jV int32
	var z4, z5, a4, jW, z6, jX, z7, jY, z8, z9, cd, jZ, j0, j1, j2, db int32
	var j3, j4, j5, j6, j7, Aa, Ab, cQ, j8, j9, ka, kb, kc, kd, Ac, Ad int32
	var Ae, ke, kf, dc, kg, Af, Ag, Ah, Ai, a5, Aj, Ak, gL, kh, ki, kj int32
	var Al, Am, An, kk, kl, gM, dd, Ao, Ap, Aq, Ar, ce, As, km, At, Au int32
	var Av, kn, ko, Aw, Ax, a6, Ay, kp, Az, kq, AA, AB, aq, kr, ks, eV int32
	var AC, AD, a7, AE, kt, AF, ku, AG, AH, aJ, kv, kw, AI, AJ, a8, AK int32
	var kx, AL, ky, AM, AN, cf, kz, kA, kB, kC, kD, de, kE, kF, kG, kH int32
	var AO, AP, a9, kI, kJ, kK, kL, AQ, kM, AR, kN, AS, AT, cg, kO, kP int32
	var kQ, kR, AU, AV, AW, kS, kT, AX, AY, ba, AZ, kU, A0, kV, A1, A2 int32
	var ar, kW, kX, df, eW, A3, A4, bb, A5, kY, A6, kZ, A7, A8, bc, k0 int32
	var k1, A9, Ba, bd, k2, Bb, k3, Bc, k4, Bd, Be, ch, k5, k6, k7, k8 int32
	var dg, k9, la, lb, lc, ld, Bf, Bg, be, le, lf, lg, lh, Bh, li, Bi int32
	var lj, Bj, Bk, ci, lk, ll, gN, lm, Bl, Bm, Bn, ln, lo, Bo, Bp, bf int32
	var Bq, lp, Br, lq, Bs, Bt, cj, lr, ls, D, lt, lu, lv, gO, d, eX int32
	var lw, lx, ly, e, gP, gQ, lz, Bu, Bv, b, lA, lB, Bw, Bx, lC, lD int32
	var By, Bz, lE, lF, lG, BA, BB, lH, lI, gR, lJ, dh, BC, BD, BE, BF int32
	var bg, BG, BH, gS, lK, lL, BI, BJ, BK, lM, lN, eY, gT, di, BL, BM int32
	var BN, BO, ck, BP, cl, lO, lP, BQ, BR, BS, lQ, BT, BU, lR, lS, lT int32
	var lU, eZ, gU, dj, BV, BW, BX, BY, cm, BZ, cn, lV, lW, B0, B1, B2 int32
	var lX, B3, B4, lY, lZ, l1, l2, e0, gV, dk, B5, B6, B7, B8, co, B9 int32
	var cp, l3, l4, Ca, Cb, Cc, l5, Cd, Ce, l6, l7, l8, l9, e1, gW, dl int32
	var Cf, Cg, Ch, Ci, cq, Cj, cr, ma, mb, Ck, Cl, Cm, mc, Cn, Co, md int32
	var me, mf, mg, e2, mh, dm, Cp, Cq, Cr, Cs, bh, Ct, Cu, Cv, Cw, mi int32
	var Cx, Cy, mj, mk, ml, mm, e3, mn, dn, Cz, CA, CB, CC, bi, CD, CE int32
	var CF, CG, mo, CH, CI, mp, mq, mr, ms, e4, mt, do, CJ, CK, CL, CM int32
	var aK, CN, CO, gX, mu, CP, CQ, CR, mv, CS, CT, mw, mx, my, mz, e5 int32
	var gY, dp, CU, CV, CW, CX, cR, CY, mA, CZ, C0, cs, mB, mC, C1, C2 int32
	var C3, mD, C4, C5, mE, mF, mG, mH, e6, gZ, dq, C6, C7, C8, C9, cS int32
	var Da, mI, Db, Dc, ct, mJ, mK, Dd, De, Df, mL, Dg, Dh, mM, mN, mO int32
	var mP, e7, mQ, dr, Di, Dj, Dk, Dl, bj, Dm, Dn, Do, Dp, mR, Dq, Dr int32
	var mS, mT, mU, mV, e8, mW, ds, Ds, Dt, Du, Dv, bk, Dw, Dx, Dy, Dz int32
	var mX, DA, DB, mY, mZ, m0, m1, e9, m2, dt, DC, DD, DE, DF, bl, DG int32
	var DH, DI, DJ, m3, DK, DL, m4, m5, m6, m7, fa, m8, du, DM, DN, DO int32
	var DP, bm, DQ, DR, DS, DT, m9, DU, DV, na, nb, nc, nd, fb, ne, dv int32
	var DW, DX, DY, DZ, bn, D0, D1, D2, D3, nf, D4, D5, ng, nh, ni, nj int32
	var fc, nk, dw, D6, D7, D8, D9, aL, Ea, Eb, g0, nl, Ec, Ed, Ee, nm int32
	var Ef, Eg, nn, no, np, nq, fd, nr, dx, Eh, Ei, Ej, Ek, bo, El, Em int32
	var En, Eo, ns, Ep, Eq, nt, fe, nu, nv, Er, Es, nw, Et, Eu, nx, ny int32
	var aM, Ev, Ew, nz, Ex, Ey, nA, cu, N, Ez, EA, bp, EB, nB, EC, nC int32
	var ED, EE, cv, nD, nE, cT, nF, nG, nH, nI, y, nJ, nK, nL, nM, nN int32
	var EF, EG, nO, nP, ff, nQ, EH, nR, g1, nS, nT, dy, EI, EJ, EK, EL int32
	var g2, nU, nV, EM, EN, EO, fg, nW, g3, nX, nY, nZ, g4, dz, dA, n0 int32
	var n1, O, n2, n3, EP, g5, bq, dB, EQ, ER, n4, n5, n6, n7, n8, as int32
	var ah, ES, ET, EU, n9, EV, EW, oa, ob, oc, od, EX, EY, EZ, oe, E0 int32
	var E1, of, og, oh, oi, fh, oj, dC, E2, E3, E4, E5, br, E6, E7, E8 int32
	var E9, ok, Fa, Fb, ol, cU, om, on, Fc, Fd, oo, Fe, Ff, op, oq, at int32
	var Fg, Fh, or, Fi, Fj, os, bs, au, Fk, Fl, bt, Fm, ot, Fn, ou, Fo int32
	var Fp, cw, ov, ow, cV, ox, oy, oz, oA, E, oB, oC, oD, oE, oF, Fq int32
	var Fr, oG, oH, fi, oI, Fs, oJ, g6, oK, oL, dD, Ft, Fu, Fv, Fw, g7 int32
	var oM, oN, Fx, Fy, Fz, fj, oO, g8, oP, g9, oQ, oR, dE, dF, oS, oT int32
	var P, oU, oV, FA, ha, bu, dG, oW, FB, FC, oX, oY, oZ, o0, o1, ai int32
	var av, FD, FE, FF, o2, FG, FH, o3, o4, o5, o6, FI, FJ, FK, o7, FL int32
	var FM, o8, o9, pa, pb, fk, pc, dH, FN, FO, FP, FQ, bv, FR, FS, FT int32
	var FU, pd, FV, FW, pe, cW, pf, pg, FX, FY, ph, FZ, F0, pi, pj, aw int32
	var F1, F2, pk, F3, F4, pl, bw, ax, F5, F6, bx, F7, pm, F8, pn, F9 int32
	var Ga, cx, po, pp, cX, pq, pr, ps, pt, F, pu, pv, pw, px, py, Gb int32
	var Gc, pz, pA, fl, pB, Gd, pC, hb, pD, pE, dI, Ge, Gf, Gg, Gh, hc int32
	var pF, pG, Gi, Gj, Gk, fm, pH, hd, pI, he, pJ, pK, dJ, dK, pL, pM int32
	var Q, pN, pO, Gl, hf, by, dL, pP, Gm, Gn, pQ, pR, pS, pT, pU, aj int32
	var ay, Go, Gp, Gq, pV, Gr, Gs, pW, pX, pY, pZ, Gt, Gu, Gv, p0, Gw int32
	var Gx, p1, p2, p3, p4, fn, p5, dM, Gy, Gz, GA, GB, bz, GC, GD, GE int32
	var GF, p6, GG, GH, p7, fo, p8, p9, GI, GJ, qa, GK, GL, qb, qc, aN int32
	var GM, GN, qd, GO, GP, qe, cy, R, GQ, GR, bA, GS, qf, GT, qg, GU int32
	var GV, cz, qh, qi, cY, qj, qk, ql, qm, z, qn, qo, qp, qq, qr, GW int32
	var GX, qs, qt, fp, qu, GY, qv, hg, qw, qx, dN, GZ, G4, G5, G8, hh int32
	var qy, qz, G9, Ha, Hb, fq, qA, hi, qB, qC, qD, hj, dO, dP, qE, qF int32
	var S, qG, qH, Hc, hk, bB, dQ, Hd, He, qI, qJ, qK, qL, qM, az, ak int32
	var Hf, Hg, Hh, qN, Hi, Hj, qO, qP, qQ, qR, Hk, Hl, Hm, qS, Hn, Ho int32
	var qT, qU, qV, qW, fr, qX, dR, Hp, Hq, Hr, Hs, bC, Ht, Hu, Hv, Hw int32
	var qY, Hx, Hy, qZ, fs, q0, q1, Hz, HA, q2, HB, HC, q3, q4, aO, K int32
	var HD, HE, bD, HF, q5, HG, q6, HH, HI, bE, q7, q8, q9, HJ, HK, ra int32
	var HL, HM, rb, dS, HN, A, rc, rd, re, rf, rg, rh, ri, HO, HP, rj int32
	var rk, ft, rl, HQ, rm, hl, rn, ro, dT, HR, HS, HT, HU, hm, rp, rq int32
	var HV, HW, HX, fu, rr, hn, rs, rt, ho, ru, dU, dV, rv, rw, T, rx int32
	var ry, HY, hp, bF, dW, rz, HZ, H0, rA, rB, rC, rD, rE, al, aA, H1 int32
	var H2, H3, rF, H4, H5, rG, rH, rI, rJ, H6, H7, H8, rK, H9, Ia, rL int32
	var rM, rN, rO, fv, rP, dX, Ib, Ic, Id, Ie, bG, If, Ig, Ih, Ii, rQ int32
	var Ij, Ik, rR, fw, rS, rT, Il, Im, rU, In, Io, rV, rW, bH, U, Ip int32
	var Iq, cA, fx, fy, fz, rX, Ir, Is, rY, It, Iu, rZ, dY, Iv, B, r0 int32
	var r1, r2, r3, r4, r5, r6, Iw, Ix, r7, r8, fA, r9, Iy, sa, hq, sb int32
	var sc, dZ, Iz, IA, IB, IC, hr, sd, se, ID, IE, IF, fB, sf, hs, sg int32
	var sh, ht, si, d0, d1, sj, sk, V, sl, sm, IG, hu, bI, d2, IH, II int32
	var sn, so, sp, sq, sr, am, aB, IJ, IK, IL, ss, IM, IN, st, su, sv int32
	var sw, IO, IP, IQ, sx, IR, IS, sy, sz, sA, sB, fC, sC, d3, IT, IU int32
	var IV, IW, bJ, IX, IY, IZ, I0, sD, I1, I2, sE, fD, sF, sG, I3, I4 int32
	var sH, I5, I6, sI, sJ, bK, W, I7, I8, bL, I9, sK, Ja, sL, Jb, Jc int32
	var cB, sM, sN, Jd, Je, sO, Jf, Jg, sP, d4, Jh, C, sQ, sR, sS, sT int32
	var sU, sV, sW, sX, Ji, Jj, sY, sZ, fE, s0, Jk, s1, hv, s2, s3, d5 int32
	var Jl, Jm, Jn, Jo, hw, s4, s5, Jp, Jq, Jr, fF, s6, hx, s7, s8, s9 int32
	var hy, d6, d7, ta, tb, X, tc, td, Js, hz, bM, d8, te, Jt, Ju, tf int32
	var tg, th, ti, tj, aC, an, Jv, Jw, Jx, tk, Jy, Jz, tl, tm, tn, to int32
	var JA, JB, JC, tp, JD, JE, tq, tr, ts, tt, fG, tu, d9, JF, JG, JH int32
	var JI, aP, JJ, JK, hA, tv, JL, JM, JN, tw, JO, JP, tx, ty, tz, tA int32
	var fH, tB, ea, JQ, JR, JS, JT, aQ, JU, JV, hB, tC, JW, JX, JY, tD int32
	var JZ, J0, tE, tF, tG, tH, fI, tI, eb, J1, J2, J3, J4, bN, J5, J6 int32
	var J7, J8, tJ, J9, Ka, tK, tL, tM, tN, fJ, tO, ec, Kb, Kc, Kd, Ke int32
	var bO, Kf, Kg, Kh, Ki, tP, Kj, Kk, tQ, tR, tS, tT, fK, tU, ed, Kl int32
	var Km, Kn, Ko, bP, Kp, Kq, Kr, Ks, tV, Kt, Ku, tW, tX, tY, tZ, fL int32
	var fM, ee, Kv, Kw, Kx, Ky, L, Kz, fN, KA, KB, t0, KC, KD, bQ, KE int32
	var t1, KF, t2, KG, KH, hC, t3, t4, KI, KJ, KK, KL, KM, t5, KN, KO int32
	var t6, t7, t8, t9, fO, ua, ef, KP, KQ, KR, KS, bR, KT, KU, KV, KW int32
	var ub, KX, KY, uc, ud, ue, uf, fP, ug, eg, KZ, K0, K1, K2, bS, K3 int32
	var K4, K5, K6, uh, K7, K8, ui, uj, uk, ul, fQ, um, eh, K9, La, Lb int32
	var Lc, bT, Ld, Le, Lf, Lg, un, Lh, Li, uo, up, uq, ur, fR, us, ei int32
	var Lj, Lk, Ll, Lm, aR, Ln, Lo, hD, ut, Lp, Lq, Lr, uu, Ls, Lt, uv int32
	var uw, ux, uy, fS, uz, ej, Lu, Lv, Lw, Lx, bU, Ly, Lz, LA, LB, uA int32
	var LC, LD, uB, uC, uD, uE, fT, uF, ek, LE, LF, LG, LH, bV, LI, LJ int32
	var LK, LL, uG, LM, LN, uH, uI, uJ, uK, fU, uL, el, LO, LP, LQ, LR int32
	var bW, LS, LT, LU, LV, uM, LW, LX, uN, uO, uP, uQ, fV, uR, em, LY int32
	var LZ, L0, L3, bX, L5, L7, Ma, Mb, uS, Mc, Md, uT, uU, uV, uW, fW int32
	var uX, en, Me, Mf, Mg, Mh, bY, Mi, Mj, Mk, Ml, uY, Mm, Mn, uZ, u0 int32
	var u1, u2, fX, u3, eo, Mo, Mp, Mq, Mr, bZ, Ms, Mt, Mu, Mv, u4, Mw int32
	var Mx, u5, u6, u7, u8, fY, u9, ep, My, Mz, MA, MB, b0, MC, MD, ME int32
	var MF, va, MG, MH, vb, vc, vd, ve, fZ, vf, eq, MI, MJ, MK, ML, b1 int32
	var MM, MN, MO, MP, vg, MQ, MR, vh, vi, vj, vk, f0, vl, er, MS, MT int32
	var MU, MV, b2, MW, MX, MY, MZ, vm, M0, M1, vn, vo, vp, vq, vr, f1 int32
	var vs, es, M2, M3, M4, M5, b3, M6, M7, M8, M9, vt, Na, Nb, vu, vv int32
	var vw, vx, vy, f2, vz, et, Nc, Nd, Ne, Nf, b4, Ng, Nh, Ni, Nj, vA int32
	var Nk, Nl, vB, vC, vD, vE, vF, vG, Nm, Nn, cC, vH, No, vI, vJ, Np int32
	var Nq, Nr, vK, vL, vM, vN, vO, vP, vQ, vR, aD, hE, vS, Ns, Nt, Nu int32
	var vT, Nv, Nw, Nx, vU, Ny, Nz, NA, vV, vW, hF, hG, Y, Z, hH, vX int32
	var vY, vZ, v0, v1, NB, v2, v3, NC, ND, NE, v4, v5, v6, v7, NF, v8 int32
	var v9, NG, NH, NI, wa, wb, wc, wd, we, wf, wg, wh, NJ, wi, wj, NK int32
	var NL, NM, wk, wl, wm, wn, wo, wp, wq, wr, ws, wt, NN, wu, wv, NO int32
	var NP, NQ, ww, wx, wy, wz, wA, NR, wB, wC, NS, NT, NU, f3, wD, wE int32
	var wF, wG, wH, NV, wI, wJ, NW, NX, NY, f4, wK, hI, hJ, hK, wL, wM int32
	var wN, wO, wP, NZ, wQ, wR, N0, N1, N2, b5, b6, wS, w, x, t, u int32
	var v, wT, aE, aF, aG, wU, aS, aT, aU, wV, o, p, q, wW, f5, f6 int32
	var f7, f8, cZ, c0, c1, wX, wY, wZ, w0, w1, w2, w3, w4, w5, w6, w7 int32
	var w8, w9, xa, xb, xc, xd, xe, xf, xg, xh, xi, xj, G, H, I, eu int32
	var f, g, h, i, j, k, l, n, xk, xl, aa, ab, ac, ad, ae, af int32
	var ag, xm, xn, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, xo int32
	var xp, eH, cD, eI, eJ, eK, xq, xr, f9, ga, gb, gc, xs, xt, c2, c3 int32
	var c4, aV, aW, aX, xu, xv, cE, cF, xw, xx, xy, N3, N4, N5, hL, hM int32
	var xz, xA, xB, xC, r, s, N6, xD, N7, N8, hN, xE, gd, N9, xF, xG int32
	var Oa, Ob, Oc, Od, Oe, Of, xH, hO int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = xR, zO, Aj, As, BG, BP, BZ, B9, Cj, Ct, CD, CN, CY, Da, Dm, Dw
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = DG, DQ, D0, Ea, El, EL, EO, E6, Fw, Fz, FR, Gh, Gk, GC, G8, Hb
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Ht, HU, HX, If, IC, IF, IX, Jo, Jr, JJ, JU, J5, Kf, Kp, Kz, KT
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = K3, Ld, Ln, Ly, LI, LS, L5, Mi, Ms, MC, MM, MW, M6, Ng, No, NE
	_, _, _, _, _, _ = NI, NM, NQ, NU, NY, N2
	xI = m.G0
	c = xI - 592
	m.G0 = c
	xJ = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[336])))
	if hP == 0 {
		goto dJ
	}
	if hP != l0 {
		goto dK
	}
	hO = 0
I:
	m.G0 = c + 592
	return hO
dJ:
	hQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hQ {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hQ + 1
dL:
	hR = m.G1
	*(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[336]))) = l0
	eL = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[337]))) = eL
	ge = 0
	if eL != 0 {
		goto dM
	}
	r = ge
	s = 1
c:
	N6 = m.G1
	xD = *(*int32)(unsafe.Add(a, uint32(N6)+uint32(_consts[336])))
	if xD == 0 {
		goto dN
	}
	N7 = m.G1
	N8 = *(*int32)(unsafe.Add(a, uint32(N7)+uint32(_consts[337])))
	if r^1|base.B2i32(N8 == 0) != 0 {
		gd = xD
		goto dO
	}
	hN = m.G1
	Fn7660(m, hN+18824, s, hN+1735)
	a = m.M
	xE = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[336])))
	if xE == 0 {
		goto k
	}
	gd = xE
dO:
	N9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(N9)+uint32(_consts[336]))) = 0
	xF = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < xF {
		goto k
	}
	xG = xF + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = xG
	if xG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
k:
	Oe = m.G1
	Of = *(*int32)(unsafe.Add(a, uint32(Oe)+uint32(_consts[336])))
	if Of != 0 {
		goto dP
	}
	xH = -1
dQ:
	hO = xH
	goto I
dK:
	xK = m.G1
	xL = m.G6
	xM = *(*int32)(unsafe.Add(a, uint32(xL)))
	m.Env.PyErr_SetString(m, xM, xK+93243)
	a = m.M
	hO = -1
	goto I
dM:
	hS = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < hS {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = hS + 1
dR:
	hT = m.G1
	hU = m.Env.PyImport_AddModuleRef(m, hT+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[338]))) = hU
	if hU == 0 {
		r = ge
		s = 1
		goto c
	}
	hV = m.G1
	hW = m.Env.PyImport_AddModuleRef(m, hV+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[339]))) = hW
	if hW == 0 {
		r = ge
		s = 1
		goto c
	}
	hX = 0
	gf = m.G1
	xN = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[336])))
	xO = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[338])))
	xP = m.Env.PyObject_SetAttrString(m, xN, gf+79331, xO)
	a = m.M
	if !(hX <= xP) {
		r = hX
		s = 1
		goto c
	}
	xQ = m.G7
	gg = *(*int32)(unsafe.Add(a, uint32(xQ)))
	if gg&-65536 == 51314688 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(c+368))) = int32(uint32(gg) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+372))) = int32(uint32(gg)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = 64424509443
	gh = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = gh + 18829
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = gh + 50919
	hY = c + 384
	xR = m.Env.PyOS_snprintf(m, hY, int32(200), gh+70480, c+352)
	a = m.M
	hZ = 1
	gi = 0
	xS = m.Env.PyErr_WarnEx(m, gi, hY, hZ)
	a = m.M
	if xS < gi {
		r = gi
		s = hZ
		goto c
	}
dS:
	h0 = 0
	xT = m.G1
	h1 = m.Env.PyTuple_New(m, h0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[340]))) = h1
	if h1 == 0 {
		r = h0
		s = 1
		goto c
	}
	h2 = 0
	h3 = m.G1
	h4 = m.Env.PyBytes_FromStringAndSize(m, h3+99017, h2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[341]))) = h4
	if h4 == 0 {
		r = h2
		s = 1
		goto c
	}
	h5 = 0
	h6 = m.G1
	h7 = m.Env.PyUnicode_FromStringAndSize(m, h6+99017, h5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[342]))) = h7
	if h7 == 0 {
		r = h5
		s = 1
		goto c
	}
	gj = 0
	J = m.Env.PyBytes_FromStringAndSize(m, gj, int32(11545))
	a = m.M
	if J == gj {
		r = gj
		s = 1
		goto c
	}
	c5 = J + 16
	h8 = 0
	h9 = h8
	gk = h8
dT:
	xU = m.G1
	xV = int32(*(*uint8)(unsafe.Add(a, uint32(xU+396832+gk))))
	cG = h9
	eM = xV | 65280
	b7 = gk + 1
dU:
	if eM&1 == 0 {
		goto dV
	}
	xW = m.G1
	xX = int32(*(*uint8)(unsafe.Add(a, uint32(xW+396832+b7))))
	*(*uint8)(unsafe.Add(a, uint32(c5+cG))) = uint8(xX)
	ia = 1
	eO = cG + ia
	eP = b7 + ia
dW:
	if 11545 <= uint32(eO) {
		goto dX
	}
	if eM&512 == 0 {
		h9 = eO
		gk = eP
		goto dT
	}
	cG = eO
	eM = int32(uint32(eM) >> 1)
	b7 = eP
	goto dU
dX:
	if eP != 7120 {
		goto dY
	}
	gq = 0
	gr = gq
	eQ = gq
	gs = gq
dZ:
	x1 = m.G1
	x2 = int32(*(*uint16)(unsafe.Add(a, uint32(x1+395296+eQ))))
	ie = x2 & 1023
	ig = 0
	eR = m.Env.PyUnicode_DecodeUTF8(m, c5+gr, ie, ig)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = eR
	if eR == ig {
		eS = eR
		goto J
	}
	if uint32(gs) < 43 {
		eS = eR
		goto J
	}
	m.Env.PyUnicode_InternInPlace(m, c+384)
	a = m.M
	x3 = *(*int32)(unsafe.Add(a, uint32(c)+384))
	eS = x3
J:
	if eS != 0 {
		goto d0
	}
	ih = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ih {
		goto z
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ii
	if ii != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
z:
	r = 0
	s = 1
	goto c
dV:
	ib = b7 + 2
	xY = m.G1
	ic = xY + 396832 + b7
	id = int32(*(*int8)(unsafe.Add(a, uint32(ic))))
	gl = id & 255
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(ic+1))))
	if id <= -1 {
		goto d1
	}
	gm = ib
	eN = c6
	gn = gl
K:
	gp = eN + 3
	if gp == 0 {
		goto d2
	}
	base.MemoryCopy(m, c5+cG, c5+(cG-(gn+eN))+-3, gp)
d2:
	eO = gp + cG
	eP = gm
	goto dW
d1:
	if !(base.I32_extend8_s(c6) < 0) {
		gm = ib
		eN = c6 & 31
		gn = c6<<2&384 + gl
		goto K
	}
	xZ = m.G1
	x0 = int32(*(*uint8)(unsafe.Add(a, uint32(xZ+396832+b7+2))))
	gm = b7 + 3
	eN = x0
	gn = c6<<7&16256 + gl
	goto K
L:
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	r = xB
	s = xC
	goto c
dY:
	N3 = m.G1
	N4 = m.G6
	N5 = *(*int32)(unsafe.Add(a, uint32(N4)))
	m.Env.PyErr_SetString(m, N5, N3+69012)
	a = m.M
	hL = 1
	hM = 0
	xz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < xz {
		r = hM
		s = hL
		goto c
	}
	xA = xz + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = xA
	if xA != 0 {
		r = hM
		s = hL
		goto c
	}
	xB = hM
	xC = hL
	goto L
d3:
	gt = ij
	eT = -180
d4:
	il = m.G1
	x5 = int32(*(*uint16)(unsafe.Add(a, uint32(il+396640+eT+180))))
	im = x5 & 1023
	in = m.Env.PyBytes_FromStringAndSize(m, c5+gt, im)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(il+941956+eT+1924))) = in
	if in != 0 {
		goto d5
	}
	gu = 1
	gv = 0
	io = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < io {
		r = gv
		s = gu
		goto c
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ip
	if ip == 0 {
		xB = gv
		xC = gu
		goto L
	}
	r = gv
	s = gu
	goto c
d0:
	x4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(x4+941956+eQ+400))) = eS
	ij = gr + ie
	ik = gs + 1
	if ik != 336 {
		gr = ij
		eQ = eQ + 4
		gs = ik
		goto dZ
	}
	goto d3
d6:
	ir = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ir {
		goto M
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = is
	if is != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
M:
	gw = 400
d7:
	it = 1
	iu = 0
	x6 = m.G1
	x7 = *(*int32)(unsafe.Add(a, uint32(x6+941956+gw)))
	x8 = m.Env.PyObject_Hash(m, x7)
	a = m.M
	if x8 == -1 {
		r = iu
		s = it
		goto c
	}
	iv = gw + 4
	if iv != 1924 {
		gw = iv
		goto d7
	}
	x9 = m.G1
	iw = m.Env.PyFloat_FromDouble(m, float64(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[343]))) = iw
	if iw == 0 {
		r = iu
		s = it
		goto c
	}
	ya = m.G1
	c7 = 0
	gx = ya + 943884
d8:
	if 8 < uint32(c7) {
		goto d9
	}
	yb = m.G1
	yc = int32(*(*int8)(unsafe.Add(a, uint32(yb+403953+c7))))
	iy = yc
ea:
	iz = m.Env.PyLong_FromLong(m, iy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gx))) = iz
	if iz == 0 {
		goto z
	}
	iA = c7 + 1
	if iA != 11 {
		c7 = iA
		gx = gx + 4
		goto d8
	}
	yd = m.Env.PyErr_Occurred(m)
	a = m.M
	if yd != 0 {
		goto f
	}
	ye = m.G10
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = ye
	iB = 1
	c8 = m.Env.PyTuple_Pack(m, iB, c+336)
	a = m.M
	if c8 == 0 {
		goto eb
	}
	iC = m.G1
	iD = Fn7633(m, 0, iC+807360, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[344]))) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < iE {
		iG = iD
		goto ec
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = iF
	if iF != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
ed:
	yf = m.G1
	yg = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[344])))
	iG = yg
ec:
	if iG != 0 {
		goto N
	}
eb:
	yh = m.Env.PyErr_Occurred(m)
	a = m.M
	if yh == 0 {
		goto N
	}
	r = iB
	s = 1
	goto c
d5:
	iq = eT + 4
	if iq != 0 {
		gt = gt + im
		eT = iq
		goto d4
	}
	goto d6
d9:
	if c7 == 10 {
		goto ee
	}
	ix = 16384
ef:
	iy = ix
	goto ea
ee:
	ix = 1000000
	goto ef
f:
	xy = 1
	r = xy
	s = xy
	goto c
N:
	yi = m.Env.PyErr_Occurred(m)
	a = m.M
	if yi != 0 {
		goto f
	}
	gy = m.G1
	yj = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[344])))
	iH = Fn7633(m, yj, gy+807448, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[345]))) = iH
	if iH != 0 {
		goto eg
	}
	yk = m.Env.PyErr_Occurred(m)
	a = m.M
	if yk != 0 {
		goto f
	}
eg:
	yl = m.G1
	ym = *(*int32)(unsafe.Add(a, uint32(yl)+uint32(_consts[346])))
	if ym == 0 {
		goto eh
	}
	gz = m.G1
	yn = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[336])))
	yo = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[347])))
	yp = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[348])))
	yq = m.Env.PyObject_SetAttr(m, yn, yo, yp)
	a = m.M
	if yq < 0 {
		goto f
	}
eh:
	gA = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if gA == 0 {
		goto f
	}
	yr = m.G1
	ys = m.Env.PyDict_GetItemString(m, gA, yr+18829)
	a = m.M
	if ys != 0 {
		goto ei
	}
	iI = m.G1
	yt = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[336])))
	yu = m.Env.PyDict_SetItemString(m, gA, iI+18829, yt)
	a = m.M
	if yu < 0 {
		goto f
	}
ei:
	yv = Fn7634(m)
	a = m.M
	if yv < 0 {
		goto f
	}
	yw = Fn7635(m)
	a = m.M
	if yw < 0 {
		goto f
	}
	yx = Fn7636(m)
	a = m.M
	if yx < 0 {
		goto f
	}
	yy = Fn7637(m)
	a = m.M
	if yy < 0 {
		goto f
	}
	yz = Fn7638(m)
	a = m.M
	if yz < 0 {
		goto f
	}
	yA = Fn7639(m)
	a = m.M
	if yA < 0 {
		goto f
	}
	yB = Fn7640(m)
	a = m.M
	if yB < 0 {
		goto f
	}
	yC = Fn7641(m)
	a = m.M
	if yC < 0 {
		goto f
	}
	yD = Fn7642(m)
	a = m.M
	if yD < 0 {
		goto f
	}
	ao = 1
	yE = m.G1
	yF = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[349])))
	iJ = 0
	cH = Fn7643(m, yF, iJ, iJ)
	a = m.M
	if cH == 0 {
		r = ao
		s = 6
		goto c
	}
	iK = 0
	iL = m.G1
	yG = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[337])))
	yH = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[349])))
	yI = m.Env.PyDict_SetItem(m, yG, yH, cH)
	a = m.M
	if iK <= yI {
		goto ej
	}
	G = cH
	H = 6
	I = iK
g:
	eu = 0
	f = G
	g = H
	h = eu
	i = I
	j = eu
	k = eu
	l = eu
	n = eu
a:
	xk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < xk {
		goto O
	}
	xl = xk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = xl
	if xl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	if k == 0 {
		ev = g
		ew = h
		ex = i
		ey = j
		ez = l
		eA = n
		goto A
	}
	aa = g
	ab = h
	ac = i
	ad = j
	ae = k
	af = l
	ag = n
j:
	xm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < xm {
		ev = aa
		ew = ab
		ex = ac
		ey = ad
		ez = af
		eA = ag
		goto A
	}
	xn = xm + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = xn
	if xn != 0 {
		ev = aa
		ew = ab
		ex = ac
		ey = ad
		ez = af
		eA = ag
		goto A
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	ev = aa
	ew = ab
	ex = ac
	ey = ad
	ez = af
	eA = ag
A:
	if eA == 0 {
		eH = ev
		cD = ew
		eI = ex
		eJ = ey
		eK = ez
		goto B
	}
	eB = ev
	eC = ew
	eD = ex
	eE = ey
	eF = ez
	eG = eA
P:
	xo = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < xo {
		eH = eB
		cD = eC
		eI = eD
		eJ = eE
		eK = eF
		goto B
	}
	xp = xo + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = xp
	if xp != 0 {
		eH = eB
		cD = eC
		eI = eD
		eJ = eE
		eK = eF
		goto B
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
	eH = eB
	cD = eC
	eI = eD
	eJ = eE
	eK = eF
B:
	if cD == 0 {
		goto C
	}
	xq = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < xq {
		goto C
	}
	xr = xq + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = xr
	if xr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
C:
	if eJ == 0 {
		c2 = eH
		c3 = eI
		c4 = eK
		goto p
	}
	f9 = eH
	ga = eI
	gb = eJ
	gc = eK
ek:
	xs = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < xs {
		c2 = f9
		c3 = ga
		c4 = gc
		goto p
	}
	xt = xs + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = xt
	if xt != 0 {
		c2 = f9
		c3 = ga
		c4 = gc
		goto p
	}
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
	c2 = f9
	c3 = ga
	c4 = gc
p:
	if c4 == 0 {
		cE = c2
		cF = c3
		goto D
	}
	aV = c2
	aW = c3
	aX = c4
n:
	xu = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < xu {
		cE = aV
		cF = aW
		goto D
	}
	xv = xu + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = xv
	if xv != 0 {
		cE = aV
		cF = aW
		goto D
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	cE = aV
	cF = aW
D:
	if cF == 0 {
		r = ao
		s = cE
		goto c
	}
	xw = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < xw {
		r = ao
		s = cE
		goto c
	}
	xx = xw + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = xx
	if xx != 0 {
		r = ao
		s = cE
		goto c
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
	r = ao
	s = cE
	goto c
ej:
	iM = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < iM {
		goto Q
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = iN
	if iN != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
Q:
	gB = 0
	yJ = m.G1
	yK = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[350])))
	cI = Fn7643(m, yK, gB, gB)
	a = m.M
	if cI == 0 {
		r = ao
		s = 7
		goto c
	}
	iO = m.G1
	yL = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[337])))
	yM = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[350])))
	yN = m.Env.PyDict_SetItem(m, yL, yM, cI)
	a = m.M
	if !(0 <= yN) {
		G = cI
		H = 7
		I = gB
		goto g
	}
	iP = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < iP {
		goto R
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = iQ
	if iQ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
R:
	gC = 0
	yO = m.G1
	yP = *(*int32)(unsafe.Add(a, uint32(yO)+uint32(_consts[351])))
	cJ = Fn7643(m, yP, gC, gC)
	a = m.M
	if cJ == 0 {
		r = ao
		s = 8
		goto c
	}
	iR = m.G1
	yQ = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[337])))
	yR = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[351])))
	yS = m.Env.PyDict_SetItem(m, yQ, yR, cJ)
	a = m.M
	if !(0 <= yS) {
		G = cJ
		H = 8
		I = gC
		goto g
	}
	iS = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < iS {
		goto S
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = iT
	if iT != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
S:
	gD = 0
	yT = m.G1
	yU = *(*int32)(unsafe.Add(a, uint32(yT)+uint32(_consts[352])))
	cK = Fn7643(m, yU, gD, gD)
	a = m.M
	if cK == 0 {
		r = ao
		s = 9
		goto c
	}
	iU = m.G1
	yV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[337])))
	yW = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[352])))
	yX = m.Env.PyDict_SetItem(m, yV, yW, cK)
	a = m.M
	if !(0 <= yX) {
		G = cK
		H = 9
		I = gD
		goto g
	}
	iV = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < iV {
		goto T
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = iW
	if iW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
T:
	gE = 0
	yY = m.G1
	yZ = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[353])))
	cL = Fn7643(m, yZ, gE, gE)
	a = m.M
	if cL == 0 {
		r = ao
		s = 10
		goto c
	}
	iX = m.G1
	y0 = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[337])))
	y1 = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[353])))
	y2 = m.Env.PyDict_SetItem(m, y0, y1, cL)
	a = m.M
	if !(0 <= y2) {
		G = cL
		H = 10
		I = gE
		goto g
	}
	iY = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < iY {
		goto U
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = iZ
	if iZ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
U:
	gF = 0
	y3 = m.G1
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)+uint32(_consts[354])))
	cM = Fn7643(m, y4, gF, gF)
	a = m.M
	if cM == 0 {
		r = ao
		s = 11
		goto c
	}
	i0 = m.G1
	y5 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[337])))
	y6 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[354])))
	y7 = m.Env.PyDict_SetItem(m, y5, y6, cM)
	a = m.M
	if !(0 <= y7) {
		G = cM
		H = 11
		I = gF
		goto g
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < i1 {
		goto V
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = i2
	if i2 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
V:
	y8 = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(y8)+uint32(_consts[355])))
	b8 = m.Env.PyList_New(m, int32(1))
	a = m.M
	if b8 == 0 {
		r = 1
		s = 13
		goto c
	}
	y9 = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	*(*int32)(unsafe.Add(a, uint32(y9))) = gG
	i3 = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < i3 {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(gG))) = i3 + 1
el:
	gH = 0
	i4 = m.G1
	za = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[337])))
	zb = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[356])))
	zc = m.Env.PyDict_SetItem(m, za, zb, b8)
	a = m.M
	if !(gH <= zc) {
		G = b8
		H = 13
		I = gH
		goto g
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < i5 {
		goto W
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = i6
	if i6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
W:
	zd = m.G1
	ze = *(*int32)(unsafe.Add(a, uint32(zd)+uint32(_consts[354])))
	aY = Fn7644(m, ze)
	a = m.M
	if aY == 0 {
		r = 1
		s = 18
		goto c
	}
	zf = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(zf)+uint32(_consts[357])))
	zg = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(zg)+72))
	if i8 == 0 {
		goto em
	}
	zh = m.T0[i8].(func(*base.Module, int32, int32) int32)(m, aY, i7)
	a = m.M
	aH = zh
en:
	if aH == 0 {
		xi = aY
		xj = gH
		goto X
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < i9 {
		goto Y
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ja
	if ja != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
Y:
	zj = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[358])))
	zk = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	jc = *(*int32)(unsafe.Add(a, uint32(zk)+72))
	if jc == 0 {
		goto eo
	}
	zl = m.T0[jc].(func(*base.Module, int32, int32) int32)(m, aH, jb)
	a = m.M
	b9 = zl
ep:
	if b9 != 0 {
		goto eq
	}
	f5 = 18
	f6 = 0
	f7 = aH
E:
	f8 = 0
	aa = f5
	ab = f8
	ac = f6
	ad = f8
	ae = f7
	af = f8
	ag = f8
	goto j
em:
	zi = m.Env.PyObject_GetAttr(m, aY, i7)
	a = m.M
	aH = zi
	goto en
X:
	G = xi
	H = 18
	I = xj
	goto g
eo:
	zm = m.Env.PyObject_GetAttr(m, aH, jb)
	a = m.M
	b9 = zm
	goto ep
Z:
	G = xg
	H = 21
	I = xh
	goto g
aa:
	r = 1
	s = 23
	goto c
ab:
	r = 1
	s = 56
	goto c
ac:
	xf = 0
	aa = xa
	ab = xf
	ac = xb
	ad = xf
	ae = xc
	af = xd
	ag = xe
	goto j
ad:
	w9 = 0
	xa = w6
	xb = w9
	xc = w7
	xd = w9
	xe = w8
	goto ac
ae:
	xa = w2
	xb = 0
	xc = w3
	xd = w4
	xe = w5
	goto ac
af:
	r = 1
	s = 142
	goto c
ag:
	w1 = 0
	eB = wX
	eC = wY
	eD = w1
	eE = wZ
	eF = w1
	eG = w0
	goto P
o:
	wX = cZ
	wY = c0
	wZ = 0
	w0 = c1
	goto ag
ah:
	r = 1
	s = 160
	goto c
eq:
	jd = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jd {
		goto ai
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = je
	if je != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ai:
	gI = 0
	jf = m.G1
	zn = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[337])))
	zo = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[359])))
	zp = m.Env.PyDict_SetItem(m, zn, zo, b9)
	a = m.M
	if zp < gI {
		xi = b9
		xj = gI
		goto X
	}
	jg = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jg {
		goto aj
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jh
	if jh != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aj:
	zq = m.G1
	zr = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[354])))
	aZ = Fn7644(m, zr)
	a = m.M
	if aZ == 0 {
		r = 1
		s = 21
		goto c
	}
	zs = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[357])))
	zt = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	jj = *(*int32)(unsafe.Add(a, uint32(zt)+72))
	if jj == 0 {
		goto er
	}
	zu = m.T0[jj].(func(*base.Module, int32, int32) int32)(m, aZ, ji)
	a = m.M
	aI = zu
es:
	if aI == 0 {
		xg = aZ
		xh = gI
		goto Z
	}
	jk = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jk {
		goto ak
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jl
	if jl != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ak:
	zw = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[360])))
	zx = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	jn = *(*int32)(unsafe.Add(a, uint32(zx)+72))
	if jn == 0 {
		goto et
	}
	zy = m.T0[jn].(func(*base.Module, int32, int32) int32)(m, aI, jm)
	a = m.M
	ca = zy
eu:
	if ca != 0 {
		goto ev
	}
	f5 = 21
	f6 = 0
	f7 = aI
	goto E
er:
	zv = m.Env.PyObject_GetAttr(m, aZ, ji)
	a = m.M
	aI = zv
	goto es
et:
	zz = m.Env.PyObject_GetAttr(m, aI, jm)
	a = m.M
	ca = zz
	goto eu
ev:
	jo = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jo {
		goto al
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jp
	if jp != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
al:
	jq = 0
	jr = m.G1
	zA = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[337])))
	zB = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[361])))
	zC = m.Env.PyDict_SetItem(m, zA, zB, ca)
	a = m.M
	if zC < jq {
		xg = ca
		xh = jq
		goto Z
	}
	js = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < js {
		goto am
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jt
	if jt != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
am:
	zD = m.G1
	zE = *(*int32)(unsafe.Add(a, uint32(zD)+uint32(_consts[349])))
	a0 = Fn7644(m, zE)
	a = m.M
	if a0 == 0 {
		goto aa
	}
	zF = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(zF)+uint32(_consts[362])))
	zG = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	jv = *(*int32)(unsafe.Add(a, uint32(zG)+72))
	if jv == 0 {
		goto ew
	}
	zH = m.T0[jv].(func(*base.Module, int32, int32) int32)(m, a0, ju)
	a = m.M
	cb = zH
ex:
	if cb != 0 {
		goto ey
	}
	jw = 0
	f9 = 23
	ga = jw
	gb = a0
	gc = jw
	goto ek
ew:
	zI = m.Env.PyObject_GetAttr(m, a0, ju)
	a = m.M
	cb = zI
	goto ex
ey:
	jx = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jx {
		goto an
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jy
	if jy != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
an:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = gJ
	jz = m.G1
	zJ = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = zJ
	cc = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[364])))
	if cc == gJ {
		jF = cb
		goto ez
	}
	jA = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jA {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = jA + 1
eA:
	cN = m.Env.PyObject_Vectorcall(m, cb, c+388, int32(-2147483648), cc)
	a = m.M
	jB = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jB {
		goto ao
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jC
	if jC != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
ao:
	jD = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jD {
		goto ap
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jE
	if jE != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
ap:
	if cN != 0 {
		goto eB
	}
	jF = 0
ez:
	c2 = 23
	c3 = gJ
	c4 = jF
	goto p
eB:
	gK = 0
	c9 = m.G1
	zK = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[365])))
	zL = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[366])))
	zM = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[337])))
	zN = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[367])))
	cO = Fn7645(m, c9+806608, gK, zK, gK, zL, zM, zN)
	a = m.M
	if cO == 0 {
		cZ = 23
		c0 = gK
		c1 = cN
		goto o
	}
	zO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = cO
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 0
	cP = Fn7646(m, cN, c+388, -2147483647)
	a = m.M
	jG = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < jG {
		goto aq
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = jH
	if jH != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
aq:
	jI = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < jI {
		goto ar
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = jJ
	if jJ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
ar:
	if cP == 0 {
		goto aa
	}
	jK = 0
	jL = m.G1
	zP = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[337])))
	zQ = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[365])))
	zR = m.Env.PyDict_SetItem(m, zP, zQ, cP)
	a = m.M
	if !(jK <= zR) {
		G = cP
		H = 23
		I = jK
		goto g
	}
	jM = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < jM {
		goto as
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = jN
	if jN != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
as:
	zS = m.G1
	zT = *(*int32)(unsafe.Add(a, uint32(zS)+uint32(_consts[353])))
	a1 = Fn7644(m, zT)
	a = m.M
	if a1 == 0 {
		goto ab
	}
	zU = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[368])))
	zV = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	jP = *(*int32)(unsafe.Add(a, uint32(zV)+72))
	if jP == 0 {
		goto eC
	}
	zW = m.T0[jP].(func(*base.Module, int32, int32) int32)(m, a1, jO)
	a = m.M
	ap = zW
eD:
	if ap != 0 {
		goto eE
	}
	aV = 56
	aW = 0
	aX = a1
	goto n
eC:
	zX = m.Env.PyObject_GetAttr(m, a1, jO)
	a = m.M
	ap = zX
	goto eD
eE:
	jQ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jQ {
		goto at
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = jR
	if jR != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
at:
	da = 0
	eU = 68
	zY = m.G1
	zZ = *(*int32)(unsafe.Add(a, uint32(zY)+uint32(_consts[353])))
	a2 = Fn7644(m, zZ)
	a = m.M
	if a2 == da {
		w6 = eU
		w7 = ap
		w8 = da
		goto ad
	}
	z0 = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[369])))
	z1 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(z1)+72))
	if jT == 0 {
		goto eF
	}
	z2 = m.T0[jT].(func(*base.Module, int32, int32) int32)(m, a2, jS)
	a = m.M
	a3 = z2
eG:
	if a3 == 0 {
		w2 = eU
		w3 = ap
		w4 = a2
		w5 = da
		goto ae
	}
	jU = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jU {
		goto au
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = jV
	if jV != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
au:
	z4 = m.G1
	z5 = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[353])))
	a4 = Fn7644(m, z5)
	a = m.M
	if a4 != 0 {
		goto eH
	}
	jW = 0
	jZ = jW
	j0 = jW
eI:
	aa = eU
	ab = 0
	ac = jZ
	ad = a3
	ae = ap
	af = j0
	ag = da
	goto j
eF:
	z3 = m.Env.PyObject_GetAttr(m, a2, jS)
	a = m.M
	a3 = z3
	goto eG
eJ:
	j1 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < j1 {
		goto av
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = j2
	if j2 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
av:
	db = Fn7647(m, a3, cd)
	a = m.M
	if db != 0 {
		goto eK
	}
	j3 = 0
	aa = eU
	ab = cd
	ac = j3
	ad = a3
	ae = ap
	af = j3
	ag = da
	goto j
eH:
	z6 = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[370])))
	z7 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(z7)+72))
	if jY == 0 {
		goto eL
	}
	z8 = m.T0[jY].(func(*base.Module, int32, int32) int32)(m, a4, jX)
	a = m.M
	cd = z8
eM:
	if cd != 0 {
		goto eJ
	}
	jZ = 0
	j0 = a4
	goto eI
eL:
	z9 = m.Env.PyObject_GetAttr(m, a4, jX)
	a = m.M
	cd = z9
	goto eM
eK:
	j4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < j4 {
		goto aw
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = j5
	if j5 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aw:
	j6 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < j6 {
		goto ax
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = j7
	if j7 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 0
	Aa = m.G1
	Ab = *(*int32)(unsafe.Add(a, uint32(Aa)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = Ab
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = db
	cQ = Fn7646(m, ap, c+388, -2147483646)
	a = m.M
	j8 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < j8 {
		goto ay
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = j9
	if j9 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
ay:
	ka = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ka {
		goto az
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = kb
	if kb != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
az:
	if cQ == 0 {
		goto ab
	}
	kc = 0
	kd = m.G1
	Ac = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[337])))
	Ad = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[372])))
	Ae = m.Env.PyDict_SetItem(m, Ac, Ad, cQ)
	a = m.M
	if !(kc <= Ae) {
		G = cQ
		H = 56
		I = kc
		goto g
	}
	ke = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < ke {
		goto aA
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = kf
	if kf != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
aA:
	dc = m.G1
	kg = 0
	Af = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[373])))
	Ag = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[366])))
	Ah = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[337])))
	Ai = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[374])))
	a5 = Fn7645(m, dc+806624, kg, Af, kg, Ag, Ah, Ai)
	a = m.M
	if a5 == 0 {
		r = 1
		s = 73
		goto c
	}
	Aj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	Ak = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(Ak)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(a5)+64)) = gL
	kh = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < kh {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(gL))) = kh + 1
eN:
	ki = 0
	kj = m.G1
	Al = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[337])))
	Am = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[373])))
	An = m.Env.PyDict_SetItem(m, Al, Am, a5)
	a = m.M
	if !(ki <= An) {
		G = a5
		H = 73
		I = ki
		goto g
	}
	kk = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < kk {
		goto aB
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = kl
	if kl != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aB:
	gM = 0
	dd = m.G1
	Ao = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[376])))
	Ap = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[366])))
	Aq = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[337])))
	Ar = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[377])))
	ce = Fn7645(m, dd+806640, gM, Ao, gM, Ap, Aq, Ar)
	a = m.M
	if ce == 0 {
		r = 1
		s = 102
		goto c
	}
	As = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ce)
	a = m.M
	km = m.G1
	At = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[337])))
	Au = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[376])))
	Av = m.Env.PyDict_SetItem(m, At, Au, ce)
	a = m.M
	if !(0 <= Av) {
		G = ce
		H = 102
		I = gM
		goto g
	}
	kn = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < kn {
		goto aC
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = ko
	if ko != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aC:
	Aw = m.G1
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[353])))
	a6 = Fn7644(m, Ax)
	a = m.M
	if a6 == 0 {
		goto af
	}
	Ay = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(Ay)+uint32(_consts[368])))
	Az = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	kq = *(*int32)(unsafe.Add(a, uint32(Az)+72))
	if kq == 0 {
		goto eO
	}
	AA = m.T0[kq].(func(*base.Module, int32, int32) int32)(m, a6, kp)
	a = m.M
	aq = AA
eP:
	if aq != 0 {
		goto eQ
	}
	aV = 142
	aW = 0
	aX = a6
	goto n
eO:
	AB = m.Env.PyObject_GetAttr(m, a6, kp)
	a = m.M
	aq = AB
	goto eP
eQ:
	kr = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < kr {
		goto aD
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ks
	if ks != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aD:
	eV = 155
	AC = m.G1
	AD = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[353])))
	a7 = Fn7644(m, AD)
	a = m.M
	if a7 == 0 {
		cZ = eV
		c0 = 0
		c1 = aq
		goto o
	}
	AE = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(AE)+uint32(_consts[378])))
	AF = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(AF)+72))
	if ku == 0 {
		goto eR
	}
	AG = m.T0[ku].(func(*base.Module, int32, int32) int32)(m, a7, kt)
	a = m.M
	aJ = AG
eS:
	if aJ != 0 {
		goto eT
	}
	kz = 0
	kA = a7
eU:
	kB = 0
	eB = eV
	eC = kz
	eD = kB
	eE = kB
	eF = kA
	eG = aq
	goto P
eR:
	AH = m.Env.PyObject_GetAttr(m, a7, kt)
	a = m.M
	aJ = AH
	goto eS
eV:
	kC = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < kC {
		goto aE
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = kD
	if kD != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aE:
	de = Fn7647(m, aJ, cf)
	a = m.M
	if de != 0 {
		goto eW
	}
	wX = eV
	wY = aJ
	wZ = cf
	w0 = aq
	goto ag
eT:
	kv = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < kv {
		goto aF
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = kw
	if kw != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aF:
	AI = m.G1
	AJ = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[353])))
	a8 = Fn7644(m, AJ)
	a = m.M
	if a8 == 0 {
		cZ = eV
		c0 = aJ
		c1 = aq
		goto o
	}
	AK = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[369])))
	AL = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(AL)+72))
	if ky == 0 {
		goto eX
	}
	AM = m.T0[ky].(func(*base.Module, int32, int32) int32)(m, a8, kx)
	a = m.M
	cf = AM
eY:
	if cf != 0 {
		goto eV
	}
	kz = aJ
	kA = a8
	goto eU
eX:
	AN = m.Env.PyObject_GetAttr(m, a8, kx)
	a = m.M
	cf = AN
	goto eY
eW:
	kE = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < kE {
		goto aG
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kF
	if kF != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aG:
	kG = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < kG {
		goto aH
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = kH
	if kH != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 0
	AO = m.G1
	AP = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = AP
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = de
	a9 = Fn7646(m, aq, c+388, -2147483646)
	a = m.M
	kI = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < kI {
		goto aI
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = kJ
	if kJ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
aI:
	kK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kK {
		goto aJ
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = kL
	if kL != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aJ:
	if a9 == 0 {
		goto af
	}
	AQ = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[380])))
	AR = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	kN = *(*int32)(unsafe.Add(a, uint32(AR)+72))
	if kN == 0 {
		goto eZ
	}
	AS = m.T0[kN].(func(*base.Module, int32, int32) int32)(m, a9, kM)
	a = m.M
	cg = AS
e0:
	if cg != 0 {
		goto e1
	}
	G = a9
	H = 155
	I = 0
	goto g
eZ:
	AT = m.Env.PyObject_GetAttr(m, a9, kM)
	a = m.M
	cg = AT
	goto e0
e1:
	kO = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < kO {
		goto aK
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = kP
	if kP != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aK:
	kQ = 0
	kR = m.G1
	AU = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[337])))
	AV = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[381])))
	AW = m.Env.PyDict_SetItem(m, AU, AV, cg)
	a = m.M
	if !(kQ <= AW) {
		cZ = 142
		c0 = kQ
		c1 = cg
		goto o
	}
	kS = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < kS {
		goto aL
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = kT
	if kT != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
aL:
	AX = m.G1
	AY = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[353])))
	ba = Fn7644(m, AY)
	a = m.M
	if ba == 0 {
		goto ah
	}
	AZ = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[368])))
	A0 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	kV = *(*int32)(unsafe.Add(a, uint32(A0)+72))
	if kV == 0 {
		goto e2
	}
	A1 = m.T0[kV].(func(*base.Module, int32, int32) int32)(m, ba, kU)
	a = m.M
	ar = A1
e3:
	if ar != 0 {
		goto e4
	}
	aV = 160
	aW = 0
	aX = ba
	goto n
e2:
	A2 = m.Env.PyObject_GetAttr(m, ba, kU)
	a = m.M
	ar = A2
	goto e3
e4:
	kW = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < kW {
		goto aM
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = kX
	if kX != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aM:
	df = 0
	eW = 179
	A3 = m.G1
	A4 = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[353])))
	bb = Fn7644(m, A4)
	a = m.M
	if bb == df {
		w6 = eW
		w7 = ar
		w8 = df
		goto ad
	}
	A5 = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(A5)+uint32(_consts[378])))
	A6 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	kZ = *(*int32)(unsafe.Add(a, uint32(A6)+72))
	if kZ == 0 {
		goto e5
	}
	A7 = m.T0[kZ].(func(*base.Module, int32, int32) int32)(m, bb, kY)
	a = m.M
	bc = A7
e6:
	if bc == 0 {
		w2 = eW
		w3 = ar
		w4 = bb
		w5 = df
		goto ae
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < k0 {
		goto aN
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = k1
	if k1 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aN:
	A9 = m.G1
	Ba = *(*int32)(unsafe.Add(a, uint32(A9)+uint32(_consts[353])))
	bd = Fn7644(m, Ba)
	a = m.M
	if bd != 0 {
		goto e7
	}
	k2 = 0
	k5 = k2
	k6 = k2
e8:
	aa = eW
	ab = 0
	ac = k5
	ad = bc
	ae = ar
	af = k6
	ag = df
	goto j
e5:
	A8 = m.Env.PyObject_GetAttr(m, bb, kY)
	a = m.M
	bc = A8
	goto e6
e9:
	k7 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < k7 {
		goto aO
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = k8
	if k8 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aO:
	dg = Fn7647(m, bc, ch)
	a = m.M
	if dg != 0 {
		goto fa
	}
	k9 = 0
	aa = eW
	ab = ch
	ac = k9
	ad = bc
	ae = ar
	af = k9
	ag = df
	goto j
e7:
	Bb = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(Bb)+uint32(_consts[369])))
	Bc = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	k4 = *(*int32)(unsafe.Add(a, uint32(Bc)+72))
	if k4 == 0 {
		goto fb
	}
	Bd = m.T0[k4].(func(*base.Module, int32, int32) int32)(m, bd, k3)
	a = m.M
	ch = Bd
fc:
	if ch != 0 {
		goto e9
	}
	k5 = 0
	k6 = bd
	goto e8
fb:
	Be = m.Env.PyObject_GetAttr(m, bd, k3)
	a = m.M
	ch = Be
	goto fc
fa:
	la = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < la {
		goto aP
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = lb
	if lb != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aP:
	lc = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < lc {
		goto aQ
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = ld
	if ld != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 0
	Bf = m.G1
	Bg = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = Bg
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = dg
	be = Fn7646(m, ar, c+388, -2147483646)
	a = m.M
	le = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < le {
		goto aR
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = lf
	if lf != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
aR:
	lg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < lg {
		goto aS
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = lh
	if lh != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aS:
	if be == 0 {
		goto ah
	}
	Bh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[380])))
	Bi = *(*int32)(unsafe.Add(a, uint32(be)+4))
	lj = *(*int32)(unsafe.Add(a, uint32(Bi)+72))
	if lj == 0 {
		goto fd
	}
	Bj = m.T0[lj].(func(*base.Module, int32, int32) int32)(m, be, li)
	a = m.M
	ci = Bj
fe:
	if ci != 0 {
		goto ff
	}
	cZ = 179
	c0 = 0
	c1 = be
	goto o
fd:
	Bk = m.Env.PyObject_GetAttr(m, be, li)
	a = m.M
	ci = Bk
	goto fe
ff:
	lk = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < lk {
		goto aT
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ll
	if ll != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aT:
	gN = 0
	lm = m.G1
	Bl = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[337])))
	Bm = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[383])))
	Bn = m.Env.PyDict_SetItem(m, Bl, Bm, ci)
	a = m.M
	if !(gN <= Bn) {
		f5 = 160
		f6 = gN
		f7 = ci
		goto E
	}
	ln = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ln {
		goto aU
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = lo
	if lo != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
aU:
	Bo = m.G1
	Bp = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[351])))
	bf = Fn7644(m, Bp)
	a = m.M
	if bf == 0 {
		r = 1
		s = 182
		goto c
	}
	Bq = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[384])))
	Br = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	lq = *(*int32)(unsafe.Add(a, uint32(Br)+72))
	if lq == 0 {
		goto fg
	}
	Bs = m.T0[lq].(func(*base.Module, int32, int32) int32)(m, bf, lp)
	a = m.M
	cj = Bs
fh:
	if cj != 0 {
		goto fi
	}
	f5 = 182
	f6 = gN
	f7 = bf
	goto E
fg:
	Bt = m.Env.PyObject_GetAttr(m, bf, lp)
	a = m.M
	cj = Bt
	goto fh
fi:
	lr = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < lr {
		goto aV
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = ls
	if ls != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = cj
	D = m.Env.PyTuple_FromArray(m, c+384, int32(1))
	a = m.M
	if D == 0 {
		cZ = 182
		c0 = 0
		c1 = cj
		goto o
	}
	lt = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < lt {
		goto aW
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = lu
	if lu != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aW:
	lv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < lv {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = lv + 1
fj:
	gO = 182
	d = Fn7648(m, D)
	a = m.M
	if d == 0 {
		eX = 0
		aa = gO
		ab = eX
		ac = eX
		ad = eX
		ae = D
		af = eX
		ag = D
		goto j
	}
	lw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < lw {
		goto aX
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = lx
	if lx != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aX:
	ly = 0
	e = Fn7649(m, d)
	a = m.M
	if e == 0 {
		gP = 0
		aa = gO
		ab = ly
		ac = gP
		ad = gP
		ae = D
		af = d
		ag = gP
		goto j
	}
	gQ = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[355])))
	Bu = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[366])))
	Bv = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[385])))
	b = Fn7650(m, e, d, lz, lz, Bu, Bv)
	a = m.M
	if b == 0 {
		lA = 0
		aa = gO
		ab = ly
		ac = lA
		ad = lA
		ae = D
		af = d
		ag = e
		goto j
	}
	if d == D {
		goto aY
	}
	lB = 0
	Bw = m.G1
	Bx = m.Env.PyDict_SetItemString(m, b, Bw+79663, D)
	a = m.M
	if lB <= Bx {
		goto aY
	}
	aS = 182
	aT = lB
	aU = D
l:
	wV = 0
	f = b
	g = aS
	h = wV
	i = aT
	j = wV
	k = aU
	l = d
	n = e
	goto a
b:
	wW = 0
	f = b
	g = o
	h = p
	i = wW
	j = wW
	k = q
	l = d
	n = e
	goto a
aY:
	lC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < lC {
		goto aZ
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = lD
	if lD != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aZ:
	By = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Bz = m.G23
	lE = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[386])))
	lG = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[387])))
	if By != Bz {
		goto fk
	}
	BA = m.Env.PyDict_SetItem(m, b, lG, lF)
	a = m.M
	lH = BA
fl:
	lI = 0
	if lI <= lH {
		goto fm
	}
	t = 203
	u = lI
	v = 0
d:
	wT = 0
	f = b
	g = t
	h = wT
	i = u
	j = v
	k = wT
	l = d
	n = e
	goto a
fk:
	BB = m.Env.PyObject_SetItem(m, b, lG, lF)
	a = m.M
	lH = BB
	goto fl
i:
	wU = 0
	f = b
	g = aE
	h = aF
	i = aG
	j = wU
	k = wU
	l = d
	n = e
	goto a
fm:
	gR = 0
	lJ = 206
	dh = m.G1
	BC = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[388])))
	BD = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[366])))
	BE = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[337])))
	BF = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[389])))
	bg = Fn7645(m, dh+806656, 1, BC, gR, BD, BE, BF)
	a = m.M
	if bg == gR {
		b5 = lJ
		b6 = gR
		goto m
	}
	BG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bg)
	a = m.M
	BH = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(BH)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(bg)+64)) = gS
	lK = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < lK {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(gS))) = lK + 1
fn:
	lL = 0
	BI = m.G1
	BJ = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[391])))
	BK = Fn7651(m, b, BJ, bg)
	a = m.M
	if BK < lL {
		o = lJ
		p = lL
		q = bg
		goto b
	}
	lM = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < lM {
		goto a0
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = lN
	if lN != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
a0:
	eY = 0
	gT = 313
	di = m.G1
	BL = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[392])))
	BM = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[366])))
	BN = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[337])))
	BO = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[393])))
	ck = Fn7645(m, di+806672, 2, BL, eY, BM, BN, BO)
	a = m.M
	if ck == eY {
		b5 = gT
		b6 = eY
		goto m
	}
	BP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ck)
	a = m.M
	cl = Fn7652(m, ck)
	a = m.M
	if cl == 0 {
		aS = gT
		aT = eY
		aU = ck
		goto l
	}
	lO = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < lO {
		goto a1
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = lP
	if lP != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
a1:
	BQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	BR = m.G23
	BS = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[394])))
	if BQ != BR {
		goto fo
	}
	BT = m.Env.PyDict_SetItem(m, b, lQ, cl)
	a = m.M
	lR = BT
fp:
	lS = 0
	if lR < lS {
		o = gT
		p = cl
		q = lS
		goto b
	}
	lT = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < lT {
		goto a2
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = lU
	if lU != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
a2:
	eZ = 0
	gU = 335
	dj = m.G1
	BV = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[395])))
	BW = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[366])))
	BX = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[337])))
	BY = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[396])))
	cm = Fn7645(m, dj+806688, 2, BV, eZ, BW, BX, BY)
	a = m.M
	if cm == eZ {
		b5 = gU
		b6 = eZ
		goto m
	}
	BZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cm)
	a = m.M
	cn = Fn7652(m, cm)
	a = m.M
	if cn == 0 {
		aE = gU
		aF = cm
		aG = eZ
		goto i
	}
	lV = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < lV {
		goto a3
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = lW
	if lW != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
a3:
	B0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B1 = m.G23
	B2 = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(B2)+uint32(_consts[397])))
	if B0 != B1 {
		goto fq
	}
	B3 = m.Env.PyDict_SetItem(m, b, lX, cn)
	a = m.M
	lY = B3
fr:
	lZ = 0
	if lY < lZ {
		o = gU
		p = lZ
		q = cn
		goto b
	}
	l1 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < l1 {
		goto a4
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = l2
	if l2 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
a4:
	e0 = 0
	gV = 349
	dk = m.G1
	B5 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[398])))
	B6 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[366])))
	B7 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[337])))
	B8 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[399])))
	co = Fn7645(m, dk+806704, 2, B5, e0, B6, B7, B8)
	a = m.M
	if co == e0 {
		b5 = gV
		b6 = e0
		goto m
	}
	B9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, co)
	a = m.M
	cp = Fn7652(m, co)
	a = m.M
	if cp == 0 {
		aS = gV
		aT = e0
		aU = co
		goto l
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < l3 {
		goto a5
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = l4
	if l4 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
a5:
	Ca = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Cb = m.G23
	Cc = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(Cc)+uint32(_consts[400])))
	if Ca != Cb {
		goto fs
	}
	Cd = m.Env.PyDict_SetItem(m, b, l5, cp)
	a = m.M
	l6 = Cd
ft:
	l7 = 0
	if l6 < l7 {
		o = gV
		p = cp
		q = l7
		goto b
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < l8 {
		goto a6
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = l9
	if l9 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
a6:
	e1 = 0
	gW = 361
	dl = m.G1
	Cf = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[401])))
	Cg = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[366])))
	Ch = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[337])))
	Ci = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[402])))
	cq = Fn7645(m, dl+806720, 2, Cf, e1, Cg, Ch, Ci)
	a = m.M
	if cq == e1 {
		b5 = gW
		b6 = e1
		goto m
	}
	Cj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cq)
	a = m.M
	cr = Fn7652(m, cq)
	a = m.M
	if cr == 0 {
		aE = gW
		aF = cq
		aG = e1
		goto i
	}
	ma = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ma {
		goto a7
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = mb
	if mb != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
a7:
	Ck = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Cl = m.G23
	Cm = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[403])))
	if Ck != Cl {
		goto fu
	}
	Cn = m.Env.PyDict_SetItem(m, b, mc, cr)
	a = m.M
	md = Cn
fv:
	me = 0
	if md < me {
		o = gW
		p = me
		q = cr
		goto b
	}
	mf = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < mf {
		goto a8
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = mg
	if mg != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
a8:
	e2 = 0
	mh = 373
	dm = m.G1
	Cp = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[404])))
	Cq = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[366])))
	Cr = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[337])))
	Cs = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[405])))
	bh = Fn7645(m, dm+806736, e2, Cp, e2, Cq, Cr, Cs)
	a = m.M
	if bh == e2 {
		w = mh
		x = e2
		goto e
	}
	Ct = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bh)
	a = m.M
	Cu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Cv = m.G23
	Cw = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(Cw)+uint32(_consts[406])))
	if Cu != Cv {
		goto fw
	}
	Cx = m.Env.PyDict_SetItem(m, b, mi, bh)
	a = m.M
	mj = Cx
fx:
	mk = 0
	if mj < mk {
		o = mh
		p = mk
		q = bh
		goto b
	}
	ml = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ml {
		goto a9
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = mm
	if mm != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
a9:
	e3 = 0
	mn = 377
	dn = m.G1
	Cz = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[407])))
	CA = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[366])))
	CB = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[337])))
	CC = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[408])))
	bi = Fn7645(m, dn+806752, e3, Cz, e3, CA, CB, CC)
	a = m.M
	if bi == e3 {
		w = mn
		x = e3
		goto e
	}
	CD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	CE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	CF = m.G23
	CG = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(CG)+uint32(_consts[409])))
	if CE != CF {
		goto fy
	}
	CH = m.Env.PyDict_SetItem(m, b, mo, bi)
	a = m.M
	mp = CH
fz:
	mq = 0
	if mp < mq {
		o = mn
		p = mq
		q = bi
		goto b
	}
	mr = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < mr {
		goto ba
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = ms
	if ms != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ba:
	e4 = 0
	mt = 384
	do = m.G1
	CJ = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[410])))
	CK = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[366])))
	CL = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[337])))
	CM = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[411])))
	aK = Fn7645(m, do+806768, e4, CJ, e4, CK, CL, CM)
	a = m.M
	if aK == e4 {
		w = mt
		x = e4
		goto e
	}
	CN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	CO = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(CO)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(aK)+64)) = gX
	mu = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < mu {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(gX))) = mu + 1
fA:
	CP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	CQ = m.G23
	CR = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(CR)+uint32(_consts[413])))
	if CP != CQ {
		goto fB
	}
	CS = m.Env.PyDict_SetItem(m, b, mv, aK)
	a = m.M
	mw = CS
fC:
	mx = 0
	if mw < mx {
		o = mt
		p = mx
		q = aK
		goto b
	}
	my = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < my {
		goto bb
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = mz
	if mz != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bb:
	e5 = 0
	gY = 441
	dp = m.G1
	CU = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[414])))
	CV = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[366])))
	CW = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[337])))
	CX = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[415])))
	cR = Fn7645(m, dp+806784, e5, CU, e5, CV, CW, CX)
	a = m.M
	if cR == e5 {
		w = gY
		x = e5
		goto e
	}
	CY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = cR
	mA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = mA
	CZ = m.G1
	C0 = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[416])))
	cs = Fn7646(m, C0, c+388, -2147483647)
	a = m.M
	mB = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < mB {
		goto bc
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = mC
	if mC != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
bc:
	if cs == 0 {
		w = gY
		x = mA
		goto e
	}
	C1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C2 = m.G23
	C3 = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[417])))
	if C1 != C2 {
		goto fD
	}
	C4 = m.Env.PyDict_SetItem(m, b, mD, cs)
	a = m.M
	mE = C4
fE:
	mF = 0
	if mE < mF {
		o = gY
		p = mF
		q = cs
		goto b
	}
	mG = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < mG {
		goto bd
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = mH
	if mH != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
bd:
	e6 = 0
	gZ = 445
	dq = m.G1
	C6 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[418])))
	C7 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[366])))
	C8 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[337])))
	C9 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[419])))
	cS = Fn7645(m, dq+806800, e6, C6, e6, C7, C8, C9)
	a = m.M
	if cS == e6 {
		w = gZ
		x = e6
		goto e
	}
	Da = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = cS
	mI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = mI
	Db = m.G1
	Dc = *(*int32)(unsafe.Add(a, uint32(Db)+uint32(_consts[416])))
	ct = Fn7646(m, Dc, c+388, -2147483647)
	a = m.M
	mJ = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < mJ {
		goto be
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = mK
	if mK != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
be:
	if ct == 0 {
		w = gZ
		x = mI
		goto e
	}
	Dd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	De = m.G23
	Df = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(Df)+uint32(_consts[420])))
	if Dd != De {
		goto fF
	}
	Dg = m.Env.PyDict_SetItem(m, b, mL, ct)
	a = m.M
	mM = Dg
fG:
	mN = 0
	if mM < mN {
		o = gZ
		p = mN
		q = ct
		goto b
	}
	mO = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < mO {
		goto bf
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = mP
	if mP != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
bf:
	e7 = 0
	mQ = 449
	dr = m.G1
	Di = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[421])))
	Dj = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[366])))
	Dk = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[337])))
	Dl = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[422])))
	bj = Fn7645(m, dr+806816, e7, Di, e7, Dj, Dk, Dl)
	a = m.M
	if bj == e7 {
		w = mQ
		x = e7
		goto e
	}
	Dm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bj)
	a = m.M
	Dn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Do = m.G23
	Dp = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(Dp)+uint32(_consts[423])))
	if Dn != Do {
		goto fH
	}
	Dq = m.Env.PyDict_SetItem(m, b, mR, bj)
	a = m.M
	mS = Dq
fI:
	mT = 0
	if mS < mT {
		o = mQ
		p = mT
		q = bj
		goto b
	}
	mU = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < mU {
		goto bg
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = mV
	if mV != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bg:
	e8 = 0
	mW = 454
	ds = m.G1
	Ds = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[424])))
	Dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[366])))
	Du = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[337])))
	Dv = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[425])))
	bk = Fn7645(m, ds+806832, e8, Ds, e8, Dt, Du, Dv)
	a = m.M
	if bk == e8 {
		w = mW
		x = e8
		goto e
	}
	Dw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bk)
	a = m.M
	Dx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Dy = m.G23
	Dz = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(Dz)+uint32(_consts[426])))
	if Dx != Dy {
		goto fJ
	}
	DA = m.Env.PyDict_SetItem(m, b, mX, bk)
	a = m.M
	mY = DA
fK:
	mZ = 0
	if mY < mZ {
		o = mW
		p = mZ
		q = bk
		goto b
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < m0 {
		goto bh
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = m1
	if m1 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bh:
	e9 = 0
	m2 = 461
	dt = m.G1
	DC = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[427])))
	DD = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[366])))
	DE = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[337])))
	DF = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[428])))
	bl = Fn7645(m, dt+806848, e9, DC, e9, DD, DE, DF)
	a = m.M
	if bl == e9 {
		w = m2
		x = e9
		goto e
	}
	DG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bl)
	a = m.M
	DH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	DI = m.G23
	DJ = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(DJ)+uint32(_consts[429])))
	if DH != DI {
		goto fL
	}
	DK = m.Env.PyDict_SetItem(m, b, m3, bl)
	a = m.M
	m4 = DK
fM:
	m5 = 0
	if m4 < m5 {
		o = m2
		p = m5
		q = bl
		goto b
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < m6 {
		goto bi
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = m7
	if m7 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bi:
	fa = 0
	m8 = 495
	du = m.G1
	DM = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[430])))
	DN = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[366])))
	DO = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[337])))
	DP = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[431])))
	bm = Fn7645(m, du+806864, fa, DM, fa, DN, DO, DP)
	a = m.M
	if bm == fa {
		w = m8
		x = fa
		goto e
	}
	DQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bm)
	a = m.M
	DR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	DS = m.G23
	DT = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(DT)+uint32(_consts[432])))
	if DR != DS {
		goto fN
	}
	DU = m.Env.PyDict_SetItem(m, b, m9, bm)
	a = m.M
	na = DU
fO:
	nb = 0
	if na < nb {
		o = m8
		p = nb
		q = bm
		goto b
	}
	nc = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < nc {
		goto bj
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = nd
	if nd != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bj:
	fb = 0
	ne = 599
	dv = m.G1
	DW = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[433])))
	DX = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[366])))
	DY = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[337])))
	DZ = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[434])))
	bn = Fn7645(m, dv+806880, fb, DW, fb, DX, DY, DZ)
	a = m.M
	if bn == fb {
		w = ne
		x = fb
		goto e
	}
	D0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bn)
	a = m.M
	D1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D2 = m.G23
	D3 = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(D3)+uint32(_consts[435])))
	if D1 != D2 {
		goto fP
	}
	D4 = m.Env.PyDict_SetItem(m, b, nf, bn)
	a = m.M
	ng = D4
fQ:
	nh = 0
	if ng < nh {
		o = ne
		p = nh
		q = bn
		goto b
	}
	ni = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ni {
		goto bk
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = nj
	if nj != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bk:
	fc = 0
	nk = 616
	dw = m.G1
	D6 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[436])))
	D7 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[366])))
	D8 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[337])))
	D9 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[437])))
	aL = Fn7645(m, dw+806896, fc, D6, fc, D7, D8, D9)
	a = m.M
	if aL == fc {
		w = nk
		x = fc
		goto e
	}
	Ea = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	Eb = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(Eb)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(aL)+64)) = g0
	nl = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < nl {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(g0))) = nl + 1
fR:
	Ec = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Ed = m.G23
	Ee = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(Ee)+uint32(_consts[439])))
	if Ec != Ed {
		goto fS
	}
	Ef = m.Env.PyDict_SetItem(m, b, nm, aL)
	a = m.M
	nn = Ef
fT:
	no = 0
	if nn < no {
		o = nk
		p = no
		q = aL
		goto b
	}
	np = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < np {
		goto bl
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = nq
	if nq != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bl:
	fd = 0
	nr = 794
	dx = m.G1
	Eh = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[440])))
	Ei = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[366])))
	Ej = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[337])))
	Ek = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[441])))
	bo = Fn7645(m, dx+806912, fd, Eh, fd, Ei, Ej, Ek)
	a = m.M
	if bo == fd {
		w = nr
		x = fd
		goto e
	}
	El = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bo)
	a = m.M
	Em = *(*int32)(unsafe.Add(a, uint32(b)+4))
	En = m.G23
	Eo = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(Eo)+uint32(_consts[442])))
	if Em != En {
		goto fU
	}
	Ep = m.Env.PyDict_SetItem(m, b, ns, bo)
	a = m.M
	nt = Ep
fV:
	fe = 0
	if nt < fe {
		o = nr
		p = fe
		q = bo
		goto b
	}
	nu = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < nu {
		goto bm
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = nv
	if nv != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bm:
	Er = m.G1
	Es = *(*int32)(unsafe.Add(a, uint32(Er)+uint32(_consts[439])))
	nw = m.Env.PyObject_GetItem(m, b, Es)
	a = m.M
	if nw != 0 {
		aM = nw
		goto bn
	}
	Et = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	Eu = *(*int32)(unsafe.Add(a, uint32(Et)+uint32(_consts[439])))
	nx = Fn7644(m, Eu)
	a = m.M
	if nx != 0 {
		aM = nx
		goto bn
	}
	ny = 0
	t = 808
	u = ny
	v = ny
	goto d
e:
	t = w
	u = 0
	v = x
	goto d
bo:
	f = b
	g = N
	h = cu
	i = wS
	j = 0
	k = aM
	l = d
	n = e
	goto a
m:
	t = b5
	u = b6
	v = 0
	goto d
fo:
	BU = m.Env.PyObject_SetItem(m, b, lQ, cl)
	a = m.M
	lR = BU
	goto fp
fq:
	B4 = m.Env.PyObject_SetItem(m, b, lX, cn)
	a = m.M
	lY = B4
	goto fr
fs:
	Ce = m.Env.PyObject_SetItem(m, b, l5, cp)
	a = m.M
	l6 = Ce
	goto ft
fu:
	Co = m.Env.PyObject_SetItem(m, b, mc, cr)
	a = m.M
	md = Co
	goto fv
fw:
	Cy = m.Env.PyObject_SetItem(m, b, mi, bh)
	a = m.M
	mj = Cy
	goto fx
fy:
	CI = m.Env.PyObject_SetItem(m, b, mo, bi)
	a = m.M
	mp = CI
	goto fz
fB:
	CT = m.Env.PyObject_SetItem(m, b, mv, aK)
	a = m.M
	mw = CT
	goto fC
fD:
	C5 = m.Env.PyObject_SetItem(m, b, mD, cs)
	a = m.M
	mE = C5
	goto fE
fF:
	Dh = m.Env.PyObject_SetItem(m, b, mL, ct)
	a = m.M
	mM = Dh
	goto fG
fH:
	Dr = m.Env.PyObject_SetItem(m, b, mR, bj)
	a = m.M
	mS = Dr
	goto fI
fJ:
	DB = m.Env.PyObject_SetItem(m, b, mX, bk)
	a = m.M
	mY = DB
	goto fK
fL:
	DL = m.Env.PyObject_SetItem(m, b, m3, bl)
	a = m.M
	m4 = DL
	goto fM
fN:
	DV = m.Env.PyObject_SetItem(m, b, m9, bm)
	a = m.M
	na = DV
	goto fO
fP:
	D5 = m.Env.PyObject_SetItem(m, b, nf, bn)
	a = m.M
	ng = D5
	goto fQ
fS:
	Eg = m.Env.PyObject_SetItem(m, b, nm, aL)
	a = m.M
	nn = Eg
	goto fT
fU:
	Eq = m.Env.PyObject_SetItem(m, b, ns, bo)
	a = m.M
	nt = Eq
	goto fV
bn:
	Ev = m.G1
	Ew = *(*int32)(unsafe.Add(a, uint32(Ev)+uint32(_consts[442])))
	nz = m.Env.PyObject_GetItem(m, b, Ew)
	a = m.M
	if nz != 0 {
		cu = nz
		goto bp
	}
	Ex = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	Ey = *(*int32)(unsafe.Add(a, uint32(Ex)+uint32(_consts[442])))
	nA = Fn7644(m, Ey)
	a = m.M
	if nA != 0 {
		cu = nA
		goto bp
	}
	fx = 808
	fy = fe
	fz = aM
F:
	rX = 0
	f = b
	g = fx
	h = fy
	i = rX
	j = rX
	k = fz
	l = d
	n = e
	goto a
bq:
	wN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < wN {
		goto br
	}
	wO = wN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = wO
	if wO != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
br:
	wP = 0
	NZ = Fn7659(m)
	a = m.M
	if NZ != 0 {
		t = N
		u = wP
		v = bq
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = wM
	wQ = m.G1
	if bq != 0 {
		goto fW
	}
	wR = 26280
fX:
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = wQ + wR
	N0 = m.G39
	N1 = *(*int32)(unsafe.Add(a, uint32(N0)))
	N2 = m.Env.PyErr_Format(m, N1, wQ+49410, c+320)
	a = m.M
	t = N
	u = wP
	v = bq
	goto d
G:
	wL = 0
	f = b
	g = hI
	h = hJ
	i = hK
	j = wL
	k = wL
	l = d
	n = e
	goto a
q:
	wK = 0
	f = b
	g = au
	h = E
	i = f4
	j = wK
	k = wK
	l = d
	n = e
	goto a
bs:
	wF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < wF {
		goto bt
	}
	wG = wF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = wG
	if wG != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bt:
	wH = 0
	NV = Fn7659(m)
	a = m.M
	if NV != 0 {
		t = au
		u = wH
		v = bu
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = wE
	wI = m.G1
	if bu != 0 {
		goto fY
	}
	wJ = 26280
fZ:
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = wI + wJ
	NW = m.G39
	NX = *(*int32)(unsafe.Add(a, uint32(NW)))
	NY = m.Env.PyErr_Format(m, NX, wI+49410, c+272)
	a = m.M
	t = au
	u = wH
	v = bu
	goto d
r:
	wD = 0
	f = b
	g = ax
	h = wD
	i = f3
	j = wD
	k = F
	l = d
	n = e
	goto a
bu:
	wy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < wy {
		goto bv
	}
	wz = wy + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = wz
	if wz != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bv:
	wA = 0
	NR = Fn7659(m)
	a = m.M
	if NR != 0 {
		t = ax
		u = wA
		v = by
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = wx
	wB = m.G1
	if by != 0 {
		goto f0
	}
	wC = 26280
f1:
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = wB + wC
	NS = m.G39
	NT = *(*int32)(unsafe.Add(a, uint32(NS)))
	NU = m.Env.PyErr_Format(m, NT, wB+49410, c+224)
	a = m.M
	t = ax
	u = wA
	v = by
	goto d
bw:
	f = b
	g = R
	h = cy
	i = ww
	j = 0
	k = aN
	l = d
	n = e
	goto a
bx:
	wr = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < wr {
		goto by
	}
	ws = wr + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ws
	if ws != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
by:
	wt = 0
	NN = Fn7659(m)
	a = m.M
	if NN != 0 {
		t = R
		u = wt
		v = bB
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = wq
	wu = m.G1
	if bB != 0 {
		goto f2
	}
	wv = 26280
f3:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = wu + wv
	NO = m.G39
	NP = *(*int32)(unsafe.Add(a, uint32(NO)))
	NQ = m.Env.PyErr_Format(m, NP, wu+49410, c+176)
	a = m.M
	t = R
	u = wt
	v = bB
	goto d
bz:
	wp = 0
	f = b
	g = wm
	h = wp
	i = wn
	j = wp
	k = wo
	l = d
	n = e
	goto a
bA:
	aE = wk
	aF = wl
	aG = 0
	goto i
bB:
	wf = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < wf {
		goto bC
	}
	wg = wf + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = wg
	if wg != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bC:
	wh = 0
	NJ = Fn7659(m)
	a = m.M
	if NJ != 0 {
		aS = K
		aT = wh
		aU = bF
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = we
	wi = m.G1
	if bF != 0 {
		goto f4
	}
	wj = 26280
f5:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = wi + wj
	NK = m.G39
	NL = *(*int32)(unsafe.Add(a, uint32(NK)))
	NM = m.Env.PyErr_Format(m, NL, wi+49410, c+128)
	a = m.M
	aS = K
	aT = wh
	aU = bF
	goto l
bD:
	wd = 0
	f = b
	g = wa
	h = wb
	i = wd
	j = wc
	k = wd
	l = d
	n = e
	goto a
f6:
	Ir = m.G1
	Is = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[439])))
	rY = m.Env.PyObject_GetItem(m, b, Is)
	a = m.M
	if rY != 0 {
		dY = rY
		goto bE
	}
	It = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	Iu = *(*int32)(unsafe.Add(a, uint32(It)+uint32(_consts[439])))
	rZ = Fn7644(m, Iu)
	a = m.M
	if rZ != 0 {
		dY = rZ
		goto bE
	}
	f = b
	g = U
	h = bH
	i = 0
	j = cA
	k = fw
	l = d
	n = e
	goto a
bp:
	N = 808
	Ez = m.G1
	EA = *(*int32)(unsafe.Add(a, uint32(Ez)+uint32(_consts[352])))
	bp = Fn7644(m, EA)
	a = m.M
	if bp == 0 {
		wS = 0
		goto bo
	}
	EB = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(EB)+uint32(_consts[443])))
	EC = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	nC = *(*int32)(unsafe.Add(a, uint32(EC)+72))
	if nC == 0 {
		goto f7
	}
	ED = m.T0[nC].(func(*base.Module, int32, int32) int32)(m, bp, nB)
	a = m.M
	cv = ED
f8:
	if cv != 0 {
		goto f9
	}
	f = b
	g = N
	h = cu
	i = 0
	j = bp
	k = aM
	l = d
	n = e
	goto a
f7:
	EE = m.Env.PyObject_GetAttr(m, bp, nB)
	a = m.M
	cv = EE
	goto f8
f9:
	nD = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < nD {
		goto bF
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = nE
	if nE != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = cv
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = cu
	cT = m.Env.PyTuple_FromArray(m, c+384, int32(2))
	a = m.M
	if cT == 0 {
		wS = cv
		goto bo
	}
	nF = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < nF {
		goto bG
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = nG
	if nG != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
bG:
	nH = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < nH {
		goto bH
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = nI
	if nI != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
bH:
	y = Fn7653(m, aM, cT)
	a = m.M
	if y == 0 {
		f = b
		g = N
		h = fe
		i = 0
		j = cT
		k = aM
		l = d
		n = e
		goto a
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < nJ {
		goto bI
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = nK
	if nK != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bI:
	nL = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < nL {
		goto bJ
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = nM
	if nM != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
bJ:
	nN = *(*int32)(unsafe.Add(a, uint32(y)+4))
	EF = m.G16
	if nN == EF {
		goto ga
	}
	EG = m.G22
	if nN != EG {
		goto gb
	}
	nO = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if nO != 2 {
		dy = nO
		goto bK
	}
	nP = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(nP)))
	nQ = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < nQ {
		nR = nP
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(ff))) = nQ + 1
	EH = *(*int32)(unsafe.Add(a, uint32(y)+12))
	nR = EH
gc:
	g1 = *(*int32)(unsafe.Add(a, uint32(nR)+4))
	nS = *(*int32)(unsafe.Add(a, uint32(g1)))
	if nS <= 1073741823 {
		nY = nS
		nZ = ff
		g4 = g1
		goto bL
	}
	dz = ff
	dA = g1
bM:
	n0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < n0 {
		as = dz
		ah = dA
		goto s
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = n1
	if n1 == 0 {
		n6 = y
		n7 = dz
		n8 = dA
		goto bN
	}
	as = dz
	ah = dA
s:
	ES = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ET = m.G23
	EU = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(EU)+uint32(_consts[444])))
	if ES != ET {
		goto gd
	}
	EV = m.Env.PyDict_SetItem(m, b, n9, as)
	a = m.M
	oa = EV
ge:
	ob = 0
	if ob <= oa {
		goto gf
	}
	f = b
	g = N
	h = ob
	i = 0
	j = as
	k = ah
	l = d
	n = e
	goto a
bN:
	m.Env.X_Py_Dealloc(m, n6)
	a = m.M
	as = n7
	ah = n8
	goto s
gb:
	O = m.Env.PyObject_GetIter(m, y)
	a = m.M
	if O == 0 {
		b5 = N
		b6 = y
		goto m
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < n2 {
		goto bO
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = n3
	if n3 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bO:
	EP = *(*int32)(unsafe.Add(a, uint32(O)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(EP)+112))
	bq = m.T0[g5].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if bq != 0 {
		goto gg
	}
	wM = 0
	goto bq
bL:
	*(*int32)(unsafe.Add(a, uint32(g4))) = nY + 1
	dz = nZ
	dA = g4
	goto bM
gh:
	fg = *(*int32)(unsafe.Add(a, uint32(y)+16))
	nW = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < nW {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(fg))) = nW + 1
gi:
	g3 = *(*int32)(unsafe.Add(a, uint32(y)+20))
	nX = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741824 <= nX {
		dz = fg
		dA = g3
		goto bM
	}
	nY = nX
	nZ = fg
	g4 = g3
	goto bL
bK:
	if dy < 3 {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 2
	EI = m.G1
	EJ = m.G39
	EK = *(*int32)(unsafe.Add(a, uint32(EJ)))
	EL = m.Env.PyErr_Format(m, EK, EI+98481, c+288)
	a = m.M
	t = N
	u = y
	v = 0
	goto d
ga:
	nT = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if nT == 2 {
		goto gh
	}
	dy = nT
	goto bK
gj:
	g2 = 0
	if dy < g2 {
		t = N
		u = y
		v = g2
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = dy
	nU = m.G1
	if dy == 1 {
		goto gk
	}
	nV = 26280
gl:
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = nU + nV
	EM = m.G39
	EN = *(*int32)(unsafe.Add(a, uint32(EM)))
	EO = m.Env.PyErr_Format(m, EN, nU+49410, c+304)
	a = m.M
	t = N
	u = y
	v = g2
	goto d
gk:
	nV = 99017
	goto gl
gg:
	dB = m.T0[g5].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if dB == 0 {
		wM = 1
		goto bq
	}
	EQ = m.T0[g5].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	ER = Fn7654(m, EQ, 2)
	a = m.M
	if !(0 <= ER) {
		f = b
		g = N
		h = O
		i = 0
		j = bq
		k = dB
		l = d
		n = e
		goto a
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < n4 {
		as = bq
		ah = dB
		goto s
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = n5
	if n5 != 0 {
		as = bq
		ah = dB
		goto s
	}
	n6 = O
	n7 = bq
	n8 = dB
	goto bN
gd:
	EW = m.Env.PyObject_SetItem(m, b, n9, as)
	a = m.M
	oa = EW
	goto ge
gf:
	oc = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < oc {
		goto bP
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = od
	if od != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bP:
	EX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	EY = m.G23
	EZ = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(EZ)+uint32(_consts[445])))
	if EX != EY {
		goto gm
	}
	E0 = m.Env.PyDict_SetItem(m, b, oe, ah)
	a = m.M
	of = E0
gn:
	og = 0
	if of < og {
		o = N
		p = og
		q = ah
		goto b
	}
	oh = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < oh {
		goto bQ
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = oi
	if oi != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bQ:
	fh = 0
	oj = 810
	dC = m.G1
	E2 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[446])))
	E3 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[366])))
	E4 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[337])))
	E5 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[447])))
	br = Fn7645(m, dC+806928, fh, E2, fh, E3, E4, E5)
	a = m.M
	if br == fh {
		w = oj
		x = fh
		goto e
	}
	E6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, br)
	a = m.M
	E7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E8 = m.G23
	E9 = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(E9)+uint32(_consts[448])))
	if E7 != E8 {
		goto gp
	}
	Fa = m.Env.PyDict_SetItem(m, b, ok, br)
	a = m.M
	ol = Fa
gq:
	cU = 0
	if cU <= ol {
		goto gr
	}
	hI = oj
	hJ = cU
	hK = br
	goto G
gm:
	E1 = m.Env.PyObject_SetItem(m, b, oe, ah)
	a = m.M
	of = E1
	goto gn
gp:
	Fb = m.Env.PyObject_SetItem(m, b, ok, br)
	a = m.M
	ol = Fb
	goto gq
gr:
	om = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < om {
		goto bR
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = on
	if on != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bR:
	Fc = m.G1
	Fd = *(*int32)(unsafe.Add(a, uint32(Fc)+uint32(_consts[439])))
	oo = m.Env.PyObject_GetItem(m, b, Fd)
	a = m.M
	if oo != 0 {
		at = oo
		goto bS
	}
	Fe = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	Ff = *(*int32)(unsafe.Add(a, uint32(Fe)+uint32(_consts[439])))
	op = Fn7644(m, Ff)
	a = m.M
	if op != 0 {
		at = op
		goto bS
	}
	oq = 0
	t = 824
	u = oq
	v = oq
	goto d
bS:
	Fg = m.G1
	Fh = *(*int32)(unsafe.Add(a, uint32(Fg)+uint32(_consts[448])))
	or = m.Env.PyObject_GetItem(m, b, Fh)
	a = m.M
	if or != 0 {
		bs = or
		goto bT
	}
	Fi = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	Fj = *(*int32)(unsafe.Add(a, uint32(Fi)+uint32(_consts[448])))
	os = Fn7644(m, Fj)
	a = m.M
	if os != 0 {
		bs = os
		goto bT
	}
	aE = 824
	aF = cU
	aG = at
	goto i
bT:
	au = 824
	Fk = m.G1
	Fl = *(*int32)(unsafe.Add(a, uint32(Fk)+uint32(_consts[352])))
	bt = Fn7644(m, Fl)
	a = m.M
	if bt == 0 {
		f = b
		g = au
		h = cU
		i = at
		j = 0
		k = bs
		l = d
		n = e
		goto a
	}
	Fm = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[449])))
	Fn = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	ou = *(*int32)(unsafe.Add(a, uint32(Fn)+72))
	if ou == 0 {
		goto gs
	}
	Fo = m.T0[ou].(func(*base.Module, int32, int32) int32)(m, bt, ot)
	a = m.M
	cw = Fo
gt:
	if cw == 0 {
		f = b
		g = au
		h = cU
		i = at
		j = bt
		k = bs
		l = d
		n = e
		goto a
	}
	ov = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ov {
		goto bU
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ow
	if ow != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bU:
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = cw
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = bs
	cV = m.Env.PyTuple_FromArray(m, c+384, int32(2))
	a = m.M
	if cV != 0 {
		goto gu
	}
	f = b
	g = au
	h = cw
	i = at
	j = 0
	k = bs
	l = d
	n = e
	goto a
gs:
	Fp = m.Env.PyObject_GetAttr(m, bt, ot)
	a = m.M
	cw = Fp
	goto gt
gu:
	ox = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ox {
		goto bV
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = oy
	if oy != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bV:
	oz = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < oz {
		goto bW
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = oA
	if oA != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
bW:
	E = Fn7653(m, at, cV)
	a = m.M
	if E == 0 {
		f = b
		g = au
		h = cU
		i = at
		j = cV
		k = 0
		l = d
		n = e
		goto a
	}
	oB = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < oB {
		goto bX
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = oC
	if oC != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bX:
	oD = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < oD {
		goto bY
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = oE
	if oE != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
bY:
	oF = *(*int32)(unsafe.Add(a, uint32(E)+4))
	Fq = m.G16
	if oF == Fq {
		goto gv
	}
	Fr = m.G22
	if oF != Fr {
		goto gw
	}
	oG = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if oG != 2 {
		dD = oG
		goto bZ
	}
	oH = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(oH)))
	oI = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < oI {
		oJ = oH
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = oI + 1
	Fs = *(*int32)(unsafe.Add(a, uint32(E)+12))
	oJ = Fs
gx:
	g6 = *(*int32)(unsafe.Add(a, uint32(oJ)+4))
	oK = *(*int32)(unsafe.Add(a, uint32(g6)))
	if oK <= 1073741823 {
		g9 = g6
		oQ = fi
		oR = oK
		goto b0
	}
	dE = g6
	dF = fi
b1:
	oS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < oS {
		ai = dE
		av = dF
		goto t
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = oT
	if oT == 0 {
		oZ = dE
		o0 = dF
		o1 = E
		goto b2
	}
	ai = dE
	av = dF
t:
	FD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	FE = m.G23
	FF = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(FF)+uint32(_consts[450])))
	if FD != FE {
		goto gy
	}
	FG = m.Env.PyDict_SetItem(m, b, o2, av)
	a = m.M
	o3 = FG
gz:
	o4 = 0
	if o4 <= o3 {
		goto gA
	}
	f = b
	g = au
	h = o4
	i = ai
	j = av
	k = 0
	l = d
	n = e
	goto a
b2:
	m.Env.X_Py_Dealloc(m, o1)
	a = m.M
	ai = oZ
	av = o0
	goto t
gw:
	P = m.Env.PyObject_GetIter(m, E)
	a = m.M
	if P != 0 {
		goto gB
	}
	f4 = 0
	goto q
b0:
	*(*int32)(unsafe.Add(a, uint32(g9))) = oR + 1
	dE = g9
	dF = oQ
	goto b1
gC:
	fj = *(*int32)(unsafe.Add(a, uint32(E)+16))
	oO = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < oO {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = oO + 1
gD:
	g8 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	oP = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741824 <= oP {
		dE = g8
		dF = fj
		goto b1
	}
	g9 = g8
	oQ = fj
	oR = oP
	goto b0
bZ:
	if dD < 3 {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 2
	Ft = m.G1
	Fu = m.G39
	Fv = *(*int32)(unsafe.Add(a, uint32(Fu)))
	Fw = m.Env.PyErr_Format(m, Fv, Ft+98481, c+240)
	a = m.M
	f4 = 0
	goto q
gv:
	oL = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if oL == 2 {
		goto gC
	}
	dD = oL
	goto bZ
gE:
	g7 = 0
	if dD < g7 {
		f4 = g7
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = dD
	oM = m.G1
	if dD == 1 {
		goto gF
	}
	oN = 26280
gG:
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = oM + oN
	Fx = m.G39
	Fy = *(*int32)(unsafe.Add(a, uint32(Fx)))
	Fz = m.Env.PyErr_Format(m, Fy, oM+49410, c+256)
	a = m.M
	f4 = g7
	goto q
gF:
	oN = 99017
	goto gG
gB:
	oU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < oU {
		goto b3
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = oV
	if oV != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
b3:
	FA = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(FA)+112))
	bu = m.T0[ha].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	if bu == 0 {
		wE = 0
		goto bs
	}
	dG = m.T0[ha].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	if dG == 0 {
		wE = 1
		goto bs
	}
	oW = 0
	FB = m.T0[ha].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	FC = Fn7654(m, FB, 2)
	a = m.M
	if !(oW <= FC) {
		f = b
		g = au
		h = oW
		i = dG
		j = bu
		k = P
		l = d
		n = e
		goto a
	}
	oX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < oX {
		ai = dG
		av = bu
		goto t
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = oY
	if oY != 0 {
		ai = dG
		av = bu
		goto t
	}
	oZ = dG
	o0 = bu
	o1 = P
	goto b2
gy:
	FH = m.Env.PyObject_SetItem(m, b, o2, av)
	a = m.M
	o3 = FH
	goto gz
gA:
	o5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < o5 {
		goto b4
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = o6
	if o6 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
b4:
	FI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	FJ = m.G23
	FK = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(FK)+uint32(_consts[451])))
	if FI != FJ {
		goto gH
	}
	FL = m.Env.PyDict_SetItem(m, b, o7, ai)
	a = m.M
	o8 = FL
gI:
	o9 = 0
	if o9 <= o8 {
		goto gJ
	}
	hI = au
	hJ = o9
	hK = ai
	goto G
gH:
	FM = m.Env.PyObject_SetItem(m, b, o7, ai)
	a = m.M
	o8 = FM
	goto gI
gJ:
	pa = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < pa {
		goto b5
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = pb
	if pb != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
b5:
	fk = 0
	pc = 826
	dH = m.G1
	FN = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[452])))
	FO = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[366])))
	FP = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[337])))
	FQ = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[453])))
	bv = Fn7645(m, dH+806944, fk, FN, fk, FO, FP, FQ)
	a = m.M
	if bv == fk {
		w = pc
		x = fk
		goto e
	}
	FR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bv)
	a = m.M
	FS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	FT = m.G23
	FU = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(FU)+uint32(_consts[454])))
	if FS != FT {
		goto gK
	}
	FV = m.Env.PyDict_SetItem(m, b, pd, bv)
	a = m.M
	pe = FV
gL:
	cW = 0
	if pe < cW {
		o = pc
		p = bv
		q = cW
		goto b
	}
	pf = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < pf {
		goto b6
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = pg
	if pg != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
b6:
	FX = m.G1
	FY = *(*int32)(unsafe.Add(a, uint32(FX)+uint32(_consts[439])))
	ph = m.Env.PyObject_GetItem(m, b, FY)
	a = m.M
	if ph != 0 {
		aw = ph
		goto b7
	}
	FZ = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	F0 = *(*int32)(unsafe.Add(a, uint32(FZ)+uint32(_consts[439])))
	pi = Fn7644(m, F0)
	a = m.M
	if pi != 0 {
		aw = pi
		goto b7
	}
	pj = 0
	t = 840
	u = pj
	v = pj
	goto d
gK:
	FW = m.Env.PyObject_SetItem(m, b, pd, bv)
	a = m.M
	pe = FW
	goto gL
b7:
	F1 = m.G1
	F2 = *(*int32)(unsafe.Add(a, uint32(F1)+uint32(_consts[454])))
	pk = m.Env.PyObject_GetItem(m, b, F2)
	a = m.M
	if pk != 0 {
		bw = pk
		goto b8
	}
	F3 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	F4 = *(*int32)(unsafe.Add(a, uint32(F3)+uint32(_consts[454])))
	pl = Fn7644(m, F4)
	a = m.M
	if pl != 0 {
		bw = pl
		goto b8
	}
	fx = 840
	fy = aw
	fz = cW
	goto F
b8:
	ax = 840
	F5 = m.G1
	F6 = *(*int32)(unsafe.Add(a, uint32(F5)+uint32(_consts[352])))
	bx = Fn7644(m, F6)
	a = m.M
	if bx == 0 {
		f = b
		g = ax
		h = aw
		i = bw
		j = 0
		k = cW
		l = d
		n = e
		goto a
	}
	F7 = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(F7)+uint32(_consts[455])))
	F8 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	pn = *(*int32)(unsafe.Add(a, uint32(F8)+72))
	if pn == 0 {
		goto gM
	}
	F9 = m.T0[pn].(func(*base.Module, int32, int32) int32)(m, bx, pm)
	a = m.M
	cx = F9
gN:
	if cx != 0 {
		goto gO
	}
	f = b
	g = ax
	h = aw
	i = bw
	j = bx
	k = cW
	l = d
	n = e
	goto a
gM:
	Ga = m.Env.PyObject_GetAttr(m, bx, pm)
	a = m.M
	cx = Ga
	goto gN
gO:
	po = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < po {
		goto b9
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = pp
	if pp != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = cx
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = bw
	cX = m.Env.PyTuple_FromArray(m, c+384, int32(2))
	a = m.M
	if cX == 0 {
		f = b
		g = ax
		h = aw
		i = bw
		j = 0
		k = cx
		l = d
		n = e
		goto a
	}
	pq = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < pq {
		goto ca
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = pr
	if pr != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ca:
	ps = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < ps {
		goto cb
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = pt
	if pt != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
cb:
	F = Fn7653(m, aw, cX)
	a = m.M
	if F == 0 {
		f = b
		g = ax
		h = aw
		i = 0
		j = cX
		k = cW
		l = d
		n = e
		goto a
	}
	pu = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < pu {
		goto cc
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = pv
	if pv != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
cc:
	pw = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < pw {
		goto cd
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = px
	if px != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
cd:
	py = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Gb = m.G16
	if py == Gb {
		goto gP
	}
	Gc = m.G22
	if py != Gc {
		goto gQ
	}
	pz = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if pz != 2 {
		dI = pz
		goto ce
	}
	pA = *(*int32)(unsafe.Add(a, uint32(F)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(pA)))
	pB = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < pB {
		pC = pA
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = pB + 1
	Gd = *(*int32)(unsafe.Add(a, uint32(F)+12))
	pC = Gd
gR:
	hb = *(*int32)(unsafe.Add(a, uint32(pC)+4))
	pD = *(*int32)(unsafe.Add(a, uint32(hb)))
	if pD <= 1073741823 {
		he = hb
		pJ = pD
		pK = fl
		goto cf
	}
	dJ = hb
	dK = fl
cg:
	pL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < pL {
		aj = dJ
		ay = dK
		goto u
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = pM
	if pM == 0 {
		pS = dJ
		pT = dK
		pU = F
		goto ch
	}
	aj = dJ
	ay = dK
u:
	Go = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Gp = m.G23
	Gq = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(Gq)+uint32(_consts[456])))
	if Go != Gp {
		goto gS
	}
	Gr = m.Env.PyDict_SetItem(m, b, pV, ay)
	a = m.M
	pW = Gr
gT:
	pX = 0
	if pX <= pW {
		goto gU
	}
	f = b
	g = ax
	h = aj
	i = 0
	j = ay
	k = pX
	l = d
	n = e
	goto a
ch:
	m.Env.X_Py_Dealloc(m, pU)
	a = m.M
	aj = pS
	ay = pT
	goto u
gQ:
	Q = m.Env.PyObject_GetIter(m, F)
	a = m.M
	if Q != 0 {
		goto gV
	}
	f3 = 0
	goto r
cf:
	*(*int32)(unsafe.Add(a, uint32(he))) = pJ + 1
	dJ = he
	dK = pK
	goto cg
gW:
	fm = *(*int32)(unsafe.Add(a, uint32(F)+16))
	pH = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < pH {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = pH + 1
gX:
	hd = *(*int32)(unsafe.Add(a, uint32(F)+20))
	pI = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741824 <= pI {
		dJ = hd
		dK = fm
		goto cg
	}
	he = hd
	pJ = pI
	pK = fm
	goto cf
ce:
	if dI < 3 {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 2
	Ge = m.G1
	Gf = m.G39
	Gg = *(*int32)(unsafe.Add(a, uint32(Gf)))
	Gh = m.Env.PyErr_Format(m, Gg, Ge+98481, c+192)
	a = m.M
	f3 = 0
	goto r
gP:
	pE = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if pE == 2 {
		goto gW
	}
	dI = pE
	goto ce
gY:
	hc = 0
	if dI < hc {
		f3 = hc
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = dI
	pF = m.G1
	if dI == 1 {
		goto gZ
	}
	pG = 26280
g0:
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = pF + pG
	Gi = m.G39
	Gj = *(*int32)(unsafe.Add(a, uint32(Gi)))
	Gk = m.Env.PyErr_Format(m, Gj, pF+49410, c+208)
	a = m.M
	f3 = hc
	goto r
gZ:
	pG = 99017
	goto g0
gV:
	pN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < pN {
		goto ci
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = pO
	if pO != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ci:
	Gl = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(Gl)+112))
	by = m.T0[hf].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	if by == 0 {
		wx = 0
		goto bu
	}
	dL = m.T0[hf].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	if dL == 0 {
		wx = 1
		goto bu
	}
	pP = 0
	Gm = m.T0[hf].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	Gn = Fn7654(m, Gm, 2)
	a = m.M
	if !(pP <= Gn) {
		f = b
		g = ax
		h = dL
		i = Q
		j = by
		k = pP
		l = d
		n = e
		goto a
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < pQ {
		aj = dL
		ay = by
		goto u
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = pR
	if pR != 0 {
		aj = dL
		ay = by
		goto u
	}
	pS = dL
	pT = by
	pU = Q
	goto ch
gS:
	Gs = m.Env.PyObject_SetItem(m, b, pV, ay)
	a = m.M
	pW = Gs
	goto gT
gU:
	pY = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < pY {
		goto cj
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = pZ
	if pZ != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
cj:
	Gt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Gu = m.G23
	Gv = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[457])))
	if Gt != Gu {
		goto g1
	}
	Gw = m.Env.PyDict_SetItem(m, b, p0, aj)
	a = m.M
	p1 = Gw
g2:
	p2 = 0
	if p1 < p2 {
		o = ax
		p = aj
		q = p2
		goto b
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < p3 {
		goto ck
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = p4
	if p4 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ck:
	fn = 0
	p5 = 842
	dM = m.G1
	Gy = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[458])))
	Gz = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[366])))
	GA = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[337])))
	GB = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[459])))
	bz = Fn7645(m, dM+806960, fn, Gy, fn, Gz, GA, GB)
	a = m.M
	if bz == fn {
		w = p5
		x = fn
		goto e
	}
	GC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bz)
	a = m.M
	GD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	GE = m.G23
	GF = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(GF)+uint32(_consts[460])))
	if GD != GE {
		goto g3
	}
	GG = m.Env.PyDict_SetItem(m, b, p6, bz)
	a = m.M
	p7 = GG
g4:
	fo = 0
	if p7 < fo {
		o = p5
		p = fo
		q = bz
		goto b
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < p8 {
		goto cl
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = p9
	if p9 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
cl:
	GI = m.G1
	GJ = *(*int32)(unsafe.Add(a, uint32(GI)+uint32(_consts[439])))
	qa = m.Env.PyObject_GetItem(m, b, GJ)
	a = m.M
	if qa != 0 {
		aN = qa
		goto cm
	}
	GK = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	GL = *(*int32)(unsafe.Add(a, uint32(GK)+uint32(_consts[439])))
	qb = Fn7644(m, GL)
	a = m.M
	if qb != 0 {
		aN = qb
		goto cm
	}
	qc = 0
	t = 862
	u = qc
	v = qc
	goto d
g1:
	Gx = m.Env.PyObject_SetItem(m, b, p0, aj)
	a = m.M
	p1 = Gx
	goto g2
g3:
	GH = m.Env.PyObject_SetItem(m, b, p6, bz)
	a = m.M
	p7 = GH
	goto g4
cm:
	GM = m.G1
	GN = *(*int32)(unsafe.Add(a, uint32(GM)+uint32(_consts[460])))
	qd = m.Env.PyObject_GetItem(m, b, GN)
	a = m.M
	if qd != 0 {
		cy = qd
		goto cn
	}
	GO = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	GP = *(*int32)(unsafe.Add(a, uint32(GO)+uint32(_consts[460])))
	qe = Fn7644(m, GP)
	a = m.M
	if qe != 0 {
		cy = qe
		goto cn
	}
	fx = 862
	fy = fo
	fz = aN
	goto F
cn:
	R = 862
	GQ = m.G1
	GR = *(*int32)(unsafe.Add(a, uint32(GQ)+uint32(_consts[352])))
	bA = Fn7644(m, GR)
	a = m.M
	if bA == 0 {
		ww = 0
		goto bw
	}
	GS = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[461])))
	GT = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	qg = *(*int32)(unsafe.Add(a, uint32(GT)+72))
	if qg == 0 {
		goto g5
	}
	GU = m.T0[qg].(func(*base.Module, int32, int32) int32)(m, bA, qf)
	a = m.M
	cz = GU
g6:
	if cz != 0 {
		goto g7
	}
	f = b
	g = R
	h = cy
	i = 0
	j = bA
	k = aN
	l = d
	n = e
	goto a
g5:
	GV = m.Env.PyObject_GetAttr(m, bA, qf)
	a = m.M
	cz = GV
	goto g6
g7:
	qh = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < qh {
		goto co
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = qi
	if qi != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
co:
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = cz
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = cy
	cY = m.Env.PyTuple_FromArray(m, c+384, int32(2))
	a = m.M
	if cY == 0 {
		ww = cz
		goto bw
	}
	qj = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < qj {
		goto cp
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = qk
	if qk != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
cp:
	ql = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ql {
		goto cq
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = qm
	if qm != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
cq:
	z = Fn7653(m, aN, cY)
	a = m.M
	if z == 0 {
		f = b
		g = R
		h = fo
		i = 0
		j = cY
		k = aN
		l = d
		n = e
		goto a
	}
	qn = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < qn {
		goto cr
	}
	qo = qn + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = qo
	if qo != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cr:
	qp = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < qp {
		goto cs
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = qq
	if qq != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
cs:
	qr = *(*int32)(unsafe.Add(a, uint32(z)+4))
	GW = m.G16
	if qr == GW {
		goto g8
	}
	GX = m.G22
	if qr != GX {
		goto g9
	}
	qs = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if qs != 2 {
		dN = qs
		goto ct
	}
	qt = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fp = *(*int32)(unsafe.Add(a, uint32(qt)))
	qu = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < qu {
		qv = qt
		goto ha
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = qu + 1
	GY = *(*int32)(unsafe.Add(a, uint32(z)+12))
	qv = GY
ha:
	hg = *(*int32)(unsafe.Add(a, uint32(qv)+4))
	qw = *(*int32)(unsafe.Add(a, uint32(hg)))
	if qw <= 1073741823 {
		qC = qw
		qD = fp
		hj = hg
		goto cu
	}
	dO = fp
	dP = hg
cv:
	qE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < qE {
		az = dO
		ak = dP
		goto v
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = qF
	if qF == 0 {
		qK = z
		qL = dO
		qM = dP
		goto cw
	}
	az = dO
	ak = dP
v:
	Hf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Hg = m.G23
	Hh = m.G1
	qN = *(*int32)(unsafe.Add(a, uint32(Hh)+uint32(_consts[462])))
	if Hf != Hg {
		goto hb
	}
	Hi = m.Env.PyDict_SetItem(m, b, qN, az)
	a = m.M
	qO = Hi
hc:
	qP = 0
	if qP <= qO {
		goto hd
	}
	f = b
	g = R
	h = qP
	i = 0
	j = az
	k = ak
	l = d
	n = e
	goto a
cw:
	m.Env.X_Py_Dealloc(m, qK)
	a = m.M
	az = qL
	ak = qM
	goto v
g9:
	S = m.Env.PyObject_GetIter(m, z)
	a = m.M
	if S == 0 {
		b5 = R
		b6 = z
		goto m
	}
	qG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < qG {
		goto cx
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = qH
	if qH != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
cx:
	Hc = *(*int32)(unsafe.Add(a, uint32(S)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(Hc)+112))
	bB = m.T0[hk].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	if bB != 0 {
		goto he
	}
	wq = 0
	goto bx
cu:
	*(*int32)(unsafe.Add(a, uint32(hj))) = qC + 1
	dO = qD
	dP = hj
	goto cv
hf:
	fq = *(*int32)(unsafe.Add(a, uint32(z)+16))
	qA = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < qA {
		goto hg
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = qA + 1
hg:
	hi = *(*int32)(unsafe.Add(a, uint32(z)+20))
	qB = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741824 <= qB {
		dO = fq
		dP = hi
		goto cv
	}
	qC = qB
	qD = fq
	hj = hi
	goto cu
ct:
	if dN < 3 {
		goto hh
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 2
	GZ = m.G1
	G4 = m.G39
	G5 = *(*int32)(unsafe.Add(a, uint32(G4)))
	G8 = m.Env.PyErr_Format(m, G5, GZ+98481, c+144)
	a = m.M
	t = R
	u = z
	v = 0
	goto d
g8:
	qx = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if qx == 2 {
		goto hf
	}
	dN = qx
	goto ct
hh:
	hh = 0
	if dN < hh {
		t = R
		u = z
		v = hh
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = dN
	qy = m.G1
	if dN == 1 {
		goto hi
	}
	qz = 26280
hj:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = qy + qz
	G9 = m.G39
	Ha = *(*int32)(unsafe.Add(a, uint32(G9)))
	Hb = m.Env.PyErr_Format(m, Ha, qy+49410, c+160)
	a = m.M
	t = R
	u = z
	v = hh
	goto d
hi:
	qz = 99017
	goto hj
he:
	dQ = m.T0[hk].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	if dQ == 0 {
		wq = 1
		goto bx
	}
	Hd = m.T0[hk].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	He = Fn7654(m, Hd, 2)
	a = m.M
	if !(0 <= He) {
		f = b
		g = R
		h = S
		i = 0
		j = bB
		k = dQ
		l = d
		n = e
		goto a
	}
	qI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < qI {
		az = bB
		ak = dQ
		goto v
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = qJ
	if qJ != 0 {
		az = bB
		ak = dQ
		goto v
	}
	qK = S
	qL = bB
	qM = dQ
	goto cw
hb:
	Hj = m.Env.PyObject_SetItem(m, b, qN, az)
	a = m.M
	qO = Hj
	goto hc
hd:
	qQ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < qQ {
		goto cy
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = qR
	if qR != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
cy:
	Hk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Hl = m.G23
	Hm = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(Hm)+uint32(_consts[463])))
	if Hk != Hl {
		goto hk
	}
	Hn = m.Env.PyDict_SetItem(m, b, qS, ak)
	a = m.M
	qT = Hn
hl:
	qU = 0
	if qT < qU {
		o = R
		p = qU
		q = ak
		goto b
	}
	qV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < qV {
		goto cz
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = qW
	if qW != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
cz:
	fr = 0
	qX = 864
	dR = m.G1
	Hp = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[464])))
	Hq = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[366])))
	Hr = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[337])))
	Hs = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[465])))
	bC = Fn7645(m, dR+806976, fr, Hp, fr, Hq, Hr, Hs)
	a = m.M
	if bC == fr {
		w = qX
		x = fr
		goto e
	}
	Ht = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
	a = m.M
	Hu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Hv = m.G23
	Hw = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(Hw)+uint32(_consts[466])))
	if Hu != Hv {
		goto hm
	}
	Hx = m.Env.PyDict_SetItem(m, b, qY, bC)
	a = m.M
	qZ = Hx
hn:
	fs = 0
	if fs <= qZ {
		goto ho
	}
	wm = qX
	wn = bC
	wo = fs
	goto bz
hk:
	Ho = m.Env.PyObject_SetItem(m, b, qS, ak)
	a = m.M
	qT = Ho
	goto hl
hm:
	Hy = m.Env.PyObject_SetItem(m, b, qY, bC)
	a = m.M
	qZ = Hy
	goto hn
ho:
	q0 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < q0 {
		goto cA
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = q1
	if q1 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
cA:
	Hz = m.G1
	HA = *(*int32)(unsafe.Add(a, uint32(Hz)+uint32(_consts[466])))
	q2 = m.Env.PyObject_GetItem(m, b, HA)
	a = m.M
	if q2 != 0 {
		aO = q2
		goto cB
	}
	HB = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	HC = *(*int32)(unsafe.Add(a, uint32(HB)+uint32(_consts[466])))
	q3 = Fn7644(m, HC)
	a = m.M
	if q3 != 0 {
		aO = q3
		goto cB
	}
	q4 = 0
	t = 868
	u = q4
	v = q4
	goto d
cB:
	K = 868
	HD = m.G1
	HE = *(*int32)(unsafe.Add(a, uint32(HD)+uint32(_consts[352])))
	bD = Fn7644(m, HE)
	a = m.M
	if bD == 0 {
		aS = K
		aT = aO
		aU = fs
		goto l
	}
	HF = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(HF)+uint32(_consts[467])))
	HG = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	q6 = *(*int32)(unsafe.Add(a, uint32(HG)+72))
	if q6 == 0 {
		goto hp
	}
	HH = m.T0[q6].(func(*base.Module, int32, int32) int32)(m, bD, q5)
	a = m.M
	bE = HH
hq:
	if bE != 0 {
		goto hr
	}
	q7 = 0
	f = b
	g = K
	h = q7
	i = aO
	j = q7
	k = bD
	l = d
	n = e
	goto a
hp:
	HI = m.Env.PyObject_GetAttr(m, bD, q5)
	a = m.M
	bE = HI
	goto hq
hr:
	q8 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < q8 {
		goto cC
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = q9
	if q9 != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
cC:
	HJ = m.G1
	HK = *(*int32)(unsafe.Add(a, uint32(HJ)+uint32(_consts[439])))
	ra = m.Env.PyObject_GetItem(m, b, HK)
	a = m.M
	if ra != 0 {
		dS = ra
		goto cD
	}
	HL = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	HM = *(*int32)(unsafe.Add(a, uint32(HL)+uint32(_consts[439])))
	rb = Fn7644(m, HM)
	a = m.M
	if rb != 0 {
		dS = rb
		goto cD
	}
	f = b
	g = K
	h = 0
	i = aO
	j = bE
	k = fs
	l = d
	n = e
	goto a
cD:
	HN = m.G34
	A = Fn7655(m, aO, bE, HN)
	a = m.M
	if A == 0 {
		f = b
		g = K
		h = 0
		i = aO
		j = bE
		k = dS
		l = d
		n = e
		goto a
	}
	rc = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < rc {
		goto cE
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = rd
	if rd != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cE:
	re = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < re {
		goto cF
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = rf
	if rf != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
cF:
	rg = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < rg {
		goto cG
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = rh
	if rh != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
cG:
	ri = *(*int32)(unsafe.Add(a, uint32(A)+4))
	HO = m.G16
	if ri == HO {
		goto hs
	}
	HP = m.G22
	if ri != HP {
		goto ht
	}
	rj = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if rj != 2 {
		dT = rj
		goto cH
	}
	rk = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(rk)))
	rl = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < rl {
		rm = rk
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = rl + 1
	HQ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	rm = HQ
hu:
	hl = *(*int32)(unsafe.Add(a, uint32(rm)+4))
	rn = *(*int32)(unsafe.Add(a, uint32(hl)))
	if rn <= 1073741823 {
		rt = rn
		ho = hl
		ru = ft
		goto cI
	}
	dU = hl
	dV = ft
cJ:
	rv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < rv {
		al = dU
		aA = dV
		goto w
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = rw
	if rw == 0 {
		rC = A
		rD = dU
		rE = dV
		goto cK
	}
	al = dU
	aA = dV
w:
	H1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H2 = m.G23
	H3 = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[468])))
	if H1 != H2 {
		goto hv
	}
	H4 = m.Env.PyDict_SetItem(m, b, rF, aA)
	a = m.M
	rG = H4
hw:
	rH = 0
	if rH <= rG {
		goto hx
	}
	f = b
	g = K
	h = rH
	i = 0
	j = al
	k = aA
	l = d
	n = e
	goto a
cK:
	m.Env.X_Py_Dealloc(m, rC)
	a = m.M
	al = rD
	aA = rE
	goto w
ht:
	T = m.Env.PyObject_GetIter(m, A)
	a = m.M
	if T == 0 {
		wk = K
		wl = A
		goto bA
	}
	rx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < rx {
		goto cL
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ry
	if ry != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
cL:
	HY = *(*int32)(unsafe.Add(a, uint32(T)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(HY)+112))
	bF = m.T0[hp].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	if bF != 0 {
		goto hy
	}
	we = 0
	goto bB
cI:
	*(*int32)(unsafe.Add(a, uint32(ho))) = rt + 1
	dU = ho
	dV = ru
	goto cJ
hz:
	fu = *(*int32)(unsafe.Add(a, uint32(A)+16))
	rr = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < rr {
		goto hA
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = rr + 1
hA:
	hn = *(*int32)(unsafe.Add(a, uint32(A)+20))
	rs = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741824 <= rs {
		dU = hn
		dV = fu
		goto cJ
	}
	rt = rs
	ho = hn
	ru = fu
	goto cI
cH:
	if dT < 3 {
		goto hB
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 2
	HR = m.G1
	HS = m.G39
	HT = *(*int32)(unsafe.Add(a, uint32(HS)))
	HU = m.Env.PyErr_Format(m, HT, HR+98481, c+96)
	a = m.M
	aE = K
	aF = A
	aG = 0
	goto i
hs:
	ro = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if ro == 2 {
		goto hz
	}
	dT = ro
	goto cH
hB:
	hm = 0
	if dT < hm {
		aE = K
		aF = A
		aG = hm
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = dT
	rp = m.G1
	if dT == 1 {
		goto hC
	}
	rq = 26280
hD:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = rp + rq
	HV = m.G39
	HW = *(*int32)(unsafe.Add(a, uint32(HV)))
	HX = m.Env.PyErr_Format(m, HW, rp+49410, c+112)
	a = m.M
	aE = K
	aF = A
	aG = hm
	goto i
hC:
	rq = 99017
	goto hD
hy:
	dW = m.T0[hp].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	if dW == 0 {
		we = 1
		goto bB
	}
	rz = 0
	HZ = m.T0[hp].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	H0 = Fn7654(m, HZ, 2)
	a = m.M
	if !(rz <= H0) {
		f = b
		g = K
		h = rz
		i = T
		j = dW
		k = bF
		l = d
		n = e
		goto a
	}
	rA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < rA {
		al = dW
		aA = bF
		goto w
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = rB
	if rB != 0 {
		al = dW
		aA = bF
		goto w
	}
	rC = T
	rD = dW
	rE = bF
	goto cK
hv:
	H5 = m.Env.PyObject_SetItem(m, b, rF, aA)
	a = m.M
	rG = H5
	goto hw
hx:
	rI = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < rI {
		goto cM
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = rJ
	if rJ != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
cM:
	H6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H7 = m.G23
	H8 = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(H8)+uint32(_consts[469])))
	if H6 != H7 {
		goto hE
	}
	H9 = m.Env.PyDict_SetItem(m, b, rK, al)
	a = m.M
	rL = H9
hF:
	rM = 0
	if rL < rM {
		wa = K
		wb = rM
		wc = al
		goto bD
	}
	rN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < rN {
		goto cN
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = rO
	if rO != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
cN:
	fv = 0
	rP = 870
	dX = m.G1
	Ib = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[470])))
	Ic = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[366])))
	Id = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[337])))
	Ie = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[471])))
	bG = Fn7645(m, dX+806992, fv, Ib, fv, Ic, Id, Ie)
	a = m.M
	if bG == fv {
		w = rP
		x = fv
		goto e
	}
	If = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	Ig = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Ih = m.G23
	Ii = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(Ii)+uint32(_consts[472])))
	if Ig != Ih {
		goto hG
	}
	Ij = m.Env.PyDict_SetItem(m, b, rQ, bG)
	a = m.M
	rR = Ij
hH:
	fw = 0
	if rR < fw {
		o = rP
		p = bG
		q = fw
		goto b
	}
	rS = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < rS {
		goto cO
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = rT
	if rT != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
cO:
	Il = m.G1
	Im = *(*int32)(unsafe.Add(a, uint32(Il)+uint32(_consts[472])))
	rU = m.Env.PyObject_GetItem(m, b, Im)
	a = m.M
	if rU != 0 {
		bH = rU
		goto cP
	}
	In = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	Io = *(*int32)(unsafe.Add(a, uint32(In)+uint32(_consts[472])))
	rV = Fn7644(m, Io)
	a = m.M
	if rV != 0 {
		bH = rV
		goto cP
	}
	rW = 0
	t = 876
	u = rW
	v = rW
	goto d
hE:
	Ia = m.Env.PyObject_SetItem(m, b, rK, al)
	a = m.M
	rL = Ia
	goto hF
hG:
	Ik = m.Env.PyObject_SetItem(m, b, rQ, bG)
	a = m.M
	rR = Ik
	goto hH
cP:
	U = 876
	Ip = m.G1
	Iq = *(*int32)(unsafe.Add(a, uint32(Ip)+uint32(_consts[473])))
	cA = Fn7656(m, Iq)
	a = m.M
	if cA != 0 {
		goto f6
	}
	fx = U
	fy = bH
	fz = fw
	goto F
bE:
	Iv = m.G34
	B = Fn7655(m, bH, cA, Iv)
	a = m.M
	if B == 0 {
		f = b
		g = U
		h = bH
		i = 0
		j = cA
		k = dY
		l = d
		n = e
		goto a
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < r0 {
		goto cQ
	}
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = r1
	if r1 != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
cQ:
	r2 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < r2 {
		goto cR
	}
	r3 = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = r3
	if r3 != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
cR:
	r4 = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < r4 {
		goto cS
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = r5
	if r5 != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
cS:
	r6 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Iw = m.G16
	if r6 == Iw {
		goto hI
	}
	Ix = m.G22
	if r6 != Ix {
		goto hJ
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if r7 != 2 {
		dZ = r7
		goto cT
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fA = *(*int32)(unsafe.Add(a, uint32(r8)))
	r9 = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < r9 {
		sa = r8
		goto hK
	}
	*(*int32)(unsafe.Add(a, uint32(fA))) = r9 + 1
	Iy = *(*int32)(unsafe.Add(a, uint32(B)+12))
	sa = Iy
hK:
	hq = *(*int32)(unsafe.Add(a, uint32(sa)+4))
	sb = *(*int32)(unsafe.Add(a, uint32(hq)))
	if sb <= 1073741823 {
		sh = sb
		ht = hq
		si = fA
		goto cU
	}
	d0 = hq
	d1 = fA
cV:
	sj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < sj {
		am = d0
		aB = d1
		goto x
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = sk
	if sk == 0 {
		sp = B
		sq = d0
		sr = d1
		goto cW
	}
	am = d0
	aB = d1
x:
	IJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	IK = m.G23
	IL = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(IL)+uint32(_consts[474])))
	if IJ != IK {
		goto hL
	}
	IM = m.Env.PyDict_SetItem(m, b, ss, aB)
	a = m.M
	st = IM
hM:
	su = 0
	if su <= st {
		goto hN
	}
	f = b
	g = U
	h = su
	i = 0
	j = am
	k = aB
	l = d
	n = e
	goto a
cX:
	v5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < v5 {
		goto cY
	}
	v6 = v5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = v6
	if v6 != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
cY:
	v7 = 0
	NF = Fn7659(m)
	a = m.M
	if NF != 0 {
		aS = U
		aT = v7
		aU = bI
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = v4
	v8 = m.G1
	if bI != 0 {
		goto hO
	}
	v9 = 26280
hP:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = v8 + v9
	NG = m.G39
	NH = *(*int32)(unsafe.Add(a, uint32(NG)))
	NI = m.Env.PyErr_Format(m, NH, v8+49410, c+80)
	a = m.M
	aS = U
	aT = v7
	aU = bI
	goto l
cW:
	m.Env.X_Py_Dealloc(m, sp)
	a = m.M
	am = sq
	aB = sr
	goto x
hJ:
	V = m.Env.PyObject_GetIter(m, B)
	a = m.M
	if V == 0 {
		b5 = U
		b6 = B
		goto m
	}
	sl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < sl {
		goto cZ
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = sm
	if sm != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
cZ:
	IG = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(IG)+112))
	bI = m.T0[hu].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	if bI != 0 {
		goto hQ
	}
	v4 = 0
	goto cX
cU:
	*(*int32)(unsafe.Add(a, uint32(ht))) = sh + 1
	d0 = ht
	d1 = si
	goto cV
hR:
	fB = *(*int32)(unsafe.Add(a, uint32(B)+16))
	sf = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < sf {
		goto hS
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = sf + 1
hS:
	hs = *(*int32)(unsafe.Add(a, uint32(B)+20))
	sg = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741824 <= sg {
		d0 = hs
		d1 = fB
		goto cV
	}
	sh = sg
	ht = hs
	si = fB
	goto cU
cT:
	if dZ < 3 {
		goto hT
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 2
	Iz = m.G1
	IA = m.G39
	IB = *(*int32)(unsafe.Add(a, uint32(IA)))
	IC = m.Env.PyErr_Format(m, IB, Iz+98481, c+48)
	a = m.M
	t = U
	u = B
	v = 0
	goto d
hI:
	sc = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if sc == 2 {
		goto hR
	}
	dZ = sc
	goto cT
hT:
	hr = 0
	if dZ < hr {
		t = U
		u = B
		v = hr
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dZ
	sd = m.G1
	if dZ == 1 {
		goto hU
	}
	se = 26280
hV:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = sd + se
	ID = m.G39
	IE = *(*int32)(unsafe.Add(a, uint32(ID)))
	IF = m.Env.PyErr_Format(m, IE, sd+49410, c+64)
	a = m.M
	t = U
	u = B
	v = hr
	goto d
hU:
	se = 99017
	goto hV
hQ:
	d2 = m.T0[hu].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	if d2 == 0 {
		v4 = 1
		goto cX
	}
	IH = m.T0[hu].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	II = Fn7654(m, IH, 2)
	a = m.M
	if !(0 <= II) {
		f = b
		g = U
		h = V
		i = 0
		j = d2
		k = bI
		l = d
		n = e
		goto a
	}
	sn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < sn {
		am = d2
		aB = bI
		goto x
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = so
	if so != 0 {
		am = d2
		aB = bI
		goto x
	}
	sp = V
	sq = d2
	sr = bI
	goto cW
hL:
	IN = m.Env.PyObject_SetItem(m, b, ss, aB)
	a = m.M
	st = IN
	goto hM
hN:
	sv = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < sv {
		goto c0
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = sw
	if sw != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
c0:
	IO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	IP = m.G23
	IQ = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(IQ)+uint32(_consts[475])))
	if IO != IP {
		goto hW
	}
	IR = m.Env.PyDict_SetItem(m, b, sx, am)
	a = m.M
	sy = IR
hX:
	sz = 0
	if sy < sz {
		wa = U
		wb = sz
		wc = am
		goto bD
	}
	sA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < sA {
		goto c1
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = sB
	if sB != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
c1:
	fC = 0
	sC = 878
	d3 = m.G1
	IT = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[476])))
	IU = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[366])))
	IV = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[337])))
	IW = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[477])))
	bJ = Fn7645(m, d3+807008, fC, IT, fC, IU, IV, IW)
	a = m.M
	if bJ == fC {
		w = sC
		x = fC
		goto e
	}
	IX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	IY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	IZ = m.G23
	I0 = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(I0)+uint32(_consts[478])))
	if IY != IZ {
		goto hY
	}
	I1 = m.Env.PyDict_SetItem(m, b, sD, bJ)
	a = m.M
	sE = I1
hZ:
	fD = 0
	if fD <= sE {
		goto h0
	}
	wm = sC
	wn = bJ
	wo = fD
	goto bz
hW:
	IS = m.Env.PyObject_SetItem(m, b, sx, am)
	a = m.M
	sy = IS
	goto hX
hY:
	I2 = m.Env.PyObject_SetItem(m, b, sD, bJ)
	a = m.M
	sE = I2
	goto hZ
h0:
	sF = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < sF {
		goto c2
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = sG
	if sG != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
c2:
	I3 = m.G1
	I4 = *(*int32)(unsafe.Add(a, uint32(I3)+uint32(_consts[478])))
	sH = m.Env.PyObject_GetItem(m, b, I4)
	a = m.M
	if sH != 0 {
		bK = sH
		goto c3
	}
	I5 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	I6 = *(*int32)(unsafe.Add(a, uint32(I5)+uint32(_consts[478])))
	sI = Fn7644(m, I6)
	a = m.M
	if sI != 0 {
		bK = sI
		goto c3
	}
	sJ = 0
	t = 883
	u = sJ
	v = sJ
	goto d
c3:
	W = 883
	I7 = m.G1
	I8 = *(*int32)(unsafe.Add(a, uint32(I7)+uint32(_consts[352])))
	bL = Fn7644(m, I8)
	a = m.M
	if bL == 0 {
		aS = W
		aT = bK
		aU = fD
		goto l
	}
	I9 = m.G1
	sK = *(*int32)(unsafe.Add(a, uint32(I9)+uint32(_consts[479])))
	Ja = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	sL = *(*int32)(unsafe.Add(a, uint32(Ja)+72))
	if sL == 0 {
		goto h1
	}
	Jb = m.T0[sL].(func(*base.Module, int32, int32) int32)(m, bL, sK)
	a = m.M
	cB = Jb
h2:
	if cB != 0 {
		goto h3
	}
	f = b
	g = W
	h = 0
	i = bK
	j = bL
	k = fD
	l = d
	n = e
	goto a
h1:
	Jc = m.Env.PyObject_GetAttr(m, bL, sK)
	a = m.M
	cB = Jc
	goto h2
h3:
	sM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < sM {
		goto c4
	}
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = sN
	if sN != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
c4:
	Jd = m.G1
	Je = *(*int32)(unsafe.Add(a, uint32(Jd)+uint32(_consts[439])))
	sO = m.Env.PyObject_GetItem(m, b, Je)
	a = m.M
	if sO != 0 {
		d4 = sO
		goto c5
	}
	Jf = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	Jg = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[439])))
	sP = Fn7644(m, Jg)
	a = m.M
	if sP != 0 {
		d4 = sP
		goto c5
	}
	sQ = 0
h4:
	f = b
	g = W
	h = 0
	i = bK
	j = sQ
	k = cB
	l = d
	n = e
	goto a
h5:
	sR = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < sR {
		goto c6
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = sS
	if sS != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
c6:
	sT = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < sT {
		goto c7
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = sU
	if sU != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
c7:
	sV = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < sV {
		goto c8
	}
	sW = sV + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = sW
	if sW != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
c8:
	sX = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Ji = m.G16
	if sX == Ji {
		goto h6
	}
	Jj = m.G22
	if sX != Jj {
		goto h7
	}
	sY = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if sY != 2 {
		d5 = sY
		goto c9
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(sZ)))
	s0 = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < s0 {
		s1 = sZ
		goto h8
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = s0 + 1
	Jk = *(*int32)(unsafe.Add(a, uint32(C)+12))
	s1 = Jk
h8:
	hv = *(*int32)(unsafe.Add(a, uint32(s1)+4))
	s2 = *(*int32)(unsafe.Add(a, uint32(hv)))
	if s2 <= 1073741823 {
		s8 = s2
		s9 = fE
		hy = hv
		goto da
	}
	d6 = fE
	d7 = hv
db:
	ta = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ta {
		aC = d6
		an = d7
		goto y
	}
	tb = ta + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = tb
	if tb == 0 {
		th = C
		ti = d6
		tj = d7
		goto dc
	}
	aC = d6
	an = d7
y:
	Jv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Jw = m.G23
	Jx = m.G1
	tk = *(*int32)(unsafe.Add(a, uint32(Jx)+uint32(_consts[480])))
	if Jv != Jw {
		goto h9
	}
	Jy = m.Env.PyDict_SetItem(m, b, tk, aC)
	a = m.M
	tl = Jy
ia:
	tm = 0
	if tm <= tl {
		goto ib
	}
	f = b
	g = W
	h = tm
	i = 0
	j = aC
	k = an
	l = d
	n = e
	goto a
c5:
	Jh = m.G34
	C = Fn7655(m, bK, cB, Jh)
	a = m.M
	if C != 0 {
		goto h5
	}
	sQ = d4
	goto h4
dd:
	vZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < vZ {
		goto de
	}
	v0 = vZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = v0
	if v0 != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
de:
	v1 = 0
	NB = Fn7659(m)
	a = m.M
	if NB != 0 {
		t = W
		u = v1
		v = bM
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = vY
	v2 = m.G1
	if bM != 0 {
		goto ic
	}
	v3 = 26280
id:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = v2 + v3
	NC = m.G39
	ND = *(*int32)(unsafe.Add(a, uint32(NC)))
	NE = m.Env.PyErr_Format(m, ND, v2+49410, c+32)
	a = m.M
	t = W
	u = v1
	v = bM
	goto d
dc:
	m.Env.X_Py_Dealloc(m, th)
	a = m.M
	aC = ti
	an = tj
	goto y
h7:
	X = m.Env.PyObject_GetIter(m, C)
	a = m.M
	if X == 0 {
		wk = W
		wl = C
		goto bA
	}
	tc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < tc {
		goto df
	}
	td = tc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = td
	if td != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
df:
	Js = *(*int32)(unsafe.Add(a, uint32(X)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(Js)+112))
	bM = m.T0[hz].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	if bM != 0 {
		goto ie
	}
	vY = 0
	goto dd
da:
	*(*int32)(unsafe.Add(a, uint32(hy))) = s8 + 1
	d6 = s9
	d7 = hy
	goto db
ig:
	fF = *(*int32)(unsafe.Add(a, uint32(C)+16))
	s6 = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < s6 {
		goto ih
	}
	*(*int32)(unsafe.Add(a, uint32(fF))) = s6 + 1
ih:
	hx = *(*int32)(unsafe.Add(a, uint32(C)+20))
	s7 = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741824 <= s7 {
		d6 = fF
		d7 = hx
		goto db
	}
	s8 = s7
	s9 = fF
	hy = hx
	goto da
c9:
	if d5 < 3 {
		goto ii
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	Jl = m.G1
	Jm = m.G39
	Jn = *(*int32)(unsafe.Add(a, uint32(Jm)))
	Jo = m.Env.PyErr_Format(m, Jn, Jl+98481, c)
	a = m.M
	aE = W
	aF = C
	aG = 0
	goto i
h6:
	s3 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if s3 == 2 {
		goto ig
	}
	d5 = s3
	goto c9
ii:
	hw = 0
	if d5 < hw {
		aE = W
		aF = C
		aG = hw
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d5
	s4 = m.G1
	if d5 == 1 {
		goto ij
	}
	s5 = 26280
ik:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s4 + s5
	Jp = m.G39
	Jq = *(*int32)(unsafe.Add(a, uint32(Jp)))
	Jr = m.Env.PyErr_Format(m, Jq, s4+49410, c+16)
	a = m.M
	aE = W
	aF = C
	aG = hw
	goto i
ij:
	s5 = 99017
	goto ik
ie:
	d8 = m.T0[hz].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	if d8 == 0 {
		vY = 1
		goto dd
	}
	te = 0
	Jt = m.T0[hz].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	Ju = Fn7654(m, Jt, 2)
	a = m.M
	if !(te <= Ju) {
		f = b
		g = W
		h = te
		i = X
		j = bM
		k = d8
		l = d
		n = e
		goto a
	}
	tf = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < tf {
		aC = bM
		an = d8
		goto y
	}
	tg = tf + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = tg
	if tg != 0 {
		aC = bM
		an = d8
		goto y
	}
	th = X
	ti = bM
	tj = d8
	goto dc
h9:
	Jz = m.Env.PyObject_SetItem(m, b, tk, aC)
	a = m.M
	tl = Jz
	goto ia
ib:
	tn = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < tn {
		goto dg
	}
	to = tn + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = to
	if to != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
dg:
	JA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	JB = m.G23
	JC = m.G1
	tp = *(*int32)(unsafe.Add(a, uint32(JC)+uint32(_consts[481])))
	if JA != JB {
		goto il
	}
	JD = m.Env.PyDict_SetItem(m, b, tp, an)
	a = m.M
	tq = JD
im:
	tr = 0
	if tq < tr {
		o = W
		p = tr
		q = an
		goto b
	}
	ts = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ts {
		goto dh
	}
	tt = ts + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = tt
	if tt != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
dh:
	fG = 0
	tu = 885
	d9 = m.G1
	JF = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[482])))
	JG = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[366])))
	JH = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[337])))
	JI = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[483])))
	aP = Fn7645(m, d9+807024, fG, JF, fG, JG, JH, JI)
	a = m.M
	if aP == fG {
		w = tu
		x = fG
		goto e
	}
	JJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	JK = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(JK)+uint32(_consts[484])))
	*(*int32)(unsafe.Add(a, uint32(aP)+64)) = hA
	tv = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < tv {
		goto in
	}
	*(*int32)(unsafe.Add(a, uint32(hA))) = tv + 1
in:
	JL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	JM = m.G23
	JN = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(JN)+uint32(_consts[485])))
	if JL != JM {
		goto io
	}
	JO = m.Env.PyDict_SetItem(m, b, tw, aP)
	a = m.M
	tx = JO
ip:
	ty = 0
	if tx < ty {
		o = tu
		p = aP
		q = ty
		goto b
	}
	tz = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < tz {
		goto di
	}
	tA = tz + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = tA
	if tA != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
di:
	fH = 0
	tB = 919
	ea = m.G1
	JQ = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[486])))
	JR = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[366])))
	JS = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[337])))
	JT = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[487])))
	aQ = Fn7645(m, ea+807040, fH, JQ, fH, JR, JS, JT)
	a = m.M
	if aQ == fH {
		w = tB
		x = fH
		goto e
	}
	JU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	JV = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(JV)+uint32(_consts[484])))
	*(*int32)(unsafe.Add(a, uint32(aQ)+64)) = hB
	tC = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < tC {
		goto iq
	}
	*(*int32)(unsafe.Add(a, uint32(hB))) = tC + 1
iq:
	JW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	JX = m.G23
	JY = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(JY)+uint32(_consts[488])))
	if JW != JX {
		goto ir
	}
	JZ = m.Env.PyDict_SetItem(m, b, tD, aQ)
	a = m.M
	tE = JZ
is:
	tF = 0
	if tE < tF {
		o = tB
		p = aQ
		q = tF
		goto b
	}
	tG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < tG {
		goto dj
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = tH
	if tH != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
dj:
	fI = 0
	tI = 935
	eb = m.G1
	J1 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[489])))
	J2 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[366])))
	J3 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[337])))
	J4 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[490])))
	bN = Fn7645(m, eb+807056, fI, J1, fI, J2, J3, J4)
	a = m.M
	if bN == fI {
		w = tI
		x = fI
		goto e
	}
	J5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bN)
	a = m.M
	J6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J7 = m.G23
	J8 = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(J8)+uint32(_consts[491])))
	if J6 != J7 {
		goto it
	}
	J9 = m.Env.PyDict_SetItem(m, b, tJ, bN)
	a = m.M
	tK = J9
iu:
	tL = 0
	if tK < tL {
		o = tI
		p = bN
		q = tL
		goto b
	}
	tM = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < tM {
		goto dk
	}
	tN = tM + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = tN
	if tN != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
dk:
	fJ = 0
	tO = 939
	ec = m.G1
	Kb = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[492])))
	Kc = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[366])))
	Kd = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[337])))
	Ke = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[493])))
	bO = Fn7645(m, ec+807072, fJ, Kb, fJ, Kc, Kd, Ke)
	a = m.M
	if bO == fJ {
		w = tO
		x = fJ
		goto e
	}
	Kf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bO)
	a = m.M
	Kg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Kh = m.G23
	Ki = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(Ki)+uint32(_consts[494])))
	if Kg != Kh {
		goto iv
	}
	Kj = m.Env.PyDict_SetItem(m, b, tP, bO)
	a = m.M
	tQ = Kj
iw:
	tR = 0
	if tQ < tR {
		o = tO
		p = bO
		q = tR
		goto b
	}
	tS = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < tS {
		goto dl
	}
	tT = tS + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = tT
	if tT != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
dl:
	fK = 0
	tU = 943
	ed = m.G1
	Kl = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[495])))
	Km = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[366])))
	Kn = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[337])))
	Ko = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[496])))
	bP = Fn7645(m, ed+807088, fK, Kl, fK, Km, Kn, Ko)
	a = m.M
	if bP == fK {
		w = tU
		x = fK
		goto e
	}
	Kp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bP)
	a = m.M
	Kq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Kr = m.G23
	Ks = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(Ks)+uint32(_consts[497])))
	if Kq != Kr {
		goto ix
	}
	Kt = m.Env.PyDict_SetItem(m, b, tV, bP)
	a = m.M
	tW = Kt
iy:
	tX = 0
	if tW < tX {
		o = tU
		p = bP
		q = tX
		goto b
	}
	tY = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < tY {
		goto dm
	}
	tZ = tY + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = tZ
	if tZ != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
dm:
	fL = 0
	fM = 947
	ee = m.G1
	Kv = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[498])))
	Kw = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[366])))
	Kx = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[337])))
	Ky = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[499])))
	L = Fn7645(m, ee+807104, fL, Kv, fL, Kw, Kx, Ky)
	a = m.M
	if L == fL {
		w = fM
		x = fL
		goto e
	}
	Kz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	fN = 0
	KA = m.G1
	KB = *(*int32)(unsafe.Add(a, uint32(KA)+uint32(_consts[500])))
	t0 = m.Env.PyObject_CallObject(m, KB, fN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+56)) = t0
	if t0 == fN {
		goto dn
	}
	KC = m.G1
	KD = *(*int32)(unsafe.Add(a, uint32(KC)+uint32(_consts[352])))
	bQ = Fn7644(m, KD)
	a = m.M
	if bQ == 0 {
		goto dn
	}
	KE = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(KE)+uint32(_consts[501])))
	KF = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	t2 = *(*int32)(unsafe.Add(a, uint32(KF)+72))
	if t2 == 0 {
		goto iz
	}
	KG = m.T0[t2].(func(*base.Module, int32, int32) int32)(m, bQ, t1)
	a = m.M
	hC = KG
iA:
	if hC != 0 {
		goto iB
	}
	f = b
	g = fM
	h = L
	i = 0
	j = fN
	k = bQ
	l = d
	n = e
	goto a
il:
	JE = m.Env.PyObject_SetItem(m, b, tp, an)
	a = m.M
	tq = JE
	goto im
io:
	JP = m.Env.PyObject_SetItem(m, b, tw, aP)
	a = m.M
	tx = JP
	goto ip
ir:
	J0 = m.Env.PyObject_SetItem(m, b, tD, aQ)
	a = m.M
	tE = J0
	goto is
it:
	Ka = m.Env.PyObject_SetItem(m, b, tJ, bN)
	a = m.M
	tK = Ka
	goto iu
iv:
	Kk = m.Env.PyObject_SetItem(m, b, tP, bO)
	a = m.M
	tQ = Kk
	goto iw
ix:
	Ku = m.Env.PyObject_SetItem(m, b, tV, bP)
	a = m.M
	tW = Ku
	goto iy
dn:
	vX = 0
	f = b
	g = fM
	h = L
	i = vX
	j = fN
	k = vX
	l = d
	n = e
	goto a
iz:
	KH = m.Env.PyObject_GetAttr(m, bQ, t1)
	a = m.M
	hC = KH
	goto iA
iB:
	t3 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < t3 {
		goto do
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = t4
	if t4 != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
do:
	KI = *(*int32)(unsafe.Add(a, uint32(L)+56))
	*(*int32)(unsafe.Add(a, uint32(KI)+8)) = hC
	KJ = m.G2
	*(*int32)(unsafe.Add(a, uint32(L)+72)) = KJ + 4127
	KK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	KL = m.G23
	KM = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(KM)+uint32(_consts[502])))
	if KK != KL {
		goto iC
	}
	KN = m.Env.PyDict_SetItem(m, b, t5, L)
	a = m.M
	t6 = KN
iD:
	t7 = 0
	if t6 < t7 {
		o = fM
		p = L
		q = t7
		goto b
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < t8 {
		goto dp
	}
	t9 = t8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = t9
	if t9 != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
dp:
	fO = 0
	ua = 954
	ef = m.G1
	KP = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[503])))
	KQ = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[366])))
	KR = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[337])))
	KS = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[504])))
	bR = Fn7645(m, ef+807120, fO, KP, fO, KQ, KR, KS)
	a = m.M
	if bR == fO {
		Y = ua
		Z = fO
		goto h
	}
	KT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bR)
	a = m.M
	KU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	KV = m.G23
	KW = m.G1
	ub = *(*int32)(unsafe.Add(a, uint32(KW)+uint32(_consts[505])))
	if KU != KV {
		goto iE
	}
	KX = m.Env.PyDict_SetItem(m, b, ub, bR)
	a = m.M
	uc = KX
iF:
	ud = 0
	if uc < ud {
		o = ua
		p = bR
		q = ud
		goto b
	}
	ue = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ue {
		goto dq
	}
	uf = ue + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = uf
	if uf != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
dq:
	fP = 0
	ug = 961
	eg = m.G1
	KZ = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[506])))
	K0 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[366])))
	K1 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[337])))
	K2 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[507])))
	bS = Fn7645(m, eg+807136, fP, KZ, fP, K0, K1, K2)
	a = m.M
	if bS == fP {
		Y = ug
		Z = fP
		goto h
	}
	K3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bS)
	a = m.M
	K4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K5 = m.G23
	K6 = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(K6)+uint32(_consts[508])))
	if K4 != K5 {
		goto iG
	}
	K7 = m.Env.PyDict_SetItem(m, b, uh, bS)
	a = m.M
	ui = K7
iH:
	uj = 0
	if ui < uj {
		o = ug
		p = bS
		q = uj
		goto b
	}
	uk = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < uk {
		goto dr
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = ul
	if ul != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
dr:
	fQ = 0
	um = 965
	eh = m.G1
	K9 = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[509])))
	La = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[366])))
	Lb = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[337])))
	Lc = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[510])))
	bT = Fn7645(m, eh+807152, fQ, K9, fQ, La, Lb, Lc)
	a = m.M
	if bT == fQ {
		Y = um
		Z = fQ
		goto h
	}
	Ld = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bT)
	a = m.M
	Le = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Lf = m.G23
	Lg = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(Lg)+uint32(_consts[511])))
	if Le != Lf {
		goto iI
	}
	Lh = m.Env.PyDict_SetItem(m, b, un, bT)
	a = m.M
	uo = Lh
iJ:
	up = 0
	if uo < up {
		o = um
		p = bT
		q = up
		goto b
	}
	uq = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < uq {
		goto ds
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = ur
	if ur != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
ds:
	fR = 0
	us = 970
	ei = m.G1
	Lj = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[512])))
	Lk = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[366])))
	Ll = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[337])))
	Lm = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[513])))
	aR = Fn7645(m, ei+807168, fR, Lj, fR, Lk, Ll, Lm)
	a = m.M
	if aR == fR {
		Y = us
		Z = fR
		goto h
	}
	Ln = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	Lo = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(Lo)+uint32(_consts[484])))
	*(*int32)(unsafe.Add(a, uint32(aR)+64)) = hD
	ut = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < ut {
		goto iK
	}
	*(*int32)(unsafe.Add(a, uint32(hD))) = ut + 1
iK:
	Lp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Lq = m.G23
	Lr = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(Lr)+uint32(_consts[514])))
	if Lp != Lq {
		goto iL
	}
	Ls = m.Env.PyDict_SetItem(m, b, uu, aR)
	a = m.M
	uv = Ls
iM:
	uw = 0
	if uv < uw {
		o = us
		p = aR
		q = uw
		goto b
	}
	ux = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ux {
		goto dt
	}
	uy = ux + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = uy
	if uy != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
dt:
	fS = 0
	uz = 996
	ej = m.G1
	Lu = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[515])))
	Lv = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[366])))
	Lw = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[337])))
	Lx = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[516])))
	bU = Fn7645(m, ej+807184, fS, Lu, fS, Lv, Lw, Lx)
	a = m.M
	if bU == fS {
		Y = uz
		Z = fS
		goto h
	}
	Ly = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bU)
	a = m.M
	Lz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	LA = m.G23
	LB = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(LB)+uint32(_consts[517])))
	if Lz != LA {
		goto iN
	}
	LC = m.Env.PyDict_SetItem(m, b, uA, bU)
	a = m.M
	uB = LC
iO:
	uC = 0
	if uB < uC {
		o = uz
		p = bU
		q = uC
		goto b
	}
	uD = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < uD {
		goto du
	}
	uE = uD + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = uE
	if uE != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
du:
	fT = 0
	uF = 1000
	ek = m.G1
	LE = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[518])))
	LF = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[366])))
	LG = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[337])))
	LH = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[519])))
	bV = Fn7645(m, ek+807200, fT, LE, fT, LF, LG, LH)
	a = m.M
	if bV == fT {
		Y = uF
		Z = fT
		goto h
	}
	LI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bV)
	a = m.M
	LJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	LK = m.G23
	LL = m.G1
	uG = *(*int32)(unsafe.Add(a, uint32(LL)+uint32(_consts[520])))
	if LJ != LK {
		goto iP
	}
	LM = m.Env.PyDict_SetItem(m, b, uG, bV)
	a = m.M
	uH = LM
iQ:
	uI = 0
	if uH < uI {
		o = uF
		p = bV
		q = uI
		goto b
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < uJ {
		goto dv
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = uK
	if uK != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
dv:
	fU = 0
	uL = 1021
	el = m.G1
	LO = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[521])))
	LP = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[366])))
	LQ = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[337])))
	LR = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[522])))
	bW = Fn7645(m, el+807216, fU, LO, fU, LP, LQ, LR)
	a = m.M
	if bW == fU {
		Y = uL
		Z = fU
		goto h
	}
	LS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bW)
	a = m.M
	LT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	LU = m.G23
	LV = m.G1
	uM = *(*int32)(unsafe.Add(a, uint32(LV)+uint32(_consts[523])))
	if LT != LU {
		goto iR
	}
	LW = m.Env.PyDict_SetItem(m, b, uM, bW)
	a = m.M
	uN = LW
iS:
	uO = 0
	if uN < uO {
		o = uL
		p = bW
		q = uO
		goto b
	}
	uP = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < uP {
		goto dw
	}
	uQ = uP + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = uQ
	if uQ != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
dw:
	fV = 0
	uR = 1043
	em = m.G1
	LY = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[524])))
	LZ = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[366])))
	L0 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[337])))
	L3 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[525])))
	bX = Fn7645(m, em+807232, fV, LY, fV, LZ, L0, L3)
	a = m.M
	if bX == fV {
		Y = uR
		Z = fV
		goto h
	}
	L5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bX)
	a = m.M
	L7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Ma = m.G23
	Mb = m.G1
	uS = *(*int32)(unsafe.Add(a, uint32(Mb)+uint32(_consts[526])))
	if L7 != Ma {
		goto iT
	}
	Mc = m.Env.PyDict_SetItem(m, b, uS, bX)
	a = m.M
	uT = Mc
iU:
	uU = 0
	if uT < uU {
		o = uR
		p = bX
		q = uU
		goto b
	}
	uV = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < uV {
		goto dx
	}
	uW = uV + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = uW
	if uW != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
dx:
	fW = 0
	uX = 1047
	en = m.G1
	Me = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[527])))
	Mf = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[366])))
	Mg = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[337])))
	Mh = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[528])))
	bY = Fn7645(m, en+807248, fW, Me, fW, Mf, Mg, Mh)
	a = m.M
	if bY == fW {
		Y = uX
		Z = fW
		goto h
	}
	Mi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bY)
	a = m.M
	Mj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Mk = m.G23
	Ml = m.G1
	uY = *(*int32)(unsafe.Add(a, uint32(Ml)+uint32(_consts[529])))
	if Mj != Mk {
		goto iV
	}
	Mm = m.Env.PyDict_SetItem(m, b, uY, bY)
	a = m.M
	uZ = Mm
iW:
	u0 = 0
	if uZ < u0 {
		o = uX
		p = bY
		q = u0
		goto b
	}
	u1 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < u1 {
		goto dy
	}
	u2 = u1 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = u2
	if u2 != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
dy:
	fX = 0
	u3 = 1051
	eo = m.G1
	Mo = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[530])))
	Mp = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[366])))
	Mq = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[337])))
	Mr = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[531])))
	bZ = Fn7645(m, eo+807264, fX, Mo, fX, Mp, Mq, Mr)
	a = m.M
	if bZ == fX {
		Y = u3
		Z = fX
		goto h
	}
	Ms = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bZ)
	a = m.M
	Mt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Mu = m.G23
	Mv = m.G1
	u4 = *(*int32)(unsafe.Add(a, uint32(Mv)+uint32(_consts[532])))
	if Mt != Mu {
		goto iX
	}
	Mw = m.Env.PyDict_SetItem(m, b, u4, bZ)
	a = m.M
	u5 = Mw
iY:
	u6 = 0
	if u5 < u6 {
		o = u3
		p = bZ
		q = u6
		goto b
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < u7 {
		goto dz
	}
	u8 = u7 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = u8
	if u8 != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
dz:
	fY = 0
	u9 = 1055
	ep = m.G1
	My = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[533])))
	Mz = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[366])))
	MA = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[337])))
	MB = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[534])))
	b0 = Fn7645(m, ep+807280, fY, My, fY, Mz, MA, MB)
	a = m.M
	if b0 == fY {
		Y = u9
		Z = fY
		goto h
	}
	MC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b0)
	a = m.M
	MD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ME = m.G23
	MF = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(MF)+uint32(_consts[535])))
	if MD != ME {
		goto iZ
	}
	MG = m.Env.PyDict_SetItem(m, b, va, b0)
	a = m.M
	vb = MG
i0:
	vc = 0
	if vb < vc {
		o = u9
		p = b0
		q = vc
		goto b
	}
	vd = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < vd {
		goto dA
	}
	ve = vd + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = ve
	if ve != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
dA:
	fZ = 0
	vf = 1059
	eq = m.G1
	MI = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[536])))
	MJ = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[366])))
	MK = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[337])))
	ML = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[537])))
	b1 = Fn7645(m, eq+807296, fZ, MI, fZ, MJ, MK, ML)
	a = m.M
	if b1 == fZ {
		Y = vf
		Z = fZ
		goto h
	}
	MM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b1)
	a = m.M
	MN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	MO = m.G23
	MP = m.G1
	vg = *(*int32)(unsafe.Add(a, uint32(MP)+uint32(_consts[538])))
	if MN != MO {
		goto i1
	}
	MQ = m.Env.PyDict_SetItem(m, b, vg, b1)
	a = m.M
	vh = MQ
i2:
	vi = 0
	if vh < vi {
		o = vf
		p = b1
		q = vi
		goto b
	}
	vj = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < vj {
		goto dB
	}
	vk = vj + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = vk
	if vk != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
dB:
	f0 = 0
	vl = 1067
	er = m.G1
	MS = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[539])))
	MT = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[366])))
	MU = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[337])))
	MV = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[540])))
	b2 = Fn7645(m, er+807312, f0, MS, f0, MT, MU, MV)
	a = m.M
	if b2 == f0 {
		hF = vl
		hG = f0
		goto H
	}
	MW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b2)
	a = m.M
	MX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	MY = m.G23
	MZ = m.G1
	vm = *(*int32)(unsafe.Add(a, uint32(MZ)+uint32(_consts[541])))
	if MX != MY {
		goto i3
	}
	M0 = m.Env.PyDict_SetItem(m, b, vm, b2)
	a = m.M
	vn = M0
i4:
	vo = 0
	if vo <= vn {
		goto i5
	}
	vp = 0
	f = b
	g = vl
	h = b2
	i = vp
	j = vp
	k = vo
	l = d
	n = e
	goto a
iC:
	KO = m.Env.PyObject_SetItem(m, b, t5, L)
	a = m.M
	t6 = KO
	goto iD
h:
	hH = 0
	f = b
	g = Y
	h = hH
	i = hH
	j = Z
	k = hH
	l = d
	n = e
	goto a
iE:
	KY = m.Env.PyObject_SetItem(m, b, ub, bR)
	a = m.M
	uc = KY
	goto iF
iG:
	K8 = m.Env.PyObject_SetItem(m, b, uh, bS)
	a = m.M
	ui = K8
	goto iH
iI:
	Li = m.Env.PyObject_SetItem(m, b, un, bT)
	a = m.M
	uo = Li
	goto iJ
iL:
	Lt = m.Env.PyObject_SetItem(m, b, uu, aR)
	a = m.M
	uv = Lt
	goto iM
iN:
	LD = m.Env.PyObject_SetItem(m, b, uA, bU)
	a = m.M
	uB = LD
	goto iO
iP:
	LN = m.Env.PyObject_SetItem(m, b, uG, bV)
	a = m.M
	uH = LN
	goto iQ
iR:
	LX = m.Env.PyObject_SetItem(m, b, uM, bW)
	a = m.M
	uN = LX
	goto iS
iT:
	Md = m.Env.PyObject_SetItem(m, b, uS, bX)
	a = m.M
	uT = Md
	goto iU
iV:
	Mn = m.Env.PyObject_SetItem(m, b, uY, bY)
	a = m.M
	uZ = Mn
	goto iW
iX:
	Mx = m.Env.PyObject_SetItem(m, b, u4, bZ)
	a = m.M
	u5 = Mx
	goto iY
iZ:
	MH = m.Env.PyObject_SetItem(m, b, va, b0)
	a = m.M
	vb = MH
	goto i0
i1:
	MR = m.Env.PyObject_SetItem(m, b, vg, b1)
	a = m.M
	vh = MR
	goto i2
H:
	hI = hF
	hJ = hG
	hK = 0
	goto G
i3:
	M1 = m.Env.PyObject_SetItem(m, b, vm, b2)
	a = m.M
	vn = M1
	goto i4
i5:
	vq = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < vq {
		goto dC
	}
	vr = vq + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = vr
	if vr != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
dC:
	f1 = 0
	vs = 1070
	es = m.G1
	M2 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[542])))
	M3 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[366])))
	M4 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[337])))
	M5 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[543])))
	b3 = Fn7645(m, es+807328, f1, M2, f1, M3, M4, M5)
	a = m.M
	if b3 == f1 {
		hF = vs
		hG = f1
		goto H
	}
	M6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b3)
	a = m.M
	M7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	M8 = m.G23
	M9 = m.G1
	vt = *(*int32)(unsafe.Add(a, uint32(M9)+uint32(_consts[544])))
	if M7 != M8 {
		goto i6
	}
	Na = m.Env.PyDict_SetItem(m, b, vt, b3)
	a = m.M
	vu = Na
i7:
	vv = 0
	if vv <= vu {
		goto i8
	}
	vw = 0
	f = b
	g = vs
	h = b3
	i = vw
	j = vw
	k = vv
	l = d
	n = e
	goto a
i6:
	Nb = m.Env.PyObject_SetItem(m, b, vt, b3)
	a = m.M
	vu = Nb
	goto i7
i8:
	vx = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < vx {
		goto dD
	}
	vy = vx + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = vy
	if vy != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
dD:
	f2 = 0
	vz = 1075
	et = m.G1
	Nc = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[545])))
	Nd = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[366])))
	Ne = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[337])))
	Nf = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[546])))
	b4 = Fn7645(m, et+807344, f2, Nc, f2, Nd, Ne, Nf)
	a = m.M
	if b4 == f2 {
		hF = vz
		hG = f2
		goto H
	}
	Ng = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b4)
	a = m.M
	Nh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Ni = m.G23
	Nj = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(Nj)+uint32(_consts[547])))
	if Nh != Ni {
		goto i9
	}
	Nk = m.Env.PyDict_SetItem(m, b, vA, b4)
	a = m.M
	vB = Nk
ja:
	vC = 0
	if vC <= vB {
		goto jb
	}
	vD = 0
	f = b
	g = vz
	h = b4
	i = vD
	j = vD
	k = vC
	l = d
	n = e
	goto a
i9:
	Nl = m.Env.PyObject_SetItem(m, b, vA, b4)
	a = m.M
	vB = Nl
	goto ja
jb:
	vE = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < vE {
		goto dE
	}
	vF = vE + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = vF
	if vF != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
dE:
	vG = 182
	Nm = m.G1
	Nn = *(*int32)(unsafe.Add(a, uint32(Nm)+uint32(_consts[355])))
	cC = Fn7658(m, e, Nn, d, b)
	a = m.M
	if cC == 0 {
		vH = 0
		t = vG
		u = vH
		v = vH
		goto d
	}
	No = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cC)
	a = m.M
	vI = 0
	vJ = m.G1
	Np = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[337])))
	Nq = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[355])))
	Nr = m.Env.PyDict_SetItem(m, Np, Nq, cC)
	a = m.M
	if Nr < vI {
		o = vG
		p = cC
		q = vI
		goto b
	}
	vK = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < vK {
		goto dF
	}
	vL = vK + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = vL
	if vL != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
dF:
	vM = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < vM {
		goto dG
	}
	vN = vM + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = vN
	if vN != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
dG:
	vO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < vO {
		goto dH
	}
	vP = vO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = vP
	if vP != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
dH:
	vQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < vQ {
		goto dI
	}
	vR = vQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = vR
	if vR != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
dI:
	aD = m.Env.PyDict_New(m)
	a = m.M
	if aD == 0 {
		goto f
	}
	hE = 1
	vS = m.G1
	Ns = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[548])))
	Nt = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[549])))
	Nu = m.Env.PyDict_SetItem(m, aD, Ns, Nt)
	a = m.M
	if !(0 <= Nu) {
		aV = hE
		aW = 0
		aX = aD
		goto n
	}
	vT = m.G1
	Nv = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[550])))
	Nw = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[551])))
	Nx = m.Env.PyDict_SetItem(m, aD, Nv, Nw)
	a = m.M
	if !(0 <= Nx) {
		aV = hE
		aW = 0
		aX = aD
		goto n
	}
	vU = m.G1
	Ny = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[337])))
	Nz = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[552])))
	NA = m.Env.PyDict_SetItem(m, Ny, Nz, aD)
	a = m.M
	if !(0 <= NA) {
		aV = hE
		aW = 0
		aX = aD
		goto n
	}
	vV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < vV {
		goto k
	}
	vW = vV + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = vW
	if vW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto k
ic:
	v3 = 99017
	goto id
hO:
	v9 = 99017
	goto hP
f4:
	wj = 99017
	goto f5
f2:
	wv = 99017
	goto f3
f0:
	wC = 99017
	goto f1
fY:
	wJ = 99017
	goto fZ
fW:
	wR = 99017
	goto fX
dN:
	Oa = m.Env.PyErr_Occurred(m)
	a = m.M
	if Oa != 0 {
		goto k
	}
	Ob = m.G1
	Oc = m.G3
	Od = *(*int32)(unsafe.Add(a, uint32(Oc)))
	m.Env.PyErr_SetString(m, Od, Ob+18824)
	a = m.M
	goto k
dP:
	xH = 0
	goto dQ
}
